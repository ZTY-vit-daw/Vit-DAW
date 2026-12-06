package chat

// B-FREE-STATE-INSTRUMENT-HANDOFF-1 零栈测试（chat 宿主面）：
//   - 窄兜底词表：换音色/换音源/预设/808/909/鼓组/soundfont 命中；
//     "把鼓调亮"/"加压缩" 不命中；
//   - free-state 决策记录：status=handoff 落成终态 loop（不再 active）；
//   - capability_blocked + 已有 target + 窄词表 → 服务端转 handoff 并落盘；
//   - 普通 toolContext 必含 preset.*（即使该句的字面能力路由没命中预设包）；
//   - 真装配（fake model + 真 message loop）：runAgentLoopChat 在同一用户
//     回合重入普通 loop，模型调 preset.list，最终只交付普通回复 +
//     workflow_data.free_state_handoff 回执，不出现能力边界文案。

import (
	"context"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/audioclosure"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/experiment"
	agentruntime "vit-daw-agent/internal/runtime"
)

func TestFreeStateInstrumentPresetIntentNarrowVocabulary(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"帮我把鼓点音色改成808", true},
		{"把鼓换成808", true},
		{"换成 909 鼓组", true},
		{"这条轨换音色", true},
		{"换音源", true},
		{"加载预设", true},
		{"换成 soundfont 音色", true},
		{"把鼓调亮一点", false},
		{"加压缩", false},
		{"把鼓调亮一点，再加点压缩", false},
		{"把音色调亮一点", false},
		{"让鼓更稳一点", false},
		{"", false},
	}
	for _, testCase := range cases {
		if got := freeStateInstrumentPresetIntent(testCase.text); got != testCase.want {
			t.Fatalf("freeStateInstrumentPresetIntent(%q) = %t, want %t", testCase.text, got, testCase.want)
		}
	}
}

func handoffCapabilityBlockedLoop(intent string) freeStateReasoningLoop {
	now := time.Now().UTC()
	return freeStateReasoningLoop{
		SchemaVersion:  freeStateReasoningLoopSchema,
		LoopID:         "loop-handoff-fallback",
		ConversationID: "conversation-handoff-fallback",
		GoalID:         "goal-handoff-fallback",
		RunID:          "run-handoff-fallback",
		Status:         "blocked",
		DecisionPhase:  freeStatePhaseProcessorSelection,
		OriginalIntent: intent,
		ActiveIntent:   intent,
		TargetRef:      map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		ObservationIDs: []string{"obs-scan", "obs-1007"},
		LatestDecision: &agentloop.FreeStateDecision{
			SchemaVersion: agentloop.FreeStateDecisionSchema, Status: agentloop.FreeStateCapabilityBlocked,
			EvidenceStatus: "insufficient", Summary: "no governed processor family for the requested change",
		},
		CreatedAt: now, UpdatedAt: now,
	}
}

func TestFreeStateInstrumentHandoffForTurnNarrowFallback(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	s := New(nil, b2aShadow(t,
		b2aJuicyTrack("1007", "Drums"), b2aJuicyTrack("1009", "Observed"), b2aJuicyTrack("1011", "Named"),
	), nil)
	loop := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	plan := s.freeStateInstrumentHandoffForTurn(context.Background(), loop.OriginalIntent, nil, loop, agentloop.FreeStateCapabilityBlocked)
	if !plan.Reenter || !plan.Converted {
		t.Fatalf("narrow capability_blocked fallback did not convert: %+v", plan)
	}
	handoff := plan.Handoff
	if handoff.RequiredCapability != agentloop.FreeStateHandoffCapabilityInstrumentPreset {
		t.Fatalf("fallback capability = %q", handoff.RequiredCapability)
	}
	if firstStringFromMap(handoff.TargetRef, "id") != "1007" {
		t.Fatalf("fallback target lost: %+v", handoff.TargetRef)
	}
	if len(handoff.EvidenceRefs) == 0 {
		t.Fatalf("fallback evidence refs lost: %+v", handoff)
	}
	// A loop that never stored TargetRef still has server-held target
	// evidence: the latest observation's target_ref and the user-named
	// pointer are legal sources (the FS6 target evidence lives on the loop).
	observationTarget := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	observationTarget.TargetRef = nil
	observationTarget.LatestObservation = &agentloop.RecentObservation{
		Summary: map[string]any{"observation_id": "obs-1007", "target_ref": map[string]any{"kind": "track", "id": "1009"}},
	}
	observationPlan := s.freeStateInstrumentHandoffForTurn(context.Background(), observationTarget.OriginalIntent, nil, observationTarget, agentloop.FreeStateCapabilityBlocked)
	if !observationPlan.Reenter || firstStringFromMap(observationPlan.Handoff.TargetRef, "id") != "1009" {
		t.Fatalf("latest-observation target not used by the fallback: %+v", observationPlan.Handoff.TargetRef)
	}
	namedTarget := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	namedTarget.TargetRef = nil
	namedTarget.UserNamedTarget = "1011"
	namedPlan := s.freeStateInstrumentHandoffForTurn(context.Background(), namedTarget.OriginalIntent, nil, namedTarget, agentloop.FreeStateCapabilityBlocked)
	if !namedPlan.Reenter || firstStringFromMap(namedPlan.Handoff.TargetRef, "id") != "1011" {
		t.Fatalf("user-named target not used by the fallback: %+v", namedPlan.Handoff.TargetRef)
	}
	// Mix-only requests must keep the original capability boundary.
	for _, intent := range []string{"把鼓调亮一点", "加压缩", "让鼓更稳一点"} {
		mixLoop := handoffCapabilityBlockedLoop(intent)
		if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), mixLoop.OriginalIntent, nil, mixLoop, agentloop.FreeStateCapabilityBlocked); plan.Reenter {
			t.Fatalf("mix request %q was converted to an instrument handoff", intent)
		}
	}
	// No target, no conversion; a non-blocked status, no conversion.
	noTarget := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	noTarget.TargetRef = nil
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), noTarget.OriginalIntent, nil, noTarget, agentloop.FreeStateCapabilityBlocked); plan.Reenter {
		t.Fatal("target-less capability_blocked was converted")
	}
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), loop.OriginalIntent, nil, loop, agentloop.FreeStateNoCandidateFound); plan.Reenter {
		t.Fatal("non-capability_blocked status was converted")
	}
	// An active experiment owns its settle path.
	experimentLoop := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	experimentLoop.Experiment = &experiment.Turn{}
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), experimentLoop.OriginalIntent, nil, experimentLoop, agentloop.FreeStateCapabilityBlocked); plan.Reenter {
		t.Fatal("capability_blocked with an active experiment was converted")
	}
	// The model's own handoff decision is accepted as-is.
	modelLoop := handoffCapabilityBlockedLoop("帮我把鼓点音色改成808")
	modelLoop.Status = freeStateLoopStatusHandoff
	modelLoop.LatestDecision = &agentloop.FreeStateDecision{
		SchemaVersion: agentloop.FreeStateDecisionSchema, Status: agentloop.FreeStateHandoffStatus,
		EvidenceStatus: "insufficient", Summary: "confirmed target needs the preset face",
		Handoff: &agentloop.FreeStateHandoff{
			TargetRef: map[string]any{"kind": "track", "id": "1007"}, RequiredCapability: agentloop.FreeStateHandoffCapabilityInstrumentPreset,
		},
	}
	modelPlan := s.freeStateInstrumentHandoffForTurn(context.Background(), modelLoop.OriginalIntent, nil, modelLoop, agentloop.FreeStateHandoffStatus)
	if !modelPlan.Reenter || modelPlan.Handoff.RequiredCapability != agentloop.FreeStateHandoffCapabilityInstrumentPreset {
		t.Fatalf("model handoff not resolved: %+v", modelPlan)
	}
}

func TestRecordFreeStateDecisionHandoffTerminalizesLoop(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	s := New(nil, nil, nil)
	conversationID := "conversation-handoff-record"
	now := time.Now().UTC()
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-handoff-record", ConversationID: conversationID,
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: "帮我把鼓点音色改成808", ActiveIntent: "帮我把鼓点音色改成808",
		TargetRef: map[string]any{"kind": "track", "id": "1007"}, MaxCycles: 6, CreatedAt: now, UpdatedAt: now,
	})
	decision := &agentloop.FreeStateDecision{
		SchemaVersion: agentloop.FreeStateDecisionSchema, Status: agentloop.FreeStateHandoffStatus,
		EvidenceStatus: "insufficient", Summary: "confirmed target needs the preset face",
		Handoff: &agentloop.FreeStateHandoff{
			TargetRef:          map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
			EvidenceRefs:       []string{"obs-1007"},
			RequiredCapability: agentloop.FreeStateHandoffCapabilityInstrumentPreset,
			Reason:             "the confirmed drum track needs an 808 kit",
		},
	}
	loop, ok := s.recordFreeStateDecision(conversationID, agentloop.Result{
		GoalID: "goal-handoff-record", RunID: "run-handoff-record",
		Status: agentruntime.StatusCompleted, FreeStateDecision: decision,
	})
	if !ok {
		t.Fatal("handoff decision was not retained")
	}
	if loop.Status != freeStateLoopStatusHandoff {
		t.Fatalf("loop status = %q, want %q", loop.Status, freeStateLoopStatusHandoff)
	}
	if freeStateLoopActive(loop) || s.hasActiveFreeStateReasoningLoop(conversationID) {
		t.Fatal("handoff loop still reports active; a new user message must start a new loop")
	}
	if loop.LatestDecision == nil || loop.LatestDecision.Status != agentloop.FreeStateHandoffStatus ||
		loop.LatestDecision.Handoff == nil {
		t.Fatalf("latest handoff decision lost: %+v", loop.LatestDecision)
	}
	if firstStringFromMap(loop.TargetRef, "id") != "1007" {
		t.Fatalf("loop target not bound from the handoff: %+v", loop.TargetRef)
	}
}

func TestRecordFreeStateCapabilityBlockedHandoffPersistsConversion(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1007", "Drums")), nil)
	s.storeFreeStateLoop(handoffCapabilityBlockedLoop("帮我把鼓点音色改成808"))
	loop, _ := s.freeStateLoop("conversation-handoff-fallback")
	plan := s.freeStateInstrumentHandoffForTurn(context.Background(), loop.OriginalIntent, nil, loop, agentloop.FreeStateCapabilityBlocked)
	if !plan.Reenter || !plan.Converted {
		t.Fatal("narrow fallback did not produce a handoff")
	}
	handoff := plan.Handoff
	converted := s.recordFreeStateCapabilityBlockedHandoff(loop, handoff)
	if converted.Status != freeStateLoopStatusHandoff || freeStateLoopActive(converted) {
		t.Fatalf("converted loop shape = %+v", converted)
	}
	if converted.LatestDecision == nil || converted.LatestDecision.Status != agentloop.FreeStateHandoffStatus {
		t.Fatalf("converted decision shape = %+v", converted.LatestDecision)
	}
	if converted.LatestDecision.StopReason != "free_state_handoff_converted_from_capability_blocked" {
		t.Fatalf("conversion stop reason = %q", converted.LatestDecision.StopReason)
	}
	if converted.LatestDecision.Handoff == nil || converted.LatestDecision.Handoff.Validate() != nil {
		t.Fatalf("converted handoff payload invalid: %+v", converted.LatestDecision.Handoff)
	}
	// The conversion keeps the original boundary auditable.
	if len(converted.LatestDecision.Limitations) == 0 || !strings.Contains(converted.LatestDecision.Limitations[0], "capability_blocked") {
		t.Fatalf("conversion limitations lost: %+v", converted.LatestDecision.Limitations)
	}
	stored, _ := s.freeStateLoop("conversation-handoff-fallback")
	if stored.Status != freeStateLoopStatusHandoff {
		t.Fatalf("converted loop was not persisted: %+v", stored)
	}
}

func TestFreeStateHandoffToolContextContainsPresetTools(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	s := New(nil, nil, nil)
	handoffContext := map[string]any{
		"disable_free_state_reasoning": true,
		"free_state_handoff": map[string]any{
			"from_loop_id":        "loop-handoff-tools",
			"target_ref":          map[string]any{"kind": "track", "id": "1007"},
			"required_capability": agentloop.FreeStateHandoffCapabilityInstrumentPreset,
		},
	}
	// "把鼓调亮一点" is deliberately NOT a lexical preset request: the handoff
	// context alone must disclose the existing preset face.
	userText := "把鼓调亮一点"
	ordinary := s.agentLoopToolContext(agentModeDefault, userText, handoffContext)
	if agentLoopHasToolPrefix(ordinary.AllowedTools, "preset.") {
		t.Fatalf("fixture precondition: ordinary routing already arms preset tools: %v", ordinary.AllowedTools)
	}
	toolContext := s.freeStateHandoffToolContext(agentModeDefault, userText, handoffContext)
	for _, want := range []string{"preset.list", "preset.load", "preset.current", "track.list"} {
		if !containsToolName(toolContext.AllowedTools, want) {
			t.Fatalf("handoff tool context missing %q: %v", want, toolContext.AllowedTools)
		}
	}
	if !strings.Contains(toolContext.CatalogSummary, "preset.list") {
		t.Fatalf("handoff catalog summary does not disclose preset.list: %q", toolContext.CatalogSummary)
	}
}

// ---- 真装配：runAgentLoopChat 同回合重入 ------------------------------------

// freeStateHandoffFS6Closure builds a real closure at FS6 (target confirmed):
// project binding -> capacity -> project scan -> admitted round -> selected
// track target evidence + frontier -> closed dimension -> AdvancePhase.
func freeStateHandoffFS6Closure(t *testing.T, conversationID, projectUUID, projectRevision, intent string) audioclosure.State {
	t.Helper()
	now := time.Now().UTC()
	const candidateID = "candidate:handoff1206"
	const observationID = "obs_handoff_1206"
	state, err := audioclosure.Start(audioclosure.StartRequest{
		ClosureID: "closure_handoff_1206", ConversationID: conversationID,
		ProjectUUID: projectUUID, ProjectRevision: projectRevision,
		OriginalIntent: intent, Mode: audioclosure.ModeTreatment,
		Scope: audioclosure.Scope{Kind: "project", ID: projectUUID}, Now: now,
	})
	if err != nil {
		t.Fatalf("closure start: %v", err)
	}
	driver := audioclosure.Driver{}
	state, _, err = driver.AdmitRound(state, state.Revision, now)
	if err != nil {
		t.Fatalf("closure admit: %v", err)
	}
	for _, key := range []audioclosure.ObservationKey{
		{ProjectUUID: projectUUID, ProjectRevision: projectRevision, Scope: audioclosure.Scope{Kind: "project", ID: projectUUID}, TargetRef: "project", ViewIDs: []string{"mix.frequency_relationship"}},
		{ProjectUUID: projectUUID, ProjectRevision: projectRevision, Scope: audioclosure.Scope{Kind: "track", ID: "1007"}, TargetRef: "1007", ViewIDs: []string{"track.band_dynamics"}},
	} {
		id := "obs_handoff_scan"
		if key.TargetRef == "1007" {
			id = observationID
		}
		out, recErr := driver.RecordObservation(state, state.Revision, key, id, now)
		if recErr != nil {
			t.Fatalf("closure observation: %v", recErr)
		}
		state = out.State
	}
	state, _, err = driver.UpdateFrontier(state, state.Revision, audioclosure.HypothesisFrontier{
		CandidateID: candidateID,
		Candidates: []audioclosure.Candidate{{
			ID: candidateID, TrackIDs: []string{"1007"}, SourceObservationID: observationID,
			EvidenceRefs: []string{observationID},
		}},
	}, audioclosure.ActionabilityUnknown, now)
	if err != nil {
		t.Fatalf("closure frontier: %v", err)
	}
	state, err = driver.RecordDiagnosticRound(state, state.Revision, audioclosure.DiagnosticRoundRecord{
		SchemaVersion: "free_state_diagnostic_round.v1", RoundID: "r_handoff1206",
		PrimaryDimension: audioclosure.DimensionFrequencyOccupancy, PriorityReason: audioclosure.PriorityDefaultOrder,
		EvidenceStatus: audioclosure.RoundEvidenceReady, ProjectRevision: projectRevision,
		ViewsRequested: []string{"mix.frequency_relationship"},
	}, now)
	if err != nil {
		t.Fatalf("closure diagnostic round: %v", err)
	}
	state, err = driver.CompleteRound(state, state.Revision, now)
	if err != nil {
		t.Fatalf("closure complete round: %v", err)
	}
	state, err = driver.AdvancePhase(state, state.Revision, audioclosure.PhaseGuardEvidence{CapacityAssessed: true}, now)
	if err != nil {
		t.Fatalf("closure advance phase: %v", err)
	}
	if state.Phase != audioclosure.PhaseFS6TargetConfirmed {
		t.Fatalf("closure fixture phase = %s, want fs6_target_confirmed", state.Phase)
	}
	return state
}

const handoffE2EFreeStateJSON = `{"final":true,"reply":"目标轨已确认，交给普通音色面处理。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"the confirmed drum track needs an instrument preset","handoff":{"target_ref":{"kind":"track","id":"1007","label":"Drums"},"evidence_refs":["obs_handoff_1206"],"required_capability":"instrument_preset","reason":"retarget the confirmed drum track to an 808 kit"}},"tool_calls":[]}`

const handoffE2EPresetListJSON = `{"final":false,"reply":"先查这条轨实际用的乐器。","tool_calls":[{"tool":"preset.list","args":{"track_id":"1007"},"reason":"read the target track's actual instrument"}]}`

const handoffE2EFinalJSON = `{"final":true,"reply":"已把鼓点音色换成 808（bank 128 / preset 25），并回读确认。","tool_calls":[]}`

func TestRunAgentLoopChatReentersOrdinaryLoopForInstrumentHandoff(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-handoff-e2e"
	const projectUUID = "vitproj_handoff_e2e"
	const projectRevision = "3"
	const userText = "帮我把鼓点音色改成808"

	state := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1007", "Drums")), nil)
	if err := s.audioClosures.Create(state); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	now := time.Now().UTC()
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-handoff-e2e", ConversationID: conversationID,
		GoalID: "goal-handoff-e2e", RunID: "run-handoff-e2e",
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: userText, ActiveIntent: userText,
		TargetRef: map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		MaxCycles: 6, CreatedAt: now, UpdatedAt: now,
	})

	modelCalls := 0
	var prompts []string
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		prompts = append(prompts, body)
		switch {
		case strings.Contains(body, "neutral observation-and-family decision phase"):
			modelCalls++
			return handoffE2EFreeStateJSON
		case strings.Contains(body, "You are Ask Vit's DAW ReAct runtime"):
			modelCalls++
			if modelCalls == 2 {
				return handoffE2EPresetListJSON
			}
			return handoffE2EFinalJSON
		default:
			return `{"final":true,"reply":"unexpected prompt"}`
		}
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        userText,
		Context:        map[string]any{"conversation_id": conversationID},
	}, cfg)
	if !handled {
		t.Fatal("handoff turn was not handled")
	}
	if modelCalls < 3 {
		t.Fatalf("expected free-state + two ordinary model turns, got %d", modelCalls)
	}
	if strings.TrimSpace(resp.Error) != "" || resp.GoalStatus == string(agentruntime.StatusFailed) {
		t.Fatalf("handoff turn failed: status=%s stop=%s error=%q reply=%q", resp.GoalStatus, resp.StopReason, resp.Error, resp.Reply)
	}
	if !strings.Contains(resp.Reply, "808") {
		t.Fatalf("final reply is not the ordinary preset-face result: %q", resp.Reply)
	}
	for _, boundary := range []string{"能力边界", "capability_blocked", "capability boundary", "没有执行任何"} {
		if strings.Contains(resp.Reply, boundary) {
			t.Fatalf("free-state boundary leaked into the final reply (%q): %q", boundary, resp.Reply)
		}
	}
	receipt, ok := resp.WorkflowData["free_state_handoff"].(map[string]any)
	if !ok {
		t.Fatalf("workflow_data.free_state_handoff receipt missing: %+v", resp.WorkflowData)
	}
	if firstStringFromMap(receipt, "from_loop_id") != "loop-handoff-e2e" {
		t.Fatalf("receipt from_loop_id = %q", firstStringFromMap(receipt, "from_loop_id"))
	}
	if firstStringFromMap(receipt, "required_capability") != agentloop.FreeStateHandoffCapabilityInstrumentPreset {
		t.Fatalf("receipt required_capability = %q", firstStringFromMap(receipt, "required_capability"))
	}
	target := firstMapFromAny(receipt["target_ref"])
	if firstStringFromMap(target, "id") != "1007" {
		t.Fatalf("receipt target lost: %+v", target)
	}
	if receipt["converted_from_capability_blocked"] != false {
		t.Fatalf("model handoff misreported as converted: %+v", receipt)
	}
	// The preset face actually ran: the ordinary turn's first tool execution
	// is preset.list and the loop continued to the final reply.
	foundPresetList := false
	for _, row := range resp.ExecutedKernelReply {
		if strings.EqualFold(firstStringFromMap(row, "tool", "command_name"), "preset.list") {
			foundPresetList = true
		}
	}
	if !foundPresetList {
		t.Fatalf("preset.list did not execute on the re-entered ordinary loop: %+v", resp.ExecutedKernelReply)
	}
	// The ordinary prompt carried the handoff target discipline (no re-asking).
	ordinaryPrompt := ""
	for _, prompt := range prompts {
		if strings.Contains(prompt, "You are Ask Vit's DAW ReAct runtime") {
			ordinaryPrompt = prompt
			break
		}
	}
	if !strings.Contains(ordinaryPrompt, "Do not ask which track") ||
		!strings.Contains(ordinaryPrompt, "preset.list {track_id:") || !strings.Contains(ordinaryPrompt, "1007") {
		t.Fatalf("ordinary prompt lost the target handoff directive: %q", ordinaryPrompt)
	}
	// The durable loop is terminal handoff and no longer active.
	loop, ok := s.freeStateLoop(conversationID)
	if !ok || loop.Status != freeStateLoopStatusHandoff || freeStateLoopActive(loop) {
		t.Fatalf("durable loop shape after handoff = %+v", loop)
	}
}

// Narrow fallback through the real chat host: the fake model returns
// capability_blocked at FS6 with the loop target already confirmed; the server
// converts it to a handoff and still re-enters the ordinary loop.
func TestRunAgentLoopChatConvertsNarrowCapabilityBlockedToHandoff(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-handoff-fallback-e2e"
	const projectUUID = "vitproj_handoff_fallback_e2e"
	const projectRevision = "3"
	const userText = "帮我把鼓点音色改成808"

	state := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1007", "Drums")), nil)
	if err := s.audioClosures.Create(state); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	now := time.Now().UTC()
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-handoff-fallback-e2e", ConversationID: conversationID,
		GoalID: "goal-handoff-fallback-e2e", RunID: "run-handoff-fallback-e2e",
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: userText, ActiveIntent: userText,
		TargetRef:      map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		ObservationIDs: []string{"obs_handoff_1206"},
		MaxCycles:      6, CreatedAt: now, UpdatedAt: now,
	})

	modelCalls := 0
	const blockedJSON = `{"final":true,"reply":"当前自由态没有可用的音色工具。","free_state":{"schema_version":"free_state_decision.v1","status":"capability_blocked","evidence_status":"insufficient","summary":"no instrument tool in this phase"},"tool_calls":[]}`
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		switch {
		case strings.Contains(body, "neutral observation-and-family decision phase"):
			modelCalls++
			return blockedJSON
		case strings.Contains(body, "You are Ask Vit's DAW ReAct runtime"):
			modelCalls++
			if modelCalls == 2 {
				return handoffE2EPresetListJSON
			}
			return handoffE2EFinalJSON
		default:
			return `{"final":true,"reply":"unexpected prompt"}`
		}
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}

	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        userText,
		Context:        map[string]any{"conversation_id": conversationID},
	}, cfg)
	if !handled {
		t.Fatal("fallback handoff turn was not handled")
	}
	if modelCalls < 3 {
		t.Fatalf("expected free-state + two ordinary model turns, got %d", modelCalls)
	}
	if !strings.Contains(resp.Reply, "808") {
		t.Fatalf("fallback conversion did not deliver the ordinary result: %q (stop=%s)", resp.Reply, resp.StopReason)
	}
	if strings.Contains(resp.Reply, "能力边界") {
		t.Fatalf("capability boundary leaked after fallback conversion: %q", resp.Reply)
	}
	receipt, ok := resp.WorkflowData["free_state_handoff"].(map[string]any)
	if !ok || receipt["converted_from_capability_blocked"] != true {
		t.Fatalf("fallback conversion receipt wrong: %+v", resp.WorkflowData["free_state_handoff"])
	}
	loop, _ := s.freeStateLoop(conversationID)
	if loop.Status != freeStateLoopStatusHandoff {
		t.Fatalf("converted loop status = %q", loop.Status)
	}
}

// A failed ordinary loop is reported honestly: the response is a failure
// carrying the handoff receipt, the free-state boundary is not substituted for
// it, and the handoff is never re-entered a second time.
func TestRunAgentLoopChatReportsOrdinaryLoopFailureHonestly(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-handoff-failure"
	const projectUUID = "vitproj_handoff_failure"
	const projectRevision = "3"
	const userText = "帮我把鼓点音色改成808"

	state := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1007", "Drums")), nil)
	if err := s.audioClosures.Create(state); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	now := time.Now().UTC()
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-handoff-failure", ConversationID: conversationID,
		GoalID: "goal-handoff-failure", RunID: "run-handoff-failure",
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: userText, ActiveIntent: userText,
		TargetRef: map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		MaxCycles: 6, CreatedAt: now, UpdatedAt: now,
	})
	ordinaryPrompts := 0
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		if strings.Contains(body, "neutral observation-and-family decision phase") {
			return handoffE2EFreeStateJSON
		}
		if strings.Contains(body, "You are Ask Vit's DAW ReAct runtime") {
			ordinaryPrompts++
			return "this is not json at all"
		}
		return "this is not json at all"
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        userText,
		Context:        map[string]any{"conversation_id": conversationID},
	}, cfg)
	if !handled {
		t.Fatal("failing handoff turn was not handled")
	}
	if ordinaryPrompts < 1 {
		t.Fatalf("ordinary loop was never re-entered: %d prompts", ordinaryPrompts)
	}
	if resp.GoalStatus != string(agentruntime.StatusFailed) || strings.TrimSpace(resp.Error) == "" {
		t.Fatalf("ordinary loop failure was not reported honestly: status=%s stop=%s error=%q reply=%q",
			resp.GoalStatus, resp.StopReason, resp.Error, resp.Reply)
	}
	for _, claim := range []string{"已把", "换成 808", "已回读"} {
		if strings.Contains(resp.Reply, claim) {
			t.Fatalf("failed ordinary loop faked success (%q): %q", claim, resp.Reply)
		}
	}
	if strings.Contains(resp.Reply, "能力边界") {
		t.Fatalf("failed ordinary loop fell back to the free-state boundary: %q", resp.Reply)
	}
	receipt, ok := resp.WorkflowData["free_state_handoff"].(map[string]any)
	if !ok || firstStringFromMap(receipt, "ordinary_loop_status") == "" {
		t.Fatalf("failure receipt lost the ordinary loop outcome: %+v", resp.WorkflowData["free_state_handoff"])
	}
	// Exactly one re-entry: the free-state turn plus the ordinary loop's one
	// strengthened JSON repair. The handoff is never attempted twice.
	if ordinaryPrompts > 2 {
		t.Fatalf("ordinary loop was retried more than its single bounded repair: %d", ordinaryPrompts)
	}
}

// Mix-only requests keep the original capability boundary: no handoff, no
// ordinary re-entry, and the boundary face is still delivered.
func TestRunAgentLoopChatKeepsMixBoundaryWithoutInstrumentIntent(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-mix-boundary"
	const projectUUID = "vitproj_mix_boundary"
	const projectRevision = "3"
	const userText = "把鼓调亮一点"

	state := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1007", "Drums")), nil)
	if err := s.audioClosures.Create(state); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	now := time.Now().UTC()
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-mix-boundary", ConversationID: conversationID,
		GoalID: "goal-mix-boundary", RunID: "run-mix-boundary",
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: userText, ActiveIntent: userText,
		TargetRef: map[string]any{"kind": "track", "id": "1007", "label": "Drums"},
		MaxCycles: 6, CreatedAt: now, UpdatedAt: now,
	})
	modelCalls := 0
	const blockedJSON = `{"final":true,"reply":"当前自由态没有可用的音色工具。","free_state":{"schema_version":"free_state_decision.v1","status":"capability_blocked","evidence_status":"insufficient","summary":"no instrument tool in this phase"},"tool_calls":[]}`
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		modelCalls++
		return blockedJSON
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        userText,
		Context:        map[string]any{"conversation_id": conversationID},
	}, cfg)
	if !handled {
		t.Fatal("mix boundary turn was not handled")
	}
	if modelCalls != 1 {
		t.Fatalf("mix boundary unexpectedly re-entered the ordinary loop (%d model calls)", modelCalls)
	}
	if _, converted := resp.WorkflowData["free_state_handoff"]; converted {
		t.Fatalf("mix request produced a handoff receipt: %+v", resp.WorkflowData)
	}
	if !strings.Contains(resp.Reply, "能力边界") {
		t.Fatalf("mix request lost its capability boundary face: %q", resp.Reply)
	}
	loop, _ := s.freeStateLoop(conversationID)
	if loop.Status != "blocked" || loop.LatestDecision == nil || loop.LatestDecision.Status != agentloop.FreeStateCapabilityBlocked {
		t.Fatalf("mix boundary loop shape = %+v", loop)
	}
}
