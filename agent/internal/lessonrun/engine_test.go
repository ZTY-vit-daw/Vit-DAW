package lessonrun

// Engine 编排测试（契约 §3/§4）：bank/judge/preset/notes/saver 缝消费、
// 端点级流程（E1–E9/E12）、A12 恢复、A13 隔离、A11 摘要零 LLM。
// 测试卫生：写入全在 t.TempDir()；零进程、零 LLM；题库/语料为只读在卷数据。

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonjudge"
)

// ---- fakes（契约 D6：fake PresetRunner 注入跑单测）----

type fakePresets struct {
	answerAreaCalls int
	enterCalls      int
	failAnswerArea  error
	lastConfigs     []StepConfig // 522：记录每次进题收到的配置（速度解析断言用）
}

func (f *fakePresets) PresetAnswerArea(t PresetTarget) (PresetReceipt, error) {
	if f.failAnswerArea != nil {
		return PresetReceipt{}, f.failAnswerArea
	}
	f.answerAreaCalls++
	return PresetReceipt{
		TracksAdded: []string{"答题一", "答题二", "答题三", "鼓"}, AllMuted: true,
		ExistingContentUntouched: true, ClickEnabled: true,
	}, nil
}

func (f *fakePresets) EnterStepPreset(t PresetTarget, cfg StepConfig) (PresetReceipt, error) {
	f.enterCalls++
	f.lastConfigs = append(f.lastConfigs, cfg)
	return PresetReceipt{
		UnmutedTrack: cfg.AnswerTrack, MutedTracks: []string{"鼓"},
		MeterApplied: cfg.MeterNum > 0, Meter: fmt.Sprintf("%d/%d", cfg.MeterNum, cfg.MeterDen),
		LoopApplied: cfg.LoopEnd > 0, LoopRegion: [2]float64{cfg.LoopStart, cfg.LoopEnd},
		ClickEnabled: cfg.ClickEnabled, ExistingContentUntouched: true,
	}, nil
}

type fakeNotes struct {
	byTrack map[string][]SnapNote
	reads   int
}

func (f *fakeNotes) AnswerTrackNotes(t PresetTarget, track string, window [2]float64) ([]SnapNote, error) {
	f.reads++
	return append([]SnapNote(nil), f.byTrack[track]...), nil
}

type fakeSaver struct{ saves int }

func (f *fakeSaver) SaveProject(t PresetTarget) error { f.saves++; return nil }

// 合法实践提交片段：节奏=4 音 8 拍全在八分网格；音高=有升有降（自由曲线）。
var (
	validRhythm = []SnapNote{
		{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 60},
		{Start: 4, Duration: 2, Pitch: 60}, {Start: 6, Duration: 2, Pitch: 60},
	}
	validFreeCurve = []SnapNote{
		{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 64},
		{Start: 4, Duration: 2, Pitch: 62}, {Start: 6, Duration: 2, Pitch: 67},
	}
)

// 引擎测试课程：opening → knowledge(s1) → practice1(free_curve) → closing。
func engineCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场讲解"},
		{StepID: "s1", Kind: KindKnowledge, Title: "知识点1", KnowledgePoint: "s1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
		{StepID: "p1", Kind: KindPractice1Form, Title: "实践一·自由曲线", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

func pkgDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(file)
}

type engineFixture struct {
	engine  *Engine
	presets *fakePresets
	notes   *fakeNotes
	saver   *fakeSaver
	path    string
	uuid    string
}

func newEngineFixture(t *testing.T, cfg *CourseConfig) *engineFixture {
	t.Helper()
	f := &engineFixture{
		presets: &fakePresets{}, notes: &fakeNotes{byTrack: map[string][]SnapNote{}}, saver: &fakeSaver{},
		path: filepath.Join(t.TempDir(), "proj.vit"), uuid: "uuid-engine",
	}
	f.engine = NewEngine(Options{
		Course:      cfg,
		BankPath:    filepath.Join(pkgDir(t), "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(pkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     f.presets, Notes: f.notes, Saver: f.saver,
		Now: func() time.Time { return time.Date(2026, 11, 25, 20, 0, 0, 0, time.UTC) },
	})
	return f
}

// E1：A1 预置（四轨+全静音+原有内容不动）+ 幂等恢复。
func TestEngineStartPresetAndResume(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	rc, err := f.engine.Start(f.path, f.uuid, "conv-1")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if !rc.OK || rc.Resumed || rc.Preset == nil {
		t.Fatalf("receipt shape: %+v", rc)
	}
	if len(rc.Preset.TracksAdded) != 4 || !rc.Preset.AllMuted || !rc.Preset.ExistingContentUntouched {
		t.Fatalf("A1 preset: %+v", rc.Preset)
	}
	if rc.Session == nil || rc.Session.CurrentStepID != "s0_opening" || len(rc.Session.Steps) != 4 {
		t.Fatalf("session summary: %+v", rc.Session)
	}
	if f.presets.answerAreaCalls != 1 {
		t.Fatalf("preset answer area should run once: %d", f.presets.answerAreaCalls)
	}
	// FIX-LESSON-RESUME-A1-1：resumed 路径先重放 A1（幂等：已存在轨只补静音）再 A2，
	// 防止工程被覆盖后答题一/二丢失、A2 仍按「四条都在」返回成功。fakePresets 每调
	// 一次都报四条 added（非幂等假面），故此处核对的是「A1 被再次调用」而非 added 为空；
	// 幂等语义由 lessonpreset/chat 真实现测试钉住。
	rc2, err := f.engine.Start(f.path, f.uuid, "conv-2")
	if err != nil || !rc2.Resumed {
		t.Fatalf("resume: %v %+v", err, rc2)
	}
	if f.presets.answerAreaCalls != 2 {
		t.Fatalf("resumed 路径须先重放 A1（calls=%d）", f.presets.answerAreaCalls)
	}
	if rc2.AnswerArea == nil || !rc2.AnswerArea.AllMuted {
		t.Fatalf("resumed 回执须披露 A1 结果：%+v", rc2.AnswerArea)
	}
	// A12 换会话：恢复成功且 conversation_id 更新仅记录。
	st, _, err := LoadSession(mustAgentRoot(t, f.path, f.uuid), f.uuid, engineCourse())
	if err != nil {
		t.Fatal(err)
	}
	if st.ConversationID != "conv-2" {
		t.Fatalf("conversation_id should update: %q", st.ConversationID)
	}
}

func mustAgentRoot(t *testing.T, projectPath, projectUUID string) string {
	t.Helper()
	root, err := agentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// D-4 未就绪：无 bank → start 诚实拒绝（bank_not_ready），课不可启动。
func TestEngineBankNotReadyDisclosure(t *testing.T) {
	f := &engineFixture{
		presets: &fakePresets{}, notes: &fakeNotes{byTrack: map[string][]SnapNote{}},
		path: filepath.Join(t.TempDir(), "proj.vit"), uuid: "u",
	}
	f.engine = NewEngine(Options{Course: engineCourse(), Presets: f.presets, Notes: f.notes, Saver: f.saver})
	_, err := f.engine.Start(f.path, f.uuid, "c")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeBankNotReady {
		t.Fatalf("bank_not_ready expected: %v", err)
	}
	// 预置失败 → preset_failed 如实报（A1 不假装完成）。
	f2 := newEngineFixture(t, engineCourse())
	f2.presets.failAnswerArea = errors.New("kernel add_track rejected")
	_, err = f2.engine.Start(f2.path, f2.uuid, "c")
	if !errors.As(err, &e) || e.Code != ErrCodePresetFailed {
		t.Fatalf("preset_failed expected: %v", err)
	}
	// 失败后不建会话（诚实中止）。
	if _, err := os.Stat(SessionPath(mustAgentRoot(t, f2.path, f2.uuid))); !os.IsNotExist(err) {
		t.Fatalf("failed start must not create session")
	}
}

// E2/A2：进题预置（mute 切换+拍号+循环为绝对设定值）；导航守卫（裁定 D2）。
func TestEngineEnterStepAndGates(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	// work 非当前步（pending 的 s1）→ blocked_by_gate。
	_, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeBlockedByGate {
		t.Fatalf("forward jump must be gated: %v", err)
	}
	// review 任意步：只读、不改状态、不动预置。
	rc, err := f.engine.EnterStep(f.path, f.uuid, "p1", "review")
	if err != nil || rc.Mode != "review" || rc.Preset != nil {
		t.Fatalf("review: %v %+v", err, rc)
	}
	if f.presets.enterCalls != 0 {
		t.Fatalf("review must not touch audio: %d calls", f.presets.enterCalls)
	}
	// 推进到 p1（opening continue → s1 teach→main → 答对 → p1）。
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans.Outcome != "correct" {
		t.Fatalf("answer B (复算答案): %v %+v", err, ans)
	}
	rc, err = f.engine.EnterStep(f.path, f.uuid, "p1", "work")
	if err != nil {
		t.Fatalf("work p1: %v", err)
	}
	if rc.Preset == nil || rc.Preset.UnmutedTrack != "答题一" || !rc.Preset.MeterApplied || rc.Preset.Meter != "4/4" {
		t.Fatalf("A2 preset: %+v", rc.Preset)
	}
	if !rc.Step.ClickEnabled {
		t.Fatalf("p1 click gate flag: %+v", rc.Step)
	}
	// done 步 work → 提示走 redo。
	_, err = f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	if !errors.As(err, &e) || e.Code != ErrCodeNotActiveStep {
		t.Fatalf("done step work: %v", err)
	}
	// active 期间 redo（裁定 D3）→ blocked_by_gate。
	_, err = f.engine.EnterStep(f.path, f.uuid, "s1", "redo")
	if !errors.As(err, &e) || e.Code != ErrCodeBlockedByGate {
		t.Fatalf("redo while active: %v", err)
	}
	// 未知步。
	_, err = f.engine.EnterStep(f.path, f.uuid, "no-such", "review")
	if !errors.As(err, &e) || e.Code != ErrCodeStepNotFound {
		t.Fatalf("unknown step: %v", err)
	}
}

// E3 全链（Q3/Q4/Q5/§5-2）+ E5/E6。
func TestEngineObjectiveFlowWithBank(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.engine.Continue(f.path, f.uuid, "", "") // opening done → s1 teach
	// teach→main，回执附主用题载荷（P5 固定内容）。
	rc, err := f.engine.Continue(f.path, f.uuid, "", "")
	if err != nil || rc.Transition != "phase_advanced" || rc.Payload == nil {
		t.Fatalf("continue to main: %v %+v", err, rc)
	}
	if rc.Payload.QuestionID != "k-main" || rc.Payload.Answer != "B" || !rc.Payload.PhraseOnly {
		t.Fatalf("payload shape: %+v", rc.Payload)
	}
	// §5-2 点选全对才算对：错键 → 一错提示（Q4）。
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "A", nil)
	if err != nil || ans.Outcome != "hint" || ans.Hint == "" || ans.Attempt != 1 {
		t.Fatalf("hint outcome: %v %+v", err, ans)
	}
	// E5：提示复显可用。
	hint, err := f.engine.Hint(f.path, f.uuid)
	if err != nil || !hint.Available || hint.Hint != "引擎测试提示：再听一遍开头四个音的高度关系。" {
		t.Fatalf("hint endpoint: %v %+v", err, hint)
	}
	// E6：main 相等价题未激活。
	eq, err := f.engine.Equivalent(f.path, f.uuid)
	if err != nil || eq.Active {
		t.Fatalf("equivalent inactive: %v %+v", err, eq)
	}
	// 二错 → highlight（选择题=整窗 fallback，裁定 D1）+ 等价题载荷。
	ans, err = f.engine.SubmitAnswer(f.path, f.uuid, "", "C", nil)
	if err != nil || ans.Outcome != "highlight" || ans.Highlight == nil || ans.Highlight.Kind != "window" {
		t.Fatalf("highlight outcome: %v %+v", err, ans)
	}
	if len(ans.Highlight.Materials) != 1 || ans.Highlight.Materials[0].Ref != "pitch-repeat-v2" {
		t.Fatalf("highlight window: %+v", ans.Highlight)
	}
	if ans.Equivalent == nil || ans.Equivalent.QuestionID != "k-eq" || ans.Equivalent.Type != lessonbank.TypeScoreClick {
		t.Fatalf("equivalent payload: %+v", ans.Equivalent)
	}
	eq, err = f.engine.Equivalent(f.path, f.uuid)
	if err != nil || !eq.Active || eq.Payload == nil {
		t.Fatalf("equivalent active: %v %+v", err, eq)
	}
	// §5-2 点选全对：复算集合=8 处；多点点错=答错（走 Q6 未过）。
	clickSet := append([]int(nil), eq.Payload.ClickOrdinals...)
	if len(clickSet) != 8 {
		t.Fatalf("computed click set should be 8: %v", clickSet)
	}
	bad := append(append([]int(nil), clickSet[:3]...), 99)
	ans, err = f.engine.SubmitAnswer(f.path, f.uuid, "", "", bad)
	if err != nil || ans.Outcome != "failed" || ans.Result != ResultFailed {
		t.Fatalf("partial click must be wrong → Q6 failed: %v %+v", err, ans)
	}
	if rec := ans.Record; rec == nil || rec.Result != ResultFailed || rec.SubmissionCount != 3 {
		t.Fatalf("record: %+v", ans.Record)
	}
	// 等价题全对 → passed_after_hint（重做后再跑一遍用正确点选）。
	// （此处流程已进 p1；重做验证见 TestEngineRedoRestoreLifecycle。）
}

// E4（A8 两步作答 + 硬条件白话 + A9 快照）+ A2 循环/静音 + §5-2 无关。
func TestEnginePracticeFlowWithFakeKernel(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans.Outcome != "correct" {
		t.Fatalf("setup: %v %+v", err, ans)
	}
	if _, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("brief→rhythm: %v", err)
	}
	// 提交：节奏不合法（3 音 6 拍）→ 硬条件白话逐条、retry、快照已存。
	f.notes.byTrack["答题一"] = []SnapNote{{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 60}, {Start: 4, Duration: 2, Pitch: 60}}
	pr, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", "")
	if err != nil {
		t.Fatalf("rhythm fail submit: %v", err)
	}
	if pr.Outcome != "retry" || pr.Judgment == nil || pr.Judgment.Pass {
		t.Fatalf("rhythm fail shape: %+v", pr)
	}
	phrases := 0
	for _, c := range pr.Judgment.Conditions {
		if !c.Pass && c.Phrase != "" {
			phrases++
		}
	}
	if phrases < 2 { // 合计拍数不过 + 音数不足
		t.Fatalf("hard-condition phrases: %+v", pr.Judgment.Conditions)
	}
	if pr.Snapshot == nil || pr.Snapshot.Seq != 1 || pr.Record == nil || len(pr.Record.Snapshots) != 1 {
		t.Fatalf("A9 snapshot on failing submit: %+v", pr)
	}
	// 相位错提交（pitch 还没解锁）→ invalid_input。
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", ""); err == nil {
		t.Fatalf("phase mismatch must reject")
	}
	// 节奏过 → 音高步。
	f.notes.byTrack["答题一"] = validRhythm
	pr, err = f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", "")
	if err != nil || pr.Outcome != "phase_advanced" {
		t.Fatalf("rhythm pass: %v %+v", err, pr)
	}
	// 音高步过（自由曲线=有升有降）→ 软条件 pending + node_done。
	f.notes.byTrack["答题一"] = validFreeCurve
	pr, err = f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", "第一句想往上走")
	if err != nil || pr.Outcome != "node_done" || pr.SoftReviewID == "" {
		t.Fatalf("pitch pass: %v %+v", err, pr)
	}
	if pr.Record.SubmissionCount != 3 || len(pr.Record.Snapshots) != 3 {
		t.Fatalf("A10 traceability: %+v", pr.Record)
	}
	// E7：软条件学生选择（A7 永远放行）。
	cont, err := f.engine.Continue(f.path, f.uuid, pr.SoftReviewID, "keep_opinion")
	if err != nil || cont.Transition != "soft_review_recorded" || cont.StudentChoice != "keep_opinion" {
		t.Fatalf("soft choice: %v %+v", err, cont)
	}
	// 快照回看：E10/E11。
	snaps, err := f.engine.Snapshots(f.path, f.uuid, "p1")
	if err != nil || len(snaps.Items) != 3 {
		t.Fatalf("snapshots list: %v %d", err, len(snaps.Items))
	}
	snap, err := f.engine.Snapshot(f.path, f.uuid, snaps.Items[0].SnapshotID)
	if err != nil || len(snap.Item.Notes) != 3 || snap.Row.StepID != "p1" {
		t.Fatalf("snapshot view: %v %+v", err, snap)
	}
}

// E9/A11：保存门 + 摘要零 LLM + A12 重启恢复 + T12 重做全周期。
func TestEngineCloseSummaryAndLifecycle(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans.Outcome != "correct" {
		t.Fatalf("setup: %v %+v", err, ans)
	}
	// 完成 p1（进题→节奏过→音高过）→ closing active。
	if _, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	f.notes.byTrack["答题一"] = validRhythm
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", ""); err != nil {
		t.Fatal(err)
	}
	f.notes.byTrack["答题一"] = validFreeCurve
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", ""); err != nil {
		t.Fatal(err)
	}
	// closing active → close（fake saver）。
	closeRC, err := f.engine.Close(f.path, f.uuid, "我的旋律")
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if !closeRC.LessonSaved || closeRC.Summary == nil || !closeRC.Summary.Completed || !closeRC.Summary.LLMFree {
		t.Fatalf("close receipt: %+v", closeRC)
	}
	// 532：Start 的 A1 预置后立即落盘（防「会话在、工程轨不在」的重启错位），
	// close 再落盘一次 → 本用例共 2 次。
	if f.saver.saves != 2 {
		t.Fatalf("saver should be called twice (lesson start preset save + close save): %d", f.saver.saves)
	}
	// E12 摘要与记录一致（A11：每行对得上；无 LLM 文本字段）。
	sum, err := f.engine.Summary(f.path, f.uuid)
	if err != nil || len(sum.Rows) != 2 || sum.Rows[0].StepID != "s1" || sum.Rows[0].Result != ResultCorrect {
		t.Fatalf("summary rows: %v %+v", err, sum.Rows)
	}
	if sum.Rows[1].StepID != "p1" || sum.Rows[1].Result != ResultPassed || sum.Rows[1].SubmissionCount != 2 || sum.Rows[1].SnapshotCount != 2 {
		t.Fatalf("practice summary row: %+v", sum.Rows[1])
	}
	// A12：新引擎实例（=重启）读同一工程 → 状态、记录、完成标记全回读一致。
	f2 := newEngineFixture(t, engineCourse())
	f2.path, f2.uuid = f.path, f.uuid
	stateRC, err := f2.engine.State(f2.path, f2.uuid)
	if err != nil || !stateRC.Exists || stateRC.State == nil {
		t.Fatalf("restore read: %v %+v", err, stateRC)
	}
	if !stateRC.State.AllStepsDone() || stateRC.RestoreReport == nil {
		t.Fatalf("restored state: completed=%v report=%+v", stateRC.State.AllStepsDone(), stateRC.RestoreReport)
	}
	sum2, err := f2.engine.Summary(f2.path, f2.uuid)
	if err != nil || len(sum2.Rows) != 2 || sum2.Rows[0].Result != ResultCorrect || sum2.Rows[1].Result != ResultPassed {
		t.Fatalf("post-restart summary: %v %+v", err, sum2.Rows)
	}
	// T12/Q6：课后重做 → 答错链 → 未过（结果更新，快照/事件保留）。
	if _, err := f2.engine.EnterStep(f2.path, f2.uuid, "s1", "redo"); err != nil {
		t.Fatalf("redo: %v", err)
	}
	if _, err := f2.engine.Continue(f2.path, f2.uuid, "", ""); err != nil { // teach→main
		t.Fatal(err)
	}
	if _, err := f2.engine.SubmitAnswer(f2.path, f2.uuid, "", "C", nil); err != nil { // 一错
		t.Fatal(err)
	}
	if _, err := f2.engine.SubmitAnswer(f2.path, f2.uuid, "", "A", nil); err != nil { // 二错→等价
		t.Fatal(err)
	}
	ans, err = f2.engine.SubmitAnswer(f2.path, f2.uuid, "", "", []int{1}) // 等价再错
	if err != nil || ans.Outcome != "failed" {
		t.Fatalf("redo cycle failed path: %v %+v", err, ans)
	}
	sum3, err := f2.engine.Summary(f2.path, f2.uuid)
	if err != nil || sum3.Rows[0].Result != ResultFailed || sum3.Rows[0].RedoCount != 1 {
		t.Fatalf("redo summary: %v %+v", err, sum3.Rows)
	}
	// 完整事件审计仍在（A10 回指原始提交）。
	st, _, err := LoadSession(mustAgentRoot(t, f.path, f.uuid), f.uuid, engineCourse())
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, ev := range st.Events {
		found[ev.Kind] = true
	}
	if !found[EventRedoStarted] || !found[EventAttemptWrong] || !found[EventEquivalentPresented] {
		t.Fatalf("audit trail: %+v", found)
	}
}

// 533-D4：redo 回执按 work 同规则附 Teach/Payload（根因 2：重做进来讲稿卡/
// 题目是空的）。redo 入口相位恒为 initialPhase（knowledge=teach；RedoStep 的
// 守卫与记录语义不动）→ knowledge 步 Teach 在场、Payload 不在场（P5：答案面
// 零到达 teach 相）；「推进到 main」的题目载荷经 E7 Continue 既有缝携带。
// Mode 保持 "redo"；active 期间 redo → blocked_by_gate（裁定 D3）不得改。
func TestEngineRedoReceiptTeachPayloadRule(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	// 走完整课（opening → s1 答对 → p1 两步过 → close）→ 无 active 步，redo 可用。
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans.Outcome != "correct" {
		t.Fatalf("setup s1: %v %+v", err, ans)
	}
	if _, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	f.notes.byTrack["答题一"] = validRhythm
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", ""); err != nil {
		t.Fatal(err)
	}
	f.notes.byTrack["答题一"] = validFreeCurve
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Close(f.path, f.uuid, "重做回执"); err != nil {
		t.Fatal(err)
	}
	// 非 knowledge 步（practice1）redo：A2 预置重放 + 相位复位 brief；讲稿卡按
	// work 同规则尝试附（本 fixture 无讲稿体、p1 无题=teach 恒 nil，与 work 分支同形）。
	prc, err := f.engine.EnterStep(f.path, f.uuid, "p1", "redo")
	if err != nil || prc.Mode != "redo" || prc.Step.Phase != PhaseBrief || prc.Preset == nil {
		t.Fatalf("redo p1: %v mode=%s step=%+v preset=%+v", err, prc.Mode, prc.Step, prc.Preset)
	}
	// 走完 p1 重做周期 → 再次无 active 步。
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", ""); err != nil {
		t.Fatal(err)
	}
	// knowledge 步 redo：Teach 在场（bank 材料切片）、Payload 不在场（P5 负例锚点）。
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "redo")
	if err != nil {
		t.Fatalf("redo s1: %v", err)
	}
	if rc.Mode != "redo" || rc.Step.Phase != PhaseTeach {
		t.Fatalf("redo receipt mode/phase: mode=%s phase=%s", rc.Mode, rc.Step.Phase)
	}
	if rc.Teach == nil || len(rc.Teach.Materials) == 0 {
		t.Fatalf("redo must carry teach materials: %+v", rc.Teach)
	}
	if rc.Payload != nil {
		t.Fatalf("P5: redo at teach phase must not carry answer payload: %+v", rc.Payload)
	}
	// 重做周期推进到 main：题目载荷经 Continue（E7 既有缝）在场——题不再是空的。
	cont, err := f.engine.Continue(f.path, f.uuid, "", "")
	if err != nil || cont.Transition != "phase_advanced" || cont.Payload == nil || cont.Payload.QuestionID != "k-main" {
		t.Fatalf("redo cycle teach→main payload: %v %+v", err, cont)
	}
	// main 相（active）下 redo 请求仍被守卫拒绝（裁定 D3，守卫不动）。
	_, err = f.engine.EnterStep(f.path, f.uuid, "s1", "redo")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeBlockedByGate {
		t.Fatalf("redo while active must gate: %v", err)
	}
	// 答对 → done（main 相收尾）→ 再 redo：相位复位 teach，Teach 再度在场。
	ans2, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans2.Outcome != "correct" {
		t.Fatalf("redo cycle correct: %v %+v", err, ans2)
	}
	rc2, err := f.engine.EnterStep(f.path, f.uuid, "s1", "redo")
	if err != nil {
		t.Fatalf("second redo: %v", err)
	}
	if rc2.Mode != "redo" || rc2.Step.Phase != PhaseTeach || rc2.Teach == nil || rc2.Payload != nil {
		t.Fatalf("second redo receipt: mode=%s phase=%s teach=%+v payload=%+v", rc2.Mode, rc2.Step.Phase, rc2.Teach, rc2.Payload)
	}
	// RedoStep 记录语义不动：RedoCount 随两次 redo 递增到 2（T12）。
	sum, err := f.engine.Summary(f.path, f.uuid)
	if err != nil || sum.Rows[0].RedoCount != 2 {
		t.Fatalf("redo count: %v %+v", err, sum.Rows[0])
	}
}

// E12/A13：无会话工程=空视图（Exists=false），不落任何文件。
func TestEngineEmptyProjectViews(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	sum, err := f.engine.Summary(f.path, f.uuid)
	if err != nil || sum.Exists || len(sum.Rows) != 0 {
		t.Fatalf("empty summary view: %v %+v", err, sum)
	}
	state, err := f.engine.State(f.path, f.uuid)
	if err != nil || state.Exists {
		t.Fatalf("empty state view: %v %+v", err, state)
	}
	snaps, err := f.engine.Snapshots(f.path, f.uuid, "")
	if err != nil || snaps.Exists || len(snaps.Items) != 0 {
		t.Fatalf("empty snapshots view: %v %+v", err, snaps)
	}
	root := mustAgentRoot(t, f.path, f.uuid)
	if _, err := os.Stat(filepath.Join(root, LessonDirName)); !os.IsNotExist(err) {
		t.Fatalf("A13: empty project must have no lesson dir (err=%v)", err)
	}
	// 无会话时的操作类端点：no_session。
	_, err = f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeNoSession {
		t.Fatalf("no_session: %v", err)
	}
}

// A13：两工程各上一部分课互不串（同一引擎实例）。
func TestEngineTwoProjectIsolation(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	pathB := filepath.Join(t.TempDir(), "projB.vit")
	uuidB := "uuid-B"
	if _, err := f.engine.Start(f.path, f.uuid, "cA"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Start(pathB, uuidB, "cB"); err != nil {
		t.Fatal(err)
	}
	// A 推进两步（opening done → s1 main）。
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	// B 仍停在 opening（会话存在但零记录行——opening 无题）。
	sumB, err := f.engine.Summary(pathB, uuidB)
	if err != nil || !sumB.Exists || len(sumB.Rows) != 0 {
		t.Fatalf("B must be untouched: %v %+v", err, sumB)
	}
	rcB, err := f.engine.State(pathB, uuidB)
	if err != nil || !rcB.Exists || rcB.State.Steps[0].State != StepActive {
		t.Fatalf("B state: %v %+v", err, rcB)
	}
	sumA, err := f.engine.Summary(f.path, f.uuid)
	if err != nil || len(sumA.Rows) != 1 || sumA.Rows[0].StepID != "s1" {
		t.Fatalf("A state: %v %+v", err, sumA.Rows)
	}
}

// 实践二：手法闭集 + P3 门（清单 §5-4）+ 参照缝（D-3 manifest 注入）。
func TestEnginePractice2TechniqueAndGates(t *testing.T) {
	cfg := &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s17_technique", Kind: KindPractice2Technique, Title: "实践二",
			AnswerTrack: "答题二", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 0}, BeatsPerBar: 4, ReferenceKey: "exercise2-prototype"},
	}}
	f := newEngineFixture(t, cfg)
	refs := func(key string) ([]lessonjudge.Note, bool) {
		if key == "exercise2-prototype" {
			return []lessonjudge.Note{{Start: 0, Duration: 1, Pitch: 60}, {Start: 1, Duration: 1, Pitch: 64}, {Start: 2, Duration: 1, Pitch: 62}}, true
		}
		return nil, false
	}
	f.engine.refs = refs
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil { // brief→technique
		t.Fatal(err)
	}
	// P3 门：amplify_meter_change 判定器未实现、展前不启用 → 拒（清单 §5-4）。
	_, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseTechnique, "amplify_meter_change", "")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeInvalidInput || !strings.Contains(err.Error(), "P3") || !strings.Contains(err.Error(), "判定器未实现") {
		t.Fatalf("P3 gate: %v", err)
	}
	// 参照键缺失 → reference_missing（fail-closed）。
	f2 := newEngineFixture(t, cfg)
	f2.engine.refs = func(string) ([]lessonjudge.Note, bool) { return nil, false }
	if _, err := f2.engine.Start(f2.path, f2.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f2.engine.Continue(f2.path, f2.uuid, "", "")
	_, err = f2.engine.SubmitPractice(f2.path, f2.uuid, PhaseTechnique, "ornament", "")
	if !errors.As(err, &e) || e.Code != ErrCodeReferenceMissing {
		t.Fatalf("reference_missing: %v", err)
	}
	// 合法手法：判定器被调（judgment 回执非 nil；通过与否由判定器决定）。
	f.notes.byTrack["答题二"] = []SnapNote{{Start: 0, Duration: 1, Pitch: 60}, {Start: 0.5, Duration: 1, Pitch: 60}, {Start: 1.5, Duration: 1, Pitch: 62}}
	pr, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseTechnique, "ornament", "")
	if err != nil || pr.Judgment == nil || len(pr.Judgment.Conditions) == 0 {
		t.Fatalf("ornament submit: %v %+v", err, pr)
	}
}

// D-3 seed manifest 缝：仓库在卷 manifest 可加载并供 practice2/3 消费。
func TestLoadSeedManifestReferences(t *testing.T) {
	manifest := filepath.Join(pkgDir(t), "..", "..", "..", "coord", "lesson-designs", "music-creation-unit2", "assets", "seed-midi-manifest.json")
	refs, err := LoadSeedManifestReferences(manifest)
	if err != nil {
		t.Fatalf("manifest load: %v", err)
	}
	proto, ok := refs("exercise2-prototype")
	if !ok || len(proto) != 7 {
		t.Fatalf("exercise2-prototype notes: ok=%v n=%d", ok, len(proto))
	}
	rhythm, ok := refs("sanshilipu-first-two-phrases-rhythm")
	if !ok || len(rhythm) != 22 {
		t.Fatalf("sanshilipu notes: ok=%v n=%d", ok, len(rhythm))
	}
	if _, ok := refs("no-such-key"); ok {
		t.Fatalf("missing key must be false")
	}
	// 错误路径 → 诚实错误。
	if _, err := LoadSeedManifestReferences(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatalf("missing manifest must error")
	}
}
