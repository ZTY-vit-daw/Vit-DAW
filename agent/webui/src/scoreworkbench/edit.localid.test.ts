// 557 SCORE-LOCAL-ID-1：本地音符编号——placeNote 编号递增必须落在返回的新缓冲上
// （真栈现象：铅笔连落三音同号 local-1，橡皮点一个删一片）。链式输入模拟面板
// setState 链：每次以上一次返回的缓冲为输入。
import { describe, expect, it } from "vitest";

import { createEditBuffer, placeNote, type EditBuffer } from "./edit";
import type { ScoreModel } from "./model";

const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

// 模拟面板 setState 链：连落三个八分（tick 0 / 2 / 4）。
function placeThree(buffer: EditBuffer): { ids: string[]; buffer: EditBuffer } {
  const ids: string[] = [];
  let current = buffer;
  for (const tick of [0, 2, 4]) {
    current = placeNote(current, 72, tick, 2);
    ids.push(current.working.notes[current.working.notes.length - 1].id);
  }
  return { ids, buffer: current };
}

describe("557 placeNote 本地编号", () => {
  it("连续三次 placeNote（链式输入）→ 三个 id 互不相同", () => {
    const { ids, buffer } = placeThree(createEditBuffer(emptyModel));
    expect(ids).toHaveLength(3);
    expect(new Set(ids).size).toBe(3);
    // 返回缓冲的计数器已推进（下一次落音不再从头编号）
    expect(buffer.nextLocalID).toBe(4);
    // 模型里的三个音符 id 就是派发时记录的三个（无同号覆写）
    expect(buffer.working.notes.map((note) => note.id)).toEqual(ids);
  });

  it("防碰撞：working.notes 已占用 local-1 → 新音跳到未占用的 local-2，且计数器继续前进", () => {
    const seeded: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "local-1", pitch: 72, startBeats: 2, lengthBeats: 1 }]
    };
    const first = placeNote(createEditBuffer(seeded), 72, 0, 2);
    const placed = first.working.notes.find((note) => note.startBeats === 0);
    expect(placed?.id).toBe("local-2");
    // 下一次落音继续递增，不再撞已占用的 local-1 / local-2
    // 561 口径改写：原第二次落点 tick8 与 local-1[8,12) 重叠——561 起 placeNote
    // 拒绝重叠（不再 paint 覆盖），落点移到空档 tick12；验证意图（计数器前进+防
    // 同号）不变。
    const second = placeNote(first, 72, 12, 2);
    const placedAgain = second.working.notes.find((note) => note.startBeats === 3);
    expect(placedAgain?.id).toBe("local-3");
  });
});
