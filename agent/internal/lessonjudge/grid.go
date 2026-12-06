// Package lessonjudge 的节奏步起点网格口径（566 EDITOR-GENERIC-PALETTE-1 A）。
//
// 网格由课程数据声明（乐局文档 answer.grid → lessonrun.StepConfig.AnswerGrid），
// 判定器只消费调用方传入的 Grid，不再按 step kind 硬编码；未声明=缺省十六分
// 网格。判定结果里的条件 ID 与白话文案随网格变化（eighths → *_eighth_grid /
// 「八分」），本课（s13–s16 声明 eighth）的条件 ID 与改动前逐字一致。
package lessonjudge

import (
	"fmt"
	"strings"
)

// Grid 是节奏步的起点网格口径（闭集 eighth|sixteenth）。
type Grid string

const (
	// GridEighth 是八分音符网格（起点 = 0.5 拍的整数倍）。
	GridEighth Grid = "eighth"
	// GridSixteenth 是十六分音符网格（起点 = 0.25 拍的整数倍；缺省口径）。
	GridSixteenth Grid = "sixteenth"
)

// ParseGrid 解析步配置声明的网格值：空=缺省十六分；eighth/sixteenth 合法；
// 其它值 fail-closed 返回错误（不静默取缺省）。
func ParseGrid(raw string) (Grid, error) {
	switch strings.TrimSpace(raw) {
	case "":
		return GridSixteenth, nil
	case string(GridEighth):
		return GridEighth, nil
	case string(GridSixteenth):
		return GridSixteenth, nil
	default:
		return "", fmt.Errorf("lessonjudge: unknown answer grid %q (valid: eighth, sixteenth; empty=sixteenth)", raw)
	}
}

// normalized 把零值/未知 Grid 归一为缺省十六分（判定器的防御性兜底；正常
// 路径由 ParseGrid 在调用方 fail-closed 校验）。
func (g Grid) normalized() Grid {
	if g == GridEighth {
		return GridEighth
	}
	return GridSixteenth
}

// subd 是每拍网格数（八分=2、十六分=4；onGrid/firstOffGridIndex 的入参口径）。
func (g Grid) subd() int {
	if g.normalized() == GridEighth {
		return 2
	}
	return 4
}

// gridName 是白话文案里的网格名（「八分」/「十六分」）。
func (g Grid) gridName() string {
	if g.normalized() == GridEighth {
		return "八分"
	}
	return "十六分"
}

// conditionSuffix 是硬条件 ID 里的网格后缀（eighth_grid / sixteenth_grid），
// 保证本课（p1=eighth、p3=sixteenth）条件 ID 与 566 前逐字一致。
func (g Grid) conditionSuffix() string {
	if g.normalized() == GridEighth {
		return "eighth_grid"
	}
	return "sixteenth_grid"
}

// factLabel 是 ConditionReport.Fact 里的网格事实标签（grid=1/2 / grid=1/4）。
func (g Grid) factLabel() string {
	if g.normalized() == GridEighth {
		return "grid=1/2"
	}
	return "grid=1/4"
}
