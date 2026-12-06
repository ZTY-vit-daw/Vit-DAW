package chat

// 课程教学环接线（P2）：把当前乐局会话与讲稿投影成 lesson_context，供 chat 模型
// 按 shared.discipline.lesson_loop 段使用；并把 lesson.* 工具在 /agent/invoke 层
// 截获到引擎（不经过内核命令面）。
//
// 边界：只读工程/会话与文档；工具只调 lessonrun 引擎方法；不写工程、不改判分。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
)

const (
	lessonTeachingPointsMax = 8
	lessonTeachingTextMax   = 1200
	// latest_result 有界（LESSON-LLM-WIRE-1）：最多 3 条理由、每条最多 200 字。
	lessonLatestResultReasonsMax    = 3
	lessonLatestResultReasonTextMax = 200
)

// injectLessonTeachingContext 在非 edu_jam 轮写入课程上下文（additive 字段）。
// 已有 lesson_context（edu_jam 路径）不覆盖；未绑定/无会话不写。
func (s *Server) injectLessonTeachingContext(ctx context.Context, requestContext map[string]any) {
	if s == nil || s.lessonRun == nil || requestContext == nil {
		return
	}
	if _, exists := requestContext[contextruntime.LessonContextKey]; exists {
		return
	}
	projectPath, projectUUID := s.harness.CurrentProjectIdentity(ctx)
	if projectPath == "" || projectUUID == "" {
		return
	}
	lesson := s.buildLessonTeachingContext(projectPath, projectUUID)
	if len(lesson) == 0 {
		return
	}
	// LESSON-TOOLS-READONLY-GATE-1 (541) 修复 A：session_tools 与 Allowed tools
	// 用同一份相位最小集（lessonSessionToolsForPayload 派生，agentLoopToolContext
	// 的追加同源）。agentloop 只读闸按该名单放行（修复 B）；contextruntime 投影
	// 只保留契约字段，模型可见 lesson_context schema 不变。
	if tools := lessonSessionToolsForPayload(lesson); len(tools) > 0 {
		lesson["session_tools"] = tools
	}
	requestContext[contextruntime.LessonContextKey] = lesson
}

// buildLessonTeachingContext 组装有界 lesson_context：
// card{id,title} / node{id,title,kind} / assets[{id,kind}] / teach{points,text,
// listening_focus,common_mistakes,check_question}。取不到的部分整键缺席。
func (s *Server) buildLessonTeachingContext(projectPath, projectUUID string) map[string]any {
	root, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return nil
	}
	binding, ok, err := lessondoc.LoadBinding(root)
	if err != nil || !ok {
		return nil
	}
	state, err := s.lessonRun.State(projectPath, projectUUID)
	if err != nil || state == nil || !state.Exists || state.State == nil {
		return nil
	}
	stepID := currentLessonStepID(state.State)
	if stepID == "" {
		return nil
	}
	lesson := map[string]any{"schema_version": contextruntime.LessonContextSchemaVersion}
	card := map[string]any{"id": binding.LessonID}
	lesson["card"] = card

	doc, _, docErr := lessondoc.ReadDocument(binding.DocumentPath)
	if docErr == nil && doc != nil {
		if title := strings.TrimSpace(doc.Title); title != "" {
			card["title"] = title
		}
	}

	node := map[string]any{"id": stepID}
	for _, step := range state.State.Steps {
		if step.StepID != stepID {
			continue
		}
		if step.Kind != "" {
			node["kind"] = step.Kind
		}
		// LESSON-CHAT-WIRE-2 (540)：步相位随 node 下发（agentloop 工具面相位
		// 最小集的判定源）。contextruntime 投影只保留契约字段，模型可见的
		// lesson_context schema 不变。
		if step.Phase != "" {
			node["phase"] = step.Phase
		}
	}
	lesson["node"] = node

	// LESSON-LLM-WIRE-1：最近一次作答回执（additive；无作答=整键缺席）。
	// 学生答完后模型必须能引用已发生的回执，而不是凭对话记忆编造。
	if latest := lessonLatestResultForStep(state.State, stepID); len(latest) > 0 {
		lesson["latest_result"] = latest
	}

	if docErr == nil && doc != nil {
		if body, found := doc.TeachBodies()[stepID]; found {
			teach := map[string]any{}
			if points := body.Points; len(points) > 0 {
				if len(points) > lessonTeachingPointsMax {
					points = points[:lessonTeachingPointsMax]
				}
				teach["points"] = points
			}
			if text := strings.TrimSpace(body.Text); text != "" {
				teach["text"] = truncateLessonRunes(text, lessonTeachingTextMax)
			}
			if body.ListeningFocus != "" {
				teach["listening_focus"] = body.ListeningFocus
			}
			if len(body.CommonMistakes) > 0 {
				teach["common_mistakes"] = body.CommonMistakes
			}
			if body.CheckQuestion != "" {
				teach["check_question"] = body.CheckQuestion
			}
			assets := make([]map[string]any, 0, 2)
			if body.Score != nil && body.Score.Ref != "" {
				assets = append(assets, map[string]any{"id": body.Score.Ref, "kind": "score"})
			}
			for _, audition := range body.Audition {
				if audition.Ref == "" {
					continue
				}
				assets = append(assets, map[string]any{"id": audition.Ref, "kind": "audition"})
			}
			if len(assets) > 0 {
				lesson["assets"] = assets
			}
			if len(teach) > 0 {
				lesson["teach"] = teach
			}
		}
	}
	return lesson
}

// currentLessonStepID 取 active 步；无 active 时取第一个未 done 的步（恢复场景）。
func currentLessonStepID(state *lessonrun.SessionState) string {
	for _, step := range state.Steps {
		if step.State == "active" {
			return step.StepID
		}
	}
	for _, step := range state.Steps {
		if step.State != "done" {
			return step.StepID
		}
	}
	return ""
}

// lessonLatestResultForStep 组装当前步「最近一次作答回执」（additive 字段
// latest_result）：只读会话里已经存在的记录，不注入正确答案、不注入题库原文、
// 不展开 raw package。
//
//   - attempt：当前周期提交次数（QuestionRecord.CycleAttempt；redo 后为 0 时
//     回退跨周期累计 SubmissionCount）；
//   - verdict/pass/reasons/student_choice/at：取该步最近一条软条件评议
//     （A-4 回填面：Verdict=评语、Pass 三态、Reasons、学生选择）；无评议时
//     verdict/pass 取 QuestionRecord 的结果三态（correct|passed_after_hint|
//     passed => pass=true，failed => pass=false），其余键缺席；
//   - last_attempt_wrong/wrong_at/wrong_attempt：倒序扫事件面，最近一条作答类
//     事件是 attempt_wrong 时补「这次判错」（objective 一错但节点未完成时
//     QuestionRecord.Result 仍为空）；其后有 node_done / question_presented
//     则不带三键。只读事件、不扩持久化；
//   - reasons 有界：最多 3 条、每条截断 200 字。
//
// 无作答（仅节点进入建的空记录且无评议）=nil，整个键缺席。
func lessonLatestResultForStep(state *lessonrun.SessionState, stepID string) map[string]any {
	if state == nil || stepID == "" {
		return nil
	}
	record := latestLessonQuestionRecord(state.Records, stepID)
	review := latestLessonSoftReview(state.SoftReviews, stepID)
	if record == nil && review == nil {
		return nil
	}
	if record != nil && record.SubmissionCount == 0 && len(record.SoftReviews) == 0 && record.Result == "" && review == nil {
		return nil
	}
	latest := map[string]any{}
	attempt := 0
	at := ""
	if record != nil {
		attempt = record.CycleAttempt
		if attempt <= 0 {
			attempt = record.SubmissionCount
		}
		at = strings.TrimSpace(record.UpdatedAt)
	}
	if review != nil {
		if verdict := strings.TrimSpace(review.Verdict); verdict != "" {
			latest["verdict"] = verdict
		} else if record != nil && record.Result != "" {
			latest["verdict"] = record.Result
		}
		if review.Pass != nil {
			latest["pass"] = *review.Pass
		} else if record != nil {
			if pass, ok := lessonResultPass(record.Result); ok {
				latest["pass"] = pass
			}
		}
		if reasons := lessonBoundedReasons(review.Reasons); len(reasons) > 0 {
			latest["reasons"] = reasons
		}
		if choice := strings.TrimSpace(review.StudentChoice); choice != "" {
			latest["student_choice"] = choice
		}
		if reviewAt := strings.TrimSpace(review.At); reviewAt != "" {
			at = reviewAt
		}
	} else if record != nil {
		if record.Result != "" {
			latest["verdict"] = record.Result
		}
		if pass, ok := lessonResultPass(record.Result); ok {
			latest["pass"] = pass
		}
	}
	if attempt > 0 {
		latest["attempt"] = attempt
	}
	if at != "" {
		latest["at"] = at
	}
	for key, value := range lessonLastAttemptWrong(state.Events, stepID) {
		latest[key] = value
	}
	// LESSON-CONTEXT-PROJECTION-1 (542)：outcome 与 hint 两面（只读事件面，
	// 不注入正确答案、不注入题库原文）——纪律段「按回执里的提示项引导」需要
	// 模型看到「刚答错、提示已给」的事实。outcome=attempt_wrong（最近一次作答
	// 错、节点未完）或记录行结果三态（done）；hint=当前周期内提示已给。
	if _, wrong := latest["last_attempt_wrong"]; wrong {
		latest["outcome"] = "attempt_wrong"
	} else if record != nil && strings.TrimSpace(record.Result) != "" {
		latest["outcome"] = strings.TrimSpace(record.Result)
	}
	if lessonHintShownForStep(state.Events, stepID) {
		latest["hint"] = true
	}
	if len(latest) == 0 {
		return nil
	}
	return latest
}

// lessonHintShownForStep 倒序扫当前步事件：hint_shown → true；node_done /
// question_presented（作答完结或新题呈现=重置边界）→ false；无匹配 → false。
// 只读事件面，不扩持久化。
func lessonHintShownForStep(events []lessonrun.LessonEvent, stepID string) bool {
	if stepID == "" {
		return false
	}
	for i := len(events) - 1; i >= 0; i-- {
		event := events[i]
		if event.StepID != stepID {
			continue
		}
		switch event.Kind {
		case lessonrun.EventHintShown:
			return true
		case lessonrun.EventNodeDone, lessonrun.EventQuestionPresented:
			return false
		}
	}
	return false
}

// latestLessonQuestionRecord 返回当前步最近一条 A10 记录行（记录行按节点进入
// 建立、迁移原位更新；倒序取最后一条对同一步骤生效）。
func latestLessonQuestionRecord(records []lessonrun.QuestionRecord, stepID string) *lessonrun.QuestionRecord {
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].StepID == stepID {
			return &records[i]
		}
	}
	return nil
}

// latestLessonSoftReview 返回当前步最近一条软条件评议行（A-7/A-4）。
func latestLessonSoftReview(reviews []lessonrun.SoftReviewRecord, stepID string) *lessonrun.SoftReviewRecord {
	for i := len(reviews) - 1; i >= 0; i-- {
		if reviews[i].StepID == stepID {
			return &reviews[i]
		}
	}
	return nil
}

// lessonLastAttemptWrong 倒序扫当前步事件，判定最近一条「作答面」事件是否是
// attempt_wrong：attempt_wrong → 返回 additive 三键（last_attempt_wrong /
// wrong_at / wrong_attempt）；node_done（作答已完结）或 question_presented
// （新题已呈现=重置边界）→ 不带三键；无匹配 → nil。只读事件面，不扩持久化。
// wrong_attempt 取事件 detail.attempt（缺省省略）。objective 一错但节点未完成
// 时 QuestionRecord.Result 仍为空，本函数补上「这次判错」这一关键事实。
func lessonLastAttemptWrong(events []lessonrun.LessonEvent, stepID string) map[string]any {
	if stepID == "" {
		return nil
	}
	for i := len(events) - 1; i >= 0; i-- {
		event := events[i]
		if event.StepID != stepID {
			continue
		}
		switch event.Kind {
		case lessonrun.EventAttemptWrong:
			out := map[string]any{"last_attempt_wrong": true}
			if at := strings.TrimSpace(event.At); at != "" {
				out["wrong_at"] = at
			}
			if _, ok := event.Detail["attempt"]; ok {
				if attempt := chatIntValue(event.Detail["attempt"]); attempt > 0 {
					out["wrong_attempt"] = attempt
				}
			}
			return out
		case lessonrun.EventNodeDone, lessonrun.EventQuestionPresented:
			return nil
		}
	}
	return nil
}

// lessonBoundedReasons 把评议理由裁到注入上限（≤3 条、每条 ≤200 字）。
func lessonBoundedReasons(reasons []string) []string {
	if len(reasons) == 0 {
		return nil
	}
	capHint := len(reasons)
	if capHint > lessonLatestResultReasonsMax {
		capHint = lessonLatestResultReasonsMax
	}
	out := make([]string, 0, capHint)
	for _, reason := range reasons {
		text := truncateLessonRunes(strings.TrimSpace(reason), lessonLatestResultReasonTextMax)
		if text == "" {
			continue
		}
		out = append(out, text)
		if len(out) >= lessonLatestResultReasonsMax {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// lessonResultPass 把记录行结果三态映射成通过布尔（未知值=不可判定，不猜）。
func lessonResultPass(result string) (bool, bool) {
	switch strings.TrimSpace(result) {
	case lessonrun.ResultCorrect, lessonrun.ResultPassedAfterHint, lessonrun.ResultPassed:
		return true, true
	case lessonrun.ResultFailed:
		return false, true
	}
	return false, false
}

func truncateLessonRunes(text string, limit int) string {
	if limit <= 0 {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

// lessonTeachingToolNames 是教学环工具闭集（catalog 中 lesson.* 同源）。
var lessonTeachingToolNames = map[string]bool{
	"lesson.status":     true,
	"lesson.enter_quiz": true,
	"lesson.continue":   true,
	"lesson.summary":    true,
	"lesson.close":      true,
}

// agentLoopLessonSessionTools 从请求上下文的 lesson_context 载荷派生
// 相位最小 lesson 工具集（LESSON-CHAT-WIRE-2 修复 A）。lesson_context 由
// injectLessonTeachingContext 在乐局会话活跃（lessonrun 引擎可读到会话且
// 绑定在位）时写入——所以本函数的触发谓词就是「活跃乐局会话」：
//   - 收局步（kind=closing）→ lesson.status + lesson.close（收局步唯一引擎
//     合法出口是 E9 close 保存门，machine.go 对 continue 拒收——close 只在
//     这里放行，其余相位一律不给）；
//   - 讲解相（teach/brief，引擎 Continue 的合法前提相）→ lesson.status +
//     lesson.enter_quiz；
//   - 答题相按引擎合法性细分（540 验收收紧）：main → lesson.status +
//     lesson.summary + lesson.continue（continue 只带 review_id/student_choice
//     走 A7 选择路径）；equivalent/rhythm/pitch/technique/versions →
//     lesson.status + lesson.summary（ContinuePassed 只接受 teach/brief
//     出发，这些相位暴露 continue=必错工具）；
//   - 其余/未知相位 → 只读 lesson.status。
//
// 无载荷/取不到状态 ⇒ nil（fail-closed：不放行任何推进类工具；调用点在
// agentLoopToolContext 包求交之后追加，零载荷=零加法=工具面逐字节不变）。
func agentLoopLessonSessionTools(requestContext map[string]any) []string {
	if len(requestContext) == 0 {
		return nil
	}
	raw, ok := requestContext[contextruntime.LessonContextKey].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	return lessonSessionToolsForPayload(raw)
}

// lessonSessionContextActive 报告请求上下文是否携带活跃乐局会话载荷
// （injectLessonTeachingContext 只在 lessonrun 引擎可读到会话且绑定在位时
// 写入；540–547 共用同一谓词形态）。无载荷/非 map/空 = false。
func lessonSessionContextActive(requestContext map[string]any) bool {
	if len(requestContext) == 0 {
		return false
	}
	raw, ok := requestContext[contextruntime.LessonContextKey].(map[string]any)
	return ok && len(raw) > 0
}

// lessonSessionToolsForPayload 是相位最小集的单一派生源（LESSON-TOOLS-READONLY-GATE-1
// 541 修复 A）：injectLessonTeachingContext 把结果写入 lesson_context.session_tools
// （agentloop 只读闸的放行名单，修复 B），agentLoopToolContext 用同一派生追加
// Allowed tools——两处共用同一结果，不各自推导。
func lessonSessionToolsForPayload(raw map[string]any) []string {
	if len(raw) == 0 {
		return nil
	}
	tools := []string{"lesson.status"}
	node, _ := raw["node"].(map[string]any)
	kind, _ := node["kind"].(string)
	if kind == lessonrun.KindClosing {
		return append(tools, "lesson.close")
	}
	phase, _ := node["phase"].(string)
	switch phase {
	case lessonrun.PhaseTeach, lessonrun.PhaseBrief:
		tools = append(tools, "lesson.enter_quiz")
	case lessonrun.PhaseMain:
		// main 相位保留 lesson.continue：只带 review_id/student_choice 的 A7
		// 软评议选择路径引擎合法（Continue 该路径无相位守卫）。
		tools = append(tools, "lesson.summary", "lesson.continue")
	case lessonrun.PhaseEquivalent, lessonrun.PhaseRhythm, lessonrun.PhasePitch,
		lessonrun.PhaseTechnique, lessonrun.PhaseVersions:
		// 540 验收收紧：ContinuePassed 只接受 teach/brief 出发
		// （machine.go:107 相位守卫表），这些相位上 continue 无参必错、软评议
		// 选择也不在此相发生——只给只读对，不暴露 lesson.continue。
		tools = append(tools, "lesson.summary")
	}
	return tools
}

// lessonSoftReviewChoiceArgs 读取 lesson.continue 工具调用的 A7 软评议选择
// 字段（LESSON-CHAT-WIRE-2：使答题相的 lesson.continue 引擎合法——引擎的
// choice 路径无相位守卫）。缺参/空参返回空串，保持既有相位推进行为。
func lessonSoftReviewChoiceArgs(args map[string]any) (string, string) {
	reviewID, _ := args["review_id"].(string)
	choice, _ := args["student_choice"].(string)
	return strings.TrimSpace(reviewID), strings.TrimSpace(choice)
}

func normalizeLessonToolName(name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if strings.HasPrefix(normalized, "lesson_") {
		return "lesson." + strings.TrimPrefix(normalized, "lesson_")
	}
	return normalized
}

// invokeLessonTeaching 在 harness 之前截获 lesson.* 工具：全部走引擎（零内核命令）。
func (s *Server) invokeLessonTeaching(ctx context.Context, req harness.InvokeRequest) (map[string]any, bool) {
	name := normalizeLessonToolName(req.Tool)
	if !lessonTeachingToolNames[name] {
		return nil, false
	}
	if s == nil || s.lessonRun == nil {
		return map[string]any{"status": "error", "tool": name, "error": "lesson engine not configured"}, true
	}
	projectPath, projectUUID := s.harness.CurrentProjectIdentity(ctx)
	if projectPath == "" || projectUUID == "" {
		return map[string]any{"status": "error", "tool": name, "error": "no current project for lesson tool"}, true
	}
	var result any
	var err error
	switch name {
	case "lesson.status":
		var state *lessonrun.StateReceipt
		if state, err = s.lessonRun.State(projectPath, projectUUID); err == nil {
			if summary, summaryErr := s.lessonRun.Summary(projectPath, projectUUID); summaryErr == nil {
				result = map[string]any{"state": state, "summary": summary}
			} else {
				result = map[string]any{"state": state}
			}
		}
	case "lesson.enter_quiz", "lesson.continue":
		// 教学环：teach/brief → main（出题/进入作答）。引擎按当前步相位推进。
		// LESSON-CHAT-WIRE-2 (540)：lesson.continue 携带 review_id/student_choice
		// 时走 A7 软评议选择路径（引擎该路径无相位守卫）——答题相位的
		// lesson.continue 由此成为引擎合法动作；空参保持既有相位推进行为。
		reviewID, studentChoice := lessonSoftReviewChoiceArgs(req.Args)
		result, err = s.lessonRun.Continue(projectPath, projectUUID, reviewID, studentChoice)
	case "lesson.summary":
		result, err = s.lessonRun.Summary(projectPath, projectUUID)
	case "lesson.close":
		projectName := ""
		if raw, ok := req.Args["project_name"].(string); ok {
			projectName = strings.TrimSpace(raw)
		}
		result, err = s.lessonRun.Close(projectPath, projectUUID, projectName)
	}
	if err != nil {
		return map[string]any{"status": "error", "tool": name, "error": fmt.Sprint(err)}, true
	}
	resp := map[string]any{"status": "ok", "tool": name, "result": result}
	// LESSON-TOOL-RESULT-REDACT-1 (543) 修复 A：模型工具结果出口递归脱敏。
	// 只改模型出口：HTTP /agent/invoke 面的 InvokeRequest.Source 恒为 "http"
	// （handleInvoke 置位），回执原样（卡面 B——HTTP 面带答案一事已登记回执，
	// 不在本卡改）；其余来源（message_loop / message_loop_repair / agentloop
	// 等）都是模型工具结果面（含轨迹 recent_tool_result）。未发现答案面时
	// 原样返回（类型化回执指针保持不变，既有 WIRE-1 断言零变化）。
	if req.Source != "http" {
		if redacted, stripped := redactLessonToolResultForModel(resp); stripped {
			return redacted, true
		}
	}
	return resp, true
}

// lessonToolResultAnswerKeys 是交给模型的 lesson 工具结果里必须删除的答案
// 等价字段（543 修复 A；以 lessonbank.QuestionPayload / lessonrun 回执的
// 实际字段名为准 + 防御性同义名）：
//   - answer：复算答案（选择题，lessonbank payload.go）；
//   - click_ordinals：复算点选集合（点选题答案，lessonbank.Grade 与之全等
//     比对——学生选对与否由引擎判，模型不得见集合）；
//   - highlight_ordinals：Q5 老师高亮集合（答错两次后指向答案位置的面，
//     SubmitAnswer 即以 ClickOrdinals 作为高亮回传——答案位置等价）；
//   - correct / correct_answer / expected / expected_answer / answers /
//     answer_key / solution：防御性同义名（当前引擎载荷不含；题库字段演进
//     时不因缺名单而泄漏）。
//
// 保留面：question_id/type/prompt/options/materials/hint（引擎给学生的提示
// 语，非答案）与学生已发生的作答回执（records[].result、summary rows 等）。
var lessonToolResultAnswerKeys = map[string]bool{
	"answer":             true,
	"click_ordinals":     true,
	"highlight_ordinals": true,
	"correct":            true,
	"correct_answer":     true,
	"expected":           true,
	"expected_answer":    true,
	"answers":            true,
	"answer_key":         true,
	"solution":           true,
}

// redactLessonToolResultForModel 对模型工具结果做递归答案面脱敏（JSON 往返
// 深拷贝，不改引擎回执原对象）。返回 (脱敏后的响应, 是否真的删了东西)；
// stripped=false 时调用方必须原样返回（保持类型化回执与既有断言不变）。
func redactLessonToolResultForModel(resp map[string]any) (map[string]any, bool) {
	raw, err := json.Marshal(resp)
	if err != nil {
		return nil, false
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, false
	}
	stripped := false
	redacted := redactLessonAnswerFaces(generic, &stripped)
	if !stripped {
		return nil, false
	}
	if out, ok := redacted.(map[string]any); ok {
		return out, true
	}
	return nil, false
}

func redactLessonAnswerFaces(value any, stripped *bool) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if lessonToolResultAnswerKeys[strings.ToLower(strings.TrimSpace(key))] {
				*stripped = true
				continue
			}
			out[key] = redactLessonAnswerFaces(item, stripped)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redactLessonAnswerFaces(item, stripped)
		}
		return out
	default:
		return v
	}
}
