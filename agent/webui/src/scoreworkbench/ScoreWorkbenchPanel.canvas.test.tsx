// @vitest-environment jsdom
// 553 SCORE-ANSWER-CANVAS-1 面板面：答题范围（最小总 tick → 小节数披露）+
// 超出片段长度的写入拒绝（落音 / 改时值）。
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

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function fire(targetEl: HTMLElement, type: string, options: { clientX?: number; clientY?: number } = {}): void {
  act(() => {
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

function modelOf(container: HTMLElement): ScoreModel {
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

// 553：答题范围内的锚点——scratch 渲染（同 minTotalTicks + 同面板回退宽度 720），
// 找指定 tick 的格点 x。
function anchorAtTick(tick: number, pitch = 72, model: ScoreModel = emptyClipModel, minTotalTicks = 32): { x: number; y: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, minTotalTicks });
  const measure = Math.floor(tick / 16);
  const anchor = (result.gridAnchors.get(measure) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return { x: anchor.x + 1, y: yForPitch(result, measure, pitch) };
}

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

afterEach(() => {
  document.body.textContent = "";
});

describe("553 panel：答题范围（最小总 tick）", () => {
  it("内核装载 8 拍空片段后 data-score-measure-count=2（卡面自动门）", async () => {
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: emptyClipModel, target, kernelFactory: () => bridge })
    );
    await act(async () => {
      await Promise.resolve();
    });
    expect(rootEl(container).getAttribute("data-score-loaded-target")).toBe(JSON.stringify([target.projectKey, target.trackID, target.clipID]));
    expect(rootEl(container).getAttribute("data-score-measure-count")).toBe("2");
    // 谱面画全：两个小节序号
    const numbers = Array.from(container.querySelectorAll("[data-score-measure-number]")).map((el) => el.getAttribute("data-score-measure-number"));
    expect(numbers).toEqual(["1", "2"]);
  });

  it("本地模式（未装载内核）不启用最小总 tick（现状 1 小节）", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: emptyClipModel }));
    expect(rootEl(container).getAttribute("data-score-measure-count")).toBe("1");
  });
});

describe("553 panel：超出答题范围拒绝", () => {
  // 561 口径改写：四分落点吸附拍线后，8 拍（32 tick）clip 内「tick30+四分越界」
  // 场景不再可达（半拍点击 → 落拍线 28 → 32 恰好边界）。越界拒绝覆盖保留在
  // 非 4 整倍 clip：3.5 拍（14 tick）里点末拍线 tick12 → 四分 [12,16) 末尾 16>14
  // → 拒绝。这条是**场景迁移**（保留越界拒绝覆盖），不是放宽。
  it("落音使音符末尾越界（3.5 拍 clip，拍线12+四分=16>14）：拒绝并提示「超出答题范围」，不写入", async () => {
    const shortSnapshot = { ...loadedSnapshot, clipLengthBeats: 3.5 };
    const shortBridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: shortSnapshot })
    };
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: emptyClipModel, target, kernelFactory: () => shortBridge })
    );
    await act(async () => {
      await Promise.resolve();
    });
    clickDur(container, 4); // 四分
    const anchor = anchorAtTick(12, 72, emptyClipModel, 14);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-status")).toContain("超出答题范围");
    expect(modelOf(container).notes).toHaveLength(0);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
  });

  it("片段末小节内落音（tick28+四分=32==边界）：允许", async () => {
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: emptyClipModel, target, kernelFactory: () => bridge })
    );
    await act(async () => {
      await Promise.resolve();
    });
    clickDur(container, 4);
    const anchor = anchorAtTick(28);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-status")).not.toContain("超出答题范围");
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(7);
    expect(notes[0].lengthBeats).toBe(1);
  });

  it("选中音后点时值 → 该音原样（569：面板只管下一个音；越界场景的音也不变）", async () => {
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: emptyClipModel, target, kernelFactory: () => bridge })
    );
    await act(async () => {
      await Promise.resolve();
    });
    clickDur(container, 2); // 八分
    fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(30).x, clientY: anchorAtTick(30).y });
    expect(modelOf(container).notes).toHaveLength(1);
    // 选中该音符后切四分 → 569 起不改任何已有音（旧口径此处会因 34>32 拒绝改时值）
    const current = modelOf(container);
    const selected = anchorAtTick(30, 72, current);
    fire(overlayOf(container), "pointerdown", { clientX: selected.x, clientY: selected.y });
    expect(rootEl(container).getAttribute("data-score-selection")).not.toBe("");
    clickDur(container, 4);
    expect(modelOf(container).notes[0].lengthBeats).toBe(0.5); // 原样
    expect(rootEl(container).getAttribute("data-score-status")).not.toContain("超出答题范围");
  });
});
