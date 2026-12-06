// Package compositionplans implements the composition plan store defined by
// COMPOSITION-PLAN-CONTRACT-1 (§2 schema v0, §3.2 lifecycle, §3.4 versioning,
// §6 decision log) and card 494 COMPOSITION-PLAN-STORE-1.
//
// One active prose-first plan per project lives as standard .json documents
// inside the V2 agent store
// (`<agentStoreRoot>/<projectUUID>/composition_plans/plan.json` plus an
// immutable snapshot per revision under `revisions/rev_<n>.json`), so
// save_as fork and directory relocation are carried automatically by
// projectstore: every file is .json and every document carries the top-level
// `project_uuid` key that projectstore rebindValue rewrites (contract P3).
//
// Contract anchors (coord/runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md):
//   - §2.2 field table: schema_version `vit_composition_plan.v0` fails closed
//     on read and write; plan_id `plan_` + 16 lowercase hex chars
//     (crypto/rand), generated once, immutable; prose/list bounds per the
//     field table; plan.json total size 32 KB is a soft limit (disclose,
//     never reject).
//   - §3.2 lifecycle: atomic writes (temp file + rename); a missing plan.json
//     is an honest empty state (no eager creation, no error); corrupted JSON
//     fails loudly; snapshot tri-state present / missing / integrity_mismatch
//     is disclosed, never silently deleted or rebuilt.
//   - §3.4 versioning: a save with substantive content change bumps the
//     revision, writes the snapshot first, then updates plan.json;
//     timestamp/disclosure-only updates do not bump.
//   - §6 decision log (user ruling T2 = a): decisions[] lives inside the plan
//     document, append-only, closed kind set (unknown kinds rejected on
//     write).
//
// The scoredrafts package is the storage precedent this package mirrors
// (version key fail-closed, stable asset id, tri-state disclosure, atomic
// writes, soft limits).
package compositionplans

import "time"

// PlanSchemaVersion is the only accepted schema_version for plan.json and
// revision snapshots. Any other value fails closed on read and write
// (contract §2.2).
const PlanSchemaVersion = "vit_composition_plan.v0"

// Storage layout and limit constants (contract §2.2, card 494).
const (
	PlanFileName     = "plan.json"
	RevisionsDirName = "revisions"
	StoreDirName     = "composition_plans"
	PlanIDPrefix     = "plan_"
	PlanIDHexLength  = 16 // 16 lowercase hex chars after the prefix

	// SoftMaxPlanBytes is the plan.json whole-document soft limit (ruling
	// T6): over-limit is disclosed, never rejected.
	SoftMaxPlanBytes = int64(32 * 1024)
)

// Prose and list bounds from the contract §2.2 field table. Field bounds are
// hard (writes are rejected); only SoftMaxPlanBytes is soft.
const (
	MaxBriefSeedRunes     = 600
	MaxGoalDecisionRunes  = 500
	MaxGoalRationaleRunes = 400
	// Palette/form bounds: decision ≤600, rationale ≤400.
	MaxSectionDecisionRunes  = 600
	MaxSectionRationaleRunes = 400
	// Per-entry prose fields (rule text/rationale, decision summary/why/
	// trigger) share the 240-rune entry bound; each field is bounded
	// separately (executor interpretation of "每条 ≤240 runes").
	MaxEntryProseRunes = 240
	MinRules           = 3
	MaxRules           = 5
	// open_questions: storage layer allows 0–5 (ruling supplement; the
	// generation turn may use up to 5, behaviour guidance converges to ≤3).
	MaxOpenQuestionTextRunes = 200
	MinOpenQuestions         = 0
	MaxOpenQuestions         = 5
	MaxAssumptionTextRunes   = 160
	MaxAssumptions           = 4
	MaxFirstMoveRunes        = 300
	MaxHooks                 = 5
	MaxSketchRefs            = 4
)

// BarAddressingLimitation is the fixed limitations.bar_addressing text
// (contract §2.2: 固定文案, following the edu bar gate semantics). The store
// authors this field on every save; callers do not supply it.
const BarAddressingLimitation = "range_bars 锚定要求恒定 tempo 与单一拍号（music_context gate）；任一不满足，bar 类 hook 一律 unverifiable 并披露原因，不猜测。"

// Axis is one prose axis with the two-column Rationale+Decision shape
// (contract §2.1). Used for goal and form_hypothesis.
type Axis struct {
	Decision  string `json:"decision"`
	Rationale string `json:"rationale,omitempty"`
}

// MaterialRef links the palette axis to a score draft asset or a prose
// reference (contract §2.2 palette row).
type MaterialRef struct {
	DraftAssetID string `json:"draft_asset_id,omitempty"`
	Note         string `json:"note,omitempty"`
}

// PaletteAxis is the palette prose axis plus its optional material_refs.
type PaletteAxis struct {
	Decision     string        `json:"decision"`
	Rationale    string        `json:"rationale,omitempty"`
	MaterialRefs []MaterialRef `json:"material_refs,omitempty"`
}

// RuleCheck is the explicit check-tier of one operational rule (contract
// §2.2 rules row): checkable rules hook a hook id, ear-only rules stay
// manual_ear, deferred rules stay none.
type RuleCheck string

const (
	RuleCheckNone      RuleCheck = "none"
	RuleCheckHook      RuleCheck = "hook"
	RuleCheckManualEar RuleCheck = "manual_ear"
)

// KnownRuleChecks is the closed v0 set of rule check tiers.
var KnownRuleChecks = map[RuleCheck]bool{
	RuleCheckNone:      true,
	RuleCheckHook:      true,
	RuleCheckManualEar: true,
}

// Rule is one operational rule (contract §2.2 rules row; §2.3 example).
type Rule struct {
	RuleID    string    `json:"rule_id"` // "rule_N"
	Text      string    `json:"text"`
	Rationale string    `json:"rationale,omitempty"`
	Check     RuleCheck `json:"check"`
	HookIDs   []string  `json:"hook_ids,omitempty"`
}

// OpenQuestion is one not-yet-decided question (contract §2.2). Answered
// questions become decisions[] entries (kind question_resolved) instead of
// being deleted in place.
type OpenQuestion struct {
	QuestionID string `json:"question_id"` // "q_N"
	Text       string `json:"text"`
}

// Assumption is one explicit default choice (propose-don't-interrogate
// sediment, contract §2.2 assumptions row).
type Assumption struct {
	Text string `json:"text"`
}

// FirstMove is the concrete next step (contract §2.2 first_move row).
type FirstMove struct {
	Text      string `json:"text"`
	SketchRef string `json:"sketch_ref,omitempty"` // draft_asset_id
}

// HookTargetScope is the unified addressing scope of a hook target or
// reference (contract §3.3): draft (read the draft library payload,
// kernel-free), clip or track (resolve through the kernel at check time).
type HookTargetScope string

const (
	ScopeDraft HookTargetScope = "draft"
	ScopeClip  HookTargetScope = "clip"
	ScopeTrack HookTargetScope = "track"
)

// KnownTargetScopes is the closed v0 set of addressing scopes.
var KnownTargetScopes = map[HookTargetScope]bool{
	ScopeDraft: true,
	ScopeClip:  true,
	ScopeTrack: true,
}

// HookTarget is the unified addressing shape (contract §3.3):
// {scope, draft_asset_id? | clip_id? | track_ref?, range_beats?: [s,e) |
// range_bars?: [f,l]}. range_beats is a half-open beat window;
// range_bars a closed bar window whose tempo/timesig conversion basis is
// checked at check time (edu bar gate precedent), not at storage time.
type HookTarget struct {
	Scope        HookTargetScope `json:"scope"`
	DraftAssetID string          `json:"draft_asset_id,omitempty"`
	ClipID       string          `json:"clip_id,omitempty"`
	TrackRef     string          `json:"track_ref,omitempty"`
	RangeBeats   *[2]float64     `json:"range_beats,omitempty"`
	RangeBars    *[2]int         `json:"range_bars,omitempty"`
}

// Known hook kinds (contract §5.2, v0). Hooks carrying other kinds stay in
// the document, flag unknown_fields, and are refused execution upstream
// (check tool, card 495) — never rejected at storage level (contract §2.2
// unknown_fields row, §8 R8).
const (
	HookKindIntervalCompare       = "interval_compare"
	HookKindTransformationPresent = "transformation_present"
	HookKindPropertyWindow        = "property_window"
	HookKindStructureShape        = "structure_shape"
)

// KnownHookKinds is the closed v0 set of hook kinds this version can check.
var KnownHookKinds = map[string]bool{
	HookKindIntervalCompare:       true,
	HookKindTransformationPresent: true,
	HookKindPropertyWindow:        true,
	HookKindStructureShape:        true,
}

// Hook is one registered, checkable claim — the only structured face of the
// plan (contract §2.2 hooks row, §5.2).
type Hook struct {
	HookID    string         `json:"hook_id"`
	Kind      string         `json:"kind"`
	Claim     string         `json:"claim"`
	Target    HookTarget     `json:"target"`
	Reference *HookTarget    `json:"reference,omitempty"` // second window for interval_compare
	Judge     string         `json:"judge,omitempty"`     // edu judge registry name (interval_compare)
	Property  string         `json:"property,omitempty"`  // property_window metric name
	Params    map[string]any `json:"params,omitempty"`    // open-ended per-kind parameters
	BindsRule string         `json:"binds_rule,omitempty"`
}

// HookCheckBlocked reports whether the check leg (card 495) must refuse to
// execute this hook: unknown kinds and unknown scopes are preserved and
// disclosed by the store but can never be evaluated by this version
// (contract §2.2 unknown_fields row, §8 R8).
func HookCheckBlocked(h Hook) bool {
	return !KnownHookKinds[h.Kind] || !KnownTargetScopes[h.Target.Scope]
}

// PromotedClip records one draft→clip promotion outcome (contract §3.3).
// ClipID is a weak link: the check leg re-resolves track_ref → clip at check
// time and never hard-asserts the recorded id (ruling T5).
type PromotedClip struct {
	TrackRef           string  `json:"track_ref"`
	ClipID             string  `json:"clip_id,omitempty"`
	StartBeats         float64 `json:"start_beats"`
	RecordedAtRevision int     `json:"recorded_at_revision"`
}

// SketchRef is one plan↔draft link (contract §2.2 sketch_refs row).
type SketchRef struct {
	DraftAssetID string         `json:"draft_asset_id"`
	Note         string         `json:"note,omitempty"`
	Promoted     []PromotedClip `json:"promoted,omitempty"`
}

// DecisionKind is the closed v0 kind set of the append-only decision log
// (contract §6, user ruling T2 = a). Unknown kinds are rejected on write
// (card 494 item 4); on read they are preserved and disclosed via
// unknown_fields (card 494 item 6: reads never reject over future-version
// content; the identity and schema keys are the only read fail-closed
// surfaces).
type DecisionKind string

const (
	DecisionPlanEdit         DecisionKind = "plan_edit"
	DecisionMusicEdit        DecisionKind = "music_edit"
	DecisionQuestionResolved DecisionKind = "question_resolved"
	DecisionRejectedAttempt  DecisionKind = "rejected_attempt"
	DecisionAuditionFeedback DecisionKind = "audition_feedback"
)

// KnownDecisionKinds is the closed v0 set of decision log kinds.
var KnownDecisionKinds = map[DecisionKind]bool{
	DecisionPlanEdit:         true,
	DecisionMusicEdit:        true,
	DecisionQuestionResolved: true,
	DecisionRejectedAttempt:  true,
	DecisionAuditionFeedback: true,
}

// DecisionEntry is one append-only decision log entry (contract §2.2
// decisions row, §6). evidence_refs may point at journal action ids or
// trajectory event ids as cross-references — never copies (contract §6).
type DecisionEntry struct {
	At           time.Time    `json:"at"`
	Revision     int          `json:"revision"`
	Kind         DecisionKind `json:"kind"`
	Summary      string       `json:"summary"`
	Why          string       `json:"why,omitempty"`
	Trigger      string       `json:"trigger,omitempty"`
	EvidenceRefs []string     `json:"evidence_refs,omitempty"`
}

// RevisionEntry is one append-only revisions_index row: the tamper-evidence
// chain for the immutable snapshots (contract §2.2). SHA256 is measured over
// the exact snapshot file bytes (card 494 R1).
type RevisionEntry struct {
	Revision int       `json:"revision"`
	File     string    `json:"file"` // "revisions/rev_<n>.json", slash separated
	SHA256   string    `json:"sha256"`
	At       time.Time `json:"at"`
	Note     string    `json:"note,omitempty"`
}

// Limitations carries the fixed single-tempo disclosure (contract §2.2). The
// store authors BarAddressing on every save from
// BarAddressingLimitation; callers do not supply it.
type Limitations struct {
	BarAddressing string `json:"bar_addressing"`
}

// Plan is the vit_composition_plan.v0 document (contract §2.2 field table).
//
// ProjectUUID deliberately uses the JSON key `project_uuid` so the
// projectstore rebindTree rules rewrite it automatically on save_as fork
// (contract P3); a mismatch with the active store identity fails closed on
// reopen (§2.2).
//
// RevisionsIndex is omitted from revision snapshots (files under revisions/)
// because its sha256 column hashes the snapshot bytes — a snapshot carrying
// its own hash could never exist. plan.json is the only document holding the
// index (executor decision, documented in the run progress notes).
//
// Newly added fields must be omitempty and preserve the meaning of old
// records without them (repo discipline §11, scoredrafts §3.8 precedent).
type Plan struct {
	SchemaVersion  string         `json:"schema_version"` // vit_composition_plan.v0, fail-closed
	ProjectUUID    string         `json:"project_uuid"`
	PlanID         string         `json:"plan_id"` // plan_ + 16 hex, immutable
	Revision       int            `json:"revision"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	BriefSeed      string         `json:"brief_seed"`
	Goal           Axis           `json:"goal"`
	Palette        PaletteAxis    `json:"palette"`
	FormHypothesis Axis           `json:"form_hypothesis"`
	Rules          []Rule         `json:"rules"`
	OpenQuestions  []OpenQuestion `json:"open_questions"`
	Assumptions    []Assumption   `json:"assumptions"`
	FirstMove      FirstMove      `json:"first_move"`
	Hooks          []Hook         `json:"hooks"`
	SketchRefs     []SketchRef    `json:"sketch_refs"`
	Limitations    Limitations    `json:"limitations"`
	// RevisionsIndex is omitempty because revision snapshots omit it (its
	// sha256 column hashes the snapshot bytes — self-reference impossible);
	// plan.json always carries it (the store keeps the slice non-nil).
	RevisionsIndex []RevisionEntry `json:"revisions_index,omitempty"`
	Decisions      []DecisionEntry `json:"decisions"`
	// UnknownFields flags documents carrying fields or kinds this version
	// does not know (future schema): keep the plan, reveal it, and refuse
	// execution of the unknown entries upstream (§2.2 unknown_fields row).
	UnknownFields bool `json:"unknown_fields,omitempty"`
}

// Present reports whether the plan exists (a missing plan.json loads as the
// empty default with Present() == false; card 494 item 5: no eager file
// creation, no error).
func (p Plan) Present() bool {
	return p.PlanID != ""
}

// SaveSpec is the caller-provided input for saving a plan. It always carries
// the full replacement content of every prose section and list; the store
// derives identity (plan_id), revision numbering, snapshot files, the
// limitations disclosure and the revisions_index itself. Callers never pass
// file paths, plan ids, schema versions or revisions_index rows.
type SaveSpec struct {
	BriefSeed      string
	Goal           Axis
	Palette        PaletteAxis
	FormHypothesis Axis
	Rules          []Rule
	OpenQuestions  []OpenQuestion
	Assumptions    []Assumption
	FirstMove      FirstMove
	Hooks          []Hook
	SketchRefs     []SketchRef
	// AppendDecisions are appended to the existing decision log (append-only;
	// existing entries are never rewritten). Entry At/Revision zero values
	// are filled by the store; a non-zero Revision must match the revision
	// being persisted.
	AppendDecisions []DecisionEntry
	// RevisionNote lands as one plan_edit decision entry after
	// AppendDecisions (contract §7.1: the note lands in decisions[]).
	// REQUIRED — enforced by Save — when an existing plan is revised and its
	// hooks change substantively (contract §3.4: v0 enforcement = the
	// revision_note being mandatory for such saves; the T8 = a "no hard
	// gate" ruling concerns check results blocking nobody, not this
	// requirement). Optional for plan creation and for revisions that leave
	// the hooks unchanged.
	RevisionNote string
}

// SaveOutcome reports what one Save call did.
type SaveOutcome struct {
	// Plan is the persisted document state.
	Plan Plan
	// Revised is true when the revision was bumped and a new immutable
	// snapshot written (substantive content change, contract §3.4).
	Revised bool
	// HooksChanged mirrors whether any hook content changed relative to the
	// previous revision (informational; a substantive hook change without
	// RevisionNote is rejected, not disclosed).
	HooksChanged bool
	// Usage is the plan.json soft-limit disclosure (ruling T6).
	Usage SoftLimitUsage
}

// SoftLimitUsage discloses plan.json size against the ruling T6 soft
// threshold. Over-limit is a disclosure flag only; writes are never rejected.
type SoftLimitUsage struct {
	PlanBytes int64  `json:"plan_bytes"`
	BytesOver bool   `json:"bytes_over"`
	Detail    string `json:"detail,omitempty"`
}

// HasOverLimit reports whether the soft threshold is exceeded.
func (u SoftLimitUsage) HasOverLimit() bool {
	return u.BytesOver
}

// IntegrityState is the reopen tri-state of one revision snapshot
// (contract §3.2, mirrored from scoredrafts): present (file exists and hash
// matches), missing (snapshot file lost), integrity_mismatch (snapshot
// bytes hash to something else).
type IntegrityState string

const (
	StatePresent  IntegrityState = "present"
	StateMissing  IntegrityState = "missing"
	StateMismatch IntegrityState = "integrity_mismatch"
)

// VerifiedRevision couples one revisions_index row with its reopen
// verification outcome. missing / integrity_mismatch rows are revealed
// as-is: index rows and snapshot files are never silently deleted or
// rebuilt (contract §3.2).
type VerifiedRevision struct {
	RevisionEntry
	// State is the tri-state verdict for this snapshot.
	State IntegrityState
	// Divergences lists layout/hash findings; empty when clean.
	Divergences []string
}

// VerifyReport aggregates one reopen verification pass.
type VerifyReport struct {
	// Plan is the loaded document.
	Plan Plan
	// PlanDivergences lists document-level findings: unknown top-level or
	// nested fields, unknown kinds, broken unique keys, index gaps and
	// orphan snapshot files. Empty when clean.
	PlanDivergences []string
	// Revisions is the per-snapshot tri-state verification.
	Revisions []VerifiedRevision
	// Usage is the plan.json soft-limit disclosure.
	Usage SoftLimitUsage
}
