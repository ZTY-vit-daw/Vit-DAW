package lessonrun

// FEAT-AUDITION-CLICK-TOGGLE-1：locks→StepConfig.ClickLocked→StepView/payload
// click_locked 的引擎侧透传测试。

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestEngineStepViewClickLocked StepView 披露 click_locked（true/false 都显式）。
func TestEngineStepViewClickLocked(t *testing.T) {
	for _, locked := range []bool{true, false} {
		cfg := &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
			{StepID: "s7", Kind: KindKnowledge, Title: "切分（带拍点）", MainQuestionID: "k-main",
				EquivalentQuestionID: "k-eq", ClickEnabled: true, ClickLocked: locked},
		}}
		f := newEngineFixture(t, cfg)
		view := f.engine.stepView("s7")
		if view.ClickLocked != locked {
			t.Fatalf("StepView.ClickLocked=%v，want %v", view.ClickLocked, locked)
		}
		raw, err := json.Marshal(view)
		if err != nil {
			t.Fatalf("marshal StepView: %v", err)
		}
		want := `"click_locked":false`
		if locked {
			want = `"click_locked":true`
		}
		if !strings.Contains(string(raw), want) {
			t.Fatalf("StepView JSON 须含 %s，got %s", want, raw)
		}
	}
}

// TestEnginePayloadClickLocked 载荷材料带 click_locked（与 click 同源步）。
func TestEnginePayloadClickLocked(t *testing.T) {
	for _, locked := range []bool{true, false} {
		cfg := &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
			{StepID: "s7", Kind: KindKnowledge, MainQuestionID: "k-main", EquivalentQuestionID: "k-eq",
				ClickEnabled: true, ClickLocked: locked},
		}}
		f := newEngineFixture(t, cfg)
		payload, err := f.engine.payloadOf("k-main")
		if err != nil {
			t.Fatalf("payloadOf(k-main): %v", err)
		}
		if len(payload.Materials) == 0 {
			t.Fatalf("载荷材料不得为空")
		}
		for i, material := range payload.Materials {
			if material.ClickLocked == nil || *material.ClickLocked != locked {
				t.Fatalf("materials[%d].ClickLocked=%v，want %v", i, material.ClickLocked, locked)
			}
		}
	}
}

// TestUnboundQuestionClickLockedAbsent 题未绑定步 → click/click_locked 都缺席
//（旧载荷兼容：前端不显示开关）。
func TestUnboundQuestionClickLockedAbsent(t *testing.T) {
	f := newEngineFixture(t, &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场"},
	}})
	payload, err := f.engine.payloadOf("k-main")
	if err != nil {
		t.Fatalf("payloadOf(k-main): %v", err)
	}
	for i, material := range payload.Materials {
		if material.Click != nil || material.ClickLocked != nil {
			t.Fatalf("未绑定步的 materials[%d] click/click_locked 须缺席，got click=%v locked=%v", i, material.Click, material.ClickLocked)
		}
	}
}

// TestTeachAuditionClickLockedJSON 讲稿试听 click_locked 可选（缺席不写键）。
func TestTeachAuditionClickLockedJSON(t *testing.T) {
	locked := true
	raw, err := json.Marshal(TeachAudition{Ref: "m1", ClickLocked: &locked})
	if err != nil {
		t.Fatalf("marshal TeachAudition: %v", err)
	}
	if !strings.Contains(string(raw), `"click_locked":true`) {
		t.Fatalf("显式 click_locked 须落到 JSON，got %s", raw)
	}
	raw, err = json.Marshal(TeachAudition{Ref: "m1"})
	if err != nil {
		t.Fatalf("marshal TeachAudition: %v", err)
	}
	if strings.Contains(string(raw), "click_locked") {
		t.Fatalf("未声明 click_locked 须缺席（旧载荷兼容），got %s", raw)
	}
}
