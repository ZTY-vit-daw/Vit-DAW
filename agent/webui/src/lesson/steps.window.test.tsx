// @vitest-environment jsdom
// 562 LESSON-ANSWER-CLIP-RELOAD-1：PracticeStep 进入实践步时的答题片段绑定——
// 真实链路上 /agent/ui/state 片段行只有秒、无拍键（影子形状），560 的 ui/state
// 拍匹配不可达。562 起绑定主路径=GET /agent/lesson/answer_clip（引擎按步的
// AnswerTrack+JudgeWindow 从内核读），本文件覆盖：
//   1. answer_clip 命中（found=true）→ 按 clip_id 在目录里建目标绑定（s13/s14
//      各绑各的，请求带 step_id——窗口甄别在服务端）；
//   2. found=false → 落回占位「新建片段（第 3–4 小节）」（563：1 基小节号，与
//      题面同单位），新建 start=8/length=8 后经回执直接绑定（560 语义不变）；
//      同批覆盖「不出现第 0 小节/第 0 拍」与非整小节窗口附 1 基拍号；
//   3. 无 answer_window 的步（实践二）不调 answer_clip，维持现状绑首段；
//   4. answer_clip 出错/ok:false → 落回既有 uiState 匹配（不崩、不假绑）；
//   5. 命中但目录（ui/state）还没出现该片段 → 目录更新后补绑定（刷新场景）。
//
// 测试输入照真实键形状写（562 卡面现场观测的影子片段行键集合）：
//   active_take_id, asset_job_id, asset_ref, asset_state, clip_id,
//   clip_state_revision, clip_type, end_seconds, ghost_state, id, length_seconds,
//   name, offset_in_source_seconds, start_seconds, take_stack_id, track_id,
//   warp_state —— 只有秒、无 start_beats/length_beats；不许喂带拍键的合成行。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

const notesByClipID: Record<string, Array<{ id: string; pitch: number; start: number; length: number }>> = {};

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
    const cid = String(req.args?.clip_id ?? "");
    return { status: "ok", result: { notes: notesByClipID[cid] ?? [] } };
  }
  if (req.tool === "get_midi_clip_data") {
    return { status: "ok", result: { start_seconds: 0, length_seconds: 4 } }; // 4s @ 120bpm = 8 beats (2 bars of 4/4)
  }
  return { status: "ok", result: { clip_id: "c-new" } };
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
import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";
import type { PresetReceipt } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

// 影子片段行（真实键集合；只有秒、无拍键）。
function shadowClip(clipID: string, name: string): Record<string, unknown> {
  return {
    id: clipID,
    clip_id: clipID,
    clip_state_revision: 7,
    name,
    clip_type: "midi",
    start_seconds: 0,
    end_seconds: 5.45,
    length_seconds: 5.45,
    offset_in_source_seconds: 0,
    asset_ref: "",
    asset_state: "",
    asset_job_id: "",
    warp_state: "",
    take_stack_id: "",
    active_take_id: "",
    ghost_state: ""
  };
}

function shadowUIState(clips: Array<Record<string, unknown>>): AgentUIState {
  return {
    project: { project_path: "fixture.vit" },
    tracks: [
      {
        track_id: "t-answer",
        name: "答题一",
        clips
      }
    ]
  } as unknown as AgentUIState;
}

const uiStateTwoSegments = shadowUIState([shadowClip("c-8-16", "8-16"), shadowClip("c-0-8", "0-8")]);
const uiStateOneSegment = shadowUIState([shadowClip("c-0-8", "0-8")]);

// answer_clip 回执形状（引擎 AnswerClipReceipt）。
function answerClipReceipt(found: boolean, clipID = "", overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    ok: true,
    step_id: "s14",
    answer_track: "答题一",
    window: [8, 16],
    found,
    ...(found ? { clip_id: clipID, track_id: "t-answer", start_beats: 8, length_beats: 8 } : {}),
    ...overrides
  };
}

const fetchMock = vi.fn(async (input: RequestInfo | URL): Promise<Response> => {
  const url = String(input);
  if (url.includes("/agent/lesson/answer_clip")) {
    capturedAnswerClipURLs.push(url);
    return new Response(JSON.stringify(answerClipPayload), { status: 200, headers: { "Content-Type": "application/json" } });
  }
  throw new Error(`unexpected fetch: ${url}`);
});
const capturedAnswerClipURLs: string[] = [];
let answerClipPayload: Record<string, unknown> = answerClipReceipt(true, "c-8-16");

vi.stubGlobal("fetch", (...args: [RequestInfo | URL]) => fetchMock(...args));

function practiceStepView(stepID: string, window: number[] | undefined, extraView: Record<string, unknown> = {}): ActiveStep {
  return {
    view: {
      step_id: stepID,
      kind: stepID === "s17" ? "practice2_technique" : "practice1_form",
      title: stepID === "s14" ? "实践一·平直线" : "实践一·自由曲线",
      state: "active",
      phase: "rhythm",
      attempt: 0,
      click_enabled: false,
      ...(window ? { answer_window: window } : {}),
      ...extraView
    },
    payload: null,
    teach: null,
    mode: "work",
    presetApplied: false
  };
}

const feedback: StepFeedback = {
  outcome: null, hint: null, highlight: null, highlightMaterials: null,
  equivalent: null, practice: null, softReviewChoice: "", doneResult: null, nextStep: null
};
const noop = () => {};

const mountedRoots: Root[] = [];

function mount(step: ActiveStep, uiState: AgentUIState): {
  container: HTMLElement;
  rerender: (step: ActiveStep, uiState: AgentUIState) => void;
} {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  const render = (s: ActiveStep, u: AgentUIState) => {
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

async function flush(container: HTMLElement): Promise<void> {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });
  void container;
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  capturedInvokes.length = 0;
  capturedAnswerClipURLs.length = 0;
  for (const key of Object.keys(notesByClipID)) delete notesByClipID[key];
  answerClipPayload = answerClipReceipt(true, "c-8-16");
  document.body.textContent = "";
});

describe("562 进步时经 answer_clip 绑定本题片段（影子行无拍键）", () => {
  it("命中回执 → 按 clip_id 绑定；s13/s14 各绑各的（请求带 step_id，窗口甄别在服务端）", async () => {
    const s14 = mount(practiceStepView("s14", [8, 16]), uiStateTwoSegments);
    await flush(s14.container);
    expect(s14.container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-8-16");
    const url14 = capturedAnswerClipURLs.find((row) => row.includes("step_id=s14"));
    expect(url14).toBeDefined();

    answerClipPayload = answerClipReceipt(true, "c-0-8");
    const s13 = mount(practiceStepView("s13", [0, 8]), uiStateTwoSegments);
    await flush(s13.container);
    expect(s13.container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-0-8");
    expect(capturedAnswerClipURLs.find((row) => row.includes("step_id=s13"))).toBeDefined();
  });

  it("found=false → 落回占位「新建片段（第 3–4 小节）」（563：1 基小节号），新建 start=8/length=8 后经回执绑定（560 语义不变）", async () => {
    answerClipPayload = answerClipReceipt(false);
    const { container } = mount(practiceStepView("s14", [8, 16]), uiStateOneSegment);
    await flush(container);
    expect(container.querySelector("[data-score-root]")).toBeNull();
    const newClipButton = container.querySelector<HTMLElement>("[data-lesson-new-clip]");
    expect(newClipButton).not.toBeNull();
    // 563：s14 窗口 [8,16) 在 4/4 下=第 3–4 小节（题面「第 3–4 小节」）
    expect(newClipButton!.textContent).toContain("第 3–4 小节");
    const hint = container.querySelector<HTMLElement>("[data-lesson-new-clip-hint]");
    expect(hint!.textContent).toContain("本题的第 3–4 小节还没有片段");
    expect(hint!.textContent).toContain("新建后即可在谱面上写节奏与音高");
    fireClick(newClipButton!);
    await flush(container);
    const insert = capturedInvokes.find((row) => row.tool === "insert_midi_clip");
    expect(insert).toBeDefined();
    const args = insert!.args as { start: number; length: number };
    expect(args.start).toBe(8);
    expect(args.length).toBe(8);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-new");
  });

  it("563：窗口 [0,8) 占位/新建按钮为「第 1–2 小节」，不出现第 0 小节/第 0 拍", async () => {
    answerClipPayload = answerClipReceipt(false, "", { step_id: "s13", window: [0, 8] });
    const { container } = mount(practiceStepView("s13", [0, 8]), uiStateOneSegment);
    await flush(container);
    const newClipButton = container.querySelector<HTMLElement>("[data-lesson-new-clip]");
    expect(newClipButton).not.toBeNull();
    expect(newClipButton!.textContent).toContain("新建片段（第 1–2 小节）");
    const hint = container.querySelector<HTMLElement>("[data-lesson-new-clip-hint]");
    expect(hint!.textContent).toContain("本题的第 1–2 小节还没有片段");
    const placeholderText = container.querySelector("[data-lesson-editor-placeholder]")?.textContent ?? "";
    expect(placeholderText).not.toMatch(/第\s*0\s*(小节|拍)/);
    expect(hint!.textContent ?? "").not.toMatch(/第\s*0\s*(小节|拍)/);
  });

  it("563：非整小节窗口 [2,4) 附 1 基拍号（第 1 小节（第 3–4 拍）），不得出现 0 基拍号", async () => {
    answerClipPayload = answerClipReceipt(false, "", { step_id: "s13", window: [2, 4] });
    const { container } = mount(practiceStepView("s13", [2, 4]), uiStateOneSegment);
    await flush(container);
    const newClipButton = container.querySelector<HTMLElement>("[data-lesson-new-clip]");
    expect(newClipButton).not.toBeNull();
    expect(newClipButton!.textContent).toContain("第 1 小节（第 3–4 拍）");
    const placeholderText = container.querySelector("[data-lesson-editor-placeholder]")?.textContent ?? "";
    expect(placeholderText).not.toMatch(/第\s*0\s*(小节|拍)/);
  });

  it("无 answer_window 的步（实践二）不调 answer_clip，维持现状绑答题轨首段", async () => {
    const p2 = shadowUIState([shadowClip("p2-first", "首段"), shadowClip("p2-second", "次段")]);
    const p2Tracks = p2.tracks as Array<{ name: string }>;
    p2Tracks[0].name = "答题二";
    const { container } = mount(practiceStepView("s17", undefined), p2);
    await flush(container);
    expect(capturedAnswerClipURLs).toHaveLength(0);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("p2-first");
  });

  it("answer_clip 出错 → 落回既有匹配路径（不崩、不出假绑定）", async () => {
    fetchMock.mockImplementationOnce(async () => {
      throw new Error("network down");
    });
    const { container } = mount(practiceStepView("s14", [8, 16]), uiStateTwoSegments);
    await flush(container);
    // 回落：uiState 行无拍键 → 560 匹配不可达 → 占位（不崩不出假绑定）
    expect(container.querySelector("[data-score-root]")).toBeNull();
    expect(container.querySelector("[data-lesson-new-clip]")).not.toBeNull();
  });

  it("命中但目录暂无该片段（刷新后 ui/state 滞后）→ 目录更新后补绑定", async () => {
    answerClipPayload = answerClipReceipt(true, "c-0-8");
    const lagging = shadowUIState([]); // ui/state 还没刷出片段行
    const { container, rerender } = mount(practiceStepView("s13", [0, 8]), lagging);
    await flush(container);
    expect(container.querySelector("[data-score-root]")).toBeNull(); // 目录无行 → 暂不绑
    rerender(practiceStepView("s13", [0, 8]), shadowUIState([shadowClip("c-0-8", "0-8")]));
    await flush(container);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-0-8");
    expect(capturedAnswerClipURLs).toHaveLength(1); // 一次查询，不重复打
  });
});

describe("575 PRACTICE-STEP-REBIND-1：跨步重新绑定与小节号对齐", () => {
  const uiStateThreeSegments = shadowUIState([
    shadowClip("c-0-8", "0-8"),
    shadowClip("c-8-16", "8-16"),
    shadowClip("c-16-24", "16-24")
  ]);

  async function flushLong(container: HTMLElement): Promise<void> {
    for (let i = 0; i < 6; i++) {
      await flush(container);
    }
  }

  function measureNumbersOf(container: HTMLElement): string[] {
    return [...container.querySelectorAll("[data-score-measure-number]")].map(
      (el) => el.getAttribute("data-score-measure-number") ?? ""
    );
  }

  function measureTextsOf(container: HTMLElement): string[] {
    return [...container.querySelectorAll("[data-score-measure-number]")].map(
      (el) => (el.textContent ?? "").trim()
    );
  }

  it("同一挂载步面：窗口 A 有片段（改本地缓冲）→ 切到窗口 B 无片段（出占位、清旧绑定与缓冲）→ 切到窗口 C 有片段（绑 C 且小节号对齐）", async () => {
    notesByClipID["c-0-8"] = [{ id: "n-a1", pitch: 72, start: 2, length: 1 }];
    notesByClipID["c-16-24"] = [];
    answerClipPayload = answerClipReceipt(true, "c-0-8", { step_id: "s13", window: [0, 8] });

    const { container, rerender } = mount(practiceStepView("s13", [0, 8]), uiStateThreeSegments);
    await flushLong(container);

    // 窗口 A（s13，第 1–2 小节）绑到 c-0-8，并在本地缓冲里多写一个音（dirty=true）
    const rootA = container.querySelector("[data-score-root]");
    expect(rootA?.getAttribute("data-score-clip-id")).toBe("c-0-8");
    expect(rootA?.getAttribute("data-score-note-count")).toBe("1");
    expect(measureNumbersOf(container)).toEqual(["1", "2"]);
    // 往本地缓冲落一个音（光标在 tick0，写入后 dirty=true、note-count=2），验证切步后脏缓冲不泄漏
    const stepBtn = container.querySelector<HTMLElement>("[data-score-step]");
    expect(stepBtn).not.toBeNull();
    fireClick(stepBtn!);
    await flush(container);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-dirty")).toBe("true");
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-note-count")).toBe("2");

    // 切到窗口 B 无片段（s16，第 7–8 小节，窗口 24–32 拍）
    answerClipPayload = answerClipReceipt(false, "", { step_id: "s16", window: [24, 32] });
    rerender(practiceStepView("s16", [24, 32]), uiStateThreeSegments);
    await flushLong(container);

    expect(container.querySelector("[data-score-root]")).toBeNull();
    const newClipBtn = container.querySelector<HTMLElement>("[data-lesson-new-clip]");
    expect(newClipBtn).not.toBeNull();
    expect(newClipBtn!.textContent).toContain("第 7–8 小节");
    expect(capturedAnswerClipURLs.some((url) => url.includes("step_id=s16"))).toBe(true);

    // 切到窗口 C 有片段（s15，第 5–6 小节，窗口 16–24 拍）
    answerClipPayload = answerClipReceipt(true, "c-16-24", { step_id: "s15", window: [16, 24] });
    rerender(practiceStepView("s15", [16, 24]), uiStateThreeSegments);
    await flushLong(container);

    const rootC = container.querySelector("[data-score-root]");
    expect(rootC?.getAttribute("data-score-clip-id")).toBe("c-16-24");
    expect(rootC?.getAttribute("data-score-dirty")).toBe("false");
    expect(rootC?.getAttribute("data-score-note-count")).toBe("0");
    expect(measureNumbersOf(container)).toEqual(["5", "6"]);
    expect(measureTextsOf(container)).toEqual(["5", "6"]);
  });

  it("窗口 [24, 32] 绑定片段后：谱面小节号与题面一致（7、8），且不改动片段内音符数据", async () => {
    const uiWithFourth = shadowUIState([shadowClip("c-24-32", "24-32")]);
    notesByClipID["c-24-32"] = [{ id: "n-7", pitch: 74, start: 0, length: 1 }];
    answerClipPayload = answerClipReceipt(true, "c-24-32", { step_id: "s16", window: [24, 32] });

    const { container } = mount(practiceStepView("s16", [24, 32]), uiWithFourth);
    await flushLong(container);

    const root = container.querySelector("[data-score-root]");
    expect(root?.getAttribute("data-score-clip-id")).toBe("c-24-32");
    expect(measureNumbersOf(container)).toEqual(["7", "8"]);
    expect(measureTextsOf(container)).toEqual(["7", "8"]);
    // 内核模型数据不变（仍以片段相对 0 拍为起点）
    const model = JSON.parse(root?.getAttribute("data-score-model") ?? "{}") as { notes?: Array<{ startBeats: number }> };
    expect(model.notes?.[0]?.startBeats).toBe(0);
  });

  it("窗口 [24, 32] 空片段落音时状态行小节号显示「第 7 小节」，同一步相位推进保持绑定不丢失", async () => {
    const uiWithFourth = shadowUIState([shadowClip("c-24-32", "24-32")]);
    notesByClipID["c-24-32"] = [];
    answerClipPayload = answerClipReceipt(true, "c-24-32", { step_id: "s16", window: [24, 32] });

    const stepRhythm = practiceStepView("s16", [24, 32]);
    const { container, rerender } = mount(stepRhythm, uiWithFourth);
    await flushLong(container);

    const stepBtn = container.querySelector<HTMLElement>("[data-score-step]");
    expect(stepBtn).not.toBeNull();
    fireClick(stepBtn!);
    await flush(container);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-status")).toContain("第 7 小节第 1 拍");

    // 同一步从 rhythm 推进到 pitch：保持现有语义（不清空绑定、不重查 answer_clip）
    const callsBefore = capturedAnswerClipURLs.length;
    const stepPitch: ActiveStep = {
      ...stepRhythm,
      view: { ...stepRhythm.view, phase: "pitch" }
    };
    rerender(stepPitch, uiWithFourth);
    await flush(container);
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-24-32");
    expect(capturedAnswerClipURLs.length).toBe(callsBefore);
  });
});

function fireClick(el: HTMLElement): void {
  act(() => {
    el.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
}

// 566 EDITOR-GENERIC-PALETTE-1 A：PracticeStep 的编辑器入参由 StepView 数据
// 声明（answer_grid/answer_durations），不再按步种名硬编码。
describe("566：作答约束由 StepView 数据声明（不再按步种硬编码）", () => {
  function durValues(container: HTMLElement): string[] {
    return [...container.querySelectorAll<HTMLElement>("[data-score-dur]")].map(
      (el) => el.getAttribute("data-score-dur") ?? ""
    );
  }

  it("practice1 步无 answer_grid/answer_durations（旧文档）→ 缺省十六分网格+全时值面板（非八分）", async () => {
    answerClipPayload = answerClipReceipt(true, "c-0-8", { step_id: "s13", window: [0, 8] });
    const { container } = mount(practiceStepView("s13", [0, 8]), uiStateOneSegment);
    await flush(container);
    expect(container.querySelector("[data-score-root]")).not.toBeNull();
    // 旧实现按 kind 硬编码 practice1→eighth（面板只有 4/2）；数据缺省=十六分全时值面板。
    expect(durValues(container)).toEqual(["16", "12", "8", "6", "4", "3", "2", "1"]);
  });

  it("answer_grid=eighth → 面板八分网格（四分/八分）", async () => {
    answerClipPayload = answerClipReceipt(true, "c-0-8", { step_id: "s13", window: [0, 8] });
    const { container } = mount(practiceStepView("s13", [0, 8], { answer_grid: "eighth" }), uiStateOneSegment);
    await flush(container);
    expect(durValues(container)).toEqual(["4", "2"]);
  });

  it("answer_durations 声明 → 面板只给声明清单（保持声明顺序）", async () => {
    answerClipPayload = answerClipReceipt(true, "c-0-8", { step_id: "s13", window: [0, 8] });
    const { container } = mount(
      practiceStepView("s13", [0, 8], { answer_grid: "sixteenth", answer_durations: ["quarter", "eighth", "dotted_quarter"] }),
      uiStateOneSegment
    );
    await flush(container);
    expect(durValues(container)).toEqual(["4", "2", "6"]);
  });

  it("answer_durations 声明在八分网格下同样生效（声明是权威，不被网格口径改写）", async () => {
    answerClipPayload = answerClipReceipt(true, "c-0-8", { step_id: "s13", window: [0, 8] });
    const { container } = mount(
      practiceStepView("s13", [0, 8], { answer_grid: "eighth", answer_durations: ["eighth", "quarter"] }),
      uiStateOneSegment
    );
    await flush(container);
    expect(durValues(container)).toEqual(["2", "4"]);
  });
});
