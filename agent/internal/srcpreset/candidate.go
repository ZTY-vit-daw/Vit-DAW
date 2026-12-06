package srcpreset

import (
	"fmt"
	"sort"
	"strings"

	"vit-daw-agent/internal/instruments"
)

// Family is the M2 melody timbre family a factory preset may serve. The 459
// card orders the search: piano-like keys first, then EP / mallet / organ /
// pluck families ("clean tone with pitch definition") when an acoustic piano
// voice is missing. ClassKeysMisc presets from the Keys category are kept as
// a low-priority fallback family.
type Family string

const (
	FamilyPiano    Family = "piano"
	FamilyEPiano   Family = "epiano"
	FamilyMallet   Family = "mallet"
	FamilyOrgan    Family = "organ"
	FamilyPluck    Family = "pluck"
	FamilyKeysMisc Family = "keys_misc"
)

// familyPriority ranks families for the M2 melody slot. Lower = better.
var familyPriority = map[Family]int{
	FamilyPiano:    0,
	FamilyEPiano:   1,
	FamilyMallet:   2,
	FamilyOrgan:    3,
	FamilyPluck:    4,
	FamilyKeysMisc: 5,
}

// familyWords are the deterministic lexicon rules mapping preset name words
// onto a family. Earlier rules outrank later ones per name, mirroring the
// order-sensitive discipline of instruments.classTerms. All matching is
// lowercase substring on the preset name.
var familyWords = []struct {
	family Family
	words  []string
	score  int
}{
	{FamilyEPiano, []string{"rhodes", "wurlitzer", "electric piano", "e-piano", "ep ", " dx", "dx ", "tines", "suitcase"}, 60},
	{FamilyPiano, []string{"piano", "pianet"}, 60},
	{FamilyOrgan, []string{"organ", "drawbar", "hammond", "church", "chapel", "leslie", "tone wheel", "tonewheel"}, 50},
	{FamilyMallet, []string{"marimba", "vibraphone", "vibes", "xylophone", "glockenspiel", "celesta", "celeste", "bell", "glass", "music box", "mallet", "chime", "kalimba", "steel drum"}, 45},
	{FamilyPluck, []string{"pluck", "kioto", "guitar", "harpsichord", "harpsi", "clavinet", "clav", "harp", "koto", "shamisen", "banjo", "sitar", "kalimba"}, 40},
	{FamilyKeysMisc, []string{"key", "keyboard"}, 15},
}

// negativeWords exclude a preset from the melody-slot candidate set when they
// appear as a whole name token (substring matching would misfire: "harpsi"
// contains "arp", "suitcase" contains "sub"). The percussion kit words
// matter: the Percussion category streams one-shots for the drum track,
// which 459 leaves untouched (melody-only swap).
var negativeWords = map[string]bool{
	"drum": true, "drums": true, "kit": true, "kick": true, "snare": true,
	"cymbal": true, "cymbals": true, "hat": true, "hats": true,
	"percussion": true, "perc": true, "bass": true, "basses": true, "sub": true,
	"808": true, "lead": true, "leads": true, "saw": true, "noise": true,
	"fx": true, "effect": true, "effects": true, "riser": true,
	"downlift": true, "sweep": true, "atmo": true, "pad": true, "pads": true,
	"drone": true, "vocoder": true, "voice": true, "voices": true,
	"choir": true, "vocal": true, "vocals": true, "formant": true,
	"talkbox": true, "sequence": true, "sequences": true, "arp": true,
	"arpeggio": true, "loop": true, "loops": true,
}

// categoryPrior assigns a family prior to whole factory categories (the
// directory-scan half of the enumeration). Categories absent here can still
// contribute via lexicon word hits.
var categoryPrior = map[string]Family{
	"keys":    FamilyKeysMisc,
	"plucks":  FamilyPluck,
	"mallets": FamilyMallet,
}

// ProbeStatus models the 309 lesson: a preset is a candidate only after the
// real-stack probe proves it sounds (RT-SILENT families are excluded and
// registered, never silently dropped). Candidates start pending.
type ProbeStatus string

const (
	ProbePending           ProbeStatus = "pending"
	ProbeAlive             ProbeStatus = "probe_alive"
	ProbeExcludedSilent    ProbeStatus = "excluded_rt_silent"
	ProbeExcludedDefect    ProbeStatus = "excluded_capture_defect"
)

// Candidate is one ranked factory preset for the M2 melody slot.
type Candidate struct {
	Category   string      `json:"category"`
	Name       string      `json:"name"`
	Path       string      `json:"path"`
	Family     Family      `json:"family"`
	Score      int         `json:"score"`
	Matched    []string    `json:"matched_terms"`
	HeaderOK   bool        `json:"header_ok"`
	ProbeStatus ProbeStatus `json:"probe_status"`
}

// Options tune BuildCandidates. Zero values are valid.
type Options struct {
	// TopN limits the returned candidate count after ranking. 0 = all.
	TopN int
	// MinScore drops candidates scoring below the threshold. 0 = keep all.
	MinScore int
}

// BuildCandidates scans a Surge factory index (384 leg-A read-only face) and
// ranks presets for the M2 melody timbre slot: directory priors (Keys /
// Plucks / Mallets) plus lexicon word hits across every category, with
// negative-word exclusion (drum kits, basses, FX, pads, sequences — the
// melody swap must not pick drum or noise material).
//
// Determinism: the returned slice is sorted by (score desc, category, name).
func BuildCandidates(index instruments.FactoryIndex, opts Options) ([]Candidate, error) {
	if len(index.Patches) == 0 && index.InvalidCount == 0 {
		return nil, fmt.Errorf("surge factory index is empty (root=%q)", index.Root)
	}
	out := make([]Candidate, 0, len(index.Patches))
	for _, patch := range index.Patches {
		cand, ok := evaluate(patch)
		if !ok {
			continue
		}
		if opts.MinScore > 0 && cand.Score < opts.MinScore {
			continue
		}
		out = append(out, cand)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	if opts.TopN > 0 && len(out) > opts.TopN {
		out = out[:opts.TopN]
	}
	return out, nil
}

// evaluate scores one patch; ok=false excludes it (negative words or no
// family signal at all).
func evaluate(patch instruments.FactoryPatch) (Candidate, bool) {
	lower := strings.ToLower(patch.Name)
	category := strings.ToLower(patch.Category)

	// Negative words match whole name tokens so that "harpsi" (h-arp-si) is
	// not killed by the "arp" exclusion.
	for _, tok := range tokenizeOrdered(lower) {
		if negativeWords[tok] {
			return Candidate{}, false
		}
	}

	family := Family("")
	score := 0
	matched := []string{}

	if prior, ok := categoryPrior[category]; ok {
		family = prior
		// Category prior alone is a weak signal; the Keys category is mixed
		// (EP/organ/harpsi/keys_misc) so its base score stays low.
		switch prior {
		case FamilyKeysMisc:
			score += 10
		case FamilyPluck:
			score += 30
		case FamilyMallet:
			score += 30
		}
	}

	for _, rule := range familyWords {
		for _, word := range rule.words {
			if strings.Contains(lower, strings.TrimSpace(word)) {
				if family == "" || familyPriority[rule.family] < familyPriority[family] {
					family = rule.family
				}
				score += rule.score
				matched = append(matched, word)
				break
			}
		}
	}

	if family == "" {
		return Candidate{}, false
	}
	// Invalid-header presets cannot be probe-proven (the 309 discipline:
	// alive-or-registered, never adopted on faith), so they are excluded here
	// and remain visible through instruments.FactoryIndex.InvalidCount.
	if !patch.HeaderOK {
		return Candidate{}, false
	}

	return Candidate{
		Category:    patch.Category,
		Name:        patch.Name,
		Path:        patch.Path,
		Family:      family,
		Score:       score,
		Matched:     matched,
		HeaderOK:    patch.HeaderOK,
		ProbeStatus: ProbePending,
	}, true
}

// TopByFamily returns the highest-ranked candidate per family (first hit in
// the already-ranked slice), preserving rank order. Useful for the ">=3
// candidates, each family represented" listening round.
func TopByFamily(cands []Candidate) []Candidate {
	seen := map[Family]bool{}
	out := []Candidate{}
	for _, c := range cands {
		if !seen[c.Family] {
			seen[c.Family] = true
			out = append(out, c)
		}
	}
	return out
}
