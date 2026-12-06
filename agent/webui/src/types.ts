export type AgentMode = "default" | "plan" | "goal";
export type AuthorityMode = "manual_confirmation" | "full_project_access";

export type MessageLifecycle = "transient" | "durable";

export type MessagePersistence = "none" | "local" | "project_history";

export type MessageKind =
  | "activity"
  | "user"
  | "assistant"
  | "proposal"
  | "execution_receipt"
  | "verification"
  | "warning"
  | "error"
  | "system";

export type JsonRecord = Record<string, unknown>;

export interface HealthResponse {
  status?: string;
  service?: string;
}

export interface RuntimeStatusResponse {
  status?: string;
  service?: string;
  pid?: number;
  checked_at?: string;
  kernel?: JsonRecord;
  shadow?: JsonRecord;
  goal?: JsonRecord;
  authority_mode?: AuthorityMode;
  checkout_blocked?: boolean;
  task_trajectory?: TaskRuntimeTrajectory;
  continuations?: RuntimeContinuation[];
  /** VITNOTE-NOTESTREAM-2：note 会话投影行（conversation_id/note_id/title/archived/
   * messages/project_path/project_uuid——侧边栏 note 流命名与回查数据源）。 */
  note_sessions?: JsonRecord[];
}

export interface RuntimeContinuation {
  continuation_id?: string;
  conversation_id?: string;
  goal_id?: string;
  run_id?: string;
  status?: string;
  pending_interaction?: JsonRecord;
}

export interface TaskRuntimeTrajectory {
  schema_version: "vit.task_runtime_trajectory.v1" | string;
  task?: JsonRecord;
  run?: JsonRecord;
  semantic?: JsonRecord;
  transitions?: JsonRecord[];
  continuation?: JsonRecord;
  capability_route?: JsonRecord;
}

export interface AgentEvent {
  seq: number;
  type: string;
  conversation_id?: string;
  goal_id?: string;
  run_id?: string;
  item_id?: string;
  item_type?: string;
  status?: string;
  title?: string;
  body?: string;
  payload?: JsonRecord;
  created_at?: string;
  lifecycle?: MessageLifecycle;
  persistence?: MessagePersistence;
  message_kind?: MessageKind;
  turn_id?: string;
  /** CONTRACT-1 C0 双写：轨迹归属权威（双读期 UI 优先读它，缺失回退 turn_id） */
  trajectory_turn_id?: string;
  /** CONTRACT-1 C0 双写：消息归属域（消费归 C2 消息协议，本字段暂只透传） */
  source_turn_id?: string;
  logical_message_id?: string;
  supersedes?: string[];
}

export interface AgentEventsResponse {
  status?: string;
  events?: AgentEvent[];
  next_seq?: number;
  error?: string;
}

export interface MultimodalRouteConfig {
  enabled?: boolean;
  provider?: string;
  baseUrl?: string;
  apiKey?: string;
  model?: string;
  priority?: number;
  fallback?: string;
}

export interface BrowserConfig {
  enabled?: boolean;
  mode?: string;
  profilePath?: string;
  rememberSession?: boolean;
}

export interface EngineConfig {
  baseUrl?: string;
  apiKey?: string;
  defaultModel?: string;
  multimodalRoutes?: Record<string, MultimodalRouteConfig>;
  browser?: BrowserConfig;
}

export interface AgentConfigResponse {
  status?: string;
  path?: string;
  config?: EngineConfig;
  hasApiKey?: boolean;
  routeApiKeys?: Record<string, boolean>;
  error?: string;
}

export interface ArtifactSummary {
  id: string;
  kind?: string;
  title?: string;
  source?: string;
  path?: string;
  url?: string;
  mime?: string;
  size_bytes?: number;
  status?: string;
  summary?: string;
  metadata?: JsonRecord;
  created_at?: string;
  conversation_id?: string;
  goal_id?: string;
  run_id?: string;
  project_path?: string;
  root_project_path?: string;
  active_worktree?: string;
  active_branch?: string;
  active_node_id?: string;
  history_scope_key?: string;
  media_scope_key?: string;
}

export interface Artifact extends ArtifactSummary {
  text?: string;
}

export interface AgentUIState {
  status?: string;
  project?: JsonRecord;
  transport?: JsonRecord;
  tracks?: JsonRecord[];
  selected_track?: JsonRecord | null;
  selected_plugin?: JsonRecord | null;
  plugin_rack?: JsonRecord | null;
  ui_context?: JsonRecord | null;
  goal?: JsonRecord | null;
  agent_plan?: JsonRecord | null;
  artifacts?: ArtifactSummary[];
  project_history?: JsonRecord | null;
  authority_mode?: AuthorityMode;
  checkout_blocked?: boolean;
  capabilities?: JsonRecord | null;
  macro_controls?: MacroControl[];
}

export interface MacroControlBinding {
  binding_id?: string;
  control?: string;
  track_id?: string;
  plugin_id?: string;
  param_id?: string;
  param_name?: string;
  source_min?: number;
  source_max?: number;
  target_min?: number;
  target_max?: number;
  enabled?: boolean;
  unit?: string;
}

export interface MacroControl {
  macro_id: string;
  id?: string;
  name?: string;
  track_id?: string;
  plugin_id?: string;
  role?: string;
  control?: string;
  control_type?: string;
  value?: number;
  min?: number;
  max?: number;
  unit?: string;
  bindings?: MacroControlBinding[];
  binding_count?: number;
  source?: string;
  status?: string;
  enabled?: boolean;
  updated_at?: string;
  updated_at_unix?: number;
}

/**
 * B2-C ACTIVE-AUDITION-CONTEXT-1：当前材料试听轨（MaterialAudition 起播/状态回执
 * 投影）。随工程窗 `/agent/chat` 放进 `context.active_audition`，供 agent 区分
 * 「DAW 选中轨」与「用户刚在听的试听轨」。stop/播尽后保留最后一条（is_playing:false），
 * 从未试听时不发该字段。
 */
export type ActiveAuditionContext = {
  session_id: string;
  ref: string;
  track_id: string;
  clip_id: string;
  source_kind: string;
  is_playing: boolean;
};

export interface ChatRequest {
  conversation_id: string;
  message: string;
  context?: JsonRecord;
  artifact_refs?: string[];
  authority_mode?: AuthorityMode;
}

export interface ChatResponse {
  status?: string;
  message?: string;
  conversation_id?: string;
  goal_id?: string;
  run_id?: string;
  reply?: string;
  agent_mode?: string;
  agent_plan?: JsonRecord;
  needs_confirmation?: boolean;
  plan_id?: string;
  preview?: string;
  proposal_presentation?: JsonRecord;
  presentation?: ObservePresentation;
  workflow?: string;
  workflow_data?: JsonRecord;
  mix_session?: JsonRecord;
  interaction_requests?: JsonRecord[];
  typed_events?: JsonRecord[];
  acoustic_package_status?: JsonRecord;
  acoustic_package_status_path?: string;
  commands?: JsonRecord[];
  executed_kernel_reply?: JsonRecord[];
  project_result_cards?: JsonRecord[];
  goal_status?: string;
  goal_summary?: string;
  current_step?: string;
  completed_steps?: number;
  stop_reason?: string;
  limit_type?: string;
  project_history?: JsonRecord;
  artifacts?: ArtifactSummary[];
  side_panel_request?: {
    view?: string;
    tab?: string;
    artifact_id?: string;
    macro_panel_id?: string;
  };
  error?: string;
  lifecycle?: MessageLifecycle;
  persistence?: MessagePersistence;
  message_kind?: MessageKind;
  turn_id?: string;
  logical_message_id?: string;
  supersedes?: string[];
}

export interface InteractionRespondRequest {
  interaction_id: string;
  decision?: string;
  action_id?: string;
  payload?: JsonRecord;
}

export interface AgentInvokeRequest {
  tool?: string;
  args?: JsonRecord;
  command?: JsonRecord;
  context?: JsonRecord;
  source?: string;
  confirmed?: boolean;
  run_id?: string;
  goal_id?: string;
  tool_call_id?: string;
}

export interface AgentInvokeResponse {
  status?: string;
  agent_action_id?: string;
  tool?: string;
  command_name?: string;
  risk_level?: string;
  requires_confirmation?: boolean;
  preview?: string;
  undo_label?: string;
  result?: JsonRecord;
  acoustic_package_status?: JsonRecord;
  acoustic_package_status_path?: string;
  project_history?: JsonRecord;
  error_code?: string;
  error?: string;
}

export interface MacroControlSetResponse extends AgentInvokeResponse {}

export interface ChatMessage {
  id: string;
  source_id?: string;
  role: "user" | "assistant" | "system";
  content: string;
  mode?: AgentMode | string;
  artifacts?: ArtifactSummary[];
  actions?: JsonRecord[];
  createdAt: number;
  status?: "pending" | "sent" | "error";
  lifecycle?: MessageLifecycle;
  persistence?: MessagePersistence;
  message_kind?: MessageKind;
  turn_id?: string;
  logical_message_id?: string;
  supersedes?: string[];
  presentation?: ObservePresentation;
}

// OPT-IMPL-2（2026-10-07）：观察问答回复的可选 presentation 块——真三层
// （摘要常显/证据条目折叠/追溯=条目 source+ref 引用）。设计锚
// docs/OBSERVE_OUTPUT_LAYERING_V1_DESIGN.md §4.1/§4.3；消费面 fail-open：
// 旧消息无块走 P1 谓词呈现，未知 detail_mode 按无块处理。
export interface ObserveEvidenceEntry {
  text: string;
  source?: string;
  ref?: string;
}

export interface ObservePresentation {
  summary: string;
  evidence_entries?: ObserveEvidenceEntry[];
  detail_mode?: string;
}

export interface ArtifactReadResponse {
  status?: string;
  artifact?: Artifact;
  error?: string;
}

export interface ArtifactListResponse {
  status?: string;
  artifacts?: ArtifactSummary[];
  root?: string;
  error?: string;
}

export interface ResourceIntakeResponse {
  status?: string;
  artifact?: ArtifactSummary;
  artifacts?: ArtifactSummary[];
  download_dirs?: string[];
  change_token?: string;
  changed?: boolean;
  count?: number;
  error?: string;
}
