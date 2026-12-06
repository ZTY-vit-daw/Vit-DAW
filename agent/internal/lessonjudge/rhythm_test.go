// 节奏步判定的正例与负例单测。负例全组来自验收清单 §3 末（S13–S16、S18
// 各自的节奏步硬条件）；正例按定稿 §实践一/§实践三 的硬条件构造。
package lessonjudge

import (
	"strings"
	"testing"
)

// melody 按起点/时值/音高三条等长序列构造音符表。
func melody(starts, durs []float64, pitchesIn []int) []Note {
	notes := make([]Note, len(starts))
	for i := range starts {
		notes[i] = Note{Start: starts[i], Duration: durs[i], Pitch: pitchesIn[i]}
	}
	return notes
}

func expectPass(t *testing.T, res *StepResult, where string) {
	t.Helper()
	if !res.Pass {
		t.Fatalf("%s: expected PASS, got FAIL; conditions=%+v", where, res.Conditions)
	}
	for _, c := range res.Conditions {
		if !c.Pass {
			t.Fatalf("%s: condition %s should pass", where, c.ID)
		}
		if c.Phrase != "" {
			t.Fatalf("%s: passing condition %s should not carry a phrase, got %q", where, c.ID, c.Phrase)
		}
	}
}

func expectFail(t *testing.T, res *StepResult, where string) {
	t.Helper()
	if res.Pass {
		t.Fatalf("%s: expected FAIL, got PASS; conditions=%+v", where, res.Conditions)
	}
}

func expectCondition(t *testing.T, res *StepResult, where, id string) ConditionReport {
	t.Helper()
	for _, c := range res.Conditions {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("%s: condition %s not found in %+v", where, id, res.Conditions)
	return ConditionReport{}
}

// wantFailedOnly 断言整体不过、恰好只有列出的条件不过（其余都过），且
// 不过的条件带白话文案。用于负例的干净隔离。
func wantFailedOnly(t *testing.T, res *StepResult, where string, failedIDs ...string) {
	t.Helper()
	expectFail(t, res, where)
	failed := map[string]bool{}
	for _, c := range res.Conditions {
		if c.Pass {
			if c.Phrase != "" {
				t.Fatalf("%s: passing condition %s should not carry a phrase", where, c.ID)
			}
			continue
		}
		failed[c.ID] = true
		if c.Phrase == "" {
			t.Fatalf("%s: failing condition %s must carry a plain-language phrase", where, c.ID)
		}
	}
	if len(failed) != len(failedIDs) {
		t.Fatalf("%s: expected exactly %d failed conditions %v, got %v", where, len(failedIDs), failedIDs, failed)
	}
	for _, id := range failedIDs {
		if !failed[id] {
			t.Fatalf("%s: expected condition %s to fail, failed set=%v", where, id, failed)
		}
	}
}

// ---- 实践一节奏步（S13–S16；4/4 两小节 = 8 拍）----

func TestPractice1RhythmPositiveEighthGrid(t *testing.T) {
	// 正例：8 拍、含八分位置、8 个音。
	notes := melody(
		[]float64{0, 1, 1.5, 2, 3, 4, 5, 6},
		[]float64{1, 0.5, 0.5, 1, 1, 1, 1, 2},
		[]int{60, 60, 60, 60, 60, 60, 60, 60},
	)
	res, err := JudgePractice1Rhythm(notes, GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "p1 rhythm positive")
}

func TestPractice1RhythmNegativeTotalBeats(t *testing.T) {
	// 负例（清单 §3 末）：合计 7.5 拍。起点全在八分网格、8 个音——只让
	// 「合计 8 拍」这一条不过。
	notes := melody(
		[]float64{0, 1, 2, 3, 4, 5, 6, 7},
		[]float64{1, 1, 1, 1, 1, 0.5, 1, 1},
		[]int{60, 60, 60, 60, 60, 60, 60, 60},
	)
	res, err := JudgePractice1Rhythm(notes, GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "p1 rhythm 7.5 beats", "p1_rhythm.total_beats_8")
	c := expectCondition(t, res, "p1 rhythm 7.5 beats", "p1_rhythm.total_beats_8")
	if !strings.Contains(c.Phrase, "7.5") || !strings.Contains(c.Phrase, "8") {
		t.Fatalf("phrase should name 7.5 and 8 beats, got %q", c.Phrase)
	}
}

func TestPractice1RhythmNegativeTripletPosition(t *testing.T) {
	// 负例（清单 §3 末）：有一个音从三连音位置（4/3 拍）起。合计 8 拍、
	// 8 个音——只让「八分网格」这一条不过。
	notes := melody(
		[]float64{0, 1, 4.0 / 3.0, 2, 4, 5, 6, 7},
		[]float64{1, 1.0 / 3.0, 2.0 / 3.0, 2, 1, 1, 1, 1},
		[]int{60, 60, 60, 60, 60, 60, 60, 60},
	)
	res, err := JudgePractice1Rhythm(notes, GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "p1 rhythm triplet start", "p1_rhythm.starts_on_eighth_grid")
	c := expectCondition(t, res, "p1 rhythm triplet start", "p1_rhythm.starts_on_eighth_grid")
	if !strings.Contains(c.Phrase, "八分") {
		t.Fatalf("phrase should name the eighth grid, got %q", c.Phrase)
	}
}

func TestPractice1RhythmNegativeThreeNotes(t *testing.T) {
	// 负例（清单 §3 末）：只有 3 个音。合计 8 拍、起点在八分网格——只让
	// 「至少 4 个音」这一条不过。
	notes := melody(
		[]float64{0, 2.5, 5.5},
		[]float64{2.5, 3, 2.5},
		[]int{60, 60, 60},
	)
	res, err := JudgePractice1Rhythm(notes, GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "p1 rhythm three notes", "p1_rhythm.min_four_notes")
}

func TestPractice1RhythmFailClosedInputs(t *testing.T) {
	// fail-closed：负起点与非正时值返回错误，不静默纠正。
	if _, err := JudgePractice1Rhythm([]Note{{Start: -1, Duration: 1, Pitch: 60}}, GridEighth); err == nil {
		t.Fatal("negative start should be rejected")
	}
	if _, err := JudgePractice1Rhythm([]Note{{Start: 0, Duration: 0, Pitch: 60}}, GridEighth); err == nil {
		t.Fatal("zero duration should be rejected")
	}
}

// ---- 实践三节奏步（S18；2/4 八小节 = 16 拍，十六分网格）----

func TestPractice3RhythmPositiveQuarterWalk(t *testing.T) {
	// 正例 A：16 个四分音符填满八小节。
	starts := make([]float64, 16)
	durs := make([]float64, 16)
	pitch := make([]int, 16)
	for i := range starts {
		starts[i] = float64(i)
		durs[i] = 1
		pitch[i] = 60
	}
	res, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "p3 rhythm positive quarters")
}

func TestPractice3RhythmPositiveSixteenthGrid(t *testing.T) {
	// 正例 B：附点八分（0.75 拍）接十六分位置的音——起点全部落在十六分
	// 网格（0.75*4=3），合计 16 拍（对应定稿「参照节奏里有附点八分接十六分」）。
	starts := []float64{0, 0.75, 2, 3, 4, 4.75, 6, 7, 8, 8.75, 10, 11, 12, 12.75, 14, 15}
	durs := []float64{0.75, 1.25, 1, 1, 0.75, 1.25, 1, 1, 0.75, 1.25, 1, 1, 0.75, 1.25, 1, 1}
	pitch := make([]int, 16)
	for i := range pitch {
		pitch[i] = 60
	}
	res, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "p3 rhythm positive sixteenths")
}

func TestPractice3RhythmNegativeUnderfilled(t *testing.T) {
	// 负例（清单 §3 末「合计不足」在 16 拍口径下的对应例）：合计 15.5 拍，
	// 只让「填满 16 拍」不过。
	starts := make([]float64, 16)
	durs := make([]float64, 16)
	pitch := make([]int, 16)
	for i := range starts {
		starts[i] = float64(i)
		durs[i] = 1
		pitch[i] = 60
	}
	durs[15] = 0.5
	res, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "p3 rhythm 15.5 beats", "p3_rhythm.total_beats_16")
	c := expectCondition(t, res, "p3 rhythm 15.5 beats", "p3_rhythm.total_beats_16")
	if !strings.Contains(c.Phrase, "15.5") {
		t.Fatalf("phrase should name 15.5 beats, got %q", c.Phrase)
	}
}

func TestPractice3RhythmNegativeTripletPosition(t *testing.T) {
	// 负例（清单 §3 末）：三连音位置起点在十六分网格下同样不过。合计
	// 16 拍——只让「十六分网格」不过。
	starts := []float64{0, 1, 4.0 / 3.0, 2, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	durs := []float64{1, 1.0 / 3.0, 2.0 / 3.0, 2, 2, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	pitch := make([]int, 15)
	for i := range pitch {
		pitch[i] = 60
	}
	res, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, res, "p3 rhythm triplet start", "p3_rhythm.starts_on_sixteenth_grid")
	c := expectCondition(t, res, "p3 rhythm triplet start", "p3_rhythm.starts_on_sixteenth_grid")
	if !strings.Contains(c.Phrase, "十六分") {
		t.Fatalf("phrase should name the sixteenth grid, got %q", c.Phrase)
	}
}

// ---- 实践三音高步：定稿「音高步没有硬条件」——恒过 ----

func TestPractice3PitchNoHardConditions(t *testing.T) {
	res, err := JudgePractice3Pitch([]Note{{Start: 0, Duration: 1, Pitch: 60}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectPass(t, res, "p3 pitch single note")
	if len(res.Conditions) != 1 || res.Conditions[0].ID != "p3_pitch.no_hard_conditions" {
		t.Fatalf("expected the no-hard-conditions marker, got %+v", res.Conditions)
	}
}

// ---- 566 EDITOR-GENERIC-PALETTE-1 A：起点网格由调用方传入 ----

// TestParseGridClosedSet：空=缺省十六分；eighth/sixteenth 合法；未知值
// fail-closed（不静默取缺省）。
func TestParseGridClosedSet(t *testing.T) {
	cases := []struct {
		raw       string
		want      Grid
		expectErr bool
	}{
		{"", GridSixteenth, false},
		{"eighth", GridEighth, false},
		{"sixteenth", GridSixteenth, false},
		{" eighth ", GridEighth, false},
		{"quarter", "", true},
		{"EIGHTH", "", true},
	}
	for _, tc := range cases {
		got, err := ParseGrid(tc.raw)
		if tc.expectErr {
			if err == nil {
				t.Fatalf("ParseGrid(%q) 应 fail-closed 报错", tc.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseGrid(%q) 意外报错: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("ParseGrid(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

// TestPractice1RhythmGridFromConfig：同一份音表，声明 eighth 时十六分位置不过
// （条件 ID=starts_on_eighth_grid，本课口径），声明 sixteenth 时同一个音通过。
// 钉住「网格由步配置传入、判定器不再按步种硬编码」。
func TestPractice1RhythmGridFromConfig(t *testing.T) {
	// 8 拍、8 个音；第 2 个音从 1.25 拍起（十六分位置，八分网格外）。
	notes := melody(
		[]float64{0, 1.25, 1.5, 2.5, 3, 4, 5, 6},
		[]float64{1.25, 0.25, 1, 0.5, 1, 1, 1, 2},
		[]int{60, 60, 60, 60, 60, 60, 60, 60},
	)
	eighthRes, err := JudgePractice1Rhythm(notes, GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, eighthRes, "p1 grid=eighth", "p1_rhythm.starts_on_eighth_grid")
	c := expectCondition(t, eighthRes, "p1 grid=eighth", "p1_rhythm.starts_on_eighth_grid")
	if !strings.Contains(c.Phrase, "八分") {
		t.Fatalf("eighth 口径白话应含「八分」，got %q", c.Phrase)
	}
	if !strings.Contains(c.Fact, "grid=1/2") {
		t.Fatalf("eighth 口径 fact 应为 grid=1/2，got %q", c.Fact)
	}

	// 同音表声明 sixteenth（缺省）→ 1.25 在十六分网格上，网格条件通过。
	sixteenthRes, err := JudgePractice1Rhythm(notes, GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c = expectCondition(t, sixteenthRes, "p1 grid=sixteenth", "p1_rhythm.starts_on_sixteenth_grid")
	if !c.Pass {
		t.Fatalf("十六分网格口径下 1.25 拍起点应通过，got %+v", c)
	}
	if c.Phrase != "" {
		t.Fatalf("通过的条件不应带白话，got %q", c.Phrase)
	}
}

// TestPractice3RhythmGridFromConfig：实践三未声明网格=缺省十六分（行为与
// 566 前一致）；显式声明 eighth 时十六分位置不过（条件 ID 随网格）。
func TestPractice3RhythmGridFromConfig(t *testing.T) {
	// 16 拍、16 个音；第 2 个音从 0.25 拍起（十六分位置）。
	starts := []float64{0, 0.25, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}
	durs := make([]float64, 16)
	pitch := make([]int, 16)
	for i := range starts {
		durs[i] = 1
		pitch[i] = 60
	}
	durs[0] = 0.25
	durs[1] = 0.75
	for i := 2; i < 15; i++ {
		durs[i] = 1
	}
	durs[15] = 2

	sixteenthRes, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridSixteenth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c := expectCondition(t, sixteenthRes, "p3 grid=sixteenth", "p3_rhythm.starts_on_sixteenth_grid")
	if !c.Pass {
		t.Fatalf("缺省十六分网格下 0.25 拍起点应通过，got %+v", c)
	}

	eighthRes, err := JudgePractice3Rhythm(melody(starts, durs, pitch), GridEighth)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantFailedOnly(t, eighthRes, "p3 grid=eighth", "p3_rhythm.starts_on_eighth_grid")
}

