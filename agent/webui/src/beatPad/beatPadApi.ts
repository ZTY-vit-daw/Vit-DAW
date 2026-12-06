// W07-BEATPAD-1 + 525 BEATPAD-KERNEL-METRONOME-1：beatPad → agent 命令面缝
// （唯一出网面）。
// 链路：webui → /agent/invoke（invokeAgent，lib/api 生产缝）→ harness → 内核。
// - set_tempo（W07 先例）：内核 CommandDispatcher handleSetTempo：bpm>0 数值校验，
//   写 tempo[0]，显式 markAsChanged+autoPersist。回执 {status:"ok", message, bpm}。
// - set_click（525）：内核 TransportAudioService handleSetClick：enabled 必须
//   boolean（fail-closed），写 edit.clickTrackEnabled；回执=buildTransportReply
//   （含 click_track_enabled 回显）。catalog 档位=RiskDirect 免确认直发。
// - get_project_state（525 只读刷新）：回执经 529 shadow Summary 白名单透传
//   music_context（tempo_bpm/time_signature/time_signatures/click_track_enabled，
//   缺失键不出现）。拍号显示与节拍器初态读回的唯一刷新缝（复挂载/窗口聚焦）。
// 回读核对：set_tempo 比对 bpm、set_click 比对 click_track_enabled——回显与
// 所发值一致才面显成功（fail-honest，不一致不假报）。
// 结果事件回调：消费端接口（onResult 监听器）——471 起 BeatPadRhythmCard 订阅
// 反馈位；525 增 click 两态事件。

import { invokeAgent } from "../lib/api";
import type { AgentInvokeResponse, JsonRecord } from "../types";
import { parseMusicContext, type ProjectMusicContext } from "./musicContext";

/** invoke 注入缝（测试用）；生产走 lib/api invokeAgent（/agent/invoke 生产缝）。 */
export type BeatPadInvokeFn = (payload: {
  tool?: string;
  args?: JsonRecord;
  confirmed?: boolean;
  source?: string;
}) => Promise<AgentInvokeResponse>;

/** 应用速度结果（fail-honest：回读不一致/出错都走 ok:false，不假报成功）。 */
export type ApplyTempoResult =
  | { ok: true; bpm: number }
  | { ok: false; error: string };

/** 节拍器开关结果（fail-honest：回执缺回显/不一致/出错都走 ok:false）。 */
export type SetClickResult =
  | { ok: true; enabled: boolean }
  | { ok: false; error: string };

/** music_context 只读刷新结果（ok 面 context 键可含 null=该键未披露，fail-honest）。 */
export type MusicContextFetchResult =
  | { ok: true; context: ProjectMusicContext }
  | { ok: false; error: string };

/** beatPad 结果事件（消费端订阅用）。 */
export type BeatPadResultEvent =
  | { kind: "tempo_applied"; bpm: number }
  | { kind: "tempo_apply_failed"; bpm: number; error: string }
  | { kind: "click_applied"; enabled: boolean }
  | { kind: "click_apply_failed"; enabled: boolean; error: string };

/** 结果事件监听器（消费端接口；默认无监听）。 */
export type BeatPadResultListener = (event: BeatPadResultEvent) => void;

/** 回读容差：内核以 double 回显 bpm，浮点容差 0.01 BPM。 */
const READBACK_TOLERANCE_BPM = 0.01;

function asNumber(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

/**
 * applyTempo：/agent/invoke set_tempo 直发（免确认档）+ 回执回读核对。
 * bpm 须为有限正数（fail-fast；tap 估计已限幅，这里是最后一道门）。
 */
export async function applyTempo(
  invoke: BeatPadInvokeFn,
  bpm: number,
  options: { onResult?: BeatPadResultListener; source?: string } = {}
): Promise<ApplyTempoResult> {
  if (!Number.isFinite(bpm) || bpm <= 0) {
    const error = `bpm 不可用（${bpm}）——应用速度需有限正数`;
    options.onResult?.({ kind: "tempo_apply_failed", bpm, error });
    return { ok: false, error };
  }
  const emit = options.onResult;
  try {
    const response = await invoke({
      tool: "set_tempo",
      args: { bpm },
      confirmed: true,
      source: options.source ?? "ask_vit_webui_beatpad"
    });
    if ((response.status ?? "") !== "ok") {
      const error = response.error || `set_tempo 状态异常（${response.status || "unknown"}）`;
      emit?.({ kind: "tempo_apply_failed", bpm, error });
      return { ok: false, error };
    }
    const result = (response.result ?? {}) as JsonRecord;
    const echoed = asNumber(result.bpm);
    if (echoed === null) {
      const error = "set_tempo 回执未回显 bpm——回读不可用，不面显成功";
      emit?.({ kind: "tempo_apply_failed", bpm, error });
      return { ok: false, error };
    }
    if (Math.abs(echoed - bpm) > READBACK_TOLERANCE_BPM) {
      const error = `回读不一致（发送 ${bpm}，回执 ${echoed}）——不面显成功`;
      emit?.({ kind: "tempo_apply_failed", bpm, error });
      return { ok: false, error };
    }
    emit?.({ kind: "tempo_applied", bpm: echoed });
    return { ok: true, bpm: echoed };
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    emit?.({ kind: "tempo_apply_failed", bpm, error: message });
    return { ok: false, error: message };
  }
}

/**
 * setClick：/agent/invoke set_click 直发（RiskDirect 免确认档）+ 回执回读核对。
 * 内核 handleSetClick 语义：enabled 必须 boolean（fail-closed），回执为
 * buildTransportReply（含 click_track_enabled 回显）——回显与所发值一致才面显
 * 成功（fail-honest）。
 */
export async function setClick(
  invoke: BeatPadInvokeFn,
  enabled: boolean,
  options: { onResult?: BeatPadResultListener; source?: string } = {}
): Promise<SetClickResult> {
  if (typeof enabled !== "boolean") {
    const error = `enabled 不可用（${String(enabled)}）——节拍器开关需 boolean`;
    options.onResult?.({ kind: "click_apply_failed", enabled: false, error });
    return { ok: false, error };
  }
  const emit = options.onResult;
  try {
    const response = await invoke({
      tool: "set_click",
      args: { enabled },
      confirmed: true,
      source: options.source ?? "ask_vit_webui_beatpad"
    });
    if ((response.status ?? "") !== "ok") {
      const error = response.error || `set_click 状态异常（${response.status || "unknown"}）`;
      emit?.({ kind: "click_apply_failed", enabled, error });
      return { ok: false, error };
    }
    const result = (response.result ?? {}) as JsonRecord;
    const echoed = result.click_track_enabled;
    if (typeof echoed !== "boolean") {
      const error = "set_click 回执未回显 click_track_enabled——回读不可用，不面显成功";
      emit?.({ kind: "click_apply_failed", enabled, error });
      return { ok: false, error };
    }
    if (echoed !== enabled) {
      const error = `回读不一致（发送 ${enabled}，回执 ${echoed}）——不面显成功`;
      emit?.({ kind: "click_apply_failed", enabled, error });
      return { ok: false, error };
    }
    emit?.({ kind: "click_applied", enabled: echoed });
    return { ok: true, enabled: echoed };
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    emit?.({ kind: "click_apply_failed", enabled, error: message });
    return { ok: false, error: message };
  }
}

/**
 * fetchMusicContext：/agent/invoke get_project_state 只读刷新（复挂载/窗口聚焦
 * 一致性缝）。回执 music_context 经 529 白名单透传——请求失败走 ok:false；
 * 请求成功但键缺席/非法 → context 对应键为 null（fail-honest 不可用，不编造）。
 */
export async function fetchMusicContext(
  invoke: BeatPadInvokeFn,
  options: { source?: string } = {}
): Promise<MusicContextFetchResult> {
  try {
    const response = await invoke({
      tool: "get_project_state",
      args: {},
      confirmed: true,
      source: options.source ?? "ask_vit_webui_beatpad"
    });
    if ((response.status ?? "") !== "ok") {
      const error = response.error || `get_project_state 状态异常（${response.status || "unknown"}）`;
      return { ok: false, error };
    }
    return { ok: true, context: parseMusicContext(response.result) };
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    return { ok: false, error: message };
  }
}
