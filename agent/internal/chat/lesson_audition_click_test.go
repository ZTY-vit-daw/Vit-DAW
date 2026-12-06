package chat

// FIX-AUDITION-CLICK-PER-AUDITION-1：试听端点按 effective click 出拍点（零栈）。
//
// 口径（用户 2026-12-06 裁定）：click 是节点/试听属性，不是全局一开全关。
// effective click 由装配层算好（auditions[].click 有值用值，缺省继承节点
// click_enabled），前端原样放进 play_ref / legacy material 请求；服务端优先用
// 请求值，缺省回退本次步已知 click（rememberLessonStepClick），两者都未知=零
// 命令（不猜、保持节点进入态）。answer/practice 返听口径不变（仍临时静音）。
//
// 覆盖：请求 click=true 不出 set_click(false)；请求 click=false 出 false；老请求
// 无 click 继承本次步；未知步零命令；停后恢复该步值；legacy 材料端点同口径。

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// assertNoClickOff 断言内核侧从未收到 set_click(false)。
func assertNoClickOff(t *testing.T, kernel *chatAuditionKernel, label string) []bool {
	t.Helper()
	states := kernel.clickStates()
	for i, enabled := range states {
		if !enabled {
			t.Fatalf("%s：不得出现 set_click(false)（states=%v，第 %d 次）", label, states, i+1)
		}
	}
	return states
}

// TestCourseAuditionRequestClickTrueKeepsMetronome s1/s7 形态：请求 click=true →
// 不出现 set_click false（允许出现 true）。
func TestCourseAuditionRequestClickTrueKeepsMetronome(t *testing.T) {
	stub, kernel := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-click-on", "ref": "audio-ref", "click": true,
	})
	if status != http.StatusOK {
		t.Fatalf("play_ref(click=true) 应 200，got %d %v", status, receipt)
	}
	if states := assertNoClickOff(t, kernel, "课程试听 click=true"); len(states) == 0 {
		t.Fatalf("click=true 须显式下发 set_click(true)（或至少不出现 false）")
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["click_enabled"] != true {
		t.Fatalf("回执 session.click_enabled 须披露 true，got %v", session["click_enabled"])
	}
}

// TestCourseAuditionRequestClickFalseMutes click=false 的试听 → set_click(false)。
func TestCourseAuditionRequestClickFalseMutes(t *testing.T) {
	stub, kernel := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-click-off", "ref": "audio-ref", "click": false,
	})
	if status != http.StatusOK {
		t.Fatalf("play_ref(click=false) 应 200，got %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || enabled {
		t.Fatalf("click=false 试听须下发 set_click(false)，got states=%v", kernel.clickStates())
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["click_enabled"] != false {
		t.Fatalf("回执 session.click_enabled 须披露 false，got %v", session["click_enabled"])
	}
}

// TestCourseAuditionOldRequestInheritsStepClick 老客户端（不带 click）→ 继承本次步
// rememberLessonStepClick 的真值（p1 click=true）；不得再全局静音。
func TestCourseAuditionOldRequestInheritsStepClick(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-old-client", "ref": "audio-ref",
	})
	if status != http.StatusOK {
		t.Fatalf("老请求 play_ref 应 200，got %d %v", status, receipt)
	}
	if states := assertNoClickOff(t, kernel, "老请求继承步 click"); len(states) == 0 {
		t.Fatalf("老请求继承步 click=true 须下发 set_click(true)，got states=%v", states)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("老请求 click 应继承该步 true，got %v", kernel.clickStates())
	}
}

// TestCourseAuditionUnknownStepClickZeroCommands 无本次步真值且请求不带 click →
// 不下发任何 set_click（不猜，保持节点进入态）。
func TestCourseAuditionUnknownStepClickZeroCommands(t *testing.T) {
	stub, kernel := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-unknown-click", "ref": "audio-ref",
	})
	if status != http.StatusOK {
		t.Fatalf("play_ref 应 200，got %d %v", status, receipt)
	}
	if states := kernel.clickStates(); len(states) != 0 {
		t.Fatalf("步 click 真值未知 + 请求无 click 时须零 set_click，got %v", states)
	}
}

// TestCourseAuditionStopRestoresStepClick click=false 试听停止后恢复该步 click=true。
func TestCourseAuditionStopRestoresStepClick(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-restore", "ref": "audio-ref", "click": false,
	}); status != http.StatusOK {
		t.Fatalf("play_ref: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || enabled {
		t.Fatalf("click=false 试听须先关 click，got %v", kernel.clickStates())
	}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref", map[string]any{
		"session_id": "material-audition-restore",
	}); status != http.StatusOK {
		t.Fatalf("stop_ref: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("停止后须恢复该步 click=true，got %v", kernel.clickStates())
	}
}

// TestLegacyMaterialAuditionRequestClickTrue legacy 材料端点同口径：请求 click=true
// 不出现 set_click false；click=false 出现 false。
func TestLegacyMaterialAuditionRequestClick(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	t.Run("true", func(t *testing.T) {
		stub, kernel := materialTestServer(t)
		body := materialBody(fixture.PlanPath, "n-audio")
		body["click"] = true
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", body)
		if status != http.StatusOK || receipt["ok"] != true {
			t.Fatalf("material(click=true) 应 200/ok，got %d %v", status, receipt)
		}
		if states := assertNoClickOff(t, kernel, "legacy 材料 click=true"); len(states) == 0 {
			t.Fatalf("click=true 须下发 set_click(true)，got %v", states)
		}
	})
	t.Run("false", func(t *testing.T) {
		stub, kernel := materialTestServer(t)
		body := materialBody(fixture.PlanPath, "n-audio")
		body["click"] = false
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", body)
		if status != http.StatusOK || receipt["ok"] != true {
			t.Fatalf("material(click=false) 应 200/ok，got %d %v", status, receipt)
		}
		if enabled, ok := kernel.lastClick(); !ok || enabled {
			t.Fatalf("click=false 须下发 set_click(false)，got %v", kernel.clickStates())
		}
	})
	t.Run("absent-unknown-zero-command", func(t *testing.T) {
		stub, kernel := materialTestServer(t)
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-audio"))
		if status != http.StatusOK || receipt["ok"] != true {
			t.Fatalf("material(无 click、无步真值) 应 200/ok，got %d %v", status, receipt)
		}
		if states := kernel.clickStates(); len(states) != 0 {
			t.Fatalf("无 click 且步真值未知须零 set_click（不猜），got %v", states)
		}
	})
}

// TestMaterialStopRestoresStepClick legacy 材料 click=false 停止后恢复该步值：
// 用课程端点先建立本次步 click=true（rememberLessonStepClick），再用材料端点停。
func TestMaterialStopRestoresStepClick(t *testing.T) {
	// 材料端点与 lesson 上下文在真实栈同进程；零栈用 Server 直连注入步 click。
	kernel := &chatAuditionKernel{stateAttr: soundFontReferenceStateAttr(t), programNames: []string{"Grand Piano"}}
	server := &Server{lessonKernelSendOverride: kernel.send}
	server.rememberLessonStepClick(true)
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/legame/audition/material":
			server.handleLegameAuditionMaterial(w, r)
		case "/agent/legame/audition/material/stop":
			server.handleLegameAuditionMaterialStop(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	fixture := writeMaterialPlanFixture(t)
	body := materialBody(fixture.PlanPath, "n-audio")
	body["click"] = false
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", body)
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("material(click=false) 应 200/ok，got %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || enabled {
		t.Fatalf("材料 click=false 须关 click，got %v", kernel.clickStates())
	}
	status, receipt = materialPost(t, stub, "/agent/legame/audition/material/stop", materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("material/stop 应 200/ok，got %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("材料停止后须恢复该步 click=true，got %v", kernel.clickStates())
	}
}
