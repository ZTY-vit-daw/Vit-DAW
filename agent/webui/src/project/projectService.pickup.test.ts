// 492 SCORE-PICKUP-WEB-1：material_score `pickup_beats` 线格式透传测试
// （新增文件，不改既有测试）。卡面目标 1/5：响应可选 pickup_beats（JSON number，
// 有限且不小于 0）；不带 → 0，与现状完全一致（旧版 agent 的缺省语义）；带了但
// 不是有限非负数 → fail-closed 报错写明原因；createTutorScoreLoader 传给模型构造。

import { describe, expect, it } from "vitest";

import {
  createTutorScoreLoader,
  parseWirePickupBeats,
  tutorMaterialScoreFromResponse,
  type TutorMaterialScorePayloadMeters
} from "./projectService";
import type { ProjectService } from "./projectData";

const CONV = "conv-492";

function okResponse(extra: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    status: "ok",
    title: "弱起主题",
    kind: "midi_clip",
    path: "D:/materials/pickup-theme.mid",
    summary: { note_count: 2, duration_beats: 2, tempo_bpm: 96, division: 480 },
    notes: [
      { pitch: 60, start: 0, length: 0.5, velocity: 96 },
      { pitch: 62, start: 0.5, length: 1, velocity: 96 }
    ],
    ...extra
  };
}

describe("tutorMaterialScoreFromResponse — pickup_beats 透传（492）", () => {
  it("带 pickup_beats: 0.5 → 载荷 pickupBeats = 0.5", () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "弱起主题", okResponse({ pickup_beats: 0.5 }));
    expect(payload.pickupBeats).toBe(0.5);
  });

  it("不带字段 → 载荷 pickupBeats = 0（旧版 agent 缺省语义，现状零变化）", () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "弱起主题", okResponse());
    expect(payload.pickupBeats).toBe(0);
  });

  it("显式 pickup_beats: 0 → 0（与缺省同义）", () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "弱起主题", okResponse({ pickup_beats: 0 }));
    expect(payload.pickupBeats).toBe(0);
  });
});

describe("parseWirePickupBeats — 不合法 fail-closed（写明原因）", () => {
  it("undefined → 0", () => {
    expect(parseWirePickupBeats(undefined)).toBe(0);
  });

  it("负数：抛错", () => {
    expect(() => parseWirePickupBeats(-0.5)).toThrow(/pickup_beats 不合法/);
    expect(() => parseWirePickupBeats(-1)).toThrow(/有限非负数/);
  });

  it("非 number（字符串 / null / 布尔）：抛错", () => {
    expect(() => parseWirePickupBeats("0.5")).toThrow(/pickup_beats 不合法/);
    expect(() => parseWirePickupBeats(null)).toThrow(/pickup_beats 不合法/);
    expect(() => parseWirePickupBeats(true)).toThrow(/pickup_beats 不合法/);
  });
});

/* ---- createTutorScoreLoader：弱起透传缝 + 降级 ---- */

function stubService(payload: unknown): ProjectService {
  return {
    fetchTutorMaterialScore: async () => payload
  } as unknown as ProjectService;
}

describe("createTutorScoreLoader — pickup_beats 透传（492）", () => {
  it("带 pickup_beats: 0.5 + 单项 3/4 表：模型带 pickupBeats=0.5，timeSignature=3/4", async () => {
    const payload = tutorMaterialScoreFromResponse(
      CONV,
      "弱起主题",
      okResponse({
        pickup_beats: 0.5,
        time_signatures: [{ start_beat: 0, numerator: 3, denominator: 4 }]
      })
    );
    const loader = createTutorScoreLoader(stubService(payload));
    const model = await loader("弱起主题", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model).not.toBeNull();
    expect(model?.pickupBeats).toBe(0.5);
    expect(model?.timeSignature).toEqual({ numerator: 3, denominator: 4 });
    expect(model?.notes).toHaveLength(2);
  });

  it("不带字段：模型无 pickupBeats 字段且推导与改动前一致（无弱起行）", async () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "弱起主题", okResponse());
    const loader = createTutorScoreLoader(stubService(payload));
    const model = await loader("弱起主题", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model?.pickupBeats).toBeUndefined();
    expect(model).toEqual(
      await loader("弱起主题", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" })
    );
    // 无弱起：3/4 内容 2 拍 → 1 个完整小节行、无弱起行。
    const { deriveNotation } = await import("../scoreworkbench/derive");
    const rd = deriveNotation(model!);
    expect(rd.pickup).toBeUndefined();
    expect(rd.measures).toBe(1);
  });

  it("pickup_beats 不合法：loader fail-closed 降级 null（不伪造谱面）", async () => {
    // 生产链：映射发生在 service.fetchTutorMaterialScore 内部（getTutorMaterialScoreResponse
    // → tutorMaterialScoreFromResponse），loader 在外层 catch → null。stub 同构。
    const rawResponse = okResponse({ pickup_beats: "0.5" });
    const throwingService = {
      fetchTutorMaterialScore: async () => tutorMaterialScoreFromResponse(CONV, "弱起主题", rawResponse)
    } as unknown as ProjectService;
    const loader = createTutorScoreLoader(throwingService);
    const model = await loader("弱起主题", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model).toBeNull();
  });

  it("网格外弱起（0.3）：线格式合法、模型校验 fail-closed → loader null", async () => {
    const payload = tutorMaterialScoreFromResponse(CONV, "弱起主题", okResponse({ pickup_beats: 0.3 }));
    expect(payload.pickupBeats).toBe(0.3);
    const loader = createTutorScoreLoader(stubService(payload));
    const model = await loader("弱起主题", { conversationID: CONV, trackID: "trk-1", clipID: "clip-1" });
    expect(model).toBeNull();
  });
});
