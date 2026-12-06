// 492 SCORE-PICKUP-WEB-1 目标 7：带弱起的谱面进入编辑路径 fail-closed 测试
// （新增文件，不改既有测试）。createEditBuffer 是 编辑/草稿存盘/写内核 的上游
// 唯一入口（ScoreWorkbenchPanel 初始化与内核装载都经它），守门在此一处生效全链。

import { describe, expect, it } from "vitest";

import { createEditBuffer } from "./edit";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const pickupModel: ScoreModel = {
  timeSignature: { numerator: 3, denominator: 4 },
  notes: [kernelNote("k1", 60, 0, 0.5)],
  pickupBeats: 0.5
};

describe("createEditBuffer — 带弱起 fail-closed（492）", () => {
  it("带弱起的谱进入编辑路径：抛错并写明「带弱起的谱面目前只支持查看」", () => {
    expect(() => createEditBuffer(pickupModel)).toThrow(/带弱起的谱面目前只支持查看/);
    expect(() => createEditBuffer(pickupModel)).toThrow(/弱起 0\.5 拍/);
  });

  it("无弱起模型不受守门影响（可编辑）", () => {
    const plain: ScoreModel = {
      timeSignature: { numerator: 3, denominator: 4 },
      notes: [kernelNote("k1", 60, 0, 0.5)]
    };
    expect(() => createEditBuffer(plain)).not.toThrow();
  });

  it("pickupBeats = 0（缺省同义）：不守门", () => {
    const zero: ScoreModel = { ...pickupModel, pickupBeats: 0 };
    expect(() => createEditBuffer(zero)).not.toThrow();
  });
});
