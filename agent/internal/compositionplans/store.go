package compositionplans

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Sentinel errors exposed for caller-side failure classification.
var (
	// ErrUnsupportedSchema: plan.json schema_version is not
	// vit_composition_plan.v0 — reads refuse to render, writes refuse to
	// overwrite (contract §2.2 fail-closed, mirrored from scoredrafts).
	ErrUnsupportedSchema = errors.New("compositionplans: unsupported plan schema_version")
	// ErrProjectMismatch: plan project_uuid disagrees with the active store
	// identity — fail closed instead of guessing (contract §2.2).
	ErrProjectMismatch = errors.New("compositionplans: plan project identity mismatch")
	// ErrPathEscape: a path reference resolves outside the store root.
	ErrPathEscape = errors.New("compositionplans: plan path escapes store root")
	// ErrInvalidPlanID: plan id does not match the stable id format.
	ErrInvalidPlanID = errors.New("compositionplans: invalid plan id")
	// ErrInvalidSpec: save spec violates v0 constraints (bounds, counts,
	// enums, cross references).
	ErrInvalidSpec = errors.New("compositionplans: invalid plan spec")
	// ErrCorruptPlan: plan.json exists but is not usable (invalid JSON,
	// non-positive revision).
	ErrCorruptPlan = errors.New("compositionplans: plan.json is corrupt")
	// ErrRevisionNotFound: no revisions_index row for the requested
	// snapshot revision.
	ErrRevisionNotFound = errors.New("compositionplans: revision snapshot not found")
	// ErrRevisionNoteRequired: an existing plan's hooks changed
	// substantively but SaveSpec.RevisionNote is empty — such saves are
	// rejected before any byte is written (contract §3.4/§7.1, supervisor
	// ruling on card 494 R2).
	ErrRevisionNoteRequired = errors.New("compositionplans: hooks changed substantively; a revision_note is required")
)

// planIDPattern enforces the stable id format from contract §2.2:
// `plan_` + 16 lowercase hex chars, generated once, immutable afterwards.
var planIDPattern = regexp.MustCompile(`^plan_[0-9a-f]{16}$`)

// draftIDPattern enforces the score draft asset id format for every
// plan→draft link (palette material_refs, first_move.sketch_ref,
// sketch_refs[].draft_asset_id, draft-scope hook targets). Same format as
// scoredrafts §3.1.
var draftIDPattern = regexp.MustCompile(`^draft_[0-9a-f]{16}$`)

// ruleIDPattern / questionIDPattern enforce the contract §2.3 entry id
// shapes ("rule_N", "q_N"). Hook ids have no contract-mandated pattern:
// they only need to be non-empty and unique within the plan (executor
// decision, documented in the run progress notes).
var (
	ruleIDPattern     = regexp.MustCompile(`^rule_[0-9]+$`)
	questionIDPattern = regexp.MustCompile(`^q_[0-9]+$`)
)

// Store addresses one project's composition plan inside the V2 agent store:
// `<project>/.vit_agent/<projectUUID>/composition_plans/` (contract §2.2).
// Use RootForAgentStore plus New from the projectstore Roots.Agent value.
// Every storage path this package ever touches is derived internally from
// revision numbers; callers never supply file paths.
type Store struct {
	Root        string
	ProjectUUID string
}

// RootForAgentStore maps a V2 agent store root (.vit_agent/<uuid>) onto its
// composition_plans subdirectory (contract §2.2).
func RootForAgentStore(agentStoreRoot string) string {
	return filepath.Join(agentStoreRoot, StoreDirName)
}

// New builds a store handle. It performs no filesystem work; missing
// directories stay lazy until the first write (contract §3.2 mirrors the
// scoredrafts §3.7 lazy-ensure semantics: no eager creation on read).
func New(root, projectUUID string) *Store {
	return &Store{
		Root:        filepath.Clean(strings.TrimSpace(root)),
		ProjectUUID: strings.TrimSpace(projectUUID),
	}
}

// Ensure creates the store directory tree. Called only on the write path so
// opening a plan-less project never materializes composition_plans files
// (card 494 item 5).
func (s *Store) Ensure() error {
	return os.MkdirAll(filepath.Join(s.Root, RevisionsDirName), 0o755)
}

// resolveInRoot joins a slash-separated store-root relative reference onto
// the store root and guarantees the result stays inside the root. This is
// the escape guard for every path leaving the document (scoredrafts §3.3
// precedent: no absolute path fields, no traversal).
func (s *Store) resolveInRoot(relative string) (string, error) {
	relative = strings.TrimSpace(relative)
	if relative == "" {
		return "", fmt.Errorf("%w: empty relative path", ErrPathEscape)
	}
	if filepath.IsAbs(relative) || strings.HasPrefix(relative, "\\") || strings.Contains(relative, ":") {
		return "", fmt.Errorf("%w: absolute path %q", ErrPathEscape, relative)
	}
	slash := strings.ReplaceAll(relative, "\\", "/")
	for _, part := range strings.Split(slash, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("%w: bad segment in %q", ErrPathEscape, relative)
		}
	}
	joined := filepath.Join(s.Root, filepath.FromSlash(slash))
	cleanRel, err := filepath.Rel(s.Root, joined)
	if err != nil || filepath.IsAbs(cleanRel) || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q resolves outside store root", ErrPathEscape, relative)
	}
	return joined, nil
}

// snapshotRelativePath is the one and only layout rule for revision
// snapshots (contract §2.2: revisions/rev_<n>.json, slash separated).
func snapshotRelativePath(revision int) string {
	return RevisionsDirName + "/rev_" + strconv.Itoa(revision) + ".json"
}

// Load reads plan.json without creating anything. A missing plan is the
// empty default (card 494 item 5): no directory is created, no migration
// attempted, no error raised — Present() reports false. An unsupported
// schema_version (§2.2 fail-closed) and a project identity mismatch fail
// closed; corrupted JSON fails loudly instead of silently rebuilding
// (§3.2 fail-honest). Future-version fields and kinds keep the document and
// set UnknownFields (§2.2 unknown_fields row).
func (s *Store) Load() (Plan, error) {
	empty := emptyPlan(s.ProjectUUID)
	path := filepath.Join(s.Root, PlanFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return Plan{}, err
	}
	var parsed Plan
	if err := json.Unmarshal(data, &parsed); err != nil {
		return Plan{}, fmt.Errorf("%w: plan.json is not valid JSON: %v", ErrCorruptPlan, err)
	}
	if parsed.SchemaVersion != PlanSchemaVersion {
		return Plan{}, fmt.Errorf("%w: got %q want %q", ErrUnsupportedSchema, parsed.SchemaVersion, PlanSchemaVersion)
	}
	if s.ProjectUUID != "" && strings.TrimSpace(parsed.ProjectUUID) != s.ProjectUUID {
		return Plan{}, fmt.Errorf("%w: plan %q != store %q", ErrProjectMismatch, parsed.ProjectUUID, s.ProjectUUID)
	}
	if !planIDPattern.MatchString(parsed.PlanID) {
		return Plan{}, fmt.Errorf("%w: plan id %q does not match the stable id format", ErrInvalidPlanID, parsed.PlanID)
	}
	if parsed.Revision < 1 {
		return Plan{}, fmt.Errorf("%w: revision must be >= 1, got %d", ErrCorruptPlan, parsed.Revision)
	}
	if len(detectUnknownFieldPaths(data)) > 0 || len(documentUnknownKinds(parsed)) > 0 {
		parsed.UnknownFields = true
	}
	normalizePlanLists(&parsed, true)
	return parsed, nil
}

// Save persists one plan state (contract §3.2/§3.4):
//   - a missing plan is created as revision 1 with a fresh immutable plan_id;
//   - a substantive content change (any prose section or content list
//     differing from the current revision — executor interpretation of T7,
//     documented in the run progress notes) bumps the revision, writes the
//     immutable snapshot FIRST, then updates plan.json;
//   - revising an existing plan whose hooks changed substantively without
//     a RevisionNote is rejected (ErrRevisionNoteRequired) before anything
//     is written; creation and hook-unchanged revisions keep the note
//     optional (contract §3.4/§7.1, supervisor ruling on card 494 R2);
//   - decisions appends, timestamps and disclosure-only updates rewrite
//     plan.json in place without bumping;
//   - all writes are atomic; over-limit plan.json size is disclosed, never
//     rejected (ruling T6 soft limit).
func (s *Store) Save(spec SaveSpec) (SaveOutcome, error) {
	if err := validateSpec(spec); err != nil {
		return SaveOutcome{}, err
	}
	current, err := s.Load()
	if err != nil {
		// Unsupported schema / identity mismatch / corruption fail closed
		// before any byte is written (§2.2, §3.2).
		return SaveOutcome{}, err
	}
	now := time.Now().UTC()

	oldContent := contentOf(current)
	newContent := normalizeContent(contentOf(Plan{
		BriefSeed:      spec.BriefSeed,
		Goal:           spec.Goal,
		Palette:        spec.Palette,
		FormHypothesis: spec.FormHypothesis,
		Rules:          spec.Rules,
		OpenQuestions:  spec.OpenQuestions,
		Assumptions:    spec.Assumptions,
		FirstMove:      spec.FirstMove,
		Hooks:          spec.Hooks,
		SketchRefs:     spec.SketchRefs,
	}))
	newBytes, err := json.Marshal(newContent)
	if err != nil {
		return SaveOutcome{}, fmt.Errorf("%w: encoding plan content: %v", ErrInvalidSpec, err)
	}
	oldBytes, err := json.Marshal(normalizeContent(oldContent))
	if err != nil {
		return SaveOutcome{}, fmt.Errorf("compositionplans: encoding current plan content: %v", err)
	}
	contentChanged := !current.Present() || !bytes.Equal(oldBytes, newBytes)

	oldHookBytes, err := json.Marshal(normalizeHooks(current.Hooks))
	if err != nil {
		return SaveOutcome{}, fmt.Errorf("compositionplans: encoding current hooks: %v", err)
	}
	newHookBytes, err := json.Marshal(normalizeHooks(spec.Hooks))
	if err != nil {
		return SaveOutcome{}, fmt.Errorf("%w: encoding hooks: %v", ErrInvalidSpec, err)
	}
	hooksChanged := !current.Present() || !bytes.Equal(oldHookBytes, newHookBytes)

	// Contract §3.4 / §7.1 (supervisor ruling on card 494): revising an
	// existing plan with a substantive hook change REQUIRES the revision
	// note — such a save is rejected before any byte is written. Plan
	// creation is exempt; hook-unchanged revisions keep the note optional.
	// (The T8 = a "no hard gate" ruling concerns check results blocking
	// nobody, not this requirement.)
	if current.Present() && hooksChanged && spec.RevisionNote == "" {
		return SaveOutcome{}, fmt.Errorf("%w: hooks changed substantively (revision %d → %d); a revision_note is required and lands in decisions[]", ErrRevisionNoteRequired, current.Revision, current.Revision+1)
	}

	plan := current
	if !current.Present() {
		id, err := newPlanID()
		if err != nil {
			return SaveOutcome{}, err
		}
		plan = emptyPlan(s.ProjectUUID)
		plan.PlanID = id
		plan.Revision = 1
		plan.CreatedAt = now
	} else if contentChanged {
		plan.Revision = current.Revision + 1
	}
	plan.BriefSeed = spec.BriefSeed
	plan.Goal = spec.Goal
	plan.Palette = spec.Palette
	plan.FormHypothesis = spec.FormHypothesis
	plan.Rules = spec.Rules
	plan.OpenQuestions = spec.OpenQuestions
	plan.Assumptions = spec.Assumptions
	plan.FirstMove = spec.FirstMove
	plan.Hooks = spec.Hooks
	plan.SketchRefs = spec.SketchRefs
	plan.Limitations = Limitations{BarAddressing: BarAddressingLimitation}
	// Future-version flags persist across saves (scoredrafts §3.8 mechanic:
	// the flag survives, the raw unknown fields are dropped on rewrite and
	// stay disclosed), and new unknown enum values (rule check tiers, hook
	// kinds/scopes) set it too.
	if specCarriesUnknownValues(spec) {
		plan.UnknownFields = true
	}

	appended, err := prepareDecisions(spec.AppendDecisions, plan.Revision, now)
	if err != nil {
		return SaveOutcome{}, err
	}
	if spec.RevisionNote != "" {
		appended = append(appended, DecisionEntry{
			At:       now,
			Revision: plan.Revision,
			Kind:     DecisionPlanEdit,
			Summary:  spec.RevisionNote,
		})
	}
	plan.Decisions = append(current.Decisions, appended...)
	plan.UpdatedAt = now

	plan.RevisionsIndex = current.RevisionsIndex
	if contentChanged {
		// Snapshot first, then plan.json (card 494 item 3, contract §3.2).
		if err := s.Ensure(); err != nil {
			return SaveOutcome{}, err
		}
		snapshotBytes, err := marshalPlan(plan, false)
		if err != nil {
			return SaveOutcome{}, err
		}
		snapshotPath, err := s.resolveInRoot(snapshotRelativePath(plan.Revision))
		if err != nil {
			return SaveOutcome{}, err
		}
		if err := writeFileAtomic(snapshotPath, snapshotBytes, 0o600); err != nil {
			return SaveOutcome{}, err
		}
		sum := sha256.Sum256(snapshotBytes)
		plan.RevisionsIndex = append(append([]RevisionEntry{}, current.RevisionsIndex...), RevisionEntry{
			Revision: plan.Revision,
			File:     snapshotRelativePath(plan.Revision),
			SHA256:   hex.EncodeToString(sum[:]),
			At:       now,
			Note:     spec.RevisionNote,
		})
	}

	planBytes, err := marshalPlan(plan, true)
	if err != nil {
		return SaveOutcome{}, err
	}
	if err := s.writePlan(planBytes); err != nil {
		return SaveOutcome{}, err
	}
	usage := SoftLimitUsage{
		PlanBytes: int64(len(planBytes)),
		BytesOver: int64(len(planBytes)) > SoftMaxPlanBytes,
	}
	if usage.BytesOver {
		usage.Detail = fmt.Sprintf(
			"plan.json soft limit exceeded (disclosure only, writes not rejected): %d/%d bytes",
			usage.PlanBytes, SoftMaxPlanBytes,
		)
	}
	return SaveOutcome{
		Plan:         plan,
		Revised:      contentChanged,
		HooksChanged: hooksChanged,
		Usage:        usage,
	}, nil
}

// writePlan atomically persists plan.json. Before the rename it refuses to
// overwrite a file carrying an unsupported schema version so a
// future-version plan can never be downgraded silently (§2.2 fail-closed,
// mirrored from scoredrafts).
func (s *Store) writePlan(data []byte) error {
	target := filepath.Join(s.Root, PlanFileName)
	if existing, readErr := os.ReadFile(target); readErr == nil {
		var probe struct {
			SchemaVersion string `json:"schema_version"`
		}
		if json.Unmarshal(existing, &probe) == nil && probe.SchemaVersion != "" && probe.SchemaVersion != PlanSchemaVersion {
			return fmt.Errorf("%w: refusing to overwrite plan with schema %q", ErrUnsupportedSchema, probe.SchemaVersion)
		}
	}
	return writeFileAtomic(target, data, 0o600)
}

// prepareDecisions validates and completes the caller-supplied decision
// entries: zero timestamps become now, zero revisions become the revision
// being persisted, and a non-zero revision must match it (the log is
// append-only; entries are never rewritten).
func prepareDecisions(entries []DecisionEntry, revision int, now time.Time) ([]DecisionEntry, error) {
	prepared := make([]DecisionEntry, 0, len(entries))
	for i, entry := range entries {
		if !KnownDecisionKinds[entry.Kind] {
			return nil, fmt.Errorf("%w: decisions[%d] kind %q is unknown (closed v0 set)", ErrInvalidSpec, i, entry.Kind)
		}
		if entry.Revision != 0 && entry.Revision != revision {
			return nil, fmt.Errorf("%w: decisions[%d] revision %d does not match the persisted revision %d", ErrInvalidSpec, i, entry.Revision, revision)
		}
		if entry.At.IsZero() {
			entry.At = now
		}
		entry.Revision = revision
		prepared = append(prepared, entry)
	}
	return prepared, nil
}

// emptyPlan is the honest empty state for a plan-less project (card 494
// item 5): Present() is false, all lists are non-nil empty slices.
func emptyPlan(projectUUID string) Plan {
	return Plan{
		SchemaVersion:  PlanSchemaVersion,
		ProjectUUID:    projectUUID,
		Rules:          []Rule{},
		OpenQuestions:  []OpenQuestion{},
		Assumptions:    []Assumption{},
		Hooks:          []Hook{},
		SketchRefs:     []SketchRef{},
		Decisions:      []DecisionEntry{},
		RevisionsIndex: []RevisionEntry{},
	}
}

// normalizePlanLists replaces nil slices with empty ones so persisted
// documents always carry real JSON arrays (never null). withIndex keeps the
// revisions_index array (plan.json); snapshots pass false to omit it.
func normalizePlanLists(plan *Plan, withIndex bool) {
	if plan.Rules == nil {
		plan.Rules = []Rule{}
	}
	if plan.OpenQuestions == nil {
		plan.OpenQuestions = []OpenQuestion{}
	}
	if plan.Assumptions == nil {
		plan.Assumptions = []Assumption{}
	}
	if plan.Hooks == nil {
		plan.Hooks = []Hook{}
	}
	if plan.SketchRefs == nil {
		plan.SketchRefs = []SketchRef{}
	}
	if plan.Decisions == nil {
		plan.Decisions = []DecisionEntry{}
	}
	if withIndex && plan.RevisionsIndex == nil {
		plan.RevisionsIndex = []RevisionEntry{}
	}
	if !withIndex {
		plan.RevisionsIndex = nil // omitted from snapshots (self-hash impossible)
	}
}

// planContent is the bump-relevant projection of a plan: every prose
// section and content list, nothing else (executor interpretation of the
// T7 substantive-change scope, documented in the run progress notes).
type planContent struct {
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
}

func contentOf(plan Plan) planContent {
	return planContent{
		BriefSeed:      plan.BriefSeed,
		Goal:           plan.Goal,
		Palette:        plan.Palette,
		FormHypothesis: plan.FormHypothesis,
		Rules:          plan.Rules,
		OpenQuestions:  plan.OpenQuestions,
		Assumptions:    plan.Assumptions,
		FirstMove:      plan.FirstMove,
		Hooks:          plan.Hooks,
		SketchRefs:     plan.SketchRefs,
	}
}

func normalizeContent(content planContent) planContent {
	if content.Rules == nil {
		content.Rules = []Rule{}
	}
	if content.OpenQuestions == nil {
		content.OpenQuestions = []OpenQuestion{}
	}
	if content.Assumptions == nil {
		content.Assumptions = []Assumption{}
	}
	if content.Hooks == nil {
		content.Hooks = []Hook{}
	}
	if content.SketchRefs == nil {
		content.SketchRefs = []SketchRef{}
	}
	if content.Palette.MaterialRefs == nil {
		content.Palette.MaterialRefs = []MaterialRef{}
	}
	return content
}

func normalizeHooks(hooks []Hook) []Hook {
	if hooks == nil {
		return []Hook{}
	}
	return hooks
}

// marshalPlan serializes the document form: plan.json (withIndex=true,
// revisions_index present) or a revision snapshot (withIndex=false,
// revisions_index omitted — its sha256 column would self-reference).
func marshalPlan(plan Plan, withIndex bool) ([]byte, error) {
	plan.SchemaVersion = PlanSchemaVersion
	normalizePlanLists(&plan, withIndex)
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("compositionplans: encoding plan document: %v", err)
	}
	return append(data, '\n'), nil
}

// specCarriesUnknownValues reports whether the spec contains enum values
// this schema version does not know (rule check tiers, hook kinds, hook
// target/reference scopes). They are kept verbatim, set unknown_fields, and
// refused execution upstream — never rejected at storage level (§2.2
// unknown_fields row, §8 R8).
func specCarriesUnknownValues(spec SaveSpec) bool {
	for _, rule := range spec.Rules {
		if !KnownRuleChecks[rule.Check] {
			return true
		}
	}
	for _, hook := range spec.Hooks {
		if HookCheckBlocked(hook) {
			return true
		}
		if hook.Reference != nil && !KnownTargetScopes[hook.Reference.Scope] {
			return true
		}
	}
	return false
}

// newPlanID generates a fresh stable id (§2.2: crypto/rand, 16 lowercase
// hex chars). A store holds exactly one plan, so no in-store uniqueness
// check is needed: the edit path never regenerates the id (Save keeps
// plan_id immutable once present).
func newPlanID() (string, error) {
	buffer := make([]byte, PlanIDHexLength/2)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("compositionplans: generating plan id: %w", err)
	}
	return PlanIDPrefix + hex.EncodeToString(buffer), nil
}

// validateSpec enforces the v0 contract constraints (§2.2 field table):
// prose bounds, list counts, stable id formats and the rule↔hook binding
// graph. Field bounds are hard; only the plan.json size is soft (ruling
// T6). Unknown future-version enum values (rule check tiers, hook kinds,
// target scopes) are accepted and flagged, never rejected; decisions kinds
// are the one write-rejected exception (card 494 item 4).
func validateSpec(spec SaveSpec) error {
	const errFmt = "%w: %s"
	bounded := func(name string, value string, max int) error {
		if n := utf8.RuneCountInString(value); n > max {
			return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("%s is %d runes, limit %d", name, n, max))
		}
		return nil
	}
	if err := bounded("brief_seed", spec.BriefSeed, MaxBriefSeedRunes); err != nil {
		return err
	}
	if err := bounded("goal.decision", spec.Goal.Decision, MaxGoalDecisionRunes); err != nil {
		return err
	}
	if err := bounded("goal.rationale", spec.Goal.Rationale, MaxGoalRationaleRunes); err != nil {
		return err
	}
	if err := bounded("palette.decision", spec.Palette.Decision, MaxSectionDecisionRunes); err != nil {
		return err
	}
	if err := bounded("palette.rationale", spec.Palette.Rationale, MaxSectionRationaleRunes); err != nil {
		return err
	}
	if err := bounded("form_hypothesis.decision", spec.FormHypothesis.Decision, MaxSectionDecisionRunes); err != nil {
		return err
	}
	if err := bounded("form_hypothesis.rationale", spec.FormHypothesis.Rationale, MaxSectionRationaleRunes); err != nil {
		return err
	}
	if err := bounded("first_move.text", spec.FirstMove.Text, MaxFirstMoveRunes); err != nil {
		return err
	}
	if spec.FirstMove.SketchRef != "" && !draftIDPattern.MatchString(spec.FirstMove.SketchRef) {
		return fmt.Errorf("%w: first_move.sketch_ref %q is not a draft asset id", ErrInvalidSpec, spec.FirstMove.SketchRef)
	}
	for i, ref := range spec.Palette.MaterialRefs {
		if ref.DraftAssetID != "" && !draftIDPattern.MatchString(ref.DraftAssetID) {
			return fmt.Errorf("%w: palette.material_refs[%d].draft_asset_id %q is not a draft asset id", ErrInvalidSpec, i, ref.DraftAssetID)
		}
	}
	if len(spec.Rules) < MinRules || len(spec.Rules) > MaxRules {
		return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("rules must have %d–%d entries, got %d", MinRules, MaxRules, len(spec.Rules)))
	}
	if len(spec.OpenQuestions) < MinOpenQuestions || len(spec.OpenQuestions) > MaxOpenQuestions {
		return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("open_questions must have %d–%d entries, got %d", MinOpenQuestions, MaxOpenQuestions, len(spec.OpenQuestions)))
	}
	if len(spec.Assumptions) > MaxAssumptions {
		return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("assumptions must have at most %d entries, got %d", MaxAssumptions, len(spec.Assumptions)))
	}
	if len(spec.Hooks) > MaxHooks {
		return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("hooks must have at most %d entries, got %d", MaxHooks, len(spec.Hooks)))
	}
	if len(spec.SketchRefs) > MaxSketchRefs {
		return fmt.Errorf(errFmt, ErrInvalidSpec, fmt.Sprintf("sketch_refs must have at most %d entries, got %d", MaxSketchRefs, len(spec.SketchRefs)))
	}

	ruleByID := map[string]Rule{}
	for i, rule := range spec.Rules {
		if !ruleIDPattern.MatchString(rule.RuleID) {
			return fmt.Errorf("%w: rules[%d].rule_id %q must match rule_<digits>", ErrInvalidSpec, i, rule.RuleID)
		}
		if _, dup := ruleByID[rule.RuleID]; dup {
			return fmt.Errorf("%w: duplicate rule_id %q", ErrInvalidSpec, rule.RuleID)
		}
		ruleByID[rule.RuleID] = rule
		if err := bounded(fmt.Sprintf("rules[%d].text", i), rule.Text, MaxEntryProseRunes); err != nil {
			return err
		}
		if err := bounded(fmt.Sprintf("rules[%d].rationale", i), rule.Rationale, MaxEntryProseRunes); err != nil {
			return err
		}
		if KnownRuleChecks[rule.Check] {
			// Known check tiers carry the tier constraints; unknown values
			// are future-version content — kept + flagged (unknown_fields),
			// never rejected at storage level (§2.2 unknown_fields row).
			if rule.Check == RuleCheckHook && len(rule.HookIDs) == 0 {
				return fmt.Errorf("%w: rules[%d] check=hook requires at least one hook_ids entry", ErrInvalidSpec, i)
			}
			if rule.Check != RuleCheckHook && len(rule.HookIDs) > 0 {
				return fmt.Errorf("%w: rules[%d] check=%s must not list hook_ids", ErrInvalidSpec, i, rule.Check)
			}
		}
	}
	questionByID := map[string]bool{}
	for i, question := range spec.OpenQuestions {
		if !questionIDPattern.MatchString(question.QuestionID) {
			return fmt.Errorf("%w: open_questions[%d].question_id %q must match q_<digits>", ErrInvalidSpec, i, question.QuestionID)
		}
		if questionByID[question.QuestionID] {
			return fmt.Errorf("%w: duplicate question_id %q", ErrInvalidSpec, question.QuestionID)
		}
		questionByID[question.QuestionID] = true
		if err := bounded(fmt.Sprintf("open_questions[%d].text", i), question.Text, MaxOpenQuestionTextRunes); err != nil {
			return err
		}
	}
	for i, assumption := range spec.Assumptions {
		if err := bounded(fmt.Sprintf("assumptions[%d].text", i), assumption.Text, MaxAssumptionTextRunes); err != nil {
			return err
		}
	}

	hookByID := map[string]bool{}
	for i, hook := range spec.Hooks {
		if strings.TrimSpace(hook.HookID) == "" {
			return fmt.Errorf("%w: hooks[%d].hook_id must be non-empty", ErrInvalidSpec, i)
		}
		if hookByID[hook.HookID] {
			return fmt.Errorf("%w: duplicate hook_id %q", ErrInvalidSpec, hook.HookID)
		}
		hookByID[hook.HookID] = true
		if err := bounded(fmt.Sprintf("hooks[%d].claim", i), hook.Claim, MaxEntryProseRunes); err != nil {
			return err
		}
		kindKnown := KnownHookKinds[hook.Kind]
		if err := validateHookTarget(hook.Target, fmt.Sprintf("hooks[%d].target", i)); err != nil {
			return err
		}
		if kindKnown && hook.Kind == HookKindIntervalCompare {
			if hook.Reference == nil {
				return fmt.Errorf("%w: hooks[%d] kind=interval_compare requires reference", ErrInvalidSpec, i)
			}
			if strings.TrimSpace(hook.Judge) == "" {
				return fmt.Errorf("%w: hooks[%d] kind=interval_compare requires judge", ErrInvalidSpec, i)
			}
			if err := validateHookTarget(*hook.Reference, fmt.Sprintf("hooks[%d].reference", i)); err != nil {
				return err
			}
		}
		if kindKnown && hook.Kind == HookKindPropertyWindow && strings.TrimSpace(hook.Property) == "" {
			return fmt.Errorf("%w: hooks[%d] kind=property_window requires property", ErrInvalidSpec, i)
		}
	}
	// Binding graph symmetry: rule R and hook H are linked iff H.BindsRule
	// == R.RuleID and R.HookIDs contains H.HookID; linkage requires the
	// hook-tier check. Executor decision (documented in the run progress
	// notes); not the T8 revision gate, which stays soft.
	for _, rule := range spec.Rules {
		for _, hookID := range rule.HookIDs {
			hookIdx := -1
			for i, hook := range spec.Hooks {
				if hook.HookID == hookID {
					hookIdx = i
					break
				}
			}
			if hookIdx < 0 {
				return fmt.Errorf("%w: rule %q references unknown hook %q", ErrInvalidSpec, rule.RuleID, hookID)
			}
			if spec.Hooks[hookIdx].BindsRule != rule.RuleID {
				return fmt.Errorf("%w: rule %q references hook %q whose binds_rule is %q (binding graph must be symmetric)", ErrInvalidSpec, rule.RuleID, hookID, spec.Hooks[hookIdx].BindsRule)
			}
		}
	}
	for i, hook := range spec.Hooks {
		if hook.BindsRule == "" {
			continue
		}
		rule, ok := ruleByID[hook.BindsRule]
		if !ok {
			return fmt.Errorf("%w: hooks[%d].binds_rule %q references unknown rule", ErrInvalidSpec, i, hook.BindsRule)
		}
		// A known non-hook check tier cannot host a hook; an unknown future
		// check tier cannot be evaluated, so the binding is kept + flagged.
		if KnownRuleChecks[rule.Check] && rule.Check != RuleCheckHook {
			return fmt.Errorf("%w: hooks[%d].binds_rule %q targets a rule whose check is %q (hook binding requires check=hook)", ErrInvalidSpec, i, hook.BindsRule, rule.Check)
		}
		linked := false
		for _, hookID := range rule.HookIDs {
			if hookID == hook.HookID {
				linked = true
				break
			}
		}
		if !linked {
			return fmt.Errorf("%w: hooks[%d].binds_rule %q does not list this hook in hook_ids (binding graph must be symmetric)", ErrInvalidSpec, i, hook.BindsRule)
		}
	}

	for i, ref := range spec.SketchRefs {
		if !draftIDPattern.MatchString(ref.DraftAssetID) {
			return fmt.Errorf("%w: sketch_refs[%d].draft_asset_id %q is not a draft asset id", ErrInvalidSpec, i, ref.DraftAssetID)
		}
		for j, promoted := range ref.Promoted {
			if strings.TrimSpace(promoted.TrackRef) == "" {
				return fmt.Errorf("%w: sketch_refs[%d].promoted[%d].track_ref must be non-empty", ErrInvalidSpec, i, j)
			}
			if promoted.StartBeats < 0 {
				return fmt.Errorf("%w: sketch_refs[%d].promoted[%d].start_beats must be >= 0", ErrInvalidSpec, i, j)
			}
			if promoted.RecordedAtRevision < 1 {
				return fmt.Errorf("%w: sketch_refs[%d].promoted[%d].recorded_at_revision must be >= 1", ErrInvalidSpec, i, j)
			}
		}
	}
	for i, decision := range spec.AppendDecisions {
		if !KnownDecisionKinds[decision.Kind] {
			return fmt.Errorf("%w: decisions[%d] kind %q is unknown (closed v0 set)", ErrInvalidSpec, i, decision.Kind)
		}
		if err := bounded(fmt.Sprintf("decisions[%d].summary", i), decision.Summary, MaxEntryProseRunes); err != nil {
			return err
		}
		if err := bounded(fmt.Sprintf("decisions[%d].why", i), decision.Why, MaxEntryProseRunes); err != nil {
			return err
		}
		if err := bounded(fmt.Sprintf("decisions[%d].trigger", i), decision.Trigger, MaxEntryProseRunes); err != nil {
			return err
		}
	}
	if err := bounded("revision_note", spec.RevisionNote, MaxEntryProseRunes); err != nil {
		return err
	}
	return nil
}

// validateHookTarget checks one addressing shape (contract §3.3): the scope
// enum with its implied reference field, and window shape/domain. Unknown
// future-version scopes are kept verbatim (write accepted, unknown_fields
// set, refused upstream) — no structural checks are possible for them.
// bar-span coverage and bars→beats conversion are check-time concerns (edu
// bar gate precedent), not storage concerns.
func validateHookTarget(target HookTarget, where string) error {
	if !KnownTargetScopes[target.Scope] {
		return nil
	}
	switch target.Scope {
	case ScopeDraft:
		if !draftIDPattern.MatchString(target.DraftAssetID) {
			return fmt.Errorf("%w: %s.draft_asset_id %q is not a draft asset id", ErrInvalidSpec, where, target.DraftAssetID)
		}
	case ScopeClip:
		if strings.TrimSpace(target.ClipID) == "" {
			return fmt.Errorf("%w: %s requires clip_id for scope=clip", ErrInvalidSpec, where)
		}
	case ScopeTrack:
		if strings.TrimSpace(target.TrackRef) == "" {
			return fmt.Errorf("%w: %s requires track_ref for scope=track", ErrInvalidSpec, where)
		}
	}
	if target.RangeBeats != nil {
		start, end := target.RangeBeats[0], target.RangeBeats[1]
		if start < 0 || end <= start {
			return fmt.Errorf("%w: %s.range_beats is negative, zero-width or reversed ([%v, %v))", ErrInvalidSpec, where, start, end)
		}
	}
	if target.RangeBars != nil {
		first, last := target.RangeBars[0], target.RangeBars[1]
		if first < 0 || last < first {
			return fmt.Errorf("%w: %s.range_bars is negative or reversed ([%d, %d])", ErrInvalidSpec, where, first, last)
		}
	}
	return nil
}

// writeFileAtomic mirrors the projectstore/scoredrafts temp-file+rename
// pattern (contract §3.2 atomic writes): same directory temp file, write,
// close, rename over the target.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tempFile, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	temp := tempFile.Name()
	defer os.Remove(temp)
	if err := tempFile.Chmod(mode); err != nil {
		_ = tempFile.Close()
		return err
	}
	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
