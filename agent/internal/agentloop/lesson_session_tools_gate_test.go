package agentloop

// LESSON-TOOLS-READONLY-GATE-1 (541) disclosure tests. Third-gate defect from
// the 535 re-verification (coord/runs/535-REALSTACK-2/run_20261128_201656):
// after 540 put lesson.* on the model face and the loop carried the lesson
// discipline + lesson_context, the CONSENT turn still failed — the model DID
// call lesson.enter_quiz / lesson.status, but the read-only observation guard
// blocked them (runtime state <tool_gate>{"blocked_tool":"lesson.enter_quiz",
// "reason":"read-only acoustic observation allows only CCB/mix observation
// and read/list/project-state tools…"}). The read-only state comes from
// messageLoopSemanticEntryReadOnly (a resume turn re-runs the semantic entry
// arbiter; a discussion route is read-only) or the observation-request
// heuristic — neither knows about lesson sessions.
//
// Fix: the request context's lesson_context.session_tools allowlist (written
// by the chat-side injection from the SAME phase-minimal derivation the
// Allowed tools face uses) passes the read-only guard; tools outside the list
// stay blocked; turns without lesson_context keep their verdicts byte-for-byte.
//
// On the pre-fix tree tests 1-2 FAIL and test 3 PASSES (it pins inertness).

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/planner"
)

// lessonGateLessonContext builds the bounded request-context payload with the
// session_tools allowlist ([]any shape — the shape a JSON round trip produces).
func lessonGateLessonContext(phase string, sessionTools []string) map[string]any {
	tools := make([]any, 0, len(sessionTools))
	for _, name := range sessionTools {
		tools = append(tools, name)
	}
	return map[string]any{
		contextruntime.LessonContextKey: map[string]any{
			"schema_version": contextruntime.LessonContextSchemaVersion,
			"card":           map[string]any{"id": "music-creation-unit2"},
			"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": phase},
			"session_tools":  tools,
		},
	}
}

// withSemanticEntryReadOnly arms the verified semantic-entry decision route
// (discussion ⇒ read-only barrier) — source 1: resume turns re-run the
// arbiter and a discussion route is read-only.
func withSemanticEntryReadOnly(ctx map[string]any) map[string]any {
	ctx["semantic_entry_verified"] = true
	ctx["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	return ctx
}

// lessonGateReadOnlyUserText triggers the observation-request heuristic
// (source 2: no semantic entry, messageLoopReadOnlyObservationRequest).
const lessonGateReadOnlyUserText = "只观察一下当前混音，不要修改。"

func lessonGateState(ctx map[string]any, userText string) *runState {
	return &runState{input: Input{Context: ctx, UserText: userText}}
}

func lessonGateIssue(state *runState, tool string) string {
	return messageLoopToolGuardIssue(state, planner.ToolCall{ID: "tc-541", Tool: tool}, false)
}

// Disclosure test 1 — teach phase (session_tools carries lesson.status +
// lesson.enter_quiz): both tools pass the read-only guard through BOTH
// read-only sources; track.add_audio and midi.create_clip stay blocked.
func TestLessonSessionToolsPassReadOnlyGateOnTeachPhase(t *testing.T) {
	for _, source := range []struct {
		label string
		ctx   func(map[string]any) map[string]any
		text  string
	}{
		{"semantic-entry-readonly", withSemanticEntryReadOnly, "好，我们做一道小测验吧。"},
		{"observation-heuristic", func(ctx map[string]any) map[string]any { return ctx }, lessonGateReadOnlyUserText},
	} {
		t.Run(source.label, func(t *testing.T) {
			ctx := source.ctx(lessonGateLessonContext("teach", []string{"lesson.status", "lesson.enter_quiz"}))
			state := lessonGateState(ctx, source.text)
			if !messageLoopMutationBarrierActive(state) {
				t.Fatalf("%s: fixture did not activate the read-only barrier", source.label)
			}
			for _, tool := range []string{"lesson.enter_quiz", "lesson.status"} {
				if issue := lessonGateIssue(state, tool); issue != "" {
					t.Fatalf("%s: %s still blocked by the read-only gate: %s", source.label, tool, issue)
				}
			}
			for _, tool := range []string{"track.add_audio", "midi.create_clip"} {
				issue := lessonGateIssue(state, tool)
				if issue == "" {
					t.Fatalf("%s: %s unexpectedly passed the read-only gate", source.label, tool)
				}
				if !strings.Contains(issue, "read-only acoustic observation") {
					t.Fatalf("%s: %s blocked with unexpected reason: %s", source.label, tool, issue)
				}
			}
		})
	}
}

// Disclosure test 2 — main phase (session_tools carries lesson.status +
// lesson.summary + lesson.continue): continue/summary pass; enter_quiz is
// NOT on the list and stays blocked (名单外照旧被拦).
func TestLessonSessionToolsPassReadOnlyGateOnMainPhase(t *testing.T) {
	for _, source := range []struct {
		label string
		ctx   func(map[string]any) map[string]any
		text  string
	}{
		{"semantic-entry-readonly", withSemanticEntryReadOnly, "好，我们做一道小测验吧。"},
		{"observation-heuristic", func(ctx map[string]any) map[string]any { return ctx }, lessonGateReadOnlyUserText},
	} {
		t.Run(source.label, func(t *testing.T) {
			ctx := source.ctx(lessonGateLessonContext("main", []string{"lesson.status", "lesson.summary", "lesson.continue"}))
			state := lessonGateState(ctx, source.text)
			if !messageLoopMutationBarrierActive(state) {
				t.Fatalf("%s: fixture did not activate the read-only barrier", source.label)
			}
			for _, tool := range []string{"lesson.continue", "lesson.summary"} {
				if issue := lessonGateIssue(state, tool); issue != "" {
					t.Fatalf("%s: %s still blocked by the read-only gate: %s", source.label, tool, issue)
				}
			}
			if issue := lessonGateIssue(state, "lesson.enter_quiz"); issue == "" {
				t.Fatalf("%s: lesson.enter_quiz passed although it is not on session_tools", source.label)
			}
		})
	}
}

// Disclosure test 3 — no lesson_context (or lesson_context without
// session_tools): every verdict is byte-identical to the pre-fix baseline
// messageLoopReadOnlyGuardIssue verdict for the same call (inertness pin).
func TestLessonGateVerdictsUnchangedWithoutLessonContext(t *testing.T) {
	probes := []string{"lesson.enter_quiz", "lesson.status", "lesson.continue", "track.add_audio", "midi.create_clip", "mix.observe"}
	for _, source := range []struct {
		label string
		ctx   func(map[string]any) map[string]any
		text  string
	}{
		{"semantic-entry-readonly", withSemanticEntryReadOnly, "好，我们做一道小测验吧。"},
		{"observation-heuristic", func(ctx map[string]any) map[string]any { return ctx }, lessonGateReadOnlyUserText},
	} {
		t.Run(source.label, func(t *testing.T) {
			for _, label := range []string{"no-lesson-context", "lesson-context-without-session-tools"} {
				var ctx map[string]any
				switch label {
				case "no-lesson-context":
					ctx = source.ctx(map[string]any{})
				case "lesson-context-without-session-tools":
					raw := lessonGateLessonContext("teach", nil)
					payload := raw[contextruntime.LessonContextKey].(map[string]any)
					delete(payload, "session_tools")
					ctx = source.ctx(raw)
				}
				state := lessonGateState(ctx, source.text)
				if !messageLoopMutationBarrierActive(state) {
					t.Fatalf("%s/%s: fixture did not activate the read-only barrier", source.label, label)
				}
				for _, tool := range probes {
					call := planner.ToolCall{ID: "tc-541-baseline", Tool: tool}
					want := messageLoopReadOnlyGuardIssue(call)
					if got := lessonGateIssue(state, tool); got != want {
						t.Fatalf("%s/%s: %s verdict diverged from baseline\ngot:  %q\nwant: %q", source.label, label, tool, got, want)
					}
				}
			}
		})
	}
}
