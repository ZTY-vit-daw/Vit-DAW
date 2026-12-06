package lessonrender

// 562 LESSON-ANSWER-CLIP-RELOAD-1：AnswerTrackClips 读缝（内核 get_project_state
// → 答题轨 MIDI 片段行）。测试输入照真实键形状写——
//
//   内核 get_project_state 片段行真实键集合（VitApp/Source/Service/
//   CommandDispatcher.cpp:941-970，getProjectState 的 clip 行序列化）：
//   id, clip_state_revision, name, clip_type, start_seconds, end_seconds,
//   length_seconds, start_beat, end_beat, length_beats, offset_in_source_seconds,
//   asset_ref, asset_state, asset_job_id, warp_state, take_stack_id,
//   active_take_id, ghost_state（wave 轨另有 file_path/current_source_path/
//   playback_source_valid 与 fade 键）。拍键=start_beat/end_beat/length_beats；
//   片段主键=id（内核行无 clip_id 键）。
//
//   影子 ui/state 片段行真实键集合（2026-11-29 现场观测，562 卡面）只有秒无拍键：
//   active_take_id, asset_job_id, asset_ref, asset_state, clip_id,
//   clip_state_revision, clip_type, end_seconds, ghost_state, id, length_seconds,
//   name, offset_in_source_seconds, start_seconds, take_stack_id, track_id,
//   warp_state——影子链路喂不出拍，这正是 562 走内核读缝的原因；本文件不喂
//   任何带目标键的合成捷径形状。

import (
	"context"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// kernelClipRow 是一条内核真实键形状的片段行（map 形状与 CommandDispatcher
// getProjectState 的 clip 行逐键同集）。
func kernelClipRow(id, clipType, name string, startBeat, endBeat float64) map[string]any {
	return map[string]any{
		"id":                       id,
		"clip_state_revision":      7,
		"name":                     name,
		"clip_type":                clipType,
		"start_seconds":            0.0,
		"end_seconds":              5.45,
		"length_seconds":           5.45,
		"start_beat":               startBeat,
		"end_beat":                 endBeat,
		"length_beats":             endBeat - startBeat,
		"offset_in_source_seconds": 0.0,
		"asset_ref":                "",
		"asset_state":              "",
		"asset_job_id":             "",
		"warp_state":               "",
		"take_stack_id":            "",
		"active_take_id":           "",
		"ghost_state":              "",
	}
}

// fakeSendForTracks 以固定轨面应答 get_project_state（tracks 行键照 reader 解析
// 用的真实键：track_id/name/mute/track_type/clips）。
func fakeSendForTracks(tracks []any) SendFunc {
	return func(_ context.Context, cmd map[string]any) (map[string]any, error) {
		if cmd["cmd"] != "get_project_state" {
			return map[string]any{"status": "error", "message": "unexpected cmd"}, nil
		}
		return map[string]any{"status": "ok", "state": map[string]any{"tracks": tracks}}, nil
	}
}

func answerClipTarget() lessonrun.PresetTarget {
	return lessonrun.PresetTarget{ProjectPath: "fixture.vit", ProjectUUID: "uuid-562"}
}

func TestAnswerTrackClipsParseRealKernelRows(t *testing.T) {
	send := fakeSendForTracks([]any{map[string]any{
		"track_id":   "trk-answer-1",
		"name":       "答题一",
		"mute":       false,
		"track_type": "hybrid",
		"clips": []any{
			// 倒置序（8–16 在前）——解析保序，匹配侧（引擎）负责窗口过滤。
			kernelClipRow("clip-answer-2nd", "midi", "答题一 8–16 拍片段", 8, 16),
			kernelClipRow("clip-answer-1", "midi", "答题一 8 拍片段", 0, 8),
		},
	}})
	rows, err := NewAnswerTrackReader(send).AnswerTrackClips(answerClipTarget(), "答题一")
	if err != nil {
		t.Fatalf("AnswerTrackClips: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("应解析出 2 条 MIDI 片段行，got %+v", rows)
	}
	if rows[0].ID != "clip-answer-2nd" || rows[0].StartBeats != 8 || !rows[0].HasLength || rows[0].LengthBeats != 8 {
		t.Fatalf("row0 解析不符（真实键 id/start_beat/length_beats），got %+v", rows[0])
	}
	if rows[1].ID != "clip-answer-1" || rows[1].StartBeats != 0 || rows[1].TrackID != "trk-answer-1" {
		t.Fatalf("row1 解析不符（track_id 进行），got %+v", rows[1])
	}
}

func TestAnswerTrackClipsFiltersTrackAndType(t *testing.T) {
	send := fakeSendForTracks([]any{
		map[string]any{
			"track_id": "trk-other", "name": "旋律轨", "mute": false, "track_type": "hybrid",
			"clips": []any{kernelClipRow("clip-wrong-track", "midi", "别的轨", 0, 8)},
		},
		map[string]any{
			"track_id": "trk-answer-1", "name": "答题一", "mute": false, "track_type": "hybrid",
			"clips": []any{
				kernelClipRow("clip-wave", "wave", "音频片段", 0, 8), // 非 MIDI → 排除
				kernelClipRow("clip-mine", "midi", "答题片段", 0, 8),
			},
		},
	})
	rows, err := NewAnswerTrackReader(send).AnswerTrackClips(answerClipTarget(), "答题一")
	if err != nil {
		t.Fatalf("AnswerTrackClips: %v", err)
	}
	if len(rows) != 1 || rows[0].ID != "clip-mine" {
		t.Fatalf("应只返回答题一的 MIDI 行，got %+v", rows)
	}
}

func TestAnswerTrackClipsLengthFallsBackToEndBeat(t *testing.T) {
	row := kernelClipRow("clip-no-len", "midi", "旧行", 0, 8)
	delete(row, "length_beats") // 真实键族内的缺键形态（end_beat 仍在）
	send := fakeSendForTracks([]any{map[string]any{
		"track_id": "trk-answer-1", "name": "答题一", "mute": false, "track_type": "hybrid",
		"clips": []any{row},
	}})
	rows, err := NewAnswerTrackReader(send).AnswerTrackClips(answerClipTarget(), "答题一")
	if err != nil {
		t.Fatalf("AnswerTrackClips: %v", err)
	}
	if len(rows) != 1 || !rows[0].HasLength || rows[0].LengthBeats != 8 {
		t.Fatalf("缺 length_beats 应从 end_beat-start_beat 推（同为内核拍键），got %+v", rows)
	}

	row2 := kernelClipRow("clip-no-beats", "midi", "更旧行", 0, 8)
	delete(row2, "length_beats")
	delete(row2, "end_beat")
	delete(row2, "start_beat")
	send2 := fakeSendForTracks([]any{map[string]any{
		"track_id": "trk-answer-1", "name": "答题一", "mute": false, "track_type": "hybrid",
		"clips": []any{row2},
	}})
	rows2, err := NewAnswerTrackReader(send2).AnswerTrackClips(answerClipTarget(), "答题一")
	if err != nil {
		t.Fatalf("AnswerTrackClips: %v", err)
	}
	if len(rows2) != 1 || rows2[0].HasLength {
		t.Fatalf("无任何拍键行：HasLength=false（缺键=0 口径与 reader.go 一致），got %+v", rows2)
	}
}

func TestAnswerTrackClipsTrackMissingEmptySet(t *testing.T) {
	send := fakeSendForTracks([]any{map[string]any{
		"track_id": "trk-other", "name": "旋律轨", "mute": false, "track_type": "hybrid",
		"clips": []any{kernelClipRow("clip-x", "midi", "x", 0, 8)},
	}})
	rows, err := NewAnswerTrackReader(send).AnswerTrackClips(answerClipTarget(), "答题一")
	if err != nil {
		t.Fatalf("AnswerTrackClips: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("答题轨不存在=空集（引擎按 reason 披露），got %+v", rows)
	}
}
