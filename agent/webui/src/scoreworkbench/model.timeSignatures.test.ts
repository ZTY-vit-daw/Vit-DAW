// 486 SCORE-METER-MAP-1：ScoreModel 可选拍号表字段校验测试（新增文件，不改既有测试）。
// 卡面目标 3/7：单项表与 timeSignature 不一致 → fail-closed；分母非 4 → fail-closed；
// 无表字段的旧模型零变化（validateModel 不新增约束）。

import { describe, expect, it } from "vitest";

import {
  validateModel,
  type KernelNote,
  type ScoreModel,
  type TimeSignatureChange
} from "./model";
import { scoreModelFromNotes } from "../project/midiScore";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const table = (...entries: TimeSignatureChange[]): TimeSignatureChange[] => entries;

describe("validateTimeSignatures（经 validateModel）— fail-closed 面", () => {
  const baseNotes = [kernelNote("k1", 60, 0, 1)];

  it("单项表与 timeSignature 一致：合法", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: table({ startBeat: 0, numerator: 2, denominator: 4 })
    };
    expect(() => validateModel(model)).not.toThrow();
  });

  it("单项表与 timeSignature 不一致：抛错", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [],
      timeSignatures: table({ startBeat: 0, numerator: 2, denominator: 4 })
    };
    expect(() => validateModel(model)).toThrow(/timeSignatures\[0\].*must match timeSignature/);
  });

  it("任何一项分母不是 4（如 6/8）：抛错 bad_timesig", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: table(
        { startBeat: 0, numerator: 2, denominator: 4 },
        { startBeat: 2, numerator: 6, denominator: 8 }
      )
    };
    expect(() => validateModel(model)).toThrow(/denominator 8 not supported/);
  });

  it("首项 startBeat 非 0：抛错", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: table({ startBeat: 2, numerator: 2, denominator: 4 })
    };
    expect(() => validateModel(model)).toThrow(/startBeat must be 0/);
  });

  it("startBeat 非升序：抛错", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: table(
        { startBeat: 0, numerator: 2, denominator: 4 },
        { startBeat: 5, numerator: 3, denominator: 4 },
        { startBeat: 3, numerator: 2, denominator: 4 }
      )
    };
    expect(() => validateModel(model)).toThrow(/not ascending/);
  });

  it("分子非 1..8 正整数（0 与 9）：抛错", () => {
    for (const numerator of [0, 9]) {
      const model: ScoreModel = {
        timeSignature: { numerator: 2, denominator: 4 },
        notes: [],
        timeSignatures: table(
          { startBeat: 0, numerator: 2, denominator: 4 },
          { startBeat: 2, numerator, denominator: 4 }
        )
      };
      expect(() => validateModel(model)).toThrow(/unusable numerator/);
    }
  });

  it("startBeat 不在 16 分网格（0.125 拍）：抛错 grid_misaligned", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [],
      timeSignatures: table(
        { startBeat: 0, numerator: 2, denominator: 4 },
        { startBeat: 2.125, numerator: 3, denominator: 4 }
      )
    };
    expect(() => validateModel(model)).toThrow(/grid_misaligned.*2\.125/s);
  });

  it("拍号段不足整小节（卡面授权样例 4/4@0 + 3/4@1 拍）：合法（不抛错）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [kernelNote("k1", 60, 0, 1)],
      timeSignatures: table(
        { startBeat: 0, numerator: 4, denominator: 4 },
        { startBeat: 1, numerator: 3, denominator: 4 }
      )
    };
    expect(() => validateModel(model)).not.toThrow();
  });

  it("空表/非数组：抛错", () => {
    for (const bad of [[], "x"] as unknown[]) {
      const model = {
        timeSignature: { numerator: 2, denominator: 4 },
        notes: [],
        timeSignatures: bad
      } as ScoreModel;
      expect(() => validateModel(model)).toThrow(/non-empty array/);
    }
  });

  it("无表字段的旧模型：校验零变化（不新增约束）", () => {
    const model: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 60, 0, 0.75), kernelNote("k2", 67, 0.75, 0.25)]
    };
    expect(() => validateModel(model)).not.toThrow();
  });
});

describe("scoreModelFromNotes — 拍号表参数（486 透传缝）", () => {
  it("只传 notes（既有调用方式）：4/4 缺省、无表字段、行为不变", () => {
    const model = scoreModelFromNotes([{ pitch: 60, startBeats: 0, lengthBeats: 1 }]);
    expect(model.timeSignature).toEqual({ numerator: 4, denominator: 4 });
    expect(model.timeSignatures).toBeUndefined();
    expect(model.notes).toHaveLength(1);
  });

  it("传 notes + 单拍号（既有调用方式）：行为不变、无表字段", () => {
    const model = scoreModelFromNotes([{ pitch: 60, startBeats: 0, lengthBeats: 1 }], { numerator: 3, denominator: 4 });
    expect(model.timeSignature).toEqual({ numerator: 3, denominator: 4 });
    expect(model.timeSignatures).toBeUndefined();
  });

  it("传表不传拍号：模型 timeSignature 取表首项", () => {
    const model = scoreModelFromNotes(
      [{ pitch: 60, startBeats: 0, lengthBeats: 0.5 }],
      undefined,
      table({ startBeat: 0, numerator: 2, denominator: 4 }, { startBeat: 2, numerator: 3, denominator: 4 })
    );
    expect(model.timeSignature).toEqual({ numerator: 2, denominator: 4 });
    expect(model.timeSignatures).toEqual([
      { startBeat: 0, numerator: 2, denominator: 4 },
      { startBeat: 2, numerator: 3, denominator: 4 }
    ]);
  });

  it("显式拍号与表首项不一致：抛错（fail-closed）", () => {
    expect(() =>
      scoreModelFromNotes(
        [{ pitch: 60, startBeats: 0, lengthBeats: 0.5 }],
        { numerator: 4, denominator: 4 },
        table({ startBeat: 0, numerator: 2, denominator: 4 }, { startBeat: 2, numerator: 3, denominator: 4 })
      )
    ).toThrow(/must match timeSignature/);
  });
});
