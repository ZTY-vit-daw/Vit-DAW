// @vitest-environment jsdom
// SCORE-WORKBENCH-1 M1：VF5 渲染命中测试（jsdom env——369 spike 亲证：无 canvas
// 仅文本测量告警，渲染正常）。断言：SVG 非空/符头计数/行内单调/命中检测/延音渲染。
import { describe, expect, it } from "vitest";

import { deriveNotation } from "./derive";
import type { KernelNote, ScoreModel } from "./model";
import { hitTest, midiPitchToKey, pitchAtY, pitchName, renderScoreInto, rowAtY, snapToGrid, xToTickContinuous, yForPitch } from "./render";

function kernelNote(id: string, pitch: number, startBeats: number, lengthBeats: number): KernelNote {
  return { id, pitch, startBeats, lengthBeats };
}

const spikeModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    kernelNote("k1", 72, 0.0, 0.75),
    kernelNote("k2", 67, 0.75, 0.25),
    kernelNote("k3", 71, 1.5, 0.5),
    kernelNote("k4", 76, 2.5, 1.0),
    kernelNote("k5", 79, 3.5, 1.0)
  ]
};

function makeContainer(): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  return container;
}

describe("VexFlow 5 render (jsdom, thin adapter)", () => {
  it("renders a non-empty SVG score for the lesson fixture", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    expect(result.svg.length).toBeGreaterThan(2000);
    expect(container.querySelectorAll("svg").length).toBeGreaterThan(0);
  });

  it("notehead glyph count >= note events (every note symbol draws a head)", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    const noteEvents = result.notation.events.filter((event) => event.kind === "note").length;
    const heads = (result.svg.match(/notehead/g) ?? []).length;
    expect(heads).toBeGreaterThanOrEqual(noteEvents);
  });

  it("tie glyph renders for tie groups (cross-barline pair included)", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    expect(result.notation.tieGroups.length).toBe(2);
    expect(result.svg).toContain("tie");
  });

  it("tick->x rows are populated per measure and monotonic within a row", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    expect(result.tickRows.size).toBe(3);
    for (const row of result.tickRows.values()) {
      expect(row.length).toBeGreaterThan(0);
      for (let i = 1; i < row.length; i++) {
        expect(row[i][1]).toBeGreaterThanOrEqual(row[i - 1][1] - 0.01);
      }
    }
  });

  it("hit test returns grid ticks inside a row and null outside rows", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    const row = result.tickRows.get(0) ?? [];
    expect(row.length).toBeGreaterThan(0);
    const firstX = row[0][1];
    const bounds = result.staveBounds.get(0);
    expect(bounds).toBeDefined();
    const hit = hitTest(result, firstX, (bounds?.y ?? 0) + 20);
    expect(hit).not.toBeNull();
    expect(hit?.measure).toBe(0);
    expect(Number.isInteger(hit?.tick)).toBe(true);
    // 远离所有行的 y → null
    expect(hitTest(result, 100, -500)).toBeNull();
    expect(hitTest(result, 100, 100000)).toBeNull();
  });

  it("xToTickContinuous interpolates between anchors and clamps at row ends", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, spikeModel);
    const row = result.tickRows.get(1) ?? [];
    if (row.length < 2) throw new Error("row too sparse for interpolation fixture");
    const [tickA, xa] = row[0];
    const [tickB, xb] = row[1];
    const mid = xToTickContinuous(row, (xa + xb) / 2);
    expect(mid).toBeGreaterThanOrEqual(tickA);
    expect(mid).toBeLessThanOrEqual(tickB);
    expect(xToTickContinuous(row, xa - 1000)).toBe(tickA);
    expect(xToTickContinuous(row, xb + 1000)).toBe(row[row.length - 1][0]);
  });

  it("snapToGrid rounds to integer ticks (16th grid)", () => {
    expect(snapToGrid(2.4)).toBe(2);
    expect(snapToGrid(2.6)).toBe(3);
    expect(snapToGrid(-1)).toBe(0);
  });

  it("midiPitchToKey maps 60=C4 and 72=C5", () => {
    expect(midiPitchToKey(60)).toBe("c/4");
    expect(midiPitchToKey(72)).toBe("c/5");
    expect(midiPitchToKey(61)).toBe("c#/4");
  });

  it("empty measure renders rests only (no crash, one row)", () => {
    const container = makeContainer();
    const result = renderScoreInto(container, { timeSignature: { numerator: 2, denominator: 4 }, notes: [] });
    expect(result.tickRows.size).toBe(1);
    expect(result.notation.events.every((event) => event.kind === "rest")).toBe(true);
    expect(rowAtY(result, (result.staveBounds.get(0)?.y ?? 0) + 10)).toBe(0);
  });

  it("render is deterministic across two renders of the same model (shape parity)", () => {
    const a = renderScoreInto(makeContainer(), spikeModel);
    const b = renderScoreInto(makeContainer(), spikeModel);
    expect(a.notation).toEqual(b.notation);
    expect(a.tickRows.size).toBe(b.tickRows.size);
    expect(deriveNotation(spikeModel)).toEqual(b.notation);
  });

  // ---- 462 SCORE-EDIT-PITCH-DRAG-1：谱线音高几何 ----

  it("pitch geometry is published per measure with positive step (462)", () => {
    const result = renderScoreInto(makeContainer(), spikeModel);
    expect(result.pitchGeometry.size).toBe(3);
    for (const geo of result.pitchGeometry.values()) {
      expect(geo.stepY).toBeGreaterThan(0);
      expect(Number.isFinite(geo.topLineY)).toBe(true);
    }
  });

  it("pitchAtY maps staff lines to treble naturals: top line=F5, middle line=B4, bottom line=E4 (462)", () => {
    const result = renderScoreInto(makeContainer(), spikeModel);
    const geo = result.pitchGeometry.get(0)!;
    expect(pitchAtY(result, 0, geo.topLineY)).toBe(77); // line 0 = F5
    expect(pitchAtY(result, 0, geo.topLineY + 2 * geo.stepY)).toBe(74); // line 1 = D5（线到线=2 音级）
    expect(pitchAtY(result, 0, geo.topLineY + 4 * geo.stepY)).toBe(71); // line 2 = B4（中线）
    expect(pitchAtY(result, 0, geo.topLineY + 8 * geo.stepY)).toBe(64); // line 4 = E4（底线）
    // 顶线上方/下方半程（间位）与越界 clamp
    expect(pitchAtY(result, 0, geo.topLineY - geo.stepY)).toBe(79); // 顶线上方间位 = G5
    expect(pitchAtY(result, 0, geo.topLineY - 1000)).toBe(96); // clamp C7
    expect(pitchAtY(result, 0, geo.topLineY + 1000)).toBe(36); // clamp C2
    // 几何缺席 → null（不静默猜）
    expect(pitchAtY(result, 99, geo.topLineY)).toBeNull();
  });

  it("yForPitch inverts pitchAtY for natural pitches (roundtrip, 462)", () => {
    const result = renderScoreInto(makeContainer(), spikeModel);
    for (const pitch of [60, 64, 67, 71, 72, 74, 76, 79, 84]) {
      const y = yForPitch(result, 0, pitch);
      expect(pitchAtY(result, 0, y)).toBe(pitch);
    }
    // 非自然音高落其自然字母位（VF 渲染惯例：c#4 画在 c4 线位）
    expect(pitchAtY(result, 0, yForPitch(result, 0, 61))).toBe(60);
  });

  it("pitchName renders octaves and accidentals (462)", () => {
    expect(pitchName(60)).toBe("C4");
    expect(pitchName(72)).toBe("C5");
    expect(pitchName(61)).toBe("C#4");
    expect(pitchName(79)).toBe("G5");
  });
});
