package lessonbank

// 发题载荷（P5 红线面）：题目、选项、答案、高亮位置全部来自已过三验的题库
// 固定内容。LLM 的输出里出现不了它自己选的谱例、题型或答案——本文件是
// 发题载荷的唯一构造口：
//
//   - BuildPayload 只接受 (已校验题库, 题 id)，没有任何参数能注入谱例、题型
//     或答案；载荷里的 Answer/ClickOrdinals 是三验时程序复算的值。
//   - Grade 只接受学生作答（选项键或点选集合），判定只对照载荷内嵌的复算
//     答案；LLM 的「说法」文本在任何一层都不进入判定。

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PayloadMaterial 是载荷中的材料片段（播放/谱面展示寻址）。
type PayloadMaterial struct {
	Ref              string `json:"ref"`
	Bars             [2]int `json:"bars"`
	ListenGate       string `json:"listen_gate"`
	SegmentNoteCount int    `json:"segment_note_count"`
	// AudioFilePath 是材料 wav 绝对路径（530：材料音频 manifest 解析所得；
	// 试听控件经 /agent/lesson/audition/* 直传内核）。ref 无映射=字段缺席
	// （fail-honest：面板显示试听不可用，不冒充可听）。
	AudioFilePath string `json:"audio_file_path,omitempty"`
	// StartSeconds / DurationSeconds 是试听声明区间（秒；592 新增）：由该材料
	// 读数小节窗（SegmentWindow，0 基闭区间语义，与 material_score 同源）按
	// 材料目录登记的 demo_tempo_bpm 换算（seconds = beats*60/bpm）。缺 bpm/缺
	// 拍窗/起点为负（弱起窗在读数原点之前）→ 两字段缺席（omitempty；前端回退
	// 整条播放，不用假速度兜、不猜裁剪）。指针用于区分「0 秒起点」与缺席——
	// 第 1 小节起点 0 是合法值，不能被 omitempty 吞掉。
	StartSeconds    *float64 `json:"start_seconds,omitempty"`
	DurationSeconds *float64 `json:"duration_seconds,omitempty"`
	// Click 是本试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-AUDITION-1）：
	// 引擎按题目绑定的步计算（auditions[].click 有值用值，缺省继承节点
	// click_enabled）后填入；缺席=无步绑定/旧载荷 → 前端不显示 chip、不携带请求值。
	Click *bool `json:"click,omitempty"`
	// ClickLocked 披露本试听节拍器是否被节点 locks 锁定（FEAT-AUDITION-CLICK-
	// TOGGLE-1）：true=试听卡开关禁用、显示「本步固定」，运行期不得发 set_click。
	// 缺席=无步绑定/旧载荷（前端不显示开关）。
	ClickLocked *bool `json:"click_locked,omitempty"`
}

// QuestionPayload 是发给呈现/LLM 侧的固定题目载荷。
type QuestionPayload struct {
	QuestionID        string            `json:"question_id"`
	KnowledgePoint    string            `json:"knowledge_point"`
	Type              string            `json:"type"`
	Prompt            string            `json:"prompt"`
	Options           map[string]string `json:"options"` // 键→文本（固定内容）
	Materials         []PayloadMaterial `json:"materials"`
	Answer            string            `json:"answer"`         // 复算答案（选择题）
	ClickOrdinals     []int             `json:"click_ordinals"` // 复算点选集合（点选题）
	Hint              string            `json:"hint,omitempty"` // 第一次答错的登记提示（Q4）
	HighlightOrdinals []int             `json:"highlight_ordinals,omitempty"` // Q5 老师高亮集合（521 additive；无字段=整窗 fallback）
	PhraseOnly        bool              `json:"phrase_only"`                  // 恒 true：LLM 只回「说法」
}

// materialSegments 重取一道题的材料段（三验通过后确定性重算；材料门在
// LoadBank 已收口，此处失败说明语料在加载后被换过——fail-closed）。
func (l *LoadedBank) materialSegments(questionID string) []segmentNotes {
	var q *Question
	for i := range l.Bank.Questions {
		if l.Bank.Questions[i].ID == questionID {
			q = &l.Bank.Questions[i]
			break
		}
	}
	if q == nil {
		return nil
	}
	var out []segmentNotes
	for _, ref := range q.Materials {
		seg, err := materialSegment(l.Corpus, ref)
		if err != nil {
			return nil
		}
		out = append(out, seg)
	}
	return out
}

// auditionWindowSeconds 把材料片段的小节窗折算成内核试听请求的秒区间
// （592 LESSON-AUDITION-BARS-1）：
//
//	start    = windowStart.beats * 60 / demo_bpm
//	duration = (windowEnd-windowStart).beats * 60 / demo_bpm
//
// 速度取材料目录登记的 demo_tempo_bpm（LoadedBank.MaterialTempoBPM，来源
// assets/catalog.yaml；v1 ref 沿 superseded_by 链取现役条目登记值，见
// catalog.go）。以下情况两字段都缺席（fail-honest，不用假速度兜）：
//   - 无速度表 / 该 ref 无登记速度；
//   - 拍窗无法定位或窗口拍长为 0（SegmentWindow fail-closed）；
//   - 起点为负：弱起窗起点在读数原点之前（如 pitch-large-leap bars[0,4] 的
//     -0.5 拍），文件时间轴无法表达负秒——不猜裁剪，交前端回退整条播放。
func auditionWindowSeconds(tempos map[string]float64, seg segmentNotes) (startSeconds, durationSeconds *float64) {
	if len(tempos) == 0 {
		return nil, nil
	}
	bpm, ok := tempos[seg.ref.Ref]
	if !ok || !validMaterialTempo(bpm) {
		return nil, nil
	}
	beats := seg.windowEnd.Sub(seg.windowStart)
	if beats.Rat.Sign() <= 0 {
		return nil, nil
	}
	start := seg.windowStart.Float64() * 60.0 / bpm
	if start < 0 {
		return nil, nil
	}
	duration := beats.Float64() * 60.0 / bpm
	if duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
		return nil, nil
	}
	return &start, &duration
}

// BuildPayload 从已过三验的题库构造一道题的固定载荷（P5 唯一构造口）。
func BuildPayload(loaded *LoadedBank, questionID string) (*QuestionPayload, error) {
	if loaded == nil || loaded.Bank == nil {
		return nil, fmt.Errorf("载荷构造：题库未加载")
	}
	var q *Question
	for i := range loaded.Bank.Questions {
		if loaded.Bank.Questions[i].ID == questionID {
			q = &loaded.Bank.Questions[i]
			break
		}
	}
	if q == nil {
		return nil, fmt.Errorf("载荷构造：题 %q 不在题库", questionID)
	}
	var res *QuestionResult
	for i := range loaded.Results {
		if loaded.Results[i].QuestionID == questionID {
			res = &loaded.Results[i]
			break
		}
	}
	if res == nil || !res.OK {
		return nil, fmt.Errorf("载荷构造：题 %q 未通过加载三验（拒绝发题）", questionID)
	}
	payload := &QuestionPayload{
		QuestionID:     q.ID,
		KnowledgePoint: q.KnowledgePoint,
		Type:           q.Type,
		Prompt:         q.Prompt,
		Options:        make(map[string]string, len(q.Options)),
		Answer:         res.ComputedChoice,
		ClickOrdinals:  append([]int(nil), res.ComputedClick...),
		Hint:           q.Hint,
		PhraseOnly:     true,
	}
	for k, v := range q.Options {
		payload.Options[k] = v
	}
	for _, seg := range loaded.materialSegments(q.ID) {
		startSeconds, durationSeconds := auditionWindowSeconds(loaded.MaterialTempoBPM, seg)
		payload.Materials = append(payload.Materials, PayloadMaterial{
			Ref:              seg.ref.Ref,
			Bars:             seg.ref.Bars,
			ListenGate:       seg.ref.ListenGate,
			SegmentNoteCount: len(seg.notes),
			AudioFilePath:    loaded.WavAudio[seg.ref.Ref], // 530：无映射=空串→JSON 缺席
			StartSeconds:     startSeconds,                 // 592：无 bpm/负起点=缺席
			DurationSeconds:  durationSeconds,
		})
	}
	// 521 additive：高亮集合透传（载荷 [5] 门已核对过的登记/复算值；缺省=
	// 无 highlight 字段 → 载荷不出 highlight_ordinals，整窗 fallback 不变）。
	if q.Highlight != nil {
		set, err := loaded.resolveHighlightSet(q)
		if err != nil {
			return nil, fmt.Errorf("载荷构造：%v", err)
		}
		payload.HighlightOrdinals = set
	}
	sort.Ints(payload.ClickOrdinals)
	return payload, nil
}

// GradeSelection 是学生作答（选择题选项键 或 点选题点中的音集合）。
type GradeSelection struct {
	ChoiceKey     string
	ClickOrdinals []int
}

// GradeResult 是判定结果；Expected* 恒来自载荷内嵌的复算答案。
type GradeResult struct {
	Correct         bool
	ExpectedChoice  string
	ExpectedClick   []int
	IsClickQuestion bool
}

// Grade 判定一次作答。判定只对照载荷内嵌答案——LLM 回带的任何文本都不参与
// （P5：载荷面不存在注入点）。
func Grade(p *QuestionPayload, sel GradeSelection) GradeResult {
	result := GradeResult{
		ExpectedChoice:  p.Answer,
		ExpectedClick:   append([]int(nil), p.ClickOrdinals...),
		IsClickQuestion: p.Type == TypeScoreClick,
	}
	if result.IsClickQuestion {
		want := SortInts(p.ClickOrdinals)
		got := SortInts(sel.ClickOrdinals)
		result.Correct = len(want) == len(got)
		if result.Correct {
			for i := range want {
				if want[i] != got[i] {
					result.Correct = false
					break
				}
			}
		}
		return result
	}
	result.Correct = sel.ChoiceKey != "" && sel.ChoiceKey == p.Answer
	return result
}

// ---- 材料音频 manifest 缝（530 LESSON-TEACH-MATERIAL-1；沿 516 先例：env
// 显式值原样优先 + 仓库相对缺省锚定 + 存在性门控）----
//
// manifest 形状（coord/lesson-designs/music-creation-unit2/assets/wav/
// material-wav-manifest.json）：
//   { "materials": { "<ref>": { "file": "<相对本 manifest 目录>", "sha256":
//     "...", "duration_seconds": n, ...别名键含 alias_of... } } }
// ref 无键（如 rhythm-even 无渲染 wav）、或键指向的 wav 文件不在盘上 → 该 ref
// 无映射：载荷 audio_file_path 缺席，面板如实显示试听不可用。manifest 缺失/
// 不可解析 → 整表无映射（材料谱面呈现不受影响；音频为 additive 面）。

const (
	// WavManifestEnv 是材料音频 manifest 路径 env（516 同款纪律：显式值永远
	// 原样优先，不做猜测式改写）。
	WavManifestEnv = "VIT_LESSON_MATERIAL_WAV_MANIFEST"
	// wavManifestDefaultRel 是缺省锚（仓库根相对；516 缺省相对路径同型）。
	wavManifestDefaultRel = "coord/lesson-designs/music-creation-unit2/assets/wav/material-wav-manifest.json"
)

// WavManifestEntry 是 manifest 中一个 ref 的映射项（sha256/duration 为资产
// 生产期核对值，本缝只消费 file；运行时不逐枚哈希——30MB 材料哈希属资产腿
// 职责，见 530 交叉核对工件）。
type WavManifestEntry struct {
	File            string  `json:"file"`
	SHA256          string  `json:"sha256,omitempty"`
	DurationSeconds float64 `json:"duration_seconds,omitempty"`
	AliasOf         string  `json:"alias_of,omitempty"`
}

// ResolveWavManifestPath 解析 manifest 路径：env 显式值原样优先（存在与否
// 由 LoadWavManifest 报错披露）；未设/空 → 仓库相对缺省锚定（从 cwd 与可
// 执行目录向上回溯，首个存在的常规文件胜出）；全部不存在 → ""（调用侧
// 维持无映射语义，零行为变化——516 存在性门控同款）。
func ResolveWavManifestPath() string {
	if v := strings.TrimSpace(os.Getenv(WavManifestEnv)); v != "" {
		return v
	}
	return defaultWavManifestPath()
}

func defaultWavManifestPath() string {
	var anchors []string
	if wd, err := os.Getwd(); err == nil && wd != "" {
		anchors = append(anchors, wd)
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		anchors = append(anchors, filepath.Dir(exe))
	}
	for _, anchor := range anchors {
		for dir := anchor; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, wavManifestDefaultRel)
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				return candidate
			}
			if parent := filepath.Dir(dir); parent == dir {
				break
			}
		}
	}
	return ""
}

// LoadWavManifest 解析材料音频 manifest → ref→wav 绝对路径表。file 相对
// manifest 目录解析；指向文件不在盘上 → 该键丢弃（fail-honest，不冒充可
// 听）；manifest 读失败/不可解析 → 错误返回（装配侧降级为无映射，不阻断
// 材料谱面呈现）。
func LoadWavManifest(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("material wav manifest read: %w", err)
	}
	var manifest struct {
		Materials map[string]WavManifestEntry `json:"materials"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("material wav manifest unmarshal: %w", err)
	}
	dir := filepath.Dir(path)
	table := make(map[string]string, len(manifest.Materials))
	for ref, entry := range manifest.Materials {
		if strings.TrimSpace(entry.File) == "" {
			continue
		}
		candidate := filepath.Join(dir, entry.File)
		if info, err := os.Stat(candidate); err != nil || !info.Mode().IsRegular() {
			continue // 键在、文件不在：丢弃该映射（面板试听不可用如实显形）
		}
		table[ref] = candidate
	}
	return table, nil
}
