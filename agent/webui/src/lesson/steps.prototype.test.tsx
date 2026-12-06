// @vitest-environment jsdom
// 586 PRACTICE2-PROTOTYPE-SEED-1：实践二（practice2_technique）原型披露与
// 「把原型放进答题轨」。
//
// 覆盖卡面自动门：
//   1) 实践二步显示「原型（两小节，7 个音）」卡片（7 个音符行）与判分口径
//      「原型的音高按顺序都要保留」；
//   2) 空答题轨点「把原型放进答题轨」→ 走既有「新建片段」路径（insert_midi_clip，
//      start=0/length=8/time_unit=beats）→ createAgentScoreBridge 的
//      apply_midi_note_patch（time_unit=beats、operations[].insert_note）写入 7 音
//      → 编辑器绑定新片段并显示 7 个音；
//   3) 答题轨已有片段（已有内容）→ 不新建、不写入，提示「答题轨里已有内容，未改动」；
//   4) 手法只渲染前三种（加花 / 改变节奏 / 旋律移位并作节奏变化），第 4 项不出现；
//   5) 原型披露缺席（引擎 fail-honest）→ 不渲染原型卡（旧回执形态零变化）。
//
// 测试输入照引擎 JSON 键形状写（StepView.reference_key / reference_notes[]:
// start_beats / duration_beats / pitch；与 lessonrun StepView 逐字对齐）。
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
          time_signature_numerator: 4,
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
    return { status: "ok", result: { start_seconds: 0, length_seconds: 4 } }; // 4s @120bpm = 8 拍（2 小节 4/4）
  }
  if (req.tool === "insert_midi_clip") {
    return { status: "ok", result: { clip_id: "c-prototype" } };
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

import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";
import type { StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

// seed manifest exercise2-prototype 的 7 音（引擎 StepView.reference_notes 镜像）。
const PROTOTYPE_NOTES = [
  { start_beats: 0, duration_beats: 1, pitch: 60 },
  { start_beats: 1, duration_beats: 1, pitch: 64 },
  { start_beats: 2, duration_beats: 1, pitch: 62 },
  { start_beats: 3, duration_beats: 1, pitch: 67 },
  { start_beats: 4, duration_beats: 1, pitch: 64 },
  { start_beats: 5, duration_beats: 1, pitch: 69 },
  { start_beats: 6, duration_beats: 2, pitch: 67 }
];

function practice2Step(overrides: Partial<StepView> = {}): ActiveStep {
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
      reference_notes: PROTOTYPE_NOTES,
      ...overrides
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
  };
}

function uiState(clips: Array<Record<string, unknown>> = []): AgentUIState {
  return {
    project: { project_path: "fixture.vit" },
    tracks: [{ track_id: "t-answer-2", name: "答题二", clips }]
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

function flush(times = 8): void {
  for (let i = 0; i < times; i += 1) {
    act(() => {
      // 同步 act：让已 resolve 的 mock promise 的 then 回调在本次调用内落定。
    });
  }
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

describe("586 实践二原型卡（显示 + 判分口径）", () => {
  it("实践二步显示「原型（两小节，7 个音）」卡片、7 个音符行与「音高按顺序都要保留」口径", () => {
    const { container } = mount(practice2Step(), uiState());
    const card = container.querySelector("[data-lesson-prototype]");
    expect(card).not.toBeNull();
    expect(card!.textContent).toContain("原型（两小节，7 个音）");
    const rows = [...container.querySelectorAll("[data-lesson-reference-note]")];
    expect(rows).toHaveLength(7);
    expect(rows[0].textContent).toContain("C4");
    expect(rows[6].textContent).toContain("G4");
    expect(card!.textContent).toContain("原型的音高按顺序都要保留");
    expect(container.querySelector("[data-lesson-prototype-insert]")).not.toBeNull();
  });

  it("原型披露缺席（引擎 fail-honest）→ 不渲染原型卡（旧回执形态零变化）", () => {
    const { container } = mount(practice2Step({ reference_key: undefined, reference_notes: undefined }), uiState());
    expect(container.querySelector("[data-lesson-prototype]")).toBeNull();
    expect(container.querySelector("[data-lesson-prototype-insert]")).toBeNull();
  });
});

describe("586 一键把原型放进答题轨", () => {
  it("空答题轨：新建片段 + insert_note×7（time_unit=beats）写入，编辑器绑定并显示 7 音", async () => {
    const { container } = mount(practice2Step(), uiState());
    await flushAsync();
    fireClick(container.querySelector<HTMLElement>("[data-lesson-prototype-insert]"));
    await flushAsync(16);

    const inserts = capturedInvokes.filter((row) => row.tool === "insert_midi_clip");
    expect(inserts).toHaveLength(1);
    expect(inserts[0].args).toMatchObject({ track_id: "t-answer-2", start: 0, length: 8, time_unit: "beats" });

    const patches = capturedInvokes.filter((row) => row.tool === "apply_midi_note_patch");
    expect(patches).toHaveLength(1);
    expect(patches[0].args?.time_unit).toBe("beats");
    expect(patches[0].args?.clip_id).toBe("c-prototype");
    const operations = patches[0].args?.operations as Array<Record<string, unknown>>;
    expect(operations).toHaveLength(7);
    expect(operations.map((operation) => operation.op)).toEqual(Array(7).fill("insert_note"));
    expect(operations.map((operation) => operation.pitch)).toEqual([60, 64, 62, 67, 64, 69, 67]);
    expect(operations.map((operation) => operation.start)).toEqual([0, 1, 2, 3, 4, 5, 6]);
    expect(operations.map((operation) => operation.length)).toEqual([1, 1, 1, 1, 1, 1, 2]);

    const root = container.querySelector("[data-score-root]");
    expect(root?.getAttribute("data-score-clip-id")).toBe("c-prototype");
    expect(root?.getAttribute("data-score-note-count")).toBe("7");
    const status = container.querySelector("[data-lesson-prototype-status]");
    expect(status?.textContent).toContain("已把原型放进答题轨（7 个音）");
  });

  it("答题轨已有片段：不新建、不写入，提示「答题轨里已有内容，未改动」", async () => {
    notesByClipID["c-existing"] = [{ id: "n-existing", pitch: 72, start: 0, length: 1 }];
    const { container } = mount(practice2Step(), uiState([shadowClip("c-existing", "已有片段")]));
    await flushAsync(12);
    // practice2 无判定窗口 → 绑定答题轨首个片段（既有 560 语义）。
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("c-existing");
    const before = writes().length;
    fireClick(container.querySelector<HTMLElement>("[data-lesson-prototype-insert]"));
    await flushAsync(12);
    expect(writes().length).toBe(before);
    const status = container.querySelector("[data-lesson-prototype-status]");
    expect(status?.textContent).toContain("答题轨里已有内容，未改动");
    // 既有内容不被改动（编辑器仍 1 音）。
    expect(container.querySelector("[data-score-root]")?.getAttribute("data-score-note-count")).toBe("1");
  });
});

describe("586 手法只显示前三种", () => {
  it("technique 相位只渲染 3 项（加花 / 改变节奏 / 旋律移位并作节奏变化），第 4 项不出现", () => {
    const { container } = mount(practice2Step(), uiState());
    const options = [...container.querySelectorAll("[data-lesson-technique]")];
    expect(options).toHaveLength(3);
    expect(options.map((option) => option.getAttribute("data-lesson-technique"))).toEqual([
      "ornament",
      "rhythm_change",
      "melody_shift"
    ]);
    const text = container.querySelector("[data-lesson-techniques]")?.textContent ?? "";
    expect(text).toContain("加花");
    expect(text).toContain("改变节奏");
    expect(text).toContain("旋律移位并作节奏变化");
    expect(container.querySelector('[data-lesson-technique="amplify_meter_change"]')).toBeNull();
  });
});
