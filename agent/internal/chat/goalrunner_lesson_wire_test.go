package chat

// LESSON-LLM-WIRE-1 行为断言（两条目标）：
//   A. 聊天执行路径（pluginGrabberWorkflowExecutor.RunToolCall）最前面截获
//      lesson.*，与 /agent/invoke 同源走 invokeLessonTeaching；非 lesson 工具
//      原路透传到 base（=harness 唯一入口，计数桩证明 lesson 路径零 harness
//      调用）；引擎错误按 error 状态 + 原文透传；轨迹项照常发。
//   B. buildLessonTeachingContext 的 latest_result：有作答回执时注入、无回执时
//      整键缺席、reasons 超界截断（≤3 条、每条 ≤200 字）。
//
// 零栈：真实 lessonrun 引擎 + t.TempDir() 会话/绑定夹具；不启动进程、不调 LLM、
// 不碰内核（base 用计数桩）。

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	executorpkg "vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/shadow"
)

const lessonWireProjectUUID = "vitproj_lesson_wire_0001"

// lessonWireCourse 是零栈测试课：s0 opening（done）+ s1 knowledge（active）。
func lessonWireCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s0", Kind: lessonrun.KindOpening, Title: "开场"},
		{StepID: "s1", Kind: lessonrun.KindKnowledge, Title: "知识点1", KnowledgePoint: "s1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
	}}
}

// lessonWireFixture 造隔离工程身份 + 引擎 + 已落盘会话（s0 done / s1 active
// teach 相）。返回可跑 RunToolCall 的 server 字面量；写入全在 t.TempDir()。
func lessonWireFixture(t *testing.T) (*Server, *lessonrun.Engine, string, string) {
	t.Helper()
	root := t.TempDir()
	projectPath := filepath.Join(root, "lesson-wire.vit")
	projectUUID := lessonWireProjectUUID
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	course := lessonWireCourse()
	engine := lessonrun.NewEngine(lessonrun.Options{Course: course})
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	state := &lessonrun.SessionState{
		LessonID:    course.LessonID,
		ProjectUUID: projectUUID,
		Steps: []lessonrun.StepState{
			{StepID: "s0", Kind: lessonrun.KindOpening, State: lessonrun.StepDone, Result: lessonrun.ResultPassed},
			{StepID: "s1", Kind: lessonrun.KindKnowledge, State: lessonrun.StepActive, Phase: lessonrun.PhaseTeach},
		},
		Records: []lessonrun.QuestionRecord{{
			StepID: "s1", Kind: lessonrun.KindKnowledge, UpdatedAt: "2026-11-27T10:00:00Z",
		}},
		Events: []lessonrun.LessonEvent{},
	}
	if err := lessonrun.SaveSession(agentRoot, state); err != nil {
		t.Fatalf("落盘会话夹具: %v", err)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": projectUUID})
	server := &Server{harness: harness.New(nil, project, nil), lessonRun: engine}
	return server, engine, projectPath, projectUUID
}

// TestLessonAgentLoopExecutorRoutesLessonToEngine（目标 A 腿 1+5）：lesson.enter_quiz
// 走引擎 Continue（phase_advanced + 回执），不得到达 base（=harness 唯一入口），
// 并照常发一条 item.completed 轨迹项；args 里伪造的 project_path/project_uuid
// 不参与寻址（身份仍由 harness.CurrentProjectIdentity 取）。
func TestLessonAgentLoopExecutorRoutesLessonToEngine(t *testing.T) {
	server, _, _, _ := lessonWireFixture(t)
	base := &recordingToolExecutor{}
	executor := pluginGrabberWorkflowExecutor{server: server, base: base}

	out, err := executor.RunToolCall(context.Background(), executorpkg.Input{
		GoalID: "goal-lesson-wire", RunID: "run-lesson-wire",
		Context: map[string]any{"conversation_id": "conv-lesson-wire"},
		ToolCall: planner.ToolCall{ID: "tc-lesson-enter", Tool: "lesson.enter_quiz",
			Args: map[string]any{"project_path": "/forged/not-the-project.vit", "project_uuid": "forged-uuid"}},
	})
	if err != nil {
		t.Fatalf("lesson 工具不得返回 Go error（错误走 Result）: %v", err)
	}
	if out.Status != "ok" {
		t.Fatalf("lesson.enter_quiz status = %q, want ok (%#v)", out.Status, out)
	}
	if out.ToolCallID != "tc-lesson-enter" || out.Tool != "lesson.enter_quiz" {
		t.Fatalf("结果身份丢失: %#v", out)
	}
	// base 是通往 harness 的唯一路径（executor.New(s.harness)）；零调用=harness 零调用。
	if len(base.calls) != 0 {
		t.Fatalf("lesson 调用逃逸到 base/harness: %#v", base.calls)
	}
	receipt, ok := out.Result["result"].(*lessonrun.ContinueReceipt)
	if !ok || receipt == nil {
		t.Fatalf("lesson 结果缺 ContinueReceipt 回执: %#v", out.Result)
	}
	if receipt.Transition != "phase_advanced" {
		t.Fatalf("Continue 回执 transition = %q, want phase_advanced", receipt.Transition)
	}

	// 轨迹项：UI 必须能看到这次工具调用（item.completed）。
	var completed *AgentEvent
	for i := range server.events["conv-lesson-wire"] {
		event := &server.events["conv-lesson-wire"][i]
		if event.Type == "item.completed" && event.ItemID == "tc-lesson-enter" {
			completed = event
		}
	}
	if completed == nil {
		t.Fatalf("lesson 工具调用未发 item.completed 轨迹项: %#v", server.events["conv-lesson-wire"])
	}
	if completed.Status != "completed" || completed.Payload["tool"] != "lesson.enter_quiz" {
		t.Fatalf("轨迹项形状不符: %#v", completed)
	}
}

// TestLessonAgentLoopExecutorKeepsNonLessonPath（目标 A 腿 2）：非 lesson 工具
// 原样落到 base（harness 调用计数=1），lesson 引擎不被触碰。
func TestLessonAgentLoopExecutorKeepsNonLessonPath(t *testing.T) {
	server, _, _, _ := lessonWireFixture(t)
	base := &recordingToolExecutor{}
	executor := pluginGrabberWorkflowExecutor{server: server, base: base}

	out, err := executor.RunToolCall(context.Background(), executorpkg.Input{
		ToolCall: planner.ToolCall{ID: "tc-status", Tool: "get_project_state"},
	})
	if err != nil {
		t.Fatalf("非 lesson 工具不得报错: %v", err)
	}
	if out.Status != "ok" || out.CommandName != "base" {
		t.Fatalf("非 lesson 工具没走 base 原路径: %#v", out)
	}
	if len(base.calls) != 1 || base.calls[0].ToolCall.Tool != "get_project_state" {
		t.Fatalf("base/harness 调用计数 = %d (%#v), want 1", len(base.calls), base.calls)
	}
	if len(server.events["conv-lesson-wire"]) != 0 {
		t.Fatalf("非 lesson 工具串到了 lesson 轨迹面: %#v", server.events["conv-lesson-wire"])
	}
}

// TestLessonAgentLoopExecutorSurfacesEngineError（目标 A 腿 3）：引擎报错必须
// 是 status=error + 错误原文透传，不得吞成 ok，也不得逃逸到 base。
func TestLessonAgentLoopExecutorSurfacesEngineError(t *testing.T) {
	server, _, _, _ := lessonWireFixture(t)
	base := &recordingToolExecutor{}
	executor := pluginGrabberWorkflowExecutor{server: server, base: base}

	// fixture 引擎未注入 ProjectSaver：lesson.close 的保存门必报 save_failed。
	out, err := executor.RunToolCall(context.Background(), executorpkg.Input{
		ToolCall: planner.ToolCall{ID: "tc-lesson-close", Tool: "lesson.close"},
	})
	if err != nil {
		t.Fatalf("引擎错误应装在 Result 里，不得返回 Go error: %v", err)
	}
	if out.Status != "error" {
		t.Fatalf("引擎错误 status = %q, want error (%#v)", out.Status, out)
	}
	if !strings.Contains(out.Error, "project saver not configured") || !strings.Contains(out.Error, "保存命令缝未注入") {
		t.Fatalf("引擎错误原文未透传: %q", out.Error)
	}
	if len(base.calls) != 0 {
		t.Fatalf("引擎错误路径逃逸到 base/harness: %#v", base.calls)
	}
}

// ---- 目标 B：lesson_context.latest_result ----

const lessonWireContextDocYAML = `schema_version: vit.lesson_document.v0
id: lesson-wire-context-fixture
lesson_id: music-creation-unit2
title: 上下文夹具
course:
  steps:
    - id: s1
      kind: knowledge
      title: 知识点1
      teach:
        points:
          - 主歌旋律的音高走向
        text: 讲解文本
`

// lessonWireContextFixture 造工程绑定 + 文档 + 会话，返回可跑
// buildLessonTeachingContext 的 server。state 由调用方给（只填 Steps/Records/
// SoftReviews，LessonID/ProjectUUID 由夹具补）。
func lessonWireContextFixture(t *testing.T, state *lessonrun.SessionState) (*Server, string, string) {
	t.Helper()
	root := t.TempDir()
	projectPath := filepath.Join(root, "context-fixture.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	projectUUID := "vitproj_lesson_wire_context"
	documentDir := filepath.Join(root, "unit2")
	if err := os.MkdirAll(documentDir, 0o755); err != nil {
		t.Fatalf("建文档目录: %v", err)
	}
	documentPath := filepath.Join(documentDir, lessondoc.DocumentFileName)
	if err := os.WriteFile(documentPath, []byte(lessonWireContextDocYAML), 0o644); err != nil {
		t.Fatalf("写文档夹具: %v", err)
	}
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	binding := lessondoc.Binding{
		LessonID:       lessonrun.LessonIDUnit2,
		DocumentSHA256: lessondoc.DocumentSHA256([]byte(lessonWireContextDocYAML)),
		SchemaVersion:  lessondoc.SchemaVersionV0,
		Source:         lessondoc.BindingSourceLoaded,
		BoundAt:        "2026-11-27T09:00:00Z",
		DocumentPath:   documentPath,
		DocumentID:     "lesson-wire-context-fixture",
	}
	if err := lessondoc.SaveBinding(agentRoot, binding); err != nil {
		t.Fatalf("写绑定夹具: %v", err)
	}
	state.LessonID = lessonrun.LessonIDUnit2
	state.ProjectUUID = projectUUID
	if state.Events == nil {
		state.Events = []lessonrun.LessonEvent{}
	}
	if err := lessonrun.SaveSession(agentRoot, state); err != nil {
		t.Fatalf("落盘会话夹具: %v", err)
	}
	engine := lessonrun.NewEngine(lessonrun.Options{Course: lessonWireCourse()})
	return &Server{lessonRun: engine}, projectPath, projectUUID
}

// lessonWireContextState 返回 s1 active（main 相、第 2 次作答）的会话骨架。
func lessonWireContextState() *lessonrun.SessionState {
	return &lessonrun.SessionState{
		Steps: []lessonrun.StepState{
			{StepID: "s0", Kind: lessonrun.KindOpening, State: lessonrun.StepDone, Result: lessonrun.ResultPassed},
			{StepID: "s1", Kind: lessonrun.KindKnowledge, State: lessonrun.StepActive, Phase: lessonrun.PhaseMain, Attempt: 2},
		},
	}
}

// TestLessonBuildTeachingContextLatestResult（目标 B：有/无/截断三态）。
func TestLessonBuildTeachingContextLatestResult(t *testing.T) {
	t.Run("有作答回执时注入有界 latest_result", func(t *testing.T) {
		passFalse := false
		state := lessonWireContextState()
		state.Records = []lessonrun.QuestionRecord{{
			StepID: "s1", Kind: lessonrun.KindKnowledge, CycleAttempt: 2, SubmissionCount: 3,
			Result: "", UpdatedAt: "2026-11-27T10:05:00Z",
			SoftReviews: []lessonrun.RecordSoftRef{{
				ReviewID: "review_s1_2_1", Status: lessonrun.SoftReviewReviewed,
				StudentChoice: "proceed", At: "2026-11-27T10:06:00Z",
			}},
		}}
		state.SoftReviews = []lessonrun.SoftReviewRecord{{
			ReviewID: "review_s1_2_1", StepID: "s1", Phase: lessonrun.PhasePitch,
			Status: lessonrun.SoftReviewReviewed, Verdict: "节奏稳了，音高后半段还飘",
			Pass: &passFalse, Reasons: []string{"后半段第 3 小节音高偏低", "节奏整体稳定"},
			StudentChoice: "proceed", At: "2026-11-27T10:06:00Z",
		}}
		server, projectPath, projectUUID := lessonWireContextFixture(t, state)

		lesson := server.buildLessonTeachingContext(projectPath, projectUUID)
		if lesson == nil {
			t.Fatal("builder 返回 nil（绑定/文档/会话夹具没生效）")
		}
		if card, _ := lesson["card"].(map[string]any); card["title"] != "上下文夹具" {
			t.Fatalf("既有 card 键被破坏: %#v", lesson["card"])
		}
		latest, ok := lesson["latest_result"].(map[string]any)
		if !ok {
			t.Fatalf("有作答回执时必须注入 latest_result: %#v", lesson)
		}
		if len(latest) != 6 {
			t.Fatalf("latest_result 键集越界（只允许 attempt/verdict/pass/reasons/student_choice/at）: %#v", latest)
		}
		if latest["attempt"] != 2 {
			t.Fatalf("attempt = %#v, want 2", latest["attempt"])
		}
		if latest["verdict"] != "节奏稳了，音高后半段还飘" {
			t.Fatalf("verdict = %#v", latest["verdict"])
		}
		if latest["pass"] != false {
			t.Fatalf("pass = %#v, want false", latest["pass"])
		}
		reasons, _ := latest["reasons"].([]string)
		if len(reasons) != 2 || reasons[0] != "后半段第 3 小节音高偏低" {
			t.Fatalf("reasons = %#v", latest["reasons"])
		}
		if latest["student_choice"] != "proceed" || latest["at"] != "2026-11-27T10:06:00Z" {
			t.Fatalf("student_choice/at = %#v", latest)
		}
		// 不注入答案/题库原文的粗断言：latest_result 里不得出现题目 id 键面。
		for key := range latest {
			if strings.Contains(key, "question") || strings.Contains(key, "answer") || strings.Contains(key, "payload") {
				t.Fatalf("latest_result 泄漏了非回执键 %q: %#v", key, latest)
			}
		}
	})

	t.Run("无作答回执时整键缺席", func(t *testing.T) {
		for name, state := range map[string]*lessonrun.SessionState{
			"无 records 数组": lessonWireContextState(),
			"仅节点进入的空记录": func() *lessonrun.SessionState {
				state := lessonWireContextState()
				state.Records = []lessonrun.QuestionRecord{{
					StepID: "s1", Kind: lessonrun.KindKnowledge, UpdatedAt: "2026-11-27T10:00:00Z",
				}}
				return state
			}(),
		} {
			server, projectPath, projectUUID := lessonWireContextFixture(t, state)
			lesson := server.buildLessonTeachingContext(projectPath, projectUUID)
			if lesson == nil {
				t.Fatalf("%s: builder 返回 nil", name)
			}
			if _, exists := lesson["latest_result"]; exists {
				t.Fatalf("%s: 无作答回执时 latest_result 必须整键缺席: %#v", name, lesson["latest_result"])
			}
		}
	})

	t.Run("reasons 超界截断（≤3 条、每条 ≤200 字）", func(t *testing.T) {
		passFalse := false
		longFirst := strings.Repeat("一", 450)
		longThird := strings.Repeat("二", 300)
		state := lessonWireContextState()
		state.Records = []lessonrun.QuestionRecord{{
			StepID: "s1", Kind: lessonrun.KindKnowledge, CycleAttempt: 2, SubmissionCount: 2,
			UpdatedAt: "2026-11-27T10:05:00Z",
		}}
		state.SoftReviews = []lessonrun.SoftReviewRecord{{
			ReviewID: "review_s1_2_1", StepID: "s1", Status: lessonrun.SoftReviewReviewed,
			Verdict: "未过", Pass: &passFalse,
			Reasons:       []string{longFirst, "短理由", longThird, "第四条", "第五条"},
			StudentChoice: "keep_opinion", At: "2026-11-27T10:06:00Z",
		}}
		server, projectPath, projectUUID := lessonWireContextFixture(t, state)

		lesson := server.buildLessonTeachingContext(projectPath, projectUUID)
		latest, ok := lesson["latest_result"].(map[string]any)
		if !ok {
			t.Fatalf("有评议回执时必须注入 latest_result: %#v", lesson)
		}
		reasons, _ := latest["reasons"].([]string)
		if len(reasons) != 3 {
			t.Fatalf("reasons 条数 = %d, want ≤3: %#v", len(reasons), reasons)
		}
		for i, reason := range reasons {
			if runes := len([]rune(reason)); runes > 200 {
				t.Fatalf("reasons[%d] 长度 %d 字 > 200: %q", i, runes, reason)
			}
		}
		if len([]rune(reasons[0])) != 200 || !strings.HasPrefix(longFirst, reasons[0]) {
			t.Fatalf("首条长理由未按 200 字截断: %d 字", len([]rune(reasons[0])))
		}
		if reasons[1] != "短理由" {
			t.Fatalf("短理由被破坏: %q", reasons[1])
		}
		for _, reason := range reasons {
			if strings.Contains(reason, "第四条") || strings.Contains(reason, "第五条") {
				t.Fatalf("超过 3 条的理由未丢弃: %#v", reasons)
			}
		}
		if latest["pass"] != false || latest["student_choice"] != "keep_opinion" {
			t.Fatalf("pass/student_choice = %#v", latest)
		}
	})
}

// TestLessonBuildTeachingContextIncludesLastAttemptWrong（目标 B 扩展腿 1）：
// objective 一错、节点未完成时 QuestionRecord.Result 仍为空；事件面最近一条
// 作答事件是 attempt_wrong → latest_result 补 last_attempt_wrong/wrong_at/
// wrong_attempt（只读事件面，不扩持久化）。
func TestLessonBuildTeachingContextIncludesLastAttemptWrong(t *testing.T) {
	state := lessonWireContextState()
	state.Records = []lessonrun.QuestionRecord{{
		StepID: "s1", Kind: lessonrun.KindKnowledge, CycleAttempt: 1, SubmissionCount: 1,
		UpdatedAt: "2026-11-27T10:02:00Z",
	}}
	state.Events = []lessonrun.LessonEvent{
		{Seq: 1, Kind: lessonrun.EventNodeEntered, StepID: "s1", At: "2026-11-27T10:00:00Z"},
		{Seq: 2, Kind: lessonrun.EventContinuePassed, StepID: "s1", At: "2026-11-27T10:01:00Z"},
		{Seq: 3, Kind: lessonrun.EventQuestionPresented, StepID: "s1", At: "2026-11-27T10:01:30Z",
			Detail: map[string]any{"variant": "main", "question_id": "k-main"}},
		{Seq: 4, Kind: lessonrun.EventAttemptWrong, StepID: "s1", At: "2026-11-27T10:02:00Z",
			Detail: map[string]any{"attempt": 1, "phase": "main", "question_id": "k-main"}},
	}
	server, projectPath, projectUUID := lessonWireContextFixture(t, state)

	lesson := server.buildLessonTeachingContext(projectPath, projectUUID)
	latest, ok := lesson["latest_result"].(map[string]any)
	if !ok || latest == nil {
		t.Fatalf("一错未完成时必须有 latest_result: %#v", lesson)
	}
	if latest["last_attempt_wrong"] != true {
		t.Fatalf("last_attempt_wrong = %#v, want true", latest["last_attempt_wrong"])
	}
	if latest["wrong_at"] != "2026-11-27T10:02:00Z" {
		t.Fatalf("wrong_at = %#v", latest["wrong_at"])
	}
	if latest["wrong_attempt"] != 1 {
		t.Fatalf("wrong_attempt = %#v, want 1（会话 JSON 往返后仍收敛为 int）", latest["wrong_attempt"])
	}
	if latest["attempt"] != 1 {
		t.Fatalf("attempt = %#v, want 1", latest["attempt"])
	}
}

// TestLessonBuildTeachingContextOmitsResolvedWrongAttempt（目标 B 扩展腿 2）：
// wrong 事件之后有 node_done（作答已完结，结果已在 QuestionRecord.Result）→
// latest_result 不带 last_attempt_wrong/wrong_at/wrong_attempt。
func TestLessonBuildTeachingContextOmitsResolvedWrongAttempt(t *testing.T) {
	state := lessonWireContextState()
	state.Records = []lessonrun.QuestionRecord{{
		StepID: "s1", Kind: lessonrun.KindKnowledge, CycleAttempt: 2, SubmissionCount: 2,
		Result: lessonrun.ResultFailed, UpdatedAt: "2026-11-27T10:05:00Z",
	}}
	state.Events = []lessonrun.LessonEvent{
		{Seq: 1, Kind: lessonrun.EventQuestionPresented, StepID: "s1", At: "2026-11-27T10:01:00Z"},
		{Seq: 2, Kind: lessonrun.EventAttemptWrong, StepID: "s1", At: "2026-11-27T10:04:00Z",
			Detail: map[string]any{"attempt": 2}},
		{Seq: 3, Kind: lessonrun.EventNodeDone, StepID: "s1", At: "2026-11-27T10:05:00Z",
			Detail: map[string]any{"result": "failed"}},
	}
	server, projectPath, projectUUID := lessonWireContextFixture(t, state)

	lesson := server.buildLessonTeachingContext(projectPath, projectUUID)
	latest, ok := lesson["latest_result"].(map[string]any)
	if !ok {
		t.Fatalf("已完结作答仍应有记录回执: %#v", lesson)
	}
	if latest["verdict"] != lessonrun.ResultFailed || latest["pass"] != false {
		t.Fatalf("记录行结果回执丢失: %#v", latest)
	}
	if _, exists := latest["last_attempt_wrong"]; exists {
		t.Fatalf("wrong 之后已有 node_done，不得再带 last_attempt_wrong: %#v", latest)
	}
	for _, key := range []string{"wrong_at", "wrong_attempt"} {
		if _, exists := latest[key]; exists {
			t.Fatalf("wrong 之后已有 node_done，不得带 %s: %#v", key, latest)
		}
	}
}
