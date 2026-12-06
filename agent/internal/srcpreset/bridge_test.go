package srcpreset

import (
	"math"
	"testing"
)

func TestTokenBridgePairs(t *testing.T) {
	cases := []struct {
		stream  string
		display string
		want    string
	}{
		{"a_filter1_cutoff", "A Filter 1 Cutoff", "A|filter1cutoff"},
		{"b_env2_release", "B Env 2 Release", "B|env2release"},
		{"fx1_type", "FX 1 Type", "|fx1type"},
		{"volume", "Volume", "|volume"},
		{"polylimit", "Poly Limit", "|polylimit"},
		{"a_amp_eg_attack", "A Amp EG Attack", "A|ampegattack"},
		{"sceneactive", "Scene Active", "|sceneactive"},
		{"a_lfo3_rate", "A LFO 3 Rate", "A|lfo3rate"},
	}
	for _, tc := range cases {
		s := tokenizeStream(tc.stream)
		if s != tc.want {
			t.Errorf("tokenizeStream(%q)=%q want %q", tc.stream, s, tc.want)
		}
		d := tokenizeDisplay(tc.display)
		if d != tc.want {
			t.Errorf("tokenizeDisplay(%q)=%q want %q", tc.display, d, tc.want)
		}
	}
}

// Display names where the leading token is a word, not a scene letter.
func TestTokenizeDisplayLeadingWordNotScene(t *testing.T) {
	if got := tokenizeDisplay("Amp EG Attack"); got != "|ampegattack" {
		t.Fatalf("Amp is a word, scene must be empty: %q", got)
	}
	if got := tokenizeDisplay("A Filter 1 Cutoff"); got != "A|filter1cutoff" {
		t.Fatalf("scene letter must be stripped: %q", got)
	}
}

func testSurface() []SurfaceRow {
	return []SurfaceRow{
		{ParamID: "1945359057", Name: "A Filter 1 Cutoff", Min: -96, Max: 96, Value: 0, NormalizedValue: 0.5},
		{ParamID: "874858726", Name: "A Env 1 Sustain", Min: 0, Max: 1, IsDiscrete: false},
		{ParamID: "123", Name: "Volume", Min: 0, Max: 1},
		{ParamID: "456", Name: "FX 1 Type", Min: 0, Max: 9, IsDiscrete: true, NumSteps: 10},
		// Two rows token-equal to the same stream name → ambiguity probe.
		{ParamID: "700", Name: "A Macro 1", Min: 0, Max: 1},
		{ParamID: "701", Name: "A Macro 1", Min: 0, Max: 1},
	}
}

func testTranscript() *PresetTranscript {
	return &PresetTranscript{
		SourcePath: "synthetic",
		Params: []TranscriptParam{
			{Name: "a_filter1_cutoff", Value: -37.837524},
			{Name: "a_env1_sustain", Value: 0.101786},
			{Name: "volume", Value: -6},
			{Name: "fx1_type", Value: 6},
			{Name: "a_macro1", Value: 0.25},
			{Name: "a_nosuchparam", Value: 1},
		},
	}
}

func TestBridgeReportStatuses(t *testing.T) {
	rep := Bridge(testTranscript(), testSurface(), nil)
	// Bridged: cutoff, sustain, volume, fx. Ambiguous: macro. Unmatched: nosuch.
	if rep.Bridged != 4 {
		t.Fatalf("bridged=%d want 4", rep.Bridged)
	}
	byName := map[string]BridgeRow{}
	for _, r := range rep.Rows {
		byName[r.ParamName] = r
	}
	if r := byName["a_filter1_cutoff"]; r.Status != BridgeBridged {
		t.Fatalf("cutoff status=%s detail=%s", r.Status, r.Detail)
	}
	if r := byName["a_macro1"]; r.Status != BridgeAmbiguous {
		t.Fatalf("macro must be ambiguous, got %s", r.Status)
	}
	if r := byName["a_nosuchparam"]; r.Status != BridgeUnmatched {
		t.Fatalf("nosuch must be unmatched, got %s", r.Status)
	}
	if rep.Ambiguous != 1 || rep.Unmatched != 1 {
		t.Fatalf("tally wrong: %+v", rep)
	}
}

func TestBridgeAliasOverride(t *testing.T) {
	aliases := map[string]string{
		"a_nosuchparam": "123",           // alias bridges the unmatched stream name
		"a_ghost":       "missing_param", // alias target missing → unmatched with detail
	}
	tr := &PresetTranscript{Params: []TranscriptParam{
		{Name: "a_nosuchparam", Value: 0.3},
		{Name: "a_ghost", Value: 0.2},
	}}
	rep := Bridge(tr, testSurface(), aliases)
	byName := map[string]BridgeRow{}
	for _, r := range rep.Rows {
		byName[r.ParamName] = r
	}
	if r := byName["a_nosuchparam"]; r.Status != BridgeAlias || r.Row.ParamID != "123" {
		t.Fatalf("alias override failed: %+v", r)
	}
	if r := byName["a_ghost"]; r.Status != BridgeUnmatched || r.Detail == "" {
		t.Fatalf("missing alias target must be unmatched with detail: %+v", r)
	}
}

func TestBuildWritePlanLinearMapAndRange(t *testing.T) {
	tr := testTranscript()
	rep, steps := BuildWritePlan(tr, testSurface(), nil)
	stepsByID := map[string]WriteStep{}
	for _, s := range steps {
		stepsByID[s.ParamID] = s
	}
	// Cutoff: typed -37.837524 converts over the Surge control type range
	// [-60, 70] (ct_freq_audible_with_tunability), NOT the surface's
	// fictional [-96, 96] — the surface reports the normalized domain.
	cut, ok := stepsByID["1945359057"]
	if !ok {
		t.Fatalf("cutoff missing from plan: %+v", rep)
	}
	want := (-37.837524 - (-60)) / (70 - (-60))
	if math.Abs(cut.Normalized-want) > 1e-9 {
		t.Fatalf("cutoff normalized=%v want %v", cut.Normalized, want)
	}
	if cut.CT != "ct_freq_audible_with_tunability" {
		t.Fatalf("cutoff ct=%q", cut.CT)
	}
	if cut.StreamName != "a_filter1_cutoff" || cut.SurfaceName != "A Filter 1 Cutoff" {
		t.Fatalf("plan row naming wrong: %+v", cut)
	}

	// FX type 6 over ct_fxtype [0, 29] → normalized 6/29.
	fx, ok := stepsByID["456"]
	if !ok {
		t.Fatalf("fx missing from plan")
	}
	if !fx.Discrete || math.Abs(fx.Normalized-6.0/29.0) > 1e-9 || fx.CT != "ct_fxtype" {
		t.Fatalf("fx plan wrong: %+v", fx)
	}

	// Master volume -6 dB over ct_decibel_attenuation_clipper [-48, 0]
	// → normalized 42/48 (0.5 would be an honest out_of_range).
	vol, ok := stepsByID["123"]
	if !ok {
		t.Fatalf("volume missing from plan")
	}
	if math.Abs(vol.Normalized-42.0/48.0) > 1e-9 || vol.CT != "ct_decibel_attenuation_clipper" {
		t.Fatalf("volume plan wrong: %+v", vol)
	}

	// Ambiguous/out-of-range rows must not appear in the plan.
	if _, ok := stepsByID["700"]; ok {
		t.Fatalf("ambiguous row must not enter the plan")
	}

	// Out-of-range demotion: sustain typed 2.0 outside ct_percent [0, 1].
	tr2 := &PresetTranscript{Params: []TranscriptParam{
		{Name: "a_env1_sustain", Value: 2.0},
	}}
	rep2, steps2 := BuildWritePlan(tr2, testSurface(), nil)
	if len(steps2) != 0 {
		t.Fatalf("out-of-range row must not produce a step")
	}
	if rep2.OutOfRange != 1 {
		t.Fatalf("out-of-range tally=%d", rep2.OutOfRange)
	}
	byName := map[string]BridgeRow{}
	for _, r := range rep2.Rows {
		byName[r.ParamName] = r
	}
	if r := byName["a_env1_sustain"]; r.Status != BridgeOutOfRange || r.Detail == "" {
		t.Fatalf("status=%s detail=%q want out_of_range with detail", r.Status, r.Detail)
	}
}

func TestBuildWritePlanDegenerateRange(t *testing.T) {
	rows := []SurfaceRow{{ParamID: "9", Name: "A Filter 1 Cutoff", Min: 1, Max: 1}}
	tr := &PresetTranscript{Params: []TranscriptParam{{Name: "a_filter1_cutoff", Value: 0.5}}}
	rep, steps := BuildWritePlan(tr, rows, nil)
	if len(steps) != 0 || rep.OutOfRange != 1 {
		t.Fatalf("degenerate range must demote: rep=%+v steps=%d", rep, len(steps))
	}
}
