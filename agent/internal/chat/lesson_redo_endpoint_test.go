package chat

// FIX-LESSON-REVIEW-ENTRY-1：`/agent/lesson/enter_step {mode:"redo"}` 端点回归——
// 已完成环节（整课完成、无 active）可 redo；receipt mode=redo、phase=首相、result
// 清空、redo_count++；进行中步 redo=409 可读文案。

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// mustLessonPost 发 lesson 端点并断言 200/ok（redo 走通路径的公共前置）。
func mustLessonPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) map[string]any {
	t.Helper()
	code, payload := lessonPost(t, stub, path, body)
	if code != http.StatusOK || payload["ok"] != true {
		t.Fatalf("POST %s: code=%d payload=%v", path, code, payload)
	}
	return payload
}

// TestLessonRedoEndpointCompletedStep 完成整课后 redo s1：回 work/teach，
// summary 里 redo_count=1、result 清空。
func TestLessonRedoEndpointCompletedStep(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}}
	stub, projectPath, projectUUID := lessonTestServer(t, lessonCourse(), notes)
	base := map[string]any{"project_path": projectPath, "project_uuid": projectUUID}

	// 完整走课：opening → s1 teach→main → 答对 → s20 收局 close。
	mustLessonPost(t, stub, "/agent/lesson/start", base)
	mustLessonPost(t, stub, "/agent/lesson/continue", base)
	mustLessonPost(t, stub, "/agent/lesson/continue", base)
	mustLessonPost(t, stub, "/agent/lesson/submit_answer", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "choice_key": "B",
	})
	mustLessonPost(t, stub, "/agent/lesson/close", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "project_name": "重做测试",
	})

	// 已完成（无 active）→ redo s1 可用。
	receipt := mustLessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "step_id": "s1", "mode": "redo",
	})
	if receipt["mode"] != "redo" {
		t.Fatalf("redo receipt mode=%v", receipt["mode"])
	}
	step, _ := receipt["step"].(map[string]any)
	if step == nil || step["step_id"] != "s1" || step["state"] != lessonrun.StepActive || step["phase"] != lessonrun.PhaseTeach {
		t.Fatalf("redo 后该步应回 work/teach：%v", receipt["step"])
	}
	if _, hasResult := step["result"]; hasResult {
		t.Fatalf("redo 后 result 应清空：%v", step)
	}

	// summary：redo_count++ / result 清空（回看/重做入口数据面）。
	code, summary := lessonDo(t, stub, http.MethodGet,
		"/agent/lesson/summary?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID, nil)
	if code != http.StatusOK {
		t.Fatalf("summary: code=%d payload=%v", code, summary)
	}
	rows, _ := summary["rows"].([]any)
	found := false
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		if row["step_id"] != "s1" {
			continue
		}
		found = true
		if row["redo_count"] != float64(1) {
			t.Fatalf("summary redo_count 应为 1：%v", row)
		}
		// 历史记录保留（A9）：summary 行是记录投影，仍显示上次提交结果；「回 work」
		// 以 enter_step 回执的 step.state/phase 为准（上面已断言 result 清空）。
	}
	if !found {
		t.Fatalf("summary 缺 s1 行：%v", summary["rows"])
	}
}

// TestLessonRedoEndpointBlockedReadable 进行中步 redo → 409 blocked_by_gate 可读文案。
func TestLessonRedoEndpointBlockedReadable(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}}
	stub, projectPath, projectUUID := lessonTestServer(t, lessonCourse(), notes)
	mustLessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID,
	})
	code, receipt := lessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "step_id": "s1", "mode": "redo",
	})
	if code != http.StatusConflict {
		t.Fatalf("进行中 redo 应 409，got %d %v", code, receipt)
	}
	lessonAssertErrCode(t, receipt, "blocked_by_gate")
	errBody, _ := receipt["error"].(map[string]any)
	message, _ := errBody["message"].(string)
	if !strings.Contains(message, "进行中的步骤") || !strings.Contains(message, "先完成") {
		t.Fatalf("进行中文案应可读，got %q", message)
	}
}
