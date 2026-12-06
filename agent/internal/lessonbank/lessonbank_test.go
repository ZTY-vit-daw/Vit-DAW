package lessonbank

// 505 LESSONBANK-1 验收测试：
//   - S1–S11 主用题/点选题复算对照（登记值全部取自验收清单，程序复算，双侧一致）；
//   - 三个统计口径的正例/负例（清单 §4 末行：写成测试并定死）；
//   - P4 错题负例（故意放错必须被拦下并披露原因）；
//   - P5 载荷面负例（LLM 自编答案无注入点）。
//
// 测试卫生：只读仓库语料与 testdata；一切写入在 t.TempDir()；零进程、零 LLM。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func pkgDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller 失败")
	}
	return filepath.Dir(file)
}

func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	return filepath.Join(pkgDir(t), "..", "..", "..", filepath.Join(parts...))
}

// realCorpus 加载 483 读数（仓库在卷语料，只读）。
func realCorpus(t *testing.T) *ReadingsCorpus {
	t.Helper()
	c, err := LoadReadingsFile(repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"))
	if err != nil {
		t.Fatalf("加载 readings.yaml: %v", err)
	}
	return c
}

// unit2Corpus 合并仓库在卷语料 + 505 补充读数卷。
func unit2Corpus(t *testing.T) *ReadingsCorpus {
	t.Helper()
	corpus, err := LoadCorpus(
		repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
		filepath.Join(pkgDir(t), "testdata", "unit2-core-materials.readings.yaml"),
	)
	if err != nil {
		t.Fatalf("合并语料: %v", err)
	}
	return corpus
}

func sampleBank(t *testing.T, corpus *ReadingsCorpus) *LoadedBank {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(pkgDir(t), "testdata", "unit2-sample-bank.yaml"))
	if err != nil {
		t.Fatalf("读样例题库: %v", err)
	}
	loaded, err := LoadBank(data, corpus)
	if err != nil {
		t.Fatalf("样例题库应通过三验，却被拒绝：\n%v", err)
	}
	return loaded
}

func resultOf(t *testing.T, loaded *LoadedBank, id string) QuestionResult {
	t.Helper()
	for _, res := range loaded.Results {
		if res.QuestionID == id {
			return res
		}
	}
	t.Fatalf("题 %q 不在复算结果里", id)
	return QuestionResult{}
}

func statsOf(t *testing.T, corpus *ReadingsCorpus, id string, first, last int) (PairStats, []NoteRef) {
	t.Helper()
	entry, ok := corpus.Lookup(id)
	if !ok {
		t.Fatalf("材料 %q 不在卷", id)
	}
	notes, _, err := entry.SegmentNotes(first, last)
	if err != nil {
		t.Fatalf("段取音 %s [%d,%d]: %v", id, first, last, err)
	}
	_, stats := ComputePairStats(notes)
	return stats, notes
}

func expectCount(t *testing.T, label string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %d, want %d（与登记统计不一致）", label, got, want)
	}
}

// TestBeatsExactness 节拍量精确性：三连音分数不丢精度（东方之珠 23/6 处起点）。
func TestBeatsExactness(t *testing.T) {
	a, err := ParseBeats("23/6")
	if err != nil {
		t.Fatal(err)
	}
	b := MustBeats("1/3")
	if a.Add(b).Cmp(MustBeats("25/6")) != 0 {
		t.Fatal("23/6 + 1/3 != 25/6（有理数精度丢失）")
	}
	if MustBeats("3.5").Floor() != 3 || MustBeats("0.75").Floor() != 0 {
		t.Fatal("Floor 语义不对")
	}
}

// TestRealCorpusLoads 仓库在卷语料可解析（483 readings.yaml，14 条）。
func TestRealCorpusLoads(t *testing.T) {
	c := realCorpus(t)
	if len(c.Entries) != 14 {
		t.Fatalf("readings.yaml 条目数 = %d, want 14", len(c.Entries))
	}
	for _, id := range []string{"pitch-step-down", "pitch-small-leap", "pitch-large-leap", "rhythm-short-long", "rhythm-syncopation", "contour-free", "contour-smooth", "contour-wave"} {
		if _, ok := c.Lookup(id); !ok {
			t.Errorf("在卷材料 %q 缺失", id)
		}
	}
}

// TestSupplementalCorpusLoads 补充读数卷可解析且逐音数对。
func TestSupplementalCorpusLoads(t *testing.T) {
	corpus := unit2Corpus(t)
	for id, want := range map[string]int{
		"pitch-repeat-v2":      15,
		"pitch-step-up-v2":     7, // 第一句合并延音线后 7 音
		"rhythm-even":          15,
		"rhythm-long-short-v2": 12, // 前 3 小节（3+4+5 音；第 4 小节未取证不入卷）
		"contour-flat-v2":      24,
	} {
		entry, ok := corpus.Lookup(id)
		if !ok {
			t.Fatalf("补充材料 %q 不在卷", id)
		}
		notes, err := entry.MergedSequence()
		if err != nil {
			t.Fatalf("%s MergedSequence: %v", id, err)
		}
		if len(notes) != want {
			t.Errorf("%s 判定音数 = %d, want %d", id, len(notes), want)
		}
	}
	// 哆来咪延音线合并后时值：6 长音 = 4 拍。
	e, _ := corpus.Lookup("pitch-step-up-v2")
	notes, _ := e.MergedSequence()
	if notes[6].Dur.Cmp(MustBeats("4")) != 0 {
		t.Errorf("哆来咪句尾 6 合并时值 = %v, want 4", notes[6].Dur.Float64())
	}
}

// TestUnit2SampleBankValidates 样例题库 21 题全部通过加载三验。
func TestUnit2SampleBankValidates(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	if got := len(loaded.Results); got != 21 {
		t.Fatalf("复算结果数 = %d, want 21", got)
	}
	for _, res := range loaded.Results {
		if !res.OK {
			t.Errorf("题 %s 未过三验: %v", res.QuestionID, res.Reasons)
		}
	}
}

// TestS1toS11RecalcTable 是验收清单 S1–S11 行的复算对照表（卡面交付 3）。
// 每行：程序从读数真实材料复算出的答案 vs 清单写明的登记答案。
func TestS1toS11RecalcTable(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	cases := []struct {
		id           string
		wantChoice   string // 清单登记答案（空=点选题）
		wantClickLen int    // 清单登记点选数（-1=不按数比）
		wantClickSet []int  // 清单写明的具体集合（nil=不比集合）
	}{
		{"s1-main-uniform-listen", "B", -1, nil},         // S1 主用听辨 B
		{"s1-click-same-as-previous", "", 8, nil},        // S1 点选 8 个
		{"s2-main-step-up-listen", "A", -1, nil},         // S2 主用 A
		{"s3-main-large-leap-listen", "A", -1, nil},      // S3 主用 A
		{"s3-click-large-leap-landings", "", 9, nil},     // S3 点选 9 处（本表=sample bank，仍 483/v1；生产卷 v2 为 7，见 TestContent521）
		{"s4-main-uniform-pair", "A", -1, nil},           // S4 听辨两条 甲
		{"s4-score-uniform-bar", "A", -1, nil},           // S4 看谱 第一小节
		{"s5-main-long-short-listen", "A", -1, nil},      // S5 主用 A
		{"s5-click-longest", "", 1, []int{1}},            // S5 点选第 1 个音
		{"s6-main-short-long-listen", "B", -1, nil},      // S6 主用 B
		{"s6-equiv-short-long-pair", "B", -1, nil},       // S6 备用 乙
		{"s6-click-longest", "", 1, []int{3}},            // S6 点选第 3 个音
		{"s7-main-syncopation-click-beat", "B", -1, nil}, // S7 主用 B（音符起点算）
		{"s8-main-free-curve-listen", "C", -1, nil},      // S8 主用 C（方向变化 ≥2）
		{"s8-click-core-pitch", "", 7, nil},              // S8 核心音=2，7 处
		{"s9-main-flat-line-listen", "A", -1, nil},       // S9 主用 A（同音过半）
		{"s9-click-same-as-previous", "", 18, nil},       // S9 点选 18
		{"s10-main-smooth-range-listen", "A", -1, nil},   // S10 主用 A（音域 ≤ 五度）
		{"s10-click-extremes", "", 3, nil},               // S10 最高 3̇×2 + 最低 6×1
		{"s11-main-wave-leap-reversal", "A", -1, nil},    // S11 主用 A（大跳折回占多数）
		{"s11-click-large-leap-landings", "", 8, nil},    // S11 点选 8 处
	}
	for _, tc := range cases {
		res := resultOf(t, loaded, tc.id)
		if !res.OK {
			t.Errorf("%s 未过三验: %v", tc.id, res.Reasons)
			continue
		}
		if tc.wantChoice != "" && res.ComputedChoice != tc.wantChoice {
			t.Errorf("%s: 复算 %s, 清单登记 %s", tc.id, res.ComputedChoice, tc.wantChoice)
		}
		if tc.wantClickLen >= 0 && len(res.ComputedClick) != tc.wantClickLen {
			t.Errorf("%s: 点选数 %d, 清单登记 %d", tc.id, len(res.ComputedClick), tc.wantClickLen)
		}
		if tc.wantClickSet != nil && !reflect.DeepEqual(res.ComputedClick, tc.wantClickSet) {
			t.Errorf("%s: 点选集合 %v, 清单登记 %v", tc.id, res.ComputedClick, tc.wantClickSet)
		}
	}
	// S8 核心音的音高身份：degree 2 octave 0（清单「答案 2」）。
	payload, err := BuildPayload(loaded, "s8-click-core-pitch")
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.ClickOrdinals) != 7 {
		t.Errorf("S8 核心音点选数 = %d, want 7", len(payload.ClickOrdinals))
	}

	// 对照 LESSON-V2-DRAFT 统计表（2026-11-24 重算稿）逐格复现（口径留痕）。
	corpus := unit2Corpus(t)
	s, _ := statsOf(t, corpus, "pitch-repeat-v2", 1, 4) // 我向党来唱支歌 8/3/0/1/2
	expectCount(t, "我向党来 同音", s.Same, 8)
	expectCount(t, "我向党来 级进(严格)", s.StepStrict, 3)
	expectCount(t, "我向党来 五声三度", s.PentatonicThird, 0)
	expectCount(t, "我向党来 小跳", s.SmallLeap, 1)
	expectCount(t, "我向党来 大跳", s.LargeLeap, 2)

	s, _ = statsOf(t, corpus, "pitch-step-down", 1, 4) // 小白菜 5/6/3/1/3
	expectCount(t, "小白菜 同音", s.Same, 5)
	expectCount(t, "小白菜 级进(严格)", s.StepStrict, 6)
	expectCount(t, "小白菜 五声三度", s.PentatonicThird, 3)
	expectCount(t, "小白菜 小跳", s.SmallLeap, 1)
	expectCount(t, "小白菜 大跳", s.LargeLeap, 3)

	s, _ = statsOf(t, corpus, "pitch-large-leap", 0, 4) // 东方之珠 3/7/0/4/9
	expectCount(t, "东方之珠 同音", s.Same, 3)
	expectCount(t, "东方之珠 级进(严格)", s.StepStrict, 7)
	expectCount(t, "东方之珠 五声三度", s.PentatonicThird, 0)
	expectCount(t, "东方之珠 小跳", s.SmallLeap, 4)
	expectCount(t, "东方之珠 大跳", s.LargeLeap, 9)

	s, _ = statsOf(t, corpus, "contour-free", 1, 4) // 二月里来 方向变化 14、25 音
	expectCount(t, "二月里来 方向变化", s.DirectionChanges, 14)

	s, _ = statsOf(t, corpus, "contour-smooth", 0, 4) // 早晨的问候 10/4/2/1、五度、方向变化 5
	expectCount(t, "早晨的问候 同音", s.Same, 10)
	expectCount(t, "早晨的问候 级进(严格)", s.StepStrict, 4)
	expectCount(t, "早晨的问候 小跳", s.SmallLeap, 2)
	expectCount(t, "早晨的问候 大跳", s.LargeLeap, 1)
	expectCount(t, "早晨的问候 方向变化", s.DirectionChanges, 5)
	expectCount(t, "早晨的问候 音域(半音)", s.RangeSemitones, 7)

	s, _ = statsOf(t, corpus, "contour-wave", 0, 4) // 海港之夜 4/6/1/8、八度、方向变化 11、折回 7/7
	expectCount(t, "海港之夜 同音", s.Same, 4)
	expectCount(t, "海港之夜 级进(严格)", s.StepStrict, 6)
	expectCount(t, "海港之夜 小跳", s.SmallLeap, 1)
	expectCount(t, "海港之夜 大跳", s.LargeLeap, 8)
	expectCount(t, "海港之夜 方向变化", s.DirectionChanges, 11)
	expectCount(t, "海港之夜 音域(半音)", s.RangeSemitones, 12)
	expectCount(t, "海港之夜 折回", s.LargeLeapReversals, 7)
	expectCount(t, "海港之夜 折回候选", s.LargeLeapWithNext, 7)

	s, _ = statsOf(t, corpus, "contour-flat-v2", 1, 8) // 乘胜追击 18/4/0/1、五度以内
	expectCount(t, "乘胜追击 同音", s.Same, 18)
	expectCount(t, "乘胜追击 级进(严格)", s.StepStrict, 4)
	expectCount(t, "乘胜追击 五声三度", s.PentatonicThird, 0)
	expectCount(t, "乘胜追击 小跳", s.SmallLeap, 0)
	expectCount(t, "乘胜追击 大跳", s.LargeLeap, 1)
	expectCount(t, "乘胜追击 音域(半音)", s.RangeSemitones, 6)

	// 哆来咪第一句实测（板块一表《哆来咪》行「级进 20/大跳 0」与 v2 MIDI 不可复算，
	// 见 PROGRESS.md 差异台账 2；主用题答案 A 仍复算一致）。
	s, _ = statsOf(t, corpus, "pitch-step-up-v2", 1, 4)
	expectCount(t, "哆来咪第一句 同音", s.Same, 0)
	expectCount(t, "哆来咪第一句 级进(严格)", s.StepStrict, 5)
	expectCount(t, "哆来咪第一句 大跳", s.LargeLeap, 1)
}

// TestCalibersPinned 三个统计口径的正例/负例（清单 §4 末行：定死成测试）。
func TestCalibersPinned(t *testing.T) {
	corpus := unit2Corpus(t)

	// 口径一（弱起到强拍的跳进算相邻）：正例 = 《东方之珠》弱起音→第 1 小节首音
	// 计入大跳，9 处落点与登记一致；负例 = 若把弱起跨界对排除只剩 8 处，
	// 与登记 9 处不符——本口径取「计入」。
	leap := func() *ReadingEntry { e, _ := corpus.Lookup("pitch-large-leap"); return e }()
	full, _, err := leap.SegmentNotes(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	pairs, _ := ComputePairStats(full)
	if pairs[0].Class != PairLargeLeap || pairs[0].Semitones != 5 {
		t.Errorf("弱起→第 1 小节首音对应为四度大跳，got %v (%d 半音)", pairs[0].Class, pairs[0].Semitones)
	}
	if landings := LargeLeapLandingOrdinals(full); len(landings) != 9 {
		t.Errorf("口径一正例：大跳落点 = %d, want 9", len(landings))
	}
	body, _, err := leap.SegmentNotes(1, 4) // 负例对照：去掉弱起音
	if err != nil {
		t.Fatal(err)
	}
	_, bodyStats := ComputePairStats(body)
	if bodyStats.LargeLeap != 8 {
		t.Errorf("口径一负例对照：去弱起后大跳 = %d, want 8（与登记 9 不符，证明口径取舍有效）", bodyStats.LargeLeap)
	}

	// 口径二（五声三度 6—1、3—5 计入级进）：正例 = 小白菜 5→3（跳过音级 4，
	// 不在五声音阶）计级进，整段五声三度 3 处、级进合计 9；负例 = 1→3（跳过
	// 音级 2，在五声音阶内）仍是小跳，不计级进。
	xbc := func() *ReadingEntry { e, _ := corpus.Lookup("pitch-step-down"); return e }()
	notes, _, err := xbc.SegmentNotes(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	var sawPenta, sawTrueThird bool
	for k := 1; k < len(notes); k++ {
		p := ClassifyPair(notes[k-1], notes[k])
		if p.PentatonicThird && notes[k-1].Degree == 5 && notes[k].Degree == 3 {
			sawPenta = p.Class == PairStep
		}
		if notes[k-1].Degree == 1 && notes[k].Degree == 3 && notes[k].Octave == notes[k-1].Octave {
			sawTrueThird = p.Class == PairSmallLeap && !p.PentatonicThird
		}
	}
	if !sawPenta {
		t.Errorf("口径二正例失败：小白菜 5→3 应计级进（五声三度形态）")
	}
	if !sawTrueThird {
		t.Errorf("口径二负例失败：小白菜 1→3 应是小跳（跳过的音级 2 在五声音阶内）")
	}
	s, _ := statsOf(t, corpus, "pitch-step-down", 1, 4)
	if s.PentatonicThird != 3 || s.StepStrict+s.PentatonicThird != 9 {
		t.Errorf("口径二整段：五声三度 %d、级进合计 %d, want 3、9", s.PentatonicThird, s.StepStrict+s.PentatonicThird)
	}

	// 口径三（变化音算级进）：正例 = 早晨的问候 2̇→♯1̇（右音带 sharp 的级位相邻）
	// 计级进，整段严格级进 4 与板块三统计表一致；乘胜追击 ♯2→3、♯5→6 同理；
	// 负例 = ♯1̇→3̇（+3 半音、跳过的音级 2̇ 在五声音阶内）是三度小跳，不是级进。
	smooth := func() *ReadingEntry { e, _ := corpus.Lookup("contour-smooth"); return e }()
	snotes, _, err := smooth.SegmentNotes(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	var sawSharpStep, sawSharpThird bool
	for k := 1; k < len(snotes); k++ {
		p := ClassifyPair(snotes[k-1], snotes[k])
		if snotes[k].Accidental == "sharp" && p.Class == PairStep && p.Semitones == -1 {
			sawSharpStep = true
		}
		if snotes[k-1].Accidental == "sharp" && p.Class == PairSmallLeap && p.Semitones == 3 {
			sawSharpThird = true
		}
	}
	if !sawSharpStep {
		t.Errorf("口径三正例失败：2̇→♯1̇ 应计级进（变化音参与级位相邻）")
	}
	if !sawSharpThird {
		t.Errorf("口径三负例失败：♯1̇→3̇ 应是三度小跳（+3 半音，不计级进）")
	}
	s, _ = statsOf(t, corpus, "contour-smooth", 0, 4)
	if s.StepStrict != 4 {
		t.Errorf("口径三整段：早晨的问候严格级进 = %d, want 4（板块三统计表）", s.StepStrict)
	}
	s, _ = statsOf(t, corpus, "contour-flat-v2", 1, 8)
	if s.StepStrict != 4 {
		t.Errorf("口径三（乘胜追击 ♯2/♯5 参与）：严格级进 = %d, want 4", s.StepStrict)
	}
}

// TestP4NegativeRejections P4 错题负例：故意放错必须被拦下并披露原因。
func TestP4NegativeRejections(t *testing.T) {
	corpus := unit2Corpus(t)
	sampleData, err := os.ReadFile(filepath.Join(pkgDir(t), "testdata", "unit2-sample-bank.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("答案不一致被拦", func(t *testing.T) {
		// 把 S1 点选登记 8 处改成 9 处（第一处出现即 s1-click）。
		bad := strings.Replace(string(sampleData), "registered_click: {count: 8}", "registered_click: {count: 9}", 1)
		loaded, err := LoadBank([]byte(bad), corpus)
		if err == nil {
			t.Fatal("故意放错的登记答案必须被拦下")
		}
		if !strings.Contains(err.Error(), "[2] 点选计数不一致：程序复算 8 处，备课登记 9 处") {
			t.Errorf("拒绝原因未披露差异：\n%v", err)
		}
		res := resultOf(t, loaded, "s1-click-same-as-previous")
		if res.OK {
			t.Error("错题结果不应记 OK")
		}
		// 其余题不受牵连。
		if r := resultOf(t, loaded, "s2-main-step-up-listen"); !r.OK {
			t.Errorf("无关题被牵连: %v", r.Reasons)
		}
	})

	t.Run("材料不在卷被拦", func(t *testing.T) {
		bad := strings.ReplaceAll(string(sampleData), "ref: pitch-repeat-v2", "ref: pitch-repeat-v3")
		_, err := LoadBank([]byte(bad), corpus)
		if err == nil {
			t.Fatal("未登记材料必须被拦下")
		}
		if !strings.Contains(err.Error(), "[1] 材料门") || !strings.Contains(err.Error(), "pitch-repeat-v3") {
			t.Errorf("拒绝原因未披露材料门差异：\n%v", err)
		}
	})

	t.Run("谱例不含手法被拦", func(t *testing.T) {
		// 平直线题（同音过半）故意放在《二月里来》上：同音 0 对，不构成手法。
		bad := `
schema_version: vit.lesson_question_bank.v0
bank_id: p4-negative-technique
title: 手法负例
questions:
  - id: bogus-flat-on-free-curve
    knowledge_point: s9
    type: choice_listen
    prompt: 音高是怎么走的？
    options: {A: 大多停在同一个音上, B: 一个音挨一个音上下走, C: 上下大跳}
    materials:
      - {ref: contour-free, bars: [1, 4]}
    rule: {name: flat_line_class}
    registered_answer: A
`
		loaded, err := LoadBank([]byte(bad), corpus)
		if err == nil {
			t.Fatal("谱例不含该题手法的错题必须被拦下")
		}
		if !strings.Contains(err.Error(), "[3] 手法在卷") || !strings.Contains(err.Error(), "同音") {
			t.Errorf("拒绝原因未披露手法差异：\n%v", err)
		}
		if r := resultOf(t, loaded, "bogus-flat-on-free-curve"); r.TechniqueOK {
			t.Error("手法判定不应记 OK")
		}
	})

	t.Run("未知规则与坏引用被拦", func(t *testing.T) {
		bad := `
schema_version: vit.lesson_question_bank.v0
bank_id: p4-negative-structure
title: 结构负例
questions:
  - id: bogus-rule
    knowledge_point: s3
    type: choice_listen
    prompt: x
    options: {A: a, B: b}
    materials:
      - {ref: pitch-large-leap, bars: [0, 4]}
    rule: {name: vibe_based_guessing}
    registered_answer: A
  - id: bogus-equivalent
    knowledge_point: s4
    type: choice_listen
    prompt: x
    options: {A: a, B: b, C: c}
    materials:
      - {ref: rhythm-even, bars: [3, 3]}
    rule: {name: long_short_position}
    registered_answer: A
    equivalent_question: not-in-bank
`
		_, err := LoadBank([]byte(bad), corpus)
		if err == nil {
			t.Fatal("未知规则/悬空引用必须被拦下")
		}
		if !strings.Contains(err.Error(), "vibe_based_guessing") || !strings.Contains(err.Error(), "not-in-bank") {
			t.Errorf("拒绝原因未逐项披露：\n%v", err)
		}
	})

	t.Run("未知 schema 版本被拦", func(t *testing.T) {
		bad := strings.Replace(string(sampleData), "schema_version: vit.lesson_question_bank.v0", "schema_version: vit.lesson_question_bank.v9", 1)
		_, err := LoadBank([]byte(bad), corpus)
		if err == nil || !strings.Contains(err.Error(), "schema_version") {
			t.Fatalf("未知 schema 版本必须 fail-closed：%v", err)
		}
	})
}

// TestP5PayloadNoLLMInjection P5 红线：发题载荷全部是已校验固定内容；LLM
// 自编答案没有进入载荷或判定的路径。
func TestP5PayloadNoLLMInjection(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	for _, q := range loaded.Bank.Questions {
		p, err := BuildPayload(loaded, q.ID)
		if err != nil {
			t.Fatalf("%s: %v", q.ID, err)
		}
		if !p.PhraseOnly {
			t.Errorf("%s: 载荷必须标 PhraseOnly（LLM 只回说法）", q.ID)
		}
		if q.Type != TypeScoreClick {
			if p.Answer != q.RegisteredAnswer {
				t.Errorf("%s: 载荷答案 %s != 登记登记值 %s", q.ID, p.Answer, q.RegisteredAnswer)
			}
		} else if q.RegisteredClick.Count != nil && len(p.ClickOrdinals) != *q.RegisteredClick.Count {
			t.Errorf("%s: 载荷点选数 %d != 登记 %d", q.ID, len(p.ClickOrdinals), *q.RegisteredClick.Count)
		}
		// 确定性：两次构造逐位一致（没有任何随 LLM/时间变化的自由度）。
		p2, err := BuildPayload(loaded, q.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p, p2) {
			t.Errorf("%s: 载荷构造不确定", q.ID)
		}
	}

	// 模拟 LLM 回带自编答案：判定只对照载荷内嵌的复算答案，自编「C」不成立。
	s1 := resultOf(t, loaded, "s1-main-uniform-listen")
	payload, err := BuildPayload(loaded, "s1-main-uniform-listen")
	if err != nil {
		t.Fatal(err)
	}
	if s1.ComputedChoice != "B" || payload.Answer != "B" {
		t.Fatalf("S1 载荷答案应为 B")
	}
	fakeLLMReply := GradeSelection{ChoiceKey: "C"} // 假 LLM 坚持答案是 C
	if got := Grade(payload, fakeLLMReply); got.Correct || got.ExpectedChoice != "B" {
		t.Errorf("LLM 自编答案被当成了正确判定：%+v", got)
	}
	if got := Grade(payload, GradeSelection{ChoiceKey: "B"}); !got.Correct {
		t.Errorf("真实作答 B 应判对：%+v", got)
	}

	// 点选题：多点/少点都判错（清单 §5-2 主管默认）。
	s6p, err := BuildPayload(loaded, "s6-click-longest")
	if err != nil {
		t.Fatal(err)
	}
	if got := Grade(s6p, GradeSelection{ClickOrdinals: []int{3}}); !got.Correct {
		t.Errorf("点选 {3} 应判对：%+v", got)
	}
	for _, bad := range [][]int{{2, 3}, {3, 4}, {2}, {}} {
		if got := Grade(s6p, GradeSelection{ClickOrdinals: bad}); got.Correct {
			t.Errorf("点选 %v 应判错（完全一致才算对）", bad)
		}
	}

	// 未过三验的题不能发载荷（错库整体拒绝，但逐题结果仍在卷可查）。
	badData, err := os.ReadFile(filepath.Join(pkgDir(t), "testdata", "unit2-sample-bank.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(badData), "registered_click: {count: 8}", "registered_click: {count: 9}", 1)
	badLoaded, loadErr := LoadBank([]byte(bad), unit2Corpus(t))
	if loadErr == nil {
		t.Fatal("错库必须被拒")
	}
	if _, err := BuildPayload(badLoaded, "s1-click-same-as-previous"); err == nil {
		t.Error("未过三验的题必须拒绝发载荷")
	}

	// 载荷 JSON 面：答案/点选集合是固定字段，没有可供 LLM 填写的自由字段。
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{
		"question_id": true, "knowledge_point": true, "type": true, "prompt": true,
		"options": true, "materials": true, "answer": true, "click_ordinals": true,
		"hint": true, "phrase_only": true,
	}
	for k := range generic {
		if !allowed[k] {
			t.Errorf("载荷出现非固定字段 %q", k)
		}
	}
}

// TestLoadBankSummaryTool 只读工具面：加载三验摘要可序列化，错库给出拒绝原因。
func TestLoadBankSummaryTool(t *testing.T) {
	summary, err := LoadBankSummary(
		filepath.Join(pkgDir(t), "testdata", "unit2-sample-bank.yaml"),
		[]string{
			repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
			filepath.Join(pkgDir(t), "testdata", "unit2-core-materials.readings.yaml"),
		},
	)
	if err != nil {
		t.Fatalf("工具面加载失败: %v", err)
	}
	if summary["bank_id"] != "unit2-sample-505" {
		t.Errorf("bank_id = %v", summary["bank_id"])
	}
	if ok, _ := summary["ok_count"].(int); ok != 21 {
		t.Errorf("ok_count = %v, want 21", summary["ok_count"])
	}

	// 错库：退出非零 + 摘要里带拒绝原因（披露面）。
	sampleData, err := os.ReadFile(filepath.Join(pkgDir(t), "testdata", "unit2-sample-bank.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad-bank.yaml")
	bad := strings.Replace(string(sampleData), "registered_click: {count: 18}", "registered_click: {count: 19}", 1)
	if err := os.WriteFile(badPath, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	summary, err = LoadBankSummary(badPath, []string{
		repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
		filepath.Join(pkgDir(t), "testdata", "unit2-core-materials.readings.yaml"),
	})
	if err == nil {
		t.Fatal("错库必须返回错误")
	}
	if rej, _ := summary["rejected"].(string); !strings.Contains(rej, "程序复算 18 处，备课登记 19 处") {
		t.Errorf("摘要未披露拒绝原因：%v", rej)
	}
}

// ---- 521 LESSONBANK-ADDITIVE-1 验收测试（append-only：既有测试零改动）----
//   - 设计卷 32 题（519 的 28 题 + additive 四题）全过三验与 [5] 高亮门；
//   - 既有 28 题答案零回退（显式钉住，防 additive 悄然翻转既有题）；
//   - highlight 字段有无两态的载荷断言（P5 不变量不动：无字段=无键=整窗 fallback）；
//   - 四新题（519 §C G1–G4）各一条三验 + 载荷可发。

// unit2FullCorpus 合并仓库在卷语料 + 505 补充读数 + 519 烈士墓前读数（519 设计卷全材料）。
func unit2FullCorpus(t *testing.T) *ReadingsCorpus {
	t.Helper()
	corpus, err := LoadCorpus(
		repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
		filepath.Join(pkgDir(t), "testdata", "unit2-core-materials.readings.yaml"),
		repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "unit2-lieshimuqian.readings.yaml"),
	)
	if err != nil {
		t.Fatalf("合并 521 全语料: %v", err)
	}
	return corpus
}

// contentBank521 读设计内容卷（521 additive 后 32 题；只读仓库卷，不写）。
func contentBank521(t *testing.T, corpus *ReadingsCorpus) *LoadedBank {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "bank.yaml"))
	if err != nil {
		t.Fatalf("读内容卷: %v", err)
	}
	loaded, err := LoadBank(data, corpus)
	if err != nil {
		t.Fatalf("内容卷（32 题）应通过三验+高亮门，却被拒绝：\n%v", err)
	}
	return loaded
}

func mustPayload(t *testing.T, loaded *LoadedBank, id string) *QuestionPayload {
	t.Helper()
	p, err := BuildPayload(loaded, id)
	if err != nil {
		t.Fatalf("%s 载荷构造: %v", id, err)
	}
	return p
}

// TestContent521BankValidates32 设计卷 32 题全过三验与高亮门；既有 28 题答案零回退。
func TestContent521BankValidates32(t *testing.T) {
	loaded := contentBank521(t, unit2FullCorpus(t))
	if got := len(loaded.Results); got != 32 {
		t.Fatalf("复算结果数 = %d, want 32（519 的 28 + 521 additive 4）", got)
	}
	for _, res := range loaded.Results {
		if !res.OK {
			t.Errorf("题 %s 未过三验/高亮门: %v", res.QuestionID, res.Reasons)
		}
	}
	// 既有 28 题零回退抽查：主用/等价选择题答案与 519 验收记录一致。
	spot := map[string]string{
		"s1-main-uniform-listen": "B", "s2-main-step-up-listen": "A",
		"s3-main-large-leap-listen": "A", "s4-main-uniform-pair": "A",
		"s4-equiv-uniform-pair": "A", "s5-main-long-short-listen": "A",
		"s6-main-short-long-listen": "B", "s6-equiv-short-long-pair": "B",
		"s7-main-syncopation-click-beat": "B", "s8-main-free-curve-listen": "C",
		"s9-main-flat-line-listen": "A", "s10-main-smooth-range-listen": "A",
		"s11-main-wave-leap-reversal": "A", "s11-equiv-large-leap-listen": "A",
	}
	for id, want := range spot {
		if got := resultOf(t, loaded, id).ComputedChoice; got != want {
			t.Errorf("既有题 %s 回退：复算 %s, want %s", id, got, want)
		}
	}
	// 既有 8 道点选题点选数零回退。
	for _, tc := range []struct {
		id   string
		want int
	}{
		{"s1-click-same-as-previous", 8}, {"s3-click-large-leap-landings", 7},
		{"s5-click-longest", 1}, {"s6-click-longest", 1},
		{"s8-click-core-pitch", 7}, {"s9-click-same-as-previous", 18},
		{"s10-click-extremes", 3}, {"s11-click-large-leap-landings", 8},
	} {
		if got := len(resultOf(t, loaded, tc.id).ComputedClick); got != tc.want {
			t.Errorf("既有点选题 %s 回退：点选数 %d, want %d", tc.id, got, tc.want)
		}
	}
}

// TestContent521FourAdditiveQuestions 519 §C 四题各一条三验（G1–G4）+ 载荷可发。
func TestContent521FourAdditiveQuestions(t *testing.T) {
	loaded := contentBank521(t, unit2FullCorpus(t))
	for _, tc := range []struct {
		id           string
		rule         string
		wantChoice   string // 空=点选题
		wantClickLen int    // -1=非点选
	}{
		{"s2-equiv-step-down-listen", "step_direction_dominant", "A", -1}, // G1 小白菜下行级进主导
		{"s2-click-step-notes", "click_step_notes", "", 9},                // G2 下行级进点选（后音集合）
		{"s3-equiv-leap-terminology", "leap_size_terminology", "A", -1},   // G3 无材料术语题（复算恒 A）
		{"s10-equiv-large-leap-pair", "large_leap_pair_pick", "B", -1},    // G4 甲乙「哪一条有大跳」→ 乙
	} {
		res := resultOf(t, loaded, tc.id)
		if res.Rule != tc.rule {
			t.Errorf("%s: rule = %s, want %s", tc.id, res.Rule, tc.rule)
		}
		if !res.OK || !res.TechniqueOK {
			t.Errorf("%s 未过三验（OK=%v technique=%v）: %v", tc.id, res.OK, res.TechniqueOK, res.Reasons)
			continue
		}
		if tc.wantChoice != "" && res.ComputedChoice != tc.wantChoice {
			t.Errorf("%s: 复算 %s, 登记 %s", tc.id, res.ComputedChoice, tc.wantChoice)
		}
		if tc.wantClickLen >= 0 && len(res.ComputedClick) != tc.wantClickLen {
			t.Errorf("%s: 点选数 %d, want %d", tc.id, len(res.ComputedClick), tc.wantClickLen)
		}
		if _, err := BuildPayload(loaded, tc.id); err != nil {
			t.Errorf("%s 载荷构造: %v", tc.id, err)
		}
	}
	// G3 装载面：choice_text 新题型、零材料（规则闭集首个 minMate=0）。
	var termQ *Question
	for i := range loaded.Bank.Questions {
		if loaded.Bank.Questions[i].ID == "s3-equiv-leap-terminology" {
			termQ = &loaded.Bank.Questions[i]
		}
	}
	if termQ == nil || termQ.Type != TypeChoiceText || len(termQ.Materials) != 0 {
		t.Fatalf("术语题装载面不对: %+v", termQ)
	}
	// G2 装载面：direction 参数入卷（-1=下行）。
	for i := range loaded.Bank.Questions {
		if loaded.Bank.Questions[i].ID == "s2-click-step-notes" {
			if got := loaded.Bank.Questions[i].Rule.Params["direction"]; got != -1 {
				t.Errorf("s2-click-step-notes direction = %d, want -1", got)
			}
		}
	}
}

// TestHighlightTwoStatePayload highlight 字段有无两态的载荷断言（521 additive；
// P5 不变量不动：载荷值全部是已过 [5] 门的登记/复算固定内容，无 LLM 注入点）。
func TestHighlightTwoStatePayload(t *testing.T) {
	loaded := contentBank521(t, unit2FullCorpus(t))
	corpus := unit2FullCorpus(t)

	// 有字段·note_ordinals / teacher_choice：透传登记逐音集合（annex 建议默认）。
	if p := mustPayload(t, loaded, "s1-main-uniform-listen"); !reflect.DeepEqual(p.HighlightOrdinals, []int{1, 2, 3, 4}) {
		t.Errorf("s1-main 高亮 = %v, want [1 2 3 4]", p.HighlightOrdinals)
	}
	if p := mustPayload(t, loaded, "s2-main-step-up-listen"); !reflect.DeepEqual(p.HighlightOrdinals, []int{2, 3}) {
		t.Errorf("s2-main 高亮 = %v, want [2 3]（annex 建议默认）", p.HighlightOrdinals)
	}

	// 有字段·window_bars：程序按登记子窗计算（s8 前两小节），与语料直算一致。
	p := mustPayload(t, loaded, "s8-main-free-curve-listen")
	entry, ok := corpus.Lookup("contour-free")
	if !ok {
		t.Fatal("contour-free 不在卷")
	}
	qseg, _, err := entry.SegmentNotes(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	subStart, subEnd, err := entry.SegmentWindow(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	var wantSub []int
	for k, n := range qseg {
		if n.Onset.Cmp(subStart) >= 0 && n.Onset.Cmp(subEnd) < 0 {
			wantSub = append(wantSub, k+1)
		}
	}
	if len(wantSub) == 0 || len(wantSub) >= len(qseg) {
		t.Fatalf("s8 子窗集合适得性检查失败：%d/%d", len(wantSub), len(qseg))
	}
	if !reflect.DeepEqual(p.HighlightOrdinals, wantSub) {
		t.Errorf("s8-main 高亮 = %v, want %v（bars [1,2] 子窗）", p.HighlightOrdinals, wantSub)
	}

	// 有字段·click_answer_set：点选题=自身复算集合；选择题跨引同卷点选题复算集合。
	if p := mustPayload(t, loaded, "s5-click-longest"); !reflect.DeepEqual(p.HighlightOrdinals, []int{1}) {
		t.Errorf("s5-click 高亮 = %v, want [1]", p.HighlightOrdinals)
	}
	clickRes := resultOf(t, loaded, "s10-click-extremes")
	p = mustPayload(t, loaded, "s10-main-smooth-range-listen")
	if !reflect.DeepEqual(p.HighlightOrdinals, SortInts(clickRes.ComputedClick)) {
		t.Errorf("s10-main 高亮 = %v, want s10-click 复算集合 %v", p.HighlightOrdinals, clickRes.ComputedClick)
	}

	// 无字段（四新题）：载荷不出 highlight_ordinals → 整窗 fallback 态（D1 口径不变）。
	for _, id := range []string{"s2-equiv-step-down-listen", "s2-click-step-notes", "s3-equiv-leap-terminology", "s10-equiv-large-leap-pair"} {
		if p := mustPayload(t, loaded, id); p.HighlightOrdinals != nil {
			t.Errorf("%s 无 highlight 字段，载荷却带 %v", id, p.HighlightOrdinals)
		}
	}

	// JSON 面：highlight_ordinals 只在有字段题的载荷出现（固定字段，无自由面）。
	raw1, err := json.Marshal(mustPayload(t, loaded, "s1-main-uniform-listen"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw1), "highlight_ordinals") {
		t.Errorf("有字段题的载荷应带 highlight_ordinals 键：%s", raw1)
	}
	raw2, err := json.Marshal(mustPayload(t, loaded, "s2-equiv-step-down-listen"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw2), "highlight_ordinals") {
		t.Errorf("无字段题的载荷不应出现 highlight_ordinals：%s", raw2)
	}

	// 确定性：两次构造逐位一致（高亮解析没有任何随时间/LLM 变化的自由度）。
	a := mustPayload(t, loaded, "s8-main-free-curve-listen")
	b := mustPayload(t, loaded, "s8-main-free-curve-listen")
	if !reflect.DeepEqual(a, b) {
		t.Error("含高亮的载荷构造不确定")
	}

	// [5] 负例：高亮逐音越界必须拦下（故意把 s7 主用的 ordinal [2] 改成 [9]，段内仅 3 音）。
	data, err := os.ReadFile(repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "bank.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(data),
		"highlight: {mode: note_ordinals, material: rhythm-syncopation-v2, bars: [1, 1], ordinals: [2]}",
		"highlight: {mode: note_ordinals, material: rhythm-syncopation-v2, bars: [1, 1], ordinals: [9]}",
		1)
	if bad == string(data) {
		t.Fatal("负例替换未命中（bank.yaml 的 s7 highlight 行变了）")
	}
	_, loadErr := LoadBank([]byte(bad), corpus)
	if loadErr == nil {
		t.Fatal("高亮逐音越界必须被 [5] 拦下")
	}
	if !strings.Contains(loadErr.Error(), "[5] 高亮门") || !strings.Contains(loadErr.Error(), "s7-main-syncopation-click-beat") {
		t.Errorf("拒绝原因未披露高亮门差异：\n%v", loadErr)
	}
}
