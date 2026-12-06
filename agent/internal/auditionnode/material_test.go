package auditionnode

// 607 S3b：材料试听 runtime（material_audio / material_midi / 已有轨）假 send 单测——
// 命令序/回执/参数读回/不重建已有轨/零 render/零 play_material。

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func audioMaterialAsset() MaterialAsset {
	return MaterialAsset{MaterialID: "reference-audio", Kind: MaterialKindAudioClip,
		FilePath: "D:/pkg/legame/cards/demo/assets/audio/reference.wav", SHA256: strings.Repeat("a", 64)}
}

func midiMaterialAsset() MaterialAsset {
	return MaterialAsset{MaterialID: "motif-midi", Kind: MaterialKindMIDIReference,
		FilePath: "D:/pkg/legame/cards/demo/assets/midi/motif.mid", SHA256: strings.Repeat("b", 64)}
}

func oneSlotFXChain(pluginID string) FXChain {
	return FXChain{Slots: []FXSlot{{PluginID: pluginID}}}
}

// TestAssembleMaterialAudioTracks 钉住 audio 命令序 + 无乐器 + FX + 秒窗播放。
func TestAssembleMaterialAudioTracks(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	receipt, err := player.AssembleMaterialTrack(context.Background(), MaterialTrackSpec{
		TrackName: "原曲参考",
		Material:  audioMaterialAsset(),
		FXChain:   oneSlotFXChain("VST3-Pro-R-1"),
	})
	if err != nil {
		t.Fatalf("AssembleMaterialTrack(audio): %v", err)
	}
	if receipt.TrackID == "" || receipt.ClipID == "" || receipt.MaterialKind != MaterialKindAudioClip {
		t.Fatalf("audio 装配回执错: %+v", receipt)
	}
	wantCommands := []string{"add_track", "rename_track", "import_media_to_track", "rack_add_node(fx)"}
	if got := strings.Join(receipt.Commands, ","); got != strings.Join(wantCommands, ",") {
		t.Fatalf("audio 装配命令序=%q，want %q", got, wantCommands)
	}
	names := fake.names()
	if names[0] != "add_track" || names[1] != "rename_track" || names[2] != "import_media_to_track" {
		t.Fatalf("audio 命令序前三条错: %v", names)
	}
	importCmd := fake.firstOf("import_media_to_track")
	if importCmd["media_type"] != "audio" || importCmd["start_time"] != 0 || importCmd["track_id"] != receipt.TrackID {
		t.Fatalf("import_media_to_track 参数错: %+v", importCmd)
	}
	if fake.count("set_plugin_param") != 0 || fake.count("rack_add_node") != 1 {
		t.Fatalf("audio 不应加乐器（set_plugin_param=%d rack=%d）", fake.count("set_plugin_param"), fake.count("rack_add_node"))
	}
	if len(receipt.FXPluginIDs) != 1 {
		t.Fatalf("audio FX 回执=%v", receipt.FXPluginIDs)
	}
	// 播放：loop + 秒窗（[0,4]）。
	playReceipt, err := player.PlayTransport(context.Background(), 0, 4, true)
	if err != nil {
		t.Fatalf("PlayTransport(audio): %v", err)
	}
	if got := strings.Join(playReceipt.Commands, ","); got != "transport_set_loop,seek,play" {
		t.Fatalf("audio 播放命令序=%q", got)
	}
	if !playReceipt.IsPlaying {
		t.Fatalf("audio 播放应 is_playing")
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}

// TestAssembleMaterialMIDITracks 钉住 MIDI 命令序 + 乐器 10 参读回 + FX + 播放。
func TestAssembleMaterialMIDITracks(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	inst := softKeysInstrument()
	receipt, err := player.AssembleMaterialTrack(context.Background(), MaterialTrackSpec{
		TrackName:  "参考动机",
		Material:   midiMaterialAsset(),
		Instrument: &inst,
		FXChain:    oneSlotFXChain("VST3-Pro-R-2"),
	})
	if err != nil {
		t.Fatalf("AssembleMaterialTrack(midi): %v", err)
	}
	if receipt.MaterialKind != MaterialKindMIDIReference || receipt.ClipID != "clip-midi-1" {
		t.Fatalf("midi 装配回执错: %+v", receipt)
	}
	if receipt.InstrumentPluginID == "" || receipt.ParamsVerified != 10 {
		t.Fatalf("midi 乐器未挂/参数未读回: %+v", receipt)
	}
	names := fake.names()
	if names[0] != "add_track" || names[1] != "rename_track" || names[2] != "import_midi_to_track" {
		t.Fatalf("midi 命令序前三条错: %v", names)
	}
	importCmd := fake.firstOf("import_midi_to_track")
	if importCmd["file_path"] != midiMaterialAsset().FilePath || importCmd["start_time_beats"] != 0 {
		t.Fatalf("import_midi_to_track 参数错: %+v", importCmd)
	}
	if fake.count("set_plugin_param") != 10 {
		t.Fatalf("midi 乐器写参=%d（应 10）", fake.count("set_plugin_param"))
	}
	if fake.count("rack_add_node") != 2 { // 乐器 + FX
		t.Fatalf("midi rack_add_node=%d（应乐器+FX=2）", fake.count("rack_add_node"))
	}
	playReceipt, err := player.PlayTransport(context.Background(), 0, 3, false)
	if err != nil {
		t.Fatalf("PlayTransport(midi): %v", err)
	}
	if got := strings.Join(playReceipt.Commands, ","); got != "seek,play" {
		t.Fatalf("midi 非循环播放命令序=%q", got)
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}

// TestAudioMaterialRejectsInstrument audio 材料不加乐器（装配声明错 → fail-honest 零命令）。
func TestAudioMaterialRejectsInstrument(t *testing.T) {
	fake := &fakeKernel{}
	inst := softKeysInstrument()
	_, err := NewPlayer(fake.send).AssembleMaterialTrack(context.Background(), MaterialTrackSpec{
		TrackName: "原曲参考", Material: audioMaterialAsset(), Instrument: &inst,
	})
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeInvalidInput {
		t.Fatalf("audio+instrument 须 invalid_input，got %v", err)
	}
	if len(fake.commands) != 0 {
		t.Fatalf("非法装配不得下发命令: %v", fake.names())
	}
}

// TestMaterialKindClosedSet 未知材料 kind → fail-honest 零命令。
func TestMaterialKindClosedSet(t *testing.T) {
	fake := &fakeKernel{}
	_, err := NewPlayer(fake.send).AssembleMaterialTrack(context.Background(), MaterialTrackSpec{
		TrackName: "x", Material: MaterialAsset{MaterialID: "m", Kind: "material_group", FilePath: "x.json"},
	})
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeInvalidInput {
		t.Fatalf("未知 kind 须 invalid_input，got %v", err)
	}
	if len(fake.commands) != 0 {
		t.Fatalf("非法 kind 不得下发命令: %v", fake.names())
	}
}

// TestEnsureTrackChainDoesNotRebuildTrack 已有轨补挂 instrument/fx：不 add_track/不 import。
func TestEnsureTrackChainDoesNotRebuildTrack(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	inst := softKeysInstrument()
	receipt, err := player.EnsureTrackChain(context.Background(), "trk-existing-1", &inst, oneSlotFXChain("VST3-Pro-R-3"))
	if err != nil {
		t.Fatalf("EnsureTrackChain: %v", err)
	}
	if receipt.TrackID != "trk-existing-1" || receipt.InstrumentPluginID == "" || receipt.ParamsVerified != 10 {
		t.Fatalf("已有轨补挂回执错: %+v", receipt)
	}
	names := fake.names()
	for _, forbidden := range []string{"add_track", "rename_track", "import_media_to_track", "import_midi_to_track"} {
		for _, got := range names {
			if got == forbidden {
				t.Fatalf("已有轨模式不得重建轨（出现 %s）: %v", forbidden, names)
			}
		}
	}
	if fake.count("rack_add_node") != 2 || fake.count("set_plugin_param") != 10 {
		t.Fatalf("已有轨补挂参数错: %v", names)
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}

// TestFindTrackByName 只读按名找已有轨；缺失=no_track。
func TestFindTrackByName(t *testing.T) {
	state := map[string]any{"status": "ok", "state": map[string]any{
		"tracks": []any{
			map[string]any{"track_id": "trk-1", "track_name": "参考与示范"},
			map[string]any{"track_id": "trk-2", "track_name": "原曲参考"},
		},
	}}
	player := NewPlayer((&fakeKernel{state: state}).send)
	trackID, err := player.FindTrackByName(context.Background(), "原曲参考")
	if err != nil || trackID != "trk-2" {
		t.Fatalf("按名找轨: id=%q err=%v", trackID, err)
	}
	_, err = player.FindTrackByName(context.Background(), "不存在的轨")
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeNoTrack {
		t.Fatalf("缺失轨须 no_track，got %v", err)
	}
}

// TestRemoveFX 删除 FX 节点；内核拒绝=错误（调用方降级回执）。
func TestRemoveFX(t *testing.T) {
	fake := &fakeKernel{}
	if err := NewPlayer(fake.send).RemoveFX(context.Background(), "trk-1", "plugin-fx-1"); err != nil {
		t.Fatalf("RemoveFX: %v", err)
	}
	if fake.count("delete_plugin") != 1 {
		t.Fatalf("delete_plugin 次数=%d", fake.count("delete_plugin"))
	}
	fakeErr := &fakeKernel{deletePluginErr: true}
	if err := NewPlayer(fakeErr.send).RemoveFX(context.Background(), "trk-1", "plugin-fx-1"); err == nil {
		t.Fatalf("删节点不可用须如实报错")
	}
}

// TestPlayTransportWindow 自足秒窗播放；非法窗口=零命令。
func TestPlayTransportWindow(t *testing.T) {
	fake := &fakeKernel{}
	player := NewPlayer(fake.send)
	_, err := player.PlayTransport(context.Background(), 2, 2, true)
	var auditionErr *Error
	if !errors.As(err, &auditionErr) || auditionErr.Code != CodeInvalidWindow {
		t.Fatalf("非法窗口须 invalid_window，got %v", err)
	}
	if len(fake.commands) != 0 {
		t.Fatalf("非法窗口不得下发命令: %v", fake.names())
	}
	receipt, err := player.PlayTransport(context.Background(), 1, 3, true)
	if err != nil || !receipt.IsPlaying || receipt.LoopStart != 1 || receipt.LoopEnd != 3 {
		t.Fatalf("秒窗播放回执错: %+v err=%v", receipt, err)
	}
	assertZeroRenderAndMaterialAudition(t, fake)
}
