// 520 LESSON-PANEL-1：谱面支撑（只读呈现 + 点选写侧）。
// - E14 片段音符 / E11 快照音符 → ScoreModel（复用 project/midiScore 的
//   scoreModelFromNotes——486/492 拍号表与弱起面同源）。
// - 点选/讲解高亮 → 508 emphasis 通道（EmphasisTarget=pitch+startBeats，
//   相对谱面起点=窗口起点；render.ts resolveEmphasis 精确 tick 匹配）。
// - 点选锚点：渲染几何（tickRows x + pitchGeometry y）→ 每音一个透明点击靶
//   （data-lesson-score-click-target={ordinal}；ordinal=1 基、SegmentNotes 序）。

import { GRID_PER_BEAT, onGridAt, TUPLET_GRID_PER_BEAT, type ScoreModel, type TimeSignature } from "../scoreworkbench/model";
import { scoreModelFromNotes } from "../project/midiScore";
import { yForPitch, type EmphasisTarget, type RenderResult } from "../scoreworkbench/render";
import type { MaterialScoreNote, SnapNote } from "./types";

export type TimeSignatureChangeInput = { start_beat: number; numerator: number; denominator: number };

// SCORE-TUPLET-1：材料读数是否含 16 分网格外的三连音（1/3、2/3 拍）——
// start/length 任一不在 4 网格即按 12 网格建模（是否真的落在 1/12 网格由
// validateModel fail-closed 裁决；不是 1/12 倍数的脏数据仍报 grid_misaligned）。
function needsTupletGrid(raw: ReadonlyArray<{ startBeats: number; lengthBeats: number }>): boolean {
  return raw.some(
    (note) => !onGridAt(note.startBeats, GRID_PER_BEAT) || !onGridAt(note.lengthBeats, GRID_PER_BEAT)
  );
}

// 片段音符 → 只读谱面模型。startBeats 相对窗口起点（E14 window_start_beats
// 已由调用方扣除或本函数扣除——传 absolute=true 时先减 windowStart）。
// SCORE-TUPLET-1：自动检测 1/3 拍材料并落 gridPerBeat=12（其余仍按 4，旧行为
// 逐字不变；编辑器/快照/midi 链路不经过本函数）。
export function materialScoreModel(
  notes: MaterialScoreNote[],
  windowStartBeats: number,
  timeSignature?: TimeSignature,
  timeSignatures?: TimeSignatureChangeInput[],
  pickupBeats?: number
): ScoreModel {
  const raw = notes.map((note) => ({
    pitch: note.pitch,
    startBeats: Math.max(0, note.start_beats - windowStartBeats),
    lengthBeats: note.duration_beats
  }));
  const gridPerBeat = needsTupletGrid(raw) ? TUPLET_GRID_PER_BEAT : GRID_PER_BEAT;
  return scoreModelFromNotes(
    raw,
    timeSignature,
    timeSignatures?.map((entry) => ({ startBeat: entry.start_beat, numerator: entry.numerator, denominator: entry.denominator })),
    pickupBeats,
    gridPerBeat
  );
}

// 快照音符（E11：start/duration 单位=拍，相对答题 clip 起点）→ 只读谱面模型。
export function snapshotScoreModel(notes: SnapNote[], timeSignature?: TimeSignature): ScoreModel {
  return scoreModelFromNotes(
    notes.map((note) => ({ pitch: note.pitch, startBeats: note.start, lengthBeats: note.duration })),
    timeSignature
  );
}

// 复算序号集（E3 highlight.kind=ordinals 或学生点选集合）→ emphasis 目标。
// 序号=notes 数组下标+1（SegmentNotes 序，引擎复算同源）；越界序号计入
// unmatched（fail-honest——题库/读数不一致显形，不静默丢）。
export function ordinalsToEmphasis(notes: MaterialScoreNote[], windowStartBeats: number, ordinals: number[]): {
  targets: EmphasisTarget[];
  unmatchedOrdinals: number[];
} {
  const targets: EmphasisTarget[] = [];
  const unmatchedOrdinals: number[] = [];
  for (const ordinal of ordinals) {
    const note = notes[ordinal - 1];
    if (!note) {
      unmatchedOrdinals.push(ordinal);
      continue;
    }
    targets.push({ pitch: note.pitch, startBeats: note.start_beats - windowStartBeats });
  }
  return { targets, unmatchedOrdinals };
}

export type ClickAnchor = { ordinal: number; x: number; y: number };

// 点选锚点：渲染结果几何 → 每音符一个点击位（音符序=渲染模型 notes 序，
// 与 materialScoreModel 输入序一致——scoreModelFromNotes 内部按 startBeats
// 稳定排序，onset 升序即 SegmentNotes 序）。找不到几何的音符跳过（不造锚点）。
export function clickAnchors(result: RenderResult, notes: Array<{ pitch: number; startBeats: number }>): ClickAnchor[] {
  const anchors: ClickAnchor[] = [];
  const spans = result.notation.measureSpans;
  // SCORE-TUPLET-1：按推导网格换算（12 网格的 1/3 拍 tick 常带浮点尾数，1e-6
  // 容差回整数；网格外音符不造锚点，不静默吸附）。
  const grid = result.notation.gridPerBeat;
  notes.forEach((note, index) => {
    const rawTick = note.startBeats * grid;
    const tick = Math.round(rawTick);
    if (Math.abs(rawTick - tick) >= 1e-6) return;
    let measure = -1;
    spans.forEach((span, spanIndex) => {
      if (measure < 0 && tick >= span.startTick && tick < span.endTick) {
        measure = spanIndex; // 行号=span 序（弱起模型下行 0=弱起行）
      }
    });
    if (measure < 0) return;
    const row = result.tickRows.get(measure) ?? [];
    const entry = row.find(([rowTick]) => rowTick === tick);
    if (!entry) return;
    let y: number;
    try {
      y = yForPitch(result, measure, note.pitch);
    } catch {
      return;
    }
    anchors.push({ ordinal: index + 1, x: entry[1], y });
  });
  return anchors;
}
