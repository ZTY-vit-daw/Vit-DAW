package lessonrender

// KernelTrackNotesReader：lessonrun.TrackNotesReader 的内核真实现（527 D6
// 裁定本卡接线）。读法=内核命令面：get_project_state 解析轨/clip → 逐 MIDI
// clip get_midi_clip_notes → 拍域窗过滤。接线后同时解堵 E4 practice 提交的
// 生产读面（此前 server.go 装配段不注入=seam_not_configured）。
//
// 轴口径（诚实边界，代码即文档）：音符 start/length 是 clip 局部拍（内核
// midiNotesToVar 序列化 te::MidiList 拍域）。工程轴拍 = clip 起始拍
// （get_project_state clips[].start_beat，532 起披露）+ clip 局部拍；按下标
// 窗过滤前先回加 clip 起始拍。旧内核无 start_beat 键时按 0 处理（=既有
// 「作答 clip 恒建于拍 0」行为，fail-honest 不猜）。多 clip 叠加按音符合并
// （课堂答题轨=单 clip；多 clip 轴修正不做启发式猜测）。

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"vit-daw-agent/internal/lessonrun"
)

// 编译期断言：满足 511 答题轨权威读缝 + 562 答题片段行读缝。
var (
	_ lessonrun.TrackNotesReader = (*KernelTrackNotesReader)(nil)
	_ lessonrun.AnswerClipReader = (*KernelTrackNotesReader)(nil)
)

// KernelTrackNotesReader 是内核发送缝宿主的答题轨读缝。
type KernelTrackNotesReader struct {
	send SendFunc
}

// NewAnswerTrackReader 以内核发送缝构造读缝。
func NewAnswerTrackReader(send SendFunc) *KernelTrackNotesReader {
	return &KernelTrackNotesReader{send: send}
}

// kernelTrackState 是轨面只读视图（含 clips 与轨类型）。
type kernelTrackState struct {
	ID    string
	Name  string
	Muted bool
	// Type 是内核 getTrackKind 的轨类型（CommandDispatcher.cpp:833-844）：
	// AudioTrack="hybrid"；Arranger/Chord/Marker 等模板轨="track"。set_mute
	// 只接受音频轨——非 hybrid 轨在 mute 台账中跳过（真课堂工程带模板轨）。
	Type  string
	Clips []kernelClipState
}

type kernelClipState struct {
	ID       string
	ClipType string
	// StartBeat 是 clip 起始拍（工程轴；532 起内核 get_project_state 披露）。
	// 旧内核缺键=0（既有「clip 建于拍 0」口径）。
	StartBeat float64
	// 562：拍长（length_beats；缺失但 end_beat 在场=end−start，同内核拍键族）。
	// 两者皆缺=HasLength false（旧内核；匹配侧走「起点等窗」分支，不编拍长）。
	LengthBeats float64
	HasLength   bool
}

func (r *KernelTrackNotesReader) readTracks(ctx context.Context) ([]kernelTrackState, error) {
	return readKernelTracks(ctx, r.send)
}

// readKernelTracks 是包级轨面读取（读缝与渲染器共用：get_project_state →
// tracks 行 → clips 行）。
func readKernelTracks(ctx context.Context, send SendFunc) ([]kernelTrackState, error) {
	reply, err := sendCmd(ctx, send, map[string]any{"cmd": "get_project_state"}, "get_project_state")
	if err != nil {
		return nil, err
	}
	state := projectStateOf(reply)
	tracks := make([]kernelTrackState, 0, len(rowsOf(state["tracks"])))
	for _, row := range rowsOf(state["tracks"]) {
		t := kernelTrackState{
			ID:    firstString(row, "track_id", "id"),
			Name:  firstString(row, "track_name", "name"),
			Muted: firstBool(row, "mute", "muted", "is_muted"),
			Type:  firstString(row, "track_type", "type"),
		}
		for _, clip := range rowsOf(row["clips"]) {
			startBeat, _ := firstFloat(clip, "start_beat")
			// 562：拍长解析（真实键 length_beats；缺失但 end_beat 在场=end−start，
			// 同为内核拍键族——不是秒反推）。两者皆缺=HasLength false。
			length, hasLength := firstFloat(clip, "length_beats")
			if !hasLength {
				if endBeat, ok := firstFloat(clip, "end_beat"); ok {
					length = endBeat - startBeat
					hasLength = true
				}
			}
			t.Clips = append(t.Clips, kernelClipState{
				ID:          firstString(clip, "id", "clip_id"),
				ClipType:    strings.ToLower(firstString(clip, "clip_type", "type")),
				StartBeat:   startBeat,
				LengthBeats: length,
				HasLength:   hasLength,
			})
		}
		tracks = append(tracks, t)
	}
	return tracks, nil
}

// AnswerTrackClips 实现 lessonrun.AnswerClipReader（562）：按轨名返回该轨的
// MIDI 片段行（拍域；顺序=内核轨面序，窗口过滤在引擎侧）。轨不存在/无 MIDI
// clip=空集（引擎按 reason 披露，本缝不猜）。一次 get_project_state 读，无
// 逐 clip 命令（与 AnswerTrackNotes 的逐 clip 读音符不同——片段行就在轨面上）。
func (r *KernelTrackNotesReader) AnswerTrackClips(t lessonrun.PresetTarget, track string) ([]lessonrun.AnswerClipRow, error) {
	tracks, err := r.readTracks(context.Background())
	if err != nil {
		return nil, fmt.Errorf("answer clip read: %w", err)
	}
	rows := make([]lessonrun.AnswerClipRow, 0, 8)
	for i := range tracks {
		if tracks[i].Name != track {
			continue
		}
		for _, clip := range tracks[i].Clips {
			if !strings.Contains(clip.ClipType, "midi") || clip.ID == "" {
				continue
			}
			rows = append(rows, lessonrun.AnswerClipRow{
				ID:          clip.ID,
				TrackID:     tracks[i].ID,
				ClipType:    clip.ClipType,
				StartBeats:  clip.StartBeat,
				LengthBeats: clip.LengthBeats,
				HasLength:   clip.HasLength,
			})
		}
	}
	return rows, nil
}

// AnswerTrackNotes 实现 lessonrun.TrackNotesReader：返回窗口内音符（拍域、
// MIDI 音高），按 (start, pitch) 稳定排序；window[1]==0 视为开区间（End=0
// 语义=lessonrun.course.go JudgeWindow 注释同款）。轨不存在/无 MIDI clip=
// 空集（引擎按空源如实披露，本缝不猜）。
func (r *KernelTrackNotesReader) AnswerTrackNotes(t lessonrun.PresetTarget, track string, window [2]float64) ([]lessonrun.SnapNote, error) {
	ctx := context.Background()
	tracks, err := r.readTracks(ctx)
	if err != nil {
		return nil, fmt.Errorf("answer track read: %w", err)
	}
	var target *kernelTrackState
	for i := range tracks {
		if tracks[i].Name == track {
			target = &tracks[i]
			break
		}
	}
	if target == nil {
		return []lessonrun.SnapNote{}, nil
	}
	notes := make([]lessonrun.SnapNote, 0, 16)
	for _, clip := range target.Clips {
		if !strings.Contains(clip.ClipType, "midi") || clip.ID == "" {
			continue
		}
		reply, err := sendCmd(ctx, r.send, map[string]any{
			"cmd":                "get_midi_clip_notes",
			"track_id":           target.ID,
			"clip_id":            clip.ID,
			"command_timeout_ms": cmdTimeoutMsDefault,
		}, "get_midi_clip_notes")
		if err != nil {
			return nil, fmt.Errorf("answer track read (%s): %w", clip.ID, err)
		}
		for _, row := range rowsOf(reply["notes"]) {
			start, ok := firstFloat(row, "start", "start_beat", "start_beats", "b")
			if !ok {
				continue
			}
			length, ok := firstFloat(row, "length", "duration", "duration_beats", "length_beats")
			if !ok {
				continue
			}
			pitch, ok := firstFloat(row, "pitch", "p")
			if !ok {
				continue
			}
			// 工程轴 = clip 起始拍 + clip 局部拍（see 轴口径 above）。
			start += clip.StartBeat
			if window[1] > 0 && (start < window[0]-1e-9 || start >= window[1]-1e-9) {
				continue
			}
			notes = append(notes, lessonrun.SnapNote{Start: start, Duration: length, Pitch: int(pitch)})
		}
	}
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].Start != notes[j].Start {
			return notes[i].Start < notes[j].Start
		}
		return notes[i].Pitch < notes[j].Pitch
	})
	return notes, nil
}
