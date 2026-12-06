package compositionplans

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Verify performs the reopen pass defined by contract §3.2:
//   - load the plan (schema fail-closed on unsupported versions, project
//     identity fail-closed on mismatch, corrupted JSON fails loudly);
//   - disclose unknown future-version fields and kinds (kept, flagged
//     unknown_fields, never rejected — §2.2 unknown_fields row, §8 R8);
//   - disclose broken unique keys, index gaps and orphan snapshot files;
//   - verify every revisions_index row's snapshot bytes against sha256 and
//     classify the tri-state present / missing / integrity_mismatch;
//   - disclose plan.json soft-limit usage (ruling T6).
//
// Verify never mutates disk state: missing snapshots and hash mismatches are
// disclosed as-is; index rows and snapshot files are never silently deleted
// or rebuilt (§3.2).
func (s *Store) Verify() (VerifyReport, error) {
	plan, err := s.Load()
	if err != nil {
		return VerifyReport{}, err
	}
	report := VerifyReport{Plan: plan}
	report.PlanDivergences = append(report.PlanDivergences, s.unknownFieldDivergences()...)
	report.PlanDivergences = append(report.PlanDivergences, documentUnknownKinds(plan)...)
	report.PlanDivergences = append(report.PlanDivergences, uniqueKeyDivergences(plan)...)
	indexDivergences, verified := s.verifyRevisions(plan)
	report.Revisions = verified
	report.PlanDivergences = append(report.PlanDivergences, indexDivergences...)
	report.Usage = s.usageFromDisk()
	return report, nil
}

// LoadSnapshot returns the immutable plan content of one revision (contract
// §3.4: rollback = take a snapshot's content and re-save it as an explicit
// new action with a plan_edit decision entry). The snapshot bytes are
// verified against the revisions_index hash first; a tampered snapshot is
// refused instead of served (fail-closed). The returned Plan carries no
// revisions_index (snapshots omit it by design).
func (s *Store) LoadSnapshot(revision int) (Plan, error) {
	plan, err := s.Load()
	if err != nil {
		return Plan{}, err
	}
	if !plan.Present() {
		return Plan{}, fmt.Errorf("%w: store has no plan (requested revision %d)", ErrRevisionNotFound, revision)
	}
	var entry *RevisionEntry
	for i := range plan.RevisionsIndex {
		if plan.RevisionsIndex[i].Revision == revision {
			entry = &plan.RevisionsIndex[i]
			break
		}
	}
	if entry == nil {
		return Plan{}, fmt.Errorf("%w: revision %d", ErrRevisionNotFound, revision)
	}
	canonical := snapshotRelativePath(revision)
	if entry.File != canonical {
		return Plan{}, fmt.Errorf("%w: index row for revision %d deviates from the canonical layout %q", ErrCorruptPlan, revision, canonical)
	}
	path, err := s.resolveInRoot(entry.File)
	if err != nil {
		return Plan{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Plan{}, err
	}
	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	if actual != entry.SHA256 {
		return Plan{}, fmt.Errorf("%w: snapshot %d hash mismatch (index %s, file %s); refusing to serve a tampered snapshot", ErrCorruptPlan, revision, entry.SHA256, actual)
	}
	var snapshot Plan
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Plan{}, fmt.Errorf("%w: snapshot %d is not valid JSON: %v", ErrCorruptPlan, revision, err)
	}
	if snapshot.SchemaVersion != PlanSchemaVersion {
		return Plan{}, fmt.Errorf("%w: snapshot %d carries schema %q", ErrUnsupportedSchema, revision, snapshot.SchemaVersion)
	}
	normalizePlanLists(&snapshot, false)
	snapshot.RevisionsIndex = []RevisionEntry{}
	return snapshot, nil
}

// verifyRevisions checks every revisions_index row (canonical layout, then
// snapshot bytes against sha256 → tri-state) and discloses index-level
// inconsistencies: duplicate or non-monotonic rows, revisions without an
// index entry, orphan snapshot files and unexpected files in the store.
func (s *Store) verifyRevisions(plan Plan) ([]string, []VerifiedRevision) {
	var divergences []string
	verified := make([]VerifiedRevision, 0, len(plan.RevisionsIndex))
	seen := map[int]int{}
	lastRevision := 0
	for i, entry := range plan.RevisionsIndex {
		item := VerifiedRevision{RevisionEntry: entry, State: StatePresent}
		if previous, dup := seen[entry.Revision]; dup {
			item.Divergences = append(item.Divergences,
				fmt.Sprintf("duplicate revisions_index revision %d (first seen at row %d)", entry.Revision, previous))
		} else {
			seen[entry.Revision] = i
		}
		if entry.Revision <= 0 {
			item.State = StateMissing
			item.Divergences = append(item.Divergences, "revision must be >= 1; snapshot not read")
		} else if entry.Revision <= lastRevision {
			divergences = append(divergences,
				fmt.Sprintf("revisions_index row %d carries revision %d which breaks the monotonic order (previous %d)", i, entry.Revision, lastRevision))
		} else {
			lastRevision = entry.Revision
		}
		canonical := snapshotRelativePath(entry.Revision)
		switch {
		case entry.File != canonical:
			item.State = StateMissing
			item.Divergences = append(item.Divergences,
				fmt.Sprintf("file %q deviates from the canonical layout %q; snapshot not read", entry.File, canonical))
		default:
			path, pathErr := s.resolveInRoot(entry.File)
			if pathErr != nil {
				item.State = StateMissing
				item.Divergences = append(item.Divergences,
					fmt.Sprintf("relative path rejected for snapshot access: %v", pathErr))
				break
			}
			data, readErr := os.ReadFile(path)
			switch {
			case readErr != nil && errors.Is(readErr, os.ErrNotExist):
				item.State = StateMissing
				item.Divergences = append(item.Divergences,
					"snapshot file missing (disclosed as-is, index row not removed)")
			case readErr != nil:
				item.State = StateMissing
				item.Divergences = append(item.Divergences,
					fmt.Sprintf("snapshot unreadable: %v", readErr))
			default:
				sum := sha256.Sum256(data)
				actual := hex.EncodeToString(sum[:])
				if actual != entry.SHA256 {
					item.State = StateMismatch
					item.Divergences = append(item.Divergences,
						fmt.Sprintf("snapshot hash mismatch: index %s, file %s (disclosed, not replaced)", entry.SHA256, actual))
				}
			}
		}
		verified = append(verified, item)
	}
	if plan.Present() {
		for revision := 1; revision <= plan.Revision; revision++ {
			if _, ok := seen[revision]; !ok {
				divergences = append(divergences,
					fmt.Sprintf("plan revision %d has no revisions_index entry (disclosed, not fabricated)", revision))
			}
		}
	}
	divergences = append(divergences, s.orphanDivergences(seen)...)
	return divergences, verified
}

// orphanDivergences discloses snapshot files and other unexpected entries
// on disk that the revisions_index does not reference. Nothing is deleted.
func (s *Store) orphanDivergences(indexed map[int]int) []string {
	var divergences []string
	entries, err := os.ReadDir(filepath.Join(s.Root, RevisionsDirName))
	if err == nil {
		for _, item := range entries {
			if item.IsDir() {
				divergences = append(divergences,
					fmt.Sprintf("unexpected directory %q inside revisions/ (disclosed, not deleted)", item.Name()))
				continue
			}
			if revision, ok := snapshotRevision(RevisionsDirName + "/" + item.Name()); ok {
				if _, referenced := indexed[revision]; !referenced {
					divergences = append(divergences,
						fmt.Sprintf("orphan snapshot %q is not referenced by revisions_index (disclosed, not deleted)", item.Name()))
				}
				continue
			}
			divergences = append(divergences,
				fmt.Sprintf("unexpected file %q inside revisions/ (disclosed, not deleted)", item.Name()))
		}
	}
	rootEntries, err := os.ReadDir(s.Root)
	if err == nil {
		for _, item := range rootEntries {
			name := item.Name()
			if name == PlanFileName || (item.IsDir() && name == RevisionsDirName) {
				continue
			}
			divergences = append(divergences,
				fmt.Sprintf("unexpected entry %q in the plan store root (disclosed, not deleted)", name))
		}
	}
	return divergences
}

// unknownFieldDivergences re-reads plan.json raw and lists every field this
// schema version does not know (top-level and nested). Future-version
// fields keep the document and flag unknown_fields (§2.2, §8 R8) — they
// never reject the read.
func (s *Store) unknownFieldDivergences() []string {
	data, err := os.ReadFile(filepath.Join(s.Root, PlanFileName))
	if err != nil {
		return nil
	}
	paths := detectUnknownFieldPaths(data)
	if len(paths) == 0 {
		return nil
	}
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		out = append(out, fmt.Sprintf("plan.json carries unknown field %q (kept, flagged unknown_fields)", path))
	}
	return out
}

// uniqueKeyDivergences discloses broken unique-key invariants inside the
// loaded document (scoredrafts R16 precedent: ids are unique keys).
func uniqueKeyDivergences(plan Plan) []string {
	var divergences []string
	seenRules := map[string]int{}
	for i, rule := range plan.Rules {
		if previous, dup := seenRules[rule.RuleID]; dup {
			divergences = append(divergences,
				fmt.Sprintf("duplicate rule_id %q (entry %d duplicates entry %d)", rule.RuleID, i, previous))
		} else {
			seenRules[rule.RuleID] = i
		}
	}
	seenQuestions := map[string]int{}
	for i, question := range plan.OpenQuestions {
		if previous, dup := seenQuestions[question.QuestionID]; dup {
			divergences = append(divergences,
				fmt.Sprintf("duplicate question_id %q (entry %d duplicates entry %d)", question.QuestionID, i, previous))
		} else {
			seenQuestions[question.QuestionID] = i
		}
	}
	seenHooks := map[string]int{}
	for i, hook := range plan.Hooks {
		if previous, dup := seenHooks[hook.HookID]; dup {
			divergences = append(divergences,
				fmt.Sprintf("duplicate hook_id %q (entry %d duplicates entry %d)", hook.HookID, i, previous))
		} else {
			seenHooks[hook.HookID] = i
		}
	}
	return divergences
}

// usageFromDisk discloses plan.json size against the ruling T6 soft
// threshold. A missing plan is zero usage.
func (s *Store) usageFromDisk() SoftLimitUsage {
	info, err := os.Stat(filepath.Join(s.Root, PlanFileName))
	if err != nil {
		return SoftLimitUsage{}
	}
	usage := SoftLimitUsage{PlanBytes: info.Size(), BytesOver: info.Size() > SoftMaxPlanBytes}
	if usage.BytesOver {
		usage.Detail = fmt.Sprintf(
			"plan.json soft limit exceeded (disclosure only, writes not rejected): %d/%d bytes",
			usage.PlanBytes, SoftMaxPlanBytes,
		)
	}
	return usage
}

// documentUnknownKinds lists kinds/scope values this schema version does not
// know. They are kept and disclosed here; the check leg additionally
// refuses to execute unknown-kind/unknown-scope hooks (HookCheckBlocked).
func documentUnknownKinds(plan Plan) []string {
	var out []string
	for i, rule := range plan.Rules {
		if !KnownRuleChecks[rule.Check] {
			out = append(out, fmt.Sprintf("rules[%d].check %q is from a newer schema version (kept, flagged unknown_fields)", i, rule.Check))
		}
	}
	for i, hook := range plan.Hooks {
		if !KnownHookKinds[hook.Kind] {
			out = append(out, fmt.Sprintf("hooks[%d].kind %q is from a newer schema version (kept, execution refused upstream)", i, hook.Kind))
		}
		if !KnownTargetScopes[hook.Target.Scope] {
			out = append(out, fmt.Sprintf("hooks[%d].target.scope %q is from a newer schema version (kept, execution refused upstream)", i, hook.Target.Scope))
		}
		if hook.Reference != nil && !KnownTargetScopes[hook.Reference.Scope] {
			out = append(out, fmt.Sprintf("hooks[%d].reference.scope %q is from a newer schema version (kept, execution refused upstream)", i, hook.Reference.Scope))
		}
	}
	for i, decision := range plan.Decisions {
		if !KnownDecisionKinds[decision.Kind] {
			out = append(out, fmt.Sprintf("decisions[%d].kind %q is from a newer schema version (kept, flagged unknown_fields)", i, decision.Kind))
		}
	}
	return out
}

// The unknown-field schema: per-context known keys and the child contexts
// reachable from each container. Params maps are free-form by contract
// (§2.3 hook.params) and are deliberately not walked.
var schemaKnownKeys = map[string]map[string]bool{
	"": {
		"schema_version": true, "project_uuid": true, "plan_id": true,
		"revision": true, "created_at": true, "updated_at": true,
		"brief_seed": true, "goal": true, "palette": true,
		"form_hypothesis": true, "rules": true, "open_questions": true,
		"assumptions": true, "first_move": true, "hooks": true,
		"sketch_refs": true, "limitations": true, "revisions_index": true,
		"decisions": true, "unknown_fields": true,
	},
	"goal":            {"decision": true, "rationale": true},
	"palette":         {"decision": true, "rationale": true, "material_refs": true},
	"material_ref":    {"draft_asset_id": true, "note": true},
	"form_hypothesis": {"decision": true, "rationale": true},
	"rule":            {"rule_id": true, "text": true, "rationale": true, "check": true, "hook_ids": true},
	"open_question":   {"question_id": true, "text": true},
	"assumption":      {"text": true},
	"first_move":      {"text": true, "sketch_ref": true},
	"hook":            {"hook_id": true, "kind": true, "claim": true, "target": true, "reference": true, "judge": true, "property": true, "params": true, "binds_rule": true},
	"hook_target":     {"scope": true, "draft_asset_id": true, "clip_id": true, "track_ref": true, "range_beats": true, "range_bars": true},
	"sketch_ref":      {"draft_asset_id": true, "note": true, "promoted": true},
	"promoted":        {"track_ref": true, "clip_id": true, "start_beats": true, "recorded_at_revision": true},
	"limitations":     {"bar_addressing": true},
	"revision_entry":  {"revision": true, "file": true, "sha256": true, "at": true, "note": true},
	"decision":        {"at": true, "revision": true, "kind": true, "summary": true, "why": true, "trigger": true, "evidence_refs": true},
}

// schemaChildContexts maps container keys to the context their children are
// validated against; array-valued mappings are marked with a trailing []
// handled by the walker.
var schemaChildContexts = map[string]map[string]string{
	"": {
		"goal": "goal", "palette": "palette", "form_hypothesis": "form_hypothesis",
		"rules": "rule", "open_questions": "open_question", "assumptions": "assumption",
		"first_move": "first_move", "hooks": "hook", "sketch_refs": "sketch_ref",
		"limitations": "limitations", "revisions_index": "revision_entry", "decisions": "decision",
	},
	"palette":    {"material_refs": "material_ref"},
	"hook":       {"target": "hook_target", "reference": "hook_target"},
	"sketch_ref": {"promoted": "promoted"},
}

// detectUnknownFieldPaths walks the raw JSON document and returns the path
// of every field not present in the schema context tables above. A parse
// failure yields nothing (corruption is handled by Load).
func detectUnknownFieldPaths(data []byte) []string {
	var root any
	if json.Unmarshal(data, &root) != nil {
		return nil
	}
	var paths []string
	walkUnknownFields(root, "", "", &paths)
	return paths
}

// walkUnknownFields recurses through one schema context. path carries the
// human-readable location prefix ("" at the root, "hooks[2]." one level in).
func walkUnknownFields(node any, context, path string, paths *[]string) {
	object, ok := node.(map[string]any)
	if !ok {
		return
	}
	known := schemaKnownKeys[context]
	if known == nil {
		return // free-form (params) or leaf container: nothing to check
	}
	children := schemaChildContexts[context]
	for key, value := range object {
		if !known[key] {
			*paths = append(*paths, path+key)
			continue
		}
		childContext, mapped := children[key]
		if !mapped {
			continue
		}
		if items, isArray := value.([]any); isArray {
			for i, item := range items {
				walkUnknownFields(item, childContext, fmt.Sprintf("%s%s[%d].", path, key, i), paths)
			}
			continue
		}
		walkUnknownFields(value, childContext, path+key+".", paths)
	}
}

// snapshotRevision extracts the revision number encoded in a canonical
// snapshot file name ("revisions/rev_<n>.json"), ok=false otherwise.
func snapshotRevision(relative string) (int, bool) {
	slash := strings.ReplaceAll(relative, "\\", "/")
	prefix := RevisionsDirName + "/rev_"
	if !strings.HasPrefix(slash, prefix) || !strings.HasSuffix(slash, ".json") {
		return 0, false
	}
	digits := slash[len(prefix) : len(slash)-len(".json")]
	if digits == "" {
		return 0, false
	}
	revision := 0
	for _, r := range digits {
		if r < '0' || r > '9' {
			return 0, false
		}
		revision = revision*10 + int(r-'0')
		if revision > 1<<30 {
			return 0, false
		}
	}
	return revision, true
}
