package lessonpreset

// 522 LOOPTEMPO-1：工程运行时速度读缝——lessonrun.TempoReader 的生产实现。
// 经既有 kernel send 缝发 get_project_state，读回包 state.music_context.
// tempo_bpm 运行时值（读法同 chat/edu_jam_chat.go tempo_set 谓词先例；
// music_context.tempo_bpm 在现行内核回包上已有，无需内核新命令——522
// 停止条件核查通过）。生产接线=chat server 装配段把 NewTempoReader(send)
// 注入 lessonrun.Engine（同 516 的 RunPresetRunner 注入模式；本卡文件域
// 不含 chat/server.go，接线留装配卡一行补）。

import (
	"context"
	"encoding/json"

	"vit-daw-agent/internal/lessonrun"
)

// 编译期断言：满足 522 速度缝。
var _ lessonrun.TempoReader = (*kernelTempoReader)(nil)

type kernelTempoReader struct {
	send SendFunc
}

// NewTempoReader 以内核发送缝构造速度读缝。
func NewTempoReader(send SendFunc) lessonrun.TempoReader {
	return &kernelTempoReader{send: send}
}

// ProjectTempoBPM 读工程当前速度（bpm）。任何读失败/形态不符/bpm<=0 都
// 返回 ok=false（调用方=lessonrun 引擎按「速度不可得→loop 拒配+披露」
// 处理，本缝不猜默认速度）。
func (r *kernelTempoReader) ProjectTempoBPM(t lessonrun.PresetTarget) (float64, bool) {
	_ = t // ProjectUUID 留痕由 send 缝外的调用方承载；命令面打到活跃工程
	reply, err := r.send(context.Background(), map[string]any{
		"cmd":                "get_project_state",
		"command_timeout_ms": presetCommandTimeoutMs,
	})
	if err != nil {
		return 0, false
	}
	state, _ := reply["state"].(map[string]any)
	if state == nil {
		state = reply
	}
	mc, _ := state["music_context"].(map[string]any)
	if mc == nil {
		return 0, false
	}
	bpm := tempoFloatOf(mc["tempo_bpm"])
	if bpm <= 0 {
		return 0, false
	}
	return bpm, true
}

// tempoFloatOf 与 chat/edu_jam_chat.go eduJamFloatOf 同口径（数字形态闭集：
// float64/int/json.Number；其余=不可得）。
func tempoFloatOf(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}
