package legamedesign

// 621 S6：unit2 旧文档课程骨架测试夹具（原 lessonrun.DefaultCourse 生产函数已退场，
// 测试用同一份骨架数据；与装配桥 documentCourse() 同源，语义零弱化）。

import (
	"fmt"

	"vit-daw-agent/internal/lessonrun"
)

// unit2CourseFixture 返回 unit2 课程骨架（测试夹具）。
func unit2CourseFixture() *lessonrun.CourseConfig {
	course := &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2}
	kp := func(id int) string { return fmt.Sprintf("s%d", id) }
	knowledge := func(step string, n int, title string, click bool) lessonrun.StepConfig {
		return lessonrun.StepConfig{StepID: step, Kind: lessonrun.KindKnowledge, Title: title, KnowledgePoint: kp(n), ClickEnabled: click}
	}
	practice1 := func(step, title, form string, start float64) lessonrun.StepConfig {
		return lessonrun.StepConfig{
			StepID: step, Kind: lessonrun.KindPractice1Form, Title: title, Form: form,
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{start, start + 8}, BeatsPerBar: 4,
		}
	}
	course.Steps = []lessonrun.StepConfig{
		{StepID: "s0_opening", Kind: lessonrun.KindOpening, Title: "开场讲解"},
		knowledge("s1", 1, "知识点 1：同音反复", true), // 2026-12-05 用户裁定：s1 起给节拍器（原 false 只是 P3 限制残留）
		knowledge("s2", 2, "知识点 2：级进", true),
		knowledge("s3", 3, "知识点 3：跳进", true),
		knowledge("s4", 4, "知识点 4：均分", true),
		knowledge("s5", 5, "知识点 5：前长后短", true),
		knowledge("s6", 6, "知识点 6：前短后长", true),
		knowledge("s7", 7, "知识点 7：切分（带拍点）", true),
		knowledge("s8", 8, "知识点 8：自由曲线", true),
		knowledge("s9", 9, "知识点 9：平直线", true),
		knowledge("s10", 10, "知识点 10：平缓进行", true),
		knowledge("s11", 11, "知识点 11：跌宕起伏", true),
		{StepID: "s12_listen", Kind: lessonrun.KindListenOnly, Title: "板块四赏析（《怀念战友》《小草》，只讲不设题）", ClickEnabled: false}, // click 门（P3 已过，值保留）
		practice1("s13_form_free_curve", "实践一·自由曲线（第 1–2 小节）", "free_curve", 0),
		practice1("s14_form_flat_line", "实践一·平直线（第 3–4 小节）", "flat_line", 8),
		practice1("s15_form_gentle_motion", "实践一·平缓进行（第 5–6 小节）", "gentle_motion", 16),
		practice1("s16_form_undulating", "实践一·跌宕起伏（第 7–8 小节）", "undulating", 24),
		{
			StepID: "s17_technique", Kind: lessonrun.KindPractice2Technique, Title: "实践二·用一种手法发展一段旋律",
			AnswerTrack: "答题二", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 0}, BeatsPerBar: 4, // 窗口 End=0=开区间（整轨内容）
			ReferenceKey: "exercise2-prototype",
		},
		{
			StepID: "s18_reference", Kind: lessonrun.KindPractice3Reference, Title: "实践三·参照《三十里铺》节奏写八小节",
			AnswerTrack: "答题三", MeterNum: 2, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 16}, BeatsPerBar: 2,
			ReferenceKey: "sanshilipu-first-two-phrases-rhythm",
		},
		{StepID: "s19_versions", Kind: lessonrun.KindFinalVersions, Title: "成曲两版比较（听、比、选偏好）"},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局：命名、保存、报表与摘要"},
	}
	return course
}
