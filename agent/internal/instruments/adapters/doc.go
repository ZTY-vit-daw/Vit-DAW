// Package adapters is the instrument-adapter manifest face (card 467
// INSTRUMENT-ADAPTER-MANIFEST-1). A manifest is the share-ready, per-plugin
// interface description that lets the runtime consult a table instead of
// re-researching a plugin on every call (the user ruling behind the card:
// "不能每次调用重新研究，要有音源版 VPS 功能文档").
//
// One manifest file per plugin lives next to this package
// (<identifier>.manifest.json) and is embedded into the binary; machine-local
// overrides may be dropped into the directory named by
// VIT_ADAPTER_MANIFEST_DIR (same identifier replaces the built-in entry).
//
// The manifest carries six blocks:
//
//	identity         identifier + vendor + plugin version + version hash
//	preset_channel   preset loader type: transcribe | program-param | ui-capture | blocked
//	surface_map      stream-name aliases + ordered control-type conversion table
//	families         canonical instrument family tags
//	range_character  range/character annotation (音域与性格)
//	health           known render activity + honest gaps
//	provenance       author + source + created + signature slot (share-ready)
//
// Red line (share-readiness): a manifest is a pure interface description. It
// must never carry vendor preset content (.fxp/.ffp bodies are licensed
// material) — only name mappings, unit/range tables and write recipes.
//
// Load discipline (载入即校验): every manifest passes Validate on parse —
// schema fields, pattern compilability and the version-hash self-check. A
// version hash mismatch against the live plugin routes to the cheap
// surface-diff reconciliation degrade (stub in this card, interface kept:
// MatchResult.Reconcile), never to a silent rebuild.
package adapters
