package srcpreset

import (
	"strconv"
	"strings"
	"testing"

	"vit-daw-agent/internal/instruments/adapters"
)

// ffSurface builds n synthetic kernel surface rows with the given domain.
func ffSurface(n int, paramIDPrefix, namePrefix string, min, max float64) []SurfaceRow {
	rows := make([]SurfaceRow, n)
	for i := range rows {
		rows[i] = SurfaceRow{
			ParamID: paramIDPrefix + strconv.Itoa(i),
			Name:    namePrefix,
			Min:     min,
			Max:     max,
		}
	}
	return rows
}

// One: identity transcription over the index prefix; the 35-row surface keeps
// 9 rows untouched (One 26-slot layout), and every bridged slot writes its
// .ffp value directly as the normalized value (ct_ffp_normalized [0,1]).
func TestBridgeFFPByIndexOneIdentity(t *testing.T) {
	vals := make([]float64, 26)
	for i := range vals {
		vals[i] = float64(i) / 32.0
	}
	tr := &FFPTranscript{
		SourcePath: "pink.ffp", Product: FFPProductOne, Magic: FFPMagicOne,
		SlotCount: 26, Slots: vals, LayoutGeneration: 26,
	}
	rows := ffSurface(35, "p", "Param", 0, 1)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-one"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.Report.Bridged != 26 || res.Report.OutOfRange != 0 || res.Report.Unmatched != 0 {
		t.Fatalf("report = bridged %d / oor %d / unmatched %d", res.Report.Bridged, res.Report.OutOfRange, res.Report.Unmatched)
	}
	if res.UntouchedSurfaceRows != 9 || res.SurfaceRowCount != 35 || res.SlotCount != 26 {
		t.Fatalf("surface delta = %+v", res)
	}
	if len(res.Steps) != 26 {
		t.Fatalf("steps = %d, want 26", len(res.Steps))
	}
	for i, s := range res.Steps {
		if s.StreamName != FFPStreamName(i) || s.ParamID != "p"+strconv.Itoa(i) {
			t.Fatalf("step %d maps stream %s → %s, want slot_%04d → p%d", i, s.StreamName, s.ParamID, i, i)
		}
		if s.Normalized != s.Typed {
			t.Fatalf("identity transcription: step %d normalized %v != typed %v", i, s.Normalized, s.Typed)
		}
		if s.CT != "ct_ffp_normalized" {
			t.Fatalf("step %d CT = %q", i, s.CT)
		}
	}
}

// Out-of-unit One values are honest rejections (never clamped into [0,1]).
func TestBridgeFFPByIndexOneOutOfRange(t *testing.T) {
	tr := &FFPTranscript{
		Product: FFPProductOne, SlotCount: 3, Slots: []float64{0.25, 1.5, -0.2},
	}
	rows := ffSurface(35, "p", "Param", 0, 1)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-one"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.Report.Bridged != 1 || res.Report.OutOfRange != 2 {
		t.Fatalf("report = bridged %d / oor %d", res.Report.Bridged, res.Report.OutOfRange)
	}
	for _, r := range res.Report.Rows {
		if r.Status == BridgeOutOfRange && !strings.Contains(r.Detail, "outside ct internal range") {
			t.Fatalf("out-of-range detail = %q", r.Detail)
		}
	}
}

// Twin 3: unclassified slots take the legacy row-domain path; the probe
// enum slots classify through the embedded manifest table; ver 15/17 are
// gated; the 2-row surface delta stays disclosed and untouched.
func TestBridgeFFPByIndexTwin3(t *testing.T) {
	vals := make([]float64, 1288)
	for i := range vals {
		vals[i] = 0.5
	}
	// Probe enum slots must carry integral values (fractional enums are
	// honest rejections per the conversion contract).
	vals[4], vals[14], vals[24] = 3, 2, 5                // ct_ffp_enum8 [0,7]
	vals[49], vals[57], vals[65], vals[73] = 1, 10, 0, 7 // ct_ffp_enum11 [0,10]
	vals[5] = 1.5
	tr := &FFPTranscript{
		SourcePath: "t3.ffp", Product: FFPProductTwin3, Magic: FFPMagicTwin3,
		SlotCount: 1288, Slots: vals, FormatVersion: 18,
	}
	rows := ffSurface(1290, "p", "Param", 0, 1)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-twin-3"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.UntouchedSurfaceRows != 2 || res.SurfaceRowCount != 1290 || res.SlotCount != 1288 {
		t.Fatalf("surface delta = %+v", res)
	}
	if res.Report.Bridged != 1287 || res.Report.OutOfRange != 1 {
		t.Fatalf("report = bridged %d / oor %d", res.Report.Bridged, res.Report.OutOfRange)
	}
	// Enum slot converts through its probe-anchored domain.
	if got := res.Report.Rows[4].Normalized; got != 3.0/7.0 {
		t.Fatalf("slot_0004 normalized = %v, want %v", got, 3.0/7.0)
	}
	if res.Report.Rows[4].CT != "ct_ffp_enum8" {
		t.Fatalf("slot_0004 CT = %q", res.Report.Rows[4].CT)
	}
	// Unclassified slot takes the legacy row-domain path ([0,1] → identity).
	if got := res.Report.Rows[0].Normalized; got != 0.5 || res.Report.Rows[0].CT != "" {
		t.Fatalf("slot_0000 = normalized %v ct %q, want 0.5 and unclassified", got, res.Report.Rows[0].CT)
	}
	// Legacy path rejects out-of-surface-range values honestly.
	if res.Report.Rows[5].Status != BridgeOutOfRange || !strings.Contains(res.Report.Rows[5].Detail, "outside surface range") {
		t.Fatalf("slot_0005 = %+v", res.Report.Rows[5])
	}
}

func TestBridgeFFPByIndexTwin3VersionGate(t *testing.T) {
	for _, ver := range []uint32{Twin3Version15, Twin3Version17} {
		count := uint32(1289)
		if ver == Twin3Version17 {
			count = 1292
		}
		tr := &FFPTranscript{
			Product: FFPProductTwin3, SlotCount: int(count),
			Slots: make([]float64, count), FormatVersion: ver,
		}
		_, err := BridgeFFPByIndex(tr, ffSurface(int(count), "p", "P", 0, 1), nil)
		if err == nil || !strings.Contains(err.Error(), "version_drift_skip") {
			t.Fatalf("ver %d must be refused with version_drift_skip, got %v", ver, err)
		}
	}
}

// Index-alignment hypothesis violation: slots beyond the surface row count
// are unmatched and never written (no wrap-around, no guessing).
func TestBridgeFFPByIndexUnmappedSlots(t *testing.T) {
	tr := &FFPTranscript{
		Product: FFPProductOne, SlotCount: 5,
		Slots: []float64{0.1, 0.2, 0.3, 0.4, 0.5}, LayoutGeneration: 26,
	}
	rows := ffSurface(3, "p", "P", 0, 1)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-one"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.UnmappedSlots != 2 || res.Report.Unmatched != 2 || res.Report.Bridged != 3 {
		t.Fatalf("res = %+v report bridged=%d unmatched=%d", res, res.Report.Bridged, res.Report.Unmatched)
	}
	if len(res.Steps) != 3 {
		t.Fatalf("steps = %d, want 3 (unmapped slots never write)", len(res.Steps))
	}
	if !strings.Contains(res.Report.Rows[4].Detail, "index alignment hypothesis violated") {
		t.Fatalf("unmapped detail = %q", res.Report.Rows[4].Detail)
	}
}

// Degenerate surface rows demote to out_of_range regardless of classification
// (read-back reconciliation would be unverifiable).
func TestBridgeFFPByIndexDegenerateRow(t *testing.T) {
	tr := &FFPTranscript{
		Product: FFPProductOne, SlotCount: 2, Slots: []float64{0.5, 0.25},
	}
	rows := ffSurface(2, "p", "P", 0, 0)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-one"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.Report.OutOfRange != 2 {
		t.Fatalf("degenerate rows must demote, got %+v", res.Report)
	}
	for _, r := range res.Report.Rows {
		if r.Detail != "degenerate surface range" {
			t.Fatalf("detail = %q", r.Detail)
		}
	}
}

// End-to-end: synthetic ver-18 bytes → parser → bridge over the embedded
// twin-3 manifest table (the 468 wiring the lead device scripts will use).
func TestFFPEndToEndParseToPlan(t *testing.T) {
	vals := make([]float64, 1288)
	vals[4] = 7 // enum top
	data := buildFFPTwin3(18, 1288, toF32(vals), "cusv", [][2]string{{"DESCRIPTION", "e2e"}})
	tr, err := ParseFFPBytes("e2e.ffp", data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	rows := ffSurface(1290, "p", "P", 0, 1)
	res, err := BridgeFFPByIndex(tr, rows, adapters.BuiltinTable("fabfilter-twin-3"))
	if err != nil {
		t.Fatalf("bridge: %v", err)
	}
	if res.Report.Bridged != 1288 || len(res.Steps) != 1288 {
		t.Fatalf("bridged %d steps %d", res.Report.Bridged, len(res.Steps))
	}
	if res.Report.Rows[4].Normalized != 1.0 || res.Report.Rows[4].CT != "ct_ffp_enum8" {
		t.Fatalf("enum top slot = %+v", res.Report.Rows[4])
	}
	if tr.Metadata == nil || len(tr.Metadata.Entries) != 1 {
		t.Fatalf("CuSV must stay separated: %+v", tr.Metadata)
	}
	// Readback discipline helper remains available for the device loop.
	if d, pass := CheckReadback(0.5, 0.5, 1e-6); !pass || d != 0 {
		t.Fatalf("CheckReadback contract broken: %v %v", d, pass)
	}
}

func toF32(vals []float64) []float32 {
	out := make([]float32, len(vals))
	for i, v := range vals {
		out[i] = float32(v)
	}
	return out
}
