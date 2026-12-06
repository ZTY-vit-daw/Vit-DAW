package agentloop

// 537 LEGAME-PERSONA-1 返工 R2：画像在真实循环装配路径上的到达性披露
// （539 §8.1：注入写了 requestContext 键，但 contextruntime.Snapshot 无字段、
// Build 只投影已知键 → 键写了没人读；本测试用真实装配函数
// Runner.buildContextSnapshot + Runner.buildModelContextSnapshot 取证——
// 与生产循环同一对函数，模型请求的上下文块即 ModelJSON）。
//
// 断言：
//   A. free-state neutral 重建分支：画像随 lesson overlay 孪生重挂，不因
//      pre-family 投影丢失（plugin 身份照旧剥离）；
//   B. 非 free-state（full profile）分支：画像同样在场；
//   C. 无画像/键缺席：模型 JSON 不含 lesson_persona（与改动前逐字节一致——
//      键缺席是唯一可跨版本观察的「逐字节一致」面）。

import (
	"encoding/json"
	"strings"
	"testing"

	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/contextruntime"
)

// lessonPersonaRequestContext 是 chat 侧 injectLessonPersonaContext 写入的形状
// （键名=contextruntime.LessonPersonaContextKey，与 chat 注入共用同一常量来源）。
func lessonPersonaRequestContext() map[string]any {
	return map[string]any{
		"schema_version": "vit.lesson_persona.v1",
		"user_address":   "小林",
		"vit_address":    "阿维",
		"persona_text":   "像乐队里说话很直的朋友",
		"render_note":    "画像只影响称呼、语气、措辞；课程状态、判分、动作授权与工具规则由现有机制决定",
	}
}

func lessonPersonaNeutralState(persona map[string]any) *runState {
	context := map[string]any{
		"selected_plugin_id":   "plugin-secret",
		"selected_plugin_name": "Secret Vendor Comp",
		"free_state_reasoning_loop": map[string]any{
			"schema_version": "free_state_reasoning_loop.v1",
			"status":         "reasoning",
			"decision_phase": "processor_selection",
		},
	}
	if persona != nil {
		context[contextruntime.LessonPersonaContextKey] = persona
	}
	return &runState{
		goal: agentruntime.Goal{GoalID: "goal-lesson-persona", RunID: "run-lesson-persona"},
		input: Input{
			UserText: "这一步讲的是什么？",
			Summary:  "这一步讲的是什么？",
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

// A：free-state neutral 重建分支——画像必须随孪生重挂存活到模型可见 JSON。
func TestFreeStateNeutralModelSnapshotKeepsBoundedLessonPersona(t *testing.T) {
	state := lessonPersonaNeutralState(lessonPersonaRequestContext())
	runner := &Runner{}
	full := runner.buildContextSnapshot(state)
	// struct 级前置（R2 落地后成立；红证据见 rework/r2-disclosure-RED.txt 的
	// JSON 级运行期失败）。
	if full.LessonPersonaContext == nil {
		t.Fatalf("R2：真实装配的 full snapshot 丢失 lesson_persona——Build 无投影、键写了没人读")
	}
	modelJSON := runner.buildModelContextSnapshot(state, full)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(modelJSON), &decoded); err != nil {
		t.Fatalf("model snapshot is not JSON: %v", err)
	}
	projected, ok := decoded["lesson_persona"].(map[string]any)
	if !ok {
		t.Fatalf("free-state neutral model snapshot dropped lesson_persona: %s", modelJSON)
	}
	if projected["user_address"] != "小林" || projected["vit_address"] != "阿维" {
		t.Fatalf("persona projection lost addresses: %v", projected)
	}
	if text, _ := projected["persona_text"].(string); !strings.Contains(text, "说话很直的朋友") {
		t.Fatalf("persona projection lost persona_text: %v", projected)
	}
	for _, forbidden := range []string{"plugin-secret", "Secret Vendor Comp", "selected_plugin"} {
		if strings.Contains(modelJSON, forbidden) {
			t.Fatalf("neutral model snapshot leaked plugin identity %q: %s", forbidden, modelJSON)
		}
	}
	if degradation, _ := decoded["context_degradation"].(map[string]any); degradation != nil {
		if omitted, _ := degradation["omitted_sections"].([]any); len(omitted) > 0 {
			for _, section := range omitted {
				if section == "lesson_persona" {
					t.Fatalf("degradation still claims lesson_persona was omitted: %v", omitted)
				}
			}
		}
	}

	// C：无画像基线——键缺席时模型 JSON 不含 lesson_persona（键缺席=与改动前
	// 逐字节一致的唯一可观察面）。
	baselineState := lessonPersonaNeutralState(nil)
	baselineJSON := runner.buildModelContextSnapshot(baselineState, runner.buildContextSnapshot(baselineState))
	if strings.Contains(baselineJSON, "lesson_persona") {
		t.Fatalf("无画像基线不得出现 lesson_persona 键: %s", baselineJSON)
	}
}

// B：非 free-state（full profile）分支——画像同样必须在模型可见 JSON。
func TestModelSnapshotKeepsLessonPersonaOutsideFreeState(t *testing.T) {
	state := lessonPersonaNeutralState(lessonPersonaRequestContext())
	delete(state.input.Context, "free_state_reasoning_loop")
	runner := &Runner{}
	full := runner.buildContextSnapshot(state)
	if full.LessonPersonaContext == nil {
		t.Fatalf("R2：full snapshot 丢失 lesson_persona（非 free-state 分支）")
	}
	modelJSON := runner.buildModelContextSnapshot(state, full)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(modelJSON), &decoded); err != nil {
		t.Fatalf("model snapshot is not JSON: %v", err)
	}
	projected, ok := decoded["lesson_persona"].(map[string]any)
	if !ok {
		t.Fatalf("non-free-state model snapshot dropped lesson_persona: %s", modelJSON)
	}
	if projected["user_address"] != "小林" || projected["vit_address"] != "阿维" {
		t.Fatalf("persona projection lost addresses: %v", projected)
	}
}
