package harness

// score_draft_lifecycle_test.go — SCORE-DRAFT-LIFECYCLE-1（400 子卡 5.4，453）：
// 草稿生命周期集成验证。覆盖 SCORE-DRAFT-CONTRACT-1（coord/runs/
// SCORE-DRAFT-CONTRACT-1/CONTRACT.md）§4 验收矩阵：
//
//	R5  save_as/fork 携带：projectstore.ForkAgentStore 整树复制 +
//	    rebindTree 改写 index.project_uuid；payload 字节一致；assetID
//	    集合不变；OriginProjectUUID 记来源。
//	R6  fork 后编辑隔离：子工程条目独立演进，源工程 index/payload 纹丝不动。
//	R7  移动工程目录 → reopen：rebindRelocatedStore 重绑后草稿全 present，
//	    相对引用无断链，index 无绝对路径残留。
//	R15 folder export（reference_only 与 copy_referenced_audio 各一次）：
//	    导出清单（package_manifest.v2.json 的 media 面）两 policy 下均不含
//	    草稿；回执与清单披露 T5=a 边界（453 授权的 export_v2 披露增量，
//	    ≤2 产品文件：export_v2.go + project_folder_export.go）。
//
// 判定性产出（卡面）：R5/R6/R7 的 fork/rebind 携带零产品代码成立——本文件
// 直接调用产品路径 projectstore.ForkAgentStore / projectstore.Activate
// （rebindRelocatedStore 挂在 Ensure→Load 路径失配分支）+ scoredrafts.Store
// 验证，断言不依赖任何 453 新增产品行为；"导出清单不含草稿"的边界在 453
// 之前已成立，R15 断言把它钉死为回归，新增的只有披露字段本身。
//
// 诚实边界说明（T5=a 与 fork 携带并存，写入回执依据）：save_as_folder 既是
// fork 又是导出——草稿库经 agent-store fork 腿随 .vit_agent/<uuid>/
// score_drafts/ 进入导出目录（契约 §3.2/§3.6 fork 语义，R5），但它不在导出
// 包清单（package_manifest 的 media 面）内、不参与 media policy（裁定 T5=a：
// export v1 不携带草稿）。披露语句两者都陈述。
//
// 测试卫生（AGENTS §10）：全部运行时状态写 t.TempDir()；folder export 走同包
// folderExportKernel fake kernel（零真实栈占用，内核腿由真栈卡覆盖）；不触
// sealed/holdout fixture、仓库样例工程与真实用户工程。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/history"
	"vit-daw-agent/internal/projectpackage"
	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/scoredrafts"
	"vit-daw-agent/internal/shadow"
)

const (
	lifecycleSourceUUID       = "vitproj_lc_source"
	lifecycleChildUUID        = "vitproj_lc_child"
	lifecycleMovedUUID        = "vitproj_lc_moved"
	lifecycleExportSourceUUID = "vitproj_lc_export_src"
	lifecycleExportTargetUUID = "vitproj_lc_export_dst"
)

// lifecycleProject 在隔离临时目录里激活一个带 agent store 的工程。
// 返回 harness、工程目录（song.vit 的父目录，移目录腿搬的就是它）、
// projectstore.Roots 与草稿 store 句柄。
func lifecycleProject(t *testing.T, dirName, uuid string) (*Harness, string, projectstore.Roots, *scoredrafts.Store) {
	t.Helper()
	h := NewWithSender(nil, nil, nil)
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	projectDir := filepath.Join(t.TempDir(), dirName)
	projectPath := filepath.Join(projectDir, "song.vit")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(projectPath, []byte("vit"), 0o644); err != nil {
		t.Fatal(err)
	}
	roots, _, err := projectstore.Activate(projectPath, uuid)
	if err != nil {
		t.Fatal(err)
	}
	store := scoredrafts.New(scoredrafts.RootForAgentStore(roots.Agent), roots.ProjectUUID)
	return h, projectDir, roots, store
}

// lifecycleSaveDraft 走 450 桥接工具面保存一条草稿（invokeLocal 分发，
// 全局 projectstore.Current() 决定落哪个库——R6 隔离腿靠切换 Activate 验证）。
func lifecycleSaveDraft(t *testing.T, h *Harness, cmd map[string]any) map[string]any {
	t.Helper()
	result, handled := h.invokeLocal(t.Context(), scoreDraftSpecFor(t, "save_score_draft"), cmd, nil, "test")
	if !handled {
		t.Fatal("save_score_draft not dispatched by invokeLocal")
	}
	if result["status"] != "ok" {
		t.Fatalf("save_score_draft failed: %v", result["error"])
	}
	draft, _ := result["draft"].(map[string]any)
	if draft == nil {
		t.Fatalf("save result carries no draft map: %#v", result)
	}
	return draft
}

func lifecycleNoteDraftCmd(assetID string) map[string]any {
	cmd := map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "八小节主题",
		"time_signature":         map[string]any{"numerator": 4, "denominator": 4},
		"tempo_bpm":              96.0,
		"container_length_beats": 8.0,
		"notes": []any{
			map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0, "velocity": 88},
			map[string]any{"pitch": 64, "start_beats": 1.5, "length_beats": 0.5},
			map[string]any{"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
		},
	}
	if assetID != "" {
		cmd["asset_id"] = assetID
	}
	return cmd
}

func lifecycleRestDraftCmd() map[string]any {
	return map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           "四拍休止",
		"time_signature":         map[string]any{"numerator": 3, "denominator": 4},
		"tempo_bpm":              72.0,
		"container_length_beats": 4.0,
	}
}

func lifecycleDraftID(t *testing.T, draft map[string]any) string {
	t.Helper()
	id, _ := draft["asset_id"].(string)
	if !strings.HasPrefix(id, "draft_") {
		t.Fatalf("draft id %q is not a stable asset id", id)
	}
	return id
}

func lifecyclePayloadPath(store *scoredrafts.Store, assetID string) string {
	return filepath.Join(store.Root, "items", assetID+".mid")
}

func lifecycleReadPayload(t *testing.T, store *scoredrafts.Store, assetID string) []byte {
	t.Helper()
	data, err := os.ReadFile(lifecyclePayloadPath(store, assetID))
	if err != nil {
		t.Fatalf("payload %s unreadable: %v", assetID, err)
	}
	return data
}

func lifecycleRecordMap(index scoredrafts.DraftIndex) map[string]scoredrafts.DraftRecord {
	byID := map[string]scoredrafts.DraftRecord{}
	for _, record := range index.Drafts {
		byID[record.AssetID] = record
	}
	return byID
}

// lifecycleRejectAbsolutePaths 巡检 index JSON 的全部字符串字段（§3.3：
// 禁绝对路径字段）并拒绝任何包含陈旧路径片段的值。
func lifecycleRejectAbsolutePaths(t *testing.T, raw []byte, forbiddenFragments ...string) {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("index.json is not valid JSON: %v", err)
	}
	var walk func(node any, path string)
	walk = func(node any, path string) {
		switch typed := node.(type) {
		case map[string]any:
			for key, child := range typed {
				walk(child, path+"."+key)
			}
		case []any:
			for i, child := range typed {
				walk(child, fmt.Sprintf("%s[%d]", path, i))
			}
		case string:
			if filepath.IsAbs(typed) {
				t.Fatalf("index field %s carries an absolute path %q (contract §3.3)", path, typed)
			}
			for _, fragment := range forbiddenFragments {
				if fragment != "" && strings.Contains(typed, fragment) {
					t.Fatalf("index field %s carries stale path fragment %q: %q", path, fragment, typed)
				}
			}
		}
	}
	walk(value, "$")
}

// TestScoreDraftLifecycleForkCarriesStoreRebindsIndexAndIsolatesEdits 验证
// R5（fork 携带+重绑）与 R6（fork 后编辑隔离）。fork 走产品路径
// projectstore.ForkAgentStore（save_as_folder 内部同款调用），子工程编辑走
// 450 桥接工具面——若两者任一需要产品代码才能携带/隔离，本测试即失败。
func TestScoreDraftLifecycleForkCarriesStoreRebindsIndexAndIsolatesEdits(t *testing.T) {
	h, _, sourceRoots, sourceStore := lifecycleProject(t, "source", lifecycleSourceUUID)

	noteDraft := lifecycleSaveDraft(t, h, lifecycleNoteDraftCmd(""))
	restDraft := lifecycleSaveDraft(t, h, lifecycleRestDraftCmd())
	noteID, restID := lifecycleDraftID(t, noteDraft), lifecycleDraftID(t, restDraft)
	sourceIDs := map[string]bool{noteID: true, restID: true}

	sourceIndexBefore, err := os.ReadFile(filepath.Join(sourceStore.Root, scoredrafts.IndexFileName))
	if err != nil {
		t.Fatalf("source index unreadable after saves: %v", err)
	}
	sourceIndexDoc, err := sourceStore.LoadIndex()
	if err != nil {
		t.Fatal(err)
	}
	if len(sourceIndexDoc.Drafts) != 2 {
		t.Fatalf("source library has %d drafts, want 2", len(sourceIndexDoc.Drafts))
	}
	if sourceIndexDoc.ProjectUUID != lifecycleSourceUUID {
		t.Fatalf("source index project_uuid = %q, want %q", sourceIndexDoc.ProjectUUID, lifecycleSourceUUID)
	}
	sourcePayloads := map[string][]byte{
		noteID: lifecycleReadPayload(t, sourceStore, noteID),
		restID: lifecycleReadPayload(t, sourceStore, restID),
	}

	// R5：save_as/fork——产品路径 ForkAgentStore（整树复制 + rebindTree）。
	childPath := filepath.Join(filepath.Dir(sourceRoots.ProjectPath), "child", "song.vit")
	if err := os.MkdirAll(filepath.Dir(childPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childPath, []byte("vit"), 0o644); err != nil {
		t.Fatal(err)
	}
	childAgentRoot, err := projectstore.ForkAgentStore(sourceRoots.ProjectPath, lifecycleSourceUUID, childPath, lifecycleChildUUID)
	if err != nil {
		t.Fatalf("ForkAgentStore failed (fork carrying must be zero-code): %v", err)
	}
	childRoots, err := projectstore.Resolve(childPath, lifecycleChildUUID)
	if err != nil {
		t.Fatal(err)
	}
	if childRoots.Agent != childAgentRoot {
		t.Fatalf("fork returned %q, want resolved agent root %q", childAgentRoot, childRoots.Agent)
	}
	childStore := scoredrafts.New(scoredrafts.RootForAgentStore(childRoots.Agent), lifecycleChildUUID)

	childIndex, err := childStore.LoadIndex()
	if err != nil {
		t.Fatalf("child index unreadable after fork: %v", err)
	}
	if childIndex.ProjectUUID != lifecycleChildUUID {
		t.Fatalf("child index project_uuid = %q, want %q (rebindTree must rewrite it)", childIndex.ProjectUUID, lifecycleChildUUID)
	}
	if len(childIndex.Drafts) != 2 {
		t.Fatalf("child library has %d drafts, want 2 (fork must carry the whole library)", len(childIndex.Drafts))
	}
	childByID := lifecycleRecordMap(childIndex)
	sourceByID := lifecycleRecordMap(sourceIndexDoc)
	for id := range sourceIDs {
		if childByID[id].AssetID == "" {
			t.Fatalf("child library lost draft %s (assetID set must survive the fork)", id)
		}
		source, child := sourceByID[id], childByID[id]
		if child.DisplayName != source.DisplayName ||
			child.TimeSignature != source.TimeSignature ||
			child.TempoBPM != source.TempoBPM ||
			child.ContainerLengthBeats != source.ContainerLengthBeats ||
			child.NoteCount != source.NoteCount ||
			child.ContentSHA256 != source.ContentSHA256 ||
			child.RelativePath != source.RelativePath {
			t.Fatalf("child record for %s diverges from source:\n  source %+v\n  child  %+v", id, source, child)
		}
		childPayload := lifecycleReadPayload(t, childStore, id)
		if !bytes.Equal(childPayload, sourcePayloads[id]) {
			t.Fatalf("child payload %s is not byte-identical to the source payload (R5)", id)
		}
	}
	childVerified, _, err := childStore.Verify()
	if err != nil {
		t.Fatal(err)
	}
	if len(childVerified) != 2 {
		t.Fatalf("child verify returned %d rows, want 2", len(childVerified))
	}
	for _, row := range childVerified {
		if row.State != scoredrafts.StatePresent {
			t.Fatalf("child draft %s state = %q after fork, want present (divergences: %v)", row.AssetID, row.State, row.Divergences)
		}
		if len(row.Divergences) != 0 {
			t.Fatalf("child draft %s carries divergences after fork: %v", row.AssetID, row.Divergences)
		}
	}
	childManifest, err := projectstore.Load(childRoots)
	if err != nil {
		t.Fatal(err)
	}
	if childManifest.OriginProjectUUID != lifecycleSourceUUID {
		t.Fatalf("child manifest OriginProjectUUID = %q, want source %q (R5: origin recorded)", childManifest.OriginProjectUUID, lifecycleSourceUUID)
	}

	// fork 不得触碰源工程（R5 侧面 + R6 前置）。
	sourceIndexAfterFork, err := os.ReadFile(filepath.Join(sourceStore.Root, scoredrafts.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sourceIndexBefore, sourceIndexAfterFork) {
		t.Fatal("source index.json changed during fork (fork must copy, never mutate the source)")
	}

	// R6：fork 后编辑子工程草稿（切换激活 store 到子工程，走桥接工具面）。
	if _, _, err := projectstore.Activate(childPath, lifecycleChildUUID); err != nil {
		t.Fatalf("activating the forked child project failed: %v", err)
	}
	edited := lifecycleSaveDraft(t, h, map[string]any{
		"cmd":                    "save_score_draft",
		"asset_id":               noteID,
		"display_name":           "八小节主题（子工程扩写）",
		"time_signature":         map[string]any{"numerator": 4, "denominator": 4},
		"tempo_bpm":              96.0,
		"container_length_beats": 12.0,
		"notes": []any{
			map[string]any{"pitch": 60, "start_beats": 0.0, "length_beats": 1.0, "velocity": 88},
			map[string]any{"pitch": 64, "start_beats": 1.5, "length_beats": 0.5},
			map[string]any{"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
			map[string]any{"pitch": 72, "start_beats": 4.0, "length_beats": 1.0},
			map[string]any{"pitch": 74, "start_beats": 5.0, "length_beats": 1.5},
		},
	})
	if lifecycleDraftID(t, edited) != noteID {
		t.Fatalf("edited draft id %q changed (identity must survive edits, §3.1)", edited["asset_id"])
	}
	if edited["container_length_beats"] != 12.0 {
		t.Fatalf("edited container_length_beats = %v, want 12 (verbatim, no max derivation)", edited["container_length_beats"])
	}

	// R6：源工程纹丝不动——index 字节与 payload 字节都与 fork 前一致。
	sourceIndexFinal, err := os.ReadFile(filepath.Join(sourceStore.Root, scoredrafts.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sourceIndexBefore, sourceIndexFinal) {
		t.Fatal("source index.json changed while editing the forked child (R6 isolation)")
	}
	if payload := lifecycleReadPayload(t, sourceStore, noteID); !bytes.Equal(payload, sourcePayloads[noteID]) {
		t.Fatal("source payload changed while editing the forked child (R6 isolation)")
	}

	// R6：子工程条目独立演进。
	childIndexAfter, err := childStore.LoadIndex()
	if err != nil {
		t.Fatal(err)
	}
	afterByID := lifecycleRecordMap(childIndexAfter)
	editedHash, _ := edited["content_sha256"].(string)
	if afterByID[noteID].ContainerLengthBeats != 12.0 || afterByID[noteID].NoteCount != 5 || afterByID[noteID].ContentSHA256 != editedHash {
		t.Fatalf("child edit did not evolve independently: %+v (want container 12, 5 notes, hash %s)", afterByID[noteID], editedHash)
	}
	if childPayload := lifecycleReadPayload(t, childStore, noteID); bytes.Equal(childPayload, sourcePayloads[noteID]) {
		t.Fatal("child payload still equals the source payload after the child edit (R6)")
	}
	if rest := afterByID[restID]; rest.ContainerLengthBeats != 4.0 || rest.NoteCount != 0 || rest.TempoBPM != 72.0 || rest.ContentSHA256 != sourceByID[restID].ContentSHA256 {
		t.Fatalf("child rest draft drifted without any edit: %+v", rest)
	}
}

// TestScoreDraftLifecycleRelocatedProjectReopensDrafts 验证 R7：整目录移动后
// reopen 走 rebindRelocatedStore，草稿全 present、相对引用无断链、index 无
// 绝对路径残留——零产品代码（Activate 的 Ensure→Load 失配分支即产品路径）。
func TestScoreDraftLifecycleRelocatedProjectReopensDrafts(t *testing.T) {
	h, projectDir, roots, store := lifecycleProject(t, "movable", lifecycleMovedUUID)

	noteDraft := lifecycleSaveDraft(t, h, lifecycleNoteDraftCmd(""))
	restDraft := lifecycleSaveDraft(t, h, lifecycleRestDraftCmd())
	noteID, restID := lifecycleDraftID(t, noteDraft), lifecycleDraftID(t, restDraft)
	payloads := map[string][]byte{
		noteID: lifecycleReadPayload(t, store, noteID),
		restID: lifecycleReadPayload(t, store, restID),
	}
	manifestBefore, err := projectstore.Load(roots)
	if err != nil {
		t.Fatal(err)
	}

	// 关闭工程并整目录移动。
	projectstore.Deactivate()
	movedDir := filepath.Join(filepath.Dir(projectDir), "moved")
	if err := os.Rename(projectDir, movedDir); err != nil {
		t.Fatalf("directory move failed: %v", err)
	}

	// reopen（产品路径：Ensure→Load 路径失配→rebindRelocatedStore）。
	reopenedRoots, _, err := projectstore.Activate(filepath.Join(movedDir, "song.vit"), lifecycleMovedUUID)
	if err != nil {
		t.Fatalf("reopen after relocation failed (rebindRelocatedStore leg): %v", err)
	}
	manifestAfter, err := projectstore.Load(reopenedRoots)
	if err != nil {
		t.Fatal(err)
	}
	if !manifestAfter.CreatedAt.Equal(manifestBefore.CreatedAt) {
		t.Fatalf("agent store manifest was recreated instead of rebound: created_at %v -> %v", manifestBefore.CreatedAt, manifestAfter.CreatedAt)
	}

	reopenedStore := scoredrafts.New(scoredrafts.RootForAgentStore(reopenedRoots.Agent), lifecycleMovedUUID)
	verified, _, err := reopenedStore.Verify()
	if err != nil {
		t.Fatal(err)
	}
	if len(verified) != 2 {
		t.Fatalf("reopened library has %d rows, want 2 (relocation must not lose drafts)", len(verified))
	}
	for _, row := range verified {
		if row.State != scoredrafts.StatePresent {
			t.Fatalf("relocated draft %s state = %q, want present (divergences: %v)", row.AssetID, row.State, row.Divergences)
		}
		if len(row.Divergences) != 0 || row.SMFParseError != "" {
			t.Fatalf("relocated draft %s carries disclosures: %v / %q", row.AssetID, row.Divergences, row.SMFParseError)
		}
		want := "items/" + row.AssetID + ".mid"
		if row.RelativePath != want {
			t.Fatalf("relocated relative_path = %q, want canonical %q (no broken references)", row.RelativePath, want)
		}
		if !bytes.Equal(lifecycleReadPayload(t, reopenedStore, row.AssetID), payloads[row.AssetID]) {
			t.Fatalf("relocated payload %s is not byte-identical", row.AssetID)
		}
	}

	// index 无绝对路径残留（§3.3），也不含旧目录片段。
	rawIndex, err := os.ReadFile(filepath.Join(reopenedStore.Root, scoredrafts.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	lifecycleRejectAbsolutePaths(t, rawIndex, projectDir, filepath.ToSlash(projectDir))
}

// TestScoreDraftLifecycleFolderExportExcludesDraftsFromManifestAndDiscloses
// 验证 R15：folder export 在 reference_only 与 copy_referenced_audio 两种
// media policy 下，导出清单（package_manifest.v2.json 的 media 面）均不含
// 草稿且回执/清单披露 T5=a 边界；同时钉死诚实边界——草稿库经 fork 腿仍在
// 导出目录的 agent store 内（rebind 后全 present）。零内核栈（fake kernel）。
func TestScoreDraftLifecycleFolderExportExcludesDraftsFromManifestAndDiscloses(t *testing.T) {
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	root := t.TempDir()
	sourcePath := filepath.Join(root, "source.vit")
	if err := os.WriteFile(sourcePath, []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	audioPath := filepath.Join(root, "vocal.wav")
	if err := os.WriteFile(audioPath, []byte("audio-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 源工程草稿库：1 音符草稿 + 1 休止草稿（走 450 桥接工具面）。
	h := NewWithSender(nil, nil, nil)
	sourceRoots, err := projectstore.Resolve(sourcePath, lifecycleExportSourceUUID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := projectstore.Activate(sourcePath, lifecycleExportSourceUUID); err != nil {
		t.Fatal(err)
	}
	noteDraft := lifecycleSaveDraft(t, h, lifecycleNoteDraftCmd(""))
	restDraft := lifecycleSaveDraft(t, h, lifecycleRestDraftCmd())
	sourceIDs := map[string]bool{lifecycleDraftID(t, noteDraft): true, lifecycleDraftID(t, restDraft): true}
	sourceIndexPath := filepath.Join(scoredrafts.RootForAgentStore(sourceRoots.Agent), scoredrafts.IndexFileName)
	sourceIndexBefore, err := os.ReadFile(sourceIndexPath)
	if err != nil {
		t.Fatal(err)
	}

	project := shadow.New(nil)
	project.Initialize(map[string]any{"project_path": sourcePath, "project_uuid": lifecycleExportSourceUUID})
	kernel := &folderExportKernel{targetUUID: lifecycleExportTargetUUID, mediaPath: audioPath}
	hExport := NewWithSender(kernel, project, nil)
	if _, err := hExport.ActivateProjectStore(sourcePath, lifecycleExportSourceUUID); err != nil {
		t.Fatal(err)
	}
	if _, err := history.EnsureWorkingSession(sourcePath, lifecycleExportSourceUUID); err != nil {
		t.Fatal(err)
	}

	for _, policy := range []string{projectpackage.MediaPolicyReferenceOnly, projectpackage.MediaPolicyCopyReferenced} {
		targetDir := filepath.Join(root, "Export_"+strings.ReplaceAll(policy, " ", "_"))
		response, err := hExport.Invoke(t.Context(), InvokeRequest{
			Tool:      "project.save_as_folder",
			Confirmed: true,
			Args: map[string]any{
				"directory_path": targetDir,
				"media_policy":   policy,
			},
		})
		if err != nil {
			t.Fatalf("folder export (%s) failed: %v", policy, err)
		}
		if response.Status != "ok" {
			t.Fatalf("folder export (%s) status = %s", policy, response.Status)
		}
		result := response.Result
		if firstString(result, "status") != "ok" || firstString(result, "media_policy") != policy {
			t.Fatalf("export receipt = %#v, want ok/%s", result, policy)
		}

		// R15 回执披露（453 增量）：T5=a 边界句 + 源库计数。
		disclosure := firstString(result, "score_drafts_disclosure")
		if disclosure == "" {
			t.Fatalf("export receipt (%s) carries no score_drafts_disclosure (T5=a requires the disclosure)", policy)
		}
		if !strings.Contains(disclosure, "2 score draft(s)") {
			t.Fatalf("disclosure must count the 2 source drafts (%s): %q", policy, disclosure)
		}
		if !strings.Contains(disclosure, "not bundled in the export package manifest") {
			t.Fatalf("disclosure must state the package-manifest boundary (%s): %q", policy, disclosure)
		}
		if !strings.Contains(disclosure, "agent-store fork") {
			t.Fatalf("disclosure must state the fork-carrying truth (%s): %q", policy, disclosure)
		}

		// 导出清单：media 面不含草稿（两 policy 同一断言）+ 清单披露字段。
		manifestBytes, err := os.ReadFile(filepath.Join(targetDir, "package_manifest.v2.json"))
		if err != nil {
			t.Fatalf("package manifest missing in %s: %v", targetDir, err)
		}
		var manifest projectpackage.ExportManifestV2
		if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
			t.Fatalf("package manifest not parseable: %v", err)
		}
		if manifest.SchemaVersion != projectpackage.ExportManifestSchemaV2 {
			t.Fatalf("manifest schema = %q, want %q", manifest.SchemaVersion, projectpackage.ExportManifestSchemaV2)
		}
		if manifest.MediaPolicy != policy {
			t.Fatalf("manifest media_policy = %q, want %q", manifest.MediaPolicy, policy)
		}
		if manifest.ScoreDraftsDisclosure != disclosure {
			t.Fatalf("manifest disclosure %q differs from the receipt disclosure %q (%s)", manifest.ScoreDraftsDisclosure, disclosure, policy)
		}
		if len(manifest.Media) == 0 {
			t.Fatalf("manifest (%s) lost the audio media rows (draft exclusion must not eat the media list)", policy)
		}
		for _, entry := range manifest.Media {
			if entry.Kind != "audio" {
				t.Fatalf("manifest (%s) media entry kind = %q, want audio only (drafts must not appear as media rows)", policy, entry.Kind)
			}
			joined := strings.ToLower(entry.SourcePath + " " + entry.TargetPath)
			if strings.Contains(joined, "score_draft") || strings.Contains(joined, ".mid") {
				t.Fatalf("manifest (%s) media entry references draft content: %+v", policy, entry)
			}
		}

		// 诚实边界：草稿库经 fork 腿随导出目录走（rebind 后全 present），
		// 但不属于导出包清单——两句披露合起来才是完整事实。
		targetProjectPath := filepath.Join(targetDir, "source.vit")
		targetRoots, err := projectstore.Resolve(targetProjectPath, lifecycleExportTargetUUID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := projectstore.Load(targetRoots); err != nil {
			t.Fatalf("exported agent store manifest unreadable (%s): %v", policy, err)
		}
		exportedStore := scoredrafts.New(scoredrafts.RootForAgentStore(targetRoots.Agent), lifecycleExportTargetUUID)
		exportedIndex, err := exportedStore.LoadIndex()
		if err != nil {
			t.Fatalf("exported draft index unreadable (%s): %v", policy, err)
		}
		if exportedIndex.ProjectUUID != lifecycleExportTargetUUID {
			t.Fatalf("exported index project_uuid = %q, want %q (fork rebind, %s)", exportedIndex.ProjectUUID, lifecycleExportTargetUUID, policy)
		}
		if len(exportedIndex.Drafts) != 2 {
			t.Fatalf("exported folder carries %d drafts, want 2 via the fork leg (%s)", len(exportedIndex.Drafts), policy)
		}
		for id := range sourceIDs {
			_ = lifecycleReadPayload(t, exportedStore, id) // 读失败即 fatal
		}
		exportedVerified, _, err := exportedStore.Verify()
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range exportedVerified {
			if row.State != scoredrafts.StatePresent {
				t.Fatalf("exported draft %s state = %q after fork rebind (%s)", row.AssetID, row.State, policy)
			}
		}

		// 导出不得触碰源库。
		sourceIndexNow, err := os.ReadFile(sourceIndexPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(sourceIndexBefore, sourceIndexNow) {
			t.Fatalf("source index.json changed during folder export (%s)", policy)
		}
	}
}
