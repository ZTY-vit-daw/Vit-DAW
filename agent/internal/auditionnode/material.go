package auditionnode

// 607 S3b：材料试听 runtime（material_audio / material_midi / 已有工程轨）。
//
// 与 606 S3a 同一编排面（Player/SendFunc）：本文件只负责“材料→DAW 轨”的装配命令序，
// 不做侧车 JSON 解析、不做文件 IO（plan 加载/资产 sha 校验在 projectpackage/legamedesign
// 侧完成，runtime 收到已解析文件路径）。语义：
//
//	material_audio:  add_track → rename_track → import_media_to_track(media_type=audio)
//	                 →（无乐器）→ fx_chain(rack_add_node 尾部串接) → transport loop/seek/play
//	material_midi:   add_track → rename_track → import_midi_to_track(start_time_beats=0)
//	                 → instrument(rack_add_node+set_plugin_param×N 读回) → fx_chain → transport
//	track(已有轨):   不重建轨；按已解析 ID 补挂 instrument/fx_chain + 只播指定窗口
//
// 全程零 start_render、零 audition.play_material；wav 只允许作为 audio_clip 的输入文件。

import (
	"context"
	"fmt"
	"strings"
)

// 材料资产 kind 闭集（与 S2 侧车 assets[].kind 同口径）：
//   - audio_clip：音频材料（file+sha256；不进卡 assets，作为 import_media_to_track 输入）；
//   - midi_reference：MIDI 材料（卡 assets 对应的 midi_reference 文件）。
const (
	MaterialKindAudioClip     = "audio_clip"
	MaterialKindMIDIReference = "midi_reference"
)

// MaterialAsset 是已解析的材料资产（filePath 由 plan 加载侧解析为可读路径；sha 已校验）。
type MaterialAsset struct {
	MaterialID string
	Kind       string
	FilePath   string
	SHA256     string
}

// MaterialTrackSpec 是一次材料轨装配输入。
type MaterialTrackSpec struct {
	// TrackName 是新轨显示名（rename_track；空=不加/不改名，仅已有轨模式使用）。
	TrackName string
	// Material 是导入来源（Kind 决定 import 命令；File_path 必须已在计划期校验存在/sha）。
	Material MaterialAsset
	// Instrument 可选：MIDI/已有轨挂乐器（audio_clip 无乐器；nil=不挂）。
	Instrument *Instrument
	// FXChain 按信号序挂载（空=不加效果器）。
	FXChain FXChain
}

// AssemblyReceipt 是材料轨装配回执。
type AssemblyReceipt struct {
	TrackID            string
	ClipID             string
	MaterialKind       string
	ClipLengthSeconds  float64
	InstrumentPluginID string
	ParamsVerified     int
	FXPluginIDs        []string
	Commands           []string
}

// TrackChainReceipt 是已有轨补挂 instrument/fx 的回执（不重建轨）。
type TrackChainReceipt struct {
	TrackID            string
	InstrumentPluginID string
	ParamsVerified     int
	FXPluginIDs        []string
	Commands           []string
}

// validateMaterialSpec 校验材料装配输入（不猜；缺文件/sha/kind 直接失败）。
func validateMaterialSpec(spec MaterialTrackSpec) error {
	if strings.TrimSpace(spec.TrackName) == "" {
		return errf(CodeInvalidInput, "材料轨装配缺轨名（rename_track 需要）")
	}
	if strings.TrimSpace(spec.Material.FilePath) == "" {
		return errf(CodeInvalidInput, "材料轨装配缺材料文件路径（侧车 assets[].file 解析失败？）")
	}
	switch spec.Material.Kind {
	case MaterialKindAudioClip, MaterialKindMIDIReference:
	default:
		return errf(CodeInvalidInput, "材料 kind=%q 不可装配（须 audio_clip|midi_reference；wav 只作 audio_clip 输入）", spec.Material.Kind)
	}
	if spec.Material.Kind == MaterialKindAudioClip && spec.Instrument != nil {
		return errf(CodeInvalidInput, "audio_clip 材料不加乐器（音频源不经乐器；侧车/调用方装配声明错）")
	}
	return nil
}

// addTrack 新建工程轨并返回内核 track_id。
func (p *Player) addTrack(ctx context.Context) (string, error) {
	reply, err := p.sendCmd(ctx, map[string]any{"cmd": "add_track", "command_timeout_ms": cmdTimeoutMs}, "add_track")
	if err != nil {
		return "", err
	}
	trackID := firstString(reply, "track_id")
	if trackID == "" {
		return "", errf(CodePluginNotReady, "add_track 回执无 track_id（仅支持音频轨？）")
	}
	return trackID, nil
}

// renameTrack 给新轨命名（显示名=材料/侧车轨名）。
func (p *Player) renameTrack(ctx context.Context, trackID, name string) error {
	_, err := p.sendCmd(ctx, map[string]any{
		"cmd": "rename_track", "track_id": trackID, "name": name, "command_timeout_ms": cmdTimeoutMs,
	}, "rename_track")
	return err
}

// importAudioClip 把音频材料导入新建轨（import_media_to_track；不复制媒体，reference_original 口径）。
func (p *Player) importAudioClip(ctx context.Context, trackID, filePath string) (clipID string, lengthSeconds float64, err error) {
	reply, err := p.sendCmd(ctx, map[string]any{
		"cmd": "import_media_to_track", "track_id": trackID, "file_path": filePath,
		"media_type": "audio", "start_time": 0, "command_timeout_ms": cmdTimeoutMs,
	}, "import_media_to_track")
	if err != nil {
		return "", 0, err
	}
	clipID = firstString(reply, "clip_id")
	if clipID == "" {
		return "", 0, errf(CodePluginNotReady, "import_media_to_track 回执无 clip_id（音频未落轨）")
	}
	if length, ok := firstFloat(reply, "length", "length_seconds", "edit_length_seconds"); ok {
		lengthSeconds = length
	}
	return clipID, lengthSeconds, nil
}

// importMIDIClip 把 MIDI 材料导入新建轨（import_midi_to_track；start_time_beats=0）。
func (p *Player) importMIDIClip(ctx context.Context, trackID, filePath string) (clipID string, lengthSeconds float64, err error) {
	reply, err := p.sendCmd(ctx, map[string]any{
		"cmd": "import_midi_to_track", "track_id": trackID, "file_path": filePath,
		"start_time_beats": 0, "command_timeout_ms": cmdTimeoutMs,
	}, "import_midi_to_track")
	if err != nil {
		return "", 0, err
	}
	clipID = firstString(reply, "clip_id", "new_clip_id")
	if clipID == "" {
		return "", 0, errf(CodePluginNotReady, "import_midi_to_track 回执无 clip_id（MIDI 未落轨）")
	}
	if length, ok := firstFloat(reply, "length_seconds"); ok {
		lengthSeconds = length
	}
	return clipID, lengthSeconds, nil
}

// AssembleMaterialTrack 新建工程轨并装配材料（audio/midi）+ 可选乐器/FX；返回播放所需轨/clip。
func (p *Player) AssembleMaterialTrack(ctx context.Context, spec MaterialTrackSpec) (*AssemblyReceipt, error) {
	if err := validateMaterialSpec(spec); err != nil {
		return nil, err
	}
	receipt := &AssemblyReceipt{MaterialKind: spec.Material.Kind}
	trackID, err := p.addTrack(ctx)
	if err != nil {
		return nil, err
	}
	receipt.TrackID = trackID
	receipt.Commands = append(receipt.Commands, "add_track")
	if err := p.renameTrack(ctx, trackID, spec.TrackName); err != nil {
		return nil, err
	}
	receipt.Commands = append(receipt.Commands, "rename_track")
	source := Source{TrackID: trackID}
	var clipID string
	var clipLength float64
	switch spec.Material.Kind {
	case MaterialKindAudioClip:
		clipID, clipLength, err = p.importAudioClip(ctx, trackID, spec.Material.FilePath)
		receipt.Commands = append(receipt.Commands, "import_media_to_track")
	case MaterialKindMIDIReference:
		clipID, clipLength, err = p.importMIDIClip(ctx, trackID, spec.Material.FilePath)
		receipt.Commands = append(receipt.Commands, "import_midi_to_track")
	}
	if err != nil {
		return nil, err
	}
	receipt.ClipID = clipID
	receipt.ClipLengthSeconds = clipLength
	source.ClipID = clipID
	if spec.Instrument != nil {
		instrumentReceipt, err := p.EnsureInstrument(ctx, source, *spec.Instrument)
		if err != nil {
			return nil, err
		}
		receipt.InstrumentPluginID = instrumentReceipt.PluginID
		receipt.ParamsVerified = len(instrumentReceipt.Params)
		receipt.Commands = append(receipt.Commands, "rack_add_node(instrument)")
		for range instrumentReceipt.Params {
			receipt.Commands = append(receipt.Commands, "set_plugin_param")
		}
	}
	if len(spec.FXChain.Slots) > 0 {
		fxReceipt, err := p.MountFX(ctx, source, spec.FXChain)
		if err != nil {
			return nil, err
		}
		receipt.FXPluginIDs = fxReceipt.PluginIDs
		for range fxReceipt.PluginIDs {
			receipt.Commands = append(receipt.Commands, "rack_add_node(fx)")
		}
	}
	return receipt, nil
}

// EnsureTrackChain 在已有工程轨上补挂乐器/FX（不重建轨；track 来源使用）。
func (p *Player) EnsureTrackChain(ctx context.Context, trackID string, inst *Instrument, chain FXChain) (*TrackChainReceipt, error) {
	if strings.TrimSpace(trackID) == "" {
		return nil, errf(CodeNoTrack, "已有轨模式缺 track_id")
	}
	receipt := &TrackChainReceipt{TrackID: trackID}
	source := Source{TrackID: trackID}
	if inst != nil {
		instrumentReceipt, err := p.EnsureInstrument(ctx, source, *inst)
		if err != nil {
			return nil, err
		}
		receipt.InstrumentPluginID = instrumentReceipt.PluginID
		receipt.ParamsVerified = len(instrumentReceipt.Params)
		receipt.Commands = append(receipt.Commands, "rack_add_node(instrument)")
		for range instrumentReceipt.Params {
			receipt.Commands = append(receipt.Commands, "set_plugin_param")
		}
	}
	if len(chain.Slots) > 0 {
		fxReceipt, err := p.MountFX(ctx, source, chain)
		if err != nil {
			return nil, err
		}
		receipt.FXPluginIDs = fxReceipt.PluginIDs
		for range fxReceipt.PluginIDs {
			receipt.Commands = append(receipt.Commands, "rack_add_node(fx)")
		}
	}
	return receipt, nil
}

// FindTrackByName 在工程轨面按显示名找已有轨（只读 get_project_state；找不到=no_track）。
func (p *Player) FindTrackByName(ctx context.Context, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errf(CodeInvalidInput, "按名称查找工程轨缺 name")
	}
	reply, err := p.sendCmd(ctx, map[string]any{"cmd": "get_project_state", "command_timeout_ms": cmdTimeoutMs}, "get_project_state")
	if err != nil {
		return "", &Error{Code: CodeObserveFailed, Message: err.Error()}
	}
	state, _ := reply["state"].(map[string]any)
	if state == nil {
		state = reply
	}
	tracks, _ := state["tracks"].([]any)
	for _, row := range tracks {
		entry, _ := row.(map[string]any)
		if entry == nil {
			continue
		}
		if strings.EqualFold(firstString(entry, "track_name", "name"), name) {
			if id := firstString(entry, "track_id", "id"); id != "" {
				return id, nil
			}
		}
	}
	return "", errf(CodeNoTrack, "工程内找不到名为 %q 的轨（已有轨来源要求轨在场；不重建）", name)
}

// RemoveFX 删除轨上的 FX 节点（rack 删节点；不可用时由调用方降级并如实回执）。
func (p *Player) RemoveFX(ctx context.Context, trackID, pluginID string) error {
	if strings.TrimSpace(pluginID) == "" {
		return nil
	}
	if strings.TrimSpace(trackID) == "" {
		return errf(CodeNoTrack, "删除 FX 缺 track_id")
	}
	if _, err := p.sendCmd(ctx, map[string]any{
		"cmd": "delete_plugin", "track_id": trackID, "plugin_item_id": pluginID,
		"command_timeout_ms": cmdTimeoutMs,
	}, "delete_plugin(fx)"); err != nil {
		return &Error{Code: CodeFXMountFailed, Message: "FX 节点删除失败: " + err.Error()}
	}
	return nil
}

// PlayTransport 直接按秒窗播放工程 transport（材料/已有轨来源；无 clip_id 语义）。
// 材料/工程轨可能在 import 前不知道 clip_id，播放控制只需要秒窗。
func (p *Player) PlayTransport(ctx context.Context, startSeconds, endSeconds float64, loop bool) (*PlayReceipt, error) {
	if !(endSeconds > startSeconds) {
		return nil, errf(CodeInvalidWindow, "试听窗口非法：end_seconds(%v) 须 > start_seconds(%v)", endSeconds, startSeconds)
	}
	return p.playWindow(ctx, startSeconds, endSeconds, loop)
}

// playWindow 是 Play/PlayTransport 共用的播放命令序（[transport_set_loop]→seek→play）。
func (p *Player) playWindow(ctx context.Context, startSeconds, endSeconds float64, loop bool) (*PlayReceipt, error) {
	receipt := &PlayReceipt{}
	if loop {
		if _, err := p.sendCmd(ctx, map[string]any{
			"cmd": "transport_set_loop", "start_seconds": startSeconds, "end_seconds": endSeconds,
			"command_timeout_ms": cmdTimeoutMs,
		}, "transport_set_loop"); err != nil {
			return nil, &Error{Code: CodeTransportFailed, Message: err.Error()}
		}
		receipt.Commands = append(receipt.Commands, "transport_set_loop")
		receipt.LoopStart, receipt.LoopEnd = startSeconds, endSeconds
	}
	if _, err := p.sendCmd(ctx, map[string]any{
		"cmd": "seek", "time": startSeconds, "command_timeout_ms": cmdTimeoutMs,
	}, "seek"); err != nil {
		return nil, &Error{Code: CodeTransportFailed, Message: err.Error()}
	}
	receipt.Commands = append(receipt.Commands, "seek")
	playReply, err := p.sendCmd(ctx, map[string]any{"cmd": "play", "command_timeout_ms": cmdTimeoutMs}, "play")
	if err != nil {
		return nil, &Error{Code: CodeTransportFailed, Message: err.Error()}
	}
	receipt.Commands = append(receipt.Commands, "play")
	receipt.IsPlaying = true
	if reply, ok := playReply["is_playing"].(bool); ok {
		receipt.IsPlaying = reply
	}
	if pos, ok := firstFloat(playReply, "position_seconds"); ok {
		receipt.PositionSeconds = pos
	}
	return receipt, nil
}

// materialCommandSummary 生成诊断用命令序（材料装配 + 播放；便于回执/测试对账）。
func MaterialCommandSummary(assembly *AssemblyReceipt, play *PlayReceipt) []string {
	out := make([]string, 0)
	if assembly != nil {
		out = append(out, assembly.Commands...)
	}
	if play != nil {
		out = append(out, play.Commands...)
	}
	return out
}

// ValidateMaterialWindow 校验材料/已有轨播放窗口（End=0 开窗须由调用方按 clip 长度定尾，
// 不猜；本函数只做 fail-honest 校验）。
func ValidateMaterialWindow(startSeconds, endSeconds float64) error {
	if !(endSeconds > startSeconds) {
		return errf(CodeInvalidWindow, "材料试听窗口未定尾/非法（start=%v end=%v）；侧车 End=0 时须按导入 clip 长度定尾", startSeconds, endSeconds)
	}
	return nil
}

// MaterialKindLabel 返回人读 kind 标签（回执/日志用）。
func MaterialKindLabel(kind string) string {
	switch kind {
	case MaterialKindAudioClip:
		return "audio_clip（音频材料；无乐器）"
	case MaterialKindMIDIReference:
		return "midi_reference（MIDI 材料；乐器+FX）"
	default:
		return fmt.Sprintf("未知材料 kind=%q", kind)
	}
}
