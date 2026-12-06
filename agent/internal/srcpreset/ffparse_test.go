package srcpreset

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- synthetic fixture builders (hermetic; no vendor bytes committed) -------

func putStr(buf []byte, s string) []byte {
	var l [4]byte
	binary.LittleEndian.PutUint32(l[:], uint32(len(s)))
	buf = append(buf, l[:]...)
	return append(buf, s...)
}

func buildFFPOne(vals []float32) []byte {
	out := []byte(FFPMagicOne)
	for _, v := range vals {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
		out = append(out, b[:]...)
	}
	return out
}

// buildFFPTwin3 assembles an FT3i file: ver/count + float32 array + optional
// CuSV tail (entries as key/value pairs; tailMode "" | "cusv" | "residue" |
// "alien" | "badver" | "badutf8" | "shortlen").
func buildFFPTwin3(ver, count uint32, vals []float32, tailMode string, entries [][2]string) []byte {
	out := make([]byte, 0, 12+len(vals)*4+64)
	out = append(out, FFPMagicTwin3...)
	var hdr [8]byte // magic(4) + ver(4) + count(4) = 12-byte file head total
	binary.LittleEndian.PutUint32(hdr[0:4], ver)
	binary.LittleEndian.PutUint32(hdr[4:8], count)
	out = append(out, hdr[:]...)
	for _, v := range vals {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
		out = append(out, b[:]...)
	}
	// appendCuSVHeader writes magic(4) + ver(4) + count(4).
	appendCuSVHeader := func(ver, count uint32) {
		out = append(out, FFPCuSVMagic...)
		var hv [8]byte
		binary.LittleEndian.PutUint32(hv[0:4], ver)
		binary.LittleEndian.PutUint32(hv[4:8], count)
		out = append(out, hv[:]...)
	}
	switch tailMode {
	case "":
		return out
	case "cusv":
		appendCuSVHeader(1, uint32(len(entries)))
	case "residue":
		// well-formed header (ver=1, 0 entries) + one residue byte
		appendCuSVHeader(1, 0)
		return append(out, 0xAB)
	case "alien":
		return append(out, []byte("JUNKJUNKJUNK")...)
	case "badver":
		appendCuSVHeader(2, 0)
		return out
	case "badutf8", "shortlen":
		appendCuSVHeader(1, 1)
		if tailMode == "shortlen" {
			// length prefix claims 100 bytes but the tail ends here
			var l [4]byte
			binary.LittleEndian.PutUint32(l[:], 100)
			return append(out, l[:]...)
		}
		return append(out, []byte{4, 0, 0, 0, 0xFF, 0xFE, 0x00, 0x00, 1, 0, 0, 0, 'x'}...)
	}
	for _, kv := range entries {
		out = putStr(out, kv[0])
		out = putStr(out, kv[1])
	}
	return out
}

// ------------------------------- One ---------------------------------------

func TestFFPOneParsesBothLayoutGenerations(t *testing.T) {
	// 26-float generation (466: Pink Noise layout), values kept in [0,1].
	vals26 := make([]float32, 26)
	vals26[0], vals26[1], vals26[25] = 0, 0.6666667, 0.8
	tr, err := ParseFFPBytes("pink.ffp", buildFFPOne(vals26))
	if err != nil {
		t.Fatalf("26-float One layout: %v", err)
	}
	if tr.Product != FFPProductOne || tr.Magic != FFPMagicOne || tr.SlotCount != 26 || tr.LayoutGeneration != 26 {
		t.Fatalf("26-float transcript = %+v", tr)
	}
	// float32 widening: compare widened values against the widened constants.
	if len(tr.Slots) != 26 ||
		math.Abs(tr.Slots[1]-float64(float32(0.6666667))) > 1e-12 ||
		math.Abs(tr.Slots[25]-float64(float32(0.8))) > 1e-12 {
		t.Fatalf("slot values drifted: %v", tr.Slots)
	}
	if len(tr.OutOfUnitSlots) != 0 || len(tr.Warnings) != 0 {
		t.Fatalf("in-unit file must be clean: %v %v", tr.OutOfUnitSlots, tr.Warnings)
	}

	// 32-float generation (466: Square Magic layout, includes the denormal
	// 1.4e-45 observed in the real sample — widening must preserve it).
	vals32 := make([]float32, 32)
	vals32[0] = math.Float32frombits(1)
	tr32, err := ParseFFPBytes("magic.ffp", buildFFPOne(vals32))
	if err != nil {
		t.Fatalf("32-float One layout: %v", err)
	}
	if tr32.SlotCount != 32 || tr32.LayoutGeneration != 32 {
		t.Fatalf("32-float transcript = %+v", tr32)
	}
	if tr32.Slots[0] <= 0 || tr32.Slots[0] > 1e-38 {
		t.Fatalf("denormal widening lost: %v", tr32.Slots[0])
	}
}

func TestFFPOneFailHonestGates(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"too short", []byte("FFP"), "shorter than the 4-byte magic"},
		{"unknown magic", []byte("FMic\x01\x02"), "unknown magic"},
		{"unaligned payload", append([]byte(FFPMagicOne), []byte{1, 2, 3, 4, 5}...), "not 4-byte aligned"},
		{"unknown layout 30", buildFFPOne(make([]float32, 30)), "unknown One layout generation 30"},
		{"unknown layout 35", buildFFPOne(make([]float32, 35)), "unknown One layout generation 35"},
		{"NaN slot", buildFFPOne(withF32Bad(make([]float32, 26), 5, math.NaN())), "slot 5 is NaN/Inf"},
		{"Inf slot", buildFFPOne(withF32Bad(make([]float32, 26), 0, math.Inf(1))), "slot 0 is NaN/Inf"},
	}
	for _, c := range cases {
		_, err := ParseFFPBytes("bad.ffp", c.data)
		if err == nil {
			t.Fatalf("%s: expected error, got none", c.name)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: error %q must mention %q", c.name, err.Error(), c.want)
		}
	}
}

func TestFFPOneOutOfUnitFlaggedNotClamped(t *testing.T) {
	// Out-of-unit is an anomaly (466 found zero in 109 files): the parse
	// records it, the bridge will reject the slot honestly — never clamp.
	vals := make([]float32, 26)
	vals[7], vals[9] = 1.25, -0.1
	tr, err := ParseFFPBytes("odd.ffp", buildFFPOne(vals))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(tr.OutOfUnitSlots) != 2 || tr.OutOfUnitSlots[0] != 7 || tr.OutOfUnitSlots[1] != 9 {
		t.Fatalf("out-of-unit slots = %v", tr.OutOfUnitSlots)
	}
	if len(tr.Warnings) == 0 {
		t.Fatal("out-of-unit must warn")
	}
}

func withF32Bad(vals []float32, i int, v float64) []float32 {
	vals[i] = float32(v)
	return vals
}

// ------------------------------- Twin 3 ------------------------------------

func TestFFPTwin3ParsesAllThreeVersionsAndSeparatesCuSV(t *testing.T) {
	entries := [][2]string{
		{"DESCRIPTION", "Test patch"},
		{"X: Cutoff Y: Resonance", "xy"},
	}
	// ver 18 / 1288 (current batch-transcribable)
	tr := parseTwin3Must(t, buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "cusv", entries))
	if tr.SlotCount != 1288 || tr.FormatVersion != 18 || tr.LayoutGeneration != 0 {
		t.Fatalf("ver18 transcript = %+v", tr)
	}
	if tr.Metadata == nil || tr.Metadata.Version != 1 || len(tr.Metadata.Entries) != 2 {
		t.Fatalf("CuSV separation failed: %+v", tr.Metadata)
	}
	if tr.Metadata.Entries[0].Key != "DESCRIPTION" || tr.Metadata.Entries[0].Value != "Test patch" {
		t.Fatalf("CuSV entry = %+v", tr.Metadata.Entries[0])
	}
	if ok, why := tr.BatchTranscribable(); !ok {
		t.Fatalf("ver18 must be batch-transcribable: %s", why)
	}
	// ver 17 / 1292 and ver 15 / 1289 parse (real historical files) but the
	// transcription gate honestly refuses them.
	for _, c := range []struct {
		ver, count uint32
	}{
		{17, 1292},
		{15, 1289},
	} {
		trOld := parseTwin3Must(t, buildFFPTwin3(c.ver, c.count, makeTwin3Vals(int(c.count), c.ver), "cusv", nil))
		if trOld.SlotCount != int(c.count) || trOld.FormatVersion != c.ver {
			t.Fatalf("ver%d transcript = %+v", c.ver, trOld)
		}
		if ok, why := trOld.BatchTranscribable(); ok || !strings.Contains(why, "version_drift_skip") {
			t.Fatalf("ver%d must be gated: ok=%v why=%q", c.ver, ok, why)
		}
	}
}

func makeTwin3Vals(n int, ver uint32) []float32 {
	vals := make([]float32, n)
	for i := range vals {
		vals[i] = float32(i%13) * 0.125
	}
	return vals
}

func parseTwin3Must(t *testing.T, data []byte) *FFPTranscript {
	t.Helper()
	tr, err := ParseFFPBytes("t3.ffp", data)
	if err != nil {
		t.Fatalf("twin3 parse: %v", err)
	}
	return tr
}

func TestFFPTwin3FailHonestGates(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"header truncated", []byte(FFPMagicTwin3), "FT3i header truncated"},
		{"unknown version 19", buildFFPTwin3(19, 1288, makeTwin3Vals(1288, 19), "cusv", nil), "unknown FT3i format version 19"},
		{"unknown version 16", buildFFPTwin3(16, 1288, makeTwin3Vals(1288, 16), "cusv", nil), "unknown FT3i format version 16"},
		{"count mismatch ver18", buildFFPTwin3(18, 1289, makeTwin3Vals(1289, 18), "cusv", nil), "declares 1289 parameters (expected 1288"},
		{"count mismatch ver15", buildFFPTwin3(15, 1288, makeTwin3Vals(1288, 15), "cusv", nil), "declares 1288 parameters (expected 1289"},
		{"array truncated", buildFFPTwin3(18, 1288, makeTwin3Vals(100, 18), "", nil), "float array truncated"},
		{"alien tail", buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "alien", nil), "unrecognized tail bytes"},
		{"NaN slot", buildFFPTwin3(18, 1288, withNaN(makeTwin3Vals(1288, 18), 700), "cusv", nil), "slot 700 is NaN/Inf"},
		{"CuSV unknown version", buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "badver", nil), "unknown CuSV version 2"},
		{"CuSV length overrun", buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "shortlen", nil), "overruns tail"},
		{"CuSV invalid UTF-8", buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "badutf8", nil), "not valid UTF-8"},
	}
	for _, c := range cases {
		_, err := ParseFFPBytes("bad.ffp", c.data)
		if err == nil {
			t.Fatalf("%s: expected error, got none", c.name)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: error %q must mention %q", c.name, err.Error(), c.want)
		}
	}
}

func withNaN(vals []float32, i int) []float32 {
	vals[i] = float32(math.NaN())
	return vals
}

func TestFFPTwin3CuSVResidueDisclosed(t *testing.T) {
	// 468 corpus evidence: 31/302 real files carry loose trailing bytes after
	// a clean declared-count walk (writer quirk). The entries stay complete
	// and the parameter array is unaffected, so the parse discloses the
	// residue (warning + ResidueBytes) instead of failing the preset.
	data := buildFFPTwin3(18, 1288, makeTwin3Vals(1288, 18), "cusv", [][2]string{{"A", "b"}})
	data = append(data, 0xAA) // one residue byte after a well-formed walk
	tr, err := ParseFFPBytes("residue.ffp", data)
	if err != nil {
		t.Fatalf("residue must not fail the parse: %v", err)
	}
	if tr.Metadata == nil || tr.Metadata.ResidueBytes != 1 {
		t.Fatalf("ResidueBytes must be disclosed: %+v", tr.Metadata)
	}
	if len(tr.Warnings) == 0 || !strings.Contains(tr.Warnings[0], "cusv_tail_residue") {
		t.Fatalf("residue must warn: %v", tr.Warnings)
	}
}

// --------------------- real-disk golden census (env-gated) ------------------

// TestFFPRealDiskGoldenCensus is the card 468 golden-sample leg: it re-parses
// the full 466 corpus (One 109 + Twin 3 302 real .ffp files) through the Go
// parser and reconciles the census against the 466 probe results. It is
// read-only over the user's preset directory (no writes anywhere) and skips
// unless VIT_FFPARSE_REAL_SMOKE=1 so the default suite stays hermetic.
func TestFFPRealDiskGoldenCensus(t *testing.T) {
	if os.Getenv("VIT_FFPARSE_REAL_SMOKE") != "1" {
		t.Skip("set VIT_FFPARSE_REAL_SMOKE=1 to run the real-disk .ffp golden census")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("user home: %v", err)
	}
	presets := filepath.Join(home, "Documents", "FabFilter", "Presets")
	if _, err := os.Stat(presets); err != nil {
		t.Skipf("FabFilter preset dir unavailable: %v", err)
	}

	// --- One: 109 files, layouts {26:25, 32:84}, zero out-of-unit --------
	oneLayouts := map[int]int{}
	oneOutOfUnit := 0
	oneCount := 0
	pinkSeen := false
	err = filepath.WalkDir(filepath.Join(presets, "One"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".ffp") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tr, err := ParseFFPBytes(path, data)
		if err != nil {
			t.Errorf("One %s: %v", path, err)
			return nil
		}
		oneCount++
		oneLayouts[tr.LayoutGeneration]++
		oneOutOfUnit += len(tr.OutOfUnitSlots)
		if strings.HasSuffix(path, filepath.Join("Basic", "Pink Noise.ffp")) {
			pinkSeen = true
			// 466 ffp_format_findings.json semantic anchors (float32-exact).
			want := []float64{0.6666666865348816, 0.3333333432674408, 0.69482421875, 0.800000011920929}
			for i, w := range want {
				idx := []int{1, 5, 23, 25}[i]
				if math.Abs(tr.Slots[idx]-w) > 1e-9 {
					t.Errorf("Pink Noise slot %d = %v, want %v (466 anchor)", idx, tr.Slots[idx], w)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("One walk: %v", err)
	}
	if oneCount != 109 {
		t.Errorf("One corpus = %d files, want 109 (466 census)", oneCount)
	}
	if oneLayouts[26] != 25 || oneLayouts[32] != 84 {
		t.Errorf("One layout histogram = %v, want map[26:25 32:84] (466 census)", oneLayouts)
	}
	if oneOutOfUnit != 0 {
		t.Errorf("One out-of-unit slots = %d, want 0 (466 census)", oneOutOfUnit)
	}
	if !pinkSeen {
		t.Error("Pink Noise.ffp golden anchor not seen — 466 corpus changed?")
	}

	// --- Twin 3: 302 files, versions {18:292, 17:2, 15:8}, CuSV on all ---
	verHist := map[uint32]int{}
	t3Count := 0
	noTail := 0
	residueFiles := 0
	defaultEntries := -1
	var verDriftRefused int
	err = filepath.WalkDir(filepath.Join(presets, "Twin 3"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".ffp") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tr, err := ParseFFPBytes(path, data)
		if err != nil {
			t.Errorf("Twin3 %s: %v", path, err)
			return nil
		}
		t3Count++
		verHist[tr.FormatVersion]++
		if tr.Metadata == nil {
			noTail++
		} else if tr.Metadata.ResidueBytes > 0 {
			residueFiles++
		}
		if strings.HasSuffix(path, "Default Sound.ffp") {
			if tr.Metadata == nil || len(tr.Metadata.Entries) != 19 {
				t.Errorf("Default Sound CuSV entries = %v (want 19 per 466 REPORT §2.2)", tr.Metadata)
			} else {
				defaultEntries = len(tr.Metadata.Entries)
				hasDesc := false
				for _, e := range tr.Metadata.Entries {
					if e.Key == "DESCRIPTION" {
						hasDesc = true
					}
				}
				if !hasDesc {
					t.Error("Default Sound CuSV must carry a DESCRIPTION entry (466)")
				}
			}
		}
		// Version gate census: ver 15/17 must be refused by the bridge.
		if tr.FormatVersion != Twin3Version18 {
			verDriftRefused++
			surface := []SurfaceRow{{ParamID: "p0", Name: "P0", Min: 0, Max: 1}}
			if _, err := BridgeFFPByIndex(tr, surface, nil); err == nil || !strings.Contains(err.Error(), "version_drift_skip") {
				t.Errorf("ver %d file must be version_drift_skip-gated, got %v", tr.FormatVersion, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Twin3 walk: %v", err)
	}
	if t3Count != 302 {
		t.Errorf("Twin3 corpus = %d files, want 302 (466 census)", t3Count)
	}
	if verHist[Twin3Version18] != 292 || verHist[Twin3Version17] != 2 || verHist[Twin3Version15] != 8 {
		t.Errorf("Twin3 version histogram = %v, want map[18:292 17:2 15:8] (466 census)", verHist)
	}
	if noTail != 0 {
		t.Errorf("%d Twin3 files without CuSV tail (466: every observed file carries one)", noTail)
	}
	if residueFiles != 31 {
		t.Errorf("CuSV residue files = %d, want 31 (468 census of the current corpus; writer quirk disclosed via metadata.residue_bytes — a count change means the corpus changed, re-derive before trusting)", residueFiles)
	}
	if defaultEntries != 19 {
		t.Errorf("Default Sound entry count = %d, want 19 (466)", defaultEntries)
	}
	if verDriftRefused != 10 {
		t.Errorf("version-drift-refused files = %d, want 10 (2×ver17 + 8×ver15)", verDriftRefused)
	}
	t.Logf("golden census OK: one=%d layouts=%v, twin3=%d vers=%v residue=%d, defaults entries=%d",
		oneCount, oneLayouts, t3Count, verHist, residueFiles, defaultEntries)
}
