package tools

import (
	"strings"
	"testing"
)

// SRC-PRESET-CHAT-WIRE-1 (461) catalog spec tests: the three instrument-preset
// commands must be registered with the card's risk tiers (preset.load follows
// the 384/302 RiskConfirm precedent; list/current stay read-only), and the
// instrument_preset capability pack must disclose them.
func TestPresetToolSpecsRegistered(t *testing.T) {
	catalog := DefaultCatalog()

	commands := map[string]string{
		"preset_list":    "preset.list",
		"preset_load":    "preset.load",
		"preset_current": "preset.current",
	}
	for command, tool := range commands {
		spec, ok := catalog.LookupCommand(command)
		if !ok {
			t.Fatalf("command %s not registered", command)
		}
		if spec.ToolName != tool {
			t.Fatalf("command %s tool = %q want %q", command, spec.ToolName, tool)
		}
		if _, ok := catalog.LookupTool(tool); !ok {
			t.Fatalf("tool alias %s not registered", tool)
		}
		if spec.Category != "preset" {
			t.Fatalf("command %s category = %q want preset", command, spec.Category)
		}
	}

	load, ok := catalog.LookupCommand("preset_load")
	if !ok {
		t.Fatal("preset_load missing")
	}
	if load.RiskLevel != RiskConfirm || !load.RequiresConfirmation {
		t.Fatalf("preset_load must be RiskConfirm + RequiresConfirmation (384/302 precedent), got risk=%s confirm=%v", load.RiskLevel, load.RequiresConfirmation)
	}
	if !load.MutatesProject {
		t.Fatal("preset_load must declare MutatesProject (typed preset writes + project save)")
	}
	if !load.RefreshAfter {
		t.Fatal("preset_load must refresh the shadow after the write+save sequence")
	}
	if len(load.RequiredTargetIDs) == 0 || load.RequiredTargetIDs[0] != "track_id" {
		t.Fatalf("preset_load RequiredTargetIDs = %v want [track_id]", load.RequiredTargetIDs)
	}

	for _, command := range []string{"preset_list", "preset_current"} {
		spec, _ := catalog.LookupCommand(command)
		if spec.RiskLevel != RiskDirect || spec.RequiresConfirmation || spec.MutatesProject {
			t.Fatalf("%s must be a read-only RiskDirect face, got risk=%s confirm=%v mutates=%v", command, spec.RiskLevel, spec.RequiresConfirmation, spec.MutatesProject)
		}
	}
}

func TestPresetToolSchemasDeclareInputs(t *testing.T) {
	catalog := DefaultCatalog()
	load, _ := catalog.LookupCommand("preset_load")
	if load.InputSchema == nil {
		t.Fatal("preset_load must carry an explicit input schema (model-facing argument disclosure)")
	}
	required, ok := load.InputSchema["required"].([]string)
	if !ok || len(required) != 1 || required[0] != "track_id" {
		t.Fatalf("preset_load schema required = %v want [track_id] (SF2 bank/preset is an alternative to preset_path)", load.InputSchema["required"])
	}
	loadProps, _ := load.InputSchema["properties"].(map[string]any)
	for _, key := range []string{"track_id", "bank", "preset", "preset_name", "preset_path"} {
		if _, ok := loadProps[key]; !ok {
			t.Fatalf("preset_load schema must expose %q for the actual-instrument branch: %v", key, loadProps)
		}
	}
	list, _ := catalog.LookupCommand("preset_list")
	if list.InputSchema == nil {
		t.Fatal("preset_list must carry an explicit input schema")
	}
	listProps, _ := list.InputSchema["properties"].(map[string]any)
	for _, key := range []string{"query", "track_id", "bank", "preset"} {
		if _, ok := listProps[key]; !ok {
			t.Fatalf("preset_list schema must expose %q for the actual-instrument branch: %v", key, listProps)
		}
	}
}

// TestPresetCapabilityPackBranchesOnActualInstrument: the pack prose must stop
// hard-coding Surge XT as the timbre face (FIX-PRESET-FACE-JUICY-SF-1).
func TestPresetCapabilityPackBranchesOnActualInstrument(t *testing.T) {
	catalog := DefaultCatalog()
	packs := catalog.CapabilityPacks([]string{"instrument_preset"})
	if len(packs) != 1 {
		t.Fatalf("instrument_preset pack missing, got %+v", packs)
	}
	pack := packs[0]
	joined := strings.Join([]string{pack.Title, pack.Domain, pack.Description}, "\n")
	for _, fragment := range []string{"Juicy SF", "SF2", "Surge XT", "actual instrument"} {
		if !strings.Contains(joined, fragment) {
			t.Fatalf("pack prose missing %q:\n%s", fragment, joined)
		}
	}
	preconditions := strings.Join(pack.Preconditions, "\n")
	for _, fragment := range []string{"track_id", "no_instrument", "bank 128 preset 25"} {
		if !strings.Contains(preconditions, fragment) {
			t.Fatalf("pack preconditions missing %q:\n%s", fragment, preconditions)
		}
	}
}

func TestPresetCapabilityPackDisclosesTools(t *testing.T) {
	catalog := DefaultCatalog()
	packs := catalog.CapabilityPacks([]string{"instrument_preset"})
	if len(packs) != 1 {
		t.Fatalf("instrument_preset pack missing, got %+v", packs)
	}
	pack := packs[0]
	for _, tool := range []string{"preset.list", "preset.load", "preset.current"} {
		found := false
		for _, name := range pack.Tools {
			if name == tool {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("pack tools missing %s: %+v", tool, pack.Tools)
		}
	}
	summary := catalog.ModelSummaryForCapabilityPacks([]string{"instrument_preset"}, pack.Tools)
	for _, fragment := range []string{"instrument_preset", "preset.list", "preset.load", "preset.current"} {
		if !strings.Contains(summary, fragment) {
			t.Fatalf("capability pack summary missing %q:\n%s", fragment, summary)
		}
	}
}
