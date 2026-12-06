// @vitest-environment jsdom
// 559 SCORE-BEAM-STEM-1：符杆与符杠——同拍相邻八分/十六分必须有符杆（g.vf-stem）
// 且组符杠（g.vf-beam）；不满足相邻/同拍的八分保持符杆+符尾（vf-flag）、无 beam。
// 真栈现象：beam 在 format/voice.draw 之前构造+绘制 → 音符被挂 beam 标记吞掉
// 符杆符尾，beam 自己又因无坐标画不出——两头落空。
import { describe, expect, it } from "vitest";

import { renderScoreInto } from "./render";
import type { KernelNote, ScoreModel } from "./model";

function note(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

function svgCounts(container: HTMLDivElement): { stems: number; beams: number; flags: number } {
  const svg = container.querySelector("svg");
  if (!svg) throw new Error("svg missing");
  return {
    stems: svg.querySelectorAll("g.vf-stem").length,
    beams: svg.querySelectorAll("g.vf-beam").length,
    flags: svg.querySelectorAll("g.vf-flag").length
  };
}

describe("559 同拍相邻音符的符杆与符杠", () => {
  it("同拍相邻两个八分（拍2 的 tick4/tick6）→ 两个音都有 stem 且有 beam", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [note("k1", 72, 1.0, 0.5), note("k2", 72, 1.5, 0.5)]
    };
    const container = makeContainer();
    renderScoreInto(container, model);
    const counts = svgCounts(container);
    // 应有时值的音符数=2 → 符杆=2；两音同拍相邻 → 符杠至少 1 组
    expect(counts.stems).toBe(2);
    expect(counts.beams).toBeGreaterThanOrEqual(1);
  });

  it("同拍四个十六分（拍2 的 tick4–7）→ 四个 stem 且有 beam", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [
        note("k1", 72, 1.0, 0.25),
        note("k2", 72, 1.25, 0.25),
        note("k3", 72, 1.5, 0.25),
        note("k4", 72, 1.75, 0.25)
      ]
    };
    const container = makeContainer();
    renderScoreInto(container, model);
    const counts = svgCounts(container);
    expect(counts.stems).toBe(4);
    expect(counts.beams).toBeGreaterThanOrEqual(1);
  });

  it("相邻但跨拍的八分（tick2→tick4）→ 各有 stem 与 flag、无 beam（保持符尾）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [note("k1", 72, 0.5, 0.5), note("k2", 72, 1.0, 0.5)]
    };
    const container = makeContainer();
    renderScoreInto(container, model);
    const counts = svgCounts(container);
    expect(counts.stems).toBe(2);
    expect(counts.flags).toBe(2); // 不组杠 → 八分保持符尾
    expect(counts.beams).toBe(0);
  });

  it("混拍同拍（16-8-16）→ 符杆齐全，分组按 VexFlow 默认规则", () => {
    // 拍 1 内：16 分 [0,1) → 八分 [1,3) → 16 分 [3,4)：generateBeams 对混拍的
    // 分组是 VexFlow 默认规则（卡面允许）；本用例锚定核心契约=三个音符都有符杆。
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [note("k1", 72, 0, 0.25), note("k2", 72, 0.25, 0.5), note("k3", 72, 0.75, 0.25)]
    };
    const container = makeContainer();
    renderScoreInto(container, model);
    const counts = svgCounts(container);
    expect(counts.stems).toBe(3);
    expect(counts.beams).toBeGreaterThanOrEqual(1); // VexFlow 默认分组产出
  });
});
