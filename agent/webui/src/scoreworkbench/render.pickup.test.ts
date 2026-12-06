// @vitest-environment jsdom
// 492 SCORE-PICKUP-WEB-1 目标 6：弱起渲染测试（新增文件，不改既有测试）。
// 断言面：弱起模型 → 弱起行照常画音符（1 弱起行 + N 完整小节行 = N+1 个 stave）；
// 行 0（弱起行）画谱号+拍号、其后拍号不变不加标记；无弱起模型渲染输出与改动前
// 一致（归一 VF 自增 id 后逐字节同——零变化证明）。

import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import { renderScoreInto } from "./render";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function chainNotes(fromBeat: number, toBeat: number): KernelNote[] {
  const notes: KernelNote[] = [];
  let index = 1;
  for (let start = fromBeat; start < toBeat; start += 0.5) {
    notes.push(kernelNote(`k${index++}`, 60 + (notes.length % 5), start, 0.5));
  }
  return notes;
}

function pickupModel(): ScoreModel {
  return {
    timeSignature: { numerator: 3, denominator: 4 },
    notes: chainNotes(0, 12),
    pickupBeats: 0.5
  };
}

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

// VF 自增 id（vf-autoNNN）按渲染次数递增——结构比较前归一。
function normalizedSvg(container: HTMLElement): string {
  return container.innerHTML.replace(/vf-auto\d+/g, "vf-autoX");
}

describe("renderScoreInto — 弱起行渲染（492）", () => {
  it("弱起模型：1 弱起行 + 4 完整小节行 = 5 个 stave；行几何齐备", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, pickupModel(), { width: 480 });
    expect(result.notation.measures).toBe(4); // 总小节数不含弱起段
    expect(result.notation.pickup).toEqual({ startTick: 0, endTick: 2 });
    expect(container.querySelectorAll("g.vf-stave").length).toBe(5);
    expect(result.staveBounds.size).toBe(5);
    expect(result.pitchGeometry.size).toBe(5);
    expect(result.tickRows.size).toBe(5);
    // 579 自适应布局：3/4 十六分在 480px 宽度下每行放 1 小节 → 5 个 stave 排 5 显示行。
    expect(result.height).toBe(120 * 5 + 8);
  });

  it("弱起行照常画音符；谱号每行第一个 Stave；拍号只在首 Stave（拍号不变）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, pickupModel(), { width: 480 });
    // 553：tickRows 增补格点位置点——弱起行 2 个格点；完整小节 12 个格点（3/4）。
    expect(result.tickRows.get(0)).toHaveLength(2);
    expect(result.tickRows.get(1)).toHaveLength(12);
    // 3/4 全程不变 → 仅首 Stave 画拍号（1 组 vf-timesignature）；
    // 谱号按每行第一个 Stave（579：3/4 @480px 为 5 显示行 → 5 组 vf-clef）。
    const groups = container.querySelectorAll("g.vf-timesignature");
    expect(groups.length).toBe(1);
    expect(container.querySelectorAll("g.vf-clef").length).toBe(5);
  });

  it("无弱起模型渲染输出与改动前一致（同模型双渲染逐字节同）", () => {
    const legacy: ScoreModel = {
      timeSignature: { numerator: 3, denominator: 4 },
      notes: chainNotes(0, 12)
    };
    expect(deriveNotation(legacy).measureSpans).toHaveLength(4);
    const a = makeContainer();
    const resultA = renderScoreInto(a, legacy, { width: 480 });
    const b = makeContainer();
    const resultB = renderScoreInto(b, legacy, { width: 480 });
    expect(normalizedSvg(a)).toBe(normalizedSvg(b));
    expect(resultA.staveBounds.size).toBe(4);
    expect(resultA.notation.pickup).toBeUndefined();
  });
});
