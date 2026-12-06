/*
 * 486 SCORE-METER-MAP-1：parseMidiScore 拍号表解析测试（新增文件，不改既有测试）。
 *
 * 卡面锚点：三段拍号夹具（format 0、PPQ 480、2/4@tick0、3/4@960、2/4@2400，
 * 15 音 9 拍）→ 表三项 {0,2,4}/{2,3,4}/{5,2,4}（单位=拍，startBeat = tick ÷ ppq）；
 * 跨轨冲突 / 同刻异值 / 分母非 4 / 网格外位置 fail-closed；无 0x58 → 单项 4/4。
 * 夹具只读消费（不修改）：coord/lesson-designs/music-creation-unit2/assets/midi/
 * pitch-repeat_annotated-phrase_F_96bpm_v2.mid（领取时独立脚本逐字节亲证，
 * 见 coord/runs/SCORE-METER-MAP-1/extract_fixture_notes.mjs）。
 */

import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

import { parseMidiScore } from "./midiScore";

const FIXTURE_REL = "../../coord/lesson-designs/music-creation-unit2/assets/midi/pitch-repeat_annotated-phrase_F_96bpm_v2.mid";

function fixtureBytes(): Uint8Array {
  // 只读消费（同 midiScore.test.ts 的 latin1 无损读法；不写入夹具）。
  const text = readFileSync(join(process.cwd(), FIXTURE_REL), "latin1");
  const bytes = new Uint8Array(text.length);
  for (let i = 0; i < text.length; i++) bytes[i] = text.charCodeAt(i) & 0xff;
  return bytes;
}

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

const NOTE_ON = (pitch: number, velocity = 90, channel = 0): number[] => [0x90 | channel, pitch, velocity];
const NOTE_OFF = (pitch: number, channel = 0): number[] => [0x80 | channel, pitch, 0];
const TIMESIG = (numerator: number, dd: number): number[] => [0xff, 0x58, 4, numerator, dd, 24, 8];

/* ---- 三段拍号夹具（验收锚点） ---- */

describe("parseMidiScore 拍号表 — pitch-repeat_annotated-phrase_F_96bpm_v2.mid 夹具", () => {
  const doc = parseMidiScore(fixtureBytes());

  it("拍号表三项：{0,2,4}、{2,3,4}、{5,2,4}（tick ÷ 480 → 拍）", () => {
    expect(doc.model.timeSignatures).toEqual([
      { startBeat: 0, numerator: 2, denominator: 4 },
      { startBeat: 2, numerator: 3, denominator: 4 },
      { startBeat: 5, numerator: 2, denominator: 4 }
    ]);
  });

  it("模型拍号=表首项（2/4）；15 音、9 拍、摘要 2/4 96BPM", () => {
    expect(doc.model.timeSignature).toEqual({ numerator: 2, denominator: 4 });
    expect(doc.model.notes.length).toBe(15);
    expect(doc.summary.noteCount).toBe(15);
    expect(doc.summary.durationBeats).toBe(9);
    expect(doc.summary.timeSignatureLabel).toBe("2/4");
    expect(doc.summary.tempoBPM).toBeCloseTo(96, 6);
  });
});

/* ---- 跨轨冲突（fail-closed 保持） ---- */

describe("parseMidiScore 拍号表 — 跨轨冲突 fail-closed", () => {
  it("同一 tick 两个不同值（跨轨）：抛错写明 tick 与两边值", () => {
    const bytes = buildSMF({
      format: 1,
      tracks: [
        [{ delta: 0, bytes: TIMESIG(4, 2) }, { delta: 480, bytes: TIMESIG(3, 2) }],
        [{ delta: 0, bytes: TIMESIG(4, 2) }, { delta: 480, bytes: TIMESIG(2, 2) }]
      ]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/跨轨拍号冲突.*tick 480.*4\/3|3\/4.*2\/4/s);
  });

  it("两轨拍号序列不一致（项数不同）：抛错", () => {
    const bytes = buildSMF({
      format: 1,
      tracks: [
        [{ delta: 0, bytes: TIMESIG(4, 2) }, { delta: 480, bytes: TIMESIG(3, 2) }],
        [{ delta: 0, bytes: TIMESIG(4, 2) }]
      ]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/跨轨拍号序列不一致/);
  });

  it("同轨同刻两个不同值：抛错写明 tick 与两边值", () => {
    const bytes = buildSMF({
      tracks: [[{ delta: 0, bytes: TIMESIG(4, 2) }, { delta: 0, bytes: TIMESIG(3, 2) }]]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/同一位置拍号冲突.*tick 0/s);
  });
});

/* ---- 合并与缺省 ---- */

describe("parseMidiScore 拍号表 — 合并与缺省语义", () => {
  it("同 tick 重复相同值：合并为一项", () => {
    const bytes = buildSMF({
      tracks: [
        [{ delta: 0, bytes: TIMESIG(4, 2) }, { delta: 0, bytes: TIMESIG(4, 2) }, { delta: 480, bytes: NOTE_ON(60) }, { delta: 480, bytes: NOTE_OFF(60) }]
      ]
    });
    const doc = parseMidiScore(bytes);
    expect(doc.model.timeSignatures).toEqual([{ startBeat: 0, numerator: 4, denominator: 4 }]);
  });

  it("无 0x58：单项 4/4（既有缺省惯例）", () => {
    const bytes = buildSMF({
      tracks: [[{ delta: 0, bytes: NOTE_ON(72) }, { delta: 480, bytes: NOTE_OFF(72) }]]
    });
    const doc = parseMidiScore(bytes);
    expect(doc.model.timeSignatures).toEqual([{ startBeat: 0, numerator: 4, denominator: 4 }]);
    expect(doc.model.timeSignature).toEqual({ numerator: 4, denominator: 4 });
    expect(doc.summary.timeSignatureLabel).toBe("4/4");
  });
});

/* ---- 分母与网格边界（fail-closed 写明位置） ---- */

describe("parseMidiScore 拍号表 — 分母/网格 fail-closed", () => {
  it("分母 8：整个解析抛错并写明位置（denominator=8）", () => {
    const bytes = buildSMF({
      tracks: [[{ delta: 960, bytes: TIMESIG(3, 3) }, { delta: 0, bytes: NOTE_ON(60) }, { delta: 480, bytes: NOTE_OFF(60) }]]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/tick 960[\s\S]*denominator=8/);
  });

  it("拍号位置不在 16 分网格（tick 60 @480 = 0.125 拍）：抛错不取整", () => {
    const bytes = buildSMF({
      tracks: [[{ delta: 60, bytes: TIMESIG(2, 2) }, { delta: 420, bytes: NOTE_ON(60) }, { delta: 480, bytes: NOTE_OFF(60) }]]
    });
    expect(() => parseMidiScore(bytes)).toThrow(/不在 16 分网格.*tick 60/s);
  });
});
