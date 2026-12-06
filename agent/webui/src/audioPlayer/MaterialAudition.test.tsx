// @vitest-environment jsdom
// FEAT-AUDITION-CLICK-TOGGLE-1：试听卡节拍器手动开关。
//
// 口径（用户 2026-12-06 裁定）：
//   1) 初值=本试听 effective click（装配层已算好）；
//   2) 播放中切换 → 立即经 /agent/invoke set_click 改内核 click，不重启试听、
//      不打断 transport；失败回退开关并显示原因；
//   3) 未播放时切换 → 只改本地状态，下一次 play 请求携带新值；
//   4) 停止/播尽/被接管 → 开关回本试听文档默认值（临时，不写文档）；
//   5) click_locked（节点 locks 含 metronome）→ 开关禁用、显示「本步固定」、零命令；
//   6) 旧载荷无 click/click_locked → 不显示开关。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { resetMaterialAuditionForTests } from "./lessonMaterialAudition";

// 默认端口走 lib/api invokeAgent（/agent/invoke 生产缝）：mock 掉以验证组件未注入
// clickPort 时确实调到同一条缝（不新开端点）。
const { invokeAgentMock } = vi.hoisted(() => ({ invokeAgentMock: vi.fn() }));
vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return { ...actual, invokeAgent: (...args: unknown[]) => invokeAgentMock(...args) };
});

import { MaterialAudition, activeAuditionContext, activeAuditionFromReceipt, applyAuditionClick, resetActiveAuditionContextForTests } from "./MaterialAudition";
import type { CourseAuditionPlayArgs, MaterialAuditionReply, MaterialAuditionSession } from "../lib/api";
import type { ActiveAuditionContext, AgentInvokeRequest, AgentInvokeResponse } from "../types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

type ClickPort = (enabled: boolean) => Promise<{ ok: true } | { ok: false; error: string }>;

type Ports = {
  play: ReturnType<typeof vi.fn>;
  stop: ReturnType<typeof vi.fn>;
  status: ReturnType<typeof vi.fn>;
};

function makePorts(): Ports {
  return {
    play: vi.fn(async () => ({ status: "ok", session: { status: "playing" } }) as MaterialAuditionReply),
    stop: vi.fn(async () => ({ status: "ok", session: { status: "stopped" } }) as MaterialAuditionReply),
    status: vi.fn(async () => ({ status: "ok", session: { status: "playing" } }) as MaterialAuditionReply)
  };
}

function okClickPort(): ReturnType<typeof vi.fn> {
  return vi.fn(async () => ({ ok: true }) as const);
}

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

let mounted: Array<{ root: Root; container: HTMLElement }> = [];
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
  invokeAgentMock.mockReset();
  resetMaterialAuditionForTests();
  resetActiveAuditionContextForTests();
});

type AuditionProps = {
  clickEnabled?: boolean;
  clickLocked?: boolean;
  clickPort?: ClickPort;
  ports?: Ports;
  onActiveAudition?: (audition: ActiveAuditionContext) => void;
};

function audition(props: AuditionProps = {}) {
  const ports = props.ports ?? makePorts();
  const pair = mount(
    createElement(MaterialAudition, {
      title: "讲解试听（第 1–4 小节）",
      audioFilePath: "D:/assets/mat.wav",
      materialID: "pitch-repeat-v2",
      clickEnabled: props.clickEnabled,
      clickLocked: props.clickLocked,
      clickPort: props.clickPort,
      ports,
      onActiveAudition: props.onActiveAudition
    })
  );
  mounted.push(pair);
  return { ...pair, ports };
}

async function flush(times = 5): Promise<void> {
  for (let i = 0; i < times; i += 1) {
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
  }
}

function fireClick(el: HTMLElement | null): void {
  if (!el) throw new Error("click target missing");
  act(() => {
    el.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
}

function toggleOf(container: HTMLElement): HTMLButtonElement | null {
  return container.querySelector<HTMLButtonElement>("[data-material-audition-click-toggle]");
}

function playOf(container: HTMLElement): HTMLButtonElement | null {
  return container.querySelector<HTMLButtonElement>("[data-material-audition-play-toggle]");
}

function stopOf(container: HTMLElement): HTMLButtonElement | null {
  return container.querySelector<HTMLButtonElement>("[data-material-audition-stop-toggle]");
}

function playArgs(ports: Ports): CourseAuditionPlayArgs {
  const call = ports.play.mock.calls.at(-1)?.[0] as CourseAuditionPlayArgs | undefined;
  if (!call) throw new Error("play 端口未被调用");
  return call;
}

// ---- 纯函数：/agent/invoke set_click 形状 + 回读核对 ----

function invokeStub(echo: (enabled: boolean) => unknown, status = "ok"): { invoke: (payload: AgentInvokeRequest) => Promise<AgentInvokeResponse>; calls: AgentInvokeRequest[] } {
  const calls: AgentInvokeRequest[] = [];
  const invoke = async (payload: AgentInvokeRequest): Promise<AgentInvokeResponse> => {
    calls.push(payload);
    const enabled = Boolean((payload.args as Record<string, unknown> | undefined)?.enabled);
    return { status, result: { click_track_enabled: echo(enabled) } };
  };
  return { invoke, calls };
}

describe("applyAuditionClick（/agent/invoke set_click 缝）", () => {
  it("发送 tool=set_click + enabled + confirmed + source，并核对 click_track_enabled 回读", async () => {
    const stub = invokeStub((enabled) => enabled);
    const result = await applyAuditionClick(stub.invoke, false);
    expect(result).toEqual({ ok: true });
    expect(stub.calls).toEqual([
      { tool: "set_click", args: { enabled: false }, confirmed: true, source: "ask_vit_webui_lesson_audition" }
    ]);
  });

  it("回读不一致 → ok:false（不显示成功，调用侧回退开关）", async () => {
    const stub = invokeStub(() => true); // 发 false 却回 true
    const result = await applyAuditionClick(stub.invoke, false);
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.error).toContain("回读不一致");
  });

  it("回执缺 click_track_enabled → ok:false（fail-honest）", async () => {
    const { invoke, calls } = invokeStub(() => undefined);
    const result = await applyAuditionClick(invoke, true);
    expect(calls).toHaveLength(1);
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.error).toContain("click_track_enabled");
  });

  it("状态非 ok → ok:false 带原因", async () => {
    const stub = invokeStub((enabled) => enabled, "error");
    const result = await applyAuditionClick(stub.invoke, true);
    expect(result.ok).toBe(false);
  });
});

// ---- 组件：开关状态机 ----

describe("MaterialAudition 节拍器开关", () => {
  it("初值=effective click：开 → role=switch/aria-checked=true；关 → false", () => {
    const on = audition({ clickEnabled: true, clickPort: okClickPort() });
    const onToggle = toggleOf(on.container)!;
    expect(onToggle.getAttribute("role")).toBe("switch");
    expect(onToggle.getAttribute("aria-checked")).toBe("true");
    expect(onToggle.getAttribute("data-material-audition-click")).toBe("on");
    expect(onToggle.textContent).toBe("节拍器：开（本试听）");
    expect(onToggle.disabled).toBe(false);

    resetMaterialAuditionForTests();
    const off = audition({ clickEnabled: false, clickPort: okClickPort() });
    const offToggle = toggleOf(off.container)!;
    expect(offToggle.getAttribute("aria-checked")).toBe("false");
    expect(offToggle.textContent).toBe("节拍器：关（本试听）");
  });

  it("未播放时切换只改本地：不调 invoke，下一次 play 请求携带新值", async () => {
    const clickPort = okClickPort();
    const { container, ports } = audition({ clickEnabled: true, clickPort });
    fireClick(toggleOf(container));
    await flush();
    expect(clickPort).not.toHaveBeenCalled();
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
    await act(async () => {
      playOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(playArgs(ports).click).toBe(false);
  });

  it("播放中切换立即 invoke 且不重播/不打断 transport", async () => {
    const clickPort = okClickPort();
    const { container, ports } = audition({ clickEnabled: true, clickPort });
    await act(async () => {
      playOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(ports.play).toHaveBeenCalledTimes(1);
    fireClick(toggleOf(container));
    await flush();
    expect(clickPort).toHaveBeenCalledWith(false);
    expect(clickPort).toHaveBeenCalledTimes(1);
    expect(ports.play).toHaveBeenCalledTimes(1); // 不重启试听
    expect(ports.stop).not.toHaveBeenCalled(); // 不打断 transport
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
  });

  it("播放中切换失败：回退开关并显示原因", async () => {
    const clickPort = vi.fn(async () => ({ ok: false, error: "内核拒绝 set_click" }) as const);
    const { container } = audition({ clickEnabled: true, clickPort });
    await act(async () => {
      playOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    fireClick(toggleOf(container));
    await flush();
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("true"); // 回退
    const error = container.querySelector("[data-material-audition-click-error]");
    expect(error).not.toBeNull();
    expect(error?.textContent).toContain("内核拒绝 set_click");
  });

  it("未注入 clickPort 时默认走 /agent/invoke set_click（不新开端点）", async () => {
    invokeAgentMock.mockResolvedValue({ status: "ok", result: { click_track_enabled: false } });
    const { container, ports } = audition({ clickEnabled: true });
    await act(async () => {
      playOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    fireClick(toggleOf(container));
    await flush();
    expect(invokeAgentMock).toHaveBeenCalledTimes(1);
    expect(invokeAgentMock.mock.calls[0][0]).toEqual({
      tool: "set_click",
      args: { enabled: false },
      confirmed: true,
      source: "ask_vit_webui_lesson_audition"
    });
    expect(ports.play).toHaveBeenCalledTimes(1); // 不重播
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
  });

  it("click_locked：开关禁用、显示「本步固定」、零 invoke 调用", async () => {
    const clickPort = okClickPort();
    const { container } = audition({ clickEnabled: true, clickLocked: true, clickPort });
    const toggle = toggleOf(container)!;
    expect(toggle.disabled).toBe(true);
    expect(toggle.getAttribute("data-material-audition-click-locked")).toBe("true");
    expect(toggle.textContent).toContain("本步固定");
    fireClick(toggle);
    await flush();
    expect(clickPort).not.toHaveBeenCalled();
  });

  it("停止后开关回本试听文档默认值（临时值不保留）", async () => {
    const clickPort = okClickPort();
    const { container } = audition({ clickEnabled: true, clickPort });
    await act(async () => {
      playOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    fireClick(toggleOf(container)); // 播放中关
    await flush();
    expect(clickPort).toHaveBeenCalledWith(false);
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("false");
    fireClick(stopOf(container));
    await flush();
    expect(toggleOf(container)!.getAttribute("aria-checked")).toBe("true"); // 回默认
  });

  it("旧载荷（无 click）不显示开关，行为不变", () => {
    const { container } = audition({});
    expect(toggleOf(container)).toBeNull();
    expect(container.querySelector("[data-material-audition-click]")).toBeNull();
  });
});

// ---- B2-C ACTIVE-AUDITION-CONTEXT-1：当前试听轨上下文 ----
// 口径：起播/status 回执 → onActiveAudition + 模块单例；stop/播尽保留最后一条
// 且 is_playing:false；回执缺 track_id/clip_id 不发布（fail-closed）。

const ACTIVE_SESSION: MaterialAuditionSession = {
  status: "playing",
  ref: "contour-free-v2",
  track_id: "1131",
  clip_id: "1134",
  source_kind: "midi",
  audio_is_playing: true,
  audition_preview_plane: { audio_is_playing: true }
};

function expectedActive(sessionID: string, isPlaying: boolean): ActiveAuditionContext {
  return {
    session_id: sessionID,
    ref: "contour-free-v2",
    track_id: "1131",
    clip_id: "1134",
    source_kind: "midi",
    is_playing: isPlaying
  };
}

async function clickPlay(container: HTMLElement): Promise<void> {
  await act(async () => {
    playOf(container)!.click();
    await Promise.resolve();
    await Promise.resolve();
  });
}

function collect(): { seen: ActiveAuditionContext[]; onActiveAudition: (audition: ActiveAuditionContext) => void } {
  const seen: ActiveAuditionContext[] = [];
  return { seen, onActiveAudition: (active) => seen.push(active) };
}

describe("B2-C active audition 上下文", () => {
  it("起播回执 → onActiveAudition 收到 session_id/ref/track_id/clip_id/source_kind/is_playing", async () => {
    const ports = makePorts();
    ports.play.mockResolvedValueOnce({ status: "ok", session: ACTIVE_SESSION });
    const { seen, onActiveAudition } = collect();
    const { container } = audition({ ports, onActiveAudition });
    await clickPlay(container);

    const sessionID = playArgs(ports).session_id;
    expect(seen).toEqual([expectedActive(sessionID, true)]);
    expect(activeAuditionContext()).toEqual(expectedActive(sessionID, true));
  });

  it("未注入回调也发布到模块单例（ProjectSurface 订阅面不依赖回调透传）", async () => {
    const ports = makePorts();
    ports.play.mockResolvedValueOnce({ status: "ok", session: ACTIVE_SESSION });
    const { container } = audition({ ports });
    await clickPlay(container);
    expect(activeAuditionContext()).toEqual(expectedActive(playArgs(ports).session_id, true));
  });

  it("stop 成功 → 保留最后一条（轨/片段不丢）并翻 is_playing:false", async () => {
    const ports = makePorts();
    ports.play.mockResolvedValueOnce({ status: "ok", session: ACTIVE_SESSION });
    ports.stop.mockResolvedValueOnce({
      status: "ok",
      session: { ...ACTIVE_SESSION, status: "stopped", audio_is_playing: false }
    });
    const { seen, onActiveAudition } = collect();
    const { container } = audition({ ports, onActiveAudition });
    await clickPlay(container);
    await act(async () => {
      stopOf(container)!.click();
      await Promise.resolve();
      await Promise.resolve();
    });

    const sessionID = playArgs(ports).session_id;
    expect(seen.at(-1)).toEqual(expectedActive(sessionID, false));
    expect(activeAuditionContext()).toEqual(expectedActive(sessionID, false));
  });

  it("播放中 status 刷新：播尽 → is_playing:false（保留最后定位）；status 仍在响 → 保持 true", async () => {
    vi.useFakeTimers();
    try {
      const ports = makePorts();
      ports.play.mockResolvedValueOnce({ status: "ok", session: ACTIVE_SESSION });
      ports.status.mockResolvedValueOnce({ status: "ok", session: ACTIVE_SESSION });
      ports.status.mockResolvedValueOnce({
        status: "ok",
        session: { ...ACTIVE_SESSION, status: "stopped", audio_is_playing: false }
      });
      const { seen, onActiveAudition } = collect();
      const { container } = audition({ ports, onActiveAudition });
      await clickPlay(container);
      expect(seen.at(-1)?.is_playing).toBe(true);

      await act(async () => {
        await vi.advanceTimersByTimeAsync(500);
      });
      expect(ports.status).toHaveBeenCalledTimes(1);
      expect(seen.at(-1)?.is_playing).toBe(true);

      await act(async () => {
        await vi.advanceTimersByTimeAsync(500);
      });
      const sessionID = playArgs(ports).session_id;
      expect(seen.at(-1)).toEqual(expectedActive(sessionID, false));
      expect(activeAuditionContext()).toEqual(expectedActive(sessionID, false));
    } finally {
      vi.useRealTimers();
    }
  });

  it("回执缺 track_id/clip_id → 不发布（fail-closed，模块单例保持 null）", async () => {
    const ports = makePorts();
    ports.play.mockResolvedValueOnce({
      status: "ok",
      session: { status: "playing", ref: "contour-free-v2", source_kind: "midi" }
    });
    const { seen, onActiveAudition } = collect();
    const { container } = audition({ ports, onActiveAudition });
    await clickPlay(container);
    expect(seen).toEqual([]);
    expect(activeAuditionContext()).toBeNull();
  });

  it("activeAuditionFromReceipt：数字 id 归一为字符串；缺 ref/session_id 不发布", () => {
    expect(
      activeAuditionFromReceipt(
        "material-audition-1206",
        { ref: "r-1", track_id: 1131 as unknown as string, clip_id: "1134", source_kind: "midi" },
        true
      )
    ).toEqual({
      session_id: "material-audition-1206",
      ref: "r-1",
      track_id: "1131",
      clip_id: "1134",
      source_kind: "midi",
      is_playing: true
    });
    expect(activeAuditionFromReceipt("material-audition-1206", { ref: "r-1", track_id: "1131" }, true)).toBeNull();
    expect(activeAuditionFromReceipt("", ACTIVE_SESSION, true)).toBeNull();
  });
});
