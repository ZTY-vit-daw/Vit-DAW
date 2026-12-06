package lessonrun

// FIX-LESSON-REVIEW-ENTRY-1：任意已完成环节的 redo（s1–s19，含 knowledge/
// practice1/2/3/final_versions）+ 不可用情形的可读 409 文案验证。
//
// 口径（引擎现状）：redo 要求目标 done 且当前无 active 步（裁定 D3：进行中不开
// redo）；满足即 phase 复位到该 kind 首相、result 清空、redo_count+1、历史保留。
// 本测试不改引擎语义，只钉住「所有 completed 环节都可 redo」与失败文案；s19 的
// 下游重新生成在 versions_test.go（TestVersionsAfterS19RedoRegenerates）。

import (
	"errors"
	"strings"
	"testing"
)

// redoAllKindsCourse：知识点/实践一/二/三/成曲/收局（redo 覆盖全部 step kind）。
func redoAllKindsCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s1", Kind: KindKnowledge, Title: "知识点1", KnowledgePoint: "s1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
		{StepID: "p1", Kind: KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s17", Kind: KindPractice2Technique, Title: "实践二",
			AnswerTrack: "答题二", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			BeatsPerBar: 4, ReferenceKey: "exercise2-prototype"},
		{StepID: "s18", Kind: KindPractice3Reference, Title: "实践三",
			AnswerTrack: "答题三", MeterNum: 2, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 16}, BeatsPerBar: 2,
			ReferenceKey: "sanshilipu-first-two-phrases-rhythm"},
		{StepID: "s19_versions", Kind: KindFinalVersions, Title: "成曲生成"},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

// seedAllDoneWithRecords 把整课置 done 并为含题步建 A10 记录行（redo_count 载体）。
func seedAllDoneWithRecords(t *testing.T, f *engineFixture) {
	t.Helper()
	root := mustAgentRoot(t, f.path, f.uuid)
	st, _, err := LoadSession(root, f.uuid, redoAllKindsCourse())
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	for i := range st.Steps {
		st.Steps[i].State = StepActive
		enterNodeAt(st, f.engine.cfg, i, "2026-12-06T00:00:00Z")
		st.Steps[i].State = StepDone
		st.Steps[i].Result = ResultPassed
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
}

// markAllDone 把当前会话所有步重新置 done（进入下一轮 redo 前清 active）。
func markAllDone(t *testing.T, f *engineFixture) {
	t.Helper()
	root := mustAgentRoot(t, f.path, f.uuid)
	st, _, err := LoadSession(root, f.uuid, redoAllKindsCourse())
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	for i := range st.Steps {
		st.Steps[i].State = StepDone
		st.Steps[i].Result = ResultPassed
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
}

// TestEngineRedoEveryCompletedKind 任意已完成环节（knowledge/practice1/2/3/
// final_versions）都可 redo：receipt mode=redo、phase=首相、result 清空、
// redo_count++。
func TestEngineRedoEveryCompletedKind(t *testing.T) {
	f := newEngineFixture(t, redoAllKindsCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c-redo"); err != nil {
		t.Fatalf("start: %v", err)
	}
	seedAllDoneWithRecords(t, f)

	targets := []struct {
		stepID string
		phase  string
		kind   string
	}{
		{"s1", PhaseTeach, KindKnowledge},
		{"p1", PhaseBrief, KindPractice1Form},
		{"s17", PhaseBrief, KindPractice2Technique},
		{"s18", PhaseBrief, KindPractice3Reference},
		{"s19_versions", PhaseBrief, KindFinalVersions},
	}
	for _, target := range targets {
		markAllDone(t, f)
		receipt, err := f.engine.EnterStep(f.path, f.uuid, target.stepID, "redo")
		if err != nil {
			t.Fatalf("%s(%s) redo 应可用：%v", target.stepID, target.kind, err)
		}
		if receipt.Mode != "redo" {
			t.Fatalf("%s redo mode=%q", target.stepID, receipt.Mode)
		}
		if receipt.Step.State != StepActive || receipt.Step.Phase != target.phase {
			t.Fatalf("%s redo 应回 work/首相（state=%s phase=%s want %s）", target.stepID, receipt.Step.State, receipt.Step.Phase, target.phase)
		}
		if receipt.Step.Result != "" {
			t.Fatalf("%s redo 后 result 应清空，got %q", target.stepID, receipt.Step.Result)
		}
		if receipt.Preset == nil {
			t.Fatalf("%s redo 应重放 A2 预置", target.stepID)
		}
		root := mustAgentRoot(t, f.path, f.uuid)
		st, _, err := LoadSession(root, f.uuid, redoAllKindsCourse())
		if err != nil {
			t.Fatalf("load session after %s: %v", target.stepID, err)
		}
		rec := st.recordOf(target.stepID)
		if rec == nil || rec.RedoCount != 1 {
			t.Fatalf("%s redo_count 应为 1，got %+v", target.stepID, rec)
		}
	}
}

// TestEngineRedoUnavailableReadable 不可用情形：进行中/未完成/不存在均给可读中文。
func TestEngineRedoUnavailableReadable(t *testing.T) {
	f := newEngineFixture(t, redoAllKindsCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c-redo-err"); err != nil {
		t.Fatalf("start: %v", err)
	}
	// 当前 s1 进行中 → 任何 redo 都拒绝（先完成当前步）。
	_, err := f.engine.EnterStep(f.path, f.uuid, "s1", "redo")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeBlockedByGate {
		t.Fatalf("active 期间 redo 应 blocked_by_gate，got %v", err)
	}
	if !strings.Contains(lessonErr.Message, "进行中的步骤") || !strings.Contains(lessonErr.Message, "先完成") {
		t.Fatalf("进行中文案应可操作，got %q", lessonErr.Message)
	}
	// s1 done、s19 pending、无 active 不是合法会话态（恰一 active 或全 done）；
	// step_not_done 是 RedoStep 的防御分支——直接对机器状态验证文案。
	synthetic := &SessionState{
		LessonID: LessonIDUnit2,
		Steps: []StepState{
			{StepID: "s19_versions", Kind: KindFinalVersions, State: StepPending},
			{StepID: "s20_closing", Kind: KindClosing, State: StepDone},
		},
	}
	if err := RedoStep(synthetic, redoAllKindsCourse(), "s19_versions", "t"); err == nil {
		t.Fatalf("未完成步 redo 应拒绝")
	} else if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeStepNotDone {
		t.Fatalf("未完成步 redo 应 step_not_done，got %v", err)
	} else if !strings.Contains(lessonErr.Message, "还没完成") || !strings.Contains(lessonErr.Message, "只有已完成") {
		t.Fatalf("未完成文案应可操作，got %q", lessonErr.Message)
	}
	// 未知步 → step_not_found 可读。
	_, err = f.engine.EnterStep(f.path, f.uuid, "nope", "redo")
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeStepNotFound {
		t.Fatalf("未知步 redo 应 step_not_found，got %v", err)
	}
	if !strings.Contains(lessonErr.Message, "没有这一步") {
		t.Fatalf("未知步文案应可读，got %q", lessonErr.Message)
	}
}
