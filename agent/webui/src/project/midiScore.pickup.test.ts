/*
 * 492 SCORE-PICKUP-WEB-1：parseMidiScore 弱起 marker 解析测试（新增文件，不改既有测试）。
 * 约定（与 491 MATERIAL-PICKUP-GO-1 一字不差）：tick 0 的 marker meta（类型 0x06），
 * 文本恰为 `VIT_PICKUP_BEATS=<n>`；没有 marker = 无弱起（0）；文本格式不对 / 不在
 * tick 0 / 重复 → fail-closed 写明位置与原文。非该前缀的 marker 文本照常忽略。
 */

import { describe, expect, it } from "vitest";

import { parseMidiScore, scoreModelFromNotes } from "./midiScore";

/* ---- 最小 SMF 构造（同 midiScore.test.ts 的既有构造器；只产字节不落盘） ---- */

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

type TrackEvent = { delta: number; bytes: number[] };

function buildSMF(options: { format?: number; division?: number; tracks: TrackEvent[][] }): Uint8Array {
  const format = options.format ?? 0;
  const division = options.division ?? 480;
  const header: number[] = [
    0x4d, 0x54, 0x68, 0x64, // "MThd"
    0, 0, 0, 6,
    (format >> 8) & 0xff, format & 0xff,
    0, options.tracks.length,
    (division >> 8) & 0xff, division & 0xff
  ];
  const parts: number[] = [...header];
  for (const events of options.tracks) {
    const body: number[] = [];
    for (const event of events) {
      body.push(...vlq(event.delta), ...event.bytes);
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
const MARKER = (text: string): number[] => {
  const textBytes = [...text].map((char) => char.charCodeAt(0) & 0xff);
  return [0xff, 0x06, textBytes.length, ...textBytes];
};
const pickup = (n: string): TrackEvent => ({ delta: 0, bytes: MARKER(`VIT_PICKUP_BEATS=${n}`) });
const oneNoteTrack = (extra: TrackEvent[] = []): TrackEvent[] => [
  ...extra,
  { delta: 0, bytes: NOTE_ON(60) },
  { delta: 480, bytes: NOTE_OFF(60) }
];

describe("parseMidiScore 弱起 marker — 正例", () => {
  it("VIT_PICKUP_BEATS=0.5（tick 0）→ model.pickupBeats = 0.5", () => {
    const doc = parseMidiScore(buildSMF({ tracks: [oneNoteTrack([pickup("0.5")])] }));
    expect(doc.model.pickupBeats).toBe(0.5);
    expect(doc.model.notes).toHaveLength(1);
  });

  it("整数值 VIT_PICKUP_BEATS=1 → 1", () => {
    const doc = parseMidiScore(buildSMF({ tracks: [oneNoteTrack([pickup("1")])] }));
    expect(doc.model.pickupBeats).toBe(1);
  });

  it("无 marker → 无弱起：模型不落 pickupBeats 字段，与改动前构造逐一致", () => {
    const bytes = buildSMF({ tracks: [oneNoteTrack()] });
    const doc = parseMidiScore(bytes);
    expect(doc.model.pickupBeats).toBeUndefined();
    // 与直接调用 scoreModelFromNotes（无第四参）的旧式构造零差异。
    const direct = scoreModelFromNotes([{ pitch: 60, startBeats: 0, lengthBeats: 1 }], { numerator: 4, denominator: 4 }, [
      { startBeat: 0, numerator: 4, denominator: 4 }
    ]);
    expect(doc.model).toEqual(direct);
  });

  it("非 VIT_PICKUP_BEATS 文本的 marker 照常忽略（曲名等）", () => {
    const doc = parseMidiScore(buildSMF({ tracks: [oneNoteTrack([{ delta: 0, bytes: MARKER("Theme A") }])] }));
    expect(doc.model.pickupBeats).toBeUndefined();
  });
});

describe("parseMidiScore 弱起 marker — 反例 fail-closed", () => {
  it("文本格式不对（非数字）：抛错写明原文", () => {
    const bytes = buildSMF({ tracks: [oneNoteTrack([pickup("abc")])] });
    expect(() => parseMidiScore(bytes)).toThrow(/弱起 marker 文本格式不对.*VIT_PICKUP_BEATS=abc/s);
  });

  it("文本格式不对（空值 / 负数 / 尾随字符）：抛错", () => {
    for (const bad of ["", "-1", "1.5x", ".5", "1e0", "Infinity"]) {
      const bytes = buildSMF({ tracks: [oneNoteTrack([pickup(bad)])] });
      expect(() => parseMidiScore(bytes), `VIT_PICKUP_BEATS=${bad}`).toThrow(/弱起 marker 文本格式不对/);
    }
  });

  it("marker 不在 tick 0：抛错写明 tick", () => {
    const bytes = buildSMF({
      tracks: [
        [
          { delta: 0, bytes: NOTE_ON(60) },
          { delta: 240, bytes: MARKER("VIT_PICKUP_BEATS=0.5") },
          { delta: 240, bytes: NOTE_OFF(60) }
        ]
      ]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/弱起 marker 不在 tick 0.*tick 240/s);
  });

  it("重复的弱起 marker：抛错写明个数与 tick", () => {
    const bytes = buildSMF({ tracks: [oneNoteTrack([pickup("0.5"), pickup("1")])] });
    expect(() => parseMidiScore(bytes)).toThrow(/弱起 marker 重复.*2 个.*tick 0、0/s);
  });

  it("网格外弱起（0.3 拍）：模型校验 fail-closed 不取整", () => {
    const bytes = buildSMF({ tracks: [oneNoteTrack([pickup("0.3")])] });
    expect(() => parseMidiScore(bytes)).toThrow(/not on 16th grid/);
  });
});
