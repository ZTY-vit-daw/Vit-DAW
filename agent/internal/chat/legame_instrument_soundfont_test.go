package chat

// 613-C INSTRUMENT-WIRING-1 运行时接线测试（零栈：temp 侧车 + 假内核发送缝 + httptest）。
//
// 覆盖卡「运行时接线 / 缓存 / 路径解析 / 诊断」四节：
//   - 带 soundfont 的乐器：get_plugin_state → 补丁 → set_plugin_state → 程序列表校验
//     （首项非 Preset N）→ set_plugin_param 设 bank/音色号 → 播放；回执带头
//     soundfont_loaded / program_name_sample / soundfont_path；
//   - 缓存：同一 (插件引用, 音色库绝对路径) 第二次只做 set（get/patch 命中缓存）；
//     音色库 mtime 变化 → 缓存失效重取；
//   - 失败不静默：音色库文件缺失（两处候选都报）= 422；布局不支持 / 音色库没载入 /
//     参数不可应用 = 503；失败一律不播放；
//   - 缺省（乐器不带 soundfont）= 旧行为不变（零 get_plugin_state）。
//
// 假内核的 state 用 613 lead 真栈对拍工件的真实 state 属性（Pluginstate 黄金测试
// 同一份原串），保证补丁在真实布局上走通；不连内核、不启动栈。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/pluginstate"
)

const soundFontTestPluginToken = "VST3-juicysfplugin-8ae6639a-a9d34973"

// soundFontReferenceStateAttr 取 613 lead 真栈工件的真实 state 属性（黄金测试同源）。
func soundFontReferenceStateAttr(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "..", "coord", "runs", "613-INSTRUMENT-PLUGIN-SELECTION-1", "lead-renders", "probe_full.crafted.doremi.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 613 参考工件失败: %v", err)
	}
	match := regexp.MustCompile(`\bstate="([^"]*)"`).FindSubmatch(data)
	if match == nil {
		t.Fatalf("参考工件没有插件 state 属性")
	}
	return string(match[1])
}

// soundFontKernel 是音色库接线的假内核（只实现材料试听 + 状态/程序/参数命令）。
type soundFontKernel struct {
	mu            sync.Mutex
	commands      []map[string]any
	stateAttr     string
	stateGets     int
	stateSets     []string
	paramCalls    []map[string]any
	programNames  []string
	factoryPrgm   bool
	knownParams   map[string]string
	trackListName string
}

func newSoundFontKernel(t *testing.T) *soundFontKernel {
	t.Helper()
	return &soundFontKernel{
		stateAttr:     soundFontReferenceStateAttr(t),
		programNames:  []string{"Grand Piano", "Bright Grand Piano"},
		trackListName: "已有音色库轨",
		knownParams: map[string]string{
			"3016252":    "which bank is selected in the soundfont",
			"1167385311": "which patch (aka patch, program, instrument) is selected in the soundfont",
			"1886548852": "Program",
		},
	}
}

func (f *soundFontKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	f.mu.Lock()
	f.commands = append(f.commands, cmd)
	f.mu.Unlock()
	switch name {
	case "get_project_state":
		tracks := []any{}
		if f.trackListName != "" {
			tracks = append(tracks, map[string]any{"track_id": "trk-existing-1", "track_name": f.trackListName, "muted": false})
		}
		return map[string]any{"status": "ok", "state": map[string]any{"tracks": tracks, "clips": []any{}}}, nil
	case "add_track":
		return map[string]any{"status": "ok", "track_id": "trk-sf-1"}, nil
	case "rename_track":
		return map[string]any{"status": "ok"}, nil
	case "import_midi_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-sf-1", "length_seconds": 3.0}, nil
	case "import_media_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-audio-1", "length": 4.0}, nil
	case "rack_add_node":
		identifier, _ := cmd["plugin_identifier"].(string)
		pluginID := "plugin-juicy-1"
		if strings.Contains(identifier, "Pro-") {
			pluginID = "plugin-fx-1"
		}
		return map[string]any{"status": "ok", "plugin_id": pluginID, "node_id": pluginID}, nil
	case "get_plugin_state":
		f.mu.Lock()
		f.stateGets++
		attr := f.stateAttr
		f.mu.Unlock()
		decoded, err := pluginstate.DecodeJUCEBase64(attr)
		if err != nil {
			return map[string]any{"status": "error", "code": "state_invalid", "message": err.Error()}, nil
		}
		return map[string]any{
			"status": "ok", "state_base64": attr, "state_encoding": "juce-memoryblock-base64",
			"size_bytes": len(decoded),
		}, nil
	case "set_plugin_state":
		attr, _ := cmd["state_base64"].(string)
		decoded, err := pluginstate.DecodeJUCEBase64(attr)
		if err != nil {
			return map[string]any{"status": "error", "code": "state_invalid", "message": err.Error()}, nil
		}
		f.mu.Lock()
		f.stateSets = append(f.stateSets, attr)
		f.mu.Unlock()
		return map[string]any{
			"status": "ok", "bytes_applied": len(decoded), "readback_size_bytes": len(decoded),
		}, nil
	case "plugin_list_programs":
		f.mu.Lock()
		names := append([]string(nil), f.programNames...)
		factory := f.factoryPrgm
		f.mu.Unlock()
		programs := make([]any, 0, len(names))
		if factory {
			for index := 0; index < 3; index++ {
				programs = append(programs, map[string]any{"index": index, "name": fmt.Sprintf("Preset %d", index), "program_list_id": 1})
			}
		} else {
			for index, programName := range names {
				programs = append(programs, map[string]any{"index": index, "name": programName, "program_list_id": 1})
			}
		}
		return map[string]any{"status": "ok", "source": "iunitinfo", "program_count": len(programs), "programs": programs}, nil
	case "get_plugin_parameters":
		f.mu.Lock()
		rows := make([]any, 0, len(f.knownParams))
		for paramID, paramName := range f.knownParams {
			rows = append(rows, map[string]any{"param_id": paramID, "name": paramName})
		}
		f.mu.Unlock()
		return map[string]any{"status": "ok", "parameters": rows}, nil
	case "set_plugin_param":
		paramID, _ := cmd["param_id"].(string)
		f.mu.Lock()
		_, known := f.knownParams[paramID]
		if known {
			f.paramCalls = append(f.paramCalls, cmd)
		}
		f.mu.Unlock()
		if !known {
			return map[string]any{"status": "error", "code": "parameter_not_found", "message": "Parameter not found for param_id: " + paramID}, nil
		}
		return map[string]any{
			"status": "ok", "param_id": paramID, "new_normalised_value": 0.0,
			"actual_normalized_value": 0.0, "display_text": "",
		}, nil
	case "transport_set_loop", "seek", "transport_clear_loop":
		return map[string]any{"status": "ok"}, nil
	case "play":
		return map[string]any{"status": "ok", "is_playing": true, "position_seconds": 0.0}, nil
	case "stop":
		return map[string]any{"status": "ok", "is_playing": false}, nil
	default:
		return map[string]any{"status": "ok"}, nil
	}
}

func (f *soundFontKernel) commandNames() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	names := make([]string, 0, len(f.commands))
	for _, cmd := range f.commands {
		name, _ := cmd["cmd"].(string)
		names = append(names, name)
	}
	return names
}

func (f *soundFontKernel) countCommand(name string) int {
	count := 0
	for _, command := range f.commandNames() {
		if command == name {
			count++
		}
	}
	return count
}

func (f *soundFontKernel) stateGetCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stateGets
}

func (f *soundFontKernel) stateSetAttr() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.stateSets...)
}

func (f *soundFontKernel) paramApplyCalls() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.paramCalls...)
}

// soundFontPlanFixture 是 temp 侧车夹具（plan JSON + 音色库 + MIDI 资产 + sha）。
type soundFontPlanFixture struct {
	Dir           string
	PlanPath      string
	SoundFontPath string // 解析后的音色库绝对路径（课例包根候选）
	MIDIRel       string
}

// writeSoundFontPlanFixture 造带 soundfont 的侧车；soundFontRel 为设计源相对路径
// （默认 "soundfonts/GeneralUser-GS.sf2"）。
func writeSoundFontPlanFixture(t *testing.T, soundFontRel string, params map[string]float64) *soundFontPlanFixture {
	t.Helper()
	return writeSoundFontPlanFixtureOpts(t, soundFontRel, params, true)
}

// writeSoundFontPlanFixtureWithoutSoundFont 造「音色库文件不存在」负例侧车（不落
// 音色库文件）；两处候选都会落空。
func writeSoundFontPlanFixtureWithoutSoundFont(t *testing.T, soundFontRel string) *soundFontPlanFixture {
	t.Helper()
	return writeSoundFontPlanFixtureOpts(t, soundFontRel, nil, false)
}

func writeSoundFontPlanFixtureOpts(t *testing.T, soundFontRel string, params map[string]float64, createSoundFontFile bool) *soundFontPlanFixture {
	t.Helper()
	dir := t.TempDir()
	if soundFontRel == "" {
		soundFontRel = "soundfonts/GeneralUser-GS.sf2"
	}
	soundFontAbs := filepath.Join(dir, filepath.FromSlash(soundFontRel))
	if createSoundFontFile {
		if err := os.MkdirAll(filepath.Dir(soundFontAbs), 0o755); err != nil {
			t.Fatalf("mkdir soundfont: %v", err)
		}
		if err := os.WriteFile(soundFontAbs, []byte("SF2 placeholder for 613-C wiring test"), 0o644); err != nil {
			t.Fatalf("write soundfont: %v", err)
		}
	}
	midiRel := "assets/midi/motif.mid"
	midiData := []byte("MThd\x00\x00\x00\x06\x00\x00\x00\x01\x01\xe0MTrk\x00\x00\x00\x04\x00\xff\x2f\x00")
	midiAbs := filepath.Join(dir, filepath.FromSlash(midiRel))
	if err := os.MkdirAll(filepath.Dir(midiAbs), 0o755); err != nil {
		t.Fatalf("mkdir midi: %v", err)
	}
	if err := os.WriteFile(midiAbs, midiData, 0o644); err != nil {
		t.Fatalf("write midi: %v", err)
	}
	sum := sha256.Sum256(midiData)
	if params == nil {
		params = map[string]float64{"3016252": 0, "1167385311": 2}
	}
	plan := legamedesign.AuditionPlan{
		SchemaVersion:      legamedesign.AuditionPlanSchemaVersion,
		CardID:             "soundfont-613c",
		ProducesAudioAsset: false,
		Instruments: []legamedesign.PlanInstrument{{
			ID: "inst-juicy", Plugin: soundFontTestPluginToken, DisplayName: "钢琴（音色库）",
			SoundFont: soundFontRel, Params: params,
		}},
		FXChains: []legamedesign.PlanFXChain{},
		Tracks: []legamedesign.PlanTrack{
			{ID: "t-melody", Name: "音色库轨", Role: "reference", SourceKind: "material_midi", Material: "motif", Instrument: "inst-juicy"},
			{ID: "t-existing", Name: "已有音色库轨", Role: "reference", Instrument: "inst-juicy"},
		},
		Nodes: []legamedesign.PlanNode{
			{NodeID: "n-sf", Audition: &legamedesign.PlanAudition{
				SourceKind: "material_midi", Material: "motif", Instrument: "inst-juicy",
				Transport: legamedesign.PlanTransport{Loop: false, StartSeconds: 0, EndSeconds: 0, Stop: "range_end"},
			}},
			{NodeID: "n-sf-2", Audition: &legamedesign.PlanAudition{
				SourceKind: "material_midi", Material: "motif", Instrument: "inst-juicy",
				Transport: legamedesign.PlanTransport{Loop: false, StartSeconds: 0, EndSeconds: 0, Stop: "range_end"},
			}},
			{NodeID: "n-track", Audition: &legamedesign.PlanAudition{
				SourceKind: "track", Track: "t-existing",
				Transport: legamedesign.PlanTransport{Loop: false, StartSeconds: 1, EndSeconds: 2, Stop: "user"},
			}},
		},
		Assets: []legamedesign.PlanAsset{{
			MaterialID: "motif", Kind: "midi_reference", File: midiRel, SHA256: hex.EncodeToString(sum[:]),
		}},
	}
	raw, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		t.Fatalf("marshal plan: %v", err)
	}
	planPath := filepath.Join(dir, "soundfont-613c.audition.plan.json")
	if err := os.WriteFile(planPath, append(raw, '\n'), 0o644); err != nil {
		t.Fatalf("write plan: %v", err)
	}
	return &soundFontPlanFixture{Dir: dir, PlanPath: planPath, SoundFontPath: filepath.Clean(soundFontAbs), MIDIRel: midiRel}
}

// soundFontTestServer 建材料试听端点 httptest 服务（假内核 + 资源根注入）。
func soundFontTestServer(t *testing.T, kernel *soundFontKernel) *httptest.Server {
	t.Helper()
	server := &Server{lessonKernelSendOverride: kernel.send}
	server.soundFontResourcesRoot = filepath.Join(t.TempDir(), "resources")
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/legame/audition/material":
			server.handleLegameAuditionMaterial(w, r)
		case "/agent/legame/audition/material/status":
			server.handleLegameAuditionMaterialStatus(w, r)
		case "/agent/legame/audition/material/stop":
			server.handleLegameAuditionMaterialStop(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub
}

// shortenSoundFontProgramPoll 缩短程序列表轮询（负例不真等 3s）；t.Cleanup 还原。
func shortenSoundFontProgramPoll(t *testing.T) {
	t.Helper()
	previousInterval, previousTimeout := soundFontProgramPollInterval, soundFontProgramWaitTimeout
	soundFontProgramPollInterval = 5 * time.Millisecond
	soundFontProgramWaitTimeout = 80 * time.Millisecond
	t.Cleanup(func() {
		soundFontProgramPollInterval = previousInterval
		soundFontProgramWaitTimeout = previousTimeout
	})
}

// soundFontErrorFromReceipt 取失败封套（{ok:false,error:{code,message}}）。
func soundFontErrorFromReceipt(t *testing.T, receipt map[string]any) (string, string) {
	t.Helper()
	if receipt["ok"] != false {
		t.Fatalf("失败回执 ok 须 false: %v", receipt)
	}
	errObject, ok := receipt["error"].(map[string]any)
	if !ok {
		t.Fatalf("失败回执缺 error 对象: %v", receipt)
	}
	code, _ := errObject["code"].(string)
	message, _ := errObject["message"].(string)
	return code, message
}

// TestSoundFontInstrumentLoadsAndPlays：完整成功链（状态补丁 → 载入校验 → bank/
// 音色号 → 播放）与诊断面。
func TestSoundFontInstrumentLoadsAndPlays(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("音色库乐器试听应 200/ok，got %d %v", status, receipt)
	}
	if receipt["soundfont_loaded"] != true {
		t.Fatalf("回执 soundfont_loaded 应为 true: %v", receipt)
	}
	if got := receipt["program_name_sample"]; got != "Grand Piano" {
		t.Fatalf("program_name_sample=%v（期望 Grand Piano）", got)
	}
	if got := receipt["soundfont_path"]; got != fixture.SoundFontPath {
		t.Fatalf("soundfont_path=%v（期望 %v）", got, fixture.SoundFontPath)
	}
	if receipt["is_playing"] != true || receipt["produces_audio_asset"] != false {
		t.Fatalf("回执播放面不符: %v", receipt)
	}
	commands, _ := receipt["commands"].([]any)
	assertCommandContained(t, commands, "get_plugin_state")
	assertCommandContained(t, commands, "set_plugin_state")
	assertCommandContained(t, commands, "plugin_list_programs")
	assertCommandContained(t, commands, "set_plugin_param")
	// 内核面：state 补丁真的把音色库路径写进 JUCE 状态块。
	if got := kernel.stateGetCount(); got != 1 {
		t.Fatalf("get_plugin_state 次数=%d（期望 1）", got)
	}
	stateSets := kernel.stateSetAttr()
	if len(stateSets) != 1 {
		t.Fatalf("set_plugin_state 次数=%d（期望 1）", len(stateSets))
	}
	patchedPath, err := pluginstate.SoundFontPath(stateSets[0])
	if err != nil {
		t.Fatalf("set_plugin_state 状态块无法解码: %v", err)
	}
	if patchedPath != fixture.SoundFontPath {
		t.Fatalf("状态块 soundFont/path=%q（期望 %q）", patchedPath, fixture.SoundFontPath)
	}
	// bank/preset 参数按声明值应用（键=内核参数标识；整数按 value_text 下发，
	// 与 613-B 烟测的 Juicy SF bank/program 归一参数面同口径）。
	paramCalls := kernel.paramApplyCalls()
	if len(paramCalls) != 2 {
		t.Fatalf("set_plugin_param 成功次数=%d（期望 2）", len(paramCalls))
	}
	wantValueText := map[string]string{"3016252": "0", "1167385311": "2"}
	for _, call := range paramCalls {
		paramID, _ := call["param_id"].(string)
		if want, ok := wantValueText[paramID]; ok {
			if got, _ := call["value_text"].(string); got != want {
				t.Fatalf("参数 %s 的 value_text=%q（期望 %q，整数按显示值下发）", paramID, got, want)
			}
		}
	}
	if got := receipt["soundfont_cache_hit"]; got != false {
		t.Fatalf("首次装载 soundfont_cache_hit 应为 false: %v", got)
	}
}

// TestSoundFontReplayKeepsDiagnostics：同键重播不重复 get/patch/set，诊断面保留。
func TestSoundFontReplayKeepsDiagnostics(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf")); status != http.StatusOK {
		t.Fatalf("首次试听失败: %d %v", status, receipt)
	}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusOK || receipt["replay"] != true {
		t.Fatalf("重播应 200/replay，got %d %v", status, receipt)
	}
	if receipt["soundfont_loaded"] != true || receipt["program_name_sample"] != "Grand Piano" {
		t.Fatalf("重播回执诊断面丢失: %v", receipt)
	}
	if got := kernel.stateGetCount(); got != 1 {
		t.Fatalf("重播不应重复 get_plugin_state（次数=%d）", got)
	}
	if got := kernel.countCommand("set_plugin_state"); got != 1 {
		t.Fatalf("重播不应重复 set_plugin_state（次数=%d）", got)
	}
}

// TestSoundFontCacheAcrossInstances：不同节点同一乐器/音色库 → 缓存命中（只 set、
// 不重复 get/patch）。
func TestSoundFontCacheAcrossInstances(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf")); status != http.StatusOK {
		t.Fatalf("首次试听失败: %d %v", status, receipt)
	}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf-2"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("第二次试听应 200/ok，got %d %v", status, receipt)
	}
	if receipt["soundfont_cache_hit"] != true {
		t.Fatalf("第二次应命中补丁缓存: %v", receipt)
	}
	if got := kernel.stateGetCount(); got != 1 {
		t.Fatalf("缓存命中后 get_plugin_state 次数=%d（期望 1）", got)
	}
	if got := kernel.countCommand("set_plugin_state"); got != 2 {
		t.Fatalf("每个插件实例仍须 set_plugin_state（次数=%d，期望 2）", got)
	}
	commands, _ := receipt["commands"].([]any)
	for _, item := range commands {
		if item == "get_plugin_state" {
			t.Fatalf("缓存命中回执不应出现 get_plugin_state: %v", receipt["commands"])
		}
	}
}

// TestSoundFontCacheInvalidatedByMtime：音色库文件 mtime 变化 → 缓存失效重取。
func TestSoundFontCacheInvalidatedByMtime(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	if status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf")); status != http.StatusOK {
		t.Fatalf("首次试听失败: %d %v", status, receipt)
	}
	later := time.Now().Add(3 * time.Second)
	if err := os.Chtimes(fixture.SoundFontPath, later, later); err != nil {
		t.Fatalf("touch soundfont: %v", err)
	}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf-2"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("mtime 变化后试听应 200/ok，got %d %v", status, receipt)
	}
	if receipt["soundfont_cache_hit"] != false {
		t.Fatalf("mtime 变化后应缓存失效: %v", receipt)
	}
	if got := kernel.stateGetCount(); got != 2 {
		t.Fatalf("mtime 变化后 get_plugin_state 次数=%d（期望 2）", got)
	}
}

// TestSoundFontMissingFailsHonest：两处候选都没有音色库 → 422，消息列两处候选，
// 零内核写（不静默回退、不静音播放）。
func TestSoundFontMissingFailsHonest(t *testing.T) {
	fixture := writeSoundFontPlanFixtureWithoutSoundFont(t, "soundfonts/missing.sf2")
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("音色库缺失应 422，got %d %v", status, receipt)
	}
	code, message := soundFontErrorFromReceipt(t, receipt)
	if code != soundFontErrNotFound {
		t.Fatalf("失败码=%q（期望 %q）", code, soundFontErrNotFound)
	}
	expectedLessonCandidate := filepath.Join(fixture.Dir, "soundfonts", "missing.sf2")
	if !strings.Contains(filepath.ToSlash(message), filepath.ToSlash(expectedLessonCandidate)) {
		t.Fatalf("错误消息须列出课例包根候选 %q: %s", expectedLessonCandidate, message)
	}
	if !strings.Contains(message, "resources") {
		t.Fatalf("错误消息须列出随包资源根候选: %s", message)
	}
	if commands := kernel.commandNames(); len(commands) != 0 {
		t.Fatalf("音色库缺失应在内核写之前失败，实际命令: %v", commands)
	}
}

// TestSoundFontNotLoadedFailsHonest：状态写了但程序列表仍是 Preset N（音色库没载入）
// → 503，且不应用参数、不播放。
func TestSoundFontNotLoadedFailsHonest(t *testing.T) {
	shortenSoundFontProgramPoll(t)
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	kernel.factoryPrgm = true
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusServiceUnavailable {
		t.Fatalf("音色库未载入应 503，got %d %v", status, receipt)
	}
	code, message := soundFontErrorFromReceipt(t, receipt)
	if code != soundFontErrLoadFailed {
		t.Fatalf("失败码=%q（期望 %q）", code, soundFontErrLoadFailed)
	}
	if !strings.Contains(message, "Preset") {
		t.Fatalf("失败消息应说明首项仍是 Preset N: %s", message)
	}
	if got := kernel.countCommand("set_plugin_param"); got != 0 {
		t.Fatalf("音色库未载入不得继续应用参数（set_plugin_param=%d）", got)
	}
	if got := kernel.countCommand("play"); got != 0 {
		t.Fatalf("音色库未载入不得播放（play=%d）", got)
	}
}

// TestSoundFontUnsupportedLayoutFailsHonest：插件状态不是已对拍的 Juicy SF 布局
// → 503（不猜布局）。
func TestSoundFontUnsupportedLayoutFailsHonest(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	kernel.stateAttr = pluginstate.EncodeJUCEBase64([]byte("this is not a juce plugin state layout at all"))
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusServiceUnavailable {
		t.Fatalf("布局不支持应 503，got %d %v", status, receipt)
	}
	code, message := soundFontErrorFromReceipt(t, receipt)
	if code != soundFontErrLoadFailed {
		t.Fatalf("失败码=%q（期望 %q）", code, soundFontErrLoadFailed)
	}
	if !strings.Contains(message, "布局") {
		t.Fatalf("失败消息应说明布局不受支持: %s", message)
	}
	if kernel.countCommand("set_plugin_state") != 0 {
		t.Fatalf("布局不支持不得写回状态块")
	}
	if kernel.countCommand("play") != 0 {
		t.Fatalf("失败不得播放")
	}
}

// TestSoundFontParamNameFallback：参数键不是内核参数标识时按显示名精确匹配一次；
// 无唯一匹配 → 503（不猜参）。
func TestSoundFontParamNameFallback(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", map[string]float64{
		"which bank is selected in the soundfont": 0,
	})
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("按显示名匹配的 bank 参数应成功，got %d %v", status, receipt)
	}
	paramCalls := kernel.paramApplyCalls()
	if len(paramCalls) != 1 {
		t.Fatalf("set_plugin_param 成功次数=%d（期望 1）", len(paramCalls))
	}
	if got, _ := paramCalls[0]["param_id"].(string); got != "3016252" {
		t.Fatalf("按显示名解析后的 param_id=%q（期望 3016252）", got)
	}
}

// TestSoundFontUnknownParamFailsHonest：参数既非内核标识也无唯一显示名 → 503。
func TestSoundFontUnknownParamFailsHonest(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", map[string]float64{"不存在的参数": 1})
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-sf"))
	if status != http.StatusServiceUnavailable {
		t.Fatalf("不可应用参数应 503，got %d %v", status, receipt)
	}
	code, message := soundFontErrorFromReceipt(t, receipt)
	if code != soundFontErrLoadFailed || !strings.Contains(message, "不可应用") {
		t.Fatalf("失败码/消息不符: code=%q message=%s", code, message)
	}
	if kernel.countCommand("play") != 0 {
		t.Fatalf("参数应用失败不得播放")
	}
}

// TestSoundFontTrackSourceWiring：已有轨来源（不重建轨）也做音色库接线。
func TestSoundFontTrackSourceWiring(t *testing.T) {
	fixture := writeSoundFontPlanFixture(t, "", nil)
	kernel := newSoundFontKernel(t)
	stub := soundFontTestServer(t, kernel)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-track"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("已有轨音色库接线应 200/ok，got %d %v", status, receipt)
	}
	if receipt["soundfont_loaded"] != true || receipt["track_id"] != "trk-existing-1" {
		t.Fatalf("已有轨回执不符: %v", receipt)
	}
	if kernel.countCommand("add_track") != 0 {
		t.Fatalf("已有轨来源不得重建轨")
	}
	if kernel.stateGetCount() != 1 || kernel.countCommand("set_plugin_state") != 1 {
		t.Fatalf("已有轨来源也须做一次状态补丁")
	}
}

// TestNoSoundFontInstrumentUnchanged：乐器不带 soundfont → 旧行为不变（零
// get_plugin_state / set_plugin_state，诊断面 false）。
func TestNoSoundFontInstrumentUnchanged(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-midi"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("旧路径材料试听应 200/ok，got %d %v", status, receipt)
	}
	if receipt["soundfont_loaded"] != false || receipt["program_name_sample"] != "" || receipt["soundfont_path"] != "" {
		t.Fatalf("未声明 soundfont 时诊断面应全空/false: %v", receipt)
	}
	if got := kernel.count("get_plugin_state"); got != 0 {
		t.Fatalf("未声明 soundfont 不得读插件状态（次数=%d）", got)
	}
	if got := kernel.count("set_plugin_state"); got != 0 {
		t.Fatalf("未声明 soundfont 不得写插件状态（次数=%d）", got)
	}
}

// assertCommandContained 断言回执 commands（[]any）含指定命令名。
func assertCommandContained(t *testing.T, commands []any, want string) {
	t.Helper()
	for _, item := range commands {
		if item == want {
			return
		}
	}
	t.Fatalf("回执 commands 缺 %q: %v", want, commands)
}
