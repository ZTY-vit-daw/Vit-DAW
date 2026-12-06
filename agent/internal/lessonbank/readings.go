package lessonbank

// 读数语料（vit.lesson_readings.v0）解析与音符投影。
//
// 语料形态与 483 LESSON-READINGS-1 的 coord/runs/LESSON-READINGS-1/readings.yaml
// 逐键一致；本包还接受同 schema 的补充读数卷（505 testdata：catalog v2 对拍件
// 的逐音转录）。解析 fail-closed：未知字段拒绝（yaml KnownFields，与
// internal/edu/lesson_card.go 同口径）、onset/dur 一律按精确有理数解析（三连音
// "1/3"、"23/6" 不丢精度）、未知 accidental 拒绝。
//
// 音符投影约定（与读数文件头约定一致）：
//   - dur==0 的音是装饰音，不进判定序列（板块三统计口径：装饰音不计）；
//   - ties 列表按 0-based 原始序（含装饰音的序）合并延音线，合并后取前音；
//   - rhythm_only 材料 key_note_midi 必为空，X 谱无音高，只用时值判定。

import (
	"bytes"
	"fmt"
	"math/big"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

// ReadingsSchemaVersion 是本包认知的读数语料 schema 版本。
const ReadingsSchemaVersion = "vit.lesson_readings.v0"

// Beats 是以四分音符=1 拍的精确节拍量（有理数；onset/dur 权威形态）。
type Beats struct {
	Rat big.Rat
}

// ParseBeats 解析节拍标量：整数、小数或分数字符串（"1/3"、"23/6"）。
func ParseBeats(s string) (Beats, error) {
	var b Beats
	parsed, ok := new(big.Rat).SetString(s)
	if !ok {
		return Beats{}, fmt.Errorf("节拍量 %q 无法按有理数解析", s)
	}
	b.Rat = *parsed
	return b, nil
}

// MustBeats 供包内常量构造（解析失败即 panic，仅用于字面量）。
func MustBeats(s string) Beats {
	b, err := ParseBeats(s)
	if err != nil {
		panic(err)
	}
	return b
}

// Float64 返回近似值（仅用于呈现，不用于判定比较）。
func (b Beats) Float64() float64 {
	f, _ := b.Rat.Float64()
	return f
}

// Cmp 比较 -1/0/+1。
func (b Beats) Cmp(o Beats) int { return b.Rat.Cmp(&o.Rat) }

// Add 返回 b+o。
func (b Beats) Add(o Beats) Beats {
	var r Beats
	r.Rat.Add(&b.Rat, &o.Rat)
	return r
}

// Sub 返回 b-o。
func (b Beats) Sub(o Beats) Beats {
	var r Beats
	r.Rat.Sub(&b.Rat, &o.Rat)
	return r
}

// Floor 返回 ≤b 的最大整数（onset≥0 场景即小节内拍位）。
func (b Beats) Floor() int {
	num := b.Rat.Num()
	den := b.Rat.Denom()
	q := new(big.Int).Quo(num, den) // 截断
	r := new(big.Int).Mod(num, den) // 非负余数（Mod 恒非负）
	if r.Sign() != 0 && num.Sign() < 0 {
		q.Sub(q, big.NewInt(1))
	}
	return int(q.Int64())
}

// UnmarshalYAML 按 yaml 标量解析节拍量（int/float/string 统一走有理数）。
func (b *Beats) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return fmt.Errorf("节拍量须为标量（got kind %v）", value.Kind)
	}
	parsed, err := ParseBeats(value.Value)
	if err != nil {
		return err
	}
	*b = parsed
	return nil
}

// ReadingsCorpus 是一份读数语料（可由多卷合并）。
type ReadingsCorpus struct {
	SchemaVersion string         `yaml:"schema_version"`
	SourceRoot    string         `yaml:"source_root"`
	Entries       []ReadingEntry `yaml:"entries"`

	byID map[string]*ReadingEntry
}

// ReadingEntry 是一条谱例读数。
type ReadingEntry struct {
	ID          string          `yaml:"id"`
	Title       string          `yaml:"title"`
	SourceImage string          `yaml:"source_image"`
	PrintedPage int             `yaml:"printed_page"`
	KeyNoteMIDI *int            `yaml:"key_note_midi"` // null 合法（X 谱无音高）
	RhythmOnly  bool            `yaml:"rhythm_only"`
	Bars        []ReadingBar    `yaml:"bars"`
	Ties        [][]int         `yaml:"ties"`
	Slurs       [][]int         `yaml:"slurs"`
	Tuplets     []ReadingTuplet `yaml:"tuplets"`
	GraceNotes  []int           `yaml:"grace_notes"`
	Uncertain   []string        `yaml:"uncertain"`
	Evidence    []string        `yaml:"evidence"`
	Comments    string          `yaml:"comments"`
}

// ReadingBar 是一个小节（index 与页面小节号一致，弱起小节可以为 0）。
type ReadingBar struct {
	Index  int           `yaml:"index"`
	Meter  string        `yaml:"meter"`
	Pickup bool          `yaml:"pickup"`
	Beats  Beats         `yaml:"beats"`
	Notes  []ReadingNote `yaml:"notes"`
	Rests  []ReadingRest `yaml:"rests"`
}

// ReadingNote 是一个音符读数（onset/dur 以四分音符=1 拍，全局时间原点）。
type ReadingNote struct {
	Onset      Beats  `yaml:"onset"`
	Dur        Beats  `yaml:"dur"`
	Degree     int    `yaml:"degree"`
	Octave     int    `yaml:"octave"`
	Accidental string `yaml:"accidental"`
	Beam       int    `yaml:"beam"`
}

// ReadingRest 是一个休止（不进判定序列，仅参与小节拍数核对）。
type ReadingRest struct {
	Onset Beats `yaml:"onset"`
	Dur   Beats `yaml:"dur"`
}

// ReadingTuplet 是一个连音组（onset/dur 已按分数精确入读数，此处仅留证据位）。
type ReadingTuplet struct {
	Notes []int  `yaml:"notes"`
	Ratio string `yaml:"ratio"`
}

// ParseReadings 解析读数语料字节流（零 IO；未知字段 fail-closed）。
func ParseReadings(data []byte) (*ReadingsCorpus, error) {
	var corpus ReadingsCorpus
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&corpus); err != nil {
		return nil, fmt.Errorf("readings parse: %w", err)
	}
	if corpus.SchemaVersion != ReadingsSchemaVersion {
		return nil, fmt.Errorf("readings schema_version %q != %q（拒绝未知版本）", corpus.SchemaVersion, ReadingsSchemaVersion)
	}
	if err := corpus.index(); err != nil {
		return nil, err
	}
	for i := range corpus.Entries {
		if err := corpus.Entries[i].validate(); err != nil {
			return nil, fmt.Errorf("readings entry %s: %w", corpus.Entries[i].ID, err)
		}
	}
	return &corpus, nil
}

// LoadReadingsFile 从文件加载一份读数语料。
func LoadReadingsFile(path string) (*ReadingsCorpus, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("readings read %s: %w", path, err)
	}
	return ParseReadings(data)
}

// MergeCorpora 合并多卷语料（id 重复即拒绝，fail-closed）。
func MergeCorpora(corpora ...*ReadingsCorpus) (*ReadingsCorpus, error) {
	merged := &ReadingsCorpus{SchemaVersion: ReadingsSchemaVersion, byID: map[string]*ReadingEntry{}}
	for _, c := range corpora {
		if c == nil {
			continue
		}
		if merged.SourceRoot == "" {
			merged.SourceRoot = c.SourceRoot
		}
		for i := range c.Entries {
			e := c.Entries[i]
			if _, dup := merged.byID[e.ID]; dup {
				return nil, fmt.Errorf("readings id 重复: %s", e.ID)
			}
			merged.Entries = append(merged.Entries, e)
			merged.byID[e.ID] = &merged.Entries[len(merged.Entries)-1]
		}
	}
	return merged, nil
}

// LoadCorpus 依次加载多卷读数文件并合并。
func LoadCorpus(paths ...string) (*ReadingsCorpus, error) {
	var corpora []*ReadingsCorpus
	for _, p := range paths {
		c, err := LoadReadingsFile(p)
		if err != nil {
			return nil, err
		}
		corpora = append(corpora, c)
	}
	return MergeCorpora(corpora...)
}

// Lookup 按 id 取一条读数（材料门第一步：在卷才可引用）。
func (c *ReadingsCorpus) Lookup(id string) (*ReadingEntry, bool) {
	if c == nil {
		return nil, false
	}
	e, ok := c.byID[id]
	return e, ok
}

func (c *ReadingsCorpus) index() error {
	c.byID = map[string]*ReadingEntry{}
	for i := range c.Entries {
		e := &c.Entries[i]
		if e.ID == "" {
			return fmt.Errorf("entries[%d].id 为空", i)
		}
		if _, dup := c.byID[e.ID]; dup {
			return fmt.Errorf("readings id 重复: %s", e.ID)
		}
		c.byID[e.ID] = e
	}
	return nil
}

var majorScaleOffsets = [7]int{0, 2, 4, 5, 7, 9, 11}

func (e *ReadingEntry) validate() error {
	if e.RhythmOnly && e.KeyNoteMIDI != nil {
		return fmt.Errorf("rhythm_only 材料不得带 key_note_midi（X 谱无音高）")
	}
	if !e.RhythmOnly && e.KeyNoteMIDI == nil {
		return fmt.Errorf("非 rhythm_only 材料缺 key_note_midi（音高换算依据，fail-closed）")
	}
	if len(e.Bars) == 0 {
		return fmt.Errorf("bars 为空")
	}
	seenBar := map[int]bool{}
	for i, bar := range e.Bars {
		if seenBar[bar.Index] {
			return fmt.Errorf("bars index 重复: %d", bar.Index)
		}
		seenBar[bar.Index] = true
		if bar.Beats.Rat.Sign() <= 0 {
			return fmt.Errorf("bars[%d].beats 须为正", i)
		}
		if bar.Meter == "" {
			return fmt.Errorf("bars[%d].meter 为空", i)
		}
		for k, n := range bar.Notes {
			if n.Degree < 1 || n.Degree > 7 {
				return fmt.Errorf("bars[%d].notes[%d].degree 越界（%d）", i, k, n.Degree)
			}
			if n.Octave < -2 || n.Octave > 2 {
				return fmt.Errorf("bars[%d].notes[%d].octave 越界（%d）", i, k, n.Octave)
			}
			switch n.Accidental {
			case "", "sharp", "flat":
			default:
				return fmt.Errorf("bars[%d].notes[%d].accidental 未知 %q（闭集: 空|sharp|flat）", i, k, n.Accidental)
			}
			if n.Dur.Rat.Sign() < 0 {
				return fmt.Errorf("bars[%d].notes[%d].dur 为负", i, k)
			}
		}
	}
	for _, tie := range e.Ties {
		if len(tie) != 2 {
			return fmt.Errorf("ties 须为二元对（got %v）", tie)
		}
		for _, idx := range tie {
			if idx < 0 || idx >= e.flatNoteCount() {
				return fmt.Errorf("ties 引用越界（note index %d，共 %d 音）", idx, e.flatNoteCount())
			}
		}
		a, _ := e.flatNote(tie[0])
		b, _ := e.flatNote(tie[1])
		if pa, pb := e.notePitch(a), e.notePitch(b); pa != pb {
			return fmt.Errorf("ties [%d,%d] 两端音高不一致（%d vs %d，延音线必须同音）", tie[0], tie[1], pa, pb)
		}
	}
	graceSet := map[int]bool{}
	for _, g := range e.GraceNotes {
		if g < 0 || g >= e.flatNoteCount() {
			return fmt.Errorf("grace_notes 引用越界（%d）", g)
		}
		graceSet[g] = true
	}
	for _, g := range e.GraceNotes {
		n, _ := e.flatNote(g)
		if n.Dur.Rat.Sign() != 0 {
			return fmt.Errorf("grace_notes[%d] dur 非 0（装饰音约定 dur=0）", g)
		}
	}
	_ = graceSet
	return nil
}

func (e *ReadingEntry) flatNoteCount() int {
	n := 0
	for _, bar := range e.Bars {
		n += len(bar.Notes)
	}
	return n
}

func (e *ReadingEntry) flatNote(idx int) (ReadingNote, bool) {
	k := idx
	for _, bar := range e.Bars {
		if k < len(bar.Notes) {
			return bar.Notes[k], true
		}
		k -= len(bar.Notes)
	}
	return ReadingNote{}, false
}

// notePitch 换算 MIDI 音高（key + 自然大调级位偏移 + 八度 + 变化音）。
func (e *ReadingEntry) notePitch(n ReadingNote) int {
	if e.KeyNoteMIDI == nil {
		return 0
	}
	p := *e.KeyNoteMIDI + majorScaleOffsets[n.Degree-1] + 12*n.Octave
	switch n.Accidental {
	case "sharp":
		p++
	case "flat":
		p--
	}
	return p
}

// NoteRef 是判定序列中的一个音（装饰音排除、延音线合并后）。
type NoteRef struct {
	Index      int // 0-based 原始序（含装饰音的序，ties 按此寻址）
	Pitch      int // MIDI；rhythm_only 材料恒 0
	Degree     int
	Octave     int
	Accidental string
	Onset      Beats
	Dur        Beats
	Grace      bool // 恒 false（装饰音不进序列；留位以便诊断输出）
}

// MergedSequence 返回判定序列：装饰音（dur=0）排除、延音线合并（取前音）、
// onset 升序（原序稳定）。Index 保持含装饰音的 0-based 原始序（ties 按此寻址）。
func (e *ReadingEntry) MergedSequence() ([]NoteRef, error) {
	var out []NoteRef
	flat := 0
	for _, bar := range e.Bars {
		for _, n := range bar.Notes {
			if n.Dur.Rat.Sign() == 0 { // 装饰音不进判定序列
				flat++
				continue
			}
			out = append(out, NoteRef{
				Index:      flat,
				Pitch:      e.notePitch(n),
				Degree:     n.Degree,
				Octave:     n.Octave,
				Accidental: n.Accidental,
				Onset:      n.Onset,
				Dur:        n.Dur,
			})
			flat++
		}
	}
	// 延音线合并：tie[j] 并入 tie[i]（校验已保证同音）；合并后时值 = 后音终点
	// 减前音起点（前音 Dur 单独用时值的判定规则只用在无 ties 的节奏材料上）。
	absorbed := map[int]bool{}
	for _, tie := range e.Ties {
		absorbed[tie[1]] = true
	}
	byFlat := map[int]int{}
	for k, ref := range out {
		byFlat[ref.Index] = k
	}
	for _, tie := range e.Ties {
		keep := out[byFlat[tie[0]]]
		gone, ok := e.flatNote(tie[1])
		if !ok {
			return nil, fmt.Errorf("ties [%d,%d] 后音不可解", tie[0], tie[1])
		}
		end := gone.Onset.Add(gone.Dur)
		keep.Dur = end.Sub(keep.Onset)
		out[byFlat[tie[0]]] = keep
	}
	merged := make([]NoteRef, 0, len(out))
	for _, ref := range out {
		if absorbed[ref.Index] {
			continue
		}
		merged = append(merged, ref)
	}
	sort.SliceStable(merged, func(i, j int) bool {
		return merged[i].Onset.Cmp(merged[j].Onset) < 0
	})
	return merged, nil
}

// SegmentWindow 返回小节闭区间 [firstBar,lastBar] 的拍窗 [start,end)。
//
// 小节窗起点取该小节内容的最早 onset（音符或休止），不是从 0 起的拍数累加：
// 读数约定时间原点=全曲第一个音的起点、其前的休止写负 onset——弱起小节的窗
// 是 [−前导休止, 0.5) 这类形态（如 pitch-large-leap/contour-wave 的弱起小节），
// 下一小节的窗自它自己的首内容起。全部 19 条在卷材料的小节都自小节线起有
// 内容（488 逐小节核验），本规则与数据一致；无内容小节 fail-closed。
func (e *ReadingEntry) SegmentWindow(firstBar, lastBar int) (start, end Beats, err error) {
	bars := append([]ReadingBar(nil), e.Bars...)
	sort.Slice(bars, func(i, j int) bool { return bars[i].Index < bars[j].Index })
	barStart := map[int]Beats{}
	for _, bar := range bars {
		if len(bar.Notes) == 0 && len(bar.Rests) == 0 {
			return Beats{}, Beats{}, fmt.Errorf("bars[%d] 无任何内容（小节窗无法定位，fail-closed）", bar.Index)
		}
		m := bar.Notes[0].Onset
		for _, n := range bar.Notes[1:] {
			if n.Onset.Cmp(m) < 0 {
				m = n.Onset
			}
		}
		for _, r := range bar.Rests {
			if r.Onset.Cmp(m) < 0 {
				m = r.Onset
			}
		}
		barStart[bar.Index] = m
	}
	first, ok := barStart[firstBar]
	if !ok {
		return Beats{}, Beats{}, fmt.Errorf("bars [%d,%d] 不在读数小节域内（%v）", firstBar, lastBar, barIndices(e))
	}
	end = first
	for _, bar := range bars {
		if bar.Index < firstBar || bar.Index > lastBar {
			continue
		}
		end = end.Add(bar.Beats)
	}
	return first, end, nil
}

func barIndices(e *ReadingEntry) []int {
	out := make([]int, 0, len(e.Bars))
	for _, b := range e.Bars {
		out = append(out, b.Index)
	}
	sort.Ints(out)
	return out
}

// SegmentNotes 返回小节闭区间内（onset ∈ [start,end)）的判定序列子集。
func (e *ReadingEntry) SegmentNotes(firstBar, lastBar int) ([]NoteRef, Beats, error) {
	start, end, err := e.SegmentWindow(firstBar, lastBar)
	if err != nil {
		return nil, Beats{}, err
	}
	seq, err := e.MergedSequence()
	if err != nil {
		return nil, Beats{}, err
	}
	var out []NoteRef
	for _, ref := range seq {
		if ref.Onset.Cmp(start) >= 0 && ref.Onset.Cmp(end) < 0 {
			out = append(out, ref)
		}
	}
	if len(out) == 0 {
		return nil, Beats{}, fmt.Errorf("bars [%d,%d] 窗口内没有判定音（材料片段为空，fail-closed）", firstBar, lastBar)
	}
	return out, start, nil
}
