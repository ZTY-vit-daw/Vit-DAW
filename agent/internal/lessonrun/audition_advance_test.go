package lessonrun

// FIX-PRACTICE-AUDITION-ADVANCE-1：切步/提交/继续推进前停止试听的引擎侧测试。
//
// 620 用户现象：实践「自己写的」返听（Loop=true）播放中点提交 → 自动推进，试听不停止、
// 循环继续；下一题没有停止入口。修法=进入新步/推进前经 AuditionStopper 全局停试听
//（transport stop + loop clear + 状态翻 stopped + click 恢复）；停止失败=推进被拒。
//
// 覆盖：enter_step(work) 顺序 STOP→A2；practice 通过=STOP、retry=不 STOP；
// continue 推进=STOP；答对=STOP；stop 失败=audition_stop_failed 且不迁移/不 A2。

import (
	"errors"
	"path/filepath"
	"testing"
)

// advanceTrace 记录 STOP/A2 相对顺序（共享切片）。
type advanceTrace struct{ order []string }

func (t *advanceTrace) add(event string) { t.order = append(t.order, event) }

// advancePresets 是记录调用的最小预置缝。
type advancePresets struct{ trace *advanceTrace }

func (f *advancePresets) PresetAnswerArea(PresetTarget) (PresetReceipt, error) {
	f.trace.add("A1")
	return PresetReceipt{AllMuted: true, ExistingContentUntouched: true}, nil
}

func (f *advancePresets) EnterStepPreset(_ PresetTarget, cfg StepConfig) (PresetReceipt, error) {
	f.trace.add("A2")
	return PresetReceipt{UnmutedTrack: cfg.AnswerTrack, ClickEnabled: cfg.ClickEnabled, ExistingContentUntouched: true}, nil
}

// advanceStopper 记录 STOP 并可按需失败。
type advanceStopper struct {
	trace *advanceTrace
	err   error
	calls int
}

func (s *advanceStopper) StopAuditionsForAdvance(PresetTarget) error {
	s.calls++
	s.trace.add("STOP")
	if s.err != nil {
		return s.err
	}
	return nil
}

// auditionAdvanceFixture 建「实践一（p1）为当前步」的引擎夹具 + trace/stopper。
func auditionAdvanceFixture(t *testing.T, course *CourseConfig, notes []SnapNote) (*engineFixture, *advanceTrace, *advanceStopper) {
	t.Helper()
	trace := &advanceTrace{}
	presets := &advancePresets{trace: trace}
	stopper := &advanceStopper{trace: trace}
	f := &engineFixture{
		notes: &fakeNotes{byTrack: map[string][]SnapNote{"答题一": notes}},
		saver: &fakeSaver{}, path: filepath.Join(t.TempDir(), "proj.vit"), uuid: "uuid-audition-advance",
	}
	f.engine = NewEngine(Options{
		Course:      course,
		BankPath:    filepath.Join(pkgDir(t), "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(pkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     presets, Notes: f.notes, Saver: f.saver,
	})
	f.engine.SetAuditionStopper(stopper)
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	return f, trace, stopper
}

// TestEngineEnterStepStopsAuditionsBeforeA2 enter_step(work) 顺序=STOP→A2。
func TestEngineEnterStepStopsAuditionsBeforeA2(t *testing.T) {
	f, trace, stopper := auditionAdvanceFixture(t, resumeCourse(), nil)
	if _, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); err != nil {
		t.Fatalf("enter p1: %v", err)
	}
	if stopper.calls != 1 {
		t.Fatalf("enter_step 应先停试听（calls=%d）", stopper.calls)
	}
	// 顺序：A1(fresh) → STOP → A2。
	want := []string{"A1", "STOP", "A2"}
	if len(trace.order) != len(want) {
		t.Fatalf("调用序应为 %v，got %v", want, trace.order)
	}
	for i := range want {
		if trace.order[i] != want[i] {
			t.Fatalf("调用序应为 %v，got %v", want, trace.order)
		}
	}
}

// TestEnginePracticeSubmitStopsOnlyOnAdvance 通过（推进）=STOP；retry=不 STOP。
func TestEnginePracticeSubmitStopsOnlyOnAdvance(t *testing.T) {
	// 通过：先 brief→rhythm（该 continue 自身也会 STOP），再提交 validFreeCurve →
	// phase_advanced（再一次 STOP）。
	f, _, stopper := auditionAdvanceFixture(t, resumeCourse(), validFreeCurve)
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("brief→rhythm: %v", err)
	}
	before := stopper.calls
	receipt, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", "")
	if err != nil {
		t.Fatalf("submit practice: %v", err)
	}
	if receipt.Outcome != "phase_advanced" {
		t.Fatalf("合法提交应推进（phase_advanced），got %q", receipt.Outcome)
	}
	if stopper.calls != before+1 {
		t.Fatalf("通过提交（推进）应先停试听（%d → %d）", before, stopper.calls)
	}

	// retry：3 音 6 拍不合法 → 不推进、不停试听。
	retryFixture, _, retryStopper := auditionAdvanceFixture(t, resumeCourse(), []SnapNote{
		{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 60}, {Start: 4, Duration: 2, Pitch: 60},
	})
	if _, err := retryFixture.engine.Continue(retryFixture.path, retryFixture.uuid, "", ""); err != nil {
		t.Fatalf("retry brief→rhythm: %v", err)
	}
	retryBefore := retryStopper.calls
	retryReceipt, err := retryFixture.engine.SubmitPractice(retryFixture.path, retryFixture.uuid, PhaseRhythm, "", "")
	if err != nil {
		t.Fatalf("retry submit: %v", err)
	}
	if retryReceipt.Outcome != "retry" {
		t.Fatalf("不合法提交应 retry，got %q", retryReceipt.Outcome)
	}
	if retryStopper.calls != retryBefore {
		t.Fatalf("retry（未推进）不应停试听（%d → %d）", retryBefore, retryStopper.calls)
	}
}

// TestEngineContinueStopsAuditions continue 推进前=STOP。
func TestEngineContinueStopsAuditions(t *testing.T) {
	f, _, stopper := auditionAdvanceFixture(t, engineCourse(), nil)
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("continue: %v", err)
	}
	if stopper.calls != 1 {
		t.Fatalf("continue 推进应先停试听（calls=%d）", stopper.calls)
	}
}

// TestEngineSubmitAnswerStopsAuditionsOnlyOnCorrect 答对（推进）=STOP；答错=不 STOP。
func TestEngineSubmitAnswerStopsAuditionsOnlyOnCorrect(t *testing.T) {
	f, _, stopper := auditionAdvanceFixture(t, engineCourse(), nil)
	// 推进到 s1 main：opening continue → s1 teach→main continue。
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("continue opening: %v", err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("continue teach→main: %v", err)
	}
	before := stopper.calls
	if _, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "A", nil); err != nil {
		t.Fatalf("wrong answer: %v", err)
	}
	if stopper.calls != before {
		t.Fatalf("答错（未推进）不应停试听（%d → %d）", before, stopper.calls)
	}
	if _, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil); err != nil {
		t.Fatalf("correct answer: %v", err)
	}
	if stopper.calls != before+1 {
		t.Fatalf("答对（推进）应先停试听（%d → %d）", before, stopper.calls)
	}
}

// TestEngineAuditionStopFailureBlocksAdvance 停止失败=fail-honest（audition_stop_failed），
// 不迁移、不跑 A2。
func TestEngineAuditionStopFailureBlocksAdvance(t *testing.T) {
	f, trace, stopper := auditionAdvanceFixture(t, resumeCourse(), nil)
	stopper.err = errors.New("transport stop rejected")
	_, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeAuditionStopFailed {
		t.Fatalf("停试听失败应 audition_stop_failed，got %v", err)
	}
	for _, event := range trace.order {
		if event == "A2" {
			t.Fatalf("停试听失败不得继续 A2：%v", trace.order)
		}
	}
	// 会话仍可重试（状态未迁移）。
	stopper.err = nil
	if _, retryErr := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); retryErr != nil {
		t.Fatalf("停试听失败后重试应可成功: %v", retryErr)
	}
}
