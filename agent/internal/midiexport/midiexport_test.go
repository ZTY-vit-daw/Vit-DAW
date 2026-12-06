// midiexport_test.go — EXPORT-MULTITRACK-MIDI-1 (card 480) package tests.
//
// Read-back verification uses the repo's existing MIDI parse faces only:
//   - tutorsim.ParseMidi (the material_score face, chat/tutor_sim.go:778)
//     for per-note pitch/start/length/velocity + tempo + division;
//   - genctx.ParseSMF for the time-signature meta ("nn/dd") face.
// No second SMF codec is written here. Runtime state goes to t.TempDir().

package midiexport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/genctx"
	"vit-daw-agent/internal/tutorsim"
)

func twoNoteTrackInput() []TrackInput {
	return []TrackInput{
		{
			TrackID: "T1",
			Name:    "Lead",
			Channel: 0,
			Program: 0,
			Clips: []Clip{
				{
					ClipID:      "C1",
					OffsetBeats: 0,
					Notes: []Note{
						{Pitch: 60, Start: 0, Length: 1, Velocity: 100},
						{Pitch: 64, Start: 1, Length: 0.5, Velocity: 90},
					},
				},
			},
		},
	}
}

func testConductor() Conductor {
	return Conductor{
		TempoBPM:                 120,
		TempoSource:              "music_context.tempo_bpm",
		TimeSignatureNumerator:   3,
		TimeSignatureDenominator: 4,
		TimeSignatureSource:      "music_context.time_signature_numerator/denominator",
	}
}

func TestEncodeFormat1HeaderDeterministicAndReadBack(t *testing.T) {
	out, err := Build(twoNoteTrackInput(), testConductor(), DefaultPPQ)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	data, err := out.Encode()
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	again, err := out.Encode()
	if err != nil {
		t.Fatalf("second Encode() error = %v", err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("same input encoded to different bytes (determinism violated)")
	}

	// format 1 header, ntrks = conductor + 1 track, division = 480.
	if string(data[0:4]) != "MThd" {
		t.Fatalf("header id = %q, want MThd", data[0:4])
	}
	if format := binary.BigEndian.Uint16(data[8:10]); format != 1 {
		t.Fatalf("format = %d, want 1", format)
	}
	if ntrks := binary.BigEndian.Uint16(data[10:12]); ntrks != 2 {
		t.Fatalf("ntrks = %d, want 2", ntrks)
	}
	if division := binary.BigEndian.Uint16(data[12:14]); division != DefaultPPQ {
		t.Fatalf("division = %d, want %d", division, DefaultPPQ)
	}

	// tutorsim.ParseMidi (existing repo parse face): notes + tempo + division.
	doc, err := tutorsim.ParseMidi(data)
	if err != nil {
		t.Fatalf("tutorsim.ParseMidi() error = %v", err)
	}
	if doc.Summary.Division != DefaultPPQ {
		t.Fatalf("read-back division = %d, want %d", doc.Summary.Division, DefaultPPQ)
	}
	if diff := doc.Summary.TempoBPM - 120; diff < -1e-6 || diff > 1e-6 {
		t.Fatalf("read-back tempo = %v, want 120", doc.Summary.TempoBPM)
	}
	if len(doc.Notes) != 2 {
		t.Fatalf("read-back note count = %d, want 2", len(doc.Notes))
	}
	want := []tutorsim.MidiNote{
		{Pitch: 60, Start: 0, Length: 1, Velocity: 100},
		{Pitch: 64, Start: 1, Length: 0.5, Velocity: 90},
	}
	for i, note := range doc.Notes {
		if note.Pitch != want[i].Pitch || note.Velocity != want[i].Velocity ||
			note.Start != want[i].Start || note.Length != want[i].Length {
			t.Fatalf("read-back notes[%d] = %+v, want %+v", i, note, want[i])
		}
	}

	// genctx.ParseSMF (existing repo parse face): time signature meta face.
	smf, err := genctx.ParseSMF(data)
	if err != nil {
		t.Fatalf("genctx.ParseSMF() error = %v", err)
	}
	if smf.TimeSignature != "3/4" {
		t.Fatalf("read-back time signature = %q, want 3/4", smf.TimeSignature)
	}
	if smf.TicksPerQuarter != DefaultPPQ {
		t.Fatalf("read-back ticks per quarter = %d, want %d", smf.TicksPerQuarter, DefaultPPQ)
	}
	if !smf.HasTempoMeta || smf.TempoUSPerQN != 500000 {
		t.Fatalf("read-back tempo meta = %v/%d, want true/500000", smf.HasTempoMeta, smf.TempoUSPerQN)
	}
}

func TestBuildMergesClipsWithOffsets(t *testing.T) {
	input := []TrackInput{
		{
			TrackID: "T2",
			Name:    "Bass",
			Clips: []Clip{
				{
					ClipID:      "CA",
					OffsetBeats: 0,
					Notes:       []Note{{Pitch: 36, Start: 0, Length: 1, Velocity: 80}},
				},
				{
					// 2 s at 120 BPM = 4 beats.
					ClipID:      "CB",
					OffsetBeats: 4,
					Notes:       []Note{{Pitch: 43, Start: 0.5, Length: 1.5, Velocity: 110}},
				},
			},
		},
	}
	out, err := Build(input, testConductor(), DefaultPPQ)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(out.Tracks) != 1 || out.Tracks[0].ClipCount != 2 {
		t.Fatalf("merged track = %+v, want 1 track with 2 clips", out.Tracks)
	}
	data, err := out.Encode()
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	doc, err := tutorsim.ParseMidi(data)
	if err != nil {
		t.Fatalf("tutorsim.ParseMidi() error = %v", err)
	}
	if len(doc.Notes) != 2 {
		t.Fatalf("read-back note count = %d, want 2", len(doc.Notes))
	}
	if doc.Notes[0].Start != 0 || doc.Notes[0].Pitch != 36 {
		t.Fatalf("first note = %+v, want pitch 36 at beat 0", doc.Notes[0])
	}
	if doc.Notes[1].Start != 4.5 || doc.Notes[1].Length != 1.5 {
		t.Fatalf("second note = %+v, want start 4.5 length 1.5 (clip offset folded in)", doc.Notes[1])
	}
}

func TestBuildFailClosed(t *testing.T) {
	cases := []struct {
		name   string
		inputs []TrackInput
		cond   Conductor
		ppq    int
	}{
		{"ppq zero", twoNoteTrackInput(), testConductor(), 0},
		{"ppq over 15-bit", twoNoteTrackInput(), testConductor(), 40000},
		{"tempo zero", twoNoteTrackInput(), Conductor{TempoBPM: 0, TimeSignatureNumerator: 4, TimeSignatureDenominator: 4}, DefaultPPQ},
		{"timesig denominator not power of two", twoNoteTrackInput(), Conductor{TempoBPM: 120, TimeSignatureNumerator: 4, TimeSignatureDenominator: 3}, DefaultPPQ},
		{"track without clips", []TrackInput{{TrackID: "T1", Clips: nil}}, testConductor(), DefaultPPQ},
		{
			"track without notes",
			[]TrackInput{{TrackID: "T1", Clips: []Clip{{ClipID: "C1", Notes: nil}}}},
			testConductor(), DefaultPPQ,
		},
		{
			"negative absolute position",
			[]TrackInput{{TrackID: "T1", Clips: []Clip{{ClipID: "C1", OffsetBeats: -2, Notes: []Note{{Pitch: 60, Start: 0, Length: 1, Velocity: 100}}}}}},
			testConductor(), DefaultPPQ,
		},
		{
			"pitch out of range",
			[]TrackInput{{TrackID: "T1", Clips: []Clip{{ClipID: "C1", Notes: []Note{{Pitch: 128, Start: 0, Length: 1, Velocity: 100}}}}}},
			testConductor(), DefaultPPQ,
		},
		{
			"velocity zero",
			[]TrackInput{{TrackID: "T1", Clips: []Clip{{ClipID: "C1", Notes: []Note{{Pitch: 60, Start: 0, Length: 1, Velocity: 0}}}}}},
			testConductor(), DefaultPPQ,
		},
		{
			"note rounds to zero ticks",
			[]TrackInput{{TrackID: "T1", Clips: []Clip{{ClipID: "C1", Notes: []Note{{Pitch: 60, Start: 0, Length: 0.0005, Velocity: 100}}}}}},
			testConductor(), DefaultPPQ,
		},
	}
	for _, tc := range cases {
		_, err := Build(tc.inputs, tc.cond, tc.ppq)
		if err == nil {
			t.Fatalf("%s: Build() succeeded, want ErrInvalidInput", tc.name)
		}
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("%s: error = %v, want ErrInvalidInput wrap", tc.name, err)
		}
	}
}

func TestWriteFileAtomicSuccessLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "export.mid")
	data := []byte("MThd fake payload")
	if err := WriteFileAtomic(path, data); err != nil {
		t.Fatalf("WriteFileAtomic() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("written content mismatch")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".midiexport-") {
			t.Fatalf("temp file left behind: %s", entry.Name())
		}
	}
}

func TestWriteFileAtomicOverwriteReplacesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "export.mid")
	if err := WriteFileAtomic(path, []byte("old")); err != nil {
		t.Fatalf("first WriteFileAtomic() error = %v", err)
	}
	if err := WriteFileAtomic(path, []byte("new-bytes")); err != nil {
		t.Fatalf("overwrite WriteFileAtomic() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != "new-bytes" {
		t.Fatalf("content = %q, want new-bytes", got)
	}
}

func TestWriteFileAtomicFailureLeavesNoHalfFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing-dir", "export.mid")
	err := WriteFileAtomic(path, []byte("payload"))
	if err == nil {
		t.Fatal("WriteFileAtomic() into a missing directory succeeded, want error")
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("half-written file exists at %s (stat err=%v)", path, statErr)
	}
}
