// Package srcpreset implements the 459 card (SRC-TIMBRE-V3-PRESET-1)
// preset-library direct-selection increment: candidate enumeration from the
// Surge XT factory index, vendor .fxp transcripts, the typed bridge from a
// transcript onto the kernel's runtime parameter surface, and the ingest gate
// for kernel-captured state blobs that may be frozen into the template asset
// directory.
//
// Two bounds established by the 384 leg-E forensics and re-verified by the
// 459 zero-stack decode experiment
// (coord/runs/SRC-TIMBRE-V3-PRESET-1/STATE-DECODE-FINDINGS.md):
//
//  1. Offline fxp→state synthesis is NOT viable. The kernel-saved state blob
//     is an opaque deterministic binary whose form contradicts the pinned
//     JUCE source; template-usable states must be captured by the real kernel
//     (load → save → sidecar extraction).
//
//  2. Vendor presets carry their full patch state as readable named
//     parameters inside the .fxp XML chunk, so the loading path that exists
//     today is transcription through the kernel surface:
//     get_plugin_parameters (id/name/value/min/max rows) → set_plugin_param
//     per parameter with read-back verification → save → sidecar state.
//
// This package is read-only with respect to any DAW state: it produces
// candidates, transcripts, write plans and ingest reports as plain data. All
// writes to the template asset directory or to a running kernel happen in the
// real-stack device scripts (coord/runs/SRC-TIMBRE-V3-PRESET-1/), never here.
package srcpreset
