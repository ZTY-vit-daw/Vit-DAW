package harness

import (
	"context"
	"testing"

	"vit-daw-agent/internal/shadow"
)

// BOOT-DRAFT-PRISTINE-EXEMPT-1: kernel-shape seeds for the pristine_draft
// judgment. Row shapes mirror the kernel get_project_state reply
// (CommandDispatcher handleGetProjectState): track_id/track_name/track_type/
// is_audio_track/clips plus the music_context disclosure block.
func pristineDraftSystemRow(id, name, trackType string) map[string]any {
	return map[string]any{
		"track_id":       id,
		"track_name":     name,
		"track_type":     trackType,
		"is_audio_track": false,
		"clips":          []any{},
	}
}

func pristineDraftEngine(overrides map[string]any) map[string]any {
	engine := map[string]any{
		"status":        "ok",
		"project_path":  "",
		"project_uuid":  "vitproj_pristine_seed",
		"project_id":    "vitproj_pristine_seed",
		"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "", "key_signature": nil},
		"tracks": []any{
			pristineDraftSystemRow("1002", "Arranger", "track"),
			pristineDraftSystemRow("1003", "Chord", "track"),
			pristineDraftSystemRow("1004", "Marker", "track"),
			pristineDraftSystemRow("1005", "Global", "track"),
			pristineDraftSystemRow("1006", "Master", "master"),
		},
	}
	for key, value := range overrides {
		engine[key] = value
	}
	return engine
}

func pristineDraftHarness(t *testing.T, engine map[string]any) *Harness {
	t.Helper()
	project := shadow.New(nil)
	if engine != nil {
		project.Initialize(engine)
	}
	return New(nil, project, nil)
}

func pristineDraftJudge(t *testing.T, engine map[string]any) bool {
	t.Helper()
	return pristineDraftHarness(t, engine).CurrentProjectPristineDraft(context.Background())
}

func TestCurrentProjectPristineDraft(t *testing.T) {
	cases := []struct {
		name     string
		engine   func() map[string]any
		expected bool
	}{
		{
			name:     "pristine blank draft with template system rows",
			engine:   func() map[string]any { return pristineDraftEngine(nil) },
			expected: true,
		},
		{
			name:     "pristine draft with empty tracks array",
			engine:   func() map[string]any { return pristineDraftEngine(map[string]any{"tracks": []any{}}) },
			expected: true,
		},
		{
			name: "JSON float64 setting counts",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": float64(1), "time_sig_setting_count": float64(1), "style_note": "", "key_signature": nil},
				})
			},
			expected: true,
		},
		{
			name: "project_name key absent stays pristine",
			engine: func() map[string]any {
				engine := pristineDraftEngine(nil)
				delete(engine, "project_name")
				return engine
			},
			expected: true,
		},
		{
			name:     "project_name empty string stays pristine",
			engine:   func() map[string]any { return pristineDraftEngine(map[string]any{"project_name": ""}) },
			expected: true,
		},
		{
			name:     "saved project path is not pristine",
			engine:   func() map[string]any { return pristineDraftEngine(map[string]any{"project_path": "D:/proj/song.vit"}) },
			expected: false,
		},
		{
			name: "project_path key absent is fail-closed",
			engine: func() map[string]any {
				engine := pristineDraftEngine(nil)
				delete(engine, "project_path")
				return engine
			},
			expected: false,
		},
		{
			name: "tracks key absent is fail-closed",
			engine: func() map[string]any {
				engine := pristineDraftEngine(nil)
				delete(engine, "tracks")
				return engine
			},
			expected: false,
		},
		{
			name: "one user audio track is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"tracks": []any{
						map[string]any{"track_id": "1007", "track_name": "Audio Track 1", "track_type": "hybrid", "is_audio_track": true, "clips": []any{}},
					},
				})
			},
			expected: false,
		},
		{
			name: "audio track renamed to a system name is still not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"tracks": []any{
						map[string]any{"track_id": "1007", "track_name": "Marker", "track_type": "hybrid", "is_audio_track": true, "clips": []any{}},
					},
				})
			},
			expected: false,
		},
		{
			name: "folder track is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"tracks": []any{
						map[string]any{"track_id": "1010", "track_name": "Group", "track_type": "folder", "is_audio_track": false, "clips": []any{}},
					},
				})
			},
			expected: false,
		},
		{
			name: "clip on any disclosed row is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"tracks": []any{
						pristineDraftSystemRow("1006", "Master", "master"),
						map[string]any{"track_id": "1007", "track_name": "Audio Track 1", "track_type": "hybrid", "is_audio_track": true,
							"clips": []any{map[string]any{"name": "bass", "start": 0.0, "length": 20.0}}},
					},
				})
			},
			expected: false,
		},
		{
			name: "malformed track row is fail-closed",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{"tracks": []any{"not-a-row"}})
			},
			expected: false,
		},
		{
			name: "tracks non-array is fail-closed",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{"tracks": "weird"})
			},
			expected: false,
		},
		{
			name: "music_context absent is fail-closed",
			engine: func() map[string]any {
				engine := pristineDraftEngine(nil)
				delete(engine, "music_context")
				return engine
			},
			expected: false,
		},
		{
			name: "extra tempo setting is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": 2, "time_sig_setting_count": 1, "style_note": "", "key_signature": nil},
				})
			},
			expected: false,
		},
		{
			name: "extra time signature setting is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 2, "style_note": "", "key_signature": nil},
				})
			},
			expected: false,
		},
		{
			name: "tempo_setting_count key absent is fail-closed",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"time_sig_setting_count": 1, "style_note": "", "key_signature": nil},
				})
			},
			expected: false,
		},
		{
			name: "style note set is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "warm jazz", "key_signature": nil},
				})
			},
			expected: false,
		},
		{
			name: "key signature set is not pristine",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "",
						"key_signature": map[string]any{"root_pitch": 60, "scale": "major"}},
				})
			},
			expected: false,
		},
		{
			name: "key signature raw parse error is fail-closed",
			engine: func() map[string]any {
				return pristineDraftEngine(map[string]any{
					"music_context": map[string]any{"tempo_setting_count": 1, "time_sig_setting_count": 1, "style_note": "",
						"key_signature": nil, "key_signature_raw": "{bad json"},
				})
			},
			expected: false,
		},
		{
			name:     "project name set is not pristine",
			engine:   func() map[string]any { return pristineDraftEngine(map[string]any{"project_name": "Demo Song"}) },
			expected: false,
		},
		{
			name:     "uninitialized shadow is fail-closed",
			engine:   func() map[string]any { return nil },
			expected: false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := pristineDraftJudge(t, testCase.engine()); got != testCase.expected {
				t.Fatalf("pristine_draft = %v, want %v", got, testCase.expected)
			}
		})
	}
}

func TestCurrentProjectPristineDraftNilHarness(t *testing.T) {
	var h *Harness
	if h.CurrentProjectPristineDraft(context.Background()) {
		t.Fatal("nil harness must report pristine_draft=false")
	}
	h2 := New(nil, nil, nil)
	if h2.CurrentProjectPristineDraft(context.Background()) {
		t.Fatal("nil shadow must report pristine_draft=false")
	}
}
