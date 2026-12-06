// 564 SCORE-SPLIT-UNDO-1：本地编辑撤销历史（纯模块，无 jsdom）。
import { describe, expect, it } from "vitest";

import { clearEditHistory, createEditHistory, pushEditHistory, redoEdit, undoEdit } from "./editHistory";
import { createEditBuffer } from "./edit";
import type { ScoreModel } from "./model";

const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

describe("564 编辑撤销历史", () => {
  it("push 后 undo 回到前一缓冲；redo 回到后一缓冲", () => {
    const a = createEditBuffer(emptyModel);
    const b = createEditBuffer(emptyModel);
    let history = createEditHistory();
    history = pushEditHistory(history, a); // a → b 的变化发生后：压入 a（仅一次）
    const undo1 = undoEdit(history, b);
    expect(undo1).not.toBeNull();
    expect(undo1!.buffer).toBe(a);
    const redo1 = redoEdit(undo1!.history, undo1!.buffer);
    expect(redo1).not.toBeNull();
    expect(redo1!.buffer).toBe(b);
  });

  it("新编辑清空重做栈；空栈 undo/redo 返回 null", () => {
    const a = createEditBuffer(emptyModel);
    let history = createEditHistory();
    expect(undoEdit(history, a)).toBeNull();
    expect(redoEdit(history, a)).toBeNull();
    history = pushEditHistory(history, a);
    const undo1 = undoEdit(history, a)!;
    history = undo1.history;
    // 撤销后做新编辑 → 重做栈清空
    history = pushEditHistory(history, undo1.buffer);
    expect(redoEdit(history, history.undoStack[0])).toBeNull();
  });

  it("clearEditHistory 整栈清空（写入内核 / 放弃修改语义）", () => {
    const a = createEditBuffer(emptyModel);
    let history = pushEditHistory(createEditHistory(), a);
    history = clearEditHistory(history);
    expect(history.undoStack).toHaveLength(0);
    expect(history.redoStack).toHaveLength(0);
    expect(undoEdit(history, a)).toBeNull();
  });
});
