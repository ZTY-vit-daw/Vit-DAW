import { useEffect, useId, useRef, useState, useSyncExternalStore } from "react";
import "../widgets/widgets.css";
import {
  ensureMaterialAuditionMutexWiring,
  materialAuditionRevision,
  materialAuditionLive,
  refreshMaterialAuditionStatus,
  releaseMaterialAudition,
  startMaterialAudition,
  stopMaterialAuditionSession,
  subscribeMaterialAudition,
  type MaterialAuditionFailure,
  type MaterialAuditionPorts
} from "./lessonMaterialAudition";
import {
  invokeAgent,
  playMaterialAudition,
  stopMaterialAudition,
  statusMaterialAudition,
  type CourseAuditionPlayArgs,
  type MaterialAuditionPlayArgs,
  type MaterialAuditionSession
} from "../lib/api";
import type { ActiveAuditionContext, AgentInvokeRequest, AgentInvokeResponse } from "../types";

// 608 S4：课程材料试听默认走 DAW runtime（/agent/lesson/audition/play_ref：服务端按
// ref 解析 MIDI/音频真实源 → DAW 轨 + 乐器 + transport；零 wav 渲染）。legacy 模式
// 保留旧 510 wav 材料端点，仅供成曲两版 s19 对照（S4b 再切同轨 A/B）。
const LEGACY_MATERIAL_ENDPOINT_PORTS: MaterialAuditionPorts = {
  play: (args) => playMaterialAudition(args as unknown as MaterialAuditionPlayArgs),
  stop: (args) => stopMaterialAudition(args.session_id),
  status: (args) => statusMaterialAudition(args.session_id)
};

/* ------------------------------------------------------------------
 * FEAT-AUDITION-CLICK-TOGGLE-1：试听卡节拍器手动开关（临时值，不写文档）。
 *
 * 播放中切换复用现有 /agent/invoke `set_click`（与 BeatPad 同一条缝、RiskDirect
 * 免确认档），不新开服务端端点、不重启试听/不打断 transport。回执必须回显
 * click_track_enabled 且与所发值一致才置成功（fail-honest，不虚报）；失败由
 * 调用侧回退开关并显示原因。未播放时切换只改本地值，下一次 play 请求携带。
 * ------------------------------------------------------------------ */

/** set_click 回执回读的失败面（与调用侧开关回退/原因直显对应）。 */
export type MaterialAuditionClickResult = { ok: true } | { ok: false; error: string };

/** /agent/invoke 注入缝（生产=lib/api invokeAgent；测试注入 fake）。 */
export type MaterialAuditionInvoke = (payload: AgentInvokeRequest) => Promise<AgentInvokeResponse>;

/** 播放中切换端口（测试/宿主注入缝；缺省走 /agent/invoke）。 */
export type MaterialAuditionClickPort = (enabled: boolean) => Promise<MaterialAuditionClickResult>;

/** 面板切换 click 的 invoke source（回执/日志可归因到课程试听面）。 */
export const AUDITION_CLICK_INVOKE_SOURCE = "ask_vit_webui_lesson_audition";

/**
 * applyAuditionClick 播放中切换节拍器：只发 set_click 一条命令（不动 transport），
 * 回读 click_track_enabled 与所发值一致才算成功。
 */
export async function applyAuditionClick(invoke: MaterialAuditionInvoke, enabled: boolean): Promise<MaterialAuditionClickResult> {
  if (typeof enabled !== "boolean") {
    return { ok: false, error: `enabled 不可用（${String(enabled)}）——节拍器开关需 boolean` };
  }
  try {
    const response = await invoke({
      tool: "set_click",
      args: { enabled },
      confirmed: true,
      source: AUDITION_CLICK_INVOKE_SOURCE
    });
    if ((response.status ?? "") !== "ok") {
      return { ok: false, error: response.error || `set_click 状态异常（${response.status || "unknown"}）` };
    }
    const echoed = (response.result ?? {}).click_track_enabled;
    if (typeof echoed !== "boolean") {
      return { ok: false, error: "set_click 回执未回显 click_track_enabled——回读不可用，不显示成功" };
    }
    if (echoed !== enabled) {
      return { ok: false, error: `回读不一致（发送 ${enabled}，回执 ${echoed}）——不显示成功` };
    }
    return { ok: true };
  } catch (error) {
    return { ok: false, error: error instanceof Error ? error.message : String(error) };
  }
}

const defaultAuditionClickPort: MaterialAuditionClickPort = (enabled) => applyAuditionClick(invokeAgent, enabled);

/* ------------------------------------------------------------------
 * B2-C ACTIVE-AUDITION-CONTEXT-1：最近一次材料试听轨（模块单例）。
 *
 * 工程窗 ProjectSurface 在组件树外层（ProjectSurface → LessonConversation/
 * LessonPanel → steps → 本控件），逐层透传回调要横穿课程组件；这里沿用
 * lessonMaterialAudition 的模块单例先例：试听卡在起播/status/stop 时发布，
 * ProjectSurface 订阅并以 ref 持有，send 时随 /agent/chat 送 context.active_audition。
 *
 * 纪律：只发布带回 track_id/clip_id 的会话（缺定位真值不发明上下文，fail-closed）；
 * stop/播尽保留最后一条并翻 is_playing:false；从未试听 = null（请求体不加字段）。
 * ------------------------------------------------------------------ */

let latestActiveAuditionContext: ActiveAuditionContext | null = null;
const activeAuditionContextListeners = new Set<() => void>();

/** 最近一次试听上下文（从未试听 = null；ProjectSurface 的订阅快照）。 */
export function activeAuditionContext(): ActiveAuditionContext | null {
  return latestActiveAuditionContext;
}

/** 订阅最近试听变化（同步发布；返回退订函数）。 */
export function subscribeActiveAuditionContext(listener: () => void): () => void {
  activeAuditionContextListeners.add(listener);
  return () => {
    activeAuditionContextListeners.delete(listener);
  };
}

/**
 * 发布最近试听上下文（同步通知订阅者）。生产写入方是本文件的试听卡；导出供
 * 宿主/测试注入（工程面订阅同一快照）。
 */
export function publishActiveAuditionContext(next: ActiveAuditionContext): void {
  latestActiveAuditionContext = next;
  activeAuditionContextListeners.forEach((listener) => {
    try {
      listener();
    } catch {
      // 监听者异常不阻断试听卡状态机
    }
  });
}

/** 测试复位（模块单例；不触碰在响会话/互斥层）。 */
export function resetActiveAuditionContextForTests(): void {
  latestActiveAuditionContext = null;
}

function sessionText(value: unknown): string {
  if (typeof value === "string") return value.trim();
  if (typeof value === "number" && Number.isFinite(value)) return String(value);
  return "";
}

/**
 * 回执 → active audition。session_id/ref/track_id/clip_id 缺一不发布：没有
 * 轨/片段定位的上下文会把 agent 引向错误目标，宁可不带（fail-closed）。
 */
export function activeAuditionFromReceipt(
  sessionID: string,
  session: MaterialAuditionSession,
  isPlaying: boolean
): ActiveAuditionContext | null {
  const ref = sessionText(session.ref);
  const trackID = sessionText(session.track_id);
  const clipID = sessionText(session.clip_id);
  if (sessionID.trim() === "" || ref === "" || trackID === "" || clipID === "") return null;
  return {
    session_id: sessionID,
    ref,
    track_id: trackID,
    clip_id: clipID,
    source_kind: sessionText(session.source_kind),
    is_playing: isPlaying
  };
}

// 518 LESSON-AUDITION-WIDGET-1（503-W-4）：材料试听控件（audition 面出声）。
// 608 S4：出声=DAW runtime（auditionnode：工程轨挂 Surge/音频源 + transport），
// 不再走 510 wav 材料面；本控件只做：
//  - 播放/停止（/agent/lesson/audition/{play,stop,status}_ref 直连端点，非 LLM
//    面、非 invoke；源按 ref 由服务端解析，不传 wav 路径）；
//  - 三态互斥注册（456 先例）：切入停 browser 面；browser 切入经会话提供者
//    反向停本面；材料会话 id 前缀分发见 lessonMaterialAudition.ts；
//  - 区间披露直显：playback_range 的 requested/effective/clipped/file_duration
//    原样显形（DAW 材料轨窗口与裁剪由服务端披露）；
//  - fail-honest：端点原因码（course_audition_source_missing /
//    audition_kernel_unavailable / kernel_command_failed / …）与 message 原样直显。
//
// 诚实边界：无 audio_file_path（payload 材料就绪位）或无 ref 或 disabled →
// 禁用播放 + 占位披露；播放态以 status_ref 轮询收敛（播尽服务端 stop+clear loop），
// 不拿 play 回执冒充在响。

export type MaterialAuditionProps = {
  title: string;
  /** 材料就绪位（payload audio_file_path；同时是 legacy wav 模式的旧参数） */
  audioFilePath: string;
  /** 课程材料 ref（608 S4 新端点按 ref 解析真实源；缺省回退 materialID） */
  ref?: string;
  materialID?: string;
  /** 声明区间（秒）：与 durationSeconds 同给时作为请求参数下发；越界由服务端披露 */
  startSeconds?: number;
  durationSeconds?: number;
  /**
   * FIX-AUDITION-CLICK-PER-AUDITION-1：本试听的 effective 节拍器真值（装配层按
   * design auditions[].click / 节点 click_enabled 算好，前端只读显示并原样携带）。
   * 缺席=旧载荷 → 不显示 chip、请求不带 click（服务端回退本次步已知 click）。
   */
  clickEnabled?: boolean;
  /**
   * FEAT-AUDITION-CLICK-TOGGLE-1：本步节拍器被节点 locks（含 metronome）锁定 →
   * 开关禁用、显示「本步固定」、零 set_click 命令。缺席=false（可切换）。
   */
  clickLocked?: boolean;
  /**
   * 播放中切换端口注入缝（测试/宿主 override）；缺省=/agent/invoke set_click。
   * 未播放时切换只改本地值，不调用本端口。
   */
  clickPort?: MaterialAuditionClickPort;
  /** 608 S4：true=走旧 510 wav 端点（仅成曲两版 s19 对照；课程材料试听不得置位） */
  legacy?: boolean;
  disabled?: boolean;
  /** 端口注入缝（测试/宿主 override；缺省 = 课程 DAW runtime 直连端点） */
  ports?: Partial<MaterialAuditionPorts>;
  /**
   * B2-C ACTIVE-AUDITION-CONTEXT-1：起播/status/stop 回执后回调最近一条试听
   * 上下文（stop/播尽保留最后一条、is_playing:false）。模块单例同时发布，
   * 工程窗 ProjectSurface 直接订阅（不依赖本回调逐层透传）。
   */
  onActiveAudition?: (audition: ActiveAuditionContext) => void;
};

export function MaterialAudition({
  title,
  audioFilePath,
  ref,
  materialID,
  startSeconds,
  durationSeconds,
  clickEnabled,
  clickLocked = false,
  clickPort,
  legacy = false,
  disabled = false,
  ports,
  onActiveAudition
}: MaterialAuditionProps) {
  const faceID = useId();
  const legacyMode = legacy;
  const auditionRef = (ref ?? materialID ?? "").trim();
  // 旧载荷（无 click）或 legacy wav 面（不消费 click）→ 不显示开关，行为同现在。
  const clickAvailable = !legacyMode && typeof clickEnabled === "boolean";
  const [click, setClick] = useState<boolean>(clickEnabled === true);
  const [clickBusy, setClickBusy] = useState(false);
  const [clickError, setClickError] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<MaterialAuditionFailure | null>(null);
  const [ownSessionID, setOwnSessionID] = useState("");
  const [ownReceipt, setOwnReceipt] = useState<MaterialAuditionSession | null>(null);
  // 模块单例订阅：live.sessionID === ownSessionID 时本控件拥有在响会话
  // （SSR 需 getServerSnapshot——revision 是纯数，服务端/客户端取同一快照）
  useSyncExternalStore(subscribeMaterialAudition, materialAuditionRevision, materialAuditionRevision);
  const live = materialAuditionLive();
  const ownsLive = live !== null && live.sessionID === ownSessionID;
  const playing = ownsLive && live.status === "playing";
  const receipt = ownsLive ? live.session : ownReceipt;

  // FEAT-AUDITION-CLICK-TOGGLE-1：文档默认值（或切步换试听）→ 重置临时值；
  // 停止/播尽/被接管（playing→false）→ 开关回默认值（临时，不写文档）。
  useEffect(() => {
    setClick(clickEnabled === true);
  }, [clickEnabled]);
  useEffect(() => {
    if (playing) return;
    setClick(clickEnabled === true);
    setClickError("");
  }, [playing, clickEnabled]);

  // 端口快照 ref（注入缝透传：轮询与卸载收尾与播放同缝）
  const portsRef = useRef(ports);
  portsRef.current = ports;

  // B2-C ACTIVE-AUDITION-CONTEXT-1：回执 → 最近试听上下文。回调走 ref（父层重渲染
  // 不使轮询闭包失效）；模块单例始终发布（ProjectSurface 订阅面不依赖回调透传）。
  const activeAuditionCallbackRef = useRef(onActiveAudition);
  activeAuditionCallbackRef.current = onActiveAudition;
  const reportActiveAudition = (sessionID: string, session: MaterialAuditionSession, isPlaying: boolean): void => {
    const next = activeAuditionFromReceipt(sessionID, session, isPlaying);
    if (next) {
      publishActiveAuditionContext(next);
      activeAuditionCallbackRef.current?.(next);
      return;
    }
    // 停止回执缺定位真值（旧端点/形状漂移）：保留最后一条的轨/片段身份，只翻播放态。
    if (!isPlaying) {
      const last = activeAuditionContext();
      if (last && last.session_id === sessionID) {
        const stopped: ActiveAuditionContext = { ...last, is_playing: false };
        publishActiveAuditionContext(stopped);
        activeAuditionCallbackRef.current?.(stopped);
      }
    }
  };

  // 接线三态互斥（幂等）+ 卸载收尾（本会话仍在响 → fire-and-forget 停）
  const ownSessionRef = useRef("");
  ownSessionRef.current = ownSessionID;
  useEffect(() => {
    ensureMaterialAuditionMutexWiring();
    return () => {
      releaseMaterialAudition(ownSessionRef.current, portsRef.current);
    };
  }, []);

  // 播放态轮询收敛（500ms；仅本控件在响时轮询，停了即停轮）
  useEffect(() => {
    if (!playing) return;
    const timer = setInterval(() => {
      void refreshMaterialAuditionStatus(portsRef.current).then((result) => {
        if (!result.ok) {
          if (result.sessionID === ownSessionRef.current) {
            setFailure(result.failure);
          }
          return;
        }
        // B2-C：播放中 status 回执即可刷新（回执是播放态真值；播尽 → is_playing:false，
        // 保留最后一条试听轨上下文供「刚才那段」指示语使用）。
        const current = materialAuditionLive();
        if (current && current.sessionID === ownSessionRef.current) {
          reportActiveAudition(current.sessionID, current.session, current.status === "playing");
        }
      });
    }, 500);
    return () => clearInterval(timer);
  }, [playing]);

  const declaredRange =
    typeof startSeconds === "number" && Number.isFinite(startSeconds) && typeof durationSeconds === "number" && Number.isFinite(durationSeconds) && durationSeconds > 0
      ? { start: startSeconds, duration: durationSeconds }
      : null;

  const handlePlay = () => {
    if (busy || disabled || !playable) return;
    setBusy(true);
    setFailure(null);
    setClickError("");
    const rangeArgs = declaredRange ? { start_seconds: declaredRange.start, duration_seconds: declaredRange.duration } : {};
    // FIX-AUDITION-CLICK-PER-AUDITION-1：effective click 原样下发；FEAT-AUDITION-
    // CLICK-TOGGLE-1 起用本地临时值（播放中可切，停止回默认）。
    // legacy wav 面（成曲两版）不消费 click，保持旧请求形状。
    const clickArgs = clickAvailable ? { click } : {};
    // legacy 模式（成曲两版 s19 对照）走旧 510 wav 端点；课程材料试听走
    // play_ref（ref 解析真实源；audio_file_path 只是就绪位，不再下发）。
    const args = legacyMode
      ? ({ audio_file_path: audioFilePath, ...(materialID ? { material_id: materialID } : {}), ...rangeArgs } as unknown as Omit<CourseAuditionPlayArgs, "session_id">)
      : ({ ref: auditionRef, ...(materialID && materialID.trim() !== "" ? { material_id: materialID } : {}), ...rangeArgs, ...clickArgs } as Omit<CourseAuditionPlayArgs, "session_id">);
    const callPorts = legacyMode ? LEGACY_MATERIAL_ENDPOINT_PORTS : ports;
    void startMaterialAudition(args, callPorts).then((result) => {
      setBusy(false);
      if (result.ok) {
        setOwnSessionID(result.sessionID);
        setOwnReceipt(result.session);
        // B2-C：起播回执 → active audition（播放态取模块真值，不拿请求成功冒充在响）。
        const live = materialAuditionLive();
        reportActiveAudition(
          result.sessionID,
          result.session,
          live?.sessionID === result.sessionID && live.status === "playing"
        );
      } else {
        setOwnSessionID(result.sessionID);
        setOwnReceipt(null);
        setFailure(result.failure);
      }
    });
  };

  const handleStop = () => {
    if (busy) return;
    setBusy(true);
    void stopMaterialAuditionSession(ports).then((result) => {
      setBusy(false);
      if (!result.ok) {
        setFailure(result.failure);
        return;
      }
      // B2-C：停止成功 → 保留最后一条（is_playing:false）；空会话（本就无在响）不发。
      if (result.sessionID !== "") {
        reportActiveAudition(result.sessionID, result.session, false);
      }
    });
  };

  // 播放中切换：只发一条 set_click（不重启试听/不动 transport），成功才翻本地值；
  // 失败回退（本地保持旧值）并显示原因。未播放：只改本地值，下一次 play 携带。
  const handleToggleClick = () => {
    if (!clickAvailable || clickLocked || clickBusy || busy) return;
    const next = !click;
    setClickError("");
    if (!playing) {
      setClick(next);
      return;
    }
    setClickBusy(true);
    const applyClick = clickPort ?? defaultAuditionClickPort;
    void applyClick(next).then((result) => {
      setClickBusy(false);
      if (!result.ok) {
        setClickError(result.error || "节拍器切换失败");
        return; // 回退：本地仍是切换前的值
      }
      setClick(next);
    });
  };

  const range = receipt?.playback_range;
  const effectiveStart = range?.effective_start_seconds;
  const effectiveDuration = range?.effective_duration_seconds;
  const effectiveEnd =
    typeof effectiveStart === "number" && typeof effectiveDuration === "number" ? effectiveStart + effectiveDuration : null;
  const requestedStart = range?.requested_start_seconds;
  const requestedDuration = range?.requested_duration_seconds;
  const clipped = range?.clipped === true;
  const fileDuration = range?.file_duration_seconds;
  const interrupted = receipt?.interrupted_session_id ?? "";
  const displayTitle = title.trim() !== "" ? title.trim() : "材料试听";
  // 就绪位=payload audio_file_path（材料资产存在）；新端点另要求 ref 在场。
  const playable = audioFilePath.trim() !== "" && !disabled && (legacyMode || auditionRef !== "");
  const state = playing ? "playing" : ownsLive ? "stopped" : "idle";
  // 徽标区间：有内核 receipt → 实际区间（含 clipped 措辞）；无 receipt（预播）→
  // 声明区间（预播声明坐标，不冒充内核已裁剪结果）。
  const badgeRange =
    typeof effectiveStart === "number" && effectiveEnd !== null
      ? { start: effectiveStart, end: effectiveEnd, clipped }
      : declaredRange
        ? { start: declaredRange.start, end: declaredRange.start + declaredRange.duration, clipped: false }
        : null;

  return (
    <div
      className={["widget-audio", playing ? "playing" : "", playable ? "" : "unavailable"].filter(Boolean).join(" ")}
      data-material-audition={displayTitle}
      data-material-audition-face-id={faceID}
      data-material-audition-state={state}
      data-material-audition-busy={busy ? "true" : undefined}
      data-material-audition-session-id={ownSessionID !== "" ? ownSessionID : undefined}
      data-material-audition-ref={auditionRef !== "" ? auditionRef : undefined}
      data-material-audition-endpoint={legacyMode ? "legacy_wav" : "daw_material"}
      data-material-audition-requested={
        typeof requestedStart === "number" && typeof requestedDuration === "number"
          ? `${requestedStart}-${requestedStart + requestedDuration}`
          : declaredRange
            ? `${declaredRange.start}-${declaredRange.start + declaredRange.duration}`
            : undefined
      }
      data-material-audition-effective={
        typeof effectiveStart === "number" && effectiveEnd !== null ? `${effectiveStart}-${effectiveEnd}` : undefined
      }
      data-material-audition-clipped={range !== undefined ? (clipped ? "true" : "false") : undefined}
      data-material-audition-file-duration={typeof fileDuration === "number" ? String(fileDuration) : undefined}
      data-material-audition-interrupted={interrupted !== "" ? interrupted : undefined}
      data-material-audition-error={failure ? failure.code : undefined}
    >
      <div className="widget-audio-head">
        <span className="widget-audio-icon" aria-hidden="true">
          <svg viewBox="0 0 12 12" className="ic-play" data-material-audition-icon="true">
            <path d="M2.5 1.5 10.5 6 2.5 10.5Z" fill="currentColor" />
          </svg>
        </span>
        <span className="widget-audio-title" data-material-audition-title={displayTitle}>{displayTitle}</span>
        {clickAvailable ? (
          <button
            type="button"
            role="switch"
            aria-checked={click}
            aria-label={`节拍器（本试听）：${click ? "开" : "关"}${clickLocked ? "（本步固定）" : ""}`}
            className="widget-audio-expand"
            data-material-audition-click={click ? "on" : "off"}
            data-material-audition-click-toggle="true"
            data-material-audition-click-locked={clickLocked ? "true" : undefined}
            data-material-audition-click-busy={clickBusy ? "true" : undefined}
            disabled={clickLocked || clickBusy}
            onClick={handleToggleClick}
          >
            节拍器：{click ? "开" : "关"}（{clickLocked ? "本步固定" : "本试听"}）
          </button>
        ) : null}
        {badgeRange !== null && (
          <span className="widget-audio-hint" data-material-audition-range-badge="true">
            {badgeRange.clipped ? "实际区间 " : "区间 "}
            {formatTime(badgeRange.start)}–{formatTime(badgeRange.end)}
          </span>
        )}
        <span className="widget-audio-time" data-material-audition-file-badge={typeof fileDuration === "number" ? formatTime(fileDuration) : undefined}>
          {typeof fileDuration === "number" ? `文件 ${formatTime(fileDuration)}` : ""}
        </span>
      </div>
      <div className="widget-audio-body" data-material-audition-body="true">
        {playing ? (
          <button
            type="button"
            className="widget-audio-play"
            data-material-audition-stop-toggle="true"
            aria-label={`停止 ${displayTitle}`}
            disabled={busy}
            onClick={handleStop}
          >
            <svg viewBox="0 0 12 12" className="ic-pause" aria-hidden="true">
              <path d="M2.5 1.5h2.6v9H2.5zM6.9 1.5h2.6v9H6.9z" fill="currentColor" />
            </svg>
          </button>
        ) : (
          <button
            type="button"
            className="widget-audio-play"
            data-material-audition-play-toggle="true"
            aria-label={`播放 ${displayTitle}${declaredRange ? ` 区间 ${formatTime(declaredRange.start)}–${formatTime(declaredRange.start + declaredRange.duration)}` : ""}`}
            disabled={!playable || busy}
            onClick={handlePlay}
          >
            <svg viewBox="0 0 12 12" className="ic-play" aria-hidden="true">
              <path d="M2.5 1.5 10.5 6 2.5 10.5Z" fill="currentColor" />
            </svg>
          </button>
        )}
        <span className="widget-audio-time" data-material-audition-status={state}>
          {state === "playing" ? "DAW 轨试听中" : state === "stopped" ? "已停止" : busy ? "下发中…" : "待播放"}
        </span>
        {clipped && typeof requestedStart === "number" && typeof requestedDuration === "number" && effectiveEnd !== null && (
          <span className="widget-audio-hint" data-material-audition-clipped-note="true">
            请求 {formatTime(requestedStart)}–{formatTime(requestedStart + requestedDuration)}，越界裁剪到实际区间
          </span>
        )}
        {interrupted !== "" && (
          <span className="widget-audio-hint" data-material-audition-interrupted-note={interrupted}>
            已接管在响会话 {interrupted}
          </span>
        )}
        {!playable && (
          <span className="widget-audio-hint" data-material-audition-unavailable="true">
            {disabled ? "试听已停用" : legacyMode ? "材料文件路径未就绪" : "材料 ref/就绪位未就绪（课程试听按 ref 解析真实源）"}
          </span>
        )}
        {clickError && (
          <span className="widget-audio-hint" data-material-audition-click-error="true">
            切换失败：{clickError}
          </span>
        )}
        {failure && (
          <span className="widget-audio-hint" data-material-audition-error-note="true">
            试听失败（{failure.code}）：{failure.message}
          </span>
        )}
      </div>
    </div>
  );
}

function formatTime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "--:--";
  const total = Math.floor(seconds);
  const minutes = Math.floor(total / 60);
  return `${String(minutes).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}
