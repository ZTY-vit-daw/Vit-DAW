package contextruntime

// LESSON-CONTEXT-PROJECTION-1 (542) disclosure tests. 535 re-verification
// round 2 evidence (coord/runs/535-REALSTACK-3/agent_prompt_render.jsonl, 22
// rows): the MODEL-facing lesson_context was only {assets, card{id,title},
// node{id}, schema_version, truncated} — the chat-side builder wrote
// node.kind/phase, teach{points,text,listening_focus,common_mistakes,
// check_question} and latest_result, but projectLessonContext dropped them,
// so the discipline section's "teach from the injected material, guide by the
// receipt's hint items" had no data to work with. Fix A widens the bounded
// projection (additive optional keys on the same schema); session_tools stays
// out of the model face (it is the read-only gate's allowlist source, not
// model-visible content). On the pre-fix tree tests 1-2 FAIL and tests 3-4
// PASS (they pin the invariants the fix must not break).

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// lesson542Payload builds a raw request-context lesson payload with the given
// overrides.
func lesson542Payload(base map[string]any) map[string]any {
	out := map[string]any{
		LessonContextKey: map[string]any{
			"schema_version": LessonContextSchemaVersion,
			"card":           map[string]any{"id": "unit2", "title": "旋律写作（模拟课·教材第二单元）"},
			"node":           map[string]any{"id": "s1"},
		},
	}
	for key, value := range base {
		out[LessonContextKey].(map[string]any)[key] = value
	}
	return out
}

// Disclosure test 2 — bounded: oversized teach.text / points /
// common_mistakes / latest_result reasons are cut AT THE PROJECTION with
// truncated=true; answer-like and bank-text keys never reach the snapshot;
// session_tools stays out.
func TestLessonContextProjectionBoundsTeachAndLatestResult(t *testing.T) {
	longText := strings.Repeat("长", 2000)
	points := make([]any, 0, 12)
	for i := 0; i < 12; i++ {
		points = append(points, strings.Repeat("点", 300))
	}
	mistakes := make([]any, 0, 10)
	for i := 0; i < 10; i++ {
		mistakes = append(mistakes, strings.Repeat("错", 300))
	}
	reasons := make([]any, 0, 5)
	for i := 0; i < 5; i++ {
		reasons = append(reasons, strings.Repeat("理", 300))
	}
	snap := Build(Input{Context: lesson542Payload(map[string]any{
		"node": map[string]any{"id": "s1", "kind": "knowledge", "phase": "main"},
		"teach": map[string]any{
			"points":          points,
			"text":            longText,
			"listening_focus": strings.Repeat("听", 400),
			"common_mistakes": mistakes,
			"check_question":  "你听到几次重复？",
			// 未知键不得借道进快照
			"answer": "B",
		},
		"latest_result": map[string]any{
			"outcome": "attempt_wrong", "hint": true,
			"verdict": "评语", "pass": false,
			"reasons": reasons,
			"student_choice": "proceed",
			"attempt": 1, "at": "2026-11-28T20:00:00Z",
			"last_attempt_wrong": true, "wrong_at": "2026-11-28T20:00:00Z", "wrong_attempt": 1,
			// 正确答案面与题库原文不得进快照
			"answer": "B", "question_text": "题库原文",
			"main_question_id": "k-main",
		},
		"session_tools": []any{"lesson.status", "lesson.enter_quiz"},
	})}, fixedOptions())
	lc := snap.LessonContext
	if lc == nil {
		t.Fatal("lesson payload projected to nil")
	}
	node, _ := lc["node"].(map[string]any)
	if node["kind"] != "knowledge" || node["phase"] != "main" {
		t.Fatalf("node.kind/phase not projected: %+v", node)
	}
	teach, _ := lc["teach"].(map[string]any)
	if teach == nil {
		t.Fatal("teach not projected")
	}
	if text, _ := teach["text"].(string); utf8.RuneCountInString(text) > LessonContextTeachTextMaxRunes {
		t.Fatalf("teach.text = %d runes, want ≤%d", utf8.RuneCountInString(text), LessonContextTeachTextMaxRunes)
	}
	teachPoints, _ := teach["points"].([]string)
	if len(teachPoints) != LessonContextTeachListMaxItems {
		t.Fatalf("teach.points = %d items, want ≤%d", len(teachPoints), LessonContextTeachListMaxItems)
	}
	for _, point := range teachPoints {
		if utf8.RuneCountInString(point) > LessonContextTeachLineMaxRunes {
			t.Fatalf("teach point %d runes > %d", utf8.RuneCountInString(point), LessonContextTeachLineMaxRunes)
		}
	}
	teachMistakes, _ := teach["common_mistakes"].([]string)
	if len(teachMistakes) > LessonContextTeachListMaxItems {
		t.Fatalf("teach.common_mistakes = %d items, want ≤%d", len(teachMistakes), LessonContextTeachListMaxItems)
	}
	if _, ok := teach["listening_focus"]; !ok {
		t.Fatal("teach.listening_focus missing")
	}
	if _, ok := teach["check_question"]; !ok {
		t.Fatal("teach.check_question missing")
	}
	if _, ok := teach["answer"]; ok {
		t.Fatal("teach.answer leaked into the snapshot")
	}
	latest, _ := lc["latest_result"].(map[string]any)
	if latest == nil {
		t.Fatal("latest_result not projected")
	}
	if latest["outcome"] != "attempt_wrong" || latest["hint"] != true {
		t.Fatalf("latest_result outcome/hint = %+v", latest)
	}
	latestReasons, _ := latest["reasons"].([]string)
	if len(latestReasons) != LessonContextLatestReasonsMax {
		t.Fatalf("latest_result.reasons = %d items, want ≤%d", len(latestReasons), LessonContextLatestReasonsMax)
	}
	for _, reason := range latestReasons {
		if utf8.RuneCountInString(reason) > LessonContextLatestTextMaxRunes {
			t.Fatalf("reason %d runes > %d", utf8.RuneCountInString(reason), LessonContextLatestTextMaxRunes)
		}
	}
	for _, forbidden := range []string{"answer", "question_text", "main_question_id", "session_tools"} {
		if _, ok := latest[forbidden]; ok {
			t.Fatalf("latest_result leaked forbidden key %q", forbidden)
		}
	}
	if lc["truncated"] != true {
		t.Fatal("projection-bound cuts did not set truncated=true")
	}
	// Whole-snapshot leak check: bank text and session tools never appear.
	encoded, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("snapshot marshal: %v", err)
	}
	for _, forbidden := range []string{"题库原文", "session_tools"} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("snapshot leaked %q", forbidden)
		}
	}
}

// Disclosure test 3 — no lesson_context: the snapshot carries no lesson bytes
// at all (byte-stability face of fix C).
func TestSnapshotWithoutLessonContextHasNoLessonBytes(t *testing.T) {
	snap := Build(Input{Context: map[string]any{"project_path": "plain.vit", "conversation_id": "conv"}}, fixedOptions())
	if snap.LessonContext != nil {
		t.Fatalf("lesson context present without key: %+v", snap.LessonContext)
	}
	encoded, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("snapshot marshal: %v", err)
	}
	if strings.Contains(string(encoded), "lesson_context") {
		t.Fatal("snapshot without lesson payload contains lesson_context bytes")
	}
}

// Disclosure test 4 — an old-shape lesson payload (pre-542 producer) round
// trips without gaining any new key: additive-optional means absent in ⇒
// absent out.
func TestLessonContextOldPayloadRoundTripGainsNoNewKeys(t *testing.T) {
	snap := Build(Input{Context: lesson542Payload(map[string]any{
		"node":          map[string]any{"id": "s1", "title": "知识点1", "goal": "听出重复段"},
		"assets":        []any{map[string]any{"id": "pitch-repeat-v2", "kind": "score"}},
		"selected_clip": map[string]any{"clip_id": "clip-1", "track_id": "track-1"},
		"allowed":       []any{"clip.gain.set"},
	})}, fixedOptions())
	lc := snap.LessonContext
	if lc == nil {
		t.Fatal("old lesson payload projected to nil")
	}
	for _, key := range []string{"schema_version", "card", "node", "assets", "selected_clip", "allowed", "truncated"} {
		if _, ok := lc[key]; !ok {
			t.Fatalf("old key %q lost in round trip", key)
		}
	}
	for _, added := range []string{"teach", "latest_result", "session_tools"} {
		if _, ok := lc[added]; ok {
			t.Fatalf("old payload gained new key %q (additive-optional violated)", added)
		}
	}
	node, _ := lc["node"].(map[string]any)
	for _, added := range []string{"kind", "phase"} {
		if _, ok := node[added]; ok {
			t.Fatalf("old node gained %q", added)
		}
	}
	if len(lc) != 7 {
		t.Fatalf("old payload round trip key set changed: %d keys (%+v)", len(lc), lc)
	}
}
