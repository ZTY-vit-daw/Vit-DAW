package lessonrun

// 状态机迁移全覆盖测试（契约 §1.3 T1–T14 + 记录回指一致性 A10 + §5 裁定落点）。
// 测试卫生：零 IO、零进程、零 LLM；时间戳固定注入。

import (
	"strings"
	"testing"
)

func mustNew(t *testing.T, cfg *CourseConfig) *SessionState {
	t.Helper()
	st, err := NewSession(cfg, "uuid-1111-2222", "conv-1", "2026-11-25T20:00:00Z")
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	return st
}

// testCourse：opening → knowledge(s1, k-main/k-eq) → practice1 → versions → closing。
func testCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场讲解"},
		{StepID: "s1", Kind: KindKnowledge, Title: "知识点1", KnowledgePoint: "s1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
		{StepID: "p1", Kind: KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s19_versions", Kind: KindFinalVersions, Title: "成曲两版"},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

// current 返回当前 active 节点。
func current(t *testing.T, st *SessionState) StepState {
	t.Helper()
	idx := st.currentStepIndex()
	if idx < 0 {
		t.Fatalf("no active step (all done=%v)", st.AllStepsDone())
	}
	return st.Steps[idx]
}

func expectErrCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %s, got nil", code)
	}
	e, ok := err.(*Error)
	if !ok || e.Code != code {
		t.Fatalf("expected error code %s, got %v", code, err)
	}
}

// T1：初始结构（首节点 active+首相、记录行建行、事件表）。
func TestNewSessionStructure(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	cur := current(t, st)
	if cur.StepID != "s0_opening" || cur.State != StepActive || cur.Phase != PhaseNone {
		t.Fatalf("T1 first step mismatch: %+v", cur)
	}
	if st.Steps[1].State != StepPending {
		t.Fatalf("rest should be pending")
	}
	if len(st.Records) != 0 {
		t.Fatalf("opening has no record row, got %d", len(st.Records))
	}
	if st.Events[0].Kind != EventLessonStarted || st.Events[1].Kind != EventNodeEntered {
		t.Fatalf("T1 events mismatch: %v", st.Events)
	}
}

// 知识点全链：T2 讲解跳过 → T3 答对 → T4 一错提示 → T5 二错高亮换等价题 →
// T7 等价答对记「提示后通过」 → T8 等价再错记「未过」进下一题（Q6/§5-1）。
func TestKnowledgeFlowTransitions(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	// T2 opening continue → done(passed) → s1 active(teach)。
	tr, err := ContinuePassed(st, cfg, "t1")
	if err != nil || tr != "node_done" {
		t.Fatalf("opening continue: %v %q", err, tr)
	}
	cur := current(t, st)
	if cur.StepID != "s1" || cur.Phase != PhaseTeach {
		t.Fatalf("s1 should be active/teach: %+v", cur)
	}
	if rec := st.recordOf("s1"); rec == nil || rec.Result != ResultEmpty {
		t.Fatalf("record row must be created at entry: %+v", st.Records)
	}
	// T2 teach→main（讲解可跳过，§5-3）。
	if tr, err = ContinuePassed(st, cfg, "t2"); err != nil || tr != "phase_advanced" {
		t.Fatalf("teach continue: %v %q", err, tr)
	}
	if cur = current(t, st); cur.Phase != PhaseMain {
		t.Fatalf("phase should be main: %+v", cur)
	}
	// Q3/T3：答对 → correct → 进 p1。
	out, err := SubmitObjective(st, cfg, ObjectiveInput{Correct: true, QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t3")
	if err != nil || out.Outcome != "correct" || out.Result != ResultCorrect || !out.Advanced {
		t.Fatalf("correct submit: %v %+v", err, out)
	}
	if cur = current(t, st); cur.StepID != "p1" {
		t.Fatalf("should advance to p1, got %+v", cur)
	}
	if rec := st.recordOf("s1"); rec.Result != ResultCorrect || rec.SubmissionCount != 1 {
		t.Fatalf("s1 record: %+v", rec)
	}
}

// T4/T5/T7/T8 + Q4 计次 + §5-2 点选全对口径不在机器（由 Grade 集合全等承载）。
func TestWrongAnswerFlowAndCounting(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	_, _ = ContinuePassed(st, cfg, "t0") // opening done
	_, _ = ContinuePassed(st, cfg, "t1") // teach→main
	// T4：第一次答错 → 提示，同一题，attempt=1。
	out, err := SubmitObjective(st, cfg, ObjectiveInput{Correct: false, QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t2")
	if err != nil || out.Outcome != "hint" || !out.HintShown || out.Attempt != 1 {
		t.Fatalf("first wrong: %v %+v", err, out)
	}
	if cur := current(t, st); cur.Phase != PhaseMain || cur.Attempt != 1 {
		t.Fatalf("must stay main attempt=1: %+v", cur)
	}
	// T5：第二次答错 → 高亮 + 等价题。
	out, err = SubmitObjective(st, cfg, ObjectiveInput{Correct: false, QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t3")
	if err != nil || out.Outcome != "highlight" || !out.HighlightShown || !out.EquivalentPresented {
		t.Fatalf("second wrong: %v %+v", err, out)
	}
	if cur := current(t, st); cur.Phase != PhaseEquivalent || cur.Attempt != 2 {
		t.Fatalf("must be equivalent attempt=2: %+v", cur)
	}
	if rec := st.recordOf("s1"); rec.CycleAttempt != 2 || rec.SubmissionCount != 2 || rec.EquivalentQuestionID != "k-eq" {
		t.Fatalf("Q4 counting: %+v", rec) // 提交次数记 2（Q4 断言）
	}
	// T7：等价题答对 → passed_after_hint。
	out, err = SubmitObjective(st, cfg, ObjectiveInput{Correct: true, QuestionID: "k-eq", EquivalentQuestionID: "k-eq"}, "t4")
	if err != nil || out.Result != ResultPassedAfterHint {
		t.Fatalf("equivalent correct: %v %+v", err, out)
	}
}

// Q6（§5-1）：等价题也答错 → 记「未过」→ 自动进下一题。
func TestEquivalentWrongRecordsFailed(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	_, _ = ContinuePassed(st, cfg, "t0")
	_, _ = ContinuePassed(st, cfg, "t1")
	_, _ = SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t2")
	out, err := SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t3")
	if err != nil || out.Outcome != "highlight" {
		t.Fatalf("setup highlight: %v %+v", err, out)
	}
	out, err = SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-eq", EquivalentQuestionID: "k-eq"}, "t4")
	if err != nil || out.Outcome != "failed" || out.Result != ResultFailed || !out.Advanced {
		t.Fatalf("Q6 failed path: %v %+v", err, out)
	}
	if cur := current(t, st); cur.StepID != "p1" {
		t.Fatalf("Q6: must advance to next knowledge point, got %+v", cur)
	}
	if rec := st.recordOf("s1"); rec.Result != ResultFailed {
		t.Fatalf("record must keep failed: %+v", rec)
	}
	// 事件审计：三次答错（主用×2 + 等价×1，全记审计）+ highlight + equivalent + node_done(failed)。
	kinds := map[string]int{}
	for _, e := range st.Events {
		if e.StepID == "s1" {
			kinds[e.Kind]++
		}
	}
	if kinds[EventAttemptWrong] != 3 || kinds[EventHighlightShown] != 1 || kinds[EventEquivalentPresented] != 1 {
		t.Fatalf("audit events: %+v", kinds)
	}
}

// T5 fail-closed：无等价题登记 → bank_integrity（不静默）。
func TestSecondWrongWithoutEquivalentFailsClosed(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	_, _ = ContinuePassed(st, cfg, "t0")
	_, _ = ContinuePassed(st, cfg, "t1")
	_, err := SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-main"}, "t2")
	if err != nil {
		t.Fatalf("first wrong: %v", err)
	}
	_, err = SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-main"}, "t3")
	expectErrCode(t, err, ErrCodeBankIntegrity)
}

// T9 实践流：硬条件不过=留在原相（§5-3 卡住）；快照每次提交必回指（A9）；
// 节奏步过→音高步；音高步过→软条件排队（A-4 缝）→done(passed)。
func TestPracticeFlowTransitions(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	for _, at := range []string{"t0", "t1"} {
		_, _ = ContinuePassed(st, cfg, at) // opening done, s1 done
	}
	// 直塞：跳过客观题流（单独测过）——把 s1 直记 done 并推进。
	if idx := st.currentStepIndex(); st.Steps[idx].StepID == "s1" {
		nodeDone(st, cfg, idx, ResultCorrect, "force")
	}
	if cur := current(t, st); cur.StepID != "p1" || cur.Phase != PhaseBrief {
		t.Fatalf("p1 brief expected: %+v", cur)
	}
	if _, err := ContinuePassed(st, cfg, "t2"); err != nil { // brief→rhythm
		t.Fatalf("brief continue: %v", err)
	}
	// T9 fail：硬条件不过 → retry，留 rhythm。
	out, err := SubmitPractice(st, cfg, PracticeInput{
		Phase: PhaseRhythm, Pass: false,
		Snap: RecordSnapRef{SnapshotID: "snap_000001", Seq: 1, Phase: PhaseRhythm, At: "ta"},
	}, "t3")
	if err != nil || out.Outcome != "retry" {
		t.Fatalf("rhythm fail: %v %+v", err, out)
	}
	if cur := current(t, st); cur.Phase != PhaseRhythm || cur.Attempt != 1 {
		t.Fatalf("must stay rhythm: %+v", cur)
	}
	if rec := st.recordOf("p1"); len(rec.Snapshots) != 1 || rec.Snapshots[0].SnapshotID != "snap_000001" {
		t.Fatalf("A9 snapshot ref on failing submit: %+v", rec)
	}
	// T9 rhythm pass → pitch。
	out, err = SubmitPractice(st, cfg, PracticeInput{
		Phase: PhaseRhythm, Pass: true,
		Snap: RecordSnapRef{SnapshotID: "snap_000002", Seq: 2, Phase: PhaseRhythm, At: "tb"},
	}, "t4")
	if err != nil || out.Outcome != "phase_advanced" {
		t.Fatalf("rhythm pass: %v %+v", err, out)
	}
	if cur := current(t, st); cur.Phase != PhasePitch {
		t.Fatalf("should be pitch: %+v", cur)
	}
	// T9 pitch pass → 软条件 pending → node_done → s19_versions。
	out, err = SubmitPractice(st, cfg, PracticeInput{
		Phase: PhasePitch, Pass: true,
		Snap:  RecordSnapRef{SnapshotID: "snap_000003", Seq: 3, Phase: PhasePitch, At: "tc"},
		Facts: []string{"note_count=4"}, Explanation: "我想让第一句往上走",
	}, "t5")
	if err != nil || out.Outcome != "node_done" || out.SoftReviewID == "" {
		t.Fatalf("pitch pass: %v %+v", err, out)
	}
	if len(st.SoftReviews) != 1 || st.SoftReviews[0].Status != SoftReviewPending || st.SoftReviews[0].StudentExplanation != "我想让第一句往上走" {
		t.Fatalf("soft review row: %+v", st.SoftReviews)
	}
	if cur := current(t, st); cur.StepID != "s19_versions" {
		t.Fatalf("should advance to versions: %+v", cur)
	}
	if rec := st.recordOf("p1"); len(rec.Snapshots) != 3 || rec.SubmissionCount != 3 || rec.Result != ResultPassed {
		t.Fatalf("A10 record: %+v", rec) // 3 提交 → 3 快照回指
	}
	// 事件核对：snapshot_saved×3。
	n := 0
	for _, e := range st.Events {
		if e.StepID == "p1" && e.Kind == EventSnapshotSaved {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("snapshot_saved events = %d", n)
	}
}

// T10/T11：S19 单版「听过」确认 + 收局保存门（FIX-S19-YUE2-SINGLE-1：无 A/B 偏好）。
func TestPreferenceAndClose(t *testing.T) {
	cfg := &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s19_versions", Kind: KindFinalVersions, Title: "成曲生成（YuE2 单版）"},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
	st := mustNew(t, cfg)
	if _, err := ContinuePassed(st, cfg, "t2"); err != nil { // brief→versions
		t.Fatalf("versions continue: %v", err)
	}
	if _, err := RecordPreference(st, cfg, "version_c", "t3"); err == nil {
		t.Fatalf("invalid preference must reject")
	}
	out, err := RecordPreference(st, cfg, "listened", "t4")
	if err != nil || !out.Advanced {
		t.Fatalf("preference: %v %+v", err, out)
	}
	if rec := st.recordOf("s19_versions"); rec.Preference != "listened" || rec.Result != ResultPassed {
		t.Fatalf("S19 record: %+v", rec)
	}
	if cur := current(t, st); cur.StepID != "s20_closing" {
		t.Fatalf("should advance to closing: %+v", cur)
	}
	if err := LessonSaved(st, cfg, "我的旋律", "t5"); err != nil {
		t.Fatalf("lesson saved: %v", err)
	}
	if !st.AllStepsDone() {
		t.Fatalf("lesson should be complete")
	}
}

// T12 重做语义（Q6 课后重做 + 裁定 D3）+ 提交次数跨周期累计（A10）。
func TestRedoSemantics(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	// active 期间重做 → blocked_by_gate（D3：卡住=不开 redo）。
	err := RedoStep(st, cfg, "s0_opening", "t1")
	expectErrCode(t, err, ErrCodeBlockedByGate)
	// 首轮：s1 走完整三态链（两次错 + 等价错 = 3 次提交）后推进，其余强推到课完。
	_, _ = ContinuePassed(st, cfg, "t1a") // opening done → s1 teach
	_, _ = ContinuePassed(st, cfg, "t1b") // teach → main
	for i := 0; i < 2; i++ {
		if _, err := SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t1c"); err != nil {
			t.Fatalf("first-cycle wrong %d: %v", i, err)
		}
	}
	out, err := SubmitObjective(st, cfg, ObjectiveInput{QuestionID: "k-eq", EquivalentQuestionID: "k-eq"}, "t1d")
	if err != nil || out.Outcome != "failed" {
		t.Fatalf("first-cycle Q6: %v %+v", err, out)
	}
	for !st.AllStepsDone() {
		idx := st.currentStepIndex()
		nodeDone(st, cfg, idx, ResultPassed, "force")
	}
	// 未知重做目标 → step_not_found。
	if err := RedoStep(st, cfg, "no-such-step", "t2"); err == nil {
		t.Fatalf("unknown redo target must reject")
	}
	// done 目标：课完后重做 s1。
	if err := RedoStep(st, cfg, "s1", "t3"); err != nil {
		t.Fatalf("redo after complete: %v", err)
	}
	cur := current(t, st)
	if cur.StepID != "s1" || cur.Phase != PhaseTeach || cur.Attempt != 0 {
		t.Fatalf("redo state: %+v", cur)
	}
	if rec := st.recordOf("s1"); rec.RedoCount != 1 || rec.CycleAttempt != 0 || rec.SubmissionCount != 3 {
		t.Fatalf("redo record history preserved: %+v", rec)
	}
	// 重做轮：答错链可用，周期计数重新开始、总提交次数累计。
	_, _ = ContinuePassed(st, cfg, "t4")
	out, err = SubmitObjective(st, cfg, ObjectiveInput{Correct: false, QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t5")
	if err != nil || out.Attempt != 1 {
		t.Fatalf("redo cycle counting: %v %+v", err, out)
	}
	if rec := st.recordOf("s1"); rec.SubmissionCount != 4 { // 3(首轮) + 1(重做轮)
		t.Fatalf("submission_count accumulates across cycles: %+v", rec)
	}
}

// T2 守卫：closing 不走 continue（必须经保存门）。
func TestContinueGuards(t *testing.T) {
	cfg := &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
	st := mustNew(t, cfg)
	_, err := ContinuePassed(st, cfg, "t2")
	expectErrCode(t, err, ErrCodeInvalidInput)
	if !strings.Contains(err.Error(), "save gate") {
		t.Fatalf("closing continue error should mention save gate: %v", err)
	}
}

// T13：软条件学生选择（A7 保留观点/继续；只记录不迁移）。
func TestSoftReviewChoice(t *testing.T) {
	cfg := testCourse()
	st := mustNew(t, cfg)
	st.SoftReviews = append(st.SoftReviews, SoftReviewRecord{ReviewID: "review_x", StepID: "p1", Status: SoftReviewPending})
	if err := RecordSoftReviewChoice(st, cfg, "review_x", "keep_opinion", "t1"); err != nil {
		t.Fatalf("choice: %v", err)
	}
	if st.SoftReviews[0].StudentChoice != "keep_opinion" {
		t.Fatalf("choice not recorded: %+v", st.SoftReviews[0])
	}
	expectErrCode(t, RecordSoftReviewChoice(st, cfg, "review_missing", "proceed", "t2"), ErrCodeStepNotFound)
	expectErrCode(t, RecordSoftReviewChoice(st, cfg, "review_x", "whatever", "t3"), ErrCodeInvalidInput)
}
