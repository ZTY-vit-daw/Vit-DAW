// Package lessonpreset — 课程线 A-5：答题区预置（A1）与进题切状态（A2）的
// 固定脚本。零 LLM、零栈；结构对齐 511 LESSONRUN-1 契约 §4.3 的
// PresetRunner 缝（包独立，不进 lessonrun / chat/server.go——511 实现在飞，
// 接线随 511 合入后由主管小卡接上）。
//
// 命令驱动经既有 kernel send 缝（仿 chat/tutor_sim.go:574 先例：send 收
// map 命令、回 map 回复，回复 status=ok|success 视为成功）。命令面全部取自
// 仓库现行命令（503 勘察 §5.3-5 / catalog.go）：
//
//	get_project_state         读轨面（只读，id/name/mute 别名链同 chat/server.go:6244 先例）
//	add_track                 追加到现有轨之后（内核无命名参数，入参被忽略——503 §5.3-5）
//	rename_track              两步命名（add_track 后紧跟）
//	set_mute                  轨静音
//	set_time_signature        单值拍号（KERNEL-TIMESIG-1）
//	set_time_signature_table  拍号表整表替换（490 AGENT-TIMESIG-TABLE-1）
//	transport_set_loop        循环区间（秒）
//	set_click                 节拍器开关
//
// 语义裁定（对齐验收清单 A1/A2 与 §5-5）：
//   - A1 名字闭集「答题一/答题二/答题三/鼓」，加在现有轨之后（add_track 天然
//     末尾插入），四轨全静音；幂等——重入时已对名轨跳过建轨只补静音；学生
//     原有内容零触碰（脚本对闭集外轨只读）。
//   - A2 全部绝对设定值（从任何题跳任何题一致，验收清单 A2 断言）：解静音
//     该题答题轨、静音闭集内其余轨；拍号单值或整表（表非空走表命令）；
//     实践步 transport_set_loop 绝对区间（秒）；set_click 按 P3 门绝对设定。
//     每条设定命令无条件重发（内核侧漂移也被拉回，契约 §5 恢复重放语义）。
//
// time_unit 纪律（d755adbb 教训）：本包不发 insert 类命令（A1 只建空轨、
// A2 只切状态），无需 time_unit；若后续把 S18 参照节奏预置（insert_midi_clip
// / add_midi_notes）并进来，必须显式带 "time_unit": "beats"——冻结契约 §4.3
// 接口未含内容预置，本卡不扩。
package lessonpreset

import (
	"context"
	"fmt"
	"strings"
)

// SendFunc 与 chat/tutor_sim.go 的 send 缝同形：发一条内核命令、收回复 map。
type SendFunc func(ctx context.Context, cmd map[string]any) (map[string]any, error)

// AnswerTrackNames 是答题轨名字闭集（验收清单 §5-5 主管默认：依次
// 「答题一」「答题二」「答题三」「鼓」；三次实践依次用答题一/二/三）。
// 闭集顺序即建轨顺序；EnterStepPreset 的 mute 切换域也限定在该闭集。
var AnswerTrackNames = []string{"答题一", "答题二", "答题三", "鼓"}

const presetCommandTimeoutMs = 60000

// PresetTarget 预置目标（契约 §4.3 形态）。ProjectUUID 仅随回执透传留痕；
// 工程身份核验属引擎层（契约 §5 隔离键=project UUID，不在本包复核）。
type PresetTarget struct {
	ProjectUUID string
}

// MeterTableEntry 是拍号表一行（与内核 set_time_signature_table 同形：
// start_bar 从 1 起、严格递增、首行必须为 1）。
type MeterTableEntry struct {
	StartBar    int `json:"start_bar"`
	Numerator   int `json:"numerator"`
	Denominator int `json:"denominator"`
}

// MeterSpec 是进题拍号的绝对设定：Table 非空走 set_time_signature_table
// （整表替换，谱内换拍号课程材料用）；否则 Numerator/Denominator>0 时走
// 单值 set_time_signature；两者皆缺省=该步不改拍号（回执 mode="none"）。
type MeterSpec struct {
	Numerator   int
	Denominator int
	Table       []MeterTableEntry
}

// LoopRegion 是实践步循环区间（绝对秒；transport_set_loop 参数面为秒）。
// 课程配置按小节×拍号×速度折算成秒后传入，本包不做折算（零栈确定性：
// 折算依据不进预置脚本）。
type LoopRegion struct {
	StartSeconds float64 `json:"start_seconds"`
	EndSeconds   float64 `json:"end_seconds"`
}

// StepAudioConfig 是进题步的音频状态配置（契约 §4.3 形态）。全部字段都是
// 绝对设定值；AnswerTrack 空=该步无答题轨出声（闭集内四轨全静音）。
// ClickEnabled=false 表示该步不带节拍器出题（P3 门），同样显式下发。
type StepAudioConfig struct {
	AnswerTrack  string
	Meter        MeterSpec
	Loop         *LoopRegion // nil=该步不设循环（knowledge 步）
	ClickEnabled bool
}

// MeterReceipt 披露进题实际下发的拍号形态（回执契约 T14 detail 的 meter）。
type MeterReceipt struct {
	Mode        string            `json:"mode"` // "single" | "table" | "none"
	Numerator   int               `json:"numerator,omitempty"`
	Denominator int               `json:"denominator,omitempty"`
	Entries     []MeterTableEntry `json:"entries,omitempty"`
}

// PresetReceipt 预置回执（契约 §4.3 / T14 detail / E1·E2 preset 载荷并集）。
// A1 面：TracksAdded / TracksSkipped / AllMuted / ExistingContentUntouched；
// A2 面：UnmutedTrack / MutedTracks / Meter / LoopRegion / ClickEnabled。
type PresetReceipt struct {
	ProjectUUID string `json:"project_uuid"`

	// A1（启动预置）
	TracksAdded   []string `json:"tracks_added,omitempty"`
	TracksSkipped []string `json:"tracks_skipped,omitempty"` // 幂等重入：已对名轨只补静音
	AllMuted      bool     `json:"all_muted"`
	// ExistingContentUntouched 由脚本结构保证：闭集外轨零 mutation 命令
	//（负例测试锚定）。中链失败走 error 返回，本字段不谎报成功。
	ExistingContentUntouched bool `json:"existing_content_untouched"`

	// A2（进题切状态）
	UnmutedTrack string        `json:"unmuted_track,omitempty"`
	MutedTracks  []string      `json:"muted_tracks,omitempty"`
	Meter        *MeterReceipt `json:"meter,omitempty"`
	LoopRegion   *LoopRegion   `json:"loop_region,omitempty"`
	ClickEnabled bool          `json:"click_enabled"`
}

// PresetRunner 是 511 契约 §4.3 冻结的消费接口（引擎消费，本包提供实现）。
type PresetRunner interface {
	PresetAnswerArea(t PresetTarget) (PresetReceipt, error)
	EnterStepPreset(t PresetTarget, cfg StepAudioConfig) (PresetReceipt, error)
}

// NewPresetRunner 以给定 send 缝构造固定脚本执行器。
func NewPresetRunner(send SendFunc) PresetRunner {
	return &kernelPresetRunner{send: send}
}

type kernelPresetRunner struct {
	send SendFunc
}

// kernelTrack 是从 get_project_state 读回的一行轨面（只读视图）。
type kernelTrack struct {
	ID    string
	Name  string
	Muted bool
}

// ---- 回复规约（仿 tutorSimKernelReplyStatus/Error） ----

func presetReplyStatus(reply map[string]any) string {
	if reply == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"])))
}

func presetReplyOK(reply map[string]any) bool {
	s := presetReplyStatus(reply)
	return s == "ok" || s == "success"
}

func presetReplyError(reply map[string]any) string {
	if reply == nil {
		return "nil reply"
	}
	for _, key := range []string{"error", "message"} {
		if s := strings.TrimSpace(fmt.Sprint(reply[key])); s != "" && s != "<nil>" {
			return s
		}
	}
	return "unknown kernel error"
}

func (r *kernelPresetRunner) sendCmd(ctx context.Context, cmd map[string]any, what string) (map[string]any, error) {
	if cmd["command_timeout_ms"] == nil {
		cmd["command_timeout_ms"] = presetCommandTimeoutMs
	}
	reply, err := r.send(ctx, cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	if !presetReplyOK(reply) {
		return nil, fmt.Errorf("%s failed: %s", what, presetReplyError(reply))
	}
	return reply, nil
}

// ---- 轨面读取（只读；别名链同 chat/server.go:6244 / tom 投影先例） ----

func rowsOf(v any) []map[string]any {
	rows, _ := v.([]any)
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if m, ok := row.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func firstString(row map[string]any, keys ...string) string {
	for _, key := range keys {
		if s, ok := row[key].(string); ok {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func firstBool(row map[string]any, keys ...string) bool {
	for _, key := range keys {
		if b, ok := row[key].(bool); ok {
			return b
		}
	}
	return false
}

func parseKernelTracks(reply map[string]any) []kernelTrack {
	var state map[string]any
	if m, ok := reply["state"].(map[string]any); ok {
		state = m
	} else {
		state = reply
	}
	tracks := make([]kernelTrack, 0, len(AnswerTrackNames))
	for _, row := range rowsOf(state["tracks"]) {
		tracks = append(tracks, kernelTrack{
			ID:    firstString(row, "track_id", "id"),
			Name:  firstString(row, "track_name", "name"),
			Muted: firstBool(row, "mute", "muted", "is_muted"),
		})
	}
	return tracks
}

func (r *kernelPresetRunner) readTracks(ctx context.Context) ([]kernelTrack, error) {
	reply, err := r.sendCmd(ctx, map[string]any{"cmd": "get_project_state"}, "get_project_state")
	if err != nil {
		return nil, err
	}
	return parseKernelTracks(reply), nil
}

func findTrackByName(tracks []kernelTrack, name string) (kernelTrack, bool) {
	for _, t := range tracks {
		if t.Name == name {
			return t, true
		}
	}
	return kernelTrack{}, false
}

// ---- A1：启动预置答题区 ----

// PresetAnswerArea 建四条答题轨（闭集名、现有轨之后）并全部静音；幂等：
// 已对名轨跳过建轨只补静音；闭集外轨零触碰（只经 get_project_state 读）。
func (r *kernelPresetRunner) PresetAnswerArea(t PresetTarget) (PresetReceipt, error) {
	ctx := context.Background()
	receipt := PresetReceipt{ProjectUUID: t.ProjectUUID}

	tracks, err := r.readTracks(ctx)
	if err != nil {
		return receipt, err
	}

	// add_track 无命名参数（内核入参被忽略、固定 "Track N"、末尾插入——
	// 503 §5.3-5），命名必须 rename_track 两步；闭集顺序即验收 §5-5 顺序。
	for _, name := range AnswerTrackNames {
		existing, found := findTrackByName(tracks, name)
		if !found {
			reply, err := r.sendCmd(ctx, map[string]any{"cmd": "add_track"}, "add_track")
			if err != nil {
				return receipt, err
			}
			trackID := strings.TrimSpace(fmt.Sprint(reply["track_id"]))
			if trackID == "" {
				return receipt, fmt.Errorf("add_track returned no track_id")
			}
			if _, err := r.sendCmd(ctx, map[string]any{
				"cmd": "rename_track", "track_id": trackID, "name": name,
			}, "rename_track"); err != nil {
				return receipt, err
			}
			if _, err := r.sendCmd(ctx, map[string]any{
				"cmd": "set_mute", "track_id": trackID, "mute": true,
			}, "set_mute"); err != nil {
				return receipt, err
			}
			receipt.TracksAdded = append(receipt.TracksAdded, name)
			continue
		}
		// 幂等重入：已对名轨跳过建轨；A1 语义=四轨全静音，未静音则补。
		if !existing.Muted {
			if _, err := r.sendCmd(ctx, map[string]any{
				"cmd": "set_mute", "track_id": existing.ID, "mute": true,
			}, "set_mute"); err != nil {
				return receipt, err
			}
		}
		receipt.TracksSkipped = append(receipt.TracksSkipped, name)
	}

	receipt.AllMuted = true                 // 成功路径上四轨均经 set_mute(true) 到位
	receipt.ExistingContentUntouched = true // 结构保证：闭集外轨零 mutation
	return receipt, nil
}

// ---- A2：进题切状态（全部绝对设定值） ----

// validateMeter 在发命令前做 fail-closed 校验（内核侧另有同口径校验；
// agent 侧先行校验保证「校验失败=零命令下发」，不做半套状态切换）。
func validateMeter(spec MeterSpec) error {
	if len(spec.Table) > 0 {
		for i, e := range spec.Table {
			if e.Numerator < 1 || e.Numerator > 64 || e.Denominator < 1 || e.Denominator > 64 {
				return fmt.Errorf("meter table entry %d: numerator/denominator must be 1..64 (got %d/%d)", i, e.Numerator, e.Denominator)
			}
			if e.StartBar < 1 {
				return fmt.Errorf("meter table entry %d: start_bar must be >= 1 (got %d)", i, e.StartBar)
			}
			if i == 0 {
				if e.StartBar != 1 {
					return fmt.Errorf("meter table first entry must start at bar 1 (got %d)", e.StartBar)
				}
				continue
			}
			if e.StartBar <= spec.Table[i-1].StartBar {
				return fmt.Errorf("meter table start_bar must be strictly increasing (entry %d: %d <= %d)", i, e.StartBar, spec.Table[i-1].StartBar)
			}
		}
		return nil
	}
	if spec.Numerator != 0 || spec.Denominator != 0 {
		if spec.Numerator < 1 || spec.Numerator > 64 || spec.Denominator < 1 || spec.Denominator > 64 {
			return fmt.Errorf("time signature numerator/denominator must be 1..64 (got %d/%d)", spec.Numerator, spec.Denominator)
		}
	}
	return nil
}

// EnterStepPreset 按题切音频状态：解静音 cfg.AnswerTrack、静音闭集内其余
// 轨；拍号单值或整表；实践步 transport_set_loop 绝对区间；set_click 绝对
// 设定。全部命令无条件重发（绝对值语义：内核侧任何漂移都被拉回，契约 §5
// 「恢复后幂等重放 A2 预置」由此成立）。
func (r *kernelPresetRunner) EnterStepPreset(t PresetTarget, cfg StepAudioConfig) (PresetReceipt, error) {
	ctx := context.Background()
	receipt := PresetReceipt{ProjectUUID: t.ProjectUUID}

	// 入口 fail-closed：配置不合法=零命令下发（先校验后触碰内核）。
	if err := validateMeter(cfg.Meter); err != nil {
		return receipt, err
	}
	if cfg.Loop != nil {
		if cfg.Loop.StartSeconds < 0 || cfg.Loop.EndSeconds <= cfg.Loop.StartSeconds {
			return receipt, fmt.Errorf("loop region requires 0 <= start < end seconds (got [%v, %v])", cfg.Loop.StartSeconds, cfg.Loop.EndSeconds)
		}
	}

	tracks, err := r.readTracks(ctx)
	if err != nil {
		return receipt, err
	}

	// mute 切换域=答题轨闭集。AnswerTrack 必须已存在（A1 先行；缺失=
	// 预置链序破坏，fail-closed 不静默）。
	if cfg.AnswerTrack != "" && !containsName(AnswerTrackNames, cfg.AnswerTrack) {
		return receipt, fmt.Errorf("answer track %q not in closed set %v", cfg.AnswerTrack, AnswerTrackNames)
	}
	// FIX-LESSON-RESUME-A1-1：A2 前置校验四条答题轨真实存在（620 真栈：工程被覆盖后
	// 只剩答题三/鼓，A2 仍按「四条都在」返回成功，下游编辑器/answer_clip 全断）。
	// 缺任一=fail-closed（中文点名缺哪几条；零 set_mute 下发，不假装成功）。
	var missingAnswerTracks []string
	answerTracks := make([]kernelTrack, 0, len(AnswerTrackNames))
	for _, name := range AnswerTrackNames {
		track, found := findTrackByName(tracks, name)
		if !found {
			missingAnswerTracks = append(missingAnswerTracks, name)
			continue
		}
		answerTracks = append(answerTracks, track)
	}
	if len(missingAnswerTracks) > 0 {
		return receipt, fmt.Errorf(
			"A2 预置失败：答题轨缺失 %v（四条答题轨须先经 A1 PresetAnswerArea 建齐；fail-closed，不假装成功、零 mute 命令下发）",
			missingAnswerTracks)
	}
	for _, track := range answerTracks {
		shouldMute := track.Name != cfg.AnswerTrack
		if _, err := r.sendCmd(ctx, map[string]any{
			"cmd": "set_mute", "track_id": track.ID, "mute": shouldMute,
		}, "set_mute"); err != nil {
			return receipt, err
		}
		if shouldMute {
			receipt.MutedTracks = append(receipt.MutedTracks, track.Name)
		} else {
			receipt.UnmutedTrack = track.Name
		}
	}

	// 拍号：表非空走整表替换（绝对表），否则单值；两者皆缺省不改拍号。
	switch {
	case len(cfg.Meter.Table) > 0:
		entries := make([]any, 0, len(cfg.Meter.Table))
		for _, e := range cfg.Meter.Table {
			entries = append(entries, map[string]any{
				"start_bar": e.StartBar, "numerator": e.Numerator, "denominator": e.Denominator,
			})
		}
		if _, err := r.sendCmd(ctx, map[string]any{
			"cmd": "set_time_signature_table", "entries": entries,
		}, "set_time_signature_table"); err != nil {
			return receipt, err
		}
		tableCopy := append([]MeterTableEntry(nil), cfg.Meter.Table...)
		receipt.Meter = &MeterReceipt{Mode: "table", Entries: tableCopy}
	case cfg.Meter.Numerator != 0 || cfg.Meter.Denominator != 0:
		if _, err := r.sendCmd(ctx, map[string]any{
			"cmd":       "set_time_signature",
			"numerator": cfg.Meter.Numerator, "denominator": cfg.Meter.Denominator,
		}, "set_time_signature"); err != nil {
			return receipt, err
		}
		receipt.Meter = &MeterReceipt{
			Mode: "single", Numerator: cfg.Meter.Numerator, Denominator: cfg.Meter.Denominator,
		}
	default:
		receipt.Meter = &MeterReceipt{Mode: "none"}
	}

	// 实践步循环区间（绝对秒）。
	if cfg.Loop != nil {
		if _, err := r.sendCmd(ctx, map[string]any{
			"cmd":           "transport_set_loop",
			"start_seconds": cfg.Loop.StartSeconds, "end_seconds": cfg.Loop.EndSeconds,
		}, "transport_set_loop"); err != nil {
			return receipt, err
		}
		receipt.LoopRegion = &LoopRegion{
			StartSeconds: cfg.Loop.StartSeconds, EndSeconds: cfg.Loop.EndSeconds,
		}
	}

	// 节拍器（P3 门）：绝对设定，false 也显式下发。
	if _, err := r.sendCmd(ctx, map[string]any{
		"cmd": "set_click", "enabled": cfg.ClickEnabled,
	}, "set_click"); err != nil {
		return receipt, err
	}
	receipt.ClickEnabled = cfg.ClickEnabled
	return receipt, nil
}

func containsName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}
