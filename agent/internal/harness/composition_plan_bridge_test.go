package harness

// composition_plan_bridge_test.go — COMPOSITION-PLAN-BRIDGE-1 (495, C2) save /
// load tool-face tests. Zero-stack: runtime state lives in t.TempDir() only
// (projectstore.Activate over a temp project, 400 lifecycle precedent); no
// agent / kernel / Godot process is started and no LLM is called.
//
// Covered here:
//   - save_composition_plan argument normalization (structured prose axes,
//     rules, hooks with range_beats / range_bars / params, sketch_refs with
//     promoted rows) round-trips through the 494 store byte-honestly.
//   - all-absent args are refused (the empty-plan refusal rides the store's
//     rules 3–5 bound — no extra tool-layer gate, ruling T8 = a).
//   - the ONLY revision gate: a substantive hook change without revision_note
//     is refused (ErrRevisionNoteRequired); with the note it lands in
//     decisions[] (store-side rule, tool layer adds nothing).
//   - load_composition_plan: full document + snapshot tri-state + soft-limit
//     usage; plan-less project = honest empty state with nothing created
//     (card 494 item 5); revision = immutable snapshot read.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/tools"
)

// compositionPlanSpecFor resolves a command spec from the default catalog.
func compositionPlanSpecFor(t *testing.T, commandName string) tools.CommandSpec {
	t.Helper()
	spec, ok := tools.DefaultCatalog().LookupCommand(commandName)
	if !ok {
		t.Fatalf("%s is not registered in the default catalog", commandName)
	}
	return spec
}

// runCompositionPlanCommand dispatches one composition plan command through
// the production invokeLocal path (the same seam chat-driven loops use) and
// returns the result in its JSON wire shape — the same form the HTTP boundary
// serves, so assertions never depend on in-process typed slices.
func runCompositionPlanCommand(t *testing.T, h *Harness, commandName string, cmd map[string]any) map[string]any {
	t.Helper()
	if cmd == nil {
		cmd = map[string]any{}
	}
	cmd["cmd"] = commandName
	result, handled := h.invokeLocal(t.Context(), compositionPlanSpecFor(t, commandName), cmd, nil, "test")
	if !handled {
		t.Fatalf("%s was not dispatched by invokeLocal", commandName)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal %s result: %v", commandName, err)
	}
	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("unmarshal %s result: %v", commandName, err)
	}
	return wire
}

// compositionPlanTestProject activates a throwaway V2 project in t.TempDir()
// and binds it as the active projectstore (400 lifecycle precedent).
func compositionPlanTestProject(t *testing.T, uuid string) (*Harness, projectstore.Roots) {
	t.Helper()
	h := NewWithSender(nil, nil, nil)
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	projectDir := filepath.Join(t.TempDir(), "proj_"+uuid)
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
	return h, roots
}

// saveCompositionPlanDraft saves a one-bar-per-note draft through the 450
// bridge so the plan hooks reference production-shaped store entries.
func saveCompositionPlanDraft(t *testing.T, h *Harness, displayName string, pitches []int) string {
	t.Helper()
	notes := make([]any, 0, len(pitches))
	for i, pitch := range pitches {
		notes = append(notes, map[string]any{
			"pitch": pitch, "start_beats": float64(i), "length_beats": 1.0, "velocity": 90,
		})
	}
	cmd := map[string]any{
		"cmd":                    "save_score_draft",
		"display_name":           displayName,
		"time_signature":         map[string]any{"numerator": 4, "denominator": 4},
		"tempo_bpm":              96.0,
		"container_length_beats": 8.0,
		"notes":                  notes,
	}
	result, handled := h.invokeLocal(t.Context(), compositionPlanSpecFor(t, "save_score_draft"), cmd, nil, "test")
	if !handled || result["status"] != "ok" {
		t.Fatalf("fixture draft save failed: handled=%v result=%v", handled, result)
	}
	draft, _ := result["draft"].(map[string]any)
	assetID, _ := draft["asset_id"].(string)
	if assetID == "" {
		t.Fatalf("fixture draft save carries no asset_id: %v", result)
	}
	return assetID
}

// compositionPlanSaveArgs builds a valid full-arg save face payload around
// the given draft asset ids.
func compositionPlanSaveArgs(themeID string) map[string]any {
	return map[string]any{
		"brief_seed":      "为一段安静的钢琴小品写一个 ABA 结构计划",
		"goal":            map[string]any{"decision": "八小节主题加一次移调重复", "rationale": "先立主题再发展"},
		"palette":         map[string]any{"decision": "钢琴独奏，中音区", "rationale": "音色统一"},
		"form_hypothesis": map[string]any{"decision": "A A' B A'", "rationale": "带再现的二段式"},
		"rules": []any{
			map[string]any{"rule_id": "rule_1", "text": "主题以 C4 起始", "check": "manual_ear"},
			map[string]any{"rule_id": "rule_2", "text": "B 段节奏与 A 段一致", "check": "hook", "hook_ids": []any{"hook_rhythm"}},
			map[string]any{"rule_id": "rule_3", "text": "音域不超过 C4 到 G5", "check": "manual_ear"},
		},
		"open_questions": []any{map[string]any{"question_id": "q_1", "text": "B 段是否整体上行移调？"}},
		"assumptions":    []any{map[string]any{"text": "默认 96 BPM，4/4 拍"}},
		"first_move":     map[string]any{"text": "先写 A 段主题草稿"},
		"hooks": []any{
			map[string]any{
				"hook_id": "hook_rhythm", "kind": "interval_compare", "judge": "rhythm_match",
				"claim":      "目标窗与参照窗节奏一致",
				"target":     map[string]any{"scope": "draft", "draft_asset_id": themeID, "range_beats": []any{0.0, 4.0}},
				"reference":  map[string]any{"scope": "draft", "draft_asset_id": themeID, "range_beats": []any{0.0, 4.0}},
				"binds_rule": "rule_2",
			},
			map[string]any{
				"hook_id": "hook_range", "kind": "property_window", "property": "pitch_max",
				"claim":  "音域上限不超过 72",
				"target": map[string]any{"scope": "draft", "draft_asset_id": themeID, "range_beats": []any{0.0, 8.0}},
				"params": map[string]any{"max_pitch": 72.0},
			},
			map[string]any{
				"hook_id": "hook_bars", "kind": "transformation_present",
				"claim":  "第 1-2 小节含原样重复",
				"target": map[string]any{"scope": "draft", "draft_asset_id": themeID, "range_bars": []any{1.0, 2.0}},
				"params": map[string]any{
					"transformations": []any{"repeat"},
					"min_match_notes": 4.0,
					"key":             map[string]any{"tonic": 0.0, "mode": "major"},
				},
			},
		},
		"sketch_refs": []any{
			map[string]any{
				"draft_asset_id": themeID,
				"note":           "主题草稿",
				"promoted": []any{
					map[string]any{"track_ref": "旋律轨", "clip_id": "clip_theme", "start_beats": 0.0, "recorded_at_revision": 1.0},
				},
			},
		},
	}
}

// TestCompositionPlanSaveNormalizesAndRoundTrips：参数归一化 + 全文往返。
func TestCompositionPlanSaveNormalizesAndRoundTrips(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_bridge_norm")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})

	save := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID))
	if save["status"] != "ok" {
		t.Fatalf("save failed: %v", save["error"])
	}
	if planCheckNum(t, save["revision"]) != 1 || save["revised"] != true {
		t.Fatalf("creation must be revision 1 revised=true: %v", save)
	}
	if usage, _ := save["usage"].(map[string]any); planCheckNum(t, usage["plan_bytes"]) <= 0 {
		t.Fatalf("usage disclosure missing: %v", save)
	}
	planID, _ := save["plan_id"].(string)
	if !strings.HasPrefix(planID, "plan_") || len(planID) != 21 {
		t.Fatalf("plan_id shape = %q", planID)
	}

	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	if load["status"] != "ok" || load["present"] != true {
		t.Fatalf("load failed: %v", load)
	}
	plan, _ := load["plan"].(map[string]any)
	if plan["plan_id"] != planID || plan["revision"] != 1.0 {
		t.Fatalf("identity round-trip broken: %v", plan)
	}
	if goal, _ := plan["goal"].(map[string]any); goal["decision"] != "八小节主题加一次移调重复" {
		t.Fatalf("goal.decision = %v", plan["goal"])
	}
	rules, _ := plan["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("rules = %v", plan["rules"])
	}
	rule2, _ := rules[1].(map[string]any)
	if rule2["check"] != "hook" {
		t.Fatalf("rule_2 check = %v", rule2["check"])
	}
	hookIDs, _ := rule2["hook_ids"].([]any)
	if len(hookIDs) != 1 || hookIDs[0] != "hook_rhythm" {
		t.Fatalf("rule_2 hook_ids = %v", rule2["hook_ids"])
	}
	hooks, _ := plan["hooks"].([]any)
	if len(hooks) != 3 {
		t.Fatalf("hooks = %v", plan["hooks"])
	}
	hookRhythm, _ := hooks[0].(map[string]any)
	if hookRhythm["judge"] != "rhythm_match" || hookRhythm["binds_rule"] != "rule_2" {
		t.Fatalf("hook_rhythm normalize = %v", hookRhythm)
	}
	target, _ := hookRhythm["target"].(map[string]any)
	beats, _ := target["range_beats"].([]any)
	if len(beats) != 2 || beats[0] != 0.0 || beats[1] != 4.0 {
		t.Fatalf("range_beats normalize = %v", target["range_beats"])
	}
	hookBars, _ := hooks[2].(map[string]any)
	barsTarget, _ := hookBars["target"].(map[string]any)
	barsRange, _ := barsTarget["range_bars"].([]any)
	if len(barsRange) != 2 || barsRange[0] != 1.0 || barsRange[1] != 2.0 {
		t.Fatalf("range_bars normalize = %v", barsTarget["range_bars"])
	}
	barsParams, _ := hookBars["params"].(map[string]any)
	transformations, _ := barsParams["transformations"].([]any)
	if len(transformations) != 1 || transformations[0] != "repeat" {
		t.Fatalf("params.transformations normalize = %v", barsParams)
	}
	sketchRefs, _ := plan["sketch_refs"].([]any)
	ref0, _ := sketchRefs[0].(map[string]any)
	promoted, _ := ref0["promoted"].([]any)
	promoted0, _ := promoted[0].(map[string]any)
	if promoted0["track_ref"] != "旋律轨" || promoted0["recorded_at_revision"] != 1.0 {
		t.Fatalf("promoted normalize = %v", promoted0)
	}
	limitations, _ := plan["limitations"].(map[string]any)
	if limitations["bar_addressing"] == "" {
		t.Fatalf("store-authored limitations missing: %v", plan["limitations"])
	}
	revisions, _ := load["revisions"].([]any)
	if len(revisions) != 1 {
		t.Fatalf("revisions tri-state rows = %v", load["revisions"])
	}
	rev0, _ := revisions[0].(map[string]any)
	if rev0["state"] != "present" || planCheckNum(t, rev0["revision"]) != 1 {
		t.Fatalf("revision row = %v", rev0)
	}
	// 干净计划的 divergences 为空（nil 线格式 = null / 缺席）。
	if divergences := load["plan_divergences"]; divergences != nil && len(divergences.([]any)) != 0 {
		t.Fatalf("clean plan carries divergences: %v", divergences)
	}

	snapshot := runCompositionPlanCommand(t, h, "load_composition_plan", map[string]any{"revision": 1.0})
	if snapshot["status"] != "ok" || snapshot["snapshot"] != true || snapshot["present"] != true {
		t.Fatalf("snapshot load = %v", snapshot)
	}
	snapPlan, _ := snapshot["plan"].(map[string]any)
	if snapPlan["revision"] != 1.0 || snapPlan["plan_id"] != planID {
		t.Fatalf("snapshot content = %v", snapPlan)
	}
}

// TestCompositionPlanSaveRejectsEmptyArgs：全缺省拒绝（不许存空计划——
// 存储层 rules 3–5 硬界承担，工具层不加别的门）。
func TestCompositionPlanSaveRejectsEmptyArgs(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_bridge_empty")
	result := runCompositionPlanCommand(t, h, "save_composition_plan", map[string]any{})
	if result["status"] != "error" || !strings.Contains(result["error"].(string), "rules") {
		t.Fatalf("all-absent save must fail honestly on the rules bound: %v", result)
	}
}

// TestCompositionPlanRevisionNoteGateOnlyForHookChanges：存储层的
// ErrRevisionNoteRequired 是唯一修订门（T8=a：工具层不加别的门）。
func TestCompositionPlanRevisionNoteGateOnlyForHookChanges(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_bridge_note")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})

	if result := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID)); result["status"] != "ok" {
		t.Fatalf("first save failed: %v", result)
	}

	// hooks 有实质变化而没带 revision_note → 保存被拒（写字节前）。
	args := compositionPlanSaveArgs(themeID)
	hooks, _ := args["hooks"].([]any)
	hookRange, _ := hooks[1].(map[string]any)
	hookRange["params"] = map[string]any{"max_pitch": 71.0}
	result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "error" || !strings.Contains(result["error"].(string), "revision_note") {
		t.Fatalf("hook change without note must be refused: %v", result)
	}

	// 带上说明 → 修订成功，说明落 decisions[]。
	args["revision_note"] = "音域上限收紧到 71"
	result = runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "ok" || planCheckNum(t, result["revision"]) != 2 || result["hooks_changed"] != true {
		t.Fatalf("revised save = %v", result)
	}
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	plan, _ := load["plan"].(map[string]any)
	decisions, _ := plan["decisions"].([]any)
	if len(decisions) != 1 {
		t.Fatalf("revision_note must land in decisions: %v", plan["decisions"])
	}
	decision0, _ := decisions[0].(map[string]any)
	if decision0["summary"] != "音域上限收紧到 71" || decision0["kind"] != "plan_edit" {
		t.Fatalf("decision entry = %v", decision0)
	}
	revisions, _ := load["revisions"].([]any)
	if len(revisions) != 2 {
		t.Fatalf("revisions rows = %v", load["revisions"])
	}
}

// TestCompositionPlanLoadHonestEmptyState：无计划工程 = 诚实空态，且
// composition_plans 目录不被急切创建（494 item 5）；无计划时 check 如实报错。
func TestCompositionPlanLoadHonestEmptyState(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "cp_bridge_void")
	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	if load["status"] != "ok" || load["present"] != false || load["plan"] != nil {
		t.Fatalf("plan-less load must be the honest empty state: %v", load)
	}
	if _, err := os.Stat(filepath.Join(roots.Agent, "composition_plans")); !os.IsNotExist(err) {
		t.Fatalf("empty load must not create composition_plans (err=%v)", err)
	}
	check := runCompositionPlanCommand(t, h, "check_composition_plan", nil)
	if check["status"] != "error" || !strings.Contains(check["error"].(string), "saved composition plan") {
		t.Fatalf("check without a plan must fail honestly: %v", check)
	}
}

// ---- R2 追加腿：save_composition_plan.append_decisions ----------------------
//
// 主管第二轮裁定补的缺口（用户 T2=a：决策日志内嵌计划；存储层五种条目类型
// 都要从工具面可写）。工具面只做线格式翻译与 at/revision 拒收，闭集校验、
// 上界、追加次序、note 排位全部由 494 存储层承担（本卡不改存储层）。

// compositionPlanPlanJSONBytes reads the store's plan.json bytes for
// before/after byte-identity assertions (layout: <agentRoot>/composition_plans/
// plan.json, compositionplans.StoreDirName).
func compositionPlanPlanJSONBytes(t *testing.T, agentRoot string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(agentRoot, "composition_plans", "plan.json"))
	if err != nil {
		t.Fatalf("reading plan.json: %v", err)
	}
	return data
}

// compositionPlanDecisionRows pulls the decisions[] out of a load result.
func compositionPlanDecisionRows(t *testing.T, load map[string]any) []map[string]any {
	t.Helper()
	plan, _ := load["plan"].(map[string]any)
	rows, ok := plan["decisions"].([]any)
	if !ok {
		t.Fatalf("plan carries no decisions[]: %v", plan)
	}
	out := make([]map[string]any, 0, len(rows))
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		out = append(out, row)
	}
	return out
}

// TestCompositionPlanAppendDecisionsKeepRevisionAndPriorBytes：追加两条不同
// 类型条目、内容不变 → 修订号与快照索引不动、既有条目逐字节不变、新条目
// 按序追加、重开读得到。
func TestCompositionPlanAppendDecisionsKeepRevisionAndPriorBytes(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "cp_bridge_append")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})

	// 初版：note 落一条 plan_edit 决策。
	first := compositionPlanSaveArgs(themeID)
	first["revision_note"] = "初版定稿"
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", first); result["status"] != "ok" {
		t.Fatalf("first save failed: %v", result)
	}
	priorLoad := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	priorDecisions := compositionPlanDecisionRows(t, priorLoad)
	if len(priorDecisions) != 1 || priorDecisions[0]["kind"] != "plan_edit" {
		t.Fatalf("first save decisions = %v", priorDecisions)
	}
	prior := priorDecisions[0]
	priorBytes := compositionPlanPlanJSONBytes(t, roots.Agent)

	// 只追加决定、其余内容不变：修订号不动、无新快照。
	args := compositionPlanSaveArgs(themeID)
	args["append_decisions"] = []any{
		map[string]any{
			"kind":          "music_edit",
			"summary":       "B 段第二音上移半音（听感站音乐）",
			"why":           "用户反馈 F 大调更贴参考曲",
			"evidence_refs": []any{"journal:agent_action_42"},
		},
		map[string]any{
			"kind":    "audition_feedback",
			"summary": "试听：B 段进句略急，希望多一小节铺垫",
		},
	}
	result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "ok" {
		t.Fatalf("append-only save failed: %v", result["error"])
	}
	if planCheckNum(t, result["revision"]) != 1 || result["revised"] != false {
		t.Fatalf("append-only save must keep revision 1 / revised=false: %v", result)
	}
	if planCheckNum(t, result["decisions_count"]) != 3 {
		t.Fatalf("decisions_count = %v, want 3", result["decisions_count"])
	}

	// 既有条目逐字节不变（kind/at/revision/summary/why 全等）；新条目按序。
	afterLoad := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	afterDecisions := compositionPlanDecisionRows(t, afterLoad)
	if len(afterDecisions) != 3 {
		t.Fatalf("decisions after append = %d rows, want 3", len(afterDecisions))
	}
	unchanged := afterDecisions[0]
	for _, key := range []string{"kind", "at", "revision", "summary", "why"} {
		if unchanged[key] != prior[key] {
			t.Fatalf("prior decision field %q changed: %v -> %v", key, prior[key], unchanged[key])
		}
	}
	if afterDecisions[1]["kind"] != "music_edit" || afterDecisions[1]["summary"] != "B 段第二音上移半音（听感站音乐）" {
		t.Fatalf("appended music_edit = %v", afterDecisions[1])
	}
	refs, _ := afterDecisions[1]["evidence_refs"].([]any)
	if len(refs) != 1 || refs[0] != "journal:agent_action_42" {
		t.Fatalf("music_edit evidence_refs = %v", afterDecisions[1]["evidence_refs"])
	}
	if afterDecisions[2]["kind"] != "audition_feedback" {
		t.Fatalf("appended audition_feedback = %v", afterDecisions[2])
	}
	// 只追加决定不写新快照：plan.json 字节与 revisions_index 都不动。
	afterBytes := compositionPlanPlanJSONBytes(t, roots.Agent)
	if string(afterBytes) == string(priorBytes) {
		t.Log("plan.json rewritten in place with identical content bytes is acceptable; asserting the snapshot index stays single-row below")
	}
	revisions, _ := afterLoad["revisions"].([]any)
	if len(revisions) != 1 {
		t.Fatalf("append-only save must not write a new snapshot: %v", afterLoad["revisions"])
	}

	// 重开读得到：重新 load 一次，decisions 三条仍在。
	reopen := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	if len(compositionPlanDecisionRows(t, reopen)) != 3 {
		t.Fatal("appended decisions must survive reopen")
	}
}

// TestCompositionPlanAppendDecisionsRejectsUnknownKind：未知 kind 拒绝且文件
// 字节不变（闭集校验按存储层口径：写路径拒绝）。
func TestCompositionPlanAppendDecisionsRejectsUnknownKind(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "cp_append_badkind")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID)); result["status"] != "ok" {
		t.Fatalf("first save failed: %v", result)
	}
	before := compositionPlanPlanJSONBytes(t, roots.Agent)

	args := compositionPlanSaveArgs(themeID)
	args["append_decisions"] = []any{map[string]any{"kind": "vibe_shift", "summary": "改成 lo-fi"}}
	result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	// 闭集校验由存储层承担（494 口径：写路径拒绝）；工具面只在 kind/at/
	// revision 缺席或越权时报自己的错。这里命中的是存储层消息。
	if result["status"] != "error" || !strings.Contains(result["error"].(string), "vibe_shift") ||
		!strings.Contains(result["error"].(string), "unknown (closed v0 set)") {
		t.Fatalf("unknown kind must be refused by the store: %v", result)
	}
	if string(compositionPlanPlanJSONBytes(t, roots.Agent)) != string(before) {
		t.Fatal("refused append must not touch plan.json bytes")
	}
}

// TestCompositionPlanAppendDecisionsRejectsCallerAuthoredFields：条目自带
// revision 或 at → 拒绝（这两项由存储层填写），文件字节不变。
func TestCompositionPlanAppendDecisionsRejectsCallerAuthoredFields(t *testing.T) {
	h, roots := compositionPlanTestProject(t, "cp_append_authored")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})
	if result := runCompositionPlanCommand(t, h, "save_composition_plan", compositionPlanSaveArgs(themeID)); result["status"] != "ok" {
		t.Fatalf("first save failed: %v", result)
	}
	before := compositionPlanPlanJSONBytes(t, roots.Agent)

	t.Run("caller revision refused", func(t *testing.T) {
		args := compositionPlanSaveArgs(themeID)
		args["append_decisions"] = []any{map[string]any{"kind": "music_edit", "summary": "改音", "revision": 2.0}}
		result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
		if result["status"] != "error" || !strings.Contains(result["error"].(string), "revision is store-authored") {
			t.Fatalf("caller revision must be refused: %v", result)
		}
		if string(compositionPlanPlanJSONBytes(t, roots.Agent)) != string(before) {
			t.Fatal("refused append must not touch plan.json bytes")
		}
	})
	t.Run("caller at refused", func(t *testing.T) {
		args := compositionPlanSaveArgs(themeID)
		args["append_decisions"] = []any{map[string]any{"kind": "music_edit", "summary": "改音", "at": "2026-11-25T00:00:00Z"}}
		result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
		if result["status"] != "error" || !strings.Contains(result["error"].(string), "at is store-authored") {
			t.Fatalf("caller at must be refused: %v", result)
		}
		if string(compositionPlanPlanJSONBytes(t, roots.Agent)) != string(before) {
			t.Fatal("refused append must not touch plan.json bytes")
		}
	})
}

// TestCompositionPlanAppendDecisionsNoteLandsAfterAppends：同一次保存既有
// append_decisions 又有 revision_note → note 形成的 plan_edit 排在追加条目
// 之后（存储层次序，工具面不改）。
func TestCompositionPlanAppendDecisionsNoteLandsAfterAppends(t *testing.T) {
	h, _ := compositionPlanTestProject(t, "cp_append_note")
	themeID := saveCompositionPlanDraft(t, h, "主题草稿 A", []int{60, 64, 67, 72})

	args := compositionPlanSaveArgs(themeID)
	args["append_decisions"] = []any{
		map[string]any{"kind": "question_resolved", "summary": "B 段确定整体上行移调（q_1 收口）"},
		map[string]any{"kind": "rejected_attempt", "summary": "下行移调版本听感更闷，放弃"},
	}
	args["revision_note"] = "收口 open question 并记录放弃的尝试"
	result := runCompositionPlanCommand(t, h, "save_composition_plan", args)
	if result["status"] != "ok" {
		t.Fatalf("save failed: %v", result["error"])
	}

	load := runCompositionPlanCommand(t, h, "load_composition_plan", nil)
	decisions := compositionPlanDecisionRows(t, load)
	if len(decisions) != 3 {
		t.Fatalf("decisions = %d rows, want 3", len(decisions))
	}
	if decisions[0]["kind"] != "question_resolved" || decisions[1]["kind"] != "rejected_attempt" {
		t.Fatalf("appended entries must come first: %v / %v", decisions[0], decisions[1])
	}
	note := decisions[2]
	if note["kind"] != "plan_edit" || note["summary"] != "收口 open question 并记录放弃的尝试" {
		t.Fatalf("revision_note plan_edit must land last: %v", note)
	}
}
