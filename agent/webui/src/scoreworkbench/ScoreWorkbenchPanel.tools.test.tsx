// @vitest-environment jsdom
// 555 SCORE-TOOLS-SUBMIT-1 面板面：四工具互斥（select/note/rest/erase）、清空
// 确认流、选中信息、提交即写入并提交（clean/applied/canceled/failed）。
import { createElement, createRef } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel, type ScorePanelSubmitOutcome, type ScoreWorkbenchPanelHandle } from "./ScoreWorkbenchPanel";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import type { ScoreKernelBridge } from "./kernel";
import { renderScoreInto, yForPitch } from "./render";
import { beatsPerMeasure, type ScoreModel } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const target = { projectKey: "fixture.vit", trackID: "track-test", clipID: "clip-test", trackName: "测试轨", clipName: "测试片段" };

const fixture: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
    { id: "k2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
    { id: "k3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 }
  ]
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const loadedSnapshot = {
  model: emptyModel,
  clipLengthBeats: 8,
  tempoBPM: 120,
  timeSignatureLabel: "4/4",
  clipStartSeconds: 0
};

function makeBridge(applyResult?: { ok: false; error: string } | { ok: true; value: typeof loadedSnapshot }): { bridge: ScoreKernelBridge; applyPatch: ReturnType<typeof vi.fn> } {
  const applyPatch = vi.fn(async () => {
    if (applyResult && applyResult.ok === false) {
      return applyResult;
    }
    return { ok: true as const, value: applyResult && applyResult.ok === true ? applyResult.value : loadedSnapshot };
  });
  const bridge: ScoreKernelBridge = {
    kind: "agent",
    applyPatch,
    reload: async () => ({ ok: true, value: loadedSnapshot })
  };
  return { bridge, applyPatch };
}

const mountedRoots: Root[] = [];

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function fire(targetEl: HTMLElement, type: string, options: { clientX?: number; clientY?: number } = {}): void {
  act(() => {
    targetEl.dispatchEvent(
      new MouseEvent(type, { bubbles: true, cancelable: true, clientX: options.clientX ?? 0, clientY: options.clientY ?? 0, button: 0 })
    );
  });
}

function rootEl(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>("[data-score-root]");
  if (!root) throw new Error("score root missing");
  return root;
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

function modelOf(container: HTMLElement): ScoreModel {
  return JSON.parse(rootEl(container).getAttribute("data-score-model") ?? "{}") as ScoreModel;
}

function noteIds(container: HTMLElement): string[] {
  return (modelOf(container).notes ?? []).map((note) => note.id);
}

// 锚点反算（同 M2 口径：scratch 同布局确定性渲染；x=符号 x+1）。
function anchorFor(model: ScoreModel, tick: number): { x: number; y: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const measure = Math.floor(tick / (beatsPerMeasure(model.timeSignature) * 4));
  const row = result.tickRows.get(measure) ?? [];
  const point = row.find(([t]) => t === tick) ?? row[0];
  const bounds = result.staveBounds.get(measure);
  return { x: point[1] + 1, y: (bounds?.y ?? 0) + 20 };
}

function anchorForPitch(model: ScoreModel, tick: number, pitch: number): { x: number; y: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const measure = Math.floor(tick / (beatsPerMeasure(model.timeSignature) * 4));
  const row = result.tickRows.get(measure) ?? [];
  const point = row.find(([t]) => t === tick) ?? row[0];
  return { x: point[1] + 1, y: yForPitch(result, measure, pitch) };
}

async function flushKernel(container: HTMLElement): Promise<void> {
  await act(async () => {
    await Promise.resolve();
  });
  expect(rootEl(container).getAttribute("data-score-kernel")).toBe("connected");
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

function clickMode(container: HTMLElement, attr: string): void {
  const button = container.querySelector<HTMLElement>(`[data-score-mode-${attr}]`);
  if (!button) throw new Error(`mode button ${attr} missing`);
  fire(button, "click");
}

describe("555 四工具互斥", () => {
  it("四个工具按钮在场，data-score-mode 随切换（select/note/rest/erase）", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    expect(rootEl(container).getAttribute("data-score-mode")).toBe("note"); // 缺省铅笔=既有落音行为
    expect(container.querySelector("[data-score-mode-select]")).not.toBeNull();
    expect(container.querySelector("[data-score-mode-note]")).not.toBeNull();
    expect(container.querySelector("[data-score-mode-rest]")).not.toBeNull();
    expect(container.querySelector("[data-score-mode-erase]")).not.toBeNull();
    clickMode(container, "select");
    expect(rootEl(container).getAttribute("data-score-mode")).toBe("select");
    clickMode(container, "erase");
    expect(rootEl(container).getAttribute("data-score-mode")).toBe("erase");
    clickMode(container, "rest");
    expect(rootEl(container).getAttribute("data-score-mode")).toBe("rest");
    clickMode(container, "note");
    expect(rootEl(container).getAttribute("data-score-mode")).toBe("note");
  });

  it("选择工具：单击音符=选中；点空白=取消选中；不落音", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    clickMode(container, "select");
    const k3 = anchorForPitch(fixture, 6, 71);
    fire(overlayOf(container), "pointerdown", { clientX: k3.x, clientY: k3.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k3");
    // 点空白（tick1 无符号起点）→ 取消选中；音符数不变
    const blank = anchorFor(fixture, 1);
    fire(overlayOf(container), "pointerdown", { clientX: blank.x, clientY: blank.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("");
    expect(noteIds(container)).toEqual(["k1", "k2", "k3"]);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
  });

  it("橡皮工具：点音符即删", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    clickMode(container, "erase");
    const k2 = anchorFor(fixture, 3);
    fire(overlayOf(container), "pointerdown", { clientX: k2.x, clientY: k2.y });
    expect(noteIds(container)).toEqual(["k1", "k3"]);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
  });

  it("橡皮工具：按住拖过连续擦（down@k1 → move@k3 → up 双删）", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    clickMode(container, "erase");
    const down = anchorFor(fixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: down.x, clientY: down.y });
    expect(noteIds(container)).toEqual(["k2", "k3"]);
    const over = anchorFor(fixture, 6);
    fire(overlayOf(container), "pointermove", { clientX: over.x, clientY: over.y });
    expect(noteIds(container)).toEqual(["k2"]);
    fire(overlayOf(container), "pointerup", { clientX: over.x, clientY: over.y });
    expect(noteIds(container)).toEqual(["k2"]);
  });

  it("休止工具 = 输入休止（570）：点已有音区间 → 不动+提示；点空位 → 光标前移到段末尾", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    clickMode(container, "rest");
    // 在 k1 跨度 [0,3) 内（tick0 锚）写八分休止 → 与 k1 重叠 → 不动 + 统一提示
    const at = anchorFor(fixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    expect(rootEl(container).getAttribute("data-score-status")).toContain("这里已有音——先擦掉，或换一个位置");
    const notes = modelOf(container).notes ?? [];
    expect(notes).toHaveLength(3); // 全部原样
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0"); // 光标不动
    // 纯空位（tick6 后半 [6,8)?——k3 [6,8) 占用；用 tick4 [4,6) 空档）→ 光标前移
    const free = anchorFor(fixture, 4);
    fire(overlayOf(container), "pointerdown", { clientX: free.x, clientY: free.y });
    expect(modelOf(container).notes ?? []).toHaveLength(3); // 谱面显示不变
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("6"); // tick4+2
    expect(rootEl(container).getAttribute("data-score-status")).toContain("休止 @");
  });

  it("休止工具：纯空白位写入=模型零变化（休止是推导呈现，不是对象）", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: emptyModel, clipLengthBeats: 8 }));
    clickMode(container, "rest");
    const at = anchorFor(emptyModel, 4);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    expect(modelOf(container).notes ?? []).toHaveLength(0);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("6");
  });

  it("铅笔连落三音 id 互不相同；橡皮点一个只删一个（557 本地编号）", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: emptyModel, clipLengthBeats: 8 }));
    // 连落三个八分（每次点击前按当前模型重算锚点，模拟真实作答链）
    let current: ScoreModel = emptyModel;
    for (const tick of [0, 2, 4]) {
      const at = anchorFor(current, tick);
      fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
      current = modelOf(container);
    }
    const ids = noteIds(container);
    expect(ids).toHaveLength(3);
    expect(new Set(ids).size).toBe(3); // 557：三音同号 local-1 即缺陷
    // 橡皮点第一个音（按其自身起点锚）→ 只删一个
    clickMode(container, "erase");
    const firstStartTick = Math.round((modelOf(container).notes ?? [])[0].startBeats * 4);
    const at = anchorFor(modelOf(container), firstStartTick);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    expect(noteIds(container)).toHaveLength(2);
  });
});

describe("555 清空与选中信息", () => {
  it("清空：确认后清掉全部音符；取消不变；放弃修改回基线", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const clearButton = container.querySelector<HTMLElement>("[data-score-clear-all]");
    expect(clearButton).not.toBeNull();
    fire(clearButton!, "click");
    expect(container.querySelector("[data-score-clear-confirm]")).not.toBeNull();
    fire(container.querySelector<HTMLElement>("[data-score-clear-cancel]")!, "click");
    expect(noteIds(container)).toEqual(["k1", "k2", "k3"]); // 取消不变
    fire(container.querySelector<HTMLElement>("[data-score-clear-all]")!, "click");
    fire(container.querySelector<HTMLElement>("[data-score-clear-confirm-apply]")!, "click");
    expect(noteIds(container)).toEqual([]);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    // 放弃修改 → 回内核/基线状态
    fire(container.querySelector<HTMLElement>("[data-score-discard]")!, "click");
    expect(noteIds(container)).toEqual(["k1", "k2", "k3"]);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
  });

  it("选中信息：第 N 小节第 X 拍起 · 长 Y 拍 · 音高", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const infoEl = () => container.querySelector<HTMLElement>("[data-score-selection-info]");
    expect(infoEl()).not.toBeNull();
    expect(infoEl()!.getAttribute("data-score-selection-info")).toBe("");
    clickMode(container, "select");
    const k3 = anchorForPitch(fixture, 6, 71);
    fire(overlayOf(container), "pointerdown", { clientX: k3.x, clientY: k3.y });
    const info = infoEl()!.getAttribute("data-score-selection-info") ?? "";
    expect(info).toContain("第 1 小节第 2 拍起");
    expect(info).toContain("长 0.5 拍");
    expect(info).toContain("音高 B4");
  });
});

describe("555 提交即写入并提交", () => {
  it("未修改提交返回 clean 且不弹确认框", async () => {
    const ref = createRef<ScoreWorkbenchPanelHandle>();
    const { bridge, applyPatch } = makeBridge();
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { ref, initialModel: emptyModel, kernelFactory: () => bridge, target, targetValid: true })
    );
    await flushKernel(container);
    let outcome: ScorePanelSubmitOutcome | null = null;
    act(() => {
      void ref.current!.submitForLesson().then((value) => {
        outcome = value;
      });
    });
    await act(async () => {
      await Promise.resolve();
    });
    expect(outcome).toBe("clean");
    expect(container.querySelector("[data-score-confirm]")).toBeNull();
    expect(applyPatch).not.toHaveBeenCalled();
  });

  it("有修改提交：取消 → canceled，applyPatch 未调用，确认框关闭", async () => {
    const ref = createRef<ScoreWorkbenchPanelHandle>();
    const { bridge, applyPatch } = makeBridge();
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { ref, initialModel: emptyModel, kernelFactory: () => bridge, target, targetValid: true })
    );
    await flushKernel(container);
    // 制造未写入修改（铅笔落一音）
    const at = anchorFor(emptyModel, 4);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    let outcome: ScorePanelSubmitOutcome | null = null;
    act(() => {
      void ref.current!.submitForLesson().then((value) => {
        outcome = value;
      });
    });
    await act(async () => {
      await Promise.resolve();
    });
    // 确认框在场且文案「写入内核并提交本步」；此刻 applyPatch 未调用
    const dialog = container.querySelector("[data-score-confirm]");
    expect(dialog).not.toBeNull();
    expect((dialog!.textContent ?? "")).toContain("写入内核并提交本步");
    expect(applyPatch).not.toHaveBeenCalled();
    fire(container.querySelector<HTMLElement>("[data-score-cancel-apply]")!, "click");
    await act(async () => {
      await Promise.resolve();
    });
    expect(outcome).toBe("canceled");
    expect(applyPatch).not.toHaveBeenCalled();
    expect(container.querySelector("[data-score-confirm]")).toBeNull();
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true"); // 缓冲保留
  });

  it("有修改提交：确认 → 先写入（applyPatch 调用）后返回 applied，缓冲重基", async () => {
    const ref = createRef<ScoreWorkbenchPanelHandle>();
    const appliedModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "kernel-1", pitch: 72, startBeats: 1, lengthBeats: 0.5 }]
    };
    const { bridge, applyPatch } = makeBridge({
      ok: true,
      value: { ...loadedSnapshot, model: appliedModel }
    });
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { ref, initialModel: emptyModel, kernelFactory: () => bridge, target, targetValid: true })
    );
    await flushKernel(container);
    const at = anchorFor(emptyModel, 4);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    let outcome: ScorePanelSubmitOutcome | null = null;
    act(() => {
      void ref.current!.submitForLesson().then((value) => {
        outcome = value;
      });
    });
    await act(async () => {
      await Promise.resolve();
    });
    fire(container.querySelector<HTMLElement>("[data-score-confirm-apply]")!, "click");
    // outcome 解析时 applyPatch 必已调用（先写入后返回）
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(outcome).toBe("applied");
    expect(applyPatch).toHaveBeenCalledTimes(1);
    expect(rootEl(container).getAttribute("data-score-apply-state")).toBe("saved");
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false"); // 回读重基
    expect(noteIds(container)).toEqual(["kernel-1"]);
  });

  it("写入失败提交：failed 且缓冲保留", async () => {
    const ref = createRef<ScoreWorkbenchPanelHandle>();
    const { bridge, applyPatch } = makeBridge({ ok: false, error: "bridge boom" });
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { ref, initialModel: emptyModel, kernelFactory: () => bridge, target, targetValid: true })
    );
    await flushKernel(container);
    const at = anchorFor(emptyModel, 4);
    fire(overlayOf(container), "pointerdown", { clientX: at.x, clientY: at.y });
    let outcome: ScorePanelSubmitOutcome | null = null;
    act(() => {
      void ref.current!.submitForLesson().then((value) => {
        outcome = value;
      });
    });
    await act(async () => {
      await Promise.resolve();
    });
    fire(container.querySelector<HTMLElement>("[data-score-confirm-apply]")!, "click");
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(outcome).toBe("failed");
    expect(applyPatch).toHaveBeenCalledTimes(1);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true"); // 缓冲保留可继续编辑
  });
});

describe("558 就绪滚入视野", () => {
  it("内核就绪后滚入一次（轮询重渲染不重复）；jsdom 缺 scrollIntoView 时判空跳过", async () => {
    const calls: unknown[] = [];
    const original = Element.prototype.scrollIntoView;
    Element.prototype.scrollIntoView = function mockScroll(this: Element, arg?: unknown) {
      calls.push(arg);
    } as typeof Element.prototype.scrollIntoView;
    try {
      const ref = createRef<ScoreWorkbenchPanelHandle>();
      const { bridge } = makeBridge();
      const { container } = mount(
        createElement(ScoreWorkbenchPanel, { ref, initialModel: emptyModel, kernelFactory: () => bridge, target, targetValid: true })
      );
      await flushKernel(container);
      // 模拟 3 秒 playhead 轮询引发的多次重渲染：ready 已 true → 不再重复滚
      await act(async () => {
        await Promise.resolve();
        await Promise.resolve();
      });
      expect(calls.length).toBe(1);
      expect(calls[0]).toEqual({ block: "end" });
    } finally {
      if (original === undefined) {
        delete (Element.prototype as { scrollIntoView?: unknown }).scrollIntoView;
      } else {
        Element.prototype.scrollIntoView = original;
      }
    }
  });
});
