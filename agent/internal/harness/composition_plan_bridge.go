package harness

// composition_plan_bridge.go — COMPOSITION-PLAN-BRIDGE-1 (495, C2): harness-side
// assembly of the composition plan tool face defined by
// COMPOSITION-PLAN-CONTRACT-1 (coord/runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md
// §7.1, user rulings coord/decisions/2026-11-24-composition-plan-rulings.md).
//
// Three agent-local commands (registered in tools/catalog.go, dispatched from
// Harness.invokeLocal before any kernel send — plan storage never touches the
// kernel; check_composition_plan lives in composition_plan_check.go):
//
//	save_composition_plan composition_plan.save — RiskConfirm (mirrors the
//	    save_score_draft tier). Full-replacement prose save through the 494
//	    store. All-absent args are refused (the store's rules 3–5 bound is the
//	    empty-plan refusal; contract §7.1). The store's
//	    ErrRevisionNoteRequired (substantive hook change without a note) is
//	    the ONLY revision gate — ruling T8 = a keeps every other gate off the
//	    tool layer.
//	load_composition_plan composition_plan.load — RiskDirect. Full document +
//	    snapshot tri-state + soft-limit usage; a plan-less project is the
//	    honest empty state (no eager creation). Optional revision = immutable
//	    snapshot read (hash-verified by the store, fail-closed on tamper).
//
// Contract anchors honored here:
//   - §2.2 project scoping: the store resolves from projectstore.Current()
//     (`.vit_agent/<uuid>/composition_plans/`, card 494); an unbound project
//     is an honest error — plans never land in a fallback directory.
//   - §7.1 the tool passes full replacement content only; identity (plan_id),
//     revision numbering, snapshots, the limitations disclosure and the
//     revisions_index are store-derived. The tool face never supplies file
//     paths, plan ids or index rows, and does not expose the store's
//     AppendDecisions API (v0 tool face is prose + hooks + revision_note; the
//     note lands as a plan_edit decision inside the store).

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"vit-daw-agent/internal/compositionplans"
)

// compositionPlanStoreFromActiveProject mirrors scoreDraftStoreFromActiveProject
// (contract §2.2 project scoping, card 494): no active project = honest
// failure. Plans must never silently escape the fork/rebind lifecycle that
// carries them. The roots resolver itself lives in composition_plan_check.go
// (shared with the check face's draft-library resolution).
func compositionPlanStoreFromActiveProject() (*compositionplans.Store, error) {
	roots, err := compositionPlanRootsFromActiveProject()
	if err != nil {
		return nil, err
	}
	return compositionplans.New(compositionplans.RootForAgentStore(roots.Agent), roots.ProjectUUID), nil
}

// ---- arg parsing (save path) ----------------------------------------------

func compositionPlanObjectFromAny(v any) map[string]any {
	if row, ok := v.(map[string]any); ok {
		return row
	}
	return nil
}

func compositionPlanNumberFromAny(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// compositionPlanNumberPairFromArgs parses a two-number wire array
// ([start, end] / [first, last]) used by range_beats and range_bars.
func compositionPlanNumberPairFromArgs(v any) (float64, float64, bool) {
	rows, ok := v.([]any)
	if !ok || len(rows) != 2 {
		return 0, 0, false
	}
	start, okS := compositionPlanNumberFromAny(rows[0])
	end, okE := compositionPlanNumberFromAny(rows[1])
	if !okS || !okE {
		return 0, 0, false
	}
	return start, end, true
}

func compositionPlanStringSliceFromAny(v any) []string {
	rows, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(rows))
	for _, item := range rows {
		if s, ok := item.(string); ok {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

func compositionPlanAxisFromArgs(row map[string]any) compositionplans.Axis {
	return compositionplans.Axis{
		Decision:  strings.TrimSpace(firstString(row, "decision")),
		Rationale: strings.TrimSpace(firstString(row, "rationale")),
	}
}

// compositionPlanHookTargetFromArgs parses the unified addressing shape
// (contract §3.3). Structural validation stays in the store; this parser only
// translates the wire form (scope enum, reference field, half-open
// range_beats / closed range_bars arrays).
func compositionPlanHookTargetFromArgs(v any) (compositionplans.HookTarget, error) {
	row := compositionPlanObjectFromAny(v)
	if row == nil {
		return compositionplans.HookTarget{}, fmt.Errorf("%w: hook target must be an object {scope, draft_asset_id?|clip_id?|track_ref?, range_beats?: [start,end), range_bars?: [first,last]}", compositionplans.ErrInvalidSpec)
	}
	target := compositionplans.HookTarget{
		Scope:        compositionplans.HookTargetScope(strings.TrimSpace(firstString(row, "scope"))),
		DraftAssetID: strings.TrimSpace(firstString(row, "draft_asset_id", "asset_id")),
		ClipID:       strings.TrimSpace(firstString(row, "clip_id")),
		TrackRef:     strings.TrimSpace(firstString(row, "track_ref")),
	}
	if raw, present := row["range_beats"]; present && raw != nil {
		start, end, ok := compositionPlanNumberPairFromArgs(raw)
		if !ok {
			return compositionplans.HookTarget{}, fmt.Errorf("%w: hook target range_beats must be a [start, end) number pair", compositionplans.ErrInvalidSpec)
		}
		if math.IsNaN(start) || math.IsInf(start, 0) || math.IsNaN(end) || math.IsInf(end, 0) {
			return compositionplans.HookTarget{}, fmt.Errorf("%w: hook target range_beats entries must be finite", compositionplans.ErrInvalidSpec)
		}
		target.RangeBeats = &[2]float64{start, end}
	}
	if raw, present := row["range_bars"]; present && raw != nil {
		first, last, ok := compositionPlanNumberPairFromArgs(raw)
		if !ok {
			return compositionplans.HookTarget{}, fmt.Errorf("%w: hook target range_bars must be a [first, last] number pair", compositionplans.ErrInvalidSpec)
		}
		firstBar, lastBar := int(math.Round(first)), int(math.Round(last))
		if math.Abs(first-float64(firstBar)) > 1e-9 || math.Abs(last-float64(lastBar)) > 1e-9 {
			return compositionplans.HookTarget{}, fmt.Errorf("%w: hook target range_bars entries must be integers", compositionplans.ErrInvalidSpec)
		}
		target.RangeBars = &[2]int{firstBar, lastBar}
	}
	return target, nil
}

func compositionPlanHookFromArgs(row map[string]any) (compositionplans.Hook, error) {
	hook := compositionplans.Hook{
		HookID:    strings.TrimSpace(firstString(row, "hook_id", "id")),
		Kind:      strings.TrimSpace(firstString(row, "kind")),
		Claim:     strings.TrimSpace(firstString(row, "claim")),
		Judge:     strings.TrimSpace(firstString(row, "judge")),
		Property:  strings.TrimSpace(firstString(row, "property")),
		BindsRule: strings.TrimSpace(firstString(row, "binds_rule")),
	}
	target, err := compositionPlanHookTargetFromArgs(row["target"])
	if err != nil {
		return compositionplans.Hook{}, err
	}
	hook.Target = target
	if raw, present := row["reference"]; present && raw != nil {
		reference, err := compositionPlanHookTargetFromArgs(raw)
		if err != nil {
			return compositionplans.Hook{}, err
		}
		hook.Reference = &reference
	}
	if params, ok := row["params"].(map[string]any); ok {
		hook.Params = params
	} else if raw, present := row["params"]; present && raw != nil {
		return compositionplans.Hook{}, fmt.Errorf("%w: hook params must be an object", compositionplans.ErrInvalidSpec)
	}
	return hook, nil
}

// compositionPlanSpecFromArgs parses the save_composition_plan argument face.
// Full replacement content only (§7.1); every cross-reference, bound and
// enum constraint is enforced by the store's validateSpec (fail-closed), so
// this parser translates shapes and refuses malformed containers only.
func compositionPlanSpecFromArgs(cmd map[string]any) (compositionplans.SaveSpec, error) {
	spec := compositionplans.SaveSpec{
		BriefSeed:    strings.TrimSpace(firstString(cmd, "brief_seed")),
		RevisionNote: strings.TrimSpace(firstString(cmd, "revision_note")),
		FirstMove:    compositionplans.FirstMove{Text: strings.TrimSpace(firstString(cmd, "first_move_text"))},
	}
	if row, present := cmd["goal"]; present && row != nil {
		goalRow := compositionPlanObjectFromAny(row)
		if goalRow == nil {
			return spec, fmt.Errorf("%w: goal must be an object {decision, rationale?}", compositionplans.ErrInvalidSpec)
		}
		spec.Goal = compositionPlanAxisFromArgs(goalRow)
	}
	if row, present := cmd["palette"]; present && row != nil {
		paletteRow := compositionPlanObjectFromAny(row)
		if paletteRow == nil {
			return spec, fmt.Errorf("%w: palette must be an object {decision, rationale?, material_refs?}", compositionplans.ErrInvalidSpec)
		}
		spec.Palette = compositionplans.PaletteAxis{
			Decision:  strings.TrimSpace(firstString(paletteRow, "decision")),
			Rationale: strings.TrimSpace(firstString(paletteRow, "rationale")),
		}
		for i, refRow := range mapRowsFromAny(paletteRow["material_refs"]) {
			ref := compositionplans.MaterialRef{
				DraftAssetID: strings.TrimSpace(firstString(refRow, "draft_asset_id", "asset_id")),
				Note:         strings.TrimSpace(firstString(refRow, "note")),
			}
			if ref.DraftAssetID == "" && ref.Note == "" {
				return spec, fmt.Errorf("%w: palette.material_refs[%d] requires draft_asset_id or note", compositionplans.ErrInvalidSpec, i)
			}
			spec.Palette.MaterialRefs = append(spec.Palette.MaterialRefs, ref)
		}
	}
	if row, present := cmd["form_hypothesis"]; present && row != nil {
		formRow := compositionPlanObjectFromAny(row)
		if formRow == nil {
			return spec, fmt.Errorf("%w: form_hypothesis must be an object {decision, rationale?}", compositionplans.ErrInvalidSpec)
		}
		spec.FormHypothesis = compositionPlanAxisFromArgs(formRow)
	}
	if row, present := cmd["first_move"]; present && row != nil {
		moveRow := compositionPlanObjectFromAny(row)
		if moveRow == nil {
			return spec, fmt.Errorf("%w: first_move must be an object {text, sketch_ref?} or first_move_text", compositionplans.ErrInvalidSpec)
		}
		spec.FirstMove = compositionplans.FirstMove{
			Text:      strings.TrimSpace(firstString(moveRow, "text")),
			SketchRef: strings.TrimSpace(firstString(moveRow, "sketch_ref")),
		}
	}
	for i, ruleRow := range mapRowsFromAny(cmd["rules"]) {
		rule := compositionplans.Rule{
			RuleID:    strings.TrimSpace(firstString(ruleRow, "rule_id", "id")),
			Text:      strings.TrimSpace(firstString(ruleRow, "text")),
			Rationale: strings.TrimSpace(firstString(ruleRow, "rationale")),
			Check:     compositionplans.RuleCheck(strings.TrimSpace(firstString(ruleRow, "check"))),
			HookIDs:   compositionPlanStringSliceFromAny(ruleRow["hook_ids"]),
		}
		if rule.RuleID == "" {
			return spec, fmt.Errorf("%w: rules[%d] requires rule_id", compositionplans.ErrInvalidSpec, i)
		}
		spec.Rules = append(spec.Rules, rule)
	}
	for i, questionRow := range mapRowsFromAny(cmd["open_questions"]) {
		question := compositionplans.OpenQuestion{
			QuestionID: strings.TrimSpace(firstString(questionRow, "question_id", "id")),
			Text:       strings.TrimSpace(firstString(questionRow, "text")),
		}
		if question.QuestionID == "" || question.Text == "" {
			return spec, fmt.Errorf("%w: open_questions[%d] requires question_id and text", compositionplans.ErrInvalidSpec, i)
		}
		spec.OpenQuestions = append(spec.OpenQuestions, question)
	}
	for i, assumptionRow := range mapRowsFromAny(cmd["assumptions"]) {
		text := strings.TrimSpace(firstString(assumptionRow, "text"))
		if text == "" {
			return spec, fmt.Errorf("%w: assumptions[%d] requires text", compositionplans.ErrInvalidSpec, i)
		}
		spec.Assumptions = append(spec.Assumptions, compositionplans.Assumption{Text: text})
	}
	for i, hookRow := range mapRowsFromAny(cmd["hooks"]) {
		hook, err := compositionPlanHookFromArgs(hookRow)
		if err != nil {
			return spec, fmt.Errorf("hooks[%d]: %v", i, err)
		}
		spec.Hooks = append(spec.Hooks, hook)
	}
	for i, refRow := range mapRowsFromAny(cmd["sketch_refs"]) {
		ref := compositionplans.SketchRef{
			DraftAssetID: strings.TrimSpace(firstString(refRow, "draft_asset_id", "asset_id")),
			Note:         strings.TrimSpace(firstString(refRow, "note")),
		}
		if ref.DraftAssetID == "" {
			return spec, fmt.Errorf("%w: sketch_refs[%d] requires draft_asset_id", compositionplans.ErrInvalidSpec, i)
		}
		for j, promotedRow := range mapRowsFromAny(refRow["promoted"]) {
			promoted := compositionplans.PromotedClip{
				TrackRef: strings.TrimSpace(firstString(promotedRow, "track_ref", "track_id", "track_name")),
				ClipID:   strings.TrimSpace(firstString(promotedRow, "clip_id")),
			}
			if promoted.TrackRef == "" {
				return spec, fmt.Errorf("%w: sketch_refs[%d].promoted[%d] requires track_ref", compositionplans.ErrInvalidSpec, i, j)
			}
			if start, ok := numberValueFromMap(promotedRow, "start_beats"); ok {
				promoted.StartBeats = start
			}
			if revision, ok := numberValueFromMap(promotedRow, "recorded_at_revision"); ok {
				promoted.RecordedAtRevision = int(math.Round(revision))
			}
			ref.Promoted = append(ref.Promoted, promoted)
		}
		spec.SketchRefs = append(spec.SketchRefs, ref)
	}
	if rows := mapRowsFromAny(cmd["append_decisions"]); len(rows) > 0 {
		for i, row := range rows {
			// at / revision are store-authored (At zero → now, Revision → the
			// revision being persisted); a caller-supplied value would either
			// be silently overwritten (at) or misanchored (revision), so the
			// tool face refuses both before any byte is written.
			if _, present := row["revision"]; present {
				return spec, fmt.Errorf("%w: append_decisions[%d].revision is store-authored; callers must not supply it", compositionplans.ErrInvalidSpec, i)
			}
			if _, present := row["at"]; present {
				return spec, fmt.Errorf("%w: append_decisions[%d].at is store-authored; callers must not supply it", compositionplans.ErrInvalidSpec, i)
			}
			entry := compositionplans.DecisionEntry{
				// Closed five-kind set (plan_edit / music_edit /
				// question_resolved / rejected_attempt / audition_feedback)
				// and the ≤240-rune prose bounds are enforced by the store
				// (prepareDecisions + validateSpec, rejected before any
				// byte is written).
				Kind:    compositionplans.DecisionKind(strings.TrimSpace(firstString(row, "kind"))),
				Summary: strings.TrimSpace(firstString(row, "summary")),
				Why:     strings.TrimSpace(firstString(row, "why")),
				Trigger: strings.TrimSpace(firstString(row, "trigger")),
			}
			if entry.Kind == "" {
				return spec, fmt.Errorf("%w: append_decisions[%d] requires kind (plan_edit|music_edit|question_resolved|rejected_attempt|audition_feedback)", compositionplans.ErrInvalidSpec, i)
			}
			if entry.Summary == "" {
				return spec, fmt.Errorf("%w: append_decisions[%d] requires summary", compositionplans.ErrInvalidSpec, i)
			}
			entry.EvidenceRefs = compositionPlanStringSliceFromAny(row["evidence_refs"])
			spec.AppendDecisions = append(spec.AppendDecisions, entry)
		}
	}
	return spec, nil
}

// ---- result faces ----------------------------------------------------------

func compositionPlanUsageMap(usage compositionplans.SoftLimitUsage) map[string]any {
	return map[string]any{
		"plan_bytes": usage.PlanBytes,
		"bytes_over": usage.BytesOver,
		"detail":     usage.Detail,
	}
}

// compositionPlanDocumentToMap round-trips the typed plan document through
// JSON so the tool reply carries exactly the persisted field names
// (analyze_midi_transformations responseToMap precedent).
func compositionPlanDocumentToMap(plan compositionplans.Plan) (map[string]any, error) {
	data, err := json.Marshal(plan)
	if err != nil {
		return nil, fmt.Errorf("composition plan: encoding plan document: %w", err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("composition plan: decoding plan document: %w", err)
	}
	return out, nil
}

// ---- Harness handlers (wired from invokeLocal) -----------------------------

// compositionPlanCommand routes the three §7.1 tool faces (single invokeLocal
// case in harness.go keeps the dispatch increment minimal).
func (h *Harness) compositionPlanCommand(ctx context.Context, commandName string, cmd map[string]any) (map[string]any, error) {
	switch commandName {
	case "save_composition_plan":
		return h.compositionPlanSave(cmd)
	case "load_composition_plan":
		return h.compositionPlanLoad(cmd)
	case "check_composition_plan":
		return h.compositionPlanCheck(ctx, cmd)
	default:
		return nil, fmt.Errorf("composition plan command %q is not implemented", commandName)
	}
}

// compositionPlanSave runs the §7.1 save face: full replacement content into
// the 494 store. Identity, revision numbering, snapshots, the limitations
// disclosure and the revisions_index are store-derived; the store rejects
// empty plans (rules 3–5) and substantive hook changes without a
// revision_note (ErrRevisionNoteRequired) before any byte is written.
func (h *Harness) compositionPlanSave(cmd map[string]any) (map[string]any, error) {
	store, err := compositionPlanStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	spec, err := compositionPlanSpecFromArgs(cmd)
	if err != nil {
		return nil, err
	}
	outcome, err := store.Save(spec)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"status":          "ok",
		"plan_id":         outcome.Plan.PlanID,
		"revision":        outcome.Plan.Revision,
		"revised":         outcome.Revised,
		"hooks_changed":   outcome.HooksChanged,
		"decisions_count": len(outcome.Plan.Decisions),
		"unknown_fields":  outcome.Plan.UnknownFields,
		"usage":           compositionPlanUsageMap(outcome.Usage),
	}, nil
}

// compositionPlanLoad runs the §7.1 load face: full document + snapshot
// tri-state + soft-limit usage. A plan-less project is the honest empty state
// (present=false, nothing created). Optional revision returns the immutable
// snapshot content (store verifies the snapshot hash first, fail-closed).
func (h *Harness) compositionPlanLoad(cmd map[string]any) (map[string]any, error) {
	store, err := compositionPlanStoreFromActiveProject()
	if err != nil {
		return nil, err
	}
	if raw, ok := numberValueFromMap(cmd, "revision"); ok {
		revision := int(math.Round(raw))
		snapshot, err := store.LoadSnapshot(revision)
		if err != nil {
			return nil, err
		}
		planMap, err := compositionPlanDocumentToMap(snapshot)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"status":             "ok",
			"present":            true,
			"snapshot":           true,
			"requested_revision": revision,
			"plan":               planMap,
		}, nil
	}
	report, err := store.Verify()
	if err != nil {
		return nil, err
	}
	if !report.Plan.Present() {
		return map[string]any{
			"status":  "ok",
			"present": false,
			"plan":    nil,
			"usage":   compositionPlanUsageMap(report.Usage),
		}, nil
	}
	planMap, err := compositionPlanDocumentToMap(report.Plan)
	if err != nil {
		return nil, err
	}
	revisions := make([]map[string]any, 0, len(report.Revisions))
	for _, item := range report.Revisions {
		row := map[string]any{
			"revision": item.Revision,
			"file":     item.File,
			"sha256":   item.SHA256,
			"at":       item.At,
			"state":    string(item.State),
		}
		if item.Note != "" {
			row["note"] = item.Note
		}
		if len(item.Divergences) > 0 {
			row["divergences"] = item.Divergences
		}
		revisions = append(revisions, row)
	}
	return map[string]any{
		"status":           "ok",
		"present":          true,
		"plan":             planMap,
		"revisions":        revisions,
		"plan_divergences": report.PlanDivergences,
		"usage":            compositionPlanUsageMap(report.Usage),
	}, nil
}
