// @vitest-environment jsdom
// 570 SCORE-REST-TOOL-1 面板面（先红后绿）：休止工具 = 输入休止——
//  1. 点空位 → 光标移到该段末尾、音符不变、状态行「休止 @ 第 N 小节第 X 拍（长 d）」；
//  2. 点已有音区间 → 不动、统一提示、旧音原样（位置+音高）；
//  3. 落点按所选时值吸附（与铅笔同一 snapPlacementTick）：半拍处点四分休止 →
//     按「包含拍线」的区间判重叠；
//  4. 休止定位后回车写音 → 新音从光标处开始；
//  5. 超出答题范围 → 提示。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// k1 四分 [4,8) D5；k2 八分 [8,10) G4。
const fixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 },
    { id: "k2", pitch: 67, startBeats: 2, lengthBeats: 0.5 }
  ]
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(model: ScoreModel, opts?: { clipLengthBeats?: number }): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: model, ...(opts?.clipLengthBeats !== undefined ? { clipLengthBeats: opts.clipLengthBeats } : {}) }));
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0): void {
  act(() => {
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button: 0 }));
  });
}

function keydown(target: HTMLElement, key: string): void {
  act(() => {
    target.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key }));
  });
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

function rootEl(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>("[data-score-root]");
  if (!root) throw new Error("score root missing");
  return root;
}

function modelOf(container: HTMLElement): ScoreModel {
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function statusOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-status") ?? "";
}

function caretOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-caret-tick") ?? "";
}

function clickMode(container: HTMLElement, mode: string): void {
  const button = container.querySelector<HTMLElement>(`[data-score-mode-${mode}]`);
  if (!button) throw new Error(`mode button ${mode} missing`);
  fire(button, "click");
}

function anchorFor(model: ScoreModel, tick: number, pitch: number): { x: number; y: number; stepY: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no anchor for tick ${tick}`);
  return { x: anchor.x, y: yForPitch(result, 0, pitch), stepY: result.pitchGeometry.get(0)?.stepY ?? 5 };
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

describe("570 休止工具 = 输入休止", () => {
  it("点空位 → 光标移到段末尾、音符不变、状态行「休止 @ …（长 d）」；回车写音从光标处开始", () => {
    const { container } = mount(emptyModel);
    clickMode(container, "rest");
    const point = anchorFor(emptyModel, 6, 74);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    expect(caretOf(container)).toBe("8"); // 6+2（八分）= 段末尾
    expect(modelOf(container).notes).toHaveLength(0); // 谱面显示不变（空档=休止）
    expect(modelOf(container).notes).toHaveLength(0);
    expect(statusOf(container)).toContain("休止 @");
    expect(statusOf(container)).toContain("（长 0.5 拍）");
    // 休止定位后回车写音 → 新音从光标处开始（位置+音高+时值）
    clickMode(container, "note");
    keydown(rootEl(container), "Enter");
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0]).toEqual({ id: notes[0].id, pitch: 72, startBeats: 2, lengthBeats: 0.5 });
  });

  it("点已有音区间 → 不动、统一提示、旧音原样（含部分重叠与完全覆盖两种形态）", () => {
    const { container } = mount(fixture);
    clickMode(container, "rest");
    // 部分重叠：八分落 [6,8) 与 k1 [4,8) 重叠
    const p6 = anchorFor(fixture, 6, 74);
    fire(overlayOf(container), "pointerdown", p6.x, p6.y);
    expect(statusOf(container)).toContain("这里已有音——先擦掉，或换一个位置");
    expect(caretOf(container)).toBe("0"); // 光标不动
    let notes = modelOf(container).notes;
    expect(notes.find((note) => note.id === "k1")).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 });
    // 完全覆盖：四分落 [4,8) 覆盖 k1
    const p4 = anchorFor(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", p4.x, p4.y);
    expect(statusOf(container)).toContain("这里已有音——先擦掉，或换一个位置");
    notes = modelOf(container).notes;
    expect(notes.find((note) => note.id === "k1")).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 });
    expect(notes.find((note) => note.id === "k2")).toEqual({ id: "k2", pitch: 67, startBeats: 2, lengthBeats: 0.5 });
    expect(notes).toHaveLength(2);
  });

  it("落点按所选时值吸附：拍线间左 1/4 处点四分休止 → 吸附 tick0（[0,4) 空）→ 光标 4；靠右 → 吸附 tick4 拒绝", () => {
    const { container } = mount(fixture);
    clickMode(container, "rest");
    // 选四分（吸附口径=拍线）：tick0..tick4 间左 1/4 处点击 → 吸附 tick0 → [0,4) 空闲 → 光标 4
    fire(container.querySelector<HTMLElement>('[data-score-dur="4"]')!, "click");
    const a0 = anchorFor(fixture, 0, 74);
    const a4 = anchorFor(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", a0.x + (a4.x - a0.x) * 0.25, a0.y);
    expect(caretOf(container)).toBe("4"); // 吸附 tick0，[0,4) 空 → 光标到段末尾
    expect(modelOf(container).notes).toHaveLength(2);
    // 对比：tick4 右侧 1/4 格处点四分休止 → 吸附 tick4 → [4,8) 与 k1 重叠 → 拒绝
    fire(overlayOf(container), "pointerdown", a4.x + (a4.x - a0.x) * 0.25, a4.y);
    expect(statusOf(container)).toContain("这里已有音——先擦掉，或换一个位置");
    expect(modelOf(container).notes.find((note) => note.id === "k1")?.lengthBeats).toBe(1);
  });

  it("超出答题范围 → 提示且光标不动", () => {
    // clip 3.5 拍（14 tick）：四分休止点 tick12 锚 → [12,16) 末尾 16 > 14 → 越界
    const { container } = mount({ timeSignature: { numerator: 4, denominator: 4 }, notes: [] }, { clipLengthBeats: 3.5 });
    clickMode(container, "rest");
    fire(container.querySelector<HTMLElement>('[data-score-dur="4"]')!, "click");
    const point = anchorFor(emptyModel, 12, 74);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    expect(statusOf(container)).toContain("超出答题范围");
    expect(caretOf(container)).toBe("0"); // 光标不动
    expect(modelOf(container).notes).toHaveLength(0);
    // 对照：同 clip 八分 [12,14) ≤ 14 → 合法
    fire(container.querySelector<HTMLElement>('[data-score-dur="2"]')!, "click");
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    expect(caretOf(container)).toBe("14");
    expect(statusOf(container)).toContain("休止 @");
  });
});
