// @vitest-environment jsdom
// SCORE-DRAFT-UI-1 (451)+SCORE-DRAFT-PROMOTE-1 (452)：谱面工作台草稿侧栏交互
// 测试（jsdom + React19 act；零新依赖）。
// 桥走真实 createAgentDraftBridge + mock /agent/invoke（一层面板→桥→解析集成）。
// 红线断言（T9）：侧栏全集只产生草稿四命令+promote_score_draft；转正=每行显式
// 入口，必须经确认对话框+显式目标轨后才单次 confirmed 提交；无确认时零写轨。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import { DRAFT_INVOKE_SOURCE, createAgentDraftBridge } from "./draft";
import { deserializeModel, serializeModel, type ScoreModel } from "./model";
import type { AgentInvokeResponse, JsonRecord } from "../types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));

const fixture: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
    { id: "k2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 }
  ]
};

const presentRow: JsonRecord = {
  asset_id: "draft_0123456789abcdef",
  relative_path: "items/draft_0123456789abcdef.mid",
  display_name: "八小节主题",
  content_sha256: "abc",
  size_bytes: 220,
  time_signature: { numerator: 3, denominator: 4 },
  tempo_bpm: 96,
  container_length_beats: 8,
  note_count: 2,
  created_at: "2026-11-21T01:00:00Z",
  updated_at: "2026-11-21T02:00:00Z",
  source_note: "score_workbench_ui",
  unknown_fields: false,
  integrity: "",
  promotion_blocked: false
};

const restRow: JsonRecord = {
  ...presentRow,
  asset_id: "draft_f00d000000000001",
  display_name: "四拍空拍",
  note_count: 0,
  container_length_beats: 4
};

const missingRow: JsonRecord = {
  ...presentRow,
  asset_id: "draft_dead00000000002",
  display_name: "丢失载荷",
  state: "missing"
};

// 452：被标记（R12 promotion_blocked）的行——转正入口必须拒绝。
const blockedRow: JsonRecord = {
  ...presentRow,
  asset_id: "draft_blocked00000004",
  display_name: "未知字段草稿",
  unknown_fields: true,
  promotion_blocked: true
};

const usage: JsonRecord = { draft_count: 3, total_bytes: 660, count_over: false, bytes_over: false };

type DraftCall = { tool?: string; args?: JsonRecord; confirmed?: boolean; source?: string };

// draftInvokeFixture：草稿四命令+promote 的 agent 回执夹具（含 save/delete/promote 簿记）。
function draftInvokeFixture() {
  const calls: DraftCall[] = [];
  const saves: DraftCall[] = [];
  const deletes: DraftCall[] = [];
  const promotes: DraftCall[] = [];
  let listError = false;
  const invoke = vi.fn(async (call: DraftCall): Promise<AgentInvokeResponse> => {
    calls.push(call);
    if (call.tool === "list_score_drafts") {
      if (listError) return { status: "error", error: "fixture: 工程存储不可达" };
      return { status: "ok", result: { status: "ok", drafts: [presentRow, restRow, missingRow, blockedRow], usage } };
    }
    if (call.tool === "save_score_draft") {
      saves.push(call);
      const args = call.args ?? {};
      return {
        status: "ok",
        result: {
          status: "ok",
          draft: {
            ...presentRow,
            asset_id: typeof args.asset_id === "string" && args.asset_id ? args.asset_id : "draft_new000000000003",
            display_name: String(args.display_name ?? ""),
            note_count: Array.isArray(args.notes) ? args.notes.length : 0
          },
          usage
        }
      };
    }
    if (call.tool === "load_score_draft") {
      const id = String((call.args ?? {}).asset_id ?? "");
      if (id === restRow.asset_id) {
        return { status: "ok", result: { status: "ok", draft: restRow, payload: { format: "smf", division: 480, tempo_bpm: 96, time_signature: { numerator: 2, denominator: 4 }, notes: [] } } };
      }
      return {
        status: "ok",
        result: {
          status: "ok",
          draft: presentRow,
          payload: {
            format: "smf",
            division: 480,
            tempo_bpm: 96,
            tempo_count: 1,
            time_signature: { numerator: 3, denominator: 4 },
            signature_count: 1,
            notes: [
              { pitch: 60, velocity: 100, start_beats: 0, length_beats: 0.5 },
              { pitch: 64, velocity: 80, start_beats: 0.5, length_beats: 0.5 }
            ]
          }
        }
      };
    }
    if (call.tool === "delete_score_draft") {
      deletes.push(call);
      return { status: "ok", result: { status: "ok", deleted: String((call.args ?? {}).asset_id ?? ""), remaining_draft_count: 2, usage } };
    }
    if (call.tool === "promote_score_draft") {
      promotes.push(call);
      const args = call.args ?? {};
      const isRest = args.asset_id === restRow.asset_id;
      return {
        status: "ok",
        result: {
          status: "ok",
          promoted: true,
          asset_id: String(args.asset_id ?? ""),
          draft_still_present: true,
          clip_id: "clip_452",
          new_clip_id: "clip_452",
          track_id: "1007",
          track_name: "旋律轨",
          start_beats: Number(args.start_beats ?? 0),
          container_length_beats: isRest ? 4 : 8,
          note_count: isRest ? 0 : 2,
          rest_promote: isRest,
          read_back: { notes_verified: isRest ? 0 : 2, notes_match: true, length_match: true, length_beats: isRest ? 4 : 8, length_seconds: isRest ? 2 : 4 }
        }
      };
    }
    return { status: "error", error: "not under test" };
  });
  return { invoke, calls, saves, deletes, promotes, setListError: (value: boolean) => { listError = value; } };
}

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string): void {
  act(() => {
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, button: 0 }));
  });
}

function clickButton(container: HTMLElement, attr: string): void {
  const button = container.querySelector<HTMLElement>(`[${attr}]`);
  if (!button) throw new Error(`button ${attr} missing`);
  fire(button, "click");
}

function setInputValue(container: HTMLElement, attr: string, value: string): void {
  const input = container.querySelector<HTMLInputElement>(`[${attr}]`);
  if (!input) throw new Error(`input ${attr} missing`);
  act(() => {
    const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, "value")?.set;
    setter?.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}

async function flush(): Promise<void> {
  await act(async () => {
    await Promise.resolve();
  });
}

function rootEl(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>("[data-score-root]");
  if (!root) throw new Error("score root missing");
  return root;
}

function draftsEl(container: HTMLElement): HTMLElement {
  const aside = container.querySelector<HTMLElement>("[data-score-drafts]");
  if (!aside) throw new Error("drafts sidebar missing");
  return aside;
}

function modelOf(container: HTMLElement): ScoreModel {
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function mountedPanel(draftBridge: ReturnType<typeof createAgentDraftBridge> | null, extra: Record<string, unknown> = {}) {
  return mount(
    createElement(ScoreWorkbenchPanel, { initialModel: fixture, draftBridge, ...extra })
  );
}

afterEach(() => {
  document.body.textContent = "";
});

describe("ScoreWorkbenchPanel draft sidebar (451)", () => {
  it("no draftBridge prop → no sidebar (existing mounts unchanged)", () => {
    const { container } = mountedPanel(null);
    expect(container.querySelector("[data-score-drafts]")).toBeNull();
    expect(rootEl(container).getAttribute("data-score-note-count")).toBe("2");
  });

  it("sidebar lists rows with tri-state + rest tags and red-line disclosures", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    const aside = draftsEl(container);
    expect(aside.getAttribute("data-score-drafts-state")).toBe("ready");
    expect(aside.getAttribute("data-score-draft-count")).toBe("4");
    const rows = [...container.querySelectorAll("[data-score-draft-row]")];
    expect(rows).toHaveLength(4);
    expect(rows[0].getAttribute("data-score-draft-id")).toBe("draft_0123456789abcdef");
    expect(rows[0].getAttribute("data-score-draft-rest")).toBe("false");
    expect(rows[1].getAttribute("data-score-draft-rest")).toBe("true"); // 休止草稿显示
    expect(rows[1].textContent).toContain("休止草稿");
    expect(rows[2].getAttribute("data-score-draft-state")).toBe("missing");
    expect(rows[2].textContent).toContain("载荷文件丢失");
    // 丢失行禁用载入（fail-closed），删除仍可用（显式清理）。
    const missingLoad = rows[2].querySelector<HTMLButtonElement>("[data-score-draft-load]");
    expect(missingLoad?.disabled).toBe(true);
    // 452：每行显式转正入口（wired-452）；present 行可用，missing/blocked 行拒绝。
    const promotePresent = rows[0].querySelector<HTMLButtonElement>("[data-score-draft-promote]");
    expect(promotePresent?.disabled).toBe(false);
    expect(promotePresent?.getAttribute("data-score-draft-promote-state")).toBe("wired-452");
    expect(promotePresent?.getAttribute("data-score-draft-promote-eligible")).toBe("true");
    const promoteMissing = rows[2].querySelector<HTMLButtonElement>("[data-score-draft-promote]");
    expect(promoteMissing?.disabled).toBe(true);
    const promoteBlocked = rows[3].querySelector<HTMLButtonElement>("[data-score-draft-promote]");
    expect(promoteBlocked?.disabled).toBe(true);
    expect(promoteBlocked?.getAttribute("data-score-draft-promote-eligible")).toBe("false");
    expect(container.querySelector("[data-score-draft-promote-note]")?.textContent).toContain("选轨+确认后才写轨");
    expect(harness.calls.every((call) => call.tool === "list_score_drafts")).toBe(true);
  });

  it("list failure is disclosed honestly with a retry path", async () => {
    const harness = draftInvokeFixture();
    harness.setListError(true);
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    expect(draftsEl(container).getAttribute("data-score-drafts-state")).toBe("error");
    expect(container.querySelector("[data-score-drafts-error]")?.textContent).toContain("工程存储不可达");
    harness.setListError(false);
    clickButton(container, "data-score-draft-refresh");
    await flush();
    expect(draftsEl(container).getAttribute("data-score-drafts-state")).toBe("ready");
  });

  it("save flow: explicit confirm dialog → confirmed invoke with workbench buffer payload", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }), { clipLengthBeats: 12 });
    await flush();
    // 草稿名为空时确认按钮禁用（fail-honest，不生成暗默认名）。
    clickButton(container, "data-score-draft-save");
    expect(container.querySelector("[data-score-draft-save-confirm]")).not.toBeNull();
    const confirm = container.querySelector<HTMLButtonElement>("[data-score-draft-save-confirm-apply]");
    expect(confirm?.disabled).toBe(true);
    setInputValue(container, "data-score-draft-name-input", "练习旋律");
    expect(confirm?.disabled).toBe(false);
    clickButton(container, "data-score-draft-save-confirm-apply");
    await flush();
    expect(harness.saves).toHaveLength(1);
    const args = harness.saves[0].args ?? {};
    expect(harness.saves[0].tool).toBe("save_score_draft");
    expect(harness.saves[0].confirmed).toBe(true); // RiskConfirm：确认链单次提交
    expect(harness.saves[0].source).toBe(DRAFT_INVOKE_SOURCE);
    expect(args.display_name).toBe("练习旋律");
    expect(args.container_length_beats).toBe(12); // 显式容器（面板容器状态，绝不从音符推导）
    expect(args.time_signature).toEqual({ numerator: 2, denominator: 4 });
    expect(args.tempo_bpm).toBe(120); // 本地模式退缺省 tempo（快照不在场）
    expect(args.notes).toEqual([
      { pitch: 72, start_beats: 0, length_beats: 0.75 },
      { pitch: 67, start_beats: 0.75, length_beats: 0.25 }
    ]);
    expect(rootEl(container).getAttribute("data-score-status")).toContain("未写入轨道");
    expect(draftsEl(container).getAttribute("data-score-draft-active")).toBe("draft_new000000000003");
    // 保存后列表自动刷新（再次 list）。
    expect(harness.calls.filter((call) => call.tool === "list_score_drafts").length).toBeGreaterThanOrEqual(2);
    // T9 红线：全流程零写轨工具调用（promote_score_draft 仅在转正确认链出现，
    // 本用例不含转正）。
    expect(harness.calls.every((call) => ["list_score_drafts", "save_score_draft", "load_score_draft", "delete_score_draft", "promote_score_draft"].includes(call.tool ?? "") && call.tool !== "promote_score_draft")).toBe(true);
  });

  it("save honors a custom tempo input and rejects invalid tempo before dialog", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    setInputValue(container, "data-score-draft-tempo-input", "0");
    expect(container.querySelector<HTMLButtonElement>("[data-score-draft-save]")?.disabled).toBe(true);
    setInputValue(container, "data-score-draft-tempo-input", "72.5");
    expect(container.querySelector<HTMLButtonElement>("[data-score-draft-save]")?.disabled).toBe(false);
    setInputValue(container, "data-score-draft-name-input", "慢速版");
    clickButton(container, "data-score-draft-save");
    clickButton(container, "data-score-draft-save-confirm-apply");
    await flush();
    expect((harness.saves[0].args ?? {}).tempo_bpm).toBe(72.5);
  });

  it("after save (or load) the next save edits in place keeping asset_id (§3.1)", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    // 载入草稿 → active 身份确立；载入披露：拍号/tempo/力度差异如实显示
    //（fixture 草稿 3/4@96 vs 会话 2/4@120）。
    clickButton(container, "data-score-draft-load");
    await flush();
    const loadStatus = rootEl(container).getAttribute("data-score-status") ?? "";
    expect(loadStatus).toContain("已载入草稿");
    expect(loadStatus).toContain("非默认力度");
    expect(loadStatus).toContain("3/4"); // 草稿拍号披露
    expect(draftsEl(container).getAttribute("data-score-draft-active")).toBe("draft_0123456789abcdef");
    expect(modelOf(container).notes.map((note) => note.pitch)).toEqual([60, 64]); // 载荷音符进缓冲
    // 不改编辑直接保存 → asset_id 随载荷（原地编辑保身份）。
    setInputValue(container, "data-score-draft-name-input", "八小节主题");
    clickButton(container, "data-score-draft-save");
    expect(container.querySelector("[data-score-draft-save-summary]")?.textContent).toContain("更新草稿");
    clickButton(container, "data-score-draft-save-confirm-apply");
    await flush();
    expect(harness.saves[0].args?.asset_id).toBe("draft_0123456789abcdef");
  });

  it("rest draft load renders an empty (rest) buffer with honest status", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    const rows = [...container.querySelectorAll("[data-score-draft-row]")];
    const restLoad = rows[1].querySelector<HTMLButtonElement>("[data-score-draft-load]");
    act(() => {
      restLoad?.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    });
    await flush();
    expect(rootEl(container).getAttribute("data-score-note-count")).toBe("0");
    expect(rootEl(container).getAttribute("data-score-status")).toContain("休止草稿");
    expect(modelOf(container).notes).toHaveLength(0);
    expect(container.querySelector("[data-score-svg] svg")).not.toBeNull(); // 记谱按休止渲染
  });

  it("load/new are refused while the buffer is dirty (no silent discard)", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    // 新建草稿把 2 音符缓冲清空 → dirty。
    clickButton(container, "data-score-draft-new");
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    expect(rootEl(container).getAttribute("data-score-note-count")).toBe("0");
    expect(rootEl(container).getAttribute("data-score-status")).toContain("不写轨道");
    // dirty 状态下载入被拒绝（不静默丢弃），invoke 不发生。
    clickButton(container, "data-score-draft-load");
    expect(rootEl(container).getAttribute("data-score-status")).toContain("不静默丢弃");
    expect(harness.calls.some((call) => call.tool === "load_score_draft")).toBe(false);
  });

  it("delete flow: explicit confirm dialog → confirmed invoke → list refresh", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    clickButton(container, "data-score-draft-delete");
    expect(container.querySelector("[data-score-draft-delete-confirm]")).not.toBeNull();
    clickButton(container, "data-score-draft-delete-confirm-cancel"); // 先取消一次
    expect(container.querySelector("[data-score-draft-delete-confirm]")).toBeNull();
    expect(harness.deletes).toHaveLength(0);
    clickButton(container, "data-score-draft-delete");
    clickButton(container, "data-score-draft-delete-confirm-apply");
    await flush();
    expect(harness.deletes).toHaveLength(1);
    expect(harness.deletes[0].confirmed).toBe(true);
    expect(harness.deletes[0].args?.asset_id).toBe("draft_0123456789abcdef");
    expect(rootEl(container).getAttribute("data-score-status")).toContain("已删除草稿");
  });

  it("save failure surfaces the error, closes the dialog and keeps the buffer", async () => {
    const failing = vi.fn(async (call: DraftCall): Promise<AgentInvokeResponse> => {
      if (call.tool === "save_score_draft") {
        return { status: "error", error: "fixture: 存储写入被拒" };
      }
      if (call.tool === "list_score_drafts") {
        return { status: "ok", result: { status: "ok", drafts: [presentRow], usage } };
      }
      return { status: "error", error: "not under test" };
    });
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: failing }));
    await flush();
    clickButton(container, "data-score-draft-save");
    setInputValue(container, "data-score-draft-name-input", "会失败的草稿");
    clickButton(container, "data-score-draft-save-confirm-apply");
    await flush();
    expect(container.querySelector("[data-score-draft-save-confirm]")).toBeNull(); // 失败也关框（错误在状态行显形）
    expect(rootEl(container).getAttribute("data-score-status")).toContain("存储写入被拒");
    expect(serializeModel(modelOf(container))).toBe(serializeModel(fixture)); // 缓冲保留
    expect(draftsEl(container).getAttribute("data-score-draft-active")).toBe("");
  });

  it("promote flow (452): explicit dialog + required target track → single confirmed invoke → receipt + refresh", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    // 未确认前：promote 点击只开对话框，零 invoke。
    const before = harness.calls.length;
    clickButton(container, "data-score-draft-promote");
    await flush();
    expect(harness.calls.length).toBe(before);
    expect(container.querySelector("[data-score-draft-promote-confirm]")).not.toBeNull();
    // 目标轨必填：空输入=确认禁用（T9 显式选轨，无默认轨）。
    const apply = container.querySelector<HTMLButtonElement>("[data-score-draft-promote-confirm-apply]");
    expect(apply?.disabled).toBe(true);
    // 非法起拍=确认禁用（fail-honest）。
    setInputValue(container, "data-score-draft-promote-track-input", "旋律轨");
    setInputValue(container, "data-score-draft-promote-start-input", "abc");
    expect(apply?.disabled).toBe(true);
    setInputValue(container, "data-score-draft-promote-start-input", "");
    expect(apply?.disabled).toBe(false);
    // 取消一次（零 invoke），再确认（重开对话框=状态重置，需重新显式填目标轨）。
    clickButton(container, "data-score-draft-promote-confirm-cancel");
    expect(container.querySelector("[data-score-draft-promote-confirm]")).toBeNull();
    expect(harness.promotes).toHaveLength(0);
    clickButton(container, "data-score-draft-promote");
    expect(container.querySelector<HTMLButtonElement>("[data-score-draft-promote-confirm-apply]")?.disabled).toBe(true);
    setInputValue(container, "data-score-draft-promote-track-input", "旋律轨");
    clickButton(container, "data-score-draft-promote-confirm-apply");
    await flush();
    expect(harness.promotes).toHaveLength(1);
    expect(harness.promotes[0].tool).toBe("promote_score_draft");
    expect(harness.promotes[0].confirmed).toBe(true); // RiskConfirm 单次确认链
    expect(harness.promotes[0].source).toBe(DRAFT_INVOKE_SOURCE);
    expect(harness.promotes[0].args?.asset_id).toBe("draft_0123456789abcdef");
    expect(harness.promotes[0].args?.target_track).toBe("旋律轨");
    expect(harness.promotes[0].args?.start_beats).toBe(0); // 缺省 0=轨首
    const status = rootEl(container).getAttribute("data-score-status") ?? "";
    expect(status).toContain("回读一致");
    expect(status).toContain("草稿保留");
    expect(container.querySelector("[data-score-draft-promote-confirm]")).toBeNull(); // 成功关框
    // 转正后列表自动刷新（再次 list）。
    expect(harness.calls.filter((call) => call.tool === "list_score_drafts").length).toBeGreaterThanOrEqual(2);
  });

  it("promote receipt failure discloses honestly and never fakes success", async () => {
    const failing = vi.fn(async (call: DraftCall): Promise<AgentInvokeResponse> => {
      if (call.tool === "promote_score_draft") {
        return { status: "error", error: "promote_score_draft: read_back_notes failed: note 0 mismatch" };
      }
      if (call.tool === "list_score_drafts") {
        return { status: "ok", result: { status: "ok", drafts: [presentRow], usage } };
      }
      return { status: "error", error: "not under test" };
    });
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: failing }));
    await flush();
    clickButton(container, "data-score-draft-promote");
    setInputValue(container, "data-score-draft-promote-track-input", "1007");
    clickButton(container, "data-score-draft-promote-confirm-apply");
    await flush();
    expect(container.querySelector("[data-score-draft-promote-confirm]")).toBeNull(); // 失败关框
    expect(rootEl(container).getAttribute("data-score-status")).toContain("转正失败");
    expect(rootEl(container).getAttribute("data-score-status")).toContain("read_back_notes"); // 回读失败原样显形
  });

  it("promote from the rest draft row sends the rest draft and reports the rest receipt", async () => {
    const harness = draftInvokeFixture();
    const { container } = mountedPanel(createAgentDraftBridge({ invoke: harness.invoke }));
    await flush();
    const rows = [...container.querySelectorAll("[data-score-draft-row]")];
    const restPromote = rows[1].querySelector<HTMLButtonElement>("[data-score-draft-promote]");
    expect(restPromote?.disabled).toBe(false); // 休止草稿可转正（T4）
    act(() => {
      restPromote?.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    });
    setInputValue(container, "data-score-draft-promote-track-input", "旋律轨");
    clickButton(container, "data-score-draft-promote-confirm-apply");
    await flush();
    expect(harness.promotes).toHaveLength(1);
    expect(harness.promotes[0].args?.asset_id).toBe(restRow.asset_id);
    expect(rootEl(container).getAttribute("data-score-status")).toContain("休止 clip");
  });
});
