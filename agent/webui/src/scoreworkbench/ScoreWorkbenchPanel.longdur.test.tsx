// @vitest-environment jsdom
// 566 EDITOR-GENERIC-PALETTE-1 B 面板面：全时值面板 + 长音落点吸附（R1.6 常规分组）。
// 二分/附点二分/全音符只落在其常规分组起点（B7），否则落不下并提示；普通时值
// 沿用 561 吸附口径。4/4、3/4、2/4 三种拍号。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const empty44: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
const empty34: ScoreModel = { timeSignature: { numerator: 3, denominator: 4 }, notes: [] };
const empty24: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(initialModel: ScoreModel): { container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel }));
  });
  return { container };
}

function fire(targetEl: HTMLElement, type: string, options: { clientX?: number; clientY?: number; key?: string } = {}): void {
  act(() => {
    if (type === "keydown") {
      targetEl.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key: options.key ?? "Enter" }));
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

function durValues(container: HTMLElement): string[] {
  return [...container.querySelectorAll<HTMLElement>("[data-score-dur]")].map((el) => el.getAttribute("data-score-dur") ?? "");
}

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

function anchorAtTick(tick: number, model: ScoreModel): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720 });
  const measure = result.notation.measureSpans.findIndex((span) => tick >= span.startTick && tick < span.endTick);
  const anchor = (result.gridAnchors.get(measure) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return anchor.x;
}

function yOf(model: ScoreModel, measure: number, pitch = 72): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720 });
  return yForPitch(result, measure, pitch);
}

function placeAt(container: HTMLElement, model: ScoreModel, tick: number, measure: number): void {
  fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(tick, model) + 1, clientY: yOf(model, measure) });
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

describe("566 B 全时值面板（十六分网格缺省）", () => {
  it("缺省面板补齐全音符/二分/附点二分（+ 既有四分/附点四分/八分/附点八分/十六分）", () => {
    const { container } = mount(empty44);
    expect(durValues(container)).toEqual(["16", "12", "8", "6", "4", "3", "2", "1"]);
  });
});

describe("566 B 4/4 长音落点吸附（第 1–2 / 3–4 拍二分、整小节全音符）", () => {
  it("二分可落第 3 拍（tick 8）", () => {
    const { container } = mount(empty44);
    clickDur(container, 8);
    placeAt(container, empty44, 8, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(2);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("二分点在第 2 拍（非分组点）→ 吸附到最近常规分组起点（第 1 或 3 拍）", () => {
    const { container } = mount(empty44);
    clickDur(container, 8);
    placeAt(container, empty44, 4, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect([0, 2]).toContain(notes[0].startBeats);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("全音符可落整小节起点（tick 0）", () => {
    const { container } = mount(empty44);
    clickDur(container, 16);
    placeAt(container, empty44, 0, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(4);
  });

  it("全音符点在第 3 拍 → 吸附到整小节起点（唯一常规分组起点）", () => {
    const { container } = mount(empty44);
    clickDur(container, 16);
    placeAt(container, empty44, 8, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(4);
  });

  it("4/4 附点二分无常规分组 → 落不下并提示整小节（无有效起点，不写入）", () => {
    const { container } = mount(empty44);
    clickDur(container, 12);
    placeAt(container, empty44, 0, 0);
    expect(modelOf(container).notes).toHaveLength(0);
    expect(statusOf(container)).toContain("整小节");
  });
});

describe("566 B 3/4 长音落点吸附（第 1–2 拍二分、整小节附点二分）", () => {
  it("二分可落第 1 拍（tick 0）", () => {
    const { container } = mount(empty34);
    clickDur(container, 8);
    placeAt(container, empty34, 0, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("二分点在第 2 拍 → 吸附到第 1 拍（唯一常规分组起点）", () => {
    const { container } = mount(empty34);
    clickDur(container, 8);
    placeAt(container, empty34, 4, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("附点二分可落整小节起点（tick 0）", () => {
    const { container } = mount(empty34);
    clickDur(container, 12);
    placeAt(container, empty34, 0, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].lengthBeats).toBe(3);
  });

  it("附点二分点在第 2 拍 → 吸附到整小节起点", () => {
    const { container } = mount(empty34);
    clickDur(container, 12);
    placeAt(container, empty34, 4, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(3);
  });

  it("3/4 全音符无常规分组 → 落不下并提示（不写入）", () => {
    const { container } = mount(empty34);
    clickDur(container, 16);
    placeAt(container, empty34, 0, 0);
    expect(modelOf(container).notes).toHaveLength(0);
    expect(statusOf(container)).toContain("整小节");
  });
});

describe("566 B 2/4 长音落点吸附（整小节二分）", () => {
  it("二分可落整小节起点（tick 0）", () => {
    const { container } = mount(empty24);
    clickDur(container, 8);
    placeAt(container, empty24, 0, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("二分点在第 2 拍 → 吸附到整小节起点", () => {
    const { container } = mount(empty24);
    clickDur(container, 8);
    placeAt(container, empty24, 4, 0);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(2);
  });

  it("2/4 附点二分无常规分组 → 落不下并提示（不写入）", () => {
    const { container } = mount(empty24);
    clickDur(container, 12);
    placeAt(container, empty24, 0, 0);
    expect(modelOf(container).notes).toHaveLength(0);
    expect(statusOf(container)).toContain("整小节");
  });
});

describe("566 B 光标逐音写入同样受长音分组约束", () => {
  it("四分写入后光标到 tick 4；切全音符按回车 → 落不下并提示（不写入）", () => {
    const { container } = mount(empty44);
    clickDur(container, 4);
    fire(rootEl(container), "keydown", { key: "Enter" });
    expect(modelOf(container).notes).toHaveLength(1);
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("4");
    clickDur(container, 16);
    fire(rootEl(container), "keydown", { key: "Enter" });
    expect(modelOf(container).notes).toHaveLength(1);
    expect(statusOf(container)).toContain("整小节起点");
  });
});
