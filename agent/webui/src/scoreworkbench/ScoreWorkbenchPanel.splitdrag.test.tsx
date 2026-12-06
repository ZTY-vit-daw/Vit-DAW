// @vitest-environment jsdom
// 587 SCORE-SPLIT-DRAG-1 面板面（先红后绿）：拆分后的音符必须能纵向拖动改音高。
//
// 根因（真浏览器复现，见 coord/runs/587-SCORE-SPLIT-DRAG-1/README.md）：拆分可以
// 产生「起点不在该时值相容网格点」的音符（四分在内部 tick1 处拆开 → 余段
// [1,4) 附点八分，起点不在拍线；八分可落在奇数 tick）。旧实现拖动松手时无条件按
// 561 时值相容吸附重算时间位 → tick1 被算成 tick0（附点八分只认拍线）/ tick21 被算成
// tick20 或 22（八分只认偶数 tick）→ 竖向拖动被误判 tickChanged → 走 dragNote 重叠
// 判定 → 与相邻音重叠 → 整次落位（含音高改动）被拒 → 用户看到「拆完拖不动」。
// 修法：拖动落位口径=指针仍在本音起点格点则保持起点 tick（无横向移动意图）；移到
// 别的格点才按时值相容吸附（561 拖动语义不变）。hitTest/最近网格锚点不是根因
// （真浏览器实测符头中心 = 锚点 + 5.9px，偏差 ≤0.4px）。
//
// 坐标口径与既有 jsdom 测试一致：renderScoreInto 同模型确定性布局反算；rect 全 0
// → client 坐标=渲染坐标；符头点击位置 = 锚点 + NOTEHEAD_CENTER_OFFSET_PX。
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
import { NOTEHEAD_CENTER_OFFSET_PX, renderScoreInto, yForPitch, type RenderResult } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// 一个四分 C4 [0,1)（tick [0,4)），16 分网格。
const quarter: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [{ id: "p1", pitch: 60, startBeats: 0, lengthBeats: 1 }]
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

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0, button = 0): boolean {
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button });
  act(() => {
    target.dispatchEvent(event);
  });
  return event.defaultPrevented;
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

// 同面板确定性布局（jsdom 无布局读数 → computeScoreRenderWidth=720，与
// renderScoreInto 缺省 width 一致）。
function resultOf(model: ScoreModel): RenderResult {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  return renderScoreInto(scratch, model, { grid: "sixteenth" });
}

function anchorX(result: RenderResult, tick: number): number {
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return anchor.x;
}

function stepYOf(result: RenderResult): number {
  return result.pitchGeometry.get(0)?.stepY ?? 5;
}

// 符头中心点击位置（真栈点击的就是可见符头中心；jsdom 里同一几何常量）。
function headPoint(model: ScoreModel, tick: number, pitch: number): { x: number; y: number; result: RenderResult } {
  const result = resultOf(model);
  return { x: anchorX(result, tick) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, pitch), result };
}

// 网格锚点位置（右键拆分/时间位拖动口径；既有测试同一口径）。
function tickPoint(model: ScoreModel, tick: number, pitch: number): { x: number; y: number } {
  const result = resultOf(model);
  return { x: anchorX(result, tick), y: yForPitch(result, 0, pitch) };
}

// 纵向拖动：按下符头中心 → 上移 steps 个音级 → 松开（真栈鼠标序列）。
function dragVertically(container: HTMLElement, start: { x: number; y: number }, steps: number, stepY: number): void {
  fire(overlayOf(container), "pointerdown", start.x, start.y);
  fire(overlayOf(container), "pointermove", start.x, start.y - steps * stepY);
  fire(overlayOf(container), "pointerup", start.x, start.y - steps * stepY);
}

async function flush(): Promise<void> {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });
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

describe("587 拆分产生的音符拖动改音高", () => {
  it("四分在内部 tick1 处拆开 → 余段附点八分（起点不在拍线）竖直拖动必须改音高、时间位不变", () => {
    const { container } = mount(quarter);
    // 右键四分内部第一个 16 分格点（tick1）→ p1 [0,0.25) + p1#split-1 [0.25,1) 附点八分
    const split = tickPoint(quarter, 1, 60);
    fire(overlayOf(container), "pointerdown", split.x, split.y, 2);
    fire(overlayOf(container), "contextmenu", split.x, split.y, 2);
    const splitModel = modelOf(container);
    expect(splitModel.notes.find((note) => note.id === "p1")).toEqual({ id: "p1", pitch: 60, startBeats: 0, lengthBeats: 0.25 });
    expect(splitModel.notes.find((note) => note.id === "p1#split-1")).toEqual({
      id: "p1#split-1",
      pitch: 60,
      startBeats: 0.25,
      lengthBeats: 0.75
    });
    // 余段符头（tick1）竖直上拖 2 个音级 → C4→E4
    const head = headPoint(splitModel, 1, 60);
    const stepY = stepYOf(head.result);
    fire(overlayOf(container), "pointerdown", head.x, head.y);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("p1#split-1");
    fire(overlayOf(container), "pointermove", head.x, head.y - 2 * stepY);
    fire(overlayOf(container), "pointerup", head.x, head.y - 2 * stepY);
    const after = modelOf(container);
    // 音高必须改变，且时间位不得漂移（旧实现被 561 时值相容吸附把 tick1 算成 tick0 →
    // 与 p1 [0,1) 重叠 →「这里已有音」→ 音高改动一并丢弃）
    expect(after.notes.find((note) => note.id === "p1#split-1")).toEqual({
      id: "p1#split-1",
      pitch: 64,
      startBeats: 0.25,
      lengthBeats: 0.75
    });
    expect(after.notes.find((note) => note.id === "p1")).toEqual({ id: "p1", pitch: 60, startBeats: 0, lengthBeats: 0.25 });
    expect(statusOf(container)).toContain("音高");
  });

  it("奇数 tick 起的八分（相邻音占位）竖直拖动必须改音高、不得误移时间位", () => {
    // a0 四分 [0,1)；a1 八分起点 tick5（0.25 拍偏移，时值相容网格点为偶数 tick）；
    // a2 十六分 tick7 紧邻 a1 → 旧实现松手吸附 tick6 → [6,8) 与 a2 重叠 → 拒绝。
    const dense: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [
        { id: "a0", pitch: 60, startBeats: 0, lengthBeats: 1 },
        { id: "a1", pitch: 62, startBeats: 1.25, lengthBeats: 0.5 },
        { id: "a2", pitch: 64, startBeats: 1.75, lengthBeats: 0.25 }
      ]
    };
    const { container } = mount(dense);
    const head = headPoint(dense, 5, 62);
    dragVertically(container, head, 2, stepYOf(head.result));
    const after = modelOf(container);
    expect(after.notes.find((note) => note.id === "a1")).toEqual({ id: "a1", pitch: 65, startBeats: 1.25, lengthBeats: 0.5 });
    expect(after.notes.find((note) => note.id === "a0")).toEqual({ id: "a0", pitch: 60, startBeats: 0, lengthBeats: 1 });
    expect(after.notes.find((note) => note.id === "a2")).toEqual({ id: "a2", pitch: 64, startBeats: 1.75, lengthBeats: 0.25 });
    expect(statusOf(container)).not.toContain("这里已有音");
  });
});

describe("587 卡面复现（四分拆两次成十六分）与四分/八分拖动回归", () => {
  it("四分右键拆两次成两个十六分 → 两个十六分符头竖直拖动都能改音高（只改该音）", () => {
    const { container } = mount(quarter);
    // 第一次拆：四分中点 tick2 → 两个八分
    const mid = tickPoint(quarter, 2, 60);
    fire(overlayOf(container), "pointerdown", mid.x, mid.y, 2);
    fire(overlayOf(container), "contextmenu", mid.x, mid.y, 2);
    let model = modelOf(container);
    expect(model.notes).toHaveLength(2);
    expect(model.notes.find((note) => note.id === "p1")?.lengthBeats).toBe(0.5);
    expect(model.notes.find((note) => note.id === "p1#split-2")?.startBeats).toBe(0.5);
    // 第二次拆：第一个八分中点 tick1 → 两个十六分
    const mid1 = tickPoint(model, 1, 60);
    fire(overlayOf(container), "pointerdown", mid1.x, mid1.y, 2);
    fire(overlayOf(container), "contextmenu", mid1.x, mid1.y, 2);
    model = modelOf(container);
    expect(model.notes.map((note) => note.id).sort()).toEqual(["p1", "p1#split-1", "p1#split-2"]);
    // 第二个十六分 [1,2) 符头竖直拖 2 音级 → C4→E4（只改该音）
    const second = headPoint(model, 1, 60);
    dragVertically(container, second, 2, stepYOf(second.result));
    let after = modelOf(container);
    expect(after.notes.find((note) => note.id === "p1#split-1")).toEqual({
      id: "p1#split-1",
      pitch: 64,
      startBeats: 0.25,
      lengthBeats: 0.25
    });
    expect(after.notes.find((note) => note.id === "p1")).toEqual({ id: "p1", pitch: 60, startBeats: 0, lengthBeats: 0.25 });
    expect(after.notes.find((note) => note.id === "p1#split-2")).toEqual({ id: "p1#split-2", pitch: 60, startBeats: 0.5, lengthBeats: 0.5 });
    // 第一个十六分 [0,1) 符头同样可拖（下拖 2 音级 → C4→A3? 下行两级 = A3/57）
    const first = headPoint(after, 0, 60);
    fire(overlayOf(container), "pointerdown", first.x, first.y);
    fire(overlayOf(container), "pointermove", first.x, first.y + 2 * stepYOf(first.result));
    fire(overlayOf(container), "pointerup", first.x, first.y + 2 * stepYOf(first.result));
    after = modelOf(container);
    expect(after.notes.find((note) => note.id === "p1")?.pitch).toBe(57);
    expect(after.notes.find((note) => note.id === "p1")?.startBeats).toBe(0);
    expect(after.notes.find((note) => note.id === "p1#split-1")?.pitch).toBe(64);
  });

  it("四分/八分既有拖动仍可用：四分横拖落格、八分竖拖改音高、重叠目标仍拒绝（561）", () => {
    const fixture: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [
        { id: "q1", pitch: 60, startBeats: 0, lengthBeats: 1 },
        { id: "e1", pitch: 64, startBeats: 2, lengthBeats: 0.5 },
        { id: "e2", pitch: 67, startBeats: 2.5, lengthBeats: 0.5 }
      ]
    };
    const { container } = mount(fixture);
    // 四分横拖：tick0 → tick12（第二节第 1 拍空位）
    const qDown = headPoint(fixture, 0, 60);
    const qUp = tickPoint(fixture, 12, 60);
    fire(overlayOf(container), "pointerdown", qDown.x, qDown.y);
    fire(overlayOf(container), "pointerup", qUp.x, qUp.y);
    let after = modelOf(container);
    expect(after.notes.find((note) => note.id === "q1")?.startBeats).toBe(3);
    expect(after.notes.find((note) => note.id === "q1")?.pitch).toBe(60);
    // 八分竖拖改音高（时间位不变）
    const eDown = headPoint(after, 8, 64);
    dragVertically(container, eDown, 2, stepYOf(eDown.result));
    after = modelOf(container);
    expect(after.notes.find((note) => note.id === "e1")).toEqual({ id: "e1", pitch: 67, startBeats: 2, lengthBeats: 0.5 });
    expect(after.notes.find((note) => note.id === "e2")).toEqual({ id: "e2", pitch: 67, startBeats: 2.5, lengthBeats: 0.5 });
    // 561 拖动重叠仍拒绝：把 e1 [8,10) 拖到 tick10（e2 占位）→ 不移动 + 固定提示
    const eHead = headPoint(after, 8, 67);
    const occupied = tickPoint(after, 10, 67);
    fire(overlayOf(container), "pointerdown", eHead.x, eHead.y);
    fire(overlayOf(container), "pointerup", occupied.x, occupied.y);
    after = modelOf(container);
    expect(after.notes.find((note) => note.id === "e1")).toEqual({ id: "e1", pitch: 67, startBeats: 2, lengthBeats: 0.5 });
    expect(statusOf(container)).toContain("这里已有音");
  });
});
