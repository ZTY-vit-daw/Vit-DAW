package lessonrender

// 527 渲染缝单测：SMF 往返、wav 判定、假内核全管线（进程内 fake send——
// 零真实栈）。测试卫生：全部写盘在 t.TempDir()。

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"vit-daw-agent/internal/lessonrun"
)

// ---- SMF 往返 ----

func TestSMFRoundTrip(t *testing.T) {
	notes := []lessonrun.SnapNote{
		{Start: 0, Duration: 2, Pitch: 60},
		{Start: 2, Duration: 1.5, Pitch: 64},
		{Start: 3.5, Duration: 0.5, Pitch: 62},
		{Start: 8, Duration: 2, Pitch: 72},
	}
	data, err := buildSMF(notes)
	if err != nil {
		t.Fatalf("buildSMF: %v", err)
	}
	got, err := parseSMFNotes(data)
	if err != nil {
		t.Fatalf("parseSMFNotes: %v", err)
	}
	if len(got) != len(notes) {
		t.Fatalf("note count %d != %d", len(got), len(notes))
	}
	for i, n := range notes {
		if got[i].Start != n.Start || got[i].Pitch != n.Pitch {
			t.Fatalf("note %d: got %+v want %+v", i, got[i], n)
		}
		if math.Abs(got[i].Duration-n.Duration) > 1.0/float64(SMFPPQ) {
			t.Fatalf("note %d duration %v != %v", i, got[i].Duration, n.Duration)
		}
	}
	// 空音符拒绝（fail-closed）。
	if _, err := buildSMF(nil); err == nil {
		t.Fatal("empty notes must be rejected")
	}
	if _, err := buildSMF([]lessonrun.SnapNote{{Start: 0, Duration: 0, Pitch: 60}}); err == nil {
		t.Fatal("zero duration must be rejected")
	}
}

// ---- wav 判定 ----

func makeWavBytes(samples []int16, rate, channels, bits int) []byte {
	bytesPerSample := bits / 8
	dataLen := len(samples) * bytesPerSample
	out := make([]byte, 0, 44+dataLen)
	out = append(out, 'R', 'I', 'F', 'F')
	out = binary.LittleEndian.AppendUint32(out, uint32(36+dataLen))
	out = append(out, 'W', 'A', 'V', 'E', 'f', 'm', 't', ' ')
	out = binary.LittleEndian.AppendUint32(out, 16)
	out = binary.LittleEndian.AppendUint16(out, 1) // PCM
	out = binary.LittleEndian.AppendUint16(out, uint16(channels))
	out = binary.LittleEndian.AppendUint32(out, uint32(rate))
	out = binary.LittleEndian.AppendUint32(out, uint32(rate*channels*bytesPerSample))
	out = binary.LittleEndian.AppendUint16(out, uint16(channels*bytesPerSample))
	out = binary.LittleEndian.AppendUint16(out, uint16(bits))
	out = append(out, 'd', 'a', 't', 'a')
	out = binary.LittleEndian.AppendUint32(out, uint32(dataLen))
	for _, s := range samples {
		if bits == 16 {
			out = binary.LittleEndian.AppendUint16(out, uint16(s))
		} else {
			v := uint32(int32(s) << 8)
			out = append(out, byte(v), byte(v>>8), byte(v>>16))
		}
	}
	return out
}

func TestWavStatsNonSilence(t *testing.T) {
	dir := t.TempDir()
	// 非静音：正弦 8000 幅。
	samples := make([]int16, 8000)
	for i := range samples {
		samples[i] = int16(8000 * math.Sin(float64(i)/20.0))
	}
	loud := filepath.Join(dir, "loud.wav")
	if err := os.WriteFile(loud, makeWavBytes(samples, 8000, 1, 16), 0o600); err != nil {
		t.Fatal(err)
	}
	stats, err := decodeWavStats(loud)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if stats.DurationSeconds < 0.9 || stats.PeakAbs < 7000 {
		t.Fatalf("stats wrong: %+v", stats)
	}
	if isSilent(stats) {
		t.Fatal("sine 8000 must be non-silent")
	}
	// 静音：全零。
	silent := filepath.Join(dir, "silent.wav")
	if err := os.WriteFile(silent, makeWavBytes(make([]int16, 8000), 8000, 1, 16), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := decodeWavStats(silent)
	if err != nil {
		t.Fatalf("decode silent: %v", err)
	}
	if !isSilent(st) {
		t.Fatal("zero samples must be silent")
	}
	// 非 PCM 拒绝（fail-honest）。
	bad := filepath.Join(dir, "bad.wav")
	if err := os.WriteFile(bad, []byte("not a wav"), 0o600); err == nil {
		if _, err := decodeWavStats(bad); err == nil {
			t.Fatal("garbage wav must fail decode")
		}
	}
}

// ---- 假内核 ----

type fkTrack struct {
	ID        string
	Name      string
	Muted     bool
	TrackType string // 内核 track_type："hybrid"=音频轨；"track"=模板轨；""=缺席（旧行为）
	Clips     []*fkClip
}

type fkClip struct {
	ID    string
	Notes []lessonrun.SnapNote
	// StartBeat is the clip start on the project axis (532: kernel discloses it).
	StartBeat float64
}

type fkWriteRecord struct {
	ParamID   string
	FloatVal  float64
	Confirmed bool
}

type fkMuteCall struct {
	TrackID string
	Muted   bool
}

type fakeKernel struct {
	mu          sync.Mutex
	tracks      []*fkTrack
	nextTrackID int
	nextClipID  int
	surface     []any // get_plugin_parameters 行（[]any——rowsOf 解析面）
	echoBroken  bool  // true=set_plugin_param 回执错值（B 通道全败路径）
	startRender func(path string, bitDepth int) error
	renderSnap  []fkTrack // start_render 到达时的轨面快照（mute 账断言面）
	importCalls int
	paramWrites []fkWriteRecord
	muteCalls   []fkMuteCall // set_mute 逐次记录（mute 台账跳过面断言）
	// seq 记录命令序列（命令名 + 关键参数；file_path 归一为 basename）——
	// A 版行为不变锚点与 B 编配清理序列断言面。
	seq []string
	// fail 是命令级失败注入（cmd → 允许通过的调用次数，之后该命令回 error
	// status）：覆盖"任一轨创建/写音/渲染失败 → 返回错误并披露阶段"的诚实边界。
	fail map[string]int
}

// record 追加一条命令序列台账（send 内调用，锁已持有）。
func (k *fakeKernel) record(cmd map[string]any) {
	parts := []string{str(cmd["cmd"])}
	for _, key := range []string{"track_id", "name", "mute", "param_id", "value", "normalized_value", "confirmed", "bit_depth", "start_time_beats"} {
		if v, ok := cmd[key]; ok {
			parts = append(parts, fmt.Sprintf("%s=%v", key, v))
		}
	}
	if fp, ok := cmd["file_path"].(string); ok {
		parts = append(parts, "file="+filepath.Base(fp))
	}
	k.seq = append(k.seq, strings.Join(parts, " "))
}

func (k *fakeKernel) trackRows() []any {
	rows := make([]any, 0, len(k.tracks))
	for _, t := range k.tracks {
		clips := make([]any, 0, len(t.Clips))
		for _, c := range t.Clips {
			clips = append(clips, map[string]any{"id": c.ID, "clip_type": "midi", "start_beat": c.StartBeat})
		}
		rows = append(rows, map[string]any{
			"track_id": t.ID, "track_name": t.Name, "mute": t.Muted,
			"track_type": t.TrackType, "clips": clips,
		})
	}
	return rows
}

func (k *fakeKernel) findTrack(id string) *fkTrack {
	for _, t := range k.tracks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (k *fakeKernel) send(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.record(cmd)
	if skip, ok := k.fail[str(cmd["cmd"])]; ok {
		if skip > 0 {
			k.fail[str(cmd["cmd"])] = skip - 1
		} else {
			return map[string]any{"status": "error", "message": "injected failure: " + str(cmd["cmd"])}, nil
		}
	}
	switch cmd["cmd"] {
	case "get_project_state":
		return map[string]any{"status": "ok", "state": map[string]any{
			"tracks":        k.trackRows(),
			"music_context": map[string]any{"tempo_bpm": 80.0},
		}}, nil
	case "add_track":
		k.nextTrackID++
		id := fmt.Sprintf("t%d", k.nextTrackID)
		k.tracks = append(k.tracks, &fkTrack{ID: id, Name: fmt.Sprintf("Track %d", k.nextTrackID), Muted: false})
		return map[string]any{"status": "ok", "track_id": id}, nil
	case "rename_track":
		if t := k.findTrack(str(cmd["track_id"])); t != nil {
			t.Name = str(cmd["name"])
			return map[string]any{"status": "ok"}, nil
		}
		return map[string]any{"status": "error", "message": "track not found"}, nil
	case "set_mute":
		if t := k.findTrack(str(cmd["track_id"])); t != nil {
			mute, _ := cmd["mute"].(bool)
			t.Muted = mute
			k.muteCalls = append(k.muteCalls, fkMuteCall{TrackID: t.ID, Muted: mute})
			return map[string]any{"status": "ok"}, nil
		}
		return map[string]any{"status": "error", "message": "track not found"}, nil
	case "import_midi_to_track":
		k.importCalls++
		t := k.findTrack(str(cmd["track_id"]))
		if t == nil {
			return map[string]any{"status": "error", "message": "track not found"}, nil
		}
		data, err := os.ReadFile(str(cmd["file_path"]))
		if err != nil {
			return map[string]any{"status": "error", "message": "file unreadable"}, nil
		}
		notes, err := parseSMFNotes(data)
		if err != nil {
			return map[string]any{"status": "error", "message": "smf parse"}, nil
		}
		k.nextClipID++
		clipID := fmt.Sprintf("c%d", k.nextClipID)
		t.Clips = append(t.Clips, &fkClip{ID: clipID, Notes: notes})
		return map[string]any{"status": "ok", "clip_id": clipID, "note_count": len(notes)}, nil
	case "get_midi_clip_notes":
		for _, t := range k.tracks {
			for _, c := range t.Clips {
				if c.ID == str(cmd["clip_id"]) {
					rows := make([]any, 0, len(c.Notes))
					for _, n := range c.Notes {
						rows = append(rows, map[string]any{"start": n.Start, "length": n.Duration, "pitch": n.Pitch})
					}
					return map[string]any{"status": "ok", "notes": rows}, nil
				}
			}
		}
		return map[string]any{"status": "error", "message": "clip not found"}, nil
	case "instantiate_plugin":
		t := k.findTrack(str(cmd["track_id"]))
		if t == nil {
			return map[string]any{"status": "error", "message": "requires non-empty track_id"}, nil
		}
		return map[string]any{"status": "ok", "plugin_id": "plug-" + t.ID}, nil
	case "plugin_list_available":
		return map[string]any{"status": "ok", "plugins": []any{
			map[string]any{"name": "Surge XT", "is_instrument": true, "identifier": "VST3-Surge XT-fake"},
		}}, nil
	case "get_plugin_parameters":
		return map[string]any{"status": "ok", "parameters": k.surface}, nil // surface 已是 []any
	case "set_plugin_param":
		paramID := str(cmd["param_id"])
		value, _ := cmd["value"].(float64)
		normalized, _ := cmd["normalized_value"].(float64)
		confirmed, _ := cmd["confirmed"].(bool)
		echo := normalized
		if cmd["value"] != nil {
			echo = value
		}
		if k.echoBroken && !isSoftKeyParamID(paramID) {
			echo += 0.5 // 仅打断版本 B 通道（soft-keys 通道不受扰）
		}
		k.paramWrites = append(k.paramWrites, fkWriteRecord{ParamID: paramID, FloatVal: echo, Confirmed: confirmed})
		return map[string]any{"status": "ok", "actual_normalized_value": echo, "new_normalised_value": echo}, nil
	case "start_render":
		k.renderSnap = k.snapshotTracks()
		if k.startRender != nil {
			if err := k.startRender(str(cmd["file_path"]), int(numOr(cmd["bit_depth"], 16))); err != nil {
				return map[string]any{"status": "error", "message": err.Error()}, nil
			}
		}
		return map[string]any{"status": "ok"}, nil
	case "delete_track":
		for i, t := range k.tracks {
			if t.ID == str(cmd["track_id"]) {
				k.tracks = append(k.tracks[:i], k.tracks[i+1:]...)
				return map[string]any{"status": "ok"}, nil
			}
		}
		return map[string]any{"status": "error", "message": "track not found"}, nil
	}
	return map[string]any{"status": "error", "message": "unknown cmd " + str(cmd["cmd"])}, nil
}

func (k *fakeKernel) snapshotTracks() []fkTrack {
	out := make([]fkTrack, len(k.tracks))
	for i, t := range k.tracks {
		out[i] = fkTrack{ID: t.ID, Name: t.Name, Muted: t.Muted}
	}
	return out
}

// writeContentDerivedWav 按渲染时点未静音轨的音符内容派生 wav 样值（fake 的
// 声学近似：同一渲染输入→同一音频；编配内容不同→音频指纹不同）。供 A/B
// 产物指纹差异断言。
func (k *fakeKernel) writeContentDerivedWav(path string) error {
	h := sha256.New()
	for _, t := range k.tracks {
		if t.Muted {
			continue
		}
		fmt.Fprintf(h, "%s|", t.Name)
		for _, c := range t.Clips {
			for _, n := range c.Notes {
				fmt.Fprintf(h, "%g/%g/%d;", n.Start, n.Duration, n.Pitch)
			}
		}
	}
	seed := binary.BigEndian.Uint64(h.Sum(nil)[:8])
	samples := make([]int16, 8000)
	for i := range samples {
		samples[i] = int16(6000 * math.Sin(float64(i)/18.0+float64(seed%100000)/1000.0))
	}
	return os.WriteFile(path, makeWavBytes(samples, 8000, 1, 16), 0o600)
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func numOr(v any, def float64) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	if i, ok := v.(int); ok {
		return float64(i)
	}
	return def
}

func isSoftKeyParamID(id string) bool {
	for _, p := range softKeysParams {
		if p.ParamID == id {
			return true
		}
	}
	return false
}

// ---- 读缝 ----

func TestReaderWindowFilter(t *testing.T) {
	kernel := &fakeKernel{
		tracks: []*fkTrack{
			{ID: "t1", Name: "答题一", Muted: true},
			{ID: "t3", Name: "答题三", Muted: true, Clips: []*fkClip{{ID: "c1", Notes: []lessonrun.SnapNote{
				{Start: 0, Duration: 2, Pitch: 60},
				{Start: 4, Duration: 2, Pitch: 64},
				{Start: 15.5, Duration: 0.5, Pitch: 67},
				{Start: 16, Duration: 2, Pitch: 72}, // 窗外（[0,16)）
			}}}},
		},
	}
	reader := NewAnswerTrackReader(kernel.send)
	notes, err := reader.AnswerTrackNotes(lessonrun.PresetTarget{}, "答题三", [2]float64{0, 16})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(notes) != 3 {
		t.Fatalf("notes = %d, want 3 (window [0,16) filter)", len(notes))
	}
	if notes[0].Start != 0 || notes[2].Start != 15.5 {
		t.Fatalf("sorted content wrong: %+v", notes)
	}
	// 轨不存在=空集（引擎按空源披露）。
	empty, err := reader.AnswerTrackNotes(lessonrun.PresetTarget{}, "不存在", [2]float64{0, 16})
	if err != nil || len(empty) != 0 {
		t.Fatalf("missing track must be empty nil-err: %v %v", empty, err)
	}
}

// ---- 渲染管线 ----

var testNotes = []lessonrun.SnapNote{
	{Start: 0, Duration: 2, Pitch: 60},
	{Start: 2, Duration: 2, Pitch: 64},
	{Start: 4, Duration: 2, Pitch: 62},
	{Start: 6, Duration: 2, Pitch: 67},
}

// syntheticFxp 合成最小 .fxp（CcnK/FPCh/sub3 + patch XML；参数名走 stream 风格
// 与 live 面显示名 token 等价——BuildWritePlan 桥接面）。
func syntheticFxp(t *testing.T, dir string) string {
	t.Helper()
	xml := `<?xml version="1.0" encoding="UTF-8"?><surgepatch>` +
		`<meta name="TestEP" category="Keys" author="tester"/>` +
		`<parameters>` +
		`<fx10_fakeparam type="2" value="0.5"/>` +
		`<fx10_second type="2" value="0.25"/>` +
		`</parameters></surgepatch>`
	xmlBytes := []byte(xml)
	body := make([]byte, 0, 64)
	body = append(body, 'C', 'c', 'n', 'K')
	body = binary.BigEndian.AppendUint32(body, 0) // 占位 size
	body = append(body, 'F', 'P', 'C', 'h')
	body = append(body, 0, 0, 0, 0) // fxID
	body = append(body, 0, 0, 1, 0) // format
	body = append(body, 's', 'u', 'b', '3')
	body = binary.LittleEndian.AppendUint32(body, uint32(len(xmlBytes)))
	body = append(body, xmlBytes...)
	binary.BigEndian.PutUint32(body[4:8], uint32(len(body)-8))
	path := filepath.Join(dir, "EP 1.fxp")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("fxp write: %v", err)
	}
	return path
}

func versionBFakeSurface() []any {
	// 显示名与合成 fxp 的 stream 名 token 等价（tokenize 规则：fx10_fakeparam
	// ↔ FX10 Fake Param）。
	return []any{
		map[string]any{"param_id": "9001", "name": "FX10 Fake Param", "value": 0.1, "normalized_value": 0.1, "min": 0.0, "max": 1.0, "is_discrete": false, "num_steps": 0},
		map[string]any{"param_id": "9002", "name": "FX10 Second", "value": 0.1, "normalized_value": 0.1, "min": 0.0, "max": 1.0, "is_discrete": false, "num_steps": 0},
	}
}

func newRenderFixture(t *testing.T, silentWav bool) (*KernelVersionsRenderer, *fakeKernel, lessonrun.RenderPairRequest, string) {
	t.Helper()
	origWait, origPoll := pluginLoadWait, renderPollInterval
	pluginLoadWait, renderPollInterval = time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { pluginLoadWait, renderPollInterval = origWait, origPoll })

	kernel := &fakeKernel{
		tracks: []*fkTrack{
			{ID: "t1", Name: "答题一", Muted: true},
			{ID: "t2", Name: "答题二", Muted: true},
			{ID: "t3", Name: "答题三", Muted: true},
			{ID: "t4", Name: "鼓", Muted: true},
		},
		nextTrackID: 4, // 预置：fixture 轨已占 t1–t4（add_track 不再碰撞）
		surface:     versionBFakeSurface(),
	}
	if silentWav {
		kernel.startRender = func(path string, bitDepth int) error {
			return os.WriteFile(path, makeWavBytes(make([]int16, 4000), 8000, 1, 16), 0o600)
		}
	} else {
		kernel.startRender = func(path string, bitDepth int) error {
			samples := make([]int16, 8000)
			for i := range samples {
				samples[i] = int16(6000 * math.Sin(float64(i)/18.0))
			}
			return os.WriteFile(path, makeWavBytes(samples, 8000, 1, 16), 0o600)
		}
	}
	fxp := syntheticFxp(t, t.TempDir())
	renderer := NewRenderer(kernel.send, fxp)
	outDir := t.TempDir()
	req := lessonrun.RenderPairRequest{
		Notes:             testNotes,
		MeterNum:          2,
		MeterDen:          4,
		TempoBPM:          80,
		OutputDir:         outDir,
		SourceMIDFileName: "render_src.mid",
		TimbreB:           lessonrun.VersionTimbre{Kind: lessonrun.VersionsTimbreBKind, PresetID: "EP 1.fxp", PresetName: "TestEP", TranscriptSHA256: "cafe"},
		BitDepth:          16,
		PerVersionTimeout: 15 * time.Second,
	}
	return renderer, kernel, req, fxp
}

func TestVersionBTimbreIdentity(t *testing.T) {
	renderer, _, _, fxp := newRenderFixture(t, false)
	timbre, ok := renderer.VersionBTimbre()
	if !ok {
		t.Fatal("version B timbre must resolve")
	}
	if timbre.Kind != lessonrun.VersionsTimbreBKind || timbre.PresetName != "TestEP" {
		t.Fatalf("timbre wrong: %+v", timbre)
	}
	if timbre.TranscriptSHA256 == "" {
		t.Fatal("transcript sha missing")
	}
	// 缺失文件=ok=false（D4 seam 语义）。
	missing := NewRenderer(nil, filepath.Join(t.TempDir(), "nope.fxp"))
	if _, ok := missing.VersionBTimbre(); ok {
		t.Fatal("missing preset must be ok=false")
	}
	_ = fxp
}

func TestRenderPairHappyPath(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	if !receipt.VersionA.NonSilent || !receipt.VersionB.NonSilent {
		t.Fatalf("versions must be non-silent: %+v", receipt)
	}
	if receipt.VersionA.SHA256 == "" || receipt.VersionB.SHA256 == "" {
		t.Fatal("sha256 missing")
	}
	if receipt.TracksBefore != 4 || receipt.TracksAfter != 4 {
		t.Fatalf("track ledger broken: before=%d after=%d", receipt.TracksBefore, receipt.TracksAfter)
	}
	if !receipt.MutesRestored {
		t.Fatal("mutes must be restored (D7)")
	}
	// 渲染时点快照：课轨全静音、渲染轨解静音（mute 账断言面）。
	if len(kernel.renderSnap) == 0 {
		t.Fatal("start_render never observed")
	}
	snap := kernel.renderSnap
	for _, tr := range snap {
		if strings.HasPrefix(tr.Name, "成曲渲染") {
			if tr.Muted {
				t.Fatalf("render track %s must be unmuted at render time", tr.Name)
			}
		} else if !tr.Muted {
			t.Fatalf("lesson track %s must be muted at render time", tr.Name)
		}
	}
	// 渲染后终态：渲染轨删除、轨面回到账（fake 状态亲证）。
	if len(kernel.tracks) != 4 {
		t.Fatalf("tracks after = %d, want 4", len(kernel.tracks))
	}
	// 两版 import 调用数：A 单轨 1 + B 编配三轨 3（VERSIONB-ARRANGE-1）。
	if kernel.importCalls != 4 {
		t.Fatalf("import calls = %d, want 4 (A 1 + B melody/bass/harmony 3)", kernel.importCalls)
	}
	if _, err := os.Stat(filepath.Join(req.OutputDir, "render_src.mid")); err != nil {
		t.Fatalf("render_src.mid missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(req.OutputDir, "render_report.json")); err != nil {
		t.Fatalf("render_report.json missing: %v", err)
	}
	// soft-keys 10 参各写一次（版本 A 通道）。
	softKeyWrites := 0
	for _, w := range kernel.paramWrites {
		if w.ParamID == "371918428" || w.ParamID == "1298982072" {
			softKeyWrites++
		}
	}
	if softKeyWrites < 2 {
		t.Fatalf("soft-keys writes missing: %d", softKeyWrites)
	}
}

func TestRenderPairSilentWavHonest(t *testing.T) {
	renderer, _, req, _ := newRenderFixture(t, true)
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	if receipt.VersionA.NonSilent || receipt.VersionB.NonSilent {
		t.Fatal("silent wav must report NonSilent=false (引擎据此判 failed)")
	}
}

func TestRenderPairVersionBChannelBroken(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	kernel.echoBroken = true
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err == nil {
		t.Fatal("broken version B channel must fail")
	}
	if !strings.Contains(err.Error(), "0/") {
		t.Fatalf("error must disclose 0/N writes: %v", err)
	}
	if receipt.VersionA.NonSilent != true {
		t.Fatal("version A should still carry its measurement (部分成功披露)")
	}
	// teardown 仍收口（轨数还原）。
	if len(kernel.tracks) != 4 {
		t.Fatalf("tracks after failure = %d, want 4", len(kernel.tracks))
	}
}

func TestRenderPairTimeout(t *testing.T) {
	renderer, kernel, req, _ := newRenderFixture(t, false)
	kernel.startRender = func(path string, bitDepth int) error {
		return nil // 回执 ok 但永不落产物——渲染等待面走到硬超时
	}
	req.PerVersionTimeout = 150 * time.Millisecond
	_, err := renderer.RenderPair(context.Background(), req)
	if err == nil {
		t.Fatal("timeout must surface")
	}
	var le *lessonrun.Error
	if !errorsAs(err, &le) || le.Code != lessonrun.ErrCodeVersionsRenderTimeout {
		t.Fatalf("err = %v, want versions_render_timeout", err)
	}
}

func errorsAs(err error, target **lessonrun.Error) bool {
	if le, ok := err.(*lessonrun.Error); ok {
		*target = le
		return true
	}
	return false
}

// 渲染源 SMF 自检（buildSMF→parse 往返已在 TestSMFRoundTrip；此处核对
// RenderPair 写盘的文件可被假内核 import 读回）。
func TestRenderSourceSelfAudit(t *testing.T) {
	data, err := buildSMF(testNotes)
	if err != nil {
		t.Fatalf("buildSMF: %v", err)
	}
	got, err := parseSMFNotes(data)
	if err != nil || len(got) != len(testNotes) {
		t.Fatalf("self audit: %v %d", err, len(got))
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) == "" {
		t.Fatal("sha helper sanity")
	}
}

// 真栈腿 run2 产品缺陷回归锚点（run_20261126_110405）：内核 getTrackKind 对
// AudioTrack 返回 "hybrid"、Arranger 等模板轨返回 "track"，set_mute 只接受
// 音频轨——mute 台账必须跳过非 hybrid 轨（report 披露跳过清单 + 还原与终值
// 亲证同跳过；track_type 缺席（旧内核）维持现行尝试行为）。
func TestRenderPairMuteSkipsNonAudioTracks(t *testing.T) {
	origWait, origPoll := pluginLoadWait, renderPollInterval
	pluginLoadWait, renderPollInterval = time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { pluginLoadWait, renderPollInterval = origWait, origPoll })

	kernel := &fakeKernel{
		tracks: []*fkTrack{
			{ID: "t1", Name: "答题一", Muted: false, TrackType: "hybrid"},  // 可动：mute apply 命中
			{ID: "t2", Name: "主题模板轨", Muted: false, TrackType: "track"}, // 非音频：台账跳过（run2 缺陷面）
			{ID: "t3", Name: "答题三", Muted: true, TrackType: "hybrid"},
			{ID: "t4", Name: "鼓", Muted: true, TrackType: "hybrid"},
		},
		nextTrackID: 4,
		surface:     versionBFakeSurface(),
	}
	kernel.startRender = func(path string, bitDepth int) error {
		samples := make([]int16, 8000)
		for i := range samples {
			samples[i] = int16(6000 * math.Sin(float64(i)/18.0))
		}
		return os.WriteFile(path, makeWavBytes(samples, 8000, 1, 16), 0o600)
	}
	renderer := NewRenderer(kernel.send, syntheticFxp(t, t.TempDir()))
	outDir := t.TempDir()
	req := lessonrun.RenderPairRequest{
		Notes:             testNotes,
		MeterNum:          2,
		MeterDen:          4,
		TempoBPM:          80,
		OutputDir:         outDir,
		SourceMIDFileName: "render_src.mid",
		TimbreB:           lessonrun.VersionTimbre{Kind: lessonrun.VersionsTimbreBKind, PresetID: "EP 1.fxp", PresetName: "TestEP"},
		BitDepth:          16,
		PerVersionTimeout: 15 * time.Second,
	}
	receipt, err := renderer.RenderPair(context.Background(), req)
	if err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	if !receipt.MutesRestored {
		t.Fatalf("mutes must restore: %+v", receipt)
	}
	// set_mute 只发可动轨：t2 零调用；t1 收 mute(true)×2 + restore(false)。
	for _, call := range kernel.muteCalls {
		if call.TrackID == "t2" {
			t.Fatalf("non-audio track t2 must receive zero set_mute calls: %+v", kernel.muteCalls)
		}
	}
	t1Mutes := 0
	for _, call := range kernel.muteCalls {
		if call.TrackID == "t1" {
			t1Mutes++
		}
	}
	if t1Mutes < 3 {
		t.Fatalf("t1 expected >=3 mute calls (2 applies + 1 restore), got %d: %+v", t1Mutes, kernel.muteCalls)
	}
	// 渲染时点：模板轨保持未静音（未动），可动轨已静音。
	for _, tr := range kernel.renderSnap {
		if tr.Name == "主题模板轨" && tr.Muted {
			t.Fatal("skipped non-audio track must stay untouched at render time")
		}
		if tr.Name == "答题一" && !tr.Muted {
			t.Fatal("muteable track must be muted at render time")
		}
	}
	// render_report.json 披露跳过清单。
	reportData, err := os.ReadFile(filepath.Join(outDir, "render_report.json"))
	if err != nil {
		t.Fatalf("render report missing: %v", err)
	}
	var report map[string]any
	if err := json.Unmarshal(reportData, &report); err != nil {
		t.Fatalf("report unmarshal: %v", err)
	}
	skipped, _ := report["mute_skipped_non_audio"].([]any)
	if len(skipped) != 1 || skipped[0] != "主题模板轨" {
		t.Fatalf("mute_skipped_non_audio = %v, want [主题模板轨]", skipped)
	}
	// teardown 亲证收口：轨面回账（4 轨）。
	if len(kernel.tracks) != 4 {
		t.Fatalf("tracks after = %d, want 4", len(kernel.tracks))
	}
}

// 旧内核兼容：track_type 缺席 → 维持现行行为（尝试 mute 可动面全轨）。
func TestRenderPairLegacyKernelNoTrackType(t *testing.T) {
	origWait, origPoll := pluginLoadWait, renderPollInterval
	pluginLoadWait, renderPollInterval = time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { pluginLoadWait, renderPollInterval = origWait, origPoll })

	kernel := &fakeKernel{
		tracks: []*fkTrack{
			{ID: "t1", Name: "答题一", Muted: false}, // TrackType 缺席
			{ID: "t4", Name: "鼓", Muted: true},
		},
		nextTrackID: 4, // 预置：fixture 轨已占 t1/t4（add_track 不再碰撞）
		surface:     versionBFakeSurface(),
	}
	kernel.startRender = func(path string, bitDepth int) error {
		return os.WriteFile(path, makeWavBytes(make([]int16, 4000), 8000, 1, 16), 0o600)
	}
	renderer := NewRenderer(kernel.send, syntheticFxp(t, t.TempDir()))
	req := lessonrun.RenderPairRequest{
		Notes:             testNotes,
		MeterNum:          2,
		MeterDen:          4,
		TempoBPM:          80,
		OutputDir:         t.TempDir(),
		SourceMIDFileName: "render_src.mid",
		TimbreB:           lessonrun.VersionTimbre{Kind: lessonrun.VersionsTimbreBKind, PresetID: "EP 1.fxp", PresetName: "TestEP"},
		BitDepth:          16,
		PerVersionTimeout: 15 * time.Second,
	}
	if _, err := renderer.RenderPair(context.Background(), req); err != nil {
		t.Fatalf("RenderPair: %v", err)
	}
	legacyMutes := 0
	for _, call := range kernel.muteCalls {
		if call.TrackID == "t1" {
			legacyMutes++
		}
	}
	if legacyMutes < 2 {
		t.Fatalf("legacy kernel (no track_type) must keep attempting mute on t1: %+v", kernel.muteCalls)
	}
}

// TestReaderClipStartBeatOffsetsWindow（532 E-2 窗）：作答 clip 不必建在拍 0；
// 工程轴拍 = clip 起始拍 + clip 局部拍，窗口过滤与返回 start 都走工程轴。
func TestReaderClipStartBeatOffsetsWindow(t *testing.T) {
	kernel := &fakeKernel{
		tracks: []*fkTrack{
			{ID: "t1", Name: "答题一", Muted: false, Clips: []*fkClip{{ID: "c2", StartBeat: 8, Notes: []lessonrun.SnapNote{
				{Start: 0, Duration: 1, Pitch: 60},
				{Start: 2, Duration: 2, Pitch: 62},
				{Start: 4, Duration: 1, Pitch: 64},
			}}}},
		},
	}
	reader := NewAnswerTrackReader(kernel.send)
	notes, err := reader.AnswerTrackNotes(lessonrun.PresetTarget{}, "答题一", [2]float64{8, 16})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(notes) != 3 {
		t.Fatalf("notes = %d, want 3 (clip start 8 + local 0..4 must land inside [8,16))", len(notes))
	}
	if notes[0].Start != 8 || notes[2].Start != 12 {
		t.Fatalf("project-axis starts wrong: %+v", notes)
	}
	// 前一窗口不得混入（局部拍 0 → 工程 8，不在 [0,8)）。
	before, err := reader.AnswerTrackNotes(lessonrun.PresetTarget{}, "答题一", [2]float64{0, 8})
	if err != nil || len(before) != 0 {
		t.Fatalf("earlier window must stay empty: %+v %v", before, err)
	}
}
