package lessonpreset

// FIX-PRACTICE2-SEED-1：答题轨自动预置（A-5 预置脚本的 additive 扩展）。
//
// 形态（契约 §4.3 预置缝之外新增 AnswerSeeder，见 lessonrun.engine.go）：
//
//	SeedAnswerClip → get_project_state（轨/clip 面只读）
//	                → 预置区无覆盖片段：insert_midi_clip（time_unit=beats，
//	                  start_beats=区起、length_beats=区长）建空片段
//	                → 已有覆盖片段：复用（不重复建片段；片段已有音符=skipped）
//	                → add_midi_notes（time_unit=beats；核心命令面约定 note.start 是
//	                  **片段内相对拍**，见 MidiService::clipLocalNoteGeometryToBeats）
//	                → 回读核对 added_count == len(notes)（不假装写成）
//
// 两条 501 真栈教训（d755adbb / 452）：
//   - time_unit 必须显式 "beats"：内核 parseTimeUnit 对缺席一律按 seconds 解析，
//     *键名* start_beats/length_beats 只是取值别名、不携带单位语义；
//   - insert_midi_clip 无 clip 命名参数（452 勘察），clip_alias 只作回执/诊断的
//     作业身份，不向内核传不存在的入参。
//
// 幂等语义（与 lessonrun 引擎侧「整轨空才预置」双层保护）：
//   - 重复进题：引擎先读轨内音符，非空即跳过，本层不会被调用；
//   - 并发/竞态：本层按「覆盖片段的已有音符」再判一次，已有音符=skipped 不重复写；
//   - 预置区被其它片段部分覆盖=拒绝（不猜落点、不叠片段）。

import (
	"context"
	"fmt"
	"strings"

	"vit-daw-agent/internal/lessonrun"
)

// 预置区比较容差（拍；浮点拍键的边界容差，不改变语义）。
const seedBeatTolerance = 1e-6

// seedNoteVelocity 是预置音符固定力度（与 score_draft_promote 的缺省 100 同口径：
// 预置是参照内容不是学生力度表演）。
const seedNoteVelocity = 100

// SeedAnswerClip 实现 lessonrun.AnswerSeeder：把 notes 写进 answerTrack 的预置区
// window（拍；工程时间轴）。answerTrack=答题轨显示名（闭集名，A1 已建轨）。
func (r *RunPresetRunner) SeedAnswerClip(
	t lessonrun.PresetTarget,
	answerTrack string,
	seed lessonrun.AnswerSeedSpec,
	window [2]float64,
	notes []lessonrun.SnapNote,
) (lessonrun.AnswerSeedReceipt, error) {
	return (&kernelPresetRunner{send: r.send}).SeedAnswerClip(t, answerTrack, seed, window, notes)
}

// SeedAnswerClip 实现 lessonrun.AnswerSeeder：把 notes 写进 answerTrack 的预置区
// window（拍；工程时间轴）。answerTrack=答题轨显示名（闭集名，A1 已建轨）。
func (r *kernelPresetRunner) SeedAnswerClip(
	_ lessonrun.PresetTarget,
	answerTrack string,
	seed lessonrun.AnswerSeedSpec,
	window [2]float64,
	notes []lessonrun.SnapNote,
) (lessonrun.AnswerSeedReceipt, error) {
	receipt := lessonrun.AnswerSeedReceipt{
		Track:     answerTrack,
		ClipAlias: seed.ClipAlias,
		Window:    window,
	}
	// ---- 入口 fail-closed（零命令下发）----
	if strings.TrimSpace(answerTrack) == "" {
		return receipt, fmt.Errorf("lessonpreset: answer seed requires an answer track name")
	}
	if !(window[1] > window[0]) || window[0] < 0 {
		return receipt, fmt.Errorf("lessonpreset: answer seed window requires 0 <= start < end (got [%v, %v])", window[0], window[1])
	}
	if len(notes) == 0 {
		return receipt, fmt.Errorf("lessonpreset: answer seed refuses to write an empty note set")
	}
	for _, note := range notes {
		if note.Start < window[0]-seedBeatTolerance || note.Start+note.Duration > window[1]+seedBeatTolerance {
			return receipt, fmt.Errorf(
				"lessonpreset: answer seed note (start=%v duration=%v) outside window [%v, %v] (不裁剪不猜)",
				note.Start, note.Duration, window[0], window[1])
		}
		if note.Duration <= 0 {
			return receipt, fmt.Errorf("lessonpreset: answer seed note duration must be > 0 (got %v)", note.Duration)
		}
	}

	ctx := context.Background()
	tracks, clipsByTrack, err := r.readTracksAndClips(ctx)
	if err != nil {
		return receipt, err
	}
	trackID, found := "", false
	for i := range tracks {
		if tracks[i].Name == answerTrack {
			trackID, found = tracks[i].ID, true
			break
		}
	}
	if !found {
		return receipt, fmt.Errorf("lessonpreset: answer seed track %q not found (run PresetAnswerArea first)", answerTrack)
	}

	// ---- 预置区片段判定：覆盖=复用；部分重叠=拒绝；无=新建 ----
	coveringClipID, coveringStart := "", 0.0
	for _, clip := range clipsByTrack[trackID] {
		if clip.ID == "" {
			continue
		}
		isMIDI := strings.Contains(clip.ClipType, "midi")
		if !clip.HasLength {
			// 拍长不可读：起点落在区内视为覆盖（旧内核口径），否则跳过（不猜重叠）。
			if clip.StartBeat >= window[0]-seedBeatTolerance && clip.StartBeat < window[1]-seedBeatTolerance {
				if !isMIDI {
					return receipt, fmt.Errorf(
						"lessonpreset: answer seed region [%v,%v] is covered by non-MIDI clip %s (type=%q) on track %q（不猜落点）",
						window[0], window[1], clip.ID, clip.ClipType, answerTrack)
				}
				if coveringClipID == "" {
					coveringClipID, coveringStart = clip.ID, clip.StartBeat
				}
			}
			continue
		}
		clipEnd := clip.StartBeat + clip.LengthBeats
		covers := clip.StartBeat <= window[0]+seedBeatTolerance && clipEnd >= window[1]-seedBeatTolerance
		overlaps := clip.StartBeat < window[1]-seedBeatTolerance && clipEnd > window[0]+seedBeatTolerance
		switch {
		case covers:
			if !isMIDI {
				return receipt, fmt.Errorf(
					"lessonpreset: answer seed region [%v,%v] is covered by non-MIDI clip %s (type=%q) on track %q（不猜落点）",
					window[0], window[1], clip.ID, clip.ClipType, answerTrack)
			}
			if coveringClipID == "" {
				coveringClipID, coveringStart = clip.ID, clip.StartBeat
			}
		case overlaps:
			return receipt, fmt.Errorf(
				"lessonpreset: answer seed region [%v,%v] partially overlapped by clip %s [%v,%v] on track %q（不猜落点、不叠片段）",
				window[0], window[1], clip.ID, clip.StartBeat, clipEnd, answerTrack)
		}
	}

	var commands []string
	clipID := coveringClipID
	if clipID != "" {
		// 幂等：覆盖片段已有音符=skipped（不重复写）。
		existing, readErr := r.clipNoteCount(ctx, trackID, clipID)
		if readErr != nil {
			return receipt, readErr
		}
		if existing > 0 {
			receipt.Skipped = true
			receipt.Reason = fmt.Sprintf("预置区片段 %s 已有 %d 个音符（不覆盖、不重复）", clipID, existing)
			receipt.ClipID = clipID
			receipt.NoteCount = existing
			return receipt, nil
		}
	} else {
		insertReply, insertErr := r.sendCmd(ctx, map[string]any{
			"cmd":              "insert_midi_clip",
			"track_id":         trackID,
			"time_unit":        "beats",
			"start_beats":      window[0],
			"length_beats":     window[1] - window[0],
			"source_file_kind": "midi",
		}, "insert_midi_clip")
		if insertErr != nil {
			return receipt, insertErr
		}
		clipID = firstString(insertReply, "clip_id", "new_clip_id", "created_clip_id")
		if clipID == "" {
			return receipt, fmt.Errorf("lessonpreset: insert_midi_clip reply carries no clip id（无法写音符/回读）")
		}
		coveringStart = window[0]
		commands = append(commands, "insert_midi_clip")
	}

	// ---- add_midi_notes：note.start 是片段内相对拍 ----
	payload := make([]any, 0, len(notes))
	for _, note := range notes {
		relativeStart := note.Start - coveringStart
		if relativeStart < -seedBeatTolerance {
			return receipt, fmt.Errorf(
				"lessonpreset: answer seed note start %v precedes clip start %v（片段内相对拍为负；不猜）",
				note.Start, coveringStart)
		}
		if relativeStart < 0 {
			relativeStart = 0
		}
		payload = append(payload, map[string]any{
			"pitch":    note.Pitch,
			"start":    relativeStart,
			"length":   note.Duration,
			"velocity": seedNoteVelocity,
		})
	}
	addReply, addErr := r.sendCmd(ctx, map[string]any{
		"cmd":       "add_midi_notes",
		"track_id":  trackID,
		"clip_id":   clipID,
		"time_unit": "beats",
		"notes":     payload,
	}, "add_midi_notes")
	if addErr != nil {
		return receipt, addErr
	}
	commands = append(commands, "add_midi_notes")
	added, hasAdded := presetFirstFloat(addReply, "added_count", "inserted_count")
	if !hasAdded || int(added) != len(notes) {
		return receipt, fmt.Errorf(
			"lessonpreset: add_midi_notes wrote %v notes, want %d（回读不符，不假装写成）", addReply["added_count"], len(notes))
	}

	receipt.Seeded = true
	receipt.ClipID = clipID
	receipt.NoteCount = len(notes)
	receipt.Commands = commands
	return receipt, nil
}

// clipNoteCount 只读读回片段音符数（幂等判定/回执用；notes 行在 reply.notes）。
func (r *kernelPresetRunner) clipNoteCount(ctx context.Context, trackID, clipID string) (int, error) {
	reply, err := r.sendCmd(ctx, map[string]any{
		"cmd":     "get_midi_clip_notes",
		"track_id": trackID,
		"clip_id": clipID,
	}, "get_midi_clip_notes")
	if err != nil {
		return 0, err
	}
	if count, ok := presetFirstFloat(reply, "note_count", "count"); ok {
		return int(count), nil
	}
	return len(rowsOf(reply["notes"])), nil
}

// ---- 轨/clip 面读取（本文件内自足；不与 preset.go 的 readTracks 重复读状态）----

type seedClipRow struct {
	ID          string
	ClipType    string
	StartBeat   float64
	LengthBeats float64
	HasLength   bool
}

type seedTrackRow struct {
	ID   string
	Name string
}

func (r *kernelPresetRunner) readTracksAndClips(ctx context.Context) ([]seedTrackRow, map[string][]seedClipRow, error) {
	reply, err := r.sendCmd(ctx, map[string]any{"cmd": "get_project_state"}, "get_project_state")
	if err != nil {
		return nil, nil, err
	}
	var state map[string]any
	if m, ok := reply["state"].(map[string]any); ok {
		state = m
	} else {
		state = reply
	}
	tracks := make([]seedTrackRow, 0, len(rowsOf(state["tracks"])))
	clipsByTrack := map[string][]seedClipRow{}
	for _, row := range rowsOf(state["tracks"]) {
		track := seedTrackRow{
			ID:   firstString(row, "track_id", "id"),
			Name: firstString(row, "track_name", "name"),
		}
		tracks = append(tracks, track)
		for _, clipRow := range rowsOf(row["clips"]) {
			clip := seedClipRow{
				ID:       firstString(clipRow, "id", "clip_id"),
				ClipType: strings.ToLower(firstString(clipRow, "clip_type", "type")),
			}
			if startBeat, ok := presetFirstFloat(clipRow, "start_beat", "start_beats"); ok {
				clip.StartBeat = startBeat
			}
			if length, ok := presetFirstFloat(clipRow, "length_beats"); ok {
				clip.LengthBeats, clip.HasLength = length, true
			} else if endBeat, ok := presetFirstFloat(clipRow, "end_beat"); ok {
				clip.LengthBeats, clip.HasLength = endBeat-clip.StartBeat, true
			}
			clipsByTrack[track.ID] = append(clipsByTrack[track.ID], clip)
		}
	}
	return tracks, clipsByTrack, nil
}

func presetFirstFloat(row map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			return value, true
		case int:
			return float64(value), true
		}
	}
	return 0, false
}
