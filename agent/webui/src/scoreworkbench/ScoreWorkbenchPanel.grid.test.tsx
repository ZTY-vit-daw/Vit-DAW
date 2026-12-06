// @vitest-environment jsdom
// 554 SCORE-ENTRY-CARET-1 面板面：网格由任务声明（grid 入参）、时值面板按网格显隐、
// 落点吸附到位置点、光标逐音输入（回车/空格/按钮）、悬停预览。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import type { ScoreKernelBridge } from "./kernel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const target = { projectKey: "fixture.vit", trackID: "track-test", clipID: "clip-test", trackName: "测试轨", clipName: "测试片段" };

// 内核 8 拍空片段（4/4）——答题范围 = 32 tick = 两小节
const emptyClipModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
const loadedSnapshot = {
  model: emptyClipModel,
  clipLengthBeats: 8,
  tempoBPM: 120,
  timeSignatureLabel: "4/4",
  clipStartSeconds: 0
};
const bridge: ScoreKernelBridge = {
  kind: "agent",
  applyPatch: async () => ({ ok: false, error: "not under test" }),
  reload: async () => ({ ok: true, value: loadedSnapshot })
};

// 555 测试卫生：登记 root，afterEach 统一卸载并等在途异步（同 M2 文件的修复；
// 防 React 调度任务在测试环境拆除后触发 window is not defined）。
const mountedRoots: Root[] = [];

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function fire(targetEl: HTMLElement, type: string, options: { clientX?: number; clientY?: number; key?: string } = {}): void {
  act(() => {
    if (type === "keydown") {
      // 573：键盘事件走真实焦点链——派发给当前焦点元素（参数仅作兜底）。
      const focused = (document.activeElement as HTMLElement | null) ?? targetEl;
      focused.dispatchEvent(
        new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key: options.key ?? "Enter" })
      );
      return;
    }
    targetEl.dispatchEvent(
      new MouseEvent(type, { bubbles: true, cancelable: true, clientX: options.clientX ?? 0, clientY: options.clientY ?? 0, button: 0 })
    );
  });
}

function rootEl(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>("[data-score-root]");
  if (!root) throw new Error("score root missing");
  return root;
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

function modelOf(container: HTMLElement): ScoreModel {
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function statusOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-status") ?? "";
}

// 554：scratch 渲染（同面板回退宽 720 + minTotalTicks + grid），取指定 tick 位置点 x。
function anchorAtTick(tick: number, model: ScoreModel = emptyClipModel, grid?: "eighth" | "sixteenth"): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, minTotalTicks: 32, grid });
  const measure = Math.floor(tick / 16);
  const anchor = (result.gridAnchors.get(measure) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return anchor.x;
}

function clickY(measure: number, pitch = 72): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, emptyClipModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
  return yForPitch(result, measure, pitch);
}

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

function loadedPanel(grid?: "eighth" | "sixteenth") {
  return mount(
    createElement(ScoreWorkbenchPanel, {
      initialModel: emptyClipModel,
      target,
      kernelFactory: () => bridge,
      ...(grid ? { grid } : {})
    })
  );
}

async function flushKernel(container: HTMLElement): Promise<void> {
  await act(async () => {
    await Promise.resolve();
  });
  expect(rootEl(container).getAttribute("data-score-measure-count")).toBe("2");
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("554 时值面板按网格显隐", () => {
  it("eighth 网格：只有四分/八分（data-score-dur=3/1 不在面板），data-score-dur 锚保留", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    expect(container.querySelector('[data-score-dur="4"]')).not.toBeNull();
    expect(container.querySelector('[data-score-dur="2"]')).not.toBeNull();
    expect(container.querySelector('[data-score-dur="3"]')).toBeNull();
    expect(container.querySelector('[data-score-dur="1"]')).toBeNull();
  });

  it("sixteenth（缺省）：四分/附点八分/八分/十六分齐全（现状）", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel();
      await flushKernel(mounted.container);
      return mounted;
    })();
    for (const value of [4, 3, 2, 1]) {
      expect(container.querySelector(`[data-score-dur="${value}"]`)).not.toBeNull();
    }
  });

  it("eighth 网格：附点只对四分生效（附点四分=1.5 拍）；八分不可加附点", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    // 561 口径改写：四分落点按所选时值吸附到拍线（点在半拍位置 → 落 tick0/tick4），
    // 选中改点其**实际起点**锚（旧写法点 tick2 的陈旧 x 在新吸附下不再是音符起点）。
    clickDur(container, 4);
    const x2 = anchorAtTick(2, emptyClipModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x2 + 1, clientY: clickY(0) });
    let notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].lengthBeats).toBe(1);
    expect((Math.round(notes[0].startBeats * 4)) % 4).toBe(0); // 拍线（561）
    const quarterStartTick = Math.round(notes[0].startBeats * 4);
    const afterQuarter = modelOf(container);
    const selQuarter = anchorAtTick(quarterStartTick, afterQuarter, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: selQuarter + 1, clientY: clickY(0) });
    expect(rootEl(container).getAttribute("data-score-selection")).not.toBe("");
    const dotButton = container.querySelector<HTMLElement>("[data-score-toggle-dot]");
    fire(dotButton!, "click");
    notes = modelOf(container).notes;
    expect(notes[0].lengthBeats).toBe(1.5); // 附点四分
    // 新落一个八分并选中 → 附点 no-op（状态行提示，模型不变）
    clickDur(container, 2);
    const placeModel = modelOf(container);
    const x8 = anchorAtTick(16, placeModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x8 + 1, clientY: clickY(1) });
    expect(modelOf(container).notes).toHaveLength(2);
    const afterEighth = modelOf(container);
    const selEighth = anchorAtTick(16, afterEighth, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: selEighth + 1, clientY: clickY(1) });
    expect(rootEl(container).getAttribute("data-score-selection")).not.toBe("");
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(statusOf(container)).toContain("八分");
    expect(modelOf(container).notes[1].lengthBeats).toBe(0.5); // 不变
  });
});

describe("554 落点吸附到位置点", () => {
  it("eighth 网格下第一拍中段偏右点击 → 落在 0.5 拍（不出现 0.25/0.75；卡面自动门）", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    // 第一拍跨 [anchor0.x, anchor4.x]；「中段偏右」= anchor0..anchor2 的 60% 处
    const x0 = anchorAtTick(0, emptyClipModel, "eighth");
    const x2 = anchorAtTick(2, emptyClipModel, "eighth");
    const clickX = x0 + (x2 - x0) * 0.6;
    fire(overlayOf(container), "pointerdown", { clientX: clickX + 1, clientY: clickY(0) });
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    const startTicks = notes[0].startBeats * 4;
    expect(startTicks % 2).toBe(0); // 八分网格（偶数 tick）
    expect([2, 4]).toContain(startTicks); // 0.5 或 1.0 拍——绝不是 0.25/0.75
  });

  it("状态行显示「第 N 小节第 X 拍」", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    const x16 = anchorAtTick(16, emptyClipModel, "eighth"); // 第二小节第 1 拍起点
    fire(overlayOf(container), "pointerdown", { clientX: x16 + 1, clientY: clickY(1) });
    expect(statusOf(container)).toContain("第 2 小节");
    expect(statusOf(container)).toContain("第 1 拍");
  });
});

describe("554 光标逐音输入", () => {
  it("落音后光标到该音末尾（data-score-caret / data-score-caret-tick）；回车在光标处落音并前进", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    // 初始光标在片段起点（tick 0）
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0");
    // 点击落八分 @tick2 → 光标到 tick4
    const x2 = anchorAtTick(2, emptyClipModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x2 + 1, clientY: clickY(0) });
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("4");
    expect(container.querySelector("[data-score-caret]")).not.toBeNull();
    // 回车（编辑器根获得焦点）→ 在 tick4 落音（音高沿用上一个）→ 光标前进到 6
    fire(rootEl(container), "keydown", { key: "Enter" });
    let notes = modelOf(container).notes;
    expect(notes).toHaveLength(2);
    expect(notes[1].startBeats).toBe(1); // tick 4
    expect(notes[1].pitch).toBe(notes[0].pitch); // 音高沿用
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("6");
    // 564 口径改写：空格 = 空一格——光标前进一个所选时值、不落音（回车才写音）
    fire(rootEl(container), "keydown", { key: " " });
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("8");
    notes = modelOf(container).notes;
    expect(notes).toHaveLength(2); // 不落音
    expect(statusOf(container)).toContain("空一格 @");
    // 再回车 → 第三音从光标处（tick 8）落
    fire(rootEl(container), "keydown", { key: "Enter" });
    notes = modelOf(container).notes;
    expect(notes).toHaveLength(3);
    expect(notes[2].startBeats).toBe(2); // tick 8
    // 连续相邻：三音首尾相接（2→4→6→8）
    expect(notes.map((n) => n.startBeats * 4)).toEqual([2, 4, 8]);
    expect(notes.map((n) => (n.startBeats + n.lengthBeats) * 4)).toEqual([4, 6, 10]);
  });

  it("「在光标处写一个音」按钮（data-score-step）与回车等效；放不下时拒绝", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    const stepButton = container.querySelector<HTMLElement>("[data-score-step]");
    expect(stepButton).not.toBeNull();
    // 无点击落音时：光标=0，音高取下拉当前值（72）
    fire(stepButton!, "click");
    let notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].pitch).toBe(72);
    // 光标推进到 30（放一个八分 @30 → 光标 32），再按回车 → 超出答题范围拒绝
    clickDur(container, 2);
    const placeModel = modelOf(container);
    const x30 = anchorAtTick(30, placeModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x30 + 1, clientY: clickY(1) });
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("32");
    const countBefore = modelOf(container).notes.length;
    fire(rootEl(container), "keydown", { key: "Enter" });
    expect(statusOf(container)).toContain("超出答题范围");
    expect(modelOf(container).notes).toHaveLength(countBefore);
    // 按钮路径同样拒绝
    fire(stepButton!, "click");
    expect(statusOf(container)).toContain("超出答题范围");
    expect(modelOf(container).notes).toHaveLength(countBefore);
  });

  it("休止模式下回车不落音（铅笔工具下才逐音输入）", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    fire(container.querySelector<HTMLElement>("[data-score-mode-rest]")!, "click");
    fire(rootEl(container), "keydown", { key: "Enter" });
    expect(modelOf(container).notes).toHaveLength(0);
  });
});

describe("554 悬停预览", () => {
  it("铅笔工具下鼠标移动显示半透明预览（data-score-preview 带 tick/音高/时值）；移出隐藏", async () => {
    const { container } = await (async () => {
      const mounted = loadedPanel("eighth");
      await flushKernel(mounted.container);
      return mounted;
    })();
    // 移入谱面（第一拍中段偏右 → 吸附 tick2）
    const x0 = anchorAtTick(0, emptyClipModel, "eighth");
    const x2 = anchorAtTick(2, emptyClipModel, "eighth");
    fire(overlayOf(container), "pointermove", { clientX: x0 + (x2 - x0) * 0.6 + 1, clientY: clickY(0) });
    const preview = container.querySelector("[data-score-preview]");
    expect(preview).not.toBeNull();
    expect(preview!.getAttribute("data-score-preview-tick")).toBe("2");
    expect(preview!.getAttribute("data-score-preview-duration")).toBe("2");
    expect(Number(preview!.getAttribute("data-score-preview-pitch"))).toBeGreaterThan(0);
    // 移出 → 隐藏（React 从 pointerout 合成 pointerleave；原生 dispatch
    // "pointerleave" 不进 React 委托，故用 pointerout/relatedTarget=null 模拟离移）
    fire(overlayOf(container), "pointerout");
    expect(container.querySelector("[data-score-preview]")).toBeNull();
  });
});
