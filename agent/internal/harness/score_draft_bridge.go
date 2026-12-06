package harness

// score_draft_bridge.go — SCORE-DRAFT-BRIDGE-1 (400 子卡 5.2): harness-side
// assembly of the score draft tool face defined by SCORE-DRAFT-CONTRACT-1
// (coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md §5.2, ruling
// coord/rulings/2026-11-21-score-draft-tradeoffs-T1T9.md).
//
// Four agent-local commands (registered in tools/catalog.go, dispatched from
// Harness.invokeLocal before any kernel send — draft storage never touches
// the kernel):
//
//	list_score_drafts  score_draft.list   — reopen Verify() pass: tri-state
//	                         rows + divergences + soft-limit usage (§3.6, T7).
//	save_score_draft   score_draft.save   — workbench-local buffer payload
//	                         (451 UI wiring comes later; command face first).
//	                         Notes are beat-based workbench rows; this file
//	                         encodes the standard PPQ SMF payload (449 store
//	                         keeps bytes opaque — its receipt assigns SMF
//	                         encoding to this card).
//	load_score_draft   score_draft.load   — manifest record + SMF-decoded
//	                         note rows for the workbench buffer.
//	delete_score_draft score_draft.delete — explicit deletion only; reopen
//	                         never deletes (§3.6).
//
// Contract anchors honored here:
//   - §3.2 project scoping: the store resolves from projectstore.Current()
//     (`.vit_agent/<uuid>/score_drafts/`, ruling T1=a); an unbound project is
//     an honest error — drafts are never written to a fallback/temp location.
//   - §3.4 the manifest is authoritative: container_length_beats and the
//     snapshots are stored verbatim (no max(lastNoteEnd, 4) derivation
//     anywhere); SMF payload carries matching tempo/time-signature meta
//     events so reopen divergence disclosure stays clean.
//   - §3.5 zero-note drafts are legal (rest drafts); an empty SMF payload is
//     encoded with meta events only.
//   - RiskConfirm level follows the import_midi_to_track precedent
//     (catalog.go); MutatesProject stays false because draft writes never
//     touch the kernel project or the working session (contract §3.6: drafts
//     do not enter project history) — the confirmation gate comes from
//     RequiresConfirmation + RiskConfirm, not from auto history baselines.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	"vit-daw-agent/internal/projectstore"
	"vit-daw-agent/internal/scoredrafts"
)

// scoreDraftSMFDivision is the PPQ timing resolution of every payload this
// bridge writes. The kernel import path only requires PPQ (it reads the
// division from the header), so 480 is a free, conventional choice; it is
// fixed per draft at save time and echoed on load from the file itself.
const scoreDraftSMFDivision = 480

// scoreDraftMaxNotes bounds one draft's note rows so a hostile payload
// request cannot balloon the store (fail-honest rejection, not silent trim).
const scoreDraftMaxNotes = 10000

// scoreDraftStoreFromActiveProject resolves the draft store for the active
// V2 project store (contract §3.2: project-scoped; ruling T1: agent store
// root). No active project = honest failure: drafts must never land in a
// fallback directory because they would silently escape the fork/rebind
// lifecycle that carries them (contract §3.6).
func scoreDraftStoreFromActiveProject() (*scoredrafts.Store, error) {
	roots, ok := projectstore.Current()
	if !ok || strings.TrimSpace(roots.Agent) == "" || strings.TrimSpace(roots.ProjectUUID) == "" {
		return nil, errors.New("score draft commands require an active project (V2 agent store not bound)")
	}
	return scoredrafts.New(scoredrafts.RootForAgentStore(roots.Agent), roots.ProjectUUID), nil
}

// ---- save path -----------------------------------------------------------

// scoreDraftSpecFromArgs parses the save_score_draft spec fields. Every
// snapshot is explicit: there is deliberately no default container length or
// tempo derivation (contract §3.4 — derivation is the exact behavior the
// contract bans for container length).
func scoreDraftSpecFromArgs(cmd map[string]any) (scoredrafts.DraftSpec, error) {
	spec := scoredrafts.DraftSpec{
		AssetID:     strings.TrimSpace(firstString(cmd, "asset_id", "draft_id")),
		DisplayName: strings.TrimSpace(firstString(cmd, "display_name", "draft_name", "name")),
		SourceNote:  strings.TrimSpace(firstString(cmd, "source_note")),
	}
	if spec.DisplayName == "" {
		return spec, fmt.Errorf("%w: save_score_draft requires display_name (user-facing draft name)", scoredrafts.ErrInvalidSpec)
	}
	numerator, denominator, err := scoreDraftTimeSignatureFromArgs(cmd)
	if err != nil {
		return spec, err
	}
	spec.TimeSignature = scoredrafts.TimeSignature{Numerator: numerator, Denominator: denominator}
	tempo, ok := numberValueFromMap(cmd, "tempo_bpm", "bpm")
	if !ok {
		return spec, fmt.Errorf("%w: save_score_draft requires tempo_bpm (single-tempo v1 snapshot)", scoredrafts.ErrInvalidSpec)
	}
	if math.IsNaN(tempo) || math.IsInf(tempo, 0) || tempo <= 0 {
		return spec, fmt.Errorf("%w: tempo_bpm must be a finite value > 0, got %v", scoredrafts.ErrInvalidSpec, tempo)
	}
	spec.TempoBPM = tempo
	container, ok := numberValueFromMap(cmd, "container_length_beats", "container_beats")
	if !ok {
		return spec, fmt.Errorf("%w: save_score_draft requires container_length_beats (explicit, never derived)", scoredrafts.ErrInvalidSpec)
	}
	if math.IsNaN(container) || math.IsInf(container, 0) || container < 0 {
		return spec, fmt.Errorf("%w: container_length_beats must be a finite value >= 0, got %v", scoredrafts.ErrInvalidSpec, container)
	}
	spec.ContainerLengthBeats = container
	return spec, nil
}

// scoreDraftTimeSignatureFromArgs accepts the structured form
// time_signature:{numerator, denominator}, the flat aliases
// time_signature_numerator/time_signature_denominator, and the wire form
// "4/4" (mirroring the set_time_signature normalization precedent). v1
// constrains denominator to 4; the store re-validates fail-closed.
func scoreDraftTimeSignatureFromArgs(cmd map[string]any) (int, int, error) {
	numerator, denominator := 0, 0
	if sig, ok := cmd["time_signature"].(map[string]any); ok {
		numRaw, numOK := numberValueFromMap(sig, "numerator", "num")
		denRaw, denOK := numberValueFromMap(sig, "denominator", "denom")
		if numOK && denOK {
			numerator, denominator = int(math.Round(numRaw)), int(math.Round(denRaw))
		}
	}
	if numerator == 0 {
		if raw := strings.TrimSpace(firstString(cmd, "time_signature", "meter")); raw != "" {
			parts := strings.Split(raw, "/")
			if len(parts) == 2 {
				var nErr, dErr error
				numerator, nErr = parseScoreDraftInt(parts[0])
				denominator, dErr = parseScoreDraftInt(parts[1])
				if nErr != nil || dErr != nil {
					numerator, denominator = 0, 0
				}
			}
		}
	}
	if numerator == 0 {
		if numRaw, ok := numberValueFromMap(cmd, "time_signature_numerator"); ok {
			numerator = int(math.Round(numRaw))
		}
		if denRaw, ok := numberValueFromMap(cmd, "time_signature_denominator"); ok {
			denominator = int(math.Round(denRaw))
		}
	}
	if numerator < 1 || denominator < 1 {
		return 0, 0, fmt.Errorf("%w: save_score_draft requires a time_signature snapshot (structured object, \"n/d\" string, or flat numerator/denominator keys)", scoredrafts.ErrInvalidSpec)
	}
	if denominator != 4 {
		return 0, 0, fmt.Errorf("%w: v1 time signature denominator must be 4, got %d", scoredrafts.ErrInvalidSpec, denominator)
	}
	return numerator, denominator, nil
}

func parseScoreDraftInt(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty integer field")
	}
	value := 0
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("%q is not a non-negative integer", raw)
		}
		value = value*10 + int(r-'0')
		if value > 1<<30 {
			return 0, fmt.Errorf("%q overflows the integer field", raw)
		}
	}
	return value, nil
}

// scoreDraftNote is one decoded/encoded note in beat space (the workbench
// local buffer shape: kernel.ts KernelNote {pitch, start, length} plus the
// optional velocity, whose kernel default is 100).
type scoreDraftNote struct {
	Pitch       int
	Velocity    int
	StartBeats  float64
	LengthBeats float64
}

// scoreDraftNotesFromArgs parses the notes array. Absent/empty notes are
// legal (rest drafts, §3.5) — presence of a container length decides the
// semantics, not note rows.
func scoreDraftNotesFromArgs(cmd map[string]any) ([]scoreDraftNote, error) {
	rows := mapRowsFromAny(cmd["notes"])
	if len(rows) == 0 {
		return nil, nil
	}
	if len(rows) > scoreDraftMaxNotes {
		return nil, fmt.Errorf("%w: notes array has %d rows, v1 draft save accepts at most %d", scoredrafts.ErrInvalidSpec, len(rows), scoreDraftMaxNotes)
	}
	notes := make([]scoreDraftNote, 0, len(rows))
	for i, row := range rows {
		pitchRaw, ok := numberValueFromMap(row, "pitch", "note")
		if !ok {
			return nil, fmt.Errorf("%w: notes[%d] requires pitch", scoredrafts.ErrInvalidSpec, i)
		}
		pitch := int(math.Round(pitchRaw))
		if pitch < 0 || pitch > 127 {
			return nil, fmt.Errorf("%w: notes[%d] pitch %d outside MIDI range 0-127", scoredrafts.ErrInvalidSpec, i, pitch)
		}
		start, ok := numberValueFromMap(row, "start_beats", "start")
		if !ok {
			return nil, fmt.Errorf("%w: notes[%d] requires start_beats (workbench beat space)", scoredrafts.ErrInvalidSpec, i)
		}
		if math.IsNaN(start) || math.IsInf(start, 0) || start < 0 {
			return nil, fmt.Errorf("%w: notes[%d] start_beats must be a finite value >= 0, got %v", scoredrafts.ErrInvalidSpec, i, start)
		}
		length, ok := numberValueFromMap(row, "length_beats", "length")
		if !ok {
			return nil, fmt.Errorf("%w: notes[%d] requires length_beats (workbench beat space)", scoredrafts.ErrInvalidSpec, i)
		}
		if math.IsNaN(length) || math.IsInf(length, 0) || length <= 0 {
			return nil, fmt.Errorf("%w: notes[%d] length_beats must be a finite value > 0, got %v", scoredrafts.ErrInvalidSpec, i, length)
		}
		velocity := 100.0
		if vRaw, ok := numberValueFromMap(row, "velocity", "vel"); ok {
			velocity = vRaw
		}
		vel := int(math.Round(velocity))
		if vel < 1 || vel > 127 {
			return nil, fmt.Errorf("%w: notes[%d] velocity %d outside range 1-127", scoredrafts.ErrInvalidSpec, i, vel)
		}
		notes = append(notes, scoreDraftNote{Pitch: pitch, Velocity: vel, StartBeats: start, LengthBeats: length})
	}
	return notes, nil
}

// ---- SMF encoding --------------------------------------------------------

// scoreDraftSMFEvent is one track event pinned to an absolute tick. Rank
// orders same-tick events: meta first, then note-offs, then note-ons so a
// retriggered pitch never gets cut by its own note-off arriving late.
type scoreDraftSMFEvent struct {
	tick int64
	rank int
	data []byte
}

const (
	scoreDraftSMFRankMeta    = 0
	scoreDraftSMFRankNoteOff = 1
	scoreDraftSMFRankNoteOn  = 2
)

// encodeScoreDraftSMF writes a format-0 PPQ SMF carrying the manifest-aligned
// meta events (tempo FF 51, time signature FF 58, contract §3.4) plus the
// note rows. Zero-note payloads are legal and encode meta-only tracks (§3.5).
// The container length is NOT encoded — SMF has no container concept and
// deriving one is banned (§3.4); the manifest stays authoritative.
func encodeScoreDraftSMF(notes []scoreDraftNote, spec scoredrafts.DraftSpec) ([]byte, error) {
	tempoMicros := int64(math.Round(60_000_000 / spec.TempoBPM))
	if tempoMicros <= 0 || tempoMicros > 0xFFFFFF {
		return nil, fmt.Errorf("%w: tempo_bpm %v is outside the encodable SMF range", scoredrafts.ErrInvalidSpec, spec.TempoBPM)
	}
	signatureExponent, ok := scoreDraftPowerOfTwoExponent(spec.TimeSignature.Denominator)
	if !ok {
		return nil, fmt.Errorf("%w: time signature denominator %d is not a power of two", scoredrafts.ErrInvalidSpec, spec.TimeSignature.Denominator)
	}

	events := []scoreDraftSMFEvent{
		{tick: 0, rank: scoreDraftSMFRankMeta, data: []byte{0xFF, 0x58, 0x04, byte(spec.TimeSignature.Numerator), byte(signatureExponent), 24, 8}},
		{tick: 0, rank: scoreDraftSMFRankMeta, data: []byte{0xFF, 0x51, 0x03, byte(tempoMicros >> 16), byte(tempoMicros >> 8), byte(tempoMicros)}},
	}
	for _, note := range notes {
		startTick := int64(math.Round(note.StartBeats * scoreDraftSMFDivision))
		lengthTicks := int64(math.Round(note.LengthBeats * scoreDraftSMFDivision))
		if startTick < 0 {
			return nil, fmt.Errorf("%w: note start %v beats encodes to a negative tick", scoredrafts.ErrInvalidSpec, note.StartBeats)
		}
		if lengthTicks <= 0 {
			return nil, fmt.Errorf("%w: note length %v beats encodes to %d ticks at %d PPQ — too short to encode", scoredrafts.ErrInvalidSpec, note.LengthBeats, lengthTicks, scoreDraftSMFDivision)
		}
		events = append(events,
			scoreDraftSMFEvent{tick: startTick, rank: scoreDraftSMFRankNoteOn, data: []byte{0x90, byte(note.Pitch), byte(note.Velocity)}},
			scoreDraftSMFEvent{tick: startTick + lengthTicks, rank: scoreDraftSMFRankNoteOff, data: []byte{0x80, byte(note.Pitch), 0}},
		)
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].tick != events[j].tick {
			return events[i].tick < events[j].tick
		}
		return events[i].rank < events[j].rank
	})

	track := make([]byte, 0, 32+len(events)*6)
	previous := int64(0)
	for _, event := range events {
		track = appendVLQBytes(track, uint32(event.tick-previous))
		track = append(track, event.data...)
		previous = event.tick
	}
	track = append(track, 0x00, 0xFF, 0x2F, 0x00) // end of track

	header := make([]byte, 0, 8+6)
	header = append(header, "MThd"...)
	header = binary.BigEndian.AppendUint32(header, 6)
	header = binary.BigEndian.AppendUint16(header, 0) // format 0
	header = binary.BigEndian.AppendUint16(header, 1) // one track
	header = binary.BigEndian.AppendUint16(header, scoreDraftSMFDivision)

	chunk := make([]byte, 0, 8+len(track))
	chunk = append(chunk, "MTrk"...)
	chunk = binary.BigEndian.AppendUint32(chunk, uint32(len(track)))
	return append(header, append(chunk, track...)...), nil
}

func scoreDraftPowerOfTwoExponent(value int) (int, bool) {
	if value < 1 {
		return 0, false
	}
	exponent := 0
	for value > 1 {
		if value%2 != 0 {
			return 0, false
		}
		value /= 2
		exponent++
		if exponent > 30 {
			return 0, false
		}
	}
	return exponent, true
}

func appendVLQBytes(dst []byte, value uint32) []byte {
	if value < 0x80 {
		return append(dst, byte(value))
	}
	buffer := []byte{byte(value & 0x7F)}
	value >>= 7
	for value > 0 {
		buffer = append(buffer, byte(value&0x7F)|0x80)
		value >>= 7
	}
	for i := len(buffer) - 1; i >= 0; i-- {
		dst = append(dst, buffer[i])
	}
	return dst
}

// ---- SMF decoding (load path) --------------------------------------------

// scoreDraftSMFContent is what load_score_draft decodes back out of a stored
// payload: the note rows in beat space plus the meta echoes. Manifest fields
// stay authoritative (§3.4) — this content is the workbench buffer payload.
type scoreDraftSMFContent struct {
	Format         int
	Division       int
	Notes          []scoreDraftNote
	TempoBPM       float64
	TempoCount     int
	Numerator      int
	Denominator    int
	SignatureCount int
}

// decodeScoreDraftSMF performs a minimal read-only decode (mirrors the
// scoredrafts verify.go parser scope but extracts notes instead of counts).
// SMPTE timing is rejected honestly (v1 drafts are PPQ, contract §3.4).
func decodeScoreDraftSMF(data []byte) (scoreDraftSMFContent, error) {
	var content scoreDraftSMFContent
	if len(data) < 14 {
		return content, errors.New("SMF payload shorter than the 14-byte header")
	}
	if string(data[0:4]) != "MThd" {
		return content, errors.New("SMF payload missing MThd header chunk")
	}
	headerLength := int(binary.BigEndian.Uint32(data[4:8]))
	if headerLength < 6 || 8+headerLength > len(data) {
		return content, errors.New("SMF payload has an invalid MThd chunk length")
	}
	content.Format = int(binary.BigEndian.Uint16(data[8:10]))
	content.Division = int(binary.BigEndian.Uint16(data[12:14]))
	if content.Division&0x8000 != 0 {
		return content, errors.New("SMPTE timing not supported for v1 score drafts (PPQ only)")
	}
	if content.Division == 0 {
		return content, errors.New("SMF payload declares zero division")
	}

	type openNote struct {
		note      scoreDraftNote
		startTick int64
	}
	offset := 8 + headerLength
	for offset+8 <= len(data) {
		chunkType := string(data[offset : offset+4])
		chunkLength := int(binary.BigEndian.Uint32(data[offset+4 : offset+8]))
		chunkStart := offset + 8
		if chunkStart+chunkLength > len(data) {
			return content, fmt.Errorf("SMF chunk %q length exceeds payload size", chunkType)
		}
		if chunkType == "MTrk" {
			track := data[chunkStart : chunkStart+chunkLength]
			openByPitch := map[int]*scoreDraftOpenNote{}
			position := 0
			tick := int64(0)
			var runningStatus byte
			for position < len(track) {
				delta, next, err := scoreDraftReadVarLen(track, position)
				if err != nil {
					return content, err
				}
				tick += int64(delta)
				position = next
				if position >= len(track) {
					return content, errors.New("SMF track truncated before event status")
				}
				status := track[position]
				if status < 0x80 {
					if runningStatus == 0 {
						return content, errors.New("SMF running status without a preceding status byte")
					}
					status = runningStatus
				} else {
					position++
					runningStatus = 0
					if status == 0xFF {
						if position >= len(track) {
							return content, errors.New("SMF meta event truncated")
						}
						metaType := track[position]
						position++
						length, next, err := scoreDraftReadVarLen(track, position)
						if err != nil {
							return content, err
						}
						position = next
						if position+length > len(track) {
							return content, errors.New("SMF meta event data truncated")
						}
						meta := track[position : position+length]
						switch metaType {
						case 0x51:
							if length == 3 {
								micros := int(meta[0])<<16 | int(meta[1])<<8 | int(meta[2])
								if micros > 0 {
									content.TempoBPM = float64(60_000_000) / float64(micros)
									content.TempoCount++
								}
							}
						case 0x58:
							if length == 4 {
								exponent := int(int8(meta[1]))
								if exponent >= 0 && exponent <= 16 {
									content.Numerator = int(meta[0])
									content.Denominator = 1 << exponent
									content.SignatureCount++
								}
							}
						}
						position += length
						continue
					}
					if status == 0xF0 || status == 0xF7 {
						length, next, err := scoreDraftReadVarLen(track, position)
						if err != nil {
							return content, err
						}
						position = next
						if position+length > len(track) {
							return content, errors.New("SMF sysex event truncated")
						}
						position += length
						continue
					}
					if status >= 0xF1 && status <= 0xFE {
						continue
					}
					runningStatus = status
				}
				dataBytes := scoreDraftChannelDataBytes(status)
				if dataBytes < 0 {
					return content, fmt.Errorf("SMF track carries unsupported status byte 0x%02X", status)
				}
				if position+dataBytes > len(track) {
					return content, errors.New("SMF channel message truncated")
				}
				if dataBytes >= 2 {
					pitch := int(track[position])
					second := int(track[position+1])
					channel := int(status & 0x0F)
					switch status & 0xF0 {
					case 0x90:
						if second > 0 {
							if _, exists := openByPitch[channel<<8|pitch]; !exists {
								openByPitch[channel<<8|pitch] = &scoreDraftOpenNote{
									note:      scoreDraftNote{Pitch: pitch, Velocity: second},
									startTick: tick,
								}
							}
						} else {
							scoreDraftCloseNote(&content, openByPitch, channel, pitch, tick)
						}
					case 0x80:
						scoreDraftCloseNote(&content, openByPitch, channel, pitch, tick)
					}
				}
				position += dataBytes
			}
			// Unterminated note-ons close at the final tick (honest closure:
			// the bytes keep their content_sha256, no silent rewrite).
			lastTick := tick
			for key, open := range openByPitch {
				note := open.note
				lengthTicks := lastTick - open.startTick
				if lengthTicks <= 0 {
					lengthTicks = 1
				}
				note.StartBeats = float64(open.startTick) / float64(content.Division)
				note.LengthBeats = float64(lengthTicks) / float64(content.Division)
				content.Notes = append(content.Notes, note)
				delete(openByPitch, key)
			}
		}
		offset = chunkStart + chunkLength
	}
	return content, nil
}

func scoreDraftCloseNote(content *scoreDraftSMFContent, openByPitch map[int]*scoreDraftOpenNote, channel, pitch int, tick int64) {
	key := channel<<8 | pitch
	open, exists := openByPitch[key]
	if !exists {
		return
	}
	note := open.note
	lengthTicks := tick - open.startTick
	if lengthTicks <= 0 {
		lengthTicks = 1
	}
	note.StartBeats = float64(open.startTick) / float64(content.Division)
	note.LengthBeats = float64(lengthTicks) / float64(content.Division)
	content.Notes = append(content.Notes, note)
	delete(openByPitch, key)
}

// scoreDraftOpenNote is decode-time bookkeeping for a note-on awaiting its
// note-off partner.
type scoreDraftOpenNote struct {
	note      scoreDraftNote
	startTick int64
}

func scoreDraftChannelDataBytes(status byte) int {
	switch status & 0xF0 {
	case 0xC0, 0xD0:
		return 1
	case 0x80, 0x90, 0xA0, 0xB0, 0xE0:
		return 2
	default:
		return -1
	}
}

func scoreDraftReadVarLen(data []byte, position int) (int, int, error) {
	value := 0
	for i := 0; i < 4; i++ {
		if position >= len(data) {
			return 0, position, errors.New("SMF variable-length quantity truncated")
		}
		b := data[position]
		position++
		value = value<<7 | int(b&0x7F)
		if b&0x80 == 0 {
			return value, position, nil
		}
	}
	return 0, position, errors.New("SMF variable-length quantity longer than 4 bytes")
}

// ---- result faces ---------------------------------------------------------

func scoreDraftRecordMap(record scoredrafts.DraftRecord) map[string]any {
	return map[string]any{
		"asset_id":               record.AssetID,
		"relative_path":          record.RelativePath,
		"display_name":           record.DisplayName,
		"content_sha256":         record.ContentSHA256,
		"size_bytes":             record.SizeBytes,
		"time_signature":         map[string]any{"numerator": record.TimeSignature.Numerator, "denominator": record.TimeSignature.Denominator},
		"tempo_bpm":              record.TempoBPM,
		"container_length_beats": record.ContainerLengthBeats,
		"note_count":             record.NoteCount,
		"created_at":             record.CreatedAt,
		"updated_at":             record.UpdatedAt,
		"source_note":            record.SourceNote,
		"unknown_fields":         record.UnknownFields,
		"integrity":              record.Integrity,
		"promotion_blocked":      record.PromotionBlocked(),
	}
}

func scoreDraftUsageMap(usage scoredrafts.SoftLimitUsage) map[string]any {
	return map[string]any{
		"draft_count": usage.DraftCount,
		"total_bytes": usage.TotalBytes,
		"count_over":  usage.CountOver,
		"bytes_over":  usage.BytesOver,
		"detail":      usage.Detail,
	}
}

func scoreDraftIDFromArgs(cmd map[string]any) (string, error) {
	assetID := strings.TrimSpace(firstString(cmd, "asset_id", "draft_id"))
	if assetID == "" {
		return "", errors.New("score draft command requires asset_id (see list_score_drafts)")
	}
	return assetID, nil
}

// ---- Harness handlers (wired from invokeLocal) ----------------------------

// scoreDraftList runs the contract §3.6 reopen pass as the listing face:
// tri-state rows, divergence disclosures, and ruling T7 soft-limit usage.
// Missing payloads and hash mismatches are revealed as-is — rows are never
// silently deleted or rebuilt.
func (h *Harness) scoreDraftList() (map[string]any, error) {
	store, err := scoreDraftStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	verified, usage, err := store.Verify()
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]any, 0, len(verified))
	for _, draft := range verified {
		row := scoreDraftRecordMap(draft.DraftRecord)
		row["state"] = string(draft.State)
		if len(draft.Divergences) > 0 {
			row["divergences"] = draft.Divergences
		}
		if draft.SMFParseError != "" {
			row["smf_parse_error"] = draft.SMFParseError
		}
		rows = append(rows, row)
	}
	return map[string]any{
		"status": "ok",
		"count":  len(rows),
		"usage":  scoreDraftUsageMap(usage),
		"drafts": rows,
	}, nil
}

// scoreDraftSave parses the workbench-local buffer arguments (451 will be the
// first producer; the command face ships first per the card), encodes the
// PPQ SMF payload, and hands the bytes to the 449 store. Empty spec.AssetID
// creates a new draft; a non-empty id edits in place keeping its identity
// (§3.1).
func (h *Harness) scoreDraftSave(cmd map[string]any) (map[string]any, error) {
	store, err := scoreDraftStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	spec, err := scoreDraftSpecFromArgs(cmd)
	if err != nil {
		return nil, err
	}
	notes, err := scoreDraftNotesFromArgs(cmd)
	if err != nil {
		return nil, err
	}
	// The manifest note count must match the encoded payload (§3.6 verify
	// pass discloses count divergence; keep the save face clean by deriving
	// the count from the rows actually encoded, never from note ends).
	spec.NoteCount = len(notes)
	payload, err := encodeScoreDraftSMF(notes, spec)
	if err != nil {
		return nil, err
	}
	record, usage, err := store.SaveDraft(payload, spec)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"status": "ok",
		"draft":  scoreDraftRecordMap(record),
		"usage":  scoreDraftUsageMap(usage),
	}, nil
}

// scoreDraftLoad returns the manifest record plus the SMF-decoded note rows
// for the workbench buffer. A lost payload is an honest error (the row stays
// in the index — deletion is explicit only, §3.6).
func (h *Harness) scoreDraftLoad(cmd map[string]any) (map[string]any, error) {
	store, err := scoreDraftStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	assetID, err := scoreDraftIDFromArgs(cmd)
	if err != nil {
		return nil, err
	}
	payload, record, err := store.LoadPayload(assetID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("score draft %s payload file is missing (row kept, disclose via list_score_drafts): %w", assetID, err)
		}
		return nil, err
	}
	content, decodeErr := decodeScoreDraftSMF(payload)
	if decodeErr != nil {
		return nil, fmt.Errorf("score draft %s payload is stored but not decodable as SMF (fail-honest): %v", assetID, decodeErr)
	}
	noteRows := make([]map[string]any, 0, len(content.Notes))
	for _, note := range content.Notes {
		noteRows = append(noteRows, map[string]any{
			"pitch":        note.Pitch,
			"velocity":     note.Velocity,
			"start_beats":  note.StartBeats,
			"length_beats": note.LengthBeats,
		})
	}
	return map[string]any{
		"status": "ok",
		"draft":  scoreDraftRecordMap(record),
		"payload": map[string]any{
			"format":          "smf",
			"division":        content.Division,
			"size_bytes":      len(payload),
			"tempo_bpm":       content.TempoBPM,
			"tempo_count":     content.TempoCount,
			"time_signature":  map[string]any{"numerator": content.Numerator, "denominator": content.Denominator},
			"signature_count": content.SignatureCount,
			"notes":           noteRows,
		},
	}, nil
}

// scoreDraftDelete performs the explicit deletion (index row + payload
// file). The reopen/list path never deletes on its own (§3.6).
func (h *Harness) scoreDraftDelete(cmd map[string]any) (map[string]any, error) {
	store, err := scoreDraftStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	assetID, err := scoreDraftIDFromArgs(cmd)
	if err != nil {
		return nil, err
	}
	index, err := store.DeleteDraft(assetID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"status":                "ok",
		"deleted":               assetID,
		"remaining_draft_count": len(index.Drafts),
		"usage":                 scoreDraftUsageMap(store.UsageFromIndex(index)),
	}, nil
}
