// 566 EDITOR-GENERIC-PALETTE-1 B：R1.6 长音不拆（常规分组）与二分休止的推导锚点。
// DERIVATION_RULES.md §1 R1.6 / §2 整组单符号表 / 休止表的实现面测试。
// 4/4：第 1–2、3–4 拍二分；整小节全音符。3/4：第 1–2 拍二分；整小节附点二分。
// 2/4：整小节二分。其余跨拍线音/空档照旧切分并入延音链（R1.2/R1.5/R3）。
import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import type { ScoreModel } from "./model";

type NoteSpec = { id?: string; pitch?: number; startBeats: number; lengthBeats: number };

function model(numerator: number, notes: NoteSpec[]): ScoreModel {
  return {
    timeSignature: { numerator, denominator: 4 },
    notes: notes.map((note, index) => ({
      id: note.id ?? `k${index + 1}`,
      pitch: note.pitch ?? 72,
      startBeats: note.startBeats,
      lengthBeats: note.lengthBeats
    }))
  };
}

// 小节事件签名："note:8" = 音符段长 8 tick；"rest:16W" = R2-W 整小节全休止。
function signature(numerator: number, notes: NoteSpec[], measure = 0): string[] {
  const notation = deriveNotation(model(numerator, notes));
  return notation.events
    .filter((event) => event.measure === measure)
    .map((event) => `${event.kind}:${event.sizeSixteenths}${event.wholeMeasure ? "W" : ""}`);
}

function tieGroupsOf(numerator: number, notes: NoteSpec[]): Array<number[]> {
  return deriveNotation(model(numerator, notes)).tieGroups;
}

describe("R1.6 4/4 长音不拆（第 1–2 / 3–4 拍二分、整小节全音符）", () => {
  it("第 1–2 拍二分：单符号 size=8，无延音链；后半小节空档=二分休止", () => {
    expect(signature(4, [{ startBeats: 0, lengthBeats: 2 }])).toEqual(["note:8", "rest:8"]);
    expect(tieGroupsOf(4, [{ startBeats: 0, lengthBeats: 2 }])).toEqual([]);
  });

  it("第 3–4 拍二分：单符号 size=8（起点 tick 8），前半小节空档=二分休止", () => {
    expect(signature(4, [{ startBeats: 2, lengthBeats: 2 }])).toEqual(["rest:8", "note:8"]);
  });

  it("整小节全音符：单符号 size=16", () => {
    expect(signature(4, [{ startBeats: 0, lengthBeats: 4 }])).toEqual(["note:16"]);
  });

  it("其他跨拍线二分（第 2–3 拍起）：照旧切分为两个四分延音链", () => {
    expect(signature(4, [{ startBeats: 1, lengthBeats: 2 }])).toEqual(["rest:4", "note:4", "note:4", "rest:4"]);
    expect(tieGroupsOf(4, [{ startBeats: 1, lengthBeats: 2 }])).toEqual([[4, 8]]);
  });

  it("4/4 附点二分不做整组归并：三个四分延音链（R1.5 边界不变）", () => {
    expect(signature(4, [{ startBeats: 0, lengthBeats: 3 }])).toEqual(["note:4", "note:4", "note:4", "rest:4"]);
    expect(tieGroupsOf(4, [{ startBeats: 0, lengthBeats: 3 }])).toEqual([[0, 4, 8]]);
  });

  it("小节内两个二分（第 1–2 + 3–4 拍）：两个单符号", () => {
    expect(
      signature(4, [
        { startBeats: 0, lengthBeats: 2 },
        { startBeats: 2, lengthBeats: 2 }
      ])
    ).toEqual(["note:8", "note:8"]);
  });
});

describe("R1.6 3/4 长音不拆（第 1–2 拍二分、整小节附点二分）", () => {
  it("第 1–2 拍二分：单符号 size=8", () => {
    expect(signature(3, [{ startBeats: 0, lengthBeats: 2 }])).toEqual(["note:8", "rest:4"]);
  });

  it("整小节附点二分：单符号 size=12", () => {
    expect(signature(3, [{ startBeats: 0, lengthBeats: 3 }])).toEqual(["note:12"]);
  });

  it("第 2–3 拍二分：不属常规分组，切分为两个四分延音链", () => {
    expect(signature(3, [{ startBeats: 1, lengthBeats: 2 }])).toEqual(["rest:4", "note:4", "note:4"]);
    expect(tieGroupsOf(3, [{ startBeats: 1, lengthBeats: 2 }])).toEqual([[4, 8]]);
  });
});

describe("R1.6 2/4 长音不拆（整小节二分）", () => {
  it("整小节二分：单符号 size=8", () => {
    expect(signature(2, [{ startBeats: 0, lengthBeats: 2 }])).toEqual(["note:8"]);
  });

  it("跨小节线的 3 拍音：照旧切分延音链（不做整组单符号）", () => {
    expect(tieGroupsOf(2, [{ startBeats: 0, lengthBeats: 3 }])).toEqual([[0, 4, 8]]);
    expect(signature(2, [{ startBeats: 0, lengthBeats: 3 }], 0)).toEqual(["note:4", "note:4"]);
  });
});

describe("R1.6 休止同规则（二分休止；整小节空仍 R2-W 全休止）", () => {
  it("4/4 第 1–2 拍空档 → 单个二分休止（不再拆成两个四分休止）", () => {
    // 音符占 tick 8–12（第 3 拍），空档 [0,8) 对齐第 1–2 拍，[12,16) 第 4 拍。
    expect(signature(4, [{ startBeats: 2, lengthBeats: 1 }])).toEqual(["rest:8", "note:4", "rest:4"]);
  });

  it("4/4 第 3–4 拍空档 → 单个二分休止", () => {
    expect(signature(4, [{ startBeats: 0, lengthBeats: 2 }])).toEqual(["note:8", "rest:8"]);
  });

  it("3/4 第 1–2 拍空档 → 单个二分休止", () => {
    expect(signature(3, [{ startBeats: 2, lengthBeats: 1 }])).toEqual(["rest:8", "note:4"]);
  });

  it("非分组起点空档（第 2–3 拍）仍按拍切分为两个四分休止", () => {
    expect(
      signature(4, [
        { startBeats: 0, lengthBeats: 1 },
        { startBeats: 3, lengthBeats: 1 }
      ])
    ).toEqual(["note:4", "rest:4", "rest:4", "note:4"]);
  });

  it("整小节空：R2-W 全休止优先（4/4=16W、3/4=12W、2/4=8W），不被拆成二分休止", () => {
    expect(signature(4, [])).toEqual(["rest:16W"]);
    expect(signature(3, [])).toEqual(["rest:12W"]);
    expect(signature(2, [])).toEqual(["rest:8W"]);
  });
});
