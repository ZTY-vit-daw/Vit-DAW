package srcpreset

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"vit-daw-agent/internal/instruments/adapters"
)

// SurfaceRow models one row of the kernel get_plugin_parameters response
// (VitApp VitPluginGrabber::buildParameterDescriptors fields, 459
// STATE-DECODE-FINDINGS §4). The kernel reports both the typed value and its
// normalized form plus the typed range, which is what makes the transcription
// path typed-verifiable: every planned write is checked by read-back on the
// real stack.
type SurfaceRow struct {
	ParamID         string  `json:"param_id"`
	Name            string  `json:"name"`
	Value           float64 `json:"value"`
	NormalizedValue float64 `json:"normalized_value"`
	Min             float64 `json:"min"`
	Max             float64 `json:"max"`
	IsDiscrete      bool    `json:"is_discrete"`
	NumSteps        int     `json:"num_steps"`
}

// BridgeStatus is fail-honest: only Bridged rows enter the write plan; every
// other row is reported so the coverage gap is visible, never guessed.
type BridgeStatus string

const (
	BridgeBridged       BridgeStatus = "bridged"
	BridgeAlias         BridgeStatus = "bridged_alias"
	BridgeUnmatched     BridgeStatus = "unmatched"
	BridgeAmbiguous     BridgeStatus = "ambiguous"
	BridgeOutOfRange    BridgeStatus = "out_of_range"
)

// BridgeRow is the per-transcript-param bridge result.
type BridgeRow struct {
	ParamName string      `json:"param_name"`
	Typed     float64     `json:"typed_value"`
	Status    BridgeStatus `json:"status"`
	Row       *SurfaceRow `json:"surface_row,omitempty"`
	// Normalized is the planned set_plugin_param value for Bridged rows.
	Normalized float64 `json:"normalized,omitempty"`
	// CT records the classified Surge control type (card 465); empty for
	// unclassified families (dynamic ct_none params and unknown names).
	CT string `json:"ct,omitempty"`
	// Detail explains unmatched/ambiguous/out_of_range rows.
	Detail string `json:"detail,omitempty"`
}

// BridgeReport summarizes one transcript-to-surface bridge.
type BridgeReport struct {
	Rows      []BridgeRow `json:"rows"`
	Bridged   int         `json:"bridged"`
	Unmatched int         `json:"unmatched"`
	Ambiguous int         `json:"ambiguous"`
	OutOfRange int        `json:"out_of_range"`
	// AliasesWithheld names the manifest alias entries whose target param_id
	// was absent from the live surface (version drift / different machine)
	// and were therefore withheld instead of hard-missing rows that token
	// matching can still bridge. Empty unless a manifest-driven plan dropped
	// entries (467); omitted from JSON when empty so the legacy output shape
	// is unchanged.
	AliasesWithheld []string `json:"aliases_withheld,omitempty"`
}

// Bridge the transcript onto surface rows.
//
// Matching is canonical token equivalence: the Surge stream name
// (a_filter1_cutoff) and the surface display name (A Filter 1 Cutoff) are
// tokenized with the scene prefix (a_/b_ vs leading single-letter A/B)
// stripped, then compared on scene + concatenated sorted tokens. The
// concatenated form also covers compound stream words (polylimit ↔ "Poly
// Limit"). A param with exactly one matching row bridges; zero or multiple
// matches are reported fail-honest. Aliases (stream name → surface param_id)
// are applied first and are the escape hatch for naming pairs the token rule
// cannot cover (the alias table is filled from the bridge coverage report of
// a real capture run, not guessed offline).
func Bridge(transcript *PresetTranscript, rows []SurfaceRow, aliases map[string]string) *BridgeReport {
	byID := make(map[string]*SurfaceRow, len(rows))
	for i := range rows {
		byID[rows[i].ParamID] = &rows[i]
	}
	// Precompute display canonicals.
	rowCanon := make([]string, len(rows))
	for i := range rows {
		rowCanon[i] = tokenizeDisplay(rows[i].Name)
	}
	rep := &BridgeReport{Rows: make([]BridgeRow, 0, len(transcript.Params))}
	for _, p := range transcript.Params {
		br := BridgeRow{ParamName: p.Name, Typed: p.Value}

		if id, ok := aliases[p.Name]; ok {
			if row, ok2 := byID[id]; ok2 {
				br.Status = BridgeAlias
				br.Row = row
			} else {
				br.Status = BridgeUnmatched
				br.Detail = fmt.Sprintf("alias target param_id %q not in surface", id)
			}
			rep.Rows = append(rep.Rows, br)
			continue
		}

		canon := tokenizeStream(p.Name)
		matches := []*SurfaceRow{}
		for i := range rows {
			if rowCanon[i] != canon {
				continue
			}
			matches = append(matches, &rows[i])
		}
		switch {
		case len(matches) == 1:
			br.Status = BridgeBridged
			br.Row = matches[0]
		case len(matches) == 0:
			br.Status = BridgeUnmatched
			br.Detail = fmt.Sprintf("no surface row matching canonical %q", canon)
		default:
			br.Status = BridgeAmbiguous
			names := make([]string, 0, len(matches))
			for _, m := range matches {
				names = append(names, m.Name)
			}
			sort.Strings(names)
			br.Detail = "multiple matches: " + strings.Join(names, " | ")
		}
		rep.Rows = append(rep.Rows, br)
	}
	for _, r := range rep.Rows {
		switch r.Status {
		case BridgeBridged, BridgeAlias:
			rep.Bridged++
		case BridgeUnmatched:
			rep.Unmatched++
		case BridgeAmbiguous:
			rep.Ambiguous++
		}
	}
	return rep
}

// BuildWritePlan turns the bridged rows into the ordered set_plugin_param
// write list (card 465 conversion contract), using the builtin manifest
// table. See BuildWritePlanWithTable for the conversion rules.
func BuildWritePlan(transcript *PresetTranscript, rows []SurfaceRow, aliases map[string]string) (*BridgeReport, []WriteStep) {
	return BuildWritePlanWithTable(transcript, rows, aliases, nil)
}

// BuildWritePlanWithTable is the manifest-injectable plan builder: tbl
// selects the control-type conversion table (nil = builtin embedded manifest
// table). It turns the bridged rows into the ordered set_plugin_param write
// list.
//
// For stream families classified to a Surge control type (anchored on
// SurgePatch.cpp assigns + the Parameter.cpp set_type switch), the fxp
// internal-domain value converts to the kernel normalized domain via
// normalized = (v - val_min) / (val_max - val_min); log2 time domains convert
// linearly in their internal domain (never via seconds), enums are integer
// ranges, and truly out-of-range values stay honest out_of_range — the
// device must skip and register them, never clamp.
//
// Unclassified families (dynamic ct_none params re-typed per osc/fx type at
// load, and genuinely unknown names) keep the legacy path: the fxp value is
// written as normalized only when it already lies within the surface's
// reported range, else honest out_of_range. Rows whose surface range is
// degenerate are demoted regardless of classification, because read-back
// reconciliation on that row is unverifiable.
//
// The device must read every write back through get_plugin_parameters and
// reconcile it against the planned Normalized via CheckReadback; a failed
// read-back excludes the parameter from the capture candidate rather than
// being ignored (384 腿D read-back discipline).
func BuildWritePlanWithTable(transcript *PresetTranscript, rows []SurfaceRow, aliases map[string]string, tbl *adapters.Table) (*BridgeReport, []WriteStep) {
	rep := Bridge(transcript, rows, aliases)
	steps := make([]WriteStep, 0, len(rep.Rows))
	for i := range rep.Rows {
		r := &rep.Rows[i]
		if r.Status != BridgeBridged && r.Status != BridgeAlias {
			continue
		}
		if r.Row == nil {
			continue
		}
		span := r.Row.Max - r.Row.Min
		if span <= 0 {
			r.Status = BridgeOutOfRange
			r.Normalized = 0
			r.Detail = "degenerate surface range"
			continue
		}
		if d, n, reason := NormalizeForCTIn(tbl, r.ParamName, r.Typed); reason == "" {
			r.Normalized = n
			r.CT = d.CT
		} else if reason == "unclassified" {
			// Legacy path: fxp value written as normalized only when it is
			// already inside the surface's reported range.
			if r.Typed < r.Row.Min || r.Typed > r.Row.Max {
				r.Status = BridgeOutOfRange
				r.Normalized = 0
				r.Detail = fmt.Sprintf("typed %g outside surface range [%g, %g]", r.Typed, r.Row.Min, r.Row.Max)
				continue
			}
			r.Normalized = (r.Typed - r.Row.Min) / span
		} else {
			r.Status = BridgeOutOfRange
			r.Normalized = 0
			r.Detail = reason
			continue
		}
		steps = append(steps, WriteStep{
			ParamID:     r.Row.ParamID,
			SurfaceName: r.Row.Name,
			StreamName:  r.ParamName,
			Typed:       r.Typed,
			Normalized:  r.Normalized,
			Discrete:    r.Row.IsDiscrete,
			CT:          r.CT,
		})
	}
	// Re-tally after range demotion (statuses were mutated in place).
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
	return rep, steps
}

// BuildWritePlanWithManifest is the card 467 manifest-driven entry: aliases
// and the conversion table both come from the adapter manifest. Alias
// entries whose target param_id is absent from the live surface are
// withheld (version drift / a different machine's surface) and disclosed in
// the report instead of hard-missing rows that token matching can still
// bridge; on an exact version match the withheld list is empty by
// construction (the alias table was captured against that same surface).
func BuildWritePlanWithManifest(transcript *PresetTranscript, rows []SurfaceRow, m *adapters.Manifest) (*BridgeReport, []WriteStep) {
	if m == nil {
		return BuildWritePlanWithTable(transcript, rows, nil, nil)
	}
	targets := make(map[string]bool, len(rows))
	for i := range rows {
		targets[rows[i].ParamID] = true
	}
	kept := make(map[string]string, len(m.AliasMap()))
	withheld := make([]string, 0)
	for stream, target := range m.AliasMap() {
		if targets[target] {
			kept[stream] = target
		} else {
			withheld = append(withheld, stream)
		}
	}
	sort.Strings(withheld)
	tbl := m.Table()
	if tbl == nil {
		// Hand-built manifest that skipped ParseManifest validation: compile
		// defensively. Compile errors leave the table nil — classification
		// then degrades to unclassified (legacy typed-direct path), never to
		// a guessed range.
		if compiled, err := adapters.CompileControlTypes(m.SurfaceMap.ControlTypes); err == nil {
			tbl = compiled
		}
	}
	rep, steps := BuildWritePlanWithTable(transcript, rows, kept, tbl)
	if len(withheld) > 0 {
		rep.AliasesWithheld = withheld
	}
	return rep, steps
}

// WriteStep is one typed parameter write for the capture device.
type WriteStep struct {
	ParamID     string  `json:"param_id"`
	SurfaceName string  `json:"surface_name"`
	StreamName  string  `json:"stream_name"`
	Typed       float64 `json:"typed_value"`
	Normalized  float64 `json:"normalized_value"`
	Discrete    bool    `json:"discrete"`
	// CT is the classified Surge control type behind the conversion (card
	// 465 auditability); empty for unclassified identity writes.
	CT string `json:"ct,omitempty"`
}

// tokenizeStream returns the bridge canonical form of a Surge stream name:
// scene prefix (a_/b_) + order-preserving concatenated tokens with letter↔digit
// boundaries split. "a_filter1_cutoff" → "A|filter1cutoff";
// "fx1_type" → "|fx1type".
func tokenizeStream(name string) string {
	lower := strings.ToLower(name)
	scene := ""
	if strings.HasPrefix(lower, "a_") {
		scene, lower = "A", lower[2:]
	} else if strings.HasPrefix(lower, "b_") {
		scene, lower = "B", lower[2:]
	}
	return scene + "|" + strings.Join(tokenizeOrdered(lower), "")
}

// tokenizeDisplay returns the bridge canonical form of a surface display
// name: a leading single-letter token is a scene marker (A/B) and is dropped
// from the comparison. "A Filter 1 Cutoff" → "A|filter1cutoff";
// "Amp EG Attack" → "|ampegattack". Compound stream words (polylimit) match
// spaced display names ("Poly Limit" → "|polylimit") because both sides
// concatenate tokens in order.
func tokenizeDisplay(name string) string {
	lower := strings.ToLower(name)
	scene := ""
	ordered := tokenizeOrdered(lower)
	if len(ordered) > 0 && len(ordered[0]) == 1 {
		scene = strings.ToUpper(ordered[0])
		ordered = ordered[1:]
	}
	return scene + "|" + strings.Join(ordered, "")
}

// tokenizeOrdered lowercases and splits on non-alphanumeric characters AND
// on letter↔digit boundaries (filter1 → filter,1), preserving order.
func tokenizeOrdered(lower string) []string {
	var out []string
	var cur strings.Builder
	prevClass := 0 // 0 none, 1 letter, 2 digit
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range lower {
		var class int
		switch {
		case unicode.IsLetter(r):
			class = 1
		case unicode.IsDigit(r):
			class = 2
		default:
			class = 0
		}
		if class == 0 || (prevClass != 0 && class != prevClass) {
			flush()
		}
		if class != 0 {
			cur.WriteRune(r)
		}
		prevClass = class
	}
	flush()
	return out
}

