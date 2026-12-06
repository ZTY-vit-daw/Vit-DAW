package harness

import (
	"context"
	"fmt"
	"strings"

	"vit-daw-agent/internal/shadow"
)

// BOOT-DRAFT-PRISTINE-EXEMPT-1: the VitShell launcher governance card pops
// whenever current_project.path is non-empty (LauncherBridge RunChain
// need_confirm), including on a fresh boot/new blank draft where the
// "save current project?" question is semantically redundant. The host may
// skip the card only when this face reports pristine_draft=true, so the
// judgment is strictly kernel-evidenced and fail-closed: every unavailable
// or dubious signal yields false (card pops; 337 conservative rule
// unchanged).
//
// Judged criteria (all must hold for true) over the kernel get_project_state
// reply mirrored by shadow (state["engine_snapshot"]):
//  1. unsaved-draft identity: kernel project_path present and empty (it stays
//     empty until a save binds a path - KERNEL-SAVE-FORENSICS-1 D3);
//  2. tracks array disclosed (absent = dubious face);
//  3. zero user tracks under the Summary's user-visibility rules
//     (shadow.CompactUserTrackRows);
//  4. every disclosed track row is system-like: zero clips, never an audio
//     track, never a folder. Guards 4a/4b close the name-heuristic leak
//     paths of rule 3 (a user audio/folder track renamed to a system-track
//     name would otherwise be invisible to the user-track filter);
//  5. music_context structural defaults: exactly one tempo setting, one
//     time-signature setting, empty style_note, null key_signature and no
//     key_signature_raw (GEN-CTX-DISCLOSE-1 never fabricates defaults, so an
//     absent key = dubious = false);
//  6. no creation-time project name (KERNEL-NEWPROJ-NAME-1: absent key =
//     unnamed legacy kernel; boot/reload drafts always carry none).
//
// Registered boundary (content classes this face does not disclose, hence
// NOT gated; pristine_draft=true is a claim about the disclosed face only,
// never about the whole edit): tempo/time-signature VALUE edits of the
// single base setting, marker/chord/arranger track content, master
// fader/plugin values, project audio-settings payloads.
//
// Read-only: like CurrentProjectIdentity this never refreshes the shadow nor
// materializes a draft (FIX-START-DRAFT-SIDE-EFFECT-1).
func (h *Harness) CurrentProjectPristineDraft(ctx context.Context) bool {
	if h == nil || h.shadow == nil {
		return false
	}
	engine, _ := h.shadow.Snapshot()["engine_snapshot"].(map[string]any)
	if engine == nil {
		return false
	}
	// 1. Unsaved-draft identity. Presence matters: an absent key means this
	// is not a kernel project-state reply face (fail-closed false).
	rawPath, ok := engine["project_path"]
	if !ok {
		return false
	}
	if strings.TrimSpace(pristineDraftText(rawPath)) != "" {
		return false
	}
	// 2. The tracks array must be disclosed.
	tracksRaw, ok := engine["tracks"]
	if !ok {
		return false
	}
	tracks, ok := tracksRaw.([]any)
	if !ok {
		return false
	}
	// 3. Zero user tracks under the same rules the rest of the agent uses.
	if len(shadow.CompactUserTrackRows(tracks)) != 0 {
		return false
	}
	// 4. Every disclosed row must be system-like.
	for _, it := range tracks {
		row, ok := it.(map[string]any)
		if !ok {
			return false
		}
		// 4a. Zero clips anywhere (a misclassified user track must not pass).
		if pristineDraftCollectionCount(row["clips"]) != 0 {
			return false
		}
		// 4b. Audio tracks are user content regardless of their name.
		if isAudio, ok := boolValue(row["is_audio_track"]); ok && isAudio {
			return false
		}
		// 4c. Folder tracks are user structure regardless of clips.
		if trackType, ok := row["track_type"].(string); ok && strings.EqualFold(strings.TrimSpace(trackType), "folder") {
			return false
		}
	}
	// 5. music_context structural defaults (fail-closed on absent keys).
	musicRaw, ok := engine["music_context"]
	if !ok {
		return false
	}
	music, ok := musicRaw.(map[string]any)
	if !ok {
		return false
	}
	if !pristineDraftCountIs(music["tempo_setting_count"], 1) ||
		!pristineDraftCountIs(music["time_sig_setting_count"], 1) {
		return false
	}
	styleRaw, ok := music["style_note"]
	if !ok || strings.TrimSpace(pristineDraftText(styleRaw)) != "" {
		return false
	}
	keyRaw, ok := music["key_signature"]
	if !ok || keyRaw != nil {
		return false
	}
	if rawKey, ok := music["key_signature_raw"]; ok && strings.TrimSpace(pristineDraftText(rawKey)) != "" {
		return false
	}
	// 6. No creation-time project name (absent key = unnamed legacy kernel).
	if name, ok := engine["project_name"]; ok && strings.TrimSpace(pristineDraftText(name)) != "" {
		return false
	}
	_ = ctx
	return true
}

func pristineDraftText(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func pristineDraftCountIs(value any, want int) bool {
	switch n := value.(type) {
	case int:
		return n == want
	case int64:
		return n == int64(want)
	case float64:
		return n == float64(want)
	default:
		return false
	}
}

func pristineDraftCollectionCount(value any) int {
	switch typed := value.(type) {
	case []any:
		return len(typed)
	case []map[string]any:
		return len(typed)
	default:
		return 0
	}
}
