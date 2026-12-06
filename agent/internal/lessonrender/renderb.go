package lessonrender

// VERSIONB-ARRANGE-1：版本 B 三轨编配渲染管线（renderOne 只服务版本 A，保持
// 逐字节行为不变——本文件是 B 的独立管线，A 侧原有命令序列不动）。
//
// 管线（一次 start_render 出整段工程音频）：
//  1. 编配配方先算好（arrange.go）；低音/和声 SMF 在**任何内核 mutation 之前**
//     落盘并自检（失败=零 mutation 早退）。
//  2. 建三轨（旋律/低音/和声）并逐轨解静音；随后按读前台账静音课轨（绝对值；
//     新增轨在账外且已解静音，账内同名轨不存在）。
//  3. 逐轨：import SMF → get_midi_clip_notes 保真审计 → 挂 Surge（B 预设）→
//     applyTranscript 音色写入+读回（同 B 版既有通道）。
//  4. start_render → 产物等待（size>44 且跨轮稳定）→ wav stats + sha256。
//
// 诚实边界：任一轨创建/写音/音色/渲染失败 → 返回 *lessonrun.Error 并在消息中
// 披露轨道名与阶段；已建轨的 id 逐条记入 report["created_tracks"]，由
// RenderPair 统一清理（失败路径也清）。渲染轨零残留+台账还原的终态亲证仍由
// restoreLedger 收口（按名兜底 + 轨数/mute 终值比对）。
//
// 清理调用序列（RenderPair 收口，测试锚定）：按建轨序删三轨（旋律→低音→和声）
// → 再按账还原 mute → 终态亲证。

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/srcpreset"
)

// renderVersionB 执行三轨编配渲染（ledger 已读；teardown 由 RenderPair 统一
// 收口）。失败时返回的 report 仍带已建轨清单，供清理路径逐轨删除。
func (r *KernelVersionsRenderer) renderVersionB(
	ctx context.Context,
	req lessonrun.RenderPairRequest,
	ledger []kernelTrackState,
	transcript *srcpreset.PresetTranscript,
) (lessonrun.RenderedVersion, map[string]any, error) {
	report := map[string]any{"version": "B", "track_name": versionBMelodyTrackName}
	fail := func(format string, args ...any) (lessonrun.RenderedVersion, map[string]any, error) {
		msg := "版本B编配: " + fmt.Sprintf(format, args...)
		return lessonrun.RenderedVersion{}, report, renderError(lessonrun.ErrCodeVersionsRenderFailed, "%s", msg)
	}
	deadline := func() (lessonrun.RenderedVersion, map[string]any, error) {
		return lessonrun.RenderedVersion{}, report, renderError(lessonrun.ErrCodeVersionsRenderTimeout, "版本B编配: per-version timeout %s exceeded", req.PerVersionTimeout)
	}

	// 1. 配方 + 新增轨 SMF 先落盘自检（mutation 前 fail-closed）。
	arrangement, err := buildVersionBArrangement(req)
	if err != nil {
		return fail("%v", err)
	}
	report["arrangement"] = arrangement.reportFacts()
	for _, layer := range arrangement.Layers {
		if layer.Role == arrangeRoleMelody {
			continue // 旋律源 SMF 已由 RenderPair 写盘并自检
		}
		data, err := buildSMF(layer.Notes)
		if err != nil {
			return fail("%s: SMF: %v", layer.Name, err)
		}
		path := filepath.Join(req.OutputDir, layer.MIDIName)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return fail("%s: SMF write: %v", layer.Name, err)
		}
		if _, err := parseSMFNotes(data); err != nil {
			return fail("%s: SMF self-audit: %v", layer.Name, err)
		}
	}

	// 2. 建三轨（add + rename 两步走）+ 逐轨解静音；id 逐条入 report（清理面）。
	created := make([]map[string]any, 0, len(arrangement.Layers))
	report["created_tracks"] = created
	for _, layer := range arrangement.Layers {
		trackID, err := addNamedTrack(ctx, r.send, layer.Name)
		if err != nil {
			return fail("%s: %v", layer.Name, err)
		}
		entry := map[string]any{"role": layer.Role, "track_name": layer.Name, "track_id": trackID}
		created = append(created, entry)
		report["created_tracks"] = created
		if layer.Role == arrangeRoleMelody {
			report["track_id"] = trackID
		}
		if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "set_mute", "track_id": trackID, "mute": false}, "set_mute(render)"); err != nil {
			return fail("%s: unmute render track: %v", layer.Name, err)
		}
	}

	// 课轨按账静音（渲染期只剩 B 编配三轨发声）；新增轨已在账外且显式解静音。
	createdNames := map[string]bool{}
	for _, layer := range arrangement.Layers {
		createdNames[layer.Name] = true
	}
	mutedNow := []string{}
	for _, entry := range ledger {
		if createdNames[entry.Name] || entry.Muted || !isMuteableTrack(entry) {
			continue
		}
		if _, err := sendCmd(ctx, r.send, map[string]any{"cmd": "set_mute", "track_id": entry.ID, "mute": true}, "set_mute"); err != nil {
			return fail("mute %s: %v", entry.Name, err)
		}
		mutedNow = append(mutedNow, entry.Name)
	}
	report["muted_tracks"] = mutedNow

	// 3. 逐轨写音 + 保真审计 + Surge 挂载 + B 音色通道（逐轨披露）。
	layerReports := make([]any, 0, len(arrangement.Layers))
	report["layers"] = layerReports
	for i, layer := range arrangement.Layers {
		trackID := firstString(created[i], "track_id")
		layerReport := map[string]any{
			"role": layer.Role, "track_name": layer.Name, "track_id": trackID,
			"midi": layer.MIDIName, "note_count": len(layer.Notes),
		}
		layerReports = append(layerReports, layerReport)
		report["layers"] = layerReports

		smfName := layer.MIDIName
		if layer.Role == arrangeRoleMelody {
			smfName = req.SourceMIDFileName
		}
		importReport, err := importLayerNotes(ctx, r.send, trackID, filepath.Join(req.OutputDir, smfName), layer.Notes)
		if err != nil {
			return fail("%s: import: %v", layer.Name, err)
		}
		layerReport["clip_id"] = importReport["clip_id"]
		layerReport["import_readback_note_count"] = importReport["note_count"]

		pluginID, mountMode, err := resolveSurge(ctx, r.send, trackID)
		if err != nil {
			return fail("%s: surge mount: %v", layer.Name, err)
		}
		layerReport["plugin_id"] = pluginID
		layerReport["mount_mode"] = mountMode
		if ctx.Err() != nil {
			return deadline()
		}
		time.Sleep(pluginLoadWait)
		timbre, err := r.applyTranscript(ctx, r.send, trackID, pluginID, transcript)
		if err != nil {
			return fail("%s: timbre: %v", layer.Name, err)
		}
		layerReport["timbre"] = timbre
	}

	// 4. 一次 start_render 出三轨混音（B 版保留既有 wav 名）。
	wavPath := filepath.Join(req.OutputDir, "version_b.wav")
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

// addNamedTrack 建轨并命名（add_track 无命名参数——503 §5.3-5 先例）。
func addNamedTrack(ctx context.Context, send SendFunc, name string) (string, error) {
	addReply, err := sendCmd(ctx, send, map[string]any{"cmd": "add_track"}, "add_track")
	if err != nil {
		return "", err
	}
	trackID := firstString(addReply, "track_id", "id")
	if trackID == "" {
		return "", fmt.Errorf("add_track returned no track_id")
	}
	if _, err := sendCmd(ctx, send, map[string]any{"cmd": "rename_track", "track_id": trackID, "name": name}, "rename_track"); err != nil {
		return "", err
	}
	return trackID, nil
}

// importLayerNotes 导入一轨 SMF 并做保真审计（513 audit-2 同型：note_count +
// 首音拍位，容差 1e-3）。
func importLayerNotes(ctx context.Context, send SendFunc, trackID, smfPath string, notes []lessonrun.SnapNote) (map[string]any, error) {
	importReply, err := sendCmd(ctx, send, map[string]any{
		"cmd": "import_midi_to_track", "track_id": trackID,
		"file_path":          smfPath,
		"start_time_beats":   0.0,
		"command_timeout_ms": cmdTimeoutMsLong,
	}, "import_midi_to_track")
	if err != nil {
		return nil, err
	}
	clipID := firstString(importReply, "clip_id", "new_clip_id")
	if clipID == "" {
		return nil, fmt.Errorf("import returned no clip_id")
	}
	notesReply, err := sendCmd(ctx, send, map[string]any{"cmd": "get_midi_clip_notes", "track_id": trackID, "clip_id": clipID}, "get_midi_clip_notes")
	if err != nil {
		return nil, fmt.Errorf("import readback: %w", err)
	}
	kernelNotes, err := parseKernelNoteRows(notesReply["notes"])
	if err != nil {
		return nil, fmt.Errorf("import readback parse: %w", err)
	}
	if len(kernelNotes) != len(notes) {
		return nil, fmt.Errorf("import fidelity: kernel clip has %d notes, source has %d", len(kernelNotes), len(notes))
	}
	if len(notes) > 0 {
		src := sortedNotes(notes)
		got := sortedNotes(kernelNotes)
		if abs64(src[0].Start-got[0].Start) > readbackTolerance {
			return nil, fmt.Errorf("import fidelity: first note beat %.6f != source %.6f", got[0].Start, src[0].Start)
		}
	}
	return map[string]any{"clip_id": clipID, "note_count": len(kernelNotes)}, nil
}

// createdTrackIDs 取 B 报告中的已建轨 id 清单（同进程 []map[string]any 为主；
// 兼容 []any 形态，供清理路径复用）。
func createdTrackIDs(versionReport map[string]any) []string {
	var ids []string
	switch rows := versionReport["created_tracks"].(type) {
	case []map[string]any:
		for _, row := range rows {
			if id := firstString(row, "track_id"); id != "" {
				ids = append(ids, id)
			}
		}
	case []any:
		for _, raw := range rows {
			if row, ok := raw.(map[string]any); ok {
				if id := firstString(row, "track_id"); id != "" {
					ids = append(ids, id)
				}
			}
		}
	}
	if len(ids) == 0 {
		if id := firstString(versionReport, "track_id"); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// deleteCreatedTracks 按建轨序删 B 编配新增轨（成功/失败路径都执行；删除失败
// 记入 report，restoreLedger 按名兜底 + 终态亲证继续收口）。
func (r *KernelVersionsRenderer) deleteCreatedTracks(ctx context.Context, versionReport map[string]any, report *map[string]any) {
	for _, id := range createdTrackIDs(versionReport) {
		r.deleteTrackByID(ctx, id, report)
	}
}
