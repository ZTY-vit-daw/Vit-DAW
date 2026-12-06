// 实践二的四种发展手法判定（语义锚点：定稿 §实践二「硬条件（程序对照
// 原型判定；483 读数已核实教材示例，下列是各手法的必要条件）」）。
//
// 共同前提：原型与发展后的版本都填满整数个小节。
//
//   - 加花：原型的音高按顺序都还在（是发展后音高序列的子序列），并且添了音。
//     教材示例：`1 3 2 5｜3 6 5 -` → `1 2 3 1 2 5｜3 2 3 6 5`。
//   - 改变节奏：原型的音高按顺序都还在，并且时值序列与原型不同。
//     教材示例：`1 3 2 5｜3 6 5 -` → `1 3 1 2 5.｜3 6 3 5`。
//   - 旋律移位并作节奏变化：开头保留原型，后面出现整体移位（相邻两音的
//     音程序列相同、整体平移），时值有变化。
//     教材示例：`1 3 2 5｜3 6 5 -` → `1 3 2 5｜3 6 5 -｜4 6 4 5 1̇｜6 2̇. 1̇`。
//   - 节奏放大并改变节拍：**未实现判定**——定稿与清单 §5 第 4 点裁定：
//     第 4 手法判定器未实现，展前不启用（拍号表前提已由清单 P3/504 M-5
//     真栈验收达成，不再是本手法的阻塞项）。本包保留 Kind 与统一入口，判定
//     返回结构化 gated 结果；启用时在此实现
//     （必要条件：原型的音高按顺序都还在，拍号变成 3/4，总时值比原型长；
//     教材示例 → 3/4 的 7 小节 `1 - -｜3 - 1｜2 - -｜5 - -｜3 - -｜6 - 3｜5 - -`）。
//
// 定稿还注明：「教材自己的示例里，『加花』与『改变节奏』都会添音，界线
// 不在添不添音，而在节奏有没有被重新组织——这一点交给软条件，硬条件只查
// 必要条件。」因此两手的必要条件允许重叠，重叠部分不算误判。
package lessonjudge

import "fmt"

// judgeOrnament：加花——原型音高按顺序都是发展后音高序列的子序列，且添了音。
func judgeOrnament(perBar float64, proto, dev []Note) *StepResult {
	res := premiseConditions(perBar, proto, dev)

	protoP := pitches(proto)
	devP := pitches(dev)
	orderOK := isSubsequence(protoP, devP)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.ornament.order_preserved",
		Pass: orderOK,
		Phrase: func() string {
			if orderOK {
				return ""
			}
			return phraseOrderPreserved("加花")
		}(),
		Fact: fmt.Sprintf("proto_notes=%d dev_notes=%d order_preserved=%v", len(protoP), len(devP), orderOK),
	})
	addedOK := len(devP) > len(protoP)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.ornament.notes_added",
		Pass: addedOK,
		Phrase: func() string {
			if addedOK {
				return ""
			}
			return phraseNotesAdded(len(protoP), len(devP))
		}(),
		Fact: fmt.Sprintf("proto_notes=%d dev_notes=%d", len(protoP), len(devP)),
	})
	res.Pass = allPass(res.Conditions)
	return res
}

// judgeRhythmChange：改变节奏——原型音高按顺序都还在，且时值序列与原型不同。
func judgeRhythmChange(perBar float64, proto, dev []Note) *StepResult {
	res := premiseConditions(perBar, proto, dev)

	protoP := pitches(proto)
	devP := pitches(dev)
	orderOK := isSubsequence(protoP, devP)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.rhythm_change.order_preserved",
		Pass: orderOK,
		Phrase: func() string {
			if orderOK {
				return ""
			}
			return phraseOrderPreserved("改变节奏")
		}(),
		Fact: fmt.Sprintf("proto_notes=%d dev_notes=%d order_preserved=%v", len(protoP), len(devP), orderOK),
	})
	durOK := !sameDurations(proto, dev)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.rhythm_change.durations_differ",
		Pass: durOK,
		Phrase: func() string {
			if durOK {
				return ""
			}
			return phraseDurationsDiffer("改变节奏")
		}(),
		Fact: fmt.Sprintf("durations_differ=%v", durOK),
	})
	res.Pass = allPass(res.Conditions)
	return res
}

// judgeMelodyShift：旋律移位并作节奏变化——
//  1. 开头保留原型：发展后的前 len(原型) 个音与原型音高逐一相同；
//  2. 后面出现整体移位：开头之后的部分里，能按某个非零半音平移把原型的
//     音高序列作为子序列找出来（节奏变化允许中间插音，与教材示例一致：
//     原型 7 音 +5 半音 = `4 6 5 1̇ 6 2̇ 1̇`，在教材余部
//     `4 6 4 5 1̇ 6 2̇ 1̇` 中按序出现）；平移为零是原样重复，不算移位；
//  3. 时值有变化。
func judgeMelodyShift(perBar float64, proto, dev []Note) *StepResult {
	res := premiseConditions(perBar, proto, dev)

	protoP := pitches(proto)
	devP := pitches(dev)

	prefixOK := len(devP) > len(protoP) && hasPrefix(devP, protoP)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.shift.prefix_retained",
		Pass: prefixOK,
		Phrase: func() string {
			if prefixOK {
				return ""
			}
			return phraseShiftPrefixRetained(len(protoP))
		}(),
		Fact: fmt.Sprintf("proto_notes=%d dev_notes=%d prefix_retained=%v", len(protoP), len(devP), prefixOK),
	})

	shiftedOK := prefixOK && findTransposedSubsequence(devP[len(protoP):], protoP)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.shift.transposed_present",
		Pass: shiftedOK,
		Phrase: func() string {
			if shiftedOK {
				return ""
			}
			return phraseShiftTransposedPresent()
		}(),
		Fact: fmt.Sprintf("transposed_copy_present=%v", shiftedOK),
	})

	durOK := !sameDurations(proto, dev)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.shift.durations_differ",
		Pass: durOK,
		Phrase: func() string {
			if durOK {
				return ""
			}
			return phraseDurationsDiffer("旋律移位并作节奏变化")
		}(),
		Fact: fmt.Sprintf("durations_differ=%v", durOK),
	})
	res.Pass = allPass(res.Conditions)
	return res
}

// judgeAmplifyMeterChange：节奏放大并改变节拍——**判定未实现**。
//
// TODO(P3 门)：第 4 手法判定器未实现；展后再实现+启用。拍号表功能与 M-5
// 真栈验收（清单 P3）已由 504 达成（退出码 0），不再是本手法的启用前提；
// 本包按卡面不实现判定逻辑，只返回结构化的 gated 结果，让流程层（A-3）
// 能把「未启用」如实告诉学生。启用时在此补必要条件判定（见文件头注释的
// 定稿原文），并补教材示例 `1 - -｜3 - 1｜…` 的正例单测。
func judgeAmplifyMeterChange(perBar float64, proto, dev []Note) *StepResult {
	return &StepResult{
		Pass: false,
		Conditions: []ConditionReport{{
			ID:     "p2.amplify_meter.gated",
			Pass:   false,
			Phrase: phraseAmplifyMeterGated(),
			Fact:   fmt.Sprintf("enabled=false gate=P3(proto) per_bar=%.6g proto_notes=%d dev_notes=%d", perBar, len(proto), len(dev)),
		}},
	}
}

// premiseConditions 返回共同前提（原型与发展后的版本都填满整数个小节）
// 的条件条目。前提不过时后面还有其他条目吗？有——一次把所有条目都给出，
// 让学生与流程层能看到全部原因。
func premiseConditions(perBar float64, proto, dev []Note) *StepResult {
	res := &StepResult{}
	protoTotal := totalBeats(proto)
	devTotal := totalBeats(dev)
	protoOK := fillsWholeBars(protoTotal, perBar)
	devOK := fillsWholeBars(devTotal, perBar)
	res.Conditions = append(res.Conditions, ConditionReport{
		ID:   "p2.premise.whole_bars",
		Pass: protoOK && devOK,
		Phrase: func() string {
			switch {
			case protoOK && devOK:
				return ""
			case !protoOK && !devOK:
				return phrasePremiseWholeBars("原型与发展后的版本", devTotal, perBar) +
					phrasePremiseWholeBars("原型", protoTotal, perBar)
			case !protoOK:
				return phrasePremiseWholeBars("原型", protoTotal, perBar)
			default:
				return phrasePremiseWholeBars("发展后的版本", devTotal, perBar)
			}
		}(),
		Fact: fmt.Sprintf("proto_total_beats=%.6g dev_total_beats=%.6g beats_per_bar=%.6g", protoTotal, devTotal, perBar),
	})
	return res
}

// fillsWholeBars 判断总拍数是否是正的每小节拍数整数倍。
func fillsWholeBars(total, perBar float64) bool {
	if total <= 0 || perBar <= 0 {
		return false
	}
	bars := total / perBar
	return near(bars, float64(int(bars))) && int(bars) >= 1
}

func pitches(notes []Note) []int {
	out := make([]int, len(notes))
	for i, n := range notes {
		out[i] = n.Pitch
	}
	return out
}

// isSubsequence 判断 sub 是否是 super 的（可为不连续的）子序列——贪心逐个
// 消耗，与「原型的音高按顺序都还在」语义一致。
func isSubsequence(sub, super []int) bool {
	i := 0
	for j := 0; j < len(super) && i < len(sub); j++ {
		if super[j] == sub[i] {
			i++
		}
	}
	return i == len(sub)
}

// hasPrefix 判断 super 是否以 prefix 开头。
func hasPrefix(super, prefix []int) bool {
	if len(prefix) > len(super) {
		return false
	}
	for i := range prefix {
		if super[i] != prefix[i] {
			return false
		}
	}
	return true
}

// findTransposedSubsequence 判断 rest 里能否按某个非零半音平移把 proto 的
// 音高序列作为子序列找出来（整体平移 + 节奏变化允许插音的口径）。平移
// 范围 ±24 个半音（两个八度），对创作题足够。
func findTransposedSubsequence(rest, proto []int) bool {
	for shift := -24; shift <= 24; shift++ {
		if shift == 0 {
			continue // 平移为零是原样重复，不算移位
		}
		target := make([]int, len(proto))
		for i, p := range proto {
			target[i] = p + shift
		}
		if isSubsequence(target, rest) {
			return true
		}
	}
	return false
}

// sameDurations 判断两串时值是否逐音相同（1e-6 容差）。
func sameDurations(a, b []Note) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !near(a[i].Duration, b[i].Duration) {
			return false
		}
	}
	return true
}
