// @vitest-environment jsdom
// 554 SCORE-ENTRY-CARET-1 渲染面：任务网格位置点（grid="eighth" → 偶数 tick 格点）、
// 最近位置点吸附（nearestGridAnchor）、hitTest 吸附不再走「连续换算+四舍五入」。
import { describe, expect, it } from "vitest";

import { durationCompatibleModulus, hitTest, nearestGridAnchor, renderScoreInto, snapAnchorForDuration } from "./render";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

const sparseModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [kernelNote("k1", 72, 0, 1)] };

describe("554 位置点按任务网格（grid 选项）", () => {
  it("grid='eighth'：位置点只落偶数 tick（八分网格），数量=每小节 tick 数一半", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    expect(result.notation.measures).toBe(2);
    for (const [measure, anchors] of result.gridAnchors) {
      expect(anchors).toHaveLength(8); // 4/4 = 16 tick → 8 个八分格点
      for (const anchor of anchors) {
        expect((anchor.tick - measure * 16) % 2).toBe(0); // 小节内相对位置为偶数
      }
      expect(anchors.map((a) => a.tick)).toEqual(
        Array.from({ length: 8 }, (_, i) => measure * 16 + i * 2)
      );
    }
  });

  it("grid 缺省（sixteenth）：位置点=每个 tick（现状，553 行为）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32 });
    const anchors = result.gridAnchors.get(0)!;
    expect(anchors.map((a) => a.tick)).toEqual([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]);
  });

  it("eighth 网格下既有 16 分内容照常渲染（符号锚点仍在 tickRows，位置点不吞符号）", () => {
    const container = makeContainer();
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 0.75), kernelNote("k2", 67, 0.75, 0.25)]
    };
    const result = renderScoreInto(container, model, { width: 720, grid: "eighth" });
    // 符号起点（tick 0 与 tick 3=0.75 拍的十六分）仍在 tickRows 中
    const row = result.tickRows.get(0)!;
    expect(row.some(([tick]) => tick === 3)).toBe(true);
    // 位置点（gridAnchors）只有偶数 tick
    expect(result.gridAnchors.get(0)!.every((a) => a.tick % 2 === 0)).toBe(true);
  });

  it("nearestGridAnchor：按 x 取最近位置点（含行外夹逼）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    const anchors = result.gridAnchors.get(0)!;
    const [a0, a1] = anchors;
    // 两点之间 60% 处 → 近端为 a1
    const mid = a0.x + (a1.x - a0.x) * 0.6;
    expect(nearestGridAnchor(result, 0, mid)?.tick).toBe(a1.tick);
    expect(nearestGridAnchor(result, 0, a0.x - 1000)?.tick).toBe(a0.tick);
    expect(nearestGridAnchor(result, 0, anchors[anchors.length - 1].x + 1000)?.tick).toBe(anchors[anchors.length - 1].tick);
    // 几何缺席 → null
    expect(nearestGridAnchor(result, 99, 10)).toBeNull();
  });

  it("hitTest：eighth 网格下点击吸附到偶数 tick（不出现 1/3 等奇数 tick）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    const anchors = result.gridAnchors.get(0)!;
    const [a0, a1] = anchors;
    const bounds = result.staveBounds.get(0)!;
    // 在 a0 与 a1 之间偏 a1 的 x 点击（16 分下会吸附 tick1，八分下必须吸附 tick2）
    const x = a0.x + (a1.x - a0.x) * 0.6;
    const y = bounds.y + 20;
    const hit = hitTest(result, x, y);
    expect(hit).not.toBeNull();
    expect(hit!.measure).toBe(0);
    expect(hit!.tick % 2).toBe(0);
    expect(hit!.tick).toBeGreaterThan(0);
  });
});

// 561 SCORE-DUR-SNAP-1：时值相容吸附——候补位置点 = 任务网格位置点 ∩ 与时值相容
// 的起点。点击落音 / 悬停虚影 / 拖动落位共用本函数（面板 snapPlacementTick）。
describe("561 时值相容吸附（snapAnchorForDuration / durationCompatibleModulus）", () => {
  it("时值→相容模数：四分/附点四分/附点八分=拍线（4）；八分=半拍（2）；十六分=任意（1）", () => {
    expect(durationCompatibleModulus(4)).toBe(4);
    expect(durationCompatibleModulus(6)).toBe(4);
    expect(durationCompatibleModulus(3)).toBe(4);
    expect(durationCompatibleModulus(2)).toBe(2);
    expect(durationCompatibleModulus(1)).toBe(1);
  });

  it("选四分、点在拍线右侧半拍位置 → 吸附到拍线位置点（tick % 4 == 0；自动门 a）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    const anchors = result.gridAnchors.get(0)!;
    const a0 = anchors.find((a) => a.tick === 0)!;
    const a2 = anchors.find((a) => a.tick === 2)!;
    const a4 = anchors.find((a) => a.tick === 4)!;
    const snapped = snapAnchorForDuration(result, 0, a2.x, 4);
    expect(snapped).not.toBeNull();
    expect(snapped!.tick % 4).toBe(0);
    expect([a0.tick, a4.tick]).toContain(snapped!.tick); // 半拍点的最近拍线 ∈ {左拍线, 右拍线}
  });

  it("选八分、同一点 → 吸附到半拍位置点（tick2；自动门 b）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    const a2 = result.gridAnchors.get(0)!.find((a) => a.tick === 2)!;
    expect(snapAnchorForDuration(result, 0, a2.x, 2)!.tick).toBe(2);
  });

  it("四分：拍线间 60% 处 → 取右侧拍线（并列取右与 nearestGridAnchor 同口径）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    const anchors = result.gridAnchors.get(0)!;
    const a0 = anchors.find((a) => a.tick === 0)!;
    const a4 = anchors.find((a) => a.tick === 4)!;
    const x = a0.x + (a4.x - a0.x) * 0.6;
    expect(snapAnchorForDuration(result, 0, x, 4)!.tick).toBe(4);
  });

  it("十六分网格：十六分任意格点可落（tick1）；四分/附点八分仍只落拍线", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32 });
    const anchors = result.gridAnchors.get(0)!;
    const a1 = anchors.find((a) => a.tick === 1)!;
    expect(snapAnchorForDuration(result, 0, a1.x, 1)!.tick).toBe(1);
    expect(snapAnchorForDuration(result, 0, a1.x, 4)!.tick % 4).toBe(0);
    expect(snapAnchorForDuration(result, 0, a1.x, 3)!.tick % 4).toBe(0);
  });

  it("几何缺席（未知小节）→ null（调用方回退 554 路径）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, sparseModel, { width: 720, minTotalTicks: 32, grid: "eighth" });
    expect(snapAnchorForDuration(result, 99, 10, 2)).toBeNull();
  });
});
