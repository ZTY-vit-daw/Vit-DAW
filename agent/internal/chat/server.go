// Package chat 词汇约定（RECEIPT-VOCAB-ALIGN-1，裁定 2026-11-21）：
// ChatResponse.GoalStatus 是【轮次收束状态】，不是动作结果——一次 guidance
// turn 收束即 completed，动作结果由结构化字段承载：stop_reason / Error /
// blocked / refused 标记 / mutation_performed；文案必须明示结果（明示=合规，
// 歧义罐头=违例）。澄清轮、策略拦截收束、plan 入口轮、失效恢复收束的
// completed 维持不变。唯一违例形态=自相矛盾：completed 与 Error/显式拒绝
// 同卷（现值站点：expired_pending_mix_tick_candidate、
// refused_d1_admission_mismatch approve face 及其同族第三站点
// chatResponseFromAgentLoopResult 无 Continuation 确认等待臂
// [VOCAB-SITE3-1]，均已对齐 failed）。登记不修的防御分支
// chatResponseFromPendingPlanDecision 空卷兜底若将来可达，按本约定处理。
package chat

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"vit-daw-agent/internal/actionworkflow"
	"vit-daw-agent/internal/agentloop"
	"vit-daw-agent/internal/agentprotocol"
	"vit-daw-agent/internal/artifacts"
	"vit-daw-agent/internal/audioclosure"
	"vit-daw-agent/internal/browsercapture"
	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/contextruntime"
	"vit-daw-agent/internal/contextruntime/carriers"
	"vit-daw-agent/internal/edu"
	"vit-daw-agent/internal/harness"
	"vit-daw-agent/internal/history"
	"vit-daw-agent/internal/kernel"
	"vit-daw-agent/internal/legameassembly"
	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonimg"
	"vit-daw-agent/internal/lessonpreset"
	"vit-daw-agent/internal/lessonrender"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/logx"
	"vit-daw-agent/internal/loudnesswatch"
	"vit-daw-agent/internal/macrocontrols"
	"vit-daw-agent/internal/orchestration"
	"vit-daw-agent/internal/orchestrationcontroller"
	"vit-daw-agent/internal/orchestrationruntime"
	"vit-daw-agent/internal/pendingmanager"
	"vit-daw-agent/internal/planner"
	"vit-daw-agent/internal/policy"
	"vit-daw-agent/internal/processorattestation"
	"vit-daw-agent/internal/processorregistry"
	"vit-daw-agent/internal/projectworkspace"
	"vit-daw-agent/internal/promptruntime"
	"vit-daw-agent/internal/pullharness"
	"vit-daw-agent/internal/resourceintake"
	"vit-daw-agent/internal/rlm"
	agentruntime "vit-daw-agent/internal/runtime"
	"vit-daw-agent/internal/shadow"
	"vit-daw-agent/internal/tools"
	"vit-daw-agent/rules/ruleset"
)

type Server struct {
	kernel                        *kernel.Client
	auditionKernel                auditionCommandClient
	auditionCandidateDriver       auditionCandidateProjectDriver
	auditionBlindDraw             func() bool // optional blind-session coin flip; nil draws from crypto/rand
	mixTickAuditionRenderOverride func(ctx context.Context, phase, projectRevision string, plan *mixTickAuditionPlan) (map[string]any, error)
	// semanticDynamicAuditionRenderOverride is the UX-AB-AUDITION-IMPL-1
	// ordering-pin seam for the semantic-dynamic A/B bracket, mirroring
	// mixTickAuditionRenderOverride: it replaces only what a phase render
	// returns, never when it runs — the before/mutate/after order lives in
	// runSemanticDynamicAuditionBracket alone.
	semanticDynamicAuditionRenderOverride func(ctx context.Context, phase, projectRevision string, plan *semanticDynamicAuditionPlan) (map[string]any, error)
	// carrierWorkspaceDir 是四层载体宿主目录（L1-4-IMPL-D；测试注入用；
	// 空=DefaultCarrierWorkspaceDir 按运行目录解析）。
	carrierWorkspaceDir             string
	eqKernelOverride                eqKernelTransport
	semanticSettlementStateOverride semanticSettlementState
	shadow                          *shadow.Project
	llm                             *llm.Client
	// tutorSim is the TUTOR-SIM-1 in-memory session runtime (created in New;
	// direct Server literals in tests set it explicitly).
	tutorSim *tutorSimRuntime
	// lessonRun 是课程流程引擎（511 LESSONRUN-1，/agent/lesson/* 端点宿主；
	// New 按 env 注入 bank/语料/seed manifest 与 A-5 预置缝（516 接线），测试
	// 可直接构造 Server 字面量）。
	lessonRun *lessonrun.Engine
	// 609-D LESSON-COMPILE-BRIDGE-1（v3）：装配来源与失败原因。design 来源装配失败/
	// 空课程时 start 必须显式失败（course_unavailable），不得回落缺省课程；
	// document 来源恒无失败原因（既有行为零变化）。
	lessonAssemblySrc    string
	lessonAssemblyReason string
	// lessonKernelSendOverride 是课程预置脚本的内核发送测试注入缝（生产=
	// s.kernel.SendCommand 包装；eduJamKernelSendOverride 同型——516 接线）。
	lessonKernelSendOverride func(ctx context.Context, cmd map[string]any) (map[string]any, error)
	// 606 S3a 返听运行时：最近一次返听状态（/agent/legame/audition/status 数据源；
	// 键=project_uuid+step_id；实现见 lesson_audition_return.go）。
	auditionReturnMu sync.Mutex
	auditionReturns  map[string]legameAuditionReturnState
	// 607 S3b 材料试听运行时：最近一次状态（/agent/legame/audition/material/status 数据源；
	// 键=project_uuid|card_id|node|source|material|track；实现见 legame_audition_material.go）。
	auditionMaterialMu sync.Mutex
	auditionMaterials  map[string]legameAuditionMaterialState
	// 613 C INSTRUMENT-WIRING-1：设计源乐器音色库运行时接线（见
	// legame_instrument_soundfont.go）——插件状态补丁缓存（键=插件引用规范路径+
	// 音色库绝对路径+两者文件 mtime；仅进程内、不落盘）与随包资源根测试注入缝
	// （空=os.Executable() 同目录的 resources/，611 随包布局）。
	soundFontCacheMu       sync.Mutex
	soundFontCache         map[soundFontCacheKey]string
	soundFontResourcesRoot string
	// 608 S4 课程材料试听：ref→真实源解析缝（生产=nil 时用 lessonRun Engine；
	// 零栈测试注入 fake）与按 ref 隔离的状态（实现见 lesson_audition_course.go）。
	courseAuditionResolver courseAuditionResolver
	courseAuditionMu       sync.Mutex
	courseAuditions        map[string]courseAuditionState
	// FIX-PRACTICE-AUDITION-ADVANCE-1 / FIX-AUDITION-CLICK-PER-AUDITION-1：click 口径。
	// lessonClick* 是最近一次 A2（enter_step / resumed start）应用后的当前步 click 真值；
	// auditionClick* 是「本次试听把 click 改成了非该步值」的记账（只有真改过才恢复；
	// 未知=不下发命令、不猜）。课程/材料试听按 effective click 设定（可开可关）；
	// answer/practice 返听仍临时静音（本卡不改）。
	lessonClickMu      sync.Mutex
	lessonClickKnown   bool
	lessonClickEnabled bool
	auditionClickActive bool
	auditionClickPrev   bool
	// auditionClickPrevKnown 是首次改 click 时刻该步 click 真值是否已知（未知=停止时不猜、不擅自开 click）。
	auditionClickPrevKnown bool
	logger                 *logx.Logger
	harness                *harness.Harness
	prefixAssembler        promptruntime.PrefixService
	artifactRoot           string
	webUIRoot              string
	startedAt              time.Time
	// turnStopSettleWindowOverride bounds how long handleTurnStop waits for
	// the runner's own checkpoint to land an actively-executing goal's
	// requested stop before the inline finalize fallback runs
	// (FIX-TURNSTOP-WEDGE-1). Zero selects turnStopSettleWindowDefault; tests
	// inject a short window.
	turnStopSettleWindowOverride time.Duration

	mu            sync.Mutex
	conversations map[string][]llm.Message
	pending       map[string]PendingPlan
	interactions  map[string]PendingInteraction
	// interactionTombstones is the bounded in-process retirement log behind the
	// FIX-GOV-INTERACTION-TTL-1 explicit-receipt face: a repeated approve must
	// be answerable with "already retired (when, why)" instead of the ambiguous
	// expired catch-all. Guarded by mu.
	interactionTombstones        map[string]retiredInteraction
	mixSessions                  map[string]MixSession
	goalContinuations            map[string]agentloop.Continuation
	durableContinuations         map[string]DurableContinuation
	capabilityRoutes             map[string]CapabilityRouteRecord
	processorSelections          map[string]ProcessorSelectionRecord
	mixWorkflowQueueNodes        map[string]MixWorkflowQueueNodeAnnotation
	schedulerCtx                 context.Context
	schedulerCancel              context.CancelFunc
	schedulerOnce                sync.Once
	schedulerWake                chan struct{}
	schedulerDone                chan struct{}
	schedulerStarted             bool
	schedulerOwner               string
	continuationLease            time.Duration
	continuationExecutor         func(context.Context, DurableContinuation) error
	continuationPersist          func() error
	schedulerExecutionMu         sync.Mutex
	activeRuntimeInvocations     int
	continuationStallLogMu       sync.Mutex
	continuationStallLogAt       time.Time
	continuationStallLogReason   string
	continuationParkLogMu        sync.Mutex
	continuationParkLogAt        time.Time
	continuationParkLogSignature string
	// 598 CHAT-CONFIRM-CONTINUATION-1: [continuation.cancel] forensic lines are
	// deduped per continuation identity. The scheduler reload path replays the
	// same persisted snapshot every 250ms tick, so an identical terminal
	// transition of a waiting-checkpoint must surface once, not four times a
	// second (AUTH-RESTORE-LOGSPAM-1 / PARK-STORM-1 discipline). Not persisted;
	// guarded by continuationCancelLogMu only (callers may hold s.mu).
	continuationCancelLogMu      sync.Mutex
	continuationCancelLogSeen    map[string]string
	idleScanNotBefore            time.Time
	lastWorkspaceRecoveryAttempt time.Time
	conversationGoals            map[string]string
	conversationMemory           map[string]agentloop.ExecutionMemory
	pendingMixTicks              map[string]agentloop.PendingMixTickCandidate
	pendingAutomationChoreos     map[string]*automationChoreoCandidate
	lastAutomationChoreos        map[string]automationChoreoCandidate
	mixTickAuditions             map[string]*mixTickAuditionRecord
	semanticDynamicAuditions     map[string]*semanticDynamicAuditionRecord
	pendingTreatments            map[string]agentloop.MixTreatmentPending
	freeStateLoops               map[string]freeStateReasoningLoop
	// eduJamSessions 是乐局会话态（EDU-LEVEL-RUNTIME-B，freeStateLoop 同型
	// 会话级覆盖层）；eduJamKernelSendOverride 是乐局读面的测试注入缝。
	eduJamSessions           map[string]eduJamSession
	eduJamKernelSendOverride edu.KernelSendFunc
	// eduJamIntroMu/eduJamIntroServed 是 LEGAME-AUTOINTRO-1 的自动开场/恢复播报
	// 注入串行化与「本会话本进程已服务」标记（开场=工程级一次性[opened_at 落盘]，
	// 播报=会话级一次性[进程内标记，跨进程重启后重播一次属设计语义]）。
	eduJamIntroMu                      sync.Mutex
	eduJamIntroServed                  map[string]bool
	loudnessWatchConfig                *loudnesswatch.Config
	loudnessWatchRestoreDropped        int
	noteSessionMu                      sync.Mutex
	audioClosures                      *audioclosure.MemoryStore
	controllerOwners                   *orchestrationcontroller.Registry
	pendingManager                     *pendingmanager.MemoryManager
	orchestrationRuntime               *orchestrationruntime.Runtime
	pluginEffectControlRuntimeOverride func(context.Context, string, ChatRequest, agentruntime.Goal) ChatResponse
	uiContext                          map[string]any
	events                             map[string][]AgentEvent
	eventSeq                           map[string]int64
	eqOperations                       map[string]eqOperationRecord
	processorCertificationMu           sync.Mutex
	processorCertificationJobs         map[string]processorCertificationJob
	processorCertificationLoadTokens   map[string]processorCertificationLoadAuthorization
	webUILogged                        bool
	workspaceMu                        sync.Mutex
	activeWorkspacePath                string
	activeWorkspaceUUID                string
	activeWorkspaceSessionID           string
	// userEnteredProject 是 launcher 门副门（LAUNCHER-GATE-FIX-1/340）：宿主
	// version.project_opened 工程进入播报到达即置 true，进程内不重置（重启回
	// false）。s.mu 保护。
	userEnteredProject bool
	// launcherScopeGateSeen（SHELL-5）是启动台激活门的日志去重指纹（身份
	// path+uuid）：continuation 调度器 250ms tick 每轮都会重放激活尝试，同一
	// 身份的「launcher scope kept」留痕只发一次（AUTH-RESTORE-LOGSPAM-1 同款
	// 去重纪律；不持久化，s.mu 保护）。
	launcherScopeGateSeen string
	// kernelBootWait（SHELL-4 内核随窗就绪）：有界等待内核引导完成的钩子，
	// cmd/vitagent 注入（runtimehost.Supervisor.WaitKernelReady）；nil=未注入
	// （旧链/测试——greeting 不等待，直接按内核探测结果三态回执）。只读并发
	// 安全（注入发生在 server 启动前，SetKernelBootWait 自带 s.mu）。
	kernelBootWait func(context.Context, time.Duration) bool
	authorityMode  string
	// authorityModeExplicit marks an in-process authority selection (authority
	// control switch or a chat turn's binding). Both restore surfaces — the
	// workspace activation path and the scheduler's disk reload — replay the
	// durable snapshot over in-memory state; an explicit selection must survive
	// those replays (AUTHORITY-LOST-1), or a switch that has not reached disk
	// yet is silently flipped back to the stale persisted mode. Cleared when
	// the workspace identity changes: the mode is per-workspace and never
	// leaks across projects. Not persisted: a restart restores disk authority.
	authorityModeExplicit bool
	// AUTH-RESTORE-LOGSPAM-1 dedupe bookkeeping: the outcome behind the last
	// surfaced authority restore line. Not persisted; access is under s.mu
	// (every restoreProjectAgentRuntimeStateLocked caller holds it).
	authorityRestoreSeen bool
	authorityRestoreLast authorityRestoreLogState

	// loudnessWatchConfigExplicit marks an in-process explicit watch config
	// selection (loudness_watch_configure). Both restore surfaces — the
	// workspace activation path and the scheduler's durable-snapshot reload
	// (continuationSchedulerTick replay) — overwrite in-memory state from the
	// persisted snapshot; an explicit selection must survive those replays
	// (AUTHORITY-LOST-1 sibling, FIX-LW-CONFIG-PERSIST-1), otherwise a configure
	// whose persist has not landed yet is silently reverted to the stale
	// persisted config and the next status/observe reads enabled=true again.
	// Cleared when the workspace identity changes: the config rides the
	// per-session runtime state and must never leak across projects. Not
	// persisted: a restart restores the disk config. Access is under s.mu
	// (every restoreProjectAgentRuntimeStateLocked caller holds it).
	loudnessWatchConfigExplicit bool
}

// authorityRestoreLogState captures the values an authority restore line was
// last surfaced with (AUTH-RESTORE-LOGSPAM-1), compared as a unit to detect
// a first restore, a latch branch flip, or a mode/disk value change.
type authorityRestoreLogState struct {
	explicit bool
	mode     string
	disk     string
}

type PendingPlan struct {
	ID               string                  `json:"id"`
	CreatedAt        time.Time               `json:"created_at"`
	Decisions        []policy.Decision       `json:"decisions"`
	Context          map[string]any          `json:"context,omitempty"`
	Preview          string                  `json:"preview"`
	Workflow         string                  `json:"workflow,omitempty"`
	WorkflowData     map[string]any          `json:"workflow_data,omitempty"`
	GoalContinuation *agentloop.Continuation `json:"goal_continuation,omitempty"`
}

type projectAgentRuntimeState struct {
	SchemaVersion        string                              `json:"schema_version"`
	ProjectPath          string                              `json:"project_path"`
	ProjectUUID          string                              `json:"project_uuid"`
	SavedAt              time.Time                           `json:"saved_at"`
	Conversations        map[string][]llm.Message            `json:"conversations,omitempty"`
	Pending              map[string]PendingPlan              `json:"pending,omitempty"`
	Interactions         map[string]PendingInteraction       `json:"interactions,omitempty"`
	MixSessions          map[string]MixSession               `json:"mix_sessions,omitempty"`
	GoalContinuations    map[string]agentloop.Continuation   `json:"goal_continuations,omitempty"`
	DurableContinuations map[string]DurableContinuation      `json:"durable_continuations,omitempty"`
	CapabilityRoutes     map[string]CapabilityRouteRecord    `json:"capability_routes,omitempty"`
	ProcessorSelections  map[string]ProcessorSelectionRecord `json:"processor_selections,omitempty"`
	// MixWorkflowQueueNodes carries the mix_workflow_queue.v0 node annotation
	// overlay (MIXLAYER-M1-2). Absent on all pre-existing records: restore
	// leaves an empty overlay and the queue renders from blackboard evidence
	// only (AGENTS.md §11 default). Restored entries re-validate fail-closed
	// (unknown node ids/states dropped).
	MixWorkflowQueueNodes map[string]MixWorkflowQueueNodeAnnotation    `json:"mix_workflow_queue_nodes,omitempty"`
	ConversationGoals     map[string]string                            `json:"conversation_goals,omitempty"`
	ConversationMemory    map[string]agentloop.ExecutionMemory         `json:"conversation_memory,omitempty"`
	PendingMixTicks       map[string]agentloop.PendingMixTickCandidate `json:"pending_mix_ticks,omitempty"`
	// Decode-only migration fields. Runtime v1 never writes or executes these
	// legacy B2/B3 pending records; restore retires them as rejected audit data.
	PendingStaticBalancePlans map[string]agentloop.PendingStaticBalancePlan `json:"pending_static_balance_plans,omitempty"`
	PendingPanLayoutPlans     map[string]agentloop.PendingPanLayoutPlan     `json:"pending_pan_layout_plans,omitempty"`
	PendingTreatments         map[string]agentloop.MixTreatmentPending      `json:"pending_treatments,omitempty"`
	FreeStateLoops            map[string]freeStateReasoningLoop             `json:"free_state_reasoning_loops,omitempty"`
	// EduJamSessions carries the edu jam session overlay (EDU-LEVEL-RUNTIME-B,
	// freeStateLoop-precedent landing). Absent on all pre-existing records:
	// restore leaves zero sessions. Restored sessions re-validate fail-closed
	// (unknown schema / unloadable level card / jam-state restore rejection
	// drop the session, counted and logged, never executed).
	EduJamSessions   map[string]eduJamSession                 `json:"edu_jam_sessions,omitempty"`
	AudioClosures    map[string]audioclosure.State            `json:"minimal_audio_closures,omitempty"`
	ControllerOwners map[string]orchestrationcontroller.Owner `json:"orchestration_controller_owners,omitempty"`
	// RenderProfileBindings carries the render -> delivery-profile binding set
	// (RLM-PROFILE-2). Absent on all pre-existing records: restore leaves zero
	// bindings and behavior is unchanged (AGENTS.md §11 default). Individual
	// restored entries re-validate fail-closed (unknown profile ids dropped).
	RenderProfileBindings []rlm.RenderProfileBinding `json:"render_profile_bindings,omitempty"`
	// LoudnessWatchConfig carries the project-level loudness watch
	// configuration (LOUDNESS-WATCH-CONFIG-1). Absent on all pre-existing
	// records: restore leaves the watch disabled and behavior is unchanged
	// (AGENTS.md §11 default). Restored records re-validate fail-closed (bad
	// schema versions / unknown enums / unresolvable profile sources are
	// dropped and counted, never silently rewritten).
	LoudnessWatchConfig *loudnesswatch.Config            `json:"loudness_watch_config,omitempty"`
	PendingCandidates   []agentprotocol.PendingCandidate `json:"pending_candidates,omitempty"`
	GoalRuntime         agentruntime.Snapshot            `json:"goal_runtime,omitempty"`
	AuthorityMode       string                           `json:"authority_mode,omitempty"`
}

type ChatRequest struct {
	ConversationID string `json:"conversation_id"`
	Message        string `json:"message"`
	// Note 非 nil 时进入 note 会话模式（VITNOTE-NOTESTREAM-2：每 note 独立会话流——
	// 会话键=note_id/run 戳、不走治理链、不写工程单图、辖区上下文注入；见 note_sessions.go）。
	Note          *NoteChatPayload `json:"note,omitempty"`
	Context       map[string]any   `json:"context,omitempty"`
	Attachments   []Attachment     `json:"attachments,omitempty"`
	ArtifactRefs  []string         `json:"artifact_refs,omitempty"`
	AuthorityMode string           `json:"authority_mode,omitempty"`
}

type Attachment struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Path      string `json:"path,omitempty"`
	Kind      string `json:"kind,omitempty"`
	MIME      string `json:"mime,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
	Exists    bool   `json:"exists,omitempty"`
}

type ChatResponse struct {
	ConversationID            string                              `json:"conversation_id"`
	TaskID                    string                              `json:"task_id,omitempty"`
	GoalID                    string                              `json:"goal_id,omitempty"`
	RunID                     string                              `json:"run_id,omitempty"`
	SliceID                   string                              `json:"slice_id,omitempty"`
	OriginalIntent            string                              `json:"original_intent,omitempty"`
	Reply                     string                              `json:"reply"`
	AgentMode                 string                              `json:"agent_mode,omitempty"`
	AgentPlan                 *AgentPlan                          `json:"agent_plan,omitempty"`
	NeedsConfirmation         bool                                `json:"needs_confirmation"`
	PlanID                    string                              `json:"plan_id,omitempty"`
	Preview                   string                              `json:"preview,omitempty"`
	ProposalPresentation      *orchestration.ProposalPresentation `json:"proposal_presentation,omitempty"`
	Presentation              *agentloop.ObservePresentation      `json:"presentation,omitempty"`
	Workflow                  string                              `json:"workflow,omitempty"`
	WorkflowData              map[string]any                      `json:"workflow_data,omitempty"`
	MixSession                map[string]any                      `json:"mix_session,omitempty"`
	InteractionRequests       []AgentInteractionRequest           `json:"interaction_requests,omitempty"`
	TypedEvents               []map[string]any                    `json:"typed_events,omitempty"`
	AcousticPackageStatus     map[string]any                      `json:"acoustic_package_status,omitempty"`
	AcousticPackageStatusPath string                              `json:"acoustic_package_status_path,omitempty"`
	Commands                  []policy.Decision                   `json:"commands,omitempty"`
	ExecutedKernelReply       []map[string]any                    `json:"executed_kernel_reply,omitempty"`
	ProjectResultCards        []map[string]any                    `json:"project_result_cards,omitempty"`
	GoalStatus                string                              `json:"goal_status,omitempty"`
	GoalSummary               string                              `json:"goal_summary,omitempty"`
	CurrentStep               string                              `json:"current_step,omitempty"`
	CompletedSteps            int                                 `json:"completed_steps,omitempty"`
	StopReason                string                              `json:"stop_reason,omitempty"`
	LimitType                 string                              `json:"limit_type,omitempty"`
	ProjectHistory            map[string]any                      `json:"project_history,omitempty"`
	Artifacts                 []artifacts.Summary                 `json:"artifacts,omitempty"`
	SidePanelRequest          *SidePanelRequest                   `json:"side_panel_request,omitempty"`
	LauncherDirective         *LauncherDirective                  `json:"launcher_directive,omitempty"`
	// ContextFlow 回执流标记（LAUNCHER-BRIDGE-BE-1，设计稿 §2.1 两流）：launcher |
	// project | 空（未标记零回归）。赋值逻辑在 launcher_flow.go
	//（applyChatContextFlowMark/launcher 分支自标），此处只声明字段。
	ContextFlow      string   `json:"context_flow,omitempty"`
	Error            string   `json:"error,omitempty"`
	Lifecycle        string   `json:"lifecycle,omitempty"`
	Persistence      string   `json:"persistence,omitempty"`
	MessageKind      string   `json:"message_kind,omitempty"`
	TurnID           string   `json:"turn_id,omitempty"`
	LogicalMessageID string   `json:"logical_message_id,omitempty"`
	Supersedes       []string `json:"supersedes,omitempty"`
}

type SidePanelRequest struct {
	View         string `json:"view,omitempty"`
	Tab          string `json:"tab,omitempty"`
	ArtifactID   string `json:"artifact_id,omitempty"`
	MacroPanelID string `json:"macro_panel_id,omitempty"`
}

func ensureChatResponseMessageProtocol(resp *ChatResponse) {
	if resp == nil {
		return
	}
	if strings.TrimSpace(resp.Lifecycle) == "" {
		resp.Lifecycle = "durable"
	}
	if strings.TrimSpace(resp.Persistence) == "" {
		resp.Persistence = "project_history"
	}
	if strings.TrimSpace(resp.MessageKind) == "" {
		resp.MessageKind = chatResponseMessageKind(*resp)
	}
	if strings.TrimSpace(resp.TurnID) == "" {
		resp.TurnID = firstNonEmpty(strings.TrimSpace(resp.RunID), strings.TrimSpace(resp.GoalID))
	}
	proposalID := ""
	if resp.ProposalPresentation != nil {
		proposalID = strings.TrimSpace(resp.ProposalPresentation.ProposalID)
	}
	if proposalID == "" {
		proposalID = firstNonEmpty(
			cleanContextText(resp.WorkflowData["proposal_id"]),
			cleanContextText(resp.WorkflowData["plan_id"]),
		)
	}
	if resp.MessageKind == "proposal" && strings.TrimSpace(resp.LogicalMessageID) == "" && proposalID != "" {
		resp.LogicalMessageID = proposalID
	}
	if resp.MessageKind != "proposal" && proposalID != "" && !containsString(resp.Supersedes, proposalID) {
		resp.Supersedes = append(resp.Supersedes, proposalID)
	}
}

func chatResponseMessageKind(resp ChatResponse) string {
	status := strings.ToLower(strings.TrimSpace(resp.GoalStatus))
	workflowStage := strings.ToLower(cleanContextText(resp.WorkflowData["canary_stage"]))
	hasVerification := cleanContextText(resp.WorkflowData["verification"]) != "" || len(mapValue(resp.WorkflowData["verification_result"])) > 0 || strings.HasPrefix(workflowStage, "executed_")
	hasExecutionReceipt := cleanContextText(resp.WorkflowData["execution_id"]) != "" || cleanContextText(resp.WorkflowData["execution_status"]) != "" || chatIntValue(resp.WorkflowData["receipt_count"]) > 0
	switch {
	case strings.TrimSpace(resp.Error) != "" || status == "error" || status == "failed":
		return "error"
	case resp.NeedsConfirmation || resp.ProposalPresentation != nil || strings.Contains(status, "confirmation"):
		return "proposal"
	case hasVerification:
		return "verification"
	case hasExecutionReceipt || len(resp.ExecutedKernelReply) > 0 || len(resp.ProjectResultCards) > 0:
		return "execution_receipt"
	case strings.Contains(strings.ToLower(strings.TrimSpace(resp.CurrentStep)), "verif"):
		return "verification"
	default:
		return "assistant"
	}
}

func chatResponseHistoryData(resp ChatResponse, data map[string]any) map[string]any {
	if data == nil {
		data = map[string]any{}
	}
	data["lifecycle"] = firstNonEmpty(resp.Lifecycle, "durable")
	data["persistence"] = firstNonEmpty(resp.Persistence, "project_history")
	data["message_kind"] = firstNonEmpty(resp.MessageKind, chatResponseMessageKind(resp))
	data["turn_id"] = firstNonEmpty(resp.TurnID, resp.RunID, resp.GoalID)
	if strings.TrimSpace(resp.LogicalMessageID) != "" {
		data["logical_message_id"] = strings.TrimSpace(resp.LogicalMessageID)
	}
	if len(resp.Supersedes) > 0 {
		data["supersedes"] = append([]string(nil), resp.Supersedes...)
	}
	if messageData := chatResponseMessageData(resp); len(messageData) > 0 {
		data["message_data"] = messageData
	}
	return data
}

func chatResponseMessageData(resp ChatResponse) map[string]any {
	if resp.MessageKind != "proposal" && !resp.NeedsConfirmation && len(resp.InteractionRequests) == 0 {
		return nil
	}
	data := map[string]any{
		"schema_version":     "vit.message_data.v1",
		"needs_confirmation": resp.NeedsConfirmation,
		"plan_id":            strings.TrimSpace(resp.PlanID),
		"preview":            strings.TrimSpace(resp.Preview),
		"workflow":           strings.TrimSpace(resp.Workflow),
	}
	if resp.ProposalPresentation != nil {
		data["proposal_presentation"] = resp.ProposalPresentation
	}
	if len(resp.WorkflowData) > 0 {
		data["workflow_data"] = resp.WorkflowData
	}
	if len(resp.InteractionRequests) > 0 {
		data["interaction_requests"] = resp.InteractionRequests
	}
	return data
}

func syncChatResponseMessageIdentityFromHistory(resp *ChatResponse) {
	if resp == nil || strings.TrimSpace(resp.LogicalMessageID) != "" {
		return
	}
	rows := dictionaryRowsFromAny(resp.ProjectHistory["conversation_messages"])
	expected := strings.TrimSpace(resp.Reply)
	for index := len(rows) - 1; index >= 0; index-- {
		row := rows[index]
		role := strings.ToLower(strings.TrimSpace(firstNonEmpty(cleanContextText(row["role"]), cleanContextText(row["kind"]))))
		if role != "assistant" && role != "vit" {
			continue
		}
		content := strings.TrimSpace(firstNonEmpty(cleanContextText(row["content"]), cleanContextText(row["text"]), cleanContextText(row["text_preview"])))
		if expected != "" && content != expected {
			continue
		}
		resp.LogicalMessageID = firstNonEmpty(cleanContextText(row["logical_message_id"]), cleanContextText(row["node_id"]), cleanContextText(row["id"]))
		return
	}
}

type ConfirmRequest struct {
	PlanID   string `json:"plan_id"`
	Decision string `json:"decision"`
}

type AgentInteractionRequest struct {
	ID             string                   `json:"id"`
	Kind           string                   `json:"kind"`
	Source         string                   `json:"source,omitempty"`
	Workflow       string                   `json:"workflow,omitempty"`
	Stage          string                   `json:"stage,omitempty"`
	Title          string                   `json:"title,omitempty"`
	Body           string                   `json:"body,omitempty"`
	Status         string                   `json:"status,omitempty"`
	ConversationID string                   `json:"conversation_id,omitempty"`
	GoalID         string                   `json:"goal_id,omitempty"`
	RunID          string                   `json:"run_id,omitempty"`
	Questions      []AgentInteractionField  `json:"questions,omitempty"`
	Fields         []AgentInteractionField  `json:"fields,omitempty"`
	ReviewItems    []AgentInteractionReview `json:"review_items,omitempty"`
	Payload        map[string]any           `json:"payload,omitempty"`
	Actions        []AgentInteractionAction `json:"actions,omitempty"`
	PlanID         string                   `json:"plan_id,omitempty"`
	Type           string                   `json:"type,omitempty"`
	Data           map[string]any           `json:"data,omitempty"`
}

type AgentInteractionAction struct {
	ID          string         `json:"id"`
	Label       string         `json:"label"`
	Style       string         `json:"style,omitempty"`
	Description string         `json:"description,omitempty"`
	Value       map[string]any `json:"value,omitempty"`
	Recommended bool           `json:"recommended,omitempty"`
}

type AgentInteractionField struct {
	ID          string           `json:"id"`
	Label       string           `json:"label,omitempty"`
	Kind        string           `json:"kind,omitempty"`
	Required    bool             `json:"required,omitempty"`
	Value       any              `json:"value,omitempty"`
	Options     []map[string]any `json:"options,omitempty"`
	Description string           `json:"description,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Payload     map[string]any   `json:"payload,omitempty"`
}

type AgentInteractionReview struct {
	ID      string         `json:"id"`
	Title   string         `json:"title,omitempty"`
	Body    string         `json:"body,omitempty"`
	Status  string         `json:"status,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

type PendingInteraction struct {
	ID             string         `json:"id"`
	CreatedAt      time.Time      `json:"created_at"`
	Kind           string         `json:"kind"`
	Source         string         `json:"source,omitempty"`
	Workflow       string         `json:"workflow,omitempty"`
	Stage          string         `json:"stage,omitempty"`
	PlanID         string         `json:"plan_id,omitempty"`
	ConversationID string         `json:"conversation_id,omitempty"`
	GoalID         string         `json:"goal_id,omitempty"`
	RunID          string         `json:"run_id,omitempty"`
	RequestContext map[string]any `json:"request_context,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	Type           string         `json:"type,omitempty"`
	Data           map[string]any `json:"data,omitempty"`
}

type InteractionRespondRequest struct {
	InteractionID string         `json:"interaction_id"`
	Decision      string         `json:"decision,omitempty"`
	ActionID      string         `json:"action_id,omitempty"`
	Payload       map[string]any `json:"payload,omitempty"`
}

type ConfigResponse struct {
	Status       string              `json:"status"`
	Path         string              `json:"path"`
	Config       config.EngineConfig `json:"config"`
	HasAPIKey    bool                `json:"hasApiKey"`
	RouteAPIKeys map[string]bool     `json:"routeApiKeys,omitempty"`
}

type modelEnvelope struct {
	Reply    string           `json:"reply"`
	Commands []map[string]any `json:"commands"`
}

const (
	agentModeDefault = "default"
	agentModePlan    = "plan"
	agentModeGoal    = "goal"
)

var devToolSmokeNames = []string{
	"project.undo_state",
	"project.snapshot_export",
	"version.checkpoint",
	"workspace.grep",
	"plugin.semantic_search",
	"web.fetch",
	"shell.run",
}

func New(kernelClient *kernel.Client, shadowProject *shadow.Project, logger *logx.Logger) *Server {
	orchestrationRuntime := orchestrationruntime.New()
	if storePath := orchestration.DefaultFileStorePath(); storePath != "" {
		if store, err := orchestration.NewFileStore(storePath); err == nil {
			orchestrationRuntime = orchestrationruntime.NewWithStore(store)
		} else if logger != nil {
			logger.Warn("[orchestration] persistent store unavailable path=%s error=%v; using memory store", storePath, err)
		}
	}
	server := &Server{
		kernel:                           kernelClient,
		auditionKernel:                   kernelClient,
		shadow:                           shadowProject,
		llm:                              &llm.Client{},
		tutorSim:                         newTutorSimRuntime(),
		logger:                           logger,
		harness:                          harness.New(kernelClient, shadowProject, logger),
		prefixAssembler:                  promptruntime.NewPrefixService(),
		startedAt:                        time.Now(),
		conversations:                    map[string][]llm.Message{},
		pending:                          map[string]PendingPlan{},
		interactions:                     map[string]PendingInteraction{},
		interactionTombstones:            map[string]retiredInteraction{},
		continuationCancelLogSeen:        map[string]string{},
		mixSessions:                      map[string]MixSession{},
		goalContinuations:                map[string]agentloop.Continuation{},
		durableContinuations:             map[string]DurableContinuation{},
		capabilityRoutes:                 map[string]CapabilityRouteRecord{},
		processorSelections:              map[string]ProcessorSelectionRecord{},
		schedulerWake:                    make(chan struct{}, 1),
		schedulerDone:                    make(chan struct{}),
		schedulerOwner:                   "scheduler_" + randomID(),
		continuationLease:                continuationLeaseDuration,
		conversationGoals:                map[string]string{},
		conversationMemory:               map[string]agentloop.ExecutionMemory{},
		pendingMixTicks:                  map[string]agentloop.PendingMixTickCandidate{},
		pendingAutomationChoreos:         map[string]*automationChoreoCandidate{},
		lastAutomationChoreos:            map[string]automationChoreoCandidate{},
		mixTickAuditions:                 map[string]*mixTickAuditionRecord{},
		semanticDynamicAuditions:         map[string]*semanticDynamicAuditionRecord{},
		pendingTreatments:                map[string]agentloop.MixTreatmentPending{},
		freeStateLoops:                   map[string]freeStateReasoningLoop{},
		authorityMode:                    authorityModeManual,
		audioClosures:                    audioclosure.NewMemoryStore(),
		controllerOwners:                 orchestrationcontroller.NewRegistry(),
		pendingManager:                   pendingmanager.NewMemoryManager(),
		orchestrationRuntime:             orchestrationRuntime,
		uiContext:                        map[string]any{},
		events:                           map[string][]AgentEvent{},
		eventSeq:                         map[string]int64{},
		eqOperations:                     map[string]eqOperationRecord{},
		processorCertificationJobs:       map[string]processorCertificationJob{},
		processorCertificationLoadTokens: map[string]processorCertificationLoadAuthorization{},
	}
	server.schedulerCtx, server.schedulerCancel = context.WithCancel(context.Background())
	server.auditionCandidateDriver = &serverAuditionCandidateProjectDriver{server: server}
	// 609-D/609-F：装配段抽成可测函数——来源开关 VIT_LESSON_ASSEMBLY_SOURCE
	// （609-F 起缺省 design=v3 设计源主产物；document 显式开启=旧包/回退诊断路径）。
	// 装配失败=空装配（不回落文档/缺省课程）：start 503 course_unavailable
	// 如实显形，禁止静默骑旧路径。
	assemblyInputs := lessonAssemblyInputs()
	assembly := server.lessonAssembly(assemblyInputs)
	server.lessonRun = newLessonRunEngine(assemblyInputs, server.logger, server.lessonPresetRunner(), server.lessonTempoReader(), assembly)
	// FIX-PRACTICE-AUDITION-ADVANCE-1：切步/提交推进前停止试听（answer/course/material
	// 共用 transport）——引擎在进入新步前调 Server.StopAuditionsForAdvance（含 click 恢复）。
	server.lessonRun.SetAuditionStopper(server)
	// 532/556/566：三组内容注入（document=课程文档 teach/exercise/answer 块；
	// design=装配桥按 v3 设计源装配）；空表=不注入，既有行为零变化（面板缺省口径）。
	if len(assembly.TeachBodies) > 0 {
		server.lessonRun.SetTeachBodies(assembly.TeachBodies)
	}
	if len(assembly.ExerciseBodies) > 0 {
		server.lessonRun.SetExerciseBodies(assembly.ExerciseBodies)
	}
	if len(assembly.AnswerBodies) > 0 {
		server.lessonRun.SetAnswerBodies(assembly.AnswerBodies)
	}
	// A-4 软条件评议（517）：引擎级单例注入；llm 缝或引擎配置不可得=不注入
	//（reviewer 保持 nil=seam_not_configured 诚实披露，与 PresetRunner 同型）。
	if reviewer := server.lessonSoftReviewer(); reviewer != nil {
		server.lessonRun.SetSoftReviewer(reviewer)
	}
	// 527 LESSON-FINALVERSION-1（D6 主管裁定：真 TrackNotesReader 归本卡接线）：
	// 答题轨权威读缝（lessonrender 经同一内核发送缝；显式修订 511「本卡不动」
	// 留白，顺带解堵 E4 practice 提交的生产读面）+ S19 成曲两版渲染缝。send
	// 未接=两者均不注入（既有 seam_not_configured 披露行为零变化）。
	if send := server.lessonKernelSendFunc(); send != nil {
		kernelSend := lessonrender.SendFunc(send) // 与 lessonpreset.SendFunc 同形（显式换型）
		server.lessonRun.SetNotesReader(lessonrender.NewAnswerTrackReader(kernelSend))
		// 562：答题片段行读缝（GET /agent/lesson/answer_clip 的数据源）——同一
		// reader 同一条 send 缝（AnswerTrackClips 只读 get_project_state）。
		server.lessonRun.SetClipReader(lessonrender.NewAnswerTrackReader(kernelSend))
		// FIX-S19-YUE2-SINGLE-1：S19 成曲改 YuE2 单版生成（学员八小节→ABC→
		// gen.generate yue-local→一条音频）；旧 lessonrender 两版路径不再装配
		//（代码/测试保留为历史实现）。provider 配置复用 genapi（不改用户配置）。
		server.lessonRun.SetVersionsRenderer(lessonrender.NewYueRenderer())
		// 532 E-2 窗缺口：E9 保存门（s20 close）生产侧此前未接 → close 恒
		// save_failed。生产实现=内核 save_project 命令面（同一条 send 缝）。
		server.lessonRun.SetSaver(lessonProjectSaver{send: send})
	}
	// The blocked-D1 boundary must stay visible in the agent log even when the
	// closure settlement projection buries the response Error (see
	// d1BlockedResponse).
	d1BlockedResponseLogger = func(conversationID, reason string) {
		if server.logger != nil {
			server.logger.Warn("[d1] execution blocked conversation=%s reason=%s", conversationID, reason)
		}
	}
	return server
}

// 516 LESSON-WIRING-1 三个内容 env 的缺省相对路径（产物形态，存在性门控）：
//   - bank：D-4 内容卡（519）目标产物 coord/lesson-designs/music-creation-unit2/
//     lessonbank/bank.yaml（未落盘=维持未注入，端点 503+bank_not_ready 披露）；
//   - corpus：**多卷**（见 lessonDefaultCorpusRels）——483 主体卷 + 505 v2 补充
//     卷（S1/S2/S4/S5/S9 主用材料的 catalog v2 对拍件）+ 烈士墓前卷（s1 等价题
//     材料）。519 内容卷引用了后两卷的材料，单读 483 卷必然三验拒绝
//     （bank_not_ready；532 E-2 窗首跑实证）；seed 读数卷是否并卷属
//     SEED-READINGS-1 主管待裁，缺省不并——避免潜在 id 重复把已就绪语料拖成
//     bank_not_ready；
//   - seed manifest：D-3 产物 coord/lesson-designs/music-creation-unit2/assets/
//     seed-midi-manifest.json。
const (
	lessonDefaultDocumentRel = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
	lessonDefaultBankRel     = "coord/lesson-designs/music-creation-unit2/lessonbank/bank.yaml"
	lessonDefaultReadingsRel = "coord/runs/LESSON-READINGS-1/readings.yaml"
	// 505 v2 补充读数卷（生产卷；505 的 testdata 副本仅供零栈测试，内容同源）。
	lessonDefaultCorpusV2Rel = "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-core-materials.readings.yaml"
	// 烈士墓前读数卷（s1 等价题材料 pitch-repeat-lieshimuqian）。
	lessonDefaultCorpusLieShiRel = "coord/lesson-designs/music-creation-unit2/lessonbank/unit2-lieshimuqian.readings.yaml"
	lessonDefaultManifestRel     = "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json"
	// 609-D v3：设计源缺省相对路径（VIT_LESSON_DESIGN_PATH 可覆盖；装配来源
	// 缺省仍为 document，design 只在测试/真栈腿显式打开）。
	lessonDefaultDesignRel = "coord/lesson-designs/music-creation-unit2/design.v2.yaml"
)

// lessonDefaultCorpusRels 是缺省语料的加载顺序（先主体卷，后补充卷）。
var lessonDefaultCorpusRels = []string{
	lessonDefaultReadingsRel,
	lessonDefaultCorpusV2Rel,
	lessonDefaultCorpusLieShiRel,
}

// lessonDefaultVersionBPreset 是 S19 版本 B 音色的 D4 冻结候选（459 转写候选
// EP 1，Surge XT 工厂 Keys 族；机器安装路径）。env VIT_LESSON_VERSION_B_PRESET
// 显式值永远原样优先（真栈腿 fixture 注入缝）；文件不在=渲染缝按
// seam_not_configured 如实披露（不静默回落）。
const lessonDefaultVersionBPreset = `C:/ProgramData/Surge XT/patches_factory/Keys/EP 1.fxp`

func lessonVersionBPresetPath() string {
	if v := strings.TrimSpace(os.Getenv("VIT_LESSON_VERSION_B_PRESET")); v != "" {
		return v
	}
	return lessonDefaultVersionBPreset
}

// lessonAssemblyInputs 解析装配输入（文档/设计源/题库/语料/seed/preset 路径锚；
// 609-D 装配段抽函数）。存在性门控与 516/530/592 口径逐项不变：env 显式值原样
// 优先；缺省相对路径经 defaultLessonAssetPath 存在性门控（缺失=空串，调用侧
// 维持未注入/如实披露）。
func lessonAssemblyInputs() legameassembly.Inputs {
	corpusPaths := filepath.SplitList(os.Getenv("VIT_LESSON_CORPUS_PATHS"))
	if len(corpusPaths) == 0 {
		corpusPaths = defaultLessonCorpusPaths()
	}
	return legameassembly.Inputs{
		DocumentPath:     resolveLessonPathEnv(os.Getenv("VIT_LESSON_DOCUMENT_PATH"), lessonDefaultDocumentRel),
		DesignPath:       resolveLessonPathEnv(os.Getenv("VIT_LESSON_DESIGN_PATH"), lessonDefaultDesignRel),
		BankPath:         resolveLessonPathEnv(os.Getenv("VIT_LESSON_BANK_PATH"), lessonDefaultBankRel),
		CorpusPaths:      corpusPaths,
		SeedManifestPath: resolveLessonPathEnv(os.Getenv("VIT_LESSON_SEED_MANIFEST"), lessonDefaultManifestRel),
		VersionBPreset:   lessonVersionBPresetPath(),
	}
}

// newLessonRunEngineFromEnv 按 env 注入课程引擎的内容缝与预置缝（D-4 未就绪
// 时 bank 未注入，引擎以 bank_not_ready 如实披露、课不可启动——契约 §4.1）：
//   - VIT_LESSON_BANK_PATH：题库文件（lessonbank 三验）；
//   - VIT_LESSON_CORPUS_PATHS：读数语料（os.PathListSeparator 分隔）；
//   - VIT_LESSON_SEED_MANIFEST：D-3 seed manifest（practice2/3 参照音符）。
//
// 缺省解析（516 接线）：对应 env 未设（或空）时取缺省相对路径，经
// defaultLessonAssetPath 存在性门控后注入；文件不在=维持空注入，既有
// 「D-4 未就绪→bank_not_ready」披露行为零变化。env 显式值永远原样优先。
// 本入口= lessonAssemblyInputs + newLessonRunEngine 的组合（不含三组内容与
// 课程配置覆盖），测试/既有回执沿用；生产 New() 走同一组函数。
func newLessonRunEngineFromEnv(logger *logx.Logger, presets lessonrun.PresetRunner, tempo ...lessonrun.TempoReader) *lessonrun.Engine {
	var tempoReader lessonrun.TempoReader
	if len(tempo) > 0 {
		tempoReader = tempo[0]
	}
	return newLessonRunEngine(lessonAssemblyInputs(), logger, presets, tempoReader, nil)
}

// newLessonRunEngine 由装配输入与装配产物构造课程引擎（609-D 装配段抽函数）：
//   - 内容缝（bank/corpus/seed manifest 引用）沿用 lessonAssemblyInputs 解析结果；
//   - 课程配置：**两种来源都注入装配产物 assembly.Course**（621 S6：引擎不再回落
//     缺省课程；document=AssembleFromDocument 的桥课程，design=设计源装配课程），
//     题目绑定随课程注入；装配不可用（Course nil/无 steps）=显式空课程，由
//     handleLessonStart 前置检查 course_unavailable 拒绝，不得据此开课；
//   - PresetRunner/TempoReader 由调用侧注入（与 516/522 同口径）。
func newLessonRunEngine(inputs legameassembly.Inputs, logger *logx.Logger, presets lessonrun.PresetRunner, tempo lessonrun.TempoReader, assembly *legameassembly.Assembly) *lessonrun.Engine {
	var refs lessonrun.ReferenceNotesFunc
	if inputs.SeedManifestPath != "" {
		if loader, err := lessonrun.LoadSeedManifestReferences(inputs.SeedManifestPath); err == nil {
			refs = loader
		} else if logger != nil {
			logger.Warn("[lesson] seed manifest unavailable path=%s error=%v", inputs.SeedManifestPath, err)
		}
	}
	opts := lessonrun.Options{
		BankPath:    inputs.BankPath,
		CorpusPaths: inputs.CorpusPaths,
		References:  refs,
		Presets:     presets,
		TempoReader: tempo,
	}
	// FIX-PRACTICE2-SEED-1：预置缝若同时实现答题轨自动预置（lessonpreset 适配器
	// RunPresetRunner），一并注入——真栈进入 s17 时 answer_seed 才真正落轨；
	// 未实现=引擎在该步 fail-honest（seam_not_configured），不静默跳过预置。
	if seeder, ok := presets.(lessonrun.AnswerSeeder); ok {
		opts.AnswerSeeder = seeder
	}
	if assembly != nil {
		// 621 S6：document/design 同口径——课程配置一律来自装配桥产物；绝不把
		// Course 留空（留空=引擎构造错误 course_unavailable，不回落缺省课程）。
		// 装配不可用（Course nil/无 steps）=显式空课程，由 handleLessonStart
		// 前置检查 course_unavailable 拒绝；不得据此开课。
		course := assembly.Course
		if course == nil || len(course.Steps) == 0 {
			course = &lessonrun.CourseConfig{LessonID: assembly.LessonID}
		} else if len(assembly.Bindings) > 0 {
			course = course.WithQuestionBindings(assembly.Bindings)
		}
		opts.Course = course
	}
	return lessonrun.NewEngine(opts)
}

// lessonKernelSendFunc 返回课程预置脚本的内核发送缝（测试注入缝=
// lessonKernelSendOverride；生产=s.kernel.SendCommand 包装——eduJamKernelSendFunc
// 同型）。kernel 未接=返回 nil（装配侧不注入 PresetRunner，引擎保持
// preset_failed not-configured 的既有诚实披露）。
func (s *Server) lessonKernelSendFunc() lessonpreset.SendFunc {
	if s != nil && s.lessonKernelSendOverride != nil {
		return s.lessonKernelSendOverride
	}
	if s == nil || s.kernel == nil {
		return nil
	}
	return func(ctx context.Context, cmd map[string]any) (map[string]any, error) {
		reply, _, err := s.kernel.SendCommand(ctx, cmd)
		return reply, err
	}
}

// lessonPresetRunner 装配 A-5 预置缝（516）：lessonpreset 真实现经其薄适配层
// 满足 lessonrun.PresetRunner。内核发送缝未接=返回 nil。
func (s *Server) lessonPresetRunner() lessonrun.PresetRunner {
	send := s.lessonKernelSendFunc()
	if send == nil {
		return nil
	}
	return lessonpreset.NewRunPresetRunner(send)
}

// 装配来源开关：VIT_LESSON_ASSEMBLY_SOURCE 显式选择 design / document。
// 609-F 起缺省 = design（v3 设计源为课程入口与装配主产物；缺失/损坏=503
// course_unavailable）。document 仍可显式开启（旧包/回退诊断用，行为不变；
// 未知值=document 并出 W 级日志，不静默猜测）。
func lessonAssemblySource(logger *logx.Logger) string {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("VIT_LESSON_ASSEMBLY_SOURCE")))
	switch raw {
	case "", legameassembly.SourceDesign:
		return legameassembly.SourceDesign
	case legameassembly.SourceDocument:
		return legameassembly.SourceDocument
	default:
		if logger != nil {
			logger.Warn("[lesson] unknown VIT_LESSON_ASSEMBLY_SOURCE=%q; falling back to document source", raw)
		}
		return legameassembly.SourceDocument
	}
}

// lessonAssembly 按来源装配（609-D）：document=现行课程文档路径（零行为变化）；
// design=v3 设计源装配桥。design 装配失败/空课程=记录失败原因，start 前置检查据此
// 显式失败（course_unavailable）；绝不回落缺省课程/课程文档（fail-honest）。
func (s *Server) lessonAssembly(inputs legameassembly.Inputs) *legameassembly.Assembly {
	source := lessonAssemblySource(s.logger)
	s.lessonAssemblySrc = source
	s.lessonAssemblyReason = ""
	if source == legameassembly.SourceDesign {
		return s.lessonDesignAssembly(inputs)
	}
	assembly, err := legameassembly.AssembleFromDocument(inputs)
	if err != nil {
		s.lessonAssemblyReason = fmt.Sprintf("assembly source=document path=%s failed: %v", inputs.DocumentPath, err)
		if s.logger != nil {
			s.logger.Warn("[lesson] document assembly unavailable source=document path=%s error=%v", inputs.DocumentPath, err)
		}
		return &legameassembly.Assembly{Source: legameassembly.SourceDocument}
	}
	if assembly.Course == nil || len(assembly.Course.Steps) == 0 {
		s.lessonAssemblyReason = fmt.Sprintf("assembly source=document produced empty course path=%s", inputs.DocumentPath)
		if s.logger != nil {
			s.logger.Warn("[lesson] %s; lesson content stays empty (no fallback)", s.lessonAssemblyReason)
		}
		return &legameassembly.Assembly{Source: legameassembly.SourceDocument, LessonID: assembly.LessonID}
	}
	return assembly
}

// lessonDesignAssembly 走 v3 设计源装配桥（source=design 显式来源）：设计源缺失/
// 解析或校验失败/桥装配失败/空课程 = 记录 lessonAssemblyReason 并返回空装配
// （不回落）；成功=清空原因。
func (s *Server) lessonDesignAssembly(inputs legameassembly.Inputs) *legameassembly.Assembly {
	empty := &legameassembly.Assembly{Source: legameassembly.SourceDesign}
	fail := func(reason string) *legameassembly.Assembly {
		s.lessonAssemblyReason = reason
		if s.logger != nil {
			s.logger.Warn("[lesson] %s; lesson content stays empty (no fallback)", reason)
		}
		return empty
	}
	if inputs.DesignPath == "" {
		return fail("assembly source=design but design path unresolved")
	}
	data, err := os.ReadFile(inputs.DesignPath)
	if err != nil {
		return fail(fmt.Sprintf("assembly source=design read failed path=%s: %v", inputs.DesignPath, err))
	}
	design, report := legamedesign.Parse(data)
	if design == nil || report.HasErrors() {
		return fail(fmt.Sprintf("assembly source=design rejected path=%s: %s", inputs.DesignPath, lessonFirstErrorSummary(report)))
	}
	assembly, err := legameassembly.Assemble(design, inputs)
	if err != nil {
		return fail(fmt.Sprintf("assembly source=design bridge failed path=%s: %v", inputs.DesignPath, err))
	}
	if assembly.Course == nil || len(assembly.Course.Steps) == 0 {
		return fail(fmt.Sprintf("assembly source=design produced empty course path=%s", inputs.DesignPath))
	}
	if s.logger != nil {
		s.logger.Info("[lesson] assembly source=design path=%s lesson_id=%s", inputs.DesignPath, assembly.LessonID)
	}
	return assembly
}

// lessonFirstErrorSummary 取校验报告首条 E 的可读摘要（HTTP 消息带原因、不塞整份报告）。
func lessonFirstErrorSummary(report *legamedesign.Report) string {
	if report == nil {
		return "nil report"
	}
	if errs := report.Errors(); len(errs) > 0 {
		return errs[0].String()
	}
	return report.String()
}

// lessonCourseUnavailable 报告本次装配是否因来源失败/空课程而不可用（621 S6：
// document/design 同口径——引擎不再回落缺省课程，start 必须显式失败）。
func (s *Server) lessonCourseUnavailable() bool {
	if s == nil {
		return false
	}
	return s.lessonAssemblyReason != ""
}

// lessonProjectSaver 是 E9 保存门（s20 close）的生产实现（532 E-2 窗缺口：
// 装配侧此前未注入 Saver，生产栈 close 恒 save_failed）。保存=内核既有
// save_project 命令面（与 UI 保存同一条路径），失败原样上抛由引擎映射
// save_failed——不假装完成、不重试伪装。
type lessonProjectSaver struct {
	send lessonpreset.SendFunc
}

func (s lessonProjectSaver) SaveProject(lessonrun.PresetTarget) error {
	if s.send == nil {
		return errors.New("project saver: kernel send seam unavailable")
	}
	reply, err := s.send(context.Background(), map[string]any{"cmd": "save_project"})
	if err != nil {
		return fmt.Errorf("save_project: %w", err)
	}
	status := strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"])))
	if status != "ok" && status != "success" {
		return fmt.Errorf("save_project failed: %v", reply["message"])
	}
	return nil
}

// lessonTempoReader 装配工程运行时速度读缝（522 LOOPTEMPO-1）：lessonpreset
// 真实现经同一内核发送缝（与 PresetRunner 同源）。缝未接=返回 nil（引擎保持
// 「loop 拒配 fail-closed」的既有诚实披露）。
func (s *Server) lessonTempoReader() lessonrun.TempoReader {
	send := s.lessonKernelSendFunc()
	if send == nil {
		return nil
	}
	return lessonpreset.NewTempoReader(send)
}

// lessonSoftReviewer 装配 A-4 软条件评议缝（517 SOFTREVIEW-1）：Completer=
// server 既有 llm 客户端（b4_eq_planner.go 的 CompleteRequest 同缝）；Config
// 取 automationClarifyHandoffEngine 同型的存在性解析（缺失/不完整=不注入）。
// Source 用 lessonrun 缺省、ConversationID 留空（引擎级单例；结构体注释明示
// 可空；按会话维度属后续评审端点卡）。
func (s *Server) lessonSoftReviewer() lessonrun.SoftReviewer {
	if s == nil || s.llm == nil {
		return nil
	}
	cfg, ok := s.automationClarifyHandoffEngine()
	if !ok {
		return nil
	}
	return lessonrun.NewLLMSoftReviewer(lessonrun.SoftReviewOptions{
		Completer: s.llm,
		Config:    cfg,
	})
}

// resolveLessonPathEnv：env 显式值（含相对值）原样优先；未设/空→缺省相对
// 路径的存在性门控解析。
func resolveLessonPathEnv(envValue, defaultRel string) string {
	if p := strings.TrimSpace(envValue); p != "" {
		return p
	}
	return defaultLessonAssetPath(defaultRel)
}

// defaultLessonCorpusPaths 缺省读数语料（多卷；顺序见 lessonDefaultCorpusRels）。
// 每卷独立存在性门控：缺席的卷不注入，全部缺席=nil（调用侧维持「D-4 未就绪→
// bank_not_ready」的既有如实披露）。
func defaultLessonCorpusPaths() []string {
	var out []string
	for _, rel := range lessonDefaultCorpusRels {
		if p := defaultLessonAssetPath(rel); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// defaultLessonAssetPath 解析仓库相对缺省路径：从 cwd 与可执行目录两个锚点
// 依次向上回溯（到卷根自然收敛），首个存在的常规文件胜出；全部不存在=返回
// ""（调用侧维持未注入语义）。env 显式值不走本函数，不做猜测式改写。
func defaultLessonAssetPath(rel string) string {
	for _, anchor := range lessonAnchorDirs() {
		for dir := anchor; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, rel)
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				return candidate
			}
			if parent := filepath.Dir(dir); parent == dir {
				break
			}
		}
	}
	return ""
}

// lessonAnchorDirs 缺省解析锚点：进程 cwd（VitShell/烟测脚本从仓库根或其子
// 目录拉起 agent 的常规形态）与可执行文件目录（bin/VitAgent.exe 落仓库内时）。
func lessonAnchorDirs() []string {
	var anchors []string
	if wd, err := os.Getwd(); err == nil && wd != "" {
		anchors = append(anchors, wd)
	}
	if exe, err := os.Executable(); err == nil {
		if dir := filepath.Dir(exe); dir != "" {
			anchors = append(anchors, dir)
		}
	}
	return anchors
}

/* ---------------------------------------------------------------------- */
/* 511 LESSONRUN-1：/agent/lesson/* 端点（契约 §3；入参带 project_path +     */
/* project_uuid，存储路径由引擎经 projectstore.Resolve 派生——A13 隔离键）。   */
/* ---------------------------------------------------------------------- */

// lessonErrorStatus 把契约错误码映射到 HTTP 状态（形状契约不锁状态码，
// 语义：输入错=400、无会话/门守卫/冲突=409、缺失=404、完整性=422、
// 题库未就绪/缝未注入=503、执行失败=500）。
func lessonErrorStatus(code string) int {
	switch code {
	case lessonrun.ErrCodeInvalidInput:
		return http.StatusBadRequest
	case lessonrun.ErrCodeNoSession, lessonrun.ErrCodeProjectMismatch, lessonrun.ErrCodeBlockedByGate,
		lessonrun.ErrCodeStepNotDone, lessonrun.ErrCodeReviewModeNoSubmit, lessonrun.ErrCodeNotActiveStep,
		lessonrun.ErrCodeLessonComplete, lessonrun.ErrCodeAuditionStopFailed:
		return http.StatusConflict
	case lessonrun.ErrCodeStepNotFound, lessonrun.ErrCodeSnapshotMissing:
		return http.StatusNotFound
	case lessonrun.ErrCodeBankIntegrity, lessonrun.ErrCodeSchemaUnsupported:
		return http.StatusUnprocessableEntity
	case lessonrun.ErrCodeBankNotReady, lessonrun.ErrCodeSeamNotConfigured, lessonrun.ErrCodeReferenceMissing,
		lessonrun.ErrCodeYueEngineUnavailable:
		return http.StatusServiceUnavailable
	case lessonrun.ErrCodePresetFailed, lessonrun.ErrCodeSaveFailed,
		lessonrun.ErrCodeYueGenerationFailed, lessonrun.ErrCodeYueParseError:
		return http.StatusInternalServerError
	// FIX-S19-YUE2-SINGLE-1 additive（S19 单版 YuE2）：取消=冲突态；超时=504。
	case lessonrun.ErrCodeVersionsCancelled:
		return http.StatusConflict
	case lessonrun.ErrCodeYueTimeout:
		return http.StatusGatewayTimeout
	// 527 additive（契约 §5 失败诚实闭集的 HTTP 映射）。
	// FIX-S19-YUE2-SERVICING-1：源空=当前状态没有可生成的八小节（409 冲突态，
	// message 由引擎给可操作文案「先完成 s18 写作」），不再用笼统 422。
	case lessonrun.ErrCodeVersionsSourceEmpty:
		return http.StatusConflict
	case lessonrun.ErrCodeVersionsRenderTimeout:
		return http.StatusGatewayTimeout
	case lessonrun.ErrCodeVersionsRenderFailed, lessonrun.ErrCodeVersionsTeardownIncomplete:
		return http.StatusInternalServerError
	}
	return http.StatusInternalServerError
}

// writeLessonError 输出统一错误封套（{ok:false, error:{code,message}}）。
func writeLessonError(w http.ResponseWriter, err error) {
	var e *lessonrun.Error
	if errors.As(err, &e) {
		writeJSON(w, lessonErrorStatus(e.Code), map[string]any{
			"ok":    false,
			"error": map[string]any{"code": e.Code, "message": e.Message},
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"ok":    false,
		"error": map[string]any{"code": "internal", "message": err.Error()},
	})
}

// lessonEngine 守门：引擎未配置=503 诚实披露（不打哑炮）。
func (s *Server) lessonEngine(w http.ResponseWriter) *lessonrun.Engine {
	if s.lessonRun == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"error": map[string]any{"code": lessonrun.ErrCodeSeamNotConfigured, "message": "lesson engine not configured"},
		})
		return nil
	}
	return s.lessonRun
}

type lessonProjectRequest struct {
	ProjectPath    string `json:"project_path"`
	ProjectUUID    string `json:"project_uuid"`
	ConversationID string `json:"conversation_id"`
}

// lessonCourseUnavailableCode 是 design 来源装配不可用时的稳定失败码（609-D 负对照修复）：
// start 显式失败并带原因（来源路径 + 读/解析/桥错误摘要），不回落缺省课程。
const lessonCourseUnavailableCode = "course_unavailable"

// handleLessonStart 实现 POST /agent/lesson/start（E1：A1 预置+幂等恢复）。
func (s *Server) handleLessonStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	// 609-D：design 来源装配失败/空课程 → start 显式失败（course_unavailable + 原因），
	// 不得用 nil Course 调引擎、不得回落课程文档/缺省课程（真栈负对照缺陷修复）。
	if s.lessonCourseUnavailable() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok": false,
			"error": map[string]any{
				"code":    lessonCourseUnavailableCode,
				"message": "lesson course unavailable: " + s.lessonAssemblyReason,
			},
		})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.Start(req.ProjectPath, req.ProjectUUID, req.ConversationID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：resumed start 会重放 A2（click 已按当前步设定）→
	// 记 click 真值；fresh start 只跑 A1（未设 click）→ 标记未知，等 enter_step 再记。
	if receipt.Resumed && receipt.Session != nil {
		for i := range receipt.Session.Steps {
			if receipt.Session.Steps[i].StepID == receipt.Session.CurrentStepID {
				s.rememberLessonStepClick(receipt.Session.Steps[i].ClickEnabled)
				break
			}
		}
	} else {
		s.forgetLessonStepClick()
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonEnterStepRequest struct {
	lessonProjectRequest
	StepID string `json:"step_id"`
	Mode   string `json:"mode"`
}

// handleLessonEnterStep 实现 POST /agent/lesson/enter_step（E2：A2 预置+导航守卫）。
func (s *Server) handleLessonEnterStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonEnterStepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.EnterStep(req.ProjectPath, req.ProjectUUID, req.StepID, req.Mode)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	// FIX-PRACTICE-AUDITION-ADVANCE-1：enter_step 已由 A2 按该步 click_enabled 设定
	// click——记真值，供试听启停时的「关 click/恢复」使用。
	s.rememberLessonStepClick(receipt.Step.ClickEnabled)
	// LESSON-LLM-OPENER-1：满足门槛时 additive 附 "opener"（HTTP 层注入，不改
	// lessonrun 类型）；失败/关闭逐字返回原回执。
	writeJSON(w, http.StatusOK, s.lessonEnterStepReceipt(r.Context(), req, receipt))
}

type lessonSubmitAnswerRequest struct {
	lessonProjectRequest
	StepID        string `json:"step_id,omitempty"`
	ChoiceKey     string `json:"choice_key,omitempty"`
	ClickOrdinals []int  `json:"click_ordinals,omitempty"`
}

// handleLessonSubmitAnswer 实现 POST /agent/lesson/submit_answer（E3：Q3–Q6）。
func (s *Server) handleLessonSubmitAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonSubmitAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.SubmitAnswer(req.ProjectPath, req.ProjectUUID, req.StepID, req.ChoiceKey, req.ClickOrdinals)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonSubmitPracticeRequest struct {
	lessonProjectRequest
	Phase       string `json:"phase"`
	Technique   string `json:"technique,omitempty"`
	Explanation string `json:"explanation,omitempty"`
}

// handleLessonSubmitPractice 实现 POST /agent/lesson/submit_practice（E4：
// A8 两步作答/S13–S18；notes 由引擎从答题轨权威读取）。
func (s *Server) handleLessonSubmitPractice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonSubmitPracticeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.SubmitPractice(req.ProjectPath, req.ProjectUUID, req.Phase, req.Technique, req.Explanation)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonProjectOnlyRequest struct {
	lessonProjectRequest
}

// lessonDecodeProjectOnly 解析只带工程身份的 POST 请求体。
func lessonDecodeProjectOnly(w http.ResponseWriter, r *http.Request) (projectPath, projectUUID string, ok bool) {
	var req lessonProjectOnlyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return "", "", false
	}
	return req.ProjectPath, req.ProjectUUID, true
}

// handleLessonHint 实现 POST /agent/lesson/hint（E5：Q4 提示复显）。
func (s *Server) handleLessonHint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	projectPath, projectUUID, ok := lessonDecodeProjectOnly(w, r)
	if !ok {
		return
	}
	receipt, err := engine.Hint(projectPath, projectUUID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonEquivalent 实现 POST /agent/lesson/equivalent（E6：Q5/Q6）。
func (s *Server) handleLessonEquivalent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	projectPath, projectUUID, ok := lessonDecodeProjectOnly(w, r)
	if !ok {
		return
	}
	receipt, err := engine.Equivalent(projectPath, projectUUID)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonContinueRequest struct {
	lessonProjectRequest
	ReviewID      string `json:"review_id,omitempty"`
	StudentChoice string `json:"student_choice,omitempty"`
}

// handleLessonContinue 实现 POST /agent/lesson/continue（E7：讲解跳过/A7 学生选择）。
func (s *Server) handleLessonContinue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonContinueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.Continue(req.ProjectPath, req.ProjectUUID, req.ReviewID, req.StudentChoice)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonPreferenceRequest struct {
	lessonProjectRequest
	Preferred string `json:"preferred"`
}

// handleLessonPreference 实现 POST /agent/lesson/preference（E8：S19）。
func (s *Server) handleLessonPreference(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonPreferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.Preference(req.ProjectPath, req.ProjectUUID, req.Preferred)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonCloseRequest struct {
	lessonProjectRequest
	ProjectName string `json:"project_name,omitempty"`
}

// handleLessonClose 实现 POST /agent/lesson/close（E9：S20 保存门+摘要）。
func (s *Server) handleLessonClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "POST required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	var req lessonCloseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := engine.Close(req.ProjectPath, req.ProjectUUID, req.ProjectName)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonSnapshots 实现 GET /agent/lesson/snapshots（E10：A9 回看列表）。
func (s *Server) handleLessonSnapshots(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	receipt, err := engine.Snapshots(r.URL.Query().Get("project_path"), r.URL.Query().Get("project_uuid"), r.URL.Query().Get("step_id"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonSnapshot 实现 GET /agent/lesson/snapshot（E11：快照渲染素材）。
func (s *Server) handleLessonSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	receipt, err := engine.Snapshot(r.URL.Query().Get("project_path"), r.URL.Query().Get("project_uuid"), r.URL.Query().Get("snapshot_id"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonSummary 实现 GET /agent/lesson/summary（E12：A11 派生摘要）。
func (s *Server) handleLessonSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	receipt, err := engine.Summary(r.URL.Query().Get("project_path"), r.URL.Query().Get("project_uuid"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	// Summary 是纯投影载荷（无内嵌封套），此处统一补 ok 封套。
	writeJSON(w, http.StatusOK, struct {
		lessonrun.Envelope
		*lessonrun.Summary
	}{lessonrun.Envelope{OK: true}, receipt})
}

// handleLessonState 实现 GET /agent/lesson/state（E13：A12 恢复读）。
func (s *Server) handleLessonState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	receipt, err := engine.State(r.URL.Query().Get("project_path"), r.URL.Query().Get("project_uuid"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonAnswerClip 实现 GET /agent/lesson/answer_clip（562：实践步答题
// 片段只读查询——引擎按步 AnswerTrack+JudgeWindow 从内核轨面找本题片段。刷新/
// 相位切换重进后 PracticeStep 绑定的数据源：影子 ui/state 片段行只有秒无拍键，
// 560 的按窗口挑片段在真实链路不可达。进入实践步时调用一次，不碰 ui/state 的
// 3 秒轮询热路径；found=false → 调用方落回「新建片段」占位，不猜 clip）。
func (s *Server) handleLessonAnswerClip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	query := r.URL.Query()
	receipt, err := engine.AnswerClip(query.Get("project_path"), query.Get("project_uuid"), query.Get("step_id"))
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleLessonMaterialScore 实现 GET /agent/lesson/material_score（E14：材料
// 片段读数读回——520 契约 §8-G1 additive，只读零内核 mutation；音符序=
// lessonbank SegmentNotes 序，与复算 click_ordinals 同源，1 基）。
func (s *Server) handleLessonMaterialScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	engine := s.lessonEngine(w)
	if engine == nil {
		return
	}
	query := r.URL.Query()
	firstBar, errFirst := strconv.Atoi(strings.TrimSpace(query.Get("first_bar")))
	lastBar, errLast := strconv.Atoi(strings.TrimSpace(query.Get("last_bar")))
	if errFirst != nil || errLast != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "first_bar/last_bar must be integers"}})
		return
	}
	receipt, err := engine.MaterialScore(query.Get("project_path"), query.Get("project_uuid"), query.Get("ref"), firstBar, lastBar)
	if err != nil {
		writeLessonError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

/* ---------------------------------------------------------------------- */
/* LESSON-DOC-LOAD-1：/agent/lesson/document/* 三端点（status/load/create）。  */
/* 文档=乐局工程唯一权威（decisions/2026-11-26-lesson-as-level-document.md）；*/
/* 校验/绑定/建工程用例在 internal/lessondoc，本处只做 HTTP 解码与错误码映射。 */
/* 不改 /agent/lesson/* 既有端点行为（课程引擎零改动）。                      */
/* ---------------------------------------------------------------------- */

// lessonDocumentErrorStatus 把 lessondoc 错误码映射到 HTTP 状态（语义与
// lessonErrorStatus 同族：输入错=400、缺文件=404、已存在/冲突=409、文档不合法
// /题库完整性=422、缝未注入=503、执行失败=500）。
func lessonDocumentErrorStatus(code string) int {
	switch code {
	case lessondoc.ErrCodeInvalidInput:
		return http.StatusBadRequest
	case lessondoc.ErrCodeDocumentMissing:
		return http.StatusNotFound
	case lessondoc.ErrCodeProjectExists:
		return http.StatusConflict
	case lessondoc.ErrCodeSchemaUnsupported, lessondoc.ErrCodeInvalidDocument, lessondoc.ErrCodeBankIntegrity:
		return http.StatusUnprocessableEntity
	case lessondoc.ErrCodeSeamNotConfigured:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

// writeLessonDocumentError 输出统一错误封套（{ok:false, error:{code,message,
// problems?}}——problems 逐项披露，不吞）。
func writeLessonDocumentError(w http.ResponseWriter, err error) {
	var lessonErr *lessondoc.Error
	if errors.As(err, &lessonErr) {
		body := map[string]any{
			"ok":    false,
			"error": map[string]any{"code": lessonErr.Code, "message": lessonErr.Message},
		}
		if len(lessonErr.Problems) > 0 {
			body["error"].(map[string]any)["problems"] = lessonErr.Problems
		}
		writeJSON(w, lessonDocumentErrorStatus(lessonErr.Code), body)
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"ok":    false,
		"error": map[string]any{"code": "internal", "message": err.Error()},
	})
}

// lessonDocumentService 装配乐局文档服务（建工程缝来自内核发送缝；未接内核=
// create 端点 seam_not_configured 如实披露，status/load 不受影响）。
func (s *Server) lessonDocumentService() *lessondoc.Service {
	var creator lessondoc.ProjectCreator
	if send := s.lessonKernelSendFunc(); send != nil {
		creator = lessonDocKernelCreator{send: send}
	}
	return lessondoc.NewService(lessondoc.Options{Creator: creator})
}

// lessonDocKernelCreator 是 create 的建工程缝生产实现：内核既有 new_project
// （带 project_name 时）+ save_as_project 命令面（与 UI 保存同一条路径）；
// 失败原样上抛，不重试伪装。
type lessonDocKernelCreator struct {
	send lessonpreset.SendFunc
}

func (c lessonDocKernelCreator) CreateProject(ctx context.Context, req lessondoc.ProjectCreateRequest) (lessondoc.ProjectCreateResult, error) {
	if c.send == nil {
		return lessondoc.ProjectCreateResult{}, errors.New("kernel send seam unavailable")
	}
	sendErr := func(command string, err error) error {
		if err != nil {
			return fmt.Errorf("%s: %w", command, err)
		}
		return nil
	}
	if name := strings.TrimSpace(req.ProjectName); name != "" {
		reply, err := c.send(ctx, map[string]any{"cmd": "new_project", "project_name": name})
		if err := sendErr("new_project", err); err != nil {
			return lessondoc.ProjectCreateResult{}, err
		}
		if status := strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"]))); status == "error" {
			return lessondoc.ProjectCreateResult{}, fmt.Errorf("new_project failed: %s",
				strings.TrimSpace(fmt.Sprint(reply["message"])))
		}
	}
	reply, err := c.send(ctx, map[string]any{"cmd": "save_as_project", "file_path": req.TargetPath})
	if err := sendErr("save_as_project", err); err != nil {
		return lessondoc.ProjectCreateResult{}, err
	}
	if status := strings.ToLower(strings.TrimSpace(fmt.Sprint(reply["status"]))); status == "error" {
		return lessondoc.ProjectCreateResult{}, fmt.Errorf("save_as_project failed: %s",
			strings.TrimSpace(fmt.Sprint(reply["message"])))
	}
	return lessondoc.ProjectCreateResult{
		ProjectPath: strings.TrimSpace(fmt.Sprint(reply["project_path"])),
		ProjectUUID: strings.TrimSpace(fmt.Sprint(reply["project_uuid"])),
	}, nil
}

// handleLessonDocumentStatus 实现 GET /agent/lesson/document/status（未绑定=
// bound=false 正常态，不报错；绑定存在但文档变了=hash_match=false + problem）。
func (s *Server) handleLessonDocumentStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": lessondoc.ErrCodeInvalidInput, "message": "GET required"}})
		return
	}
	query := r.URL.Query()
	receipt, err := s.lessonDocumentService().Status(query.Get("project_path"), query.Get("project_uuid"))
	if err != nil {
		writeLessonDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonDocumentLoadRequest struct {
	ProjectPath  string `json:"project_path"`
	ProjectUUID  string `json:"project_uuid"`
	DocumentPath string `json:"document_path"`
}

// handleLessonDocumentLoad 实现 POST /agent/lesson/document/load（校验→绑定→
// 摘要；校验失败零写入）。
func (s *Server) handleLessonDocumentLoad(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": lessondoc.ErrCodeInvalidInput, "message": "POST required"}})
		return
	}
	var req lessonDocumentLoadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": lessondoc.ErrCodeInvalidInput, "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := s.lessonDocumentService().Load(req.ProjectPath, req.ProjectUUID, req.DocumentPath)
	if err != nil {
		writeLessonDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

type lessonDocumentCreateRequest struct {
	DocumentPath string `json:"document_path"`
	ProjectPath  string `json:"project_path"`
	ProjectName  string `json:"project_name"`
}

// handleLessonDocumentCreate 实现 POST /agent/lesson/document/create（校验→
// 建工程（内核 new_project/save_as_project 缝）→绑定→工程身份+摘要）。
func (s *Server) handleLessonDocumentCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": lessondoc.ErrCodeInvalidInput, "message": "POST required"}})
		return
	}
	var req lessonDocumentCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": lessondoc.ErrCodeInvalidInput, "message": "invalid JSON: " + err.Error()}})
		return
	}
	receipt, err := s.lessonDocumentService().Create(r.Context(), lessondoc.CreateRequest{
		DocumentPath: req.DocumentPath,
		ProjectPath:  req.ProjectPath,
		ProjectName:  req.ProjectName,
	})
	if err != nil {
		writeLessonDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

/* ---------------------------------------------------------------------- */
/* LESSON-TEACH-IMAGE-1：GET /agent/lesson/document/image（讲稿教材页图）。  */
/* 文档 teach.images[] 的登记面=白名单；解析/路径守卫/MIME 在 internal/     */
/* lessonimg，本端点只做查询串解码、状态码映射与字节写出。零内核、零写盘。  */
/* ---------------------------------------------------------------------- */

// lessonImageErrorStatus 把 lessonimg 错误码映射到 HTTP 状态（语义与
// lessonDocumentErrorStatus 同族：输入/越界=400、缺绑定/未登记/缺文件=404、
// 非图片=415、绑定不可读=500）。
func lessonImageErrorStatus(code string) int {
	switch code {
	case lessonimg.ErrCodeInvalidInput, lessonimg.ErrCodePathOutsideDocument:
		return http.StatusBadRequest
	case lessonimg.ErrCodeNotBound, lessonimg.ErrCodeDocumentUnavailable,
		lessonimg.ErrCodeNotRegistered, lessonimg.ErrCodeMissing:
		return http.StatusNotFound
	case lessonimg.ErrCodeUnsupportedType:
		return http.StatusUnsupportedMediaType
	}
	return http.StatusInternalServerError
}

// writeLessonImageError 输出统一错误封套（{ok:false, error:{code,message}}）。
// 非 lessonimg 错误只回泛化文案——原始 err 可能含宿主绝对路径。
func writeLessonImageError(w http.ResponseWriter, err error) {
	var imageErr *lessonimg.Error
	if errors.As(err, &imageErr) {
		writeJSON(w, lessonImageErrorStatus(imageErr.Code), map[string]any{
			"ok":    false,
			"error": map[string]any{"code": imageErr.Code, "message": imageErr.Message},
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"ok":    false,
		"error": map[string]any{"code": "internal", "message": "图片端点内部错误"},
	})
}

// handleLessonDocumentImage 实现 GET /agent/lesson/document/image
// ?project_path=&project_uuid=&file=（LESSON-TEACH-IMAGE-1）：只服务文档
// teach.images 登记过、清洗后仍在文档目录内的 png/jpg/jpeg/webp；成功=200 +
// Content-Type + 字节，其余一律 4xx JSON（fail-honest，不回绝对路径）。
func (s *Server) handleLessonDocumentImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": lessonimg.ErrCodeInvalidInput, "message": "GET required"}})
		return
	}
	query := r.URL.Query()
	image, err := lessonimg.Resolve(query.Get("project_path"), query.Get("project_uuid"), query.Get("file"))
	if err != nil {
		writeLessonImageError(w, err)
		return
	}
	w.Header().Set("Content-Type", image.MIME)
	w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
	// 教材图是宿主文件，内容可变：禁中间缓存，避免面板拿到旧页图。
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(image.Data)
}

// seedNativeProcessorAdmissions seeds the permanent load-only v2 attestation
// for every native family declared in the processor registry (GENSHELL-PCA-1
// 方案 B). The product host runs it once from Start, so test and embedded
// Server constructions never touch the real attestation store. Steady-state
// restarts are zero-write (a promoted record with the current bundle
// fingerprint short-circuits the seed); a missing bundle or store failure is
// an environment state that warns and never blocks agent startup.
func (s *Server) seedNativeProcessorAdmissions() {
	if s == nil {
		return
	}
	registry, err := processorregistry.Default()
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("[pca-native-seed] processor registry unavailable: %v", err)
		}
		return
	}
	store, err := processorattestation.NewStoreV2("")
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("[pca-native-seed] PCA v2 store unavailable: %v", err)
		}
		return
	}
	for _, entry := range registry.NativeSeeds() {
		bundlePath := expandNativeSeedBundlePath(entry.Fact.BundlePath)
		result, seedErr := processorattestation.SeedNativeLoadOnly(store, processorattestation.NativeSeedSpec{
			ProcessorFamily: entry.Family,
			BundlePath:      bundlePath,
			Identifier:      entry.Fact.Identifier,
			Name:            entry.Fact.Name,
			Manufacturer:    entry.Fact.Manufacturer,
			Format:          entry.Fact.Format,
		}, time.Now().UTC())
		if seedErr != nil {
			if s.logger != nil {
				s.logger.Warn("[pca-native-seed] family=%s bundle=%s seed failed: %v", entry.Family, bundlePath, seedErr)
			}
			continue
		}
		if s.logger != nil {
			s.logger.Info("[pca-native-seed] family=%s identifier=%s seeded=%t attestation=%s fingerprint=%s", entry.Family, entry.Fact.Identifier, result.Seeded, result.Attestation.AttestationID, result.Attestation.BinaryFingerprint)
		}
	}
}

// expandNativeSeedBundlePath expands a leading "~" of a registry-declared
// bundle path against the user home. No other shell syntax is supported; an
// unexpandable path is returned as-is so the seed reports the concrete error.
func expandNativeSeedBundlePath(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func (s *Server) HandleKernelTelemetry(event map[string]any) {
	if s == nil {
		return
	}
	if s.harness != nil {
		s.harness.IngestKernelTelemetry(event)
	}
	s.ingestAuditionTelemetry(event)
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/app", s.handleApp)
	mux.HandleFunc("/app/", s.handleApp)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/agent/runtime/status", s.handleRuntimeStatus)
	mux.HandleFunc("/agent/authority", s.handleAuthorityMode)
	mux.HandleFunc("/agent/turn/stop", s.handleTurnStop)
	mux.HandleFunc("/agent/events", s.handleAgentEvents)
	mux.HandleFunc("/agent/audition/status", s.handleAuditionStatus)
	mux.HandleFunc("/agent/audition/select", s.handleAuditionSelect)
	mux.HandleFunc("/agent/audition/stop", s.handleAuditionStop)
	mux.HandleFunc("/agent/audition/judgment", s.handleAuditionJudgment)
	mux.HandleFunc("/agent/audition/inspect_candidate", s.handleAuditionInspectCandidate)
	mux.HandleFunc("/agent/audition/apply_candidate", s.handleAuditionApplyCandidate)
	mux.HandleFunc("/agent/state", s.handleState)
	mux.HandleFunc("/agent/ui/state", s.handleUIState)
	mux.HandleFunc("/agent/ui/context", s.handleUIContext)
	mux.HandleFunc("/agent/chat", s.handleChat)
	mux.HandleFunc("/agent/tutor/start", s.handleTutorStart)
	mux.HandleFunc("/agent/tutor/status", s.handleTutorStatus)
	mux.HandleFunc("/agent/tutor/load_material", s.handleTutorLoadMaterial)
	mux.HandleFunc("/agent/tutor/material_score", s.handleTutorMaterialScore)
	// 511 LESSONRUN-1：模拟课课程流程引擎端点（契约
	// coord/runs/LESSONRUN-1/CONTRACT.md §3；只挂本 mux 白名单段，
	// 不进 goalrunner 白名单——那是 A-5 域）。
	mux.HandleFunc("/agent/lesson/start", s.handleLessonStart)
	mux.HandleFunc("/agent/lesson/enter_step", s.handleLessonEnterStep)
	mux.HandleFunc("/agent/lesson/submit_answer", s.handleLessonSubmitAnswer)
	mux.HandleFunc("/agent/lesson/submit_practice", s.handleLessonSubmitPractice)
	mux.HandleFunc("/agent/lesson/hint", s.handleLessonHint)
	mux.HandleFunc("/agent/lesson/equivalent", s.handleLessonEquivalent)
	mux.HandleFunc("/agent/lesson/continue", s.handleLessonContinue)
	mux.HandleFunc("/agent/lesson/preference", s.handleLessonPreference)
	mux.HandleFunc("/agent/lesson/close", s.handleLessonClose)
	mux.HandleFunc("/agent/lesson/snapshots", s.handleLessonSnapshots)
	mux.HandleFunc("/agent/lesson/snapshot", s.handleLessonSnapshot)
	mux.HandleFunc("/agent/lesson/summary", s.handleLessonSummary)
	mux.HandleFunc("/agent/lesson/state", s.handleLessonState)
	// 537 LEGAME-PERSONA-1：工程级画像读面（会话面问候门数据源；只读）。
	mux.HandleFunc("/agent/lesson/persona", s.handleLessonPersona)
	mux.HandleFunc("/agent/lesson/material_score", s.handleLessonMaterialScore)
	// 562 LESSON-ANSWER-CLIP-RELOAD-1：实践步答题片段只读查询（刷新/重进步后
	// 编辑器绑定的数据源；进步时调一次，不碰 ui/state 轮询热路径）。
	mux.HandleFunc("/agent/lesson/answer_clip", s.handleLessonAnswerClip)
	// LESSON-DOC-LOAD-1：乐局文档 status/load/create（不改既有 /agent/lesson/*
	// 端点行为；文档校验与绑定在 internal/lessondoc）。
	mux.HandleFunc("/agent/lesson/document/status", s.handleLessonDocumentStatus)
	mux.HandleFunc("/agent/lesson/document/load", s.handleLessonDocumentLoad)
	mux.HandleFunc("/agent/lesson/document/create", s.handleLessonDocumentCreate)
	// LESSON-TEACH-IMAGE-1：讲稿教材页图（文档 teach.images 登记面=白名单；
	// 只读单文件字节，解析/守卫/MIME 在 internal/lessonimg）。
	mux.HandleFunc("/agent/lesson/document/image", s.handleLessonDocumentImage)
	// 527 LESSON-FINALVERSION-1：S19 成曲两版（versions）面——status=只读就绪
	// 态披露（T10 呈现侧解禁信号）；prepare=显式「生成两版」（同步硬超时在
	// 渲染缝内执法；单飞守卫）。形状=冻结契约 coord/runs/LESSON-FINALVERSION-1/
	// CONTRACT.md §4；零 LLM、不进 goalrunner 白名单（511 挂线纪律同款）。
	mux.HandleFunc("/agent/lesson/versions/status", s.handleLessonVersionsStatus)
	mux.HandleFunc("/agent/lesson/versions/prepare", s.handleLessonVersionsPrepare)
	// FIX-S19-YUE2-SINGLE-1：取消在飞的 YuE2 单版生成（同步 prepare 的取消面）。
	mux.HandleFunc("/agent/lesson/versions/cancel", s.handleLessonVersionsCancel)
	// 518 LESSON-AUDITION-WIDGET-1：材料试听只读桥（443 material_score 形态——
	// 课程面板直连端点，非 /agent/invoke 工具面、非 chat 白名单），直连 510
	// 内核命令 audition.play/stop/status_material；零工程写路径。
	mux.HandleFunc("/agent/lesson/audition/play_material", s.handleMaterialAuditionPlay)
	mux.HandleFunc("/agent/lesson/audition/stop_material", s.handleMaterialAuditionStop)
	mux.HandleFunc("/agent/lesson/audition/status_material", s.handleMaterialAuditionStatus)
	// 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听切 DAW runtime（按 ref
	// 解析 MIDI/音频真实源 → auditionnode 装配轨/乐器 → transport；零 wav 面）。
	// 旧 *_material 端点保留 legacy（成曲两版 s19 对照；S4b 再切同轨 A/B）。
	mux.HandleFunc("/agent/lesson/audition/play_ref", s.handleCourseAuditionPlay)
	mux.HandleFunc("/agent/lesson/audition/stop_ref", s.handleCourseAuditionStop)
	mux.HandleFunc("/agent/lesson/audition/status_ref", s.handleCourseAuditionStatus)
	mux.HandleFunc("/agent/legame/audition/course", s.handleCourseAuditionPlay) // 卡面 legame 别名
	// 606 LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）：实践后返听答题轨 MIDI——课程面板直连
	// 端（非 /agent/invoke 工具面/非 chat 白名单）。试听=工程轨+乐器+FX+transport；
	// 全程零 start_render/零 audition.play_material。answer 走 Engine.AnswerClip 定位。
	mux.HandleFunc("/agent/legame/audition/answer", s.handleLegameAuditionAnswer)
	mux.HandleFunc("/agent/legame/audition/stop", s.handleLegameAuditionStop)
	mux.HandleFunc("/agent/legame/audition/status", s.handleLegameAuditionStatus)
	mux.HandleFunc("/agent/legame/audition/switch_fx", s.handleLegameAuditionSwitchFX)
	// 607 LEGAME-AUDITION-MATERIAL-RUNTIME-1（S3b）：材料/已有轨试听（消费 S2 侧车
	// vit.legame_audition_plan.v0；material_audio/material_midi/track；零 wav 面）。
	mux.HandleFunc("/agent/legame/audition/material", s.handleLegameAuditionMaterial)
	mux.HandleFunc("/agent/legame/audition/material/stop", s.handleLegameAuditionMaterialStop)
	mux.HandleFunc("/agent/legame/audition/material/status", s.handleLegameAuditionMaterialStatus)
	mux.HandleFunc("/agent/legame/audition/material/switch_fx", s.handleLegameAuditionMaterialSwitchFX)
	mux.HandleFunc("/agent/launcher/greeting", s.handleLauncherGreeting)
	mux.HandleFunc("/agent/launcher/recent-projects", s.handleLauncherRecentProjects)
	mux.HandleFunc("/agent/note/archive", s.handleNoteArchive)
	mux.HandleFunc("/agent/confirm", s.handleConfirm)
	mux.HandleFunc("/agent/interaction/respond", s.handleInteractionRespond)
	mux.HandleFunc("/agent/config", s.handleConfig)
	mux.HandleFunc("/agent/tools", s.handleTools)
	mux.HandleFunc("/agent/actions", s.handleActions)
	mux.HandleFunc("/agent/invoke", s.handleInvoke)
	mux.HandleFunc("/agent/processor-certification/candidates", s.handleProcessorCertificationCandidates)
	mux.HandleFunc("/agent/processor-certification/start", s.handleProcessorCertificationStart)
	mux.HandleFunc("/agent/processor-certification/status", s.handleProcessorCertificationStatus)
	mux.HandleFunc("/agent/debug/confirmation", s.handleConfirmationDebug)
	mux.HandleFunc("/agent/artifacts/upload", s.handleArtifactUpload)
	mux.HandleFunc("/agent/artifacts", s.handleArtifacts)
	mux.HandleFunc("/agent/artifact", s.handleArtifact)
	mux.HandleFunc("/agent/artifact/reveal", s.handleArtifactReveal)
	mux.HandleFunc("/agent/artifact/file", s.handleArtifactFile)
	mux.HandleFunc("/agent/artifact/extract", s.handleArtifactExtract)
	mux.HandleFunc("/agent/browser/capture", s.handleBrowserCapture)
	mux.HandleFunc("/agent/resource/url", s.handleResourceURL)
	mux.HandleFunc("/agent/downloads/scan", s.handleDownloadsScan)
	mux.HandleFunc("/agent/downloads/watch", s.handleDownloadsWatch)
	return mux
}

func (s *Server) handleApp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/app" {
		http.Redirect(w, r, "/app/", http.StatusMovedPermanently)
		return
	}
	root := s.webUIRootPath()
	if root == "" {
		http.Error(w, "Ask Vit WebUI has not been built yet", http.StatusNotFound)
		return
	}
	s.logWebUIRootOnce(root)
	clean := strings.TrimPrefix(r.URL.Path, "/app/")
	if clean == "" {
		clean = "index.html"
	}
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	path := filepath.Join(root, filepath.Clean(clean))
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		http.Error(w, "invalid app path", http.StatusBadRequest)
		return
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		path = filepath.Join(root, "index.html")
	}
	http.ServeFile(w, r, path)
}

func (s *Server) logWebUIRootOnce(root string) {
	if s == nil || s.logger == nil {
		return
	}
	s.mu.Lock()
	if s.webUILogged {
		s.mu.Unlock()
		return
	}
	s.webUILogged = true
	s.mu.Unlock()
	indexPath := filepath.Join(root, "index.html")
	assetSummary := ""
	if entries, err := os.ReadDir(filepath.Join(root, "assets")); err == nil {
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		assetSummary = strings.Join(names, ",")
	}
	indexMod := ""
	if st, err := os.Stat(indexPath); err == nil {
		indexMod = st.ModTime().Format(time.RFC3339)
	}
	s.logger.Info("[webui] serving root=%s index_mod=%s assets=%s build_mark=project-aware-mondrian-workbench-v1-20260713", root, indexMod, assetSummary)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "VitAgent"})
}

func (s *Server) handleConfirmationDebug(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	payload["server_received_at"] = time.Now().Format(time.RFC3339Nano)
	path := confirmationDebugLogPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "path": path})
}

func confirmationDebugLogPath() string {
	if envPath := strings.TrimSpace(os.Getenv("VIT_CONFIRM_DEBUG_LOG_PATH")); envPath != "" {
		return envPath
	}
	if exePath, err := os.Executable(); err == nil {
		dir := filepath.Dir(exePath)
		if strings.EqualFold(filepath.Base(dir), "bin") {
			dir = filepath.Dir(dir)
		}
		return filepath.Join(dir, "tmp", "confirmation_debug.jsonl")
	}
	return filepath.Join(os.TempDir(), "vit_confirmation_debug.jsonl")
}

func (s *Server) handleRuntimeStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET required"})
		return
	}
	statusCtx, cancel := context.WithTimeout(r.Context(), 900*time.Millisecond)
	defer cancel()
	kernelStatus := s.runtimeKernelStatus(statusCtx)
	shadowCtx, shadowCancel := context.WithTimeout(r.Context(), 900*time.Millisecond)
	defer shadowCancel()
	goal := s.harness.RuntimeStatus("")
	_, checkoutBlocked := s.harness.CheckoutBlocked()
	// VITNOTE-NOTESTREAM-2：note 会话投影（webui 侧边栏会话流合并源——默认名+归档态+可查
	// 历史；工程身份=当前活动工程，fail-open：无活动工程=空表）。
	noteProjectPath, noteProjectUUID := s.harness.CurrentProjectIdentity(r.Context())
	// LAUNCHER-CHAT-BE-1：直接披露当前绑定工程身份（同源=note_sessions 的
	// CurrentProjectIdentity）——启动窗徽章对账与降级自愈用（设计稿 §4.2）。
	response := map[string]any{
		"status":            "ok",
		"service":           "VitAgent",
		"pid":               os.Getpid(),
		"checked_at":        time.Now().Format(time.RFC3339Nano),
		"kernel":            kernelStatus,
		"shadow":            runtimeShadowStatus(s.harness.StateSummary(shadowCtx)),
		"goal":              goal,
		"continuations":     s.continuationRuntimeProjection(),
		"note_sessions":     s.noteSessionRows(noteProjectPath, noteProjectUUID),
		"current_project":   map[string]any{"path": noteProjectPath, "uuid": noteProjectUUID},
		"capability_routes": s.capabilityRouteProjection(),
		"authority_mode":    s.authorityModeSnapshot(),
		"checkout_blocked":  checkoutBlocked,
	}
	// Keep the legacy goal status for compatibility, but expose the canonical
	// Task semantic projection as a first-class runtime status surface.
	if goal.Task != nil {
		response["task"] = goal.Task
		response["task_trajectory"] = s.taskRuntimeTrajectoryProjection(goal)
		if goal.Task.Contract != nil {
			response["task_contract"] = goal.Task.Contract
		}
		if goal.Task.SemanticState != nil {
			response["task_state"] = goal.Task.SemanticState.State
			response["task_state_revision"] = goal.Task.SemanticState.Revision
			response["task_semantic_state"] = goal.Task.SemanticState
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) runtimeKernelStatus(ctx context.Context) map[string]any {
	out := map[string]any{
		"connected": false,
		"status":    "offline",
	}
	if s.kernel != nil {
		out["endpoint"] = s.kernel.Endpoint
	}
	if s.harness == nil || s.kernel == nil {
		out["error"] = "kernel client is nil"
		return out
	}
	started := time.Now()
	reply, _, err := s.harness.KernelSendCommand(ctx, map[string]any{"cmd": "ping"})
	out["latency_ms"] = time.Since(started).Milliseconds()
	if err != nil {
		out["error"] = err.Error()
		return out
	}
	replyStatus := strings.TrimSpace(fmt.Sprint(reply["status"]))
	if replyStatus == "" {
		replyStatus = "ok"
	}
	out["reply_status"] = replyStatus
	if message := strings.TrimSpace(fmt.Sprint(reply["message"])); message != "" {
		out["message"] = message
	}
	connected := !strings.EqualFold(replyStatus, "error")
	out["connected"] = connected
	if connected {
		out["status"] = "online"
	} else {
		out["status"] = "error"
		out["error"] = firstNonEmpty(strings.TrimSpace(fmt.Sprint(reply["error"])), strings.TrimSpace(fmt.Sprint(reply["message"])), "kernel ping returned error")
	}
	return out
}

func runtimeShadowStatus(state map[string]any) map[string]any {
	if state == nil {
		return map[string]any{"initialized": false}
	}
	projectPath := strings.TrimSpace(fmt.Sprint(state["project_path"]))
	if projectPath == "<nil>" {
		projectPath = ""
	}
	return map[string]any{
		"initialized":      state["initialized"],
		"project_path":     projectPath,
		"track_count":      state["track_count"],
		"user_track_count": state["user_track_count"],
		"graph_revision":   state["graph_revision"],
		"last_delta_seq":   state["last_delta_seq"],
		"delta_seq_gaps":   state["delta_seq_gaps"],
	}
}

func (s *Server) handleBrowserCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	payload = mapWithArtifactScope(payload, s.artifactScopeFromArgs(r.Context(), payload))
	result, err := browsercapture.CapturePage(s.artifactStore(), payload)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	if artifact, ok := result["artifact"].(artifacts.Artifact); ok {
		result["artifacts"] = []artifacts.Summary{artifact.CompactSummary()}
		result["side_panel_request"] = SidePanelRequest{View: "artifact", Tab: "browser", ArtifactID: artifact.ID}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleResourceURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	payload = mapWithArtifactScope(payload, s.artifactScopeFromArgs(r.Context(), payload))
	result, err := resourceintake.RegisterURL(s.artifactStore(), payload)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleDownloadsScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	payload = mapWithArtifactScope(payload, s.artifactScopeFromArgs(r.Context(), payload))
	result, err := resourceintake.ScanDownloads(s.artifactStore(), payload, resourceintake.ScanOptions{MinModifiedAt: s.startedAt})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleDownloadsWatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	result, err := resourceintake.WatchDownloads(r.Context(), payload, resourceintake.ScanOptions{MinModifiedAt: s.startedAt})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	goal := s.harness.RuntimeStatus("")
	shadowState := s.harness.StateSummary(r.Context())
	projectHistory := s.harness.ProjectHistorySummaryForProject(r.Context(), goal.GoalID, firstStringFromMap(shadowState, "project_path", "current_project_path"))
	stateHistory := compactAgentStateProjectHistory(projectHistory)
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("detail")), "full") {
		stateHistory = projectHistory
	}
	agentPlan := s.activeGoalPlan(goal, stateHistory)
	// LAUNCHER-CHAT-BE-1：current_project 与 /agent/runtime/status 同源
	//（CurrentProjectIdentity），窗徽章对账两面一致。
	currentProjectPath, currentProjectUUID := s.harness.CurrentProjectIdentity(r.Context())
	// BOOT-DRAFT-PRISTINE-EXEMPT-1: additive disclosure for the host launcher
	// governance exemption (VitShell LauncherBridge need_confirm narrowing).
	// Fail-closed: false whenever the kernel-evidenced zero-content criteria
	// are unavailable or dubious. path/uuid above keep their same-source
	// semantics untouched (new key only, no shape change).
	currentProject := map[string]any{"path": currentProjectPath, "uuid": currentProjectUUID}
	currentProject["pristine_draft"] = s.harness.CurrentProjectPristineDraft(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"shadow": shadowState,
		"goal":   goal,
		"active_goal": map[string]any{
			"goal":            goal,
			"agent_plan":      agentPlan,
			"project_history": stateHistory,
		},
		"project_history": stateHistory,
		"current_project": currentProject,
		"direct_commands": s.harness.DirectCommandNames(),
		"tool_count":      len(s.harness.Tools()),
	})
}

// compactAgentStateProjectHistory keeps /agent/state suitable for frequent GUI
// polling. Full conversation nodes can carry large proposal/readback payloads and
// are available through the history tools (or /agent/state?detail=full), but
// including them several times in this response exceeds Godot's 16 MiB HTTP
// chunk limit on real projects.
func compactAgentStateProjectHistory(history map[string]any) map[string]any {
	if len(history) == 0 {
		return map[string]any{}
	}
	keys := []string{
		"available",
		"project_path",
		"current_project_path",
		"project_uuid",
		"root_project_path",
		"initialized",
		"draft",
		"unsaved",
		"project_label",
		"active_branch",
		"active_node_id",
		"active_worktree",
		"detached",
		"head",
		"commit_count",
		"worktree_count",
		"baseline_commit",
		"baseline_created",
		"goal_active_branch",
		"goal_detached",
		"branches",
		"refs",
		"worktrees",
		"recent_checkpoints",
		"warnings",
	}
	out := make(map[string]any, len(keys))
	for _, key := range keys {
		if value, ok := history[key]; ok {
			out[key] = value
		}
	}
	return out
}

// compactChatResponseProjectHistory keeps the small conversation tail needed
// by clients to reconcile an interaction response with the durable project
// history. The full graph remains available through the history APIs, while
// omitting it here avoids Godot's 16 MiB HTTP chunk limit on large projects.
func compactChatResponseProjectHistory(history map[string]any) map[string]any {
	out := compactAgentStateProjectHistory(history)
	rows := dictionaryRowsFromAny(history["conversation_messages"])
	if len(rows) == 0 {
		return out
	}
	start := len(rows) - 2
	if start < 0 {
		start = 0
	}
	messages := make([]map[string]any, 0, len(rows)-start)
	for _, row := range rows[start:] {
		message := map[string]any{}
		for _, key := range []string{
			"role", "content", "node_id", "message_kind", "logical_message_id",
		} {
			if value, ok := row[key]; ok && !stripSilenceCompactEmpty(value) {
				message[key] = value
			}
		}
		if len(message) > 0 {
			messages = append(messages, message)
		}
	}
	if len(messages) > 0 {
		out["conversation_messages"] = messages
	}
	return out
}

func compactHistoryListProjectHistory(historyMap map[string]any) map[string]any {
	out := compactAgentStateProjectHistory(historyMap)
	for _, key := range []string{"history_dir", "state_dir"} {
		if value, ok := historyMap[key]; ok {
			out[key] = value
		}
	}
	rows := dictionaryRowsFromAny(historyMap["conversation_messages"])
	const messageLimit = 200
	if len(rows) > messageLimit {
		rows = rows[len(rows)-messageLimit:]
	}
	messages := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		message := map[string]any{}
		for _, key := range []string{
			"role", "content", "node_id", "commit_id", "branch", "message_kind",
			"logical_message_id", "created_at",
		} {
			if value, ok := row[key]; ok && !stripSilenceCompactEmpty(value) {
				message[key] = value
			}
		}
		if len(message) > 0 {
			messages = append(messages, message)
		}
	}
	if len(messages) > 0 {
		out["conversation_messages"] = messages
	}
	if graph := compactHistoryConversationGraph(historyMap["conversation_graph"], 500); len(graph) > 0 {
		out["conversation_graph"] = graph
	}
	return out
}

func compactHistoryConversationGraph(value any, limit int) map[string]any {
	graph := map[string]any{}
	nodes := make([]map[string]any, 0)
	switch typed := value.(type) {
	case history.ConversationGraph:
		graph["project_path"] = typed.ProjectPath
		graph["project_uuid"] = typed.ProjectUUID
		graph["active_node_id"] = typed.ActiveNodeID
		graph["active_branch"] = typed.ActiveBranch
		graph["active_worktree"] = typed.ActiveWorktree
		start := 0
		if limit > 0 && len(typed.Nodes) > limit {
			start = len(typed.Nodes) - limit
		}
		for _, node := range typed.Nodes[start:] {
			preview := strings.TrimSpace(node.TextPreview)
			if preview == "" {
				preview = compactHistoryTextPreview(node.Text, 240)
			}
			nodes = append(nodes, map[string]any{
				"id": node.ID, "kind": node.Kind, "commit_id": node.CommitID,
				"parent_node_id": node.ParentNodeID, "branch": node.Branch,
				"text_preview": preview, "message_kind": node.MessageKind,
				"logical_message_id": node.LogicalMessageID, "created_at": node.CreatedAt,
			})
		}
	case map[string]any:
		for _, key := range []string{"project_path", "project_uuid", "active_node_id", "active_branch", "active_worktree"} {
			if item, ok := typed[key]; ok {
				graph[key] = item
			}
		}
		rows := mapRowsFromAny(typed["nodes"])
		if limit > 0 && len(rows) > limit {
			rows = rows[len(rows)-limit:]
		}
		for _, row := range rows {
			node := map[string]any{}
			for _, key := range []string{
				"id", "node_id", "kind", "commit_id", "parent_node_id", "branch",
				"text_preview", "message_kind", "logical_message_id", "created_at",
			} {
				if item, ok := row[key]; ok && !stripSilenceCompactEmpty(item) {
					node[key] = item
				}
			}
			if _, ok := node["text_preview"]; !ok {
				node["text_preview"] = compactHistoryTextPreview(cleanContextText(row["text"]), 240)
			}
			nodes = append(nodes, node)
		}
	}
	if len(nodes) > 0 {
		graph["nodes"] = nodes
	}
	return graph
}

func compactHistoryTextPreview(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return strings.TrimSpace(string(runes[:limit])) + "…"
}

func (s *Server) handleUIState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET required"})
		return
	}
	s.activateCurrentProjectWorkspace(r.Context())
	goal := s.harness.RuntimeStatus("")
	uiContext := s.uiContextSnapshot()
	state := mergeUIContext(s.harness.UserStateSummary(r.Context()), uiContext)
	// SHELL-4：内核随窗就绪后「新建工程」链落地为无 path 的空白 edit+草稿
	// 工作区——shadow state 的 project_path 此时为空，而 /agent/state 的治理
	// 面已按身份解析出草稿路径（先例：VitShell governance.required 带 draft
	// path）。ui/state 对齐同一语义：state 无 path 时回填活跃工作区路径，
	// 工程面（projectContextFromUIState 判据 project_path 非空）才能装载
	// 新建工程的上下文（真栈 debug_4/5 证据：projectState=error「尚未装载」）。
	backfillUIStateProjectPath(state, s.activeWorkspacePathSnapshotForUI())
	projection := uiStateProjection(state)
	macroControls := uiMacroControls(state)
	projectHistory := s.harness.ProjectHistorySummaryForProject(r.Context(), goal.GoalID, firstStringFromMap(state, "project_path", "current_project_path"))
	scope := currentArtifactScope(projectHistory, state)
	items, err := s.artifactStore().List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	items = artifacts.FilterByScope(items, scope)
	items = artifacts.FilterUserVisible(items)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "ok",
		"project":          uiProjectState(state),
		"transport":        uiTransportState(state),
		"tracks":           mapRowsFromAny(projection["tracks"]),
		"selected_track":   uiSelectedTrack(projection),
		"selected_plugin":  uiSelectedPlugin(state),
		"plugin_rack":      uiPluginRack(projection),
		"macro_controls":   macroControls,
		"ui_context":       uiContext,
		"goal":             goal,
		"authority_mode":   s.authorityModeSnapshot(),
		"checkout_blocked": agentruntime.IsActiveStatus(goal.Status),
		"agent_plan":       s.activeGoalPlan(goal, projectHistory),
		"artifacts":        artifacts.Summaries(items),
		"project_history":  projectHistory,
		"capabilities": map[string]any{
			"tools":            len(s.harness.Tools()),
			"direct_commands":  s.harness.DirectCommandNames(),
			"macro_controls":   macroControls,
			"macro_control_ui": map[string]any{"source": "godot_rack", "supports_reference": true, "supports_live_cards": true},
		},
	})
}

func currentArtifactScope(projectHistory map[string]any, state map[string]any) artifacts.Scope {
	scope := map[string]any{
		"project_path":      firstNonEmpty(firstStringFromMap(projectHistory, "project_path", "current_project_path"), firstStringFromMap(state, "project_path", "current_project_path")),
		"root_project_path": firstStringFromMap(projectHistory, "root_project_path"),
		"active_worktree":   firstStringFromMap(projectHistory, "active_worktree"),
		"active_branch":     firstStringFromMap(projectHistory, "active_branch"),
		"active_node_id":    firstStringFromMap(projectHistory, "active_node_id"),
	}
	scope["history_scope_key"] = artifactHistoryScopeKey(projectHistory, state)
	return artifacts.ScopeFromMap(scope)
}

func (s *Server) artifactScopeFromArgs(ctx context.Context, args map[string]any) artifacts.Scope {
	if scope := artifacts.ScopeFromMap(args); !scope.Empty() {
		return scope
	}
	projectPath := firstNonEmpty(
		cleanContextString(args["project_path"]),
		cleanContextString(args["current_project_path"]),
	)
	projectHistory := map[string]any{}
	state := map[string]any{}
	if s != nil && s.harness != nil {
		projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, "", projectPath)
		uiContext := s.uiContextSnapshot()
		state = mergeUIContext(s.harness.UserStateSummary(ctx), uiContext)
	}
	return currentArtifactScope(projectHistory, state)
}

func mapWithArtifactScope(in map[string]any, scope artifacts.Scope) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if scope.Empty() {
		return out
	}
	for key, value := range map[string]string{
		"project_path":      scope.ProjectPath,
		"root_project_path": scope.RootProjectPath,
		"active_worktree":   scope.ActiveWorktree,
		"active_branch":     scope.ActiveBranch,
		"active_node_id":    scope.ActiveNodeID,
		"history_scope_key": scope.HistoryScopeKey,
		"media_scope_key":   scope.StableKey(),
	} {
		if strings.TrimSpace(value) != "" {
			out[key] = value
		}
	}
	return out
}

func artifactHistoryScopeKey(projectHistory map[string]any, state map[string]any) string {
	projectPath := firstNonEmpty(firstStringFromMap(projectHistory, "project_path", "current_project_path"), firstStringFromMap(state, "project_path", "current_project_path"))
	rootProjectPath := firstStringFromMap(projectHistory, "root_project_path")
	projectIdentity := firstNonEmpty(projectPath, rootProjectPath, "unsaved")
	return strings.Join([]string{
		projectIdentity,
		firstNonEmpty(rootProjectPath, "root"),
		firstNonEmpty(firstStringFromMap(projectHistory, "active_worktree"), "main"),
		firstNonEmpty(firstStringFromMap(projectHistory, "active_branch"), "main"),
		firstNonEmpty(firstStringFromMap(projectHistory, "active_node_id"), firstStringFromMap(projectHistory, "head"), "no-node"),
		firstNonEmpty(firstStringFromMap(projectHistory, "draft", "unsaved"), "saved"),
		firstNonEmpty(firstStringFromMap(projectHistory, "initialized"), "unknown"),
	}, "::")
}

func (s *Server) handleUIContext(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "context": s.uiContextSnapshot()})
	case http.MethodPost:
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
			return
		}
		contextPayload := sanitizeUIContext(payload)
		s.mu.Lock()
		s.uiContext = contextPayload
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "context": contextPayload})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET or POST required"})
	}
}

func (s *Server) handleArtifacts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET required"})
		return
	}
	args := map[string]any{}
	if conversationID := strings.TrimSpace(r.URL.Query().Get("conversation_id")); conversationID != "" {
		args["conversation_id"] = conversationID
	}
	for _, key := range []string{"kind", "source", "artifact_schema"} {
		if value := strings.TrimSpace(r.URL.Query().Get(key)); value != "" {
			args[key] = value
		}
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("include_internal")); raw != "" {
		args["include_internal"] = raw
	}
	for _, key := range []string{"project_path", "current_project_path", "root_project_path", "active_worktree", "active_branch", "active_node_id", "history_scope_key", "media_scope_key"} {
		if value := strings.TrimSpace(r.URL.Query().Get(key)); value != "" {
			args[key] = value
		}
	}
	args = mapWithArtifactScope(args, s.artifactScopeFromArgs(r.Context(), args))
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			args["limit"] = n
		}
	}
	result, err := artifacts.ListCommand(s.artifactStore(), args)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleArtifact(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		result, err := artifacts.ReadCommand(s.artifactStore(), map[string]any{"id": r.URL.Query().Get("id")})
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
	case http.MethodPatch:
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
			return
		}
		if rawID := strings.TrimSpace(fmt.Sprint(payload["id"])); rawID == "" || rawID == "<nil>" {
			payload["id"] = r.URL.Query().Get("id")
		}
		result, err := artifacts.RenameCommand(s.artifactStore(), payload)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
	case http.MethodDelete:
		result, err := artifacts.DeleteCommand(s.artifactStore(), map[string]any{"id": r.URL.Query().Get("id")})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET, PATCH, or DELETE required"})
	}
}

func (s *Server) handleArtifactExtract(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	result, err := artifacts.ExtractCommand(s.artifactStore(), payload)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleArtifactReveal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			id = strings.TrimSpace(fmt.Sprint(payload["id"]))
		}
	}
	a, err := s.artifactStore().Get(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	path := strings.TrimSpace(a.Path)
	if path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "artifact has no local file path"})
		return
	}
	if err := revealLocalPath(path); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "path": path})
}

func (s *Server) handleArtifactFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	a, err := s.artifactStore().Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	path := strings.TrimSpace(a.Path)
	if path == "" {
		http.Error(w, "artifact has no file", http.StatusNotFound)
		return
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		http.Error(w, "artifact file is not available", http.StatusNotFound)
		return
	}
	if mt := firstNonEmpty(a.MIME, mime.TypeByExtension(filepath.Ext(path))); mt != "" {
		w.Header().Set("Content-Type", mt)
	}
	http.ServeFile(w, r, path)
}

func (s *Server) handleArtifactUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid multipart upload: " + err.Error()})
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		files = r.MultipartForm.File["files"]
	}
	if len(files) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "file is required"})
		return
	}
	store := s.artifactStore()
	uploadDir := filepath.Join(store.Root, "files")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	conversationID := strings.TrimSpace(r.FormValue("conversation_id"))
	goalID := strings.TrimSpace(r.FormValue("goal_id"))
	runID := strings.TrimSpace(r.FormValue("run_id"))
	uploadMetadata := map[string]any{}
	for _, key := range []string{"track_id", "plugin_id", "plugin_name"} {
		if value := strings.TrimSpace(r.FormValue(key)); value != "" {
			uploadMetadata[key] = value
		}
	}
	scope := s.artifactScopeFromArgs(r.Context(), map[string]any{
		"project_path":         r.FormValue("project_path"),
		"current_project_path": r.FormValue("current_project_path"),
		"root_project_path":    r.FormValue("root_project_path"),
		"active_worktree":      r.FormValue("active_worktree"),
		"active_branch":        r.FormValue("active_branch"),
		"active_node_id":       r.FormValue("active_node_id"),
		"history_scope_key":    r.FormValue("history_scope_key"),
		"media_scope_key":      r.FormValue("media_scope_key"),
	})
	var out []artifacts.Summary
	for _, header := range files {
		summary, err := s.storeUploadedArtifact(store, uploadDir, header, conversationID, goalID, runID, scope, uploadMetadata)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		out = append(out, summary)
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "artifacts": out, "root": store.Root})
}

func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET required"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"tools":           s.harness.Tools(),
		"command_catalog": s.harness.Commands(),
	})
}

func (s *Server) handleActions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET required"})
		return
	}
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"actions": s.harness.Actions(limit),
	})
}

// Loudness watch tool face (LOUDNESS-WATCH-CONFIG-1): the configure/status
// pair lives on the chat Server because the config is chat-side project
// runtime state — no kernel command surface is extended. Recognition mirrors
// the plugin-grabber workflow form: dotted tool name, snake command name, or
// cmd inside the command map.
const (
	loudnessWatchConfigureCommand = "loudness_watch_configure"
	loudnessWatchConfigureTool    = "loudness.watch.configure"
	loudnessWatchStatusCommand    = "loudness_watch_status"
	loudnessWatchStatusTool       = "loudness.watch.status"
)

func loudnessWatchInvokeCommand(req harness.InvokeRequest, command, tool string) (map[string]any, bool) {
	name := strings.TrimSpace(req.Tool)
	if strings.EqualFold(name, tool) || strings.EqualFold(name, command) {
		cmd := map[string]any{"cmd": command}
		for key, value := range req.Args {
			cmd[key] = value
		}
		return cmd, true
	}
	args := workflowCommandArgs(req.Command)
	if firstNonEmptyText(args, "cmd", "command") == command {
		return args, true
	}
	return nil, false
}

// invokeLoudnessWatchConfigure merges the optional arguments onto the current
// config (omitted keys keep their values; omitting enabled never flips the
// switch), validates the merged result fail-closed, and returns the effective
// config. Invalid input never mutates stored state.
func (s *Server) invokeLoudnessWatchConfigure(cmd map[string]any) harness.InvokeResponse {
	resp := harness.InvokeResponse{Status: "ok", Tool: loudnessWatchConfigureTool, CommandName: loudnessWatchConfigureCommand, RiskLevel: tools.RiskDirect}
	args := map[string]any{}
	for key, value := range cmd {
		if key == "cmd" || key == "command" {
			continue
		}
		args[key] = value
	}
	s.mu.Lock()
	current := loudnesswatch.Config{}
	if s.loudnessWatchConfig != nil {
		current = *s.loudnessWatchConfig
	}
	s.mu.Unlock()
	updated, err := loudnesswatch.ApplyUpdate(current, args)
	if err != nil {
		resp.Status, resp.Error = "error", err.Error()
		resp.Result = map[string]any{"status": "error", "error": err.Error()}
		return resp
	}
	s.mu.Lock()
	s.loudnessWatchConfig = &updated
	// Latch the explicit selection over the durable-snapshot replays until a
	// workspace identity switch (or restart) clears it.
	s.loudnessWatchConfigExplicit = true
	s.mu.Unlock()
	resp.Result = map[string]any{
		"status":        "ok",
		"config":        updated,
		"config_digest": loudnesswatch.ConfigDigest(updated),
	}
	return resp
}

// invokeLoudnessWatchStatus discloses the effective config read-only plus the
// honest capability-gap face: realtime mode is stored but reports
// unavailable/no_realtime_producer (no kernel realtime loudness producer
// exists). Verdict history arrives with the trigger wiring card; the field is
// present and empty so consumers can rely on the shape.
func (s *Server) invokeLoudnessWatchStatus(cmd map[string]any) harness.InvokeResponse {
	resp := harness.InvokeResponse{Status: "ok", Tool: loudnessWatchStatusTool, CommandName: loudnessWatchStatusCommand, RiskLevel: tools.RiskDirect}
	s.mu.Lock()
	config := s.loudnessWatchConfigCopyLocked()
	dropped := s.loudnessWatchRestoreDropped
	s.mu.Unlock()
	result := map[string]any{
		"status":   "ok",
		"enabled":  false,
		"verdicts": []any{},
	}
	if config != nil {
		result["config"] = *config
		result["enabled"] = config.Enabled
		result["config_digest"] = loudnesswatch.ConfigDigest(*config)
		if config.TriggerMode == loudnesswatch.TriggerRealtime {
			result["realtime"] = map[string]any{
				"status": loudnesswatch.RealtimeUnavailableStatus,
				"reason": loudnesswatch.RealtimeUnavailableReason,
			}
		}
	}
	if dropped > 0 {
		result["restore_dropped"] = dropped
	}
	resp.Result = result
	return resp
}

func (s *Server) handleInvoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "POST required"})
		return
	}
	var req harness.InvokeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
		return
	}
	tool := strings.ToLower(strings.TrimSpace(req.Tool))
	hostLifecycleNotification := tool == "version.project_saved" || tool == "version.project_opened" || tool == "version.project_new"
	if hostLifecycleNotification {
		// The Kernel has already switched identity. Preserve the old in-memory
		// workspace until the lifecycle notification establishes the new one.
		s.persistCurrentProjectWorkspace()
		if tool == "version.project_opened" || tool == "version.project_new" {
			// LAUNCHER-GATE-FIX-1（340）：工程进入播报到达即置会话位——launcher
			// 门副门（user_entered_project）从此关闭，进程内不重置。放在执行
			// 之前：播报本身声明宿主已切换工程身份，后续恢复细节失败不改变
			// 「用户已进入工程」的会话事实。
			// SHELL-5：version.project_new 同置——宿主新建链（start_page
			// _try_enter_main）只播报 project_new 即进入工作区（无后续
			// project_opened；vit_dock 在工程内新建同族）。新建=进入工程，
			// 启动台激活门（userEnteredProject 未置+draft 不激活）随之正确
			// 放行新建工程的草稿绑定（真栈 run1 22:20:09 亲证：门未放行→
			// 工程面「尚未装载」）。
			s.markUserEnteredProject()
		}
	} else {
		s.activateCurrentProjectWorkspace(r.Context())
		s.persistCurrentProjectWorkspace()
	}
	defer s.syncCurrentProjectWorkspace(r.Context())
	if strings.TrimSpace(req.Source) == "" {
		req.Source = "http"
	}
	if err := s.validateInvokeAuthority(req.Context); err != nil {
		writeJSON(w, http.StatusConflict, harness.InvokeResponse{Status: "error", Tool: req.Tool, Error: "authority_mode_not_active: " + err.Error(), Result: map[string]any{"error_code": "authority_mode_not_active"}})
		return
	}
	s.stampInvokeAuthorityMode(&req)
	if guard, blocked := s.checkoutGuard(req); blocked {
		writeJSON(w, http.StatusConflict, harness.InvokeResponse{Status: "error", Tool: req.Tool, CommandName: firstNonEmpty(fmt.Sprint(req.Command["cmd"]), req.Tool), Error: "checkout_blocked_while_agent_running", Result: guard})
		return
	}
	if reason := freeStateInvokeMutationReason(req); reason != "" {
		writeJSON(w, http.StatusBadRequest, harness.InvokeResponse{
			Status: "error", Tool: req.Tool, Error: reason,
			Result: map[string]any{"status": "rejected", "rejection_code": "free_state_mutation_forbidden", "mutation_performed": false},
		})
		return
	}
	if response, needsConfirmation := typedPluginApplyConfirmationResponse(req); needsConfirmation {
		writeJSON(w, http.StatusOK, response)
		return
	}
	if strings.TrimSpace(req.AuthorizationToken) != "" {
		var authErr error
		req, authErr = s.consumeProcessorCertificationLoadAuthorization(req)
		if authErr != nil {
			writeJSON(w, http.StatusForbidden, harness.InvokeResponse{Status: "error", Tool: req.Tool, Error: authErr.Error()})
			return
		}
	}
	if isVersionProjectNewInvoke(req) {
		actionID := "act_" + randomID()
		bgReq := req
		go s.invokeVersionProjectNewInBackground(bgReq, actionID)
		writeJSON(w, http.StatusOK, harness.InvokeResponse{
			Status:               "ok",
			AgentActionID:        actionID,
			Tool:                 "version.project_new",
			CommandName:          "version_project_new",
			RiskLevel:            tools.RiskDirect,
			RequiresConfirmation: false,
			Result: map[string]any{
				"status":   "ok",
				"accepted": true,
				"async":    true,
				"message":  "Project new notification accepted",
			},
		})
		return
	}
	if resp, ok := s.invokeMixSessionEntryWorkflow(r.Context(), req); ok {
		writeJSON(w, http.StatusOK, compactStripSilenceInvokeResponseForTransport(resp))
		return
	}
	if workflowCmd, ok := pluginGrabberInspectGateExpanderInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectGateExpanderWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyGateExpanderInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyGateExpanderWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectTransientShaperInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectTransientShaperWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyTransientShaperInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyTransientShaperWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectMultibandInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectMultibandWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyMultibandInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyMultibandWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectLimiterInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectLimiterWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectDeEsserInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectDeEsserWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyDeEsserInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyDeEsserWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectSpectralDynamicsInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectSpectralDynamicsWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyLimiterInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyLimiterWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectReverbInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectReverbWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyReverbInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyReverbWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectDelayInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectDelayWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyDelayInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyDelayWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberInspectCompressorInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberInspectCompressorWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyCompressorInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyCompressorWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberExplainInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberExplainWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberApplyEQEditsInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberApplyEQEditsWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if workflowCmd, ok := pluginGrabberSetEQPointInvokeCommand(req); ok {
		resp, err := s.invokePluginGrabberSetEQPointWorkflow(r.Context(), req, workflowCmd)
		status := http.StatusOK
		if err != nil && resp.Status == "error" {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	if resp, blocked := s.guardEQOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardCompressorOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardLimiterOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardGateExpanderOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardDeEsserOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardTransientShaperOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if resp, blocked := s.guardMultibandOwnedGenericParameterWrite(r.Context(), req); blocked {
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if cmd, ok := loudnessWatchInvokeCommand(req, loudnessWatchConfigureCommand, loudnessWatchConfigureTool); ok {
		writeJSON(w, http.StatusOK, s.invokeLoudnessWatchConfigure(cmd))
		return
	}
	if cmd, ok := loudnessWatchInvokeCommand(req, loudnessWatchStatusCommand, loudnessWatchStatusTool); ok {
		writeJSON(w, http.StatusOK, s.invokeLoudnessWatchStatus(cmd))
		return
	}
	// 532 P2：lesson.* 教学环工具在 harness 之前截获（纯引擎调用，零内核命令）。
	if lessonResp, handled := s.invokeLessonTeaching(r.Context(), req); handled {
		writeJSON(w, http.StatusOK, lessonResp)
		return
	}
	resp, err := s.harness.Invoke(r.Context(), req)
	status := http.StatusOK
	if err != nil && resp.Status == "error" {
		status = http.StatusBadRequest
	}
	// MIXLAYER-M1-5: fold the queue node-state view into a successful
	// mix_report invoke result before transport — the /agent/invoke path does
	// not cross the agent-loop executor, so the enrichment gets its second
	// call site here (same read-only composition the executor path applies).
	if err == nil && resp.Status != "error" && isMixReportInvokeRequest(req) {
		resp.Result = s.enrichMixReportResult(r.Context(), resp.Result)
	}
	if isVersionProjectSavePrepareInvoke(req) {
		resp = compactProjectSavePrepareInvokeResponseForTransport(resp)
	} else if isProjectSaveAsFolderInvoke(req) {
		resp = compactSaveAsFolderInvokeResponseForTransport(resp)
	} else if hostLifecycleNotification {
		resp = compactHostLifecycleInvokeResponseForTransport(resp)
	}
	// ProjectHistory is auxiliary context on invoke responses. The actual tool
	// result remains authoritative, while full history is available from the
	// history APIs. Returning the full conversation graph after every tool call
	// makes large action sets (for example B1) exceed Godot's 16 MiB chunk
	// parser limit and turns successful executions into transport failures.
	if isVersionListInvoke(req) {
		resp.Result = compactHistoryListProjectHistory(resp.Result)
		resp.ProjectHistory = nil
	} else {
		resp.ProjectHistory = compactAgentStateProjectHistory(resp.ProjectHistory)
	}
	writeJSON(w, status, compactStripSilenceInvokeResponseForTransport(resp))
}

// A project-save prepare may freeze a very large Agent workspace, but the host
// only needs the immutable prepare identity before asking the Kernel to write
// the .vit file. Returning ProjectHistory here can exceed Godot's 16 MiB HTTP
// chunk limit and strand a valid prepared package before the Kernel save.
func compactProjectSavePrepareInvokeResponseForTransport(resp harness.InvokeResponse) harness.InvokeResponse {
	result := map[string]any{}
	for _, key := range []string{
		"status", "prepared", "prepare_id", "history_prepare_id",
		"generation_id", "agent_history_generation", "project_path", "current_project_path",
		"project_uuid", "project_id", "save_kind", "working_session_id",
		"project_package_prepared",
	} {
		if value, ok := resp.Result[key]; ok {
			result[key] = value
		}
	}
	resp.Result = result
	resp.ProjectHistory = nil
	return resp
}

func compactHostLifecycleInvokeResponseForTransport(resp harness.InvokeResponse) harness.InvokeResponse {
	result := map[string]any{}
	for _, key := range []string{
		"status", "project_path", "current_project_path", "project_uuid", "project_id",
		"parent_project_uuid", "source_project_uuid", "history_prepare_id", "agent_history_generation",
		"project_package_committed", "project_package_path",
		"prepared_save_recovery", "project_workspace_warning", "refresh",
	} {
		if value, ok := resp.Result[key]; ok {
			result[key] = value
		}
	}
	resp.Result = result
	resp.ProjectHistory = compactAgentStateProjectHistory(resp.ProjectHistory)
	return resp
}

// Folder export has a two-step protocol: a small media preflight followed by
// the actual snapshot publication. Preserve every field the Godot dialog and
// verification path consume, but never echo the source project's full history
// graph as part of either response.
func compactSaveAsFolderInvokeResponseForTransport(resp harness.InvokeResponse) harness.InvokeResponse {
	result := map[string]any{}
	for _, key := range []string{
		"status", "message", "error", "project_lifecycle",
		"project_path", "current_project_path", "project_uuid", "project_id",
		"source_project_path", "source_project_uuid", "directory_path", "media_policy",
		"referenced_audio_count", "external_audio_count", "missing_audio_count", "estimated_copy_bytes",
		"audio_self_contained", "package_status", "package_manifest_path", "active_project_unchanged",
	} {
		if value, ok := resp.Result[key]; ok {
			result[key] = value
		}
	}
	resp.Result = result
	resp.ProjectHistory = nil
	return resp
}

func isProjectSaveAsFolderInvoke(req harness.InvokeRequest) bool {
	for _, candidate := range []string{
		req.Tool,
		tools.CommandName(req.Command),
		tools.CommandName(req.Args),
		firstStringFromMap(req.Command, "tool"),
		firstStringFromMap(req.Args, "tool"),
	} {
		normalized := strings.ToLower(strings.TrimSpace(candidate))
		normalized = strings.ReplaceAll(normalized, ".", "_")
		if normalized == "project_save_as_folder" || normalized == "save_as_folder" {
			return true
		}
	}
	return false
}

func isVersionProjectSavePrepareInvoke(req harness.InvokeRequest) bool {
	for _, candidate := range []string{
		req.Tool,
		tools.CommandName(req.Command),
		tools.CommandName(req.Args),
		firstStringFromMap(req.Command, "tool"),
		firstStringFromMap(req.Args, "tool"),
	} {
		normalized := strings.ToLower(strings.TrimSpace(candidate))
		normalized = strings.ReplaceAll(normalized, ".", "_")
		if normalized == "version_project_save_prepare" {
			return true
		}
	}
	return false
}

func isVersionListInvoke(req harness.InvokeRequest) bool {
	for _, candidate := range []string{
		req.Tool,
		tools.CommandName(req.Command),
		tools.CommandName(req.Args),
		firstStringFromMap(req.Command, "tool"),
		firstStringFromMap(req.Args, "tool"),
	} {
		normalized := strings.ToLower(strings.TrimSpace(candidate))
		normalized = strings.ReplaceAll(normalized, ".", "_")
		if normalized == "version_list" {
			return true
		}
	}
	return false
}

func isVersionProjectNewInvoke(req harness.InvokeRequest) bool {
	for _, candidate := range []string{
		req.Tool,
		tools.CommandName(req.Command),
		tools.CommandName(req.Args),
		firstStringFromMap(req.Command, "tool"),
		firstStringFromMap(req.Args, "tool"),
	} {
		normalized := strings.ToLower(strings.TrimSpace(candidate))
		normalized = strings.ReplaceAll(normalized, ".", "_")
		if normalized == "version_project_new" {
			return true
		}
	}
	return false
}

func (s *Server) invokeVersionProjectNewInBackground(req harness.InvokeRequest, actionID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	started := time.Now()
	resp, err := s.harness.Invoke(ctx, req)
	if s.logger != nil {
		s.logger.Info("[timing] async version_project_new total_ms=%d ack_action=%s status=%s err=%t",
			time.Since(started).Milliseconds(), actionID, resp.Status, err != nil)
		if err != nil {
			s.logger.Warn("async version_project_new failed ack_action=%s error=%v", actionID, err)
		}
	}
}

func uiProjectState(state map[string]any) map[string]any {
	out := map[string]any{
		"initialized":      state["initialized"],
		"project_path":     state["project_path"],
		"track_count":      state["track_count"],
		"user_track_count": state["user_track_count"],
		"graph_revision":   state["graph_revision"],
		"project_health":   state["project_health"],
		"observability":    state["observability"],
		"pending_job_data": state["pending_job_data"],
		"last_delta_seq":   state["last_delta_seq"],
		"delta_seq_gaps":   state["delta_seq_gaps"],
	}
	// KERNEL-NEWPROJ-NAME-1: pass through the kernel's creation-time project
	// name (shadow mirrors get_project_state's project_name disclosure). Set
	// only when present — unnamed/boot-draft responses keep their exact legacy
	// shape; the project surface falls back to the path-derived name.
	if projectName := firstStringFromMap(state, "project_name"); projectName != "" {
		out["project_name"] = projectName
	}
	return out
}

// activeWorkspacePathSnapshotForUI 只读活跃工作区路径快照（s.mu 保护）。
func (s *Server) activeWorkspacePathSnapshotForUI() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.activeWorkspacePath)
}

// backfillUIStateProjectPath 在 state 无 project_path 时回填活跃工作区路径
// （空白新建工程的草稿态）。已有 path 原样保留（打开工程零差异）；activePath
// 为空不写入（无可回填=不虚构）。
func backfillUIStateProjectPath(state map[string]any, activePath string) {
	if state == nil {
		return
	}
	if firstStringFromMap(state, "project_path", "current_project_path") != "" {
		return
	}
	activePath = strings.TrimSpace(activePath)
	if activePath == "" {
		return
	}
	state["project_path"] = activePath
}

func uiTransportState(state map[string]any) map[string]any {
	if transport := firstMapFromAny(state["transport"]); transport != nil {
		return transport
	}
	if transport := firstMapFromAny(state["transport_state"]); transport != nil {
		return transport
	}
	out := map[string]any{}
	for _, key := range []string{"playhead_seconds", "current_playhead_seconds", "transport_position_seconds", "bpm", "tempo", "sample_rate", "is_playing", "playing", "recording"} {
		if !isEmptyContextValue(state, key) {
			out[key] = state[key]
		}
	}
	return out
}

func uiSelectedTrack(state map[string]any) map[string]any {
	tracks := mapRowsFromAny(state["tracks"])
	if len(tracks) == 0 {
		return nil
	}
	selectedID := firstStringFromMap(state, "selected_track_id", "selected_plugin_track_id", "track_id")
	selectedName := firstStringFromMap(state, "selected_track_name", "track_name")
	for _, track := range tracks {
		if selectedID != "" && firstStringFromMap(track, "track_id", "id") == selectedID {
			return track
		}
		if selectedName != "" && strings.EqualFold(firstStringFromMap(track, "track_name", "name"), selectedName) {
			return track
		}
	}
	return nil
}

func uiSelectedPlugin(state map[string]any) map[string]any {
	pluginID := firstStringFromMap(state, "selected_plugin_id", "plugin_id")
	pluginName := firstStringFromMap(state, "selected_plugin_name", "plugin_name")
	trackID := firstStringFromMap(state, "selected_plugin_track_id", "selected_track_id", "track_id")
	source := firstStringFromMap(state, "selected_plugin_source", "plugin_source")
	if pluginID == "" && pluginName == "" {
		return nil
	}
	return map[string]any{
		"track_id":    trackID,
		"plugin_id":   pluginID,
		"plugin_name": pluginName,
		"source":      source,
	}
}

// uiTrackPluginRows extracts a track's plugin rows with the harness
// visiblePluginRefs posture: the explicit plugins and rack_nodes arrays first,
// then the rack graph's nodes array. The kernel compact-snapshot track
// whitelist carries plugin rows only inside rack, so skipping the graph leaves
// every out-of-band load invisible to the UI projection. Rows without a
// plugin id are skipped and an id already seen on the track counts once.
func uiTrackPluginRows(track map[string]any) []map[string]any {
	out := make([]map[string]any, 0)
	seen := map[string]bool{}
	appendRows := func(rows []map[string]any) {
		for _, row := range rows {
			id := firstStringFromMap(row, "plugin_id", "plugin_item_id", "node_id", "item_id", "id")
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, row)
		}
	}
	appendRows(mapRowsFromAny(track["plugins"]))
	appendRows(mapRowsFromAny(track["rack_nodes"]))
	if rack := firstMapFromAny(track["rack"]); len(rack) > 0 {
		appendRows(mapRowsFromAny(rack["nodes"]))
	}
	return out
}

// uiStateProjection returns the state with track rows replaced by projected
// clones whose plugin_count is derived through uiTrackPluginRows: the shadow's
// own rows stay authoritative and untouched, and the snapshot's rack-only
// plugin state still reaches /agent/ui/state consumers as a count.
func uiStateProjection(state map[string]any) map[string]any {
	rows := mapRowsFromAny(state["tracks"])
	if len(rows) == 0 {
		return state
	}
	projected := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		clone := cloneContext(row)
		if clone == nil {
			clone = map[string]any{}
		}
		clone["plugin_count"] = capacityMaxInt(len(uiTrackPluginRows(clone)), intNumber(clone["plugin_count"]))
		// 560 PRACTICE-WINDOW-CLIP-1：片段行 additive 拍披露——内核行 start_beat →
		// start_beats；内核行带拍长才一并披露 length_beats（不得用秒反推）；既有
		// 键原样不动。无拍键的行不加键（fail-honest）。
		if clips := mapRowsFromAny(clone["clips"]); len(clips) > 0 {
			projectedClips := make([]map[string]any, 0, len(clips))
			for _, clip := range clips {
				if startBeats, ok := clipBeatsValue(clip, "start_beat"); ok {
					clip["start_beats"] = startBeats
				}
				if lengthBeats, ok := clipBeatsValue(clip, "length_beats"); ok {
					clip["length_beats"] = lengthBeats
				}
				projectedClips = append(projectedClips, clip)
			}
			clone["clips"] = projectedClips
		}
		projected = append(projected, clone)
	}
	out := make(map[string]any, len(state)+1)
	for key, value := range state {
		out[key] = value
	}
	out["tracks"] = projected
	return out
}

// clipBeatsValue：内核片段行的拍字段（get_project_state JSON 解出为 float64）。
func clipBeatsValue(row map[string]any, key string) (float64, bool) {
	switch v := row[key].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	}
	return 0, false
}

func uiPluginRack(state map[string]any) map[string]any {
	selected := uiSelectedTrack(state)
	if len(selected) == 0 {
		return map[string]any{"track": nil, "plugins": []map[string]any{}, "rack": nil}
	}
	selectedPluginID := firstStringFromMap(state, "selected_plugin_id", "plugin_id")
	plugins := uiTrackPluginRows(selected)
	markedPlugins := make([]map[string]any, 0, len(plugins))
	for _, plugin := range plugins {
		row := cloneContext(plugin)
		if selectedPluginID != "" && firstStringFromMap(row, "plugin_id", "id", "plugin_item_id", "item_id") == selectedPluginID {
			row["selected"] = true
		}
		markedPlugins = append(markedPlugins, row)
	}
	return map[string]any{
		"track": map[string]any{
			"track_id":   selected["track_id"],
			"track_name": selected["track_name"],
		},
		"plugins": markedPlugins,
		"rack":    selected["rack"],
	}
}

func uiMacroControls(state map[string]any) []map[string]any {
	byID := map[string]map[string]any{}
	order := []string{}
	for _, key := range []string{"macro_controls", "active_macro_controls", "rack_control_macros", "control_macros", "macros"} {
		for _, macro := range macrocontrols.NormalizeList(state[key]) {
			macro = enrichUIMacroControlFromState(macro, state)
			macroID := firstStringFromMap(macro, "macro_id", "id", "control_id")
			if macroID == "" {
				continue
			}
			if existing, ok := byID[macroID]; ok {
				byID[macroID] = mergeUIMacroControl(existing, macro)
				continue
			}
			byID[macroID] = macro
			order = append(order, macroID)
		}
	}
	out := make([]map[string]any, 0, len(order))
	for _, macroID := range order {
		if macro := byID[macroID]; len(macro) > 0 {
			row := cloneContext(macro)
			delete(row, "_track_volume_synced")
			out = append(out, row)
		}
	}
	return out
}

func enrichUIMacroControlFromState(macro map[string]any, state map[string]any) map[string]any {
	if !uiMacroIsTrackVolume(macro) {
		return macro
	}
	out := cloneContext(macro)
	trackID := firstStringFromMap(out, "track_id", "track")
	out["control"] = "track.volume"
	if uiMacroHasDefaultRange(out) {
		out["min"] = -60.0
		out["max"] = 12.0
		if firstStringFromMap(out, "unit") == "" {
			out["unit"] = "dB"
		}
	}
	if trackID != "" {
		if volumeDB, ok := uiTrackVolumeDB(state, trackID); ok {
			out["value"] = volumeDB
			out["_track_volume_synced"] = true
		}
	}
	if len(mapRowsFromAny(out["bindings"])) == 0 && trackID != "" {
		macroID := firstStringFromMap(out, "macro_id", "id", "control_id")
		out["bindings"] = []map[string]any{{
			"binding_id": "binding_" + macroID + "_track_volume",
			"control":    "track.volume",
			"track_id":   trackID,
			"param_id":   "track.volume",
			"param_name": "Track volume",
			"target_min": out["min"],
			"target_max": out["max"],
			"unit":       out["unit"],
			"enabled":    true,
		}}
		out["binding_count"] = 1
	}
	return macrocontrols.NormalizeControl(out)
}

func uiTrackVolumeDB(state map[string]any, trackID string) (float64, bool) {
	if strings.TrimSpace(trackID) == "" {
		return 0, false
	}
	for _, track := range mapRowsFromAny(state["tracks"]) {
		if firstStringFromMap(track, "track_id", "id") != trackID {
			continue
		}
		for _, key := range []string{"volume_db", "gain_db", "fader_db", "db"} {
			if _, exists := track[key]; exists {
				return mixFloatNumber(track[key]), true
			}
		}
	}
	return 0, false
}

func uiMacroIsTrackVolume(macro map[string]any) bool {
	if firstStringFromMap(macro, "control") == "track.volume" {
		return true
	}
	probe := strings.ToLower(strings.Join([]string{
		firstStringFromMap(macro, "macro_id", "id", "control_id"),
		firstStringFromMap(macro, "role"),
		firstStringFromMap(macro, "param_id"),
	}, " "))
	return strings.Contains(probe, "track_volume") || strings.Contains(probe, "track.volume") || strings.Contains(probe, "gain_staging")
}

func mergeUIMacroControl(existing, next map[string]any) map[string]any {
	out := cloneContext(existing)
	for key, value := range next {
		out[key] = value
	}
	existingBindings := mapRowsFromAny(existing["bindings"])
	nextBindings := mapRowsFromAny(next["bindings"])
	nextHasSyncedTrackVolume := uiMacroIsTrackVolume(next) && boolValue(next["_track_volume_synced"])
	if len(existingBindings) > 0 && len(nextBindings) == 0 {
		out["bindings"] = existingBindings
		out["binding_count"] = len(existingBindings)
		if firstStringFromMap(existing, "control") != "" && firstStringFromMap(out, "control") == "" {
			out["control"] = existing["control"]
		}
		if firstStringFromMap(existing, "role") != "" && firstStringFromMap(out, "role") == "" {
			out["role"] = existing["role"]
		}
		if uiMacroHasDefaultRange(next) && !uiMacroHasDefaultRange(existing) {
			for _, key := range []string{"min", "max", "unit", "value"} {
				if value, ok := existing[key]; ok {
					out[key] = value
				}
			}
		}
	}
	if len(existingBindings) > 0 && uiMacroIsTrackVolume(existing) && uiMacroIsTrackVolume(next) && !nextHasSyncedTrackVolume {
		if value, ok := existing["value"]; ok {
			out["value"] = value
		}
	}
	return out
}

func uiMacroHasDefaultRange(macro map[string]any) bool {
	return mixFloatNumber(macro["min"]) == 0 && mixFloatNumber(macro["max"]) == 1
}

func (s *Server) uiContextSnapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneContext(s.uiContext)
}

func mergeUIContext(state map[string]any, uiContext map[string]any) map[string]any {
	if len(uiContext) == 0 {
		return state
	}
	out := cloneContext(state)
	if out == nil {
		out = map[string]any{}
	}
	for key, value := range uiContext {
		if !isEmptyContextValue(uiContext, key) {
			out[key] = value
		}
	}
	return out
}

func sanitizeUIContext(in map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{
		"selected_track_id",
		"selected_track_name",
		"selected_scene_track_id",
		"selected_clip_id",
		"selected_clip_ids",
		"selected_clip_track_id",
		"selected_clip_name",
		"selected_clip_ranges",
		"selected_clip_range_count",
		"selected_clip_range",
		"piano_roll_focus_clip_id",
		"piano_roll_focus_track_id",
		"selected_plugin_id",
		"selected_plugin_name",
		"selected_plugin_track_id",
		"selected_plugin_source",
		"rack_control_macros",
		"macro_controls",
		"active_macro_controls",
		"macro_control_summary",
		"active_workflow_mode",
		"active_mode_status",
		"playhead_seconds",
		"current_playhead_seconds",
		"transport_position_seconds",
	} {
		value, ok := in[key]
		if !ok {
			continue
		}
		if text := strings.TrimSpace(fmt.Sprint(value)); text != "" && text != "<nil>" {
			out[key] = value
		}
	}
	return out
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg, path, err := config.Load()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		hasAPIKey := strings.TrimSpace(cfg.APIKey) != ""
		redacted, routeKeys := config.RedactSecrets(cfg)
		writeJSON(w, http.StatusOK, ConfigResponse{Status: "ok", Path: path, Config: redacted, HasAPIKey: hasAPIKey, RouteAPIKeys: routeKeys})
	case http.MethodPost:
		var cfg config.EngineConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "error": "invalid JSON: " + err.Error()})
			return
		}
		cfg.Normalize()
		current, _, loadErr := config.Load()
		if loadErr == nil {
			cfg = config.PreserveBlankSecrets(cfg, current)
		}
		path, err := config.Save(cfg)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "error", "error": err.Error()})
			return
		}
		hasAPIKey := strings.TrimSpace(cfg.APIKey) != ""
		redacted, routeKeys := config.RedactSecrets(cfg)
		writeJSON(w, http.StatusOK, ConfigResponse{Status: "ok", Path: path, Config: redacted, HasAPIKey: hasAPIKey, RouteAPIKeys: routeKeys})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"status": "error", "error": "GET or POST required"})
	}
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	logConversationID := ""
	messageLen := 0
	defer func() {
		if s != nil && s.logger != nil {
			s.logger.Info("[timing] http.chat total_ms=%d conversation=%s message_len=%d",
				time.Since(started).Milliseconds(), logConversationID, messageLen)
		}
	}()
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "message is required"})
		return
	}
	messageLen = len(req.Message)
	conversationID := strings.TrimSpace(req.ConversationID)
	if conversationID == "" {
		conversationID = "chat_" + randomID()
	}
	logConversationID = conversationID
	// TUTOR-SIM-1: a conversation owned by an in-memory tutor session is handled
	// here, before goal creation / pending / semantic entry / harness nodes.
	// The lookup misses for every ordinary conversation, so that path is
	// unchanged.
	if s.handleTutorSimChatTurn(w, r, conversationID, req.Message) {
		return
	}
	// FIX-ASK-SILENT-GAP-1 ④⑤：ask 受理即发首个用户可见忙碌事件。放在一切
	// 前导段（UI 上下文快照/工作区激活，有轨工程实测 2-4s）之前——退化服务下
	// 语义入口分类可能占住十几秒，用户在此之前不能面对静默空窗。note 会话不
	// 走主任务管线（其回执不经 writeChat 兜底收口），故排除。事件由分类结局
	//（goalrunner_chat）或 writeChat 兜底收口；早退路径（如 authority 409）的
	// webui 应答面会清空活动线，不留残留。
	if req.Note == nil {
		s.emitSemanticEntryActivityStarted(conversationID)
	}
	defer s.beginContinuationSensitiveInvocation()()
	req.Context = contextWithConversationID(req.Context, conversationID)
	req.Context = contextWithCachedUIContext(req.Context, s.uiContextSnapshot())
	req.Context = s.contextWithCurrentProjectWorkspace(r.Context(), req.Context)
	s.activateCurrentProjectWorkspace(r.Context())
	defer s.syncCurrentProjectWorkspace(r.Context())
	var authorityErr error
	req.Context, authorityErr = s.bindChatAuthorityMode(req.AuthorityMode, req.Context)
	if authorityErr != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"status": "error", "error_code": "authority_mode_change_blocked", "error": authorityErr.Error()})
		return
	}
	projectPath := projectPathFromChatContext(req.Context)
	agentMode := agentModeFromContext(req.Context)
	// VITNOTE-NOTESTREAM-2：note 会话模式早分叉——载荷带 note 对象即离开主任务管线
	//（不进 pending 确认/治理链/工程单图落盘/durable continuation/turn 事件），走独立
	// note 会话（会话键=note_id/run 戳+辖区上下文注入，note_sessions.go）。
	if req.Note != nil {
		if strings.TrimSpace(req.Note.NoteID) == "" && strings.TrimSpace(req.Note.Session) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "note.note_id is required"})
			return
		}
		s.handleNoteChatTurn(w, r, req, agentMode)
		return
	}
	// Bind a plain-language proposal confirmation to the persisted interaction
	// before beginChatGoal can perform semantic entry. The confirmation is a
	// continuation of the existing Task, never a new natural-language task.
	proposalConfirmation := false
	if pending, ok := s.pendingImprovementProposalForConversation(conversationID); ok {
		decision := actionworkflow.ClassifyConfirmation(req.Message, true)
		if decision.Kind == actionworkflow.DecisionAccept || decision.Kind == actionworkflow.DecisionReject || isImprovementProposalConfirmationText(req.Message) {
			req.Context = contextWithGoal(req.Context, pending.GoalID, pending.RunID)
			proposalConfirmation = true
		}
	}
	if !proposalConfirmation {
		// FS-PARK-TURNFAIL-1（2026-09-30 用户裁定）：judgment park 期间的新
		// 用户输入 = 对待裁决段默认采纳——结算 parked 轮（adopted_by_continuation）
		// 并关闭其 goal，使下方 beginChatGoal 为本消息开全新 goal/run/turn。
		s.settleJudgmentParkOnUserContinuation(conversationID, req.Message)
	}
	goal := s.beginChatGoal(conversationID, req.Message, req.Context)
	s.mu.Lock()
	if s.conversationGoals == nil {
		s.conversationGoals = map[string]string{}
	}
	s.conversationGoals[conversationID] = goal.GoalID
	s.mu.Unlock()
	req.Context = contextWithGoal(req.Context, goal.GoalID, goal.RunID)
	s.emitTurnEvent(conversationID, "turn.started", ChatResponse{
		ConversationID: conversationID,
		GoalID:         goal.GoalID,
		RunID:          goal.RunID,
		GoalStatus:     string(agentruntime.StatusRunning),
		Reply:          req.Message,
	}, goal.GoalID, goal.RunID)
	req.Context = contextWithAttachments(req.Context, req.Attachments)
	attachmentScope := artifacts.ScopeFromMap(req.Context)
	requestArtifacts := mergeArtifactSummaries(
		s.artifactsFromAttachments(req.Attachments, conversationID, goal.GoalID, goal.RunID, attachmentScope),
		s.artifactsFromRefs(req.ArtifactRefs),
	)
	req.Context = contextWithArtifactSummaries(req.Context, requestArtifacts)
	s.harness.RecordConversationNodeForProject(r.Context(), projectPath, "ask", req.Message, goal.GoalID, goal.RunID)
	writeChat := func(status int, resp ChatResponse) {
		// FIX-ASK-SILENT-GAP-1 ④兜底：ask 受理忙碌事件在此幂等收口——分类
		// 路径已收过则无事发生，continue/续跑等不经分类的快路径也不残留。
		s.emitSemanticEntryActivitySettled(conversationID, goal.GoalID, goal.RunID, nil)
		if resp.AgentMode == "" {
			resp.AgentMode = agentMode
		}
		if resp.GoalID == "" {
			resp.GoalID = goal.GoalID
		}
		if resp.RunID == "" {
			resp.RunID = goal.RunID
		}
		s.bindTaskIdentityToChatResponse(&resp)
		compactStripSilenceChatResponseForTransport(&resp)
		// Never synthesise a project-result card for a turn that failed. A
		// failed capability turn (e.g. B4 blocked at resolve-only) still leaves
		// read-only kernel replies in ExecutedKernelReply, and building cards
		// from those reports a successful project mutation that never happened.
		if len(resp.ProjectResultCards) == 0 && !chatResponseTurnFailed(resp) {
			resp.ProjectResultCards = projectResultCardsFromExecuted(resp.ExecutedKernelReply)
		}
		goalID := firstNonEmpty(resp.GoalID, goal.GoalID)
		s.applyChatContextFlowMark(&resp) // LAUNCHER-BRIDGE-BE-1（338）：流标记默认值（launcher 分支自标保持，工程绑定态默认 project）
		ensureChatResponseMessageProtocol(&resp)
		resp.Artifacts = mergeArtifactSummaries(resp.Artifacts, artifactSummariesFromExecuted(resp.ExecutedKernelReply))
		resp.Artifacts = mergeArtifactSummaries(resp.Artifacts, s.artifactsFromDialogueMediaReferences(req.Message, resp.Reply, conversationID, goalID, firstNonEmpty(resp.RunID, goal.RunID), attachmentScope))
		resp.Artifacts = mergeArtifactSummaries(resp.Artifacts, requestArtifacts)
		s.attachInteractionRequests(&resp)
		if strings.TrimSpace(resp.Reply) != "" {
			historyData := chatResponseHistoryData(resp, map[string]any{
				"artifacts": artifactSummaryRows(resp.Artifacts),
			})
			if len(resp.ProjectResultCards) > 0 {
				historyData["project_result_cards"] = resp.ProjectResultCards
			}
			if resp.Presentation != nil {
				historyData["presentation"] = resp.Presentation
			}
			if history := s.harness.RecordConversationNodeForProjectWithData(r.Context(), projectPath, "vit", resp.Reply, goalID, resp.RunID, historyData); len(history) > 0 {
				resp.ProjectHistory = history
			}
		}
		if len(resp.ProjectHistory) == 0 {
			resp.ProjectHistory = s.harness.ProjectHistorySummaryForProject(r.Context(), goalID, projectPath)
		}
		syncChatResponseMessageIdentityFromHistory(&resp)
		if resp.GoalStatus == "" {
			resp.GoalStatus = inferredGoalStatus(resp)
		}
		if resp.GoalSummary == "" {
			resp.GoalSummary = firstNonEmpty(goal.Summary, req.Message)
		}
		if s.logger != nil {
			s.logger.Info("[chat.artifacts] conversation=%s response_artifacts=%d request_artifacts=%d executed=%d reply_len=%d",
				conversationID, len(resp.Artifacts), len(requestArtifacts), len(resp.ExecutedKernelReply), len(resp.Reply))
		}
		responseMode := agentModeFromString(resp.AgentMode)
		if resp.AgentPlan == nil && shouldExposeAgentPlan(responseMode, resp) {
			resp.AgentPlan = simpleAgentPlan(resp.GoalID, resp.RunID, agentruntime.GoalStatus(resp.GoalStatus), resp.GoalSummary, resp.CurrentStep, resp.Error, resp.ProjectHistory)
		}
		if resp.AgentPlan != nil {
			syncAgentPlanProjectHistory(&resp)
		}
		compactStripSilenceChatResponseForTransport(&resp)
		switch {
		case resp.NeedsConfirmation || resp.GoalStatus == string(agentruntime.StatusWaitingConfirmation):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
		case resp.GoalStatus == string(agentruntime.StatusWaitingClarification):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingClarification, nil)
		case resp.GoalStatus == string(agentruntime.StatusWaitingContinue):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
		case resp.GoalStatus == string(agentruntime.StatusStopped):
			s.harness.MarkGoalStopped(goalID, firstStringFromMap(resp.ProjectHistory, "head", "commit_id"))
		case resp.GoalStatus == string(agentruntime.StatusCancelled):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusCancelled, nil)
		case resp.GoalStatus == string(agentruntime.StatusRunning):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusRunning, nil)
		case strings.TrimSpace(resp.Error) != "":
			s.harness.CompleteGoal(goalID, fmt.Errorf("%s", resp.Error))
		default:
			s.harness.CompleteGoal(goalID, nil)
		}
		if chatTurnEndsGoalOwnership(resp) {
			s.closeOrphanTaskAtTurnEnd(conversationID, goalID)
		}
		eventType := "turn.completed"
		if resp.GoalStatus == string(agentruntime.StatusStopped) {
			eventType = "turn.stopped"
		} else if strings.TrimSpace(resp.Error) != "" || resp.GoalStatus == string(agentruntime.StatusFailed) {
			eventType = "turn.failed"
		}
		s.emitTurnEvent(conversationID, eventType, resp, goal.GoalID, goal.RunID)
		writeJSON(w, status, resp)
	}

	chatContext := contextWithUserMessage(req.Context, req.Message)
	s.clearPendingMixForClipFadeGainRequest(conversationID, req.Message)

	// A natural-language confirmation is a response to the durable interaction,
	// not a new semantic request. Resolve it before any capability or semantic
	// entry router can reinterpret the text and create a second Task/Goal/Run.
	if interaction, ok := s.takePendingImprovementProposalForChat(conversationID, req.Message); ok {
		resp := s.continueImprovementProposalInteraction(r.Context(), interaction, req.Message)
		resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, req.Message)
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	// LEGAME-AUTOINTRO-1（315 / 313 设计稿 §2.2）：进入工程自动开场/重进恢复播报
	// 检查点。位置=activation+restore（前导段 activateCurrentProjectWorkspace）完成
	// 之后、pending 确认面之后（确认轮不被开场劫持）、语义入口分类之前；note 会话
	// 已在前导段早分叉排除。注入条件五项全查与幂等语义见 eduJamAutoIntroCheckpoint
	//（F5 竞态防线：本检查点只观察 activation+restore 的最终态，绝不提前写会话表
	// 或 binding）。
	if introResp, introServed := s.eduJamAutoIntroCheckpoint(r.Context(), conversationID, agentMode, req.Message); introServed {
		s.remember(conversationID, req.Message, introResp.Reply)
		writeChat(http.StatusOK, introResp)
		return
	}

	// LAUNCHER-BRIDGE-BE-1（332 拆卡 C5 / 338）：launcher 卷→工程卷桥接播报检查
	// 点。有乐局 binding 的工程由上方 315 检查点承接（binding 在案时本检查点静默
	// 让位，零干预零重写）；无 binding 工程给一句确定性摘要（工程名+最近修改时间，
	// 零 LLM）+卷切换 typed_event。触发条件、幂等与 fail-soft 边界见
	// launcherBridgeBroadcastCheckpoint。
	if bridgeResp, bridged := s.launcherBridgeBroadcastCheckpoint(r.Context(), conversationID, agentMode, req.Message); bridged {
		s.remember(conversationID, req.Message, bridgeResp.Reply)
		writeChat(http.StatusOK, bridgeResp)
		return
	}

	// The v1 capability runtime is an opt-in canary. Its Session owner is fixed
	// before any planning state is created, so legacy pending cannot consume the
	// new Proposal or Authorization.
	if resp, handled := s.handleCapabilityRuntimeCanary(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, goal); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	if !strings.HasPrefix(req.Message, "/") {
		if plan, ok := s.pendingPlanForChat(conversationID, req.Context); ok {
			if pendingPlanPlainApproval(req.Message) {
				status, response := s.resolvePendingPlanDecision(r.Context(), plan.ID, "approve")
				resp := chatResponseFromPendingPlanDecision(conversationID, response, agentModeFromContext(plan.Context))
				s.remember(conversationID, req.Message, resp.Reply)
				writeChat(status, resp)
				return
			}
			if pendingPlanCanBeRevisedByMixRequest(plan, req.Message) {
				s.expirePendingPlan(plan.ID)
				if goalID, _ := goalIDsFromContext(plan.Context); goalID != "" {
					s.clearGoalContinuation(goalID)
				}
				if s != nil && s.logger != nil {
					s.logger.Info("[chat.pending] expired mix confirmation for revised request conversation=%s plan=%s message=%q", conversationID, plan.ID, req.Message)
				}
			} else {
				projectHistory := s.harness.ProjectHistorySummaryForProject(r.Context(), goal.GoalID, projectPath)
				pendingAgentMode := agentModeFromContext(plan.Context)
				resp := ChatResponse{
					ConversationID:    conversationID,
					AgentMode:         pendingAgentMode,
					Reply:             "当前操作仍在等待确认，请先确认执行或取消。",
					AgentPlan:         agentPlanForMode(pendingAgentMode, agentPlanFromPendingPlan(plan, agentruntime.StatusWaitingConfirmation, projectHistory)),
					NeedsConfirmation: true,
					PlanID:            plan.ID,
					Preview:           plan.Preview,
					Workflow:          plan.Workflow,
					WorkflowData:      plan.WorkflowData,
					Commands:          compactAgentLoopDecisionsForResponse(plan.Decisions),
					GoalStatus:        string(agentruntime.StatusWaitingConfirmation),
					ProjectHistory:    projectHistory,
				}
				s.attachInteractionRequests(&resp)
				s.remember(conversationID, req.Message, resp.Reply)
				writeChat(http.StatusOK, resp)
				return
			}
		}
	}

	if isPendingConfirmationStatusQuestion(req.Message) {
		if plan, ok := s.pendingPlanForChat(conversationID, req.Context); ok {
			pendingAgentMode := agentModeFromContext(plan.Context)
			resp := ChatResponse{
				ConversationID:    conversationID,
				AgentMode:         pendingAgentMode,
				AgentPlan:         agentPlanForMode(pendingAgentMode, agentPlanFromPendingPlan(plan, agentruntime.StatusWaitingConfirmation, nil)),
				Reply:             "还没有执行。上一项操作仍在等待确认，请先确认执行或取消。",
				NeedsConfirmation: true,
				PlanID:            plan.ID,
				Preview:           plan.Preview,
				Workflow:          plan.Workflow,
				WorkflowData:      plan.WorkflowData,
				Commands:          compactAgentLoopDecisionsForResponse(plan.Decisions),
			}
			s.attachInteractionRequests(&resp)
			s.remember(conversationID, req.Message, resp.Reply)
			writeChat(http.StatusOK, resp)
			return
		}
	}

	if resp, handled := s.handleDevChatCommand(r.Context(), conversationID, req); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	// LAUNCHER-CHAT-BE-1（332 拆卡 C4）：launcher 流确定性意图路由（零 LLM）。
	// 条件=context.launcher=true 且无活跃工程（F11 无工程态；有工程时跨工程
	// 意图归 C5 治理链，此处不路由）。位于 pending 确认/开发命令之后、语义
	// 入口之前——确定性词汇路由先于 LLM 轮（M3-C4-AUTO-INTENT-1 先例）。
	// 意图命中→directive/结果卡/说明三分支；意图不明→不拦截照旧走 LLM。
	// 红线：不触 authority/pendingmanager——directive 只是回执字段，打开动作
	// 由 UI 执行（设计稿 §4.3 写者不变式），本轮不产生确认面。
	if resp, handled := s.handleLauncherFlowChat(r.Context(), req.Context, conversationID, req.Message, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	// SHELL-6（池序 367）：工程面跨工程意图确定性路由（零 LLM）。条件=宿主已
	// 播报工程进入（user_entered_project 会话事实——launcher 分支副门的补集）：
	// 工程面对话（及进入过工程后的启动台回访会话）说 新建/打开工程 → directive
	// 回执由 UI 自动经桥执行，跨工程治理确认由宿主按需出页内三键卡（337 语义）。
	// 修复缺陷：22:49 工程面「新建工程」裸落 LLM 4 调用 → 纯文字「要确认」→
	// 无可交互确认面。红线与 launcher 分支一致：不触 authority/pendingmanager，
	// 不产生 chat 确认面（NeedsConfirmation 恒 false）。
	if resp, handled := s.handleProjectFlowChat(r.Context(), conversationID, req.Message, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	if resp, handled := s.handlePendingPluginParameterTreatmentChat(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	if resp, handled := s.handlePendingMixTreatmentChat(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	if resp, handled := s.handlePendingMixTickChat(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	// M3-C4-AUTO-INTENT-1: the section-automation choreography chain takes over
	// deterministically before any LLM turn (INTENT-WIRE pre-model takeover
	// precedent): time-varying phrases with a semantic-result word or a
	// treatment verb arm here; everything else falls through untouched. The
	// readback entry ("读回刚才那条线") answers from the last executed
	// choreography without arming.
	if resp, handled := s.handleAutomationChoreoReadback(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if resp, handled := s.handleAutomationChoreoChat(r.Context(), conversationID, ChatRequest{
		ConversationID: conversationID,
		Message:        req.Message,
		Context:        chatContext,
		Attachments:    req.Attachments,
		ArtifactRefs:   req.ArtifactRefs,
	}, agentMode); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	if messagePlainMixApproval(req.Message) && !s.hasPendingConfirmationForChat(conversationID, chatContext) &&
		!s.hasActiveFreeStateReasoningLoop(conversationID) {
		resp := ChatResponse{
			ConversationID: conversationID,
			AgentMode:      agentMode,
			Reply:          "我没有找到正在等待确认的混音动作，所以这句确认不会执行任何操作。请先告诉我要调整什么，或重新提出具体的混音修改。",
			GoalStatus:     string(agentruntime.StatusCompleted),
			StopReason:     "plain_approval_without_pending_confirmation",
		}
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}

	cfg, cfgPath, err := config.Load()
	if err != nil {
		writeChat(http.StatusOK, ChatResponse{
			ConversationID: conversationID,
			Reply:          "VitAgent started, but reading AI config failed: " + err.Error(),
			Error:          err.Error(),
		})
		return
	}
	if !cfg.Complete() {
		writeChat(http.StatusOK, ChatResponse{
			ConversationID: conversationID,
			Reply:          fmt.Sprintf("VitAgent started, but AI config is incomplete. Please configure %s or VIT_AGENT_LLM_* environment variables.", cfgPath),
			Error:          "llm_config_incomplete",
		})
		return
	}

	if shouldUseAgentLoop(req.Message, chatContext) {
		// G3-ATTRIB-1 冷启动供给：pull 模式的 goal 上下文携带 engine_snapshot
		// （仅 goal 面注入；直连管线与非 goal 分支继续用原 req.Context，字节不变）。
		agentLoopReq := req
		agentLoopReq.Context = s.contextWithPullEngineSnapshot(conversationID, agentLoopReq.Context)
		resp, handled := s.runAgentLoopChat(r.Context(), conversationID, agentLoopReq, cfg)
		if handled {
			s.remember(conversationID, req.Message, resp.Reply)
			writeChat(http.StatusOK, resp)
			return
		}
	}

	// INTENT-WIRE-FIX-1: the boxed-range split plan is a deterministic two-cut
	// proposal (end cut before start cut) whose order the kernel requires. When
	// the phrase+ranges gate hits, take over before the LLM call so a
	// model-emitted envelope can no longer preempt the plan with a random (and
	// roughly half the time kernel-rejected) cut order. Every other intent form
	// keeps its post-envelope fallback below (synthesizeLocalDAWCommands).
	if splitCommands := synthesizeClipRangeSplitCommandsPreModel(req.Message, chatContext); len(splitCommands) > 0 {
		resp, handled := s.chatResponseForCommands(r.Context(), conversationID, req.Message, "已按框选范围生成拆分提案。", splitCommands, chatContext)
		if handled {
			s.remember(conversationID, req.Message, resp.Reply)
			writeChat(http.StatusOK, resp)
			return
		}
	}

	assembly, assemblyReport, _ := s.buildAssemblyWithReport(r.Context(), conversationID, req.Message, req.Context)
	promptStats := assembly.Stats.Map()
	for key, value := range assemblyReport.PromptStatsExtras() {
		promptStats[key] = value
	}
	goalID, _ := goalIDsFromContext(req.Context)
	resp, err := s.llm.CompleteRequest(r.Context(), cfg, llm.Request{
		Messages: assembly.Messages,
		Metadata: llm.RequestMetadata{
			Source:            "chat",
			ConversationID:    conversationID,
			GoalID:            goalID,
			PromptFingerprint: assembly.Fingerprint,
			PromptStats:       promptStats,
		},
	})
	if err != nil {
		writeChat(http.StatusOK, ChatResponse{
			ConversationID: conversationID,
			Reply:          "Ask Vit AI call failed: " + err.Error(),
			Error:          err.Error(),
		})
		return
	}
	raw := resp.Text
	env := parseModelEnvelope(raw)
	if strings.TrimSpace(env.Reply) == "" {
		env.Reply = strings.TrimSpace(raw)
	}

	if libraryCommands := synthesizePluginLibraryCommands(req.Message); len(libraryCommands) > 0 && !looksLikePluginGrabberLoadIntent(req.Message) {
		env.Commands = libraryCommands
	}
	if len(env.Commands) == 0 {
		env.Commands = synthesizeLocalDAWCommands(req.Message, chatContext)
	}
	if len(env.Commands) == 0 && !legacyChatBroadMixRequestNeedsObservation(req.Message) {
		env.Commands = synthesizePluginGrabberLoadCommands(req.Message, chatContext)
	}
	// AGENT-SENDROUTE-SEMANTICS-1: concrete send-structure requests (share
	// phrasing plus >=2 named source tracks) take the send workflow before the
	// broad-mix observation gate; they are structural requests, not broad ones.
	if sendReq, ok := s.coerceSendTopologyConnectRequest(r.Context(), req.Message, chatContext); ok && !chatCommandsContainSendRoute(env.Commands) {
		resp := s.runSendTopologyConnectWorkflow(r.Context(), conversationID, req.Message, chatContext, sendReq)
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if resp, blocked := s.legacyChatBroadMixWriteBlockedResponse(r.Context(), conversationID, req.Message, env.Commands, chatContext); blocked {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if workflowCmd, ok := coercePluginGrabberLoadCommand(env.Commands, req.Message, chatContext); ok {
		resp := s.runPluginGrabberLoadWorkflow(r.Context(), conversationID, req.Message, chatContext, workflowCmd)
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if workflowCmd, ok := coercePluginGrabberExplainCommand(env.Commands, req.Message, chatContext); ok {
		resp := s.runPluginGrabberExplainWorkflow(r.Context(), conversationID, req.Message, chatContext, workflowCmd)
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if resp, handled := s.chatResponseForCommands(r.Context(), conversationID, req.Message, env.Reply, env.Commands, chatContext); handled {
		s.remember(conversationID, req.Message, resp.Reply)
		writeChat(http.StatusOK, resp)
		return
	}
	if len(env.Commands) == 0 {
		reply := sanitizeUserReply(env.Reply, s.harness.UserStateSummary(r.Context()), req.Message)
		s.remember(conversationID, req.Message, reply)
		writeChat(http.StatusOK, ChatResponse{ConversationID: conversationID, Reply: reply})
		return
	}
}

func (s *Server) planModeBlockedResponse(ctx context.Context, conversationID, userMessage string, decisions []policy.Decision, chatContext map[string]any) (ChatResponse, bool) {
	if agentModeFromContext(chatContext) != agentModePlan {
		return ChatResponse{}, false
	}
	blocked := planModeBlockedDecisions(decisions)
	if len(blocked) == 0 {
		return ChatResponse{}, false
	}
	names := decisionNames(blocked)
	reply := "计划模式不会执行工程修改或高风险写入。本次已阻止：" + strings.Join(names, ", ") + "。切换到默认模式或目标模式后才能执行。"
	steps := make([]AgentPlanStep, 0, len(decisions))
	for _, decision := range decisions {
		status := "pending"
		if planModeDecisionBlocked(decision) {
			status = "cancelled"
		}
		steps = append(steps, AgentPlanStep{
			ID:          decisionDisplayName(decision),
			Description: decisionDisplayName(decision),
			Status:      status,
			Metadata:    map[string]any{"risk": string(decision.Risk), "reason": decision.Reason},
		})
	}
	projectPath := projectPathFromChatContext(chatContext)
	goalID, runID := goalIDsFromContext(chatContext)
	projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
	return ChatResponse{
		ConversationID: conversationID,
		Reply:          reply,
		AgentMode:      agentModePlan,
		Commands:       decisions,
		GoalStatus:     string(agentruntime.StatusCompleted),
		GoalSummary:    firstNonEmpty(strings.TrimSpace(userMessage), "Plan mode"),
		ProjectHistory: projectHistory,
		AgentPlan: &AgentPlan{
			GoalID:         goalID,
			RunID:          runID,
			Status:         string(agentruntime.StatusCompleted),
			Summary:        "Plan mode: project changes not executed",
			Steps:          steps,
			FailureReason:  "计划模式不会执行工程修改或高风险写入。",
			ProjectHistory: projectHistory,
		},
	}, true
}

func (s *Server) legacyChatBroadMixWriteBlockedResponse(ctx context.Context, conversationID, userMessage string, commands []map[string]any, chatContext map[string]any) (ChatResponse, bool) {
	decisions := policy.Analyze(commands)
	return s.legacyChatBroadMixDecisionBlockedResponse(ctx, conversationID, userMessage, decisions, chatContext)
}

func (s *Server) legacyChatBroadMixDecisionBlockedResponse(ctx context.Context, conversationID, userMessage string, decisions []policy.Decision, chatContext map[string]any) (ChatResponse, bool) {
	if len(decisions) == 0 {
		return ChatResponse{}, false
	}
	if !legacyChatBroadMixRequestNeedsObservation(userMessage) {
		return ChatResponse{}, false
	}
	if legacyChatExplicitPluginOrRawRequest(userMessage) {
		return ChatResponse{}, false
	}
	blocked := legacyChatBroadMixBlockedDecisions(decisions)
	if len(blocked) == 0 {
		return ChatResponse{}, false
	}
	names := decisionNames(blocked)
	reply := "我不会直接给宽泛的混音目标加载效果器或写参数。先做一次 mix.request_observation，基于当前轨道/音频的实际观察给出建议；你确认一个具体小动作后，我再执行可撤回的单步调整。已拦截本次旧流程动作：" + strings.Join(names, ", ") + "。"
	return ChatResponse{
		ConversationID: conversationID,
		Reply:          reply,
		Commands:       decisions,
		GoalStatus:     string(agentruntime.StatusCompleted),
		ProjectHistory: s.harness.ProjectHistorySummaryForProject(ctx, "", projectPathFromChatContext(chatContext)),
	}, true
}

func legacyChatBroadMixBlockedDecisions(decisions []policy.Decision) []policy.Decision {
	blocked := make([]policy.Decision, 0, len(decisions))
	for _, decision := range decisions {
		if legacyChatBroadMixDecisionBlocked(decision) {
			blocked = append(blocked, decision)
		}
	}
	return blocked
}

func legacyChatBroadMixDecisionBlocked(decision policy.Decision) bool {
	name := legacyChatDecisionName(decision)
	switch name {
	case "rack_add_node", "rack.add_node", "plugin.load_to_rack", "instantiate_plugin", "plugin.instantiate",
		"plugin_grabber_load_and_get_params", "plugin_grabber.load_and_get_params",
		"plugin_grabber_apply_eq_edits", "plugin_grabber.apply_eq_edits",
		"plugin_grabber_apply_compressor_controls", "plugin_grabber.apply_compressor_controls",
		"plugin_grabber_apply_limiter_controls", "plugin_grabber.apply_limiter_controls",
		"plugin_grabber_apply_gate_expander_controls", "plugin_grabber.apply_gate_expander_controls",
		"plugin_grabber_apply_transient_shaper_controls", "plugin_grabber.apply_transient_shaper_controls",
		"plugin_grabber_apply_multiband_controls", "plugin_grabber.apply_multiband_controls",
		"plugin_grabber_apply_de_esser_controls", "plugin_grabber.apply_de_esser_controls",
		"set_plugin_param", "plugin.set_parameter", "plugin_set_parameter",
		"set_volume", "track.volume",
		"track.send.connect", "track_send_connect",
		"track.send.set_amount", "track_send_set_amount",
		"track.send.disconnect", "track_send_disconnect",
		"track.send.set_fx_role", "track_send_set_fx_role",
		"control_add_macro", "control.add_macro", "rack.add_macro", "control_add_binding", "control.add_binding":
		return true
	default:
		return false
	}
}

func legacyChatDecisionName(decision policy.Decision) string {
	for _, value := range []string{
		decision.Name,
		policy.CommandName(decision.Command),
		cleanContextText(decision.Command["cmd"]),
		cleanContextText(decision.Command["command"]),
		cleanContextText(decision.Command["action"]),
		cleanContextText(decision.Command["tool"]),
	} {
		if text := strings.ToLower(strings.TrimSpace(value)); text != "" {
			return text
		}
	}
	return ""
}

func legacyChatBroadMixRequestNeedsObservation(userText string) bool {
	if legacyChatVolumeMixRequestNeedsObservation(userText) {
		return true
	}
	text := strings.ToLower(strings.TrimSpace(userText))
	if text == "" {
		return false
	}
	return legacyChatTextHasAny(text,
		"混音", "缩混", "声音处理", "调一下", "处理一下",
		"主唱", "人声", "vocal", "lead vocal",
		"靠前", "往前", "提升响度", "响度", "更亮", "明亮", "浑浊", "刺耳",
		"低频", "低中频", "空间感", "加一点空间", "动态", "压缩",
		"mix", "mixing", "loudness", "louder", "forward", "mud", "muddy", "harsh", "bright", "space", "reverb", "dynamic",
	)
}

func legacyChatVolumeMixRequestNeedsObservation(userText string) bool {
	text := strings.ToLower(strings.TrimSpace(userText))
	if text == "" {
		return false
	}
	return legacyChatTextHasAny(text,
		"\u592a\u54cd", "\u592a\u5927", "\u592a\u5c0f", "\u538b\u4f4e", "\u964d\u4f4e", "\u4e0b\u8c03", "\u8c03\u4f4e",
		"\u63d0\u9ad8", "\u63d0\u5347", "\u4e0a\u8c03", "\u8c03\u9ad8", "\u97f3\u91cf", "\u7535\u5e73", "\u589e\u76ca",
		"too loud", "too quiet", "volume", "level", "gain", "lower", "reduce", "decrease", "raise", "boost", "increase",
	)
}

func legacyChatExplicitPluginOrRawRequest(userText string) bool {
	text := strings.ToLower(strings.TrimSpace(userText))
	if text == "" {
		return false
	}
	hasExplicitVerb := legacyChatTextHasAny(text,
		"加载", "挂载", "打开", "学习", "抓手", "插入", "新增",
		"设置参数", "写参数", "改参数", "调参数",
		"load", "insert", "open", "learn", "grabber", "set parameter", "write parameter",
	)
	hasPluginObject := legacyChatTextHasAny(text,
		"插件", "效果器", "均衡器", "压缩器", "混响", "延迟",
		"plugin", "vst", "eq", "compressor", "reverb", "delay", "tdr", "nova", "zl",
	)
	hasRawParam := legacyChatTextHasAny(text, "param_id", "parameter id", "参数 id", "归一化", "normalized")
	return hasRawParam || (hasExplicitVerb && hasPluginObject)
}

func legacyChatTextHasAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func pendingPlanPlainApproval(message string) bool {
	return messagePlainMixApproval(message)
}

func chatResponseFromPendingPlanDecision(conversationID string, response map[string]any, fallbackMode string) ChatResponse {
	if len(response) == 0 {
		return ChatResponse{
			ConversationID: conversationID,
			AgentMode:      fallbackMode,
			Reply:          "确认已处理。",
			GoalStatus:     string(agentruntime.StatusCompleted),
		}
	}
	mode := firstNonEmpty(cleanContextText(response["agent_mode"]), fallbackMode)
	reply := firstNonEmpty(cleanContextText(response["reply"]), cleanContextText(response["message"]))
	if strings.TrimSpace(reply) == "" {
		reply = "确认已处理。"
	}
	resp := ChatResponse{
		ConversationID:            conversationID,
		GoalID:                    cleanContextText(response["goal_id"]),
		RunID:                     cleanContextText(response["run_id"]),
		Reply:                     reply,
		AgentMode:                 mode,
		NeedsConfirmation:         boolValue(response["needs_confirmation"]),
		PlanID:                    firstNonEmpty(cleanContextText(response["next_plan_id"]), cleanContextText(response["plan_id"])),
		Preview:                   cleanContextText(response["preview"]),
		Workflow:                  cleanContextText(response["workflow"]),
		WorkflowData:              mapValue(response["workflow_data"]),
		ExecutedKernelReply:       compactAgentLoopExecutedForResponse(mapRowsFromAny(response["executed_kernel_reply"])),
		ProjectResultCards:        mapRowsFromAny(response["project_result_cards"]),
		GoalStatus:                cleanContextText(response["goal_status"]),
		GoalSummary:               cleanContextText(response["goal_summary"]),
		CurrentStep:               cleanContextText(response["current_step"]),
		CompletedSteps:            chatIntValue(response["completed_steps"]),
		StopReason:                cleanContextText(response["stop_reason"]),
		LimitType:                 cleanContextText(response["limit_type"]),
		ProjectHistory:            mapValue(response["project_history"]),
		TypedEvents:               mapRowsFromAny(response["typed_events"]),
		AcousticPackageStatus:     mapValue(response["acoustic_package_status"]),
		AcousticPackageStatusPath: cleanContextText(response["acoustic_package_status_path"]),
		Error:                     cleanContextText(response["error"]),
	}
	resp.Commands = compactAgentLoopDecisionsForResponse(resp.Commands)
	// FIX-PLAN-STALE-STATUS-1: the unanswerable-plan receipts intentionally
	// carry an empty goal_status (nothing was executed); the refill fallback
	// below must not turn that into completed/failed on the chat projection.
	// FIX-GOALSTATUS-FORGERY-SWEEP-1: the exemption set is shared with the
	// interaction-face receipts via receiptCarriesNoGoalStatus.
	if resp.GoalStatus == "" && !receiptCarriesNoGoalStatus(resp.StopReason) {
		if boolValue(response["blocked"]) || strings.EqualFold(cleanContextText(response["status"]), "error") {
			resp.GoalStatus = string(agentruntime.StatusFailed)
		} else if resp.NeedsConfirmation {
			resp.GoalStatus = string(agentruntime.StatusWaitingConfirmation)
		} else {
			resp.GoalStatus = string(agentruntime.StatusCompleted)
		}
	}
	if resp.NeedsConfirmation {
		if nextPlanID := cleanContextText(response["next_plan_id"]); nextPlanID != "" {
			resp.PlanID = nextPlanID
		}
	} else if !strings.EqualFold(resp.GoalStatus, string(agentruntime.StatusWaitingConfirmation)) {
		resp.PlanID = ""
	}
	if agentPlan := chatAgentPlanFromAny(response["agent_plan"]); agentPlan != nil {
		resp.AgentPlan = agentPlanForMode(mode, agentPlan)
	}
	if artifactsValue, ok := response["artifacts"]; ok {
		appendArtifactSummariesFromValue(&resp.Artifacts, artifactsValue)
		resp.Artifacts = mergeArtifactSummaries(nil, resp.Artifacts)
	}
	return resp
}

func chatIntValue(value any) int {
	switch n := value.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case int32:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	case json.Number:
		i, _ := strconv.Atoi(n.String())
		return i
	default:
		i, _ := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
		return i
	}
}

func chatAgentPlanFromAny(value any) *AgentPlan {
	switch plan := value.(type) {
	case *AgentPlan:
		return plan
	case AgentPlan:
		out := plan
		return &out
	case map[string]any:
		data, err := json.Marshal(plan)
		if err != nil {
			return nil
		}
		var out AgentPlan
		if err := json.Unmarshal(data, &out); err != nil {
			return nil
		}
		return &out
	default:
		return nil
	}
}

func (s *Server) legacyPendingPlanBroadMixBlockedConfirmResponse(ctx context.Context, planID string, plan PendingPlan, goalID, runID, agentMode, projectPath string) (map[string]any, bool) {
	if pendingPlanIsMixTreatmentPreparation(plan) || pendingPlanHasQualifiedSemanticPluginSelection(plan) || pendingPlanIsConfirmedSendTopology(plan) {
		return nil, false
	}
	userMessage := legacyPendingPlanUserMessage(plan)
	if !legacyChatBroadMixRequestNeedsObservation(userMessage) || legacyChatExplicitPluginOrRawRequest(userMessage) {
		return nil, false
	}
	blocked := legacyChatBroadMixBlockedDecisions(plan.Decisions)
	if len(blocked) == 0 {
		return nil, false
	}
	names := decisionNames(blocked)
	message := "已拦截：这个确认计划来自宽泛混音请求，不能直接加载效果器、学习插件或写参数。请先让 Ask Vit 执行 mix.request_observation，听感/工程观察明确后，再确认一个具体的小步调整。被拦截动作：" + strings.Join(names, ", ") + "。"
	if s != nil && s.harness != nil {
		s.harness.CompleteGoal(goalID, nil)
	}
	projectHistory := map[string]any{}
	if s != nil && s.harness != nil {
		projectHistory = s.harness.RecordConversationNodeForProject(ctx, projectPath, "vit", message, goalID, runID)
		if len(projectHistory) == 0 {
			projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		}
	}
	response := map[string]any{
		"status":          "ok",
		"message":         message,
		"plan_id":         planID,
		"goal_id":         goalID,
		"run_id":          runID,
		"agent_mode":      agentMode,
		"goal_status":     string(agentruntime.StatusCompleted),
		"blocked":         true,
		"blocked_actions": names,
	}
	if len(projectHistory) > 0 {
		response["project_history"] = projectHistory
	}
	return response, true
}

// A target-3 selection is already a bounded user decision over exact local
// catalog facts. Let that one exact rack_add_node reach its normal confirmation
// without weakening the guard for arbitrary broad-mix loading plans.
func pendingPlanHasQualifiedSemanticPluginSelection(plan PendingPlan) bool {
	if plan.Workflow != pluginGrabberLoadCommand || !boolValue(plan.Context["semantic_plugin_recommendation_selection"]) {
		return false
	}
	candidate := firstMapFromAny(plan.Context["semantic_plugin_recommendation_candidate"])
	wantTrack := firstStringFromMap(plan.Context, "selected_track_id", "selected_plugin_track_id")
	wantPath := firstStringFromMap(candidate, "plugin_path")
	wantIdentifier := firstStringFromMap(candidate, "identifier")
	if wantTrack == "" || wantPath == "" || len(plan.Decisions) != 1 {
		return false
	}
	command := workflowCommandArgs(plan.Decisions[0].Command)
	if firstStringFromMap(command, "cmd", "command") != "rack_add_node" ||
		firstStringFromMap(command, "track_id") != wantTrack ||
		!strings.EqualFold(firstStringFromMap(command, "plugin_path"), wantPath) {
		return false
	}
	if wantIdentifier != "" && !strings.EqualFold(firstStringFromMap(command, "plugin_identifier"), wantIdentifier) {
		return false
	}
	return true
}

// pendingPlanExecutionContext converts a server-verified target-3 choice into
// the narrow, in-process harness authorization needed for exactly one plug-in
// load. Keeping this token out of the persisted/client payload prevents a
// caller from asserting that an arbitrary broad-mix load was selected.
func pendingPlanExecutionContext(plan PendingPlan) (map[string]any, error) {
	if pendingPlanIsConfirmedSendTopology(plan) {
		ids := sendSourceIDsFromPlanWorkflowData(plan.WorkflowData)
		if len(ids) == 0 {
			return plan.Context, nil
		}
		return harness.AuthorizeSendTopologyConnect(plan.Context, ids), nil
	}
	if !pendingPlanHasQualifiedSemanticPluginSelection(plan) {
		return plan.Context, nil
	}
	receipt, found, err := semanticValidatePCAAdmissionReceipt(plan, "", "")
	if err != nil {
		return nil, err
	}
	if !found {
		return plan.Context, nil
	}
	command := workflowCommandArgs(plan.Decisions[0].Command)
	return harness.AuthorizeProcessorSelectionLoad(
		plan.Context,
		firstStringFromMap(command, "track_id"),
		firstStringFromMap(command, "plugin_path"),
		receipt.Identifier,
		processorattestation.EligibilityRequirement{ProcessorFamily: receipt.ProcessorFamily},
		receipt.SubjectKey, receipt.BinaryFingerprint, receipt.AttestationID,
	), nil
}

func pendingPlanIsMixTreatmentPreparation(plan PendingPlan) bool {
	if boolValue(plan.Context["mix_treatment_preparation"]) || boolValue(plan.WorkflowData["mix_treatment_preparation"]) {
		return true
	}
	for _, row := range []map[string]any{
		mapValue(plan.Context["mix_treatment_preparation_plan"]),
		mapValue(plan.WorkflowData["mix_treatment_preparation_plan"]),
	} {
		if cleanContextText(row["schema_version"]) == "mix_treatment_preparation.v0" {
			return true
		}
	}
	return false
}

func legacyPendingPlanUserMessage(plan PendingPlan) string {
	if plan.GoalContinuation != nil {
		for _, value := range []string{
			cleanContextText(plan.GoalContinuation.UserText),
			cleanContextText(plan.GoalContinuation.Summary),
			cleanContextText(plan.GoalContinuation.Context["user_message"]),
		} {
			if strings.TrimSpace(value) != "" {
				return value
			}
		}
	}
	for _, value := range []string{
		cleanContextText(plan.Context["user_message"]),
		cleanContextText(plan.WorkflowData["user_message"]),
		cleanContextText(plan.WorkflowData["intent"]),
		cleanContextText(plan.WorkflowData["user_intent"]),
		cleanContextText(plan.WorkflowData["goal"]),
	} {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func planModeBlockedDecisions(decisions []policy.Decision) []policy.Decision {
	blocked := make([]policy.Decision, 0, len(decisions))
	for _, decision := range decisions {
		if planModeDecisionBlocked(decision) {
			blocked = append(blocked, decision)
		}
	}
	return blocked
}

func planModeDecisionBlocked(decision policy.Decision) bool {
	spec, ok := commandSpecForDecision(decision)
	if !ok {
		return decision.Risk != policy.RiskDirect
	}
	if spec.MutatesProject {
		return true
	}
	if spec.Category == "web" {
		return false
	}
	if spec.Category == "shell" {
		return true
	}
	if spec.Category == "workspace" && spec.RiskLevel != tools.RiskDirect {
		return true
	}
	if spec.Category == "project_history" && spec.RiskLevel != tools.RiskDirect {
		return true
	}
	return spec.RiskLevel == tools.RiskConfirm
}

func commandSpecForDecision(decision policy.Decision) (tools.CommandSpec, bool) {
	catalog := tools.DefaultCatalog()
	if name := strings.TrimSpace(decision.Name); name != "" {
		if spec, ok := catalog.LookupCommand(name); ok {
			return spec, true
		}
		if spec, ok := catalog.LookupTool(name); ok {
			return spec, true
		}
	}
	if cmdName := policy.CommandName(decision.Command); strings.TrimSpace(cmdName) != "" {
		if spec, ok := catalog.LookupCommand(cmdName); ok {
			return spec, true
		}
		if spec, ok := catalog.LookupTool(cmdName); ok {
			return spec, true
		}
	}
	if toolName := strings.TrimSpace(fmt.Sprint(decision.Command["tool"])); toolName != "" && toolName != "<nil>" {
		if spec, ok := catalog.LookupTool(toolName); ok {
			return spec, true
		}
	}
	return tools.CommandSpec{}, false
}

func decisionNames(decisions []policy.Decision) []string {
	out := make([]string, 0, len(decisions))
	for _, decision := range decisions {
		out = append(out, decisionDisplayName(decision))
	}
	return out
}

func decisionDisplayName(decision policy.Decision) string {
	if name := strings.TrimSpace(decision.Name); name != "" {
		return name
	}
	if name := policy.CommandName(decision.Command); strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	if toolName := strings.TrimSpace(fmt.Sprint(decision.Command["tool"])); toolName != "" && toolName != "<nil>" {
		return toolName
	}
	return "<unknown>"
}

func shouldExposeAgentPlan(mode string, resp ChatResponse) bool {
	if resp.AgentPlan != nil {
		return true
	}
	switch agentModeFromString(mode) {
	case agentModePlan, agentModeGoal:
		return true
	default:
		return false
	}
}

func agentPlanForMode(mode string, plan *AgentPlan) *AgentPlan {
	switch agentModeFromString(mode) {
	case agentModePlan, agentModeGoal:
		return plan
	default:
		return nil
	}
}

func (s *Server) chatResponseForCommands(ctx context.Context, conversationID, userMessage, fallbackReply string, commands []map[string]any, chatContext map[string]any) (ChatResponse, bool) {
	decisions := policy.Analyze(commands)
	if len(decisions) == 0 {
		return ChatResponse{}, false
	}
	if resp, blocked := s.legacyChatBroadMixDecisionBlockedResponse(ctx, conversationID, userMessage, decisions, chatContext); blocked {
		return resp, true
	}
	if resp, blocked := s.planModeBlockedResponse(ctx, conversationID, userMessage, decisions, chatContext); blocked {
		return resp, true
	}
	if policy.NeedsConfirmation(decisions) {
		preview, previewErr := s.confirmationPreview(ctx, decisions, chatContext)
		if previewErr != nil {
			reply := friendlyExecutionError(previewErr)
			return ChatResponse{
				ConversationID: conversationID,
				Reply:          reply,
				Commands:       decisions,
				Error:          previewErr.Error(),
			}, true
		}
		plan := PendingPlan{
			ID:        "plan_" + randomID(),
			CreatedAt: time.Now(),
			Decisions: decisions,
			Context:   chatContext,
			Preview:   preview,
		}
		s.mu.Lock()
		s.pending[plan.ID] = plan
		s.mu.Unlock()
		reply := confirmationReply(decisions)
		return ChatResponse{
			ConversationID:    conversationID,
			Reply:             reply,
			NeedsConfirmation: true,
			PlanID:            plan.ID,
			Preview:           plan.Preview,
			Commands:          decisions,
		}, true
	}

	beforeState := s.harness.UserStateSummary(ctx)
	replies, execErr := s.executeDecisions(ctx, decisions, false, chatContext)
	reply := executedReply(beforeState, s.harness.UserStateSummary(ctx), decisions, replies)
	if strings.TrimSpace(reply) == "" {
		reply = strings.TrimSpace(fallbackReply)
	}
	if strings.TrimSpace(reply) == "" {
		reply = "已完成。"
	}
	resp := ChatResponse{
		ConversationID:      conversationID,
		Reply:               reply,
		Commands:            decisions,
		ExecutedKernelReply: replies,
	}
	if execErr != nil {
		resp.Error = execErr.Error()
		resp.Reply = friendlyExecutionError(execErr)
	}
	return resp, true
}

func (s *Server) hasPendingConfirmationForChat(conversationID string, chatContext map[string]any) bool {
	if s == nil {
		return false
	}
	if _, ok := s.pendingMixTreatmentForConversation(conversationID); ok {
		return true
	}
	if _, ok := s.pendingMixTickForConversation(conversationID); ok {
		return true
	}
	if _, ok := s.pendingPlanForChat(conversationID, chatContext); ok {
		return true
	}
	return false
}

func (s *Server) pendingPlanForChat(conversationID string, chatContext map[string]any) (PendingPlan, bool) {
	goalID, _ := goalIDsFromContext(chatContext)
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, plan := range s.pending {
		if s.pendingPlanAliasIsStaleLocked(key, plan) {
			delete(s.pending, key)
			continue
		}
		if strings.TrimSpace(fmt.Sprint(plan.WorkflowData["conversation_id"])) == conversationID {
			return plan, true
		}
		if goalID != "" && strings.TrimSpace(fmt.Sprint(plan.Context["goal_id"])) == goalID {
			return plan, true
		}
	}
	return PendingPlan{}, false
}

func (s *Server) attachInteractionRequests(resp *ChatResponse) {
	if resp == nil || len(resp.InteractionRequests) > 0 {
		attachTypedInteractionRequests(resp)
		return
	}
	if responseNeedsConfirmationInteraction(*resp) {
		s.hydrateConfirmationResponse(resp)
	}
	if responseNeedsConfirmationInteraction(*resp) && strings.TrimSpace(resp.PlanID) != "" {
		req := s.confirmationInteractionRequest(*resp)
		if req.ID != "" {
			resp.InteractionRequests = append(resp.InteractionRequests, req)
		}
	}
	attachTypedInteractionRequests(resp)
}

func responseNeedsConfirmationInteraction(resp ChatResponse) bool {
	status := strings.ToLower(strings.TrimSpace(resp.GoalStatus))
	return resp.NeedsConfirmation ||
		status == string(agentruntime.StatusWaitingConfirmation) ||
		status == "needs_confirmation" ||
		strings.Contains(status, "waiting_confirmation") ||
		strings.Contains(status, "needs_confirmation")
}

func (s *Server) hydrateConfirmationResponse(resp *ChatResponse) {
	if resp == nil {
		return
	}
	resp.NeedsConfirmation = true
	if planID := firstNonEmpty(
		strings.TrimSpace(resp.PlanID),
		mapPlanID(resp.WorkflowData),
	); planID != "" {
		resp.PlanID = planID
	}
	if strings.TrimSpace(resp.PlanID) != "" {
		return
	}
	plan, ok := s.pendingPlanForResponse(*resp)
	if !ok {
		return
	}
	resp.PlanID = strings.TrimSpace(plan.ID)
	if strings.TrimSpace(resp.Preview) == "" {
		resp.Preview = plan.Preview
	}
	if strings.TrimSpace(resp.Workflow) == "" {
		resp.Workflow = plan.Workflow
	}
	if len(resp.WorkflowData) == 0 && len(plan.WorkflowData) > 0 {
		resp.WorkflowData = copyStringAnyMap(plan.WorkflowData)
	}
	if len(resp.Commands) == 0 && len(plan.Decisions) > 0 {
		resp.Commands = compactAgentLoopDecisionsForResponse(plan.Decisions)
	}
}

func mapPlanID(data map[string]any) string {
	if len(data) == 0 {
		return ""
	}
	return cleanContextText(data["plan_id"])
}

func (s *Server) pendingPlanForResponse(resp ChatResponse) (PendingPlan, bool) {
	conversationID := strings.TrimSpace(resp.ConversationID)
	goalID := strings.TrimSpace(resp.GoalID)
	runID := strings.TrimSpace(resp.RunID)
	workflow := strings.TrimSpace(resp.Workflow)
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, plan := range s.pending {
		if s.pendingPlanAliasIsStaleLocked(key, plan) {
			delete(s.pending, key)
			continue
		}
		if pendingPlanMatchesResponse(plan, conversationID, goalID, runID, workflow) {
			return plan, true
		}
	}
	if len(s.pending) == 1 {
		for key, plan := range s.pending {
			if s.pendingPlanAliasIsStaleLocked(key, plan) {
				delete(s.pending, key)
				continue
			}
			return plan, true
		}
	}
	return PendingPlan{}, false
}

func pendingPlanMatchesResponse(plan PendingPlan, conversationID, goalID, runID, workflow string) bool {
	if conversationID != "" {
		if cleanContextText(plan.Context["conversation_id"]) == conversationID || cleanContextText(plan.WorkflowData["conversation_id"]) == conversationID {
			return true
		}
	}
	if goalID != "" && cleanContextText(plan.Context["goal_id"]) == goalID {
		return true
	}
	if runID != "" && cleanContextText(plan.Context["run_id"]) == runID {
		return true
	}
	if workflow != "" && strings.TrimSpace(plan.Workflow) == workflow {
		return true
	}
	return false
}

func (s *Server) expirePendingPlan(planID string) {
	if s == nil {
		return
	}
	planID = strings.TrimSpace(planID)
	if planID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// FIX-PLAN-STALE-STATUS-1: explicit expiry records a retirement (with the
	// reason) so a later confirm for the expired plan answers "retired
	// (expired)" instead of the ambiguous catch-all. Only record when entries
	// were actually removed — an expire for an unknown id must not fabricate
	// evidence that the plan ever existed.
	var retired PendingPlan
	found := false
	for key, plan := range s.pending {
		if key != planID && strings.TrimSpace(plan.ID) != planID {
			continue
		}
		if !found {
			retired = plan
			if strings.TrimSpace(retired.ID) == "" {
				retired.ID = planID
			}
			found = true
		}
		delete(s.pending, key)
	}
	if found {
		s.recordPendingPlanRetirementLocked(retired, "expired")
	}
}

func pendingPlanCanBeRevisedByMixRequest(plan PendingPlan, message string) bool {
	if !pendingPlanIsMixConfirmation(plan) {
		return false
	}
	return messageRevisesPendingMixTreatment(message) || messageLooksLikePanRevisionRequest(message) || messageLooksLikeNewMixRequest(message)
}

func pendingPlanIsMixConfirmation(plan PendingPlan) bool {
	if pendingPlanHasMixWriteAction(plan) {
		return true
	}
	return false
}

func pendingPlanHasMixWriteAction(plan PendingPlan) bool {
	if plan.GoalContinuation != nil && pendingPlanToolIsMixConfirmation(plan.GoalContinuation.PendingToolCall) {
		return true
	}
	for _, decision := range plan.Decisions {
		if decisionIsMixConfirmation(decision) {
			return true
		}
	}
	return false
}

func pendingPlanToolIsMixConfirmation(call *planner.ToolCall) bool {
	if call == nil {
		return false
	}
	return textHasAny(firstNonEmpty(
		strings.TrimSpace(call.Tool),
		cleanContextText(call.Command["tool"]),
		cleanContextText(call.Args["tool"]),
		cleanContextText(call.Command["cmd"]),
		cleanContextText(call.Args["cmd"]),
	), "mix.apply_tick", "mix_apply_tick", "mix.propose_tick", "mix_propose_tick", "track.pan", "track_pan", "set_pan", "track.volume", "set_volume")
}

func decisionIsMixConfirmation(decision policy.Decision) bool {
	name := strings.ToLower(strings.TrimSpace(decision.Name))
	if textHasAny(name, "mix_apply_tick", "mix.apply_tick", "mix_propose_tick", "mix.propose_tick") {
		return true
	}
	cmd := decision.Command
	return textHasAny(firstNonEmpty(
		cleanContextText(cmd["tool"]),
		cleanContextText(cmd["cmd"]),
		cleanContextText(cmd["command"]),
		cleanContextText(cmd["action"]),
	), "mix.apply_tick", "mix_apply_tick", "mix.propose_tick", "mix_propose_tick", "track.pan", "track_pan", "set_pan", "track.volume", "set_volume")
}

func pendingPlanToolIsClipFadeGainWrite(call *planner.ToolCall) bool {
	if call == nil {
		return false
	}
	return commandNameIsClipFadeGainWrite(firstNonEmpty(
		strings.TrimSpace(call.Tool),
		cleanContextText(call.Command["tool"]),
		cleanContextText(call.Args["tool"]),
		cleanContextText(call.Command["cmd"]),
		cleanContextText(call.Args["cmd"]),
	))
}

func decisionIsClipFadeGainWrite(decision policy.Decision) bool {
	if commandNameIsClipFadeGainWrite(decision.Name) {
		return true
	}
	cmd := decision.Command
	return commandNameIsClipFadeGainWrite(firstNonEmpty(
		cleanContextText(cmd["tool"]),
		cleanContextText(cmd["cmd"]),
		cleanContextText(cmd["command"]),
		cleanContextText(cmd["action"]),
	))
}

func commandNameIsClipFadeGainWrite(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "clip.fade.set", "clip_fade_set", "clip.gain.set", "clip_gain_set":
		return true
	default:
		return false
	}
}

func messageLooksLikeNewMixRequest(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	if textHasAny(text, "为什么", "为啥", "原因", "解释", "why", "explain") {
		return false
	}
	if textHasAny(text, "确认执行", "可以执行", "执行这个", "应用这个", "apply it", "execute it", "confirm and apply") {
		return false
	}
	if textHasAny(text, "我想", "希望", "能不能", "可不可以", "帮我", "让", "把", "换", "改", "调到", "设置为", "instead", "change", "switch", "make it", "set to") &&
		textHasAny(text, "混音", "声像", "声相", "轨道", "音量", "响度", "增益", "左", "右", "中间", "居中", "靠前", "压缩", "eq", "reverb", "pan", "panning", "volume", "gain", "loudness", "track", "left", "right", "center") {
		return true
	}
	return textHasAny(text, "左 70", "右 70", "70% left", "70% right", "全左", "全右", "最左", "最右", "hard left", "hard right")
}

func (s *Server) confirmationInteractionRequest(resp ChatResponse) AgentInteractionRequest {
	planID := strings.TrimSpace(resp.PlanID)
	if planID == "" {
		return AgentInteractionRequest{}
	}
	commands := compactAgentLoopDecisionsForResponse(resp.Commands)
	payload := map[string]any{
		"plan_id":  planID,
		"preview":  resp.Preview,
		"commands": commands,
	}
	if requestContext := firstMapFromAny(resp.WorkflowData["request_context"]); len(requestContext) > 0 {
		payload["request_context"] = cloneContext(requestContext)
	}
	presentationMap := mapValue(resp.WorkflowData["proposal_presentation"])
	isCapabilityProposal := strings.EqualFold(resp.Workflow, "capability_runtime_v1") &&
		(resp.ProposalPresentation != nil || cleanContextText(presentationMap["proposal_id"]) != "")
	if isCapabilityProposal {
		for _, key := range []string{"session_id", "capability_id", "proposal_id", "proposal_revision", "action_set_hash", "project_cut_hash", "approval_mode", "proposal_presentation"} {
			if value, ok := resp.WorkflowData[key]; ok {
				payload[key] = value
			}
		}
		if _, ok := payload["proposal_presentation"]; !ok && resp.ProposalPresentation != nil {
			payload["proposal_presentation"] = resp.ProposalPresentation
		}
		if s.orchestrationRuntime != nil && s.orchestrationRuntime.Store != nil {
			if session, ok := s.orchestrationRuntime.Store.Load(cleanContextText(resp.WorkflowData["session_id"])); ok && session.ActiveProposal != nil {
				payload["action_set_hash"] = session.ActiveProposal.ActionSetHash
			}
		}
	}
	if decision, ok := firstApprovalDecision(commands); ok {
		approval := typedApprovalFromDecision(planID, decision, resp.ConversationID, resp.GoalID, resp.RunID, resp.Reply)
		payload["typed_state"] = agentprotocol.ToMap(approval)
		payload["typed_event"] = agentprotocol.ToMap(agentprotocol.NewEvent(approval, approval.Source))
	}
	kind := "confirmation"
	title := "需要确认"
	body := firstNonEmpty(strings.TrimSpace(resp.Reply), "Vit 需要你确认后再继续。")
	stage := "waiting_for_user"
	if isCapabilityProposal {
		kind = "proposal_approval"
		stage = "proposal_review"
		presentation := mapValue(payload["proposal_presentation"])
		presentationTitle := cleanContextText(presentation["title"])
		presentationConclusion := cleanContextText(presentation["conclusion"])
		if resp.ProposalPresentation != nil {
			presentationTitle = firstNonEmpty(resp.ProposalPresentation.Title, presentationTitle)
			presentationConclusion = firstNonEmpty(resp.ProposalPresentation.Conclusion, presentationConclusion)
		}
		title = firstNonEmpty(presentationTitle, "方案等待确认")
		body = firstNonEmpty(presentationConclusion, strings.TrimSpace(resp.Preview), "方案已完成分析并等待你的授权。")
	}
	req := AgentInteractionRequest{
		ID:             "interaction_" + randomID(),
		Kind:           kind,
		Type:           kind,
		Source:         "vit_agent",
		Title:          title,
		Body:           body,
		Status:         "waiting_for_user",
		Workflow:       resp.Workflow,
		Stage:          stage,
		PlanID:         planID,
		ConversationID: resp.ConversationID,
		GoalID:         resp.GoalID,
		RunID:          resp.RunID,
		Payload:        payload,
		Data:           payload,
		Actions: []AgentInteractionAction{
			{ID: "approve", Label: "确认执行", Style: "primary", Recommended: true},
			{ID: "cancel", Label: "取消", Style: "secondary"},
		},
	}
	s.storePendingInteraction(req, resp.WorkflowData)
	return req
}

func (s *Server) storePendingInteraction(req AgentInteractionRequest, data map[string]any) {
	if strings.TrimSpace(req.ID) == "" {
		return
	}
	kind := strings.TrimSpace(req.Kind)
	if kind == "" {
		kind = strings.TrimSpace(req.Type)
	}
	payload := req.Payload
	if len(payload) == 0 {
		payload = data
	}
	requestContext := map[string]any{}
	if ctx, ok := payload["request_context"].(map[string]any); ok {
		requestContext = ctx
	}
	s.mu.Lock()
	s.interactions[req.ID] = PendingInteraction{
		ID:             req.ID,
		CreatedAt:      time.Now(),
		Kind:           kind,
		Source:         req.Source,
		Workflow:       req.Workflow,
		Stage:          req.Stage,
		PlanID:         req.PlanID,
		ConversationID: req.ConversationID,
		GoalID:         req.GoalID,
		RunID:          req.RunID,
		RequestContext: requestContext,
		Payload:        payload,
		Type:           req.Type,
		Data:           data,
	}
	s.bindPendingInteractionContinuationLocked(req)
	s.mu.Unlock()
	if s.harness != nil && strings.TrimSpace(req.GoalID) != "" {
		s.harness.SetGoalStatus(req.GoalID, agentruntime.StatusWaitingConfirmation, nil)
	}
	s.persistCurrentProjectWorkspace()
}

func (s *Server) pendingImprovementProposalForConversation(conversationID string) (PendingInteraction, bool) {
	if s == nil || strings.TrimSpace(conversationID) == "" {
		return PendingInteraction{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var newest PendingInteraction
	found := false
	for _, interaction := range s.interactions {
		if interaction.ConversationID != conversationID ||
			(!strings.EqualFold(interaction.Kind, "improvement_proposal_confirmation") &&
				!strings.EqualFold(interaction.Type, "improvement_proposal_confirmation") &&
				!strings.EqualFold(interaction.Workflow, improvementProposalWorkflow)) {
			continue
		}
		if !found || interaction.CreatedAt.After(newest.CreatedAt) {
			newest, found = interaction, true
		}
	}
	return newest, found
}

func (s *Server) takePendingImprovementProposalForChat(conversationID, message string) (PendingInteraction, bool) {
	decision := actionworkflow.ClassifyConfirmation(message, true)
	if decision.Kind != actionworkflow.DecisionAccept && decision.Kind != actionworkflow.DecisionReject && !isImprovementProposalConfirmationText(message) {
		return PendingInteraction{}, false
	}
	interaction, ok := s.pendingImprovementProposalForConversation(conversationID)
	if !ok {
		return PendingInteraction{}, false
	}
	return s.takePendingInteraction(interaction.ID)
}

func isImprovementProposalConfirmationText(message string) bool {
	text := strings.TrimSpace(strings.ToLower(message))
	return strings.Contains(text, "确认") && (strings.Contains(text, "提案") || strings.Contains(text, "建议") || strings.Contains(text, "这个"))
}

func (s *Server) bindTaskIdentityToChatResponse(resp *ChatResponse) {
	if s == nil || s.harness == nil || resp == nil || strings.TrimSpace(resp.GoalID) == "" {
		return
	}
	goal := s.harness.RuntimeStatus(resp.GoalID)
	if goal.Task == nil {
		return
	}
	resp.TaskID = firstNonEmpty(resp.TaskID, goal.Task.TaskID)
	resp.OriginalIntent = firstNonEmpty(resp.OriginalIntent, goal.Task.OriginalIntent)
	resp.SliceID = firstNonEmpty(resp.SliceID, goal.Task.Run.CurrentSliceID)
	resp.TurnID = firstNonEmpty(resp.TurnID, goal.Task.Run.CurrentTurnID)
}

func (s *Server) bindPendingInteractionContinuationLocked(req AgentInteractionRequest) {
	var latestID string
	var latest DurableContinuation
	for id, item := range s.durableContinuations {
		if item.ConversationID != req.ConversationID || item.GoalID != req.GoalID || item.RunID != req.RunID {
			continue
		}
		if latestID == "" || item.UpdatedAt.After(latest.UpdatedAt) {
			latestID, latest = id, item
		}
	}
	if latestID == "" {
		return
	}
	latest.Status = ContinuationWaitingInteraction
	latest.LeaseOwner = ""
	latest.LeaseExpiresAt = time.Time{}
	latest.PendingInteraction = map[string]any{
		"status": string(agentruntime.StatusWaitingConfirmation), "interaction_id": req.ID,
		"kind": firstNonEmpty(req.Kind, req.Type), "goal_id": req.GoalID, "run_id": req.RunID,
		"task_id": latest.TaskID, "continuation_id": latest.ContinuationID,
		"requests": []any{structMap(req)},
	}
	latest.UpdatedAt = time.Now().UTC()
	if s.harness != nil {
		goal := s.harness.RuntimeStatus(req.GoalID)
		if goal.Task != nil {
			latest.TaskSemanticState = cloneTaskSemanticState(goal.Task.SemanticState)
		}
	}
	s.durableContinuations[latestID] = cloneDurableContinuation(latest)
}

func (s *Server) completePendingInteractionContinuation(interaction PendingInteraction) {
	if s == nil {
		return
	}
	retired := false
	s.mu.Lock()
	for id, item := range s.durableContinuations {
		if item.ConversationID != interaction.ConversationID || item.GoalID != interaction.GoalID || item.RunID != interaction.RunID {
			continue
		}
		if firstStringFromMap(item.PendingInteraction, "interaction_id") != interaction.ID {
			continue
		}
		item.Status = ContinuationCompleted
		item.PendingInteraction = nil
		item.UpdatedAt = time.Now().UTC()
		s.durableContinuations[id] = cloneDurableContinuation(item)
		retired = true
	}
	s.mu.Unlock()
	if retired {
		// AGENT-F5：与 interaction.pending 配对的撤卡信号。轮询派生的卡会在
		// 下一次 runtime status 刷新时自愈消失，事件让撤卡即时。
		s.emitAgentEvent(interaction.ConversationID, AgentEvent{
			Type: "interaction.resolved", GoalID: interaction.GoalID, RunID: interaction.RunID,
			ItemType: "interaction", Status: "resolved",
			Title: "交互已处理", Body: "the pending interaction was answered and its parked continuation retired",
			Payload: map[string]any{"interaction_id": interaction.ID, "kind": firstNonEmpty(interaction.Kind, interaction.Type)},
		})
	}
}

func (s *Server) takePendingInteraction(interactionID string) (PendingInteraction, bool) {
	interactionID = strings.TrimSpace(interactionID)
	if interactionID == "" {
		return PendingInteraction{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	interaction, ok := s.interactions[interactionID]
	if ok {
		delete(s.interactions, interactionID)
		// FIX-GOV-INTERACTION-TTL-1: keep a bounded retirement record so a
		// repeated respond gets an explicit idempotent receipt ("already
		// consumed at T") instead of the ambiguous expired catch-all.
		s.recordInteractionRetirementLocked(interaction, "consumed")
	}
	return interaction, ok
}

func (s *Server) restorePendingInteraction(interaction PendingInteraction) {
	if s == nil || strings.TrimSpace(interaction.ID) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interactions[interaction.ID] = interaction
}

// peekPendingInteraction is the non-consuming lookup behind surfaces that
// project a still-waiting interaction (the bare-continue gate).
func (s *Server) peekPendingInteraction(interactionID string) (PendingInteraction, bool) {
	if s == nil {
		return PendingInteraction{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	interaction, ok := s.interactions[strings.TrimSpace(interactionID)]
	return interaction, ok
}

// pendingInteractionConfirmationRequest projects a stored pending interaction
// back into an answerable interaction request with the canonical confirmation
// actions. Confirmation-shaped interactions all resolve through the same
// approve/cancel surface; kind and payload stay authoritative from the store.
func pendingInteractionConfirmationRequest(interaction PendingInteraction) (AgentInteractionRequest, bool) {
	if strings.TrimSpace(interaction.ID) == "" {
		return AgentInteractionRequest{}, false
	}
	payload := interaction.Payload
	if len(payload) == 0 {
		payload = interaction.Data
	}
	return AgentInteractionRequest{
		ID:             interaction.ID,
		Kind:           firstNonEmpty(interaction.Kind, interaction.Type, "mix_tick_confirmation"),
		Type:           firstNonEmpty(interaction.Type, interaction.Kind),
		Source:         firstNonEmpty(interaction.Source, "vit_agent"),
		Workflow:       interaction.Workflow,
		Stage:          firstNonEmpty(interaction.Stage, "pending_confirmation"),
		Title:          "待确认操作",
		Body:           firstNonEmpty(firstStringFromMap(payload, "display.summary"), firstStringFromMap(payload, "display.body"), "当前有一个待确认的操作；确认后才会继续执行。"),
		Status:         "waiting_for_user",
		ConversationID: interaction.ConversationID,
		GoalID:         interaction.GoalID,
		RunID:          interaction.RunID,
		Payload:        cloneContext(payload),
		Data:           cloneContext(interaction.Data),
		Actions: []AgentInteractionAction{
			{ID: "approve", Label: "确认执行", Style: "primary", Recommended: true},
			{ID: "cancel", Label: "取消", Style: "secondary"},
		},
	}, true
}

func capabilityInteractionConfirmationKind(decision string) string {
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case "approve", "approve_once", "approved":
		return actionworkflow.DecisionAccept
	case "cancel", "reject", "deny", "decline", "stop", "no":
		return actionworkflow.DecisionReject
	default:
		return actionworkflow.ClassifyConfirmation(decision, true).Kind
	}
}

func (s *Server) recoverMixBoardInteractionFromPayload(interactionID string, payload map[string]any) (PendingInteraction, bool) {
	if len(payload) == 0 {
		return PendingInteraction{}, false
	}
	requestContext := mapValue(payload["request_context"])
	if !legacyMixSessionWorkflowEnabled(mergeContext(requestContext, payload)) &&
		!boolValue(payload["conversational_mix"]) &&
		!boolValue(payload["ask_vit_mix_action"]) {
		return PendingInteraction{}, false
	}
	session := mixSessionFromMap(mapValue(payload["mix_session"]))
	sessionID := firstNonEmpty(session.MixSessionID, cleanContextText(payload["mix_session_id"]))
	if sessionID != "" {
		if stored, ok := s.lookupMixSession(sessionID); ok {
			session = mergeRecoveredMixSession(stored, session)
		}
	}
	if session.MixSessionID == "" {
		return PendingInteraction{}, false
	}
	data := copyStringAnyMap(payload)
	data["mix_session"] = mixSessionMap(session)
	conversationID := firstNonEmpty(cleanContextText(payload["conversation_id"]), cleanContextText(data["conversation_id"]), interactionID)
	return PendingInteraction{
		ID:             interactionID,
		CreatedAt:      time.Now(),
		Kind:           "mode_boundary",
		Source:         "mix_session",
		Workflow:       mixSessionEntryWorkflow,
		Stage:          session.State,
		ConversationID: conversationID,
		GoalID:         cleanContextText(payload["goal_id"]),
		RunID:          cleanContextText(payload["run_id"]),
		RequestContext: requestContext,
		Payload:        data,
		Type:           "mixboard_status",
		Data:           data,
	}, true
}

// recoverPendingMixTickInteractionFromPayload restores the durable native
// mix-tick confirmation after a scheduler/request boundary. Native mix-tick
// interactions are intentionally not backed by a mixboard session, so they
// need their own narrow payload recovery path when the in-memory interaction
// registry has been reloaded.
func recoverPendingMixTickInteractionFromPayload(interactionID string, payload map[string]any) (PendingInteraction, bool) {
	if len(payload) == 0 || (!strings.EqualFold(cleanContextText(payload["workflow"]), "mix_tick") &&
		!strings.EqualFold(cleanContextText(payload["kind"]), "mix_tick_confirmation") &&
		!strings.EqualFold(cleanContextText(payload["type"]), "mix_tick_confirmation")) {
		return PendingInteraction{}, false
	}
	if cleanContextText(payload["operation"]) == "" ||
		cleanContextText(payload["track_id"]) == "" ||
		cleanContextText(payload["observation_id"]) == "" {
		return PendingInteraction{}, false
	}
	requestContext := mapValue(payload["request_context"])
	conversationID := firstNonEmpty(cleanContextText(payload["conversation_id"]), cleanContextText(requestContext["conversation_id"]), interactionID)
	return PendingInteraction{
		ID: interactionID, CreatedAt: time.Now(), Kind: "mix_tick_confirmation", Type: "mix_tick_confirmation",
		Source: "pending_mix_tick_confirmation", Workflow: "mix_tick", Stage: "pending_confirmation",
		ConversationID: conversationID, GoalID: cleanContextText(payload["goal_id"]), RunID: cleanContextText(payload["run_id"]),
		RequestContext: requestContext, Payload: copyStringAnyMap(payload), Data: copyStringAnyMap(payload),
	}, true
}

func (s *Server) recoverCapabilityRuntimeInteractionFromPayload(interactionID string, payload map[string]any) (PendingInteraction, bool) {
	if s == nil || s.orchestrationRuntime == nil || s.orchestrationRuntime.Store == nil || len(payload) == 0 {
		return PendingInteraction{}, false
	}
	if !strings.EqualFold(cleanContextText(payload["workflow"]), "capability_runtime_v1") ||
		!strings.EqualFold(firstNonEmpty(cleanContextText(payload["approval_mode"]), "conversational"), "conversational") {
		return PendingInteraction{}, false
	}
	sessionID := cleanContextText(payload["session_id"])
	capabilityID := cleanContextText(payload["capability_id"])
	proposalID := cleanContextText(payload["proposal_id"])
	proposalRevision := int64(chatIntValue(payload["proposal_revision"]))
	actionSetHash := cleanContextText(payload["action_set_hash"])
	projectCutHash := cleanContextText(payload["project_cut_hash"])
	if sessionID == "" || capabilityID == "" || proposalID == "" || proposalRevision < 1 || actionSetHash == "" || projectCutHash == "" {
		return PendingInteraction{}, false
	}
	session, ok := s.orchestrationRuntime.Store.Load(sessionID)
	if !ok || session.ActiveProposal == nil || session.FrozenPlan == nil ||
		(session.Status != orchestration.StatusWaiting && session.Status != orchestration.StatusReady) ||
		session.Invocation.CapabilityID != capabilityID || session.ActiveProposal.ID != proposalID ||
		session.ActiveProposal.Revision != proposalRevision || session.ActiveProposal.ActionSetHash != actionSetHash ||
		session.ActiveProposal.ProjectCutHash != projectCutHash {
		return PendingInteraction{}, false
	}
	data := copyStringAnyMap(payload)
	requestContext := mapValue(payload["request_context"])
	conversationID := firstNonEmpty(cleanContextText(payload["conversation_id"]), session.Invocation.ConversationID, interactionID)
	return PendingInteraction{
		ID: interactionID, CreatedAt: time.Now(), Kind: "proposal_approval", Type: "proposal_approval",
		Source: "vit_agent", Workflow: "capability_runtime_v1", Stage: "proposal_review", PlanID: proposalID,
		ConversationID: conversationID, GoalID: cleanContextText(payload["goal_id"]), RunID: cleanContextText(payload["run_id"]),
		RequestContext: requestContext, Payload: data, Data: data,
	}, true
}

func writeMixBoardDiag(event string, fields map[string]any) {
	logDir := `D:\Vit_DAW\VitApp\Workspace\Logs`
	if st, err := os.Stat(logDir); err != nil || !st.IsDir() {
		logDir = os.TempDir()
	}
	row := map[string]any{
		"event":      event,
		"created_at": time.Now().Format(time.RFC3339Nano),
	}
	for key, value := range fields {
		row[key] = value
	}
	data, err := json.Marshal(row)
	if err != nil {
		return
	}
	_ = os.MkdirAll(logDir, 0o755)
	f, err := os.OpenFile(filepath.Join(logDir, "mixboard_interaction_diag.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(data, '\n'))
}

func mapKeysForDiag(row map[string]any) []string {
	if len(row) == 0 {
		return nil
	}
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	return keys
}

func (s *Server) takePendingPlan(planKey string) (PendingPlan, bool, bool) {
	planKey = strings.TrimSpace(planKey)
	if planKey == "" {
		return PendingPlan{}, false, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.pending[planKey]
	if !ok {
		stale := s.deletePendingAliasesForPlanIDLocked(planKey) > 0
		if stale {
			// FIX-PLAN-STALE-STATUS-1: alias remnants without a canonical
			// entry are evidence the plan was already handled elsewhere;
			// record them (keyed by the lookup id) so the decision face
			// answers "already retired" instead of the ambiguous catch-all.
			s.recordPendingPlanRetirementLocked(PendingPlan{ID: planKey}, "stale_alias")
		}
		return PendingPlan{}, false, stale
	}
	planID := strings.TrimSpace(plan.ID)
	if planID == "" {
		delete(s.pending, planKey)
		// Degenerate plan without a canonical id: the map key is the only
		// handle a repeat confirm can present, so record it too.
		retired := plan
		retired.ID = planKey
		s.recordPendingPlanRetirementLocked(retired, "consumed")
		return plan, true, false
	}
	if planKey != planID {
		if _, hasCanonical := s.pending[planID]; !hasCanonical {
			s.deletePendingAliasesForPlanIDLocked(planID)
			// The canonical entry is gone (handled elsewhere) while this
			// alias survived; key the retirement record by the lookup id the
			// decision face sees, keeping the plan's real workflow metadata.
			retired := plan
			retired.ID = planKey
			s.recordPendingPlanRetirementLocked(retired, "stale_alias")
			return PendingPlan{}, false, true
		}
	}
	s.deletePendingAliasesForPlanIDLocked(planID)
	// FIX-PLAN-STALE-STATUS-1: keep a bounded retirement record so a repeated
	// or late confirm gets an explicit idempotent receipt (same shape as the
	// interaction retirement log in FIX-GOV-INTERACTION-TTL-1).
	s.recordPendingPlanRetirementLocked(plan, "consumed")
	return plan, true, false
}

func (s *Server) pendingPlanAliasIsStaleLocked(key string, plan PendingPlan) bool {
	planID := strings.TrimSpace(plan.ID)
	if planID == "" || key == planID {
		return false
	}
	_, hasCanonical := s.pending[planID]
	return !hasCanonical
}

func (s *Server) deletePendingAliasesForPlanIDLocked(planID string) int {
	planID = strings.TrimSpace(planID)
	if planID == "" {
		return 0
	}
	removed := 0
	for key, plan := range s.pending {
		if key == planID || strings.TrimSpace(plan.ID) == planID {
			delete(s.pending, key)
			removed++
		}
	}
	return removed
}

func isPendingConfirmationStatusQuestion(message string) bool {
	text := strings.ToLower(strings.TrimSpace(message))
	if text == "" {
		return false
	}
	return strings.Contains(message, "\u52a0\u8f7d\u4e86\u5417") ||
		strings.Contains(message, "\u6267\u884c\u4e86\u5417") ||
		strings.Contains(message, "\u5b8c\u6210\u4e86\u5417") ||
		strings.Contains(message, "\u6210\u529f\u4e86\u5417") ||
		strings.Contains(text, "did you load") ||
		strings.Contains(text, "did it load") ||
		strings.Contains(text, "loaded yet") ||
		strings.Contains(text, "was it loaded")
}

func (s *Server) handleInteractionRespond(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	logInteractionID := ""
	logActionID := ""
	defer func() {
		if s != nil && s.logger != nil {
			s.logger.Info("[timing] http.interaction_respond total_ms=%d interaction=%s action=%s",
				time.Since(started).Milliseconds(), logInteractionID, logActionID)
		}
	}()
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	defer s.beginContinuationSensitiveInvocation()()
	s.activateCurrentProjectWorkspace(r.Context())
	defer s.syncCurrentProjectWorkspace(r.Context())
	var req InteractionRespondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	interactionID := strings.TrimSpace(req.InteractionID)
	logInteractionID = interactionID
	if interactionID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "interaction_id is required"})
		return
	}
	decision := firstNonEmpty(strings.TrimSpace(req.Decision), strings.TrimSpace(req.ActionID))
	if decision == "" {
		decision = "submit"
	}
	logActionID = decision
	payloadFields := mapValue(req.Payload["fields"])
	payloadSession := mapValue(req.Payload["mix_session"])
	writeMixBoardDiag("interaction_respond_received", map[string]any{
		"interaction_id":    interactionID,
		"decision":          decision,
		"action_id":         strings.TrimSpace(req.ActionID),
		"payload_keys":      mapKeysForDiag(req.Payload),
		"payload_user_note": cleanContextText(req.Payload["user_note"]),
		"field_user_note":   cleanContextText(payloadFields["user_note"]),
		"has_mix_session":   len(payloadSession) > 0,
		"mix_session_id":    cleanContextText(payloadSession["mix_session_id"]),
		"client_build":      cleanContextText(req.Payload["_mixboard_client_build"]),
	})
	interaction, ok := s.takePendingInteraction(interactionID)
	if !ok {
		interaction, ok = s.recoverMixBoardInteractionFromPayload(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[mixboard.interaction] recovered expired interaction=%s decision=%s session=%s client_build=%s", interactionID, decision, cleanContextText(mapValue(req.Payload["mix_session"])["mix_session_id"]), cleanContextText(req.Payload["_mixboard_client_build"]))
		}
	}
	if !ok {
		interaction, ok = recoverPendingMixTickInteractionFromPayload(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[mix.tick.interaction] recovered expired interaction=%s conversation=%s", interactionID, interaction.ConversationID)
		}
	}
	if !ok {
		interaction, ok = s.recoverCapabilityRuntimeInteractionFromPayload(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[capability.interaction] recovered expired interaction=%s session=%s proposal=%s revision=%v", interactionID, cleanContextText(req.Payload["session_id"]), cleanContextText(req.Payload["proposal_id"]), req.Payload["proposal_revision"])
		}
	}
	if !ok {
		interaction, ok = recoverPluginRecommendationInteractionFromPayload(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[plugin.recommendation] recovered workspace-transition interaction=%s decision=%s", interactionID, decision)
		}
	}
	if !ok {
		interaction, ok = recoverSemanticTreatmentInteractionFromPayload(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[semantic.treatment] recovered workspace-transition interaction=%s decision=%s", interactionID, decision)
		}
	}
	if !ok {
		interaction, ok = recoverB4PluginSelectionInteraction(interactionID, req.Payload)
		if ok && s != nil && s.logger != nil {
			s.logger.Info("[b4.plugin-selection] recovered interaction=%s decision=%s", interactionID, decision)
		}
	}
	if !ok {
		// FIX-GOV-INTERACTION-TTL-1 fail-closed receipt: an approve that finds
		// no answerable card must never be silently swallowed, and must never
		// be told the goal completed (the run9 r2 shape fabricated
		// goal_status=completed here and the driver recorded goal_completed).
		// Distinguish "already handled" (retirement log) from "not found /
		// lost" and state explicitly that nothing was executed.
		if record, retired := s.retiredInteractionRecord(interactionID); retired {
			if s.logger != nil {
				s.logger.Warn("[interaction.respond] repeated decision for retired interaction=%s decision=%s retired_at=%s reason=%s", interactionID, decision, record.RetiredAt.Format(time.RFC3339), record.Reason)
			}
			writeJSON(w, http.StatusOK, ChatResponse{
				ConversationID: interactionID,
				Reply:          "这个交互已在此前被处理或撤销（" + firstNonEmpty(record.Reason, "consumed") + "）；本次重复的决定未执行，未产生新的修改。",
				GoalStatus:     "",
				StopReason:     "interaction_already_retired",
				WorkflowData: map[string]any{
					"interaction_id":     interactionID,
					"status":             "already_retired",
					"decision_executed":  false,
					"mutation_performed": false,
					"retired_at":         record.RetiredAt.Format(time.RFC3339),
					"retire_reason":      record.Reason,
				},
			})
			return
		}
		if s.logger != nil {
			s.logger.Warn("[interaction.respond] no answerable interaction=%s decision=%s (unknown id, or lost to a workspace switch/restart)", interactionID, decision)
		}
		writeJSON(w, http.StatusOK, ChatResponse{
			ConversationID: interactionID,
			Reply:          "未找到待处理交互 " + interactionID + "：它可能从未存在，或已随工作区切换/重启丢失；本次决定未执行，未产生任何修改，目标未因此完成。",
			GoalStatus:     "",
			StopReason:     "interaction_not_found",
			WorkflowData: map[string]any{
				"interaction_id":     interactionID,
				"status":             "not_found",
				"decision_executed":  false,
				"mutation_performed": false,
				"reason_candidates":  []string{"unknown_id", "lost_to_workspace_switch", "lost_to_restart"},
			},
		})
		return
	}
	if goal := s.harness.RuntimeStatus(interaction.GoalID); goal.Status == agentruntime.StatusStopped || goal.StopRequested {
		writeJSON(w, http.StatusConflict, ChatResponse{ConversationID: interaction.ConversationID, GoalID: goal.GoalID, RunID: goal.RunID, Reply: "当前 Turn 已停止，不能继续执行待处理动作。", GoalStatus: string(agentruntime.StatusStopped), StopReason: "stop_turn_prevents_new_action"})
		return
	}
	kind := firstNonEmpty(interaction.Kind, interaction.Type)
	isMixTickInteraction := strings.EqualFold(interaction.Kind, "mix_tick_confirmation") || strings.EqualFold(interaction.Type, "mix_tick_confirmation") || strings.EqualFold(interaction.Workflow, "mix_tick")
	isMixTreatmentInteraction := strings.EqualFold(interaction.Kind, "mix_treatment_confirmation") || strings.EqualFold(interaction.Type, "mix_treatment_confirmation") || strings.EqualFold(interaction.Workflow, "mix_treatment")
	isImprovementProposalInteraction := strings.EqualFold(interaction.Kind, "improvement_proposal_confirmation") || strings.EqualFold(interaction.Type, "improvement_proposal_confirmation") || strings.EqualFold(interaction.Workflow, improvementProposalWorkflow)
	isCapabilityRuntimeInteraction := strings.EqualFold(interaction.Workflow, "capability_runtime_v1") && firstNonEmpty(cleanContextText(interaction.Data["session_id"]), cleanContextText(interaction.Payload["session_id"])) != ""
	if isCapabilityRuntimeInteraction {
		capabilityID := firstNonEmpty(cleanContextText(interaction.Data["capability_id"]), cleanContextText(interaction.Payload["capability_id"]))
		sessionID := firstNonEmpty(cleanContextText(interaction.Data["session_id"]), cleanContextText(interaction.Payload["session_id"]))
		message := ""
		switch capabilityInteractionConfirmationKind(decision) {
		case actionworkflow.DecisionAccept:
			message = "可以执行"
		case actionworkflow.DecisionReject:
			message = "取消"
		default:
			s.restorePendingInteraction(interaction)
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"status": "error", "message": "capability proposal requires an explicit approve or cancel decision",
				"interaction_id": interactionID,
			})
			return
		}
		requestContext := mergeContext(interaction.RequestContext, map[string]any{
			"capability_runtime_v1": true, "capability_id": capabilityID,
			"capability_session_id": sessionID, "expected_proposal_id": interaction.PlanID,
			"expected_proposal_revision": firstNonEmpty(cleanContextText(interaction.Data["proposal_revision"]), cleanContextText(interaction.Payload["proposal_revision"])),
			"expected_action_set_hash":   firstNonEmpty(cleanContextText(interaction.Data["action_set_hash"]), cleanContextText(interaction.Payload["action_set_hash"])),
			"expected_project_cut_hash":  firstNonEmpty(cleanContextText(interaction.Data["project_cut_hash"]), cleanContextText(interaction.Payload["project_cut_hash"])),
			"conversation_id":            interaction.ConversationID,
		})
		resp, handled := s.handleCapabilityRuntimeCanary(r.Context(), interaction.ConversationID, ChatRequest{
			ConversationID: interaction.ConversationID, Message: message, Context: requestContext,
		}, agentruntime.Goal{GoalID: interaction.GoalID, RunID: interaction.RunID})
		if !handled {
			resp = capabilityCanaryBlockedResponse(interaction.ConversationID, agentruntime.Goal{GoalID: interaction.GoalID, RunID: interaction.RunID}, "v1 capability confirmation 已过期或 owner 不匹配。")
		}
		if firstStringFromMap(interaction.RequestContext, "capability_id") != dynamicControlCapabilityID {
			resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		}
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, message)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Workflow, semanticCompressorExecutionWorkflow) {
		resp := s.continueSemanticCompressorExecutionInteraction(r.Context(), interaction, decision)
		resp = s.completeC2PostAction(r.Context(), interaction, resp)
		if firstStringFromMap(interaction.RequestContext, "capability_id") != dynamicControlCapabilityID {
			resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		}
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Workflow, semanticDynamicWorkflow) {
		resp := s.continueSemanticDynamicExecutionInteraction(r.Context(), interaction, decision)
		resp = s.completeC2PostAction(r.Context(), interaction, resp)
		if firstStringFromMap(interaction.RequestContext, "capability_id") != dynamicControlCapabilityID {
			resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		}
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if isImprovementProposalInteraction {
		resp := s.continueImprovementProposalInteraction(r.Context(), interaction, decision)
		resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	// C2 carries a PlanID for presentation/history, but its parameter batch is
	// executed by the C2 all-or-rollback handler rather than the legacy pending
	// plan registry. Route it before the generic confirmation fallback.
	if strings.EqualFold(interaction.Source, c2DynamicParameterBatchWorkflow) || strings.EqualFold(interaction.Type, c2DynamicParameterBatchWorkflow) {
		resp := s.continueC2DynamicParameterBatchInteraction(r.Context(), interaction, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.TrimSpace(interaction.PlanID) != "" && (kind == "confirmation" || strings.Contains(interaction.Type, "final_review") || strings.Contains(interaction.Type, "teach_review")) {
		status, response := s.resolvePendingPlanDecision(r.Context(), interaction.PlanID, decision)
		response["interaction_id"] = interaction.ID
		s.attachInteractionsToResponseMap(&response, interaction)
		writeJSON(w, status, response)
		return
	}
	if strings.EqualFold(interaction.Source, pluginPrepWorkerWorkflow) || strings.EqualFold(interaction.Type, pluginPrepParameterTreatmentType) || strings.EqualFold(interaction.Workflow, pluginPrepWorkerWorkflow) {
		resp := s.continuePluginPrepWorkerCandidateInteraction(r.Context(), interaction, req.Payload, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "plugin_recommendation") || strings.EqualFold(interaction.Workflow, pluginRecommendationWorkflow) || strings.EqualFold(interaction.Type, "plugin_recommendation_selection") {
		resp := s.continuePluginRecommendationInteraction(r.Context(), interaction, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "semantic_treatment") || strings.EqualFold(interaction.Workflow, semanticTreatmentWorkflow) || strings.EqualFold(interaction.Type, "semantic_treatment_selection") {
		resp := s.continueSemanticTreatmentInteraction(r.Context(), interaction, decision)
		resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "b4_plugin_selection") || strings.EqualFold(interaction.Type, "b4_plugin_selection") {
		resp := s.continueB4PluginSelectionInteraction(r.Context(), interaction, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "c2_dynamic_plugin_selection") || strings.EqualFold(interaction.Type, "c2_dynamic_plugin_selection") {
		resp := s.continueC2DynamicPluginSelectionInteraction(r.Context(), interaction, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "c2_loaded_plugin_selection") || strings.EqualFold(interaction.Type, "c2_loaded_plugin_selection") {
		resp := s.continueC2LoadedPluginSelectionInteraction(r.Context(), interaction, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	isAutomationChoreoInteraction := strings.EqualFold(interaction.Kind, "automation_choreo_confirmation") || strings.EqualFold(interaction.Type, "automation_choreo_confirmation") || strings.EqualFold(interaction.Workflow, "section_automation_choreo")
	if isAutomationChoreoInteraction {
		// M3-C4-AUTO-INTENT-1: the section-automation confirmation card's
		// answer surface. Approve/submit executes the governed write (the
		// payload's editable fields merge into the plan first); cancel retires
		// the pending candidate without touching the project.
		s.completePendingInteractionContinuation(interaction)
		conversationID := interaction.ConversationID
		goalID, runID := interaction.GoalID, interaction.RunID
		if candidate, candidateOK := s.automationChoreoForConversation(conversationID); candidateOK {
			if strings.EqualFold(decision, "cancel") {
				s.expireAutomationChoreo(conversationID)
				resp := ChatResponse{
					ConversationID: conversationID, GoalID: goalID, RunID: runID,
					Reply:    "已取消这条段落包络方案，工程没有被修改。",
					Workflow: automationChoreoWorkflow, WorkflowData: map[string]any{"mutation_performed": false},
					GoalStatus: string(agentruntime.StatusCancelled),
				}
				s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
				writeJSON(w, http.StatusOK, resp)
				return
			}
			if len(candidate.Clarify) > 0 {
				// A clarification card's submit is an answer (a region or a
				// category word), never an executable plan: re-enter the
				// resolve pass with the answered text merged into the phrase.
				answer := cleanContextText(mapValue(req.Payload["fields"])["clarify_region"])
				if answer == "" {
					answer = cleanContextText(mapValue(req.Payload["fields"])["clarify_category"])
				}
				if answer == "" {
					answer = cleanContextText(mapValue(req.Payload["fields"])["clarify_track"])
				}
				if answer == "" {
					answer = cleanContextText(mapValue(req.Payload["fields"])["clarify_param"])
				}
				s.expireAutomationChoreo(conversationID)
				resp := ChatResponse{
					ConversationID: conversationID, GoalID: goalID, RunID: runID,
					Reply:    "请把补充信息直接发在对话里（例如「0 到 30 秒」），我会带着原话术重新解析。",
					Workflow: automationChoreoWorkflow, WorkflowData: map[string]any{"mutation_performed": false},
					GoalStatus: string(agentruntime.StatusWaitingContinue),
				}
				if answer != "" {
					merged := candidate.UserText + " " + answer
					if resolved, handled := s.handleAutomationChoreoEntry(r.Context(), conversationID, ChatRequest{
						ConversationID: conversationID, Message: merged, Context: interaction.RequestContext,
					}, agentModeDefault); handled {
						resp = resolved
					}
				}
				s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
				writeJSON(w, http.StatusOK, resp)
				return
			}
			carried := *candidate
			s.expireAutomationChoreo(conversationID)
			fieldEdits := mapValue(req.Payload["fields"])
			resp := s.executeAutomationChoreo(r.Context(), conversationID, agentModeDefault, carried, fieldEdits)
			s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
			writeJSON(w, http.StatusOK, resp)
			return
		}
		// FIX-GOALSTATUS-FORGERY-SWEEP-1: the answerable card was consumed but
		// its automation-choreo candidate is gone — the decision was NOT
		// executed, so answer with the explicit continuation-missing receipt
		// instead of the old canned "已处理或已过期" + fabricated
		// goal_status=completed.
		resp := s.interactionContinuationMissingReceipt(interaction, "段落包络确认")
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if isMixTickInteraction {
		// The answered confirmation must retire its bound waiting_interaction
		// checkpoint, exactly like the improvement-proposal responder does —
		// otherwise a resolved mix tick leaves a non-terminal continuation
		// behind (2026-08-29 S3c smoke: the multi-round restart-idempotency
		// check failed on the round-2 tick's leftover checkpoint).
		s.completePendingInteractionContinuation(interaction)
		if strings.EqualFold(decision, "cancel") || strings.EqualFold(decision, "cancel_mix_tick") {
			s.expirePendingMixTick(interaction.ConversationID)
			s.transitionActivePendingCandidate(interaction.ConversationID, "mix_tick", agentprotocol.PendingStatusRejected, "user cancelled pending mix tick")
			resp := ChatResponse{
				ConversationID: interaction.ConversationID,
				GoalID:         interaction.GoalID,
				RunID:          interaction.RunID,
				Reply:          "已取消这次混音单步建议，工程没有被修改。",
				Workflow:       interaction.Workflow,
				WorkflowData:   interaction.Payload,
				GoalStatus:     string(agentruntime.StatusCancelled),
			}
			s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, decision)
			writeJSON(w, http.StatusOK, resp)
			return
		}
		approvalText := "可以执行"
		if strings.TrimSpace(decision) != "" && !strings.EqualFold(decision, "approve") && !strings.EqualFold(decision, "confirm") && !strings.EqualFold(decision, "execute") {
			approvalText = decision
		}
		chatReq := ChatRequest{
			ConversationID: interaction.ConversationID,
			Message:        approvalText,
			Context: contextWithGoal(mergeContext(interaction.RequestContext, map[string]any{
				"conversation_id": interaction.ConversationID,
				// The durable pending candidate is the authoritative action
				// identity after an interaction restore; rehydrate it before the
				// native mix-tick router validates/execut​​es the confirmation.
				"pending_mix_tick_candidate": interaction.Payload,
			}), interaction.GoalID, interaction.RunID),
		}
		resp, handled := s.handlePendingMixTickChat(r.Context(), interaction.ConversationID, chatReq, agentModeDefault)
		if !handled {
			// FIX-GOALSTATUS-FORGERY-SWEEP-1: continuation missing — the decision
			// was NOT executed; explicit receipt, no fabricated completion.
			resp = s.interactionContinuationMissingReceipt(interaction, "混音单步确认")
		}
		// A confirmed native mix tick is still part of the active free-state
		// treatment loop. Feed its governed execution result through the same
		// post-action bridge as processor/capability workflows so the loop can
		// request fresh CCB evidence before any terminal conclusion.
		resp = s.maybeContinueFreeStateAfterInteraction(r.Context(), interaction, resp, decision)
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, approvalText)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(decision, "cancel") && !isMixTreatmentInteraction {
		resp := ChatResponse{
			ConversationID: interaction.ConversationID,
			GoalID:         interaction.GoalID,
			RunID:          interaction.RunID,
			Reply:          "已取消。",
			Workflow:       interaction.Workflow,
			WorkflowData:   interaction.Payload,
			GoalStatus:     string(agentruntime.StatusCancelled),
			InteractionRequests: []AgentInteractionRequest{{
				ID:             "interaction_" + randomID(),
				Kind:           "mode_boundary",
				Source:         interaction.Source,
				Workflow:       interaction.Workflow,
				Stage:          "cancelled",
				Title:          "已取消",
				Body:           "已退出当前交互。",
				Status:         "completed",
				ConversationID: interaction.ConversationID,
				GoalID:         interaction.GoalID,
				RunID:          interaction.RunID,
				Payload:        interaction.Payload,
				Actions:        []AgentInteractionAction{{ID: "done", Label: "完成", Style: "primary", Recommended: true}},
			}},
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "mix_session") || strings.EqualFold(interaction.Workflow, mixSessionEntryWorkflow) || strings.EqualFold(interaction.Type, "mix_session_entry") {
		if s != nil && s.logger != nil {
			fields := mapValue(req.Payload["fields"])
			s.logger.Info("[mixboard.interaction] decision=%s interaction=%s payload_user_note=%q field_user_note=%q", decision, interactionID, cleanContextText(req.Payload["user_note"]), cleanContextText(fields["user_note"]))
		}
		resp := s.continueMixSessionInteraction(r.Context(), interaction, req.Payload, decision)
		writeJSON(w, mixSessionHTTPStatus(resp), resp)
		return
	}
	if isMixTreatmentInteraction {
		approvalText := "可以执行"
		if strings.EqualFold(decision, "approve") || strings.EqualFold(decision, "confirm") || strings.EqualFold(decision, "execute") {
			approvalText = "可以执行"
		} else if strings.TrimSpace(decision) != "" {
			approvalText = decision
		}
		chatReq := ChatRequest{
			ConversationID: interaction.ConversationID,
			Message:        approvalText,
			Context:        contextWithGoal(mergeContext(interaction.RequestContext, map[string]any{"conversation_id": interaction.ConversationID}), interaction.GoalID, interaction.RunID),
		}
		resp, handled := s.handlePendingMixTreatmentChat(r.Context(), interaction.ConversationID, chatReq, agentModeDefault)
		if !handled {
			// FIX-GOALSTATUS-FORGERY-SWEEP-1: continuation missing — the decision
			// was NOT executed; explicit receipt, no fabricated completion.
			resp = s.interactionContinuationMissingReceipt(interaction, "混音确认")
		}
		s.attachInteractionRequests(&resp)
		s.finalizeInteractionChatResponse(r.Context(), &resp, interaction, approvalText)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if strings.EqualFold(interaction.Source, "plugin_grabber") && strings.EqualFold(interaction.Type, "plugin_prep_continuation") {
		resp := s.continuePluginPrepContinuationInteraction(r.Context(), interaction, decision)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	writeJSON(w, http.StatusOK, ChatResponse{
		ConversationID: interaction.ConversationID,
		GoalID:         interaction.GoalID,
		RunID:          interaction.RunID,
		Reply:          "已收到。",
		Workflow:       interaction.Workflow,
		WorkflowData:   interaction.Payload,
	})
}

func (s *Server) finalizeInteractionChatResponse(ctx context.Context, resp *ChatResponse, interaction PendingInteraction, userText string) {
	if s == nil || resp == nil {
		return
	}
	ctxGoalID, ctxRunID := goalIDsFromContext(interaction.RequestContext)
	if resp.ConversationID == "" {
		resp.ConversationID = interaction.ConversationID
	}
	if resp.GoalID == "" {
		resp.GoalID = firstNonEmpty(interaction.GoalID, ctxGoalID)
	}
	if resp.RunID == "" {
		resp.RunID = firstNonEmpty(interaction.RunID, ctxRunID)
	}
	if resp.AgentMode == "" {
		resp.AgentMode = agentModeFromContext(interaction.RequestContext)
	}
	if resp.Workflow == "" {
		resp.Workflow = interaction.Workflow
	}
	if len(resp.WorkflowData) == 0 && len(interaction.Payload) > 0 {
		resp.WorkflowData = interaction.Payload
	}
	compactStripSilenceChatResponseForTransport(resp)
	if len(resp.ProjectResultCards) == 0 {
		resp.ProjectResultCards = projectResultCardsFromExecuted(resp.ExecutedKernelReply)
	}
	resp.Artifacts = mergeArtifactSummaries(resp.Artifacts, artifactSummariesFromExecuted(resp.ExecutedKernelReply))
	ensureChatResponseMessageProtocol(resp)
	projectPath := projectPathFromChatContext(interaction.RequestContext)
	if s.harness != nil {
		if currentPath, _ := s.harness.CurrentProjectIdentity(ctx); strings.TrimSpace(currentPath) != "" {
			projectPath = currentPath
		}
		goalID := firstNonEmpty(resp.GoalID, interaction.GoalID, ctxGoalID)
		runID := firstNonEmpty(resp.RunID, interaction.RunID, ctxRunID)
		if strings.TrimSpace(userText) != "" {
			s.harness.RecordConversationNodeForProject(ctx, projectPath, "ask", userText, goalID, runID)
		}
		if strings.TrimSpace(resp.Reply) != "" {
			historyData := chatResponseHistoryData(*resp, map[string]any{"artifacts": artifactSummaryRows(resp.Artifacts)})
			if len(resp.ProjectResultCards) > 0 {
				historyData["project_result_cards"] = resp.ProjectResultCards
			}
			if projectHistory := s.harness.RecordConversationNodeForProjectWithData(ctx, projectPath, "vit", resp.Reply, goalID, runID, historyData); len(projectHistory) > 0 {
				resp.ProjectHistory = projectHistory
			}
		}
		if len(resp.ProjectHistory) == 0 {
			resp.ProjectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		}
	}
	syncChatResponseMessageIdentityFromHistory(resp)
	if strings.TrimSpace(userText) != "" || strings.TrimSpace(resp.Reply) != "" {
		s.remember(resp.ConversationID, userText, resp.Reply)
	}
	if strings.TrimSpace(resp.GoalStatus) == "" && !receiptCarriesNoGoalStatus(resp.StopReason) {
		// FIX-GOALSTATUS-FORGERY-SWEEP-1: unanswerable-decision receipts carry
		// an empty goal_status on purpose (nothing was executed); the refill
		// fallback must not turn that into completed/failed on the chat
		// projection — interaction-face twin of the FIX-PLAN-STALE-STATUS-1
		// guard in chatResponseFromPendingPlanDecision.
		resp.GoalStatus = inferredGoalStatus(*resp)
	}
	if resp.AgentPlan == nil && shouldExposeAgentPlan(resp.AgentMode, *resp) {
		resp.AgentPlan = simpleAgentPlan(resp.GoalID, resp.RunID, agentruntime.GoalStatus(resp.GoalStatus), resp.GoalSummary, resp.CurrentStep, resp.Error, resp.ProjectHistory)
	}
	if resp.AgentPlan != nil {
		syncAgentPlanProjectHistory(resp)
	}
	goalID := firstNonEmpty(resp.GoalID, interaction.GoalID, ctxGoalID)
	// FIX-GOALSTATUS-FORGERY-SWEEP-1: an unanswerable-decision receipt must
	// not close the runtime goal behind the caller's back either — the old
	// default arm (CompleteGoal(goalID, nil)) turned the fabricated
	// goal_status=completed into a runtime-level completion for a decision
	// that was never executed (mirrors the plan face, which writes no goal
	// status for its receipts).
	if goalID != "" && !receiptCarriesNoGoalStatus(resp.StopReason) {
		switch {
		case resp.NeedsConfirmation || resp.GoalStatus == string(agentruntime.StatusWaitingConfirmation):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
		case resp.GoalStatus == string(agentruntime.StatusWaitingClarification):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingClarification, nil)
		case resp.GoalStatus == string(agentruntime.StatusWaitingContinue):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
		case resp.GoalStatus == string(agentruntime.StatusStopped):
			s.harness.MarkGoalStopped(goalID, firstStringFromMap(resp.ProjectHistory, "head", "commit_id"))
		case resp.GoalStatus == string(agentruntime.StatusCancelled):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusCancelled, nil)
		case resp.GoalStatus == string(agentruntime.StatusRunning):
			s.harness.SetGoalStatus(goalID, agentruntime.StatusRunning, nil)
		case strings.TrimSpace(resp.Error) != "":
			s.harness.CompleteGoal(goalID, fmt.Errorf("%s", resp.Error))
		default:
			s.harness.CompleteGoal(goalID, nil)
		}
		if chatTurnEndsGoalOwnership(*resp) {
			s.closeOrphanTaskAtTurnEnd(resp.ConversationID, goalID)
		}
	}
	eventType := "turn.completed"
	if strings.TrimSpace(resp.Error) != "" || resp.GoalStatus == string(agentruntime.StatusFailed) {
		eventType = "turn.failed"
	}
	if resp.ConversationID != "" {
		s.emitTurnEvent(resp.ConversationID, eventType, *resp, firstNonEmpty(interaction.GoalID, ctxGoalID), firstNonEmpty(interaction.RunID, ctxRunID))
	}
	compactStripSilenceChatResponseForTransport(resp)
}

func (s *Server) attachInteractionsToResponseMap(response *map[string]any, interaction PendingInteraction) {
	if response == nil || *response == nil {
		return
	}
	data := mapValue((*response)["workflow_data"])
	goalStatus := strings.TrimSpace(fmt.Sprint((*response)["goal_status"]))
	needsConfirmation := boolValue((*response)["needs_confirmation"]) || strings.EqualFold(goalStatus, string(agentruntime.StatusWaitingConfirmation))
	resp := ChatResponse{
		ConversationID:      interaction.ConversationID,
		GoalID:              firstNonEmpty(strings.TrimSpace(fmt.Sprint((*response)["goal_id"])), interaction.GoalID),
		RunID:               firstNonEmpty(strings.TrimSpace(fmt.Sprint((*response)["run_id"])), interaction.RunID),
		Reply:               firstNonEmpty(strings.TrimSpace(fmt.Sprint((*response)["message"])), strings.TrimSpace(fmt.Sprint((*response)["reply"]))),
		Workflow:            firstNonEmpty(strings.TrimSpace(fmt.Sprint((*response)["workflow"])), interaction.Workflow),
		WorkflowData:        data,
		NeedsConfirmation:   needsConfirmation,
		PlanID:              firstNonEmpty(strings.TrimSpace(fmt.Sprint((*response)["plan_id"])), strings.TrimSpace(fmt.Sprint((*response)["next_plan_id"]))),
		Preview:             strings.TrimSpace(fmt.Sprint((*response)["preview"])),
		GoalStatus:          goalStatus,
		InteractionRequests: interactionRequestsFromAny((*response)["interaction_requests"]),
	}
	if len(data) == 0 && !responseNeedsConfirmationInteraction(resp) {
		return
	}
	s.attachInteractionRequests(&resp)
	if len(resp.InteractionRequests) > 0 {
		(*response)["interaction_requests"] = resp.InteractionRequests
	}
	if strings.TrimSpace(resp.Reply) != "" {
		(*response)["reply"] = resp.Reply
	}
	if resp.ConversationID != "" {
		(*response)["conversation_id"] = resp.ConversationID
	}
}

func interactionRequestsFromAny(value any) []AgentInteractionRequest {
	switch typed := value.(type) {
	case []AgentInteractionRequest:
		return append([]AgentInteractionRequest(nil), typed...)
	case []any:
		out := make([]AgentInteractionRequest, 0, len(typed))
		for _, item := range typed {
			if req, ok := agentInteractionRequestFromAny(item); ok {
				out = append(out, req)
			}
		}
		return out
	default:
		if req, ok := agentInteractionRequestFromAny(value); ok {
			return []AgentInteractionRequest{req}
		}
		return nil
	}
}

func agentInteractionRequestFromAny(value any) (AgentInteractionRequest, bool) {
	switch typed := value.(type) {
	case AgentInteractionRequest:
		return typed, true
	case map[string]any:
		raw, err := json.Marshal(typed)
		if err != nil {
			return AgentInteractionRequest{}, false
		}
		var req AgentInteractionRequest
		if err := json.Unmarshal(raw, &req); err != nil || req.ID == "" {
			return AgentInteractionRequest{}, false
		}
		return req, true
	default:
		return AgentInteractionRequest{}, false
	}
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	defer s.beginContinuationSensitiveInvocation()()
	s.activateCurrentProjectWorkspace(r.Context())
	defer s.syncCurrentProjectWorkspace(r.Context())
	var req ConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	planID := strings.TrimSpace(req.PlanID)
	plan, ok, _ := s.takePendingPlan(planID)
	if !ok {
		// FIX-PLAN-STALE-STATUS-1: same explicit two-state receipt as the
		// interaction face and resolvePendingPlanDecision — the old catch-all
		// fabricated goal_status=completed and the bare 404 swallowed the
		// decision without telling the client it was not executed.
		writeJSON(w, http.StatusOK, s.pendingPlanDecisionUnanswerableReceipt(planID))
		return
	}
	goalID, runID := goalIDsFromContext(plan.Context)
	if goal := s.harness.RuntimeStatus(goalID); goal.Status == agentruntime.StatusStopped || goal.StopRequested {
		writeJSON(w, http.StatusConflict, map[string]any{"status": "error", "error_code": "stop_turn_prevents_new_action", "message": "当前 Turn 已停止，不能继续执行待确认计划。", "goal_id": goal.GoalID, "goal_status": goal.Status})
		return
	}
	projectPath := projectPathFromChatContext(plan.Context)
	agentMode := agentModeFromContext(plan.Context)
	decision := strings.ToLower(strings.TrimSpace(req.Decision))
	if plan.Workflow == agentLoopConfirmationWorkflow {
		if isApprovalDecision(decision) {
			if response, blocked := s.legacyPendingPlanBroadMixBlockedConfirmResponse(r.Context(), planID, plan, goalID, runID, agentMode, projectPath); blocked {
				writeJSON(w, http.StatusOK, response)
				return
			}
		}
		s.handleAgentLoopConfirm(w, r, planID, plan, decision)
		return
	}
	if decision != "approve" && decision != "allow" && decision != "confirm" && decision != "yes" {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusCancelled, nil)
		projectHistory := s.harness.RecordConversationNodeForProject(r.Context(), projectPath, "vit", "cancelled", goalID, runID)
		if len(projectHistory) == 0 {
			projectHistory = s.harness.ProjectHistorySummaryForProject(r.Context(), goalID, projectPath)
		}
		response := map[string]any{"status": "ok", "message": "cancelled", "plan_id": planID, "goal_id": goalID, "run_id": runID, "agent_mode": agentMode, "goal_status": string(agentruntime.StatusCancelled), "project_history": projectHistory}
		response["typed_events"] = typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "denied", "user cancelled confirmation")
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusCancelled, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
		writeJSON(w, http.StatusOK, response)
		return
	}
	if response, blocked := s.legacyPendingPlanBroadMixBlockedConfirmResponse(r.Context(), planID, plan, goalID, runID, agentMode, projectPath); blocked {
		writeJSON(w, http.StatusOK, response)
		return
	}
	executionContext, err := pendingPlanExecutionContext(plan)
	beforeState := map[string]any{}
	var replies []map[string]any
	if err == nil {
		beforeState = s.harness.UserStateSummary(r.Context())
		replies, err = s.executeDecisions(r.Context(), plan.Decisions, true, executionContext)
	}
	if err != nil {
		s.harness.CompleteGoal(goalID, err)
		projectHistory := s.harness.RecordConversationNodeForProject(r.Context(), projectPath, "vit", err.Error(), goalID, runID)
		if len(projectHistory) == 0 {
			projectHistory = s.harness.ProjectHistorySummaryForProject(r.Context(), goalID, projectPath)
		}
		response := map[string]any{
			"status":          "error",
			"message":         err.Error(),
			"plan_id":         planID,
			"goal_id":         goalID,
			"run_id":          runID,
			"agent_mode":      agentMode,
			"replies":         compactAgentLoopExecutedForResponse(replies),
			"project_history": projectHistory,
			"typed_events":    typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "denied", err.Error()),
		}
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusFailed, "", "", err.Error(), projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
		writeJSON(w, http.StatusOK, response)
		return
	}
	message := executedReply(beforeState, s.harness.UserStateSummary(r.Context()), plan.Decisions, replies)
	var pluginPrep pluginPrepContinuation
	var semanticProcessorHandoff *ChatResponse
	if plan.Workflow == sendTopologyConnectWorkflow {
		message, replies = s.finishSendTopologyConnectWorkflow(r.Context(), plan, replies, message)
	}
	if plan.Workflow == pluginGrabberLoadCommand {
		message, replies = s.finishPluginGrabberLoadWorkflow(r.Context(), plan, replies, message)
		pluginPrep = s.pluginPrepContinuationFromReplies(plan, replies, message)
		if handoff, ok := s.semanticProcessorPostLoadHandoff(r.Context(), plan, replies); ok {
			s.attachInteractionRequests(&handoff)
			semanticProcessorHandoff = &handoff
			message = handoff.Reply
		}
	}
	if plan.Workflow == "goal_ui_smoke" {
		message = "done"
	}
	if strings.TrimSpace(message) == "" {
		message = "done"
	}
	if semanticProcessorHandoff != nil && semanticProcessorHandoff.NeedsConfirmation {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
	} else if semanticProcessorHandoff != nil && strings.EqualFold(semanticProcessorHandoff.GoalStatus, string(agentruntime.StatusWaitingContinue)) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingConfirmation)) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingContinue)) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
	} else {
		s.harness.CompleteGoal(goalID, nil)
	}
	visibleReplies := compactAgentLoopExecutedForResponse(replies)
	projectResultCards := projectResultCardsFromExecuted(visibleReplies)
	historyData := map[string]any{}
	if len(projectResultCards) > 0 {
		historyData["project_result_cards"] = projectResultCards
	}
	if semanticProcessorHandoff != nil {
		if messageData := chatResponseMessageData(*semanticProcessorHandoff); len(messageData) > 0 {
			historyData["message_data"] = messageData
		}
		historyData["message_kind"] = chatResponseMessageKind(*semanticProcessorHandoff)
	}
	projectHistory := s.harness.RecordConversationNodeForProjectWithData(r.Context(), projectPath, "vit", message, goalID, runID, historyData)
	if len(projectHistory) == 0 {
		projectHistory = s.harness.ProjectHistorySummaryForProject(r.Context(), goalID, projectPath)
	}
	response := map[string]any{
		"status":                "ok",
		"message":               message,
		"plan_id":               planID,
		"goal_id":               goalID,
		"run_id":                runID,
		"agent_mode":            agentMode,
		"replies":               visibleReplies,
		"executed_kernel_reply": visibleReplies,
		"project_result_cards":  projectResultCards,
		"project_history":       projectHistory,
		"goal_status":           string(agentruntime.StatusCompleted),
		"typed_events":          typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "consumed", message),
	}
	if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusCompleted, "", "", "", projectHistory)); plan != nil {
		response["agent_plan"] = plan
	}
	response = applyPluginPrepContinuationResponse(response, pluginPrep)
	if semanticProcessorHandoff != nil {
		response = applySemanticPostLoadHandoffResponse(response, *semanticProcessorHandoff)
		if semanticProcessorHandoff.NeedsConfirmation {
			if agentPlan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingConfirmation, semanticProcessorHandoff.GoalSummary, "", "", projectHistory)); agentPlan != nil {
				response["agent_plan"] = agentPlan
			}
		}
	}
	if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingConfirmation)) {
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingConfirmation, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingContinue)) {
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingContinue, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
	}
	writeJSON(w, http.StatusOK, response)
}

// receiptCarriesNoGoalStatus marks the unanswerable-decision receipts from
// FIX-PLAN-STALE-STATUS-1 (plan face), FIX-GOV-INTERACTION-TTL-1 (interaction
// catch-all) and FIX-GOALSTATUS-FORGERY-SWEEP-1 (interaction workflow
// continuation fallbacks + the no-candidate mix tick receipt): the decision
// was NOT executed, so no projection path may refill the empty goal_status
// (least of all into completed) and the goal runtime must not be closed as
// completed behind the caller's back.
func receiptCarriesNoGoalStatus(stopReason string) bool {
	switch stopReason {
	case "plan_already_retired", "plan_not_found",
		"interaction_already_retired", "interaction_not_found",
		"interaction_continuation_missing",
		"no_pending_mix_tick_candidate":
		return true
	}
	return false
}

// pendingPlanDecisionUnanswerableReceipt returns the explicit receipt for a
// confirm that finds no answerable pending plan (FIX-PLAN-STALE-STATUS-1,
// plan-face counterpart of the FIX-GOV-INTERACTION-TTL-1 interaction
// receipts). Two states, mirroring interaction_already_retired /
// interaction_not_found: a retirement-log hit answers "already handled — the
// repeated decision was NOT executed"; a miss answers "not found / lost — the
// decision was NOT executed and the goal did not complete because of it".
// Both carry an empty goal_status; the old catch-all fabricated
// goal_status=completed here (the 327 勘察 registered this plan-face twin).
func (s *Server) pendingPlanDecisionUnanswerableReceipt(planID string) map[string]any {
	if record, retired := s.retiredInteractionRecord(planID); retired {
		if s.logger != nil {
			s.logger.Warn("[plan.decision] repeated decision for retired pending plan=%s retired_at=%s reason=%s", planID, record.RetiredAt.Format(time.RFC3339), record.Reason)
		}
		return map[string]any{
			"status":      "ok",
			"message":     "这个确认已在此前被处理或撤销（" + firstNonEmpty(record.Reason, "consumed") + "）；本次重复的决定未执行，未产生新的修改。",
			"plan_id":     planID,
			"goal_status": "",
			"stop_reason": "plan_already_retired",
			"workflow_data": map[string]any{
				"plan_id":            planID,
				"status":             "already_retired",
				"decision_executed":  false,
				"mutation_performed": false,
				"retired_at":         record.RetiredAt.Format(time.RFC3339),
				"retire_reason":      record.Reason,
			},
		}
	}
	if s.logger != nil {
		s.logger.Warn("[plan.decision] no answerable pending plan=%s (unknown id, or lost to a workspace switch/restart)", planID)
	}
	return map[string]any{
		"status":      "ok",
		"message":     "未找到待确认计划 " + planID + "：它可能从未存在，或已随工作区切换/重启丢失；本次决定未执行，未产生任何修改，目标未因此完成。",
		"plan_id":     planID,
		"goal_status": "",
		"stop_reason": "plan_not_found",
		"workflow_data": map[string]any{
			"plan_id":            planID,
			"status":             "not_found",
			"decision_executed":  false,
			"mutation_performed": false,
			"reason_candidates":  []string{"unknown_id", "lost_to_workspace_switch", "lost_to_restart"},
		},
	}
}

func (s *Server) resolvePendingPlanDecision(ctx context.Context, planID, decision string) (int, map[string]any) {
	planID = strings.TrimSpace(planID)
	plan, ok, _ := s.takePendingPlan(planID)
	if !ok {
		// FIX-PLAN-STALE-STATUS-1: stale and unknown plans answer with the
		// explicit two-state receipt (already retired vs not found) — never
		// the old catch-all that fabricated goal_status=completed, and never
		// a bare error that silently swallows the decision.
		return http.StatusOK, s.pendingPlanDecisionUnanswerableReceipt(planID)
	}
	goalID, runID := goalIDsFromContext(plan.Context)
	if goal := s.harness.RuntimeStatus(goalID); goal.Status == agentruntime.StatusStopped || goal.StopRequested {
		return http.StatusConflict, map[string]any{"status": "error", "error_code": "stop_turn_prevents_new_action", "message": "当前 Turn 已停止，不能继续执行待确认计划。", "goal_id": goal.GoalID, "goal_status": goal.Status}
	}
	projectPath := projectPathFromChatContext(plan.Context)
	agentMode := agentModeFromContext(plan.Context)
	cleanDecision := strings.ToLower(strings.TrimSpace(decision))
	if plan.Workflow == agentLoopConfirmationWorkflow {
		if isApprovalDecision(cleanDecision) {
			if response, blocked := s.legacyPendingPlanBroadMixBlockedConfirmResponse(ctx, planID, plan, goalID, runID, agentMode, projectPath); blocked {
				return http.StatusOK, response
			}
		}
		return s.resolveAgentLoopConfirm(ctx, planID, plan, cleanDecision)
	}
	if cleanDecision != "approve" && cleanDecision != "allow" && cleanDecision != "confirm" && cleanDecision != "yes" && cleanDecision != "submit" && cleanDecision != "save" {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusCancelled, nil)
		projectHistory := s.harness.RecordConversationNodeForProject(ctx, projectPath, "vit", "cancelled", goalID, runID)
		if len(projectHistory) == 0 {
			projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		}
		response := map[string]any{"status": "ok", "message": "cancelled", "plan_id": planID, "goal_id": goalID, "run_id": runID, "agent_mode": agentMode, "goal_status": string(agentruntime.StatusCancelled), "project_history": projectHistory}
		response["typed_events"] = typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "denied", "user cancelled confirmation")
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusCancelled, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
		return http.StatusOK, response
	}
	if response, blocked := s.legacyPendingPlanBroadMixBlockedConfirmResponse(ctx, planID, plan, goalID, runID, agentMode, projectPath); blocked {
		return http.StatusOK, response
	}
	executionContext, err := pendingPlanExecutionContext(plan)
	beforeState := map[string]any{}
	var replies []map[string]any
	if err == nil {
		beforeState = s.harness.UserStateSummary(ctx)
		replies, err = s.executeDecisions(ctx, plan.Decisions, true, executionContext)
	}
	if err != nil {
		s.harness.CompleteGoal(goalID, err)
		projectHistory := s.harness.RecordConversationNodeForProject(ctx, projectPath, "vit", err.Error(), goalID, runID)
		if len(projectHistory) == 0 {
			projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
		}
		response := map[string]any{
			"status":          "error",
			"message":         err.Error(),
			"plan_id":         planID,
			"goal_id":         goalID,
			"run_id":          runID,
			"agent_mode":      agentMode,
			"replies":         compactAgentLoopExecutedForResponse(replies),
			"project_history": projectHistory,
			"typed_events":    typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "denied", err.Error()),
		}
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusFailed, "", "", err.Error(), projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
		return http.StatusOK, response
	}
	message := executedReply(beforeState, s.harness.UserStateSummary(ctx), plan.Decisions, replies)
	var pluginPrep pluginPrepContinuation
	var semanticProcessorHandoff *ChatResponse
	if plan.Workflow == sendTopologyConnectWorkflow {
		message, replies = s.finishSendTopologyConnectWorkflow(ctx, plan, replies, message)
	}
	if plan.Workflow == pluginGrabberLoadCommand {
		message, replies = s.finishPluginGrabberLoadWorkflow(ctx, plan, replies, message)
		pluginPrep = s.pluginPrepContinuationFromReplies(plan, replies, message)
		if handoff, ok := s.semanticProcessorPostLoadHandoff(ctx, plan, replies); ok {
			s.attachInteractionRequests(&handoff)
			semanticProcessorHandoff = &handoff
			message = handoff.Reply
		}
	}
	if strings.TrimSpace(message) == "" {
		message = "done"
	}
	if semanticProcessorHandoff != nil && semanticProcessorHandoff.NeedsConfirmation {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingConfirmation)) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingConfirmation, nil)
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingContinue)) {
		s.harness.SetGoalStatus(goalID, agentruntime.StatusWaitingContinue, nil)
	} else {
		s.harness.CompleteGoal(goalID, nil)
	}
	visibleReplies := compactAgentLoopExecutedForResponse(replies)
	projectResultCards := projectResultCardsFromExecuted(visibleReplies)
	historyData := map[string]any{}
	if len(projectResultCards) > 0 {
		historyData["project_result_cards"] = projectResultCards
	}
	if semanticProcessorHandoff != nil {
		if messageData := chatResponseMessageData(*semanticProcessorHandoff); len(messageData) > 0 {
			historyData["message_data"] = messageData
		}
		historyData["message_kind"] = chatResponseMessageKind(*semanticProcessorHandoff)
	}
	projectHistory := s.harness.RecordConversationNodeForProjectWithData(ctx, projectPath, "vit", message, goalID, runID, historyData)
	if len(projectHistory) == 0 {
		projectHistory = s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
	}
	response := map[string]any{
		"status":                "ok",
		"message":               message,
		"plan_id":               planID,
		"goal_id":               goalID,
		"run_id":                runID,
		"agent_mode":            agentMode,
		"replies":               visibleReplies,
		"executed_kernel_reply": visibleReplies,
		"project_result_cards":  projectResultCards,
		"project_history":       projectHistory,
		"goal_status":           string(agentruntime.StatusCompleted),
		"typed_events":          typedApprovalDecisionEvents(planID, plan, cleanContextText(plan.WorkflowData["conversation_id"]), goalID, runID, "consumed", message),
	}
	if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusCompleted, "", "", "", projectHistory)); plan != nil {
		response["agent_plan"] = plan
	}
	response = applyPluginPrepContinuationResponse(response, pluginPrep)
	if semanticProcessorHandoff != nil {
		response = applySemanticPostLoadHandoffResponse(response, *semanticProcessorHandoff)
		if semanticProcessorHandoff.NeedsConfirmation {
			if agentPlan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingConfirmation, semanticProcessorHandoff.GoalSummary, "", "", projectHistory)); agentPlan != nil {
				response["agent_plan"] = agentPlan
			}
		}
	}
	if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingConfirmation)) {
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingConfirmation, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
	} else if strings.EqualFold(pluginPrep.GoalStatus, string(agentruntime.StatusWaitingContinue)) {
		if plan := agentPlanForMode(agentMode, simpleAgentPlan(goalID, runID, agentruntime.StatusWaitingContinue, "", "", "", projectHistory)); plan != nil {
			response["agent_plan"] = plan
		}
	}
	return http.StatusOK, response
}

func (s *Server) handleDevChatCommand(ctx context.Context, conversationID string, req ChatRequest) (ChatResponse, bool) {
	msg := strings.TrimSpace(req.Message)
	if msg == "/capability-runtime/status" || msg == "/orchestration/status" {
		report := s.capabilityAuthorityReport()
		return ChatResponse{
			ConversationID: conversationID, Reply: capabilityAuthorityReportReply(report),
			Workflow: "capability_runtime_v1", WorkflowData: map[string]any{"authority_report": report},
		}, true
	}
	if msg == "/tools" || msg == "/agent/tools" {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          s.devToolSmokeReply(),
		}, true
	}
	if msg == "/actions" || strings.HasPrefix(msg, "/actions ") {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          s.devActionsReply(msg),
		}, true
	}
	if msg == "/smoke rollback" {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          s.runRollbackSmoke(ctx, req.Context),
		}, true
	}
	if msg == "/smoke workspace" {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          s.runWorkspaceSmoke(ctx),
		}, true
	}
	if msg == "/smoke plugin_semantics" || msg == "/smoke plugins" {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          s.runPluginSemanticSmoke(ctx),
		}, true
	}
	if msg == "/smoke goal" {
		return s.startGoalUISmoke(conversationID, req.Context), true
	}
	if msg == "/smoke range_context" {
		return smokeRangeContextResponse(conversationID, req.Context), true
	}
	if msg == "/smoke authority" {
		return smokeAuthorityResponse(conversationID, req.Context, s.authorityModeSnapshot()), true
	}
	tool, args, confirmed, ok, err := parseChatToolCommand(msg)
	if !ok {
		return ChatResponse{}, false
	}
	if err != nil {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          "工具命令解析失败：" + err.Error(),
			Error:          err.Error(),
		}, true
	}
	resp, invokeErr := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      tool,
		Args:      args,
		Context:   req.Context,
		Source:    "chat_dev_tool",
		Confirmed: confirmed,
	})
	if invokeErr == nil && resp.Status == "needs_confirmation" {
		if confirmResp, ok := s.chatToolConfirmationResponse(conversationID, req, tool, args, resp); ok {
			return confirmResp, true
		}
	}
	return ChatResponse{
		ConversationID: conversationID,
		Reply:          renderChatToolResult(resp),
		Error:          errorString(invokeErr),
	}, true
}

func (s *Server) chatToolConfirmationResponse(conversationID string, req ChatRequest, tool string, args map[string]any, invokeResp harness.InvokeResponse) (ChatResponse, bool) {
	command, ok := commandFromChatTool(tool, args)
	if !ok {
		return ChatResponse{}, false
	}
	decisions := policy.Analyze([]map[string]any{command})
	if len(decisions) == 0 || !policy.NeedsConfirmation(decisions) {
		return ChatResponse{}, false
	}
	preview := strings.TrimSpace(invokeResp.Preview)
	plan := PendingPlan{
		ID:        "plan_" + randomID(),
		CreatedAt: time.Now(),
		Decisions: decisions,
		Context:   req.Context,
		Preview:   preview,
	}
	s.mu.Lock()
	s.pending[plan.ID] = plan
	s.mu.Unlock()
	reply := confirmationReply(decisions)
	if strings.TrimSpace(reply) == "" {
		reply = fmt.Sprintf("工具 `%s` 需要你确认后才会执行。", firstNonEmpty(invokeResp.Tool, tool))
	}
	return ChatResponse{
		ConversationID:    conversationID,
		Reply:             reply,
		NeedsConfirmation: true,
		PlanID:            plan.ID,
		Preview:           preview,
		Commands:          decisions,
		ProjectHistory:    invokeResp.ProjectHistory,
	}, true
}

func commandFromChatTool(tool string, args map[string]any) (map[string]any, bool) {
	tool = strings.TrimSpace(tool)
	if tool == "" {
		return nil, false
	}
	if args == nil {
		args = map[string]any{}
	}
	catalog := tools.DefaultCatalog()
	if tool == "daw.invoke" {
		cmd := tools.CloneCommand(args)
		name := policy.CommandName(cmd)
		if name == "" {
			return nil, false
		}
		if spec, ok := catalog.LookupCommand(name); ok {
			cmd["cmd"] = spec.CommandName
			return cmd, true
		}
		if spec, ok := catalog.LookupTool(name); ok {
			cmd["cmd"] = spec.CommandName
			return cmd, true
		}
		return cmd, true
	}
	if spec, ok := catalog.LookupTool(tool); ok {
		return tools.BuildCommand(spec.CommandName, args), true
	}
	if spec, ok := catalog.LookupCommand(tool); ok {
		return tools.BuildCommand(spec.CommandName, args), true
	}
	return nil, false
}

func (s *Server) devToolSmokeReply() string {
	seen := map[string]bool{}
	for _, tool := range s.harness.Tools() {
		seen[tool.Name] = true
	}
	var lines []string
	lines = append(lines, "Agent tool smoke list:")
	for _, name := range devToolSmokeNames {
		mark := "missing"
		if seen[name] {
			mark = "ok"
		}
		lines = append(lines, fmt.Sprintf("- %s: %s", name, mark))
	}
	return strings.Join(lines, "\n")
}

func (s *Server) startGoalUISmoke(conversationID string, chatContext map[string]any) ChatResponse {
	planID := "plan_" + randomID()
	preview := "Goal UI smoke: this does not change the project. Use Cancel to verify cancelled state, or Confirm to verify completed state."
	s.mu.Lock()
	s.pending[planID] = PendingPlan{
		ID:        planID,
		CreatedAt: time.Now(),
		Context:   cloneContext(chatContext),
		Preview:   preview,
		Workflow:  "goal_ui_smoke",
	}
	s.mu.Unlock()
	resp := ChatResponse{
		ConversationID:    conversationID,
		Reply:             "Goal UI smoke is waiting for confirmation.",
		NeedsConfirmation: true,
		PlanID:            planID,
		Preview:           preview,
	}
	s.attachInteractionRequests(&resp)
	return resp
}

// smokeAuthorityResponse reports the authority mode a freshly bound chat turn
// runs under: the binding handleChat produced (context) next to the server
// snapshot it fell back to. AUTHORITY-LOST-1's real-stack smoke uses this as
// the deterministic input-chain probe.
func smokeAuthorityResponse(conversationID string, chatContext map[string]any, snapshot string) ChatResponse {
	bound := firstStringFromMap(chatContext, "authority_mode", "permission_mode")
	if strings.TrimSpace(bound) == "" {
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          "authority smoke: bound= server=" + snapshot,
			StopReason:     "authority_smoke_unbound",
			Error:          "bound context carries no authority mode",
		}
	}
	return ChatResponse{
		ConversationID: conversationID,
		Reply:          "authority smoke: bound=" + bound + " server=" + snapshot,
		StopReason:     "authority_smoke_ok",
	}
}

func smokeRangeContextResponse(conversationID string, chatContext map[string]any) ChatResponse {
	checks := []string{}
	failures := []string{}
	if ranges := contextClipRangeRows(chatContext["selected_clip_ranges"]); len(ranges) > 0 {
		checks = append(checks, "top_level")
	} else {
		failures = append(failures, "missing top-level selected_clip_ranges")
	}
	current := mapValue(chatContext["current_selection"])
	if ranges := contextClipRangeRows(current["selected_clip_ranges"]); len(ranges) > 0 {
		checks = append(checks, "current_selection")
	} else {
		failures = append(failures, "missing current_selection.selected_clip_ranges")
	}
	uiContext := mapValue(chatContext["ui_context"])
	if ranges := contextClipRangeRows(uiContext["selected_clip_ranges"]); len(ranges) > 0 {
		checks = append(checks, "ui_context")
	} else {
		failures = append(failures, "missing ui_context.selected_clip_ranges")
	}
	prompt := agentContextForPrompt(chatContext)
	if strings.Contains(prompt, "selected_clip_ranges") && strings.Contains(prompt, "duration_seconds") {
		checks = append(checks, "prompt_context")
	} else {
		failures = append(failures, "missing prompt selected_clip_ranges")
	}
	if len(failures) > 0 {
		detail := strings.Join(failures, "; ")
		return ChatResponse{
			ConversationID: conversationID,
			Reply:          "range_context smoke failed: " + detail,
			StopReason:     "range_context_smoke_failed",
			Error:          detail,
		}
	}
	return ChatResponse{
		ConversationID: conversationID,
		Reply:          "range_context smoke ok: " + strings.Join(checks, ", "),
		StopReason:     "range_context_smoke_ok",
	}
}

func (s *Server) runRollbackSmoke(ctx context.Context, chatContext map[string]any) string {
	var lines []string
	lines = append(lines, "Rollback smoke:")
	workspaceOK, workspaceDetail := s.runWorkspaceRollbackSmoke(ctx)
	lines = append(lines, "- workspace reverse patch: "+smokeStatus(workspaceOK)+" "+workspaceDetail)
	dawOK, dawDetail := s.runDAWRollbackSmoke(ctx, chatContext)
	lines = append(lines, "- DAW undo rollback: "+smokeStatus(dawOK)+" "+dawDetail)
	if workspaceOK && dawOK {
		lines = append(lines, "Result: ok")
	} else {
		lines = append(lines, "Result: check details")
	}
	return strings.Join(lines, "\n")
}

func (s *Server) runWorkspaceSmoke(ctx context.Context) string {
	type check struct {
		name string
		run  func() (bool, string)
	}
	checks := []check{
		{name: "write/read text", run: func() (bool, string) {
			resp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.write_file",
				Args:      map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.txt", "content": "alpha vit", "overwrite": true},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err != nil || resp.Status != "ok" {
				return false, firstNonEmpty(errorString(err), resp.Error, "write failed")
			}
			read, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:   "workspace.read_file",
				Args:   map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.txt"},
				Source: "chat_smoke",
			})
			if err != nil || read.Status != "ok" {
				return false, firstNonEmpty(errorString(err), read.Error, "read failed")
			}
			if strings.TrimSpace(fmt.Sprint(read.Result["content"])) != "alpha vit" {
				return false, "content mismatch"
			}
			return true, "text file roundtrip"
		}},
		{name: "preview/apply text edit", run: func() (bool, string) {
			preview, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:   "workspace.edit_preview",
				Args:   map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.txt", "old_text": "vit", "new_text": "history"},
				Source: "chat_smoke",
			})
			if err != nil || preview.Status != "ok" {
				return false, firstNonEmpty(errorString(err), preview.Error, "preview failed")
			}
			before, _ := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:   "workspace.read_file",
				Args:   map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.txt"},
				Source: "chat_smoke",
			})
			if strings.TrimSpace(fmt.Sprint(before.Result["content"])) != "alpha vit" {
				return false, "preview mutated file"
			}
			apply, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.apply_edit",
				Args:      map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.txt", "old_text": "vit", "new_text": "history"},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err != nil || apply.Status != "ok" {
				return false, firstNonEmpty(errorString(err), apply.Error, "apply failed")
			}
			return true, "preview was dry, apply changed file"
		}},
		{name: "root escape rejected", run: func() (bool, string) {
			resp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.write_file",
				Args:      map[string]any{"root_id": "agent", "path": "../workspace_escape_smoke.txt", "content": "bad", "overwrite": true},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err == nil || resp.Status == "ok" {
				return false, "escape write unexpectedly succeeded"
			}
			return true, "escape blocked"
		}},
		{name: "live .vit write rejected", run: func() (bool, string) {
			resp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.write_file",
				Args:      map[string]any{"root_id": "agent", "path": "tmp/workspace_smoke.vit", "content": "bad", "overwrite": true},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err == nil || resp.Status == "ok" {
				return false, ".vit write unexpectedly succeeded"
			}
			return true, ".vit blocked"
		}},
		{name: "blob info/copy", run: func() (bool, string) {
			write, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.write_file",
				Args:      map[string]any{"root_id": "agent", "path": "tmp/blob_source.txt", "content": "blob-ish payload", "overwrite": true},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err != nil || write.Status != "ok" {
				return false, firstNonEmpty(errorString(err), write.Error, "source write failed")
			}
			info, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:   "workspace.blob_info",
				Args:   map[string]any{"root_id": "agent", "path": "tmp/blob_source.txt"},
				Source: "chat_smoke",
			})
			if err != nil || info.Status != "ok" || strings.TrimSpace(fmt.Sprint(info.Result["sha256"])) == "" {
				return false, firstNonEmpty(errorString(err), info.Error, "blob info failed")
			}
			copyResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
				Tool:      "workspace.blob_copy",
				Args:      map[string]any{"source_root_id": "agent", "source_path": "tmp/blob_source.txt", "target_root_id": "agent", "target_path": "tmp/blob_copy.txt", "overwrite": true},
				Confirmed: true,
				Source:    "chat_smoke",
			})
			if err != nil || copyResp.Status != "ok" {
				return false, firstNonEmpty(errorString(err), copyResp.Error, "blob copy failed")
			}
			return true, "blob hash and copy ok"
		}},
	}
	lines := []string{"Workspace smoke:"}
	allOK := true
	for _, check := range checks {
		ok, detail := check.run()
		if !ok {
			allOK = false
		}
		lines = append(lines, "- "+check.name+": "+smokeStatus(ok)+" "+detail)
	}
	if allOK {
		lines = append(lines, "Result: ok")
	} else {
		lines = append(lines, "Result: check details")
	}
	return strings.Join(lines, "\n")
}

func (s *Server) runPluginSemanticSmoke(ctx context.Context) string {
	var lines []string
	lines = append(lines, "Plugin semantic smoke:")
	cmds := synthesizePluginLibraryCommands("recommend an eq plugin")
	routeOK := len(cmds) == 1 && strings.TrimSpace(fmt.Sprint(cmds[0]["cmd"])) == "plugin_semantic_search"
	if routeOK {
		lines = append(lines, "- natural language route: ok recommend eq -> plugin_semantic_search")
	} else {
		lines = append(lines, fmt.Sprintf("- natural language route: failed commands=%+v", cmds))
	}
	resp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:   "plugin.semantic_search",
		Args:   map[string]any{"query": "eq", "type": "eq", "limit": 5},
		Source: "chat_smoke",
	})
	searchOK := err == nil && resp.Status == "ok"
	if !searchOK {
		lines = append(lines, "- semantic search: failed "+firstNonEmpty(errorString(err), resp.Error, "unknown error"))
		lines = append(lines, "Result: check details")
		return strings.Join(lines, "\n")
	}
	rows := mapRowsValue(resp.Result["entries"])
	if len(rows) == 0 {
		rows = mapRowsValue(resp.Result["plugins"])
	}
	if len(rows) == 0 {
		detail := strings.TrimSpace(fmt.Sprint(resp.Result["message"]))
		if detail == "" || detail == "<nil>" {
			detail = "no candidates; scan plugins or build the semantic library first"
		}
		lines = append(lines, "- semantic search: ok, no candidates ("+detail+")")
	} else {
		names := make([]string, 0, len(rows))
		for i, row := range rows {
			if i >= 5 {
				break
			}
			name := firstNonEmptyText(row, "name", "descriptive_name", "plugin_path")
			typ := firstNonEmptyText(row, "primary_type")
			if typ != "" {
				name += " [" + typ + "]"
			}
			names = append(names, name)
		}
		lines = append(lines, "- semantic search: ok candidates="+strings.Join(names, ", "))
	}
	if routeOK && searchOK {
		lines = append(lines, "Result: ok")
	} else {
		lines = append(lines, "Result: check details")
	}
	return strings.Join(lines, "\n")
}

func (s *Server) runWorkspaceRollbackSmoke(ctx context.Context) (bool, string) {
	writeResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      "workspace.write_file",
		Args:      map[string]any{"root_id": "agent", "path": "tmp/rollback_smoke.txt", "content": "hello vit", "overwrite": true},
		Confirmed: true,
		Source:    "chat_smoke",
	})
	if err != nil || writeResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), writeResp.Error, "write_file failed")
	}
	applyResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      "workspace.apply_edit",
		Args:      map[string]any{"root_id": "agent", "path": "tmp/rollback_smoke.txt", "old_text": "vit", "new_text": "history"},
		Confirmed: true,
		Source:    "chat_smoke",
	})
	if err != nil || applyResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), applyResp.Error, "apply_edit failed")
	}
	rollbackResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      "agent.rollback_action",
		Args:      map[string]any{"target_action_id": applyResp.AgentActionID},
		Confirmed: true,
		Source:    "chat_smoke",
	})
	if err != nil || rollbackResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), rollbackResp.Error, "rollback failed")
	}
	readResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:   "workspace.read_file",
		Args:   map[string]any{"root_id": "agent", "path": "tmp/rollback_smoke.txt"},
		Source: "chat_smoke",
	})
	if err != nil || readResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), readResp.Error, "read_file failed")
	}
	content := strings.TrimSpace(fmt.Sprint(readResp.Result["content"]))
	if content != "hello vit" {
		return false, "expected content 'hello vit', got " + strconv.Quote(content)
	}
	return true, "temp file restored"
}

func (s *Server) runDAWRollbackSmoke(ctx context.Context, chatContext map[string]any) (bool, string) {
	trackID, currentMute, ok := s.rollbackSmokeTrack(ctx, chatContext)
	if !ok {
		return true, "skipped; select a track to include DAW undo"
	}
	targetMute := !currentMute
	muteResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      "track.mute",
		Args:      map[string]any{"track_id": trackID, "mute": targetMute},
		Context:   chatContext,
		Confirmed: true,
		Source:    "chat_smoke",
	})
	if err != nil || muteResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), muteResp.Error, "track.mute failed")
	}
	rollbackResp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
		Tool:      "agent.rollback_action",
		Args:      map[string]any{"target_action_id": muteResp.AgentActionID},
		Context:   chatContext,
		Confirmed: true,
		Source:    "chat_smoke",
	})
	if err != nil || rollbackResp.Status != "ok" {
		return false, firstNonEmpty(errorString(err), rollbackResp.Error, "rollback failed")
	}
	return true, "track " + trackID + " changed then undone"
}

func (s *Server) rollbackSmokeTrack(ctx context.Context, chatContext map[string]any) (string, bool, bool) {
	state := s.harness.UserStateSummary(ctx)
	trackID := strings.TrimSpace(fmt.Sprint(chatContext["selected_track_id"]))
	if trackID == "" {
		trackID = strings.TrimSpace(fmt.Sprint(chatContext["selected_clip_track_id"]))
	}
	if trackID == "" {
		trackID = strings.TrimSpace(fmt.Sprint(chatContext["selected_plugin_track_id"]))
	}
	tracks := mapRowsValue(state["tracks"])
	if trackID == "" && len(tracks) > 0 {
		trackID = strings.TrimSpace(fmt.Sprint(firstPresentValue(tracks[0], "track_id", "id")))
	}
	if trackID == "" {
		return "", false, false
	}
	for _, track := range tracks {
		id := strings.TrimSpace(fmt.Sprint(firstPresentValue(track, "track_id", "id")))
		if id != trackID {
			continue
		}
		if muted, ok := firstBool(track, "mute", "muted", "is_muted"); ok {
			return trackID, muted, true
		}
		return trackID, false, true
	}
	return trackID, false, true
}

func smokeStatus(ok bool) string {
	if ok {
		return "ok"
	}
	return "failed"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "<nil>" {
			return value
		}
	}
	return ""
}

// compactContextStrings trims and drops empty/"<nil>" entries, preserving
// order. Unlike firstNonEmpty this keeps every usable candidate instead of
// collapsing to one, for callers that need to try each ref rather than let
// the first non-empty one shadow the rest.
func compactContextStrings(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "<nil>" {
			out = append(out, value)
		}
	}
	return out
}

func firstPresentValue(row map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := row[key]; ok {
			return value
		}
	}
	return ""
}

func firstPresentAny(row map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := row[key]; ok {
			return value
		}
	}
	return nil
}

func mapValue(value any) map[string]any {
	switch x := value.(type) {
	case map[string]any:
		return x
	case map[string]string:
		out := make(map[string]any, len(x))
		for k, v := range x {
			out[k] = v
		}
		return out
	default:
		return map[string]any{}
	}
}

func copyStringAnyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func stringListValue(value any) []string {
	switch x := value.(type) {
	case []string:
		return append([]string{}, x...)
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			text := strings.TrimSpace(fmt.Sprint(item))
			if text != "" && text != "<nil>" {
				out = append(out, text)
			}
		}
		return out
	case []map[string]any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			text := firstNonEmptyText(item, "message", "label", "name", "id")
			if text != "" {
				out = append(out, text)
			}
		}
		return out
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" || text == "<nil>" {
			return nil
		}
		return []string{text}
	}
}

func (s *Server) devActionsReply(message string) string {
	limit := 10
	fields := strings.Fields(message)
	if len(fields) > 1 {
		if n, err := strconv.Atoi(fields[1]); err == nil && n > 0 && n <= 50 {
			limit = n
		}
	}
	actions := s.harness.Actions(limit)
	if len(actions) == 0 {
		return "No journal actions yet."
	}
	var lines []string
	lines = append(lines, "Recent agent actions:")
	for _, action := range actions {
		rollback := ""
		if strings.TrimSpace(action.RollbackState) != "" {
			rollback = " rollback=" + action.RollbackState
		}
		lines = append(lines, fmt.Sprintf(
			"- %s tool=%s domain=%s status=%s%s",
			action.AgentActionID,
			action.Tool,
			action.Domain,
			action.Status,
			rollback,
		))
	}
	return strings.Join(lines, "\n")
}

func parseChatToolCommand(message string) (string, map[string]any, bool, bool, error) {
	raw := strings.TrimSpace(message)
	confirmed := false
	var rest string
	switch {
	case strings.HasPrefix(raw, "/tool!"):
		confirmed = true
		rest = strings.TrimSpace(strings.TrimPrefix(raw, "/tool!"))
	case raw == "/tool" || strings.HasPrefix(raw, "/tool "):
		rest = strings.TrimSpace(strings.TrimPrefix(raw, "/tool"))
	default:
		return "", nil, false, false, nil
	}
	if rest == "" {
		return "", nil, confirmed, true, fmt.Errorf("usage: /tool[!] tool.name {optional_json_args}")
	}
	tool := rest
	argsText := ""
	if idx := strings.IndexAny(rest, " \t\r\n"); idx >= 0 {
		tool = strings.TrimSpace(rest[:idx])
		argsText = strings.TrimSpace(rest[idx:])
	}
	if tool == "" {
		return "", nil, confirmed, true, fmt.Errorf("tool name is required")
	}
	args := map[string]any{}
	if argsText != "" {
		if err := json.Unmarshal([]byte(argsText), &args); err != nil {
			return "", nil, confirmed, true, fmt.Errorf("args must be a JSON object: %w", err)
		}
	}
	return tool, args, confirmed, true, nil
}

func renderChatToolResult(resp harness.InvokeResponse) string {
	if resp.Status == "needs_confirmation" {
		return fmt.Sprintf(
			"工具 `%s` 需要确认。\n预览：\n%s\n请在确认卡片中选择“确认执行”或“取消”。",
			resp.Tool,
			resp.Preview,
		)
	}
	payload := map[string]any{
		"status":       resp.Status,
		"tool":         resp.Tool,
		"command_name": resp.CommandName,
	}
	if resp.Error != "" {
		payload["error"] = resp.Error
	}
	if resp.Preview != "" {
		payload["preview"] = resp.Preview
	}
	if resp.Result != nil {
		payload["result"] = compactChatToolValue(resp.Result)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return fmt.Sprintf("工具结果：%s", resp.Status)
	}
	out := strings.TrimRight(buf.String(), "\n")
	if len([]rune(out)) > 3000 {
		out = string([]rune(out)[:3000]) + "\n...<truncated>"
	}
	return "工具结果：\n```json\n" + out + "\n```"
}

func compactChatToolValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, child := range v {
			if strings.EqualFold(key, "snapshot_xml") {
				out[key] = fmt.Sprintf("<omitted %d chars>", len(fmt.Sprint(child)))
				continue
			}
			out[key] = compactChatToolValue(child)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		limit := len(v)
		if limit > 20 {
			limit = 20
		}
		for i := 0; i < limit; i++ {
			out = append(out, compactChatToolValue(v[i]))
		}
		if len(v) > limit {
			out = append(out, fmt.Sprintf("<omitted %d items>", len(v)-limit))
		}
		return out
	case string:
		runes := []rune(v)
		if len(runes) > 800 {
			return string(runes[:800]) + "...<truncated>"
		}
		return v
	default:
		return v
	}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *Server) buildMessages(ctx context.Context, conversationID, userText string, requestContext map[string]any) []llm.Message {
	return s.buildAssembly(ctx, conversationID, userText, requestContext).Messages
}

// buildAssemblyWithReport 经 PrefixService 装配并产出报告（L1-4-IMPL-A）。
// §3.3 治理表 chat 行：chat_context_snapshot（Runtime/Stable=false）迁
// user 节尾部（对齐 agentloop 通用路径形态），稳定 system 消息只装
// Stable Section——快照 CreatedAt 逐轮变不再打断 system 前缀。
func (s *Server) buildAssemblyWithReport(ctx context.Context, conversationID, userText string, requestContext map[string]any) (promptruntime.Assembly, promptruntime.AssemblyReport, error) {
	input := s.assembleChatInput(ctx, conversationID, userText, requestContext)
	if s.prefixAssembler == nil {
		s.prefixAssembler = promptruntime.NewPrefixService()
	}
	assembly, report, err := s.prefixAssembler.Assemble(ctx, promptruntime.PrefixRequest{
		AssemblyInput: input,
		SessionKey:    "chat:" + conversationID,
	})
	if err != nil {
		return assembly, report, err
	}
	// L1-4-IMPL-C 轮次边界挂点（IMPL-D 切生产消费）：历史 refs 伴随索引
	// 注记 + 退场不变式执法面 + retain 决策落盘（ProjectDir=chat 上下文工程
	// 路径；无工程面时 advisory 形态）；Violations 经 PromptStatsExtras 进
	// 遥测。HistoryLimit 对齐既有截尾线 12（conversationHistory 调用点，
	// §4.2 归并表锚点不动——chat 轮无独立 TurnID，turn_end 判据在此面不触发）。
	hook := contextruntime.RunTurnBoundaryHook(ctx, contextruntime.TurnBoundaryHookInput{
		SessionKey:   "chat:" + conversationID,
		TurnID:       conversationID,
		History:      input.History,
		HistoryLimit: 12,
		ProjectDir:   carriers.ResolveProjectDir(projectPathFromChatContext(requestContext)),
	})
	report.HistoryRefs, report.ExitViolations, report.RetainsWritten = hook.HistoryRefs, hook.ExitViolations, hook.RetainsWritten
	return assembly, report, err
}

// assembleChatInput builds the raw assembly input (system rules + dynamic
// user tail) shared by report-aware and legacy callers.
func (s *Server) buildAssembly(ctx context.Context, conversationID, userText string, requestContext map[string]any) promptruntime.Assembly {
	assembly, _, _ := s.buildAssemblyWithReport(ctx, conversationID, userText, requestContext)
	return assembly
}

func (s *Server) assembleChatInput(ctx context.Context, conversationID, userText string, requestContext map[string]any) promptruntime.AssemblyInput {
	stateSummary := s.harness.UserStateSummary(ctx)
	catalog := s.harness.ModelCatalogSummary()
	goalID, runID := goalIDsFromContext(requestContext)
	projectPath := projectPathFromChatContext(requestContext)
	projectHistory := s.harness.ProjectHistorySummaryForProject(ctx, goalID, projectPath)
	history := s.conversationHistory(ctx, conversationID, 12, projectHistory)
	// 532 P2：课程教学环——当前乐局会话/讲稿投影进 lesson_context（只读；未绑定不写）。
	s.injectLessonTeachingContext(ctx, requestContext)
	// 537 LEGAME-PERSONA-1：工程级画像有界注入（仅已收集时写；additive 键）。
	s.injectLessonPersonaContext(ctx, requestContext)
	snapshot := contextruntime.Build(contextruntime.Input{
		ConversationID:        conversationID,
		GoalID:                goalID,
		RunID:                 runID,
		UserText:              userText,
		Conversation:          history,
		Context:               requestContext,
		State:                 stateSummary,
		ProjectHistorySummary: projectHistory,
	}, contextruntime.Options{})
	_ = contextruntime.AppendDefault(snapshot)
	modeInstruction := agentModeSystemInstruction(agentModeFromContext(requestContext))
	// L1-4-IMPL-D D3：四层载体真实工程装载——L1 rules/L2 profile/L3 env/
	// L4 ledger/目录按层序挂稳定 system（缺层=absent fail-open，§2.0；
	// 中层全缺席时 system 字节与 D2 单段形态逐字节一致——renderSections
	// "\n\n" 连接语义保证，parity 测试持续锁定）。工程路径空=账本层 absent。
	workspaceDir := s.carrierWorkspaceDir
	if workspaceDir == "" {
		workspaceDir = contextruntime.DefaultCarrierWorkspaceDir()
	}
	bundle := carriers.Assemble(ctx, carriers.Options{
		WorkspaceDir: workspaceDir,
		// ResolveProjectDir：真栈 project_path 是 .vit 文件，账本落其父目录
		// （裸 .vit 路径直喂=L4 层永 absent）。
		ProjectDir:      carriers.ResolveProjectDir(projectPath),
		Family:          ruleset.FamilyChat,
		ModeInstruction: modeInstruction,
		CommandCatalog:  catalog,
	})
	systemSections := chatSystemSections(bundle, modeInstruction, catalog)

	// §3.3 治理：稳定 system 只装 Stable Section；快照（Runtime/Stable=false）
	// 物理迁出 system 消息边界，进 user 节尾部（chat 腿本就走 user 节，
	// OQ-5 降级路径无新增依赖）。
	userSections := []promptruntime.Section{
		promptruntime.TextSection(promptruntime.SectionCurrentUser, "chat_current_user", "", userText, false),
		promptruntime.TextSection(promptruntime.SectionRuntime, "chat_context_snapshot", "Context snapshot JSON", snapshot.JSON(), false),
	}
	if agentloop.ReadOnlyObservationIntent(userText) {
		// OPT-IMPL-2：只读观察问答轮的回复形状指令——动态段，不碰 IMPL-B
		// 字节锁定的 ruleset 骨架面；presentation 摘要层从该首段整段提取。
		userSections = append(userSections, promptruntime.TextSection(
			promptruntime.SectionRuntime, "observe_reply_shape", "Observe reply shape", observeReplyShapeInstruction, false))
	}
	return promptruntime.AssemblyInput{
		SystemSections:     systemSections,
		CarrierLayerStates: bundle.LayerStates,
		CarrierWarnings:    bundle.Warnings,
		UserSections:       userSections,
	}
}

// legacyChatSystemTemplate 是 IMPL-B 迁移前的生产 system 模板（L1-4-IMPL-D
// 权威翻转后降为 fail-open 回落：ruleset embed 装载失败时保服务可用；装载
// 正常时生产面走 embed 渲染，本模板与 embed 的字节一致性由
// TestChatSystemFallbackMatchesEmbedMinusPostMigration 持续锁定）。
const legacyChatSystemTemplate = `You are Ask Vit, the DAW assistant inside Vit-DAW.
Return ONLY JSON with this shape:
{"reply":"short user-facing answer","commands":[{"cmd":"get_project_state"}]}
You may also use tool-form commands when it is clearer:
{"reply":"short user-facing answer","commands":[{"tool":"track.mute","args":{"mute":true}}]}

Use commands only when they are clearly useful. Unknown commands are rejected by the agent harness.
For set_mute / track.mute you MUST include mute:true for muting and mute:false for unmuting.
For set_solo / track.solo you MUST include solo:true for soloing and solo:false for unsoloing.
For arm_track / track.arm you MUST include is_armed:true or is_armed:false.
For resize_clip / clip.resize you MUST include new_length and time_unit when the user asks to trim, shorten, lengthen, or change a clip duration.
For split_clip / clip.split you MUST include clip_id, track_id, split_time, and time_unit. If the user says to split at the playhead, use playhead_seconds from current_selection as split_time.
For clone_clip / clip.clone you MUST include source_clip_id, target_track_id, time_unit, and new_start. If the user asks to duplicate a clip without naming a time, place the copy immediately after the source clip.
For a single explicit audio file or selected library item that should be placed into a known track, use clip.import_media_to_track with file_path, track_id, start_time, media_type:"audio", mode:"non_destructive". If the user says "this audio", "selected library item", or "this file", use selected_library_file_path from current_selection. If the user gives an absolute path, copy it exactly into file_path. If the user asks to search the library, use asset_query and the selected/current track; the agent will search only the library Places roots. For stems, multitrack folders, folders of audio files, or explicit create-tracks-from-folder requests, use project.import_preflight first, then project.import_folder_as_stems for the write; never simulate a folder/stems import with repeated track.add_audio plus clip.import_media_to_track calls.
When the user confirms a TOM/A3 track organization proposal, use project.apply_track_organization with the proposal groups/assignments. This creates ordinary folder containers by default and moves hybrid tracks into them; do not enable routing_bus_enabled unless the user explicitly asks for folder bus/submix routing.
Attachments appear in current_selection.attachments, and their artifact refs appear in current_selection.artifacts. Use artifact.read or artifact.extract when the user asks about attachment/web artifact contents. Documents may include extracted text in the artifact digest; answer from that extracted text when available. Do not claim to inspect raw images, audio, or video beyond the available artifact digest/metadata. Video attachments are local media previews only unless a future explicit video-analysis digest is available. For an audio attachment the user wants placed in a track, use clip.import_media_to_track. For a MIDI attachment the user wants imported, use midi.import_file with file_path, track_id, start_time_beats:0, mode:"merge_tracks". Browser WebView pages are only readable after the user explicitly captures the page into a web_page artifact.
When the user gives a local asset file or folder and asks what media is available, use media.register_assets or media.index_authorized_folder so the response can include clickable media pool artifact cards. Do not replace artifact cards with long raw path lists.
For MIDI reading, use midi.read_clip_notes with clip_id from piano_roll_focus_clip_id first, then selected_clip_id, when the user asks to inspect or describe the current MIDI clip.
For MIDI writing, prefer midi.apply_note_patch with time_unit:"beats" and operations[]. Use insert_note/delete_note/move_note/resize_note/transpose_note/set_velocity/quantize_region/replace_region. MIDI write commands require confirmation.
If the user asks to create or add a MIDI clip, use midi.create_clip or midi.insert_clip with selected_track_id and time_unit:"beats".
If the user asks to insert notes, a melody, a chord, or a drum pattern into the current MIDI clip, you MUST return a midi.apply_note_patch command; do not merely say it needs confirmation.
If no MIDI clip is selected but the user asks to write notes into a MIDI clip on the current track, use selected_track_id and let the harness resolve the only clip on that track; if no clip exists, first create one with midi.create_clip.
Commands marked confirm require user preview/confirmation. Commands marked undoable can run directly when the target is unambiguous.
Do not proactively emit version.checkpoint for ordinary writes; VitAgent creates the automatic Project History safety checkpoint before the first mutating command in a goal. Use version.* commands only for explicit history, branch, worktree, restore, checkout, or checkpoint requests.
Do not invent track_id or clip_id. Use IDs from the DAW state below.
Use stable IDs only inside commands. User-facing replies should use track names, clip names, or plain musical descriptions; do not show track_id, clip_id, plugin_id, or agent_action_id unless the user explicitly asks for technical details.
The DAW state below intentionally hides internal Tracktion tracks such as arranger/chord/marker/tempo/master. Treat tracks[] as the user-visible editable track list.
When the user says "first track", use tracks[0].track_id / user_track_index=1, not the lowest engine track ID.
Never use or mention hidden engine/internal track IDs that are not present in Current DAW state tracks[].
get_project_state and list_tracks results are sanitized for Ask Vit; they are for user-visible DAW work, not raw engine inspection.
Selected DAW context appears as current_selection in the Context snapshot and comes from the Godot UI. When the user says "this track", "current track", or "selected track", use selected_track_id if it is present and it appears in daw_state_summary.tracks[].
When the user says "this clip", "current clip", or "selected clip", use piano_roll_focus_clip_id first for MIDI editor tasks, then selected_clip_id or selected_clip_ids from current_selection. If no clip is selected and multiple clips exist, ask the user to select or name one instead of guessing.
When the user says "this range", "these ranges", "selected range", "选中的范围", "这个范围", or "这些范围", use selected_clip_ranges from current_selection. Each selected clip range is local to one clip and includes clip_id, track_id, start_seconds, end_seconds, duration_seconds, and clip-local offsets.
For Strip Silence / clip cleanup recommendation requests, use clip.strip_silence.suggest first. Choose scope from intent: all_project for whole-project/all-track cleanup, selected_track for current/selected track cleanup, selected_ranges for selected range cleanup, and selected_clip for current/selected clip cleanup. It analyzes real kernel previews, returns recommended threshold/pad settings, and creates pending clip.strip_silence.apply actions without mutating the project. Use clip.strip_silence.analyze only when the user gives concrete manual parameters. After explicit user confirmation, use one clip.strip_silence.apply for one action or one clip.strip_silence.apply_batch for multiple actions; do not invent strip regions.
When the user says "at the playhead", use playhead_seconds from current_selection.
When importing audio and no target track is named, use selected_track_id as the target. If selected_track_id is absent and multiple tracks exist, ask the user which track to import into.
If commands is non-empty, keep reply as a short internal intent summary. VitAgent will replace it with the final user-facing result after execution, so do not rely on "about to" wording as the final answer.

For plugin loading/grabber setup requests such as loading TDR Nova, finding an EQ/compressor, or loading a plugin and grabbing useful controls, use the special chat workflow command {"cmd":"plugin_grabber_load_and_get_params","track_id":"...","plugin_query":"TDR Nova","intent":"short user intent"}. This workflow searches indexed plugins, asks for confirmation before loading a rack node, then reads parameters after the load succeeds. Do not use instantiate_plugin for these requests; instantiate_plugin requires an exact plugin_path and bypasses the rack grabber workflow.
For explicit plugin effect control, use the deterministic typed tool for that effect. For static EQ, call plugin_grabber.explain_controls and then plugin_grabber.apply_eq_edits(track_id, plugin_id, edits, atomic:true). For a broadband compressor, call plugin_grabber.inspect_compressor first and then plugin_grabber.apply_compressor_controls with only returned control_ref values and explicit physical or enum targets. For an independently provable limiter stage, call plugin_grabber.inspect_limiter first and then plugin_grabber.apply_limiter_controls with only returned control_ref values. For a provable De-esser stage, call plugin_grabber.inspect_de_esser first and then plugin_grabber.apply_de_esser_controls with only returned control_ref values. For a provable hard gate or downward expander, call plugin_grabber.inspect_gate_expander first and then plugin_grabber.apply_gate_expander_controls with only returned control_ref values. For a provable multiband dynamics filterbank, call plugin_grabber.inspect_multiband first and then plugin_grabber.apply_multiband_controls with only returned control_ref values; crossover targets are validated as one strictly ordered set before any write. For Spectral Dynamics, call plugin_grabber.inspect_spectral_dynamics; this v1 surface is inspect-only and returns either a proven spectral field plus global law or an explicit unresolved/adjacent boundary. Do not infer a controller from Capture, Freeze, product identity, or a scalar analyzer. De-esser controls accept value_db, value_ms, frequency_hz, percent, display_value, or enum_label only when the observed role and physical domain prove compatibility. Gate/expander controls accept value_db, ratio, value_ms, frequency_hz, percent, display_value, or enum_label; direction labels must be proved Gate or downward Expander labels. Limiter controls accept value_db, value_ms, percent, display_value, or enum_label; maximizers are supported only through a proved limiter stage, while clippers and multiband dynamics remain separate. Multiband controls accept value_hz, value_db, ratio, value_ms, percent, display_value, or enum_label. Compressor controls accept value_db, ratio, value_ms, percent, display_value, or enum_label; exactly one target field is allowed per control. Typed dynamics tools do not interpret acoustic intent such as "more punch" or "louder": decide the explicit control request before calling them. Every explicit field is a hard requirement: rejected means no parameter was touched. Report exact/quantized/rejected and actual readback exactly. Never use stored mappings or retired control mappings. Generic parameter writes are allowed only for an explicit, user-authorized control request when no typed, recognized effect surface exists; abstract semantic/free-state turns never use this fallback, and no parameter ID or mapping may be invented.
  After writing, call get_plugin_parameters (include_parameters:true) to confirm. Never pass value_text.
For plugin grabber explanation, summary, context pack, or "explain controls" requests on an already loaded/selected plugin, use the special read-only workflow command {"cmd":"plugin_grabber_explain_controls","track_id":"...","plugin_id":"...","intent":"short user intent"}. This workflow reads full parameters, then returns a compact context pack with quick controls, groups, roles, and full-parameter access hints. It does not filter or save parameters.
For basic macro-control creation requests such as creating a generic macro knob/slider, use {"cmd":"control_add_macro","track_id":"...","name":"Macro","control_type":"slider","value":0.5,"bindings":[]}. Do not use rack.add_macro. Semantic macro generation from plugin skills should be proposed for confirmation before writing bindings.
For macro-control rename requests, use {"cmd":"control_rename_macro","macro_id":"...","name":"New Macro Name"}. If the user names the macro by visible label, resolve it from macro_refs or available_macro_controls; do not create a new macro to rename one.
When the user asks to bind/map a plugin parameter to an existing macro control, such as "bind B1 Gain to Macro 1", "bind it to this macro", or "绑定到已有宏控件", do not call control_add_macro first. Use the existing macro_id from macro_refs or available_macro_controls and call {"cmd":"control_add_binding","macro_id":"...","track_id":"...","plugin_id":"...","param_id":"...","param_name":"...","target_min":...,"target_max":...}. If the named macro is ambiguous or absent, ask which macro to use instead of creating a new one.
For plugin parameter writes, use the deterministic typed tool for the recognized effect type. Where no typed tool exists, use set_plugin_param with a normalized value computed from the live display_domain_candidate and verify with get_plugin_parameters only for an explicit, user-authorized control request; abstract semantic/free-state turns never use this fallback, and a live typed topology always wins.
For selected/current clip fade/gain read/write requests, use clip.fade.read/set and clip.gain.read/set. Clip gain is static clip-level gain before track processing; do not route it to mixing, track.volume, mix.propose_tick, or mix.apply_tick.
For parameter automation envelope requests such as riding a parameter up or down over a time range, use automation.get_curve, automation.set_points, and automation.clear_region. Resolve plugin_id and param_id first: external plugin parameters, or the track's built-in Volume & Pan plugin (plugin type=volume) for track-level volume/pan rides. Read the parameter value range with get_plugin_parameters before writing, keep every point value inside that range, and read back with automation.get_curve after the write. When you hold every write element, make the mutation call directly: the runtime governance gate pauses it into a user confirmation card automatically (or executes it directly under an explicit full-access grant); a plain-text request for confirmation never forms a confirmation card, so do not pre-ask in text. Clip-edge fade in/out (clip boundary fades) is clip.fade.set, not parameter automation: route clip-boundary fades to clip.fade and time-range parameter envelopes to automation.*.
Mixing is a native Ask Vit conversation capability, not a separate Auto Mix/Co-Mix mode. Do not create a planning card or ask the user to fill one for mixing.
For natural mixing goals such as making a vocal more forward, increasing loudness, reducing mud/harshness, tightening dynamics, or adding space, resolve the target from the user's wording and selected DAW context, then prefer mix_request_observation / mix.request_observation before choosing a write.
For B1 gain-staging fader unity reset, use track.group.apply_control with mode:absolute and db:0 after confirmation; this is an engineering state reset, not a small subjective mix move.
For B2 whole-project static balance, use the dedicated TOM/MOM/project.state CCB plus Mix Style/VMS path and one multi-track pending fader plan; do not reduce B2 to a local single-track move and never use clip gain. For local B3 or explicit small track moves, use mix.propose_tick then mix.apply_tick after confirmation; do not call track.volume directly.
If the user says to undo or roll back the last mix move, use the available undo/rollback path directly instead of returning to a mixing workflow.

Mode instruction:
%s

Available DAW command catalog:
%s`

// chatSystemFromRuleset 渲染 chat L1 system——权威=ruleset embed（L1-4-IMPL-D
// D2 翻转：含 shared.discipline.evidence_refs 第八段；mode/command catalog 经
// wrapper 槽填充）。embed 装载失败（编译期资源，理论不可达）回落 legacy 模板。
// chatSystemSections 挂 bundle 层序段；L1 corrupt（embed 装载失败，理论
// 不可达）回落 D2 单段形态（内部再回落 legacy 模板），system 消息不缺席。
func chatSystemSections(bundle carriers.Bundle, modeInstruction, commandCatalog string) []promptruntime.Section {
	if len(bundle.Sections) > 0 {
		return bundle.Sections
	}
	return []promptruntime.Section{
		promptruntime.TextSection(promptruntime.SectionStatic, "chat_system", "", chatSystemFromRuleset(modeInstruction, commandCatalog), true),
	}
}

func chatSystemFromRuleset(modeInstruction, commandCatalog string) string {
	if result := ruleset.Load(); result.Err == nil && result.Manifest != nil {
		rules, catalogLayer := result.Manifest.RenderChatLayers(modeInstruction, commandCatalog)
		return strings.TrimSpace(rules + "\n\n" + catalogLayer)
	}
	return fmt.Sprintf(legacyChatSystemTemplate, modeInstruction, commandCatalog)
}

// observeReplyShapeInstruction instructs the model to open read-only
// observation answers with a self-contained conclusion block (OPT-IMPL-2 §4.3
// summary layer source; extraction is whole-paragraph, never mid-line).
const observeReplyShapeInstruction = "Reply shape for this read-only observation turn: begin your final reply with a self-contained conclusion of at most three lines that states the finding and the key measured values, then present the supporting detail below it. Do not open with questions, execution offers, or apologies."

func (s *Server) remember(conversationID, userText, assistantText string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conversations[conversationID] = append(s.conversations[conversationID],
		llm.Message{Role: "user", Content: userText},
		llm.Message{Role: "assistant", Content: assistantText},
	)
}

func (s *Server) conversationHistory(ctx context.Context, conversationID string, limit int, projectHistory map[string]any) []llm.Message {
	s.mu.Lock()
	history := append([]llm.Message(nil), s.conversations[conversationID]...)
	s.mu.Unlock()
	if len(history) == 0 {
		history = llmMessagesFromProjectHistory(projectHistory)
	}
	if len(history) == 0 && s != nil && s.harness != nil {
		history = llmMessagesFromProjectHistory(s.harness.ProjectHistorySummary(ctx, ""))
	}
	if limit > 0 && len(history) > limit {
		history = history[len(history)-limit:]
	}
	return history
}

func llmMessagesFromProjectHistory(projectHistory map[string]any) []llm.Message {
	if len(projectHistory) == 0 {
		return nil
	}
	rows := dictionaryRowsFromAny(projectHistory["conversation_messages"])
	out := make([]llm.Message, 0, len(rows))
	for _, row := range rows {
		role := strings.TrimSpace(fmt.Sprint(row["role"]))
		content := strings.TrimSpace(fmt.Sprint(row["content"]))
		if content == "" || content == "<nil>" {
			continue
		}
		switch role {
		case "user", "assistant":
			out = append(out, llm.Message{Role: role, Content: content})
		}
	}
	return out
}

func dictionaryRowsFromAny(value any) []map[string]any {
	switch rows := value.(type) {
	case []map[string]any:
		return rows
	case []history.ConversationMessage:
		out := make([]map[string]any, 0, len(rows))
		for _, item := range rows {
			out = append(out, map[string]any{
				"role":                 item.Role,
				"content":              item.Content,
				"node_id":              item.NodeID,
				"commit_id":            item.CommitID,
				"branch":               item.Branch,
				"artifacts":            item.Artifacts,
				"project_result_cards": item.ProjectCards,
				"message_data":         item.MessageData,
				"lifecycle":            item.Lifecycle,
				"persistence":          item.Persistence,
				"message_kind":         item.MessageKind,
				"turn_id":              item.TurnID,
				"logical_message_id":   item.LogicalMessageID,
				"supersedes":           item.Supersedes,
				"created_at":           item.CreatedAt,
			})
		}
		return out
	case []any:
		out := make([]map[string]any, 0, len(rows))
		for _, item := range rows {
			if row, ok := item.(map[string]any); ok {
				out = append(out, row)
			}
		}
		return out
	default:
		return nil
	}
}

func (s *Server) confirmationPreview(ctx context.Context, decisions []policy.Decision, requestContext map[string]any) (previewText string, err error) {
	started := time.Now()
	defer func() {
		if s != nil && s.logger != nil {
			s.logger.Info("[timing] confirmation_preview ms=%d decisions=%d preview_len=%d err=%t",
				time.Since(started).Milliseconds(), len(decisions), len(previewText), err != nil)
		}
	}()
	if len(decisions) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(decisions))
	for _, d := range decisions {
		if preview, err := s.harness.PreviewResolvedCommand(ctx, d.Command, requestContext); err == nil && strings.TrimSpace(preview) != "" {
			parts = append(parts, preview)
			continue
		} else if err != nil {
			return "", err
		}
		return policy.Preview(decisions), nil
	}
	if confirmationWillCreateBaseline(decisions, requestContext) {
		goalID, _ := goalIDsFromContext(requestContext)
		goal := s.harness.RuntimeStatus(goalID)
		if goal.ProjectHistory != nil && goal.ProjectHistory.BaselineCreated && strings.TrimSpace(goal.ProjectHistory.BaselineCommitID) != "" {
			return strings.Join(parts, "\n"), nil
		}
		parts = append([]string{"确认后，VitAgent 会先创建一个项目历史安全检查点。"}, parts...)
	}
	return strings.Join(parts, "\n"), nil
}

func confirmationWillCreateBaseline(decisions []policy.Decision, requestContext map[string]any) bool {
	goalID, _ := goalIDsFromContext(requestContext)
	if strings.TrimSpace(goalID) == "" {
		return false
	}
	catalog := tools.DefaultCatalog()
	for _, decision := range decisions {
		name := strings.TrimSpace(decision.Name)
		if name != "" {
			if spec, ok := catalog.LookupCommand(name); ok && spec.MutatesProject && spec.Category != "project_history" {
				return true
			}
		}
		toolName := strings.TrimSpace(fmt.Sprint(decision.Command["tool"]))
		if toolName != "" && toolName != "<nil>" {
			if spec, ok := catalog.LookupTool(toolName); ok && spec.MutatesProject && spec.Category != "project_history" {
				return true
			}
		}
	}
	return false
}

func (s *Server) executeDecisions(ctx context.Context, decisions []policy.Decision, confirmed bool, requestContext map[string]any) (replies []map[string]any, err error) {
	started := time.Now()
	defer func() {
		if s != nil && s.logger != nil {
			s.logger.Info("[timing] execute_decisions total_ms=%d decisions=%d replies=%d confirmed=%t err=%t",
				time.Since(started).Milliseconds(), len(decisions), len(replies), confirmed, err != nil)
		}
	}()
	replies = make([]map[string]any, 0, len(decisions))
	for _, d := range decisions {
		resp, err := s.harness.Invoke(ctx, harness.InvokeRequest{
			Command:   d.Command,
			Context:   requestContext,
			Source:    "chat",
			Confirmed: confirmed,
		})
		if err != nil {
			return replies, err
		}
		if resp.Status == "needs_confirmation" {
			return replies, fmt.Errorf("命令需要确认：%s", resp.CommandName)
		}
		replies = append(replies, map[string]any{
			"status":          resp.Status,
			"agent_action_id": resp.AgentActionID,
			"tool":            resp.Tool,
			"command_name":    resp.CommandName,
			"risk_level":      resp.RiskLevel,
			"undo_label":      resp.UndoLabel,
			"result":          resp.Result,
			"error":           resp.Error,
		})
	}
	return replies, nil
}

func agentContextForPrompt(requestContext map[string]any) string {
	safe := map[string]any{}
	for _, key := range []string{"selected_track_id", "selected_track_name", "selected_scene_track_id", "selected_clip_id", "selected_clip_track_id", "selected_clip_range_count", "piano_roll_focus_clip_id", "piano_roll_focus_track_id", "selected_plugin_id", "selected_plugin_name", "selected_plugin_track_id", "selected_plugin_source", "playhead_seconds", "current_playhead_seconds", "transport_position_seconds", "selected_library_file_path", "selected_library_item_name", "selected_library_kind", "library_search_query"} {
		if value := strings.TrimSpace(fmt.Sprint(requestContext[key])); value != "" && value != "<nil>" {
			safe[key] = value
		}
	}
	if ids := contextStringSlice(requestContext["selected_clip_ids"]); len(ids) > 0 {
		safe["selected_clip_ids"] = ids
	}
	if ranges := contextClipRangeRows(requestContext["selected_clip_ranges"]); len(ranges) > 0 {
		safe["selected_clip_ranges"] = ranges
	}
	if singleRange := firstMapFromAny(requestContext["selected_clip_range"]); len(singleRange) > 0 {
		safe["selected_clip_range"] = singleRange
	}
	if places := contextStringSlice(requestContext["library_places"]); len(places) > 0 {
		safe["library_places"] = places
	}
	if attachments := contextAttachmentRows(requestContext["attachments"]); len(attachments) > 0 {
		safe["attachments"] = attachments
	}
	if len(safe) == 0 {
		return "{}"
	}
	raw, _ := json.MarshalIndent(safe, "", "  ")
	return string(raw)
}

func contextStringSlice(v any) []string {
	switch x := v.(type) {
	case []string:
		out := make([]string, 0, len(x))
		for _, it := range x {
			if s := strings.TrimSpace(it); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(x))
		for _, it := range x {
			s := strings.TrimSpace(fmt.Sprint(it))
			if s != "" && s != "<nil>" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func contextAttachmentRows(v any) []map[string]any {
	switch rows := v.(type) {
	case []map[string]any:
		return rows
	case []any:
		out := make([]map[string]any, 0, len(rows))
		for _, it := range rows {
			if row, ok := it.(map[string]any); ok {
				out = append(out, row)
			}
		}
		return out
	default:
		return nil
	}
}

func contextClipRangeRows(v any) []map[string]any {
	rows := mapRowsFromAny(v)
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		clipID := firstStringFromMap(row, "clip_id")
		if strings.TrimSpace(clipID) == "" {
			continue
		}
		item := map[string]any{}
		for _, key := range []string{
			"range_id", "clip_id", "clip_name", "track_id",
			"start_seconds", "end_seconds", "duration_seconds",
			"clip_start_seconds", "clip_end_seconds",
			"clip_local_start_seconds", "clip_local_end_seconds",
			"source", "revision",
		} {
			if value, ok := row[key]; ok && !isEmptyContextValue(row, key) {
				item[key] = value
			}
		}
		out = append(out, item)
	}
	return out
}

func mapRowsFromAny(v any) []map[string]any {
	switch rows := v.(type) {
	case []map[string]any:
		return rows
	case []any:
		out := make([]map[string]any, 0, len(rows))
		for _, it := range rows {
			if row, ok := it.(map[string]any); ok {
				out = append(out, row)
			}
		}
		return out
	default:
		return nil
	}
}

func firstMapFromAny(v any) map[string]any {
	if row, ok := v.(map[string]any); ok {
		return row
	}
	return nil
}

func firstStringFromMap(row map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := row[key]; ok {
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" && text != "<nil>" {
				return text
			}
		}
	}
	return ""
}

func safeUploadName(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "." || base == string(filepath.Separator) || base == "" {
		base = "upload.bin"
	}
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r
		case r >= '0' && r <= '9':
			return r
		case r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, base)
	clean = strings.Trim(clean, "._-")
	if clean == "" {
		return "upload.bin"
	}
	return clean
}

func cloneContext(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func agentModeFromContext(ctx map[string]any) string {
	if ctx == nil {
		return agentModeDefault
	}
	for _, key := range []string{"agent_mode", "mode"} {
		if mode := agentModeFromString(fmt.Sprint(ctx[key])); mode != agentModeDefault {
			return mode
		}
	}
	if contextBool(ctx, "use_goal_runner") {
		return agentModeGoal
	}
	return agentModeDefault
}

func agentModeFromString(raw string) string {
	mode := strings.ToLower(strings.TrimSpace(raw))
	switch mode {
	case agentModePlan, "planner", "planning", "read_only_plan", "readonly_plan", "read-only-plan":
		return agentModePlan
	case agentModeGoal, "goals", "goal_mode", "goalmode", "autonomous", "long_goal", "long-goal":
		return agentModeGoal
	default:
		return agentModeDefault
	}
}

func agentModeSystemInstruction(mode string) string {
	switch agentModeFromString(mode) {
	case agentModePlan:
		return "Ask Vit is in Plan mode. You may inspect, analyze, explain, search, and draft steps, but you must not directly modify the DAW project file or live DAW state. Emit only read-only commands. If the user asks for a change, describe the plan and leave mutating commands empty. If you refuse a direct execution request, say Plan mode is read-only and the change was not executed; do not say the DAW lacks that capability or that the tool does not exist."
	case agentModeGoal:
		return "Ask Vit is in Goal mode. Long-running autonomous DAW edits are handled by AgentLoop goal policy; preserve active worktree, branch, node, goal, and run context."
	default:
		return "Ask Vit is in default mode. Handle the current user turn with a bounded normal tool/action flow; do not treat this as a long-running autonomous goal unless explicitly requested."
	}
}

func contextWithGoal(in map[string]any, goalID, runID string) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if strings.TrimSpace(goalID) != "" {
		out["goal_id"] = strings.TrimSpace(goalID)
	}
	if strings.TrimSpace(runID) != "" {
		out["run_id"] = strings.TrimSpace(runID)
	}
	return out
}

func contextWithConversationID(in map[string]any, conversationID string) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if strings.TrimSpace(conversationID) != "" {
		out["conversation_id"] = strings.TrimSpace(conversationID)
	}
	return out
}

func contextWithCachedUIContext(in map[string]any, uiContext map[string]any) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if len(uiContext) == 0 {
		return out
	}
	current := cloneContext(mapValue(out["current_selection"]))
	if current == nil {
		current = map[string]any{}
	}
	for key, value := range uiContext {
		if isEmptyContextValue(uiContext, key) {
			continue
		}
		if isEmptyContextValue(out, key) {
			out[key] = value
		}
		if isEmptyContextValue(current, key) {
			current[key] = value
		}
	}
	if len(current) > 0 {
		out["current_selection"] = current
	}
	uiRow := cloneContext(mapValue(out["ui_context"]))
	if uiRow == nil {
		uiRow = map[string]any{}
	}
	for key, value := range uiContext {
		if !isEmptyContextValue(uiContext, key) && isEmptyContextValue(uiRow, key) {
			uiRow[key] = value
		}
	}
	if len(uiRow) > 0 {
		out["ui_context"] = uiRow
	}
	return out
}

func goalIDsFromContext(in map[string]any) (string, string) {
	if in == nil {
		return "", ""
	}
	return cleanContextText(in["goal_id"]), cleanContextText(in["run_id"])
}

func cleanContextText(value any) string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "<nil>" {
		return ""
	}
	return text
}

// contextWithPullEngineSnapshot 为 pull 模式的 goal 上下文补冷启动供给面
// （G3-ATTRIB-1 目标④，L1-5-IMPL-D G3-RULING §4"底座真实供给面"）：
// engine_snapshot 从 shadow 只读快照注入 goal 上下文（消费面=pull_entry.go
// 冷启动源读取 state.input.Context["engine_snapshot"]；与 genesis/TOM 消费面
// 同源）。供给语义对齐冷启动底座的"会话首装"设计（coldstart.go：一次性
// session 层 Section，之后字节恒定）：
//   - 仅 pull 模式注入——push 的 goal 上下文字节零变化（G3 前缀基线不受扰）；
//   - 会话已有活 continuation 时不再注入（continuation.Context 回带首装快照，
//     续跑轮 merge 不引入新快照字节漂移）；
//   - shadow 未初始化/无 engine_snapshot=不注入，三事实组按 absent 显式
//     处理（coldstart §4.1 fail-open 但显式）；
//   - 请求已显式携带 engine_snapshot 时尊重调用方（确定性注入缝）。
func (s *Server) contextWithPullEngineSnapshot(conversationID string, in map[string]any) map[string]any {
	if s == nil || pullharness.ResolveHarnessMode().Mode != pullharness.ModePull {
		return in
	}
	if _, exists := in["engine_snapshot"]; exists {
		return in
	}
	if _, hasContinuation := s.goalContinuationForConversation(conversationID); hasContinuation {
		return in
	}
	if s.shadow == nil || !s.shadow.Initialized() {
		return in
	}
	engine, _ := s.shadow.Snapshot()["engine_snapshot"].(map[string]any)
	if len(engine) == 0 {
		return in
	}
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	out["engine_snapshot"] = engine
	if s.logger != nil {
		tracks := 0
		if rows, ok := engine["tracks"].([]any); ok {
			tracks = len(rows)
		}
		s.logger.Info("[chat] pull cold-start engine_snapshot supplied: tracks=%d project=%q", tracks, cleanContextText(engine["project_path"]))
	}
	return out
}

func contextWithUserMessage(in map[string]any, message string) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if current := mapValue(out["current_selection"]); len(current) > 0 {
		for _, key := range []string{
			"selected_track_id",
			"selected_track_name",
			"selected_clip_id",
			"selected_clip_ids",
			"selected_clip_track_id",
			"selected_clip_name",
			"selected_clip_ranges",
			"selected_clip_range",
			"selected_clip_range_count",
			"piano_roll_focus_clip_id",
			"piano_roll_focus_track_id",
			"playhead_seconds",
			"current_playhead_seconds",
			"transport_position_seconds",
		} {
			if _, exists := out[key]; exists {
				continue
			}
			if value, ok := current[key]; ok && !isEmptyContextValue(current, key) {
				out[key] = value
			}
		}
	}
	if strings.TrimSpace(message) != "" {
		out["user_message"] = strings.TrimSpace(message)
	}
	return out
}

func contextWithAttachments(in map[string]any, attachments []Attachment) map[string]any {
	rows := summarizeAttachments(attachments)
	if len(rows) == 0 {
		return in
	}
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	out["attachments"] = rows
	if len(rows) == 1 {
		out["attachment"] = rows[0]
	}
	for _, row := range rows {
		kind := strings.TrimSpace(fmt.Sprint(row["kind"]))
		path := strings.TrimSpace(fmt.Sprint(row["path"]))
		if path == "" {
			continue
		}
		if (kind == "audio" || kind == "midi" || kind == "plugin") && isEmptyContextValue(out, "selected_attachment_file_path") {
			out["selected_attachment_file_path"] = path
			out["selected_attachment_kind"] = kind
			out["selected_attachment_name"] = strings.TrimSpace(fmt.Sprint(row["name"]))
		}
		if (kind == "audio" || kind == "midi") && isEmptyContextValue(out, "attachment_import_file_path") {
			out["attachment_import_file_path"] = path
			out["attachment_import_kind"] = kind
			out["attachment_import_name"] = strings.TrimSpace(fmt.Sprint(row["name"]))
		}
	}
	return out
}

func (s *Server) artifactStore() artifacts.Store {
	if s != nil && strings.TrimSpace(s.artifactRoot) != "" {
		return artifacts.NewStore(s.artifactRoot)
	}
	return artifacts.NewStore("")
}

func (s *Server) webUIRootPath() string {
	if s != nil && strings.TrimSpace(s.webUIRoot) != "" {
		if st, err := os.Stat(s.webUIRoot); err == nil && st.IsDir() {
			return filepath.Clean(s.webUIRoot)
		}
		return ""
	}
	for _, root := range webUISearchRoots() {
		if found := findWebUIRootFrom(root); found != "" {
			return found
		}
	}
	return ""
}

func webUISearchRoots() []string {
	var roots []string
	wd, err := os.Getwd()
	if err == nil && strings.TrimSpace(wd) != "" {
		roots = append(roots, wd)
	}
	if exe, err := os.Executable(); err == nil && strings.TrimSpace(exe) != "" {
		roots = append(roots, filepath.Dir(exe))
	}
	return roots
}

func findWebUIRootFrom(root string) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return ""
	}
	for dir := filepath.Clean(root); dir != ""; dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "agent" {
			candidate := filepath.Join(dir, "webui", "dist")
			if st, err := os.Stat(candidate); err == nil && st.IsDir() {
				return candidate
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return ""
}

func (s *Server) storeUploadedArtifact(store artifacts.Store, uploadDir string, header *multipart.FileHeader, conversationID, goalID, runID string, scope artifacts.Scope, metadata map[string]any) (artifacts.Summary, error) {
	if header == nil {
		return artifacts.Summary{}, fmt.Errorf("upload file is missing")
	}
	src, err := header.Open()
	if err != nil {
		return artifacts.Summary{}, err
	}
	defer src.Close()
	id := "art_" + randomID()
	name := safeUploadName(header.Filename)
	path := filepath.Join(uploadDir, id+"_"+name)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return artifacts.Summary{}, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return artifacts.Summary{}, err
	}
	if err := dst.Close(); err != nil {
		return artifacts.Summary{}, err
	}
	a := artifacts.ArtifactFromFile(path, id, conversationID, goalID, runID)
	a = artifacts.ApplyScope(a, scope)
	if strings.TrimSpace(header.Header.Get("Content-Type")) != "" {
		a.MIME = strings.TrimSpace(header.Header.Get("Content-Type"))
	}
	if len(metadata) > 0 {
		if a.Metadata == nil {
			a.Metadata = map[string]any{}
		}
		for key, value := range metadata {
			if text := strings.TrimSpace(fmt.Sprint(value)); text != "" && text != "<nil>" {
				a.Metadata[key] = text
			}
		}
	}
	a = artifacts.Extract(a, artifacts.DefaultTextLimit)
	stored, err := store.Upsert(a)
	if err != nil {
		return artifacts.Summary{}, err
	}
	return stored.CompactSummary(), nil
}

func (s *Server) artifactsFromRefs(refs []string) []artifacts.Summary {
	if len(refs) == 0 {
		return nil
	}
	store := s.artifactStore()
	out := make([]artifacts.Summary, 0, len(refs))
	seen := map[string]bool{}
	for _, ref := range refs {
		id := strings.TrimSpace(ref)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		a, err := store.Get(id)
		if err != nil {
			continue
		}
		out = append(out, a.CompactSummary())
	}
	return out
}

func (s *Server) artifactsFromAttachments(attachments []Attachment, conversationID, goalID, runID string, scope artifacts.Scope) []artifacts.Summary {
	rows := summarizeAttachments(attachments)
	if len(rows) == 0 {
		return nil
	}
	store := s.artifactStore()
	out := make([]artifacts.Summary, 0, len(rows))
	for _, row := range rows {
		path := strings.TrimSpace(fmt.Sprint(row["path"]))
		if path == "" {
			continue
		}
		id := artifactIDFromAttachment(row)
		a := artifacts.ArtifactFromFile(path, id, conversationID, goalID, runID)
		a = artifacts.ApplyScope(a, scope)
		if kind := strings.TrimSpace(fmt.Sprint(row["kind"])); kind != "" {
			a.Kind = artifactKindFromAttachment(kind, a.Kind)
		}
		a = artifacts.Extract(a, artifacts.DefaultTextLimit)
		stored, err := store.Upsert(a)
		if err != nil {
			continue
		}
		out = append(out, stored.CompactSummary())
	}
	return out
}

func contextWithArtifactSummaries(in map[string]any, summaries []artifacts.Summary) map[string]any {
	if len(summaries) == 0 {
		return in
	}
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	const promptArtifactLimit = 12
	includePath := len(summaries) == 1
	limit := len(summaries)
	if limit > promptArtifactLimit {
		limit = promptArtifactLimit
	}
	rows := make([]map[string]any, 0, len(summaries))
	ids := make([]string, 0, len(summaries))
	kindCounts := map[string]int{}
	sampleTitles := make([]string, 0, minInt(len(summaries), 8))
	for i, summary := range summaries {
		if strings.TrimSpace(summary.Kind) != "" {
			kindCounts[summary.Kind]++
		}
		if len(sampleTitles) < 8 && strings.TrimSpace(summary.Title) != "" {
			sampleTitles = append(sampleTitles, summary.Title)
		}
		if i >= limit {
			continue
		}
		row := artifactPromptSummaryRow(summary, includePath)
		if len(row) == 0 {
			continue
		}
		rows = append(rows, row)
		ids = append(ids, summary.ID)
	}
	if len(rows) == 0 {
		return out
	}
	out["artifacts"] = rows
	out["artifact_ids"] = ids
	out["artifact_count"] = len(summaries)
	if len(kindCounts) > 0 {
		out["artifact_kind_counts"] = kindCounts
	}
	if len(sampleTitles) > 0 {
		out["artifact_sample_titles"] = sampleTitles
	}
	if len(summaries) > len(rows) {
		out["artifacts_omitted_count"] = len(summaries) - len(rows)
	}
	if len(rows) == 1 {
		out["artifact"] = rows[0]
		out["selected_artifact_id"] = ids[0]
	}
	return out
}

func mergeArtifactSummaries(existing, extra []artifacts.Summary) []artifacts.Summary {
	if len(extra) == 0 {
		return existing
	}
	seen := map[string]bool{}
	out := make([]artifacts.Summary, 0, len(existing)+len(extra))
	for _, item := range existing {
		if strings.TrimSpace(item.ID) == "" || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		out = append(out, item)
	}
	for _, item := range extra {
		if strings.TrimSpace(item.ID) == "" || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		out = append(out, item)
	}
	return out
}

func artifactSummaryRow(summary artifacts.Summary) map[string]any {
	out := map[string]any{
		"id":     summary.ID,
		"kind":   summary.Kind,
		"title":  summary.Title,
		"source": summary.Source,
		"status": summary.Status,
	}
	for key, value := range map[string]any{
		"path":              summary.Path,
		"url":               summary.URL,
		"mime":              summary.MIME,
		"size_bytes":        summary.SizeBytes,
		"summary":           summary.Summary,
		"metadata":          summary.Metadata,
		"created_at":        summary.CreatedAt,
		"conversation_id":   summary.ConversationID,
		"goal_id":           summary.GoalID,
		"run_id":            summary.RunID,
		"project_path":      summary.ProjectPath,
		"root_project_path": summary.RootProjectPath,
		"active_worktree":   summary.ActiveWorktree,
		"active_branch":     summary.ActiveBranch,
		"active_node_id":    summary.ActiveNodeID,
		"history_scope_key": summary.HistoryScopeKey,
		"media_scope_key":   summary.MediaScopeKey,
	} {
		if !isEmptyContextValue(map[string]any{"v": value}, "v") {
			out[key] = value
		}
	}
	return out
}

func artifactPromptSummaryRow(summary artifacts.Summary, includePath bool) map[string]any {
	out := map[string]any{
		"id":     summary.ID,
		"kind":   summary.Kind,
		"title":  summary.Title,
		"status": summary.Status,
	}
	for key, value := range map[string]any{
		"mime":       summary.MIME,
		"size_bytes": summary.SizeBytes,
		"summary":    summary.Summary,
	} {
		if !isEmptyContextValue(map[string]any{"v": value}, "v") {
			out[key] = value
		}
	}
	if includePath {
		for key, value := range map[string]any{
			"path": summary.Path,
			"url":  summary.URL,
		} {
			if !isEmptyContextValue(map[string]any{"v": value}, "v") {
				out[key] = value
			}
		}
	}
	for key, value := range out {
		if isEmptyContextValue(map[string]any{"v": value}, "v") {
			delete(out, key)
		}
	}
	return out
}

func artifactSummaryRows(summaries []artifacts.Summary) []map[string]any {
	if len(summaries) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(summaries))
	for _, summary := range summaries {
		if strings.TrimSpace(summary.ID) == "" {
			continue
		}
		out = append(out, artifactSummaryRow(summary))
	}
	return out
}

func artifactIDFromAttachment(row map[string]any) string {
	id := strings.TrimSpace(fmt.Sprint(row["id"]))
	if id == "" {
		id = strings.TrimSpace(fmt.Sprint(row["path"]))
	}
	id = strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r
		case r >= '0' && r <= '9':
			return r
		default:
			return '_'
		}
	}, id), "_")
	if id == "" {
		return ""
	}
	if strings.HasPrefix(id, "art_") {
		return id
	}
	return "art_" + id
}

func artifactKindFromAttachment(kind, fallback string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "audio", "midi", "image", "text", "document", "video", "unknown":
		return strings.ToLower(strings.TrimSpace(kind))
	case "plugin":
		return "file"
	default:
		return fallback
	}
}

func summarizeAttachments(attachments []Attachment) []map[string]any {
	out := make([]map[string]any, 0, len(attachments))
	for i, att := range attachments {
		row := summarizeAttachment(att, i)
		if len(row) > 0 {
			out = append(out, row)
		}
	}
	return out
}

func summarizeAttachment(att Attachment, index int) map[string]any {
	path := cleanAttachmentPath(att.Path)
	name := strings.TrimSpace(att.Name)
	if name == "" && path != "" {
		name = filepath.Base(path)
	}
	if path == "" && name == "" {
		return nil
	}
	kind := resolveAttachmentKind(firstNonEmpty(att.Kind, path, name))
	row := map[string]any{
		"id":     firstNonEmpty(strings.TrimSpace(att.ID), fmt.Sprintf("att_%d", index+1)),
		"name":   name,
		"path":   path,
		"kind":   kind,
		"exists": att.Exists,
	}
	if mime := strings.TrimSpace(att.MIME); mime != "" {
		row["mime"] = mime
	}
	if att.SizeBytes > 0 {
		row["size_bytes"] = att.SizeBytes
	}
	if path != "" {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			row["exists"] = true
			row["size_bytes"] = st.Size()
		} else if _, ok := row["exists"]; !ok {
			row["exists"] = false
		}
	}
	return row
}

func cleanAttachmentPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = filepath.FromSlash(path)
	return filepath.Clean(path)
}

func resolveAttachmentKind(raw string) string {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(raw)))
	switch ext {
	case ".wav", ".mp3", ".flac", ".ogg", ".oga", ".aif", ".aiff", ".m4a", ".wma":
		return "audio"
	case ".mid", ".midi":
		return "midi"
	case ".vst3", ".clap":
		return "plugin"
	case ".png", ".jpg", ".jpeg", ".webp":
		return "image"
	case ".txt", ".md", ".markdown", ".json", ".csv", ".tsv", ".log", ".rtf":
		return "text"
	case ".pdf", ".doc", ".docx":
		return "document"
	case ".mp4", ".mov", ".mkv", ".avi", ".webm", ".ogv":
		return "video"
	}
	kind := strings.ToLower(strings.TrimSpace(raw))
	switch kind {
	case "audio", "midi", "plugin", "image", "text", "document", "video", "unknown":
		return kind
	default:
		return "unknown"
	}
}

func isEmptyContextValue(ctx map[string]any, key string) bool {
	if ctx == nil {
		return true
	}
	value, ok := ctx[key]
	if !ok {
		return true
	}
	switch x := value.(type) {
	case []any:
		return len(x) == 0
	case []string:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	case map[string]string:
		return len(x) == 0
	}
	s := strings.TrimSpace(fmt.Sprint(value))
	return s == "" || s == "<nil>"
}

func projectPathFromChatContext(ctx map[string]any) string {
	if len(ctx) == 0 {
		return ""
	}
	for _, key := range []string{"project_path", "current_project_path"} {
		if value := cleanContextString(ctx[key]); value != "" {
			return value
		}
	}
	if nested, ok := ctx["project_history"].(map[string]any); ok {
		for _, key := range []string{"project_path", "current_project_path"} {
			if value := cleanContextString(nested[key]); value != "" {
				return value
			}
		}
	}
	return ""
}

func (s *Server) contextWithCurrentProjectWorkspace(ctx context.Context, in map[string]any) map[string]any {
	out := cloneContext(in)
	if out == nil {
		out = map[string]any{}
	}
	if s == nil || s.harness == nil {
		return out
	}
	projectPath, projectUUID := s.harness.CurrentProjectIdentity(ctx)
	if projectUUID == "" {
		return out
	}
	// SHELL-5：启动台阶段零工程范围——内核随窗在线时 boot 默认工程只有 uuid
	// 没有路径（unsaved）；用户尚未进入任何工程（340 会话事实未置位）的对话轮
	// 不注入工程字段（LLM 上下文不带工程范围）。进工程/新建后（会话事实置位，
	// 或身份带真实路径——Godot 直启链竞态窗口）恢复注入，旧链零回归。
	if projectPath == "" && !s.userEnteredProjectSnapshot() {
		return out
	}
	out["project_path"] = projectPath
	out["current_project_path"] = projectPath
	out["project_uuid"] = projectUUID
	out["project_id"] = projectUUID
	delete(out, "project_history")
	return out
}

func (s *Server) activateCurrentProjectWorkspace(ctx context.Context) {
	if s == nil || s.harness == nil {
		return
	}
	s.schedulerExecutionMu.Lock()
	defer s.schedulerExecutionMu.Unlock()
	projectPath, projectUUID := s.harness.CurrentProjectIdentity(ctx)
	parentProjectUUID := s.harness.CurrentProjectParentUUID()
	if projectUUID == "" {
		return
	}
	// FIX-START-DRAFT-SIDE-EFFECT-1: activation is a read/identity step and must
	// not materialize a default draft; it only falls back to a draft that a
	// write path (history.ProjectNew) already materialized in this process.
	// FIX-START-STATE-RECOVERY-1 (user ruling, 2026-10-18 evening window): the
	// kernel-reported project UUID is not a recovery basis — activation never
	// scans the draft root for an older draft by UUID, and startup begins a new
	// session. Startup recovery has exactly one decision point,
	// history.StartupWorkspaceRecovery, which is disabled today; an explicit
	// "recent projects" entry plugs in there. Disabled also means activation
	// neither reads nor writes the persisted working state of previous runs.
	recoveredPath, recoveryReason := history.StartupWorkspaceRecovery(projectPath, projectUUID)
	if recoveredPath != "" && !sameWorkspacePath(recoveredPath, projectPath) {
		projectPath = recoveredPath
	}
	if projectPath == "" {
		projectPath = history.CurrentDraftProjectPath()
	}
	if projectPath == "" {
		// SHELL-5：SHELL-4 内核随窗在线后调度器 250ms tick 会反复到达这里
		//（uuid-only 身份+未物化 draft 的启动台阶段此前一tick即绑定、从未
		// 显露）；现在该态可能持续存在——同身份去重留痕，防 4Hz 刷爆滚动日志。
		pendingFingerprint := "\x00pending\x00" + projectUUID + "\x00" + recoveryReason
		s.mu.Lock()
		pendingSeen := s.launcherScopeGateSeen == pendingFingerprint
		s.launcherScopeGateSeen = pendingFingerprint
		s.mu.Unlock()
		if s.logger != nil && !pendingSeen {
			s.logger.Info("[workspace] activation pending uuid=%s reason=%s", projectUUID, recoveryReason)
		}
		return
	}
	// SHELL-5（用户裁定 2026-11-15：启动页阶段 agent 无工程上下文）：内核随窗
	// 在线（SHELL-4）使 agent 在启动台阶段就能解析出内核 boot 默认工程
	//（unsaved draft）。该身份不是用户进入的工程——user_entered_project
	//（340 会话事实，宿主 version.project_opened 播报，handleInvoke 置位）未
	// 置位且身份是进程 draft 时不激活 workspace：agent 位置=「启动页」，上下文
	// 零工程范围。真实进工程/新建（directive 经桥执行 → lifecycle 播报置位 →
	// 本函数再次到达）后绑定链不变（含 SHELL-4 ui/state 草稿回填依赖的激活
	// 路径）。非 draft 身份（Godot 直启链内核已载入真实工程的竞态窗口）不受
	// 此门影响——旧链零回归。
	if history.IsDraftProjectPath(projectPath) && !s.userEnteredProjectSnapshot() {
		gateFingerprint := projectPath + "\x00" + projectUUID
		s.mu.Lock()
		seen := s.launcherScopeGateSeen
		s.launcherScopeGateSeen = gateFingerprint
		s.mu.Unlock()
		if s.logger != nil && seen != gateFingerprint {
			s.logger.Info("[workspace] launcher scope kept (boot draft not activated) project=%q uuid=%s", projectPath, projectUUID)
		}
		return
	}
	if _, err := s.harness.ActivateProjectStore(projectPath, projectUUID); err != nil {
		if s.logger != nil {
			s.logger.Warn("[workspace] v2 project store activation failed project=%s uuid=%s error=%v", projectPath, projectUUID, err)
		}
		return
	}
	s.workspaceMu.Lock()
	defer s.workspaceMu.Unlock()
	boundSessionID := history.WorkingSessionID(projectPath)
	sameIdentity := s.activeWorkspaceUUID == projectUUID && sameWorkspacePath(s.activeWorkspacePath, projectPath)
	if sameIdentity && boundSessionID != "" && s.activeWorkspaceSessionID == boundSessionID {
		s.harness.SetProjectPathHint(projectPath, projectUUID)
		return
	}
	// B5：跨身份切换（不同 uuid 或不同路径）会整体替换内存会话态。切换前
	// 先对旧工作区的在飞链显式收尾（终局投递+落图+显式取消），禁止静默
	// 孤儿化；可应答驻留不收尾（F1 口径）。同工程重开（同身份绑新 draft）
	// 是既有的"丢弃未保存态"设计边界，不在本收尾范围。
	if s.activeWorkspaceUUID != "" && !sameIdentity {
		s.settleLiveChainsForWorkspaceSwitch(ctx, projectPath, projectUUID)
		// AUTHORITY-LOST-1: the explicit-mode latch is per-workspace. Crossing a
		// project identity boundary drops it so project A's full access cannot
		// leak into project B; B's persisted mode is authoritative again.
		// FIX-LW-CONFIG-PERSIST-1: the same per-workspace rule applies to an
		// explicit loudness watch config (held over the scheduler's snapshot
		// replay); project B's persisted config is authoritative on arrival.
		s.mu.Lock()
		previousExplicit := s.authorityModeExplicit
		s.authorityModeExplicit = false
		previousWatchExplicit := s.loudnessWatchConfigExplicit
		s.loudnessWatchConfigExplicit = false
		s.mu.Unlock()
		if previousExplicit && s.logger != nil {
			s.logger.Info("[authority] explicit latch dropped on identity switch from_uuid=%s to_uuid=%s", s.activeWorkspaceUUID, projectUUID)
		}
		if previousWatchExplicit && s.logger != nil {
			s.logger.Info("[workspace] explicit loudness watch config latch dropped on identity switch from_uuid=%s to_uuid=%s", s.activeWorkspaceUUID, projectUUID)
		}
	}
	// Reopening the same project binds a new draft from Saved HEAD. Do not copy
	// the previous unsaved in-memory runtime into that clean working session.
	if s.activeWorkspaceUUID != "" && !(sameIdentity && boundSessionID != "" && boundSessionID != s.activeWorkspaceSessionID) {
		_ = s.persistActiveProjectWorkspaceLocked()
	}
	if parentProjectUUID != "" && parentProjectUUID != projectUUID {
		sourcePath := ""
		if parentProjectUUID == s.activeWorkspaceUUID {
			sourcePath = s.activeWorkspacePath
		}
		if _, recoverErr := history.RecoverMissingProjectFork(sourcePath, parentProjectUUID, projectPath, projectUUID); recoverErr != nil && s.logger != nil {
			// B5 症状③降级：父工程不可达（原件已移走/在 artifacts 深处）是
			// 副本方案与人工整理的常态形态，不是恢复链路故障——Info 级跳过
			// 留痕即可；其余错误保持 WARN 外显。恢复语义本身不变。
			if strings.Contains(recoverErr.Error(), "not found") {
				s.logger.Info("[workspace] parent history recovery skipped parent=%s target=%s reason=%v", parentProjectUUID, projectUUID, recoverErr)
			} else {
				s.logger.Warn("[workspace] parent history recovery failed parent=%s target=%s error=%v", parentProjectUUID, projectUUID, recoverErr)
			}
		}
		if sourcePath == "" {
			sourcePath = history.ProjectPathForUUID(projectPath, parentProjectUUID)
		}
		if sourcePath != "" {
			if _, _, loadErr := projectworkspace.LoadAnalysisManifest(projectPath, projectUUID); os.IsNotExist(loadErr) {
				_, _ = projectworkspace.ForkDerived(sourcePath, parentProjectUUID, projectPath, projectUUID)
			}
		}
	}
	session, recovered, err := history.RecoverWorkingSession(projectPath, projectUUID)
	if err == nil && !recovered {
		session, err = history.EnsureWorkingSession(projectPath, projectUUID)
	}
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("[workspace] working session activation failed project=%s uuid=%s error=%v", projectPath, projectUUID, err)
		}
		return
	}
	state := projectAgentRuntimeState{}
	if data, err := history.ReadAgentRuntimeState(projectPath, projectUUID); err == nil {
		if decodeErr := json.Unmarshal(data, &state); decodeErr != nil && s.logger != nil {
			s.logger.Warn("[workspace] runtime state decode failed project=%s uuid=%s error=%v", projectPath, projectUUID, decodeErr)
		}
	} else if !os.IsNotExist(err) && s.logger != nil {
		s.logger.Warn("[workspace] runtime state load failed project=%s uuid=%s error=%v", projectPath, projectUUID, err)
	}
	// M3-AUTH-RESTORE-CARRY-1 (10-29 incident, card 223 restart-leg root
	// cause): a clean restart (no pending work) seeds this session from the
	// canonical workspace, whose runtime state can lag the previous session's
	// last persist — the user's authority selection silently reset to manual
	// after restart. Adopt the newest value the runtime state chain persisted
	// for THIS project identity (WriteAgentRuntimeState surfaces only; a
	// request body is never a seeding source — a bare mode string never
	// authorizes), so a restored full mode equals an explicit control switch.
	authoritySeeded := false
	if latest, ok := history.LatestPersistedAuthorityMode(projectPath, projectUUID); ok && latest != state.AuthorityMode {
		state.AuthorityMode = latest
		authoritySeeded = true
	}
	s.mu.Lock()
	s.restoreProjectAgentRuntimeStateLocked(state)
	s.activeWorkspacePath = projectPath
	s.activeWorkspaceUUID = projectUUID
	s.activeWorkspaceSessionID = session.SessionID
	s.mu.Unlock()
	if authoritySeeded {
		// The seeded workspace's own state file still lacks (or lags) the
		// adopted mode, and the continuation scheduler replays that file on
		// every tick — without this write-back the replay would revert the
		// restore within one tick. Persist through the normal path so disk and
		// memory agree from here on; a failure keeps the in-memory restore and
		// surfaces loudly (the next persist retries).
		if persistErr := s.persistActiveProjectWorkspaceLocked(); persistErr != nil {
			if s.logger != nil {
				s.logger.Warn("[authority] clean-restart seed persist failed project=%s uuid=%s mode=%s error=%v", projectPath, projectUUID, normalizeAuthorityModeOrDefault(state.AuthorityMode), persistErr)
			}
		} else if s.logger != nil {
			s.logger.Info("[authority] clean-restart seed adopted mode=%s project=%s uuid=%s", normalizeAuthorityModeOrDefault(state.AuthorityMode), projectPath, projectUUID)
		}
	}
	// FIX-START-DRAFT-SIDE-EFFECT-1: publish the activated workspace as the
	// read-side identity hint; autonomous history readers resolve to it instead
	// of materializing a fresh default draft.
	s.harness.SetProjectPathHint(projectPath, projectUUID)
	s.wakeContinuationScheduler()
	s.emitRestoredAuditionProjections()
	if s.logger != nil {
		s.logger.Info("[workspace] activated project=%q uuid=%s recovered=%t conversations=%d retired_legacy_b2=%d retired_legacy_b3=%d", projectPath, projectUUID, recovered, len(state.Conversations), len(state.PendingStaticBalancePlans), len(state.PendingPanLayoutPlans))
	}
}

func (s *Server) persistCurrentProjectWorkspace() {
	_ = s.persistCurrentProjectWorkspaceChecked()
}

func (s *Server) persistCurrentProjectWorkspaceChecked() error {
	if s == nil {
		return nil
	}
	s.workspaceMu.Lock()
	defer s.workspaceMu.Unlock()
	s.mu.Lock()
	projectPath, projectUUID, owner := s.activeWorkspacePath, s.activeWorkspaceUUID, s.schedulerOwner
	s.mu.Unlock()
	if strings.TrimSpace(projectPath) == "" || strings.TrimSpace(projectUUID) == "" {
		return s.persistActiveProjectWorkspaceLocked()
	}
	if strings.TrimSpace(owner) == "" {
		owner = "persist_" + strconv.FormatInt(int64(os.Getpid()), 10)
	}
	lease, err := history.AcquireAgentRuntimeStateLock(projectPath, projectUUID, owner, s.continuationLease)
	if err != nil {
		// The scheduler (or another process) owns the durable checkpoint. Its
		// completion write is authoritative; this request must not race it.
		if errors.Is(err, history.ErrAgentRuntimeStateLocked) {
			// A scheduler completion write can briefly own the project lease while
			// a closure settlement updates its loop. Retry the same authoritative
			// snapshot instead of silently dropping the terminal projection.
			for attempt := 0; attempt < 20; attempt++ {
				time.Sleep(25 * time.Millisecond)
				lease, err = history.AcquireAgentRuntimeStateLock(projectPath, projectUUID, owner, s.continuationLease)
				if err == nil {
					break
				}
				if !errors.Is(err, history.ErrAgentRuntimeStateLocked) {
					return err
				}
			}
			if err != nil {
				// Pretending this persist succeeded would silently drop the
				// caller's authoritative in-memory state (e.g. a capability
				// route): the scheduler's next disk reload would then wipe it
				// and fail the continuation closed as unrecoverable. Surface
				// the contention so callers can retry or fail loudly.
				return fmt.Errorf("agent runtime state lock still held after retry: %w", err)
			}
		}
		if err != nil {
			return err
		}
	}
	if err := s.persistActiveProjectWorkspaceLocked(); err != nil {
		_ = lease.Release()
		return err
	}
	return lease.Release()
}

func (s *Server) syncCurrentProjectWorkspace(ctx context.Context) {
	s.activateCurrentProjectWorkspace(ctx)
	s.persistCurrentProjectWorkspace()
}

func (s *Server) persistActiveProjectWorkspaceLocked() error {
	if s.activeWorkspaceUUID == "" || s.activeWorkspacePath == "" {
		return nil
	}
	s.mu.Lock()
	state := s.projectAgentRuntimeStateLocked()
	data, err := json.MarshalIndent(state, "", "  ")
	s.mu.Unlock()
	if err == nil {
		err = history.WriteAgentRuntimeState(s.activeWorkspacePath, s.activeWorkspaceUUID, data)
	}
	if err != nil && s.logger != nil {
		s.logger.Warn("[workspace] runtime state save failed project=%s uuid=%s error=%v", s.activeWorkspacePath, s.activeWorkspaceUUID, err)
	}
	return err
}

func (s *Server) projectAgentRuntimeStateLocked() projectAgentRuntimeState {
	state := projectAgentRuntimeState{
		SchemaVersion:         "vit_project_agent_runtime.v2",
		ProjectPath:           s.activeWorkspacePath,
		ProjectUUID:           s.activeWorkspaceUUID,
		SavedAt:               time.Now().UTC(),
		Conversations:         s.conversations,
		Pending:               s.pending,
		Interactions:          s.interactions,
		MixSessions:           s.mixSessions,
		GoalContinuations:     s.goalContinuations,
		DurableContinuations:  s.durableContinuations,
		CapabilityRoutes:      s.capabilityRoutes,
		ProcessorSelections:   s.processorSelections,
		MixWorkflowQueueNodes: s.mixWorkflowQueueNodes,
		ConversationGoals:     s.conversationGoals,
		ConversationMemory:    s.conversationMemory,
		PendingMixTicks:       s.pendingMixTicks,
		PendingTreatments:     s.pendingTreatments,
		FreeStateLoops:        s.freeStateLoops,
		EduJamSessions:        s.eduJamSessions,
		AuthorityMode:         normalizeAuthorityModeOrDefault(s.authorityMode),
	}
	if s.audioClosures != nil {
		state.AudioClosures = s.audioClosures.Snapshot()
	}
	if s.controllerOwners != nil {
		state.ControllerOwners = s.controllerOwners.Snapshot()
	}
	if s.pendingManager != nil {
		state.PendingCandidates = s.pendingManager.Snapshot()
	}
	if s.harness != nil {
		state.GoalRuntime = s.harness.RuntimeSnapshot()
		state.RenderProfileBindings = s.harness.RenderProfileBindingsSnapshot()
	}
	state.LoudnessWatchConfig = s.loudnessWatchConfigCopyLocked()
	return state
}

// loudnessWatchConfigCopyLocked returns a deep copy of the effective loudness
// watch config (nil when the watch was never configured).
func (s *Server) loudnessWatchConfigCopyLocked() *loudnesswatch.Config {
	if s.loudnessWatchConfig == nil {
		return nil
	}
	config := *s.loudnessWatchConfig
	if s.loudnessWatchConfig.Custom != nil {
		custom := *s.loudnessWatchConfig.Custom
		config.Custom = &custom
	}
	return &config
}

func (s *Server) restoreProjectAgentRuntimeStateLocked(state projectAgentRuntimeState) {
	// Collect migration audit rows before clearing legacy pointers from the
	// shared ConversationMemory map.
	retiredCandidates := retireLegacyCapabilityCandidates(state)
	// 598 CHAT-CONFIRM-CONTINUATION-1: the persisted map is the "before" side of
	// the [continuation.cancel] trace emitted after the normalize/reconcile/fold
	// passes below; those passes mutate normalized clones, never this map.
	persistedDurableContinuations := state.DurableContinuations
	// Render -> delivery-profile bindings restore fail-closed per entry
	// (unknown profile ids / conflicts dropped, counted, never executed).
	if s.harness != nil && len(state.RenderProfileBindings) > 0 {
		if dropped := s.harness.RestoreRenderProfileBindings(state.RenderProfileBindings); dropped > 0 && s.logger != nil {
			s.logger.Warn("[workspace] render profile bindings restore dropped %d invalid entries", dropped)
		}
	}
	// Loudness watch config restore re-validates fail-closed: a foreign
	// schema version, unknown enums, or an unresolvable profile source drops
	// the record and counts it, leaving the watch disabled (AGENTS.md §11;
	// dropped-counter mode mirrors the render profile bindings restore).
	// FIX-LW-CONFIG-PERSIST-1: an explicit in-process selection must survive
	// the durable-snapshot replay (AUTHORITY-LOST-1 sibling). The scheduler
	// replays this snapshot on every drive; a configure whose persist has not
	// landed yet would otherwise be reverted to the stale disk config here,
	// and the deferred persist would then write the revert back to disk. Keep
	// the in-memory config in that case; the project's other state still
	// restores from the snapshot.
	if s.loudnessWatchConfigExplicit {
		// Keep the in-memory config (not persisted yet); the next persist
		// writes it to disk.
	} else {
		s.loudnessWatchConfig = nil
		s.loudnessWatchRestoreDropped = 0
		if state.LoudnessWatchConfig != nil {
			if err := loudnesswatch.ValidateConfig(*state.LoudnessWatchConfig); err != nil {
				s.loudnessWatchRestoreDropped++
				if s.logger != nil {
					s.logger.Warn("[workspace] loudness watch config restore dropped invalid record: %v", err)
				}
			} else {
				config := *state.LoudnessWatchConfig
				if state.LoudnessWatchConfig.Custom != nil {
					custom := *state.LoudnessWatchConfig.Custom
					config.Custom = &custom
				}
				s.loudnessWatchConfig = &config
			}
		}
	}
	s.conversations = nonNilMap(state.Conversations)
	s.pending = retireLegacyCapabilityPendingPlans(nonNilMap(state.Pending))
	// FIX-GOV-INTERACTION-TTL-1: the wholesale snapshot replace used to drop
	// in-flight confirmation cards created after the snapshot's last persist
	// (run9 r2: the improvement_proposal card was parked during a chat whose
	// tail then crossed a workspace identity boundary; the approve 77ms later
	// hit the catch-all and was silently swallowed with a fabricated
	// goal_status=completed). Cards newer than the snapshot and absent from it
	// survive; a newer snapshot that still lacks a card is another owner's
	// decision and the card stays retired (the respond face answers with the
	// explicit receipt).
	s.interactions = retireLegacyCapabilityInteractions(preserveInFlightInteractions(s.interactions, state.Interactions, state.SavedAt))
	s.mixSessions = nonNilMap(state.MixSessions)
	legacyGoalContinuations := nonNilMap(state.GoalContinuations)
	s.goalContinuations = map[string]agentloop.Continuation{}
	s.durableContinuations = nonNilMap(state.DurableContinuations)
	s.capabilityRoutes = restoreCapabilityRoutes(state.CapabilityRoutes)
	s.processorSelections = nonNilMap(state.ProcessorSelections)
	if restored := restoreMixWorkflowQueueAnnotations(state.MixWorkflowQueueNodes); len(restored) > 0 || state.MixWorkflowQueueNodes != nil {
		// A persisted annotation overlay replaces the in-memory one; a record
		// carrying no overlay (pre-M1-2 projects, or a workspace whose state
		// was never persisted) leaves the in-memory annotations alive — the
		// write-back face owns them until a real persisted state exists
		// (M3-C4-AUTO-INTENT-1: per-turn activation must not wipe an
		// annotation written this session under an unpersisted workspace).
		s.mixWorkflowQueueNodes = restored
	}
	s.conversationGoals = nonNilMap(state.ConversationGoals)
	if s.durableContinuations == nil {
		s.durableContinuations = map[string]DurableContinuation{}
	}
	now := time.Now().UTC()
	normalizedContinuations := make(map[string]DurableContinuation, len(s.durableContinuations))
	for continuationID, item := range s.durableContinuations {
		id, normalized := normalizeRestoredDurableContinuation(continuationID, item, state, now)
		normalizedContinuations[id] = normalized
	}
	normalizedContinuations = reconcileDurableCapabilityRoutes(normalizedContinuations, s.capabilityRoutes)
	s.durableContinuations = reconcileRestoredContinuations(normalizedContinuations)
	// B5 恢复卫生：陈旧快照里的 runnable 续跑（进程早已死透）归一为终态，
	// 消灭旧会话 live 态投影（#8 家族）。新鲜/时间戳不明的保持可恢复。
	s.durableContinuations = foldStaleRestoredContinuations(s.durableContinuations, now, s.logger)
	// 598 CHAT-CONFIRM-CONTINUATION-1: name every waiting-for-confirmation
	// checkpoint these restore passes terminalized (596 could not attribute the
	// cancellation caller). Emitted after the folds because normalize/reconcile/
	// fold all rewrite their clones here; the line is deduped per continuation.
	s.logRestoredContinuationCancels(persistedDurableContinuations)
	// 598 CHAT-CONFIRM-CONTINUATION-1: only a continuation-identity match may
	// re-bind a pending plan. 596 forensics (582 run 2): the confirmation
	// checkpoint had been terminalized, so this loop selected the goal's older
	// pending=nil clarification checkpoint and the approved confirmation resumed
	// against it — "confirmation continuation is missing pending tool call", goal
	// failed, no recovery. The plan's own continuation is authoritative; when it
	// cannot be resumed the confirmation face answers confirmation_expired.
	latestByGoal := map[string]DurableContinuation{}
	for _, normalized := range s.durableContinuations {
		if normalized.GoalID == "" || normalized.Status == ContinuationCompleted || normalized.Status == ContinuationCancelled || normalized.Status == ContinuationFailed {
			continue
		}
		if continuationRecoveryValidationRequired(normalized) {
			continue
		}
		current, exists := latestByGoal[normalized.GoalID]
		if !exists || normalized.UpdatedAt.After(current.UpdatedAt) {
			latestByGoal[normalized.GoalID] = normalized
		}
	}
	for goalID, normalized := range latestByGoal {
		s.goalContinuations[goalID] = normalized.Continuation
	}
	for planID, plan := range s.pending {
		if plan.GoalContinuation == nil {
			continue
		}
		goalID := firstNonEmpty(plan.GoalContinuation.GoalID, firstStringFromMap(plan.Context, "goal_id"))
		normalized, exists := latestByGoal[goalID]
		if !exists {
			continue
		}
		if allowed, reason := pendingPlanRebindVerdict(&plan, normalized); !allowed {
			// Keep the plan's own continuation. The confirmation face owns the
			// recoverable answer (confirmation_expired) when the kept checkpoint
			// cannot be resumed; silently downgrading it here is the 596 defect.
			s.logPendingPlanRebindKept(planID, goalID, plan.GoalContinuation, normalized, reason)
			continue
		}
		continuation := normalized.Continuation
		plan.GoalContinuation = &continuation
		s.pending[planID] = plan
	}
	// Migrate the pre-C in-memory-shaped continuation snapshot into an
	// explicit durable record. The legacy map remains as a compatibility read
	// index, while all new scheduling decisions use durableContinuations.
	for goalID, cont := range legacyGoalContinuations {
		if strings.TrimSpace(goalID) == "" || strings.TrimSpace(cont.GoalID) == "" {
			continue
		}
		conversationID := ""
		for candidateConversation, candidateGoal := range s.conversationGoals {
			if candidateGoal == goalID {
				conversationID = candidateConversation
				break
			}
		}
		id := continuationIDForContinuation(cont)
		if isArmedInternalResumeContinuation(cont) {
			// A modern armed internal resume crosses the boundary as the
			// persisted compatibility index entry it is: the arm deliberately
			// writes no durable record (the first driven slice's
			// recordGoalResult creates it), so "no durable match" here does
			// not mean pre-C legacy. It keeps the slot. A hash-colliding
			// durable can only be this same resume's migration residue — the
			// unanswerable legacy shell an older restore fabricated over it —
			// which displaces by the same rule the arm uses instead of
			// shadowing the drive path (2026-08-30 S3h7 smoke: round 2
			// starved before its first model turn).
			s.goalContinuations[goalID] = cont
			if existing, exists := s.durableContinuations[id]; exists &&
				!continuationTerminalStatus(existing.Status) && !continuationOccupantDrivable(cont, &existing) {
				existing.Status = ContinuationCancelled
				existing.LeaseOwner = ""
				existing.LeaseExpiresAt = time.Time{}
				existing.UpdatedAt = now
				existing.PendingInteraction = mergeContext(cloneContext(existing.PendingInteraction), map[string]any{
					"status": "displaced_by_recalibration_arm",
				})
				s.durableContinuations[id] = cloneDurableContinuation(existing)
			}
			continue
		}
		if existing, exists := s.durableContinuations[id]; exists {
			if !continuationTerminalStatus(existing.Status) {
				s.goalContinuations[goalID] = existing.Continuation
			}
			continue
		}
		cont.ContinuationID = id
		s.goalContinuations[goalID] = cont
		s.durableContinuations[id] = DurableContinuation{
			SchemaVersion: continuationRuntimeSchema, ContinuationID: id,
			TaskID: cont.TaskID, GoalID: firstNonEmpty(cont.GoalID, goalID),
			ConversationID: conversationID, RunID: cont.RunID, CurrentSliceID: cont.SliceID,
			ProjectPath: state.ProjectPath, ProjectUUID: state.ProjectUUID,
			CurrentTurnID: cont.TurnID, OriginalIntent: cont.OriginalIntent,
			ProjectRevision: firstNonEmpty(firstStringFromMap(cont.ProjectHistory, "project_revision", "head", "baseline_commit"), firstStringFromMap(cont.ContextSnapshot, "project_revision")),
			ProjectHistory:  cloneContext(cont.ProjectHistory),
			Continuation:    cont, Status: ContinuationWaitingInteraction,
			PendingInteraction: map[string]any{"status": "legacy_waiting_continue", "reason": "legacy checkpoint has no authoritative stop reason"},
			CreatedAt:          now, UpdatedAt: now,
		}
	}
	s.conversationMemory = retireLegacyCapabilityExecutionMemory(nonNilMap(state.ConversationMemory))
	s.pendingMixTicks = nonNilMap(state.PendingMixTicks)
	s.pendingTreatments = nonNilMap(state.PendingTreatments)
	s.freeStateLoops = foldStaleRestoredFreeStateLoops(nonNilMap(state.FreeStateLoops), now, s.logger)
	// 乐局会话 restore：无记录（所有既有工程）→ 空覆盖层零行为变化；有记录逐
	// 会话 fail-closed 重校验（见 restoreEduJamSessionsLocked）。
	s.eduJamSessions = s.restoreEduJamSessionsLocked(state.EduJamSessions)
	// AUTHORITY-LOST-1: restoring the durable snapshot must not undo an
	// in-process explicit selection. A switch (or turn binding) that raced a
	// persist failure or a not-yet-activated workspace keeps its in-memory
	// mode here, and the next persist writes it to disk.
	restoredAuthority := normalizeAuthorityModeOrDefault(state.AuthorityMode)
	// AUTH-RESTORE-LOGSPAM-1: the scheduler reload path replays this snapshot
	// every tick (continuationSchedulerTick = 250ms), so an unconditional INFO
	// here flooded the log in steady state (M1-RETEST evidence: 500 identical
	// restore lines in 2 minutes). Surface the line only when the restore
	// outcome changed since the last surfaced one — first restore, a latch
	// branch flip, or a mode/disk value change — and stay silent on identical
	// repeats; logx writes every level to the log file, so a Debug demotion
	// would not stop the line growth. Latch semantics below are unchanged.
	restoreOutcome := authorityRestoreLogState{
		explicit: s.authorityModeExplicit,
		mode:     normalizeAuthorityModeOrDefault(s.authorityMode),
		disk:     restoredAuthority,
	}
	if !s.authorityModeExplicit {
		// The adopted branch rewrites the mode below; judge the outcome by
		// the post-restore effective mode so an unchanged disk replay is not
		// mistaken for a change caused by the previous restore itself.
		restoreOutcome.mode = restoredAuthority
	}
	restoreChanged := !s.authorityRestoreSeen || s.authorityRestoreLast != restoreOutcome
	if s.authorityModeExplicit {
		if restoreChanged && s.logger != nil {
			s.logger.Info("[authority] restore kept explicit mode=%s disk=%s", restoreOutcome.mode, restoreOutcome.disk)
		}
	} else {
		if restoreChanged && s.logger != nil {
			s.logger.Info("[authority] restore adopted disk mode=%s", restoredAuthority)
		}
		s.authorityMode = restoredAuthority
	}
	s.authorityRestoreSeen = true
	s.authorityRestoreLast = restoreOutcome
	if s.audioClosures == nil {
		s.audioClosures = audioclosure.NewMemoryStore()
	}
	if err := s.audioClosures.Restore(state.AudioClosures); err != nil {
		// A corrupt closure projection must fail closed. Keep the store empty;
		// the legacy free-state snapshot remains available for migration/audit.
		s.audioClosures = audioclosure.NewMemoryStore()
		if s.logger != nil {
			s.logger.Warn("[workspace] minimal audio closure restore rejected: %v", err)
		}
	}
	if s.controllerOwners == nil {
		s.controllerOwners = orchestrationcontroller.NewRegistry()
	}
	if err := s.controllerOwners.Restore(state.ControllerOwners); err != nil {
		s.controllerOwners = orchestrationcontroller.NewRegistry()
		if s.logger != nil {
			s.logger.Warn("[workspace] orchestration controller owner restore rejected: %v", err)
		}
	}
	if s.pendingManager == nil {
		s.pendingManager = pendingmanager.NewMemoryManager()
	}
	s.pendingManager.Restore(retiredCandidates)
	if s.harness != nil {
		s.harness.RestoreRuntime(state.GoalRuntime)
		s.foldStaleRestoredGoals(state.GoalRuntime.Goals, now)
		s.reconcileRestoredTaskSemanticProjectionsLocked()
	}
}

func nonNilMap[K comparable, V any](in map[K]V) map[K]V {
	if in == nil {
		return map[K]V{}
	}
	return in
}

func sameWorkspacePath(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func cleanContextString(value any) string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" || text == "<nil>" {
		return ""
	}
	return text
}

func parseModelEnvelope(raw string) modelEnvelope {
	var env modelEnvelope
	text := strings.TrimSpace(raw)
	if err := json.Unmarshal([]byte(text), &env); err == nil {
		return env
	}
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		_ = json.Unmarshal([]byte(text[start:end+1]), &env)
	}
	if strings.TrimSpace(env.Reply) == "" && len(env.Commands) == 0 {
		env.Reply = raw
	}
	return env
}

func revealLocalPath(path string) error {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" || clean == "." {
		return fmt.Errorf("path is empty")
	}
	info, err := os.Stat(clean)
	if err != nil {
		return err
	}
	switch goruntime.GOOS {
	case "windows":
		if info.IsDir() {
			return exec.Command("explorer.exe", clean).Start()
		}
		return exec.Command("explorer.exe", "/select,"+clean).Start()
	case "darwin":
		return exec.Command("open", "-R", clean).Start()
	default:
		target := clean
		if !info.IsDir() {
			target = filepath.Dir(clean)
		}
		return exec.Command("xdg-open", target).Start()
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		status = http.StatusInternalServerError
		data = []byte(`{"status":"error","error":"failed to encode JSON response"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func randomID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
