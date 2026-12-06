/*
 * 492 SCORE-PICKUP-WEB-1 R2：弱起+拍号表的三条入口收敛测试（新增文件，不改既有测试）。
 * 主管裁定：拍号表 startBeat 原点=谱的起点（tick 0），弱起不平移表——同一份数据
 * （弱起 0.5 拍；表 {0→2/4, 2.5→3/4, 5.5→2/4}，绝对坐标；内容 14 音到 7 拍）
 * 经三条入口必须产出完全一致的模型与推导：
 *   A. parseMidiScore（MIDI 直解：tick 0 marker VIT_PICKUP_BEATS=0.5 +
 *      0x58 @tick 0/1200/2640，PPQ 480 → startBeat = tick ÷ 480）；
 *   B. material_score 路径（tutorMaterialScoreFromResponse 的 pickup_beats +
 *      time_signatures 线格式 → scoreModelFromNotes，与 loader 同构）；
 *   C. 直接模型构造（canonical ScoreModel）。
 * 期望推导：弱起行 [0, 0.5)；2/4 小节 [0.5, 2.5)；3/4 小节 [2.5, 5.5)；2/4 小节
 * [5.5, 7.5)（末段补整）；完整小节数 3；小节线在 0.5、2.5、5.5、7.5 拍。
 */

import { describe, expect, it } from "vitest";

import { parseMidiScore, scoreModelFromNotes } from "./midiScore";
import { createTutorScoreLoader, tutorMaterialScoreFromResponse } from "./projectService";
import type { ProjectService } from "./projectData";
import { deriveNotation } from "../scoreworkbench/derive";
import { GRID_PER_BEAT, type KernelNote, type ScoreModel } from "../scoreworkbench/model";

/* ---- 同一份数据（三入口共用） ---- */

const PICKUP_BEATS = 0.5;
const TABLE = [
  { startBeat: 0, numerator: 2, denominator: 4 },
  { startBeat: 2.5, numerator: 3, denominator: 4 },
  { startBeat: 5.5, numerator: 2, denominator: 4 }
];
// 14 音（0.5 拍步进，0 到 7 拍全覆盖；按 start 升序 → parseMidiScore/loader 同名 m1..m14）。
const CANONICAL_NOTES: KernelNote[] = Array.from({ length: 14 }, (_, index) => ({
  id: `m${index + 1}`,
  pitch: 60 + (index % 5),
  startBeats: index * 0.5,
  lengthBeats: 0.5
}));
const canonicalModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: CANONICAL_NOTES,
  pickupBeats: PICKUP_BEATS,
  timeSignatures: TABLE
};
const canonicalDerivation = deriveNotation(canonicalModel);

describe("弱起+拍号表三入口收敛（492 R2）— canonical 推导语义", () => {
  it("弱起行 [0,0.5)；完整小节 [0.5,2.5) 2/4、[2.5,5.5) 3/4、[5.5,7.5) 2/4", () => {
    expect(canonicalDerivation.pickup).toEqual({ startTick: 0, endTick: 2 });
    expect(canonicalDerivation.measures).toBe(3);
    expect(canonicalDerivation.measureSpans.map((span) => [span.startTick, span.endTick])).toEqual([
      [0, 2],
      [2, 10],
      [10, 22],
      [22, 30]
    ]);
    expect(canonicalDerivation.measureSpans.slice(1).map((span) => span.timeSignature.numerator)).toEqual([2, 3, 2]);
  });

  it("小节线在 0.5、2.5、5.5、7.5 拍；3/4 标在从 2.5 起的行、2/4 标在从 5.5 起的行", () => {
    expect(canonicalDerivation.measureSpans.slice(1).map((span) => span.endTick / GRID_PER_BEAT)).toEqual([
      2.5, 5.5, 7.5
    ]);
    expect(canonicalDerivation.measureTimeSignatures.get(2)).toEqual({ numerator: 3, denominator: 4 });
    expect(canonicalDerivation.measureTimeSignatures.get(3)).toEqual({ numerator: 2, denominator: 4 });
  });
});

/* ---- SMF 构造（同 midiScore.pickup.test.ts 的既有构造器；只产字节不落盘） ---- */

function vlq(value: number): number[] {
  if (value < 0) throw new Error("negative vlq");
  const bytes = [value & 0x7f];
  let rest = value >> 7;
  while (rest > 0) {
    bytes.unshift((rest & 0x7f) | 0x80);
    rest >>= 7;
  }
  return bytes;
}

function buildSMF(tracks: Array<Array<{ tick: number; bytes: number[] }>>, division = 480): Uint8Array {
  const header: number[] = [
    0x4d, 0x54, 0x68, 0x64, // "MThd"
    0, 0, 0, 6,
    0, 1, // format 1
    0, tracks.length,
    (division >> 8) & 0xff, division & 0xff
  ];
  const parts: number[] = [...header];
  for (const events of tracks) {
    const body: number[] = [];
    let cursor = 0;
    for (const { tick, bytes } of [...events].sort((a, b) => a.tick - b.tick)) {
      body.push(...vlq(tick - cursor), ...bytes);
      cursor = tick;
    }
    body.push(...vlq(0), 0xff, 0x2f, 0); // end of track
    parts.push(
      0x4d, 0x54, 0x72, 0x6b, // "MTrk"
      (body.length >> 24) & 0xff, (body.length >> 16) & 0xff, (body.length >> 8) & 0xff, body.length & 0xff,
      ...body
    );
  }
  return new Uint8Array(parts);
}

const NOTE_ON = (pitch: number, velocity = 90): number[] => [0x90, pitch, velocity];
const NOTE_OFF = (pitch: number): number[] => [0x80, pitch, 0];
const TIMESIG = (numerator: number): number[] => [0xff, 0x58, 4, numerator, 2, 24, 8]; // denominator 4
const MARKER = (text: string): number[] => {
  const textBytes = [...text].map((char) => char.charCodeAt(0) & 0xff);
  return [0xff, 0x06, textBytes.length, ...textBytes];
};

function sameDataAsSMF(): Uint8Array {
  const events: Array<{ tick: number; bytes: number[] }> = [
    { tick: 0, bytes: MARKER("VIT_PICKUP_BEATS=0.5") },
    { tick: 0, bytes: TIMESIG(2) },
    { tick: 1200, bytes: TIMESIG(3) }, // 2.5 拍
    { tick: 2640, bytes: TIMESIG(2) } // 5.5 拍
  ];
  for (const note of CANONICAL_NOTES) {
    const onTick = Math.round(note.startBeats * 480);
    events.push({ tick: onTick, bytes: NOTE_ON(note.pitch) });
    events.push({ tick: onTick + 240, bytes: NOTE_OFF(note.pitch) });
  }
  return buildSMF([events]);
}

describe("弱起+拍号表三入口收敛（492 R2）— 三条入口同一结果", () => {
  it("A. parseMidiScore（marker + 0x58@0/1200/2640，PPQ 480）：模型与推导 = canonical", () => {
    const doc = parseMidiScore(sameDataAsSMF());
    expect(doc.model.pickupBeats).toBe(0.5);
    expect(doc.model.timeSignatures).toEqual(TABLE);
    expect(doc.model).toEqual(canonicalModel);
    expect(deriveNotation(doc.model)).toEqual(canonicalDerivation);
  });

  it("B. material_score 路径（pickup_beats + time_signatures → scoreModelFromNotes）：模型与推导 = canonical", async () => {
    const response = {
      status: "ok",
      title: "弱起换拍主题",
      kind: "midi_clip",
      path: "D:/materials/pickup-meter.mid",
      summary: { note_count: 14, duration_beats: 7, tempo_bpm: 96, division: 480 },
      notes: CANONICAL_NOTES.map((note) => ({
        pitch: note.pitch,
        start: note.startBeats,
        length: note.lengthBeats,
        velocity: 96
      })),
      time_signatures: TABLE.map((entry) => ({
        start_beat: entry.startBeat,
        numerator: entry.numerator,
        denominator: entry.denominator
      })),
      pickup_beats: PICKUP_BEATS
    };
    const payload = tutorMaterialScoreFromResponse("conv-492-r2", "弱起换拍主题", response);
    // 与 createTutorScoreLoader 同构的模型构造（loader 本体再验一遍）。
    const directModel = scoreModelFromNotes(
      payload.notes.map((note) => ({ pitch: note.pitch, startBeats: note.start, lengthBeats: note.length })),
      undefined,
      payload.timeSignatures,
      payload.pickupBeats
    );
    expect(directModel).toEqual(canonicalModel);
    expect(deriveNotation(directModel)).toEqual(canonicalDerivation);

    const stubService = { fetchTutorMaterialScore: async () => payload } as unknown as ProjectService;
    const loader = createTutorScoreLoader(stubService);
    const model = await loader("弱起换拍主题", { conversationID: "conv-492-r2", trackID: "trk-1", clipID: "clip-1" });
    expect(model).toEqual(canonicalModel);
    expect(deriveNotation(model!)).toEqual(canonicalDerivation);
  });
});
