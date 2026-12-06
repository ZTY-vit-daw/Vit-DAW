// @vitest-environment jsdom
// 588 PRACTICE3-REFERENCE-CARD-1（+593 PRACTICE3-LISTEN-RHYTHM-USE-1）：实践三
// 「先听《三十里铺》原旋律、再用参照节奏写」——参照节奏卡 + 一键放进答题轨。
//
// 593 用户现场判定：**试听=原旋律片段**，参照节奏不是用来听的、是放进答题轨
// 写的。覆盖卡面自动门：
//   1) 实践三参照区**先**渲染「试听：《三十里铺》前两句（原旋律）」
//      MaterialAudition（路径=reference_melody_audio_path，播放按钮可用）；
//   2) **后**渲染「参照节奏（八小节，22 个音，2/4）」卡——FIX-PRACTICE3-REFERENCE-
//      TEXT-1（用户 2026-12-05）起改为**文字题面**：一行摘要「参照节奏已预置
//      （八小节 / 2/4）」+ StepView.exercise.task 正文；**不再逐音罗列 22 行**
//      「第 x 拍起」；**卡内不再有试听按钮**（即使引擎仍下发 588 的 reference_audio_path）；
//   3) melody 路径缺席 → 如实「试听未就绪（缺少渲染件）」而不是假按钮；
//   4) 空答题轨点「把参照节奏放进答题轨」→ 既有「新建片段」路径
//      （insert_midi_clip，start=0/length=16/time_unit=beats）→
//      createAgentScoreBridge.insertNotes（time_unit=beats、insert_note×22、
//      pitch 全 60）→ 回读核对后编辑器绑定并显示 22 音；
//   5) 答题轨已有片段（已有内容）→ 不新建、不写入，提示「答题轨里已有内容，未改动」；
//   6) 参照披露缺席（引擎 fail-honest）→ 不渲染参照卡；原旋律试听独立保留；
//   7) 实践二原型卡保持 586 原样（7 音逐音行、原型标题、无原旋律/参照试听位）。
//
// 测试输入照引擎 JSON 键形状写（StepView.reference_key / reference_notes[]:
// start_beats / duration_beats / pitch / reference_melody_audio_path；与
// lessonrun StepView 逐字对齐）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

const capturedInvokes: Array<{ tool?: string; args?: Record<string, unknown> }> = [];
const notesByClipID: Record<string, Array<{ id: string; pitch: number; start: number; length: number }>> = {};

const invokeAgentMock = vi.fn(async (...args: unknown[]) => {
  const req = (args[0] ?? {}) as { tool?: string; args?: Record<string, unknown> };
  capturedInvokes.push(req);
  if (req.tool === "analyze_midi_transformations") {
    return {
      status: "ok",
      result: {
        music_context_echo: {
          tempo_bpm: 120,
          time_signature_numerator: 2,
          time_signature_denominator: 4,
          tempo_setting_count: 1,
          time_sig_setting_count: 1
        }
      }
    };
  }
  if (req.tool === "get_midi_clip_notes") {
    const clipID = String(req.args?.clip_id ?? "");
    return { status: "ok", result: { notes: notesByClipID[clipID] ?? [] } };
  }
  if (req.tool === "get_midi_clip_data") {
    // 8s @120bpm = 16 拍（2/4 八小节 = 实践三判定窗口）。
    return { status: "ok", result: { start_seconds: 0, length_seconds: 8 } };
  }
  if (req.tool === "insert_midi_clip") {
    return { status: "ok", result: { clip_id: "c-reference" } };
  }
  if (req.tool === "apply_midi_note_patch") {
    const clipID = String(req.args?.clip_id ?? "");
    const operations = Array.isArray(req.args?.operations) ? (req.args.operations as Array<Record<string, unknown>>) : [];
    notesByClipID[clipID] = operations.map((operation, index) => ({
      id: `n-${index + 1}`,
      pitch: Number(operation.pitch),
      start: Number(operation.start),
      length: Number(operation.length)
    }));
    return { status: "ok", result: { ok: true } };
  }
  return { status: "ok", result: {} };
});

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return {
    ...actual,
    invokeAgent: (...args: unknown[]) => invokeAgentMock(...(args as [])),
    fetchUIState: async () => ({ status: "ok", ui_context: {} })
  };
});

// answer_clip 只读查询：本文件场景都没有真实片段 → found=false（落回新建路径）。
vi.stubGlobal(
  "fetch",
  vi.fn(async (input: RequestInfo | URL): Promise<Response> => {
    const url = String(input);
    if (url.includes("/agent/lesson/answer_clip")) {
      return new Response(
        JSON.stringify({ ok: true, found: false, step_id: "s18_reference", answer_track: "答题三", window: [0, 16] }),
        { status: 200, headers: { "Content-Type": "application/json" } }
      );
    }
    throw new Error(`unexpected fetch: ${url}`);
  })
);

import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";
import type { StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

// seed manifest sanhilipu-first-two-phrases-rhythm 的 22 音（起拍/时值按拍；
// 引擎 StepView.reference_notes 镜像；pitch 呈现统一 60=C4 同音占位）。
const REFERENCE_STARTS = [
  0, 0.5, 1.5, 2, 2.5, 3.5, 4, 4.75, 5, 5.5, 6,
  8, 8.5, 9.5, 10, 10.5, 11.5, 12, 12.75, 13, 13.5, 14
];
const REFERENCE_DURATIONS = [
  0.5, 1, 0.5, 0.5, 1, 0.5, 0.75, 0.25, 0.5, 0.5, 2,
  0.5, 1, 0.5, 0.5, 1, 0.5, 0.75, 0.25, 0.5, 0.5, 2
];
const REFERENCE_NOTES = REFERENCE_STARTS.map((startBeats, index) => ({
  start_beats: startBeats,
  duration_beats: REFERENCE_DURATIONS[index],
  pitch: 60
}));

// seed manifest exercise2-prototype 的 7 音（586 镜像，用于回归「不受 588 影响」）。
const PROTOTYPE_NOTES = [
  { start_beats: 0, duration_beats: 1, pitch: 60 },
  { start_beats: 1, duration_beats: 1, pitch: 64 },
  { start_beats: 2, duration_beats: 1, pitch: 62 },
  { start_beats: 3, duration_beats: 1, pitch: 67 },
  { start_beats: 4, duration_beats: 1, pitch: 64 },
  { start_beats: 5, duration_beats: 1, pitch: 69 },
  { start_beats: 6, duration_beats: 2, pitch: 67 }
];

function practice3Step(overrides: Partial<StepView> = {}): ActiveStep {
  return {
    view: {
      step_id: "s18_reference",
      kind: "practice3_reference",
      title: "实践三·参照《三十里铺》节奏写八小节",
      state: "active",
      phase: "rhythm",
      attempt: 0,
      click_enabled: true,
      answer_window: [0, 16],
      reference_key: "sanshilipu-first-two-phrases-rhythm",
      reference_notes: REFERENCE_NOTES,
      // 593：试听位=《三十里铺》前两句原旋律（引擎固定 ref 解析出的 wav 路径）。
      reference_melody_audio_path: "D:/fixtures/reference-sanshilipu-melody-v2.wav",
      // 588 的节奏 wav 字段仍在（引擎兼容披露）；593 后节奏卡不得再拿它做试听。
      reference_audio_path: "D:/fixtures/sanshilipu-first-two-phrases-rhythm.wav",
      // FIX-PRACTICE3-REFERENCE-TEXT-1：参照卡文字题面来自 design/document s18
      // exercise（内容线 2026-12-05 已改为「答题三已预置…」文案）——这里按其形状钉住。
      exercise: {
        task: "答题三已预置《三十里铺》前两句参照节奏（八小节，2/4）。先照这个节奏写满八小节，再给每个音写音高，自选旋律线，提交说明。",
        scope: "2/4 拍，第 1–8 小节（共 16 拍）",
        reference: "参照节奏已预置（八小节 / 2/4）；教材第 30 页编创实践三与《三十里铺》前两句的谱。",
        criteria: ["填满八小节（16 拍）", "每个音的起点落在十六分音符的格子上"]
      },
      ...overrides
    },
    payload: null,
    teach: null,
    mode: "work",
    presetApplied: false
  };
}

function practice2Step(): ActiveStep {
  return {
    view: {
      step_id: "s17_technique",
      kind: "practice2_technique",
      title: "实践二·用一种手法发展一段旋律",
      state: "active",
      phase: "technique",
      attempt: 0,
      click_enabled: true,
      reference_key: "exercise2-prototype",
      reference_notes: PROTOTYPE_NOTES
    },
    payload: null,
    teach: null,
    mode: "work",
    presetApplied: false
  };
}

// 影子片段行（真实键集合；只有秒、无拍键——562 纪律）。
function shadowClip(clipID: string, name: string): Record<string, unknown> {
  return {
    id: clipID,
    clip_id: clipID,
    clip_state_revision: 7,
    name,
    clip_type: "midi",
    start_seconds: 0,
    end_seconds: 8,
    length_seconds: 8,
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

function uiState(clips: Array<Record<string, unknown>> = []): AgentUIState {
  return {
    project: { project_path: "fixture.vit" },
    tracks: [{ track_id: "t-answer-3", name: "答题三", clips }]
  } as unknown as AgentUIState;
}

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
const noop = () => {};

const mountedRoots: Root[] = [];

function mount(step: ActiveStep, state: AgentUIState): { container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(PracticeStep, {
        step,
        feedback,
        busy: false,
        uiState: state,
        explanation: "",
        onExplanationChange: noop,
        technique: "",
        onTechniqueChange: noop,
        onSubmitPractice: noop,
        onContinue: noop,
        onNextStep: noop,
        onSoftReviewChoice: noop,
        identity,
        preset: null
      })
    );
  });
  return { container };
}

async function flushAsync(times = 8): Promise<void> {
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

function writes(): Array<{ tool?: string; args?: Record<string, unknown> }> {
  return capturedInvokes.filter((row) => row.tool === "insert_midi_clip" || row.tool === "apply_midi_note_patch");
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  capturedInvokes.length = 0;
  for (const key of Object.keys(notesByClipID)) delete notesByClipID[key];
  document.body.textContent = "";
});

describe("593 实践三：先听原旋律、再用参照节奏", () => {
  it("先渲染「试听：《三十里铺》前两句（原旋律）」，后渲染参照节奏卡（22 音；卡内无试听按钮）", () => {
    const { container } = mount(practice3Step(), uiState());

    // 1) 原旋律试听：MaterialAudition 真控件（510 材料试听面），路径来自
    //    reference_melody_audio_path；缺件披露行不出现。
    const melody = container.querySelector("[data-lesson-reference-melody]");
    expect(melody).not.toBeNull();
    expect(melody!.querySelector("[data-material-audition='试听：《三十里铺》前两句（原旋律）']")).not.toBeNull();
    const melodyPlay = melody!.querySelector<HTMLButtonElement>("[data-material-audition-play-toggle]");
    expect(melodyPlay).not.toBeNull();
    expect(melodyPlay!.disabled).toBe(false);
    expect(container.querySelector("[data-lesson-reference-melody-missing]")).toBeNull();

    // 2) 参照节奏卡在试听之后（DOM 顺序：先听后用）。
    const card = container.querySelector<HTMLElement>("[data-lesson-prototype]");
    expect(card).not.toBeNull();
    expect(melody!.compareDocumentPosition(card!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(container.querySelector("[data-lesson-prototype-title]")?.textContent).toBe("参照节奏（八小节，22 个音，2/4）");

    // FIX-PRACTICE3-REFERENCE-TEXT-1（用户 2026-12-05 裁定）：参照卡改文字题面——
    // 不再逐音罗列 22 行「第 x 拍起」；一行摘要 + design/document s18 task 正文。
    expect(container.querySelectorAll("[data-lesson-reference-note]")).toHaveLength(0);
    expect(container.querySelector("[data-lesson-prototype-notes]")).toBeNull();
    expect(container.querySelector("[data-lesson-reference-summary]")?.textContent).toBe("参照节奏已预置（八小节 / 2/4）");
    const referenceTask = container.querySelector("[data-lesson-reference-task]")?.textContent ?? "";
    expect(referenceTask).toContain("答题三已预置");
    expect(referenceTask).toContain("先照这个节奏写满八小节");
    expect(referenceTask).toContain("再给每个音写音高");
    expect(referenceTask).toContain("提交说明");
    const cardText = card!.textContent ?? "";
    expect(cardText).not.toContain("第 1 拍起");
    expect(cardText).not.toContain("第 1.5 拍起");
    expect(cardText).not.toContain("第 7 拍起");
    expect(cardText).not.toContain("第 15 拍起");

    // 3) 参照节奏卡不再有试听按钮：节奏不是用来听的、是用来放进答题轨写的
    //    （即使引擎仍兼容下发 588 的 reference_audio_path）。
    expect(card!.querySelector("[data-material-audition]")).toBeNull();
    expect(card!.querySelector("[data-lesson-reference-audition]")).toBeNull();
    expect(card!.querySelector("[data-lesson-reference-audition-missing]")).toBeNull();

    const insertButton = container.querySelector<HTMLElement>("[data-lesson-prototype-insert]");
    expect(insertButton?.textContent).toContain("把参照节奏放进答题轨");
  });

  it("melody 路径缺席（无渲染件/无映射）→ 不出试听按钮，如实「试听未就绪（缺少渲染件）」", () => {
    const { container } = mount(practice3Step({ reference_melody_audio_path: undefined }), uiState());
    expect(container.querySelector("[data-lesson-reference-melody]")).not.toBeNull();
    expect(container.querySelector("[data-material-audition]")).toBeNull();
    expect(container.querySelector("[data-lesson-reference-melody-missing]")?.textContent).toContain(
      "试听未就绪（缺少渲染件）"
    );
    // 参照节奏卡照常渲染（文字题面），仍无试听按钮与逐音列表。
    expect(container.querySelector("[data-lesson-prototype-title]")?.textContent).toContain("参照节奏");
    expect(container.querySelectorAll("[data-lesson-reference-note]")).toHaveLength(0);
    expect(container.querySelector("[data-lesson-reference-summary]")?.textContent).toContain("参照节奏已预置");
    expect(container.querySelector("[data-lesson-prototype]")?.querySelector("[data-material-audition]")).toBeNull();
  });

  it("文字题面来自 StepView.exercise.task（内容线改文案即生效，不在卡里硬编码）", () => {
    const { container } = mount(
      practice3Step({
        exercise: {
          task: "自定义题面：先写满八小节，再给每个音写音高。",
          scope: "2/4 拍，第 1–8 小节（共 16 拍）",
          reference: "教材第 30 页",
          criteria: ["填满八小节（16 拍）"]
        }
      }),
      uiState()
    );
    expect(container.querySelector("[data-lesson-reference-task]")?.textContent).toBe(
      "自定义题面：先写满八小节，再给每个音写音高。"
    );
    expect(container.querySelector("[data-lesson-reference-summary]")?.textContent).toBe("参照节奏已预置（八小节 / 2/4）");
    expect(container.querySelectorAll("[data-lesson-reference-note]")).toHaveLength(0);
  });

  it("参照披露缺席（引擎 fail-honest）→ 不渲染参照卡；原旋律试听独立保留（节奏表缺席也能听原曲）", () => {
    const { container } = mount(
      practice3Step({ reference_key: undefined, reference_notes: undefined, reference_audio_path: undefined }),
      uiState()
    );
    expect(container.querySelector("[data-lesson-prototype]")).toBeNull();
    expect(container.querySelector("[data-lesson-prototype-insert]")).toBeNull();
    expect(container.querySelector("[data-material-audition='试听：《三十里铺》前两句（原旋律）']")).not.toBeNull();
  });

  // FEAT-AUDITION-CLICK-TOGGLE-1：父组件把 StepView.click_enabled / click_locked
  // 传给原旋律试听卡——开关初值=步 click 真值；节点 locks 含 metronome 时禁用。
  it("原旋律试听开关初值=StepView.click_enabled；click_locked 时禁用（本步固定）", () => {
    const on = mount(practice3Step(), uiState());
    const toggle = on.container.querySelector<HTMLButtonElement>("[data-material-audition-click-toggle]");
    expect(toggle).not.toBeNull();
    expect(toggle!.getAttribute("aria-checked")).toBe("true");
    expect(toggle!.disabled).toBe(false);
    expect(toggle!.getAttribute("data-material-audition-click-locked")).toBeNull();

    const locked = mount(practice3Step({ click_locked: true }), uiState());
    const lockedToggle = locked.container.querySelector<HTMLButtonElement>("[data-material-audition-click-toggle]");
    expect(lockedToggle).not.toBeNull();
    expect(lockedToggle!.disabled).toBe(true);
    expect(lockedToggle!.getAttribute("data-material-audition-click-locked")).toBe("true");
    expect(lockedToggle!.textContent).toContain("本步固定");
  });
});

describe("588/593 一键把参照节奏放进答题轨", () => {
  it("空答题轨：新建片段（start=0/length=16）+ insert_note×22（pitch 全 60）写入，编辑器绑定并显示 22 音", async () => {
    const { container } = mount(practice3Step(), uiState());
    await flushAsync();
    fireClick(container.querySelector<HTMLElement>("[data-lesson-prototype-insert]"));
    await flushAsync(16);

    const inserts = capturedInvokes.filter((row) => row.tool === "insert_midi_clip");
    expect(inserts).toHaveLength(1);
    expect(inserts[0].args).toMatchObject({ track_id: "t-answer-3", start: 0, length: 16, time_unit: "beats" });

    const patches = capturedInvokes.filter((row) => row.tool === "apply_midi_note_patch");
    expect(patches).toHaveLength(1);
    expect(patches[0].args?.time_unit).toBe("beats");
    expect(patches[0].args?.clip_id).toBe("c-reference");
    const operations = patches[0].args?.operations as Array<Record<string, unknown>>;
    expect(operations).toHaveLength(22);
    expect(operations.map((operation) => operation.op)).toEqual(Array(22).fill("insert_note"));
    expect(operations.map((operation) => operation.pitch)).toEqual(Array(22).fill(60));
    expect(operations.map((operation) => operation.start)).toEqual(REFERENCE_STARTS);
    expect(operations.map((operation) => operation.length)).toEqual(REFERENCE_DURATIONS);

    const root = container.querySelector("[data-score-root]");
    expect(root?.getAttribute("data-score-clip-id")).toBe("c-reference");
    expect(root?.getAttribute("data-score-note-count")).toBe("22");
    const status = container.querySelector("[data-lesson-prototype-status]");
    expect(status?.textContent).toContain("已把参照节奏放进答题轨（22 个音）");
  });

  it("答题轨已有片段：不新建、不写入，提示「答题轨里已有内容，未改动」且既有内容不变", async () => {
    notesByClipID["c-existing"] = [{ id: "n-existing", pitch: 72, start: 0, length: 1 }];
    const { container } = mount(practice3Step(), uiState([shadowClip("c-existing", "已有片段")]));
    await flushAsync(12);
    const before = writes().length;
    fireClick(container.querySelector<HTMLElement>("[data-lesson-prototype-insert]"));
    await flushAsync(12);
    expect(writes().length).toBe(before);
    expect(container.querySelector("[data-lesson-prototype-status]")?.textContent).toContain(
      "答题轨里已有内容，未改动"
    );
    // 既有片段未被覆盖/追加（目录里仍只有那 1 个音；没有新建片段）。
    expect(notesByClipID["c-existing"]).toHaveLength(1);
    expect(notesByClipID["c-reference"]).toBeUndefined();
    expect(capturedInvokes.filter((row) => row.tool === "insert_midi_clip")).toHaveLength(0);
  });
});

// FIX-PRACTICE-UI-2：实践二的答题轨是「答题二」——本组必须给到该轨的已就绪目录，
// 否则目录三态门处于 loading，「放进答题轨」按钮按新契约置灰并显示进度（未就绪
// ≠失败）；本组只验原型卡呈现不变，不验目录门。
function uiStatePractice2(): AgentUIState {
  return {
    project: { project_path: "fixture.vit" },
    tracks: [{ track_id: "t-answer-2", name: "答题二", clips: [] }]
  } as unknown as AgentUIState;
}

describe("586/593 实践二原型卡不变", () => {
  it("实践二仍显示原型卡（两小节，7 个音），无原旋律/参照试听位", () => {
    const { container } = mount(practice2Step(), uiStatePractice2());
    expect(container.querySelector("[data-lesson-prototype-title]")?.textContent).toBe("原型（两小节，7 个音）");
    expect(container.querySelectorAll("[data-lesson-reference-note]")).toHaveLength(7);
    expect(container.querySelector("[data-lesson-reference-melody]")).toBeNull();
    expect(container.querySelector("[data-material-audition]")).toBeNull();
    expect(container.querySelector("[data-lesson-reference-audition]")).toBeNull();
    expect(container.querySelector("[data-lesson-reference-audition-missing]")).toBeNull();
    expect(container.querySelector("[data-lesson-prototype-insert]")?.textContent).toContain("把原型放进答题轨");
  });
});
