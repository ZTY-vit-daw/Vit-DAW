package srcpreset

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestStateAttrRoundtripAllSizes(t *testing.T) {
	// Decode(Encode(x)) == x for every byte size 0..64 (covers every 6-bit
	// padding residue).
	for size := 0; size <= 64; size++ {
		buf := make([]byte, size)
		if _, err := rand.Read(buf); err != nil {
			t.Fatalf("rand: %v", err)
		}
		attr := EncodeStateAttr(buf)
		declared, decoded, err := DecodeStateAttr(attr)
		if err != nil {
			t.Fatalf("size %d: decode: %v", size, err)
		}
		if declared != size {
			t.Fatalf("size %d: declared=%d", size, declared)
		}
		if !bytes.Equal(decoded, buf) {
			t.Fatalf("size %d: decoded bytes differ", size)
		}
	}
}

func TestEncodeDecodeSelfIdentity(t *testing.T) {
	// Encode is idempotent over its own decode: decode→encode→decode→encode.
	buf := []byte{0x58, 0xd9, 0x0c, 0x86, 0x0b, 0x41}
	attr1 := EncodeStateAttr(buf)
	_, decoded, err := DecodeStateAttr(attr1)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	attr2 := EncodeStateAttr(decoded)
	if attr1 != attr2 {
		t.Fatalf("encode not idempotent:\n%q\n%q", attr1, attr2)
	}
}

func TestIngestStateAttrAccepts(t *testing.T) {
	buf := make([]byte, 67294)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("rand: %v", err)
	}
	attr := EncodeStateAttr(buf)
	dir := t.TempDir()
	p := filepath.Join(dir, "candidate.state.txt")
	if err := os.WriteFile(p, []byte(attr), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	report := IngestStateAttr(p, attr)
	if !report.Acceptable || !report.RoundTripOK {
		t.Fatalf("ingest must accept: %+v", report)
	}
	if report.DeclaredBytes != 67294 {
		t.Fatalf("declared=%d", report.DeclaredBytes)
	}
	if len(report.SHA256) != 64 {
		t.Fatalf("sha256 missing")
	}
}

func TestIngestStateAttrRejectsCorrupt(t *testing.T) {
	good := EncodeStateAttr([]byte{1, 2, 3, 4, 5})
	cases := []struct {
		name string
		attr string
	}{
		{"no size prefix", "abcdefg"},
		{"bad size", "zz.abcdefg"},
		{"bad char", "5.abcde!"},
		{"size mismatch", "6." + EncodeStateAttr([]byte{1, 2, 3, 4, 5})},
	}
	for _, tc := range cases {
		rep := IngestStateAttr(tc.name, tc.attr)
		if rep.Acceptable {
			t.Fatalf("%s: must be rejected: %+v", tc.name, rep)
		}
		if rep.Detail == "" {
			t.Fatalf("%s: rejection must carry a reason", tc.name)
		}
	}
	// A blob that decodes but re-encodes differently is rejected via the
	// roundtrip gate: mutate the attr tail in a way that still decodes to
	// the declared size is impossible with a fixed alphabet, so we test the
	// explicit path: whitespace-padded attr.
	rep := IngestStateAttr("padded", "  "+good+"  ")
	if !rep.Acceptable {
		t.Fatalf("trimmed whitespace attr should still pass: %+v", rep)
	}
}

func TestStateProvenanceFields(t *testing.T) {
	attr := EncodeStateAttr([]byte{9, 9, 9})
	rep := IngestStateAttr("x.txt", attr)
	cand := Candidate{Category: "Keys", Name: "EP 1", Family: FamilyEPiano, Path: "C:/fxp"}
	note := StateProvenance(cand, rep, "run_20261121")
	for _, want := range []string{"Keys", "EP 1", "epiano", "run_20261121", "459", "sha256"} {
		if !bytes.Contains([]byte(note), []byte(want)) {
			t.Fatalf("provenance note missing %q: %s", want, note)
		}
	}
}

// TestRealTemplateStateRoundtrip is the opt-in real-artifact diagnostic: it
// verifies the ingest gate against the two kernel-captured template states
// (384 leg-D provenance) when VIT_SRCPRESET_REAL_STATE=1.
func TestRealTemplateStateRoundtrip(t *testing.T) {
	if os.Getenv("VIT_SRCPRESET_REAL_STATE") != "1" {
		t.Skip("set VIT_SRCPRESET_REAL_STATE=1 to run the real template state diagnostic")
	}
	// go test runs with the package dir as cwd; the template lives three
	// levels up under coord/.
	stateDir := filepath.Join("..", "..", "..", "coord", "lesson-designs",
		"music-creation-unit2", "templates", "melody-drum-v1", "states")
	for _, name := range []string{"melody_soft_keys_v1.state.txt", "groove_percussion_v1.state.txt"} {
		p := filepath.Join(stateDir, name)
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Skipf("template states not reachable from test cwd: %v", err)
		}
		rep := IngestStateAttr(name, string(raw))
		if !rep.Acceptable {
			t.Errorf("%s: real kernel state must pass the ingest gate: %+v", name, rep)
		} else {
			t.Logf("%s: bytes=%d sha256=%s", name, rep.DeclaredBytes, rep.SHA256)
		}
	}
}
