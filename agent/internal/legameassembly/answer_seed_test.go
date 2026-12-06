package legameassembly

// FIX-PRACTICE2-SEED-1：装配桥把设计源 flow.nodes[].answer_seed 映射到
// lessonrun.StepConfig.AnswerSeed 的回归测试。
//
// 断言：
//   - 真设计源 s17_technique 的 answer_seed 逐字段搬到 StepConfig（Material/
//     ClipAlias/Bars）；
//   - 未声明 answer_seed 的实践步保持 nil（旧行为零变化）；
//   - 设计源装配与 legacy documentCourse() 骨架在 s17 answer_seed 上等价
//     （609-D 黄金门同源；此处独立钉住字段，便于失败时快速定位）。

import (
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// stepByID 返回装配课程的指定步（缺失=fail）。
func stepByID(t *testing.T, course *lessonrun.CourseConfig, stepID string) lessonrun.StepConfig {
	t.Helper()
	if course == nil {
		t.Fatalf("装配课程为空")
	}
	step, ok := course.Step(stepID)
	if !ok {
		t.Fatalf("装配课程缺步 %s", stepID)
	}
	return step
}

// TestBridgeMapsAnswerSeed 设计源 s17 answer_seed → StepConfig.AnswerSeed。
func TestBridgeMapsAnswerSeed(t *testing.T) {
	p := unit2Fixtures(t)
	assembly, err := Assemble(parseUnit2Design(t, p), p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	s17 := stepByID(t, assembly.Course, "s17_technique")
	if s17.AnswerSeed == nil {
		t.Fatalf("s17_technique 的 answer_seed 未映射到 StepConfig（内容线 s17 已声明）")
	}
	if s17.AnswerSeed.Material != "exercise2-prototype" ||
		s17.AnswerSeed.ClipAlias != "answer2-exercise2-prototype" ||
		s17.AnswerSeed.Bars != 2 {
		t.Fatalf("s17 answer_seed 映射不符：%+v", *s17.AnswerSeed)
	}
	// 映射只落在声明节点：实践一/三无 answer_seed 声明（s18 尚未声明）=nil。
	for _, stepID := range []string{"s13_form_free_curve", "s18_reference"} {
		if seed := stepByID(t, assembly.Course, stepID).AnswerSeed; seed != nil {
			t.Fatalf("%s 未声明 answer_seed 须为 nil，got %+v", stepID, *seed)
		}
	}
}

// TestDocumentCourseAnswerSeedMatchesDesign 609-D 同源：legacy 骨架与设计源在
// s17 answer_seed 上等价（黄金门之外的单字段定点断言）。
func TestDocumentCourseAnswerSeedMatchesDesign(t *testing.T) {
	p := unit2Fixtures(t)
	assembly, err := Assemble(parseUnit2Design(t, p), p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	designSeed := stepByID(t, assembly.Course, "s17_technique").AnswerSeed
	legacySeed := stepByID(t, documentCourse(), "s17_technique").AnswerSeed
	if designSeed == nil || legacySeed == nil {
		t.Fatalf("s17 answer_seed 两侧须都声明：design=%+v legacy=%+v", designSeed, legacySeed)
	}
	if *designSeed != *legacySeed {
		t.Fatalf("s17 answer_seed 设计源与 legacy 骨架不等价：design=%+v legacy=%+v", *designSeed, *legacySeed)
	}
}
