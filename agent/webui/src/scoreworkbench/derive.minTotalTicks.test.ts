// 553 SCORE-ANSWER-CANVAS-1：最小总 tick 入参 + R2-W 整小节空全休止。
// 锚定 DERIVATION_RULES.md §4（deriveNotation options 签名与 measures 公式）
// 与 §2 休止填充表新增的 R2-W 行；测试锚定文档编号。
import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function coveredTicks(notation: ReturnType<typeof deriveNotation>): number {
  const seen = new Set<number>();
  for (const event of notation.events) {
    for (let tick = event.tick; tick < event.tick + event.sizeSixteenths; tick++) {
      expect(seen.has(tick)).toBe(false);
      seen.add(tick);
    }
  }
  return seen.size;
}

describe("553 deriveNotation minTotalTicks（DERIVATION_RULES §4 最小总 tick 入参）", () => {
  it("空模型 4/4 + minTotalTicks=32 → 两小节（ceil(32/16)=2；卡面自动门）", () => {
    const rd = deriveNotation({ timeSignature: { numerator: 4, denominator: 4 }, notes: [] }, { minTotalTicks: 32 });
    expect(rd.measures).toBe(2);
    expect(rd.measureSpans).toHaveLength(2);
    expect(rd.measureSpans[1].startTick).toBe(16);
    expect(rd.measureSpans[1].endTick).toBe(32);
  });

  it("空模型 2/4 + minTotalTicks=32 → 四小节；每小节一个 R2-W 全休止（卡面自动门：全休止事件）", () => {
    const rd = deriveNotation({ timeSignature: { numerator: 2, denominator: 4 }, notes: [] }, { minTotalTicks: 32 });
    expect(rd.measures).toBe(4);
    expect(rd.events).toHaveLength(4);
    expect(rd.events.map((event) => event.tick)).toEqual([0, 8, 16, 24]);
    for (const event of rd.events) {
      expect(event.kind).toBe("rest");
      expect(event.wholeMeasure).toBe(true);
      expect(event.sizeSixteenths).toBe(8); // 2/4 小节 = 8 tick
      expect(event.kernelId).toBeNull();
    }
    expect(coveredTicks(rd)).toBe(32);
  });

  it("minTotalTicks ≤ 内容推导时以内容为准（不缩）", () => {
    const model: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [kernelNote("k1", 60, 16 / GRID_PER_BEAT, 1)] };
    const rd = deriveNotation(model, { minTotalTicks: 16 });
    expect(rd.measures).toBe(3); // 内容推导到 tick 24 = 3 小节；min 16 不足以缩减
    expect(rd.measureSpans[rd.measureSpans.length - 1].endTick).toBe(24);
  });

  it("有内容 + min：既有内容逐项与缺席时相同，尾部补全休止小节", () => {
    const model: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [kernelNote("k1", 60, 0, 0.5)] };
    const base = deriveNotation(model);
    const extended = deriveNotation(model, { minTotalTicks: 32 });
    expect(extended.measures).toBe(4);
    const baseMeasure0 = base.events.filter((event) => event.measure === 0);
    const extendedMeasure0 = extended.events.filter((event) => event.measure === 0);
    expect(extendedMeasure0).toEqual(baseMeasure0);
    const tail = extended.events.filter((event) => event.measure > 0);
    expect(tail).toHaveLength(3);
    expect(tail.every((event) => event.kind === "rest" && event.wholeMeasure === true && event.sizeSixteenths === 8)).toBe(true);
    expect(coveredTicks(extended)).toBe(32);
  });

  it("入参缺席时结果与现在逐项相同（含 {} 空选项同值）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 72, 0, 0.75), kernelNote("k2", 67, 0.75, 0.25), kernelNote("k3", 71, 1.5, 0.5)]
    };
    expect(deriveNotation(model)).toEqual(deriveNotation(model, {}));
    // 与本卡改动前的已知基线值逐项对齐（derive.test.ts 既有断言的快照等价面：
    // k1 0-3 附点八分、k2 3-4 十六分、k3 6-8 八分；空档 4-5 → 八分休止）
    const rd = deriveNotation(model);
    expect(rd.measures).toBe(1);
    expect(rd.events.some((event) => event.kind === "note" && event.sizeSixteenths === 3 && event.tick === 0)).toBe(true);
    expect(rd.events.some((event) => event.kind === "rest" && event.tick === 4 && event.sizeSixteenths === 2)).toBe(true);
    // 谱面卡只读路径（多段拍号表 / 弱起）不受影响：不传参 → 现状
    const table: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("a", 60, 0, 0.5)],
      timeSignatures: [
        { startBeat: 0, numerator: 2, denominator: 4 },
        { startBeat: 2, numerator: 3, denominator: 4 }
      ]
    };
    expect(deriveNotation(table).measures).toBeGreaterThanOrEqual(2);
  });

  it("非正/非有限 minTotalTicks 视为缺席（与现状逐项相同）", () => {
    const model: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [kernelNote("k1", 60, 0, 0.5)] };
    const baseline = deriveNotation(model);
    expect(deriveNotation(model, { minTotalTicks: 0 })).toEqual(baseline);
    expect(deriveNotation(model, { minTotalTicks: -8 })).toEqual(baseline);
    expect(deriveNotation(model, { minTotalTicks: Number.NaN })).toEqual(baseline);
  });
});

describe("553 R2-W 整小节空 → 全休止（DERIVATION_RULES §2 休止填充表新行）", () => {
  it("无 minTotalTicks 的空模型 = 1 小节单一全休止（替换按拍四分休止 ×2）", () => {
    const rd = deriveNotation({ timeSignature: { numerator: 2, denominator: 4 }, notes: [] });
    expect(rd.measures).toBe(1);
    expect(rd.events).toHaveLength(1);
    expect(rd.events[0]).toMatchObject({ tick: 0, measure: 0, sizeSixteenths: 8, wholeMeasure: true, kind: "rest", kernelId: null });
    expect(coveredTicks(rd)).toBe(8);
  });

  it("部分为空的小节：非分组空档按拍、分组空档落二分休止（4/4 第 2 拍四分休止 + 第 3–4 拍二分休止）", () => {
    const model: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [kernelNote("a", 60, 0, 1)] };
    const rd = deriveNotation(model);
    const rests = rd.events.filter((event) => event.kind === "rest");
    // 566 B R1.6：空档 [4,16) 中 [4,8) 非分组起点 → 四分休止；[8,16) 对齐第 3–4 拍 → 二分休止。
    expect(rests.map((event) => [event.tick, event.sizeSixteenths])).toEqual([
      [4, 4],
      [8, 8]
    ]);
    expect(rests.every((event) => event.wholeMeasure !== true)).toBe(true);
  });

  it("弱起行不适用 R2-W（弱起段空档照旧逐拍分休止）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      pickupBeats: 0.5,
      notes: [kernelNote("a", 60, 0.5, 1)] // 完整小节从弱起结束处起
    };
    const rd = deriveNotation(model);
    expect(rd.pickup).toBeDefined();
    const pickupRests = rd.events.filter((event) => event.measure === 0 && event.kind === "rest");
    expect(pickupRests.map((event) => [event.tick, event.sizeSixteenths])).toEqual([[0, 2]]);
    expect(pickupRests.every((event) => event.wholeMeasure !== true)).toBe(true);
  });
});
