package chat

// FIX-PRACTICE-AUDITION-ADVANCE-1：chat 侧「切步/提交停试听 + click 不常驻」端到端测试。
//
// 用户现象：实践步 answer 返听（Loop=true）播放中点提交 → 推进后试听不停；实践二播放后
// click 常驻。修法：
//   - engine 进入新步/推进前调 Server.StopAuditionsForAdvance（transport stop+loop clear、
//     状态翻 stopped、轨可闻恢复、click 恢复该步值）；
//   - FIX-AUDITION-CLICK-PER-AUDITION-1 修订：课程/材料试听按 effective click 出拍点
//     （不再全局 set_click false），answer/practice 返听仍临时静音；stop/被接管 → 恢复
//     该步 click_enabled；切步由 A2 按新步设置。
//
// 覆盖：answer 播放中 submit_practice/enter_step/continue → stopped+loop cleared+click
// 恢复；answer stop click 恢复；课程试听按步值出拍点；接管期间不中途打开 click。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonrun"
)

// clickStates 返回内核侧 set_click 序列（true/false 依次）。
func (f *chatAuditionKernel) clickStates() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]bool, 0, 4)
	for _, cmd := range f.commands {
		if cmd["cmd"] != "set_click" {
			continue
		}
		enabled, _ := cmd["enabled"].(bool)
		out = append(out, enabled)
	}
	return out
}

// lastClick 返回最近一次 set_click 的 enabled 真值（无=false,ok=false）。
func (f *chatAuditionKernel) lastClick() (bool, bool) {
	states := f.clickStates()
	if len(states) == 0 {
		return false, false
	}
	return states[len(states)-1], true
}

// auditionAdvanceCourse 实践一（p1）为第一步的最小课（click=true）。
func auditionAdvanceCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "p1", Kind: lessonrun.KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// auditionAdvanceTestServer 建 lesson + 试听同进程服务（A2 用 fake；click 真值由 handler
// 从 StepView 记录，试听侧 set_click 由本测试假内核记录）。
func auditionAdvanceTestServer(t *testing.T) (*httptest.Server, *chatAuditionKernel, string, string) {
	t.Helper()
	kernel := &chatAuditionKernel{
		stateAttr:    soundFontReferenceStateAttr(t),
		programNames: []string{"Grand Piano", "Bright Grand Piano"},
	}
	engine := lessonrun.NewEngine(lessonrun.Options{
		Course:      auditionAdvanceCourse(),
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &lessonFakePresets{},
		Notes:       &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{"答题一": lessonValidFreeCurve}},
		Saver:       &lessonFakeSaver{},
	})
	engine.SetClipReader(&chatAuditionClipReader{rows: chatAuditionRows()})
	server := &Server{
		lessonRun:                engine,
		lessonKernelSendOverride: kernel.send,
		soundFontResourcesRoot:   writeCourseTestResources(t),
		courseAuditionResolver: &fakeCourseAuditionResolver{sources: map[string]lessonbank.CourseAuditionSource{
			"audio-ref": {Ref: "audio-ref", Kind: lessonbank.CourseAuditionSourceAudio, FilePath: "D:/design/assets/wav/audio-ref.wav"},
		}},
	}
	server.lessonRun.SetAuditionStopper(server)
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/start":
			server.handleLessonStart(w, r)
		case "/agent/lesson/enter_step":
			server.handleLessonEnterStep(w, r)
		case "/agent/lesson/submit_practice":
			server.handleLessonSubmitPractice(w, r)
		case "/agent/lesson/continue":
			server.handleLessonContinue(w, r)
		case "/agent/legame/audition/answer":
			server.handleLegameAuditionAnswer(w, r)
		case "/agent/legame/audition/stop":
			server.handleLegameAuditionStop(w, r)
		case "/agent/legame/audition/status":
			server.handleLegameAuditionStatus(w, r)
		case "/agent/lesson/audition/play_ref":
			server.handleCourseAuditionPlay(w, r)
		case "/agent/lesson/audition/stop_ref":
			server.handleCourseAuditionStop(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, kernel, filepath.Join(t.TempDir(), "proj.vit"), "uuid-audition-advance"
}

// auditionAdvanceLessonPost 发 lesson 端点请求（解码 map）。
func auditionAdvanceLessonPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	resp, err := http.Post(stub.URL+path, "application/json", strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return resp.StatusCode, decoded
}

// setupPracticeBrief 开课→进 p1(work)（brief 相）。
func setupPracticeBrief(t *testing.T, stub *httptest.Server, projectPath, uuid string) {
	t.Helper()
	identity := map[string]any{"project_path": projectPath, "project_uuid": uuid, "conversation_id": "c"}
	if status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/start", identity); status != http.StatusOK {
		t.Fatalf("start: %d %v", status, receipt)
	}
	if status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/enter_step",
		map[string]any{"project_path": projectPath, "project_uuid": uuid, "step_id": "p1", "mode": "work"}); status != http.StatusOK {
		t.Fatalf("enter p1: %d %v", status, receipt)
	}
}

// setupPracticeRhythm 开课→进 p1(work)→continue 到 rhythm 相（与真栈编辑器态一致）。
func setupPracticeRhythm(t *testing.T, stub *httptest.Server, projectPath, uuid string) {
	t.Helper()
	setupPracticeBrief(t, stub, projectPath, uuid)
	if status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/continue",
		map[string]any{"project_path": projectPath, "project_uuid": uuid}); status != http.StatusOK {
		t.Fatalf("continue brief→rhythm: %d %v", status, receipt)
	}
}

// answerIsPlaying 查询 answer 返听状态。
func answerIsPlaying(t *testing.T, stub *httptest.Server, projectPath, uuid string) bool {
	t.Helper()
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/status",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK {
		t.Fatalf("answer status: %d %v", status, receipt)
	}
	return receipt["is_playing"] == true
}

// TestAnswerAuditionClickOffAndRestore answer 试听开始关 click、stop 恢复该步值。
func TestAnswerAuditionClickOffAndRestore(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer play: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || enabled {
		t.Fatalf("answer 试听开始应 set_click(false)，got enabled=%v ok=%v states=%v", enabled, ok, kernel.clickStates())
	}
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/stop",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer stop: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("answer 停止应恢复该步 click(true)，got states=%v", kernel.clickStates())
	}
}

// TestCourseAuditionFollowsStepClick 课程试听按本次步 click 出拍点（不再全局静音）：
// p1 click=true → 起播 set_click(true)（不得出现 false）；stop_ref 恢复该步值 true。
func TestCourseAuditionFollowsStepClick(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-click-1", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("course play: %d %v", status, receipt)
	}
	for i, enabled := range kernel.clickStates() {
		if !enabled {
			t.Fatalf("课程试听不得全局静音 click（states=%v，第 %d 次）", kernel.clickStates(), i+1)
		}
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("课程试听应按该步 click=true 出拍点，got %v", kernel.clickStates())
	}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref",
		map[string]any{"session_id": "material-audition-click-1"}); status != http.StatusOK {
		t.Fatalf("course stop: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("课程试听停止应恢复 click(true)，got %v", kernel.clickStates())
	}
}

// TestAuditionTakeoverKeepsClickState 接管：课程 click=true → answer 接管关 click（返听
// 口径不变）→ answer 停止恢复该步 true；接管播放期间不中途打开 click。
func TestAuditionTakeoverKeepsClickState(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-click-2", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("course play: %d %v", status, receipt)
	}
	courseStates := kernel.clickStates()
	if len(courseStates) == 0 || !courseStates[len(courseStates)-1] {
		t.Fatalf("课程试听应打开该步 click，got %v", courseStates)
	}
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer play（接管课程）: %d %v", status, receipt)
	}
	states := kernel.clickStates()
	if len(states) <= len(courseStates) || states[len(states)-1] {
		t.Fatalf("answer 返听接管后应关 click（返听口径不变），got %v", states)
	}
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/stop",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer stop: %d %v", status, receipt)
	}
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("最终停止应恢复 click(true)，got %v", kernel.clickStates())
	}
}

// assertStoppedAfterPlay 断言最近一次 play 之后出现 stop 与 transport_clear_loop。
func assertStoppedAfterPlay(t *testing.T, kernel *chatAuditionKernel, label string) {
	t.Helper()
	names := kernel.names()
	lastPlay := -1
	for i, name := range names {
		if name == "play" {
			lastPlay = i
		}
	}
	if lastPlay < 0 {
		t.Fatalf("%s: 没有 play 命令（%v）", label, names)
	}
	tail := names[lastPlay+1:]
	joined := strings.Join(tail, ",")
	if !strings.Contains(joined, "stop") || !strings.Contains(joined, "transport_clear_loop") {
		t.Fatalf("%s: play 之后应先 stop+transport_clear_loop，got %v", label, tail)
	}
}

// TestSubmitPracticeStopsAnswerAudition 播放中提交（通过=推进）→ answer stopped/loop cleared/click 恢复。
func TestSubmitPracticeStopsAnswerAudition(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer play: %d %v", status, receipt)
	}
	if !answerIsPlaying(t, stub, projectPath, uuid) {
		t.Fatalf("answer 应正在播放")
	}
	status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/submit_practice", map[string]any{
		"project_path": projectPath, "project_uuid": uuid, "phase": "rhythm",
	})
	if status != http.StatusOK {
		t.Fatalf("submit_practice: %d %v", status, receipt)
	}
	if receipt["outcome"] != "phase_advanced" {
		t.Fatalf("合法提交应推进，got %v", receipt["outcome"])
	}
	if answerIsPlaying(t, stub, projectPath, uuid) {
		t.Fatalf("提交推进后 answer 试听应已停止（is_playing=false）")
	}
	assertStoppedAfterPlay(t, kernel, "submit_practice")
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("提交推进后 click 应恢复该步值 true，got %v", kernel.clickStates())
	}
}

// TestEnterStepStopsAnswerAudition 播放中 enter_step → stopped/loop cleared/click 恢复。
func TestEnterStepStopsAnswerAudition(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeRhythm(t, stub, projectPath, uuid)
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer play: %d %v", status, receipt)
	}
	if status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/enter_step",
		map[string]any{"project_path": projectPath, "project_uuid": uuid, "step_id": "p1", "mode": "work"}); status != http.StatusOK {
		t.Fatalf("enter_step: %d %v", status, receipt)
	}
	if answerIsPlaying(t, stub, projectPath, uuid) {
		t.Fatalf("enter_step 后 answer 试听应已停止")
	}
	assertStoppedAfterPlay(t, kernel, "enter_step")
	if enabled, ok := kernel.lastClick(); !ok || !enabled {
		t.Fatalf("enter_step 后 click 应恢复该步值 true，got %v", kernel.clickStates())
	}
}

// TestContinueStopsAnswerAudition 播放中 continue（brief→rhythm）→ stopped/loop cleared。
func TestContinueStopsAnswerAudition(t *testing.T) {
	stub, kernel, projectPath, uuid := auditionAdvanceTestServer(t)
	setupPracticeBrief(t, stub, projectPath, uuid)
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer play: %d %v", status, receipt)
	}
	if status, receipt := auditionAdvanceLessonPost(t, stub, "/agent/lesson/continue",
		map[string]any{"project_path": projectPath, "project_uuid": uuid}); status != http.StatusOK {
		t.Fatalf("continue: %d %v", status, receipt)
	}
	if answerIsPlaying(t, stub, projectPath, uuid) {
		t.Fatalf("continue 推进后 answer 试听应已停止")
	}
	assertStoppedAfterPlay(t, kernel, "continue")
}
