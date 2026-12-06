package chat

import (
	"context"
	"fmt"
	"math"
	"strings"

	"vit-daw-agent/internal/actionworkflow"
	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/agentprotocol"
	"vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/experiment"
	"vit-daw-agent/internal/planner"
	agentruntime "vit-daw-agent/internal/runtime"
)

func (s *Server) handlePendingMixTickChat(ctx context.Context, conversationID string, req ChatRequest, mode string) (ChatResponse, bool) {
	// B12-2：mounted A/B 卡的判定席在确认面之前。卡片存活期间「选 A / 选 B /
	// 听不出差别 / 撤销这一步」是试听判定，不是新一轮微调指令——先于 pending
	// 候选与结算拒绝分支处理，否则判定会被当成「待确认单步」的第二次确认。
	// 卡片不在场时该分支直接落空，既有确认语义逐字零回退。
	if response, handled := s.handleMixTickAuditionChat(ctx, conversationID, req, mode); handled {
		return response, true
	}
	if s.freeStateRoundPendingSettlementForConversation(conversationID) {
		// The applied experiment round has spent its single mutation budget and
		// owes its settle report. Any mix-tick confirmation arriving now —
		// including the expired-interaction recovery rehydrating a consumed
		// candidate — is an illegal second mutation mid-round. Retire the
		// pending surface and answer truthfully; the settle continuation keeps
		// running on its own (S2e, 2026-08-28 121306/130901 smokes: re-approval
		// of the same interaction id re-routed a second execution).
		if candidate, ok := s.pendingMixTickForConversation(conversationID); ok {
			if s.logger != nil {
				s.logger.Info("[mix.tick.pending] refused confirmation mid-settlement round conversation=%s %s observation=%s",
					conversationID, pendingMixTickLogSummary(candidate), candidate.ObservationID)
			}
			s.expirePendingMixTick(conversationID)
			s.settlePendingMixTickDurable(conversationID, agentprotocol.PendingStatusRejected, "refused: the applied experiment round is pending settlement; a second mutation is illegal mid-round")
		}
		recoveredCandidate, hasRecoveredCandidate := pendingMixTickCandidateFromContext(req.Context)
		// A bare continue is the driver's parked-state resume, not an apply
		// confirmation: swallowing it here starves the owed round's drive
		// chain — after the recalibration judgment's settle refusal every
		// round-2 nudge answered this refusal and never reached an LLM turn
		// (2026-08-29 175049 smoke). The stale surface is already retired
		// above, so let the resume fall through to the free-state path.
		explicitApply := messageExplicitMixTickApply(req.Message) && !isContinueMessage(req.Message)
		if explicitApply || (hasRecoveredCandidate && recoveredCandidate.TrackID != "") {
			return ChatResponse{
				ConversationID: conversationID,
				AgentMode:      mode,
				Reply:          "当前实验轮已经执行过一次改动，正在等待基于改动后证据的结算报告；结算完成前不会再执行第二次改动。之前的待确认单步已作废，没有修改工程。",
				GoalStatus:     string(agentruntime.StatusWaitingContinue),
				StopReason:     "d1_settlement_pending_mix_tick_refused",
				Workflow:       "mix_tick",
				WorkflowData:   map[string]any{"mutation_performed": false, "refused_mid_settlement": true},
			}, true
		}
		return ChatResponse{}, false
	}
	candidate, ok := s.pendingMixTickForConversation(conversationID)
	if !ok {
		if recovered, recoveredOK := pendingMixTickCandidateFromContext(req.Context); recoveredOK {
			candidate, ok = recovered, true
			s.storePendingMixTickCandidate(conversationID, firstStringFromMap(req.Context, "goal_id"), firstStringFromMap(req.Context, "run_id"), candidate)
		}
	}
	if !ok {
		if isContinueMessage(req.Message) && s.hasActiveFreeStateReasoningLoop(conversationID) {
			return ChatResponse{}, false
		}
		if messageExplicitMixTickApply(req.Message) {
			if s != nil && s.logger != nil {
				s.logger.Info("[mix.tick.pending] explicit confirmation had no candidate conversation=%s message=%q", conversationID, req.Message)
			}
			if s != nil {
				s.emitAgentEvent(conversationID, AgentEvent{
					Type:     "mix_tick.confirmation.no_candidate",
					ItemType: "mix_tick",
					Status:   "missing",
					Title:    "没有待确认的混音单步",
					Body:     "收到了明确执行确认，但当前对话里没有可执行的混音单步候选。",
				})
			}
			return ChatResponse{
				ConversationID: conversationID,
				AgentMode:      mode,
				Reply:          "现在没有可执行的待确认混音动作。你可以让我重新观察，或者明确说要调整哪条轨道多少 dB。",
				// FIX-GOALSTATUS-FORGERY-SWEEP-1: nothing was executed (no
				// candidate), so no goal_status is claimed; the receipt is
				// exempt from the projection refill and the runtime goal
				// closure via receiptCarriesNoGoalStatus.
				GoalStatus: "",
				StopReason: "no_pending_mix_tick_candidate",
			}, true
		}
		return ChatResponse{}, false
	}
	confirmation := actionworkflow.ClassifyConfirmation(req.Message, true)
	switch {
	case confirmation.Kind == actionworkflow.DecisionRevision:
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] revision requested conversation=%s message=%q %s", conversationID, req.Message, pendingMixTickLogSummary(candidate))
		}
		s.transitionActivePendingCandidate(conversationID, "mix_tick", agentprotocol.PendingStatusRevisionRequested, req.Message)
		s.expirePendingMixTick(conversationID)
		return ChatResponse{}, false
	case confirmation.Kind == actionworkflow.DecisionFollowup || messageKeepsMixTickDiscussion(req.Message):
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] discussion continued without execution conversation=%s message=%q %s", conversationID, req.Message, pendingMixTickLogSummary(candidate))
		}
		return ChatResponse{}, false
	// CONFIRM-CHAT-1：自然否定（不用/不要/先不/不需要/算了…）与书面取消指令同
	// 路由。取消必须先于肯定是判定，且"不要"必须在"要"之前被吃掉。
	case confirmation.Kind == actionworkflow.DecisionReject || messageNaturalMixTickCancel(req.Message):
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] rejected conversation=%s message=%q %s", conversationID, req.Message, pendingMixTickLogSummary(candidate))
		}
		s.transitionActivePendingCandidate(conversationID, "mix_tick", agentprotocol.PendingStatusRejected, "user rejected pending mix tick")
		s.completeAnsweredMixTickParks(conversationID, candidate)
		s.expirePendingMixTick(conversationID)
		return ChatResponse{
			ConversationID: conversationID,
			AgentMode:      mode,
			Reply:          "已取消这条待确认混音单步，没有执行任何工程修改。",
			GoalStatus:     "completed",
			StopReason:     "mix_tick_rejected",
		}, true
	case messageClearlyShiftsMixTickContext(req.Message):
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] expired on context shift conversation=%s message=%q %s", conversationID, req.Message, pendingMixTickLogSummary(candidate))
		}
		s.expirePendingMixTick(conversationID)
		return ChatResponse{}, false
	// CONFIRM-CHAT-1：自然肯定（需要/要/好的/好/行/是的/对/嗯/没问题…）与书面
	// 明确指令同路由——系统问句用「需要」发问，就必须认「需要」作答。
	case confirmation.Kind == actionworkflow.DecisionAccept || messageNaturalMixTickApproval(req.Message):
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] explicit confirmation routed conversation=%s message=%q %s observation=%s", conversationID, req.Message, pendingMixTickLogSummary(candidate), candidate.ObservationID)
		}
		s.transitionActivePendingCandidate(conversationID, "mix_tick", agentprotocol.PendingStatusAccepted, "user confirmed pending mix tick")
		s.completeAnsweredMixTickParks(conversationID, candidate)
		if s != nil {
			s.emitAgentEvent(conversationID, AgentEvent{
				Type:     "mix_tick.confirmation.routed",
				ItemType: "mix_tick",
				Status:   "running",
				Title:    "正在执行已确认的混音单步",
				Body:     "已收到明确确认，正在通过 mix.propose_tick -> mix.apply_tick 执行：" + pendingMixTickHumanSummary(candidate) + "。",
				Payload:  pendingMixTickEventPayload(candidate, candidate.ObservationID),
			})
		}
		return s.executePendingMixTickCandidate(ctx, conversationID, req, mode, candidate), true
	// 歧义面：CONFIRM-CHAT-1 新增两类「读不懂但不是新请求」的作答——问句复述
	// （要不要/是否/可不可以…）与极短应答（≤6 字、无动作/目标词、无数字英文）。
	// 两者都保持歧义停止原因与中文追问，并按 B6「卡必须在场」把可应答卡重新立
	// 起来。messageAmbiguousMixTickApproval 这一支在本 switch 里已基本被前面的
	// 必然是分支接走（可以/好/行/需要/ok/yes），保留它只为 plugin_prep 等同一谓
	// 词的其他调用面逐字零回退。
	case messageAmbiguousMixTickApproval(req.Message) || messageEchoesMixTickConfirmQuestion(req.Message) || messageBareShortPendingReply(req.Message):
		if s != nil && s.logger != nil {
			observed := "ambiguous"
			switch {
			case messageEchoesMixTickConfirmQuestion(req.Message):
				observed = "question_echo"
			case messageBareShortPendingReply(req.Message):
				observed = "unreadable_short_reply"
			}
			s.logger.Info("[mix.tick.pending] ambiguous confirmation held conversation=%s kind=%s message=%q %s", conversationID, observed, req.Message, pendingMixTickLogSummary(candidate))
		}
		hold := ChatResponse{
			ConversationID: conversationID,
			AgentMode:      mode,
			Reply:          mixTickPendingHoldReply(candidate, req.Message),
			GoalStatus:     "completed",
			StopReason:     "ambiguous_mix_tick_confirmation",
		}
		return s.attachPendingMixTickAnswerCard(hold, conversationID, firstStringFromMap(req.Context, "goal_id"), firstStringFromMap(req.Context, "run_id"), candidate), true
	default:
		if s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.pending] expired on context shift conversation=%s message=%q %s", conversationID, req.Message, pendingMixTickLogSummary(candidate))
		}
		s.expirePendingMixTick(conversationID)
		return ChatResponse{}, false
	}
}

func pendingMixTickCandidateFromContext(ctx map[string]any) (agentloop.PendingMixTickCandidate, bool) {
	if len(ctx) == 0 {
		return agentloop.PendingMixTickCandidate{}, false
	}
	raw := firstMapFromAny(ctx["pending_mix_tick_candidate"])
	if len(raw) == 0 {
		return agentloop.PendingMixTickCandidate{}, false
	}
	candidate := agentloop.PendingMixTickCandidate{
		Operation:     firstStringFromMap(raw, "operation", "action_kind"),
		TrackID:       firstStringFromMap(raw, "track_id"),
		ObservationID: firstStringFromMap(raw, "observation_id"),
		Status:        "pending_confirmation",
		Evidence:      firstMapFromAny(raw["evidence"]),
		Fingerprint:   firstMapFromAny(raw["fingerprint"]),
	}
	// Typed pending events keep the candidate action under typed_state when the
	// durable interaction payload is reconstructed. Recover those fields before
	// validation; payload recovery itself is a continuation boundary, so the
	// optional pre-context fingerprint is not available and must not cause a
	// false expiry (the live project/target checks still run).
	typedState := firstMapFromAny(raw["typed_state"])
	action := firstMapFromAny(typedState["candidate_action"])
	if len(action) > 0 {
		candidate.Operation = firstNonEmpty(candidate.Operation, firstStringFromMap(action, "operation", "action_kind"))
		candidate.TrackID = firstNonEmpty(candidate.TrackID, firstStringFromMap(action, "track_id"))
		candidate.ObservationID = firstNonEmpty(candidate.ObservationID, firstStringFromMap(action, "observation_id"))
		candidate.Evidence = firstNonEmptyMap(candidate.Evidence, firstMapFromAny(action["evidence"]))
	}
	if len(candidate.Evidence) == 0 {
		candidate.Evidence = firstMapFromAny(typedState["candidate_action"])
	}
	if value, ok := raw["delta_db"].(float64); ok {
		candidate.DeltaDB = value
	}
	if candidate.Operation == "" {
		candidate.Operation = "track_gain_adjust"
	}
	candidate.ExpiresAfterContextChange = false
	return candidate, candidate.TrackID != "" && candidate.ObservationID != ""
}

func (s *Server) executePendingMixTickCandidate(ctx context.Context, conversationID string, req ChatRequest, mode string, candidate agentloop.PendingMixTickCandidate) ChatResponse {
	if err := s.validatePendingMixTickCandidate(ctx, candidate); err != nil {
		if s != nil && s.logger != nil {
			s.logger.Warn("[mix.tick.pending] candidate validation failed conversation=%s %s err=%v", conversationID, pendingMixTickLogSummary(candidate), err)
		}
		s.expirePendingMixTick(conversationID)
		s.settlePendingMixTickDurable(conversationID, agentprotocol.PendingStatusFailed, "pending mix tick candidate validation failed: "+err.Error())
		// RECEIPT-VOCAB-ALIGN-1（裁定 2026-11-21）：验证拒绝=决定未执行，
		// completed 与 Error 同卷属自相矛盾违例；goal_status 对齐 failed。
		return ChatResponse{
			ConversationID: conversationID,
			AgentMode:      mode,
			Reply:          "刚才那条待确认混音动作已经不可执行：" + err.Error() + "。你可以让我重新观察后再生成一个新的小步建议。",
			GoalStatus:     string(agentruntime.StatusFailed),
			StopReason:     "expired_pending_mix_tick_candidate",
			Error:          err.Error(),
		}
	}
	// FAM3-S1 pan: the first non-PluginBound domain row after track_gain gets
	// its own native dispatch arm. Without it a pan admission falls through to
	// executeD1TrackGain, whose kind guard honestly blocks the pan candidate.
	if loop, ok := s.freeStateLoop(conversationID); ok && loop.Experiment != nil && loop.Experiment.Admission.IsD1S1() {
		if spec, ok := experiment.D1S1DomainSpecFor(loop.Experiment.Admission); ok && !spec.WriteBinding.PluginBound && spec.ActionKind == d1PanKind {
			if response, handled := s.executeD1TrackPan(ctx, conversationID, req, candidate); handled {
				s.expirePendingMixTick(conversationID)
				s.settlePendingMixTickDurable(conversationID, agentprotocol.PendingStatusCommitted, "executed by D1-S1 "+spec.ActionDomain+" chain")
				return response
			}
		}
	}
	// D2-1 static_eq and every later PluginBound domain row: dispatch the same
	// durable D1-S1 execution chain by the admitted action domain's table row.
	// track_gain keeps its original path byte-identical.
	if loop, ok := s.freeStateLoop(conversationID); ok && loop.Experiment != nil && loop.Experiment.Admission.IsD1S1() {
		if spec, ok := experiment.D1S1DomainSpecFor(loop.Experiment.Admission); ok && spec.WriteBinding.PluginBound {
			if response, handled := s.executeD1StaticEQ(ctx, conversationID, req, candidate); handled {
				s.expirePendingMixTick(conversationID)
				s.settlePendingMixTickDurable(conversationID, agentprotocol.PendingStatusCommitted, "executed by D1-S1 "+spec.ActionDomain+" chain")
				return response
			}
		}
	}
	if response, handled := s.executeD1TrackGain(ctx, conversationID, req, candidate); handled {
		s.expirePendingMixTick(conversationID)
		s.settlePendingMixTickDurable(conversationID, agentprotocol.PendingStatusCommitted, "executed by D1-S1 track_gain chain")
		return response
	}
	projectPath := projectPathFromChatContext(req.Context)
	goal := s.beginChatGoal(conversationID, req.Message, req.Context)
	toolContext := s.agentLoopToolContext(mode, req.Message, req.Context)
	exec := executor.New(s.harness)
	var executed []map[string]any
	runTool := func(call planner.ToolCall, confirmed bool) (executor.Result, error) {
		out, err := exec.RunToolCall(ctx, executor.Input{
			GoalID:    goal.GoalID,
			RunID:     goal.RunID,
			ToolCall:  call,
			Context:   req.Context,
			Confirmed: confirmed,
			Source:    "pending_mix_tick_confirmation",
		})
		executed = append(executed, agentLoopExecutionRecord(out))
		return out, err
	}
	proposeArgs := map[string]any{
		"operation":      candidate.Operation,
		"track_id":       candidate.TrackID,
		"observation_id": candidate.ObservationID,
		"evidence":       candidate.Evidence,
	}
	if strings.EqualFold(candidate.Operation, "track_pan_set") {
		if candidate.TargetPan != nil {
			proposeArgs["pan"] = *candidate.TargetPan
		}
	} else if strings.EqualFold(candidate.Operation, "track_pan_adjust") {
		proposeArgs["delta_pan"] = candidate.DeltaPan
	} else {
		proposeArgs["delta_db"] = candidate.DeltaDB
	}
	propose, err := runTool(planner.ToolCall{
		ID:     "propose_pending_mix_tick",
		Tool:   "mix.propose_tick",
		Args:   proposeArgs,
		Reason: "propose the pending confirmed mix tick",
	}, false)
	if err != nil || resultFailed(propose) {
		if s != nil && s.logger != nil {
			s.logger.Warn("[mix.tick.pending] propose failed conversation=%s %s err=%v result_error=%s", conversationID, pendingMixTickLogSummary(candidate), err, propose.Error)
		}
		return pendingMixTickErrorResponse(conversationID, mode, "生成待执行混音 tick 失败", propose, err, executed)
	}
	tickID := cleanContextText(propose.Result["tick_id"])
	if tickID == "" {
		if s != nil && s.logger != nil {
			s.logger.Warn("[mix.tick.pending] propose returned no tick_id conversation=%s %s", conversationID, pendingMixTickLogSummary(candidate))
		}
		return pendingMixTickErrorResponse(conversationID, mode, "生成待执行混音 tick 失败：没有 tick_id", propose, nil, executed)
	}
	// B12-2 时序：apply 之前先渲染 before（当前态），apply 之后渲染 after——
	// 与 D1 同序。整段由 runMixTickAuditionBracket 单点表达，故「before 先于
	// mutation 提交」是结构性质；任一步失败都 fail-open 降级回文本确认，绝不
	// 阻塞用户已确认的这一小步（卡面 ①③④）。
	var apply executor.Result
	auditionPlan := newMixTickAuditionPlan(conversationID, goal.GoalID, goal.RunID, projectPath, tickID, candidate,
		s.mixTickAuditionLiveRevision(ctx),
		func() string {
			return firstNonEmpty(
				firstStringFromMap(apply.Result, "after_revision", "applied_revision", "project_revision"),
				s.mixTickAuditionLiveRevision(ctx),
			)
		})
	audition, _ := s.runMixTickAuditionBracket(ctx, auditionPlan, func() error {
		apply, err = runTool(planner.ToolCall{
			ID:     "apply_pending_mix_tick",
			Tool:   "mix.apply_tick",
			Args:   map[string]any{"tick_id": tickID, "track_id": candidate.TrackID},
			Reason: "apply the confirmed pending mix tick",
		}, true)
		if err != nil {
			return err
		}
		if resultFailed(apply) {
			return fmt.Errorf("%s", firstNonEmpty(apply.Error, "mix tick apply failed"))
		}
		return nil
	})
	if err != nil || resultFailed(apply) {
		if s != nil && s.logger != nil {
			s.logger.Warn("[mix.tick.pending] apply failed conversation=%s %s tick=%s err=%v result_error=%s", conversationID, pendingMixTickLogSummary(candidate), tickID, err, apply.Error)
		}
		return pendingMixTickErrorResponse(conversationID, mode, "执行混音 tick 失败", apply, err, executed)
	}
	auditionEntry := mixTickAuditionEntryFor(req, audition)
	observeArgs := map[string]any{
		"track_id":             candidate.TrackID,
		"scope":                firstNonEmpty(cleanContextText(candidate.Fingerprint["target_scope"]), "selected_track"),
		"project_context":      true,
		"observation_only":     true,
		"disclosure":           "digest_catalog",
		"goal_text":            req.Message,
		"previous_observation": candidate.ObservationID,
		"mix_session_id":       firstNonEmpty(cleanContextText(candidate.Fingerprint["mix_session_id"]), "mix_"+goal.GoalID),
	}
	if strings.TrimSpace(observeArgs["scope"].(string)) == "" {
		observeArgs["scope"] = "selected_track"
	}
	observe, err := runTool(planner.ToolCall{
		ID:     "reobserve_after_mix_tick",
		Tool:   preferredMixObservationTool(toolContext.AllowedTools),
		Args:   observeArgs,
		Reason: "re-observe after applying the confirmed mix tick",
	}, true)
	if err != nil || resultFailed(observe) {
		if s != nil && s.logger != nil {
			s.logger.Warn("[mix.tick.pending] reobserve failed conversation=%s %s tick=%s err=%v result_error=%s", conversationID, pendingMixTickLogSummary(candidate), tickID, err, observe.Error)
		}
		s.expirePendingMixTick(conversationID)
		reply := pendingMixTickReport(candidate, propose, apply, observe, "已执行，但重新观察失败。你仍然可以用项目撤销或 mix.rollback_tick 回滚。")
		reply = appendMixTickAuditionClause(reply, auditionEntry)
		return ChatResponse{
			ConversationID:      conversationID,
			AgentMode:           mode,
			GoalID:              goal.GoalID,
			RunID:               goal.RunID,
			Reply:               reply,
			ExecutedKernelReply: executed,
			ProjectResultCards:  projectResultCardsFromExecutedWithAB(executed, observe),
			GoalStatus:          "completed",
			StopReason:          "mix_tick_applied_reobserve_failed",
			ProjectHistory:      s.harness.ProjectHistorySummaryForProject(ctx, goal.GoalID, projectPath),
		}
	}
	s.expirePendingMixTick(conversationID)
	s.transitionActivePendingCandidate(conversationID, "mix_tick", agentprotocol.PendingStatusCommitted, "pending mix tick applied and reobserved")
	nextCandidate, hasNext := nextPendingMixTickCandidateFromReobserve(conversationID, goal.GoalID, goal.RunID, candidate, observe)
	nextSuffix := ""
	if hasNext {
		s.storePendingMixTickCandidate(conversationID, goal.GoalID, goal.RunID, nextCandidate)
		nextSuffix = pendingMixTickNextCandidateSuffix(nextCandidate)
	}
	if s != nil && s.logger != nil {
		s.logger.Info("[mix.tick.pending] applied and reobserved conversation=%s %s tick=%s", conversationID, pendingMixTickLogSummary(candidate), tickID)
	}
	return ChatResponse{
		ConversationID:      conversationID,
		AgentMode:           mode,
		GoalID:              goal.GoalID,
		RunID:               goal.RunID,
		Reply:               appendMixTickAuditionClause(pendingMixTickReport(candidate, propose, apply, observe, nextSuffix), auditionEntry),
		ExecutedKernelReply: executed,
		ProjectResultCards:  projectResultCardsFromExecutedWithAB(executed, observe),
		Artifacts:           artifactSummariesFromExecuted(executed),
		GoalStatus:          "completed",
		GoalSummary:         req.Message,
		CompletedSteps:      3,
		StopReason:          "mix_tick_applied_reobserved",
		Workflow:            "mix_tick",
		WorkflowData:        mergeContext(map[string]any{"mutation_performed": true}, map[string]any{"mix_tick_audition": mixTickAuditionProtocolStamp(audition)}),
		ProjectHistory:      s.harness.ProjectHistorySummaryForProject(ctx, goal.GoalID, projectPath),
	}
}

func (s *Server) pendingMixTickForConversation(conversationID string) (agentloop.PendingMixTickCandidate, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return agentloop.PendingMixTickCandidate{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	candidate, ok := s.pendingMixTicks[conversationID]
	if !ok || !strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
		return agentloop.PendingMixTickCandidate{}, false
	}
	return candidate, true
}

// completeAnsweredMixTickParks closes the durable waiting_confirmation parks
// bound to the mix-tick candidate whose confirmation was just answered on the
// chat-message surface, by routing the same completion bridge the
// interaction-respond surface uses (completePendingInteractionContinuation).
// Without this, an answered confirmation executed from the chat surface left
// its park behind as a non-terminal waiting_interaction continuation, which
// the restart-idempotency check then resurrected (2026-08-30 S3h8 smoke: the
// round-2 proposal park; round 1 stayed clean only because its confirmation
// arrived through the respond surface). Unanswered parks keep waiting.
func (s *Server) completeAnsweredMixTickParks(conversationID string, candidate agentloop.PendingMixTickCandidate) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return
	}
	s.mu.Lock()
	var answered []PendingInteraction
	for _, item := range s.durableContinuations {
		if item.ConversationID != conversationID || item.Status != ContinuationWaitingInteraction {
			continue
		}
		if !mixTickParkBoundToCandidate(item.PendingInteraction, candidate) {
			continue
		}
		answered = append(answered, PendingInteraction{
			ID:             firstStringFromMap(item.PendingInteraction, "interaction_id"),
			ConversationID: item.ConversationID, GoalID: item.GoalID, RunID: item.RunID,
		})
	}
	s.mu.Unlock()
	for _, interaction := range answered {
		if interaction.ID == "" {
			continue
		}
		if s.logger != nil {
			s.logger.Info("[mix.tick.pending] answered confirmation closed park conversation=%s interaction=%s continuation_goal=%s", conversationID, interaction.ID, interaction.GoalID)
		}
		s.completePendingInteractionContinuation(interaction)
	}
}

// mixTickParkBoundToCandidate reports whether a parked pending_interaction is
// the answerable confirmation face of this exact candidate: a
// waiting_confirmation park whose carried request matches the candidate's
// observation and target track. A different candidate's park, a park with no
// answerable request, or any other waiting shape is not this confirmation's
// to close.
func mixTickParkBoundToCandidate(park map[string]any, candidate agentloop.PendingMixTickCandidate) bool {
	if !strings.EqualFold(strings.TrimSpace(firstStringFromMap(park, "status")), string(agentruntime.StatusWaitingConfirmation)) {
		return false
	}
	if strings.TrimSpace(firstStringFromMap(park, "interaction_id")) == "" {
		return false
	}
	for _, row := range mapRowsFromAny(park["requests"]) {
		payload := firstNonEmptyMap(firstMapFromAny(row["payload"]), firstMapFromAny(row["data"]), row)
		if firstStringFromMap(payload, "observation_id") == strings.TrimSpace(candidate.ObservationID) &&
			firstStringFromMap(payload, "track_id") == strings.TrimSpace(candidate.TrackID) {
			return true
		}
	}
	return false
}

func (s *Server) expirePendingMixTick(conversationID string) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pendingMixTicks, conversationID)
}

// settlePendingMixTickDurable closes the durable pending record behind an
// in-memory expiry. Without this, drained continuations keep projecting the
// consumed confirmation as a waiting interaction, and drivers re-approve the
// expired interaction, which recovers and re-routes a candidate whose
// experiment budget is already spent.
func (s *Server) settlePendingMixTickDurable(conversationID, status, reason string) {
	if s == nil || strings.TrimSpace(conversationID) == "" || s.pendingManager == nil {
		return
	}
	for _, candidate := range s.pendingManager.ActiveForConversation(conversationID) {
		if candidate.Source.LegacyKind != "PendingMixTickCandidate" && candidate.Source.LegacySchema != "mix_tick.pending.v0" {
			continue
		}
		s.pendingManager.Transition(candidate.ID, status, reason)
	}
}

func (s *Server) storePendingMixTickCandidate(conversationID, goalID, runID string, candidate agentloop.PendingMixTickCandidate) {
	s.storePendingMixTickCandidateForMode(conversationID, goalID, runID, candidate, false)
}

// storePendingMixTickCandidateForMode branches the pending surface's display
// wording by the authority mode the candidate is stored under (B6 缺陷③）：
// manual confirmation keeps the「等待你确认」promise; full_project_access —
// where the improvement-proposal route applies the tick immediately without a
// confirmation card (user-ruled correct behavior, 2026-09-11 改判) — must not
// promise a confirmation wait it will never hold.
func (s *Server) storePendingMixTickCandidateForMode(conversationID, goalID, runID string, candidate agentloop.PendingMixTickCandidate, autoApply bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" || !strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
		return
	}
	s.mu.Lock()
	if s.pendingMixTicks == nil {
		s.pendingMixTicks = map[string]agentloop.PendingMixTickCandidate{}
	}
	s.pendingMixTicks[conversationID] = candidate
	s.mu.Unlock()
	s.upsertPendingCandidate(candidate.ToPendingCandidate(conversationID, goalID, runID, ""))
	if s.logger != nil {
		s.logger.Info("[mix.tick.pending] stored conversation=%s goal=%s run=%s %s observation=%s",
			conversationID, goalID, runID, pendingMixTickLogSummary(candidate), candidate.ObservationID)
	}
	s.emitAgentEvent(conversationID, AgentEvent{
		Type:     "mix_tick.pending",
		GoalID:   goalID,
		RunID:    runID,
		ItemType: "mix_tick",
		Status:   "pending_confirmation",
		Title:    pendingMixTickEventTitleForMode(autoApply),
		Body:     pendingMixTickEventBodyForMode(candidate, autoApply),
		Payload:  typedPendingPayload(pendingMixTickEventPayloadForMode(candidate, candidate.ObservationID, autoApply), candidate.ToPendingCandidate(conversationID, goalID, runID, "")),
	})
}

func (s *Server) validatePendingMixTickCandidate(ctx context.Context, candidate agentloop.PendingMixTickCandidate) error {
	switch strings.TrimSpace(candidate.Operation) {
	case "track_gain_adjust", "track_pan_adjust", "track_pan_set", d1StaticEQKind, d1BroadbandCompressionKind:
	default:
		return fmt.Errorf("v1 只支持 track_gain_adjust, track_pan_adjust, track_pan_set, static_eq_band_adjust, broadband_threshold_adjust")
	}
	if strings.TrimSpace(candidate.TrackID) == "" {
		return fmt.Errorf("缺少 track_id")
	}
	switch strings.TrimSpace(candidate.Operation) {
	case "track_gain_adjust":
		if candidate.DeltaDB == 0 || math.Abs(candidate.DeltaDB) > experiment.D1S1MaxAbsDeltaDB {
			return fmt.Errorf("delta_db 超出 %s 范围", experiment.D1S1DBDoseRangeText())
		}
	case "track_pan_adjust":
		if candidate.DeltaPan == 0 || math.Abs(candidate.DeltaPan) > experiment.D1S1MaxAbsDeltaPan {
			return fmt.Errorf("delta_pan 超出 %s 范围", experiment.D1S1PanDoseRangeText())
		}
	case "track_pan_set":
		if candidate.TargetPan == nil || *candidate.TargetPan < -1 || *candidate.TargetPan > 1 {
			return fmt.Errorf("target_pan 超出 -1 到 +1 范围")
		}
	}
	if candidate.DeltaDB == 0 && strings.EqualFold(strings.TrimSpace(candidate.Operation), "track_gain_adjust") {
		return fmt.Errorf("delta_db 超出 %s 范围", experiment.D1S1DBDoseRangeText())
	}
	if !strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
		return fmt.Errorf("状态不是 pending_confirmation")
	}
	if s != nil && s.harness != nil {
		state := s.harness.UserStateSummary(ctx)
		rows := chatVisibleTrackRows(state)
		row, found := pendingMixTickTrackRow(rows, candidate.TrackID)
		if !found {
			return fmt.Errorf("目标轨道已经不在当前工程状态里")
		}
		if candidate.ExpiresAfterContextChange {
			if wantCount := intNumber(candidate.Fingerprint["track_count"]); wantCount > 0 && len(rows) > 0 && len(rows) != wantCount {
				return fmt.Errorf("工程轨道数量已经变化")
			}
			if wantGain, ok := pendingMixTickFingerprintFloat(candidate.Fingerprint, "track_gain_db"); ok {
				if currentGain, ok := pendingMixTickTrackVolumeDB(row); ok && math.Abs(currentGain-wantGain) > 0.01 {
					return fmt.Errorf("目标轨道音量已经变化")
				}
			}
			if wantPan, ok := pendingMixTickFingerprintFloat(candidate.Fingerprint, "track_pan"); ok {
				if currentPan, ok := pendingMixTickTrackPan(row); ok && math.Abs(currentPan-wantPan) > 0.001 {
					return fmt.Errorf("目标轨道声像已经变化")
				}
			}
		}
	}
	return nil
}

func pendingMixTickTrackRow(rows []map[string]any, trackID string) (map[string]any, bool) {
	for _, row := range rows {
		if firstNonEmpty(cleanContextText(row["track_id"]), cleanContextText(row["id"])) == trackID {
			return row, true
		}
	}
	return nil, false
}

func pendingMixTickTrackVolumeDB(row map[string]any) (float64, bool) {
	if row == nil {
		return 0, false
	}
	for _, key := range []string{"volume_db", "gain_db", "fader_db", "db"} {
		if value, ok := row[key]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>" {
			return mixFloatNumber(value), true
		}
	}
	return 0, false
}

func pendingMixTickTrackPan(row map[string]any) (float64, bool) {
	if row == nil {
		return 0, false
	}
	for _, key := range []string{"pan", "pan_value", "balance"} {
		if value, ok := row[key]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>" {
			return mixFloatNumber(value), true
		}
	}
	return 0, false
}

func pendingMixTickFingerprintFloat(fingerprint map[string]any, key string) (float64, bool) {
	if fingerprint == nil {
		return 0, false
	}
	value, ok := fingerprint[key]
	if !ok || strings.TrimSpace(fmt.Sprint(value)) == "" || strings.TrimSpace(fmt.Sprint(value)) == "<nil>" {
		return 0, false
	}
	return mixFloatNumber(value), true
}

func pendingMixTickLogSummary(candidate agentloop.PendingMixTickCandidate) string {
	return pendingMixTickHumanSummary(candidate)
}

func pendingMixTickHumanSummary(candidate agentloop.PendingMixTickCandidate) string {
	target := pendingMixTickTrackLabel(candidate.TrackID)
	switch strings.TrimSpace(candidate.Operation) {
	case "track_pan_adjust":
		return fmt.Sprintf("将 %s 的声像微调 %+0.2f", target, candidate.DeltaPan)
	case "track_pan_set":
		if candidate.TargetPan != nil {
			return fmt.Sprintf("将 %s 的声像设置为 %+0.2f", target, *candidate.TargetPan)
		}
		return fmt.Sprintf("调整 %s 的声像", target)
	case d1StaticEQKind:
		return fmt.Sprintf("对 %s 执行一次有界的静态 EQ 频段增益调整", target)
	case d1BroadbandCompressionKind:
		return fmt.Sprintf("对 %s 执行一次有界的宽带压缩阈值调整", target)
	default:
		return fmt.Sprintf("将 %s 的电平调整 %+0.2f dB", target, candidate.DeltaDB)
	}
}

func pendingMixTickEventBody(candidate agentloop.PendingMixTickCandidate) string {
	return pendingMixTickEventBodyForMode(candidate, false)
}

// pendingMixTickAutoApplyEventBody is the full-access display body form.
func pendingMixTickAutoApplyEventBody(candidate agentloop.PendingMixTickCandidate) string {
	return pendingMixTickEventBodyForMode(candidate, true)
}

// pendingMixTickEventBodyForMode branches the pending display body by the
// authority mode it is stored under (B6 缺陷③)：manual 模式承诺等待确认；
// 完全访问（自动应用）改述为直接应用，不再承诺确认等待。
func pendingMixTickEventBodyForMode(candidate agentloop.PendingMixTickCandidate, autoApply bool) string {
	if autoApply {
		return pendingMixTickHumanSummary(candidate) + "，当前为完全访问模式：这一步将直接应用，不再等待逐条确认。"
	}
	return pendingMixTickHumanSummary(candidate) + "，正在等待你确认；确认前不会修改工程。"
}

// pendingMixTickEventTitleForMode keeps the pending event title consistent with
// the branched body wording.
func pendingMixTickEventTitleForMode(autoApply bool) string {
	if autoApply {
		return "混音单步（完全访问直接应用）"
	}
	return "混音单步待确认"
}

func pendingMixTickEventActionText(candidate agentloop.PendingMixTickCandidate) string {
	switch strings.TrimSpace(candidate.Operation) {
	case "track_pan_adjust":
		return fmt.Sprintf("声像 %+0.2f", candidate.DeltaPan)
	case "track_pan_set":
		if candidate.TargetPan != nil {
			return fmt.Sprintf("声像设置为 %+0.2f", *candidate.TargetPan)
		}
		return "声像设置"
	default:
		return fmt.Sprintf("电平 %+0.2f dB", candidate.DeltaDB)
	}
}

func pendingMixTickTrackLabel(trackID string) string {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return "当前轨道"
	}
	return "Track " + trackID
}

func pendingMixTickEventPayload(candidate agentloop.PendingMixTickCandidate, observationID string) map[string]any {
	return pendingMixTickEventPayloadForMode(candidate, observationID, false)
}

// pendingMixTickEventPayloadForMode builds the pending payload with the
// authority-mode-branched display block (B6 缺陷③）。
func pendingMixTickEventPayloadForMode(candidate agentloop.PendingMixTickCandidate, observationID string, autoApply bool) map[string]any {
	payload := map[string]any{
		"operation":      candidate.Operation,
		"track_id":       candidate.TrackID,
		"observation_id": observationID,
	}
	switch strings.TrimSpace(candidate.Operation) {
	case "track_pan_adjust":
		payload["delta_pan"] = candidate.DeltaPan
	case "track_pan_set":
		if candidate.TargetPan != nil {
			payload["target_pan"] = *candidate.TargetPan
		}
	default:
		payload["delta_db"] = candidate.DeltaDB
	}
	payload["display"] = map[string]any{
		"title":   pendingMixTickEventTitleForMode(autoApply),
		"summary": pendingMixTickHumanSummary(candidate),
		"body":    pendingMixTickEventBodyForMode(candidate, autoApply),
	}
	return payload
}

func messageExplicitMixTickApply(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	switch text {
	case "可以执行", "确认", "确认执行", "继续", "可以继续", "可以，继续", "可以, 继续", "执行", "应用", "apply", "do it", "continue":
		return true
	}
	return textHasAny(text,
		"可以执行", "可以继续", "可以，继续", "可以, 继续", "确认执行", "执行吧", "执行这个", "应用这个", "应用调整", "按这个调", "按你说的调", "就按这个调", "开始执行",
		"apply it", "apply this", "do it", "execute it", "confirm and apply", "go ahead and apply",
	)
}

func messageClearlyShiftsMixTickContext(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	if textHasAny(text, "为什么", "为啥", "原因", "解释", "继续说", "继续分析", "还有什么", "why", "explain", "continue discussing") {
		return false
	}
	return textHasAny(text,
		"先别", "不要执行", "别执行", "取消", "换", "整体混音", "全工程", "看整体", "鼓组", "主唱", "人声", "压缩", "eq", "均衡", "混响",
		"cancel", "don't apply", "do not apply", "overall mix", "full project", "track ", "vocal", "compress", "reverb",
	)
}

func messageRevisesPendingMixTick(message string) bool {
	return messageRevisesPendingMixTreatment(message)
}

// messageAmbiguousMixTickApproval is the legacy held-answer surface. CONFIRM-CHAT-1
// 之后 mix_tick 确认面把「需要」判成必然是（自然肯定 case 先于本函数），此处保留
// 该词是为了 plugin_prep 等同一谓词的其他调用面行为逐字零回退。
func messageAmbiguousMixTickApproval(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	switch text {
	case "可以", "好", "行", "ok", "okay", "yes", "需要":
		return true
	default:
		return false
	}
}

// ---- CONFIRM-CHAT-1（2026-09-13）：确认对话的自然作答 ----
//
// 待确认问句是自然中文发出的（「…确认后我就执行，需要我直接做吗？」），用户的
// 作答必然属于同一套自然词。旧接受表只有「可以执行/确认/执行吧」这类书面明确
// 指令，而系统问句自己用的动词（需要/要不要/是否）反而不在可接受集里——接口
// 自相矛盾：答「需要」不是被拒，而是整个确认面落空，消息继续走到语义入口被判
// 成无法分类的新请求，用户拿到英文诊断串（goal_20c9933c，912.vit，2026-09-12
// 22:4x）。本表把这条闭环补上，口径是**机械匹配**（不含模型自由文本推导）：
//
//   - 肯定是/否定是/问句复述三张闭合词表；
//   - 作答前的规范化：去首尾空白与标点、剥一层语气助词（的/了/啊/呀/吧/呢…）、
//     叠词算一次（「好的好的」「嗯嗯」）；
//   - 应答一致性规则：待确认问句模板使用的动词本身（需要/要/是/可以/能/行/好/
//     对）进入必然是表；问句形态的复述（要不要/是否/可不可以/能不能/行不行/
//     好不好…）也进入可接受集——它不再被当作新请求，但它是提问不是同意，因此
//     停在歧义面（中文追问 + 卡在场），绝不据此改工程（fail-closed）；
//   - 否定优先于肯定判定（「不要」≠「要」）。

const mixTickAnswerParticleCutset = "的了啊呀吧呢哦嘛噢嗯哈"

var mixTickPendingAffirmativeAnswers = map[string]struct{}{
	"需要": {}, "要": {}, "是": {}, "是的": {}, "对": {}, "对的": {}, "嗯": {},
	"好": {}, "好的": {}, "行": {}, "可以": {}, "没问题": {}, "同意": {}, "确定": {}, "确认": {},
}

var mixTickPendingNegativeAnswers = map[string]struct{}{
	"不用": {}, "不要": {}, "不需要": {}, "不用了": {}, "不要了": {}, "算了": {},
	"先不": {}, "先不用": {}, "暂时不": {}, "暂时不用": {}, "别": {}, "别了": {},
	"不": {}, "不必": {}, "没必要": {}, "取消": {}, "停": {}, "否": {},
}

var mixTickPendingQuestionEchoes = map[string]struct{}{
	"要不要": {}, "是否": {}, "可不可以": {}, "能不能": {}, "行不行": {}, "好不好": {},
	"可以吗": {}, "需要吗": {}, "对吗": {}, "确认吗": {},
}

func normalizeMixTickBareAnswer(message string) string {
	text := strings.ToLower(strings.TrimSpace(message))
	text = strings.Trim(text, " \t\r\n。．，,、；;：:！!？?~～…·")
	return strings.TrimSpace(text)
}

// matchMixTickAnswerTable matches a bare answer against one closed table. Only
// exact stems count: a sentence that happens to contain 「需要」 is a new request
// or a revision, never a one-word confirmation.
func matchMixTickAnswerTable(message string, table map[string]struct{}) bool {
	if len(table) == 0 {
		return false
	}
	text := normalizeMixTickBareAnswer(message)
	if text == "" {
		return false
	}
	if _, ok := table[text]; ok {
		return true
	}
	if stem := strings.TrimRight(text, mixTickAnswerParticleCutset); stem != "" && stem != text {
		if _, ok := table[stem]; ok {
			return true
		}
	}
	runes := []rune(text)
	if len(runes) >= 2 && len(runes)%2 == 0 {
		half := string(runes[:len(runes)/2])
		if half == string(runes[len(runes)/2:]) {
			if _, ok := table[half]; ok {
				return true
			}
		}
	}
	return false
}

// messageNaturalMixTickApproval reports a bare natural affirmative answer to a
// pending confirmation. Negation wins: 「不要」 is a cancellation, never a 「要」.
func messageNaturalMixTickApproval(message string) bool {
	if matchMixTickAnswerTable(message, mixTickPendingNegativeAnswers) {
		return false
	}
	return matchMixTickAnswerTable(message, mixTickPendingAffirmativeAnswers)
}

// messageNaturalMixTickCancel reports a bare natural negative answer.
func messageNaturalMixTickCancel(message string) bool {
	return matchMixTickAnswerTable(message, mixTickPendingNegativeAnswers)
}

// messageEchoesMixTickConfirmQuestion reports a bare repetition of the pending
// question's verb form. It is an answer (not a new request) but it does not
// assert consent, so the confirmation stays held and the project untouched.
func messageEchoesMixTickConfirmQuestion(message string) bool {
	return matchMixTickAnswerTable(message, mixTickPendingQuestionEchoes)
}

// mixTickPendingHoldReply keeps the existing ambiguous wording verbatim (the
// 「要执行请明确说“可以执行”」 sentence is a pinned contract) and names the natural
// forms the surface now accepts, so the ask and the accepted answers match.
func mixTickPendingHoldReply(candidate agentloop.PendingMixTickCandidate, message string) string {
	prefix := fmt.Sprintf("我还没有执行。刚才待确认的是：%s。要执行请明确说“可以执行”；如果只是继续讨论，我会保持不动。", pendingMixTickHumanSummary(candidate))
	switch {
	case messageEchoesMixTickConfirmQuestion(message):
		return prefix + "（这句是问句，我没有把它当成同意；确认执行也可以直接回「需要」「好的」「行」。）"
	case messageAmbiguousMixTickApproval(message):
		return prefix + "（要执行直接回「需要」或「好的」这类自然肯定。）"
	default:
		return prefix + "（这句我没读成作答，没有改动工程；确认执行回「需要」，不执行回「取消」。）"
	}
}

// messageBareShortPendingReply reports a reply that is too short to be a new
// request and carries no action/target/observation word: an unreadable answer
// to the live confirmation. It must hold (with the card in场) rather than
// silently expire the candidate and fall through to semantic entry.
func messageBareShortPendingReply(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	runes := []rune(text)
	if len(runes) > 6 {
		return false
	}
	for _, r := range runes {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') {
			return false
		}
	}
	return !textHasAny(text,
		"把", "帮", "改", "调", "换", "加", "减", "看", "听", "分析", "为什么", "为啥", "解释",
		"混音", "轨道", "声像", "声相", "电平", "音量", "增益", "响度", "压缩", "均衡", "试听", "渲染", "保存", "撤销",
	)
}

// pendingMixTickInteractionForConversation finds the newest stored mix-tick
// confirmation card of the conversation, so a re-surfaced card resolves through
// the same interaction id the respond surface already knows.
func (s *Server) pendingMixTickInteractionForConversation(conversationID string) (PendingInteraction, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return PendingInteraction{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var newest PendingInteraction
	found := false
	for _, interaction := range s.interactions {
		if interaction.ConversationID != conversationID ||
			(!strings.EqualFold(interaction.Kind, "mix_tick_confirmation") && !strings.EqualFold(interaction.Type, "mix_tick_confirmation")) {
			continue
		}
		if !found || interaction.CreatedAt.After(newest.CreatedAt) {
			newest, found = interaction, true
		}
	}
	return newest, found
}

// pendingMixTickAnswerCard returns the answerable confirmation card for a still
// pending candidate: the stored one when it is on file (no new store, no side
// effects), otherwise a freshly minted card that is stored so the respond
// surface can resolve it.
func (s *Server) pendingMixTickAnswerCard(conversationID, goalID, runID string, candidate agentloop.PendingMixTickCandidate) (AgentInteractionRequest, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" || strings.TrimSpace(candidate.TrackID) == "" {
		return AgentInteractionRequest{}, false
	}
	if stored, ok := s.pendingMixTickInteractionForConversation(conversationID); ok {
		if request, requestOK := pendingInteractionConfirmationRequest(stored); requestOK {
			return request, true
		}
	}
	request := mixTickInteractionRequest(conversationID, goalID, runID, candidate)
	s.storePendingInteraction(request, request.Payload)
	return request, true
}

// attachPendingMixTickAnswerCard re-surfaces the answerable card on a turn that
// does not consume the pending candidate. 取证结论（CONFIRM-CHAT-1）：发射面在
// chat 侧没问题——落盘必发 mix_tick.pending 事件（timeline 面），候选产生回合
// 也随响应投递 approve/cancel 卡；缺口在**作答回合**：未被消费的作答只回文本、
// 卡不在场，用户（或只读 chat 响应的驱动）失去可点入口。与 goalrunner_chat.go
// 的 bare-continue 先例同类，故修在 chat 侧；webui 渲染面读 interaction_requests
// （App.tsx assistantMessageFromResponse）无需改动。
func (s *Server) attachPendingMixTickAnswerCard(resp ChatResponse, conversationID, goalID, runID string, candidate agentloop.PendingMixTickCandidate) ChatResponse {
	if len(resp.InteractionRequests) > 0 {
		return resp
	}
	request, ok := s.pendingMixTickAnswerCard(conversationID, goalID, runID, candidate)
	if !ok {
		return resp
	}
	resp.InteractionRequests = append(resp.InteractionRequests, request)
	if s != nil && s.logger != nil {
		s.logger.Info("[mix.tick.pending] answerable card kept in force conversation=%s interaction=%s %s", conversationID, request.ID, pendingMixTickLogSummary(candidate))
	}
	return resp
}

func messageKeepsMixTickDiscussion(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	return textHasAny(text,
		"为什么", "为啥", "原因", "解释", "继续说", "继续分析", "还有什么", "怎么判断", "风险", "会怎样", "听感",
		"why", "explain", "continue discussing", "tell me more", "what else", "risk",
	)
}

func preferredMixObservationTool(allowed []string) string {
	for _, tool := range allowed {
		if strings.TrimSpace(tool) == "mix.observe" {
			return "mix.observe"
		}
	}
	return "mix.request_observation"
}

func agentLoopExecutionRecord(out executor.Result) map[string]any {
	return map[string]any{
		"status":          out.Status,
		"tool_call_id":    out.ToolCallID,
		"agent_action_id": out.AgentActionID,
		"tool":            out.Tool,
		"command_name":    out.CommandName,
		"preview":         out.Preview,
		"undo_label":      out.UndoLabel,
		"result":          out.Result,
		"error":           out.Error,
	}
}

func resultFailed(out executor.Result) bool {
	status := strings.ToLower(strings.TrimSpace(out.Status))
	return out.Error != "" || status == "error" || status == "kernel_error" || status == "failed"
}

func pendingMixTickErrorResponse(conversationID, mode, prefix string, out executor.Result, err error, executed []map[string]any) ChatResponse {
	message := firstNonEmpty(out.Error, cleanContextText(out.Result["error"]))
	if message == "" && err != nil {
		message = err.Error()
	}
	return ChatResponse{
		ConversationID:      conversationID,
		AgentMode:           mode,
		Reply:               prefix + "：" + firstNonEmpty(message, "未知错误"),
		ExecutedKernelReply: executed,
		GoalStatus:          "failed",
		StopReason:          "mix_tick_confirmation_failed",
		Error:               firstNonEmpty(message, "mix tick failed"),
	}
}

func nextPendingMixTickCandidateFromReobserve(conversationID, goalID, runID string, previous agentloop.PendingMixTickCandidate, observe executor.Result) (agentloop.PendingMixTickCandidate, bool) {
	if resultFailed(observe) {
		return agentloop.PendingMixTickCandidate{}, false
	}
	row, ok := nextPendingMixTickRiskRow(observe, previous.TrackID)
	if !ok {
		return agentloop.PendingMixTickCandidate{}, false
	}
	trackID := firstNonEmpty(cleanContextText(row["track_id"]), cleanContextText(row["id"]), cleanContextText(row["target_track_id"]))
	if trackID == "" {
		return agentloop.PendingMixTickCandidate{}, false
	}
	observationID := firstNonEmpty(
		cleanContextText(observe.Result["observation_id"]),
		cleanContextText(mapValue(observe.Result["observation"])["observation_id"]),
		cleanContextText(mapValue(observe.Result["digest"])["observation_id"]),
		previous.ObservationID,
	)
	fingerprint := map[string]any{
		"conversation_id":   conversationID,
		"goal_id":           goalID,
		"run_id":            runID,
		"target_track_id":   trackID,
		"observation_id":    observationID,
		"target_scope":      "selected_track",
		"track_count":       nextPendingMixTickTrackCount(observe, previous),
		"mix_session_id":    firstNonEmpty(cleanContextText(mapValue(observe.Result["observation"])["mix_session_id"]), cleanContextText(observe.Result["mix_session_id"]), cleanContextText(previous.Fingerprint["mix_session_id"])),
		"previous_track_id": previous.TrackID,
	}
	if len(row) > 0 {
		fingerprint["before_track"] = row
		for _, key := range []string{"peak_dbfs", "rms_dbfs", "headroom_db", "crest_db"} {
			if value, ok := row[key]; ok && value != nil {
				fingerprint[key] = value
			}
		}
	}
	return agentloop.PendingMixTickCandidate{
		Operation:                 "track_gain_adjust",
		TrackID:                   trackID,
		DeltaDB:                   -1,
		ObservationID:             observationID,
		Evidence:                  nextPendingMixTickEvidence(row, previous),
		CreatedFromReply:          "",
		ExpiresAfterContextChange: true,
		Status:                    "pending_confirmation",
		Fingerprint:               fingerprint,
	}, true
}

func nextPendingMixTickRiskRow(observe executor.Result, previousTrackID string) (map[string]any, bool) {
	previousTrackID = strings.TrimSpace(previousTrackID)
	for _, row := range nextPendingMixTickRiskRows(observe) {
		trackID := firstNonEmpty(cleanContextText(row["track_id"]), cleanContextText(row["id"]), cleanContextText(row["target_track_id"]))
		if trackID == "" {
			continue
		}
		risk, ok := nextPendingMixTickHeadroomRisk(row)
		if !ok || pendingMixTickRiskRank(risk) < pendingMixTickRiskRank("high") {
			continue
		}
		if previousTrackID == "" || trackID != previousTrackID {
			return row, true
		}
	}
	return nil, false
}

func nextPendingMixTickRiskRows(observe executor.Result) []map[string]any {
	var rows []map[string]any
	addRows := func(values ...any) {
		for _, value := range values {
			for _, row := range mapRowsFromAny(value) {
				if len(row) == 0 {
					continue
				}
				rows = append(rows, row)
			}
		}
	}
	observation := mapValue(observe.Result["observation"])
	projectPackage := mapValue(observation["project_package"])
	addRows(
		projectPackage["headroom_risk"],
		mapValue(observe.Result["project_package"])["headroom_risk"],
		mapValue(observe.Result["digest"])["project_headroom_risk_excerpt"],
		mapValue(observe.Result["acoustic_digest"])["project_headroom_risk_excerpt"],
	)
	addRows(
		projectPackage["tracks"],
		mapValue(observe.Result["project_package"])["tracks"],
		observation["tracks"],
		observe.Result["tracks"],
	)
	return rows
}

func nextPendingMixTickHeadroomRisk(row map[string]any) (string, bool) {
	if risk := strings.ToLower(strings.TrimSpace(cleanContextText(row["risk"]))); risk != "" {
		switch risk {
		case "critical", "high", "medium", "low":
			return risk, true
		}
	}
	headroomText := firstNonEmpty(cleanContextText(row["headroom_db"]), cleanContextText(row["headroom"]))
	peakText := firstNonEmpty(cleanContextText(row["peak_dbfs"]), cleanContextText(row["peak_db"]))
	return pendingMixTickPeakRisk(peakText, headroomText)
}

func nextPendingMixTickTrackCount(observe executor.Result, previous agentloop.PendingMixTickCandidate) int {
	if count := intNumber(mapValue(mapValue(observe.Result["observation"])["project_package"])["active_acoustic_track_count"]); count > 0 {
		return count
	}
	if count := intNumber(mapValue(observe.Result["project_package"])["active_acoustic_track_count"]); count > 0 {
		return count
	}
	if count := intNumber(previous.Fingerprint["track_count"]); count > 0 {
		return count
	}
	seen := map[string]bool{}
	for _, row := range nextPendingMixTickRiskRows(observe) {
		trackID := firstNonEmpty(cleanContextText(row["track_id"]), cleanContextText(row["id"]), cleanContextText(row["target_track_id"]))
		if trackID != "" {
			seen[trackID] = true
		}
	}
	return len(seen)
}

func nextPendingMixTickEvidence(row map[string]any, previous agentloop.PendingMixTickCandidate) map[string]any {
	out := map[string]any{
		"source":            "reobserve_after_mix_tick",
		"reason":            "headroom_risk",
		"previous_track_id": previous.TrackID,
		"previous_delta_db": previous.DeltaDB,
	}
	if risk, ok := nextPendingMixTickHeadroomRisk(row); ok {
		out["risk"] = risk
	}
	for _, key := range []string{"headroom_db", "peak_dbfs", "rms_dbfs", "crest_db", "name", "track_name", "role_guess", "rank"} {
		if value, ok := row[key]; ok && value != nil && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>" {
			out[key] = value
		}
	}
	return out
}

func pendingMixTickNextCandidateSuffix(candidate agentloop.PendingMixTickCandidate) string {
	return fmt.Sprintf("下一个小步建议仅进入待确认：Track %s %+0.2f dB。你明确确认前不会执行。",
		candidate.TrackID, candidate.DeltaDB)
}

func pendingMixTickReport(candidate agentloop.PendingMixTickCandidate, propose, apply, observe executor.Result, suffix string) string {
	if strings.HasPrefix(strings.TrimSpace(candidate.Operation), "track_pan_") {
		return pendingMixTickPanReport(candidate, propose, apply, observe, suffix)
	}
	before := firstNonEmpty(cleanContextText(apply.Result["before_db"]), cleanContextText(propose.Result["before_db"]))
	after := firstNonEmpty(cleanContextText(apply.Result["after_db"]), cleanContextText(propose.Result["after_db"]))
	beforeTrack := pendingMixTickReportTrackFromCandidate(candidate)
	afterTrack := pendingMixTickReportTrackFromObserve(candidate.TrackID, observe)
	beforePeak, beforeRMS, beforeHeadroom := pendingMixTickReportMetrics(beforeTrack, false)
	afterPeak, afterRMS, afterHeadroom := pendingMixTickReportMetrics(afterTrack, true)
	headroom := firstNonEmpty(afterHeadroom, cleanContextText(mapValue(observe.Result["acoustic_digest"])["headroom_db"]), cleanContextText(propose.Result["project_headroom_db"]))
	peakRisk := pendingMixTickPeakRiskText(beforePeak, afterPeak, beforeHeadroom, afterHeadroom)
	lines := []string{
		fmt.Sprintf("已执行：轨道 %s 音量 %+0.2f dB。", candidate.TrackID, candidate.DeltaDB),
	}
	if before != "" || after != "" {
		lines = append(lines, fmt.Sprintf("执行前后音量：%s dB -> %s dB。", firstNonEmpty(before, "未知"), firstNonEmpty(after, "未知")))
	}
	if beforePeak != "" || afterPeak != "" || beforeRMS != "" || afterRMS != "" || beforeHeadroom != "" || afterHeadroom != "" {
		lines = append(lines, fmt.Sprintf("声学 before/after：peak %s -> %s dBFS，RMS %s -> %s dBFS，headroom %s -> %s dB。",
			firstNonEmpty(beforePeak, "未知"),
			firstNonEmpty(afterPeak, "未知"),
			firstNonEmpty(beforeRMS, "未知"),
			firstNonEmpty(afterRMS, "未知"),
			firstNonEmpty(beforeHeadroom, "未知"),
			firstNonEmpty(afterHeadroom, "未知"),
		))
	} else if headroom != "" {
		lines = append(lines, "重新观察后 headroom 参考值："+headroom+" dB。")
	}
	if peakRisk != "" {
		lines = append(lines, peakRisk)
	}
	lines = append(lines, pendingMixTickABResultLines(observe)...)
	lines = append(lines, "rollback 可用：如果听感不对，可以用项目撤销或 mix.rollback_tick 回滚这一步。")
	if strings.TrimSpace(suffix) != "" {
		lines = append(lines, suffix)
	}
	return strings.Join(lines, "\n")
}

func pendingMixTickPanReport(candidate agentloop.PendingMixTickCandidate, propose, apply, observe executor.Result, suffix string) string {
	before := firstNonEmpty(cleanContextText(apply.Result["before_pan"]), cleanContextText(propose.Result["before_pan"]))
	after := firstNonEmpty(cleanContextText(apply.Result["after_pan"]), cleanContextText(propose.Result["after_pan"]))
	lines := []string{
		fmt.Sprintf("已执行：轨道 %s 声像调整。", candidate.TrackID),
	}
	if before != "" || after != "" {
		lines = append(lines, fmt.Sprintf("执行前后声像：%s -> %s。", firstNonEmpty(before, "未知"), firstNonEmpty(after, "未知")))
	}
	lines = append(lines, pendingMixTickABResultLines(observe)...)
	lines = append(lines, "rollback 可用：如果听感不对，可以用项目撤销或 mix.rollback_tick 回滚这一步。")
	if strings.TrimSpace(suffix) != "" {
		lines = append(lines, suffix)
	}
	return strings.Join(lines, "\n")
}

func pendingMixTickABResultLines(observe executor.Result) []string {
	ab := pendingMixTickABResultFromObserve(observe)
	if len(ab) == 0 {
		return []string{"AB Result：不可信（原因：ab_result_missing）。缺少同一观测点的前后 L2 渲染观测，未把这次改动标记为已验证。"}
	}
	status := strings.ToLower(cleanContextText(ab["status"]))
	reason := firstNonEmpty(cleanContextText(ab["reason"]), "quality_gate_not_ready")
	tapPoint := firstNonEmpty(cleanContextText(ab["tap_point"]), "未知")
	renderMode := cleanContextText(ab["render_mode"])
	if status != "ready" {
		return []string{fmt.Sprintf("AB Result：不可信（原因：%s，观测点=%s）。质量门未通过，未把这次改动标记为已验证。", reason, tapPoint)}
	}
	point := tapPoint
	if renderMode != "" {
		point += " / " + renderMode
	}
	lines := []string{fmt.Sprintf("AB Result：可信（观测点=%s）。", point)}
	if delta := pendingMixTickABDeltaText(mapValue(ab["delta"])); delta != "" {
		lines = append(lines, "关键变化："+delta+"。")
	}
	return lines
}

func pendingMixTickABResultFromObserve(observe executor.Result) map[string]any {
	observation := pendingMixTickAnyMap(observe.Result["observation"])
	if row := pendingMixTickAnyMap(pendingMixTickAnyMap(observation["mix_package"])["current_metrics"]); len(row) > 0 {
		if ab := pendingMixTickAnyMap(row["ab_result"]); len(ab) > 0 {
			return ab
		}
	}
	if row := pendingMixTickAnyMap(observation["mom_projection"]); len(row) > 0 {
		if ab := pendingMixTickABResultFromProjection(row); len(ab) > 0 {
			return ab
		}
	}
	if row := pendingMixTickAnyMap(observe.Result["mom_projection"]); len(row) > 0 {
		if ab := pendingMixTickABResultFromProjection(row); len(ab) > 0 {
			return ab
		}
	}
	if contextPack := pendingMixTickAnyMap(observe.Result["context_pack"]); len(contextPack) > 0 {
		latest := pendingMixTickAnyMap(contextPack["latest_observation"])
		if row := pendingMixTickAnyMap(latest["mom_projection"]); len(row) > 0 {
			if ab := pendingMixTickABResultFromProjection(row); len(ab) > 0 {
				return ab
			}
		}
		if llmContext := pendingMixTickAnyMap(latest["llm_context"]); len(llmContext) > 0 {
			if ab := pendingMixTickABResultFromLLMContext(llmContext); len(ab) > 0 {
				return ab
			}
		}
	}
	return nil
}

func pendingMixTickABResultFromProjection(projection map[string]any) map[string]any {
	if ab := pendingMixTickAnyMap(projection["ab_result"]); len(ab) > 0 {
		return ab
	}
	layer := pendingMixTickAnyMap(pendingMixTickAnyMap(projection["layers"])["ab_result_comparison"])
	if len(layer) == 0 {
		if llmContext := pendingMixTickAnyMap(projection["llm_context"]); len(llmContext) > 0 {
			return pendingMixTickABResultFromLLMContext(llmContext)
		}
		return nil
	}
	if ab := pendingMixTickAnyMap(pendingMixTickAnyMap(layer["facts"])["ab_result"]); len(ab) > 0 {
		return ab
	}
	if strings.EqualFold(cleanContextText(layer["layer"]), "ab_result_comparison") || cleanContextText(layer["before_render_revision"]) != "" || cleanContextText(layer["after_render_revision"]) != "" {
		return layer
	}
	return nil
}

func pendingMixTickABResultFromLLMContext(llmContext map[string]any) map[string]any {
	for _, fact := range mapRowsFromAny(llmContext["compact_facts"]) {
		if strings.EqualFold(cleanContextText(fact["layer"]), "ab_result_comparison") {
			return fact
		}
	}
	return nil
}

func pendingMixTickAnyMap(value any) map[string]any {
	if row := mapValue(value); len(row) > 0 {
		return row
	}
	if value == nil {
		return nil
	}
	return mapFromJSONStruct(value)
}

func pendingMixTickABDeltaText(delta map[string]any) string {
	parts := []string{}
	levels := mapValue(delta["levels"])
	if text := pendingMixTickDeltaValueText(mapValue(levels["peak_dbfs"]), "峰值", " dB"); text != "" {
		parts = append(parts, text)
	}
	if text := pendingMixTickDeltaValueText(mapValue(levels["rms_dbfs"]), "RMS", " dB"); text != "" {
		parts = append(parts, text)
	}
	stereo := mapValue(delta["stereo"])
	if text := pendingMixTickDeltaValueText(mapValue(stereo["balance_db"]), "声像", " dB"); text != "" {
		parts = append(parts, text)
	}
	if text := pendingMixTickDeltaValueText(mapValue(stereo["correlation_estimate"]), "相关性", ""); text != "" {
		parts = append(parts, text)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "，")
}

func pendingMixTickDeltaValueText(row map[string]any, label, unit string) string {
	if len(row) == 0 {
		return ""
	}
	delta := cleanContextText(row["delta"])
	if delta == "" {
		return ""
	}
	if value, ok := parseOptionalFloat(delta); ok {
		return label + " " + formatSignedDelta(value, unit)
	}
	return label + " " + delta + unit
}

func formatSignedDelta(value float64, unit string) string {
	text := fmt.Sprintf("%+.3f", value)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	if text == "-0" {
		text = "0"
	}
	return text + unit
}

func pendingMixTickReportTrackFromCandidate(candidate agentloop.PendingMixTickCandidate) map[string]any {
	if candidate.Fingerprint == nil {
		return nil
	}
	for _, key := range []string{"before_track", "track", "target_track"} {
		if row := mapValue(candidate.Fingerprint[key]); len(row) > 0 {
			return row
		}
	}
	row := map[string]any{}
	copyIfPresent := func(outKey string, keys ...string) {
		for _, key := range keys {
			if value, ok := candidate.Fingerprint[key]; ok && value != nil && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>" {
				row[outKey] = value
				return
			}
		}
	}
	copyIfPresent("track_id", "target_track_id", "track_id")
	copyIfPresent("peak_dbfs", "peak_dbfs", "track_peak_dbfs")
	copyIfPresent("rms_dbfs", "rms_dbfs", "track_rms_dbfs")
	copyIfPresent("headroom_db", "headroom_db", "track_headroom_db")
	if len(row) == 0 {
		return nil
	}
	return row
}

func pendingMixTickReportTrackFromObserve(trackID string, observe executor.Result) map[string]any {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return nil
	}
	row := map[string]any{}
	for _, value := range []any{
		observe.Result["tracks"],
		mapValue(observe.Result["observation"])["tracks"],
		mapValue(mapValue(observe.Result["observation"])["project_package"])["tracks"],
		mapValue(observe.Result["project_package"])["tracks"],
		mapValue(observe.Result["digest"])["project_loudness_ranking_excerpt"],
		mapValue(observe.Result["digest"])["project_peak_ranking_excerpt"],
		mapValue(observe.Result["digest"])["project_headroom_risk_excerpt"],
		mapValue(observe.Result["acoustic_digest"])["project_loudness_ranking_excerpt"],
		mapValue(observe.Result["acoustic_digest"])["project_peak_ranking_excerpt"],
		mapValue(observe.Result["acoustic_digest"])["project_headroom_risk_excerpt"],
	} {
		for _, candidateRow := range mapRowsFromAny(value) {
			if pendingMixTickReportRowTrackID(candidateRow) == trackID {
				pendingMixTickMergeReportTrackRow(row, candidateRow)
			}
		}
	}
	pendingMixTickMergeReportTrackRow(row, pendingMixTickReportSelectedAcousticRow(trackID, observe))
	if len(row) == 0 {
		return nil
	}
	if _, ok := row["track_id"]; !ok {
		row["track_id"] = trackID
	}
	return row
}

func pendingMixTickReportSelectedAcousticRow(trackID string, observe executor.Result) map[string]any {
	target := mapValue(observe.Result["resolved_target"])
	acoustic := mapValue(observe.Result["acoustic_digest"])
	if len(target) == 0 && len(acoustic) == 0 {
		return nil
	}
	targetID := firstNonEmpty(
		cleanContextText(target["track_id"]),
		cleanContextText(acoustic["track_id"]),
		cleanContextText(mapValue(acoustic["target"])["track_id"]),
	)
	if targetID != trackID {
		return nil
	}
	row := map[string]any{"track_id": trackID}
	copyReportValue := func(key string, sources ...map[string]any) {
		if _, ok := row[key]; ok {
			return
		}
		for _, source := range sources {
			if value, ok := source[key]; ok && value != nil && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>" {
				row[key] = value
				return
			}
		}
	}
	waveform := mapValue(acoustic["waveform"])
	targetInfo := mapValue(acoustic["target"])
	for _, key := range []string{"name", "track_name", "user_label", "role_guess"} {
		copyReportValue(key, target, acoustic, targetInfo)
	}
	for _, key := range []string{"peak_dbfs", "rms_dbfs", "headroom_db", "crest_db"} {
		copyReportValue(key, acoustic, waveform)
	}
	return row
}

func pendingMixTickReportRowTrackID(row map[string]any) string {
	return firstNonEmpty(cleanContextText(row["track_id"]), cleanContextText(row["id"]), cleanContextText(row["target_track_id"]))
}

func pendingMixTickMergeReportTrackRow(out map[string]any, row map[string]any) {
	if len(out) == 0 && out == nil || len(row) == 0 {
		return
	}
	copyIfMissing := func(key string, value any) {
		if value == nil {
			return
		}
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" || text == "<nil>" {
			return
		}
		if existing, ok := out[key]; ok && strings.TrimSpace(fmt.Sprint(existing)) != "" && strings.TrimSpace(fmt.Sprint(existing)) != "<nil>" {
			return
		}
		out[key] = value
	}
	for _, key := range []string{"track_id", "id", "target_track_id", "name", "track_name", "user_label", "role_guess", "peak_dbfs", "peak_db", "rms_dbfs", "rms_db", "level_db", "headroom_db", "headroom", "crest_db"} {
		copyIfMissing(key, row[key])
	}
	metric := strings.ToLower(strings.TrimSpace(cleanContextText(row["metric"])))
	if value, ok := row["value"]; ok {
		switch metric {
		case "peak_dbfs", "peak_db":
			copyIfMissing("peak_dbfs", value)
		case "rms_dbfs", "rms_db", "level_db":
			copyIfMissing("rms_dbfs", value)
		case "headroom_db", "headroom":
			copyIfMissing("headroom_db", value)
		}
	}
}

func pendingMixTickReportMetrics(row map[string]any, rankingFallback bool) (string, string, string) {
	if len(row) == 0 {
		return "", "", ""
	}
	peak := firstNonEmpty(cleanContextText(row["peak_dbfs"]), cleanContextText(row["peak_db"]))
	rms := firstNonEmpty(cleanContextText(row["rms_dbfs"]), cleanContextText(row["rms_db"]), cleanContextText(row["level_db"]))
	headroom := firstNonEmpty(cleanContextText(row["headroom_db"]), cleanContextText(row["headroom"]))
	if rankingFallback {
		metric := strings.ToLower(strings.TrimSpace(cleanContextText(row["metric"])))
		if value := cleanContextText(row["value"]); value != "" {
			switch metric {
			case "peak_dbfs", "peak_db":
				peak = firstNonEmpty(peak, value)
			case "rms_dbfs", "rms_db", "level_db":
				rms = firstNonEmpty(rms, value)
			case "headroom_db", "headroom":
				headroom = firstNonEmpty(headroom, value)
			}
		}
	}
	return peak, rms, headroom
}

func pendingMixTickPeakRiskText(beforePeak, afterPeak, beforeHeadroom, afterHeadroom string) string {
	beforeRisk, beforeOK := pendingMixTickPeakRisk(beforePeak, beforeHeadroom)
	afterRisk, afterOK := pendingMixTickPeakRisk(afterPeak, afterHeadroom)
	if !beforeOK && !afterOK {
		return ""
	}
	if beforeOK && afterOK {
		if pendingMixTickRiskRank(afterRisk) < pendingMixTickRiskRank(beforeRisk) {
			return "peak risk 已改善：" + beforeRisk + " -> " + afterRisk + "。"
		}
		if pendingMixTickRiskRank(afterRisk) > pendingMixTickRiskRank(beforeRisk) {
			return "peak risk 变高：" + beforeRisk + " -> " + afterRisk + "，建议听感确认后必要时回滚。"
		}
		return "peak risk 维持：" + afterRisk + "。"
	}
	if afterOK {
		return "重新观察后的 peak risk：" + afterRisk + "。"
	}
	return ""
}

func pendingMixTickPeakRisk(peakText, headroomText string) (string, bool) {
	headroom, ok := parseOptionalFloat(headroomText)
	if !ok {
		if peak, peakOK := parseOptionalFloat(peakText); peakOK {
			headroom = -peak
			ok = true
		}
	}
	if !ok {
		return "", false
	}
	switch {
	case headroom <= 1:
		return "high", true
	case headroom <= 3:
		return "medium", true
	default:
		return "low", true
	}
}

func pendingMixTickRiskRank(risk string) int {
	switch strings.ToLower(strings.TrimSpace(risk)) {
	case "high", "critical":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func parseOptionalFloat(text string) (float64, bool) {
	text = strings.TrimSpace(text)
	if text == "" || text == "<nil>" || text == "未知" {
		return 0, false
	}
	var value float64
	if _, err := fmt.Sscanf(text, "%f", &value); err != nil {
		return 0, false
	}
	return value, true
}

func textHasAny(text string, needles ...string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	for _, needle := range needles {
		needle = strings.ToLower(strings.TrimSpace(needle))
		if needle != "" && strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
