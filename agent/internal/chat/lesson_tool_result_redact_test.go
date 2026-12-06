package chat

// LESSON-TOOL-RESULT-REDACT-1 (543) disclosure tests. Red-line defect from
// the 535 re-verification round 3 (coord/runs/535-REALSTACK-4/…/agent_runtime_state.json):
// the consent round's lesson.enter_quiz tool_result carried the question
// bank's answer face verbatim — {"ok":true,"payload":{"answer":"B",
// "click_ordinals":null,"highlight_ordinals":[1,2,3,4],"hint":"…"}} — straight
// into the model-visible tool result (invokeLessonTeaching returned the
// engine ContinueReceipt whole; the engine attaches the main-question payload
// on teach→main). "LLM 不接触答案" violated.
//
// Fix: the MODEL tool-result exit (Source != "http") runs the receipt through
// a recursive answer-face redaction; the HTTP /agent/invoke face (Source ==
// "http") keeps the receipt unchanged (card B — HTTP unchanged, registered in
// the receipt). Answer-equivalent keys (engine/bank actual names + defensive
// synonyms): answer / click_ordinals / highlight_ordinals / correct /
// correct_answer / expected / expected_answer / answers / answer_key /
// solution. Preserved: question, options, hint (the student-facing prompt),
// past submission receipts. No-strip short-circuit keeps typed receipts
// (and the existing WIRE-1 assertions) unchanged when there is nothing to
// strip.
//
// On the pre-fix tree tests 1-2 FAIL (answer faces present in the model face)
// and test 3 PASSES (it pins the unchanged HTTP face).

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	executorpkg "vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/shadow"
)

// lesson543AnswerKeys mirrors lessonToolResultAnswerKeys (the implementation
// blacklist) for the negative assertions.
var lesson543AnswerKeys = []string{
	"answer", "click_ordinals", "highlight_ordinals",
	"correct", "correct_answer", "expected", "expected_answer", "answers", "answer_key", "solution",
}

// lesson543FakeSaver satisfies the E9 save gate for lesson.close.
type lesson543FakeSaver struct{}

func (lesson543FakeSaver) SaveProject(lessonrun.PresetTarget) error { return nil }

// lesson543Fixture is the 540 fixture shape with a REAL question bank so the
// teach→main Continue receipt carries the main-question payload (answer face
// included, like the production evidence). All writes stay in t.TempDir();
// the bank/corpus fixtures are read-only repo testdata.
func lesson543Fixture(t *testing.T, activeKind, activePhase string, withSaver bool) (*Server, string, string) {
	t.Helper()
	root := t.TempDir()
	projectPath := filepath.Join(root, "lesson-543.vit")
	projectUUID := "vitproj_lesson_543_0001"
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	course := lessonWire2Course(activeKind)
	engine := lessonrun.NewEngine(lessonrun.Options{
		Course: course,
		BankPath:    filepath.Join("..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join("..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
	})
	if withSaver {
		engine.SetSaver(lesson543FakeSaver{})
	}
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
		Source: "created", BoundAt: "2026-11-28T21:00:00Z", DocumentPath: filepath.Join(root, "lesson.md"),
	}); err != nil {
		t.Fatalf("落盘绑定夹具: %v", err)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": projectUUID})
	server := New(nil, project, nil)
	server.lessonRun = engine
	return server, projectPath, projectUUID
}

// lesson543RunTool runs one lesson tool through the MODEL exit (the chat
// executor interception; Source lands on "agentloop") and returns the result
// JSON. The pluginGrabber base is the counting stub — a lesson call never
// reaches it.
func lesson543RunTool(t *testing.T, server *Server, tool string) string {
	t.Helper()
	executor := pluginGrabberWorkflowExecutor{server: server, base: &recordingToolExecutor{}}
	out, err := executor.RunToolCall(context.Background(), executorpkg.Input{
		GoalID: "goal-543", RunID: "run-543",
		Context:  map[string]any{"conversation_id": "conv-543"},
		ToolCall: planner.ToolCall{ID: "tc-543-" + tool, Tool: tool},
	})
	if err != nil {
		t.Fatalf("%s executor error: %v", tool, err)
	}
	encoded, jsonErr := json.Marshal(out.Result)
	if jsonErr != nil {
		t.Fatalf("%s result marshal: %v", tool, jsonErr)
	}
	return string(encoded)
}

// Disclosure test 1 — the model-visible lesson.enter_quiz result must not
// carry answer faces; question and options must survive.
func TestModelFaceEnterQuizStripsAnswerFaces(t *testing.T) {
	server, _, _ := lesson543Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach, false)
	result := lesson543RunTool(t, server, "lesson.enter_quiz")
	if !strings.Contains(result, `"transition":"phase_advanced"`) {
		t.Fatalf("enter_quiz receipt shape changed (want the teach→main receipt): %s", result)
	}
	// Question and options survive (题目与选项仍在；hint 保留).
	for _, want := range []string{`"prompt"`, `"options"`, `"hint"`, "一样高"} {
		if !strings.Contains(result, want) {
			t.Fatalf("enter_quiz model result lost %s: %s", want, result)
		}
	}
	// Answer faces gone.
	for _, key := range lesson543AnswerKeys {
		if strings.Contains(result, `"`+key+`"`) {
			t.Fatalf("enter_quiz model result carries answer face %q (535-REALSTACK-4 red line): %s", key, result)
		}
	}
}

// Disclosure test 2 — continue / status / summary / close model results carry
// no answer faces either (combined full-JSON negative assertion), while each
// keeps its own receipt shape.
func TestModelFaceOtherLessonToolsStripAnswerFaces(t *testing.T) {
	combined := ""
	knowledgeServer, _, _ := lesson543Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach, false)
	for _, tool := range []string{"lesson.continue", "lesson.status", "lesson.summary"} {
		combined += lesson543RunTool(t, knowledgeServer, tool) + "\n"
	}
	closingServer, _, _ := lesson543Fixture(t, lessonrun.KindClosing, "", true)
	combined += lesson543RunTool(t, closingServer, "lesson.close") + "\n"
	if !strings.Contains(combined, `"lesson_saved":true`) {
		t.Fatalf("close receipt shape changed: %s", combined)
	}
	if !strings.Contains(combined, `"lesson_id"`) {
		t.Fatalf("summary receipt shape changed: %s", combined)
	}
	for _, key := range lesson543AnswerKeys {
		if strings.Contains(combined, `"`+key+`"`) {
			t.Fatalf("model result of continue/status/summary/close carries answer face %q: %s", key, combined)
		}
	}
}

// Disclosure test 3 — the HTTP /agent/invoke face keeps the receipt unchanged
// (card B: only the model exit changes); this pin documents that the HTTP
// face still carries the answer face (registered for the lead, fixed by a
// later card if needed). Existing lesson_context.latest_result and HTTP
// endpoint tests stay untouched and green in the suite.
func TestInvokeLessonHTTPFaceKeepsReceiptUnchanged(t *testing.T) {
	server, _, _ := lesson543Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach, false)
	resp, handled := server.invokeLessonTeaching(context.Background(), harness.InvokeRequest{
		Tool: "lesson.enter_quiz", Source: "http",
	})
	if !handled {
		t.Fatal("http-face lesson tool not intercepted")
	}
	encoded, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("http receipt marshal: %v", err)
	}
	if !strings.Contains(string(encoded), `"answer"`) {
		t.Fatalf("http face was redacted too (card B: HTTP receipt must stay unchanged): %s", encoded)
	}
}
