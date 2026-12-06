package chat

// 607 S3b：材料试听端点（/agent/legame/audition/material*）红→绿测试。
// 装置：显式侧车（temp 目录：plan JSON + audio/midi 资产 + sha）+ 假内核发送缝 + httptest。
// 覆盖：material_audio（无乐器）/material_midi（Surge+10 参读回）/已有轨（不重建）/
// 重播复用/stop/status/switch_fx（含降级）/侧车缺失·schema·资产 sha/audio+instrument 冲突/
// track 缺失/answer_track 拒绝/零 render/零 play_material。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/legamedesign"
)

// materialPlanFixture 是 temp 侧车（plan JSON + 两个资产）夹具。
type materialPlanFixture struct {
	Dir      string
	PlanPath string
	// 资产 rel 路径（相对 plan 目录）。
	AudioRel string
	MIDIRel  string
}

// writeMaterialPlanFixture 造三来源侧车（audio/midi/已有轨）+ 资产 + 正确 sha。
func writeMaterialPlanFixture(t *testing.T) *materialPlanFixture {
	t.Helper()
	dir := t.TempDir()
	audioData := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x80\x3e\x00\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	midiData := []byte("MThd\x00\x00\x00\x06\x00\x00\x00\x01\x01\xe0MTrk\x00\x00\x00\x04\x00\xff\x2f\x00")
	audioRel := "assets/audio/reference.wav"
	midiRel := "assets/midi/motif.mid"
	for rel, data := range map[string][]byte{audioRel: audioData, midiRel: midiData} {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(abs, data, 0o644); err != nil {
			t.Fatalf("write asset: %v", err)
		}
	}
	sum := func(data []byte) string {
		digest := sha256.Sum256(data)
		return hex.EncodeToString(digest[:])
	}
	plan := legamedesign.AuditionPlan{
		SchemaVersion:      legamedesign.AuditionPlanSchemaVersion,
		CardID:             "demo-audition-plan",
		ProducesAudioAsset: false,
		Instruments: []legamedesign.PlanInstrument{
			{ID: "keys-soft", Plugin: "VST3-Surge XT-1e1bcfb-190e4fbd", DisplayName: "中性键盘"},
		},
		FXChains: []legamedesign.PlanFXChain{
			{ID: "chain-hall", DisplayName: "大厅混响", Slots: []legamedesign.PlanFXSlot{
				{ID: "slot-hall", Plugin: "VST3-Pro-R-4a9c6a0", Params: map[string]float64{"mix": 0.25}},
			}},
		},
		Tracks: []legamedesign.PlanTrack{
			{ID: "audio-track", Name: "原曲参考", Role: "reference", SourceKind: "material_audio", Material: "ref-audio", FXChain: "chain-hall"},
			{ID: "midi-track", Name: "参考动机", Role: "reference", SourceKind: "material_midi", Material: "motif-midi", Instrument: "keys-soft", FXChain: "chain-hall"},
			{ID: "existing-track", Name: "已有参考轨", Role: "reference", Instrument: "keys-soft", FXChain: "chain-hall"},
		},
		Nodes: []legamedesign.PlanNode{
			{NodeID: "n-audio", Audition: &legamedesign.PlanAudition{
				SourceKind: "material_audio", Material: "ref-audio", Chain: "chain-hall",
				Transport: legamedesign.PlanTransport{Loop: true, StartSeconds: 0, EndSeconds: 4, Stop: "user"},
			}},
			{NodeID: "n-midi", Audition: &legamedesign.PlanAudition{
				SourceKind: "material_midi", Material: "motif-midi", Instrument: "keys-soft", Chain: "chain-hall",
				Transport: legamedesign.PlanTransport{Loop: true, StartSeconds: 0, EndSeconds: 0, Stop: "user"},
			}},
			{NodeID: "n-track", Audition: &legamedesign.PlanAudition{
				SourceKind: "track", Track: "existing-track",
				Transport: legamedesign.PlanTransport{Loop: false, StartSeconds: 1, EndSeconds: 3, Stop: "user"},
			}},
			{NodeID: "n-answer", Audition: &legamedesign.PlanAudition{SourceKind: "answer_track", Step: "p1"}},
		},
		Assets: []legamedesign.PlanAsset{
			{MaterialID: "ref-audio", Kind: "audio_clip", File: audioRel, SHA256: sum(audioData)},
			{MaterialID: "motif-midi", Kind: "midi_reference", File: midiRel, SHA256: sum(midiData)},
		},
	}
	raw, err := json.MarshalIndent(plan, "  ", "  ")
	if err != nil {
		t.Fatalf("marshal plan: %v", err)
	}
	planPath := filepath.Join(dir, "demo-audition-plan.audition.plan.json")
	if err := os.WriteFile(planPath, append(raw, '\n'), 0o644); err != nil {
		t.Fatalf("write plan: %v", err)
	}
	return &materialPlanFixture{Dir: dir, PlanPath: planPath, AudioRel: audioRel, MIDIRel: midiRel}
}

// materialTestServer 建材料端点 httptest 服务（四路由 + 假内核发送缝）。
func materialTestServer(t *testing.T) (*httptest.Server, *chatAuditionKernel) {
	t.Helper()
	kernel := &chatAuditionKernel{tracks: []any{
		map[string]any{"track_id": "trk-existing-1", "track_name": "已有参考轨", "type": "hybrid", "muted": false},
	}}
	server := &Server{lessonKernelSendOverride: kernel.send}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/legame/audition/material":
			server.handleLegameAuditionMaterial(w, r)
		case "/agent/legame/audition/material/stop":
			server.handleLegameAuditionMaterialStop(w, r)
		case "/agent/legame/audition/material/status":
			server.handleLegameAuditionMaterialStatus(w, r)
		case "/agent/legame/audition/material/switch_fx":
			server.handleLegameAuditionMaterialSwitchFX(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, kernel
}

func materialPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp, err := http.Post(stub.URL+path, "application/json", strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return resp.StatusCode, decoded
}

func materialBody(planPath, nodeID string) map[string]any {
	return map[string]any{"plan_path": planPath, "node_id": nodeID}
}

func lastAuditionCommands(kernel *chatAuditionKernel) []string {
	return kernel.names()
}

// TestLegameAuditionMaterialAudio：audio 来源命令序 + 无乐器 + fx + 秒窗 loop 播放。
func TestLegameAuditionMaterialAudio(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-audio"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("material(audio) 应 200/ok，got %d %v", status, receipt)
	}
	if receipt["source_kind"] != "material_audio" || receipt["card_id"] != "demo-audition-plan" {
		t.Fatalf("audio 回执来源错: %v", receipt)
	}
	if receipt["instrument_plugin_id"] != "" || receipt["params_verified"] != float64(0) {
		t.Fatalf("audio 材料不应挂乐器: %v", receipt)
	}
	fxIDs, _ := receipt["fx_plugin_ids"].([]any)
	if len(fxIDs) != 1 {
		t.Fatalf("audio fx_plugin_ids=%v", receipt["fx_plugin_ids"])
	}
	window, _ := receipt["window_seconds"].([]any)
	if len(window) != 2 || window[0] != float64(0) || window[1] != float64(4) {
		t.Fatalf("audio window_seconds=%v（want [0,4]）", receipt["window_seconds"])
	}
	names := lastAuditionCommands(kernel)
	prefix := strings.Join(names[:3], ",")
	if prefix != "add_track,rename_track,import_media_to_track" {
		t.Fatalf("audio 装配命令序=%v", names)
	}
	if kernel.count("set_plugin_param") != 0 {
		t.Fatalf("audio 材料不得写乐器参数: %v", names)
	}
	tail := names[len(names)-3:]
	if strings.Join(tail, ",") != "transport_set_loop,seek,play" {
		t.Fatalf("audio 播放命令序尾=%v", tail)
	}
	if receipt["audio_self_contained"] != false || receipt["produces_audio_asset"] != false {
		t.Fatalf("audio 自包含/产 wav 披露错: %v/%v", receipt["audio_self_contained"], receipt["produces_audio_asset"])
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestLegameAuditionMaterialMIDI：MIDI 来源命令序 + Surge+10 参读回 + End=0 用 clip 长度定尾。
func TestLegameAuditionMaterialMIDI(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-midi"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("material(midi) 应 200/ok，got %d %v", status, receipt)
	}
	if receipt["source_kind"] != "material_midi" || receipt["params_verified"] != float64(10) {
		t.Fatalf("midi 回执错: %v", receipt)
	}
	if receipt["instrument_plugin_id"] == "" {
		t.Fatalf("midi 材料须挂乐器: %v", receipt)
	}
	// End=0 开窗 → 用假内核 import 回执的 length_seconds=3 定尾。
	window, _ := receipt["window_seconds"].([]any)
	if len(window) != 2 || window[0] != float64(0) || window[1] != float64(3) {
		t.Fatalf("midi End=0 应用 clip 长度定尾 [0,3]，got %v", receipt["window_seconds"])
	}
	names := lastAuditionCommands(kernel)
	if !strings.Contains(strings.Join(names[:3], ","), "add_track,rename_track,import_midi_to_track") {
		t.Fatalf("midi 装配命令序=%v", names)
	}
	if kernel.count("set_plugin_param") != 10 {
		t.Fatalf("midi 乐器写参=%d（应 10）", kernel.count("set_plugin_param"))
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestLegameAuditionMaterialExistingTrack：已有轨来源不重建轨，按侧车轨名定位并补挂。
func TestLegameAuditionMaterialExistingTrack(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-track"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("material(track) 应 200/ok，got %d %v", status, receipt)
	}
	if receipt["track_id"] != "trk-existing-1" || receipt["source_kind"] != "track" {
		t.Fatalf("已有轨来源回执错: %v", receipt)
	}
	names := lastAuditionCommands(kernel)
	for _, forbidden := range []string{"add_track", "rename_track", "import_media_to_track", "import_midi_to_track"} {
		for _, got := range names {
			if got == forbidden {
				t.Fatalf("已有轨来源不得重建轨（出现 %s）: %v", forbidden, names)
			}
		}
	}
	if kernel.count("set_plugin_param") != 10 || kernel.count("get_project_state") < 1 {
		t.Fatalf("已有轨补挂/定位命令缺失: %v", names)
	}
	window, _ := receipt["window_seconds"].([]any)
	if len(window) != 2 || window[0] != float64(1) || window[1] != float64(3) {
		t.Fatalf("已有轨窗口=%v（want [1,3]）", receipt["window_seconds"])
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestLegameAuditionMaterialReplayAndStop：同键重播复用轨（不重复 add_track）；stop/status 幂等。
func TestLegameAuditionMaterialReplayAndStop(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	body := materialBody(fixture.PlanPath, "n-audio")
	if status, _ := materialPost(t, stub, "/agent/legame/audition/material", body); status != http.StatusOK {
		t.Fatalf("首次起播失败")
	}
	status, replay := materialPost(t, stub, "/agent/legame/audition/material", body)
	if status != http.StatusOK || replay["replay"] != true {
		t.Fatalf("同键重播应 replay=true: %d %v", status, replay)
	}
	if kernel.count("add_track") != 1 {
		t.Fatalf("重播不得重复建轨（add_track=%d）", kernel.count("add_track"))
	}
	status, statusReceipt := materialPost(t, stub, "/agent/legame/audition/material/status", body)
	if status != http.StatusOK || statusReceipt["active"] != true || statusReceipt["is_playing"] != true {
		t.Fatalf("status 应 active/is_playing=true: %v", statusReceipt)
	}
	status, stopReceipt := materialPost(t, stub, "/agent/legame/audition/material/stop", body)
	if status != http.StatusOK || stopReceipt["is_playing"] != false {
		t.Fatalf("stop 应 200/is_playing=false: %v", stopReceipt)
	}
	if status, _ := materialPost(t, stub, "/agent/legame/audition/material/stop", body); status != http.StatusOK {
		t.Fatalf("重复 stop 应幂等 200")
	}
	status, statusReceipt = materialPost(t, stub, "/agent/legame/audition/material/status", body)
	if status != http.StatusOK || statusReceipt["is_playing"] != false {
		t.Fatalf("stop 后 status is_playing 应 false: %v", statusReceipt)
	}
}

// TestLegameAuditionMaterialSwitchFXSuccess：切换 FX（删节点成功）→ 停播换 FX 再播。
func TestLegameAuditionMaterialSwitchFXSuccess(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	body := materialBody(fixture.PlanPath, "n-audio")
	if status, _ := materialPost(t, stub, "/agent/legame/audition/material", body); status != http.StatusOK {
		t.Fatalf("起播失败")
	}
	switchBody := map[string]any{"plan_path": fixture.PlanPath, "node_id": "n-audio", "fx_plugin_identifier": "VST3-Pro-Q-1"}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material/switch_fx", switchBody)
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("switch_fx 应 200/ok: %d %v", status, receipt)
	}
	if receipt["degraded"] != false || receipt["new_plugin_id"] == "" || receipt["is_playing"] != true {
		t.Fatalf("switch_fx 成功回执错: %v", receipt)
	}
	names := lastAuditionCommands(kernel)
	// 全量命令序：起播（含首个 play）之后再出现 stop→transport_clear_loop→delete_plugin→rack_add_node→play。
	firstPlay := -1
	for i, name := range names {
		if name == "play" {
			firstPlay = i
			break
		}
	}
	if firstPlay < 0 {
		t.Fatalf("起播无 play: %v", names)
	}
	tail := names[firstPlay+1:]
	tailJoined := strings.Join(tail, ",")
	if !strings.HasPrefix(tailJoined, "stop,transport_clear_loop") {
		t.Fatalf("switch_fx 应先停播: %v", tail)
	}
	if kernel.count("delete_plugin") != 1 || kernel.count("rack_add_node") < 2 {
		t.Fatalf("switch_fx 命令计数错: %v", names)
	}
	assertChatAuditionNoWavFaces(t, kernel)
}

// TestLegameAuditionMaterialSwitchFXDegraded：删节点不可用 → 降级保留旧 FX + 追加新 FX + 回执写明。
func TestLegameAuditionMaterialSwitchFXDegraded(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, kernel := materialTestServer(t)
	body := materialBody(fixture.PlanPath, "n-audio")
	if status, _ := materialPost(t, stub, "/agent/legame/audition/material", body); status != http.StatusOK {
		t.Fatalf("起播失败")
	}
	kernel.deletePluginFail = true
	switchBody := map[string]any{"plan_path": fixture.PlanPath, "node_id": "n-audio", "fx_plugin_identifier": "VST3-Pro-Q-2"}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material/switch_fx", switchBody)
	if status != http.StatusOK {
		t.Fatalf("降级 switch_fx 应 200: %d %v", status, receipt)
	}
	if receipt["degraded"] != true || receipt["degraded_reason"] == "" {
		t.Fatalf("删节点失败须 degraded+原因: %v", receipt)
	}
}

// TestLegameAuditionMaterialFailHonest 侧车缺失/schema/资产 sha/audio+instrument 冲突/answer_track。
func TestLegameAuditionMaterialFailHonest(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, _ := materialTestServer(t)

	t.Run("plan-missing", func(t *testing.T) {
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material",
			map[string]any{"plan_path": filepath.Join(t.TempDir(), "nope.audition.plan.json")})
		if status != http.StatusNotFound {
			t.Fatalf("缺侧车应 404，got %d %v", status, receipt)
		}
		errEnvelope, _ := receipt["error"].(map[string]any)
		if errEnvelope["code"] != "audition_plan_missing" || !strings.Contains(errEnvelope["message"].(string), "侧车") {
			t.Fatalf("缺侧车失败码/消息错: %v", receipt["error"])
		}
	})

	t.Run("bad-schema", func(t *testing.T) {
		dir := t.TempDir()
		planPath := filepath.Join(dir, "bad.audition.plan.json")
		bad := `{"schema_version":"vit.legame_audition_plan.v9","card_id":"x","produces_audio_asset":false,"instruments":[],"fx_chains":[],"tracks":[],"nodes":[],"assets":[],"runtime_operations":[]}`
		if err := os.WriteFile(planPath, []byte(bad), 0o644); err != nil {
			t.Fatalf("write plan: %v", err)
		}
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", map[string]any{"plan_path": planPath})
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("未知 schema 应 422，got %d %v", status, receipt)
		}
	})

	t.Run("asset-sha-mismatch", func(t *testing.T) {
		tampered := writeMaterialPlanFixture(t)
		assetPath := filepath.Join(tampered.Dir, filepath.FromSlash(tampered.AudioRel))
		if err := os.WriteFile(assetPath, []byte("tampered audio bytes"), 0o644); err != nil {
			t.Fatalf("tamper asset: %v", err)
		}
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(tampered.PlanPath, "n-audio"))
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("资产 sha 不符应 422，got %d %v", status, receipt)
		}
		errEnvelope, _ := receipt["error"].(map[string]any)
		if errEnvelope["code"] != "audition_plan_asset_mismatch" {
			t.Fatalf("资产失败码错: %v", receipt["error"])
		}
	})

	t.Run("audio-with-instrument-conflict", func(t *testing.T) {
		conflict := writeMaterialPlanFixture(t)
		raw, err := os.ReadFile(conflict.PlanPath)
		if err != nil {
			t.Fatalf("read plan: %v", err)
		}
		planText := strings.Replace(string(raw), `"source_kind": "material_audio",\n        "material": "ref-audio",`, `"source_kind": "material_audio",\n        "material": "ref-audio",\n        "instrument": "keys-soft",`, 1)
		if planText == string(raw) {
			// 兼容 marshal 后的紧凑/缩进形态：用通用替换。
			planText = strings.Replace(string(raw), "\"material\": \"ref-audio\",", "\"material\": \"ref-audio\",\n        \"instrument\": \"keys-soft\",", 1)
		}
		// 直接改结构更稳：用 JSON 解码再写回。
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err == nil {
			if nodes, ok := decoded["nodes"].([]any); ok {
				for _, node := range nodes {
					entry, _ := node.(map[string]any)
					if entry != nil && entry["node_id"] == "n-audio" {
						audition, _ := entry["audition"].(map[string]any)
						if audition != nil {
							audition["instrument"] = "keys-soft"
						}
					}
				}
			}
			if updated, marshalErr := json.MarshalIndent(decoded, "  ", "  "); marshalErr == nil {
				if writeErr := os.WriteFile(conflict.PlanPath, append(updated, '\n'), 0o644); writeErr != nil {
					t.Fatalf("write conflict plan: %v", writeErr)
				}
			}
		}
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(conflict.PlanPath, "n-audio"))
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("audio+instrument 冲突应 422，got %d %v", status, receipt)
		}
	})

	t.Run("answer-track-rejected", func(t *testing.T) {
		status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-answer"))
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("answer_track 应 422，got %d %v", status, receipt)
		}
		errEnvelope, _ := receipt["error"].(map[string]any)
		if !strings.Contains(errEnvelope["message"].(string), "course") && !strings.Contains(errEnvelope["message"].(string), "实践步") {
			t.Fatalf("answer_track 失败消息应指向 R1 端点: %v", receipt["error"])
		}
	})
}

// TestLegameAuditionMaterialTrackMissing 已有轨名在工程内不存在 → 中文 fail-honest（不重建）。
func TestLegameAuditionMaterialTrackMissing(t *testing.T) {
	fixture := writeMaterialPlanFixture(t)
	stub, _ := materialTestServer(t)
	raw, err := os.ReadFile(fixture.PlanPath)
	if err != nil {
		t.Fatalf("read plan: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if tracks, ok := decoded["tracks"].([]any); ok {
		for _, row := range tracks {
			entry, _ := row.(map[string]any)
			if entry != nil && entry["id"] == "existing-track" {
				entry["name"] = "不存在的已有轨"
			}
		}
	}
	updated, err := json.MarshalIndent(decoded, "  ", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(fixture.PlanPath, append(updated, '\n'), 0o644); err != nil {
		t.Fatalf("write plan: %v", err)
	}
	status, receipt := materialPost(t, stub, "/agent/legame/audition/material", materialBody(fixture.PlanPath, "n-track"))
	if status != http.StatusConflict {
		t.Fatalf("轨缺失应 409（fail-honest），got %d %v", status, receipt)
	}
	errEnvelope, _ := receipt["error"].(map[string]any)
	if !strings.Contains(errEnvelope["message"].(string), "找不到") {
		t.Fatalf("轨缺失消息应中文可读: %v", receipt["error"])
	}
}
