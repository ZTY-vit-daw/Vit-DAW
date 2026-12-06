// SCORE-DRAFT-UI-1 (451)：draft.ts 桥单测（零栈；invoke 注入缝）。
// 断言面：四命令的 /agent/invoke 载荷形状与 confirmed 语义（save/delete=RiskConfirm
// 必须 confirmed:true，list/load 不得带确认）；450 回执解析（含 missing/
// integrity_mismatch/unknown_fields 三态披露）；save 入参校验 fail-closed（容器长度
// 显式、tempo 正值、拍号分母 4、草稿名非空）；载入网格守卫与力度披露；本地桥
// fail-honest。
import { describe, expect, it, vi } from "vitest";

import {
  DRAFT_DEFAULT_VELOCITY,
  DRAFT_INVOKE_SOURCE,
  createAgentDraftBridge,
  createNoDraftBridge,
  draftLoadNotes,
  draftSaveNotes,
  type ScoreDraftRow
} from "./draft";
import type { AgentInvokeResponse, JsonRecord } from "../types";
import type { KernelNote } from "./model";

type InvokeCall = { tool?: string; args?: JsonRecord; confirmed?: boolean; source?: string };

function makeInvoke(reply: (call: InvokeCall) => AgentInvokeResponse) {
  const calls: InvokeCall[] = [];
  const invoke = vi.fn(async (call: InvokeCall) => {
    calls.push(call);
    return reply(call);
  });
  return { invoke, calls };
}

const okReply = (result: JsonRecord): AgentInvokeResponse => ({ status: "ok", result });

const recordRow: JsonRecord = {
  asset_id: "draft_0123456789abcdef",
  relative_path: "items/draft_0123456789abcdef.mid",
  display_name: "八小节主题",
  content_sha256: "abc",
  size_bytes: 220,
  time_signature: { numerator: 2, denominator: 4 },
  tempo_bpm: 96,
  container_length_beats: 8,
  note_count: 3,
  created_at: "2026-11-21T01:00:00Z",
  updated_at: "2026-11-21T02:00:00Z",
  source_note: "score_workbench_ui",
  unknown_fields: false,
  integrity: "",
  promotion_blocked: false
};

const usageRow: JsonRecord = { draft_count: 1, total_bytes: 220, count_over: false, bytes_over: false };

const bufferNotes: KernelNote[] = [
  { id: "kernel-1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
  { id: "local-1", pitch: 67, startBeats: 1, lengthBeats: 0.5 }
];

describe("draft bridge save (451)", () => {
  it("sends the workbench buffer as explicit save args with confirmed:true (RiskConfirm)", async () => {
    const { invoke, calls } = makeInvoke(() =>
      okReply({ status: "ok", draft: { ...recordRow, note_count: 2 }, usage: usageRow })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.save({
      displayName: " 八小节主题 ",
      timeSignature: { numerator: 2, denominator: 4 },
      tempoBPM: 96,
      containerLengthBeats: 8,
      notes: bufferNotes
    });
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.value.assetID).toBe("draft_0123456789abcdef");
      expect(result.value.noteCount).toBe(2);
    }
    expect(calls).toHaveLength(1);
    const call = calls[0];
    expect(call.tool).toBe("save_score_draft");
    expect(call.confirmed).toBe(true);
    expect(call.source).toBe(DRAFT_INVOKE_SOURCE);
    expect(call.args?.display_name).toBe("八小节主题");
    expect(call.args?.time_signature).toEqual({ numerator: 2, denominator: 4 });
    expect(call.args?.tempo_bpm).toBe(96);
    // 容器长度显式入参原样透传（绝不从音符推导，契约 §3.4）。
    expect(call.args?.container_length_beats).toBe(8);
    expect(call.args?.notes).toEqual([
      { pitch: 72, start_beats: 0, length_beats: 0.75 },
      { pitch: 67, start_beats: 1, length_beats: 0.5 }
    ]);
    expect(call.args?.asset_id).toBeUndefined();
    expect(call.args?.source_note).toBe("score_workbench_ui");
  });

  it("passes asset_id for edit-in-place saves (identity kept, §3.1)", async () => {
    const { invoke, calls } = makeInvoke(() => okReply({ status: "ok", draft: recordRow, usage: usageRow }));
    const bridge = createAgentDraftBridge({ invoke });
    await bridge.save({
      displayName: "主题",
      timeSignature: { numerator: 2, denominator: 4 },
      tempoBPM: 96,
      containerLengthBeats: 12,
      notes: [],
      assetID: "draft_0123456789abcdef"
    });
    expect(calls[0].args?.asset_id).toBe("draft_0123456789abcdef");
    // 0 音符 + 显式容器=合法休止草稿（§3.5），照常提交。
    expect(calls[0].args?.notes).toEqual([]);
  });

  it("rejects invalid specs fail-closed before any invoke", async () => {
    const { invoke, calls } = makeInvoke(() => okReply({}));
    const bridge = createAgentDraftBridge({ invoke });
    const base = {
      timeSignature: { numerator: 2, denominator: 4 },
      tempoBPM: 96,
      containerLengthBeats: 8,
      notes: bufferNotes
    };
    expect((await bridge.save({ ...base, displayName: "  " })).ok).toBe(false);
    expect((await bridge.save({ ...base, displayName: "x", tempoBPM: 0 })).ok).toBe(false);
    expect((await bridge.save({ ...base, displayName: "x", tempoBPM: -5 })).ok).toBe(false);
    expect((await bridge.save({ ...base, displayName: "x", containerLengthBeats: -1 })).ok).toBe(false);
    expect(
      (await bridge.save({ ...base, displayName: "x", timeSignature: { numerator: 3, denominator: 8 } })).ok
    ).toBe(false);
    expect(calls).toHaveLength(0); // 一个请求都没发出去
  });

  it("maps agent errors to {ok:false} without throwing", async () => {
    const { invoke } = makeInvoke(() => ({ status: "error", error: "score draft commands require an active project" }));
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.save({
      displayName: "x",
      timeSignature: { numerator: 2, denominator: 4 },
      tempoBPM: 96,
      containerLengthBeats: 8,
      notes: []
    });
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("require an active project");
    }
  });
});

describe("draft bridge list (451)", () => {
  it("parses tri-state rows and discloses missing/integrity/unknown without dropping them", async () => {
    const { invoke, calls } = makeInvoke(() =>
      okReply({
        status: "ok",
        count: 3,
        usage: { draft_count: 3, total_bytes: 999, count_over: false, bytes_over: true, detail: "bytes over" },
        drafts: [
          recordRow,
          { ...recordRow, asset_id: "draft_missing00000001", display_name: "丢失载荷", state: "missing" },
          {
            ...recordRow,
            asset_id: "draft_mismatch0000002",
            display_name: "哈希不符",
            state: "integrity_mismatch",
            integrity: "mismatch",
            unknown_fields: true,
            divergences: ["note_count manifest=3 payload=2"],
            promotion_blocked: true
          }
        ]
      })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.list();
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.value.drafts).toHaveLength(3);
    expect(calls[0].tool).toBe("list_score_drafts");
    expect(calls[0].confirmed).toBe(false); // 只读命令不带确认
    const [present, missing, mismatched] = result.value.drafts as ScoreDraftRow[];
    expect(present.state).toBe("present");
    expect(present.isRest).toBe(false);
    expect(missing.state).toBe("missing");
    expect(mismatched.state).toBe("integrity_mismatch");
    expect(mismatched.unknownFields).toBe(true);
    expect(mismatched.promotionBlocked).toBe(true);
    expect(mismatched.divergences).toEqual(["note_count manifest=3 payload=2"]);
    expect(result.value.usage.bytesOver).toBe(true);
    expect(result.value.usage.totalBytes).toBe(999);
  });

  it("marks zero-note rows as rest drafts", async () => {
    const { invoke } = makeInvoke(() =>
      okReply({
        status: "ok",
        drafts: [{ ...recordRow, asset_id: "draft_rest00000000001", note_count: 0, container_length_beats: 4 }],
        usage: usageRow
      })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.list();
    if (!result.ok) throw new Error("list should pass");
    expect(result.value.drafts[0].isRest).toBe(true);
  });

  it("fails closed on a row without asset_id (protocol violation is not swallowed)", async () => {
    const { invoke } = makeInvoke(() =>
      okReply({ status: "ok", drafts: [{ ...recordRow, asset_id: "" }], usage: usageRow })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.list();
    expect(result.ok).toBe(false);
  });
});

describe("draft bridge load (451)", () => {
  const loadReply = (): AgentInvokeResponse =>
    okReply({
      status: "ok",
      draft: recordRow,
      payload: {
        format: "smf",
        division: 480,
        size_bytes: 220,
        tempo_bpm: 96,
        tempo_count: 1,
        time_signature: { numerator: 2, denominator: 4 },
        signature_count: 1,
        notes: [
          { pitch: 72, velocity: 100, start_beats: 0, length_beats: 0.75 },
          { pitch: 67, velocity: 80, start_beats: 1, length_beats: 0.5 }
        ]
      }
    });

  it("returns workbench-shaped notes with stable local ids and velocity disclosure", async () => {
    const { invoke, calls } = makeInvoke(loadReply);
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.load("draft_0123456789abcdef");
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(calls[0].tool).toBe("load_score_draft");
    expect(calls[0].confirmed).toBe(false);
    expect(result.value.notes).toHaveLength(2);
    expect(result.value.notes[0]).toEqual({ id: "draft-draft_0123456789abcdef-1", pitch: 72, startBeats: 0, lengthBeats: 0.75 });
    expect(result.value.nonDefaultVelocityCount).toBe(1); // velocity 80 ≠ 100 → 披露
    expect(result.value.division).toBe(480);
    expect(result.value.record.displayName).toBe("八小节主题");
  });

  it("rejects off-grid payload notes fail-honest (no silent snapping)", async () => {
    const { invoke } = makeInvoke(() =>
      okReply({
        status: "ok",
        draft: recordRow,
        payload: {
          format: "smf",
          division: 480,
          notes: [{ pitch: 60, velocity: 100, start_beats: 0.1, length_beats: 0.5 }]
        }
      })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.load("draft_0123456789abcdef");
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("不在 16 分网格");
    }
  });

  it("rejects an empty asset_id without invoking", async () => {
    const { invoke, calls } = makeInvoke(loadReply);
    const bridge = createAgentDraftBridge({ invoke });
    expect((await bridge.load("  ")).ok).toBe(false);
    expect(calls).toHaveLength(0);
  });
});

describe("draft bridge delete (451)", () => {
  it("deletes with confirmed:true and reports the remaining count", async () => {
    const { invoke, calls } = makeInvoke(() =>
      okReply({ status: "ok", deleted: "draft_0123456789abcdef", remaining_draft_count: 2, usage: usageRow })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.remove("draft_0123456789abcdef");
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.value.deletedAssetID).toBe("draft_0123456789abcdef");
      expect(result.value.remainingDraftCount).toBe(2);
    }
    expect(calls[0].tool).toBe("delete_score_draft");
    expect(calls[0].confirmed).toBe(true); // 删除=显式 RiskConfirm
  });
});

describe("draft bridge promote (452)", () => {
  const promoteReply = (): AgentInvokeResponse =>
    okReply({
      status: "ok",
      promoted: true,
      asset_id: "draft_0123456789abcdef",
      draft_still_present: true,
      clip_id: "clip_452",
      new_clip_id: "clip_452",
      track_id: "1007",
      track_name: "旋律轨",
      start_beats: 0,
      container_length_beats: 8,
      note_count: 2,
      rest_promote: false
    });

  it("sends explicit promote args with confirmed:true (T9: the only track-writing path)", async () => {
    const { invoke, calls } = makeInvoke(promoteReply);
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.promote({ assetID: "draft_0123456789abcdef", targetTrack: " 旋律轨 " });
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.value.promoted).toBe(true);
      expect(result.value.clipID).toBe("clip_452");
      expect(result.value.trackID).toBe("1007");
      expect(result.value.trackName).toBe("旋律轨");
      expect(result.value.draftStillPresent).toBe(true); // T3 复制语义披露
      expect(result.value.startBeats).toBe(0);
      expect(result.value.restPromote).toBe(false);
    }
    expect(calls).toHaveLength(1);
    const call = calls[0];
    expect(call.tool).toBe("promote_score_draft");
    expect(call.confirmed).toBe(true); // RiskConfirm：确认链单次提交
    expect(call.source).toBe(DRAFT_INVOKE_SOURCE);
    expect(call.args?.asset_id).toBe("draft_0123456789abcdef");
    expect(call.args?.target_track).toBe("旋律轨");
    expect(call.args?.start_beats).toBe(0);
    expect(call.args?.clip_name).toBeUndefined();
  });

  it("passes start_beats through verbatim and never invents clip_name (kernel face has no rename)", async () => {
    const { invoke, calls } = makeInvoke(promoteReply);
    const bridge = createAgentDraftBridge({ invoke });
    await bridge.promote({ assetID: "draft_0123456789abcdef", targetTrack: "1007", startBeats: 4 });
    expect(calls[0].args?.target_track).toBe("1007");
    expect(calls[0].args?.start_beats).toBe(4);
    expect(calls[0].args?.clip_name).toBeUndefined();
  });

  it("refuses an empty target track before invoking (no default track, T9)", async () => {
    const { invoke, calls } = makeInvoke(promoteReply);
    const bridge = createAgentDraftBridge({ invoke });
    expect((await bridge.promote({ assetID: "draft_0123456789abcdef", targetTrack: "  " })).ok).toBe(false);
    expect((await bridge.promote({ assetID: "draft_0123456789abcdef", targetTrack: "旋律轨", startBeats: -1 })).ok).toBe(false);
    expect((await bridge.promote({ assetID: "  ", targetTrack: "旋律轨" })).ok).toBe(false);
    expect(calls).toHaveLength(0); // 一个请求都没发出去
  });

  it("fails closed on a receipt without promoted=true/clip_id (read-back failure is not faked)", async () => {
    const { invoke } = makeInvoke(() =>
      okReply({ status: "error", error: "promote_score_draft: read_back_notes failed", promoted: false })
    );
    const bridge = createAgentDraftBridge({ invoke });
    const result = await bridge.promote({ assetID: "draft_0123456789abcdef", targetTrack: "旋律轨" });
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("未确认转正成功");
    }
  });

  it("no-draft bridge promote fails honest", async () => {
    const bridge = createNoDraftBridge();
    expect((await bridge.promote({ assetID: "draft_x", targetTrack: "旋律轨" })).ok).toBe(false);
  });
});

describe("draft note conversion (451)", () => {
  it("round-trips buffer notes through the 450 arg shape without ids/velocity", () => {
    const rows = draftSaveNotes(bufferNotes);
    expect(rows).toEqual([
      { pitch: 72, start_beats: 0, length_beats: 0.75 },
      { pitch: 67, start_beats: 1, length_beats: 0.5 }
    ]);
    const back = draftLoadNotes("draft_x", rows);
    expect(back.notes.map((note) => [note.pitch, note.startBeats, note.lengthBeats])).toEqual([
      [72, 0, 0.75],
      [67, 1, 0.5]
    ]);
    expect(back.nonDefaultVelocityCount).toBe(0);
  });

  it("counts non-default velocities for the load disclosure (default = 100)", () => {
    const back = draftLoadNotes("draft_x", [
      { pitch: 60, velocity: 100, start_beats: 0, length_beats: 0.25 },
      { pitch: 62, velocity: 40, start_beats: 0.25, length_beats: 0.25 },
      { pitch: 64, start_beats: 0.5, length_beats: 0.25 } // 缺 velocity → 不计入
    ]);
    expect(back.nonDefaultVelocityCount).toBe(1);
    expect(DRAFT_DEFAULT_VELOCITY).toBe(100);
  });
});

describe("no-draft bridge (451)", () => {
  it("fails honest on every command without invoking anything", async () => {
    const bridge = createNoDraftBridge();
    expect(bridge.kind).toBe("none");
    expect((await bridge.list()).ok).toBe(false);
    expect((await bridge.save({ displayName: "x", timeSignature: { numerator: 2, denominator: 4 }, tempoBPM: 96, containerLengthBeats: 8, notes: [] })).ok).toBe(false);
    expect((await bridge.load("draft_x")).ok).toBe(false);
    expect((await bridge.remove("draft_x")).ok).toBe(false);
  });
});
