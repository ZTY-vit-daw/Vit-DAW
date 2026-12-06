// @vitest-environment jsdom
// SCORE-WORKBENCH-1 M2：面板交互测试（react-dom/client + React19 act；零新测试依赖）。
// jsdom 24 无 PointerEvent/ResizeObserver/setPointerCapture——事件用 MouseEvent 派发
// "pointerdown/move/up"（React 根委托按事件类型分发；面板代码 ?. 守卫 pointer capture）。
// 点击坐标由 renderScoreInto 同模型确定性布局反算（369 亲证：同输入同布局）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it } from "vitest";

import { vi } from "vitest";
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";

// M4 游标测试缝：mock /agent/ui/state 轮询（ui_context 白名单键族）。
const uiStateMock = vi.fn(async () => ({
  status: "ok",
  ui_context: { playhead_seconds: 1.0, is_playing: true }
}));
vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: () => uiStateMock()
}));
import type { ScoreKernelBridge, ApplyPatchOp, KernelBridgeResult } from "./kernel";
import { deserializeModel, serializeModel, type ScoreModel } from "./model";
import { beatsPerMeasure } from "./model";
import { renderScoreInto, yForPitch } from "./render";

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

// 相邻同音高对（延音建立 fixture）——b 跨拍线（tick4），合并后 a=[0,6) 构成延音链
const tieFixture: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "a", pitch: 72, startBeats: 0, lengthBeats: 0.5 },
    { id: "b", pitch: 72, startBeats: 0.5, lengthBeats: 1.0 }
  ]
};

// 555 测试卫生：登记每个 mount 出的 root——afterEach 统一卸载并等在途异步
// （M4 playhead 250ms 轮询 promise / 内核装载 promise）落定。修复：测试环境
// 拆除后 React 调度任务触发 `ReferenceError: window is not defined`
//（coord/runs/2026-11-29-gate/556_vitest.log 末尾 Unhandled Errors 段）。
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

function fire(target: HTMLElement, type: string, options: { clientX?: number; clientY?: number; button?: number } = {}): void {
  const event = new MouseEvent(type, {
    bubbles: true,
    cancelable: true,
    clientX: options.clientX ?? 0,
    clientY: options.clientY ?? 0,
    button: options.button ?? 0
  });
  act(() => {
    target.dispatchEvent(event);
  });
}

// anchor：反算某 tick 符号的点击坐标（独立 scratch 渲染，确定性同布局）。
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

// 462：音高精确锚点——点击 y 由 yForPitch 反算（点击谱面位置=目标音高的测试面）。
// x 仍取 tick 锚点（符号 x 或 462 网格外推锚点，均入 tickRows）。
function anchorForPitch(model: ScoreModel, tick: number, pitch: number): { x: number; y: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model);
  const measure = Math.floor(tick / (beatsPerMeasure(model.timeSignature) * 4));
  const row = result.tickRows.get(measure) ?? [];
  const point = row.find(([t]) => t === tick) ?? row[0];
  return { x: point[1] + 1, y: yForPitch(result, measure, pitch) };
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


function clickAt(anchor: { x: number; y: number }): { clientX: number; clientY: number } {
  return { clientX: anchor.x, clientY: anchor.y };
}

function clickDur(container: HTMLElement, value: number): void {
  const button = container.querySelector<HTMLElement>(`[data-score-dur="${value}"]`);
  if (!button) throw new Error(`duration button ${value} missing`);
  fire(button, "click");
}

function clickButton(container: HTMLElement, attr: string): void {
  const button = container.querySelector<HTMLElement>(`[${attr}]`);
  if (!button) throw new Error(`button ${attr} missing`);
  fire(button, "click");
}

afterEach(async () => {
  // 555 测试卫生：卸载全部 root（清掉 250ms 轮询定时器）并让已排队的 scheduler
  // Immediate 在环境仍存活时跑完——不改任何断言，只清理在途异步。
  await act(async () => {
    for (const root of mountedRoots.splice(0)) {
      root.unmount();
    }
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("ScoreWorkbenchPanel interactions (M2)", () => {
  it("renders initial fixture: svg present, clean state, local kernel tag", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const root = rootEl(container);
    expect(root.getAttribute("data-score-dirty")).toBe("false");
    expect(root.getAttribute("data-score-kernel")).toBe("local");
    expect(root.getAttribute("data-score-note-count")).toBe("3");
    expect(container.querySelector("[data-score-svg] svg")).not.toBeNull();
    expect(serializeModel(modelOf(container))).toBe(serializeModel(fixture));
  });

  it("click empty rest cell in note mode places a note at the clicked staff-line pitch (dirty, +1)", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    // tick 4 = beat 1.0（八分休止窗）；462：点击 y 由音高反算（C5=72）
    const anchor = anchorForPitch(fixture, 4, 72);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    const model = modelOf(container);
    expect(model.notes).toHaveLength(4);
    const placed = model.notes.find((note) => note.startBeats === 1 && note.lengthBeats === 0.5);
    expect(placed).toBeDefined();
    expect(placed?.pitch).toBe(72); // 点击谱线音高 C5
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    // 462：放置后音高下拉回写为本次点击音高（读数同步）
    expect((container.querySelector("[data-score-pitch]") as HTMLSelectElement).value).toBe("72");
  });

  // 462 核心回归：点击位置=目标音高——同一空档 tick 的两个不同谱线位置点击 → 两个不同音高。
  //（同 tick 已有音符符号时点击=选中（音高经竖直拖/下拉改写），paint 语义不变。）
  it("click position determines pitch: two staff positions produce two different pitches", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const g4 = anchorForPitch(fixture, 4, 67); // G4（第二线）
    fire(overlayOf(container), "pointerdown", { clientX: g4.x, clientY: g4.y });
    let model = modelOf(container);
    expect(model.notes.find((note) => note.startBeats === 1)?.pitch).toBe(67);
    // 撤回基线后同一空档的另一谱线位置（D5=74）→ 放出不同音高
    clickButton(container, "data-score-discard");
    const d5 = anchorForPitch(fixture, 4, 74);
    fire(overlayOf(container), "pointerdown", { clientX: d5.x, clientY: d5.y });
    model = modelOf(container);
    expect(model.notes.find((note) => note.startBeats === 1)?.pitch).toBe(74);
  });

  it("rest mode click = input rest (570): occupied span refused with note intact; free span moves the caret only", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    clickButton(container, "data-score-mode-rest");
    // 八分休止 @tick0：[0,2) 与 k1[0,3) 重叠 → 不动 + 统一提示（570 口径改写）
    const anchor = anchorFor(fixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    let model = modelOf(container);
    const k1 = model.notes.find((note) => note.id === "k1");
    expect(k1).toEqual({ id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.75 }); // 原样
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("0"); // 光标不动
    // 空档 [4,6)：八分休止 @tick4 → 音符不变、光标移到段末尾 tick6
    clickDur(container, 2);
    const anchor2 = anchorFor(fixture, 4);
    fire(overlayOf(container), "pointerdown", { clientX: anchor2.x, clientY: anchor2.y });
    model = modelOf(container);
    expect(model.notes).toHaveLength(3); // 谱面显示不变（空档本来画成休止）
    expect(rootEl(container).getAttribute("data-score-caret-tick")).toBe("6");
  });

  it("duration palette switches placed size; with selection it only changes the input duration (569)", () => {
    // 569 口径改写（两轮）：561 用稀疏 fixture 保「切换放置时值 + 选中后切时值=
    // 改写该音」；569 起面板只管下一个音——选中后点时值不改任何已有音。
    const sparse: ScoreModel = {
      timeSignature: fixture.timeSignature,
      notes: [{ id: "k1", pitch: 72, startBeats: 0, lengthBeats: 0.5 }]
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: sparse }));
    clickDur(container, 4); // 四分
    const anchor = anchorFor(sparse, 4);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    let model = modelOf(container);
    let placed = model.notes.find((note) => note.startBeats === 1);
    expect(placed?.lengthBeats).toBe(1);
    // 选中已有音后切时值 → 该音不变，只改输入时值（569）
    const noteAnchor = anchorFor(model, 4);
    fire(overlayOf(container), "pointerdown", { clientX: noteAnchor.x, clientY: noteAnchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).not.toBe("");
    clickDur(container, 2);
    model = modelOf(container);
    placed = model.notes.find((note) => note.id === placed?.id);
    expect(placed?.lengthBeats).toBe(1); // 不变（569）
    expect(rootEl(container).getAttribute("data-score-duration")).toBe("2"); // 输入时值已切
  });

  it("dot toggle on selected note cycles eighth <-> dotted eighth", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const anchor = anchorFor(fixture, 6); // k3 起点 tick6
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k3");
    clickButton(container, "data-score-toggle-dot");
    let model = modelOf(container);
    expect(model.notes.find((note) => note.id === "k3")?.lengthBeats).toBe(0.75);
    clickButton(container, "data-score-toggle-dot");
    model = modelOf(container);
    expect(model.notes.find((note) => note.id === "k3")?.lengthBeats).toBe(0.5);
  });

  it("tie establish merges adjacent same-pitch pair; tie release splits the chain", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: tieFixture }));
    const anchor = anchorFor(tieFixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    clickButton(container, "data-score-tie-establish");
    let model = modelOf(container);
    expect(model.notes).toHaveLength(1);
    expect(model.notes[0].lengthBeats).toBe(1.5); // a+b=[0,6) ticks，跨拍线
    // 现在是延音链（八分+四分 tie）——选中链首符号再解除（在链首末边界断开）
    const chainAnchor = anchorFor(model, 0);
    fire(overlayOf(container), "pointerdown", { clientX: chainAnchor.x, clientY: chainAnchor.y });
    clickButton(container, "data-score-tie-release");
    model = modelOf(container);
    expect(model.notes).toHaveLength(2);
    expect(model.notes.map((note) => [note.startBeats, note.lengthBeats]).sort()).toEqual([
      [0, 1],
      [1, 0.5]
    ]);
  });

  it("delete removes the selected note", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const anchor = anchorFor(fixture, 3); // k2
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k2");
    clickButton(container, "data-score-delete");
    const model = modelOf(container);
    expect(model.notes.some((note) => note.id === "k2")).toBe(false);
  });

  it("drag moves a note by grid steps (pointerdown on note, pointerup elsewhere)", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    // 462：按下/松开都锚在 k3 自身音高（B4=71）的谱线 y 上 → 纯时间位拖动
    const down = anchorForPitch(fixture, 6, 71);
    const up = anchorForPitch(fixture, 4, 71); // 目标 tick4，音高不变
    fire(overlayOf(container), "pointerdown", { clientX: down.x, clientY: down.y });
    fire(overlayOf(container), "pointerup", { clientX: up.x, clientY: up.y });
    const model = modelOf(container);
    const moved = model.notes.find((note) => note.id === "k3");
    expect(moved?.startBeats).toBe(1);
    expect(moved?.lengthBeats).toBe(0.5);
    expect(moved?.pitch).toBe(71); // 横向拖不改音高
  });

  // 462：竖直拖=改音高（时间位不变；setPitch 原语，不走 paint 覆盖）。
  it("vertical drag re-pitches the note with the time slot unchanged", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const down = anchorForPitch(fixture, 6, 71); // k3 @tick6，B4
    const up = anchorForPitch(fixture, 6, 76); // 同 tick，E5 谱位
    fire(overlayOf(container), "pointerdown", { clientX: down.x, clientY: down.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k3");
    fire(overlayOf(container), "pointerup", { clientX: up.x, clientY: up.y });
    const model = modelOf(container);
    const moved = model.notes.find((note) => note.id === "k3");
    expect(moved?.pitch).toBe(76);
    expect(moved?.startBeats).toBe(1.5); // 时间位不变
    expect(moved?.lengthBeats).toBe(0.5);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
  });

  // 462：音高下拉双语义——选中态=显式改写选中音符音高；无选中=只改放置默认。
  it("pitch dropdown re-pitches the selected note; without selection it only sets the default", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const select = () => container.querySelector<HTMLSelectElement>("[data-score-pitch]")!;
    // 无选中：改下拉不改模型
    act(() => {
      select().value = "67";
      select().dispatchEvent(new Event("change", { bubbles: true }));
    });
    expect(serializeModel(modelOf(container))).toBe(serializeModel(fixture));
    // 选中 k3（在其音高谱位点击）→ 改下拉 → 音高显式改写
    const anchor = anchorForPitch(fixture, 6, 71);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("k3");
    act(() => {
      select().value = "67";
      select().dispatchEvent(new Event("change", { bubbles: true }));
    });
    const model = modelOf(container);
    expect(model.notes.find((note) => note.id === "k3")?.pitch).toBe(67);
    expect(model.notes.find((note) => note.id === "k3")?.startBeats).toBe(1.5);
  });

  // 462：写入（apply）重载后新内核 id 音符仍可拖动（写入后不可拖缺陷回归）。
  it("after apply, reloaded notes with new kernel ids stay draggable", async () => {
    const applied: ApplyPatchOp[] = [];
    const baseModel: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [{ id: "kernel-1", pitch: 72, startBeats: 0, lengthBeats: 1 }]
    };
    // 内核回读自 assign 新 id（saved-N）——写入后拖动必须作用于新 id
    const savedModel: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [{ id: "saved-0", pitch: 72, startBeats: 0, lengthBeats: 1 }]
    };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async (patch) => {
        applied.push(patch);
        return { ok: true, value: { model: savedModel, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0 } };
      },
      reload: async () => ({ ok: true, value: { model: baseModel, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0 } })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    expect(serializeModel(modelOf(container))).toBe(serializeModel(baseModel));
    // 先做一次编辑产生 dirty（在空档 tick4 放符），确认写入
    fire(overlayOf(container), "pointerdown", clickAt(anchorForPitch(baseModel, 4, 67)));
    clickButton(container, "data-score-apply");
    clickButton(container, "data-score-confirm-apply");
    await act(async () => {
      await Promise.resolve();
    });
    expect(rootEl(container).getAttribute("data-score-apply-state")).toBe("saved");
    expect(serializeModel(modelOf(container))).toBe(serializeModel(savedModel));
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
    // 写入后拖动：竖直拖 saved-0（音高 72 → 76）
    const down = anchorForPitch(savedModel, 0, 72);
    const up = anchorForPitch(savedModel, 0, 76);
    fire(overlayOf(container), "pointerdown", { clientX: down.x, clientY: down.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("saved-0");
    fire(overlayOf(container), "pointerup", { clientX: up.x, clientY: up.y });
    const model = modelOf(container);
    expect(model.notes.find((note) => note.id === "saved-0")?.pitch).toBe(76);
    expect(model.notes.find((note) => note.id === "saved-0")?.startBeats).toBe(0);
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    expect(applied).toHaveLength(1); // 拖动只改本地缓冲，不自动写内核
  });

  it("apply without kernel is fail-honest: confirm shows error, no silent success", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const anchor = anchorFor(fixture, 4);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    clickButton(container, "data-score-apply");
    expect(container.querySelector("[data-score-confirm]")).not.toBeNull();
    clickButton(container, "data-score-confirm-apply");
    const root = rootEl(container);
    expect(root.getAttribute("data-score-apply-state")).toBe("error");
    expect(root.getAttribute("data-score-status")).toContain("未连接内核");
    expect(root.getAttribute("data-score-dirty")).toBe("true"); // 缓冲保留
  });

  it("discard reverts to the base model", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    fire(overlayOf(container), "pointerdown", clickAt(anchorFor(fixture, 4)));
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    clickButton(container, "data-score-discard");
    expect(serializeModel(modelOf(container))).toBe(serializeModel(fixture));
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("false");
  });

  it("mount with an agent bridge auto-loads the kernel snapshot (M3)", async () => {
    const kernelModel: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [
        { id: "kernel-1", pitch: 60, startBeats: 0, lengthBeats: 0.75 },
        { id: "kernel-2", pitch: 62, startBeats: 0.75, lengthBeats: 0.25 }
      ]
    };
    const snapshot = {
      model: kernelModel,
      clipLengthBeats: 8,
      tempoBPM: 120,
      timeSignatureLabel: "4/4",
      clipStartSeconds: 0
    };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: snapshot })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    const root = rootEl(container);
    expect(serializeModel(modelOf(container))).toBe(serializeModel(kernelModel));
    expect(root.getAttribute("data-score-dirty")).toBe("false");
    expect(root.getAttribute("data-score-timesig")).toBe("4/4");
    expect(root.getAttribute("data-score-tempo")).toBe("120");
  });

  it("mount load failure keeps the local model and surfaces the error (fail-honest)", async () => {
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: false, error: "analyze_midi_transformations requires a connected kernel" })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    const root = rootEl(container);
    expect(serializeModel(modelOf(container))).toBe(serializeModel(fixture));
    expect(root.getAttribute("data-score-status")).toContain("装载失败");
    expect(root.getAttribute("data-score-dirty")).toBe("false");
  });

  it("apply with a kernel bridge: single replace_region payload, snapshot rebases, saved state", async () => {
    const applied: ApplyPatchOp[] = [];
    const baseModel: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        { id: "kernel-1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
        { id: "kernel-2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
        { id: "kernel-3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 }
      ]
    };
    const editedModel: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        { id: "kernel-1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
        { id: "kernel-2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
        { id: "kernel-3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 },
        { id: "kernel-4", pitch: 72, startBeats: 1, lengthBeats: 0.5 }
      ]
    };
    const baseSnapshot = { model: baseModel, clipLengthBeats: 8, tempoBPM: 90, timeSignatureLabel: "2/4", clipStartSeconds: 0 };
    const editedSnapshot = { model: editedModel, clipLengthBeats: 8, tempoBPM: 90, timeSignatureLabel: "2/4", clipStartSeconds: 0 };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async (patch) => {
        applied.push(patch);
        return { ok: true, value: editedSnapshot };
      },
      reload: async () => ({ ok: true, value: baseSnapshot })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    expect(serializeModel(modelOf(container))).toBe(serializeModel(baseModel));
    // 在空档（tick4=beat1.0，baseModel 该处为休止）放一个八分 → dirty
    fire(overlayOf(container), "pointerdown", clickAt(anchorFor(baseModel, 4)));
    expect(rootEl(container).getAttribute("data-score-dirty")).toBe("true");
    clickButton(container, "data-score-apply");
    clickButton(container, "data-score-confirm-apply");
    await act(async () => {
      await Promise.resolve();
    });
    expect(applied).toHaveLength(1);
    expect(applied[0].op).toBe("replace_region");
    expect(applied[0].time_unit).toBe("beats");
    expect(applied[0].region_start).toBe(0);
    expect(applied[0].notes).toHaveLength(4);
    const root = rootEl(container);
    expect(root.getAttribute("data-score-apply-state")).toBe("saved");
    expect(root.getAttribute("data-score-dirty")).toBe("false");
    expect(serializeModel(modelOf(container))).toBe(serializeModel(editedModel));
    expect(root.getAttribute("data-score-kernel")).toBe("connected");
  });

  it("cursor renders from polled playhead with snapshot (M4): beat anchor + playing tag", async () => {
    const kernelModel: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [
        { id: "kernel-1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
        { id: "kernel-2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
        { id: "kernel-3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 }
      ]
    };
    const snapshot = { model: kernelModel, clipLengthBeats: 4, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0.5 };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: snapshot })
    };
    // playhead 1.0s、clip 起点 0.5s、120bpm → clip 内 1 拍
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    await act(async () => {
      await Promise.resolve();
    });
    const root = rootEl(container);
    expect(root.getAttribute("data-score-cursor-beat")).toBe("1.000");
    expect(root.getAttribute("data-score-cursor-playing")).toBe("true");
    const cursorEl = container.querySelector("[data-score-cursor]");
    expect(cursorEl).not.toBeNull();
    expect(cursorEl?.getAttribute("data-score-cursor-measure")).toBe("0");
    // 无快照（本地模式）不画游标、不轮询错位
    const localMount = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    expect(localMount.container.querySelector("[data-score-cursor]")).toBeNull();
    expect(rootEl(localMount.container).getAttribute("data-score-cursor-beat")).toBe("");
  });

  it("apply error keeps the buffer and surfaces the error", async () => {
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "RiskConfirm rejected" }),
      reload: async () => ({ ok: true, value: { model: fixture, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0 } })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    // 成功装载后编辑；写入失败必须保留缓冲。
    fire(overlayOf(container), "pointerdown", clickAt(anchorFor(fixture, 4)));
    clickButton(container, "data-score-apply");
    clickButton(container, "data-score-confirm-apply");
    await act(async () => {
      await Promise.resolve();
    });
    const root = rootEl(container);
    expect(root.getAttribute("data-score-apply-state")).toBe("error");
    expect(root.getAttribute("data-score-status")).toContain("RiskConfirm rejected");
    expect(root.getAttribute("data-score-dirty")).toBe("true");
  });

  // SCORE-ENTRY-REACH-1 (D4)：非网格 clip 拍长（377 实证形态：80bpm 工程 clip
  // 8.0s → 10.6667 拍）——渲染期 ModelError 由错误边界捕获，降级 UI 在场，
  // 面板不再整树卸载白板；重试按钮可用。
  it("non-grid clipLengthBeats is caught by the panel error boundary (no tree unmount)", async () => {
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: fixture, clipLengthBeats: 10.666666666666666 })
    );
    const boundary = container.querySelector("[data-score-error-boundary]");
    expect(boundary).not.toBeNull();
    expect(boundary?.getAttribute("data-score-error-message") ?? "").toContain("grid_misaligned");
    expect(container.querySelector("[data-score-root]")).toBeNull(); // 面板本体卸到边界，但容器树在
    const retry = boundary?.querySelector<HTMLButtonElement>("[data-score-error-retry]");
    expect(retry).not.toBeNull();
    act(() => {
      retry?.click();
    });
    // 重试=重挂：同一非网格值仍抛，边界再次捕获（不白屏、不未捕获崩溃）
    const boundaryAfter = container.querySelector("[data-score-error-boundary]");
    expect(boundaryAfter).not.toBeNull();
    expect(boundaryAfter?.getAttribute("data-score-error-message") ?? "").toContain("grid_misaligned");
  });

  // SCORE-ENTRY-REACH-1 (D4)：桥面网格化后的快照（clipLengthBeats=10.75 上取整
  // +raw 披露）装载——面板活着，duration 显形 10.75，status 披露上取整事实。
  it("kernel snapshot with gridded non-grid clip length mounts alive and discloses snap", async () => {
    const snapshot = {
      model: fixture,
      clipLengthBeats: 10.75,
      clipLengthBeatsRaw: 10.666666666666666,
      tempoBPM: 80,
      timeSignatureLabel: "2/4",
      clipStartSeconds: 0
    };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: snapshot })
    };
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge }));
    await act(async () => {
      await Promise.resolve();
    });
    expect(container.querySelector("[data-score-error-boundary]")).toBeNull();
    const root = rootEl(container);
    expect(root.getAttribute("data-score-status")).toContain("clip 10.75 拍");
    expect(root.getAttribute("data-score-status")).toContain("非网格已上取整");
    expect(root.getAttribute("data-score-tempo")).toBe("80");
  });
});
