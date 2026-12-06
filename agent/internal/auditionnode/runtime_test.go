package auditionnode

// 606 S3a：auditionnode 假 send 单测——命令序列/回执/参数读回/零 render/零 play_material。
// 测试卫生：零进程、零内核、零落盘（t.TempDir 都不用）。

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

// fakeKernel 是命令面假内核：记录命令；按 cmd 返回脚本化回执。
type fakeKernel struct {
	mu       sync.Mutex
	commands []map[string]any
	// 脚本化开关
	deletePluginErr  bool
	readbackOverride map[string]float64
	state            map[string]any
	available        []any
	nextPluginID     string
}

func (f *fakeKernel) send(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	f.mu.Lock()
	f.commands = append(f.commands, cmd)
	f.mu.Unlock()
	name, _ := cmd["cmd"].(string)
	switch name {
	case "plugin_list_available":
		return map[string]any{"status": "ok", "plugins": f.available}, nil
	case "rack_add_node":
		f.mu.Lock()
		f.nextPluginID = "plugin-" + name
		id := "plugin-node-1"
		f.mu.Unlock()
		return map[string]any{"status": "ok", "plugin_id": id, "node_id": id}, nil
	case "set_plugin_param":
		paramID, _ := cmd["param_id"].(string)
		value, _ := cmd["value"].(float64)
		if f.readbackOverride != nil {
			if overridden, ok := f.readbackOverride[paramID]; ok {
				value = overridden
			}
		}
		return map[string]any{"status": "ok", "actual_normalized_value": value, "confirmed": true}, nil
	case "add_track":
		return map[string]any{"status": "ok", "track_id": "trk-new-1", "track_name": "Track 1"}, nil
	case "rename_track":
		return map[string]any{"status": "ok", "track_id": cmd["track_id"], "track_name": cmd["name"]}, nil
	case "import_media_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-audio-1", "track_id": cmd["track_id"], "length": 4.0}, nil
	case "import_midi_to_track":
		return map[string]any{"status": "ok", "clip_id": "clip-midi-1", "track_id": cmd["track_id"], "length_seconds": 3.0, "note_count": 8}, nil
	case "transport_set_loop":
		return map[string]any{"status": "ok"}, nil
	case "seek":
		return map[string]any{"status": "ok"}, nil
	case "play":
		return map[string]any{"status": "ok", "is_playing": true, "position_seconds": 0.0}, nil
	case "stop":
		return map[string]any{"status": "ok", "is_playing": false}, nil
	case "transport_clear_loop":
		return map[string]any{"status": "ok"}, nil
	case "delete_plugin":
		if f.deletePluginErr {
			return map[string]any{"status": "error", "code": "plugin_not_found", "message": "rack node delete unsupported"}, nil
		}
		return map[string]any{"status": "ok"}, nil
	case "get_project_state":
		if f.state != nil {
			return f.state, nil
		}
		return map[string]any{"status": "ok", "state": map[string]any{}}, nil
	default:
		return map[string]any{"status": "ok"}, nil
	}
}

func (f *fakeKernel) names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.commands))
	for _, cmd := range f.commands {
		name, _ := cmd["cmd"].(string)
		out = append(out, name)
	}
	return out
}

func (f *fakeKernel) count(name string) int {
	n := 0
	for _, got := range f.names() {
		if got == name {
			n++
		}
	}
	return n
}

func (f *fakeKernel) firstOf(name string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, cmd := range f.commands {
		if cmd["cmd"] == name {
			return cmd
		}
	}
	return nil
}

func softKeysInstrument() Instrument {
	return Instrument{
		PluginID: "VST3-Surge XT-1e1bcfb-190e4fbd",
		Needle:   "surge xt",
		Params: []Param{
			{"371918428", "A Osc 2 Volume", 0.0},
			{"371918429", "A Osc 3 Volume", 0.0},
			{"1788975242", "A Ring Modulation 1x2 Volume", 0.0},
			{"1788975274", "A Ring Modulation 2x3 Volume", 0.0},
			{"954746817", "A Noise Volume", 0.0},
			{"1945359057", "A Filter 1 Cutoff", 0.38},
			{"8095466", "A Filter 1 Resonance", 0.12},
			{"874858726", "A Amp EG Sustain", 0.55},
			{"1669861066", "A Amp EG Release", 0.35},
			{"1298982072", "A Volume", 0.75},
		},
	}
}

func auditionSource() Source {
	return Source{TrackID: "trk-answer-1", ClipID: "clip-answer-1", StartSeconds: 0, EndSeconds: 6, Loop: true}
}

// TestEnsureInstrumentMountsSurgeAndReadsBack10Params 钉住 rack 路径 + 10 参读回。
func TestEnsureInstrumentMountsSurgeAndReadsBack10Params(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	receipt, err := player.EnsureInstrument(context.Background(), auditionSource(), softKeysInstrument())
	if err != nil {
		t.Fatalf("EnsureInstrument: %v", err)
	}
	if receipt.PluginID == "" || receipt.Mode != "direct_identifier" {
		t.Fatalf("乐器挂载回执错: %+v", receipt)
	}
	if len(receipt.Params) != 10 {
		t.Fatalf("10 个 soft-keys 参数读回应为 10，got %d", len(receipt.Params))
	}
	names := fake.names()
	if len(names) < 2 || names[0] != "rack_add_node" {
		t.Fatalf("命令序应以 rack_add_node 开头: %v", names)
	}
	mount := fake.firstOf("rack_add_node")
	if mount["plugin_identifier"] != "VST3-Surge XT-1e1bcfb-190e4fbd" || mount["auto_connect"] != true {
		t.Fatalf("rack_add_node 参数错: %+v", mount)
	}
	if got := fake.count("set_plugin_param"); got != 10 {
		t.Fatalf("set_plugin_param 次数=%d（应 10）", got)
	}
	// 写参必须 confirmed + 归一值面。
	params := 0
	for _, cmd := range fake.commands {
		if cmd["cmd"] == "set_plugin_param" {
			params++
			if cmd["confirmed"] != true || cmd["param_id"] == "" {
				t.Fatalf("set_plugin_param 缺 confirmed/param_id: %+v", cmd)
			}
		}
	}
	if params != 10 {
		t.Fatalf("set_plugin_param 记录=%d", params)
	}
	for _, rec := range receipt.Params {
		if rec.Actual != rec.Requested {
			t.Fatalf("读回值与请求不符: %+v", rec)
		}
	}
	// 全程零 render / 零 material audition。
	assertZeroRenderAndMaterialAudition(t, fake)
}

// TestEnsureInstrumentReadbackMismatchFailsHonest 读回偏差 >1e-3 → fail-honest。
func TestEnsureInstrumentReadbackMismatchFailsHonest(t *testing.T) {
	fake := &fakeKernel{readbackOverride: map[string]float64{"1945359057": 0.9}}
	player := NewPlayer(fake.send)
	_, err := player.EnsureInstrument(context.Background(), auditionSource(), softKeysInstrument())
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeReadbackMismatch {
		t.Fatalf("读回不符须回 param_readback_mismatch，got %v", err)
	}
	if !strings.Contains(auditionErr.Message, "1945359057") {
		t.Fatalf("读回不符消息须带 param_id: %s", auditionErr.Message)
	}
	// 不继续写剩余参数（读回不符即停，不冒充成功）。
	if got := fake.count("set_plugin_param"); got != 6 {
		t.Fatalf("读回不符应停在第 6 参，set_plugin_param=%d", got)
	}
}

// TestEnsureInstrumentNeedleResolution needle 走 plugin_list_available 清单匹配。
func TestEnsureInstrumentNeedleResolution(t *testing.T) {
	fake := &fakeKernel{available: []any{
		map[string]any{"name": "Pro-Q 3", "plugin_identifier": "VST3-Pro-Q-1"},
		map[string]any{"name": "Surge XT", "plugin_identifier": "VST3-Surge XT-1e1bcfb-190e4fbd"},
	}}
	player := NewPlayer(fake.send)
	inst := Instrument{Needle: "surge xt"}
	receipt, err := player.EnsureInstrument(context.Background(), auditionSource(), inst)
	if err != nil {
		t.Fatalf("Needle 解析挂载: %v", err)
	}
	if receipt.Mode != "needle" {
		t.Fatalf("Needle 解析模式=%q（want needle）", receipt.Mode)
	}
	if fake.count("plugin_list_available") != 1 {
		t.Fatalf("needle 解析应查一次清单，got %d", fake.count("plugin_list_available"))
	}
	if got := fake.firstOf("rack_add_node")["plugin_identifier"]; got != "VST3-Surge XT-1e1bcfb-190e4fbd" {
		t.Fatalf("清单匹配后挂载标识错: %v", got)
	}
}

// TestPlayCommands 循环/非循环命令序；回执 is_playing/position。
func TestPlayCommands(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	receipt, err := player.Play(context.Background(), auditionSource())
	if err != nil {
		t.Fatalf("Play(loop): %v", err)
	}
	if got := strings.Join(receipt.Commands, ","); got != "transport_set_loop,seek,play" {
		t.Fatalf("loop Play 命令序=%q", got)
	}
	if !receipt.IsPlaying || receipt.LoopStart != 0 || receipt.LoopEnd != 6 {
		t.Fatalf("Play 回执错: %+v", receipt)
	}

	fake2 := &fakeKernel{}
	player2 := NewPlayer(fake2.send)
	noLoop := auditionSource()
	noLoop.Loop = false
	receipt2, err := player2.Play(context.Background(), noLoop)
	if err != nil {
		t.Fatalf("Play(no-loop): %v", err)
	}
	if got := strings.Join(receipt2.Commands, ","); got != "seek,play" {
		t.Fatalf("非循环 Play 命令序=%q", got)
	}
}

// TestPlayInvalidWindowFailsBeforeSend 窗口非法=零命令下发（fail-closed）。
func TestPlayInvalidWindowFailsBeforeSend(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	src := auditionSource()
	src.EndSeconds = src.StartSeconds
	_, err := player.Play(context.Background(), src)
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeInvalidWindow {
		t.Fatalf("非法窗口须回 invalid_window，got %v", err)
	}
	if len(fake.commands) != 0 {
		t.Fatalf("窗口非法不得下发命令（got %v）", fake.names())
	}
}

// TestStopIsIdempotent 停播=stop+transport_clear_loop。
func TestStopIsIdempotent(t *testing.T) {
	fake := &fakeKernel{}
	receipt, err := NewPlayer(fake.send).Stop(context.Background())
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if got := strings.Join(receipt.Commands, ","); got != "stop,transport_clear_loop" {
		t.Fatalf("Stop 命令序=%q", got)
	}
	if receipt.IsPlaying {
		t.Fatalf("Stop 后 IsPlaying 须 false")
	}
}

// TestSwitchFXDeleteOK 删旧节点成功 → Degraded=false，命令含 delete_plugin。
func TestSwitchFXDeleteOK(t *testing.T) {
	fake := &fakeKernel{}
	receipt, err := NewPlayer(fake.send).SwitchFX(context.Background(), auditionSource(), "plugin-old", FXSlot{PluginID: "VST3-Pro-R-1"})
	if err != nil {
		t.Fatalf("SwitchFX: %v", err)
	}
	if receipt.Degraded || receipt.NewPluginID == "" || !receipt.IsPlaying {
		t.Fatalf("SwitchFX 回执错: %+v", receipt)
	}
	if fake.count("delete_plugin") != 1 || fake.count("rack_add_node") != 1 {
		t.Fatalf("SwitchFX 命令缺失: %v", fake.names())
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}

// TestSwitchFXDegradedWhenDeleteUnsupported rack 删节点未证 → 停播换 FX 再播，回执写明降级。
func TestSwitchFXDegradedWhenDeleteUnsupported(t *testing.T) {
	fake := &fakeKernel{deletePluginErr: true}
	receipt, err := NewPlayer(fake.send).SwitchFX(context.Background(), auditionSource(), "plugin-old", FXSlot{PluginID: "VST3-Pro-R-2"})
	if err != nil {
		t.Fatalf("SwitchFX(降级): %v", err)
	}
	if !receipt.Degraded || receipt.DegradedReason == "" {
		t.Fatalf("删节点失败须 Degraded+原因（不静默）: %+v", receipt)
	}
	if receipt.NewPluginID == "" {
		t.Fatalf("降级后仍须挂上新 FX")
	}
	names := strings.Join(fake.names(), ",")
	if !strings.Contains(names, "stop") || !strings.Contains(names, "rack_add_node") || !strings.Contains(names, "play") {
		t.Fatalf("降级路径命令序缺 stop/rack_add_node/play: %s", names)
	}
}

// TestObserveFailsHonest 无轨/无 clip → 明确错误码，不猜。
func TestObserveFailsHonest(t *testing.T) {
	stateWithoutClip := map[string]any{"status": "ok", "state": map[string]any{
		"tracks": []any{map[string]any{"track_id": "trk-answer-1", "plugins": []any{}}},
		"clips":  []any{},
	}}
	player := NewPlayer((&fakeKernel{state: stateWithoutClip}).send)
	_, err := player.Observe(context.Background(), auditionSource())
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeNoClip {
		t.Fatalf("无 clip 须回 no_clip，got %v", err)
	}

	stateWithoutTrack := map[string]any{"status": "ok", "state": map[string]any{"tracks": []any{}, "clips": []any{}}}
	player2 := NewPlayer((&fakeKernel{state: stateWithoutTrack}).send)
	_, err = player2.Observe(context.Background(), auditionSource())
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeNoTrack {
		t.Fatalf("无轨须回 no_track，got %v", err)
	}
}

// TestObserveOK 在场核对回执（轨/clip/plugin/时长）。
func TestObserveOK(t *testing.T) {
	state := map[string]any{"status": "ok", "state": map[string]any{
		"tracks": []any{map[string]any{"track_id": "trk-answer-1", "muted": false,
			"plugins": []any{map[string]any{"plugin_id": "plugin-instrument-1"}}}},
		"clips": []any{map[string]any{"id": "clip-answer-1", "clip_type": "midi", "start_beat": 0.0, "length_beats": 8.0}},
	}}
	receipt, err := NewPlayer((&fakeKernel{state: state}).send).Observe(context.Background(), auditionSource())
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if !receipt.TrackFound || !receipt.ClipFound || receipt.ClipType != "midi" || receipt.LengthBeats != 8 {
		t.Fatalf("Observe 回执错: %+v", receipt)
	}
	if !receipt.MuteKnown || receipt.Muted {
		t.Fatalf("静音状态应如实披露: %+v", receipt)
	}
	if len(receipt.Plugins) != 1 || receipt.Plugins[0] != "plugin-instrument-1" {
		t.Fatalf("Observe plugins=%v", receipt.Plugins)
	}
}

// TestKernelUnavailable nil send → kernel_unavailable（不 panic）。
func TestKernelUnavailable(t *testing.T) {
	_, err := NewPlayer(nil).EnsureInstrument(context.Background(), auditionSource(), softKeysInstrument())
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeKernelUnavailable {
		t.Fatalf("nil send 须回 kernel_unavailable，got %v", err)
	}
}

// TestNoRenderNoMaterialAudition 全链（挂乐器→播放→停→切 FX）零 start_render/零 audition.*。
func TestNoRenderNoMaterialAudition(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	src := auditionSource()
	if _, err := player.EnsureInstrument(context.Background(), src, softKeysInstrument()); err != nil {
		t.Fatalf("EnsureInstrument: %v", err)
	}
	if _, err := player.MountFX(context.Background(), src, FXChain{Slots: []FXSlot{{PluginID: "VST3-Pro-R-1"}}}); err != nil {
		t.Fatalf("MountFX: %v", err)
	}
	if _, err := player.Play(context.Background(), src); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if _, err := player.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := player.SwitchFX(context.Background(), src, "plugin-node-1", FXSlot{PluginID: "VST3-Pro-R-2"}); err != nil {
		t.Fatalf("SwitchFX: %v", err)
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}

func assertZeroRenderAndMaterialAudition(t *testing.T, fake *fakeKernel) {
	t.Helper()
	for _, name := range fake.names() {
		if name == "start_render" {
			t.Fatalf("试听/返听产品路径不得 start_render（wav 只作可选测量/导出）")
		}
		if strings.HasPrefix(name, "audition.") {
			t.Fatalf("试听/返听不得走 audition.play_material 文件面（命令=%s）", name)
		}
	}
}
