package lessonrun

// 562 LESSON-ANSWER-CLIP-RELOAD-1：实践步答题片段只读查询（GET
// /agent/lesson/answer_clip 的引擎侧）。现象：影子 ui/state 片段行只有秒、无拍键
// （真实键集合见 answer_clip_test.go 头注），560 的「按判定窗口在 ui/state 里挑
// 片段」在刷新/重进步后不可达。本查询走 TrackNotesReader 同族的内核读缝：引擎按
// 步的 AnswerTrack + JudgeWindow 从内核轨面（get_project_state clips 行，拍键
// 532 起披露）找本题片段，PracticeStep 进入时调一次；不碰 ui/state 3 秒轮询两次
// 的热路径，也无需按工程修订做缓存。560 的「新建后经回执直接绑定」语义不变。
//
// 只读红线：本查询零 mutation、零内核写；身份不做会话绑定校验（与 Snapshots
// 同族的只读口），step_id 必填（不做「当前步」猜测——调用方（PracticeStep）明确
// 知道自己在渲染哪一步）。

import (
	"math"
	"strings"
)

// AnswerClipRow 是答题片段行只读视图（lessonrender 从内核 get_project_state 的
// clips 行归一；真实键集合与解析口径见 answer_clip_test.go 头注）。
type AnswerClipRow struct {
	ID          string // 内核行键 id（无 clip_id 键）
	TrackID     string // 轨 id（get_project_state tracks 行 track_id）
	ClipType    string // midi / wave / …（strings.Contains 匹配 midi 与 reader.go 同口径）
	StartBeats  float64 // start_beat；旧内核缺键=0（与 reader.go 同口径，不猜）
	LengthBeats float64 // length_beats（或 end_beat-start_beat，同内核拍键族）；缺键=0
	HasLength   bool    // 拍长键是否在场（缺=false：窗口匹配走「起点等窗」分支）
}

// AnswerClipReader 是答题片段行只读读缝（与 TrackNotesReader 同族；生产实现=
// lessonrender.KernelTrackNotesReader，零栈测试注入 fake）。
type AnswerClipReader interface {
	AnswerTrackClips(t PresetTarget, track string) ([]AnswerClipRow, error)
}

// AnswerClipReceipt 是查询回执。found=false 时 Reason 必非空（fail-honest：
// 没找到就是没找到，调用方落回「新建片段」占位，不猜 clip）。
type AnswerClipReceipt struct {
	Envelope
	StepID      string     `json:"step_id"`
	AnswerTrack string     `json:"answer_track"`
	Window      [2]float64 `json:"window"`
	Found       bool       `json:"found"`
	ClipID      string     `json:"clip_id,omitempty"`
	TrackID     string     `json:"track_id,omitempty"`
	StartBeats  float64    `json:"start_beats,omitempty"`
	LengthBeats float64    `json:"length_beats,omitempty"`
	Reason      string     `json:"reason,omitempty"`
}

// SetClipReader 注入答题片段行读缝（server 装配段与 SetNotesReader 同点注入）。
func (e *Engine) SetClipReader(r AnswerClipReader) { e.clips = r }

// 窗口匹配容差（与 webui binding.ts clipForWindow 同族：1e-6）。
const answerClipWindowTol = 1e-6

// AnswerClip 处理 562 只读查询：按步（step_id 必填）取 AnswerTrack + JudgeWindow，
// 从读缝取该轨的 MIDI 片段行，按窗口匹配（与 webui clipForWindow 同口径）：
//   - 有拍长：「包含 w0」（start ≤ w0 < start+len）；
//   - 无拍长（旧内核行）：「起点等 w0」（|start−w0| ≤ 1e-6）；
//   - JudgeWindow End=0 开窗沿用同一 w0 锚（与判分口径一致）。
// 多个命中取轨面序首个（内核序）。窗口甄别在服务端——客户端拿 clip_id 即绑。
func (e *Engine) AnswerClip(projectPath, projectUUID, stepID string) (*AnswerClipReceipt, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if strings.TrimSpace(stepID) == "" {
		return nil, errf(ErrCodeInvalidInput, "answer clip query requires step_id (只读口不做当前步猜测)")
	}
	cs, ok := e.cfg.Step(stepID)
	if !ok {
		return nil, errf(ErrCodeStepNotFound, "step %q not in course", stepID)
	}
	switch cs.Kind {
	case KindPractice1Form, KindPractice2Technique, KindPractice3Reference:
	default:
		return nil, errf(ErrCodeInvalidInput, "answer clip query requires practice step (got %s)", cs.Kind)
	}
	if e.clips == nil {
		return nil, &Error{Code: ErrCodeSeamNotConfigured, Message: "answer clip reader not configured (答题片段读缝未注入；零栈测试注入 fake)"}
	}
	receipt := &AnswerClipReceipt{
		Envelope:    Envelope{OK: true},
		StepID:      cs.StepID,
		AnswerTrack: cs.AnswerTrack,
		Window:      cs.JudgeWindow,
	}
	rows, err := e.clips.AnswerTrackClips(PresetTarget{ProjectPath: projectPath, ProjectUUID: projectUUID}, cs.AnswerTrack)
	if err != nil {
		return nil, errf(ErrCodeInvalidInput, "answer clip read failed: %v", err)
	}
	w0 := cs.JudgeWindow[0]
	for _, row := range rows {
		if !strings.Contains(strings.ToLower(row.ClipType), "midi") || row.ID == "" {
			continue
		}
		matched := false
		if row.HasLength {
			matched = row.StartBeats-answerClipWindowTol <= w0 && w0 < row.StartBeats+row.LengthBeats-answerClipWindowTol
		} else {
			matched = math.Abs(row.StartBeats-w0) <= answerClipWindowTol
		}
		if !matched {
			continue
		}
		receipt.Found = true
		receipt.ClipID = row.ID
		receipt.TrackID = row.TrackID
		receipt.StartBeats = row.StartBeats
		receipt.LengthBeats = row.LengthBeats
		break
	}
	if !receipt.Found {
		receipt.Reason = "no_midi_clip_matching_window"
	}
	return receipt, nil
}
