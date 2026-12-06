package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/agentprotocol"
	"vit-daw-agent/internal/audioclosure"
	"vit-daw-agent/internal/capabilityboundary"
	"vit-daw-agent/internal/config"
	executorpkg "vit-daw-agent/internal/executor"
	"vit-daw-agent/internal/experiment"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/instruments"
	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/panlayout"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/policy"
	"vit-daw-agent/internal/processorattestation"
	"vit-daw-agent/internal/processorregistry"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/staticbalance"
	"vit-daw-agent/internal/toolpolicy"
	"vit-daw-agent/internal/tools"
	plugingrabber "vit-daw-agent/internal/workflows/plugingrabber"
)

const agentLoopConfirmationWorkflow = "agentloop_confirmation"

func (s *Server) beginChatGoal(conversationID, message string, requestContext map[string]any) agentruntime.Goal {
	if s == nil || s.harness == nil {
		return agentruntime.Goal{Status: agentruntime.StatusIdle}
	}
	if isContinueMessage(message) || s.shouldResumeConversationGoal(conversationID) {
		if goalID := s.conversationGoalID(conversationID); goalID != "" {
			goal := s.harness.RuntimeStatus(goalID)
			if goal.GoalID != "" {
				return goal
			}
		}
	}
	goalID, runID := goalIDsFromContext(requestContext)
	if strings.TrimSpace(goalID) != "" {
		existing := s.harness.RuntimeStatus(goalID)
		if existing.GoalID != "" && isTerminalGoalStatus(existing.Status) {
			return s.harness.BeginGoal(message)
		}
		return s.harness.EnsureGoal(goalID, runID, message)
	}
	return s.harness.BeginGoal(message)
}

func (s *Server) shouldResumeConversationGoal(conversationID string) bool {
	if s == nil || s.harness == nil || strings.TrimSpace(conversationID) == "" {
		return false
	}
	goalID := s.conversationGoalID(conversationID)
	if strings.TrimSpace(goalID) == "" {
		return false
	}
	return shouldResumeGoalFromStatus(s.harness.RuntimeStatus(goalID).Status)
}

func shouldUseAgentLoop(message string, requestContext map[string]any) bool {
	msg := strings.TrimSpace(message)
	if contextBool(requestContext, "use_legacy_chat") || contextBool(requestContext, "disable_agent_loop") || contextBool(requestContext, "disable_goal_runner") {
		return false
	}
	lower := strings.ToLower(msg)
	if strings.HasPrefix(lower, "/goal") {
		return true
	}
	if strings.HasPrefix(msg, "/") {
		return false
	}
	return true
}
func isTerminalGoalStatus(status agentruntime.GoalStatus) bool {
	switch status {
	case agentruntime.StatusCompleted, agentruntime.StatusFailed, agentruntime.StatusCancelled, agentruntime.StatusStopped, agentruntime.StatusStable:
		return true
	default:
		return false
	}
}

func isMultiPluginLoadIntent(message string) bool {
	if !looksLikePluginGrabberLoadIntent(message) {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(message))
	hasPluginSubject := strings.Contains(lower, "plugin") ||
		strings.Contains(lower, "effect") ||
		strings.Contains(message, "\u63d2\u4ef6") ||
		strings.Contains(message, "\u6548\u679c\u5668")
	hasPluralReference := strings.Contains(message, "\u8fd9\u4e24\u4e2a") ||
		strings.Contains(message, "\u9019\u5169\u500b") ||
		strings.Contains(message, "\u4e24\u4e2a") ||
		strings.Contains(message, "\u5169\u500b") ||
		strings.Contains(message, "\u90fd") ||
		strings.Contains(lower, "both") ||
		strings.Contains(lower, "all")
	if hasPluginSubject && hasPluralReference {
		return true
	}
	types := 0
	for _, needles := range [][]string{
		{"eq", "equalizer", "\u5747\u8861"},
		{"reverb", "\u6df7\u54cd"},
		{"compressor", "\u538b\u7f29"},
		{"delay", "\u5ef6\u8fdf"},
		{"analyzer", "\u5206\u6790"},
		{"limiter", "\u9650\u5236"},
	} {
		for _, needle := range needles {
			if strings.Contains(lower, strings.ToLower(needle)) {
				types++
				break
			}
		}
	}
	return types >= 2 || (types >= 1 && (strings.Contains(message, "\u4e24\u4e2a") || strings.Contains(message, "\u5169\u500b") || strings.Contains(lower, "both")))
}

// pluginControlEvalSeamEnv is the PLUGIN-CONTROL-EVAL-SEAM-1 test-only master
// switch (B4/C4 ablation-hook precedent: VIT_AUTOMATION_INTENT_ABLATION). When
// set to exactly "1" the four seams open together so the model-capability A/B
// arms can run without the product's semantic control machinery. Default unset
// keeps production behavior byte-for-byte; production startup paths never set
// this env.
const pluginControlEvalSeamEnv = "VIT_PLUGIN_CONTROL_EVAL_SEAM"

func pluginControlEvalSeamOpen() bool {
	return strings.TrimSpace(os.Getenv(pluginControlEvalSeamEnv)) == "1"
}

// pluginControlEvalSeamBareWriteEnv is the PLUGIN-CONTROL-EVAL-BAREFREE-1
// (card 318) test-only guard-permission seam, chat-side half of the same
// env key used by internal/agentloop: exactly "1" makes the typed
// generic-write guards (compressor/limiter/gate-expander/de-esser/
// transient-shaper/EQ/multiband) pass generic plugin.set_parameter
// requests through instead of blocking them, so the barewrite arm can
// measure real raw-write capability on guarded families. Unset keeps every
// guard byte-for-byte (fail-closed included); production startup paths
// never set it. Same pattern as the seams above.
const pluginControlEvalSeamBareWriteEnv = "VIT_PLUGIN_CONTROL_EVAL_SEAM_BARE_WRITE"

func pluginControlEvalSeamBareWriteOpen() bool {
	return strings.TrimSpace(os.Getenv(pluginControlEvalSeamBareWriteEnv)) == "1"
}

// applyPluginControlEvalSeamEntryRewrite is seam S1 (typed-takeover bypass) of
// PLUGIN-CONTROL-EVAL-SEAM-1: with the seam open, a semantic-entry decision
// classified as explicit_control (control_mode=typed_control) is reclassified
// as route=other / control_mode=ordinary_agent so the request flows through
// the ordinary agent tool loop instead of the typed planner. Authorization,
// scope, and confidence are preserved (action_requested is valid for "other"),
// and the reason is rewritten so the diversion stays auditable. Every other
// route — and the closed seam — returns the decision unchanged.
func applyPluginControlEvalSeamEntryRewrite(decision semanticEntryDecision) semanticEntryDecision {
	if !pluginControlEvalSeamOpen() || decision.Route != semanticEntryRouteExplicitControl {
		return decision
	}
	decision.Route = semanticEntryRouteOther
	decision.ControlMode = semanticEntryControlOrdinary
	decision.Reason = "plugin-control-eval seam S1: explicit control reclassified to the ordinary agent tool loop"
	return decision
}

func (s *Server) runAgentLoopChat(ctx context.Context, conversationID string, req ChatRequest, cfg config.EngineConfig) (resp ChatResponse, handled bool) {
	started := time.Now()
	// FALLBACK-2：切片边界是唯一同时握有 agentloop.Result（含终局 fallback 轨迹）
	// 与将要交付的 ChatResponse 的位置。把决策层终局判别折成一枚只读回执挂在
	// WorkflowData 上，调度器结算时只读回执、不猜；其它失败形态零变化。res 因此
	// 上提到函数头（各分支仍按原样赋值）。
	var res agentloop.Result
	defer func() {
		if handled {
			resp = bindSchedulerChainDecisionReceipt(resp, res)
		}
	}()
	defer func() {
		if s != nil && s.logger != nil && handled {
			s.logger.Info("[timing] agent_loop_chat total_ms=%d conversation=%s goal=%s mode=%s status=%s stop=%s completed_steps=%d executed=%d",
				time.Since(started).Milliseconds(), conversationID, resp.GoalID, resp.AgentMode, resp.GoalStatus, resp.StopReason, resp.CompletedSteps, len(resp.ExecutedKernelReply))
		}
	}()
	if s == nil || s.harness == nil {
		return ChatResponse{ConversationID: conversationID, Reply: "Agent 运行器暂时不可用。", Error: "agentloop_unavailable"}, true
	}
	userText := agentLoopUserText(req.Message)
	durableInvocationID := durableContinuationInvocationID(ctx)
	requestContext := contextWithoutUntrustedSemanticEntry(req.Context)
	if durableInvocationID != "" {
		// This context was loaded from the durable project snapshot by the
		// scheduler, not supplied by an HTTP caller. Preserve its authoritative
		// semantic/controller bindings and address the exact checkpoint.
		requestContext = cloneContext(req.Context)
		requestContext["durable_continuation_id"] = durableInvocationID
	}
	chatContext := contextWithUserMessage(requestContext, userText)
	chatContext = s.bindActiveOrchestrationController(conversationID, chatContext)
	injectCompositionPlanContext(chatContext) // COMPOSITION-PLAN-INJECT-1：有界作曲计划注入（无计划时不动）
	// LESSON-CHAT-WIRE-2 (540) 修复 B：活跃乐局会话 ⇒ lesson_context 注入。
	// 注入在三分支派发之前作用于 chatContext：fresh 分支直用 chatContext，
	// resume/continue 分支 mergeContext(cont.Context, chatContext) 继承——
	// 三分支的循环上下文因此都带 lesson_context（含最近作答回执）。无会话/
	// 未绑定/取不到状态 ⇒ 不写键（fail-closed；edu_jam 已注入时不覆盖）。
	s.injectLessonTeachingContext(ctx, chatContext)
	// 537 LEGAME-PERSONA-1（返工 R2，539 §8.1）：工程级画像有界注入挂到真实循环
	// 入口——fresh 与 resume 续轮都从本 chatContext 继承（collected 才写；additive）。
	s.injectLessonPersonaContext(ctx, chatContext)
	mode := agentModeFromContext(chatContext)
	if durableInvocationID != "" {
		if _, ok := s.resumeContinuationForChat(conversationID, chatContext); !ok {
			return ChatResponse{
				ConversationID: conversationID,
				Reply:          "Durable continuation checkpoint is unavailable; no new task was started.",
				GoalStatus:     string(agentruntime.StatusFailed),
				StopReason:     "durable_continuation_checkpoint_unavailable",
				Error:          "durable continuation checkpoint is unavailable or not claimed by this scheduler",
			}, true
		}
	}
	// MIXLAYER-M1-2: mix workflow queue requests are deterministic agent
	// faces — intercept before semantic-entry classification so the queue
	// read/write never depends on the classifier (run 194717: the annotation
	// command was classified semantic_entry_unresolved and swallowed before
	// the loop preflights could fire).
	if durableInvocationID == "" {
		if queueResp, queueHandled := s.handleMixWorkflowQueueChat(ctx, conversationID, mode, userText); queueHandled {
			return queueResp, true
		}
		// EDU-LEVEL-RUNTIME-B: the edu jam deterministic face (enter / status /
		// advance-check / closure confirm / exit) — same posture as the queue
		// face above: zero controller ownership, zero routing change (the jam
		// is an orthogonal overlay, never a routing candidate). Not-handled
		// turns only count pullback turns and may inject the pullback goal
		// into chatContext; the jam never steals a conversational turn.
		if jamResp, jamHandled := s.handleEduJamChat(ctx, conversationID, mode, userText, chatContext); jamHandled {
			return jamResp, true
		}
		// 537 LEGAME-PERSONA-1: the lesson persona pre-face (greeting choice
		// words + outstanding persona-question answers) — same deterministic
		// overlay posture as the jam face above: only closed word forms at the
		// greeting stage and an outstanding-question hold are intercepted;
		// every other turn passes through unchanged (never steals a turn).
		if personaResp, personaHandled := s.handleLessonPersonaChat(ctx, conversationID, mode, userText, chatContext); personaHandled {
			return personaResp, true
		}
	} // AGENT-SENDROUTE-SEMANTICS-1: concrete send-structure requests (share
	// phrasing plus >=2 named source tracks) are deterministic agent faces —
	// intercept before semantic-entry classification, same posture as the mix
	// workflow queue above, so the topology decision never depends on the
	// classifier. The send plan itself still waits for user confirmation.
	if sendReq, sendOK := s.coerceSendTopologyConnectRequest(ctx, userText, chatContext); sendOK {
		return s.runSendTopologyConnectWorkflow(ctx, conversationID, userText, chatContext, sendReq), true
	}
	if durableInvocationID == "" && isContinueMessage(req.Message) {
		if pending, ok := s.automaticContinuationForConversation(conversationID); ok {
			// M3-CHAT-HOST-CARRY-FIX-1 (forensics 面三 T1a): the bare-continue
			// swallow used to answer with attempt/status only, so every nudge
			// while the terminal slice ran in the background read as "queued"
			// with zero state — the writegate1 rounds never saw the pending
			// work's actual face (forensics report §3.1 step 2). Carry the
			// loop's current state (latest decision + proposal outline +
			// latest observation face + budget counters) inside the existing
			// WorkflowData map; no new protocol, the pendingmanager fields
			// stay authoritative.
			workflowData := map[string]any{
				"continuation_id": pending.ContinuationID, "status": pending.Status, "attempt": pending.Attempt,
			}
			if loop, loopOK := s.freeStateLoop(conversationID); loopOK {
				if summary := freeStateDecisionSummaryRow(loop); len(summary) > 0 {
					workflowData["free_state_summary"] = summary
				}
			}
			return ChatResponse{
				ConversationID: conversationID,
				TaskID:         pending.TaskID, GoalID: pending.GoalID, RunID: pending.RunID,
				SliceID: pending.CurrentSliceID, TurnID: pending.CurrentTurnID, OriginalIntent: pending.OriginalIntent,
				Reply:      "任务已在自动续跑队列中；这条消息不会创建新任务或重复执行。",
				GoalStatus: string(agentruntime.StatusWaitingContinue), StopReason: "automatic_continuation_already_scheduled",
				Workflow: "durable_continuation", WorkflowData: workflowData,
			}, true
		}
		if pending, ok := s.interactionContinuationForConversation(conversationID); ok {
			goalStatus := s.harness.RuntimeStatus(pending.GoalID).Status
			if goalStatus == "" || goalStatus == agentruntime.StatusIdle {
				goalStatus = agentruntime.StatusWaitingContinue
			}
			resp := ChatResponse{
				ConversationID: conversationID,
				TaskID:         pending.TaskID, GoalID: pending.GoalID, RunID: pending.RunID,
				SliceID: pending.CurrentSliceID, TurnID: pending.CurrentTurnID, OriginalIntent: pending.OriginalIntent,
				Reply:      "当前任务正在等待明确的确认、澄清或人工判断；单独说‘继续’不会越过这个交互边界。",
				GoalStatus: string(goalStatus), StopReason: "pending_interaction_requires_response",
				Workflow: "durable_continuation", WorkflowData: map[string]any{
					"continuation_id": pending.ContinuationID, "status": pending.Status,
					"pending_interaction": cloneContext(pending.PendingInteraction),
				},
			}
			// The bare-continue answer must still surface the waiting
			// confirmation as an answerable interaction request, or a driver
			// that only reads chat responses can never resolve the boundary
			// (2026-08-29 S3c smoke: the round-2 tick's confirmation absorbed
			// every nudge while staying invisible to the probe).
			if interactionID := firstStringFromMap(pending.PendingInteraction, "interaction_id"); interactionID != "" {
				if stored, storedOK := s.peekPendingInteraction(interactionID); storedOK {
					if request, requestOK := pendingInteractionConfirmationRequest(stored); requestOK {
						resp.InteractionRequests = append(resp.InteractionRequests, request)
					}
				}
			}
			return resp, true
		}
	}
	classificationRequired := mode != agentModePlan && durableInvocationID == "" && !isContinueMessage(req.Message) &&
		!contextBool(chatContext, "free_state_diagnostic_only") &&
		!s.hasActiveFreeStateReasoningLoop(conversationID) && !s.hasActiveOrchestrationController(conversationID)
	if classificationRequired {
		if _, continuing := s.resumeContinuationForChat(conversationID, chatContext); continuing {
			classificationRequired = false
		}
	}
	if classificationRequired {
		entryGoalID, entryRunID := goalIDsFromContext(chatContext)
		decision, err := s.planSemanticEntry(ctx, conversationID, userText, chatContext, cfg)
		// FIX-ASK-SILENT-GAP-1 ④：分类期不再静默——入口分类一有结局（成功或
		// 失败）就收掉 ask 受理时发出的忙碌事件；失败态对用户可见。
		s.emitSemanticEntryActivitySettled(conversationID, entryGoalID, entryRunID, err)
		if err != nil {
			// The frozen blind smoke must not silently fall back to legacy
			// mix.observe after the model-owned semantic entry failed. That
			// fallback cannot produce the required CCB observation receipt.
			if blindProjectSmokeContext(chatContext) {
				return semanticEntryServiceFailureResponse(conversationID, mode, err), true
			}
			chatContext = mergeContext(chatContext, map[string]any{"semantic_entry_unavailable": true})
			// FIX-ASK-SILENT-GAP-1 ③：入口分类失败 fail-open 时仍要跑一次本地
			//（零 LLM）容量事实评估——空工程/纯计数事实秒级短路作答，不再被
			// 放进 slice 管线（M2 现场 0 轨工程在 122s 静默后才进管线）。
			if resp, answered := s.semanticEntryUnavailableCapacityAnswer(ctx, conversationID, mode, userText, chatContext); answered {
				return resp, true
			}
		}
		if err == nil && decision.Route == semanticEntryRouteUnresolved {
			return s.semanticEntryUnresolvedChatResponse(conversationID, mode, &decision, nil), true
		}
		// PLUGIN-CONTROL-EVAL-SEAM-1 S1: with the seam open, control-class
		// requests bypass the typed takeover (see
		// applyPluginControlEvalSeamEntryRewrite); unset keeps the production
		// route decision byte-for-byte.
		decision = applyPluginControlEvalSeamEntryRewrite(decision)
		if err == nil {
			var routingIdentity CapabilityRouteRecord
			chatContext, routingIdentity = s.ensureCapabilityRoutingTask(userText, chatContext)
			decision, routingIdentity, err = s.planObservationFirstCapabilityRoute(ctx, conversationID, userText, chatContext, decision, routingIdentity)
			if err != nil {
				return s.semanticEntryUnresolvedChatResponse(conversationID, mode, &decision, err), true
			}
			if routingIdentity.ShortCircuit != nil {
				// AGENT-F3：容量评估事实已完全回答的请求（含空工程观察）在此
				// 直接作答——零闭包任务准入、零切片。
				return s.capacityFactShortCircuitResponse(conversationID, mode, routingIdentity), true
			}
			chatContext = contextWithSemanticEntryDecision(chatContext, decision)
			chatContext = contextWithCapabilityRoute(chatContext, routingIdentity)
		}
	}
	if !classificationRequired {
		var refreshErr error
		chatContext, refreshErr = s.refreshCapabilityRouteForRevision(ctx, conversationID, chatContext)
		if refreshErr != nil {
			return audioClosureControllerErrorResponse(conversationID, mode, refreshErr), true
		}
	}
	chatContext, projectMixOwner, projectMixActive, projectMixErr := s.prepareProjectMixController(conversationID, chatContext)
	if projectMixErr != nil {
		return audioClosureControllerErrorResponse(conversationID, mode, projectMixErr), true
	}
	if projectMixActive && !projectMixWorkflowV1Available(chatContext) {
		return s.projectMixUnavailableResponse(conversationID, mode, projectMixOwner, chatContext), true
	}
	chatContext, audioClosure, audioClosureActive, closureErr := s.prepareAudioClosureContext(conversationID, userText, chatContext)
	if closureErr != nil {
		return audioClosureControllerErrorResponse(conversationID, mode, closureErr), true
	}
	chatContext, freeStateActive := s.prepareFreeStateReasoningContext(conversationID, userText, chatContext)
	mode = agentModeFromContext(chatContext)
	// An internal free-state continuation must never resurrect a completed or
	// blocked reasoning loop. In particular, native-tool confirmations used to
	// settle the parent closure early; the next continuation then re-entered
	// semantic entry and started a fresh closure indefinitely. Return the
	// durable terminal decision directly so the caller can start a new task
	// explicitly if desired.
	if contextBool(chatContext, "free_state_internal_resume") {
		if loop, ok := freeStateLoopFromAny(chatContext["free_state_reasoning_loop"]); ok && !freeStateLoopActive(loop) {
			if freeStateLoopRoundPendingSettlement(loop) {
				// The loop ended while its applied round still owes the settle
				// report (fresh post-action evidence booked, no decision). The
				// settlement is model-owned: the server must neither force-settle
				// the closure with a limit reason nor project the goal completed —
				// either would permanently lose the settlement and report a clean
				// finish that never happened. Keep the current state instead
				// (loop terminal state untouched, closure untouched): the goal
				// stays waiting_continue, the scheduler completes this checkpoint,
				// and the unsettled round stays queryable for an explicit user
				// turn (2026-08-28 130901 smoke: 194ms empty "completed").
				return ChatResponse{ConversationID: conversationID, GoalID: loop.GoalID, RunID: loop.RunID,
					Reply:      "本轮实验改动后的证据已记录，但结算报告尚未产出，任务保持待继续状态；实验轮不会在无结算的情况下被标记完成。",
					GoalStatus: string(agentruntime.StatusWaitingContinue),
					StopReason: "d1_settlement_pending_loop_inactive", Workflow: "free_state_reasoning_loop",
					WorkflowData: map[string]any{"status": loop.Status, "free_state_reasoning_loop": freeStateLoopMap(loop),
						"mutation_performed": false, "settlement_pending": true},
				}, true
			}
			if audioClosureActive && s.audioClosures != nil {
				if current, tracked := s.audioClosures.ActiveForConversation(conversationID); tracked && !current.Terminal() {
					reason := audioclosure.StopRoundLimit
					if strings.EqualFold(strings.TrimSpace(loop.Status), "cancelled") {
						reason = audioclosure.StopCancelled
					}
					if settled, settleErr := (audioclosure.Driver{}).Settle(current, current.Revision, reason,
						firstNonEmpty(loop.LastError, "free-state reasoning loop is no longer active"), false, time.Now().UTC()); settleErr == nil {
						if s.audioClosures.Save(settled, current.Revision) == nil {
							s.settleAudioClosureOwner(settled)
							s.persistCurrentProjectWorkspace()
							return s.audioClosureResponse(conversationID, mode, settled, agentloop.Result{GoalID: settled.GoalID, RunID: settled.RunID}), true
						}
					}
				}
			}
			return ChatResponse{ConversationID: conversationID, GoalID: loop.GoalID, RunID: loop.RunID,
				Reply:      firstNonEmpty(loop.LastError, "free-state reasoning loop has ended; no further automatic action was started."),
				GoalStatus: string(agentruntime.StatusCompleted), Workflow: "free_state_reasoning_loop",
				StopReason:   firstNonEmpty(loop.LastError, "free_state_loop_inactive"),
				WorkflowData: map[string]any{"status": loop.Status, "free_state_reasoning_loop": freeStateLoopMap(loop), "mutation_performed": false},
			}, true
		}
	}
	messageLoop := s.newAgentMessageLoop(cfg, mode)
	legacyRunner := s.newAgentLoopRunner(cfg, mode)
	loopBudget := func(context map[string]any) agentloop.Budget {
		budget := agentLoopBudgetForContext(mode, context)
		if audioClosureActive {
			budget = audioClosureMessageLoopBudget(budget, context)
		}
		return budget
	}
	if freeStateActive && isContinueMessage(req.Message) {
		if response, resumed := s.resumeFreeStateMaterialization(ctx, conversationID, mode, chatContext, cfg); resumed {
			return s.bindFreeStateContextToResponse(response, chatContext), true
		}
	}
	if audioClosureActive {
		if audioClosure.Terminal() {
			return s.audioClosureResponse(conversationID, mode, audioClosure, agentloop.Result{GoalID: audioClosure.GoalID, RunID: audioClosure.RunID}), true
		}
		var admitted bool
		audioClosure, admitted, closureErr = s.admitAudioClosureRound(audioClosure)
		chatContext = bindAudioClosureContext(chatContext, audioClosure)
		if closureErr != nil {
			return audioClosureControllerErrorResponse(conversationID, mode, closureErr), true
		}
		if !admitted || audioClosure.Terminal() {
			return s.audioClosureResponse(conversationID, mode, audioClosure, agentloop.Result{GoalID: audioClosure.GoalID, RunID: audioClosure.RunID}), true
		}
	}

	if isContinueMessage(req.Message) {
		cont, ok := s.goalContinuationForConversation(conversationID)
		if !ok {
			goalID, runID := goalIDsFromContext(req.Context)
			return ChatResponse{
				ConversationID: conversationID,
				AgentMode:      mode,
				GoalID:         goalID,
				RunID:          runID,
				Reply:          "当前没有可继续的暂停任务。",
				GoalStatus:     string(s.harness.RuntimeStatus("").Status),
				StopReason:     "no_continuation",
			}, true
		}
		cont.Context = mergeContext(cont.Context, chatContext)
		mode = agentModeFromContext(cont.Context)
		projectPath := projectPathFromChatContext(cont.Context)
		cont.State = s.harness.UserStateSummary(ctx)
		cont.ProjectHistory = s.harness.ProjectHistorySummaryForProject(ctx, cont.GoalID, projectPath)
		if len(cont.ProjectHistory) > 0 {
			cont.State = cloneContext(cont.State)
			cont.State["project_history"] = cont.ProjectHistory
		}
		if useLegacyPlannerLoop() || len(cont.Conversation) == 0 {
			cont.Conversation = s.recentConversationMessages(conversationID, 8, cont.ProjectHistory)
		}
		toolContext := s.agentLoopToolContext(mode, cont.UserText, cont.Context)
		cont.CatalogSummary = toolContext.CatalogSummary
		cont.AllowedTools = toolContext.AllowedTools
		cont.Budget = loopBudget(cont.Context)
		if useLegacyPlannerLoop() && !freeStateActive {
			res = legacyRunner.Continue(ctx, cont)
		} else {
			res = messageLoop.Continue(ctx, cont)
		}
	} else if cont, ok := s.resumeContinuationForChat(conversationID, chatContext); ok && shouldResumeGoalFromStatus(s.harness.RuntimeStatus(cont.GoalID).Status) {
		// LESSON-CONTINUATION-TURN-1 (547 A1)：活跃乐局会话的续轮按当前学生
		// 消息判定（cont.UserText=当前句；Summary 不动）——语义入口、
		// capability 面与终答闸门都读当前句。544 Q2：合并文本把答错后的
		// 「提示我一下」判成对先前请求的澄清；且 UserText 在 goal 内只追加
		// 不刷新、续跑片继承。非乐局轮保持既有合并文本逐字节不变。
		if lessonSessionContextActive(chatContext) && strings.TrimSpace(userText) != "" {
			cont.UserText = userText
		} else {
			cont.UserText = agentLoopContinuationUserText(cont, userText)
		}
		cont.Context = mergeContext(cont.Context, chatContext)
		mode = agentModeFromContext(cont.Context)
		projectPath := projectPathFromChatContext(cont.Context)
		cont.State = s.harness.UserStateSummary(ctx)
		cont.ProjectHistory = s.harness.ProjectHistorySummaryForProject(ctx, cont.GoalID, projectPath)
		if len(cont.ProjectHistory) > 0 {
			cont.State = cloneContext(cont.State)
			cont.State["project_history"] = cont.ProjectHistory
		}
		if useLegacyPlannerLoop() || len(cont.Conversation) == 0 {
			cont.Conversation = s.recentConversationMessages(conversationID, 8, cont.ProjectHistory)
		}
		toolContext := s.agentLoopToolContext(mode, cont.UserText, cont.Context)
		cont.CatalogSummary = toolContext.CatalogSummary
		cont.AllowedTools = toolContext.AllowedTools
		cont.Budget = loopBudget(cont.Context)
		if useLegacyPlannerLoop() && !freeStateActive {
			res = legacyRunner.Continue(ctx, cont)
		} else {
			res = messageLoop.Continue(ctx, cont)
		}
	} else {
		goalID, runID := s.freshAgentLoopGoalIDs(chatContext)
		projectPath := projectPathFromChatContext(chatContext)
		projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		state := s.harness.UserStateSummary(ctx)
		if len(projectHistory) > 0 {
			state = cloneContext(state)
			state["project_history"] = projectHistory
		}
		toolContext := s.agentLoopToolContext(mode, userText, chatContext)
		executionMemory := s.agentLoopExecutionMemoryForConversation(conversationID)
		if useLegacyPlannerLoop() && !freeStateActive {
			res = legacyRunner.Start(ctx, agentloop.Input{
				GoalID:          goalID,
				RunID:           runID,
				UserText:        userText,
				Summary:         userText,
				Context:         chatContext,
				ProjectHistory:  projectHistory,
				Conversation:    s.freshAgentLoopConversation(conversationID, userText, projectHistory),
				State:           state,
				CatalogSummary:  toolContext.CatalogSummary,
				AllowedTools:    toolContext.AllowedTools,
				Budget:          loopBudget(chatContext),
				ExecutionMemory: executionMemory,
			})
		} else {
			res = messageLoop.Start(ctx, agentloop.Input{
				GoalID:          goalID,
				RunID:           runID,
				UserText:        userText,
				Summary:         userText,
				Context:         chatContext,
				ProjectHistory:  projectHistory,
				Conversation:    s.freshAgentLoopConversation(conversationID, userText, projectHistory),
				State:           state,
				CatalogSummary:  toolContext.CatalogSummary,
				AllowedTools:    toolContext.AllowedTools,
				Budget:          loopBudget(chatContext),
				ExecutionMemory: executionMemory,
			})
		}
	}
	if res.Status == agentruntime.StatusStopped {
		goal, checkpoint := s.finalizeStoppedTurn(ctx, conversationID, res.GoalID, res.RunID, "user_stop")
		resp := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
		resp.GoalStatus = string(agentruntime.StatusStopped)
		resp.StopReason = "stop_turn_completed"
		resp.Reply = "已停止当前 Turn；不会再启动新的实验动作。"
		resp.WorkflowData = mergeContext(resp.WorkflowData, map[string]any{"stop_turn": true, "checkpoint_ref": checkpoint, "goal_status": goal.Status})
		return s.bindFreeStateContextToResponse(resp, chatContext), true
	}
	if freeStateActive {
		if observation := freeStateCCBObservation(res); observation != nil {
			res.RecentObservation = observation
		}
		// B-FREE-STATE-INSTRUMENT-HANDOFF-1: capture the status the model
		// actually returned this turn before recordFreeStateDecision rewrites
		// res.FreeStateDecision from the durable loop (the narrow fallback is
		// only legal on a genuine capability_blocked decision).
		freeStateTurnStatus := ""
		if res.FreeStateDecision != nil {
			freeStateTurnStatus = strings.TrimSpace(res.FreeStateDecision.Status)
		}
		loop, _ := s.recordFreeStateDecision(conversationID, res)
		if loop.LatestDecision != nil {
			res.FreeStateDecision = loop.LatestDecision
		}
		res.RecentObservation = loop.LatestObservation
		chatContext = mergeContext(chatContext, map[string]any{"free_state_reasoning_loop": freeStateLoopMap(loop)})
		chatContext = s.bindFreeStateAuthoritativeTrack(conversationID, chatContext)
		// B2-A FIX-FREE-STATE-HANDOFF-TARGET-1: resolve the handoff with the
		// active-audition target priority and the instrument guard BEFORE the
		// settled boundary face. A target without a Juicy SF / Surge XT
		// instrument never re-enters the preset loop: the host explains the
		// audio limitation / offers candidates instead.
		plan := s.freeStateInstrumentHandoffForTurn(ctx, userText, chatContext, loop, freeStateTurnStatus)
		if plan.Reenter {
			handoff := plan.Handoff
			converted := plan.Converted
			if converted {
				loop = s.recordFreeStateCapabilityBlockedHandoff(loop, handoff)
				chatContext = mergeContext(chatContext, map[string]any{"free_state_reasoning_loop": freeStateLoopMap(loop)})
			}
			if response, handed := s.runFreeStateInstrumentHandoff(ctx, conversationID, mode, userText, chatContext, loop, handoff, converted, plan.Active, plan.HasActive, audioClosureActive, audioClosure, cfg); handed {
				return s.bindFreeStateContextToResponse(response, chatContext), true
			}
		}
		if plan.NoInstrument {
			response := s.freeStateHandoffNoInstrumentResponse(conversationID, mode, loop, plan)
			return s.bindFreeStateContextToResponse(response, chatContext), true
		}
		awaitingAction := strings.EqualFold(loop.Status, "awaiting_action") && res.FreeStateDecision != nil &&
			strings.EqualFold(res.FreeStateDecision.Status, agentloop.FreeStateNeedsAction)
		awaitingExperiment := strings.EqualFold(loop.Status, "awaiting_experiment") && res.FreeStateDecision != nil &&
			strings.EqualFold(res.FreeStateDecision.Status, agentloop.FreeStateNeedsExperiment)
		if !awaitingAction && !awaitingExperiment {
			if audioClosureActive {
				audioClosure, closureErr = s.recordAudioClosureRound(audioClosure, res, chatContext)
				if closureErr != nil {
					return audioClosureControllerErrorResponse(conversationID, mode, closureErr), true
				}
				chatContext = bindAudioClosureContext(chatContext, audioClosure)
			}
			return s.bindFreeStateContextToResponse(s.settledTurnFaceResponse(conversationID, mode, res, loop, audioClosureActive, audioClosure), chatContext), true
		}
		if awaitingExperiment {
			// FS-STOP-APPLY-1 Part A: a decision that returned while a user
			// stop is pending must not apply its intervention. The application
			// face below (improvementProposalResponse → full-access
			// executePendingMixTickCandidate) runs after the message loop
			// returned — outside every runner checkpoint — so the stop latch
			// RequestGoalStop set is re-read here, between "LLM decision
			// returned" and "intervention executed" (2026-10-01 18:34 live
			// case: EQ applied 6s after the user pressed stop).
			if response, stopped := s.stopPendingExperimentProposalResponse(ctx, conversationID, mode, res); stopped {
				return s.bindFreeStateContextToResponse(response, chatContext), true
			}
			if audioClosureActive {
				audioClosure, closureErr = s.recordAudioClosureRound(audioClosure, res, chatContext)
				if closureErr != nil {
					return audioClosureControllerErrorResponse(conversationID, mode, closureErr), true
				}
				chatContext = bindAudioClosureContext(chatContext, audioClosure)
			}
			response := s.improvementProposalResponse(conversationID, mode, res, chatContext)
			if audioClosureActive {
				response, audioClosure = s.bindAudioClosureCapabilityHandoff(response, audioClosure)
			}
			return s.bindFreeStateContextToResponse(response, chatContext), true
		}
		userText = strings.TrimSpace(res.FreeStateDecision.RemainingIntent)
		chatContext = mergeContext(chatContext, map[string]any{
			"free_state_route_authorized": true,
			"free_state_processor_type":   strings.ToLower(strings.TrimSpace(res.FreeStateDecision.ProcessorType)),
			"goal_id":                     res.GoalID,
			"run_id":                      res.RunID,
		})
		if intent := freeStateProcessorIntentMap(res.FreeStateDecision); len(intent) > 0 {
			chatContext["free_state_semantic_processor_intent"] = intent
		}
	}
	if audioClosureActive {
		audioClosure, closureErr = s.recordAudioClosureRound(audioClosure, res, chatContext)
		if closureErr != nil {
			return audioClosureControllerErrorResponse(conversationID, mode, closureErr), true
		}
		chatContext = bindAudioClosureContext(chatContext, audioClosure)
		if audioClosure.Terminal() {
			return s.bindFreeStateContextToResponse(s.audioClosureResponse(conversationID, mode, audioClosure, res), chatContext), true
		}
	}
	if projectMixActive {
		response := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
		return s.projectMixControllerResponse(response, projectMixOwner, res), true
	}
	if freeStateRouteAuthorized(chatContext) {
		response, routed := s.routeOrdinaryAgentTreatmentStrategy(ctx, conversationID, mode, userText, chatContext, res, cfg)
		if !routed {
			base := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
			if audioClosureActive {
				base = bindAudioClosureToResponse(base, audioClosure)
			}
			return s.bindFreeStateContextToResponse(base, chatContext), true
		}
		response = s.makeFreeStateMaterializationResumable(conversationID, chatContext, res, response)
		if audioClosureActive {
			response, audioClosure = s.bindAudioClosureCapabilityHandoff(response, audioClosure)
		}
		return s.bindFreeStateContextToResponse(response, chatContext), true
	}
	entryDecision, entryVerified := semanticEntryDecisionFromContext(chatContext)
	entryUnavailable := contextBool(chatContext, "semantic_entry_unavailable")
	if res.SemanticAction == nil && !entryUnavailable && (!entryVerified || entryDecision.Route == semanticEntryRouteOther) && ordinaryAgentPluginRecommendationIntent(userText, chatContext) {
		return s.bindFreeStateContextToResponse(s.ordinaryAgentPluginRecommendationResponse(ctx, conversationID, mode, userText, chatContext, res, cfg), chatContext), true
	}
	if res.SemanticAction != nil {
		if entryVerified || entryUnavailable {
			res.SemanticAction = nil
			res.Error = "semantic_entry forbids direct semantic_action materialization outside the governed free-state handoff"
			res.StopReason = "semantic_entry_direct_family_materialization_denied"
			res.Status = agentruntime.StatusFailed
			return s.chatResponseFromAgentLoopResult(conversationID, mode, res), true
		}
		req.Context = chatContext
		return s.bindFreeStateContextToResponse(s.materializeAgentSemanticEQAction(ctx, conversationID, req, mode, res), chatContext), true
	}
	response := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
	if audioClosureActive {
		response = bindAudioClosureToResponse(response, audioClosure)
	}
	return s.bindFreeStateContextToResponse(response, chatContext), true
}

func blindProjectSmokeContext(requestContext map[string]any) bool {
	return contextBool(requestContext, "blind_experiment") &&
		strings.EqualFold(firstStringFromMap(requestContext, "interaction_path"), "blind_project_smoke")
}

// capacityFactShortCircuitResponse answers a capacity-fact question directly
// from the structural assessment the route already observed (AGENT-F3). The
// routing goal is settled honestly: it owns no closure task and no slice, and
// the answer's receipt (kind, evidence refs, assessment) rides WorkflowData.
func (s *Server) capacityFactShortCircuitResponse(conversationID, mode string, record CapabilityRouteRecord) ChatResponse {
	if s.harness != nil && record.GoalID != "" {
		s.harness.CompleteGoal(record.GoalID, nil)
	}
	return ChatResponse{
		ConversationID: conversationID,
		TaskID:         record.TaskID,
		GoalID:         record.GoalID,
		RunID:          record.RunID,
		OriginalIntent: record.OriginalIntent,
		Reply:          record.ShortCircuit.Answer,
		AgentMode:      mode,
		GoalStatus:     string(agentruntime.StatusCompleted),
		StopReason:     "capacity_fact_short_circuit",
		Workflow:       "capacity_fact_direct_answer",
		WorkflowData: map[string]any{
			"kind": record.ShortCircuit.Kind, "evidence_refs": record.ShortCircuit.EvidenceRefs,
			"capacity_assessment": *record.Assessment,
		},
	}
}

func semanticEntryServiceFailureResponse(conversationID, mode string, err error) ChatResponse {
	message := "semantic entry model request failed"
	if err != nil {
		message += ": " + err.Error()
	}
	return ChatResponse{
		ConversationID: conversationID,
		AgentMode:      mode,
		Reply:          "开放语义处理因模型服务暂时不可用而暂停；未执行观察或工程修改。",
		Error:          message,
		GoalStatus:     string(agentruntime.StatusWaitingContinue),
		StopReason:     "transient_llm_error",
		Workflow:       "semantic_entry",
		WorkflowData: map[string]any{
			"status":             "transient_llm_error",
			"mutation_performed": false,
		},
	}
}

func (s *Server) semanticEQPluginSelectionRequiredResponse(conversationID, mode, userText string, requestContext map[string]any, res agentloop.Result) ChatResponse {
	trackID := firstStringFromMap(requestContext, "selected_track_id", "selected_plugin_track_id")
	trackName := firstStringFromMap(requestContext, "selected_track_name")
	res.ExecutionMemory.PendingMixTreatment = nil
	res.Status = agentruntime.StatusCompleted
	res.StopReason = ""
	res.Error = ""
	res.Continuation = nil
	res.Reply = "当前选中轨道尚未选择可执行的 EQ。已保留听感目标和观察证据，但没有创建旧式 profile/learn 方案，也没有加载插件或写入参数；下一步需要进入效果器推荐与选择。"
	resp := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
	resp.NeedsConfirmation = false
	resp.Workflow = "plugin_selection_required"
	resp.WorkflowData = map[string]any{
		"schema_version":      "plugin_selection_required.v1",
		"status":              "required",
		"processor_type":      "eq",
		"listening_goal":      strings.TrimSpace(userText),
		"target_ref":          map[string]any{"kind": "track", "id": trackID, "label": trackName},
		"selection_performed": false,
		"mutation_performed":  false,
		"next_stage":          "plugin_recommendation_and_selection",
	}
	if res.RecentObservation != nil {
		texts := semanticEQRecursiveText(res.RecentObservation.Summary)
		if observationID := semanticEQFirstRecursive(texts, "observation_id"); observationID != "" {
			resp.WorkflowData["observation_id"] = observationID
			resp.WorkflowData["evidence_refs"] = []string{"mix.observe:" + observationID}
		}
	}
	return resp
}

// agentLoopContextWithGenericEQTopology supplies deterministic structural
// constraints only after an upstream family-owned caller has authorized the
// exact EQ topology read. It is intentionally inert for ordinary entry turns;
// the semantic entry arbiter must not receive a pre-family EQ hint.
func (s *Server) agentLoopContextWithGenericEQTopology(ctx context.Context, userText string, requestContext map[string]any) map[string]any {
	if !contextBool(requestContext, "semantic_eq_topology_authorized") {
		return requestContext
	}
	if s == nil || !agentLoopNeedsGenericEQTopology(userText, requestContext) {
		return requestContext
	}
	trackID := firstStringFromMap(requestContext, "selected_plugin_track_id", "selected_track_id")
	pluginID := firstStringFromMap(requestContext, "selected_plugin_id")
	if trackID == "" || pluginID == "" {
		return requestContext
	}
	_, summary, err := s.readLiveEQControlSurface(ctx, trackID, pluginID)
	if err != nil || len(summary) == 0 {
		return requestContext
	}
	out := cloneContext(requestContext)
	if out == nil {
		out = map[string]any{}
	}
	out["generic_eq_topology"] = semanticEQTopologyPromptSummary(trackID, pluginID, summary)
	return out
}

func agentLoopNeedsGenericEQTopology(userText string, requestContext map[string]any) bool {
	if !contextHasAnyValue(requestContext, "selected_plugin_id") {
		return false
	}
	return ordinaryAgentSemanticEQTextTopic(userText)
}
func (s *Server) recentConversationMessages(conversationID string, limit int, projectHistory map[string]any) []llm.Message {
	if s == nil || limit == 0 {
		return nil
	}
	return s.conversationHistory(context.Background(), conversationID, limit, projectHistory)
}

func (s *Server) freshAgentLoopConversation(conversationID, userText string, projectHistory map[string]any) []llm.Message {
	if !freshAgentLoopNeedsRecentConversation(userText) {
		return nil
	}
	return s.recentConversationMessages(conversationID, 8, projectHistory)
}

func (s *Server) freshAgentLoopGoalIDs(chatContext map[string]any) (string, string) {
	goalID, runID := goalIDsFromContext(chatContext)
	if s == nil || s.harness == nil || strings.TrimSpace(goalID) == "" {
		return goalID, runID
	}
	if isTerminalGoalStatus(s.harness.RuntimeStatus(goalID).Status) {
		return "", ""
	}
	return goalID, runID
}

func freshAgentLoopNeedsRecentConversation(userText string) bool {
	text := strings.ToLower(strings.TrimSpace(userText))
	if text == "" {
		return false
	}
	for _, needle := range []string{
		"继续", "接着", "刚才", "上次", "上一", "前面", "之前", "同样", "一样", "再来", "照着", "基于",
		"continue", "resume", "again", "same as", "as before", "previous", "last time",
	} {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func (s *Server) newAgentLoopRunner(cfg config.EngineConfig, mode string) agentloop.Runner {
	return agentloop.Runner{
		Runtime:  s.harness.Runtime(),
		Planner:  planner.LLMPlanner{Client: s.llm, Config: cfg},
		Executor: s.newAgentLoopExecutor(cfg),
		Budget:   agentLoopBudgetForMode(mode),
	}
}

func (s *Server) newAgentMessageLoop(cfg config.EngineConfig, mode string) *agentloop.MessageLoop {
	return &agentloop.MessageLoop{
		Runtime:  s.harness.Runtime(),
		Client:   s.llm,
		Config:   cfg,
		Executor: s.newAgentLoopExecutor(cfg),
		Budget:   agentLoopBudgetForMode(mode),
		Logger:   s.logger,
	}
}

func agentLoopBudgetForContext(mode string, requestContext map[string]any) agentloop.Budget {
	if contextBool(requestContext, "free_state_diagnostic_only") {
		// Catalog discovery, optional structure discovery, one rejected exact
		// view set, one usable diagnostic bundle, and the terminal conclusion
		// can require five model turns. The observation window gate prevents
		// this extra turn from becoming another observation cycle.
		return agentloop.Budget{MaxTurns: 5, MaxToolCalls: 6, Timeout: 210 * time.Second}
	}
	budget := agentLoopBudgetForMode(mode)
	loop := firstMapFromAny(requestContext["free_state_reasoning_loop"])
	settleTurnPending := strings.EqualFold(strings.TrimSpace(firstStringFromMap(loop, "decision_phase")), freeStatePhasePostActionEvaluation)
	if typedLoop, ok := freeStateLoopFromAny(requestContext["free_state_reasoning_loop"]); ok && freeStateLoopRoundPendingSettlement(typedLoop) {
		// The settle turn is owed even when the deterministic post-action
		// booking cleared requires_post_action_observation and the stored
		// decision_phase fell back to processor_selection (2026-08-28 19:49
		// smoke: the settle slice ran without the +4 headroom and burned its
		// turns on gate feedback retries).
		settleTurnPending = true
	}
	if settleTurnPending {
		// The post-apply settle turn often needs the final-gate feedback cycle
		// (bare terminals are refused until the structured settle report is
		// emitted). Pre-apply reasoning has already consumed most of the run's
		// turn budget, so without this headroom the gate feedback can never
		// retry and the round strands without materiality (2026-08-28 12:50
		// smoke: settle turns 5-6 ended limit_reached after one call each).
		budget.MaxTurns += 4
		if budget.Timeout > 0 {
			budget.Timeout += 120 * time.Second
		}
	}
	return budget
}

func (s *Server) newAgentLoopExecutor(cfg config.EngineConfig) agentloop.ToolExecutor {
	return pluginGrabberWorkflowExecutor{
		server: s,
		base:   executorpkg.New(s.harness),
		cfg:    cfg,
	}
}

type pluginGrabberWorkflowExecutor struct {
	server *Server
	base   agentloop.ToolExecutor
	cfg    config.EngineConfig
}

func (e pluginGrabberWorkflowExecutor) RunToolCall(ctx context.Context, in executorpkg.Input) (executorpkg.Result, error) {
	toolCallID := strings.TrimSpace(in.ToolCall.ID)
	if toolCallID == "" {
		toolCallID = "tool_goal_step"
	}
	// LESSON-LLM-WIRE-1：lesson.* 教学环工具在聊天执行器最前面截获，与
	// /agent/invoke 的 handleInvoke 截获同源（invokeLessonTeaching）：纯引擎调用、
	// 零内核命令、零 harness 调用，因此放在 free-state 守卫与 typed-plugin 确认
	// 之前（那些门约束的是写内核的工具）。身份由 invokeLessonTeaching 内经
	// harness.CurrentProjectIdentity 取，args 里的 project_path/project_uuid 不参与
	// 寻址。handled=false（非 lesson 工具）原样继续，其它工具路径不变。
	if e.server != nil {
		if resp, handled := e.server.invokeLessonTeaching(ctx, harness.InvokeRequest{
			Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args),
			Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context),
			Source: firstNonEmpty(in.Source, "agentloop"), Confirmed: in.Confirmed,
			GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
		}); handled {
			out := executorpkg.Result{ToolCallID: toolCallID, Tool: in.ToolCall.Tool, Status: fmt.Sprint(resp["status"])}
			if r, ok := resp["result"]; ok {
				out.Result = map[string]any{"result": r}
			}
			// 失败如实：引擎错误原文透传，不吞成 ok。
			if msg, ok := resp["error"].(string); ok {
				out.Error = msg
			}
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
	}
	authorityConfirmed := in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull
	if reason := freeStateInvokeMutationReason(harness.InvokeRequest{
		Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context), Confirmed: authorityConfirmed,
	}); reason != "" {
		out := executorpkg.Result{ToolCallID: toolCallID, Tool: in.ToolCall.Tool, CommandName: "free_state_mutation_forbidden", Status: "error", Error: reason,
			Result: map[string]any{"status": "rejected", "rejection_code": "free_state_mutation_forbidden", "mutation_performed": false}}
		if e.server != nil {
			e.server.emitToolItemCompleted(in, out, nil)
		}
		return out, nil
	}
	if response, needsConfirmation := typedPluginApplyConfirmationResponse(harness.InvokeRequest{
		Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context), Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull,
	}); needsConfirmation {
		out := executorpkg.Result{
			ToolCallID:           toolCallID,
			Tool:                 response.Tool,
			CommandName:          response.CommandName,
			Status:               response.Status,
			RequiresConfirmation: true,
			Preview:              response.Preview,
			Result:               response.Result,
			Response:             response,
		}
		if e.server != nil {
			e.server.emitToolItemCompleted(in, out, nil)
		}
		return out, nil
	}
	if e.server != nil {
		e.server.emitToolItemStarted(in, toolCallID)
	}
	if e.server != nil && mixWorkflowQueueToolRequest(in.ToolCall) {
		out, err := e.invokeMixWorkflowQueueTool(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	// MIXLAYER-M1-5: mix.report rides the base executor (it is a registered
	// catalog tool) and is enriched chat-side with the queue node-state view
	// after a successful result — the F1 review must see the experiment line
	// and the node queue, not only the ledger account.
	if e.server != nil && mixReportToolRequest(in.ToolCall) {
		out, err := e.invokeMixReportTool(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyEQEditsToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyEQEdits(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberSetEQPointToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberSetEQPoint(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectGateExpanderToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectGateExpander(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyGateExpanderToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyGateExpander(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectTransientShaperToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectTransientShaper(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyTransientShaperToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyTransientShaper(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectMultibandToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectMultiband(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyMultibandToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyMultiband(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectReverbToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectReverb(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyReverbToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyReverb(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectDelayToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectDelay(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyDelayToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyDelay(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectLimiterToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectLimiter(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectDeEsserToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectDeEsser(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyDeEsserToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyDeEsser(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectSpectralDynamicsToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectSpectralDynamics(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyLimiterToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyLimiter(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberInspectCompressorToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberInspectCompressor(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if e.server != nil && isPluginGrabberApplyCompressorToolCall(in.ToolCall) {
		out, err := e.invokePluginGrabberApplyCompressor(ctx, in, toolCallID)
		e.server.emitToolItemCompleted(in, out, err)
		return out, err
	}
	if toolpolicy.IsRetiredPluginControlTool(firstNonEmpty(strings.TrimSpace(in.ToolCall.Tool), cleanContextText(in.ToolCall.Command["cmd"]), cleanContextText(in.ToolCall.Command["command"]), cleanContextText(in.ToolCall.Command["tool"]))) {
		out := executorpkg.Result{
			ToolCallID:  toolCallID,
			Tool:        strings.TrimSpace(in.ToolCall.Tool),
			CommandName: "plugin_control_retired",
			Status:      "error",
			Error:       "retired plugin control surfaces are unavailable; inspect live parameters or use a deterministic typed tool",
		}
		if e.server != nil {
			e.server.emitToolItemCompleted(in, out, nil)
		}
		return out, nil
	}
	if e.server != nil && agentLoopSelectedPluginEQProviderFallbackLoadBlocked(in) {
		out := executorpkg.Result{
			ToolCallID:  toolCallID,
			Tool:        firstNonEmpty(strings.TrimSpace(in.ToolCall.Tool), "plugin.load_to_rack"),
			CommandName: "plugin.load_to_rack",
			Status:      "ok",
			Result: map[string]any{
				"status":                "blocked",
				"blocker":               "selected_plugin_provider_fallback_forbidden",
				"message":               "当前已选择一个插件实例；普通 EQ 控制不能因为该实例没有 verified Provider 而自动加载或替换为另一款插件。请使用当前实例的 staging/verified 路径，或明确要求加载指定插件。",
				"required_control_tool": "plugin_grabber.apply_eq_edits",
				"plugin_loading":        "requires_explicit_user_request",
			},
		}
		e.server.emitToolItemCompleted(in, out, nil)
		return out, nil
	}
	if e.server != nil && isPluginSetParameterToolCall(in.ToolCall) {
		if out, blocked := e.blockEQOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockMultibandOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockTransientShaperOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockGateExpanderOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockLimiterOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockDeEsserOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
		if out, blocked := e.blockCompressorOwnedGenericParameterWrite(ctx, in, toolCallID); blocked {
			e.server.emitToolItemCompleted(in, out, nil)
			return out, nil
		}
	}
	out, err := e.base.RunToolCall(ctx, in)
	if e.server != nil {
		if strings.TrimSpace(out.ToolCallID) == "" {
			out.ToolCallID = toolCallID
		}
		e.server.emitToolItemCompleted(in, out, err)
	}
	return out, err
}

func (e pluginGrabberWorkflowExecutor) blockEQOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input, toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardEQOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName, Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func (e pluginGrabberWorkflowExecutor) blockMultibandOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input, toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardMultibandOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName, Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func isPluginGrabberInspectGateExpanderToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectGateExpanderTool || name == pluginGrabberInspectGateExpanderCommand
}

func isPluginGrabberApplyGateExpanderToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyGateExpanderTool || name == pluginGrabberApplyGateExpanderCommand
}

func isPluginGrabberInspectTransientShaperToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectTransientShaperTool || name == pluginGrabberInspectTransientShaperCommand
}

func isPluginGrabberApplyTransientShaperToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyTransientShaperTool || name == pluginGrabberApplyTransientShaperCommand
}

func isPluginGrabberInspectMultibandToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectMultibandTool || name == pluginGrabberInspectMultibandCommand
}

func isPluginGrabberApplyMultibandToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyMultibandTool || name == pluginGrabberApplyMultibandCommand
}

func isPluginGrabberInspectLimiterToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectLimiterTool || name == pluginGrabberInspectLimiterCommand
}

func isPluginGrabberInspectReverbToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectReverbTool || name == pluginGrabberInspectReverbCommand
}

func isPluginGrabberApplyReverbToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyReverbTool || name == pluginGrabberApplyReverbCommand
}

func isPluginGrabberInspectDelayToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectDelayTool || name == pluginGrabberInspectDelayCommand
}

func isPluginGrabberApplyDelayToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyDelayTool || name == pluginGrabberApplyDelayCommand
}

func isPluginGrabberInspectDeEsserToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectDeEsserTool || name == pluginGrabberInspectDeEsserCommand
}

func isPluginGrabberApplyDeEsserToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyDeEsserTool || name == pluginGrabberApplyDeEsserCommand
}

func isPluginGrabberInspectSpectralDynamicsToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectSpectralDynamicsTool || name == pluginGrabberInspectSpectralDynamicsCommand
}

func isPluginGrabberApplyLimiterToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyLimiterTool || name == pluginGrabberApplyLimiterCommand
}

func isPluginGrabberInspectCompressorToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberInspectCompressorTool || name == pluginGrabberInspectCompressorCommand
}

func isPluginGrabberApplyCompressorToolCall(call planner.ToolCall) bool {
	name := agentLoopPluginToolCallName(call)
	return name == pluginGrabberApplyCompressorTool || name == pluginGrabberApplyCompressorCommand
}

func isPluginSetParameterToolCall(call planner.ToolCall) bool {
	switch agentLoopPluginToolCallName(call) {
	case "plugin.set_parameter", "plugin_set_parameter", "set_plugin_param":
		return true
	default:
		return false
	}
}

func agentLoopPluginToolCallName(call planner.ToolCall) string {
	name := strings.ToLower(strings.TrimSpace(call.Tool))
	if name != "" && name != "daw.invoke" && name != "daw_invoke" {
		return name
	}
	for _, row := range []map[string]any{workflowCommandArgs(call.Command), workflowCommandArgs(call.Args)} {
		if name = strings.ToLower(firstNonEmpty(cleanContextText(row["cmd"]), cleanContextText(row["command"]), cleanContextText(row["tool"]))); name != "" {
			return name
		}
	}
	return strings.ToLower(strings.TrimSpace(call.Tool))
}

func pluginToolCallArgs(call planner.ToolCall) map[string]any {
	out := workflowCommandArgs(call.Command)
	for key, value := range workflowCommandArgs(call.Args) {
		out[key] = value
	}
	return out
}

func (e pluginGrabberWorkflowExecutor) blockCompressorOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardCompressorOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName,
		Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func (e pluginGrabberWorkflowExecutor) blockLimiterOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardLimiterOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName,
		Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func (e pluginGrabberWorkflowExecutor) blockGateExpanderOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardGateExpanderOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName,
		Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func (e pluginGrabberWorkflowExecutor) blockTransientShaperOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardTransientShaperOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName, Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

// genericWriteGuardFamilyExemption (VSTI-WRITEGUARD-1): the typed generic-write
// guards fail closed whenever their recognizer cannot prove a surface is
// outside the guarded family ("unresolved_*_surface"). Two additional proof
// channels settle the recurring non-dynamics false rejections without
// weakening that stance for genuinely ambiguous surfaces:
//  1. the kernel's own instrument classification (template_role=instrument) —
//     298 probe evidence: VSTi parameter surfaces (Grand Rhapsody et al.) are
//     never de-esser/gate-expander/limiter topologies; only naming overlap
//     trips the candidate matcher;
//  2. a provable time-effect topology (delay/reverb recognizer) — 300 S0
//     forensics: H-Delay and the Plates reverb trip dynamics candidates on
//     timing/output naming overlap while being provably delay/reverb surfaces.
//
// Unknown surfaces (no instrument role, no provable topology) and read
// failures keep the fail-closed block.
func (s *Server) genericWriteGuardFamilyExemption(ctx context.Context, trackID, pluginID string) bool {
	client := s.eqKernelClient()
	if client == nil {
		return false
	}
	reply, _, err := client.SendCommand(ctx, map[string]any{"cmd": "get_plugin_parameters",
		"track_id": trackID, "plugin_id": pluginID, "include_parameters": true})
	if err != nil || !kernelReplyOK(reply) {
		return false
	}
	s.observePluginParametersReply(reply)
	digest := plugingrabber.BuildParameterDigest(reply)
	if strings.EqualFold(strings.TrimSpace(digest.TemplateRole), "instrument") {
		return true
	}
	if summary, _ := plugingrabber.BuildDelaySummaryWithBoundary(digest); summary != nil {
		return true
	}
	if summary, _ := plugingrabber.BuildReverbSummaryWithBoundary(digest); summary != nil {
		return true
	}
	return false
}

func (s *Server) guardTransientShaperOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveTransientShaperControlSurface(ctx, trackID, pluginID)
	if err != nil {
		switch transientShaperControlFailureCode(err) {
		case "not_transient_shaper", "unsupported_broadband_compressor", "unsupported_limiter", "unsupported_multiband_dynamics", "unsupported_gate_expander", "unsupported_de_esser", "unsupported_spectral_dynamics", "unsupported_clipper":
			return harness.InvokeResponse{}, false
		default:
			return transientShaperGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_transient_shaper_surface_unavailable", "cannot prove this parameter is outside the typed transient-shaper surface: "+err.Error()), true
		}
	}
	if !transientShaperSummaryOwnsParameter(summary, paramID) {
		return harness.InvokeResponse{}, false
	}
	return transientShaperGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_transient_shaper_control_required", "parameter is owned by the live transient-shaper topology; use inspect_transient_shaper and apply_transient_shaper_controls"), true
}

func transientShaperGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{"status": "rejected", "rejection_code": code, "message": full, "track_id": trackID, "plugin_id": pluginID, "param_id": paramID, "required_tools": []string{pluginGrabberInspectTransientShaperTool, pluginGrabberApplyTransientShaperTool}, "parameters_changed": false}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param", RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func transientShaperSummaryOwnsParameter(summary map[string]any, paramID string) bool {
	stage := mapValue(summary["transient_shaper_stage"])
	for _, section := range []string{"envelope_action", "detector", "timing", "shape", "mode", "output"} {
		for _, binding := range mapRowsValue(stage[section]) {
			if firstNonEmptyText(binding, "param_id") == paramID {
				return true
			}
		}
	}
	return false
}

func (s *Server) guardGateExpanderOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveGateExpanderControlSurface(ctx, trackID, pluginID)
	if err != nil {
		switch gateExpanderControlFailureCode(err) {
		case "not_gate_expander", "unsupported_broadband_compressor", "unsupported_limiter", "unsupported_multiband_dynamics", "unsupported_spectral_dynamics", "unsupported_de_esser", "unsupported_transient_shaper", "unsupported_clipper":
			return harness.InvokeResponse{}, false
		default:
			// VSTI-WRITEGUARD-1: unresolved gate/expander classification is not
			// proof of ownership when the surface is provably outside every
			// dynamics family (VSTi instrument role or proven delay/reverb
			// topology); genuinely unknown families stay fail-closed below.
			if gateExpanderControlFailureCode(err) == "unresolved_gate_expander_surface" && s.genericWriteGuardFamilyExemption(ctx, trackID, pluginID) {
				return harness.InvokeResponse{}, false
			}
			return gateExpanderGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_gate_expander_surface_unavailable", "cannot prove this parameter is outside the typed gate/expander surface: "+err.Error()), true
		}
	}
	if !gateExpanderSummaryOwnsParameter(summary, paramID) {
		return harness.InvokeResponse{}, false
	}
	return gateExpanderGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_gate_expander_control_required", "parameter is owned by the live gate/expander topology; use inspect_gate_expander and apply_gate_expander_controls"), true
}

func gateExpanderGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{"status": "rejected", "rejection_code": code, "message": full, "track_id": trackID, "plugin_id": pluginID, "param_id": paramID,
		"required_tools": []string{pluginGrabberInspectGateExpanderTool, pluginGrabberApplyGateExpanderTool}, "parameters_changed": false}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param", RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func gateExpanderSummaryOwnsParameter(summary map[string]any, paramID string) bool {
	stage := mapValue(summary["gate_expander_stage"])
	for _, section := range []string{"detector", "operating_point", "gain_action", "direction_control", "timing", "mode", "output"} {
		for _, binding := range mapRowsValue(stage[section]) {
			if firstNonEmptyText(binding, "param_id") == paramID {
				return true
			}
		}
	}
	return false
}

func (s *Server) guardLimiterOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveLimiterControlSurface(ctx, trackID, pluginID)
	if err != nil {
		switch limiterControlFailureCode(err) {
		case "not_limiter", "unsupported_broadband_compressor", "unsupported_clipper", "unsupported_multiband_dynamics", "unsupported_gate_expander":
			return harness.InvokeResponse{}, false
		default:
			// VSTI-WRITEGUARD-1: unresolved limiter classification is not proof
			// of ownership when the surface is provably outside every dynamics
			// family (VSTi instrument role or proven delay/reverb topology);
			// genuinely unknown families stay fail-closed below.
			if limiterControlFailureCode(err) == "unresolved_limiter_surface" && s.genericWriteGuardFamilyExemption(ctx, trackID, pluginID) {
				return harness.InvokeResponse{}, false
			}
			return limiterGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_limiter_surface_unavailable", "cannot prove this parameter is outside the typed limiter surface: "+err.Error()), true
		}
	}
	if !limiterSummaryOwnsParameter(summary, paramID) {
		return harness.InvokeResponse{}, false
	}
	return limiterGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_limiter_control_required", "parameter is owned by the live limiter topology; use inspect_limiter and apply_limiter_controls"), true
}

func limiterGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{"status": "rejected", "rejection_code": code, "message": full, "track_id": trackID, "plugin_id": pluginID, "param_id": paramID,
		"required_tools": []string{pluginGrabberInspectLimiterTool, pluginGrabberApplyLimiterTool}, "parameters_changed": false}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param", RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func limiterSummaryOwnsParameter(summary map[string]any, paramID string) bool {
	for _, stage := range mapRowsValue(summary["limiter_stages"]) {
		for _, section := range []string{"operating_point", "safety", "timing", "detector", "mode", "output"} {
			for _, binding := range mapRowsValue(stage[section]) {
				if firstNonEmptyText(binding, "param_id") == paramID {
					return true
				}
			}
		}
	}
	for _, binding := range mapRowsValue(summary["shared_controls"]) {
		if firstNonEmptyText(binding, "param_id") == paramID {
			return true
		}
	}
	return false
}

func (e pluginGrabberWorkflowExecutor) blockDeEsserOwnedGenericParameterWrite(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, bool) {
	req := harness.InvokeRequest{Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context)}
	resp, blocked := e.server.guardDeEsserOwnedGenericParameterWrite(ctx, req)
	if !blocked {
		return executorpkg.Result{}, false
	}
	return executorpkg.Result{ToolCallID: toolCallID, Tool: resp.Tool, CommandName: resp.CommandName, Status: resp.Status, Error: resp.Error, Result: resp.Result, Response: resp}, true
}

func (s *Server) guardDeEsserOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveDeEsserControlSurface(ctx, trackID, pluginID)
	if err != nil {
		switch deEsserControlFailureCode(err) {
		case "not_de_esser", "unsupported_broadband_compressor", "unsupported_limiter", "unsupported_multiband_dynamics", "unsupported_gate_expander", "unsupported_spectral_dynamics", "unsupported_clipper":
			return harness.InvokeResponse{}, false
		default:
			// VSTI-WRITEGUARD-1: unresolved De-esser classification is not
			// proof of ownership when the surface is provably outside every
			// dynamics family (VSTi instrument role or proven delay/reverb
			// topology); genuinely unknown families stay fail-closed below.
			if deEsserControlFailureCode(err) == "unresolved_de_esser_surface" && s.genericWriteGuardFamilyExemption(ctx, trackID, pluginID) {
				return harness.InvokeResponse{}, false
			}
			return deEsserGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_de_esser_surface_unavailable", "cannot prove this parameter is outside the typed De-esser surface: "+err.Error()), true
		}
	}
	if !deEsserSummaryOwnsParameter(summary, paramID) {
		return harness.InvokeResponse{}, false
	}
	return deEsserGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_de_esser_control_required", "parameter is owned by the live De-esser topology; use inspect_de_esser and apply_de_esser_controls"), true
}

func deEsserGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{"status": "rejected", "rejection_code": code, "message": full, "track_id": trackID, "plugin_id": pluginID, "param_id": paramID, "required_tools": []string{pluginGrabberInspectDeEsserTool, pluginGrabberApplyDeEsserTool}, "parameters_changed": false}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param", RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func deEsserSummaryOwnsParameter(summary map[string]any, paramID string) bool {
	for _, stage := range mapRowsValue(summary["de_esser_stages"]) {
		for _, section := range []string{"operating_point", "frequency_selectivity", "timing", "mode", "output"} {
			for _, binding := range mapRowsValue(stage[section]) {
				if firstNonEmptyText(binding, "param_id") == paramID {
					return true
				}
			}
		}
	}
	return false
}

func (s *Server) guardCompressorOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveCompressorControlSurface(ctx, trackID, pluginID)
	if err != nil {
		switch compressorControlFailureCode(err) {
		case "not_compressor", "unsupported_limiter", "unsupported_multiband_compressor", "unsupported_gate_expander":
			return harness.InvokeResponse{}, false
		}
		return compressorGenericWriteBlockedResponse(trackID, pluginID, paramID,
			"typed_compressor_surface_unavailable", "cannot prove this parameter is outside the typed compressor surface: "+err.Error()), true
	}
	if !compressorSummaryOwnsParameter(summary, paramID) {
		return harness.InvokeResponse{}, false
	}
	return compressorGenericWriteBlockedResponse(trackID, pluginID, paramID,
		"typed_compressor_control_required", "parameter is owned by the live broadband-compressor topology; use inspect_compressor and apply_compressor_controls"), true
}

func (s *Server) guardEQOwnedGenericParameterWrite(ctx context.Context, req harness.InvokeRequest) (harness.InvokeResponse, bool) {
	if !pluginSetParameterInvokeRequest(req) {
		return harness.InvokeResponse{}, false
	}
	// PLUGIN-CONTROL-EVAL-BAREFREE-1 (card 318): guard-permission seam —
	// an open seam passes generic parameter writes through this typed guard.
	if pluginControlEvalSeamBareWriteOpen() {
		return harness.InvokeResponse{}, false
	}
	args := workflowCommandArgs(req.Command)
	for key, value := range workflowCommandArgs(req.Args) {
		args[key] = value
	}
	trackID := firstNonEmptyText(args, "track_id", "selected_plugin_track_id", "selected_track_id")
	pluginID := firstNonEmptyText(args, "plugin_id", "selected_plugin_id", "plugin_item_id")
	paramID := firstNonEmptyText(args, "param_id", "parameter_id")
	if trackID == "" {
		trackID = firstNonEmptyText(req.Context, "selected_plugin_track_id", "selected_track_id", "track_id")
	}
	if pluginID == "" {
		pluginID = firstNonEmptyText(req.Context, "selected_plugin_id", "plugin_id")
	}
	if trackID == "" || pluginID == "" || paramID == "" {
		return harness.InvokeResponse{}, false
	}
	_, summary, err := s.readLiveEQControlSurface(ctx, trackID, pluginID)
	if err != nil {
		if eqControlFailureCode(err) == "not_static_eq" {
			return harness.InvokeResponse{}, false
		}
		return eqGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_eq_surface_unavailable", "cannot prove this parameter is outside the live static-EQ topology: "+err.Error()), true
	}
	owned := semanticSurfaceOwnedParameterSet(summary)
	if len(owned) == 0 {
		return eqGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_eq_surface_unavailable", "the live static-EQ topology exposes no proven parameter ownership"), true
	}
	if !owned[paramID] {
		return harness.InvokeResponse{}, false
	}
	return eqGenericWriteBlockedResponse(trackID, pluginID, paramID, "typed_eq_control_required", "parameter is owned by the live static-EQ topology; use plugin_grabber.explain_controls and plugin_grabber.apply_eq_edits"), true
}

func eqGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{"status": "rejected", "rejection_code": code, "message": full, "track_id": trackID, "plugin_id": pluginID, "param_id": paramID,
		"required_tools": []string{"plugin_grabber.explain_controls", "plugin_grabber.apply_eq_edits"}, "parameters_changed": false}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param", RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func semanticSurfaceOwnedParameterSet(topology map[string]any) map[string]bool {
	set := map[string]bool{}
	for _, parameterID := range semanticSurfaceOwnedParameterIDs(topology) {
		set[parameterID] = true
	}
	return set
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectLimiter(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberInspectLimiterInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectLimiterCommand
	}
	resp, err := e.server.invokePluginGrabberInspectLimiterWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectReverb(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberInspectReverbInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectReverbCommand
	}
	resp, err := e.server.invokePluginGrabberInspectReverbWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyReverb(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyReverbInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyReverbCommand
	}
	resp, err := e.server.invokePluginGrabberApplyReverbWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectDelay(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberInspectDelayInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectDelayCommand
	}
	resp, err := e.server.invokePluginGrabberInspectDelayWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyDelay(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyDelayInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyDelayCommand
	}
	resp, err := e.server.invokePluginGrabberApplyDelayWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectDeEsser(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberInspectDeEsserInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectDeEsserCommand
	}
	resp, err := e.server.invokePluginGrabberInspectDeEsserWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyDeEsser(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyDeEsserInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyDeEsserCommand
	}
	resp, err := e.server.invokePluginGrabberApplyDeEsserWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectSpectralDynamics(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberInspectSpectralDynamicsInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectSpectralDynamicsCommand
	}
	resp, err := e.server.invokePluginGrabberInspectSpectralDynamicsWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectGateExpander(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberInspectGateExpanderInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectGateExpanderCommand
	}
	resp, err := e.server.invokePluginGrabberInspectGateExpanderWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyGateExpander(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberApplyGateExpanderInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyGateExpanderCommand
	}
	resp, err := e.server.invokePluginGrabberApplyGateExpanderWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectTransientShaper(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberInspectTransientShaperInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectTransientShaperCommand
	}
	resp, err := e.server.invokePluginGrabberInspectTransientShaperWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyTransientShaper(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberApplyTransientShaperInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyTransientShaperCommand
	}
	resp, err := e.server.invokePluginGrabberApplyTransientShaperWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectMultiband(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberInspectMultibandInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectMultibandCommand
	}
	resp, err := e.server.invokePluginGrabberInspectMultibandWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyMultiband(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID}
	workflowCmd, ok := pluginGrabberApplyMultibandInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyMultibandCommand
	}
	resp, err := e.server.invokePluginGrabberApplyMultibandWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyLimiter(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyLimiterInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyLimiterCommand
	}
	resp, err := e.server.invokePluginGrabberApplyLimiterWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func pluginSetParameterInvokeRequest(req harness.InvokeRequest) bool {
	name := strings.ToLower(strings.TrimSpace(req.Tool))
	if name == "plugin.set_parameter" || name == "plugin_set_parameter" || name == "set_plugin_param" {
		return true
	}
	for _, row := range []map[string]any{workflowCommandArgs(req.Command), workflowCommandArgs(req.Args)} {
		name = strings.ToLower(firstNonEmptyText(row, "cmd", "command", "tool"))
		if name == "plugin.set_parameter" || name == "plugin_set_parameter" || name == "set_plugin_param" {
			return true
		}
	}
	return false
}

func compressorGenericWriteBlockedResponse(trackID, pluginID, paramID, code, message string) harness.InvokeResponse {
	full := code + ": " + message
	result := map[string]any{
		"status": "rejected", "rejection_code": code, "message": full,
		"track_id": trackID, "plugin_id": pluginID, "param_id": paramID,
		"required_tools":     []string{pluginGrabberInspectCompressorTool, pluginGrabberApplyCompressorTool},
		"parameters_changed": false,
	}
	return harness.InvokeResponse{Status: "error", Tool: "plugin.set_parameter", CommandName: "set_plugin_param",
		RiskLevel: tools.RiskUndoable, Error: full, Result: result}
}

func compressorSummaryOwnsParameter(summary map[string]any, paramID string) bool {
	stage := mapValue(summary["compressor_stage"])
	for _, path := range mapRowsValue(stage["control_paths"]) {
		for _, section := range []string{"detector", "operating_point", "transfer", "timing", "gain_action"} {
			for _, binding := range mapRowsValue(path[section]) {
				if firstNonEmptyText(binding, "param_id") == paramID {
					return true
				}
			}
		}
	}
	for _, binding := range mapRowsValue(stage["output"]) {
		if firstNonEmptyText(binding, "param_id") == paramID {
			return true
		}
	}
	return false
}

func isPluginGrabberSetEQPointToolCall(call planner.ToolCall) bool {
	name := strings.ToLower(strings.TrimSpace(call.Tool))
	if name == "plugin_grabber.set_eq_point" || name == "plugin_grabber_set_eq_point" {
		return true
	}
	cmd := workflowCommandArgs(call.Command)
	name = strings.ToLower(firstNonEmpty(cleanContextText(cmd["cmd"]), cleanContextText(cmd["command"]), cleanContextText(cmd["tool"])))
	return name == "plugin_grabber.set_eq_point" || name == "plugin_grabber_set_eq_point"
}

func isPluginGrabberApplyEQEditsToolCall(call planner.ToolCall) bool {
	name := strings.ToLower(strings.TrimSpace(call.Tool))
	if name == pluginGrabberApplyEQEditsTool || name == pluginGrabberApplyEQEditsCommand {
		return true
	}
	cmd := workflowCommandArgs(call.Command)
	name = strings.ToLower(firstNonEmpty(cleanContextText(cmd["cmd"]), cleanContextText(cmd["command"]), cleanContextText(cmd["tool"])))
	return name == pluginGrabberApplyEQEditsTool || name == pluginGrabberApplyEQEditsCommand
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyEQEdits(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args),
		Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID),
		Source:  firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"), Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull,
		GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyEQEditsInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyEQEditsCommand
	}
	resp, err := e.server.invokePluginGrabberApplyEQEditsWorkflow(ctx, req, workflowCmd)
	out := executorpkg.Result{
		ToolCallID: toolCallID, Tool: firstNonEmpty(resp.Tool, in.ToolCall.Tool, pluginGrabberApplyEQEditsTool),
		CommandName: resp.CommandName, AgentActionID: resp.AgentActionID, Status: resp.Status,
		RequiresConfirmation: resp.RequiresConfirmation || resp.Status == "needs_confirmation",
		Preview:              resp.Preview, UndoLabel: resp.UndoLabel, Result: resp.Result,
		ProjectHistory: resp.ProjectHistory, Error: resp.Error, Response: resp,
	}
	if err != nil && out.Error == "" {
		out.Error = err.Error()
	}
	if !out.RequiresConfirmation && err == nil && out.Status != "error" && e.server.harness != nil {
		out.ObservedState = e.server.harness.UserStateSummary(ctx)
	}
	return out, err
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberSetEQPoint(ctx context.Context, in executorpkg.Input, toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool:       strings.TrimSpace(in.ToolCall.Tool),
		Args:       cloneStringAnyMap(in.ToolCall.Args),
		Command:    cloneStringAnyMap(in.ToolCall.Command),
		Context:    contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID),
		Source:     firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed:  in.Confirmed,
		GoalID:     in.GoalID,
		RunID:      in.RunID,
		ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberSetEQPointInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberSetEQPointCommand
	}
	resp, err := e.server.invokePluginGrabberSetEQPointWorkflow(ctx, req, workflowCmd)
	out := executorpkg.Result{
		ToolCallID:           toolCallID,
		Tool:                 firstNonEmpty(resp.Tool, in.ToolCall.Tool, pluginGrabberSetEQPointTool),
		CommandName:          resp.CommandName,
		AgentActionID:        resp.AgentActionID,
		Status:               resp.Status,
		RequiresConfirmation: resp.RequiresConfirmation || resp.Status == "needs_confirmation",
		Preview:              resp.Preview,
		UndoLabel:            resp.UndoLabel,
		Result:               resp.Result,
		ProjectHistory:       resp.ProjectHistory,
		Error:                resp.Error,
		Response:             resp,
	}
	if err != nil && out.Error == "" {
		out.Error = err.Error()
	}
	if !out.RequiresConfirmation && err == nil && out.Status != "error" && e.server.harness != nil {
		out.ObservedState = e.server.harness.UserStateSummary(ctx)
	}
	return out, err
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberInspectCompressor(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberInspectCompressorInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberInspectCompressorCommand
	}
	resp, err := e.server.invokePluginGrabberInspectCompressorWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) invokePluginGrabberApplyCompressor(ctx context.Context, in executorpkg.Input,
	toolCallID string) (executorpkg.Result, error) {
	req := harness.InvokeRequest{
		Tool: strings.TrimSpace(in.ToolCall.Tool), Args: cloneStringAnyMap(in.ToolCall.Args), Command: cloneStringAnyMap(in.ToolCall.Command),
		Context: contextWithAgentLoopIDs(in.Context, in.GoalID, in.RunID, toolCallID), Source: firstNonEmpty(strings.TrimSpace(in.Source), "agentloop"),
		Confirmed: in.Confirmed || authorityModeFromContext(in.Context) == experiment.AuthorityFull, GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
	}
	workflowCmd, ok := pluginGrabberApplyCompressorInvokeCommand(req)
	if !ok {
		workflowCmd = cloneStringAnyMap(in.ToolCall.Args)
		workflowCmd["cmd"] = pluginGrabberApplyCompressorCommand
	}
	resp, err := e.server.invokePluginGrabberApplyCompressorWorkflow(ctx, req, workflowCmd)
	return e.compressorWorkflowResult(ctx, in, toolCallID, resp, err)
}

func (e pluginGrabberWorkflowExecutor) compressorWorkflowResult(ctx context.Context, in executorpkg.Input, toolCallID string,
	resp harness.InvokeResponse, err error) (executorpkg.Result, error) {
	out := executorpkg.Result{
		ToolCallID: toolCallID, Tool: firstNonEmpty(resp.Tool, in.ToolCall.Tool), CommandName: resp.CommandName,
		AgentActionID: resp.AgentActionID, Status: resp.Status, RequiresConfirmation: resp.RequiresConfirmation || resp.Status == "needs_confirmation",
		Preview: resp.Preview, UndoLabel: resp.UndoLabel, Result: resp.Result, ProjectHistory: resp.ProjectHistory, Error: resp.Error, Response: resp,
	}
	if err != nil && out.Error == "" {
		out.Error = err.Error()
	}
	if !out.RequiresConfirmation && err == nil && out.Status != "error" && e.server.harness != nil {
		out.ObservedState = e.server.harness.UserStateSummary(ctx)
	}
	return out, err
}

func agentLoopSelectedPluginEQProviderFallbackLoadBlocked(in executorpkg.Input) bool {
	if !agentLoopPluginLoadToolCall(in.ToolCall) {
		return false
	}
	if !contextHasAnyValue(in.Context, "selected_plugin_id", "primary_selected_plugin_id") {
		return false
	}
	text := strings.ToLower(strings.TrimSpace(cleanContextText(in.Context["user_message"])))
	if !agentLoopTextHasAny(text,
		"均衡", "低切", "高切", "高通", "低通", "eq", "equalizer", "highpass", "high-pass", "lowpass", "low-pass",
	) {
		return false
	}
	return !agentLoopExplicitPluginLoadRequest(text)
}

func agentLoopPluginLoadToolCall(call planner.ToolCall) bool {
	name := strings.ToLower(strings.TrimSpace(call.Tool))
	if name == "" {
		command := workflowCommandArgs(call.Command)
		name = strings.ToLower(firstNonEmpty(cleanContextText(command["cmd"]), cleanContextText(command["command"]), cleanContextText(command["tool"])))
	}
	switch name {
	case "plugin.load_to_rack", "rack.add_node", "rack_add_node", "instantiate_plugin", "plugin.instantiate":
		return true
	default:
		return false
	}
}

func agentLoopExplicitPluginLoadRequest(text string) bool {
	return agentLoopTextHasAny(text,
		"加载一个", "加载插件", "添加插件", "插入插件", "挂载插件", "新建插件", "加载 tdr", "加载 nova", "加载 pro-q",
		"load a plugin", "load plugin", "add plugin", "insert plugin", "instantiate plugin", "load tdr", "load nova", "load pro-q",
	)
}

func contextWithAgentLoopIDs(ctx map[string]any, goalID, runID, toolCallID string) map[string]any {
	out := cloneStringAnyMap(ctx)
	if out == nil {
		out = map[string]any{}
	}
	if strings.TrimSpace(goalID) != "" {
		out["goal_id"] = goalID
	}
	if strings.TrimSpace(runID) != "" {
		out["run_id"] = runID
	}
	if strings.TrimSpace(toolCallID) != "" {
		out["tool_call_id"] = toolCallID
	}
	return out
}

func cloneStringAnyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func useLegacyPlannerLoop() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("VIT_AGENT_USE_LEGACY_PLANNER_LOOP")))
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

// Keep one /agent/chat invocation inside the frozen 420-second transport
// boundary even if the next LLM request consumes all three 60-second retries.
// Longer goals resume from the continuation checkpoint.
const agentMessageLoopInvocationTimeout = 3 * time.Minute

func agentLoopBudgetForMode(mode string) agentloop.Budget {
	switch agentModeFromString(mode) {
	case agentModeGoal:
		return agentloop.Budget{MaxTurns: 10, MaxToolCalls: 16, Timeout: agentMessageLoopInvocationTimeout}
	case agentModePlan:
		return agentloop.Budget{MaxTurns: 8, MaxToolCalls: 12, Timeout: agentMessageLoopInvocationTimeout}
	default:
		return agentloop.Budget{MaxTurns: 8, MaxToolCalls: 12, Timeout: agentMessageLoopInvocationTimeout}
	}
}

func agentLoopBudgetForModeAfter(mode string, elapsed time.Duration) agentloop.Budget {
	budget := agentLoopBudgetForMode(mode)
	if budget.Timeout <= 0 || elapsed <= 0 {
		return budget
	}
	budget.Timeout -= elapsed
	if budget.Timeout <= 0 {
		budget.Timeout = time.Nanosecond
	}
	return budget
}

// freeStateCapabilityBlockedStringList reads a receipt string list that may
// arrive Go-native ([]string, as recorded) or JSON-decoded ([]any, via
// freeStateLoopMap round trips).
func freeStateCapabilityBlockedStringList(value any) []string {
	switch rows := value.(type) {
	case []string:
		return append([]string(nil), rows...)
	case []any:
		out := make([]string, 0, len(rows))
		for _, row := range rows {
			if text, ok := row.(string); ok && strings.TrimSpace(text) != "" {
				out = append(out, strings.TrimSpace(text))
			}
		}
		return out
	default:
		return nil
	}
}

// freeStateCapabilityBlockedBoundary reports the FS-NL-PROPOSAL-RECON-1 R3
// leak shape: recordFreeStateDecision settled the loop at the
// capability_blocked boundary — the server-side admission gate refused the
// round's proposal (stop_reason free_state_admission_gate_failed, receipt
// boundary admission_gate_failed), or the model declared a terminal capability
// boundary — while the response router was still holding the model's prose
// final answer. The admission receipt rides along for the response face. A
// stale receipt from an earlier round must not hijack a live or parked turn,
// so the loop itself must have settled at the boundary: the server-side
// refusal maps to status capability_blocked, the model-terminal concession to
// blocked; a parked 方案乙 adjudication keeps its awaiting_experiment
// confirmation face and the judgment boundary keeps its settle face.
func freeStateCapabilityBlockedBoundary(loop freeStateReasoningLoop) (map[string]any, bool) {
	if loop.LatestDecision == nil ||
		!strings.EqualFold(strings.TrimSpace(loop.LatestDecision.Status), agentloop.FreeStateCapabilityBlocked) {
		return nil, false
	}
	switch strings.ToLower(strings.TrimSpace(loop.Status)) {
	case "capability_blocked", "blocked":
	default:
		return nil, false
	}
	return cloneContext(loop.AdmissionReceipt), true
}

// freeStateGateUserNames renders the free-state admission gate ids in user
// language for the capability-boundary reply. The codenames themselves stay
// machine-facing: they ride the structured admission receipt in workflow data
// and must never re-enter the prose.
var freeStateGateUserNames = map[string]string{
	"G1_project_binding":           "工程绑定",
	"G2_capacity_assessed":         "容量评估",
	"G3_project_scan":              "工程扫描",
	"G4_dimension_closed":          "维度闭合",
	"G5_frontier_established":      "前沿建立",
	"G6_target_evidence":           "目标证据",
	"G7_fresh_revision_bound_refs": "证据新鲜度",
	"G8_target_consistency":        "目标一致性",
}

// freeStateCapabilityBlockedGatePhrase joins the failed gates as a
// user-language admission checklist, e.g.
// 「工程扫描/前沿建立/目标证据/证据新鲜度/目标一致性 五项准入检查未过」.
// Unmapped ids (a future gate without a name yet) collapse into one trailing
// 「其他」 instead of leaking a codename; the count still covers every failed
// gate so the wording never understates the refusal.
func freeStateCapabilityBlockedGatePhrase(failed []string) string {
	names := make([]string, 0, len(failed)+1)
	unmapped := 0
	for _, id := range failed {
		if name, ok := freeStateGateUserNames[id]; ok {
			names = append(names, name)
		} else {
			unmapped++
		}
	}
	if unmapped > 0 {
		names = append(names, "其他")
	}
	countWords := []string{"", "一", "两", "三", "四", "五", "六", "七", "八"}
	count := "多"
	if len(failed) >= 1 && len(failed) < len(countWords) {
		count = countWords[len(failed)]
	}
	return strings.Join(names, "/") + " " + count + "项准入检查未过"
}

// freeStateCapabilityBlockedReply picks the boundary face from the admission
// receipt's boundary layer (146-L3). proposal_missing/proposal_invalid mean
// the model declared the boundary before any governed proposal existed — the
// gate audit of that proposal-less shape still records failed_gate_ids, so
// the pre-layering order rendered a refusal of a proposal that was never made
// and buried the model's actionable summary; those boundaries take the
// decision.Summary face directly. admission_gate_failed keeps the gate
// checklist face (the refusal of a real proposal is exactly what it states).
// capability_boundary and any other boundary value keep the pre-layering
// behavior: gate ids first, then the summary, then the neutral statement.
func freeStateCapabilityBlockedReply(receipt map[string]any, decision *agentloop.FreeStateDecision) string {
	const boundaryTail = "任务在能力边界停止：没有执行任何实验或修改，也不会自动重试。"
	gateCopy := ""
	if failed := freeStateCapabilityBlockedStringList(receipt["failed_gate_ids"]); len(failed) > 0 {
		gateCopy = "本次有界改进提案未通过自由态准入门（" + freeStateCapabilityBlockedGatePhrase(failed) + "），" + boundaryTail
	}
	summaryCopy := ""
	if summary := strings.TrimSpace(decision.Summary); summary != "" {
		summaryCopy = "自由态推理申报了能力边界（" + summary + "）。" + boundaryTail
	}
	neutralCopy := "自由态推理在能力边界停止。" + boundaryTail
	switch firstNonEmpty(firstStringFromMap(receipt, "boundary"), "capability_boundary") {
	case "proposal_missing", "proposal_invalid":
		if summaryCopy != "" {
			return summaryCopy
		}
		return neutralCopy
	case "admission_gate_failed":
		if gateCopy != "" {
			return gateCopy
		}
	}
	if gateCopy != "" {
		return gateCopy
	}
	if summaryCopy != "" {
		return summaryCopy
	}
	return neutralCopy
}

// settledTurnFaceResponse presents a settled turn for the plain and the
// closure-active branch. FS-CAPABILITY-BLOCKED-SURFACE-1: a loop that settled
// at the capability_blocked boundary (admission gate refusal or a
// model-declared terminal boundary) must not deliver the model's prose as a
// successful done turn (RECON-1 R3: the prose promised an experiment that
// would never run). The gate refusal itself stays untouched law — this only
// surfaces it. FS-BLOCKED-SURFACE-CLOSURE-1: the closure-active branch used to
// return audioClosureResponse before the boundary check ran, so the same
// blocked settle reached the user through the closure's face — goal_status=
// completed beside a capability_blocked fs_loop (run 203348 shape). The
// boundary check therefore precedes the closure face in both branches; the
// closure state still binds onto the boundary response so the closure view
// rides along, and the round recording at the call site stays untouched. On
// the rare terminal-closure overlap the settlement's loop/spine mirroring is
// skipped: settleFreeStateLoopFromClosure no-ops on the already-terminal
// blocked loop, and syncFreeStateSpine only mirrors audit projection fields.
func (s *Server) settledTurnFaceResponse(conversationID, mode string, res agentloop.Result, loop freeStateReasoningLoop, audioClosureActive bool, audioClosure audioclosure.State) ChatResponse {
	if response, boundaryBlocked := s.capabilityBlockedBoundaryResponse(conversationID, mode, res, loop); boundaryBlocked {
		if audioClosureActive {
			response = bindAudioClosureToResponse(response, audioClosure)
		}
		return response
	}
	if audioClosureActive {
		return s.audioClosureResponse(conversationID, mode, audioClosure, res)
	}
	return s.chatResponseFromAgentLoopResult(conversationID, mode, res)
}

// runFreeStateInstrumentHandoff re-enters the ordinary capability-pack loop in
// the same user turn after a free-state instrument-preset handoff
// (B-FREE-STATE-INSTRUMENT-HANDOFF-1). The free-state loop is already terminal
// (status handoff); the ordinary loop starts as a NEW goal through the
// existing new-goal mechanism, reuses the same conversation and the same
// chatContext (lesson context / authority / confirmation chain intact), and
// executes through the existing preset.* face. The free-state boundary is
// never delivered: the user sees only the ordinary response, merged with a
// workflow_data.free_state_handoff receipt. The loop is re-entered exactly
// once; a failure is reported honestly and never re-entered again.
func (s *Server) runFreeStateInstrumentHandoff(ctx context.Context, conversationID, mode, userText string, chatContext map[string]any,
	loop freeStateReasoningLoop, handoff agentloop.FreeStateHandoff, converted bool, active freeStateActiveAudition, hasActive bool,
	audioClosureActive bool, audioClosure audioclosure.State, cfg config.EngineConfig) (ChatResponse, bool) {
	if s == nil || s.harness == nil {
		return ChatResponse{}, false
	}
	handoffContext := cloneContext(chatContext)
	// The ordinary loop gets a fresh goal/run through the existing new-goal
	// mechanism; the free-state slice's goal is already terminal, and its
	// durable continuation identity must not be claimed again.
	delete(handoffContext, "goal_id")
	delete(handoffContext, "run_id")
	delete(handoffContext, "durable_continuation_id")
	// The re-entered turn is an ordinary capability-pack turn: the free-state
	// loop payload must not ride the ordinary prompt as an active ledger (the
	// stored loop stays terminal on the server and on the final response).
	delete(handoffContext, "free_state_reasoning_loop")
	handoffContext["disable_free_state_reasoning"] = true
	handoffContext["free_state_handoff_used"] = true
	handoffReceipt := map[string]any{
		"schema_version":                    freeStateHandoffReceiptSchema,
		"loop_id":                           loop.LoopID,
		"from_loop_id":                      loop.LoopID,
		"target_ref":                        cloneContext(handoff.TargetRef),
		"evidence_refs":                     append([]string(nil), handoff.EvidenceRefs...),
		"required_capability":               handoff.RequiredCapability,
		"original_intent":                   loop.OriginalIntent,
		"converted_from_capability_blocked": converted,
	}
	if hasActive {
		handoffReceipt["active_audition"] = active.Receipt()
	}
	handoffContext["free_state_handoff"] = handoffReceipt
	toolContext := s.freeStateHandoffToolContext(mode, userText, handoffContext)
	if s.llm == nil || !agentLoopHasToolPrefix(toolContext.AllowedTools, "preset.") {
		// The handoff exists for the one ordinary capability that must be
		// disclosed and executed here. If the runtime cannot run it, fail
		// honestly instead of delivering the free-state boundary or a fake
		// success. No re-entry is attempted again.
		response := ChatResponse{
			ConversationID: conversationID,
			GoalID:         loop.GoalID, RunID: loop.RunID,
			AgentMode:  mode,
			GoalStatus: string(agentruntime.StatusFailed),
		}
		if s.llm == nil {
			response.Reply = "没能执行这次音色替换：普通 Agent 运行器不可用。没有修改工程，也不会自动重试。"
			response.StopReason = "free_state_handoff_runtime_unavailable"
			response.Error = "free_state_handoff_runtime_unavailable"
		} else {
			response.Reply = "没能执行这次音色替换：普通工具面没有可用的预设工具。没有修改工程，也不会自动重试。"
			response.StopReason = "free_state_handoff_capability_unavailable"
			response.Error = "free_state_handoff_capability_unavailable"
		}
		return attachFreeStateHandoffActiveAudition(mergeFreeStateHandoffReceipt(response, loop, handoff, converted, string(agentruntime.StatusFailed), response.StopReason), active, hasActive), true
	}
	goalID, runID := s.freshAgentLoopGoalIDs(handoffContext)
	projectPath := projectPathFromChatContext(handoffContext)
	projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
	state := s.harness.UserStateSummary(ctx)
	if len(projectHistory) > 0 {
		state = cloneContext(state)
		state["project_history"] = projectHistory
	}
	messageLoop := s.newAgentMessageLoop(cfg, mode)
	// B2-A §4: the handoff's ordinary loop is bounded (4-5 turns). Never
	// increase an existing smaller budget; cap tools/errors on this face so a
	// retarget loop cannot burn the run.
	budget := agentLoopBudgetForContext(mode, handoffContext)
	if budget.MaxTurns <= 0 || budget.MaxTurns > freeStateHandoffMaxTurns {
		budget.MaxTurns = freeStateHandoffMaxTurns
	}
	if budget.MaxToolCalls <= 0 || budget.MaxToolCalls > freeStateHandoffMaxToolCalls {
		budget.MaxToolCalls = freeStateHandoffMaxToolCalls
	}
	if budget.MaxConsecutiveErrors <= 0 || budget.MaxConsecutiveErrors > 1 {
		budget.MaxConsecutiveErrors = 1
	}
	handoffRes := messageLoop.Start(ctx, agentloop.Input{
		GoalID:          goalID,
		RunID:           runID,
		UserText:        userText,
		Summary:         userText,
		Context:         handoffContext,
		ProjectHistory:  projectHistory,
		Conversation:    s.freshAgentLoopConversation(conversationID, userText, projectHistory),
		State:           state,
		CatalogSummary:  toolContext.CatalogSummary,
		AllowedTools:    toolContext.AllowedTools,
		Budget:          budget,
		ExecutionMemory: s.agentLoopExecutionMemoryForConversation(conversationID),
	})
	if handoffRes.Status == agentruntime.StatusWaitingContinue || handoffRes.StopReason == agentloop.StopReasonLimitReached {
		// B2-A §4: at the bounded turn limit the handoff returns a final
		// explanation/candidate face — no continuation is scheduled and the
		// "我还在继续处理" resumable wording can never surface.
		return s.freeStateHandoffBoundedResponse(ctx, conversationID, mode, handoffRes, loop, handoff, converted, active, hasActive), true
	}
	if handoffRes.Status == agentruntime.StatusStopped {
		goal, checkpoint := s.finalizeStoppedTurn(ctx, conversationID, handoffRes.GoalID, handoffRes.RunID, "user_stop")
		response := s.chatResponseFromAgentLoopResult(conversationID, mode, handoffRes)
		response.GoalStatus = string(agentruntime.StatusStopped)
		response.StopReason = "stop_turn_completed"
		response.Reply = "已停止当前 Turn；不会再启动新的音色替换动作。"
		response.WorkflowData = mergeContext(response.WorkflowData, map[string]any{
			"stop_turn": true, "checkpoint_ref": checkpoint, "goal_status": goal.Status,
		})
		return attachFreeStateHandoffActiveAudition(mergeFreeStateHandoffReceipt(response, loop, handoff, converted, string(handoffRes.Status), handoffRes.StopReason), active, hasActive), true
	}
	response := s.chatResponseFromAgentLoopResult(conversationID, mode, handoffRes)
	if audioClosureActive {
		response = bindAudioClosureToResponse(response, audioClosure)
	}
	response = mergeFreeStateHandoffReceipt(response, loop, handoff, converted, string(handoffRes.Status), handoffRes.StopReason)
	response = attachFreeStateHandoffActiveAudition(response, active, hasActive)
	if s.logger != nil {
		s.logger.Info("[free-state.handoff] re-entered ordinary loop conversation=%s from_loop=%s goal=%s status=%s stop=%s converted=%t",
			conversationID, loop.LoopID, handoffRes.GoalID, handoffRes.Status, handoffRes.StopReason, converted)
	}
	return response, true
}

// freeStateHandoffBoundedResponse finishes a handoff ordinary loop that hit
// its bounded turn budget: the pending continuation is dropped, the goal is
// recorded as a bounded completion, and the reply is a deterministic final
// explanation (never the resumable "我还在继续处理" wording).
func (s *Server) freeStateHandoffBoundedResponse(ctx context.Context, conversationID, mode string, handoffRes agentloop.Result,
	loop freeStateReasoningLoop, handoff agentloop.FreeStateHandoff, converted bool,
	active freeStateActiveAudition, hasActive bool) ChatResponse {
	stopReason := "free_state_handoff_turn_budget_exhausted"
	handoffRes.Continuation = nil
	handoffRes.Status = agentruntime.StatusCompleted
	handoffRes.StopReason = stopReason
	handoffRes.LimitType = ""
	handoffRes.Error = ""
	// The slice was paused at the turn limit; with no continuation left the
	// durable goal must settle as completed instead of staying waiting_continue
	// without a resumable checkpoint.
	if s.harness != nil && strings.TrimSpace(handoffRes.GoalID) != "" {
		s.harness.SetGoalStatus(handoffRes.GoalID, agentruntime.StatusCompleted, nil)
	}
	response := s.chatResponseFromAgentLoopResult(conversationID, mode, handoffRes)
	target := handoff.TargetRef
	trackID := firstStringFromMap(target, "id", "track_id")
	trackName := firstStringFromMap(target, "label", "track_name")
	subject := "目标轨"
	if trackName != "" && trackID != "" {
		subject = "目标轨「" + trackName + "」（id " + trackID + "）"
	} else if trackID != "" {
		subject = "目标轨 id " + trackID
	}
	response.Reply = fmt.Sprintf("这次音色替换在限定的 %d 轮内没有完成，也没有安排自动续跑；%s未完成的音色改动没有保存。你可以再让我换一次，或直接告诉我想要的音色。",
		freeStateHandoffMaxTurns, subject)
	response.GoalStatus = string(agentruntime.StatusCompleted)
	response.StopReason = stopReason
	response.NeedsConfirmation = false
	response.Commands = nil
	if response.WorkflowData == nil {
		response.WorkflowData = map[string]any{}
	}
	delete(response.WorkflowData, "continuation_id")
	delete(response.WorkflowData, "checkpoint_status")
	delete(response.WorkflowData, "checkpoint_persisted")
	delete(response.WorkflowData, "scheduler_eligible")
	response.WorkflowData["mutation_performed"] = false
	response.WorkflowData["handoff_bounded_turns"] = freeStateHandoffMaxTurns
	response = mergeFreeStateHandoffReceipt(response, loop, handoff, converted, string(agentruntime.StatusCompleted), stopReason)
	return attachFreeStateHandoffActiveAudition(response, active, hasActive)
}

// attachFreeStateHandoffActiveAudition discloses the active audition pointer on
// the response and inside the handoff receipt.
func attachFreeStateHandoffActiveAudition(response ChatResponse, active freeStateActiveAudition, hasActive bool) ChatResponse {
	if !hasActive {
		return response
	}
	if response.WorkflowData == nil {
		response.WorkflowData = map[string]any{}
	}
	response.WorkflowData["active_audition"] = active.Receipt()
	if receipt, ok := response.WorkflowData["free_state_handoff"].(map[string]any); ok {
		receipt["active_audition"] = active.Receipt()
	}
	return response
}

// freeStateHandoffToolContext discloses the existing preset.* face on the
// ordinary handoff turn. The lexical pack routing usually arms it from the
// timbre words, but the handoff contract must hold for the narrow vocabulary
// too (for example a bare "soundfont"), so the preset pack is unioned in when
// the ordinary derivation missed it. Nothing else about the ordinary tool
// context changes (lesson/authority rows are preserved).
func (s *Server) freeStateHandoffToolContext(mode, userText string, handoffContext map[string]any) agentLoopToolContext {
	toolContext := s.agentLoopToolContext(mode, userText, handoffContext)
	if s == nil || s.harness == nil || agentLoopHasToolPrefix(toolContext.AllowedTools, "preset.") {
		return toolContext
	}
	capabilities := append(agentLoopCapabilityNames(userText, handoffContext), "instrument_preset")
	allowed := toolNamesForAgentLoopCapabilities(s.harness, mode, capabilities)
	if len(allowed) == 0 {
		return toolContext
	}
	seen := make(map[string]bool, len(toolContext.AllowedTools)+len(allowed))
	merged := make([]string, 0, len(toolContext.AllowedTools)+len(allowed))
	for _, name := range append(append([]string{}, toolContext.AllowedTools...), allowed...) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		merged = append(merged, name)
	}
	summary := s.harness.ModelCatalogSummaryForCapabilityPacks(capabilities, merged)
	if strings.TrimSpace(summary) == "" {
		summary = toolContext.CatalogSummary
	}
	return agentLoopToolContext{CatalogSummary: summary, AllowedTools: merged}
}

// agentLoopHasToolPrefix reports whether any allowed tool carries the prefix.
func agentLoopHasToolPrefix(tools []string, prefix string) bool {
	for _, tool := range tools {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(tool)), prefix) {
			return true
		}
	}
	return false
}

// mergeFreeStateHandoffReceipt merges the handoff receipt into the ordinary
// response's workflow_data, recording the ordinary loop's own outcome so a
// failed re-entry stays auditable. The free-state boundary face is never part
// of the delivered response.
func mergeFreeStateHandoffReceipt(response ChatResponse, loop freeStateReasoningLoop, handoff agentloop.FreeStateHandoff,
	converted bool, ordinaryStatus, ordinaryStopReason string) ChatResponse {
	receipt := freeStateHandoffReceipt(loop, handoff, converted)
	if strings.TrimSpace(ordinaryStatus) != "" {
		receipt["ordinary_loop_status"] = ordinaryStatus
	}
	if strings.TrimSpace(ordinaryStopReason) != "" {
		receipt["ordinary_loop_stop_reason"] = ordinaryStopReason
	}
	if response.WorkflowData == nil {
		response.WorkflowData = map[string]any{}
	}
	response.WorkflowData["free_state_handoff"] = receipt
	if response.WorkflowData["mutation_performed"] == nil {
		response.WorkflowData["mutation_performed"] = false
	}
	return response
}

// capabilityBlockedBoundaryResponse replaces the prose final answer the plain
// branch would deliver when the loop has settled at the capability_blocked
// boundary. The G1-G8 verdict itself is correct enforcement and stays
// untouched: this is a surface fix that stops a refusal from being wrapped in
// a success-shaped answer — no retry is started and no gate is bypassed.
func (s *Server) capabilityBlockedBoundaryResponse(conversationID, mode string, res agentloop.Result, loop freeStateReasoningLoop) (ChatResponse, bool) {
	receipt, blocked := freeStateCapabilityBlockedBoundary(loop)
	if !blocked {
		return ChatResponse{}, false
	}
	resp := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
	resp.StopReason = "capability_blocked"
	resp.Reply = freeStateCapabilityBlockedReply(receipt, loop.LatestDecision)
	resp.WorkflowData = mergeContext(resp.WorkflowData, map[string]any{
		"capability_blocked":           true,
		"mutation_performed":           false,
		"free_state_admission_receipt": receipt,
		// CAP-BOUNDARY-1: the refusal keeps its receipt and no-retry law; the
		// structured remediation payload only discloses governed next options.
		// The fact snapshot queries are read-only local index/store reads, so
		// a background context cannot stall the boundary face on a live turn.
		"capability_boundary": s.freeStateCapabilityBoundaryRemediation(context.Background(), receipt, loop),
	})
	return resp, true
}

// freeStateCapabilityBoundaryRemediation assembles the deterministic fact
// snapshot for a free-state capability_blocked turn and renders the
// capability_boundary.v1 payload through the pure resolver (zero LLM). Every
// fact comes from an existing read-only query: PCA admission/coverage via the
// plugin recommendation attestation filters, loaded instances via the
// semantic-treatment instance scan, and the certification entry endpoints.
// Missing facts are disclosed as unavailable reasons, never fabricated.
func (s *Server) freeStateCapabilityBoundaryRemediation(ctx context.Context, receipt map[string]any, loop freeStateReasoningLoop) capabilityboundary.Boundary {
	code := firstNonEmpty(firstStringFromMap(receipt, "boundary"), "capability_boundary")
	reason := "自由态推理在能力边界停止"
	if failed := freeStateCapabilityBlockedStringList(receipt["failed_gate_ids"]); len(failed) > 0 {
		reason = "自由态准入门未通过：" + strings.Join(failed, "、")
	} else if loop.LatestDecision != nil {
		if summary := strings.TrimSpace(loop.LatestDecision.Summary); summary != "" {
			reason = summary
		}
	}
	family := ""
	requiredCoverage := []processorattestation.Coverage(nil)
	if loop.LatestDecision != nil {
		if intent := loop.LatestDecision.SemanticProcessorIntent; intent != nil {
			family = capabilityboundary.NormalizeFamily(intent.Family)
			if family != "" && len(intent.RequiredCoverage) > 0 {
				if registry, err := processorregistry.Default(); err == nil {
					if coverage, coverageErr := registry.PCARequiredCoverage(family, intent.RequiredCoverage); coverageErr == nil {
						requiredCoverage = coverage
					}
				}
			}
		}
		if processorType := strings.TrimSpace(loop.LatestDecision.ProcessorType); family == "" && processorType != "" {
			family = processorAttestationFamily(processorType)
		}
		// M3-FS-GATE-EVIDENCE-WIRE-1 A2: third provenance — the improvement
		// proposal's own action_domain. A proposal-only blocked turn (no
		// semantic intent, no processor type — the volume-automation shape of
		// slicebudget_1 g1_r1) otherwise left family "" and the boundary
		// reported family_unresolved while the proposal itself named the
		// domain. Native parameter domains (track_gain/clip_gain/pan) resolve
		// to their non-plugin families; the resolver then discloses the absent
		// remediation classes honestly (no PCA same/adjacent candidates)
		// instead of the family being unresolved.
		if family == "" && loop.LatestDecision.ImprovementProposal != nil {
			family = capabilityboundary.FamilyFromImprovementActionDomain(loop.LatestDecision.ImprovementProposal.ActionDomain)
		}
	}
	trackID := firstStringFromMap(loop.TargetRef, "track_id")
	if strings.EqualFold(firstStringFromMap(loop.TargetRef, "kind"), "track") {
		trackID = firstNonEmpty(trackID, firstStringFromMap(loop.TargetRef, "id"))
	}
	trackName := firstStringFromMap(loop.TargetRef, "track_name", "label", "name")
	evidenceRefs := append([]string(nil), freeStateCapabilityBlockedStringList(receipt["target_evidence_ref"])...)
	blockedBy := append([]string(nil), freeStateCapabilityBlockedStringList(receipt["failed_gate_ids"])...)
	return s.assembleCapabilityBoundary(ctx, capabilityboundary.Input{
		Code: code, Class: capabilityboundary.ClassFreeState, Family: family,
		Reason: reason, EvidenceRefs: evidenceRefs, BlockedBy: blockedBy,
		TrackID: trackID, TrackName: trackName,
	}, requiredCoverage)
}

// assembleCapabilityBoundary fills the remediation fact snapshot for a
// boundary family: PCA-admitted same/adjacent-family alternates, loaded
// instances for manual guidance, the ungated native path fact, and the
// certification entry for families that own a product runner. Query failures
// degrade to absent facts (the resolver discloses them), never to errors on
// the boundary face.
func (s *Server) assembleCapabilityBoundary(ctx context.Context, input capabilityboundary.Input, requiredCoverage []processorattestation.Coverage) capabilityboundary.Boundary {
	input.Candidates = s.capabilityBoundaryAlternateCandidates(ctx, input.Family, requiredCoverage)
	input.Instances = s.capabilityBoundaryManualInstances(ctx, input.TrackID, input.TrackName)
	if input.Family != "" && !capabilityboundary.IsReadOnlyFamily(input.Family) && capabilityBoundaryProcessorType(input.Family) != "" {
		input.Native = &capabilityboundary.NativeOption{
			Family:      input.Family,
			Label:       "改走 DAW 原生（手动）路径",
			Description: "由你在 DAW 中手动加载与调整；原生 rack 服务路径不经 agent 的 PCA 装载门（docs/PCA_PLUGIN_LOAD_GATE_V1.md）。",
		}
	}
	if family := input.Family; family != "" && capabilityBoundaryCertificationSupported(family) {
		input.Certification = &capabilityboundary.CertificationEntry{
			Family:       family,
			Endpoint:     "/agent/processor-certification/candidates?family=" + url.QueryEscape(family),
			ConsentToken: processorCertificationConsent,
			Note:         "认证流程在临时轨上做 typed apply/readback/restore 并删除临时轨，不保存当前工程。",
		}
	}
	return capabilityboundary.Resolve(input)
}

// capabilityBoundaryProcessorType inverts the canonical family back to the
// plugin-recommendation processor type through the existing attestation
// mapping — the resolver never sees a family the gates do not know.
func capabilityBoundaryProcessorType(family string) string {
	family = capabilityboundary.NormalizeFamily(family)
	for _, processorType := range []string{"eq", "compressor", "limiter", "gate_expander", "de_esser", "transient_shaper", "multiband_dynamics", "reverb", "delay"} {
		if processorAttestationFamily(processorType) == family {
			return processorType
		}
	}
	return ""
}

// capabilityBoundaryAlternateCandidates reuses the existing PCA queries
// verbatim: family-level admission for adjacent families, and — when the
// boundary carried a semantic intent with required coverage — the
// coverage-attested filter for the same family. No gate is widened or
// re-implemented here.
func (s *Server) capabilityBoundaryAlternateCandidates(ctx context.Context, family string, requiredCoverage []processorattestation.Coverage) []capabilityboundary.Candidate {
	family = capabilityboundary.NormalizeFamily(family)
	if family == "" || capabilityboundary.IsReadOnlyFamily(family) {
		return nil
	}
	out := []capabilityboundary.Candidate{}
	for _, candidateFamily := range append([]string{family}, capabilityboundary.AdjacentFamilies(family)...) {
		processorType := capabilityBoundaryProcessorType(candidateFamily)
		if processorType == "" {
			continue
		}
		candidates, err := s.localPluginRecommendationCandidates(ctx, processorType)
		if err != nil {
			continue
		}
		if candidateFamily == family && len(requiredCoverage) > 0 {
			candidates, err = attestedPluginRecommendationCandidates(candidates, pluginControlRequirement{
				SchemaVersion: pluginControlRequirementSchema, ProcessorFamily: candidateFamily,
				Coverage: requiredCoverage, Reason: "capability_boundary remediation",
			})
		} else {
			candidates, err = admittedPluginRecommendationCandidates(candidates, processorType)
		}
		if err != nil {
			continue
		}
		for _, candidate := range candidates {
			out = append(out, capabilityboundary.Candidate{
				Family: candidateFamily, Identifier: candidate.Identifier, PluginPath: candidate.PluginPath,
				PluginName: firstNonEmpty(candidate.Name, candidate.DescriptiveName), Manufacturer: candidate.Manufacturer,
				SubjectKey: candidate.SubjectKey, BinaryFingerprint: candidate.BinaryFingerprint,
				AttestationID: candidate.AttestationID,
			})
		}
	}
	return out
}

// capabilityBoundaryManualInstances derives the manual-guidance rows from the
// live loaded-instance scan of the boundary's target track: qualified
// (non-inspect-only) surfaces contribute their owned parameter ids, and the
// first instance gets one bounded live parameter read so current values and
// ranges come from the project, not from memory. No parameter is ever written.
func (s *Server) capabilityBoundaryManualInstances(ctx context.Context, trackID, trackName string) []capabilityboundary.InstanceRef {
	if strings.TrimSpace(trackID) == "" {
		return nil
	}
	instances, _ := s.semanticTreatmentInstances(ctx, trackID)
	out := []capabilityboundary.InstanceRef{}
	for _, instance := range instances {
		if len(out) >= 3 {
			break
		}
		instanceFamily := ""
		params := []capabilityboundary.ParamRef{}
		for _, surface := range instance.QualifiedSurfaces {
			if surface.InspectOnly {
				continue
			}
			if instanceFamily == "" {
				instanceFamily = capabilityboundary.NormalizeFamily(surface.Family)
			}
			for _, paramID := range surface.OwnedParameterIDs {
				params = append(params, capabilityboundary.ParamRef{Role: paramID, ParamID: paramID})
			}
		}
		if instanceFamily == "" {
			continue
		}
		out = append(out, capabilityboundary.InstanceRef{
			TrackID: trackID, TrackName: trackName, PluginID: instance.PluginID,
			PluginName: instance.PluginName, Family: instanceFamily, Params: params,
		})
	}
	if len(out) > 0 {
		out[0].Params = s.capabilityBoundaryLiveParams(ctx, trackID, out[0].PluginID, out[0].Params)
	}
	return out
}

// capabilityBoundaryLiveParams performs one read-only get_plugin_parameters
// call for the first guided instance. Missing or failing reads leave the row
// descriptive (role/param id only) — the boundary never guesses a value.
func (s *Server) capabilityBoundaryLiveParams(ctx context.Context, trackID, pluginID string, params []capabilityboundary.ParamRef) []capabilityboundary.ParamRef {
	if s == nil || s.harness == nil || len(params) == 0 {
		return params
	}
	response, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool: "get_plugin_parameters", Source: "capability_boundary_manual_guidance",
		Args: map[string]any{"track_id": trackID, "plugin_id": pluginID, "include_parameters": true},
	})
	if err != nil || !strings.EqualFold(response.Status, "ok") {
		return params
	}
	rows := mapRowsValue(response.Result["parameters"])
	if len(rows) == 0 {
		rows = mapRowsValue(response.Result["params"])
	}
	if len(rows) == 0 {
		return params
	}
	values := map[string]map[string]string{}
	for _, row := range rows {
		paramID := firstStringFromMap(row, "id", "param_id", "name")
		if paramID == "" {
			continue
		}
		entry := map[string]string{}
		if value := firstStringFromMap(row, "value", "current_value", "normalized_value"); value != "" {
			entry["value"] = value
		}
		if valueRange := firstStringFromMap(row, "value_range", "valueRange", "range"); valueRange != "" {
			entry["range"] = valueRange
		}
		values[paramID] = entry
	}
	out := append([]capabilityboundary.ParamRef(nil), params...)
	for index := range out {
		if entry, ok := values[out[index].ParamID]; ok {
			out[index].CurrentValue = entry["value"]
			out[index].Range = entry["range"]
		}
	}
	return out
}

// capabilityBoundaryCertificationSupported names the families whose product
// certification runner exists; static_eq (no generic runner), spectral_dynamics
// and clipper (inspect-only boundaries) expose no entry.
func capabilityBoundaryCertificationSupported(family string) bool {
	family = capabilityboundary.NormalizeFamily(family)
	if family == processorattestation.FamilyStaticEQ || capabilityboundary.IsReadOnlyFamily(family) {
		return false
	}
	return processorCertificationFamilyKnown(family)
}

func (s *Server) chatResponseFromAgentLoopResult(conversationID, mode string, res agentloop.Result) ChatResponse {
	res = s.applyLegacyCapabilityCreationGate(res)
	// The refused-settle race window: the round's settle report was refused
	// because its fresh post-action observation had not landed, and in that
	// window the envelope may still carry the round's replayed proposal as a
	// pending tick. Zero the settle turn's execution memory and demote the
	// confirmation wait: the durable candidate store would be an illegal
	// second mutation, and the waiting_interaction park would leave a
	// continuation no driver can answer behind the still-owed settle retry
	// (2026-08-29 17:00:50 smoke trace: refused settle, replayed tick stored,
	// waiting_interaction bind — all in the same second).
	if strings.TrimSpace(conversationID) != "" {
		if loop, loopOK := s.freeStateLoop(conversationID); loopOK && freeStateLoopRoundSettleRefused(loop) {
			pendingTick := (res.ExecutionMemory.PendingMixTickCandidate != nil && strings.EqualFold(strings.TrimSpace(res.ExecutionMemory.PendingMixTickCandidate.Status), "pending_confirmation")) ||
				(res.ExecutionMemory.PendingMixTreatment != nil && strings.EqualFold(strings.TrimSpace(res.ExecutionMemory.PendingMixTreatment.Status), "pending_confirmation"))
			// The clean refused settle: the retry turn's report finished the
			// turn without a replayed tick, so its envelope still carries the
			// completed residue into recordGoalResult — the default
			// waiting_interaction shell skips the settle budget enqueue and
			// the owed retry never runs again (2026-08-29 192048 trace:
			// cont_5a13 parked, used stayed 7/8). The refusal means the round
			// still owes work, so demote the envelope to the same
			// waiting_continue semantics the downgraded response already
			// answers with. Only a checkpointed envelope may demote: a
			// continuation-less completed result has nothing to reschedule and
			// must stay terminal.
			completedResidue := res.Status == agentruntime.StatusCompleted && res.Continuation != nil
			if pendingTick || completedResidue {
				if pendingTick {
					res.ExecutionMemory.PendingMixTickCandidate = nil
					res.ExecutionMemory.PendingMixTreatment = nil
				}
				res.Status = agentruntime.StatusWaitingContinue
				// S3h2: the demotion mechanism is identical for both round
				// types, but a round that never acted owes a proposal, not an
				// observation — the envelope must not re-teach
				// "awaiting_observation" to the recalibration round the
				// guidance is steering toward its bounded proposal.
				if freeStateLoopRoundNeverActed(loop) {
					res.StopReason = "round_owes_intervention_proposal"
				} else {
					res.StopReason = "settle_report_refused_awaiting_observation"
				}
			}
		}
	}
	// D1-MIXTREAT-KIND-GUARD-1: a pending mix treatment that can never
	// satisfy the conversation's active D1-S1 admission must not reach the
	// durable store or the executable confirmation card at all — the
	// 2026-10-24 forensic (reverb admission, pan_balance proposal, approve,
	// frozen-gate reason leaked verbatim into the chat reply) showed the
	// unguarded shape as a card whose only end state is a blocked execution.
	// Refuse before recordGoalResult stores the candidate and before the
	// response override below publishes the card; the turn settles honestly
	// with localized guidance and the round stays schedulable (the same
	// demotion shape as the refused-settle window above). Sessions without a
	// D1-S1 admission never take this branch.
	if strings.TrimSpace(conversationID) != "" {
		if treatment := res.ExecutionMemory.PendingMixTreatment; treatment != nil && strings.EqualFold(strings.TrimSpace(treatment.Status), "pending_confirmation") {
			if spec, mismatch := s.d1AdmissionMismatchForPendingMixTreatment(conversationID, *treatment); mismatch != "" {
				if s.logger != nil {
					s.logger.Info("[mix.treatment.pending] refused D1-S1 admission mismatch conversation=%s goal=%s action=%s processor=%s target=%s mismatch=%s",
						conversationID, res.GoalID, treatment.ActionKind, treatment.ProcessorType, treatment.TargetRef, mismatch)
				}
				res.ExecutionMemory.PendingMixTreatment = nil
				if res.Status == agentruntime.StatusWaitingConfirmation {
					if res.Continuation != nil {
						res.Status = agentruntime.StatusWaitingContinue
					} else {
						// VOCAB-SITE3-1（裁定 2026-11-21）：显式拒绝=决定未执行，
						// completed 与 refused reason 同卷属自相矛盾违例；无
						// Continuation 的确认等待收束为失败，不是完成。458 同族
						// 第三站点（mix_treatment_confirmation.go approve face 已
						// 对齐 failed）。Reply/StopReason 不动。
						res.Status = agentruntime.StatusFailed
					}
				}
				res.StopReason = mixTreatmentRefusedD1AdmissionMismatchReason
				res.Reply = d1MixTreatmentAdmissionMismatchReply(*treatment, spec, mismatch)
			}
		}
	}
	if err := s.recordGoalResult(conversationID, res); err != nil {
		// The downgrade leaves only a stop-reason string on the envelope;
		// the underlying persist error (lease owner/expiry) must reach the
		// log for post-hoc forensics — the summary artifact cannot
		// reconstruct it from side evidence alone.
		if s.logger != nil {
			s.logger.Warn("[goal.persist] failed conversation=%s goal=%s error=%v", conversationID, res.GoalID, err)
		}
		res.Status = agentruntime.StatusFailed
		res.StopReason = "durable_checkpoint_persist_failed"
		res.Error = err.Error()
		res.Continuation = nil
	}
	if res.Status == agentruntime.StatusWaitingContinue && res.Continuation == nil {
		res.Status = agentruntime.StatusFailed
		res.StopReason = "durable_continuation_missing"
		res.Error = "waiting_continue requires a durable continuation checkpoint"
		// AGENT-F3：转换清掉残留的 runner 预算话术，失败回复走诚实错误文案。
		res.Reply = ""
	}
	reply := strings.TrimSpace(res.Reply)
	if reply == "" {
		switch res.Status {
		case agentruntime.StatusWaitingConfirmation:
			reply = "\u9700\u8981\u4f60\u786e\u8ba4\u540e\u518d\u7ee7\u7eed\u3002"
		case agentruntime.StatusWaitingClarification:
			reply = firstNonEmpty(res.ClarificationQuestion, "\u9700\u8981\u4f60\u5148\u8865\u5145\u4e00\u4e2a\u7f16\u8f91\u76ee\u6807\u3002")
		case agentruntime.StatusWaitingContinue:
			if res.StopReason == agentloop.StopReasonInterjection {
				reply = "\u672c\u8f6e\u5df2\u6682\u505c\uff0c\u7b49\u5f85\u5904\u7406\u65b0\u7684\u7528\u6237\u8f93\u5165\u3002"
			} else {
				reply = "\u5f53\u524d\u6267\u884c\u5207\u7247\u5df2\u7ed3\u675f\uff0c\u4efb\u52a1\u4f1a\u81ea\u52a8\u7ee7\u7eed\u3002"
			}
		case agentruntime.StatusCompleted:
			reply = "\u5df2\u5b8c\u6210\u3002"
		case agentruntime.StatusCancelled:
			reply = "\u5df2\u53d6\u6d88\u3002"
		case agentruntime.StatusFailed:
			reply = firstNonEmpty(res.Error, "\u6267\u884c\u5931\u8d25\u3002")
		}
	}
	if res.Status == agentruntime.StatusFailed && len(res.Executed) > 0 {
		reply = "\u524d\u9762\u7684\u5de5\u5177\u64cd\u4f5c\u5df2\u5b8c\u6210\uff0c\u4f46\u6700\u7ec8\u56de\u590d\u751f\u6210\u5931\u8d25\uff1a" + firstNonEmpty(res.Error, reply)
	}
	if res.StopReason == agentloop.StopReasonLimitReached {
		// AGENT-F3 切片预算边界的话术止步。runner 的 stop_reason/limit_type
		// 语义（实验断言依赖）逐字不动；这里只把对话式回合的用户可见回复
		// 从内部预算话术换成中性收尾——"本轮思考步数已到上限"是实验/调试
		// 语境的系统话术，不是给用户的回答。
		if res.Continuation != nil {
			reply = "我还在继续处理这个任务，完成后再向你汇报。"
		} else {
			reply = "这一轮到此暂停；需要我继续时，直接说“继续”即可。"
		}
	}
	if chatResponseLooksMixRelated(res) {
		reply = localizedDisplayTextFallback(reply)
	}
	visibleExecuted := compactAgentLoopExecutedForResponse(res.Executed)
	resp := ChatResponse{
		ConversationID:      conversationID,
		TaskID:              res.TaskID,
		GoalID:              res.GoalID,
		RunID:               res.RunID,
		SliceID:             res.SliceID,
		TurnID:              res.TurnID,
		OriginalIntent:      res.OriginalIntent,
		Reply:               reply,
		AgentMode:           mode,
		Presentation:        res.Presentation,
		NeedsConfirmation:   res.Status == agentruntime.StatusWaitingConfirmation,
		Preview:             res.Preview,
		ExecutedKernelReply: visibleExecuted,
		InteractionRequests: agentLoopInteractionRequests(res.Executed),
		ProjectResultCards:  nil,
		Artifacts:           artifactSummariesFromExecuted(visibleExecuted),
		GoalStatus:          string(res.Status),
		GoalSummary:         res.GoalSummary,
		CurrentStep:         res.CurrentStep,
		CompletedSteps:      res.CompletedSteps,
		StopReason:          res.StopReason,
		LimitType:           res.LimitType,
		ProjectHistory:      res.ProjectHistory,
		Error:               res.Error,
		AgentPlan:           agentPlanForMode(mode, agentPlanFromAgentLoopResult(res)),
	}
	s.preserveJudgmentParkOnTerminalFallback(conversationID, &resp, res)
	if res.Status == agentruntime.StatusWaitingContinue || res.StopReason == "durable_continuation_missing" {
		resp.WorkflowData = mergeContext(resp.WorkflowData, map[string]any{
			"continuation_id":      continuationIDForResult(res),
			"checkpoint_status":    string(res.Status),
			"checkpoint_persisted": res.Status == agentruntime.StatusWaitingContinue && res.Continuation != nil,
			"scheduler_eligible":   res.Status == agentruntime.StatusWaitingContinue && res.Continuation != nil,
		})
	}
	if !chatResponseTurnFailed(resp) {
		resp.ProjectResultCards = projectResultCardsFromExecuted(visibleExecuted)
	}
	attachAcousticPackageStatusFromAgentLoopResult(&resp, res.Executed)
	if res.Status == agentruntime.StatusWaitingConfirmation && res.Continuation != nil {
		decisions := agentLoopPendingDecisions(res.Continuation)
		responseDecisions := compactAgentLoopDecisionsForResponse(decisions)
		plan := PendingPlan{
			ID:               "plan_" + randomID(),
			CreatedAt:        time.Now(),
			Decisions:        decisions,
			Context:          contextWithGoal(res.Continuation.Context, res.GoalID, res.RunID),
			Preview:          res.Preview,
			Workflow:         agentLoopConfirmationWorkflow,
			WorkflowData:     map[string]any{"conversation_id": conversationID},
			GoalContinuation: res.Continuation,
		}
		s.mu.Lock()
		s.pending[plan.ID] = plan
		s.mu.Unlock()
		resp.PlanID = plan.ID
		resp.NeedsConfirmation = true
		resp.Commands = responseDecisions
		if event := typedApprovalEventFromPendingTool(plan.ID, res.Continuation, responseDecisions, conversationID); event != nil {
			resp.TypedEvents = append(resp.TypedEvents, event)
		}
	}
	// The mix_tick/mix_treatment response override stores a pending
	// interaction and binds the newest continuation to waiting_interaction.
	// While an applied experiment round is pending settlement that is the
	// second-mutation wedge: the settle continuation must stay schedulable.
	// recordGoalResult already refused the durable candidate stores on the
	// same condition; this guard refuses the interaction surface itself.
	if !s.freeStateRoundPendingSettlementForConversation(conversationID) {
		if candidate := res.ExecutionMemory.PendingMixTickCandidate; candidate != nil && strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
			typed := candidate.ToPendingCandidate(conversationID, res.GoalID, res.RunID, "")
			s.upsertPendingCandidate(typed)
			resp.NeedsConfirmation = true
			resp.GoalStatus = string(agentruntime.StatusWaitingConfirmation)
			resp.StopReason = agentloop.StopReasonNeedsConfirmation
			resp.Workflow = "mix_tick"
			resp.WorkflowData = typedPendingPayload(pendingMixTickEventPayload(*candidate, candidate.ObservationID), typed)
			resp.TypedEvents = append(resp.TypedEvents, agentprotocol.ToMap(agentprotocol.NewEvent(typed, typed.Source)))
			req := mixTickInteractionRequest(conversationID, res.GoalID, res.RunID, *candidate)
			resp.InteractionRequests = []AgentInteractionRequest{req}
			s.storePendingInteraction(req, req.Payload)
			if resp.AgentPlan != nil {
				resp.AgentPlan.Status = string(agentruntime.StatusWaitingConfirmation)
			}
		}
		if treatment := res.ExecutionMemory.PendingMixTreatment; treatment != nil && strings.EqualFold(strings.TrimSpace(treatment.Status), "pending_confirmation") {
			if localized := localizedMixTreatmentUserReply(resp.Reply, *treatment); localized != "" {
				resp.Reply = localized
			}
			typed := treatment.ToPendingCandidate(conversationID, res.GoalID, res.RunID, "")
			s.upsertPendingCandidate(typed)
			resp.NeedsConfirmation = true
			resp.GoalStatus = string(agentruntime.StatusWaitingConfirmation)
			resp.StopReason = agentloop.StopReasonNeedsConfirmation
			resp.Workflow = "mix_treatment"
			resp.WorkflowData = mixTreatmentInteractionPayload(*treatment)
			resp.WorkflowData = typedPendingPayload(resp.WorkflowData, typed)
			resp.TypedEvents = append(resp.TypedEvents, agentprotocol.ToMap(agentprotocol.NewEvent(typed, typed.Source)))
			req := mixTreatmentInteractionRequest(conversationID, res.GoalID, res.RunID, resp.Reply, *treatment)
			resp.InteractionRequests = []AgentInteractionRequest{req}
			s.storePendingInteraction(req, req.Payload)
			if resp.AgentPlan != nil {
				resp.AgentPlan.Status = string(agentruntime.StatusWaitingConfirmation)
			}
		}
	} else if (res.ExecutionMemory.PendingMixTickCandidate != nil && strings.EqualFold(strings.TrimSpace(res.ExecutionMemory.PendingMixTickCandidate.Status), "pending_confirmation")) ||
		(res.ExecutionMemory.PendingMixTreatment != nil && strings.EqualFold(strings.TrimSpace(res.ExecutionMemory.PendingMixTreatment.Status), "pending_confirmation")) {
		if s.logger != nil {
			s.logger.Info("[mix.pending] refused interaction surface during settlement conversation=%s goal=%s",
				conversationID, res.GoalID)
		}
	}
	if len(resp.WorkflowData) == 0 && strings.TrimSpace(res.ExecutionMemory.MixDiagnosisContextID) != "" {
		resp.WorkflowData = mixDiagnosisContextPayload(res.ExecutionMemory)
	}
	return resp
}

// Agent-loop tools keep their original response under executed[].result. A
// formal interaction there is still the card the UI must render; promoting it
// prevents a generic confirmation card from replacing a workflow-specific
// choice supplied by a read-only observation workflow.
func agentLoopInteractionRequests(executed []map[string]any) []AgentInteractionRequest {
	requests := make([]AgentInteractionRequest, 0)
	seen := map[string]bool{}
	for _, row := range executed {
		result := mapValue(row["result"])
		for _, request := range interactionRequestsFromAny(result["interaction_requests"]) {
			id := strings.TrimSpace(request.ID)
			if id != "" {
				if seen[id] {
					continue
				}
				seen[id] = true
			}
			requests = append(requests, request)
		}
	}
	return requests
}

func chatResponseLooksMixRelated(res agentloop.Result) bool {
	if res.ExecutionMemory.PendingMixTreatment != nil || res.ExecutionMemory.PendingMixTickCandidate != nil || res.ExecutionMemory.PendingStaticBalancePlan != nil || res.ExecutionMemory.PendingPanLayoutPlan != nil {
		return true
	}
	for _, executed := range res.Executed {
		tool := strings.ToLower(strings.TrimSpace(firstNonEmpty(cleanContextText(executed["tool"]), cleanContextText(executed["command_name"]))))
		if tool == "" {
			if result := mapValue(executed["result"]); len(result) > 0 && (result["acoustic_package_status"] != nil || result["mom_projection"] != nil) {
				return true
			}
			continue
		}
		if strings.Contains(tool, "mix.observe") || strings.Contains(tool, "mix.read") || strings.Contains(tool, "mix.request_observation") || strings.Contains(tool, "mix.derive") {
			return true
		}
		if result := mapValue(executed["result"]); len(result) > 0 && (result["acoustic_package_status"] != nil || result["mom_projection"] != nil) {
			return true
		}
	}
	return false
}

func mixTreatmentInteractionPayload(treatment agentloop.MixTreatmentPending) map[string]any {
	display := localizedMixTreatmentDisplayPayload(treatment)
	payload := map[string]any{
		"schema_version":       treatment.SchemaVersion,
		"status":               treatment.Status,
		"intent":               treatment.Intent,
		"target_ref":           treatment.TargetRef,
		"action_kind":          treatment.ActionKind,
		"processor_type":       treatment.ProcessorType,
		"delta_db":             treatment.DeltaDB,
		"delta_pan":            treatment.DeltaPan,
		"plugin_id":            treatment.PluginID,
		"plugin_name":          treatment.PluginName,
		"control":              treatment.Control,
		"target":               cloneContext(treatment.Target),
		"confidence":           treatment.Confidence,
		"reasoning_summary":    treatment.ReasoningSummary,
		"evidence_refs":        append([]string(nil), treatment.EvidenceRefs...),
		"diagnosis_context_id": treatment.DiagnosisContextID,
		"diagnosis_context":    cloneContext(treatment.DiagnosisContext),
		"needs_resolution":     append([]string(nil), treatment.NeedsResolution...),
		"observation_id":       treatment.ObservationID,
		"display":              display,
	}
	if value := cleanContextText(display["confidence"]); value != "" {
		payload["display_confidence"] = value
	}
	if value := cleanContextText(display["reasoning_summary"]); value != "" {
		payload["display_reasoning_summary"] = value
	}
	if value := cleanContextText(display["card_body"]); value != "" {
		payload["display_card_body"] = value
	}
	if value := contextStringSlice(display["needs_resolution"]); len(value) > 0 {
		payload["display_needs_resolution"] = value
	}
	if treatment.TargetPan != nil {
		payload["target_pan"] = *treatment.TargetPan
	}
	typed := treatment.ToPendingCandidate(treatment.ConversationID, "", "", "")
	payload = typedPendingPayload(payload, typed)
	removeEmptyTreatmentValues(payload)
	return payload
}

func mixDiagnosisContextPayload(memory agentloop.ExecutionMemory) map[string]any {
	payload := map[string]any{
		"schema_version":        "mix_diagnosis_context_payload.v0",
		"diagnosis_context_id":  strings.TrimSpace(memory.MixDiagnosisContextID),
		"diagnosis_context":     cloneContext(memory.MixDiagnosisContext),
		"mix_diagnosis_context": cloneContext(memory.MixDiagnosisContext),
	}
	removeEmptyTreatmentValues(payload)
	return payload
}

func typedPendingPayload(payload map[string]any, pending agentprotocol.PendingCandidate) map[string]any {
	if payload == nil {
		payload = map[string]any{}
	}
	payload["typed_state"] = agentprotocol.ToMap(pending)
	payload["typed_event"] = agentprotocol.ToMap(agentprotocol.NewEvent(pending, pending.Source))
	return payload
}

func mixTreatmentInteractionRequest(conversationID, goalID, runID, reply string, treatment agentloop.MixTreatmentPending) AgentInteractionRequest {
	payload := mixTreatmentInteractionPayload(treatment)
	typed := treatment.ToPendingCandidate(conversationID, goalID, runID, "")
	payload = typedPendingPayload(payload, typed)
	payload["conversation_id"] = conversationID
	payload["request_context"] = contextWithGoal(map[string]any{"conversation_id": conversationID}, goalID, runID)
	body := firstNonEmpty(cleanContextText(payload["display_card_body"]), cleanContextText(payload["display_reasoning_summary"]), localizedMixTreatmentReasoning(treatment), strings.TrimSpace(reply), "这个混音动作正在等待确认。")
	return AgentInteractionRequest{
		ID:             "interaction_" + randomID(),
		Kind:           "mix_treatment_confirmation",
		Type:           "mix_treatment_confirmation",
		Source:         "vit_agent",
		Workflow:       "mix_treatment",
		Title:          "混音建议待确认",
		Body:           body,
		Status:         "waiting_for_user",
		ConversationID: conversationID,
		GoalID:         goalID,
		RunID:          runID,
		Payload:        payload,
		Data:           payload,
		Actions: []AgentInteractionAction{
			{ID: "approve", Label: "确认执行", Style: "primary", Recommended: true},
			{ID: "cancel", Label: "取消", Style: "secondary"},
		},
	}
}

func mixTickInteractionRequest(conversationID, goalID, runID string, candidate agentloop.PendingMixTickCandidate) AgentInteractionRequest {
	typed := candidate.ToPendingCandidate(conversationID, goalID, runID, "")
	payload := typedPendingPayload(pendingMixTickEventPayload(candidate, candidate.ObservationID), typed)
	payload["conversation_id"] = conversationID
	payload["request_context"] = contextWithGoal(map[string]any{"conversation_id": conversationID}, goalID, runID)
	return AgentInteractionRequest{
		ID:             "interaction_" + randomID(),
		Kind:           "mix_tick_confirmation",
		Type:           "mix_tick_confirmation",
		Source:         "vit_agent",
		Workflow:       "mix_tick",
		Stage:          "pending_confirmation",
		Title:          "混音单步待确认",
		Body:           pendingMixTickEventBody(candidate),
		Status:         "waiting_for_user",
		ConversationID: conversationID,
		GoalID:         goalID,
		RunID:          runID,
		Payload:        payload,
		Data:           payload,
		Actions: []AgentInteractionAction{
			{ID: "approve", Label: "确认执行", Style: "primary", Recommended: true},
			{ID: "cancel", Label: "取消", Style: "secondary"},
		},
	}
}

func agentLoopPendingDecisions(cont *agentloop.Continuation) []policy.Decision {
	if cont == nil || cont.PendingToolCall == nil {
		return nil
	}
	call := cont.PendingToolCall
	cmd := cloneStringAnyMap(call.Command)
	if len(cmd) == 0 {
		cmd = cloneStringAnyMap(call.Args)
	}
	if cmd == nil {
		cmd = map[string]any{}
	}
	if firstNonEmpty(fmt.Sprint(cmd["tool"])) == "" && strings.TrimSpace(call.Tool) != "" {
		cmd["tool"] = strings.TrimSpace(call.Tool)
	}
	if firstNonEmpty(fmt.Sprint(cmd["cmd"])) == "" && strings.TrimSpace(call.Tool) != "" {
		if spec, ok := tools.DefaultCatalog().LookupTool(strings.TrimSpace(call.Tool)); ok {
			cmd["cmd"] = spec.CommandName
		}
	}
	decision := policy.Classify(cmd)
	if strings.TrimSpace(decision.Reason) == "" {
		decision.Reason = strings.TrimSpace(call.Reason)
	}
	return []policy.Decision{decision}
}

func (s *Server) handleAgentLoopConfirm(w http.ResponseWriter, r *http.Request, planID string, plan PendingPlan, decision string) {
	status, response := s.resolveAgentLoopConfirm(r.Context(), planID, plan, decision)
	writeJSON(w, status, response)
}

func (s *Server) resolveAgentLoopConfirm(ctx context.Context, planID string, plan PendingPlan, decision string) (statusCode int, response map[string]any) {
	started := time.Now()
	defer func() {
		if s != nil && s.logger != nil {
			s.logger.Info("[timing] agent_loop_confirm total_ms=%d plan=%s status_code=%d response_status=%s goal=%s next_plan=%s needs_confirmation=%t err=%t",
				time.Since(started).Milliseconds(),
				planID,
				statusCode,
				strings.TrimSpace(fmt.Sprint(response["status"])),
				strings.TrimSpace(fmt.Sprint(response["goal_id"])),
				strings.TrimSpace(fmt.Sprint(response["next_plan_id"])),
				boolValue(response["needs_confirmation"]),
				strings.TrimSpace(fmt.Sprint(response["error"])) != "",
			)
		}
	}()
	goalID, runID := goalIDsFromContext(plan.Context)
	projectPath := projectPathFromChatContext(plan.Context)
	mode := agentModeFromContext(plan.Context)
	if projectPath == "" && plan.GoalContinuation != nil {
		projectPath = projectPathFromChatContext(plan.GoalContinuation.Context)
		mode = agentModeFromContext(plan.GoalContinuation.Context)
	}
	conversationID := strings.TrimSpace(fmt.Sprint(plan.WorkflowData["conversation_id"]))
	if !isApprovalDecision(decision) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusCancelled, nil)
		s.clearGoalContinuation(goalID)
		projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		return http.StatusOK, map[string]any{"status": "ok", "message": "cancelled", "plan_id": planID, "goal_id": goalID, "run_id": runID, "agent_mode": mode, "goal_status": string(agentruntime.StatusCancelled), "project_history": projectHistory, "agent_plan": agentPlanForMode(mode, simpleAgentPlan(goalID, runID, agentruntime.StatusCancelled, "", "", "", projectHistory))}
	}
	if plan.GoalContinuation == nil {
		err := "goal confirmation continuation is missing"
		s.harness.CompleteGoal(goalID, errors.New(err))
		projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		return http.StatusOK, map[string]any{"status": "error", "message": err, "plan_id": planID, "goal_id": goalID, "run_id": runID, "agent_mode": mode, "goal_status": string(agentruntime.StatusFailed), "project_history": projectHistory, "agent_plan": agentPlanForMode(mode, simpleAgentPlan(goalID, runID, agentruntime.StatusFailed, "", "", err, projectHistory))}
	}
	// 598 CHAT-CONFIRM-CONTINUATION-1 defense: an approved agentloop
	// confirmation plan must still carry the pending tool call it asked the user
	// to approve. 596 forensics (582 run 2, 2026-12-02): the confirmation
	// checkpoint was terminalized and the restore pass re-bound the plan to an
	// older pending=nil clarification checkpoint; ResumeAfterConfirmation then
	// fail-closed with "confirmation continuation is missing pending tool call",
	// the goal went failed and the confirmation card was already consumed — no
	// answerable path, no replan. Answer with the explicit recoverable receipt
	// instead: the confirmation is expired, nothing executes, the goal stays
	// answerable (never completed/failed here), and the receipt still lands in
	// the conversation history.
	if plan.Workflow == agentLoopConfirmationWorkflow && plan.GoalContinuation.PendingToolCall == nil {
		return http.StatusOK, s.agentLoopConfirmationExpiredReceipt(ctx, planID, plan, goalID, runID, projectPath, mode, conversationID)
	}
	cfg, _, err := config.Load()
	if err != nil || !cfg.Complete() {
		msg := "AI 配置不可用，无法继续当前 Agent 任务。"
		if err != nil {
			msg += " " + err.Error()
		}
		s.harness.CompleteGoal(goalID, errors.New(msg))
		projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		return http.StatusOK, map[string]any{"status": "error", "message": msg, "plan_id": planID, "goal_id": goalID, "run_id": runID, "agent_mode": mode, "goal_status": string(agentruntime.StatusFailed), "project_history": projectHistory, "agent_plan": agentPlanForMode(mode, simpleAgentPlan(goalID, runID, agentruntime.StatusFailed, "", "", msg, projectHistory))}
	}
	cont := *plan.GoalContinuation
	cont.State = s.harness.UserStateSummary(ctx)
	cont.ProjectHistory = s.harness.ProjectHistorySummaryForProject(ctx, cont.GoalID, projectPath)
	if len(cont.ProjectHistory) > 0 {
		cont.State = cloneContext(cont.State)
		cont.State["project_history"] = cont.ProjectHistory
	}
	toolContext := s.agentLoopToolContext(mode, firstNonEmpty(cont.UserText, cont.Summary), cont.Context)
	cont.CatalogSummary = toolContext.CatalogSummary
	cont.AllowedTools = toolContext.AllowedTools
	var res agentloop.Result
	resumeStarted := time.Now()
	if useLegacyPlannerLoop() {
		runner := s.newAgentLoopRunner(cfg, mode)
		res = runner.ResumeAfterConfirmation(ctx, cont)
	} else {
		messageLoop := s.newAgentMessageLoop(cfg, mode)
		res = messageLoop.ResumeAfterConfirmation(ctx, cont)
	}
	if s.logger != nil {
		s.logger.Info("[timing] agent_loop_confirm.resume ms=%d plan=%s goal=%s mode=%s status=%s stop=%s executed=%d",
			time.Since(resumeStarted).Milliseconds(), planID, res.GoalID, mode, res.Status, res.StopReason, len(res.Executed))
	}
	resp := s.chatResponseFromAgentLoopResult(conversationID, mode, res)
	ensureChatResponseMessageProtocol(&resp)
	status := "ok"
	if strings.TrimSpace(resp.Error) != "" {
		status = "error"
	}
	responsePlanID := AgentLoopConfirmResponsePlanID(planID, resp)
	projectHistory := resp.ProjectHistory
	if strings.TrimSpace(resp.Reply) != "" {
		historyData := chatResponseHistoryData(resp, map[string]any{})
		if len(resp.Artifacts) > 0 {
			historyData["artifacts"] = artifactSummaryRows(resp.Artifacts)
		}
		if len(resp.ProjectResultCards) > 0 {
			historyData["project_result_cards"] = resp.ProjectResultCards
		}
		if updatedHistory := s.harness.RecordConversationNodeForProjectWithData(ctx, projectPath, "vit", resp.Reply, resp.GoalID, resp.RunID, historyData); len(updatedHistory) > 0 {
			projectHistory = updatedHistory
		}
	}
	if len(projectHistory) == 0 {
		projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, resp.GoalID, projectPath)
	}
	resp.ProjectHistory = projectHistory
	syncChatResponseMessageIdentityFromHistory(&resp)
	syncAgentPlanProjectHistory(&resp)
	s.attachInteractionRequests(&resp)
	return http.StatusOK, map[string]any{
		"status":                       status,
		"message":                      resp.Reply,
		"reply":                        resp.Reply,
		"plan_id":                      responsePlanID,
		"confirmed_plan_id":            planID,
		"next_plan_id":                 resp.PlanID,
		"goal_id":                      resp.GoalID,
		"run_id":                       resp.RunID,
		"agent_mode":                   mode,
		"goal_status":                  resp.GoalStatus,
		"goal_summary":                 resp.GoalSummary,
		"current_step":                 resp.CurrentStep,
		"completed_steps":              resp.CompletedSteps,
		"stop_reason":                  resp.StopReason,
		"limit_type":                   resp.LimitType,
		"needs_confirmation":           resp.NeedsConfirmation,
		"preview":                      resp.Preview,
		"replies":                      resp.ExecutedKernelReply,
		"executed_kernel_reply":        resp.ExecutedKernelReply,
		"project_result_cards":         resp.ProjectResultCards,
		"artifacts":                    resp.Artifacts,
		"project_history":              projectHistory,
		"agent_plan":                   resp.AgentPlan,
		"interaction_requests":         resp.InteractionRequests,
		"typed_events":                 resp.TypedEvents,
		"acoustic_package_status":      resp.AcousticPackageStatus,
		"acoustic_package_status_path": resp.AcousticPackageStatusPath,
		"error":                        resp.Error,
		"lifecycle":                    resp.Lifecycle,
		"persistence":                  resp.Persistence,
		"message_kind":                 resp.MessageKind,
		"turn_id":                      resp.TurnID,
		"logical_message_id":           resp.LogicalMessageID,
		"supersedes":                   resp.Supersedes,
	}
}

// agentLoopConfirmationExpiredMessage is the user-facing recoverable receipt for
// a confirmation whose approved work is gone (596 shape). It names the next
// action instead of leaking the agentloop fail-closed string.
const agentLoopConfirmationExpiredMessage = "该确认已过期/计划已失效，请重发本轮需求，我会重新给出确认卡。原待确认的操作未执行，工程未发生修改。"

// agentLoopConfirmationExpiredReceipt answers an approved agentloop
// confirmation whose plan continuation no longer holds the pending tool call.
// The confirmation card was consumed by takePendingPlan, so the decision is
// NOT executed here; the goal is kept answerable instead of being completed as
// failed (the pre-598 behavior: CompleteGoal(failed) + "confirmation
// continuation is missing pending tool call" — no recovery path for the user).
// The structured receipt carries error_code=confirmation_expired for clients
// and lands a readable execution receipt node in the conversation history so a
// reload still shows what happened.
func (s *Server) agentLoopConfirmationExpiredReceipt(ctx context.Context, planID string, plan PendingPlan, goalID, runID, projectPath, mode, conversationID string) map[string]any {
	if s.logger != nil {
		continuationID := ""
		if plan.GoalContinuation != nil {
			continuationID = strings.TrimSpace(plan.GoalContinuation.ContinuationID)
		}
		s.logger.Warn("[chat.confirm.expired] plan=%s goal=%s run=%s continuation=%s reason=confirmation_continuation_missing_pending_tool_call",
			planID, goalID, runID, firstNonEmpty(continuationID, "none"))
	}
	// Keep the goal answerable: a non-terminal goal is parked back on
	// waiting_confirmation so the user's resend can produce a fresh card. A
	// goal that was already terminal is reported honestly and not resurrected.
	goalStatus := s.harness.RuntimeStatus(goalID).Status
	if !isTerminalGoalStatus(goalStatus) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
		if persisted := s.harness.RuntimeStatus(goalID).Status; strings.TrimSpace(string(persisted)) != "" {
			goalStatus = persisted
		}
	}
	receipt := ChatResponse{
		ConversationID: conversationID,
		GoalID:         goalID,
		RunID:          runID,
		AgentMode:      mode,
		Reply:          agentLoopConfirmationExpiredMessage,
		GoalStatus:     string(goalStatus),
		MessageKind:    "execution_receipt",
		Lifecycle:      "durable",
		Persistence:    "project_history",
	}
	historyData := chatResponseHistoryData(receipt, map[string]any{})
	projectHistory := s.harness.RecordConversationNodeForProjectWithData(ctx, projectPath, "vit", agentLoopConfirmationExpiredMessage, goalID, runID, historyData)
	if len(projectHistory) == 0 {
		projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
	}
	response := map[string]any{
		"status":             "error",
		"error_code":         "confirmation_expired",
		"message":            agentLoopConfirmationExpiredMessage,
		"reply":              agentLoopConfirmationExpiredMessage,
		"plan_id":            planID,
		"confirmed_plan_id":  planID,
		"goal_id":            goalID,
		"run_id":             runID,
		"agent_mode":         mode,
		"goal_status":        string(goalStatus),
		"stop_reason":        "confirmation_expired",
		"plan_status":        "expired",
		"decision_executed":  false,
		"mutation_performed": false,
		"project_history":    projectHistory,
	}
	if agentPlan := agentPlanForMode(mode, simpleAgentPlan(goalID, runID, goalStatus, "", "", "", projectHistory)); agentPlan != nil {
		response["agent_plan"] = agentPlan
	}
	return response
}

func attachAcousticPackageStatusFromAgentLoopResult(resp *ChatResponse, executed []map[string]any) {
	if resp == nil {
		return
	}
	for i := len(executed) - 1; i >= 0; i-- {
		result := mapValue(executed[i]["result"])
		if len(result) == 0 {
			continue
		}
		status := mapValue(result["acoustic_package_status"])
		if len(status) == 0 {
			continue
		}
		if len(resp.AcousticPackageStatus) == 0 {
			resp.AcousticPackageStatus = status
			resp.AcousticPackageStatusPath = cleanContextText(result["acoustic_package_status_path"])
		}
		for _, event := range mapRowsFromAny(result["typed_events"]) {
			if !chatResponseHasTypedEvent(resp.TypedEvents, event) {
				resp.TypedEvents = append(resp.TypedEvents, event)
			}
		}
		return
	}
}

func chatResponseHasTypedEvent(events []map[string]any, candidate map[string]any) bool {
	if len(candidate) == 0 {
		return true
	}
	candidateType := cleanContextText(firstPresent(candidate, "event_type", "state_kind", "kind"))
	candidateID := cleanContextText(firstPresent(candidate, "state_id", "id"))
	for _, event := range events {
		if len(event) == 0 {
			continue
		}
		eventType := cleanContextText(firstPresent(event, "event_type", "state_kind", "kind"))
		eventID := cleanContextText(firstPresent(event, "state_id", "id"))
		if candidateType != "" && eventType == candidateType && candidateID != "" && eventID == candidateID {
			return true
		}
	}
	return false
}

func firstPresent(row map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := row[key]; ok {
			return value
		}
	}
	return nil
}

func AgentLoopConfirmResponsePlanID(confirmedPlanID string, resp ChatResponse) string {
	if resp.NeedsConfirmation {
		if nextPlanID := strings.TrimSpace(resp.PlanID); nextPlanID != "" {
			return nextPlanID
		}
	}
	return confirmedPlanID
}

// freeStateDecisionSummaryRow projects the durable loop's latest decision face
// into the bounded receipt map carried by the bare-continue swallow reply
// (M3-CHAT-HOST-CARRY-FIX-1 面三 T1a) and reused by the terminal summary
// delivery. It is a projection of state the loop already holds — latest
// decision + proposal outline + latest observation face + budget counters —
// with no new protocol and no new UX face. Text fields are rune-bounded so a
// verbose model summary cannot balloon the WorkflowData payload.
func freeStateDecisionSummaryRow(loop freeStateReasoningLoop) map[string]any {
	summary := map[string]any{
		"loop_status":         strings.TrimSpace(loop.Status),
		"cycle":               loop.Cycle,
		"continuation_used":   loop.ContinuationUsed,
		"continuation_budget": loop.ContinuationBudget,
	}
	if loop.TerminalTurnLocked {
		summary["terminal_turn_locked"] = true
	}
	if decision := loop.LatestDecision; decision != nil {
		summary["decision_status"] = strings.TrimSpace(decision.Status)
		if text := truncateTerminalFinding(decision.Summary); text != "" {
			summary["decision_summary"] = text
		}
		if proposal := decision.ImprovementProposal; proposal != nil {
			summary["proposal"] = freeStateProposalOutline(proposal)
		}
	}
	if observation := loop.LatestObservation; observation != nil {
		summary["latest_observation"] = map[string]any{
			"tool":   firstNonEmpty(strings.TrimSpace(observation.Tool), strings.TrimSpace(observation.CommandName)),
			"status": strings.TrimSpace(observation.Status),
		}
	}
	if len(loop.ObservationReceipts) > 0 {
		summary["observation_receipt_count"] = len(loop.ObservationReceipts)
	}
	return summary
}

// freeStateProposalOutline reduces an improvement proposal to its structural
// identity for the swallow-reply receipt and the terminal summary: what gets
// proposed where, in one bounded map. Parameter points are never expanded —
// the bounds map itself already carries the ranges the admission gate checks.
func freeStateProposalOutline(proposal *agentprotocol.ImprovementProposal) map[string]any {
	outline := map[string]any{
		"action_domain": strings.TrimSpace(proposal.ActionDomain),
		"action_kind":   strings.TrimSpace(proposal.ActionKind),
	}
	if text := truncateTerminalFinding(proposal.ImprovementIntent); text != "" {
		outline["intent"] = text
	}
	if proposal.Confidence > 0 {
		outline["confidence"] = proposal.Confidence
	}
	if len(proposal.ParameterBounds) > 0 {
		outline["parameter_bounds"] = proposal.ParameterBounds
	}
	return outline
}

// freeStateTerminalSummaryReply composes the one-paragraph terminal receipt
// delivered to the original conversation when a scheduler-driven chain
// settles (M3-CHAT-HOST-CARRY-FIX-1 面三 T1b). The writegate1 rounds showed
// the background terminal slice's outcome landing only in goal state/history
// with zero chat-face delivery (forensics report §3.1 step 3), so the user
// nudging "继续" kept reading "already queued" forever. The reply names the
// settlement kind in plain language, carries the model's own summary and the
// proposal outline when one exists, and runs the settled-chain guardrail
// (internal codes stripped). No protocol, no new UI — it rides the existing
// scheduler_chain terminal event, whose webui synthesis is goal-keyed and
// therefore idempotent against the chain-end gate's own delivery.
func freeStateTerminalSummaryReply(loop freeStateReasoningLoop) string {
	decision := loop.LatestDecision
	if decision == nil {
		return ""
	}
	lead := ""
	switch strings.ToLower(strings.TrimSpace(decision.Status)) {
	case agentloop.FreeStateCapabilityBlocked:
		lead = "这轮任务已停在能力边界，没有执行任何修改。"
	case agentloop.FreeStateNeedsExperiment:
		lead = "这轮任务已经形成一个有边界的改善提案，还没有执行；需要你确认后才会写入。"
	case agentloop.FreeStateNoCandidateFound:
		lead = "这轮任务没有找到可行的改善候选，已按无候选收尾。"
	case agentloop.FreeStateBlocked:
		lead = "这轮任务已按边界条件收尾。"
	default:
		return ""
	}
	parts := []string{lead}
	if text := truncateTerminalFinding(decision.Summary); text != "" {
		parts = append(parts, text)
	}
	if proposal := decision.ImprovementProposal; proposal != nil {
		if outline := freeStateProposalOutline(proposal); len(outline) > 0 {
			detail := make([]string, 0, 3)
			if intent, ok := outline["intent"].(string); ok && intent != "" {
				detail = append(detail, intent)
			}
			if domain, ok := outline["action_domain"].(string); ok && domain != "" {
				detail = append(detail, domain)
			}
			if len(detail) > 0 {
				parts = append(parts, "提案概要："+strings.Join(detail, "（")+"）。")
			}
		}
	}
	return sanitizeSettledTerminalReply(strings.Join(parts, ""))
}

// freeStateSchedulerDrivenGoalLocked reports whether the goal's terminal slice
// is running under the scheduler's claim: a durable record in Running state
// for this goal exists while recordGoalResult books the result. The HTTP turn
// path never holds such a claim (the claim lease lives only between the
// scheduler's claim and its release), so this is the authority that separates
// a background terminal slice — whose ChatResponse has no delivery channel —
// from an HTTP turn the caller renders itself. Caller holds s.mu.
func (s *Server) freeStateSchedulerDrivenGoalLocked(goalID string) bool {
	if strings.TrimSpace(goalID) == "" {
		return false
	}
	for _, item := range s.durableContinuations {
		if item.GoalID == goalID && item.Status == ContinuationRunning {
			return true
		}
	}
	return false
}

func (s *Server) recordGoalResult(conversationID string, res agentloop.Result) error {
	if s == nil || res.GoalID == "" {
		return nil
	}
	var pendingEvents []AgentEvent
	autoContinuation := false
	// Read before the s.mu section: authorityModeSnapshot takes s.mu itself,
	// and this function holds it across the pending-event projection below.
	pendingAutoApply := res.FreeStateDecision != nil && res.FreeStateDecision.ImprovementProposal != nil &&
		s.authorityModeSnapshot() == authorityModeFull
	// 598 CHAT-CONFIRM-CONTINUATION-1: terminal-turning the goal's durable set
	// below can terminalize a waiting-for-user-confirmation checkpoint (596's
	// unexplained cancellation surface). Collect the transitions under the lock
	// and emit the [continuation.cancel] lines after it is released.
	var goalTerminalTransitions []continuationTerminalTransition
	s.mu.Lock()
	// M3-CHAT-HOST-CARRY-FIX-1 面三 T1b: capture the scheduler-claim evidence
	// BEFORE the terminal bookkeeping below settles the claim's record — once
	// this function rewrites the record to a terminal lifecycle the "running"
	// shape is gone. The claim lease exists only between the scheduler's claim
	// and its release, so this is what tells a background terminal slice (no
	// HTTP response channel) apart from an HTTP turn the caller renders.
	schedulerDrivenSlice := s.freeStateSchedulerDrivenGoalLocked(res.GoalID)
	if s.goalContinuations == nil {
		s.goalContinuations = map[string]agentloop.Continuation{}
	}
	if s.durableContinuations == nil {
		s.durableContinuations = map[string]DurableContinuation{}
	}
	if strings.TrimSpace(conversationID) != "" {
		s.conversationGoals[conversationID] = res.GoalID
		if hasAgentLoopExecutionMemory(res.ExecutionMemory) {
			s.conversationMemory[conversationID] = cloneAgentLoopExecutionMemory(res.ExecutionMemory)
		} else {
			delete(s.conversationMemory, conversationID)
		}
		// An applied experiment round pending settlement has already spent its
		// single mutation budget. Storing another pending mix tick/treatment
		// here parks the newest continuation at waiting_interaction; the
		// driver-side experiment filter refuses to approve it, nudges cannot
		// cross the boundary, and the settle turn never runs again
		// (S2e, 2026-08-28 121306→130901 smokes: every failed run wedged on
		// exactly this storage). The spent-mutation guard widens the same
		// refusal to the post-action-observation race window: a round whose
		// intervention is booked but whose deterministic observation booking
		// has not landed yet still owes its settle report, and its refused
		// settle turn must not fall back into a second-mutation tick
		// (2026-08-29 S3c smoke: the refused round-2 report stored a tick whose
		// waiting checkpoint failed the restart-idempotency check).
		roundPendingSettlement := false
		if loop, exists := s.freeStateLoops[conversationID]; exists {
			roundPendingSettlement = freeStateLoopRoundPendingSettlement(loop) || freeStateLoopRoundSpentMutation(loop) ||
				freeStateLoopRoundSettleRefused(loop)
		}
		if roundPendingSettlement {
			if candidate := res.ExecutionMemory.PendingMixTickCandidate; candidate != nil && strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
				if s.logger != nil {
					s.logger.Info("[mix.tick.pending] refused mid-settlement round conversation=%s goal=%s %s observation=%s",
						conversationID, res.GoalID, pendingMixTickLogSummary(*candidate), candidate.ObservationID)
				}
				res.ExecutionMemory.PendingMixTickCandidate = nil
				if hasAgentLoopExecutionMemory(res.ExecutionMemory) {
					s.conversationMemory[conversationID] = cloneAgentLoopExecutionMemory(res.ExecutionMemory)
				}
			}
			if treatment := res.ExecutionMemory.PendingMixTreatment; treatment != nil && strings.EqualFold(strings.TrimSpace(treatment.Status), "pending_confirmation") {
				if s.logger != nil {
					s.logger.Info("[mix.treatment.pending] refused mid-settlement round conversation=%s goal=%s action=%s processor=%s target=%s",
						conversationID, res.GoalID, treatment.ActionKind, treatment.ProcessorType, treatment.TargetRef)
				}
				res.ExecutionMemory.PendingMixTreatment = nil
				if hasAgentLoopExecutionMemory(res.ExecutionMemory) {
					s.conversationMemory[conversationID] = cloneAgentLoopExecutionMemory(res.ExecutionMemory)
				}
			}
		}
		if candidate := res.ExecutionMemory.PendingMixTickCandidate; candidate != nil && strings.EqualFold(strings.TrimSpace(candidate.Status), "pending_confirmation") {
			typed := candidate.ToPendingCandidate(conversationID, res.GoalID, res.RunID, "")
			s.upsertPendingCandidate(typed)
			s.pendingMixTicks[conversationID] = *candidate
			// B6 缺陷③（goalrunner 投影面）：伴随改善提案的 mix-tick 候选在
			// 完全访问下由 improvement-proposal 路由在同回合直接应用（无确认
			// 卡），此投影事件不得承诺「等待你确认」；普通 mix-tick 候选即使
			// 完全访问也仍等用户明确执行指令，保持待确认文案。
			if s.logger != nil {
				s.logger.Info("[mix.tick.pending] stored conversation=%s goal=%s run=%s %s observation=%s",
					conversationID, res.GoalID, res.RunID, pendingMixTickLogSummary(*candidate), candidate.ObservationID)
			}
			pendingEvents = append(pendingEvents, AgentEvent{
				Type:     "mix_tick.pending",
				GoalID:   res.GoalID,
				RunID:    res.RunID,
				ItemType: "mix_tick",
				Status:   "pending_confirmation",
				Title:    pendingMixTickEventTitleForMode(pendingAutoApply),
				Body:     pendingMixTickEventBodyForMode(*candidate, pendingAutoApply),
				Payload:  typedPendingPayload(pendingMixTickEventPayloadForMode(*candidate, candidate.ObservationID, pendingAutoApply), typed),
			})
		}
		if treatment := res.ExecutionMemory.PendingMixTreatment; treatment != nil && strings.EqualFold(strings.TrimSpace(treatment.Status), "pending_confirmation") {
			typed := treatment.ToPendingCandidate(conversationID, res.GoalID, res.RunID, "")
			s.upsertPendingCandidate(typed)
			if s.pendingTreatments == nil {
				s.pendingTreatments = map[string]agentloop.MixTreatmentPending{}
			}
			s.pendingTreatments[conversationID] = *treatment
			if s.logger != nil {
				s.logger.Info("[mix.treatment.pending] stored conversation=%s goal=%s run=%s action=%s processor=%s target=%s observation=%s",
					conversationID, res.GoalID, res.RunID, treatment.ActionKind, treatment.ProcessorType, treatment.TargetRef, treatment.ObservationID)
			}
			treatmentPayload := mixTreatmentInteractionPayload(*treatment)
			treatmentPayload["conversation_id"] = conversationID
			treatmentPayload = typedPendingPayload(treatmentPayload, typed)
			pendingEvents = append(pendingEvents, AgentEvent{
				Type:     "mix_treatment.pending",
				GoalID:   res.GoalID,
				RunID:    res.RunID,
				ItemType: "mix_treatment",
				Status:   "pending_confirmation",
				Title:    "混音建议待确认",
				Body:     firstNonEmpty(cleanContextText(treatmentPayload["display_card_body"]), localizedMixTreatmentReasoning(*treatment)),
				Payload:  treatmentPayload,
			})
		}
	}
	autoContinuationBudgetExhausted := false
	// CONT-STALL-1 observability: the arming decision used to be invisible. The
	// 2026-09-12 22:54 real stack parked 203 s with a zero-event, zero-log gap
	// between the slice's turn.completed and the user's manual stop, and no
	// surface could say whether the next slice was armed, parked at an
	// unanswerable boundary, or dropped. Capture the decision's inputs here so
	// the single [continuation.arm] line below can be reconciled against the
	// scheduler's own [continuation.claim] lines.
	armedDurableID := ""
	armedDurableStatus := ""
	armRequiresUserInteraction := false
	// D1-AUDITION-GAP-1: set when a completed turn lands while the round still
	// owes its governed outcome; the goal correction itself runs AFTER s.mu is
	// released (SetGoalStatus takes the harness lock, and the owed predicate
	// must be read from the raw loop map while the mutex is already held —
	// calling freeStateLoopOwesExperimentOutcomeFor in here self-deadlocks).
	completedOverOwedOutcome := false
	if res.Continuation != nil {
		// The planner continuation carries the slice-start request context, while
		// recordFreeStateDecision may have imported newer CCB evidence into the
		// server-owned loop during this slice. Export that authoritative loop
		// before creating the durable child checkpoint; otherwise the next slice
		// restarts from the stale overlay and loses cross-slice observations.
		if loop, loopOK := s.freeStateLoops[conversationID]; loopOK {
			res.Continuation.Context = mergeContext(res.Continuation.Context, map[string]any{
				"free_state_reasoning_loop": freeStateLoopMap(loop),
			})
		}
		durable := durableContinuationFromResult(conversationID, res, time.Now().UTC())
		armedDurableID = durable.ContinuationID
		armRequiresUserInteraction = continuationRequiresUserInteraction(res)
		res.Continuation.ContinuationID = durable.ContinuationID
		durable.ProjectPath = s.activeWorkspacePath
		durable.ProjectUUID = s.activeWorkspaceUUID
		durable.ProjectSessionID = s.activeWorkspaceSessionID
		// Persist the canonical semantic contract and snapshot alongside the
		// continuation. This makes a request-boundary or restart recover the
		// same Task interpretation instead of reconstructing it from prompt text.
		s.bindDurableTaskSemanticState(&durable)
		if continuationWaitingForInteraction(res) {
			durable.PendingInteraction = firstNonEmptyMap(pendingInteractionFromResult(res), map[string]any{
				"status":      string(res.Status),
				"stop_reason": res.StopReason,
				"limit_type":  res.LimitType,
			})
			// FIX-F2-SURFACE-REPLY: the park's user-visible reply (the clarify
			// question) must survive on the pending payload — the executed
			// interaction_requests extraction above has no path for the
			// deterministic clarify parks, and the ⑤ R1 durable record carried
			// only status/stop_reason/limit_type, leaving the runtime status
			// surface with no question to render or fall back to.
			if strings.TrimSpace(firstStringFromMap(durable.PendingInteraction, "reply")) == "" {
				if parkReply := strings.TrimSpace(firstNonEmpty(res.ClarificationQuestion, res.Reply)); parkReply != "" {
					durable.PendingInteraction["reply"] = parkReply
				}
			}
			// The durable human-judgment boundary is answered out-of-band by
			// the guarded audition judgment POST, never by a chat interaction:
			// once the round is durably parked there, the driving
			// continuation's work is complete. Parking it at
			// waiting_interaction instead both stalls the scheduler behind an
			// unanswerable in-chat boundary and leaves a non-terminal
			// continuation behind the parked loop (2026-08-29 S3c smoke: the
			// frozen probe's restart-idempotency check failed on exactly that
			// leftover).
			if loop, loopOK := s.freeStateLoops[conversationID]; loopOK && freeStateJudgmentBoundary(loop) &&
				res.FreeStateDecision != nil &&
				strings.EqualFold(strings.TrimSpace(res.FreeStateDecision.ExperimentRoundDecision), string(experiment.DecisionUserJudgment)) {
				durable.Status = ContinuationCompleted
				durable.LeaseOwner = ""
				durable.LeaseExpiresAt = time.Time{}
				durable.PendingInteraction = mergeContext(cloneContext(durable.PendingInteraction), map[string]any{
					"status": "completed_at_human_judgment_boundary",
				})
			}
		}
		if previous, exists := s.durableContinuations[durable.ContinuationID]; exists {
			// Re-recording the same checkpoint is idempotent. A checkpoint has
			// one lifecycle; duplicate delivery must never reopen completed work.
			durable.CreatedAt = previous.CreatedAt
			durable.Status = previous.Status
			durable.Attempt = previous.Attempt
			durable.LeaseOwner = previous.LeaseOwner
			durable.LeaseExpiresAt = previous.LeaseExpiresAt
			durable.LastError = previous.LastError
		}
		if durable.Status == ContinuationCompleted || durable.Status == ContinuationCancelled || durable.Status == ContinuationFailed {
			delete(s.goalContinuations, res.GoalID)
		} else {
			s.goalContinuations[res.GoalID] = durable.Continuation
		}
		s.durableContinuations[durable.ContinuationID] = cloneDurableContinuation(durable)
		if parentID := strings.TrimSpace(res.ResumedFromID); parentID != "" && parentID != durable.ContinuationID {
			if parent, exists := s.durableContinuations[parentID]; exists && parent.GoalID == durable.GoalID && parent.RunID == durable.RunID &&
				(parent.Status == ContinuationPending || parent.Status == ContinuationClaimed || parent.Status == ContinuationRunning || parent.Status == ContinuationWaitingInteraction) {
				parent.Status = ContinuationCompleted
				parent.LeaseOwner = ""
				parent.LeaseExpiresAt = time.Time{}
				parent.UpdatedAt = durable.UpdatedAt
				s.durableContinuations[parentID] = cloneDurableContinuation(parent)
			}
		}
		if durable.Status == ContinuationPending && strings.TrimSpace(conversationID) != "" {
			if loop, exists := s.freeStateLoops[conversationID]; exists && freeStateLoopActive(loop) {
				if loop.ContinuationBudget <= 0 {
					loop.ContinuationBudget = loop.MaxCycles
					if loop.ContinuationBudget <= 0 {
						loop.ContinuationBudget = freeStateDefaultMaxCycles
					}
				}
				// The mandatory post-Apply observation slice must also survive
				// budget pressure on the scheduler enqueue path. The reserve
				// previously fired only from the interaction respond bridge, so a
				// scheduler-driven post-apply chain could exhaust the budget
				// before the observation slice was ever scheduled (2026-08-28
				// 09:30 smoke: three enqueues 5->7 against budget 6, no reserve,
				// blocked with requires_post_action_observation still true).
				reservePostActionObservationSlice(&loop)
				loop.ContinuationUsed++
				// BOUNDARY-1 §1.1: the durable checkpoint accounting is the
				// authoritative continuation counter. Lock the terminal turn
				// while at least one checkpoint remains, so the just-enqueued
				// (or the next) slice is terminal-only and ordinary observation
				// turns can no longer consume the reservation.
				newlyTerminalLocked := s.evaluateFreeStateTerminalTurnTrigger(&loop)
				// Allow exactly continuation_budget resumes: the n-th enqueue
				// with used == budget is still legal, the (n+1)-th is not.
				if loop.ContinuationUsed > loop.ContinuationBudget &&
					(newlyTerminalLocked || !loop.TerminalTurnLocked) && freeStateTerminalTurnGuarded(loop) {
					// BOUNDARY-1 总则 1: the exhaustion settle is the fallback
					// that runs only after the terminal turn failed. Grant the
					// one-per-loop terminal checkpoint floor when the lock is
					// brand new (or the loop is guard-eligible but unlocked);
					// an earlier lock whose reservation already burned settles
					// honestly. Same floor mechanism as
					// reserveD1PostApplySlices, scheduling only.
					loop.ContinuationBudget = loop.ContinuationUsed
					lockFreeStateTerminalTurn(&loop, FreeStateTerminalReasonLastCheckpoint)
				}
				terminalLocked := loop.TerminalTurnLocked
				if loop.ContinuationUsed > loop.ContinuationBudget {
					// waiting_continue is an internally bounded state (ADR §10):
					// once the cross-slice budget is spent the loop must stop
					// rescheduling itself and settle with a queryable cause.
					now := time.Now().UTC()
					loop.Status = "blocked"
					loop.LastError = fmt.Sprintf("free-state reasoning exhausted its %d-continuation budget", loop.ContinuationBudget)
					loop.LatestDecision = &agentloop.FreeStateDecision{
						SchemaVersion:  agentloop.FreeStateDecisionSchema,
						Status:         agentloop.FreeStateBlocked,
						EvidenceStatus: "insufficient",
						Summary:        "The free-state reasoning loop exhausted its bounded continuation budget; the evidence gathered so far is preserved but no further automatic continuation was started.",
						StopReason:     freeStateContinuationBudgetExhaustedReason,
						Limitations:    []string{loop.LastError},
					}
					loop.UpdatedAt = now
					s.freeStateLoops[conversationID] = loop
					durable.Status = ContinuationCompleted
					durable.LeaseOwner = ""
					durable.LeaseExpiresAt = time.Time{}
					durable.UpdatedAt = now
					autoContinuationBudgetExhausted = true
					// The legacy arm above (s.goalContinuations[res.GoalID] =
					// durable.Continuation) means "the next automatic slice is
					// armed". After this settle that meaning is gone: the loop is
					// blocked and every record for the goal is terminal, so no
					// next slice will ever be scheduled or answered. Leaving the
					// entry armed kept goalHasLiveContinuationOwner counting the
					// completed checkpoint as a live owner, which silenced the
					// chain-end delivery gate's D1-STALL-1 receipt and the turn
					// projection behind the same predicate (2026-10-20 real
					// stack: [f6.gate] chainEnded=false over a fully completed
					// record set). The resumable goal stays waiting_continue;
					// that admission (shouldResumeGoalFromStatus) reads the goal
					// status, not this map.
					delete(s.goalContinuations, durable.GoalID)
					// Includes the just-stored copy of this item: the map write
					// above already captured its pending status.
					for continuationID, other := range s.durableContinuations {
						if other.GoalID != durable.GoalID ||
							(other.Status != ContinuationPending && other.Status != ContinuationClaimed && other.Status != ContinuationRunning) {
							continue
						}
						other.Status = ContinuationCompleted
						other.LeaseOwner = ""
						other.LeaseExpiresAt = time.Time{}
						other.UpdatedAt = now
						s.durableContinuations[continuationID] = cloneDurableContinuation(other)
					}
				} else {
					s.freeStateLoops[conversationID] = loop
					if terminalLocked {
						// The continuation context and the durable record were
						// captured before the accounting above locked the loop;
						// the terminal-only slice must read the locked copy.
						durable.Continuation.Context = mergeContext(durable.Continuation.Context, map[string]any{
							"free_state_reasoning_loop": freeStateLoopMap(loop),
						})
						s.durableContinuations[durable.ContinuationID] = cloneDurableContinuation(durable)
					}
				}
			}
		}
		autoContinuation = durable.Status == ContinuationPending
	} else {
		// D1-AUDITION-GAP-1: a turn that reports completed while the admitted
		// experiment round still owes its governed outcome (post-action
		// evaluation and/or judgment settlement) must not terminate the goal.
		// agentloop's Runner.complete finalizes unconditionally and has no D1
		// debt check (2026-09-13 22:58 real stack, goal_c7ecb4fb: the apply
		// turn completed at 22:58:36.9 with the round still needs_experiment —
		// the settle slice then found d1_post_action_evaluation_required owed
		// with no goal left to resume, the round stranded, and no A/B card ever
		// mounted). waiting_continue keeps shouldResumeGoalFromStatus' bare
		// "继续" entry alive, the delivery gate's D1-STALL-1 branch carries the
		// explicit owed-evaluation receipt, and the durable set keeps its live
		// forms instead of being terminalized underneath a resumable goal.
		// The owed predicate is read from the raw loop map (this whole block
		// runs under s.mu; freeStateLoopOwesExperimentOutcomeFor would take the
		// same mutex and deadlock) with the same goal-identity discipline the
		// helper applies.
		owedOutcome := false
		owedLoop := freeStateReasoningLoop{}
		if loopRow, loopExists := s.freeStateLoops[conversationID]; loopExists &&
			(strings.TrimSpace(res.GoalID) == "" || loopRow.GoalID == res.GoalID) {
			owedOutcome = freeStateLoopOwesExperimentOutcome(loopRow)
			owedLoop = loopRow
		}
		if res.Status == agentruntime.StatusCompleted && owedOutcome {
			completedOverOwedOutcome = true
			// TRAJ-AUTO-SETTLE-2: the SETTLE-1 floor fixed budget starvation,
			// not checkpoint starvation. The 2026-09-14 real stack (twice:
			// webui_mu228fc5 / webui_mu23pryg) closed the apply turn as
			// status=completed stop=done continuation=false — the last slice
			// arms nothing, so the floor had no record to spend its budget on
			// and the settlement tail (evaluation -> judgment boundary) only
			// ran if the user typed "继续". For the machine-owed subset of this
			// same boundary, synthesize the settle checkpoint here so the
			// scheduler can close the tail on its own; the judgment park is
			// refused inside (the user's ears own that wait).
			if settle := s.armOwedSettlementCheckpointLocked(conversationID, res, owedLoop); settle != nil {
				armedDurableID = settle.ContinuationID
				armedDurableStatus = string(settle.Status)
				autoContinuation = true
			}
		} else {
			delete(s.goalContinuations, res.GoalID)
			terminalStatus := ContinuationCompleted
			switch res.Status {
			case agentruntime.StatusCancelled, agentruntime.StatusStopped:
				terminalStatus = ContinuationCancelled
			case agentruntime.StatusFailed:
				terminalStatus = ContinuationFailed
			}
			now := time.Now().UTC()
			for continuationID, durable := range s.durableContinuations {
				if durable.GoalID != res.GoalID || durable.Status == ContinuationCompleted || durable.Status == ContinuationCancelled || durable.Status == ContinuationFailed {
					continue
				}
				before := cloneDurableContinuation(durable)
				durable.Status = terminalStatus
				durable.LeaseOwner = ""
				durable.LeaseExpiresAt = time.Time{}
				durable.UpdatedAt = now
				if terminalStatus == ContinuationFailed {
					durable.LastError = firstNonEmpty(res.Error, res.FailureReason)
				}
				after := cloneDurableContinuation(durable)
				s.durableContinuations[continuationID] = after
				goalTerminalTransitions = append(goalTerminalTransitions, continuationTerminalTransition{before: before, after: after})
			}
		}
	}
	if armedDurableID != "" {
		// Final lifecycle form, after every guard above (judgment-boundary
		// completion, duplicate-checkpoint inheritance, continuation-budget
		// stop) has had its say: this is the form the scheduler will judge.
		armedDurableStatus = string(s.durableContinuations[armedDurableID].Status)
	}
	s.mu.Unlock()
	s.logContinuationCancelTransitions("record_goal_result_terminal", goalTerminalTransitions)
	// D1-AUDITION-GAP-1 (outside s.mu; the flag was decided under the lock):
	// restore the goal to the resumable waiting_continue form instead of
	// letting the runner's unconditional complete() strand the owed round.
	if completedOverOwedOutcome && s.harness != nil {
		s.harness.SetGoalStatus(res.GoalID, agentruntime.StatusWaitingContinue, nil)
		if s.logger != nil {
			s.logger.Info("[continuation.owed] completed turn withheld conversation=%s goal=%s: the round still owes its governed experiment outcome; goal restored to waiting_continue",
				conversationID, res.GoalID)
		}
	}
	// Persist before waking the worker. This is the ordering that makes a
	// request boundary harmless: a crash after this point leaves recoverable
	// pending work in the project runtime snapshot.
	persistErr := s.persistContinuationState()
	if persistErr != nil {
		s.mu.Lock()
		for continuationID, item := range s.durableContinuations {
			if item.GoalID != res.GoalID || (item.Status != ContinuationPending && item.Status != ContinuationClaimed && item.Status != ContinuationRunning) {
				continue
			}
			item.Status = ContinuationFailed
			item.LeaseOwner = ""
			item.LeaseExpiresAt = time.Time{}
			item.LastError = persistErr.Error()
			item.UpdatedAt = time.Now().UTC()
			s.durableContinuations[continuationID] = cloneDurableContinuation(item)
		}
		delete(s.goalContinuations, res.GoalID)
		s.mu.Unlock()
		if s.harness != nil {
			s.harness.SetGoalStatus(res.GoalID, agentruntime.StatusFailed, persistErr)
		}
		autoContinuation = false
	}
	if autoContinuation {
		s.wakeContinuationScheduler()
	}
	if s.logger != nil {
		// One line per slice boundary: what the checkpoint life cycle became,
		// whether the scheduler was woken for it, and which of the guards above
		// decided that. A slice that ends waiting_continue without a scheduled
		// next slice is exactly the CONT-STALL-1 shape, and this line names
		// which guard produced it instead of leaving a silent gap.
		owesOutcome := false
		if res.Continuation != nil {
			owesOutcome = s.freeStateLoopOwesExperimentOutcomeFor(conversationID, res.GoalID)
		}
		// TRAJ-AUTO-SETTLE-2: a durable id on a continuation=false result is the
		// synthetic settle checkpoint; the flag keeps the line self-describing.
		settleCheckpoint := res.Continuation == nil && armedDurableID != ""
		s.logger.Info("[continuation.arm] conversation=%s goal=%s status=%s stop=%s limit=%s continuation=%t durable=%s lifecycle=%s scheduled=%t budget_stop=%t requires_user_interaction=%t owes_outcome=%t settle_checkpoint=%t",
			conversationID, res.GoalID, res.Status, res.StopReason, res.LimitType,
			res.Continuation != nil, armedDurableID, firstNonEmpty(armedDurableStatus, "none"),
			autoContinuation, autoContinuationBudgetExhausted, armRequiresUserInteraction, owesOutcome, settleCheckpoint)
	}
	if autoContinuationBudgetExhausted && s.harness != nil {
		if s.freeStateLoopOwesExperimentOutcomeFor(conversationID, res.GoalID) {
			// D1-STALL-1: the spent continuation budget stops the SCHEDULE, it
			// does not decide the experiment. A round still owing its governed
			// outcome must not be projected as completed work — "waiting_continue
			// plus an exhausted budget" is the budget-exhaustion state, not the
			// completion state, and the three-state distinction (finished /
			// waiting for the user / out of schedule) was collapsed into
			// completed here. The goal keeps the resumable waiting_continue form
			// (what shouldResumeGoalFromStatus admits, i.e. the entry a bare
			// "继续" re-enters the chain from) and the chain-end delivery gate
			// carries the explicit human-language receipt; this function cannot
			// rewrite the reply itself (res is already a value copy by the time
			// the budget stop is known), so the delivery gate stays the single
			// user-facing authority.
			s.harness.SetGoalStatus(res.GoalID, agentruntime.StatusWaitingContinue, nil)
		} else {
			// The budget stop must be visible through the runtime interface:
			// the goal settles instead of staying waiting_continue forever.
			s.harness.SetGoalStatus(res.GoalID, agentruntime.StatusCompleted, nil)
		}
	}
	// M3-CHAT-HOST-CARRY-FIX-1 面三 T1b: the chain-end terminal delivery. When
	// a scheduler-claimed slice settles without arming a next checkpoint, its
	// ChatResponse has no delivery channel of its own: the writegate1 rounds'
	// terminal outcomes landed only in goal state/history while the bare
	// "继续" swallow kept answering "already queued" (forensics report §3.1).
	// Guard, in order:
	//   - schedulerDrivenSlice: only a scheduler-claimed slice lacks a delivery
	//     channel; an HTTP turn's caller renders its own response;
	//   - res.Continuation == nil: the chain stops here (a checkpointed slice
	//     hands delivery to its successor);
	//   - not waiting_continue and not an interaction boundary: those forms
	//     keep the chain alive (or park it) through their own answerable
	//     delivery faces (waiting park via the chain-end gate, interaction via
	//     the pending-interaction surface);
	//   - a durable loop decision face must exist — the summary names the
	//     settlement kind the loop actually recorded.
	// The delivery reuses the existing scheduler_chain terminal event (no new
	// protocol, no new UX face); its webui synthesis is goal-keyed, so a goal
	// whose chain-end gate also delivers renders one terminal bubble, not two.
	if schedulerDrivenSlice && res.Continuation == nil && conversationID != "" &&
		res.Status != agentruntime.StatusWaitingContinue &&
		res.Status != agentruntime.StatusWaitingConfirmation &&
		res.Status != agentruntime.StatusWaitingClarification && !res.NeedsClarification {
		if loop, loopOK := s.freeStateLoop(conversationID); loopOK &&
			(strings.TrimSpace(loop.GoalID) == "" || loop.GoalID == res.GoalID) {
			if summary := freeStateTerminalSummaryReply(loop); summary != "" {
				terminalResp := ChatResponse{
					ConversationID: conversationID,
					GoalID:         res.GoalID, RunID: res.RunID, TaskID: res.TaskID,
					GoalStatus: string(res.Status), StopReason: res.StopReason,
					Reply: summary,
				}
				s.emitSchedulerChainResultEvent(conversationID, terminalResp, nil)
				if s.logger != nil {
					s.logger.Info("[chain.terminal-summary] delivered conversation=%s goal=%s decision=%s status=%s",
						conversationID, res.GoalID, strings.TrimSpace(loop.LatestDecision.Status), res.Status)
				}
			}
		}
	}
	for _, pendingEvent := range pendingEvents {
		s.emitAgentEvent(conversationID, pendingEvent)
	}
	return persistErr
}

// settleCheckpointMarker rides the synthetic settle checkpoint's continuation
// context (TRAJ-AUTO-SETTLE-2). A durable record whose continuation carries it
// — in ANY status — is the once-per-goal latch: terminal records never reopen,
// so the marker cannot be un-armed, and a consumed settle checkpoint still
// refuses re-arming (the anti-self-perpetuation bound).
const settleCheckpointMarker = "d1_settle_checkpoint"

// goalHasSettleCheckpointLocked reports whether this goal already received its
// synthetic settle checkpoint. Caller holds s.mu.
func (s *Server) goalHasSettleCheckpointLocked(goalID string) bool {
	for _, item := range s.durableContinuations {
		if item.GoalID == goalID && contextBool(item.Continuation.Context, settleCheckpointMarker) {
			return true
		}
	}
	return false
}

// armOwedSettlementCheckpointLocked synthesizes the durable "settle checkpoint"
// for a round that still owes its machine settlement tail while the ordinary
// chain cannot carry it anymore (TRAJ-AUTO-SETTLE-2). TRAJ-AUTO-SETTLE-1
// granted the tail a phase-scoped budget floor at the applied boundary, but
// the floor is scheduling headroom only — it is spent through durable
// checkpoints, and the real stacks (2026-09-14 twice, 2026-09-15 once) never
// produced one: the last slice either completed without arming a runner
// continuation, or the runner finalized the goal during the turn's LLM phase
// before the intervention receipt booked in the respond phase. This is the
// missing record: a pending checkpoint in the same shape the arm path produces
// (original intent as driving text, loop snapshot context, internal-resume
// marker), claimable by the ordinary scheduler.
//
// Guards, in order (all fail-closed to nil — no checkpoint, existing honest
// fallbacks keep their jurisdiction):
//   - the loop must be active and not yet latched: a durable carrying the
//     settle marker (any status) is the once-per-goal bound. A settle slice
//     that itself closes still owing (e.g. an evaluation without a conclusion)
//     must stop at a queryable cause — waiting_continue plus the chain-end
//     delivery gate's owed receipt — never re-arm;
//   - a judgment park never arms (freeStateLoopOwesAutoSettlement subtracts
//     it): the guarded audition judgment POST is the only thing that may
//     settle that wait;
//   - a goal that already owns a live automatic slice needs no bridge, and a
//     duplicate delivery of the same slice result is refused by the
//     deterministic checkpoint id;
//   - the SETTLE-1 floor is granted idempotently, then the checkpoint must
//     fit inside it (used+1 <= budget). Past the budget edge the existing
//     budget stop and owed receipt stay the honest answer — the latch is not
//     burned on refusal.
//
// Caller holds s.mu; the loop row is a map copy, mutated here and stored back.
func (s *Server) armOwedSettlementCheckpointLocked(conversationID string, res agentloop.Result, loop freeStateReasoningLoop) *DurableContinuation {
	if s == nil || !freeStateLoopActive(loop) || s.goalHasSettleCheckpointLocked(res.GoalID) {
		return nil
	}
	if !freeStateLoopOwesAutoSettlement(loop) {
		return nil
	}
	if occupant, occupied := s.goalContinuations[res.GoalID]; occupied {
		durable, hasDurable := s.durableContinuations[continuationIDForContinuation(occupant)]
		if !hasDurable {
			// A bare slot occupant is an armed internal resume (the recalibration
			// driver or the adoption arm) — a live automatic slice that needs no
			// bridge.
			return nil
		}
		if continuationRunnableStatus(durable.Status) {
			return nil
		}
		if !continuationOccupantDrivable(occupant, &durable) {
			// Unanswerable shell (legacy_waiting_continue) or terminal residue:
			// cancel the record per the recalibration-arm recipe — a later disk
			// reload would otherwise refill the slot from the latest-by-goal
			// restore and re-poison the goal's drive path.
			durable.Status = ContinuationCancelled
			durable.LeaseOwner = ""
			durable.LeaseExpiresAt = time.Time{}
			durable.UpdatedAt = time.Now().UTC()
			durable.PendingInteraction = mergeContext(cloneContext(durable.PendingInteraction), map[string]any{
				"status": "displaced_by_settle_arm",
			})
			s.durableContinuations[durable.ContinuationID] = cloneDurableContinuation(durable)
		}
		// An answerable park survives displaced: completePendingInteractionContinuation
		// retires it by interaction_id (never by slot ownership), so the user's
		// answer keeps working while the settle slice runs on its own checkpoint.
		// The slot write below then makes the settle checkpoint the goal's live
		// arm, matching what the latest-by-goal restore would refill anyway.
	}
	for _, item := range s.durableContinuations {
		if item.GoalID == res.GoalID && continuationRunnableStatus(item.Status) {
			return nil
		}
	}
	continuationID := continuationIDForResult(res)
	if _, exists := s.durableContinuations[continuationID]; exists {
		return nil
	}
	reserveD1PostApplySlices(&loop)
	if loop.ContinuationUsed+1 > loop.ContinuationBudget {
		return nil
	}
	now := time.Now().UTC()
	originalIntent := firstNonEmpty(res.OriginalIntent, loop.OriginalIntent)
	goalID := firstNonEmpty(res.GoalID, loop.GoalID)
	runID := firstNonEmpty(res.RunID, loop.RunID)
	// The restore pass (normalizeRestoredDurableContinuation) quarantines any
	// runnable record with an empty slice identity ("durable task/run/slice
	// identity is incomplete") into an unanswerable recovery park. The applied
	// boundary has no runner slice to cite, so derive a stable one from the
	// round whose settlement this checkpoint owes.
	settleSliceID := firstNonEmpty(res.SliceID, "d1-settle-"+strings.TrimSpace(loop.CurrentRoundID), "d1-settle")
	settleTurnID := firstNonEmpty(res.TurnID, settleSliceID)
	settleContinuation := agentloop.Continuation{
		ContinuationID: continuationID,
		GoalID:         goalID,
		RunID:          runID,
		TaskID:         res.TaskID,
		SliceID:        settleSliceID,
		TurnID:         settleTurnID,
		OriginalIntent: originalIntent,
		UserText:       loop.OriginalIntent,
		Summary:        "d1 owed-settlement tail",
		Context: map[string]any{
			"free_state_internal_resume":       true,
			"free_state_reasoning_loop":        freeStateLoopMap(loop),
			"requires_post_action_observation": loop.RequiresPostActionObservation,
			settleCheckpointMarker:             true,
		},
	}
	durable := DurableContinuation{
		SchemaVersion:    continuationRuntimeSchema,
		ContinuationID:   continuationID,
		TaskID:           firstNonEmpty(res.TaskID, settleContinuation.TaskID),
		GoalID:           goalID,
		ConversationID:   conversationID,
		RunID:            runID,
		CurrentSliceID:   settleSliceID,
		CurrentTurnID:    settleTurnID,
		OriginalIntent:   originalIntent,
		Continuation:     settleContinuation,
		ProjectPath:      s.activeWorkspacePath,
		ProjectUUID:      s.activeWorkspaceUUID,
		ProjectSessionID: s.activeWorkspaceSessionID,
		Status:           ContinuationPending,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	s.bindDurableTaskSemanticState(&durable)
	loop.ContinuationUsed++
	loop.UpdatedAt = now
	s.freeStateLoops[conversationID] = loop
	s.durableContinuations[continuationID] = cloneDurableContinuation(durable)
	s.goalContinuations[goalID] = settleContinuation
	return &durable
}

// armOwedSettlementCheckpointAtAppliedBoundary is the applied-boundary entry
// for the settle checkpoint (TRAJ-AUTO-SETTLE-2). The completed-over-owed
// boundary in recordGoalResult covers the shape where the round already owes
// when the goal result fires; the 2026-09-14/15 real stacks (twice each)
// showed the other interleaving: the runner finalizes the goal during the
// turn's LLM phase (status=completed stop=done, round not yet owing — the
// intervention receipt is still in flight), the improvement-proposal route
// then books the applied intervention in the same turn's respond phase, and
// no further goal result ever fires — the round owes its settlement tail with
// the chain already dead. That debt becomes true here, at the applied
// boundary, so the checkpoint is armed here for exactly that shape:
//
//   - the goal must already sit in a form the settle slice can legally resume:
//     either the runner's completed form (the ordinary chain cannot carry the
//     tail anymore; restored to waiting_continue below) or a parked resumable
//     form (waiting_continue/waiting_confirmation/waiting_clarification). The
//     parked shape is the 2026-10-02 Mac round_1 stall (d1_550a_20261002_182113):
//     a generic mix-tick answerable park landed at 10:26:09.7, the orchestration
//     turn applied the intervention at 10:26:12 over the parked goal, and no
//     goal result ever fires for a parked goal — so this applied boundary and
//     the completed-over-owed boundary in recordGoalResult were both
//     unreachable, the settle tail (materiality/target_response -> judgment
//     boundary) starved for the whole window, and the scheduler correctly held
//     the answerable park forever ("answerable park holds the chain"). Leaving
//     the parked shape to the turn boundary only works when something resumes
//     the park; a generic suggestion the user simply ignores is exactly the
//     shape where nothing ever does. A live running goal is still refused —
//     the turn carries its own tail;
//   - a completed goal is not resumable (shouldResumeGoalFromStatus), so the
//     same correction D1-AUDITION-GAP-1 applies at its boundary — restore
//     waiting_continue — happens here BEFORE the A/B mount can park the goal,
//     keeping the scheduler's settle slice a legal resume. A parked goal keeps
//     its own park surface: rewriting waiting_confirmation to waiting_continue
//     would degrade the pending interaction's user-visible status for no
//     scheduling gain (it is already a legal resume form).
//
// Exactly-once across both entry points is guaranteed by the settle-marker
// durable latch and the live-owner guards inside the core.
func (s *Server) armOwedSettlementCheckpointAtAppliedBoundary(loop freeStateReasoningLoop) {
	if s == nil || s.harness == nil || strings.TrimSpace(loop.GoalID) == "" {
		return
	}
	goal := s.harness.RuntimeStatus(loop.GoalID)
	if goal.Status != agentruntime.StatusCompleted && !shouldResumeGoalFromStatus(goal.Status) {
		return
	}
	s.mu.Lock()
	stored, exists := s.freeStateLoops[loop.ConversationID]
	if !exists || !freeStateLoopActive(stored) || s.goalHasSettleCheckpointLocked(stored.GoalID) || !freeStateLoopOwesAutoSettlement(stored) {
		s.mu.Unlock()
		return
	}
	settle := s.armOwedSettlementCheckpointLocked(loop.ConversationID, agentloop.Result{
		GoalID:         stored.GoalID,
		RunID:          stored.RunID,
		OriginalIntent: stored.OriginalIntent,
	}, stored)
	s.mu.Unlock()
	if settle == nil {
		return
	}
	// The D1-AUDITION-GAP-1 correction, at the boundary where the debt became
	// true: the apply landed over a goal the runner had already completed, and
	// a completed goal cannot be resumed by the scheduler's settle slice.
	// Parked-resumable goals keep their park surface untouched.
	if goal.Status == agentruntime.StatusCompleted {
		s.harness.SetGoalStatus(settle.GoalID, agentruntime.StatusWaitingContinue, nil)
	}
	if err := s.persistContinuationState(); err != nil && s.logger != nil {
		s.logger.Warn("[continuation.settle] applied-boundary arm failed to persist: err=%v", err)
	}
	if s.logger != nil {
		used, budget := 0, 0
		if after, ok := s.freeStateLoop(loop.ConversationID); ok {
			used, budget = after.ContinuationUsed, after.ContinuationBudget
		}
		s.logger.Info("[continuation.settle] armed at the applied boundary conversation=%s goal=%s durable=%s used=%d budget=%d",
			loop.ConversationID, settle.GoalID, settle.ContinuationID, used, budget)
	}
	s.wakeContinuationScheduler()
}

func (s *Server) agentLoopExecutionMemoryForConversation(conversationID string) agentloop.ExecutionMemory {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return agentloop.ExecutionMemory{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneAgentLoopExecutionMemory(s.conversationMemory[conversationID])
}

func cloneAgentLoopExecutionMemory(in agentloop.ExecutionMemory) agentloop.ExecutionMemory {
	out := in
	if in.PendingStaticBalancePlan != nil {
		plan := *in.PendingStaticBalancePlan
		plan.Actions = append([]agentloop.PendingStaticBalanceAction(nil), in.PendingStaticBalancePlan.Actions...)
		plan.Assumptions = append([]string(nil), in.PendingStaticBalancePlan.Assumptions...)
		plan.Limitations = append([]string(nil), in.PendingStaticBalancePlan.Limitations...)
		plan.EvidenceRefs = append([]string(nil), in.PendingStaticBalancePlan.EvidenceRefs...)
		plan.FunctionSummary = append([]staticbalance.FunctionSummary(nil), in.PendingStaticBalancePlan.FunctionSummary...)
		out.PendingStaticBalancePlan = &plan
	}
	if in.PendingPanLayoutPlan != nil {
		plan := *in.PendingPanLayoutPlan
		plan.Actions = append([]agentloop.PendingPanLayoutAction(nil), in.PendingPanLayoutPlan.Actions...)
		plan.Assumptions = append([]string(nil), in.PendingPanLayoutPlan.Assumptions...)
		plan.Limitations = append([]string(nil), in.PendingPanLayoutPlan.Limitations...)
		plan.EvidenceRefs = append([]string(nil), in.PendingPanLayoutPlan.EvidenceRefs...)
		plan.GroupSummary = append([]panlayout.GroupSummary(nil), in.PendingPanLayoutPlan.GroupSummary...)
		out.PendingPanLayoutPlan = &plan
	}
	out.PendingTrackOrganization = cloneContext(in.PendingTrackOrganization)
	if len(in.Bindings) > 0 {
		out.Bindings = append([]agentloop.ExecutionBinding(nil), in.Bindings...)
	}
	return out
}

func hasAgentLoopExecutionMemory(memory agentloop.ExecutionMemory) bool {
	return strings.TrimSpace(memory.LastCreatedTrackID) != "" ||
		strings.TrimSpace(memory.LastCreatedTrackName) != "" ||
		strings.TrimSpace(memory.LastCreatedFolderTrackID) != "" ||
		strings.TrimSpace(memory.LastCreatedFolderTrackName) != "" ||
		strings.TrimSpace(memory.LastCreatedClipID) != "" ||
		strings.TrimSpace(memory.LastCreatedClipName) != "" ||
		strings.TrimSpace(memory.LastLoadedPluginID) != "" ||
		strings.TrimSpace(memory.LastLoadedPluginName) != "" ||
		strings.TrimSpace(memory.LastMixTickID) != "" ||
		strings.TrimSpace(memory.ActiveWorkTargetTrackID) != "" ||
		strings.TrimSpace(memory.ActiveWorkTargetFolderTrackID) != "" ||
		strings.TrimSpace(memory.ActiveWorkTargetClipID) != "" ||
		strings.TrimSpace(memory.ActiveWorkTargetPluginID) != "" ||
		memory.PendingMixTickCandidate != nil ||
		memory.PendingStaticBalancePlan != nil ||
		memory.PendingPanLayoutPlan != nil ||
		memory.PendingMixTreatment != nil ||
		len(memory.PendingTrackOrganization) > 0 ||
		strings.TrimSpace(memory.MixDiagnosisContextID) != "" ||
		len(memory.MixDiagnosisContext) > 0 ||
		len(memory.Bindings) > 0
}

func (s *Server) clearGoalContinuation(goalID string) {
	if s == nil || strings.TrimSpace(goalID) == "" {
		return
	}
	s.mu.Lock()
	goalID = strings.TrimSpace(goalID)
	delete(s.goalContinuations, goalID)
	now := time.Now().UTC()
	cancelled := 0
	var cancelTransitions []continuationTerminalTransition
	for continuationID, item := range s.durableContinuations {
		if item.GoalID != goalID || item.Status == ContinuationCompleted || item.Status == ContinuationCancelled || item.Status == ContinuationFailed {
			continue
		}
		before := cloneDurableContinuation(item)
		item.Status = ContinuationCancelled
		item.LeaseOwner = ""
		item.LeaseExpiresAt = time.Time{}
		item.UpdatedAt = now
		after := cloneDurableContinuation(item)
		s.durableContinuations[continuationID] = after
		cancelTransitions = append(cancelTransitions, continuationTerminalTransition{before: before, after: after})
		cancelled++
	}
	s.mu.Unlock()
	// 598 CHAT-CONFIRM-CONTINUATION-1: this broad canceller is one of the
	// candidates behind 596's unexplained waiting-checkpoint cancellation (turn
	// stop / revised request / clear paths all land here). Name every
	// confirmation checkpoint it terminalizes; semantics untouched.
	s.logContinuationCancelTransitions("clear_goal_continuation", cancelTransitions)
	// PARK-STORM-1 (245 挂账勘察): this is the only durable-cancel writer that
	// left no trace at all — no goal-status write, no log line — which is why
	// the carryrun1 r2 "durable=cancelled beside goal=completed" accounting
	// contradiction had no candidate among the logged paths. Name the
	// cancellation (count) so the next occurrence is attributable in the
	// time-sequenced log; semantics untouched.
	if cancelled > 0 && s.logger != nil {
		s.logger.Info("[continuation.clear] cancelled non-terminal durable records goal=%s records=%d", goalID, cancelled)
	}
	s.persistCurrentProjectWorkspace()
}

func (s *Server) goalContinuationForConversation(conversationID string) (agentloop.Continuation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	goalID := strings.TrimSpace(s.conversationGoals[conversationID])
	if goalID != "" {
		if cont, ok := s.goalContinuations[goalID]; ok {
			return cont, true
		}
	}
	currentRunID := s.currentRunIDForConversationLocked(conversationID)
	var newest DurableContinuation
	found := false
	for _, item := range s.durableContinuations {
		if strings.TrimSpace(item.ConversationID) != strings.TrimSpace(conversationID) {
			continue
		}
		if continuationRecoveryValidationRequired(item) {
			continue
		}
		if item.Status != ContinuationPending && item.Status != ContinuationWaitingInteraction && item.Status != ContinuationClaimed && item.Status != ContinuationRunning {
			continue
		}
		if !durableContinuationInCurrentRun(item, currentRunID) {
			continue
		}
		if !found || item.UpdatedAt.After(newest.UpdatedAt) {
			newest, found = item, true
		}
	}
	if found {
		return cloneDurableContinuation(newest).Continuation, true
	}
	return agentloop.Continuation{}, false
}

// currentRunIDForConversationLocked resolves the run identity that owns the
// conversation's active goal right now — the harness goal's current RunID,
// with the free-state loop's RunID as fallback. The write side already fences
// completions by run (the S3h8 completion bridge matches conversation+goal+
// run+interaction_id); this gives the conversation-keyed reads the same
// tenure. Caller must hold s.mu.
func (s *Server) currentRunIDForConversationLocked(conversationID string) string {
	if goalID := strings.TrimSpace(s.conversationGoals[conversationID]); goalID != "" && s.harness != nil {
		if runID := strings.TrimSpace(s.harness.RuntimeStatus(goalID).RunID); runID != "" {
			return runID
		}
	}
	if loop, ok := s.freeStateLoops[conversationID]; ok {
		return strings.TrimSpace(loop.RunID)
	}
	return ""
}

// durableContinuationInCurrentRun fences conversation/goal-keyed scans to the
// current run: a non-terminal durable from an earlier run of the same
// conversation is residue of the previous task and must not answer the new
// run's nudges or resume in its place (2026-08-30 CLEAN1 F8/L2, "旧轮残留吞
// 新轮驱动"). Records without a run identity cannot be proven cross-run and
// stay visible; without an authoritative current run there is nothing to
// fence with, so the read keeps its historical shape.
func durableContinuationInCurrentRun(item DurableContinuation, currentRunID string) bool {
	if currentRunID == "" {
		return true
	}
	itemRun := strings.TrimSpace(item.RunID)
	return itemRun == "" || itemRun == currentRunID
}

func (s *Server) automaticContinuationForConversation(conversationID string) (DurableContinuation, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return DurableContinuation{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	currentRunID := s.currentRunIDForConversationLocked(conversationID)
	var newest DurableContinuation
	found := false
	for _, item := range s.durableContinuations {
		if item.ConversationID != conversationID ||
			(item.Status != ContinuationPending && item.Status != ContinuationClaimed && item.Status != ContinuationRunning) {
			continue
		}
		if !durableContinuationInCurrentRun(item, currentRunID) {
			continue
		}
		if !found || item.UpdatedAt.After(newest.UpdatedAt) {
			newest, found = item, true
		}
	}
	if !found {
		return DurableContinuation{}, false
	}
	return cloneDurableContinuation(newest), true
}

func (s *Server) interactionContinuationForConversation(conversationID string) (DurableContinuation, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return DurableContinuation{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	currentRunID := s.currentRunIDForConversationLocked(conversationID)
	var newest DurableContinuation
	found := false
	for _, item := range s.durableContinuations {
		if item.ConversationID != conversationID || item.Status != ContinuationWaitingInteraction {
			continue
		}
		// The read side of the lease: the write side displaces unanswerable
		// parks (continuationOccupantDrivable at the arm slot and the restore
		// migration), but a pre-C legacy shell can still be materialized by
		// the migration's compatibility branch after that. This gate decides
		// whether a bare "继续" is swallowed behind pending_interaction_
		// requires_response, so it must only ever surface a park a user can
		// actually answer — a non-drivable occupant falls through to the
		// honest continue path instead of capturing the nudge (2026-08-30
		// CLEAN1 F7/L1, the read-side replica of the S3h7 death chain).
		if !continuationOccupantDrivable(item.Continuation, &item) {
			continue
		}
		if !durableContinuationInCurrentRun(item, currentRunID) {
			continue
		}
		if !found || item.UpdatedAt.After(newest.UpdatedAt) {
			newest, found = item, true
		}
	}
	if !found {
		return DurableContinuation{}, false
	}
	return cloneDurableContinuation(newest), true
}

func (s *Server) goalContinuationForCurrentGoal(chatContext map[string]any) (agentloop.Continuation, bool) {
	goalID, _ := goalIDsFromContext(chatContext)
	goalID = strings.TrimSpace(goalID)
	if s == nil || goalID == "" {
		return agentloop.Continuation{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cont, ok := s.goalContinuations[goalID]; ok {
		return cont, true
	}
	currentRunID := ""
	if s.harness != nil {
		currentRunID = strings.TrimSpace(s.harness.RuntimeStatus(goalID).RunID)
	}
	var newest DurableContinuation
	found := false
	for _, item := range s.durableContinuations {
		if item.GoalID != goalID {
			continue
		}
		if continuationRecoveryValidationRequired(item) {
			continue
		}
		if item.Status != ContinuationPending && item.Status != ContinuationWaitingInteraction && item.Status != ContinuationClaimed && item.Status != ContinuationRunning {
			continue
		}
		if !durableContinuationInCurrentRun(item, currentRunID) {
			continue
		}
		if !found || item.UpdatedAt.After(newest.UpdatedAt) {
			newest, found = item, true
		}
	}
	if found {
		return cloneDurableContinuation(newest).Continuation, true
	}
	return agentloop.Continuation{}, false
}

func (s *Server) resumeContinuationForChat(conversationID string, chatContext map[string]any) (agentloop.Continuation, bool) {
	if continuationID := firstStringFromMap(chatContext, "durable_continuation_id"); continuationID != "" {
		s.mu.Lock()
		item, ok := s.durableContinuations[continuationID]
		s.mu.Unlock()
		if ok && item.ConversationID == conversationID &&
			(item.Status == ContinuationClaimed || item.Status == ContinuationRunning) {
			return cloneDurableContinuation(item).Continuation, true
		}
		return agentloop.Continuation{}, false
	}
	if cont, ok := s.goalContinuationForCurrentGoal(chatContext); ok {
		return cont, true
	}
	if cont, ok := s.goalContinuationForConversation(conversationID); ok {
		return cont, true
	}
	return agentloop.Continuation{}, false
}

func agentLoopContinuationUserText(cont agentloop.Continuation, current string) string {
	current = strings.TrimSpace(current)
	original := strings.TrimSpace(firstNonEmpty(cont.Summary, cont.UserText))
	if current == "" || original == "" || strings.EqualFold(current, original) {
		return firstNonEmpty(current, original)
	}
	return original + "\n\nUser clarification: " + current
}

func (s *Server) conversationGoalID(conversationID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.conversationGoals[conversationID])
}

func shouldResumeGoalFromStatus(status agentruntime.GoalStatus) bool {
	switch status {
	case agentruntime.StatusWaitingConfirmation, agentruntime.StatusWaitingClarification, agentruntime.StatusWaitingContinue:
		return true
	default:
		return false
	}
}

func toolNamesFromHarness(h *harness.Harness) []string {
	return toolNamesForAgentLoop(h, agentModeGoal)
}

type agentLoopToolContext struct {
	CatalogSummary string
	AllowedTools   []string
}

func (s *Server) agentLoopToolContext(mode, userText string, requestContext map[string]any) agentLoopToolContext {
	if s == nil || s.harness == nil {
		return agentLoopToolContext{AllowedTools: toolNamesForAgentLoop(nil, mode)}
	}
	if freeStateLoopActiveContext(requestContext) {
		// The model-owned reasoning loop chooses observation views and family;
		// typed plug-in tools are disclosed only by the governed post-family
		// materializer after an exact family/instance binding exists.
		observationTools := []string{"ccb.observation_catalog", "ccb.observation_request"}
		return agentLoopToolContext{
			CatalogSummary: s.harness.ModelCatalogSummaryForTools(observationTools),
			AllowedTools:   observationTools,
		}
	}
	capabilities := agentLoopCapabilityNames(userText, requestContext)
	if len(capabilities) == 0 {
		return agentLoopToolContext{
			// PCA-AUTONOMY-CATALOG-1: an explicit full-access turn appends the
			// fingerprint-verified promoted catalog so autonomous selection
			// stops guessing identifiers; every other turn stays byte-identical.
			CatalogSummary: appendFullAccessAdmittedCatalog(s.harness.ModelCatalogSummary(), requestContext),
			AllowedTools:   toolNamesForAgentLoop(s.harness, mode),
		}
	}
	allowed := toolNamesForAgentLoopCapabilities(s.harness, mode, capabilities)
	if len(allowed) == 0 {
		allowed = toolNamesForAgentLoop(s.harness, mode)
	}
	// LESSON-CHAT-WIRE-2 (540)：当前工程存在活跃乐局会话时，无论消息文本与
	// capability 集如何，Allowed tools 都含 lesson 族——在包求交之后追加的
	// 恒在集，按步相位给最小集（agentLoopLessonSessionTools）。取不到状态/
	// 无会话 ⇒ 零 lesson 行 = 本段零加法，工具面逐字节不变（fail-closed）。
	// CatalogSummary 由 ModelCatalogSummaryForCapabilityPacks 的 Shared
	// support tools 桶同步披露（与 509 同型）。
	if lessonTools := agentLoopLessonSessionTools(requestContext); len(lessonTools) > 0 {
		seen := map[string]bool{}
		for _, name := range allowed {
			seen[name] = true
		}
		for _, name := range lessonTools {
			seen[name] = true
		}
		allowed = sortedToolNameKeys(seen)
	}
	summary := s.harness.ModelCatalogSummaryForCapabilityPacks(capabilities, allowed)
	if strings.TrimSpace(summary) == "" {
		summary = s.harness.ModelCatalogSummary()
	}
	return agentLoopToolContext{CatalogSummary: appendFullAccessAdmittedCatalog(summary, requestContext), AllowedTools: allowed}
}

func toolNamesForAgentLoop(h *harness.Harness, mode string) []string {
	seen := map[string]bool{}
	if agentModeFromString(mode) != agentModePlan {
		seen["daw.invoke"] = true
	}
	if h == nil {
		return sortedToolNameKeys(seen)
	}
	for _, tool := range h.Tools() {
		name := strings.TrimSpace(tool.Name)
		// plugin.set_parameter (set_plugin_param) is the Tier 2 direct-control
		// Write path: after a live parameter surface is observed, the model
		// reads all_parameters + display_domain_candidate from explain_controls
		// and writes a normalized value directly. Excluding it here left the
		// model with prompt instructions for a tool it could not call.
		if name == "" || name == "plugin.instantiate" {
			continue
		}
		if agentModeFromString(mode) == agentModePlan && !isPlanReadOnlyTool(tool) {
			continue
		}
		seen[name] = true
	}
	return sortedToolNameKeys(seen)
}

func toolNamesForAgentLoopCapabilities(h *harness.Harness, mode string, capabilities []string) []string {
	full := toolNamesForAgentLoop(h, mode)
	if len(capabilities) == 0 {
		return full
	}
	available := map[string]bool{}
	for _, name := range full {
		available[name] = true
	}
	seen := map[string]bool{}
	allowRawInvoke := len(capabilities) == 1 && capabilities[0] == "workspace"
	if agentModeFromString(mode) != agentModePlan && available["daw.invoke"] && allowRawInvoke {
		seen["daw.invoke"] = true
	}
	projectAudioRequested := false
	for _, capability := range capabilities {
		if capability == "project_audio" {
			projectAudioRequested = true
			break
		}
	}
	add := func(names ...string) {
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name != "" && available[name] {
				seen[name] = true
			}
		}
	}
	add(agentLoopBaseTools()...)
	for _, capability := range capabilities {
		switch capability {
		case "static_mix_pan_layout":
			add(agentLoopStaticMixPanLayoutTools()...)
		case "static_mix_static_balance":
			add(agentLoopStaticMixStaticBalanceTools()...)
		case "static_mix_gain_staging":
			add(agentLoopStaticMixGainStagingTools()...)
		case "track":
			add(agentLoopTrackTools()...)
		case "midi":
			add(agentLoopTrackTools()...)
			add(agentLoopMidiTools()...)
		case "clip":
			if !projectAudioRequested {
				add(agentLoopTrackTools()...)
				add(agentLoopClipTools()...)
			}
		case "plugin":
			add(agentLoopTrackTools()...)
			add(agentLoopPluginTools()...)
		case "mix":
			add(agentLoopMixTools()...)
		case "transport":
			add(agentLoopTransportTools()...)
		case "version":
			add(agentLoopVersionTools()...)
		case "artifact":
			add(agentLoopArtifactTools()...)
			add(agentLoopClipTools()...)
		case "media":
			add(agentLoopMediaTools()...)
			if !projectAudioRequested {
				add(agentLoopClipTools()...)
			}
		case "project_audio":
			add(agentLoopProjectAudioTools()...)
		case "project_marker":
			add(agentLoopProjectMarkerTools()...)
		case "workspace":
			add(agentLoopWorkspaceTools()...)
		case "generation":
			// GEN-CHAT-ROUTING-1：生成域披露允许列表（276 第四处注册面同型扩表）。
			add(agentLoopGenerationTools()...)
		case "instrument_preset":
			// SRC-PRESET-CHAT-WIRE-1 (461)：音色预设面披露允许列表（第四处
			// 注册面同型——缺行即对模型遮蔽该工具，chat 驱动路径不可达）。
			add(agentLoopPresetTools()...)
		case "composition":
			// CHAT-COMPLAN-VISIBILITY-1 (509)：作曲计划/谱面草稿披露允许列表
			// （第四处注册面同型——缺行即对模型遮蔽该工具，chat 驱动路径
			// 不可达；501 B 腿两轮 no_candidate 实锤）。
			add(agentLoopCompositionTools()...)
		}
	}
	if len(seen) == 0 || (len(seen) == 1 && seen["daw.invoke"]) {
		return full
	}
	return sortedToolNameKeys(seen)
}

func agentLoopCapabilityNames(userText string, requestContext map[string]any) []string {
	text := strings.ToLower(strings.TrimSpace(userText))
	projectAudioImportRequested := agentLoopProjectAudioImportIntent(text, requestContext)
	trackOrganizationRequested := !projectAudioImportRequested && agentLoopTrackOrganizationIntent(text)
	route := agentLoopClassifyCapabilityRoute(userText, requestContext)
	seen := map[string]bool{}
	add := func(name string) {
		if strings.TrimSpace(name) != "" {
			seen[name] = true
		}
	}
	// Once the open semantic processor loop is active, CCB observation is part
	// of the runtime protocol regardless of which lexical capability pack the
	// original request happens to match (for example, Chinese "drums" can also
	// look like a MIDI request).
	if freeStateLoopActiveContext(requestContext) {
		add("mix")
	}
	if route.clipFadeGain {
		add("clip")
	}
	panLayoutRequested := agentLoopStaticMixPanLayoutIntent(text)
	staticBalanceRequested := agentLoopStaticMixStaticBalanceIntent(text)
	if panLayoutRequested {
		add("static_mix_pan_layout")
	} else if staticBalanceRequested {
		add("static_mix_static_balance")
	} else if agentLoopStaticMixGainStagingIntent(text) {
		add("static_mix_gain_staging")
	}
	if !projectAudioImportRequested && agentLoopTextHasAny(text,
		"\u8f68\u9053", "\u97f3\u8f68", "\u9759\u97f3", "\u72ec\u594f", "\u97f3\u91cf", "\u5f55\u97f3", "\u51bb\u7ed3",
		"track", "mute", "solo", "volume", "arm", "freeze",
	) {
		add("track")
	}
	if trackOrganizationRequested {
		add("track")
	}
	if agentLoopTextHasAny(text,
		"midi", "\u97f3\u7b26", "\u65cb\u5f8b", "\u548c\u5f26", "\u9f13", "\u91cf\u5316", "\u8f6c\u8c03", "\u529b\u5ea6",
		"note", "notes", "melody", "chord", "drum", "quantize", "transpose", "velocity",
	) {
		add("midi")
	}
	if !projectAudioImportRequested && agentLoopTextHasAny(text,
		"clip", "\u7247\u6bb5", "\u97f3\u9891", "\u5bfc\u5165", "\u7d20\u6750", "\u6587\u4ef6", "\u5207\u5206", "\u88c1\u526a", "\u590d\u5236\u7247\u6bb5",
		"\u7247\u6bb5\u6e05\u7406", "\u6e05\u7406\u7a7a\u767d", "\u7a7a\u767d", "\u9759\u97f3\u6e05\u7406",
		"audio", "media", "import", "split", "duplicate", "strip silence", "strip_silence", "silence", "silent",
	) {
		add("clip")
	}
	knownPluginNames := toolpolicy.CollectPluginNames(requestContext)
	if toolpolicy.MentionsPlugin(userText, knownPluginNames) || toolpolicy.ExplicitPluginRequest(userText, knownPluginNames) {
		add("plugin")
	}
	if route.allowsNaturalMixKeywords() && agentLoopTextHasAny(text,
		"\u6df7\u97f3", "\u7f29\u6df7", "\u4e3b\u5531", "\u4eba\u58f0", "\u58f0\u97f3", "\u58f0\u50cf", "\u58f0\u76f8", "\u58f0\u573a", "\u54cd\u5ea6", "\u592a\u54cd", "\u592a\u5927", "\u592a\u5c0f", "\u538b\u4f4e", "\u964d\u4f4e", "\u4e0b\u8c03", "\u8c03\u4f4e", "\u63d0\u9ad8", "\u63d0\u5347", "\u4e0a\u8c03", "\u8c03\u9ad8", "\u7535\u5e73", "\u589e\u76ca", "\u52a8\u6001", "\u7a7a\u95f4\u611f", "\u4f4e\u9891", "\u4f4e\u4e2d\u9891", "\u9ad8\u9891", "\u523a\u8033", "\u6d51\u6d4a", "\u9760\u524d", "\u9760\u540e", "\u5de6", "\u53f3", "\u5c45\u4e2d", "\u56de\u4e2d", "\u66f4\u4eae", "\u66f4\u6697", "\u66f4\u7a33", "\u66f4\u7d27",
		"mix", "mixing", "master", "vocal", "loudness", "too loud", "too quiet", "level", "gain", "lower", "reduce", "decrease", "raise", "boost", "increase", "presence", "mud", "muddy", "harsh", "bright", "dark", "forward", "back", "space", "depth", "dynamic", "pan", "panning", "stereo", "left", "right", "center", "centre",
	) {
		add("mix")
	}
	if route.allowsNaturalMixKeywords() && agentLoopTextHasAny(text,
		"\u58f0\u5b66", "\u58f0\u5b66\u6570\u636e", "\u58f0\u5b66\u89c2\u5bdf", "\u89c2\u5bdf\u5668", "\u9891\u8c31", "\u8c31\u56fe", "\u97f3\u9891\u7279\u5f81", "\u9891\u6bb5", "\u9891\u7387", "\u6ce2\u5f62", "\u80fd\u91cf\u5206\u5e03", "\u7acb\u4f53\u58f0\u76f8\u5173", "\u58f0\u50cf\u76f8\u5173",
		"mix.observe", "mix.read", "mix.derive", "acoustic", "observation", "observe", "observer", "spectrum", "spectral", "spectrogram", "frequency", "frequencies", "band energy", "band_energy", "stereo relation", "stereo_relation",
	) {
		add("mix")
	}
	if projectAudioImportRequested || agentLoopTextHasAny(text,
		"\u5de5\u7a0b\u97f3\u9891", "\u5de5\u7a0b\u89c4\u683c", "\u91c7\u6837\u7387", "\u4f4d\u6df1", "\u5f55\u97f3\u683c\u5f0f", "\u5f55\u97f3\u6587\u4ef6\u7c7b\u578b", "\u97f3\u9891\u89c4\u683c", "\u5bfc\u5165\u9884\u68c0", "\u9884\u68c0", "\u5bfc\u5165\u8ba1\u5212",
		"project audio", "audio settings", "sample rate", "sample_rate", "bit depth", "bit_depth", "record format", "record_file_type", "import preflight", "preflight", "stems folder", "stems",
	) {
		add("project_audio")
	}
	if agentLoopTextHasAny(text,
		"marker", "markers", "section marker", "section markers", "section map", "timeline marker",
		"\u6807\u8bb0", "\u6bb5\u843d", "\u6bb5\u843d\u6807\u8bb0", "\u6bb5\u843d\u5730\u56fe", "\u5de5\u7a0b\u6807\u8bb0", "\u65f6\u95f4\u7ebf\u6807\u8bb0",
	) {
		add("project_marker")
	}
	if agentLoopTextHasAny(text,
		"\u64ad\u653e", "\u505c\u6b62", "\u6682\u505c", "\u5b9a\u4f4d", "\u8282\u62cd\u5668", "\u5f55\u97f3",
		"play", "stop", "seek", "tempo", "bpm", "click", "record",
	) {
		add("transport")
	}
	if agentLoopTextHasAny(text,
		"\u5386\u53f2", "\u7248\u672c", "\u56de\u6eda", "\u5206\u652f", "\u5de5\u4f5c\u6811",
		"checkpoint", "history", "branch", "worktree", "restore", "checkout",
	) {
		add("version")
	}
	if agentLoopTextHasAny(text,
		"\u9644\u4ef6", "\u8d44\u6599", "\u5a92\u4f53\u6c60", "\u7f51\u9875", "\u6d4f\u89c8\u5668", "\u641c\u7d22",
		"artifact", "browser", "url", "http://", "https://",
	) {
		add("artifact")
	}
	if !projectAudioImportRequested && !trackOrganizationRequested && agentLoopTextHasAny(text,
		"\u7d20\u6750", "\u5a92\u4f53\u6c60", "\u97f3\u9891", "\u89c6\u9891", "\u56fe\u7247", "\u6587\u4ef6\u5939", "\u8def\u5f84", "\u97f3\u89c6\u9891",
		"media", "asset", "assets", "folder", "path", ".wav", ".mp3", ".flac", ".mp4", ".mov", ".mid", ".midi",
	) {
		add("media")
	}
	if agentLoopTextHasAny(text,
		"\u65e5\u5fd7", "\u6e90\u7801", "\u6587\u4ef6\u5185\u5bb9", "\u641c\u7d22\u4ee3\u7801",
		"workspace", "grep", "log",
	) {
		add("workspace")
	}
	if agentLoopTextHasAny(text, "轨道", "track", "mute", "solo", "音量", "volume", "arm", "freeze", "冻结") {
		add("track")
	}
	if agentLoopTextHasAny(text, "midi", "音符", "旋律", "和弦", "鼓", "note", "notes", "melody", "chord", "drum", "quantize", "transpose", "velocity") {
		add("midi")
	}
	if agentLoopTextHasAny(text, "clip", "片段", "音频", "audio", "导入", "素材", "文件", "media", "import", "split", "裁剪", "复制片段", "duplicate", "片段清理", "清理空白", "空白", "静音清理", "strip silence", "strip_silence", "silence", "silent") {
		add("clip")
	}
	if agentLoopTextHasAny(text, "插件", "效果器", "plugin", "vst", "eq", "均衡", "compressor", "压缩", "reverb", "混响", "delay", "延迟", "grabber", "抓手", "参数", "param") {
		add("plugin")
	}
	if agentLoopTextHasAny(text, "播放", "停止", "暂停", "定位", "节拍器", "录音", "play", "stop", "seek", "tempo", "bpm", "click", "record") {
		add("transport")
	}
	if agentLoopTextHasAny(text, "历史", "版本", "回滚", "分支", "工作树", "checkpoint", "history", "branch", "worktree", "restore", "checkout") {
		add("version")
	}
	if agentLoopTextHasAny(text, "附件", "资料", "媒体池", "网页", "浏览器", "搜索", "artifact", "browser", "url", "http://", "https://") {
		add("artifact")
	}
	if agentLoopTextHasAny(text, "日志", "源码", "文件内容", "搜索代码", "workspace", "grep", "log") {
		add("workspace")
	}
	if contextHasAnyValue(requestContext, "attachments", "attachment", "artifacts", "artifact", "selected_attachment_file_path", "attachment_import_file_path") {
		add("artifact")
	}
	if route.allowsNaturalMixKeywords() && contextHasAnyValue(requestContext, "selected_track_id", "selected_clip_id", "selected_clip_ids", "selected_clip_track_id") && agentLoopTextHasAny(text,
		"\u8c03", "\u6df7", "\u9760\u524d", "\u9760\u540e", "\u54cd\u4e00\u70b9", "\u5c0f\u4e00\u70b9", "\u5927\u4e00\u70b9", "\u592a\u54cd", "\u592a\u5927", "\u592a\u5c0f", "\u538b\u4f4e", "\u964d\u4f4e", "\u63d0\u9ad8", "\u63d0\u5347", "\u97f3\u91cf", "\u7535\u5e73", "\u589e\u76ca", "\u7a7a\u95f4", "\u4f4e\u9891", "\u9ad8\u9891", "\u4eba\u58f0", "\u4e3b\u5531",
		"mix", "forward", "back", "louder", "quieter", "too loud", "too quiet", "volume", "level", "gain", "lower", "reduce", "decrease", "raise", "boost", "increase", "space", "presence", "mud", "harsh", "vocal",
	) {
		add("mix")
	}
	if contextHasAnyValue(requestContext, "selected_plugin_id", "selected_plugin_name") && agentLoopTextHasAny(text,
		"调", "调整", "大一点", "小一点", "亮", "暗", "浑浊", "刺耳", "高频", "低频", "中频", "低中频", "空气感", "清晰", "均衡",
		"阈值", "压缩比", "启动", "释放", "拐点", "补偿增益", "干湿比",
		"mud", "muddy", "harsh", "presence", "boost", "cut", "bright", "dark", "high", "treble", "air", "clear", "clarity", "eq",
		"threshold", "ratio", "attack", "release", "knee", "makeup", "mix", "input", "output",
	) {
		add("plugin")
	}
	// GEN-CHAT-ROUTING-1 (278 run3 取证)：生成类话术天然携带 mix/midi/transport
	// 词汇（style_tags 里的 vocal/drums/BPM），所以一旦 capabilities 非空、工具集
	// 被收窄到既有包，gen.generate 就被滤掉——模型诚实申报「工具集里没有」并
	// 拒绝假装生成。generation 只做加法：既有包的命中与收窄行为零变化，
	// 仅在生成意图在场时补披露生成包（276 EDU-SYMBOL-CORE-1 第四处注册面同型）。
	if agentLoopGenerationIntent(text) {
		add("generation")
	}
	// SRC-PRESET-CHAT-WIRE-1 (461)：音色/预设意图（384 演示 turn2 缺口的路由
	// 半边——「换成小提琴音色」类请求此前命中零包，模型诚实申报无工具）。
	// 只做加法：音色/预设词在场，或乐器词表命中+换/加载动词；纯乐器词不抢
	// 既有 midi/track 路由（词表规则见 agentLoopPresetIntent）。
	if agentLoopPresetIntent(text) {
		add("instrument_preset")
	}
	// CHAT-COMPLAN-VISIBILITY-1 (509)：作曲计划/谱面草稿意图（501 B 腿两轮
	// no_candidate 的路由半边——「写一份作曲计划」类消息此前零作曲包命中，
	// 只被「提升」/「clip」/「note」等词附带拖进 mix/clip/midi 包收窄，目标
	// 工具族因白名单缺行整族被滤）。只做加法：既有包的命中与收窄行为零
	// 变化（含 seen["mix"] 吞 track 的既有序），仅补披露作曲包。
	if agentLoopCompositionIntent(text) {
		add("composition")
	}
	if seen["static_mix_pan_layout"] {
		delete(seen, "static_mix_static_balance")
		delete(seen, "static_mix_gain_staging")
		delete(seen, "track")
		delete(seen, "mix")
	} else if seen["static_mix_static_balance"] {
		delete(seen, "static_mix_gain_staging")
		delete(seen, "track")
		delete(seen, "mix")
	} else if seen["static_mix_gain_staging"] {
		delete(seen, "track")
		delete(seen, "mix")
	}
	if seen["mix"] {
		delete(seen, "track")
	}
	if projectAudioImportRequested {
		delete(seen, "track")
		delete(seen, "clip")
		delete(seen, "media")
		delete(seen, "artifact")
	}
	return sortedToolNameKeys(seen)
}

type agentLoopCapabilityRoute struct {
	clipFadeGain bool
}

func agentLoopClassifyCapabilityRoute(userText string, _ map[string]any) agentLoopCapabilityRoute {
	return agentLoopCapabilityRoute{
		clipFadeGain: chatClipFadeGainRequest(userText),
	}
}

func (route agentLoopCapabilityRoute) allowsNaturalMixKeywords() bool {
	return !route.clipFadeGain
}

// agentLoopGenerationIntent reports whether the user text asks the agent to
// GENERATE audio (sing a score through a generation engine, make an AI cover,
// synthesize a vocal/drums take) rather than to mix existing material.
// Generation requests naturally also contain mix/midi/transport vocabulary
// ("female vocal ... drums, 108 BPM" inside style tags), which keeps those
// existing packs armed exactly as before — this intent only adds the
// generation pack so the narrowed toolset stops filtering gen.generate out
// (278 run3: the model honestly reported the tool was absent and refused to
// fake generation). Vocabulary is deliberately generation-specific; bare
// mix words (vocal/drums/bpm alone) are NOT generation triggers, so
// non-generation turns keep their pre-fix capability sets byte-for-byte.
func agentLoopGenerationIntent(text string) bool {
	return agentLoopTextHasAny(text,
		"gen.generate", "gen.providers", "genapi",
		"生成", "翻唱", "唱出来", "唱一段", "唱一下", "唱一首", "唱首歌", "清唱", "歌声合成", "人声合成",
		"sing ", "sing a", "sung", "ai cover", "cover version", "vocal synthesis", "singing synthesis", "generate audio", "generation",
	)
}

// agentLoopPresetIntent reports whether the user text asks for an instrument
// timbre change through presets (SRC-PRESET-CHAT-WIRE-1, the routing half of
// the 384 demo turn-2 gap: "换成小提琴音色" previously matched zero packs and
// the model honestly reported no tool). Additive only: explicit timbre words
// always arm the pack; a bare instrument word alone does NOT arm it (drums/
// bass words keep their existing midi/track routing byte-for-byte) — it needs
// a swap/load verb alongside the instrument word. The word rules consume the
// instruments class lexicon (384 leg A) so the swap branch covers the same
// vocabulary the preset face resolves.
func agentLoopPresetIntent(text string) bool {
	if agentLoopTextHasAny(text,
		"音色", "音源", "预设", "音色库", "preset", "instrument preset", "timbre",
	) {
		return true
	}
	if class, _ := instruments.ClassForQuery(text); class != instruments.ClassUnknown {
		return agentLoopTextHasAny(text,
			"换成", "换一个", "换种", "改用", "换成", "改成", "加载", "装载", "调一个", "来一个", "切到", "切换",
			"load a", "load the", "switch to", "change to", "change the",
		)
	}
	return false
}

// agentLoopCompositionIntent reports whether the user text asks for the
// composition-plan / score-draft workflow (write or revise a composition
// plan, save/promote/list score drafts, check plan hooks). The 501 leg B
// goal text names the tools explicitly ("save_composition_plan",
// "save_score_draft", "promote_score_draft") yet the narrowed turn disclosed
// none of them — the message's incidental 提升/clip/note vocabulary armed
// mix/clip/midi instead, and no pack owns composition vocabulary. Vocabulary
// is deliberately composition-specific (bare "draft"/"plan"/"hooks" do NOT
// arm it), so non-composition turns keep their pre-fix capability sets
// byte-for-byte. The snake_case tool-name compounds also cover goal texts
// that name the tools directly.
func agentLoopCompositionIntent(text string) bool {
	return agentLoopTextHasAny(text,
		"作曲计划", "作曲", "谱面草稿", "谱草稿", "乐谱草稿",
		"composition plan", "composition_plan", "score draft", "score_draft",
	)
}

func agentLoopStaticMixGainStagingIntent(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	// GEN-CHAT-ROUTING-1：裸 B 码走词边界（ABC 谱 "b12z8" 不得命中 "b1"）；
	// 复合变体（"b 1"/"b1.1"…）与短语维持 Contains 原语义。
	if capabilityMarkerPresent(text, "b1") || agentLoopTextHasAny(text, "b 1", "b1.1", "b 1.1", "b1-1", "b1_1", "b1.2", "b 1.2", "b1-2", "b 1-2", "b1_2") {
		return true
	}
	hasB1 := capabilityMarkerPresent(text, "b1") || agentLoopTextHasAny(text, "b 1", "static_mix.gain_staging", "gain staging", "gain-staging", "gainstage")
	hasGainHealth := agentLoopTextHasAny(text,
		"gain staging", "gain structure", "gain health", "headroom", "level health", "level check", "level scan", "level audit", "input level", "source level", "peak check", "rms check", "loudness check",
		"\u589e\u76ca\u7ed3\u6784", "\u589e\u76ca\u6574\u7406", "\u589e\u76ca\u9636\u6bb5", "\u7535\u5e73\u7ed3\u6784", "\u7535\u5e73\u5065\u5eb7", "\u7535\u5e73\u68c0\u67e5", "\u7535\u5e73\u626b\u63cf", "\u7535\u5e73\u5ba1\u8ba1", "\u8f93\u5165\u7535\u5e73", "\u6e90\u7535\u5e73", "\u97f3\u91cf\u68c0\u67e5", "\u97f3\u91cf\u626b\u63cf", "\u97f3\u91cf\u5ba1\u8ba1", "\u54cd\u5ea6\u68c0\u67e5", "\u5cf0\u503c\u68c0\u67e5", "\u4f59\u91cf",
	)
	hasProjectLevelCheck := agentLoopTextHasAny(text, "full project", "whole project", "entire project", "all tracks", "\u6574\u4e2a\u5de5\u7a0b", "\u5168\u5de5\u7a0b", "\u6574\u4f53", "\u5168\u5c40", "\u6240\u6709\u8f68\u9053", "\u5168\u90e8\u8f68\u9053") &&
		agentLoopTextHasAny(text, "gain", "level", "volume", "loudness", "peak", "rms", "lufs", "headroom", "\u589e\u76ca", "\u7535\u5e73", "\u97f3\u91cf", "\u54cd\u5ea6", "\u5cf0\u503c", "\u5747\u65b9\u6839", "\u4f59\u91cf") &&
		agentLoopTextHasAny(text, "check", "scan", "audit", "inspect", "analyze", "analyse", "\u68c0\u67e5", "\u626b\u63cf", "\u5ba1\u8ba1", "\u67e5\u770b", "\u5206\u6790")
	if hasB1 && agentLoopTextHasAny(text, "gain", "level", "volume", "loudness", "peak", "rms", "lufs", "headroom", "\u589e\u76ca", "\u7535\u5e73", "\u97f3\u91cf", "\u54cd\u5ea6", "\u5cf0\u503c", "\u5747\u65b9\u6839", "\u4f59\u91cf") {
		return true
	}
	return hasGainHealth || hasProjectLevelCheck
}

func agentLoopStaticMixStaticBalanceIntent(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	if capabilityMarkerPresent(text, "b2") || agentLoopTextHasAny(text, "b 2", "static_mix.static_balance", "static balance", "静态平衡", "靜態平衡") {
		return true
	}
	projectWide := agentLoopTextHasAny(text, "全工程", "整个工程", "整個工程", "整体", "整體", "多轨", "多軌", "all tracks", "whole project", "full project", "multitrack")
	levelBalance := agentLoopTextHasAny(text, "音量平衡", "电平平衡", "電平平衡", "推子平衡", "volume balance", "level balance", "fader balance")
	return projectWide && levelBalance
}

func agentLoopStaticMixPanLayoutIntent(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	if capabilityMarkerPresent(text, "b3") || agentLoopTextHasAny(text,
		"b 3", "static_mix.pan_layout", "pan layout", "static pan layout",
		"声像布局", "聲像佈局", "声场布局", "聲場佈局", "静态声像", "靜態聲像",
	) {
		return true
	}
	projectWide := agentLoopTextHasAny(text,
		"全工程", "整个工程", "整個工程", "整体", "整體", "多轨", "多軌",
		"all tracks", "whole project", "full project", "multitrack",
	)
	panLayout := agentLoopTextHasAny(text,
		"声像布局", "聲像佈局", "声场布局", "聲場佈局", "声像平衡", "聲像平衡",
		"pan layout", "panning layout", "stereo placement", "stereo layout",
	)
	return projectWide && panLayout
}

func agentLoopProjectAudioImportIntent(text string, requestContext map[string]any) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	hasImport := agentLoopTextHasAny(text,
		"import", "importing", "add to project", "bring into project", "into the project", "create tracks",
		"\u5bfc\u5165", "\u532f\u5165", "\u8f7d\u5165", "\u52a0\u5165\u5de5\u7a0b", "\u52a0\u5230\u5de5\u7a0b", "\u5bfc\u5230\u5de5\u7a0b", "\u653e\u8fdb\u5de5\u7a0b",
	)
	if !hasImport {
		return false
	}
	if agentLoopHasSingleAudioImportObject(text, requestContext) {
		return false
	}
	hasFolderOrStems := agentLoopFolderOrStemsImportHint(text)
	hasProjectTarget := agentLoopTextHasAny(text,
		"project", "create tracks", "add to project", "bring into project",
		"\u5de5\u7a0b", "\u521b\u5efa\u8f68", "\u521b\u5efa\u8f68\u9053", "\u5efa\u8f68",
	)
	if hasFolderOrStems {
		return true
	}
	return hasProjectTarget && agentLoopHasFolderImportObject(text, requestContext)
}

func agentLoopTrackOrganizationIntent(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	hasGroupingAction := agentLoopTextHasAny(text,
		"\u6574\u7406", "\u5206\u7ec4", "\u805a\u7c7b", "\u5efa\u8bae\u5206\u7ec4", "\u6309\u5efa\u8bae",
		"organize", "organisation", "organization", "group", "grouping", "cluster", "proposal", "tom",
	)
	hasFolderTarget := agentLoopTextHasAny(text,
		"\u6587\u4ef6\u5939", "\u6587\u4ef6\u5939\u8f68", "\u8f68\u9053\u6587\u4ef6\u5939", "\u8def\u7531\u6587\u4ef6\u5939", "folder", "folder track", "track folder",
	)
	hasTrackTreeAction := agentLoopTextHasAny(text,
		"\u8f68\u9053\u6587\u4ef6\u5939", "\u6587\u4ef6\u5939\u8f68", "\u8def\u7531\u6587\u4ef6\u5939",
		"folder track", "track folder",
	)
	return hasTrackTreeAction || (hasGroupingAction && hasFolderTarget)
}

func agentLoopFolderOrStemsImportHint(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	return agentLoopTextHasAny(text,
		"stem", "stems", "stem folder", "multi-track", "multitrack", "tracks out", "folder", "directory",
		"\u5206\u8f68", "\u591a\u8f68", "\u6587\u4ef6\u5939", "\u76ee\u5f55", "\u521b\u5efa\u8f68", "\u521b\u5efa\u8f68\u9053", "\u5efa\u8f68",
	)
}

func agentLoopHasSingleAudioImportObject(text string, requestContext map[string]any) bool {
	if agentLoopTextHasAudioFileExtension(text) {
		return true
	}
	for _, row := range agentLoopContextRows(requestContext) {
		if agentLoopContextKindIsAudio(row, "selected_attachment_kind", "attachment_import_kind", "selected_library_kind", "selected_asset_kind", "media_kind", "kind") {
			return true
		}
		if agentLoopContextPathLooksAudioFile(row,
			"attachment_import_file_path", "selected_attachment_file_path", "selected_library_file_path",
			"file_path", "selected_file_path", "asset_path", "path",
		) {
			return true
		}
	}
	return false
}

func agentLoopHasFolderImportObject(text string, requestContext map[string]any) bool {
	for _, row := range agentLoopContextRows(requestContext) {
		if path := agentLoopFirstContextText(row,
			"folder_path", "folder", "directory", "asset_folder", "source_folder_path",
			"selected_folder_path", "selected_directory_path", "selected_library_folder_path", "selected_asset_folder_path",
		); path != "" && !agentLoopPathLooksAudioFile(path) {
			return true
		}
		if path := agentLoopFirstContextText(row, "asset_location", "source_root"); path != "" {
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				return true
			}
		}
	}
	for _, path := range existingLocalPathsFromText(text) {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func agentLoopContextRows(ctx map[string]any) []map[string]any {
	if ctx == nil {
		return nil
	}
	rows := []map[string]any{ctx}
	if current := agentLoopContextMapValue(ctx["current_selection"]); current != nil {
		rows = append(rows, current)
	}
	return rows
}

func agentLoopContextMapValue(value any) map[string]any {
	if row, ok := value.(map[string]any); ok {
		return row
	}
	return nil
}

func agentLoopContextKindIsAudio(row map[string]any, keys ...string) bool {
	for _, key := range keys {
		if strings.EqualFold(agentLoopFirstContextText(row, key), "audio") {
			return true
		}
	}
	return false
}

func agentLoopContextPathLooksAudioFile(row map[string]any, keys ...string) bool {
	for _, key := range keys {
		if agentLoopPathLooksAudioFile(agentLoopFirstContextText(row, key)) {
			return true
		}
	}
	return false
}

func agentLoopFirstContextText(row map[string]any, keys ...string) string {
	if row == nil {
		return ""
	}
	for _, key := range keys {
		if value := cleanContextText(row[key]); value != "" {
			return value
		}
	}
	return ""
}

func agentLoopTextHasAudioFileExtension(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return false
	}
	for _, ext := range []string{".wav", ".mp3", ".flac", ".aif", ".aiff", ".ogg", ".oga", ".m4a", ".wma"} {
		if strings.Contains(text, ext) {
			return true
		}
	}
	return false
}

func agentLoopPathLooksAudioFile(path string) bool {
	return resolveAttachmentKind(strings.TrimSpace(path)) == "audio"
}

func agentLoopTextHasAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if needle != "" && strings.Contains(text, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func contextHasAnyValue(ctx map[string]any, keys ...string) bool {
	if ctx == nil {
		return false
	}
	for _, key := range keys {
		if cleanContextText(ctx[key]) != "" {
			return true
		}
	}
	return false
}

func agentLoopBaseTools() []string {
	return []string{
		"project.state", "project.undo", "project.redo",
		"track.list",
		"goal.status",
	}
}

func agentLoopTrackTools() []string {
	return []string{
		"track.add", "track.add_audio", "track.rename", "track.delete",
		"track.folder.create", "track.move_to_folder", "track.folder.set_routing_bus_enabled",
		"project.apply_track_organization",
		"track.group.list", "track.group.create", "track.group.update", "track.group.set_members", "track.group.delete", "track.group.apply_control",
		"track.mute", "track.solo", "track.arm", "track.volume", "track.pan",
		"track.freeze", "track.unfreeze",
	}
}

func agentLoopMidiTools() []string {
	return []string{
		"midi.create_clip", "midi.insert_clip", "midi.import_file",
		"midi.apply_note_patch", "midi.write_clip_notes", "midi.read_notes", "midi.read_clip_notes", "midi.read_clip_data",
		"midi.insert_notes", "midi.delete_notes", "midi.move_notes", "midi.resize_notes", "midi.quantize", "midi.transpose", "midi.set_velocity", "midi.replace_region",
		// EDU-SYMBOL-CORE-1（276 段 3b，主管裁定 A 扩域）：chat 能力门控轮的
		// midi 工具白名单——第四处注册面（与 capability_pack.go 的 pack.Tools
		// 并行的披露允许列表，capabilityPackSummary 求交会遮蔽未在此行的
		// 工具）。变换关系分析命令必须在场，否则 midi 能力轮（消息含
		// MIDI/音符/旋律即触发 agentLoopCapabilityNames）永不向模型披露该
		// 工具，chat 驱动路径不可达（smokerun1 取证：模型诚实申报工具目录
		// 缺失后停 needs_clarification）。
		"midi.analyze_transformations",
		"clip.select",
	}
}

func agentLoopClipTools() []string {
	return []string{
		"clip.add_audio", "clip.import_audio", "clip.import_media_to_track",
		"clip.move", "clip.resize", "clip.split", "clip.clone", "clip.remove", "clip.select", "clip.warm_waveform_bake",
		"clip.fade.set", "clip.fade.read", "clip.gain.set", "clip.gain.set_batch", "clip.gain.read",
		"clip.strip_silence.analyze", "clip.strip_silence.suggest", "clip.strip_silence.apply", "clip.strip_silence.apply_batch",
		"artifact.list", "artifact.read", "artifact.extract",
	}
}

func agentLoopPluginTools() []string {
	return []string{
		"plugin.list_available", "plugin.search", "plugin.semantic_search", "plugin.semantic_get", "plugin.semantic_build_index", "plugin.scan",
		"plugin.load_to_rack", "rack.add_node",
		"plugin.get_parameters", "plugin.open", "plugin.show_editor",
		"plugin.set_parameter", // Tier 2 direct-control path for an observed normalized value
		"plugin_grabber.explain_controls",
		"plugin_grabber.inspect_gate_expander", // identity-free gate/expander stage inspection
		"plugin_grabber.apply_gate_expander_controls",
		"plugin_grabber.inspect_transient_shaper", // identity-free signed envelope stage inspection
		"plugin_grabber.apply_transient_shaper_controls",
		"plugin_grabber.inspect_multiband",
		"plugin_grabber.apply_multiband_controls",
		"plugin_grabber.inspect_limiter",           // identity-free limiter stage inspection
		"plugin_grabber.inspect_de_esser",          // identity-free frequency-selective sibilance stage inspection
		"plugin_grabber.apply_de_esser_controls",   // typed atomic De-esser control surface
		"plugin_grabber.inspect_spectral_dynamics", // identity-free spectral field/global-law inspection
		"plugin_grabber.apply_limiter_controls",
		"plugin_grabber.inspect_reverb", // M2-TIMEFX-1 identity-free reverb stage inspection
		"plugin_grabber.apply_reverb_controls",
		"plugin_grabber.inspect_delay", // M2-TIMEFX-1 identity-free delay stage inspection
		"plugin_grabber.apply_delay_controls",
		"plugin_grabber.inspect_compressor", // identity-free compressor stage/control-path inspection
		"plugin_grabber.apply_compressor_controls",
		"plugin_grabber.apply_eq_edits", // generic static EQ atomic planner/executor
		"plugin_grabber.set_eq_point",   // deterministic Go-side band selection; preferred over set_plugin_param for EQ
		"control.add_macro", "control.rename_macro", "control.add_binding", "control.set_macro_values",
	}
}

func agentLoopMixTools() []string {
	return []string{
		"ccb.observation_catalog", "ccb.observation_request",
		"mix.observe", "mix.read", "mix.derive", "mix.request_observation",
		"mix.propose_tick", "mix.apply_tick", "mix.rollback_tick",
		"project.undo", "project.redo",
	}
}

// agentLoopGenerationTools is the generation-domain disclosure allowlist —
// the chat capability gate keeps a per-pack parallel allowlist (the "fourth
// registration face", same family as the EDU-SYMBOL-CORE-1
// midi.analyze_transformations line): capabilityPackSummary intersects this
// list, so a missing row silently filters the tool out of every narrowed
// turn. gen.generate is RiskConfirm — disclosure only makes it callable;
// execution still goes through the pending-confirmation chain, and the PCA
// gate / load chain are untouched.
func agentLoopGenerationTools() []string {
	return []string{
		"gen.generate", // config-driven generation through the genapi adapter (278 GEN-YUE-DIALECT-1)
		"gen.providers",
	}
}

// agentLoopPresetTools is the SRC-PRESET-CHAT-WIRE-1 (461) disclosure
// allowlist for the instrument-preset face (fourth registration face, same
// family as EDU-SYMBOL-CORE-1 midi.analyze_transformations and
// GEN-CHAT-ROUTING-1 gen.generate: capabilityPackSummary intersects this
// list, so a missing row silently filters the tool out of every narrowed
// turn). preset.load is RiskConfirm — disclosure only makes it callable;
// execution still goes through the pending-confirmation chain, and the
// kernel write channel stays the 459 typed transcription path.
func agentLoopPresetTools() []string {
	return []string{
		"preset.list", "preset.load", "preset.current",
		"plugin.get_parameters",
		// FIX-PRESET-FACE-JUICY-SF-1: the timbre face now branches on the
		// track's actual instrument, so the narrowed turn must be able to list
		// tracks and find the one that actually carries the instrument (the
		// user-named 鼓 track may be an empty placeholder). Read-only.
		"track.list",
		"project.undo", "project.redo",
	}
}

// agentLoopCompositionTools is the CHAT-COMPLAN-VISIBILITY-1 (509) disclosure
// allowlist for the composition-plan (495) and score-draft (450) tool faces
// (fourth registration face, same family as GEN-CHAT-ROUTING-1
// gen.generate and SRC-PRESET-CHAT-WIRE-1 preset.load: capabilityPackSummary
// intersects this list, so a missing row silently filters the tool out of
// every narrowed turn — 501 leg B ran two no_candidate rounds with the goal
// text naming the save/load/check commands while the Allowed tools list
// carried only the incidentally-armed clip/midi/mix packs). Rows use the
// MODEL tool-face names (catalog.go spec rows: command save_composition_plan
// → tool composition_plan.save, check_composition_plan → score.plan_check,
// list/save/promote_score_draft → score_draft.*) — the allowlist intersects
// against harness tool names, not /agent/invoke command names. Rows are
// exactly the six card-509 tools; score_draft.load/delete stay off-list (the
// workbench-buffer face is not part of the chat-driven save→list→promote
// flow). composition_plan.save / score_draft.save / score_draft.promote are
// RiskConfirm — disclosure only makes them callable; execution still goes
// through the pending-confirmation chain, and the 450/495 confirm semantics
// are untouched. No capability_pack.go registry entry: pack prose
// (Preconditions/Effects) is behavior guidance, deferred to card 502.
func agentLoopCompositionTools() []string {
	return []string{
		"composition_plan.save", "composition_plan.load", "score.plan_check",
		"score_draft.list", "score_draft.save", "score_draft.promote",
	}
}

func agentLoopStaticMixGainStagingTools() []string {
	return []string{
		"project.state", "project.audio_analysis_status", "project.audio_analysis_start", "track.list",
		"mix.observe", "mix.read", "mix.derive", "mix.request_observation",
		"clip.gain.read", "clip.gain.set", "clip.gain.set_batch",
		"track.group.list", "track.group.apply_control",
		"project.undo", "project.redo",
	}
}

func agentLoopStaticMixStaticBalanceTools() []string {
	return []string{
		"project.state",
		"mix.observe", "mix.read", "mix.derive", "mix.request_observation",
		"mix.propose_tick", "mix.apply_tick", "mix.rollback_tick",
		"project.undo", "project.redo",
	}
}

func agentLoopStaticMixPanLayoutTools() []string {
	return []string{
		"project.state", "project.audio_analysis_status",
		"mix.observe", "mix.read", "mix.derive", "mix.request_observation",
		"mix.apply_pan_layout_batch",
		"project.undo", "project.redo",
	}
}

func agentLoopTransportTools() []string {
	return []string{
		"transport.play", "transport.stop", "transport.return_to_zero", "transport.seek",
		"transport.toggle_click", "transport.set_click", "transport.set_tempo",
		"transport.record.start", "transport.record.stop",
		// EDU-ASK-ANCHOR-1（282）：循环区参照物进 chat 能力门控白名单（第四
		// 注册面，276 EDU-SYMBOL-CORE-1 同型——缺行时 transport 能力轮对模
		// 型遮蔽该工具，chat 驱动路径不可达）。
		"transport.set_loop", "transport.clear_loop",
		// KERNEL-TIMESIG-1：工程拍号命令面（同上白名单机理——缺行即遮蔽）。
		"transport.set_time_signature",
		// 490 AGENT-TIMESIG-TABLE-1：拍号表命令面（同上机理——缺行即遮蔽）。
		"transport.set_time_signature_table",
	}
}

func agentLoopVersionTools() []string {
	return []string{
		"version.status", "version.checkpoint", "version.list", "version.show", "version.diff",
		"version.restore_preview", "version.restore", "version.branch_create", "version.node_checkout", "version.node_delete",
		"version.worktree_create", "version.worktree_checkout", "version.worktree_list", "version.project_new", "version.project_opened", "version.project_save_prepare", "version.project_saved", "version.checkout",
	}
}

func agentLoopArtifactTools() []string {
	return []string{
		"artifact.list", "artifact.read", "artifact.extract",
		"media.register_assets", "media.index_authorized_folder",
		"browser.fetch", "browser.search",
		"web.search", "web.fetch",
	}
}

func agentLoopMediaTools() []string {
	return []string{
		"artifact.list", "artifact.read", "artifact.extract",
		"media.register_assets", "media.index_authorized_folder",
	}
}

func agentLoopProjectAudioTools() []string {
	return []string{
		"project.get_audio_settings", "project.validate_audio_settings_change", "project.set_audio_settings",
		"project.import_preflight", "project.import_folder_as_stems", "project.import_audio_files", "project.audio_analysis_status", "media.inspect_files",
	}
}

func agentLoopProjectMarkerTools() []string {
	return []string{
		"project.markers.list", "project.markers.upsert", "project.markers.apply_section_markers",
		"project.markers.rename", "project.markers.delete",
	}
}

func agentLoopWorkspaceTools() []string {
	return []string{
		"workspace.glob", "workspace.grep", "workspace.read_file", "workspace.file_info",
		"logs.read", "logs.search",
	}
}

func sortedToolNameKeys(seen map[string]bool) []string {
	names := make([]string, 0, len(seen))
	for name := range seen {
		if strings.TrimSpace(name) != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func isPlanReadOnlyTool(tool tools.Tool) bool {
	name := strings.TrimSpace(tool.Name)
	if name == "" || name == "daw.invoke" {
		return false
	}
	if tool.MutatesProject || tool.RequiresConfirmation || tool.RiskLevel != tools.RiskDirect {
		return false
	}
	switch name {
	case "transport.play", "transport.stop", "transport.seek", "transport.record.start", "transport.record.stop", "plugin.open", "plugin.show_editor":
		return false
	}
	switch tool.Namespace {
	case "project", "track", "clip", "midi", "plugin", "plugin_grabber", "workspace", "project_history", "runtime", "artifact", "browser", "media":
		return true
	// SRC-PRESET-CHAT-WIRE-1 (461): preset.list / preset.current are
	// RiskDirect read-only faces; preset.load is RiskConfirm and is excluded
	// by the RiskLevel guard above, so plan mode stays read-only.
	case "preset":
		return true
	default:
		return false
	}
}
func agentLoopUserText(message string) string {
	msg := strings.TrimSpace(message)
	lower := strings.ToLower(msg)
	if lower == "/goal" {
		return ""
	}
	if strings.HasPrefix(lower, "/goal ") {
		return strings.TrimSpace(msg[len("/goal "):])
	}
	return msg
}

func isContinueMessage(message string) bool {
	switch strings.ToLower(strings.TrimSpace(message)) {
	case "\u7ee7\u7eed", "\u7ee7\u7eed\u3002", "\u63a5\u7740", "\u63a5\u7740\u505a", "\u7ee7\u7eed\u6267\u884c", "continue", "go on", "resume":
		return true
	default:
		return false
	}
}

func isApprovalDecision(decision string) bool {
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case "approve", "allow", "confirm", "yes", "y", "ok", "\u786e\u8ba4", "\u540c\u610f":
		return true
	default:
		return false
	}
}

func contextBool(ctx map[string]any, key string) bool {
	if ctx == nil {
		return false
	}
	switch value := ctx[key].(type) {
	case bool:
		return value
	case string:
		s := strings.ToLower(strings.TrimSpace(value))
		return s == "1" || s == "true" || s == "yes" || s == "on"
	default:
		return strings.EqualFold(strings.TrimSpace(fmt.Sprint(value)), "true")
	}
}

func mergeContext(base map[string]any, overlay map[string]any) map[string]any {
	out := cloneContext(base)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}
