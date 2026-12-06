// SCORE-WORKBENCH-1 M2：编辑缓冲纯函数边界测试（paint 拆分/边界拒绝/dirty/diff/patch）。
import { describe, expect, it } from "vitest";

import {
  bufferDirty,
  bufferDiffSummary,
  buildApplyPatch,
  createEditBuffer,
  dotToggleTargetTicks,
  dragNote,
  placeNote,
  setDuration,
  setPitch,
  spanOverlapsNote,
  tieEstablish,
  tieRelease,
  toggleDot
} from "./edit";
import type { ScoreModel } from "./model";

const base: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "n1", pitch: 60, startBeats: 0, lengthBeats: 1 },
    { id: "n2", pitch: 62, startBeats: 1, lengthBeats: 0.5 }
  ]
};

describe("edit buffer ops (M2, pure)", () => {
  it("createEditBuffer starts clean; edits mark dirty with diff counts", () => {
    const buffer = createEditBuffer(base);
    expect(bufferDirty(buffer)).toBe(false);
    // tick6=[6,8) 是休止窗（n2=[4,6)），干净落符不覆盖
    const edited = placeNote(buffer, 72, 6, 2);
    expect(bufferDirty(edited)).toBe(true);
    expect(bufferDiffSummary(edited)).toEqual({ added: 1, removed: 0, changed: 0 });
    // 原缓冲不可变（base 不被污染）
    expect(bufferDirty(buffer)).toBe(false);
  });

  // ---- 561 SCORE-DUR-SNAP-1：重叠不写入/不移动（paint 语义退出 placeNote/dragNote；
  // clearSpan 只保留在 insertRest/setDuration 的休止与改时值路径）----

  it("561: placeNote refuses partial overlap — buffer as-is, old note intact", () => {
    const buffer = createEditBuffer(base); // n1=[0,4) n2=[4,6)
    // [2,4) ⊂ n1 → 部分重叠 → 不写入（旧实现截短 n1，561 裁定废止）
    const refused = placeNote(buffer, 72, 2, 2);
    expect(refused).toBe(buffer);
    expect(refused.working.notes.find((note) => note.id === "n1")?.lengthBeats).toBe(1);
    expect(refused.working.notes).toHaveLength(2);
    expect(bufferDirty(refused)).toBe(false);
  });

  it("561: placeNote refuses full overlap — old note duration unchanged", () => {
    const buffer = createEditBuffer(base);
    const refused = placeNote(buffer, 72, 4, 2); // [4,6) == n2 → 完全重叠
    expect(refused).toBe(buffer);
    const n2 = refused.working.notes.find((note) => note.id === "n2");
    expect(n2?.startBeats).toBe(1);
    expect(n2?.lengthBeats).toBe(0.5);
  });

  it("561: placeNote still writes into a free span (相邻相接不算重叠)", () => {
    const buffer = createEditBuffer(base);
    const edited = placeNote(buffer, 72, 6, 2); // [6,8) 空（n2 末尾相接）
    expect(bufferDirty(edited)).toBe(true);
    expect(edited.working.notes).toHaveLength(3);
  });

  // 570：insertRest 已删（休止工具=纯光标定位，无清除语义；空档由推导层画休止）。

  it("setDuration/toggleDot cycles via the dot table; 16th dot is a no-op", () => {
    const buffer = createEditBuffer(base);
    expect(toggleDot(buffer, "n2").working.notes.find((note) => note.id === "n2")?.lengthBeats).toBe(0.75);
    expect(toggleDot(createEditBuffer({ ...base, notes: [{ id: "s", pitch: 60, startBeats: 0, lengthBeats: 0.25 }] }), "s").working.notes[0]
      .lengthBeats).toBe(0.25);
    expect(setDuration(buffer, "n2", 4).working.notes.find((note) => note.id === "n2")?.lengthBeats).toBe(1);
  });

  it("566 B：附点表覆盖 二分↔附点二分（2↔3 拍）；全音符无附点格（4 拍→null）", () => {
    expect(dotToggleTargetTicks(0.5)).toBe(3); // 八分 → 附点八分
    expect(dotToggleTargetTicks(1)).toBe(6); // 四分 → 附点四分
    expect(dotToggleTargetTicks(2)).toBe(12); // 二分 → 附点二分
    expect(dotToggleTargetTicks(3)).toBe(8); // 附点二分 → 二分
    expect(dotToggleTargetTicks(4)).toBeNull(); // 全音符无附点格
    expect(dotToggleTargetTicks(0.25)).toBeNull(); // 十六分无附点格
    // 二分 + 附点 = 附点二分（3 拍）——编辑层语义与 R1.6 长音表同源。
    const half: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "h", pitch: 60, startBeats: 0, lengthBeats: 2 }]
    };
    expect(toggleDot(createEditBuffer(half), "h").working.notes[0].lengthBeats).toBe(3);
  });

  it("tieEstablish rejects non-adjacent or different-pitch pairs (no hidden side effect)", () => {
    const buffer = createEditBuffer(base); // n1(C4)[0,1) 与 n2(D4)[1,1.5)：音高不同
    const rejected = tieEstablish(buffer, "n1", "n2");
    expect(rejected).toBe(buffer);
    const same: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        { id: "p", pitch: 60, startBeats: 0, lengthBeats: 0.5 },
        { id: "q", pitch: 60, startBeats: 1.25, lengthBeats: 0.5 }
      ]
    };
    expect(tieEstablish(createEditBuffer(same), "p", "q").working.notes).toHaveLength(2);
  });

  it("tieRelease only splits strictly inside the note", () => {
    const buffer = createEditBuffer(base);
    const n1 = buffer.working.notes.find((note) => note.id === "n1");
    expect(n1).toBeDefined();
    expect(tieRelease(buffer, "n1", 0)).toBe(buffer); // 起点=边界
    expect(tieRelease(buffer, "n1", 4)).toBe(buffer); // 终点=边界
    const split = tieRelease(buffer, "n1", 2);
    expect(split.working.notes.map((note): [string, number, number] => [note.id, note.startBeats, note.lengthBeats]).sort((a, b) => a[1] - b[1])).toEqual([
      ["n1", 0, 0.5],
      ["n1#split-2", 0.5, 0.5],
      ["n2", 1, 0.5]
    ]);
  });

  it("561: dragNote refuses when the destination overlaps another note (self excluded)", () => {
    const buffer = createEditBuffer(base);
    // n2(2 ticks) → [2,4) ⊂ n1[0,4) 部分重叠 → 不移动（旧实现截短 n1，561 裁定废止）
    const refused = dragNote(buffer, "n2", 2);
    expect(refused).toBe(buffer);
    expect(refused.working.notes.find((note) => note.id === "n1")?.lengthBeats).toBe(1);
    expect(refused.working.notes.find((note) => note.id === "n2")?.startBeats).toBe(1);
  });

  it("561: spanOverlapsNote — 三处共用判定（部分/完全/空档/排除自身）", () => {
    const model = createEditBuffer(base).working; // n1=[0,4) n2=[4,6)
    expect(spanOverlapsNote(model, 2, 4)).toBe(true); // 与 n1 部分重叠
    expect(spanOverlapsNote(model, 4, 6)).toBe(true); // 与 n2 完全重叠
    expect(spanOverlapsNote(model, 6, 8)).toBe(false); // 空档（与 n2 相接不算）
    expect(spanOverlapsNote(model, 0, 4, "n1")).toBe(false); // 只命中自身 → 排除后无重叠
    expect(spanOverlapsNote(model, 5, 7, "n1")).toBe(true); // 排除 n1 后仍撞 n2
  });

  it("buildApplyPatch emits one replace_region covering the clip, notes sorted by start", () => {
    const buffer = createEditBuffer(base);
    const edited = placeNote(buffer, 72, 6, 2);
    const patch = buildApplyPatch(edited, 8);
    expect(patch.op).toBe("replace_region");
    expect(patch.region_start).toBe(0);
    expect(patch.region_length).toBe(8);
    expect(patch.time_unit).toBe("beats");
    expect(patch.notes.map((note) => note.start)).toEqual([0, 1, 1.5]);
    expect(patch.notes.every((note) => !("id" in note))).toBe(true); // 内核自assign id，回读重绑
  });

  // ---- 462 SCORE-EDIT-PITCH-DRAG-1：音高改写原语 ----

  it("setPitch changes pitch with span untouched; unknown id and out-of-range are no-ops (462)", () => {
    const buffer = createEditBuffer(base);
    const edited = setPitch(buffer, "n1", 67);
    const n1 = edited.working.notes.find((note) => note.id === "n1");
    expect(n1?.pitch).toBe(67);
    expect(n1?.startBeats).toBe(0); // 跨度不变
    expect(n1?.lengthBeats).toBe(1);
    expect(bufferDirty(edited)).toBe(true);
    // 原缓冲不可变
    expect(buffer.working.notes.find((note) => note.id === "n1")?.pitch).toBe(60);
    // 未知 id / 越界音高 = 原样返回（fail-honest）
    expect(setPitch(buffer, "nope", 67)).toBe(buffer);
    expect(setPitch(buffer, "n1", 128)).toBe(buffer);
    expect(setPitch(buffer, "n1", -1)).toBe(buffer);
    expect(setPitch(buffer, "n1", 60.5)).toBe(buffer);
  });

  it("dragNote accepts an optional pitch (move+pitch in one paint op) (462)", () => {
    const buffer = createEditBuffer(base);
    const moved = dragNote(buffer, "n2", 6, 79); // n2 → tick6 且改音高 G5
    const n2 = moved.working.notes.find((note) => note.id === "n2");
    expect(n2?.startBeats).toBe(1.5);
    expect(n2?.pitch).toBe(79);
    expect(n2?.lengthBeats).toBe(0.5);
    // 省略 pitch = 纯时间位移动（374 语义不变）
    const timeOnly = dragNote(buffer, "n2", 6);
    expect(timeOnly.working.notes.find((note) => note.id === "n2")?.pitch).toBe(62);
    // 非法 pitch 值被忽略（仍移动时间位）
    const invalid = dragNote(buffer, "n2", 6, 999);
    expect(invalid.working.notes.find((note) => note.id === "n2")?.pitch).toBe(62);
  });
});
