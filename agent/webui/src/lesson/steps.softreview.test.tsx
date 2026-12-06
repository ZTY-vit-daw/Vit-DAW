// @vitest-environment jsdom
// FIX-PRACTICE-UI-2（2026-12-05 用户手测）：软条件评议区位置。
//
// 旧行为：SoftReviewRegion 在实践步内部、提交区（说明/提交/返听/硬条件/快照）之后。
// 用户要求「谱例下面、下一实践行上面」，作为离底栏最近的回复点。按 lead 2026-12-05
// 15:0x 裁定取 A 案：紧接实践编辑器卡（含「写入内核…」底栏）之后、说明/提交/
// 下一题行之前——现有单步 DOM 里这就是「谱例下、下一实践行上」。
//
// 本测试钉 DOM 顺序（稳定 data 选择器）：
//   [data-lesson-editor-card]（编辑器卡）
//     < [data-lesson-soft-review]（软评议根）
//       < [data-lesson-explanation]（说明）
//       < [data-lesson-submit-practice]（提交）
//       < [data-lesson-conditions]（硬条件）
// 且软评议不再位于提交区之后（旧位置的 DOM 顺序断言必须为假）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return {
    ...actual,
    invokeAgent: async (...args: unknown[]) => {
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
      if (req.tool === "get_midi_clip_notes") return { status: "ok", result: { notes: [] } };
      if (req.tool === "get_midi_clip_data") return { status: "ok", result: { start_seconds: 0, length_seconds: 4 } };
      return { status: "ok", result: {} };
    },
    fetchUIState: async () => ({ status: "ok", ui_context: {} })
  };
});

import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { AgentUIState } from "../types";
import type { PracticeReceipt, StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

function shadowClip(clipID: string): Record<string, unknown> {
  return {
    id: clipID,
    clip_id: clipID,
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
  };
}

// 目录已就绪：答题一有一个片段 → 实践步绑定编辑器卡（谱例）在场。
function uiState(): AgentUIState {
  return {
    status: "ok",
    project: { project_path: "fixture.vit" },
    tracks: [{ track_id: "t-answer", name: "答题一", clips: [shadowClip("c-answer")] }]
  } as unknown as AgentUIState;
}

function practiceStep(): ActiveStep {
  const view: StepView = {
    step_id: "s13_form_free_curve",
    kind: "practice1_form",
    title: "实践一·自由曲线",
    state: "active",
    phase: "rhythm",
    attempt: 0,
    click_enabled: false
  };
  return { view, payload: null, teach: null, mode: "work", presetApplied: false };
}

// 一次未过提交后的回执：软条件评议已排队（A7）。
const PRACTICE_RECEIPT: PracticeReceipt = {
  ok: true,
  outcome: "retry",
  snapshot: { snapshot_id: "snap-1", seq: 1, step_id: "s13_form_free_curve", phase: "rhythm", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
  judgment: { pass: false, conditions: [{ id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" }] },
  soft_review_id: "rv-1"
};

const feedback: StepFeedback = {
  outcome: null,
  hint: null,
  highlight: null,
  highlightMaterials: null,
  equivalent: null,
  practice: PRACTICE_RECEIPT,
  softReviewChoice: "",
  doneResult: null,
  nextStep: null
};

const noop = () => {};
const mountedRoots: Root[] = [];

function mount(): { container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(PracticeStep, {
        step: practiceStep(),
        feedback,
        busy: false,
        uiState: uiState(),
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

async function flush(times = 8): Promise<void> {
  for (let index = 0; index < times; index += 1) {
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
  }
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

/** a 在 b 之前（b follows a）。 */
function before(a: Element | null, b: Element | null): boolean {
  if (!a || !b) return false;
  return (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
}

describe("FIX-PRACTICE-UI-2 软评议区在谱例下、说明/提交/下一题行上", () => {
  it("DOM 顺序：编辑器卡 < 软评议 < 说明 < 提交 < 硬条件（不再排在提交区之后）", async () => {
    const { container } = mount();
    await flush();

    const editorCard = container.querySelector("[data-lesson-editor-card]");
    const editorRegion = container.querySelector("[data-lesson-practice-editor-present='true']");
    const soft = container.querySelector("[data-lesson-soft-review]");
    const explanation = container.querySelector("[data-lesson-explanation]");
    const submit = container.querySelector("[data-lesson-submit-practice='rhythm']");
    const conditions = container.querySelector("[data-lesson-conditions]");

    expect(editorRegion).not.toBeNull();
    expect(editorCard).not.toBeNull();
    expect(editorRegion!.contains(editorCard!)).toBe(true);
    expect(soft).not.toBeNull();
    expect(soft!.getAttribute("data-lesson-soft-review")).toBe("rv-1");
    expect(soft!.getAttribute("data-lesson-soft-review-status")).toBe("pending");
    expect(explanation).not.toBeNull();
    expect(submit).not.toBeNull();
    expect(conditions).not.toBeNull();

    // 目标位置：谱例（编辑器卡）之后、说明/提交/硬条件之前。
    expect(before(editorCard, soft)).toBe(true);
    expect(before(soft, explanation)).toBe(true);
    expect(before(soft, submit)).toBe(true);
    expect(before(soft, conditions)).toBe(true);
    // 旧位置（提交区之后）必须不再成立。
    expect(before(submit, soft)).toBe(false);
    expect(before(conditions, soft)).toBe(false);

    // 回复点本身在卷：保留观点/同意并继续。
    expect(container.querySelector("[data-lesson-continue-keep-opinion]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-continue-proceed]")).not.toBeNull();
  });

  it("评议已记录（chosen）仍在该位置、状态 recorded（只换文案不改顺序）", async () => {
    const { container } = mount();
    // rerender 同根：把 chosen 改成 keep_opinion。
    await flush(2);
    const root = mountedRoots[0];
    act(() => {
      root.render(
        createElement(PracticeStep, {
          step: practiceStep(),
          feedback: { ...feedback, softReviewChoice: "keep_opinion" },
          busy: false,
          uiState: uiState(),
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
    await flush();
    const soft = container.querySelector("[data-lesson-soft-review]");
    expect(soft).not.toBeNull();
    expect(soft!.getAttribute("data-lesson-soft-review-status")).toBe("recorded");
    expect(before(container.querySelector("[data-lesson-editor-card]"), soft)).toBe(true);
    expect(before(soft, container.querySelector("[data-lesson-submit-practice='rhythm']"))).toBe(true);
  });
});
