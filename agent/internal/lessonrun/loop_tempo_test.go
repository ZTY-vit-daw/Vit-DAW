package lessonrun

// 522 LOOPTEMPO-1 引擎侧测试：loop 步速度解析（显式 bpm > 工程运行时读数 >
// 拒配+披露）、非 loop 步零触碰速度缝、回执/事件披露面。
// 测试卫生：写入全在 t.TempDir()；零进程、零 LLM。

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeTempo 是 TempoReader 缝的测试注入。
type fakeTempo struct {
	bpm   float64
	ok    bool
	calls int
}

func (f *fakeTempo) ProjectTempoBPM(t PresetTarget) (float64, bool) {
	f.calls++
	return f.bpm, f.ok
}

// loopCourse：opening → loop 实践步（p1_loop）→ closing；loop 步默认无显式 bpm。
func loopCourse(tempoBPM float64) *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场讲解"},
		{StepID: "p1_loop", Kind: KindPractice1Form, Title: "实践一·循环", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			LoopStart: 0, LoopEnd: 16, TempoBPM: tempoBPM,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

type loopFixture struct {
	engine  *Engine
	presets *fakePresets
	tempo   *fakeTempo
	path    string
	uuid    string
}

func newLoopFixture(t *testing.T, tempoBPM float64, tempoReader TempoReader) *loopFixture {
	t.Helper()
	f := &loopFixture{
		presets: &fakePresets{},
		tempo:   &fakeTempo{},
		path:    filepath.Join(t.TempDir(), "proj.vit"),
		uuid:    "uuid-loop",
	}
	if tempoReader != nil {
		f.tempo = tempoReader.(*fakeTempo)
	}
	f.engine = NewEngine(Options{
		Course:      loopCourse(tempoBPM),
		BankPath:    filepath.Join(pkgDir(t), "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(pkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     f.presets, TempoReader: tempoReader,
		Saver: &fakeSaver{},
		Now:   func() time.Time { return time.Date(2026, 11, 25, 21, 0, 0, 0, time.UTC) },
	})
	return f
}

// advanceToLoopStep 推进过开场（opening continue → p1_loop active）。
func advanceToLoopStep(t *testing.T, f *loopFixture) {
	t.Helper()
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil { // opening done → p1_loop active
		t.Fatal(err)
	}
}

// 默认口径：步无显式 bpm → 读工程运行时速度（96）→ 预置缝收到 96，
// 回执披露 loop_tempo_bpm=96 / tempo_source=project_runtime，事件留痕。
func TestLoopStepTempoFromProjectRuntime(t *testing.T) {
	f := newLoopFixture(t, 0, &fakeTempo{bpm: 96, ok: true})
	advanceToLoopStep(t, f)
	rc, err := f.engine.EnterStep(f.path, f.uuid, "p1_loop", "work")
	if err != nil {
		t.Fatalf("enter loop step: %v", err)
	}
	if f.tempo.calls != 1 {
		t.Fatalf("tempo seam should be read once, got %d", f.tempo.calls)
	}
	if len(f.presets.lastConfigs) != 1 || f.presets.lastConfigs[0].TempoBPM != 96 {
		t.Fatalf("preset runner should receive resolved tempo 96: %+v", f.presets.lastConfigs)
	}
	if rc.Preset == nil || rc.Preset.LoopTempoBPM != 96 || rc.Preset.TempoSource != TempoSourceProjectRuntime {
		t.Fatalf("receipt disclosure: %+v", rc.Preset)
	}
	// T14 事件留痕。
	found := false
	st, _, err := LoadSession(mustAgentRootLoop(t, f.path, f.uuid), f.uuid, loopCourse(0))
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range st.Events {
		if ev.Kind == EventNodePresetApplied && ev.Detail["tempo_source"] == TempoSourceProjectRuntime && ev.Detail["loop_tempo_bpm"] == 96.0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("preset event must disclose tempo source: %+v", st.Events)
	}
}

// 显式覆盖：步配置 bpm=120 → 缝零触碰，来源=step_config。
func TestLoopStepExplicitTempoOverridesSeam(t *testing.T) {
	f := newLoopFixture(t, 120, &fakeTempo{bpm: 96, ok: true})
	advanceToLoopStep(t, f)
	rc, err := f.engine.EnterStep(f.path, f.uuid, "p1_loop", "work")
	if err != nil {
		t.Fatalf("enter: %v", err)
	}
	if f.tempo.calls != 0 {
		t.Fatalf("explicit bpm must bypass seam, calls=%d", f.tempo.calls)
	}
	if len(f.presets.lastConfigs) != 1 || f.presets.lastConfigs[0].TempoBPM != 120 {
		t.Fatalf("preset runner should receive 120: %+v", f.presets.lastConfigs)
	}
	if rc.Preset == nil || rc.Preset.TempoSource != TempoSourceStepConfig || rc.Preset.LoopTempoBPM != 120 {
		t.Fatalf("receipt source disclosure: %+v", rc.Preset)
	}
}

// 目标 2：速度不可得（缝 ok=false / bpm<=0）→ 拒配+披露原因，零命令下发。
func TestLoopStepTempoUnavailableRefuses(t *testing.T) {
	for name, tt := range map[string]fakeTempo{
		"not_ok":      {bpm: 0, ok: false},
		"invalid_bpm": {bpm: 0, ok: true},
	} {
		f := newLoopFixture(t, 0, &fakeTempo{bpm: tt.bpm, ok: tt.ok})
		advanceToLoopStep(t, f)
		_, err := f.engine.EnterStep(f.path, f.uuid, "p1_loop", "work")
		var e *Error
		if !errors.As(err, &e) || e.Code != ErrCodePresetFailed {
			t.Fatalf("%s: preset_failed expected, got %v", name, err)
		}
		if !strings.Contains(e.Message, "拒配") || !strings.Contains(e.Message, "unavailable") {
			t.Fatalf("%s: disclosure message must state refusal reason: %v", name, e.Message)
		}
		if f.presets.enterCalls != 0 {
			t.Fatalf("%s: zero-command discipline violated: %d enter calls", name, f.presets.enterCalls)
		}
	}
}

// 缝未注入且无显式 bpm → seam_not_configured 拒配。
func TestLoopStepNoTempoSourceRefuses(t *testing.T) {
	f := newLoopFixture(t, 0, nil)
	advanceToLoopStep(t, f)
	_, err := f.engine.EnterStep(f.path, f.uuid, "p1_loop", "work")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeSeamNotConfigured {
		t.Fatalf("seam_not_configured expected, got %v", err)
	}
	if f.presets.enterCalls != 0 {
		t.Fatalf("zero-command discipline violated: %d", f.presets.enterCalls)
	}
}

// 非 loop 步零触碰速度缝（解析只发生在 loop 步）。
func TestNonLoopStepNeverReadsTempo(t *testing.T) {
	f := newLoopFixture(t, 0, &fakeTempo{bpm: 96, ok: true})
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.EnterStep(f.path, f.uuid, "s0_opening", "work"); err != nil {
		t.Fatal(err)
	}
	if f.tempo.calls != 0 {
		t.Fatalf("non-loop step must not read tempo: %d calls", f.tempo.calls)
	}
}

func mustAgentRootLoop(t *testing.T, projectPath, projectUUID string) string {
	t.Helper()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatal(err)
	}
	return root
}
