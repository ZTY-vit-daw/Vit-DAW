// 492 SCORE-PICKUP-WEB-1：弱起推导测试（新增文件，不改既有测试）。
// 卡面目标 3 锚点：弱起 0.5 拍、3/4、内容到第 12 拍——弱起段 0 到 0.5 拍；其后
// 小节边界在 0.5、3.5、6.5、9.5 拍；总小节数不含弱起段；第一个完整小节的编号
// 是 1。弱起为 0 时推导与改动前一致。弱起与拍号表叠加一例。

import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

// 连续 16 分音符链（0 到 12 拍全覆盖）：24 个 0.5 拍音符，无跨小节线音符。
function chainNotes(fromBeat: number, toBeat: number): KernelNote[] {
  const notes: KernelNote[] = [];
  let index = 1;
  for (let start = fromBeat; start < toBeat; start += 0.5) {
    notes.push(kernelNote(`k${index++}`, 60 + (notes.length % 5), start, 0.5));
  }
  return notes;
}

/** 卡面锚点模型：弱起 0.5 拍 + 3/4，内容到第 12 拍。 */
function anchorModel(): ScoreModel {
  return {
    timeSignature: { numerator: 3, denominator: 4 },
    notes: chainNotes(0, 12),
    pickupBeats: 0.5
  };
}

describe("deriveNotation 弱起 — 卡面锚点（弱起 0.5 拍 + 3/4，内容到 12 拍）", () => {
  const rd = deriveNotation(anchorModel());

  it("弱起段 = tick 0 到弱起结束（0 到 0.5 拍）的不足小节", () => {
    expect(rd.pickup).toEqual({ startTick: 0, endTick: 0.5 * GRID_PER_BEAT });
    expect(rd.measureSpans[0]).toMatchObject({
      startTick: 0,
      endTick: 2,
      timeSignature: { numerator: 3, denominator: 4 },
      pickup: true
    });
  });

  it("其后小节边界在 0.5、3.5、6.5、9.5 拍（网格 tick 2、14、26、38）", () => {
    const fullSpans = rd.measureSpans.slice(1);
    expect(fullSpans.map((span) => span.startTick)).toEqual([2, 14, 26, 38]);
    expect(fullSpans.every((span) => span.timeSignature.numerator === 3)).toBe(true);
    // 每小节自己的拍号铺满：末小节铺到 12.5 拍（tick 50，与旧路径「补整小节」同语义）。
    expect(fullSpans.map((span) => span.endTick)).toEqual([14, 26, 38, 50]);
  });

  it("总小节数不含弱起段（= 4）", () => {
    expect(rd.measures).toBe(4);
    expect(rd.measureSpans).toHaveLength(5); // 1 弱起行 + 4 完整小节行
  });

  it("第一个完整小节的编号是 1（弱起段不占小节号）", () => {
    expect(rd.measureTimeSignatures.get(1)).toEqual({ numerator: 3, denominator: 4 });
    const firstFullEvents = rd.events.filter((event) => event.measure === 1);
    expect(firstFullEvents.length).toBeGreaterThan(0);
    expect(Math.min(...firstFullEvents.map((event) => event.tick))).toBe(2);
    // 弱起事件全部落在行 0；完整小节事件从行 1 起。
    for (const event of rd.events) {
      if (event.tick < 2) {
        expect(event.measure).toBe(0);
      } else {
        expect(event.measure).toBe(Math.floor((event.tick - 2) / 12) + 1);
      }
    }
  });

  it("弱起段内不画拍线：弱起行只有起点/终点切点，无内部拍线切分", () => {
    // 弱起行事件 = 单个 2-tick 符号（无内部拍线导致的再切分）。
    const pickupEvents = rd.events.filter((event) => event.measure === 0);
    expect(pickupEvents).toHaveLength(1);
    expect(pickupEvents[0]).toMatchObject({ tick: 0, sizeSixteenths: 2, kind: "note" });
  });

  it("内容全覆盖：24 音符单符号化 + 末小节尾部 1 拍休止填充", () => {
    expect(rd.events.filter((event) => event.kind === "note")).toHaveLength(24);
    const rests = rd.events.filter((event) => event.kind === "rest");
    expect(rests).toHaveLength(1);
    expect(rests[0]).toMatchObject({ measure: 4, tick: 48, sizeSixteenths: 2 });
    expect(rd.tieGroups).toHaveLength(0);
  });

  it("确定性：同输入同输出", () => {
    expect(deriveNotation(anchorModel())).toEqual(rd);
  });
});

describe("deriveNotation 弱起 — 跨弱起边界的音符", () => {
  it("从 tick 0 跨过弱起结束处的音符在弱起边界切开并连延音链", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 3, denominator: 4 },
      notes: [kernelNote("k1", 67, 0, 1)], // 0 到 1 拍，跨弱起结束处（0.5 拍）
      pickupBeats: 0.5
    };
    const rd = deriveNotation(model);
    expect(rd.pickup).toEqual({ startTick: 0, endTick: 2 });
    const tied = rd.events.filter((event) => event.kernelId === "k1");
    expect(tied).toHaveLength(2);
    expect(tied[0]).toMatchObject({ measure: 0, tick: 0, tieNext: true });
    expect(tied[1]).toMatchObject({ measure: 1, tick: 2, tiePrev: true });
    expect(rd.tieGroups).toEqual([[0, 2]]);
  });
});

describe("deriveNotation 弱起 — 弱起为 0 与缺省零变化", () => {
  const legacy: ScoreModel = {
    timeSignature: { numerator: 3, denominator: 4 },
    notes: chainNotes(0, 12)
  };

  it("无 pickupBeats 字段的模型：推导与改动前一致（measures 含全部行、无 pickup 字段）", () => {
    const rd = deriveNotation(legacy);
    expect(rd.pickup).toBeUndefined();
    expect(rd.measures).toBe(4); // ceil(48/12)
    expect(rd.measureSpans).toHaveLength(4);
    expect(rd.measureSpans[0]).toMatchObject({ startTick: 0, endTick: 12 });
    expect(rd.measureTimeSignatures.get(0)).toEqual({ numerator: 3, denominator: 4 });
  });

  it("pickupBeats = 0 的模型：与无字段模型推导完全一致", () => {
    const zero: ScoreModel = { ...legacy, pickupBeats: 0 };
    expect(deriveNotation(zero)).toEqual(deriveNotation(legacy));
    expect(deriveNotation(zero).pickup).toBeUndefined();
  });
});

describe("deriveNotation 弱起 — 弱起与拍号表叠加（492 R2：表原点=谱起点，线格式真实数值）", () => {
  // 492 R2 主管裁定：表项 startBeat 是绝对坐标（从谱起点数，与 material_score
  // 线格式 start_beat / parseMidiScore 同源同原点），弱起不平移表；只有第 1 项段
  // 的起铺点取弱起结束处。线格式数值：弱起 0.5 拍 + 一个完整 2/4 小节 → 2.5 拍处
  // 换 3/4；再 3 拍 → 5.5 拍处换回 2/4。内容到 7 拍 → 完整小节 [0.5,2.5) 2/4、
  // [2.5,5.5) 3/4、[5.5,7.5) 2/4（末段按「补整小节」铺满，尾部 7→7.5 拍休止填充）；
  // 小节线在 0.5、2.5、5.5、7.5 拍。
  const model: ScoreModel = {
    timeSignature: { numerator: 2, denominator: 4 },
    notes: chainNotes(0, 7),
    pickupBeats: 0.5,
    timeSignatures: [
      { startBeat: 0, numerator: 2, denominator: 4 },
      { startBeat: 2.5, numerator: 3, denominator: 4 },
      { startBeat: 5.5, numerator: 2, denominator: 4 }
    ]
  };
  const rd = deriveNotation(model);

  it("弱起行 + 3 个完整小节行；总小节数不含弱起段（= 3）", () => {
    expect(rd.measures).toBe(3);
    expect(rd.measureSpans).toHaveLength(4);
    expect(rd.measureSpans[0]).toMatchObject({ startTick: 0, endTick: 2, pickup: true });
  });

  it("小节边界在 0.5、2.5、5.5 拍，末小节铺满到 7.5 拍（表位置=绝对 startBeat）", () => {
    expect(rd.measureSpans.slice(1).map((span) => span.startTick)).toEqual([2, 10, 22]);
    expect(rd.measureSpans.slice(1).map((span) => span.endTick)).toEqual([10, 22, 30]);
  });

  it("各行拍号：弱起行=表首项 2/4，行 1=2/4、行 2=3/4、行 3=2/4", () => {
    expect(rd.measureTimeSignatures.get(0)).toEqual({ numerator: 2, denominator: 4 });
    expect(rd.measureTimeSignatures.get(1)).toEqual({ numerator: 2, denominator: 4 });
    expect(rd.measureTimeSignatures.get(2)).toEqual({ numerator: 3, denominator: 4 });
    expect(rd.measureTimeSignatures.get(3)).toEqual({ numerator: 2, denominator: 4 });
  });

  it("第一个完整小节的编号是 1；拍线按各行拍号（弱起行无内部拍线）", () => {
    const firstFull = rd.events.filter((event) => event.measure === 1);
    expect(Math.min(...firstFull.map((event) => event.tick))).toBe(2);
    // 行 2（3/4 小节，tick 10-22）内部拍线在 tick 14、18；弱起行（tick 0-2）无内部切点。
    const row2Ticks = rd.events.filter((event) => event.measure === 2).map((event) => event.tick);
    expect(row2Ticks).toEqual(expect.arrayContaining([10, 14, 18]));
    const pickupRowTicks = rd.events.filter((event) => event.measure === 0).map((event) => event.tick);
    expect(pickupRowTicks).toEqual([0]);
  });
});
