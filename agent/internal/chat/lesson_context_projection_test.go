package chat

// LESSON-CONTEXT-PROJECTION-1 (542) disclosure test 1 — real assembly: a
// lesson project in the MAIN phase with a wrong-answer record, injected via
// the product entry seam (injectLessonTeachingContext), must reach the
// MODEL-facing snapshot with teach.text present, node.phase=main and a
// latest_result carrying the outcome + hint faces. Round-2 evidence
// (coord/runs/535-REALSTACK-3/agent_prompt_render.jsonl): the snapshot only
// carried {assets, card, node:{id}, schema_version, truncated}, so the model
// re-asked the student for the audition options instead of guiding by the
// receipt. 零栈：真实 lessonrun 引擎 + t.TempDir() 会话/绑定/文档夹具。

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
)

// lesson542TeachDoc is a minimal valid vit.lesson_document.v0 fixture with a
// teach block on s1 (the step under test).
func lesson542TeachDoc(t *testing.T, path string) {
	t.Helper()
	doc := `schema_version: vit.lesson_document.v0
id: unit2-projection-fixture
revision: 1
title: 旋律写作（模拟课·教材第二单元）
lesson_id: music-creation-unit2
course:
  steps:
    - id: s0
      title: 开场
    - id: s1
      kind: knowledge
      title: 知识点1
      teach:
        points:
          - 先听整句旋律，注意它重复了两遍
          - 再对比重复段与变化段的结尾走向
        text: 旋律的重复是记忆的抓手：同一段节奏和音高走向反复出现，听感上就顺了。听的时候先抓重复段，再对比变化段结尾的不同。
        listening_focus: 重复段的第二个音是否比第一个高
        common_mistakes:
          - 把重复听成完全一样而忽略结尾的上行
        check_question: 这段旋律里你听到几次重复？
`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatalf("写讲稿文档夹具: %v", err)
	}
}

// Disclosure test 1 — main phase + wrong-answer record: the model-facing
// snapshot carries teach.text, node.phase=main and latest_result{outcome,
// hint}; session_tools never reaches the model face.
func TestModelFacingLessonContextCarriesTeachAndLatestResultOnMainPhase(t *testing.T) {
	server, _, projectPath, projectUUID := lessonWire2Fixture(t, lessonrun.KindKnowledge, lessonrun.PhaseMain)
	agentRoot, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 根: %v", err)
	}
	// A real teach document at the binding's recorded path (the shared fixture
	// writes the binding with root/lesson.md).
	lesson542TeachDoc(t, filepath.Join(filepath.Dir(projectPath), "lesson.md"))
	// Wrong-answer face: one submission, attempt_wrong + hint_shown events,
	// node not done (objective wrong but record.Result still empty).
	state := &lessonrun.SessionState{
		LessonID:    lessonrun.LessonIDUnit2,
		ProjectUUID: projectUUID,
		Steps: []lessonrun.StepState{
			{StepID: "s0", Kind: lessonrun.KindOpening, State: lessonrun.StepDone, Result: lessonrun.ResultPassed},
			{StepID: "s1", Kind: lessonrun.KindKnowledge, State: lessonrun.StepActive, Phase: lessonrun.PhaseMain},
		},
		Records: []lessonrun.QuestionRecord{{
			StepID: "s1", Kind: lessonrun.KindKnowledge, CycleAttempt: 1, SubmissionCount: 1,
			UpdatedAt: "2026-11-28T20:00:00Z",
		}},
		Events: []lessonrun.LessonEvent{
			{Seq: 1, Kind: lessonrun.EventNodeEntered, StepID: "s1", At: "2026-11-28T19:00:00Z", Detail: map[string]any{"phase": lessonrun.PhaseMain}},
			{Seq: 2, Kind: lessonrun.EventQuestionPresented, StepID: "s1", At: "2026-11-28T19:00:01Z", Detail: map[string]any{"variant": "main"}},
			{Seq: 3, Kind: lessonrun.EventAttemptWrong, StepID: "s1", At: "2026-11-28T20:00:00Z", Detail: map[string]any{"attempt": 1, "phase": lessonrun.PhaseMain}},
			{Seq: 4, Kind: lessonrun.EventHintShown, StepID: "s1", At: "2026-11-28T20:00:01Z", Detail: map[string]any{"attempt": 1}},
		},
	}
	if err := lessonrun.SaveSession(agentRoot, state); err != nil {
		t.Fatalf("落盘作答记录夹具: %v", err)
	}

	requestContext := map[string]any{}
	server.injectLessonTeachingContext(context.Background(), requestContext)
	snap := contextruntime.Build(contextruntime.Input{Context: requestContext}, contextruntime.Options{SkipPluginSemanticLoad: true})
	lc := snap.LessonContext
	if lc == nil {
		t.Fatal("model-facing snapshot lost lesson_context entirely")
	}
	node, _ := lc["node"].(map[string]any)
	if node["phase"] != "main" || node["kind"] != "knowledge" {
		t.Fatalf("model-facing node lost kind/phase: %+v (535-REALSTACK-3 face: node only carried id)", node)
	}
	teach, _ := lc["teach"].(map[string]any)
	if teach == nil {
		t.Fatal("model-facing snapshot lost teach block (discipline section has nothing to teach from)")
	}
	if text, _ := teach["text"].(string); !strings.Contains(text, "重复") {
		t.Fatalf("teach.text = %q, want the fixture teach text", text)
	}
	if points, _ := teach["points"].([]string); len(points) == 0 {
		t.Fatal("teach.points empty in the model-facing snapshot")
	}
	latest, _ := lc["latest_result"].(map[string]any)
	if latest == nil {
		t.Fatal("model-facing snapshot lost latest_result (wrong-answer receipt invisible)")
	}
	if latest["outcome"] != "attempt_wrong" {
		t.Fatalf("latest_result.outcome = %+v, want attempt_wrong", latest["outcome"])
	}
	if latest["hint"] != true {
		t.Fatalf("latest_result.hint = %+v, want true", latest["hint"])
	}
	if latest["last_attempt_wrong"] != true {
		t.Fatalf("latest_result.last_attempt_wrong = %+v, want true", latest["last_attempt_wrong"])
	}
	if _, ok := lc["session_tools"]; ok {
		t.Fatal("session_tools leaked into the model-facing snapshot (gate-only field)")
	}
	if lc["schema_version"] != contextruntime.LessonContextSchemaVersion {
		t.Fatalf("schema_version = %v", lc["schema_version"])
	}
}
