// @vitest-environment jsdom
// 534-D6A：会话面容器单测（卡 §五.1：渐进披露 3 例 + 只读回看 2 例），
// 外加选面开关与内容缓存纯函数。纪律：API 全替身、零真实网络；断言只看
// data-lesson-conv-* / 复用组件的 data-lesson-* 锚点；不硬编码轨道/步骤身份。

import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { EnterReceipt, LessonEvent, QuestionPayload, SessionState, StepPhase } from "../types";

const api = vi.hoisted(() => ({
  lessonState: vi.fn(),
  lessonStart: vi.fn(),
  lessonEnterStep: vi.fn(),
  lessonContinue: vi.fn(),
  lessonSubmitAnswer: vi.fn(),
  // 534-D6B1：fallback 相位的嵌入 LessonPanel 走既有 E4 实践提交（同一 lessonApi）。
  lessonSubmitPractice: vi.fn(),
  // 600 LESSON-HINT-RELOAD-1：答错提示只读复显（E5，刷新/重进后恢复）。
  lessonHint: vi.fn(),
  // 537 LEGAME-PERSONA-1：工程级画像读面（问候门数据源；缺省回执=done，即旧工程
  // 缺省语义——问候门不生效，既有断言零变化）。
  lessonPersona: vi.fn(),
  // FIX-PRACTICE-AUDITION-ADVANCE-1：切步/提交/继续前停 answer 返听（幂等替身）。
  lessonAuditionStop: vi.fn(async () => ({ ok: true }))
}));

vi.mock("../lessonApi", async (importOriginal) => {
  const actual = await importOriginal<Record<string, unknown>>();
  return { ...actual, ...api };
});

import {
  LessonConversation,
  lessonSurfaceMode,
  mergeReceiptContent,
  receiptCacheKey,
  loadReceiptCache,
  saveReceiptCache,
  isConversationStepKind,
  isConversationNativeStepKind,
  questionReadOnly,
  type ConversationThreadItem
} from "./LessonConversation";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const UI_STATE = {
  status: "ok",
  project: { project_path: "D:/e2e-mock/lesson-conv-test.vitproj" },
  project_history: { project_path: "D:/e2e-mock/lesson-conv-test.vitproj", project_uuid: "uuid-lesson-conv-test" }
} as never;

const T = {
  a: "2026-11-27T10:00:00.000Z",
  b: "2026-11-27T10:00:01.000Z",
  c: "2026-11-27T10:00:02.000Z",
  d: "2026-11-27T10:00:03.000Z"
};

let container: HTMLDivElement | null = null;
let root: Root | null = null;
let currentState: SessionState;

function steps(rows: Array<[string, "opening" | "knowledge" | "listen_only", "pending" | "active" | "done", StepPhase]>): SessionState["steps"] {
  return rows.map(([stepID, kind, state, phase]) => ({ step_id: stepID, kind, state, phase, attempt: 0 }));
}

function makeState(events: LessonEvent[], stepRows: SessionState["steps"], results: Record<string, string> = {}): SessionState {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: "lesson-conv-test",
    project_uuid: "uuid-lesson-conv-test",
    conversation_id: "",
    steps: stepRows,
    records: Object.entries(results).map(([stepID, result]) => ({
      step_id: stepID,
      kind: "knowledge",
      result: result as never,
      cycle_attempt: 0,
      submission_count: 1,
      redo_count: 0
    })),
    events
  };
}

function openingState(): SessionState {
  return makeState(
    [
      { seq: 1, kind: "lesson_started", at: T.a },
      { seq: 2, kind: "node_entered", step_id: "s0_opening", at: T.a, detail: { phase: "" } }
    ],
    steps([
      ["s0_opening", "opening", "active", ""],
      ["s1", "knowledge", "pending", "teach"],
      ["s2", "knowledge", "pending", "teach"]
    ])
  );
}

function teachState(): SessionState {
  return makeState(
    [
      { seq: 1, kind: "lesson_started", at: T.a },
      { seq: 2, kind: "node_entered", step_id: "s0_opening", at: T.a, detail: { phase: "" } },
      { seq: 3, kind: "node_done", step_id: "s0_opening", at: T.b, detail: { result: "passed" } },
      { seq: 4, kind: "node_entered", step_id: "s1", at: T.b, detail: { phase: "teach" } }
    ],
    steps([
      ["s0_opening", "opening", "done", ""],
      ["s1", "knowledge", "active", "teach"],
      ["s2", "knowledge", "pending", "teach"]
    ])
  );
}

function quizState(): SessionState {
  const state = teachState();
  state.steps[1] = { ...state.steps[1], phase: "main" };
  state.events = [...state.events, { seq: 5, kind: "question_presented", step_id: "s1", at: T.c, detail: { variant: "main", question_id: "q-s1" } }];
  return state;
}

/** 600：答错一次后刷新/重进的服务端权威状态（attempt=1 + attempt_wrong/hint 事件）。 */
function hintState(): SessionState {
  const state = quizState();
  state.steps[1] = { ...state.steps[1], attempt: 1 };
  state.events = [
    ...state.events,
    { seq: 6, kind: "attempt_wrong", step_id: "s1", at: T.d, detail: { attempt: 1, phase: "main", question_id: "q-s1" } },
    { seq: 7, kind: "hint_shown", step_id: "s1", at: T.d, detail: { attempt: 1 } }
  ];
  return state;
}

function doneState(): SessionState {
  const state = quizState();
  state.steps[1] = { ...state.steps[1], state: "done", result: "correct" };
  state.steps[2] = { ...state.steps[2], state: "active" };
  state.events = [
    ...state.events,
    { seq: 6, kind: "node_done", step_id: "s1", at: T.d, detail: { result: "correct" } },
    { seq: 7, kind: "node_entered", step_id: "s2", at: T.d, detail: { phase: "teach" } }
  ];
  return makeState(state.events, state.steps, { s1: "correct" });
}

const QUESTION: QuestionPayload = {
  question_id: "q-s1",
  knowledge_point: "s1",
  type: "choice_listen",
  prompt: "听听开头四个音，它们的音高有变化吗？",
  options: { A: "四个音完全不同", B: "四个音相同（同音反复）" },
  materials: [],
  answer: "B",
  click_ordinals: [],
  phrase_only: false
};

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

function installApi(): void {
  api.lessonState.mockReset();
  api.lessonStart.mockReset();
  api.lessonEnterStep.mockReset();
  api.lessonContinue.mockReset();
  api.lessonSubmitAnswer.mockReset();
  api.lessonSubmitPractice.mockReset();
  api.lessonHint.mockReset();
  api.lessonPersona.mockReset();
  api.lessonPersona.mockResolvedValue({ ok: true, started: false, flow: { stage: "done" } });
  api.lessonState.mockImplementation(async () => ({ ok: true, exists: true, state: currentState }));
  api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: null });
  api.lessonContinue.mockResolvedValue({ ok: true, transition: "phase_advanced" });
  api.lessonSubmitAnswer.mockResolvedValue({ ok: true, outcome: "correct", attempt: 1, result: "correct" });
  api.lessonSubmitPractice.mockResolvedValue({ ok: true, outcome: "retry", judgment: { pass: false, conditions: [] } });
  // 600：默认 hint 回执=可用（具体文案见用例）；各用例按需覆盖。
  api.lessonHint.mockResolvedValue({ ok: true, available: true, hint: "再听一遍开头四个音：它们的音高相同吗？", attempt: 1, step_id: "s1" });
  api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") => {
    if (stepID === "s0_opening") {
      return enterReceipt(stepID, mode, {
        kind: "opening",
        title: "开场讲解",
        teach: { materials: [], text: "欢迎来到旋律写作模拟课，先听一段旋律。" }
      });
    }
    if (stepID === "s1" && mode === "work" && mode === "work") {
      const phase = currentState.steps.find((row) => row.step_id === "s1")?.phase ?? "teach";
      return phase === "main"
        ? enterReceipt(stepID, mode, { title: "知识点1 同音反复", phase: "main", payload: QUESTION })
        : enterReceipt(stepID, mode, {
            title: "知识点1 同音反复",
            phase: "teach",
            teach: {
              materials: [],
              text: "同音反复：同一个音连续出现，音高保持不变。",
              points: ["先听开头四个音", "注意音高有没有变化"]
            }
          });
    }
    if (stepID === "s1") {
      return enterReceipt(stepID, mode, {
        title: "知识点1 同音反复",
        phase: "main",
        state: "done",
        payload: QUESTION
      });
    }
    return enterReceipt(stepID, mode, {
      title: "知识点2 级进",
      phase: "teach",
      teach: { materials: [], text: "级进：音高一步一步地移动。" }
    });
  });
}

async function flush(ms = 30): Promise<void> {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, ms));
  });
}

async function render(thread: ConversationThreadItem[] = [], onSend?: (text: string) => void): Promise<HTMLDivElement> {
  // 537：同测试二次 render 前先卸载旧 root——泄漏的挂载会带着轮询活过 teardown
  // （mockReset 后 mock 返回 undefined → setState 落在拆除后的环境上）。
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
  root = createRoot(container);
  await act(async () => {
    root?.render(
      <LessonConversation conversationUIState={UI_STATE} contextPath="D:/e2e-mock/lesson-conv-test.vitproj" thread={thread} pollIntervalMs={5} onSend={onSend} />
    );
  });
  await flush();
  return container;
}

beforeEach(() => {
  installApi();
  window.sessionStorage.clear();
  currentState = openingState();
});

afterEach(async () => {
  // 537：先排空在飞轮询 promise（persona/readonly 轮询链），再卸载——卸载后
  // 组件仍以 aliveRef 守卫兜底，但 drain 保证 teardown 前无未落地 setState。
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

/* ------------------------- 选面开关 / 纯函数 ------------------------- */

describe("lessonSurfaceMode：缺省对话面（534-D6B S3 默认开），显式 panel=kill switch", () => {
  it("缺省（无参数/无存储/其它值）=conversation；?lessonSurface=panel 与 storage panel 显式回退", () => {
    expect(lessonSurfaceMode("", null)).toBe("conversation");
    expect(lessonSurfaceMode("?surface=project", null)).toBe("conversation");
    expect(lessonSurfaceMode("?lessonSurface=panel", null)).toBe("panel");
    const storagePanel: Pick<Storage, "getItem"> = { getItem: (key) => (key === "vit.lessonSurface" ? "panel" : null) };
    expect(lessonSurfaceMode("", storagePanel)).toBe("panel");
    expect(lessonSurfaceMode("?other=1&lessonSurface=PANEL", storagePanel)).toBe("panel");
  });

  it("优先级 URL > storage；显式 conversation 仍开；读取抛错=缺省对话面（URL 可用仍按 URL）", () => {
    const storagePanel: Pick<Storage, "getItem"> = { getItem: (key) => (key === "vit.lessonSurface" ? "panel" : null) };
    const storageConv: Pick<Storage, "getItem"> = { getItem: (key) => (key === "vit.lessonSurface" ? "conversation" : null) };
    expect(lessonSurfaceMode("?lessonSurface=panel", storageConv)).toBe("panel");
    expect(lessonSurfaceMode("?lessonSurface=conversation", storagePanel)).toBe("conversation");
    expect(lessonSurfaceMode("", storageConv)).toBe("conversation");
    const broken: Pick<Storage, "getItem"> = {
      getItem: () => {
        throw new Error("storage blocked");
      }
    };
    expect(lessonSurfaceMode("", broken)).toBe("conversation");
    expect(lessonSurfaceMode("?lessonSurface=panel", broken)).toBe("panel");
  });
});

describe("内容缓存与只读判定（纯函数）", () => {
  it("receiptCacheKey 含 project_uuid + lesson_id；缓存读写往返；脏数据=空", () => {
    const key = receiptCacheKey("uuid-x", "lesson-y");
    expect(key).toContain("uuid-x");
    expect(key).toContain("lesson-y");
    const receipt = enterReceipt("s1", "review", { payload: QUESTION });
    saveReceiptCache(key, { s1: receipt });
    expect(loadReceiptCache(key).s1?.payload?.question_id).toBe("q-s1");
    window.sessionStorage.setItem(key, "{not json");
    expect(loadReceiptCache(key)).toEqual({});
  });

  it("mergeReceiptContent：review 回执缺 teach 时保留 teach 相位讲稿；payload/opener 同理", () => {
    const teachReceipt = enterReceipt("s1", "work", {
      title: "同音反复",
      phase: "teach",
      opener: "先听开头四个音。",
      teach: { materials: [], text: "讲稿" }
    });
    const reviewReceipt = enterReceipt("s1", "review", { title: "同音反复", phase: "main", payload: QUESTION });
    const merged = mergeReceiptContent(teachReceipt, reviewReceipt);
    expect(merged.teach?.text).toBe("讲稿");
    expect(merged.payload?.question_id).toBe("q-s1");
    expect(merged.opener).toBe("先听开头四个音。");
    expect(merged.step.phase).toBe("main");
  });

  it("isConversationStepKind / questionReadOnly：只读=非当前步或已 done", () => {
    expect(isConversationStepKind("opening")).toBe(true);
    expect(isConversationStepKind("knowledge")).toBe(true);
    expect(isConversationStepKind("practice1_form")).toBe(false);
    expect(questionReadOnly("s1", "s2", { state: "done" })).toBe(true);
    expect(questionReadOnly("s1", "s2", { state: "active" })).toBe(true);
    expect(questionReadOnly("s2", "s2", { state: "active" })).toBe(false);
    expect(questionReadOnly("s2", "s2", { state: "done" })).toBe(true);
  });
});

/* --------------------------- 渐进披露 3 例 --------------------------- */

describe("渐进披露：只渲染 state.events 已发生的内容", () => {
  it("1. 初始只有开场节点：无未来标题、无灰色占位、无总步数/步骤列表", async () => {
    const dom = await render();
    expect(dom.querySelectorAll("[data-lesson-conv-node]")).toHaveLength(1);
    expect(dom.querySelector("[data-lesson-conv-node='s0_opening']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-node='s1']")).toBeNull();
    expect(dom.querySelector("[data-lesson-conv-node='s2']")).toBeNull();
    expect(dom.querySelector("[data-lesson-conv-dot]")?.getAttribute("data-lesson-conv-dot-kind")).toBe("node");
    const text = dom.textContent ?? "";
    expect(text).not.toContain("同音反复");
    expect(text).not.toContain("级进");
    expect(text).not.toContain("第 1/");
  });

  it("2. 节点只在 node_entered 事件到达后出现（state.steps 已 active 也不算）", async () => {
    const dom = await render();
    // 服务端已把 s1 置 active，但事件表还没 node_entered s1 → 不出现。
    currentState = makeState(openingState().events, steps([
      ["s0_opening", "opening", "done", ""],
      ["s1", "knowledge", "active", "teach"],
      ["s2", "knowledge", "pending", "teach"]
    ]));
    await flush();
    expect(dom.querySelector("[data-lesson-conv-node='s1']")).toBeNull();
    // 节点事件到达后才出现（内容只来自 enter_step 回执）。
    currentState = teachState();
    await flush();
    expect(dom.querySelector("[data-lesson-conv-node='s1']")).not.toBeNull();
    expect(dom.textContent ?? "").toContain("同音反复");
  });

  it("3. 题目控件只在 question_presented 事件后出现，且恰好一个可提交实例", async () => {
    const dom = await render();
    currentState = teachState();
    await flush();
    expect(dom.querySelector("[data-lesson-conv-node='s1']")).not.toBeNull();
    expect(dom.querySelectorAll("[data-lesson-question]")).toHaveLength(0);
    expect(dom.querySelector("[data-lesson-conv-start-quiz]")).not.toBeNull();
    // 相位已 main 但事件未到 → 仍不出题。
    const phaseOnly = teachState();
    phaseOnly.steps[1] = { ...phaseOnly.steps[1], phase: "main" };
    currentState = phaseOnly;
    await flush();
    expect(dom.querySelectorAll("[data-lesson-question]")).toHaveLength(0);
    // 事件到达 → 恰好一个题目控件。
    currentState = quizState();
    await flush();
    expect(dom.querySelectorAll("[data-lesson-question]")).toHaveLength(1);
    expect(dom.querySelector("[data-lesson-question]")?.getAttribute("data-lesson-question-type")).toBe("choice_listen");
    // 答案面不进 DOM（P5 纪律沿用）。
    expect(dom.textContent ?? "").not.toContain("正确答案");
  });
});

/* --------------------------- 只读回看 2 例 --------------------------- */

describe("回看只读：历史节点只经 review 只读回执重建，不写课程状态", () => {
  async function mountMidLesson(): Promise<HTMLDivElement> {
    // 模拟重载：s1 已完成、s2 是当前步；s1 的内容只能经 review 回执重建。
    currentState = doneState();
    return render();
  }

  it("1. 过去节点经 enter_step(review) 重建；已提交题目只读显示当时结果", async () => {
    const dom = await mountMidLesson();
    await flush();
    const reviewCall = api.lessonEnterStep.mock.calls.find((call) => call[1] === "s1" && call[2] === "review");
    expect(reviewCall).toBeDefined();
    const workCallsForDoneStep = api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s1" && call[2] === "work");
    expect(workCallsForDoneStep).toHaveLength(0);
    expect(api.lessonContinue).not.toHaveBeenCalled();
    expect(api.lessonSubmitAnswer).not.toHaveBeenCalled();
    expect(dom.querySelector("[data-lesson-conv-readonly='true'][data-lesson-conv-question-step='s1']")).not.toBeNull();
    expect(dom.querySelectorAll("[data-lesson-question]")).toHaveLength(1);
    expect(dom.querySelector("[data-lesson-conv-question-result]")?.getAttribute("data-lesson-conv-question-result")).toBe("correct");
    // 当前步 s2 只经 work 回执。
    expect(dom.querySelector("[data-lesson-conv-node='s2']")).not.toBeNull();
  });

  it("2. 点回看圆点只加外圈/回看标记，不改 state.steps、不推进、当前进度点仍在 s2", async () => {
    const dom = await mountMidLesson();
    await flush();
    const reviewCallCount = api.lessonEnterStep.mock.calls.length;
    const before = JSON.stringify(currentState.steps);
    const s1Dot = Array.from(dom.querySelectorAll<HTMLButtonElement>("[data-lesson-conv-dot]")).find((button) =>
      (button.getAttribute("aria-label") ?? "").includes("同音反复")
    );
    expect(s1Dot).toBeDefined();
    await act(async () => {
      s1Dot?.click();
    });
    await flush();
    expect(dom.querySelector("[data-lesson-conv-review]")).not.toBeNull();
    expect(s1Dot?.getAttribute("data-lesson-conv-dot-reviewing")).toBe("true");
    const currentDots = dom.querySelectorAll("[data-lesson-conv-dot-current='true']");
    expect(currentDots).toHaveLength(1);
    expect(currentDots[0]?.getAttribute("aria-label") ?? "").toContain("级进");
    // 回看不触碰课程写面：state.steps 逐字节不变，且没有新增任何 enter_step 请求。
    expect(JSON.stringify(currentState.steps)).toBe(before);
    expect(api.lessonEnterStep.mock.calls.length).toBe(reviewCallCount);
    expect(api.lessonContinue).not.toHaveBeenCalled();
    expect(api.lessonSubmitAnswer).not.toHaveBeenCalled();
  });
});

/* ------------------------------ 会话面消息 ------------------------------ */

describe("消息流：thread 消息进入同一时间轴", () => {
  it("有 at 的对话消息按时间合并进流内（data-lesson-conv-message 在场）", async () => {
    const dom = await render([
      { kind: "message", id: "m-user-1", author: "user", text: "同音反复是什么意思？", at: Date.parse(T.b) - 500 },
      { kind: "message", id: "m-vit-1", author: "vit", text: "同一个音连续出现。", at: Date.parse(T.b) - 400 }
    ]);
    await flush();
    const lines = dom.querySelectorAll("[data-lesson-conv-message]");
    expect(lines.length).toBeGreaterThanOrEqual(2);
    expect(dom.textContent ?? "").toContain("同音反复是什么意思？");
  });
});

/* ------------------- 534-D6B1-RAIL-2：轨迹条摘要（容器生成） ------------------- */

describe("RAIL-2 轨迹条摘要：容器生成标题+截断正文，不出现内部 ID", () => {
  it("节点卡片标题取 step.title、正文取 teach.text 首句；消息卡片标题「你」/「Vit」", async () => {
    currentState = teachState();
    const dom = await render([
      { kind: "message", id: "m-user-1", author: "user", text: "同音反复是什么意思？", at: Date.parse(T.b) + 500 },
      { kind: "message", id: "m-vit-1", author: "vit", text: "同一个音连续出现。", at: Date.parse(T.b) + 600 }
    ]);
    await flush();
    const cards = Array.from(dom.querySelectorAll("[data-lesson-conv-dot-card]"));
    expect(cards.length).toBeGreaterThanOrEqual(4);
    const titleOf = (card: Element) => card.getAttribute("data-lesson-conv-dot-card-title") ?? "";
    const textOf = (card: Element) => card.getAttribute("data-lesson-conv-dot-card-text") ?? "";
    // 节点摘要 = enter_step 回执的 step.title + teach.text 首句（截断 80 字）。
    const nodeCard = cards.find((card) => titleOf(card).includes("同音反复"));
    expect(nodeCard).toBeDefined();
    expect(titleOf(nodeCard as Element)).toBe("知识点1 同音反复");
    expect(textOf(nodeCard as Element)).toBe("同音反复：同一个音连续出现，音高保持不变。");
    // 消息摘要：标题「你」/「Vit」，正文来自 item.text。
    expect(cards.map(titleOf)).toContain("你");
    expect(cards.map(titleOf)).toContain("Vit");
    const userCard = cards.find((card) => titleOf(card) === "你");
    expect(textOf(userCard as Element)).toBe("同音反复是什么意思？");
    // 摘要卡不承载内部 ID / step_id / 资产 ID。
    for (const card of cards) {
      const summary = `${titleOf(card)} ${textOf(card)}`;
      expect(summary).not.toMatch(/step_id|s\d+_|dot:|asset_/);
    }
  });
});

/* -------------------- 呈现纪律：Vit 说话，不带面板 Chrome -------------------- */

describe("讲稿呈现：第一人称正文/要点不呈现在会话面/附件，无面板栏目标签", () => {
  it("conversation variant 不渲染听点/常见错误栏目，要点列表整块不呈现（LESSON-LLM-OPENER-1 用户反馈），节点标题只进 aria-label", async () => {
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") =>
      enterReceipt(stepID, mode, {
        kind: "opening",
        title: "开场讲解",
        teach: {
          materials: [],
          text: "欢迎来到旋律写作模拟课，我们先听一段。",
          points: ["先听", "别急着回答", "留意开头四个音", "第四条不应出现"],
          listening_focus: "开头四个音的音高有没有变化",
          common_mistakes: ["把同音反复听成级进"],
          check_question: "你听到了什么？"
        }
      })
    );
    const dom = await render();
    await flush();
    expect(dom.querySelector("[data-lesson-teach-focus]")).toBeNull();
    expect(dom.querySelector("[data-lesson-teach-mistakes]")).toBeNull();
    expect(dom.querySelector("[data-lesson-teach-check]")).toBeNull();
    // 用户反馈「要点列表生硬」：会话面一律不呈现要点（面板分支不变）。
    expect(dom.querySelector("[data-lesson-teach-points]")).toBeNull();
    expect(dom.textContent ?? "").not.toContain("听点");
    expect(dom.textContent ?? "").not.toContain("常见错误");
    // 节点标题只在无障碍名里，不在可见正文。
    const node = dom.querySelector("[data-lesson-conv-node='s0_opening']");
    expect(node?.getAttribute("aria-label")).toBe("开场讲解");
    expect(node?.textContent ?? "").not.toContain("开场讲解");
    expect(dom.textContent ?? "").toContain("欢迎来到旋律写作模拟课");
  });
});

/* --------------- 534-D6B S4a：listen_only 赏析步原生呈现 --------------- */

describe("listen_only 赏析步：同知识点进消息流，无测验按钮（534-D6B S4a）", () => {
  const LISTEN_TEACH_TEXT = "这一段我们整体欣赏：两个乐句一问一答，结尾落回主音。";

  /** listen_only 入流后的状态；listenDone=true 时它已完成、s2 成当前步。 */
  function listenState(listenDone: boolean): SessionState {
    return makeState(
      [
        { seq: 1, kind: "lesson_started", at: T.a },
        { seq: 2, kind: "node_entered", step_id: "s0_opening", at: T.a, detail: { phase: "" } },
        { seq: 3, kind: "node_done", step_id: "s0_opening", at: T.b, detail: { result: "passed" } },
        { seq: 4, kind: "node_entered", step_id: "s1", at: T.b, detail: { phase: "teach" } },
        { seq: 5, kind: "node_done", step_id: "s1", at: T.c, detail: { result: "correct" } },
        { seq: 6, kind: "node_entered", step_id: "s12_listen", at: T.c, detail: { phase: "" } },
        ...(listenDone
          ? [
              { seq: 7, kind: "node_done", step_id: "s12_listen", at: T.d, detail: { result: "passed" } },
              { seq: 8, kind: "node_entered", step_id: "s2", at: T.d, detail: { phase: "teach" } }
            ]
          : [])
      ],
      steps([
        ["s0_opening", "opening", "done", ""],
        ["s1", "knowledge", "done", "main"],
        ["s12_listen", "listen_only", listenDone ? "done" : "active", ""],
        ["s2", "knowledge", listenDone ? "active" : "pending", "teach"]
      ]),
      { s1: "correct" }
    );
  }

  async function mountListenCurrent(): Promise<HTMLDivElement> {
    currentState = listenState(false);
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") => {
      if (stepID === "s12_listen") {
        return enterReceipt(stepID, mode, {
          kind: "listen_only",
          title: "板块四赏析（只讲不设题）",
          teach: { materials: [], text: LISTEN_TEACH_TEXT }
        });
      }
      if (stepID === "s0_opening") {
        return enterReceipt(stepID, mode, {
          kind: "opening",
          state: "done",
          title: "开场讲解",
          teach: { materials: [], text: "欢迎来到旋律写作模拟课。" }
        });
      }
      return enterReceipt(stepID, mode, {
        title: "知识点2 级进",
        phase: "teach",
        teach: { materials: [], text: "级进：音高一步一步地移动。" }
      });
    });
    return render();
  }

  it("纯函数：isConversationNativeStepKind 收录 listen_only；practice 不收录（S4b 前仍 fallback）", () => {
    expect(isConversationNativeStepKind("listen_only")).toBe(true);
    expect(isConversationNativeStepKind("practice1_form")).toBe(false);
    expect(isConversationNativeStepKind("opening")).toBe(true);
    expect(isConversationNativeStepKind("knowledge")).toBe(true);
    expect(isConversationNativeStepKind("final_versions")).toBe(true);
    expect(isConversationNativeStepKind("closing")).toBe(true);
  });

  it("1. 当前步=listen_only：ready 相位（不再 fallback）、讲稿入流、无测验按钮/无题目、有「继续」推进钮", async () => {
    const dom = await mountListenCurrent();
    await flush();
    // 相位：listen_only 原生呈现，不再落 fallback（fallback 分支本体不动，S4b 收口）。
    expect(dom.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-phase")).toBe("ready");
    expect(dom.querySelector("[data-lesson-conv-phase='fallback']")).toBeNull();
    // 节点消息入流：kind 锚 + 讲稿正文（与知识点同构的第一人称呈现）。
    const node = dom.querySelector("[data-lesson-conv-node='s12_listen']");
    expect(node).not.toBeNull();
    expect(node?.getAttribute("data-lesson-conv-node-kind")).toBe("listen_only");
    expect(node?.textContent ?? "").toContain("整体欣赏");
    // work 回执恰好一次（当前步数据源；fallback 语义下不会拉）。
    const workCalls = api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s12_listen" && call[2] === "work");
    expect(workCalls).toHaveLength(1);
    // 无测验按钮、无「进入测验」类入口、无题目控件。
    expect(dom.querySelectorAll("[data-lesson-conv-start-quiz]")).toHaveLength(0);
    expect(dom.querySelectorAll("[data-lesson-question]")).toHaveLength(0);
    // 有「继续」推进钮（引擎 T2/T7：listen_only continue = node_done，与 opening 同构）。
    expect(dom.querySelector("[data-lesson-conv-continue-listen]")).not.toBeNull();
  });

  it("1b. 点「继续」走既有 E7 continue（不另造推进通道）", async () => {
    const dom = await mountListenCurrent();
    await flush();
    expect(api.lessonContinue).not.toHaveBeenCalled();
    await act(async () => {
      (dom.querySelector("[data-lesson-conv-continue-listen]") as HTMLButtonElement | null)?.click();
    });
    await flush();
    expect(api.lessonContinue).toHaveBeenCalledTimes(1);
    expect(api.lessonSubmitAnswer).not.toHaveBeenCalled();
  });

  it("2. listen_only 过去节点：经 review 回执重建、无推进钮/测验钮、点圆点回看零课程写", async () => {
    currentState = listenState(true);
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") => {
      if (stepID === "s12_listen") {
        return enterReceipt(stepID, mode, {
          kind: "listen_only",
          state: "done",
          title: "板块四赏析（只讲不设题）",
          teach: { materials: [], text: LISTEN_TEACH_TEXT }
        });
      }
      if (stepID === "s0_opening") {
        return enterReceipt(stepID, mode, {
          kind: "opening",
          state: "done",
          title: "开场讲解",
          teach: { materials: [], text: "欢迎来到旋律写作模拟课。" }
        });
      }
      return enterReceipt(stepID, mode, {
        title: "知识点2 级进",
        phase: "teach",
        teach: { materials: [], text: "级进：音高一步一步地移动。" }
      });
    });
    const dom = await render();
    await flush();
    // 过去节点经 review 回执重建（与知识点步同路），讲稿在场。
    const reviewCall = api.lessonEnterStep.mock.calls.find((call) => call[1] === "s12_listen" && call[2] === "review");
    expect(reviewCall).toBeDefined();
    const workCalls = api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s12_listen" && call[2] === "work");
    expect(workCalls).toHaveLength(0);
    const node = dom.querySelector("[data-lesson-conv-node='s12_listen']");
    expect(node).not.toBeNull();
    expect(node?.textContent ?? "").toContain("整体欣赏");
    // 只读：无任何推进/测验按钮。
    expect(node?.querySelector("[data-lesson-conv-continue-listen]")).toBeNull();
    expect(node?.querySelector("[data-lesson-conv-start-quiz]")).toBeNull();
    // 点圆点回看：标记在场、当前进度点仍在 s2、课程状态逐字节不变。
    const before = JSON.stringify(currentState.steps);
    const reviewCount = api.lessonEnterStep.mock.calls.length;
    const dot = Array.from(dom.querySelectorAll<HTMLButtonElement>("[data-lesson-conv-dot]")).find((button) =>
      (button.getAttribute("aria-label") ?? "").includes("赏析")
    );
    expect(dot).toBeDefined();
    await act(async () => {
      dot?.click();
    });
    await flush();
    expect(dom.querySelector("[data-lesson-conv-review]")).not.toBeNull();
    const currentDots = dom.querySelectorAll("[data-lesson-conv-dot-current='true']");
    expect(currentDots).toHaveLength(1);
    expect(currentDots[0]?.getAttribute("aria-label") ?? "").toContain("级进");
    expect(JSON.stringify(currentState.steps)).toBe(before);
    expect(api.lessonEnterStep.mock.calls.length).toBe(reviewCount);
    expect(api.lessonContinue).not.toHaveBeenCalled();
  });

  it("3. 渐进披露：listen_only 未发生（无 node_entered）时不出现在 DOM", async () => {
    currentState = openingState();
    // roster 在册但事件未发生（引擎已声明该步，渐进披露不得提前呈现）。
    currentState.steps = [
      ...currentState.steps,
      { step_id: "s12_listen", kind: "listen_only", state: "pending", phase: "", attempt: 0 } as SessionState["steps"][number]
    ];
    const dom = await render();
    await flush();
    expect(dom.querySelector("[data-lesson-conv-node='s12_listen']")).toBeNull();
    expect(dom.textContent ?? "").not.toContain("板块四赏析");
  });
});

/* ---------------- LESSON-LLM-OPENER-1（C 层）：现场开场白呈现 ---------------- */

describe("LLM 现场开场白：有 opener 优先显示且不重复讲稿正文", () => {
  const OPENER = "先听开头四个音，比较它们的音高有没有变化。";

  it("有 opener 时渲染 [data-lesson-conv-opener]；teach.text 不重复；要点列表不呈现；谱例/试听照旧", async () => {
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") =>
      enterReceipt(stepID, mode, {
        kind: "opening",
        title: "开场讲解",
        opener: OPENER,
        teach: {
          materials: [],
          text: "欢迎来到旋律写作模拟课，我们先听一段。",
          points: ["先听", "留意开头四个音"]
        }
      })
    );
    const dom = await render();
    await flush();
    const opener = dom.querySelector("[data-lesson-conv-opener]");
    expect(opener?.textContent).toBe(OPENER);
    expect(opener?.getAttribute("class")).toContain("lesson-conv-speech");
    // teach.text 不重复出现（opener 顶替第一人称正文），要点列表不呈现。
    expect(dom.textContent ?? "").not.toContain("欢迎来到旋律写作模拟课，我们先听一段。");
    expect(dom.querySelector("[data-lesson-teach-text]")).toBeNull();
    expect(dom.querySelector("[data-lesson-teach-points]")).toBeNull();
    // 讲稿卡附件容器仍在（opener 只压正文/要点，不吞材料面）。
    expect(dom.querySelector("[data-lesson-conv-node='s0_opening']")).not.toBeNull();
  });

  it("无 opener 时逐字维持旧渲染：无 opener 锚点、teach.text 在、要点列表仍不呈现", async () => {
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") =>
      enterReceipt(stepID, mode, {
        kind: "opening",
        title: "开场讲解",
        teach: {
          materials: [],
          text: "欢迎来到旋律写作模拟课，我们先听一段。",
          points: ["先听", "留意开头四个音"]
        }
      })
    );
    const dom = await render();
    await flush();
    expect(dom.querySelector("[data-lesson-conv-opener]")).toBeNull();
    expect(dom.querySelector("[data-lesson-teach-text]")?.textContent).toBe("欢迎来到旋律写作模拟课，我们先听一段。");
    expect(dom.querySelector("[data-lesson-teach-points]")).toBeNull();
  });
});

/* ---------------- 534-D6B1 fallback：时间轴 + 流尾嵌入面板 ---------------- */

describe("fallback（当前步=practice）：时间轴保留 + 流尾 chrome=none 面板，无接缝文案", () => {
  const PRACTICE_ID = "s13_form_free_curve";

  function practiceState(): SessionState {
    return makeState(
      [
        { seq: 1, kind: "lesson_started", at: T.a },
        { seq: 2, kind: "node_entered", step_id: "s0_opening", at: T.a, detail: { phase: "" } },
        { seq: 3, kind: "node_done", step_id: "s0_opening", at: T.b, detail: { result: "passed" } },
        { seq: 4, kind: "node_entered", step_id: "s1", at: T.b, detail: { phase: "teach" } },
        { seq: 5, kind: "question_presented", step_id: "s1", at: T.b, detail: { variant: "main", question_id: "q-s1" } },
        { seq: 6, kind: "node_done", step_id: "s1", at: T.b, detail: { result: "correct" } },
        { seq: 7, kind: "node_entered", step_id: PRACTICE_ID, at: T.c, detail: { phase: "rhythm" } }
      ],
      [
        { step_id: "s0_opening", kind: "opening", state: "done", phase: "", attempt: 0 },
        { step_id: "s1", kind: "knowledge", state: "done", phase: "main", attempt: 0, result: "correct" },
        { step_id: PRACTICE_ID, kind: "practice1_form", state: "active", phase: "rhythm", attempt: 0 }
      ],
      { s1: "correct" }
    );
  }

  function installFallbackApi(): void {
    api.lessonState.mockImplementation(async () => ({ ok: true, exists: true, state: currentState }));
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: {
        lesson_id: "lesson-conv-test",
        project_uuid: "uuid-lesson-conv-test",
        current_step_id: PRACTICE_ID,
        completed: false,
        steps: [
          { step_id: "s0_opening", kind: "opening", title: "开场讲解", state: "done", phase: "", attempt: 0 },
          { step_id: "s1", kind: "knowledge", title: "知识点1 同音反复", state: "done", phase: "main", attempt: 0, result: "correct" },
          { step_id: PRACTICE_ID, kind: "practice1_form", title: "实践一 自由曲线", state: "active", phase: "rhythm", attempt: 0 }
        ]
      },
      preset: null
    });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review") => {
      if (stepID === PRACTICE_ID) {
        return enterReceipt(stepID, mode, { kind: "practice1_form", title: "实践一 自由曲线", phase: "rhythm" });
      }
      if (stepID === "s1") {
        return enterReceipt(stepID, mode, { title: "知识点1 同音反复", phase: "main", payload: QUESTION });
      }
      return enterReceipt(stepID, mode, {
        kind: "opening",
        title: "开场讲解",
        teach: { materials: [], text: "欢迎来到旋律写作模拟课。" }
      });
    });
    api.lessonSubmitPractice.mockResolvedValue({
      ok: true,
      outcome: "retry",
      snapshot: { snapshot_id: "snap-1", seq: 1, step_id: PRACTICE_ID, phase: "rhythm", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
      judgment: { pass: false, conditions: [{ id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" }] }
    });
  }

  async function waitFor(condition: () => boolean, label: string): Promise<void> {
    const deadline = Date.now() + 3000;
    while (Date.now() < deadline) {
      if (condition()) return;
      await flush(10);
    }
    throw new Error(`等待超时：${label}`);
  }

  beforeEach(() => {
    currentState = practiceState();
    installFallbackApi();
  });

  it("时间轴/圆点列保留、流尾嵌入面板在场；标题/入口卡/步骤导航不在 DOM，接缝文案已删", async () => {
    const dom = await render();
    expect(dom.querySelector("[data-lesson-conv-phase='fallback']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-fallback-step]")?.getAttribute("data-lesson-conv-fallback-step")).toBe(PRACTICE_ID);
    // 可见接缝文案已删除（锚点保留供断言）。
    expect(dom.querySelector("[data-lesson-conv-fallback-note]")).toBeNull();
    expect(dom.textContent ?? "").not.toContain("回到课程面板");
    // 时间轴节点与圆点列仍在卷（≥1；历史节点不因 fallback 消失）。
    expect(dom.querySelectorAll("[data-lesson-conv-node]").length).toBeGreaterThanOrEqual(1);
    expect(dom.querySelectorAll("[data-lesson-conv-dot]").length).toBeGreaterThanOrEqual(1);
    // 嵌入面板就绪且无 chrome：标题/入口卡/步骤导航都不渲染。
    await waitFor(() => dom.querySelector("[data-lesson-panel][data-lesson-phase='ready']") !== null, "嵌入面板就绪");
    expect(dom.querySelector("[data-lesson-panel]")?.getAttribute("data-lesson-panel-chrome")).toBe("none");
    expect(dom.querySelector("[data-lesson-header]")).toBeNull();
    expect(dom.querySelector("[data-lesson-entry]")).toBeNull();
    expect(dom.querySelector("[data-lesson-step-nav]")).toBeNull();
    // 当前步正文与动作在场（实践编辑器 + 提交钮）。
    expect(dom.querySelector("[data-lesson-practice-editor-present='true']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-submit-practice='rhythm']")).not.toBeNull();
  });

  it("嵌入面板实践可提交：既有 E4 回执的条件白话在流尾面板内呈现", async () => {
    const dom = await render();
    await waitFor(() => dom.querySelector("[data-lesson-submit-practice='rhythm']") !== null, "实践提交钮");
    await act(async () => {
      (dom.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLButtonElement).click();
    });
    await flush(20);
    expect(api.lessonSubmitPractice).toHaveBeenCalled();
    expect(dom.querySelector("[data-lesson-condition-pass='false']")?.textContent ?? "").toContain("7.5");
  });
});

/* --------------------- 537 人设前置对话（问候门） --------------------- */

describe("537 人设前置对话：问候门 + 程序执法呈现", () => {
  function personaReceipt(stage: string, askedText = "", overrides: Record<string, unknown> = {}) {
    return {
      ok: true,
      started: false,
      persona: { user_address: "你", vit_address: "Vit", persona_text: "", status: "default" },
      flow: { stage, asked_text: askedText, asked_kind: "", asked_count: 0 },
      ...overrides
    };
  }

  async function until(condition: () => boolean, label: string): Promise<void> {
    const deadline = Date.now() + 3000;
    while (Date.now() < deadline) {
      if (condition()) {
        // 条件达成后再 act 收敛一轮：轮询 promise 落地、scheduler 清空，
        // 避免 teardown 后 setState（vitest 报 unhandled）。
        await flush(10);
        return;
      }
      await flush(10);
    }
    throw new Error(`等待超时：${label}`);
  }

  it("问候门：无会话且流程未完结 → persona 相位问候在场，零课程调用（进度只启动一次的前置）", async () => {
    api.lessonState.mockImplementation(async () => ({ ok: true, exists: false }));
    api.lessonPersona.mockResolvedValue(personaReceipt("greeting"));
    const dom = await render();
    expect(dom.querySelector("[data-lesson-conv-phase='persona']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-greeting]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-start-direct]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conv-chat-first]")).not.toBeNull();
    // 问候与人设属于工程前置对话：不启动首节点、不取节点回执。
    expect(api.lessonStart).not.toHaveBeenCalled();
    expect(api.lessonEnterStep).not.toHaveBeenCalled();
    await flush(30); // 轮询 promise 收敛后再拆环境
  });

  it("直接开始/先聊两句 经 onSend 走工程对话（本面不自行推进、不自行 start）", async () => {
    api.lessonState.mockImplementation(async () => ({ ok: true, exists: false }));
    api.lessonPersona.mockResolvedValue(personaReceipt("greeting"));
    const onSend = vi.fn();
    const dom = await render([], onSend);
    await act(async () => {
      (dom.querySelector("[data-lesson-conv-chat-first]") as HTMLButtonElement).click();
    });
    expect(onSend).toHaveBeenCalledWith("先聊两句");
    await act(async () => {
      (dom.querySelector("[data-lesson-conv-start-direct]") as HTMLButtonElement).click();
    });
    expect(onSend).toHaveBeenCalledWith("直接开始");
    expect(api.lessonStart).not.toHaveBeenCalled();
    await flush(30); // 轮询 promise 收敛后再拆环境
  });

  it("已发问题复用（asked_text）+ 跳过钮；线程已含同文本时去重不重复渲染", async () => {
    api.lessonState.mockImplementation(async () => ({ ok: true, exists: false }));
    const asked = "先自我介绍一下：我叫Vit，你也可以给我起个名字。我怎么称呼你？";
    api.lessonPersona.mockResolvedValue(personaReceipt("q_name", asked, { flow: { stage: "q_name", asked_text: asked, asked_kind: "name", asked_count: 1 } }));
    const onSend = vi.fn();
    const dom = await render([], onSend);
    const askedItem = dom.querySelector("[data-lesson-conv-persona-asked]");
    expect(askedItem).not.toBeNull();
    expect(askedItem?.getAttribute("data-lesson-conv-persona-text")).toBe(asked);
    expect(dom.querySelector("[data-lesson-conv-persona-skip]")).not.toBeNull();
    await act(async () => {
      (dom.querySelector("[data-lesson-conv-persona-skip]") as HTMLButtonElement).click();
    });
    expect(onSend).toHaveBeenCalledWith("跳过");
    // 线程已含同文本（chat 拦截回复在场）→ 不重复渲染已发问题项。
    const dom2 = await render([{ kind: "message", id: "m1", author: "vit", text: asked }], onSend);
    expect(dom2.querySelector("[data-lesson-conv-persona-asked]")).toBeNull();
    expect(dom2.textContent ?? "").toContain(asked); // 文本仍经线程消息呈现（单处）
    await flush(30); // 轮询 promise 收敛后再拆环境
  });

  it("流程完结（轮询到 done）→ 恰好一次进入既有开始序列（进度只启动一次）", async () => {
    let stateCalls = 0;
    api.lessonState.mockImplementation(async () => {
      stateCalls += 1;
      if (stateCalls <= 2) return { ok: true, exists: false };
      return { ok: true, exists: true, state: currentState };
    });
    let personaCalls = 0;
    api.lessonPersona.mockImplementation(async () => {
      personaCalls += 1;
      return personaCalls === 1 ? personaReceipt("greeting") : personaReceipt("done");
    });
    const dom = await render();
    await until(() => (dom.querySelector("[data-lesson-conv-phase='ready']") ?? null) !== null, "开始序列完成");
    expect(api.lessonStart).toHaveBeenCalledTimes(1);
    expect(dom.querySelector("[data-lesson-conv-node='s0_opening']")).not.toBeNull();
    // 守卫后继续轮询不重复排队（再等两轮仍只有一次 start）。
    await flush(30);
    expect(api.lessonStart).toHaveBeenCalledTimes(1);
    await flush(30); // 轮询 promise 收敛后再拆环境
  });

  it("回执不可用（fail-open）→ 沿既有自动开始（旧工程默认值语义不被读失败阻断）", async () => {
    api.lessonState.mockResolvedValueOnce({ ok: true, exists: false }).mockResolvedValue({ ok: true, exists: true, state: currentState });
    api.lessonPersona.mockRejectedValue(new Error("persona endpoint down"));
    const dom = await render();
    await until(() => (dom.querySelector("[data-lesson-conv-phase='ready']") ?? null) !== null, "fail-open 自动开始");
    expect(api.lessonStart).toHaveBeenCalledTimes(1);
    expect(dom.querySelector("[data-lesson-conv-node='s0_opening']")).not.toBeNull();
    await flush(30); // 轮询 promise 收敛后再拆环境
  });

  it("服务端已开始（轮询到 started=true）→ 直接对齐进度，不再 start（进度恢复优先）", async () => {
    let stateCalls = 0;
    api.lessonState.mockImplementation(async () => {
      stateCalls += 1;
      if (stateCalls === 1) return { ok: true, exists: false };
      return { ok: true, exists: true, state: currentState };
    });
    let personaCalls = 0;
    api.lessonPersona.mockImplementation(async () => {
      personaCalls += 1;
      if (personaCalls === 1) return personaReceipt("q_name", "先自我介绍一下：我叫Vit，你怎么称呼？");
      return { ok: true, started: true, flow: { stage: "done", asked_count: 1 } };
    });
    const dom = await render();
    await until(() => (dom.querySelector("[data-lesson-conv-phase='ready']") ?? null) !== null, "进度恢复对齐");
    expect(api.lessonStart).not.toHaveBeenCalled();
    expect(dom.querySelector("[data-lesson-conv-node='s0_opening']")).not.toBeNull();
    await flush(30); // 轮询 promise 收敛后再拆环境
  });
});

/* ---------- 600 LESSON-HINT-RELOAD-1：刷新/重进后答错提示复显（只读 E5） ---------- */

describe("答错提示重载复看：attempt>=1 且内存无 hint 时经 lessonHint 恢复，不覆盖/不造假", () => {
  const RESTORED_HINT = "再听一遍开头四个音：它们的音高相同吗？";
  const GENERIC_FALLBACK = "还不对——再听一遍，留意刚才听到的音高变化。";
  const IN_SESSION_HINT = "会话内具体提示（不该被恢复值覆盖）";

  it("1. 刷新/重进后当前步 attempt>=1 且内存无 hint → 调只读 lessonHint 并渲染具体提示", async () => {
    currentState = hintState();
    const dom = await render();
    await flush();
    expect(api.lessonHint).toHaveBeenCalledTimes(1);
    const feedback = dom.querySelector("[data-lesson-conv-feedback='wrong']");
    expect(feedback).not.toBeNull();
    expect(feedback?.textContent ?? "").toContain(RESTORED_HINT);
    expect(dom.textContent ?? "").not.toContain(GENERIC_FALLBACK);
  });

  it("2. attempt=0（无答错记录）不请求 hint，也不出提示", async () => {
    currentState = quizState();
    const dom = await render();
    await flush();
    expect(api.lessonHint).not.toHaveBeenCalled();
    expect(dom.querySelector("[data-lesson-conv-feedback='wrong']")).toBeNull();
    expect(dom.textContent ?? "").not.toContain(RESTORED_HINT);
  });

  it("3. 本次内存已有反馈 hint → 不请求、不被恢复值覆盖", async () => {
    currentState = quizState();
    api.lessonSubmitAnswer.mockImplementation(async () => {
      // 回执落地时服务端状态已推进到 attempt=1（与真实引擎同序）。
      currentState = hintState();
      return { ok: true, outcome: "hint", attempt: 1, hint: IN_SESSION_HINT };
    });
    const dom = await render();
    await flush();
    expect(api.lessonHint).not.toHaveBeenCalled(); // attempt=0 阶段不请求
    await act(async () => {
      (dom.querySelector("[data-lesson-option='A']") as HTMLButtonElement | null)?.click();
    });
    await act(async () => {
      (dom.querySelector("[data-lesson-submit-answer]") as HTMLButtonElement | null)?.click();
    });
    // 提交回执 + 两拍轮询（pollIntervalMs=5）：attempt=1 已到，但内存已有具体提示。
    await flush();
    await flush();
    expect(dom.textContent ?? "").toContain(IN_SESSION_HINT);
    expect(api.lessonHint).not.toHaveBeenCalled();
    expect(dom.textContent ?? "").not.toContain(RESTORED_HINT);
  });

  it("4. available=false / 请求失败 → 保持通用兜底（fail-honest，不造假、不阻塞）", async () => {
    currentState = hintState();
    api.lessonHint.mockResolvedValue({ ok: true, available: false, attempt: 1, hint: "", step_id: "s1" });
    let dom = await render();
    await flush();
    expect(api.lessonHint).toHaveBeenCalledTimes(1);
    expect(dom.textContent ?? "").toContain(GENERIC_FALLBACK);
    expect(dom.textContent ?? "").not.toContain(RESTORED_HINT);
    // 网络失败同样回落通用兜底；重挂（再次刷新/重进）会重试一次只读恢复。
    api.lessonHint.mockRejectedValue(new Error("hint endpoint down"));
    dom = await render();
    await flush();
    expect(api.lessonHint).toHaveBeenCalledTimes(2);
    expect(dom.textContent ?? "").toContain(GENERIC_FALLBACK);
    expect(dom.textContent ?? "").not.toContain(RESTORED_HINT);
  });
});
