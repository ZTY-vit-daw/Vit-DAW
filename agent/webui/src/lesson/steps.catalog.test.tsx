// @vitest-environment jsdom
// FIX-PRACTICE-UISTATE-1：实践一步「轨道目录」三态门——未就绪 ≠ 失败。
//
// 复现前提（2026-12-05 用户手测 + pre-fix 探针证据）：
//   `catalog` 旧实现把 `scoreCatalog(uiState)` 的异常 catch 成 null，并与「uiState
//   为 null」共用一句「轨道目录不可得（ui/state 未就绪）」；而入口壳的
//   conversationUIState 只在工程面挂载时取一次，课内 A1/A2 建的「答题一」不在
//   该快照里 → 目录非空但缺答题轨 → 旧码先给「新建片段」、点击才报同一句错，
//   且不重取（brief 相位还把 catalogDone 置真泄漏到编辑相位）。
//
// 本文件锁定新契约：
//   1) uiState 为空 → 「正在获取轨道目录…」loading（无「新建片段」），到货后编辑器可用；
//   2) 陈旧目录（无答题一）→ loading 并自动重取，取到即绑定（不再先给按钮再报错）；
//   3) 首次请求 5xx → 有界退避自动重试成功（无终态错误）；
//   4) 连续失败 5 次 → 明确错误 +「重新获取轨道目录」按钮；点重试成功→编辑器可用；
//   5) 重试用尽仍缺答题轨 → 错误里披露候选轨名（不静默、不混成 ui/state 文案）；
//   6) brief→编辑相位不泄漏「已就绪」：uiState 为空时编辑相位不给「新建片段」。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const notesByClipID: Record<string, Array<{ id: string; pitch: number; start: number; length: number }>> = {};

const invokeAgentMock = vi.fn(async (...args: unknown[]) => {
  const req = (args[0] ?? {}) as { tool?: string; args?: Record<string, unknown> };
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
  if (req.tool === "get_midi_clip_notes") return { status: "ok", result: { notes: notesByClipID[String(req.args?.clip_id ?? "")] ?? [] } };
  if (req.tool === "get_midi_clip_data") return { status: "ok", result: { start_seconds: 0, length_seconds: 4 } };
  return { status: "ok", result: { clip_id: "c-new" } };
});

const fetchUIStateMock = vi.fn<() => Promise<unknown>>();

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return {
    ...actual,
    invokeAgent: (...args: unknown[]) => invokeAgentMock(...(args as [])),
    fetchUIState: () => fetchUIStateMock()
  };
});

import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";
import type { StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

function shadowClip(clipID: string, name: string): Record<string, unknown> {
  return {
    id: clipID, clip_id: clipID, clip_state_revision: 7, name, clip_type: "midi",
    start_seconds: 0, end_seconds: 5.45, length_seconds: 5.45, offset_in_source_seconds: 0,
    asset_ref: "", asset_state: "", asset_job_id: "", warp_state: "", take_stack_id: "",
    active_take_id: "", ghost_state: ""
  };
}

// 全量目录：工程身份 + 答题一（含一个 8 拍片段）。
function fullUIState(): AgentUIState {
  return {
    status: "ok",
    project: { project_path: "fixture.vit" },
    tracks: [{ track_id: "t-answer", name: "答题一", clips: [shadowClip("c-answer", "答题一 8 拍片段")] }]
  } as unknown as AgentUIState;
}

// 陈旧快照：目录非空但没有本步答题轨（A1 建轨前抓到的那一版 ui/state）。
function staleUIState(): AgentUIState {
  return {
    status: "ok",
    project: { project_path: "fixture.vit" },
    tracks: [
      { track_id: "t-1", name: "Track 1", clips: [] },
      { track_id: "t-drum", name: "鼓", clips: [] }
    ]
  } as unknown as AgentUIState;
}

function practiceStep(phase: string = "rhythm"): ActiveStep {
  const view: StepView = {
    step_id: "s13_form_free_curve",
    kind: "practice1_form",
    title: "实践一·自由曲线",
    state: "active",
    phase: phase as StepView["phase"],
    attempt: 0,
    click_enabled: false
  };
  return { view, payload: null, teach: null, mode: "work", presetApplied: false };
}

const feedback: StepFeedback = {
  outcome: null, hint: null, highlight: null, highlightMaterials: null,
  equivalent: null, practice: null, softReviewChoice: "", doneResult: null, nextStep: null
};
const noop = () => {};

const mountedRoots: Root[] = [];

function mount(step: ActiveStep, uiState: AgentUIState | null): { container: HTMLElement; rerender: (step: ActiveStep, uiState: AgentUIState | null) => void } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  const render = (s: ActiveStep, u: AgentUIState | null) => {
    act(() => {
      root.render(
        createElement(PracticeStep, {
          step: s, feedback, busy: false, uiState: u,
          explanation: "", onExplanationChange: noop, technique: "", onTechniqueChange: noop,
          onSubmitPractice: noop, onContinue: noop, onNextStep: noop, onSoftReviewChoice: noop,
          identity, preset: null
        })
      );
    });
  };
  render(step, uiState);
  return { container, rerender: render };
}

async function flush(): Promise<void> {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });
}

async function advance(ms: number): Promise<void> {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

function placeholderText(container: HTMLElement): string {
  return (container.querySelector("[data-lesson-editor-placeholder]")?.textContent ?? "").replace(/\s+/g, " ").trim();
}

beforeEach(() => {
  vi.useFakeTimers();
  fetchUIStateMock.mockReset();
  invokeAgentMock.mockClear();
  for (const key of Object.keys(notesByClipID)) delete notesByClipID[key];
});

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  vi.useRealTimers();
  document.body.textContent = "";
});

describe("FIX-PRACTICE-UISTATE-1 答题轨目录门：未就绪 ≠ 失败", () => {
  it("uiState 为空 → loading「正在获取轨道目录…」（无「新建片段」）；目录到货后编辑器可用", async () => {
    let resolveState: (value: AgentUIState) => void = () => {};
    fetchUIStateMock.mockImplementation(() => new Promise((done) => { resolveState = done as (value: AgentUIState) => void; }));
    const { container } = mount(practiceStep("rhythm"), null);
    await flush();
    const loadingText = placeholderText(container);
    expect(loadingText).toContain("正在获取轨道目录…");
    expect(container.querySelector("[data-lesson-catalog-loading]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();
    expect(container.querySelector("[data-lesson-catalog-error]")).toBeNull();
    expect(container.querySelector("[data-score-root]")).toBeNull();

    await act(async () => {
      resolveState(fullUIState());
      await Promise.resolve();
      await Promise.resolve();
    });
    await flush();
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-answer");
    expect(container.querySelector("[data-lesson-catalog-loading]")).toBeNull();
  });

  it("陈旧目录（无答题一）→ 先 loading 并自动重取；取到后直接绑定（不再先给按钮再报「未就绪」）", async () => {
    let resolveFirst: (value: AgentUIState) => void = () => {};
    fetchUIStateMock
      .mockImplementationOnce(() => new Promise((done) => { resolveFirst = done as (value: AgentUIState) => void; }))
      .mockResolvedValue(fullUIState());
    const { container } = mount(practiceStep("rhythm"), staleUIState());
    await flush();
    // 首拍：父层快照缺答题轨 → loading，而不是「新建片段」+ 一次性错误。
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();
    expect(container.querySelector("[data-lesson-catalog-error]")).toBeNull();
    expect(placeholderText(container)).toContain("正在获取轨道目录…");
    await act(async () => {
      resolveFirst(fullUIState());
      await Promise.resolve();
      await Promise.resolve();
    });
    await flush();
    expect(fetchUIStateMock.mock.calls.length).toBeGreaterThanOrEqual(1);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-answer");
    // 不得残留旧死路文案。
    expect(container.textContent).not.toContain("轨道目录不可得（ui/state 未就绪）——稍后重试");
  });

  it("父层 uiState 已含答题轨 → 目录门不发多余 /agent/ui/state 请求（不回归轮询面）", async () => {
    fetchUIStateMock.mockResolvedValue(fullUIState());
    const emptyTrackState = {
      status: "ok",
      project: { project_path: "fixture.vit" },
      tracks: [{ track_id: "t-answer", name: "答题一", clips: [] }]
    } as unknown as AgentUIState;
    const { container } = mount(practiceStep("rhythm"), emptyTrackState);
    await flush();
    expect(fetchUIStateMock).not.toHaveBeenCalled();
    expect(container.querySelector("[data-lesson-new-clip]")).not.toBeNull();
    expect(container.querySelector("[data-score-root]")).toBeNull();
  });

  it("首次请求 5xx → 有界退避自动重试成功（无终态错误，编辑器可用）", async () => {
    fetchUIStateMock.mockRejectedValueOnce(new Error("HTTP 503")).mockResolvedValue(fullUIState());
    const { container } = mount(practiceStep("rhythm"), null);
    await flush();
    expect(placeholderText(container)).toContain("正在获取轨道目录…");
    // 第一次失败 → 500ms 后重试（第 2 次）→ 成功（编辑器出现后的游标轮询不计入本断言）。
    await advance(500);
    await flush();
    expect(fetchUIStateMock.mock.calls.length).toBeGreaterThanOrEqual(2);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-answer");
    expect(container.querySelector("[data-lesson-catalog-error]")).toBeNull();
  });

  it("连续失败 5 次 → 明确错误 + 重试按钮（不是卡死）；点重试成功 → 编辑器可用", async () => {
    fetchUIStateMock.mockRejectedValue(new Error("HTTP 503"));
    const { container } = mount(practiceStep("rhythm"), null);
    await flush();
    // 0.5 + 1 + 2 + 3 = 6.5s 后到终态失败。
    await advance(7000);
    await flush();
    expect(fetchUIStateMock).toHaveBeenCalledTimes(5);
    const errorBox = container.querySelector("[data-lesson-catalog-error]");
    expect(errorBox).not.toBeNull();
    expect(errorBox?.getAttribute("data-lesson-catalog-error-kind")).toBe("request_failed");
    expect(placeholderText(container)).toContain("轨道目录获取失败（连续 5 次请求失败");
    const retryButton = container.querySelector<HTMLElement>("[data-lesson-catalog-retry]");
    expect(retryButton).not.toBeNull();
    expect(retryButton!.textContent).toContain("重新获取轨道目录");
    // 错误态不得同时给「新建片段」（那会重演旧死路：点下去才报错）。
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();

    fetchUIStateMock.mockReset();
    fetchUIStateMock.mockResolvedValue(fullUIState());
    await act(async () => {
      retryButton!.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-answer");
    expect(container.querySelector("[data-lesson-catalog-error]")).toBeNull();
  });

  it("重试用尽仍缺答题轨 → 错误披露候选轨名（不混成 ui/state 未就绪文案、不静默）", async () => {
    fetchUIStateMock.mockResolvedValue(staleUIState());
    const { container } = mount(practiceStep("rhythm"), staleUIState());
    await flush();
    await advance(7000);
    await flush();
    const errorBox = container.querySelector("[data-lesson-catalog-error]");
    expect(errorBox).not.toBeNull();
    expect(errorBox?.getAttribute("data-lesson-catalog-error-kind")).toBe("missing_track");
    const text = placeholderText(container);
    expect(text).toContain("找不到答题轨「答题一」");
    expect(text).toContain("Track 1");
    expect(text).toContain("鼓");
    expect(container.querySelector("[data-lesson-catalog-candidates]")?.textContent).toContain("鼓");
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();
    expect(container.querySelector("[data-lesson-catalog-retry]")).not.toBeNull();
  });

  it("brief→编辑相位不泄漏「已就绪」：brief 时 uiState 为空 → 编辑相位不出现「新建片段」", async () => {
    fetchUIStateMock.mockRejectedValue(new Error("HTTP 503"));
    const { container, rerender } = mount(practiceStep("brief"), null);
    await flush();
    expect(container.querySelector("[data-lesson-brief]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();
    rerender(practiceStep("rhythm"), null);
    await flush();
    // 旧缺陷：brief 相位 setCatalogDone(true) 泄漏 → 编辑相位立刻给按钮，点下去才报错。
    expect(container.querySelector("[data-lesson-editor-placeholder]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-new-clip]")).toBeNull();
    expect(placeholderText(container)).toContain("正在获取轨道目录…");
    await advance(7000);
    await flush();
    expect(container.querySelector("[data-lesson-catalog-error]")).not.toBeNull();
  });
});

// FIX-PRACTICE-UI-2（2026-12-05 用户手测）：实践二「放进答题轨」按钮在目录 loading
// 期间仍可点，用户点了才看到「答题轨目录还在获取中（正在自动重试）」。
// 新契约：loading 时按钮禁用 + 显示第几次自动重试（未就绪≠失败：不套错误样式）；
// 目录就绪后按钮恢复、空答题轨出现「新建片段」。
describe("FIX-PRACTICE-UI-2 实践二目录 loading 时「放进答题轨」禁用并显示进度", () => {
  const PROTOTYPE_NOTES = [
    { start_beats: 0, duration_beats: 1, pitch: 60 },
    { start_beats: 1, duration_beats: 1, pitch: 64 },
    { start_beats: 2, duration_beats: 1, pitch: 62 },
    { start_beats: 3, duration_beats: 1, pitch: 67 },
    { start_beats: 4, duration_beats: 1, pitch: 64 },
    { start_beats: 5, duration_beats: 1, pitch: 69 },
    { start_beats: 6, duration_beats: 2, pitch: 67 }
  ];

  function practice2Step(): ActiveStep {
    const view: StepView = {
      step_id: "s17_technique",
      kind: "practice2_technique",
      title: "实践二·用一种手法发展一段旋律",
      state: "active",
      phase: "technique",
      attempt: 0,
      click_enabled: true,
      reference_key: "exercise2-prototype",
      reference_notes: PROTOTYPE_NOTES
    };
    return { view, payload: null, teach: null, mode: "work", presetApplied: false };
  }

  function answer2State(): AgentUIState {
    return {
      status: "ok",
      project: { project_path: "fixture.vit" },
      tracks: [{ track_id: "t-answer-2", name: "答题二", clips: [] }]
    } as unknown as AgentUIState;
  }

  it("loading：按钮 disabled + 进度提示（未就绪≠失败）；就绪后恢复并出现「新建片段」", async () => {
    let resolveState: (value: AgentUIState) => void = () => {};
    fetchUIStateMock.mockImplementation(() => new Promise((done) => { resolveState = done as (value: AgentUIState) => void; }));
    const { container } = mount(practice2Step(), null);
    await flush();

    const insert = container.querySelector<HTMLButtonElement>("[data-lesson-prototype-insert]");
    expect(insert).not.toBeNull();
    expect(insert!.disabled).toBe(true);
    const progress = container.querySelector("[data-lesson-prototype-insert-loading]");
    expect(progress).not.toBeNull();
    expect(progress!.getAttribute("data-lesson-prototype-insert-attempt")).toBe("1");
    expect(progress!.textContent).toContain("答题轨目录获取中");
    expect(progress!.textContent).toContain("第 1/5 次自动重试");
    // 未就绪≠失败：不是错误面、不是失败样式；旧的「点了才提示」文案不在卷。
    expect(container.querySelector("[data-lesson-catalog-error]")).toBeNull();
    expect(container.querySelector("[data-lesson-prototype-status-failed='true']")).toBeNull();
    expect(container.querySelector("[data-lesson-prototype-status]")).toBeNull();
    expect(container.textContent).not.toContain("答题轨目录还在获取中（正在自动重试）");

    await act(async () => {
      resolveState(answer2State());
      await Promise.resolve();
      await Promise.resolve();
    });
    await flush();
    const ready = container.querySelector<HTMLButtonElement>("[data-lesson-prototype-insert]");
    expect(ready).not.toBeNull();
    expect(ready!.disabled).toBe(false);
    expect(ready!.textContent).toContain("把原型放进答题轨");
    expect(container.querySelector("[data-lesson-prototype-insert-loading]")).toBeNull();
    expect(container.querySelector("[data-lesson-new-clip]")).not.toBeNull();
  });
});
