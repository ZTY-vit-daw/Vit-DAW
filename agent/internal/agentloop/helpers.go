package agentloop

import (
	"fmt"
	"strings"

	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/planner"
)

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func cloneMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func (r *Runner) buildContextSnapshot(state *runState) contextruntime.Snapshot {
	if state == nil {
		return contextruntime.Build(contextruntime.Input{}, contextruntime.Options{Now: r.now})
	}
	return contextruntime.Build(contextruntime.Input{
		GoalID:                state.goal.GoalID,
		RunID:                 state.goal.RunID,
		UserText:              state.input.UserText,
		GoalSummary:           firstNonEmpty(state.input.Summary, state.goal.Summary, state.input.UserText),
		Conversation:          append([]llm.Message(nil), state.input.Conversation...),
		GoalTrace:             append([]planner.TraceEvent(nil), state.trace...),
		Context:               cloneMap(state.input.Context),
		State:                 cloneMap(state.input.State),
		ProjectHistorySummary: cloneMap(projectHistoryFromState(state)),
		PlanItems:             append([]planner.PlanItem(nil), state.planItems...),
		PendingToolCall:       cloneToolCallPtrValue(state.pendingToolCall),
		PendingToolQueue:      append([]planner.ToolCall(nil), state.pendingToolQueue...),
		ExecutionMemory:       executionMemoryMap(state.executionMemory),
		RecentObservation:     recentObservationMap(state.recentObservation),
		ProjectChange:         messageLoopProjectChangeContext(state),
		PreviousSnapshot:      cloneMap(state.contextSnapshot),
	}, contextruntime.Options{Now: r.now})
}

// buildModelContextSnapshot returns the model-visible projection. The runner
// keeps the complete snapshot in state.contextSnapshot for deterministic
// binding and recovery, but processor-family reasoning must not see loaded
// plug-in identity or topology before it has chosen a family.
func (r *Runner) buildModelContextSnapshot(state *runState, full contextruntime.Snapshot) string {
	if state == nil {
		return "{}"
	}
	modelSnapshot := full
	if messageLoopNeedsNeutralFamilyProjection(state) {
		neutralContext := messageLoopPreFamilyContextProjection(state.input.Context)
		neutralState := messageLoopPreFamilyStateProjection(state.input.State)
		neutralTrace := messageLoopPreFamilyTraceProjection(state.trace)
		neutralObservation := map[string]any{}
		if value, ok := messageLoopPreFamilyValue(recentObservationMap(state.recentObservation)).(map[string]any); ok {
			neutralObservation = value
		}
		// M3-AUTOMATION-SURFACE-PIN-1: the pre-family filter deletes every key
		// containing the "plugin" marker, which silently stripped the
		// plugin_id attribution from successful plugin.get_parameters receipts
		// (the 240 forensics' missing-attribution defect: the kernel reply,
		// harness projection and summary key list all carry it; the neutral
		// model projection dropped it). An automation read receipt answers a
		// tool call the model itself issued in the needs_observation phase —
		// its attribution is the answer, not pre-selection guidance — so the
		// attribution keys are restored on the receipt's summary only. The
		// Context/State/Trace pre-family anonymization is untouched.
		restoreFreeStateAutomationAttribution(neutralObservation, state.recentObservation)
		modelSnapshot = contextruntime.Build(contextruntime.Input{
			GoalID:            state.goal.GoalID,
			RunID:             state.goal.RunID,
			UserText:          state.input.UserText,
			GoalSummary:       firstNonEmpty(state.input.Summary, state.goal.Summary, state.input.UserText),
			GoalTrace:         neutralTrace,
			Context:           neutralContext,
			State:             neutralState,
			RecentObservation: neutralObservation,
			ProjectChange:     messageLoopProjectChangeContext(state),
		}, contextruntime.Options{Now: r.now, SkipPluginSemanticLoad: true})
		// W02-A1b/A1c: the bounded lesson overlay is additive, plug-in-free
		// context. The neutral rebuild reads only the pre-family request
		// allow-list, so without this copy the real free-state model input
		// silently loses the lesson card/node/selected clip (A1c
		// run_20261119_2020 S4). Plugin identity stays stripped by the neutral
		// Context/State/Trace projections above.
		modelSnapshot.LessonContext = full.LessonContext
		// 537 LEGAME-PERSONA-1（返工 R2）：画像 overlay 与 lesson overlay 同法
		// 孪生带法——neutral 重建只读 pre-family 请求面，不带这一拷贝的话真实
		// free-state 模型输入会静默丢画像（539 §8.1 缺口面）。
		modelSnapshot.LessonPersonaContext = full.LessonPersonaContext
		// COMPOSITION-PLAN-INJECT-1 (R2): the bounded composition plan overlay
		// rides the free-state neutral rebuild exactly like the lesson overlay
		// — composition work mainly happens in free state, and the neutral
		// pre-family Context projection strips the request key. The
		// corrupt-plan disclosure travels in full.Warnings, so copy the
		// plan-specific warnings over as well or the free-state model silently
		// loses "the plan was not injected".
		modelSnapshot.CompositionPlanContext = full.CompositionPlanContext
		for _, warning := range full.Warnings {
			if strings.HasPrefix(warning, compositionPlanContextWarningPrefix) {
				modelSnapshot.Warnings = append(modelSnapshot.Warnings, warning)
			}
		}
	}
	projected := contextruntime.ProjectModelSnapshot(contextruntime.ModelProjectionInput{
		Snapshot:          modelSnapshot,
		GoalTrace:         state.trace,
		RecentObservation: recentObservationMap(state.recentObservation),
		ObservationLedger: messageLoopFreeStateObservationLedger(state),
		Profile:           messageLoopModelContextProfile(state),
	}, contextruntime.Options{Now: r.now, SkipPluginSemanticLoad: true})
	// W02-A1b/A1c: the profile allow-list owns CCB/plugin sections, not the
	// bounded lesson overlay. Free-state turns run the selection/materialize/
	// post-action profiles, which would otherwise delete the overlay that the
	// neutral rebuild just preserved; keep it in every profile and drop the
	// now-stale degrade entry so the bookkeeping matches the emitted snapshot.
	if len(full.LessonContext) > 0 {
		projected["lesson_context"] = full.LessonContext
		dropLessonContextOmission(projected)
	}
	// 537 LEGAME-PERSONA-1（返工 R2）：画像 overlay 与 lesson overlay 同法重挂
	// ——profile 允许表不认识该键，重挂 + 去陈旧 omission 保证 free-state/
	// full-profile 两支的模型输入都不丢画像、不假报降级。
	if len(full.LessonPersonaContext) > 0 {
		projected["lesson_persona"] = full.LessonPersonaContext
		dropLessonPersonaOmission(projected)
	}
	// COMPOSITION-PLAN-INJECT-1 (R2): same re-attach as the lesson overlay —
	// the profile allow-list owns CCB/plugin sections, not the bounded plan
	// context. Nothing is attached when the request carried no plan (or a
	// corrupt-plan warning payload): the key stays absent in that case.
	if len(full.CompositionPlanContext) > 0 {
		projected["composition_plan_context"] = full.CompositionPlanContext
		dropCompositionPlanContextOmission(projected)
	}
	return contextruntime.ModelJSON(projected)
}

// compositionPlanContextWarningPrefix must stay in sync with the disclosure
// prefix contextruntime.projectCompositionPlanContext emits into
// Snapshot.Warnings when a plan file cannot be loaded. The R2 test below
// locks the pairing, so a prefix drift fails loudly instead of silently
// dropping the corrupt-plan disclosure from the free-state model input.
const compositionPlanContextWarningPrefix = "composition plan context unavailable: "

// dropLessonContextOmission removes the stale "lesson_context" entry that
// applyModelContextProfile recorded before the overlay is re-attached, so the
// model-visible context_degradation never claims the lesson context was
// omitted when it is present.
func dropLessonContextOmission(snapshot map[string]any) {
	degradation, ok := snapshot["context_degradation"].(map[string]any)
	if !ok {
		return
	}
	omitted, ok := degradation["omitted_sections"].([]string)
	if !ok {
		return
	}
	filtered := make([]string, 0, len(omitted))
	for _, section := range omitted {
		if section != "lesson_context" {
			filtered = append(filtered, section)
		}
	}
	if len(filtered) == len(omitted) {
		return
	}
	degradation["omitted_sections"] = filtered
	if len(filtered) == 0 {
		degradation["status"] = "none"
	}
}

// dropCompositionPlanContextOmission is the dropLessonContextOmission twin
// for the bounded composition plan overlay (COMPOSITION-PLAN-INJECT-1 R2): it
// removes the stale "composition_plan_context" entry that
// applyModelContextProfile recorded before the overlay is re-attached, so the
// model-visible context_degradation never claims the plan context was omitted
// when it is present.
func dropCompositionPlanContextOmission(snapshot map[string]any) {
	degradation, ok := snapshot["context_degradation"].(map[string]any)
	if !ok {
		return
	}
	omitted, ok := degradation["omitted_sections"].([]string)
	if !ok {
		return
	}
	filtered := make([]string, 0, len(omitted))
	for _, section := range omitted {
		if section != "composition_plan_context" {
			filtered = append(filtered, section)
		}
	}
	if len(filtered) == len(omitted) {
		return
	}
	degradation["omitted_sections"] = filtered
	if len(filtered) == 0 {
		degradation["status"] = "none"
	}
}

// dropLessonPersonaOmission is the dropLessonContextOmission twin for the
// bounded lesson persona overlay (537 LEGAME-PERSONA-1 返工 R2): it removes the
// stale "lesson_persona" entry that applyModelContextProfile recorded before
// the overlay is re-attached, so the model-visible context_degradation never
// claims the persona was omitted when it is present.
func dropLessonPersonaOmission(snapshot map[string]any) {
	degradation, ok := snapshot["context_degradation"].(map[string]any)
	if !ok {
		return
	}
	omitted, ok := degradation["omitted_sections"].([]string)
	if !ok {
		return
	}
	filtered := make([]string, 0, len(omitted))
	for _, section := range omitted {
		if section != "lesson_persona" {
			filtered = append(filtered, section)
		}
	}
	if len(filtered) == len(omitted) {
		return
	}
	degradation["omitted_sections"] = filtered
	if len(filtered) == 0 {
		degradation["status"] = "none"
	}
}

func messageLoopFreeStateObservationLedger(state *runState) map[string]any {
	loop := messageLoopFreeStateContext(state)
	return cloneMap(messageLoopMapValue(loop["observation_ledger"]))
}

// restoreFreeStateAutomationAttribution copies the kernel-confirmed
// attribution keys back onto a projected automation read receipt's summary.
// The projection filter is content-blind (key markers), so it cannot tell a
// family-selection leak from the receipt of a tool the model itself called;
// this restore is scoped to exactly the automation read receipts whose
// attribution the no-fabrication rule requires the model to see. Any other
// shape (CCB bundles, mutations, non-automation tools) is left exactly as the
// projection left it.
func restoreFreeStateAutomationAttribution(projected map[string]any, observation *RecentObservation) {
	if len(projected) == 0 || observation == nil || len(observation.Summary) == 0 ||
		!messageLoopIsFreeStateAutomationReadName(firstNonEmpty(observation.Tool, observation.CommandName)) {
		return
	}
	summary := messageLoopMapValue(projected["summary"])
	if len(summary) == 0 {
		return
	}
	for _, key := range []string{"plugin_id", "plugin_name", "plugin_item_id"} {
		if value, ok := observation.Summary[key]; ok && !messageLoopEmptyValue(value) {
			summary[key] = value
		}
	}
}

func messageLoopProjectChangeContext(state *runState) map[string]any {
	if state == nil {
		return nil
	}
	if change := messageLoopMapValue(state.input.Context["free_state_project_change"]); len(change) > 0 {
		return cloneMap(change)
	}
	if change := messageLoopMapValue(state.input.Context["latest_project_change"]); len(change) > 0 {
		return cloneMap(change)
	}
	if change := messageLoopMapValue(state.input.State["latest_change"]); len(change) > 0 {
		return cloneMap(change)
	}
	return nil
}

func messageLoopModelContextProfile(state *runState) contextruntime.ModelContextProfile {
	if state == nil || !messageLoopFreeStateActive(state) {
		return contextruntime.ModelContextProfileFull
	}
	ctx := messageLoopFreeStateContext(state)
	switch strings.ToLower(strings.TrimSpace(firstMapText(ctx, "decision_phase"))) {
	case "processor_materialization":
		return contextruntime.ModelContextProfileMaterialize
	case "post_action_evaluation":
		return contextruntime.ModelContextProfilePostAction
	default:
		return contextruntime.ModelContextProfileSelection
	}
}

func messageLoopNeedsNeutralFamilyProjection(state *runState) bool {
	// Processor materialization is normally local and never re-enters the
	// model. If it does, fail safe: every active free-state turn gets the same
	// neutral prompt assembly and model-visible projection.
	return state != nil && messageLoopFreeStateActive(state)
}

func messageLoopPreFamilyContextProjection(source map[string]any) map[string]any {
	out := map[string]any{}
	// IDs are retained only to preserve target binding. No selected plug-in
	// identity, product, vendor, path, topology, or coverage hint is copied.
	for _, key := range []string{
		"selected_track_id", "selected_scene_track_id", "selected_clip_id",
		"selected_clip_track_id", "piano_roll_focus_clip_id", "piano_roll_focus_track_id",
		"selected_clip_ids", "selected_clip_ranges", "playhead_seconds",
		"current_playhead_seconds", "transport_position_seconds",
		"semantic_entry_verified", "semantic_entry_decision", "orchestration_controller_decision",
	} {
		if value, ok := source[key]; ok && value != nil {
			out[key] = messageLoopPreFamilyValue(value)
		}
	}
	if change := messageLoopProjectChangeContextFromMap(source); len(change) > 0 {
		out["free_state_project_change"] = change
	}
	if refresh := strings.TrimSpace(fmt.Sprint(source["state_refresh"])); refresh != "" && refresh != "<nil>" {
		out["state_refresh"] = refresh
	}
	if closure := messageLoopMapValue(source["minimal_audio_closure"]); len(closure) > 0 {
		budget := messageLoopMapValue(closure["policy"])
		closureProjection := map[string]any{
			"schema_version":       messageLoopText(closure["schema_version"]),
			"closure_id":           messageLoopText(closure["closure_id"]),
			"revision":             closure["revision"],
			"mode":                 messageLoopText(closure["mode"]),
			"phase":                messageLoopText(closure["phase"]),
			"rounds_started":       closure["rounds_started"],
			"no_progress_streak":   closure["no_progress_streak"],
			"unique_observations":  len(messageLoopMapValue(closure["observations"])),
			"max_closure_rounds":   budget["max_closure_rounds"],
			"max_observation_sets": budget["max_unique_observation_sets"],
		}
		frontier := messageLoopMapValue(closure["hypothesis_frontier"])
		if candidates := messageLoopMapRows(frontier["candidates"]); len(candidates) > 0 {
			rows := make([]map[string]any, 0, len(candidates))
			for _, candidate := range candidates {
				rows = append(rows, compactSelectedKeys(candidate, []string{
					"id", "source_observation_id", "view_id", "issue_type", "region", "track_ids", "track_names", "evidence_refs",
				}))
			}
			closureProjection["candidate_frontier"] = rows
			closureProjection["selected_candidate_id"] = messageLoopText(frontier["candidate_id"])
		}
		out["minimal_audio_closure"] = closureProjection
	}
	if out["selected_track_id"] == nil {
		if trackID := firstMapText(source, "selected_plugin_track_id"); trackID != "" {
			out["selected_track_id"] = trackID
		}
	}
	return out
}

func messageLoopProjectChangeContextFromMap(source map[string]any) map[string]any {
	if change := messageLoopMapValue(source["free_state_project_change"]); len(change) > 0 {
		return messageLoopPreFamilyValue(change).(map[string]any)
	}
	if change := messageLoopMapValue(source["latest_project_change"]); len(change) > 0 {
		return messageLoopPreFamilyValue(change).(map[string]any)
	}
	return nil
}

func messageLoopPreFamilyStateProjection(source map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"initialized", "track_count", "user_track_count", "engine_track_count", "internal_track_count", "graph_revision", "project_revision"} {
		if value, ok := source[key]; ok && value != nil {
			out[key] = messageLoopPreFamilyValue(value)
		}
	}
	return out
}

func messageLoopPreFamilyTraceProjection(trace []planner.TraceEvent) []planner.TraceEvent {
	out := make([]planner.TraceEvent, 0, len(trace))
	for _, event := range trace {
		keep := false
		if event.ToolCall != nil && messageLoopIsCCBObservationTool(*event.ToolCall) {
			keep = true
		}
		if event.ToolResult != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(event.ToolResult.Tool)), "ccb.observation_") {
			keep = true
		}
		if !keep {
			continue
		}
		copyEvent := event
		if event.ToolCall != nil {
			call := *event.ToolCall
			call.Args = messageLoopPreFamilyMap(call.Args)
			copyEvent.ToolCall = &call
		}
		if event.ToolResult != nil {
			result := *event.ToolResult
			result.Result = messageLoopPreFamilyToolResultProjection(result)
			copyEvent.ToolResult = &result
		}
		out = append(out, copyEvent)
	}
	return recentTrace(out, 12)
}

// messageLoopPreFamilyToolResultProjection keeps CCB's neutral decision
// surface, rather than copying its transport-sized result into the next model
// turn. The model still receives the view IDs and their neutral metadata, but
// never needs opaque kernel detail to decide what to observe next.
func messageLoopPreFamilyToolResultProjection(result planner.ToolResult) map[string]any {
	switch {
	case messageLoopIsCCBObservationCatalogName(result.Tool):
		return messageLoopPreFamilyCatalogProjection(result.Result)
	case messageLoopIsCCBObservationRequestName(result.Tool):
		bundle := messageLoopMapValue(result.Result["bundle"])
		if len(bundle) == 0 {
			return messageLoopPreFamilyMap(compactSelectedKeys(result.Result, []string{"status", "reason", "error"}))
		}
		// The complete bundle is already carried once by RecentObservation. Keep
		// only receipt-level facts in the trace to avoid multiplying large view
		// payloads on every neutral reasoning turn.
		return messageLoopPreFamilyMap(compactSelectedKeys(bundle, []string{
			"schema_version", "bundle_id", "request_id", "status", "observation_id",
			"target_ref", "project_binding", "freshness", "requested_views",
			"evidence_refs", "limitations", "omission_reasons", "omissions",
			"disclosure_bytes", "max_disclosure_bytes",
		}))
	}
	return messageLoopPreFamilyMap(result.Result)
}

func messageLoopIsCCBObservationCatalogName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ccb.observation_catalog", "ccb_observation_catalog":
		return true
	default:
		return false
	}
}

func messageLoopPreFamilyCatalogProjection(result map[string]any) map[string]any {
	catalog := messageLoopMapValue(result["catalog"])
	if len(catalog) == 0 {
		return messageLoopPreFamilyMap(compactSelectedKeys(result, []string{"status", "reason", "error"}))
	}
	views := make([]map[string]any, 0)
	for _, view := range messageLoopMapRows(catalog["views"]) {
		views = append(views, compactSelectedKeys(view, []string{
			"view_id", "questions", "supported_target_kinds", "temporal_resolution",
			"availability", "quality_ceiling", "limitations", "required_dependencies",
		}))
	}
	out := compactSelectedKeys(catalog, []string{"schema_version", "boundary", "target_ref", "exclusions"})
	if len(views) > 0 {
		out["views"] = views
	}
	return messageLoopPreFamilyMap(out)
}

func messageLoopPreFamilyValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return messageLoopPreFamilyMap(typed)
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, messageLoopPreFamilyValue(item))
		}
		return out
	default:
		return value
	}
}

func messageLoopPreFamilyMap(source map[string]any) map[string]any {
	if len(source) == 0 {
		return nil
	}
	out := make(map[string]any, len(source))
	for key, value := range source {
		if messageLoopPreFamilyForbiddenKey(key) {
			continue
		}
		out[key] = messageLoopPreFamilyValue(value)
	}
	return out
}

func messageLoopPreFamilyForbiddenKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, marker := range []string{
		"plugin", "vendor", "manufacturer", "product", "generic_eq_topology",
		"identity_card", "processor_identity", "topology", "parameter_id", "param_id",
		"required_coverage", "default_coverage", "coverage_axes", "expected_view",
		"recommended_family", "recommended_processor", "processor_type",
	} {
		if strings.Contains(key, marker) {
			return true
		}
	}
	return false
}

func recentTrace(trace []planner.TraceEvent, max int) []planner.TraceEvent {
	if max <= 0 || len(trace) <= max {
		return append([]planner.TraceEvent(nil), trace...)
	}
	return append([]planner.TraceEvent(nil), trace[len(trace)-max:]...)
}

func cloneToolCallPtr(call planner.ToolCall) *planner.ToolCall {
	out := call
	out.Args = cloneMap(call.Args)
	out.Command = cloneMap(call.Command)
	return &out
}

func cloneToolCallPtrValue(call *planner.ToolCall) *planner.ToolCall {
	if call == nil {
		return nil
	}
	return cloneToolCallPtr(*call)
}
