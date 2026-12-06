package chat

// 491 MATERIAL-PICKUP-GO-1：GET /agent/tutor/material_score 的 ok 响应带出
// pickup_beats（JSON number，解析成功必有；材料文件无 VIT_PICKUP_BEATS=
// marker 时为 0）。复用 tutor_sim_test.go 的会话/装载测试设施；SMF 字节与
// writeTutorTimesigMidiSMF 同型的手工构造。

import (
	"encoding/binary"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// writeTutorPickupMidiSMF builds a format-0 SMF (division 480) carrying one
// optional 0x06 marker meta at tick 0 plus one note (60, velocity 90).
// markerText "" writes no marker.
func writeTutorPickupMidiSMF(t *testing.T, markerText string) []byte {
	t.Helper()
	if len(markerText) > 127 {
		t.Fatalf("test helper only supports marker texts < 128 bytes, got %d", len(markerText))
	}
	out := []byte{'M', 'T', 'h', 'd'}
	out = append(out, 0, 0, 0, 6, 0, 0, 0, 1, 0x01, 0xE0) // format 0, 1 track, division 480
	out = append(out, 'M', 'T', 'r', 'k', 0, 0, 0, 0)
	body := []byte{}
	if markerText != "" {
		body = append(body, 0x00, 0xFF, 0x06, byte(len(markerText)))
		body = append(body, markerText...)
	}
	body = append(body,
		0x00, 0x90, 60, 90, // tick 0 note on
		0x40, 0x80, 60, 64, // +64 note off
		0x00, 0xFF, 0x2F, 0x00,
	)
	out = append(out, body...)
	binary.BigEndian.PutUint32(out[len(out)-len(body)-4:], uint32(len(body)))
	return out
}

func writeTutorPickupProject(t *testing.T, markerText string) string {
	t.Helper()
	projectPath, sidecarPath := writeTutorProject(t, tutorSimV1TestYAML)
	assetDir := filepath.Join(filepath.Dir(sidecarPath), "assets")
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetDir, "theme.mid"), writeTutorPickupMidiSMF(t, markerText), 0o644); err != nil {
		t.Fatal(err)
	}
	return projectPath
}

func TestTutorMaterialScorePickupBeats(t *testing.T) {
	fake := &fakeTutorCompleter{replies: []string{"opening"}}
	server := newTutorTestServer(t, fake)
	attachTutorKernel(server, &fakeTutorKernel{})

	// 带 0.5 弱起 marker 的材料：ok 响应含 pickup_beats = 0.5。
	withMarker := writeTutorPickupProject(t, "VIT_PICKUP_BEATS=0.5")
	startTutorConversation(t, server, withMarker, "conv-pickup")
	status, body := doTutorJSON(t, server, http.MethodPost, "/agent/tutor/load_material", map[string]any{
		"conversation_id": "conv-pickup", "material_title": "主题材料",
	})
	if status != http.StatusOK || tutorString(t, body, "status") != "ok" {
		t.Fatalf("load status=%d body=%v", status, body)
	}
	status, body = doTutorJSON(t, server, http.MethodGet,
		"/agent/tutor/material_score?conversation_id=conv-pickup&title="+url.QueryEscape("主题材料"), nil)
	if status != http.StatusOK || tutorString(t, body, "status") != "ok" {
		t.Fatalf("score status=%d body=%v", status, body)
	}
	got, ok := body["pickup_beats"].(float64)
	if !ok {
		t.Fatalf("pickup_beats missing from ok response: %v", body)
	}
	if got != 0.5 {
		t.Fatalf("pickup_beats = %v, want 0.5", got)
	}

	// 无 marker 的材料：pickup_beats 键仍在且为 0（JSON number 必有，无弱起为 0）。
	plain := writeTutorPickupProject(t, "")
	startTutorConversation(t, server, plain, "conv-no-pickup")
	status, body = doTutorJSON(t, server, http.MethodPost, "/agent/tutor/load_material", map[string]any{
		"conversation_id": "conv-no-pickup", "material_title": "主题材料",
	})
	if status != http.StatusOK || tutorString(t, body, "status") != "ok" {
		t.Fatalf("plain load status=%d body=%v", status, body)
	}
	status, body = doTutorJSON(t, server, http.MethodGet,
		"/agent/tutor/material_score?conversation_id=conv-no-pickup&title="+url.QueryEscape("主题材料"), nil)
	if status != http.StatusOK || tutorString(t, body, "status") != "ok" {
		t.Fatalf("plain score status=%d body=%v", status, body)
	}
	zero, ok := body["pickup_beats"].(float64)
	if !ok {
		t.Fatalf("pickup_beats missing from ok response（无弱起也必须为 0 的 JSON number）: %v", body)
	}
	if zero != 0 {
		t.Fatalf("pickup_beats = %v, want 0", zero)
	}
}
