package srcpreset

import (
	"encoding/json"
	"testing"

	"vit-daw-agent/internal/instruments/adapters"
)

// manifestPlanFixture builds a valid one-entry manifest with the given
// aliases and a control type that classifies the test stream name.
func manifestPlanFixture(t *testing.T, aliases map[string]string) *adapters.Manifest {
	t.Helper()
	m := &adapters.Manifest{
		SchemaVersion: 1,
		Identity: adapters.Identity{
			Identifier:    "plan-test",
			DisplayName:   "Plan Test",
			Vendor:        "V",
			PluginVersion: "1.0.0",
			Format:        "vst3",
			VersionHash:   adapters.ComputeVersionHash("plan-test", "V", "1.0.0"),
		},
		PresetChannel: adapters.PresetChannel{Loader: adapters.LoaderTranscribe, PresetFormat: "fxp", Transcript: "t-v1"},
		SurfaceMap: adapters.SurfaceMap{
			Matching: "token-canonical-v1",
			Aliases:  aliases,
			ControlTypes: []adapters.ControlType{
				{Pattern: `^(?i)a_env1_attack$`, CT: "ct_envtime", Min: -8, Max: 5, Kind: adapters.KindFloat, Policy: adapters.PolicyRange, Anchor: "test"},
			},
		},
		Families:       []string{"piano"},
		RangeCharacter: adapters.RangeCharacter{Range: "full_gm"},
		Health:         adapters.Health{RenderActivity: adapters.RenderUnverified},
		Provenance:     adapters.Provenance{Author: "t", Source: "t", Created: "2026-11-21"},
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("fixture manifest invalid: %v", err)
	}
	return m
}

// The manifest-driven plan must honor the alias table (alias hits outrank
// token matching), withhold aliases whose targets left the surface, and keep
// the conversion contract identical to the table path.
func TestBuildWritePlanWithManifestAliasesAndWithhold(t *testing.T) {
	rows := []SurfaceRow{
		{ParamID: "p_attack", Name: "Completely Different Name", Min: 0, Max: 1}, // token matching cannot bridge
		{ParamID: "p_plain", Name: "A Plain", Min: 0, Max: 1},
		{ParamID: "p_drifted", Name: "A Drifted", Min: 0, Max: 1}, // token bridge for the withheld alias
	}
	tr := &PresetTranscript{Params: []TranscriptParam{
		{Name: "a_env1_attack", Value: -3.9607}, // alias target present → bridged_alias + ct conversion
		{Name: "a_drifted", Value: 0.25},        // alias target absent → withheld; token fallback bridges
		{Name: "a_plain", Value: 0.5},           // token bridge
	}}
	m := manifestPlanFixture(t, map[string]string{
		"a_env1_attack": "p_attack",
		"a_drifted":     "p_gone",
	})
	rep, steps := BuildWritePlanWithManifest(tr, rows, m)

	if len(rep.AliasesWithheld) != 1 || rep.AliasesWithheld[0] != "a_drifted" {
		t.Fatalf("withheld aliases = %v, want [a_drifted]", rep.AliasesWithheld)
	}
	if rep.Bridged != 3 || rep.Ambiguous != 0 {
		t.Fatalf("bridge tally = %+v (want 3: alias env row + withheld-fallback + token)", rep)
	}
	byID := map[string]WriteStep{}
	for _, s := range steps {
		byID[s.ParamID] = s
	}
	step, ok := byID["p_attack"]
	if !ok {
		t.Fatalf("alias-bridged step missing: %+v", rep)
	}
	// The alias bridged the row despite the display name mismatch, and the
	// manifest control type converted the log2-domain value.
	if step.CT != "ct_envtime" {
		t.Fatalf("alias step ct = %q, want ct_envtime", step.CT)
	}
	if want := 4.0393 / 13.0; step.Normalized-want > 1e-9 || want-step.Normalized > 1e-9 {
		t.Fatalf("alias step normalized = %v, want %v", step.Normalized, want)
	}
	// The withheld row fell back to the token path (bridged via "A Drifted")
	// instead of hard-missing from the stale alias target.
	for _, r := range rep.Rows {
		if r.ParamName == "a_drifted" && r.Status != BridgeBridged {
			t.Fatalf("withheld alias must fall back to token bridging, got status %s (%s)", r.Status, r.Detail)
		}
		if r.ParamName == "a_drifted" && r.Row != nil && r.Row.ParamID != "p_drifted" {
			t.Fatalf("token fallback must land on the display-name row, got %+v", r.Row)
		}
	}
}

// With no withheld aliases and no alias hits, the manifest-driven output must
// be JSON-identical to the legacy call — the contract behind the replay
// 对拍 (plan output unchanged).
func TestBuildWritePlanWithManifestJSONIdenticalWhenNoAliasesHit(t *testing.T) {
	rows := []SurfaceRow{
		{ParamID: "p_a", Name: "A Env 1 Attack", Min: 0, Max: 1},
		{ParamID: "p_b", Name: "A Osc 1 Param 1", Min: 0, Max: 1},
	}
	tr := &PresetTranscript{Params: []TranscriptParam{
		{Name: "a_env1_attack", Value: -3.9607},
		{Name: "a_osc1_param1", Value: 2.5}, // unclassified, outside [0,1] → honest out_of_range
	}}
	m := manifestPlanFixture(t, map[string]string{"a_nonexistent": "p_absent"}) // withheld entirely
	legacyRep, legacySteps := BuildWritePlan(tr, rows, nil)
	mfRep, mfSteps := BuildWritePlanWithManifest(tr, rows, m)
	if len(mfRep.AliasesWithheld) != 1 {
		t.Fatalf("withheld = %v", mfRep.AliasesWithheld)
	}
	// Same rows, same steps; the only JSON diff is the withheld disclosure.
	lr, _ := json.Marshal(legacyRep)
	mr, _ := json.Marshal(mfRep)
	if string(lr) == string(mr) {
		t.Fatal("withheld disclosure must appear in the manifest-driven report")
	}
	// Strip the withheld field → identical payloads.
	mfRep.AliasesWithheld = nil
	lr2, _ := json.Marshal(legacyRep)
	mr2, _ := json.Marshal(mfRep)
	if string(lr2) != string(mr2) {
		t.Fatalf("report mismatch:\nlegacy: %s\nmanifest: %s", lr2, mr2)
	}
	lsteps, _ := json.Marshal(legacySteps)
	msteps, _ := json.Marshal(mfSteps)
	if string(lsteps) != string(msteps) {
		t.Fatalf("steps mismatch:\nlegacy: %s\nmanifest: %s", lsteps, msteps)
	}
}
