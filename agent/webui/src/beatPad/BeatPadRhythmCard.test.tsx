// @vitest-environment jsdom
// SIM-WIDGET-MOUNT-1（471）+ 525 BEATPAD-KERNEL-METRONOME-1：消费端节奏环节区
// 包装单测（jsdom 挂载）。
// 断言：渲染锚点（根/反馈位/BeatPad 在卷）、onResult 面板反馈位接线（tempo/click
// 成功与失败四分支 fail-honest）、invoke 注入缝透传（生产 invokeAgent 不在测试路径）、
// 525 读回一致性（挂载刷新→拍号/节拍器态显形；开关→set_click 请求体+回执校准）、
// 契约 1 运行面：AudioContext 全程零构造（录音陷阱）。

import { StrictMode, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it } from "vitest";
import type { AgentInvokeResponse, JsonRecord } from "../types";

import { BeatPadRhythmCard } from "./BeatPadRhythmCard";
import type { BeatPadInvokeFn } from "./beatPadApi";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const mounted: Array<{ root: Root; container: HTMLElement }> = [];

function mount(element: React.ReactElement): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(<StrictMode>{element}</StrictMode>);
  });
  mounted.push({ root, container });
  return container;
}

afterEach(() => {
  for (const entry of [...mounted]) {
    act(() => {
      entry.root.unmount();
    });
    entry.container.remove();
  }
  mounted.length = 0;
  delete (globalThis as { AudioContext?: unknown }).AudioContext;
});

function click(element: Element): void {
  act(() => {
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
}

const TAP_GAP_MS = 170; // > TAP_MIN_INTERVAL_MS(150)：jsdom 下两次 tap 成一次有效间隔

function wait(ms: number): Promise<void> {
  return new Promise((done) => setTimeout(done, ms));
}

/** act 内等待（冲掉挂载刷新/异步回执链的状态收敛）。 */
async function settle(ms = 20): Promise<void> {
  await act(async () => {
    await wait(ms);
  });
}

/** tap 三次（两个有效间隔）→ 估计在场（apply 可用）。 */
async function tapThree(container: HTMLElement): Promise<void> {
  const tap = container.querySelector("[data-beatpad-tap]");
  expect(tap).not.toBeNull();
  for (let i = 0; i < 3; i += 1) {
    click(tap as Element);
    await wait(TAP_GAP_MS);
  }
  await settle();
}

/** 脚本桩 invoke：按 tool 分派（mount 刷新 get_project_state / set_tempo / set_click），
 * 记录全部 payload；绝不触网、零 AudioContext 依赖。 */
function scriptInvoke(options: { tempoStatus?: string; bpmDelta?: number } = {}): {
  invoke: BeatPadInvokeFn;
  calls: Array<{ tool?: string; args?: JsonRecord; confirmed?: boolean; source?: string }>;
} {
  const calls: Array<{ tool?: string; args?: JsonRecord; confirmed?: boolean; source?: string }> = [];
  const invoke: BeatPadInvokeFn = async (payload) => {
    calls.push({ ...payload });
    if (payload.tool === "get_project_state") {
      const response: AgentInvokeResponse = {
        status: "ok",
        result: {
          status: "ok",
          music_context: {
            tempo_bpm: 120,
            time_signature: "2/4",
            time_signatures: [{ start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true }],
            click_track_enabled: false
          }
        }
      };
      return response;
    }
    if (payload.tool === "set_tempo") {
      if (options.tempoStatus !== undefined) {
        return { status: options.tempoStatus, error: "脚本态异常" };
      }
      const requested = (payload.args as { bpm?: number } | undefined)?.bpm ?? 0;
      const echoed = requested + (options.bpmDelta ?? 0);
      return {
        status: "ok",
        result: { status: "ok", message: "Tempo updated", bpm: echoed }
      };
    }
    if (payload.tool === "set_click") {
      const enabled = (payload.args as { enabled?: boolean } | undefined)?.enabled;
      return {
        status: "ok",
        result: { status: "ok", message: "Click toggled", click_track_enabled: enabled }
      };
    }
    throw new Error(`scriptInvoke：未脚本化 tool（${String(payload.tool)}）`);
  };
  return { invoke, calls };
}

describe("BeatPadRhythmCard 渲染锚点", () => {
  it("根锚点+反馈位空态+BeatPad 控件在卷；无事件时反馈=引导语", () => {
    const markup = renderToStaticMarkup(<BeatPadRhythmCard />);
    expect(markup).toContain('data-beatpad-rhythm-card="true"');
    expect(markup).toContain('data-beatpad-feedback="empty"');
    expect(markup).toContain("敲 TAP 测速");
    expect(markup).toContain('data-beatpad="true"');
    expect(markup).toContain('data-beatpad-tap="true"');
    expect(markup).toContain("应用速度");
  });

  it("className 透传", () => {
    const markup = renderToStaticMarkup(<BeatPadRhythmCard className="extra-slot" />);
    expect(markup).toContain("beatpad-rhythm-card extra-slot");
  });
});

describe("BeatPadRhythmCard 525 读回一致性（挂载刷新 → 工程读数显形）", () => {
  it("挂载刷新 get_project_state：拍号显工程读数 2/4、节拍器态 off（控件随工程）", async () => {
    const { invoke, calls } = scriptInvoke();
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await settle();
    const timesig = container.querySelector("[data-beatpad-timesig]");
    expect(timesig?.getAttribute("data-beatpad-timesig")).toBe("2/4");
    expect(timesig?.textContent).toContain("2/4");
    expect(container.querySelector('[data-beatpad-metro-toggle="off"]')).not.toBeNull();
    // 刷新请求体形状：get_project_state 直发（复挂载一致性缝）。
    const refreshCalls = calls.filter((entry) => entry.tool === "get_project_state");
    expect(refreshCalls.length).toBeGreaterThanOrEqual(1);
    expect(refreshCalls[0].confirmed).toBe(true);
  });

  it("刷新失败（invoke 异常）→ 拍号诚实不可用面（不编造工程读数）", async () => {
    const invoke: BeatPadInvokeFn = async (payload) => {
      if (payload.tool === "get_project_state") {
        throw new Error("kernel offline");
      }
      return { status: "ok", result: {} };
    };
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await settle();
    const timesig = container.querySelector("[data-beatpad-timesig]");
    expect(timesig?.getAttribute("data-beatpad-timesig")).toBe("");
    expect(timesig?.textContent).toContain("拍号不可用");
  });
});

describe("BeatPadRhythmCard 节拍器开关（契约 2：set_click 走内核）", () => {
  it("开关点击：请求体 set_click {enabled:true} + 回执校准显 on + 反馈位 click_applied", async () => {
    const { invoke, calls } = scriptInvoke();
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await settle();
    const toggle = container.querySelector("[data-beatpad-metro-toggle]");
    expect(toggle).not.toBeNull();
    await act(async () => {
      click(toggle as Element);
      await wait(20);
    });
    const clickCalls = calls.filter((entry) => entry.tool === "set_click");
    expect(clickCalls.length).toBe(1);
    expect(clickCalls[0].args).toEqual({ enabled: true });
    expect(clickCalls[0].confirmed).toBe(true);
    expect(clickCalls[0].source).toBe("ask_vit_webui_beatpad");
    expect(container.querySelector('[data-beatpad-metro-toggle="on"]')).not.toBeNull();
    const feedback = container.querySelector("[data-beatpad-feedback]");
    expect(feedback?.getAttribute("data-beatpad-feedback")).toBe("click_applied");
    expect(feedback?.textContent ?? "").toContain("节拍器已开启");
  });

  it("关闭路径：on 态点击 → set_click {enabled:false} → 回执校准确认（控件↔内核即时一致）", async () => {
    const { invoke, calls } = scriptInvoke();
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await settle();
    const toggle = () => container.querySelector("[data-beatpad-metro-toggle]") as Element;
    await act(async () => {
      click(toggle());
      await wait(20);
    });
    await act(async () => {
      click(toggle());
      await wait(20);
    });
    const clickCalls = calls.filter((entry) => entry.tool === "set_click");
    expect(clickCalls.length).toBe(2);
    expect(clickCalls[1].args).toEqual({ enabled: false });
    expect(container.querySelector('[data-beatpad-metro-toggle="off"]')).not.toBeNull();
    expect(container.querySelector("[data-beatpad-feedback]")?.getAttribute("data-beatpad-feedback")).toBe("click_applied");
  });
});

describe("契约 1 运行面：Web Audio 零触发", () => {
  it("全旅程（刷新+开关+tap+应用）零 AudioContext 构造（录音陷阱）", async () => {
    const constructions: unknown[] = [];
    class RecordingAudioContext {
      constructor() {
        constructions.push(this);
      }
    }
    (globalThis as { AudioContext?: unknown }).AudioContext = RecordingAudioContext;
    const { invoke } = scriptInvoke();
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await settle();
    await tapThree(container);
    const apply = container.querySelector("[data-beatpad-apply]") as HTMLButtonElement;
    await act(async () => {
      click(apply);
      await wait(20);
    });
    const toggle = container.querySelector("[data-beatpad-metro-toggle]") as Element;
    await act(async () => {
      click(toggle);
      await wait(20);
    });
    expect(constructions.length).toBe(0);
  });
});

describe("BeatPadRhythmCard 面板反馈位接线（onResult 消费端）", () => {
  it("应用速度成功：反馈位 tempo_applied + 回读 BPM 显形；invoke 形状面不变", async () => {
    const { invoke, calls } = scriptInvoke();
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await tapThree(container);
    const apply = container.querySelector("[data-beatpad-apply]") as HTMLButtonElement | null;
    expect(apply).not.toBeNull();
    expect((apply as HTMLButtonElement).disabled).toBe(false);
    await act(async () => {
      click(apply as HTMLButtonElement);
      await wait(20);
    });
    const feedback = container.querySelector("[data-beatpad-feedback]");
    expect(feedback?.getAttribute("data-beatpad-feedback")).toBe("tempo_applied");
    expect(feedback?.textContent ?? "").toContain("BPM");
    expect(feedback?.textContent ?? "").toContain("内核回读一致");
    // invoke 形状面：set_tempo 直发免确认（payload 形状不变；get_project_state
    // 刷新/StrictMode 双跑另计，按 tool 过滤断言）。
    const tempoCalls = calls.filter((entry) => entry.tool === "set_tempo");
    expect(tempoCalls.length).toBe(1);
    expect(tempoCalls[0].confirmed).toBe(true);
    expect(tempoCalls[0].source).toBe("ask_vit_webui_beatpad");
  });

  it("回读不一致：反馈位 tempo_apply_failed + 错误原样显形（fail-honest，不粉饰成功）", async () => {
    const { invoke } = scriptInvoke({ bpmDelta: 5 });
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await tapThree(container);
    const apply = container.querySelector("[data-beatpad-apply]") as HTMLButtonElement;
    await act(async () => {
      click(apply);
      await wait(20);
    });
    const feedback = container.querySelector("[data-beatpad-feedback]");
    expect(feedback?.getAttribute("data-beatpad-feedback")).toBe("tempo_apply_failed");
    expect(feedback?.textContent ?? "").toContain("速度应用未生效");
    expect(feedback?.textContent ?? "").toContain("回读不一致");
  });

  it("invoke 状态异常：反馈位如实显形（不假报成功）", async () => {
    const { invoke } = scriptInvoke({ tempoStatus: "error" });
    const container = mount(<BeatPadRhythmCard invoke={invoke} />);
    await tapThree(container);
    const apply = container.querySelector("[data-beatpad-apply]") as HTMLButtonElement;
    await act(async () => {
      click(apply);
      await wait(20);
    });
    const feedback = container.querySelector("[data-beatpad-feedback]");
    expect(feedback?.getAttribute("data-beatpad-feedback")).toBe("tempo_apply_failed");
    expect(feedback?.textContent ?? "").toContain("脚本态异常");
  });
});
