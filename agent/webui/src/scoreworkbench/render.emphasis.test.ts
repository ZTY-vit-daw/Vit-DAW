// @vitest-environment jsdom
// 508 SCORE-HIGHLIGHT-1：emphasis 图层渲染单测（jsdom）。
// 断言面：pitch+onset 定位解析、琥珀样式落 SVG、未命中目标 fail-honest 披露、
// 去重/网格外/休止边界、延音链 onset 定位只高亮起始符号、无 emphasis 选项=渲染面
// 与改动前逐字符一致（基线奇偶）、推导语义零变化。
import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import type { KernelNote, ScoreModel } from "./model";
import { EMPHASIS_FILL, EMPHASIS_STROKE, renderScoreInto, type EmphasisTarget } from "./render";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const spikeModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    kernelNote("k1", 72, 0.0, 0.75),
    kernelNote("k2", 67, 0.75, 0.25),
    kernelNote("k3", 71, 1.5, 0.5),
    kernelNote("k4", 76, 2.5, 1.0),
    kernelNote("k5", 79, 3.5, 1.0)
  ]
};

// 相邻同音高对（延音链）：a=[0,2) b=[2,6) ticks → R3 延音组
const tieModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    kernelNote("a", 72, 0, 0.5),
    kernelNote("b", 72, 0.5, 1.0)
  ]
};

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

function amberGlyphCount(svg: string): number {
  return (svg.match(new RegExp(EMPHASIS_FILL, "g")) ?? []).length;
}

describe("508 emphasis layer (jsdom, presentation-only)", () => {
  it("no emphasis option = layer absent: anchors/unmatched empty, SVG identical to bare render", () => {
    const bare = renderScoreInto(makeContainer(), spikeModel);
    const withEmptyKey = renderScoreInto(makeContainer(), spikeModel, {});
    const withEmptyArray = renderScoreInto(makeContainer(), spikeModel, { emphasis: [] });
    expect(bare.emphasisAnchors).toEqual([]);
    expect(bare.emphasisUnmatched).toEqual([]);
    expect(withEmptyKey.emphasisAnchors).toEqual([]);
    // VF 自增元素 id（vf-autoXXXX）跨渲染递增——归一化后比较结构（结构面=无差异）。
    const normalize = (svg: string) => svg.replace(/vf-auto\d+/g, "vf-auto");
    expect(normalize(withEmptyArray.svg)).toBe(normalize(bare.svg));
    expect(withEmptyArray.emphasisUnmatched).toEqual([]);
    expect(amberGlyphCount(bare.svg)).toBe(0);
  });

  it("locates notes by pitch+onset and renders amber glyphs without touching derivation", () => {
    const targets: EmphasisTarget[] = [
      { pitch: 72, startBeats: 0 },
      { pitch: 76, startBeats: 2.5 }
    ];
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel, { emphasis: targets });
    // 锚点：pitch+onset 精确落符号（k1 在 m0 tick0；k4 在 m1 tick10=2.5 拍）
    expect(result.emphasisAnchors).toEqual([
      { measure: 0, tick: 0, pitch: 72, startBeats: 0 },
      { measure: 1, tick: 10, pitch: 76, startBeats: 2.5 }
    ]);
    expect(result.emphasisUnmatched).toEqual([]);
    // 样式落 SVG（填充+描边；≥2 个符号携带琥珀填充）
    expect(amberGlyphCount(result.svg)).toBeGreaterThanOrEqual(2);
    expect(result.svg).toContain(EMPHASIS_STROKE);
    const filled = container.querySelectorAll(`[fill="${EMPHASIS_FILL}"]`);
    expect(filled.length).toBeGreaterThanOrEqual(2);
    // 推导语义零变化（同模型带/不带 emphasis 的 notation 逐字段一致）
    expect(result.notation).toEqual(deriveNotation(spikeModel));
  });

  it("unmatched targets are disclosed, never silently dropped", () => {
    const result = renderScoreInto(makeContainer(), spikeModel, { emphasis: [{ pitch: 60, startBeats: 0 }] });
    expect(result.emphasisAnchors).toEqual([]);
    expect(result.emphasisUnmatched).toEqual([{ pitch: 60, startBeats: 0 }]);
    expect(amberGlyphCount(result.svg)).toBe(0);
  });

  it("rejects off-grid onsets and rest positions as unmatched (no float tolerance)", () => {
    const result = renderScoreInto(makeContainer(), spikeModel, {
      emphasis: [
        { pitch: 72, startBeats: 0.3 }, // 网格外 → 不命中
        { pitch: 67, startBeats: 1.0 } // 该拍位置无此音高 → 不命中
      ]
    });
    expect(result.emphasisAnchors).toEqual([]);
    expect(result.emphasisUnmatched).toHaveLength(2);
  });

  it("dedupes duplicate targets to a single anchor", () => {
    const result = renderScoreInto(makeContainer(), spikeModel, {
      emphasis: [
        { pitch: 72, startBeats: 0 },
        { pitch: 72, startBeats: 0 }
      ]
    });
    expect(result.emphasisAnchors).toHaveLength(1);
    expect(result.emphasisUnmatched).toEqual([]);
  });

  it("onset targeting on a tie chain highlights only the onset symbol", () => {
    const onset = renderScoreInto(makeContainer(), tieModel, { emphasis: [{ pitch: 72, startBeats: 0 }] });
    expect(onset.emphasisAnchors).toEqual([{ measure: 0, tick: 0, pitch: 72, startBeats: 0 }]);
    const midChain = renderScoreInto(makeContainer(), tieModel, { emphasis: [{ pitch: 72, startBeats: 0.5 }] });
    expect(midChain.emphasisAnchors).toEqual([{ measure: 0, tick: 2, pitch: 72, startBeats: 0.5 }]);
  });

  it("rest positions never match (kind guard) and pitch must equal exactly", () => {
    // 空谱：全休止填充——任何 pitch 目标都不命中
    const restOnly: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };
    const result = renderScoreInto(makeContainer(), restOnly, { emphasis: [{ pitch: 60, startBeats: 0 }] });
    expect(result.emphasisAnchors).toEqual([]);
    expect(result.emphasisUnmatched).toEqual([{ pitch: 60, startBeats: 0 }]);
  });

  it("pickup model: onset in the pickup row resolves on measure 0 (row semantics unchanged)", () => {
    const pickupModel: ScoreModel = {
      timeSignature: { numerator: 3, denominator: 4 },
      pickupBeats: 0.5,
      notes: [
        kernelNote("p1", 69, 0.5, 0.5),
        kernelNote("p2", 71, 1.0, 2.0)
      ]
    };
    const expectedMeasure = deriveNotation(pickupModel).events.find((event) => event.tick === 2)?.measure;
    const result = renderScoreInto(makeContainer(), pickupModel, { emphasis: [{ pitch: 69, startBeats: 0.5 }] });
    expect(result.emphasisAnchors).toHaveLength(1);
    expect(result.emphasisAnchors[0].tick).toBe(2);
    expect(result.emphasisAnchors[0].measure).toBe(expectedMeasure);
  });
});
