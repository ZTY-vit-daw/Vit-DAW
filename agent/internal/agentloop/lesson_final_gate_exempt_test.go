package agentloop

// LESSON-FINAL-GATE-EXEMPT-1 (545) disclosure tests — A2 leg. 544 forensics
// Q1: messageLoopFinalIssue's MIDI branch reads state.input.UserText; a
// lesson session's first free-chat sentence contains 旋律 + 写, so the premise
// is permanently true; UserText only APPENDS within a goal (every
// continuation slice inherits it), and every final:true passes the gate,
// gets a <final_gate> message fed back, and the model re-answers until the
// slice budget dies → placeholder reply. Fix A2: when the request context
// carries the lesson session payload, the MIDI premise branch is skipped (the
// mix.observe branch and media/compressor branches stay). Non-lesson turns
// keep byte-identical verdicts.
//
// On the pre-fix tree the lesson-turn assertions FAIL; the non-lesson pin
// PASSES both sides.

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
)

// lessonFinalGateState builds a runState whose UserText is the inherited
// 535 continuation text (first free-chat sentence carries 旋律 + 写) with an
// empty execution record (zero write tools ran).
func lessonFinalGateState(requestContext map[string]any) *runState {
	userText := "所以写旋律之前，我要先想好句子怎么走，对吗？\n\nUser clarification: 好，我们做一道小测验吧。"
	return &runState{input: Input{UserText: userText, Context: requestContext}}
}

func lessonFinalGateContext(withLesson bool) map[string]any {
	ctx := map[string]any{}
	if withLesson {
		ctx[contextruntime.LessonContextKey] = map[string]any{
			"schema_version": contextruntime.LessonContextSchemaVersion,
			"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": "main"},
		}
	}
	return ctx
}

// Disclosure test 1 — lesson session turn + inherited 旋律…写 UserText +
// zero write tools → final passes (no issue). Without lesson_context the
// verdict stays exactly the pre-fix MIDI premise issue (byte-identical gate).
func TestLessonSessionTurnSkipsMIDIFinalGatePremise(t *testing.T) {
	lessonState := lessonFinalGateState(lessonFinalGateContext(true))
	if issue := messageLoopFinalIssue(lessonState); issue != "" {
		t.Fatalf("lesson session turn still gated by the MIDI premise (544 Q1 defect face): %s", issue)
	}

	plainState := lessonFinalGateState(lessonFinalGateContext(false))
	issue := messageLoopFinalIssue(plainState)
	if issue == "" {
		t.Fatal("non-lesson MIDI premise unexpectedly exempted (byte-stability broken)")
	}
	if !strings.Contains(issue, "the user asked to write MIDI notes") {
		t.Fatalf("non-lesson gate verdict changed: %s", issue)
	}
}

// Disclosure test 2 — the 535 continuation shape (each continuation slice
// inherits the goal's UserText) produces no final_gate issue on lesson turns.
func TestLessonContinuationShapeNoFinalGateIssue(t *testing.T) {
	// The consent round resumed free_2's goal: merged text inherits the
	// melody sentence; the slice re-answered final:true and died on the gate.
	state := lessonFinalGateState(lessonFinalGateContext(true))
	state.input.Context["semantic_entry_verified"] = true
	state.input.Context["semantic_entry_decision"] = map[string]any{
		"schema_version": "semantic_entry_decision.v1", "route": "discussion",
		"user_authorization": "none", "reason": "lesson discussion turn",
	}
	if issue := messageLoopFinalIssue(state); issue != "" {
		t.Fatalf("535 consent shape still produces a final_gate issue: %s", issue)
	}
	// The read-only mix.observe branch must REMAIN active on lesson turns
	// (card A2: only the MIDI branch is exempt).
	observeState := lessonFinalGateState(lessonFinalGateContext(true))
	observeState.input.UserText = "只观察一下当前混音，不要修改。"
	if issue := messageLoopFinalIssue(observeState); issue == "" {
		t.Fatal("lesson turn lost the mix.observe final gate (card A2 requires keeping it)")
	}
}
