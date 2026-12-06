package chat

// COMPOSITION-PLAN-INJECT-1 写入者测试：真存储（compositionplans + 活跃
// projectstore）→ 注入 payload 的契约面。全部运行时状态写 t.TempDir()，
// 不写源码树；projectstore 是进程级单例，沿用 d1/d2/d3 先例的
// Deactivate + Cleanup 纪律。

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/compositionplans"
	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/projectstore"
)

// compositionPlanTestSpec 构造一个满足存储层 v0 约束的计划（镜像 494 测试的
// validSpec 形状：3 rules + 3 hooks + 绑定对称）。
func compositionPlanTestSpec(draftID string) compositionplans.SaveSpec {
	return compositionplans.SaveSpec{
		BriefSeed: "为展演线写一首 8–16 小节的短曲。",
		Goal: compositionplans.Axis{
			Decision:  "8 小节主题 + 一次变化重复，共 16 小节。",
			Rationale: "展演场景需要 1 分钟内可感的完整陈述。",
		},
		Palette: compositionplans.PaletteAxis{
			Decision:  "五声音阶骨架（C 宫），动机 = 级进三音组。",
			Rationale: "五声骨架降低声部进行的出错面。",
		},
		FormHypothesis: compositionplans.Axis{
			Decision:  "A(1–8) A'(9–16)：A' 是 A 的移调重复。",
			Rationale: "先押最可核对的曲式假设。",
		},
		Rules: []compositionplans.Rule{
			{RuleID: "rule_1", Text: "主旋律全程限制在 C4–A5。", Rationale: "可演奏性。", Check: compositionplans.RuleCheckHook, HookIDs: []string{"hook_1"}},
			{RuleID: "rule_2", Text: "第 9–16 小节保持第 1–8 小节的节奏轮廓。", Check: compositionplans.RuleCheckHook, HookIDs: []string{"hook_2"}},
			{RuleID: "rule_3", Text: "终止感靠最后两小节的落音时值。", Check: compositionplans.RuleCheckManualEar},
		},
		OpenQuestions: []compositionplans.OpenQuestion{
			{QuestionID: "q_1", Text: "A' 是原调重复还是 +7 移调？"},
			{QuestionID: "q_2", Text: "伴奏轨用钢琴还是拨弦音色？"},
		},
		Assumptions: []compositionplans.Assumption{{Text: "默认单速度。"}},
		FirstMove:   compositionplans.FirstMove{Text: "先写 8 小节主旋律草稿。", SketchRef: draftID},
		Hooks: []compositionplans.Hook{
			{
				HookID: "hook_1", Kind: compositionplans.HookKindPropertyWindow, Claim: "主题音域 C4–A5",
				Target:    compositionplans.HookTarget{Scope: compositionplans.ScopeDraft, DraftAssetID: draftID, RangeBeats: &[2]float64{0, 32}},
				Property:  "pitch_range",
				Params:    map[string]any{"min_pitch": 60.0, "max_pitch": 81.0},
				BindsRule: "rule_1",
			},
			{
				HookID: "hook_2", Kind: compositionplans.HookKindIntervalCompare, Claim: "节奏轮廓逐位一致",
				Target:    compositionplans.HookTarget{Scope: compositionplans.ScopeDraft, DraftAssetID: draftID, RangeBeats: &[2]float64{32, 64}},
				Reference: &compositionplans.HookTarget{Scope: compositionplans.ScopeDraft, DraftAssetID: draftID, RangeBeats: &[2]float64{0, 32}},
				Judge:     "rhythm_match",
				BindsRule: "rule_2",
			},
			{
				HookID: "hook_3", Kind: compositionplans.HookKindStructureShape, Claim: "成曲=两轨。",
				Target: compositionplans.HookTarget{Scope: compositionplans.ScopeTrack, TrackRef: "旋律"},
			},
		},
		AppendDecisions: []compositionplans.DecisionEntry{{
			Kind:    compositionplans.DecisionPlanEdit,
			Summary: "初版计划落稿",
			Why:     "先建立可核对的假设面。",
		}},
	}
}

func activateCompositionPlanTestProject(t *testing.T, uuid string) projectstore.Roots {
	t.Helper()
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	projectRoot := t.TempDir()
	roots, _, err := projectstore.Activate(filepath.Join(projectRoot, "song.vitproj"), uuid)
	if err != nil {
		t.Fatalf("activate projectstore: %v", err)
	}
	return roots
}

func compositionPlanPayloadFromChatContext(t *testing.T, chatContext map[string]any) map[string]any {
	t.Helper()
	raw, ok := chatContext[contextruntime.CompositionPlanContextKey]
	if !ok {
		t.Fatalf("composition plan context key missing from chat context")
	}
	payload, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("composition plan payload = %T", raw)
	}
	return payload
}

func TestInjectCompositionPlanContextWithActivePlan(t *testing.T) {
	roots := activateCompositionPlanTestProject(t, "proj-inject-1")
	store := compositionplans.New(compositionplans.RootForAgentStore(roots.Agent), "proj-inject-1")
	outcome, err := store.Save(compositionPlanTestSpec("draft_a1b2c3d4e5f60718"))
	if err != nil {
		t.Fatalf("save plan: %v", err)
	}

	chatContext := map[string]any{"track_id": "track_1"}
	injectCompositionPlanContext(chatContext)
	payload := compositionPlanPayloadFromChatContext(t, chatContext)

	if payload["plan_id"] != outcome.Plan.PlanID {
		t.Fatalf("plan_id = %v want %v", payload["plan_id"], outcome.Plan.PlanID)
	}
	if payload["revision"] != 1 {
		t.Fatalf("revision = %v", payload["revision"])
	}
	if payload["goal"] != "8 小节主题 + 一次变化重复，共 16 小节。" {
		t.Fatalf("goal = %v", payload["goal"])
	}
	if payload["palette"] == "" || payload["form_hypothesis"] == "" || payload["first_move"] == "" {
		t.Fatalf("axis decisions missing: %+v", payload)
	}

	// Rationale columns never enter the payload (context budget; the full
	// text stays reachable through the load tool face, not this channel).
	serialized := fmtSprintMap(payload)
	for _, forbidden := range []string{"rationale", "展演场景", "五声骨架", "先押最可核对", "先建立可核对"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("payload leaked rationale content %q: %v", forbidden, payload)
		}
	}

	// Rules carry text + check tier only.
	ruleRows, ok := payload["rules"].([]map[string]any)
	if !ok || len(ruleRows) != 3 {
		t.Fatalf("rules = %+v", payload["rules"])
	}
	if ruleRows[0]["rule_id"] != "rule_1" || ruleRows[0]["check"] != "hook" {
		t.Fatalf("rule row = %+v", ruleRows[0])
	}
	if len(ruleRows[0]) != 3 {
		t.Fatalf("rule row carries extra keys: %+v", ruleRows[0])
	}

	// Hooks carry id/kind/claim/binds_rule only — no addressing detail.
	hookRows, ok := payload["hooks"].([]map[string]any)
	if !ok || len(hookRows) != 3 {
		t.Fatalf("hooks = %+v", payload["hooks"])
	}
	if hookRows[0]["hook_id"] != "hook_1" || hookRows[0]["kind"] != "property_window" || hookRows[0]["binds_rule"] != "rule_1" {
		t.Fatalf("hook row = %+v", hookRows[0])
	}
	// Hook rows carry exactly the four contract keys; an unbound hook has no
	// binds_rule key at all (hook_3).
	if len(hookRows[0]) != 4 {
		t.Fatalf("hook row carries extra keys: %+v", hookRows[0])
	}
	if _, present := hookRows[2]["binds_rule"]; present {
		t.Fatalf("unbound hook carries an empty binds_rule key: %+v", hookRows[2])
	}
	for _, forbidden := range []string{"draft_a1b2c3d4e5f60718", "draft_asset_id", "range_beats", "target", "reference", "judge", "params", "track_ref", "clip_id", "sketch_ref"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("payload leaked addressing detail %q: %v", forbidden, payload)
		}
	}

	// Decisions carry revision/kind/summary only (why stays out).
	decisionRows, ok := payload["decisions"].([]map[string]any)
	if !ok || len(decisionRows) != 1 {
		t.Fatalf("decisions = %+v", payload["decisions"])
	}
	if decisionRows[0]["kind"] != "plan_edit" || decisionRows[0]["summary"] != "初版计划落稿" {
		t.Fatalf("decision row = %+v", decisionRows[0])
	}
	if len(decisionRows[0]) != 3 {
		t.Fatalf("decision row carries extra keys: %+v", decisionRows[0])
	}

	// The single-tempo limitation line is present; the snapshot-level
	// truncation flag is a contextruntime concern and stays out of the payload.
	if payload["bar_addressing"] == "" {
		t.Fatalf("bar_addressing missing: %+v", payload)
	}
	if _, present := payload["truncated"]; present {
		t.Fatalf("payload must not carry the snapshot-level truncated flag: %+v", payload)
	}

	// Lesson overlay stays untouched: two independent omitempty fields.
	if _, present := chatContext[contextruntime.LessonContextKey]; present {
		t.Fatalf("composition plan injection leaked into the lesson overlay key")
	}
}

func TestInjectCompositionPlanContextLatestEntries(t *testing.T) {
	roots := activateCompositionPlanTestProject(t, "proj-inject-2")
	store := compositionplans.New(compositionplans.RootForAgentStore(roots.Agent), "proj-inject-2")
	spec := compositionPlanTestSpec("draft_a1b2c3d4e5f60718")
	spec.OpenQuestions = []compositionplans.OpenQuestion{
		{QuestionID: "q_1", Text: "问题一"},
		{QuestionID: "q_2", Text: "问题二"},
		{QuestionID: "q_3", Text: "问题三"},
		{QuestionID: "q_4", Text: "问题四"},
		{QuestionID: "q_5", Text: "问题五"},
	}
	for i := 1; i <= 7; i++ {
		spec.AppendDecisions = append(spec.AppendDecisions, compositionplans.DecisionEntry{
			Kind:    compositionplans.DecisionPlanEdit,
			Summary: fmt.Sprintf("第 %d 次修订", i),
		})
	}
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("save plan: %v", err)
	}

	chatContext := map[string]any{}
	injectCompositionPlanContext(chatContext)
	payload := compositionPlanPayloadFromChatContext(t, chatContext)

	questionRows := payload["open_questions"].([]map[string]any)
	if len(questionRows) != contextruntime.CompositionPlanOpenQuestionsMaxItems {
		t.Fatalf("open_questions = %d rows, want %d", len(questionRows), contextruntime.CompositionPlanOpenQuestionsMaxItems)
	}
	if questionRows[0]["question_id"] != "q_3" || questionRows[len(questionRows)-1]["question_id"] != "q_5" {
		t.Fatalf("open_questions must keep the latest 3: %+v", questionRows)
	}
	decisionRows := payload["decisions"].([]map[string]any)
	if len(decisionRows) != contextruntime.CompositionPlanDecisionsMaxItems {
		t.Fatalf("decisions = %d rows, want %d", len(decisionRows), contextruntime.CompositionPlanDecisionsMaxItems)
	}
	if decisionRows[0]["summary"] != fmt.Sprintf("第 %d 次修订", 3) || decisionRows[len(decisionRows)-1]["summary"] != fmt.Sprintf("第 %d 次修订", 7) {
		t.Fatalf("decisions must keep the latest 5: %+v", decisionRows)
	}
}

func TestInjectCompositionPlanContextPlanlessProjectOmitsField(t *testing.T) {
	roots := activateCompositionPlanTestProject(t, "proj-inject-3")

	chatContext := map[string]any{}
	injectCompositionPlanContext(chatContext)
	if _, present := chatContext[contextruntime.CompositionPlanContextKey]; present {
		t.Fatalf("plan-less project produced composition plan payload: %+v", chatContext)
	}
	// Card 494 lazy-ensure discipline: reads must not materialize the store.
	if _, err := os.Stat(filepath.Join(compositionplans.RootForAgentStore(roots.Agent))); !os.IsNotExist(err) {
		t.Fatalf("composition_plans directory materialized on read path: err=%v", err)
	}
}

func TestInjectCompositionPlanContextCorruptPlanWarns(t *testing.T) {
	roots := activateCompositionPlanTestProject(t, "proj-inject-4")
	storeDir := compositionplans.RootForAgentStore(roots.Agent)
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatalf("mkdir store: %v", err)
	}
	if err := os.WriteFile(filepath.Join(storeDir, compositionplans.PlanFileName), []byte("{not valid json"), 0o600); err != nil {
		t.Fatalf("write corrupt plan: %v", err)
	}

	chatContext := map[string]any{}
	injectCompositionPlanContext(chatContext)
	payload := compositionPlanPayloadFromChatContext(t, chatContext)

	// Corruption is disclosed as a warning and the plan fields stay absent —
	// never guessed.
	if warning, _ := payload["warning"].(string); warning == "" {
		t.Fatalf("warning missing from payload: %+v", payload)
	}
	if len(payload) != 1 {
		t.Fatalf("corrupt plan payload must be warning-only: %+v", payload)
	}
	if _, present := payload["goal"]; present {
		t.Fatalf("corrupt plan payload must not carry plan fields: %+v", payload)
	}
	if !strings.Contains(payload["warning"].(string), "plan.json is corrupt") {
		t.Fatalf("warning text = %v", payload["warning"])
	}
}

func TestInjectCompositionPlanContextNoProjectOrNilContext(t *testing.T) {
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)

	// No active project: nothing is written, no error raised.
	chatContext := map[string]any{}
	injectCompositionPlanContext(chatContext)
	if _, present := chatContext[contextruntime.CompositionPlanContextKey]; present {
		t.Fatalf("project-less injection wrote a payload: %+v", chatContext)
	}

	// nil chat context: must not panic and must not allocate.
	injectCompositionPlanContext(nil)
}

func fmtSprintMap(payload map[string]any) string {
	return fmt.Sprintf("%v", payload)
}
