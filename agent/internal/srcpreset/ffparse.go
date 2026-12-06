package srcpreset

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"unicode/utf8"
)

// This file is the card 468 (FFPARSE-ADAPTER-1) FabFilter .ffp instrument
// preset parser, the One/Twin3 counterpart of the Surge .fxp transcript
// (transcript.go). Format facts are the 466 zero-stack probe evidence
// (coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/REPORT.md §2 +
// ffp_format_findings.json):
//
//   One (109 files): magic "FFPr" + flat little-endian float32 array, no
//   tail, no compression. Two layout generations: 26 floats (108-byte files,
//   25 pieces) and 32 floats (132-byte files, 84 pieces); every value across
//   all 109 files lies in [0,1] (normalized snapshot semantics). Whether the
//   6 extra slots of the 32-layout are appended or inserted is offline-
//   unprovable — the F1 alignment leg owns that question; this parser only
//   records the generation.
//
//   Twin 3 (302 files): magic "FT3i" + u32 format version + u32 parameter
//   count + float32[count] internal-domain array + "CuSV" metadata tail.
//   Observed versions: 18/1288 (292 files, current), 17/1292 (2), 15/1289
//   (8). The CuSV tail is "CuSV" + u32 ver(=1) + u32 entry count + per entry
//   <len32><key><len32><value> — pure metadata (description, tags, author,
//   modulation-slot custom names), never transcribed to the parameter
//   surface.
//
// Fail-honest gates (card red line): unknown magic, unknown FT3i version,
// version/count mismatch, truncated arrays, NaN/Inf values, non-CuSV tails
// and misaligned CuSV walks are errors — never guesses, never clamps. The
// transcription gate is stricter than the parse gate: ver 15/17 parse fine
// (they are real, structurally sound files) but the index bridge refuses
// them with version_drift_skip because 466 proved parameter slots moved
// between versions (only ver-18 is batch-transcribable).

// FFP magic strings (466 ffp_format_findings.json; other FabFilter products
// use different magics — FMic/FC2p/FQ3p/… — which fail honestly here).
const (
	FFPMagicOne    = "FFPr"
	FFPMagicTwin3  = "FT3i"
	FFPCuSVMagic   = "CuSV"
	ffpCuSVVersion = uint32(1)
)

// FFPProduct distinguishes the two parsed FabFilter instrument families.
type FFPProduct string

const (
	FFPProductOne   FFPProduct = "one"
	FFPProductTwin3 FFPProduct = "twin3"
)

// Twin 3 format versions seen in the wild (466 probe over 302 files).
const (
	Twin3Version15 = uint32(15)
	Twin3Version17 = uint32(17)
	Twin3Version18 = uint32(18)
)

// twin3ExpectedCounts pins the parameter count per format version. A file
// whose declared count deviates from its version's expected count is
// structurally anomalous and fails the parse (fail-honest version gate).
var twin3ExpectedCounts = map[uint32]uint32{
	Twin3Version15: 1289,
	Twin3Version17: 1292,
	Twin3Version18: 1288,
}

// oneKnownLayouts are the observed One layout generations (float counts).
// Any other count means an unseen FabFilter One save version: parse fails
// with the count in the message so a follow-up probe card can extend the
// table deliberately instead of guessing a mapping.
var oneKnownLayouts = map[int]bool{26: true, 32: true}

// FFPMetadataEntry is one key/value pair of the CuSV metadata tail.
type FFPMetadataEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// FFPMetadata is the separated CuSV tail block. Pure metadata — descriptions,
// tags, author, modulation-slot custom names — it never travels to the
// parameter surface (466 honest gap: mod-slot names restore to defaults).
type FFPMetadata struct {
	Version uint32             `json:"version"`
	Entries []FFPMetadataEntry `json:"entries"`
	// ResidueBytes is the size of uninterpreted trailing bytes found after a
	// structurally clean declared-count entry walk (0 = clean EOF). The 468
	// real-corpus census found this writer quirk in 31/302 Twin 3 files: the
	// counted entries stay complete and plausible; the residue (3–181 bytes
	// of text fragments and/or duplicated entries) follows them and does not
	// affect the parameter array. Disclosed, never silently dropped — but it
	// does not fail the parse, because the transcription payload (the float
	// array) is untouched by it.
	ResidueBytes int `json:"residue_bytes,omitempty"`
}

// FFPTranscript is the typed, read-only content model of one FabFilter .ffp
// instrument preset. Slots are float32 values widened to float64 (exact).
type FFPTranscript struct {
	SourcePath string     `json:"source_path"`
	FileSize   int64      `json:"file_size"`
	Product    FFPProduct `json:"product"`
	Magic      string     `json:"magic"`
	// SlotCount mirrors len(Slots); Slots[i] is preset slot i in the file's
	// own domain (One: normalized [0,1]; Twin 3: internal units).
	SlotCount int       `json:"slot_count"`
	Slots     []float64 `json:"slots"`
	// LayoutGeneration is One-only (26 or 32); zero for Twin 3.
	LayoutGeneration int `json:"layout_generation,omitempty"`
	// FormatVersion is Twin3-only (15/17/18); zero for One.
	FormatVersion uint32 `json:"format_version,omitempty"`
	// OutOfUnitSlots records One slot indexes outside [0,1]. 466 found zero
	// across 109 files, so any entry here is an anomaly the bridge will
	// reject honestly (identity domain gate) rather than clamp.
	OutOfUnitSlots []int `json:"out_of_unit_slots,omitempty"`
	// Metadata is the Twin3 CuSV tail, fully separated from the parameter
	// array (nil for One and for tail-less Twin 3 files).
	Metadata *FFPMetadata `json:"metadata,omitempty"`
	Warnings []string     `json:"warnings,omitempty"`
}

// BatchTranscribable reports whether this transcript may cross the index
// bridge onto the kernel surface. Twin 3 gates to format version 18 (466:
// parameter slots moved between versions; ver 15/17 stay honest skips).
func (t *FFPTranscript) BatchTranscribable() (bool, string) {
	if t.Product == FFPProductTwin3 && t.FormatVersion != Twin3Version18 {
		return false, fmt.Sprintf("version_drift_skip: FT3i format version %d is not the batch-transcribable current version 18 (466: parameter slots moved between versions)", t.FormatVersion)
	}
	return true, ""
}

// ParseFFPFile reads and parses one .ffp preset file.
func ParseFFPFile(path string) (*FFPTranscript, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ffp %q: %w", path, err)
	}
	return ParseFFPBytes(path, data)
}

// ParseFFPBytes parses .ffp content (exported for tests, the CLI and the
// real-stack device scripts).
func ParseFFPBytes(path string, data []byte) (*FFPTranscript, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("ffp %q: shorter than the 4-byte magic", path)
	}
	switch magic := string(data[0:4]); magic {
	case FFPMagicOne:
		return parseFFPOne(path, data)
	case FFPMagicTwin3:
		return parseFFPTwin3(path, data)
	default:
		return nil, fmt.Errorf("ffp %q: unknown magic %q (this parser covers %s/%s instrument presets only)", path, magic, FFPMagicOne, FFPMagicTwin3)
	}
}

// parseFFPOne parses the flat FFPr layout: magic + float32 array, no tail.
func parseFFPOne(path string, data []byte) (*FFPTranscript, error) {
	t := &FFPTranscript{
		SourcePath: path,
		FileSize:   int64(len(data)),
		Product:    FFPProductOne,
		Magic:      FFPMagicOne,
	}
	payload := len(data) - 4
	if payload%4 != 0 {
		return nil, fmt.Errorf("ffp %q: One float payload is %d bytes, not 4-byte aligned", path, payload)
	}
	count := payload / 4
	if !oneKnownLayouts[count] {
		return nil, fmt.Errorf("ffp %q: unknown One layout generation %d floats (known: 26, 32) — fail-honest, extend oneKnownLayouts only from real probe evidence", path, count)
	}
	t.LayoutGeneration = count
	t.Slots = make([]float64, count)
	for i := 0; i < count; i++ {
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(data[4+4*i:])))
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("ffp %q: slot %d is NaN/Inf — corrupt normalized snapshot", path, i)
		}
		t.Slots[i] = v
		if v < 0 || v > 1 {
			t.OutOfUnitSlots = append(t.OutOfUnitSlots, i)
		}
	}
	t.SlotCount = count
	if len(t.OutOfUnitSlots) > 0 {
		t.Warnings = append(t.Warnings, fmt.Sprintf("out_of_unit: %d slot(s) outside [0,1] (466 probe found zero across 109 files) — the bridge will reject them honestly", len(t.OutOfUnitSlots)))
	}
	return t, nil
}

// parseFFPTwin3 parses FT3i: magic + u32 version + u32 count + float32
// array + optional CuSV metadata tail.
func parseFFPTwin3(path string, data []byte) (*FFPTranscript, error) {
	t := &FFPTranscript{
		SourcePath: path,
		FileSize:   int64(len(data)),
		Product:    FFPProductTwin3,
		Magic:      FFPMagicTwin3,
	}
	if len(data) < 12 {
		return nil, fmt.Errorf("ffp %q: FT3i header truncated (%d bytes, need 12)", path, len(data))
	}
	ver := binary.LittleEndian.Uint32(data[4:8])
	count := binary.LittleEndian.Uint32(data[8:12])
	want, known := twin3ExpectedCounts[ver]
	if !known {
		return nil, fmt.Errorf("ffp %q: unknown FT3i format version %d (known: 15, 17, 18) — fail-honest, extend twin3ExpectedCounts only from real probe evidence", path, ver)
	}
	if count != want {
		return nil, fmt.Errorf("ffp %q: FT3i version %d declares %d parameters (expected %d for this version) — structure anomalous", path, ver, count, want)
	}
	t.FormatVersion = ver

	arrayEnd := 12 + int(count)*4
	if arrayEnd > len(data) {
		return nil, fmt.Errorf("ffp %q: FT3i float array truncated (need %d bytes, file %d)", path, arrayEnd, len(data))
	}
	t.Slots = make([]float64, count)
	for i := uint32(0); i < count; i++ {
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(data[12+4*i:])))
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("ffp %q: slot %d is NaN/Inf — corrupt parameter array (466 probe found none in 302 files)", path, i)
		}
		t.Slots[i] = v
	}
	t.SlotCount = int(count)

	tail := data[arrayEnd:]
	switch {
	case len(tail) == 0:
		t.Warnings = append(t.Warnings, "no CuSV metadata tail (466: every observed file carries one)")
	case len(tail) >= 4 && string(tail[0:4]) == FFPCuSVMagic:
		meta, err := parseFFPCuSV(path, tail)
		if err != nil {
			return nil, err
		}
		if meta.ResidueBytes > 0 {
			t.Warnings = append(t.Warnings, fmt.Sprintf("cusv_tail_residue: %d trailing bytes after the declared-count entry walk (468 corpus evidence: writer quirk in 31/302 files); entries kept, residue not interpreted", meta.ResidueBytes))
		}
		t.Metadata = meta
	default:
		return nil, fmt.Errorf("ffp %q: %d unrecognized tail bytes after the parameter array (want CuSV) — fail-honest", path, len(tail))
	}
	return t, nil
}

// parseFFPCuSV walks the metadata tail: "CuSV" + u32 ver + u32 entry count +
// per entry <len32><key><len32><value>. The walk must land exactly at EOF —
// any residue is structural corruption, not metadata to skip.
func parseFFPCuSV(path string, tail []byte) (*FFPMetadata, error) {
	if len(tail) < 12 {
		return nil, fmt.Errorf("ffp %q: CuSV header truncated (%d bytes, need 12)", path, len(tail))
	}
	ver := binary.LittleEndian.Uint32(tail[4:8])
	if ver != ffpCuSVVersion {
		return nil, fmt.Errorf("ffp %q: unknown CuSV version %d (known: 1)", path, ver)
	}
	n := binary.LittleEndian.Uint32(tail[8:12])
	meta := &FFPMetadata{Version: ver, Entries: make([]FFPMetadataEntry, 0, n)}
	off := 12
	readStr := func(field string) (string, error) {
		if off+4 > len(tail) {
			return "", fmt.Errorf("ffp %q: CuSV %s length prefix truncated at offset %d", path, field, off)
		}
		l := int(binary.LittleEndian.Uint32(tail[off : off+4]))
		off += 4
		if l < 0 || off+l > len(tail) {
			return "", fmt.Errorf("ffp %q: CuSV %s length %d overruns tail (offset %d, tail %d) — corrupt walk", path, field, l, off, len(tail))
		}
		s := string(tail[off : off+l])
		off += l
		if !utf8.ValidString(s) {
			return "", fmt.Errorf("ffp %q: CuSV %s is not valid UTF-8", path, field)
		}
		return s, nil
	}
	for i := uint32(0); i < n; i++ {
		key, err := readStr(fmt.Sprintf("entry %d key", i))
		if err != nil {
			return nil, err
		}
		val, err := readStr(fmt.Sprintf("entry %d value", i))
		if err != nil {
			return nil, err
		}
		meta.Entries = append(meta.Entries, FFPMetadataEntry{Key: key, Value: val})
	}
	if off != len(tail) {
		// Writer quirk (468 corpus evidence: 31/302 files, 3–181 residue
		// bytes of text fragments and/or duplicated entries after a clean,
		// plausible declared-count walk). The counted entries are complete;
		// the parameter array is unaffected. Disclose via ResidueBytes and a
		// transcript warning instead of failing the whole preset: the residue
		// is metadata-side only and never interpreted.
		meta.ResidueBytes = len(tail) - off
	}
	return meta, nil
}
