// 实践一音高步四形态的正例与负例单测。硬条件语义锚点：定稿 §实践一
// 硬条件表；负例全组来自验收清单 §3 末。音高用 MIDI（C4=60），测试里的
// 简谱读法按 1=C 换算（deg 帮手），来源注释写明清单/定稿条目。
package lessonjudge

import (
	"strings"
	"testing"
)

// deg 把简谱度数换算成 MIDI（1=C；oct 4 = 中音区，C4=60；oct 5 = 高音点，
// 如 1̇ = 72）。音程/方向判定只用半音差，与调无关。
func deg(oct, d int) int {
	semis := map[int]int{1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11}[d]
	return 12*(oct+1) + semis
}

func samePitch(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = 60
	}
	return out
}

func runPitch(t *testing.T, form MelodyForm, pitchesIn []int) *StepResult {
	t.Helper()
	notes := melody(pitchStarts(len(pitchesIn)), pitchDurs(len(pitchesIn)), pitchesIn)
	res, err := JudgePractice1Pitch(form, notes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return res
}

// pitchStarts/pitchDurs 给音高步测试一个固定的合法节奏骨架（四分连续），
// 音高判定不看时值。
func pitchStarts(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = float64(i)
	}
	return out
}

func pitchDurs(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = 1
	}
	return out
}

// ---- 自由曲线（S13；清单 §3 末负例：只上行）----

func TestFreeCurvePositive(t *testing.T) {
	// 正例：有上有下（60→62→64 上，64→62→60 下）。
	res := runPitch(t, FormFreeCurve, []int{deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 2), deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 2)})
	expectPass(t, res, "free curve positive")
}

func TestFreeCurveNegativeOnlyAscending(t *testing.T) {
	// 负例（清单 §3 末）：自由曲线只上行——从头到尾一级级往上。
	res := runPitch(t, FormFreeCurve, []int{deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 5), deg(4, 6), deg(4, 7), deg(5, 1)})
	wantFailedOnly(t, res, "free curve only up", "p1_pitch.freecurve.both_directions")
	c := expectCondition(t, res, "free curve only up", "p1_pitch.freecurve.both_directions")
	if !strings.Contains(c.Phrase, "没有往下走") {
		t.Fatalf("phrase should say no descent, got %q", c.Phrase)
	}
}

func TestFreeCurveNegativeOnlyDescending(t *testing.T) {
	// 对偶负例：只下行（同一条硬条件的另一面）。
	res := runPitch(t, FormFreeCurve, []int{deg(5, 1), deg(4, 7), deg(4, 6), deg(4, 5), deg(4, 3), deg(4, 2), deg(4, 1)})
	wantFailedOnly(t, res, "free curve only down", "p1_pitch.freecurve.both_directions")
}

// ---- 平直线（S14；清单 §3 末负例：同音不过半）----

func TestFlatLinePositive(t *testing.T) {
	// 正例：7 对相邻音里 6 对同高，严格过半。
	p := samePitch(8)
	p[3] = deg(4, 2)
	res := runPitch(t, FormFlatLine, p)
	expectPass(t, res, "flat line positive")
}

func TestFlatLineNegativeNotMajority(t *testing.T) {
	// 负例（清单 §3 末）：平直线同音不过半——8 个音几乎都不一样高。
	res := runPitch(t, FormFlatLine, []int{deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 4), deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 1)})
	wantFailedOnly(t, res, "flat line not majority", "p1_pitch.flatline.same_majority")
	c := expectCondition(t, res, "flat line not majority", "p1_pitch.flatline.same_majority")
	if !strings.Contains(c.Phrase, "一半以上") || !strings.Contains(c.Phrase, "共 7 对") {
		t.Fatalf("phrase should state the majority requirement and pair counts, got %q", c.Phrase)
	}
}

// ---- 平缓进行（S15；清单 §3 末负例：音域六度 / 一处五度跳进）----

func TestGentleMotionPositive(t *testing.T) {
	// 正例：音域 5 个半音（纯四度）以内，相邻最大大二度。
	res := runPitch(t, FormGentleMotion, []int{deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 2), deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 4)})
	expectPass(t, res, "gentle motion positive")
}

func TestGentleMotionNegativeRangeSixth(t *testing.T) {
	// 负例（清单 §3 末）：平缓进行音域六度——最低 1 到最高 6 隔大六度
	// （9 个半音），相邻进行全是大二度以内，只让「五度以内」不过。
	res := runPitch(t, FormGentleMotion, []int{deg(4, 3), deg(4, 2), deg(4, 1), deg(4, 2), deg(4, 3), deg(4, 4), deg(4, 5), deg(4, 6)})
	wantFailedOnly(t, res, "gentle range sixth", "p1_pitch.gentle.range_within_fifth")
	c := expectCondition(t, res, "gentle range sixth", "p1_pitch.gentle.range_within_fifth")
	if !strings.Contains(c.Phrase, "大六度") || !strings.Contains(c.Phrase, "五度以内") {
		t.Fatalf("phrase should name the sixth and the fifth limit, got %q", c.Phrase)
	}
}

func TestGentleMotionNegativeFifthLeap(t *testing.T) {
	// 负例（清单 §3 末）：一处五度跳进——1→5 纯五度（7 个半音，四度以上）；
	// 音域只有 5 个半音，只让「没有四度以上的跳进」不过。
	res := runPitch(t, FormGentleMotion, []int{deg(4, 1), deg(4, 2), deg(4, 1), deg(4, 5), deg(4, 4), deg(4, 2), deg(4, 3), deg(4, 2)})
	wantFailedOnly(t, res, "gentle fifth leap", "p1_pitch.gentle.no_leap_fourth_or_wider")
	c := expectCondition(t, res, "gentle fifth leap", "p1_pitch.gentle.no_leap_fourth_or_wider")
	if !strings.Contains(c.Phrase, "纯五度") {
		t.Fatalf("phrase should name the fifth leap, got %q", c.Phrase)
	}
}

// ---- 跌宕起伏（S16；清单 §3 末负例：只有一处大跳 / 大跳后无折回）----

func TestUndulatingPositive(t *testing.T) {
	// 正例：1→5（+7）上跳后下行折回，3→高 1（+8）、高 6→高 2̇（+5）再折回
	// （口径对照《海港之夜》：定稿 §板块三 知识点 11）。
	res := runPitch(t, FormUndulating, []int{deg(4, 1), deg(4, 5), deg(4, 3), deg(5, 1), deg(4, 6), deg(5, 2)})
	expectPass(t, res, "undulating positive")
}

func TestUndulatingNegativeSingleLeap(t *testing.T) {
	// 负例（清单 §3 末）：只有一处大跳——1→5 之后全是级进下行，折回条件
	// 满足，只让「至少两处」不过。
	res := runPitch(t, FormUndulating, []int{deg(4, 1), deg(4, 5), deg(4, 6), deg(4, 5), deg(4, 4), deg(4, 3), deg(4, 2), deg(4, 1)})
	wantFailedOnly(t, res, "undulating single leap", "p1_pitch.undulating.at_least_two_big_leaps")
	c := expectCondition(t, res, "undulating single leap", "p1_pitch.undulating.at_least_two_big_leaps")
	if !strings.Contains(c.Phrase, "1 处") {
		t.Fatalf("phrase should name the single leap, got %q", c.Phrase)
	}
}

func TestUndulatingNegativeNoFoldback(t *testing.T) {
	// 负例（清单 §3 末）：大跳后无折回——两处大跳都朝上、之后继续朝上，
	// 折回条件不过而「至少两处」满足，干净隔离。
	res := runPitch(t, FormUndulating, []int{deg(4, 1), deg(4, 5), deg(5, 1), deg(5, 2), deg(5, 3)})
	wantFailedOnly(t, res, "undulating no foldback", "p1_pitch.undulating.foldback_after_leap")
	c := expectCondition(t, res, "undulating no foldback", "p1_pitch.undulating.foldback_after_leap")
	if !strings.Contains(c.Phrase, "没有折回") {
		t.Fatalf("phrase should say no foldback, got %q", c.Phrase)
	}
}

// ---- fail-closed 与小输入 ----

func TestPitchUnknownFormRejected(t *testing.T) {
	if _, err := JudgePractice1Pitch("no_such_form", []Note{{Start: 0, Duration: 1, Pitch: 60}}); err == nil {
		t.Fatal("unknown form should be rejected")
	}
}

func TestPitchSingleNoteFailsDirectionForms(t *testing.T) {
	// 单音：自由曲线（无相邻关系）与平直线（无相邻对）都不过，文案如实。
	res := runPitch(t, FormFreeCurve, []int{60})
	expectFail(t, res, "free curve single note")
	res = runPitch(t, FormFlatLine, []int{60})
	expectFail(t, res, "flat line single note")
}
