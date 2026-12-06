// 白话文案表：每条硬条件一条人话文案（任务卡要求「不过时用白话指出是
// 哪一条」）。文案只在不过时填进 ConditionReport.Phrase；写法对齐定稿
// §实践一 自己给的示例口吻（「最高和最低隔了八度，平缓进行要在五度以内」）。
package lessonjudge

import "fmt"

// phraseTotalBeats：节奏步「合计拍数」不过。
// 例：「这两小节的时值合计是 7.5 拍，要正好填满 8 拍。」
func phraseTotalBeats(total, want float64, scope string) string {
	return fmt.Sprintf("这%s的时值合计是 %.6g 拍，要正好填满 %.6g 拍。", scope, total, want)
}

// phraseOffGrid：节奏步「起点网格」不过。gridName 是「八分」或「十六分」。
// 例：「第 2 个音从 1.333 拍处开始，不在八分音符的格子上。」
func phraseOffGrid(index0 int, start float64, gridName string) string {
	return fmt.Sprintf("第 %d 个音从 %.6g 拍处开始，不在%s音符的格子上。", index0+1, start, gridName)
}

// phraseMinNotes：节奏步「最少音数」不过。
// 例：「只有 3 个音，至少要写 4 个音。」
func phraseMinNotes(got, want int) string {
	return fmt.Sprintf("只有 %d 个音，至少要写 %d 个音。", got, want)
}

// phraseFreeCurveDirections：自由曲线「既有上行也有下行」不过。
// 例：「这段旋律只有往上走，没有往下走，自由曲线要求既有上行也有下行。」
func phraseFreeCurveDirections(hasUp, hasDown bool) string {
	if !hasUp && !hasDown {
		return "这段旋律没有可比较的相邻两音（至少要两个音），自由曲线要求既有上行也有下行。"
	}
	if hasUp {
		return "这段旋律只有往上走，没有往下走，自由曲线要求既有上行也有下行。"
	}
	return "这段旋律只有往下走，没有往上走，自由曲线要求既有上行也有下行。"
}

// phraseFlatLineMajority：平直线「相邻两音里一半以上同高」不过。
// 例：「相邻两音里同高的只有 1 处（共 7 对），平直线要求一半以上停在同一高度。」
func phraseFlatLineMajority(same, pairs int) string {
	return fmt.Sprintf("相邻两音里同高的只有 %d 处（共 %d 对），平直线要求一半以上停在同一高度。", same, pairs)
}

// phraseGentleRange：平缓进行「最高与最低不超过五度」不过。
// 例：「最高音和最低音隔了大六度（9 个半音），平缓进行要在五度以内。」
func phraseGentleRange(span int, name string) string {
	return fmt.Sprintf("最高音和最低音隔了%s（%d 个半音），平缓进行要在五度以内。", name, span)
}

// phraseGentleNoLeap：平缓进行「没有四度以上的跳进」不过。
// 例：「第 4 个音到第 5 个音之间是纯五度跳进（7 个半音），平缓进行不能有四度以上的跳进。」
func phraseGentleNoLeap(index0 int, interval int, name string) string {
	return fmt.Sprintf("第 %d 个音到第 %d 个音之间是%s跳进（%d 个半音），平缓进行不能有四度以上的跳进。", index0+1, index0+2, name, interval)
}

// phraseUndulatingMinLeaps：跌宕起伏「至少两处大跳」不过。
// 例：「四度以上的大跳只有 1 处，跌宕起伏至少要有两处。」
func phraseUndulatingMinLeaps(got, want int) string {
	return fmt.Sprintf("四度以上的大跳只有 %d 处，跌宕起伏至少要有 %d 处。", got, want)
}

// phraseUndulatingFoldback：跌宕起伏「大跳之后至少有一次折回」不过。
// dir：1=大跳之后一直朝上，-1=一直朝下，0=其余（无移动/方向混杂）。
// 例：「大跳之后一直朝上走，没有折回，跌宕起伏要求跳上去之后至少折回一次。」
func phraseUndulatingFoldback(dir int) string {
	switch dir {
	case 1:
		return "大跳之后一直朝上走，没有折回，跌宕起伏要求跳上去之后至少折回一次。"
	case -1:
		return "大跳之后一直朝下走，没有折回，跌宕起伏要求跳下去之后至少折回一次。"
	}
	return "大跳之后没有出现反方向的移动，跌宕起伏要求跳上去之后至少折回一次。"
}

// phrasePremiseWholeBars：实践二共同前提「都填满整数个小节」不过。
// 例：「发展后的版本时值合计是 3.5 拍，不是每小节 4 拍的整数倍，要先填满整数个小节。」
func phrasePremiseWholeBars(which string, total, perBar float64) string {
	return fmt.Sprintf("%s的时值合计是 %.6g 拍，不是每小节 %.6g 拍的整数倍，要先填满整数个小节。", which, total, perBar)
}

// phraseNoNotes：音高步收到空输入时的话（判定需要至少一个音）。
func phraseNoNotes(formName string) string {
	return fmt.Sprintf("这段没有音，%s的判定至少要有一个音。", formName)
}

// phraseNeedTwoNotes：判定需要相邻两音而音不够时的话。
func phraseNeedTwoNotes(formName string) string {
	return fmt.Sprintf("至少要两个音才谈得上相邻两音，%s要求一半以上停在同一高度。", formName)
}

// phraseOrderPreserved：「原型的音高按顺序都还在」不过（加花/改变节奏共用）。
// 例：「原型里的音没有按原来的顺序都保留下来，加花要求原型的音按顺序都还在。」
func phraseOrderPreserved(kindName string) string {
	return fmt.Sprintf("原型里的音没有按原来的顺序都保留下来，%s要求原型的音按顺序都还在。", kindName)
}

// phraseNotesAdded：加花「添了音」不过。
// 例：「发展后没有比原型添音，加花要求在原型的基础上添音。」
func phraseNotesAdded(protoN, devN int) string {
	return fmt.Sprintf("发展后只有 %d 个音，和原型一样多（原型 %d 个），加花要求在原型的基础上添音。", devN, protoN)
}

// phraseDurationsDiffer：「时值序列与原型不同」不过（改变节奏）/
// 「时值有变化」不过（旋律移位并作节奏变化）。
func phraseDurationsDiffer(kindName string) string {
	return fmt.Sprintf("发展后的时值安排和原型一模一样，%s要求时值有变化。", kindName)
}

// phraseShiftPrefixRetained：旋律移位「开头保留原型」不过。
// 例：「发展后的开头没有保留原型（前 7 个音要和原型的音高顺序一样）。」
func phraseShiftPrefixRetained(protoN int) string {
	return fmt.Sprintf("发展后的开头没有保留原型（前 %d 个音要和原型的音高顺序一样）。", protoN)
}

// phraseShiftTransposedPresent：旋律移位「后面出现整体移位」不过。
// 例：「开头之后的部分里找不到原型的整体移位（相邻两音的音程序列相同、整体平移）。」
func phraseShiftTransposedPresent() string {
	return "开头之后的部分里找不到原型的整体移位（相邻两音的音程序列相同、整体平移）。"
}

// phraseAmplifyMeterGated：「节奏放大并改变节拍」未启用的说明文案。
// 依据：验收清单 §5 第 4 点——拍号表在真栈验收（P3）通过后才启用。
func phraseAmplifyMeterGated() string {
	return "「节奏放大并改变节拍」暂未启用：要等拍号表功能在真栈验收通过后才开放，请先选其他三种手法。"
}

// intervalName 把半音距离翻成中文音程名（白话文案用）。三度以内/四度以上
// 的口径与教材一致：三度是小跳，四度及以上是大跳（定稿 §板块一 知识点 3）。
// 超过两个八度不再细分，按「超过两个八度」如实说。
func intervalName(semitones int) string {
	d := semitones
	if d < 0 {
		d = -d
	}
	switch d {
	case 0:
		return "同度"
	case 1:
		return "小二度"
	case 2:
		return "大二度"
	case 3:
		return "小三度"
	case 4:
		return "大三度"
	case 5:
		return "纯四度"
	case 6:
		return "三全音"
	case 7:
		return "纯五度"
	case 8:
		return "小六度"
	case 9:
		return "大六度"
	case 10:
		return "小七度"
	case 11:
		return "大七度"
	case 12:
		return "八度"
	case 13:
		return "小九度"
	case 14:
		return "大九度"
	case 15:
		return "小十度"
	case 16:
		return "大十度"
	case 17:
		return "纯十一度"
	case 18:
		return "增十一度"
	case 19:
		return "纯十二度"
	case 20:
		return "小十三度"
	case 21:
		return "大十三度"
	case 22:
		return "小十四度"
	case 23:
		return "大十四度"
	case 24:
		return "两个八度"
	}
	return fmt.Sprintf("超过两个八度（%d 个半音）", d)
}
