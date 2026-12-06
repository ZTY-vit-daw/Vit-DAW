package lessonrender

// KernelVersionsRenderer：lessonrun.VersionsRenderer 的生产实现（527 契约
// §2.2 管线逐条）。513 型：瞬态渲染轨 + 读前写后台账（D7 显式还原——s19 无
// A2 重放面）+ Surge 音色态逐参写读回 + start_render + NON-SILENCE 判定。
//
// 版本 A = 384 legD soft-keys 中性旋律音色（513 SOFT_KEYS_PARAMS 逐字，value
// 面 + confirmed + actual_normalized_value 读回 |Δ|≤1e-3）。
// 版本 B = D4 冻结候选 EP 1（Surge XT 工厂 .fxp）→ srcpreset 转写 → live 面
// BuildWritePlan → normalized_value 面逐参写 + CheckReadback。诚实边界=验通
// 道不验音色保真（473 同款）；单参写失败如实披露进 render_report，全部失败
// 或写入计划为空=versions_render_failed（通道坏，不冒充渲染成功）。
//
// 时长语义：DurationSeconds 是披露位（渲染文件时长含工程既有内容的影响——
// 课堂工程允许 pre-existing content）；NON-SILENCE 是 ready 唯一硬判据；
// 两边界的时长±10% 断言归真栈腿 fixture 工程（契约 §10-A1）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/srcpreset"
)

// 513 渲染装置的 Surge 解析常量（lesson_render_materials.py:85/100-111 逐字）。
const (
	surgeDirectIdentifier = "VST3-Surge XT-1e1bcfb-190e4fbd"
	surgeNeedle           = "surge xt"

	renderSettleBytes = 44 // wav header 最小字节数（513 :791 同参）
	readbackTolerance = 1e-3
)

// renderPollInterval 是渲染产物轮询间隔（var：测试可缩短）。
var renderPollInterval = 2 * time.Second

// softKeysParam 把 384 legD soft-keys 一条参数定型（param_id 与 513 逐字）。
type softKeysParam struct {
	ParamID string
	Name    string
	Value   float64
}

// softKeysParams 是版本 A 音色态（384 legD capture；513 :100-111 逐字拷贝）。
var softKeysParams = []softKeysParam{
	{"371918428", "A Osc 2 Volume", 0.0},
	{"371918429", "A Osc 3 Volume", 0.0},
	{"1788975242", "A Ring Modulation 1x2 Volume", 0.0},
	{"1788975274", "A Ring Modulation 2x3 Volume", 0.0},
	{"954746817", "A Noise Volume", 0.0},
	{"1945359057", "A Filter 1 Cutoff", 0.38},
	{"8095466", "A Filter 1 Resonance", 0.12},
	{"874858726", "A Amp EG Sustain", 0.55},
	{"1669861066", "A Amp EG Release", 0.35},
	{"1298982072", "A Volume", 0.75},
}

// 编译期断言：满足 527 versions 渲染缝。
var _ lessonrun.VersionsRenderer = (*KernelVersionsRenderer)(nil)

// isMuteableTrack 判定 mute 台账可动面。内核 set_mute 只接受音频轨（真栈腿
// run2 实证：对 "track" 型模板轨发 set_mute 回 "Audio track not found"）：
// 轨类型在场且 ≠"hybrid"（Arranger/Chord/Marker 等模板轨，getTrackKind 返回
// "track"）→ 跳过该轨的 mute/还原/终值比对，render_report 记
// mute_skipped_non_audio 如实披露；类型缺席（旧内核回包无 track_type）→ 维持
// 现行行为（尝试 mute）。
func isMuteableTrack(entry kernelTrackState) bool {
	return entry.Type == "" || entry.Type == "hybrid"
}

// nonAudioTrackNames 汇集 mute 台账中被跳过的非音频轨名（披露面）。
func nonAudioTrackNames(ledger []kernelTrackState) []string {
	var out []string
	for _, entry := range ledger {
		if !isMuteableTrack(entry) {
			out = append(out, entry.Name)
		}
	}
	return out
}

// KernelVersionsRenderer 是渲染缝宿主（send=内核发送缝；versionBPresetPath=
// 版本 B 预设 .fxp 绝对路径）。
type KernelVersionsRenderer struct {
	send               SendFunc
	versionBPresetPath string
}

// NewRenderer 构造渲染缝。
func NewRenderer(send SendFunc, versionBPresetPath string) *KernelVersionsRenderer {
	return &KernelVersionsRenderer{send: send, versionBPresetPath: versionBPresetPath}
}

// renderError 构造闭集错误码（透传给引擎，不换码）。
func renderError(code, format string, args ...any) *lessonrun.Error {
	return &lessonrun.Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// VersionBTimbre 暴露版本 B 音色身份（指纹输入）。文件缺失/不可解析=ok=false
// （引擎按 seam_not_configured 如实披露——契约 D4）。
func (r *KernelVersionsRenderer) VersionBTimbre() (lessonrun.VersionTimbre, bool) {
	if strings.TrimSpace(r.versionBPresetPath) == "" {
		return lessonrun.VersionTimbre{}, false
	}
	transcript, sha, err := r.loadTranscript()
	if err != nil {
		return lessonrun.VersionTimbre{}, false
	}
	return lessonrun.VersionTimbre{
		Kind:             lessonrun.VersionsTimbreBKind,
		PresetID:         filepath.Base(r.versionBPresetPath),
		PresetName:       transcript.Meta.Name,
		TranscriptSHA256: sha,
	}, true
}

// loadTranscript 读版本 B 预设转写（.fxp 直读；sha256=文件字节）。
func (r *KernelVersionsRenderer) loadTranscript() (*srcpreset.PresetTranscript, string, error) {
	data, err := os.ReadFile(r.versionBPresetPath)
	if err != nil {
		return nil, "", fmt.Errorf("version B preset read: %w", err)
	}
	sum := sha256.Sum256(data)
	transcript, err := srcpreset.ParsePresetBytes(r.versionBPresetPath, data)
	if err != nil {
		return nil, "", fmt.Errorf("version B preset parse: %w", err)
	}
	return transcript, hex.EncodeToString(sum[:]), nil
}

// RenderPair 执行 §2.2 双版管线（串行；A→B）。部分失败时回执尽量带已得实测
// （契约 §5 部分成功披露），错误= *lessonrun.Error 闭集码透传。
func (r *KernelVersionsRenderer) RenderPair(ctx context.Context, req lessonrun.RenderPairRequest) (lessonrun.RenderPairReceipt, error) {
	receipt := lessonrun.RenderPairReceipt{}
	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return receipt, renderError(lessonrun.ErrCodeVersionsRenderFailed, "output dir: %v", err)
	}
	// 渲染源取证件：SMF 副本落 seq 目录（契约 §3；纯音符事件，无 tempo/拍号
	// meta——工程 music_context 归 A2/TempoReader 权威）。
	smf, err := buildSMF(req.Notes)
	if err != nil {
		return receipt, renderError(lessonrun.ErrCodeVersionsRenderFailed, "render source SMF: %v", err)
	}
	smfPath := filepath.Join(req.OutputDir, req.SourceMIDFileName)
	if err := os.WriteFile(smfPath, smf, 0o600); err != nil {
		return receipt, renderError(lessonrun.ErrCodeVersionsRenderFailed, "render source write: %v", err)
	}
	if _, err := parseSMFNotes(smf); err != nil {
		return receipt, renderError(lessonrun.ErrCodeVersionsRenderFailed, "render source self-audit: %v", err)
	}

	// 读前写后台账（D7）：四类课轨 mute 终值先读后写。
	ledger, err := readKernelTracks(ctx, r.send)
	if err != nil {
		return receipt, renderError(lessonrun.ErrCodeVersionsRenderFailed, "mute ledger read: %v", err)
	}
	receipt.TracksBefore = len(ledger)

	report := map[string]any{
		"source_mid":    smfPath,
		"note_count":    len(req.Notes),
		"tempo_bpm":     req.TempoBPM,
		"meter":         fmt.Sprintf("%d/%d", req.MeterNum, req.MeterDen),
		"timbre_b":      req.TimbreB,
		"mute_ledger":   ledger,
		"tracks_before": len(ledger),
	}

	// 版本 B 转写先解析（失败=早退，不产生半套工程 mutation）。
	var transcript *srcpreset.PresetTranscript
	if req.TimbreB.Kind == lessonrun.VersionsTimbreBKind {
		transcript, _, err = r.loadTranscript()
		if err != nil {
			return receipt, renderError(lessonrun.ErrCodeSeamNotConfigured, "%v", err)
		}
	}

	// mute 跳过面披露（非音频模板轨不在 mute/还原/亲证范围内）。
	if skipped := nonAudioTrackNames(ledger); len(skipped) > 0 {
		report["mute_skipped_non_audio"] = skipped
	}

	// 版本 A（384 soft-keys 中性音色）。
	vctxA, cancelA := context.WithTimeout(ctx, req.PerVersionTimeout)
	wavA, reportA, errA := r.renderOne(vctxA, req, ledger, "成曲渲染·版本A", "version_a.wav", applySoftKeys)
	cancelA()
	receipt.VersionA = wavA
	report["version_a"] = reportA
	// A 版渲染轨立即移除（父 ctx——B 版渲染面必须干净，A 的 wav 不得漏进 B
	// 的渲染；超时路径也要删，故不用 vctxA）。
	if id, _ := reportA["track_id"].(string); id != "" {
		r.deleteTrackByID(ctx, id, &report)
	}
	if errA != nil {
		teardownNote := r.restoreLedger(ctx, req, ledger, &report)
		if teardownNote != "" {
			errA = renderError(codeOf(errA), "%s；teardown: %s", errA.Error(), teardownNote)
		}
		receipt.TracksAfter = r.trackCount(ctx, req)
		receipt.MutesRestored = teardownNote == ""
		writeReport(req.OutputDir, report)
		return receipt, errA
	}

	// 版本 B（D4 候选转写 + VERSIONB-ARRANGE-1 三轨真编配：旋律/低音/和声垫）。
	vctxB, cancelB := context.WithTimeout(ctx, req.PerVersionTimeout)
	wavB, reportB, errB := r.renderVersionB(vctxB, req, ledger, transcript)
	cancelB()
	receipt.VersionB = wavB
	report["version_b"] = reportB
	// 渲染轨清理（A6）：按建轨序删 B 编配新增轨（失败路径同样清，逐轨兜底）。
	r.deleteCreatedTracks(ctx, reportB, &report)

	// teardown：删渲染轨 + mute 还原 + 亲证（两版共用一次终态核对）。
	teardownNote := r.restoreLedger(ctx, req, ledger, &report)
	receipt.TracksAfter = r.trackCount(ctx, req)
	receipt.MutesRestored = teardownNote == ""
	report["tracks_after"] = receipt.TracksAfter
	report["mutes_restored"] = receipt.MutesRestored
	if errB != nil {
		if teardownNote != "" {
			errB = renderError(codeOf(errB), "%s；teardown: %s", errB.Error(), teardownNote)
		}
		writeReport(req.OutputDir, report)
		return receipt, errB
	}
	if teardownNote != "" {
		writeReport(req.OutputDir, report)
		return receipt, renderError(lessonrun.ErrCodeVersionsTeardownIncomplete, "%s", teardownNote)
	}
	receipt.ReportPath = writeReport(req.OutputDir, report)
	return receipt, nil
}

func codeOf(err error) string {
	var le *lessonrun.Error
	if errors.As(err, &le) {
		return le.Code
	}
	return lessonrun.ErrCodeVersionsRenderFailed
}

// renderOne 是单版管线（ledger 已读；teardown 由 RenderPair 统一收口——本
// 函数只负责建轨/渲染，失败时留下渲染轨由 restoreLedger 一并处理）。
func (r *KernelVersionsRenderer) renderOne(
	ctx context.Context,
	req lessonrun.RenderPairRequest,
	ledger []kernelTrackState,
	trackName, wavName string,
	applyTimbre func(ctx context.Context, send SendFunc, trackID, pluginID string) (map[string]any, error),
) (lessonrun.RenderedVersion, map[string]any, error) {
	report := map[string]any{"track_name": trackName}
	fail := func(format string, args ...any) (lessonrun.RenderedVersion, map[string]any, error) {
		return lessonrun.RenderedVersion{}, report, renderError(lessonrun.ErrCodeVersionsRenderFailed, "%s: %s", trackName, fmt.Sprintf(format, args...))
	}
	deadline := func() (lessonrun.RenderedVersion, map[string]any, error) {
		return lessonrun.RenderedVersion{}, report, renderError(lessonrun.ErrCodeVersionsRenderTimeout, "%s: per-version timeout %s exceeded", trackName, req.PerVersionTimeout)
	}

	// 建轨（add_track 无命名参数——命名两步走，503 §5.3-5 先例）。
	addReply, err := sendCmd(ctx, r.send, map[string]any{"cmd": "add_track"}, "add_track")
	if err != nil {
		return fail("add_track: %v", err)
	}
	trackID := firstString(addReply, "track_id", "id")
	if trackID == "" {
		return fail("add_track returned no track_id")
	}
	report["track_id"] = trackID
	if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "rename_track", "track_id": trackID, "name": trackName}, "rename_track"); err != nil {
		return fail("rename_track: %v", err)
	}
	// 渲染轨解静音 + 其余轨按账静音（绝对值；已静音轨跳过——账内如实记录）。
	if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "set_mute", "track_id": trackID, "mute": false}, "set_mute(render)"); err != nil {
		return fail("unmute render track: %v", err)
	}
	mutedNow := []string{}
	for _, entry := range ledger {
		if entry.Name == trackName || entry.Muted || !isMuteableTrack(entry) {
			continue
		}
		if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "set_mute", "track_id": entry.ID, "mute": true}, "set_mute"); err != nil {
			return fail("mute %s: %v", entry.Name, err)
		}
		mutedNow = append(mutedNow, entry.Name)
	}
	report["muted_tracks"] = mutedNow

	// import + 保真审计（513 audit-2 同型：note_count + 首音拍位，容差 1e-3）。
	importReply, err := sendCmd(ctx, r.send, map[string]any{
		"cmd": "import_midi_to_track", "track_id": trackID,
		"file_path":          filepath.Join(req.OutputDir, req.SourceMIDFileName),
		"start_time_beats":   0.0,
		"command_timeout_ms": cmdTimeoutMsLong,
	}, "import_midi_to_track")
	if err != nil {
		return fail("import: %v", err)
	}
	clipID := firstString(importReply, "clip_id", "new_clip_id")
	if clipID == "" {
		return fail("import returned no clip_id")
	}
	notesReply, err := sendCmd(ctx, r.send, map[string]any{"cmd": "get_midi_clip_notes", "track_id": trackID, "clip_id": clipID}, "get_midi_clip_notes")
	if err != nil {
		return fail("import readback: %v", err)
	}
	kernelNotes, err := parseKernelNoteRows(notesReply["notes"])
	if err != nil {
		return fail("import readback parse: %v", err)
	}
	if len(kernelNotes) != len(req.Notes) {
		return fail("import fidelity: kernel clip has %d notes, source has %d", len(kernelNotes), len(req.Notes))
	}
	if len(req.Notes) > 0 {
		src := sortedNotes(req.Notes)
		got := sortedNotes(kernelNotes)
		if abs64(src[0].Start-got[0].Start) > readbackTolerance {
			return fail("import fidelity: first note beat %.6f != source %.6f", got[0].Start, src[0].Start)
		}
	}
	report["import_readback_note_count"] = len(kernelNotes)

	// Surge 挂载（直接模板 identifier → needle 兜底；513 resolve_surge_instrument 同法）。
	pluginID, mountMode, err := resolveSurge(ctx, r.send, trackID)
	if err != nil {
		return fail("surge mount: %v", err)
	}
	report["plugin_id"] = pluginID
	report["mount_mode"] = mountMode
	time.Sleep(pluginLoadWait)

	// 音色态写入（版本 A/B 各自通道）。
	timbreReport, err := applyTimbre(ctx, r.send, trackID, pluginID)
	if err != nil {
		return fail("timbre: %v", err)
	}
	report["timbre"] = timbreReport

	// 渲染 + 产物等待（513 wait 同型：size>44 且跨轮稳定）。
	wavPath := filepath.Join(req.OutputDir, wavName)
	if _, err := sendCmd(ctx, r.send, map[string]any{
		"cmd": "start_render", "file_path": wavPath, "bit_depth": req.BitDepth,
	}, "start_render"); err != nil {
		return fail("start_render: %v", err)
	}
	sizeStable, sizePrev := int64(0), int64(-1)
	deadlineAt := time.Now().Add(req.PerVersionTimeout)
	for time.Now().Before(deadlineAt) {
		time.Sleep(renderPollInterval)
		if ctx.Err() != nil {
			return deadline()
		}
		st, err := os.Stat(wavPath)
		if err == nil && st.Size() > renderSettleBytes {
			if st.Size() == sizePrev {
				sizeStable = st.Size()
				break
			}
			sizePrev = st.Size()
		}
	}
	if sizeStable == 0 {
		return deadline()
	}
	stats, err := decodeWavStats(wavPath)
	if err != nil {
		return fail("wav decode: %v", err)
	}
	sum, err := sha256OfFile(wavPath)
	if err != nil {
		return fail("wav sha256: %v", err)
	}
	report["wav"] = wavPath
	report["stats"] = stats
	return lessonrun.RenderedVersion{
		NonSilent:       !isSilent(stats),
		PeakAbs:         stats.PeakAbs,
		RMSAbs:          stats.RMSAbs,
		DurationSeconds: stats.DurationSeconds,
		SHA256:          sum,
		AudioFilePath:   wavPath,
	}, report, nil
}

// applySoftKeys 是版本 A 音色通道（513 :760-779 同法：value 面 + confirmed +
// actual_normalized_value 读回 |Δ|≤1e-3）。
func applySoftKeys(ctx context.Context, send SendFunc, trackID, pluginID string) (map[string]any, error) {
	rows := make([]map[string]any, 0, len(softKeysParams))
	for _, p := range softKeysParams {
		reply, err := sendCmd(ctx, send, map[string]any{
			"cmd": "set_plugin_param", "track_id": trackID, "plugin_id": pluginID,
			"param_id": p.ParamID, "value": p.Value, "confirmed": true,
		}, "set_plugin_param(soft-keys)")
		if err != nil {
			return nil, fmt.Errorf("param %s (%s): %w", p.ParamID, p.Name, err)
		}
		actual, ok := firstFloat(reply, "actual_normalized_value", "new_normalised_value")
		if !ok || abs64(actual-p.Value) > readbackTolerance {
			return nil, fmt.Errorf("param %s (%s): readback %v != requested %v", p.ParamID, p.Name, actual, p.Value)
		}
		rows = append(rows, map[string]any{"param_id": p.ParamID, "name": p.Name, "requested": p.Value, "actual": actual})
	}
	return map[string]any{"kind": "soft_keys_v1", "soft_keys_verified": len(rows), "params": rows}, nil
}

// applyTranscript 是版本 B 音色通道（473 Leg-S 同法：live 面 capture →
// BuildWritePlan → normalized_value 面逐参写 + CheckReadback；单参失败披露
// 不中止，全部失败=通道坏报错）。
func (r *KernelVersionsRenderer) applyTranscript(ctx context.Context, send SendFunc, trackID, pluginID string, transcript *srcpreset.PresetTranscript) (map[string]any, error) {
	rows, err := captureSurfaceRows(ctx, send, trackID, pluginID)
	if err != nil {
		return nil, err
	}
	report, steps := srcpreset.BuildWritePlan(transcript, rows, nil)
	if len(steps) == 0 {
		return nil, fmt.Errorf("version B write plan is empty (bridged=%d unmatched=%d out_of_range=%d)——通道坏，不冒充渲染",
			report.Bridged, report.Unmatched, report.OutOfRange)
	}
	failed := make([]map[string]any, 0, 8)
	applied := 0
	for _, step := range steps {
		reply, err := sendCmd(ctx, send, map[string]any{
			"cmd": "set_plugin_param", "track_id": trackID, "plugin_id": pluginID,
			"param_id": step.ParamID, "normalized_value": step.Normalized,
		}, "set_plugin_param(version-b)")
		if err != nil {
			failed = append(failed, map[string]any{"param_id": step.ParamID, "name": step.SurfaceName, "error": err.Error()})
			continue
		}
		echo, ok := firstFloat(reply, "actual_normalized_value", "new_normalised_value")
		if !ok {
			// 回执无 echo → 现读 surface 行对账（473 :259-266 同型）。
			fresh, ferr := captureSurfaceRows(ctx, send, trackID, pluginID)
			if ferr == nil {
				for _, row := range fresh {
					if row.ParamID == step.ParamID {
						echo = row.NormalizedValue
						ok = true
						break
					}
				}
			}
		}
		if !ok {
			failed = append(failed, map[string]any{"param_id": step.ParamID, "name": step.SurfaceName, "error": "no readback echo"})
			continue
		}
		if _, pass := srcpreset.CheckReadback(step.Normalized, echo, readbackTolerance); !pass {
			failed = append(failed, map[string]any{"param_id": step.ParamID, "name": step.SurfaceName, "planned": step.Normalized, "readback": echo})
			continue
		}
		applied++
	}
	summary := map[string]any{
		"kind": "transcript", "preset": transcript.Meta.Name,
		"plan_steps": len(steps), "applied": applied, "failed": failed,
		"unmatched": report.Unmatched, "out_of_range": report.OutOfRange, "ambiguous": report.Ambiguous,
	}
	if applied == 0 {
		return nil, fmt.Errorf("version B: 0/%d writes verified (readback channel broken)——通道坏，不冒充渲染", len(steps))
	}
	return summary, nil
}

// captureSurfaceRows 读 live 参数面（get_plugin_parameters → srcpreset.SurfaceRow）。
func captureSurfaceRows(ctx context.Context, send SendFunc, trackID, pluginID string) ([]srcpreset.SurfaceRow, error) {
	reply, err := sendCmd(ctx, send, map[string]any{
		"cmd": "get_plugin_parameters", "track_id": trackID, "plugin_id": pluginID,
		"command_timeout_ms": cmdTimeoutMsLong,
	}, "get_plugin_parameters")
	if err != nil {
		return nil, fmt.Errorf("surface capture: %w", err)
	}
	rows := rowsOf(reply["parameters"])
	out := make([]srcpreset.SurfaceRow, 0, len(rows))
	for _, row := range rows {
		value, _ := firstFloat(row, "value")
		normalized, hasNorm := firstFloat(row, "normalized_value")
		if !hasNorm {
			normalized = value
		}
		min, _ := firstFloat(row, "min")
		max, _ := firstFloat(row, "max")
		out = append(out, srcpreset.SurfaceRow{
			ParamID:         firstString(row, "param_id", "id"),
			Name:            firstString(row, "name"),
			Value:           value,
			NormalizedValue: normalized,
			Min:             min,
			Max:             max,
			IsDiscrete:      firstBool(row, "is_discrete", "discrete"),
			NumSteps:        int(firstFloatOrZero(row, "num_steps")),
		})
	}
	return out, nil
}

// resolveSurge 挂载 Surge XT（直接模板 identifier → needle 兜底；513 同法）。
func resolveSurge(ctx context.Context, send SendFunc, trackID string) (pluginID, mode string, err error) {
	inst, instErr := sendCmd(ctx, send, map[string]any{
		"cmd": "instantiate_plugin", "plugin_identifier": surgeDirectIdentifier,
		"track_id": trackID, "command_timeout_ms": cmdTimeoutMsLong,
	}, "instantiate_plugin")
	if instErr == nil {
		if id := firstString(inst, "plugin_id", "node_id"); id != "" {
			return id, "direct_identifier", nil
		}
	}
	listing, err := sendCmd(ctx, send, map[string]any{"cmd": "plugin_list_available", "limit": 2000, "command_timeout_ms": cmdTimeoutMsLong}, "plugin_list_available")
	if err != nil {
		return "", "", fmt.Errorf("surge resolution: %w (direct attempt: %v)", err, instErr)
	}
	for _, row := range rowsOf(listing["plugins"]) {
		if !firstBool(row, "is_instrument") {
			continue
		}
		if !strings.Contains(strings.ToLower(firstString(row, "name")), surgeNeedle) {
			continue
		}
		identifier := firstString(row, "identifier", "id")
		if identifier == "" {
			continue
		}
		inst, err := sendCmd(ctx, send, map[string]any{
			"cmd": "instantiate_plugin", "plugin_identifier": identifier,
			"track_id": trackID, "command_timeout_ms": cmdTimeoutMsLong,
		}, "instantiate_plugin(needle)")
		if err != nil {
			return "", "", fmt.Errorf("surge needle mount: %w", err)
		}
		id := firstString(inst, "plugin_id", "node_id")
		if id == "" {
			return "", "", fmt.Errorf("surge needle mount returned no plugin_id")
		}
		return id, "needle:" + identifier, nil
	}
	return "", "", fmt.Errorf("surge resolution: needle %q not in live instrument inventory (direct attempt: %v)", surgeNeedle, instErr)
}

// restoreLedger 删两版渲染轨 + 按账还原 mute + 亲证（D7）。返回非空=teardown
// 未完成披露（产物已落盘，语义不阻塞）。
func (r *KernelVersionsRenderer) restoreLedger(ctx context.Context, req lessonrun.RenderPairRequest, ledger []kernelTrackState, report *map[string]any) string {
	var problems []string
	tracks, err := readKernelTracks(ctx, r.send)
	if err != nil {
		return fmt.Sprintf("teardown verify read failed: %v", err)
	}
	byName := map[string]kernelTrackState{}
	for _, t := range tracks {
		byName[t.Name] = t
	}
	// 渲染轨删除（存在才删；B 三轨含编配新增的低音/和声轨——显式删除失败时
	// 的按名兜底）。
	for _, name := range []string{
		"成曲渲染·版本A",
		versionBMelodyTrackName, versionBBassTrackName, versionBHarmonyTrackName,
	} {
		if t, ok := byName[name]; ok && t.ID != "" {
			if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "delete_track", "track_id": t.ID}, "delete_track"); err != nil {
				problems = append(problems, fmt.Sprintf("delete %s: %v", name, err))
			}
			delete(byName, name)
		}
	}
	// mute 还原（账内绝对值；非音频轨跳过——它们从未被动过）。
	for _, entry := range ledger {
		if !isMuteableTrack(entry) {
			continue
		}
		if current, ok := byName[entry.Name]; ok {
			if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "set_mute", "track_id": current.ID, "mute": entry.Muted}, "set_mute(restore)"); err != nil {
				problems = append(problems, fmt.Sprintf("restore mute %s: %v", entry.Name, err))
				continue
			}
		}
	}
	// 亲证：重读轨面，比对账（轨数 + 可动轨 mute 终值 + 渲染轨已消失；被跳过
	// 的非音频轨不参与 mute 终值比对——未动它们，仅核在册）。
	after, err := readKernelTracks(ctx, r.send)
	if err != nil {
		return fmt.Sprintf("teardown verify re-read failed: %v", err)
	}
	if len(after) != len(ledger) {
		problems = append(problems, fmt.Sprintf("track count after=%d before=%d", len(after), len(ledger)))
	}
	afterByName := map[string]kernelTrackState{}
	for _, t := range after {
		afterByName[t.Name] = t
	}
	for _, entry := range ledger {
		if t, ok := afterByName[entry.Name]; ok {
			if isMuteableTrack(entry) && t.Muted != entry.Muted {
				problems = append(problems, fmt.Sprintf("mute mismatch %s: got %v want %v", entry.Name, t.Muted, entry.Muted))
			}
		} else {
			problems = append(problems, fmt.Sprintf("ledger track missing after teardown: %s", entry.Name))
		}
	}
	(*report)["teardown_problems"] = problems
	if len(problems) > 0 {
		return strings.Join(problems, "; ")
	}
	return ""
}

// deleteTrackByID 删一条轨（尽力而为；失败记入 report，由 restoreLedger 的
// 终态亲证兜底——轨数/名字核对其余语义）。
func (r *KernelVersionsRenderer) deleteTrackByID(ctx context.Context, trackID string, report *map[string]any) {
	if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "delete_track", "track_id": trackID}, "delete_track"); err != nil {
		(*report)["delete_track_problems"] = append(existingStrings(*report, "delete_track_problems"), fmt.Sprintf("%s: %v", trackID, err))
	}
}

func existingStrings(report map[string]any, key string) []string {
	if v, ok := report[key].([]string); ok {
		return v
	}
	return nil
}

func (r *KernelVersionsRenderer) trackCount(ctx context.Context, req lessonrun.RenderPairRequest) int {
	tracks, err := readKernelTracks(ctx, r.send)
	if err != nil {
		return -1
	}
	return len(tracks)
}

// ---- 小工具 ----

func parseKernelNoteRows(v any) ([]lessonrun.SnapNote, error) {
	rows := rowsOf(v)
	out := make([]lessonrun.SnapNote, 0, len(rows))
	for _, row := range rows {
		start, ok := firstFloat(row, "start", "start_beat", "start_beats", "b")
		if !ok {
			return nil, fmt.Errorf("note row missing start")
		}
		length, ok := firstFloat(row, "length", "duration", "duration_beats", "length_beats")
		if !ok {
			return nil, fmt.Errorf("note row missing length")
		}
		pitch, ok := firstFloat(row, "pitch", "p")
		if !ok {
			return nil, fmt.Errorf("note row missing pitch")
		}
		out = append(out, lessonrun.SnapNote{Start: start, Duration: length, Pitch: int(pitch)})
	}
	return out, nil
}

func sortedNotes(notes []lessonrun.SnapNote) []lessonrun.SnapNote {
	out := append([]lessonrun.SnapNote(nil), notes...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].Pitch < out[j].Pitch
	})
	return out
}

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func firstFloatOrZero(row map[string]any, key string) float64 {
	v, _ := firstFloat(row, key)
	return v
}

func sha256OfFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// writeReport 落 render_report.json（渲染相逐条取证；契约 §3 render_report）。
func writeReport(dir string, report map[string]any) string {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return ""
	}
	path := filepath.Join(dir, "render_report.json")
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return ""
	}
	return path
}
