package srcpreset

// controltypes_equivalence_test.go — card 467 equivalence gate. The compiled
// Go control-type table retired by the manifest-driven refactor is kept here
// as a test-only reference, mechanically extracted from the baseline
// controltypes.go@fb686521 by coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1/
// gen_equiv_test.py (no hand transcription). The manifest-compiled builtin
// table must classify the sampled corpus identically, and every legacy
// pattern must remain covered by at least one sample hitting exactly its
// family — a transcription slip in the manifest shows up here.

import (
	"fmt"
	"regexp"
	"testing"

	"vit-daw-agent/internal/instruments/adapters"
)

type legacyCTSpec struct {
	pattern string
	ct      string
	min     float64
	max     float64
	kind    CTKind
	policy  CTPolicy
	anchor  string
}

// legacyCTSpecs is the retired 465 compiled table (order preserved; first
// match wins).
var legacyCTSpecs = []legacyCTSpec{
	{pattern: "^(?i)(a|b)_env[12]_attack_shape$", ct: "ct_envshape_attack", min: 0, max: 2, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 939-943, v1.3.4 900-905); SurgePatch.cpp v1.3.4 513/523/541"},
	{pattern: "^(?i)(a|b)_env[12]_(decay|release)_shape$", ct: "ct_envshape", min: 0, max: 2, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 939-943, v1.3.4 900-905); SurgePatch.cpp v1.3.4 513/523/541"},
	{pattern: "^(?i)(a|b)_env[12]_mode$", ct: "ct_envmode", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 946-949, v1.3.4 907-912); SurgePatch.cpp v1.3.4 545-548"},
	{pattern: "^(?i)(a|b)_env[12]_(attack|decay|release)$", ct: "ct_envtime", min: -8, max: 5, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 809-819, v1.3.4 783-791); SurgePatch.cpp v1.3.4 508/518/532-536,601-619"},
	{pattern: "^(?i)(a|b)_env[12]_sustain$", ct: "ct_percent", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1044-1047, v1.3.4 1005-1008); SurgePatch.cpp v1.3.4 528"},
	{pattern: "^(?i)(a|b)_lfo\\d+_(delay|attack|hold|decay)$", ct: "ct_envtime", min: -8, max: 5, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 809-819, v1.3.4 783-791); SurgePatch.cpp v1.3.4 508/518/532-536,601-619"},
	{pattern: "^(?i)(a|b)_lfo\\d+_release$", ct: "ct_envtime_lfodecay", min: -8, max: 5, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 809-819, v1.3.4 783-791); SurgePatch.cpp v1.3.4 508/518/532-536,601-619"},
	{pattern: "^(?i)(a|b)_lfo\\d+_sustain$", ct: "ct_percent", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1044-1047, v1.3.4 1005-1008)"},
	{pattern: "^(?i)(a|b)_lfo\\d+_rate$", ct: "ct_lforate_deactivatable", min: -7, max: 9, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 852-855, v1.3.4 812-817); SurgePatch.cpp v1.3.4 565"},
	{pattern: "^(?i)(a|b)_lfo\\d+_deform$", ct: "ct_lfodeform", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1068-1070, v1.3.4 1029-1031); SurgePatch.cpp v1.3.4 583"},
	{pattern: "^(?i)(a|b)_lfo\\d+_shape$", ct: "ct_lfotype", min: 0, max: 9, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 958-961, v1.3.4 919-923); SurgePatch.cpp v1.3.4 559; n_lfo_types=10"},
	{pattern: "^(?i)(a|b)_lfo\\d+_trigmode$", ct: "ct_lfotrigmode", min: 0, max: 2, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 872-875, v1.3.4 833-837); SurgePatch.cpp v1.3.4 589; n_lfo_trigger_modes=3"},
	{pattern: "^(?i)(a|b)_lfo\\d+_phase$", ct: "ct_lfophaseshuffle", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1083-1086, v1.3.4 1044-1047); SurgePatch.cpp v1.3.4 570"},
	{pattern: "^(?i)(a|b)_lfo\\d+_magnitude$", ct: "ct_lfoamplitude", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040)"},
	{pattern: "^(?i)(a|b)_lfo\\d+_unipolar$", ct: "ct_bool_unipolar", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 594"},
	{pattern: "^(?i)(a|b)_filter[12]_cutoff$", ct: "ct_freq_audible_with_tunability", min: -60, max: 70, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 667-671, v1.3.4 639-647); SurgePatch.cpp v1.3.4 453"},
	{pattern: "^(?i)(a|b)_filter[12]_type$", ct: "ct_filtertype", min: 0, max: 34, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 976-979, v1.3.4 937-941); SurgePatch.cpp v1.3.4 440; sst::filters::num_filter_types-1=34 @sst-filters 9eb74b59"},
	{pattern: "^(?i)(a|b)_filter[12]_subtype$", ct: "ct_filtersubtype", min: 0, max: 15, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 982-985, v1.3.4 943-946); n_max_filter_subtypes=16"},
	{pattern: "^(?i)(a|b)_filter[12]_resonance$", ct: "ct_percent", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1044-1047, v1.3.4 1005-1008)"},
	{pattern: "^(?i)(a|b)_filter[12]_envmod$", ct: "ct_freq_mod", min: -96, max: 96, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 728-731, v1.3.4 702-706); SurgePatch.cpp v1.3.4 481"},
	{pattern: "^(?i)(a|b)_filter[12]_keytrack$", ct: "ct_percent_bipolar", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1097-1101, v1.3.4 1058-1061)"},
	{pattern: "^(?i)(a|b)_f[12]_cf_is_offset$", ct: "ct_bool_relative_switch", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 460"},
	{pattern: "^(?i)(a|b)_f[12]_link_resonance$", ct: "ct_bool_link_switch", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 473"},
	{pattern: "^(?i)(a|b)_f_balance$", ct: "ct_percent_bipolar", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1097-1101, v1.3.4 1058-1061)"},
	{pattern: "^(?i)(a|b)_feedback$", ct: "ct_filter_feedback", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1270-1274, v1.3.4 1216-1220); SurgePatch.cpp v1.3.4 406"},
	{pattern: "^(?i)(a|b)_osc\\d+_type$", ct: "ct_osctype", min: 0, max: 11, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 903-907, v1.3.4 864-869); SurgePatch.cpp v1.3.4 162; n_osc_types=12"},
	{pattern: "^(?i)(a|b)_osc\\d+_octave$", ct: "ct_pitch_octave", min: -3, max: 3, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 878-881, v1.3.4 839-843); SurgePatch.cpp v1.3.4 167"},
	{pattern: "^(?i)(a|b)_osc\\d+_pitch$", ct: "ct_pitch_semi7bp_absolutable", min: -7, max: 7, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 653-656, v1.3.4 631-635); SurgePatch.cpp v1.3.4 172"},
	{pattern: "^(?i)(a|b)_osc\\d+_(keytrack|retrigger)$", ct: "ct_bool_*", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 188/191"},
	{pattern: "^(?i)(a|b)_octave$", ct: "ct_pitch_octave", min: -3, max: 3, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 878-881, v1.3.4 839-843); SurgePatch.cpp v1.3.4 138"},
	{pattern: "^(?i)(a|b)_pitch$", ct: "ct_pitch_semi7bp", min: -7, max: 7, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 653-656, v1.3.4 631-635); SurgePatch.cpp v1.3.4 142"},
	{pattern: "^(?i)(a|b)_portamento$", ct: "ct_portatime", min: -8, max: 2, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 803-806, v1.3.4 777-781); SurgePatch.cpp v1.3.4 149"},
	{pattern: "^(?i)(a|b)_fm_depth$", ct: "ct_decibel_fmdepth", min: -48, max: 24, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 781-784, v1.3.4 755-760); SurgePatch.cpp v1.3.4 208"},
	{pattern: "^(?i)(a|b)_noisecol$", ct: "ct_noise_color", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1097-1101, v1.3.4 1058-1061)"},
	{pattern: "^(?i)(a|b)_ktrkroot$", ct: "ct_midikey", min: 0, max: 127, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 995-998, v1.3.4 956-960); SurgePatch.cpp v1.3.4 222"},
	{pattern: "^(?i)(a|b)_pbrange_(up|dn)$", ct: "ct_pbdepth", min: 0, max: 24, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 646-649, v1.3.4 625-630); SurgePatch.cpp v1.3.4 386/391"},
	{pattern: "^(?i)(a|b)_fm_switch$", ct: "ct_fmconfig", min: 0, max: 3, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 970-973, v1.3.4 931-934); SurgePatch.cpp v1.3.4 201; n_fm_routings=4"},
	{pattern: "^(?i)(a|b)_fb_config$", ct: "ct_fbconfig", min: 0, max: 7, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 964-967, v1.3.4 925-928); n_filter_configs=8"},
	{pattern: "^(?i)(a|b)_lowcut$", ct: "ct_freq_hpf", min: -72, max: 15, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 692-695, v1.3.4 666-670); SurgePatch.cpp v1.3.4 422"},
	{pattern: "^(?i)(a|b)_ws_type$", ct: "ct_wstype", min: 0, max: 42, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 988-991, v1.3.4 951-953); n_ws_types-1=42 @sst-waveshapers 42bfa678"},
	{pattern: "^(?i)(a|b)_ws_drive$", ct: "ct_decibel_narrow_short_extendable", min: -24, max: 24, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 790-793, v1.3.4 766-768); SurgePatch.cpp v1.3.4 431"},
	{pattern: "^(?i)(a|b)_drift$", ct: "ct_percent_oscdrift", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1044-1047, v1.3.4 1005-1008)"},
	{pattern: "^(?i)(a|b)_vca_level$", ct: "ct_decibel", min: -48, max: 48, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 756-759, v1.3.4 732-734)"},
	{pattern: "^(?i)(a|b)_vca_velsense$", ct: "ct_decibel_attenuation", min: -48, max: 0, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 763-766, v1.3.4 739-741); SurgePatch.cpp v1.3.4 401"},
	{pattern: "^(?i)(a|b)_send_fx_[1-4]$", ct: "ct_sendlevel", min: 0, max: 1.5874011517, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1295-1298, v1.3.4 1241-1245); SurgePatch.cpp v1.3.4 239"},
	{pattern: "^(?i)(a|b)_pan$", ct: "ct_percent_bipolar_pan", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1097-1101, v1.3.4 1058-1061)"},
	{pattern: "^(?i)(a|b)_pan2$", ct: "ct_percent_bipolar", min: -1, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1097-1101, v1.3.4 1058-1061)"},
	{pattern: "^(?i)(a|b)_volume$", ct: "ct_amplitude_clipper", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040); SurgePatch.cpp v1.3.4 225"},
	{pattern: "^(?i)(a|b)_level_o\\d+$", ct: "ct_amplitude", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040)"},
	{pattern: "^(?i)(a|b)_level_noise$", ct: "ct_amplitude", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040)"},
	{pattern: "^(?i)(a|b)_level_ring\\d+$", ct: "ct_amplitude_ringmod", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040)"},
	{pattern: "^(?i)(a|b)_level_pfg$", ct: "ct_decibel", min: -48, max: 48, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 756-759, v1.3.4 732-734)"},
	{pattern: "^(?i)(a|b)_mute_(o[123]|ring\\d+|noise)$", ct: "ct_bool_mute", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 262"},
	{pattern: "^(?i)(a|b)_solo_(o[123]|ring\\d+|noise)$", ct: "ct_bool_solo", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 891-894, v1.3.4 845-856); SurgePatch.cpp v1.3.4 267"},
	{pattern: "^(?i)(a|b)_route_(o[123]|ring\\d+|noise)$", ct: "ct_oscroute", min: 0, max: 2, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 933-936, v1.3.4 894-898); SurgePatch.cpp v1.3.4 272"},
	{pattern: "^(?i)volume_fx[1-4]$", ct: "ct_amplitude", min: 0, max: 1, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 1077-1080, v1.3.4 1038-1040)"},
	{pattern: "^(?i)volume$", ct: "ct_decibel_attenuation_clipper", min: -48, max: 0, kind: KindFloat, policy: PolicyRange, anchor: "Parameter.cpp(main 763-766, v1.3.4 739-741); SurgePatch.cpp v1.3.4 69"},
	{pattern: "^(?i)fx\\d+_type$", ct: "ct_fxtype", min: 0, max: 29, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 919-923, v1.3.4 880-885); n_fx_types=30"},
	{pattern: "^(?i)fx_disable$", ct: "ct_none_bitmask", min: 0, max: 0, kind: KindEnum, policy: PolicyBitmask, anchor: "SurgePatch.cpp v1.3.4 87-88: hidden ct_none int, disabled-FX bitmask (observed fxp 32) - non-linear"},
	{pattern: "^(?i)fx_bypass$", ct: "ct_fxbypass", min: 0, max: 3, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 927-931, v1.3.4 888-893); SurgePatch.cpp v1.3.4 93; n_fx_bypass=4"},
	{pattern: "^(?i)scenemode$", ct: "ct_scenemode", min: 0, max: 3, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 1014-1017, v1.3.4 974-978); n_scene_modes=4"},
	{pattern: "^(?i)polymode$", ct: "ct_polymode", min: 0, max: 5, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 1020-1023, v1.3.4 980-984); n_play_modes=6"},
	{pattern: "^(?i)polylimit$", ct: "ct_polylimit", min: 2, max: 64, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 1026-1029, v1.3.4 986-990)"},
	{pattern: "^(?i)splitkey$", ct: "ct_midikey_or_channel", min: 0, max: 127, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 995-998, v1.3.4 956-960); SurgePatch.cpp v1.3.4 222"},
	{pattern: "^(?i)character$", ct: "ct_character", min: 0, max: 2, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 1104-1107, v1.3.4 1064-1068)"},
	{pattern: "^(?i)scene_active$", ct: "ct_scenesel", min: 0, max: 1, kind: KindEnum, policy: PolicyRange, anchor: "Parameter.cpp(main 1032-1035, v1.3.4 992-996)"},
}

var legacyREs = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(legacyCTSpecs))
	for i, s := range legacyCTSpecs {
		out[i] = regexp.MustCompile(s.pattern)
	}
	return out
}()

// legacyClassify replicates the retired table's first-match-wins classify.
func legacyClassify(name string) (CTDomain, bool) {
	for i, re := range legacyREs {
		if re.MatchString(name) {
			s := legacyCTSpecs[i]
			return CTDomain{CT: s.ct, Min: s.min, Max: s.max, Kind: s.kind, Policy: s.policy, Anchor: s.anchor}, true
		}
	}
	return CTDomain{}, false
}

// legacySamples covers every legacy pattern (regex-syntax subset expander:
// alternation groups, char classes, \\d+).
var legacySamples = map[string][]string{
	"^(?i)(a|b)_env[12]_attack_shape$": {"a_env1_attack_shape", "a_env2_attack_shape", "b_env1_attack_shape", "b_env2_attack_shape"},
	"^(?i)(a|b)_env[12]_(decay|release)_shape$": {"a_env1_decay_shape", "a_env1_release_shape", "a_env2_decay_shape", "a_env2_release_shape", "b_env1_decay_shape", "b_env1_release_shape", "b_env2_decay_shape", "b_env2_release_shape"},
	"^(?i)(a|b)_env[12]_mode$": {"a_env1_mode", "a_env2_mode", "b_env1_mode", "b_env2_mode"},
	"^(?i)(a|b)_env[12]_(attack|decay|release)$": {"a_env1_attack", "a_env1_decay", "a_env1_release", "a_env2_attack", "a_env2_decay", "a_env2_release", "b_env1_attack", "b_env1_decay", "b_env1_release", "b_env2_attack", "b_env2_decay", "b_env2_release"},
	"^(?i)(a|b)_env[12]_sustain$": {"a_env1_sustain", "a_env2_sustain", "b_env1_sustain", "b_env2_sustain"},
	"^(?i)(a|b)_lfo\\d+_(delay|attack|hold|decay)$": {"a_lfo1_delay", "a_lfo1_attack", "a_lfo1_hold", "a_lfo1_decay", "a_lfo12_delay", "a_lfo12_attack", "a_lfo12_hold", "a_lfo12_decay", "a_lfo0_delay", "a_lfo0_attack", "a_lfo0_hold", "a_lfo0_decay", "b_lfo1_delay", "b_lfo1_attack", "b_lfo1_hold", "b_lfo1_decay"},
	"^(?i)(a|b)_lfo\\d+_release$": {"a_lfo1_release", "a_lfo12_release", "a_lfo0_release", "b_lfo1_release", "b_lfo12_release", "b_lfo0_release"},
	"^(?i)(a|b)_lfo\\d+_sustain$": {"a_lfo1_sustain", "a_lfo12_sustain", "a_lfo0_sustain", "b_lfo1_sustain", "b_lfo12_sustain", "b_lfo0_sustain"},
	"^(?i)(a|b)_lfo\\d+_rate$": {"a_lfo1_rate", "a_lfo12_rate", "a_lfo0_rate", "b_lfo1_rate", "b_lfo12_rate", "b_lfo0_rate"},
	"^(?i)(a|b)_lfo\\d+_deform$": {"a_lfo1_deform", "a_lfo12_deform", "a_lfo0_deform", "b_lfo1_deform", "b_lfo12_deform", "b_lfo0_deform"},
	"^(?i)(a|b)_lfo\\d+_shape$": {"a_lfo1_shape", "a_lfo12_shape", "a_lfo0_shape", "b_lfo1_shape", "b_lfo12_shape", "b_lfo0_shape"},
	"^(?i)(a|b)_lfo\\d+_trigmode$": {"a_lfo1_trigmode", "a_lfo12_trigmode", "a_lfo0_trigmode", "b_lfo1_trigmode", "b_lfo12_trigmode", "b_lfo0_trigmode"},
	"^(?i)(a|b)_lfo\\d+_phase$": {"a_lfo1_phase", "a_lfo12_phase", "a_lfo0_phase", "b_lfo1_phase", "b_lfo12_phase", "b_lfo0_phase"},
	"^(?i)(a|b)_lfo\\d+_magnitude$": {"a_lfo1_magnitude", "a_lfo12_magnitude", "a_lfo0_magnitude", "b_lfo1_magnitude", "b_lfo12_magnitude", "b_lfo0_magnitude"},
	"^(?i)(a|b)_lfo\\d+_unipolar$": {"a_lfo1_unipolar", "a_lfo12_unipolar", "a_lfo0_unipolar", "b_lfo1_unipolar", "b_lfo12_unipolar", "b_lfo0_unipolar"},
	"^(?i)(a|b)_filter[12]_cutoff$": {"a_filter1_cutoff", "a_filter2_cutoff", "b_filter1_cutoff", "b_filter2_cutoff"},
	"^(?i)(a|b)_filter[12]_type$": {"a_filter1_type", "a_filter2_type", "b_filter1_type", "b_filter2_type"},
	"^(?i)(a|b)_filter[12]_subtype$": {"a_filter1_subtype", "a_filter2_subtype", "b_filter1_subtype", "b_filter2_subtype"},
	"^(?i)(a|b)_filter[12]_resonance$": {"a_filter1_resonance", "a_filter2_resonance", "b_filter1_resonance", "b_filter2_resonance"},
	"^(?i)(a|b)_filter[12]_envmod$": {"a_filter1_envmod", "a_filter2_envmod", "b_filter1_envmod", "b_filter2_envmod"},
	"^(?i)(a|b)_filter[12]_keytrack$": {"a_filter1_keytrack", "a_filter2_keytrack", "b_filter1_keytrack", "b_filter2_keytrack"},
	"^(?i)(a|b)_f[12]_cf_is_offset$": {"a_f1_cf_is_offset", "a_f2_cf_is_offset", "b_f1_cf_is_offset", "b_f2_cf_is_offset"},
	"^(?i)(a|b)_f[12]_link_resonance$": {"a_f1_link_resonance", "a_f2_link_resonance", "b_f1_link_resonance", "b_f2_link_resonance"},
	"^(?i)(a|b)_f_balance$": {"a_f_balance", "b_f_balance"},
	"^(?i)(a|b)_feedback$": {"a_feedback", "b_feedback"},
	"^(?i)(a|b)_osc\\d+_type$": {"a_osc1_type", "a_osc12_type", "a_osc0_type", "b_osc1_type", "b_osc12_type", "b_osc0_type"},
	"^(?i)(a|b)_osc\\d+_octave$": {"a_osc1_octave", "a_osc12_octave", "a_osc0_octave", "b_osc1_octave", "b_osc12_octave", "b_osc0_octave"},
	"^(?i)(a|b)_osc\\d+_pitch$": {"a_osc1_pitch", "a_osc12_pitch", "a_osc0_pitch", "b_osc1_pitch", "b_osc12_pitch", "b_osc0_pitch"},
	"^(?i)(a|b)_osc\\d+_(keytrack|retrigger)$": {"a_osc1_keytrack", "a_osc1_retrigger", "a_osc12_keytrack", "a_osc12_retrigger", "a_osc0_keytrack", "a_osc0_retrigger", "b_osc1_keytrack", "b_osc1_retrigger", "b_osc12_keytrack", "b_osc12_retrigger", "b_osc0_keytrack", "b_osc0_retrigger"},
	"^(?i)(a|b)_octave$": {"a_octave", "b_octave"},
	"^(?i)(a|b)_pitch$": {"a_pitch", "b_pitch"},
	"^(?i)(a|b)_portamento$": {"a_portamento", "b_portamento"},
	"^(?i)(a|b)_fm_depth$": {"a_fm_depth", "b_fm_depth"},
	"^(?i)(a|b)_noisecol$": {"a_noisecol", "b_noisecol"},
	"^(?i)(a|b)_ktrkroot$": {"a_ktrkroot", "b_ktrkroot"},
	"^(?i)(a|b)_pbrange_(up|dn)$": {"a_pbrange_up", "a_pbrange_dn", "b_pbrange_up", "b_pbrange_dn"},
	"^(?i)(a|b)_fm_switch$": {"a_fm_switch", "b_fm_switch"},
	"^(?i)(a|b)_fb_config$": {"a_fb_config", "b_fb_config"},
	"^(?i)(a|b)_lowcut$": {"a_lowcut", "b_lowcut"},
	"^(?i)(a|b)_ws_type$": {"a_ws_type", "b_ws_type"},
	"^(?i)(a|b)_ws_drive$": {"a_ws_drive", "b_ws_drive"},
	"^(?i)(a|b)_drift$": {"a_drift", "b_drift"},
	"^(?i)(a|b)_vca_level$": {"a_vca_level", "b_vca_level"},
	"^(?i)(a|b)_vca_velsense$": {"a_vca_velsense", "b_vca_velsense"},
	"^(?i)(a|b)_send_fx_[1-4]$": {"a_send_fx_1", "a_send_fx_2", "a_send_fx_3", "a_send_fx_4", "b_send_fx_1", "b_send_fx_2", "b_send_fx_3", "b_send_fx_4"},
	"^(?i)(a|b)_pan$": {"a_pan", "b_pan"},
	"^(?i)(a|b)_pan2$": {"a_pan2", "b_pan2"},
	"^(?i)(a|b)_volume$": {"a_volume", "b_volume"},
	"^(?i)(a|b)_level_o\\d+$": {"a_level_o1", "a_level_o12", "a_level_o0", "b_level_o1", "b_level_o12", "b_level_o0"},
	"^(?i)(a|b)_level_noise$": {"a_level_noise", "b_level_noise"},
	"^(?i)(a|b)_level_ring\\d+$": {"a_level_ring1", "a_level_ring12", "a_level_ring0", "b_level_ring1", "b_level_ring12", "b_level_ring0"},
	"^(?i)(a|b)_level_pfg$": {"a_level_pfg", "b_level_pfg"},
	"^(?i)(a|b)_mute_(o[123]|ring\\d+|noise)$": {"a_mute_o1", "a_mute_o2", "a_mute_o3", "a_mute_ring1", "a_mute_ring12", "a_mute_ring0", "a_mute_noise", "b_mute_o1", "b_mute_o2", "b_mute_o3", "b_mute_ring1", "b_mute_ring12", "b_mute_ring0", "b_mute_noise"},
	"^(?i)(a|b)_solo_(o[123]|ring\\d+|noise)$": {"a_solo_o1", "a_solo_o2", "a_solo_o3", "a_solo_ring1", "a_solo_ring12", "a_solo_ring0", "a_solo_noise", "b_solo_o1", "b_solo_o2", "b_solo_o3", "b_solo_ring1", "b_solo_ring12", "b_solo_ring0", "b_solo_noise"},
	"^(?i)(a|b)_route_(o[123]|ring\\d+|noise)$": {"a_route_o1", "a_route_o2", "a_route_o3", "a_route_ring1", "a_route_ring12", "a_route_ring0", "a_route_noise", "b_route_o1", "b_route_o2", "b_route_o3", "b_route_ring1", "b_route_ring12", "b_route_ring0", "b_route_noise"},
	"^(?i)volume_fx[1-4]$": {"volume_fx1", "volume_fx2", "volume_fx3", "volume_fx4"},
	"^(?i)volume$": {"volume"},
	"^(?i)fx\\d+_type$": {"fx1_type", "fx12_type", "fx0_type"},
	"^(?i)fx_disable$": {"fx_disable"},
	"^(?i)fx_bypass$": {"fx_bypass"},
	"^(?i)scenemode$": {"scenemode"},
	"^(?i)polymode$": {"polymode"},
	"^(?i)polylimit$": {"polylimit"},
	"^(?i)splitkey$": {"splitkey"},
	"^(?i)character$": {"character"},
	"^(?i)scene_active$": {"scene_active"},
}

// trickyNames probe rule-order-sensitive overlaps (shape before time,
// bitmask before bypass, fx volume before master volume, scene before mode).
var trickyNames = []string{
	"a_env1_attack_shape", "a_env1_attack", "a_env1_release_shape",
	"a_lfo0_release", "a_lfo0_decay", "volume_fx1", "volume",
	"fx_disable", "fx_bypass", "scene_active", "scenemode", "polymode",
	"a_fb_config", "a_feedback", "a_f2_cf_is_offset", "a_send_fx_2",
	"a_mute_o1", "a_solo_ring12", "a_route_noise", "b_level_pfg",
	"a_level_ring23", "splitkey", "character", "a_ktrkroot",
	"a_filter1_keytrack", "b_pan2", "a_osc1_pitch", "a_pitch",
	"a_octave", "a_osc2_octave", "a_drift", "a_vca_velsense",
}

// negativeSpace must stay unclassified in BOTH tables (dynamic ct_none
// boundary families, out-of-shape indices, unknown names).
var negativeSpace = []string{
	"a_osc1_param1", "a_osc1_param3", "b_osc3_param7", "fx1_p1", "fx8_p9",
	"a_filter3_cutoff", "volume_fx5", "volume_fx0", "a_env3_attack",
	"zzz_unknown", "c_level_o1", "fxp1_type", "a_send_fx_5", "b_osc_type",
	"a_route_o4", "a_mute_bass", "a_lfoX_rate",
}

func sameDomain(a, b CTDomain, what string) error {
	if a.CT != b.CT || a.Min != b.Min || a.Max != b.Max || a.Kind != b.Kind || a.Policy != b.Policy {
		return fmt.Errorf("%s: legacy %+v != manifest %+v", what, a, b)
	}
	return nil
}

// TestManifestTableEquivalenceToLegacyCompiled is the core 467 gate: for
// every generated sample, tricky name and negative-space name, the manifest
// table and the retired compiled table must agree exactly.
func TestManifestTableEquivalenceToLegacyCompiled(t *testing.T) {
	manifestTable := builtinTable
	if manifestTable == nil || manifestTable.Len() != len(legacyCTSpecs) {
		t.Fatalf("manifest table len=%d, legacy=%d", manifestTable.Len(), len(legacyCTSpecs))
	}
	check := func(name string) {
		lg, lok := legacyClassify(name)
		mf, mok := manifestTable.Classify(name)
		if lok != mok {
			t.Fatalf("%q: legacy ok=%v manifest ok=%v", name, lok, mok)
		}
		if lok {
			if err := sameDomain(lg, mf, name); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, names := range legacySamples {
		for _, name := range names {
			check(name)
		}
	}
	for _, name := range trickyNames {
		check(name)
	}
	for _, name := range negativeSpace {
		if _, ok := legacyClassify(name); ok {
			t.Fatalf("%q must be unclassified by the legacy table", name)
		}
		if _, ok := manifestTable.Classify(name); ok {
			t.Fatalf("%q must be unclassified by the manifest table", name)
		}
	}
}

// TestEveryLegacyPatternCoveredByManifest: each retired pattern must survive
// into the manifest table with identical spec, and at least one generated
// sample must classify into exactly that family (coverage against dropped or
// reordered entries).
func TestEveryLegacyPatternCoveredByManifest(t *testing.T) {
	manifestSpecs := builtinTable.Specs()
	byPattern := map[string]adapters.ControlType{}
	for _, spec := range manifestSpecs {
		byPattern[spec.Pattern] = spec
	}
	for i, lg := range legacyCTSpecs {
		spec, ok := byPattern[lg.pattern]
		if !ok {
			t.Fatalf("legacy pattern %d %q missing from manifest table", i, lg.pattern)
		}
		if spec.CT != lg.ct || spec.Min != lg.min || spec.Max != lg.max || spec.Kind != lg.kind || spec.Policy != lg.policy {
			t.Fatalf("manifest spec drift on %q: %+v != %+v", lg.pattern, spec, lg)
		}
		hit := false
		for _, name := range legacySamples[lg.pattern] {
			d, ok := builtinTable.Classify(name)
			if ok && d.CT == lg.ct {
				hit = true
			}
		}
		if !hit {
			t.Fatalf("pattern %q (%s) has no sample reaching its own family", lg.pattern, lg.ct)
		}
	}
	// Order matters (first match wins): the manifest must preserve the legacy
	// declaration order exactly.
	for i, spec := range manifestSpecs {
		if spec.Pattern != legacyCTSpecs[i].pattern {
			t.Fatalf("manifest order drift at %d: %q != %q", i, spec.Pattern, legacyCTSpecs[i].pattern)
		}
	}
}

// TestManifestAliasesPinnedSpotEntries: the 459 alias table must ride into
// the manifest unchanged (spot pins + count).
func TestManifestAliasesPinnedSpotEntries(t *testing.T) {
	m := adapters.BuiltinManifest("surge-xt")
	aliases := m.AliasMap()
	if len(aliases) != 290 {
		t.Fatalf("aliases=%d want 290", len(aliases))
	}
	pins := map[string]string{
		"a_env1_attack": "2005836581",
		"a_env1_attack_shape": "2058397191",
		"a_env1_decay": "1798853437",
		"a_env1_sustain": "874858726",
	}
	for stream, target := range pins {
		if got := aliases[stream]; got != target {
			t.Fatalf("alias %q = %q, want %q", stream, got, target)
		}
	}
}
