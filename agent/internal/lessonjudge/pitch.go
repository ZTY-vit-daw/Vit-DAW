// 实践一音高步的四种形态判定（语义锚点：定稿 §实践一 硬条件表）。
//
// 共用口径：
//   - 相邻关系 = 音高序列里下标相邻的两音（不看时值）；
//   - 大跳 = 四度及以上 = 相邻两音 |差| >= 5 个半音（定稿 §板块一：三度是
//     小跳，四度及以上是大跳）；
//   - 折回 = 大跳之后（跳的落点再往后）出现一次与跳方向相反的相邻移动
//     （宽松必要条件：只要求「至少一次」，艺术上的上下往复感归软条件）。
package lessonjudge

import "fmt"

// judgeFreeCurve：自由曲线——既有上行也有下行。
func judgeFreeCurve(notes []Note) *StepResult {
	hasUp, hasDown := false, false
	for i := 1; i < len(notes); i++ {
		d := notes[i].Pitch - notes[i-1].Pitch
		if d > 0 {
			hasUp = true
		}
		if d < 0 {
			hasDown = true
		}
	}
	pass := hasUp && hasDown
	return &StepResult{
		Pass: pass,
		Conditions: []ConditionReport{{
			ID:   "p1_pitch.freecurve.both_directions",
			Pass: pass,
			Phrase: func() string {
				if pass {
					return ""
				}
				return phraseFreeCurveDirections(hasUp, hasDown)
			}(),
			Fact: fmt.Sprintf("has_up=%v has_down=%v", hasUp, hasDown),
		}},
	}
}

// judgeFlatLine：平直线——相邻两音里一半以上同高。
// 「一半以上」按严格过半实现（同高对数 ×2 > 相邻对数），对齐 S9 主用题
// 「同音反复占多数」的口径。
func judgeFlatLine(notes []Note) *StepResult {
	pairs := len(notes) - 1
	same := 0
	for i := 1; i < len(notes); i++ {
		if notes[i].Pitch == notes[i-1].Pitch {
			same++
		}
	}
	// 音少于两个时没有「相邻两音」可数，直接不过（节奏步的最少音数条件
	// 会另行指认）。
	tooFew := len(notes) < 2
	pass := !tooFew && same*2 > pairs
	return &StepResult{
		Pass: pass,
		Conditions: []ConditionReport{{
			ID:   "p1_pitch.flatline.same_majority",
			Pass: pass,
			Phrase: func() string {
				if pass {
					return ""
				}
				if tooFew {
					return phraseNeedTwoNotes("平直线")
				}
				return phraseFlatLineMajority(same, pairs)
			}(),
			Fact: fmt.Sprintf("same_pairs=%d total_pairs=%d note_count=%d", same, pairs, len(notes)),
		}},
	}
}

// judgeGentleMotion：平缓进行——最高音与最低音不超过五度，且没有四度以上
// 的跳进（|差| <= 7 个半音为五度内；|差| >= 5 为大跳）。
func judgeGentleMotion(notes []Note) *StepResult {
	if len(notes) == 0 {
		return &StepResult{Pass: false, Conditions: []ConditionReport{{
			ID:     "p1_pitch.gentle.range_within_fifth",
			Pass:   false,
			Phrase: phraseNoNotes("平缓进行"),
			Fact:   "note_count=0",
		}}}
	}
	lo, hi := notes[0].Pitch, notes[0].Pitch
	for _, n := range notes[1:] {
		if n.Pitch < lo {
			lo = n.Pitch
		}
		if n.Pitch > hi {
			hi = n.Pitch
		}
	}
	span := hi - lo
	rangeOK := span <= 7

	leapIdx := -1
	leapSemis := 0
	for i := 1; i < len(notes); i++ {
		d := notes[i].Pitch - notes[i-1].Pitch
		if d >= 5 || d <= -5 {
			leapIdx, leapSemis = i-1, d
			break
		}
	}
	leapOK := leapIdx < 0

	return &StepResult{
		Pass: rangeOK && leapOK,
		Conditions: []ConditionReport{
			{
				ID:   "p1_pitch.gentle.range_within_fifth",
				Pass: rangeOK,
				Phrase: func() string {
					if rangeOK {
						return ""
					}
					return phraseGentleRange(span, intervalName(span))
				}(),
				Fact: fmt.Sprintf("range_semitones=%d", span),
			},
			{
				ID:   "p1_pitch.gentle.no_leap_fourth_or_wider",
				Pass: leapOK,
				Phrase: func() string {
					if leapOK {
						return ""
					}
					return phraseGentleNoLeap(leapIdx, leapSemis, intervalName(leapSemis))
				}(),
				Fact: fmt.Sprintf("first_wide_leap_index=%d semitones=%d", leapIdx, leapSemis),
			},
		},
	}
}

// judgeUndulating：跌宕起伏——至少两处四度以上的大跳，且大跳之后至少有一
// 次折回（折回口径见文件头注释）。
func judgeUndulating(notes []Note) *StepResult {
	leaps := bigLeapIndices(notes)
	leapsOK := len(leaps) >= 2

	foldback := false
	for _, i := range leaps {
		dir := notes[i+1].Pitch - notes[i].Pitch
		if hasOppositeMoveAfter(notes, i+1, dir) {
			foldback = true
		}
	}
	foldOK := foldback

	// 文案方向词：无折回时说明大跳之后朝哪边走；0 = 大跳之后只有同高或
	// 方向混杂（没有成段的单一方向），用中性文案。
	dir := 0 // 0=中性, 1=朝上, -1=朝下
	if !foldOK {
		dir = directionAfterLeaps(notes, leaps)
	}

	return &StepResult{
		Pass: leapsOK && foldOK,
		Conditions: []ConditionReport{
			{
				ID:   "p1_pitch.undulating.at_least_two_big_leaps",
				Pass: leapsOK,
				Phrase: func() string {
					if leapsOK {
						return ""
					}
					return phraseUndulatingMinLeaps(len(leaps), 2)
				}(),
				Fact: fmt.Sprintf("big_leap_count=%d", len(leaps)),
			},
			{
				ID:   "p1_pitch.undulating.foldback_after_leap",
				Pass: foldOK,
				Phrase: func() string {
					if foldOK {
						return ""
					}
					return phraseUndulatingFoldback(dir)
				}(),
				Fact: fmt.Sprintf("foldback=%v", foldback),
			},
		},
	}
}

// bigLeapIndices 返回所有大跳（|差| >= 5 个半音）的前音下标。
func bigLeapIndices(notes []Note) []int {
	var out []int
	for i := 1; i < len(notes); i++ {
		d := notes[i].Pitch - notes[i-1].Pitch
		if d >= 5 || d <= -5 {
			out = append(out, i-1)
		}
	}
	return out
}

// hasOppositeMoveAfter 判断从下标 from 起（含）是否还有一次与 dir 反向的
// 相邻移动（同高不算方向）。
func hasOppositeMoveAfter(notes []Note, from, dir int) bool {
	if dir == 0 {
		return false
	}
	for j := from; j+1 < len(notes); j++ {
		d := notes[j+1].Pitch - notes[j].Pitch
		if dir > 0 && d < 0 {
			return true
		}
		if dir < 0 && d > 0 {
			return true
		}
	}
	return false
}

// overallDirection 返回整段的主方向（供文案）：有升有降/不动返回 0。
func overallDirection(notes []Note) int {
	up, down := false, false
	for i := 1; i < len(notes); i++ {
		d := notes[i].Pitch - notes[i-1].Pitch
		if d > 0 {
			up = true
		}
		if d < 0 {
			down = true
		}
	}
	switch {
	case up && !down:
		return 1
	case down && !up:
		return -1
	}
	return 0
}

// directionAfterLeaps 返回大跳落点之后的主方向（供无折回时的文案）：
// 只有上行返回 1、只有下行返回 -1，其余（无移动或方向混杂）返回 0。
func directionAfterLeaps(notes []Note, leaps []int) int {
	if len(leaps) == 0 {
		return 0
	}
	start := leaps[0] + 1
	if start >= len(notes) {
		return 0
	}
	return overallDirection(notes[start:])
}
