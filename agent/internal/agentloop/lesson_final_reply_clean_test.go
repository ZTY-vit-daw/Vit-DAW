package agentloop

// LESSON-DISCIPLINE-REVISION-1 (546 A) disclosure tests. 535 re-verify
// round 4: every lesson reply ended with "本次是只读观察，未生成待执行候选，
// 也没有修改工程。" — the read-only observation footnote (mix-scene rhetoric)
// appended by messageLoopReadOnlyFinalReply whenever the mutation barrier is
// active (lesson continuation turns carry the verified discussion decision,
// so the barrier is always on). Fix A: on an active lesson session turn the
// whole mix-rhetoric final-reply post-processing (read-only footnote,
// pending treatment/tick rewrites, execution-question stripping) is skipped —
// the teaching reply is delivered as the discipline section intends. The
// read-only barrier's in-memory pending cleanup still applies. Non-lesson
// turns keep the byte-identical baseline.
//
// On the pre-fix tree TestLessonTurnFinalReplySkipsReadOnlyFootnote FAILS;
// the non-lesson pin PASSES both sides.

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
)

func lesson546State(withLesson bool, userText string) *runState {
	ctx := map[string]any{}
	if withLesson {
		ctx[contextruntime.LessonContextKey] = map[string]any{
			"schema_version": contextruntime.LessonContextSchemaVersion,
			"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": "main"},
		}
	}
	return &runState{input: Input{UserText: userText, Context: ctx}}
}

// Disclosure test — lesson turn + active read-only barrier: the reply passes
// through verbatim, no footnote, no rhetorical rewriting.
func TestLessonTurnFinalReplySkipsReadOnlyFootnote(t *testing.T) {
	state := lesson546State(true, "好，我们做一道小测验吧。")
	state.input.Context["semantic_entry_verified"] = true
	state.input.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	reply := "这次先听重复段：同一段节奏出现两遍，第二遍结尾往上走了。你可以再听一遍开头四个音的高度关系。"
	got := messageLoopMixObservationFinalReply(state, reply)
	if got != reply {
		t.Fatalf("lesson reply was rewritten by mix post-processing (535-REALSTACK-5 footnote face): %q", got)
	}
	if strings.Contains(got, "本次是只读观察") || strings.Contains(got, "只读") {
		t.Fatalf("lesson reply still carries the read-only footnote: %q", got)
	}
	if strings.Contains(got, "未生成待执行候选") {
		t.Fatalf("lesson reply carries pending-candidate rhetoric: %q", got)
	}
}

// Pin — a NON-lesson turn with the same barrier keeps the byte-identical
// baseline: the read-only footnote is appended after the reply.
func TestNonLessonFinalReplyKeepsReadOnlyFootnote(t *testing.T) {
	state := lesson546State(false, "只观察一下当前混音，不要修改。")
	reply := "混音观察完成：整体电平分布均匀，无待执行候选。"
	got := messageLoopMixObservationFinalReply(state, reply)
	if !strings.Contains(got, reply) {
		t.Fatalf("non-lesson final reply lost its body: %q", got)
	}
	if !strings.Contains(got, "本次是只读观察") {
		t.Fatalf("non-lesson read-only footnote missing (byte-stability broken): %q", got)
	}
	if !strings.Contains(got, "也没有修改工程。") {
		t.Fatalf("non-lesson read-only footnote tail missing: %q", got)
	}
}

// Pin — the lesson exemption keeps the read-only barrier's in-memory pending
// cleanup (mutation-barrier semantics are state hygiene, not reply text).
func TestLessonTurnBarrierCleanupStillApplies(t *testing.T) {
	state := lesson546State(true, "好，我们做一道小测验吧。")
	state.input.Context["semantic_entry_verified"] = true
	state.input.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"target_scope": "none", "control_mode": "none", "user_authorization": "none",
		"confidence": 0.9, "reason": "lesson discussion turn",
	}
	state.executionMemory.PendingMixTreatment = &MixTreatmentPending{}
	state.executionMemory.PendingMixTickCandidate = &PendingMixTickCandidate{}
	_ = messageLoopMixObservationFinalReply(state, "讲到这里。")
	if state.executionMemory.PendingMixTreatment != nil || state.executionMemory.PendingMixTickCandidate != nil {
		t.Fatal("lesson turn skipped the read-only barrier's pending cleanup (state hygiene regression)")
	}
}
