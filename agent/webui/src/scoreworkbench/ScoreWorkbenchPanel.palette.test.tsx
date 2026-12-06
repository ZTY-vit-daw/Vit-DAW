// @vitest-environment jsdom
// 569 SCORE-PALETTE-INPUT-ONLY-1 面板面（先红后绿）：
//  1. 选中音后点时值面板 → 该音时值不变、输入时值变化、下一个落的音用新时值
//     （位置+音高+时值断言）；
//  2. 无选中点「附点」→ 输入时值附点往返（十六分网格 四分↔附点四分；八分网格
//     四分↔附点四分），下一个落的音带附点并落在拍线；八分网格下八分不可加附点
//     → 提示；十六分无附点格 → 提示；
//  3. 有选中音时「附点」维持现状（改选中音）。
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

const fixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [{ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 }] // 四分 [4,8)
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(model: ScoreModel, grid?: "eighth" | "sixteenth"): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: model, ...(grid ? { grid } : {}) }));
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0): void {
  act(() => {
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button: 0 }));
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

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

function anchorFor(model: ScoreModel, tick: number, pitch: number, grid?: "eighth" | "sixteenth"): { x: number; y: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, minTotalTicks: 32, ...(grid ? { grid } : {}) });
  const anchor = (result.gridAnchors.get(Math.floor(tick / 16)) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no anchor for tick ${tick}`);
  return { x: anchor.x, y: yForPitch(result, Math.floor(tick / 16), pitch) };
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

describe("569 时值面板只管下一个音", () => {
  it("选中音后点时值 → 该音不变、输入时值变、下一个落的音用新时值（位置+音高+时值）", () => {
    const { container } = mount(fixture);
    // 选中 k1（点其符号锚）
    fire(overlayOf(container), "pointerdown", anchorFor(fixture, 4, 74).x, anchorFor(fixture, 4, 74).y);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k1");
    clickDur(container, 2); // 点八分
    // 该音时值不变（569：面板只管下一个音）
    expect(modelOf(container).notes.find((note) => note.id === "k1")?.lengthBeats).toBe(1);
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("2"); // 输入时值已切
    expect(statusOf(container)).toContain("输入时值");
    // 下一个落的音用新时值（八分 [12,14)，位置+音高+时值）
    const point = anchorFor(fixture, 12, 72);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    const placed = modelOf(container).notes.find((note) => note.startBeats === 3);
    expect(placed).toEqual({ id: placed?.id, pitch: 72, startBeats: 3, lengthBeats: 0.5 });
  });

  it("十六分网格：无选中点附点 → 四分↔附点四分往返；下一个落的音 1.5 拍且落在拍线", () => {
    const { container } = mount(emptyModel);
    clickDur(container, 4); // 输入时值=四分
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("6"); // 附点四分
    // 下一个落的音：附点四分（1.5 拍）落在拍线
    const point = anchorFor(emptyModel, 8, 72);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    const placed = modelOf(container).notes.find((note) => note.startBeats === 2);
    expect(placed?.lengthBeats).toBe(1.5);
    expect(placed?.pitch).toBe(72);
    // 再点附点 → 回四分（往返）
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("4");
  });

  it("八分网格：四分↔附点四分往返；八分加附点 → 提示且时值不变", () => {
    const { container } = mount(emptyModel, "eighth");
    clickDur(container, 4);
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("6"); // 附点四分
    // 下一个落的音：附点四分（1.5 拍）落在拍线
    const point = anchorFor(emptyModel, 12, 72, "eighth");
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    expect(modelOf(container).notes.find((note) => note.startBeats === 3)?.lengthBeats).toBe(1.5);
    // 切回八分再加附点 → 拒绝（八分网格：附点只对四分生效）
    clickDur(container, 2);
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("2");
    expect(statusOf(container)).toContain("八分不可加附点");
  });

  it("十六分：十六分无附点格 → 提示且时值不变；有选中音时附点维持现状（改选中音）", () => {
    const { container } = mount(fixture);
    clickDur(container, 1);
    fire(container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("1");
    expect(statusOf(container)).toContain("附点");
    // 有选中音时附点=改选中音（现状）：附点八分 2↔3
    const eighthModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "e1", pitch: 67, startBeats: 2, lengthBeats: 0.5 }]
    };
    const second = mount(eighthModel);
    fire(overlayOf(second.container), "pointerdown", anchorFor(eighthModel, 8, 67).x, anchorFor(eighthModel, 8, 67).y);
    expect(rootEl(second.container).getAttribute("data-score-selection")).toBe("e1");
    fire(second.container.querySelector<HTMLElement>("[data-score-toggle-dot]")!, "click");
    expect(modelOf(second.container).notes.find((note) => note.id === "e1")?.lengthBeats).toBe(0.75);
  });
});
