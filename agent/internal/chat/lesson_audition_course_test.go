package chat

// 608 S4：课程材料试听端点（/agent/lesson/audition/{play,stop,status}_ref +
// /agent/legame/audition/course 别名）测试。
// 装置：fake ref→源解析器 + 假内核发送缝 + httptest；零栈、零渲染、零 wav 面。
// 覆盖：MIDI 优先（Surge+10 参读回）/音频兜底（无乐器+窗口）/缺源 404/
// 题库未就绪 503/stop·status 按 ref 隔离/播尽自动收尾/交叉起播互斥披露/零 wav。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/pluginstate"
)

// fakeCourseAuditionResolver 是 ref→源解析缝的零栈替身。
type fakeCourseAuditionResolver struct {
	sources map[string]lessonbank.CourseAuditionSource
	err     error
}

func (f *fakeCourseAuditionResolver) ResolveCourseAuditionSource(ref string) (lessonbank.CourseAuditionSource, error) {
	if f.err != nil {
		return lessonbank.CourseAuditionSource{}, f.err
	}
	source, ok := f.sources[ref]
	if !ok {
		return lessonbank.CourseAuditionSource{}, &lessonrun.Error{
			Code:    lessonrun.ErrCodeCourseAuditionSourceMissing,
			Message: "材料 ref " + ref + " 无 MIDI/音频源",
		}
	}
	return source, nil
}

// courseAuditionTestServer 建课程材料试听端点 httptest 服务（613-D：课程默认乐器
// 假内核状态/程序面 + 随包资源根占位件）。
func courseAuditionTestServer(t *testing.T, resolver *fakeCourseAuditionResolver) (*httptest.Server, *chatAuditionKernel) {
	t.Helper()
	kernel := &chatAuditionKernel{
		stateAttr:    soundFontReferenceStateAttr(t),
		programNames: []string{"Grand Piano", "Bright Grand Piano"},
	}
	server := &Server{
		lessonKernelSendOverride: kernel.send,
		courseAuditionResolver:   resolver,
		soundFontResourcesRoot:   writeCourseTestResources(t),
	}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/audition/play_ref", "/agent/legame/audition/course":
			server.handleCourseAuditionPlay(w, r)
		case "/agent/lesson/audition/stop_ref":
			server.handleCourseAuditionStop(w, r)
		case "/agent/lesson/audition/status_ref":
			server.handleCourseAuditionStatus(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, kernel
}

func courseAuditionResolverFixture() *fakeCourseAuditionResolver {
	return &fakeCourseAuditionResolver{sources: map[string]lessonbank.CourseAuditionSource{
		"midi-ref":  {Ref: "midi-ref", Kind: lessonbank.CourseAuditionSourceMIDI, FilePath: "D:/design/assets/midi/midi-ref.mid"},
		"audio-ref": {Ref: "audio-ref", Kind: lessonbank.CourseAuditionSourceAudio, FilePath: "D:/design/assets/wav/audio-ref.wav"},
	}}
}

func courseAuditionPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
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

func courseAuditionSessionOf(t *testing.T, receipt map[string]any) map[string]any {
	t.Helper()
	if receipt["status"] != "ok" {
		t.Fatalf("回执应 status=ok: %v", receipt)
	}
	session, _ := receipt["session"].(map[string]any)
	if session == nil {
		t.Fatalf("回执缺 session: %v", receipt)
	}
	return session
}

// TestCourseAuditionPlayMIDI MIDI ref（613-D）：装配 MIDI 轨 + 课程默认钢琴
// （Juicy SF + GeneralUser GS 0/2）＋ 状态补丁/载入校验/bank 音色号 + 播放。
func TestCourseAuditionPlayMIDI(t *testing.T) {
	stub, kernel := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-s1", "ref": "midi-ref", "context": "teach"})
	if status != http.StatusOK {
		t.Fatalf("play_ref(midi) 应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if receipt["command"] != "audition.play_ref" || session["status"] != "playing" || session["source_kind"] != "midi" {
		t.Fatalf("midi 回执形状错: %v", receipt)
	}
	plane, _ := session["audition_preview_plane"].(map[string]any)
	if plane["audio_is_playing"] != true || plane["audition_node_mode"] != "daw_track" {
		t.Fatalf("plane 披露错: %v", session["audition_preview_plane"])
	}
	if session["plugin_id"] == "" || session["track_id"] == "" || session["clip_id"] == "" {
		t.Fatalf("midi DAW 轨/乐器披露错: %v", session)
	}
	if session["produces_audio_asset"] != false {
		t.Fatalf("课程试听不得产 wav")
	}
	// 613-D 诊断面：默认钢琴 bank 0 / preset 2；音色库真载入（首项非 Preset N）。
	if session["instrument_bank"] != float64(0) || session["instrument_preset"] != float64(2) {
		t.Fatalf("默认钢琴音色号错: bank=%v preset=%v", session["instrument_bank"], session["instrument_preset"])
	}
	if session["params_verified"] != float64(2) || session["soundfont_loaded"] != true || session["program_name_sample"] != "Grand Piano" {
		t.Fatalf("音色库装载诊断面错: %v", session)
	}
	if session["soundfont_cache_hit"] != false {
		t.Fatalf("首次装载 soundfont_cache_hit 应为 false: %v", session["soundfont_cache_hit"])
	}
	names := kernel.names()
	joined := strings.Join(names, ",")
	if !strings.Contains(joined, "add_track,rename_track,import_midi_to_track") {
		t.Fatalf("midi 装配命令序=%v", names)
	}
	// 装配后按 613-C 链：按随包路径挂插件 → get/set 状态 → 程序列表 → bank/音色号。
	for _, want := range []string{"rack_add_node", "get_plugin_state", "set_plugin_state", "plugin_list_programs"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("命令序缺 %s: %v", want, names)
		}
	}
	if got := kernel.count("set_plugin_param"); got != 2 {
		t.Fatalf("默认钢琴应下发 bank/preset 2 个参数，got %d（命令序=%v）", got, names)
	}
	mount := kernel.trackMount()
	pluginPath, _ := mount["plugin_path"].(string)
	if !strings.HasSuffix(filepath.ToSlash(pluginPath), "vst3/juicysfplugin.vst3") {
		t.Fatalf("rack_add_node plugin_path=%q（期望随包 vst3/juicysfplugin.vst3）", pluginPath)
	}
	stateSets := kernel.stateSetAttr()
	if len(stateSets) != 1 {
		t.Fatalf("set_plugin_state 次数=%d（期望 1）", len(stateSets))
	}
	patchedPath, err := pluginstate.SoundFontPath(stateSets[0])
	if err != nil {
		t.Fatalf("set_plugin_state 状态块无法解码: %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(patchedPath), "soundfonts/GeneralUser-GS.sf2") {
		t.Fatalf("状态块 soundFont/path=%q（期望随包音色库）", patchedPath)
	}
	if mount["cmd"] != "rack_add_node" || mount["auto_connect"] != true {
		t.Fatalf("rack_add_node 命令面错: %v", mount)
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestCourseAuditionPlayAudioWindow 音频 ref：无乐器 + payload 秒窗原样保留。
func TestCourseAuditionPlayAudioWindow(t *testing.T) {
	stub, kernel := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-s2", "ref": "audio-ref", "context": "practice",
		"start_seconds": 1.0, "duration_seconds": 2.0,
	})
	if status != http.StatusOK {
		t.Fatalf("play_ref(audio) 应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["source_kind"] != "audio" || session["plugin_id"] != "" || session["params_verified"] != float64(0) {
		t.Fatalf("audio 材料不应挂乐器: %v", session)
	}
	rangeMap, _ := session["playback_range"].(map[string]any)
	if rangeMap["effective_start_seconds"] != float64(1) || rangeMap["effective_duration_seconds"] != float64(2) {
		t.Fatalf("音频窗口应保留 [1,3]: %v", rangeMap)
	}
	names := kernel.names()
	if !strings.Contains(strings.Join(names, ","), "import_media_to_track") || kernel.count("set_plugin_param") != 0 {
		t.Fatalf("audio 装配命令序=%v", names)
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestCourseAuditionSourceMissingFailHonest 缺源 → 404 course_audition_source_missing。
func TestCourseAuditionSourceMissingFailHonest(t *testing.T) {
	stub, _ := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-s3", "ref": "no-such-ref"})
	if status != http.StatusNotFound {
		t.Fatalf("缺源应 404，got %d %v", status, receipt)
	}
	if receipt["status"] != "error" || receipt["code"] != lessonrun.ErrCodeCourseAuditionSourceMissing {
		t.Fatalf("缺源失败码错: %v", receipt)
	}
	if !strings.Contains(receipt["message"].(string), "材料试听不可用") {
		t.Fatalf("缺源应中文可读: %v", receipt["message"])
	}
}

// TestCourseAuditionMissingRefValidation 请求缺 ref → 400（不再接受 wav 路径捷径）。
func TestCourseAuditionMissingRefValidation(t *testing.T) {
	stub, _ := courseAuditionTestServer(t, courseAuditionResolverFixture())
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-s4", "audio_file_path": "D:/x.wav",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("缺 ref 应 400，got %d %v", status, receipt)
	}
}

// TestCourseAuditionStopStatusByRef 播放→status playing→stop→status stopped；未知会话 409。
func TestCourseAuditionStopStatusByRef(t *testing.T) {
	stub, _ := courseAuditionTestServer(t, courseAuditionResolverFixture())
	playBody := map[string]any{"session_id": "material-audition-s5", "ref": "midi-ref"}
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref", playBody); status != http.StatusOK {
		t.Fatalf("起播失败: %d %v", status, receipt)
	}
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref", map[string]any{"session_id": "material-audition-s5"})
	if status != http.StatusOK {
		t.Fatalf("status 应 200: %d %v", status, receipt)
	}
	if session := courseAuditionSessionOf(t, receipt); session["status"] != "playing" {
		t.Fatalf("播放中 status=%v", session["status"])
	}
	status, stopReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref", map[string]any{"session_id": "material-audition-s5"})
	if status != http.StatusOK || stopReceipt["command"] != "audition.stop_ref" {
		t.Fatalf("stop 应 200: %d %v", status, stopReceipt)
	}
	if session := courseAuditionSessionOf(t, stopReceipt); session["status"] != "stopped" {
		t.Fatalf("stop 后应 stopped: %v", session["status"])
	}
	status, statusReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref", map[string]any{"session_id": "material-audition-s5"})
	if status != http.StatusOK || courseAuditionSessionOf(t, statusReceipt)["status"] != "stopped" {
		t.Fatalf("stop 后 status 应 stopped: %d %v", status, statusReceipt)
	}
	status, unknown := courseAuditionPost(t, stub, "/agent/lesson/audition/stop_ref", map[string]any{"session_id": "material-audition-nope"})
	if status != http.StatusConflict || unknown["code"] != "session_not_found" {
		t.Fatalf("未知会话 stop 应 409 session_not_found: %d %v", status, unknown)
	}
}

// TestCourseAuditionCrossRefInterrupt 交叉起播：旧 ref 停止 + 新回执披露 interrupted_session_id。
func TestCourseAuditionCrossRefInterrupt(t *testing.T) {
	stub, _ := courseAuditionTestServer(t, courseAuditionResolverFixture())
	if status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-a", "ref": "midi-ref"}); status != http.StatusOK {
		t.Fatalf("起播 A 失败: %d %v", status, receipt)
	}
	status, receipt := courseAuditionPost(t, stub, "/agent/lesson/audition/play_ref",
		map[string]any{"session_id": "material-audition-b", "ref": "audio-ref"})
	if status != http.StatusOK {
		t.Fatalf("起播 B 失败: %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["interrupted_session_id"] != "material-audition-a" {
		t.Fatalf("交叉起播应披露被接管会话: %v", session["interrupted_session_id"])
	}
	status, statusReceipt := courseAuditionPost(t, stub, "/agent/lesson/audition/status_ref", map[string]any{"session_id": "material-audition-a"})
	if status != http.StatusOK || courseAuditionSessionOf(t, statusReceipt)["status"] != "stopped" {
		t.Fatalf("旧会话应 stopped: %d %v", status, statusReceipt)
	}
}

// TestCourseAuditionPlayedOutAutoStops 播尽（窗口时长+余量已过）→ status 主动 stop 收尾。
func TestCourseAuditionPlayedOutAutoStops(t *testing.T) {
	// 用短窗（0.2s）+ 真实等待触发「播尽自动收尾」路径（不改产品时钟）。
	stub2, _ := courseAuditionTestServer(t, courseAuditionResolverFixture())
	if status, receipt := courseAuditionPost(t, stub2, "/agent/lesson/audition/play_ref", map[string]any{
		"session_id": "material-audition-s7", "ref": "audio-ref", "start_seconds": 0.0, "duration_seconds": 0.2,
	}); status != http.StatusOK {
		t.Fatalf("起播短窗失败: %d %v", status, receipt)
	}
	time.Sleep(600 * time.Millisecond)
	status, receipt := courseAuditionPost(t, stub2, "/agent/lesson/audition/status_ref", map[string]any{"session_id": "material-audition-s7"})
	if status != http.StatusOK {
		t.Fatalf("播尽 status 应 200: %d %v", status, receipt)
	}
	if session := courseAuditionSessionOf(t, receipt); session["status"] != "stopped" {
		t.Fatalf("播尽应 stopped: %v", session["status"])
	}
}

// TestCourseAuditionKernelUnavailable 发送缝未接 → 503（不假装可听）。
func TestCourseAuditionKernelUnavailable(t *testing.T) {
	server := &Server{courseAuditionResolver: courseAuditionResolverFixture()}
	stub := httptest.NewServer(http.HandlerFunc(server.handleCourseAuditionPlay))
	t.Cleanup(stub.Close)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "s", "ref": "midi-ref"})
	if status != http.StatusServiceUnavailable || receipt["code"] != "audition_kernel_unavailable" {
		t.Fatalf("缺内核缝应 503: %d %v", status, receipt)
	}
}
