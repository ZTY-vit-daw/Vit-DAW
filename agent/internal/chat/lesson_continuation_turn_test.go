package chat

// LESSON-CONTINUATION-TURN-1 (547) disclosure tests. 544 Q2 + 535 re-verify
// round 4 run 1: the resume branch merges the original goal text with the
// new student message (agentLoopContinuationUserText: original +
// "\n\nUser clarification: " + current), so the semantic entry, the
// capability face AND the final gate all judge the STALE merged text. The
// student saying "我刚才试了一下，好像答错了，你能提示我一下吗？" after a
// wrong answer was classified as a clarification of the earlier request and
// answered with track-direction questioning (turn_04_feedback_wrong.json).
// Fix A1 (lesson_context present): the lesson session's continuation turn
// sets cont.UserText to the CURRENT student message (Summary untouched);
// non-lesson turns keep the merged text byte-for-byte.
//
// 零栈：真实 lessonrun 引擎 + t.TempDir() 夹具 + httptest 假 LLM +
// VIT_AGENT_PROMPT_RENDER_PATH 钩子取模型面向快照。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/shadow"
)

// Disclosure test 1 (pin) — the non-lesson merge keeps its exact shape.
func TestContinuationUserTextMergeShapeUnchanged(t *testing.T) {
	cont := agentloop.Continuation{
		Summary:  "所以写旋律之前，我要先想好句子怎么走，对吗？",
		UserText: "所以写旋律之前，我要先想好句子怎么走，对吗？",
	}
	if got := agentLoopContinuationUserText(cont, "我刚才试了一下，好像答错了，你能提示我一下吗？"); got != "所以写旋律之前，我要先想好句子怎么走，对吗？\n\nUser clarification: 我刚才试了一下，好像答错了，你能提示我一下吗？" {
		t.Fatalf("non-lesson merge shape changed: %q", got)
	}
	if got := agentLoopContinuationUserText(cont, "所以写旋律之前，我要先想好句子怎么走，对吗？"); got != "所以写旋律之前，我要先想好句子怎么走，对吗？" {
		t.Fatalf("same-text shortcut changed: %q", got)
	}
}

// Disclosure test 2 (RED leg) — the 535 round-4 run-1 defect face: lesson
// continuation turn with the current "答错了，提示我一下" message. The
// model-facing snapshot's user_text must be the CURRENT message (no merged
// "User clarification:" face), so the semantic entry / capability face /
// final gate all judge the current sentence.
func TestLessonContinuationTurnJudgesCurrentStudentMessage(t *testing.T) {
	dir := t.TempDir()
	renderPath := filepath.Join(dir, "prompt_render.jsonl")
	t.Setenv("VIT_AGENT_PROMPT_RENDER_PATH", renderPath)
	model, client := lessonWire2StubLLM(t)

	server, _, _, _ := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseMain)
	server.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	lessonWire2SeedContinuation(t, server, "conv-547-hint", "goal-547-hint", "run-547-hint",
		"所以写旋律之前，我要先想好句子怎么走，对吗？")
	// The 535-round-4 runtime face: the parked continuation carries the
	// verified discussion decision (read-only barrier active on this turn).
	server.mu.Lock()
	cont := server.goalContinuations["goal-547-hint"]
	cont.Context["semantic_entry_verified"] = true
	cont.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	server.goalContinuations["goal-547-hint"] = cont
	server.mu.Unlock()

	current := "我刚才试了一下，好像答错了，你能提示我一下吗？"
	resp, handled := server.runAgentLoopChat(context.Background(), "conv-547-hint", ChatRequest{
		ConversationID: "conv-547-hint", Message: current,
		Context: map[string]any{"conversation_id": "conv-547-hint"},
	}, cfg)
	if !handled {
		t.Fatal("hint resume turn was not handled")
	}
	if resp.Error != "" {
		t.Fatalf("hint resume turn returned error: %s (reply=%q)", resp.Error, resp.Reply)
	}

	rows := lessonWire2ReadRenderRows(t, renderPath)
	found := false
	for _, row := range rows {
		if row.Tag != "message_loop_system" {
			continue
		}
		var snapshot struct {
			UserText string `json:"user_text"`
		}
		if err := json.Unmarshal([]byte(row.ModelSnapshot), &snapshot); err != nil {
			t.Fatalf("snapshot unmarshal: %v", err)
		}
		if snapshot.UserText == "" {
			continue
		}
		found = true
		if snapshot.UserText != current {
			t.Fatalf("lesson continuation turn judged the merged text (544 Q2 defect face): user_text=%q", snapshot.UserText)
		}
	}
	if !found {
		t.Fatalf("no ordinary-path render row carried a user_text face (rows=%d)", len(rows))
	}
	// The merged marker must not appear in ANY model-visible snapshot.
	for _, row := range rows {
		if strings.Contains(row.ModelSnapshot, "User clarification:") {
			t.Fatalf("model-visible snapshot still carries the merged clarification face: %s", row.ModelSnapshot)
		}
	}
}

// Pin — a NON-lesson continuation turn keeps the merged user_text face
// byte-for-byte.
func TestNonLessonContinuationTurnKeepsMergedUserText(t *testing.T) {
	dir := t.TempDir()
	renderPath := filepath.Join(dir, "prompt_render_plain.jsonl")
	t.Setenv("VIT_AGENT_PROMPT_RENDER_PATH", renderPath)
	model, client := lessonWire2StubLLM(t)

	root := t.TempDir()
	projectPath := filepath.Join(root, "plain.vit")
	if err := os.WriteFile(projectPath, []byte("fixture-project"), 0o644); err != nil {
		t.Fatalf("写工程夹具: %v", err)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "project_path": projectPath, "project_uuid": "vitproj_plain_547"})
	server := New(nil, project, nil)
	server.llm = client

	original := "所以写旋律之前，我要先想好句子怎么走，对吗？"
	lessonWire2SeedContinuation(t, server, "conv-547-plain", "goal-547-plain", "run-547-plain", original)

	current := "我刚才试了一下，好像答错了，你能提示我一下吗？"
	resp, handled := server.runAgentLoopChat(context.Background(), "conv-547-plain", ChatRequest{
		ConversationID: "conv-547-plain", Message: current,
		Context: map[string]any{"conversation_id": "conv-547-plain"},
	}, config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"})
	if !handled {
		t.Fatal("plain resume turn was not handled")
	}
	if resp.Error != "" {
		t.Fatalf("plain resume turn returned error: %s", resp.Error)
	}

	rows := lessonWire2ReadRenderRows(t, renderPath)
	found := false
	for _, row := range rows {
		if row.Tag != "message_loop_system" {
			continue
		}
		var snapshot struct {
			UserText string `json:"user_text"`
		}
		if err := json.Unmarshal([]byte(row.ModelSnapshot), &snapshot); err != nil {
			t.Fatalf("snapshot unmarshal: %v", err)
		}
		if snapshot.UserText == "" {
			continue
		}
		found = true
		want := original + "\n\nUser clarification: " + current
		if snapshot.UserText != want {
			t.Fatalf("non-lesson merged user_text changed: %q want %q", snapshot.UserText, want)
		}
	}
	if !found {
		t.Fatalf("no ordinary-path render row carried a user_text face (rows=%d)", len(rows))
	}
}

// Disclosure test 3 (535 consent regression pin) — a consent message on the
// lesson resume branch still drives lesson.enter_quiz through the read-only
// gate to the engine (teach → main).
func TestLessonConsentResumeTurnStillCallsEnterQuiz(t *testing.T) {
	model, client := lessonWire2ScriptedLLM(t, lessonGateConsentStubLLM(t))
	server, _, projectPath, projectUUID := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseTeach)
	server.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	lessonWire2SeedContinuation(t, server, "conv-547-consent", "goal-547-consent", "run-547-consent",
		"所以写旋律之前，我要先想好句子怎么走，对吗？")
	server.mu.Lock()
	cont := server.goalContinuations["goal-547-consent"]
	cont.Context["semantic_entry_verified"] = true
	cont.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	server.goalContinuations["goal-547-consent"] = cont
	server.mu.Unlock()

	resp, handled := server.runAgentLoopChat(context.Background(), "conv-547-consent", ChatRequest{
		ConversationID: "conv-547-consent", Message: "好，我们做一道小测验吧。",
		Context: map[string]any{"conversation_id": "conv-547-consent"},
	}, cfg)
	if !handled {
		t.Fatal("consent resume turn was not handled")
	}
	if resp.Error != "" {
		t.Fatalf("consent resume turn returned error: %s (reply=%q)", resp.Error, resp.Reply)
	}
	if len(resp.ExecutedKernelReply) == 0 {
		t.Fatalf("lesson.enter_quiz never executed on the consent resume turn; reply=%q", resp.Reply)
	}
	state, err := server.lessonRun.State(projectPath, projectUUID)
	if err != nil || state == nil || !state.Exists || state.State == nil {
		t.Fatalf("lesson state read failed: %+v err=%v", state, err)
	}
	for _, step := range state.State.Steps {
		if step.StepID == "s1" && step.Phase != lessonrun.PhaseMain {
			t.Fatalf("engine did not advance teach→main on the consent resume turn; s1 phase=%q", step.Phase)
		}
	}
}
