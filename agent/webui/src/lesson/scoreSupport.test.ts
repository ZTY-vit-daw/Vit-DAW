// 520 LESSON-PANEL-1：谱面支撑纯函数单测（窗口偏移/ordinals→emphasis/快照模型）。
import { describe, expect, it } from "vitest";
import { materialScoreModel, ordinalsToEmphasis, snapshotScoreModel } from "./scoreSupport";

const NOTES = [
  { start_beats: 4, duration_beats: 1, pitch: 60 }, // ordinal 1
  { start_beats: 5, duration_beats: 0.5, pitch: 64 }, // ordinal 2
  { start_beats: 5.5, duration_beats: 0.5, pitch: 67 }, // ordinal 3
  { start_beats: 6, duration_beats: 2, pitch: 72 } // ordinal 4
];

describe("lesson scoreSupport（520 契约 §2/§4 谱面缝）", () => {
  it("materialScoreModel：窗口起点扣除（谱面相对窗口起点渲染）", () => {
    const model = materialScoreModel(NOTES, 4);
    expect(model.notes.map((note) => note.startBeats)).toEqual([0, 1, 1.5, 2]);
    expect(model.notes[0].pitch).toBe(60);
  });

  it("ordinalsToEmphasis：1 基序号→pitch+startBeats（相对窗口）；越界序号如实计入 unmatched", () => {
    const converted = ordinalsToEmphasis(NOTES, 4, [1, 3]);
    expect(converted.targets).toEqual([
      { pitch: 60, startBeats: 0 },
      { pitch: 67, startBeats: 1.5 }
    ]);
    expect(converted.unmatchedOrdinals).toEqual([]);

    const broken = ordinalsToEmphasis(NOTES, 4, [9]);
    expect(broken.targets).toEqual([]);
    expect(broken.unmatchedOrdinals).toEqual([9]);
  });

  it("snapshotScoreModel：快照音符直用（start=拍，无窗口扣除）", () => {
    const model = snapshotScoreModel([
      { start: 0, duration: 1, pitch: 72 },
      { start: 1, duration: 1, pitch: 74 }
    ]);
    expect(model.notes.map((note) => note.startBeats)).toEqual([0, 1]);
    expect(model.timeSignature).toEqual({ numerator: 4, denominator: 4 });
  });

  it("materialScoreModel：拍号表与弱起透传（486/492 同面）", () => {
    const model = materialScoreModel(NOTES, 4, { numerator: 3, denominator: 4 }, [{ start_beat: 0, numerator: 3, denominator: 4 }], 0.5);
    expect(model.timeSignature).toEqual({ numerator: 3, denominator: 4 });
    expect(model.timeSignatures?.[0]).toEqual({ startBeat: 0, numerator: 3, denominator: 4 });
    expect(model.pickupBeats).toBe(0.5);
  });
});
