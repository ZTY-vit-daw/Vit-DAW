// @vitest-environment jsdom
// 615 SCORE-TIE-GESTURE-1 面板面（先红后绿）：音尾拖接延音手势 + 可发现性。
//
//  1. 从音符「音尾热区」按下、拖到紧接的下一个同音高音上松开 → 建立延音（语义同
//     工具栏「延音接续」edit.tieEstablish：两内核音合并成一个长音；模型核对位置
//     与音高，686 教训——不只断 count）；
//  2. 非法目标不改缓冲并给原因 + 高亮「下一个音」：音高不同（圆滑线边界）/ 中间
//     隔休止 / 松手处不是下一个音；
//  3. Ctrl+Z 撤销覆盖新手势（建立 → 撤销回到两个音）；
//  4. 抓符头/符杆仍是移动（热区不截胡既有拖动——11-29 交互模型不变）；热区近零
//     位移=普通单击（只选中）；
//  5. 可发现性：未选中时「延音接续」按钮可点（非 disabled）且有 title 说明，点击
//     给「先点选一个音符再建立延音」；悬停可延长的音 → 提示「拖音尾到后一个音
//     可延长」；悬停音尾热区 → data-score-tie-tail 披露。
//
// 坐标口径与既有 jsdom 测试一致：renderScoreInto 同模型确定性布局反算；rect 全 0
// → client 坐标=渲染坐标；音尾热区/符头位置由 tieTailZoneForSegment 常量反算。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { ScoreWorkbenchPanel, TIE_TAIL_ZONE_MAX_PX, tieTailZoneForSegment } from "./ScoreWorkbenchPanel";
import { deserializeModel, type ScoreModel } from "./model";
import { NOTEHEAD_CENTER_OFFSET_PX, renderScoreInto, yForPitch, type RenderResult } from "./render";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// 相邻同音高对（四分 C4 [0,1) + [1,2)）——拖接主 fixture。
const adjacentPair: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 },
    { id: "b", pitch: 60, startBeats: 1, lengthBeats: 1 }
  ]
};
// 音高不同（C4 → D4）：非法目标（圆滑线边界，不造记谱层假延音）。
const pitchMismatch: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 },
    { id: "b", pitch: 62, startBeats: 1, lengthBeats: 1 }
  ]
};
// 中间隔休止（b 起在 1.5 拍）：非法目标。
const gapFixture: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [
    { id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 },
    { id: "b", pitch: 60, startBeats: 1.5, lengthBeats: 1 }
  ]
};
// 单音（移动回归 fixture）。
const singleNote: ScoreModel = {
  timeSignature: { numerator: 4, denominator: 4 },
  notes: [{ id: "a", pitch: 60, startBeats: 0, lengthBeats: 1 }]
};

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

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0, button = 0): boolean {
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button });
  act(() => {
    target.dispatchEvent(event);
  });
  return event.defaultPrevented;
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

function resultOf(model: ScoreModel): RenderResult {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  return renderScoreInto(scratch, model, { grid: "sixteenth" });
}

function anchorX(result: RenderResult, tick: number): number {
  const anchor = (result.gridAnchors.get(0) ?? []).find((item) => item.tick === tick);
  if (!anchor) throw new Error(`no grid anchor for tick ${tick}`);
  return anchor.x;
}

// 音尾热区内的一点（热区 = [max(xStart+24, xEnd-20), xEnd-2]；取右端内收 4px）。
function tailPoint(model: ScoreModel, startTick: number, endTick: number): { x: number; y: number; result: RenderResult } {
  const result = resultOf(model);
  const xStart = anchorX(result, startTick);
  const xEnd = anchorX(result, endTick);
  const zone = tieTailZoneForSegment(xStart, xEnd);
  if (!zone) throw new Error(`no tie tail zone for [${startTick},${endTick}) span (${xEnd - xStart}px)`);
  return { x: zone.end - 4, y: yForPitch(result, 0, 60), result };
}

function keydown(target: HTMLElement, key: string, modifiers: { ctrl?: boolean } = {}): void {
  act(() => {
    target.dispatchEvent(
      new KeyboardEvent("keydown", { bubbles: true, cancelable: true, key, ctrlKey: modifiers.ctrl ?? false })
    );
  });
}

afterEach(() => {
  while (mountedRoots.length > 0) {
    const root = mountedRoots.pop();
    if (root) {
      act(() => {
        root.unmount();
      });
    }
  }
  document.body.innerHTML = "";
});

describe("615 SCORE-TIE-GESTURE-1 音尾拖接延音手势", () => {
  it("tieTailZoneForSegment：窄时值段不设热区，宽时值段热区右贴音尾", () => {
    // 十六分段（24px）：字形右界 22px，热区 [24,22) 为空 → null。
    expect(tieTailZoneForSegment(0, 24)).toBeNull();
    // 四分段（140px）：热区 = [xEnd-20, xEnd-2]。
    const zone = tieTailZoneForSegment(0, 140);
    expect(zone).not.toBeNull();
    expect(zone ? zone.end : 0).toBe(138);
    expect(zone ? zone.end - zone.start : 0).toBeLessThanOrEqual(TIE_TAIL_ZONE_MAX_PX);
  });

  it("从音尾拖到下一个同音高音的符头 → 建立延音（合并成一个长音）", () => {
    const { container } = mount(adjacentPair);
    const overlay = overlayOf(container);
    const start = tailPoint(adjacentPair, 0, 4);
    const result = start.result;
    const headB = { x: anchorX(result, 4) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointermove", headB.x, headB.y);
    // 拖接中：悬停目标高亮（hover）与读数。
    const hoverEl = container.querySelector<HTMLElement>("[data-score-tie-hint='hover']");
    expect(hoverEl?.getAttribute("data-score-tie-hint-note")).toBe("b");
    expect(statusOf(container)).toContain("松开连接");
    fire(overlay, "pointerup", headB.x, headB.y);
    const merged = modelOf(container).notes;
    expect(merged.length).toBe(1);
    expect(merged[0].id).toBe("a");
    expect(merged[0].pitch).toBe(60);
    expect(merged[0].startBeats).toBe(0);
    expect(merged[0].lengthBeats).toBe(2);
    expect(statusOf(container)).toContain("延音建立 a + b");
  });

  it("Ctrl+Z 撤销拖接建立的延音 → 回到两个音", () => {
    const { container } = mount(adjacentPair);
    const overlay = overlayOf(container);
    const start = tailPoint(adjacentPair, 0, 4);
    const result = start.result;
    const headB = { x: anchorX(result, 4) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointermove", headB.x, headB.y);
    fire(overlay, "pointerup", headB.x, headB.y);
    expect(modelOf(container).notes.length).toBe(1);
    keydown(rootEl(container), "z", { ctrl: true });
    const restored = modelOf(container).notes;
    expect(restored.length).toBe(2);
    expect(restored.map((note) => `${note.id}:${note.startBeats}:${note.lengthBeats}`).sort()).toEqual(["a:0:1", "b:1:1"]);
    expect(statusOf(container)).toContain("已撤销");
  });

  it("非法目标（音高不同）：不建、状态行给原因、高亮下一个音", () => {
    const { container } = mount(pitchMismatch);
    const overlay = overlayOf(container);
    const start = tailPoint(pitchMismatch, 0, 4);
    const result = start.result;
    const headB = { x: anchorX(result, 4) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 62) };
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointermove", headB.x, headB.y);
    fire(overlay, "pointerup", headB.x, headB.y);
    const notes = modelOf(container).notes;
    expect(notes.length).toBe(2);
    expect(notes.map((note) => `${note.id}:${note.startBeats}:${note.pitch}`).sort()).toEqual(["a:0:60", "b:1:62"]);
    expect(statusOf(container)).toContain("音高不同");
    expect(statusOf(container)).toContain("圆滑线");
    const rejectEl = container.querySelector<HTMLElement>("[data-score-tie-hint='reject']");
    expect(rejectEl?.getAttribute("data-score-tie-hint-note")).toBe("b");
  });

  it("非法目标（中间隔休止）：不建、给原因、高亮下一个音", () => {
    const { container } = mount(gapFixture);
    const overlay = overlayOf(container);
    const start = tailPoint(gapFixture, 0, 4);
    const result = start.result;
    // 拖到 b 的符头（tick6）。
    const headB = { x: anchorX(result, 6) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointermove", headB.x, headB.y);
    fire(overlay, "pointerup", headB.x, headB.y);
    expect(modelOf(container).notes.length).toBe(2);
    expect(statusOf(container)).toContain("隔了休止");
    const rejectEl = container.querySelector<HTMLElement>("[data-score-tie-hint='reject']");
    expect(rejectEl?.getAttribute("data-score-tie-hint-note")).toBe("b");
  });

  it("非法落点（松手在空白/不是下一个音）：不建、提示拖到下一个音符头", () => {
    const { container } = mount(adjacentPair);
    const overlay = overlayOf(container);
    const start = tailPoint(adjacentPair, 0, 4);
    const result = start.result;
    // 松手在 b 之后的空白（tick10 附近，休止区）。
    const emptyPoint = { x: anchorX(result, 10), y: yForPitch(result, 0, 60) };
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointermove", emptyPoint.x, emptyPoint.y);
    fire(overlay, "pointerup", emptyPoint.x, emptyPoint.y);
    expect(modelOf(container).notes.length).toBe(2);
    expect(statusOf(container)).toContain("把音尾拖到紧接的下一个音");
    const rejectEl = container.querySelector<HTMLElement>("[data-score-tie-hint='reject']");
    expect(rejectEl?.getAttribute("data-score-tie-hint-note")).toBe("b");
  });

  it("热区近零位移=普通单击（只选中源音，不进延音/落位逻辑）", () => {
    const { container } = mount(adjacentPair);
    const overlay = overlayOf(container);
    const start = tailPoint(adjacentPair, 0, 4);
    fire(overlay, "pointerdown", start.x, start.y);
    fire(overlay, "pointerup", start.x + 1, start.y + 1);
    expect(modelOf(container).notes.length).toBe(2);
    expect(rootEl(container).getAttribute("data-score-selection")).toBe("a");
    expect(statusOf(container)).toContain("已选中 a");
  });

  it("抓符头仍是移动：符头按下拖到空格点 → 音符移动（热区不截胡）", () => {
    const { container } = mount(singleNote);
    const overlay = overlayOf(container);
    const result = resultOf(singleNote);
    const headA = { x: anchorX(result, 0) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    const target = { x: anchorX(result, 8), y: yForPitch(result, 0, 60) };
    fire(overlay, "pointerdown", headA.x, headA.y);
    fire(overlay, "pointermove", target.x, target.y);
    fire(overlay, "pointerup", target.x, target.y);
    const notes = modelOf(container).notes;
    expect(notes.length).toBe(1);
    expect(notes[0].startBeats).toBe(2);
    expect(notes[0].pitch).toBe(60);
    expect(statusOf(container)).toContain("移动 a");
  });

  it("可发现性：未选中时「延音接续」可点并提示先点选；悬停可延长的音给拖接提示", () => {
    const { container } = mount(adjacentPair);
    const button = container.querySelector<HTMLButtonElement>("[data-score-tie-establish]");
    if (!button) throw new Error("tie establish button missing");
    expect(button.disabled).toBe(false);
    expect(button.getAttribute("data-score-tie-ready")).toBe("false");
    expect(button.getAttribute("title")).toContain("从音尾拖到下一个音");
    act(() => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    });
    expect(statusOf(container)).toContain("先点选一个音符再建立延音");
    // 悬停 a 的符头（铅笔工具缺省）→ 拆分提示拼上延音拖接提示。
    const result = resultOf(adjacentPair);
    const headA = { x: anchorX(result, 0) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    fire(overlayOf(container), "pointermove", headA.x, headA.y);
    const hintText = container.querySelector<HTMLElement>("[data-score-hover-hint]")?.getAttribute("data-score-hover-hint") ?? "";
    expect(hintText).toContain("拖音尾到后一个音可延长");
    // 悬停音尾热区 → data-score-tie-tail 披露（光标样式锚点）。
    const tail = tailPoint(adjacentPair, 0, 4);
    fire(overlayOf(container), "pointermove", tail.x, tail.y);
    expect(rootEl(container).getAttribute("data-score-tie-tail")).toBe("a");
  });

  it("悬停不可延长的音（下一个音音高不同）不给「可延长」提示", () => {
    const { container } = mount(pitchMismatch);
    const result = resultOf(pitchMismatch);
    const headA = { x: anchorX(result, 0) + NOTEHEAD_CENTER_OFFSET_PX, y: yForPitch(result, 0, 60) };
    fire(overlayOf(container), "pointermove", headA.x, headA.y);
    const hintText = container.querySelector<HTMLElement>("[data-score-hover-hint]")?.getAttribute("data-score-hover-hint") ?? "";
    expect(hintText).not.toContain("拖音尾到后一个音可延长");
  });
});
