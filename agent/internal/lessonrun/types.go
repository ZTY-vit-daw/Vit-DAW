// Package lessonrun：模拟课（教材第二单元「旋律写作」）课程流程引擎——511
// LESSONRUN-1 第二步，按冻结契约
// coord/runs/LESSONRUN-1/CONTRACT.md（v0，2026-11-25 主管冻结，D1–D6 全裁）
// 实现。本文件是契约 §1/§2 的纯数据层：会话状态、每题一行记录、事件追加表。
//
// 形态仿 internal/edu/jam_state.go：JSON 往返即持久化、状态枚举闭集、
// 追加型事件审计表、restore fail-closed + RestoreReport、状态机不读时钟
// （时间戳由调用方注入 RFC3339 字符串）。
//
// 与 jam 的有意偏离（契约 §1.4 已冻结）：恢复绑定只校验 project_uuid，
// conversation_id 仅记录——A12 要求「换会话后进度不丢」。
//
// 零栈红线：本包零进程、零 LLM、零内核调用；内核面经 Engine 注入的
// PresetRunner / TrackNotesReader / ProjectSaver 接口缝（契约 §4.3）。
package lessonrun

// 状态与快照的持久化 schema 版本（restore fail-closed 依据，契约 §0）。
const (
	StateSchemaVersion    = "vit.lessonrun_state.v0"
	SnapshotSchemaVersion = "vit.lesson_snapshots.v0"
)

// LessonIDUnit2 是本引擎认知的课程 id（契约 §1.1：一门课 × 一个工程一份会话）。
const LessonIDUnit2 = "music-creation-unit2"

// 节点状态枚举（闭集，契约 §1.2）。全课至多一个 active（不变式，store 载入时校验）。
const (
	StepPending = "pending"
	StepActive  = "active"
	StepDone    = "done"
)

// 每题结果三态 + 实践/收局通过态（契约 §1.2：三态对齐 A10/清单口径）。
const (
	ResultEmpty           = ""
	ResultCorrect         = "correct"           // 答对（Q3）
	ResultPassedAfterHint = "passed_after_hint" // 提示后通过（Q5 等价题答对）
	ResultFailed          = "failed"            // 未过（Q6：等价题也答错）
	ResultPassed          = "passed"            // practice/final/closing 的离开态（硬条件门）
)

// phase 枚举（闭集，契约 §1.2 phase 表）。
const (
	PhaseNone       = ""
	PhaseTeach      = "teach"      // knowledge 讲解相
	PhaseMain       = "main"       // knowledge 主用题相
	PhaseEquivalent = "equivalent" // knowledge 等价题相（Q5 第二次答错后）
	PhaseBrief      = "brief"      // practice/final 讲解相
	PhaseRhythm     = "rhythm"     // practice 节奏步（A8 两步作答第一步）
	PhasePitch      = "pitch"      // practice 音高步（A8 两步作答第二步）
	PhaseTechnique  = "technique"  // practice2 手法判定相
	PhaseVersions   = "versions"   // S19 偏好相
)

// step kind 闭集（契约 §1.1）。
const (
	KindOpening            = "opening"
	KindListenOnly         = "listen_only"
	KindKnowledge          = "knowledge"
	KindPractice1Form      = "practice1_form"
	KindPractice2Technique = "practice2_technique"
	KindPractice3Reference = "practice3_reference"
	KindFinalVersions      = "final_versions"
	KindClosing            = "closing"
)

// 事件种类闭集（契约 §1.3；追加型审计，只增不改；restore 对未知种类保留
// 原文并计数、不驱动迁移——同 jam 纪律）。
const (
	EventLessonStarted       = "lesson_started"
	EventNodeEntered         = "node_entered"
	EventContinuePassed      = "continue_passed"
	EventQuestionPresented   = "question_presented"
	EventAttemptWrong        = "attempt_wrong"
	EventHintShown           = "hint_shown"
	EventHighlightShown      = "highlight_shown"
	EventEquivalentPresented = "equivalent_presented"
	EventNodeDone            = "node_done"
	EventRedoStarted         = "redo_started"
	EventSnapshotSaved       = "snapshot_saved"
	EventSoftReviewRecorded  = "soft_review_recorded"
	EventPreferenceRecorded  = "preference_recorded"
	EventLessonSaved         = "lesson_saved"
	EventNodePresetApplied   = "node_preset_applied"
)

// eventKinds 是 restore 校验用闭集。
var eventKinds = map[string]bool{
	EventLessonStarted: true, EventNodeEntered: true, EventContinuePassed: true,
	EventQuestionPresented: true, EventAttemptWrong: true, EventHintShown: true,
	EventHighlightShown: true, EventEquivalentPresented: true, EventNodeDone: true,
	EventRedoStarted: true, EventSnapshotSaved: true, EventSoftReviewRecorded: true,
	EventPreferenceRecorded: true, EventLessonSaved: true, EventNodePresetApplied: true,
}

// stepStates 是节点状态合法值闭集（restore 校验用）。
var stepStates = map[string]bool{StepPending: true, StepActive: true, StepDone: true}

// StepState 是一个课步骤的运行状态（节点数组元素，仿 JamNodeState）。
// Attempt=当前周期内提交次数（进入/重做时清零；Q4 断言「提交次数记 2」的
// 节点侧载体）；跨周期累计在 QuestionRecord.SubmissionCount。
type StepState struct {
	StepID    string `json:"step_id"`
	Kind      string `json:"kind"`
	State     string `json:"state"`
	Phase     string `json:"phase,omitempty"`
	Attempt   int    `json:"attempt"`
	Result    string `json:"result,omitempty"`
	EnteredAt string `json:"entered_at,omitempty"`
}

// LessonEvent 是事件追加表元素（Seq 递增、只增不改）。
type LessonEvent struct {
	Seq    int            `json:"seq"`
	Kind   string         `json:"kind"`
	StepID string         `json:"step_id,omitempty"`
	At     string         `json:"at,omitempty"`
	Detail map[string]any `json:"detail,omitempty"`
}

// RecordSnapRef / RecordSoftRef 是记录行对快照与软条件评议的回指
// （A10「记录能逐项回指原始提交」的载体）。
type RecordSnapRef struct {
	SnapshotID string `json:"snapshot_id"`
	Seq        int    `json:"seq"`
	Phase      string `json:"phase,omitempty"`
	At         string `json:"at,omitempty"`
}

type RecordSoftRef struct {
	ReviewID      string `json:"review_id"`
	Status        string `json:"status"` // pending | reviewed
	StudentChoice string `json:"student_choice,omitempty"`
	At            string `json:"at,omitempty"`
}

// QuestionRecord 是 A10 每题一行（契约 §2.1）。节点进入时建行、迁移时原位
// 更新；行数=含题/含作品步骤数。
type QuestionRecord struct {
	StepID               string          `json:"step_id"`
	Kind                 string          `json:"kind"`
	KnowledgePoint       string          `json:"knowledge_point,omitempty"`
	Title                string          `json:"title,omitempty"`
	MainQuestionID       string          `json:"main_question_id,omitempty"`
	EquivalentQuestionID string          `json:"equivalent_question_id,omitempty"`
	LastQuestionID       string          `json:"last_question_id,omitempty"`
	Result               string          `json:"result,omitempty"`
	CycleAttempt         int             `json:"cycle_attempt"`
	SubmissionCount      int             `json:"submission_count"`
	RedoCount            int             `json:"redo_count"`
	Snapshots            []RecordSnapRef `json:"snapshots,omitempty"`
	SoftReviews          []RecordSoftRef `json:"soft_reviews,omitempty"`
	Preference           string          `json:"preference,omitempty"`
	UpdatedAt            string          `json:"updated_at,omitempty"`
}

// 软条件评议状态闭集（A7/A-4：A-3 只落 pending，A-4 回填 reviewed）。
const (
	SoftReviewPending  = "pending"
	SoftReviewReviewed = "reviewed"
)

// SoftReviewRecord 是一条软条件评议记录（A7：评议只记录、不拦人；
// LLM 缝属 A-4，本包只落数据面）。
type SoftReviewRecord struct {
	ReviewID           string   `json:"review_id"`
	StepID             string   `json:"step_id"`
	Phase              string   `json:"phase,omitempty"`
	Status             string   `json:"status"`
	Facts              []string `json:"facts,omitempty"`               // 程序事实（ConditionReport.Fact+统计）
	ConditionText      string   `json:"condition_text,omitempty"`      // 软条件内容（定稿四段提示词等，内容属 D-4）
	StudentExplanation string   `json:"student_explanation,omitempty"` // 学生提交说明栏原文
	Verdict            string   `json:"verdict,omitempty"`             // A-4 回填=评语（评议原文另存可点开，本字段不含原文）
	Pass               *bool    `json:"pass,omitempty"`                // A-4 回填（true/false；nil=无法判定 fail-honest；旧记录缺省 nil=未评议）
	Reasons            []string `json:"reasons,omitempty"`             // A-4 回填（含无法判定的原因）
	StudentChoice      string   `json:"student_choice,omitempty"`      // keep_opinion | proceed（A7）
	At                 string   `json:"at,omitempty"`
}

// SessionState 是课会话运行状态快照（契约 §1.4）：schema_version + 绑定 +
// 节点数组 + 每题一行记录 + 软条件评议 + 事件追加表。纯数据，JSON 往返即持久化。
type SessionState struct {
	SchemaVersion  string             `json:"schema_version"`
	LessonID       string             `json:"lesson_id"`
	ProjectUUID    string             `json:"project_uuid"`
	ConversationID string             `json:"conversation_id"`
	Steps          []StepState        `json:"steps"`
	Records        []QuestionRecord   `json:"records"`
	SoftReviews    []SoftReviewRecord `json:"soft_reviews,omitempty"`
	Events         []LessonEvent      `json:"events"`
}

// RestoreReport 记录 restore 的丢弃/保留计数（契约 §1.4，形态仿 jam
// RestoreReport：未知 step/state drop fail-closed 并计数，未知事件种类保留
// 原文计数、不驱动迁移）。
type RestoreReport struct {
	DroppedUnknownSteps  int `json:"dropped_unknown_steps"`
	DroppedUnknownStates int `json:"dropped_unknown_states"`
	KeptUnknownEvents    int `json:"kept_unknown_events"`
}

// currentStepIndex 返回首个 active 节点下标；无 active 返回 -1。
func (st *SessionState) currentStepIndex() int {
	for i := range st.Steps {
		if st.Steps[i].State == StepActive {
			return i
		}
	}
	return -1
}

// AllStepsDone 报告全部节点 done（课完）。
func (st *SessionState) AllStepsDone() bool {
	for i := range st.Steps {
		if st.Steps[i].State != StepDone {
			return false
		}
	}
	return len(st.Steps) > 0
}

// appendEvent 追加一条事件（Seq=既有最大 Seq+1；restore 后仍递增）。
func (st *SessionState) appendEvent(kind, stepID, at string, detail map[string]any) {
	maxSeq := 0
	for i := range st.Events {
		if st.Events[i].Seq > maxSeq {
			maxSeq = st.Events[i].Seq
		}
	}
	st.Events = append(st.Events, LessonEvent{Seq: maxSeq + 1, Kind: kind, StepID: stepID, At: at, Detail: detail})
}

// recordOf 返回步骤的记录行（无则 nil——无题步骤不建行）。
func (st *SessionState) recordOf(stepID string) *QuestionRecord {
	for i := range st.Records {
		if st.Records[i].StepID == stepID {
			return &st.Records[i]
		}
	}
	return nil
}
