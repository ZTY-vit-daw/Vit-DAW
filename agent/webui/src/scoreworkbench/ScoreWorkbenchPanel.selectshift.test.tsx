// @vitest-environment jsdom
// 568 SCORE-SELECT-SHIFT-1 面板面（先红后绿）：
//  1. 选中信息放独立恒高行（data-score-selection-line），不在工具栏行内；
//  2. 模拟真栈现象（jsdom 下改 svg getBoundingClientRect 的 top 模拟「选中信息
//     撑高工具栏 → 谱表下移 46px」）：单击（按下、原地松开）→ 音高/位置不变；
//  3. 拖动音高按相对纵向位移换算（按下音高为基准、经自然音级阶梯；y 向下=音更
//     低），拖动中外层高度变化不影响落位；拖动中状态行读数与落位一致；
//  4. 横向拖动仍走 561 吸附，音高按相对位移（不受布局位移影响）。
// 真栈探针：coord/runs/HANDTEST-20261130/probe-drag.log（svg y 293→339，D5→F6）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));

// 探针同款 fixture：两个 D5 四分（tick4 [4,8) 与 tick8 [8,12)）。
const fixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 },
    { id: "k2", pitch: 74, startBeats: 2, lengthBeats: 1 }
  ]
};

const mountedRoots: Root[] = [];

function mount(model: ScoreModel): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: model }));
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, clientX: number, clientY: number): void {
  act(() => {
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button: 0 }));
  });
}

// jsdom rect 全 0 → 模拟布局位移：改 svg 元素的 getBoundingClientRect top
// （toRenderCoords 用它换算渲染坐标；真栈的 46px 位移=选中信息撑高工具栏）。
function shiftSvgTop(container: HTMLElement, top: number): void {
  const svg = container.querySelector("[data-score-svg] svg") as SVGElement | null;
  if (!svg) throw new Error("svg missing");
  svg.getBoundingClientRect = () =>
    ({
      left: 0,
      top,
      width: 720,
      height: 248,
      right: 720,
      bottom: top + 248,
      x: 0,
      y: top,
      toJSON: () => ({})
    }) as DOMRect;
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

// 与面板同一份确定性布局反算锚点（jsdom rect 0 → client 坐标=渲染坐标）。
function anchorForPitch(model: ScoreModel, tick: number, pitch: number): { x: number; y: number; stepY: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const row = result.tickRows.get(0) ?? [];
  const point = row.find(([t]) => t === tick) ?? row[0];
  const y = yForPitch(result, 0, pitch);
  const stepY = result.pitchGeometry.get(0)?.stepY ?? 5;
  return { x: point[1] + 1, y, stepY };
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

describe("568 选中信息恒高行", () => {
  it("data-score-selection-info 在独立恒高行（data-score-selection-line），不在工具栏 fieldset 内", () => {
    const { container } = mount(fixture);
    const line = container.querySelector("[data-score-selection-line]");
    expect(line).not.toBeNull();
    const toolbar = container.querySelector("fieldset.score-toolbar");
    expect(toolbar).not.toBeNull();
    // 行在工具栏之后、谱面（score-main）之前
    expect(toolbar!.nextElementSibling).toBe(line);
    expect(line!.querySelector("[data-score-selection-info]")).not.toBeNull();
  });
});

describe("568 单击=只选中（布局位移不得改音高）", () => {
  it("模拟选中后谱表下移 46px：原地按下松开 → 音高/位置不变（真栈探针复现）", async () => {
    const { container } = mount(fixture);
    const down = anchorForPitch(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", down.x, down.y);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k1");
    shiftSvgTop(container, 46); // 「选中信息」把工具栏撑高一行的位移
    fire(overlayOf(container), "pointerup", down.x, down.y);
    const notes = modelOf(container).notes;
    const k1 = notes.find((note) => note.id === "k1");
    expect(k1?.pitch).toBe(74); // 位移前=位移后同指针位置 → 音高不得变（探针里 74→89）
    expect(k1?.startBeats).toBe(1);
    expect(k1?.lengthBeats).toBe(1);
  });

  it("原地按下松开（无布局位移）→ 只选中，状态行保留「已选中」", async () => {
    const { container } = mount(fixture);
    const down = anchorForPitch(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", down.x, down.y);
    fire(overlayOf(container), "pointerup", down.x, down.y);
    const k1 = modelOf(container).notes.find((note) => note.id === "k1");
    expect(k1?.pitch).toBe(74);
    expect(statusOf(container)).toContain("已选中");
  });
});

describe("568 拖动音高按相对位移", () => {
  it("布局位移后向下拖 2 个音级 → 落位音高=按下音高按相对位移换算（D5→B4）", async () => {
    const { container } = mount(fixture);
    const down = anchorForPitch(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", down.x, down.y);
    shiftSvgTop(container, 46); // 拖动中外层高度变化（探针同款）
    const upY = down.y + 2 * down.stepY; // 指针相对按下点向下 2 音级
    fire(overlayOf(container), "pointermove", down.x, upY);
    expect(statusOf(container)).toContain("B4"); // 拖动中读数=落位音高（D5 下 2 自然音级=B4）
    fire(overlayOf(container), "pointerup", down.x, upY);
    const k1 = modelOf(container).notes.find((note) => note.id === "k1");
    expect(k1?.pitch).toBe(71); // 74 → B4（相对位移换算，非绝对 y 现算）
    expect(k1?.startBeats).toBe(1); // 时值位不变
    expect(statusOf(container)).toContain("音高 k1 → B4（时值位不变）");
  });

  it("布局位移后横向拖一格 → 移动到新时值位，音高不变", async () => {
    const { container } = mount(fixture);
    const down = anchorForPitch(fixture, 8, 74); // k2 @tick8
    fire(overlayOf(container), "pointerdown", down.x, down.y);
    shiftSvgTop(container, 46);
    const scratch = document.createElement("div");
    document.body.appendChild(scratch);
    const row = renderScoreInto(scratch, fixture);
    const anchor12 = (row.tickRows.get(0) ?? []).find(([t]) => t === 12);
    expect(anchor12).toBeDefined();
    fire(overlayOf(container), "pointerup", anchor12![1] + 1, down.y);
    const k2 = modelOf(container).notes.find((note) => note.id === "k2");
    expect(k2?.startBeats).toBe(3); // tick12
    expect(k2?.pitch).toBe(74); // 相对位移 0 → 音高不变（真栈：绝对 y 现算会把音高改掉）
  });
});
