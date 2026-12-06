// 486 SCORE-METER-MAP-1：material_score 回读透传测试（新增文件，不改既有测试）。
// 卡面目标 2b：响应带 time_signatures → 透传给 scoreModelFromNotes（拍域表）；
// 不带 → 单拍号 4/4 与现状完全一致；字段格式不合法 → fail-closed 写明原因。

import { describe, expect, it } from "vitest";

import {
  createTutorScoreLoader,
  parseWireTimeSignatures,
  tutorMaterialScoreFromResponse,
  type TutorMaterialScorePayloadMeters
} from "./projectService";
import type { ProjectService } from "./projectData";

const CONV = "conv-486";

function okResponse(extra: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    status: "ok",
    title: "主题片段",
    kind: "midi_clip",
    path: "D:/materials/theme.mid",
    summary: { note_count: 1, duration_beats: 1, tempo_bpm: 96, division: 480 },
    notes: [{ pitch: 60, start: 0, length: 1, velocity: 96 }],
    ...extra
  };
}

describe("tutorMaterialScoreFromResponse — time_signatures 透传（486）", () => {
  it("带三段拍号表：载荷 timeSignatures 三项（拍域）", () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "主题片段", okResponse({
      time_signatures: [
        { start_beat: 0, numerator: 2, denominator: 4 },
        { start_beat: 2, numerator: 3, denominator: 4 },
        { start_beat: 5, numerator: 2, denominator: 4 }
      ]
    })) as TutorMaterialScorePayloadMeters;
    expect(payload.timeSignatures).toEqual([
      { startBeat: 0, numerator: 2, denominator: 4 },
      { startBeat: 2, numerator: 3, denominator: 4 },
      { startBeat: 5, numerator: 2, denominator: 4 }
    ]);
  });

  it("不带字段：载荷无 timeSignatures（旧版 agent 现状零变化）", () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "主题片段", okResponse()) as TutorMaterialScorePayloadMeters;
    expect(payload.timeSignatures).toBeUndefined();
  });

  it("undefined 字段（parseWireTimeSignatures 直测）：undefined 透出", () => {
    expect(parseWireTimeSignatures(undefined)).toBeUndefined();
  });
});

describe("parseWireTimeSignatures — 字段不合法 fail-closed（写明原因）", () => {
  const okEntry = { start_beat: 0, numerator: 2, denominator: 4 };

  it("非数组：抛错", () => {
    expect(() => parseWireTimeSignatures("2/4")).toThrow(/非数组/);
  });

  it("空数组：抛错", () => {
    expect(() => parseWireTimeSignatures([])).toThrow(/空数组/);
  });

  it("首项 start_beat 非 0：抛错", () => {
    expect(() => parseWireTimeSignatures([{ ...okEntry, start_beat: 1 }])).toThrow(/首项 start_beat 必须为 0/);
  });

  it("start_beat 非升序：抛错", () => {
    expect(() =>
      parseWireTimeSignatures([okEntry, { start_beat: 3, numerator: 3, denominator: 4 }, { start_beat: 2, numerator: 2, denominator: 4 }])
    ).toThrow(/严格升序/);
  });

  it("numerator/denominator 非正整数：抛错", () => {
    expect(() => parseWireTimeSignatures([{ ...okEntry, numerator: 0 }])).toThrow(/numerator 必须为正整数/);
    expect(() => parseWireTimeSignatures([{ ...okEntry, numerator: 2.5 }])).toThrow(/numerator 必须为正整数/);
    expect(() => parseWireTimeSignatures([{ ...okEntry, denominator: 0 }])).toThrow(/denominator 必须为正整数/);
    expect(() => parseWireTimeSignatures([{ ...okEntry, denominator: -4 }])).toThrow(/denominator 必须为正整数/);
  });

  it("start_beat 非有限非负数：抛错", () => {
    expect(() => parseWireTimeSignatures([{ ...okEntry, start_beat: -1 }])).toThrow(/start_beat 不合法/);
    expect(() => parseWireTimeSignatures([{ start_beat: "0", numerator: 2, denominator: 4 }])).toThrow(/start_beat 不合法/);
  });
});

/* ---- createTutorScoreLoader：透传缝 + 降级 ---- */

function stubService(payload: unknown): ProjectService {
  return {
    fetchTutorMaterialScore: async () => payload
  } as unknown as ProjectService;
}

describe("createTutorScoreLoader — 拍号表透传（486）", () => {
  it("响应带表：模型带 timeSignatures，timeSignature=表首项", async () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "主题片段", okResponse({
      notes: [
        { pitch: 72, start: 0, length: 0.5, velocity: 96 },
        { pitch: 67, start: 5, length: 0.5, velocity: 96 }
      ],
      time_signatures: [
        { start_beat: 0, numerator: 2, denominator: 4 },
        { start_beat: 2, numerator: 3, denominator: 4 }
      ]
    }));
    const loader = createTutorScoreLoader(stubService(payload));
    const model = await loader("主题片段", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model).not.toBeNull();
    expect(model?.timeSignature).toEqual({ numerator: 2, denominator: 4 });
    expect(model?.timeSignatures).toEqual([
      { startBeat: 0, numerator: 2, denominator: 4 },
      { startBeat: 2, numerator: 3, denominator: 4 }
    ]);
    expect(model?.notes).toHaveLength(2);
  });

  it("响应不带表：模型=4/4 无表字段（现状零变化）", async () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "主题片段", okResponse());
    const loader = createTutorScoreLoader(stubService(payload));
    const model = await loader("主题片段", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model?.timeSignature).toEqual({ numerator: 4, denominator: 4 });
    expect(model?.timeSignatures).toBeUndefined();
  });

  it("表格式不合法：loader fail-closed 降级 null（不伪造谱面）", async () => {
    // 生产链：映射发生在 service.fetchTutorMaterialScore 内部（getTutorMaterialScoreResponse
    // → tutorMaterialScoreFromResponse），loader 在外层 catch → null。stub 同构。
    const rawResponse = okResponse({
      time_signatures: [{ start_beat: 1, numerator: 2, denominator: 4 }] // 首项非 0
    });
    const throwingService = {
      fetchTutorMaterialScore: async () => tutorMaterialScoreFromResponse(CONV, "主题片段", rawResponse)
    } as unknown as ProjectService;
    const loader = createTutorScoreLoader(throwingService);
    const model = await loader("主题片段", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model).toBeNull();
  });
});
