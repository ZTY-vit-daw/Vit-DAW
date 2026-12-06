package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/logx"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/policy"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/shadow"
)

// 598 CHAT-CONFIRM-CONTINUATION-1 单测钉。
//
// 596 取证缺陷 2：确认卡产生后、用户点确认前，该轮的 durable checkpoint
// （带 PendingToolCall）被某个调用者置为终局 cancelled；下一次恢复
// （restoreProjectAgentRuntimeStateLocked :9274-9301）把确认计划的
// GoalContinuation 无条件重绑到该 goal 更早的、PendingToolCall=nil 的
// 澄清 checkpoint 上，确认续跑随即 fail-closed 报
// "confirmation continuation is missing pending tool call" 并把 goal 置 failed。
//
// 本文件钉两层修复：
//  1. 防御层：批准一个 PendingToolCall=nil 的 agentloop 确认计划时，返回
//     结构化可恢复回执 error_code=confirmation_expired，goal 不 failed、
//     不产生执行 run；计划仍被消费（重复决定得到 already-retired 回执）。
//  2. 根因层：恢复重绑只允许「同 continuation 身份」且不得把带 pending 的
//     确认计划降级为 pending=nil 的记录；计划自带 continuation 保留后，确认
//     仍执行原 pending 工具。
//  3. 取消留痕：等待用户确认的 durable checkpoint 被置终局时落
//     [continuation.cancel] 结构化日志（恢复折叠与 clearGoalContinuation）。

const confirmContinuation598Message = "该确认已过期/计划已失效，请重发本轮需求，我会重新给出确认卡。"

func confirmContinuation598PointLLM(t *testing.T, server *Server, reply string) *httptest.Server {
	t.Helper()
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		content, _ := json.Marshal(map[string]any{"reply": reply})
		outer, _ := json.Marshal(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": string(content)}}},
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(outer)
	}))
	t.Cleanup(engine.Close)
	t.Setenv("VIT_AGENT_LLM_BASE_URL", engine.URL+"/v1")
	t.Setenv("VIT_AGENT_LLM_API_KEY", "test-key-598")
	t.Setenv("VIT_AGENT_LLM_MODEL", "test-model-598")
	server.llm = &llm.Client{HTTPClient: engine.Client()}
	return engine
}

func confirmContinuation598PendingCall() *planner.ToolCall {
	return &planner.ToolCall{
		ID:     "tool_step_3",
		Tool:   "midi.create_clip",
		Reason: "该命令需要先预览并确认",
		Args:   map[string]any{"track_id": "1007", "length_beats": 16},
	}
}

// TestAgentLoopConfirmMissingPendingAnswersConfirmationExpired pins the
// defense layer: an approved agentloop confirmation plan whose continuation
// lost its pending tool call answers with the recoverable
// confirmation_expired receipt, keeps the goal answerable (never failed) and
// produces no execution run.
func TestAgentLoopConfirmMissingPendingAnswersConfirmationExpired(t *testing.T) {
	server := New(nil, shadow.New(nil), nil)
	goalID, runID := "goal_598_expired", "run_598_expired"
	server.harness.Runtime().Ensure(goalID, runID, "写一条 8 小节旋律")
	server.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)

	plan := PendingPlan{
		ID:        "plan_598_expired",
		CreatedAt: time.Now(),
		Workflow:  agentLoopConfirmationWorkflow,
		Context:   map[string]any{"goal_id": goalID, "run_id": runID},
		WorkflowData: map[string]any{
			"conversation_id": "chat_598_expired",
		},
		GoalContinuation: &agentloop.Continuation{
			ContinuationID: "cont_598_expired",
			GoalID:         goalID,
			RunID:          runID,
			TaskID:         "task_598_expired",
			SliceID:        "slice_598_expired",
			TurnID:         "turn_598_expired",
			OriginalIntent: "写一条 8 小节旋律",
			UserText:       "写一条 8 小节旋律",
			Context:        map[string]any{"user_message": "写一条 8 小节旋律"},
			// The 596 shape: the durable checkpoint was terminalized and the
			// plan was re-bound to an older clarification checkpoint, so the
			// pending tool call is gone.
			PendingToolCall: nil,
		},
	}
	server.mu.Lock()
	server.pending[plan.ID] = plan
	server.mu.Unlock()

	body, err := json.Marshal(map[string]any{"plan_id": plan.ID, "decision": "approve"})
	if err != nil {
		t.Fatalf("marshal confirm body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/agent/confirm", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	server.handleConfirm(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d body=%s", rec.Code, rec.Body.String())
	}
	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode confirm response: %v body=%s", err, rec.Body.String())
	}

	if got := cleanContextText(response["status"]); got != "error" {
		t.Fatalf("expired confirmation status = %q (want error), response=%+v", got, response)
	}
	if got := cleanContextText(response["error_code"]); got != "confirmation_expired" {
		t.Fatalf("expired confirmation error_code = %q (want confirmation_expired), response=%+v", got, response)
	}
	message := cleanContextText(response["message"])
	for _, needle := range []string{"该确认已过期", "计划已失效", "重发本轮需求", "重新给出确认卡"} {
		if !strings.Contains(message, needle) {
			t.Fatalf("expired confirmation message lost %q: %q", needle, message)
		}
	}
	if got := cleanContextText(response["goal_status"]); got != string(agentruntime.StatusWaitingConfirmation) {
		t.Fatalf("expired confirmation goal_status = %q (want waiting_confirmation, never failed), response=%+v", got, response)
	}
	if len(mapRowsFromAny(response["executed_kernel_reply"])) != 0 {
		t.Fatalf("expired confirmation must not execute anything: %+v", response["executed_kernel_reply"])
	}
	if _, ok := response["project_history"]; !ok {
		t.Fatalf("expired confirmation receipt must still carry the readable project history: %+v", response)
	}

	// The goal stays answerable and no execution run is fabricated.
	after := server.harness.RuntimeStatus(goalID)
	if after.Status != agentruntime.StatusWaitingConfirmation {
		t.Fatalf("goal status after expired confirmation = %q (want waiting_confirmation)", after.Status)
	}
	if after.StopRequested || after.CancelRequested {
		t.Fatalf("expired confirmation must not request stop/cancel: %+v", after)
	}
	if after.Task != nil && len(after.Task.Run.Slices) > 0 {
		t.Fatalf("expired confirmation fabricated an execution run: %+v", after.Task.Run.Slices)
	}
	server.mu.Lock()
	durableCount := len(server.durableContinuations)
	_, stillPending := server.pending[plan.ID]
	server.mu.Unlock()
	if durableCount != 0 {
		t.Fatalf("expired confirmation wrote %d durable continuation records (want 0)", durableCount)
	}
	if stillPending {
		t.Fatal("the expired confirmation plan should be consumed, not left answerable forever")
	}

	// A repeated decision is answered by the existing already-retired receipt.
	req = httptest.NewRequest(http.MethodPost, "/agent/confirm", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	server.handleConfirm(rec, req)
	var repeat map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &repeat); err != nil {
		t.Fatalf("decode repeated confirm response: %v", err)
	}
	if got := cleanContextText(repeat["stop_reason"]); got != "plan_already_retired" {
		t.Fatalf("repeated expired decision stop_reason = %q (want plan_already_retired), response=%+v", got, repeat)
	}
}

// confirmContinuation598State builds the 596 state.json shape: a pending
// agentloop confirmation plan carrying a pending tool call, whose durable
// checkpoint is already terminal, next to an older non-terminal clarification
// checkpoint of the same goal (the record the old restore re-bound the plan to).
func confirmContinuation598State(goalID, runID string) projectAgentRuntimeState {
	now := time.Now().UTC()
	planContinuation := &agentloop.Continuation{
		ContinuationID:  "cont_598_conf",
		GoalID:          goalID,
		RunID:           runID,
		TaskID:          "task_598",
		SliceID:         "slice_598_conf",
		TurnID:          "turn_598_conf",
		OriginalIntent:  "写一条 8 小节旋律",
		UserText:        "写一条 8 小节旋律",
		Context:         map[string]any{"user_message": "写一条 8 小节旋律"},
		PendingToolCall: confirmContinuation598PendingCall(),
	}
	confirmationDurable := DurableContinuation{
		SchemaVersion:  continuationRuntimeSchema,
		ContinuationID: "cont_598_conf",
		TaskID:         "task_598",
		GoalID:         goalID,
		ConversationID: "chat_598_restore",
		RunID:          runID,
		CurrentSliceID: "slice_598_conf",
		CurrentTurnID:  "turn_598_conf",
		OriginalIntent: "写一条 8 小节旋律",
		Continuation:   *planContinuation,
		Status:         ContinuationCancelled,
		CreatedAt:      now.Add(-time.Second),
		UpdatedAt:      now,
	}
	clarificationContinuation := agentloop.Continuation{
		ContinuationID: "cont_598_old",
		GoalID:         goalID,
		RunID:          runID,
		TaskID:         "task_598",
		SliceID:        "slice_598_old",
		TurnID:         "turn_598_old",
		OriginalIntent: "写一条 8 小节旋律",
		UserText:       "先给一页纸计划，不要写音符",
	}
	clarificationDurable := DurableContinuation{
		SchemaVersion:  continuationRuntimeSchema,
		ContinuationID: "cont_598_old",
		TaskID:         "task_598",
		GoalID:         goalID,
		ConversationID: "chat_598_restore",
		RunID:          runID,
		CurrentSliceID: "slice_598_old",
		CurrentTurnID:  "turn_598_old",
		OriginalIntent: "写一条 8 小节旋律",
		Continuation:   clarificationContinuation,
		PendingInteraction: map[string]any{
			"status":      string(agentruntime.StatusWaitingClarification),
			"stop_reason": "needs_clarification",
		},
		Status:    ContinuationWaitingInteraction,
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}
	return projectAgentRuntimeState{
		SchemaVersion:     "vit_project_agent_runtime.v2",
		ProjectPath:       "",
		ProjectUUID:       "",
		SavedAt:           now,
		ConversationGoals: map[string]string{"chat_598_restore": goalID},
		Pending: map[string]PendingPlan{
			"plan_598_restore": {
				ID:        "plan_598_restore",
				CreatedAt: now,
				Workflow:  agentLoopConfirmationWorkflow,
				Context:   map[string]any{"goal_id": goalID, "run_id": runID},
				WorkflowData: map[string]any{
					"conversation_id": "chat_598_restore",
				},
				Decisions: []policy.Decision{{
					Name:    "create_midi_clip",
					Command: map[string]any{"cmd": "create_midi_clip", "tool": "midi.create_clip", "track_id": "1007", "length_beats": 16},
					Risk:    policy.RiskConfirm,
				}},
				GoalContinuation: planContinuation,
			},
		},
		DurableContinuations: map[string]DurableContinuation{
			"cont_598_conf": confirmationDurable,
			"cont_598_old":  clarificationDurable,
		},
		GoalRuntime: agentruntime.Snapshot{
			Goals: []agentruntime.Goal{{
				GoalID: goalID,
				RunID:  runID,
				Status: agentruntime.StatusWaitingConfirmation,
				Task: &agentruntime.Task{
					TaskID:         "task_598",
					GoalID:         goalID,
					ConversationID: "chat_598_restore",
					OriginalIntent: "写一条 8 小节旋律",
				},
			}},
		},
	}
}

// TestRestoreKeepsPendingConfirmationPlanContinuation pins the root-cause fix:
// restoring the 596 state.json shape must not re-bind the confirmation plan to
// the older pending=nil checkpoint; the plan keeps its own checkpoint and the
// confirmation then executes the original pending tool call.
func TestRestoreKeepsPendingConfirmationPlanContinuation(t *testing.T) {
	goalID, runID := "goal_598_restore", "run_598_restore"
	server := New(nil, shadow.New(nil), nil)
	state := confirmContinuation598State(goalID, runID)

	server.mu.Lock()
	server.restoreProjectAgentRuntimeStateLocked(state)
	restoredPlan, exists := server.pending["plan_598_restore"]
	latestCandidate := server.goalContinuations[goalID]
	server.mu.Unlock()
	if !exists {
		t.Fatal("restore dropped the pending confirmation plan")
	}
	// The old restore re-bound to this record; pin that the downgrade candidate
	// really is the pending=nil checkpoint (otherwise the test is vacuous).
	if got := strings.TrimSpace(latestCandidate.ContinuationID); got != "cont_598_old" {
		t.Fatalf("fixture latest-by-goal candidate = %q (want cont_598_old), the restore scenario is not exercised", got)
	}
	if restoredPlan.GoalContinuation == nil {
		t.Fatal("restore dropped the confirmation plan continuation")
	}
	if got := strings.TrimSpace(restoredPlan.GoalContinuation.ContinuationID); got != "cont_598_conf" {
		t.Fatalf("restore re-bound the confirmation plan to %q (want cont_598_conf kept): continuation identity was downgraded", got)
	}
	if restoredPlan.GoalContinuation.PendingToolCall == nil {
		t.Fatal("restore downgraded the confirmation plan to a pending=nil continuation")
	}
	if got := strings.TrimSpace(restoredPlan.GoalContinuation.PendingToolCall.Tool); got != "midi.create_clip" {
		t.Fatalf("restored pending tool = %q (want midi.create_clip)", got)
	}
	if got := strings.TrimSpace(restoredPlan.GoalContinuation.PendingToolCall.ID); got != "tool_step_3" {
		t.Fatalf("restored pending tool call id = %q (want tool_step_3)", got)
	}

	// Confirm on the restored plan executes the ORIGINAL pending tool call
	// instead of answering confirmation_expired. The tool executor runs
	// against the nil-kernel harness (status error is accepted here): this
	// unit test pins the dispatch of the original call, not the kernel write.
	confirmContinuation598PointLLM(t, server, "已创建 MIDI 片段。")
	status, response := server.resolvePendingPlanDecision(context.Background(), "plan_598_restore", "approve")
	if status != http.StatusOK {
		t.Fatalf("confirm status = %d response=%+v", status, response)
	}
	if code := cleanContextText(response["error_code"]); code != "" {
		t.Fatalf("restored confirmation answered error_code=%q (want the original pending tool executed), response=%+v", code, response)
	}
	executed := mapRowsFromAny(response["replies"])
	dispatched := ""
	for _, row := range executed {
		if strings.TrimSpace(cleanContextText(row["tool"])) == "midi.create_clip" {
			dispatched = cleanContextText(row["tool_call_id"])
			break
		}
	}
	if dispatched == "" {
		t.Fatalf("restored confirmation did not dispatch the original pending tool (midi.create_clip): %+v", executed)
	}
	if dispatched != "tool_step_3" {
		t.Fatalf("dispatched pending tool call id = %q (want the original tool_step_3)", dispatched)
	}
}

// TestRestorePreservesMixAndGenericPendingPlans locks the non-regression面:
// generic workflows' pending plans (no GoalContinuation) and mix-workflow
// plans survive restore with their workflow/context/decisions untouched even
// when the same goal owns a non-terminal durable checkpoint.
func TestRestorePreservesMixAndGenericPendingPlans(t *testing.T) {
	goalID, runID := "goal_598_generic", "run_598_generic"
	now := time.Now().UTC()
	server := New(nil, shadow.New(nil), nil)
	state := projectAgentRuntimeState{
		SchemaVersion: "vit_project_agent_runtime.v2",
		SavedAt:       now,
		Pending: map[string]PendingPlan{
			"plan_598_generic": {
				ID:        "plan_598_generic",
				CreatedAt: now,
				Workflow:  "goal_ui_smoke",
				Context:   map[string]any{"goal_id": goalID, "run_id": runID},
				Preview:   "goal ui smoke preview",
			},
			"plan_598_mix": {
				ID:        "plan_598_mix",
				CreatedAt: now,
				Workflow:  sendTopologyConnectWorkflow,
				Context:   map[string]any{"goal_id": goalID, "run_id": runID},
				WorkflowData: map[string]any{
					"conversation_id": "chat_598_generic",
				},
				Decisions: []policy.Decision{{
					Name:    "track.pan",
					Command: map[string]any{"cmd": "set_pan", "track_id": "1007", "pan": -0.5},
					Risk:    policy.RiskUndoable,
				}},
			},
		},
		DurableContinuations: map[string]DurableContinuation{
			"cont_598_generic": {
				SchemaVersion:  continuationRuntimeSchema,
				ContinuationID: "cont_598_generic",
				TaskID:         "task_598_generic",
				GoalID:         goalID,
				ConversationID: "chat_598_generic",
				RunID:          runID,
				CurrentSliceID: "slice_598_generic",
				CurrentTurnID:  "turn_598_generic",
				OriginalIntent: "调一下平衡",
				Continuation: agentloop.Continuation{
					ContinuationID: "cont_598_generic",
					GoalID:         goalID,
					RunID:          runID,
					TaskID:         "task_598_generic",
					SliceID:        "slice_598_generic",
					TurnID:         "turn_598_generic",
					OriginalIntent: "调一下平衡",
				},
				Status:    ContinuationWaitingInteraction,
				CreatedAt: now.Add(-time.Minute),
				UpdatedAt: now.Add(-time.Minute),
			},
		},
		GoalRuntime: agentruntime.Snapshot{
			Goals: []agentruntime.Goal{{
				GoalID: goalID,
				RunID:  runID,
				Status: agentruntime.StatusWaitingConfirmation,
				Task: &agentruntime.Task{
					TaskID:         "task_598_generic",
					GoalID:         goalID,
					ConversationID: "chat_598_generic",
					OriginalIntent: "调一下平衡",
				},
			}},
		},
	}

	server.mu.Lock()
	server.restoreProjectAgentRuntimeStateLocked(state)
	generic, genericOK := server.pending["plan_598_generic"]
	mix, mixOK := server.pending["plan_598_mix"]
	server.mu.Unlock()
	if !genericOK || !mixOK {
		t.Fatalf("restore dropped pending plans: generic=%t mix=%t", genericOK, mixOK)
	}
	if generic.GoalContinuation != nil {
		t.Fatalf("restore injected a continuation into a generic plan: %+v", generic.GoalContinuation)
	}
	if mix.GoalContinuation != nil {
		t.Fatalf("restore injected a continuation into a mix plan: %+v", mix.GoalContinuation)
	}
	if generic.Workflow != "goal_ui_smoke" || generic.Preview != "goal ui smoke preview" {
		t.Fatalf("generic plan fields mutated by restore: %+v", generic)
	}
	if mix.Workflow != sendTopologyConnectWorkflow || len(mix.Decisions) != 1 {
		t.Fatalf("mix plan fields mutated by restore: %+v", mix)
	}
	if got := cleanContextText(mix.Decisions[0].Command["cmd"]); got != "set_pan" {
		t.Fatalf("mix plan decision command mutated by restore: %q", got)
	}
}

// TestRestoreLogsContinuationCancelForWaitingConfirmation pins the cancel
// trace: a waiting-for-confirmation durable checkpoint folded terminal by the
// restore path (and by clearGoalContinuation) leaves one structured
// [continuation.cancel] line naming the source/identity — the 596 caller was
// never found, so the next occurrence must be attributable from the log alone.
func TestRestoreLogsContinuationCancelForWaitingConfirmation(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "agent_continuation_cancel_598.log")
	server := New(nil, shadow.New(nil), logx.New(false, logPath, 256))
	goalID, runID := "goal_598_cancel", "run_598_cancel"

	now := time.Now().UTC()
	waitingContinuation := agentloop.Continuation{
		ContinuationID:  "cont_598_waiting",
		GoalID:          goalID,
		RunID:           runID,
		TaskID:          "task_598_cancel",
		SliceID:         "slice_598_waiting",
		TurnID:          "turn_598_waiting",
		OriginalIntent:  "写一条 8 小节旋律",
		UserText:        "写一条 8 小节旋律",
		PendingToolCall: confirmContinuation598PendingCall(),
	}
	state := projectAgentRuntimeState{
		SchemaVersion: "vit_project_agent_runtime.v2",
		SavedAt:       now,
		DurableContinuations: map[string]DurableContinuation{
			"cont_598_waiting": {
				SchemaVersion:      continuationRuntimeSchema,
				ContinuationID:     "cont_598_waiting",
				TaskID:             "task_598_cancel",
				GoalID:             goalID,
				ConversationID:     "chat_598_cancel",
				RunID:              runID,
				CurrentSliceID:     "slice_598_waiting",
				CurrentTurnID:      "turn_598_waiting",
				OriginalIntent:     "写一条 8 小节旋律",
				Continuation:       waitingContinuation,
				PendingInteraction: map[string]any{"status": string(agentruntime.StatusWaitingConfirmation)},
				Status:             ContinuationWaitingInteraction,
				CreatedAt:          now.Add(-time.Second),
				UpdatedAt:          now,
			},
		},
		GoalRuntime: agentruntime.Snapshot{
			Goals: []agentruntime.Goal{{
				GoalID: goalID,
				RunID:  runID,
				// The goal was already terminal in the snapshot: the restore
				// normalize branch folds its waiting checkpoint terminal.
				Status: agentruntime.StatusCancelled,
				Task: &agentruntime.Task{
					TaskID:         "task_598_cancel",
					GoalID:         goalID,
					ConversationID: "chat_598_cancel",
					OriginalIntent: "写一条 8 小节旋律",
				},
			}},
		},
	}

	server.mu.Lock()
	server.restoreProjectAgentRuntimeStateLocked(state)
	server.mu.Unlock()
	server.mu.Lock()
	server.restoreProjectAgentRuntimeStateLocked(state)
	server.mu.Unlock()

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read agent log: %v", err)
	}
	logged := string(raw)
	if !strings.Contains(logged, "[continuation.cancel]") {
		t.Fatalf("waiting-confirmation checkpoint terminalized without a [continuation.cancel] line; log=%s", logged)
	}
	if !strings.Contains(logged, "cont_598_waiting") {
		t.Fatalf("cancel line lost the continuation identity; log=%s", logged)
	}
	if !strings.Contains(logged, "source=restore") {
		t.Fatalf("cancel line lost the restore source; log=%s", logged)
	}
	if got := strings.Count(logged, "[continuation.cancel]"); got != 1 {
		t.Fatalf("[continuation.cancel] lines = %d (want 1: the scheduler replays the same snapshot every tick and the line must not spam)", got)
	}

	// The broad in-memory canceller (turn stop / revision / clear paths) is the
	// other axis the 596 cancellation could have come from: it must name the
	// checkpoint it cancels too.
	server.mu.Lock()
	server.durableContinuations["cont_598_waiting_2"] = DurableContinuation{
		SchemaVersion:      continuationRuntimeSchema,
		ContinuationID:     "cont_598_waiting_2",
		TaskID:             "task_598_cancel",
		GoalID:             "goal_598_cancel_2",
		ConversationID:     "chat_598_cancel_2",
		RunID:              "run_598_cancel_2",
		CurrentSliceID:     "slice_598_waiting_2",
		CurrentTurnID:      "turn_598_waiting_2",
		OriginalIntent:     "写一条 8 小节旋律",
		Continuation:       waitingContinuation,
		PendingInteraction: map[string]any{"status": string(agentruntime.StatusWaitingConfirmation)},
		Status:             ContinuationWaitingInteraction,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	server.mu.Unlock()
	server.clearGoalContinuation("goal_598_cancel_2")
	raw, err = os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read agent log: %v", err)
	}
	logged = string(raw)
	if !strings.Contains(logged, "source=clear_goal_continuation") || !strings.Contains(logged, "cont_598_waiting_2") {
		t.Fatalf("clearGoalContinuation cancelled a waiting checkpoint without a source=clear_goal_continuation [continuation.cancel] line; log=%s", logged)
	}
}
