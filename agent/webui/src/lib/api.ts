import type {
  AgentConfigResponse,
  AgentEventsResponse,
  AgentInvokeRequest,
  AgentInvokeResponse,
  AgentUIState,
  AuthorityMode,
  Artifact,
  ArtifactListResponse,
  ArtifactReadResponse,
  ChatRequest,
  ChatResponse,
  EngineConfig,
  HealthResponse,
  InteractionRespondRequest,
  JsonRecord,
  MacroControl,
  MacroControlSetResponse,
  ResourceIntakeResponse,
  RuntimeStatusResponse
} from "../types";

const configuredBase = import.meta.env.VITE_AGENT_API_BASE?.replace(/\/$/, "") ?? "";

export function apiPath(path: string): string {
  return `${configuredBase}${path}`;
}

async function requestJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(apiPath(path), {
    ...init,
    headers: {
      ...(init?.body instanceof FormData ? {} : { "Content-Type": "application/json" }),
      ...init?.headers
    }
  });
  const text = await response.text();
  let data = {} as T;
  if (text) {
    try {
      data = JSON.parse(text) as T;
    } catch {
      const preview = text.trim().slice(0, 120);
      if (response.status === 404 && (path.startsWith("/agent/resource") || path.startsWith("/agent/downloads"))) {
        throw new Error("Agent 资料摄取接口未就绪，请重启 VitAgent 或从 Start Page 重新运行测试。");
      }
      throw new Error(preview || response.statusText || "Agent 返回了非 JSON 响应");
    }
  }
  if (!response.ok) {
    const error = data && typeof data === "object" && "error" in data ? String(data.error) : response.statusText;
    throw new Error(error);
  }
  return data;
}

export function fetchHealth(): Promise<HealthResponse> {
  return requestJSON<HealthResponse>("/health");
}

export function fetchRuntimeStatus(): Promise<RuntimeStatusResponse> {
  return requestJSON<RuntimeStatusResponse>("/agent/runtime/status");
}


export function setAuthorityMode(authorityMode: AuthorityMode): Promise<{ status?: string; authority_mode?: AuthorityMode; error?: string }> {
  return requestJSON("/agent/authority", { method: "POST", body: JSON.stringify({ authority_mode: authorityMode }) });
}

export function stopTurn(payload: { conversation_id: string; goal_id?: string; run_id?: string; turn_id?: string; reason?: string }): Promise<{ status?: string; goal_status?: string; checkpoint_ref?: string; error?: string }> {
  return requestJSON("/agent/turn/stop", { method: "POST", body: JSON.stringify(payload) });
}

export function fetchAgentEvents(conversationID: string, since = 0, limit = 120): Promise<AgentEventsResponse> {
  const query = new URLSearchParams({
    conversation_id: conversationID,
    since: String(Math.max(0, since)),
    limit: String(Math.max(1, limit))
  });
  return requestJSON<AgentEventsResponse>(`/agent/events?${query.toString()}`);
}

export function selectAudition(conversationID: string, sessionID: string, candidateID: string): Promise<{ status?: string; session?: JsonRecord; error?: string }> {
  return requestJSON("/agent/audition/select", { method: "POST", body: JSON.stringify({ conversation_id: conversationID, session_id: sessionID, candidate_id: candidateID }) });
}

export function stopAudition(conversationID: string, sessionID: string): Promise<{ status?: string; session?: JsonRecord; error?: string }> {
  return requestJSON("/agent/audition/stop", { method: "POST", body: JSON.stringify({ conversation_id: conversationID, session_id: sessionID }) });
}

export interface AuditionJudgmentPayload {
  conversation_id: string;
  turn_id: string;
  round_id: string;
  audition_session_id: string;
  project_revision: string;
  heard_difference: "yes" | "no" | "unsure";
  preference: "a" | "b" | "neither" | "equal" | "unsure";
  reason_tags?: string[];
  free_text?: string;
}

export function submitAuditionJudgment(payload: AuditionJudgmentPayload): Promise<{ status?: string; evidence?: JsonRecord; error?: string }> {
  return requestJSON("/agent/audition/judgment", { method: "POST", body: JSON.stringify(payload) });
}

export function inspectAuditionCandidate(conversationID: string, sessionID: string, candidateID: string): Promise<{ status?: string; receipt?: JsonRecord; error?: string }> {
  return requestJSON("/agent/audition/inspect_candidate", { method: "POST", body: JSON.stringify({ conversation_id: conversationID, audition_session_id: sessionID, candidate_id: candidateID }) });
}

export function applyAuditionCandidate(conversationID: string, sessionID: string, candidateID: string, judgmentEvidenceID: string): Promise<{ status?: string; receipt?: JsonRecord; error?: string }> {
  return requestJSON("/agent/audition/apply_candidate", { method: "POST", body: JSON.stringify({ conversation_id: conversationID, audition_session_id: sessionID, candidate_id: candidateID, judgment_evidence_id: judgmentEvidenceID }) });
}

export function fetchUIState(): Promise<AgentUIState> {
  return requestJSON<AgentUIState>("/agent/ui/state");
}

export function fetchAgentConfig(): Promise<AgentConfigResponse> {
  return requestJSON<AgentConfigResponse>("/agent/config");
}

export function saveAgentConfig(config: EngineConfig): Promise<AgentConfigResponse> {
  return requestJSON<AgentConfigResponse>("/agent/config", {
    method: "POST",
    body: JSON.stringify(config)
  });
}

export function sendChat(payload: ChatRequest): Promise<ChatResponse> {
  return requestJSON<ChatResponse>("/agent/chat", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

/* ------------------------------------------------------------------ */
/* TUTOR-SIM-2（池序 436）：导师实验自动开场端点                        */
/* ------------------------------------------------------------------ */

/** 两个字段均可选：空 project_path 时服务端回落到当前工程；空 conversation_id 时服务端生成。 */
export interface TutorSimStartPayload {
  project_path?: string;
  conversation_id?: string;
}

/** POST /agent/tutor/start 回执（status=ok|unavailable|error）。 */
export interface TutorSimStartResponse {
  status?: string;
  reason?: string;
  error?: string;
  failure_class?: string;
  conversation_id?: string;
  experiment_id?: string;
  schema_version?: string;
  project_path?: string;
  sidecar_path?: string;
  step_index?: number;
  step_total?: number;
  step_id?: string;
  reply?: string;
}

/**
 * 启动导师实验开场。不可用（工程无 sidecar / LLM 配置缺失）由回执 status 表达；
 * 网络/HTTP 失败仍以异常抛出，由 projectService 的接缝统一降级为 unavailable，
 * 不把异常抛进 UI。
 */
export function startTutorSim(payload: TutorSimStartPayload = {}): Promise<TutorSimStartResponse> {
  return requestJSON<TutorSimStartResponse>("/agent/tutor/start", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function respondInteraction(payload: InteractionRespondRequest): Promise<ChatResponse> {
  return requestJSON<ChatResponse>("/agent/interaction/respond", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function confirmPlan(payload: { plan_id: string; decision: string }): Promise<ChatResponse> {
  return requestJSON<ChatResponse>("/agent/confirm", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function invokeAgent(payload: AgentInvokeRequest): Promise<AgentInvokeResponse> {
  return requestJSON<AgentInvokeResponse>("/agent/invoke", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function setMacroControlValue(payload: {
  macro_id: string;
  value: number;
  macro?: MacroControl;
  commit?: boolean;
  source?: string;
}): Promise<MacroControlSetResponse> {
  return invokeAgent({
    tool: "control_set_macro_values",
    args: {
      macro_id: payload.macro_id,
      value: payload.value,
      macro: payload.macro,
      commit: payload.commit ?? true,
      source: payload.source ?? "ask_vit_webui"
    },
    source: payload.source ?? "ask_vit_webui",
    confirmed: true
  }) as Promise<MacroControlSetResponse>;
}

export function renameMacroControl(payload: {
  macro_id: string;
  name: string;
  macro?: MacroControl;
  source?: string;
}): Promise<AgentInvokeResponse> {
  return invokeAgent({
    tool: "control_rename_macro",
    args: {
      macro_id: payload.macro_id,
      name: payload.name,
      macro: payload.macro,
      source: payload.source ?? "ask_vit_webui"
    },
    source: payload.source ?? "ask_vit_webui",
    confirmed: true
  });
}

export function uploadArtifacts(
  files: FileList | File[],
  metadata: {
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
	track_id?: string;
    plugin_id?: string;
    plugin_name?: string;
  } = {}
): Promise<ArtifactListResponse> {
  const form = new FormData();
  Array.from(files).forEach((file) => form.append("file", file));
  Object.entries(metadata).forEach(([key, value]) => {
    if (value) {
      form.append(key, value);
    }
  });
  return requestJSON<ArtifactListResponse>("/agent/artifacts/upload", {
    method: "POST",
    body: form
  });
}

export function listArtifacts(options: {
  limit?: number;
  includeInternal?: boolean;
  kind?: string;
  source?: string;
} = {}): Promise<ArtifactListResponse> {
  const query = new URLSearchParams();
  query.set("limit", String(options.limit ?? 80));
  if (options.includeInternal) {
    query.set("include_internal", "true");
  }
  if (options.kind) {
    query.set("kind", options.kind);
  }
  if (options.source) {
    query.set("source", options.source);
  }
  return requestJSON<ArtifactListResponse>(`/agent/artifacts?${query.toString()}`);
}

export function readArtifact(id: string): Promise<ArtifactReadResponse> {
  return requestJSON<ArtifactReadResponse>(`/agent/artifact?id=${encodeURIComponent(id)}`);
}

export function renameArtifact(id: string, title: string): Promise<ArtifactReadResponse> {
  return requestJSON<ArtifactReadResponse>(`/agent/artifact?id=${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ title })
  });
}

export function deleteArtifact(id: string): Promise<ArtifactReadResponse> {
  return requestJSON<ArtifactReadResponse>(`/agent/artifact?id=${encodeURIComponent(id)}`, {
    method: "DELETE"
  });
}

export function revealArtifact(id: string): Promise<{ status?: string; path?: string; error?: string }> {
  return requestJSON(`/agent/artifact/reveal?id=${encodeURIComponent(id)}`, {
    method: "POST"
  });
}

export function artifactFileURL(id: string): string {
  return apiPath(`/agent/artifact/file?id=${encodeURIComponent(id)}`);
}

export function captureBrowserPage(payload: {
  url?: string;
  title?: string;
  text?: string;
  selection_text?: string;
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
}): Promise<{ status?: string; artifact?: Artifact; error?: string }> {
  return requestJSON("/agent/browser/capture", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function registerResourceURL(payload: {
  url: string;
  title?: string;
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
}): Promise<ResourceIntakeResponse> {
  return requestJSON("/agent/resource/url", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function scanDownloads(payload: {
  since_minutes?: number;
  limit?: number;
  change_token?: string;
  only_if_changed?: boolean;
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
}): Promise<ResourceIntakeResponse> {
  return requestJSON("/agent/downloads/scan", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function watchDownloads(payload: {
  change_token?: string;
  timeout_ms?: number;
  poll_ms?: number;
  download_dirs?: string[];
}): Promise<ResourceIntakeResponse> {
  return requestJSON("/agent/downloads/watch", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

/* ------------------------------------------------------------------
 * 518 LESSON-AUDITION-WIDGET-1：材料试听三端点（/agent/lesson/audition/*，
 * 线形状=internal/chat/material_audition.go：请求 {session_id, audio_file_path,
 * material_id?, start_seconds?, duration_seconds?}；回执=内核透传
 * {status, command, session?} 或 {status:"error", code, message}）。
 *
 * 修复注（520 LESSON-PANEL-1 执行腿，2026-11-25）：518 前端合入时本文件未带
 * 本段——audioPlayer/lessonMaterialAudition.ts:2-7 与 MaterialAudition.tsx:15
 * 引用七个不存在的导出（上游缺口；main 43b5c8d4 上 tsc 直接红，锚点
 * `git grep -l playMaterialAudition` 仅命中引用侧）。由 520 按 Go 线形状
 * additive 补齐；候主管追认或另卡收编。
 *
 * 语义收编（523 MAT-AUD-GALLERY-FIX-1 扩域授权，2026-11-25 主管裁定）：520
 * 补齐漏带 518 原件的错误体透传语义——三端点走 requestJSON 时 4xx/5xx 一律
 * throw 丢弃 body 内 510 原因码（e2e material-audition-journey 点 5 实证：
 * mock 409 candidate_audio_unreadable 被 catch 成 material_audition_unreachable）。
 * 照 518 worktree 对照件恢复：本族三端点改走专用 materialAuditionRequest——
 * 4xx/5xx 不吞 body，回执 JSON（含 reason/code）原样交调用方 fail-honest 直显；
 * 网络层异常/非 JSON body 仍抛错（调用方按不可达显形）。全局 requestJSON
 * 不动（其他调用方语义零变化），仅材料试听族走新 helper。
 * ------------------------------------------------------------------ */

export type MaterialAuditionPlayArgs = {
  session_id: string;
  audio_file_path: string;
  material_id?: string;
  start_seconds?: number;
  duration_seconds?: number;
};

/** playback_range 区间披露（510 面的四值+clipped+时长；fail-honest 直显面）。 */
export type MaterialAuditionPlaybackRange = {
  requested_start_seconds?: number;
  requested_duration_seconds?: number;
  effective_start_seconds?: number;
  effective_duration_seconds?: number;
  clipped?: boolean;
  file_duration_seconds?: number;
};

/** 内核回执 session 透传（形状属 510 内核面；已知披露位显式、余者索引透传）。 */
export type MaterialAuditionSession = {
  status?: string;
  /** 608 S4：服务端按 ref 解析出的材料 ref（起播回执原样回显）。 */
  ref?: string;
  /** 材料源种类（midi/audio；服务端来源解析回执）。 */
  source_kind?: string;
  /** 本次试听的 DAW 材料轨 id（B2-C active audition 上下文的定位真值）。 */
  track_id?: string;
  /** 本次试听的 DAW 片段 id（同上下文；播尽/重播复用不变）。 */
  clip_id?: string;
  /** plane 真值对象（audio_is_playing；510 Audition Preview Plane 披露位）。 */
  audition_preview_plane?: { audio_is_playing?: boolean; [key: string]: unknown };
  playback_range?: MaterialAuditionPlaybackRange;
  interrupted_session_id?: string;
  [key: string]: unknown;
};

export type MaterialAuditionReply = {
  status?: string;
  command?: string;
  session?: MaterialAuditionSession;
  code?: string;
  message?: string;
};

/**
 * 材料试听三端点共用请求：HTTP 4xx/5xx 不走 requestJSON 的 throw 通道——
 * 510 原因码（material_range_out_of_bounds / candidate_audio_unreadable / …）
 * 在回执 body 里，必须原样带回给调用方直显（fail-honest，不翻译不吞）。
 * 网络层异常（fetch reject / 非 JSON body）仍抛错，由调用方按不可达显形。
 */
async function materialAuditionRequest(path: string, payload: JsonRecord): Promise<MaterialAuditionReply> {
  const response = await fetch(apiPath(path), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload)
  });
  const text = await response.text();
  if (!text) {
    return {
      status: response.ok ? "ok" : "error",
      code: response.ok ? undefined : "agent_empty_reply",
      message: response.ok ? undefined : `Agent 返回空回执（HTTP ${response.status}）`
    };
  }
  try {
    return JSON.parse(text) as MaterialAuditionReply;
  } catch {
    const preview = text.trim().slice(0, 120);
    throw new Error(preview || response.statusText || "Agent 返回了非 JSON 响应");
  }
}

export function playMaterialAudition(args: MaterialAuditionPlayArgs): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/play_material", { ...args });
}

export function stopMaterialAudition(sessionID: string): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/stop_material", { session_id: sessionID });
}

export function statusMaterialAudition(sessionID: string): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/status_material", { session_id: sessionID });
}

/* ------------------------------------------------------------------
 * 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听切 DAW runtime。
 *
 * 线形状=internal/chat/lesson_audition_course.go：
 *   请求 {session_id, ref, material_id?, start_seconds?, duration_seconds?, context?}
 *   回执沿用 518 线形状 {status, command, session}（三态/区间披露/失败直显语义不变），
 *   session.audition_preview_plane.audition_node_mode="daw_track" 披露「DAW 轨出 MIDI/
 *   音频」而非 510 preview 文件面；旧 *_material 端点保留 legacy（成曲两版 s19 对照，
 *   S4b 再切同轨 A/B），课程材料试听不再调它。
 * ------------------------------------------------------------------ */

/** 课程材料试听 play_ref 请求（源按 ref 服务端解析：MIDI 优先，音频兜底）。 */
export type CourseAuditionPlayArgs = {
  session_id: string;
  ref: string;
  material_id?: string;
  /** payload 592 已把 bars 折成秒；缺席=整条（导入后按 clip 长度定尾）。 */
  start_seconds?: number;
  duration_seconds?: number;
  /** teach|practice|reference|versions（回执披露用，语义由服务端保留）。 */
  context?: string;
  /**
   * FIX-AUDITION-CLICK-PER-AUDITION-1：本次试听的 effective 节拍器真值（装配层
   * 算好的 per-audition 值，前端只读原样携带）。缺席=老请求 → 服务端回退本次步
   * 已知 click；两者都未知=不下发 set_click（不猜）。
   */
  click?: boolean;
};

export type CourseAuditionQueryArgs = {
  session_id: string;
  ref?: string;
};

export function playCourseAudition(args: CourseAuditionPlayArgs): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/play_ref", { ...args });
}

export function stopCourseAudition(args: CourseAuditionQueryArgs): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/stop_ref", { ...args });
}

export function statusCourseAudition(args: CourseAuditionQueryArgs): Promise<MaterialAuditionReply> {
  return materialAuditionRequest("/agent/lesson/audition/status_ref", { ...args });
}

/* ------------------------------------------------------------------
 * LESSON-DOC-LOAD-1：乐局文档三端点（/agent/lesson/document/{status,load,create}）。
 * 线形状=internal/lessondoc（status：未绑定 bound=false 是正常态；load/create：
 * 校验失败返回 {ok:false, error:{code,message,problems?}}）。
 *
 * 错误体透传：复用 materialAuditionRequest 同款纪律——HTTP 非 2xx 的回执 JSON
 * 原样交调用方 fail-honest 直显（code+message 不吞；全局 requestJSON 语义不动）。
 * ------------------------------------------------------------------ */

/** 乐局文档错误体（code 闭集见 internal/lessondoc/errors.go）。 */
export type LessonDocumentError = {
  code?: string;
  message?: string;
  problems?: string[];
};

/** GET /agent/lesson/document/status 回执。 */
export type LessonDocumentStatusResponse = {
  ok?: boolean;
  bound?: boolean;
  lesson_id?: string;
  hash_match?: boolean;
  document_sha256?: string;
  schema_version?: string;
  document_path?: string;
  document_id?: string;
  source?: string;
  bound_at?: string;
  /** 609-F：绑定来源种类（design=设计源主产物；document=旧格式；旧绑定=legacy）。 */
  source_kind?: "design" | "document" | "legacy";
  /** 609-F：设计源绑定字节 sha256（design 绑定在卷）。 */
  design_sha256?: string;
  /** 609-F（修订口径）：旧格式绑定 advisory——不挡 gate，仅建议显式重绑设计源。 */
  legacy_binding_needs_rebind?: boolean;
  /** 609-F：advisory 文案（旧格式，建议重绑设计源；面板可用）。 */
  legacy_binding_advisory?: string;
  problem?: string;
  problem_message?: string;
  error?: LessonDocumentError;
};

/** POST /agent/lesson/document/{load,create} 摘要回执。 */
export type LessonDocumentReceipt = {
  ok?: boolean;
  lesson_id?: string;
  document_id?: string;
  document_path?: string;
  document_sha256?: string;
  schema_version?: string;
  source?: string;
  bound_at?: string;
  project_path?: string;
  project_uuid?: string;
  steps?: number;
  teach_blocks?: number;
  teach_points?: number;
  question_refs?: number;
  bank_questions?: number;
  material_files?: number;
  created?: boolean;
  /** 609-F：本次绑定来源种类（design=设计源主产物；document=旧格式）。 */
  source_kind?: "design" | "document" | "legacy";
  /** 609-F：设计源绑定字节 sha256（design 来源在卷）。 */
  design_sha256?: string;
  /** 609-F：本次加载/新建用的是旧格式文档（可加载可用，但面板 gate 需重绑设计源）。 */
  legacy?: boolean;
  /** 609-F：显式重绑（design 覆盖旧 document 绑定）时披露写前旧值（回执留痕）。 */
  rebound_from_legacy?: boolean;
  previous_source_kind?: string;
  previous_document_sha256?: string;
  error?: LessonDocumentError;
};

async function lessonDocumentRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(apiPath(path), {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers
    }
  });
  const text = await response.text();
  if (!text) {
    throw new Error(`Agent 返回空回执（HTTP ${response.status}）`);
  }
  try {
    return JSON.parse(text) as T;
  } catch {
    const preview = text.trim().slice(0, 120);
    throw new Error(preview || response.statusText || "Agent 返回了非 JSON 响应");
  }
}

/** 读工程乐局绑定态（未绑定=bound=false，不报错）。 */
export function fetchLessonDocumentStatus(
  projectPath: string,
  projectUUID: string
): Promise<LessonDocumentStatusResponse> {
  const query = new URLSearchParams({ project_path: projectPath, project_uuid: projectUUID });
  return lessonDocumentRequest<LessonDocumentStatusResponse>(
    `/agent/lesson/document/status?${query.toString()}`
  );
}

/** 校验文档并把工程绑定为乐局（校验失败=零写入，错误体原样返回）。 */
export function loadLessonDocument(payload: {
  project_path: string;
  project_uuid: string;
  document_path: string;
}): Promise<LessonDocumentReceipt> {
  return lessonDocumentRequest<LessonDocumentReceipt>("/agent/lesson/document/load", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

/** 校验文档 → 建工程（内核 new_project/save_as_project 缝）→ 绑定。 */
export function createLessonDocument(payload: {
  document_path: string;
  project_path?: string;
  project_name?: string;
}): Promise<LessonDocumentReceipt> {
  return lessonDocumentRequest<LessonDocumentReceipt>("/agent/lesson/document/create", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}
