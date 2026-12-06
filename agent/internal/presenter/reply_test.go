package presenter

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/policy"
)

// 490 AGENT-TIMESIG-TABLE-1: the executed reply names the segment count and
// the first segment's meter. Kernel disclosure (result.time_signatures — the
// applied table) wins, cmd entries are the fallback, and missing data
// degrades to a generic line.
func TestExecutedReplyTimeSignatureTable(t *testing.T) {
	kernelSignatures := []any{
		map[string]any{"start_bar": 1, "numerator": 2, "denominator": 4, "on_bar_line": true},
		map[string]any{"start_bar": 3, "numerator": 3, "denominator": 4, "on_bar_line": true},
		map[string]any{"start_bar": 5, "numerator": 2, "denominator": 4, "on_bar_line": true},
	}
	cmdEntries := []any{
		map[string]any{"start_bar": 1, "numerator": 2, "denominator": 4},
		map[string]any{"start_bar": 3, "numerator": 3, "denominator": 4},
	}
	decision := func(entries []any) []policy.Decision {
		return []policy.Decision{{
			Name:    "set_time_signature_table",
			Risk:    policy.RiskUndoable,
			Command: map[string]any{"cmd": "set_time_signature_table", "entries": entries},
		}}
	}

	t.Run("kernel disclosure wins with segment count and first meter", func(t *testing.T) {
		reply := ExecutedReply(nil, nil, decision(cmdEntries), []map[string]any{{
			"result": map[string]any{
				"time_signature":  "2/4",
				"time_signatures": kernelSignatures,
			},
		}})
		if !strings.Contains(reply, "3 段") || !strings.Contains(reply, "首段 2/4") {
			t.Fatalf("reply = %q", reply)
		}
	})

	t.Run("cmd entries fallback when kernel reply omits disclosure", func(t *testing.T) {
		reply := ExecutedReply(nil, nil, decision(cmdEntries), []map[string]any{{
			"result": map[string]any{"status": "ok"},
		}})
		if !strings.Contains(reply, "2 段") || !strings.Contains(reply, "首段 2/4") {
			t.Fatalf("reply = %q", reply)
		}
	})

	t.Run("no data degrades to generic line", func(t *testing.T) {
		reply := ExecutedReply(nil, nil, []policy.Decision{{
			Name:    "set_time_signature_table",
			Risk:    policy.RiskUndoable,
			Command: map[string]any{"cmd": "set_time_signature_table"},
		}}, []map[string]any{{
			"result": map[string]any{"status": "ok"},
		}})
		// RiskUndoable decisions get the shared "，可撤销。" hint appended
		// (executedReply → addUndoHint); the fallback line itself is generic.
		if reply != "已更新工程拍号表，可撤销。" {
			t.Fatalf("reply = %q", reply)
		}
	})

	t.Run("json-decoded numeric shapes render the first meter", func(t *testing.T) {
		entries := []any{
			map[string]any{"start_bar": float64(1), "numerator": float64(3), "denominator": float64(4)},
		}
		reply := ExecutedReply(nil, nil, decision(entries), []map[string]any{{
			"result": map[string]any{"status": "ok"},
		}})
		if !strings.Contains(reply, "1 段") || !strings.Contains(reply, "首段 3/4") {
			t.Fatalf("reply = %q", reply)
		}
	})
}
