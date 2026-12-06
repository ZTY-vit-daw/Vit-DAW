// @vitest-environment jsdom
// 555 合入前修正：题面（ExerciseStatement）挂 PracticeStep 顶部、各相位分支
// 之前——brief / rhythm / review 相位都可见；exercise 缺席不渲染；brief 相位
// 的通用说明与「开始作答」按钮保持不变、题面在其上方；编辑提示行只在编辑相位。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/api")>();
  return {
    ...actual,
    invokeAgent: async () => ({ status: "error", error: "not under test" }),
    fetchUIState: async () => ({ status: "ok", ui_context: {} })
  };
});
import { PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { StepExercise, StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

const exercise: StepExercise = {
  task: "在答题一上写一条 8 拍自由曲线：先用同一音高写节奏，再拖动改出音高起伏。",
  scope: "4/4 · 8 拍",
  reference: "我向党来唱支歌",
  criteria: ["全部音符落在八分网格上"]
};

function stepView(phase: string, withExercise: boolean, mode: "work" | "review" = "work"): ActiveStep {
  const view: StepView = {
    step_id: "s13_form_free_curve",
    kind: "practice1_form",
    title: "实践一 自由曲线",
    state: "active",
    phase: phase as StepView["phase"],
    attempt: 0,
    click_enabled: false,
    ...(withExercise ? { exercise } : {})
  };
  return { view, payload: null, teach: null, mode, presetApplied: false };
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

function mount(step: ActiveStep): { container: HTMLElement } {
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
        uiState: null,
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

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  document.body.textContent = "";
});

describe("555 题面挂步面顶部（各相位可见）", () => {
  it("brief 相位：题面在场且位于通用说明与「开始作答」之前；按钮与说明不变；无编辑提示行", () => {
    const { container } = mount(stepView("brief", true));
    const statement = container.querySelector("[data-lesson-exercise]");
    const brief = container.querySelector("[data-lesson-brief]");
    expect(statement).not.toBeNull();
    expect(brief).not.toBeNull();
    // 题面在通用说明块之前（brief 跟随题面）
    expect(statement!.compareDocumentPosition(brief!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(container.querySelector("[data-lesson-exercise-task]")?.textContent).toBe(exercise.task);
    // brief 相位原有内容不变
    const continueButton = container.querySelector<HTMLElement>("[data-lesson-continue]");
    expect(continueButton).not.toBeNull();
    expect(continueButton!.textContent).toContain("开始作答");
    expect(container.querySelector("[data-lesson-brief]")?.textContent).toContain("两步作答");
    // 提示行只在编辑相位出现
    expect(container.querySelector("[data-lesson-editor-hint]")).toBeNull();
  });

  it("rhythm 相位：题面在场（编辑器上方）且提示行在场", () => {
    const { container } = mount(stepView("rhythm", true));
    const statement = container.querySelector("[data-lesson-exercise]");
    const editor = container.querySelector("[data-lesson-practice-editor-present='true']");
    expect(statement).not.toBeNull();
    expect(editor).not.toBeNull();
    expect(statement!.compareDocumentPosition(editor!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(container.querySelector("[data-lesson-editor-hint]")).not.toBeNull();
  });

  it("review 相位：题面在场（回看也能看到题目）", () => {
    const { container } = mount(stepView("rhythm", true, "review"));
    expect(container.querySelector("[data-lesson-exercise]")).not.toBeNull();
    expect(container.querySelector("[data-lesson-editor-hint]")).toBeNull();
  });

  it("exercise 缺席：brief / rhythm 相位都不渲染题面（既有形态零变化）", () => {
    for (const phase of ["brief", "rhythm"]) {
      const { container } = mount(stepView(phase, false));
      expect(container.querySelector("[data-lesson-exercise]")).toBeNull();
    }
  });
});
