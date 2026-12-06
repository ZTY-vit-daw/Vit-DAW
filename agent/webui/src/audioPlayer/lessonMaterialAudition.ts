import {
  playCourseAudition,
  stopCourseAudition,
  statusCourseAudition,
  type CourseAuditionPlayArgs,
  type CourseAuditionQueryArgs,
  type MaterialAuditionReply,
  type MaterialAuditionSession
} from "../lib/api";
import {
  configurePlaybackMutex,
  notifyAuditionPlaybackStart,
  playbackMutexPorts,
  registerAuditionSessionProvider,
  type PlaybackMutexPorts
} from "./playbackMutex";

// 518 LESSON-AUDITION-WIDGET-1（503-W-4）：材料试听状态模块（audition 面属主）。
//
// 608 S4 LEGAME-AUDITION-COURSE-WIRING-1：出声通道从 510 wav 材料面
// （audition.play_material）切到 DAW runtime——课程材料试听端点
// /agent/lesson/audition/{play,stop,status}_ref：服务端按 ref 解析 MIDI/音频真实源，
// auditionnode 装 DAW 轨 + Surge/音频 + transport 播放（零 wav 渲染）。
// 本模块仍只管「谁在响」的 webui 侧事实与三态互斥注册（456 先例）：
//  - 方向 3（audition 面启动）：start 成功 → notifyAuditionPlaybackStart →
//    停 browser 面（nonce + DOM 兜底）——FileAudioPlayer 等 browser 实例随之
//    暂停（A4 红线的 webui 侧：文件面不与材料面并行出声）；
//  - 方向 1（browser 面切入）：互斥层经会话提供者取「应停会话 id」，命中
//    本模块前缀 → 走材料 stop 端点；非材料会话 → 委托既有 stopAudition 端口
//    （TrajectoryAuditionPanel 注册的旧 A/B 面），C4 旧调用语义不动；
//  - transport↔audition 互斥不在此层：内核 plane 单 owner（最后激活者赢，
//    interrupted_session_id 披露），webui 不重复发停（C1 裁定）。
//
// 会话 id 前缀 material-audition- 是本模块对「材料会话」的判定缝：互斥层
// stopAudition 端口按前缀分发到材料 stop 端点（/agent/lesson/audition/
// stop_ref），不进 /agent/invoke 工具面、不进 chat 白名单（518 卡面）。
//
// fail-honest：端点原因码原样入 failure（code 不翻译），不静默；播放态以
// status_ref 轮询收敛（DAW 轨播尽由服务端 stop+clear loop，端点回执是播放态
// 真值），不拿 play 回执冒充「仍在响」。
// 每会话保存本次 start 用的端口：legacy 成曲两版（s19 对照）用旧 wav 端点时，
// stop/status 必须回到同一族端点（S4b 再切同轨 A/B）。

/** 材料试听会话 id 前缀（互斥层分发判据；内核不约束 id 形状）。 */
export const MATERIAL_AUDITION_SESSION_PREFIX = "material-audition-";

export function isMaterialAuditionSessionID(sessionID: string): boolean {
  return sessionID.startsWith(MATERIAL_AUDITION_SESSION_PREFIX);
}

export type MaterialAuditionPorts = {
  play: (args: CourseAuditionPlayArgs) => Promise<MaterialAuditionReply>;
  stop: (args: CourseAuditionQueryArgs) => Promise<MaterialAuditionReply>;
  status: (args: CourseAuditionQueryArgs) => Promise<MaterialAuditionReply>;
};

/** fail-honest 失败记录：510 原因码原样（code 不翻译、message 不改写）。 */
export type MaterialAuditionFailure = { code: string; message: string };

export type MaterialAuditionResult =
  | { ok: true; sessionID: string; session: MaterialAuditionSession }
  | { ok: false; sessionID: string; failure: MaterialAuditionFailure };

/** 全局唯一在响/最近一次成功的材料会话（单例：DAW 材料轨也只有一个 active 槽）。 */
export type MaterialAuditionLive = {
  sessionID: string;
  status: "playing" | "stopped";
  session: MaterialAuditionSession;
  /** 本次 start 使用的端点族（legacy wav 模式 stop/status 必须回到同族）。 */
  ports: MaterialAuditionPorts;
};

type ModuleState = {
  live: MaterialAuditionLive | null;
  listeners: Set<() => void>;
  revision: number;
  sessionCounter: number;
  wired: boolean;
  /** 模块级端口（互斥层分发闭包与组件缺省共用；测试/宿主经 configure 覆盖） */
  ports: MaterialAuditionPorts;
};

function defaultMaterialAuditionPorts(): MaterialAuditionPorts {
  return {
    play: playCourseAudition,
    stop: stopCourseAudition,
    status: statusCourseAudition
  };
}

const state: ModuleState = {
  live: null,
  listeners: new Set(),
  revision: 0,
  sessionCounter: 0,
  wired: false,
  ports: defaultMaterialAuditionPorts()
};

function resolvePorts(ports?: Partial<MaterialAuditionPorts>): MaterialAuditionPorts {
  return {
    play: ports?.play ?? state.ports.play,
    stop: ports?.stop ?? state.ports.stop,
    status: ports?.status ?? state.ports.status
  };
}

/**
 * 模块级端口覆盖（幂等合并；互斥层 stopAudition 分发闭包经 resolvePorts 消费
 * ——测试与宿主嵌入可在模块级替换端点缝，不必逐组件注入）。
 */
export function configureMaterialAuditionPorts(ports: Partial<MaterialAuditionPorts>): void {
  state.ports = { ...state.ports, ...ports };
}

/** 只读端口快照（测试/观测用）。 */
export function materialAuditionPorts(): Readonly<MaterialAuditionPorts> {
  return state.ports;
}

function emit(): void {
  state.revision += 1;
  state.listeners.forEach((listener) => {
    try {
      listener();
    } catch {
      // 监听者异常不中断分发
    }
  });
}

/** useSyncExternalStore 订阅缝（组件挂监听、模块保单例）。 */
export function subscribeMaterialAudition(listener: () => void): () => void {
  state.listeners.add(listener);
  return () => {
    state.listeners.delete(listener);
  };
}

export function materialAuditionRevision(): number {
  return state.revision;
}

export function materialAuditionLive(): MaterialAuditionLive | null {
  return state.live;
}

/** 测试复位（不清互斥层注册——由 resetPlaybackMutexForTests 负责）。 */
export function resetMaterialAuditionForTests(): void {
  state.live = null;
  state.revision += 1;
  state.sessionCounter = 0;
  state.wired = false;
  state.ports = defaultMaterialAuditionPorts();
}

function generateMaterialSessionID(): string {
  state.sessionCounter += 1;
  return `${MATERIAL_AUDITION_SESSION_PREFIX}${Date.now().toString(36)}-${state.sessionCounter}`;
}

/** 播放态以 plane 真值收敛：回执 status≠playing 或 preview plane 未在响 → stopped。 */
function playingFromReply(reply: MaterialAuditionReply): "playing" | "stopped" {
  const session = reply.session ?? {};
  if (session.status && session.status !== "playing") return "stopped";
  const plane = session.audition_preview_plane;
  if (plane && plane.audio_is_playing === false && session.status === "playing") return "stopped";
  return session.status === "playing" ? "playing" : "stopped";
}

/**
 * 启动材料试听：play_ref（DAW runtime）成功 → 置 live + notifyAuditionPlaybackStart
 * （停 browser 面）。失败（端点原因码/网络）→ failure 原样返回，live 不动。
 */
export async function startMaterialAudition(
  args: Omit<CourseAuditionPlayArgs, "session_id">,
  ports?: Partial<MaterialAuditionPorts>
): Promise<MaterialAuditionResult> {
  const sessionID = generateMaterialSessionID();
  const resolved = resolvePorts(ports);
  let reply: MaterialAuditionReply;
  try {
    reply = await resolved.play({ ...args, session_id: sessionID });
  } catch (error) {
    return {
      ok: false,
      sessionID,
      failure: { code: "material_audition_unreachable", message: error instanceof Error ? error.message : String(error) }
    };
  }
  if (reply.status !== "ok" || !reply.session) {
    return {
      ok: false,
      sessionID,
      failure: {
        code: reply.code ?? "material_audition_failed",
        message: reply.message ?? (reply.status === "error" ? "内核拒绝材料试听" : "材料试听回执缺 session")
      }
    };
  }
  state.live = { sessionID, status: playingFromReply(reply), session: reply.session, ports: resolved };
  emit();
  notifyAuditionPlaybackStart(sessionID);
  return { ok: true, sessionID, session: reply.session };
}

/**
 * 停止：仅当停止目标就是当前 live 会话时出账（不空触内核）；成功 → 置
 * stopped（区间披露保留在 session 里，供直显）。失败 → failure 返回且 live
 * 不翻转（音频可能仍在响，不得假装已停）。
 */
export async function stopMaterialAuditionSession(
  ports?: Partial<MaterialAuditionPorts>
): Promise<MaterialAuditionResult> {
  const live = state.live;
  if (!live) return { ok: true, sessionID: "", session: {} };
  // 显式注入优先；否则回到本次 start 的端点族（legacy wav 模式的自洽）。
  const resolved = ports ? resolvePorts(ports) : live.ports;
  let reply: MaterialAuditionReply;
  try {
    reply = await resolved.stop({ session_id: live.sessionID });
  } catch (error) {
    return {
      ok: false,
      sessionID: live.sessionID,
      failure: { code: "material_audition_unreachable", message: error instanceof Error ? error.message : String(error) }
    };
  }
  if (reply.status !== "ok") {
    return {
      ok: false,
      sessionID: live.sessionID,
      failure: { code: reply.code ?? "material_audition_stop_failed", message: reply.message ?? "内核拒绝停止材料试听" }
    };
  }
  state.live = { ...live, status: "stopped", session: reply.session ?? live.session };
  emit();
  return { ok: true, sessionID: live.sessionID, session: state.live.session };
}

/**
 * 播放态收敛（轮询缝）：status_ref 回 DAW 材料轨播放态；播尽服务端收尾 →
 * live 翻 stopped（receipt 保留）。非 live 会话轮询是空操作。
 */
export async function refreshMaterialAuditionStatus(
  ports?: Partial<MaterialAuditionPorts>
): Promise<MaterialAuditionResult> {
  const live = state.live;
  if (!live || live.status !== "playing") {
    return live
      ? { ok: true, sessionID: live.sessionID, session: live.session }
      : { ok: true, sessionID: "", session: {} };
  }
  const resolved = ports ? resolvePorts(ports) : live.ports;
  let reply: MaterialAuditionReply;
  try {
    reply = await resolved.status({ session_id: live.sessionID });
  } catch {
    // 单次轮询失败保留上一观测（M4 同款静默，不刷屏）；连续不可达由组件侧停轮
    return { ok: true, sessionID: live.sessionID, session: live.session };
  }
  if (reply.status !== "ok") {
    return {
      ok: false,
      sessionID: live.sessionID,
      failure: { code: reply.code ?? "material_audition_status_failed", message: reply.message ?? "内核拒绝材料试听状态查询" }
    };
  }
  const status = playingFromReply(reply);
  state.live = { ...live, status, session: reply.session ?? live.session };
  emit();
  return { ok: true, sessionID: live.sessionID, session: state.live.session };
}

/**
 * 组件卸载收尾：本组件会话仍是 live → fire-and-forget 停（A4：控件不在场
 * 不得遗留出声通道）。异常吞掉不抛进卸载流程。
 */
export function releaseMaterialAudition(sessionID: string, ports?: Partial<MaterialAuditionPorts>): void {
  if (!state.live || state.live.sessionID !== sessionID) return;
  void stopMaterialAuditionSession(ports).catch(() => {
    // 卸载收尾失败不阻断 React 卸载；真栈腿以内核 plane 态断言兜底
  });
}

/* ------------------------------------------------------------------ */
/* 三态互斥注册（456 先例；本模块是材料面的 audition 会话提供者）         */
/* ------------------------------------------------------------------ */

/**
 * 幂等接线（首调生效）：
 *  - stopAudition 端口按会话 id 前缀分发：材料会话走材料 stop 端点；其他
 *    会话委托接线时刻的既有端口（旧 A/B 面属主）。已捕获端口随旧卡卸载失效
 *    时委托调用会静默失败并被互斥层吞掉（stopOtherFaces catch）——旧卡重挂
 *    时会用自己的端口整体覆盖，材料分发仍在前缀命中时生效。
 *  - 会话提供者：live 在响时回报会话 id（browser 面切入 → 互斥层停本会话）。
 */
export function ensureMaterialAuditionMutexWiring(): void {
  if (state.wired) return;
  state.wired = true;
  const previousStopAudition = playbackMutexPorts().stopAudition;
  const dispatch: NonNullable<PlaybackMutexPorts["stopAudition"]> = (sessionID) => {
    if (isMaterialAuditionSessionID(sessionID)) {
      return stopMaterialAuditionSession();
    }
    return previousStopAudition?.(sessionID);
  };
  configurePlaybackMutex({ stopAudition: dispatch });
  registerAuditionSessionProvider(() => {
    const live = state.live;
    return live && live.status === "playing" ? live.sessionID : "";
  });
}
