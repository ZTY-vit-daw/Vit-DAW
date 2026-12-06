package adapters

import (
	"fmt"
	"math"
	"regexp"
)

// This file carries the control-type conversion semantics that moved from
// srcpreset/controltypes.go (card 465) into the manifest layer (card 467):
// the domain math is identical, only the table source changed (compiled Go
// table → compiled manifest table). The conversion contract is unchanged:
//
//	normalized = (v - val_min) / (val_max - val_min)
//
// log2 time domains convert linearly in their internal domain — never via
// seconds. Enums are integer ranges. Truly out-of-range values stay honest
// rejections, never clamped.

// Kind distinguishes float domains from integer/enumerated domains.
type Kind string

const (
	KindFloat Kind = "float"
	KindEnum  Kind = "enum"
)

// Policy marks special non-linear families.
type Policy string

const (
	// PolicyRange is the default linear (v-min)/(max-min) conversion.
	PolicyRange Policy = "range"
	// PolicyBitmask: a non-linear integer bitmask (Surge fx_disable) where
	// only the all-clear value 0 writes; anything else is honestly rejected.
	PolicyBitmask Policy = "bitmask"
)

// CTDomain is the internal-domain range of one control type.
type CTDomain struct {
	CT     string
	Min    float64
	Max    float64
	Kind   Kind
	Policy Policy
	Anchor string
}

// Normalize converts an internal-domain value to normalized 0..1.
// ok=false means the value is honestly outside the control type's internal
// range (or non-integral for an enum) and must be reported, never clamped.
func (d CTDomain) Normalize(v float64) (float64, bool) {
	span := d.Max - d.Min
	if span <= 0 {
		return 0, false
	}
	if v < d.Min || v > d.Max {
		return 0, false
	}
	if d.Kind == KindEnum {
		// Streams carry enums as integers; a fractional value is corrupt
		// input, not a valid midpoint.
		if math.Abs(v-math.Round(v)) > 1e-9 {
			return 0, false
		}
	}
	return (v - d.Min) / span, true
}

// Denormalize is the inverse mapping (used by round-trip verification and
// read-back reconciliation on the same normalized domain).
func (d CTDomain) Denormalize(n float64) float64 {
	return d.Min + n*(d.Max-d.Min)
}

// compiledRule is one compiled ordered table entry.
type compiledRule struct {
	re     *regexp.Regexp
	domain CTDomain
}

// Table is the compiled, ordered (first match wins) control-type conversion
// table behind a manifest's surface_map.control_types.
type Table struct {
	rules []compiledRule
}

// CompileControlTypes validates and compiles the ordered control-type specs.
// Validation is the same fail-closed gate Validate applies: compilable
// patterns, known kind/policy, sane ranges (bitmask keeps its degenerate
// 0..0 domain), non-empty anchor.
func CompileControlTypes(specs []ControlType) (*Table, error) {
	if len(specs) == 0 {
		return nil, fmt.Errorf("empty control type table")
	}
	t := &Table{rules: make([]compiledRule, 0, len(specs))}
	for i, spec := range specs {
		if spec.CT == "" {
			return nil, fmt.Errorf("control_types[%d]: ct must be non-empty", i)
		}
		if spec.Anchor == "" {
			return nil, fmt.Errorf("control_types[%d] (%s): anchor must cite its source evidence", i, spec.CT)
		}
		if !validKinds[string(spec.Kind)] {
			return nil, fmt.Errorf("control_types[%d] (%s): kind %q not in {float|enum}", i, spec.CT, spec.Kind)
		}
		if !validPolicies[string(spec.Policy)] {
			return nil, fmt.Errorf("control_types[%d] (%s): policy %q not in {range|bitmask}", i, spec.CT, spec.Policy)
		}
		if spec.Pattern == "" {
			return nil, fmt.Errorf("control_types[%d] (%s): pattern must be non-empty", i, spec.CT)
		}
		re, err := regexp.Compile(spec.Pattern)
		if err != nil {
			return nil, fmt.Errorf("control_types[%d] (%s): pattern %q does not compile: %v", i, spec.CT, spec.Pattern, err)
		}
		if spec.Min > spec.Max || (spec.Min == spec.Max && spec.Policy != PolicyBitmask) {
			return nil, fmt.Errorf("control_types[%d] (%s): degenerate domain [%g, %g] (only bitmask policies may pin min==max)", i, spec.CT, spec.Min, spec.Max)
		}
		t.rules = append(t.rules, compiledRule{re: re, domain: CTDomain{
			CT:     spec.CT,
			Min:    spec.Min,
			Max:    spec.Max,
			Kind:   spec.Kind,
			Policy: spec.Policy,
			Anchor: spec.Anchor,
		}})
	}
	return t, nil
}

// Classify maps a preset stream name to the control type domain. Order is the
// manifest's declaration order; first match wins. ok=false means the name is
// not statically classified (dynamic ct_none families and unknown names) —
// callers must keep their honest fallback and never guess a range.
func (t *Table) Classify(name string) (CTDomain, bool) {
	if t == nil {
		return CTDomain{}, false
	}
	for _, rule := range t.rules {
		if rule.re.MatchString(name) {
			return rule.domain, true
		}
	}
	return CTDomain{}, false
}

// Len returns the number of compiled entries.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	return len(t.rules)
}

// Specs returns the raw ordered specs behind the table.
func (t *Table) Specs() []ControlType {
	if t == nil {
		return nil
	}
	out := make([]ControlType, 0, len(t.rules))
	for _, rule := range t.rules {
		out = append(out, ControlType{
			Pattern: rule.re.String(),
			CT:      rule.domain.CT,
			Min:     rule.domain.Min,
			Max:     rule.domain.Max,
			Kind:    rule.domain.Kind,
			Policy:  rule.domain.Policy,
			Anchor:  rule.domain.Anchor,
		})
	}
	return out
}

// BuiltinManifest returns one embedded manifest by identifier. Embedded
// manifests are compile-time constants validated by the package tests; a
// missing or corrupt one is a build defect, so it fails loudly instead of
// silently degrading the conversion face.
func BuiltinManifest(identifier string) *Manifest {
	manifests, err := EmbeddedManifests()
	if err != nil {
		panic(fmt.Sprintf("adapters: embedded manifests unreadable: %v", err))
	}
	for _, m := range manifests {
		if m.Identity.Identifier == identifier {
			return m
		}
	}
	panic(fmt.Sprintf("adapters: no embedded manifest for identifier %q", identifier))
}

// BuiltinTable returns the compiled control-type table of one embedded
// manifest.
func BuiltinTable(identifier string) *Table {
	m := BuiltinManifest(identifier)
	if m.Table() == nil {
		panic(fmt.Sprintf("adapters: embedded manifest %q has no compiled table", identifier))
	}
	return m.Table()
}
