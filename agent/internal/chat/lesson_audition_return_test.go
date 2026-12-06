package chat

// 606 S3a：返听运行时端点（/agent/legame/audition/*）红→绿测试。
// 形态：POST answer（课程线 AnswerClip 定位→乐器+10 参读回→秒窗 loop/seek/play）/
// stop / status / switch_fx；失败码中文可读；全程零 start_render、零 audition.play_material。
// 测试卫生：零进程、零 LLM、零真栈（假 send + fake clip reader + httptest）。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/pluginstate"
)

// chatAuditionCourse 实践步课：p1 实践一（答题一/窗口 [0,8] 拍，4/4 → 8 拍=80bpm 下 6 秒）。
func chatAuditionCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "p1", Kind: lessonrun.KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// chatAuditionClipReader 是答题片段行读缝 fake（窗口匹配 0–8 拍）。
type chatAuditionClipReader struct {
	rows []lessonrun.AnswerClipRow
}

func (f *chatAuditionClipReader) AnswerTrackClips(t lessonrun.PresetTarget, track string) ([]lessonrun.AnswerClipRow, error) {
	return append([]lessonrun.AnswerClipRow(nil), f.rows...), nil
}

// chatAuditionKernel 是内核命令面假实现：记录命令序 + 脚本化回执。
type chatAuditionKernel struct {
	mu               sync.Mutex
	commands         []map[string]any
	deletePluginFail bool
	clipMissing      bool
	// 607 S3b：工程轨面（material/已有轨来源按名定位用；nil=556 课程线固定假面）。
	tracks []any
	// 613-D 课程默认乐器（Juicy SF + GeneralUser GS）假面：插件状态/程序列表/参数回执。
	// stateAttr 为空时 get_plugin_state 返回 error（未声明音色库的旧路径不应走到这里）。
	stateAttr       string
	stateGets       int
	stateSets       []string
	programNames    []string
	factoryPrograms bool
	paramCalls      []map[string]any
	// 引擎 AnswerClip 用 fake reader；这里 fake send 主要服务 tempo 读取（get_project_state）、
	// rack_add_node/set_plugin_param/transport 与 Observe。
}

func (f *chatAuditionKernel) send(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	f.mu.Lock()
	f.commands = append(f.commands, cmd)
	f.mu.Unlock()
	name, _ := cmd["cmd"].(string)
	switch name {
	case "get_project_state":
		clips := []any{}
		if !f.clipMissing {
			clips = append(clips, map[string]any{
				"id": "clip-answer-1", "track_id": "trk-answer-1", "clip_type": "midi",
				"start_beat": 0.0, "length_beats": 8.0,
			})
		}
		tracks := f.tracks
		if tracks == nil {
			tracks = []any{map[string]any{"track_id": "trk-answer-1", "track_name": "答题一", "track_type": "hybrid", "muted": false}}
		}
		return map[string]any{"status": "ok", "state": map[string]any{
			"music_context": map[string]any{"tempo_bpm": 80.0},
			"tracks":        tracks,
			"clips":         clips,
		}}, nil
	case "add_track":
		return map[string]any{"status": "ok", "track_id": "trk-material-1", "track_name": "Track 1"}, nil
	case "rename_track":
		return map[string]any{"status": "ok", "track_id": cmd["track_id"], "track_name": cmd["name"]}, nil
	case "import_media_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-audio-1", "track_id": cmd["track_id"], "length": 4.0}, nil
	case "import_midi_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-midi-1", "track_id": cmd["track_id"], "length_seconds": 3.0, "note_count": 8}, nil
	case "rack_add_node":
		id := "plugin-mount-1"
		if strings.Contains(fmt.Sprint(cmd["plugin_identifier"]), "Pro-") {
			id = "plugin-fx-1"
		}
		return map[string]any{"status": "ok", "plugin_id": id, "node_id": id}, nil
	case "get_plugin_state":
		f.mu.Lock()
		f.stateGets++
		attr := f.stateAttr
		f.mu.Unlock()
		if attr == "" {
			return map[string]any{"status": "error", "code": "state_unavailable", "message": "no state fixture"}, nil
		}
		return map[string]any{
			"status": "ok", "state_base64": attr, "state_encoding": "juce-memoryblock-base64",
		}, nil
	case "set_plugin_state":
		attr, _ := cmd["state_base64"].(string)
		decoded, decodeErr := pluginstate.DecodeJUCEBase64(attr)
		if decodeErr != nil {
			return map[string]any{"status": "error", "code": "state_invalid", "message": decodeErr.Error()}, nil
		}
		f.mu.Lock()
		f.stateSets = append(f.stateSets, attr)
		f.mu.Unlock()
		return map[string]any{"status": "ok", "bytes_applied": len(decoded), "readback_size_bytes": len(decoded)}, nil
	case "plugin_list_programs":
		f.mu.Lock()
		names := append([]string(nil), f.programNames...)
		factory := f.factoryPrograms
		f.mu.Unlock()
		if len(names) == 0 {
			names = []string{"Grand Piano"}
		}
		programs := make([]any, 0, len(names))
		if factory {
			for index := 0; index < 3; index++ {
				programs = append(programs, map[string]any{"index": index, "name": fmt.Sprintf("Preset %d", index)})
			}
		} else {
			for index, programName := range names {
				programs = append(programs, map[string]any{"index": index, "name": programName})
			}
		}
		return map[string]any{"status": "ok", "programs": programs}, nil
	case "set_plugin_param":
		f.mu.Lock()
		f.paramCalls = append(f.paramCalls, cmd)
		f.mu.Unlock()
		value, _ := cmd["value"].(float64)
		return map[string]any{"status": "ok", "actual_normalized_value": value}, nil
	case "transport_set_loop", "seek", "transport_clear_loop":
		return map[string]any{"status": "ok"}, nil
	case "play":
		return map[string]any{"status": "ok", "is_playing": true, "position_seconds": 0.0}, nil
	case "stop":
		return map[string]any{"status": "ok", "is_playing": false}, nil
	case "delete_plugin":
		if f.deletePluginFail {
			return map[string]any{"status": "error", "code": "plugin_not_found", "message": "rack node delete unsupported"}, nil
		}
		return map[string]any{"status": "ok"}, nil
	default:
		return map[string]any{"status": "ok"}, nil
	}
}

// paramApplyCalls 返回 set_plugin_param 调用记录（613-D 断言 bank/音色号用）。
func (f *chatAuditionKernel) paramApplyCalls() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.paramCalls...)
}

// stateSetAttr 返回 set_plugin_state 写入的状态串（613-D 断言补丁路径用）。
func (f *chatAuditionKernel) stateSetAttr() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.stateSets...)
}

// stateGetCount 返回 get_plugin_state 次数（613-D 断言补丁缓存用）。
func (f *chatAuditionKernel) stateGetCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stateGets
}

// trackMount 返回首条 rack_add_node 命令（613-D 断言插件按路径装载用）。
func (f *chatAuditionKernel) trackMount() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, cmd := range f.commands {
		if cmd["cmd"] == "rack_add_node" {
			return cmd
		}
	}
	return nil
}

func (f *chatAuditionKernel) names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.commands))
	for _, cmd := range f.commands {
		name, _ := cmd["cmd"].(string)
		out = append(out, name)
	}
	return out
}

// count 返回指定命令出现次数（材料/返听测试对账用）。
func (f *chatAuditionKernel) count(command string) int {
	n := 0
	for _, name := range f.names() {
		if name == command {
			n++
		}
	}
	return n
}

// chatAuditionTestServer 建端到端 HTTP 测试服务（四个 legame audition 路由 + fake 读缝/发送缝）。
func chatAuditionTestServer(t *testing.T, clipRows []lessonrun.AnswerClipRow) (*httptest.Server, *chatAuditionKernel, string, string) {
	t.Helper()
	engine := lessonrun.NewEngine(lessonrun.Options{Course: chatAuditionCourse()})
	engine.SetClipReader(&chatAuditionClipReader{rows: clipRows})
	kernel := &chatAuditionKernel{
		// 613-D：返听改课程默认乐器（Juicy SF + GeneralUser GS），假内核提供真实对拍
		// 状态串 + 程序列表 + 随包资源根（音色库/插件占位文件）。
		stateAttr:    soundFontReferenceStateAttr(t),
		programNames: []string{"Grand Piano", "Bright Grand Piano"},
	}
	server := &Server{
		lessonRun:                engine,
		lessonKernelSendOverride: kernel.send,
		soundFontResourcesRoot:   writeCourseTestResources(t),
	}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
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
	return stub, kernel, t.TempDir() + "/proj.vit", "uuid-audition-chat"
}

func chatAuditionPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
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

func chatAuditionIdentity(projectPath, projectUUID, stepID string) map[string]any {
	return map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "step_id": stepID}
}

func chatAuditionRows() []lessonrun.AnswerClipRow {
	return []lessonrun.AnswerClipRow{
		{ID: "clip-answer-1", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 0, LengthBeats: 8, HasLength: true},
	}
}

// TestLegameAuditionAnswerR1 钉住 R1 命令序列（613-D：答题轨返听=课程默认钢琴
// Juicy SF + GeneralUser GS）：AnswerClip→tempo→按随包路径挂默认乐器→状态补丁/
// 载入校验/bank 音色号→transport_set_loop/seek/play；回执含诊断面；零 wav 面。
func TestLegameAuditionAnswerR1(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, chatAuditionRows())
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("answer 应 200/ok，got %d %v", status, receipt)
	}
	if receipt["track_id"] != "trk-answer-1" || receipt["clip_id"] != "clip-answer-1" {
		t.Fatalf("answer 回执缺答题轨/clip: %v", receipt)
	}
	if receipt["plugin_id"] == "" || receipt["plugin_id"] == nil {
		t.Fatalf("answer 回执缺 plugin_id: %v", receipt)
	}
	if receipt["is_playing"] != true {
		t.Fatalf("answer 后应正在播放: %v", receipt)
	}
	window, _ := receipt["window_seconds"].([]any)
	if len(window) != 2 || window[0] != float64(0) || window[1] != float64(6) {
		t.Fatalf("窗口 [0,8] 拍 @80bpm 应为 [0,6] 秒，got %v", receipt["window_seconds"])
	}
	// 613-D 诊断面：默认钢琴 bank 0 / preset 2，音色库真载入（首项非 Preset N）。
	if receipt["instrument_bank"] != float64(0) || receipt["instrument_preset"] != float64(2) {
		t.Fatalf("answer 默认钢琴音色号错: bank=%v preset=%v", receipt["instrument_bank"], receipt["instrument_preset"])
	}
	if receipt["soundfont_loaded"] != true || receipt["program_name_sample"] != "Grand Piano" {
		t.Fatalf("answer 音色库装载诊断面错: %v", receipt)
	}
	if receipt["params_verified"] != float64(2) || receipt["instrument_mode"] != "plugin_path" {
		t.Fatalf("answer 参数/装载模式错: %v", receipt)
	}
	commands := kernel.names()
	joined := strings.Join(commands, ",")
	for _, want := range []string{"get_project_state", "rack_add_node", "get_plugin_state", "set_plugin_state", "plugin_list_programs"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("命令序缺 %s: %v", want, commands)
		}
	}
	if got := strings.Count(joined, "set_plugin_param"); got != 2 {
		t.Fatalf("默认钢琴应下发 bank/preset 2 个参数，got %d（命令序=%v）", got, commands)
	}
	// 挂乐器按随包绝对路径（plugin_path 形态），并真的把解析后的音色库路径写进状态块。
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
		t.Fatalf("状态块 soundFont/path=%q（期望随包 soundfonts/GeneralUser-GS.sf2）", patchedPath)
	}
	// loop/seek/play 顺序必须在状态接线之后（尾部 3 条）。
	tail := commands[len(commands)-3:]
	if strings.Join(tail, ",") != "transport_set_loop,seek,play" {
		t.Fatalf("播放命令序应为 transport_set_loop,seek,play（尾部），got %v", commands)
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestLegameAuditionAnswerNoClipFailsHonest 无匹配 clip → 409 + 中文「还没有内容」。
func TestLegameAuditionAnswerNoClipFailsHonest(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, nil)
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusConflict {
		t.Fatalf("无 clip 应 409，got %d %v", status, receipt)
	}
	errEnvelope, _ := receipt["error"].(map[string]any)
	code, _ := errEnvelope["code"].(string)
	message, _ := errEnvelope["message"].(string)
	if code != "answer_clip_not_found" {
		t.Fatalf("失败码应为 answer_clip_not_found，got %q", code)
	}
	if !strings.Contains(message, "还没有") {
		t.Fatalf("失败消息须中文可读（还没有内容），got %q", message)
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("无 clip 不得下发任何内核命令（got %v）", kernel.names())
	}
}

// TestLegameAuditionAnswerMissingIdentity 身份/步号缺失 → 400 中文。
func TestLegameAuditionAnswerMissingIdentity(t *testing.T) {
	stub, _, _, _ := chatAuditionTestServer(t, chatAuditionRows())
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer", map[string]any{"step_id": "p1"})
	if status != http.StatusBadRequest {
		t.Fatalf("缺工程身份应 400，got %d %v", status, receipt)
	}
}

// TestLegameAuditionStopStatusIdempotent stop 幂等 + status 反映最近一次状态。
func TestLegameAuditionStopStatusIdempotent(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, chatAuditionRows())
	body := chatAuditionIdentity(projectPath, uuid, "p1")
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer", body); status != http.StatusOK {
		t.Fatalf("answer: %d %v", status, receipt)
	}
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/status", body)
	if status != http.StatusOK || receipt["active"] != true || receipt["is_playing"] != true {
		t.Fatalf("播放中 status 应 active/is_playing=true，got %d %v", status, receipt)
	}
	status, receipt = chatAuditionPost(t, stub, "/agent/legame/audition/stop", body)
	if status != http.StatusOK || receipt["is_playing"] != false {
		t.Fatalf("stop 应 200/is_playing=false，got %d %v", status, receipt)
	}
	// 幂等：再 stop 仍 200。
	if status, _ := chatAuditionPost(t, stub, "/agent/legame/audition/stop", body); status != http.StatusOK {
		t.Fatalf("重复 stop 应幂等 200，got %d", status)
	}
	status, receipt = chatAuditionPost(t, stub, "/agent/legame/audition/status", body)
	if status != http.StatusOK || receipt["is_playing"] != false {
		t.Fatalf("stop 后 status is_playing 应 false，got %d %v", status, receipt)
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：stop 后还会恢复试听期间关掉的 click（set_click），
	// 故命令尾不再是 transport_clear_loop；这里改为断言 stop→transport_clear_loop 顺序。
	names := kernel.names()
	lastStop, lastClear := -1, -1
	for i, name := range names {
		switch name {
		case "stop":
			lastStop = i
		case "transport_clear_loop":
			lastClear = i
		}
	}
	if lastStop < 0 || lastClear < 0 || lastClear < lastStop {
		t.Fatalf("stop 命令序应含 stop→transport_clear_loop: %v", names)
	}
}

// TestLegameAuditionSwitchFXDegraded 删节点不可用 → 停播换 FX 再播 + degraded 回执写明。
func TestLegameAuditionSwitchFXDegraded(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, chatAuditionRows())
	body := chatAuditionIdentity(projectPath, uuid, "p1")
	body["fx_plugin_identifier"] = "VST3-Pro-R-4a9c6a0"
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer", chatAuditionIdentity(projectPath, uuid, "p1")); status != http.StatusOK {
		t.Fatalf("answer: %d %v", status, receipt)
	}
	// 先挂上第一条 FX（成功路径），让 state 有可替换的尾部 FX。
	if status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/switch_fx", body); status != http.StatusOK || receipt["degraded"] == true {
		t.Fatalf("首次 switch_fx 应成功挂 FX: %d %v", status, receipt)
	}
	// 再切一条 FX，且内核 delete_plugin 不可用 → 降级保留旧 FX + 挂新 FX + 回执写明。
	kernel.deletePluginFail = true
	body["fx_plugin_identifier"] = "VST3-Pro-Q-1"
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/switch_fx", body)
	if status != http.StatusOK {
		t.Fatalf("switch_fx 应 200（降级不吞），got %d %v", status, receipt)
	}
	if receipt["degraded"] != true || receipt["degraded_reason"] == "" {
		t.Fatalf("删节点失败须 degraded=true + 原因：%v", receipt)
	}
	if receipt["new_plugin_id"] == nil || receipt["new_plugin_id"] == "" {
		t.Fatalf("switch_fx 须挂上新 FX：%v", receipt)
	}
	if receipt["is_playing"] != true {
		t.Fatalf("切换后应继续播放：%v", receipt)
	}
}

// TestLegameAuditionZeroWavFaces 端点全链零 start_render/零 audition.play_material。
func TestLegameAuditionZeroWavFaces(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, chatAuditionRows())
	body := chatAuditionIdentity(projectPath, uuid, "p1")
	if status, _ := chatAuditionPost(t, stub, "/agent/legame/audition/answer", body); status != http.StatusOK {
		t.Fatalf("answer failed")
	}
	if status, _ := chatAuditionPost(t, stub, "/agent/legame/audition/stop", body); status != http.StatusOK {
		t.Fatalf("stop failed")
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

func assertChatAuditionNoWavFaces(t *testing.T, kernel *chatAuditionKernel) {
	t.Helper()
	for _, name := range kernel.names() {
		if name == "start_render" {
			t.Fatalf("返听产品路径不得 start_render（wav 只作可选测量/导出）")
		}
		if strings.HasPrefix(name, "audition.") {
			t.Fatalf("返听不得走 audition.play_material 文件面（命令=%s）", name)
		}
	}
}
