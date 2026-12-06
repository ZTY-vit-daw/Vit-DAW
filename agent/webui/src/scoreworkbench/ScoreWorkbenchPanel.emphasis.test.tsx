// @vitest-environment jsdom
// 508 SCORE-HIGHLIGHT-1：面板 emphasis 图层单测——三态并存（emphasis/选中/游标）
// 与通道独立（编辑路径零接触）。事件派发/坐标反算同 ScoreWorkbenchPanel.test.tsx
// 既有口径（jsdom 24 无 PointerEvent，MouseEvent 派发 pointerdown；同模型确定性布局）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";

// M4 游标测试缝：mock /agent/ui/state 轮询（playhead 1.0s、is_playing）。
const uiStateMock = vi.fn(async () => ({
  status: "ok",
  ui_context: { playhead_seconds: 1.0, is_playing: true }
}));
vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: () => uiStateMock()
}));
import type { ScoreKernelBridge } from "./kernel";
import type { ScoreModel } from "./model";
import { renderScoreInto, EMPHASIS_FILL, EMPHASIS_STROKE } from "./render";
import { beatsPerMeasure } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const target = { projectKey: "fixture.vit", trackID: "track-test", clipID: "clip-test", trackName: "测试轨", clipName: "测试片段" };

const fixture: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "h1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
    { id: "h2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
    { id: "h3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 },
    { id: "h4", pitch: 76, startBeats: 2.5, lengthBeats: 1.0 },
    { id: "h5", pitch: 79, startBeats: 3.5, lengthBeats: 1.0 },
    { id: "h6", pitch: 74, startBeats: 4.5, lengthBeats: 0.5 }
  ]
};

// 固定音集合（题库高亮数据替身）：h1 + h3（含被选中音符本身=重叠态必须并存）。
const emphasisTargets = [
  { pitch: 72, startBeats: 0 },
  { pitch: 71, startBeats: 1.5 }
];

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, options: { clientX?: number; clientY?: number } = {}): void {
  const event = new MouseEvent(type, {
    bubbles: true,
    cancelable: true,
    clientX: options.clientX ?? 0,
    clientY: options.clientY ?? 0,
    button: 0
  });
  act(() => {
    target.dispatchEvent(event);
  });
}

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

function svgHostOf(container: HTMLElement): HTMLElement {
  const host = container.querySelector<HTMLElement>("[data-score-svg]");
  if (!host) throw new Error("svg host missing");
  return host;
}

function flush(): Promise<unknown> {
  return act(async () => {
    await Promise.resolve();
  });
}

afterEach(() => {
  document.body.textContent = "";
});

describe("508 emphasis layer on the panel", () => {
  it("emphasis, selection and cursor coexist in independent channels (three-state test)", async () => {
    // 游标通道：快照（clip 起点 0.5s、120bpm）+ 轮询 playhead 1.0s → clip 内 1.0 拍。
    const snapshot = { model: fixture, clipLengthBeats: 6, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0.5 };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: snapshot })
    };
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge, emphasis: emphasisTargets })
    );
    await flush();
    await flush();

    // emphasis 通道：2 锚点（pitch+onset）落 data 层披露 + 琥珀字形落 SVG。
    const host = svgHostOf(container);
    expect(host.getAttribute("data-score-emphasis-count")).toBe("2");
    expect(host.getAttribute("data-score-emphasis-positions")).toBe("0,1.5");
    expect(host.getAttribute("data-score-emphasis-unmatched")).toBe("0");
    const amberGlyphs = container.querySelectorAll(`[fill="${EMPHASIS_FILL}"]`);
    expect(amberGlyphs.length).toBeGreaterThanOrEqual(2);
    expect(container.querySelector(`[stroke="${EMPHASIS_STROKE}"]`)).not.toBeNull();

    // 选中通道：点击 h1（tick0）→ data-score-selection，与 emphasis 同音不互斥。
    const anchor = anchorFor(fixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("h1");

    // 游标通道：M4 竖线在场（beat 1.000 → 行 0），与上述两通道并存。
    expect(rootEl(container).getAttribute("data-score-cursor-beat")).toBe("1.000");
    const cursor = container.querySelector("[data-score-cursor]");
    expect(cursor).not.toBeNull();
    expect(cursor?.getAttribute("data-score-cursor-measure")).toBe("0");

    // 三通道同时在场（并存断言落点）。
    expect(host.getAttribute("data-score-emphasis-count")).toBe("2");
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("h1");
    expect(container.querySelector("[data-score-cursor]")).not.toBeNull();

    // 样式可区分：emphasis 琥珀 ≠ 选中蓝（#60a5fa 族）≠ 游标红（score-cursor CSS 类，
    // rgba(239,68,68,.9)——常量级断言+通道分离，jsdom 不算样式表）。
    expect(EMPHASIS_FILL).not.toBe("#60a5fa");
    expect(EMPHASIS_STROKE).not.toBe("#60a5fa");
    expect(cursor?.getAttribute("class")).toBe("score-cursor");
  });

  it("editing the model through the selection channel updates the emphasis layer without blocking edits", async () => {
    const snapshot = { model: fixture, clipLengthBeats: 6, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0.5 };
    const bridge: ScoreKernelBridge = {
      kind: "agent",
      applyPatch: async () => ({ ok: false, error: "not under test" }),
      reload: async () => ({ ok: true, value: snapshot })
    };
    const { container } = mount(
      createElement(ScoreWorkbenchPanel, { initialModel: fixture, target, kernelFactory: () => bridge, emphasis: emphasisTargets })
    );
    await flush();
    await flush();
    const anchor = anchorFor(fixture, 0);
    fire(overlayOf(container), "pointerdown", { clientX: anchor.x, clientY: anchor.y });
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("h1");

    // 删除选中音 h1：编辑路径不受 emphasis 影响；h1 目标转为未命中（fail-honest）。
    const deleteButton = container.querySelector<HTMLElement>("[data-score-delete]");
    if (!deleteButton) throw new Error("delete button missing");
    fire(deleteButton, "click");
    const host = svgHostOf(container);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("");
    expect(host.getAttribute("data-score-emphasis-count")).toBe("1");
    expect(host.getAttribute("data-score-emphasis-positions")).toBe("1.5");
    expect(host.getAttribute("data-score-emphasis-unmatched")).toBe("1");
  });

  it("without the emphasis prop the layer stays absent (attrs zeroed, no amber glyphs)", () => {
    const { container } = mount(createElement(ScoreWorkbenchPanel, { initialModel: fixture }));
    const host = svgHostOf(container);
    expect(host.getAttribute("data-score-emphasis-count")).toBe("0");
    expect(host.getAttribute("data-score-emphasis-positions")).toBe("");
    expect(host.getAttribute("data-score-emphasis-unmatched")).toBe("0");
    expect(container.querySelectorAll(`[fill="${EMPHASIS_FILL}"]`).length).toBe(0);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("");
  });
});
