// @vitest-environment jsdom
// 573 SCORE-TOOLBAR-FOCUS-1 面板面（先红后绿）：点过工具栏按钮后，回车 / 空格 /
// Ctrl+Z 仍到得了编辑器——键盘事件派发到 document.activeElement（真实焦点链），
// 不手动把焦点放到编辑器根。
//  1. 点时值按钮后按回车 → 落音（位置+音高+时值）；
//  2. 点橡皮删除音后按 Ctrl+Z → 恢复（位置+音高）；
//  3. 点附点按钮后按空格 → 光标前进、不落音。
// 音高下拉/说明框焦点不被劫持：mousedown 目标为 select/input/textarea 时不拦。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// k1 四分 [4,8) D5。
const fixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [{ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 }]
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(model: ScoreModel): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: model }));
  });
  return { root, container };
}

function fire(target: EventTarget | null, type: string, clientX = 0, clientY = 0, button = 0): boolean {
  if (!target) throw new Error("fire target missing");
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button });
  act(() => {
    target.dispatchEvent(event);
  });
  return event.defaultPrevented;
}

function keyAtFocused(key: string, modifiers: { ctrl?: boolean; shift?: boolean } = {}): void {
  // 真实焦点链：键盘事件派发给当前焦点元素（body 兜底），沿 DOM 冒泡。
  const target = (document.activeElement as HTMLElement | null) ?? document.body;
  act(() => {
    target.dispatchEvent(
      new KeyboardEvent("keydown", {
        bubbles: true,
        cancelable: true,
        key,
        ctrlKey: modifiers.ctrl ?? false,
        shiftKey: modifiers.shift ?? false
      })
    );
  });
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

function rootEl(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>("[data-score-root]");
  if (!root) throw new Error("score root missing");
  return root;
}

function modelOf(container: HTMLElement): ScoreModel {
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function statusOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-status") ?? "";
}

function caretOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-caret-tick") ?? "";
}

function clickButton(container: HTMLElement, selector: string): void {
  const button = container.querySelector<HTMLElement>(selector);
  if (!button) throw new Error(`button ${selector} missing`);
  // 真实点击序列：mousedown（焦点转移在这里发生）+ click（激活）
  fire(button, "mousedown");
  fire(button, "click");
}

function anchorFor(model: ScoreModel, tick: number, pitch: number): { x: number; y: number; stepY: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no anchor for tick ${tick}`);
  return { x: anchor.x, y: yForPitch(result, 0, pitch), stepY: result.pitchGeometry.get(0)?.stepY ?? 5 };
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("573 修正：程序化 focus 一律 preventScroll（不引起滚动）", () => {
  it("工具栏 mousedown 与谱面 pointerdown 触发的 focus 都带 { preventScroll: true }", () => {
    const { container } = mount(emptyModel);
    const root = rootEl(container);
    const calls: Array<unknown> = [];
    root.focus = ((options?: unknown) => {
      calls.push(options);
    }) as typeof root.focus;
    clickButton(container, '[data-score-dur="4"]'); // 工具栏 mousedown → 守卫交回焦点
    fire(overlayOf(container), "pointerdown", 30, 30); // 谱面 pointerdown → 焦点
    expect(calls.length).toBe(2);
    for (const call of calls) {
      expect(call).toEqual({ preventScroll: true }); // 缺参=默认 focus 会把元素滚进可视区
    }
  });
});

describe("573 工具栏点击后键盘手势可达", () => {
  it("点时值按钮后按回车 → 落音（位置+音高+时值）", () => {
    const { container } = mount(emptyModel);
    clickButton(container, '[data-score-dur="4"]'); // 点四分（焦点被按钮拿走——573 缺陷现场）
    keyAtFocused("Enter"); // 回车派发给当前焦点元素
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].pitch).toBe(72);
    expect(notes[0].startBeats).toBe(0);
    expect(notes[0].lengthBeats).toBe(1); // 所选四分
  });

  it("点橡皮删除音后按 Ctrl+Z → 恢复（位置+音高）", () => {
    const { container } = mount(fixture);
    clickButton(container, "[data-score-mode-erase]");
    fire(overlayOf(container), "pointerdown", anchorFor(fixture, 4, 74).x, anchorFor(fixture, 4, 74).y);
    expect(modelOf(container).notes.some((note) => note.id === "k1")).toBe(false); // 已删
    keyAtFocused("z", { ctrl: true });
    const notes = modelOf(container).notes;
    expect(notes.some((note) => note.id === "k1")).toBe(true);
    expect(notes.find((note) => note.id === "k1")).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 });
  });

  it("点附点按钮后按空格 → 光标前进、不落音", () => {
    const { container } = mount(emptyModel);
    clickDurThenDot(container);
    const before = caretOf(container);
    keyAtFocused(" ");
    expect(caretOf(container)).toBe("6"); // 附点四分（6 tick）前进
    expect(modelOf(container).notes).toHaveLength(0);
    expect(statusOf(container)).toContain("空一格 @");
    expect(caretOf(container)).not.toBe(before);
  });

  function clickDurThenDot(container: HTMLElement): void {
    clickButton(container, '[data-score-dur="4"]');
    clickButton(container, "[data-score-toggle-dot]"); // 输入时值 → 附点四分（569）
  }
});
