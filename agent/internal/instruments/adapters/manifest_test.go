package adapters

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The embedded Surge manifest is the card 467 first entry: it must load,
// fully validate, and carry the compiled 459/465 research into table form.
func TestEmbeddedSurgeManifestLoadsAndValidates(t *testing.T) {
	manifests, err := EmbeddedManifests()
	if err != nil {
		t.Fatalf("embedded manifests: %v", err)
	}
	var surge *Manifest
	for _, m := range manifests {
		if m.Identity.Identifier == "surge-xt" {
			surge = m
		}
	}
	if surge == nil {
		t.Fatalf("embedded surge-xt manifest missing (loaded %d manifests)", len(manifests))
	}
	if got := len(surge.SurfaceMap.ControlTypes); got != 66 {
		t.Fatalf("surge control types = %d, want 66 (mechanical extraction of the 465 compiled table)", got)
	}
	if got := len(surge.SurfaceMap.Aliases); got != 290 {
		t.Fatalf("surge aliases = %d, want 290 (459 real-stack bridge coverage table)", got)
	}
	if got := len(surge.SurfaceMap.DynamicFamilies); got != 2 {
		t.Fatalf("surge dynamic families = %d, want 2 (osc#_param#, fx#_p#)", got)
	}
	if surge.Table() == nil || surge.Table().Len() != 66 {
		t.Fatalf("compiled table must carry 66 rules, got %v", surge.Table())
	}
	if surge.PresetChannel.Loader != LoaderTranscribe || surge.PresetChannel.PresetFormat != "fxp" {
		t.Fatalf("preset channel = %+v", surge.PresetChannel)
	}
	if surge.Health.RenderActivity != RenderVerifiedAlive {
		t.Fatalf("health.render_activity = %q, want verified_alive", surge.Health.RenderActivity)
	}
	if surge.Provenance.Author == "" || surge.Provenance.Source == "" {
		t.Fatalf("provenance must be attributed: %+v", surge.Provenance)
	}
	if len(surge.Families) == 0 {
		t.Fatal("families must not be empty")
	}
}

func TestSurgeManifestTableSpotClassification(t *testing.T) {
	manifests, err := EmbeddedManifests()
	if err != nil {
		t.Fatalf("embedded manifests: %v", err)
	}
	var surge *Manifest
	for _, m := range manifests {
		if m.Identity.Identifier == "surge-xt" {
			surge = m
		}
	}
	cases := []struct {
		name string
		want string
		min  float64
		max  float64
	}{
		{"a_filter1_cutoff", "ct_freq_audible_with_tunability", -60, 70},
		{"a_env1_attack", "ct_envtime", -8, 5},
		{"b_lfo2_rate", "ct_lforate_deactivatable", -7, 9},
		{"volume", "ct_decibel_attenuation_clipper", -48, 0},
		{"polylimit", "ct_polylimit", 2, 64},
		{"fx_disable", "ct_none_bitmask", 0, 0},
		{"a_osc1_type", "ct_osctype", 0, 11},
	}
	for _, c := range cases {
		d, ok := surge.Table().Classify(c.name)
		if !ok {
			t.Fatalf("%q must classify (table order first-match-wins)", c.name)
		}
		if d.CT != c.want || d.Min != c.min || d.Max != c.max {
			t.Fatalf("%q classified to %s [%g,%g], want %s [%g,%g]", c.name, d.CT, d.Min, d.Max, c.want, c.min, c.max)
		}
	}
	// The declared dynamic families must stay unclassified (honest boundary).
	for _, name := range []string{"a_osc1_param3", "a_osc1_param3_value", "fx1_p1", "b_osc2_param7"} {
		if d, ok := surge.Table().Classify(name); ok {
			t.Fatalf("%q must NOT statically classify (dynamic ct_none boundary), got %+v", name, d)
		}
	}
}

// testManifest builds a valid minimal manifest; mutate adjusts it before the
// version hash is computed, so identity edits stay self-consistent (valid by
// construction). Use testManifestTampered for tamper tests.
func testManifest(t *testing.T, mutate func(*Manifest)) []byte {
	return testManifestImpl(t, mutate, true)
}

// testManifestTampered computes the hash for the pristine identity, then
// applies mutate — simulating a manifest edited after signing.
func testManifestTampered(t *testing.T, mutate func(*Manifest)) []byte {
	return testManifestImpl(t, mutate, false)
}

func testManifestImpl(t *testing.T, mutate func(*Manifest), rehash bool) []byte {
	t.Helper()
	m := Manifest{
		SchemaVersion: 1,
		Identity: Identity{
			Identifier:    "test-synth",
			DisplayName:   "Test Synth",
			Vendor:        "Test Vendor",
			PluginVersion: "1.0.0",
			Format:        "vst3",
		},
		PresetChannel: PresetChannel{Loader: LoaderTranscribe, PresetFormat: "tsl", Transcript: "test-preset-v1"},
		SurfaceMap: SurfaceMap{
			Matching: "token-canonical-v1",
			ControlTypes: []ControlType{
				{Pattern: `^(?i)test_param$`, CT: "ct_test", Min: 0, Max: 1, Kind: KindFloat, Policy: PolicyRange, Anchor: "test anchor"},
			},
		},
		Families:       []string{"piano"},
		RangeCharacter: RangeCharacter{Range: "full_gm"},
		Health:         Health{RenderActivity: RenderUnverified},
		Provenance:     Provenance{Author: "tester", Source: "test run", Created: "2026-11-21"},
	}
	if rehash {
		if mutate != nil {
			mutate(&m)
		}
	}
	m.Identity.VersionHash = ComputeVersionHash(m.Identity.Identifier, m.Identity.Vendor, m.Identity.PluginVersion)
	if !rehash && mutate != nil {
		mutate(&m)
	}
	data, err := json.Marshal(&m)
	if err != nil {
		t.Fatalf("marshal test manifest: %v", err)
	}
	return data
}

func mustParse(t *testing.T, data []byte) *Manifest {
	t.Helper()
	m, err := ParseManifest(data)
	if err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	return m
}

func wantErr(t *testing.T, data []byte, fragment string) {
	t.Helper()
	_, err := ParseManifest(data)
	if err == nil {
		t.Fatalf("expected validation error containing %q, got none", fragment)
	}
	if !strings.Contains(err.Error(), fragment) {
		t.Fatalf("validation error %q must mention %q", err.Error(), fragment)
	}
}

func TestValidateFailClosedSurface(t *testing.T) {
	t.Run("bad schema version", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SchemaVersion = 2 }), "unsupported schema_version")
	})
	t.Run("non-canonical identifier", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.Identity.Identifier = "Test Synth" }), "not canonical")
	})
	t.Run("tampered identity fails hash self-check", func(t *testing.T) {
		// Hash computed for 1.0.0 but plugin_version edited afterwards — the
		// manifest must not load (载入即校验).
		wantErr(t, testManifestTampered(t, func(m *Manifest) { m.Identity.PluginVersion = "1.2.0" }), "version_hash mismatch")
	})
	t.Run("unknown loader", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.PresetChannel.Loader = "guess" }), "preset_channel.loader")
	})
	t.Run("transcribe without format", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.PresetChannel.PresetFormat = "" }), "transcribe loader requires")
	})
	t.Run("empty matching", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SurfaceMap.Matching = "" }), "matching")
	})
	t.Run("non-stream alias key", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SurfaceMap.Aliases = map[string]string{"Bad Name": "p1"} }), "stream key")
	})
	t.Run("duplicate alias target", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) {
			m.SurfaceMap.Aliases = map[string]string{"a_x": "p1", "b_x": "p1"}
		}), "same target")
	})
	t.Run("empty control types", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SurfaceMap.ControlTypes = nil }), "must not be empty")
	})
	t.Run("uncompilable pattern", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) {
			m.SurfaceMap.ControlTypes[0].Pattern = `^(?i)test_param$[`
		}), "does not compile")
	})
	t.Run("degenerate domain without bitmask", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SurfaceMap.ControlTypes[0].Min = 1 }), "degenerate domain")
	})
	t.Run("bitmask may pin min==max", func(t *testing.T) {
		m := mustParse(t, testManifest(t, func(m *Manifest) {
			m.SurfaceMap.ControlTypes[0].Policy = PolicyBitmask
		}))
		d, ok := m.Table().Classify("test_param")
		if !ok || d.Policy != PolicyBitmask {
			t.Fatalf("bitmask entry must classify: %+v ok=%v", d, ok)
		}
	})
	t.Run("missing anchor", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.SurfaceMap.ControlTypes[0].Anchor = "" }), "anchor")
	})
	t.Run("unknown behavior in dynamic family", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) {
			m.SurfaceMap.DynamicFamilies = []DynamicFamily{{Pattern: `^x$`, Reason: "dynamic", Behavior: "guess_it"}}
		}), "behavior")
	})
	t.Run("bad family tag", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.Families = []string{"Piano!"} }), "family token")
	})
	t.Run("bad render activity", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.Health.RenderActivity = "sounds_fine" }), "render_activity")
	})
	t.Run("missing provenance", func(t *testing.T) {
		wantErr(t, testManifest(t, func(m *Manifest) { m.Provenance.Author = "" }), "provenance")
	})
	t.Run("unknown top-level field rejected", func(t *testing.T) {
		var raw map[string]any
		if err := json.Unmarshal(testManifest(t, nil), &raw); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		raw["secret_content"] = "vendor preset bytes"
		data, _ := json.Marshal(raw)
		wantErr(t, data, "unknown field")
	})
}

func TestNormalizeIdentifier(t *testing.T) {
	cases := map[string]string{
		"Surge XT":         "surge-xt",
		"surge xt":         "surge-xt",
		"FabFilter One":    "fabfilter-one",
		"Surge XT Effects": "surge-xt-effects",
		"surge-xt":         "surge-xt",
		"  Pianoteq  8 ":   "pianoteq-8",
		"Multi---Space":    "multi-space",
		"":                 "",
	}
	for in, want := range cases {
		if got := NormalizeIdentifier(in); got != want {
			t.Fatalf("NormalizeIdentifier(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRegistrySelectAndVersionGate(t *testing.T) {
	m := mustParse(t, testManifest(t, nil))
	r, err := NewRegistry([]*Manifest{m})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}

	// Unknown plugin → unknown (preset-level tasks route to the manifest flow).
	res := r.Select("Totally Other Plugin", "1.0.0")
	if res.Status != MatchUnknown || res.Manifest != nil {
		t.Fatalf("unknown plugin must be unknown, got %+v", res)
	}

	// By identifier, exact version.
	res = r.Select("test-synth", "1.0.0")
	if res.Status != MatchExact || !res.VersionChecked || res.Manifest == nil {
		t.Fatalf("exact select failed: %+v", res)
	}

	// By display name, unreported version → exact but honestly unchecked.
	res = r.Select("Test Synth", "")
	if res.Status != MatchExact || res.VersionChecked {
		t.Fatalf("unreported version must be exact+unchecked, got %+v", res)
	}

	// Version drift → mismatch + surface-diff reconcile stub.
	res = r.Select("test-synth", "2.0.0")
	if res.Status != MatchVersionMismatch || !res.VersionChecked {
		t.Fatalf("version drift must mismatch, got %+v", res)
	}
	if !res.Reconcile.Required || res.Reconcile.Mode != ReconcileSurfaceDiffReview || res.Reconcile.Note == "" {
		t.Fatalf("mismatch must carry the reconcile stub: %+v", res.Reconcile)
	}
}

func TestRegistryMachineLocalOverride(t *testing.T) {
	m := mustParse(t, testManifest(t, nil))
	r, err := NewRegistry([]*Manifest{m})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}

	// Missing override dir must not be mistaken for an empty override set.
	if err := r.RegisterDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("missing override dir must error")
	}

	// A machine-local manifest for the same identifier with a bumped version
	// replaces the built-in (override semantics; hash recomputed for the new
	// identity triple so it validates).
	dir := t.TempDir()
	local := testManifest(t, func(mm *Manifest) { mm.Identity.PluginVersion = "9.9.9" })
	if err := os.WriteFile(filepath.Join(dir, "test-synth.manifest.json"), local, 0o644); err != nil {
		t.Fatalf("write override: %v", err)
	}
	if err := r.RegisterDir(dir); err != nil {
		t.Fatalf("register override dir: %v", err)
	}
	res := r.Select("test-synth", "9.9.9")
	if res.Status != MatchExact || res.Manifest.Identity.PluginVersion != "9.9.9" {
		t.Fatalf("override must replace the built-in, got %+v", res)
	}

	// An invalid override manifest fails the whole registration (载入即校验).
	bad := testManifestTampered(t, func(mm *Manifest) { mm.Identity.PluginVersion = "8.8.8" }) // stale hash
	if err := os.WriteFile(filepath.Join(dir, "broken.manifest.json"), bad, 0o644); err != nil {
		t.Fatalf("write broken override: %v", err)
	}
	if err := r.RegisterDir(dir); err == nil {
		t.Fatal("invalid override manifest must fail registration")
	}
}

func TestDefaultRegistryLoadsBuiltins(t *testing.T) {
	t.Setenv(manifestDirEnv, "")
	r, err := DefaultRegistry()
	if err != nil {
		t.Fatalf("default registry: %v", err)
	}
	ids := r.Identifiers()
	if len(ids) != 3 {
		t.Fatalf("built-in identifiers = %v, want the 3 embedded manifests", ids)
	}
	if ids[0] != "fabfilter-one" || ids[1] != "fabfilter-twin-3" || ids[2] != "surge-xt" {
		t.Fatalf("built-in identifiers = %v, want [fabfilter-one fabfilter-twin-3 surge-xt]", ids)
	}
	if res := r.Select("Surge XT", "1.3.4"); res.Status != MatchExact {
		t.Fatalf("surge-xt select with reported 1.3.4 must be exact, got %+v", res)
	}
	if res := r.Select("FabFilter One", "3.3.7.42"); res.Status != MatchExact {
		t.Fatalf("fabfilter-one select with reported 3.3.7.42 must be exact, got %+v", res)
	}
	if res := r.Select("FabFilter Twin 3", "3.0.2.61"); res.Status != MatchExact {
		t.Fatalf("fabfilter-twin-3 select with reported 3.0.2.61 must be exact, got %+v", res)
	}
}

// The FabFilter manifests are card 468 skeletons: schema-valid, parser-coupled
// via the slot_NNNN stream convention, with the surface aliases deliberately
// empty until the lead real-stack surface capture (466 F1/F2 legs) fills them.
func TestEmbeddedFabFilterManifestsSkeletons(t *testing.T) {
	one := BuiltinManifest("fabfilter-one")
	twin := BuiltinManifest("fabfilter-twin-3")

	if one.PresetChannel.Loader != LoaderTranscribe || one.PresetChannel.PresetFormat != "ffp" {
		t.Fatalf("one preset channel = %+v", one.PresetChannel)
	}
	if twin.PresetChannel.Loader != LoaderTranscribe || twin.PresetChannel.PresetFormat != "ffp" {
		t.Fatalf("twin3 preset channel = %+v", twin.PresetChannel)
	}
	// Red line: manifests are pure interface descriptions — no vendor preset
	// content. The skeletons ship with zero aliases (surface capture pending).
	if len(one.SurfaceMap.Aliases) != 0 || len(twin.SurfaceMap.Aliases) != 0 {
		t.Fatalf("skeleton manifests must ship without aliases (surface capture pending), got %d/%d",
			len(one.SurfaceMap.Aliases), len(twin.SurfaceMap.Aliases))
	}
	// One: the single evidence-anchored identity entry covers every slot.
	if got := len(one.SurfaceMap.ControlTypes); got != 1 {
		t.Fatalf("one control types = %d, want 1 (ct_ffp_normalized identity)", got)
	}
	d, ok := one.Table().Classify("slot_0000")
	if !ok || d.CT != "ct_ffp_normalized" || d.Min != 0 || d.Max != 1 {
		t.Fatalf("one slot_0000 classification = %+v ok=%v", d, ok)
	}
	if d2, ok := one.Table().Classify("slot_0031"); !ok || d2.CT != "ct_ffp_normalized" {
		t.Fatalf("one slot_0031 (32-layout increment range) must classify for the identity gate, ok=%v", ok)
	}
	// Twin 3: the 468-scan identity class (740 slots, machine-generated
	// slot list) plus the two 466 full-integer-coverage enum classes.
	if got := len(twin.SurfaceMap.ControlTypes); got != 3 {
		t.Fatalf("twin3 control types = %d, want 3 (identity740 + enum8 + enum11)", got)
	}
	for _, name := range []string{"slot_0006", "slot_0011", "slot_1286"} {
		d, ok := twin.Table().Classify(name)
		if !ok || d.CT != "ct_ffp_normalized_identity" || d.Min != 0 || d.Max != 1 {
			t.Fatalf("%s must classify to ct_ffp_normalized_identity [0,1], got %+v ok=%v", name, d, ok)
		}
	}
	// The identity list must NOT swallow enum/internal slots (idx 740 is an
	// enum-candidate slot; 165 internal_other slots stay legacy row-domain
	// pending F2).
	for _, name := range []string{"slot_0000", "slot_0001", "slot_0004", "slot_0740", "slot_0146", "slot_1287"} {
		if d, ok := twin.Table().Classify(name); ok && d.CT == "ct_ffp_normalized_identity" {
			t.Fatalf("%s must not classify as identity (enum/internal slot), got %+v", name, d)
		}
	}
	for _, name := range []string{"slot_0004", "slot_0014", "slot_0024"} {
		d, ok := twin.Table().Classify(name)
		if !ok || d.CT != "ct_ffp_enum8" || d.Min != 0 || d.Max != 7 || d.Kind != KindEnum {
			t.Fatalf("%s must classify to ct_ffp_enum8 [0,7] enum, got %+v ok=%v", name, d, ok)
		}
	}
	for _, name := range []string{"slot_0049", "slot_0057", "slot_0065", "slot_0073"} {
		d, ok := twin.Table().Classify(name)
		if !ok || d.CT != "ct_ffp_enum11" || d.Min != 0 || d.Max != 10 || d.Kind != KindEnum {
			t.Fatalf("%s must classify to ct_ffp_enum11 [0,10] enum, got %+v ok=%v", name, d, ok)
		}
	}
	// Everything outside the identity list and the two enum classes stays
	// unclassified (legacy row-domain path; entries are filled from F2
	// real-stack evidence, never guessed offline). slot_1283 is non-identity
	// (identity runs end 1279-1281, 1284-1286).
	for _, name := range []string{"slot_0000", "slot_0146", "slot_1283", "slot_1287"} {
		if d, ok := twin.Table().Classify(name); ok {
			t.Fatalf("%s must NOT statically classify in the skeleton (F2 pending), got %+v", name, d)
		}
	}
	// Render activity is honest-unverified until the real-stack probe.
	if one.Health.RenderActivity != RenderUnverified || twin.Health.RenderActivity != RenderUnverified {
		t.Fatalf("skeleton render activity must be unverified, got %q/%q",
			one.Health.RenderActivity, twin.Health.RenderActivity)
	}
	// Skeleton known_gaps must disclose the pending surface work.
	if len(one.Health.KnownGaps) == 0 || len(twin.Health.KnownGaps) == 0 {
		t.Fatal("skeleton health.known_gaps must disclose the pending surface capture/alignment work")
	}
}
