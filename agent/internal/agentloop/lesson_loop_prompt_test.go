package agentloop

// LESSON-CHAT-WIRE-2 (540) prompt-assembly disclosure test (D.4 unit leg).
// The ordinary-family system prompt is a byte-stable skeleton + mode rules +
// catalog/allowed block. Pre-fix, an active lesson session reached this path
// with NO lesson_loop discipline (the ordinary path renders no ruleset
// sections — 539 Q2), so the model never saw the "consent first, then
// lesson.enter_quiz" protocol. Fix C appends the shared.discipline.lesson_loop
// section rendered FROM THE RULESET EMBED (same source as the carrier
// families — no copied text) and ONLY when the request context carries
// lesson_context; every non-lesson turn must stay byte-for-byte identical.
//
// On the pre-fix tree the lesson-turn assertions FAIL; the non-lesson
// byte-lock assertion PASSES both before and after (it pins the exact
// pre-fix composition expression).

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/rules/ruleset"
)

const lessonLoopDisciplineAnchor = "课程教学环"

// lessonLoopRulesetSection renders the discipline section from the ruleset
// embed (the same-source render the fix must use; returns "" when the
// section is absent from the chat family so the assertion fails loudly).
func lessonLoopRulesetSection(t *testing.T) string {
	t.Helper()
	result := ruleset.Load()
	if result.Err != nil {
		t.Fatalf("ruleset load: %v", result.Err)
	}
	for _, section := range result.Manifest.FamilySections(ruleset.FamilyChat) {
		if section.SectionID == ruleset.SectionLessonLoopDiscipline {
			return section.Content
		}
	}
	t.Fatalf("ruleset chat family lacks %s", ruleset.SectionLessonLoopDiscipline)
	return ""
}

// lessonLoopTestState builds an ordinary-path runState with the given request
// context (no free-state markers → ordinary family path).
func lessonLoopTestState(requestContext map[string]any) *runState {
	return &runState{input: Input{
		AllowedTools: []string{"lesson.status", "lesson.enter_quiz"},
		Context:      requestContext,
	}}
}

// lessonLoopBaselinePrompt is the exact pre-fix ordinary system composition;
// the non-lesson byte-lock compares against this expression.
func lessonLoopBaselinePrompt(state *runState) string {
	catalog, allowed := "", ""
	if state != nil {
		catalog = state.input.CatalogSummary
		allowed = strings.Join(state.input.AllowedTools, ", ")
	}
	return messageLoopOrdinaryFamilySystemSkeleton(state) + "\n" +
		messageLoopOrdinaryFamilyModeRules(state) +
		"\n\nAvailable tool catalog:\n" + catalog + "\n\nAllowed tools:\n" + allowed
}

func TestLessonLoopDisciplineAppendedOnlyWithLessonContext(t *testing.T) {
	section := lessonLoopRulesetSection(t)
	lessonContext := map[string]any{
		"schema_version": contextruntime.LessonContextSchemaVersion,
		"card":           map[string]any{"id": "music-creation-unit2", "title": "旋律写作"},
		"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": "teach"},
	}

	lessonState := lessonLoopTestState(map[string]any{contextruntime.LessonContextKey: lessonContext})
	lessonPrompt := messageLoopSystemPrompt(lessonState)
	if !strings.Contains(lessonPrompt, lessonLoopDisciplineAnchor) {
		t.Fatal("lesson turn system prompt lacks the lesson_loop discipline section (539 Q2 gap)")
	}
	if !strings.Contains(lessonPrompt, "lesson.enter_quiz") {
		t.Fatal("lesson turn system prompt lacks the lesson.enter_quiz protocol disclosure")
	}
	// Same-source pin: the discipline block must be EXACTLY the ruleset embed
	// section (no drift, no copy), followed by the lesson tool usage note
	// (540 验收返工 R4：lesson.continue / lesson.close 的用途与使用条件).
	if !strings.Contains(lessonPrompt, "\n\n"+section) {
		t.Fatal("lesson discipline suffix is not the verbatim ruleset embed section (同源渲染破坏)")
	}
	// Usage note: renders only on lesson turns, right after the discipline
	// section; pins the continue/close conditions (R4).
	if !strings.Contains(lessonPrompt, "lesson.continue") || !strings.Contains(lessonPrompt, "lesson.close") {
		t.Fatal("lesson turn system prompt lacks the lesson.continue/lesson.close usage note (R4)")
	}
	if !strings.Contains(lessonPrompt, "review_id") || !strings.Contains(lessonPrompt, "student_choice") {
		t.Fatal("usage note must state the review_id/student_choice precondition for lesson.continue (R4)")
	}
	if !strings.Contains(lessonPrompt, "收局步") {
		t.Fatal("usage note must state that lesson.close is closing-step only (R4)")
	}
	// Byte composition pin: the lesson turn prompt is exactly baseline +
	// discipline section + usage note (the usage note text lives on the
	// implementation side; this equality makes any drift on either side red).
	if lessonPrompt != lessonLoopBaselinePrompt(lessonState)+"\n\n"+section+"\n\n"+messageLoopLessonToolUsageNote {
		t.Fatal("lesson turn prompt diverged from baseline + discipline section + usage note composition")
	}

	// Non-lesson turn: byte-for-byte identical to the pre-fix expression.
	plainState := lessonLoopTestState(map[string]any{})
	plainPrompt := messageLoopSystemPrompt(plainState)
	if plainPrompt != lessonLoopBaselinePrompt(plainState) {
		t.Fatal("non-lesson turn system prompt is not byte-identical to the pre-fix composition")
	}
	if strings.Contains(plainPrompt, lessonLoopDisciplineAnchor) {
		t.Fatal("non-lesson turn system prompt leaked the lesson_loop discipline section")
	}

	// Garbage lesson_context (non-map) must fail closed to byte-stability.
	garbageState := lessonLoopTestState(map[string]any{contextruntime.LessonContextKey: "not-a-map"})
	if got := messageLoopSystemPrompt(garbageState); got != lessonLoopBaselinePrompt(garbageState) {
		t.Fatal("garbage lesson_context changed the ordinary system prompt")
	}
}

// TestLessonLoopDisciplineCarriesRevisedWording (546 B/C) pins the five
// user-approved wording revisions to shared.discipline.lesson_loop on the
// lesson-turn system prompt (same-source ruleset embed render, so the prompt
// assertions double as byte pins on the section). The old red-line wording
// must be gone. The non-lesson turn must not carry the section (anchor or
// any revised phrase). Pre-revision tree: RED (revised phrases absent);
// post-revision tree: GREEN.
func TestLessonLoopDisciplineCarriesRevisedWording(t *testing.T) {
	section := lessonLoopRulesetSection(t)
	// 546 card 「用户过目通过的措辞」five revisions, verbatim.
	revisedMarkers := []string{
		// 1. 可用注入信息条末尾新增（teach/讲稿是内部材料名，对学生说这节课/教材）。
		"teach、讲稿是给你的内部材料名；对学生说「这节课」「教材」，不要对学生提「讲稿」。",
		// 2. 教学环条「不要替学生按下它。」之后新增（先调用、后开口）。
		"先调用、后开口：工具回执确认题目已出，才说「测验开始了」；调用没成功就不要宣布，照实告诉学生题目暂时没调出来。",
		// 3. 教学环条之后新增整条「作答方式」。
		"- 作答方式：学生在题目卡片上作答（点选项、点谱面、在练习里写），不要让学生把答案发到对话里，也不要说你会替他交给程序核对。学生作答后，下一轮的上下文会带上作答回执（latest_result）：直接按回执回应，不追问「确定吗」，不把它当成新的工程操作请求；学生说「提示一下」「再讲讲」，是在请你引导，按回执里的提示项继续。",
		// 4. 红线条换词（讲稿→教材）。
		"教材和材料里没有的内容不要讲成「教材里说」",
		// 5. 长度与口吻条改写。
		"一次回复不超过 3 段；出题和判分前后更要短，一两句就够；不用 Markdown 表格。",
	}
	for _, marker := range revisedMarkers {
		if !strings.Contains(section, marker) {
			t.Fatalf("lesson_loop section missing revised wording %q", marker)
		}
	}
	// Revision 4 must fully replace the old wording (no stale 讲稿和材料 form).
	if strings.Contains(section, "讲稿和材料里没有的内容") {
		t.Fatal("lesson_loop section still carries the pre-revision red-line wording 讲稿和材料里没有的内容")
	}
	// Revision 5 must fully replace the old length wording (no stale 3 段；不用 form).
	if strings.Contains(section, "3 段；不用 Markdown 表格") {
		t.Fatal("lesson_loop section still carries the pre-revision length wording 3 段；不用 Markdown 表格")
	}

	// Lesson turn: the system prompt carries all five revised phrases verbatim.
	lessonContext := map[string]any{
		"schema_version": contextruntime.LessonContextSchemaVersion,
		"card":           map[string]any{"id": "music-creation-unit2", "title": "旋律写作"},
		"node":           map[string]any{"id": "s1", "kind": "knowledge", "phase": "teach"},
	}
	lessonPrompt := messageLoopSystemPrompt(lessonLoopTestState(map[string]any{contextruntime.LessonContextKey: lessonContext}))
	for _, marker := range revisedMarkers {
		if !strings.Contains(lessonPrompt, marker) {
			t.Fatalf("lesson turn system prompt missing revised wording %q", marker)
		}
	}

	// Non-lesson turn: none of the section (anchor or any revised phrase).
	plainPrompt := messageLoopSystemPrompt(lessonLoopTestState(map[string]any{}))
	if strings.Contains(plainPrompt, lessonLoopDisciplineAnchor) {
		t.Fatal("non-lesson turn system prompt leaked the lesson_loop discipline section")
	}
	for _, marker := range revisedMarkers {
		if strings.Contains(plainPrompt, marker) {
			t.Fatalf("non-lesson turn system prompt leaked revised wording %q", marker)
		}
	}
}
