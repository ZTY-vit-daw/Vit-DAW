package lessonrun

// 562 LESSON-ANSWER-CLIP-RELOAD-1：实践步答题片段只读查询（GET
// /agent/lesson/answer_clip 的引擎侧）。测试输入照真实键形状写——
//
//   内核 get_project_state 片段行真实键集合（VitApp/Source/Service/
//   CommandDispatcher.cpp:941-970）：id, clip_state_revision, name, clip_type,
//   start_seconds, end_seconds, length_seconds, start_beat, end_beat,
//   length_beats, offset_in_source_seconds, asset_ref, asset_state,
//   asset_job_id, warp_state, take_stack_id, active_take_id, ghost_state
//   （wave 轨另有 file_path/current_source_path/playback_source_valid 与 fade 键）。
//   拍键=start_beat/end_beat/length_beats；片段主键=id（内核行无 clip_id 键）。
//
//   影子 ui/state 片段行真实键集合（2026-11-29 现场观测，562 卡面）：active_take_id,
//   asset_job_id, asset_ref, asset_state, clip_id, clip_state_revision, clip_type,
//   end_seconds, ghost_state, id, length_seconds, name, offset_in_source_seconds,
//   start_seconds, take_stack_id, track_id, warp_state——只有秒、无拍键。
//
//   因此真实链路上 ui/state 的行不可能带拍键——窗口匹配只能走引擎读缝（本卡乙
//   方案）；本文件的行形状经 lessonrun.AnswerClipRow 归一，只允许来自上面两组
//   真实键的解析产物，不造第三种形状。

import (
	"errors"
	"strings"
	"testing"
)

// fakeClipReader 是 AnswerClipReader 的零栈假内核读缝。
type fakeClipReader struct {
	rows      []AnswerClipRow
	err       error
	calls     int
	lastTrack string
}

func (f *fakeClipReader) AnswerTrackClips(t PresetTarget, track string) ([]AnswerClipRow, error) {
	f.calls++
	f.lastTrack = track
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

// kernelShapedRows 是内核真实键形状归一后的片段行（8–16 段在前——与 560 现场
// 一致的倒置序，匹配必须与顺序无关）。
func kernelShapedRows() []AnswerClipRow {
	return []AnswerClipRow{
		{ID: "clip-answer-2nd", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 8, LengthBeats: 8, HasLength: true},
		{ID: "clip-answer-1", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 0, LengthBeats: 8, HasLength: true},
	}
}

func TestEngineAnswerClipFoundByWindow(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	path := t.TempDir() + "/proj.vit"
	fake := &fakeClipReader{rows: kernelShapedRows()}
	e.SetClipReader(fake)
	// p1（窗口 [0,8]）必须绑 0–8 段——与目录顺序无关（560 现象的引擎侧对偶）。
	receipt, err := e.AnswerClip(path, "uuid-answer-clip", "p1")
	if err != nil {
		t.Fatalf("AnswerClip(p1): %v", err)
	}
	if !receipt.OK || !receipt.Found {
		t.Fatalf("p1 应命中 0–8 段，got %+v", receipt)
	}
	if receipt.ClipID != "clip-answer-1" || receipt.TrackID != "trk-answer-1" {
		t.Fatalf("p1 应绑 clip-answer-1@trk-answer-1，got %s@%s", receipt.ClipID, receipt.TrackID)
	}
	if receipt.StartBeats != 0 || receipt.LengthBeats != 8 {
		t.Fatalf("拍位应 0+8，got %v+%v", receipt.StartBeats, receipt.LengthBeats)
	}
	if receipt.AnswerTrack != "答题一" || receipt.Window != [2]float64{0, 8} {
		t.Fatalf("回执应披露步的答题轨与窗口，got %+v", receipt)
	}
	// p2（窗口 [8,16]）绑 8–16 段。
	receipt2, err := e.AnswerClip(path, "uuid-answer-clip", "p2")
	if err != nil {
		t.Fatalf("AnswerClip(p2): %v", err)
	}
	if !receipt2.Found || receipt2.ClipID != "clip-answer-2nd" || receipt2.StartBeats != 8 {
		t.Fatalf("p2 应绑 clip-answer-2nd@8，got %+v", receipt2)
	}
	if fake.calls != 2 || fake.lastTrack != "答题一" {
		t.Fatalf("读缝应按步的答题轨调用，calls=%d lastTrack=%q", fake.calls, fake.lastTrack)
	}
}

func TestEngineAnswerClipNoMatchFailsHonest(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	// 只有 0–8 一段：p2（窗口 [8,16]）查不到 → found=false + reason（不猜不编）。
	e.SetClipReader(&fakeClipReader{rows: []AnswerClipRow{
		{ID: "clip-answer-1", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 0, LengthBeats: 8, HasLength: true},
	}})
	receipt, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "p2")
	if err != nil {
		t.Fatalf("AnswerClip(p2): %v", err)
	}
	if receipt.Found {
		t.Fatalf("窗口外不得命中，got %+v", receipt)
	}
	if receipt.Reason == "" {
		t.Fatalf("found=false 必须带 fail-honest reason，got %+v", receipt)
	}
	if receipt.ClipID != "" {
		t.Fatalf("未命中不得回填 clip_id，got %+v", receipt)
	}
}

func TestEngineAnswerClipOpenWindowAnchorsAtW0(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	// End=0 开窗（实践二形态）：w0=0 锚——起点 0 的片段命中。
	e.SetClipReader(&fakeClipReader{rows: []AnswerClipRow{
		{ID: "clip-at-0", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 0, LengthBeats: 8, HasLength: true},
	}})
	receipt, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "p1")
	if err != nil {
		t.Fatalf("AnswerClip: %v", err)
	}
	if !receipt.Found || receipt.ClipID != "clip-at-0" {
		t.Fatalf("开窗 w0=0 应命中起点 0 的片段，got %+v", receipt)
	}
}

func TestEngineAnswerClipNonMIDIAndMissingLengthExcluded(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	e.SetClipReader(&fakeClipReader{rows: []AnswerClipRow{
		{ID: "clip-audio", TrackID: "trk-answer-1", ClipType: "wave", StartBeats: 0, LengthBeats: 8, HasLength: true},
		// 旧内核行无拍长（HasLength=false）：起点等窗分支——起点 0 命中 p1。
		{ID: "clip-legacy", TrackID: "trk-answer-1", ClipType: "midi", StartBeats: 0, HasLength: false},
	}})
	receipt, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "p1")
	if err != nil {
		t.Fatalf("AnswerClip: %v", err)
	}
	if !receipt.Found || receipt.ClipID != "clip-legacy" {
		t.Fatalf("非 MIDI 行必须排除、无拍长行走起点等窗分支，got %+v", receipt)
	}
	if receipt.LengthBeats != 0 {
		t.Fatalf("无拍长行不得编造 length_beats，got %+v", receipt)
	}
}

func TestEngineAnswerClipSeamNotConfigured(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	_, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "p1")
	if err == nil {
		t.Fatal("读缝未注入必须报错（不假装查过）")
	}
	var le *Error
	if !errors.As(err, &le) || le.Code != ErrCodeSeamNotConfigured {
		t.Fatalf("应报 seam_not_configured，got %v", err)
	}
}

func TestEngineAnswerClipReaderFailureWrapped(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	e.SetClipReader(&fakeClipReader{err: errors.New("kernel unreachable")})
	_, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "p1")
	if err == nil || !strings.Contains(err.Error(), "kernel unreachable") {
		t.Fatalf("读缝失败应透传原因，got %v", err)
	}
}

func TestEngineAnswerClipNonPracticeStepRejected(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	e.SetClipReader(&fakeClipReader{rows: kernelShapedRows()})
	_, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "k1")
	if err == nil || !strings.Contains(err.Error(), "practice") {
		t.Fatalf("非实践步应拒绝（invalid_input 语义），got %v", err)
	}
}

func TestEngineAnswerClipEmptyStepIDRejected(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	e.SetClipReader(&fakeClipReader{rows: kernelShapedRows()})
	_, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "")
	if err == nil || !strings.Contains(err.Error(), "step_id") {
		t.Fatalf("step_id 缺失应拒绝（只读口不做当前步猜测），got %v", err)
	}
}

func TestEngineAnswerClipStepNotFound(t *testing.T) {
	e := NewEngine(Options{Course: answerWindowTestCourse()})
	e.SetClipReader(&fakeClipReader{rows: kernelShapedRows()})
	_, err := e.AnswerClip(t.TempDir()+"/proj.vit", "uuid-answer-clip", "nope")
	if err == nil {
		t.Fatal("未知步应报错")
	}
	var le *Error
	if !errors.As(err, &le) || le.Code != ErrCodeStepNotFound {
		t.Fatalf("应报 step_not_found，got %v", err)
	}
}
