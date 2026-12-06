package lessonbank

// 题库（vit.lesson_question_bank.v0）schema、加载三验与拒绝路径。
//
// 校验门形态仿 internal/edu/lesson_card.go：解析 fail-closed（yaml
// KnownFields）、拒绝原因聚合披露。三验（P4）：
//
//	[1] 材料门：材料引用必须在读数语料在卷（读数在卷即视为已登记）；小节窗
//	    必须落在该材料的小节域内且窗内非空。听核门状态（listen_gate）为本轮
//	    留位字段，不参与拦截（清单 P1 听核由人工腿另行收口）。
//	[2] 答案一致：程序按规则从音符数据算出的答案与备课时登记的答案一致
//	    （选择键 / 点选计数 / 点选音高身份）。程序不接收手写答案。
//	[3] 手法在卷：谱例确含该题考的手法（大跳 ≥1、级进存在、同音存在等）。
//
//	[5] 高亮门（521 additive，可选字段 highlight）：mode 闭集、材料须在本题
//	    引用内、窗不越界、逐音集合不越界且非空；click_answer_set 的复算集合
//	    候选不唯一即拒。无 highlight 字段=整窗 fallback（D1 冻结口径不变）。
//
// 规则注册表为闭集：每个规则的规范选项键集合固定（选项文本=备课内容，属
// D-4；键与语义的映射在程序侧，不在题库数据侧——P5 红线的另一半）。
// 521 additive 只增不改：新规则/新题型/可选字段，既有规则的键语义与复算
// 分支零变化（既有 28 题行为不变）。

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// BankSchemaVersion 是本校验门认知的题库 schema 版本。
const BankSchemaVersion = "vit.lesson_question_bank.v0"

// 题型闭集（清单 §2 末「题型」行；choice_text 为 521 additive——定稿
// 通用机制表「少数文字题」的装载面：无材料、无播放、无谱面的纯文字选择题）。
const (
	TypeChoiceListen      = "choice_listen"       // 选择题·听一段
	TypeChoiceListenPair  = "choice_listen_pair"  // 选择题·听辨两条（甲、乙）
	TypeChoiceScore       = "choice_score"        // 选择题·看谱（并排小节）
	TypeChoiceListenClick = "choice_listen_click" // 选择题·听且同时出节拍器拍点
	TypeScoreClick        = "score_click"         // 谱面点选
	TypeChoiceText        = "choice_text"         // 选择题·纯文字（521 additive；无材料术语题等）
)

// 高亮 mode 闭集（521 additive；口径=519 unit2-highlight-annex.yaml，D1 冻结）。
const (
	HighlightNoteOrdinals   = "note_ordinals"    // 逐音集合（1-based 题窗段内序）
	HighlightWindowBars     = "window_bars"      // 小节窗（集合=程序按窗计算全部判定音）
	HighlightClickAnswerSet = "click_answer_set" // 讲解对象=点选答案集合（程序复算）
	HighlightTeacherChoice  = "teacher_choice"   // 定稿未定死哪几音；透传 annex 建议默认
)

// 知识点闭集 s1..s11（清单 §3 S1–S11）。
var knowledgePoints = func() map[string]bool {
	m := map[string]bool{}
	for i := 1; i <= 11; i++ {
		m[fmt.Sprintf("s%d", i)] = true
	}
	return m
}()

var questionTypes = map[string]bool{
	TypeChoiceListen: true, TypeChoiceListenPair: true, TypeChoiceScore: true,
	TypeChoiceListenClick: true, TypeScoreClick: true,
	TypeChoiceText: true,
}

var highlightModes = map[string]bool{
	HighlightNoteOrdinals: true, HighlightWindowBars: true,
	HighlightClickAnswerSet: true, HighlightTeacherChoice: true,
}

// ruleDef 是一条判定规则的注册项。
type ruleDef struct {
	keys     []string // 规范选项键集合（nil=按材料数动态生成 A..）
	minMate  int      // 最少材料引用数
	maxMate  int      // 最多材料引用数（0=不限）
	isClick  bool     // 点选规则（registered_click）
	dynamicK bool     // 选项键按材料顺序生成（多候选识别规则）
}

var choiceRules = map[string]ruleDef{
	"first_notes_pitch_relation": {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	"step_motion_dominant":       {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	"uniform_bar_identification": {minMate: 2, maxMate: 3, dynamicK: true},
	"long_short_position":        {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	"long_short_pair_pick":       {minMate: 2, maxMate: 2, dynamicK: true},
	"syncopated_note_start_beat": {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	"range_within_fifth":         {keys: []string{"A", "B"}, minMate: 1, maxMate: 1},
	"large_leap_presence":        {keys: []string{"A", "B"}, minMate: 1, maxMate: 1},
	"leap_reversal_majority":     {keys: []string{"A", "B"}, minMate: 1, maxMate: 1},
	"direction_change_class":     {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	"flat_line_class":            {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1},
	// 521 additive（519 §C G1/G3/G4，只增不改）：
	"step_direction_dominant": {keys: []string{"A", "B", "C"}, minMate: 1, maxMate: 1}, // A=级进≥半全下行 B=级进≥半全上行 C=同音过半
	"leap_size_terminology":   {keys: []string{"A", "B"}, minMate: 0, maxMate: 0},      // 无材料术语题；键与语义映射在程序侧（恒 A）
	"large_leap_pair_pick":    {minMate: 2, maxMate: 2, dynamicK: true},                // 甲乙里「有大跳」（大跳 ≥2 处）的恰 1 条
}

var clickRules = map[string]ruleDef{
	"click_same_as_previous":    {minMate: 1, maxMate: 1, isClick: true},
	"click_large_leap_landings": {minMate: 1, maxMate: 1, isClick: true},
	"click_longest_note":        {minMate: 1, maxMate: 1, isClick: true},
	"click_extreme_pitch_notes": {minMate: 1, maxMate: 1, isClick: true},
	"click_most_frequent_pitch": {minMate: 1, maxMate: 1, isClick: true},
	// 521 additive（519 §C G2）：方向级进点选；params.direction=+1 上行 / -1 下行。
	"click_step_notes": {minMate: 1, maxMate: 1, isClick: true},
}

// ruleTechnique 描述每条规则对应手法的在卷判定（三验 [3]）。多数手法标记由
// 复算过程顺手写入 ctx；此处只读。
var ruleTechnique = map[string]func(ctx *computeCtx) (bool, string){
	"first_notes_pitch_relation": func(c *computeCtx) (bool, string) {
		n := c.ruleParams["count"]
		if n < 2 || len(c.segments[0].notes) < n {
			return false, fmt.Sprintf("开头音窗口 count=%d 不足（段内 %d 音）", n, len(c.segments[0].notes))
		}
		return true, ""
	},
	"step_motion_dominant": func(c *computeCtx) (bool, string) {
		if steps := c.stats.StepStrict + c.stats.PentatonicThird; steps >= 1 {
			return true, ""
		}
		return false, "谱例不含级进手法（级进 0 对）"
	},
	"uniform_bar_identification": func(c *computeCtx) (bool, string) { return c.techniquePresent, c.techniqueNote },
	"long_short_position":        func(c *computeCtx) (bool, string) { return c.techniquePresent, c.techniqueNote },
	"long_short_pair_pick":       func(c *computeCtx) (bool, string) { return c.techniquePresent, c.techniqueNote },
	"syncopated_note_start_beat": func(c *computeCtx) (bool, string) { return c.techniquePresent, c.techniqueNote },
	"range_within_fifth": func(c *computeCtx) (bool, string) {
		if c.stats.RangeSemitones > 0 && c.stats.RangeSemitones <= 7 {
			return true, ""
		}
		return false, fmt.Sprintf("音域 %d 半音不在五度以内", c.stats.RangeSemitones)
	},
	"large_leap_presence": func(c *computeCtx) (bool, string) {
		if c.stats.LargeLeap >= 1 {
			return true, ""
		}
		return false, "谱例不含大跳手法（大跳 0 对）"
	},
	"leap_reversal_majority": func(c *computeCtx) (bool, string) {
		if c.stats.LargeLeap >= 2 && c.stats.LargeLeapReversals >= 1 {
			return true, ""
		}
		return false, fmt.Sprintf("谱例不含大跳往复（大跳 %d 对、折回 %d 处）", c.stats.LargeLeap, c.stats.LargeLeapReversals)
	},
	"direction_change_class": func(c *computeCtx) (bool, string) {
		if c.stats.DirectionChanges >= 2 {
			return true, ""
		}
		return false, fmt.Sprintf("方向变化仅 %d 次（自由曲线手法要求 ≥2）", c.stats.DirectionChanges)
	},
	"flat_line_class": func(c *computeCtx) (bool, string) {
		if c.stats.Same >= 1 {
			return true, ""
		}
		return false, "谱例不含同音反复（平直线手法要求同音存在）"
	},
	"click_same_as_previous": func(c *computeCtx) (bool, string) {
		if c.stats.Same >= 1 {
			return true, ""
		}
		return false, "谱例不含同音反复（无可点选的同音）"
	},
	"click_large_leap_landings": func(c *computeCtx) (bool, string) {
		if c.stats.LargeLeap >= 1 {
			return true, ""
		}
		return false, "谱例不含大跳手法（无可点选的大跳落音）"
	},
	"click_longest_note": func(c *computeCtx) (bool, string) { return c.techniquePresent, c.techniqueNote },
	"click_extreme_pitch_notes": func(c *computeCtx) (bool, string) {
		return c.techniquePresent, c.techniqueNote
	},
	"click_most_frequent_pitch": func(c *computeCtx) (bool, string) {
		return c.techniquePresent, c.techniqueNote
	},
	// 521 additive：
	"step_direction_dominant": func(c *computeCtx) (bool, string) {
		if c.stats.StepStrict+c.stats.PentatonicThird >= 1 {
			return true, ""
		}
		return false, "谱例不含级进手法（级进 0 对，方向主导无据）"
	},
	"leap_size_terminology": func(*computeCtx) (bool, string) {
		return true, "" // 无谱例术语题：口径=教材定义，已在程序侧注册表定死
	},
	"large_leap_pair_pick": func(c *computeCtx) (bool, string) {
		return c.techniquePresent, c.techniqueNote
	},
	"click_step_notes": func(c *computeCtx) (bool, string) {
		return c.techniquePresent, c.techniqueNote
	},
}

// ---- 卡结构 ----

// QuestionBank 是题库的结构化形态。
type QuestionBank struct {
	SchemaVersion     string     `yaml:"schema_version"`
	BankID            string     `yaml:"bank_id"`
	Title             string     `yaml:"title"`
	DefaultListenGate string     `yaml:"default_listen_gate"` // 留位：听核门缺省态（本轮不拦截）
	Questions         []Question `yaml:"questions"`
}

// Question 是一道题。题目/选项/提示/等价题引用=备课登记内容（措辞属 D-4）；
// 答案登记值只用于与程序复算核对（三验 [2]）。Highlight 为 521 additive 可选
// 字段（Q5 老师高亮集合；无字段=整窗 fallback，D1 冻结口径不变）。
type Question struct {
	ID                 string            `yaml:"id"`
	KnowledgePoint     string            `yaml:"knowledge_point"`
	Type               string            `yaml:"type"`
	Prompt             string            `yaml:"prompt"`
	Options            map[string]string `yaml:"options"`
	Materials          []MaterialRef     `yaml:"materials"`
	Rule               RuleSpec          `yaml:"rule"`
	RegisteredAnswer   string            `yaml:"registered_answer"` // 选择题：选项键
	RegisteredClick    ClickAnswer       `yaml:"registered_click"`  // 点选题
	Hint               string            `yaml:"hint"`
	EquivalentQuestion string            `yaml:"equivalent_question"` // 等价题引用（本卷内 id）
	Highlight          *HighlightSpec    `yaml:"highlight,omitempty"`
}

// HighlightSpec 是 Q5 老师高亮集合的登记形态（521 additive；口径=519
// unit2-highlight-annex.yaml）。Ordinals 为 1-based 题窗段内序（与点选集合
// 同一寻址）；teacher_choice 的建议默认就登记在 Ordinals（annex
// suggested_default 平移），讲解对象随 Object 入卷。
type HighlightSpec struct {
	Mode     string `yaml:"mode"`
	Material string `yaml:"material"`
	Bars     [2]int `yaml:"bars"`
	Ordinals []int  `yaml:"ordinals,omitempty"` // note_ordinals / teacher_choice（建议默认）
	Object   string `yaml:"object,omitempty"`   // teacher_choice 讲解对象描述
}

// MaterialRef 是材料引用 + 片段区间（小节闭区间，读数小节 index）。
type MaterialRef struct {
	Ref        string `yaml:"ref"`
	Bars       [2]int `yaml:"bars"`
	ListenGate string `yaml:"listen_gate"` // 留位字段：本轮不拦截（P1 人工听核另行收口）
}

// RuleSpec 是判定规则引用（闭集注册表）。
type RuleSpec struct {
	Name   string         `yaml:"name"`
	Params map[string]int `yaml:"params"`
}

// ClickAnswer 是点选题的登记答案形态（计数 / 音高身份 / 最高最低音身份）。
type ClickAnswer struct {
	Count       *int `yaml:"count,omitempty"`
	PitchDegree int  `yaml:"pitch_degree,omitempty"` // click_most_frequent_pitch
	PitchOctave int  `yaml:"pitch_octave,omitempty"`
	MaxDegree   int  `yaml:"max_degree,omitempty"` // click_extreme_pitch_notes
	MaxOctave   int  `yaml:"max_octave,omitempty"`
	MinDegree   int  `yaml:"min_degree,omitempty"`
	MinOctave   int  `yaml:"min_octave,omitempty"`
}

// present 报告登记形态是否非空。
func (c ClickAnswer) present() bool {
	return c.Count != nil || c.PitchDegree != 0 || c.MaxDegree != 0 || c.MinDegree != 0
}

// ---- 加载三验 ----

// LoadedBank 是通过三验的题库（含逐题复算结果）。
type LoadedBank struct {
	Bank    *QuestionBank
	Corpus  *ReadingsCorpus
	Results []QuestionResult
	// WavAudio 是材料音频映射（ref → wav 绝对路径；530 由材料音频 manifest
	// 解析，装配侧经 ResolveWavManifestPath/LoadWavManifest 注入）。nil/缺键=
	// 载荷 audio_file_path 缺席（fail-honest：面板显示试听不可用）。
	WavAudio map[string]string
	// MaterialTempoBPM 是材料目录登记的 demo 速度表（ref → bpm；592 由
	// assets/catalog.yaml 解析，装配侧经 ResolveMaterialCatalogPath/
	// LoadMaterialTempos 注入）。nil/缺键=载荷 start_seconds/duration_seconds
	// 缺席（fail-honest：前端回退整条播放，不用假速度兜）。
	MaterialTempoBPM map[string]float64
	// MaterialMidi 是材料目录 MIDI 资产映射（ref → .mid 绝对路径；608 S4 由
	// LoadMaterialMIDI 解析，v1 ref 沿 superseded_by 链取现役条目）。nil/缺键=
	// 课程试听端点回退音频源；音频也无=fail-honest 404（不猜、不造源）。
	MaterialMidi map[string]string
}

// QuestionResult 是一道题的复算结果（ok=false 时 Reasons 披露原因）。
type QuestionResult struct {
	QuestionID     string
	KnowledgePoint string
	Type           string
	Rule           string
	ComputedChoice string // 选择题复算键（空=题不适定）
	ComputedClick  []int  // 点选题复算集合（1-based 段内序）
	TechniqueOK    bool   // 三验 [3]
	OK             bool   // 三验整体通过
	Reasons        []string
}

// PitchID 是音级身份（degree, octave）。
type PitchID struct {
	Degree int
	Octave int
}

type segmentNotes struct {
	notes       []NoteRef
	entry       *ReadingEntry
	ref         MaterialRef
	windowStart Beats
	windowEnd   Beats
}

type computeCtx struct {
	question         *Question
	corpus           *ReadingsCorpus
	segments         []segmentNotes
	stats            PairStats
	ruleParams       map[string]int
	techniquePresent bool
	techniqueNote    string
}

// ParseBank 解析题库字节流（零 IO；未知字段 fail-closed）。
func ParseBank(data []byte) (*QuestionBank, error) {
	var bank QuestionBank
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&bank); err != nil {
		return nil, fmt.Errorf("question bank parse: %w", err)
	}
	if bank.SchemaVersion != BankSchemaVersion {
		return nil, fmt.Errorf("question bank schema_version %q != %q（拒绝未知版本）", bank.SchemaVersion, BankSchemaVersion)
	}
	return &bank, nil
}

// LoadBankFile 从文件加载题库并执行三验。
func LoadBankFile(path string, corpus *ReadingsCorpus) (*LoadedBank, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("question bank read %s: %w", path, err)
	}
	return LoadBank(data, corpus)
}

// LoadBank 解析题库并执行结构校验 + 逐题三验（拒绝原因聚合披露）。
func LoadBank(data []byte, corpus *ReadingsCorpus) (*LoadedBank, error) {
	bank, err := ParseBank(data)
	if err != nil {
		return nil, err
	}
	loaded := &LoadedBank{Bank: bank, Corpus: corpus}
	var errs []string
	failf := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	// 结构校验。
	if strings.TrimSpace(bank.BankID) == "" {
		failf("bank_id 不能为空")
	}
	if len(bank.Questions) == 0 {
		failf("questions 不能为空")
	}
	ids := map[string]bool{}
	for i := range bank.Questions {
		q := &bank.Questions[i]
		if q.ID == "" {
			failf("questions[%d].id 为空", i)
			continue
		}
		if ids[q.ID] {
			failf("questions id 重复: %s", q.ID)
		}
		ids[q.ID] = true
	}
	for _, q := range bank.Questions {
		if q.EquivalentQuestion != "" && !ids[q.EquivalentQuestion] {
			failf("%s.equivalent_question 引用本卷不存在的题 %q（等价题选材属 D-4；跨卷引用需先入卷）", q.ID, q.EquivalentQuestion)
		}
	}

	// 逐题三验。
	for i := range bank.Questions {
		q := &bank.Questions[i]
		res := computeQuestion(q, corpus)
		loaded.Results = append(loaded.Results, res)
		for _, r := range res.Reasons {
			failf("%s: %s", q.ID, r)
		}
	}

	// [5] 高亮门（521 additive 可选字段）：全部题复算完成后统一核对——
	// click_answer_set 允许跨题引用同卷点选题的复算集合，须在结果齐备后解析。
	for i := range bank.Questions {
		q := &bank.Questions[i]
		if q.Highlight == nil {
			continue
		}
		if _, err := loaded.resolveHighlightSet(q); err != nil {
			failf("%s: %v", q.ID, err)
		}
	}

	if len(errs) > 0 {
		sort.Strings(errs)
		return loaded, fmt.Errorf("question bank rejected (%d 项):\n  - %s", len(errs), strings.Join(errs, "\n  - "))
	}
	return loaded, nil
}

// materialSegment 解析一个材料引用（三验 [1] 材料门）。
func materialSegment(corpus *ReadingsCorpus, ref MaterialRef) (segmentNotes, error) {
	var seg segmentNotes
	if ref.Ref == "" {
		return seg, fmt.Errorf("[1] 材料门：材料引用为空")
	}
	entry, ok := corpus.Lookup(ref.Ref)
	if !ok {
		return seg, fmt.Errorf("[1] 材料门：引用 %q 不在语料在卷（未登记的材料不启用）", ref.Ref)
	}
	if ref.Bars[0] > ref.Bars[1] {
		return seg, fmt.Errorf("[1] 材料门：bars [%d,%d] 逆序", ref.Bars[0], ref.Bars[1])
	}
	start, end, err := entry.SegmentWindow(ref.Bars[0], ref.Bars[1])
	if err != nil {
		return seg, fmt.Errorf("[1] 材料门：%v", err)
	}
	notes, _, err := entry.SegmentNotes(ref.Bars[0], ref.Bars[1])
	if err != nil {
		return seg, fmt.Errorf("[1] 材料门：%v", err)
	}
	return segmentNotes{notes: notes, entry: entry, ref: ref, windowStart: start, windowEnd: end}, nil
}

// barMeter 返回小节 index 处的拍号分子（"4/4"→4）。
func barMeter(entry *ReadingEntry, barIndex int) (int, error) {
	for _, bar := range entry.Bars {
		if bar.Index == barIndex {
			var num, den int
			if _, err := fmt.Sscanf(bar.Meter, "%d/%d", &num, &den); err != nil {
				return 0, fmt.Errorf("拍号 %q 无法解析", bar.Meter)
			}
			return num, nil
		}
	}
	return 0, fmt.Errorf("小节 %d 不在材料域内", barIndex)
}

// computeQuestion 对一道题执行三验并复算答案。
func computeQuestion(q *Question, corpus *ReadingsCorpus) QuestionResult {
	res := QuestionResult{QuestionID: q.ID, KnowledgePoint: q.KnowledgePoint, Type: q.Type, Rule: q.Rule.Name}
	fail := func(format string, args ...any) {
		res.Reasons = append(res.Reasons, fmt.Sprintf(format, args...))
	}
	def, isChoice := choiceRules[q.Rule.Name]
	if !isChoice {
		cdef, ok := clickRules[q.Rule.Name]
		if !ok {
			fail("[4] 规则 %q 不在闭集注册表（无法复算，拒绝不静默）", q.Rule.Name)
			return res
		}
		def = cdef
	}
	if !questionTypes[q.Type] {
		fail("[4] 题型 %q 不在闭集（清单 §2 题型行）", q.Type)
		return res
	}
	if def.isClick && q.Type != TypeScoreClick {
		fail("[4] 点选规则 %q 只用于 %s（got %s）", q.Rule.Name, TypeScoreClick, q.Type)
		return res
	}
	if !def.isClick && q.Type == TypeScoreClick {
		fail("[4] %s 题须用点选规则（got %s）", TypeScoreClick, q.Rule.Name)
		return res
	}
	// 521 additive 配对约束：纯文字题不挂谱例规则；无材料术语题只用于纯文字题。
	if q.Type == TypeChoiceText && def.minMate > 0 {
		fail("[4] %s 题不挂谱例（got 规则 %q，须材料 ≥%d）", TypeChoiceText, q.Rule.Name, def.minMate)
		return res
	}
	if q.Rule.Name == "leap_size_terminology" && q.Type != TypeChoiceText {
		fail("[4] 无材料术语规则 %q 只用于 %s 题（got %s）", q.Rule.Name, TypeChoiceText, q.Type)
		return res
	}
	if q.KnowledgePoint == "" || !knowledgePoints[q.KnowledgePoint] {
		fail("[4] knowledge_point %q 不在闭集 s1..s11", q.KnowledgePoint)
		return res
	}
	if len(q.Materials) < def.minMate || (def.maxMate > 0 && len(q.Materials) > def.maxMate) {
		fail("[4] 规则 %q 要求材料引用 %d..%d 条（got %d）", q.Rule.Name, def.minMate, def.maxMate, len(q.Materials))
		return res
	}
	wantKeys := def.keys
	if def.dynamicK {
		wantKeys = nil
		for k := 0; k < len(q.Materials); k++ {
			wantKeys = append(wantKeys, string(rune('A'+k)))
		}
	}
	gotKeys := make([]string, 0, len(q.Options))
	for k := range q.Options {
		gotKeys = append(gotKeys, k)
	}
	sort.Strings(gotKeys)
	wantSorted := append([]string(nil), wantKeys...)
	sort.Strings(wantSorted)
	if strings.Join(gotKeys, ",") != strings.Join(wantSorted, ",") {
		fail("[4] 选项键 %v 与规则 %q 规范键 %v 不一致（键与语义映射在程序侧，不在题库数据侧）", gotKeys, q.Rule.Name, wantSorted)
		return res
	}
	if def.isClick && !q.RegisteredClick.present() {
		fail("[2] 点选题缺 registered_click 登记答案")
		return res
	}
	if !def.isClick {
		if q.RegisteredAnswer == "" {
			fail("[2] 选择题缺 registered_answer 登记答案")
			return res
		}
		found := false
		for _, k := range wantKeys {
			if q.RegisteredAnswer == k {
				found = true
			}
		}
		if !found {
			fail("[2] registered_answer %q 不是选项键（%v）", q.RegisteredAnswer, wantKeys)
			return res
		}
	}

	// 三验 [1]：材料门（全部引用）。
	ctx := &computeCtx{question: q, corpus: corpus, ruleParams: q.Rule.Params}
	if ctx.ruleParams == nil {
		ctx.ruleParams = map[string]int{}
	}
	for _, ref := range q.Materials {
		seg, err := materialSegment(corpus, ref)
		if err != nil {
			fail("%v", err)
			return res
		}
		ctx.segments = append(ctx.segments, seg)
	}

	// 手法在卷（三验 [3]）与复算（三验 [2]）。
	if def.isClick {
		computeClick(q, ctx, &res)
	} else {
		computeChoice(q, ctx, &res)
	}
	techFn, ok := ruleTechnique[q.Rule.Name]
	if !ok {
		fail("[3] 规则 %q 缺手法在卷判定（注册表不完整）", q.Rule.Name)
		return res
	}
	techOK, techNote := techFn(ctx)
	res.TechniqueOK = techOK
	if !techOK {
		fail("[3] 手法在卷：%s", techNote)
	}
	res.OK = len(res.Reasons) == 0
	return res
}

// computeChoice 复算选择题答案（三验 [2]）。
func computeChoice(q *Question, ctx *computeCtx, res *QuestionResult) {
	switch q.Rule.Name {
	case "first_notes_pitch_relation":
		n := ctx.ruleParams["count"]
		if n < 2 || n > len(ctx.segments[0].notes) {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：开头音窗口 count=%d 越界（段内 %d 音）", n, len(ctx.segments[0].notes)))
			return
		}
		head := ctx.segments[0].notes[:n]
		uniform, rising, falling := true, true, true
		for k := 1; k < len(head); k++ {
			p := ClassifyPair(head[k-1], head[k])
			if p.Class != PairSame {
				uniform = false
			}
			if p.Dir != 1 {
				rising = false
			}
			if p.Dir != -1 {
				falling = false
			}
		}
		switch {
		case uniform:
			res.ComputedChoice = "B"
		case rising:
			res.ComputedChoice = "A"
		case falling:
			res.ComputedChoice = "C"
		default:
			res.Reasons = append(res.Reasons, "[2] 复算失败：开头音既非同高也非逐个升降（题不适定，fail-closed）")
		}
	case "step_motion_dominant":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		steps := s.StepStrict + s.PentatonicThird
		switch {
		case s.Same*2 > s.Pairs:
			res.ComputedChoice = "B"
		case s.LargeLeap*2 > s.Pairs:
			res.ComputedChoice = "C"
		case steps*2 > s.Pairs && s.DescendingSteps == 0 && s.AscendingSteps > 0:
			res.ComputedChoice = "A"
		default:
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：段内走法（同音 %d/级进 %d/大跳 %d/共 %d 对）不构成主导形态（题不适定，fail-closed）", s.Same, steps, s.LargeLeap, s.Pairs))
		}
	case "uniform_bar_identification":
		var hits []int
		for si, seg := range ctx.segments {
			if DurationsEqual(seg.notes) {
				hits = append(hits, si)
			}
		}
		if len(hits) != 1 {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：均分候选恰须 1 个（got %d，题不适定）", len(hits)))
			return
		}
		ctx.techniquePresent = true
		res.ComputedChoice = string(rune('A' + hits[0]))
	case "long_short_position":
		seg := ctx.segments[0]
		shape := LongShortShape(seg.notes)
		ctx.techniquePresent = shape != 0
		switch shape {
		case 1:
			res.ComputedChoice = "A"
		case -1:
			res.ComputedChoice = "B"
		default:
			res.ComputedChoice = "C"
		}
	case "long_short_pair_pick":
		var hits []int
		for si, seg := range ctx.segments {
			if LongShortShape(seg.notes) == -1 { // 短音在前、长音在后
				hits = append(hits, si)
			}
		}
		if len(hits) != 1 {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：短前长后候选恰须 1 个（got %d，题不适定）", len(hits)))
			return
		}
		ctx.techniquePresent = true
		res.ComputedChoice = string(rune('A' + hits[0]))
	case "syncopated_note_start_beat":
		seg := ctx.segments[0]
		if seg.ref.Bars[0] != seg.ref.Bars[1] {
			res.Reasons = append(res.Reasons, "[2] 复算失败：切分起拍规则只支持单小节片段")
			return
		}
		num, err := barMeter(seg.entry, seg.ref.Bars[0])
		if err != nil {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：%v", err))
			return
		}
		if num != 4 {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：切分起拍规则 v0 只登记 4/4（got %d/4）", num))
			return
		}
		ord, ok := LongestNoteOrdinal(seg.notes)
		if !ok {
			res.Reasons = append(res.Reasons, "[2] 复算失败：最长音不唯一（题不适定，fail-closed）")
			return
		}
		ctx.techniquePresent = HasSyncopation(seg.notes, seg.windowStart, []int{0, 2})
		if !ctx.techniquePresent {
			ctx.techniqueNote = "谱例不含切分手法（没有弱拍起、越过强拍的长音）"
		}
		inBar := seg.notes[ord-1].Onset.Sub(seg.windowStart)
		beat := inBar.Floor() + 1 // 1-based 起拍
		if beat < 1 || beat > 3 {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：拖长音起拍 %d 不在选项域 1..3", beat))
			return
		}
		res.ComputedChoice = string(rune('A' + beat - 1))
	case "range_within_fifth":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		if s.RangeSemitones <= 7 {
			res.ComputedChoice = "A"
		} else {
			res.ComputedChoice = "B"
		}
	case "large_leap_presence":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		if s.LargeLeap >= 1 {
			res.ComputedChoice = "A"
		} else {
			res.ComputedChoice = "B"
		}
	case "leap_reversal_majority":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		if s.LargeLeapWithNext == 0 {
			res.Reasons = append(res.Reasons, "[2] 复算失败：段内没有可判折回的大跳")
			return
		}
		if s.LargeLeapReversals*2 > s.LargeLeapWithNext {
			res.ComputedChoice = "A"
		} else {
			res.ComputedChoice = "B"
		}
	case "direction_change_class":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		switch {
		case s.DirectionChanges >= 2:
			res.ComputedChoice = "C"
		case s.DirectionChanges == 0 && s.DescendingSteps == 0 && (s.AscendingSteps > 0 || s.LargeLeap > 0):
			res.ComputedChoice = "A"
		case s.DirectionChanges == 0 && s.AscendingSteps == 0 && (s.DescendingSteps > 0 || s.LargeLeap > 0):
			res.ComputedChoice = "B"
		default:
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：方向变化 %d 次无对应选项（题不适定，fail-closed）", s.DirectionChanges))
		}
	case "flat_line_class":
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		steps := s.StepStrict + s.PentatonicThird
		switch {
		case s.Same*2 > s.Pairs:
			res.ComputedChoice = "A"
		case steps*2 > s.Pairs:
			res.ComputedChoice = "B"
		case s.LargeLeap*2 > s.Pairs:
			res.ComputedChoice = "C"
		default:
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：段内走法不构成主导形态（同音 %d/级进 %d/大跳 %d，共 %d 对）", s.Same, steps, s.LargeLeap, s.Pairs))
		}
	case "step_direction_dominant":
		// 521 additive（519 §C G1）：级进方向主导。同音过半→C；级进不少于半数
		// 且方向唯一→按方向出 A（全下行）/B（全上行）；否则题不适定 fail-closed。
		//（《小白菜》18 对=同音 5/级进 9 全下行：级进恰半数、上行 0。）
		_, s := ComputePairStats(ctx.segments[0].notes)
		ctx.stats = s
		steps := s.StepStrict + s.PentatonicThird
		switch {
		case s.Same*2 > s.Pairs:
			res.ComputedChoice = "C"
		case steps*2 >= s.Pairs && s.AscendingSteps == 0 && s.DescendingSteps > 0:
			res.ComputedChoice = "A"
		case steps*2 >= s.Pairs && s.DescendingSteps == 0 && s.AscendingSteps > 0:
			res.ComputedChoice = "B"
		default:
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：级进方向不唯一（同音 %d/级进 %d〔上行 %d+下行 %d〕/共 %d 对，题不适定，fail-closed）", s.Same, steps, s.AscendingSteps, s.DescendingSteps, s.Pairs))
		}
	case "leap_size_terminology":
		// 521 additive（519 §C G3）：无材料术语题。键与语义的映射在程序侧
		// （P5 的另一半）：教材口径「三度的跳进叫小跳，四度及以上叫大跳」对应
		// 规范键 A；登记答案必须与之逐字一致（D-4 只写选项文本）。
		res.ComputedChoice = "A"
	case "large_leap_pair_pick":
		// 521 additive（519 §C G4）：甲乙里哪一条「有大跳」。复算口径=大跳
		// ≥2 处（跌宕起伏式的大跳手法；单处五度边界跳进不构成「有大跳」，与
		// 定稿 S10 主用行「有一处五度跳进，不能出有没有跳得很远的音」同边际）。
		// 满足手法的候选恰须 1 个，否则题不适定。
		var hits []int
		for si, seg := range ctx.segments {
			_, s := ComputePairStats(seg.notes)
			if s.LargeLeap >= 2 {
				hits = append(hits, si)
			}
		}
		if len(hits) != 1 {
			ctx.techniquePresent = false
			ctx.techniqueNote = fmt.Sprintf("「有大跳」候选 %d 个（须恰 1 条大跳 ≥2 处）", len(hits))
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：「有大跳」的候选恰须 1 个（got %d，题不适定）", len(hits)))
			return
		}
		ctx.techniquePresent = true
		res.ComputedChoice = string(rune('A' + hits[0]))
	default:
		res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：规则 %q 无复算实现", q.Rule.Name))
		return
	}
	// 答案一致（三验 [2] 判定）。
	if res.ComputedChoice != "" && res.ComputedChoice != q.RegisteredAnswer {
		res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 答案不一致：程序复算 %s，备课登记 %s", res.ComputedChoice, q.RegisteredAnswer))
	}
}

// computeClick 复算点选题答案集合（三验 [2]）。
func computeClick(q *Question, ctx *computeCtx, res *QuestionResult) {
	seg := ctx.segments[0]
	_, s := ComputePairStats(seg.notes)
	ctx.stats = s
	var ordinals []int
	switch q.Rule.Name {
	case "click_same_as_previous":
		ordinals = SameAsPreviousOrdinals(seg.notes)
		if c := q.RegisteredClick.Count; c != nil && len(ordinals) != *c {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 点选计数不一致：程序复算 %d 处，备课登记 %d 处", len(ordinals), *c))
		}
	case "click_large_leap_landings":
		ordinals = LargeLeapLandingOrdinals(seg.notes)
		if c := q.RegisteredClick.Count; c != nil && len(ordinals) != *c {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 点选计数不一致：程序复算 %d 处，备课登记 %d 处", len(ordinals), *c))
		}
	case "click_longest_note":
		ord, ok := LongestNoteOrdinal(seg.notes)
		if !ok {
			res.Reasons = append(res.Reasons, "[2] 复算失败：最长音不唯一（题不适定，fail-closed）")
			return
		}
		ordinals = []int{ord}
		ctx.techniquePresent = true
		if c := q.RegisteredClick.Count; c != nil && len(ordinals) != *c {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 点选计数不一致：程序复算 %d 处，备课登记 %d 处", len(ordinals), *c))
		}
	case "click_extreme_pitch_notes":
		maxP, minP, maxOrd, minOrd, err := ExtremePitches(seg.notes)
		if err != nil {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：%v", err))
			return
		}
		ordinals = append(append([]int(nil), maxOrd...), minOrd...)
		sort.Ints(ordinals)
		ctx.techniquePresent = maxP > minP
		if !ctx.techniquePresent {
			ctx.techniqueNote = "最高音不高于最低音（题不适定）"
		}
		reg := q.RegisteredClick
		d, o, idOK := seg.entry.PitchIdentity(maxP)
		if !idOK {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：最高音 %d 无法还原音级身份", maxP))
			return
		}
		if reg.MaxDegree != 0 && (d != reg.MaxDegree || o != reg.MaxOctave) {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 最高音不一致：程序复算 degree %d octave %d，备课登记 degree %d octave %d", d, o, reg.MaxDegree, reg.MaxOctave))
		}
		d, o, idOK = seg.entry.PitchIdentity(minP)
		if !idOK {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：最低音 %d 无法还原音级身份", minP))
			return
		}
		if reg.MinDegree != 0 && (d != reg.MinDegree || o != reg.MinOctave) {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 最低音不一致：程序复算 degree %d octave %d，备课登记 degree %d octave %d", d, o, reg.MinDegree, reg.MinOctave))
		}
	case "click_most_frequent_pitch":
		pitch, count, ok := MostFrequentPitch(seg.notes)
		if !ok {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：出现最多的音不唯一（%d 处并列，题不适定）", count))
			return
		}
		ctx.techniquePresent = count >= 2
		if !ctx.techniquePresent {
			ctx.techniqueNote = "核心音只出现 1 次（不构成核心音手法）"
		}
		d, o, idOK := seg.entry.PitchIdentity(pitch)
		if !idOK {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：音高 %d 无法还原音级身份", pitch))
			return
		}
		for k, n := range seg.notes {
			if n.Pitch == pitch {
				ordinals = append(ordinals, k+1)
			}
		}
		reg := q.RegisteredClick
		if reg.PitchDegree != 0 && (d != reg.PitchDegree || o != reg.PitchOctave) {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 核心音不一致：程序复算 degree %d octave %d，备课登记 degree %d octave %d", d, o, reg.PitchDegree, reg.PitchOctave))
		}
		if reg.Count != nil && count != *reg.Count {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 核心音出现次数不一致：程序复算 %d 次，备课登记 %d 次", count, *reg.Count))
		}
	case "click_step_notes":
		// 521 additive（519 §C G2）：方向级进点选。点选集合=该方向级进对的
		// 后一个音（与大跳落音、同音反复同一寻址惯例）；五声三度按口径二计入。
		dir := ctx.ruleParams["direction"]
		if dir != 1 && dir != -1 {
			res.Reasons = append(res.Reasons, "[4] 规则 click_step_notes 须带参数 direction=1（上行）或 direction=-1（下行）")
			return
		}
		ordinals = StepLandingOrdinals(seg.notes, dir)
		ctx.techniquePresent = len(ordinals) >= 1
		if !ctx.techniquePresent {
			if dir > 0 {
				ctx.techniqueNote = "谱例不含上行级进（无可点选的上行级进音）"
			} else {
				ctx.techniqueNote = "谱例不含下行级进（无可点选的下行级进音）"
			}
		}
		if c := q.RegisteredClick.Count; c != nil && len(ordinals) != *c {
			res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 点选计数不一致：程序复算 %d 处，备课登记 %d 处", len(ordinals), *c))
		}
	default:
		res.Reasons = append(res.Reasons, fmt.Sprintf("[2] 复算失败：规则 %q 无复算实现", q.Rule.Name))
		return
	}
	res.ComputedClick = SortInts(ordinals)
}

// ---- 高亮集合解析（521 additive；[5] 高亮门与载荷构造共用同一实现）----

// sameInts 判断两个集合逐位一致（调用侧保证已升序）。
func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// clickAnswerSetFor 找同卷内「首材料引用与高亮登记一致」的 score_click 题，
// 返回其复算点选集合（本题自身是点选题时即本题）。集合为空或候选不唯一都
// fail-closed——显式空集无意义（整窗 fallback 由无 highlight 字段表达）。
func (l *LoadedBank) clickAnswerSetFor(h *HighlightSpec) ([]int, error) {
	var found []int
	for i := range l.Bank.Questions {
		qq := &l.Bank.Questions[i]
		if qq.Type != TypeScoreClick || len(qq.Materials) == 0 {
			continue
		}
		if qq.Materials[0].Ref != h.Material || qq.Materials[0].Bars != h.Bars {
			continue
		}
		for _, r := range l.Results {
			if r.QuestionID != qq.ID || !r.OK || len(r.ComputedClick) == 0 {
				continue
			}
			if len(found) > 0 && !sameInts(found, r.ComputedClick) {
				return nil, fmt.Errorf("[5] 高亮门：click_answer_set 复算集合候选不唯一（%s 与此前候选不同）", qq.ID)
			}
			found = r.ComputedClick
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("[5] 高亮门：click_answer_set 无可复算的点选集合（同卷须有材料+窗一致的点选题）")
	}
	return found, nil
}

// resolveHighlightSet 把题的可选高亮登记解析为题窗段内序集合（1-based、升序；
// 寻址基准=本题该材料的完整引用窗段，与点选集合同一寻址）。四种 mode：
//   - note_ordinals / teacher_choice：透传登记逐音集合（越界即拒）；
//   - window_bars：程序按登记小节窗计算窗内全部判定音（子窗如 s8 前两小节）；
//   - click_answer_set：同卷点选题的复算集合（跨题引用在全部题复算完后解析）。
func (l *LoadedBank) resolveHighlightSet(q *Question) ([]int, error) {
	h := q.Highlight
	if !highlightModes[h.Mode] {
		return nil, fmt.Errorf("[5] 高亮门：mode %q 不在闭集（note_ordinals|window_bars|click_answer_set|teacher_choice）", h.Mode)
	}
	matIdx := -1
	for i := range q.Materials {
		if q.Materials[i].Ref == h.Material {
			matIdx = i
			break
		}
	}
	if matIdx < 0 {
		return nil, fmt.Errorf("[5] 高亮门：材料 %q 不在本题材料引用里", h.Material)
	}
	ref := q.Materials[matIdx]
	if h.Bars[0] < ref.Bars[0] || h.Bars[1] > ref.Bars[1] {
		return nil, fmt.Errorf("[5] 高亮门：bars [%d,%d] 越出 %s 的引用窗 [%d,%d]", h.Bars[0], h.Bars[1], h.Material, ref.Bars[0], ref.Bars[1])
	}
	seg, err := materialSegment(l.Corpus, ref)
	if err != nil {
		return nil, fmt.Errorf("[5] 高亮门：%v", err)
	}
	switch h.Mode {
	case HighlightNoteOrdinals, HighlightTeacherChoice:
		if len(h.Ordinals) == 0 {
			return nil, fmt.Errorf("[5] 高亮门：%s 须带非空 ordinals", h.Mode)
		}
		for _, o := range h.Ordinals {
			if o < 1 || o > len(seg.notes) {
				return nil, fmt.Errorf("[5] 高亮门：ordinal %d 越界（%s [%d,%d] 段内 %d 音）", o, h.Material, h.Bars[0], h.Bars[1], len(seg.notes))
			}
		}
		return SortInts(h.Ordinals), nil
	case HighlightWindowBars:
		subStart, subEnd, err := seg.entry.SegmentWindow(h.Bars[0], h.Bars[1])
		if err != nil {
			return nil, fmt.Errorf("[5] 高亮门：%v", err)
		}
		var out []int
		for k, n := range seg.notes {
			if n.Onset.Cmp(subStart) >= 0 && n.Onset.Cmp(subEnd) < 0 {
				out = append(out, k+1)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("[5] 高亮门：窗 [%d,%d] 内没有判定音", h.Bars[0], h.Bars[1])
		}
		return out, nil
	case HighlightClickAnswerSet:
		if matIdx != 0 || h.Bars != ref.Bars {
			return nil, fmt.Errorf("[5] 高亮门：click_answer_set 的材料与窗须与本题首材料引用完全一致（点选寻址基准）")
		}
		return l.clickAnswerSetFor(h)
	}
	return nil, fmt.Errorf("[5] 高亮门：mode %q 未处理", h.Mode)
}
