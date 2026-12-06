// @vitest-environment jsdom
// 534-D6B S1/S2：S19 单版成曲（YuE2，FIX-S19-YUE2-SINGLE-1）与收局步在会话流内
// 的原生呈现（单元测试）。
//
// 断言口径：
//   S1 status 拉取锚 currentStepID+phase（不随 3s 轮询重拉）、ready 门=status.ready、
//      stale 再现生成钮、失败保留旧值、last_error 直出、生成中可取消、
//      「我听过了」→ preference listened 后前进、回看只读；无 A/B/偏好控件；
//   S2 close 失败如实报错、completed 同步、停轮询、summary 呈现与取不到的呈现。
// 纪律：API 全替身、零真实网络；断言只看 data-lesson-conv-* / 复用组件的
// data-lesson-* 锚点；不硬编码轨道/步骤身份以外的 mock 自有 ID。

import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { EnterReceipt, LessonEvent, SessionState, StepView } from "../types";

const api = vi.hoisted(() => ({
  lessonState: vi.fn(),
  lessonStart: vi.fn(),
  lessonEnterStep: vi.fn(),
  lessonContinue: vi.fn(),
  lessonSubmitAnswer: vi.fn(),
  lessonSubmitPractice: vi.fn(),
  lessonPersona: vi.fn(),
  // 534-D6B S1/S2：versions / close / summary 替身。
  lessonVersionsStatus: vi.fn(),
  lessonVersionsPrepare: vi.fn(),
  lessonVersionsCancel: vi.fn(),
  lessonPreference: vi.fn(),
  lessonClose: vi.fn(),
  lessonSummary: vi.fn(),
  // FIX-PRACTICE-AUDITION-ADVANCE-1：切步/提交/继续前停 answer 返听（幂等替身）。
  lessonAuditionStop: vi.fn(async () => ({ ok: true }))
}));

vi.mock("../lessonApi", async (importOriginal) => {
  const actual = await importOriginal<Record<string, unknown>>();
  return { ...actual, ...api };
});

import { LessonConversation } from "./LessonConversation";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const UI_STATE = {
  status: "ok",
  project: { project_path: "D:/e2e-mock/lesson-conv-final-test.vitproj" },
  project_history: { project_path: "D:/e2e-mock/lesson-conv-final-test.vitproj", project_uuid: "uuid-lesson-conv-final-test" }
} as never;

const T = {
  a: "2026-11-29T18:00:00.000Z",
  b: "2026-11-29T18:00:01.000Z",
  c: "2026-11-29T18:00:02.000Z",
  d: "2026-11-29T18:00:03.000Z",
  e: "2026-11-29T18:00:04.000Z",
  f: "2026-11-29T18:00:05.000Z"
} as const;

const FINAL_ID = "s19_versions";
const CLOSING_ID = "s20_closing";

let currentState: SessionState;
let statusReply: Record<string, unknown>;
let statusFailNext: boolean;
let prepareReply: Record<string, unknown>;
let preferenceReply: Record<string, unknown>;
let closeReply: Record<string, unknown>;
let closeCalls = 0;

type RowOverrides = { result?: string; attempt?: number };
function row(stepID: string, kind: string, state: string, phase: string, overrides: RowOverrides = {}): SessionState["steps"][number] {
  return {
    step_id: stepID,
    kind: kind as never,
    state: state as never,
    phase: phase as never,
    attempt: overrides.attempt ?? 0,
    ...(overrides.result ? { result: overrides.result as never } : {})
  };
}

function ev(seq: number, kind: string, stepID: string, at: string, detail: Record<string, unknown> = {}): LessonEvent {
  return { seq, kind: kind as never, ...(stepID ? { step_id: stepID } : {}), at, detail: detail as never };
}

function baseEvents(): LessonEvent[] {
  return [
    ev(1, "lesson_started", "", T.a),
    ev(2, "node_entered", "s0_opening", T.a, { phase: "" }),
    ev(3, "node_done", "s0_opening", T.a, { result: "passed" }),
    ev(4, "node_entered", "s1", T.a, { phase: "teach" }),
    ev(5, "node_done", "s1", T.b, { result: "correct" }),
    ev(6, "node_entered", "s2", T.b, { phase: "teach" }),
    ev(7, "node_done", "s2", T.c, { result: "correct" })
  ];
}

function doneTrio(): SessionState["steps"] {
  return [
    row("s0_opening", "opening", "done", ""),
    row("s1", "knowledge", "done", "teach", { result: "correct" }),
    row("s2", "knowledge", "done", "teach", { result: "correct" })
  ];
}

/** 成曲步 brief 相位（当前步）。 */
function finalBriefState(): SessionState {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: "lesson-conv-final-test",
    project_uuid: "uuid-lesson-conv-final-test",
    conversation_id: "",
    steps: [...doneTrio(), row(FINAL_ID, "final_versions", "active", "brief")],
    records: [],
    events: [...baseEvents(), ev(8, "node_entered", FINAL_ID, T.d, { phase: "brief" })]
  };
}

/** 成曲步 versions 相位（当前步；同节点相位推进不重复 node_entered——引擎同语义）。 */
function finalVersionsState(): SessionState {
  const state = finalBriefState();
  const finalRow = state.steps.find((entry) => entry.step_id === FINAL_ID);
  if (finalRow) finalRow.phase = "versions";
  state.events = [...state.events, ev(9, "continue_passed", FINAL_ID, T.d)];
  return state;
}

/** 「我听过了」已记录、收局步 active（服务端推进后的现场）。 */
function closingLiveState(): SessionState {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: "lesson-conv-final-test",
    project_uuid: "uuid-lesson-conv-final-test",
    conversation_id: "",
    steps: [...doneTrio(), row(FINAL_ID, "final_versions", "done", "versions", { result: "passed" }), row(CLOSING_ID, "closing", "active", "")],
    records: [
      // 服务端权威记录：S19 单版完成确认（preference="listened"，旧 A/B 已删）。
      { step_id: FINAL_ID, kind: "final_versions", title: "听 YuE2 生成的一版", preference: "listened", result: "passed", cycle_attempt: 1, submission_count: 1 } as never
    ],
    events: [
      ...baseEvents(),
      ev(8, "node_entered", FINAL_ID, T.d, { phase: "versions" }),
      ev(9, "preference_recorded", FINAL_ID, T.e, { preference: "listened" }),
      ev(10, "node_done", FINAL_ID, T.e, { result: "passed" }),
      ev(11, "node_entered", CLOSING_ID, T.e, { phase: "" })
    ]
  };
}

/** 收局已保存、课完成（无 active 步；重载回看的现场）。 */
function completedState(): SessionState {
  const state = closingLiveState();
  const closingRow = state.steps.find((entry) => entry.step_id === CLOSING_ID);
  if (closingRow) {
    closingRow.state = "done";
    closingRow.result = "passed";
  }
  state.events = [...state.events, ev(12, "lesson_saved", "", T.f), ev(13, "node_done", CLOSING_ID, T.f, { result: "passed" })];
  return state;
}

function enterReceipt(stepID: string, mode: "work" | "review", overrides: Partial<EnterReceipt> & { title?: string; phase?: string; kind?: string; state?: string } = {}): EnterReceipt {
  return {
    ok: true,
    mode,
    step: {
      step_id: stepID,
      kind: (overrides.kind ?? "knowledge") as never,
      title: overrides.title ?? stepID,
      state: (overrides.state ?? "active") as never,
      phase: (overrides.phase ?? "") as never,
      attempt: 0,
      click_enabled: false
    },
    ...(overrides.teach ? { teach: overrides.teach } : {}),
    ...(overrides.payload ? { payload: overrides.payload } : {}),
    ...(overrides.opener ? { opener: overrides.opener } : {})
  };
}

function readyStatus(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    ok: true,
    exists: true,
    ready: true,
    seq: 2,
    fingerprint: "fp-2",
    source_fresh: true,
    version: {
      state: "ready",
      non_silent: true,
      duration_seconds: 81,
      sha256: "aa",
      audio_file_path: "D:/e2e-mock/versions/yue2.wav",
      timbre: { kind: "yue2_generated", preset_id: "yue-local", preset_name: "YuE2 · 学员八小节" }
    },
    ...overrides
  };
}

function closeSummaryPayload(): Record<string, unknown> {
  return {
    lesson_id: "lesson-conv-final-test",
    project_uuid: "uuid-lesson-conv-final-test",
    completed: true,
    exists: true,
    llm_free: true,
    rows: [
      { step_id: "s1", title: "知识点1", kind: "knowledge", result: "correct", submission_count: 1, snapshot_count: 0, redo_count: 0 },
      { step_id: FINAL_ID, title: "听 YuE2 生成的一版", kind: "final_versions", result: "passed", submission_count: 1, snapshot_count: 0, redo_count: 0, preference: "listened" }
    ]
  };
}

function installApi(): void {
  for (const key of Object.keys(api)) {
    api[key as keyof typeof api].mockReset();
  }
  currentState = finalBriefState();
  statusReply = { ok: true, exists: false, ready: false, seq: 0, source_fresh: false };
  statusFailNext = false;
  prepareReply = { ok: true, reused: false, seq: 1, fingerprint: "fp-1", source: { track: "答题三", note_count: 16, tempo_bpm: 80, fingerprint: "fp-1" }, version: readyStatus().version };
  preferenceReply = {
    ok: true,
    record: { step_id: FINAL_ID, kind: "final_versions", title: "听 YuE2 生成的一版", preference: "listened", result: "passed", cycle_attempt: 1, submission_count: 1 },
    next_step: { step_id: CLOSING_ID, kind: "closing", title: "收局", state: "active", phase: "", attempt: 0, click_enabled: false } as StepView
  };
  closeReply = { ok: true, lesson_saved: true, summary: closeSummaryPayload() };
  closeCalls = 0;

  api.lessonPersona.mockResolvedValue({ ok: true, started: true, flow: { stage: "done" } });
  api.lessonState.mockImplementation(async () => ({ ok: true, exists: true, state: currentState }));
  api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: null });
  api.lessonSubmitAnswer.mockResolvedValue({ ok: true, outcome: "correct", result: "correct" });
  api.lessonSubmitPractice.mockResolvedValue({ ok: true, outcome: "retry", judgment: { pass: false, conditions: [] } });
  api.lessonVersionsStatus.mockImplementation(async () => {
    if (statusFailNext) {
      statusFailNext = false;
      throw new Error("status endpoint down");
    }
    return statusReply;
  });
  api.lessonVersionsPrepare.mockImplementation(async () => prepareReply);
  api.lessonVersionsCancel.mockResolvedValue({ ok: true, cancelled: true });
  api.lessonPreference.mockImplementation(async (_identity: unknown, preferred: string) => {
    // 服务端推进权威：「我听过了」记录后 s19 done、收局 active（测试侧同步 mock 状态）。
    currentState = closingLiveState();
    const base = preferenceReply as { record?: Record<string, unknown> };
    return { ...preferenceReply, record: { ...(base.record ?? {}), preference: preferred } };
  });
  api.lessonClose.mockImplementation(async () => {
    closeCalls += 1;
    if (!(closeReply as { ok?: boolean }).ok) return closeReply;
    currentState = completedState();
    return closeReply;
  });
  api.lessonSummary.mockResolvedValue({ ok: true, ...closeSummaryPayload() });
  api.lessonContinue.mockImplementation(async () => {
    // brief→versions：服务端相位推进（continue_passed + node_entered versions）。
    const finalRow = currentState.steps.find((entry) => entry.step_id === FINAL_ID);
    if (finalRow && finalRow.phase === "brief") {
      currentState = finalVersionsState();
    }
    return { ok: true, transition: "phase_advanced" };
  });
  api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") => {
    const rowOf = (id: string) => currentState.steps.find((entry) => entry.step_id === id);
    if (stepID === FINAL_ID) {
      const current = rowOf(FINAL_ID);
      return enterReceipt(stepID, mode, {
        kind: "final_versions",
        title: "听 YuE2 生成的一版",
        phase: current?.phase ?? "versions",
        state: current?.state ?? "active"
      });
    }
    if (stepID === CLOSING_ID) {
      const current = rowOf(CLOSING_ID);
      return enterReceipt(stepID, mode, {
        kind: "closing",
        title: "收局",
        phase: current?.phase ?? "",
        state: current?.state ?? "active"
      });
    }
    if (stepID === "s0_opening") {
      return enterReceipt(stepID, mode, { kind: "opening", title: "开场讲解", teach: { materials: [], text: "欢迎来到旋律写作模拟课。" } });
    }
    return enterReceipt(stepID, mode, { title: `知识点 ${stepID}`, phase: "teach", teach: { materials: [], text: "讲稿。" } });
  });
}

let container: HTMLDivElement | null = null;
let root: Root | null = null;

async function flush(ms = 30): Promise<void> {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, ms));
  });
}

async function render(): Promise<HTMLDivElement> {
  if (root) {
    await act(async () => {
      root?.unmount();
    });
    root = null;
    container?.remove();
    container = null;
  }
  container = document.createElement("div");
  document.body.appendChild(container);
  // 571：提供 [data-project-thread] 包装层（真栈的滚动容器），closest 命中后
  // 组件的滚动定位逻辑可被 jsdom 测到；滚动函数本体由各 describe stub。
  const threadWrap = document.createElement("div");
  threadWrap.setAttribute("data-project-thread", "");
  container.appendChild(threadWrap);
  const mount = document.createElement("div");
  threadWrap.appendChild(mount);
  root = createRoot(mount);
  await act(async () => {
    root?.render(<LessonConversation conversationUIState={UI_STATE} contextPath="D:/e2e-mock/lesson-conv-final-test.vitproj" pollIntervalMs={5} />);
  });
  await flush();
  return container as HTMLDivElement;
}

async function until(condition: () => boolean, label: string): Promise<void> {
  const deadline = Date.now() + 3000;
  while (Date.now() < deadline) {
    if (condition()) {
      await flush(10);
      return;
    }
    await flush(10);
  }
  throw new Error(`等待超时：${label}`);
}

function button(dom: HTMLDivElement, selector: string): HTMLButtonElement {
  const element = dom.querySelector(selector);
  expect(element, `缺少按钮 ${selector}`).not.toBeNull();
  return element as HTMLButtonElement;
}

beforeEach(() => {
  installApi();
  window.sessionStorage.clear();
});

afterEach(async () => {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 30));
  });
  act(() => {
    root?.unmount();
  });
  root = null;
  container?.remove();
  container = null;
  window.sessionStorage.clear();
});

/* --------------------- S1：S19 单版 YuE2 入流 --------------------- */

describe("S1 S19 单版 YuE2 入流：相位与 status 拉取锚", () => {
  it("brief 相位原生步卡在场（不再落 fallback 嵌面板）；brief 不拉 status", async () => {
    const dom = await render();
    expect(dom.querySelector("[data-lesson-conv-phase='ready']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-phase='fallback']")).toBeNull();
    const card = dom.querySelector("[data-lesson-conv-step='final_versions']");
    expect(card).not.toBeNull();
    expect(card?.getAttribute("data-lesson-conv-step-id")).toBe(FINAL_ID);
    expect(card?.querySelector("[data-lesson-step-kind='final_versions']")).not.toBeNull();
    expect(card?.querySelector("[data-lesson-brief]")).not.toBeNull();
    expect(api.lessonVersionsStatus).not.toHaveBeenCalled();
    // 可见面板标题不进流（标题只进节点 aria-label）。
    expect(card?.querySelector(".lesson-step-title")).toBeNull();
    expect(dom.querySelector(`[data-lesson-conv-node='${FINAL_ID}']`)?.getAttribute("aria-label")).toBe("听 YuE2 生成的一版");
    // 嵌入面板退场（成曲步不再挂 chrome=none 面板）。
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    await flush(30);
  });

  it("status 拉取锚 currentStepID+phase：进 versions 恰拉一次，多轮轮询不重拉", async () => {
    const dom = await render();
    await act(async () => {
      button(dom, "[data-lesson-conv-step='final_versions'] [data-lesson-continue]").click();
    });
    await flush(40);
    expect(api.lessonVersionsStatus).toHaveBeenCalledTimes(1);
    // 多轮 3s 轮询（pollIntervalMs=5）：锚不变 → 不重拉。
    await flush(150);
    expect(api.lessonVersionsStatus).toHaveBeenCalledTimes(1);
    // versions 相位卡就位：单版生成入口（未生成态）——不再有 A/B 槽位/偏好区。
    expect(dom.querySelector("[data-lesson-conv-step='final_versions'] [data-lesson-versions]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-versions-generate]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-version-audition='a']")).toBeNull();
    expect(dom.querySelector("[data-lesson-version-audition='b']")).toBeNull();
    expect(dom.querySelector("[data-lesson-preference]")).toBeNull();
  });

  it("ready 门：未生成时只有「生成 YuE2 成曲」；生成成功重拉 ready=true 后出单条试听与「我听过了」", async () => {
    currentState = finalVersionsState();
    const dom = await render();
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 1, "进入 versions 拉取 status");
    expect(dom.querySelector("[data-lesson-versions-generate]")?.textContent ?? "").toContain("生成 YuE2 成曲");
    expect(dom.querySelector("[data-lesson-versions-listened]")).toBeNull();
    expect(dom.querySelector("[data-lesson-preference]")).toBeNull();
    // 生成成功后服务端把单版索引置 ready（测试侧同步 mock 回执面）。
    statusReply = readyStatus();
    await act(async () => {
      button(dom, "[data-lesson-versions-generate]").click();
    });
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 2, "prepare 后重拉 status");
    await flush(20);
    // 单版可听槽位（MaterialAudition 互斥通道复用）+「我听过了」，无 A/B/偏好。
    expect(dom.querySelector("[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-version='a']")).toBeNull();
    expect(dom.querySelector("[data-lesson-version='b']")).toBeNull();
    expect(dom.querySelector("[data-lesson-preference]")).toBeNull();
    expect(dom.querySelector("[data-lesson-versions-listened]")?.textContent ?? "").toContain("我听过了");
    await flush(30);
  });

  it("我听过了：POST preference preferred=\"listened\" → 服务端推进收局，成曲卡转只读", async () => {
    currentState = finalVersionsState();
    statusReply = readyStatus();
    const dom = await render();
    await until(() => dom.querySelector("[data-lesson-versions-listened]") !== null, "单版就绪面");
    await act(async () => {
      button(dom, "[data-lesson-versions-listened]").click();
    });
    await flush(60);
    expect(api.lessonPreference).toHaveBeenCalledWith(expect.anything(), "listened");
    // 收局节点按 node_entered 入流，恰好一次（不再落 fallback 嵌面板）。
    expect(dom.querySelectorAll(`[data-lesson-conv-node='${CLOSING_ID}']`)).toHaveLength(1);
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    // 成曲卡转只读：不再有生成/我听过了可交互动作。
    const finalCard = dom.querySelector("[data-lesson-conv-step='final_versions']");
    expect(finalCard?.getAttribute("data-lesson-conv-readonly")).toBe("true");
    expect(finalCard?.querySelector("[data-lesson-versions-generate]")).toBeNull();
    expect(finalCard?.querySelector("[data-lesson-versions-listened]")).toBeNull();
    await flush(30);
  });

  it("stale：ready 且 source_fresh=false 再现生成钮并披露答题已变；fresh 时不出现", async () => {
    currentState = finalVersionsState();
    statusReply = readyStatus({ source_fresh: false });
    const dom = await render();
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 1, "拉取 status");
    await flush(20);
    expect(dom.querySelector("[data-lesson-versions-generate]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-versions-stale]")).not.toBeNull();
    expect(dom.textContent ?? "").toContain("答题轨内容已变化");
  });

  it("fresh（ready 且 source_fresh=true）不出现生成钮", async () => {
    currentState = finalVersionsState();
    statusReply = readyStatus();
    const dom = await render();
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 1, "拉取 status");
    await flush(20);
    expect(dom.querySelector("[data-lesson-versions-generate]")).toBeNull();
    await flush(30);
  });

  it("prepare 失败：last_error 直出 + 重试（不假装可听、不出偏好/A-B）", async () => {
    currentState = finalVersionsState();
    prepareReply = { ok: false, error: { code: "yue_engine_unavailable", message: "YuE2 未启动/不可达" } };
    // 失败也重拉 status：失败码/文案落 status.last_error（重进相位可见）。
    statusReply = {
      ok: true,
      exists: false,
      ready: false,
      seq: 0,
      source_fresh: true,
      last_error: { code: "yue_engine_unavailable", message: "YuE2 未启动/不可达" },
      version: { state: "failed", non_silent: false, timbre: { kind: "yue2_generated" }, failure: "YuE2 未启动/不可达" }
    };
    const dom = await render();
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 1, "进入 versions 拉取 status");
    await act(async () => {
      button(dom, "[data-lesson-versions-generate]").click();
    });
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 2, "失败也重拉 status（last_error 披露）");
    await flush(30);
    expect(dom.querySelector("[data-lesson-versions-error]")?.textContent ?? "").toContain("yue_engine_unavailable");
    expect(dom.querySelector("[data-lesson-versions-generate]")?.textContent ?? "").toContain("重试生成");
    expect(dom.querySelector("[data-lesson-preference]")).toBeNull();
    expect(dom.querySelector("[data-lesson-version-audition='a']")).toBeNull();
    expect(dom.querySelector("[data-lesson-version-audition='b']")).toBeNull();
    await flush(30);
  });

  it("生成中：同步 prepare 在飞 → 显示生成中 + 可取消；取消以 versions_cancelled 收口", async () => {
    currentState = finalVersionsState();
    let resolvePrepare: (value: unknown) => void = () => {};
    api.lessonVersionsPrepare.mockImplementation(() => new Promise((resolve) => { resolvePrepare = resolve; }));
    const dom = await render();
    await until(() => dom.querySelector("[data-lesson-versions-generate]") !== null, "生成入口");
    await act(async () => {
      button(dom, "[data-lesson-versions-generate]").click();
    });
    await flush(10);
    expect(dom.querySelector("[data-lesson-versions-generating]")).not.toBeNull();
    const cancelButton = dom.querySelector<HTMLButtonElement>("[data-lesson-versions-cancel]");
    expect(cancelButton).not.toBeNull();
    expect(cancelButton!.disabled).toBe(false);
    await act(async () => {
      cancelButton!.click();
    });
    await flush(10);
    expect(api.lessonVersionsCancel).toHaveBeenCalledTimes(1);
    statusReply = {
      ok: true,
      exists: false,
      ready: false,
      seq: 0,
      source_fresh: true,
      last_error: { code: "versions_cancelled", message: "已取消" }
    };
    await act(async () => {
      resolvePrepare({ ok: false, error: { code: "versions_cancelled", message: "已取消" } });
      await Promise.resolve();
    });
    await flush(40);
    expect(dom.querySelector("[data-lesson-versions-error]")).toBeNull();
    expect(dom.querySelector("[data-lesson-versions-cancelled]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-versions-generate]")).not.toBeNull();
    await flush(30);
  });

  it("status 拉取网络失败：保留旧值（不把可听面误降级）", async () => {
    currentState = finalVersionsState();
    statusReply = readyStatus();
    const dom = await render();
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 1, "首次拉取 status");
    expect(dom.querySelector("[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']")).not.toBeNull();
    // 前进到收局后，成曲节点转回看补拉一次——这次拉取网络失败：已呈现的
    // ready 面必须保留（不退回「尚未生成」占位，不假装不可听）。
    statusFailNext = true;
    await act(async () => {
      button(dom, "[data-lesson-versions-listened]").click();
    });
    await until(() => api.lessonVersionsStatus.mock.calls.length >= 2, "回看补拉一次（失败）");
    await flush(40);
    const finalCard = dom.querySelector("[data-lesson-conv-step='final_versions']");
    expect(finalCard?.querySelector("[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']")).not.toBeNull();
    expect(finalCard?.textContent ?? "").not.toContain("尚未生成");
  });

  it("回看只读：过去成曲步卡禁用动作；点圆点回看零课程写", async () => {
    currentState = closingLiveState();
    statusReply = readyStatus();
    const dom = await render();
    await flush(40);
    const finalCard = dom.querySelector("[data-lesson-conv-step='final_versions']");
    expect(finalCard).not.toBeNull();
    expect(finalCard?.getAttribute("data-lesson-conv-readonly")).toBe("true");
    const before = JSON.stringify(currentState.steps);
    const callsBefore = api.lessonEnterStep.mock.calls.length;
    // 点成曲圆点回看：出现回看标记，不新增任何课程写请求。
    const dots = Array.from(dom.querySelectorAll<HTMLButtonElement>("[data-lesson-conv-dot]"));
    const finalDot = dots.find((dot) => (dot.getAttribute("aria-label") ?? "").includes("YuE2"));
    expect(finalDot).toBeDefined();
    await act(async () => {
      finalDot?.click();
    });
    await flush(20);
    expect(dom.querySelector("[data-lesson-conv-review]")).not.toBeNull();
    expect(JSON.stringify(currentState.steps)).toBe(before);
    expect(api.lessonEnterStep.mock.calls.length).toBe(callsBefore);
    expect(api.lessonPreference).not.toHaveBeenCalled();
    expect(api.lessonVersionsPrepare).not.toHaveBeenCalled();
    // 只读回看仍披露既有的单版可听面；生成/我听过了不再出现。
    expect(finalCard?.querySelector("[data-lesson-versions-generate]")).toBeNull();
    expect(finalCard?.querySelector("[data-lesson-versions-listened]")).toBeNull();
    await flush(30);
  });
});

/* --------------------- S2：收局入流 --------------------- */

describe("S2 收局入流：命名/保存/摘要/停轮询/重载回看", () => {
  function setInputValue(input: HTMLInputElement, value: string): void {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set;
    setter?.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  }

  it("收局当前步步卡在场：命名输入与保存钮可交互；活步不预取 E12 摘要", async () => {
    currentState = closingLiveState();
    const dom = await render();
    await flush(40);
    const card = dom.querySelector("[data-lesson-conv-step='closing']");
    expect(card).not.toBeNull();
    expect(card?.getAttribute("data-lesson-conv-step-id")).toBe(CLOSING_ID);
    expect(card?.querySelector(".lesson-step-title")).toBeNull();
    const input = card?.querySelector("[data-lesson-project-name]") as HTMLInputElement;
    expect(input?.disabled).toBe(false);
    expect((card?.querySelector("[data-lesson-close]") as HTMLButtonElement | null)?.disabled).toBe(false);
    // E12 只服务重载回看（用户裁定）；活当前步的摘要源=close 回执。
    expect(api.lessonSummary).not.toHaveBeenCalled();
    await flush(30);
  });

  it("close 失败如实报错：错误横幅 + 无已存徽标；重试成功后徽标与摘要表入场", async () => {
    currentState = closingLiveState();
    closeReply = { ok: false, error: { code: "save_failed", message: "close failed (mock 注入一次)" } };
    const dom = await render();
    await flush(40);
    const input = dom.querySelector("[data-lesson-conv-step='closing'] [data-lesson-project-name]") as HTMLInputElement;
    await act(async () => {
      setInputValue(input, "我的第一支旋律");
    });
    await act(async () => {
      (dom.querySelector("[data-lesson-close]") as HTMLButtonElement).click();
    });
    await flush(40);
    expect(api.lessonClose).toHaveBeenCalledTimes(1);
    // 失败在步卡域驻留（不落会被成功轮询清掉的共享 error 槽），无已存徽标。
    const closeError = dom.querySelector("[data-lesson-conv-close-error='save_failed']");
    expect(closeError?.textContent ?? "").toContain("close failed (mock 注入一次)");
    expect(dom.querySelector("[data-lesson-saved]")).toBeNull();
    // 重试（同名）：保存成功 → 已存徽标 + 回执摘要表。
    closeReply = { ok: true, lesson_saved: true, summary: closeSummaryPayload() };
    await act(async () => {
      (dom.querySelector("[data-lesson-close]") as HTMLButtonElement).click();
    });
    await flush(80);
    expect(api.lessonClose).toHaveBeenCalledTimes(2);
    expect(dom.querySelector("[data-lesson-saved]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-closing-summary] [data-lesson-summary-row='s1']")).not.toBeNull();
    // FIX-S19-YUE2-SINGLE-1：摘要不再渲染偏好行（旧记录字段不呈现）。
    expect(dom.querySelector("[data-lesson-closing-summary] .lesson-summary-preference")).toBeNull();
    // 同挂载内已有回执摘要 → E12 不重复取。
    expect(api.lessonSummary).not.toHaveBeenCalled();
    await flush(30);
  });

  it("close 成功：completed 同步（本课已完成行）+ 会话面轮询停止", async () => {
    currentState = closingLiveState();
    const dom = await render();
    await flush(40);
    await act(async () => {
      (dom.querySelector("[data-lesson-close]") as HTMLButtonElement).click();
    });
    await flush(80);
    expect(dom.querySelector("[data-lesson-conv-complete]")).not.toBeNull();
    // 无 active 步 → 只读轮询不再建 timer：多个轮询周期后 state 调用数不变。
    const callsAfterClose = api.lessonState.mock.calls.length;
    await flush(150);
    expect(api.lessonState.mock.calls.length).toBe(callsAfterClose);
    await flush(30);
  });

  it("重载回看：收局摘要从 /agent/lesson/summary 取（SummaryTable 呈现），步卡只读带已存徽标", async () => {
    currentState = completedState();
    const dom = await render();
    await flush(60);
    expect(api.lessonSummary).toHaveBeenCalledTimes(1);
    const card = dom.querySelector("[data-lesson-conv-step='closing']");
    expect(card).not.toBeNull();
    expect(card?.getAttribute("data-lesson-conv-readonly")).toBe("true");
    expect(card?.querySelector("[data-lesson-closing-summary] [data-lesson-summary-row='s1']")).not.toBeNull();
    expect(card?.querySelector("[data-lesson-saved]")).not.toBeNull();
    // 只读：命名输入与保存钮禁用（不重放保存）。
    expect((card?.querySelector("[data-lesson-project-name]") as HTMLInputElement | null)?.disabled).toBe(true);
    expect((card?.querySelector("[data-lesson-close]") as HTMLButtonElement | null)?.disabled).toBe(true);
    // completed 挂载：无 active 步 → 轮询不空转。
    const calls = api.lessonState.mock.calls.length;
    await flush(120);
    expect(api.lessonState.mock.calls.length).toBe(calls);
    await flush(30);
  });

  it("summary 取不到：如实显示取不到，不编造摘要行", async () => {
    currentState = completedState();
    api.lessonSummary.mockRejectedValue(new Error("summary endpoint down"));
    const dom = await render();
    await flush(60);
    const missing = dom.querySelector("[data-lesson-conv-summary-missing]");
    expect(missing?.textContent ?? "").toContain("摘要取不到");
    expect(missing?.textContent ?? "").toContain("summary endpoint down");
    expect(dom.querySelector("[data-lesson-summary-row]")).toBeNull();
    await flush(30);
  });
});

/* ------------------- 571：首次就绪对齐（滚到当前步、靠底） ------------------- */
/* 断言分层：jsdom 无几何（boundingRect 全 0），滚动位移由 layout e2e 真浏览器
   断言（bottom 在视口内 + 轮询稳定）；本文件断言定位过程的可测代理——
   data-lesson-conv-revealed 终态（true / skipped-user-scroll）与不重触发。 */

describe("571 首次就绪对齐：打开/刷新后当前步滚入视野靠底，之后不重滚、用户滚过不抢", () => {
  let scrolledTargets: Element[];
  let scrollToSpy: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    scrolledTargets = [];
    scrollToSpy = vi.fn(function mockScrollTo(this: Element, _arg: unknown) {
      scrolledTargets.push(this);
    });
    (Element.prototype as unknown as { scrollTo?: unknown }).scrollTo = scrollToSpy;
  });

  afterEach(() => {
    delete (Element.prototype as unknown as { scrollTo?: unknown }).scrollTo;
  });

  const revealedOf = (dom: HTMLDivElement): string =>
    dom.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-revealed") ?? "(absent)";

  it("1. 收局场景首次就绪：定位过程完成（revealed=true），当前步由真浏览器 e2e 断言在视口内", async () => {
    currentState = closingLiveState();
    const dom = await render();
    await flush(1700); // 校正序列 0/250/500/900/1400ms 全跑完
    expect(dom.querySelector(`[data-lesson-conv-node='${CLOSING_ID}']`)).not.toBeNull();
    expect(revealedOf(dom)).toBe("true");
    // 多轮轮询后定位终态不变（571 不因重渲染重触发）。
    await flush(120);
    await flush(120);
    expect(revealedOf(dom)).toBe("true");
  });

  it("2. 成曲场景同样完成定位（revealed=true）", async () => {
    currentState = finalBriefState();
    const dom = await render();
    await flush(1700);
    expect(dom.querySelector(`[data-lesson-conv-node='${FINAL_ID}']`)).not.toBeNull();
    expect(revealedOf(dom)).toBe("true");
    await flush(120);
    expect(revealedOf(dom)).toBe("true");
  });

  it("3. 定位前用户已手动滚动（wheel）→ 不抢（revealed=skipped-user-scroll）", async () => {
    // 回执挂起：ready 相位先到（节点壳兜底渲染），对齐等待回执落地的窗口内
    // 用户滚动（wheel）→ 回执落地后不得再自动对齐。挂起的所有 enter 调用
    // 一并放行（收局场景当前步 work + 过去节点 review 并发）。
    const pending: Array<(receipt: EnterReceipt) => void> = [];
    api.lessonEnterStep.mockImplementation(
      (stepID: string, mode: string) =>
        new Promise((resolve) => {
          void stepID;
          void mode;
          pending.push(resolve as (receipt: EnterReceipt) => void);
        })
    );
    currentState = closingLiveState();
    const dom = await render();
    await flush(30);
    const host = dom.querySelector("[data-project-thread]");
    expect(host).not.toBeNull();
    host?.dispatchEvent(new Event("wheel"));
    await flush(10);
    expect(revealedOf(dom)).toBe("(absent)");
    for (const resolve of pending.splice(0)) {
      resolve(
        enterReceipt(CLOSING_ID, "work", {
          kind: "closing",
          title: "收局",
          phase: "",
          state: "active"
        })
      );
    }
    await flush(60);
    expect(revealedOf(dom)).toBe("skipped-user-scroll");
    await flush(60);
    expect(revealedOf(dom)).toBe("skipped-user-scroll");
  });

  it("4. 回看（点圆点）语义不变：定位完成后轮询与回看都不再触发自动定位", async () => {
    currentState = closingLiveState();
    const dom = await render();
    await flush(1700);
    expect(revealedOf(dom)).toBe("true");
    const dot = Array.from(dom.querySelectorAll("[data-lesson-conv-dot]"))[0] as HTMLButtonElement | undefined;
    expect(dot).toBeDefined();
    await act(async () => {
      dot?.click();
    });
    await flush(30);
    expect(revealedOf(dom)).toBe("true");
    await flush(60);
    expect(revealedOf(dom)).toBe("true");
  });
});

/* ------------------- 572：圆点摘要卡节选（容器归集） ------------------- */

describe("572 圆点摘要卡节选：final/closing 圆点带真实内容行（jsdom 断言卡片属性，可见性由 CSS）", () => {
  function cardTextOf(dom: HTMLDivElement, labelNeedle: string): string {
    const wraps = Array.from(dom.querySelectorAll(".lesson-conv-dot-wrap"));
    for (const wrap of wraps) {
      const dot = wrap.querySelector(".lesson-conv-dot");
      if ((dot?.getAttribute("aria-label") ?? "").includes(labelNeedle)) {
        return wrap.querySelector("[data-lesson-conv-dot-card]")?.getAttribute("data-lesson-conv-dot-card-text") ?? "";
      }
    }
    return "(card-not-found)";
  }

  it("final_versions 圆点：单版 YuE2 状态行（无偏好/A-B）", async () => {
    currentState = closingLiveState();
    statusReply = readyStatus();
    const dom = await render();
    await flush(60);
    const text = cardTextOf(dom, "YuE2");
    expect(text).toContain("YuE2 成曲已生成");
    expect(text).not.toContain("两版");
    expect(text).not.toContain("偏好");
    await flush(30);
  });

  it("closing 圆点：工程名（未命名时如实行）与保存状态行", async () => {
    currentState = closingLiveState();
    const dom = await render();
    await flush(60);
    const text = cardTextOf(dom, "收局");
    expect(text).toContain("尚未命名");
    expect(text).toContain("尚未保存");
    await flush(30);
  });
});

// FIX-LESSON-REVIEW-ENTRY-1（2026-12-06 用户裁定 B）：已完成环节的显式重做——
// 成曲回看卡内「重做本环节」与轨迹摘要卡「重做这个环节」都走 enter_step redo；
// 点击卡片/刻度仍是回看（review），重做必须点按钮并二次确认。
describe("FIX-LESSON-REVIEW-ENTRY-1 已完成环节重做入口", () => {
  function mouse(type: string, related?: EventTarget | null): MouseEvent {
    return new MouseEvent(type, { bubbles: true, cancelable: true, relatedTarget: related ?? null });
  }

  it("回看成曲卡：重做本环节 → 确认文案 → enter_step redo", async () => {
    currentState = closingLiveState();
    statusReply = readyStatus();
    const dom = await render();
    await flush(60);
    const card = dom.querySelector("[data-lesson-conv-step='final_versions']");
    expect(card).not.toBeNull();
    const redo = card?.querySelector<HTMLElement>("[data-lesson-step-redo]");
    expect(redo).not.toBeNull();
    await act(async () => {
      redo!.dispatchEvent(mouse("click"));
    });
    const confirm = card?.querySelector("[data-lesson-step-redo-confirm]");
    expect(confirm?.textContent).toContain("重做会清掉该步完成记录");
    expect(confirm?.textContent).toContain("后续步骤可能需要重做/重新生成");
    await act(async () => {
      (card?.querySelector("[data-lesson-step-redo-approve]") as HTMLElement).dispatchEvent(mouse("click"));
    });
    await flush(40);
    expect(api.lessonEnterStep).toHaveBeenCalledWith(expect.anything(), FINAL_ID, "redo");
  });

  it("轨迹摘要卡：点击=回看（review）；「重做这个环节」确认后 redo（stopPropagation 不触发回看）", async () => {
    currentState = closingLiveState();
    statusReply = readyStatus();
    const dom = await render();
    await flush(60);
    const dots = Array.from(dom.querySelectorAll<HTMLElement>("[data-lesson-conv-dot]"));
    const finalDot = dots.find((dot) => (dot.getAttribute("aria-label") ?? "").includes("YuE2"));
    expect(finalDot).toBeDefined();
    const wrap = finalDot!.closest("[data-lesson-conv-dot-wrap]") as HTMLElement;
    const card = wrap.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    // 卡片打开态（鼠标移入）。
    await act(async () => {
      finalDot!.dispatchEvent(mouse("mouseover"));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("true");
    expect(card.textContent ?? "").toContain("点击回看 · 重做需点按钮");
    // 点击卡片（非按钮）= 回看：回看标记出现、卡片关闭；不产生课程写。
    await act(async () => {
      card.dispatchEvent(mouse("click"));
    });
    await flush(20);
    expect(dom.querySelector("[data-lesson-conv-review]")).not.toBeNull();
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    // 重新打开，走重做（显式按钮+确认）。
    await act(async () => {
      finalDot!.dispatchEvent(mouse("mouseover"));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("true");
    // 卡内重做按钮在场（s19 done 属可重做）；点击后只进确认（未触发任何 enter_step）。
    const redo = card.querySelector<HTMLElement>("[data-lesson-conv-dot-redo]");
    expect(redo).not.toBeNull();
    const enterCallsBefore = api.lessonEnterStep.mock.calls.length;
    const reviewCallsBefore = api.lessonEnterStep.mock.calls.filter((call) => call[2] === "review").length;
    await act(async () => {
      redo!.dispatchEvent(mouse("click"));
    });
    const confirm = card.querySelector("[data-lesson-conv-dot-redo-confirm]");
    expect(confirm?.textContent).toContain("重做会清掉该步完成记录");
    expect(api.lessonEnterStep.mock.calls.length).toBe(enterCallsBefore);
    // 确认 → redo（不是 review）。
    await act(async () => {
      (card.querySelector("[data-lesson-conv-dot-redo-approve]") as HTMLElement).dispatchEvent(mouse("click"));
    });
    await flush(40);
    expect(api.lessonEnterStep).toHaveBeenCalledWith(expect.anything(), FINAL_ID, "redo");
    expect(api.lessonEnterStep.mock.calls.filter((call) => call[2] === "review").length).toBe(reviewCallsBefore);
  });
});
