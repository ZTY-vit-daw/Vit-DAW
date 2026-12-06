// @vitest-environment jsdom
// 581 SCORE-FOCUS-MODE-1（B1 腿）：左栏（对话流）与主区之间的可拖动分隔条。
//
// 覆盖卡面自动门（分隔条部分）：
//   1) 分隔条在场（role=separator + aria-valuenow），拖动改左栏宽度（CSS 变量），
//      主区随 flex 重排；
//   2) 宽度有最小/最大限制；
//   3) 键盘等价：左右方向键微调（Shift 大步、Home/End 到边界）；
//   4) 宽度记本地（localStorage），重新挂载后保持；
//   5) 现有「收起/展开」按钮保留：收起后分隔条消失、展开后宽度保留。
// jsdom 24 无 PointerEvent / setPointerCapture：与既有测试同口径用 MouseEvent 派发
// pointerdown/pointermove/pointerup（handler 只读 clientX）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import {
  ENTRY_RAIL_DEFAULT_WIDTH,
  ENTRY_RAIL_KEYBOARD_STEP,
  ENTRY_RAIL_KEYBOARD_STEP_LARGE,
  ENTRY_RAIL_MAX_WIDTH,
  ENTRY_RAIL_MIN_WIDTH,
  ENTRY_RAIL_WIDTH_STORAGE_KEY,
  EntryShell,
  clampEntryRailWidth,
  loadEntryRailWidth
} from "./EntryShell";
import { WindowPresentationProvider } from "../project/loading/windowPresentation";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const mountedRoots: Root[] = [];

function mount(): { container: HTMLElement; aside: HTMLElement; resizer: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(WindowPresentationProvider, {
        children: createElement(EntryShell, {
          surface: "project",
          children: createElement("div", { "data-entry-main-content": "" }, "主区")
        })
      })
    );
  });
  const resizer = container.querySelector<HTMLElement>("[data-entry-rail-resizer]");
  const aside = container.querySelector<HTMLElement>("[data-entry-rail]");
  if (!resizer || !aside) throw new Error("resizer/aside missing");
  return { container, aside, resizer };
}

function drag(resizer: HTMLElement, fromX: number, toX: number): void {
  act(() => {
    resizer.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true, cancelable: true, button: 0, clientX: fromX }));
  });
  act(() => {
    window.dispatchEvent(new MouseEvent("pointermove", { bubbles: true, clientX: toX }));
  });
  act(() => {
    window.dispatchEvent(new MouseEvent("pointerup", { bubbles: true }));
  });
}

function pressKey(el: HTMLElement, key: string, init: KeyboardEventInit = {}): void {
  act(() => {
    el.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key, ...init }));
  });
}

function railWidth(container: HTMLElement): string {
  return container.querySelector<HTMLElement>("[data-entry-rail]")?.style.getPropertyValue("--v5-entry-rail-width") ?? "";
}

beforeEach(() => {
  window.localStorage.clear();
});

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  window.localStorage.clear();
  document.body.textContent = "";
});

describe("581 分隔条：拖动 / 键盘 / 边界 / 本地记忆", () => {
  it("缺省宽度 280：分隔条在场、左栏与主区是相邻兄弟，aria 面完整", () => {
    const { container: host, aside, resizer } = mount();
    expect(resizer.getAttribute("role")).toBe("separator");
    expect(resizer.getAttribute("aria-orientation")).toBe("vertical");
    expect(resizer.getAttribute("aria-valuenow")).toBe(String(ENTRY_RAIL_DEFAULT_WIDTH));
    expect(resizer.getAttribute("aria-valuemin")).toBe(String(ENTRY_RAIL_MIN_WIDTH));
    expect(resizer.getAttribute("aria-valuemax")).toBe(String(ENTRY_RAIL_MAX_WIDTH));
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_DEFAULT_WIDTH}px`);
    // 分隔条紧跟在左栏之后、主区之前（对话流与主区域之间）。
    expect(aside.nextElementSibling).toBe(resizer);
    expect(resizer.nextElementSibling?.hasAttribute("data-entry-main")).toBe(true);
  });

  it("拖动分隔条改变左栏宽度（主区由 flex 自动重排），并写本地", () => {
    const { container: host, resizer } = mount();
    drag(resizer, 300, 420); // +120
    expect(railWidth(host)).toBe("400px");
    expect(resizer.getAttribute("aria-valuenow")).toBe("400");
    expect(host.querySelector("[data-entry-shell]")?.getAttribute("data-entry-rail-width")).toBe("400");
    expect(window.localStorage.getItem(ENTRY_RAIL_WIDTH_STORAGE_KEY)).toBe("400");
  });

  it("宽度有最小/最大限制；clamp 纯函数与拖动一致", () => {
    const { container: host, resizer } = mount();
    drag(resizer, 300, 3000);
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_MAX_WIDTH}px`);
    drag(resizer, 300, -3000);
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_MIN_WIDTH}px`);
    expect(clampEntryRailWidth(-10)).toBe(ENTRY_RAIL_MIN_WIDTH);
    expect(clampEntryRailWidth(9999)).toBe(ENTRY_RAIL_MAX_WIDTH);
    expect(clampEntryRailWidth(Number.NaN)).toBe(ENTRY_RAIL_DEFAULT_WIDTH);
  });

  it("键盘等价：左右方向键微调、Shift 大步、Home/End 到边界", () => {
    const { container: host, resizer } = mount();
    pressKey(resizer, "ArrowLeft");
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_DEFAULT_WIDTH - ENTRY_RAIL_KEYBOARD_STEP}px`);
    pressKey(resizer, "ArrowRight");
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_DEFAULT_WIDTH}px`);
    pressKey(resizer, "ArrowRight", { shiftKey: true });
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_DEFAULT_WIDTH + ENTRY_RAIL_KEYBOARD_STEP_LARGE}px`);
    pressKey(resizer, "Home");
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_MIN_WIDTH}px`);
    pressKey(resizer, "End");
    expect(railWidth(host)).toBe(`${ENTRY_RAIL_MAX_WIDTH}px`);
    expect(window.localStorage.getItem(ENTRY_RAIL_WIDTH_STORAGE_KEY)).toBe(String(ENTRY_RAIL_MAX_WIDTH));
  });

  it("宽度记本地：重新挂载后按上次宽度打开", async () => {
    const first = mount();
    drag(first.resizer, 200, 320);
    expect(railWidth(first.container)).toBe("400px");
    await act(async () => {
      for (const root of mountedRoots.splice(0)) root.unmount();
      await Promise.resolve();
    });
    expect(loadEntryRailWidth()).toBe(400);
    const second = mount();
    expect(railWidth(second.container)).toBe("400px");
    expect(second.resizer.getAttribute("aria-valuenow")).toBe("400");
  });

  it("现有「收起/展开」按钮保留：收起后分隔条不渲染（主区占满），展开后宽度保留", () => {
    const { container: host, resizer } = mount();
    drag(resizer, 300, 420);
    const toggle = host.querySelector<HTMLElement>("[data-window-sidebar-toggle]");
    expect(toggle).not.toBeNull();
    act(() => {
      toggle!.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    });
    expect(host.querySelector("[data-entry-rail]")?.getAttribute("data-entry-rail-collapsed")).toBe("true");
    expect(host.querySelector("[data-entry-rail-resizer]")).toBeNull();
    act(() => {
      host.querySelector<HTMLElement>("[data-window-sidebar-toggle]")!.dispatchEvent(
        new MouseEvent("click", { bubbles: true, cancelable: true })
      );
    });
    expect(host.querySelector("[data-entry-rail]")?.getAttribute("data-entry-rail-collapsed")).toBe("false");
    expect(host.querySelector("[data-entry-rail-resizer]")).not.toBeNull();
    expect(railWidth(host)).toBe("400px");
  });
});
