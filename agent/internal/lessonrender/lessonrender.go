// Package lessonrender：527 LESSON-FINALVERSION-1 第二步——S19 成曲两版渲染
// 生产缝（冻结契约 coord/runs/LESSON-FINALVERSION-1/CONTRACT.md §2 渲染配方 /
// §8 D6 裁定：真 TrackNotesReader 归本卡接线）。
//
// 三个组件，全部经同一内核发送缝（SendFunc，与 lessonpreset 同形）：
//   - KernelTrackNotesReader：答题轨权威读缝的内核实现（lessonrun.TrackNotesReader
//     的生产侧；get_project_state 解析轨/clip → get_midi_clip_notes → 窗过滤）。
//     接线后同时解堵 E4 practice 提交的生产读面（D6 显式申报）。
//   - VersionsRenderer：成曲两版渲染管线（513 型：瞬态渲染轨 + 读前写后台账 +
//     Surge 音色态逐参写读回 + start_render + NON-SILENCE 判定）。
//   - 版本 B 音色源：Surge XT 工厂 .fxp 直读转写（srcpreset.ParsePresetFile）→
//     BuildWritePlan（live 面 typed 写入计划，473 Leg-S 通道）→ 逐参写+读回
//     |Δ|≤1e-3。诚实边界=验通道不验音色保真（473 同款）。
//
// 两条决定性事实的落地形态（契约 §0）：
//   - 内核端口写死 5555 → 双内核不可行 → 渲染在学生活工程上执行：瞬态渲染轨
//     add/delete + mute 读前写后显式还原（s19 无 A2 重放面，显式还原是唯一
//     兜底——契约 §2.5 D7）；禁止 new_project（会卸载活编辑器摧毁课堂）。
//   - 渲染源=答题轨窗口实读（TrackNotesReader 缝），写 SMF 副本进 seq 目录
//     作渲染源取证件；快照库只作交叉核对 fact（契约 §2.1）。
//
// 零栈红线：本包零 LLM；除本包缝内的内核命令外零进程。测试全部注入 fake
// send（进程内假内核），零真实栈依赖。
package lessonrender

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// SendFunc 与 lessonpreset 的内核发送缝同形：发一条内核命令、收回复 map。
type SendFunc func(ctx context.Context, cmd map[string]any) (map[string]any, error)

// 命令超时（渲染/读回均内核命令面；慢命令面=instantiate/get_plugin_parameters
// 用长窗——513 同参量级）。
const (
	cmdTimeoutMsDefault = 60000
	cmdTimeoutMsLong    = 120000
)

// pluginLoadWait 是外部插件异步装载窗（var：测试可缩短——513 :762 同款 2s）。
var pluginLoadWait = 2 * time.Second

// 回复规约（lessonpreset.presetReply* 同型拷贝——454 copy over abstraction）。

func replyStatus(reply map[string]any) string {
	if reply == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"])))
}

func replyOK(reply map[string]any) bool {
	s := replyStatus(reply)
	return s == "ok" || s == "success"
}

func replyError(reply map[string]any) string {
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

// sendCmd 发一条内核命令并做 status 规约（非 ok=error）。
func sendCmd(ctx context.Context, send SendFunc, cmd map[string]any, what string) (map[string]any, error) {
	if _, ok := cmd["command_timeout_ms"]; !ok {
		cmd["command_timeout_ms"] = cmdTimeoutMsDefault
	}
	reply, err := send(ctx, cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	if !replyOK(reply) {
		return nil, fmt.Errorf("%s failed: %s", what, replyError(reply))
	}
	return reply, nil
}

// rowsOf / firstString / firstBool / projectStateOf 是内核回包行的只读解析
// （lessonpreset 同型；别名链沿 chat/server.go / tom 投影先例）。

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

func firstFloat(row map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		switch n := row[key].(type) {
		case float64:
			return n, true
		case int:
			return float64(n), true
		}
	}
	return 0, false
}

// projectStateOf 取 get_project_state 回包的 state 体（legacy_reply 兼容：
// 有 state 键用之，否则回包本体即 state——lessonpreset.parseKernelTracks 同法）。
func projectStateOf(reply map[string]any) map[string]any {
	if m, ok := reply["state"].(map[string]any); ok {
		return m
	}
	return reply
}
