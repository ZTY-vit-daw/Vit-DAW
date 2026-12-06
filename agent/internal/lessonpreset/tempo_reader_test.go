package lessonpreset

// 522 LOOPTEMPO-1：TempoReader 生产读缝测试（get_project_state →
// music_context.tempo_bpm）。零栈、独立 stub、运行状态零落盘。

import (
	"context"
	"errors"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

// lessonrunPresetTargetStub 供 TempoReader 测试用的目标占位（缝不消费其字段）。
func lessonrunPresetTargetStub() lessonrun.PresetTarget {
	return lessonrun.PresetTarget{ProjectPath: "p.vit", ProjectUUID: "uuid-tempo"}
}

func tempoReply(state map[string]any) map[string]any {
	return map[string]any{"status": "ok", "state": state}
}

func TestTempoReaderReadsProjectRuntimeTempo(t *testing.T) {
	calls := 0
	send := func(_ context.Context, cmd map[string]any) (map[string]any, error) {
		calls++
		if cmd["cmd"] != "get_project_state" {
			t.Fatalf("tempo reader must only read get_project_state, got %v", cmd["cmd"])
		}
		return tempoReply(map[string]any{
			"music_context": map[string]any{"tempo_bpm": 96.0, "tempo_setting_count": 2},
			"tracks":        []any{},
		}), nil
	}
	bpm, ok := NewTempoReader(send).ProjectTempoBPM(lessonrunPresetTargetStub())
	if !ok || bpm != 96 {
		t.Fatalf("runtime tempo read: ok=%v bpm=%v", ok, bpm)
	}
	if calls != 1 {
		t.Fatalf("exactly one read per query, got %d", calls)
	}
	// int 形态（内核 map 直传）同口径。
	send2 := func(_ context.Context, _ map[string]any) (map[string]any, error) {
		return tempoReply(map[string]any{"music_context": map[string]any{"tempo_bpm": 120}}), nil
	}
	if bpm, ok := NewTempoReader(send2).ProjectTempoBPM(lessonrunPresetTargetStub()); !ok || bpm != 120 {
		t.Fatalf("int tempo form: ok=%v bpm=%v", ok, bpm)
	}
}

func TestTempoReaderUnavailableForms(t *testing.T) {
	cases := map[string]func() (map[string]any, error){
		"no_music_context": func() (map[string]any, error) {
			return tempoReply(map[string]any{"tracks": []any{}}), nil
		},
		"zero_bpm": func() (map[string]any, error) {
			return tempoReply(map[string]any{"music_context": map[string]any{"tempo_bpm": 0.0}}), nil
		},
		"negative_bpm": func() (map[string]any, error) {
			return tempoReply(map[string]any{"music_context": map[string]any{"tempo_bpm": -3.0}}), nil
		},
		"string_bpm_not_number": func() (map[string]any, error) {
			return tempoReply(map[string]any{"music_context": map[string]any{"tempo_bpm": "96"}}), nil
		},
		"send_error": func() (map[string]any, error) {
			return nil, errors.New("kernel send failed")
		},
		"nil_music_context": func() (map[string]any, error) {
			return tempoReply(map[string]any{"music_context": nil}), nil
		},
	}
	for name, reply := range cases {
		bpm, ok := NewTempoReader(func(_ context.Context, _ map[string]any) (map[string]any, error) {
			return reply()
		}).ProjectTempoBPM(lessonrunPresetTargetStub())
		if ok || bpm != 0 {
			t.Fatalf("%s: tempo must be unavailable (ok=false), got ok=%v bpm=%v", name, ok, bpm)
		}
	}
}
