// 实践二手法判定器的单测。正例 = 教材第 29 页的发展示例（转引自定稿
// §实践二；简谱按 1=C 换算，deg 帮手见 pitch_test.go）。定稿只给了示例的
// 音高序列与记号（附点、延音线），未给逐音时值，测试按「填满小节」自设
// 演示时值并在用例处注明——判定对时值只要求「与原型序列不同」，不依赖
// 具体分拍。负例：清单 §3 末「不保留原型音高顺序的不算」+ 定稿必要条件
// 的隔离负例。
package lessonjudge

import (
	"strings"
	"testing"
)

// textbookPrototype 是教材原型两小节 4/4：`1 3 2 5｜3 6 5 -`
// （定稿 §实践二；4/4 每音一拍，末音延音线占 2 拍，合计 8 拍）。
func textbookPrototype() []Note {
	return melody(
		[]float64{0, 1, 2, 3, 4, 5, 6},
		[]float64{1, 1, 1, 1, 1, 1, 2},
		[]int{deg(4, 1), deg(4, 3), deg(4, 2), deg(4, 5), deg(4, 3), deg(4, 6), deg(4, 5)},
	)
}

func TestOrnamentPositiveTextbookExample(t *testing.T) {
	// 教材加花示例：`1 3 2 5｜3 6 5 -` → `1 2 3 1 2 5｜3 2 3 6 5`
	// （定稿 §实践二）。11 个音；时值为演示值（每小节合计 4 拍），
	// 判定只依赖「原型音高按顺序是子序列 + 添了音」。
	dev := melody(
		[]float64{0, 0.5, 1, 2, 2.5, 3, 4, 5, 6, 6.5, 7},
		[]float64{0.5, 0.5, 1, 0.5, 0.5, 1, 1, 1, 0.5, 0.5, 1},
		[]int{deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 1), deg(4, 2), deg(4, 5), deg(4, 3), deg(4, 2), deg(4, 3), deg(4, 6), deg(4, 5)},
	)
	res, err := JudgePractice2Technique(TechOrnament, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "ornament textbook example")
}

func TestRhythmChangePositiveTextbookExample(t *testing.T) {
	// 教材改变节奏示例：`1 3 2 5｜3 6 5 -` → `1 3 1 2 5.｜3 6 3 5`
	// （定稿 §实践二；5. 为附点四分=1.5 拍，第一小节 [1,0.5,0.5,0.5,1.5]
	// 合计 4 拍，演示分拍）。既改时值也添音——定稿明说两手必要条件重叠，
	// 本例按「改变节奏」判。
	dev := melody(
		[]float64{0, 1, 1.5, 2, 2.5, 4, 5, 6, 7},
		[]float64{1, 0.5, 0.5, 0.5, 1.5, 1, 1, 1, 1},
		[]int{deg(4, 1), deg(4, 3), deg(4, 1), deg(4, 2), deg(4, 5), deg(4, 3), deg(4, 6), deg(4, 3), deg(4, 5)},
	)
	res, err := JudgePractice2Technique(TechRhythmChange, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "rhythm change textbook example")
}

func TestMelodyShiftPositiveTextbookExample(t *testing.T) {
	// 教材旋律移位并作节奏变化示例：
	// `1 3 2 5｜3 6 5 -` → `1 3 2 5｜3 6 5 -｜4 6 4 5 1̇｜6 2̇. 1̇`（定稿 §实践二）。
	// 开头 7 音保留原型；余部 `4 6 4 5 1̇ 6 2̇ 1̇` 里，原型 7 音 +5 半音
	// （= 4 6 5 1̇ 6 2̇ 1̇）按序出现——教材示例的「4 5」对应原型「2」处
	// 的节奏变化插音，故「整体移位」按子序列口径实现（见 technique.go）。
	// 时值为演示值：第 3 小节 [1,1,1,0.5,0.5]、第 4 小节 [1,1.5,1.5]（2̇.
	// 为附点）。
	dev := melody(
		[]float64{0, 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 11.5, 12, 13, 14.5},
		[]float64{1, 1, 1, 1, 1, 1, 2, 1, 1, 1, 0.5, 0.5, 1, 1.5, 1.5},
		[]int{
			deg(4, 1), deg(4, 3), deg(4, 2), deg(4, 5), deg(4, 3), deg(4, 6), deg(4, 5),
			deg(4, 4), deg(4, 6), deg(4, 4), deg(4, 5), deg(5, 1),
			deg(4, 6), deg(5, 2), deg(5, 1),
		},
	)
	res, err := JudgePractice2Technique(TechMelodyShift, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "melody shift textbook example")
}

func TestOrnamentNegativeOrderNotPreserved(t *testing.T) {
	// 负例（清单 §3 末）：不保留原型音高顺序的不算——发展后把原型的音
	// 打乱重排（2 1 5 3 2 6 3 5 1），音更多、合计仍是 8 拍（前提满足），
	// 加花仍不过，只让「音高按顺序都还在」这一条不过。
	dev := melody(
		[]float64{0, 0.5, 1.5, 2.5, 3.5, 4.5, 5.5, 6.5, 7.5},
		[]float64{0.5, 1, 1, 1, 1, 1, 1, 1, 0.5},
		[]int{deg(4, 2), deg(4, 1), deg(4, 5), deg(4, 3), deg(4, 2), deg(4, 6), deg(4, 3), deg(4, 5), deg(4, 1)},
	)
	res, err := JudgePractice2Technique(TechOrnament, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "ornament order negative", "p2.ornament.order_preserved")
	c := expectCondition(t, res, "ornament order negative", "p2.ornament.order_preserved")
	if !strings.Contains(c.Phrase, "顺序") {
		t.Fatalf("phrase should mention order preservation, got %q", c.Phrase)
	}
}

func TestRhythmChangeNegativeOrderNotPreserved(t *testing.T) {
	// 负例（清单 §3 末）对改变节奏：同一乱序发展（改为 8 拍合法时值），
	// 改变节奏也不过。
	dev := melody(
		[]float64{0, 1, 2, 3, 4, 5, 6, 7},
		[]float64{1, 1, 1, 1, 1, 1, 1, 1},
		[]int{deg(4, 2), deg(4, 1), deg(4, 5), deg(4, 3), deg(4, 2), deg(4, 6), deg(4, 3), deg(4, 5)},
	)
	res, err := JudgePractice2Technique(TechRhythmChange, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "rhythm change order negative", "p2.rhythm_change.order_preserved")
}

func TestMelodyShiftNegativeOrderNotPreserved(t *testing.T) {
	// 负例（清单 §3 末）对旋律移位：开头就不保留原型，且余部也找不到原型
	// 的整体移位（合计 16 拍，前提满足）。
	dev := melody(
		[]float64{0, 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15},
		[]float64{1, 1, 1, 1, 1, 1, 2, 1, 1, 1, 1, 1, 1, 1, 1},
		[]int{
			deg(4, 2), deg(4, 1), deg(4, 5), deg(4, 3), deg(4, 2), deg(4, 6), deg(4, 5),
			deg(4, 5), deg(4, 4), deg(4, 6), deg(4, 4), deg(5, 1), deg(5, 2), deg(5, 1), deg(4, 6),
		},
	)
	res, err := JudgePractice2Technique(TechMelodyShift, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "melody shift order negative",
		"p2.shift.prefix_retained", "p2.shift.transposed_present")
}

func TestOrnamentNegativeNoNotesAdded(t *testing.T) {
	// 隔离负例：音高顺序保留但没添音（音数与原型相同）——加花的「添了音」
	// 不过；同一输入对改变节奏是过的（时值变了），验证两手的必要条件界线
	// （定稿：界线交给软条件，硬条件只查各自必要条件）。
	dev := melody(
		[]float64{0, 1, 1.5, 2, 3, 4, 5},
		[]float64{1, 0.5, 0.5, 1, 1, 1, 3},
		[]int{deg(4, 1), deg(4, 3), deg(4, 2), deg(4, 5), deg(4, 3), deg(4, 6), deg(4, 5)},
	)
	res, err := JudgePractice2Technique(TechOrnament, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "ornament no notes added", "p2.ornament.notes_added")

	resRC, err := JudgePractice2Technique(TechRhythmChange, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, resRC, "same input passes rhythm change")
}

func TestMelodyShiftNegativeZeroShiftRepetition(t *testing.T) {
	// 隔离负例：开头保留原型、后面原样重复一遍——平移为零不算「整体移位」。
	proto := textbookPrototype()
	dev := append(append([]Note{}, proto...), shiftedClone(proto, 8)...)
	res, err := JudgePractice2Technique(TechMelodyShift, 4, proto, dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "melody shift zero shift", "p2.shift.transposed_present")
}

func TestTechniqueNegativePremiseWholeBars(t *testing.T) {
	// 隔离负例（定稿共同前提）：发展后的版本没填满整数个小节（3.5 拍）。
	dev := melody(
		[]float64{0, 1, 2, 3},
		[]float64{1, 1, 1, 0.5},
		[]int{deg(4, 1), deg(4, 3), deg(4, 2), deg(4, 5)},
	)
	res, err := JudgePractice2Technique(TechOrnament, 4, textbookPrototype(), dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectFail(t, res, "premise dev not whole bars")
	c := expectCondition(t, res, "premise dev not whole bars", "p2.premise.whole_bars")
	if !strings.Contains(c.Phrase, "3.5") {
		t.Fatalf("phrase should name 3.5 beats, got %q", c.Phrase)
	}

	// 原型不填满整数个小节同样拦下。
	badProto := textbookPrototype()
	badProto[6].Duration = 1.5 // 合计 7.5 拍
	res, err = JudgePractice2Technique(TechRhythmChange, 4, badProto, textbookPrototype())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectFail(t, res, "premise proto not whole bars")
}

func TestAmplifyMeterChangeGated(t *testing.T) {
	// 节奏放大并改变节拍：不实现判定（清单 §5 第 4 点：第 4 手法判定器
	// 未实现，展前不启用）。接口在，返回结构化 gated 结果。
	res, err := JudgePractice2Technique(TechAmplifyMeterChange, 4, textbookPrototype(), textbookPrototype())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Pass {
		t.Fatal("gated technique must not pass")
	}
	if len(res.Conditions) != 1 || res.Conditions[0].ID != "p2.amplify_meter.gated" {
		t.Fatalf("expected the gated marker condition, got %+v", res.Conditions)
	}
	if !strings.Contains(res.Conditions[0].Phrase, "暂未启用") {
		t.Fatalf("gated phrase should say not enabled, got %q", res.Conditions[0].Phrase)
	}
}

func TestTechniqueFailClosed(t *testing.T) {
	proto := textbookPrototype()
	if _, err := JudgePractice2Technique(TechOrnament, 4, nil, proto); err == nil {
		t.Fatal("empty prototype should be rejected")
	}
	if _, err := JudgePractice2Technique(TechOrnament, 0, proto, proto); err == nil {
		t.Fatal("beats_per_bar=0 should be rejected")
	}
	badDev := append([]Note{}, proto...)
	badDev[0].Start = -2
	if _, err := JudgePractice2Technique(TechOrnament, 4, proto, badDev); err == nil {
		t.Fatal("negative start in development should be rejected")
	}
	if _, err := JudgePractice2Technique("no_such_technique", 4, proto, proto); err == nil {
		t.Fatal("unknown technique kind should be rejected")
	}
}

// shiftedClone 把一段音符整体平移 beatShift 拍（拷贝，不改原表）。
func shiftedClone(notes []Note, beatShift float64) []Note {
	out := make([]Note, len(notes))
	for i, n := range notes {
		out[i] = Note{Start: n.Start + beatShift, Duration: n.Duration, Pitch: n.Pitch}
	}
	return out
}
