// Package lessonjudge：模拟课（教材第二单元「旋律写作」）实践题的硬条件与
// 手法判定器。零栈、零 LLM：输入只有音符列表（拍为单位的起点/时值 + MIDI
// 音高），输出只有结构化判定结果（过/不过 + 每条硬条件一条白话文案）。
//
// 规则来源（判定语义的定稿锚点，不改语义）：
//   - 课程设计定稿 coord/lesson-designs/music-creation-unit2/LESSON-V2-DRAFT.md
//     §实践一（节奏步 3 条 + 音高步四形态硬条件表）、§实践二（四种手法必要
//     条件 + 教材示例）、§实践三（节奏步 2 条；音高步无硬条件）；
//   - 验收清单 coord/lesson-designs/music-creation-unit2/ACCEPTANCE-CHECKLIST.md
//     S13–S18 与 §3 末硬条件负例段。
//
// 计算形态仿 agent/internal/edu/command.go 的先例（音程/序列/方向计算、
// fail-closed 输入、结构化输出 + 中文文案）；不复用 edu/transform.go 学术族。
//
// 容差：拍数比较一律用 1e-6 容差（与 edu/command.go range_beats 同口径）。
package lessonjudge

import (
	"fmt"
	"math"
)

// BeatEpsilon 是拍数比较的容差。
const BeatEpsilon = 1e-6

// Note 是一个音的事件：Start 为自片段起点起的拍偏移，Duration 为拍数，
// Pitch 为 MIDI 音高（C4=60）。判定只消费这三个字段。
type Note struct {
	Start    float64
	Duration float64
	Pitch    int
}

// ConditionReport 是一条硬条件的判定结果。不过时 Phrase 给出白话文案
// （指认是哪一条不过、差在哪）；Fact 是程序算出的事实数值，供记录与
// 软条件评议（A7）复用。
type ConditionReport struct {
	ID     string `json:"id"`
	Pass   bool   `json:"pass"`
	Phrase string `json:"phrase,omitempty"`
	Fact   string `json:"fact,omitempty"`
}

// StepResult 是一步（节奏步 / 音高步 / 一个手法）的整体判定：
// 所有硬条件都过才算过（定稿：「硬条件不过就是不过」）。
type StepResult struct {
	Pass       bool              `json:"pass"`
	Conditions []ConditionReport `json:"conditions"`
}

// MelodyForm 是实践一的四条旋律线形态（定稿 §板块三的四种，不是互斥
// 分类，只作硬条件选择的键）。
type MelodyForm string

const (
	FormFreeCurve   MelodyForm = "free_curve"   // 自由曲线
	FormFlatLine    MelodyForm = "flat_line"    // 平直线
	FormGentleMotion MelodyForm = "gentle_motion" // 平缓进行
	FormUndulating  MelodyForm = "undulating"   // 跌宕起伏
)

// TechniqueKind 是实践二的四种发展手法。AmplifyMeterChange 暂不启用
// （见 judgeAmplifyMeterChange 的 TODO）。
type TechniqueKind string

const (
	TechOrnament          TechniqueKind = "ornament"            // 加花
	TechRhythmChange      TechniqueKind = "rhythm_change"       // 改变节奏
	TechAmplifyMeterChange TechniqueKind = "amplify_meter_change" // 节奏放大并改变节拍（未启用）
	TechMelodyShift       TechniqueKind = "melody_shift"        // 旋律移位并作节奏变化
)

// JudgePractice1Rhythm 判定实践一节奏步硬条件（定稿 §实践一；四小题相同）：
//   - p1_rhythm.total_beats_8：时值合计正好填满两小节（8 拍，4/4）；
//   - p1_rhythm.starts_on_<grid>_grid：每个音的起点落在步配置声明的网格上
//     （566：网格由调用方传入，不再按 step kind 硬编码；本课声明 eighth，
//     条件 ID 与改动前逐字一致）；
//   - p1_rhythm.min_four_notes：至少 4 个音。
//
// 输入非法（起点为负、时值非正）返回 nil 与错误（fail-closed）。
func JudgePractice1Rhythm(notes []Note, grid Grid) (*StepResult, error) {
	if err := validateNotes(notes); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice1 rhythm: %w", err)
	}
	total := totalBeats(notes)
	res := &StepResult{}
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p1_rhythm.total_beats_8",
		Pass: near(total, 8),
		Phrase: func() string {
			if near(total, 8) {
				return ""
			}
			return phraseTotalBeats(total, 8, "两小节")
		}(),
		Fact: fmt.Sprintf("total_beats=%.6g", total),
	})
	badIdx := firstOffGridIndex(notes, grid.subd())
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p1_rhythm.starts_on_" + grid.conditionSuffix(),
		Pass: badIdx < 0,
		Phrase: func() string {
			if badIdx < 0 {
				return ""
			}
			return phraseOffGrid(badIdx, notes[badIdx].Start, grid.gridName())
		}(),
		Fact: fmt.Sprintf("%s off_index=%d", grid.factLabel(), badIdx),
	})
	n := len(notes)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p1_rhythm.min_four_notes",
		Pass: n >= 4,
		Phrase: func() string {
			if n >= 4 {
				return ""
			}
			return phraseMinNotes(n, 4)
		}(),
		Fact: fmt.Sprintf("note_count=%d", n),
	})
	res.Pass = allPass(res.Conditions)
	return res, nil
}

// JudgePractice1Pitch 判定实践一音高步硬条件（定稿 §实践一 硬条件表，按形态）：
//   - 自由曲线：既有上行也有下行；
//   - 平直线：相邻两音里一半以上同高；
//   - 平缓进行：最高音与最低音不超过五度，且没有四度以上的跳进；
//   - 跌宕起伏：至少两处四度以上的大跳，且大跳之后至少有一次折回。
//
// 大跳口径（定稿 §板块一 知识点 3）：三度是小跳，四度及以上是大跳，
// 即相邻两音 |差| >= 5 个半音。未知形态返回错误（fail-closed）。
func JudgePractice1Pitch(form MelodyForm, notes []Note) (*StepResult, error) {
	if err := validateNotes(notes); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice1 pitch: %w", err)
	}
	switch form {
	case FormFreeCurve:
		return judgeFreeCurve(notes), nil
	case FormFlatLine:
		return judgeFlatLine(notes), nil
	case FormGentleMotion:
		return judgeGentleMotion(notes), nil
	case FormUndulating:
		return judgeUndulating(notes), nil
	default:
		return nil, fmt.Errorf("lessonjudge: unknown melody form %q (valid: free_curve, flat_line, gentle_motion, undulating)", string(form))
	}
}

// JudgePractice3Rhythm 判定实践三节奏步硬条件（定稿 §实践三；2/4 八小节）：
//   - p3_rhythm.total_beats_16：填满八小节（16 拍）；
//   - p3_rhythm.starts_on_<grid>_grid：起点落在步配置声明的网格上
//     （566：网格由调用方传入；本课未声明=缺省十六分，条件 ID 与改动前
//     逐字一致——参照节奏里有附点八分接十六分）。
func JudgePractice3Rhythm(notes []Note, grid Grid) (*StepResult, error) {
	if err := validateNotes(notes); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice3 rhythm: %w", err)
	}
	total := totalBeats(notes)
	res := &StepResult{}
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p3_rhythm.total_beats_16",
		Pass: near(total, 16),
		Phrase: func() string {
			if near(total, 16) {
				return ""
			}
			return phraseTotalBeats(total, 16, "八小节")
		}(),
		Fact: fmt.Sprintf("total_beats=%.6g", total),
	})
	badIdx := firstOffGridIndex(notes, grid.subd())
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p3_rhythm.starts_on_" + grid.conditionSuffix(),
		Pass: badIdx < 0,
		Phrase: func() string {
			if badIdx < 0 {
				return ""
			}
			return phraseOffGrid(badIdx, notes[badIdx].Start, grid.gridName())
		}(),
		Fact: fmt.Sprintf("%s off_index=%d", grid.factLabel(), badIdx),
	})
	res.Pass = allPass(res.Conditions)
	return res, nil
}

// JudgePractice3Pitch 判定实践三音高步。定稿 §实践三：「音高步没有硬条件。
// 『运用旋律线的知识』是判断题，交给软条件。」因此恒过、无条件条目，
// 结果里带一条 Pass=true 的说明性条目供记录面引用。
func JudgePractice3Pitch(notes []Note) (*StepResult, error) {
	if err := validateNotes(notes); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice3 pitch: %w", err)
	}
	return &StepResult{
		Pass: true,
		Conditions: []ConditionReport{{
			ID:   "p3_pitch.no_hard_conditions",
			Pass: true,
			Fact: fmt.Sprintf("note_count=%d", len(notes)),
		}},
	}, nil
}

// JudgePractice2Technique 判定实践二的一种发展手法（定稿 §实践二的必要
// 条件；程序对照原型判定）。beatsPerBar 是当前拍号的每小节拍数（4/4 填 4、
// 2/4 填 2），只用于共同前提「原型与发展后的版本都填满整数个小节」。
//
// 四种手法里三种实现了判定（加花、改变节奏、旋律移位并作节奏变化）；
// 节奏放大并改变节拍未启用，返回结构化的 gated 结果（见
// judgeAmplifyMeterChange）。原型为空返回错误（fail-closed）。
func JudgePractice2Technique(kind TechniqueKind, beatsPerBar float64, proto, dev []Note) (*StepResult, error) {
	if len(proto) == 0 {
		return nil, fmt.Errorf("lessonjudge: practice2 technique: prototype must have at least one note")
	}
	if err := validateNotes(proto); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice2 technique prototype: %w", err)
	}
	if err := validateNotes(dev); err != nil {
		return nil, fmt.Errorf("lessonjudge: practice2 technique development: %w", err)
	}
	if beatsPerBar <= 0 {
		return nil, fmt.Errorf("lessonjudge: practice2 technique: beats_per_bar must be > 0 (got %v)", beatsPerBar)
	}
	switch kind {
	case TechOrnament:
		return judgeOrnament(beatsPerBar, proto, dev), nil
	case TechRhythmChange:
		return judgeRhythmChange(beatsPerBar, proto, dev), nil
	case TechMelodyShift:
		return judgeMelodyShift(beatsPerBar, proto, dev), nil
	case TechAmplifyMeterChange:
		return judgeAmplifyMeterChange(beatsPerBar, proto, dev), nil
	default:
		return nil, fmt.Errorf("lessonjudge: unknown technique kind %q (valid: ornament, rhythm_change, amplify_meter_change, melody_shift)", string(kind))
	}
}

// ---- 共用小件 ----

// validateNotes 是 fail-closed 输入守门：起点不能为负、时值必须为正、
// 不接受 NaN/Inf。
func validateNotes(notes []Note) error {
	for i, n := range notes {
		if math.IsNaN(n.Start) || math.IsNaN(n.Duration) || math.IsInf(n.Start, 0) || math.IsInf(n.Duration, 0) {
			return fmt.Errorf("note %d has non-finite start/duration", i)
		}
		if n.Start < 0 {
			return fmt.Errorf("note %d has negative start %v", i, n.Start)
		}
		if n.Duration <= 0 {
			return fmt.Errorf("note %d has non-positive duration %v", i, n.Duration)
		}
	}
	return nil
}

func totalBeats(notes []Note) float64 {
	sum := 0.0
	for _, n := range notes {
		sum += n.Duration
	}
	return sum
}

// near 是拍数相等判断（1e-6 容差）。
func near(a, b float64) bool {
	return math.Abs(a-b) <= BeatEpsilon
}

// onGrid 判断拍位置 x 是否落在 1/subd 网格上（subd=2 八分、4 十六分）。
func onGrid(x float64, subd int) bool {
	scaled := x * float64(subd)
	return math.Abs(scaled-math.Round(scaled)) <= BeatEpsilon
}

// firstOffGridIndex 返回第一个起点不在网格上的音的下标；都在网格上返回 -1。
func firstOffGridIndex(notes []Note, subd int) int {
	for i, n := range notes {
		if !onGrid(n.Start, subd) {
			return i
		}
	}
	return -1
}

func allPass(conds []ConditionReport) bool {
	for _, c := range conds {
		if !c.Pass {
			return false
		}
	}
	return true
}
