// @vitest-environment jsdom
// FIX-S19-YUE2-SINGLE-1（2026-12-05 用户手测）：S19 生成按钮「灰但不知道为什么」——
// 置灰必须有可见原因（data-lesson-versions-disabled-reason），且原因与 disabled 一致：
//   review       → 「回看只读：重做 s19 后可重新生成。」
//   busy         → 「加载生成状态中…」
//   source_empty → Go 的可读 message + 「去答题三（实践三 s18）写满八小节」提示
// 失败面保留「重试生成」：非阻塞失败（如 yue_engine_unavailable）按钮可点，
// 只有本次 source_empty 阻塞才禁用并解释（status.last_error 的旧游标只解释不禁用）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { FinalStep } from "./steps";
import type { ActiveStep } from "./lessonReducer";
import type { StepPhase, VersionsStatusReceipt } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

function finalStep(mode: "work" | "review" | "redo", phase: StepPhase): ActiveStep {
  return {
    view: {
      step_id: "s19_versions",
      kind: "final_versions",
      title: "听 YuE2 生成的一版",
      state: "active",
      phase,
      attempt: 0,
      click_enabled: false
    },
    payload: null,
    teach: null,
    mode,
    presetApplied: false
  };
}

function emptyStatus(overrides: Record<string, unknown> = {}): VersionsStatusReceipt {
  return { ok: true, exists: false, ready: false, seq: 0, source_fresh: false, ...overrides } as VersionsStatusReceipt;
}

const noop = () => {};
const mounted: Array<{ root: Root; container: HTMLElement }> = [];

type FinalStepProps = Parameters<typeof FinalStep>[0];

function render(overrides: Partial<FinalStepProps>): HTMLElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mounted.push({ root, container });
  const props: FinalStepProps = {
    step: finalStep("work", "versions"),
    busy: false,
    status: emptyStatus(),
    preparing: false,
    cancelling: false,
    error: null,
    listening: false,
    listened: false,
    onGenerate: noop,
    onCancel: noop,
    onListened: noop,
    onContinue: noop,
    ...overrides
  };
  act(() => {
    root.render(createElement(FinalStep, props));
  });
  return container;
}

function generateButton(container: HTMLElement): HTMLButtonElement | null {
  return container.querySelector<HTMLButtonElement>("[data-lesson-versions-generate]");
}

function reasonElement(container: HTMLElement): HTMLElement | null {
  return container.querySelector<HTMLElement>("[data-lesson-versions-disabled-reason]");
}

afterEach(() => {
  for (const pair of mounted.splice(0)) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  document.body.textContent = "";
});

describe("FIX-S19-YUE2-SINGLE-1 生成按钮置灰原因", () => {
  it("review：生成禁用 + 原因「回看只读：重做 s19 后可重新生成」", () => {
    const container = render({ step: finalStep("review", "versions") });
    const button = generateButton(container);
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(true);
    const reason = reasonElement(container);
    expect(reason).not.toBeNull();
    expect(reason!.getAttribute("data-lesson-versions-disabled-reason")).toBe("review");
    expect(reason!.textContent).toContain("回看只读：重做 s19 后可重新生成");
  });

  it("busy：生成禁用 + 原因「加载生成状态中…」", () => {
    const container = render({ busy: true });
    const button = generateButton(container);
    expect(button!.disabled).toBe(true);
    const reason = reasonElement(container);
    expect(reason?.getAttribute("data-lesson-versions-disabled-reason")).toBe("busy");
    expect(reason?.textContent).toContain("加载生成状态中…");
  });

  it("source_empty（本次生成失败）：按钮禁用 + Go message + 「去答题三写满八小节」提示", () => {
    const container = render({
      error: { code: "versions_source_empty", message: "答题三窗口为空——没有可生成的成曲内容" }
    });
    const button = generateButton(container);
    expect(button).not.toBeNull();
    expect(button!.textContent).toContain("重试生成");
    expect(button!.disabled).toBe(true);
    // 失败面保留：Go 可读 message 在卡内如实披露。
    expect(container.querySelector("[data-lesson-versions-error]")?.textContent).toContain("答题三窗口为空");
    const reason = reasonElement(container);
    expect(reason?.getAttribute("data-lesson-versions-disabled-reason")).toBe("source_empty");
    expect(reason?.textContent).toContain("答题三窗口为空");
    expect(reason?.textContent).toContain("答题三");
    expect(reason?.textContent).toContain("去写答题三");
    expect(reason?.textContent).toContain("写满八小节");
  });

  it("非阻塞失败（yue_engine_unavailable）：保留可点的「重试生成」，不出置灰原因", () => {
    const container = render({
      error: { code: "yue_engine_unavailable", message: "YuE2 未启动/不可达" }
    });
    const button = generateButton(container);
    expect(button).not.toBeNull();
    expect(button!.textContent).toContain("重试生成");
    expect(button!.disabled).toBe(false);
    expect(reasonElement(container)).toBeNull();
    expect(container.querySelector("[data-lesson-versions-error]")?.textContent).toContain("yue_engine_unavailable");
  });

  it("旧 status.last_error=versions_source_empty 只解释不禁用（写完答题三回来可重试）", () => {
    const container = render({
      status: emptyStatus({ last_error: { code: "versions_source_empty", message: "答题三窗口为空（旧游标）" } })
    });
    const button = generateButton(container);
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(false);
    expect(reasonElement(container)).toBeNull();
    expect(container.querySelector("[data-lesson-versions-error]")?.textContent).toContain("答题三窗口为空（旧游标）");
  });

  it("brief：review / busy 时「继续（进入生成）」同样给可见原因；正常态无原因可点", () => {
    const review = render({ step: finalStep("review", "brief") });
    const reviewContinue = review.querySelector<HTMLButtonElement>("[data-lesson-continue]");
    expect(reviewContinue!.disabled).toBe(true);
    expect(reasonElement(review)?.getAttribute("data-lesson-versions-disabled-reason")).toBe("review");
    expect(reasonElement(review)?.textContent).toContain("回看只读");

    const busy = render({ step: finalStep("work", "brief"), busy: true });
    const busyContinue = busy.querySelector<HTMLButtonElement>("[data-lesson-continue]");
    expect(busyContinue!.disabled).toBe(true);
    expect(reasonElement(busy)?.getAttribute("data-lesson-versions-disabled-reason")).toBe("busy");
    expect(reasonElement(busy)?.textContent).toContain("加载生成状态中…");

    const normal = render({ step: finalStep("work", "brief") });
    const normalContinue = normal.querySelector<HTMLButtonElement>("[data-lesson-continue]");
    expect(normalContinue!.disabled).toBe(false);
    expect(reasonElement(normal)).toBeNull();
  });
});
