package harness

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/tools"
)

// KERNEL-TIMESIG-1: arg normalization for the project meter command. Models
// commonly emit the W01 wire form ("2/4") as a single field — the split fills
// the kernel's integer pair. Everything not integer-parseable stays absent so
// the kernel's fail-closed validation rejects it (no coercion, no guessing).
func TestNormalizeCommandArgsSetTimeSignature(t *testing.T) {
	spec := tools.CommandSpec{CommandName: "set_time_signature"}

	t.Run("wire form split into integer pair", func(t *testing.T) {
		cmd := map[string]any{"time_signature": "2/4"}
		normalizeCommandArgs(spec, cmd, nil)
		if got := cmd["numerator"]; got != 2 {
			t.Fatalf("numerator = %v (%T), want 2", got, got)
		}
		if got := cmd["denominator"]; got != 4 {
			t.Fatalf("denominator = %v (%T), want 4", got, got)
		}
	})

	t.Run("explicit integer pair untouched", func(t *testing.T) {
		cmd := map[string]any{"numerator": 3, "denominator": 4}
		normalizeCommandArgs(spec, cmd, nil)
		if cmd["numerator"] != 3 || cmd["denominator"] != 4 {
			t.Fatalf("pair changed: %+v", cmd)
		}
	})

	t.Run("aliases copied", func(t *testing.T) {
		cmd := map[string]any{"beats_per_bar": 6, "note_value": 8}
		normalizeCommandArgs(spec, cmd, nil)
		if cmd["numerator"] != 6 || cmd["denominator"] != 8 {
			t.Fatalf("aliases not copied: %+v", cmd)
		}
	})

	t.Run("junk wire form leaves pair absent for kernel fail-closed", func(t *testing.T) {
		cmd := map[string]any{"time_signature": "maybe"}
		normalizeCommandArgs(spec, cmd, nil)
		if _, exists := cmd["numerator"]; exists {
			t.Fatalf("numerator fabricated from junk: %+v", cmd)
		}
		if _, exists := cmd["denominator"]; exists {
			t.Fatalf("denominator fabricated from junk: %+v", cmd)
		}
	})

	t.Run("double slash junk left absent", func(t *testing.T) {
		cmd := map[string]any{"time_signature": "2/4/8"}
		normalizeCommandArgs(spec, cmd, nil)
		if _, exists := cmd["numerator"]; exists {
			t.Fatalf("numerator fabricated from 2/4/8: %+v", cmd)
		}
	})

	t.Run("fractional parts left absent", func(t *testing.T) {
		cmd := map[string]any{"time_signature": "2.5/4"}
		normalizeCommandArgs(spec, cmd, nil)
		if _, exists := cmd["numerator"]; exists {
			t.Fatalf("numerator fabricated from 2.5/4: %+v", cmd)
		}
	})
}

// 490 AGENT-TIMESIG-TABLE-1: fail-closed entrance validation for the whole
// table command — same口径 as the kernel's parseTablePayload (non-empty array
// of objects; strict JSON integers; start_bar >= 1, first == 1, strictly
// increasing; numerator/denominator 1..64). Valid tables pass through
// untouched; the kernel-side whole-beat rule is not duplicated here.
func TestValidateTimeSignatureTableEntries(t *testing.T) {
	validEntries := []any{
		map[string]any{"start_bar": 1, "numerator": 2, "denominator": 4},
		map[string]any{"start_bar": 3, "numerator": 3, "denominator": 4},
	}

	t.Run("valid table passes through untouched", func(t *testing.T) {
		cmd := map[string]any{"entries": validEntries}
		if err := validateTimeSignatureTableEntries(cmd); err != nil {
			t.Fatalf("valid table rejected: %v", err)
		}
		// json-decoded shape (float64 whole numbers) is the same口径 as the
		// wire form the kernel receives after re-marshal.
		cmdFloat := map[string]any{"entries": []any{
			map[string]any{"start_bar": float64(1), "numerator": float64(2), "denominator": float64(4)},
			map[string]any{"start_bar": float64(3), "numerator": float64(3), "denominator": float64(4)},
		}}
		if err := validateTimeSignatureTableEntries(cmdFloat); err != nil {
			t.Fatalf("json-decoded table rejected: %v", err)
		}
		// Normalization (no branch for this command) must not mangle entries.
		spec := tools.CommandSpec{CommandName: "set_time_signature_table"}
		normalizeCommandArgs(spec, cmd, nil)
		rows, ok := cmd["entries"].([]any)
		if !ok || len(rows) != 2 {
			t.Fatalf("entries mangled by normalization: %+v", cmd)
		}
	})

	t.Run("counterexamples fail closed with a reason", func(t *testing.T) {
		cases := []struct {
			name string
			cmd  map[string]any
		}{
			{"entries key missing", map[string]any{}},
			{"entries not an array", map[string]any{"entries": "2/4"}},
			{"entries empty array", map[string]any{"entries": []any{}}},
			{"entry not an object", map[string]any{"entries": []any{"2/4"}}},
			{"start_bar as string", map[string]any{"entries": []any{
				map[string]any{"start_bar": "1", "numerator": 2, "denominator": 4},
			}}},
			{"numerator fractional", map[string]any{"entries": []any{
				map[string]any{"start_bar": 1, "numerator": 2.5, "denominator": 4},
			}}},
			{"denominator missing", map[string]any{"entries": []any{
				map[string]any{"start_bar": 1, "numerator": 2},
			}}},
			{"start_bar below 1", map[string]any{"entries": []any{
				map[string]any{"start_bar": 0, "numerator": 2, "denominator": 4},
			}}},
			{"first entry not 1", map[string]any{"entries": []any{
				map[string]any{"start_bar": 2, "numerator": 2, "denominator": 4},
			}}},
			{"start_bar not strictly increasing", map[string]any{"entries": []any{
				map[string]any{"start_bar": 1, "numerator": 2, "denominator": 4},
				map[string]any{"start_bar": 1, "numerator": 3, "denominator": 4},
			}}},
			{"numerator 0 out of range", map[string]any{"entries": []any{
				map[string]any{"start_bar": 1, "numerator": 0, "denominator": 4},
			}}},
			{"denominator 65 out of range", map[string]any{"entries": []any{
				map[string]any{"start_bar": 1, "numerator": 2, "denominator": 65},
			}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := validateTimeSignatureTableEntries(tc.cmd)
				if err == nil {
					t.Fatalf("invalid table accepted: %+v", tc.cmd)
				}
				if strings.TrimSpace(err.Error()) == "" {
					t.Fatalf("rejection without reason for %+v", tc.cmd)
				}
			})
		}
	})
}
