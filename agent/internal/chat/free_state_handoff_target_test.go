package chat

// B2-A FIX-FREE-STATE-HANDOFF-TARGET-1 零栈测试：
//   - active_audition 契约（context + courseAuditions/auditionMaterials 服务端兜底）
//     与目标优先级：用户点名 > active_audition > DAW 选中；
//   - handoff 乐器守卫：只有含 Juicy SF / Surge XT 的轨才 handoff；音频/空轨
//     不重入、零写入、给解释/候选；窄兜底同样先做乐器检查；
//   - 普通 prompt 明确“用户指的是当前试听轨 X；用它；不要改指其它轨”；
//   - 有界重入：4 轮内不完成则返回最终解释、无 continuation、不出现“我还在继续处理”；
//   - s8 场景：试听轨 1131 不被 1059/1024 替代。

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/config"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/shadow"
)

// ---- fixtures ---------------------------------------------------------------

func b2aShadow(t *testing.T, tracks ...map[string]any) *shadow.Project {
	t.Helper()
	rows := make([]any, 0, len(tracks))
	for _, track := range tracks {
		rows = append(rows, track)
	}
	project := shadow.New(nil)
	project.Initialize(map[string]any{"status": "ok", "tracks": rows})
	return project
}

func b2aNewServer(t *testing.T, tracks ...map[string]any) *Server {
	t.Helper()
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	return New(nil, b2aShadow(t, tracks...), nil)
}

// b2aJuicyTrack is the real course shape: the instrument was mounted as a rack
// node ("材料试听·" tracks use rack nodes).
func b2aJuicyTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id": id, "track_name": name, "track_type": "hybrid", "vit_type": "midi",
		"plugins": []any{},
		"rack": map[string]any{"rack_item_id": "rack-" + id, "nodes": []any{map[string]any{
			"plugin_item_id": "pl-" + id,
			"plugin_name":    "juicysfplugin",
			"name":           "juicysfplugin",
			"type":           "vst",
			"is_instrument":  true,
			"identifier":     "VST3-juicysfplugin-8ae6639a-a9d34973",
		}}},
	}
}

func b2aSurgeTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id": id, "track_name": name, "track_type": "hybrid", "vit_type": "midi",
		"plugins": []any{map[string]any{
			"plugin_item_id": "pl-" + id,
			"plugin_name":    "Surge XT",
			"name":           "Surge XT",
			"type":           "vst",
			"is_instrument":  true,
			"identifier":     "VST3-Surge XT",
		}},
	}
}

// b2aAudioTrack is a material-audio audition track: an audio clip, no
// instrument.
func b2aAudioTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id": id, "track_name": name, "track_type": "audio", "vit_type": "audio",
		"plugins": []any{},
		"clips": []any{map[string]any{
			"clip_id": "clip-" + id, "clip_type": "audio",
			"file_path": "D:/design/assets/wav/contour-free-v2.wav",
		}},
	}
}

func b2aEmptyTrack(id, name string) map[string]any {
	return map[string]any{
		"track_id": id, "track_name": name, "track_type": "empty", "vit_type": "audio",
		"plugins": []any{}, "clips": []any{},
	}
}

func b2aActiveAuditionContext(trackID, clipID, sourceKind string) map[string]any {
	return map[string]any{
		freeStateActiveAuditionContextKey: map[string]any{
			"session_id": "material-audition-b2a", "ref": "contour-free-v2",
			"track_id": trackID, "clip_id": clipID, "source_kind": sourceKind, "is_playing": true,
		},
	}
}

func b2aHandoffLoop(target string) freeStateReasoningLoop {
	now := time.Now().UTC()
	return freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: "loop-b2a", ConversationID: "conversation-b2a",
		GoalID: "goal-b2a", RunID: "run-b2a",
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: "把这段音频音色改成小提琴", ActiveIntent: "把这段音频音色改成小提琴",
		TargetRef: map[string]any{"kind": "track", "id": target, "label": "selected"},
		MaxCycles: 6, CreatedAt: now, UpdatedAt: now,
	}
}

func b2aBlockedDecision() *agentloop.FreeStateDecision {
	return &agentloop.FreeStateDecision{
		SchemaVersion: agentloop.FreeStateDecisionSchema, Status: agentloop.FreeStateCapabilityBlocked,
		EvidenceStatus: "insufficient", Summary: "no instrument tool in this phase",
	}
}

func b2aHandoffDecision(targetID string) *agentloop.FreeStateDecision {
	return &agentloop.FreeStateDecision{
		SchemaVersion: agentloop.FreeStateDecisionSchema, Status: agentloop.FreeStateHandoffStatus,
		EvidenceStatus: "insufficient", Summary: "confirmed target needs the preset face",
		Handoff: &agentloop.FreeStateHandoff{
			TargetRef:          map[string]any{"kind": "track", "id": targetID, "label": "model-target"},
			EvidenceRefs:       []string{"obs-b2a"},
			RequiredCapability: agentloop.FreeStateHandoffCapabilityInstrumentPreset,
		},
	}
}

// ---- target priority --------------------------------------------------------

func TestB2AActiveAuditionTargetPriority(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"), b2aEmptyTrack("1024", "鼓"))
	ctx := map[string]any{"selected_track_id": "1024", "selected_track_name": "鼓"}
	ctx = mergeContext(ctx, b2aActiveAuditionContext("1131", "1134", "material_midi"))

	if target := s.freeStateTargetRef("把这段音频音色改成小提琴", "", ctx); firstStringFromMap(target, "id") != "1131" {
		t.Fatalf("active audition did not outrank the DAW selection: %+v", target)
	}
	// User-named track outranks the active audition.
	if target := s.freeStateTargetRef("把这段音频音色改成小提琴", "1059", ctx); firstStringFromMap(target, "id") != "1059" {
		t.Fatalf("user-named track did not outrank the active audition: %+v", target)
	}
	// Without active audition / naming, the DAW selection is the fallback.
	plain := map[string]any{"selected_track_id": "1024", "selected_track_name": "鼓"}
	if target := s.freeStateTargetRef("把这段音频音色改成小提琴", "", plain); firstStringFromMap(target, "id") != "1024" {
		t.Fatalf("DAW selection fallback lost: %+v", target)
	}
	// An incomplete context pointer is ignored (no track id = no target).
	if active, ok := freeStateActiveAuditionFromContext(map[string]any{
		freeStateActiveAuditionContextKey: map[string]any{"session_id": "s", "ref": "r"},
	}); ok || active.TrackID != "" {
		t.Fatalf("track-less active audition accepted: %+v ok=%t", active, ok)
	}
}

func TestB2AServerAuditionStateFallback(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"))
	now := time.Now().UTC()
	s.setCourseAuditionState(courseAuditionState{
		Ref: "contour-free-v2", SessionID: "session-b2a", SourceKind: "midi",
		TrackID: "1131", ClipID: "1134", IsPlaying: true, StartedAt: now,
	})
	// Deictic wording + server state (no B2-C context yet) resolves 1131.
	active, ok := s.freeStateActiveAuditionRef("把这段音频音色改成小提琴", nil)
	if !ok || active.TrackID != "1131" || active.Origin != "course_audition" || active.SourceKind != "midi" {
		t.Fatalf("course audition fallback failed: %+v ok=%t", active, ok)
	}
	// A stopped, non-deictic message does not hijack the target.
	s.markAllAuditionSessionsStopped()
	if _, ok := s.freeStateActiveAuditionRef("把鼓调亮一点", nil); ok {
		t.Fatal("stopped audition hijacked an unrelated message")
	}
	// A playing session is authoritative even without deictic wording.
	s.setCourseAuditionState(courseAuditionState{
		Ref: "contour-free-v2", SessionID: "session-b2a", SourceKind: "midi",
		TrackID: "1131", ClipID: "1134", IsPlaying: true, StartedAt: now.Add(time.Minute),
	})
	if active, ok := s.freeStateActiveAuditionRef("把鼓调亮一点", nil); !ok || active.TrackID != "1131" {
		t.Fatalf("playing audition not authoritative: %+v ok=%t", active, ok)
	}
	// Material audition state is the second fallback family.
	s2 := b2aNewServer(t, b2aAudioTrack("1131", "材料试听·contour-free-v2"))
	key := materialAuditionKey("uuid-b2a", "card-b2a", "node-b2a", materialSourceAudio, "contour-free-v2", "")
	s2.setLegameAuditionMaterialState(key, legameAuditionMaterialState{
		Key: key, SourceKind: materialSourceAudio, MaterialID: "contour-free-v2",
		TrackID: "1131", ClipID: "1134", IsPlaying: true,
	})
	active, ok = s2.freeStateActiveAuditionRef("把这段音频音色改成小提琴", nil)
	if !ok || active.TrackID != "1131" || active.Origin != "material_audition" || active.SourceKind != materialSourceAudio {
		t.Fatalf("material audition fallback failed: %+v ok=%t", active, ok)
	}
}

// ---- instrument guard -------------------------------------------------------

func TestB2AHandoffInstrumentGuardStates(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"), b2aSurgeTrack("1007", "Lead"),
		b2aAudioTrack("1099", "材料试听·contour-free-v2"), b2aEmptyTrack("1024", "鼓"))
	ctx := context.Background()

	juicy := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1131"}, false)
	if juicy.Kind != freeStateTrackInstrumentSupported || len(juicy.Instruments) == 0 {
		t.Fatalf("Juicy SF track not supported: %+v", juicy)
	}
	surge := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1007"}, false)
	if surge.Kind != freeStateTrackInstrumentSupported {
		t.Fatalf("Surge XT track not supported: %+v", surge)
	}
	audio := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1099"}, false)
	if audio.Kind != freeStateTrackInstrumentAudio {
		t.Fatalf("audio-only track not detected: %+v", audio)
	}
	// The audition source kind alone is enough: an audio excerpt keeps the
	// audio verdict even if a placeholder instrument node is mounted.
	audioBySource := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1131"}, true)
	if audioBySource.Kind != freeStateTrackInstrumentAudio {
		t.Fatalf("audio audition source did not force the audio verdict: %+v", audioBySource)
	}
	empty := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1024"}, false)
	if empty.Kind != freeStateTrackInstrumentEmpty {
		t.Fatalf("empty track not detected: %+v", empty)
	}
	if len(empty.Candidates) < 2 {
		t.Fatalf("empty-track candidate list lost instrument tracks: %+v", empty.Candidates)
	}
	missing := s.freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "9999"}, false)
	if missing.Kind != freeStateTrackInstrumentMissing {
		t.Fatalf("missing track not detected: %+v", missing)
	}
	// A shadow-less server cannot confirm the instrument: fail-honest unknown.
	if unknown := (&Server{}).freeStateHandoffTrackGuard(ctx, map[string]any{"kind": "track", "id": "1131"}, false); unknown.Kind != freeStateTrackInstrumentUnknown {
		t.Fatalf("unavailable project state must be unknown: %+v", unknown)
	}
}

func TestB2AHandoffTargetPriorityRejectsWrongTrack(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"), b2aJuicyTrack("1059", "上一轮 808"),
		b2aEmptyTrack("1024", "鼓"))
	loop := b2aHandoffLoop("1024")
	loop.LatestDecision = b2aHandoffDecision("1059") // stale model target
	plan := s.freeStateInstrumentHandoffForTurn(context.Background(), "把这段音频音色改成小提琴",
		b2aActiveAuditionContext("1131", "1134", "material_midi"), loop, agentloop.FreeStateHandoffStatus)
	if !plan.Reenter {
		t.Fatalf("supported audition target did not re-enter: %+v", plan)
	}
	if got := firstStringFromMap(plan.Handoff.TargetRef, "id"); got != "1131" {
		t.Fatalf("handoff target = %q, want active audition 1131 (not 1059/1024)", got)
	}
	if !plan.HasActive || plan.Active.TrackID != "1131" {
		t.Fatalf("active audition not carried on the plan: %+v", plan.Active)
	}
}

func TestB2ANarrowFallbackRequiresInstrumentTrack(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"), b2aAudioTrack("1099", "材料试听·音频"),
		b2aEmptyTrack("1024", "鼓"))
	// Instrument target: the narrow fallback converts.
	instrument := b2aHandoffLoop("1131")
	instrument.LatestDecision = b2aBlockedDecision()
	instrument.OriginalIntent = "帮我把鼓点音色改成808"
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), instrument.OriginalIntent, nil, instrument, agentloop.FreeStateCapabilityBlocked); !plan.Reenter || !plan.Converted {
		t.Fatalf("instrument-target fallback did not convert: %+v", plan)
	}
	// Audio target: not converted (the original boundary stands).
	audio := b2aHandoffLoop("1099")
	audio.LatestDecision = b2aBlockedDecision()
	audio.OriginalIntent = "把这段音频音色改成小提琴"
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), audio.OriginalIntent, nil, audio, agentloop.FreeStateCapabilityBlocked); plan.Reenter || plan.NoInstrument {
		t.Fatalf("audio target fallback must stay at the original boundary: %+v", plan)
	}
	// Empty target: not converted either.
	empty := b2aHandoffLoop("1024")
	empty.LatestDecision = b2aBlockedDecision()
	empty.OriginalIntent = "把鼓点音色改成808"
	if plan := s.freeStateInstrumentHandoffForTurn(context.Background(), empty.OriginalIntent, nil, empty, agentloop.FreeStateCapabilityBlocked); plan.Reenter {
		t.Fatalf("empty target fallback was converted: %+v", plan)
	}
}

func TestB2ANoInstrumentExplanationAndCandidates(t *testing.T) {
	s := b2aNewServer(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2"), b2aJuicyTrack("1059", "上一轮 808"),
		b2aAudioTrack("1099", "材料试听·音频"), b2aEmptyTrack("1024", "鼓"))
	// Audio excerpt: explanation, zero mutation, no re-entry.
	audioLoop := b2aHandoffLoop("1024")
	audioLoop.LatestDecision = b2aHandoffDecision("1099")
	audioPlan := s.freeStateInstrumentHandoffForTurn(context.Background(), "把这段音频音色改成小提琴",
		b2aActiveAuditionContext("1099", "1134", "material_audio"), audioLoop, agentloop.FreeStateHandoffStatus)
	if audioPlan.Reenter || !audioPlan.NoInstrument || audioPlan.Guard.Kind != freeStateTrackInstrumentAudio {
		t.Fatalf("audio handoff was not rejected by the guard: %+v", audioPlan)
	}
	audioResp := s.freeStateHandoffNoInstrumentResponse("conversation-b2a", "default", audioLoop, audioPlan)
	for _, want := range []string{"音频片段", "不是乐器预设能替换", "没有修改工程"} {
		if !strings.Contains(audioResp.Reply, want) {
			t.Fatalf("audio explanation missing %q: %q", want, audioResp.Reply)
		}
	}
	if audioResp.WorkflowData["mutation_performed"] != false || audioResp.GoalStatus != string(agentruntime.StatusCompleted) {
		t.Fatalf("audio explanation shape wrong: status=%s workflow=%+v", audioResp.GoalStatus, audioResp.WorkflowData)
	}
	if _, hasContinuation := audioResp.WorkflowData["continuation_id"]; hasContinuation {
		t.Fatalf("audio explanation scheduled a continuation: %+v", audioResp.WorkflowData)
	}
	// Empty track: candidates + ask which one.
	emptyLoop := b2aHandoffLoop("1024")
	emptyLoop.LatestDecision = b2aHandoffDecision("1024")
	emptyPlan := s.freeStateInstrumentHandoffForTurn(context.Background(), "把鼓点音色改成808", nil, emptyLoop, agentloop.FreeStateHandoffStatus)
	if emptyPlan.Reenter || !emptyPlan.NoInstrument || emptyPlan.Guard.Kind != freeStateTrackInstrumentEmpty {
		t.Fatalf("empty-target handoff was not rejected by the guard: %+v", emptyPlan)
	}
	emptyResp := s.freeStateHandoffNoInstrumentResponse("conversation-b2a", "default", emptyLoop, emptyPlan)
	for _, want := range []string{"没有可定位的", "当前含乐器的轨", "你想改哪一条"} {
		if !strings.Contains(emptyResp.Reply, want) {
			t.Fatalf("empty-target explanation missing %q: %q", want, emptyResp.Reply)
		}
	}
	candidates := freeStateMapRows(emptyResp.WorkflowData["tracks_with_instruments"])
	if len(candidates) < 2 {
		t.Fatalf("empty-target candidates lost: %+v", emptyResp.WorkflowData["tracks_with_instruments"])
	}
}

// ---- real assembly: s8 / audio / bounded ------------------------------------

// b2aPromptHandoffTrackID extracts the handoff track id the ordinary prompt
// teaches. The audition clause ("current audition track <id>") is the B2-A
// target-chain disclosure; the preset.list teaching below it is the same
// resolved id. The prompt is JSON-encoded, so quotes arrive escaped.
func b2aPromptHandoffTrackID(body string) string {
	for _, marker := range []string{"current audition track ", `preset.list {track_id:\"`} {
		index := strings.Index(body, marker)
		if index < 0 {
			continue
		}
		rest := body[index+len(marker):]
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		if end > 0 {
			return rest[:end]
		}
	}
	return ""
}

func b2aSeedHandoffLoop(s *Server, conversationID, loopID, userText, trackID string, observationIDs ...string) {
	s.storeFreeStateLoop(freeStateReasoningLoop{
		SchemaVersion: freeStateReasoningLoopSchema, LoopID: loopID, ConversationID: conversationID,
		GoalID: "goal-" + loopID, RunID: "run-" + loopID,
		Status: "observing", DecisionPhase: freeStatePhaseProcessorSelection,
		OriginalIntent: userText, ActiveIntent: userText,
		TargetRef:      map[string]any{"kind": "track", "id": trackID, "label": "selected"},
		ObservationIDs: append([]string(nil), observationIDs...),
		MaxCycles:      6, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	})
}

func TestB2AS8AuditionTrackWinsOverStaleSelection(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-b2a-s8"
	const projectUUID = "vitproj_b2a_s8"
	const projectRevision = "5"
	const userText = "把这段音频音色改成小提琴"
	const handoffJSON = `{"final":true,"reply":"目标已确认。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"confirmed audition target needs the preset face","handoff":{"target_ref":{"kind":"track","id":"1059","label":"上一轮 808"},"evidence_refs":["obs_handoff_1206"],"required_capability":"instrument_preset","reason":"stale model target"}},"tool_calls":[]}`

	closureState := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t,
		b2aJuicyTrack("1131", "材料试听·contour-free-v2"),
		b2aJuicyTrack("1059", "上一轮 808"),
		b2aEmptyTrack("1024", "鼓"),
	), nil)
	if err := s.audioClosures.Create(closureState); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	b2aSeedHandoffLoop(s, conversationID, "loop-b2a-s8", userText, "1024", "obs_handoff_1206")

	ordinaryCalls := 0
	executedTarget := ""
	var bodyHeads []string
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		head := body
		if len(head) > 160 {
			head = head[:160]
		}
		bodyHeads = append(bodyHeads, head)
		switch {
		case strings.Contains(body, "neutral observation-and-family decision phase"):
			return handoffJSON
		case strings.Contains(body, "You are Ask Vit's DAW ReAct runtime"):
			ordinaryCalls++
			executedTarget = b2aPromptHandoffTrackID(body)
			if executedTarget == "" {
				return `{"final":true,"reply":"NO_HANDOFF_TARGET_IN_PROMPT","tool_calls":[]}`
			}
			if ordinaryCalls == 1 {
				return fmt.Sprintf(`{"final":false,"reply":"先查试听轨的实际乐器。","tool_calls":[{"tool":"preset.list","args":{"track_id":"%s"}}]}`, executedTarget)
			}
			return fmt.Sprintf(`{"final":true,"reply":"已把材料试听轨 %s 的音色改成小提琴，并回读确认。","tool_calls":[]}`, executedTarget)
		}
		return `{"final":true,"reply":"unexpected prompt"}`
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	requestContext := mergeContext(map[string]any{"conversation_id": conversationID},
		b2aActiveAuditionContext("1131", "1134", "material_midi"))

	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID, Message: userText, Context: requestContext,
	}, cfg)
	if !handled {
		t.Fatal("s8 audition turn was not handled")
	}
	if ordinaryCalls < 2 {
		t.Fatalf("ordinary handoff loop did not run: %d model calls; status=%s stop=%s error=%q reply=%q bodies=%v",
			ordinaryCalls, resp.GoalStatus, resp.StopReason, resp.Error, resp.Reply, bodyHeads)
	}
	if executedTarget != "1131" {
		t.Fatalf("ordinary loop targeted %q, want the active audition track 1131 (not 1059/1024)", executedTarget)
	}
	if strings.TrimSpace(resp.Error) != "" || resp.GoalStatus == string(agentruntime.StatusFailed) {
		t.Fatalf("s8 turn failed: status=%s stop=%s error=%q reply=%q", resp.GoalStatus, resp.StopReason, resp.Error, resp.Reply)
	}
	if !strings.Contains(resp.Reply, "1131") || strings.Contains(resp.Reply, "NO_HANDOFF_TARGET_IN_PROMPT") {
		t.Fatalf("s8 final reply is not the audition-track result: %q", resp.Reply)
	}
	receipt, ok := resp.WorkflowData["free_state_handoff"].(map[string]any)
	if !ok {
		t.Fatalf("handoff receipt missing: %+v", resp.WorkflowData)
	}
	target := firstMapFromAny(receipt["target_ref"])
	if firstStringFromMap(target, "id") != "1131" {
		t.Fatalf("receipt target = %+v, want 1131", target)
	}
	audition := firstMapFromAny(receipt["active_audition"])
	if firstStringFromMap(audition, "track_id") != "1131" || firstStringFromMap(audition, "clip_id") != "1134" {
		t.Fatalf("receipt active_audition lost: %+v", audition)
	}
	executedPreset := false
	for _, row := range resp.ExecutedKernelReply {
		if strings.EqualFold(firstStringFromMap(row, "tool", "command_name"), "preset.list") {
			executedPreset = true
		}
	}
	if !executedPreset {
		t.Fatalf("preset.list did not execute on the audition track: %+v", resp.ExecutedKernelReply)
	}
}

func TestB2AAudioAuditionExplainsWithoutExecution(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-b2a-audio"
	const projectUUID = "vitproj_b2a_audio"
	const projectRevision = "5"
	const userText = "把这段音频音色改成小提琴"
	const handoffJSON = `{"final":true,"reply":"目标已确认。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"confirmed audition target needs the preset face","handoff":{"target_ref":{"kind":"track","id":"1099","label":"材料试听·contour-free-v2"},"evidence_refs":["obs_handoff_1206"],"required_capability":"instrument_preset","reason":"audio excerpt"}},"tool_calls":[]}`

	closureState := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t,
		b2aAudioTrack("1099", "材料试听·contour-free-v2"),
		b2aJuicyTrack("1059", "上一轮 808"),
	), nil)
	if err := s.audioClosures.Create(closureState); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	b2aSeedHandoffLoop(s, conversationID, "loop-b2a-audio", userText, "1024", "obs_handoff_1206")

	modelCalls := 0
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		modelCalls++
		if strings.Contains(body, "neutral observation-and-family decision phase") {
			return handoffJSON
		}
		return `{"final":true,"reply":"SHOULD_NOT_RUN_ORDINARY_LOOP"}`
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	requestContext := mergeContext(map[string]any{"conversation_id": conversationID},
		b2aActiveAuditionContext("1099", "1134", "material_audio"))

	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID, Message: userText, Context: requestContext,
	}, cfg)
	if !handled {
		t.Fatal("audio audition turn was not handled")
	}
	if modelCalls != 1 {
		t.Fatalf("audio handoff re-entered the ordinary loop (%d model calls)", modelCalls)
	}
	for _, want := range []string{"音频片段", "不是乐器预设能替换", "没有修改工程"} {
		if !strings.Contains(resp.Reply, want) {
			t.Fatalf("audio explanation missing %q: %q", want, resp.Reply)
		}
	}
	if strings.Contains(resp.Reply, "SHOULD_NOT_RUN_ORDINARY_LOOP") {
		t.Fatalf("audio handoff ran the ordinary loop: %q", resp.Reply)
	}
	if resp.WorkflowData["mutation_performed"] != false {
		t.Fatalf("audio explanation claims a mutation: %+v", resp.WorkflowData)
	}
	if _, hasContinuation := resp.WorkflowData["continuation_id"]; hasContinuation {
		t.Fatalf("audio explanation scheduled a continuation: %+v", resp.WorkflowData)
	}
}

func TestB2AEmptyTrackOffersCandidatesWithoutExecution(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-b2a-empty"
	const projectUUID = "vitproj_b2a_empty"
	const projectRevision = "5"
	const userText = "把鼓点音色改成808"
	const handoffJSON = `{"final":true,"reply":"目标已确认。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"confirmed empty target needs the preset face","handoff":{"target_ref":{"kind":"track","id":"1024","label":"鼓"},"evidence_refs":["obs_handoff_1206"],"required_capability":"instrument_preset","reason":"empty track"}},"tool_calls":[]}`

	closureState := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t,
		b2aEmptyTrack("1024", "鼓"),
		b2aJuicyTrack("1131", "材料试听·contour-free-v2"),
		b2aJuicyTrack("1059", "上一轮 808"),
	), nil)
	if err := s.audioClosures.Create(closureState); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	b2aSeedHandoffLoop(s, conversationID, "loop-b2a-empty", userText, "1024", "obs_handoff_1206")

	modelCalls := 0
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		modelCalls++
		if strings.Contains(body, "neutral observation-and-family decision phase") {
			return handoffJSON
		}
		return `{"final":true,"reply":"SHOULD_NOT_RUN_ORDINARY_LOOP"}`
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID, Message: userText,
		Context: map[string]any{"conversation_id": conversationID},
	}, cfg)
	if !handled {
		t.Fatal("empty-target turn was not handled")
	}
	if modelCalls != 1 {
		t.Fatalf("empty-target handoff re-entered the ordinary loop (%d model calls)", modelCalls)
	}
	for _, want := range []string{"没有可定位的", "当前含乐器的轨", "你想改哪一条"} {
		if !strings.Contains(resp.Reply, want) {
			t.Fatalf("empty-target explanation missing %q: %q", want, resp.Reply)
		}
	}
	if resp.WorkflowData["mutation_performed"] != false {
		t.Fatalf("empty-target explanation claims a mutation: %+v", resp.WorkflowData)
	}
}

func TestB2AHandoffBoundedNoContinuation(t *testing.T) {
	t.Setenv("VIT_ORCHESTRATION_STORE_PATH", "memory")
	conversationID := "conversation-b2a-bounded"
	const projectUUID = "vitproj_b2a_bounded"
	const projectRevision = "5"
	const userText = "把这段音频音色改成小提琴"
	const handoffJSON = `{"final":true,"reply":"目标已确认。","free_state":{"schema_version":"free_state_decision.v1","status":"handoff","evidence_status":"insufficient","summary":"confirmed target needs the preset face","handoff":{"target_ref":{"kind":"track","id":"1131","label":"材料试听·contour-free-v2"},"evidence_refs":["obs_handoff_1206"],"required_capability":"instrument_preset","reason":"bounded retarget probe"}},"tool_calls":[]}`

	closureState := freeStateHandoffFS6Closure(t, conversationID, projectUUID, projectRevision, userText)
	s := New(nil, b2aShadow(t, b2aJuicyTrack("1131", "材料试听·contour-free-v2")), nil)
	if err := s.audioClosures.Create(closureState); err != nil {
		t.Fatalf("seed closure: %v", err)
	}
	b2aSeedHandoffLoop(s, conversationID, "loop-b2a-bounded", userText, "1131", "obs_handoff_1206")

	ordinaryCalls := 0
	model, client := lessonWire2ScriptedLLM(t, func(body string) string {
		if strings.Contains(body, "neutral observation-and-family decision phase") {
			return handoffJSON
		}
		if strings.Contains(body, "You are Ask Vit's DAW ReAct runtime") {
			ordinaryCalls++
			return `{"final":false,"reply":"继续查。","tool_calls":[{"tool":"preset.list","args":{"track_id":"1131"}}]}`
		}
		return `{"final":true,"reply":"unexpected prompt"}`
	})
	s.llm = client
	cfg := config.EngineConfig{BaseURL: model.URL + "/v1", APIKey: "test", DefaultModel: "test"}
	requestContext := mergeContext(map[string]any{"conversation_id": conversationID},
		b2aActiveAuditionContext("1131", "1134", "material_midi"))
	resp, handled := s.runAgentLoopChat(context.Background(), conversationID, ChatRequest{
		ConversationID: conversationID, Message: userText, Context: requestContext,
	}, cfg)
	if !handled {
		t.Fatal("bounded turn was not handled")
	}
	if ordinaryCalls == 0 {
		t.Fatal("ordinary loop never ran")
	}
	if ordinaryCalls > freeStateHandoffMaxTurns {
		t.Fatalf("ordinary loop exceeded the bounded budget: %d calls", ordinaryCalls)
	}
	if strings.Contains(resp.Reply, "我还在继续处理") || strings.Contains(resp.Reply, "再说继续") {
		t.Fatalf("bounded handoff surfaced resumable wording: %q", resp.Reply)
	}
	if !strings.Contains(resp.Reply, "限定的") && !strings.Contains(resp.Reply, "没有完成") {
		t.Fatalf("bounded handoff did not return a final explanation: %q", resp.Reply)
	}
	if resp.WorkflowData["handoff_bounded_turns"] != freeStateHandoffMaxTurns {
		t.Fatalf("bounded marker missing: %+v", resp.WorkflowData)
	}
	if _, hasContinuation := resp.WorkflowData["continuation_id"]; hasContinuation {
		t.Fatalf("bounded handoff scheduled a continuation: %+v", resp.WorkflowData)
	}
	if s.goalHasLiveContinuationOwner("goal-loop-b2a-bounded") {
		t.Fatal("bounded handoff left a live durable continuation")
	}
	if status := s.harness.RuntimeStatus(resp.GoalID).Status; status != agentruntime.StatusCompleted {
		t.Fatalf("bounded handoff goal status = %s, want completed", status)
	}
	if resp.NeedsConfirmation || len(resp.InteractionRequests) > 0 {
		t.Fatalf("bounded handoff parked an interaction: %+v", resp.InteractionRequests)
	}
}
