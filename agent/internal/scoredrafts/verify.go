package scoredrafts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// PromotionBlocked reports whether a draft entry must refuse promotion
// (contract §3.8): entries flagged with unknown future-version fields, or
// entries carrying a persisted integrity mismatch marker, are kept in the
// library but never promoted.
func (r DraftRecord) PromotionBlocked() bool {
	return r.UnknownFields || r.Integrity == "mismatch"
}

// Verify performs the reopen pass defined by contract §3.6:
//   - load index (schema fail-closed on unsupported versions, project
//     identity fail-closed on mismatch);
//   - verify every entry's payload bytes against content_sha256 and classify
//     the tri-state present / missing / integrity_mismatch;
//   - decode SMF meta events for divergence disclosure against the
//     authoritative manifest fields (§3.4), fail-honest on parse errors;
//   - flag entries carrying unknown future-version fields (§3.8);
//   - disclose soft-limit usage (ruling T7).
//
// Verify never mutates disk state: missing payloads and hash mismatches are
// disclosed as-is; index rows are never silently deleted or rebuilt.
func (s *Store) Verify() ([]VerifiedDraft, SoftLimitUsage, error) {
	index, err := s.LoadIndex()
	if err != nil {
		return nil, SoftLimitUsage{}, err
	}
	unknownByIndex := s.detectUnknownEntryFields()
	seenIDs := map[string]int{}
	results := make([]VerifiedDraft, 0, len(index.Drafts))
	for i, record := range index.Drafts {
		verified := VerifiedDraft{DraftRecord: record, State: StatePresent}
		if len(unknownByIndex[i]) > 0 {
			verified.UnknownFields = true
			verified.Divergences = append(verified.Divergences,
				"entry carries fields from a newer schema version (kept, promotion refused)")
		}
		if seen, exists := seenIDs[record.AssetID]; exists {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("duplicate asset id with entry %d (unique key invariant violated)", seen))
		} else {
			seenIDs[record.AssetID] = i
		}
		if !draftIDPattern.MatchString(record.AssetID) {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("asset id %q does not match the stable id format", record.AssetID))
		}
		payloadPath, expectedRelative, pathErr := s.payloadPaths(record.AssetID)
		switch {
		case pathErr != nil:
			// Escape guards and malformed ids reject the derived path only;
			// the entry stays, the payload is treated as unreachable
			// (fail-closed, no speculative reads outside the root).
			verified.State = StateMissing
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("relative path rejected for payload access: %v", pathErr))
		case record.RelativePath != expectedRelative:
			verified.State = StateMissing
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("relative_path %q deviates from the canonical layout %q; payload not read",
					record.RelativePath, expectedRelative))
		default:
			data, readErr := os.ReadFile(payloadPath)
			switch {
			case readErr != nil && errors.Is(readErr, os.ErrNotExist):
				verified.State = StateMissing
				verified.Divergences = append(verified.Divergences,
					"payload file missing (disclosed as-is, entry not removed)")
			case readErr != nil:
				verified.State = StateMissing
				verified.Divergences = append(verified.Divergences,
					fmt.Sprintf("payload unreadable: %v", readErr))
			default:
				sum := sha256.Sum256(data)
				actualHash := hex.EncodeToString(sum[:])
				if actualHash != record.ContentSHA256 {
					verified.State = StateMismatch
					verified.Divergences = append(verified.Divergences,
						fmt.Sprintf("content hash mismatch: index %s, payload %s (disclosed, not replaced)",
							record.ContentSHA256, actualHash))
				} else {
					s.discloseSMFMeta(&verified, data)
				}
			}
		}
		results = append(results, verified)
	}
	return results, s.UsageFromIndex(index), nil
}

// knownDraftEntryFields lists the JSON keys this schema version understands
// (contract §3.8: additive evolution only; anything else is flagged).
var knownDraftEntryFields = map[string]bool{
	"asset_id":              true,
	"relative_path":         true,
	"display_name":          true,
	"content_sha256":        true,
	"size_bytes":            true,
	"time_signature":        true,
	"tempo_bpm":             true,
	"container_length_beats": true,
	"note_count":            true,
	"created_at":            true,
	"updated_at":            true,
	"source_note":           true,
	"artifact_id":           true,
	"unknown_fields":        true,
	"integrity":             true,
}

var knownTimeSignatureFields = map[string]bool{
	"numerator":   true,
	"denominator": true,
}

// detectUnknownEntryFields re-reads index.json raw and maps entry position
// to unknown top-level (and time_signature) keys. A future-version field on
// an entry keeps that entry and flags it (§3.8) — it never rejects the read.
func (s *Store) detectUnknownEntryFields() map[int][]string {
	unknown := map[int][]string{}
	data, err := os.ReadFile(filepath.Join(s.Root, IndexFileName))
	if err != nil {
		return unknown
	}
	var probe struct {
		Drafts []map[string]json.RawMessage `json:"drafts"`
	}
	if json.Unmarshal(data, &probe) != nil {
		return unknown
	}
	for i, entry := range probe.Drafts {
		for key, raw := range entry {
			if knownDraftEntryFields[key] {
				if key == "time_signature" {
					var signature map[string]json.RawMessage
					if json.Unmarshal(raw, &signature) == nil {
						for subKey := range signature {
							if !knownTimeSignatureFields[subKey] {
								unknown[i] = append(unknown[i], "time_signature."+subKey)
							}
						}
					}
				}
				continue
			}
			unknown[i] = append(unknown[i], key)
		}
	}
	return unknown
}

// discloseSMFMeta decodes tempo / time-signature meta events and note-on
// count from a verified payload and records divergences against the
// authoritative manifest fields (§3.4: manifest wins, disagreement is
// revealed, never silently resolved). Parse problems are fail-honest
// disclosures and do not flip the tri-state (the hash already matched).
func (s *Store) discloseSMFMeta(verified *VerifiedDraft, data []byte) {
	meta, err := parseSMFMeta(data)
	if err != nil {
		verified.SMFParseError = err.Error()
		return
	}
	if meta.divisionSMPTE {
		verified.SMFParseError = "SMPTE timing not decoded (v1 drafts use PPQ)"
	}
	if meta.signatureCount > 0 {
		if meta.signatureCount > 1 {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("multiple time signatures in SMF payload (%d), v1 expects a single one", meta.signatureCount))
		} else if meta.numerator != verified.TimeSignature.Numerator || meta.denominator != verified.TimeSignature.Denominator {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("time signature divergence: manifest %d/%d, SMF meta %d/%d",
					verified.TimeSignature.Numerator, verified.TimeSignature.Denominator, meta.numerator, meta.denominator))
		}
	}
	if meta.tempoCount > 0 {
		if meta.tempoCount > 1 {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("multiple tempo events in SMF payload (%d), v1 expects a single one", meta.tempoCount))
		} else if tempoDiverges(verified.TempoBPM, meta.tempoBPM) {
			verified.Divergences = append(verified.Divergences,
				fmt.Sprintf("tempo divergence: manifest %.3f bpm, SMF meta %.3f bpm", verified.TempoBPM, meta.tempoBPM))
		}
	}
	if meta.noteOnCount != verified.NoteCount {
		verified.Divergences = append(verified.Divergences,
			fmt.Sprintf("note count divergence: manifest %d, SMF note-on %d", verified.NoteCount, meta.noteOnCount))
	}
}

// tempoDiverges uses a 0.5% relative tolerance so integer microsecond tempo
// rounding does not produce noise disclosures.
func tempoDiverges(manifestBPM, smfBPM float64) bool {
	if manifestBPM <= 0 || smfBPM <= 0 {
		return manifestBPM != smfBPM
	}
	delta := manifestBPM - smfBPM
	if delta < 0 {
		delta = -delta
	}
	return delta > 0.005*manifestBPM
}

type smfMeta struct {
	format         int
	trackCount     int
	division       int
	divisionSMPTE  bool
	numerator      int
	denominator    int
	signatureCount int
	tempoBPM       float64
	tempoCount     int
	noteOnCount    int
}

// parseSMFMeta performs a minimal read-only decode of a Standard MIDI File:
// header chunk plus per-track event scan for FF 51 (tempo), FF 58 (time
// signature) and note-on events (velocity > 0). Zero-note payloads are
// legal (§3.5); the scan only reads, never writes.
func parseSMFMeta(data []byte) (smfMeta, error) {
	var meta smfMeta
	if len(data) < 14 {
		return meta, errors.New("SMF shorter than 14-byte header")
	}
	if string(data[0:4]) != "MThd" {
		return meta, errors.New("missing MThd header chunk")
	}
	headerLength := int(uint32(data[4])<<24 | uint32(data[5])<<16 | uint32(data[6])<<8 | uint32(data[7]))
	if headerLength < 6 || 8+headerLength > len(data) {
		return meta, errors.New("invalid MThd chunk length")
	}
	meta.format = int(uint16(data[8])<<8 | uint16(data[9]))
	meta.trackCount = int(uint16(data[10])<<8 | uint16(data[11]))
	division := int(uint16(data[12])<<8 | uint16(data[13]))
	meta.division = division
	if division&0x8000 != 0 {
		meta.divisionSMPTE = true
	}
	offset := 8 + headerLength
	for offset+8 <= len(data) {
		chunkType := string(data[offset : offset+4])
		chunkLength := int(uint32(data[offset+4])<<24 | uint32(data[offset+5])<<16 | uint32(data[offset+6])<<8 | uint32(data[offset+7]))
		chunkStart := offset + 8
		if chunkStart+chunkLength > len(data) {
			return meta, fmt.Errorf("chunk %q length exceeds file size", chunkType)
		}
		if chunkType == "MTrk" {
			if err := parseSMFTrackMeta(data[chunkStart:chunkStart+chunkLength], &meta); err != nil {
				return meta, err
			}
		}
		offset = chunkStart + chunkLength
	}
	return meta, nil
}

// parseSMFTrackMeta scans one track chunk. It handles running status, meta
// events, sysex escapes and channel messages with the standard data-byte
// counts. Malformed tracks surface as errors (fail-honest).
func parseSMFTrackMeta(track []byte, meta *smfMeta) error {
	position := 0
	var runningStatus byte
	for position < len(track) {
		delta, next, err := readVarLen(track, position)
		if err != nil {
			return err
		}
		_ = delta
		position = next
		if position >= len(track) {
			return errors.New("truncated track: event status missing")
		}
		status := track[position]
		if status < 0x80 {
			if runningStatus == 0 {
				return errors.New("running status without preceding status byte")
			}
			status = runningStatus
		} else {
			position++
			runningStatus = 0
			if status == 0xFF {
				if position >= len(track) {
					return errors.New("truncated meta event")
				}
				metaType := track[position]
				position++
				length, next, err := readVarLen(track, position)
				if err != nil {
					return err
				}
				position = next
				if position+length > len(track) {
					return errors.New("truncated meta event data")
				}
				data := track[position : position+length]
				switch metaType {
				case 0x51: // tempo: 3 bytes, microseconds per quarter note
					if length != 3 {
						return errors.New("tempo meta with invalid length")
					}
					microseconds := int(data[0])<<16 | int(data[1])<<8 | int(data[2])
					if microseconds > 0 {
						meta.tempoBPM = float64(60_000_000) / float64(microseconds)
						meta.tempoCount++
					}
				case 0x58: // time signature: nn dd cc bb
					if length != 4 {
						return errors.New("time signature meta with invalid length")
					}
					exponent := int(int8(data[1]))
					if exponent >= 0 && exponent <= 16 {
						meta.numerator = int(data[0])
						meta.denominator = 1 << exponent
						meta.signatureCount++
					}
				}
				position += length
				continue
			}
			if status == 0xF0 || status == 0xF7 {
				length, next, err := readVarLen(track, position)
				if err != nil {
					return err
				}
				position = next
				if position+length > len(track) {
					return errors.New("truncated sysex event")
				}
				position += length
				continue
			}
			if status >= 0xF1 && status <= 0xFE {
				continue // system real-time / undefined: no data bytes in files
			}
			runningStatus = status
		}
		dataBytes := channelMessageDataBytes(status)
		if dataBytes < 0 {
			return fmt.Errorf("unsupported status byte 0x%02X", status)
		}
		if position+dataBytes > len(track) {
			return errors.New("truncated channel message")
		}
		if status&0xF0 == 0x90 && dataBytes >= 2 && track[position+1] > 0 {
			meta.noteOnCount++
		}
		position += dataBytes
	}
	return nil
}

// channelMessageDataBytes returns the data byte count for a channel message
// status byte, or -1 when the byte cannot appear as a track event.
func channelMessageDataBytes(status byte) int {
	switch status & 0xF0 {
	case 0xC0, 0xD0: // program change, channel pressure: one data byte
		return 1
	case 0x80, 0x90, 0xA0, 0xB0, 0xE0: // note off/on, poly pressure, control, pitch bend: two
		return 2
	default:
		return -1
	}
}

// readVarLen decodes an SMF variable-length quantity starting at position.
func readVarLen(data []byte, position int) (int, int, error) {
	value := 0
	for i := 0; i < 4; i++ {
		if position >= len(data) {
			return 0, position, errors.New("truncated variable-length quantity")
		}
		b := data[position]
		position++
		value = value<<7 | int(b&0x7F)
		if b&0x80 == 0 {
			return value, position, nil
		}
	}
	return 0, position, errors.New("variable-length quantity longer than 4 bytes")
}
