package chat

// preset_chat_routing_test.go — SRC-PRESET-CHAT-WIRE-1 (461) chat routing
// tests: timbre requests ("换成小提琴音色") must arm the instrument_preset
// capability pack (the 384 demo turn-2 gap), and the pack must disclose the
// preset.* tools in the narrowed allowlist. Additive-only discipline is pinned
// too: existing midi/track/mix turns keep their pre-461 capability sets.

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/harness"
)

func TestPresetIntentArmsInstrumentPresetPack(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"把我的旋律轨换成小提琴音色", true},                 // 384 demo turn-1 verbatim shape
		{"换成小提琴音色", true},                       // timbre word
		{"现在是什么音色", true},                       // read-back wording
		{"换个音源吧", true},                         // instrument-source word
		{"换成小提琴", true},                         // instrument word + swap verb
		{"加载一个钢琴预设", true},                      // preset word
		{"把鼓点音色换成 808", true},                   // 2026-12-06 hand-test verbatim shape
		{"load a violin preset", true},          // english preset word
		{"switch to a bass sound preset", true}, // english preset word
		{"写一段旋律", false},                        // bare midi intent stays midi-only
		{"鼓声大一点", false},                        // bare drum/mix wording arms no preset pack
		{"帮我看整体混音", false},                      // mix turn unchanged
	} {
		caps := agentLoopCapabilityNames(tc.text, nil)
		got := false
		for _, capability := range caps {
			if capability == "instrument_preset" {
				got = true
				break
			}
		}
		if got != tc.want {
			t.Fatalf("agentLoopCapabilityNames(%q) instrument_preset=%v want %v (caps=%+v)", tc.text, got, tc.want, caps)
		}
	}
}

func TestPresetIntentKeepsExistingPacksArmed(t *testing.T) {
	// The 384 demo turn-1 message carries midi vocabulary (旋律轨) — the
	// preset pack must join it, not replace it. (Track vocabulary is the
	// two-character 轨道/音轨; 旋律轨 alone never armed the track pack and
	// still does not.)
	caps := agentLoopCapabilityNames("把我的旋律轨换成小提琴音色", nil)
	sawMidi := false
	for _, capability := range caps {
		if capability == "midi" {
			sawMidi = true
		}
	}
	if !sawMidi {
		t.Fatalf("existing midi pack must stay armed for the demo shape: %+v", caps)
	}
}

func TestPresetPackDisclosesPresetTools(t *testing.T) {
	server := &Server{harness: harness.New(nil, nil, nil)}
	caps := agentLoopCapabilityNames("换成小提琴音色", nil)
	tools := toolNamesForAgentLoopCapabilities(server.harness, agentModeDefault, caps)
	seen := map[string]bool{}
	for _, name := range tools {
		seen[name] = true
	}
	for _, want := range []string{"preset.list", "preset.load", "preset.current", "track.list"} {
		if !seen[want] {
			t.Fatalf("narrowed allowlist missing %s for the preset capability turn (tools=%d)", want, len(tools))
		}
	}
	// The load tool is RiskConfirm — disclosure makes it callable through the
	// pending-confirmation chain, nothing else changes.
	summary := server.harness.ModelCatalogSummaryForCapabilityPacks([]string{"instrument_preset"}, tools)
	if summary == "" {
		t.Fatal("capability pack summary must be non-empty for the preset turn")
	}
	for _, fragment := range []string{"preset.list", "preset.load", "preset.current"} {
		if !strings.Contains(summary, fragment) {
			t.Fatalf("pack summary missing %q", fragment)
		}
	}
}
