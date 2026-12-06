package shadow

import (
	"math"
	"sync"
	"testing"
)

func TestShadowInitializeAndDelta(t *testing.T) {
	p := New(nil)
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1007",
		"action":     "property_changed:volume",
		"value":      0.5,
	})
	p.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "D:/demo.tracktionedit",
		"tracks": []any{
			map[string]any{"id": "1007", "name": "Audio 1"},
		},
	})

	snap := p.Snapshot()
	nodes := snap["nodes_by_uid"].(map[string]any)
	node := nodes["1007"].(map[string]any)
	props := node["delta_properties"].(map[string]any)
	if got := props["volume"]; got != 0.5 {
		t.Fatalf("volume delta = %#v, want 0.5", got)
	}
}

func TestShadowTracksOrphanDeltas(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{"tracks": []any{}})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "orphan",
		"action":     "property_changed:name",
		"value":      "X",
	})
	summary := p.Summary()
	if got := summary["orphan_uid_keys"]; got != 1 {
		t.Fatalf("orphan_uid_keys = %#v, want 1", got)
	}
}

func TestSummaryOverlaysTrackRenameDelta(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status": "ok",
		"tracks": []any{
			map[string]any{
				"track_id":         "1012",
				"track_name":       "Track 2",
				"track_type":       "hybrid",
				"user_track_index": 2,
				"is_audio_track":   true,
			},
		},
	})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1012",
		"action":     "property_changed:name",
		"value":      "vocal",
	})

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	if len(tracks) != 1 {
		t.Fatalf("visible tracks = %d, want 1", len(tracks))
	}
	if tracks[0]["track_name"] != "vocal" || tracks[0]["name"] != "vocal" {
		t.Fatalf("renamed track not overlaid: %+v", tracks[0])
	}
}

func TestSummaryPreservesDeterministicTrackAndClipStateRevisions(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"project_uuid": "project-save-as",
		"tracks": []any{map[string]any{
			"track_id": "1007", "track_name": "Track 1", "track_type": "hybrid", "is_audio_track": true,
			"track_state_revision": "track-state-1",
			"clips":                []any{map[string]any{"clip_id": "1010", "clip_state_revision": "clip-state-1"}},
		}},
	})
	tracks := p.Summary()["tracks"].([]map[string]any)
	if len(tracks) != 1 || tracks[0]["track_state_revision"] != "track-state-1" {
		t.Fatalf("track state revision missing from summary: %#v", tracks)
	}
	clips := tracks[0]["clips"].([]any)
	clip := clips[0].(map[string]any)
	if clip["clip_state_revision"] != "clip-state-1" {
		t.Fatalf("clip state revision missing from summary: %#v", clip)
	}
}

func TestSummarySurfacesEffectiveProjectPathFallback(t *testing.T) {
	// KERNEL-SAVE-FORENSICS-1 D3: a pre-save XML-boot project carries an empty
	// project_path plus the kernel's effective_project_path boot-file fallback.
	// The user-visible summary must surface the fallback so invoke consumers
	// can locate the project before the first save; with the key absent
	// (older kernels) the bound path is used and empty stays empty.
	p := New(nil)
	p.Initialize(map[string]any{
		"status":                "ok",
		"project_path":          "",
		"effective_project_path": "D:/Run/boot/default_project.xml",
		"tracks":                []any{},
	})
	if got := p.Summary()["effective_project_path"]; got != "D:/Run/boot/default_project.xml" {
		t.Fatalf("effective_project_path fallback missing from summary: %#v", got)
	}

	saved := New(nil)
	saved.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "D:/Run/out.vit",
		"tracks":       []any{},
	})
	if got := saved.Summary()["effective_project_path"]; got != "D:/Run/out.vit" {
		t.Fatalf("saved project effective_project_path should fall back to bound path, got %#v", got)
	}

	legacy := New(nil)
	legacy.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "",
		"tracks":       []any{},
	})
	if got := legacy.Summary()["effective_project_path"]; got != "" {
		t.Fatalf("unsaved legacy project should stay empty, got %#v", got)
	}
}

func TestSummaryPreservesAuthoritativeProjectCutMetadata(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"snapshot_hash":    "cut-42",
		"project_revision": int64(42),
		"project_epoch":    "epoch-a5",
		"tracks":           []any{},
	})

	summary := p.Summary()
	if summary["snapshot_hash"] != "cut-42" || summary["project_revision"] != float64(42) || summary["project_epoch"] != "epoch-a5" {
		t.Fatalf("project cut metadata missing from shadow summary: %#v", summary)
	}
}

func TestSummaryHidesInternalTracktionTracks(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status": "ok",
		"observability": map[string]any{
			"profile": map[string]any{"track_count": 6},
		},
		"tracks": []any{
			map[string]any{"track_id": "1002", "track_name": "Arranger", "track_type": "track", "is_audio_track": false},
			map[string]any{"track_id": "1003", "track_name": "Chord", "track_type": "track", "is_audio_track": false},
			map[string]any{"track_id": "1004", "track_name": "Marker", "track_type": "track", "is_audio_track": false},
			map[string]any{"track_id": "1005", "track_name": "Tempo", "track_type": "track", "is_audio_track": false},
			map[string]any{"track_id": "1006", "track_name": "Master", "track_type": "master", "is_audio_track": false},
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"mute":           true,
				"solo":           false,
				"is_armed":       true,
				"gain_db":        -3.5,
				"level_db":       -18.25,
				"left_level_db":  -20.0,
				"right_level_db": -18.25,
			},
		},
	})

	summary := p.Summary()
	if got := summary["engine_track_count"]; got != 6 {
		t.Fatalf("engine_track_count = %#v, want 6", got)
	}
	if got := summary["track_count"]; got != 1 {
		t.Fatalf("track_count = %#v, want 1", got)
	}
	tracks := summary["tracks"].([]map[string]any)
	if len(tracks) != 1 {
		t.Fatalf("visible tracks = %d, want 1", len(tracks))
	}
	if tracks[0]["track_id"] != "1007" || tracks[0]["user_track_index"] != 1 {
		t.Fatalf("visible track = %+v", tracks[0])
	}
	if tracks[0]["mute"] != true || tracks[0]["solo"] != false || tracks[0]["is_armed"] != true {
		t.Fatalf("visible track state flags = %+v", tracks[0])
	}
	if tracks[0]["gain_db"] != -3.5 || tracks[0]["level_db"] != -18.25 || tracks[0]["right_level_db"] != -18.25 {
		t.Fatalf("visible track mixer fields = %+v", tracks[0])
	}
	observability := summary["observability"].(map[string]any)
	profile := observability["profile"].(map[string]any)
	if got := profile["track_count"]; got != 1 {
		t.Fatalf("observability profile track_count = %#v, want 1", got)
	}
}

func TestSummaryTrackGroupAnnotationsDoNotMutateSnapshot(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Kick",
				"track_type":     "hybrid",
				"is_audio_track": true,
			},
		},
		"track_groups": []any{
			map[string]any{
				"group_id":         "drums",
				"name":             "Drums",
				"member_track_ids": []any{"1007"},
			},
		},
	})

	summary := p.Summary()
	track := summary["tracks"].([]map[string]any)[0]
	if got := track["track_group_ids"].([]string); len(got) != 1 || got[0] != "drums" {
		t.Fatalf("summary track groups = %#v, want drums", got)
	}

	snapshot := p.Snapshot()
	engine := snapshot["engine_snapshot"].(map[string]any)
	original := engine["tracks"].([]any)[0].(map[string]any)
	if _, exists := original["track_group_ids"]; exists {
		t.Fatalf("Summary mutated the shadow engine track: %+v", original)
	}
}

func TestSummarySupportsConcurrentReaders(t *testing.T) {
	p := New(nil)
	tracks := make([]any, 0, 61)
	memberIDs := make([]any, 0, 61)
	for i := 0; i < 61; i++ {
		id := string(rune('A' + i))
		tracks = append(tracks, map[string]any{
			"track_id":       id,
			"track_name":     "Track " + id,
			"track_type":     "hybrid",
			"is_audio_track": true,
			"pan":            float64(i) / 61,
		})
		memberIDs = append(memberIDs, id)
	}
	p.Initialize(map[string]any{
		"tracks": tracks,
		"track_groups": []any{
			map[string]any{"group_id": "all", "name": "All", "member_track_ids": memberIDs},
		},
	})

	const readers = 16
	const iterations = 50
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < iterations; j++ {
				if got := p.Summary()["track_count"]; got != 61 {
					t.Errorf("track_count = %#v, want 61", got)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestSummaryOverlaysTrackVolumePluginDelta(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status": "ok",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"plugins": []any{
					map[string]any{"plugin_item_id": "1008", "name": "Volume & Pan", "type": "volume"},
				},
			},
		},
	})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1008",
		"action":     "property_changed:volume",
		"value":      math.Exp((-4.9 - 6) / 20),
	})

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	got, ok := tracks[0]["volume_db"].(float64)
	if !ok || math.Abs(got-(-4.9)) > 0.001 {
		t.Fatalf("volume_db = %#v, want -4.9 dB", tracks[0]["volume_db"])
	}
	if tracks[0]["gain_db"] != tracks[0]["volume_db"] || tracks[0]["fader_db"] != tracks[0]["volume_db"] {
		t.Fatalf("volume aliases not overlaid: %+v", tracks[0])
	}
}

func TestSummaryOverlaysTrackPanDelta(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status": "ok",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
			},
		},
	})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1007",
		"action":     "property_changed:pan",
		"value":      -0.5,
	})

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	if tracks[0]["pan"] != -0.5 || tracks[0]["pan_value"] != -0.5 {
		t.Fatalf("pan aliases not overlaid: %+v", tracks[0])
	}
}

func TestSummaryOverlaysTrackPanPluginDelta(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status": "ok",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"plugins": []any{
					map[string]any{"plugin_item_id": "1008", "name": "Volume & Pan", "type": "volume"},
				},
			},
		},
	})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1008",
		"action":     "property_changed:pan",
		"value":      -0.7,
	})

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	if tracks[0]["pan"] != -0.7 || tracks[0]["pan_value"] != -0.7 {
		t.Fatalf("plugin pan aliases not overlaid: %+v", tracks[0])
	}
}

func TestInitializeRetainsTrackVolumePluginDeltaForSameSnapshot(t *testing.T) {
	p := New(nil)
	snapshot := map[string]any{
		"status":       "ok",
		"project_path": "D:/song/demo.vit",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"plugins": []any{
					map[string]any{"plugin_item_id": "1008", "name": "Volume & Pan", "type": "volume"},
				},
			},
		},
	}
	p.Initialize(snapshot)
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1008",
		"action":     "property_changed:volume",
		"value":      math.Exp((-8.25 - 6) / 20),
	})
	p.Initialize(snapshot)

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	got, ok := tracks[0]["volume_db"].(float64)
	if !ok || math.Abs(got-(-8.25)) > 0.001 {
		t.Fatalf("retained volume_db = %#v, want -8.25 dB", tracks[0]["volume_db"])
	}
}

func TestInitializeDropsTrackVolumePluginDeltaForDifferentProject(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "D:/song/old.vit",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"plugins": []any{
					map[string]any{"plugin_item_id": "1008", "name": "Volume & Pan", "type": "volume"},
				},
			},
		},
	})
	p.ApplyDelta(map[string]any{
		"type":       "delta_update",
		"seq_id":     float64(1),
		"target_uid": "1008",
		"action":     "property_changed:volume",
		"value":      math.Exp((-8.25 - 6) / 20),
	})
	p.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "D:/song/new.vit",
		"tracks": []any{
			map[string]any{
				"track_id":       "1007",
				"track_name":     "Track 1",
				"track_type":     "hybrid",
				"is_audio_track": true,
				"plugins": []any{
					map[string]any{"plugin_item_id": "1008", "name": "Volume & Pan", "type": "volume"},
				},
			},
		},
	})

	summary := p.Summary()
	tracks := summary["tracks"].([]map[string]any)
	if tracks[0]["volume_db"] != nil {
		t.Fatalf("volume delta leaked across projects: %+v", tracks[0])
	}
}

func TestStructureDeltaRaisesRefreshHint(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{"tracks": []any{
		map[string]any{"track_id": "1007", "name": "Audio 1", "track_type": "hybrid", "is_audio_track": true},
	}})
	if p.ConsumeStructureRefreshHint() {
		t.Fatal("fresh snapshot must not raise a refresh hint")
	}

	// 未知 uid 的属性 delta（既有 orphan 形态）不触发结构提示
	p.ApplyDelta(map[string]any{"type": "delta_update", "seq_id": float64(1), "target_uid": "2001", "action": "property_changed:name", "value": "X"})
	if p.ConsumeStructureRefreshHint() {
		t.Fatal("property delta on an unknown uid must not raise a structural hint")
	}

	// 未知 uid 新节点（外部新建轨只以 delta 到达）触发一次性提示
	p.ApplyDelta(map[string]any{"type": "delta_update", "seq_id": float64(2), "target_uid": "2001", "action": "node_added", "value": "TRACK"})
	if !p.ConsumeStructureRefreshHint() {
		t.Fatal("node_added on an unknown uid must raise the structural refresh hint")
	}
	if p.ConsumeStructureRefreshHint() {
		t.Fatal("hint must be consumed exactly once")
	}

	// orphan 记账语义保留：结构 delta 仍按原规则进 orphanDeltas
	if got := p.Summary()["orphan_uid_keys"]; got != 1 {
		t.Fatalf("orphan_uid_keys = %#v, want 1 (orphan semantics must be preserved)", got)
	}

	// 已知轨被外部移除（node_removed 命中 bootstrap uid）同样触发
	p.ApplyDelta(map[string]any{"type": "delta_update", "seq_id": float64(3), "target_uid": "1007", "action": "node_removed", "value": "TRACK"})
	if !p.ConsumeStructureRefreshHint() {
		t.Fatal("node_removed on a known track uid must raise the structural refresh hint")
	}
}

func TestCompactUserTrackRowsFiltersKernelRows(t *testing.T) {
	rows := []any{
		map[string]any{"track_id": "1", "name": "Master", "track_type": "master"},
		map[string]any{"track_id": "2", "name": "Tempo", "track_type": "track", "is_audio_track": false},
		map[string]any{"track_id": "1007", "name": "Audio 1", "track_type": "hybrid", "is_audio_track": true, "volume_db": -6.0, "pan": 0.25},
	}
	out := CompactUserTrackRows(rows)
	if len(out) != 1 {
		t.Fatalf("user rows = %d, want 1: %#v", len(out), out)
	}
	if out[0]["track_id"] != "1007" || out[0]["user_track_index"] != 1 || out[0]["is_user_visible"] != true {
		t.Fatalf("kernel row rendering = %#v", out[0])
	}
	if out[0]["volume_db"] != -6.0 || out[0]["pan"] != 0.25 {
		t.Fatalf("kernel row values must pass through unchanged: %#v", out[0])
	}
}

// KERNEL-NEWPROJ-NAME-1：Summary 镜像内核 get_project_state 的 project_name
// 披露。具名工程→显式名；未名草稿/旧内核（键缺席）→空串（显示面回退路径派生名）。
func TestSummaryMirrorsProjectName(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{
		"status":       "ok",
		"project_path": "",
		"project_name": "新工程_1121_0900",
	})
	if got := p.Summary()["project_name"]; got != "新工程_1121_0900" {
		t.Fatalf("project_name = %#v, want 新工程_1121_0900", got)
	}

	// 键缺席（旧内核/未名草稿）：Summary 不伪造，空串回退语义。
	q := New(nil)
	q.Initialize(map[string]any{"status": "ok"})
	if got, ok := q.Summary()["project_name"]; ok && got != "" {
		t.Fatalf("absent project_name must not fabricate: %#v", got)
	}
}

// SHADOW-MUSICCONTEXT-1：Summary 以挑键白名单透传 engine_snapshot 的
// music_context 块（不整块透传；缺失键不出现=fail-honest）。四形态覆盖
// click_track_enabled 与 time_signatures 的有/无组合（528 落内核前
// click_track_enabled 缺席为预期形态）。
func TestSummaryDisclosesWhitelistedMusicContextKeys(t *testing.T) {
	fullBlock := map[string]any{
		"tempo_bpm":           120.0,
		"time_signature":      "4/4",
		"time_signatures":     []any{map[string]any{"bar": 1, "numerator": 4, "denominator": 4}},
		"click_track_enabled": true,
		// 非白名单键：不得透传（白名单投影，控制披露面）。
		"tempo_setting_count":        1.0,
		"time_signature_numerator":   4.0,
		"time_signature_denominator": 4.0,
		"style_note":                 "",
	}

	cases := []struct {
		name     string
		block    map[string]any
		wantKeys []string
	}{
		{"full", fullBlock, []string{"tempo_bpm", "time_signature", "time_signatures", "click_track_enabled"}},
		{"no_click_track", func() map[string]any {
			b := cloneBlock(fullBlock)
			delete(b, "click_track_enabled")
			return b
		}(), []string{"tempo_bpm", "time_signature", "time_signatures"}},
		{"no_timesig_table", func() map[string]any {
			b := cloneBlock(fullBlock)
			delete(b, "time_signatures")
			return b
		}(), []string{"tempo_bpm", "time_signature", "click_track_enabled"}},
		{"minimal", func() map[string]any {
			b := cloneBlock(fullBlock)
			delete(b, "time_signatures")
			delete(b, "click_track_enabled")
			return b
		}(), []string{"tempo_bpm", "time_signature"}},
	}

	for _, tc := range cases {
		p := New(nil)
		p.Initialize(map[string]any{
			"status":        "ok",
			"music_context": tc.block,
		})
		mc, ok := p.Summary()["music_context"].(map[string]any)
		if !ok {
			t.Fatalf("%s: music_context missing or wrong shape: %#v", tc.name, p.Summary()["music_context"])
		}
		if len(mc) != len(tc.wantKeys) {
			t.Fatalf("%s: music_context key set = %#v, want exactly %v", tc.name, mc, tc.wantKeys)
		}
		for _, key := range tc.wantKeys {
			if _, ok := mc[key]; !ok {
				t.Fatalf("%s: music_context missing whitelisted key %q: %#v", tc.name, key, mc)
			}
		}
	}
}

// SHADOW-MUSICCONTEXT-1：块缺席/非对象形态→Summary 无 music_context 键
// （fail-honest，不伪造空对象）；透传值保真（数组/标量原样）。
func TestSummaryMusicContextFailHonestShapes(t *testing.T) {
	p := New(nil)
	p.Initialize(map[string]any{"status": "ok"})
	if _, ok := p.Summary()["music_context"]; ok {
		t.Fatalf("absent music_context block must stay absent from Summary")
	}

	q := New(nil)
	q.Initialize(map[string]any{"status": "ok", "music_context": "not-an-object"})
	if _, ok := q.Summary()["music_context"]; ok {
		t.Fatalf("non-object music_context must stay absent from Summary")
	}

	table := []any{map[string]any{"bar": 1, "numerator": 3, "denominator": 4}, map[string]any{"bar": 9, "numerator": 7, "denominator": 8}}
	r := New(nil)
	r.Initialize(map[string]any{
		"status": "ok",
		"music_context": map[string]any{
			"tempo_bpm":       96.5,
			"time_signature":  "7/8",
			"time_signatures": table,
		},
	})
	mc := r.Summary()["music_context"].(map[string]any)
	if got := mc["tempo_bpm"]; got != 96.5 {
		t.Fatalf("tempo_bpm = %#v, want 96.5", got)
	}
	if got := mc["time_signature"]; got != "7/8" {
		t.Fatalf("time_signature = %#v, want 7/8", got)
	}
	gotTable, ok := mc["time_signatures"].([]any)
	if !ok || len(gotTable) != 2 {
		t.Fatalf("time_signatures must pass through as array: %#v", mc["time_signatures"])
	}

	// Summary 透传不得反写 engine_snapshot（读面投影零变异）。
	engine := r.Snapshot()["engine_snapshot"].(map[string]any)
	if _, mutated := engine["music_context"].(map[string]any)["click_track_enabled"]; mutated {
		t.Fatalf("summary projection must not mutate engine_snapshot music_context")
	}
}

func cloneBlock(in map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
