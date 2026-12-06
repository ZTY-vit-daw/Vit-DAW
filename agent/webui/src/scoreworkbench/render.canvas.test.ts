// @vitest-environment jsdom
// 553 SCORE-ANSWER-CANVAS-1 渲染面：多小节布局（≤2 → 每行 1 小节；>2 → 每行 4）、
// 位置点（gridAnchors/tickRows 增补格点）、拍线（data-score-beat-line）、
// 小节序号（data-score-measure-number）、全休止渲染（VexFlow wr）。
import { describe, expect, it } from "vitest";

import { renderScoreInto, type RenderResult } from "./render";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

// 行归属：staveBounds 按 y 聚组（同 y = 同一行），返回每行的 stave 数。
function rowLayout(result: RenderResult): number[][] {
  const rows = new Map<number, number[]>();
  for (const [measure, bounds] of result.staveBounds) {
    const key = Array.from(rows.keys()).find((y) => Math.abs(y - bounds.y) < 0.5) ?? bounds.y;
    const bucket = rows.get(key) ?? [];
    bucket.push(measure);
    rows.set(key, bucket);
  }
  return Array.from(rows.keys())
    .sort((a, b) => a - b)
    .map((y) => (rows.get(y) ?? []).sort((a, b) => a - b));
}

describe("553 多小节布局（565：≥3 小节改每行 2 小节）", () => {
  it("九小节 → 五行（2 / 2 / 2 / 2 / 1）；同行 Stave 范围互不重叠（卡面自动门；565 布局口径）", () => {
    const container = makeContainer();
    const result = renderScoreInto(
      container,
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 900, minTotalTicks: 9 * 16 }
    );
    expect(result.notation.measures).toBe(9);
    const rows = rowLayout(result);
    expect(rows).toHaveLength(5);
    expect(rows[0]).toHaveLength(2);
    expect(rows[1]).toHaveLength(2);
    expect(rows[2]).toHaveLength(2);
    expect(rows[3]).toHaveLength(2);
    expect(rows[4]).toHaveLength(1);
    // 同行内 x 范围互不重叠
    for (const row of rows) {
      for (let i = 1; i < row.length; i++) {
        const prev = result.staveBounds.get(row[i - 1])!;
        const cur = result.staveBounds.get(row[i])!;
        expect(cur.x).toBeGreaterThanOrEqual(prev.x + prev.width - 0.5);
      }
    }
    expect(result.height).toBe(120 * 5 + 8);
  });

  it("两小节 → 每小节一行（现状布局保持）", () => {
    const container = makeContainer();
    const result = renderScoreInto(
      container,
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 480, minTotalTicks: 32 }
    );
    const rows = rowLayout(result);
    expect(rows).toHaveLength(2);
    expect(rows[0]).toEqual([0]);
    expect(rows[1]).toEqual([1]);
  });

  it("三小节 2/4（579 自适应）：480px 每行 1（1 / 1 / 1）；560px 每行 2（2 / 1）", () => {
    const narrow = renderScoreInto(
      makeContainer(),
      { timeSignature: { numerator: 2, denominator: 4 }, notes: [] },
      { width: 480, minTotalTicks: 24 }
    );
    expect(rowLayout(narrow)).toEqual([[0], [1], [2]]);

    const wide = renderScoreInto(
      makeContainer(),
      { timeSignature: { numerator: 2, denominator: 4 }, notes: [] },
      { width: 560, minTotalTicks: 24 }
    );
    expect(rowLayout(wide)).toEqual([[0, 1], [2]]);
  });

  it("谱号只在每行第一个 Stave（5 行 9 小节 → 5 个 vf-clef）；拍号只在首行首 Stave（1 组）", () => {
    const container = makeContainer();
    renderScoreInto(
      container,
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 900, minTotalTicks: 9 * 16 }
    );
    expect(container.querySelectorAll("g.vf-clef").length).toBe(5);
    expect(container.querySelectorAll("g.vf-timesignature").length).toBe(1);
  });
});

describe("553 位置点（gridAnchors + tickRows 增补格点）", () => {
  it("稀疏小节：每格点都有 x（GhostNote 补位）、x 严格递增；符号格点 x=符号 x", () => {
    const container = makeContainer();
    const model: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [kernelNote("k1", 72, 0, 1)] };
    const result = renderScoreInto(container, model, { width: 700, minTotalTicks: 16 });
    const row0 = result.gridAnchors.get(0);
    expect(row0).toHaveLength(8); // 2/4 = 8 个 16 分格点
    expect(row0!.map((anchor) => anchor.tick)).toEqual([0, 1, 2, 3, 4, 5, 6, 7]);
    for (let i = 1; i < row0!.length; i++) {
      expect(row0![i].x).toBeGreaterThan(row0![i - 1].x);
    }
    // 符号起点（tick 0 四分音符）x = tickRows 的符号锚点 x（取符号起点）
    expect(row0![0].x).toBeCloseTo(result.tickRows.get(0)!.find(([tick]) => tick === 0)![1], 0);
    // 第二小节（全休止）也有 8 个格点
    expect(result.gridAnchors.get(1)).toHaveLength(8);
  });

  it("全休止小节：与内容小节同一公式（565——首格点=谱面 note 起点区，锚点在 stave 范围内）", () => {
    const container = makeContainer();
    const result = renderScoreInto(
      container,
      { timeSignature: { numerator: 2, denominator: 4 }, notes: [kernelNote("k1", 72, 0, 1)] },
      { width: 700, minTotalTicks: 16 }
    );
    const row1 = result.gridAnchors.get(1)!;
    expect(row1).toHaveLength(8);
    for (let i = 1; i < row1.length; i++) {
      expect(row1[i].x).toBeGreaterThan(row1[i - 1].x);
    }
    // 单调覆盖整小节跨度（公式位介于谱面 note 起终之间）
    const bounds = result.staveBounds.get(1)!;
    for (const anchor of row1) {
      expect(anchor.x).toBeGreaterThanOrEqual(bounds.x);
      expect(anchor.x).toBeLessThanOrEqual(bounds.x + bounds.width + 1);
    }
    expect(row1[0].x).toBeLessThan(row1[row1.length - 1].x);
    // 565 自动门：全休止小节与内容小节同 tick 锚点逐像素相等
    const contentRow0 = result.gridAnchors.get(0)!;
    for (let i = 0; i < row1.length; i++) {
      expect(row1[i].x).toBe(contentRow0[i].x);
    }
  });

  it("tickRows 与 gridAnchors 一致包含格点（位置点进 tickRows；既有行锚点不丢）", () => {
    const container = makeContainer();
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 0.75), kernelNote("k2", 67, 0.75, 0.25), kernelNote("k3", 71, 1.5, 0.5)]
    };
    const result = renderScoreInto(container, model, { width: 700, minTotalTicks: 24 });
    for (const [measure, anchors] of result.gridAnchors) {
      const row = result.tickRows.get(measure)!;
      expect(row.length).toBe(anchors.length);
      for (let i = 0; i < anchors.length; i++) {
        expect(row[i][0]).toBe(anchors[i].tick);
        expect(row[i][1]).toBeCloseTo(anchors[i].x, 6);
      }
    }
  });
});

describe("553 拍线与小节序号", () => {
  it("4/4 两小节空谱：6 条拍线（每小节 3 条整拍线；小节起点与终点不画）；线在谱表上下线之间", () => {
    const container = makeContainer();
    const result = renderScoreInto(
      container,
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 700, minTotalTicks: 32 }
    );
    const lines = Array.from(container.querySelectorAll("[data-score-beat-line]"));
    expect(lines).toHaveLength(6);
    // 拍线 x = 对应整拍格点 x（tick 4/8/12 与 20/24/28）
    const expectedTicks = [4, 8, 12, 20, 24, 28];
    for (let i = 0; i < lines.length; i++) {
      const tick = Number(lines[i].getAttribute("data-score-beat-tick"));
      expect(tick).toBe(expectedTicks[i]);
      const anchor = (result.gridAnchors.get(Math.floor(tick / 16)) ?? []).find((item) => item.tick === tick);
      expect(anchor).toBeDefined();
      const rect = lines[i].querySelector("rect");
      expect(rect).not.toBeNull();
      // 谱表上下线之间（行高 120，上下线 y 由 stave 几何给出；粗断言：rect 高 > 0 且 ≤ 60）
      const height = Number(rect!.getAttribute("height"));
      expect(height).toBeGreaterThan(0);
      expect(height).toBeLessThanOrEqual(60);
    }
  });

  it("2/4 模型每小节 1 条拍线；小节序号从 1 起（data-score-measure-number=1/2/3/4）", () => {
    const container = makeContainer();
    renderScoreInto(
      container,
      { timeSignature: { numerator: 2, denominator: 4 }, notes: [] },
      { width: 700, minTotalTicks: 32 }
    );
    expect(container.querySelectorAll("[data-score-beat-line]").length).toBe(4); // 每小节 1 条（2/4 中间拍）
    const numbers = Array.from(container.querySelectorAll("[data-score-measure-number]")).map((el) => el.getAttribute("data-score-measure-number"));
    expect(numbers).toEqual(["1", "2", "3", "4"]);
  });
});

describe("553 全休止渲染（R2-W → VexFlow wr）", () => {
  it("空 4/4 两小节：每个全休止事件渲染一个 rest 符元（无按拍四分休止堆叠）", () => {
    const container = makeContainer();
    const result = renderScoreInto(
      container,
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 700, minTotalTicks: 32 }
    );
    expect(result.notation.events).toHaveLength(2);
    expect(result.notation.events.every((event) => event.wholeMeasure === true)).toBe(true);
    // 每个全休止事件 = 单符元组（VF5 休止渲染为 vf-stavenote+vf-notehead 结构）
    expect(container.querySelectorAll("g.vf-stavenote").length).toBe(2);
    for (const note of Array.from(container.querySelectorAll("g.vf-stavenote"))) {
      expect(note.querySelectorAll("g.vf-notehead").length).toBe(1); // 全休止=单 glyph（非 4 个四分休止）
    }
  });

  it("既有音符渲染不变：普通事件的符号映射不受 R2-W 影响（附点/延音路径回归锚）", () => {
    const container = makeContainer();
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 0.75), kernelNote("k2", 67, 0.75, 0.25)]
    };
    const result = renderScoreInto(container, model, { width: 700, minTotalTicks: 16 });
    expect(result.notation.events.filter((event) => event.kind === "note" && event.sizeSixteenths === 3)).toHaveLength(1);
    expect(result.notation.tieGroups).toHaveLength(0);
    expect(container.innerHTML.length).toBeGreaterThan(1000);
  });
});
