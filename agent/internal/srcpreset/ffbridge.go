package srcpreset

import (
	"fmt"

	"vit-daw-agent/internal/instruments/adapters"
)

// This file is the card 468 FabFilter .ffp index bridge: it maps transcript
// slots onto kernel surface rows by INDEX (slot i → surface row i), the
// alignment hypothesis 466 §2.3 registered and the F1/F2 real-stack legs own
// verifying. It reuses the Surge bridge types (BridgeRow/WriteStep/
// BridgeStatus) and the same conversion contract (normalized = (v-min)/
// (max-min) inside a classified control type's internal domain; unclassified
// slots take the legacy typed-within-surface-range path; out-of-range stays
// an honest rejection, never clamped).
//
// Stream-name convention for FabFilter slots: "slot_0000", "slot_0001", … —
// zero-padded so manifest control-type patterns and alias keys can reference
// single slots (e.g. ^slot_0004$) or ranges (^slot_0\d{3}$) lexically.

// FFPStreamName returns the canonical stream name of slot index i.
func FFPStreamName(i int) string { return fmt.Sprintf("slot_%04d", i) }

// FFPBridgeResult wraps the bridge report with the surface-delta facts the
// F1/F2 legs reconcile: the kernel surface may have more rows than the file
// has slots (One: 35 rows vs 26/32 slots — extra rows stay at kernel
// default; Twin 3: 1290 rows vs 1288 slots — the 2-slot delta must be
// explained before batch transcription) and, if the hypothesis is violated,
// more slots than rows.
type FFPBridgeResult struct {
	Report *BridgeReport
	Steps  []WriteStep
	// SlotCount / SurfaceRowCount are the raw sizes being reconciled.
	SlotCount       int `json:"slot_count"`
	SurfaceRowCount int `json:"surface_row_count"`
	// UntouchedSurfaceRows counts rows beyond the slot count (left at kernel
	// default state — disclosed, not guessed).
	UntouchedSurfaceRows int `json:"untouched_surface_rows"`
	// UnmappedSlots counts slots beyond the surface row count: the index
	// alignment hypothesis is violated for them; they are never written.
	UnmappedSlots int `json:"unmapped_slots"`
}

// BridgeFFPByIndex maps one parsed .ffp transcript onto the live surface
// rows by index prefix and builds the typed write list. tbl selects the
// manifest control-type table (nil = the builtin surge-xt table, which will
// simply not match FabFilter slot names — pass the plugin's own manifest
// table in production).
//
// Gates (fail-honest):
//   - Twin 3 non-18 versions are refused with version_drift_skip (466: slots
//     moved between versions; only ver-18 aligns with the current surface).
//   - A slot beyond the surface row count is status unmatched (never wrapped,
//     never guessed onto another row).
func BridgeFFPByIndex(t *FFPTranscript, rows []SurfaceRow, tbl *adapters.Table) (*FFPBridgeResult, error) {
	if ok, why := t.BatchTranscribable(); !ok {
		return nil, fmt.Errorf("%s %q: %s", t.Product, t.SourcePath, why)
	}
	rep := &BridgeReport{Rows: make([]BridgeRow, 0, len(t.Slots))}
	res := &FFPBridgeResult{
		Report:          rep,
		SlotCount:       t.SlotCount,
		SurfaceRowCount: len(rows),
	}
	steps := make([]WriteStep, 0, len(t.Slots))
	for i, v := range t.Slots {
		br := BridgeRow{ParamName: FFPStreamName(i), Typed: v}
		if i >= len(rows) {
			br.Status = BridgeUnmatched
			br.Detail = fmt.Sprintf("slot %d beyond surface row count %d — index alignment hypothesis violated, never written", i, len(rows))
			rep.Rows = append(rep.Rows, br)
			res.UnmappedSlots++
			continue
		}
		row := &rows[i]
		br.Row = row

		if span := row.Max - row.Min; span <= 0 {
			br.Status = BridgeOutOfRange
			br.Normalized = 0
			br.Detail = "degenerate surface range"
			rep.Rows = append(rep.Rows, br)
			continue
		}
		if d, n, reason := NormalizeForCTIn(tbl, br.ParamName, v); reason == "" {
			br.Status = BridgeBridged
			br.Normalized = n
			br.CT = d.CT
		} else if reason == "unclassified" {
			// Legacy path: the slot value is written as normalized only when
			// it already lies within the surface's reported range; otherwise
			// honest out_of_range (domain conversion table entries get added
			// from F2 real-stack evidence, never guessed offline).
			if v < row.Min || v > row.Max {
				br.Status = BridgeOutOfRange
				br.Normalized = 0
				br.Detail = fmt.Sprintf("typed %g outside surface range [%g, %g]", v, row.Min, row.Max)
				rep.Rows = append(rep.Rows, br)
				continue
			}
			br.Status = BridgeBridged
			br.Normalized = (v - row.Min) / (row.Max - row.Min)
		} else {
			br.Status = BridgeOutOfRange
			br.Normalized = 0
			br.Detail = reason
			rep.Rows = append(rep.Rows, br)
			continue
		}
		rep.Rows = append(rep.Rows, br)
		steps = append(steps, WriteStep{
			ParamID:     row.ParamID,
			SurfaceName: row.Name,
			StreamName:  br.ParamName,
			Typed:       br.Typed,
			Normalized:  br.Normalized,
			Discrete:    row.IsDiscrete,
			CT:          br.CT,
		})
	}
	if len(rows) > t.SlotCount {
		res.UntouchedSurfaceRows = len(rows) - t.SlotCount
	}
	res.Steps = steps
	tallyBridge(rep)
	return res, nil
}

// tallyBridge recomputes the report counters in place (shared by the Surge
// plan builder's re-tally and the FFP bridge).
func tallyBridge(rep *BridgeReport) {
	rep.Bridged = 0
	rep.Unmatched = 0
	rep.Ambiguous = 0
	rep.OutOfRange = 0
	for _, r := range rep.Rows {
		switch r.Status {
		case BridgeBridged, BridgeAlias:
			rep.Bridged++
		case BridgeUnmatched:
			rep.Unmatched++
		case BridgeAmbiguous:
			rep.Ambiguous++
		case BridgeOutOfRange:
			rep.OutOfRange++
		}
	}
}
