import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  SEGMENT_MIN_SECONDS,
  convergeProjectSegmentLoopIfArmed,
  normalizeSegmentRange,
  projectSegmentAuditionArmed,
  releaseProjectSegmentAudition,
  startProjectSegmentAudition,
  stopProjectSegmentAudition,
  type SegmentAuditionPorts
} from "./projectSegmentAudition";
import {
  configurePlaybackMutex,
  notifyTransportPlaybackStart,
  resetPlaybackMutexForTests,
  subscribePlaybackMutex
} from "./playbackMutex";

// W06-PLAYER-AB-1（456）：工程面选段试听（C2 v1）单测——命令序列与 B3 强制收敛。
// 全部注入端口 spy，零网络；模块 armed 单例在 afterEach 复位。

function makePorts(log: string[], opts: { failStop?: boolean; failSetLoop?: boolean } = {}): SegmentAuditionPorts {
  return {
    setLoop: vi.fn(async (start: number, end: number) => {
      if (opts.failSetLoop) throw new Error("set_loop rejected");
      log.push(`set_loop:${start}-${end}`);
    }),
    play: vi.fn(async () => {
      log.push("play");
    }),
    stop: vi.fn(async () => {
      if (opts.failStop) throw new Error("stop failed");
      log.push("stop");
    }),
    clearLoop: vi.fn(async () => {
      log.push("clear_loop");
    })
  };
}

describe("区间校验（fail-honest，非法输入零命令出账）", () => {
  it("合法区间原样通过", () => {
    expect(normalizeSegmentRange(0.5, 2)).toEqual({ from: 0.5, to: 2 });
  });

  it("终点≤起点 / 非有限 / 负起点 / 小于内核最小区间 → 拒绝", () => {
    expect(normalizeSegmentRange(2, 1)).toHaveProperty("error");
    expect(normalizeSegmentRange(Number.NaN, 1)).toHaveProperty("error");
    expect(normalizeSegmentRange(-0.5, 1)).toHaveProperty("error");
    expect(normalizeSegmentRange(1, 1 + SEGMENT_MIN_SECONDS / 2)).toHaveProperty("error");
    expect(normalizeSegmentRange(1, 1)).toHaveProperty("error");
  });
});

describe("start：set_loop → play → armed → 通知 transport 面（C1）", () => {
  beforeEach(() => resetPlaybackMutexForTests());
  afterEach(async () => {
    // 复位模块 armed 单例（注入端口，避免任何默认端口网络出账）
    await stopProjectSegmentAudition(makePorts([]));
    resetPlaybackMutexForTests();
  });

  it("按序下发 set_loop/play，置位 armed，并发出 transport_start（立即停 browser 面）", async () => {
    const log: string[] = [];
    const ports = makePorts(log);
    const mutexEvents: string[] = [];
    const unsubscribe = subscribePlaybackMutex((event) => mutexEvents.push(event.kind));
    const result = await startProjectSegmentAudition(1, 4, ports);
    unsubscribe();
    expect(result).toEqual({ ok: true });
    expect(log).toEqual(["set_loop:1-4", "play"]);
    expect(projectSegmentAuditionArmed()).toEqual({ from: 1, to: 4 });
    expect(mutexEvents).toContain("transport_start");
  });

  it("非法区间 → ok:false，零命令出账，armed 不置位", async () => {
    const log: string[] = [];
    const result = await startProjectSegmentAudition(4, 1, makePorts(log));
    expect(result.ok).toBe(false);
    expect(log).toEqual([]);
    expect(projectSegmentAuditionArmed()).toBeNull();
  });

  it("set_loop 失败 → ok:false 不置 armed（B2：不冒充播放态）", async () => {
    const log: string[] = [];
    const result = await startProjectSegmentAudition(1, 4, makePorts(log, { failSetLoop: true }));
    expect(result.ok).toBe(false);
    expect(projectSegmentAuditionArmed()).toBeNull();
    expect(log).toEqual([]);
  });
});

describe("stop / converge：B3 强制收敛循环态", () => {
  beforeEach(() => resetPlaybackMutexForTests());
  afterEach(() => resetPlaybackMutexForTests());

  it("stop：transport.stop → transport_clear_loop，armed 清除；幂等（未挂起零命令）", async () => {
    const log: string[] = [];
    const ports = makePorts(log);
    await startProjectSegmentAudition(1, 4, ports);
    log.length = 0;
    const result = await stopProjectSegmentAudition(ports);
    expect(result).toEqual({ ok: true });
    expect(log).toEqual(["stop", "clear_loop"]);
    expect(projectSegmentAuditionArmed()).toBeNull();
    const second = await stopProjectSegmentAudition(ports);
    expect(second).toEqual({ ok: true });
    expect(log).toEqual(["stop", "clear_loop"]);
  });

  it("converge：transport 已停路径只发 clear_loop，不动 transport", async () => {
    const log: string[] = [];
    const ports = makePorts(log);
    await startProjectSegmentAudition(0.5, 2.5, ports);
    log.length = 0;
    const result = await convergeProjectSegmentLoopIfArmed(ports);
    expect(result).toEqual({ ok: true });
    expect(log).toEqual(["clear_loop"]);
    expect(projectSegmentAuditionArmed()).toBeNull();
  });

  it("stop 命令失败 → ok:false 但 armed 已清（重发收敛属幂等，不静默改写成功）", async () => {
    const log: string[] = [];
    await startProjectSegmentAudition(1, 4, makePorts(log));
    const result = await stopProjectSegmentAudition(makePorts(log, { failStop: true }));
    expect(result.ok).toBe(false);
    expect(projectSegmentAuditionArmed()).toBeNull();
  });

  it("release（卸载收尾）：挂起时收敛、未挂起时零命令，且不抛进卸载流程", async () => {
    const log: string[] = [];
    const ports = makePorts(log);
    await startProjectSegmentAudition(1, 4, ports);
    log.length = 0;
    expect(() => releaseProjectSegmentAudition(ports)).not.toThrow();
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(log).toEqual(["stop", "clear_loop"]);
    expect(projectSegmentAuditionArmed()).toBeNull();
  });
});

describe("互斥联动（notifyTransportPlaybackStart 消费方）", () => {
  beforeEach(() => resetPlaybackMutexForTests());
  afterEach(() => resetPlaybackMutexForTests());

  it("transport watcher 观测点：notifyTransportPlaybackStart 可独立触发（watcher 桥接面）", () => {
    const pauseBrowserElements = vi.fn();
    const stopTransport = vi.fn();
    // 模拟互斥层端口在场（默认端口由 defaultPorts 注入；此处注入 spy 验证联动）
    configurePlaybackMutex({ pauseBrowserElements, stopTransport });
    notifyTransportPlaybackStart();
    expect(pauseBrowserElements).toHaveBeenCalledTimes(1);
    expect(stopTransport).not.toHaveBeenCalled();
  });
});
