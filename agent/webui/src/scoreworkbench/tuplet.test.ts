// @vitest-environment jsdom
// SCORE-TUPLET-1：12 网格 + 三连音推导/渲染单测。
// 覆盖卡面守门：12 网格正/负例、三连音组推导（整组同小节）、非整组拒绝、
// SVG 含 tuplet 标记、4 网格旧行为零变化（原 1576 用例外的加法面）。
import { describe, expect, it } from "vitest";

import { ModelError, TUPLET_GRID_PER_BEAT, beatsRoundedToTicks, deserializeModel, serializeModel, validateModel, type ScoreModel } from "./model";
import { deriveNotation, SYMBOL_BY_SIZE } from "./derive";
import { renderScoreInto } from "./render";

// s3《东方之珠》pitch-large-leap 读数（[0,4] 窗，window_start_beats=-0.5）——
// 24 音，12 个 1/3 拍分 4 组（4–5 / 8–9 / 10–11 / 12–13 拍）。
// 权威取值：coord/lesson-designs/music-creation-unit2/lessonbank/unit2-main.readings.yaml:132
// 与 v2 MIDI 逐音核对（coord/runs/SCORE-TUPLET-1/extract-notes-v2.log）。
const S3_NOTES: ScoreModel["notes"] = [
  { id: "m1", pitch: 62, startBeats: 0.5, lengthBeats: 0.5 },
  { id: "m2", pitch: 67, startBeats: 1, lengthBeats: 1.5 },
  { id: "m3", pitch: 59, startBeats: 2.5, lengthBeats: 0.5 },
  { id: "m4", pitch: 74, startBeats: 3, lengthBeats: 1 },
  { id: "m5", pitch: 73, startBeats: 4, lengthBeats: 1 / 3 },
  { id: "m6", pitch: 71, startBeats: 4 + 1 / 3, lengthBeats: 1 / 3 },
  { id: "m7", pitch: 69, startBeats: 4 + 2 / 3, lengthBeats: 1 / 3 },
  { id: "m8", pitch: 69, startBeats: 5, lengthBeats: 1.5 },
  { id: "m9", pitch: 74, startBeats: 6.5, lengthBeats: 0.5 },
  { id: "m10", pitch: 66, startBeats: 7, lengthBeats: 1 },
  { id: "m11", pitch: 62, startBeats: 8, lengthBeats: 1 / 3 },
  { id: "m12", pitch: 66, startBeats: 8 + 1 / 3, lengthBeats: 1 / 3 },
  { id: "m13", pitch: 71, startBeats: 8 + 2 / 3, lengthBeats: 1 / 3 },
  { id: "m14", pitch: 69, startBeats: 9, lengthBeats: 0.5 },
  { id: "m15", pitch: 69, startBeats: 9.5, lengthBeats: 0.5 },
  { id: "m16", pitch: 61, startBeats: 10, lengthBeats: 1 / 3 },
  { id: "m17", pitch: 64, startBeats: 10 + 1 / 3, lengthBeats: 1 / 3 },
  { id: "m18", pitch: 71, startBeats: 10 + 2 / 3, lengthBeats: 1 / 3 },
  { id: "m19", pitch: 69, startBeats: 11, lengthBeats: 0.5 },
  { id: "m20", pitch: 69, startBeats: 11.5, lengthBeats: 0.5 },
  { id: "m21", pitch: 67, startBeats: 12, lengthBeats: 1 / 3 },
  { id: "m22", pitch: 64, startBeats: 12 + 1 / 3, lengthBeats: 1 / 3 },
  { id: "m23", pitch: 71, startBeats: 12 + 2 / 3, lengthBeats: 1 / 3 },
  { id: "m24", pitch: 69, startBeats: 13, lengthBeats: 4 }
];

function s3Model(options?: { pickupBeats?: number; gridPerBeat?: 4 | 12 }): ScoreModel {
  const model: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: S3_NOTES.map((note) => ({ ...note })) };
  if (options?.pickupBeats !== undefined) model.pickupBeats = options.pickupBeats;
  if (options?.gridPerBeat !== undefined) model.gridPerBeat = options.gridPerBeat;
  else model.gridPerBeat = 12;
  return model;
}

function render(model: ScoreModel, options?: Parameters<typeof renderScoreInto>[2]) {
  const host = document.createElement("div");
  document.body.appendChild(host);
  return { result: renderScoreInto(host, model, options), host };
}

describe("SCORE-TUPLET-1 model：additive gridPerBeat", () => {
  it("12 网格接受 1/3、2/3、1/12 倍数；4 网格对同一批音仍 fail-closed", () => {
    expect(() => validateModel(s3Model())).not.toThrow();
    expect(() => validateModel(s3Model({ gridPerBeat: 4 }))).toThrowError(/grid_misaligned/);
    const twelfth: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, gridPerBeat: 12, notes: [{ id: "x", pitch: 60, startBeats: 5 / 12, lengthBeats: 1 / 12 }] };
    expect(() => validateModel(twelfth)).not.toThrow();
  });

  it("12 网格负例：1/5 拍仍拒绝（不是 1/12 倍数，不取整）", () => {
    const bad: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, gridPerBeat: 12, notes: [{ id: "x", pitch: 60, startBeats: 1 / 5, lengthBeats: 0.5 }] };
    expect(() => validateModel(bad)).toThrowError(/grid_misaligned/);
  });

  it("非法 gridPerBeat 值 fail-closed（bad_grid）", () => {
    const bad = { timeSignature: { numerator: 4, denominator: 4 }, gridPerBeat: 8, notes: [] } as unknown as ScoreModel;
    expect(() => validateModel(bad)).toThrowError(/bad_grid/);
  });

  it("beatsRoundedToTicks 缺省仍按 4（编辑器/内核口径）；第二参 12 才接受 1/3", () => {
    expect(beatsRoundedToTicks(1.5)).toBe(6);
    expect(() => beatsRoundedToTicks(1 / 3)).toThrowError(ModelError);
    expect(beatsRoundedToTicks(1 / 3, TUPLET_GRID_PER_BEAT)).toBe(4);
    expect(beatsRoundedToTicks(2 / 3, TUPLET_GRID_PER_BEAT)).toBe(8);
  });

  it("序列化 additive：gridPerBeat 往返保留；旧模型（无字段）JSON 逐字不变", () => {
    const json = serializeModel(s3Model());
    expect(JSON.parse(json).gridPerBeat).toBe(12);
    expect(deserializeModel(json).gridPerBeat).toBe(12);
    const legacy: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [{ id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 }] };
    expect(serializeModel(legacy)).toBe(JSON.stringify({ timeSignature: legacy.timeSignature, notes: legacy.notes }));
  });
});

describe("SCORE-TUPLET-1 derive：三连音整组推导", () => {
  it("无弱起回执形状：4 组、每组 3 音、组内同小节、1/3 拍=8 分（size 2 / duration 4）", () => {
    const notation = deriveNotation(s3Model());
    expect(notation.gridPerBeat).toBe(12);
    const groups = new Map<number, typeof notation.events>();
    for (const event of notation.events) {
      if (event.tupletGroup === undefined) continue;
      const bucket = groups.get(event.tupletGroup) ?? [];
      bucket.push(event);
      groups.set(event.tupletGroup, bucket);
    }
    expect(groups.size).toBe(4);
    const groupTicks = [...groups.values()].map((members) => members.map((event) => event.tick));
    expect(groupTicks).toEqual([
      [48, 52, 56],
      [96, 100, 104],
      [120, 124, 128],
      [144, 148, 152]
    ]);
    for (const members of groups.values()) {
      expect(members).toHaveLength(3);
      expect(new Set(members.map((event) => event.measure)).size).toBe(1);
      for (const event of members) {
        expect(event).toMatchObject({ sizeSixteenths: 2, durationTicks: 4, tupletNum: 3, tupletOccupied: 2, kind: "note" });
        expect(SYMBOL_BY_SIZE[event.sizeSixteenths as 2]).toEqual({ duration: "8", dots: 0 });
      }
    }
    // 组终点 = 下一拍线（整拍 1 拍）
    for (const members of groups.values()) {
      expect(members[0].tick + 12).toBe(members[2].tick + 4);
      expect(members[0].tick % 12).toBe(0);
    }
  });

  it("弱起 1 拍：小节线 1/5/9/13 拍，四组仍各自同小节（弱起行不吞组）", () => {
    const notation = deriveNotation(s3Model({ pickupBeats: 1 }));
    expect(notation.pickup).toEqual({ startTick: 0, endTick: 12 });
    expect(notation.measureSpans.map((span) => span.startTick)).toEqual([0, 12, 60, 108, 156]);
    const groups = new Map<number, number[]>();
    for (const event of notation.events) {
      if (event.tupletGroup === undefined) continue;
      const bucket = groups.get(event.tupletGroup) ?? [];
      bucket.push(event.tick);
      groups.set(event.tupletGroup, bucket);
    }
    expect([...groups.values()]).toEqual([
      [48, 52, 56],
      [96, 100, 104],
      [120, 124, 128],
      [144, 148, 152]
    ]);
    for (const ticks of groups.values()) {
      const measures = ticks.map((tick) => notation.events.find((event) => event.tick === tick)!.measure);
      expect(new Set(measures).size).toBe(1);
    }
  });

  it("2/3 拍 → 4 分（size 4），与 1/3 拍同组（三连音组的两种成员时值）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      gridPerBeat: 12,
      notes: [
        { id: "a", pitch: 60, startBeats: 0, lengthBeats: 2 / 3 },
        { id: "b", pitch: 62, startBeats: 2 / 3, lengthBeats: 1 / 3 }
      ]
    };
    const notation = deriveNotation(model);
    const tuplets = notation.events.filter((event) => event.tupletGroup !== undefined);
    expect(tuplets.map((event) => [event.tick, event.sizeSixteenths, event.durationTicks])).toEqual([
      [0, 4, 8],
      [8, 2, 4]
    ]);
    expect(new Set(tuplets.map((event) => event.tupletGroup)).size).toBe(1);
  });

  it("非整组拒绝：一拍内混入 1/4 拍成员 → tuplet_incomplete（不取整、不错位）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      gridPerBeat: 12,
      notes: [
        { id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 / 3 },
        { id: "b", pitch: 62, startBeats: 1 / 3, lengthBeats: 1 / 4 }
      ]
    };
    expect(() => deriveNotation(model)).toThrowError(/tuplet_incomplete/);
  });

  it("不足一拍的弱起行内出现 1/3 拍音 → 拒绝（无法整拍组，fail-closed）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      pickupBeats: 0.5,
      gridPerBeat: 12,
      notes: [{ id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 / 3 }]
    };
    expect(() => deriveNotation(model)).toThrowError(/tuplet_incomplete/);
  });

  it("4 网格（编辑器）推导逐项不变：无 tuplet 字段、sizeSixteenths 与 tick 同值", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        { id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
        { id: "k2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
        { id: "k3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 }
      ]
    };
    const notation = deriveNotation(model);
    expect(notation.gridPerBeat).toBe(4);
    expect(notation.events.every((event) => event.tupletGroup === undefined)).toBe(true);
    expect(notation.events.map((event) => [event.tick, event.sizeSixteenths, event.durationTicks])).toEqual([
      [0, 3, 3],
      [3, 1, 1],
      [4, 2, 2],
      [6, 2, 2]
    ]);
  });
});

describe("SCORE-TUPLET-1 render：Tuplet / emphasis / 只读路径", () => {
  it("SVG 含 4 个 vf-tuplet 组；tickRows 覆盖 1/3 拍格点；emphasis 命中三连音", () => {
    const { result } = render(s3Model(), { width: 340, emphasis: [{ pitch: 73, startBeats: 4 }] });
    expect(result.notation.gridPerBeat).toBe(12);
    expect((result.svg.match(/vf-tuplet/g) ?? []).length).toBe(4);
    expect(result.emphasisAnchors).toEqual([{ measure: 1, tick: 48, pitch: 73, startBeats: 4 }]);
    expect(result.svg).toContain("#b45309");
    // tickRows：每行覆盖每个模型 tick（4 拍行 = 48 个格点；弱起行除外）
    const row1 = result.tickRows.get(1) ?? [];
    expect(row1.some(([tick]) => tick === 52)).toBe(true);
    expect(row1.some(([tick]) => tick === 56)).toBe(true);
    expect(row1.length).toBeGreaterThanOrEqual(48);
  });

  it("emphasis 浮点尾数容差：4+1/3 拍命中 tick 52；网格外目标不命中（不静默吸附）", () => {
    const { result } = render(s3Model(), {
      width: 340,
      emphasis: [
        { pitch: 71, startBeats: 4 + 1 / 3 },
        { pitch: 71, startBeats: 4.1 }
      ]
    });
    expect(result.emphasisAnchors).toHaveLength(1);
    expect(result.emphasisAnchors[0].tick).toBe(52);
    expect(result.emphasisUnmatched).toHaveLength(1);
    expect(result.emphasisUnmatched[0].startBeats).toBe(4.1);
  });

  it("4 网格渲染零回归：无 vf-tuplet、drawnX.grid 仍每 16 分格点一个读数", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [
        { id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 },
        { id: "b", pitch: 62, startBeats: 1, lengthBeats: 0.5 }
      ]
    };
    const { result } = render(model, { width: 720 });
    expect(result.notation.gridPerBeat).toBe(4);
    expect(result.svg).not.toContain("vf-tuplet");
    expect(result.drawnX.grid).toHaveLength(16);
  });
});
