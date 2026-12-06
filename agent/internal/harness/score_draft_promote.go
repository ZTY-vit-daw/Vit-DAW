package harness

// score_draft_promote.go — SCORE-DRAFT-PROMOTE-1 (400 子卡 5.5): the explicit
// draft promote face defined by SCORE-DRAFT-CONTRACT-1 §5.5 + R13/R14 and the
// T3/T4/T9 rulings (coord/rulings/2026-11-21-score-draft-tradeoffs-T1T9.md).
//
// promote_score_draft is an agent-local orchestration (dispatched from
// invokeLocal like preset_load): it never lets the LLM see the kernel faces
// directly, it assembles the kernel write plan from the authoritative draft
// manifest, and it reports success only after the target track read-back
// matches (R13 红线: 内容一致才报成功).
//
// Contract / ruling anchors honored here:
//   - T9 (显式转正): promotion happens only when this command is invoked with
//     an explicit asset_id AND an explicit target track (id or name). There is
//     no default track, no focus-context auto-fill (the spec deliberately
//     omits RequiredTargetIDs so the resolveToolCall focus chain cannot
//     silently pick a track), and no automatic write path anywhere else.
//   - T3 (复制语义): the draft stays in the library; the receipt re-reads the
//     store after the kernel writes to prove draft_still_present.
//   - T4 (空/休止草稿): zero-note drafts promote through the insert_midi_clip
//     empty-container path with container_length_beats passed explicitly —
//     the import_midi_to_track zero-note rejection (MidiService.cpp :1880) and
//     its max(noteEnd, 4) length derivation (:1883) are never on this path.
//   - R12: entries flagged promotion_blocked (unknown future-version fields or
//     persisted integrity mismatch) refuse promotion honestly.
//   - R13: clip length = container_length_beats (verified by converting the
//     read-back length_seconds with the constant project tempo disclosed by
//     get_project_state music_context — the same conversion basis as the
//     score workbench bridge), note geometry (pitch/start/length/velocity)
//     verified exactly against the manifest-decoded rows.
//   - RiskConfirm follows the import_midi_to_track precedent (catalog.go).

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// promoteScoreReadBackToleranceBeats is the absolute note-geometry tolerance
// (beats) for the target clip read-back. The kernel stores exact doubles, so
// this only absorbs JSON float noise; grid enforcement is not promote's job.
const promoteScoreReadBackToleranceBeats = 1e-6

// promoteScoreLengthToleranceSeconds is the absolute clip-length tolerance
// (seconds) between container_length_beats × 60/tempo and the read-back
// length_seconds. The kernel converts beats→seconds with plain double math,
// so this only absorbs encoder rounding.
const promoteScoreLengthToleranceSeconds = 1e-4

type promoteScoreTarget struct {
	TrackID   string
	TrackName string
}

// promoteScoreArgs is the parsed promote_score_draft command.
type promoteScoreArgs struct {
	AssetID    string
	Target     promoteScoreTarget
	StartBeats float64
}

// parsePromoteScoreArgs enforces the explicit-input contract: a draft id and
// an explicit target track (id and/or name) must both be present, start
// defaults to beat 0 ("放到开头"), and there is no implicit target anywhere.
func parsePromoteScoreArgs(cmd map[string]any) (promoteScoreArgs, error) {
	args := promoteScoreArgs{
		AssetID: strings.TrimSpace(firstString(cmd, "asset_id", "draft_id")),
		Target: promoteScoreTarget{
			TrackID:   strings.TrimSpace(firstString(cmd, "target_track_id", "track_id")),
			TrackName: strings.TrimSpace(firstString(cmd, "target_track_name", "track_name")),
		},
	}
	if raw, ok := cmd["target_track"]; ok {
		// Convenience form (webui single field): resolved id-first, then name.
		value := strings.TrimSpace(fmt.Sprint(raw))
		if args.Target.TrackID == "" && args.Target.TrackName == "" && value != "" && value != "<nil>" {
			args.Target.TrackID = value
			args.Target.TrackName = value
		}
	}
	if args.AssetID == "" {
		return args, errors.New("promote_score_draft requires asset_id (see list_score_drafts); drafts are never promoted implicitly")
	}
	if args.Target.TrackID == "" && args.Target.TrackName == "" {
		return args, errors.New("promote_score_draft requires an explicit target track (target_track_id or target_track_name); drafts never auto-place on a track")
	}
	if raw, ok := numberValueFromMap(cmd, "start_beats", "start"); ok {
		if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 0 {
			return args, fmt.Errorf("promote_score_draft start_beats must be a finite value >= 0, got %v", raw)
		}
		args.StartBeats = raw
	}
	return args, nil
}

// promoteScoreDraft implements promote_score_draft. Preconditions fail before
// any kernel write; kernel-step failures surface the partial state honestly
// (created clip id disclosed, promoted=false, no fabricated success).
func (h *Harness) promoteScoreDraft(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	args, err := parsePromoteScoreArgs(cmd)
	if err != nil {
		return nil, err
	}
	store, err := scoreDraftStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	if h.kernel == nil {
		return nil, errors.New("promote_score_draft requires a connected kernel (promote writes the target track through the real kernel face)")
	}

	// ---- draft preconditions (store-only; no kernel write yet) --------------
	payload, record, err := store.LoadPayload(args.AssetID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("promote_score_draft: draft %s payload file is missing (disclosed via list_score_drafts): %w", args.AssetID, err)
		}
		return nil, err
	}
	if record.PromotionBlocked() {
		return nil, fmt.Errorf(
			"promote_score_draft refuses draft %s: promotion_blocked (unknown_fields=%v integrity=%q) — entries carrying future-version fields or a hash mismatch marker are never promoted (contract §3.8/R12)",
			record.AssetID, record.UnknownFields, record.Integrity)
	}
	if record.ContainerLengthBeats <= 0 {
		return nil, fmt.Errorf(
			"promote_score_draft refuses draft %s: container_length_beats=%v is an empty placeholder with no promotable container (T4 covers empty/rest containers with an explicit positive length)",
			record.AssetID, record.ContainerLengthBeats)
	}
	content, decodeErr := decodeScoreDraftSMF(payload)
	if decodeErr != nil {
		return nil, fmt.Errorf("promote_score_draft: draft %s payload stored but not decodable as SMF (fail-honest): %v", record.AssetID, decodeErr)
	}
	if len(content.Notes) != record.NoteCount {
		return nil, fmt.Errorf(
			"promote_score_draft refuses draft %s: decoded payload has %d notes but the manifest declares note_count=%d (authoritative manifest disagrees with the payload; fix via save_score_draft)",
			record.AssetID, len(content.Notes), record.NoteCount)
	}

	// ---- constant-tempo precondition (before any write; workbench basis) ----
	tempoBPM, err := h.promoteScoreProjectTempo(ctx)
	if err != nil {
		return nil, err
	}

	// ---- target track resolution (explicit only, T9) ------------------------
	trackID, trackName, err := h.promoteScoreResolveTrack(ctx, args.Target)
	if err != nil {
		return nil, err
	}

	// ---- kernel write plan --------------------------------------------------
	// 注：内核 insert_midi_clip 面无 clip 命名参数（rename 命令亦不存在，452
	// 勘察），目标 clip 保持内核默认无命名——回执不携带 clip_name，不做静默
	// no-op 入参；草稿名仍由草稿库承载。
	// time_unit 必须显式传 beats：内核 parseTimeUnit 对缺席的 time_unit 一律
	// 按 seconds 解析（ClipService.cpp/MidiService.cpp 的 raw.isEmpty() 分支），
	// 键名带 _beats 只是取值别名、不携带单位语义。501 真栈腿 A4 实锤：漏传时
	// length_beats=16 在 120bpm 工程里建出 16s（应为 8s）的 clip，回读长度
	// 核对失败；零栈假内核镜像了同样的错误假设所以没有拦住（452 遗留缺陷）。
	insertReply, _, insertErr := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":              "insert_midi_clip",
		"track_id":         trackID,
		"time_unit":        "beats",
		"start_beats":      args.StartBeats,
		"length_beats":     record.ContainerLengthBeats,
		"source_file_kind": "midi",
	})
	if insertErr != nil || firstString(insertReply, "status") != "ok" {
		return nil, fmt.Errorf("promote_score_draft: insert_midi_clip rejected on track %s: kernel status=%q err=%v",
			trackID, firstString(insertReply, "status"), insertErr)
	}
	clipID := firstString(insertReply, "new_clip_id", "clip_id", "created_clip_id")
	if clipID == "" {
		return nil, fmt.Errorf("promote_score_draft: insert_midi_clip reply carries no clip id (cannot assemble the note write or the read-back)")
	}

	failure := func(step, detail string) (map[string]any, error) {
		// Partial-write honesty: the created clip exists but promotion did not
		// verify — the receipt discloses the clip id instead of a fake success.
		return map[string]any{
			"status":       "error",
			"error":        fmt.Sprintf("promote_score_draft: %s failed: %s", step, detail),
			"promoted":     false,
			"failed_step":  step,
			"clip_id":      clipID,
			"new_clip_id":  clipID,
			"track_id":     trackID,
			"asset_id":     record.AssetID,
			"honesty_note": "clip was created but promote did not verify; undo/remove_clips is the caller's cleanup path",
		}, nil
	}

	if len(content.Notes) > 0 {
		notes := make([]any, 0, len(content.Notes))
		for _, note := range content.Notes {
			notes = append(notes, map[string]any{
				"pitch":    note.Pitch,
				"start":    note.StartBeats,
				"length":   note.LengthBeats,
				"velocity": note.Velocity,
			})
		}
		addReply, _, addErr := h.kernel.SendCommand(ctx, map[string]any{
			"cmd":       "add_midi_notes",
			"track_id":  trackID,
			"clip_id":   clipID,
			"time_unit": "beats",
			"notes":     notes,
		})
		if addErr != nil || firstString(addReply, "status") != "ok" {
			return failure("add_midi_notes", fmt.Sprintf("kernel status=%q err=%v", firstString(addReply, "status"), addErr))
		}
	}

	// ---- read-back verification (R13: 内容一致才报成功) ----------------------
	expectedNotes := make([]scoreDraftNote, len(content.Notes))
	copy(expectedNotes, content.Notes)
	sort.SliceStable(expectedNotes, func(i, j int) bool {
		if expectedNotes[i].StartBeats != expectedNotes[j].StartBeats {
			return expectedNotes[i].StartBeats < expectedNotes[j].StartBeats
		}
		return expectedNotes[i].Pitch < expectedNotes[j].Pitch
	})

	notesReply, _, notesErr := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":      "get_midi_clip_notes",
		"clip_id":  clipID,
		"track_id": trackID,
	})
	if notesErr != nil || firstString(notesReply, "status") != "ok" {
		return failure("get_midi_clip_notes", fmt.Sprintf("kernel status=%q err=%v", firstString(notesReply, "status"), notesErr))
	}
	if mismatch := comparePromoteNoteGeometry(expectedNotes, notesReply["notes"]); mismatch != "" {
		return failure("read_back_notes", mismatch)
	}

	dataReply, _, dataErr := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":      "get_midi_clip_data",
		"clip_id":  clipID,
		"track_id": trackID,
	})
	if dataErr != nil || firstString(dataReply, "status") != "ok" {
		return failure("get_midi_clip_data", fmt.Sprintf("kernel status=%q err=%v", firstString(dataReply, "status"), dataErr))
	}
	lengthSeconds, hasLength := numberValueFromMap(dataReply, "length_seconds")
	if !hasLength || lengthSeconds <= 0 {
		return failure("read_back_length", fmt.Sprintf("get_midi_clip_data disclosed no usable length_seconds: %v", dataReply["length_seconds"]))
	}
	readBackBeats := lengthSeconds * tempoBPM / 60.0
	expectedSeconds := record.ContainerLengthBeats * 60.0 / tempoBPM
	if math.Abs(lengthSeconds-expectedSeconds) > promoteScoreLengthToleranceSeconds {
		return failure("read_back_length", fmt.Sprintf(
			"clip length %.6fs (= %.6f beats at %.3f bpm) != container_length_beats %v (%.6fs); max(noteEnd,4) derivation or clamping suspected",
			lengthSeconds, readBackBeats, tempoBPM, record.ContainerLengthBeats, expectedSeconds))
	}

	// ---- copy-semantics proof (T3): the draft is still in the library -------
	draftStillPresent := false
	if index, indexErr := store.LoadIndex(); indexErr == nil {
		for _, row := range index.Drafts {
			if row.AssetID == record.AssetID {
				draftStillPresent = true
				break
			}
		}
	}

	return map[string]any{
		"status":                 "ok",
		"promoted":               true,
		"message":                fmt.Sprintf("score draft %s promoted onto track %s (copy semantics; draft kept)", record.AssetID, trackID),
		"asset_id":               record.AssetID,
		"display_name":           record.DisplayName,
		"draft_still_present":    draftStillPresent,
		"clip_id":                clipID,
		"new_clip_id":            clipID,
		"track_id":               trackID,
		"track_name":             trackName,
		"start_beats":            args.StartBeats,
		"container_length_beats": record.ContainerLengthBeats,
		"note_count":             len(content.Notes),
		"tempo_bpm_project":      tempoBPM,
		"read_back": map[string]any{
			"notes_verified": len(expectedNotes),
			"length_beats":   readBackBeats,
			"length_seconds": lengthSeconds,
			"notes_match":    true,
			"length_match":   true,
		},
		"rest_promote": len(content.Notes) == 0,
	}, nil
}

// promoteScoreProjectTempo reads the constant project tempo from
// get_project_state music_context (the exact disclosure block and fail-honest
// guards used by edu.AnalyzeTransformationsCommand and the score workbench
// bridge). Multi-tempo projects refuse before any write: beats→seconds
// conversion is not trustworthy there.
func (h *Harness) promoteScoreProjectTempo(ctx context.Context) (float64, error) {
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{"cmd": "get_project_state"})
	if err != nil {
		return 0, fmt.Errorf("promote_score_draft: get_project_state failed: %w", err)
	}
	if firstString(reply, "status") != "ok" {
		return 0, fmt.Errorf("promote_score_draft: get_project_state rejected: %s", firstString(reply, "error", "message"))
	}
	mc, _ := reply["music_context"].(map[string]any)
	if mc == nil {
		return 0, errors.New("promote_score_draft: get_project_state disclosed no music_context — tempo conversion basis unavailable (fail-honest, nothing written)")
	}
	tempo, hasTempo := numberValueFromMap(mc, "tempo_bpm")
	count, _ := numberValueFromMap(mc, "tempo_setting_count")
	if !hasTempo || tempo <= 0 {
		return 0, errors.New("promote_score_draft: music_context lacks a usable tempo_bpm (fail-honest, nothing written)")
	}
	if count != 1 {
		return 0, fmt.Errorf("promote_score_draft: project tempo_setting_count=%v (multi-tempo) — beat conversion is not trustworthy, refusing before any write (fail-honest)", count)
	}
	return tempo, nil
}

// promoteScoreResolveTrack resolves the explicit target with ONE list_tracks
// round trip: exact track_id first, then exact track_name, then
// case-insensitive name fallback. Zero matches and ambiguous matches fail
// honestly (never a silent pick). No focus/context auto-fill (T9).
func (h *Harness) promoteScoreResolveTrack(ctx context.Context, target promoteScoreTarget) (string, string, error) {
	rows, err := h.promoteScoreTrackRows(ctx)
	if err != nil {
		return "", "", err
	}
	type trackRow struct {
		id   string
		name string
	}
	tracks := make([]trackRow, 0, len(rows))
	for _, raw := range rows {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		trackID := strings.TrimSpace(firstString(m, "track_id", "id"))
		if trackID == "" {
			continue
		}
		tracks = append(tracks, trackRow{id: trackID, name: strings.TrimSpace(firstString(m, "track_name", "name"))})
	}

	// pick returns (id, name, found, ambiguous); duplicates are an honest
	// ambiguity failure at every tier — never a silent first-pick.
	pick := func(match func(trackRow) bool) (string, string, bool, bool) {
		found := false
		var chosen trackRow
		for _, candidate := range tracks {
			if !match(candidate) {
				continue
			}
			if !found {
				chosen, found = candidate, true
				continue
			}
			return "", "", true, true
		}
		if !found {
			return "", "", false, false
		}
		return chosen.id, chosen.name, true, false
	}

	candidates := make([]string, 0, 2)
	if target.TrackID != "" {
		candidates = append(candidates, target.TrackID)
	}
	if target.TrackName != "" && target.TrackName != target.TrackID {
		candidates = append(candidates, target.TrackName)
	}
	for _, candidate := range candidates {
		if id, name, found, ambiguous := pick(func(r trackRow) bool { return r.id == candidate }); ambiguous {
			return "", "", errors.New("promote_score_draft: duplicate track_id rows in list_tracks (ambiguous target) — refusing to guess")
		} else if found {
			return id, name, nil
		}
		if id, name, found, ambiguous := pick(func(r trackRow) bool { return r.name == candidate }); ambiguous {
			return "", "", fmt.Errorf("promote_score_draft: target track %q matches multiple tracks by name (ambiguous) — pass target_track_id from track.list instead", candidate)
		} else if found {
			return id, name, nil
		}
		lower := strings.ToLower(strings.TrimSpace(candidate))
		if id, name, found, ambiguous := pick(func(r trackRow) bool {
			return strings.ToLower(strings.TrimSpace(r.name)) == lower
		}); ambiguous {
			return "", "", fmt.Errorf("promote_score_draft: target track %q matches multiple tracks ignoring case (ambiguous) — pass target_track_id from track.list instead", candidate)
		} else if found {
			return id, name, nil
		}
	}
	quoted := target.TrackName
	if quoted == "" {
		quoted = target.TrackID
	}
	return "", "", fmt.Errorf("promote_score_draft: target track %q matches no known track_id or track_name (see track.list); refusing to guess", quoted)
}

// promoteScoreTrackRows fetches the kernel list_tracks face once for the
// explicit-target resolution.
func (h *Harness) promoteScoreTrackRows(ctx context.Context) ([]any, error) {
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{"cmd": "list_tracks"})
	if err != nil {
		return nil, fmt.Errorf("promote_score_draft: list_tracks failed: %w", err)
	}
	if firstString(reply, "status") != "ok" {
		return nil, fmt.Errorf("promote_score_draft: list_tracks rejected: %s", firstString(reply, "error", "message"))
	}
	rows, _ := reply["tracks"].([]any)
	return rows, nil
}

// comparePromoteNoteGeometry verifies the read-back rows against the expected
// geometry (R13: start/length/pitch/velocity). Rows missing required numeric
// fields are a protocol failure, not a silent pass.
func comparePromoteNoteGeometry(expected []scoreDraftNote, rowsRaw any) string {
	rows, ok := rowsRaw.([]any)
	if !ok {
		return fmt.Sprintf("get_midi_clip_notes reply carries no notes array: %T", rowsRaw)
	}
	type observed struct {
		pitch    float64
		velocity float64
		start    float64
		length   float64
	}
	actual := make([]observed, 0, len(rows))
	for i, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			return fmt.Sprintf("notes[%d] is not an object", i)
		}
		pitch, okPitch := numberValueFromMap(row, "pitch")
		velocity, okVel := numberValueFromMap(row, "velocity")
		start, okStart := numberValueFromMap(row, "start", "start_beats")
		length, okLen := numberValueFromMap(row, "length", "length_beats")
		if !okPitch || !okVel || !okStart || !okLen {
			return fmt.Sprintf("notes[%d] misses pitch/velocity/start/length (protocol shape changed; fail-honest)", i)
		}
		actual = append(actual, observed{pitch: pitch, velocity: velocity, start: start, length: length})
	}
	sort.SliceStable(actual, func(i, j int) bool {
		if actual[i].start != actual[j].start {
			return actual[i].start < actual[j].start
		}
		return actual[i].pitch < actual[j].pitch
	})
	if len(actual) != len(expected) {
		return fmt.Sprintf("note count mismatch: clip has %d notes, manifest declares %d", len(actual), len(expected))
	}
	for i, want := range expected {
		got := actual[i]
		if math.Abs(got.pitch-float64(want.Pitch)) > 0.5 ||
			math.Abs(got.velocity-float64(want.Velocity)) > 0.5 ||
			math.Abs(got.start-want.StartBeats) > promoteScoreReadBackToleranceBeats ||
			math.Abs(got.length-want.LengthBeats) > promoteScoreReadBackToleranceBeats {
			return fmt.Sprintf(
				"note %d mismatch: clip (pitch=%v vel=%v start=%v length=%v) vs draft (pitch=%d vel=%d start=%v length=%v)",
				i, got.pitch, got.velocity, got.start, got.length, want.Pitch, want.Velocity, want.StartBeats, want.LengthBeats)
		}
	}
	return ""
}
