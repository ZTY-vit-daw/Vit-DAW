package lessonrun

// FIX-PRACTICE2-SEED-1：进题答题轨自动预置（AnswerSeed）的引擎侧测试。
//
// 形态：进题 preset 之后读答题轨（整轨开区间）——空→按 References 缝解析 material
// 音符并调 AnswerSeeder 写入预置区拍窗；非空→skipped（不覆盖/不重复）；redo 同规则。
// 覆盖：空轨 seed、非空 skip、重进不重复、redo 空/非空、写入缝缺失 fail-honest、
// 读缝缺失 fail-honest、bars 与音符跨度不符 fail-closed。
//
// 测试卫生：零进程、零 LLM；会话/工程状态落 t.TempDir()。

import (
	"errors"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonjudge"
)

// answerSeedNotes 是教材 P29 原型（exercise2-prototype）在 seed manifest 的 7 音
// （起拍/时值按拍；与 practice2_reference_test.go 同一份逐音数据）。
var answerSeedNotes = []lessonjudge.Note{
	{Start: 0, Duration: 1, Pitch: 60},
	{Start: 1, Duration: 1, Pitch: 64},
	{Start: 2, Duration: 1, Pitch: 62},
	{Start: 3, Duration: 1, Pitch: 67},
	{Start: 4, Duration: 1, Pitch: 64},
	{Start: 5, Duration: 1, Pitch: 69},
	{Start: 6, Duration: 2, Pitch: 67},
}

// answerSeedFakeSeeder 是 AnswerSeeder 的零栈替身：记录调用参数，并把写入结果
// 同步进 fakeNotes（模拟内核落轨后的读回，用于「重进不重复」断言）。
type answerSeedFakeSeeder struct {
	calls      int
	lastTrack  string
	lastSeed   AnswerSeedSpec
	lastWindow [2]float64
	lastNotes  []SnapNote
	fail       error
	notes      *fakeNotes
}

func (f *answerSeedFakeSeeder) SeedAnswerClip(_ PresetTarget, answerTrack string, seed AnswerSeedSpec, window [2]float64, notes []SnapNote) (AnswerSeedReceipt, error) {
	f.calls++
	f.lastTrack, f.lastSeed, f.lastWindow, f.lastNotes = answerTrack, seed, window, append([]SnapNote(nil), notes...)
	if f.fail != nil {
		return AnswerSeedReceipt{}, f.fail
	}
	if f.notes != nil {
		f.notes.byTrack[answerTrack] = append([]SnapNote(nil), notes...)
	}
	return AnswerSeedReceipt{
		Seeded: true, Track: answerTrack, ClipAlias: seed.ClipAlias,
		ClipID: "clip-seed", NoteCount: len(notes), Window: window,
	}, nil
}

// answerSeedCourse 以 practice2（s17）为当前步的最小课：开课即进 s17，无需先过前序步。
func answerSeedCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s17_technique", Kind: KindPractice2Technique, Title: "实践二", AnswerTrack: "答题二",
			MeterNum: 4, MeterDen: 4, ClickEnabled: true, BeatsPerBar: 4,
			JudgeWindow:  [2]float64{0, 0},
			ReferenceKey: "exercise2-prototype",
			AnswerSeed:   &AnswerSeedSpec{Material: "exercise2-prototype", ClipAlias: "answer2-exercise2-prototype", Bars: 2}},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

// newAnswerSeedFixture 建含 References/Seeder 的引擎夹具；seedNotes=答题轨现有音符。
func newAnswerSeedFixture(t *testing.T, seedNotes []SnapNote) (*engineFixture, *answerSeedFakeSeeder) {
	t.Helper()
	f := newEngineFixture(t, answerSeedCourse())
	f.notes.byTrack["答题二"] = append([]SnapNote(nil), seedNotes...)
	seeder := &answerSeedFakeSeeder{notes: f.notes}
	f.engine.seeder = seeder
	f.engine.refs = func(key string) ([]lessonjudge.Note, bool) {
		if key != "exercise2-prototype" {
			return nil, false
		}
		return append([]lessonjudge.Note(nil), answerSeedNotes...), true
	}
	if _, err := f.engine.Start(f.path, f.uuid, "c-seed"); err != nil {
		t.Fatalf("start: %v", err)
	}
	return f, seeder
}

// enterSeedStep 进 s17（work）。
func enterSeedStep(t *testing.T, f *engineFixture) *EnterReceipt {
	t.Helper()
	receipt, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "work")
	if err != nil {
		t.Fatalf("enter s17: %v", err)
	}
	return receipt
}

// TestEngineAnswerSeedEmptyTrackSeeds 空轨：写入 7 音/2 小节（[0,8] 拍），回执披露。
func TestEngineAnswerSeedEmptyTrackSeeds(t *testing.T) {
	f, seeder := newAnswerSeedFixture(t, nil)
	receipt := enterSeedStep(t, f)
	if receipt.Preset == nil || receipt.Preset.AnswerSeed == nil {
		t.Fatalf("进题回执缺 answer_seed：%+v", receipt.Preset)
	}
	seed := receipt.Preset.AnswerSeed
	if !seed.Seeded || seed.Skipped || seed.NoteCount != 7 {
		t.Fatalf("空轨应 seeded 7 音，got %+v", *seed)
	}
	if seed.Track != "答题二" || seed.ClipAlias != "answer2-exercise2-prototype" || seed.ClipID != "clip-seed" {
		t.Fatalf("预置回执轨/别名/clip 不符：%+v", *seed)
	}
	if seed.Window != [2]float64{0, 8} {
		t.Fatalf("预置区拍窗应为 [0,8]（bars=2 × 4/4），got %v", seed.Window)
	}
	if seeder.calls != 1 || seeder.lastTrack != "答题二" || seeder.lastSeed.Bars != 2 {
		t.Fatalf("seeder 调用参数不符：calls=%d track=%q seed=%+v", seeder.calls, seeder.lastTrack, seeder.lastSeed)
	}
	if len(seeder.lastNotes) != 7 || seeder.lastNotes[0] != (SnapNote{Start: 0, Duration: 1, Pitch: 60}) ||
		seeder.lastNotes[6] != (SnapNote{Start: 6, Duration: 2, Pitch: 67}) {
		t.Fatalf("写入音符应逐音等于 seed manifest（含绝对起拍），got %+v", seeder.lastNotes)
	}
}

// TestEngineAnswerSeedReentryDoesNotRepeat 同一步重进（work 重放）：轨内已有 7 音=
// skipped，seeder 不再调用（不重复、不覆盖）。
func TestEngineAnswerSeedReentryDoesNotRepeat(t *testing.T) {
	f, seeder := newAnswerSeedFixture(t, nil)
	enterSeedStep(t, f)
	second := enterSeedStep(t, f)
	if second.Preset == nil || second.Preset.AnswerSeed == nil {
		t.Fatalf("重进回执缺 answer_seed：%+v", second.Preset)
	}
	seed := second.Preset.AnswerSeed
	if !seed.Skipped || seed.Seeded {
		t.Fatalf("重进应 skipped，got %+v", *seed)
	}
	if !strings.Contains(seed.Reason, "已有") {
		t.Fatalf("skipped 原因应中文可读（已有内容），got %q", seed.Reason)
	}
	if seeder.calls != 1 {
		t.Fatalf("重进不得重复调用 seeder（calls=%d）", seeder.calls)
	}
	if f.notes.reads < 2 {
		t.Fatalf("重进须先读答题轨判定是否为空（reads=%d）", f.notes.reads)
	}
}

// TestEngineAnswerSeedNonEmptyTrackSkips 学生已有内容：进题不覆盖、不调用 seeder。
func TestEngineAnswerSeedNonEmptyTrackSkips(t *testing.T) {
	studentNotes := []SnapNote{{Start: 8, Duration: 1, Pitch: 72}}
	f, seeder := newAnswerSeedFixture(t, studentNotes)
	receipt := enterSeedStep(t, f)
	seed := receipt.Preset.AnswerSeed
	if seed == nil || !seed.Skipped || seed.Seeded {
		t.Fatalf("非空轨应 skipped，got %+v", seed)
	}
	if seeder.calls != 0 {
		t.Fatalf("非空轨不得调用 seeder（calls=%d）", seeder.calls)
	}
	if len(f.notes.byTrack["答题二"]) != 1 || f.notes.byTrack["答题二"][0].Pitch != 72 {
		t.Fatalf("学生内容不得被覆盖：%+v", f.notes.byTrack["答题二"])
	}
}

// TestEngineAnswerSeedRedoEmptyReseeds mark 全 done 后 redo：空轨仍重放预置。
func TestEngineAnswerSeedRedoEmptyReseeds(t *testing.T) {
	f, seeder := newAnswerSeedFixture(t, nil)
	markStepsDone(t, f)
	if _, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "redo"); err != nil {
		t.Fatalf("redo: %v", err)
	}
	if seeder.calls != 1 {
		t.Fatalf("redo 空轨应重放预置（calls=%d）", seeder.calls)
	}
}

// TestEngineAnswerSeedRedoNonEmptySkips redo：轨内已有内容=skipped（不重放、不清空）。
func TestEngineAnswerSeedRedoNonEmptySkips(t *testing.T) {
	f, seeder := newAnswerSeedFixture(t, []SnapNote{{Start: 0, Duration: 1, Pitch: 60}})
	markStepsDone(t, f)
	receipt, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "redo")
	if err != nil {
		t.Fatalf("redo: %v", err)
	}
	if receipt.Preset == nil || receipt.Preset.AnswerSeed == nil || !receipt.Preset.AnswerSeed.Skipped {
		t.Fatalf("redo 非空轨应 skipped：%+v", receipt.Preset)
	}
	if seeder.calls != 0 {
		t.Fatalf("redo 非空轨不得重放预置（calls=%d）", seeder.calls)
	}
}

// markStepsDone 把会话所有步置 done（redo 前置：无 active step）。
func markStepsDone(t *testing.T, f *engineFixture) {
	t.Helper()
	root := mustAgentRoot(t, f.path, f.uuid)
	st, _, err := LoadSession(root, f.uuid, answerSeedCourse())
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	for i := range st.Steps {
		st.Steps[i].State = StepDone
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
}

// TestEngineAnswerSeedSeamMissingFailsHonest 写入缝未注入：声明了 answer_seed 的步
// fail-honest（seam_not_configured），不静默跳过预置。
func TestEngineAnswerSeedSeamMissingFailsHonest(t *testing.T) {
	f := newEngineFixture(t, answerSeedCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	_, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "work")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeSeamNotConfigured {
		t.Fatalf("缺 seeder 应 seam_not_configured，got %v", err)
	}
}

// TestEngineAnswerSeedNotesReaderMissingFailsHonest 读缝未注入：无法确认轨内是否
// 已有内容 → 拒绝预置（fail-honest，不允许盲写覆盖）。
func TestEngineAnswerSeedNotesReaderMissingFailsHonest(t *testing.T) {
	f := newEngineFixture(t, answerSeedCourse())
	f.engine.seeder = &answerSeedFakeSeeder{}
	f.engine.refs = func(string) ([]lessonjudge.Note, bool) { return answerSeedNotes, true }
	f.engine.notes = nil
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	_, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "work")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeSeamNotConfigured {
		t.Fatalf("缺 notes reader 应 seam_not_configured，got %v", err)
	}
}

// TestEngineAnswerSeedWindowTooSmallFailsClosed bars 小于音符跨度：拒绝（不裁剪不猜）。
func TestEngineAnswerSeedWindowTooSmallFailsClosed(t *testing.T) {
	cfg := answerSeedCourse()
	cfg.Steps[0].AnswerSeed = &AnswerSeedSpec{Material: "exercise2-prototype", ClipAlias: "seed-small", Bars: 1}
	f := newEngineFixture(t, cfg)
	f.notes.byTrack["答题二"] = nil
	seeder := &answerSeedFakeSeeder{notes: f.notes}
	f.engine.seeder = seeder
	f.engine.refs = func(string) ([]lessonjudge.Note, bool) { return answerSeedNotes, true }
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	_, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "work")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeInvalidInput {
		t.Fatalf("bars 不足应以 invalid_input 拒绝，got %v", err)
	}
	if seeder.calls != 0 {
		t.Fatalf("失败路径不得调用 seeder（calls=%d）", seeder.calls)
	}
}

// TestEngineAnswerSeedReferenceMissing material 无参照音符：拒绝（不写空片段）。
func TestEngineAnswerSeedReferenceMissing(t *testing.T) {
	f := newEngineFixture(t, answerSeedCourse())
	seeder := &answerSeedFakeSeeder{}
	f.engine.seeder = seeder
	f.engine.refs = func(string) ([]lessonjudge.Note, bool) { return nil, false }
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatalf("start: %v", err)
	}
	_, err := f.engine.EnterStep(f.path, f.uuid, "s17_technique", "work")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeReferenceMissing {
		t.Fatalf("缺参照音符应 reference_missing，got %v", err)
	}
	if seeder.calls != 0 {
		t.Fatalf("失败路径不得调用 seeder（calls=%d）", seeder.calls)
	}
}
