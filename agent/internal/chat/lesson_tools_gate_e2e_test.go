package chat

// LESSON-TOOLS-READONLY-GATE-1 (541) disclosure test 4 — real-assembly
// forensics through the product entry. Replays the 535 re-verification
// consent shape: resume continuation whose merged text carries 旋律 (midi
// pack), fake LLM answers the semantic entry arbiter with a discussion route
// (⇒ read-only barrier active on the turn) and then emits a lesson.enter_quiz
// tool call. Pre-fix the read-only guard blocked the call (<tool_gate> fed
// back, engine never advanced — run_20261128_201656 run_2 evidence); post-fix
// the call passes the gate, reaches the WIRE-1 lesson interception, and the
// engine advances teach → main.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"encoding/json"

	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/llm"
)

// stubLLMFunc maps one LLM request body to the reply content.
type stubLLMFunc func(body string) string

// lessonWire2ScriptedLLM wraps a body→content script in the httptest shape
// the 540 device uses (semantic entry arbiter / ordinary model turns alike).
func lessonWire2ScriptedLLM(t *testing.T, script stubLLMFunc) (*httptest.Server, *llm.Client) {
	t.Helper()
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		content := script(string(body))
		encoded, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	}))
	t.Cleanup(model.Close)
	return model, &llm.Client{HTTPClient: model.Client()}
}

// lessonGateConsentStubLLM scripts the consent round: the arbiter gets a
// discussion decision, the first model turn emits the lesson.enter_quiz call,
// and every later turn settles with a final reply.
func lessonGateConsentStubLLM(t *testing.T) stubLLMFunc {
	t.Helper()
	calls := 0
	return func(body string) string {
		if strings.Contains(body, "semantic entry arbiter") {
			return `{"schema_version":"semantic_entry_decision.v1","route":"discussion","target_scope":"none","control_mode":"none","user_authorization":"none","confidence":0.9,"reason":"lesson discussion turn"}`
		}
		calls++
		if calls == 1 {
			return `{"final":false,"reply":"好的，进入小测验。","tool_calls":[{"tool":"lesson.enter_quiz","args":{},"reason":"student consented to the quiz"}]}`
		}
		return `{"final":true,"reply":"题目已经发出，请作答。","tool_calls":[]}`
	}
}

func TestConsentTurnLessonEnterQuizPassesReadOnlyGateOnResumeBranch(t *testing.T) {
	model, client := lessonWire2ScriptedLLM(t, lessonGateConsentStubLLM(t))
	server, _, projectPath, projectUUID := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
	server.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	lessonWire2SeedContinuation(t, server, "conv-541-consent", "goal-541-consent", "run-541-consent", lessonWire2MelodyText)
	// The persisted continuation carries the previous turn's verified semantic
	// entry decision (route=discussion ⇒ messageLoopSemanticEntryReadOnly arms
	// the read-only barrier on this resume turn — the 535 consent-round face;
	// trusted server-side state, not passable via the HTTP request context).
	server.mu.Lock()
	cont := server.goalContinuations["goal-541-consent"]
	cont.Context["semantic_entry_verified"] = true
	cont.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	server.goalContinuations["goal-541-consent"] = cont
	server.mu.Unlock()

	resp, handled := server.runAgentLoopChat(context.Background(), "conv-541-consent", ChatRequest{
		ConversationID: "conv-541-consent", Message: lessonWire2ConsentText,
		Context: map[string]any{"conversation_id": "conv-541-consent"},
	}, cfg)
	if !handled {
		t.Fatal("consent resume turn was not handled")
	}
	if resp.Error != "" {
		t.Fatalf("consent resume turn returned error: %s (reply=%q)", resp.Error, resp.Reply)
	}
	// The executed kernel reply face: the lesson interception must have run
	// (pre-fix the guard blocked the call before execution).
	if len(resp.ExecutedKernelReply) == 0 {
		t.Fatalf("lesson.enter_quiz never executed (read-only gate or admission blocked it); reply=%q", resp.Reply)
	}
	// Definitive observable: the engine advanced teach → main through the
	// Continue call inside invokeLessonTeaching.
	state, err := server.lessonRun.State(projectPath, projectUUID)
	if err != nil || state == nil || !state.Exists || state.State == nil {
		t.Fatalf("lesson state read failed: %+v err=%v", state, err)
	}
	for _, step := range state.State.Steps {
		if step.StepID == "s1" && step.Phase != lessonrun.PhaseMain {
			// The <tool_gate> feedback face the 535 run_2 consent round showed.
			t.Fatalf("engine did not advance teach→main; s1 phase=%q (535 run_2 defect face: lesson.enter_quiz blocked by the read-only gate); artifacts dir=%s",
				step.Phase, filepath.ToSlash(filepath.Dir(projectPath)))
		}
	}
	if strings.Contains(resp.Reply, "tool_gate") {
		t.Fatalf("consent reply echoed the tool gate: %q", resp.Reply)
	}
}
