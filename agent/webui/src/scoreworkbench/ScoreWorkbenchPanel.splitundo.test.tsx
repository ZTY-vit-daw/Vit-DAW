// @vitest-environment jsdom
// 564 SCORE-SPLIT-UNDO-1 面板面（先红后绿）：
//  1. 右键点音的内部 → 拆成两个音（音高继承、两半独立）；点在起点/终点/空白 →
//     不动作有提示；contextmenu 默认行为被拦（defaultPrevented）；
//  2. 「拆分」等价按钮（选中音从中点拆开）；
//  3. Ctrl+Z 逐步撤销（覆盖落音与删除）、Ctrl+Shift+Z 重做；写入内核后清栈；
//  4. 空格 = 空一格（光标前进一个所选时值、不落音；超出范围提示且不动）；
//     回车保持写音。
// 落位类断言同时断位置与音高（568 教训）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import type { ScoreKernelBridge, ApplyPatchOp } from "./kernel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// k1 四分 @tick4 [4,8) D5；k2 八分 @tick8 [8,10) G4。
const fixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "k1", pitch: 74, startBeats: 1, lengthBeats: 1 },
    { id: "k2", pitch: 67, startBeats: 2, lengthBeats: 0.5 }
  ]
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(model: ScoreModel, kernelBridge?: ScoreKernelBridge): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(
      createElement(ScoreWorkbenchPanel, {
        initialModel: model,
        ...(kernelBridge ? { target: { projectKey: "fixture.vit", trackID: "t1", clipID: "clip-1", trackName: "轨", clipName: "片" }, kernelFactory: () => kernelBridge } : {})
      })
    );
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0, button = 0): boolean {
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button });
  act(() => {
    target.dispatchEvent(event);
  });
  return event.defaultPrevented;
}

function keydown(target: HTMLElement, key: string, modifiers: { ctrl?: boolean; shift?: boolean } = {}): void {
  // 573：键盘事件走真实焦点链——派发给当前焦点元素（参数仅作兜底），与真栈一致。
  const focused = (document.activeElement as HTMLElement | null) ?? target;
  act(() => {
    focused.dispatchEvent(
      new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key, ctrlKey: modifiers.ctrl ?? false, shiftKey: modifiers.shift ?? false })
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

function anchorFor(model: ScoreModel, tick: number, pitch: number): { x: number; y: number; stepY: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no anchor for tick ${tick}`);
  return { x: anchor.x, y: yForPitch(result, 0, pitch), stepY: result.pitchGeometry.get(0)?.stepY ?? 5 };
}

async function flush(): Promise<void> {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });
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

describe("564 右键拆音", () => {
  it("右键点四分音符后半 → 拆成两个八分（音高继承）；contextmenu 默认行为被拦", () => {
    let preventedSeen = -1;
    const { container } = mount(fixture);
    document.addEventListener("contextmenu", (event) => {
      preventedSeen = event.defaultPrevented ? 1 : 0;
    });
    const mid = anchorFor(fixture, 6, 74); // k1 内部 tick6（任务网格格点）
    const prevented = fire(overlayOf(container), "contextmenu", mid.x, mid.y, 2);
    expect(prevented).toBe(true); // 谱面覆盖层内拦掉默认菜单（真栈：WebView 菜单不再弹）
    expect(preventedSeen).toBe(1);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(3); // k1 拆两半 + k2
    const left = notes.find((note) => note.id === "k1");
    const right = notes.find((note) => note.id === "k1#split-6");
    expect(left).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 0.5 });
    expect(right).toEqual({ id: "k1#split-6", pitch: 74, startBeats: 1.5, lengthBeats: 0.5 }); // 音高继承
    expect(statusOf(container)).toContain("拆分");
  });

  it("右键点空白 → 不动作并提示「这里没有可拆的音」；「拆分」等价按钮从中点拆开（580 语义更新）", () => {
    const { container } = mount(fixture);
    // 空白（tick12 休止区）→ 不动作并提示「这里没有可拆的音」
    const blank = anchorFor(fixture, 12, 74);
    fire(overlayOf(container), "contextmenu", blank.x, blank.y, 2);
    expect(modelOf(container).notes).toHaveLength(2);
    expect(statusOf(container)).toContain("这里没有可拆的音");
    // 等价按钮：选中 k1（点其符号锚 tick4）→ 拆分 → 中点（tick6）拆开
    fire(overlayOf(container), "pointerdown", anchorFor(fixture, 4, 74).x, anchorFor(fixture, 4, 74).y);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k1");
    fire(container.querySelector<HTMLElement>("[data-score-split]")!, "click");
    const notes = modelOf(container).notes;
    expect(notes.find((note) => note.id === "k1")?.lengthBeats).toBe(0.5);
    expect(notes.find((note) => note.id === "k1#split-6")?.lengthBeats).toBe(0.5);
    expect(notes.find((note) => note.id === "k1#split-6")?.pitch).toBe(74);
  });

  it("拆跨拍线长音（[4,12) 8 tick）在 tick8 → 两半各自按规则记谱；撤销拆音回到整音", () => {
    const longModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "L", pitch: 72, startBeats: 1, lengthBeats: 2 }]
    };
    const { container } = mount(longModel);
    const mid = anchorFor(longModel, 8, 72);
    fire(overlayOf(container), "pointerdown", mid.x, mid.y, 2); // 右键真实序列：pointerdown(2) 先行（焦点→根）
    fire(overlayOf(container), "contextmenu", mid.x, mid.y, 2);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(2);
    expect(notes.find((note) => note.id === "L")).toEqual({ id: "L", pitch: 72, startBeats: 1, lengthBeats: 1 });
    expect(notes.find((note) => note.id === "L#split-8")).toEqual({ id: "L#split-8", pitch: 72, startBeats: 2, lengthBeats: 1 });
    // 撤销拆音 → 回到整音
    keydown(rootEl(container), "z", { ctrl: true });
    expect(modelOf(container).notes).toHaveLength(1);
    expect(modelOf(container).notes[0]).toEqual({ id: "L", pitch: 72, startBeats: 1, lengthBeats: 2 });
  });
});

describe("564 撤销 / 重做", () => {
  it("Ctrl+Z 逐步撤销落音（位置+音高回滚）；空栈提示；Ctrl+Shift+Z 重做", async () => {
    const { container } = mount(emptyModel);
    const point = anchorFor(emptyModel, 2, 74);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    let notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0]).toEqual({ id: "local-1", pitch: 74, startBeats: 0.5, lengthBeats: 0.5 });
    keydown(rootEl(container), "z", { ctrl: true });
    notes = modelOf(container).notes;
    expect(notes).toHaveLength(0);
    expect(statusOf(container)).toContain("已撤销");
    keydown(rootEl(container), "z", { ctrl: true });
    expect(statusOf(container)).toContain("没有可撤销");
    keydown(rootEl(container), "z", { ctrl: true, shift: true });
    notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0]).toEqual({ id: "local-1", pitch: 74, startBeats: 0.5, lengthBeats: 0.5 }); // 位置+音高复原
    expect(statusOf(container)).toContain("已重做");
  });

  it("撤销覆盖删除；写入内核成功后撤销栈清空", async () => {
    const applied: ApplyPatchOp[] = [];
    const savedModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "saved-0", pitch: 74, startBeats: 1, lengthBeats: 1 }]
    };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async (patch) => {
        applied.push(patch);
        return { ok: true, value: { model: savedModel, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "4/4", clipStartSeconds: 0 } };
      },
      reload: async () => ({ ok: true, value: { model: fixture, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "4/4", clipStartSeconds: 0 } })
    };
    const { container } = mount(fixture, bridge);
    await flush();
    // 编辑：选中 k1（点其符号锚）→ 删除
    fire(overlayOf(container), "pointerdown", anchorFor(fixture, 4, 74).x, anchorFor(fixture, 4, 74).y);
    fire(container.querySelector<HTMLElement>("[data-score-delete]")!, "click");
    expect(modelOf(container).notes.some((note) => note.id === "k1")).toBe(false);
    // 写入内核（确认框不可跳过）→ 缓冲重基 + 撤销栈清空
    fire(container.querySelector<HTMLElement>("[data-score-apply]")!, "click");
    fire(container.querySelector<HTMLElement>("[data-score-confirm-apply]")!, "click");
    await flush();
    expect(applied).toHaveLength(1);
    expect(modelOf(container).notes.map((note) => note.id)).toEqual(["saved-0"]);
    keydown(rootEl(container), "z", { ctrl: true });
    expect(statusOf(container)).toContain("没有可撤销");
    expect(modelOf(container).notes.map((note) => note.id)).toEqual(["saved-0"]); // 缓冲不动
  });
});

describe("564 空格 = 空一格（回车保持写音）", () => {
  it("空格 → 光标前进一个所选时值、不落音；超出范围提示且光标不动；回车写音", async () => {
    // 末段有音的模型（渲染 1 小节，锚点 0..15）。
    const tailModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "tail", pitch: 74, startBeats: 3.5, lengthBeats: 0.5 }]
    };
    const { container } = mount(tailModel);
    expect(caretOf(container)).toBe("0");
    fire(container.querySelector<HTMLElement>('[data-score-dur="2"]')!, "mousedown"); // 真实点击：573 焦点守卫 → 根
    fire(container.querySelector<HTMLElement>('[data-score-dur="2"]')!, "click");
    keydown(rootEl(container), " ");
    expect(caretOf(container)).toBe("2"); // 八分（缺省时值）前进一格
    expect(statusOf(container)).toContain("空一格 @");
    expect(modelOf(container).notes).toHaveLength(1); // 不落音
    keydown(rootEl(container), "Enter");
    expect(modelOf(container).notes).toHaveLength(2); // 回车保持写音
    expect(modelOf(container).notes.find((note) => note.startBeats === 0.5)?.pitch).toBe(74); // 从光标处（tick2）落音
    // 点击 tick12 → 落 [12,14) → 光标 14；连按空格推进到片段末尾（32），再按 → 超出
    const point = anchorFor(tailModel, 12, 74);
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    expect(caretOf(container)).toBe("14");
    expect(modelOf(container).notes).toHaveLength(3);
    for (let i = 0; i < 9; i++) {
      keydown(rootEl(container), " ");
    }
    expect(caretOf(container)).toBe("32"); // 14+2×9=32（片段末尾）
    expect(modelOf(container).notes).toHaveLength(3);
    keydown(rootEl(container), " ");
    expect(statusOf(container)).toContain("超出答题范围");
    expect(caretOf(container)).toBe("32"); // 光标不动
    expect(modelOf(container).notes).toHaveLength(3);
  });
});

describe("580 SCORE-SPLIT-UX-1：右键命中符头/符杆/时值范围与悬停高亮提示", () => {
  function mountWithGrid(model: ScoreModel, grid: "eighth" | "sixteenth"): { root: Root; container: HTMLElement } {
    const container = document.createElement("div");
    document.body.appendChild(container);
    const root = createRoot(container);
    mountedRoots.push(root);
    act(() => {
      root.render(createElement(ScoreWorkbenchPanel, { initialModel: model, grid }));
    });
    return { root, container };
  }

  function anchorForGrid(model: ScoreModel, tick: number, pitch: number, grid: "eighth" | "sixteenth"): { x: number; y: number } {
    const scratch = document.createElement("div");
    document.body.appendChild(scratch);
    const result = renderScoreInto(scratch, model, { grid });
    const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
    if (!anchor) throw new Error(`no anchor for tick ${tick}`);
    return { x: anchor.x, y: yForPitch(result, 0, pitch) };
  }

  it("右键点四分音符的符头 / 符杆 → 从中点拆成两个八分（音高继承）；Ctrl+Z 撤销", () => {
    const { container } = mountWithGrid(fixture, "eighth");
    const head = anchorForGrid(fixture, 4, 74, "eighth"); // k1 四分 [4,8) 符头处（起点 tick4）
    const prevented = fire(overlayOf(container), "contextmenu", head.x + 4, head.y, 2);
    expect(prevented).toBe(true);
    let notes = modelOf(container).notes;
    expect(notes).toHaveLength(3);
    expect(notes.find((n) => n.id === "k1")).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 0.5 });
    expect(notes.find((n) => n.id === "k1#split-6")).toEqual({ id: "k1#split-6", pitch: 74, startBeats: 1.5, lengthBeats: 0.5 });

    // 撤销后改点符杆位置（符头上方/下方 24px）→ 同样命中并从中点拆开
    fire(overlayOf(container), "pointerdown", head.x + 12, head.y, 2);
    keydown(rootEl(container), "z", { ctrl: true });
    expect(modelOf(container).notes).toHaveLength(2);
    fire(overlayOf(container), "contextmenu", head.x + 1, head.y + 24, 2);
    notes = modelOf(container).notes;
    expect(notes).toHaveLength(3);
    expect(notes.find((n) => n.id === "k1#split-6")?.pitch).toBe(74);
  });

  it("右键点在音的时值范围内靠近音尾（吸附到终点）→ 回退中点拆开；附点四分中点落两格间取靠后格点", () => {
    // 1) 四分 [4,8) 靠近终点 tick8 处点击（在 [x(4), x(8)) 内但离 tick8 更近）→ 回退中点 tick6
    const { container } = mountWithGrid(fixture, "eighth");
    const a8 = anchorForGrid(fixture, 8, 74, "eighth");
    fire(overlayOf(container), "contextmenu", a8.x - 6, a8.y, 2);
    const notes1 = modelOf(container).notes;
    expect(notes1).toHaveLength(3);
    expect(notes1.find((n) => n.id === "k1")).toEqual({ id: "k1", pitch: 74, startBeats: 1, lengthBeats: 0.5 });
    expect(notes1.find((n) => n.id === "k1#split-6")).toEqual({ id: "k1#split-6", pitch: 74, startBeats: 1.5, lengthBeats: 0.5 });

    // 2) 八分网格下附点四分 [0, 6)：内部格点 [2, 4]，精确中点=3 等距 → 取靠后格点 tick4
    const dotted: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "d1", pitch: 72, startBeats: 0, lengthBeats: 1.5 }]
    };
    const { container: c2 } = mountWithGrid(dotted, "eighth");
    const a0 = anchorForGrid(dotted, 0, 72, "eighth");
    fire(overlayOf(c2), "contextmenu", a0.x + 4, a0.y, 2);
    const notes2 = modelOf(c2).notes;
    expect(notes2).toHaveLength(2);
    expect(notes2.find((n) => n.id === "d1")).toEqual({ id: "d1", pitch: 72, startBeats: 0, lengthBeats: 1 });
    expect(notes2.find((n) => n.id === "d1#split-4")).toEqual({ id: "d1#split-4", pitch: 72, startBeats: 1, lengthBeats: 0.5 });
  });

  it("右键点空白处（两音之间/休止）→ 不拆并提示「这里没有可拆的音」；八分网格右键八分 → 提示不能再拆", () => {
    const { container } = mountWithGrid(fixture, "eighth");
    // 空白处 tick12（休止区）
    const blank = anchorForGrid(fixture, 12, 74, "eighth");
    fire(overlayOf(container), "contextmenu", blank.x, blank.y, 2);
    expect(modelOf(container).notes).toHaveLength(2);
    expect(statusOf(container)).toContain("这里没有可拆的音");

    // 八分网格下右键八分音符 k2 [8, 10)
    const eighthNote = anchorForGrid(fixture, 8, 67, "eighth");
    fire(overlayOf(container), "contextmenu", eighthNote.x + 4, eighthNote.y, 2);
    expect(modelOf(container).notes).toHaveLength(2);
    expect(statusOf(container)).toContain("八分音符在当前网格下不能再拆");
  });

  it("悬停高亮与提示：悬在可拆音符上高亮并提示右键拆分；悬在不可拆音符上说明原因；移出清除", () => {
    const { container } = mountWithGrid(fixture, "eighth");
    const head = anchorForGrid(fixture, 4, 74, "eighth");
    const mid = anchorForGrid(fixture, 6, 74, "eighth");
    const eighthNote = anchorForGrid(fixture, 8, 67, "eighth");
    const blank = anchorForGrid(fixture, 12, 74, "eighth");

    // 悬在符头上 → 高亮 + 右键拆分（从中间拆开）
    fire(overlayOf(container), "pointermove", head.x + 4, head.y);
    const hl1 = container.querySelector("[data-score-split-highlight]");
    expect(hl1).not.toBeNull();
    expect(hl1?.getAttribute("data-score-split-highlight")).toBe("k1");
    expect(hl1?.getAttribute("data-score-split-highlight-splittable")).toBe("true");
    const hint1 = container.querySelector("[data-score-hover-hint]")?.textContent ?? "";
    expect(hint1).toContain("右键拆分");
    expect(hint1).toContain("从中间拆开");

    // 悬在时值范围内内部格点 → 高亮 + 右键拆分（在第 X 拍处拆开）
    fire(overlayOf(container), "pointermove", mid.x, mid.y);
    const hint2 = container.querySelector("[data-score-hover-hint]")?.textContent ?? "";
    expect(hint2).toContain("右键拆分");
    expect(hint2).toContain("拆开");

    // 悬在八分网格的八分音符上 → 说明不可拆原因
    fire(overlayOf(container), "pointermove", eighthNote.x + 4, eighthNote.y);
    const hl3 = container.querySelector("[data-score-split-highlight]");
    expect(hl3?.getAttribute("data-score-split-highlight")).toBe("k2");
    expect(hl3?.getAttribute("data-score-split-highlight-splittable")).toBe("false");
    const hint3 = container.querySelector("[data-score-hover-hint]")?.textContent ?? "";
    expect(hint3).toContain("不能再拆");

    // 移到空白处 → 清除高亮与提示
    fire(overlayOf(container), "pointermove", blank.x, blank.y);
    expect(container.querySelector("[data-score-split-highlight]")).toBeNull();
    expect(container.querySelector("[data-score-hover-hint]")?.textContent ?? "").toBe("");
  });
});
