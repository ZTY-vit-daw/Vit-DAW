package agentloop

// COMPOSITION-PLAN-INJECT-1 (R2): free-state neutral-turn coverage for the
// bounded composition plan overlay. The neutral pre-family rebuild strips the
// request-context key, so buildModelContextSnapshot re-attaches the projected
// overlay (lesson overlay twin, contract COMPOSITION-PLAN-CONTRACT-1 §4.1):
// present plan → bounded plan context in the model-visible JSON with honest
// degradation bookkeeping; absent plan → key absent; corrupt plan → the
// disclosure travels to the model snapshot's Warnings. Zero stack: pure
// snapshot assembly, no kernel, no LLM.

import (
	"encoding/json"
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
	agentruntime "vit-daw-agent/internal/runtime"
)

func compositionPlanNeutralTestState(t *testing.T, context map[string]any) *runState {
	t.Helper()
	return &runState{
		goal: agentruntime.Goal{GoalID: "goal-plan-r2", RunID: "run-plan-r2"},
		input: Input{
			UserText: "先给出完整作曲方案，再问关键问题。",
			Summary:  "先给出完整作曲方案，再问关键问题。",
			Context:  context,
			State: map[string]any{
				"initialized": true,
				"tracks": []any{map[string]any{
					"track_id": "t1", "track_name": "Lead",
					"plugins": []any{map[string]any{"plugin_id": "plugin-secret", "plugin_name": "Secret Vendor Comp"}},
				}},
			},
		},
	}
}

func compositionPlanNeutralContext(extra map[string]any) map[string]any {
	context := map[string]any{
		"free_state_reasoning_loop": map[string]any{
			"schema_version": "free_state_reasoning_loop.v1",
			"status":         "reasoning",
			"decision_phase": "processor_selection",
		},
	}
	for key, value := range extra {
		context[key] = value
	}
	return context
}

func TestFreeStateNeutralModelSnapshotKeepsBoundedCompositionPlanContext(t *testing.T) {
	planPayload := map[string]any{
		"schema_version": contextruntime.CompositionPlanContextSchemaVersion,
		"plan_id":        "plan_3f9a21c04b7d5e82",
		"revision":       2,
		"goal":           strings.Repeat("目", 700), // projection re-applies the 600 bound
		"palette":        "五声音阶骨架（C 宫）",
		"form_hypothesis": "A(1–8) A'(9–16) 移调重复。",
		"rules": []map[string]any{
			{"rule_id": "rule_1", "text": "主旋律全程限制在 C4–A5。", "check": "hook"},
			{"rule_id": "rule_2", "text": "第 9–16 小节保持节奏轮廓。", "check": "manual_ear"},
		},
		"open_questions": []map[string]any{
			{"question_id": "q_1", "text": "A' 是原调重复还是 +7 移调？"},
		},
		"assumptions": []map[string]any{{"text": "默认单速度。"}},
		"first_move":  "先写 8 小节主旋律草稿。",
		"hooks": []map[string]any{
			{"hook_id": "hook_1", "kind": "property_window", "claim": "主题音域 C4–A5", "binds_rule": "rule_1",
				"target": map[string]any{"scope": "draft", "draft_asset_id": "draft_a1b2c3d4e5f60718"}},
		},
		"decisions": []map[string]any{
			{"revision": 1, "kind": "plan_edit", "summary": "初版计划落稿", "why": "先建立可核对的假设面"},
		},
		"bar_addressing": "range_bars 锚定要求恒定 tempo 与单一拍号。",
	}
	lesson := map[string]any{
		"schema_version": contextruntime.LessonContextSchemaVersion,
		"card":           map[string]any{"id": "first-run-twinkle", "title": "一个旋律的变奏"},
	}
	state := compositionPlanNeutralTestState(t, compositionPlanNeutralContext(map[string]any{
		contextruntime.CompositionPlanContextKey: planPayload,
		contextruntime.LessonContextKey:          lesson,
		"selected_plugin_id":                     "plugin-secret",
		"selected_plugin_name":                   "Secret Vendor Comp",
	}))

	runner := &Runner{}
	full := runner.buildContextSnapshot(state)
	if full.CompositionPlanContext == nil {
		t.Fatalf("precondition: full snapshot lost composition_plan_context")
	}
	if full.LessonContext == nil {
		t.Fatalf("precondition: full snapshot lost lesson_context")
	}
	modelJSON := runner.buildModelContextSnapshot(state, full)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(modelJSON), &decoded); err != nil {
		t.Fatalf("model snapshot is not JSON: %v", err)
	}

	// The plan overlay survives the neutral rebuild, bounded by the
	// contextruntime projection (goal truncated to 600, truncated disclosed,
	// rationale/addressing columns never projected).
	projected, ok := decoded["composition_plan_context"].(map[string]any)
	if !ok {
		t.Fatalf("free-state neutral model snapshot dropped composition_plan_context: %s", modelJSON)
	}
	if projected["plan_id"] != "plan_3f9a21c04b7d5e82" || projected["revision"] != float64(2) {
		t.Fatalf("plan identity = plan_id %v revision %v", projected["plan_id"], projected["revision"])
	}
	if projected["schema_version"] != contextruntime.CompositionPlanContextSchemaVersion {
		t.Fatalf("plan schema = %v", projected["schema_version"])
	}
	if got := len([]rune(projected["goal"].(string))); got != contextruntime.CompositionPlanDecisionMaxRunes {
		t.Fatalf("goal runes = %d want %d", got, contextruntime.CompositionPlanDecisionMaxRunes)
	}
	if projected["truncated"] != true {
		t.Fatalf("truncated = %v (expected true after bounds)", projected["truncated"])
	}
	for _, forbidden := range []string{"draft_a1b2c3d4e5f60718", "draft_asset_id", "先建立可核对的假设面"} {
		if strings.Contains(modelJSON, forbidden) {
			t.Fatalf("model snapshot leaked %q", forbidden)
		}
	}

	// Both overlays coexist: the plan re-attach must not squeeze the lesson
	// overlay or vice versa.
	if _, ok := decoded["lesson_context"].(map[string]any); !ok {
		t.Fatalf("plan re-attach squeezed lesson_context out: %s", modelJSON)
	}

	// Honest bookkeeping: the degradation list must not claim the present
	// overlay was omitted.
	degradation, _ := decoded["context_degradation"].(map[string]any)
	if degradation != nil {
		if omitted, _ := degradation["omitted_sections"].([]any); len(omitted) > 0 {
			for _, section := range omitted {
				if section == "composition_plan_context" {
					t.Fatalf("degradation still claims composition_plan_context was omitted: %v", omitted)
				}
			}
		}
	}

	// Neutral-turn anonymization is untouched: no plugin identity leaks.
	for _, forbidden := range []string{"plugin-secret", "Secret Vendor Comp", "selected_plugin"} {
		if strings.Contains(modelJSON, forbidden) {
			t.Fatalf("neutral model snapshot leaked plugin identity %q: %s", forbidden, modelJSON)
		}
	}

	// Non-free-state turns keep the full profile: the overlay rides the Map
	// without any re-attach (no regression).
	state.input.Context = map[string]any{
		contextruntime.CompositionPlanContextKey: planPayload,
		"selected_clip_id":                       "c_take_second",
	}
	full = runner.buildContextSnapshot(state)
	modelJSON = runner.buildModelContextSnapshot(state, full)
	if !strings.Contains(modelJSON, "\"composition_plan_context\"") {
		t.Fatalf("non-free-state model snapshot dropped composition_plan_context: %s", modelJSON)
	}
}

func TestFreeStateNeutralModelSnapshotOmitsCompositionPlanWithoutKey(t *testing.T) {
	// Same neutral turn without the request key: the model-visible JSON must
	// not grow the key (pre-change parity).
	state := compositionPlanNeutralTestState(t, compositionPlanNeutralContext(nil))
	runner := &Runner{}
	full := runner.buildContextSnapshot(state)
	if full.CompositionPlanContext != nil {
		t.Fatalf("plan-less context produced composition_plan_context: %+v", full.CompositionPlanContext)
	}
	modelJSON := runner.buildModelContextSnapshot(state, full)
	if strings.Contains(modelJSON, "composition_plan_context") {
		t.Fatalf("plan-less neutral model snapshot grew composition_plan_context: %s", modelJSON)
	}
	// Warning-only payloads (corrupt plan) keep the additive field absent too.
	state = compositionPlanNeutralTestState(t, compositionPlanNeutralContext(map[string]any{
		contextruntime.CompositionPlanContextKey: map[string]any{
			"warning": "compositionplans: plan.json is corrupt",
		},
	}))
	full = runner.buildContextSnapshot(state)
	if full.CompositionPlanContext != nil {
		t.Fatalf("warning payload produced composition_plan_context: %+v", full.CompositionPlanContext)
	}
	modelJSON = runner.buildModelContextSnapshot(state, full)
	if strings.Contains(modelJSON, "\"composition_plan_context\":") {
		t.Fatalf("warning payload grew composition_plan_context in the model view: %s", modelJSON)
	}
}

func TestFreeStateNeutralModelSnapshotCarriesCompositionPlanCorruptionWarning(t *testing.T) {
	// Corrupt plan: the disclosure lands in full.Warnings with the
	// contextruntime prefix and must reach the neutral model snapshot's
	// Warnings. The neutral profile allow-list owns no "warnings" section, so
	// the model-visible JSON itself does not carry the warnings content
	// (existing behavior, unchanged); the observable free-state signal is the
	// honest degradation bookkeeping: an empty modelSnapshot.Warnings would
	// drop the "warnings" key before the profile runs, so omitted_sections
	// listing "warnings" proves the copy happened.
	state := compositionPlanNeutralTestState(t, compositionPlanNeutralContext(map[string]any{
		contextruntime.CompositionPlanContextKey: map[string]any{
			"warning": "compositionplans: plan.json is corrupt",
		},
	}))
	runner := &Runner{}
	full := runner.buildContextSnapshot(state)
	found := false
	for _, warning := range full.Warnings {
		if strings.HasPrefix(warning, compositionPlanContextWarningPrefix) && strings.Contains(warning, "plan.json is corrupt") {
			found = true
		}
	}
	if !found {
		t.Fatalf("full snapshot lost the corrupt-plan warning: %+v", full.Warnings)
	}
	modelJSON := runner.buildModelContextSnapshot(state, full)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(modelJSON), &decoded); err != nil {
		t.Fatalf("model snapshot is not JSON: %v", err)
	}
	degradation, ok := decoded["context_degradation"].(map[string]any)
	if !ok {
		t.Fatalf("model snapshot lost context_degradation: %s", modelJSON)
	}
	omitted, _ := degradation["omitted_sections"].([]any)
	warningsRecorded := false
	for _, section := range omitted {
		if section == "warnings" {
			warningsRecorded = true
		}
	}
	if !warningsRecorded {
		t.Fatalf("neutral model snapshot did not carry the plan warning into Warnings (no omitted warnings section): %v", omitted)
	}
}
