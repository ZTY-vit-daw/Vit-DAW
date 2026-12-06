package srcpreset

import (
	"os"
	"path/filepath"
	"testing"

	"vit-daw-agent/internal/instruments"
)

// makeFakeFactory writes minimal fake .fxp files (CcnK/FPCh headers on the
// first two categories, one header-less invalid file) into dir and returns
// the built index. Test state stays inside t.TempDir.
func makeFakeFactory(t *testing.T) instruments.FactoryIndex {
	t.Helper()
	root := t.TempDir()
	files := map[string][]string{
		"Keys":    {"Church.fxp", "Soft Suitcase.fxp", "Rhodes Thing.fxp", "House Organ.fxp", "Digi Harpsi.fxp", "Broken.fxp"},
		"Mallets": {"Marimba Funk.fxp", "Glass Bells.fxp"},
		"Plucks":  {"Kioto Pluck.fxp"},
		"Basses":  {"Thunder Bass.fxp", "Sub 808.fxp"},
		"Leads":   {"Random Saw.fxp"},
		"Percussion": {"Dance Kit.fxp"},
		"FX":      {"Riser FX.fxp"},
	}
	for category, names := range files {
		dir := filepath.Join(root, category)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		for _, name := range names {
			content := append([]byte("CcnK\x00\x00\x00\x00FPCh\x00\x00\x00\x01"), []byte("filler")...)
			if name == "Broken.fxp" {
				content = []byte("not a preset")
			}
			if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
		}
	}
	index, err := instruments.BuildFactoryIndex(root)
	if err != nil {
		t.Fatalf("build index: %v", err)
	}
	return index
}

func TestBuildCandidatesRanksAndExcludes(t *testing.T) {
	index := makeFakeFactory(t)
	cands, err := BuildCandidates(index, Options{})
	if err != nil {
		t.Fatalf("build candidates: %v", err)
	}
	byName := map[string]Candidate{}
	for _, c := range cands {
		if _, dup := byName[c.Name]; dup {
			t.Fatalf("duplicate candidate %s", c.Name)
		}
		byName[c.Name] = c
	}

	// Negative-word exclusions: drums/bass/lead/fx families never surface.
	for _, banned := range []string{"Thunder Bass", "Sub 808", "Random Saw", "Dance Kit", "Riser FX"} {
		if _, ok := byName[banned]; ok {
			t.Fatalf("candidate %s must be excluded by negative words", banned)
		}
	}

	// Family resolution.
	cases := map[string]Family{
		"Rhodes Thing":  FamilyEPiano,
		"Soft Suitcase": FamilyEPiano,
		"Church":        FamilyOrgan,
		"House Organ":   FamilyOrgan,
		"Marimba Funk":  FamilyMallet,
		"Glass Bells":   FamilyMallet,
		"Kioto Pluck":   FamilyPluck,
		"Digi Harpsi":   FamilyPluck,
	}
	for name, want := range cases {
		c, ok := byName[name]
		if !ok {
			t.Fatalf("candidate %s missing", name)
		}
		if c.Family != want {
			t.Fatalf("candidate %s family=%s want %s", name, c.Family, want)
		}
		if !c.HeaderOK {
			t.Fatalf("candidate %s header must be ok", name)
		}
		if c.ProbeStatus != ProbePending {
			t.Fatalf("candidate %s must start pending", name)
		}
	}

	// EP presets outrank keys-misc/organ via lexicon score; header-less
	// Broken.fxp is excluded from candidates entirely.
	if _, ok := byName["Broken"]; ok {
		t.Fatalf("header-invalid preset must not become a candidate")
	}
	if c, ok := byName["Rhodes Thing"]; !ok || c.Score < 60 {
		t.Fatalf("EP lexicon score missing: %+v", c)
	}

	// Deterministic order: score desc, then category, then name.
	for i := 1; i < len(cands); i++ {
		prev, cur := cands[i-1], cands[i]
		if prev.Score > cur.Score {
			continue
		}
		if prev.Score < cur.Score {
			t.Fatalf("order violated at %d: %+v before %+v", i, prev, cur)
		}
		if prev.Category > cur.Category || (prev.Category == cur.Category && prev.Name > cur.Name) {
			t.Fatalf("tie order violated at %d: %+v before %+v", i, prev, cur)
		}
	}
}

func TestBuildCandidatesTopNAndMinScore(t *testing.T) {
	index := makeFakeFactory(t)
	all, err := BuildCandidates(index, Options{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(all) < 5 {
		t.Fatalf("expected at least 5 candidates, got %d", len(all))
	}
	top3, err := BuildCandidates(index, Options{TopN: 3})
	if err != nil {
		t.Fatalf("build top3: %v", err)
	}
	if len(top3) != 3 {
		t.Fatalf("top3 len=%d", len(top3))
	}
	for i := range top3 {
		if top3[i].Name != all[i].Name {
			t.Fatalf("top3 mismatch at %d: %s vs %s", i, top3[i].Name, all[i].Name)
		}
	}
	strict, err := BuildCandidates(index, Options{MinScore: 60})
	if err != nil {
		t.Fatalf("build strict: %v", err)
	}
	for _, c := range strict {
		if c.Score < 60 {
			t.Fatalf("min-score leak: %+v", c)
		}
	}
}

func TestTopByFamilyOnePerFamily(t *testing.T) {
	index := makeFakeFactory(t)
	cands, err := BuildCandidates(index, Options{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	top := TopByFamily(cands)
	seen := map[Family]bool{}
	for _, c := range top {
		if seen[c.Family] {
			t.Fatalf("family %s repeated in top list", c.Family)
		}
		seen[c.Family] = true
	}
	if !seen[FamilyEPiano] || !seen[FamilyOrgan] || !seen[FamilyPluck] || !seen[FamilyMallet] {
		t.Fatalf("expected epiano/organ/pluck/mallet representation, got %v", seen)
	}
}

func TestBuildCandidatesEmptyIndexFails(t *testing.T) {
	empty := instruments.FactoryIndex{Root: t.TempDir()}
	if _, err := BuildCandidates(empty, Options{}); err == nil {
		t.Fatalf("empty index must fail-honest")
	}
}
