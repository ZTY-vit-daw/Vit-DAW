package genapi

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"vit-daw-agent/internal/instruments"
)

// YUE-STYLE-WORDING-MAP-1: Chinese style -> English instrument description
// word-form mapping at the yue_local prompt->style construction seam.
//
// Evidence (YUE-INSTRUMENTAL-SCORE-TRANSFER-1 leg C, run2 2026-11-21, user
// ear as final gate): on the same pipeline and machine, a Chinese short
// style was ignored by the YuE2 engine (even the negative "no choir"
// condition), while an English descriptive instrument sentence produced
// exact ensemble control (pure solo piano, no overdubs). The product paths
// (SIM/dialogue) receive Chinese prompts, so the prompt->style derivation
// must normalize word form before the style rides the style channel.
//
// Honest boundaries (card red lines):
//   - All-or-nothing: a prompt containing Han characters is rewritten only
//     when EVERY phrase is fully covered by known tokens. Any unrecognized
//     segment passes the ORIGINAL prompt through verbatim with an explicit
//     "style not word-form normalized" disclosure — a partial composition
//     would silently drop the uncovered content (no silent guessing).
//   - Already-English input passes through untouched (passthrough is the
//     pre-existing verbatim derivation; only the disclosure wording is
//     sharpened to say no mapping was attempted).
//   - The rewrite is a word-form mapping of the user's own request. It
//     claims no engine suppression: the engine may still ignore style text,
//     and user listening remains the acceptance gate.
//   - Explicit StyleTags still win over the prompt-derived style; normalizing
//     those is the caller's responsibility (unchanged behavior).
//
// The word map below is the incrementable data file: extend it in place.
// Instrument entries carry an instruments.Class anchor enforced by
// yue_stylemap_test.go against instruments.ClassForQuery, so this style word
// source cannot drift from the 384-card GM/Surge semantic index.

// yueStyleKind classifies a mapped token so the composed sentence carries
// the instrument+texture+role+duration structure in natural English order
// (mood/texture adjectives before the instrument noun, role and duration as
// trailing clauses — the leg C run2 accepted descriptive shape).
type yueStyleKind int

const (
	yueKindInstrument yueStyleKind = iota
	yueKindMood
	yueKindTexture
	yueKindRole
)

type yueStyleEntry struct {
	// en is the English descriptor phrase (the engine-facing word form).
	en string
	// zh lists the Chinese aliases plus optional short ASCII aliases
	// (matched longest-first; ASCII aliases match case-insensitively and
	// require a word boundary).
	zh []string
	kind yueStyleKind
	// class anchors instrument entries to the internal/instruments class
	// semantics ("" = non-instrument entry, no anchor). Anchored aliases
	// must resolve to exactly this class via instruments.ClassForQuery.
	class instruments.Class
}

// yueStyleWordMap is the incrementable word-form data (YUE-STYLE-WORDING-MAP-1
// minimum set: piano/guitar/strings/drums + common mood words + texture/role
// words; extend in place, keep instrument aliases class-anchored).
var yueStyleWordMap = []yueStyleEntry{
	// Instruments (aligned with internal/instruments class rules).
	{en: "grand piano", zh: []string{"三角钢琴", "大钢琴"}, kind: yueKindInstrument, class: instruments.ClassPiano},
	{en: "electric piano", zh: []string{"电钢琴", "电钢"}, kind: yueKindInstrument, class: instruments.ClassEPiano},
	{en: "piano", zh: []string{"钢琴", "piano"}, kind: yueKindInstrument, class: instruments.ClassPiano},
	{en: "acoustic guitar", zh: []string{"原声吉他", "木吉他"}, kind: yueKindInstrument, class: instruments.ClassGuitar},
	{en: "electric guitar", zh: []string{"电吉他"}, kind: yueKindInstrument, class: instruments.ClassGuitar},
	{en: "guitar", zh: []string{"吉他", "guitar"}, kind: yueKindInstrument, class: instruments.ClassGuitar},
	{en: "violin", zh: []string{"小提琴"}, kind: yueKindInstrument, class: instruments.ClassStrings},
	{en: "cello", zh: []string{"大提琴"}, kind: yueKindInstrument, class: instruments.ClassStrings},
	{en: "strings", zh: []string{"弦乐", "strings"}, kind: yueKindInstrument, class: instruments.ClassStrings},
	{en: "drum kit", zh: []string{"架子鼓", "鼓组", "爵士鼓"}, kind: yueKindInstrument, class: instruments.ClassDrums},
	{en: "drums", zh: []string{"鼓", "drums"}, kind: yueKindInstrument, class: instruments.ClassDrums},
	{en: "bass", zh: []string{"贝斯", "贝司", "bass"}, kind: yueKindInstrument, class: instruments.ClassBass},
	{en: "flute", zh: []string{"长笛"}, kind: yueKindInstrument, class: instruments.ClassWind},
	{en: "saxophone", zh: []string{"萨克斯"}, kind: yueKindInstrument, class: instruments.ClassWind},
	{en: "organ", zh: []string{"管风琴", "风琴"}, kind: yueKindInstrument, class: instruments.ClassOrgan},
	{en: "synthesizer", zh: []string{"合成器"}, kind: yueKindInstrument, class: instruments.ClassPolysynth},
	{en: "marimba", zh: []string{"马林巴"}, kind: yueKindInstrument, class: instruments.ClassMallet},

	// Moods (simple English adjectives, the evidence word form).
	{en: "cheerful", zh: []string{"欢快", "欢乐"}, kind: yueKindMood},
	{en: "happy", zh: []string{"快乐", "开心"}, kind: yueKindMood},
	{en: "lyrical", zh: []string{"抒情"}, kind: yueKindMood},
	{en: "quiet", zh: []string{"安静", "宁静"}, kind: yueKindMood},
	{en: "gentle", zh: []string{"轻柔", "柔和", "温柔"}, kind: yueKindMood},
	{en: "warm", zh: []string{"温暖"}, kind: yueKindMood},
	{en: "bright", zh: []string{"明亮"}, kind: yueKindMood},
	{en: "calm", zh: []string{"平静"}, kind: yueKindMood},
	{en: "sad", zh: []string{"悲伤", "忧伤"}, kind: yueKindMood},
	{en: "melancholic", zh: []string{"忧郁"}, kind: yueKindMood},
	{en: "dreamy", zh: []string{"梦幻"}, kind: yueKindMood},
	{en: "energetic", zh: []string{"激昂", "激烈"}, kind: yueKindMood},

	// Textures.
	{en: "solo", zh: []string{"独奏", "solo"}, kind: yueKindTexture},
	{en: "duet", zh: []string{"二重奏"}, kind: yueKindTexture},
	{en: "ensemble", zh: []string{"合奏"}, kind: yueKindTexture},

	// Roles.
	{en: "carrying the lead melody", zh: []string{"主旋律", "主奏"}, kind: yueKindRole},
	{en: "playing the accompaniment", zh: []string{"伴奏"}, kind: yueKindRole},
	{en: "playing the harmony", zh: []string{"和声"}, kind: yueKindRole},
	{en: "playing the rhythm", zh: []string{"节奏"}, kind: yueKindRole},
}

// yueStyleParticles are connector characters skipped between mapped tokens:
// 的 (possessive) and 和 ("and"). Token matches always win over particles, so
// "和声" (harmony) matches before the 和 particle is considered.
const yueStyleParticles = "的和"

// yueStyleAlias is one pre-expanded matching unit.
type yueStyleAlias struct {
	text  string
	runes []rune
	entry *yueStyleEntry
	ascii bool
}

// yueStyleAliases expands yueStyleWordMap once, longest alias first (deterministic
// tie-break on text) so per-position matching is longest-match without re-sorting.
var yueStyleAliases = buildYueStyleAliases()

func buildYueStyleAliases() []yueStyleAlias {
	aliases := make([]yueStyleAlias, 0, 64)
	for i := range yueStyleWordMap {
		entry := &yueStyleWordMap[i]
		for _, word := range entry.zh {
			runes := []rune(word)
			ascii := true
			for _, r := range runes {
				if r >= 128 {
					ascii = false
					break
				}
			}
			aliases = append(aliases, yueStyleAlias{text: word, runes: runes, entry: entry, ascii: ascii})
		}
	}
	sort.Slice(aliases, func(a, b int) bool {
		if len(aliases[a].runes) != len(aliases[b].runes) {
			return len(aliases[a].runes) > len(aliases[b].runes)
		}
		return aliases[a].text < aliases[b].text
	})
	return aliases
}

// yueHasHan reports whether the text contains any Han (Chinese ideograph)
// character — the trigger for word-form mapping.
func yueHasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// yueSplitStylePhrases splits a prompt into phrases at punctuation, symbols
// and whitespace (full-width and ASCII alike) — phrases are the all-or-nothing
// coverage units.
func yueSplitStylePhrases(s string) []string {
	var phrases []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			phrases = append(phrases, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) {
			flush()
			continue
		}
		cur = append(cur, r)
	}
	flush()
	return phrases
}

// yueScanStylePhrase greedily scans one phrase longest-match first. A phrase
// is covered when every rune is consumed by a token or a particle. An ASCII
// alias must end at a word boundary so "piano" cannot match inside "pianosolo".
func yueScanStylePhrase(phrase string) ([]yueStyleAlias, bool) {
	runes := []rune(phrase)
	var tokens []yueStyleAlias
	i := 0
	for i < len(runes) {
		matched := false
		for _, al := range yueStyleAliases {
			end := i + len(al.runes)
			if end > len(runes) {
				continue
			}
			rest := string(runes[i:end])
			if al.ascii {
				if !strings.EqualFold(rest, al.text) {
					continue
				}
				if end < len(runes) {
					next := runes[end]
					if (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || (next >= '0' && next <= '9') {
						continue
					}
				}
			} else if rest != al.text {
				continue
			}
			tokens = append(tokens, al)
			i = end
			matched = true
			break
		}
		if matched {
			continue
		}
		if strings.ContainsRune(yueStyleParticles, runes[i]) {
			i++
			continue
		}
		return tokens, false
	}
	return tokens, true
}

// yueStyleScan accumulates the mapped pieces of one prompt.
type yueStyleScan struct {
	moods       []string
	textures    []string
	instruments []string
	roles       []string
	extras      []string // user's own English phrases, riding verbatim
	pairs       []string // "钢琴→piano" disclosure pairs in match order
}

// yueScanStylePrompt scans every phrase. Han phrases must be fully covered;
// phrases that contain ASCII letters but no Han are the user's own English
// words and ride verbatim (no guessing needed for content already in the
// engine's word form) — consecutive English fragments merge back with a
// single space so "bright arpeggio study" stays one phrase; anything else
// (digits-only fragments) is unrecognized.
func yueScanStylePrompt(prompt string) (*yueStyleScan, []string) {
	scan := &yueStyleScan{}
	var unmatched []string
	prevWasExtra := false
	for _, phrase := range yueSplitStylePhrases(prompt) {
		if !yueHasHan(phrase) {
			if yueHasASCIILetter(phrase) {
				if prevWasExtra && len(scan.extras) > 0 {
					scan.extras[len(scan.extras)-1] += " " + phrase
				} else {
					scan.extras = append(scan.extras, phrase)
				}
				prevWasExtra = true
			} else {
				unmatched = append(unmatched, phrase)
				prevWasExtra = false
			}
			continue
		}
		prevWasExtra = false
		tokens, covered := yueScanStylePhrase(phrase)
		if !covered {
			unmatched = append(unmatched, phrase)
			continue
		}
		for _, tk := range tokens {
			scan.pairs = append(scan.pairs, tk.text+"→"+tk.entry.en)
			switch tk.entry.kind {
			case yueKindInstrument:
				scan.instruments = append(scan.instruments, tk.entry.en)
			case yueKindMood:
				scan.moods = append(scan.moods, tk.entry.en)
			case yueKindTexture:
				scan.textures = append(scan.textures, tk.entry.en)
			case yueKindRole:
				scan.roles = append(scan.roles, tk.entry.en)
			}
		}
	}
	return scan, unmatched
}

func yueHasASCIILetter(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// yueComposeEnglishStyle builds the English descriptive sentence in the
// leg C run2 accepted shape: mood/texture adjectives before the instrument
// noun ("cheerful solo piano"), then role clauses, then the user's own
// verbatim English phrases, then the requested duration ("about 60 seconds"
// when the request carries one). Instrument+texture+role+duration are all
// covered when present.
func yueComposeEnglishStyle(scan *yueStyleScan, durationSeconds float64) string {
	head := []string{}
	if m := strings.Join(scan.moods, " "); m != "" {
		head = append(head, m)
	}
	if tx := strings.Join(scan.textures, " "); tx != "" {
		head = append(head, tx)
	}
	if instr := strings.Join(scan.instruments, " and "); instr != "" {
		head = append(head, instr)
	}
	clauses := append([]string{}, scan.roles...)
	clauses = append(clauses, scan.extras...)
	if durationSeconds > 0 {
		clauses = append(clauses, fmt.Sprintf("about %s seconds", yueFormatSeconds(durationSeconds)))
	}
	sentence := strings.Join(head, " ")
	if len(clauses) > 0 {
		if sentence == "" {
			sentence = strings.Join(clauses, ", ")
		} else {
			sentence += ", " + strings.Join(clauses, ", ")
		}
	}
	return sentence
}

// yueStyleFromUserPrompt is the prompt->style word-form normalization seam
// (YUE-STYLE-WORDING-MAP-1). Returns the style text plus its disclosure
// actions: composed English sentence with the mapping evidence on success;
// verbatim original with an explicit "not word-form normalized" disclosure
// on any unrecognized segment or when no instrument word is present (the
// engine evidence form names the instrument — inventing one would be a
// silent guess).
func yueStyleFromUserPrompt(prompt string, durationSeconds float64) (string, []string) {
	trimmed := strings.TrimSpace(prompt)
	if !yueHasHan(trimmed) {
		return trimmed, []string{
			"style: derived verbatim from the user prompt (no Han characters — no word-form mapping attempted; yue_local has no free-prompt channel)",
		}
	}
	scan, unmatched := yueScanStylePrompt(trimmed)
	if len(unmatched) > 0 {
		return trimmed, []string{
			fmt.Sprintf("style: NOT word-form normalized (fail-honest): unrecognized segment(s) %q — the original prompt passes through verbatim, no silent guessing and no invented translation; evidence: the engine may ignore non-English descriptive word forms (YUE-INSTRUMENTAL-SCORE-TRANSFER-1 leg C run2); normalize by expanding the style word map or supplying explicit English style_tags", strings.Join(unmatched, " / ")),
		}
	}
	if len(scan.instruments) == 0 {
		return trimmed, []string{
			fmt.Sprintf("style: NOT word-form normalized (fail-honest): no instrument word recognized in %q (the engine evidence form names the instrument) — the original prompt passes through verbatim, no silent guessing; evidence: YUE-INSTRUMENTAL-SCORE-TRANSFER-1 leg C run2; normalize by naming an instrument or expanding the style word map", trimmed),
		}
	}
	composed := yueComposeEnglishStyle(scan, durationSeconds)
	return composed, []string{
		fmt.Sprintf("style: word-form normalized from the user prompt (map: %s) — composed an English instrument+texture+role+duration descriptive sentence; evidence: the engine's style→timbre mapping consumed English descriptive word forms while a Chinese short style was ignored (YUE-INSTRUMENTAL-SCORE-TRANSFER-1 leg C run2, user-ear gate); no engine suppression is claimed and user listening remains the acceptance gate", strings.Join(scan.pairs, ", ")),
	}
}

// yueFormatSeconds renders the requested duration without a trailing
// ".0" (60 -> "60", 45.5 -> "45.5").
func yueFormatSeconds(v float64) string {
	return fmt.Sprintf("%g", v)
}
