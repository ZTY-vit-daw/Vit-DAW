package chat

// FIX-AUDITION-ANSWER-1（用户 2026-12-05 14:36）：答题轨返听（answer）纳入全局
// 「最后激活者赢」互斥的**双向**回归测试。
//
// 用户现象：实践一先播课程材料（play_ref）再点「试听自己写的」（answer）→ 课程材料
// 与答题轨同刻出声；反向（answer 在响时播课程/legacy 材料）answer 也不停。根因=
// answer 端点不在 FIX-AUDITION-EXCLUSIVE-1 的互斥表里；只停 transport 也不够——旧
// 试听轨仍留在工程里，下一条 transport play 会把它们一起放出来（轨级静音才防叠加）。
//
// 断言：
//   - answer→course / answer→legacy / legacy→answer：起播前 stop+transport_clear_loop，
//     被接管会话状态翻 stopped（双向停止）；
//   - 轨级：answer 起播时材料试听轨静音；课程/材料起播时学生作答轨（闭集名）静音，
//     stop 后按记录恢复（不照搬「材料试听·」轨口径）；
//   - answer stop 仍保留原行为（幂等、全局翻 stopped），switch_fx 仍保留互斥+降级回执。
// 测试卫生：零进程、零 LLM、零真栈（假内核发送缝 + fake clip reader + httptest）。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/pluginstate"
)

// answerExclusiveKernel 在 FIX-AUDITION-EXCLUSIVE-1 的 fake 内核（轨表真值/命令序）
// 之上补齐 613-C/613-D 音色库接线命令面（answer/course MIDI 返听都要走同一条链）。
type answerExclusiveKernel struct {
	*auditionExclusiveKernel
	stateAttr    string
	programNames []string
}

func (k *answerExclusiveKernel) send(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	switch name {
	case "get_plugin_state":
		if k.stateAttr == "" {
			return map[string]any{"status": "error", "code": "state_unavailable", "message": "no state fixture"}, nil
		}
		return map[string]any{"status": "ok", "state_base64": k.stateAttr, "state_encoding": "juce-memoryblock-base64"}, nil
	case "set_plugin_state":
		attr, _ := cmd["state_base64"].(string)
		decoded, err := pluginstate.DecodeJUCEBase64(attr)
		if err != nil {
			return map[string]any{"status": "error", "code": "state_invalid", "message": err.Error()}, nil
		}
		return map[string]any{"status": "ok", "bytes_applied": len(decoded), "readback_size_bytes": len(decoded)}, nil
	case "plugin_list_programs":
		names := k.programNames
		if len(names) == 0 {
			names = []string{"Grand Piano"}
		}
		programs := make([]any, 0, len(names))
		for index, programName := range names {
			programs = append(programs, map[string]any{"index": index, "name": programName})
		}
		return map[string]any{"status": "ok", "programs": programs}, nil
	case "delete_plugin":
		return map[string]any{"status": "ok"}, nil
	default:
		return k.auditionExclusiveKernel.send(ctx, cmd)
	}
}

// seedAnswerTrack 预置学生作答轨（名字闭集「答题一」；未静音=可闻真值）。
func (k *answerExclusiveKernel) seedAnswerTrack(trackID, name string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.tracks = append(k.tracks, &auditionExclusiveTrack{id: trackID, name: name})
}

// answerExclusiveTestServer 建课程 ref / legacy 材料 / answer 返听三类端点的同进程
// httptest 服务（课程引擎读缝 + 材料侧车解析 + 随包音色库资源）。
func answerExclusiveTestServer(t *testing.T, withMaterialPlan bool) (*httptest.Server, *answerExclusiveKernel, string, string, string) {
	t.Helper()
	planPath := ""
	if withMaterialPlan {
		planPath = writeMaterialPlanFixture(t).PlanPath
	}
	kernel := &answerExclusiveKernel{
		auditionExclusiveKernel: &auditionExclusiveKernel{},
		stateAttr:               soundFontReferenceStateAttr(t),
		programNames:            []string{"Grand Piano", "Bright Grand Piano"},
	}
	engine := lessonrun.NewEngine(lessonrun.Options{Course: chatAuditionCourse()})
	engine.SetClipReader(&chatAuditionClipReader{rows: chatAuditionRows()})
	server := &Server{
		lessonRun:                engine,
		lessonKernelSendOverride: kernel.send,
		soundFontResourcesRoot:   writeCourseTestResources(t),
		courseAuditionResolver: &fakeCourseAuditionResolver{sources: map[string]lessonbank.CourseAuditionSource{
			"audio-ref": {Ref: "audio-ref", Kind: lessonbank.CourseAuditionSourceAudio, FilePath: "D:/design/assets/wav/audio-ref.wav"},
			"midi-ref":  {Ref: "midi-ref", Kind: lessonbank.CourseAuditionSourceMIDI, FilePath: "D:/design/assets/midi/midi-ref.mid"},
		}},
	}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/audition/play_ref":
			server.handleCourseAuditionPlay(w, r)
		case "/agent/lesson/audition/stop_ref":
			server.handleCourseAuditionStop(w, r)
		case "/agent/lesson/audition/status_ref":
			server.handleCourseAuditionStatus(w, r)
		case "/agent/legame/audition/material":
			server.handleLegameAuditionMaterial(w, r)
		case "/agent/legame/audition/material/stop":
			server.handleLegameAuditionMaterialStop(w, r)
		case "/agent/legame/audition/material/status":
			server.handleLegameAuditionMaterialStatus(w, r)
		case "/agent/legame/audition/material/switch_fx":
			server.handleLegameAuditionMaterialSwitchFX(w, r)
		case "/agent/legame/audition/answer":
			server.handleLegameAuditionAnswer(w, r)
		case "/agent/legame/audition/stop":
			server.handleLegameAuditionStop(w, r)
		case "/agent/legame/audition/status":
			server.handleLegameAuditionStatus(w, r)
		case "/agent/legame/audition/switch_fx":
			server.handleLegameAuditionSwitchFX(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, kernel, t.TempDir() + "/proj.vit", "uuid-answer-exclusive", planPath
}

// answerTrackState 返回学生作答轨的静音真值（未找到=fail）。
func answerTrackState(t *testing.T, kernel *answerExclusiveKernel, trackID string) bool {
	t.Helper()
	muted, found := kernel.trackMute(trackID)
	if !found {
		t.Fatalf("作答轨 %s 不在 fake 轨表里", trackID)
	}
	return muted
}

// TestAuditionAnswerExclusiveCourseThenAnswer：课程材料在响 → answer 起播：先停课程
// （stop+clear loop）并翻其状态 stopped；课程材料轨被静音、作答轨恢复可闻（旧试听
// 期间被临时静音的作答轨按记录恢复——answer 不改作答轨静音态）。
func TestAuditionAnswerExclusiveCourseThenAnswer(t *testing.T) {
	stub, kernel, projectPath, uuid, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	status, courseReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ae-1", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, courseReceipt)
	}
	courseTrackID, _ := courseAuditionSessionOf(t, courseReceipt)["track_id"].(string)
	status, answerReceipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || answerReceipt["ok"] != true || answerReceipt["is_playing"] != true {
		t.Fatalf("answer 起播应 200/ok/playing，got %d %v", status, answerReceipt)
	}
	assertStopBeforePlay(t, kernel.auditionExclusiveKernel, "course→answer")
	status, courseStatus := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ae-1"})
	if status != http.StatusOK || courseAuditionSessionOf(t, courseStatus)["status"] != "stopped" {
		t.Fatalf("被接管的课程会话应 stopped: %d %v", status, courseStatus)
	}
	if muted, found := kernel.trackMute(courseTrackID); !found || !muted {
		t.Fatalf("answer 起播后课程试听轨应静音：track=%s muted=%v found=%v", courseTrackID, muted, found)
	}
	if answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("answer 返听不得静音学生作答轨（作答轨单独口径：停止以 transport+状态为准）")
	}
}

// TestAuditionAnswerExclusiveAnswerThenCourse：answer 在响 → 课程材料起播：先停
// answer（状态翻 stopped），试听期间临时静音学生作答轨，stop_ref 后按记录恢复可闻。
func TestAuditionAnswerExclusiveAnswerThenCourse(t *testing.T) {
	stub, kernel, projectPath, uuid, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	status, answerReceipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || answerReceipt["is_playing"] != true {
		t.Fatalf("answer 起播应 200/playing，got %d %v", status, answerReceipt)
	}
	status, courseReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ae-2", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("课程 ref 起播应 200，got %d %v", status, courseReceipt)
	}
	assertStopBeforePlay(t, kernel.auditionExclusiveKernel, "answer→course")
	status, answerStatus := chatAuditionPost(t, stub, "/agent/legame/audition/status",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || answerStatus["is_playing"] != false {
		t.Fatalf("课程起播后 answer 应被接管（is_playing=false）: %d %v", status, answerStatus)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("课程试听期间学生作答轨应被临时静音（防与材料同刻出声）")
	}
	status, stopReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref",
		map[string]any{"session_id": "material-audition-ae-2"})
	if status != http.StatusOK || stopReceipt["command"] != "audition.stop_ref" {
		t.Fatalf("stop_ref 应 200: %d %v", status, stopReceipt)
	}
	if answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("stop_ref 后学生作答轨应按记录恢复可闻（不留永久静音）")
	}
	// 恢复后 answer 可再起播（不被自己的静音记录困住）。
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("stop 后 answer 再起播应 200，got %d %v", status, receipt)
	}
}

// TestAuditionAnswerExclusiveAnswerThenLegacy：answer 在响 → legacy 材料起播：先停
// answer；legacy 也走同一互斥（双向停止覆盖三条起播路径的两两方向）。
func TestAuditionAnswerExclusiveAnswerThenLegacy(t *testing.T) {
	stub, kernel, projectPath, uuid, planPath := answerExclusiveTestServer(t, true)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer 起播应 200，got %d %v", status, receipt)
	}
	status, materialReceipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(planPath, "n-audio"))
	if status != http.StatusOK || materialReceipt["ok"] != true {
		t.Fatalf("legacy 材料起播应 200/ok，got %d %v", status, materialReceipt)
	}
	assertStopBeforePlay(t, kernel.auditionExclusiveKernel, "answer→legacy")
	status, answerStatus := chatAuditionPost(t, stub, "/agent/legame/audition/status",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || answerStatus["is_playing"] != false {
		t.Fatalf("legacy 起播后 answer 应被接管（is_playing=false）: %d %v", status, answerStatus)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("legacy 试听期间学生作答轨应被临时静音")
	}
}

// TestAuditionAnswerExclusiveLegacyThenAnswer：legacy 材料在响 → answer 起播：先停
// 材料（状态翻 stopped），材料装配轨静音、作答轨可闻。
func TestAuditionAnswerExclusiveLegacyThenAnswer(t *testing.T) {
	stub, kernel, projectPath, uuid, planPath := answerExclusiveTestServer(t, true)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	status, materialReceipt := materialPost(t, stub, "/agent/legame/audition/material",
		materialBody(planPath, "n-audio"))
	if status != http.StatusOK || materialReceipt["ok"] != true {
		t.Fatalf("legacy 材料起播应 200/ok，got %d %v", status, materialReceipt)
	}
	materialTrackID, _ := materialReceipt["track_id"].(string)
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer 起播应 200，got %d %v", status, receipt)
	}
	assertStopBeforePlay(t, kernel.auditionExclusiveKernel, "legacy→answer")
	status, materialStatus := materialPost(t, stub, "/agent/legame/audition/material/status",
		materialBody(planPath, "n-audio"))
	if status != http.StatusOK || materialStatus["is_playing"] != false {
		t.Fatalf("被接管的 legacy 材料应 is_playing=false: %d %v", status, materialStatus)
	}
	if muted, found := kernel.trackMute(materialTrackID); !found || !muted {
		t.Fatalf("answer 起播后材料试听轨应静音：track=%s muted=%v found=%v", materialTrackID, muted, found)
	}
	if answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("answer 返听不得静音学生作答轨")
	}
}

// TestAuditionAnswerStopSilencesAll：answer stop 停的是全局 transport——课程会话也翻
// stopped（不给「状态说在响、实际无声」留口）；stop/status 仍幂等。
func TestAuditionAnswerStopSilencesAll(t *testing.T) {
	stub, kernel, projectPath, uuid, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ae-3", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("课程起播失败: %d %v", status, receipt)
	}
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer 起播失败: %d %v", status, receipt)
	}
	status, stopReceipt := chatAuditionPost(t, stub, "/agent/legame/audition/stop",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || stopReceipt["is_playing"] != false {
		t.Fatalf("answer stop 应 200/is_playing=false，got %d %v", status, stopReceipt)
	}
	status, courseStatus := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ae-3"})
	if status != http.StatusOK || courseAuditionSessionOf(t, courseStatus)["status"] != "stopped" {
		t.Fatalf("answer stop 后课程会话应 stopped: %d %v", status, courseStatus)
	}
	if status, _ := chatAuditionPost(t, stub, "/agent/legame/audition/stop",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("重复 answer stop 应幂等 200，got %d", status)
	}
}

// TestAuditionAnswerSwitchFXKeepsExclusive：answer switch_fx 仍是（重）起播——先停
// 课程材料，回执形状（new_plugin_id/is_playing/commands）不变。
func TestAuditionAnswerSwitchFXKeepsExclusive(t *testing.T) {
	stub, kernel, projectPath, uuid, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer 起播应 200，got %d %v", status, receipt)
	}
	// 课程材料一度起播（会接管 answer）；再 switch_fx → 课程必须被停。
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ae-4", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("课程起播失败: %d %v", status, receipt)
	}
	body := chatAuditionIdentity(projectPath, uuid, "p1")
	body["fx_plugin_identifier"] = "VST3-Pro-R-4a9c6a0"
	status, switchReceipt := chatAuditionPost(t, stub, "/agent/legame/audition/switch_fx", body)
	if status != http.StatusOK {
		t.Fatalf("answer switch_fx 应 200（不吞），got %d %v", status, switchReceipt)
	}
	if switchReceipt["new_plugin_id"] == nil || switchReceipt["is_playing"] != true {
		t.Fatalf("answer switch_fx 回执形状变：%v", switchReceipt)
	}
	assertStopBeforePlay(t, kernel.auditionExclusiveKernel, "course→answer(switch_fx)")
	status, courseStatus := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref",
		map[string]any{"session_id": "material-audition-ae-4"})
	if status != http.StatusOK || courseAuditionSessionOf(t, courseStatus)["status"] != "stopped" {
		t.Fatalf("switch_fx 后课程会话应 stopped: %d %v", status, courseStatus)
	}
	if !strings.Contains(strings.Join(kernel.sequence(), ","), "rack_add_node") {
		t.Fatalf("switch_fx 应挂上新 FX：%v", kernel.sequence())
	}
}

// TestAuditionAnswerMuteRecordSurvivesReplay：课程同 ref 重播时作答轨已静音 → 幂等
// 跳过静音下发，但旧记录必须并回，否则 stop_ref 恢复漏轨（作答轨永久静音）。
func TestAuditionAnswerMuteRecordSurvivesReplay(t *testing.T) {
	stub, kernel, _, _, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	body := map[string]any{"session_id": "material-audition-ae-6", "ref": "audio-ref"}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", body); status != http.StatusOK {
		t.Fatalf("课程首次起播失败: %d %v", status, receipt)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("首次试听期间作答轨应临时静音")
	}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", body); status != http.StatusOK {
		t.Fatalf("课程同 ref 重播失败: %d %v", status, receipt)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("重播期间作答轨应保持临时静音")
	}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref",
		map[string]any{"session_id": "material-audition-ae-6"}); status != http.StatusOK {
		t.Fatalf("stop_ref 失败: %d %v", status, receipt)
	}
	if answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("重播后 stop_ref 仍须按并回后的记录恢复作答轨可闻（不得永久静音）")
	}
}

// TestAuditionAnswerMuteRecordSurvivesSwitchFX：legacy switch_fx 重播后记录同样保留，
// stop 时恢复作答轨可闻。
func TestAuditionAnswerMuteRecordSurvivesSwitchFX(t *testing.T) {
	stub, kernel, _, _, planPath := answerExclusiveTestServer(t, true)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	body := materialBody(planPath, "n-audio")
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material", body); status != http.StatusOK {
		t.Fatalf("legacy 材料起播失败: %d %v", status, receipt)
	}
	switchBody := materialBody(planPath, "n-audio")
	switchBody["fx_plugin_identifier"] = "VST3-Pro-R-4a9c6a0"
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material/switch_fx", switchBody); status != http.StatusOK {
		t.Fatalf("legacy switch_fx 失败: %d %v", status, receipt)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("switch_fx 重播期间作答轨应保持临时静音")
	}
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material/stop", body); status != http.StatusOK {
		t.Fatalf("legacy stop 失败: %d %v", status, receipt)
	}
	if answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("switch_fx 后 stop 仍须恢复作答轨可闻（记录不得被重播覆盖丢失）")
	}}

// TestAuditionAnswerTrackMuteClosedSetOnly：课程试听只临时静音名字闭集内的学生作答轨，
// 课程/工程自己的轨（如「主旋律」）静音态不由试听改写（A6 台账口径）。
func TestAuditionAnswerTrackMuteClosedSetOnly(t *testing.T) {
	stub, kernel, _, _, _ := answerExclusiveTestServer(t, false)
	kernel.seedAnswerTrack("trk-answer-1", "答题一")
	kernel.seedAnswerTrack("trk-melody-1", "主旋律")
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-ae-5", "ref": "audio-ref"}); status != http.StatusOK {
		t.Fatalf("课程起播失败: %d %v", status, receipt)
	}
	if !answerTrackState(t, kernel, "trk-answer-1") {
		t.Fatalf("闭集内作答轨（答题一）试听期间应临时静音")
	}
	if answerTrackState(t, kernel, "trk-melody-1") {
		t.Fatalf("闭集外课程轨（主旋律）静音态不得被课程试听改写")
	}
	if lastPlay := kernel.lastIndex("play"); lastPlay < 0 {
		t.Fatalf("课程试听应下发 play：%v", kernel.sequence())
	}
}
