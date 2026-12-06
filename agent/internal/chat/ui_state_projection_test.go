package chat

// 560 PRACTICE-WINDOW-CLIP-1：ui/state 片段行的 additive 拍披露——内核行
// start_beat → 补 start_beats（harness 命名）；内核行带拍长（length_beats）
// 才一并披露 length_beats，没有就不加；不得用秒（start_seconds/length_seconds）
// 反推。既有键原样不动（additive）。

import "testing"

func TestUIStateProjectionClipBeats(t *testing.T) {
	state := map[string]any{
		"tracks": []any{map[string]any{
			"track_id": "t1",
			"name":     "答题一",
			"clips": []any{
				map[string]any{"clip_id": "c1", "start_beat": 0.0, "length_beats": 8.0, "start_seconds": 0.0, "length_seconds": 5.45},
				map[string]any{"clip_id": "c2", "start_beat": 8.0, "length_beats": 8.0, "start_seconds": 5.45},
				map[string]any{"clip_id": "c3", "start_seconds": 2.0, "length_seconds": 1.0}, // 无拍行
			},
		}},
	}
	out := uiStateProjection(state)
	tracks := mapRowsFromAny(out["tracks"])
	if len(tracks) != 1 {
		t.Fatalf("uiStateProjection tracks 形状变化: %+v", out["tracks"])
	}
	clips := mapRowsFromAny(tracks[0]["clips"])
	if len(clips) != 3 {
		t.Fatalf("uiStateProjection clips 形状变化: %+v", tracks[0]["clips"])
	}
	if got := clips[0]["start_beats"]; got != 0.0 {
		t.Fatalf("c1 应补 start_beats=0（来自内核 start_beat），got %v", got)
	}
	if got := clips[0]["length_beats"]; got != 8.0 {
		t.Fatalf("c1 内核行带拍长 → 应披露 length_beats=8，got %v", got)
	}
	if got := clips[1]["start_beats"]; got != 8.0 {
		t.Fatalf("c2 应补 start_beats=8，got %v", got)
	}
	if _, ok := clips[2]["start_beats"]; ok {
		t.Fatalf("c3 内核行无 start_beat → 不得编造 start_beats（不得用秒反推）")
	}
	if _, ok := clips[2]["length_beats"]; ok {
		t.Fatalf("c3 内核行无拍长 → 不得编造 length_beats")
	}
	// 既有键原样不动（additive）
	if clips[0]["start_seconds"] != 0.0 || clips[0]["clip_id"] != "c1" {
		t.Fatalf("既有键不得被改写: %+v", clips[0])
	}
}
