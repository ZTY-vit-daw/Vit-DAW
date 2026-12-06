// @vitest-environment jsdom
// FIX-LESSON-REVIEW-ENTRY-1：completed/review 步面板的显式「重做本环节」——
// Knowledge / Practice(1/2/3) / Final 共用 StepRedoAction；破坏性动作二次确认，
// 确认文案固定（清掉该步完成记录；后续步骤可能需要重做/重新生成）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { FinalStep, KnowledgeStep, PracticeStep } from "./steps";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonIdentity } from "./lessonApi";
import type { StepView } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "fixture.vit", projectUUID: "uuid-test" };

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

function activeStep(kind: StepView["kind"], mode: "work" | "review", phase: StepView["phase"]): ActiveStep {
  return {
    view: { step_id: "s1", kind, title: "重做测试步", state: "active", phase, attempt: 0, click_enabled: false },
    payload: null,
    teach: null,
    mode,
    presetApplied: false
  };
}

const roots: Array<{ root: Root; container: HTMLElement }> = [];

function mount(element: React.ReactElement): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  roots.push({ root, container });
  act(() => {
    root.render(element);
  });
  return container;
}

afterEach(() => {
  for (const pair of roots.splice(0)) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  document.body.textContent = "";
});

describe("FIX-LESSON-REVIEW-ENTRY-1 各步面板「重做本环节」", () => {
  it("KnowledgeStep（review）：按钮 + 确认文案 + 确认回调 + 取消", () => {
    const onRedo = vi.fn();
    const container = mount(
      createElement(KnowledgeStep, {
        identity,
        step: activeStep("knowledge", "review", "teach"),
        feedback,
        busy: false,
        selectedKey: "",
        onSelectKey: () => {},
        selectedOrdinals: [],
        onToggleOrdinal: () => {},
        onSubmitChoice: () => {},
        onSubmitClick: () => {},
        onContinue: () => {},
        onNextStep: () => {},
        onRedo
      })
    );
    const button = container.querySelector<HTMLButtonElement>("[data-lesson-step-redo]");
    expect(button).not.toBeNull();
    expect(button!.textContent).toContain("重做本环节");
    act(() => button!.click());
    const confirm = container.querySelector("[data-lesson-step-redo-confirm]");
    expect(confirm).not.toBeNull();
    expect(confirm!.textContent).toContain("重做会清掉该步完成记录");
    expect(confirm!.textContent).toContain("后续步骤可能需要重做/重新生成");
    act(() => {
      (container.querySelector("[data-lesson-step-redo-cancel]") as HTMLElement).click();
    });
    expect(container.querySelector("[data-lesson-step-redo-confirm]")).toBeNull();
    expect(onRedo).not.toHaveBeenCalled();
    act(() => (container.querySelector("[data-lesson-step-redo]") as HTMLElement).click());
    act(() => (container.querySelector("[data-lesson-step-redo-approve]") as HTMLElement).click());
    expect(onRedo).toHaveBeenCalledTimes(1);
  });

  it("PracticeStep：容器传入 onRedo 时按钮在场；未传（当前可编辑步）时不显示", () => {
    const onRedo = vi.fn();
    const common = {
      feedback,
      busy: false,
      uiState: null,
      explanation: "",
      onExplanationChange: () => {},
      technique: "",
      onTechniqueChange: () => {},
      onSubmitPractice: () => {},
      onContinue: () => {},
      onNextStep: () => {},
      onSoftReviewChoice: () => {},
      identity,
      preset: null
    };
    const withRedo = mount(createElement(PracticeStep, { ...common, step: activeStep("practice1_form", "work", "rhythm"), onRedo }));
    expect(withRedo.querySelector("[data-lesson-step-redo]")).not.toBeNull();
    const without = mount(createElement(PracticeStep, { ...common, step: activeStep("practice1_form", "work", "rhythm") }));
    expect(without.querySelector("[data-lesson-step-redo]")).toBeNull();
  });

  it("FinalStep（review）：按钮在场；无 onRedo（当前步）时不显示", () => {
    const onRedo = vi.fn();
    const base = {
      busy: false,
      status: null,
      preparing: false,
      cancelling: false,
      error: null,
      listening: false,
      listened: false,
      onGenerate: () => {},
      onCancel: () => {},
      onListened: () => {},
      onContinue: () => {}
    };
    const review = mount(createElement(FinalStep, { ...base, step: activeStep("final_versions", "review", "versions"), onRedo }));
    expect(review.querySelector("[data-lesson-step-redo]")).not.toBeNull();
    const work = mount(createElement(FinalStep, { ...base, step: activeStep("final_versions", "work", "versions") }));
    expect(work.querySelector("[data-lesson-step-redo]")).toBeNull();
  });
});
