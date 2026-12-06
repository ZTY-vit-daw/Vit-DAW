package chat

// FIX-PRACTICE2-SEED-1：chat 装配侧「答题轨自动预置缝」接线测试。
//
// 断言：
//   - newLessonRunEngine 在预置缝同时实现 lessonrun.AnswerSeeder 时自动注入（真栈
//     lessonpreset.RunPresetRunner 即此形态）；
//   - 注入后 s17 进题即落预置（7 音/2 小节），重进不重复；
//   - 预置缝未实现 AnswerSeeder=引擎在该步 fail-honest（seam_not_configured），
//     不静默跳过预置。
//
// 测试卫生：零进程、零 LLM；会话状态落 t.TempDir()；seed manifest 只读在卷文件。

import (
	"errors"
	"path/filepath"
	"testing"

	"vit-daw-agent/internal/legameassembly"
	"vit-daw-agent/internal/lessonrun"
)

// lessonSeededPresets 是同时实现 PresetRunner 与 AnswerSeeder 的 fake（镜像生产
// lessonpreset.RunPresetRunner 的类型面），并把写入同步进 notes 读缝（模拟内核落轨）。
type lessonSeededPresets struct {
	lessonFakePresets
	seedCalls  int
	lastTrack  string
	lastSeed   lessonrun.AnswerSeedSpec
	lastWindow [2]float64
	lastNotes  []lessonrun.SnapNote
	notes      *lessonFakeNotes
}

func (f *lessonSeededPresets) SeedAnswerClip(_ lessonrun.PresetTarget, answerTrack string, seed lessonrun.AnswerSeedSpec, window [2]float64, notes []lessonrun.SnapNote) (lessonrun.AnswerSeedReceipt, error) {
	f.seedCalls++
	f.lastTrack, f.lastSeed, f.lastWindow = answerTrack, seed, window
	f.lastNotes = append([]lessonrun.SnapNote(nil), notes...)
	if f.notes != nil {
		f.notes.byTrack[answerTrack] = append([]lessonrun.SnapNote(nil), notes...)
	}
	return lessonrun.AnswerSeedReceipt{
		Seeded: true, Track: answerTrack, ClipAlias: seed.ClipAlias,
		ClipID: "clip-seeded", NoteCount: len(notes), Window: window,
	}, nil
}

// lessonSeedCourse 以 practice2（s17，声明 answer_seed）为当前步的最小课。
func lessonSeedCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s17_technique", Kind: lessonrun.KindPractice2Technique, Title: "实践二", AnswerTrack: "答题二",
			MeterNum: 4, MeterDen: 4, ClickEnabled: true, BeatsPerBar: 4,
			JudgeWindow:  [2]float64{0, 0},
			ReferenceKey: "exercise2-prototype",
			AnswerSeed:   &lessonrun.AnswerSeedSpec{Material: "exercise2-prototype", ClipAlias: "answer2-exercise2-prototype", Bars: 2}},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// lessonSeedInputs 是 chat 装配输入（题库/语料/seed manifest 在卷只读文件）。
func lessonSeedInputs(t *testing.T) legameassembly.Inputs {
	t.Helper()
	base := filepath.Join(lessonPkgDir(t), "..")
	return legameassembly.Inputs{
		BankPath:         filepath.Join(base, "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths:      []string{filepath.Join(base, "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		SeedManifestPath: filepath.Join(base, "..", "..", "coord", "lesson-designs", "music-creation-unit2", "assets", "seed-midi-manifest.json"),
	}
}

// TestNewLessonRunEngineWiresAnswerSeeder 装配注入 + s17 进题预置 + 重进不重复。
func TestNewLessonRunEngineWiresAnswerSeeder(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}}
	presets := &lessonSeededPresets{notes: notes}
	engine := newLessonRunEngine(lessonSeedInputs(t), nil, presets, nil,
		&legameassembly.Assembly{Course: lessonSeedCourse(), LessonID: lessonrun.LessonIDUnit2})
	engine.SetNotesReader(notes)
	path := filepath.Join(t.TempDir(), "proj.vit")
	uuid := "uuid-seed-chat"
	if _, err := engine.Start(path, uuid, "c-seed"); err != nil {
		t.Fatalf("start: %v", err)
	}
	receipt, err := engine.EnterStep(path, uuid, "s17_technique", "work")
	if err != nil {
		t.Fatalf("enter s17: %v", err)
	}
	if presets.seedCalls != 1 {
		t.Fatalf("chat 装配未注入 seeder（seedCalls=%d）", presets.seedCalls)
	}
	if receipt.Preset == nil || receipt.Preset.AnswerSeed == nil || !receipt.Preset.AnswerSeed.Seeded {
		t.Fatalf("s17 进题回执应披露 seeded：%+v", receipt.Preset)
	}
	if presets.lastTrack != "答题二" || presets.lastSeed.Material != "exercise2-prototype" ||
		presets.lastSeed.ClipAlias != "answer2-exercise2-prototype" || presets.lastWindow != [2]float64{0, 8} {
		t.Fatalf("预置调用参数不符：track=%q seed=%+v window=%v", presets.lastTrack, presets.lastSeed, presets.lastWindow)
	}
	if len(presets.lastNotes) != 7 || presets.lastNotes[0].Pitch != 60 || presets.lastNotes[6].Pitch != 67 {
		t.Fatalf("预置音符应来自 seed manifest（7 音，首 60 末 67）：%+v", presets.lastNotes)
	}
	// 重进（同一步 work 重放）：轨内已有 7 音=skipped，不重复写。
	second, err := engine.EnterStep(path, uuid, "s17_technique", "work")
	if err != nil {
		t.Fatalf("re-enter s17: %v", err)
	}
	if presets.seedCalls != 1 {
		t.Fatalf("重进不得重复预置（seedCalls=%d）", presets.seedCalls)
	}
	if second.Preset == nil || second.Preset.AnswerSeed == nil || !second.Preset.AnswerSeed.Skipped {
		t.Fatalf("重进应披露 skipped：%+v", second.Preset)
	}
}

// TestNewLessonRunEngineWithoutSeederFailsHonest 预置缝未实现 AnswerSeeder：该步
// fail-honest（seam_not_configured），不静默跳过预置。
func TestNewLessonRunEngineWithoutSeederFailsHonest(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}}
	engine := newLessonRunEngine(lessonSeedInputs(t), nil, &lessonFakePresets{}, nil,
		&legameassembly.Assembly{Course: lessonSeedCourse(), LessonID: lessonrun.LessonIDUnit2})
	engine.SetNotesReader(notes)
	path := filepath.Join(t.TempDir(), "proj.vit")
	uuid := "uuid-seed-chat-noseed"
	if _, err := engine.Start(path, uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	_, err := engine.EnterStep(path, uuid, "s17_technique", "work")
	var lessonErr *lessonrun.Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != lessonrun.ErrCodeSeamNotConfigured {
		t.Fatalf("缺 AnswerSeeder 应 seam_not_configured，got %v", err)
	}
}
