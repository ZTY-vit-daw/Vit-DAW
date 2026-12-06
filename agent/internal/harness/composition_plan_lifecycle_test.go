package harness

// composition_plan_lifecycle_test.go — 498 PLAN-LIFECYCLE-1: composition plan
// integration over the real project lifecycle paths, zero-stack. The plan
// store semantics themselves were pinned by compositionplans (494/497) and
// the tool face by composition_plan_bridge_test.go / composition_plan_check_test.go
// (495); this file runs the plan THROUGH the harness entry points (tool
// dispatch and project lifecycle commands) the way a real session would:
//
//	目标 1 (R6)  fork carries the plan, rebinds the identity, keeps snapshots
//	             present; the source project stays untouched — via the product
//	             fork path projectstore.ForkAgentStore (the same call
//	             save_as_folder performs; score_draft R5 precedent).
//	目标 2       forked projects evolve independently in both directions
//	             (child first, then source), via the save tool face.
//	目标 3       folder export (project.save_as_folder over Harness.Invoke with
//	             the folderExportKernel fake kernel, project_folder_export_test.go
//	             precedent) delivers a plan whose identity is the export target.
//	目标 4 (R7)  moving the whole project directory and reopening keeps the
//	             plan readable with every snapshot present (rebindRelocatedStore
//	             product path; score_draft R7 precedent).
//	目标 5 (T8=a) the revision-note protocol end to end: substantive hook
//	             changes without a revision_note are refused with bytes
//	             untouched (the store's ErrRevisionNoteRequired is the ONLY
//	             revision gate); with the note the revision lands and the note
//	             becomes a plan_edit decision — still enforced after a reopen.
//	目标 6       a broken check verdict blocks nothing (ruling T8 = a): saves
//	             and hook revisions proceed, the check stays disclosure-only.
//
// 测试纪律（AGENTS §10）：全部运行时状态写 t.TempDir()；不启动 agent/内核/
// Godot 进程，不调 LLM；需要内核的地方用零栈假发送端（folderExportKernel，
// composition_plan_check_test.go 同模式）；不触 sealed/holdout fixture 与
// 真实工程。本卡不改任何生产代码。

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"vit-daw-agent/internal/history"
	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/shadow"
)

// ---- 装置 helper（planLife 前缀，避免与既有测试 helper 重名）----------------

func planLifePlansDir(agentRoot string) string {
	return filepath.Join(agentRoot, "composition_plans")
}

func planLifeSnapshotPath(agentRoot string, revision int) string {
	return filepath.Join(planLifePlansDir(agentRoot), "revisions", "rev_"+strconv.Itoa(revision)+".json")
}

func planLifeReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return data
}

// planLifeSaveTwoRevisions saves revision 1, then a revision 2 that changes
// an assumption (hooks unchanged, so no revision_note is required) via the
// save tool face, and returns the stable plan_id.
func planLifeSaveTwoRevisions(t *testing.T, h *Harness, themeID string) string {
	t.Helper()
	save := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID))
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 1 {
		t.Fatalf("plan revision 1 save failed: %v", save)
	}
	planID, _ := save["plan_id"].(string)
	second := compositionPlanSaveArgs(themeID)
	assumptions, _ := second["assumptions"].([]any)
	second["assumptions"] = append(assumptions, map[string]any{"text": "第二版假设：B 段第四小节留半拍呼吸"})
	save = runCompositionPlanCommand(t, h, "save_composition_plan", second)
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 2 {
		t.Fatalf("plan revision 2 save failed: %v", save)
	}
	if save["plan_id"] != planID {
		t.Fatalf("plan_id changed across revisions: %q -> %q", planID, save["plan_id"])
	}
	return planID
}

// planLifeLoadActivatedPlan loads the active project's plan through the tool
// face and asserts present + identity + revision. Returns the plan wire map
// and the full load receipt.
func planLifeLoadActivatedPlan(t *testing.T, h *Harness, wantUUID, wantPlanID string, wantRevision float64) (map[string]any, map[string]any) {
	t.Helper()
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	if load["status"] != "ok" || load["present"] != true {
		t.Fatalf("load_composition_plan failed: %v", load)
	}
	plan, _ := load["plan"].(map[string]any)
	if plan == nil {
		t.Fatalf("load carries no plan document: %v", load)
	}
	if plan["project_uuid"] != wantUUID {
		t.Fatalf("plan project_uuid = %v, want %q", plan["project_uuid"], wantUUID)
	}
	if wantPlanID != "" && plan["plan_id"] != wantPlanID {
		t.Fatalf("plan_id = %v, want %q (identity must survive lifecycle moves)", plan["plan_id"], wantPlanID)
	}
	if planCheckNum(t, plan["revision"]) != wantRevision {
		t.Fatalf("plan revision = %v, want %v", plan["revision"], wantRevision)
	}
	return plan, load
}

// planLifeAssertAllSnapshotsPresent asserts the load receipt's snapshot
// tri-state: exactly wantRows revisions, every one present, none divergent.
func planLifeAssertAllSnapshotsPresent(t *testing.T, load map[string]any, wantRows int) {
	t.Helper()
	rows, _ := load["revisions"].([]any)
	if len(rows) != wantRows {
		t.Fatalf("revisions tri-state rows = %d, want %d: %v", len(rows), wantRows, load["revisions"])
	}
	for i, raw := range rows {
		row, _ := raw.(map[string]any)
		if row["state"] != "present" {
			t.Fatalf("revision row %d state = %v, want present (divergences: %v)", i, row["state"], row["divergences"])
		}
	}
}

func planLifeActivate(t *testing.T, projectPath, uuid string) projectstore.Roots {
	t.Helper()
	roots, _, err := projectstore.Activate(projectPath, uuid)
	if err != nil {
		t.Fatalf("activating %s (%s) failed: %v", projectPath, uuid, err)
	}
	return roots
}

// ---- 目标 1：分叉（R6）------------------------------------------------------

// TestCompositionPlanLifecycleForkCarriesPlanAndKeepsSnapshotsPresent：两版
// 计划 → ForkAgentStore 分叉 → 子工程工具面读得到计划（身份重绑、plan_id 与
// 修订号不变、快照三态全部 present）；快照原字节携带（裁定 §四：
// rebindTree 跳过 composition_plans/revisions/）；源工程计划原样。
func TestCompositionPlanLifecycleForkCarriesPlanAndKeepsSnapshotsPresent(t *testing.T) {
	h, sourceRoots := compositionPlanTestProject(t, "vitproj_cp_lc_src")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	planID := planLifeSaveTwoRevisions(t, h, themeID)

	sourcePlanBytes := compositionPlanPlanJSONBytes(t, sourceRoots.Agent)
	sourceSnapshots := map[int][]byte{
		1: planLifeReadFile(t, planLifeSnapshotPath(sourceRoots.Agent, 1)),
		2: planLifeReadFile(t, planLifeSnapshotPath(sourceRoots.Agent, 2)),
	}

	childPath := filepath.Join(filepath.Dir(sourceRoots.ProjectPath), "child", "song.vit")
	if err := os.MkdirAll(filepath.Dir(childPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childPath, []byte("vit"), 0o644); err != nil {
		t.Fatal(err)
	}
	childAgentRoot, err := projectstore.ForkAgentStore(sourceRoots.ProjectPath, "vitproj_cp_lc_src", childPath, "vitproj_cp_lc_child")
	if err != nil {
		t.Fatalf("ForkAgentStore failed (fork carrying must be zero-code): %v", err)
	}
	childRoots, err := projectstore.Resolve(childPath, "vitproj_cp_lc_child")
	if err != nil {
		t.Fatal(err)
	}
	if childRoots.Agent != childAgentRoot {
		t.Fatalf("fork returned %q, want resolved agent root %q", childAgentRoot, childRoots.Agent)
	}

	// fork 不得触碰源工程（R6 前置）：plan.json 与两份快照字节都不变。
	if after := compositionPlanPlanJSONBytes(t, sourceRoots.Agent); !bytes.Equal(sourcePlanBytes, after) {
		t.Fatal("source plan.json changed during fork (fork must copy, never mutate the source)")
	}
	for revision, before := range sourceSnapshots {
		if after := planLifeReadFile(t, planLifeSnapshotPath(sourceRoots.Agent, revision)); !bytes.Equal(before, after) {
			t.Fatalf("source snapshot rev_%d.json changed during fork", revision)
		}
	}

	// 子工程：工具面读得到计划；project_uuid 是新工程的；plan_id 与修订号
	// 不变；快照三态全部 present。
	planLifeActivate(t, childPath, "vitproj_cp_lc_child")
	_, load := planLifeLoadActivatedPlan(t, h, "vitproj_cp_lc_child", planID, 2)
	planLifeAssertAllSnapshotsPresent(t, load, 2)

	// 快照原字节携带：子工程的 rev_1/rev_2 与源逐字节一致。
	for revision, before := range sourceSnapshots {
		childSnapshot := planLifeReadFile(t, planLifeSnapshotPath(childRoots.Agent, revision))
		if !bytes.Equal(before, childSnapshot) {
			t.Fatalf("child snapshot rev_%d.json is not byte-identical to the parent's (ruling §四: revisions/ must not be rebound)", revision)
		}
	}

	// 快照读回（revision=1 的不可变快照读）在子工程照常。
	snapshot := runCompositionPlanCommand(t, h, "load_composition_plan", map[string]any{"revision": 1.0})
	if snapshot["status"] != "ok" || snapshot["snapshot"] != true || snapshot["present"] != true {
		t.Fatalf("child snapshot read failed: %v", snapshot)
	}

	// 源工程计划在分叉后经工具面照常读：身份与修订号原样。
	planLifeActivate(t, sourceRoots.ProjectPath, "vitproj_cp_lc_src")
	planLifeLoadActivatedPlan(t, h, "vitproj_cp_lc_src", planID, 2)
}

// ---- 目标 2：各自独立演进 ----------------------------------------------------

// TestCompositionPlanLifecycleForkedProjectsEvolveIndependently：子工程经工具
// 面再存一版 → 源工程修订号与快照三态不变、plan.json 字节仍是 fork 前的；
// 反过来源工程再存一版 → 子工程不动。
func TestCompositionPlanLifecycleForkedProjectsEvolveIndependently(t *testing.T) {
	h, sourceRoots := compositionPlanTestProject(t, "vitproj_cp_evo_src")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	planID := planLifeSaveTwoRevisions(t, h, themeID)
	sourcePlanBytes := compositionPlanPlanJSONBytes(t, sourceRoots.Agent)

	childPath := filepath.Join(filepath.Dir(sourceRoots.ProjectPath), "branch", "song.vit")
	if err := os.MkdirAll(filepath.Dir(childPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childPath, []byte("vit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := projectstore.ForkAgentStore(sourceRoots.ProjectPath, "vitproj_cp_evo_src", childPath, "vitproj_cp_evo_child"); err != nil {
		t.Fatalf("ForkAgentStore failed: %v", err)
	}

	// 子工程演进：修订 2 → 3（hooks 未变，改 assumptions，无 note 合法）。
	planLifeActivate(t, childPath, "vitproj_cp_evo_child")
	third := compositionPlanSaveArgs(themeID)
	assumptions, _ := third["assumptions"].([]any)
	third["assumptions"] = append(assumptions,
		map[string]any{"text": "子工程假设一：B 段用弦乐铺底"},
		map[string]any{"text": "子工程假设二：结尾在第四小节收束"},
	)
	save := runCompositionPlanCommand(t, h, "save_composition_plan", third)
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 3 {
		t.Fatalf("child revision 3 save failed: %v", save)
	}

	// 源工程不动：Activate 回源，修订号仍 2、快照仍 2 行全 present、
	// plan.json 字节仍是 fork 前的。
	planLifeActivate(t, sourceRoots.ProjectPath, "vitproj_cp_evo_src")
	_, sourceLoad := planLifeLoadActivatedPlan(t, h, "vitproj_cp_evo_src", planID, 2)
	planLifeAssertAllSnapshotsPresent(t, sourceLoad, 2)
	if after := compositionPlanPlanJSONBytes(t, sourceRoots.Agent); !bytes.Equal(sourcePlanBytes, after) {
		t.Fatal("source plan.json changed while the forked child evolved (R6 isolation)")
	}

	// 反向：源工程演进 2 → 3，子工程必须不动。
	next := compositionPlanSaveArgs(themeID)
	goal, _ := next["goal"].(map[string]any)
	goal["decision"] = "八小节主题加两次移调重复（源工程演进）"
	save = runCompositionPlanCommand(t, h, "save_composition_plan", next)
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 3 {
		t.Fatalf("source revision 3 save failed: %v", save)
	}

	// 子工程仍是自己的修订 3、3 行快照全 present。
	planLifeActivate(t, childPath, "vitproj_cp_evo_child")
	_, childLoad := planLifeLoadActivatedPlan(t, h, "vitproj_cp_evo_child", planID, 3)
	planLifeAssertAllSnapshotsPresent(t, childLoad, 3)
}

// ---- 目标 3：文件夹导出 ------------------------------------------------------

// TestCompositionPlanLifecycleFolderExportCarriesPlanUnderTargetIdentity：
// 经 harness 的 project.save_as_folder 工具（folderExportKernel 假内核，导出
// 路径内部走 ForkAgentStore）得到的工程带着计划，身份是导出目标的；快照
// 原字节携带；源工程计划不被导出改动。
func TestCompositionPlanLifecycleFolderExportCarriesPlanUnderTargetIdentity(t *testing.T) {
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

	// 源工程：草稿 + 两版计划（工具面，无内核）。
	h := NewWithSender(nil, nil, nil)
	sourceRoots, err := projectstore.Resolve(sourcePath, "vitproj_cp_exp_src")
	if err != nil {
		t.Fatal(err)
	}
	planLifeActivate(t, sourcePath, "vitproj_cp_exp_src")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	planID := planLifeSaveTwoRevisions(t, h, themeID)
	sourcePlanBytes := compositionPlanPlanJSONBytes(t, sourceRoots.Agent)

	// 经工具分派做文件夹导出（save_as_folder 既是 fork 又是导出）。
	project := shadow.New(nil)
	project.Initialize(map[string]any{"project_path": sourcePath, "project_uuid": "vitproj_cp_exp_src"})
	kernel := &folderExportKernel{targetUUID: "vitproj_cp_exp_dst", mediaPath: audioPath}
	hExport := NewWithSender(kernel, project, nil)
	if _, err := hExport.ActivateProjectStore(sourcePath, "vitproj_cp_exp_src"); err != nil {
		t.Fatal(err)
	}
	if _, err := history.EnsureWorkingSession(sourcePath, "vitproj_cp_exp_src"); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(root, "Portable")
	response, err := hExport.Invoke(t.Context(), InvokeRequest{
		Tool:      "project.save_as_folder",
		Confirmed: true,
		Args: map[string]any{
			"directory_path": targetDir,
			"media_policy":   "copy_referenced_audio",
		},
	})
	if err != nil {
		t.Fatalf("folder export failed: %v", err)
	}
	if response.Status != "ok" || firstString(response.Result, "status") != "ok" {
		t.Fatalf("folder export response = %+v / %#v", response, response.Result)
	}
	if firstString(response.Result, "project_uuid") != "vitproj_cp_exp_dst" {
		t.Fatalf("export receipt identity = %v, want vitproj_cp_exp_dst", response.Result["project_uuid"])
	}

	// 源工程计划不被导出改动。
	if after := compositionPlanPlanJSONBytes(t, sourceRoots.Agent); !bytes.Equal(sourcePlanBytes, after) {
		t.Fatal("source plan.json changed during folder export")
	}

	// 导出得到的工程：agent store 可读，计划身份是导出目标。
	targetPath := filepath.Join(targetDir, "source.vit")
	targetRoots, err := projectstore.Resolve(targetPath, "vitproj_cp_exp_dst")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projectstore.Load(targetRoots); err != nil {
		t.Fatalf("exported agent store manifest unreadable: %v", err)
	}
	planLifeActivate(t, targetPath, "vitproj_cp_exp_dst")
	_, load := planLifeLoadActivatedPlan(t, hExport, "vitproj_cp_exp_dst", planID, 2)
	planLifeAssertAllSnapshotsPresent(t, load, 2)

	// 快照原字节与源一致。
	for revision := 1; revision <= 2; revision++ {
		source := planLifeReadFile(t, planLifeSnapshotPath(sourceRoots.Agent, revision))
		exported := planLifeReadFile(t, planLifeSnapshotPath(targetRoots.Agent, revision))
		if !bytes.Equal(source, exported) {
			t.Fatalf("exported snapshot rev_%d.json is not byte-identical to the source's", revision)
		}
	}
}

// ---- 目标 4：移动目录（R7）--------------------------------------------------

// TestCompositionPlanLifecycleRelocatedProjectReopensPlanWithSnapshotsPresent：
// 整个工程目录移动后重开（产品路径 rebindRelocatedStore），计划读得到、
// 身份保持、快照全部 present。
func TestCompositionPlanLifecycleRelocatedProjectReopensPlanWithSnapshotsPresent(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "vitproj_cp_mov")
	projectDir := filepath.Dir(roots.ProjectPath)
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	planID := planLifeSaveTwoRevisions(t, h, themeID)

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

	// reopen（Ensure→Load 路径失配 → rebindRelocatedStore）。
	reopenedRoots := planLifeActivate(t, filepath.Join(movedDir, "song.vit"), "vitproj_cp_mov")
	manifestAfter, err := projectstore.Load(reopenedRoots)
	if err != nil {
		t.Fatal(err)
	}
	if !manifestAfter.CreatedAt.Equal(manifestBefore.CreatedAt) {
		t.Fatalf("agent store manifest was recreated instead of rebound: created_at %v -> %v", manifestBefore.CreatedAt, manifestAfter.CreatedAt)
	}

	// 计划读得到、身份保持、快照全部 present。
	_, load := planLifeLoadActivatedPlan(t, h, "vitproj_cp_mov", planID, 2)
	planLifeAssertAllSnapshotsPresent(t, load, 2)
}

// ---- 目标 5：修订协议端到端（T8 = a）----------------------------------------

// TestCompositionPlanLifecycleRevisionNoteGateEndToEnd：hooks 有实质变化的
// 修订不带 revision_note → 工具返回诚实错误（存储层 ErrRevisionNoteRequired），
// plan.json 与既有快照字节不变；带了 → 修订号 +1，decisions[] 多一条
// plan_edit；重开工程后协议照常。
func TestCompositionPlanLifecycleRevisionNoteGateEndToEnd(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "vitproj_cp_note")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})

	if save := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID)); save["status"] != "ok" {
		t.Fatalf("first save failed: %v", save)
	}
	planBytesBefore := compositionPlanPlanJSONBytes(t, roots.Agent)
	snapshotOneBefore := planLifeReadFile(t, planLifeSnapshotPath(roots.Agent, 1))

	// hooks 有实质变化而没带 revision_note → 保存被拒（写字节前）。
	args := compositionPlanSaveArgs(themeID)
	hooks, _ := args["hooks"].([]any)
	hookRange, _ := hooks[1].(map[string]any)
	hookRange["params"] = map[string]any{"max_pitch": 71.0}
	result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "error" || !strings.Contains(result["error"].(string), "revision_note") {
		t.Fatalf("hook change without note must be refused: %v", result)
	}
	if after := compositionPlanPlanJSONBytes(t, roots.Agent); !bytes.Equal(planBytesBefore, after) {
		t.Fatal("refused save must not touch plan.json bytes")
	}
	if after := planLifeReadFile(t, planLifeSnapshotPath(roots.Agent, 1)); !bytes.Equal(snapshotOneBefore, after) {
		t.Fatal("refused save must not touch revision snapshot bytes")
	}

	// 带上说明 → 修订号 +1，说明落 decisions[]（kind=plan_edit）。
	args["revision_note"] = "音域上限收紧到 71"
	result = runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "ok" || planCheckNum(t, result["revision"]) != 2 || result["hooks_changed"] != true {
		t.Fatalf("revised save = %v", result)
	}
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	plan, _ := load["plan"].(map[string]any)
	decisions, _ := plan["decisions"].([]any)
	if len(decisions) != 1 {
		t.Fatalf("decisions = %v, want exactly one plan_edit entry", plan["decisions"])
	}
	decision0, _ := decisions[0].(map[string]any)
	if decision0["kind"] != "plan_edit" || decision0["summary"] != "音域上限收紧到 71" {
		t.Fatalf("decision entry = %v", decision0)
	}
	planLifeAssertAllSnapshotsPresent(t, load, 2)

	// 生命周期端到端：关闭再重开工程，协议照常——重开后的 hooks 修订仍走
	// 同一门，带 note 的修订照常落快照。
	projectstore.Deactivate()
	planLifeActivate(t, roots.ProjectPath, "vitproj_cp_note")

	args3 := compositionPlanSaveArgs(themeID)
	hooks3, _ := args3["hooks"].([]any)
	hookRange3, _ := hooks3[1].(map[string]any)
	hookRange3["params"] = map[string]any{"max_pitch": 70.0}
	result = runCompositionPlanCommand(t, h, "save_composition_plan", args3)
	if result["status"] != "error" || !strings.Contains(result["error"].(string), "revision_note") {
		t.Fatalf("post-reopen hook change without note must still be refused: %v", result)
	}
	args3["revision_note"] = "重开后再次收紧到 70"
	result = runCompositionPlanCommand(t, h, "save_composition_plan", args3)
	if result["status"] != "ok" || planCheckNum(t, result["revision"]) != 3 {
		t.Fatalf("post-reopen revised save = %v", result)
	}
	reload := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	reloadPlan, _ := reload["plan"].(map[string]any)
	reloadDecisions, _ := reloadPlan["decisions"].([]any)
	if len(reloadDecisions) != 2 {
		t.Fatalf("decisions after the second revision = %d, want 2", len(reloadDecisions))
	}
	planLifeAssertAllSnapshotsPresent(t, reload, 3)
}

// ---- 目标 6：核对结果不拦人 --------------------------------------------------

// TestCompositionPlanLifecycleCheckBrokenDoesNotBlockSaves：check 给出
// broken 之后，保存与修订照常进行（T8 = a：没有硬门），check 保持
// disclosure-only。
func TestCompositionPlanLifecycleCheckBrokenDoesNotBlockSaves(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "vitproj_cp_gate")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	hotID := saveCompositionPlanDraft(t, h, "超高草稿", []int{62, 66, 69, 74})

	args := compositionPlanSaveArgs(themeID)
	hooks, _ := args["hooks"].([]any)
	hookRange, _ := hooks[1].(map[string]any)
	hookRange["target"] = map[string]any{"scope": "draft", "draft_asset_id": hotID, "range_beats": []any{0.0, 8.0}}
	if save := runCompositionPlanCommand(t, h, "save_composition_plan", args); save["status"] != "ok" {
		t.Fatalf("plan save failed: %v", save)
	}

	// 核对给出 broken（74 > 72）。
	check := runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "ok" {
		t.Fatalf("check failed: %v", check["error"])
	}
	brokenHook := planCheckHookResult(t, check, "hook_range")
	if brokenHook["verdict"] != "broken" {
		t.Fatalf("hook_range verdict = %v, want broken (74 > 72)", brokenHook["verdict"])
	}

	// broken 之后保存照常：内容修订（hooks 与当前计划一致——target 保持
	// hotID——无 note 合法）→ 修订 2。
	hotTarget := map[string]any{"scope": "draft", "draft_asset_id": hotID, "range_beats": []any{0.0, 8.0}}
	contentChange := compositionPlanSaveArgs(themeID)
	hooksC, _ := contentChange["hooks"].([]any)
	hookRangeC, _ := hooksC[1].(map[string]any)
	hookRangeC["target"] = hotTarget
	goal, _ := contentChange["goal"].(map[string]any)
	goal["decision"] = "八小节主题加一次移调重复（核对 broken 后照常修订）"
	save := runCompositionPlanCommand(t, h, "save_composition_plan", contentChange)
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 2 {
		t.Fatalf("save after a broken check must proceed (no hard gate): %v", save)
	}

	// broken 之后修订照常：hooks 实质变化（上限 72 → 75）带 note → 修订 3。
	hooksChange := compositionPlanSaveArgs(themeID)
	hooks2, _ := hooksChange["hooks"].([]any)
	hookRange2, _ := hooks2[1].(map[string]any)
	hookRange2["target"] = hotTarget
	hookRange2["params"] = map[string]any{"max_pitch": 75.0}
	hooksChange["revision_note"] = "上限放宽到 75（听感站了音乐）"
	save = runCompositionPlanCommand(t, h, "save_composition_plan", hooksChange)
	if save["status"] != "ok" || planCheckNum(t, save["revision"]) != 3 || save["hooks_changed"] != true {
		t.Fatalf("hook revision after a broken check must proceed: %v", save)
	}

	// 披露面持续可用：再核对一次照常跑，broken 如实披露、不升级为错误。
	check = runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "ok" {
		t.Fatalf("check must stay disclosure-only after revisions: %v", check)
	}
	summary := planCheckSummary(t, check)
	if planCheckNum(t, summary["broken"]) < 1 {
		t.Fatalf("broken verdict must stay disclosed: %v", summary)
	}
}
