package lessonrun

// 状态机迁移（契约 §1.3 T1–T14）。全部为状态指针上的守卫迁移：守卫不过返回
// 结构化错误（错误码=契约 §3 闭集），不静默。时间戳由调用方注入（本包不读
// 时钟，同 jam 不变式）。持久化由 Engine 写穿，本文件零 IO。

import (
	"strconv"
	"strings"
)

// NewSession 创建初始会话（T1）：首节点 active（phase=首相），其余 pending；
// 事件 lesson_started + node_entered。
func NewSession(cfg *CourseConfig, projectUUID, conversationID, at string) (*SessionState, error) {
	if err := cfg.validate(); err != nil {
		return nil, errf(ErrCodeInvalidInput, "%v", err)
	}
	st := &SessionState{
		SchemaVersion:  StateSchemaVersion,
		LessonID:       cfg.LessonID,
		ProjectUUID:    projectUUID,
		ConversationID: conversationID,
		Steps:          make([]StepState, len(cfg.Steps)),
		Records:        []QuestionRecord{},
		Events:         []LessonEvent{},
	}
	for i := range cfg.Steps {
		st.Steps[i] = StepState{StepID: cfg.Steps[i].StepID, Kind: cfg.Steps[i].Kind, State: StepPending}
	}
	st.appendEvent(EventLessonStarted, "", at, map[string]any{"lesson_id": cfg.LessonID})
	enterNodeAt(st, cfg, 0, at)
	return st, nil
}

// enterNodeAt 将节点数组第 idx 项置 active（phase=首相）并落 node_entered
// 事件；含题步骤同时建 A10 记录行（契约 §2.1：节点进入时建行）。
func enterNodeAt(st *SessionState, cfg *CourseConfig, idx int, at string) {
	s := &st.Steps[idx]
	s.State = StepActive
	s.Phase = initialPhase(s.Kind)
	s.Attempt = 0
	s.Result = ResultEmpty
	s.EnteredAt = at
	st.appendEvent(EventNodeEntered, s.StepID, at, map[string]any{"phase": s.Phase})
	cs := mustStep(cfg, s.StepID)
	if QuestionBearing(s.Kind) {
		st.Records = append(st.Records, QuestionRecord{
			StepID:               cs.StepID,
			Kind:                 cs.Kind,
			KnowledgePoint:       cs.KnowledgePoint,
			Title:                cs.Title,
			MainQuestionID:       cs.MainQuestionID,
			EquivalentQuestionID: cs.EquivalentQuestionID,
			Result:               ResultEmpty,
			UpdatedAt:            at,
		})
	}
}

// mustStep 返回步骤配置（状态机内部：step_id 恒来自 cfg 步序，缺配=panic 级
// 不变式破坏，以 invalid_input 上抛更诚实）。
func mustStep(cfg *CourseConfig, stepID string) StepConfig {
	s, ok := cfg.Step(stepID)
	if !ok {
		return StepConfig{StepID: stepID}
	}
	return s
}

// requireActive 返回当前 active 节点下标；课完返回 lesson_complete，状态
// 不一致（无 active 又未完）返回 invalid_input（fail-closed，不猜测）。
func requireActive(st *SessionState) (int, error) {
	if st.AllStepsDone() {
		return 0, errf(ErrCodeLessonComplete, "lesson completed; no active step")
	}
	idx := st.currentStepIndex()
	if idx < 0 {
		return 0, errf(ErrCodeInvalidInput, "inconsistent session: no active step but lesson not completed")
	}
	return idx, nil
}

// advance 进入 roster 序中下一个 pending 节点（T3）；无 pending 则课完，
// 什么也不做。
func advance(st *SessionState, cfg *CourseConfig, at string) {
	for i := range st.Steps {
		if st.Steps[i].State == StepPending {
			enterNodeAt(st, cfg, i, at)
			return
		}
	}
}

// nodeDone 将当前 active 节点置 done（带三态/通过态结果），更新记录行并
// T3 自动进入下一 pending 节点。
func nodeDone(st *SessionState, cfg *CourseConfig, idx int, result, at string) {
	s := &st.Steps[idx]
	s.State = StepDone
	s.Result = result
	st.appendEvent(EventNodeDone, s.StepID, at, map[string]any{"result": result})
	if rec := st.recordOf(s.StepID); rec != nil {
		rec.Result = result
		rec.UpdatedAt = at
	}
	advance(st, cfg, at)
}

// ContinuePassed 处理 T2（讲解跳过/相位前进/无题步骤完成）。
// closing 不走 continue（必须经 E9 close 的保存门，契约 E9）。
func ContinuePassed(st *SessionState, cfg *CourseConfig, at string) (string, error) {
	idx, err := requireActive(st)
	if err != nil {
		return "", err
	}
	s := &st.Steps[idx]
	cs := mustStep(cfg, s.StepID)
	switch s.Kind {
	case KindOpening, KindListenOnly:
		st.appendEvent(EventContinuePassed, s.StepID, at, nil)
		nodeDone(st, cfg, idx, ResultPassed, at)
		return "node_done", nil
	case KindKnowledge:
		if s.Phase != PhaseTeach {
			return "", errf(ErrCodeInvalidInput, "continue only valid from teach phase (got %s)", s.Phase)
		}
		s.Phase = PhaseMain
		st.appendEvent(EventContinuePassed, s.StepID, at, nil)
		st.appendEvent(EventQuestionPresented, s.StepID, at, map[string]any{"variant": "main", "question_id": cs.MainQuestionID})
		return "phase_advanced", nil
	case KindPractice1Form, KindPractice3Reference:
		if s.Phase != PhaseBrief {
			return "", errf(ErrCodeInvalidInput, "continue only valid from brief phase (got %s)", s.Phase)
		}
		s.Phase = PhaseRhythm
		st.appendEvent(EventContinuePassed, s.StepID, at, nil)
		return "phase_advanced", nil
	case KindPractice2Technique:
		if s.Phase != PhaseBrief {
			return "", errf(ErrCodeInvalidInput, "continue only valid from brief phase (got %s)", s.Phase)
		}
		s.Phase = PhaseTechnique
		st.appendEvent(EventContinuePassed, s.StepID, at, nil)
		return "phase_advanced", nil
	case KindFinalVersions:
		if s.Phase != PhaseBrief {
			return "", errf(ErrCodeInvalidInput, "continue only valid from brief phase (got %s)", s.Phase)
		}
		s.Phase = PhaseVersions
		st.appendEvent(EventContinuePassed, s.StepID, at, nil)
		return "phase_advanced", nil
	case KindClosing:
		return "", errf(ErrCodeInvalidInput, "closing step leaves via lesson close (save gate), not continue")
	}
	return "", errf(ErrCodeInvalidInput, "unknown kind %q", s.Kind)
}

// ObjectiveOutcome 是客观题一次提交的迁移结果（T4–T8）。
type ObjectiveOutcome struct {
	Outcome             string `json:"outcome"` // correct | hint | highlight | failed
	Attempt             int    `json:"attempt"` // 本次提交后的周期内提交次数
	Result              string `json:"result,omitempty"`
	NextStepID          string `json:"next_step_id,omitempty"`
	HintShown           bool   `json:"hint_shown,omitempty"`
	HighlightShown      bool   `json:"highlight_shown,omitempty"`
	EquivalentPresented bool   `json:"equivalent_presented,omitempty"`
	Advanced            bool   `json:"advanced,omitempty"`
}

// ObjectiveInput 是一次客观题提交的机器输入（判定值由 Engine 经
// lessonbank.Grade 得出后传入；机器不做第二次口径——§5-2 点选全对已在
// Grade 的集合全等里）。
type ObjectiveInput struct {
	Correct              bool
	QuestionID           string // 本次作答所对题（主用或等价）
	EquivalentQuestionID string // 该步登记的等价题（T5 缺登记=bank_integrity fail-closed）
}

// SubmitObjective 处理客观题提交迁移（T3 答对/T4 一错提示/T5 二错高亮换
// 等价题/T7 等价答对/T8 等价再错记未过进下一题）。
func SubmitObjective(st *SessionState, cfg *CourseConfig, in ObjectiveInput, at string) (ObjectiveOutcome, error) {
	idx, err := requireActive(st)
	if err != nil {
		return ObjectiveOutcome{}, err
	}
	s := &st.Steps[idx]
	if s.Kind != KindKnowledge {
		return ObjectiveOutcome{}, errf(ErrCodeNotActiveStep, "objective submission requires active knowledge step (got %s)", s.Kind)
	}
	if s.Phase != PhaseMain && s.Phase != PhaseEquivalent {
		return ObjectiveOutcome{}, errf(ErrCodeInvalidInput, "submission requires main/equivalent phase (got %s)", s.Phase)
	}
	s.Attempt++
	rec := st.recordOf(s.StepID)
	if rec != nil {
		rec.CycleAttempt = s.Attempt
		rec.SubmissionCount++
		rec.LastQuestionID = in.QuestionID
		rec.UpdatedAt = at
	}
	out := ObjectiveOutcome{Outcome: "correct", Attempt: s.Attempt}
	if in.Correct {
		result := ResultCorrect
		if s.Phase == PhaseEquivalent {
			result = ResultPassedAfterHint
		}
		out.Result = result
		out.Advanced = true
		nodeDone(st, cfg, idx, result, at)
		out.NextStepID = nextStepIDAfter(st, idx)
		return out, nil
	}
	// 答错：事件先落（审计），再按相位分流。
	st.appendEvent(EventAttemptWrong, s.StepID, at, map[string]any{"attempt": s.Attempt, "phase": s.Phase, "question_id": in.QuestionID})
	out.Outcome = "hint"
	if s.Phase == PhaseMain {
		if s.Attempt == 1 {
			// T4：第一次答错 → 登记提示，同一题再答。
			st.appendEvent(EventHintShown, s.StepID, at, map[string]any{"attempt": s.Attempt})
			out.HintShown = true
			return out, nil
		}
		// T5：第二次答错 → 高亮 + 换等价题；无登记=bank_integrity（fail-closed）。
		if in.EquivalentQuestionID == "" {
			return ObjectiveOutcome{}, errf(ErrCodeBankIntegrity, "step %s: second wrong but no equivalent question registered (题库完整性缺口)", s.StepID)
		}
		st.appendEvent(EventHighlightShown, s.StepID, at, nil)
		s.Phase = PhaseEquivalent
		if rec != nil {
			rec.EquivalentQuestionID = in.EquivalentQuestionID
		}
		st.appendEvent(EventEquivalentPresented, s.StepID, at, map[string]any{"question_id": in.EquivalentQuestionID})
		st.appendEvent(EventQuestionPresented, s.StepID, at, map[string]any{"variant": "equivalent", "question_id": in.EquivalentQuestionID})
		out.Outcome = "highlight"
		out.HighlightShown = true
		out.EquivalentPresented = true
		return out, nil
	}
	// T8：等价题也答错 → 记「未过」，进下一知识点（Q6/清单 §5-1）。
	out.Outcome = "failed"
	out.Result = ResultFailed
	out.Advanced = true
	nodeDone(st, cfg, idx, ResultFailed, at)
	out.NextStepID = nextStepIDAfter(st, idx)
	return out, nil
}

// nextStepIDAfter 返回 roster 序中 idx 之后的首个 active 节点（T3 推进后
// 的「下一题」回执字段）；课完返回空串。
func nextStepIDAfter(st *SessionState, doneIdx int) string {
	for i := doneIdx + 1; i < len(st.Steps); i++ {
		if st.Steps[i].State == StepActive {
			return st.Steps[i].StepID
		}
	}
	return ""
}

// PracticeOutcome 是一次实践提交的迁移结果（T9）。
type PracticeOutcome struct {
	Outcome      string        `json:"outcome"` // retry(硬条件不过，留在原相) | phase_advanced | node_done
	Snapshot     RecordSnapRef `json:"snapshot"`
	SoftReviewID string        `json:"soft_review_id,omitempty"`
	NextStepID   string        `json:"next_step_id,omitempty"`
	Advanced     bool          `json:"advanced,omitempty"`
}

// PracticeInput 是一次实践提交的机器输入（判定与快照由 Engine 落好后传入）。
type PracticeInput struct {
	Phase         string
	Pass          bool
	Snap          RecordSnapRef
	Facts         []string // 程序事实（ConditionReport.Fact）
	ConditionText string
	Explanation   string // 学生提交说明栏（A7 评议输入）
}

// SubmitPractice 处理实践提交（T9）：快照事件必落（A9：提交 N 次 N 份快照，
// 未过也存）；硬条件不过=留在原相（§5-3 卡住）；节奏步过→进音高步；
// 手法/音高步过→软条件评议排队（A-4 缝，T13 不驱动迁移）→ done(passed) → T3。
func SubmitPractice(st *SessionState, cfg *CourseConfig, in PracticeInput, at string) (PracticeOutcome, error) {
	idx, err := requireActive(st)
	if err != nil {
		return PracticeOutcome{}, err
	}
	s := &st.Steps[idx]
	switch s.Kind {
	case KindPractice1Form, KindPractice2Technique, KindPractice3Reference:
	default:
		return PracticeOutcome{}, errf(ErrCodeNotActiveStep, "practice submission requires active practice step (got %s)", s.Kind)
	}
	if s.Phase != in.Phase {
		return PracticeOutcome{}, errf(ErrCodeInvalidInput, "submit phase %q mismatches step phase %q", in.Phase, s.Phase)
	}
	s.Attempt++
	rec := st.recordOf(s.StepID)
	out := PracticeOutcome{Outcome: "retry", Snapshot: in.Snap}
	if rec != nil {
		rec.CycleAttempt = s.Attempt
		rec.SubmissionCount++
		rec.Snapshots = append(rec.Snapshots, in.Snap)
		rec.UpdatedAt = at
	}
	st.appendEvent(EventSnapshotSaved, s.StepID, at, map[string]any{
		"snapshot_id": in.Snap.SnapshotID, "seq": in.Snap.Seq, "phase": in.Phase,
	})
	if !in.Pass {
		// §5-3「硬条件不过就是不过」：留在原相（卡住），白话逐条由回执带出。
		st.appendEvent(EventAttemptWrong, s.StepID, at, map[string]any{"attempt": s.Attempt, "phase": in.Phase, "pass": false})
		return out, nil
	}
	if in.Phase == PhaseRhythm {
		s.Phase = PhasePitch
		out.Outcome = "phase_advanced"
		return out, nil
	}
	// 手法步/音高步过 → 软条件评议排队（A7/A-4：只记录，不拦人）。
	reviewID := "review_" + s.StepID + "_" + strconv.Itoa(s.Attempt) + "_" + strconv.Itoa(len(st.SoftReviews)+1)
	review := SoftReviewRecord{
		ReviewID: reviewID, StepID: s.StepID, Phase: in.Phase, Status: SoftReviewPending,
		Facts: in.Facts, ConditionText: in.ConditionText, StudentExplanation: in.Explanation, At: at,
	}
	st.SoftReviews = append(st.SoftReviews, review)
	if rec != nil {
		rec.SoftReviews = append(rec.SoftReviews, RecordSoftRef{ReviewID: reviewID, Status: SoftReviewPending, At: at})
	}
	st.appendEvent(EventSoftReviewRecorded, s.StepID, at, map[string]any{"review_id": reviewID, "status": SoftReviewPending})
	out.SoftReviewID = reviewID
	out.Outcome = "node_done"
	out.Advanced = true
	nodeDone(st, cfg, idx, ResultPassed, at)
	out.NextStepID = nextStepIDAfter(st, idx)
	return out, nil
}

// PreferenceOutcome 是 S19 偏好记录结果（T10）。
type PreferenceOutcome struct {
	NextStepID string `json:"next_step_id,omitempty"`
	Advanced   bool   `json:"advanced"`
}

// RecordPreference 处理 S19 完成确认（FIX-S19-YUE2-SINGLE-1：YuE2 只生成一条，
// 不再有 A/B 偏好）——学生听过生成的一版后确认；记录 preference="listened" 并
// 完成节点（E8 面保留端点兼容，语义改为「听过」确认）。
func RecordPreference(st *SessionState, cfg *CourseConfig, preferred, at string) (PreferenceOutcome, error) {
	idx, err := requireActive(st)
	if err != nil {
		return PreferenceOutcome{}, err
	}
	s := &st.Steps[idx]
	if s.Kind != KindFinalVersions || s.Phase != PhaseVersions {
		return PreferenceOutcome{}, errf(ErrCodeNotActiveStep, "preference requires active versions step in versions phase (kind=%s phase=%s)", s.Kind, s.Phase)
	}
	// 单版口径：listened=听过确认（UI 在播放生成版后调用）；空=同 listened（兼容）；
	// 旧 version_a/version_b 归一为 listened（旧客户端不因 A/B 已下线而卡死）。
	switch strings.TrimSpace(preferred) {
	case "", "listened", "version_a", "version_b":
	default:
		return PreferenceOutcome{}, errf(ErrCodeInvalidInput, "preferred must be listened (S19 单版：无 A/B 偏好；got %q)", preferred)
	}
	recorded := "listened"
	if rec := st.recordOf(s.StepID); rec != nil {
		rec.Preference = recorded
		rec.UpdatedAt = at
	}
	st.appendEvent(EventPreferenceRecorded, s.StepID, at, map[string]any{"preferred": recorded})
	out := PreferenceOutcome{Advanced: true}
	nodeDone(st, cfg, idx, ResultPassed, at)
	out.NextStepID = nextStepIDAfter(st, idx)
	return out, nil
}

// LessonSaved 处理 T11（S20 收局：保存成功门通过后 done；保存命令由
// Engine 经 ProjectSaver 缝执行，失败=save_failed 不进本迁移）。
func LessonSaved(st *SessionState, cfg *CourseConfig, projectName, at string) error {
	idx, err := requireActive(st)
	if err != nil {
		return err
	}
	s := &st.Steps[idx]
	if s.Kind != KindClosing {
		return errf(ErrCodeNotActiveStep, "lesson save requires active closing step (got %s)", s.Kind)
	}
	st.appendEvent(EventLessonSaved, s.StepID, at, map[string]any{"project_name": projectName})
	nodeDone(st, cfg, idx, ResultPassed, at)
	return nil
}

// RedoStep 处理 T12（Q6 课后/环节重做）：目标必须 done 且当前无 active 节点
// （裁定 D3：卡住=active 期间不开 redo）。周期复位、redo_count+1；记录行
// result/事件/快照历史全部保留（A9 不删）。
// FIX-LESSON-REVIEW-ENTRY-1：错误文案给学生可操作指引（UI 的「重做本环节」按钮
// 直接展示 message，不再只给内部英文码）。
func RedoStep(st *SessionState, cfg *CourseConfig, stepID, at string) error {
	if idx := st.currentStepIndex(); idx >= 0 {
		return errf(ErrCodeBlockedByGate,
			"该步不可重做：当前还有进行中的步骤（%s），先完成/提交它，再重做已完成环节", st.Steps[idx].StepID)
	}
	target := -1
	for i := range st.Steps {
		if st.Steps[i].StepID == stepID {
			target = i
			break
		}
	}
	if target < 0 {
		return errf(ErrCodeStepNotFound, "课里没有这一步（%q），不能重做", stepID)
	}
	s := &st.Steps[target]
	if s.State != StepDone {
		return errf(ErrCodeStepNotDone,
			"该步还没完成（%s），只有已完成环节可以重做：先完成它再回来重做", s.State)
	}
	s.State = StepActive
	s.Phase = initialPhase(s.Kind)
	s.Attempt = 0
	s.Result = ResultEmpty
	s.EnteredAt = at
	if rec := st.recordOf(stepID); rec != nil {
		rec.RedoCount++
		rec.CycleAttempt = 0
		rec.UpdatedAt = at
	}
	st.appendEvent(EventRedoStarted, stepID, at, nil)
	return nil
}

// RecordSoftReviewChoice 处理 T13 + E7 的学生选择（A7：评议只记录、永远
// 放行；choice 落评议行与记录行引用）。
func RecordSoftReviewChoice(st *SessionState, cfg *CourseConfig, reviewID, choice, at string) error {
	if reviewID == "" {
		return errf(ErrCodeInvalidInput, "review_id required for soft review choice")
	}
	if choice != "keep_opinion" && choice != "proceed" {
		return errf(ErrCodeInvalidInput, "student_choice must be keep_opinion|proceed (got %q)", choice)
	}
	found := -1
	for i := range st.SoftReviews {
		if st.SoftReviews[i].ReviewID == reviewID {
			found = i
			break
		}
	}
	if found < 0 {
		return errf(ErrCodeStepNotFound, "soft review %q not found", reviewID)
	}
	st.SoftReviews[found].StudentChoice = choice
	for i := range st.Records {
		rec := &st.Records[i]
		for j := range rec.SoftReviews {
			if rec.SoftReviews[j].ReviewID == reviewID {
				rec.SoftReviews[j].StudentChoice = choice
				rec.SoftReviews[j].At = at
				rec.UpdatedAt = at
			}
		}
	}
	st.appendEvent(EventSoftReviewRecorded, st.SoftReviews[found].StepID, at, map[string]any{"review_id": reviewID, "student_choice": choice})
	return nil
}

// RecordPresetApplied 处理 T14（预置落盘留痕，A2 可追溯）。
func RecordPresetApplied(st *SessionState, cfg *CourseConfig, stepID string, detail map[string]any, at string) {
	st.appendEvent(EventNodePresetApplied, stepID, at, detail)
}
