package genapi

import (
	"strings"
	"testing"

	"vit-daw-agent/internal/instruments"
)

// YUE-STYLE-WORDING-MAP-1: word map unit tests — longest-match scanning,
// sentence composition, the fail-honest boundaries, and the instruments
// package class alignment that keeps this word source from drifting away
// from the 384-card GM/Surge semantic index.

func TestYueStyleScanAndComposeCases(t *testing.T) {
	cases := []struct {
		name      string
		prompt    string
		duration  float64
		want      string
		wantPairs []string
	}{
		{
			name:      "mood+instrument+texture with particle and duration",
			prompt:    "欢快的钢琴独奏",
			duration:  60,
			want:      "cheerful solo piano, about 60 seconds",
			wantPairs: []string{"欢快→cheerful", "钢琴→piano", "独奏→solo"},
		},
		{
			name:   "longest match wins on the piano family",
			prompt: "温暖的电钢琴",
			want:   "warm electric piano",
		},
		{
			name:   "two instruments joined by the 和 particle",
			prompt: "安静的弦乐和吉他",
			want:   "quiet strings and guitar",
		},
		{
			name:   "role clause (accompaniment)",
			prompt: "抒情的钢琴伴奏",
			want:   "lyrical piano, playing the accompaniment",
		},
		{
			name:   "和声 matches as a token before the 和 particle",
			prompt: "轻柔的弦乐和声",
			want:   "gentle strings, playing the harmony",
		},
		{
			name:   "embedded ASCII alias inside a Han phrase",
			prompt: "欢快的solo钢琴",
			want:   "cheerful solo piano",
		},
		{
			name:   "user's own English fragments ride verbatim as one clause",
			prompt: "安静的钢琴, bright arpeggio study",
			want:   "quiet piano, bright arpeggio study",
		},
		{
			name:   "drums minimum-set entry",
			prompt: "激烈的鼓",
			want:   "energetic drums",
		},
		{
			name:   "guitar minimum-set entry",
			prompt: "欢快的木吉他",
			want:   "cheerful acoustic guitar",
		},
	}
	for _, tc := range cases {
		got, actions := yueStyleFromUserPrompt(tc.prompt, tc.duration)
		if got != tc.want {
			t.Fatalf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
		if len(tc.wantPairs) > 0 {
			joined := strings.Join(actions, "\n")
			for _, pair := range tc.wantPairs {
				if !strings.Contains(joined, pair) {
					t.Fatalf("%s: mapping pair %q must be disclosed: %#v", tc.name, pair, actions)
				}
			}
		}
	}
}

// Fail-honest boundaries: any unrecognized segment (or a mapped prompt with
// no instrument word) passes the ORIGINAL prompt through verbatim with an
// explicit disclosure — no partial composition, no invented translation.
func TestYueStyleFailHonestBoundaries(t *testing.T) {
	cases := []struct {
		name       string
		prompt     string
		wantPhrase string // the phrase the disclosure must name
	}{
		{
			name:       "unrecognized tail phrase",
			prompt:     "欢快的钢琴独奏，突出学生旋律",
			wantPhrase: "突出学生旋律",
		},
		{
			name:       "unrecognized instrument word (古筝 not in the minimum set)",
			prompt:     "安静的古筝",
			wantPhrase: "安静的古筝",
		},
		{
			name:       "mood+texture without any instrument word",
			prompt:     "欢快的独奏",
			wantPhrase: "欢快的独奏",
		},
		{
			name:       "ASCII alias without a word boundary",
			prompt:     "欢快的pianosolo",
			wantPhrase: "pianosolo",
		},
		{
			name:       "digits-only fragment",
			prompt:     "欢快的钢琴 60",
			wantPhrase: "60",
		},
	}
	for _, tc := range cases {
		got, actions := yueStyleFromUserPrompt(tc.prompt, 0)
		if got != tc.prompt {
			t.Fatalf("%s: fail-honest must pass the original prompt through verbatim:\n got %q\nwant %q", tc.name, got, tc.prompt)
		}
		joined := strings.Join(actions, "\n")
		for _, need := range []string{"NOT word-form normalized", "fail-honest", "no silent guessing", tc.wantPhrase, "leg C run2"} {
			if !strings.Contains(joined, need) {
				t.Fatalf("%s: disclosure must contain %q: %#v", tc.name, need, actions)
			}
		}
	}
}

// Every anchored instrument entry's aliases must resolve to the declared
// class via instruments.ClassForQuery — the style word map and the 384-card
// instruments semantic index stay consistent by construction.
func TestYueStyleWordMapInstrumentsClassAlignment(t *testing.T) {
	for _, entry := range yueStyleWordMap {
		if entry.kind != yueKindInstrument || entry.class == "" {
			continue
		}
		for _, alias := range entry.zh {
			if !yueHasHan(alias) {
				continue // ASCII aliases serve mixed phrases, not class queries
			}
			class, term := instruments.ClassForQuery(alias)
			if class != entry.class {
				t.Fatalf("style map drift: alias %q (en %q) must resolve to class %q via instruments.ClassForQuery, got %q (matched term %q)", alias, entry.en, entry.class, class, term)
			}
		}
	}
}

// Determinism of the alias table: sorted longest-first so per-position
// matching is longest-match; the scan must therefore prefer 电钢琴 over 钢琴
// and 和声 over the 和 particle (covered by the compose cases, asserted here
// on the table ordering directly).
func TestYueStyleAliasOrderDeterministic(t *testing.T) {
	for i := 1; i < len(yueStyleAliases); i++ {
		prev, cur := yueStyleAliases[i-1], yueStyleAliases[i]
		if len(prev.runes) < len(cur.runes) {
			t.Fatalf("alias table not longest-first at %d: %q before %q", i, prev.text, cur.text)
		}
		if len(prev.runes) == len(cur.runes) && prev.text > cur.text {
			t.Fatalf("alias table tie-break not deterministic at %d: %q before %q", i, prev.text, cur.text)
		}
	}
}
