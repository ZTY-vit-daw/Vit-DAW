package agentloop

// B-FREE-STATE-INSTRUMENT-HANDOFF-1 零栈测试（agentloop 面）：
//   - FreeStateDecision status=handoff 的类型/校验/终态/持久化契约；
//   - handoff 只在 FS6+ 允许，且不得带 tool_calls / mutation / proposal；
//   - neutral prompt 在 FS6+ 渲染 handoff 形状与规则，但 neutral 允许面
//     不新增任何 preset.* / instrument.* 工具；
//   - message loop 收到 handoff 决策后停轮并保留决策（不落 boundary 文案
//     分支），供 chat 宿主同回合重入普通 loop。

import (
	"context"
	"strings"
	"testing"

	"vit-daw-agent/internal/agentprotocol"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/processorintent"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/semanticeffect"
)

func validInstrumentHandoff() *FreeStateHandoff {
	return &FreeStateHandoff{
		TargetRef:          map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		EvidenceRefs:       []string{"obs-target-1007"},
		RequiredCapability: FreeStateHandoffCapabilityInstrumentPreset,
		Reason:             "the confirmed drum track needs a new instrument timbre",
	}
}

func validHandoffDecision() *FreeStateDecision {
	return &FreeStateDecision{
		SchemaVersion:  FreeStateDecisionSchema,
		Status:         FreeStateHandoffStatus,
		EvidenceStatus: "insufficient",
		Summary:        "the confirmed drum track needs the instrument preset face",
		Handoff:        validInstrumentHandoff(),
	}
}

func handoffTestState(phase string) *runState {
	contextMap := map[string]any{
		"free_state_reasoning_loop": map[string]any{
			"schema_version": "free_state_reasoning_loop.v1", "status": "observing",
			"original_intent": "make the drum sound like an 808",
		},
	}
	if phase != "" {
		contextMap["free_state_phase"] = phase
	}
	return &runState{
		input:  Input{UserText: "make the drum sound like an 808", Context: contextMap, AllowedTools: []string{"ccb.observation_catalog"}},
		goal:   goalForNeutralFamilyTest,
		budget: Budget{MaxToolCalls: 12},
	}
}

func TestFreeStateHandoffDecisionValidation(t *testing.T) {
	if err := validHandoffDecision().Validate(); err != nil {
		t.Fatalf("valid handoff decision rejected: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*FreeStateDecision)
		want   string
	}{
		{"payload_missing", func(d *FreeStateDecision) { d.Handoff = nil }, "handoff payload"},
		{"target_missing", func(d *FreeStateDecision) { d.Handoff.TargetRef = nil }, "target_ref"},
		{"target_id_missing", func(d *FreeStateDecision) { d.Handoff.TargetRef = map[string]any{"kind": "track"} }, "target_ref"},
		{"target_not_track", func(d *FreeStateDecision) { d.Handoff.TargetRef = map[string]any{"kind": "clip", "id": "c1"} }, "target_ref"},
		{"capability_missing", func(d *FreeStateDecision) { d.Handoff.RequiredCapability = "" }, "required_capability"},
		{"capability_unsupported", func(d *FreeStateDecision) { d.Handoff.RequiredCapability = "plugin_control" }, "required_capability"},
		{"payload_on_other_status", func(d *FreeStateDecision) {
			d.Status = FreeStateSatisfied
		}, "handoff payload requires status"},
	}
	for _, testCase := range cases {
		decision := validHandoffDecision()
		testCase.mutate(decision)
		err := decision.Validate()
		if err == nil || !strings.Contains(err.Error(), testCase.want) {
			t.Fatalf("%s: err = %v, want substring %q", testCase.name, err, testCase.want)
		}
	}
	// A handoff never carries a proposal, an experiment report, or a processor
	// intent: those are mutation/family decisions owned by other statuses.
	withProposal := validHandoffDecision()
	withProposal.ImprovementProposal = &agentprotocol.ImprovementProposal{
		SchemaVersion:     agentprotocol.ImprovementProposalSchema,
		Target:            map[string]any{"kind": "track", "id": "1007"},
		EvidenceRefs:      []string{"obs-1007"},
		ImprovementIntent: "make the drum read as an 808 kit",
		Hypothesis:        "a bounded preset retarget produces the requested timbre",
		ExpectedEffect:    "the drum timbre matches the requested kit",
		ActionDomain:      agentprotocol.ImprovementActionDomainTrackGain,
		ActionKind:        "bounded_gain_adjustment",
		ParameterBounds:   map[string]any{"delta_db": -0.5},
	}
	if err := withProposal.Validate(); err == nil || !strings.Contains(err.Error(), "must not carry") {
		t.Fatalf("handoff with improvement_proposal accepted: %v", err)
	}
	withIntent := validHandoffDecision()
	withIntent.SemanticProcessorIntent = &processorintent.Intent{
		SchemaVersion: processorintent.SchemaVersion, Family: processorintent.FamilyStaticEQ,
		Status: processorintent.StatusResolved, ControlMode: processorintent.ControlModeSemantic,
	}
	if err := withIntent.Validate(); err == nil || !strings.Contains(err.Error(), "semantic_processor_intent") {
		t.Fatalf("handoff with semantic_processor_intent accepted: %v", err)
	}
	withReport := validHandoffDecision()
	withReport.ExperimentRoundDecision = "user_judgment_pending"
	if err := withReport.Validate(); err == nil || !strings.Contains(err.Error(), "must not carry") {
		t.Fatalf("handoff with an experiment report accepted: %v", err)
	}
}

func TestFreeStateHandoffOutputGatePhasePolicy(t *testing.T) {
	// FS6+ admits a clean handoff final decision.
	fs6 := handoffTestState("fs6_target_confirmed")
	out := messageLoopOutput{Final: true, Reply: "handoff", FreeStateDecision: validHandoffDecision()}
	if issue := messageLoopFreeStateOutputIssue(fs6, out); issue != "" {
		t.Fatalf("FS6 handoff rejected: %q", issue)
	}
	for _, phase := range []string{"fs7_improvement_proposal", "fs8_experiment_verification"} {
		if issue := messageLoopFreeStateOutputIssue(handoffTestState(phase), out); issue != "" {
			t.Fatalf("%s handoff rejected: %q", phase, issue)
		}
	}
	// FS0-FS5 may only continue observing or return the bounded boundary.
	for _, phase := range []string{"fs0_semantic_entry", "fs3_project_scan", "fs4_diagnostic_round", "fs5_candidate_frontier"} {
		issue := messageLoopFreeStateOutputIssue(handoffTestState(phase), out)
		if !strings.Contains(issue, "FS6+") {
			t.Fatalf("%s handoff accepted or mis-rejected: %q", phase, issue)
		}
	}
	// No phase key at all is not a target-confirmed host: fail closed.
	if issue := messageLoopFreeStateOutputIssue(handoffTestState(""), out); !strings.Contains(issue, "FS6+") {
		t.Fatalf("phase-less handoff accepted: %q", issue)
	}
	// Tool calls and diagnostic-only turns are illegal on a handoff.
	withTools := out
	withTools.ToolCalls = []planner.ToolCall{{Tool: "preset.load", Args: map[string]any{}}}
	if issue := messageLoopFreeStateOutputIssue(fs6, withTools); !strings.Contains(issue, "no tool calls") {
		t.Fatalf("handoff with tool_calls accepted: %q", issue)
	}
	withAction := out
	withAction.SemanticAction = &semanticeffect.Action{}
	if issue := messageLoopFreeStateOutputIssue(fs6, withAction); !strings.Contains(issue, "semantic_action") {
		t.Fatalf("handoff with semantic_action accepted: %q", issue)
	}
	diagnosticOnly := handoffTestState("fs6_target_confirmed")
	messageLoopMapValue(diagnosticOnly.input.Context["free_state_reasoning_loop"])["diagnostic_only"] = true
	if issue := messageLoopFreeStateOutputIssue(diagnosticOnly, out); !strings.Contains(issue, "diagnostic-only") {
		t.Fatalf("diagnostic-only handoff accepted: %q", issue)
	}
	// An active experiment round owns its settle path; the handoff must not
	// hijack it.
	experiment := handoffTestState("fs8_experiment_verification")
	messageLoopMapValue(experiment.input.Context["free_state_reasoning_loop"])["experiment"] = map[string]any{"status": "running"}
	if issue := messageLoopFreeStateOutputIssue(experiment, out); !strings.Contains(issue, "experiment") {
		t.Fatalf("handoff over an active experiment accepted: %q", issue)
	}
}

func TestFreeStateHandoffPromptShapeWithoutPresetTools(t *testing.T) {
	fs6 := neutralFamilyTestState(map[string]any{"free_state_phase": "fs6_target_confirmed"})
	directives := messageLoopNeutralFamilyTurnDirectives(fs6)
	for _, needle := range []string{`"status":"handoff"`, `"required_capability":"instrument_preset"`, "instead of capability_blocked"} {
		if !strings.Contains(directives, needle) {
			t.Fatalf("FS6 neutral directives missing handoff teaching %q: %q", needle, directives)
		}
	}
	// Below FS6 the historical prompt stays byte-identical: no handoff shape.
	fs4 := neutralFamilyTestState(map[string]any{"free_state_phase": "fs4_diagnostic_round"})
	if directives := messageLoopNeutralFamilyTurnDirectives(fs4); strings.Contains(directives, `"status":"handoff"`) {
		t.Fatalf("handoff shape rendered below FS6: %q", directives)
	}
	// The neutral allowed-tool surface still never discloses preset.* or the
	// instrument face, even when the input list carries them.
	state := neutralFamilyTestState(map[string]any{"free_state_phase": "fs6_target_confirmed"})
	state.input.AllowedTools = []string{"ccb.observation_catalog", "ccb.observation_request", "preset.list", "preset.load", "preset.current"}
	allowed := messageLoopNeutralFamilyAllowedTools(state.input.AllowedTools)
	for _, tool := range allowed {
		if strings.HasPrefix(tool, "preset.") || strings.HasPrefix(tool, "instrument.") {
			t.Fatalf("neutral allowed tools leaked ordinary preset tool %q: %v", tool, allowed)
		}
	}
	joined := strings.Join(allowed, ",")
	if strings.Contains(joined, "preset") || strings.Contains(joined, "instrument") {
		t.Fatalf("neutral allowed tools mention the preset/instrument face: %v", allowed)
	}
}

func TestFreeStateHandoffTerminalSemantics(t *testing.T) {
	decision := validHandoffDecision()
	if !freeStateTerminalDecisionAdmitted(decision) {
		t.Fatal("a complete handoff is not admitted on a terminal-locked turn")
	}
	reply, status, ok := messageLoopFreeStateTerminalReply(messageLoopOutput{Final: true, Reply: "handoff", FreeStateDecision: decision})
	if !ok || status != FreeStateHandoffStatus || reply != "handoff" {
		t.Fatalf("handoff terminal reply = (%q,%q,%t)", reply, status, ok)
	}
	// A handoff-bearing loop context is terminal for the free-state loop: the
	// ordinary capability-pack prompt/assembly must own the re-entered turn.
	state := handoffTestState("fs6_target_confirmed")
	messageLoopMapValue(state.input.Context["free_state_reasoning_loop"])["status"] = FreeStateHandoffStatus
	if messageLoopFreeStateActive(state) {
		t.Fatal("handoff loop context still reports an active free-state turn")
	}
	if messageLoopNeedsNeutralFamilyProjection(state) {
		t.Fatal("handoff loop context still selects the neutral-family assembly")
	}
}

func TestFreeStateHandoffDecisionStopsTheFreeStateTurn(t *testing.T) {
	client := &fakeMessageCompleter{responses: []string{
		`{"final":true,"reply":"目标轨已确认，交给普通音色面处理。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"the confirmed drum track needs an instrument preset","handoff":{"target_ref":{"kind":"track","id":"1007","label":"Drums"},"evidence_refs":["obs-1007"],"required_capability":"instrument_preset","reason":"retarget the confirmed track to an 808 kit"}},"tool_calls":[]}`,
	}}
	loop := MessageLoop{
		Client: client, Config: config.EngineConfig{BaseURL: "http://example.invalid", DefaultModel: "test", APIKey: "test"},
		Budget: Budget{MaxTurns: 2, MaxToolCalls: 2, MaxConsecutiveErrors: 1},
	}
	result := loop.Start(context.Background(), Input{
		UserText:     "帮我把鼓点音色改成808",
		Context:      handoffTestState("fs6_target_confirmed").input.Context,
		AllowedTools: []string{"ccb.observation_catalog", "ccb.observation_request"},
	})
	if result.Status != agentruntime.StatusCompleted {
		t.Fatalf("handoff turn did not complete: status=%s stop=%s error=%q reply=%q", result.Status, result.StopReason, result.Error, result.Reply)
	}
	if result.FreeStateDecision == nil || result.FreeStateDecision.Status != FreeStateHandoffStatus {
		t.Fatalf("handoff decision not preserved on the result: %+v", result.FreeStateDecision)
	}
	if result.FreeStateDecision.Handoff == nil || result.FreeStateDecision.Handoff.RequiredCapability != FreeStateHandoffCapabilityInstrumentPreset {
		t.Fatalf("handoff payload lost on the result: %+v", result.FreeStateDecision.Handoff)
	}
	// The prompt the model saw carries the handoff teaching at FS6.
	prompt := replayCallPromptText(client, 0)
	if !strings.Contains(prompt, `"status":"handoff"`) || !strings.Contains(prompt, "instrument_preset") {
		t.Fatalf("FS6 free-state prompt lacked the handoff shape: %q", prompt)
	}
}
