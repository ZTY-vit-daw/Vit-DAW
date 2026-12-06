/*
 * UI-PROJECT-1（346）工程内 surface · live 服务实现（真实 agent 端点）。
 *
 * 消费既有端点（零 agent 改动；import-only 复用 lib/api.ts）：
 * - fetchUIState() → GET /agent/ui_state：project.project_path → 工程名；
 *   tracks 长度 → 上下文行（一行元信息最多两项）。
 * - sendChat() → POST /agent/chat：本 surface 独立会话（webui_project_* 前缀，
 *   同 345 launcher 模式，不触碰主对话/历史状态）。
 * - stopTurn() → POST /agent/stop_turn：回复中停止。
 *
 * 边界（卡面 fixture 例外 + 停止条件）：宏快照应用/撤销、A/B 渲染在 agent 侧
 * 无现成协议——live 模式不提供这三项（调用即抛错，由 surface 拦截不入口），
 * 不得伪造「已应用」；如需协议走停止条件交主管另开卡。
 */

import { apiPath, fetchUIState, sendChat, startTutorSim, stopTurn } from "../lib/api";
import { cardsToEntries, type LauncherDirective } from "../api/launcher";
import type { ActiveAuditionContext, AuthorityMode, ChatRequest, ChatResponse } from "../types";
import type { ScoreModel, TimeSignatureChange } from "../scoreworkbench/model";
import { scoreModelFromNotes } from "./midiScore";
import type {
  ProjectChatOutcome,
  ProjectContextView,
  MacroApplyOutcome,
  ProjectService,
  TutorMaterialLoadOutcome,
  TutorMaterialScoreNote,
  TutorMaterialScorePayload,
  TutorStartOutcome
} from "./projectData";
import { tutorAnswerKindFromWorkflowData, tutorBriefFromWorkflowData, tutorMaterialsFromWorkflowData } from "./projectData";

/**
 * SHELL-6：工程面消费的 chat 回执子集——types.ts ChatResponse 尚未声明
 * launcher_directive（345 域字段），此处局部扩展（域外零改动）。
 */
type ProjectChatResponse = ChatResponse & { launcher_directive?: LauncherDirective | null };

export function createProjectConversationID(now: number = Date.now()): string {
  return `webui_project_${now.toString(36)}`;
}

function lastPathPart(path: string): string {
  const normalized = path.replace(/\\/g, "/");
  const parts = normalized.split("/").filter(Boolean);
  return parts.length > 0 ? parts[parts.length - 1] : path;
}

function countTracks(uiState: { tracks?: unknown[] } | null | undefined): number {
  return Array.isArray(uiState?.tracks) ? uiState.tracks.length : 0;
}

export function projectContextFromUIState(uiState: Awaited<ReturnType<typeof fetchUIState>>): ProjectContextView | null {
  const project = uiState?.project;
  if (!project || typeof project !== "object") return null;
  const record = project as Record<string, unknown>;
  const path = typeof record.project_path === "string" ? record.project_path.trim() : "";
  if (!path) return null;
  // KERNEL-NEWPROJ-NAME-1：内核披露创建时工程名（/agent/ui/state project_name，
  // 经 shadow 镜像 get_project_state）时优先显式名——新建《X》名实相符；旧内核/
  // 未名草稿（键缺席/空）回退路径派生名（lastPathPart）＝既有行为零变化。
  const explicitName = typeof record.project_name === "string" ? record.project_name.trim() : "";
  const trackCount = countTracks(uiState);
  return {
    name: explicitName || lastPathPart(path),
    source: "agent",
    detail: trackCount > 0 ? `${trackCount} 条轨道` : undefined,
    path
  };
}

/** TUTOR-SIM-2（436）：导师开场回执 → 接缝结果；不可用/缺字段一律 unavailable。
 * TUTOR-SIM-4（438）：v1 回执带 workflow_data（brief/materials）；v0 回执没有
 * workflow_data 时输出对象**不含**这两个键（436 回执映射的严格相等面不变）。
 * TUTOR-INPUT-TYPE-1（444）：workflow_data 在场时投影 answerKind（缺省 number；
 * 无 workflow_data 的 v0 输出不含该键，436 严格键面不变）。 */
export function tutorStartOutcomeFromResponse(response: Awaited<ReturnType<typeof startTutorSim>>): TutorStartOutcome {
  if (response.status !== "ok") {
    return { status: "unavailable", reason: response.reason || response.error || response.status };
  }
  const conversationID = (response.conversation_id ?? "").trim();
  if (!conversationID) return { status: "unavailable", reason: "missing_conversation_id" };
  const workflowData = (response as Awaited<ReturnType<typeof startTutorSim>> & {
    workflow_data?: Record<string, unknown>;
  }).workflow_data;
  const outcome: TutorStartOutcome = {
    status: "ok",
    conversationID,
    reply: (response.reply ?? "").trim(),
    stepIndex: response.step_index ?? 0,
    stepTotal: response.step_total ?? 0,
    stepID: response.step_id ?? ""
  };
  if (workflowData !== undefined && workflowData !== null) {
    const materials = tutorMaterialsFromWorkflowData(workflowData);
    outcome.brief = tutorBriefFromWorkflowData(workflowData);
    outcome.answerKind = tutorAnswerKindFromWorkflowData(workflowData);
    if (materials !== null) outcome.materials = materials;
  }
  return outcome;
}

/* TUTOR-SIM-4（438）：材料装载回执面（与 lib/api requestJSON 同型；lib/api
 * 的 requestJSON 未导出，此处用同语义本地 helper，域名外零改动）。 */
interface TutorLoadMaterialResponse {
  status?: string;
  reason?: string;
  error?: string;
  failure_class?: string;
  already_loaded?: boolean;
  load?: {
    loaded?: boolean;
    track_id?: string;
    clip_id?: string;
    plugin_id?: string;
    instrument_attached?: boolean;
    instrument_error?: string;
  };
}

async function postTutorLoadMaterial(payload: {
  conversation_id: string;
  material_title: string;
}): Promise<TutorLoadMaterialResponse> {
  const response = await fetch(apiPath("/agent/tutor/load_material"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload)
  });
  const text = await response.text();
  let data: TutorLoadMaterialResponse = {};
  if (text) {
    try {
      data = JSON.parse(text) as TutorLoadMaterialResponse;
    } catch {
      throw new Error(text.trim().slice(0, 120) || response.statusText || "Agent 返回了非 JSON 响应");
    }
  }
  if (!response.ok) {
    const message = data && typeof data === "object" && data.error ? String(data.error) : response.statusText;
    throw new Error(message);
  }
  return data;
}

/** 装载回执 → 接缝结果：服务端 ok 即 track/clip 就位（音源 best-effort 如实带回）。 */
export function tutorMaterialLoadOutcomeFromResponse(response: TutorLoadMaterialResponse): TutorMaterialLoadOutcome {
  if (response.status !== "ok") {
    return { ok: false, reason: response.reason || response.error || response.failure_class || "load_failed" };
  }
  const load = response.load ?? {};
  return {
    ok: true,
    alreadyLoaded: response.already_loaded === true,
    trackID: load.track_id ?? "",
    clipID: load.clip_id ?? "",
    pluginID: load.plugin_id ?? "",
    instrumentAttached: load.instrument_attached === true,
    instrumentError: load.instrument_error
  };
}

/* SIM-LIVE-SCORE-LINK-1（443）：材料谱面音符回读（GET /agent/tutor/material_score）。
 * 错误复用 load_material 的 status/reason/error face；notes 为 beats 域音符序列
 * （服务端 tutorsim.ParseMidi 同语法面），映射成 ScoreModel 的语义归
 * midiScore.scoreModelFromNotes（与 441 装置解析同款守门）。
 * 486 SCORE-METER-MAP-1：可选 `time_signatures` 线格式字段（拍域，[{start_beat,
 * numerator, denominator}]，升序、首项 0）——487 TUTORSIM-TIMESIG-1 起服务端才
 * 会产出；旧版 agent 不带该字段 → 单拍号 4/4，与现状完全一致（缺省语义）。
 * 492 SCORE-PICKUP-WEB-1：可选 `pickup_beats` 线格式字段（JSON number，有限且
 * 不小于 0）——491 MATERIAL-PICKUP-GO-1 起服务端才产出；不带 → 0（旧版 agent
 * 的缺省语义，现状零变化）；带了但不合法 → fail-closed 报错写明原因。 */
interface TutorMaterialScoreWireTimeSignature {
  start_beat?: number;
  numerator?: number;
  denominator?: number;
}

interface TutorMaterialScoreResponse {
  status?: string;
  reason?: string;
  error?: string;
  title?: string;
  kind?: string;
  path?: string;
  summary?: {
    note_count?: number;
    duration_beats?: number;
    tempo_bpm?: number;
    division?: number;
  };
  notes?: TutorMaterialScoreNote[];
  time_signatures?: TutorMaterialScoreWireTimeSignature[];
  pickup_beats?: number;
}

/**
 * 486：material_score 回执载荷的拍号表扩展（可选 timeSignatures，单位=拍）。
 * 载荷类型本体 `TutorMaterialScorePayload` 是 projectData.ts 的 type alias
 * （本卡文件域外），故以交集类型在本文件携带扩展字段：映射函数返回扩展形
 * （可赋给既有接口），loader 侧以本类型读取。
 */
export type TutorMaterialScorePayloadMeters = TutorMaterialScorePayload & {
  timeSignatures?: TimeSignatureChange[];
  /** 492：弱起拍数（拍域；线格式缺省映射为 0=无弱起）。 */
  pickupBeats?: number;
};

/**
 * parseWireTimeSignatures：`time_signatures` 线格式 → 拍号表（fail-closed，
 * 卡面目标 2b）。字段缺省（undefined）= 旧版 agent → undefined（单拍号 4/4，
 * 现状零变化）；在场则必须：数组非空、每项 start_beat 为有限非负数、
 * numerator/denominator 为正整数、按 start_beat 严格升序、首项为 0——
 * 任一违反抛错并写明原因。分母非 4 的语义校验归 scoreModelFromNotes →
 * validateModel（bad_timesig，同样 fail-closed）。
 */
export function parseWireTimeSignatures(value: unknown): TimeSignatureChange[] | undefined {
  if (value === undefined) {
    return undefined;
  }
  if (!Array.isArray(value) || value.length === 0) {
    throw new Error(
      `material_score time_signatures 不合法：期望非空数组，得到 ${Array.isArray(value) ? "空数组" : "非数组"}（fail-closed）`
    );
  }
  const table: TimeSignatureChange[] = [];
  value.forEach((raw, index) => {
    const entry = (raw ?? {}) as TutorMaterialScoreWireTimeSignature;
    const startBeat = entry.start_beat;
    const numerator = entry.numerator;
    const denominator = entry.denominator;
    if (typeof startBeat !== "number" || !Number.isFinite(startBeat) || startBeat < 0) {
      throw new Error(`material_score time_signatures[${index}] start_beat 不合法：${String(startBeat)}（fail-closed）`);
    }
    if (typeof numerator !== "number" || !Number.isInteger(numerator) || numerator <= 0) {
      throw new Error(
        `material_score time_signatures[${index}] numerator 必须为正整数，得到 ${String(numerator)}（fail-closed）`
      );
    }
    if (typeof denominator !== "number" || !Number.isInteger(denominator) || denominator <= 0) {
      throw new Error(
        `material_score time_signatures[${index}] denominator 必须为正整数，得到 ${String(denominator)}（fail-closed）`
      );
    }
    if (index === 0 && startBeat !== 0) {
      throw new Error(`material_score time_signatures[0] 首项 start_beat 必须为 0，得到 ${String(startBeat)}（fail-closed）`);
    }
    if (index > 0 && startBeat <= table[index - 1].startBeat) {
      throw new Error(
        `material_score time_signatures[${index}] start_beat 必须严格升序（前项 ${table[index - 1].startBeat}，得到 ${startBeat}）（fail-closed）`
      );
    }
    table.push({ startBeat, numerator, denominator });
  });
  return table;
}

/**
 * parseWirePickupBeats：`pickup_beats` 线格式 → 弱起拍数（492 目标 1，fail-closed）。
 * 字段缺省（undefined）= 旧版 agent → 0（无弱起，现状零变化）；在场则必须是
 * 有限非负数（JSON number）——违反抛错并写明原因。网格对齐的语义校验归
 * scoreModelFromNotes → validateModel（grid_misaligned，同样 fail-closed）。
 */
export function parseWirePickupBeats(value: unknown): number {
  if (value === undefined) {
    return 0;
  }
  if (typeof value !== "number" || !Number.isFinite(value) || value < 0) {
    throw new Error(`material_score pickup_beats 不合法：${String(value)}（必须是有限非负数，fail-closed）`);
  }
  return value;
}

async function getTutorMaterialScoreResponse(conversationID: string, title: string): Promise<TutorMaterialScoreResponse> {
  const query = new URLSearchParams({ conversation_id: conversationID, title });
  const response = await fetch(apiPath(`/agent/tutor/material_score?${query.toString()}`), { method: "GET" });
  const text = await response.text();
  let data: TutorMaterialScoreResponse = {};
  if (text) {
    try {
      data = JSON.parse(text) as TutorMaterialScoreResponse;
    } catch {
      throw new Error(text.trim().slice(0, 120) || response.statusText || "Agent 返回了非 JSON 响应");
    }
  }
  if (!response.ok) {
    const message =
      data && typeof data === "object" && (data.error || data.reason)
        ? String(data.error || data.reason)
        : response.statusText;
    throw new Error(message);
  }
  return data;
}

/** 回读响应 → 接缝载荷。非 ok / 缺音符 / 空音符一律抛错（调用方降级为「无谱面
 * 数据」，绝不伪造空谱）。486：响应带 time_signatures 时解析为拍号表随载荷
 * 透传（格式不合法 fail-closed 抛错）；不带 → 与现状完全一致。492：响应带
 * pickup_beats 时解析为弱起拍数随载荷透传（不合法 fail-closed 抛错）；不带
 * → 0（缺省语义，现状零变化）。 */
export function tutorMaterialScoreFromResponse(
  conversationID: string,
  title: string,
  response: TutorMaterialScoreResponse
): TutorMaterialScorePayloadMeters {
  if (response.status !== "ok") {
    throw new Error(response.reason || response.error || "material_score_unavailable");
  }
  const notes = response.notes ?? [];
  if (notes.length === 0) {
    throw new Error("material_score_empty");
  }
  const timeSignatures = parseWireTimeSignatures(response.time_signatures);
  const pickupBeats = parseWirePickupBeats(response.pickup_beats);
  const summary = response.summary ?? {};
  const payload: TutorMaterialScorePayloadMeters = {
    conversationID,
    title: response.title ?? title,
    kind: response.kind ?? "midi_clip",
    path: response.path ?? "",
    summary: {
      note_count: summary.note_count ?? notes.length,
      duration_beats: summary.duration_beats ?? 0,
      tempo_bpm: summary.tempo_bpm ?? 0,
      division: summary.division ?? 0
    },
    notes
  };
  if (timeSignatures) {
    payload.timeSignatures = timeSignatures;
  }
  payload.pickupBeats = pickupBeats;
  return payload;
}

/**
 * D-PROJECT-AUTHORITY-TOGGLE-1：工程面 live 服务的权限档扩展面。
 *
 * ProjectService 接口（projectData.ts）不在本卡文件域内，故以子接口方式补上
 * sendMessage 第三参（可选；旧两参实现/替身仍可赋给本类型 = 旧接线零变化）。
 * authorityMode 只随 /agent/chat 请求体透传（ChatRequest.authority_mode）；授权
 * 仍只由 /agent/authority 授予，本接缝不新增权限语义。
 *
 * B2-C ACTIVE-AUDITION-CONTEXT-1：第四参 activeAudition 只补
 * `context.active_audition`（最近一次材料试听轨）；未试听时请求体与旧形状逐字一致。
 */
export interface ProjectAuthorityService extends ProjectService {
  sendMessage(
    text: string,
    conversationID?: string,
    authorityMode?: AuthorityMode,
    activeAudition?: ActiveAuditionContext | null
  ): Promise<ProjectChatOutcome>;
}

/**
 * B2-C ACTIVE-AUDITION-CONTEXT-1：把最近试听轨并入 /agent/chat 的 context。
 * - 只补 `context.active_audition`，**不覆盖**调用方已有的 context 键；
 * - activeAudition 缺席（从未试听）→ 原样返回 payload（旧请求体字节形状不变）。
 */
export function withActiveAuditionContext(
  payload: ChatRequest,
  activeAudition?: ActiveAuditionContext | null
): ChatRequest {
  if (!activeAudition) return payload;
  return {
    ...payload,
    context: { ...(payload.context ?? {}), active_audition: activeAudition }
  };
}

export function createProjectLiveService(): ProjectAuthorityService {
  const conversationID = createProjectConversationID();
  return {
    async fetchContext(): Promise<ProjectContextView> {
      const uiState = await fetchUIState();
      const view = projectContextFromUIState(uiState);
      if (!view) throw new Error("agent 尚未装载工程上下文");
      return view;
    },
    async sendMessage(
      text: string,
      tutorConversationID?: string,
      authorityMode?: AuthorityMode,
      activeAudition?: ActiveAuditionContext | null
    ): Promise<ProjectChatOutcome> {
      // TUTOR-SIM-2：导师会话命中时用服务端签发的 conversation_id 走 /agent/chat
      // tutor 分支；否则保持本 surface 的普通会话（既有行为不变）。
      const targetConversationID = tutorConversationID?.trim() || conversationID;
      // D-PROJECT-AUTHORITY-TOGGLE-1：工程窗当前权限档随请求体透传（服务端既有
      // ChatRequest.authority_mode；档位只能由 /agent/authority 授予/切换，本处
      // 只重述当前档位）。未指定时请求体形状与旧接线逐字一致。
      const payload: ChatRequest = { conversation_id: targetConversationID, message: text };
      if (authorityMode) {
        payload.authority_mode = authorityMode;
      }
      // B2-C ACTIVE-AUDITION-CONTEXT-1：最近试听轨进 context（只补键、不覆盖已有
      // context；未试听 → payload 原样，旧请求体不变）。
      const request = withActiveAuditionContext(payload, activeAudition);
      const response = (await sendChat(request)) as ProjectChatResponse;
      if (response.error) throw new Error(response.error);
      // SHELL-6：完整回执载荷——directive/cards/确认协议位原样透传（呈现与
      // 执行语义归 projectThreadItemsFromOutcome 单点映射）。
      return {
        text: (response.reply ?? "").trim() || "Vit 没有返回内容——换个说法再试一次。",
        directive: response.launcher_directive ?? null,
        cards: cardsToEntries(response.project_result_cards),
        needsConfirmation: Boolean(response.needs_confirmation),
        // TUTOR-SIM-3：workflow 标记 + workflow_data 原样上抛；进度卡只消费结构化字段。
        workflow: response.workflow ?? null,
        workflowData: response.workflow_data ?? null
      };
    },
    async startTutorSim(projectPath: string): Promise<TutorStartOutcome> {
      // 不可用（无 sidecar / LLM 配置缺失 / HTTP 或网络失败）只返回 unavailable：
      // 自动开场是增强行为，任何失败都不得打断普通工程面。
      try {
        const response = await startTutorSim({ project_path: projectPath });
        return tutorStartOutcomeFromResponse(response);
      } catch (error) {
        return {
          status: "unavailable",
          reason: error instanceof Error ? error.message : "tutor_start_failed"
        };
      }
    },
    async loadTutorMaterial(conversationID: string, title: string): Promise<TutorMaterialLoadOutcome> {
      // 失败只返回 ok:false + 原因：装载失败不打断导师循环，也不伪造已装载。
      try {
        const response = await postTutorLoadMaterial({ conversation_id: conversationID, material_title: title });
        return tutorMaterialLoadOutcomeFromResponse(response);
      } catch (error) {
        return { ok: false, reason: error instanceof Error ? error.message : "tutor_load_material_failed" };
      }
    },
    async fetchTutorMaterialScore(conversationID: string, title: string): Promise<TutorMaterialScorePayload> {
      // SIM-LIVE-SCORE-LINK-1（443）：失败直接抛错（transport 或 status）——
      // tutorScoreLoader 拦截降级为无谱面数据，不打断装载链，也不伪造音符。
      const response = await getTutorMaterialScoreResponse(conversationID, title);
      return tutorMaterialScoreFromResponse(conversationID, title, response);
    },
    async stopReply(): Promise<void> {
      await stopTurn({ conversation_id: conversationID, reason: "webui_project_surface_stop" });
    },
    async applyMacro(): Promise<MacroApplyOutcome> {
      throw new Error("宏快照应用暂无 agent 协议（未接入，不伪造已应用）");
    },
    async undoSnapshot(): Promise<void> {
      throw new Error("快照撤销暂无 agent 协议（未接入，不伪造撤销）");
    },
    async prepareAB(): Promise<{ bypassRef: string; processedRef: string }> {
      throw new Error("A/B 渲染暂无 agent 协议（未接入，不伪造就绪）");
    }
  };
}

/* ------------------------------------------------------------------ */
/* SIM-LIVE-SCORE-LINK-1（443）：tutorScoreLoader 接缝的 live 实现         */
/* ------------------------------------------------------------------ */

/** ProjectSurface tutorScoreLoader 接缝形态（441 定义 receipt，443 扩展
 * conversationID——会话状态在 surface 内部，App 容器无从得知，必须随回执带上）。 */
export type ProjectTutorScoreLoader = (
  title: string,
  receipt: { conversationID: string; trackID: string; clipID: string }
) => Promise<ScoreModel | null>;

/**
 * App.tsx project surface 容器注入的谱面数据 loader 工厂（App 侧传一个 live
 * service；ProjectSurface 内部另有自己的 service 实例，两者互不影响）。三态：
 * - 成功：回读 notes → scoreModelFromNotes（441 同语义转换）→ ScoreModel；
 * - 失败（网络/端点错误/空音符）：null（谱面入口不渲染，fail-honest）；
 * - 非 midi_clip：ProjectSurface 调用点守门不调 loader（端点侧亦有
 *   not_midi_clip 明确答案）。
 * receipt.conversationID 缺失=会话未就绪 → null（不发请求）。
 */
export function createTutorScoreLoader(service: ProjectService): ProjectTutorScoreLoader {
  return async (title, receipt) => {
    if (!receipt.conversationID) return null;
    try {
      const payload = await service.fetchTutorMaterialScore(receipt.conversationID, title);
      // 486：接口面（projectData.ts，域外）声明的返回类型是窄的
      // TutorMaterialScorePayload；live 映射实际返回带 timeSignatures 的扩展形
      // （TutorMaterialScorePayloadMeters），故按扩展类型读取。字段缺席=旧版
      // agent → undefined → 单拍号 4/4（现状零变化）；在场 → 透传给模型构造。
      // 492：pickupBeats 同缝透传（缺省 0=无弱起；模型构造只对正值落字段）。
      const meters = (payload as TutorMaterialScorePayloadMeters).timeSignatures;
      const pickup = (payload as TutorMaterialScorePayloadMeters).pickupBeats;
      return scoreModelFromNotes(
        payload.notes.map((note) => ({ pitch: note.pitch, startBeats: note.start, lengthBeats: note.length })),
        undefined,
        meters,
        pickup
      );
    } catch {
      return null;
    }
  };
}
