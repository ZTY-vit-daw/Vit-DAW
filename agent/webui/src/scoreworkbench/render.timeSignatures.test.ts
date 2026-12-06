// @vitest-environment jsdom
// 486 SCORE-METER-MAP-1：换拍号渲染测试（新增文件，不改既有测试）。
// VF5 SVG 结构（实测亲证）：每小节一 `g.vf-stave`；谱号=`g.vf-clef`；拍号=
// `g.vf-timesignature`（内含 2 个 Bravura text 符元）——它们是 stave 的兄弟组，
// 按文本 y 落点映射回 staveBounds 的小节行。
// 断言面：多段表 → 4 stave + 3 组拍号（小节 0/1/2，其中 1、2=换拍号标记）；
// 旧模型（无表/单项表）渲染输出逐一致（归一 VF 自增 id 后逐字节同——零变化证明）。

import { describe, expect, it } from "vitest";

import { renderScoreInto } from "./render";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const FIXTURE_NOTES: KernelNote[] = [
  kernelNote("m1", 72, 0, 0.5),
  kernelNote("m2", 72, 0.5, 0.5),
  kernelNote("m3", 72, 1, 0.5),
  kernelNote("m4", 72, 1.5, 0.5),
  kernelNote("m5", 72, 2, 0.5),
  kernelNote("m6", 72, 2.5, 0.5),
  kernelNote("m7", 74, 3, 1),
  kernelNote("m8", 72, 4, 1),
  kernelNote("m9", 67, 5, 0.5),
  kernelNote("m10", 67, 5.5, 0.5),
  kernelNote("m11", 67, 6, 0.75),
  kernelNote("m12", 69, 6.75, 0.25),
  kernelNote("m13", 65, 7, 0.5),
  kernelNote("m14", 65, 7.5, 0.5),
  kernelNote("m15", 60, 8, 1)
];

const fixtureModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: FIXTURE_NOTES,
  timeSignatures: [
    { startBeat: 0, numerator: 2, denominator: 4 },
    { startBeat: 2, numerator: 3, denominator: 4 },
    { startBeat: 5, numerator: 2, denominator: 4 }
  ]
};

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

// VF 自增 id（vf-autoNNN）按渲染次数递增——结构比较前归一。
function normalizedSvg(container: HTMLElement): string {
  return container.innerHTML.replace(/vf-auto\d+/g, "vf-autoX");
}

// 每个 vf-timesignature 组 → 其所在小节（首个 text 的 (x,y) 落进哪个 staveBounds）。
// 553：多小节一行后同一显示行内有多个 Stave（y 不再唯一），改按 (x, y) 定位。
function timeSignatureMeasures(container: HTMLElement, result: ReturnType<typeof renderScoreInto>): number[] {
  const groups = Array.from(container.querySelectorAll("g.vf-timesignature"));
  return groups.map((group) => {
    const textY = Number(group.querySelector("text")?.getAttribute("y") ?? Number.NaN);
    const textX = Number(group.querySelector("text")?.getAttribute("x") ?? Number.NaN);
    for (const [measure, bounds] of result.staveBounds) {
      if (
        textY >= bounds.y &&
        textY <= bounds.y + bounds.height &&
        textX >= bounds.x &&
        textX <= bounds.x + bounds.width
      ) {
        return measure;
      }
    }
    return -1;
  });
}

describe("renderScoreInto — 换拍号标记（486）", () => {
  it("多段表：4 个 stave；拍号出现在小节 0/1/2（第 2 小节起点=3/4 标记）", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, fixtureModel, { width: 480 });
    expect(result.notation.measures).toBe(4);
    expect(container.querySelectorAll("g.vf-stave").length).toBe(4);
    expect(result.staveBounds.size).toBe(4);
    const groups = container.querySelectorAll("g.vf-timesignature");
    expect(groups.length).toBe(3); // 小节 0 + 两个换拍号小节；小节 3（2/4 延续）无标记
    // 每组拍号=分子/分母两个 Bravura 符元（上下堆叠）
    groups.forEach((group) => expect(group.querySelectorAll("text").length).toBe(2));
    // 行归属：小节 0、1、2（第 2 小节=measure 1 即 3/4 标记，第 3 小节=measure 2）
    expect(timeSignatureMeasures(container, result)).toEqual([0, 1, 2]);
  });

  it("旧模型（无表）与单项表模型渲染输出逐一致（归一 id 后零变化证明）", () => {
    const legacy: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: FIXTURE_NOTES };
    const singleEntry: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: FIXTURE_NOTES,
      timeSignatures: [{ startBeat: 0, numerator: 2, denominator: 4 }]
    };
    const containerA = makeContainer();
    const resultA = renderScoreInto(containerA, legacy, { width: 480 });
    const containerB = makeContainer();
    const resultB = renderScoreInto(containerB, singleEntry, { width: 480 });
    expect(normalizedSvg(containerB)).toBe(normalizedSvg(containerA));
    // 旧模型 9 拍 2/4 → 5 小节；拍号只在小节 0（无换拍标记）
    expect(resultA.notation.measures).toBe(5);
    expect(timeSignatureMeasures(containerA, resultA)).toEqual([0]);
  });

  it("多段表渲染确定性：两次渲染归一 id 后输出一致", () => {
    const containerA = makeContainer();
    renderScoreInto(containerA, fixtureModel, { width: 480 });
    const containerB = makeContainer();
    renderScoreInto(containerB, fixtureModel, { width: 480 });
    expect(normalizedSvg(containerB)).toBe(normalizedSvg(containerA));
  });
});
