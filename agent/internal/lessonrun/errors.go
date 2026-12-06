package lessonrun

// 错误码与结构化错误（契约 §3 统一回执封套）。前 11 个是契约 §3 错误码闭集；
// 后 5 个为实现必需的 additive 外延（回执须向主管声明，不属于契约改写）：
// invalid_input（HTTP 层参数/JSON）、bank_not_ready（D-4 未就绪的诚实披露）、
// reference_missing（参照音符表未注入）、snapshot_missing（A9 item 缺失如实
// 披露）、lesson_complete（课完后继续操作）。
import "fmt"

const (
	ErrCodeNoSession          = "no_session"
	ErrCodeProjectMismatch    = "project_mismatch"
	ErrCodeStepNotFound       = "step_not_found"
	ErrCodeBlockedByGate      = "blocked_by_gate"
	ErrCodeStepNotDone        = "step_not_done"
	ErrCodeReviewModeNoSubmit = "review_mode_no_submit"
	ErrCodeNotActiveStep      = "not_active_step"
	ErrCodeBankIntegrity      = "bank_integrity"
	ErrCodePresetFailed       = "preset_failed"
	ErrCodeSchemaUnsupported  = "schema_unsupported"
	ErrCodeSaveFailed         = "save_failed"

	// additive 外延（见文件头声明）。
	ErrCodeInvalidInput      = "invalid_input"
	ErrCodeBankNotReady      = "bank_not_ready"
	ErrCodeReferenceMissing  = "reference_missing"
	ErrCodeSnapshotMissing   = "snapshot_missing"
	ErrCodeLessonComplete    = "lesson_complete"
	ErrCodeSeamNotConfigured = "seam_not_configured"
	// ErrCodeCourseUnavailable（621 S6）：Options.Course 未注入（装配桥课程配置
	// 缺失）——旧缺省课程已退场，引擎 fail-closed，start 显式失败。
	ErrCodeCourseUnavailable = "course_unavailable"

	// FIX-PRACTICE-AUDITION-ADVANCE-1 additive：切步/推进前停止试听（answer/course/
	// material 共用 transport）失败——推进被拒（避免循环残留继续响），回执中文披露。
	ErrCodeAuditionStopFailed = "audition_stop_failed"

	// 527 LESSON-FINALVERSION-1 additive（契约 §5 失败诚实闭集；回执须向主管
	// 声明）：versions_source_empty（答题轨窗口零音符）、versions_render_failed
	// （管线相失败/SILENT/速度不可得）、versions_render_timeout（单版硬超时）、
	// versions_teardown_incomplete（瞬态轨删除/mute 还原失败——产物已落盘，
	// 披露不阻塞语义）。
	ErrCodeVersionsSourceEmpty        = "versions_source_empty"
	ErrCodeVersionsRenderFailed       = "versions_render_failed"
	ErrCodeVersionsRenderTimeout      = "versions_render_timeout"
	ErrCodeVersionsTeardownIncomplete = "versions_teardown_incomplete"

	// FIX-S19-YUE2-SINGLE-1 additive（S19 单版 YuE2 生成失败诚实闭集；回执须向
	// 主管声明）：generate 失败按 genapi 分类映射——引擎未启动/不可达、超时、
	// 取消、解析/生成失败。取消不伪造成功；失败落 status.last_error 游标。
	ErrCodeVersionsCancelled  = "versions_cancelled"
	ErrCodeYueEngineUnavailable = "yue_engine_unavailable"
	ErrCodeYueTimeout           = "yue_timeout"
	ErrCodeYueGenerationFailed  = "yue_generation_failed"
	ErrCodeYueParseError        = "yue_parse_error"
)

// Error 是带契约错误码的结构化错误。
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("lessonrun: %s: %s", e.Code, e.Message) }

func errf(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// ErrProjectMismatch 是 restore 绑定校验失败（契约 §5 A13：不猜、不回落）。
var ErrProjectMismatch = &Error{Code: ErrCodeProjectMismatch, Message: "session project binding mismatch"}
