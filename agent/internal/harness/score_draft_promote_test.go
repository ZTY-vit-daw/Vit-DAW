package harness

// score_draft_promote_test.go — SCORE-DRAFT-PROMOTE-1 (400 子卡 5.5) 转正面
// 测试。覆盖：
//   - catalog 注册面（score_draft.promote / RiskConfirm 沿 import 先例 /
//     MutatesProject+RefreshAfter=true / 无 RequiredTargetIDs=T9 无 focus 补轨）
//   - 显式入参守门（缺 asset_id / 缺目标轨 / 负 start）
//   - 转正前置拒绝（R12 promotion_blocked；空占位 container<=0；SMF 解码计数
//     与 manifest 不一致；多段 tempo=任何写之前拒）
//   - R13 有音符转正回执：insert_midi_clip 带 source_file_kind=midi + 显式
//     length_beats=container（绝无 max(noteEnd,4) 路径）→ add_midi_notes 带
//     velocity → 回读几何/长度比对一致 → promoted=true + draft_still_present
//     （T3 复制语义）
//   - R14 休止草稿转正：零 add_midi_notes 命令、空容器长度直传
//   - 回读不一致 fail-honest（音符几何 / clip 长度）：promoted=false +
//     failed_step + 已建 clip id 披露，绝不假成功
//   - 目标轨解析：target_track_id 直核 / target_track_name 精确+忽略大小写 /
//     歧义 / 未知名=拒绝猜
//
// 测试卫生（AGENTS §10）：全部运行时状态写 t.TempDir()；内核面用
// fakeKernelClient 脚本化回执（本卡零真实栈占用——真栈转正回读腿留 lead）。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/scoredrafts"
	"vit-daw-agent/internal/tools"
)

func promoteDraftSpecFor(t *testing.T) tools.CommandSpec {
	t.Helper()
	spec, ok := tools.DefaultCatalog().LookupCommand("promote_score_draft")
	if !ok {
		t.Fatal("promote_score_draft is not registered in the default catalog")
	}
	return spec
}

func TestPromoteScoreDraftRegisteredWithImportPrecedentRisk(t *testing.T) {
	spec := promoteDraftSpecFor(t)
	if spec.ToolName != "score_draft.promote" {
		t.Fatalf("tool name = %q, want score_draft.promote", spec.ToolName)
	}
	if spec.RiskLevel != tools.RiskConfirm {
		t.Fatalf("risk = %q, want RiskConfirm (import_midi_to_track precedent)", spec.RiskLevel)
	}
	if spec.Category != "midi" {
		t.Fatalf("category = %q, want midi", spec.Category)
	}
	// 转正写内核工程（复制草稿到目标轨）：与 import 同组的 mutates/undo/
	// confirm/refresh 档位；草稿库本身仍不进 history（执行记忆由
	// bindCreatedClip 组承担 clip 归属）。
	if !spec.MutatesProject || !spec.SupportsUndo || !spec.RequiresConfirmation || !spec.RefreshAfter {
		t.Fatalf("flags = mutates:%v undo:%v confirm:%v refresh:%v, want all true", spec.MutatesProject, spec.SupportsUndo, spec.RequiresConfirmation, spec.RefreshAfter)
	}
	// T9 红线：无 RequiredTargetIDs——resolveToolCall 的 focus 自动补轨链
	// 不得替用户隐式选轨。
	if len(spec.RequiredTargetIDs) != 0 {
		t.Fatalf("RequiredTargetIDs = %v, want none (no focus autofill for track selection)", spec.RequiredTargetIDs)
	}
}

func TestPromoteScoreDraftExplicitArgsRequired(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	spec := promoteDraftSpecFor(t)

	result, _ := h.invokeLocal(t.Context(), spec, map[string]any{"cmd": "promote_score_draft"}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "asset_id") {
		t.Fatalf("missing asset_id result = %v, want honest error", result)
	}

	result, _ = h.invokeLocal(t.Context(), spec, map[string]any{"cmd": "promote_score_draft", "asset_id": "draft_0123456789abcdef"}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "explicit target track") {
		t.Fatalf("missing target result = %v, want honest error", result)
	}

	result, _ = h.invokeLocal(t.Context(), spec, map[string]any{
		"cmd": "promote_score_draft", "asset_id": "draft_0123456789abcdef",
		"target_track_id": "1007", "start_beats": -1.0,
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "start_beats") {
		t.Fatalf("negative start result = %v, want honest error", result)
	}
}

// savePromoteFixtureDraft saves a 3-note draft (container 8) through the 450
// bridge so the store bytes/manifest are production-shaped.
func savePromoteFixtureDraft(t *testing.T, h *Harness, displayName string, notes []map[string]any, container float64) map[string]any {
	t.Helper()
	cmd := map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           displayName,
		"time_signature":         "4/4",
		"tempo_bpm":              96.0,
		"container_length_beats": container,
	}
	if notes != nil {
		cmd["notes"] = notes
	}
	saveResult, handled := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), cmd, nil, "test")
	if !handled || saveResult["status"] != "ok" {
		t.Fatalf("fixture save failed: handled=%v result=%v", handled, saveResult)
	}
	draft, _ := saveResult["draft"].(map[string]any)
	return draft
}

func promoteFixtureNotes() []map[string]any {
	return []map[string]any{
		{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0, "velocity": 88},
		{"pitch": 64, "start_beats": 1.5, "length_beats": 0.5},
		{"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
	}
}

// promoteScriptedKernel builds the fake kernel reply queue for a full happy
// promote at 120 bpm (0.5 s/beat).
func promoteScriptedKernel(container float64, notes []map[string]any, clipID string) *fakeKernelClient {
	readBackNotes := make([]any, 0, len(notes))
	for i, note := range notes {
		// 450 save 桥的力度缺省=100（fixture 行缺 velocity 时内核回读呈 100）。
		velocity := note["velocity"]
		if velocity == nil {
			velocity = 100
		}
		readBackNotes = append(readBackNotes, map[string]any{
			"id":       fmt.Sprintf("note_%d", i+1),
			"pitch":    note["pitch"],
			"start":    note["start_beats"],
			"length":   note["length_beats"],
			"velocity": velocity,
		})
	}
	if notes == nil {
		readBackNotes = []any{}
	}
	replies := []map[string]any{
		// get_project_state → 恒定 tempo 披露（edu/工作台同源换算依据）。
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 1}},
		// list_tracks（target_track_id 直核路径也会扫一次名单核验在轨）。
		{"status": "ok", "tracks": []any{
			map[string]any{"track_id": "1007", "track_name": "旋律轨"},
			map[string]any{"track_id": "1008", "track_name": "和声轨"},
		}},
		// insert_midi_clip → 显式容器。
		{"status": "ok", "new_clip_id": clipID, "length_seconds": container * 0.5},
	}
	if notes != nil {
		// add_midi_notes（休止草稿无此步）。
		replies = append(replies, map[string]any{"status": "ok", "added_count": len(notes)})
	}
	replies = append(replies,
		// get_midi_clip_notes 回读。
		map[string]any{"status": "ok", "notes": readBackNotes},
		// get_midi_clip_data 回读。
		map[string]any{"status": "ok", "length_seconds": container * 0.5},
	)
	return &fakeKernelClient{replies: replies}
}

func TestPromoteScoreDraftNotesHappyPathR13(t *testing.T) {
	h, roots, store := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "八小节主题", promoteFixtureNotes(), 8.0)
	assetID, _ := draft["asset_id"].(string)

	kernel := promoteScriptedKernel(8.0, promoteFixtureNotes(), "clip_9001")
	h.kernel = kernel

	result, handled := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd":               "promote_score_draft",
		"asset_id":          assetID,
		"target_track_id":   "1007",
		"target_track_name": "旋律轨",
	}, nil, "test")
	if !handled {
		t.Fatal("promote_score_draft not dispatched by invokeLocal")
	}
	if result["status"] != "ok" {
		t.Fatalf("promote failed: %v", result["error"])
	}
	if result["promoted"] != true || result["draft_still_present"] != true {
		t.Fatalf("promote receipt = %v; want promoted=true draft_still_present=true (T3 copy semantics)", result)
	}
	if result["clip_id"] != "clip_9001" || result["track_id"] != "1007" || result["track_name"] != "旋律轨" {
		t.Fatalf("receipt target fields = %v/%v/%v, want clip_9001/1007/旋律轨", result["clip_id"], result["track_id"], result["track_name"])
	}
	if result["rest_promote"] != false {
		t.Fatalf("notes draft must not be flagged rest_promote: %v", result["rest_promote"])
	}
	readBack, _ := result["read_back"].(map[string]any)
	if readBack == nil || readBack["notes_verified"] != 3 || readBack["notes_match"] != true || readBack["length_match"] != true {
		t.Fatalf("read_back summary = %v, want 3 verified notes + both matches", readBack)
	}

	// 内核命令面断言：insert 带 source_file_kind=midi 与显式 length_beats
	//（=container，绝无 max(noteEnd,4)）；add 带 velocity；时间单位 beats。
	var insertCmd, addCmd map[string]any
	for _, cmd := range kernel.commands {
		switch cmd["cmd"] {
		case "insert_midi_clip":
			insertCmd = cmd
		case "add_midi_notes":
			addCmd = cmd
		}
	}
	if insertCmd == nil {
		t.Fatal("insert_midi_clip was never sent")
	}
	if insertCmd["source_file_kind"] != "midi" {
		t.Fatalf("insert source_file_kind = %v, want midi (R13 provenance stamp)", insertCmd["source_file_kind"])
	}
	if insertCmd["length_beats"] != 8.0 {
		t.Fatalf("insert length_beats = %v, want 8.0 verbatim container", insertCmd["length_beats"])
	}
	if insertCmd["start_beats"] != 0.0 || insertCmd["track_id"] != "1007" {
		t.Fatalf("insert start/track = %v/%v, want 0/1007", insertCmd["start_beats"], insertCmd["track_id"])
	}
	if addCmd == nil {
		t.Fatal("add_midi_notes was never sent for a notes draft")
	}
	if addCmd["clip_id"] != "clip_9001" || addCmd["time_unit"] != "beats" {
		t.Fatalf("add clip/unit = %v/%v, want clip_9001/beats", addCmd["clip_id"], addCmd["time_unit"])
	}
	rows := mapRowsFromAny(addCmd["notes"])
	if len(rows) != 3 || rows[0]["velocity"] != 88 || rows[1]["start"] != 1.5 || rows[2]["length"] != 2.0 {
		t.Fatalf("add rows = %+v, want manifest geometry incl. velocity 88", rows)
	}

	// T3 复制语义：store 直读草稿仍在库且内容未动。
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("store.LoadIndex: %v", err)
	}
	if len(index.Drafts) != 1 || index.Drafts[0].AssetID != assetID || index.Drafts[0].ContainerLengthBeats != 8.0 {
		t.Fatalf("draft library after promote = %+v, want the same single draft intact", index.Drafts)
	}
	payloadPath := filepath.Join(scoredrafts.RootForAgentStore(roots.Agent), "items", assetID+".mid")
	if _, err := os.Stat(payloadPath); err != nil {
		t.Fatalf("draft payload must survive promote: %v", err)
	}
}

func TestPromoteScoreDraftRestDraftPromotesR14(t *testing.T) {
	h, _, store := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "四小节休止", nil, 4.0)
	assetID, _ := draft["asset_id"].(string)

	// 休止草稿：0 音符 + 显式容器 4 拍（T4/R14：insert_midi_clip 空容器路径，
	// 绝不触发 import_midi_to_track 的零音符拒绝）。
	kernel := promoteScriptedKernel(4.0, nil, "clip_9002")
	h.kernel = kernel

	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd":             "promote_score_draft",
		"asset_id":        assetID,
		"target_track_id": "1008",
	}, nil, "test")
	if result["status"] != "ok" {
		t.Fatalf("rest promote failed: %v", result["error"])
	}
	if result["rest_promote"] != true || result["promoted"] != true {
		t.Fatalf("rest receipt = %v, want promoted rest draft", result)
	}
	for _, cmd := range kernel.commands {
		if cmd["cmd"] == "add_midi_notes" {
			t.Fatal("rest draft must not issue add_midi_notes")
		}
	}
	var insertCmd map[string]any
	for _, cmd := range kernel.commands {
		if cmd["cmd"] == "insert_midi_clip" {
			insertCmd = cmd
		}
	}
	if insertCmd == nil || insertCmd["length_beats"] != 4.0 || insertCmd["source_file_kind"] != "midi" {
		t.Fatalf("rest insert = %+v, want explicit container 4 + midi kind", insertCmd)
	}
	if remaining, _ := store.LoadIndex(); len(remaining.Drafts) != 1 {
		t.Fatalf("rest draft must remain in the library (T3): %d rows", len(remaining.Drafts))
	}
}

func TestPromoteScoreDraftRefusesBlockedAndPlaceholder(t *testing.T) {
	h, _, store := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "被标记草稿", promoteFixtureNotes(), 8.0)
	assetID, _ := draft["asset_id"].(string)

	// R12：往 index 原样写 unknown_fields 标记（模拟未来版本条目）。
	if err := storeEnsureUnknownFlag(store, assetID); err != nil {
		t.Fatalf("marking unknown_fields: %v", err)
	}
	kernel := &fakeKernelClient{}
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": assetID, "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "promotion_blocked") {
		t.Fatalf("blocked promote result = %v, want honest refusal", result)
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("blocked promote must not write the kernel: %+v", kernel.commands)
	}

	// 空占位（container 0）：无可转正容器，诚实拒绝。
	empty := savePromoteFixtureDraft(t, h, "空占位", nil, 0.0)
	result, _ = h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": empty["asset_id"], "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "empty placeholder") {
		t.Fatalf("placeholder promote result = %v, want honest refusal", result)
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("placeholder promote must not write the kernel: %+v", kernel.commands)
	}
}

// storeEnsureUnknownFlag rewrites index.json adding unknown_fields=true to the
// target entry (test-only future-version simulation; R12).
func storeEnsureUnknownFlag(store *scoredrafts.Store, assetID string) error {
	index, err := store.LoadIndex()
	if err != nil {
		return err
	}
	for i := range index.Drafts {
		if index.Drafts[i].AssetID == assetID {
			index.Drafts[i].UnknownFields = true
			break
		}
	}
	return storeReplaceIndexForTest(store, index)
}

// storeReplaceIndexForTest persists a mutated index document (test-only;
// writes stay inside the t.TempDir store root).
func storeReplaceIndexForTest(store *scoredrafts.Store, index scoredrafts.DraftIndex) error {
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(store.Root, scoredrafts.IndexFileName), append(data, '\n'), 0o600)
}

// storeReplacePayloadForTest overwrites one draft payload and syncs the index
// hash/size (test-only; used to simulate a hand-synchronized payload whose
// manifest note_count drifted).
func storeReplacePayloadForTest(h *Harness, assetID string, payload []byte) error {
	roots, ok := projectstore.Current()
	if !ok {
		return errors.New("no active project store")
	}
	store := scoredrafts.New(scoredrafts.RootForAgentStore(roots.Agent), roots.ProjectUUID)
	if err := os.WriteFile(filepath.Join(store.Root, "items", assetID+".mid"), payload, 0o600); err != nil {
		return err
	}
	index, err := store.LoadIndex()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	for i := range index.Drafts {
		if index.Drafts[i].AssetID == assetID {
			index.Drafts[i].ContentSHA256 = hex.EncodeToString(sum[:])
			index.Drafts[i].SizeBytes = int64(len(payload))
		}
	}
	return storeReplaceIndexForTest(store, index)
}

func TestPromoteScoreDraftNoteCountMismatchRefuses(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "计数漂移草稿", promoteFixtureNotes(), 8.0)
	assetID, _ := draft["asset_id"].(string)

	// 载荷被外部改写成 2 音符 SMF 且 manifest 哈希同步改写（模拟手工同步但
	// note_count 字段漏改）：解码计数≠manifest note_count → 拒绝。
	spec := scoredrafts.DraftSpec{
		AssetID: assetID, DisplayName: "计数漂移草稿",
		TimeSignature: scoredrafts.TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:      96.0, ContainerLengthBeats: 8.0, NoteCount: 3,
	}
	payload, err := encodeScoreDraftSMF([]scoreDraftNote{
		{Pitch: 60, Velocity: 100, StartBeats: 0, LengthBeats: 1},
		{Pitch: 64, Velocity: 100, StartBeats: 1, LengthBeats: 1},
	}, spec)
	if err != nil {
		t.Fatalf("encoding drift payload: %v", err)
	}
	if err := storeReplacePayloadForTest(h, assetID, payload); err != nil {
		t.Fatalf("rewriting payload: %v", err)
	}

	kernel := &fakeKernelClient{}
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": assetID, "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "note_count") {
		t.Fatalf("count-mismatch promote result = %v, want honest refusal", result)
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("count-mismatch promote must not write the kernel: %+v", kernel.commands)
	}
}

func TestPromoteScoreDraftMultiTempoRefusesBeforeWrite(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "多段tempo工程草稿", promoteFixtureNotes(), 8.0)

	kernel := &fakeKernelClient{replies: []map[string]any{
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 2}},
	}}
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "tempo_setting_count") {
		t.Fatalf("multi-tempo result = %v, want honest refusal", result)
	}
	for _, cmd := range kernel.commands {
		if cmd["cmd"] == "insert_midi_clip" || cmd["cmd"] == "add_midi_notes" {
			t.Fatalf("multi-tempo refusal must happen before any write: %+v sent", cmd)
		}
	}
}

func TestPromoteScoreDraftReadBackMismatchFailsHonestly(t *testing.T) {
	h, _, store := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "回读漂移草稿", promoteFixtureNotes(), 8.0)
	assetID, _ := draft["asset_id"].(string)

	// 音符几何漂移：回读第 2 音符 pitch 被改成 65。
	kernel := promoteScriptedKernel(8.0, promoteFixtureNotes(), "clip_9003")
	h.kernel = kernel
	kernel.replies[4] = map[string]any{"status": "ok", "notes": []any{
		map[string]any{"id": "note_1", "pitch": 60, "start": 0.0, "length": 1.0, "velocity": 88},
		map[string]any{"id": "note_2", "pitch": 65, "start": 1.5, "length": 0.5, "velocity": 100},
		map[string]any{"id": "note_3", "pitch": 67, "start": 2.0, "length": 2.0, "velocity": 100},
	}}
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": assetID, "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" {
		t.Fatalf("mismatched read-back must fail honestly: %v", result)
	}
	if result["failed_step"] != "read_back_notes" || result["clip_id"] != "clip_9003" || result["promoted"] != false {
		t.Fatalf("partial-write disclosure = %v, want failed_step=read_back_notes + clip id + promoted=false", result)
	}
	// T3：失败也不消耗草稿。
	if remaining, err := store.LoadIndex(); err != nil || len(remaining.Drafts) != 1 {
		t.Fatalf("draft must survive a failed promote: %v %v", err, remaining)
	}
}

func TestPromoteScoreDraftLengthMismatchFailsHonestly(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "容器漂移草稿", promoteFixtureNotes(), 8.0)

	// 长度漂移：回读 length_seconds 对应 12 拍而非 8（模拟 max 推导复活）。
	kernel := promoteScriptedKernel(12.0, promoteFixtureNotes(), "clip_9004")
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || result["failed_step"] != "read_back_length" {
		t.Fatalf("length drift result = %v, want failed_step=read_back_length", result)
	}
	if !strings.Contains(fmt.Sprint(result["error"]), "container_length_beats") {
		t.Fatalf("length drift error must name the container contract: %v", result["error"])
	}
}

func TestPromoteScoreDraftNameResolutionAndAmbiguity(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "选轨草稿", promoteFixtureNotes(), 8.0)

	// 名称精确解析（含忽略大小写回退）。
	kernel := promoteScriptedKernel(8.0, promoteFixtureNotes(), "clip_9005")
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_name": "旋律轨",
	}, nil, "test")
	if result["status"] != "ok" || result["track_id"] != "1007" {
		t.Fatalf("name-resolved promote = %v, want track 1007", result)
	}

	// 歧义名：两行同名（精确匹配即冲突）→ 诚实拒绝，不猜。
	ambiguous := &fakeKernelClient{replies: []map[string]any{
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 1}},
		{"status": "ok", "tracks": []any{
			map[string]any{"track_id": "1007", "track_name": "Audio 1"},
			map[string]any{"track_id": "1009", "track_name": "Audio 1"},
		}},
	}}
	h.kernel = ambiguous
	result, _ = h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_name": "Audio 1",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "ambiguous") {
		t.Fatalf("ambiguous name result = %v, want honest refusal", result)
	}
	for _, cmd := range ambiguous.commands {
		if cmd["cmd"] == "insert_midi_clip" {
			t.Fatal("ambiguous name must refuse before any write")
		}
	}

	// 未知名：拒绝猜。
	unknown := &fakeKernelClient{replies: []map[string]any{
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 1}},
		{"status": "ok", "tracks": []any{map[string]any{"track_id": "1007", "track_name": "旋律轨"}}},
	}}
	h.kernel = unknown
	result, _ = h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_name": "不存在的轨",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "matches no known track_id") {
		t.Fatalf("unknown name result = %v, want honest refusal", result)
	}
}

func TestPromoteScoreDraftKernelStepFailureDiscloses(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	draft := savePromoteFixtureDraft(t, h, "内核拒草稿", promoteFixtureNotes(), 8.0)

	// insert 被内核拒绝（如轨型不可挂 clip）：诚实 error，无半假成功。
	kernel := &fakeKernelClient{replies: []map[string]any{
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 1}},
		{"status": "ok", "tracks": []any{map[string]any{"track_id": "1007", "track_name": "旋律轨"}}},
		{"status": "error", "error": "insert_midi_clip: engine refused to create clip"},
	}}
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "insert_midi_clip rejected") {
		t.Fatalf("insert rejection result = %v, want honest error", result)
	}

	// add 步失败：已建 clip id 必须披露（partial-write honesty）。
	addFail := &fakeKernelClient{replies: []map[string]any{
		{"status": "ok", "music_context": map[string]any{"tempo_bpm": 120.0, "tempo_setting_count": 1}},
		{"status": "ok", "tracks": []any{map[string]any{"track_id": "1007", "track_name": "旋律轨"}}},
		{"status": "ok", "new_clip_id": "clip_9006"},
		{"status": "error", "error": "add_midi_notes: engine refused note"},
	}}
	h.kernel = addFail
	result, _ = h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": draft["asset_id"], "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || result["failed_step"] != "add_midi_notes" || result["clip_id"] != "clip_9006" {
		t.Fatalf("add failure disclosure = %v, want failed_step + created clip id", result)
	}
}

func TestPromoteScoreDraftUnknownAssetHonest(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)
	kernel := &fakeKernelClient{}
	h.kernel = kernel
	result, _ := h.invokeLocal(t.Context(), promoteDraftSpecFor(t), map[string]any{
		"cmd": "promote_score_draft", "asset_id": "draft_ffffffffffffffff", "target_track_id": "1007",
	}, nil, "test")
	if result["status"] != "error" || !strings.Contains(fmt.Sprint(result["error"]), "not found") {
		t.Fatalf("unknown asset result = %v, want honest error", result)
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("unknown asset must not touch the kernel: %+v", kernel.commands)
	}
}
