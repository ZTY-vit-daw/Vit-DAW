package lessonrun

// 派生摘要（契约 A11/E12）：对 session 记录的纯函数投影——每行与记录一致，
// 正文零 LLM 文字（软条件评议原文只给引用，可经 E13 state 读全文「点开」）。

// SummaryRow 是摘要的一行（= 一条 A10 记录行的投影）。
type SummaryRow struct {
	StepID          string   `json:"step_id"`
	Title           string   `json:"title,omitempty"`
	Kind            string   `json:"kind"`
	KnowledgePoint  string   `json:"knowledge_point,omitempty"`
	Result          string   `json:"result,omitempty"`
	SubmissionCount int      `json:"submission_count"`
	SnapshotCount   int      `json:"snapshot_count"`
	RedoCount       int      `json:"redo_count"`
	SoftReviewRefs  []string `json:"soft_review_refs,omitempty"`
	Preference      string   `json:"preference,omitempty"`
}

// Summary 是 E12 回执载荷。
type Summary struct {
	LessonID    string       `json:"lesson_id"`
	ProjectUUID string       `json:"project_uuid"`
	Completed   bool         `json:"completed"`
	Exists      bool         `json:"exists"`
	Rows        []SummaryRow `json:"rows"`
	LLMFree     bool         `json:"llm_free"`
}

// Summarize 从会话状态投影摘要（零 LLM、零 IO；对无会话工程返回 Exists=false
// 空视图——A13：没上过课的工程没有任何课的数据）。
func Summarize(st *SessionState) *Summary {
	if st == nil {
		return &Summary{Exists: false, Rows: []SummaryRow{}, LLMFree: true}
	}
	out := &Summary{
		LessonID:    st.LessonID,
		ProjectUUID: st.ProjectUUID,
		Completed:   st.AllStepsDone(),
		Exists:      true,
		Rows:        make([]SummaryRow, 0, len(st.Records)),
		LLMFree:     true,
	}
	for i := range st.Records {
		rec := &st.Records[i]
		row := SummaryRow{
			StepID:          rec.StepID,
			Title:           rec.Title,
			Kind:            rec.Kind,
			KnowledgePoint:  rec.KnowledgePoint,
			Result:          rec.Result,
			SubmissionCount: rec.SubmissionCount,
			SnapshotCount:   len(rec.Snapshots),
			RedoCount:       rec.RedoCount,
			Preference:      rec.Preference,
		}
		for j := range rec.SoftReviews {
			row.SoftReviewRefs = append(row.SoftReviewRefs, rec.SoftReviews[j].ReviewID)
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}
