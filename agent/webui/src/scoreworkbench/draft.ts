// SCORE-DRAFT-UI-1 (451)+SCORE-DRAFT-PROMOTE-1 (452)：谱面工作台草稿侧栏的
// invoke 封装。
// 链路：webui → /agent/invoke（invokeAgent）→ harness score_draft_bridge.go（450
// 四命令 list/save/load/delete_score_draft）→ scoredrafts 存储（449，agent V2 store
// `.vit_agent/<uuid>/score_drafts/`）。草稿存储全程不触内核工程（契约 §3.6）。
// 452 增量：promote_score_draft（score_draft_promote.go 装配）——显式转正唯一
// 写轨路径。
// 红线（裁定 T9）：本文件无任何自动写轨路径；转正必须显式（面板确认对话框+
// 单次 confirmed 提交），绝无默认目标轨/自动落位。
//
// 载荷形状：save 载荷=工作台本地缓冲音符行（KernelNote {pitch,startBeats,
// lengthBeats} → {pitch,start_beats,length_beats}，力度缺省由 450 桥按 100 编码；
// v1 工作台无力度面，载入时对非默认力度如实披露）。container_length_beats/
// tempo_bpm/time_signature 全部显式入参，绝不从音符推导（契约 §3.4）。
// 网格守卫：载入音符行必须落在 16 分网格（与 kernel.ts reload 同款 fail-honest），
// 不静默取整。

import { invokeAgent } from "../lib/api";
import type { AgentInvokeResponse, JsonRecord } from "../types";
import type { KernelBridgeResult, InvokeFn } from "./kernel";
import { GRID_PER_BEAT, type KernelNote, type TimeSignature } from "./model";

// 草稿命令的 invoke 来源标记（与谱面工作台其余命令同源，便于 agent 侧审计）。
export const DRAFT_INVOKE_SOURCE = "ask_vit_webui_score";

// 450 桥的音符力度缺省（scoreDraftNotesFromArgs velocity default）。
export const DRAFT_DEFAULT_VELOCITY = 100;

// 草稿保存的来源披露（写入 manifest source_note，回执/列表可见）。
export const DRAFT_SOURCE_NOTE = "score_workbench_ui";

// 工作台无内核快照时的缺省 tempo（本地模式保存草稿用；快照在场时用快照值）。
export const DRAFT_FALLBACK_TEMPO = 120;

const GRID_EPSILON_TICKS = 1e-4 * GRID_PER_BEAT;

export type ScoreDraftUsage = {
  draftCount: number;
  totalBytes: number;
  countOver: boolean;
  bytesOver: boolean;
  detail: string;
};

// 一行草稿（450 scoreDraftRecordMap + list 附加 state/divergences 的驼峰化）。
export type ScoreDraftRow = {
  assetID: string;
  displayName: string;
  noteCount: number;
  containerLengthBeats: number;
  tempoBPM: number;
  timeSignature: TimeSignature;
  sizeBytes: number;
  updatedAt: string;
  // 449 reopen 三态：present / missing / integrity_mismatch（契约 §3.6，
  // 丢失/不一致原样披露，绝不静默删除或重建行）。
  state: string;
  divergences: string[];
  smfParseError: string;
  unknownFields: boolean;
  integrity: string;
  promotionBlocked: boolean;
  // 休止草稿（0 音符 + 显式容器长度合法，契约 §3.5）——侧栏显示标记。
  isRest: boolean;
};

export type ScoreDraftSaveRequest = {
  displayName: string;
  timeSignature: TimeSignature;
  tempoBPM: number;
  containerLengthBeats: number;
  // 工作台本地缓冲音符（无 id/力度——工作台形状）；空数组=合法休止草稿。
  notes: KernelNote[];
  // 留空=新建（449 生成一次性不可变 asset_id）；非空=原地编辑保身份（§3.1）。
  assetID?: string;
  sourceNote?: string;
};

export type ScoreDraftSaveResult = {
  assetID: string;
  displayName: string;
  noteCount: number;
  containerLengthBeats: number;
};

export type ScoreDraftLoadResult = {
  record: ScoreDraftRow;
  // 工作台缓冲音符（本地 id `draft-<assetID>-<n>`；工作台 v1 无力度面）。
  notes: KernelNote[];
  // 载荷里力度≠100 的音符数（载入披露：保存回写时按缺省 100）。
  nonDefaultVelocityCount: number;
  // SMF 载荷回声（manifest 仍是权威，§3.4；披露用）。
  division: number;
  tempoBPM: number;
  timeSignature: TimeSignature;
};

export type ScoreDraftListResult = {
  drafts: ScoreDraftRow[];
  usage: ScoreDraftUsage;
};

export type ScoreDraftDeleteResult = {
  deletedAssetID: string;
  remainingDraftCount: number;
};

// SCORE-DRAFT-PROMOTE-1 (452)：显式转正请求。targetTrack=目标轨 id 或名称
// （harness 单次 list_tracks 解析：id 精确→名称精确→忽略大小写，歧义/未知名
// fail-honest）；startBeats 缺省 0=轨首（「放到旋律轨开头」）。T9 红线：这是
// 侧栏唯一的写轨路径，且必须经面板确认对话框后单次 confirmed 提交。
// （无 clip_name：内核 insert_midi_clip 面无命名参数，不做静默 no-op 入参。）
export type ScoreDraftPromoteRequest = {
  assetID: string;
  targetTrack: string;
  startBeats?: number;
};

export type ScoreDraftPromoteResult = {
  promoted: boolean;
  assetID: string;
  draftStillPresent: boolean;
  clipID: string;
  trackID: string;
  trackName: string;
  startBeats: number;
  containerLengthBeats: number;
  noteCount: number;
  restPromote: boolean;
};

// ScoreDraftBridge：侧栏对草稿存储的全部依赖面（kind=none 为本地 fail-honest 桥）。
export interface ScoreDraftBridge {
  readonly kind: "agent" | "none";
  list(): Promise<KernelBridgeResult<ScoreDraftListResult>>;
  save(request: ScoreDraftSaveRequest): Promise<KernelBridgeResult<ScoreDraftSaveResult>>;
  load(assetID: string): Promise<KernelBridgeResult<ScoreDraftLoadResult>>;
  remove(assetID: string): Promise<KernelBridgeResult<ScoreDraftDeleteResult>>;
  promote(request: ScoreDraftPromoteRequest): Promise<KernelBridgeResult<ScoreDraftPromoteResult>>;
}

export type ScoreDraftBridgeOptions = {
  // invoke 注入缝（测试用）；生产走 lib/api invokeAgent（/agent/invoke 生产缝）。
  invoke?: InvokeFn;
};

function asString(value: unknown): string {
  return typeof value === "string" ? value : "";
}

function asNumber(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

// parseDraftRow：450 回执行 → ScoreDraftRow。asset_id 缺失=协议破坏，fail-closed
// （没有 id 的行无法承载显式 load/delete，静默吞掉反而隐藏协议破坏）。
function parseDraftRow(raw: JsonRecord): ScoreDraftRow {
  const assetID = asString(raw.asset_id).trim();
  if (!assetID) {
    throw new Error("草稿回执行缺 asset_id（fail-closed）");
  }
  const signature = (raw.time_signature ?? {}) as JsonRecord;
  const noteCount = asNumber(raw.note_count) ?? 0;
  return {
    assetID,
    displayName: asString(raw.display_name),
    noteCount,
    containerLengthBeats: asNumber(raw.container_length_beats) ?? 0,
    tempoBPM: asNumber(raw.tempo_bpm) ?? 0,
    timeSignature: {
      numerator: asNumber(signature.numerator) ?? 0,
      denominator: asNumber(signature.denominator) ?? 0
    },
    sizeBytes: asNumber(raw.size_bytes) ?? 0,
    updatedAt: asString(raw.updated_at),
    state: asString(raw.state) || "present",
    divergences: Array.isArray(raw.divergences) ? raw.divergences.map((item) => String(item)) : [],
    smfParseError: asString(raw.smf_parse_error),
    unknownFields: raw.unknown_fields === true,
    integrity: asString(raw.integrity),
    promotionBlocked: raw.promotion_blocked === true,
    isRest: noteCount === 0
  };
}

function parseUsage(raw: JsonRecord): ScoreDraftUsage {
  return {
    draftCount: asNumber(raw.draft_count) ?? 0,
    totalBytes: asNumber(raw.total_bytes) ?? 0,
    countOver: raw.count_over === true,
    bytesOver: raw.bytes_over === true,
    detail: asString(raw.detail)
  };
}

// draftSaveNotes：工作台缓冲音符 → 450 save 入参行（无 id；力度缺省 100 由桥编码）。
export function draftSaveNotes(notes: KernelNote[]): JsonRecord[] {
  return notes.map((note) => ({
    pitch: note.pitch,
    start_beats: note.startBeats,
    length_beats: note.lengthBeats
  }));
}

// draftLoadNotes：450 load 载荷行 → 工作台缓冲音符。16 分网格守卫与 kernel.ts
// reload 同款（fail-honest 报错，不静默取整）；本地 id 稳定可复现（草稿往返不依赖
// 内核音符 id 体系）。非默认力度只计数披露——工作台 v1 无力度面。
export function draftLoadNotes(
  assetID: string,
  rows: JsonRecord[]
): { notes: KernelNote[]; nonDefaultVelocityCount: number } {
  const notes: KernelNote[] = [];
  let nonDefaultVelocityCount = 0;
  rows.forEach((row, index) => {
    const pitch = asNumber(row.pitch);
    const startBeats = asNumber(row.start_beats);
    const lengthBeats = asNumber(row.length_beats);
    if (pitch === null || startBeats === null || lengthBeats === null) {
      throw new Error(`草稿载荷音符行 ${index} 缺 pitch/start_beats/length_beats（fail-closed）`);
    }
    const startTicks = startBeats * GRID_PER_BEAT;
    const lengthTicks = lengthBeats * GRID_PER_BEAT;
    if (
      Math.abs(startTicks - Math.round(startTicks)) > GRID_EPSILON_TICKS ||
      Math.abs(lengthTicks - Math.round(lengthTicks)) > GRID_EPSILON_TICKS
    ) {
      throw new Error(
        `草稿音符 ${index} 不在 16 分网格（start=${startBeats} length=${lengthBeats}）——v1 工作台不渲染网格外时值`
      );
    }
    const velocity = asNumber(row.velocity);
    if (velocity !== null && Math.round(velocity) !== DRAFT_DEFAULT_VELOCITY) {
      nonDefaultVelocityCount++;
    }
    notes.push({
      id: `draft-${assetID}-${index + 1}`,
      pitch: Math.round(pitch),
      startBeats: Math.round(startTicks) / GRID_PER_BEAT,
      lengthBeats: Math.round(lengthTicks) / GRID_PER_BEAT
    });
  });
  return { notes, nonDefaultVelocityCount };
}

// createAgentDraftBridge：生产桥（/agent/invoke）。save/delete 为 RiskConfirm 工具
// （catalog.go 沿 import_midi_to_track 先例）——面板先弹确认对话框，之后单次
// confirmed:true 提交；本文件不提供任何绕过确认的调用形态。
export function createAgentDraftBridge(options: ScoreDraftBridgeOptions = {}): ScoreDraftBridge {
  const invoke: InvokeFn = options.invoke ?? ((payload) => invokeAgent(payload));

  const invokeTool = async (tool: string, args: JsonRecord, confirmed = false): Promise<JsonRecord> => {
    const response: AgentInvokeResponse = await invoke({ tool, args, confirmed, source: DRAFT_INVOKE_SOURCE });
    if ((response.status ?? "") !== "ok") {
      throw new Error(response.error || `invoke 状态 ${response.status || "unknown"}`);
    }
    const result = response.result;
    if (!result || typeof result !== "object") {
      throw new Error(`${tool} 返回缺 result`);
    }
    return result;
  };

  const wrap = async <T>(run: () => Promise<T>): Promise<KernelBridgeResult<T>> => {
    try {
      return { ok: true, value: await run() };
    } catch (error) {
      return { ok: false, error: error instanceof Error ? error.message : String(error) };
    }
  };

  const list = () =>
    wrap(async () => {
      const result = await invokeTool("list_score_drafts", {});
      const rows = Array.isArray(result.drafts) ? (result.drafts as JsonRecord[]) : null;
      if (rows === null) {
        throw new Error("list_score_drafts 回执缺 drafts[]");
      }
      return { drafts: rows.map(parseDraftRow), usage: parseUsage((result.usage ?? {}) as JsonRecord) };
    });

  const save = (request: ScoreDraftSaveRequest) =>
    wrap(async () => {
      const displayName = request.displayName.trim();
      if (!displayName) {
        throw new Error("保存草稿需要草稿名（display_name）");
      }
      if (!Number.isFinite(request.tempoBPM) || request.tempoBPM <= 0) {
        throw new Error(`tempo_bpm 必须为有限正值，得到 ${request.tempoBPM}`);
      }
      if (!Number.isFinite(request.containerLengthBeats) || request.containerLengthBeats < 0) {
        throw new Error(
          `container_length_beats 必须为有限非负值（显式入参，绝不从音符推导），得到 ${request.containerLengthBeats}`
        );
      }
      if (request.timeSignature.denominator !== 4) {
        throw new Error(`v1 草稿拍号分母必须为 4，得到 ${request.timeSignature.numerator}/${request.timeSignature.denominator}`);
      }
      const args: JsonRecord = {
        display_name: displayName,
        time_signature: { numerator: Math.round(request.timeSignature.numerator), denominator: 4 },
        tempo_bpm: request.tempoBPM,
        container_length_beats: request.containerLengthBeats,
        notes: draftSaveNotes(request.notes),
        source_note: request.sourceNote?.trim() || DRAFT_SOURCE_NOTE
      };
      if (request.assetID) {
        args.asset_id = request.assetID;
      }
      // RiskConfirm：面板确认对话框之后单次 confirmed 提交（治理链语义）。
      const result = await invokeTool("save_score_draft", args, true);
      const record = (result.draft ?? {}) as JsonRecord;
      const assetID = asString(record.asset_id).trim();
      if (!assetID) {
        throw new Error("save_score_draft 回执缺 draft.asset_id");
      }
      return {
        assetID,
        displayName: asString(record.display_name) || displayName,
        noteCount: asNumber(record.note_count) ?? 0,
        containerLengthBeats: asNumber(record.container_length_beats) ?? request.containerLengthBeats
      };
    });

  const load = (assetID: string) =>
    wrap(async () => {
      const id = assetID.trim();
      if (!id) {
        throw new Error("载入草稿需要 asset_id（见草稿列表）");
      }
      const result = await invokeTool("load_score_draft", { asset_id: id });
      const record = parseDraftRow((result.draft ?? {}) as JsonRecord);
      const payload = (result.payload ?? {}) as JsonRecord;
      const rows = Array.isArray(payload.notes) ? (payload.notes as JsonRecord[]) : null;
      if (rows === null) {
        throw new Error("load_score_draft 回执缺 payload.notes[]");
      }
      const { notes, nonDefaultVelocityCount } = draftLoadNotes(id, rows);
      const signature = (payload.time_signature ?? {}) as JsonRecord;
      return {
        record,
        notes,
        nonDefaultVelocityCount,
        division: asNumber(payload.division) ?? 0,
        tempoBPM: asNumber(payload.tempo_bpm) ?? record.tempoBPM,
        timeSignature: {
          numerator: asNumber(signature.numerator) ?? record.timeSignature.numerator,
          denominator: asNumber(signature.denominator) ?? record.timeSignature.denominator
        }
      };
    });

  const remove = (assetID: string) =>
    wrap(async () => {
      const id = assetID.trim();
      if (!id) {
        throw new Error("删除草稿需要 asset_id（见草稿列表）");
      }
      // RiskConfirm：面板确认对话框之后单次 confirmed 提交；删除=显式动作，
      // 列表/reopen 路径绝不自行删行（契约 §3.6）。
      const result = await invokeTool("delete_score_draft", { asset_id: id }, true);
      return {
        deletedAssetID: asString(result.deleted) || id,
        remainingDraftCount: asNumber(result.remaining_draft_count) ?? 0
      };
    });

  // promote（452）：显式转正（T9）——面板确认对话框之后单次 confirmed 提交。
  // targetTrack 必填（id 或名称）；harness 回读核对一致才报 promoted=true，
  // 复制语义由 harness 回执 draft_still_present 承载。
  const promote = (request: ScoreDraftPromoteRequest) =>
    wrap(async () => {
      const assetID = request.assetID.trim();
      if (!assetID) {
        throw new Error("转正草稿需要 asset_id（见草稿列表）");
      }
      const targetTrack = request.targetTrack.trim();
      if (!targetTrack) {
        throw new Error("转正需要显式目标轨（轨道 id 或名称）——草稿绝不自动落轨");
      }
      const startBeats = request.startBeats ?? 0;
      if (!Number.isFinite(startBeats) || startBeats < 0) {
        throw new Error(`start_beats 必须为有限非负值，得到 ${startBeats}`);
      }
      const args: JsonRecord = { asset_id: assetID, target_track: targetTrack, start_beats: startBeats };
      // RiskConfirm：面板确认对话框之后单次 confirmed 提交（治理链语义）。
      const result = await invokeTool("promote_score_draft", args, true);
      const clipID = asString(result.clip_id) || asString(result.new_clip_id);
      if (result.promoted !== true || !clipID) {
        throw new Error(
          `promote_score_draft 回执未确认转正成功（promoted=${String(result.promoted)} clip_id=${clipID || "缺"}）——回读核对未过或协议破坏，不面显成功`
        );
      }
      return {
        promoted: true,
        assetID: asString(result.asset_id) || assetID,
        draftStillPresent: result.draft_still_present === true,
        clipID,
        trackID: asString(result.track_id),
        trackName: asString(result.track_name),
        startBeats: asNumber(result.start_beats) ?? startBeats,
        containerLengthBeats: asNumber(result.container_length_beats) ?? 0,
        noteCount: asNumber(result.note_count) ?? 0,
        restPromote: result.rest_promote === true
      };
    });

  return { kind: "agent", list, save, load, remove, promote };
}

// createNoDraftBridge：本地模式（无 agent）——全部命令 fail-honest，
// 不静默假成功；侧栏据此呈现在场的诚实不可用态。
export function createNoDraftBridge(): ScoreDraftBridge {
  const unavailable = () => "未连接 agent（本地模式）：草稿库需真实 agent 栈";
  return {
    kind: "none",
    list: async () => ({ ok: false, error: unavailable() }),
    save: async () => ({ ok: false, error: unavailable() }),
    load: async () => ({ ok: false, error: unavailable() }),
    remove: async () => ({ ok: false, error: unavailable() }),
    promote: async () => ({ ok: false, error: unavailable() })
  };
}
