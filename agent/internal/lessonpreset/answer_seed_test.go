package lessonpreset

// FIX-PRACTICE2-SEED-1：答题轨自动预置（AnswerSeeder）的 lessonpreset 侧测试。
//
// 形态：get_project_state → insert_midi_clip（time_unit=beats）→ add_midi_notes
// （time_unit=beats；note.start=片段内相对拍）→ 回读 added_count。
// 覆盖：建片段+写 7 音与命令面（含 time_unit discipline）、覆盖片段复用不重复建、
// 片段已有音符=skipped、部分重叠拒绝、回读不符失败、越窗音符拒绝、轨缺失失败、
// 适配器转发（RunPresetRunner 实现 lessonrun.AnswerSeeder）。
//
// 测试卫生：零进程、零 LLM；无落盘。

import (
	"context"
	"fmt"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

type seedFakeClip struct {
	id       string
	trackID  string
	clipType string
	start    float64
	length   float64
	hasNote  bool
	notes    []map[string]any
}

type seedFakeKernel struct {
	tracks        []fkTrack
	clips         []*seedFakeClip
	nextClip      int
	commands      []string
	addedOverride int // >0=覆盖 add_midi_notes 回执的 added_count（回读不符负例）
}

func newSeedFakeKernel(answerTrack string) *seedFakeKernel {
	k := &seedFakeKernel{}
	k.tracks = []fkTrack{{id: "t-answer", name: answerTrack}}
	return k
}

func (k *seedFakeKernel) seedClip(trackID string, start, length float64, notes []map[string]any) *seedFakeClip {
	clip := &seedFakeClip{
		id: fmt.Sprintf("seed-clip-%d", len(k.clips)+1), trackID: trackID, clipType: "midi",
		start: start, length: length, hasNote: true, notes: notes,
	}
	k.clips = append(k.clips, clip)
	return clip
}

func (k *seedFakeKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	k.commands = append(k.commands, name)
	switch name {
	case "get_project_state":
		rows := make([]any, 0, len(k.tracks))
		for _, track := range k.tracks {
			clips := make([]any, 0)
			for _, clip := range k.clips {
				if clip.trackID != track.id {
					continue
				}
				clips = append(clips, map[string]any{
					"id": clip.id, "clip_type": clip.clipType,
					"start_beat": clip.start, "length_beats": clip.length,
				})
			}
			rows = append(rows, map[string]any{
				"track_id": track.id, "track_name": track.name, "mute": track.mute, "clips": clips,
			})
		}
		return map[string]any{"status": "ok", "state": map[string]any{"tracks": rows}}, nil
	case "insert_midi_clip":
		k.nextClip++
		clip := &seedFakeClip{
			id: fmt.Sprintf("new-clip-%d", k.nextClip), trackID: strOf(cmd["track_id"]), clipType: "midi",
			start: floatOf(cmd["start_beats"]), length: floatOf(cmd["length_beats"]),
		}
		k.clips = append(k.clips, clip)
		return map[string]any{"status": "ok", "clip_id": clip.id, "new_clip_id": clip.id,
			"track_id": clip.trackID, "length_seconds": 6.0}, nil
	case "add_midi_notes":
		clip := k.clipByID(strOf(cmd["clip_id"]))
		if clip == nil {
			return map[string]any{"status": "error", "error": "add_midi_notes clip not found"}, nil
		}
		notes, _ := cmd["notes"].([]any)
		for _, raw := range notes {
			if note, ok := raw.(map[string]any); ok {
				clip.notes = append(clip.notes, note)
			}
		}
		added := len(notes)
		if k.addedOverride > 0 {
			added = k.addedOverride
		}
		clip.hasNote = len(clip.notes) > 0
		return map[string]any{"status": "ok", "clip_id": clip.id, "track_id": clip.trackID,
			"added_count": added, "inserted_count": added}, nil
	case "get_midi_clip_notes":
		clip := k.clipByID(strOf(cmd["clip_id"]))
		if clip == nil {
			return map[string]any{"status": "error", "error": "get_midi_clip_notes clip not found"}, nil
		}
		rows := make([]any, 0, len(clip.notes))
		for _, note := range clip.notes {
			rows = append(rows, note)
		}
		return map[string]any{"status": "ok", "notes": rows, "note_count": len(rows)}, nil
	default:
		return map[string]any{"status": "error", "error": fmt.Sprintf("unexpected command %q", name)}, nil
	}
}

func (k *seedFakeKernel) clipByID(id string) *seedFakeClip {
	for _, clip := range k.clips {
		if clip.id == id {
			return clip
		}
	}
	return nil
}

func (k *seedFakeKernel) count(name string) int {
	n := 0
	for _, cmd := range k.commands {
		if cmd == name {
			n++
		}
	}
	return n
}

func strOf(v any) string {
	s, _ := v.(string)
	return s
}

func seedTestNotes() []lessonrun.SnapNote {
	return []lessonrun.SnapNote{
		{Start: 0, Duration: 1, Pitch: 60},
		{Start: 1, Duration: 1, Pitch: 64},
		{Start: 2, Duration: 1, Pitch: 62},
		{Start: 3, Duration: 1, Pitch: 67},
		{Start: 4, Duration: 1, Pitch: 64},
		{Start: 5, Duration: 1, Pitch: 69},
		{Start: 6, Duration: 2, Pitch: 67},
	}
}

func seedTestSpec() lessonrun.AnswerSeedSpec {
	return lessonrun.AnswerSeedSpec{Material: "exercise2-prototype", ClipAlias: "answer2-exercise2-prototype", Bars: 2}
}

// TestSeedAnswerClipInsertsAndWritesNotes 空轨：insert_midi_clip + add_midi_notes（7 音，
// time_unit=beats；note.start=片段内相对拍；固定力度 100）。
func TestSeedAnswerClipInsertsAndWritesNotes(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	runner := &kernelPresetRunner{send: kernel.send}
	receipt, err := runner.SeedAnswerClip(lessonrun.PresetTarget{ProjectUUID: "u"}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err != nil {
		t.Fatalf("SeedAnswerClip: %v", err)
	}
	if !receipt.Seeded || receipt.Skipped || receipt.NoteCount != 7 || receipt.ClipID == "" {
		t.Fatalf("空轨应 seeded 7 音：%+v", receipt)
	}
	if kernel.count("insert_midi_clip") != 1 || kernel.count("add_midi_notes") != 1 {
		t.Fatalf("命令序应含一次 insert_midi_clip + 一次 add_midi_notes：%v", kernel.commands)
	}
	clip := kernel.clips[0]
	if clip.start != 0 || clip.length != 8 {
		t.Fatalf("预置片段应 [0,8] 拍（bars=2×4/4），got [%v,%v]", clip.start, clip.length)
	}
	if len(clip.notes) != 7 {
		t.Fatalf("应写入 7 音，got %d", len(clip.notes))
	}
	first, last := clip.notes[0], clip.notes[6]
	if first["pitch"] != 60 || first["start"] != float64(0) || first["length"] != float64(1) || first["velocity"] != 100 {
		t.Fatalf("首音字段不符（pitch/start/length/velocity）：%+v", first)
	}
	if last["pitch"] != 67 || last["start"] != float64(6) || last["length"] != float64(2) {
		t.Fatalf("末音字段不符：%+v", last)
	}
}

// TestSeedAnswerClipReusesCoveringClip 覆盖片段的空片段：复用（不重复建片段，只写音符）。
func TestSeedAnswerClipReusesCoveringClip(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	existing := kernel.seedClip("t-answer", 0, 8, nil)
	runner := &kernelPresetRunner{send: kernel.send}
	receipt, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err != nil {
		t.Fatalf("SeedAnswerClip: %v", err)
	}
	if !receipt.Seeded || receipt.ClipID != existing.id {
		t.Fatalf("应复用覆盖片段 %s：%+v", existing.id, receipt)
	}
	if kernel.count("insert_midi_clip") != 0 {
		t.Fatalf("复用片段不得再 insert_midi_clip：%v", kernel.commands)
	}
	if len(existing.notes) != 7 {
		t.Fatalf("复用片段应补 7 音，got %d", len(existing.notes))
	}
}

// TestSeedAnswerClipSkipsWhenClipHasNotes 覆盖片段已有音符：skipped（不重复写）。
func TestSeedAnswerClipSkipsWhenClipHasNotes(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	existing := kernel.seedClip("t-answer", 0, 8, []map[string]any{{"pitch": 60, "start": float64(0), "length": float64(1)}})
	runner := &kernelPresetRunner{send: kernel.send}
	receipt, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err != nil {
		t.Fatalf("SeedAnswerClip: %v", err)
	}
	if !receipt.Skipped || receipt.Seeded || receipt.NoteCount != 1 {
		t.Fatalf("已有音符应 skipped（不重复）：%+v", receipt)
	}
	if kernel.count("add_midi_notes") != 0 || kernel.count("insert_midi_clip") != 0 {
		t.Fatalf("skipped 路径不得写命令：%v", kernel.commands)
	}
	if len(existing.notes) != 1 {
		t.Fatalf("既有音符不得被改写：%+v", existing.notes)
	}
}

// TestSeedAnswerClipRejectsPartialOverlap 预置区被部分覆盖：拒绝（不猜落点、不叠片段）。
func TestSeedAnswerClipRejectsPartialOverlap(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	kernel.seedClip("t-answer", 0, 4, nil)
	runner := &kernelPresetRunner{send: kernel.send}
	_, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err == nil {
		t.Fatalf("部分重叠应拒绝")
	}
	if kernel.count("insert_midi_clip") != 0 || kernel.count("add_midi_notes") != 0 {
		t.Fatalf("拒绝路径不得写命令：%v", kernel.commands)
	}
}

// TestSeedAnswerClipRejectsNonMIDIOverlap 预置区被非 MIDI 片段覆盖：拒绝（不猜落点）。
func TestSeedAnswerClipRejectsNonMIDIOverlap(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	clip := kernel.seedClip("t-answer", 0, 8, nil)
	clip.clipType = "audio"
	runner := &kernelPresetRunner{send: kernel.send}
	if _, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes()); err == nil {
		t.Fatalf("非 MIDI 覆盖片段应拒绝")
	}
	if kernel.count("insert_midi_clip") != 0 || kernel.count("add_midi_notes") != 0 {
		t.Fatalf("拒绝路径不得写命令：%v", kernel.commands)
	}
}

// TestSeedAnswerClipRejectsAddedCountMismatch 回读 added_count 不符：如实失败（不假装写成）。
func TestSeedAnswerClipRejectsAddedCountMismatch(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	kernel.addedOverride = 1
	runner := &kernelPresetRunner{send: kernel.send}
	_, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err == nil {
		t.Fatalf("回读不符应失败")
	}
}

// TestSeedAnswerClipRejectsOutOfWindowNotes 越窗音符：入口 fail-closed（零命令）。
func TestSeedAnswerClipRejectsOutOfWindowNotes(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	runner := &kernelPresetRunner{send: kernel.send}
	notes := seedTestNotes()
	notes[6] = lessonrun.SnapNote{Start: 7, Duration: 2, Pitch: 67} // 止于 9 > 8
	if _, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, notes); err == nil {
		t.Fatalf("越窗音符应拒绝")
	}
	if len(kernel.commands) != 0 {
		t.Fatalf("入口校验失败不得下发命令：%v", kernel.commands)
	}
}

// TestSeedAnswerClipTrackMissing 答题轨不在工程：fail-honest。
func TestSeedAnswerClipTrackMissing(t *testing.T) {
	kernel := newSeedFakeKernel("答题一")
	runner := &kernelPresetRunner{send: kernel.send}
	if _, err := runner.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes()); err == nil {
		t.Fatalf("轨缺失应失败")
	}
}

// TestRunPresetRunnerImplementsAnswerSeeder 适配器转发：RunPresetRunner 实现
// lessonrun.AnswerSeeder，并经同一 send 缝完成写入（chat 装配按类型断言注入）。
func TestRunPresetRunnerImplementsAnswerSeeder(t *testing.T) {
	kernel := newSeedFakeKernel("答题二")
	var adapter any = NewRunPresetRunner(kernel.send)
	seeder, ok := adapter.(lessonrun.AnswerSeeder)
	if !ok {
		t.Fatalf("RunPresetRunner 须实现 lessonrun.AnswerSeeder")
	}
	receipt, err := seeder.SeedAnswerClip(lessonrun.PresetTarget{}, "答题二", seedTestSpec(), [2]float64{0, 8}, seedTestNotes())
	if err != nil || !receipt.Seeded {
		t.Fatalf("适配器 SeedAnswerClip: err=%v receipt=%+v", err, receipt)
	}
	if kernel.count("insert_midi_clip") != 1 {
		t.Fatalf("适配器应经同一 send 缝写片段：%v", kernel.commands)
	}
}
