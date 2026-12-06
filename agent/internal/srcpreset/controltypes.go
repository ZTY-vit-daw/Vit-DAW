package srcpreset

import (
	"fmt"

	"vit-daw-agent/internal/instruments/adapters"
)

// This file is the 465 SURGE-NORM-CONVERT-1 conversion layer, made
// manifest-driven by 467 INSTRUMENT-ADAPTER-MANIFEST-1: the control-type
// table is no longer compiled into Go source — it is the compiled
// surface_map.control_types of the embedded surge-xt adapter manifest
// (agent/internal/instruments/adapters/surge-xt.manifest.json, mechanically
// compiled from the 465 anchored table + the 459 alias table). The
// conversion contract is unchanged:
//
//	normalized = (v - val_min) / (val_max - val_min)
//
// log2 time domains convert linearly in their internal domain (never via
// seconds), enums are integer ranges, bipolar percent families convert with
// (v+1)/2, and truly out-of-range values stay honest rejections — never
// clamped. The equivalence between the manifest table and the retired
// compiled table is pinned by controltypes_equivalence_test.go plus the
// retained 465 gate-family tests in controltypes_test.go.

// The domain types moved to the manifest layer (instruments/adapters);
// aliases keep the srcpreset API surface stable for existing consumers.
type (
	CTKind   = adapters.Kind
	CTPolicy = adapters.Policy
	CTDomain = adapters.CTDomain
)

const (
	KindFloat     = adapters.KindFloat
	KindEnum      = adapters.KindEnum
	PolicyRange   = adapters.PolicyRange
	PolicyBitmask = adapters.PolicyBitmask
)

// builtinTable is the compiled table of the embedded surge-xt manifest — the
// single source of truth for runtime classification. (BuiltinTable fails
// loudly on embedded-data defects; embedded manifests are compile-time data
// validated by the adapters package tests.)
var builtinTable = adapters.BuiltinTable("surge-xt")

// ClassifyStream maps a fxp stream name (patch XML <parameters> element name)
// to the Surge control type domain via the manifest table. ok=false means the
// family is not statically classified (dynamic ct_none params re-typed per
// osc/fx type at load, and genuinely unknown names) — callers must keep the
// legacy typed-direct path and never guess a range.
func ClassifyStream(name string) (CTDomain, bool) {
	return builtinTable.Classify(name)
}

// NormalizeForCT converts one fxp internal-domain value using the builtin
// manifest table. reason is empty on success; on failure it explains the
// honest rejection (bitmask policy, out-of-bounds, non-integral enum).
func NormalizeForCT(name string, v float64) (d CTDomain, n float64, reason string) {
	return NormalizeForCTIn(nil, name, v)
}

// NormalizeForCTIn is the manifest-injectable variant: tbl selects the
// control-type table (nil = builtin embedded manifest table). The rejection
// messages are part of the 465/459 plan contract and must not change.
func NormalizeForCTIn(tbl *adapters.Table, name string, v float64) (d CTDomain, n float64, reason string) {
	table := tbl
	if table == nil {
		table = builtinTable
	}
	d, ok := table.Classify(name)
	if !ok {
		return CTDomain{}, 0, "unclassified"
	}
	switch d.Policy {
	case PolicyBitmask:
		if v == 0 {
			return d, 0, ""
		}
		return d, 0, fmt.Sprintf("non-linear bitmask (ct_none int), only 0 is writable; typed %g", v)
	default:
		n, ok := d.Normalize(v)
		if !ok {
			return d, 0, fmt.Sprintf("typed %g outside ct internal range [%g, %g] (%s)", v, d.Min, d.Max, d.CT)
		}
		return d, n, ""
	}
}

// CheckReadback reconciles a planned normalized write against the normalized
// value read back through get_plugin_parameters — both sides in the same
// normalized domain (card 465 deliverable 4). The device must treat a failed
// read-back as excluding the parameter, not as a soft warning (384 leg-D
// read-back discipline).
func CheckReadback(planned, readbackNormalized, tolerance float64) (delta float64, pass bool) {
	delta = readbackNormalized - planned
	if delta < 0 {
		delta = -delta
	}
	return delta, delta <= tolerance
}
