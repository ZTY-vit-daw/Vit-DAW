// 564 SCORE-SPLIT-UNDO-1：本地编辑撤销历史（缓冲栈，纯模块）。
// 只覆盖本地编辑——一切使 working 缓冲变化的操作（落音/删除/拆音/延音接续解除/
// 时值/附点/清空/拖动）在变化发生后压栈；「写入内核」成功或「放弃修改」后整栈
// 清空（重基后的缓冲不可再回到重基前的本地状态）。容量 50，超出丢最旧（覆盖
// 一次作答的全部误操作绰绰有余）。空格「空一格」的光标移动不入栈（光标是输入
// 位置、不是编辑内容——撤销它没有可逆的编辑语义）。

import type { EditBuffer } from "./edit";

export type EditHistory = {
  readonly undoStack: readonly EditBuffer[];
  readonly redoStack: readonly EditBuffer[];
};

const HISTORY_LIMIT = 50;

export function createEditHistory(): EditHistory {
  return { undoStack: [], redoStack: [] };
}

// 缓冲实际变化（next !== previous 引用不同）后调用：压入变化前的缓冲、清空重做栈。
export function pushEditHistory(history: EditHistory, previous: EditBuffer): EditHistory {
  const undoStack = [...history.undoStack, previous];
  return { undoStack: undoStack.slice(Math.max(0, undoStack.length - HISTORY_LIMIT)), redoStack: [] };
}

// 撤销：返回被恢复的缓冲与新栈；空栈 → null（调用方提示，不动作）。
export function undoEdit(history: EditHistory, current: EditBuffer): { history: EditHistory; buffer: EditBuffer } | null {
  const previous = history.undoStack[history.undoStack.length - 1];
  if (!previous) {
    return null;
  }
  return {
    history: { undoStack: history.undoStack.slice(0, -1), redoStack: [current, ...history.redoStack] },
    buffer: previous
  };
}

// 重做：返回被恢复的缓冲与新栈；空栈 → null。
export function redoEdit(history: EditHistory, current: EditBuffer): { history: EditHistory; buffer: EditBuffer } | null {
  const next = history.redoStack[0];
  if (!next) {
    return null;
  }
  return {
    history: { undoStack: [...history.undoStack, current], redoStack: history.redoStack.slice(1) },
    buffer: next
  };
}

// 整栈清空（写入内核成功 / 放弃修改 / 重新装载后的语义）。
export function clearEditHistory(_history: EditHistory): EditHistory {
  return createEditHistory();
}
