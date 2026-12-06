package srcpreset

import (
	"math"
	"testing"
)

// Card 465 gate family 1: env times convert linearly in the log2 seconds
// internal domain — never via seconds.
func TestNormalizeEnvTimeLog2DomainDirect(t *testing.T) {
	d, ok := ClassifyStream("a_env1_attack")
	if !ok || d.CT != "ct_envtime" || d.Min != -8 || d.Max != 5 {
		t.Fatalf("classify a_env1_attack: %+v ok=%v", d, ok)
	}
	cases := []struct {
		v    float64
		want float64
	}{
		{-8, 0},
		{0, 8.0 / 13.0},
		{5, 1},
		{-3.9607, (4.0393) / 13.0},
		{1.4125, 9.4125 / 13.0},
	}
	for _, c := range cases {
		n, ok := d.Normalize(c.v)
		if !ok {
			t.Fatalf("envtime %v rejected", c.v)
		}
		if math.Abs(n-c.want) > 1e-12 {
			t.Fatalf("envtime %v -> %v want %v", c.v, n, c.want)
		}
	}
	// Negative: values outside [-8, 5] must stay honest.
	for _, bad := range []float64{-8.01, 5.01, 20, -100} {
		if _, ok := d.Normalize(bad); ok {
			t.Fatalf("envtime %v must be rejected", bad)
		}
	}
	// A seconds-domain detour would turn -8 into 2^-8 s and normalize over a
	// [0.01, 20]s range to ~0.39; the contract pins the answer at exactly 0.
	n, _ := d.Normalize(-8)
	if n != 0 {
		t.Fatalf("log2 domain must normalize directly, got %v", n)
	}
}

// Card 465 gate family 2: cutoff is a pitch-domain value over [-60, 70].
func TestNormalizeCutoffPitchDomain(t *testing.T) {
	d, ok := ClassifyStream("b_filter1_cutoff")
	if !ok || d.CT != "ct_freq_audible_with_tunability" || d.Min != -60 || d.Max != 70 {
		t.Fatalf("classify b_filter1_cutoff: %+v ok=%v", d, ok)
	}
	// Real fxp anchor from 459 capture: Piano Remains 1 cutoff 20.212509.
	n, ok := d.Normalize(20.212509)
	if !ok {
		t.Fatalf("cutoff 20.212509 rejected")
	}
	want := 80.212509 / 130.0
	if math.Abs(n-want) > 1e-12 {
		t.Fatalf("cutoff normalized=%v want %v", n, want)
	}
	if n, _ := d.Normalize(-60); n != 0 {
		t.Fatalf("cutoff min edge must be 0")
	}
	if n, _ := d.Normalize(70); n != 1 {
		t.Fatalf("cutoff max edge must be 1")
	}
	for _, bad := range []float64{-60.5, 70.5} {
		if _, ok := d.Normalize(bad); ok {
			t.Fatalf("cutoff %v must be rejected", bad)
		}
	}
}

// Card 465 gate family 3: lfo rate over [-7, 9].
func TestNormalizeLFORate(t *testing.T) {
	d, ok := ClassifyStream("a_lfo0_rate")
	if !ok || d.CT != "ct_lforate_deactivatable" || d.Min != -7 || d.Max != 9 {
		t.Fatalf("classify a_lfo0_rate: %+v ok=%v", d, ok)
	}
	n, ok := d.Normalize(5.025)
	if !ok || math.Abs(n-12.025/16.0) > 1e-12 {
		t.Fatalf("lfo rate 5.025 -> %v want %v", n, 12.025/16.0)
	}
	if n, _ := d.Normalize(-7); n != 0 {
		t.Fatalf("rate min edge must be 0")
	}
	if n, _ := d.Normalize(9); n != 1 {
		t.Fatalf("rate max edge must be 1")
	}
	for _, bad := range []float64{-7.5, 9.5} {
		if _, ok := d.Normalize(bad); ok {
			t.Fatalf("rate %v must be rejected", bad)
		}
	}
	// LFO EG times share the envtime group; release anchors to
	// ct_envtime_lfodecay with the same range.
	rel, ok := ClassifyStream("b_lfo3_release")
	if !ok || rel.CT != "ct_envtime_lfodecay" || rel.Min != -8 || rel.Max != 5 {
		t.Fatalf("classify b_lfo3_release: %+v ok=%v", rel, ok)
	}
	if n, _ := rel.Normalize(5); n != 1 {
		t.Fatalf("lfo release max edge must be 1")
	}
}

// Card 465 gate family 4: enums are integer ranges over resolved constants.
func TestNormalizeEnumFamilies(t *testing.T) {
	cases := []struct {
		name string
		want string
		min  float64
		max  float64
		v    float64
	}{
		{"a_osc1_type", "ct_osctype", 0, 11, 2},
		{"a_osc2_type", "ct_osctype", 0, 11, 5},
		{"a_filter2_type", "ct_filtertype", 0, 34, 7},
		{"a_env1_attack_shape", "ct_envshape_attack", 0, 2, 2},
		{"a_env1_decay_shape", "ct_envshape", 0, 2, 1},
		{"a_env2_sustain", "ct_percent", 0, 1, 1},
		{"a_osc1_octave", "ct_pitch_octave", -3, 3, -2},
		{"a_pbrange_up", "ct_pbdepth", 0, 24, 2},
		{"a_ktrkroot", "ct_midikey", 0, 127, 60},
		{"fx1_type", "ct_fxtype", 0, 29, 8},
		{"polylimit", "ct_polylimit", 2, 64, 8},
		{"scenemode", "ct_scenemode", 0, 3, 0},
		{"polymode", "ct_polymode", 0, 5, 0},
		{"fx_bypass", "ct_fxbypass", 0, 3, 0},
		{"splitkey", "ct_midikey_or_channel", 0, 127, 60},
		{"a_lfo0_trigmode", "ct_lfotrigmode", 0, 2, 1},
		{"a_lfo1_shape", "ct_lfotype", 0, 9, 6},
		{"a_ws_type", "ct_wstype", 0, 42, 0},
		{"a_route_o1", "ct_oscroute", 0, 2, 1},
		{"a_fm_switch", "ct_fmconfig", 0, 3, 0},
		{"a_fb_config", "ct_fbconfig", 0, 7, 0},
		{"character", "ct_character", 0, 2, 1},
		{"scene_active", "ct_scenesel", 0, 1, 0},
	}
	for _, c := range cases {
		d, ok := ClassifyStream(c.name)
		if !ok {
			t.Fatalf("%s not classified", c.name)
		}
		if d.CT != c.want || d.Min != c.min || d.Max != c.max {
			t.Fatalf("%s -> %+v want ct=%s [%v,%v]", c.name, d, c.want, c.min, c.max)
		}
		n, ok := d.Normalize(c.v)
		if !ok {
			t.Fatalf("%s value %v rejected", c.name, c.v)
		}
		want := (c.v - c.min) / (c.max - c.min)
		if math.Abs(n-want) > 1e-12 {
			t.Fatalf("%s value %v -> %v want %v", c.name, c.v, n, want)
		}
	}
	// Non-integral enum values are corrupt input: honest rejection.
	d, _ := ClassifyStream("a_osc1_type")
	if _, ok := d.Normalize(2.5); ok {
		t.Fatalf("non-integral enum must be rejected")
	}
}

// Bipolar and special-domain families, including the 459 silent-corruption
// fixes (f_balance / filter keytrack / pan) and the real fxp anchors.
func TestNormalizeBipolarAndSpecialDomains(t *testing.T) {
	cases := []struct {
		name string
		v    float64
		want float64
	}{
		{"a_f_balance", 0, 0.5},               // fxp center must NOT write 0 (hard left)
		{"a_filter1_keytrack", 0.5, 0.75},     // bipolar (v+1)/2
		{"a_pan", 0, 0.5},                     // ct_percent_bipolar_pan
		{"a_pan2", 1, 1.0},                    // width
		{"a_feedback", 0, 0.5},                // ct_filter_feedback
		{"a_noisecol", -0.071429, 0.4642855},  // real fxp anchor
		{"a_fm_depth", -24, 1.0 / 3.0},        // real fxp anchor, decibel domain
		{"a_portamento", -7.035715, 0.0964285},// real fxp anchor
		{"a_portamento", -8, 0},
		{"a_portamento", 2, 1},
		{"a_vca_level", 40.1143, 88.1143 / 96.0},
		{"a_vca_velsense", -17.4857, 30.5143 / 48.0},
		{"a_send_fx_1", 0.7501, 0.7501 / 1.5874011517},
		{"volume", 0, 1.0},     // master volume 0 dB = max of [-48, 0]
		{"volume", -6, 42.0 / 48.0},
		{"a_lowcut", -72, 0},
		{"a_lowcut", -2.7107, (69.2893) / 87.0},
		{"a_ws_drive", 6.6857, 30.6857 / 48.0},
		{"a_osc1_pitch", 1.488735, 8.488735 / 14.0},
		{"a_pitch", 0, 0.5},
		{"a_octave", 0, 0.5},
	}
	for _, c := range cases {
		d, n, reason := NormalizeForCT(c.name, c.v)
		if reason != "" {
			t.Fatalf("%s %v rejected: %s", c.name, c.v, reason)
		}
		if math.Abs(n-c.want) > 1e-9 {
			t.Fatalf("%s %v -> %v want %v", c.name, c.v, n, c.want)
		}
		if d.CT == "" {
			t.Fatalf("%s empty ct", c.name)
		}
	}
	// Out-of-range negatives for decibel families.
	if _, _, reason := NormalizeForCT("volume", 0.5); reason == "" {
		t.Fatalf("master volume 0.5 dB is outside [-48, 0] and must be rejected")
	}
	if _, _, reason := NormalizeForCT("a_vca_velsense", 5); reason == "" {
		t.Fatalf("vca_velsense 5 is outside [-48, 0] and must be rejected")
	}
}

// Round trip: normalized -> denormalize must reproduce the fxp value for
// every classified family sample (read-back reconciliation domain contract).
func TestRoundtripAllClassifiedFamilies(t *testing.T) {
	samples := map[string][]float64{
		"a_env1_attack":        {-8, -3.9607, 5},
		"a_env2_release":       {-6, 1.6214},
		"a_filter1_cutoff":     {-60, 20.212509, 70},
		"a_lfo0_rate":          {-7, 5.025, 9},
		"a_lfo3_release":       {-8, 5},
		"a_osc1_type":          {0, 2, 5, 11},
		"a_osc1_octave":        {-3, -2, 0, 3},
		"a_osc1_pitch":         {-7, 1.488735, 7},
		"a_filter2_type":       {0, 7, 34},
		"a_ktrkroot":           {0, 60, 68, 127},
		"a_pbrange_up":         {0, 2, 24},
		"a_fm_depth":           {-48, -24, 0, 24},
		"a_vca_level":          {-48, 0, 40.1143, 48},
		"volume":               {-48, -6, 0},
		"a_send_fx_1":          {0, 0.7501, 1.5874011517},
		"a_f_balance":          {-1, 0, 1},
		"a_noisecol":           {-1, -0.071429, 1},
		"a_portamento":         {-8, -7.035715, 2},
		"a_lowcut":             {-72, -2.7107, 15},
		"a_ws_drive":           {-24, 6.6857, 24},
		"a_lfo0_deform":        {-1, -0.6536, 0.8071, 1},
		"a_lfo0_magnitude":     {0.1134, 1},
		"a_filter1_envmod":     {-96, -4.1143, 31.3714, 96},
		"a_filter1_resonance":  {0, 0.4782, 1},
		"a_env1_sustain":       {0, 0.101786, 1},
		"a_level_o2":           {0, 0.544643, 1},
		"a_drift":              {0, 0.176786, 1},
	}
	for name, vs := range samples {
		d, ok := ClassifyStream(name)
		if !ok {
			t.Fatalf("%s not classified", name)
		}
		for _, v := range vs {
			n, ok := d.Normalize(v)
			if !ok {
				t.Fatalf("%s value %v rejected", name, v)
			}
			if n < 0 || n > 1 {
				t.Fatalf("%s normalized %v outside [0,1]", name, n)
			}
			back := d.Denormalize(n)
			if math.Abs(back-v) > 1e-9 {
				t.Fatalf("%s roundtrip %v -> %v -> %v", name, v, n, back)
			}
		}
	}
}

// Declared boundaries: bitmask fx_disable and dynamic ct_none families stay
// honest instead of guessing a domain.
func TestBitmaskAndDynamicHonest(t *testing.T) {
	// fx_disable bitmask: 0 writable, non-zero honest reject.
	if _, n, reason := NormalizeForCT("fx_disable", 0); reason != "" || n != 0 {
		t.Fatalf("fx_disable 0 must write 0, got n=%v reason=%q", n, reason)
	}
	d, _, reason := NormalizeForCT("fx_disable", 32)
	if reason == "" {
		t.Fatalf("fx_disable 32 (observed fxp bitmask) must be honestly rejected")
	}
	if d.CT != "ct_none_bitmask" {
		t.Fatalf("fx_disable ct=%q", d.CT)
	}
	// Dynamic ct_none families: not statically classified.
	if _, ok := ClassifyStream("a_osc1_param1"); ok {
		t.Fatalf("osc param must stay unclassified")
	}
	if _, ok := ClassifyStream("fx1_p3"); ok {
		t.Fatalf("fx param must stay unclassified")
	}
	// Unknown stream names: not classified.
	if _, ok := ClassifyStream("a_something_new"); ok {
		t.Fatalf("unknown family must stay unclassified")
	}
}

// Full plan-level integration: classified conversion, honest out_of_range,
// and unclassified identity behavior in one pass.
func TestBuildWritePlanCTConversionEndToEnd(t *testing.T) {
	rows := []SurfaceRow{
		{ParamID: "1", Name: "A Env 1 Attack", Min: 0, Max: 1},
		{ParamID: "2", Name: "A Filter 1 Cutoff", Min: 0, Max: 1},
		{ParamID: "3", Name: "A LFO 0 Rate", Min: 0, Max: 1},
		{ParamID: "4", Name: "A Osc 1 Type", Min: 0, Max: 1},
		{ParamID: "5", Name: "A F Balance", Min: 0, Max: 1},
		{ParamID: "6", Name: "A Osc 1 Param 1", Min: 0, Max: 1},
		{ParamID: "7", Name: "A Env 1 Sustain", Min: 0, Max: 1},
		{ParamID: "8", Name: "FX Disable", Min: 0, Max: 1},
		{ParamID: "9", Name: "A Osc 1 Param 2", Min: 0, Max: 1},
	}
	tr := &PresetTranscript{Params: []TranscriptParam{
		{Name: "a_env1_attack", Value: -3.9607},   // log2 domain
		{Name: "a_filter1_cutoff", Value: 20.212509}, // pitch domain
		{Name: "a_lfo0_rate", Value: 5.025},       // lfo rate domain
		{Name: "a_osc1_type", Value: 2},           // enum
		{Name: "a_f_balance", Value: 0},           // bipolar fix
		{Name: "a_osc1_param1", Value: 0.25},      // dynamic: identity
		{Name: "a_env1_sustain", Value: 2.0},      // honest out of range
		{Name: "fx_disable", Value: 32},           // bitmask honest reject
		{Name: "a_osc1_param2", Value: 50.8125},   // dynamic, out of [0,1]
	}}
	rep, steps := BuildWritePlan(tr, rows, nil)
	byID := map[string]WriteStep{}
	for _, s := range steps {
		byID[s.ParamID] = s
	}
	checks := []struct {
		id   string
		norm float64
		ct   string
	}{
		{"1", 4.0393 / 13.0, "ct_envtime"},
		{"2", 80.212509 / 130.0, "ct_freq_audible_with_tunability"},
		{"3", 12.025 / 16.0, "ct_lforate_deactivatable"},
		{"4", 2.0 / 11.0, "ct_osctype"},
		{"5", 0.5, "ct_percent_bipolar"},
		{"6", 0.25, ""}, // unclassified identity carries no ct
	}
	for _, c := range checks {
		s, ok := byID[c.id]
		if !ok {
			t.Fatalf("step %s missing: %+v", c.id, rep)
		}
		if math.Abs(s.Normalized-c.norm) > 1e-9 {
			t.Fatalf("step %s normalized=%v want %v", c.id, s.Normalized, c.norm)
		}
		if s.CT != c.ct {
			t.Fatalf("step %s ct=%q want %q", c.id, s.CT, c.ct)
		}
	}
	if len(steps) != 6 {
		t.Fatalf("steps=%d want 6 (three honest rejections must not write)", len(steps))
	}
	if rep.OutOfRange != 3 {
		t.Fatalf("out_of_range=%d want 3 (sustain 2.0, fx_disable 32, osc param 50.8125)", rep.OutOfRange)
	}
	byName := map[string]BridgeRow{}
	for _, r := range rep.Rows {
		byName[r.ParamName] = r
	}
	for name, frag := range map[string]string{
		"a_env1_sustain":  "ct internal range",
		"fx_disable":      "bitmask",
		"a_osc1_param2":   "surface range",
	} {
		if r := byName[name]; r.Status != BridgeOutOfRange || !contains(r.Detail, frag) {
			t.Fatalf("%s detail=%q (status %s)", name, r.Detail, r.Status)
		}
	}
}

func contains(s, frag string) bool {
	for i := 0; i+len(frag) <= len(s); i++ {
		if s[i:i+len(frag)] == frag {
			return true
		}
	}
	return false
}

// Read-back reconciliation lives in the same normalized domain as the plan.
func TestCheckReadbackSameNormalizedDomain(t *testing.T) {
	d, ok := ClassifyStream("a_filter1_cutoff")
	if !ok {
		t.Fatalf("cutoff not classified")
	}
	n, _ := d.Normalize(20.212509)
	delta, pass := CheckReadback(n, n, 1e-3)
	if !pass || delta != 0 {
		t.Fatalf("exact readback must pass, delta=%v", delta)
	}
	_, pass = CheckReadback(n, n+5e-4, 1e-3)
	if !pass {
		t.Fatalf("within-tolerance readback must pass")
	}
	delta, pass = CheckReadback(n, n+2e-3, 1e-3)
	if pass || delta < 2e-3-1e-15 {
		t.Fatalf("beyond-tolerance readback must fail, delta=%v pass=%v", delta, pass)
	}
}

// Every pattern in the table must be anchored and must classify its family
// without swallowing other families (first-match order sanity).
func TestClassifierFullCoverageAndOrder(t *testing.T) {
	must := map[string]string{
		"a_env1_attack":        "ct_envtime",
		"a_env1_attack_shape":  "ct_envshape_attack",
		"a_env2_release":       "ct_envtime",
		"a_env1_decay_shape":   "ct_envshape",
		"b_lfo11_hold":         "ct_envtime",
		"b_lfo6_release":       "ct_envtime_lfodecay",
		"a_lfo0_sustain":       "ct_percent",
		"a_lfo0_unipolar":      "ct_bool_unipolar",
		"a_lfo0_phase":         "ct_lfophaseshuffle",
		"a_lfo0_magnitude":     "ct_lfoamplitude",
		"a_filter2_subtype":    "ct_filtersubtype",
		"a_filter1_resonance":  "ct_percent",
		"a_filter1_envmod":     "ct_freq_mod",
		"a_filter1_keytrack":   "ct_percent_bipolar",
		"a_f2_cf_is_offset":    "ct_bool_relative_switch",
		"a_f2_link_resonance":  "ct_bool_link_switch",
		"a_feedback":           "ct_filter_feedback",
		"a_osc3_retrigger":     "ct_bool_*",
		"a_osc1_keytrack":      "ct_bool_*",
		"a_octave":             "ct_pitch_octave",
		"a_pitch":              "ct_pitch_semi7bp",
		"b_pan":                "ct_percent_bipolar_pan",
		"b_pan2":               "ct_percent_bipolar",
		"b_volume":             "ct_amplitude_clipper",
		"a_level_pfg":          "ct_decibel",
		"a_level_ring12":       "ct_amplitude_ringmod",
		"a_level_noise":        "ct_amplitude",
		"a_mute_noise":         "ct_bool_mute",
		"b_solo_ring23":        "ct_bool_solo",
		"a_route_ring12":       "ct_oscroute",
		"b_send_fx_4":          "ct_sendlevel",
		"volume_FX3":           "ct_amplitude",
		"volume":               "ct_decibel_attenuation_clipper",
		"fx_bypass":            "ct_fxbypass",
		"fx7_type":             "ct_fxtype",
		"fx_disable":           "ct_none_bitmask",
		"a_vca_level":          "ct_decibel",
		"a_vca_velsense":       "ct_decibel_attenuation",
		"a_drift":              "ct_percent_oscdrift",
		"a_noisecol":           "ct_noise_color",
		"a_fm_depth":           "ct_decibel_fmdepth",
		"a_lowcut":             "ct_freq_hpf",
		"a_ws_type":            "ct_wstype",
		"a_ws_drive":           "ct_decibel_narrow_short_extendable",
		"b_portamento":         "ct_portatime",
		"b_ktrkroot":           "ct_midikey",
		"b_pbrange_dn":         "ct_pbdepth",
		"a_fm_switch":          "ct_fmconfig",
		"a_fb_config":          "ct_fbconfig",
		"scene_active":         "ct_scenesel",
	}
	for name, ct := range must {
		d, ok := ClassifyStream(name)
		if !ok || d.CT != ct {
			t.Fatalf("%s classified to %q (ok=%v), want %q", name, d.CT, ok, ct)
		}
	}
	// 459 real-capture stream name spellings must all classify.
	for _, name := range []string{
		"a_env1_attack", "a_env1_release_shape", "a_filter1_cutoff", "a_filter2_envmod",
		"a_osc1_octave", "a_osc1_pitch", "a_osc1_type", "a_lfo0_delay", "a_lfo0_hold",
		"a_lfo10_release", "a_pbrange_dn", "a_portamento", "b_lfo1_rate", "b_fm_depth",
		"b_ktrkroot", "a_noisecol", "a_ws_type", "polylimit", "fx_disable",
	} {
		if _, ok := ClassifyStream(name); !ok {
			t.Fatalf("459 capture stream %s must classify", name)
		}
	}
}
