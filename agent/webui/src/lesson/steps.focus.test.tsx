// @vitest-environment jsdom
// 581 SCORE-FOCUS-MODE-1（A 腿）：实践步编辑器卡片的「放大 / 聚焦」浮层。
//
// 覆盖卡面自动门（浮层部分）：
//   1) 点「放大」→ 卡片进入浮层（data-lesson-editor-focus="true"）、覆盖语义的
//      关闭按钮出现；焦点落在编辑器根 [data-score-root] 上；
//   2) 同一个编辑器实例搬家——浮层开/关前后 [data-score-root] 是同一个 DOM 节点
//      （不重挂），未写入缓冲、选中、撤销栈都保留；
//   3) 在浮层里落 3 个音（不写入）→ 关闭 → 缓冲里仍是 3 个音、Ctrl+Z 仍可撤销；
//   4) Esc 关闭浮层；
//   5) 开合不改工程/课程状态（无写入内核调用、不触发提交、步种不变）；
//   6) 关闭后回到对话流原来的滚动位置（浮层期间被浏览器夹逼也能还原）；
//   7) 浮层里给面板传放宽的宽度上限（SCORE_FOCUS_MAX_RENDER_WIDTH=1800），
//      流内仍是 578 的 1200（data-score-max-render-width 锚点）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

const invokeAgentMock = vi.fn(async (...args: unknown[]) => {
  const req = (args[0] ?? {}) as { tool?: string; args?: Record<string, unknown> };
  capturedInvokes.push(...(args as Array<Record<string, unknown>>));
  if (req.tool === "analyze_midi_transformations") {
    return {
      status: "ok",
      result: {
        music_context_echo: {
          tempo_bpm: 120,
          time_signature_numerator: 4,
          time_signature_denominator: 4,
          tempo_setting_count: 1,
          time_sig_setting_count: 1
        }
      }
    };
  }
  if (req.tool === "get_midi_clip_notes") {
    return { status: "ok", result: { notes: [] } };
  }
  if (req.tool === "get_midi_clip_data") {
    return { status: "ok", result: { start_seconds: 0, length_seconds: 4 } }; // 8 拍 @120bpm
  }
  if (req.tool === "insert_midi_clip") {
    return { status: "ok", result: { clip_id: "c-new" } };
  }
  if (req.tool === "replace_region") {
    return { status: "ok", result: { ok: true } };
  }
  return { status: "ok", result: {} };
});
const capturedInvokes: Array<Record<string, unknown>> = [];

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return {
    ...actual,
    invokeAgent: (...args: unknown[]) => invokeAgentMock(...(args as [])),
    fetchUIState: async () => ({ status: "ok", ui_context: {} })
  };
});

const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
  const url = String(input);
  if (url.includes("/agent/lesson/answer_clip")) {
    return new Response(
      JSON.stringify({
        ok: true,
        step_id: "s13",
        answer_track: "答题一",
        window: [0, 8],
        found: true,
        clip_id: "c-answer",
        track_id: "t-answer",
        start_beats: 0,
        length_beats: 8
      }),
      { status: 200, headers: { "Content-Type": "application/json" } }
    );
  }
  throw new Error(`unexpected fetch: ${url}`);
});
vi.stubGlobal("fetch", (...args: [RequestInfo | URL]) => fetchMock(...args));

import { PracticeStep } from "./steps";
import { SCORE_FOCUS_MAX_RENDER_WIDTH, SCORE_MAX_RENDER_WIDTH } from "../scoreworkbench/ScoreWorkbenchPanel";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

function uiState(): AgentUIState {
  return {
    project: { project_path: "fixture.vit" },
    tracks: [
      {
        track_id: "t-answer",
        name: "答题一",
        clips: [
          {
            id: "c-answer",
            clip_id: "c-answer",
            clip_state_revision: 1,
            name: "0-8",
            clip_type: "midi",
            start_seconds: 0,
            end_seconds: 4,
            length_seconds: 4,
            offset_in_source_seconds: 0,
            asset_ref: "",
            asset_state: "",
            asset_job_id: "",
            warp_state: "",
            take_stack_id: "",
            active_take_id: "",
            ghost_state: ""
          }
        ]
      }
    ]
  } as unknown as AgentUIState;
}

const step: ActiveStep = {
  view: {
    step_id: "s13",
    kind: "practice1_form",
    title: "实践一·平直线",
    state: "active",
    phase: "rhythm",
    attempt: 0,
    click_enabled: false,
    answer_window: [0, 8]
  },
  payload: null,
  teach: null,
  mode: "work",
  presetApplied: false
};

const feedback: StepFeedback = {
  outcome: null,
  hint: null,
  highlight: null,
  highlightMaterials: null,
  equivalent: null,
  practice: null,
  softReviewChoice: "",
  doneResult: null,
  nextStep: null
};

const onSubmitPractice = vi.fn();
const noop = () => {};

const mountedRoots: Root[] = [];

// 对话流滚动容器：PracticeStep 挂在 [data-project-thread] 里，关闭浮层时还原其 scrollTop。
function mountInThread(): { thread: HTMLElement; container: HTMLElement; root: Root } {
  const thread = document.createElement("div");
  thread.setAttribute("data-project-thread", "");
  document.body.appendChild(thread);
  const container = document.createElement("div");
  thread.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(PracticeStep, {
        step,
        feedback,
        busy: false,
        uiState: uiState(),
        explanation: "",
        onExplanationChange: noop,
        technique: "",
        onTechniqueChange: noop,
        onSubmitPractice,
        onContinue: noop,
        onNextStep: noop,
        onSoftReviewChoice: noop,
        identity,
        preset: null
      })
    );
  });
  return { thread, container, root };
}

async function flush(times = 4): Promise<void> {
  for (let i = 0; i < times; i += 1) {
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
  }
}

function fireClick(el: HTMLElement | null): void {
  if (!el) throw new Error("click target missing");
  act(() => {
    el.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
}

function fireKey(el: HTMLElement, init: KeyboardEventInit): void {
  act(() => {
    el.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, ...init }));
  });
}

function attrOf(container: HTMLElement, selector: string, attribute: string): string | null {
  return container.querySelector(selector)?.getAttribute(attribute) ?? null;
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  capturedInvokes.length = 0;
  onSubmitPractice.mockClear();
  document.body.textContent = "";
});

describe("581 SCORE-FOCUS-MODE-1：实践编辑器放大 / 聚焦浮层", () => {
  it("点「放大」→ 卡片进浮层、关闭按钮出现、焦点落在编辑器根；关闭后回到流内", async () => {
    const { container } = mountInThread();
    await flush();
    const card = container.querySelector("[data-lesson-editor-card]") as HTMLElement | null;
    const root = container.querySelector("[data-score-root]") as HTMLElement | null;
    const maximize = container.querySelector("[data-lesson-editor-maximize]") as HTMLElement | null;
    expect(card).not.toBeNull();
    expect(root).not.toBeNull();
    expect(maximize).not.toBeNull();
    expect(card!.getAttribute("data-lesson-editor-focus")).toBe("false");

    fireClick(maximize);
    expect(card!.getAttribute("data-lesson-editor-focus")).toBe("true");
    expect(container.querySelector("[data-lesson-editor-focus-close]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-editor-maximize]")).toBeNull();
    // 焦点进入浮层时落在编辑器根上。
    expect(document.activeElement).toBe(root);
    // 浮层期间占位块保留原位（对话流不塌缩）。
    expect(container.querySelector("[data-lesson-editor-spacer]")).not.toBeNull();

    fireClick(container.querySelector("[data-lesson-editor-focus-close]"));
    expect(card!.getAttribute("data-lesson-editor-focus")).toBe("false");
    expect(container.querySelector("[data-lesson-editor-maximize]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-editor-spacer]")).toBeNull();
    expect(document.activeElement).toBe(container.querySelector("[data-lesson-editor-maximize]"));
  });

  it("同一个编辑器实例搬家：浮层开/关前后 [data-score-root] 是同一个 DOM 节点（不重挂）", async () => {
    const { container } = mountInThread();
    await flush();
    const rootBefore = container.querySelector("[data-score-root]");
    expect(rootBefore).not.toBeNull();
    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    expect(container.querySelector("[data-score-root]")).toBe(rootBefore);
    fireClick(container.querySelector("[data-lesson-editor-focus-close]"));
    expect(container.querySelector("[data-score-root]")).toBe(rootBefore);
  });

  it("浮层里落 3 个音（不写入）→ 关闭 → 仍是 3 个音且 Ctrl+Z 可撤销（撤销栈保留）", async () => {
    const { container } = mountInThread();
    await flush(6);
    expect(attrOf(container, "[data-score-root]", "data-score-kernel")).toBe("connected");
    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    const root = container.querySelector("[data-score-root]") as HTMLElement;
    const before = capturedInvokes.filter((row) => row.tool === "replace_region").length;

    const stepButton = container.querySelector("[data-score-step]") as HTMLElement;
    fireClick(stepButton);
    fireClick(stepButton);
    fireClick(stepButton);
    await flush();
    expect(root.getAttribute("data-score-note-count")).toBe("3");
    expect(root.getAttribute("data-score-dirty")).toBe("true");
    // 浮层里落音只进本地缓冲，不写内核。
    expect(capturedInvokes.filter((row) => row.tool === "replace_region").length).toBe(before);

    fireClick(container.querySelector("[data-lesson-editor-focus-close]"));
    expect(container.querySelector("[data-score-root]")).toBe(root);
    expect(root.getAttribute("data-score-note-count")).toBe("3");

    fireKey(root, { key: "z", ctrlKey: true });
    await flush();
    expect(root.getAttribute("data-score-note-count")).toBe("2");
  });

  it("Esc 关闭浮层；开合不改工程/课程状态（无写入、不提交、步种不变）", async () => {
    const { container } = mountInThread();
    await flush(6);
    const stepKind = attrOf(container, "[data-lesson-step-kind]", "data-lesson-step-kind");
    const writesBefore = capturedInvokes.filter((row) => row.tool === "replace_region" || row.tool === "insert_midi_clip").length;

    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    const scoreRoot = container.querySelector("[data-score-root]") as HTMLElement;
    fireKey(scoreRoot, { key: "Escape" });
    expect(container.querySelector("[data-lesson-editor-card]")?.getAttribute("data-lesson-editor-focus")).toBe("false");
    expect(container.querySelector("[data-lesson-editor-maximize]")).not.toBeNull();

    // 再开一次，同样 Esc 关闭。
    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    fireKey(container.querySelector("[data-score-root]") as HTMLElement, { key: "Escape" });
    expect(container.querySelector("[data-lesson-editor-card]")?.getAttribute("data-lesson-editor-focus")).toBe("false");

    expect(capturedInvokes.filter((row) => row.tool === "replace_region" || row.tool === "insert_midi_clip").length).toBe(writesBefore);
    expect(onSubmitPractice).not.toHaveBeenCalled();
    expect(attrOf(container, "[data-lesson-step-kind]", "data-lesson-step-kind")).toBe(stepKind);
  });

  it("关闭后回到对话流原来的滚动位置（浮层期间被夹逼到 0 也还原）", async () => {
    const { container, thread } = mountInThread();
    await flush();
    thread.scrollTop = 120;
    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    thread.scrollTop = 0; // 模拟浮层期间内容不在流内、浏览器把 scrollTop 夹逼回 0
    fireClick(container.querySelector("[data-lesson-editor-focus-close]"));
    expect(thread.scrollTop).toBe(120);
  });

  it("浮层里宽度上限放宽（>1200 的数据面）；流内仍 578 的 1200", async () => {
    const { container } = mountInThread();
    await flush();
    await flush();
    expect(SCORE_FOCUS_MAX_RENDER_WIDTH).toBeGreaterThan(SCORE_MAX_RENDER_WIDTH);
    expect(attrOf(container, "[data-score-root]", "data-score-max-render-width")).toBe(String(SCORE_MAX_RENDER_WIDTH));
    fireClick(container.querySelector("[data-lesson-editor-maximize]"));
    expect(attrOf(container, "[data-score-root]", "data-score-max-render-width")).toBe(String(SCORE_FOCUS_MAX_RENDER_WIDTH));
    fireClick(container.querySelector("[data-lesson-editor-focus-close]"));
    expect(attrOf(container, "[data-score-root]", "data-score-max-render-width")).toBe(String(SCORE_MAX_RENDER_WIDTH));
  });
});
