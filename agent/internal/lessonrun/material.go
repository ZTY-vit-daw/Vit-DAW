package lessonrun

// E14 material_score（520 LESSON-PANEL-1 契约 §8-G1 additive，主管已批准）：
// 材料片段读数读回——只读、零内核 mutation（呈现面专用，与判定无关）。
//
// 权威序：notes 数组序=lessonbank SegmentNotes（MergedSequence：装饰音排除、
// 延音线合并、onset 升序）——与加载三验复算 click_ordinals（1 基）同源；
// 前端点选/高亮的「点击→序号」映射以本序为准（呈现面不得另造排序）。
// 单位：start/duration=拍（四分音符=1，全局时间原点）；window_start_beats=
// 窗口起点（onset 绝对值披露，前端扣除后渲染）。
// 拍号：窗口内各 bar 的 meter（"N/D"，缺 meter 按 Beats 取整=N、D=4）；
// 窗口内一致→单项 time_signature，跨 bar 变化→time_signatures 表（相对窗口
// 起点）。

import (
	"fmt"
	"strconv"
	"strings"

	"vit-daw-agent/internal/lessonbank"
)

// MaterialTimeSig 是拍号表项（start_beat 相对窗口起点；线格式同 487/486）。
type MaterialTimeSig struct {
	StartBeat   float64 `json:"start_beat"`
	Numerator   int     `json:"numerator"`
	Denominator int     `json:"denominator"`
}

// MaterialScoreNote 是 E14 回执的音符行（契约 §8-G1：start_beats/duration_beats
// 为拍域字段名）。与 SnapNote 分开：快照面（E11）用 start/duration，材料谱面
// 面用 start_beats/duration_beats——532 E-2 窗发现两处曾共用 SnapNote 导致前端
// 读 start_beats 全 NaN（谱例报「同刻 15 个音符」）。
type MaterialScoreNote struct {
	StartBeats    float64 `json:"start_beats"`
	DurationBeats float64 `json:"duration_beats"`
	Pitch         int     `json:"pitch"`
}

// MaterialScoreReceipt 是 E14 回执（契约 §8-G1 形状）。
type MaterialScoreReceipt struct {
	Envelope
	Ref              string              `json:"ref"`
	Bars             [2]int              `json:"bars"`
	Notes            []MaterialScoreNote `json:"notes"`
	WindowStartBeats float64             `json:"window_start_beats"`
	OrdinalBase      int                 `json:"ordinal_base"`
	TimeSignature    *MaterialTimeSig    `json:"time_signature,omitempty"`
	TimeSignatures   []MaterialTimeSig   `json:"time_signatures,omitempty"`
}

// MaterialNotesFunc 是材料读数缝：ref+小节闭区间 → 片段音符（SegmentNotes 序）、
// 窗口起点（拍）、拍号表。缺省实现=corpusPaths 语料查表（§Engine.MaterialScore）。
type MaterialNotesFunc func(ref string, firstBar, lastBar int) (notes []SnapNote, windowStartBeats float64, sigs []MaterialTimeSig, err error)

// MaterialScore 处理 E14：只读（engine 零工程写入面——A13 读写收敛纪律不变）。
func (e *Engine) MaterialScore(projectPath, projectUUID, ref string, firstBar, lastBar int) (*MaterialScoreReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := agentRoot(projectPath, projectUUID); err != nil {
		return nil, err
	}
	// 585 LESSON-MATERIAL-SCORE-BARS-1：课程文档/题库的小节窗是 0 基闭区间
	// （弱起小节 index=0，如 bars: [0,4]）；守卫从「1 基」放宽为「0 基」，
	// 其余行为不变（firstBar/lastBar 原样交 SegmentNotes，回执 Bars 回声）。
	if ref == "" || firstBar < 0 || lastBar < firstBar {
		return nil, errf(ErrCodeInvalidInput, "material_score requires ref and 0<=first_bar<=last_bar (got ref=%q bars=[%d,%d])", ref, firstBar, lastBar)
	}
	fn, err := e.materialNotesFunc()
	if err != nil {
		return nil, err
	}
	notes, windowStart, sigs, err := fn(ref, firstBar, lastBar)
	if err != nil {
		return nil, errf(ErrCodeInvalidInput, "material score read failed: %v", err)
	}
	if len(notes) == 0 {
		return nil, errf(ErrCodeInvalidInput, "material segment empty (bars [%d,%d] of %q)", firstBar, lastBar, ref)
	}
	scoreNotes := make([]MaterialScoreNote, 0, len(notes))
	for _, note := range notes {
		scoreNotes = append(scoreNotes, MaterialScoreNote{StartBeats: note.Start, DurationBeats: note.Duration, Pitch: note.Pitch})
	}
	receipt := &MaterialScoreReceipt{
		Envelope:         Envelope{OK: true},
		Ref:              ref,
		Bars:             [2]int{firstBar, lastBar},
		Notes:            scoreNotes,
		WindowStartBeats: windowStart,
		OrdinalBase:      1,
	}
	switch len(sigs) {
	case 1:
		single := sigs[0]
		single.StartBeat = 0
		receipt.TimeSignature = &single
	case 0:
		// 无 meter 信息：不伪造拍号（前端按缺省 4/4 渲染，属呈现面决定）。
	default:
		receipt.TimeSignatures = sigs
	}
	return receipt, nil
}

// materialNotesFunc 返回读数缝（注入优先；缺省=corpusPaths 语料查表，按引擎
// 懒建缓存——调用方持 e.mu，无需额外同步）。
func (e *Engine) materialNotesFunc() (MaterialNotesFunc, error) {
	if e.materialNotes != nil {
		return e.materialNotes, nil
	}
	if e.materialDefault != nil {
		return e.materialDefault, nil
	}
	if e.materialDefaultErr != nil {
		return nil, e.materialDefaultErr
	}
	if len(e.corpusPaths) == 0 {
		e.materialDefaultErr = &Error{Code: ErrCodeSeamNotConfigured, Message: "material notes not configured (corpus paths empty)"}
		return nil, e.materialDefaultErr
	}
	corpus, loadErr := lessonbank.LoadCorpus(e.corpusPaths...)
	if loadErr != nil {
		e.materialDefaultErr = &Error{Code: ErrCodeInvalidInput, Message: fmt.Sprintf("readings corpus load failed: %v", loadErr)}
		return nil, e.materialDefaultErr
	}
	e.materialDefault = corpusMaterialNotes(corpus)
	return e.materialDefault, nil
}

// corpusMaterialNotes 是语料查表实现（同一 *ReadingsCorpus 复用；Lookup 未命中
// 与窗口空都 fail-closed 报错，不静默）。
func corpusMaterialNotes(corpus *lessonbank.ReadingsCorpus) MaterialNotesFunc {
	return func(ref string, firstBar, lastBar int) ([]SnapNote, float64, []MaterialTimeSig, error) {
		entry, ok := corpus.Lookup(ref)
		if !ok {
			return nil, 0, nil, fmt.Errorf("unknown material ref %q (语料在卷才可引用)", ref)
		}
		notes, start, err := entry.SegmentNotes(firstBar, lastBar)
		if err != nil {
			return nil, 0, nil, err
		}
		out := make([]SnapNote, 0, len(notes))
		for _, note := range notes {
			out = append(out, SnapNote{Start: note.Onset.Float64(), Duration: note.Dur.Float64(), Pitch: note.Pitch})
		}
		return out, start.Float64(), materialTimeSigs(entry, firstBar, lastBar, start), nil
	}
}

// materialTimeSigs：窗口内逐 bar meter → 相对窗口起点的拍号表（meter 一致=单表项）。
// meter 缺失时按 bar.Beats 取整推断 N/4（读数权威是 meter 字段，这是降级口径）。
func materialTimeSigs(entry *lessonbank.ReadingEntry, firstBar, lastBar int, windowStart lessonbank.Beats) []MaterialTimeSig {
	sigs := make([]MaterialTimeSig, 0, 2)
	var lastNum, lastDen int
	barStart := windowStart
	for _, bar := range entry.Bars {
		if bar.Index < firstBar || bar.Index > lastBar {
			// 窗口外 bar 不产表项，但 barStart 只在窗口内累计——跳过时不动 barStart。
			continue
		}
		num, den := parseMeter(bar.Meter, bar.Beats)
		if len(sigs) == 0 || num != lastNum || den != lastDen {
			sigs = append(sigs, MaterialTimeSig{
				StartBeat:   barStart.Sub(windowStart).Float64(),
				Numerator:   num,
				Denominator: den,
			})
			lastNum, lastDen = num, den
		}
		barStart = barStart.Add(bar.Beats)
	}
	if len(sigs) == 1 {
		sigs[0].StartBeat = 0
	}
	return sigs
}

// parseMeter 解析 "N/D"；解析失败按 Beats 取整回退 N/4（fail-honest 降级，不猜分数拍号）。
func parseMeter(meter string, beats lessonbank.Beats) (int, int) {
	if meter != "" {
		parts := strings.SplitN(meter, "/", 2)
		if len(parts) == 2 {
			num, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			den, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err1 == nil && err2 == nil && num > 0 && den > 0 {
				return num, den
			}
		}
	}
	if n := beats.Floor(); n > 0 {
		return n, 4
	}
	return 4, 4
}
