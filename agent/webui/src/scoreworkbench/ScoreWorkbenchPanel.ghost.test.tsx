// @vitest-environment jsdom
// 565 SCORE-GHOST-WYSIWYG-1 面板面（先红后绿）：
//  1. 落音后不移动鼠标 → 虚影按新布局重新出现（tick 与落点一致）；
//  2. 虚影锚在音符头中心：style.left = 锚点 x + render.NOTEHEAD_CENTER_OFFSET_PX；
//     虚影/光标线/随谱游标挂进 svg-host（与 SVG 同一原点；4px 内边距随 CSS 移除）；
//  3. 半拍起的长音虚影带延音链标记（data-score-preview-split=切分点 tick）；
//  4. 落点参考线（data-score-drop-line）+「第 N 小节第 X 拍」标签；
//  5. 音级阶梯从 render.ts 导出复用（pitchShiftedByStaffSteps；568 登记项）。
// jsdom 无布局：断结构/相等/数值公式，不断真栈像素距离（真栈由 lead 验收）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";
import { readFileSync } from "node:fs";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { computeDropLabelLayout, ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import { NOTEHEAD_CENTER_OFFSET_PX, pitchShiftedByStaffSteps, renderScoreInto, yForPitch } from "./render";
import type { ScoreModel } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mount(model: ScoreModel, grid?: "eighth" | "sixteenth"): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: model, ...(grid ? { grid } : {}) }));
  });
  return { root, container };
}

function fire(target: HTMLElement, type: string, clientX = 0, clientY = 0): void {
  act(() => {
    target.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, clientX, clientY, button: 0 }));
  });
}

function overlayOf(container: HTMLElement): HTMLElement {
  const overlay = container.querySelector<HTMLElement>("[data-score-overlay]");
  if (!overlay) throw new Error("overlay missing");
  return overlay;
}

// 锚点反算（同面板确定性布局：width 720 回退、无 minTotalTicks）。
function anchorFor(model: ScoreModel, tick: number, pitch: number, grid?: "eighth" | "sixteenth"): { x: number; y: number; stepY: number } {
  const scratch = document.createElement("div");
  document.body.appendChild(scratch);
  const result = renderScoreInto(scratch, model, { width: 720, ...(grid ? { grid } : {}) });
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

describe("565 音级阶梯导出（568 登记项）", () => {
  it("render.ts 导出 pitchShiftedByStaffSteps（自然音级阶梯，y 向下=音更低）；NOTEHEAD_CENTER_OFFSET_PX 在场", () => {
    expect(pitchShiftedByStaffSteps(74, 0)).toBe(74);
    expect(pitchShiftedByStaffSteps(74, 2)).toBe(71); // D5 下 2 谱面音级 = B4
    expect(pitchShiftedByStaffSteps(71, -3)).toBe(76); // B4 上 3 级 = E5（568 竖直拖回归）
    expect(NOTEHEAD_CENTER_OFFSET_PX).toBeGreaterThan(0);
  });
});

describe("565 虚影与落点（铅笔工具）", () => {
  it("落音后不移动鼠标：虚影按新布局重新出现（tick 与落点一致；中心=锚点+半符头）", async () => {
    const { container } = mount(emptyModel);
    const point = anchorFor(emptyModel, 2, 74);
    fire(overlayOf(container), "pointermove", point.x, point.y);
    const before = container.querySelector("[data-score-preview]");
    expect(before).not.toBeNull();
    expect(before!.getAttribute("data-score-preview-tick")).toBe("2");
    // 点击落音（铅笔=点击即写入）；之后不移动鼠标
    fire(overlayOf(container), "pointerdown", point.x, point.y);
    await flush();
    const after = container.querySelector("[data-score-preview]");
    expect(after).not.toBeNull(); // 布局变化后虚影重算重现（不等鼠标再动）
    expect(after!.getAttribute("data-score-preview-tick")).toBe("2"); // 固定间距：同 tick 同位
    expect((after as HTMLElement).style.left).toBe(`${point.x + NOTEHEAD_CENTER_OFFSET_PX}px`); // 中心=锚点+半符头
  });

  it("虚影与 SVG 同一原点（与 svg-host 同层；svg-host 不再有 4px 内边距的专用定位类）", async () => {
    const { container } = mount(emptyModel);
    const point = anchorFor(emptyModel, 2, 74);
    fire(overlayOf(container), "pointermove", point.x, point.y);
    const preview = container.querySelector("[data-score-preview]");
    expect(preview).not.toBeNull();
    const host = container.querySelector("[data-score-svg]");
    expect(host).not.toBeNull();
    // 同层同原点：虚影与 svg-host 都是 stage 的直接子元素（568 前的差异来自
    // svg-host 的 padding: 4px 0——565 已从 scoreworkbench.css 移除该 padding，
    // stage 原点=SVG 原点；真栈像素距离由 lead 验收与 e2e L 段钉死）。
    expect(preview!.parentElement).toBe(host!.parentElement);
    expect(host!.parentElement!.classList.contains("score-stage")).toBe(true);
    // CSS 事实钉死：scoreworkbench.css 的 .score-svg-host 规则不含 padding。
    const cssText = readFileSync("src/scoreworkbench/scoreworkbench.css", "utf8");
    expect(cssText).not.toMatch(/\.score-svg-host\s*\{[^}]*padding/);
  });

  it("八分网格 + 四分时值：半拍处悬停 → 虚影落在拍线（561 吸附使延音链起点从虚影不可达；无 split 标记）", async () => {
    // 口径说明：561 起四分只吸附拍线——虚影永远不会停在半拍，所以「半拍起写成
    // 延音链」的形状从虚影路径不可达（延音链只来自光标逐音输入，记谱规则不变）。
    // split 渲染分支保留（566 全时值面板的近似机制），当前时值面不触发。
    const { container } = mount(emptyModel, "eighth");
    const durButton = container.querySelector<HTMLElement>('[data-score-dur="4"]');
    fire(durButton!, "click");
    const point = anchorFor(emptyModel, 2, 74, "eighth"); // 悬停半拍位置点
    fire(overlayOf(container), "pointermove", point.x, point.y);
    const preview = container.querySelector("[data-score-preview]");
    expect(preview).not.toBeNull();
    // 吸附到拍线（tick 0 或 4，逐像素等距时取右）——与点击落音同一份吸附
    const tick = Number(preview!.getAttribute("data-score-preview-tick"));
    expect([0, 4]).toContain(tick);
    expect(preview!.getAttribute("data-score-preview-split")).toBeNull();
    expect(preview!.querySelectorAll(".score-preview-head")).toHaveLength(1);
  });

  it("落点参考线 + 「第 N 小节第 X 拍」标签在场", async () => {
    const { container } = mount(emptyModel);
    const point = anchorFor(emptyModel, 2, 74);
    fire(overlayOf(container), "pointermove", point.x, point.y);
    expect(container.querySelector("[data-score-drop-line]")).not.toBeNull();
    const label = container.querySelector("[data-score-drop-label]");
    expect(label).not.toBeNull();
    expect(label!.textContent).toContain("第 1 小节");
    expect(label!.textContent).toContain("第 1 拍");
  });
});

describe("577 SCORE-DROP-LABEL-OVERFLOW-1：参考线标签不伸出容器（靠右翻左 / 靠顶不裁）", () => {
  it("悬停在每小节最后一格：标签翻转到参考线左侧且右缘不越容器右缘", () => {
    const { container } = mount(emptyModel, "eighth");
    const last = anchorFor(emptyModel, 14, 74, "eighth");
    fire(overlayOf(container), "pointermove", last.x, last.y);
    const label = container.querySelector<HTMLElement>("[data-score-drop-label]");
    expect(label).not.toBeNull();
    // 577：靠右放不下时翻到竖线左侧（left 必须明显小于锚点 x，且标注 align="left"）
    const leftPx = parseFloat(label!.style.left);
    expect(label!.getAttribute("data-score-drop-align")).toBe("left");
    expect(leftPx).toBeGreaterThanOrEqual(0);
    expect(leftPx).toBeLessThan(last.x);
    // 估算最宽约 96px，右缘也不得超过 720
    expect(leftPx + 80).toBeLessThanOrEqual(720);
  });

  it("悬停在第一行第一格：标签顶缘 >= 0（不被容器顶部裁切）且左缘 >= 0", () => {
    const { container } = mount(emptyModel, "eighth");
    const first = anchorFor(emptyModel, 0, 74, "eighth");
    fire(overlayOf(container), "pointermove", first.x, first.y);
    const label = container.querySelector<HTMLElement>("[data-score-drop-label]");
    expect(label).not.toBeNull();
    const leftPx = parseFloat(label!.style.left);
    const topPx = parseFloat(label!.style.top);
    expect(leftPx).toBeGreaterThanOrEqual(0);
    expect(topPx).toBeGreaterThanOrEqual(2);
    // CSS 不再对 .score-drop-label 使用无保护的 translate(-50%, -100%)
    const cssText = readFileSync("src/scoreworkbench/scoreworkbench.css", "utf8");
    const rule = cssText.match(/\.score-drop-label\s*\{[^}]*\}/)?.[0] ?? "";
    expect(rule).not.toContain("translate(-50%, -100%)");
  });

  it("computeDropLabelLayout：靠右翻左、靠左翻右、靠顶/靠底夹在容器内，均不越界", () => {
    const right = computeDropLabelLayout({
      anchorX: 640, lineTop: 124, lineHeight: 90, labelWidth: 90, labelHeight: 14,
      containerWidth: 660, containerHeight: 248
    });
    expect(right.align).toBe("left");
    expect(right.left + 90).toBeLessThanOrEqual(656);
    expect(right.top).toBeGreaterThanOrEqual(2);

    const left = computeDropLabelLayout({
      anchorX: 20, lineTop: 4, lineHeight: 90, labelWidth: 90, labelHeight: 14,
      containerWidth: 660, containerHeight: 248
    });
    expect(left.align).toBe("right");
    expect(left.left).toBeGreaterThanOrEqual(4);
    expect(left.top).toBeGreaterThanOrEqual(2);

    const bottom = computeDropLabelLayout({
      anchorX: 300, lineTop: 244, lineHeight: 90, labelWidth: 90, labelHeight: 14,
      containerWidth: 660, containerHeight: 248
    });
    expect(bottom.top + 14).toBeLessThanOrEqual(246);
  });
});
