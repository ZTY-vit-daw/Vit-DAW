// midi_export.go — EXPORT-MULTITRACK-MIDI-1 (card 480): agent-local
// multi-track MIDI export tool (export_midi / midi.export).
//
// Data comes exclusively from existing read-only kernel commands —
// get_project_state (tracks, clip metadata, music_context tempo/time
// signature) and get_midi_clip_notes (clip-local notes). The kernel is never
// written and the export is never a project mutation (MutatesProject=false).
//
// Beat arithmetic: get_project_state discloses clip positions in seconds, so
// the clip offset in beats = start_seconds × tempo_bpm/60. That linear
// conversion is only faithful under a single constant tempo — the same
// conversion basis the analyze_midi_transformations face uses
// (internal/edu/command.go: tempo_setting_count == 1 and tempo_bpm > 0).
// Without it the export refuses (tempo_basis_unavailable) instead of guessing
// note positions.
//
// Failure discipline: every refusal carries a classification
// (invalid_args / fetch_failed / tempo_basis_unavailable / no_midi_track /
// path_unwritable) and never leaves a half-written file — bytes go through
// midiexport.WriteFileAtomic (temp file then rename).
package harness

import (
	"context"
	"fmt"
	"math"
	"strings"

	"vit-daw-agent/internal/midiexport"
)

// exportMidiClip is one selected MIDI clip with its absolute position in
// seconds (from get_project_state) awaiting the tempo-based conversion.
type exportMidiClip struct {
	clipID       string
	startSeconds float64
}

// exportMidiTrack is one selected track (a track hosts MIDI clips; the
// project state has no separate "MIDI track" type).
type exportMidiTrack struct {
	trackID string
	name    string
	clips   []exportMidiClip
}

// exportMidi implements the export_midi command (tool face midi.export).
func (h *Harness) exportMidi(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	if h.kernel == nil {
		return exportMidiError("fetch_failed", "export_midi requires a connected kernel")
	}

	// ---- args (fail-closed) -------------------------------------------------
	filePath := strings.TrimSpace(firstString(cmd, "file_path"))
	if filePath == "" {
		return exportMidiError("invalid_args", "export_midi requires file_path (the .mid file to write)")
	}
	ppq := midiexport.DefaultPPQ
	if raw, present := cmd["ppq"]; present && raw != nil {
		value, ok := numberValueFromMap(cmd, "ppq")
		if !ok || value != math.Trunc(value) || value < 1 || value > 32767 {
			return exportMidiError("invalid_args", fmt.Sprintf("export_midi ppq %v must be an integer in 1-32767 (default %d)", raw, midiexport.DefaultPPQ))
		}
		ppq = int(value)
	}
	requested := map[string]bool{}
	if raw, present := cmd["track_ids"]; present && raw != nil {
		rows, ok := raw.([]any)
		if !ok {
			return exportMidiError("invalid_args", "export_midi track_ids must be an array of track id strings")
		}
		for _, row := range rows {
			id := strings.TrimSpace(fmt.Sprint(row))
			if id == "" || id == "<nil>" {
				return exportMidiError("invalid_args", "export_midi track_ids contains an empty track id")
			}
			requested[id] = true
		}
	}

	// ---- project state (read-only) -------------------------------------------
	stateReply, _, err := h.kernel.SendCommand(ctx, map[string]any{"cmd": "get_project_state"})
	if err != nil {
		return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: get_project_state failed: %v", err))
	}
	if !kernelReplySucceeded(stateReply) {
		return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: get_project_state rejected: %s", firstString(stateReply, "error", "message")))
	}
	musicContext, _ := stateReply["music_context"].(map[string]any)

	// Tempo basis: mandatory, single-constant-tempo only (see file header).
	tempoBPM, hasTempo := numberValueFromMap(musicContext, "tempo_bpm")
	tempoSettingCount, _ := numberValueFromMap(musicContext, "tempo_setting_count")
	if !hasTempo || tempoBPM <= 0 || tempoSettingCount != 1 {
		return exportMidiError("tempo_basis_unavailable", fmt.Sprintf(
			"export_midi refuses to guess clip offsets: music_context tempo basis unusable (tempo_bpm=%v tempo_setting_count=%v) — seconds→beats clip-offset conversion requires a single constant tempo",
			musicContext["tempo_bpm"], musicContext["tempo_setting_count"]))
	}

	// Time signature: disclosed values win; otherwise the SMF-conventional 4/4
	// default applies and its source is disclosed in the receipt.
	numerator, hasNum := numberValueFromMap(musicContext, "time_signature_numerator")
	denominator, hasDen := numberValueFromMap(musicContext, "time_signature_denominator")
	timesigNum, timesigDen := 4, 4
	timesigSource := "default_4_4"
	if hasNum && hasDen && numerator >= 1 && numerator <= 255 && denominator >= 1 && denominator <= 255 {
		timesigNum, timesigDen = int(numerator), int(denominator)
		timesigSource = "music_context.time_signature_numerator/denominator"
	}

	// ---- selection: MIDI clips (clip_type contains "midi", the same 口径 as
	//      edu_jam_chat.go:1009) ----------------------------------------------
	var selected []exportMidiTrack
	seenRequested := map[string]bool{}
	for _, trackRow := range mapRowsFromAny(stateReply["tracks"]) {
		trackID := strings.TrimSpace(firstString(trackRow, "track_id", "id"))
		if trackID == "" {
			continue
		}
		if len(requested) > 0 {
			if !requested[trackID] {
				continue
			}
			seenRequested[trackID] = true
		}
		track := exportMidiTrack{trackID: trackID, name: firstString(trackRow, "track_name", "name")}
		for _, clipRow := range mapRowsFromAny(trackRow["clips"]) {
			if !strings.Contains(strings.ToLower(firstString(clipRow, "clip_type", "type")), "midi") {
				continue
			}
			clipID := strings.TrimSpace(firstString(clipRow, "id", "clip_id"))
			if clipID == "" {
				return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: track %s has a MIDI clip row without an id", trackID))
			}
			startSeconds, ok := numberValueFromMap(clipRow, "start_seconds")
			if !ok || startSeconds < 0 {
				return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: clip %s has no usable start_seconds in get_project_state", clipID))
			}
			track.clips = append(track.clips, exportMidiClip{clipID: clipID, startSeconds: startSeconds})
		}
		if len(track.clips) == 0 {
			continue // not a MIDI-bearing selection: never exported
		}
		selected = append(selected, track)
	}
	if len(requested) > 0 {
		unknown := []string{}
		for id := range requested {
			if !seenRequested[id] {
				unknown = append(unknown, id)
			}
		}
		if len(unknown) > 0 {
			return exportMidiError("no_midi_track", fmt.Sprintf("export_midi track_ids reference unknown tracks: %v", unknown))
		}
	}
	if len(selected) == 0 {
		return exportMidiError("no_midi_track", "export_midi found no MIDI clips in the requested scope (nothing to export)")
	}

	// ---- notes fetch (read-only, per clip) ------------------------------------
	inputs := make([]midiexport.TrackInput, 0, len(selected))
	skipped := []map[string]any{}
	totalClips := 0
	for _, track := range selected {
		input := midiexport.TrackInput{TrackID: track.trackID, Name: track.name}
		for _, clip := range track.clips {
			notesReply, _, err := h.kernel.SendCommand(ctx, map[string]any{
				"cmd":      "get_midi_clip_notes",
				"clip_id":  clip.clipID,
				"track_id": track.trackID,
			})
			if err != nil {
				return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: get_midi_clip_notes failed for clip %s: %v", clip.clipID, err))
			}
			if !kernelReplySucceeded(notesReply) {
				return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: get_midi_clip_notes rejected for clip %s: %s", clip.clipID, firstString(notesReply, "error", "message")))
			}
			var notes []midiexport.Note
			for i, raw := range mapRowsFromAny(notesReply["notes"]) {
				pitch, okPitch := numberValueFromMap(raw, "pitch")
				start, okStart := numberValueFromMap(raw, "start")
				length, okLength := numberValueFromMap(raw, "length")
				if !okPitch || !okStart || !okLength {
					return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: clip %s notes[%d] is missing pitch/start/length (fail-closed, no partial export)", clip.clipID, i))
				}
				velocity, velOK := numberValueFromMap(raw, "velocity")
				if !velOK {
					velocity = 100 // add_midi_notes velocity default; kernel rows always carry the field
				}
				notes = append(notes, midiexport.Note{
					Pitch:    int(pitch),
					Start:    start,
					Length:   length,
					Velocity: int(velocity),
				})
			}
			input.Clips = append(input.Clips, midiexport.Clip{
				ClipID:      clip.clipID,
				OffsetBeats: clip.startSeconds * tempoBPM / 60.0,
				Notes:       notes,
			})
			totalClips++
		}
		if len(input.Clips) == 0 || inputClipNoteCount(input) == 0 {
			skipped = append(skipped, map[string]any{
				"track_id": track.trackID,
				"reason":   "no_notes",
				"clips":    len(input.Clips),
			})
			continue // 空轨不导出
		}
		inputs = append(inputs, input)
	}
	if len(inputs) == 0 {
		return exportMidiError("no_midi_track", "export_midi found only note-less MIDI tracks in the requested scope (empty tracks are not exported)")
	}

	// ---- assemble, encode, write ----------------------------------------------
	output, err := midiexport.Build(inputs, midiexport.Conductor{
		TempoBPM:                 tempoBPM,
		TempoSource:              "music_context.tempo_bpm",
		TimeSignatureNumerator:   timesigNum,
		TimeSignatureDenominator: timesigDen,
		TimeSignatureSource:      timesigSource,
	}, ppq)
	if err != nil {
		return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: project note data failed validation: %v", err))
	}
	data, err := output.Encode()
	if err != nil {
		return exportMidiError("fetch_failed", fmt.Sprintf("export_midi: SMF encoding failed: %v", err))
	}
	if err := midiexport.WriteFileAtomic(filePath, data); err != nil {
		return exportMidiError("path_unwritable", err.Error())
	}

	// ---- receipt ---------------------------------------------------------------
	trackRows := []map[string]any{}
	for _, track := range output.Tracks {
		trackRows = append(trackRows, map[string]any{
			"track_id":   track.TrackID,
			"track_name": track.Name,
			"clip_count": track.ClipCount,
			"note_count": len(track.Notes),
			"channel":    track.Channel,
			"program":    track.Program,
		})
	}
	return map[string]any{
		"status":                "ok",
		"file_path":             filePath,
		"byte_count":            len(data),
		"format":                1,
		"ppq":                   ppq,
		"track_count":           len(output.Tracks),
		"clip_count":            totalClips,
		"tracks":                trackRows,
		"skipped_tracks":        skipped,
		"tempo_bpm":             tempoBPM,
		"tempo_source":          "music_context.tempo_bpm",
		"time_signature":        fmt.Sprintf("%d/%d", timesigNum, timesigDen),
		"time_signature_source": timesigSource,
		"offset_conversion":     "start_seconds × tempo_bpm/60 (constant tempo)",
		"mutates_project":       false,
	}, nil
}

func inputClipNoteCount(input midiexport.TrackInput) int {
	total := 0
	for _, clip := range input.Clips {
		total += len(clip.Notes)
	}
	return total
}

// exportMidiError returns a classified, fail-closed refusal result (nil error:
// invokeLocal's resultWithErr keeps the map as-is).
func exportMidiError(classification, message string) (map[string]any, error) {
	return map[string]any{
		"status":         "error",
		"classification": classification,
		"error":          message,
	}, nil
}
