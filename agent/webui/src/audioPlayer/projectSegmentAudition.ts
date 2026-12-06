import { invokeAgent } from "../lib/api";
import { notifyTransportPlaybackStart } from "./playbackMutex";

// W06-PLAYER-AB-1（池序 456）：工程面选段试听——play_from_to v1（主管裁定 C2）。
//
// 内核无 play_from_to 命令（recon REPORT §1.4-A2），v1 用 transport_set_loop
// 模拟：set_loop(start,end) 自带副作用 looping=true + playhead 移到 start
// （TAS.cpp:696-697），随后 transport.play 起播，区间循环直到用户停/组件卸载。
//
// B3 副作用收敛（卡面强制项）：选段试听结束/组件卸载必须收敛循环态——
// stop = transport.stop + transport_clear_loop；converge（transport 已停时）
// = transport_clear_loop。收尾不 clear_loop 会把 looping 遗留给工程播放。
//
// B2 纪律：不拿命令回执推断播放态（seek/set_loop/play 回执无 is_playing，
// TAS.cpp:783-787）——armed 只表示「已下发」，真实播放态以 ui/state 键族
// 轮询（playbackMutex transport watcher，B4）为准。
//
// transport 循环区是全局单例状态，本模块 armed 状态同为单例（诚实反映内核）。
// 命令全部 RiskDirect mutates=false（catalog.go:1150-1151），不触发自由态守卫。

export type SegmentAuditionPorts = {
  setLoop: (startSeconds: number, endSeconds: number) => Promise<unknown>;
  play: () => Promise<unknown>;
  stop: () => Promise<unknown>;
  clearLoop: () => Promise<unknown>;
};

/** 内核 transport_set_loop 最小区间（TAS.cpp：<0.01s 报错） */
export const SEGMENT_MIN_SECONDS = 0.01;

export type SegmentAuditionResult =
  | { ok: true }
  | { ok: false; error: string };

function defaultSegmentPorts(): SegmentAuditionPorts {
  const invoke = async (tool: string, args: Record<string, unknown> = {}): Promise<unknown> => {
    const response = await invokeAgent({
      tool,
      args,
      source: "ask_vit_webui_audio_player",
      confirmed: true
    });
    if (response.status === "error") {
      throw new Error(typeof response.error === "string" && response.error.trim() !== "" ? response.error : `${tool} failed`);
    }
    return response;
  };
  return {
    setLoop: (start, end) => invoke("transport.set_loop", { start_seconds: start, end_seconds: end }),
    play: () => invoke("transport.play"),
    stop: () => invoke("transport.stop"),
    clearLoop: () => invoke("transport.clear_loop")
  };
}

let armed: { from: number; to: number } | null = null;

/** 选段循环是否在挂（已下发 set_loop 且未收敛） */
export function projectSegmentAuditionArmed(): { from: number; to: number } | null {
  return armed;
}

function resolvePorts(ports?: Partial<SegmentAuditionPorts>): SegmentAuditionPorts {
  const defaults = defaultSegmentPorts();
  return {
    setLoop: ports?.setLoop ?? defaults.setLoop,
    play: ports?.play ?? defaults.play,
    stop: ports?.stop ?? defaults.stop,
    clearLoop: ports?.clearLoop ?? defaults.clearLoop
  };
}

/** 校验并规范化区间（非法输入拒绝、不发命令——fail-honest） */
export function normalizeSegmentRange(from: number, to: number): { from: number; to: number } | { error: string } {
  if (!Number.isFinite(from) || !Number.isFinite(to)) return { error: "选段区间必须为有限数值" };
  if (from < 0) return { error: "选段起点不能为负" };
  if (to <= from) return { error: "选段终点必须大于起点" };
  if (to - from < SEGMENT_MIN_SECONDS) return { error: `选段区间过短（<${SEGMENT_MIN_SECONDS}s，内核拒收）` };
  return { from, to };
}

/**
 * 启动工程面选段试听：set_loop → play → 通知互斥（transport 面启动，
 * 立即停 browser 面——不等 400ms 轮询，切面不双响）。
 * 失败（命令回执 error/网络异常）→ {ok:false}，armed 不置位。
 */
export async function startProjectSegmentAudition(
  from: number,
  to: number,
  ports?: Partial<SegmentAuditionPorts>
): Promise<SegmentAuditionResult> {
  const range = normalizeSegmentRange(from, to);
  if ("error" in range) return { ok: false, error: range.error };
  const resolved = resolvePorts(ports);
  try {
    await resolved.setLoop(range.from, range.to);
    await resolved.play();
  } catch (error) {
    return { ok: false, error: error instanceof Error ? error.message : String(error) };
  }
  armed = { from: range.from, to: range.to };
  notifyTransportPlaybackStart();
  return { ok: true };
}

/**
 * 停止选段试听：transport.stop + transport_clear_loop（B3 强制收敛）。
 * 未挂起时无命令出账（不空触内核）。幂等。
 */
export async function stopProjectSegmentAudition(ports?: Partial<SegmentAuditionPorts>): Promise<SegmentAuditionResult> {
  if (!armed) return { ok: true };
  const range = armed;
  armed = null;
  const resolved = resolvePorts(ports);
  try {
    await resolved.stop();
    await resolved.clearLoop();
  } catch (error) {
    // 收敛失败不回滚 armed=null：重发 clear_loop 属幂等，真栈腿以内核回执断言
    return { ok: false, error: `选段试听停止未完整收敛（range ${range.from}-${range.to}）：${error instanceof Error ? error.message : String(error)}` };
  }
  return { ok: true };
}

/**
 * 循环态收敛（transport 已在停/停中）：只发 transport_clear_loop，不动 transport。
 * 未挂起时空操作。供互斥层 transport 停止路径（defaultPorts.stopTransport /
 * convergeLoop 端口）调用——B3：切面停 transport 不能遗留 looping。
 */
export async function convergeProjectSegmentLoopIfArmed(ports?: Partial<SegmentAuditionPorts>): Promise<SegmentAuditionResult> {
  if (!armed) return { ok: true };
  armed = null;
  const resolved = resolvePorts(ports);
  try {
    await resolved.clearLoop();
  } catch (error) {
    return { ok: false, error: `循环态收敛失败（clear_loop）：${error instanceof Error ? error.message : String(error)}` };
  }
  return { ok: true };
}

/** 组件卸载收尾（B3）：fire-and-forget 强制收敛，异常吞掉不抛进卸载流程。 */
export function releaseProjectSegmentAudition(ports?: Partial<SegmentAuditionPorts>): void {
  void stopProjectSegmentAudition(ports).catch(() => {
    // 卸载收尾失败不阻断 React 卸载；真栈腿以内核 looping 态断言兜底
  });
}
