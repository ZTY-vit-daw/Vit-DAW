package chat

import (
	"context"
	"testing"

	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/lessonrun"
)

func TestNormalizeLessonToolName(t *testing.T) {
	cases := map[string]string{
		"lesson_enter_quiz": "lesson.enter_quiz",
		"lesson.enter_quiz": "lesson.enter_quiz",
		"LESSON_Status":     "lesson.status",
		"get_project_state": "get_project_state",
	}
	for in, want := range cases {
		if got := normalizeLessonToolName(in); got != want {
			t.Errorf("normalize(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCurrentLessonStepIDPrefersActive(t *testing.T) {
	state := &lessonrun.SessionState{Steps: []lessonrun.StepState{
		{StepID: "s0", State: "done"},
		{StepID: "s1", State: "active"},
		{StepID: "s2", State: "pending"},
	}}
	if got := currentLessonStepID(state); got != "s1" {
		t.Fatalf("active step = %q, want s1", got)
	}
	state = &lessonrun.SessionState{Steps: []lessonrun.StepState{
		{StepID: "s0", State: "done"},
		{StepID: "s1", State: "pending"},
	}}
	if got := currentLessonStepID(state); got != "s1" {
		t.Fatalf("fallback step = %q, want s1", got)
	}
	if got := currentLessonStepID(&lessonrun.SessionState{}); got != "" {
		t.Fatalf("empty state must yield empty step, got %q", got)
	}
}

func TestInvokeLessonTeachingWithoutEngine(t *testing.T) {
	server := &Server{}
	resp, handled := server.invokeLessonTeaching(context.Background(), harness.InvokeRequest{Tool: "lesson.enter_quiz"})
	if !handled {
		t.Fatal("lesson.* tool must be handled even without engine")
	}
	if resp["status"] != "error" {
		t.Fatalf("expected error status, got %+v", resp)
	}
}

func TestInjectLessonTeachingContextNoopWithoutEngine(t *testing.T) {
	server := &Server{}
	requestContext := map[string]any{}
	server.injectLessonTeachingContext(context.Background(), requestContext)
	if len(requestContext) != 0 {
		t.Fatalf("no lesson engine must leave context untouched, got %+v", requestContext)
	}
}
