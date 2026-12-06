// @vitest-environment jsdom
// 566 EDITOR-GENERIC-PALETTE-1 B 渲染面：R1.6 长音单符号落到 VexFlow（w/h/h·/hr），
// 不再以延音链呈现；符号数=推导事件数。DERIVATION_RULES.md §2 整组单符号表。
import { describe, expect, it } from "vitest";

import { renderScoreInto } from "./render";
import type { ScoreModel } from "./model";

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

function model(numerator: number, notes: Array<{ startBeats: number; lengthBeats: number; pitch?: number }>): ScoreModel {
  return {
    timeSignature: { numerator, denominator: 4 },
    notes: notes.map((note, index) => ({
      id: `k${index + 1}`,
      pitch: note.pitch ?? 72,
      startBeats: note.startBeats,
      lengthBeats: note.lengthBeats
    }))
  };
}

function staveNoteCount(svgContainer: HTMLElement): number {
  return svgContainer.querySelectorAll("g.vf-stavenote").length;
}

describe("566 B 长音单符号渲染（R1.6）", () => {
  it("4/4 第 1–2 拍二分：二分音符 1 个 + 后半小节二分休止 1 个（旧实现为 4 个符号）", () => {
    const container = makeContainer();
    renderScoreInto(container, model(4, [{ startBeats: 0, lengthBeats: 2 }]), { width: 720 });
    expect(staveNoteCount(container)).toBe(2);
  });

  it("4/4 整小节全音符：渲染 1 个符号", () => {
    const container = makeContainer();
    renderScoreInto(container, model(4, [{ startBeats: 0, lengthBeats: 4 }]), { width: 720 });
    expect(staveNoteCount(container)).toBe(1);
  });

  it("3/4 整小节附点二分：渲染 1 个符号", () => {
    const container = makeContainer();
    renderScoreInto(container, model(3, [{ startBeats: 0, lengthBeats: 3 }]), { width: 720 });
    expect(staveNoteCount(container)).toBe(1);
  });

  it("2/4 整小节二分：渲染 1 个符号", () => {
    const container = makeContainer();
    renderScoreInto(container, model(2, [{ startBeats: 0, lengthBeats: 2 }]), { width: 720 });
    expect(staveNoteCount(container)).toBe(1);
  });

  it("4/4 第 1–2 拍空档 → 二分休止单符号（音符 1 + 休止 2 = 3 个符号）", () => {
    const container = makeContainer();
    renderScoreInto(container, model(4, [{ startBeats: 2, lengthBeats: 1 }]), { width: 720 });
    // 事件：rest:8 @0、note:4 @8、rest:4 @12 → 3 个符号（二分休止+四分+四分休止）。
    expect(staveNoteCount(container)).toBe(3);
  });

  it("整小节空仍是全休止单符号（R2-W 优先）", () => {
    const empty4 = makeContainer();
    renderScoreInto(empty4, model(4, []), { width: 720 });
    expect(staveNoteCount(empty4)).toBe(1);
  });
});
