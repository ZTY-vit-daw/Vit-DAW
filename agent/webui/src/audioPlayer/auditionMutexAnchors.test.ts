import { describe, expect, it } from "vitest";
import { activeAuditionSessionID, auditionFaceActive, type AuditionSession, type AuditionState } from "../audition";

// W06-PLAYER-AB-1（456）：audition.ts 互斥锚点 helper 单测（纯增量，不改既有
// 归约——audition.test.ts 回归面保持原样，六端点链路语义不受影响）。

function makeSession(id: string, status: string): AuditionSession {
  return {
    id,
    status,
    activeCandidateId: status === "playing" ? "candidate-a" : "",
    candidates: [],
    activeProjectRevision: "",
    projectRevision: "",
    stateRevision: 0,
    lastEventType: "",
    error: "",
    conversationID: "",
    turnID: "",
    experimentTurnID: "",
    roundID: "",
    judgmentRequested: false,
    judgmentRecorded: false,
    judgmentEvidence: null,
    blind: false,
    blindDisclosure: null,
    inspectedCandidateId: "",
    adoptedCandidateId: "",
    adoptionStatus: "",
    inspectionReceipt: null,
    adoptionReceipt: null,
    startedAt: Number.NaN
  };
}

function stateOf(sessions: AuditionSession[]): AuditionState {
  const map: Record<string, AuditionSession> = {};
  sessions.forEach((session) => {
    map[session.id] = session;
  });
  return { sessions: map, eventKeys: [] };
}

describe("activeAuditionSessionID（C1 方向 1 的会话提供缝）", () => {
  it("playing/ready/preparing 会话返回其 id（已出声或一触即响）", () => {
    expect(activeAuditionSessionID(stateOf([makeSession("s1", "playing")]))).toBe("s1");
    expect(activeAuditionSessionID(stateOf([makeSession("s2", "ready")]))).toBe("s2");
    expect(activeAuditionSessionID(stateOf([makeSession("s3", "preparing")]))).toBe("s3");
  });

  it("终态会话不拦（stopped/stale/failed）；空态返回空串", () => {
    expect(activeAuditionSessionID(stateOf([makeSession("s1", "stopped")]))).toBe("");
    expect(activeAuditionSessionID(stateOf([makeSession("s1", "stale")]))).toBe("");
    expect(activeAuditionSessionID(stateOf([makeSession("s1", "failed")]))).toBe("");
    expect(activeAuditionSessionID({ sessions: {}, eventKeys: [] })).toBe("");
  });

  it("多会话取首个应停会话（playing 优先于其插入序）", () => {
    expect(activeAuditionSessionID(stateOf([makeSession("a", "ready"), makeSession("b", "playing")]))).toBe("a");
  });
});

describe("auditionFaceActive（C1 应停会话状态集，卡片提供者锚点）", () => {
  it("playing/ready/preparing 为应停；终态与未知态不停", () => {
    expect(auditionFaceActive(makeSession("s", "playing"))).toBe(true);
    expect(auditionFaceActive(makeSession("s", "ready"))).toBe(true);
    expect(auditionFaceActive(makeSession("s", "preparing"))).toBe(true);
    expect(auditionFaceActive(makeSession("s", "stopped"))).toBe(false);
    expect(auditionFaceActive(makeSession("s", "stale"))).toBe(false);
    expect(auditionFaceActive(makeSession("s", "failed"))).toBe(false);
  });
});
