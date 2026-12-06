package chat

// LESSON-CHAT-WIRE-2 (540) disclosure tests. Defect shape replayed offline
// from 539 FORENSICS-1 (coord/runs/539-FORENSICS-1/REPORT.md Q1/Q2/Q7): on
// the real product chat path (runAgentLoopChat → goal loop → message_loop)
// the model's tool face (the "Allowed tools" system text) and its context
// carried no lesson.* rows and no lesson_loop discipline whenever the merged
// continuation text armed any capability pack (the free_2 "旋律" sentence
// armed midi and the pack intersection had no lesson row — "缺行即遮蔽",
// 509 same mechanism family), and the entry never injected lesson_context
// either. State-triggered fix: an ACTIVE lesson session ⇒ phase-minimal
// lesson set + lesson_context + discipline section; no lesson session ⇒
// byte-for-byte unchanged face. On the pre-fix tree these tests FAIL; on the
// fixed tree they PASS.
//
// 零栈：真实 lessonrun 引擎 + t.TempDir() 会话/绑定夹具；httptest 假 LLM；
// 不启动进程、不碰内核、不连真栈端口。

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/llm"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/shadow"
)

const (
	lessonWire2ProjectUUID  = "vitproj_lesson_wire2_0001"
	lessonWire2MelodyText   = "所以写旋律之前，我要先想好句子怎么走，对吗？"
	lessonWire2ConsentText  = "好，我们做一道小测验吧。"
	// lessonWire2NarrowProbe probes a narrowed (capability-armed) turn: 旋律
	// arms the midi pack, exactly the 535 consent-round shape.
	lessonWire2NarrowProbe = "这条旋律的音量再大一点"
	// lessonWire2DisciplineAnchor is the first line of the ruleset embed
	// section shared.discipline.lesson_loop (same-source anchor, not a copy).
	lessonWire2DisciplineAnchor = "课程教学环"
)

// lessonWire2CatalogBackedLessonTools are the lesson.* tools with catalog
// spec rows (catalog.go registers exactly these three; lesson.continue /
// lesson.close have no catalog rows — adding rows would be a catalog
// definition change, outside this card's file domain). They still disclose
// through the Allowed tools line — the model-facing gate (allowedTool) and
// the WIRE-1 executor interception both match the list, so the callable face
// is complete; only the descriptive catalog summary cannot name them.
var lessonWire2CatalogBackedLessonTools = map[string]bool{
	"lesson.status":     true,
	"lesson.enter_quiz": true,
	"lesson.summary":    true,
}

// lessonWire2Course builds the fixture roster: s0 opening (pending/done by
// state) + s1 of the requested kind.
func lessonWire2Course(activeKind string) *lessonrun.CourseConfig {
	step := lessonrun.StepConfig{StepID: "s1", Kind: activeKind, Title: "步骤1"}
	if activeKind == lessonrun.KindKnowledge {
		step.KnowledgePoint = "s1"
		step.MainQuestionID = "k-main"
		step.EquivalentQuestionID = "k-eq"
	}
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s0", Kind: lessonrun.KindOpening, Title: "开场"},
		step,
	}}
}

// lessonWire2Fixture writes an isolated project identity + engine + on-disk
// session (s0 done / s1 active in the given phase) + lesson document binding,
// then returns the server. All writes stay inside t.TempDir().
func lessonWire2Fixture(t *testing.T, activeKind, activePhase string) (*Server, *lessonrun.Engine, string, string) {
	t.Helper()
	root := t.TempDir()
	projectPath := filepath.Join(root, "lesson-wire2.vit")
	projectUUID := lessonWire2ProjectUUID
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	course := lessonWire2Course(activeKind)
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
			{StepID: "s1", Kind: activeKind, State: lessonrun.StepActive, Phase: activePhase},
		},
		Records: []lessonrun.QuestionRecord{},
		Events:  []lessonrun.LessonEvent{},
	}
	if err := lessonrun.SaveSession(agentRoot, state); err != nil {
		t.Fatalf("落盘会话夹具: %v", err)
	}
	if err := lessondoc.SaveBinding(agentRoot, lessondoc.Binding{
		LessonID: course.LessonID, DocumentSHA256: "fixture-sha", SchemaVersion: "vit.lessondoc.v1",
		Source: "created", BoundAt: "2026-11-28T20:00:00Z", DocumentPath: filepath.Join(root, "lesson.md"),
	}); err != nil {
		t.Fatalf("落盘绑定夹具: %v", err)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": projectUUID})
	server := New(nil, project, nil)
	server.lessonRun = engine
	return server, engine, projectPath, projectUUID
}

// lessonWire2InjectedContext runs the entry injection (the seam 540 fix B
// wires into runAgentLoopChat) against the fixture identity and returns the
// request context carrying the bounded lesson_context payload.
func lessonWire2InjectedContext(t *testing.T, server *Server) map[string]any {
	t.Helper()
	requestContext := map[string]any{}
	server.injectLessonTeachingContext(context.Background(), requestContext)
	return requestContext
}

// lessonWire2ToolFaceAssertions asserts the additive-only disclosure shape:
// every pre-fix narrowed face tool survives, exactly the expected lesson set
// joins it, no other lesson.* row appears, and the catalog summary names the
// disclosed lesson tools.
func lessonWire2ToolFaceAssertions(t *testing.T, label string, server *Server, text string, requestContext map[string]any, wantLesson []string) {
	t.Helper()
	caps := agentLoopCapabilityNames(text, requestContext)
	if len(caps) == 0 {
		t.Fatalf("%s: probe text armed no capability pack; the narrowed-face scenario is broken (text=%q)", label, text)
	}
	base := toolNamesForAgentLoopCapabilities(server.harness, agentModeDefault, caps)
	toolContext := server.agentLoopToolContext(agentModeDefault, text, requestContext)
	seen := map[string]bool{}
	for _, name := range toolContext.AllowedTools {
		seen[name] = true
	}
	for _, name := range base {
		if !seen[name] {
			t.Fatalf("%s: narrowed face lost pre-fix tool %q (加法纪律破坏)", label, name)
		}
	}
	wantSet := map[string]bool{}
	for _, name := range wantLesson {
		wantSet[name] = true
		if !seen[name] {
			t.Fatalf("%s: active-lesson turn missing %q in Allowed tools (缺行即遮蔽)", label, name)
		}
	}
	for name := range lessonTeachingToolNames {
		if wantSet[name] {
			continue
		}
		if seen[name] {
			t.Fatalf("%s: phase-minimal set leaked %q (最小集之外不得披露)", label, name)
		}
	}
	if got, want := len(toolContext.AllowedTools), len(base)+len(wantLesson); got != want {
		t.Fatalf("%s: face size %d, want base(%d)+lesson(%d)=%d (加法之外不得增删)", label, got, len(base), len(wantLesson), want)
	}
	// Catalog-summary disclosure: only the catalog-backed lesson rows can be
	// named by the descriptive summary (lesson.continue / lesson.close have
	// no catalog spec rows — a catalog definition change is outside this
	// card's file domain; their callable face is the Allowed tools line).
	for _, name := range wantLesson {
		if !lessonWire2CatalogBackedLessonTools[name] {
			continue
		}
		if !strings.Contains(toolContext.CatalogSummary, name) {
			t.Fatalf("%s: catalog summary missing %q", label, name)
		}
	}
}

// D.1 — 535 consent-round shape: active lesson session (knowledge, teach
// phase) + merged resume text whose original sentence contains 旋律 (midi
// pack). The narrowed turn must disclose lesson.enter_quiz (and lesson.status)
// in BOTH the Allowed tools list and the catalog summary.
func TestLessonActiveSessionDisclosesQuizToolOnMergedResumeTurn(t *testing.T) {
	server, _, _, _ := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
	requestContext := lessonWire2InjectedContext(t, server)
	if _, ok := requestContext[contextruntime.LessonContextKey]; !ok {
		t.Fatal("fixture injection did not write lesson_context; active-session trigger is broken")
	}
	merged := lessonWire2MelodyText + "\n\nUser clarification: " + lessonWire2ConsentText
	lessonWire2ToolFaceAssertions(t, "merged resume turn", server, merged, requestContext,
		[]string{"lesson.status", "lesson.enter_quiz"})
}

// D.2 — phase-minimal sets per lessonrun engine state; additive-only; the
// closing step is the only place lesson.close is disclosed (its single engine
// exit is the E9 close save gate, machine.go: closing step rejects continue).
func TestLessonActiveSessionPhaseMinimalToolSets(t *testing.T) {
	for _, tc := range []struct {
		label     string
		kind      string
		phase     string
		wantLesson []string
	}{
		{"knowledge teach", lessonrun.KindKnowledge, lessonrun.PhaseTeach, []string{"lesson.status", "lesson.enter_quiz"}},
		// main 是唯一保留 lesson.continue 的答题相位：continue 只在带
		// review_id/student_choice 的 A7 软评议选择路径上引擎合法（该路径无
		// 相位守卫）；无参调用必错。
		{"knowledge main", lessonrun.KindKnowledge, lessonrun.PhaseMain, []string{"lesson.status", "lesson.summary", "lesson.continue"}},
		// equivalent/rhythm/pitch/technique/versions：ContinuePassed 只接受
		// teach/brief 出发（machine.go:107），这些相位上 continue 无参必错、
		// 软评议选择也不在此相发生——不暴露 lesson.continue（540 验收收紧）。
		{"knowledge equivalent", lessonrun.KindKnowledge, lessonrun.PhaseEquivalent, []string{"lesson.status", "lesson.summary"}},
		{"practice brief", lessonrun.KindPractice1Form, lessonrun.PhaseBrief, []string{"lesson.status", "lesson.enter_quiz"}},
		{"practice rhythm", lessonrun.KindPractice1Form, lessonrun.PhaseRhythm, []string{"lesson.status", "lesson.summary"}},
		{"practice pitch", lessonrun.KindPractice1Form, lessonrun.PhasePitch, []string{"lesson.status", "lesson.summary"}},
		{"practice technique", lessonrun.KindPractice2Technique, lessonrun.PhaseTechnique, []string{"lesson.status", "lesson.summary"}},
		{"final versions", lessonrun.KindFinalVersions, lessonrun.PhaseVersions, []string{"lesson.status", "lesson.summary"}},
		// 收局步：唯一引擎合法出口是 E9 close（保存门），close 在此放行、
		// 其余推进类工具不放行（回执已记录该裁定理由）。
		{"closing step", lessonrun.KindClosing, "", []string{"lesson.status", "lesson.close"}},
		// 其余相位（opening 无推进相）：只读 status。
		{"opening step", lessonrun.KindOpening, "", []string{"lesson.status"}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			server, _, _, _ := lessonWire2Fixture(t, tc.kind, tc.phase)
			requestContext := lessonWire2InjectedContext(t, server)
			if _, ok := requestContext[contextruntime.LessonContextKey]; !ok {
				t.Fatalf("%s: fixture injection did not write lesson_context", tc.label)
			}
			lessonWire2ToolFaceAssertions(t, tc.label, server, lessonWire2NarrowProbe, requestContext, tc.wantLesson)
		})
	}
}

// D.2 negative leg — no lesson session ⇒ the tool face stays byte-identical
// to the pre-fix narrowed set (zero lesson.* rows, zero additions at all),
// with and without an engine; unreadable state (corrupt session file) ⇒
// fail-closed: no advancement tools are disclosed.
func TestLessonNoSessionKeepsToolFaceByteIdentical(t *testing.T) {
	t.Run("no engine", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "plain.vit")
		if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
			t.Fatalf("写工程夹具: %v", err)
		}
		project := shadow.New(nil)
		project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": lessonWire2ProjectUUID})
		server := &Server{harness: harness.New(nil, project, nil)}
		requestContext := map[string]any{}
		server.injectLessonTeachingContext(context.Background(), requestContext)
		caps := agentLoopCapabilityNames(lessonWire2NarrowProbe, requestContext)
		base := toolNamesForAgentLoopCapabilities(server.harness, agentModeDefault, caps)
		toolContext := server.agentLoopToolContext(agentModeDefault, lessonWire2NarrowProbe, requestContext)
		if len(toolContext.AllowedTools) != len(base) {
			t.Fatalf("no-session face changed size: %d vs pre-fix %d", len(toolContext.AllowedTools), len(base))
		}
		for i := range base {
			if toolContext.AllowedTools[i] != base[i] {
				t.Fatalf("no-session face changed tool %d: %q vs %q", i, toolContext.AllowedTools[i], base[i])
			}
		}
		for name := range lessonTeachingToolNames {
			if strings.Contains(toolContext.CatalogSummary, name) {
				t.Fatalf("no-session summary names %q", name)
			}
		}
	})
	t.Run("engine without session or binding", func(t *testing.T) {
		root := t.TempDir()
		projectPath := filepath.Join(root, "unbound.vit")
		if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
			t.Fatalf("写工程夹具: %v", err)
		}
		engine := lessonrun.NewEngine(lessonrun.Options{Course: lessonWire2Course(lessonrun.KindKnowledge)})
		project := shadow.New(nil)
		project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": lessonWire2ProjectUUID})
		server := &Server{harness: harness.New(nil, project, nil), lessonRun: engine}
		requestContext := map[string]any{}
		server.injectLessonTeachingContext(context.Background(), requestContext)
		if _, ok := requestContext[contextruntime.LessonContextKey]; ok {
			t.Fatal("unbound project must not carry lesson_context")
		}
		caps := agentLoopCapabilityNames(lessonWire2NarrowProbe, requestContext)
		base := toolNamesForAgentLoopCapabilities(server.harness, agentModeDefault, caps)
		toolContext := server.agentLoopToolContext(agentModeDefault, lessonWire2NarrowProbe, requestContext)
		if len(toolContext.AllowedTools) != len(base) {
			t.Fatalf("unbound face changed size: %d vs pre-fix %d", len(toolContext.AllowedTools), len(base))
		}
	})
	t.Run("unreadable state fails closed", func(t *testing.T) {
		server, _, _, _ := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
		projectPath, _ := server.harness.CurrentProjectIdentity(context.Background())
		agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, lessonWire2ProjectUUID)
		if err != nil {
			t.Fatalf("解析 agent 根: %v", err)
		}
		if err := os.WriteFile(lessonrun.SessionPath(agentRoot), []byte("{corrupt-json"), 0o600); err != nil {
			t.Fatalf("写损坏会话夹具: %v", err)
		}
		requestContext := lessonWire2InjectedContext(t, server)
		if _, ok := requestContext[contextruntime.LessonContextKey]; ok {
			t.Fatal("unreadable state must not carry lesson_context (fail-closed)")
		}
		lessonWire2ToolFaceAssertions(t, "unreadable state", server, lessonWire2NarrowProbe, requestContext, nil)
	})
}

// D.2 boundary pin — an active free-state turn keeps the governed ccb-only
// face (the lesson overlay must not leak into the model-owned reasoning loop).
func TestLessonOverlayDoesNotLeakIntoFreeStateFace(t *testing.T) {
	server, _, _, _ := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
	requestContext := lessonWire2InjectedContext(t, server)
	requestContext["free_state_reasoning_loop"] = map[string]any{
		"schema_version": "free_state_reasoning_loop.v1", "status": "reasoning",
		"original_intent": "improve the mix",
	}
	toolContext := server.agentLoopToolContext(agentModeDefault, lessonWire2NarrowProbe, requestContext)
	seen := map[string]bool{}
	for _, name := range toolContext.AllowedTools {
		seen[name] = true
	}
	if len(toolContext.AllowedTools) != 2 || !seen["ccb.observation_catalog"] || !seen["ccb.observation_request"] {
		t.Fatalf("free-state face changed: %+v", toolContext.AllowedTools)
	}
	for name := range lessonTeachingToolNames {
		if seen[name] {
			t.Fatalf("lesson tool %q leaked into the free-state ccb face", name)
		}
	}
}

// lessonWire2StubLLM answers the semantic entry arbiter with an ordinary
// discussion decision and every other call with a plain final reply, so each
// runAgentLoopChat turn settles in one model round on the ordinary path.
func lessonWire2StubLLM(t *testing.T) (*httptest.Server, *llm.Client) {
	t.Helper()
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, 0)
		buf := make([]byte, 64*1024)
		for {
			n, err := r.Body.Read(buf)
			body = append(body, buf[:n]...)
			if err != nil {
				break
			}
		}
		content := `{"final":true,"reply":"好的，我们继续上课。","tool_calls":[]}`
		if strings.Contains(string(body), "semantic entry arbiter") {
			content = `{"schema_version":"semantic_entry_decision.v1","route":"discussion","target_scope":"none","control_mode":"none","user_authorization":"none","confidence":0.9,"reason":"lesson discussion turn"}`
		}
		encoded, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	}))
	t.Cleanup(model.Close)
	return model, &llm.Client{HTTPClient: model.Client()}
}

// lessonWire2PromptRenderRow is the chat-side reader for the agentloop render
// evidence rows (VIT_AGENT_PROMPT_RENDER_PATH JSONL).
type lessonWire2PromptRenderRow struct {
	ConversationID string `json:"conversation_id"`
	Tag            string `json:"tag"`
	SystemPrompt   string `json:"system_prompt"`
	ModelSnapshot  string `json:"model_snapshot"`
}

func lessonWire2ReadRenderRows(t *testing.T, path string) []lessonWire2PromptRenderRow {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("prompt render evidence missing: %v", err)
	}
	defer file.Close()
	var rows []lessonWire2PromptRenderRow
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1024*1024), 8*1024*1024)
	for scanner.Scan() {
		var row lessonWire2PromptRenderRow
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatalf("malformed render row: %v", err)
		}
		rows = append(rows, row)
	}
	return rows
}

// lessonWire2SeedContinuation wires conversation → goal → waiting_continue
// continuation so the resume/continue branches actually run.
func lessonWire2SeedContinuation(t *testing.T, server *Server, conversationID, goalID, runID, userText string) {
	t.Helper()
	server.harness.EnsureGoal(goalID, runID, "lesson task")
	server.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
	server.mu.Lock()
	server.conversationGoals[conversationID] = goalID
	server.goalContinuations[goalID] = agentloop.Continuation{
		GoalID: goalID, RunID: runID, TaskID: "task-" + goalID,
		OriginalIntent: userText, UserText: userText, TurnsUsed: 6,
		Context: map[string]any{"agent_mode": "chat"},
	}
	server.mu.Unlock()
}

// D.3 + D.4 (hook leg) — through the REAL product entry runAgentLoopChat:
// fresh / resume / continue branches all carry lesson_context in the model
// snapshot, and the lesson turns' system prompt carries the lesson_loop
// discipline section plus the lesson.enter_quiz disclosure (resume row: the
// merged 旋律 text narrows the face — 535's exact failure shape). A
// non-lesson conversation stays byte-clean: no discipline section, no
// lesson_context.
func TestLessonContextReachesLoopContextsOnAllThreeChatBranches(t *testing.T) {
	dir := t.TempDir()
	renderPath := filepath.Join(dir, "prompt_render.jsonl")
	t.Setenv("VIT_AGENT_PROMPT_RENDER_PATH", renderPath)
	model, client := lessonWire2StubLLM(t)

	server, _, _, _ := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
	server.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	lessonWire2SeedContinuation(t, server, "conv-wire2-resume", "goal-wire2-resume", "run-wire2-resume", lessonWire2MelodyText)
	lessonWire2SeedContinuation(t, server, "conv-wire2-continue", "goal-wire2-continue", "run-wire2-continue", lessonWire2MelodyText)

	for _, branch := range []struct {
		label          string
		conversationID string
		message        string
	}{
		{"fresh", "conv-wire2-fresh", lessonWire2ConsentText},
		{"resume", "conv-wire2-resume", lessonWire2ConsentText},
		{"continue", "conv-wire2-continue", "继续"},
	} {
		resp, handled := server.runAgentLoopChat(context.Background(), branch.conversationID, ChatRequest{
			ConversationID: branch.conversationID, Message: branch.message,
			Context: map[string]any{"conversation_id": branch.conversationID},
		}, cfg)
		if !handled {
			t.Fatalf("%s branch was not handled by runAgentLoopChat", branch.label)
		}
		if resp.Error != "" {
			t.Fatalf("%s branch returned error: %s (reply=%q)", branch.label, resp.Error, resp.Reply)
		}
	}

	rows := lessonWire2ReadRenderRows(t, renderPath)
	perBranch := map[string][]lessonWire2PromptRenderRow{}
	for _, row := range rows {
		if row.Tag != "message_loop_system" {
			continue // neutral-family rows are not the ordinary-path face
		}
		perBranch[row.ConversationID] = append(perBranch[row.ConversationID], row)
	}
	for _, branch := range []struct {
		label          string
		conversationID string
	}{
		{"fresh", "conv-wire2-fresh"},
		{"resume", "conv-wire2-resume"},
		{"continue", "conv-wire2-continue"},
	} {
		rowsForBranch := perBranch[branch.conversationID]
		if len(rowsForBranch) == 0 {
			t.Fatalf("%s branch produced no ordinary-path render row (rows=%d)", branch.label, len(rows))
		}
		for _, row := range rowsForBranch {
			if !strings.Contains(row.ModelSnapshot, "\"lesson_context\"") {
				t.Fatalf("%s branch model snapshot lost lesson_context: %s", branch.label, row.ModelSnapshot)
			}
			if !strings.Contains(row.SystemPrompt, lessonWire2DisciplineAnchor) {
				t.Fatalf("%s branch system prompt lacks the lesson_loop discipline section", branch.label)
			}
			if !strings.Contains(row.SystemPrompt, "lesson.enter_quiz") {
				t.Fatalf("%s branch system prompt lacks the lesson.enter_quiz disclosure", branch.label)
			}
		}
	}
	// The resume row replays the 535 consent shape: merged text carries 旋律
	// (midi pack) yet the Allowed tools line must name lesson.enter_quiz.
	resumeSystem := perBranch["conv-wire2-resume"][0].SystemPrompt
	if !strings.Contains(resumeSystem, "Allowed tools:") {
		t.Fatal("resume row system prompt lost the Allowed tools block")
	}
	allowedLine := resumeSystem[strings.Index(resumeSystem, "Allowed tools:"):]
	if !strings.Contains(allowedLine, "lesson.enter_quiz") {
		t.Fatalf("resume (merged 旋律) turn Allowed tools missing lesson.enter_quiz (535 defect face): %s", allowedLine)
	}
}

// D.4 negative leg — a conversation with NO lesson session keeps the ordinary
// system prompt clean of the lesson overlay (byte-stability is pinned
// separately in agentloop; here the product path must not leak the section).
func TestNonLessonChatTurnKeepsSystemPromptClean(t *testing.T) {
	dir := t.TempDir()
	renderPath := filepath.Join(dir, "prompt_render_clean.jsonl")
	t.Setenv("VIT_AGENT_PROMPT_RENDER_PATH", renderPath)
	model, client := lessonWire2StubLLM(t)

	root := t.TempDir()
	projectPath := filepath.Join(root, "plain.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": "vitproj_plain_0001"})
	server := New(nil, project, nil)
	server.llm = client

	resp, handled := server.runAgentLoopChat(context.Background(), "conv-wire2-plain", ChatRequest{
		ConversationID: "conv-wire2-plain", Message: lessonWire2ConsentText,
		Context:        map[string]any{"conversation_id": "conv-wire2-plain"},
	}, config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"})
	if !handled {
		t.Fatal("plain turn was not handled")
	}
	if resp.Error != "" {
		t.Fatalf("plain turn returned error: %s", resp.Error)
	}
	rows := lessonWire2ReadRenderRows(t, renderPath)
	ordinary := 0
	for _, row := range rows {
		if row.Tag != "message_loop_system" {
			continue
		}
		ordinary++
		if strings.Contains(row.SystemPrompt, lessonWire2DisciplineAnchor) {
			t.Fatal("non-lesson turn system prompt leaked the lesson_loop discipline section")
		}
		if strings.Contains(row.ModelSnapshot, "\"lesson_context\"") {
			t.Fatal("non-lesson turn model snapshot leaked lesson_context")
		}
	}
	if ordinary == 0 {
		t.Fatalf("plain turn produced no ordinary-path render row (rows=%d)", len(rows))
	}
}
