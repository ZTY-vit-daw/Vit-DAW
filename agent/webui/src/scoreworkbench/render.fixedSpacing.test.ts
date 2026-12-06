// @vitest-environment jsdom
// 565 SCORE-GHOST-WYSIWYG-1 渲染面（先红后绿）：固定间距布局（567 REPORT C1）。
//  - 模型 A 与 A+一音：相同 tick 的锚点 x 完全相等（空小节↔内容小节切换是现状
//    主漂移源，落第一个音全体格点移动 ≤24.79px——jsdom 同样走不同代码路径可红）；
//  - 八分网格 + 网格外十六分：锚点与网外音的 tickRows x 都只由 tick 决定；
//  - 多小节全链路：≥3 小节改每行 2 小节（4 小节 = 两行两小节），行内/跨内容锚点
//    相等。
// jsdom 字形宽度为 0：只断相等/结构，不断绝对像素位置（567 报告口径）。
import { describe, expect, it } from "vitest";

import {
  BARLINE_RIGHT_MARGIN_PX,
  FIRST_SLOT_LEFT_PADDING_PX,
  NOTEHEAD_WIDTH_PX,
  renderScoreInto
} from "./render";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

// 逐 tick 比较（同 tick 集、逐像素相等；不同集直接失败并列出差异）。
function expectAnchorsEqual(label: string, a: Map<number, { tick: number; x: number }[]>, b: Map<number, { tick: number; x: number }[]>): void {
  expect(a.size).toBe(b.size);
  for (const [measure, anchorsA] of a) {
    const anchorsB = b.get(measure)!;
    expect(anchorsB).toBeDefined();
    expect(`${label} m${measure} 数量`).toBe(`${label} m${measure} 数量`);
    expect(anchorsA.length).toBe(anchorsB.length);
    for (let i = 0; i < anchorsA.length; i++) {
      expect(anchorsA[i].tick).toBe(anchorsB[i].tick);
      expect(anchorsA[i].x).toBe(anchorsB[i].x);
    }
  }
}

describe("565 固定间距布局（C1：锚点只由 tick 决定）", () => {
  it("空小节（全休止）与落第一个音后：gridAnchors 逐 tick x 完全相等（卡面自动门）", () => {
    const empty: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
    const withOne: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [kernelNote("k1", 72, 0, 1)] };
    const a = renderScoreInto(makeContainer(), empty, { width: 700, minTotalTicks: 32 });
    const b = renderScoreInto(makeContainer(), withOne, { width: 700, minTotalTicks: 32 });
    expectAnchorsEqual("空vs一音", a.gridAnchors, b.gridAnchors);
    // tickRows 的格点部分同样相等（游标/虚影共用）
    for (const [measure, rowA] of a.tickRows) {
      const rowB = b.tickRows.get(measure)!;
      for (let i = 0; i < rowA.length; i++) {
        expect(rowA[i][0]).toBe(rowB[i][0]);
        expect(rowA[i][1]).toBe(rowB[i][1]);
      }
    }
  });

  it("模型 A 与 A+一音（内容小节→内容小节）：同 tick x 完全相等；跨小节互不牵动", () => {
    const a: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 1)]
    };
    const b: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 1), kernelNote("k2", 67, 1, 1)]
    };
    const ra = renderScoreInto(makeContainer(), a, { width: 700, minTotalTicks: 32 });
    const rb = renderScoreInto(makeContainer(), b, { width: 700, minTotalTicks: 32 });
    expectAnchorsEqual("AvsA+", ra.gridAnchors, rb.gridAnchors);
  });

  it("八分网格 + 网格外十六分：加/去网外音锚点不动；网外音 tickRows x 落在其 tick 的公式位（锚点线性内插）", () => {
    const base: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [kernelNote("k1", 72, 0, 1)] };
    const withOff: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 1), kernelNote("off", 67, 0.75, 0.25)]
    };
    const rb = renderScoreInto(makeContainer(), base, { width: 700, minTotalTicks: 32, grid: "eighth" });
    const ro = renderScoreInto(makeContainer(), withOff, { width: 700, minTotalTicks: 32, grid: "eighth" });
    expectAnchorsEqual("网外音", rb.gridAnchors, ro.gridAnchors);
    // 网外音（rel tick 3）的 x = 锚点公式位 = tick2 与 tick4 锚点的中点（同公式插值）
    const anchors = ro.gridAnchors.get(0)!;
    const a2 = anchors.find((item) => item.tick === 2)!;
    const a4 = anchors.find((item) => item.tick === 4)!;
    const offRow = ro.tickRows.get(0)!.find(([tick]) => tick === 3);
    expect(offRow).toBeDefined();
    expect(offRow![1]).toBe(a2.x + ((a4.x - a2.x) * (3 - 2)) / (4 - 2));
  });

  it("565 返修：anchors/tickRows 读回实际绘制位置（getAbsoluteX ±0.5px；红时量出双加偏移）", () => {
    // 空小节（全休止）+ 内容小节 + 网格外十六分——三类一起盖。
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 1), kernelNote("off", 67, 0.75, 0.25)]
    };
    const result = renderScoreInto(makeContainer(), model, { width: 700, minTotalTicks: 32, grid: "eighth" });
    // anchors（ghost 格点）逐 tick == 实际绘制 x（getAbsoluteX）
    for (const drawn of result.drawnX.grid) {
      const anchor = (result.gridAnchors.get(Math.floor(drawn.tick / 16)) ?? []).find((item) => item.tick === drawn.tick);
      expect(anchor).toBeDefined();
      const delta = Math.abs(anchor!.x - drawn.x);
      // 红时（noteStartX 双加）此值 ≈ 88.7–89.5px（lead 真栈实测同量级）
      expect(delta).toBeLessThanOrEqual(0.5);
    }
    // tickRows 符号起点 == 符号实际绘制 x（含网外音）
    for (const drawn of result.drawnX.notes) {
      const row = result.tickRows.get(Math.floor(drawn.tick / 16)) ?? [];
      const entry = row.find(([tick]) => tick === drawn.tick);
      expect(entry).toBeDefined();
      expect(Math.abs(entry![1] - drawn.x)).toBeLessThanOrEqual(0.5);
    }
    expect(result.drawnX.grid.length).toBeGreaterThan(0);
  });

  it("565 返修 + 576：格点 x 单调递增；末格符头右缘 ≤ 小节线 − 留白，首格距 stave 左缘含谱头留白", () => {
    const result = renderScoreInto(
      makeContainer(),
      { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
      { width: 700, minTotalTicks: 32 }
    );
    for (const [measure, anchors] of result.gridAnchors) {
      for (let i = 1; i < anchors.length; i++) {
        expect(anchors[i].x).toBeGreaterThan(anchors[i - 1].x);
      }
      const bounds = result.staveBounds.get(measure)!;
      const last = anchors[anchors.length - 1];
      // 576 加强：原 565 断言为 last.x + 5.9 <= barline + 0.5（只留半符头导致符头右半越线）；
      // 现改为按新留白 BARLINE_RIGHT_MARGIN_PX（26px）核对：符头右缘与小节线间净空 ≥ 14px（>6px）。
      expect(last.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(
        bounds.x + bounds.width - (BARLINE_RIGHT_MARGIN_PX - NOTEHEAD_WIDTH_PX) + 0.5
      );
      expect(anchors[0].x).toBeGreaterThanOrEqual(bounds.x + FIRST_SLOT_LEFT_PADDING_PX);
    }
  });

  it("565 返修二：同一小节「两音」与「三音」渲染，anchors 逐像素相等；每个真音符 getAbsoluteX == 其槽位（±0.5px；lead 真栈实测三音时 tick12 偏右 12.9px）", () => {
    const two: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("q1", 72, 0, 1), kernelNote("q2", 72, 2, 1)]
    };
    const three: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("q1", 72, 0, 1), kernelNote("q2", 72, 2, 1), kernelNote("q3", 72, 3, 1)]
    };
    const rt = renderScoreInto(makeContainer(), two, { width: 700, minTotalTicks: 16 });
    const rr = renderScoreInto(makeContainer(), three, { width: 700, minTotalTicks: 16 });
    expectAnchorsEqual("两音vs三音", rt.gridAnchors, rr.gridAnchors);
    // 每个真音符的实际绘制位置 == 其 tick 的槽位（anchors 即槽位）
    for (const drawn of rr.drawnX.notes) {
      const anchor = rr.gridAnchors.get(Math.floor(drawn.tick / 16))!.find((item) => item.tick === drawn.tick);
      expect(anchor).toBeDefined();
      expect(Math.abs(anchor!.x - drawn.x)).toBeLessThanOrEqual(0.5);
    }
    // tick 12 的锚点在两份渲染里逐像素相等（真栈漂移点）
    const a12t = rt.gridAnchors.get(0)!.find((item) => item.tick === 12)!;
    const a12r = rr.gridAnchors.get(0)!.find((item) => item.tick === 12)!;
    expect(a12t.x).toBe(a12r.x);
  });

  it("多小节全链路：4 小节 → 每行 2 小节（两行）；行内锚点递增；跨内容变体锚点全等", () => {
    const empty: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
    const variant: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 72, 8, 2), kernelNote("k2", 67, 5, 1)]
    };
    const re = renderScoreInto(makeContainer(), empty, { width: 900, minTotalTicks: 64 });
    const rv = renderScoreInto(makeContainer(), variant, { width: 900, minTotalTicks: 64 });
    expect(re.notation.measures).toBe(4);
    // 568 卡口径：≥3 小节改每行 2 小节（4 小节 = 两行两小节）
    const rows: number[][] = [];
    for (const [, bounds] of re.staveBounds) {
      const row = rows.length - 1;
      void row;
    }
    const byRow = new Map<number, number[]>();
    for (const [measure, bounds] of re.staveBounds) {
      const key = Array.from(byRow.keys()).find((y) => Math.abs(y - bounds.y) < 0.5) ?? bounds.y;
      const bucket = byRow.get(key) ?? [];
      bucket.push(measure);
      byRow.set(key, bucket);
    }
    const layout = Array.from(byRow.keys())
      .sort((p, q) => p - q)
      .map((y) => (byRow.get(y) ?? []).sort((p, q) => p - q));
    expect(layout).toEqual([
      [0, 1],
      [2, 3]
    ]);
    void rows;
    expectAnchorsEqual("四小节变体", re.gridAnchors, rv.gridAnchors);
    // 每行内锚点 x 严格递增（同公式跨 stave 单调）
    for (const [, anchors] of re.gridAnchors) {
      for (let i = 1; i < anchors.length; i++) {
        expect(anchors[i].x).toBeGreaterThan(anchors[i - 1].x);
      }
    }
    expect(GRID_PER_BEAT).toBe(4);
  });
});

describe("576 SCORE-LAST-SLOT-BARLINE-1：末格音符右缘与小节线留出间距，不压线不越界", () => {
  const MIN_BARLINE_GAP_PX = 6;

  it("每小节最后一格（八分/十六分网格）：格点右缘（last.x + 符头全宽）< 小节线 − 6px，且预留符尾/附点空间", () => {
    for (const grid of ["eighth", "sixteenth"] as const) {
      const result = renderScoreInto(
        makeContainer(),
        { timeSignature: { numerator: 4, denominator: 4 }, notes: [] },
        { width: 700, minTotalTicks: 64, grid }
      );
      for (const [measure, anchors] of result.gridAnchors) {
        const bounds = result.staveBounds.get(measure)!;
        const barline = bounds.x + bounds.width;
        const last = anchors[anchors.length - 1];
        // 576 核心：last.x 是符头左缘，符头右缘 = last.x + 11.8 必须严格在 barline - 6 以内
        expect(last.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(barline - MIN_BARLINE_GAP_PX);
      }
    }
  });

  it("每小节最后一拍/最后一格落四分、八分、附点四分：实际绘制符头右缘均 < 小节线 − 6px", () => {
    // 1) 四分落在每小节最后一拍（4/4 tick 12）与 2/4 末拍（tick 4）
    const quarterModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("q-last", 72, 3, 1), kernelNote("q-last2", 72, 7, 1)]
    };
    const rq = renderScoreInto(makeContainer(), quarterModel, { width: 700, minTotalTicks: 32, grid: "eighth" });
    for (const drawn of rq.drawnX.notes) {
      const m = Math.floor(drawn.tick / 16);
      const bounds = rq.staveBounds.get(m)!;
      expect(drawn.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(bounds.x + bounds.width - MIN_BARLINE_GAP_PX);
    }
    // 同时检查该渲染下末格位置点（tick 14 / tick 30）符头右缘也在 barline - 6 内
    for (const [m, anchors] of rq.gridAnchors) {
      const bounds = rq.staveBounds.get(m)!;
      expect(anchors[anchors.length - 1].x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(
        bounds.x + bounds.width - MIN_BARLINE_GAP_PX
      );
    }

    // 2) 八分落在每小节最后一格（4/4 tick 14，tick 30；含朝上符杆 G4 与朝下符杆 D5）
    const eighthModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("e-last-up", 67, 3.5, 0.5), kernelNote("e-last-down", 74, 7.5, 0.5)]
    };
    const re = renderScoreInto(makeContainer(), eighthModel, { width: 700, minTotalTicks: 32, grid: "eighth" });
    const eNotes = re.drawnX.notes.filter((n) => n.tick === 14 || n.tick === 30);
    expect(eNotes).toHaveLength(2);
    for (const drawn of eNotes) {
      const m = Math.floor(drawn.tick / 16);
      const bounds = re.staveBounds.get(m)!;
      expect(drawn.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(bounds.x + bounds.width - MIN_BARLINE_GAP_PX);
    }

    // 3) 附点四分（4/4 落在最后一拍前 [8, 14) 及跨小节 [12, 18) 拆成末拍四分 + tie）与最后一拍附点八分 [12, 15)
    const dottedModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("dq1", 67, 2, 1.5), kernelNote("dq-tie", 72, 7, 1.5)]
    };
    const rd = renderScoreInto(makeContainer(), dottedModel, { width: 700, minTotalTicks: 48, grid: "eighth" });
    for (const drawn of rd.drawnX.notes) {
      const m = Math.floor(drawn.tick / 16);
      const bounds = rd.staveBounds.get(m)!;
      expect(drawn.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(bounds.x + bounds.width - MIN_BARLINE_GAP_PX);
    }
    // 附点八分落在 4/4 最后一拍 [12, 15)（十六分网格）
    const dottedEighthModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("de-last", 67, 3, 0.75), kernelNote("s-last", 67, 3.75, 0.25)]
    };
    const rde = renderScoreInto(makeContainer(), dottedEighthModel, { width: 700, minTotalTicks: 64, grid: "sixteenth" });
    const sLast = rde.drawnX.notes.find((n) => n.tick === 15);
    expect(sLast).toBeDefined();
    const m0Bounds = rde.staveBounds.get(0)!;
    // 末格十六分（含朝上符尾右伸 ~22.3px）：左缘距小节线 ≥ 24px（符头右缘距小节线 ≥ 12px）
    expect(sLast!.x + NOTEHEAD_WIDTH_PX).toBeLessThanOrEqual(m0Bounds.x + m0Bounds.width - MIN_BARLINE_GAP_PX);
    expect(m0Bounds.x + m0Bounds.width - sLast!.x).toBeGreaterThanOrEqual(24);
  });
});

describe("579 SCORE-ADAPTIVE-ROWS-1：每行小节数按容器宽度与拍号/网格自适应", () => {
  function rowLayoutOf(result: ReturnType<typeof renderScoreInto>): number[][] {
    const byRow = new Map<number, number[]>();
    for (const [measure, bounds] of result.staveBounds) {
      const key = Array.from(byRow.keys()).find((y) => Math.abs(y - bounds.y) < 0.5) ?? bounds.y;
      const bucket = byRow.get(key) ?? [];
      bucket.push(measure);
      byRow.set(key, bucket);
    }
    return Array.from(byRow.keys())
      .sort((a, b) => a - b)
      .map((y) => (byRow.get(y) ?? []).sort((a, b) => a - b));
  }

  it("2/4 八小节（十六分网格）：928px 每行 ≥ 3（共 ≤ 3 行，末行放不满不拉伸）；480px 每行 1", () => {
    const m24: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };
    const r928 = renderScoreInto(makeContainer(), m24, { width: 928, minTotalTicks: 8 * 8, grid: "sixteenth" });
    const rows928 = rowLayoutOf(r928);
    expect(rows928[0].length).toBeGreaterThanOrEqual(3);
    expect(rows928.length).toBeLessThanOrEqual(3);
    // 末行放不满时不拉伸：末行第 1 小节宽 == 首行第 1 小节宽，若末行有第 2 小节则宽 == 首行第 2 小节宽
    const lastRow = rows928[rows928.length - 1];
    if (lastRow.length < rows928[0].length) {
      expect(r928.staveBounds.get(lastRow[0])!.width).toBeCloseTo(r928.staveBounds.get(rows928[0][0])!.width, 1);
      if (lastRow.length > 1) {
        expect(r928.staveBounds.get(lastRow[1])!.width).toBeCloseTo(r928.staveBounds.get(rows928[0][1])!.width, 1);
      }
    }
    // 首谱表预留谱号+拍号宽：首行第 1 小节比第 2 小节更宽（确保格距一致）
    expect(r928.staveBounds.get(rows928[0][0])!.width).toBeGreaterThan(r928.staveBounds.get(rows928[0][1])!.width + 40);

    const r480 = renderScoreInto(makeContainer(), m24, { width: 480, minTotalTicks: 8 * 8, grid: "sixteenth" });
    const rows480 = rowLayoutOf(r480);
    expect(rows480).toHaveLength(8);
    expect(rows480[0]).toHaveLength(1);
  });

  it("4/4 两小节（实践一）：928px 每行 1（与现状一致）、1198px 每行 2", () => {
    const m44: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
    for (const grid of ["eighth", "sixteenth"] as const) {
      const r928 = renderScoreInto(makeContainer(), m44, { width: 928, minTotalTicks: 32, grid });
      expect(rowLayoutOf(r928)).toEqual([[0], [1]]);
      const r1198 = renderScoreInto(makeContainer(), m44, { width: 1198, minTotalTicks: 32, grid });
      expect(rowLayoutOf(r1198)).toEqual([[0, 1]]);
    }
  });

  it("4/4 八小节（十六分网格）：928px 每行 2 且所有小节都在 928px 容器内无横向溢出", () => {
    const m44: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
    const r928 = renderScoreInto(makeContainer(), m44, { width: 928, minTotalTicks: 8 * 16, grid: "sixteenth" });
    const rows = rowLayoutOf(r928);
    expect(rows).toEqual([
      [0, 1],
      [2, 3],
      [4, 5],
      [6, 7]
    ]);
    for (const [, bounds] of r928.staveBounds) {
      expect(bounds.x + bounds.width).toBeLessThanOrEqual(928);
    }
  });
});
