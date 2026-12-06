// Package scoredrafts implements the score draft store defined by
// SCORE-DRAFT-CONTRACT-1 (contract section 3, plan C): unplaced MIDI drafts
// live as standard .mid payloads plus a single index.json manifest inside the
// V2 agent store (`.vit_agent/<projectUUID>/score_drafts/`), so save_as fork
// and directory relocation are carried automatically by projectstore.
//
// Contract anchors (coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md):
//   - §3.1 stable asset id `draft_` + 16 lowercase hex chars (crypto/rand),
//     generated once, never changed; content identity is a separate
//     content_sha256 field.
//   - §3.2 project-scoped drafts; the index key `project_uuid` matches the
//     projectstore rebindTree rewrite rules, so forks rebind automatically.
//   - §3.3 all file references are store-root relative `items/<assetID>.mid`
//     paths (slash separated); absolute path fields are forbidden.
//   - §3.4 manifest is authoritative for time signature / tempo / explicit
//     container length; the container length is never derived from note ends.
//   - §3.5 zero-note drafts with positive container length are legal rest
//     drafts; container length 0 is a legal empty placeholder.
//   - §3.6 atomic writes; reopen reveals missing / integrity_mismatch without
//     silently deleting or rebuilding entries.
//   - §3.7 old projects without score_drafts/ present as an empty library; no
//     eager directory creation (lazy ensure on first write).
//   - §3.8 unknown index schema_version fails closed on both read and write;
//     unknown per-entry fields keep the entry and flag unknown_fields.
//
// This package stores payloads as opaque bytes; SMF encoding stays with the
// callers (bridge/UI cards). verify.go only decodes SMF meta events for
// divergence disclosure (§3.4).
package scoredrafts

import "time"

// IndexSchemaVersion is the only accepted schema_version for index.json.
// Any other value fails closed on read and write (contract §3.8).
const IndexSchemaVersion = "vit_score_drafts.v1"

// Storage layout and soft limit constants (contract §3.3, ruling T7).
const (
	IndexFileName    = "index.json"
	ItemsDirName     = "items"
	StoreDirName     = "score_drafts"
	DraftIDPrefix    = "draft_"
	DraftIDHexLength = 16 // 16 lowercase hex chars after the prefix

	// SoftMaxDraftCount and SoftMaxTotalBytes are disclosure thresholds
	// (ruling T7: over-limit drafts are revealed, never rejected).
	SoftMaxDraftCount = 200
	SoftMaxTotalBytes = int64(10 * 1024 * 1024)
)

// TimeSignature is the v1 constrained time signature snapshot (contract §3.4:
// aligned with the score workbench — denominator 4, single signature).
type TimeSignature struct {
	Numerator   int `json:"numerator"`
	Denominator int `json:"denominator"`
}

// DraftRecord is one manifest entry inside index.json.
//
// Field stability: asset_id and relative_path never change across edits,
// saves, forks, or directory moves (contract §3.1/§3.3). Newly added fields
// must be omitempty and preserve the meaning of old records without them
// (contract §3.8, repo discipline §11).
type DraftRecord struct {
	// AssetID is `draft_` + 16 lowercase hex chars, generated once at
	// creation and immutable afterwards (§3.1).
	AssetID string `json:"asset_id"`
	// RelativePath is `items/<assetID>.mid`, store-root relative with slash
	// separators; absolute paths are forbidden (§3.3).
	RelativePath string `json:"relative_path"`
	// DisplayName is the user-facing draft name (UI leg consumes it).
	DisplayName string `json:"display_name,omitempty"`
	// ContentSHA256 is the SHA-256 hex digest over the exact .mid payload
	// bytes, updated on save and verified on reopen (§3.1).
	ContentSHA256 string `json:"content_sha256"`
	// SizeBytes is the payload size in bytes (disclosure aid, omitempty).
	SizeBytes int64 `json:"size_bytes,omitempty"`
	// TimeSignature is the authoritative signature snapshot (§3.4).
	TimeSignature TimeSignature `json:"time_signature"`
	// TempoBPM is the authoritative tempo snapshot (§3.4).
	TempoBPM float64 `json:"tempo_bpm"`
	// ContainerLengthBeats is the explicit container length in beats (>= 0).
	// It is independent of note content and must never be derived via
	// max(lastNoteEnd, 4) anywhere in the promote/reopen chain (§3.4).
	ContainerLengthBeats float64 `json:"container_length_beats"`
	// NoteCount is the draft note count; 0 with a positive container length
	// is a legal rest draft, 0/0 a legal empty placeholder (§3.5).
	NoteCount int `json:"note_count"`
	// CreatedAt/UpdatedAt are UTC timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// SourceNote is an optional provenance disclosure string.
	SourceNote string `json:"source_note,omitempty"`
	// ArtifactID is a reserved optional mirror mapping for the disclosure
	// leg (ruling T2 = a: unused in v1, additive later, omitempty).
	ArtifactID string `json:"artifact_id,omitempty"`
	// UnknownFields flags entries carrying fields this version does not know
	// (future schema): keep the record, reveal it, and refuse promotion
	// upstream (§3.8).
	UnknownFields bool `json:"unknown_fields,omitempty"`
	// Integrity persists "mismatch" after a reopen observed a hash
	// divergence; it is a disclosure marker, never a deletion trigger (§3.1).
	Integrity string `json:"integrity,omitempty"`
}

// IntegrityState is the reopen tri-state of one draft entry (§3.6):
// present (payload exists and hash matches), missing (payload file lost),
// integrity_mismatch (payload bytes hash to something else).
type IntegrityState string

const (
	StatePresent  IntegrityState = "present"
	StateMissing  IntegrityState = "missing"
	StateMismatch IntegrityState = "integrity_mismatch"
)

// DraftIndex is the index.json document: the single manifest for the whole
// draft library (ruling T6 = single index.json).
//
// ProjectUUID deliberately uses the JSON key `project_uuid` so the
// projectstore rebindTree rules rewrite it automatically on save_as fork
// (contract §3.2). It is a redundancy self-check field: on reopen a mismatch
// with the active store identity fails closed instead of guessing (§3.3).
type DraftIndex struct {
	SchemaVersion string        `json:"schema_version"` // vit_score_drafts.v1, fail-closed
	ProjectUUID   string        `json:"project_uuid"`
	UpdatedAt     time.Time     `json:"updated_at,omitempty"`
	Drafts        []DraftRecord `json:"drafts"`
}

// DraftSpec is the caller-provided input for saving a draft payload. The
// store derives every storage path itself; callers never pass file paths.
type DraftSpec struct {
	// AssetID empty = create a new draft (fresh immutable id); non-empty =
	// edit the existing draft in place, keeping its identity (§3.1).
	AssetID string
	// DisplayName is the user-facing name.
	DisplayName string
	// TimeSignature snapshot; v1 requires denominator 4 (§3.4).
	TimeSignature TimeSignature
	// TempoBPM snapshot; must be > 0 (single tempo v1, §3.4).
	TempoBPM float64
	// ContainerLengthBeats is stored verbatim, never derived or clamped
	// (§3.4). Must be >= 0.
	ContainerLengthBeats float64
	// NoteCount is stored verbatim (rest drafts stay 0, §3.5).
	NoteCount int
	// SourceNote is optional provenance disclosure.
	SourceNote string
}

// VerifiedDraft couples a manifest entry with its reopen verification
// outcome. missing / integrity_mismatch entries are revealed as-is: the index
// row is never silently deleted or rebuilt (§3.6).
type VerifiedDraft struct {
	DraftRecord
	// State is the tri-state verdict for this entry.
	State IntegrityState
	// Divergences lists SMF-meta-vs-manifest disagreements (§3.4) and
	// soft-limit/self-check findings; empty when clean.
	Divergences []string
	// SMFParseError holds a non-fatal parse disclosure when the payload
	// bytes could not be read as a MIDI file (§3.4 fail-honest).
	SMFParseError string
}

// SoftLimitUsage discloses count/bytes usage against ruling T7 thresholds.
// Over-limit is a disclosure flag only; writes are never rejected.
type SoftLimitUsage struct {
	DraftCount int    `json:"draft_count"`
	TotalBytes int64  `json:"total_bytes"`
	CountOver  bool   `json:"count_over"`
	BytesOver  bool   `json:"bytes_over"`
	Detail     string `json:"detail,omitempty"`
}

// HasOverLimit reports whether either soft threshold is exceeded.
func (u SoftLimitUsage) HasOverLimit() bool {
	return u.CountOver || u.BytesOver
}
