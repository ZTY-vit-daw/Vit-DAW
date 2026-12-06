// 486 SCORE-METER-MAP-1 目标 6：多段拍号谱进入编辑路径 fail-closed 测试
// （新增文件，不改既有测试）。编辑缓冲是 编辑/草稿存盘/写内核 的上游唯一入口
// （ScoreWorkbenchPanel 初始化与内核装载都经 createEditBuffer），守门在此一处
// 生效全链；panel 渲染期错误边界会把错误信息显形（data-score-error-message）。

import { describe, expect, it } from "vitest";

import { bufferDirty, createEditBuffer, placeNote } from "./edit";
import type { KernelNote, ScoreModel } from "./model";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const multiMeter: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [kernelNote("k1", 60, 0, 0.5)],
  timeSignatures: [
    { startBeat: 0, numerator: 2, denominator: 4 },
    { startBeat: 2, numerator: 3, denominator: 4 }
  ]
};

describe("createEditBuffer — 多段拍号 fail-closed（486）", () => {
  it("多段拍号表进入编辑路径：抛错并写明「多段拍号的谱面目前只支持查看」", () => {
    expect(() => createEditBuffer(multiMeter)).toThrow(/多段拍号的谱面目前只支持查看/);
  });

  it("单项表（≡单拍号）不守门：可编辑（编辑语义与单拍号一致）", () => {
    const single: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [kernelNote("k1", 60, 0, 0.5)],
      timeSignatures: [{ startBeat: 0, numerator: 2, denominator: 4 }]
    };
    const buffer = createEditBuffer(single);
    const next = placeNote(buffer, 67, 2, 2);
    expect(next.working.notes).toHaveLength(2);
    expect(bufferDirty(buffer)).toBe(false);
  });

  it("旧模型（无表字段）不受守门影响", () => {
    const legacy: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };
    expect(() => createEditBuffer(legacy)).not.toThrow();
  });
});
