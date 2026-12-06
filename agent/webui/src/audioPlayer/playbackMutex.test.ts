import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  acquireBrowserFace,
  activeBrowserFaceID,
  browserFaceNonce,
  clearPlaybackMutexPorts,
  configurePlaybackMutex,
  notifyAuditionPlaybackStart,
  notifyBrowserPlaybackStart,
  notifyTransportPlaybackStart,
  registerAuditionSessionProvider,
  releaseBrowserFace,
  resetPlaybackMutexForTests,
  subscribePlaybackMutex,
  type PlaybackMutexEvent
} from "./playbackMutex";

// W06-PLAYER-AB-1（456）验收锚点：互斥逻辑单测——「切面调 stop」断言（卡面验收项）。
// 全部以注入端口 spy 断言，零网络、零 DOM（pauseBrowserElements 注入 spy）。

function flushAsync(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, 0));
}

describe("C1 方向 1：browser 面切入 → transport.stop + audition.stop", () => {
  beforeEach(() => resetPlaybackMutexForTests());

  it("browser 切入时调 stopTransport，并以 activeAuditionSessionID 提供的会话 id 调 stopAudition", async () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    configurePlaybackMutex({
      stopTransport,
      stopAudition,
      activeAuditionSessionID: () => "audition-1"
    });
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopTransport).toHaveBeenCalledTimes(1);
    expect(stopAudition).toHaveBeenCalledTimes(1);
    expect(stopAudition).toHaveBeenCalledWith("audition-1");
  });

  it("无活动 audition 会话（空串）时不发 audition.stop，transport.stop 照发", async () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    configurePlaybackMutex({
      stopTransport,
      stopAudition,
      activeAuditionSessionID: () => ""
    });
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopTransport).toHaveBeenCalledTimes(1);
    expect(stopAudition).not.toHaveBeenCalled();
  });

  it("未注册 activeAuditionSessionID 端口（audition 属主不在场）时只停 transport", async () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    configurePlaybackMutex({ stopTransport, stopAudition });
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopTransport).toHaveBeenCalledTimes(1);
    expect(stopAudition).not.toHaveBeenCalled();
  });

  it("端口异常被吞：stopTransport/stopAudition 抛错不阻断切入（浏览器面继续出声）", async () => {
    configurePlaybackMutex({
      stopTransport: () => {
        throw new Error("stack unreachable");
      },
      stopAudition: () => Promise.reject(new Error("audition endpoint down")),
      activeAuditionSessionID: () => "audition-1"
    });
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(activeBrowserFaceID()).toBe("file-1");
  });

  it("compare 切入（skipDomCatchAll）跳过 DOM 兜底；文件播放切入执行 DOM 兜底并排除自身", () => {
    const pauseBrowserElements = vi.fn();
    configurePlaybackMutex({ pauseBrowserElements });
    notifyBrowserPlaybackStart("compare:c1:a", { skipDomCatchAll: true });
    expect(pauseBrowserElements).not.toHaveBeenCalled();
    notifyBrowserPlaybackStart("file-1");
    expect(pauseBrowserElements).toHaveBeenCalledTimes(1);
    expect(pauseBrowserElements).toHaveBeenCalledWith("file-1");
  });
});

describe("全局单监听 nonce（pauseNonce 机制扩为全局）", () => {
  beforeEach(() => resetPlaybackMutexForTests());

  it("browser 切入：其它已注册实例 nonce+1，自身 nonce 不变", () => {
    const releaseA = acquireBrowserFace("a");
    const releaseB = acquireBrowserFace("b");
    expect(browserFaceNonce("a")).toBe(0);
    expect(browserFaceNonce("b")).toBe(0);
    notifyBrowserPlaybackStart("a");
    expect(browserFaceNonce("b")).toBe(1);
    expect(browserFaceNonce("a")).toBe(0);
    releaseA();
    releaseB();
  });

  it("transport 启动：全部注册实例 nonce+1 + DOM 兜底暂停；不发 transport/audition 停止命令", () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    const pauseBrowserElements = vi.fn();
    configurePlaybackMutex({ stopTransport, stopAudition, pauseBrowserElements });
    acquireBrowserFace("a");
    acquireBrowserFace("b");
    notifyTransportPlaybackStart();
    expect(browserFaceNonce("a")).toBe(1);
    expect(browserFaceNonce("b")).toBe(1);
    expect(pauseBrowserElements).toHaveBeenCalledTimes(1);
    expect(pauseBrowserElements.mock.calls[0]).toHaveLength(0);
    // transport↔audition 互斥归内核预览平面（recon §1.3），webui 不重复发停
    expect(stopTransport).not.toHaveBeenCalled();
    expect(stopAudition).not.toHaveBeenCalled();
  });

  it("audition 启动：停 browser 面；不发 transport/audition 停止命令（内核原生互斥）", () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    const pauseBrowserElements = vi.fn();
    configurePlaybackMutex({ stopTransport, stopAudition, pauseBrowserElements });
    acquireBrowserFace("a");
    notifyAuditionPlaybackStart("audition-1");
    expect(browserFaceNonce("a")).toBe(1);
    expect(pauseBrowserElements).toHaveBeenCalledTimes(1);
    expect(stopTransport).not.toHaveBeenCalled();
    expect(stopAudition).not.toHaveBeenCalled();
  });

  it("卸载撤册清活动实例；nonce 表保留（重挂载不重置计数）", () => {
    const release = acquireBrowserFace("a");
    notifyBrowserPlaybackStart("a");
    expect(activeBrowserFaceID()).toBe("a");
    release();
    expect(activeBrowserFaceID()).toBe("");
    expect(browserFaceNonce("a")).toBe(0);
  });
});

describe("audition 面逐卡会话提供者（AuditionJudgeCard 注册缝）", () => {
  beforeEach(() => resetPlaybackMutexForTests());

  it("browser 切入：提供者报出活动会话 → 以其 id 调 stopAudition", async () => {
    const stopAudition = vi.fn();
    configurePlaybackMutex({ stopAudition });
    const unregister = registerAuditionSessionProvider(() => "audition-9");
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopAudition).toHaveBeenCalledWith("audition-9");
    unregister();
  });

  it("提供者报空串 → 跳过 audition.stop；提供者异常按空串处理", async () => {
    const stopAudition = vi.fn();
    configurePlaybackMutex({ stopAudition });
    const unregisterEmpty = registerAuditionSessionProvider(() => "");
    const unregisterThrow = registerAuditionSessionProvider(() => {
      throw new Error("stale card");
    });
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopAudition).not.toHaveBeenCalled();
    unregisterEmpty();
    unregisterThrow();
  });

  it("撤册后提供者不再参与；多提供者取首个非空", async () => {
    const stopAudition = vi.fn();
    configurePlaybackMutex({ stopAudition });
    const unregisterA = registerAuditionSessionProvider(() => "audition-a");
    const unregisterB = registerAuditionSessionProvider(() => "audition-b");
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopAudition).toHaveBeenCalledWith("audition-a");
    stopAudition.mockClear();
    unregisterA();
    notifyBrowserPlaybackStart("file-2");
    await flushAsync();
    expect(stopAudition).toHaveBeenCalledWith("audition-b");
    stopAudition.mockClear();
    unregisterB();
    notifyBrowserPlaybackStart("file-3");
    await flushAsync();
    expect(stopAudition).not.toHaveBeenCalled();
  });
});

describe("事件流（可观测性）与端口清理", () => {
  beforeEach(() => resetPlaybackMutexForTests());

  it("notify 序列产出对应事件（browser_start/transport_start/audition_start/browser_stop）", () => {
    const events: PlaybackMutexEvent[] = [];
    const unsubscribe = subscribePlaybackMutex((event) => events.push(event));
    acquireBrowserFace("a");
    notifyBrowserPlaybackStart("a");
    notifyTransportPlaybackStart();
    notifyAuditionPlaybackStart("audition-1");
    unsubscribe();
    notifyTransportPlaybackStart();
    const kinds = events.map((event) => event.kind);
    expect(kinds).toEqual(["browser_start", "transport_start", "browser_stop", "audition_start", "browser_stop"]);
  });

  it("clearPlaybackMutexPorts 撤册指定端口（audition 属主卸载）", async () => {
    const stopTransport = vi.fn();
    const stopAudition = vi.fn();
    configurePlaybackMutex({ stopTransport, stopAudition, activeAuditionSessionID: () => "audition-1" });
    clearPlaybackMutexPorts(["activeAuditionSessionID"]);
    notifyBrowserPlaybackStart("file-1");
    await flushAsync();
    expect(stopTransport).toHaveBeenCalledTimes(1);
    expect(stopAudition).not.toHaveBeenCalled();
  });
});
