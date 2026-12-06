// 486 SCORE-METER-MAP-1：拍号表逐小节推导测试（新增文件，不改既有测试）。
// 卡面锚点（夹具 pitch-repeat_annotated-phrase_F_96bpm_v2 的模型形状）：
// 2/4@0 拍、3/4@2 拍、2/4@5 拍 → 小节边界 0、2、5、7、9 拍（网格 tick 0、8、
// 20、28、36），共 4 小节，各小节拍线数 2、3、2、2；换拍号小节起点给出该小节
// 拍号。旧模型（无表字段）推导与单拍号路径逐一致（AGENTS §11 缺省语义）。

import { describe, expect, it } from "vitest";

import { deriveNotation, eventsAtMeasure } from "./derive";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

// 夹具 15 音（beats 域；独立提取脚本逐字节亲证，见 coord/runs/SCORE-METER-MAP-1/）。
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

describe("deriveNotation 按拍号表逐小节推导 — 三段拍号夹具", () => {
  const rd = deriveNotation(fixtureModel);

  it("共 4 小节（2/4 + 3/4 + 2/4 + 2/4）", () => {
    expect(rd.measures).toBe(4);
  });

  it("小节边界在网格 tick 0、8、20、28、36（= 0、2、5、7、9 拍）", () => {
    // 每小节首个事件 tick = 小节边界（夹具各小节都以音符开头，无先行休止）。
    const firstTickByMeasure = [0, 1, 2, 3].map((measure) => {
      const events = eventsAtMeasure(rd, measure);
      return Math.min(...events.map((event) => event.tick));
    });
    expect(firstTickByMeasure).toEqual([0, 8, 20, 28]);
    // 覆盖检查：全部事件无缝覆盖到 36 tick（9 拍）——末小节按表补整小节。
    const covered = new Set<number>();
    for (const event of rd.events) {
      for (let tick = event.tick; tick < event.tick + event.sizeSixteenths; tick++) {
        covered.add(tick);
      }
    }
    expect(Math.max(...covered)).toBe(35);
    expect(covered.size).toBe(9 * GRID_PER_BEAT);
  });

  it("各小节拍线数 2、3、2、2（= 各小节拍号的分子）", () => {
    // 拍线 = 小节起点 + 每拍一条；推导按各小节拍号铺拍线，休止填充保证每条拍线
    // 上至少落一个事件锚点（R2 表）。拍线数=小节拍号分子（事件去重 tick 数
    // 会含拍间符号，不能直接数；拍号分子即拍线数的权威——断言逐行拍号序列）。
    expect([...rd.measureTimeSignatures.values()].map((ts) => ts.numerator)).toEqual([2, 3, 2, 2]);
    // 每小节首拍的锚点都落在小节起点（拍线 0），第二拍线=起点+4 tick 处有事件。
    for (let measure = 0; measure < rd.measures; measure++) {
      const events = eventsAtMeasure(rd, measure);
      const firstTick = Math.min(...events.map((event) => event.tick));
      expect(firstTick % GRID_PER_BEAT).toBe(0);
    }
  });

  it("换拍号的小节起点给出该小节的拍号：第 2 小节起点=3/4、第 3 小节起点=2/4", () => {
    expect(rd.measureTimeSignatures.get(0)).toEqual({ numerator: 2, denominator: 4 });
    expect(rd.measureTimeSignatures.get(1)).toEqual({ numerator: 3, denominator: 4 });
    expect(rd.measureTimeSignatures.get(2)).toEqual({ numerator: 2, denominator: 4 });
    expect(rd.measureTimeSignatures.get(3)).toEqual({ numerator: 2, denominator: 4 });
  });

  it("小节归属跨换拍点正确：tick 12/16 在小节 1，tick 20/24 在小节 2", () => {
    const at = (tick: number) => rd.events.find((event) => event.tick === tick);
    expect(at(12)?.measure).toBe(1);
    expect(at(16)?.measure).toBe(1);
    expect(at(20)?.measure).toBe(2);
    expect(at(24)?.measure).toBe(2);
    expect(at(28)?.measure).toBe(3);
  });

  it("夹具 15 音全部单符号化（无休止填充需求：音符链无缝覆盖）", () => {
    expect(rd.events.filter((event) => event.kind === "note")).toHaveLength(15);
    expect(rd.events.filter((event) => event.kind === "rest")).toHaveLength(0);
    expect(rd.tieGroups).toHaveLength(0); // 无跨线音符
  });

  it("确定性：同输入同输出（含拍号表）", () => {
    expect(deriveNotation(fixtureModel)).toEqual(rd);
  });
});

describe("deriveNotation — 旧模型（无表字段）零变化", () => {
  it("无表模型与单项表模型推导逐一致（缺省语义等价）", () => {
    const legacy: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: FIXTURE_NOTES };
    const singleEntry: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: FIXTURE_NOTES,
      timeSignatures: [{ startBeat: 0, numerator: 2, denominator: 4 }]
    };
    const legacyDerivation = deriveNotation(legacy);
    expect(deriveNotation(singleEntry)).toEqual(legacyDerivation);
    // 单拍号模型按旧公式：2 拍音符 → 5 小节（ceil(36/8)）
    expect(legacyDerivation.measures).toBe(5);
    expect(legacyDerivation.measureTimeSignatures.get(0)).toEqual({ numerator: 2, denominator: 4 });
  });

  it("旧 2/4 spike 模型（DERIVATION_RULES 369 锚）推导不变：3 小节、延音链 2 组", () => {
    const spike: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        kernelNote("k1", 72, 0.0, 0.75),
        kernelNote("k2", 67, 0.75, 0.25),
        kernelNote("k3", 71, 1.5, 0.5),
        kernelNote("k4", 76, 2.5, 1.0),
        kernelNote("k5", 79, 3.5, 1.0)
      ]
    };
    const rd = deriveNotation(spike);
    expect(rd.measures).toBe(3);
    expect(rd.tieGroups).toHaveLength(2);
    expect(rd.measureTimeSignatures.size).toBe(3);
  });
});

describe("deriveNotation — 表模型边界", () => {
  it("空内容 + 多段表：每段至少铺 1 小节（与旧路径「补整小节」同语义）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: [
        { startBeat: 0, numerator: 2, denominator: 4 },
        { startBeat: 2, numerator: 3, denominator: 4 }
      ]
    };
    const rd = deriveNotation(model);
    expect(rd.measures).toBe(2); // 段 0 一小节（0-8）+ 末段至少一小节（8-20）
    expect(rd.measureTimeSignatures.get(1)).toEqual({ numerator: 3, denominator: 4 });
    expect(rd.events.every((event) => event.kind === "rest")).toBe(true);
  });
});
