package lessonrun

// 566 EDITOR-GENERIC-PALETTE-1 A 单测：实践步作答约束（answer 块）在引擎面的
// 透传契约——
//   1. 未注入时 StepView 不带 answer_grid/answer_durations 键（旧文档/旧配置
//      行为不变：编辑器/判分缺省十六分）；
//   2. SetAnswerBodies 注入后 StepView/SessionSummary 透传一致（JSON 往返）；
//   3. 注入走配置副本（不污染调用方共享的 CourseConfig；durations 深拷贝）；
//   4. 判分网格从步配置读（空=缺省十六分；非法值 fail-closed；p1 声明 eighth
//      时条件 ID 与 566 前逐字一致）。

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// StepView 未声明作答约束时两键缺席（omitted），与 560 answer_window 同口径。
func TestStepViewAnswerConstraintsAbsentByDefault(t *testing.T) {
	e := NewEngine(Options{Course: defaultCourseForTest()})
	v := e.stepView("s13_form_free_curve")
	if v.AnswerGrid != "" || len(v.AnswerDurations) != 0 {
		t.Fatalf("未注入时作答约束应为空，got grid=%q durations=%v", v.AnswerGrid, v.AnswerDurations)
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal StepView: %v", err)
	}
	if strings.Contains(string(data), "answer_grid") || strings.Contains(string(data), "answer_durations") {
		t.Fatalf("未注入时 StepView JSON 不应出现作答约束键: %s", data)
	}
}

func TestSetAnswerBodiesRoundTrip(t *testing.T) {
	e := NewEngine(Options{Course: defaultCourseForTest()})
	spec := AnswerSpec{Grid: "eighth", Durations: []string{"quarter", "eighth"}}
	e.SetAnswerBodies(map[string]AnswerSpec{"s13_form_free_curve": spec})

	v := e.stepView("s13_form_free_curve")
	if v.AnswerGrid != "eighth" {
		t.Fatalf("StepView.AnswerGrid = %q, want eighth", v.AnswerGrid)
	}
	if !reflect.DeepEqual(v.AnswerDurations, []string{"quarter", "eighth"}) {
		t.Fatalf("StepView.AnswerDurations = %v", v.AnswerDurations)
	}

	// JSON 线面往返：两键出现、字段逐字一致。
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal StepView: %v", err)
	}
	if !strings.Contains(string(data), `"answer_grid":"eighth"`) {
		t.Fatalf("StepView JSON 应带 answer_grid=eighth: %s", data)
	}
	var wire struct {
		AnswerGrid      string   `json:"answer_grid"`
		AnswerDurations []string `json:"answer_durations"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("unmarshal StepView: %v", err)
	}
	if wire.AnswerGrid != "eighth" || !reflect.DeepEqual(wire.AnswerDurations, spec.Durations) {
		t.Fatalf("JSON 往返不一致: %+v != %+v", wire, spec)
	}

	// 会话摘要面：summaryOf 的 steps 也透传作答约束。
	st := &SessionState{LessonID: "unit2", Steps: []StepState{{StepID: "s13_form_free_curve", Kind: KindPractice1Form, State: StepActive}}}
	summary := e.summaryOf(st)
	if len(summary.Steps) != 1 || summary.Steps[0].AnswerGrid != "eighth" {
		t.Fatalf("SessionSummary 未透传 answer_grid: %+v", summary.Steps)
	}

	// 未命中的步骤保持缺席；空注入=无操作（不清除已注入值）。
	other := e.stepView("s14_form_flat_line")
	if other.AnswerGrid != "" {
		t.Fatalf("未命中步不应带 answer_grid，got %q", other.AnswerGrid)
	}
	e.SetAnswerBodies(nil)
	if v2 := e.stepView("s13_form_free_curve"); v2.AnswerGrid != "eighth" {
		t.Fatalf("空注入不应清除已注入的作答约束: %q", v2.AnswerGrid)
	}
}

func TestSetAnswerBodiesCopiesConfigAndDurations(t *testing.T) {
	cfg := defaultCourseForTest()
	e := NewEngine(Options{Course: cfg})
	durations := []string{"quarter", "eighth"}
	e.SetAnswerBodies(map[string]AnswerSpec{"s13_form_free_curve": {Grid: "eighth", Durations: durations}})

	// 调用方共享的 CourseConfig 不被就地污染（副本语义）。
	orig, ok := cfg.Step("s13_form_free_curve")
	if !ok {
		t.Fatal("测试课程夹具缺 s13_form_free_curve")
	}
	if orig.AnswerGrid != "" || len(orig.AnswerDurations) != 0 {
		t.Fatalf("注入不应改写调用方共享配置的作答约束: %+v", orig)
	}

	// 注入后 durations 与外部切片互不共享（深拷贝）。
	durations[0] = "外部篡改"
	got := e.stepView("s13_form_free_curve")
	if len(got.AnswerDurations) == 0 || got.AnswerDurations[0] != "quarter" {
		t.Fatalf("注入的 durations 应深拷贝，不受外部切片修改影响: %v", got.AnswerDurations)
	}
}

// 判分网格从步配置读：空=缺省十六分（条件 ID 与 566 前一致）；声明 eighth 时
// 十六分位置不过；非法声明值 fail-closed 不静默取缺省。
func TestJudgePracticeRhythmGridFromStepConfig(t *testing.T) {
	e := NewEngine(Options{Course: defaultCourseForTest()})
	// 8 拍；第 2 音从 1.25 拍起（十六分位置、八分网格外）。
	notes := []SnapNote{
		{Start: 0, Duration: 1.25, Pitch: 60},
		{Start: 1.25, Duration: 0.25, Pitch: 60},
		{Start: 1.5, Duration: 1, Pitch: 60},
		{Start: 2.5, Duration: 0.5, Pitch: 60},
		{Start: 3, Duration: 1, Pitch: 60},
		{Start: 4, Duration: 1, Pitch: 60},
		{Start: 5, Duration: 1, Pitch: 60},
		{Start: 6, Duration: 2, Pitch: 60},
	}

	// 空配置=缺省十六分：同一音表通过（十六分网格），条件 ID 不变。
	res, err := e.judgePractice(StepConfig{StepID: "s13_form_free_curve", Kind: KindPractice1Form, AnswerGrid: ""}, PhaseRhythm, "", notes)
	if err != nil {
		t.Fatalf("judge default grid: %v", err)
	}
	if !res.Pass {
		t.Fatalf("缺省十六分网格下应通过，got %+v", res.Conditions)
	}
	ids := map[string]bool{}
	for _, c := range res.Conditions {
		ids[c.ID] = true
	}
	if !ids["p1_rhythm.starts_on_sixteenth_grid"] {
		t.Fatalf("缺省网格的条件 ID 应为 starts_on_sixteenth_grid，got %v", ids)
	}

	// 声明 eighth（本课文档注入值）：1.25 拍起点不过，条件 ID/白话与 566 前一致。
	res, err = e.judgePractice(StepConfig{StepID: "s13_form_free_curve", Kind: KindPractice1Form, AnswerGrid: "eighth"}, PhaseRhythm, "", notes)
	if err != nil {
		t.Fatalf("judge eighth grid: %v", err)
	}
	if res.Pass {
		t.Fatal("声明八分网格后十六分位置起点应不过")
	}
	found := false
	for _, c := range res.Conditions {
		if c.ID != "p1_rhythm.starts_on_eighth_grid" {
			continue
		}
		found = true
		if c.Pass {
			t.Fatal("八分网格条件应不过")
		}
		if !strings.Contains(c.Phrase, "八分") || !strings.Contains(c.Fact, "grid=1/2") {
			t.Fatalf("八分网格条件白话/fact 不对: %+v", c)
		}
	}
	if !found {
		t.Fatalf("应出现条件 ID p1_rhythm.starts_on_eighth_grid（566 前口径），got %+v", res.Conditions)
	}

	// 非法网格值 fail-closed（不静默取缺省）。
	if _, err := e.judgePractice(StepConfig{StepID: "s13_form_free_curve", Kind: KindPractice1Form, AnswerGrid: "quarter"}, PhaseRhythm, "", notes); err == nil {
		t.Fatal("非法 answer_grid 应 fail-closed 报错")
	}
}
