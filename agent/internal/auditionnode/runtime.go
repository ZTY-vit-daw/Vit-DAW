// Package auditionnode 是“试听/返听 = DAW 工程轨 + 乐器 + FX 链 + transport”的最小
// 运行编排面（606 S3a / 584 §4 / 604 §2.2 R1）。
//
// 边界（纯 runtime，零课程依赖）：
//   - 不 import lessonrun/lessondoc/lessonrender/chat：输入是**已解析的源**
//     （轨道/片段/秒窗，由调用方按课程线 Engine.AnswerClip 或通用线侧车解析后注入）；
//   - 只经 SendFunc 发内核命令（生产=chat 的 kernel 发送缝；测试=假 send），
//     零 HTTP/零 UI/零 LLM；
//   - 全程**零 start_render、零 audition.play_material**：试听/返听在工程轨上出声，
//     wav 只作可选导出/测量，不在本包产品路径；
//   - fail-honest：无轨/无 clip/插件未就绪/参数读回不符/窗口非法一律返回带错误码的
//     Error（中文消息），不静默降级、不猜默认值。
//
// 命令面（与 584 §4 / 604 §2.2 同序）：
//
//	EnsureInstrument: rack_add_node(乐器) → set_plugin_param ×N（confirmed + actual 读回）
//	MountFX:          rack_add_node(FX) ×槽位（signal order；auto_connect）
//	Play:             [transport_set_loop] → seek → play
//	Stop:             stop → transport_clear_loop
//	SwitchFX:         stop → delete_plugin(旧 FX，失败=降级保留) → rack_add_node(新 FX) → play
//	Observe:          get_project_state（轨/clip 在场核对；未静音未知如实披露）
package auditionnode

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// SendFunc 是内核命令发送缝（与 lessonpreset.SendFunc 同形；本包不 import 课程包）。
type SendFunc func(ctx context.Context, cmd map[string]any) (map[string]any, error)

// 错误码闭集（chat 层映射 HTTP 状态 + 中文消息；测试按码断言）。
const (
	CodeKernelUnavailable = "kernel_unavailable"
	CodeInvalidInput      = "invalid_input"
	CodeNoTrack           = "no_track"
	CodeNoClip            = "no_clip"
	CodePluginNotReady    = "plugin_not_ready"
	CodeReadbackMismatch  = "param_readback_mismatch"
	CodeFXMountFailed     = "fx_mount_failed"
	CodeInvalidWindow     = "invalid_window"
	CodeTransportFailed   = "transport_failed"
	CodeObserveFailed     = "observe_failed"
	// CodeTrackMuteFailed 是轨静音开关（set_mute）失败（材料试听轨级互斥/恢复用）。
	CodeTrackMuteFailed = "track_mute_failed"
)

// Error 是 fail-honest 的运行时错误（码+中文消息）。
type Error struct {
	Code    string
	Message string
}

// Error 实现 error。
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Code + ": " + e.Message
}

func errf(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Source 是“已解析的试听源”：工程轨/片段/秒窗（不猜）。
// EndSeconds 必须 > StartSeconds（开窗由调用方按 clip 长度定尾后传入）。
type Source struct {
	TrackID      string
	ClipID       string
	StartSeconds float64
	EndSeconds   float64
	Loop         bool
}

// Param 是一条插件参数写入（归一值面；读回 |Δ|≤ReadbackTolerance）。
type Param struct {
	ParamID string
	Name    string
	Value   float64
}

// Instrument 是乐器声明（PluginID=稳定标识优先；Needle=清单模糊匹配兜底）。
type Instrument struct {
	PluginID string
	Needle   string
	Params   []Param
}

// FXSlot 是效果器链一个槽位（按信号序挂载；PluginID/Needle 与 Instrument 同口径）。
type FXSlot struct {
	PluginID string
	Needle   string
}

// FXChain 是效果器链（按序 rack_add_node 串接）。
type FXChain struct {
	Slots []FXSlot
}

// ReadbackTolerance 是 set_plugin_param 读回容差（|Δ|≤1e-3；513/584 同口径）。
const ReadbackTolerance = 1e-3

// cmdTimeoutMs 是外挂插件装载命令超时（与 lessonrender 同量级：120s）。
const cmdTimeoutMs = 120000

// Player 是试听/返听运行时编排器（无共享可变态；可并发创建）。
type Player struct {
	send SendFunc
}

// NewPlayer 构造运行时；send=nil 时所有方法返回 kernel_unavailable（不 panic）。
func NewPlayer(send SendFunc) *Player { return &Player{send: send} }

// ParamReceipt 是单参写入回执（请求值/实际读回）。
type ParamReceipt struct {
	ParamID   string
	Name      string
	Requested float64
	Actual    float64
}

// InstrumentReceipt 是 EnsureInstrument 回执。
type InstrumentReceipt struct {
	TrackID  string
	PluginID string
	Mode     string // direct_identifier | needle
	Params   []ParamReceipt
}

// FXReceipt 是 MountFX 回执。
type FXReceipt struct {
	TrackID   string
	PluginIDs []string
}

// PlayReceipt 是 Play 回执（含实际下发命令序，便于回执/探针对账）。
type PlayReceipt struct {
	TrackID         string
	ClipID          string
	IsPlaying       bool
	PositionSeconds float64
	LoopStart       float64
	LoopEnd         float64
	Commands        []string
}

// StopReceipt 是 Stop 回执（幂等：未在播也返回 ok）。
type StopReceipt struct {
	IsPlaying bool
	Commands  []string
}

// SwitchReceipt 是 SwitchFX 回执。
type SwitchReceipt struct {
	TrackID         string
	RemovedPluginID string
	NewPluginID     string
	Degraded        bool
	DegradedReason  string
	IsPlaying       bool
	Commands        []string
}

// ObserveReceipt 是工程轨/clip 只读核对回执。
type ObserveReceipt struct {
	TrackID     string
	ClipID      string
	TrackFound  bool
	ClipFound   bool
	ClipType    string
	StartBeats  float64
	LengthBeats float64
	// MuteKnown=false 表示工程面未披露静音状态（不猜；584 §2.4 未静音未知边界）。
	MuteKnown bool
	Muted     bool
	Plugins   []string
}

// sendCmd 发一条内核命令并做最小回执校验（status==error → 错误）。
func (p *Player) sendCmd(ctx context.Context, cmd map[string]any, label string) (map[string]any, error) {
	if p == nil || p.send == nil {
		return nil, errf(CodeKernelUnavailable, "内核发送缝未接（%s）", label)
	}
	reply, err := p.send(ctx, cmd)
	if err != nil {
		return nil, errf(CodeKernelUnavailable, "%s 发送失败: %v", label, err)
	}
	if reply == nil {
		return nil, errf(CodeKernelUnavailable, "%s 无回执", label)
	}
	if status, _ := reply["status"].(string); strings.EqualFold(status, "error") {
		code, _ := reply["code"].(string)
		message, _ := reply["message"].(string)
		if message == "" {
			message = code
		}
		return nil, errf(CodePluginNotReady, "%s 内核拒绝: %s", label, message)
	}
	return reply, nil
}

// firstString 取 map 中首个非空字符串键。
func firstString(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// firstFloat 取 map 中首个数值键（float64/int）。
func firstFloat(m map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		switch v := m[key].(type) {
		case float64:
			return v, true
		case int:
			return float64(v), true
		}
	}
	return 0, false
}

// validateSource 校验播放源（轨/clip/窗口必填且窗口有序）。
func validateSource(src Source) error {
	if strings.TrimSpace(src.TrackID) == "" {
		return errf(CodeNoTrack, "试听源缺 track_id（未解析到工程轨）")
	}
	if strings.TrimSpace(src.ClipID) == "" {
		return errf(CodeNoClip, "试听源缺 clip_id（答题轨上没有匹配片段）")
	}
	if !(src.EndSeconds > src.StartSeconds) {
		return errf(CodeInvalidWindow, "试听窗口非法：end_seconds(%v) 须 > start_seconds(%v)", src.EndSeconds, src.StartSeconds)
	}
	return nil
}

// resolveIdentifier 把 PluginID/Needle 解析为可挂载的插件标识：
//   - PluginID 非空 → 直接使用（direct_identifier）；
//   - 否则 Needle → plugin_list_available 清单按 name 子串匹配（needle）。
func (p *Player) resolveIdentifier(ctx context.Context, pluginID, needle, label string) (identifier, mode string, err error) {
	if id := strings.TrimSpace(pluginID); id != "" {
		return id, "direct_identifier", nil
	}
	needle = strings.ToLower(strings.TrimSpace(needle))
	if needle == "" {
		return "", "", errf(CodeInvalidInput, "%s 缺插件标识（plugin_identifier/needle 至少一个）", label)
	}
	reply, err := p.sendCmd(ctx, map[string]any{
		"cmd": "plugin_list_available", "limit": 2000, "command_timeout_ms": cmdTimeoutMs,
	}, label+".plugin_list_available")
	if err != nil {
		return "", "", err
	}
	rows, _ := reply["plugins"].([]any)
	if rows == nil {
		rows, _ = reply["items"].([]any)
	}
	for _, row := range rows {
		entry, _ := row.(map[string]any)
		if entry == nil {
			continue
		}
		name := strings.ToLower(firstString(entry, "name", "display_name"))
		if name == "" || !strings.Contains(name, needle) {
			continue
		}
		if id := firstString(entry, "plugin_identifier", "identifier", "id"); id != "" {
			return id, "needle", nil
		}
	}
	return "", "", errf(CodePluginNotReady, "%s 清单中未找到 needle=%q 的插件", label, needle)
}

// mountRackNode 经 rack 路径挂载一个插件（auto_connect=true；尾插串接）。
func (p *Player) mountRackNode(ctx context.Context, trackID, identifier, label string) (string, error) {
	reply, err := p.sendCmd(ctx, map[string]any{
		"cmd": "rack_add_node", "track_id": trackID, "plugin_identifier": identifier,
		"auto_connect": true, "x": 0, "y": 0, "command_timeout_ms": cmdTimeoutMs,
	}, label)
	if err != nil {
		return "", err
	}
	pluginID := firstString(reply, "plugin_id", "node_id")
	if pluginID == "" {
		return "", errf(CodePluginNotReady, "%s 回执无 plugin_id（插件未就绪）", label)
	}
	return pluginID, nil
}

// EnsureInstrument 在工程轨上挂乐器并写参数（写后读回 |Δ|≤1e-3）。
func (p *Player) EnsureInstrument(ctx context.Context, src Source, inst Instrument) (*InstrumentReceipt, error) {
	if strings.TrimSpace(src.TrackID) == "" {
		return nil, errf(CodeNoTrack, "挂乐器缺 track_id")
	}
	identifier, mode, err := p.resolveIdentifier(ctx, inst.PluginID, inst.Needle, "ensure_instrument")
	if err != nil {
		return nil, err
	}
	pluginID, err := p.mountRackNode(ctx, src.TrackID, identifier, "rack_add_node(instrument)")
	if err != nil {
		return nil, err
	}
	receipt := &InstrumentReceipt{TrackID: src.TrackID, PluginID: pluginID, Mode: mode}
	for _, param := range inst.Params {
		if strings.TrimSpace(param.ParamID) == "" {
			return nil, errf(CodeInvalidInput, "参数 %q 缺 param_id", param.Name)
		}
		reply, paramErr := p.sendCmd(ctx, map[string]any{
			"cmd": "set_plugin_param", "track_id": src.TrackID, "plugin_id": pluginID,
			"param_id": param.ParamID, "value": param.Value, "confirmed": true,
			"command_timeout_ms": cmdTimeoutMs,
		}, "set_plugin_param("+param.ParamID+")")
		if paramErr != nil {
			return nil, paramErr
		}
		actual, ok := firstFloat(reply, "actual_normalized_value", "new_normalised_value")
		if !ok {
			return nil, errf(CodeReadbackMismatch, "参数 %s（%s）缺读回值（actual_normalized_value）", param.ParamID, param.Name)
		}
		if math.Abs(actual-param.Value) > ReadbackTolerance {
			return nil, errf(CodeReadbackMismatch, "参数 %s（%s）读回 %v ≠ 请求 %v（|Δ|>%v）", param.ParamID, param.Name, actual, param.Value, ReadbackTolerance)
		}
		receipt.Params = append(receipt.Params, ParamReceipt{ParamID: param.ParamID, Name: param.Name, Requested: param.Value, Actual: actual})
	}
	return receipt, nil
}

// MountFX 按信号序在工程轨挂效果器链（rack 路径尾插串接）。
func (p *Player) MountFX(ctx context.Context, src Source, chain FXChain) (*FXReceipt, error) {
	if strings.TrimSpace(src.TrackID) == "" {
		return nil, errf(CodeNoTrack, "挂 FX 缺 track_id")
	}
	receipt := &FXReceipt{TrackID: src.TrackID}
	for i, slot := range chain.Slots {
		identifier, _, err := p.resolveIdentifier(ctx, slot.PluginID, slot.Needle, fmt.Sprintf("fx[%d]", i))
		if err != nil {
			return nil, err
		}
		pluginID, err := p.mountRackNode(ctx, src.TrackID, identifier, fmt.Sprintf("rack_add_node(fx[%d])", i))
		if err != nil {
			return nil, &Error{Code: CodeFXMountFailed, Message: err.Error()}
		}
		receipt.PluginIDs = append(receipt.PluginIDs, pluginID)
	}
	return receipt, nil
}

// Play 在工程轨上循环/播放试听窗口：transport_set_loop→seek→play。
func (p *Player) Play(ctx context.Context, src Source) (*PlayReceipt, error) {
	if err := validateSource(src); err != nil {
		return nil, err
	}
	receipt, err := p.playWindow(ctx, src.StartSeconds, src.EndSeconds, src.Loop)
	if err != nil {
		return nil, err
	}
	receipt.TrackID = src.TrackID
	receipt.ClipID = src.ClipID
	return receipt, nil
}

// Stop 停止播放并清理循环（幂等：未在播也返回 ok）。
func (p *Player) Stop(ctx context.Context) (*StopReceipt, error) {
	receipt := &StopReceipt{IsPlaying: false}
	if _, err := p.sendCmd(ctx, map[string]any{"cmd": "stop", "command_timeout_ms": cmdTimeoutMs}, "stop"); err != nil {
		return nil, &Error{Code: CodeTransportFailed, Message: err.Error()}
	}
	receipt.Commands = append(receipt.Commands, "stop")
	if _, err := p.sendCmd(ctx, map[string]any{"cmd": "transport_clear_loop", "command_timeout_ms": cmdTimeoutMs}, "transport_clear_loop"); err != nil {
		return nil, &Error{Code: CodeTransportFailed, Message: err.Error()}
	}
	receipt.Commands = append(receipt.Commands, "transport_clear_loop")
	return receipt, nil
}

// SwitchFX 停播→换尾部 FX→再播。rack 内节点删除未证时（delete_plugin 失败）
// 退化为“停播换 FX 再播”：保留旧 FX 并挂新 FX，回执 Degraded=true 如实披露。
func (p *Player) SwitchFX(ctx context.Context, src Source, currentFXPluginID string, next FXSlot) (*SwitchReceipt, error) {
	receipt := &SwitchReceipt{TrackID: src.TrackID, RemovedPluginID: currentFXPluginID}
	stopReceipt, err := p.Stop(ctx)
	if err != nil {
		return nil, err
	}
	receipt.Commands = append(receipt.Commands, stopReceipt.Commands...)
	removed := false
	if strings.TrimSpace(currentFXPluginID) != "" {
		if _, delErr := p.sendCmd(ctx, map[string]any{
			"cmd": "delete_plugin", "track_id": src.TrackID, "plugin_item_id": currentFXPluginID,
			"command_timeout_ms": cmdTimeoutMs,
		}, "delete_plugin(fx)"); delErr != nil {
			receipt.Degraded = true
			receipt.DegradedReason = "rack_内节点删除未证：旧 FX 保留，追加新 FX（" + delErr.Error() + "）"
		} else {
			receipt.Commands = append(receipt.Commands, "delete_plugin")
			removed = true
		}
	}
	identifier, _, resolveErr := p.resolveIdentifier(ctx, next.PluginID, next.Needle, "switch_fx")
	if resolveErr != nil {
		return nil, resolveErr
	}
	newID, mountErr := p.mountRackNode(ctx, src.TrackID, identifier, "rack_add_node(fx)")
	if mountErr != nil {
		return nil, &Error{Code: CodeFXMountFailed, Message: mountErr.Error()}
	}
	receipt.Commands = append(receipt.Commands, "rack_add_node")
	receipt.NewPluginID = newID
	if removed {
		receipt.Degraded = false
		receipt.DegradedReason = ""
	}
	playReceipt, playErr := p.Play(ctx, src)
	if playErr != nil {
		return nil, playErr
	}
	receipt.Commands = append(receipt.Commands, playReceipt.Commands...)
	receipt.IsPlaying = playReceipt.IsPlaying
	return receipt, nil
}

// Observe 只读核对工程轨/clip 在场（get_project_state；不猜、不静默）。
func (p *Player) Observe(ctx context.Context, src Source) (*ObserveReceipt, error) {
	if strings.TrimSpace(src.TrackID) == "" {
		return nil, errf(CodeNoTrack, "核对缺 track_id")
	}
	reply, err := p.sendCmd(ctx, map[string]any{"cmd": "get_project_state", "command_timeout_ms": cmdTimeoutMs}, "get_project_state")
	if err != nil {
		return nil, &Error{Code: CodeObserveFailed, Message: err.Error()}
	}
	state, _ := reply["state"].(map[string]any)
	if state == nil {
		state = reply
	}
	receipt := &ObserveReceipt{TrackID: src.TrackID, ClipID: src.ClipID}
	tracks, _ := state["tracks"].([]any)
	for _, row := range tracks {
		entry, _ := row.(map[string]any)
		if entry == nil {
			continue
		}
		trackID := firstString(entry, "track_id", "id")
		if trackID != src.TrackID {
			continue
		}
		receipt.TrackFound = true
		if plugins, ok := entry["plugins"].([]any); ok {
			for _, plugin := range plugins {
				pluginEntry, _ := plugin.(map[string]any)
				if id := firstString(pluginEntry, "plugin_id", "id"); id != "" {
					receipt.Plugins = append(receipt.Plugins, id)
				}
			}
		}
		if muted, ok := entry["muted"].(bool); ok {
			receipt.MuteKnown = true
			receipt.Muted = muted
		}
	}
	clips, _ := state["clips"].([]any)
	for _, row := range clips {
		entry, _ := row.(map[string]any)
		if entry == nil {
			continue
		}
		clipID := firstString(entry, "id", "clip_id")
		if clipID != src.ClipID {
			continue
		}
		receipt.ClipFound = true
		receipt.ClipType = firstString(entry, "clip_type", "type")
		if beats, ok := firstFloat(entry, "start_beat"); ok {
			receipt.StartBeats = beats
		}
		if beats, ok := firstFloat(entry, "length_beats"); ok {
			receipt.LengthBeats = beats
		}
	}
	if !receipt.TrackFound {
		return nil, errf(CodeNoTrack, "工程内找不到轨 %q（答题轨已被删除/改名？）", src.TrackID)
	}
	if !receipt.ClipFound {
		return nil, errf(CodeNoClip, "工程内轨 %q 找不到片段 %q（还没有内容或片段已被删除）", src.TrackID, src.ClipID)
	}
	return receipt, nil
}

// TrackInfo 是工程轨面的只读快照（材料试听轨级互斥用）。
// MuteKnown=false 表示 get_project_state 未披露静音态（不猜：调用方不得按「已知未静音」处理）。
type TrackInfo struct {
	TrackID   string
	Name      string
	Muted     bool
	MuteKnown bool
}

// Tracks 只读列出工程轨（get_project_state；轨道表缺失/内核拒绝 = fail-honest）。
func (p *Player) Tracks(ctx context.Context) ([]TrackInfo, error) {
	reply, err := p.sendCmd(ctx, map[string]any{"cmd": "get_project_state", "command_timeout_ms": cmdTimeoutMs}, "get_project_state")
	if err != nil {
		return nil, &Error{Code: CodeObserveFailed, Message: err.Error()}
	}
	state, _ := reply["state"].(map[string]any)
	if state == nil {
		state = reply
	}
	rows, _ := state["tracks"].([]any)
	tracks := make([]TrackInfo, 0, len(rows))
	for _, row := range rows {
		entry, _ := row.(map[string]any)
		if entry == nil {
			continue
		}
		trackID := firstString(entry, "track_id", "id")
		if trackID == "" {
			continue
		}
		info := TrackInfo{TrackID: trackID, Name: firstString(entry, "track_name", "name")}
		// 工程面（ui/state 投影）用 muted，内核轨树用 mute；两者都认，未知=不猜。
		if muted, ok := entry["muted"].(bool); ok {
			info.Muted, info.MuteKnown = muted, true
		} else if muted, ok := entry["mute"].(bool); ok {
			info.Muted, info.MuteKnown = muted, true
		}
		tracks = append(tracks, info)
	}
	return tracks, nil
}

// SetTrackMute 设置工程轨静音（set_mute；材料试听轨级互斥/恢复用，幂等）。
func (p *Player) SetTrackMute(ctx context.Context, trackID string, muted bool) error {
	if strings.TrimSpace(trackID) == "" {
		return errf(CodeNoTrack, "轨静音开关缺 track_id")
	}
	if _, err := p.sendCmd(ctx, map[string]any{
		"cmd": "set_mute", "track_id": trackID, "mute": muted, "command_timeout_ms": cmdTimeoutMs,
	}, "set_mute"); err != nil {
		return &Error{Code: CodeTrackMuteFailed, Message: err.Error()}
	}
	return nil
}
