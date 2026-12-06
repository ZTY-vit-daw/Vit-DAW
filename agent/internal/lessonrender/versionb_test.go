package lessonrender

// VERSIONB-ARRANGE-1 单测：B 编配规则（低音/和声）、A/B 产物指纹差异、渲染轨
// 清理调用序列、失败注入诚实返回、以及"B 编配不改变 A 版命令序列"锚点。
// 全部走进程内 fake 内核（零真实栈）；写盘只落 t.TempDir()。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonrun"
)

func noteListEqual(got, want []lessonrun.SnapNote) error {
	if len(got) != len(want) {
		return fmt.Errorf("note count %d != %d (got %+v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Pitch != want[i].Pitch ||
			abs64(got[i].Start-want[i].Start) > 1e-9 ||
			abs64(got[i].Duration-want[i].Duration) > 1e-9 {
			return fmt.Errorf("note %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	return nil
}

// 低音规则：每小节首音低八度、起点=小节起点、时值=小节长。
func TestVersionBBassRule(t *testing.T) {
	req := lessonrun.RenderPairRequest{
		Notes: []lessonrun.SnapNote{
			{Start: 0, Duration: 1, Pitch: 60},     // 小节 0 首音
			{Start: 1.5, Duration: 0.5, Pitch: 64}, // 同小节后续音（忽略）
			{Start: 2, Duration: 2, Pitch: 62},     // 小节 1 首音
			{Start: 4.5, Duration: 1.5, Pitch: 67}, // 小节 2 首音
		},
		MeterNum: 2, MeterDen: 4,
		SourceMIDFileName: "render_src.mid",
	}
	arr, err := buildVersionBArrangement(req)
	if err != nil {
		t.Fatalf("arrangement: %v", err)
	}
	if arr.BarBeats != 2 {
		t.Fatalf("bar beats = %v, want 2 (2/4)", arr.BarBeats)
	}
	bass := arr.Layers[1]
	if bass.Role != arrangeRoleBass || bass.Name != versionBBassTrackName {
		t.Fatalf("bass layer wrong: %+v", bass)
	}
	want := []lessonrun.SnapNote{
		{Start: 0, Duration: 2, Pitch: 48},
		{Start: 2, Duration: 2, Pitch: 50},
		{Start: 4, Duration: 2, Pitch: 55},
	}
	if err := noteListEqual(bass.Notes, want); err != nil {
		t.Fatalf("bass rule: %v", err)
	}
}

// 和声规则：每 min(小节长,2) 拍窗口取首音构根/三/五（各低八度基准）。
func TestVersionBHarmonyRule(t *testing.T) {
	req := lessonrun.RenderPairRequest{
		Notes: []lessonrun.SnapNote{
			{Start: 0, Duration: 1, Pitch: 60},
			{Start: 1, Duration: 0.5, Pitch: 64}, // 同窗口后续音（忽略）
			{Start: 2, Duration: 1, Pitch: 62},
			{Start: 3, Duration: 0.5, Pitch: 65},
			{Start: 4, Duration: 4, Pitch: 67},
		},
		MeterNum: 4, MeterDen: 4,
		SourceMIDFileName: "render_src.mid",
	}
	arr, err := buildVersionBArrangement(req)
	if err != nil {
		t.Fatalf("arrangement: %v", err)
	}
	if arr.BarBeats != 4 || arr.HarmonyStepBeats != 2 {
		t.Fatalf("bar/step = %v/%v, want 4/2 (4/4 → 每两拍换和弦)", arr.BarBeats, arr.HarmonyStepBeats)
	}
	harmony := arr.Layers[2]
	if harmony.Role != arrangeRoleHarmony || harmony.Name != versionBHarmonyTrackName {
		t.Fatalf("harmony layer wrong: %+v", harmony)
	}
	want := []lessonrun.SnapNote{
		{Start: 0, Duration: 2, Pitch: 48}, // 60-12 根
		{Start: 0, Duration: 2, Pitch: 52}, // +4 三度
		{Start: 0, Duration: 2, Pitch: 55}, // +7 五度
		{Start: 2, Duration: 2, Pitch: 50}, // 62-12
		{Start: 2, Duration: 2, Pitch: 54},
		{Start: 2, Duration: 2, Pitch: 57},
		{Start: 4, Duration: 2, Pitch: 55}, // 67-12
		{Start: 4, Duration: 2, Pitch: 59},
		{Start: 4, Duration: 2, Pitch: 62},
	}
	if err := noteListEqual(harmony.Notes, want); err != nil {
		t.Fatalf("harmony rule: %v", err)
	}
	// 2/4 小节：窗口=小节（每小节换一次）。
	sq := req
	sq.MeterNum, sq.MeterDen = 2, 4
	arr2, err := buildVersionBArrangement(sq)
	if err != nil {
		t.Fatalf("arrangement 2/4: %v", err)
	}
	if arr2.HarmonyStepBeats != 2 || arr2.BarBeats != 2 {
		t.Fatalf("2/4 step/bar = %v/%v, want 2/2", arr2.HarmonyStepBeats, arr2.BarBeats)
	}
}

// 非法拍号 fail-closed（不猜默认拍号）。
func TestVersionBArrangementInvalidMeter(t *testing.T) {
	_, err := buildVersionBArrangement(lessonrun.RenderPairRequest{
		Notes:    testNotes,
		MeterNum: 0, MeterDen: 4,
	})
	if err == nil || !strings.Contains(err.Error(), "meter") {
		t.Fatalf("invalid meter must fail closed, got %v", err)
	}
}

// A 版命令序列锚点：B 编配改造前后 A 段（至 A 渲染轨删除）逐条不变。
func TestRenderPairVersionACommandSequenceUnchanged(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	if _, err := renderer.RenderPair(context.Background(), req); err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	golden := []string{
		"get_project_state",
		"add_track",
		"rename_track track_id=t5 name=成曲渲染·版本A",
		"set_mute track_id=t5 mute=false",
		"import_midi_to_track track_id=t5 start_time_beats=0 file=render_src.mid",
		"get_midi_clip_notes track_id=t5",
		"instantiate_plugin track_id=t5",
		"set_plugin_param track_id=t5 param_id=371918428 value=0 confirmed=true",
		"set_plugin_param track_id=t5 param_id=371918429 value=0 confirmed=true",
		"set_plugin_param track_id=t5 param_id=1788975242 value=0 confirmed=true",
		"set_plugin_param track_id=t5 param_id=1788975274 value=0 confirmed=true",
		"set_plugin_param track_id=t5 param_id=954746817 value=0 confirmed=true",
		"set_plugin_param track_id=t5 param_id=1945359057 value=0.38 confirmed=true",
		"set_plugin_param track_id=t5 param_id=8095466 value=0.12 confirmed=true",
		"set_plugin_param track_id=t5 param_id=874858726 value=0.55 confirmed=true",
		"set_plugin_param track_id=t5 param_id=1669861066 value=0.35 confirmed=true",
		"set_plugin_param track_id=t5 param_id=1298982072 value=0.75 confirmed=true",
		"start_render bit_depth=16 file=version_a.wav",
		"delete_track track_id=t5",
	}
	if len(kernel.seq) < len(golden)+1 {
		t.Fatalf("command sequence too short: %d", len(kernel.seq))
	}
	for i, want := range golden {
		if kernel.seq[i] != want {
			t.Fatalf("version A command %d changed:\n got %q\nwant %q", i, kernel.seq[i], want)
		}
	}
	if kernel.seq[len(golden)] != "add_track" {
		t.Fatalf("after A segment expected B track creation, got %q", kernel.seq[len(golden)])
	}
}

// B 与 A 产物指纹不同（同一学生音符输入；fake 按渲染时内容派生音频）。
func TestRenderPairVersionBFingerprintDiffersFromA(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	kernel.startRender = func(path string, bitDepth int) error { return kernel.writeContentDerivedWav(path) }
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	if receipt.VersionA.SHA256 == "" || receipt.VersionB.SHA256 == "" {
		t.Fatal("sha256 missing")
	}
	if receipt.VersionA.SHA256 == receipt.VersionB.SHA256 {
		t.Fatalf("A/B 产物指纹相同（%s）——B 编配未生效", receipt.VersionA.SHA256)
	}
	// B 渲染时点：三轨编配同在且非静音，课轨全静音。
	renderTracks := 0
	for _, tr := range kernel.renderSnap {
		if strings.HasPrefix(tr.Name, "成曲渲染·版本B") {
			renderTracks++
			if tr.Muted {
				t.Fatalf("编配轨 %s 渲染时不得静音", tr.Name)
			}
		}
	}
	if renderTracks != 3 {
		t.Fatalf("B render tracks = %d, want 3 (melody/bass/harmony)", renderTracks)
	}
	report := readRenderReport(t, req.OutputDir)
	versionB, _ := report["version_b"].(map[string]any)
	layers, _ := versionB["layers"].([]any)
	if len(layers) != 3 {
		t.Fatalf("report layers = %d, want 3", len(layers))
	}
	wantRoles := []string{arrangeRoleMelody, arrangeRoleBass, arrangeRoleHarmony}
	wantCounts := []float64{4, 4, 12} // 2/4 四拍输入：4 旋律 / 4 低音 / 4 窗口×3 和弦音
	for i, raw := range layers {
		row, _ := raw.(map[string]any)
		if row["role"] != wantRoles[i] {
			t.Fatalf("layer %d role = %v, want %v", i, row["role"], wantRoles[i])
		}
		if row["note_count"] != wantCounts[i] {
			t.Fatalf("layer %d note_count = %v, want %v", i, row["note_count"], wantCounts[i])
		}
	}
	arrangement, _ := versionB["arrangement"].(map[string]any)
	if arrangement["bar_beats"] != 2.0 || arrangement["harmony_step_beats"] != 2.0 {
		t.Fatalf("arrangement facts wrong: %+v", arrangement)
	}
}

// 渲染轨清理调用序列：按建轨序（旋律→低音→和声）删三轨，再按账还原 mute；
// 终态零残留 + 轨数/mute 亲证。
func TestRenderPairVersionBCleanupSequence(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	if !receipt.MutesRestored {
		t.Fatalf("mutes must restore: %+v", receipt)
	}
	if receipt.TracksBefore != 4 || receipt.TracksAfter != 4 {
		t.Fatalf("track ledger broken: before=%d after=%d", receipt.TracksBefore, receipt.TracksAfter)
	}
	report := readRenderReport(t, req.OutputDir)
	versionB, _ := report["version_b"].(map[string]any)
	created, _ := versionB["created_tracks"].([]any)
	if len(created) != 3 {
		t.Fatalf("created_tracks = %v, want 3", versionB["created_tracks"])
	}
	wantIDs := make([]string, 0, 3)
	wantNames := []string{versionBMelodyTrackName, versionBBassTrackName, versionBHarmonyTrackName}
	for i, raw := range created {
		row, _ := raw.(map[string]any)
		id, _ := row["track_id"].(string)
		if id == "" || row["track_name"] != wantNames[i] {
			t.Fatalf("created_tracks[%d] = %+v, want name %s", i, row, wantNames[i])
		}
		wantIDs = append(wantIDs, id)
	}
	// 定位 B 渲染段，抽取 delete_track 子序列（必须恰为建轨序三条）。
	bStart := -1
	for i, line := range kernel.seq {
		if line == "start_render bit_depth=16 file=version_b.wav" {
			bStart = i
			break
		}
	}
	if bStart < 0 {
		t.Fatal("version B start_render not observed")
	}
	var deleted []string
	for _, line := range kernel.seq[bStart+1:] {
		if strings.HasPrefix(line, "delete_track track_id=") {
			deleted = append(deleted, strings.TrimPrefix(line, "delete_track track_id="))
		}
	}
	if strings.Join(deleted, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("delete sequence = %v, want %v (melody→bass→harmony)", deleted, wantIDs)
	}
	// mute 还原必须在三轨删除之后（逐轨台账还原）。
	lastDelete := bStart
	for i := bStart + 1; i < len(kernel.seq); i++ {
		if strings.HasPrefix(kernel.seq[i], "delete_track track_id=") {
			lastDelete = i
		}
	}
	restores := 0
	for _, line := range kernel.seq[lastDelete+1:] {
		if strings.HasPrefix(line, "set_mute ") && strings.HasSuffix(line, "mute=true") {
			restores++
		}
	}
	if restores != 4 {
		t.Fatalf("mute restore calls after deletes = %d, want 4: %v", restores, kernel.seq[lastDelete+1:])
	}
	// 终态零残留：只剩四条课轨，且无渲染/编配轨。
	if len(kernel.tracks) != 4 {
		t.Fatalf("tracks after = %d, want 4", len(kernel.tracks))
	}
	for _, tr := range kernel.tracks {
		if strings.HasPrefix(tr.Name, "成曲渲染") {
			t.Fatalf("render track leaked: %s", tr.Name)
		}
	}
}

// 失败注入（写音阶段）：第三次 import（低音轨）失败 → 返回错误并披露轨角色+
// 阶段，已建三轨清理干净、mute 还原、报告落盘披露 created_tracks。
func TestRenderPairVersionBImportFailureInjection(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	kernel.fail = map[string]int{"import_midi_to_track": 2} // A=1, B 旋律=2 通过, B 低音=3 失败
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err == nil {
		t.Fatal("injected import failure must surface")
	}
	if !strings.Contains(err.Error(), "低音") {
		t.Fatalf("error must disclose failing layer: %v", err)
	}
	if !strings.Contains(err.Error(), "import") {
		t.Fatalf("error must disclose stage: %v", err)
	}
	assertNoRenderTrackResidue(t, kernel)
	if receipt.TracksAfter != 4 || !receipt.MutesRestored {
		t.Fatalf("teardown after failure: after=%d mutes_restored=%v", receipt.TracksAfter, receipt.MutesRestored)
	}
	report := readRenderReport(t, req.OutputDir)
	versionB, _ := report["version_b"].(map[string]any)
	created, _ := versionB["created_tracks"].([]any)
	if len(created) != 3 {
		t.Fatalf("report created_tracks = %v, want 3 (全部已建轨披露)", versionB["created_tracks"])
	}
}

// 失败注入（建轨阶段）：第三次 add_track（低音轨）失败 → 错误披露阶段，已建
// 旋律轨清理干净（不得留下半套编配）。
func TestRenderPairVersionBTrackCreateFailure(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	kernel.fail = map[string]int{"add_track": 2} // A=1, B 旋律=2 通过, B 低音=3 失败
	_, err := renderer.RenderPair(context.Background(), req)
	if err == nil {
		t.Fatal("injected add_track failure must surface")
	}
	if !strings.Contains(err.Error(), "低音") || !strings.Contains(err.Error(), "add_track") {
		t.Fatalf("error must disclose layer+stage: %v", err)
	}
	assertNoRenderTrackResidue(t, kernel)
}

func assertNoRenderTrackResidue(t *testing.T, kernel *fakeKernel) {
	t.Helper()
	if len(kernel.tracks) != 4 {
		t.Fatalf("tracks after failure = %d, want 4", len(kernel.tracks))
	}
	for _, tr := range kernel.tracks {
		if strings.HasPrefix(tr.Name, "成曲渲染") {
			t.Fatalf("render track leaked after failure: %s", tr.Name)
		}
	}
}

func readRenderReport(t *testing.T, dir string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "render_report.json"))
	if err != nil {
		t.Fatalf("render_report.json: %v", err)
	}
	var report map[string]any
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("render_report.json parse: %v", err)
	}
	return report
}
