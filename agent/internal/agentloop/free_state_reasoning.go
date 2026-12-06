package agentloop

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"vit-daw-agent/internal/agentprotocol"
	"vit-daw-agent/internal/audioclosure"
	"vit-daw-agent/internal/contextruntime"
	executorpkg "vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/experiment"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/processorintent"
	"vit-daw-agent/internal/processorregistry"
)

const FreeStateDecisionSchema = "free_state_decision.v1"
const FreeStateDiagnosticSchema = "free_state_diagnostic.v1"

const (
	freeStateObservationLedgerSchema = "free_state_observation_ledger.v1"
	freeStateObservationLedgerLimit  = 24
	freeStateMaxObservationRequests  = 3
)

const (
	FreeStateNeedsObservation    = "needs_observation"
	FreeStateNeedsAction         = "needs_action"
	FreeStateNeedsExperiment     = "needs_experiment"
	FreeStateDiagnosticComplete  = "diagnostic_complete"
	FreeStateNoCandidateFound    = "no_candidate_found"
	FreeStateImprovementProposal = "improvement_proposal"
	FreeStateCapabilityBlocked   = "capability_blocked"
	FreeStateSatisfied           = "satisfied"
	// FreeStateHandoffStatus is the B-FREE-STATE-INSTRUMENT-HANDOFF-1 terminal
	// control status: the free-state phase confirmed the target but owns no
	// instrument/preset tool, so the chat host re-enters the ordinary
	// capability-pack loop in the SAME user turn. It carries no execution
	// authority and no tool call.
	FreeStateHandoffStatus        = "handoff"
	FreeStateBlocked              = "blocked"
	freeStateMaxSameFamilyActions = 2
	freeStateMaxActions           = 6
)

// FreeStateHandoffCapabilityInstrumentPreset is the single v1 required
// capability of a free-state handoff. The value names the EXISTING ordinary
// chat capability pack (preset.list / preset.current / preset.load); it is
// never added to the free-state neutral decision surface.
const FreeStateHandoffCapabilityInstrumentPreset = "instrument_preset"

// FreeStateHandoff is the model-owned instrument-preset handoff payload. It
// names the target and the required capability only; the ordinary
// capability-pack loop owns resolution and execution. It grants no execution
// authority.
type FreeStateHandoff struct {
	TargetRef          map[string]any `json:"target_ref"`
	EvidenceRefs       []string       `json:"evidence_refs,omitempty"`
	RequiredCapability string         `json:"required_capability"`
	Reason             string         `json:"reason,omitempty"`
}

// Validate enforces the v1 handoff contract: a target identity and one
// governed required capability. A handoff carries no tool call and no
// mutation; the message-loop output gate enforces the tool-call half and
// FreeStateDecision.Validate enforces the mutation half.
func (h FreeStateHandoff) Validate() error {
	if h.RequiredCapability != FreeStateHandoffCapabilityInstrumentPreset {
		return fmt.Errorf("handoff required_capability must be %s", FreeStateHandoffCapabilityInstrumentPreset)
	}
	kind := strings.ToLower(strings.TrimSpace(firstMapText(h.TargetRef, "kind")))
	id := firstNonEmptyFreeStateText(firstMapText(h.TargetRef, "id"), firstMapText(h.TargetRef, "track_id"))
	if id == "" || (kind != "" && kind != "track") {
		return fmt.Errorf("handoff target_ref must identify one visible track")
	}
	return nil
}

// firstNonEmptyFreeStateText returns the first trimmed non-empty value.
func firstNonEmptyFreeStateText(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

// FreeStateDecision is the model-owned control state for an ordinary-Agent
// observation/action loop. It carries no execution authority.
type FreeStateDecision struct {
	SchemaVersion            string                             `json:"schema_version"`
	Status                   string                             `json:"status"`
	EvidenceStatus           string                             `json:"evidence_status"`
	Summary                  string                             `json:"summary"`
	RemainingIntent          string                             `json:"remaining_intent,omitempty"`
	ProcessorType            string                             `json:"processor_type,omitempty"`
	ImprovementProposal      *agentprotocol.ImprovementProposal `json:"improvement_proposal,omitempty"`
	ExperimentAdmission      *experiment.Admission              `json:"experiment_admission,omitempty"`
	ExperimentMateriality    *experiment.MaterialityEvaluation  `json:"experiment_materiality,omitempty"`
	ExperimentTargetResponse *experiment.TargetEvaluation       `json:"experiment_target_response,omitempty"`
	ExperimentRoundDecision  string                             `json:"experiment_round_decision,omitempty"`
	// SemanticProcessorIntent is the model-owned family/coverage handoff. It
	// contains no plugin identity, path, parameter ID, or vendor mapping.
	SemanticProcessorIntent *processorintent.Intent `json:"semantic_processor_intent,omitempty"`
	RequestedViewIDs        []string                `json:"requested_view_ids,omitempty"`
	// Diagnostic round metadata is model-authored evidence context. It grants
	// no execution authority; it only explains why a same-target/view-set
	// observation may be revisited.
	PriorityReason        string               `json:"priority_reason,omitempty"`
	UnresolvedQuestions   []string             `json:"unresolved_questions,omitempty"`
	DeclaredContradiction bool                 `json:"declared_contradiction,omitempty"`
	ObservationID         string               `json:"observation_id,omitempty"`
	Limitations           []string             `json:"limitations,omitempty"`
	StopReason            string               `json:"stop_reason,omitempty"`
	Diagnostic            *FreeStateDiagnostic `json:"diagnostic,omitempty"`
	// Handoff is the B-FREE-STATE-INSTRUMENT-HANDOFF-1 payload. It is present
	// only with status=handoff and is executed by the ordinary capability-pack
	// loop in the same user turn.
	Handoff *FreeStateHandoff `json:"handoff,omitempty"`
}

// carriesExperimentReport reports whether the decision evaluates an already
// admitted experiment (experiment report fields present) instead of
// proposing a new one. Evaluation reports bind to the experiment through the
// runtime's admission/round identity, not through a re-echoed proposal, so
// they must not be rejected for omitting improvement_proposal (2026-08-25 D1
// smoke: the FS8 evaluation report died on generic validation).
func (d FreeStateDecision) carriesExperimentReport() bool {
	return d.ExperimentMateriality != nil || d.ExperimentTargetResponse != nil ||
		strings.TrimSpace(d.ExperimentRoundDecision) != ""
}

// FreeStateDiagnostic is a model-owned, read-only diagnosis result. The
// runtime verifies only evidence references and never supplies evaluator
// truth or interprets the finding statement.
type FreeStateDiagnostic struct {
	SchemaVersion string                       `json:"schema_version"`
	Status        string                       `json:"status"`
	Findings      []FreeStateDiagnosticFinding `json:"findings,omitempty"`
	Limitations   []string                     `json:"limitations,omitempty"`
}

type FreeStateDiagnosticFinding struct {
	Statement    string         `json:"statement"`
	Scope        map[string]any `json:"scope,omitempty"`
	EvidenceRefs []string       `json:"evidence_refs"`
	Confidence   float64        `json:"confidence,omitempty"`
	Limitation   string         `json:"limitation,omitempty"`
}

func (d *FreeStateDiagnostic) Validate() error {
	if d == nil {
		return nil
	}
	if strings.TrimSpace(d.SchemaVersion) != FreeStateDiagnosticSchema {
		return fmt.Errorf("diagnostic schema_version must be %s", FreeStateDiagnosticSchema)
	}
	switch strings.ToLower(strings.TrimSpace(d.Status)) {
	case "confirmed", "ruled_out", "unresolved":
	default:
		return fmt.Errorf("diagnostic status must be confirmed, ruled_out, or unresolved")
	}
	if len(d.Findings) == 0 && strings.ToLower(strings.TrimSpace(d.Status)) != "unresolved" {
		return fmt.Errorf("diagnostic requires at least one finding unless status=unresolved")
	}
	for i, finding := range d.Findings {
		if strings.TrimSpace(finding.Statement) == "" {
			return fmt.Errorf("diagnostic finding %d requires statement", i)
		}
		if len(finding.EvidenceRefs) == 0 {
			return fmt.Errorf("diagnostic finding %d requires evidence_refs", i)
		}
		if finding.Confidence < 0 || finding.Confidence > 1 {
			return fmt.Errorf("diagnostic finding %d confidence must be between 0 and 1", i)
		}
	}
	return nil
}

func (d FreeStateDecision) Validate() error {
	if strings.TrimSpace(d.SchemaVersion) != FreeStateDecisionSchema {
		return fmt.Errorf("schema_version must be %s", FreeStateDecisionSchema)
	}
	status := strings.ToLower(strings.TrimSpace(d.Status))
	if d.Handoff != nil && status != FreeStateHandoffStatus {
		return fmt.Errorf("handoff payload requires status=%s", FreeStateHandoffStatus)
	}
	if status == FreeStateHandoffStatus {
		if d.SemanticProcessorIntent != nil {
			return fmt.Errorf("handoff must not carry semantic_processor_intent")
		}
		if d.ImprovementProposal != nil || d.ExperimentAdmission != nil ||
			d.ExperimentMateriality != nil || d.ExperimentTargetResponse != nil ||
			strings.TrimSpace(d.ExperimentRoundDecision) != "" {
			return fmt.Errorf("handoff must not carry a proposal or experiment mutation fields")
		}
	}
	if d.SemanticProcessorIntent != nil && status != FreeStateNeedsAction {
		if err := d.SemanticProcessorIntent.Validate(); err != nil {
			return fmt.Errorf("semantic_processor_intent: %w", err)
		}
	}
	if d.ImprovementProposal != nil {
		if err := d.ImprovementProposal.Validate(); err != nil {
			return fmt.Errorf("improvement_proposal: %w", err)
		}
		if status != FreeStateNeedsExperiment && status != FreeStateImprovementProposal {
			return fmt.Errorf("improvement_proposal requires status=%s or %s", FreeStateImprovementProposal, FreeStateNeedsExperiment)
		}
	}
	if d.ExperimentAdmission != nil {
		if err := d.ExperimentAdmission.Validate(); err != nil {
			return fmt.Errorf("experiment_admission: %w", err)
		}
	}
	if d.ExperimentMateriality != nil {
		if err := d.ExperimentMateriality.Validate(); err != nil {
			return fmt.Errorf("experiment_materiality: %w", err)
		}
	}
	if d.ExperimentTargetResponse != nil {
		if err := d.ExperimentTargetResponse.Validate(); err != nil {
			return fmt.Errorf("experiment_target_response: %w", err)
		}
	}
	if d.ExperimentRoundDecision != "" && status != FreeStateNeedsExperiment {
		return fmt.Errorf("experiment_round_decision requires status=%s", FreeStateNeedsExperiment)
	}
	if d.Diagnostic != nil {
		if err := d.Diagnostic.Validate(); err != nil {
			return err
		}
	}
	switch status {
	case FreeStateNeedsObservation, "observation_in_progress":
		// Catalog discovery is a model-visible observation step but does not
		// request a view set.  An empty requested_view_ids is therefore valid
		// only when the turn calls ccb.observation_catalog; a concrete
		// ccb.observation_request is still required to carry a non-empty set and
		// is checked by the message-loop output gate.
	case FreeStateNeedsAction:
		if strings.TrimSpace(d.RemainingIntent) == "" {
			return fmt.Errorf("needs_action requires remaining_intent")
		}
		switch strings.ToLower(strings.TrimSpace(d.ProcessorType)) {
		case "eq", "compressor", "limiter", "gate_expander", "gate", "expander", "de_esser", "deesser", "de-esser", "transient_shaper", "transient", "multiband_dynamics", "multiband", "reverb", "delay", "distortion", "native":
		default:
			return fmt.Errorf("needs_action requires a governed processor_type or an explicit native handoff")
		}
		if d.SemanticProcessorIntent != nil {
			if err := validateFreeStateProcessorIntent(*d.SemanticProcessorIntent, d.ProcessorType); err != nil {
				return err
			}
		}
	case FreeStateNeedsExperiment, FreeStateImprovementProposal:
		if d.ImprovementProposal == nil && !d.carriesExperimentReport() {
			return fmt.Errorf("improvement proposal state requires improvement_proposal")
		}
		if strings.TrimSpace(d.EvidenceStatus) == "" {
			return fmt.Errorf("improvement proposal state requires evidence_status")
		}
	case FreeStateDiagnosticComplete, FreeStateNoCandidateFound:
		if strings.ToLower(strings.TrimSpace(d.EvidenceStatus)) != "sufficient" {
			return fmt.Errorf("%s requires evidence_status=sufficient", status)
		}
		if d.Diagnostic == nil {
			return fmt.Errorf("%s requires an evidence-backed diagnostic", status)
		}
	case FreeStateSatisfied:
		if strings.ToLower(strings.TrimSpace(d.EvidenceStatus)) != "sufficient" {
			return fmt.Errorf("satisfied requires evidence_status=sufficient")
		}
	case FreeStateBlocked, FreeStateCapabilityBlocked:
		// Summary is the canonical human-readable boundary. stop_reason and
		// limitations add structure when available but are not redundant gates.
	case FreeStateHandoffStatus:
		// B-FREE-STATE-INSTRUMENT-HANDOFF-1: a handoff is a control handoff,
		// not a mutation. It must name one visible track and the one governed
		// ordinary capability, and it must not carry any proposal, experiment,
		// processor-intent, or mutation-shaped field.
		if d.Handoff == nil {
			return fmt.Errorf("handoff requires a handoff payload")
		}
		if err := d.Handoff.Validate(); err != nil {
			return fmt.Errorf("handoff: %w", err)
		}
		if d.ImprovementProposal != nil || d.ExperimentAdmission != nil ||
			d.ExperimentMateriality != nil || d.ExperimentTargetResponse != nil ||
			strings.TrimSpace(d.ExperimentRoundDecision) != "" {
			return fmt.Errorf("handoff must not carry a proposal or experiment mutation fields")
		}
	default:
		return fmt.Errorf("status must be needs_observation, needs_action, improvement_proposal, needs_experiment, diagnostic_complete, no_candidate_found, capability_blocked, handoff, or a supported legacy state")
	}
	if strings.TrimSpace(d.Summary) == "" {
		return fmt.Errorf("summary is required")
	}
	return nil
}

func cloneFreeStateDecision(in *FreeStateDecision) *FreeStateDecision {
	if in == nil {
		return nil
	}
	out := *in
	out.RequestedViewIDs = append([]string(nil), in.RequestedViewIDs...)
	out.UnresolvedQuestions = append([]string(nil), in.UnresolvedQuestions...)
	if in.ExperimentAdmission != nil {
		out.ExperimentAdmission = cloneExperimentAdmission(in.ExperimentAdmission)
	}
	if in.ExperimentMateriality != nil {
		out.ExperimentMateriality = cloneExperimentMateriality(in.ExperimentMateriality)
	}
	if in.ExperimentTargetResponse != nil {
		out.ExperimentTargetResponse = cloneExperimentTargetResponse(in.ExperimentTargetResponse)
	}
	out.Limitations = append([]string(nil), in.Limitations...)
	if in.ImprovementProposal != nil {
		proposal := *in.ImprovementProposal
		proposal.EvidenceRefs = append([]string(nil), in.ImprovementProposal.EvidenceRefs...)
		proposal.Limitations = append([]string(nil), in.ImprovementProposal.Limitations...)
		proposal.NeedsResolution = append([]string(nil), in.ImprovementProposal.NeedsResolution...)
		proposal.Target = cloneMap(in.ImprovementProposal.Target)
		proposal.ParameterBounds = cloneMap(in.ImprovementProposal.ParameterBounds)
		proposal.VerificationPlan = cloneMap(in.ImprovementProposal.VerificationPlan)
		out.ImprovementProposal = &proposal
	}
	if in.SemanticProcessorIntent != nil {
		intent := *in.SemanticProcessorIntent
		intent.RequiredCoverage = append([]string(nil), in.SemanticProcessorIntent.RequiredCoverage...)
		intent.EvidenceRefs = append([]string(nil), in.SemanticProcessorIntent.EvidenceRefs...)
		if in.SemanticProcessorIntent.Rejection != nil {
			rejection := *in.SemanticProcessorIntent.Rejection
			if in.SemanticProcessorIntent.Rejection.Details != nil {
				rejection.Details = cloneMap(in.SemanticProcessorIntent.Rejection.Details)
			}
			intent.Rejection = &rejection
		}
		out.SemanticProcessorIntent = &intent
	}
	if in.Diagnostic != nil {
		diagnostic := *in.Diagnostic
		diagnostic.Limitations = append([]string(nil), in.Diagnostic.Limitations...)
		diagnostic.Findings = make([]FreeStateDiagnosticFinding, len(in.Diagnostic.Findings))
		for i, finding := range in.Diagnostic.Findings {
			diagnostic.Findings[i] = finding
			diagnostic.Findings[i].EvidenceRefs = append([]string(nil), finding.EvidenceRefs...)
			diagnostic.Findings[i].Scope = cloneMap(finding.Scope)
		}
		out.Diagnostic = &diagnostic
	}
	if in.Handoff != nil {
		handoff := *in.Handoff
		handoff.TargetRef = cloneMap(in.Handoff.TargetRef)
		handoff.EvidenceRefs = append([]string(nil), in.Handoff.EvidenceRefs...)
		out.Handoff = &handoff
	}
	return &out
}

func cloneExperimentAdmission(in *experiment.Admission) *experiment.Admission {
	if in == nil {
		return nil
	}
	data, err := json.Marshal(in)
	if err != nil {
		return nil
	}
	out := &experiment.Admission{}
	if json.Unmarshal(data, out) != nil {
		return nil
	}
	return out
}

func cloneExperimentMateriality(in *experiment.MaterialityEvaluation) *experiment.MaterialityEvaluation {
	if in == nil {
		return nil
	}
	data, err := json.Marshal(in)
	if err != nil {
		return nil
	}
	out := &experiment.MaterialityEvaluation{}
	if json.Unmarshal(data, out) != nil {
		return nil
	}
	return out
}

func cloneExperimentTargetResponse(in *experiment.TargetEvaluation) *experiment.TargetEvaluation {
	if in == nil {
		return nil
	}
	data, err := json.Marshal(in)
	if err != nil {
		return nil
	}
	out := &experiment.TargetEvaluation{}
	if json.Unmarshal(data, out) != nil {
		return nil
	}
	return out
}

func validateFreeStateProcessorIntent(intent processorintent.Intent, processorType string) error {
	if err := intent.Validate(); err != nil {
		return fmt.Errorf("semantic_processor_intent: %w", err)
	}
	if strings.EqualFold(strings.TrimSpace(intent.Status), processorintent.StatusUnresolved) {
		return fmt.Errorf("semantic_processor_intent: unresolved intent cannot request needs_action")
	}
	if strings.ToLower(strings.TrimSpace(intent.ControlMode)) != processorintent.ControlModeSemantic {
		return fmt.Errorf("semantic_processor_intent: needs_action requires control_mode=semantic_loop")
	}
	registry, err := processorregistry.Default()
	if err != nil {
		return fmt.Errorf("semantic_processor_intent: processor registry unavailable: %w", err)
	}
	if definition, ok := registry.Resolve(intent.Family); !ok {
		return fmt.Errorf("semantic_processor_intent: family is not registered")
	} else if err := registry.ValidateCoverage(definition.Family, intent.RequiredCoverage); err != nil {
		return fmt.Errorf("semantic_processor_intent: %w", err)
	} else if definition.InspectOnly {
		return fmt.Errorf("semantic_processor_intent: inspect-only family cannot enter needs_action")
	}
	if expected := processorFamilyForFreeStateType(processorType); expected != "" && expected != intent.Family {
		return fmt.Errorf("semantic_processor_intent family %s does not match processor_type %s", intent.Family, processorType)
	}
	return nil
}

func processorFamilyForFreeStateType(processorType string) string {
	switch strings.ToLower(strings.TrimSpace(processorType)) {
	case "eq", processorintent.FamilyStaticEQ:
		return processorintent.FamilyStaticEQ
	case "compressor", processorintent.FamilyBroadbandCompressor:
		return processorintent.FamilyBroadbandCompressor
	case "limiter":
		return processorintent.FamilyLimiter
	case "gate", "expander", processorintent.FamilyGateExpander:
		return processorintent.FamilyGateExpander
	case "de-esser", "deesser", "de_esser":
		return processorintent.FamilyDeEsser
	case "transient", processorintent.FamilyTransientShaper:
		return processorintent.FamilyTransientShaper
	case "multiband", processorintent.FamilyMultibandDynamics:
		return processorintent.FamilyMultibandDynamics
	default:
		return ""
	}
}

func nonEmptyFreeStateStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func messageLoopFreeStateContext(state *runState) map[string]any {
	if state == nil {
		return nil
	}
	return messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
}

func messageLoopFreeStatePromptContext(state *runState) map[string]any {
	source := messageLoopFreeStateContext(state)
	if len(source) == 0 {
		return nil
	}
	out := compactSelectedKeys(source, []string{
		"schema_version", "loop_id", "status", "decision_phase", "original_intent", "active_intent",
		"cycle", "max_cycles", "continuation_budget", "continuation_used", "observation_ids", "latest_decision",
		"requires_post_action_observation",
		// DIAG3-3: the mechanical observation-saturation notice is runtime
		// state disclosure; it rides the compact projection so the structured
		// ledger JSON and the prompt directive stay consistent.
		"observation_saturation_notice",
		// FIX-PLUGIN-SELECT-1: the bounded plugin-candidate disclosure rides
		// the compact projection for the same consistency reason — the
		// structured JSON and the prompt directive must never disagree about
		// which candidates a multi-candidate family admits.
		"plugin_candidate_disclosure",
	})
	// M3-AUTOMATION-SURFACE-PIN-1: pinned automation parameter surfaces ride
	// the same always-injected ledger JSON so a successful plugin.get_parameters
	// read survives the single-slot recent_observation eviction (240 forensics:
	// plugin identity and ranges were last seen at rows 72/73 of 106 and the
	// model's "missing identifier/range" claim was literally true). Rows are
	// expiry-checked at read time so the JSON never cites a revision-stale pin.
	if rows := freeStateAutomationSurfaceRowsForState(state); len(rows) > 0 {
		out["automation_surfaces"] = cloneBoundedMapRows(rows, freeStateAutomationSurfaceLedgerLimit)
	}
	if target := messageLoopMapValue(source["target_ref"]); len(target) > 0 {
		// Family selection has no need for a loaded-instance identity. Keep only
		// the track binding needed to interpret the CCB observation scope.
		out["target_ref"] = compactSelectedKeys(target, []string{"kind", "id", "track_id", "confidence", "source"})
		if !strings.EqualFold(firstMapText(target, "kind"), "track") {
			delete(out["target_ref"].(map[string]any), "id")
		}
	}
	if decision := messageLoopMapValue(source["latest_decision"]); len(decision) > 0 {
		out["latest_decision"] = compactSelectedKeys(decision, []string{
			"schema_version", "status", "evidence_status", "summary", "remaining_intent",
			"processor_type", "improvement_proposal", "experiment_admission", "experiment_materiality", "experiment_target_response", "experiment_round_decision", "semantic_processor_intent", "diagnostic", "requested_view_ids", "priority_reason", "unresolved_questions", "declared_contradiction", "observation_id", "limitations", "stop_reason",
		})
	}
	if queue := messageLoopFreeStatePriorityQueuePromptSummary(state); len(queue) > 0 {
		// D2-NEUTRAL3: the closure host already records which diagnostic
		// dimensions are open/closed/skipped. Disclosing that record makes
		// "dimensions still unobserved" a model-visible fact; it upgrades no
		// readiness or guarantee.
		out["priority_queue"] = queue
	}
	actions := messageLoopMapRows(source["actions"])
	if len(actions) > 0 {
		start := len(actions) - 3
		if start < 0 {
			start = 0
		}
		rows := make([]map[string]any, 0, len(actions)-start)
		for _, action := range actions[start:] {
			row := compactSelectedKeys(action, []string{
				"cycle", "processor_type", "workflow", "status", "recorded_at",
			})
			if receipt := messageLoopMapValue(action["receipt"]); len(receipt) > 0 {
				row["receipt_summary"] = messageLoopFreeStateReceiptPromptSummary(receipt)
			}
			rows = append(rows, row)
		}
		out["actions"] = rows
	}
	return out
}

func messageLoopFreeStateReceiptPromptSummary(receipt map[string]any) map[string]any {
	out := compactSelectedKeys(receipt, []string{
		"schema_version", "status", "track_id",
	})
	if controller := messageLoopMapValue(receipt["controller_result"]); len(controller) > 0 {
		out["controller_result"] = compactSelectedKeys(controller, []string{"status", "atomic", "control_count"})
	}
	if audit := messageLoopMapValue(receipt["parameter_audit"]); len(audit) > 0 {
		out["parameter_audit"] = compactSelectedKeys(audit, []string{"status", "target_parameter_count", "non_target_parameters_unchanged"})
	}
	if evaluation := messageLoopMapValue(receipt["com_evaluation"]); len(evaluation) > 0 {
		out["com_evaluation"] = messageLoopFreeStateCOMEvaluationPromptSummary(evaluation)
	}
	if verification := messageLoopMapValue(receipt["verification"]); len(verification) > 0 {
		out["verification"] = compactSelectedKeys(verification, []string{
			"status", "structural", "acoustic", "user_acceptance", "summary",
		})
	}
	return out
}

func messageLoopFreeStateCOMEvaluationPromptSummary(evaluation map[string]any) map[string]any {
	out := compactSelectedKeys(evaluation, []string{"com_version", "status", "mode", "projection_id"})
	change := messageLoopMapValue(evaluation["behavior_change"])
	if len(change) == 0 {
		return out
	}
	compactChange := compactSelectedKeys(change, []string{"status"})
	dimensions := messageLoopMapRows(change["dimensions"])
	if len(dimensions) > 0 {
		rows := make([]map[string]any, 0, len(dimensions))
		for _, dimension := range dimensions {
			row := compactSelectedKeys(dimension, []string{
				"dimension", "status", "classification", "confidence", "basis", "metrics",
			})
			rows = append(rows, row)
		}
		compactChange["dimensions"] = rows
	}
	out["behavior_change"] = compactChange
	return out
}

func messageLoopFreeStateActive(state *runState) bool {
	row := messageLoopFreeStateContext(state)
	if len(row) == 0 {
		return false
	}
	status := strings.ToLower(firstMapText(row, "status"))
	// "handoff" is terminal for the free-state loop: the ordinary
	// capability-pack loop owns the rest of the user turn.
	return status != "completed" && status != "cancelled" && status != "blocked" && status != FreeStateHandoffStatus
}

// messageLoopFreeStateJudgmentBoundary reports whether the experiment in the
// loop context is durably parked at the human-judgment boundary. GLM ruling 3:
// the boundary persists at experiment scope — any earlier round that requested
// a user judgment without the judgment landing keeps the whole experiment
// parked (only the settle family is admitted afterwards); the current round
// additionally parks while a recorded judgment awaits its settle decision.
func messageLoopFreeStateJudgmentBoundary(state *runState) bool {
	if state == nil {
		return false
	}
	loop := messageLoopFreeStateContext(state)
	experimentRow := messageLoopMapValue(loop["experiment"])
	status := strings.ToLower(firstMapText(experimentRow, "status"))
	if status == string(experiment.StatusSettled) || status == string(experiment.StatusStopped) {
		return false
	}
	rounds := messageLoopMapRows(experimentRow["rounds"])
	if len(rounds) == 0 {
		return false
	}
	for _, round := range rounds {
		if freeStateBool(round["user_judgment_requested"]) && len(messageLoopMapRows(round["user_judgment_evidence"])) == 0 {
			return true
		}
	}
	round := rounds[len(rounds)-1]
	if len(messageLoopMapRows(round["user_judgment_evidence"])) > 0 {
		return true
	}
	return strings.ToLower(strings.TrimSpace(firstMapText(round, "decision"))) == string(experiment.DecisionUserJudgment)
}

// messageLoopFreeStateJudgmentBoundaryIssue is the final-gate defense-in-depth
// for the human-judgment boundary. Even if a scheduler continuation slips
// through the chat-side guards, a model decision that would revive the loop
// (observation / action / new admission) is rejected here; only the
// settle-family round decisions remain legal.
func messageLoopFreeStateJudgmentBoundaryIssue(state *runState, decision *FreeStateDecision) string {
	if state == nil || decision == nil || !messageLoopFreeStateJudgmentBoundary(state) {
		return ""
	}
	if strings.TrimSpace(decision.ExperimentRoundDecision) != "" {
		switch experiment.RoundDecision(strings.TrimSpace(decision.ExperimentRoundDecision)) {
		case experiment.DecisionRetain, experiment.DecisionRollback, experiment.DecisionStopped:
			return ""
		}
	}
	return "the experiment round is parked at the human-judgment boundary; the model may only report the final settle round decision (retained / rolled_back / stopped-ambiguous) — no further observation, action, or new admission is permitted"
}

// A successful catalog call is a durable observation boundary. Repeating it
// cannot add evidence and previously caused scheduler continuations to spend
// their entire bounded budget rediscovering the same view IDs.
func messageLoopFreeStateCatalogAlreadyObserved(state *runState) bool {
	if state == nil {
		return false
	}
	for _, event := range state.trace {
		if event.ToolResult == nil || !messageLoopIsCCBObservationCatalogName(event.ToolResult.Tool) || toolStatusFailed(event.ToolResult.Status) {
			continue
		}
		catalog := messageLoopMapValue(event.ToolResult.Result["catalog"])
		if len(messageLoopMapRows(catalog["views"])) > 0 {
			return true
		}
	}
	return false
}

// TIMING-1 anti-abuse accounting keys ride the durable loop context the same
// way the BOUNDARY-1 terminal-turn fields do: the agentloop output gate
// records at the rejection boundary, and the chat-side continuation merge
// keeps the counters monotonic across slices. Advisory ruling #5 anti-abuse
// rules 1-3: an evidence-type G-gate bounce consumes no closure checkpoint
// but is counted (admission_rejection_count, capped at two per loop); a
// resubmitted proposal with an identical fingerprint and no new evidence
// revision re-enters no ordinary loop — the terminal turn locks directly; the
// second G-gate rejection locks the terminal turn and discloses the
// accumulated structured gaps. All values are content-free counters and the
// machine-readable gap records themselves.
const (
	freeStateAdmissionRejectionCountKey         = "admission_rejection_count"
	freeStateAdmissionRejectionGapsKey          = "admission_rejection_gaps"
	freeStateLastRejectedFingerprintKey         = "last_rejected_proposal_fingerprint"
	freeStateLastRejectedEvidenceRevisionKey    = "last_rejected_evidence_revision"
	freeStateAdmissionRejectionLimit            = 2
	freeStateTerminalReasonAdmissionExhausted   = "admission_rejections_exhausted"
	freeStateTerminalReasonDuplicateFingerprint = "duplicate_proposal_fingerprint"
)

// freeStateAdmissionRejectionCount reads the durable bounce counter.
func freeStateAdmissionRejectionCount(state *runState) int {
	if state == nil {
		return 0
	}
	return messageLoopFreeStatePositiveInt(messageLoopFreeStateContext(state)[freeStateAdmissionRejectionCountKey])
}

// freeStateProposalFingerprint is the normalized hash of an improvement
// proposal: JSON-canonical serialization (struct field order fixed, map keys
// sorted) with the list-typed citation fields sorted, so a semantically
// identical resubmission cannot escape the duplicate check by reordering
// fields or citations (advisory rule: fix normalization/hash, never prompt).
func freeStateProposalFingerprint(proposal *agentprotocol.ImprovementProposal) string {
	if proposal == nil {
		return ""
	}
	normalized := *proposal
	normalized.EvidenceRefs = append([]string(nil), proposal.EvidenceRefs...)
	sort.Strings(normalized.EvidenceRefs)
	normalized.Limitations = append([]string(nil), proposal.Limitations...)
	sort.Strings(normalized.Limitations)
	normalized.NeedsResolution = append([]string(nil), proposal.NeedsResolution...)
	sort.Strings(normalized.NeedsResolution)
	data, err := json.Marshal(normalized)
	if err != nil {
		return ""
	}
	digest := sha256.Sum256(data)
	return "proposal:" + hex.EncodeToString(digest[:12])
}

// freeStateDuplicateFingerprintDisclosureTemplate is the frozen TIMING-2
// locked-turn honesty sentence (closed template; the single slot is the
// machine fingerprint). Pinned by test.
const freeStateDuplicateFingerprintDisclosureTemplate = "DUPLICATE FINGERPRINT LOCK (mechanical runtime state): the previously rejected proposal (fingerprint %s) resubmitted without a new evidence revision will be refused as a duplicate fingerprint. The legal outputs now are a new proposal that satisfies the admission gate, or an explicit terminal decision (for example blocked or no_candidate_found with limitations)."

// freeStateLockedDuplicateFingerprintDisclosure renders the TIMING-2 locked-turn
// duplicate-fingerprint honesty sentence: on a terminal-locked turn whose
// latched rejected fingerprint still matches the current evidence revision,
// the model is told that resubmitting that exact proposal will be refused as
// a duplicate fingerprint, and what the legal outputs are. Machine slots
// only (the fingerprint); the decision parameter additionally requires the
// bounced decision to BE that same-fingerprint resubmission for the
// gate-message variant. Pure disclosure: it never feeds a verdict, and the
// anti-abuse accounting itself is untouched (on a locked turn the bounce
// boundary takes the terminal branch before the ordinary note).
func freeStateLockedDuplicateFingerprintDisclosure(state *runState, decision *FreeStateDecision) string {
	if state == nil || !messageLoopFreeStateTerminalTurnLocked(state) {
		return ""
	}
	loop := messageLoopFreeStateContext(state)
	rejected := strings.TrimSpace(messageLoopText(loop[freeStateLastRejectedFingerprintKey]))
	if rejected == "" {
		return ""
	}
	rejectedRevision := strings.TrimSpace(messageLoopText(loop[freeStateLastRejectedEvidenceRevisionKey]))
	if rejectedRevision == "" || rejectedRevision != messageLoopFreeStateEvidenceRevision(state) {
		return ""
	}
	if decision != nil {
		if decision.ImprovementProposal == nil {
			return ""
		}
		if fingerprint := freeStateProposalFingerprint(decision.ImprovementProposal); fingerprint == "" || fingerprint != rejected {
			return ""
		}
	}
	return fmt.Sprintf(freeStateDuplicateFingerprintDisclosureTemplate, rejected)
}

// messageLoopFreeStateEvidenceRevision reads the revision the anti-abuse
// accounting compares against: the closure's current project revision, the
// identity a fresh revision-bound citation must carry.
func messageLoopFreeStateEvidenceRevision(state *runState) string {
	if state == nil {
		return ""
	}
	return strings.TrimSpace(firstMapText(messageLoopMapValue(state.input.Context["minimal_audio_closure"]), "project_revision"))
}

// lockFreeStateTerminalTurnInContext sets the BOUNDARY-1 terminal-turn latch
// from the agentloop side (the same durable key the chat side locks) with a
// TIMING-1 admission reason. Like the chat-side lock it is idempotent and
// never clears; an existing lock and its reason always win, so the
// budget-critical / last-checkpoint reservation is never downgraded or
// swallowed by an admission rejection (advisory rule 4).
func lockFreeStateTerminalTurnInContext(state *runState, reason string) {
	if state == nil || strings.TrimSpace(reason) == "" {
		return
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	if len(loop) == 0 || freeStateBool(loop[freeStateTerminalTurnLockedKey]) {
		return
	}
	loop[freeStateTerminalTurnLockedKey] = true
	loop["terminal_turn_reason"] = reason
	state.input.Context["free_state_reasoning_loop"] = loop
}

// messageLoopFreeStateNoteAdmissionRejection records the anti-abuse
// accounting at the final-gate bounce boundary. It fires only when the
// rejection issue the model actually received is the G-gate structured-gap
// refusal for an evidence-bearing needs_experiment decision (the message is
// recomputed and compared, the same identity pattern the retired
// phase-deferred marker used); content-shaped rejections (validation,
// judgment boundary, settle-report shape) return a different issue and never
// count.
func messageLoopFreeStateNoteAdmissionRejection(state *runState, out messageLoopOutput, issue string) {
	if state == nil || out.FreeStateDecision == nil || strings.TrimSpace(issue) == "" {
		return
	}
	status := strings.ToLower(strings.TrimSpace(out.FreeStateDecision.Status))
	if status != FreeStateNeedsExperiment && status != FreeStateImprovementProposal {
		return
	}
	if out.FreeStateDecision.ImprovementProposal == nil {
		return
	}
	failed := evaluateFreeStateNeedsExperimentGate(state, out.FreeStateDecision)
	if len(failed) == 0 || freeStateNeedsExperimentGateFailureMessage(state, out.FreeStateDecision, failed) != issue {
		return
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	if len(loop) == 0 {
		return
	}
	previousCount := messageLoopFreeStatePositiveInt(loop[freeStateAdmissionRejectionCountKey])
	previousFingerprint := strings.TrimSpace(messageLoopText(loop[freeStateLastRejectedFingerprintKey]))
	previousRevision := strings.TrimSpace(messageLoopText(loop[freeStateLastRejectedEvidenceRevisionKey]))
	currentRevision := messageLoopFreeStateEvidenceRevision(state)
	fingerprint := freeStateProposalFingerprint(out.FreeStateDecision.ImprovementProposal)

	// Advisory rule 2: identical fingerprint + no new evidence revision never
	// re-enters the ordinary loop — lock the terminal turn directly.
	duplicateResubmission := previousFingerprint != "" && fingerprint == previousFingerprint &&
		previousRevision == currentRevision
	// Advisory rule 3: the second G-gate rejection locks the terminal turn and
	// discloses the accumulated gaps.
	exhausted := previousCount+1 >= freeStateAdmissionRejectionLimit

	gaps := append([]map[string]any(nil), messageLoopMapRows(loop[freeStateAdmissionRejectionGapsKey])...)
	gap := freeStateAdmissionGap(state, out.FreeStateDecision, failed)
	if data, err := json.Marshal(gap); err == nil {
		row := map[string]any{}
		if json.Unmarshal(data, &row) == nil {
			gaps = append(gaps, row)
		}
	}
	loop[freeStateAdmissionRejectionCountKey] = previousCount + 1
	loop[freeStateAdmissionRejectionGapsKey] = gaps
	loop[freeStateLastRejectedFingerprintKey] = fingerprint
	loop[freeStateLastRejectedEvidenceRevisionKey] = currentRevision
	state.input.Context["free_state_reasoning_loop"] = loop
	if duplicateResubmission {
		lockFreeStateTerminalTurnInContext(state, freeStateTerminalReasonDuplicateFingerprint)
		return
	}
	if exhausted {
		lockFreeStateTerminalTurnInContext(state, freeStateTerminalReasonAdmissionExhausted)
	}
}

// BOUNDARY-1 terminal-turn reservation keys ride the durable loop context
// exactly like the phase-deferred marker above: the chat side locks, the
// agentloop output gate enforces, and the retry counter increments at the
// rejection boundary so it survives the continuation merge.
const (
	freeStateTerminalTurnLockedKey = "terminal_turn_locked"
	freeStateTerminalRetryCountKey = "terminal_retry_count"
	// freeStateTerminalTurnMaxRetries bounds the strengthened terminal retry
	// at one per loop (BOUNDARY-1 §1.3).
	freeStateTerminalTurnMaxRetries = 1
)

// FreeStateTerminalFallbackStopReason marks the honest fallback settle after
// the terminal turn produced no admissible final decision and its one
// strengthened retry also failed (BOUNDARY-1 §1.3). It is not a model
// decision and never counts as a success exit.
const FreeStateTerminalFallbackStopReason = "free_state_terminal_turn_unparseable"

// FreeStateTerminalGateRejectedStopReason marks the same honest fallback when
// the locked turn's output WAS an admissible decision shape (a complete
// proposal or a terminal status) that the admission gates refused: parseable,
// complete, gate-rejected. FIX-F3-G4-SEMANTICS: the old single
// "unparseable" verdict mislabeled exactly this case (run 201633 — two valid
// complete proposals died as "unparseable").
const FreeStateTerminalGateRejectedStopReason = "free_state_terminal_turn_gate_rejected"

// freeStateTerminalTurnSentence is the frozen final-turn directive
// (BOUNDARY-1 §2.3c). Closed template: no domain, track, plugin, dosage, or
// view content; pinned by test. 246 (M3-TERMINAL-ROUTE-WORDING-1) added the
// third legal shape between the historical two: a direct automation.set_points
// mutation call when every write element is already in hand — 244 forensics
// §2.2 #1 pinned the terminal two-choice locking the final turn into
// proposal-or-blocked with no direct-call exit for time-varying goals; the
// wording mirrors the v2 write-gate trigger semantics (243) same-source.
const freeStateTerminalTurnSentence = "This is the final turn: return a final decision now — a bounded improvement proposal, a direct automation.set_points mutation call when every write element (target track, parameter, in-range values, time range) is already in hand (the runtime governance gate pauses it into a user confirmation card automatically), or an explicit terminal statement of where you are blocked."

// freeStateTerminalTurnRetryDirective is the frozen strengthened retry
// sentence fed back on the first rejected terminal turn (BOUNDARY-1 §1.3).
// Closed template; pinned by test.
const freeStateTerminalTurnRetryDirective = "This retry is the last turn of the loop: the previous output was not an admissible final decision. Return one strict JSON object whose free_state.status is needs_experiment with a complete improvement_proposal, a handoff at or after the target-confirmed phase, or a terminal status (satisfied, diagnostic_complete, no_candidate_found, capability_blocked, blocked). Any other output settles the task honestly without a model decision."

func messageLoopFreeStateTerminalTurnLocked(state *runState) bool {
	if state == nil {
		return false
	}
	return freeStateBool(messageLoopFreeStateContext(state)[freeStateTerminalTurnLockedKey])
}

func messageLoopFreeStateTerminalRetryCount(state *runState) int {
	if state == nil {
		return 0
	}
	return messageLoopFreeStatePositiveInt(messageLoopFreeStateContext(state)[freeStateTerminalRetryCountKey])
}

// messageLoopFreeStateNoteTerminalRetry increments the loop-context retry
// counter at the terminal rejection boundary (SCAFFOLD-1 marker pattern: the
// durable loop merge keeps it monotonic across slices).
func messageLoopFreeStateNoteTerminalRetry(state *runState) {
	if state == nil {
		return
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	if len(loop) == 0 {
		return
	}
	loop[freeStateTerminalRetryCountKey] = messageLoopFreeStateTerminalRetryCount(state) + 1
	state.input.Context["free_state_reasoning_loop"] = loop
}

// freeStateTerminalDecisionAdmitted reports whether a decision status is one
// of the two legal terminal-turn families (BOUNDARY-1 §1.2): needs_experiment
// (or its improvement_proposal alias) with a complete proposal, or the
// TerminalDecisions family. needs_experiment without a proposal is not
// admitted on a locked turn — the ordinary G1-G8 admission path stays the
// authority for proposal completeness and never gets weakened here.
func freeStateTerminalDecisionAdmitted(decision *FreeStateDecision) bool {
	if decision == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(decision.Status)) {
	case FreeStateNeedsExperiment, FreeStateImprovementProposal:
		return decision.ImprovementProposal != nil
	case FreeStateSatisfied, FreeStateDiagnosticComplete, FreeStateNoCandidateFound, FreeStateCapabilityBlocked, FreeStateBlocked:
		return true
	case FreeStateHandoffStatus:
		return decision.Handoff != nil
	}
	return false
}

// messageLoopFreeStateTerminalTurnIssue enforces the locked terminal turn at
// the output gate: every output that is not (a) needs_experiment with a
// complete proposal or (b) a TerminalDecisions-family decision is refused
// with the frozen final-turn sentence. Tool calls of any kind are refused on
// a locked turn, so the reserved checkpoint cannot be consumed by an
// observation or continuation request.
func messageLoopFreeStateTerminalTurnIssue(state *runState, out messageLoopOutput) string {
	if !messageLoopFreeStateTerminalTurnLocked(state) {
		return ""
	}
	if out.NeedsClarification {
		// A clarification request is a decision-shaped dodge from the final
		// turn; the model must decide from the evidence it holds.
		return freeStateTerminalTurnSentence
	}
	if strings.TrimSpace(out.FailureReason) != "" {
		// Failure reasons keep their dedicated protocol path.
		return ""
	}
	if out.FreeStateDecision == nil || len(out.ToolCalls) > 0 || !freeStateTerminalDecisionAdmitted(out.FreeStateDecision) {
		return freeStateTerminalTurnSentence
	}
	return ""
}

// messageLoopJSONRepairRetryPrompt identifies the fixed strengthened retry
// directive for the terminal-fallback three-piece evidence when the terminal
// turn failed at the JSON parse/repair layer (the retry prompt is the
// message-loop JSON repair system directive).
const messageLoopJSONRepairRetryPrompt = "message_loop JSON repair directive (source=message_loop_repair): return one strict JSON object; preserve a recoverable free_state decision exactly; unrecoverable content returns failure_reason=model_protocol_failure"

// messageLoopFreeStateTerminalRawUnparseable is the BOUNDARY-1 §3.2 strict
// terminal-parse verdict for a locked turn's raw model response: the response
// must be exactly one JSON object (a single markdown fence wrapper is
// tolerated). Prose-mixed or multi-object outputs cannot prove which shape is
// the final decision and are classified unparseable — no lenient repair, no
// silent default; the one strengthened retry and then the honest fallback
// apply.
func messageLoopFreeStateTerminalRawUnparseable(raw string) bool {
	text := strings.TrimSpace(raw)
	if text == "" {
		return true
	}
	if fenced := fencedJSONBlocks(text); len(fenced) == 1 {
		text = strings.TrimSpace(fenced[0])
	} else if len(fenced) > 1 {
		return true
	}
	if !strings.HasPrefix(text, "{") || !strings.HasSuffix(text, "}") {
		return true
	}
	return len(balancedJSONObjectCandidates(text, 2)) != 1
}

// messageLoopTerminalFallbackResult finishes a terminal-turn-locked slice
// with the BOUNDARY-1 §1.3 honest fallback: no admissible final decision
// after the one strengthened retry. stopReason separates the two honest
// verdicts: unparseable (no admissible decision shape was produced) versus
// gate-rejected (a complete admissible decision the admission gates refused —
// FIX-F3-G4-SEMANTICS: the single "unparseable" label misreported exactly that
// case). The three-piece evidence (original response, retry prompt, fallback
// reason) lands in the artifact diagnostic log, and the result carries the
// dedicated fallback stop reason so the chat side routes it into today's
// honest settle — never a success exit.
func messageLoopTerminalFallbackResult(r *Runner, state *runState, fingerprint, raw, retryPrompt, stopReason, detail string) Result {
	appendMessageLoopDiagnostic(messageLoopDiagnostic{
		Stage:             "free_state_terminal_fallback",
		Error:             stopReason + ": " + detail,
		GoalID:            state.goal.GoalID,
		RunID:             state.goal.RunID,
		ConversationID:    messageLoopConversationID(state),
		PromptFingerprint: fingerprint,
		Raw:               raw,
		RetryPrompt:       retryPrompt,
	})
	state.trace = append(state.trace, planner.TraceEvent{Kind: "final_gate", Message: "terminal-turn fallback: " + detail})
	state.modelProtocolFailure = true
	res := r.fail(state, fmt.Errorf("terminal turn produced no admissible final decision after one strengthened retry"))
	res.StopReason = stopReason
	return res
}

func messageLoopFreeStateOutputIssue(state *runState, out messageLoopOutput) string {
	active := messageLoopFreeStateActive(state)
	if !active {
		if out.FreeStateDecision != nil {
			return "free_state is only valid while a free_state_reasoning_loop context is active"
		}
		return ""
	}
	// BOUNDARY-1 §1.2: a terminal-turn-locked loop admits only the two legal
	// final families; every other output (observation, action, clarification,
	// proposal-less needs_experiment, any tool call) bounces with the frozen
	// final-turn sentence. All later checks (validation, phase policy,
	// admission gates) still apply unchanged to whatever is admitted here.
	if issue := messageLoopFreeStateTerminalTurnIssue(state, out); issue != "" {
		return issue
	}
	if out.NeedsClarification || strings.TrimSpace(out.FailureReason) != "" {
		return ""
	}
	if out.FreeStateDecision == nil {
		return "an active free-state reasoning loop requires one free_state_decision.v1 on every reasoning turn; preserve the original intent and state whether observation, action, satisfaction, or a blocker comes next"
	}
	if issue := messageLoopFreeStateJudgmentBoundaryIssue(state, out.FreeStateDecision); issue != "" {
		return issue
	}
	if err := out.FreeStateDecision.Validate(); err != nil {
		return "invalid free_state decision: " + err.Error()
	}
	diagnosticOnly := messageLoopFreeStateDiagnosticOnly(state)
	status := strings.ToLower(strings.TrimSpace(out.FreeStateDecision.Status))
	if status == FreeStateHandoffStatus {
		// B-FREE-STATE-INSTRUMENT-HANDOFF-1: the handoff has its own gate. It is
		// checked before the phase-decision policy because the handoff status is
		// a control handoff, not a processor decision; the phase half (FS6+
		// only) is enforced here without changing the audioclosure phase policy
		// table.
		return messageLoopFreeStateHandoffIssue(state, out, diagnosticOnly)
	}
	if issue := messageLoopFreeStatePhaseDecisionIssue(state, status); issue != "" {
		return issue
	}
	switch status {
	case FreeStateNeedsObservation:
		if diagnosticOnly && messageLoopFreeStateDiagnosticEvidenceWindowClosed(state) {
			return "diagnostic-only observation window is closed after a usable non-structural CCB observation; do not call another tool and return your own terminal free_state_diagnostic.v1 conclusion now (use unresolved with limitations when the available evidence is insufficient)"
		}
		if out.Final || len(out.ToolCalls) == 0 {
			return "needs_observation must be non-final and call at least one admitted tool: ccb.observation_catalog / ccb.observation_request, or the automation surface (plugin.get_parameters, automation.get_curve, automation.set_points, automation.clear_region)"
		}
		requestCalls := make([]planner.ToolCall, 0, len(out.ToolCalls))
		requestFingerprints := map[string]bool{}
		automationMutations := 0
		for _, call := range out.ToolCalls {
			if !messageLoopIsCCBObservationTool(call) {
				// M3-LLM-GATE-OPEN-1（闸 1 开放）：needs_observation 轮放行决策轮
				// automation 准入面——读工具（plugin.get_parameters /
				// automation.get_curve）与写工具（automation.set_points /
				// clear_region，经 harness 治理门）合法；ccb 专属 view-set/
				// target/指纹检查只对 ccb 调用执行。诊断专用轮不开放。
				if diagnosticOnly {
					return "diagnostic-only free-state turns may not call the automation surface; use CCB observation tools only and end with your diagnostic conclusion"
				}
				if !messageLoopIsFreeStateAutomationSurfaceCall(call) {
					return "needs_observation may call only CCB observation catalog/request tools or the admitted automation surface (plugin.get_parameters, automation.get_curve, automation.set_points, automation.clear_region) in the free-state loop"
				}
				if messageLoopIsFreeStateAutomationMutationName(normalizedActionName(call, executorpkg.Result{})) {
					automationMutations++
					if automationMutations > 1 {
						return "needs_observation may contain at most one automation mutation call (automation.set_points / automation.clear_region) per turn; every mutation separately passes the runtime governance gate"
					}
				}
				continue
			}
			if messageLoopIsCCBObservationCatalogName(normalizedActionName(call, executorpkg.Result{})) && messageLoopFreeStateCatalogAlreadyObserved(state) {
				return "ccb.observation_catalog already returned a successful catalog in this loop; request a cataloged observation view or return the concrete evidence boundary"
			}
			if !messageLoopIsCCBObservationRequestName(normalizedActionName(call, executorpkg.Result{})) {
				continue
			}
			requestCalls = append(requestCalls, call)
			if issue := messageLoopFreeStateTrackTargetIssue(state, call); issue != "" {
				return issue
			}
			callViews := messageLoopStringList(call.Args["view_ids"])
			if _, issue := messageLoopFreeStateNormalizedCallViewSet(call.Args["view_ids"]); issue != "" {
				return "ccb.observation_request view_ids " + issue
			}
			fingerprint := messageLoopFreeStateRequestFingerprint(callViews, messageLoopCCBTargetFromCall(call))
			if fingerprint == "" {
				return "ccb.observation_request must have a deterministic view-set and target fingerprint"
			}
			if requestFingerprints[fingerprint] {
				return "needs_observation must not repeat the same CCB view set and target in one turn"
			}
			requestFingerprints[fingerprint] = true
			if issue := messageLoopFreeStateRejectedViewSetIssue(state, callViews, messageLoopCCBTargetFromCall(call)); issue != "" {
				return issue
			}
			if issue := messageLoopFreeStateAlreadyObservedIssue(state, callViews, messageLoopCCBTargetFromCall(call), freeStateReObservationMetadata(out.FreeStateDecision)); issue != "" {
				return issue
			}
		}
		if len(requestCalls) > freeStateMaxObservationRequests {
			return fmt.Sprintf("needs_observation may contain at most %d distinct ccb.observation_request calls in one turn", freeStateMaxObservationRequests)
		}
		if issue := messageLoopFreeStateRequestedCallsIssue(out.FreeStateDecision.RequestedViewIDs, requestCalls); issue != "" {
			return issue
		}
		if issue := messageLoopFreeStateDiagnosticFrequencyFloorIssue(state, requestCalls); issue != "" {
			return issue
		}
		if issue := messageLoopFreeStateCandidateProgressionIssue(state, status, requestCalls); issue != "" {
			return issue
		}
	case FreeStateNeedsAction:
		if diagnosticOnly {
			return "diagnostic-only free-state turns must end with a diagnostic conclusion and may not enter a processor action"
		}
		if len(out.ToolCalls) != 0 {
			return "needs_action must contain no direct mutation tool calls; the local governed processor router owns materialization and confirmation"
		}
		if messageLoopFreeStateSemanticIntentRequired(state) && out.FreeStateDecision.SemanticProcessorIntent == nil {
			return "needs_action requires semantic_processor_intent.v1; family and required_coverage must be selected by the model"
		}
		if !messageLoopFreeStateProcessorGoverned(out.FreeStateDecision.ProcessorType) {
			return "the requested processor_type has no governed open-semantic execution path in this release; only eq, compressor, limiter, gate_expander, de_esser, transient_shaper, and multiband_dynamics are executable here, so return blocked for the unsupported family instead of substituting, recommending, or loading another processor"
		}
		ctx := messageLoopFreeStateContext(state)
		if phase := strings.ToLower(firstMapText(ctx, "decision_phase")); phase == "post_action_evaluation" &&
			strings.ToLower(strings.TrimSpace(out.FreeStateDecision.EvidenceStatus)) != "sufficient" {
			return "post-action evidence is inconclusive or insufficient; no further processor write is allowed until a new governed reasoning turn obtains decisive evidence"
		}
		if !messageLoopHasSuccessfulCCBObservationRequest(state) {
			if freeStateBool(ctx["requires_post_action_observation"]) {
				return "cannot select another processor action after an action until a fresh model-requested CCB observation_request has returned a usable read-only evidence bundle in this reasoning cycle"
			}
			return "cannot select the first processor action until at least one model-requested CCB observation_request has returned a usable read-only evidence bundle"
		}
		if issue := messageLoopFreeStateCandidateProgressionIssue(state, status, nil); issue != "" {
			return issue
		}
		if count := messageLoopFreeStateActionCount(ctx); count >= freeStateMaxActions {
			return fmt.Sprintf("the free-state loop reached its bounded %d-action limit; return blocked instead of writing another processor action", freeStateMaxActions)
		}
		if count := messageLoopFreeStateProcessorApplyCount(ctx, out.FreeStateDecision.ProcessorType); count >= freeStateMaxSameFamilyActions {
			return fmt.Sprintf("the same processor family reached its bounded %d-action limit; return blocked or address a different unresolved clause", freeStateMaxSameFamilyActions)
		}
	case FreeStateNeedsExperiment, FreeStateImprovementProposal:
		if diagnosticOnly {
			return "diagnostic-only free-state turns must end with a diagnostic conclusion and may not enter an improvement experiment"
		}
		if len(out.ToolCalls) != 0 {
			return "needs_experiment must contain no direct mutation tool calls; the existing governed execution layer owns materialization and confirmation"
		}
		if issue := messageLoopFreeStateRoundPendingSettlementIssue(messageLoopFreeStateContext(state)); issue != "" && !freeStateDecisionCarriesExperimentReport(out.FreeStateDecision) {
			// A mid-round admission is the needs_experiment-shaped escape hatch
			// from the settle turn: without report fields it re-enters the
			// admission path, the chat layer maps the proposal-less decision to
			// a terminal capability_blocked, and the round strands without
			// materiality (2026-08-28 121306/130901 smokes). One mutation per
			// round is already spent; only the settle report is legal here.
			return "an applied experiment round is pending settlement, so this needs_experiment is an illegal second admission mid-round; " + issue
		}
		// A decision carrying experiment report fields evaluates an already
		// admitted experiment; it is not a new admission. The G1-G7 gate
		// re-checks pre-apply state (project binding revision, frontier,
		// target evidence) that legitimately changed after Apply, so running
		// it again rejected every evaluation report at FS8 (2026-08-25 D1
		// smoke: "failed: G1_project_binding, G5_frontier_established,
		// G6_target_evidence"). The report itself is validated by the
		// experiment schema validators; the settlement path still enforces
		// the one-round/single-mutation budget.
		if out.FreeStateDecision.ExperimentMateriality != nil || out.FreeStateDecision.ExperimentTargetResponse != nil ||
			strings.TrimSpace(out.FreeStateDecision.ExperimentRoundDecision) != "" {
			if m := out.FreeStateDecision.ExperimentMateriality; m != nil {
				if err := m.Validate(); err != nil {
					return "invalid experiment_materiality: " + err.Error()
				}
			}
			if tr := out.FreeStateDecision.ExperimentTargetResponse; tr != nil {
				if err := tr.Validate(); err != nil {
					return "invalid experiment_target_response: " + err.Error()
				}
			}
			// Symmetric with the satisfied/blocked branches: after an applied
			// action the settle report is only legal once the fresh post-action
			// CCB observation has returned in this reasoning cycle. Without this
			// gate the settle turn skipped the observation and parked the round
			// at the human judgment boundary with zero post-action evidence
			// (2026-08-28 10:27/10:42 smokes).
			ctx := messageLoopFreeStateContext(state)
			if freeStateBool(ctx["requires_post_action_observation"]) && !messageLoopHasSuccessfulCCBObservationRequest(state) {
				return "cannot report experiment materiality/target response after an applied action until a fresh CCB observation_request has returned in this reasoning cycle; request the post-action observation first, then settle the experiment on its evidence"
			}
			if messageLoopFreeStateRoundPendingSettlementIssue(ctx) != "" && out.FreeStateDecision.ImprovementProposal == nil {
				// The settle report rides the preserved proposal. A report
				// without it is mapped to a terminal capability_blocked by the
				// chat layer ("needs_experiment requires a model-submitted
				// improvement_proposal"), silently terminalizing the loop while
				// the round is still unsettled. Refuse it here so the retry can
				// repeat the preserved proposal unchanged.
				return "the settle report must repeat the preserved improvement_proposal unchanged (the one the admitted round executed); without it the report cannot be booked to the round; example: " + freeStateSettleReportExample
			}
			if issue := messageLoopFreeStateRoundOwesInterventionIssue(state, ctx); issue != "" {
				return issue
			}
		} else if !messageLoopFreeStateRunningMultiRoundExperiment(state) {
			// A proposal-only needs_experiment on a running D2-2 multi-round
			// experiment is an intra-round proposal of that already-admitted
			// experiment, not a new admission: G1's contract-vs-closure revision
			// equality is structurally false after the first applied
			// intervention (the contract revision is frozen at admission, the
			// closure revision advances with every round), so running the full
			// gate refused every owed-round proposal and its needs_observation
			// retry direction collided with the anti-duplicate observation gate
			// until the continuation budget burnt (20260830_085624). Mirrors the
			// report-carrying skip above; the round-level boundaries stay
			// enforced — the pending-settlement refusal above, the judgment
			// boundary, the per-round single intervention budget, and the
			// execution-layer base revision match.
			if failed := evaluateFreeStateNeedsExperimentGate(state, out.FreeStateDecision); len(failed) > 0 {
				// FIX-F3-G4-SEMANTICS 方案乙: on the locked terminal turn a
				// complete proposal refused only by the evidence-completeness
				// family (G3-G6) parks instead of bouncing. The locked turn
				// bans every tool, so those gates are structurally
				// unclosable here; the bounce → strengthened-retry → fallback
				// chain killed exactly this honest output as
				// "unparseable" (run 201633) while the green round's
				// capability_blocked concession passed (run 103431) — a
				// reverse incentive. Parking changes no anti-abuse accounting:
				// the locked-turn branch in message_loop.go never notes an
				// admission rejection, the lock stays latched (parking is not
				// re-entry), and the decision flows the ordinary admitted
				// path so the chat side surfaces it on the proposal
				// confirmation face with the open-dimensions disclosure for
				// the user to adjudicate.
				if messageLoopFreeStateTerminalTurnLocked(state) &&
					freeStateTerminalDecisionAdmitted(out.FreeStateDecision) &&
					FreeStateFailedGatesAllEvidenceCompleteness(failed) {
					return ""
				}
				// The single-usable-bundle weak gate is replaced by the seven-part
				// admission gate (docs/FREE_STATE_NEEDS_EXPERIMENT_GATE_V1.md). Gate
				// failure has exactly one legal exit: needs_observation. TIMING-1:
				// the refusal carries the structured content-blind gap, and the
				// anti-abuse accounting (admission_rejection_count / proposal
				// fingerprint / terminal lock) is noted at the bounce boundary in
				// message_loop.go.
				message := freeStateNeedsExperimentGateFailureMessage(state, out.FreeStateDecision, failed)
				// TIMING-2 ②: on a locked turn, when the bounced decision IS the
				// latched same-fingerprint resubmission at an unchanged evidence
				// revision, the refusal the model receives also carries the
				// duplicate-fingerprint disclosure — the strengthened retry's
				// prompt embeds this issue, so the one retry tells the model the
				// resubmission is futile and what the legal outputs are. The pure
				// gap template above stays free of the accounting keys: the
				// anti-abuse identity comparison recomputes it and must stay
				// stable across the fingerprint latch (TIMING-1 pin).
				if disclosure := freeStateLockedDuplicateFingerprintDisclosure(state, out.FreeStateDecision); disclosure != "" {
					message += " " + disclosure
				}
				return message
			}
		}
	case FreeStateSatisfied, FreeStateDiagnosticComplete, FreeStateNoCandidateFound:
		if len(out.ToolCalls) != 0 {
			return status + " must contain no tool calls"
		}
		if status == FreeStateNoCandidateFound {
			if issue := messageLoopFreeStateNoCandidateIssue(state); issue != "" {
				return issue
			}
			if messageLoopFreeStateQueueStillOpen(state) {
				return "no_candidate_found is not valid while the diagnostic priority queue still has open dimensions; observe the next queued dimension or return blocked with the concrete evidence boundary"
			}
			if messageLoopFreeStateClaimsProjectPerfect(*out.FreeStateDecision, out.Reply) {
				return "no_candidate_found is an exhausted-queue boundary, not a clean bill of health; describe the bounded evidence searched and the questions left open instead of asserting the project has no problems"
			}
		}
		if status == FreeStateSatisfied && strings.EqualFold(messageLoopTaskContractKind(state), "improvement") {
			return "satisfied is a legacy local conclusion and cannot settle an open improvement contract; return needs_experiment with an evidence-backed improvement_proposal, no_candidate_found with a bounded diagnostic, or capability_blocked with the concrete boundary"
		}
		// The improvement contract settles only through a governed experiment
		// outcome, no_candidate_found, or a capability boundary (its own
		// completion criteria). A confirmed diagnostic is exactly the moment
		// an improvement task must convert that finding into a bounded
		// proposal; letting diagnostic_complete settle here silently turns
		// the open improvement task into an unrequested diagnostic-only run
		// (2026-08-25 D1 smoke: sufficient masking evidence closed as
		// diagnostic_complete and the experiment chain never started).
		if status == FreeStateDiagnosticComplete && !diagnosticOnly && strings.EqualFold(messageLoopTaskContractKind(state), "improvement") {
			return "diagnostic_complete cannot settle an open improvement contract; convert the confirmed diagnostic into needs_experiment with one bounded improvement_proposal citing the confirmed findings, or return no_candidate_found with a bounded ruled-out diagnostic, or capability_blocked with the concrete boundary"
		}
		ctx := messageLoopFreeStateContext(state)
		if freeStateBool(ctx["requires_post_action_observation"]) && !messageLoopHasSuccessfulCCBObservationRequest(state) {
			return "cannot mark the original intent satisfied after an action until a fresh CCB observation_request has returned in this reasoning cycle"
		}
		if issue := messageLoopFreeStateRoundPendingSettlementIssue(ctx); issue != "" {
			return issue
		}
		if diagnosticOnly {
			if issue := messageLoopFreeStateDiagnosticIssue(state, out.FreeStateDecision); issue != "" {
				return issue
			}
		}
	case FreeStateBlocked, FreeStateCapabilityBlocked:
		if len(out.ToolCalls) != 0 {
			return "blocked must contain no tool calls"
		}
		if messageLoopFreeStateClaimsUnavailableObservation(state, *out.FreeStateDecision) {
			return "cannot claim that observation is unavailable: ccb.observation_catalog and ccb.observation_request are available in this free-state turn; use the CCB catalog/request protocol, then decide the treatment family from the returned bounded evidence and limitations"
		}
		// Symmetric with the satisfied/no_candidate gate above: after an
		// applied action the loop must not settle on any terminal — blocked
		// included — until a fresh post-action CCB observation has returned
		// in this reasoning turn. Without this, blocked is an escape hatch
		// that skips the mandatory post-action evidence step (2026-08-25 D1
		// smoke: the post-action turn settled capability_blocked on a
		// pre-action authorization objection without ever observing rev 20).
		ctx := messageLoopFreeStateContext(state)
		if freeStateBool(ctx["requires_post_action_observation"]) && !messageLoopHasSuccessfulCCBObservationRequest(state) {
			return "cannot return blocked after an applied action until a fresh CCB observation_request has returned in this reasoning cycle; request the post-action observation first, then settle the experiment on its evidence"
		}
		if issue := messageLoopFreeStateRoundPendingSettlementIssue(ctx); issue != "" {
			return issue
		}
		if diagnosticOnly {
			if issue := messageLoopFreeStateDiagnosticIssue(state, out.FreeStateDecision); issue != "" {
				return issue
			}
		}
	}
	return ""
}

// freeStateSettleReportExample is the concrete JSON shape of the settle report
// the post_action_evaluation turn must emit on the preserved proposal. The
// final-gate feedback previously described it in prose only; 8-turn retries
// still produced bare terminals or next-step suggestions instead of the report
// (2026-08-28 121306→130901 smokes), so the refusal message now carries the
// shape itself as a direct example. The evidence_refs placeholder must point at
// the round's fresh post-action observation id.
const freeStateSettleReportExample = `{"status":"needs_experiment","evidence_status":"sufficient","improvement_proposal":<the preserved improvement_proposal unchanged>,"experiment_materiality":{"state":"material|subthreshold|none","evaluation":"agent_evaluable|insufficient_dose|ambiguous","summary":"<acoustic materiality read from the fresh post-action evidence>","evidence_refs":["<fresh post-action observation id>"],"attempt":1},"experiment_target_response":{"response":"directional|sufficient|absent|ambiguous","outcome":"human_audition_ready|agent_evaluable|ambiguous","summary":"<target response classification>","evidence_refs":["<same fresh post-action observation id>"]},"experiment_round_decision":"user_judgment_pending","summary":"<settle summary for the human judgment boundary>"}`

func freeStateDecisionCarriesExperimentReport(decision *FreeStateDecision) bool {
	if decision == nil {
		return false
	}
	return decision.ExperimentMateriality != nil || decision.ExperimentTargetResponse != nil ||
		strings.TrimSpace(decision.ExperimentRoundDecision) != ""
}

// messageLoopFreeStateRoundPendingSettlement reports whether the model-visible
// context describes an applied D1 experiment round whose fresh post-action
// observation is recorded but which has no settlement decision yet. While this
// holds, the only legal terminal-shaped output is the structured settle report
// (or a blocked decision carrying the concrete evaluation boundary).
func messageLoopFreeStateRoundPendingSettlement(state *runState) bool {
	if state == nil {
		return false
	}
	return messageLoopFreeStateRoundPendingSettlementIssue(messageLoopFreeStateContext(state)) != ""
}

// messageLoopFreeStateRoundPendingSettlementIssue refuses bare terminal
// decisions while an applied D1 experiment round has its fresh post-action
// observation recorded but no settlement yet. Without this the post-action
// turn strands the round on a bare capability_blocked and the human judgment
// boundary never opens (2026-08-28 12:41/12.34 smokes: settle evidence booked
// deterministically, the model still returned bare terminals). The round state
// is authoritative: chat's storeFreeStateLoop rewrites decision_phase back to
// processor_selection once the deterministic booking clears
// requires_post_action_observation, so keying on the phase would blind the
// gate exactly when the evidence is booked (2026-08-28 19:49 smoke: bare
// capability_blocked passed the gate at decision_phase=processor_selection).
func messageLoopFreeStateRoundPendingSettlementIssue(ctx map[string]any) string {
	if len(ctx) == 0 {
		return ""
	}
	experiment := messageLoopMapValue(ctx["experiment"])
	if len(experiment) == 0 || !strings.EqualFold(strings.TrimSpace(messageLoopText(experiment["status"])), "running") {
		return ""
	}
	rounds := messageLoopMapRows(experiment["rounds"])
	if len(rounds) == 0 {
		return ""
	}
	round := rounds[len(rounds)-1]
	if strings.TrimSpace(messageLoopText(round["decision"])) != "" {
		return ""
	}
	for _, observation := range messageLoopMapRows(round["observations"]) {
		if freeStateBool(observation["post_action"]) && freeStateBool(observation["fresh"]) {
			return "the applied experiment round has fresh post-action evidence recorded and is pending settlement; emit the settle report JSON on the preserved proposal (or the concrete blocked boundary that prevents evaluating the recorded evidence), example: " + freeStateSettleReportExample
		}
	}
	return ""
}

// messageLoopFreeStateOwedRoundBaseReference mirrors the chat layer's
// freeStateOwedRoundBaseReference selection rule: the current round's newest
// fresh non-post-action observation as the mechanical citation
// "observation_id@project_revision". Both refusal faces (the HTTP settle
// demotion and this in-loop gate) derive the citation from the same loop
// projection, so the named reference can never drift between them.
func messageLoopFreeStateOwedRoundBaseReference(ctx map[string]any) string {
	experiment := messageLoopMapValue(ctx["experiment"])
	rounds := messageLoopMapRows(experiment["rounds"])
	if len(rounds) == 0 {
		return ""
	}
	round := rounds[len(rounds)-1]
	observations := messageLoopMapRows(round["observations"])
	for index := len(observations) - 1; index >= 0; index-- {
		observation := observations[index]
		if freeStateBool(observation["post_action"]) || !freeStateBool(observation["fresh"]) {
			continue
		}
		// The experiment round projection serializes the identity as
		// observation_id (20260829_223957 on-stack trace: reading "id" fell
		// back to the unnamed-copy variant although the round carried its
		// fresh base).
		obsID := strings.TrimSpace(messageLoopText(observation["observation_id"]))
		revision := strings.TrimSpace(messageLoopText(observation["project_revision"]))
		if obsID == "" || revision == "" {
			continue
		}
		return obsID + "@" + revision
	}
	return ""
}

// messageLoopFreeStateRoundOwesInterventionIssue refuses a settle report on a
// freshly opened multi-round round that has not acted yet: such a round has no
// applied intervention to settle and owes one bounded intervention proposal.
// The chat layer already refuses the settle booking server-side (S3h2), but a
// scheduler-driven continuation never reads that response — the refusal must
// land in the message loop's own final-gate feedback, the only surface every
// next continuation round consumes (20260829_215139 trace: three scheduler
// replays of the same settle report, each bounced only by the broad-acoustic
// legacy gate with copy that never states the round's actual debt).
func messageLoopFreeStateRoundOwesInterventionIssue(state *runState, ctx map[string]any) string {
	if len(ctx) == 0 {
		return ""
	}
	experiment := messageLoopMapValue(ctx["experiment"])
	if len(experiment) == 0 || !strings.EqualFold(strings.TrimSpace(messageLoopText(experiment["status"])), "running") {
		return ""
	}
	// The sealed single-round tier keeps its boundary behavior untouched; only
	// the multi-round tier (admission budget within 2..max) opens recalibration
	// rounds that can owe an intervention.
	if !messageLoopFreeStateMultiRoundTier(state) {
		return ""
	}
	// GLM ruling 3: while an earlier round's human judgment has not landed the
	// whole experiment stays parked and only the settle family is admitted —
	// the owed proposal belongs to the round opened after the judgment lands,
	// never to the parked boundary (chat-side bookFreeStateRecalibrationRoundBase
	// guards the same split).
	if messageLoopFreeStateJudgmentBoundary(state) {
		return ""
	}
	rounds := messageLoopMapRows(experiment["rounds"])
	if len(rounds) == 0 {
		return ""
	}
	spent, budget := 0, 0
	if resolved, ok := messageLoopExperimentAdmissionBudget(state); ok {
		budget = resolved
	}
	for _, round := range rounds {
		spent += len(messageLoopMapRows(round["interventions"]))
	}
	if budget <= 0 || spent >= budget {
		return ""
	}
	round := rounds[len(rounds)-1]
	if len(messageLoopMapRows(round["interventions"])) != 0 || strings.TrimSpace(messageLoopText(round["decision"])) != "" {
		return ""
	}
	if freeStateBool(ctx["requires_post_action_observation"]) {
		// The applied-boundary race window: the round already executed and owes
		// its settle retry, not a proposal (the observation gate above owns
		// that refusal).
		return ""
	}
	if base := messageLoopFreeStateOwedRoundBaseReference(ctx); base != "" {
		return "the current experiment round has not applied its bounded intervention yet, so there is no round to settle; emit the one owed bounded intervention proposal instead (improvement_proposal JSON without experiment report fields) citing the round's fresh base observation " + base + ", or the concrete blocked boundary that prevents proposing"
	}
	return "the current experiment round has not applied its bounded intervention yet, so there is no round to settle; emit the one owed bounded intervention proposal instead (improvement_proposal JSON without experiment report fields) citing the round's current fresh base observation, or the concrete blocked boundary that prevents proposing"
}

func messageLoopTaskContractKind(state *runState) string {
	if state == nil {
		return ""
	}
	contract := messageLoopMapValue(state.input.Context["task_contract"])
	return strings.ToLower(messageLoopText(contract["kind"]))
}

func messageLoopFreeStateCandidateProgressionIssue(state *runState, status string, calls []planner.ToolCall) string {
	if state == nil {
		return ""
	}
	closure := messageLoopMapValue(state.input.Context["minimal_audio_closure"])
	frontier := messageLoopMapValue(closure["hypothesis_frontier"])
	candidates := messageLoopMapRows(frontier["candidates"])
	if len(candidates) == 0 {
		return ""
	}
	selected := messageLoopText(frontier["candidate_id"])
	allowedTracks := map[string]bool{}
	for _, candidate := range candidates {
		if selected != "" && messageLoopText(candidate["id"]) != selected {
			continue
		}
		for _, trackID := range messageLoopStringList(candidate["track_ids"]) {
			allowedTracks[trackID] = true
		}
	}
	if len(allowedTracks) == 0 {
		return "closure candidate frontier is malformed; return blocked with the evidence boundary"
	}
	targetObservedNow := messageLoopFreeStateCandidateTargetObserved(state, allowedTracks)
	if status == FreeStateNeedsAction {
		if selected == "" && !targetObservedNow {
			return "closure candidates require an explicit target-level observation before needs_action; select one listed candidate track first"
		}
		return ""
	}
	if status != FreeStateNeedsObservation {
		return ""
	}
	// CandidateID is written only after an admitted track-level observation
	// lands on one of the candidate tracks. At that point the minimal closure
	// has completed its one narrowing step: another observation would turn the
	// bounded closure back into an open-ended inspection loop. The model must
	// either hand off an evidence-supported action, propose a bounded
	// improvement experiment, or state the concrete evidence/capability
	// boundary.
	if selected != "" || targetObservedNow {
		if status == FreeStateNeedsObservation && messageLoopFreeStateCandidateTargetEvidencePartial(state, allowedTracks) {
			// Partial target evidence is a continuation point, not a bounded
			// closure. Keep the candidate frontier active so the model can
			// inspect another candidate or request a more discriminating view.
			return ""
		}
		return "the selected closure candidate already has target-level evidence; return needs_action when sufficient or blocked with the concrete action-preflight boundary now"
	}
	if len(calls) == 0 {
		return "closure candidate frontier requires a target-level ccb.observation_request"
	}
	for _, call := range calls {
		if !messageLoopIsCCBObservationRequestName(normalizedActionName(call, executorpkg.Result{})) {
			return "closure candidate frontier forbids catalog discovery until the candidate is resolved"
		}
		for _, viewID := range messageLoopStringList(call.Args["view_ids"]) {
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(viewID)), "track.") {
				return "closure candidate frontier requires only target-level track.* observations; project.* and mix.* cannot be retried now"
			}
		}
		target := messageLoopCCBTargetFromCall(call)
		if !strings.EqualFold(messageLoopText(target["kind"]), "track") || !allowedTracks[messageLoopText(target["id"])] {
			return "closure candidate frontier requires target_ref.kind=track and an id from the candidate track set"
		}
	}
	return ""
}

func messageLoopFreeStateCandidateTargetObserved(state *runState, allowedTracks map[string]bool) bool {
	if state == nil || state.recentObservation == nil {
		return false
	}
	observation := state.recentObservation
	if !messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) {
		return false
	}
	status := strings.ToLower(strings.TrimSpace(messageLoopText(observation.Summary["status"])))
	if status != "ready" && status != "partial" {
		return false
	}
	target := messageLoopMapValue(observation.Summary["target_ref"])
	return strings.EqualFold(messageLoopText(target["kind"]), "track") && allowedTracks[messageLoopText(target["id"])]
}

func messageLoopFreeStateCandidateTargetEvidencePartial(state *runState, allowedTracks map[string]bool) bool {
	if !messageLoopFreeStateCandidateTargetObserved(state, allowedTracks) {
		return false
	}
	observation := state.recentObservation
	if strings.EqualFold(strings.TrimSpace(messageLoopText(observation.Summary["status"])), "partial") {
		return true
	}
	for _, raw := range messageLoopMapValue(observation.Summary["views"]) {
		view := messageLoopMapValue(raw)
		if strings.EqualFold(strings.TrimSpace(messageLoopText(view["status"])), "partial") {
			return true
		}
	}
	return false
}

// A partial target observation is still a valid bounded hypothesis input. Once
// it is present in the durable observation ledger, repeatedly seeking another
// view can consume the closure discovery budget without increasing the
// decision quality. The model should hand off to needs_experiment instead.
func messageLoopFreeStatePartialTargetEvidenceAlreadyAvailable(state *runState, allowedTracks map[string]bool) bool {
	if state == nil {
		return false
	}
	ctx := messageLoopFreeStateContext(state)
	ledger := messageLoopMapValue(ctx["observation_ledger"])
	for _, raw := range messageLoopMapValue(ledger["available_views"]) {
		view := messageLoopMapValue(raw)
		target := messageLoopMapValue(view["target_ref"])
		if !strings.EqualFold(messageLoopText(target["kind"]), "track") || !allowedTracks[messageLoopText(target["id"])] {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(messageLoopText(view["status"])))
		if status == "partial" && (messageLoopText(view["observation_id"]) != "" || len(messageLoopStringList(view["evidence_refs"])) > 0) {
			return true
		}
	}
	return false
}

func messageLoopFreeStateNoCandidateIssue(state *runState) string {
	if state == nil || !strings.EqualFold(messageLoopTaskContractKind(state), "improvement") {
		return ""
	}
	closure := messageLoopMapValue(state.input.Context["minimal_audio_closure"])
	frontier := messageLoopMapValue(closure["hypothesis_frontier"])
	if len(messageLoopMapRows(frontier["candidates"])) == 0 {
		return ""
	}
	return "no_candidate_found is not valid while the bounded candidate frontier still contains unresolved candidates; return needs_experiment with one bounded proposal or capability_blocked with the concrete evidence boundary"
}

// messageLoopFreeStateQueueStillOpen consumes the diagnostic priority queue:
// no_candidate_found is only admissible once the queue has no open dimension
// left (or no queue is tracked at all).
func messageLoopFreeStateQueueStillOpen(state *runState) bool {
	if state == nil {
		return false
	}
	ctx := messageLoopFreeStateContext(state)
	raw, ok := ctx["priority_queue"]
	if !ok {
		if closure := messageLoopMapValue(state.input.Context["minimal_audio_closure"]); closure != nil {
			raw, ok = closure["priority_queue"]
		}
		if !ok {
			return false
		}
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return true
	}
	queue := audioclosure.PriorityQueue{}
	// Fail closed: a queue that is present but unparseable or invalid cannot
	// prove the diagnostic dimensions are exhausted.
	if json.Unmarshal(data, &queue) != nil || queue.SchemaVersion != audioclosure.PriorityQueueSchema || queue.Validate() != nil {
		return true
	}
	return queue.HasOpen()
}

// messageLoopFreeStatePriorityQueuePromptSummary projects the closure host's
// diagnostic priority queue into the compact ledger disclosure: which
// dimensions are still open, closed, or skipped. Disclosure of an existing
// record only — it upgrades no readiness and asserts no guarantee. A queue
// that is absent, unparseable, or invalid is not disclosed at all (nothing is
// invented on the disclosure path; the fail-closed gate above keeps guarding
// no_candidate_found separately).
func messageLoopFreeStatePriorityQueuePromptSummary(state *runState) map[string]any {
	if state == nil {
		return nil
	}
	ctx := messageLoopFreeStateContext(state)
	raw, ok := ctx["priority_queue"]
	if !ok {
		if closure := messageLoopMapValue(state.input.Context["minimal_audio_closure"]); closure != nil {
			raw, ok = closure["priority_queue"]
		}
		if !ok {
			return nil
		}
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	queue := audioclosure.PriorityQueue{}
	if json.Unmarshal(data, &queue) != nil || queue.SchemaVersion != audioclosure.PriorityQueueSchema || queue.Validate() != nil {
		return nil
	}
	summary := map[string]any{"schema_version": queue.SchemaVersion}
	open := make([]string, 0, len(queue.Entries))
	closed := make([]string, 0, len(queue.Entries))
	skipped := make([]string, 0, len(queue.Entries))
	for _, entry := range queue.Entries {
		switch entry.Status {
		case audioclosure.QueueOpen:
			open = append(open, string(entry.Dimension))
		case audioclosure.QueueClosed:
			closed = append(closed, string(entry.Dimension))
		case audioclosure.QueueSkipped:
			skipped = append(skipped, string(entry.Dimension))
		}
	}
	if len(open) > 0 {
		summary["open_dimensions"] = open
	}
	if len(closed) > 0 {
		summary["closed_dimensions"] = closed
	}
	if len(skipped) > 0 {
		summary["skipped_dimensions"] = skipped
	}
	return summary
}

// messageLoopFreeStateDiagnosticEvidenceWindowClosed bounds only the
// diagnostic-only experiment. A structure-only observation may be needed to
// discover visible track identities, but the first usable acoustic/project
// relationship view closes the observation window. The model still owns the
// finding and may conclude unresolved; the runtime supplies no diagnosis.
func messageLoopFreeStateDiagnosticEvidenceWindowClosed(state *runState) bool {
	if !messageLoopFreeStateDiagnosticOnly(state) || state == nil {
		return false
	}
	for _, record := range state.executed {
		name := firstNonEmpty(messageLoopText(record["tool"]), messageLoopText(record["command_name"]))
		if !messageLoopIsCCBObservationRequestName(name) || !messageLoopExecutionSucceeded(record) {
			continue
		}
		if messageLoopFreeStateBundleHasDiagnosticEvidence(messageLoopMapValue(messageLoopMapValue(record["result"])["bundle"])) {
			return true
		}
	}
	if observation := state.recentObservation; observation != nil && observation.Error == "" && !toolStatusFailed(observation.Status) &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) &&
		messageLoopFreeStateBundleHasDiagnosticEvidence(observation.Summary) {
		return true
	}
	ledger := messageLoopMapValue(messageLoopFreeStateContext(state)["observation_ledger"])
	for viewID, raw := range messageLoopMapValue(ledger["available_views"]) {
		if messageLoopFreeStateDiagnosticViewUsable(viewID, messageLoopMapValue(raw)) {
			return true
		}
	}
	return false
}

func messageLoopFreeStateBundleHasDiagnosticEvidence(bundle map[string]any) bool {
	if !messageLoopCCBObservationBundleUsable(bundle) {
		return false
	}
	for viewID, raw := range messageLoopMapValue(bundle["views"]) {
		if messageLoopFreeStateDiagnosticViewUsable(viewID, messageLoopMapValue(raw)) {
			return true
		}
	}
	return false
}

func messageLoopFreeStateDiagnosticViewUsable(viewID string, view map[string]any) bool {
	if strings.EqualFold(strings.TrimSpace(viewID), "project.structure") {
		return false
	}
	projectionStatus := strings.ToLower(strings.TrimSpace(firstMapText(view, "projection_status")))
	if projectionStatus == "unsupported_projection" || projectionStatus == "omitted" || projectionStatus == "deferred" {
		return false
	}
	switch strings.ToLower(firstMapText(view, "status")) {
	case "ready", "partial":
		return true
	default:
		return false
	}
}

func messageLoopFreeStateDiagnosticOnly(state *runState) bool {
	if state == nil {
		return false
	}
	ctx := messageLoopFreeStateContext(state)
	for _, key := range []string{"diagnostic_only", "free_state_diagnostic_only"} {
		if freeStateBool(ctx[key]) || freeStateBool(state.input.Context[key]) {
			return true
		}
	}
	return false
}

func messageLoopFreeStateDiagnosticIssue(state *runState, decision *FreeStateDecision) string {
	if decision == nil || decision.Diagnostic == nil {
		return "diagnostic-only free-state terminal decisions require free_state_diagnostic.v1"
	}
	if err := decision.Diagnostic.Validate(); err != nil {
		return "invalid free_state diagnostic: " + err.Error()
	}
	known := messageLoopFreeStateKnownDiagnosticRefs(state)
	for _, finding := range decision.Diagnostic.Findings {
		for _, ref := range finding.EvidenceRefs {
			ref = strings.TrimSpace(ref)
			if ref == "" || !known[ref] {
				return "diagnostic evidence_refs must reference an observation or evidence returned in the current free-state loop"
			}
		}
	}
	return ""
}

func messageLoopFreeStateKnownDiagnosticRefs(state *runState) map[string]bool {
	known := map[string]bool{}
	if state == nil {
		return known
	}
	add := func(value any) {
		if text := strings.TrimSpace(fmt.Sprint(value)); text != "" && text != "<nil>" {
			known[text] = true
		}
	}
	addObservation := func(summary map[string]any) {
		if len(summary) == 0 {
			return
		}
		add(summary["observation_id"])
		for _, ref := range messageLoopStringList(summary["evidence_refs"]) {
			add(ref)
		}
	}
	if state.recentObservation != nil && !toolStatusFailed(state.recentObservation.Status) {
		if messageLoopFreeStateObservationStatusUsable(state.recentObservation.Summary) {
			addObservation(state.recentObservation.Summary)
		}
	}
	ctx := messageLoopFreeStateContext(state)
	ledger := messageLoopMapValue(ctx["observation_ledger"])
	for _, row := range messageLoopMapValue(ledger["available_views"]) {
		view := messageLoopMapValue(row)
		if messageLoopFreeStateObservationStatusUsable(view) {
			addObservation(view)
		}
	}
	for _, row := range messageLoopMapRows(ledger["receipts"]) {
		if messageLoopFreeStateObservationStatusUsable(row) {
			addObservation(row)
		}
	}
	return known
}

func messageLoopFreeStateObservationStatusUsable(value map[string]any) bool {
	if len(value) == 0 {
		return false
	}
	for _, key := range []string{"status", "bundle_status"} {
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(value[key]))) {
		case "ready", "partial":
			return true
		}
	}
	return false
}

func messageLoopFreeStateRejectedViewSetIssue(state *runState, requested []string, target map[string]any) string {
	want := messageLoopFreeStateRequestFingerprint(requested, target)
	if want == "" {
		return ""
	}
	if state != nil && state.recentObservation != nil &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(state.recentObservation.Tool, state.recentObservation.CommandName)) &&
		strings.EqualFold(firstMapText(state.recentObservation.Summary, "status", "bundle_status"), "rejected") &&
		messageLoopFreeStateRequestFingerprint(messageLoopStringList(state.recentObservation.Summary["requested_views"]), messageLoopMapValue(state.recentObservation.Summary["target_ref"])) == want {
		return "the requested CCB view set was rejected; choose a different catalog view set or return blocked instead of retrying the same rejected/deferred views"
	}
	ctx := messageLoopFreeStateContext(state)
	for _, row := range messageLoopMapRows(ctx["rejected_observation_requests"]) {
		if messageLoopFreeStateRequestFingerprint(messageLoopStringList(row["requested_views"]), messageLoopMapValue(row["target_ref"])) == want {
			return "the requested CCB view set was already rejected; choose a different catalog view set or return blocked instead of retrying the same rejected/deferred views"
		}
	}
	ledger := messageLoopMapValue(ctx["observation_ledger"])
	for _, row := range messageLoopMapRows(ledger["rejected_view_sets"]) {
		if messageLoopFreeStateRequestFingerprint(messageLoopStringList(row["requested_views"]), messageLoopMapValue(row["target_ref"])) == want {
			return "the requested CCB view set was already rejected; choose a different catalog view set or return blocked instead of retrying the same rejected/deferred views"
		}
	}
	return messageLoopFreeStateUnavailableViewSetIssue(state, want)
}

// freeStateUnavailableViewSetRetryRule cites the prompt skeleton rule the
// mechanical guard enforces (ccb_model_prompt.go): the model-visible prompt
// already carries this text; the guard only lifts it from self-restraint to
// machine enforcement.
const freeStateUnavailableViewSetRetryRule = `If a CCB observation returns rejected, unavailable, or deferred evidence for a requested view set, do not retry the same view set`

// messageLoopFreeStateUnavailableViewSetIssue is the M3-LOOP-UNAVAILABLE-
// VIEW-GUARD-1 mechanical guard: the second request of the exact same view
// set + target that already returned unavailable evidence (no usable view,
// e.g. "insufficient" with processor.* omission reasons) is denied before
// execution. Different view set or target has a different fingerprint and
// passes; a strictly newer project revision re-opens the set; the denial is
// returned pre-execution so no observation round is consumed (a denial is
// not an observation).
func messageLoopFreeStateUnavailableViewSetIssue(state *runState, want string) string {
	if want == "" {
		return ""
	}
	if state != nil && state.recentObservation != nil &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(state.recentObservation.Tool, state.recentObservation.CommandName)) &&
		freeStateObservationViewSetUnavailable(state.recentObservation) &&
		messageLoopFreeStateRequestFingerprint(messageLoopStringList(state.recentObservation.Summary["requested_views"]), messageLoopMapValue(state.recentObservation.Summary["target_ref"])) == want &&
		!freeStateUnavailableRetryRevisionAdmitted(state, map[string]any{
			"project_revision": firstNonEmpty(firstMapText(state.recentObservation.Summary, "project_revision"), firstMapText(messageLoopMapValue(state.recentObservation.Summary["project_binding"]), "project_revision")),
		}) {
		return freeStateUnavailableRetryIssue(state, messageLoopStringList(state.recentObservation.Summary["requested_views"]))
	}
	ctx := messageLoopFreeStateContext(state)
	rows := append(messageLoopMapRows(ctx["unavailable_observation_requests"]),
		messageLoopMapRows(messageLoopMapValue(ctx["observation_ledger"])["unavailable_view_sets"])...)
	for _, row := range rows {
		if messageLoopFreeStateRequestFingerprint(messageLoopStringList(row["requested_views"]), messageLoopMapValue(row["target_ref"])) != want {
			continue
		}
		if freeStateUnavailableRetryRevisionAdmitted(state, row) {
			return ""
		}
		return freeStateUnavailableRetryIssue(state, messageLoopStringList(row["requested_views"]))
	}
	return ""
}

// freeStateUnavailableRetryIssue is the machine-readable denial the loop
// returns to the model for a same-fingerprint retry. Stable tokens
// (view_set_retry_denied / retry_policy / observation_round_consumed) are
// needles for the route smoke payload measurement. When the denied set cites
// a processor.* view the denial also carries the redirect disclosure (with
// the in-hand marker when the loop already holds an automation parameter
// surface), so enforcement and disclosure reach the model in one receipt.
func freeStateUnavailableRetryIssue(state *runState, requested []string) string {
	issue := "view_set_retry_denied: this exact CCB view set and target already returned unavailable evidence in this reasoning loop (status=unavailable; retry_policy=do_not_retry; rule=\"" + freeStateUnavailableViewSetRetryRule + "\"; observation_round_consumed=false) — request a different catalog view set or target, or proceed on the automation surface (plugin.get_parameters / automation.get_curve)"
	for _, viewID := range messageLoopNormalizedViewIDs(requested) {
		if strings.HasPrefix(viewID, "processor.") {
			issue += "; redirect: " + freeStateCCBProcessorRedirectBaseNote
			// M3-AUTOMATION-SURFACE-PIN-1: the in-hand citation reads the pinned
			// automation_surfaces ledger (= the model's visible face) instead of the
			// executed-tail scan, and cites the concrete plugin_id/param ranges so
			// the receipt itself carries the attribution the 240 forensics found
			// missing. The base note above stays byte-stable (needle red line).
			if reference := freeStateAutomationSurfaceLedgerReference(state); reference != "" {
				issue += "; " + reference
			}
			break
		}
	}
	return issue
}

// freeStateUnavailableRetryRevisionAdmitted reports whether the current
// context carries a strictly newer project revision than the row's verdict,
// which re-opens the exact view set (exact_view_set semantics: revision
// advance passes; equal/older/unorderable stays denied — nothing changed).
func freeStateUnavailableRetryRevisionAdmitted(state *runState, row map[string]any) bool {
	if state == nil {
		return false
	}
	ctx := messageLoopFreeStateContext(state)
	currentRevision := firstNonEmpty(
		firstMapText(ctx, "project_revision"),
		firstMapText(state.input.Context, "project_revision"),
		firstMapText(messageLoopMapValue(state.input.Context["minimal_audio_closure"]), "project_revision"),
	)
	return freeStateRevisionStrictlyNewer(currentRevision, firstMapText(row, "project_revision"))
}

func messageLoopFreeStateAlreadyObservedIssue(state *runState, requested []string, target map[string]any, metadata ...map[string]any) string {
	want := messageLoopFreeStateRequestFingerprint(requested, target)
	if want == "" || state == nil {
		return ""
	}
	if freeStateReObservationAdmitted(state, want, requested, metadata...) {
		return ""
	}
	if observation := state.recentObservation; observation != nil &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) &&
		messageLoopFreeStateObservationStatusUsable(observation.Summary) &&
		messageLoopFreeStateRequestFingerprint(messageLoopStringList(observation.Summary["requested_views"]), messageLoopMapValue(observation.Summary["target_ref"])) == want {
		return "the requested CCB view set and target already returned usable evidence; choose a different cataloged view or target instead of repeating it"
	}
	ctx := messageLoopFreeStateContext(state)
	ledger := messageLoopMapValue(ctx["observation_ledger"])
	if allProjectScopedCCBViews(requested) {
		available := messageLoopMapValue(ledger["available_views"])
		allAvailable := true
		for _, viewID := range requested {
			if len(messageLoopMapValue(available[strings.TrimSpace(viewID)])) == 0 {
				allAvailable = false
				break
			}
		}
		if allAvailable {
			return "the requested project-level CCB view set already returned usable evidence; choose a different cataloged view or target instead of repeating it"
		}
	}
	for _, row := range messageLoopMapRows(ledger["receipts"]) {
		if !messageLoopFreeStateObservationStatusUsable(row) {
			continue
		}
		if messageLoopFreeStateRequestFingerprint(messageLoopStringList(row["requested_views"]), messageLoopMapValue(row["target_ref"])) == want {
			return "the requested CCB view set and target already returned usable evidence; choose a different cataloged view or target instead of repeating it"
		}
		// Project-level views are scoped to the whole project. Treat an omitted
		// target and an explicit current-project target as the same observation;
		// otherwise a continuation can evade the duplicate-view guard by changing
		// only the redundant target encoding.
		priorViews := messageLoopStringList(row["requested_views"])
		if sameStringSet(priorViews, requested) && allProjectScopedCCBViews(requested) {
			return "the requested project-level CCB view set already returned usable evidence; choose a different cataloged view or target instead of repeating it"
		}
	}
	// Track-scoped views are covered per view, not per request set: the ledger
	// keys every per-track row as track:<id>::<view>, and coverage-closure
	// bookings legitimately bundle several views into one request. When every
	// requested view already returned usable evidence for the exact requested
	// track, the request is a repeat even though no prior request carried the
	// same single-view fingerprint. Without this branch a continuation could
	// spend its slice re-observing evidence the loop already holds.
	kind, trackID := messageLoopCCBTargetIdentity(target)
	if strings.EqualFold(kind, "track") && trackID != "" && allTrackScopedCCBViews(requested) {
		available := messageLoopMapValue(ledger["available_views"])
		allAvailable := true
		for _, viewID := range requested {
			if len(messageLoopMapValue(available["track:"+trackID+"::"+strings.TrimSpace(viewID)])) == 0 {
				allAvailable = false
				break
			}
		}
		if allAvailable {
			if freeStateBool(ctx["requires_post_action_observation"]) {
				// Post-action settlement structurally requires a fresh
				// observation in this reasoning cycle (the settle, blocked,
				// needs_action and satisfied gates all refuse without one), so
				// "decide from the recorded evidence" is not a reachable exit
				// in this phase. Teach only the two exits the gate can actually
				// admit: re-request the recorded view set in an
				// admission-covered shape (full set or narrowed subset, on a
				// revision newer than the recorded receipt), or change the
				// view/target (FIX-POSTACTION-GATE-FEEDBACK-1).
				return "the requested per-track CCB views already returned usable evidence for this track; post-action settlement still requires a fresh observation in this reasoning cycle, so re-request the recorded view set on the applied target (the full set or a narrowed subset, admitted once the project revision is newer than the recorded receipt) or request a different cataloged view or target"
			}
			return "the requested per-track CCB views already returned usable evidence for this track; decide from the recorded evidence or request a different cataloged view or target instead of repeating it"
		}
	}
	return ""
}

func allTrackScopedCCBViews(viewIDs []string) bool {
	if len(viewIDs) == 0 {
		return false
	}
	for _, viewID := range viewIDs {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(viewID)), "track.") {
			return false
		}
	}
	return true
}

func allProjectScopedCCBViews(viewIDs []string) bool {
	if len(viewIDs) == 0 {
		return false
	}
	for _, viewID := range viewIDs {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(viewID)), "project.") &&
			!strings.HasPrefix(strings.ToLower(strings.TrimSpace(viewID)), "mix.") {
			return false
		}
	}
	return true
}

func sameStringSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[string]bool, len(left))
	for _, value := range left {
		seen[strings.TrimSpace(value)] = true
	}
	for _, value := range right {
		if !seen[strings.TrimSpace(value)] {
			return false
		}
	}
	return true
}

func messageLoopFreeStateRequestFingerprint(values []string, target map[string]any) string {
	viewFingerprint := messageLoopFreeStateViewFingerprint(values)
	if viewFingerprint == "" {
		return ""
	}
	kind, id := messageLoopCCBTargetIdentity(target)
	if kind == "" && id == "" {
		return viewFingerprint
	}
	digest := sha256.Sum256([]byte(viewFingerprint + "\x1f" + kind + "\x1f" + id))
	return "ccb_request:" + hex.EncodeToString(digest[:8])
}

func messageLoopCCBTargetIdentity(target map[string]any) (string, string) {
	kind := strings.ToLower(strings.TrimSpace(firstMapText(target, "kind", "target_kind")))
	id := strings.TrimSpace(firstMapText(target, "id", "target_id", "track_id", "clip_id"))
	return kind, id
}

func messageLoopCCBTargetFromCall(call planner.ToolCall) map[string]any {
	if target := messageLoopMapValue(call.Args["target_ref"]); len(target) > 0 {
		return compactSelectedKeys(target, []string{"kind", "id", "label", "track_id"})
	}
	kind := firstMapText(call.Args, "target_kind")
	id := firstMapText(call.Args, "target_id", "track_id", "clip_id")
	if kind == "" && id == "" {
		return nil
	}
	return compactSelectedKeys(map[string]any{
		"kind": kind, "id": id, "label": firstMapText(call.Args, "target_label"),
	}, []string{"kind", "id", "label"})
}

func messageLoopFreeStateTrackTargetIssue(state *runState, call planner.ToolCall) string {
	// Legacy/unit free-state callers may intentionally exercise an unbound
	// observation request. The stricter target contract applies to the real
	// open-semantic entry, where project-wide track evidence must be auditable.
	route, verified := messageLoopSemanticEntryRoute(state)
	if !verified || route != "open_semantic" {
		return ""
	}
	hasTrackView := false
	for _, viewID := range messageLoopStringList(call.Args["view_ids"]) {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(viewID)), "track.") {
			hasTrackView = true
			break
		}
	}
	if !hasTrackView {
		return ""
	}
	kind, id := messageLoopCCBTargetIdentity(messageLoopCCBTargetFromCall(call))
	if kind == "track" && id != "" {
		return ""
	}
	// A pre-bound single-track task remains compatible with the existing
	// deterministic binding path. Project-wide free-state inspection has no
	// such authority and must receive a model-selected visible track target.
	loopTarget := messageLoopMapValue(messageLoopFreeStateContext(state)["target_ref"])
	boundKind, boundID := messageLoopCCBTargetIdentity(loopTarget)
	if state != nil && firstMapText(state.input.Context, "selected_track_id", "selected_plugin_track_id") != "" {
		return ""
	}
	if boundKind == "track" && boundID != "" {
		return ""
	}
	return "track.* observation views require args.target_ref with kind=track and an exact model-visible track id; request project structure first if track identities are not yet visible"
}

// freeStateFrequencyFloorViews are the catalog views whose facts expose
// frequency-domain relationships. The DIAG1 failure chain spent its whole
// observation budget on zero frequency views and ended in no_candidate_found.
var freeStateFrequencyFloorViews = []string{"mix.frequency_relationship", "track.timbre_frequency"}

// messageLoopFreeStateDiagnosticFrequencyFloorIssue is the DIAG2 guardrail:
// within an fs4 diagnostic round, the first executed observation set must
// include at least one frequency-domain view. It is a floor, not a sequence:
// which frequency view to add and every other view choice stay with the model,
// and once one usable observation has returned the floor no longer applies.
func messageLoopFreeStateDiagnosticFrequencyFloorIssue(state *runState, calls []planner.ToolCall) string {
	if state == nil || len(calls) == 0 {
		return ""
	}
	phaseText := messageLoopFreeStateHostPhase(state)
	if phaseText == "" {
		phaseText = strings.TrimSpace(messageLoopText(messageLoopMapValue(state.input.Context["minimal_audio_closure"])["phase"]))
	}
	phase, ok := audioclosure.ParsePhase(phaseText)
	if !ok || phase != audioclosure.PhaseFS4DiagnosticRound {
		return ""
	}
	if messageLoopFreeStateHasUsableObservationRequest(state) {
		return ""
	}
	for _, call := range calls {
		views, issue := messageLoopFreeStateNormalizedCallViewSet(call.Args["view_ids"])
		if issue != "" {
			continue
		}
		for viewID := range views {
			for _, floorView := range freeStateFrequencyFloorViews {
				if strings.TrimSpace(viewID) == floorView {
					return ""
				}
			}
		}
	}
	return "the first diagnostic observation set must include a frequency-domain view (mix.frequency_relationship or track.timbre_frequency); add one of them to this request and keep your own choices for the remaining views"
}

// messageLoopFreeStateHasUsableObservationRequest reports whether a usable
// ccb.observation_request already returned in this loop, i.e. whether the
// first observation set has already happened.
func messageLoopFreeStateHasUsableObservationRequest(state *runState) bool {
	ctx := messageLoopFreeStateContext(state)
	ledger := messageLoopMapValue(ctx["observation_ledger"])
	if len(messageLoopMapValue(ledger["available_views"])) > 0 {
		return true
	}
	for _, row := range messageLoopMapRows(ledger["receipts"]) {
		if messageLoopFreeStateObservationStatusUsable(row) {
			return true
		}
	}
	if observation := state.recentObservation; observation != nil &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) &&
		messageLoopFreeStateObservationStatusUsable(observation.Summary) {
		return true
	}
	return false
}

func messageLoopFreeStateViewFingerprint(values []string) string {
	values = messageLoopNormalizedViewIDs(values)
	if len(values) == 0 {
		return ""
	}
	digest := sha256.Sum256([]byte(strings.Join(values, "\x1f")))
	return "ccb_views:" + hex.EncodeToString(digest[:8])
}

func messageLoopNormalizedViewIDs(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

// recordFreeStateCCBObservation updates the compact ledger immediately after
// each CCB execution. This makes a rejection visible to the next model turn in
// the same Runner invocation instead of waiting for the HTTP result boundary.
func recordFreeStateCCBObservation(state *runState, observation *RecentObservation) {
	if state == nil || observation == nil || !messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) {
		return
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	if len(loop) == 0 {
		return
	}
	ledger := messageLoopMapValue(loop["observation_ledger"])
	if len(ledger) == 0 {
		ledger = map[string]any{"schema_version": freeStateObservationLedgerSchema}
	}
	mergeFreeStateObservationLedger(ledger, observation, state.turnsUsed)
	loop["observation_ledger"] = ledger
	if rejected := freeStateRejectedLedgerEntry(observation); len(rejected) > 0 {
		rows := messageLoopMapRows(loop["rejected_observation_requests"])
		if !freeStateLedgerRowRecorded(rows, firstMapText(rejected, "fingerprint"), "fingerprint") {
			rows = append(rows, rejected)
		}
		loop["rejected_observation_requests"] = rows
	}
	if unavailable := freeStateUnavailableLedgerEntry(observation); len(unavailable) > 0 {
		rows := messageLoopMapRows(loop["unavailable_observation_requests"])
		if !freeStateLedgerRowRecorded(rows, firstMapText(unavailable, "fingerprint"), "fingerprint") {
			rows = append(rows, unavailable)
		}
		loop["unavailable_observation_requests"] = rows
	}
	state.input.Context["free_state_reasoning_loop"] = loop
}

// freeStateAutomationSurfaceLedgerLimit bounds the automation_surfaces ledger
// rows. The route fixture exercises one built-in surface per track; eight rows
// cover the multi-track case while keeping the per-turn ledger JSON bounded
// (same FIFO-eviction contract as the observation ledger rows).
const freeStateAutomationSurfaceLedgerLimit = 8

// recordFreeStateAutomationSurface pins a successful plugin.get_parameters
// receipt into the free-state loop's durable automation_surfaces ledger
// (M3-AUTOMATION-SURFACE-PIN-1). The 240 forensics showed the model reading
// the parameter surface correctly and then losing it: recent_observation is a
// single slot that later observations evict, so by the final decision rounds
// the model's visible context no longer carried the plugin identity or the
// parameter ranges and its "missing identifier/range" claim was literally
// true. The ledger row rides the same always-injected free-state loop context
// as the 240 unavailable_view_sets guard memory, so a pinned surface never
// falls out of the model's visible face. Dual write follows the 240 pattern:
// the loop-level rows (prompt ledger JSON + presence checks) and the
// observation_ledger mirror survive together.
func recordFreeStateAutomationSurface(state *runState, observation *RecentObservation) {
	if state == nil {
		return
	}
	row := freeStateAutomationSurfaceLedgerRow(observation)
	if len(row) == 0 {
		return
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	if len(loop) == 0 {
		return
	}
	row["round"] = state.turnsUsed
	row["project_revision"] = freeStateAutomationSurfaceProjectRevision(state)
	rows := freeStateExpireAutomationSurfaceRows(messageLoopMapRows(loop["automation_surfaces"]), firstMapText(row, "project_revision"))
	rows = mergeFreeStateAutomationSurfaceRow(rows, row)
	if len(rows) > freeStateAutomationSurfaceLedgerLimit {
		rows = rows[len(rows)-freeStateAutomationSurfaceLedgerLimit:]
	}
	loop["automation_surfaces"] = rows
	ledger := messageLoopMapValue(loop["observation_ledger"])
	if len(ledger) == 0 {
		ledger = map[string]any{"schema_version": freeStateObservationLedgerSchema}
	}
	ledger["automation_surfaces"] = cloneBoundedMapRows(rows, freeStateAutomationSurfaceLedgerLimit)
	loop["observation_ledger"] = ledger
	state.input.Context["free_state_reasoning_loop"] = loop
}

// freeStateAutomationSurfaceLedgerRow projects a successful automation read
// receipt onto the pinned ledger row. Only a plugin.get_parameters success
// with a kernel-confirmed plugin_id and non-empty parameter rows pins; reads
// without identity attribution would re-create the 240 defect (the model may
// not trust an id it supplied itself under the no-fabrication rule).
func freeStateAutomationSurfaceLedgerRow(observation *RecentObservation) map[string]any {
	if observation == nil || len(observation.Summary) == 0 ||
		!messageLoopIsFreeStateAutomationReadName(firstNonEmpty(observation.Tool, observation.CommandName)) ||
		strings.ToLower(strings.TrimSpace(observation.Status)) != "ok" {
		return nil
	}
	pluginID := firstMapText(observation.Summary, "plugin_id")
	trackID := firstMapText(observation.Summary, "track_id")
	if pluginID == "" || trackID == "" {
		return nil
	}
	surfaceRows := messageLoopMapRows(observation.Summary["automation_param_surface"])
	if len(surfaceRows) == 0 {
		return nil
	}
	params := make([]map[string]any, 0, len(surfaceRows))
	for _, surfaceRow := range surfaceRows {
		paramID := firstMapText(surfaceRow, "param_id")
		if paramID == "" {
			continue
		}
		param := map[string]any{"param_id": paramID}
		if label := firstMapText(surfaceRow, "label"); label != "" {
			param["label"] = label
		}
		if _, ok := surfaceRow["min"]; ok {
			param["min"] = surfaceRow["min"]
		}
		if _, ok := surfaceRow["max"]; ok {
			param["max"] = surfaceRow["max"]
		}
		// M3-CURRENT-VALUE-DISCLOSE-1: the pinned row carries the current value
		// with the same lifetime as its range (read-time present, decision-time
		// present; the in-place fingerprint refresh already covers a value
		// changed by a later mutation — a re-read replaces the row). Add-only
		// key carry, same presence semantics as min/max: an absent kernel key
		// stays absent, a zero numeric value is a real value.
		if _, ok := surfaceRow["value"]; ok {
			param["value"] = surfaceRow["value"]
		}
		if _, ok := surfaceRow["value_text"]; ok {
			param["value_text"] = surfaceRow["value_text"]
		}
		params = append(params, param)
	}
	if len(params) == 0 {
		return nil
	}
	row := map[string]any{
		"plugin_id": pluginID,
		"track_id":  trackID,
		"params":    params,
	}
	if pluginName := firstMapText(observation.Summary, "plugin_name"); pluginName != "" {
		row["plugin_name"] = pluginName
	}
	return row
}

// mergeFreeStateAutomationSurfaceRow refreshes the row already pinned for the
// same track_id+plugin_id fingerprint in place (the parameter surface may have
// changed) or appends it. Fingerprint dedupe keeps one row per plugin per
// track, matching the card's pin contract.
func mergeFreeStateAutomationSurfaceRow(rows []map[string]any, row map[string]any) []map[string]any {
	pluginID := firstMapText(row, "plugin_id")
	trackID := firstMapText(row, "track_id")
	for index, existing := range rows {
		if firstMapText(existing, "plugin_id") == pluginID && firstMapText(existing, "track_id") == trackID {
			rows[index] = row
			return rows
		}
	}
	return append(rows, row)
}

// freeStateExpireAutomationSurfaceRows drops rows whose project revision is
// strictly older than the current one (freeStateRevisionStrictlyNewer — the
// same 240 semantics that re-opens a denied view set). A pinned surface is
// only valid for the revision it was read at; after any project mutation the
// model must re-read rather than write points against a stale range. Equal or
// unorderable revisions keep the row (an equal revision re-read is idempotent;
// an unorderable revision stays fail-closed to pin).
func freeStateExpireAutomationSurfaceRows(rows []map[string]any, currentRevision string) []map[string]any {
	if currentRevision == "" {
		return rows
	}
	kept := rows[:0]
	for _, row := range rows {
		if freeStateRevisionStrictlyNewer(currentRevision, firstMapText(row, "project_revision")) {
			continue
		}
		kept = append(kept, row)
	}
	return kept
}

// freeStateAutomationSurfaceProjectRevision reads the loop's current project
// revision from the same source family the 240 retry guard admits on
// (project_binding, the free-state project change receipt, the context-level
// revision, then the closure binding), so pin expiry and guard re-open never
// disagree about which revision the loop is at.
func freeStateAutomationSurfaceProjectRevision(state *runState) string {
	if state == nil {
		return ""
	}
	ctx := state.input.Context
	return firstNonEmpty(
		firstMapText(messageLoopMapValue(ctx["project_binding"]), "project_revision"),
		firstMapText(messageLoopMapValue(messageLoopMapValue(ctx["free_state_project_change"])["to_project"]), "project_revision"),
		firstMapText(messageLoopMapValue(ctx["latest_project_change"]), "project_revision"),
		firstMapText(ctx, "project_revision"),
		firstMapText(messageLoopMapValue(ctx["minimal_audio_closure"]), "project_revision"),
	)
}

// freeStateAutomationSurfaceRowsForState returns the pinned rows that are
// still valid at the loop's current revision (expiry is re-checked at read
// time so a guard built between two records never cites a stale row).
func freeStateAutomationSurfaceRowsForState(state *runState) []map[string]any {
	if state == nil {
		return nil
	}
	loop := messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])
	rows := messageLoopMapRows(loop["automation_surfaces"])
	if len(rows) == 0 {
		return nil
	}
	return freeStateExpireAutomationSurfaceRows(rows, freeStateAutomationSurfaceProjectRevision(state))
}

// discloseCCBProcessorRedirectInBundle attaches the closed-template mechanism
// note to a CCB receipt whose omission_reasons cite a requested processor.*
// view as unavailable (guardrun2 forensics: the model routes around the
// pure-unavailable shape by requesting mixed sets — usable views plus the
// processor view — so the note must fire on the per-view citation, not only on
// a fully-unavailable bundle). processor.* projections do not cover built-in
// track-level plugins, and their authoritative parameter surface is the
// automation face (plugin.get_parameters). The hook runs at the raw-bundle
// layer (recentObservationForTool) so the note rides every model-visible face
// of the receipt — the trace the context runtime model projection reads, the
// executed record's ccb_observation_summary, and the recent observation clone.
// Ledger rows filter the note back out (rawCCBDeliveryReasons); the mechanical
// retry guard stays scoped to fully-unavailable exact sets (its red line is
// unchanged — disclosure is additive, enforcement is not widened). 237's
// residual: the model kept re-requesting processor views because nothing told
// it where the authoritative parameter face actually lives
// (M3-LOOP-UNAVAILABLE-VIEW-GUARD-1 goal 2; carries 237's "secondary fact").
func discloseCCBProcessorRedirectInBundle(bundle map[string]any) {
	if len(bundle) == 0 {
		return
	}
	reasons := messageLoopStringList(freeStateObservationDeliveryReasons(bundle))
	if len(reasons) == 0 {
		return
	}
	var processorViews []string
	for _, viewID := range messageLoopNormalizedViewIDs(messageLoopStringList(bundle["requested_views"])) {
		if strings.HasPrefix(viewID, "processor.") {
			processorViews = append(processorViews, viewID)
		}
	}
	if len(processorViews) == 0 {
		return
	}
	// The bundle emits per-omitted-view reasons in the "<view_id>: ..." shape.
	// Only a projection-coverage unavailability cites the redirect — the
	// omissions map marking the processor view unavailable, or a "source
	// evidence is ..." reason. A disclosure-budget trim ("omitted by
	// disclosure budget") is a different condition and stays untouched.
	omissions := messageLoopMapValue(bundle["omissions"])
	cited := false
	for _, viewID := range processorViews {
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(omissions[viewID]))) {
		case "unavailable", "unsupported_projection", "missing", "deferred":
			cited = true
		}
		for _, reason := range reasons {
			if (strings.HasPrefix(reason, viewID+":") || strings.HasPrefix(reason, viewID+" ")) && strings.Contains(reason, "source evidence is") {
				cited = true
			}
		}
	}
	if !cited {
		return
	}
	for _, reason := range reasons {
		if strings.HasPrefix(reason, "processor.* CCB projections") {
			return // idempotent: the note is already on the receipt
		}
	}
	bundle["omission_reasons"] = append(reasons, freeStateCCBProcessorRedirectBaseNote)
}

// freeStateCCBProcessorRedirectBaseNote is the closed template for the
// mechanism disclosure on unavailable processor.* receipts. It must stay
// verbatim-stable: the route smoke needles on its lead token.
const freeStateCCBProcessorRedirectBaseNote = "processor.* CCB projections do not cover built-in track-level plugins; the authoritative parameter surface for a built-in track plugin is the automation face: call plugin.get_parameters (parameter rows param_id/label/min/max/default) — if a parameter surface already appears in this conversation's recent observations, use it directly instead of re-requesting processor.* CCB views"

// freeStateAutomationParamSurfacePresent reports whether a pinned automation
// parameter surface row is currently valid in the loop's automation_surfaces
// ledger. M3-AUTOMATION-SURFACE-PIN-1: the 240 executed-tail scan judged
// "in hand" from a face the model does not see — recent_observation is a
// single slot and later observations evict the surface, so the note's in-hand
// claim could contradict the model's actual visible context. The pinned ledger
// rides the always-injected loop context, so reading presence from it keeps
// the disclosure and the model's visible face consistent.
func freeStateAutomationParamSurfacePresent(state *runState) bool {
	return len(freeStateAutomationSurfaceRowsForState(state)) > 0
}

// freeStateAutomationSurfaceLedgerReference renders the closed-template
// citation of the pinned surfaces for the denial receipt. Stable lead token
// ("automation_surfaces in hand:") is a route-smoke needle; the base redirect
// note is never touched by this string (it is appended separately).
func freeStateAutomationSurfaceLedgerReference(state *runState) string {
	rows := freeStateAutomationSurfaceRowsForState(state)
	if len(rows) == 0 {
		return ""
	}
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		pluginID := firstMapText(row, "plugin_id")
		trackID := firstMapText(row, "track_id")
		params := make([]string, 0, 8)
		for _, param := range messageLoopMapRows(row["params"]) {
			paramID := firstMapText(param, "param_id")
			if paramID == "" {
				continue
			}
			params = append(params, fmt.Sprintf("%s[%v..%v]", paramID, param["min"], param["max"]))
			if len(params) >= 8 {
				break
			}
		}
		entry := "plugin_id=" + pluginID + " track_id=" + trackID
		if pluginName := firstMapText(row, "plugin_name"); pluginName != "" {
			entry += " (" + pluginName + ")"
		}
		if revision := firstMapText(row, "project_revision"); revision != "" {
			entry += " project_revision=" + revision
		}
		if len(params) > 0 {
			entry += " params=" + strings.Join(params, ",")
		}
		parts = append(parts, entry)
	}
	return "automation_surfaces in hand: " + strings.Join(parts, "; ") + " — use these pinned rows for automation.set_points"
}

// syncFreeStateRuntimeAfterObservation keeps the in-flight MessageLoop
// snapshot coherent with a CCB result.  The chat controller remains the
// authoritative closure owner and persists the same observation at the HTTP
// boundary; this projection only prevents the next final-gate evaluation in
// this Runner invocation from combining a new ledger with an old closure
// revision/phase.
func syncFreeStateRuntimeAfterObservation(state *runState, observation *RecentObservation) {
	if state == nil || observation == nil || !messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) ||
		!messageLoopFreeStateObservationStatusUsable(observation.Summary) {
		return
	}
	ctx := state.input.Context
	if len(ctx) == 0 {
		return
	}
	closure := messageLoopMapValue(ctx["minimal_audio_closure"])
	if len(closure) == 0 {
		return
	}
	obsRevision := firstNonEmpty(firstMapText(observation.Summary, "project_revision"), firstMapText(messageLoopMapValue(observation.Summary["project_binding"]), "project_revision"))
	if obsRevision != "" {
		// Only a project-bound observation may refresh the closure binding.
		obsUUID := firstMapText(messageLoopMapValue(observation.Summary["project_binding"]), "project_uuid")
		closureUUID := firstMapText(closure, "project_uuid")
		if obsUUID == "" || closureUUID == "" || strings.EqualFold(obsUUID, closureUUID) {
			closure["project_revision"] = obsRevision
			if contract := messageLoopMapValue(ctx["task_contract"]); len(contract) > 0 {
				contract["project_revision"] = obsRevision
			}
			if assessment := messageLoopMapValue(ctx["free_state_capacity_assessment"]); len(assessment) > 0 {
				assessment["project_revision"] = obsRevision
			}
			if binding := messageLoopMapValue(ctx["project_binding"]); len(binding) > 0 {
				binding["project_revision"] = obsRevision
			}
		}
	}
	// A target-level usable observation closes the candidate-confirmation
	// boundary.  Project-wide scans alone must not advance the host phase.
	if gateG6(state) || freeStateObservationClosesTarget(state, observation) {
		phaseText := firstNonEmpty(firstMapText(ctx, "free_state_phase"), firstMapText(closure, "phase"))
		if phase, ok := audioclosure.ParsePhase(phaseText); ok &&
			(phase == audioclosure.PhaseFS4DiagnosticRound || phase == audioclosure.PhaseFS5CandidateFrontier) {
			ctx["free_state_phase"] = string(audioclosure.PhaseFS6TargetConfirmed)
			closure["phase"] = string(audioclosure.PhaseFS6TargetConfirmed)
			loop := messageLoopMapValue(ctx["free_state_reasoning_loop"])
			if len(loop) > 0 {
				loop["current_phase"] = string(audioclosure.PhaseFS6TargetConfirmed)
				loop["phase"] = string(audioclosure.PhaseFS6TargetConfirmed)
				ctx["free_state_reasoning_loop"] = loop
			}
		}
	}
}

func freeStateObservationClosesTarget(state *runState, observation *RecentObservation) bool {
	if state == nil || observation == nil {
		return false
	}
	target := messageLoopMapValue(observation.Summary["target_ref"])
	kind, id := messageLoopCCBTargetIdentity(target)
	if kind != "track" || id == "" {
		return false
	}
	closure := messageLoopMapValue(state.input.Context["minimal_audio_closure"])
	frontier := messageLoopMapValue(closure["hypothesis_frontier"])
	selected := strings.TrimSpace(messageLoopText(frontier["candidate_id"]))
	if selected == "" {
		return false
	}
	for _, candidate := range messageLoopMapRows(frontier["candidates"]) {
		if !strings.EqualFold(firstMapText(candidate, "id"), selected) {
			continue
		}
		for _, trackID := range messageLoopStringList(candidate["track_ids"]) {
			if strings.TrimSpace(trackID) == id {
				return messageLoopFreeStateObservationStatusUsable(observation.Summary)
			}
		}
	}
	return false
}

// freeStateObservationDeliveryReasons returns the delivery-fact reason list a
// live CCB bundle summary carries: the bundle's omission_reasons, falling back
// to the audit receipt's rejection_reasons. This is exactly the source
// freeStateObservationLedgerReceipt binds to a receipt row (B13-A), so the same
// reasons reach the ledger whether they are read from the summary or the row.
func freeStateObservationDeliveryReasons(summary map[string]any) any {
	return firstNonNilValue(summary["omission_reasons"], messageLoopMapValue(summary["audit_receipt"])["rejection_reasons"])
}

// freeStateViewOmittedByDisclosureBudget reports whether a live CCB bundle
// summary marks exactly this view id as trimmed by the disclosure budget. It
// reuses B13-A's receipt predicate (freeStateScanViewOmittedByDisclosureBudget)
// instead of restating its verdict, so the G3 delivery verdict, the G6 delivery
// fact and the catalog row cannot disagree about the same trim. The comparison
// stays mechanical and content-blind: only the structural "<view_id>: <marker>"
// reason shape is read, never view content, track identity, processor or dose.
func freeStateViewOmittedByDisclosureBudget(summary map[string]any, viewID string) bool {
	return freeStateScanViewOmittedByDisclosureBudget(
		map[string]any{"rejection_reasons": freeStateObservationDeliveryReasons(summary)}, viewID)
}

// mergeFreeStateObservationLedger appends the current model round to every
// row so the model projection can fold older rounds into history instead of
// replaying them. round is the model turn (state.turnsUsed) that recorded the
// observation; the chat orchestration path uses its loop cycle.
func mergeFreeStateObservationLedger(ledger map[string]any, observation *RecentObservation, round int) {
	if len(ledger) == 0 || observation == nil {
		return
	}
	ledger["schema_version"] = freeStateObservationLedgerSchema
	if window := freeStateLedgerCount(ledger["window_round"], 0); round > window {
		ledger["window_round"] = round
	}
	if rejected := freeStateRejectedLedgerEntry(observation); len(rejected) > 0 {
		rejected["round"] = round
		rows := messageLoopMapRows(ledger["rejected_view_sets"])
		if !freeStateLedgerRowRecorded(rows, firstMapText(rejected, "fingerprint"), "fingerprint") {
			ledger["rejected_view_sets"] = appendBoundedFreeStateRows(rows, rejected)
			ledger["rejected_view_set_count"] = freeStateLedgerCount(ledger["rejected_view_set_count"], len(rows)) + 1
		}
	}
	if unavailable := freeStateUnavailableLedgerEntry(observation); len(unavailable) > 0 {
		unavailable["round"] = round
		rows := messageLoopMapRows(ledger["unavailable_view_sets"])
		if !freeStateLedgerRowRecorded(rows, firstMapText(unavailable, "fingerprint"), "fingerprint") {
			ledger["unavailable_view_sets"] = appendBoundedFreeStateRows(rows, unavailable)
			ledger["unavailable_view_set_count"] = freeStateLedgerCount(ledger["unavailable_view_set_count"], len(rows)) + 1
		}
	}
	if receipt := freeStateObservationLedgerReceipt(observation); len(receipt) > 0 {
		receipt["round"] = round
		rows := messageLoopMapRows(ledger["receipts"])
		key := firstNonEmpty(firstMapText(receipt, "receipt_id"), firstMapText(receipt, "tool_call_id"))
		if !freeStateLedgerRowRecorded(rows, key, firstNonEmpty(mapKeyForReceipt(receipt), "tool_call_id")) {
			ledger["receipts"] = appendBoundedFreeStateRows(rows, receipt)
			ledger["receipt_count"] = freeStateLedgerCount(ledger["receipt_count"], len(rows)) + 1
		}
	}
	status := strings.ToLower(firstMapText(observation.Summary, "status", "bundle_status"))
	if status != "ready" && status != "partial" {
		return
	}
	available := messageLoopMapValue(ledger["available_views"])
	if available == nil {
		available = map[string]any{}
	}
	recorded := 0
	for _, viewID := range messageLoopNormalizedViewIDs(messageLoopStringList(observation.Summary["requested_views"])) {
		// B13-D: a view the disclosure budget trimmed was never disclosed — the
		// budget drops it before it reaches the payload, so Summary["views"]
		// carries no entry for it and the status fallback below would restate
		// the bundle's own status for a view that is not in the bundle at all.
		// Recording that row let gateG6 bind the frontier-selected candidate's
		// target to a view that was never delivered ("nominal hit vs actual
		// delivery", the B13-A defect family). The verdict is deliberately
		// status-independent: the trim marker alone decides, on any bundle
		// status — a request the budget cuts entirely reports insufficient
		// (capabilitycontext/free_state_observation.go: len(Views)==0) and never
		// reaches this loop, so requiring ready|partial here would lose exactly
		// the fully-cut shape (B13-C precedent). A trim is not a delivery and
		// cannot retract one: an earlier round that really delivered the view
		// keeps its own row, whose freshness/revision binding still governs G7.
		if freeStateViewOmittedByDisclosureBudget(observation.Summary, viewID) {
			continue
		}
		view := messageLoopMapValue(messageLoopMapValue(observation.Summary["views"])[viewID])
		viewStatus := firstNonEmpty(firstMapText(view, "status"), status)
		if !strings.EqualFold(viewStatus, "ready") && !strings.EqualFold(viewStatus, "partial") {
			continue
		}
		available[viewID] = compactSelectedKeys(map[string]any{
			"view_id":          viewID,
			"status":           viewStatus,
			"observation_id":   firstMapText(observation.Summary, "observation_id"),
			"tool_call_id":     observation.ToolCallID,
			"project_revision": firstNonEmpty(firstMapText(observation.Summary, "project_revision"), firstMapText(messageLoopMapValue(observation.Summary["project_binding"]), "project_revision")),
			"freshness":        observation.Summary["freshness"],
			"limitations":      firstNonNilValue(view["limitations"], observation.Summary["limitations"]),
			"evidence_refs":    observation.Summary["evidence_refs"],
			"audit_ref":        freeStateObservationAuditRef(observation.Summary),
			"target_ref":       compactFreeStateObservationTarget(observation.Summary),
			"round":            round,
			"conclusion":       contextruntime.ProjectCCBViewConclusion(observation.Summary, viewID, messageLoopCompactOptions()),
		}, []string{"view_id", "status", "observation_id", "tool_call_id", "project_revision", "freshness", "limitations", "evidence_refs", "audit_ref", "target_ref", "round", "conclusion"})
		if key := freeStateObservationLedgerViewKey(viewID, observation.Summary); key != viewID {
			available[key] = available[viewID]
			delete(available, viewID)
		}
		recorded++
	}
	if len(available) > 0 {
		ledger["available_views"] = available
		ledger["view_observation_count"] = freeStateLedgerCount(ledger["view_observation_count"], 0) + recorded
	}
}

func freeStateRejectedLedgerEntry(observation *RecentObservation) map[string]any {
	if observation == nil || !strings.EqualFold(firstMapText(observation.Summary, "status", "bundle_status"), "rejected") {
		return nil
	}
	requested := messageLoopNormalizedViewIDs(messageLoopStringList(observation.Summary["requested_views"]))
	target := compactFreeStateObservationTarget(observation.Summary)
	fingerprint := messageLoopFreeStateRequestFingerprint(requested, target)
	if fingerprint == "" {
		return nil
	}
	audit := messageLoopMapValue(observation.Summary["audit_receipt"])
	return compactSelectedKeys(map[string]any{
		"fingerprint":           fingerprint,
		"requested_views":       requested,
		"status":                "rejected",
		"reasons":               firstNonNilValue(observation.Summary["omission_reasons"], audit["rejection_reasons"]),
		"receipt_id":            firstMapText(audit, "receipt_id"),
		"tool_call_id":          observation.ToolCallID,
		"request_id":            firstMapText(observation.Summary, "request_id"),
		"observation_id":        firstMapText(observation.Summary, "observation_id"),
		"retry_policy":          "do_not_retry",
		"rejection_scope":       firstNonEmpty(firstMapText(observation.Summary, "rejection_scope"), firstMapText(audit, "rejection_scope")),
		"blocking_view_ids":     firstNonNilValue(observation.Summary["blocking_view_ids"], audit["blocking_view_ids"]),
		"non_blocking_view_ids": firstNonNilValue(observation.Summary["non_blocking_view_ids"], audit["non_blocking_view_ids"]),
		"target_ref":            target,
	}, []string{"fingerprint", "requested_views", "status", "reasons", "receipt_id", "tool_call_id", "request_id", "observation_id", "retry_policy", "rejection_scope", "blocking_view_ids", "non_blocking_view_ids", "target_ref"})
}

// freeStateObservationViewSetUnavailable reports whether a CCB observation
// receipt delivered no usable view for its requested exact view set: the
// bundle-level status is neither ready/partial (usable — at least one view
// was delivered, the usable dedup governs repeats) nor "rejected" (rejected
// receipts keep their own ledger row). This is the 237 residual shape: a
// processor.* view over a built-in track plugin returns "insufficient" with
// omission_reasons ("source evidence is missing") and the loop previously
// enforced nothing — the no-retry rule lived only in the prompt skeleton.
func freeStateObservationViewSetUnavailable(observation *RecentObservation) bool {
	if observation == nil || len(observation.Summary) == 0 {
		return false
	}
	return ccbBundleViewSetUnavailable(observation.Summary)
}

// ccbBundleViewSetUnavailable is the map-level predicate shared by the ledger
// entry builder and the disclosure hook: a CCB bundle whose requested view
// set exists yet is neither usable (ready/partial) nor an explicit rejection.
func ccbBundleViewSetUnavailable(bundle map[string]any) bool {
	if len(bundle) == 0 {
		return false
	}
	if strings.EqualFold(firstMapText(bundle, "status", "bundle_status"), "rejected") {
		return false
	}
	if messageLoopFreeStateObservationStatusUsable(bundle) {
		return false
	}
	return len(messageLoopNormalizedViewIDs(messageLoopStringList(bundle["requested_views"]))) > 0
}

// freeStateUnavailableLedgerEntry is the unavailable-family sibling of
// freeStateRejectedLedgerEntry: it records the exact fingerprint whose view
// set returned no usable view, so the pre-execution guard can mechanically
// deny the second request of the same set + target (M3-LOOP-UNAVAILABLE-
// VIEW-GUARD-1). project_revision rides the row so a strictly newer revision
// re-opens the set (exact_view_set semantics: revision advance passes).
func freeStateUnavailableLedgerEntry(observation *RecentObservation) map[string]any {
	if !freeStateObservationViewSetUnavailable(observation) {
		return nil
	}
	requested := messageLoopNormalizedViewIDs(messageLoopStringList(observation.Summary["requested_views"]))
	target := compactFreeStateObservationTarget(observation.Summary)
	fingerprint := messageLoopFreeStateRequestFingerprint(requested, target)
	if fingerprint == "" {
		return nil
	}
	audit := messageLoopMapValue(observation.Summary["audit_receipt"])
	return compactSelectedKeys(map[string]any{
		"fingerprint":      fingerprint,
		"requested_views":  requested,
		"status":           "unavailable",
		"reasons":          rawCCBDeliveryReasons(observation.Summary, audit),
		"receipt_id":       firstMapText(audit, "receipt_id"),
		"tool_call_id":     observation.ToolCallID,
		"request_id":       firstMapText(observation.Summary, "request_id"),
		"observation_id":   firstMapText(observation.Summary, "observation_id"),
		"retry_policy":     "do_not_retry",
		"rejection_scope":  "exact_view_set",
		"project_revision": firstNonEmpty(firstMapText(observation.Summary, "project_revision"), firstMapText(messageLoopMapValue(observation.Summary["project_binding"]), "project_revision")),
		"target_ref":       target,
	}, []string{"fingerprint", "requested_views", "status", "reasons", "receipt_id", "tool_call_id", "request_id", "observation_id", "retry_policy", "rejection_scope", "project_revision", "target_ref"})
}

// rawCCBDeliveryReasons returns the receipt's delivery reasons with the
// processor redirect disclosure note filtered out: ledger rows keep raw
// delivery facts only, never the disclosure enrichment that rides the bundle
// for the model-visible faces.
func rawCCBDeliveryReasons(summary, audit map[string]any) any {
	reasons := messageLoopStringList(firstNonNilValue(summary["omission_reasons"], audit["rejection_reasons"]))
	raw := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		if strings.HasPrefix(reason, "processor.* CCB projections") {
			continue
		}
		raw = append(raw, reason)
	}
	if len(raw) == 0 {
		return firstNonNilValue(nil, audit["rejection_reasons"])
	}
	return raw
}

func freeStateObservationLedgerReceipt(observation *RecentObservation) map[string]any {
	if observation == nil {
		return nil
	}
	audit := messageLoopMapValue(observation.Summary["audit_receipt"])
	return compactSelectedKeys(map[string]any{
		"receipt_id":      firstMapText(audit, "receipt_id"),
		"receipt_schema":  firstMapText(audit, "schema_version"),
		"tool_call_id":    observation.ToolCallID,
		"observation_id":  firstMapText(observation.Summary, "observation_id"),
		"request_id":      firstMapText(observation.Summary, "request_id"),
		"status":          firstMapText(observation.Summary, "status", "bundle_status"),
		"requested_views": messageLoopNormalizedViewIDs(messageLoopStringList(observation.Summary["requested_views"])),
		// B13-A: the delivery facts ride the receipt row. Without them gateG3
		// sees a nominal requested_views hit for a view the disclosure budget
		// trimmed, and reports the opposite of what gateG5 observes on the same
		// view. The marker strings stay verbatim ("<view_id>: omitted by
		// disclosure budget"); no view content is inspected.
		"rejection_reasons": firstNonNilValue(observation.Summary["omission_reasons"], audit["rejection_reasons"]),
		"project_revision":  firstNonEmpty(firstMapText(observation.Summary, "project_revision"), firstMapText(messageLoopMapValue(observation.Summary["project_binding"]), "project_revision")),
		"freshness":         observation.Summary["freshness"],
		"limitations":       observation.Summary["limitations"],
		"evidence_refs":     observation.Summary["evidence_refs"],
		"target_ref":        compactFreeStateObservationTarget(observation.Summary),
	}, []string{"receipt_id", "receipt_schema", "tool_call_id", "observation_id", "request_id", "status", "requested_views", "rejection_reasons", "project_revision", "freshness", "limitations", "evidence_refs", "target_ref"})
}

func compactFreeStateObservationTarget(summary map[string]any) map[string]any {
	target := messageLoopMapValue(summary["target_ref"])
	return compactSelectedKeys(target, []string{"kind", "id", "label", "track_id", "track_name"})
}

func freeStateObservationLedgerViewKey(viewID string, summary map[string]any) string {
	kind, id := messageLoopCCBTargetIdentity(compactFreeStateObservationTarget(summary))
	if kind == "track" && id != "" {
		return "track:" + id + "::" + viewID
	}
	return viewID
}

func freeStateObservationAuditRef(summary map[string]any) map[string]any {
	audit := messageLoopMapValue(summary["audit_receipt"])
	return compactSelectedKeys(map[string]any{
		"receipt_id":     firstMapText(audit, "receipt_id"),
		"receipt_schema": firstMapText(audit, "schema_version"),
		"bundle_id":      firstMapText(summary, "bundle_id"),
	}, []string{"receipt_id", "receipt_schema", "bundle_id"})
}

func appendBoundedFreeStateRows(rows []map[string]any, row map[string]any) []map[string]any {
	rows = append(rows, row)
	if len(rows) > freeStateObservationLedgerLimit {
		rows = rows[len(rows)-freeStateObservationLedgerLimit:]
	}
	return rows
}

func freeStateLedgerRowRecorded(rows []map[string]any, want, key string) bool {
	if strings.TrimSpace(want) == "" {
		return false
	}
	for _, row := range rows {
		if firstMapText(row, key) == want {
			return true
		}
	}
	return false
}

func freeStateLedgerCount(value any, fallback int) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return fallback
	}
}

func mapKeyForReceipt(receipt map[string]any) string {
	if firstMapText(receipt, "receipt_id") != "" {
		return "receipt_id"
	}
	return "tool_call_id"
}

func firstNonNilValue(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func messageLoopFreeStateSemanticIntentRequired(state *runState) bool {
	route, verified := messageLoopSemanticEntryRoute(state)
	return verified && route == "open_semantic"
}

func messageLoopFreeStateProcessorGoverned(processorType string) bool {
	switch strings.ToLower(strings.TrimSpace(processorType)) {
	case "eq", "compressor", "limiter", "gate", "expander", "gate_expander", "de-esser", "deesser", "de_esser", "transient", "transient_shaper", "multiband", "multiband_dynamics":
		return true
	default:
		return false
	}
}

func canonicalFreeStateProcessorType(processorType string) string {
	switch strings.ToLower(strings.TrimSpace(processorType)) {
	case "eq":
		return "eq"
	case "compressor":
		return "compressor"
	case "limiter":
		return "limiter"
	case "gate", "expander", "gate_expander":
		return "gate_expander"
	case "de-esser", "deesser", "de_esser":
		return "de_esser"
	case "transient", "transient_shaper":
		return "transient_shaper"
	case "multiband", "multiband_dynamics":
		return "multiband_dynamics"
	default:
		return ""
	}
}

func messageLoopFreeStateProcessorApplyCount(ctx map[string]any, processorType string) int {
	processorType = canonicalFreeStateProcessorType(processorType)
	if processorType == "" {
		return 0
	}
	count := 0
	for _, action := range messageLoopMapRows(ctx["actions"]) {
		if strings.EqualFold(firstMapText(action, "status"), "applied") &&
			canonicalFreeStateProcessorType(firstMapText(action, "processor_type")) == processorType {
			count++
		}
	}
	return count
}

func messageLoopFreeStateActionCount(ctx map[string]any) int {
	count := 0
	for _, action := range messageLoopMapRows(ctx["actions"]) {
		if strings.EqualFold(firstMapText(action, "status"), "applied") {
			count++
		}
	}
	return count
}

func messageLoopFreeStateClaimsUnavailableObservation(state *runState, decision FreeStateDecision) bool {
	if state == nil || !allowedTool("ccb.observation_request", state.input.AllowedTools) || messageLoopHasSuccessfulCCBObservationRequest(state) {
		return false
	}
	ctx := messageLoopFreeStateContext(state)
	if phase := strings.ToLower(firstMapText(ctx, "decision_phase")); phase != "" && phase != "processor_selection" {
		return false
	}
	text := strings.ToLower(strings.Join([]string{
		decision.Summary,
		decision.StopReason,
		strings.Join(decision.Limitations, " "),
	}, " "))
	mentionsObservation := strings.Contains(text, "observation") || strings.Contains(text, "observe") ||
		strings.Contains(text, "mix.observe") || strings.Contains(text, "\u89c2\u5bdf")
	mentionsInterface := strings.Contains(text, "interface") || strings.Contains(text, "tool") ||
		strings.Contains(text, "\u63a5\u53e3") || strings.Contains(text, "\u5de5\u5177")
	claimsUnavailable := strings.Contains(text, "unavailable") || strings.Contains(text, "not available") ||
		strings.Contains(text, "cannot access") || strings.Contains(text, "\u4e0d\u53ef\u7528") ||
		strings.Contains(text, "\u65e0\u6cd5\u4f7f\u7528")
	return mentionsObservation && mentionsInterface && claimsUnavailable
}

func messageLoopFreeStateTerminalReply(out messageLoopOutput) (string, string, bool) {
	if out.FreeStateDecision == nil || len(out.ToolCalls) != 0 {
		return "", "", false
	}
	status := strings.ToLower(strings.TrimSpace(out.FreeStateDecision.Status))
	if status != FreeStateSatisfied && status != FreeStateBlocked && status != FreeStateDiagnosticComplete && status != FreeStateNoCandidateFound && status != FreeStateCapabilityBlocked && status != FreeStateHandoffStatus {
		return "", "", false
	}
	reply := strings.TrimSpace(out.Reply)
	if reply == "" {
		reply = strings.TrimSpace(out.FreeStateDecision.Summary)
	}
	if reply == "" {
		reply = "The free-state reasoning loop reached a terminal decision."
	}
	return reply, status, true
}

// messageLoopFreeStateTargetConfirmed reports whether the closure host has
// reached FS6 (target confirmed) or a later phase. The prompt rule and the
// output-gate phase half read the same host keys the phase check uses.
func messageLoopFreeStateTargetConfirmed(state *runState) bool {
	if state == nil {
		return false
	}
	raw := strings.TrimSpace(firstMapText(state.input.Context, "free_state_phase"))
	if raw == "" {
		raw = strings.TrimSpace(messageLoopText(messageLoopMapValue(state.input.Context["minimal_audio_closure"])["phase"]))
	}
	if raw == "" {
		return false
	}
	phase, ok := audioclosure.ParsePhase(raw)
	if !ok {
		return false
	}
	switch phase {
	case audioclosure.PhaseFS6TargetConfirmed, audioclosure.PhaseFS7ImprovementProposal,
		audioclosure.PhaseFS8ExperimentVerification:
		return true
	default:
		return false
	}
}

// messageLoopFreeStateHandoffIssue is the output-gate contract for the
// handoff status: no tool call, no diagnostic-only turn, no active experiment
// round, and only at or after the target-confirmed phase. The payload's own
// shape is validated by FreeStateDecision.Validate before this check runs.
func messageLoopFreeStateHandoffIssue(state *runState, out messageLoopOutput, diagnosticOnly bool) string {
	if diagnosticOnly {
		return "diagnostic-only free-state turns may not hand off to the instrument preset face"
	}
	if len(out.ToolCalls) != 0 {
		return "handoff must contain no tool calls; the ordinary preset face executes the handoff in the same user turn"
	}
	if out.SemanticAction != nil {
		return "handoff must not carry a semantic_action or any mutation authority"
	}
	if !messageLoopFreeStateTargetConfirmed(state) {
		return "handoff is only valid after the target is confirmed (FS6+); keep observing or return the concrete evidence boundary"
	}
	ctx := messageLoopFreeStateContext(state)
	if len(messageLoopMapValue(ctx["experiment"])) > 0 || freeStateBool(ctx["requires_post_action_observation"]) {
		return "handoff is not valid while an experiment round is active or owes its post-action observation; settle the experiment contract instead"
	}
	return ""
}

func coerceMessageLoopFreeStateObservationOutput(state *runState, out messageLoopOutput) messageLoopOutput {
	if !messageLoopFreeStateActive(state) || out.FreeStateDecision == nil ||
		!strings.EqualFold(strings.TrimSpace(out.FreeStateDecision.Status), FreeStateNeedsObservation) ||
		len(nonEmptyFreeStateStrings(out.FreeStateDecision.RequestedViewIDs)) == 0 {
		return out
	}
	if len(out.ToolCalls) > 0 {
		for _, call := range out.ToolCalls {
			name := strings.ToLower(strings.TrimSpace(normalizedActionName(call, executorpkg.Result{})))
			if messageLoopIsCCBObservationName(name) {
				return out
			}
			if name != "mix.observe" && name != "mix_observe" {
				return out
			}
		}
	}
	call := planner.ToolCall{
		Tool:   "ccb.observation_request",
		Args:   map[string]any{"view_ids": nonEmptyFreeStateStrings(out.FreeStateDecision.RequestedViewIDs)},
		Reason: firstNonEmpty(out.FreeStateDecision.Summary, "fulfill the model's structured CCB observation request"),
	}
	if len(out.ToolCalls) > 0 {
		call.ID = out.ToolCalls[0].ID
		call.PlanItemID = out.ToolCalls[0].PlanItemID
		call.Reason = firstNonEmpty(out.ToolCalls[0].Reason, call.Reason)
	}
	out.ToolCalls = []planner.ToolCall{call}
	out.Final = false
	return out
}

func messageLoopFreeStateRequestedViewsIssue(decisionViews []string, callValue any) string {
	decision, decisionIssue := messageLoopFreeStateNormalizedViewSet(decisionViews)
	if decisionIssue != "" {
		return "free_state requested_view_ids " + decisionIssue
	}
	callViews, callIssue := messageLoopFreeStateNormalizedCallViewSet(callValue)
	if callIssue != "" {
		return "ccb.observation_request view_ids " + callIssue
	}
	if len(decision) != len(callViews) {
		return "ccb.observation_request view_ids must exactly match the model's free_state requested_view_ids; the server may not add, remove, replace, or infer views"
	}
	for viewID := range decision {
		if !callViews[viewID] {
			return "ccb.observation_request view_ids must exactly match the model's free_state requested_view_ids; the server may not add, remove, replace, or infer views"
		}
	}
	return ""
}

func messageLoopFreeStateRequestedCallsIssue(decisionViews []string, calls []planner.ToolCall) string {
	if len(calls) == 0 {
		return ""
	}
	if len(calls) == 1 {
		return messageLoopFreeStateRequestedViewsIssue(decisionViews, calls[0].Args["view_ids"])
	}
	decision := map[string]bool{}
	for _, value := range decisionViews {
		viewID := strings.TrimSpace(value)
		if viewID == "" {
			return "free_state requested_view_ids must contain only non-empty identifiers"
		}
		decision[viewID] = true
	}
	if len(decision) == 0 {
		return "free_state requested_view_ids must contain at least one identifier"
	}
	covered := map[string]bool{}
	for _, call := range calls {
		callViews, issue := messageLoopFreeStateNormalizedCallViewSet(call.Args["view_ids"])
		if issue != "" {
			return "ccb.observation_request view_ids " + issue
		}
		for viewID := range callViews {
			if !decision[viewID] {
				return "each ccb.observation_request view_ids must be a subset of the model's free_state requested_view_ids"
			}
			covered[viewID] = true
		}
	}
	if len(covered) != len(decision) {
		return "the combined ccb.observation_request view_ids must exactly cover the model's free_state requested_view_ids"
	}
	for viewID := range decision {
		if !covered[viewID] {
			return "the combined ccb.observation_request view_ids must exactly cover the model's free_state requested_view_ids"
		}
	}
	return ""
}

func messageLoopFreeStateNormalizedViewSet(values []string) (map[string]bool, string) {
	out := make(map[string]bool, len(values))
	for _, value := range values {
		viewID := strings.TrimSpace(value)
		if viewID == "" {
			return nil, "must contain only non-empty identifiers"
		}
		if out[viewID] {
			return nil, "must not contain duplicate identifiers"
		}
		out[viewID] = true
	}
	if len(out) == 0 {
		return nil, "must contain at least one identifier"
	}
	return out, ""
}

func messageLoopFreeStateNormalizedCallViewSet(value any) (map[string]bool, string) {
	var values []string
	switch typed := value.(type) {
	case []string:
		values = append(values, typed...)
	case []any:
		values = make([]string, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if !ok {
				return nil, "must be an array of string identifiers"
			}
			values = append(values, text)
		}
	default:
		return nil, "must be an array of string identifiers"
	}
	return messageLoopFreeStateNormalizedViewSet(values)
}

func freeStateBool(value any) bool {
	if typed, ok := value.(bool); ok {
		return typed
	}
	switch strings.ToLower(strings.TrimSpace(fmt.Sprint(value))) {
	case "true", "1", "yes", "on":
		return true
	default:
		return false
	}
}

func messageLoopIsCCBObservationTool(call planner.ToolCall) bool {
	return messageLoopIsCCBObservationName(normalizedActionName(call, executorpkg.Result{}))
}

func messageLoopIsCCBObservationName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ccb.observation_catalog", "ccb_observation_catalog", "ccb.observation_request", "ccb_observation_request":
		return true
	default:
		return false
	}
}

func messageLoopIsCCBObservationRequestName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ccb.observation_request", "ccb_observation_request":
		return true
	default:
		return false
	}
}

func messageLoopHasSuccessfulCCBObservationRequest(state *runState) bool {
	if state == nil {
		return false
	}
	for _, record := range state.executed {
		name := firstNonEmpty(messageLoopText(record["tool"]), messageLoopText(record["command_name"]))
		if messageLoopIsCCBObservationRequestName(name) && messageLoopExecutionSucceeded(record) && messageLoopCCBObservationResultUsable(messageLoopMapValue(record["result"])) {
			return true
		}
	}
	// Once an action has completed, an observation from a prior HTTP turn is
	// stale for the post-action gate. The fresh CCB request must execute in
	// this reasoning turn and therefore appear in state.executed.
	ctx := messageLoopFreeStateContext(state)
	if freeStateBool(ctx["requires_post_action_observation"]) {
		// A transient LLM failure can resume with the successful observation in
		// Continuation.RecentObservation rather than state.executed. Accept it
		// only when the same continuation trace proves that CCB request ran.
		return messageLoopTraceHasSuccessfulCCBObservation(state)
	}
	observation := state.recentObservation
	if observation != nil && observation.Error == "" && !toolStatusFailed(observation.Status) &&
		messageLoopIsCCBObservationRequestName(firstNonEmpty(observation.Tool, observation.CommandName)) &&
		messageLoopCCBObservationBundleUsable(observation.Summary) {
		return true
	}
	return false
}

func messageLoopTraceHasSuccessfulCCBObservation(state *runState) bool {
	if state == nil || state.recentObservation == nil ||
		!messageLoopIsCCBObservationRequestName(firstNonEmpty(state.recentObservation.Tool, state.recentObservation.CommandName)) ||
		!messageLoopCCBObservationBundleUsable(state.recentObservation.Summary) {
		return false
	}
	for _, event := range state.trace {
		if event.ToolResult == nil || event.ToolResult.ToolCallID != state.recentObservation.ToolCallID ||
			!messageLoopIsCCBObservationRequestName(event.ToolResult.Tool) || toolStatusFailed(event.ToolResult.Status) ||
			!messageLoopCCBObservationResultUsable(event.ToolResult.Result) {
			continue
		}
		return true
	}
	return false
}

func messageLoopCCBObservationResultUsable(result map[string]any) bool {
	if len(result) == 0 {
		return false
	}
	return messageLoopCCBObservationBundleUsable(messageLoopMapValue(result["bundle"]))
}

func messageLoopCCBObservationBundleUsable(bundle map[string]any) bool {
	if len(bundle) == 0 || bundle["read_only"] != true || bundle["mutation_authority"] != false {
		return false
	}
	status := strings.ToLower(firstMapText(bundle, "status"))
	if status != "ready" && status != "partial" {
		return false
	}
	return len(messageLoopMapValue(bundle["views"])) > 0
}
