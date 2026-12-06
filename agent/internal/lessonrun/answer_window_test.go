package lessonrun

// 560 PRACTICE-WINDOW-CLIP-1：实践步判定窗口进 StepView 的透传契约（JSON 层
// 断言，不引用新字段——实现前跑出真红：practice 步缺 answer_window 键）。
// 窗口语义与判分一致：取 cs.JudgeWindow，End=0 视为开区间（不披露）。

import (
	"encoding/json"
	"strings"
	"testing"
)

func answerWindowTestCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "k1", Kind: KindKnowledge, Title: "知识点", KnowledgePoint: "k1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
		{StepID: "p1", Kind: KindPractice1Form, Title: "实践一·自由曲线", AnswerTrack: "答题一",
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "p2", Kind: KindPractice1Form, Title: "实践一·平直线", AnswerTrack: "答题一",
			JudgeWindow: [2]float64{8, 16}, BeatsPerBar: 4},
	}}
}

func TestStepViewAnswerWindowDisclosed(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	for _, tc := range []struct {
		stepID string
		want   string
	}{
		{"p1", "[0,8]"},
		{"p2", "[8,16]"},
	} {
		data, err := json.Marshal(e.stepView(tc.stepID))
		if err != nil {
			t.Fatalf("marshal StepView(%s): %v", tc.stepID, err)
		}
		if !strings.Contains(string(data), `"answer_window":`+tc.want) {
			t.Fatalf("实践步 %s 的 StepView JSON 应含 answer_window=%s（560 判定窗口透传），got %s", tc.stepID, tc.want, data)
		}
	}
}

func TestStepViewAnswerWindowAbsentWithoutWindow(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	data, err := json.Marshal(e.stepView("k1"))
	if err != nil {
		t.Fatalf("marshal StepView(k1): %v", err)
	}
	if strings.Contains(string(data), "answer_window") {
		t.Fatalf("无判定窗口的知识点步不应带 answer_window 键（omitempty），got %s", data)
	}
}
