// @vitest-environment jsdom
// 561 SCORE-DUR-SNAP-1 面板面：
//  a/b 落点按所选时值吸附（四分只落拍线；八分落拍线与半拍）；
//  c/d/e 重叠不写入/不移动（铅笔落音 / 光标写音 / 拖动，三处同一判定同一提示）；
//  f 面板重挂后时值选择保留（同 clip=同一步；无 target 本地模式不恢复）；
//  g 选中信息补记谱说明（半拍起的四分=两个八分延音）。
// jsdom 24 无 PointerEvent——MouseEvent 派发 pointerdown/move/up（同 M2 口径）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import type { ScoreKernelBridge } from "./kernel";
import { deserializeModel, type ScoreModel } from "./model";
import { renderScoreInto, yForPitch } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// ---- fixtures（2/4，8 tick=一小节；本地模式渲染 1 小节，锚点 tick 0..7）----
// k1=[2,6)：半拍起的四分（与 [0,4) 四分落点部分重叠的靶子）
const overlapPartialModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [{ id: "k1", pitch: 72, startBeats: 0.5, lengthBeats: 1 }]
};
// k1=[2,4)：被 [0,4) 四分完全覆盖的靶子
const overlapFullModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [{ id: "k1", pitch: 72, startBeats: 0.5, lengthBeats: 0.5 }]
};
// k1=[0,2)：光标（tick0）处写八分即撞上的靶子
const caretModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [{ id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.5 }]
};
// k1=[0,4) 四分 + k2=[6,8) 八分：拖 k2 → tick2 撞 k1；→ tick4（[4,6)）空档可移
const dragModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "k1", pitch: 72, startBeats: 0, lengthBeats: 1 },
    { id: "k2", pitch: 67, startBeats: 1.5, lengthBeats: 0.5 }
  ]
};
// k1=[2,6) 半拍起四分（两个八分延音链）+ k2=[6,8) 半拍起八分（单符号，无链）
const selectionInfoModel: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "k1", pitch: 72, startBeats: 0.5, lengthBeats: 1 },
    { id: "k2", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 }
  ]
};
const emptyModel: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };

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

function fire(targetEl: HTMLElement, type: string, options: { clientX?: number; clientY?: number; key?: string } = {}): void {
  act(() => {
    if (type === "keydown") {
      targetEl.dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key: options.key ?? "Enter" }));
      return;
    }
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
  return deserializeModel(rootEl(container).getAttribute("data-score-model") ?? "");
}

function statusOf(container: HTMLElement): string {
  return rootEl(container).getAttribute("data-score-status") ?? "";
}

// 锚点反算（本地模式=无 minTotalTicks；scratch 同布局确定性渲染）。
function anchorAtTick(tick: number, model: ScoreModel = emptyModel, grid?: "eighth" | "sixteenth"): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, ...(grid ? { grid } : {}) });
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return anchor.x;
}

function yForPitchLocal(model: ScoreModel, pitch: number, grid?: "eighth" | "sixteenth"): number {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, ...(grid ? { grid } : {}) });
  return yForPitch(result, 0, pitch);
}

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

function localPanel(model: ScoreModel, grid?: "eighth" | "sixteenth") {
  return mount(
    createElement(ScoreWorkbenchPanel, {
      initialModel: model,
      ...(grid ? { grid } : {})
    })
  );
}

// ---- f 用：内核桥装载面板（clipID=同一步身份；重挂恢复的载体）----
const bridgeTarget = (clipID: string) => ({
  projectKey: "fixture.vit",
  trackID: "track-test",
  clipID,
  trackName: "测试轨",
  clipName: "测试片段"
});
const emptyClipModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
const loadedSnapshot = {
  model: emptyClipModel,
  clipLengthBeats: 8,
  tempoBPM: 120,
  timeSignatureLabel: "4/4",
  clipStartSeconds: 0
};
const bridge: ScoreKernelBridge = {
  kind: "agent",
  applyPatch: async () => ({ ok: false, error: "not under test" }),
  reload: async () => ({ ok: true, value: loadedSnapshot })
};

function kernelPanel(clipID: string) {
  return mount(
    createElement(ScoreWorkbenchPanel, {
      initialModel: emptyClipModel,
      target: bridgeTarget(clipID),
      kernelFactory: () => bridge
    })
  );
}

async function flushKernel(container: HTMLElement): Promise<void> {
  await act(async () => {
    await Promise.resolve();
  });
  expect(rootEl(container).getAttribute("data-score-kernel")).toBe("connected");
}

async function unmountRegistered(): Promise<void> {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
}

afterEach(async () => {
  await unmountRegistered();
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("561 落点按所选时值吸附", () => {
  it("a: 选四分、点拍线右侧半拍位置 → 落在拍线（startTick % 4 == 0）", () => {
    const { container } = localPanel(emptyModel, "eighth");
    clickDur(container, 4);
    const x0 = anchorAtTick(0, emptyModel, "eighth");
    const x2 = anchorAtTick(2, emptyModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x0 + (x2 - x0) * 0.6 + 1, clientY: yForPitchLocal(emptyModel, 72, "eighth") });
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    const startTicks = Math.round(notes[0].startBeats * 4);
    expect(startTicks % 4).toBe(0); // 拍线，绝不半拍
    expect([0, 4]).toContain(startTicks);
    expect(notes[0].lengthBeats).toBe(1); // 四分原样写入
  });

  it("b: 选八分、同一点 → 落在半拍（tick2）", () => {
    const { container } = localPanel(emptyModel, "eighth");
    clickDur(container, 2);
    const x0 = anchorAtTick(0, emptyModel, "eighth");
    const x2 = anchorAtTick(2, emptyModel, "eighth");
    fire(overlayOf(container), "pointerdown", { clientX: x0 + (x2 - x0) * 0.6 + 1, clientY: yForPitchLocal(emptyModel, 72, "eighth") });
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(Math.round(notes[0].startBeats * 4)).toBe(2);
  });

  it("悬停虚影与点击落音同一份吸附结果（同 tick）", () => {
    const { container } = localPanel(emptyModel, "eighth");
    clickDur(container, 4);
    const x0 = anchorAtTick(0, emptyModel, "eighth");
    const x2 = anchorAtTick(2, emptyModel, "eighth");
    fire(overlayOf(container), "pointermove", { clientX: x0 + (x2 - x0) * 0.6 + 1, clientY: yForPitchLocal(emptyModel, 72, "eighth") });
    const preview = container.querySelector("[data-score-preview]");
    expect(preview).not.toBeNull();
    const previewTick = Number(preview!.getAttribute("data-score-preview-tick"));
    expect(previewTick % 4).toBe(0); // 虚影=相容拍线（与 a 同函数）
    // 点击落在虚影同一 tick
    fire(overlayOf(container), "pointerdown", { clientX: x0 + (x2 - x0) * 0.6 + 1, clientY: yForPitchLocal(emptyModel, 72, "eighth") });
    expect(Math.round(modelOf(container).notes[0].startBeats * 4)).toBe(previewTick);
  });
});

describe("561 重叠不写入/不移动（铅笔/光标/拖动同一提示）", () => {
  const MESSAGE = "这里已有音——先擦掉，或换一个位置";

  it("c: 铅笔四分撞已有音（部分重叠）→ 不写入、有提示、旧音时值不变", () => {
    const { container } = localPanel(overlapPartialModel, "eighth"); // k1=[2,6)
    clickDur(container, 4);
    // 点 tick0 锚（tick0 无符号）→ 四分落 [0,4) 与 k1 部分重叠
    fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(0, overlapPartialModel, "eighth") + 1, clientY: yForPitchLocal(overlapPartialModel, 72, "eighth") });
    expect(statusOf(container)).toContain(MESSAGE);
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(1);
    expect(notes[0].id).toBe("k1");
    expect(notes[0].lengthBeats).toBe(1); // 旧音时值不变（不被截短）
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0"); // 光标不动
    // 再点 tick6 锚 → 四分吸附拍线 4 → [4,8) 仍与 k1 [2,6) 部分重叠 → 拒绝
    fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(6, overlapPartialModel, "eighth") + 1, clientY: yForPitchLocal(overlapPartialModel, 72, "eighth") });
    expect(statusOf(container)).toContain(MESSAGE);
    expect(modelOf(container).notes).toHaveLength(1);
  });

  it("c: 铅笔四分完全覆盖已有音 → 拒绝；切八分落空档 → 正常写入", () => {
    const { container } = localPanel(overlapFullModel, "eighth"); // k1=[2,4)
    clickDur(container, 4);
    fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(0, overlapFullModel, "eighth") + 1, clientY: yForPitchLocal(overlapFullModel, 72, "eighth") });
    expect(statusOf(container)).toContain(MESSAGE);
    const refused = modelOf(container).notes;
    expect(refused).toHaveLength(1);
    expect(refused[0].lengthBeats).toBe(0.5); // k1 完整
    // 正例：八分落 [6,8)（空档）→ 写入（吸附 561 规则内照常可落）
    clickDur(container, 2);
    fire(overlayOf(container), "pointerdown", { clientX: anchorAtTick(6, overlapFullModel, "eighth") + 1, clientY: yForPitchLocal(overlapFullModel, 72, "eighth") });
    const notes = modelOf(container).notes;
    expect(notes).toHaveLength(2);
    expect(notes.find((note) => note.startBeats === 1.5)?.lengthBeats).toBe(0.5);
  });

  it("d: 光标处写音撞已有音（按钮与回车）→ 不写入、有提示、光标不动", () => {
    const { container } = localPanel(caretModel, "eighth"); // k1=[0,2)，光标初始 0
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0");
    fire(container.querySelector<HTMLElement>("[data-score-step]")!, "click");
    expect(statusOf(container)).toContain(MESSAGE);
    expect(modelOf(container).notes).toHaveLength(1); // k1 原样
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0");
    // 回车路径同样拒绝
    fire(rootEl(container), "keydown", { key: "Enter" });
    expect(statusOf(container)).toContain(MESSAGE);
    expect(modelOf(container).notes).toHaveLength(1);
  });

  it("e: 拖动到与别的音重叠 → 不动、有提示；拖到空档 → 正常移动", () => {
    const { container } = localPanel(dragModel, "eighth"); // k1=[0,4) k2=[6,8)
    const downX = anchorAtTick(6, dragModel, "eighth");
    const downY = yForPitchLocal(dragModel, 67, "eighth");
    const upOverlapX = anchorAtTick(2, dragModel, "eighth");
    const upFreeX = anchorAtTick(4, dragModel, "eighth");
    // 拖 k2 → tick2：目标 [2,4) ⊂ k1[0,4) 部分重叠 → 不动
    fire(overlayOf(container), "pointerdown", { clientX: downX + 1, clientY: downY });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k2");
    fire(overlayOf(container), "pointerup", { clientX: upOverlapX + 1, clientY: downY });
    expect(statusOf(container)).toContain(MESSAGE);
    expect(modelOf(container).notes.find((note) => note.id === "k2")?.startBeats).toBe(1.5);
    expect(modelOf(container).notes.find((note) => note.id === "k1")?.lengthBeats).toBe(1); // k1 不被切短
    // 再拖 k2 → tick4：目标 [4,6) 空档（与 k1 相接）→ 正常移动（吸附与点击同一函数）
    fire(overlayOf(container), "pointerdown", { clientX: downX + 1, clientY: downY });
    fire(overlayOf(container), "pointerup", { clientX: upFreeX + 1, clientY: downY });
    expect(modelOf(container).notes.find((note) => note.id === "k2")?.startBeats).toBe(1);
  });
});

describe("561 时值选择重挂保留", () => {
  it("f: 同 clipID 重挂 → 恢复上一次选择的时值（不回落八分）；新 clipID → 缺省八分", async () => {
    const first = kernelPanel("clip-561-f");
    await flushKernel(first.container);
    clickDur(first.container, 4);
    expect(rootEl(first.container).getAttribute("data-score-duration")).toBe("4");
    await unmountRegistered(); // 重挂 = 同 clip 卸载后重挂（key={clipID} 场景）
    const second = kernelPanel("clip-561-f");
    await flushKernel(second.container);
    expect(rootEl(second.container).getAttribute("data-score-duration")).toBe("4");
    await unmountRegistered();
    // 不同 clip（另一步）→ 缺省八分（同一步口径，不跨步携带）
    const third = kernelPanel("clip-561-f-other");
    await flushKernel(third.container);
    expect(rootEl(third.container).getAttribute("data-score-duration")).toBe("2");
  });

  it("f: 本地模式（无 target）重挂 → 恒缺省八分（测试确定性）", () => {
    const first = localPanel(emptyModel, "eighth");
    clickDur(first.container, 4);
    expect(rootEl(first.container).getAttribute("data-score-duration")).toBe("4");
    const second = localPanel(emptyModel, "eighth");
    expect(rootEl(second.container).getAttribute("data-score-duration")).toBe("2");
  });
});

describe("561 选中信息补记谱说明", () => {
  it("g: 半拍起的四分（两个八分延音链）→ 选中信息含「从后半拍起，记谱写成两个八分延音」", () => {
    const { container } = localPanel(selectionInfoModel, "eighth");
    const infoEl = () => container.querySelector<HTMLElement>("[data-score-selection-info]");
    // 选中 k1：其链首符号在 tick2（y 按 C5 谱位）
    fire(overlayOf(container), "pointerdown", {
      clientX: anchorAtTick(2, selectionInfoModel, "eighth") + 1,
      clientY: yForPitchLocal(selectionInfoModel, 72, "eighth")
    });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k1");
    const info = infoEl()!.getAttribute("data-score-selection-info") ?? "";
    expect(info).toContain("从后半拍起，记谱写成两个八分延音");
    // 对照：半拍起的**八分**（k2=[6,8) 单符号、无延音链）→ 不加注
    fire(overlayOf(container), "pointerdown", {
      clientX: anchorAtTick(6, selectionInfoModel, "eighth") + 1,
      clientY: yForPitchLocal(selectionInfoModel, 71, "eighth")
    });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k2");
    const info2 = infoEl()!.getAttribute("data-score-selection-info") ?? "";
    expect(info2).not.toContain("两个八分延音");
    expect(info2).toContain("音高 B4"); // 既有读数仍在
  });
});
