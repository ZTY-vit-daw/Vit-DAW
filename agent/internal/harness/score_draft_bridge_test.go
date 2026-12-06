package harness

// score_draft_bridge_test.go — SCORE-DRAFT-BRIDGE-1 (400 子卡 5.2) 工具面
// 测试。覆盖：
//   - catalog 注册面（四命令/tool 名/RiskConfirm 档位沿 import 先例/MutatesProject=false）
//   - invokeLocal 分发面（unbound 工程诚实报错；catalog 解析可达）
//   - save→list→load→delete 往返（R1/R2 面上的工具面回读、身份稳定 R3 面、
//     休止草稿 §3.5、SMF meta 与 manifest 对齐零 divergence §3.4）
//   - fail-honest 入参拒绝（bad pitch/负 start/零长/velocity 越界/拍号/缺显式
//     container/tempo）
//
// 测试卫生（AGENTS §10）：全部运行时状态写 t.TempDir()（projectstore.Activate
// 进隔离目录 + Deactivate 清理），不触源码树/真实工程/sealed fixtures；
// 本卡零真实栈占用（453 生命周期腿覆盖 fork/移目录集成）。

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/scoredrafts"
	"vit-daw-agent/internal/tools"
)

func newScoreDraftTestHarness(t *testing.T) (*Harness, projectstore.Roots, *scoredrafts.Store) {
	t.Helper()
	h := NewWithSender(nil, nil, nil)
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	projectPath := filepath.Join(t.TempDir(), "song.vit")
	if err := os.WriteFile(projectPath, []byte("vit"), 0o644); err != nil {
		t.Fatal(err)
	}
	roots, _, err := projectstore.Activate(projectPath, "vitproj_score_draft_bridge")
	if err != nil {
		t.Fatal(err)
	}
	store := scoredrafts.New(scoredrafts.RootForAgentStore(roots.Agent), roots.ProjectUUID)
	return h, roots, store
}

func scoreDraftSpecFor(t *testing.T, commandName string) tools.CommandSpec {
	t.Helper()
	spec, ok := tools.DefaultCatalog().LookupCommand(commandName)
	if !ok {
		t.Fatalf("%s is not registered in the default catalog", commandName)
	}
	return spec
}

func TestScoreDraftCommandsRegisteredWithImportPrecedentRisk(t *testing.T) {
	catalog := tools.DefaultCatalog()

	wantTool := map[string]string{
		"list_score_drafts":  "score_draft.list",
		"save_score_draft":   "score_draft.save",
		"load_score_draft":   "score_draft.load",
		"delete_score_draft": "score_draft.delete",
	}
	wantRisk := map[string]tools.RiskLevel{
		"list_score_drafts":  tools.RiskDirect,
		"load_score_draft":   tools.RiskDirect,
		"save_score_draft":   tools.RiskConfirm,
		"delete_score_draft": tools.RiskConfirm,
	}
	for commandName, toolName := range wantTool {
		spec, ok := catalog.LookupCommand(commandName)
		if !ok {
			t.Fatalf("%s is not registered", commandName)
		}
		if spec.ToolName != toolName {
			t.Fatalf("%s tool name = %q, want %q", commandName, spec.ToolName, toolName)
		}
		if _, ok := catalog.LookupTool(toolName); !ok {
			t.Fatalf("%s tool lookup failed", toolName)
		}
		if spec.RiskLevel != wantRisk[commandName] {
			t.Fatalf("%s risk = %q, want %q (import_midi_to_track precedent for mutating pair)", commandName, spec.RiskLevel, wantRisk[commandName])
		}
		if spec.Category != "midi" {
			t.Fatalf("%s category = %q, want midi", commandName, spec.Category)
		}
		// 草稿写 V2 agent store、不进 working session/history（契约 §3.6）：
		// MutatesProject 必须为 false，避免 shouldAutoGoalBaseline 把草稿
		// 保存误升格为 project history checkpoint。
		if spec.MutatesProject {
			t.Fatalf("%s must not declare MutatesProject (drafts never touch the kernel project or history)", commandName)
		}
		wantConfirm := commandName == "save_score_draft" || commandName == "delete_score_draft"
		if spec.RequiresConfirmation != wantConfirm {
			t.Fatalf("%s RequiresConfirmation = %v, want %v", commandName, spec.RequiresConfirmation, wantConfirm)
		}
		if spec.RefreshAfter {
			t.Fatalf("%s must not request a kernel refresh (agent-local, zero kernel change)", commandName)
		}
	}
}

func TestScoreDraftCommandsDispatchedLocallyWhenUnbound(t *testing.T) {
	h := NewWithSender(nil, nil, nil)
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)

	for _, commandName := range []string{"list_score_drafts", "save_score_draft", "load_score_draft", "delete_score_draft"} {
		spec := scoreDraftSpecFor(t, commandName)
		cmd := map[string]any{"cmd": commandName}
		if commandName != "list_score_drafts" {
			cmd["asset_id"] = "draft_0123456789abcdef"
		}
		result, handled := h.invokeLocal(t.Context(), spec, cmd, nil, "test")
		if !handled {
			t.Fatalf("%s is not dispatched by invokeLocal (kernel would receive a draft command)", commandName)
		}
		if result["status"] != "error" {
			t.Fatalf("%s unbound-project result status = %v, want error", commandName, result["status"])
		}
		errText, _ := result["error"].(string)
		if !strings.Contains(errText, "active project") {
			t.Fatalf("%s unbound-project error = %q, want honest active-project failure", commandName, errText)
		}
	}
}

func TestScoreDraftResolveToolCallReachable(t *testing.T) {
	h := NewWithSender(nil, nil, nil)
	cmd, spec, err := h.resolveToolCall("score_draft.save", map[string]any{"display_name": "主题草稿"})
	if err != nil {
		t.Fatalf("resolveToolCall score_draft.save: %v", err)
	}
	if spec.CommandName != "save_score_draft" {
		t.Fatalf("resolved command = %q, want save_score_draft", spec.CommandName)
	}
	if cmd["cmd"] != "save_score_draft" {
		t.Fatalf("resolved cmd key = %v, want save_score_draft", cmd["cmd"])
	}
}

func TestScoreDraftSaveListLoadDeleteRoundTrip(t *testing.T) {
	h, roots, store := newScoreDraftTestHarness(t)

	// save（新建）：3 音符、4/4、90bpm、容器 8 拍。
	saveResult, handled := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "八小节主题",
		"time_signature":         map[string]any{"numerator": 4, "denominator": 4},
		"tempo_bpm":              90.0,
		"container_length_beats": 8.0,
		"notes": []any{
			map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0, "velocity": 88},
			map[string]any{"pitch": 64, "start_beats": 1.5, "length_beats": 0.5},
			map[string]any{"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
		},
		"source_note": "workbench buffer",
	}, nil, "test")
	if !handled {
		t.Fatal("save_score_draft not dispatched by invokeLocal")
	}
	if saveResult["status"] != "ok" {
		t.Fatalf("save failed: %v", saveResult["error"])
	}
	draft, _ := saveResult["draft"].(map[string]any)
	assetID, _ := draft["asset_id"].(string)
	if matched, _ := regexp.MatchString(`^draft_[0-9a-f]{16}$`, assetID); !matched {
		t.Fatalf("asset_id %q does not match the stable id format", assetID)
	}
	if draft["note_count"] != 3 {
		t.Fatalf("note_count = %v, want 3", draft["note_count"])
	}
	if draft["container_length_beats"] != 8.0 {
		t.Fatalf("container_length_beats = %v, want 8 (verbatim)", draft["container_length_beats"])
	}
	if draft["promotion_blocked"] != false {
		t.Fatalf("fresh draft must not be promotion-blocked: %v", draft["promotion_blocked"])
	}

	// 文件面：items/<id>.mid 与 index.json 落在 store 根（R1 面上验证）。
	payloadPath := filepath.Join(scoredrafts.RootForAgentStore(roots.Agent), "items", assetID+".mid")
	payloadBytes, err := os.ReadFile(payloadPath)
	if err != nil {
		t.Fatalf("payload file missing after save: %v", err)
	}
	sum := sha256.Sum256(payloadBytes)
	if draft["content_sha256"] != hex.EncodeToString(sum[:]) {
		t.Fatalf("content_sha256 does not match the payload bytes")
	}

	// list：Verify 三态 present + 用量披露。
	listResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "list_score_drafts"), map[string]any{"cmd": "list_score_drafts"}, nil, "test")
	if listResult["status"] != "ok" {
		t.Fatalf("list failed: %v", listResult["error"])
	}
	if listResult["count"] != 1 {
		t.Fatalf("list count = %v, want 1", listResult["count"])
	}
	rows, _ := listResult["drafts"].([]map[string]any)
	if len(rows) != 1 {
		t.Fatalf("list rows = %d, want 1", len(rows))
	}
	if rows[0]["state"] != "present" {
		t.Fatalf("row state = %v, want present", rows[0]["state"])
	}
	if _, hasDivergences := rows[0]["divergences"]; hasDivergences {
		t.Fatalf("aligned manifest/SMF meta must not produce divergences: %v", rows[0]["divergences"])
	}

	// load：manifest 权威字段 + SMF 解码音符往返（工作台缓冲形状）。
	loadResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "load_score_draft"), map[string]any{"cmd": "load_score_draft", "asset_id": assetID}, nil, "test")
	if loadResult["status"] != "ok" {
		t.Fatalf("load failed: %v", loadResult["error"])
	}
	payload, _ := loadResult["payload"].(map[string]any)
	if payload["division"] != scoreDraftSMFDivision {
		t.Fatalf("payload division = %v, want %d", payload["division"], scoreDraftSMFDivision)
	}
	// SMF tempo meta 是整数微秒（60000000/bpm 四舍五入）：载荷回读 tempo 带
	// 编码舍入误差（scoredrafts verify 的 0.5% 容差同源）；manifest 侧的
	// tempo_bpm 仍是权威快照（§3.4），必须精确。
	if loadDraft, _ := loadResult["draft"].(map[string]any); loadDraft["tempo_bpm"] != 90.0 {
		t.Fatalf("manifest tempo_bpm = %v, want 90 (authoritative)", loadDraft["tempo_bpm"])
	}
	if payloadTempo, _ := payload["tempo_bpm"].(float64); math.Abs(payloadTempo-90.0) > 0.05 {
		t.Fatalf("payload tempo = %v, want within 0.05 bpm of 90", payloadTempo)
	}
	signature, _ := payload["time_signature"].(map[string]any)
	if signature["numerator"] != 4 || signature["denominator"] != 4 {
		t.Fatalf("payload signature = %v, want 4/4", signature)
	}
	noteRows, _ := payload["notes"].([]map[string]any)
	wantNotes := []map[string]any{
		{"pitch": 60, "velocity": 88, "start_beats": 0.0, "length_beats": 1.0},
		{"pitch": 64, "velocity": 100, "start_beats": 1.5, "length_beats": 0.5},
		{"pitch": 67, "velocity": 100, "start_beats": 2.0, "length_beats": 2.0},
	}
	if len(noteRows) != len(wantNotes) {
		t.Fatalf("decoded notes = %d, want %d", len(noteRows), len(wantNotes))
	}
	for i, want := range wantNotes {
		got := noteRows[i]
		if got["pitch"] != want["pitch"] || got["velocity"] != want["velocity"] ||
			got["start_beats"] != want["start_beats"] || got["length_beats"] != want["length_beats"] {
			t.Fatalf("decoded notes[%d] = %v, want %v", i, got, want)
		}
	}

	// save（编辑）：同一 asset_id 身份稳定（R3 面）、容器 12 verbatim、哈希更新。
	editResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), map[string]any{
		"cmd":                    "save_score_draft",
		"asset_id":               assetID,
		"display_name":           "八小节主题",
		"time_signature":         "4/4",
		"tempo_bpm":              90.0,
		"container_length_beats": 12.0,
		"notes": []any{
			map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0},
			map[string]any{"pitch": 64, "start_beats": 1.5, "length_beats": 0.5},
			map[string]any{"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
			map[string]any{"pitch": 72, "start_beats": 4.0, "length_beats": 1.0},
		},
	}, nil, "test")
	if editResult["status"] != "ok" {
		t.Fatalf("edit save failed: %v", editResult["error"])
	}
	edited, _ := editResult["draft"].(map[string]any)
	if edited["asset_id"] != assetID {
		t.Fatalf("edit changed identity: %v -> %v", assetID, edited["asset_id"])
	}
	if edited["container_length_beats"] != 12.0 {
		t.Fatalf("edited container = %v, want 12 verbatim (never max(noteEnd,4))", edited["container_length_beats"])
	}
	if edited["note_count"] != 4 {
		t.Fatalf("edited note_count = %v, want 4", edited["note_count"])
	}
	if edited["content_sha256"] == draft["content_sha256"] {
		t.Fatal("edited payload must update content_sha256")
	}

	// delete：行+载荷删除，list 归零。
	deleteResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "delete_score_draft"), map[string]any{"cmd": "delete_score_draft", "asset_id": assetID}, nil, "test")
	if deleteResult["status"] != "ok" {
		t.Fatalf("delete failed: %v", deleteResult["error"])
	}
	if deleteResult["remaining_draft_count"] != 0 {
		t.Fatalf("remaining = %v, want 0", deleteResult["remaining_draft_count"])
	}
	if _, err := os.Stat(payloadPath); !os.IsNotExist(err) {
		t.Fatalf("payload file must be removed by delete, stat err = %v", err)
	}
	listAfter, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "list_score_drafts"), map[string]any{"cmd": "list_score_drafts"}, nil, "test")
	if listAfter["count"] != 0 {
		t.Fatalf("list count after delete = %v, want 0", listAfter["count"])
	}

	// store 直读面复核：index 为空集（与工具面一致）。
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("store.LoadIndex: %v", err)
	}
	if len(index.Drafts) != 0 {
		t.Fatalf("store index rows = %d, want 0", len(index.Drafts))
	}
}

func TestScoreDraftRestDraftAndEmptyPlaceholderLegal(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)

	// 休止草稿（§3.5）：0 音符 + 容器 4 拍 = 合法。
	restResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "四小节休止",
		"time_signature":         "4/4",
		"tempo_bpm":              120.0,
		"container_length_beats": 4.0,
	}, nil, "test")
	if restResult["status"] != "ok" {
		t.Fatalf("rest draft save failed: %v", restResult["error"])
	}
	rest, _ := restResult["draft"].(map[string]any)
	if rest["note_count"] != 0 {
		t.Fatalf("rest draft note_count = %v, want 0", rest["note_count"])
	}

	// 空占位草稿：容器 0 = 合法占位。
	emptyResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "空草稿",
		"time_signature":         "4/4",
		"tempo_bpm":              120.0,
		"container_length_beats": 0.0,
	}, nil, "test")
	if emptyResult["status"] != "ok" {
		t.Fatalf("empty placeholder save failed: %v", emptyResult["error"])
	}

	listResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "list_score_drafts"), map[string]any{"cmd": "list_score_drafts"}, nil, "test")
	rows, _ := listResult["drafts"].([]map[string]any)
	if len(rows) != 2 {
		t.Fatalf("list rows = %d, want 2", len(rows))
	}
	for _, row := range rows {
		if row["state"] != "present" {
			t.Fatalf("rest/empty draft state = %v, want present", row["state"])
		}
	}

	// load 休止草稿：SMF 零 note-on、meta 对齐（零 divergence）。
	loadResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "load_score_draft"), map[string]any{"cmd": "load_score_draft", "asset_id": rest["asset_id"]}, nil, "test")
	if loadResult["status"] != "ok" {
		t.Fatalf("rest draft load failed: %v", loadResult["error"])
	}
	payload, _ := loadResult["payload"].(map[string]any)
	if notes, _ := payload["notes"].([]map[string]any); len(notes) != 0 {
		t.Fatalf("rest draft decoded notes = %d, want 0", len(notes))
	}
}

func TestScoreDraftSaveFailHonestInvalidArgs(t *testing.T) {
	h, _, _ := newScoreDraftTestHarness(t)

	base := func() map[string]any {
		return map[string]any{
			"cmd":                    "save_score_draft",
			"display_name":           "合法名",
			"time_signature":         "4/4",
			"tempo_bpm":              96.0,
			"container_length_beats": 4.0,
		}
	}
	cases := []struct {
		name    string
		mutate  func(cmd map[string]any)
		wantErr string
	}{
		{"missing_display_name", func(cmd map[string]any) { delete(cmd, "display_name") }, "display_name"},
		{"missing_tempo", func(cmd map[string]any) { delete(cmd, "tempo_bpm") }, "tempo_bpm"},
		{"zero_tempo", func(cmd map[string]any) { cmd["tempo_bpm"] = 0.0 }, "tempo_bpm"},
		{"missing_container", func(cmd map[string]any) { delete(cmd, "container_length_beats") }, "container_length_beats"},
		{"negative_container", func(cmd map[string]any) { cmd["container_length_beats"] = -1.0 }, "container_length_beats"},
		{"denominator_not_4", func(cmd map[string]any) { cmd["time_signature"] = "3/8" }, "denominator"},
		{"missing_time_signature", func(cmd map[string]any) { delete(cmd, "time_signature") }, "time_signature"},
		{"pitch_out_of_range", func(cmd map[string]any) {
			cmd["notes"] = []any{map[string]any{"pitch": 200, "start_beats": 0.0, "length_beats": 1.0}}
		}, "pitch"},
		{"negative_start", func(cmd map[string]any) {
			cmd["notes"] = []any{map[string]any{"pitch": 60, "start_beats": -0.5, "length_beats": 1.0}}
		}, "start_beats"},
		{"zero_length", func(cmd map[string]any) {
			cmd["notes"] = []any{map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 0.0}}
		}, "length_beats"},
		{"velocity_out_of_range", func(cmd map[string]any) {
			cmd["notes"] = []any{map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0, "velocity": 0}}
		}, "velocity"},
		{"missing_note_pitch", func(cmd map[string]any) {
			cmd["notes"] = []any{map[string]any{"start_beats": 0.0, "length_beats": 1.0}}
		}, "pitch"},
	}
	for _, tc := range cases {
		cmd := base()
		tc.mutate(cmd)
		result, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), cmd, nil, "test")
		if result["status"] != "error" {
			t.Fatalf("%s: status = %v, want honest error", tc.name, result["status"])
		}
		errText, _ := result["error"].(string)
		if !strings.Contains(errText, tc.wantErr) {
			t.Fatalf("%s: error %q does not mention %q", tc.name, errText, tc.wantErr)
		}
	}

	// 坏 asset_id（格式不符）与不存在的 asset_id（编辑目标缺失）。
	badID := base()
	badID["asset_id"] = "not-a-draft-id"
	result, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), badID, nil, "test")
	if result["status"] != "error" {
		t.Fatal("malformed asset_id must fail honestly")
	}
	missingID := base()
	missingID["asset_id"] = "draft_ffffffffffffffff"
	result, _ = h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), missingID, nil, "test")
	if result["status"] != "error" {
		t.Fatal("edit save against a nonexistent asset_id must fail honestly")
	}

	// load/delete 缺 asset_id。
	for _, commandName := range []string{"load_score_draft", "delete_score_draft"} {
		result, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, commandName), map[string]any{"cmd": commandName}, nil, "test")
		if result["status"] != "error" {
			t.Fatalf("%s without asset_id must fail honestly", commandName)
		}
	}
	// load 不存在的 asset_id：ErrDraftNotFound 诚实面。
	result, _ = h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "load_score_draft"), map[string]any{"cmd": "load_score_draft", "asset_id": "draft_ffffffffffffffff"}, nil, "test")
	if result["status"] != "error" {
		t.Fatal("load of unknown asset_id must fail honestly")
	}
}

func TestScoreDraftStoreIndexAnchorsAfterSave(t *testing.T) {
	h, roots, store := newScoreDraftTestHarness(t)

	saveResult, _ := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "锚点草稿",
		"time_signature":         map[string]any{"numerator": 4, "denominator": 4},
		"tempo_bpm":              72.0,
		"container_length_beats": 8.0,
		"notes": []any{
			map[string]any{"pitch": 55, "start_beats": 2.25, "length_beats": 0.75},
		},
	}, nil, "test")
	if saveResult["status"] != "ok" {
		t.Fatalf("save failed: %v", saveResult["error"])
	}
	draft, _ := saveResult["draft"].(map[string]any)

	// store 直读：index 条目契约字段（§3.1/§3.3/§3.4）。
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("store.LoadIndex: %v", err)
	}
	if len(index.Drafts) != 1 {
		t.Fatalf("index rows = %d, want 1", len(index.Drafts))
	}
	record := index.Drafts[0]
	if record.AssetID != draft["asset_id"] {
		t.Fatalf("index asset_id = %q, want %v", record.AssetID, draft["asset_id"])
	}
	if record.RelativePath != "items/"+record.AssetID+".mid" {
		t.Fatalf("relative_path = %q, want canonical items/<id>.mid (slash separated)", record.RelativePath)
	}
	if record.ContainerLengthBeats != 8.0 || record.NoteCount != 1 || record.TempoBPM != 72.0 {
		t.Fatalf("index geometry drifted: %+v", record)
	}
	if record.TimeSignature != (scoredrafts.TimeSignature{Numerator: 4, Denominator: 4}) {
		t.Fatalf("index signature = %+v, want 4/4", record.TimeSignature)
	}
	if index.ProjectUUID != roots.ProjectUUID {
		t.Fatalf("index project_uuid = %q, want %q (rebind key)", index.ProjectUUID, roots.ProjectUUID)
	}

	// store Verify：present 且 meta 对齐（SMF meta 与 manifest 一致 → 零披露）。
	verified, usage, err := store.Verify()
	if err != nil {
		t.Fatalf("store.Verify: %v", err)
	}
	if len(verified) != 1 || verified[0].State != scoredrafts.StatePresent {
		t.Fatalf("verify state = %+v, want single present", verified)
	}
	if len(verified[0].Divergences) != 0 || verified[0].SMFParseError != "" {
		t.Fatalf("aligned save must verify clean: divergences=%v parse=%q", verified[0].Divergences, verified[0].SMFParseError)
	}
	if usage.DraftCount != 1 || usage.HasOverLimit() {
		t.Fatalf("usage = %+v, want 1 draft under limits", usage)
	}
}
