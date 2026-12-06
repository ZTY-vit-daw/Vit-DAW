// Command vitsrcpreset is the CLI face of internal/srcpreset for the 459
// real-stack capture device (coord/runs/SRC-TIMBRE-V3-PRESET-1/). Subcommands
// are deterministic and read-only over their inputs; JSON on stdout, exit 2
// on data errors with the reason on stderr.
//
// Subcommands:
//
//	candidates --root <factoryRoot> [--top N] [--min-score S]
//	    enumerate + rank melody-slot candidates from the Surge factory index.
//
//	transcript <fxp...>
//	    parse vendor presets into transcripts.
//
//	plan --transcript <t.json> --surface <rows.json> [--aliases <a.json>]
//	    bridge a transcript onto runtime surface rows and print the typed
//	    write plan.
//
//	verify-state --file <state.txt>
//	    run the template ingest gate (JUCE outer roundtrip + sha256).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"vit-daw-agent/internal/instruments"
	"vit-daw-agent/internal/instruments/adapters"
	"vit-daw-agent/internal/srcpreset"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fail("encode json: %v", err)
	}
}

func main() {
	if len(os.Args) < 2 {
		fail("usage: vitsrcpreset <candidates|transcript|plan|verify-state> [flags]")
	}
	switch os.Args[1] {
	case "candidates":
		fs := flag.NewFlagSet("candidates", flag.ExitOnError)
		root := fs.String("root", instruments.DefaultFactoryRoot(), "Surge factory patch root")
		top := fs.Int("top", 40, "limit ranked candidates")
		minScore := fs.Int("min-score", 0, "drop candidates below this score")
		if err := fs.Parse(os.Args[2:]); err != nil {
			fail("flags: %v", err)
		}
		index, err := instruments.BuildFactoryIndex(*root)
		if err != nil {
			fail("factory index: %v", err)
		}
		cands, err := srcpreset.BuildCandidates(index, srcpreset.Options{TopN: *top, MinScore: *minScore})
		if err != nil {
			fail("candidates: %v", err)
		}
		printJSON(map[string]any{
			"root":            index.Root,
			"index_patches":   len(index.Patches),
			"index_invalid":   index.InvalidCount,
			"candidate_count": len(cands),
			"candidates":      cands,
		})
	case "transcript":
		fs := flag.NewFlagSet("transcript", flag.ExitOnError)
		if err := fs.Parse(os.Args[2:]); err != nil {
			fail("flags: %v", err)
		}
		if fs.NArg() == 0 {
			fail("transcript requires at least one .fxp path")
		}
		out := make([]*srcpreset.PresetTranscript, 0, fs.NArg())
		for _, p := range fs.Args() {
			t, err := srcpreset.ParsePresetFile(p)
			if err != nil {
				fail("transcript %q: %v", p, err)
			}
			out = append(out, t)
		}
		printJSON(map[string]any{"transcripts": out})
	case "plan":
		fs := flag.NewFlagSet("plan", flag.ExitOnError)
		tPath := fs.String("transcript", "", "transcript JSON (single object with transcripts[])")
		sPath := fs.String("surface", "", "surface rows JSON (array)")
		aPath := fs.String("aliases", "", "aliases JSON (stream name -> param_id)")
		mPath := fs.String("manifest", "", "adapter manifest JSON (467: aliases + control-type table from the manifest; overrides --aliases)")
		if err := fs.Parse(os.Args[2:]); err != nil {
			fail("flags: %v", err)
		}
		if *tPath == "" || *sPath == "" {
			fail("plan requires --transcript and --surface")
		}
		var manifest *adapters.Manifest
		if *mPath != "" {
			m, err := adapters.LoadManifestFile(*mPath)
			if err != nil {
				fail("load manifest: %v", err)
			}
			manifest = m
		}
		var envelope struct {
			Transcripts []*srcpreset.PresetTranscript `json:"transcripts"`
		}
		raw, err := os.ReadFile(*tPath)
		if err != nil {
			fail("read transcript: %v", err)
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			fail("parse transcript json: %v", err)
		}
		if len(envelope.Transcripts) == 0 {
			fail("transcript file has no transcripts[] entries")
		}
		var rows []srcpreset.SurfaceRow
		sRaw, err := os.ReadFile(*sPath)
		if err != nil {
			fail("read surface: %v", err)
		}
		if err := json.Unmarshal(sRaw, &rows); err != nil {
			fail("parse surface json: %v", err)
		}
		aliases := map[string]string{}
		if *aPath != "" {
			aRaw, err := os.ReadFile(*aPath)
			if err != nil {
				fail("read aliases: %v", err)
			}
			if err := json.Unmarshal(aRaw, &aliases); err != nil {
				fail("parse aliases json: %v", err)
			}
		}
		result := make([]map[string]any, 0, len(envelope.Transcripts))
		for _, t := range envelope.Transcripts {
			var report *srcpreset.BridgeReport
			var steps []srcpreset.WriteStep
			if manifest != nil {
				// 467 manifest-driven plan: aliases + conversion table from
				// the adapter manifest (targets missing from the surface are
				// withheld and disclosed in the bridge report).
				report, steps = srcpreset.BuildWritePlanWithManifest(t, rows, manifest)
			} else {
				report, steps = srcpreset.BuildWritePlan(t, rows, aliases)
			}
			result = append(result, map[string]any{
				"source_path":    t.SourcePath,
				"meta":           t.Meta,
				"bridge":         report,
				"write_plan":     steps,
				"wavetable_risk": t.WavetableRisk,
				"warnings":       t.Warnings,
			})
		}
		printJSON(map[string]any{"plans": result})
	case "verify-state":
		fs := flag.NewFlagSet("verify-state", flag.ExitOnError)
		file := fs.String("file", "", "state attribute text file")
		if err := fs.Parse(os.Args[2:]); err != nil {
			fail("flags: %v", err)
		}
		if *file == "" {
			fail("verify-state requires --file")
		}
		raw, err := os.ReadFile(*file)
		if err != nil {
			fail("read state: %v", err)
		}
		report := srcpreset.IngestStateAttr(*file, string(raw))
		printJSON(report)
		if !report.Acceptable {
			os.Exit(2)
		}
	default:
		fail("unknown subcommand %q", os.Args[1])
	}
}
