// @vitest-environment jsdom
// 581 SCORE-FOCUS-MODE-1：聚焦浮层里的谱面宽度上限（放宽 578 的 1200）。
//
// 断言：
//   1) 纯函数默认仍 1200（578 不回退）；显式上限 1800 时按容器宽封顶 1800；
//   2) 面板传 maxRenderWidth=SCORE_FOCUS_MAX_RENDER_WIDTH → 同一容器宽（1900）下
//      SVG 宽度 1800（> 1200），且 .score-stage 的 --score-stage-max-width 同步
//      放宽（CSS 上限与渲染宽度同源，浏览器里容器才真能长到 1800）；
//   3) 上限动态切换（流内 1200 ↔ 浮层 1800）走同一实例、同一 DOM 节点（不重挂），
//      同一容器宽下 data-score-tick-rows 随上限改变（579 每行小节数自适应照常）。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));

import {
  SCORE_FOCUS_MAX_RENDER_WIDTH,
  SCORE_MAX_RENDER_WIDTH,
  ScoreWorkbenchPanel,
  computeScoreRenderWidth
} from "./ScoreWorkbenchPanel";
import type { ScoreModel } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };
const mountedRoots: Root[] = [];

function mountSteady(stageOffsetWidth: number, maxRenderWidth?: number) {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  const render = (props: { maxRenderWidth?: number; grid: "eighth" | "sixteenth" }) => {
    act(() => {
      root.render(createElement(ScoreWorkbenchPanel, { initialModel: emptyModel, ...props }));
    });
  };
  render({ maxRenderWidth, grid: "sixteenth" });
  const stage = container.querySelector<HTMLElement>(".score-stage");
  if (!stage) throw new Error("stage missing");
  Object.defineProperty(stage, "offsetWidth", { configurable: true, get: () => stageOffsetWidth });
  Object.defineProperty(stage, "clientWidth", { configurable: true, get: () => Math.max(0, stageOffsetWidth - 2) });
  // 注入读数后换 grid 触发渲染 effect（gridMode 是 effect 依赖）；此后可换 maxRenderWidth。
  render({ maxRenderWidth, grid: "eighth" });
  const svgWidth = () => Number(container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
  const rows = () => container.querySelector<HTMLElement>("[data-score-svg]")?.getAttribute("data-score-tick-rows") ?? "";
  return { container, render, stage, svgWidth, rows };
}

afterEach(async () => {
  await act(async () => {
    for (const root of mountedRoots.splice(0)) root.unmount();
    await Promise.resolve();
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  document.body.textContent = "";
});

describe("581 聚焦浮层的谱面宽度上限", () => {
  it("纯函数：默认上限仍是 578 的 1200；显式 1800 只在容器够宽时生效", () => {
    expect(SCORE_FOCUS_MAX_RENDER_WIDTH).toBeGreaterThan(SCORE_MAX_RENDER_WIDTH);
    expect(SCORE_MAX_RENDER_WIDTH).toBe(1200);
    expect(computeScoreRenderWidth(1900, 8, "eighth", 4)).toBe(1200);
    expect(computeScoreRenderWidth(1900, 8, "eighth", 4, SCORE_FOCUS_MAX_RENDER_WIDTH)).toBe(1800);
    // 容器窄于上限 → 跟随容器宽（流内 1200 语义不变）。
    expect(computeScoreRenderWidth(980, 8, "eighth", 4, SCORE_FOCUS_MAX_RENDER_WIDTH)).toBe(980);
    // 非法上限回退缺省，不产生 NaN 宽度。
    expect(computeScoreRenderWidth(1900, 8, "eighth", 4, Number.NaN)).toBe(1200);
  });

  it("同容器宽（1900）：流内封顶 1200，浮层封顶 1800；--score-stage-max-width 与渲染宽度同源", () => {
    const h = mountSteady(1900);
    expect(h.svgWidth()).toBe(SCORE_MAX_RENDER_WIDTH);
    expect(h.stage.style.getPropertyValue("--score-stage-max-width")).toBe(`${SCORE_MAX_RENDER_WIDTH}px`);
    expect(h.container.querySelector("[data-score-root]")?.getAttribute("data-score-max-render-width")).toBe("1200");

    h.render({ maxRenderWidth: SCORE_FOCUS_MAX_RENDER_WIDTH, grid: "eighth" });
    expect(h.svgWidth()).toBe(SCORE_FOCUS_MAX_RENDER_WIDTH);
    expect(h.svgWidth()).toBeGreaterThan(SCORE_MAX_RENDER_WIDTH);
    expect(h.stage.style.getPropertyValue("--score-stage-max-width")).toBe(`${SCORE_FOCUS_MAX_RENDER_WIDTH}px`);
    expect(h.container.querySelector("[data-score-root]")?.getAttribute("data-score-max-render-width")).toBe("1800");

    // 回到流内 → 578 上限原样恢复。
    h.render({ grid: "eighth" });
    expect(h.svgWidth()).toBe(SCORE_MAX_RENDER_WIDTH);
  });

  it("上限切换不重挂实例：同一 [data-score-root] 节点；宽上限下 tick-rows 随每行小节数变化", () => {
    const h = mountSteady(1900);
    const rootBefore = h.container.querySelector("[data-score-root]");
    const rows1200 = h.rows();
    expect(rows1200).not.toBe("");
    h.render({ maxRenderWidth: SCORE_FOCUS_MAX_RENDER_WIDTH, grid: "eighth" });
    expect(h.container.querySelector("[data-score-root]")).toBe(rootBefore);
    expect(h.rows()).not.toBe(rows1200);
  });
});
