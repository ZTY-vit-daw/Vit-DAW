// Package midiexport assembles project MIDI tracks/clips into a format-1
// multi-track Standard MIDI File — EXPORT-MULTITRACK-MIDI-1 (card 480).
//
// Agent-local and pure Go (standard library only): the kernel is not touched
// and no third-party codec is involved. The PPQ convention matches the score
// draft bridge (scoreDraftSMFDivision = 480 in harness/score_draft_bridge.go):
// PPQ is a free, conventional choice because readers take the division from
// the header. Beat→tick rounding happens once per note endpoint
// (math.Round(absoluteBeats*ppq)) so merged clips and quantized starts stay
// deterministic.
//
// Layout: MThd (format 1) + first MTrk chunk = conductor (time signature +
// tempo metas), then one MTrk chunk per exported track (track name, program
// change, note on/off pairs, end-of-track). Encoding is deterministic: the
// same input always produces byte-identical output.
package midiexport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

// DefaultPPQ is the default pulses-per-quarter-note resolution, matching the
// score draft bridge division (harness/score_draft_bridge.go scoreDraftSMFDivision).
const DefaultPPQ = 480

// ErrInvalidInput marks fail-closed rejections: the caller passed geometry or
// parameters that cannot be encoded faithfully, and nothing is written.
var ErrInvalidInput = errors.New("midiexport: invalid export input")

// maxVLQ is the largest delta/length value a Standard MIDI File encodes in a
// conventional four-byte variable-length quantity.
const maxVLQ = 0x0FFFFFFF

// Note is one clip-local note row exactly as the kernel get_midi_clip_notes
// reply discloses it (beats domain, quarter note = 1 beat).
type Note struct {
	Pitch    int
	Start    float64
	Length   float64
	Velocity int
}

// Clip is one MIDI clip on a track: its absolute offset on the track (beats)
// plus the clip-local notes. Offsets come from get_project_state
// start_seconds × tempo/60; the conversion basis is the caller's contract.
type Clip struct {
	ClipID      string
	OffsetBeats float64
	Notes       []Note
}

// TrackInput is one track selected for export. Channel and Program are the
// fixed agent-side choices (0/0 = channel 1, GM acoustic grand) because the
// kernel project state discloses no GM program; they are echoed in the
// receipt for honesty.
type TrackInput struct {
	TrackID string
	Name    string
	Channel int
	Program int
	Clips   []Clip
}

// Conductor carries the first-chunk meta events and their disclosure sources.
// TempoBPM is mandatory (it is also the clip-offset conversion basis).
// TimeSignature defaults to 4/4 upstream when music_context does not
// disclose one; both sources are echoed verbatim in the receipt.
type Conductor struct {
	TempoBPM                 float64
	TempoSource              string
	TimeSignatureNumerator   int
	TimeSignatureDenominator int
	TimeSignatureSource      string
}

// NoteEvent is one merged, absolutely-timed note after clip offsets are
// folded in and beats are quantized to ticks.
type NoteEvent struct {
	Pitch     int
	StartTick int64
	EndTick   int64
	Velocity  int
}

// TrackOutput is one exported MIDI track chunk.
type TrackOutput struct {
	TrackID   string
	Name      string
	Channel   int
	Program   int
	ClipCount int
	Notes     []NoteEvent
}

// Output is the assembled, ready-to-encode export.
type Output struct {
	PPQ       int
	Conductor Conductor
	Tracks    []TrackOutput
}

// Build merges every track's clips into absolute-tick note events (fail-closed:
// negative absolute positions, out-of-range pitches/velocities, notes that
// round to zero ticks, and empty tracks are rejected — nothing is encoded).
func Build(inputs []TrackInput, cond Conductor, ppq int) (*Output, error) {
	if ppq < 1 || ppq > 0x7FFF {
		return nil, fmt.Errorf("%w: ppq %d outside 1-32767", ErrInvalidInput, ppq)
	}
	if cond.TempoBPM <= 0 {
		return nil, fmt.Errorf("%w: tempo_bpm %v must be > 0", ErrInvalidInput, cond.TempoBPM)
	}
	if _, err := tempoMicrosecondsPerQuarter(cond.TempoBPM); err != nil {
		return nil, err
	}
	if cond.TimeSignatureNumerator < 1 || cond.TimeSignatureNumerator > 255 {
		return nil, fmt.Errorf("%w: time signature numerator %d outside 1-255", ErrInvalidInput, cond.TimeSignatureNumerator)
	}
	if !isPowerOfTwo(cond.TimeSignatureDenominator) {
		return nil, fmt.Errorf("%w: time signature denominator %d is not a power of two", ErrInvalidInput, cond.TimeSignatureDenominator)
	}

	out := &Output{PPQ: ppq, Conductor: cond}
	for _, input := range inputs {
		if len(input.Clips) == 0 {
			return nil, fmt.Errorf("%w: track %q has no clips (empty tracks are not exported)", ErrInvalidInput, input.TrackID)
		}
		if input.Channel < 0 || input.Channel > 15 {
			return nil, fmt.Errorf("%w: track %q channel %d outside 0-15", ErrInvalidInput, input.TrackID, input.Channel)
		}
		if input.Program < 0 || input.Program > 127 {
			return nil, fmt.Errorf("%w: track %q program %d outside 0-127", ErrInvalidInput, input.TrackID, input.Program)
		}
		track := TrackOutput{
			TrackID:   input.TrackID,
			Name:      input.Name,
			Channel:   input.Channel,
			Program:   input.Program,
			ClipCount: len(input.Clips),
		}
		for _, clip := range input.Clips {
			for i, note := range clip.Notes {
				if note.Pitch < 0 || note.Pitch > 127 {
					return nil, fmt.Errorf("%w: clip %s note %d pitch %d outside 0-127", ErrInvalidInput, clip.ClipID, i, note.Pitch)
				}
				if note.Velocity < 1 || note.Velocity > 127 {
					return nil, fmt.Errorf("%w: clip %s note %d velocity %d outside 1-127", ErrInvalidInput, clip.ClipID, i, note.Velocity)
				}
				if note.Length < 0 {
					return nil, fmt.Errorf("%w: clip %s note %d has negative length %v", ErrInvalidInput, clip.ClipID, i, note.Length)
				}
				absStart := clip.OffsetBeats + note.Start
				if absStart < 0 {
					return nil, fmt.Errorf("%w: clip %s note %d lands at negative absolute beat %v", ErrInvalidInput, clip.ClipID, i, absStart)
				}
				startTick := beatsToTicks(absStart, ppq)
				endTick := beatsToTicks(absStart+note.Length, ppq)
				if endTick <= startTick {
					return nil, fmt.Errorf("%w: clip %s note %d rounds to zero ticks at ppq %d (start %v len %v)", ErrInvalidInput, clip.ClipID, i, ppq, absStart, note.Length)
				}
				track.Notes = append(track.Notes, NoteEvent{
					Pitch:     note.Pitch,
					StartTick: startTick,
					EndTick:   endTick,
					Velocity:  note.Velocity,
				})
			}
		}
		if len(track.Notes) == 0 {
			return nil, fmt.Errorf("%w: track %q has no notes after clip merge (empty tracks are not exported)", ErrInvalidInput, input.TrackID)
		}
		// Deterministic order: (start, pitch, velocity); ties beyond that keep
		// kernel reply order (Stable sort), which is itself deterministic.
		sort.SliceStable(track.Notes, func(i, j int) bool {
			a, b := track.Notes[i], track.Notes[j]
			if a.StartTick != b.StartTick {
				return a.StartTick < b.StartTick
			}
			if a.Pitch != b.Pitch {
				return a.Pitch < b.Pitch
			}
			return a.Velocity < b.Velocity
		})
		out.Tracks = append(out.Tracks, track)
	}
	if len(out.Tracks) == 0 {
		return nil, fmt.Errorf("%w: selection resolved to zero exportable tracks", ErrInvalidInput)
	}
	return out, nil
}

// Encode renders the assembled export as format-1 SMF bytes. Deterministic:
// the same Output always encodes to byte-identical data.
func (o *Output) Encode() ([]byte, error) {
	if o == nil || o.PPQ < 1 || o.PPQ > 0x7FFF {
		return nil, fmt.Errorf("%w: output ppq out of range", ErrInvalidInput)
	}
	tempoUS, err := tempoMicrosecondsPerQuarter(o.Conductor.TempoBPM)
	if err != nil {
		return nil, err
	}
	denominatorExponent, err := powerOfTwoExponent(o.Conductor.TimeSignatureDenominator)
	if err != nil {
		return nil, err
	}

	header := make([]byte, 0, 14)
	header = append(header, 'M', 'T', 'h', 'd')
	header = binary.BigEndian.AppendUint32(header, 6)
	header = binary.BigEndian.AppendUint16(header, 1) // format 1
	header = binary.BigEndian.AppendUint16(header, uint16(1+len(o.Tracks)))
	header = binary.BigEndian.AppendUint16(header, uint16(o.PPQ))
	data := append([]byte(nil), header...)

	// Conductor chunk: tempo + time signature metas (card contract: both go in
	// the first track chunk).
	conductor := []smfEvent{
		{rank: smfRankMeta, data: []byte{0xFF, 0x58, 0x04, byte(o.Conductor.TimeSignatureNumerator), byte(denominatorExponent), 24, 8}},
		{rank: smfRankMeta, data: []byte{0xFF, 0x51, 0x03, byte(tempoUS >> 16 & 0xFF), byte(tempoUS >> 8 & 0xFF), byte(tempoUS & 0xFF)}},
	}
	chunk, err := encodeTrackChunk(conductor)
	if err != nil {
		return nil, err
	}
	data = append(data, chunk...)

	for i := range o.Tracks {
		track := &o.Tracks[i]
		events := []smfEvent{}
		name := []byte(track.Name)
		nameData := append([]byte{0xFF, 0x03}, appendVLQ(nil, int64(len(name)))...)
		nameData = append(nameData, name...)
		events = append(events, smfEvent{rank: smfRankMeta, data: nameData})
		events = append(events, smfEvent{rank: smfRankMeta, data: []byte{byte(0xC0 | track.Channel&0x0F), byte(track.Program)}})
		for _, note := range track.Notes {
			if note.StartTick > maxVLQ || note.EndTick > maxVLQ {
				return nil, fmt.Errorf("%w: track %q note tick %d exceeds the %d-tick SMF delta range", ErrInvalidInput, track.TrackID, note.StartTick, maxVLQ)
			}
			statusOn := byte(0x90 | track.Channel&0x0F)
			statusOff := byte(0x80 | track.Channel&0x0F)
			events = append(events,
				smfEvent{tick: note.StartTick, rank: smfRankNoteOn, data: []byte{statusOn, byte(note.Pitch), byte(note.Velocity)}},
				smfEvent{tick: note.EndTick, rank: smfRankNoteOff, data: []byte{statusOff, byte(note.Pitch), 0}},
			)
		}
		chunk, err := encodeTrackChunk(events)
		if err != nil {
			return nil, err
		}
		data = append(data, chunk...)
	}
	return data, nil
}

// smfEvent is one track event pinned to an absolute tick. Rank orders
// same-tick events deterministically: metas first, then note-offs (so a note
// ending exactly where another starts never swallows it), then note-ons.
type smfEvent struct {
	tick int64
	rank int
	data []byte
}

const (
	smfRankMeta    = 0
	smfRankNoteOff = 1
	smfRankNoteOn  = 2
)

func encodeTrackChunk(events []smfEvent) ([]byte, error) {
	sorted := append([]smfEvent(nil), events...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].tick != sorted[j].tick {
			return sorted[i].tick < sorted[j].tick
		}
		return sorted[i].rank < sorted[j].rank
	})
	body := make([]byte, 0, 64)
	last := int64(0)
	for _, ev := range sorted {
		delta := ev.tick - last
		if delta < 0 {
			return nil, fmt.Errorf("%w: negative delta %d (internal sort failure)", ErrInvalidInput, delta)
		}
		body = appendVLQ(body, delta)
		body = append(body, ev.data...)
		last = ev.tick
	}
	body = append(body, 0x00, 0xFF, 0x2F, 0x00) // end of track

	chunk := make([]byte, 0, len(body)+8)
	chunk = append(chunk, 'M', 'T', 'r', 'k')
	chunk = binary.BigEndian.AppendUint32(chunk, uint32(len(body)))
	chunk = append(chunk, body...)
	return chunk, nil
}

// appendVLQ encodes v as a Standard MIDI File variable-length quantity.
func appendVLQ(b []byte, v int64) []byte {
	if v < 0 {
		v = 0
	}
	if v > maxVLQ {
		// Callers reject oversized ticks before this point; clamp defensively
		// so encoding can never emit a malformed length.
		v = maxVLQ
	}
	var buf [5]byte
	i := len(buf) - 1
	buf[i] = byte(v & 0x7F)
	for v >>= 7; v > 0; v >>= 7 {
		i--
		buf[i] = byte(v&0x7F) | 0x80
	}
	return append(b, buf[i:]...)
}

func beatsToTicks(beats float64, ppq int) int64 {
	return int64(math.Round(beats * float64(ppq)))
}

// tempoMicrosecondsPerQuarter converts BPM into the three-byte tempo meta
// payload, rejecting values that cannot be encoded faithfully.
func tempoMicrosecondsPerQuarter(bpm float64) (int64, error) {
	if math.IsNaN(bpm) || math.IsInf(bpm, 0) || bpm <= 0 {
		return 0, fmt.Errorf("%w: tempo_bpm %v must be a finite value > 0", ErrInvalidInput, bpm)
	}
	usPerQN := int64(math.Round(60_000_000 / bpm))
	if usPerQN < 1 || usPerQN > 0xFFFFFF {
		return 0, fmt.Errorf("%w: tempo_bpm %v is outside the encodable SMF range", ErrInvalidInput, bpm)
	}
	return usPerQN, nil
}

func isPowerOfTwo(v int) bool {
	return v >= 1 && v&(v-1) == 0
}

func powerOfTwoExponent(v int) (int, error) {
	if !isPowerOfTwo(v) {
		return 0, fmt.Errorf("%w: %d is not a power of two", ErrInvalidInput, v)
	}
	exp := 0
	for x := v; x > 1; x >>= 1 {
		exp++
	}
	return exp, nil
}

// WriteFileAtomic writes data to path via temp-file-then-rename in the target
// directory, so a failure never leaves a half-written export behind (and the
// rename is same-volume atomic on every supported platform). The target
// directory itself must already exist — creating directory trees silently is
// exactly the kind of hidden guess this tool refuses.
func WriteFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".midiexport-*.tmp")
	if err != nil {
		return fmt.Errorf("midiexport: target directory not writable (%s): %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("midiexport: temp write failed: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("midiexport: temp sync failed: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("midiexport: temp close failed: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("midiexport: rename to %s failed: %w", path, err)
	}
	return nil
}
