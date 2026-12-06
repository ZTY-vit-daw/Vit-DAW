package lessonrun

// FIX-AUDITION-CLICK-PER-AUDITION-1：发题载荷材料携带 effective click。
//
// 口径：click 是节点/试听属性；引擎在载荷构造口给每条材料补 effective 真值——
// 题目绑定步的 click_enabled 为缺省，该步 auditions[] 声明同一 ref 时用其
// effective 值（单条匹配才覆盖，多条同 ref 不猜）。缺席（题未绑定步）= nil，
// 前端不显示 chip、不携带 click（旧载荷兼容）。

import (
	"testing"
)

// clickTestCourse 是带 click 门的单知识步课程（s7 形态）。
func clickTestCourse(click bool) *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s7", Kind: KindKnowledge, Title: "切分（带拍点）", KnowledgePoint: "s7",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq", ClickEnabled: click},
	}}
}

// payloadMaterialClick 返回载荷材料 click（nil=缺席）。
func payloadMaterialClick(t *testing.T, payloadClick *bool) (bool, bool) {
	t.Helper()
	if payloadClick == nil {
		return false, false
	}
	return *payloadClick, true
}

// TestEnginePayloadInheritsStepClick 未声明 audition 覆盖时，载荷材料继承步 click。
func TestEnginePayloadInheritsStepClick(t *testing.T) {
	f := newEngineFixture(t, clickTestCourse(true))
	payload, err := f.engine.payloadOf("k-main")
	if err != nil {
		t.Fatalf("payloadOf(k-main): %v", err)
	}
	if len(payload.Materials) == 0 {
		t.Fatalf("载荷材料不得为空")
	}
	for i, material := range payload.Materials {
		click, ok := payloadMaterialClick(t, material.Click)
		if !ok || !click {
			t.Fatalf("materials[%d] click 须继承步 click=true，got %+v", i, material.Click)
		}
	}
}

// TestEnginePayloadPerAuditionClickOverride 同 ref 的试听声明 click=false 时覆盖步值。
func TestEnginePayloadPerAuditionClickOverride(t *testing.T) {
	f := newEngineFixture(t, clickTestCourse(true))
	override := false
	f.engine.SetTeachBodies(map[string]TeachBody{
		"s7": {Audition: []TeachAudition{{Ref: "pitch-repeat-v2", Click: &override}}},
	})
	payload, err := f.engine.payloadOf("k-main")
	if err != nil {
		t.Fatalf("payloadOf(k-main): %v", err)
	}
	if len(payload.Materials) != 1 {
		t.Fatalf("载荷材料须 1 条，got %d", len(payload.Materials))
	}
	click, ok := payloadMaterialClick(t, payload.Materials[0].Click)
	if !ok || click {
		t.Fatalf("materials[0] click 须用试听声明的 false，got %+v", payload.Materials[0].Click)
	}
}

// TestEnginePayloadStepClickFalse 步 click=false 时载荷材料同样 false（s12 形态）。
func TestEnginePayloadStepClickFalse(t *testing.T) {
	f := newEngineFixture(t, clickTestCourse(false))
	payload, err := f.engine.payloadOf("k-main")
	if err != nil {
		t.Fatalf("payloadOf(k-main): %v", err)
	}
	click, ok := payloadMaterialClick(t, payload.Materials[0].Click)
	if !ok || click {
		t.Fatalf("materials[0] click 须为 false，got %+v", payload.Materials[0].Click)
	}
}

// TestEnginePayloadUnboundQuestionClickAbsent 题未绑定任何步（旧文档/无 click 语义）
// → 载荷不注入 click（缺席，前端不显示 chip、不携带请求值）。
func TestEnginePayloadUnboundQuestionClickAbsent(t *testing.T) {
	f := newEngineFixture(t, &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场"},
	}})
	payload, err := f.engine.payloadOf("k-main")
	if err != nil {
		t.Fatalf("payloadOf(k-main): %v", err)
	}
	if len(payload.Materials) == 0 {
		t.Fatalf("载荷材料不得为空")
	}
	for i, material := range payload.Materials {
		if material.Click != nil {
			t.Fatalf("未绑定步的题 materials[%d] click 须缺席，got %+v", i, material.Click)
		}
	}
}
