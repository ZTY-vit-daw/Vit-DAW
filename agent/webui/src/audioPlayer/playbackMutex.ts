import { useEffect, useSyncExternalStore } from "react";

// W06-PLAYER-AB-1（池序 456）：三态播放互斥控制器（主管裁定 C1）。
//
// 三个可出声面：
//  - browser  浏览器面（<audio> 元素直连：文件播放 / compare 两版成曲）
//  - transport 工程 transport 面（内核 play/stop，TopStatusBar 或选段试听驱动）
//  - audition  内核 audition 预览会话面（旧混音 A/B 判定链，C4 本卡不动其调用）
//
// 互斥规则（C1 裁定，recon REPORT §4-A/B/C）：
//  1. browser 面切入（任一浏览器播放开始）→ 适配层调 transport.stop + audition.stop；
//  2. transport 面启动 → 反向停 browser 面（复用 pauseNonce 机制扩为全局单监听语义）；
//  3. audition 面启动（会话状态转 playing）→ 停 browser 面。
//
// transport↔audition 两面之间的互斥不在此层：内核预览平面自带输出块清空机制
// （AuditionPreviewAudioPlane，AUDITION-PLAY-1 裁定），webui 侧不重复发停——
// 否则会打断旧混音判定会话的既有语义（C4 回归面）。
//
// 机制：
//  - 已注册的 browser 实例（本目录组件）经 nonce（pauseNonce 语义）逐实例暂停；
//  - 未注册的浏览器发声元素（如 widgets/ComparePair 内部 <audio>，无 prop 缝）
//    经 pauseBrowserElements 端口做 DOM 兜底暂停——仅在 transport/audition 面
//    启动或带标签实例切入时执行（compare 切入时跳过，防止把刚起声的实例掐掉；
//    pair 内 A/B 互斥由 ComparePair 自有 pauseNonce 语义处理）。
//  - 已知覆盖边界（v1）：两个 ComparePair 同时挂载时其内部元素相互之间不做
//    互斥（无注册缝）；注册实例之间与跨面互斥完整。
//
// 端口全部可注入：单测以 spy 断言「切面调 stop」；默认端口见 defaultPorts.ts
// （transport.stop 走 /agent/invoke 直发——transport 面命令全部 RiskDirect
// mutates=false，catalog.go:1142，不触发自由态 invoke 守卫）。

export type PlaybackFace = "browser" | "transport" | "audition";

export type PlaybackMutexPorts = {
  /** transport 面停止（默认端口：/agent/invoke transport.stop + 选段循环收敛） */
  stopTransport?: () => Promise<unknown> | unknown;
  /** audition 会话停止（由 audition 面属主注册：TrajectoryAuditionPanel 的 onStop） */
  stopAudition?: (sessionID: string) => Promise<unknown> | unknown;
  /** 当前「应被停止」的 audition 会话 id（playing/ready/preparing），空串=无 */
  activeAuditionSessionID?: () => string;
  /** 浏览器发声元素兜底暂停；exceptFaceID=不暂停的实例（刚起声的那个） */
  pauseBrowserElements?: (exceptFaceID?: string) => void;
  /** transport 停止后的循环态收敛（B3：选段试听结束收敛 loop，见 projectSegmentAudition） */
  convergeLoop?: () => void;
  /** transport 状态轮询缝（B4：ui/state 键族轮询，非推送；缺省 fetchUIState） */
  pollTransportState?: () => Promise<{ playing?: boolean; playheadSeconds?: number | null } | null>;
};

export type PlaybackMutexEvent =
  | { kind: "browser_start"; faceID: string; at: number }
  | { kind: "browser_stop"; reason: "transport_start" | "audition_start" | "explicit"; at: number }
  | { kind: "transport_start"; at: number }
  | { kind: "audition_start"; sessionID: string; at: number };

type MutexState = {
  ports: PlaybackMutexPorts;
  registered: Set<string>;
  nonces: Map<string, number>;
  activeBrowserID: string;
  activeAuditionSessionID: string;
  /** audition 面属主逐卡注册的「本会话是否应被停」提供者（首非空者得） */
  auditionProviders: Set<() => string>;
  listeners: Set<(event: PlaybackMutexEvent) => void>;
  revision: number;
};

const state: MutexState = {
  ports: {},
  registered: new Set(),
  nonces: new Map(),
  activeBrowserID: "",
  activeAuditionSessionID: "",
  auditionProviders: new Set(),
  listeners: new Set(),
  revision: 0
};

function emit(event: PlaybackMutexEvent): void {
  state.revision += 1;
  state.listeners.forEach((listener) => {
    try {
      listener(event);
    } catch {
      // 监听者异常不中断互斥分发
    }
  });
}

function bumpNonce(faceID: string): void {
  state.nonces.set(faceID, (state.nonces.get(faceID) ?? 0) + 1);
}

/**
 * 注入/补齐端口。缺省（replace=false）只填充给定的非空字段，不清空其余端口
 * （消费组件与 audition 属主可先后注册）；replace=true 用给定对象整体替换。
 */
export function configurePlaybackMutex(ports: PlaybackMutexPorts, opts: { replace?: boolean } = {}): void {
  if (opts.replace) {
    state.ports = { ...ports };
    return;
  }
  for (const [key, value] of Object.entries(ports)) {
    if (value !== undefined) {
      (state.ports as Record<string, unknown>)[key] = value;
    }
  }
}

/** 清除指定端口（audition 属主卸载时撤册，避免悬挂闭包）。 */
export function clearPlaybackMutexPorts(keys: Array<keyof PlaybackMutexPorts>): void {
  for (const key of keys) {
    delete (state.ports as Record<string, unknown>)[key];
  }
}

/** 只读端口快照（测试/观测用） */
export function playbackMutexPorts(): Readonly<PlaybackMutexPorts> {
  return state.ports;
}

/** 测试复位：清空端口、注册表、nonce、活动面（不改 DOM）。 */
export function resetPlaybackMutexForTests(): void {
  state.ports = {};
  state.registered = new Set();
  state.nonces = new Map();
  state.activeBrowserID = "";
  state.activeAuditionSessionID = "";
  state.auditionProviders = new Set();
  state.listeners = new Set();
  state.revision += 1;
}

export function playbackMutexRevision(): number {
  return state.revision;
}

export function activeBrowserFaceID(): string {
  return state.activeBrowserID;
}

export function activeAuditionFaceID(): string {
  return state.activeAuditionSessionID;
}

export function browserFaceNonce(faceID: string): number {
  return state.nonces.get(faceID) ?? 0;
}

export function subscribePlaybackMutex(listener: (event: PlaybackMutexEvent) => void): () => void {
  state.listeners.add(listener);
  return () => {
    state.listeners.delete(listener);
  };
}

/** 注册 browser 实例（挂载时）；返回撤册函数（卸载时）。 */
export function acquireBrowserFace(faceID: string): () => void {
  state.registered.add(faceID);
  if (!state.nonces.has(faceID)) {
    state.nonces.set(faceID, 0);
  }
  state.revision += 1;
  return () => {
    releaseBrowserFace(faceID);
  };
}

export function releaseBrowserFace(faceID: string): void {
  state.registered.delete(faceID);
  if (state.activeBrowserID === faceID) {
    state.activeBrowserID = "";
  }
  state.revision += 1;
}

/**
 * browser 面某实例开始播放。
 * - 其它已注册实例 nonce+1（pauseNonce 语义：收到即暂停）；
 * - 跨面停止：transport.stop + audition.stop（C1 方向 1）；
 * - DOM 兜底暂停除自身外的发声元素（skipDomCatchAll=true 时跳过——compare
 *   切入场景，防止把刚起声的未注册内部元素一并掐掉）。
 * 端口异常一律吞掉并继续（互斥层不得把网络失败抛进播放交互）。
 */
export function notifyBrowserPlaybackStart(faceID: string, opts: { skipDomCatchAll?: boolean } = {}): void {
  state.activeBrowserID = faceID;
  state.registered.forEach((registered) => {
    if (registered !== faceID) bumpNonce(registered);
  });
  emit({ kind: "browser_start", faceID, at: Date.now() });
  // DOM 兜底：pauseBrowserElements(exceptFaceID=自身) 暂停其它未注册发声元素。
  // skipDomCatchAll=true（compare 切入）时整体跳过——compare 内部元素无标签缝，
  // 无法排除刚起声实例；pair 内 A/B 互斥由 ComparePair 自有 pauseNonce 处理。
  if (!opts.skipDomCatchAll) {
    try {
      state.ports.pauseBrowserElements?.(faceID);
    } catch {
      // DOM 兜底失败不阻断
    }
  }
  void stopOtherFaces();
}

async function stopOtherFaces(): Promise<void> {
  try {
    await state.ports.stopTransport?.();
  } catch {
    // transport.stop 失败（栈不可达等）不打断浏览器播放；真栈腿负责断言
  }
  const sessionID = safeActiveAuditionSessionID();
  if (sessionID !== "") {
    try {
      await state.ports.stopAudition?.(sessionID);
    } catch {
      // 同上：audition.stop 失败不打断浏览器播放
    }
  }
}

/**
 * audition 面属主逐卡注册「本会话是否应被 C1 停止」提供者（AuditionJudgeCard
 * 挂载时注册、卸载时撤册——App 实际挂载的是逐卡组件而非整面板）。多个提供者
 * 在场时取首个非空回值；提供者异常按空串处理。
 */
export function registerAuditionSessionProvider(provider: () => string): () => void {
  state.auditionProviders.add(provider);
  return () => {
    state.auditionProviders.delete(provider);
  };
}

function safeActiveAuditionSessionID(): string {
  for (const provider of state.auditionProviders) {
    try {
      const id = (provider() ?? "").trim();
      if (id !== "") return id;
    } catch {
      // 单个提供者异常跳过，继续问下一个
    }
  }
  try {
    return (state.ports.activeAuditionSessionID?.() ?? "").trim();
  } catch {
    return "";
  }
}

/**
 * transport 面启动（含工程面选段试听）：反向停 browser 面（C1 方向 2）。
 * 不调 audition.stop——transport↔audition 互斥归内核预览平面。
 */
export function notifyTransportPlaybackStart(): void {
  emit({ kind: "transport_start", at: Date.now() });
  stopBrowserFace("transport_start");
}

/**
 * audition 面启动（会话转 playing）：停 browser 面（C1 三态收敛）。
 * 不调 transport.stop——同上归内核。
 */
export function notifyAuditionPlaybackStart(sessionID: string): void {
  state.activeAuditionSessionID = sessionID;
  emit({ kind: "audition_start", sessionID, at: Date.now() });
  stopBrowserFace("audition_start");
}

/** 显式停 browser 面（组件卸载等） */
export function stopBrowserAudioFace(): void {
  stopBrowserFace("explicit");
}

function stopBrowserFace(reason: "transport_start" | "audition_start" | "explicit"): void {
  state.activeBrowserID = "";
  state.registered.forEach((faceID) => bumpNonce(faceID));
  emit({ kind: "browser_stop", reason, at: Date.now() });
  try {
    state.ports.pauseBrowserElements?.();
  } catch {
    // 兜底暂停失败不阻断
  }
}

/* ------------------------------------------------------------------ */
/* React 缝：注册 + nonce 订阅                                          */
/* ------------------------------------------------------------------ */

/**
 * browser 实例注册与互斥 nonce 订阅（挂载注册/卸载撤册）。
 * 返回当前 nonce——组件把它喂给 widgets/AudioPlayer 的 pauseNonce 或自用：
 * nonce 变化即暂停本实例（pauseNonce 全局单监听语义，C1 方向 2/3 的接收侧）。
 */
export function useBrowserFaceNonce(faceID: string): number {
  useEffect(() => acquireBrowserFace(faceID), [faceID]);
  return useSyncExternalStore(
    (onStoreChange) => subscribePlaybackMutex(() => onStoreChange()),
    () => browserFaceNonce(faceID),
    () => 0
  );
}

/* ------------------------------------------------------------------ */
/* transport 面轮询观测（B4：ui/state 键族轮询，非推送）                  */
/* ------------------------------------------------------------------ */

let watcherRefCount = 0;
let watcherTimer: ReturnType<typeof setInterval> | null = null;
let lastPlaying: boolean | null = null;

const WATCHER_POLL_MS = 400;

async function watcherPollOnce(): Promise<void> {
  const poll = state.ports.pollTransportState;
  if (!poll) return;
  let playing: boolean | null = null;
  try {
    const snapshot = await poll();
    playing = snapshot?.playing === true;
  } catch {
    // 面不可达：保留上一观测（M4 同款静默，不刷屏）
    return;
  }
  if (playing === null) return;
  const previous = lastPlaying;
  lastPlaying = playing;
  if (previous === null) return; // 首观测只立基线，不触发过渡
  if (!previous && playing) {
    notifyTransportPlaybackStart();
  }
  if (previous && !playing) {
    // transport 停止：B3 循环态收敛（选段试听挂起时强制 clear_loop）
    try {
      state.ports.convergeLoop?.();
    } catch {
      // 收敛失败按真栈腿证据处理，不打断轮询
    }
  }
}

function watcherTick(): void {
  void watcherPollOnce();
}

/**
 * transport 观测引用计数（browser 面组件挂载时获取、卸载时释放）。
 * 仅在引用 >0 时轮询（不空转）；false→true 过渡=transport 面启动
 * （B2：播放态一律以 ui/state 轮询为准，不读回执推断）。
 */
export function acquireTransportWatcher(): () => void {
  watcherRefCount += 1;
  if (watcherRefCount === 1) {
    lastPlaying = null;
    watcherTimer = setInterval(watcherTick, WATCHER_POLL_MS);
    watcherTick();
  }
  return () => {
    watcherRefCount = Math.max(0, watcherRefCount - 1);
    if (watcherRefCount === 0 && watcherTimer !== null) {
      clearInterval(watcherTimer);
      watcherTimer = null;
      lastPlaying = null;
    }
  };
}

export function transportWatcherRefCount(): number {
  return watcherRefCount;
}
