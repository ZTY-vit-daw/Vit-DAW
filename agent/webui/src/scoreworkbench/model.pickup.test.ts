// 492 SCORE-PICKUP-WEB-1：ScoreModel.pickupBeats 校验测试（新增文件，不改既有测试）。
// 卡面目标 2：可选 pickupBeats（单位=拍；缺省 0；没有该字段的旧模型推导结果与
// 改动前完全一致）。validatePickupBeats：undefined/0=无弱起（合法）；必须有限
// 非负且落 16 分网格（网格外 fail-closed 不取整）。

import { describe, expect, it } from "vitest";

import { ModelError, validateModel, validatePickupBeats } from "./model";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

function model(pickupBeats?: number): ScoreModel {
  const base: ScoreModel = {
    timeSignature: { numerator: 3, denominator: 4 },
    notes: [kernelNote("k1", 60, 0, 0.5)]
  };
  if (pickupBeats !== undefined) {
    base.pickupBeats = pickupBeats;
  }
  return base;
}

describe("validatePickupBeats — 缺省与合法值", () => {
  it("字段缺席（旧模型）：零变化，不抛错", () => {
    expect(() => validatePickupBeats(model())).not.toThrow();
    expect(() => validateModel(model())).not.toThrow();
    expect(model().pickupBeats).toBeUndefined();
  });

  it("0 = 无弱起：合法", () => {
    expect(() => validatePickupBeats(model(0))).not.toThrow();
    expect(() => validateModel(model(0))).not.toThrow();
  });

  it("0.5（弱起半拍）：合法", () => {
    expect(() => validatePickupBeats(model(0.5))).not.toThrow();
    expect(() => validateModel(model(0.5))).not.toThrow();
  });

  it("1.25（落 16 分网格）：合法", () => {
    expect(() => validatePickupBeats(model(1.25))).not.toThrow();
  });
});

describe("validatePickupBeats — 非法值 fail-closed", () => {
  it("负数：抛 bad_pickup", () => {
    try {
      validatePickupBeats(model(-0.5));
      throw new Error("expected throw");
    } catch (error) {
      expect(error).toBeInstanceOf(ModelError);
      expect((error as ModelError).code).toBe("bad_pickup");
      expect((error as ModelError).message).toContain("finite non-negative");
    }
  });

  it("非有限数（NaN/Infinity）：抛 bad_pickup", () => {
    expect(() => validatePickupBeats(model(Number.NaN))).toThrow(ModelError);
    expect(() => validatePickupBeats(model(Number.POSITIVE_INFINITY))).toThrow(/finite non-negative/);
  });

  it("网格外（0.3 拍）：抛 grid_misaligned 不取整", () => {
    try {
      validatePickupBeats(model(0.3));
      throw new Error("expected throw");
    } catch (error) {
      expect(error).toBeInstanceOf(ModelError);
      expect((error as ModelError).code).toBe("grid_misaligned");
      expect((error as ModelError).message).toContain("not on 16th grid");
    }
  });
});

describe("旧模型零变化（AGENTS §11 缺省语义）", () => {
  it("无 pickupBeats 字段的模型经 validateModel 行为与改动前一致", () => {
    // 既有非法输入（越界 pitch）仍按原错误码抛出——新校验不改变旧路径。
    const bad: ScoreModel = {
      timeSignature: { numerator: 3, denominator: 4 },
      notes: [kernelNote("k1", 200, 0, 0.5)]
    };
    try {
      validateModel(bad);
      throw new Error("expected throw");
    } catch (error) {
      expect((error as ModelError).code).toBe("bad_pitch");
    }
  });
});
