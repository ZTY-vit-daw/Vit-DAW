package lessonrun

// 556 LESSON-EXERCISE-STATEMENT-1 单测：实践步题面在引擎面的透传契约——
//   1. 未注入时 StepView 不带 exercise 键（旧配置/旧会话行为不变）；
//   2. SetExerciseBodies 注入后 StepView/SessionSummary 透传一致（JSON 往返）；
//   3. 注入走配置副本（不污染调用方共享的 CourseConfig；spec 深拷贝）。

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const exerciseTestStepID = "s13_form_free_curve"

func TestStepViewExerciseAbsentByDefault(t *testing.T) {
	e := NewEngine(Options{Course: defaultCourseForTest()})
	v := e.stepView(exerciseTestStepID)
	if v.Exercise != nil {
		t.Fatalf("未注入时 StepView.Exercise 应为 nil，got %+v", v.Exercise)
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal StepView: %v", err)
	}
	if strings.Contains(string(data), "exercise") {
		t.Fatalf("未注入时 StepView JSON 不应出现 exercise 键: %s", data)
	}
}

func TestSetExerciseBodiesRoundTrip(t *testing.T) {
	e := NewEngine(Options{Course: defaultCourseForTest()})
	spec := ExerciseSpec{
		Task:      "在下面两小节里写一条「自由曲线」的旋律：先把所有音放在同一个音高上写节奏，再拖动改音高，让旋律有升有降。",
		Scope:     "4/4 拍，第 1–2 小节（共 8 拍）",
		Reference: "教材第 29 页编创实践一第一行；本步试听",
		Criteria:  []string{"填满 8 拍", "每个音的起点落在八分音符的格子上", "至少 4 个音", "既有上行也有下行"},
	}
	e.SetExerciseBodies(map[string]ExerciseSpec{exerciseTestStepID: spec})

	v := e.stepView(exerciseTestStepID)
	if v.Exercise == nil {
		t.Fatal("注入后 StepView.Exercise 不应为 nil")
	}
	if !reflect.DeepEqual(*v.Exercise, spec) {
		t.Fatalf("StepView.Exercise 与注入 spec 不一致: %+v != %+v", *v.Exercise, spec)
	}

	// JSON 线面往返：exercise 键出现、字段逐字一致。
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal StepView: %v", err)
	}
	if !strings.Contains(string(data), `"exercise"`) {
		t.Fatalf("注入后 StepView JSON 应带 exercise 键: %s", data)
	}
	var wire struct {
		Exercise *ExerciseSpec `json:"exercise"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatalf("unmarshal StepView: %v", err)
	}
	if wire.Exercise == nil || !reflect.DeepEqual(*wire.Exercise, spec) {
		t.Fatalf("JSON 往返不一致: %+v != %+v", wire.Exercise, spec)
	}

	// 会话摘要面：summaryOf 的 steps 也透传 exercise。
	st := &SessionState{LessonID: "unit2", Steps: []StepState{{StepID: exerciseTestStepID, Kind: KindPractice1Form, State: StepActive}}}
	summary := e.summaryOf(st)
	if len(summary.Steps) != 1 || summary.Steps[0].Exercise == nil || summary.Steps[0].Exercise.Task != spec.Task {
		t.Fatalf("SessionSummary 未透传 exercise: %+v", summary.Steps)
	}

	// 未命中的步骤保持缺席。
	other := e.stepView("s14_form_flat_line")
	if other.Exercise != nil {
		t.Fatalf("未命中步不应带 exercise，got %+v", other.Exercise)
	}

	// 空注入=无操作（幂等，既有配置零变化）。
	e.SetExerciseBodies(nil)
	if v2 := e.stepView(exerciseTestStepID); v2.Exercise == nil || v2.Exercise.Task != spec.Task {
		t.Fatalf("空注入不应清除已注入的题面: %+v", v2.Exercise)
	}
}

func TestSetExerciseBodiesCopiesConfigAndSpec(t *testing.T) {
	cfg := defaultCourseForTest()
	e := NewEngine(Options{Course: cfg})
	criteria := []string{"填满 8 拍"}
	e.SetExerciseBodies(map[string]ExerciseSpec{exerciseTestStepID: {Task: "任务", Criteria: criteria}})

	// 调用方共享的 CourseConfig 不被就地污染（副本语义，与 WithQuestionBindings 同口径）。
	orig, ok := cfg.Step(exerciseTestStepID)
	if !ok {
		t.Fatal("测试课程夹具缺 s13_form_free_curve")
	}
	if orig.Exercise != nil {
		t.Fatal("注入不应改写调用方共享配置的 Exercise")
	}

	// 注入后引擎侧 spec 的 criteria 与外部切片互不共享（深拷贝）。
	criteria[0] = "外部篡改"
	got := e.stepView(exerciseTestStepID)
	if got.Exercise == nil || got.Exercise.Criteria[0] != "填满 8 拍" {
		t.Fatalf("注入的 criteria 应深拷贝，不受外部切片后续修改影响: %+v", got.Exercise)
	}
}
