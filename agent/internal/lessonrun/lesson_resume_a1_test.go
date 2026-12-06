package lessonrun

// FIX-LESSON-RESUME-A1-1：恢复路径先重放 A1 再 A2 的引擎侧测试。
//
// 620 真栈：工程被覆盖后答题一/二丢失，`lesson/start resumed` 仍返回 A2 成功回执
//（旧 fallback 只在 A2 报错时才补 A1）。修法=resumed 路径无条件先 A1（幂等补轨/补
// 静音），A2 仍失败=直接 fail-closed。
//
// 覆盖：resumed 顺序 A1→A2、A1 披露 tracks_added、A2 失败不再二次 A1 兜底、
// A1 失败=start 失败、fresh 路径不跑 A2 且 answer_area 与 preset 同值。

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// resumePresets 记录 A1/A2 调用顺序并脚本化回执/失败（FIX-LESSON-RESUME-A1-1）。
type resumePresets struct {
	order   []string
	a1Added []string
	a1Err   error
	a2Err   error
}

func (f *resumePresets) PresetAnswerArea(PresetTarget) (PresetReceipt, error) {
	f.order = append(f.order, "A1")
	if f.a1Err != nil {
		return PresetReceipt{}, f.a1Err
	}
	return PresetReceipt{
		TracksAdded:              append([]string(nil), f.a1Added...),
		AllMuted:                 true,
		ExistingContentUntouched: true,
	}, nil
}

func (f *resumePresets) EnterStepPreset(_ PresetTarget, cfg StepConfig) (PresetReceipt, error) {
	f.order = append(f.order, "A2")
	if f.a2Err != nil {
		return PresetReceipt{}, f.a2Err
	}
	return PresetReceipt{
		UnmutedTrack: cfg.AnswerTrack, MeterApplied: cfg.MeterNum > 0,
		ClickEnabled: cfg.ClickEnabled, ExistingContentUntouched: true,
	}, nil
}

// resumeCourse 以 practice1（p1）为当前步的最小课（fresh start 后即 p1）。
func resumeCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "p1", Kind: KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

// newResumeFixture 建只含 A1/A2 假预置的引擎夹具。
func newResumeFixture(t *testing.T) (*engineFixture, *resumePresets) {
	t.Helper()
	presets := &resumePresets{}
	f := &engineFixture{
		presets: nil,
		notes:   &fakeNotes{byTrack: map[string][]SnapNote{}},
		saver:   &fakeSaver{}, path: t.TempDir() + "/proj.vit", uuid: "uuid-resume-a1",
	}
	f.engine = NewEngine(Options{
		Course:      resumeCourse(),
		BankPath:    filepath.Join(pkgDir(t), "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(pkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     presets, Notes: f.notes, Saver: f.saver,
	})
	return f, presets
}

// TestEngineResumeRunsA1BeforeA2 resumed 顺序=A1（幂等补轨）→A2；回执披露 A1 补建轨。
func TestEngineResumeRunsA1BeforeA2(t *testing.T) {
	f, presets := newResumeFixture(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("fresh start: %v", err)
	}
	if len(presets.order) != 1 || presets.order[0] != "A1" {
		t.Fatalf("fresh start 只应跑 A1，got %v", presets.order)
	}
	// 模拟 620：答题一/二丢失，resume 时 A1 补建。
	presets.a1Added = []string{"答题一", "答题二"}
	receipt, err := f.engine.Start(f.path, f.uuid, "c2")
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if !receipt.Resumed {
		t.Fatalf("第二次 start 应 resumed")
	}
	if len(presets.order) != 3 || presets.order[1] != "A1" || presets.order[2] != "A2" {
		t.Fatalf("resumed 顺序应为 A1→A2，got %v", presets.order)
	}
	if receipt.AnswerArea == nil || len(receipt.AnswerArea.TracksAdded) != 2 {
		t.Fatalf("resumed 回执须披露 A1 补建轨：%+v", receipt.AnswerArea)
	}
	if receipt.Preset == nil || receipt.Preset.UnmutedTrack != "答题一" {
		t.Fatalf("resumed A2 回执不符：%+v", receipt.Preset)
	}
	if f.saver.saves != 1 {
		t.Fatalf("A1 补建轨后应立即落盘（saves=%d）", f.saver.saves)
	}
}

// TestEngineResumeA1FailureFailsStart A1（补轨）失败=start 失败，不跑 A2。
func TestEngineResumeA1FailureFailsStart(t *testing.T) {
	f, presets := newResumeFixture(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("fresh start: %v", err)
	}
	presets.a1Err = errors.New("kernel add_track rejected")
	_, err := f.engine.Start(f.path, f.uuid, "c2")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodePresetFailed {
		t.Fatalf("A1 失败应 preset_failed，got %v", err)
	}
	if !strings.Contains(lessonErr.Message, "A1") {
		t.Fatalf("A1 失败消息应点名 A1，got %q", lessonErr.Message)
	}
	if len(presets.order) != 2 || presets.order[1] != "A1" {
		t.Fatalf("A1 失败后不得跑 A2，got order=%v", presets.order)
	}
}

// TestEngineResumeA2FailureFailsClosed A1 已跑后 A2 仍失败=fail-closed（不再二次 A1 兜底）。
func TestEngineResumeA2FailureFailsClosed(t *testing.T) {
	f, presets := newResumeFixture(t)
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("fresh start: %v", err)
	}
	presets.a2Err = errors.New("answer track 答题一 not found")
	_, err := f.engine.Start(f.path, f.uuid, "c2")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodePresetFailed {
		t.Fatalf("A2 失败应 preset_failed，got %v", err)
	}
	a1Calls, a2Calls := 0, 0
	for _, call := range presets.order {
		switch call {
		case "A1":
			a1Calls++
		case "A2":
			a2Calls++
		}
	}
	if a1Calls != 2 || a2Calls != 1 {
		t.Fatalf("resumed 应各跑一次 A1/A2（不二次兜底），got A1=%d A2=%d order=%v", a1Calls, a2Calls, presets.order)
	}
}

// TestEngineFreshStartA1Only fresh 路径=A1（A2 不在 start 内），answer_area 与 preset 同值。
func TestEngineFreshStartA1Only(t *testing.T) {
	f, presets := newResumeFixture(t)
	presets.a1Added = []string{"答题一", "答题二", "答题三", "鼓"}
	receipt, err := f.engine.Start(f.path, f.uuid, "c")
	if err != nil {
		t.Fatalf("fresh start: %v", err)
	}
	if receipt.Resumed || len(presets.order) != 1 || presets.order[0] != "A1" {
		t.Fatalf("fresh start 只应跑 A1：resumed=%v order=%v", receipt.Resumed, presets.order)
	}
	if receipt.Preset == nil || receipt.AnswerArea == nil || len(receipt.AnswerArea.TracksAdded) != 4 {
		t.Fatalf("fresh 回执 preset/answer_area 不符：preset=%+v answer_area=%+v", receipt.Preset, receipt.AnswerArea)
	}
}
