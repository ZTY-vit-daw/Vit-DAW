// @vitest-environment jsdom
// 565 返修三（先红后绿）：渲染宽度不得随容器竖滚动条变化。
// 真栈（lead 实测）：.score-stage（overflow:auto）偶发竖滚动条把 host 挤窄 15px
// → SVG 宽度 644↔659 抖动 → 位置点整体移动（虚影与落点差 12.85px）。
// 本测试模拟同一容器两种布局读数：
//   无滚动条：stage offsetWidth=660（border-box，不随滚动条变）、host clientWidth=658；
//   有 15px 竖滚动条：stage offsetWidth=660、host clientWidth=643（=658−15）。
// 断言：两份渲染的 SVG 宽度属性一致。jsdom 无布局：clientWidth/offsetWidth 用
// 实例 getter 覆写注入（模拟布局读数），渲染宽度语义=面板从「不受滚动条影响的
// 来源」量宽；两情形一致即绿。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { readFileSync } from "node:fs";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../lib/api", () => ({
  invokeAgent: async () => ({ status: "error", error: "not under test" }),
  fetchUIState: async () => ({ status: "ok", ui_context: {} })
}));
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import type { ScoreModel } from "./model";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const emptyModel: ScoreModel = { timeSignature: { numerator: 4, denominator: 4 }, notes: [] };

const mountedRoots: Root[] = [];

function mountAndMeasure(hostClientWidth: number, stageOffsetWidth: number): string {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  mountedRoots.push(root);
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: emptyModel, grid: "sixteenth" }));
  });
  // 挂载渲染（jsdom clientWidth=0 → 720 回退）后注入布局读数，再换 grid 触发
  // 重渲染 effect（gridMode 是渲染 effect 依赖，prop 直通）→ 按注入读数量宽。
  const host = container.querySelector<HTMLElement>("[data-score-svg]");
  const stage = container.querySelector<HTMLElement>(".score-stage");
  if (!host || !stage) throw new Error("stage/host missing");
  Object.defineProperty(host, "clientWidth", { configurable: true, get: () => hostClientWidth });
  Object.defineProperty(stage, "offsetWidth", { configurable: true, get: () => stageOffsetWidth });
  act(() => {
    root.render(createElement(ScoreWorkbenchPanel, { initialModel: emptyModel, grid: "eighth" }));
  });
  const svg = container.querySelector<SVGSVGElement>("[data-score-svg] svg");
  if (!svg) throw new Error("svg missing");
  const width = svg.getAttribute("width");
  if (!width) throw new Error("svg width attr missing");
  return width;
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

describe("565 返修三：渲染宽度不受竖滚动条影响", () => {
  it("同一容器有/无 15px 竖滚动条两种读数下，渲染宽度一致", async () => {
    const widthNoScrollbar = mountAndMeasure(658, 660);
    const widthWithScrollbar = mountAndMeasure(643, 660);
    await flush();
    expect(widthWithScrollbar).toBe(widthNoScrollbar);
  });

  it("注入读数生效（回归护栏：两种情形确实量到不同 clientWidth）", async () => {
    // 护栏例：若注入失效（getter 未被渲染路径读取），本例仍能抓到「两情形宽度
    // 相等但都是回退 720」的假绿——回退宽度不是注入读数的结果。
    const widthNoScrollbar = mountAndMeasure(658, 660);
    expect(Number(widthNoScrollbar)).not.toBe(720);
  });
});

describe("578 SCORE-ADAPTIVE-WIDTH-1：自适应宽度 / 1200 上限居中 / 500 窄窗横向滚动 / ResizeObserver 重排", () => {
  function mountWithDynamicWidth(
    initialOffsetWidth: number,
    grid: "eighth" | "sixteenth" = "eighth",
    model: ScoreModel = emptyModel
  ) {
    let currentOffsetWidth = initialOffsetWidth;
    let resizeCallback: ResizeObserverCallback | null = null;
    const origRO = globalThis.ResizeObserver;
    class MockRO {
      constructor(cb: ResizeObserverCallback) {
        resizeCallback = cb;
      }
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    vi.stubGlobal("ResizeObserver", MockRO);

    const container = document.createElement("div");
    document.body.appendChild(container);
    const root = createRoot(container);
    mountedRoots.push(root);

    act(() => {
      root.render(createElement(ScoreWorkbenchPanel, { initialModel: model, grid }));
    });
    const stage = container.querySelector<HTMLElement>(".score-stage")!;
    Object.defineProperty(stage, "offsetWidth", { configurable: true, get: () => currentOffsetWidth });
    Object.defineProperty(stage, "clientWidth", { configurable: true, get: () => Math.max(0, currentOffsetWidth - 2) });

    const triggerResize = (nextOffsetWidth: number) => {
      currentOffsetWidth = nextOffsetWidth;
      act(() => {
        resizeCallback?.([], {} as ResizeObserver);
      });
    };
    triggerResize(initialOffsetWidth);

    const cleanup = () => {
      vi.stubGlobal("ResizeObserver", origRO);
    };
    return { container, root, stage, triggerResize, cleanup };
  }

  it("容器 1000px → 谱面宽约等于容器宽（998，不再卡 680）；容器 1600px → 封顶 1200 且 CSS 居中", () => {
    const h = mountWithDynamicWidth(1000, "eighth");
    try {
      const svg1000 = Number(h.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svg1000).toBe(998);

      h.triggerResize(1600);
      const svg1600 = Number(h.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svg1600).toBe(1200);

      // CSS 声明 1200px 常量上限与居中
      const css = readFileSync("src/scoreworkbench/scoreworkbench.css", "utf8");
      expect(css).toContain("--score-stage-max-width: 1200px");
      expect(css).toMatch(/\.score-stage[\s\S]*max-width:\s*var\(--score-stage-max-width/);
      expect(css).toMatch(/\.score-stage[\s\S]*margin-inline:\s*auto/);
    } finally {
      h.cleanup();
    }
  });

  it("容器窄于单小节最小可读宽度 → 按单小节最小可读宽渲染（svgWidth > clientWidth，触发横向滚动不硬挤）", () => {
    // 579 统一宽度策略：只有连一小节都放不下时才出横向滚动条
    // （4/4 八分单小节最小宽 383px → 340px 容器滚动；4/4 十六分 491px → 420px 容器滚动）。
    const h8 = mountWithDynamicWidth(340, "eighth");
    let svgW8 = 0;
    try {
      svgW8 = Number(h8.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgW8).toBeGreaterThan(338);
    } finally {
      h8.cleanup();
    }

    const h16 = mountWithDynamicWidth(420, "sixteenth");
    try {
      const svgW16 = Number(h16.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgW16).toBeGreaterThan(418);
      // 十六分网格单小节最小宽 > 八分网格单小节最小宽
      expect(svgW16).toBeGreaterThan(svgW8);
    } finally {
      h16.cleanup();
    }
  });

  it("改容器宽度后 data-score-tick-rows 随之变化；同一宽度下内容变化位置点不变", () => {
    const h = mountWithDynamicWidth(1000, "eighth");
    try {
      const host = h.container.querySelector<HTMLElement>("[data-score-svg]")!;
      const rows1000Empty = host.getAttribute("data-score-tick-rows") ?? "";
      expect(rows1000Empty).not.toBe("");

      // 同一宽度下写一个音 → 位置点逐 tick 不变
      const stepBtn = h.container.querySelector<HTMLElement>("[data-score-step]")!;
      act(() => {
        stepBtn.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
      });
      const rows1000WithNote = host.getAttribute("data-score-tick-rows") ?? "";
      expect(rows1000WithNote).toBe(rows1000Empty);

      // 容器改宽（1000 → 800）→ 位置点随之实时变化
      h.triggerResize(800);
      const rows800 = host.getAttribute("data-score-tick-rows") ?? "";
      expect(rows800).not.toBe(rows1000Empty);
    } finally {
      h.cleanup();
    }
  });

  it("对话流 CSS：实践步 fallback 突破 680 上限，文字块保持 680px 阅读宽度", () => {
    const convCss = readFileSync("src/lesson/conversation/conversation.css", "utf8");
    const lessonCss = readFileSync("src/lesson/lesson.css", "utf8");
    expect(convCss).toMatch(/\.lesson-conv--fallback\s+\.lesson-conv-stream[\s\S]*max-width:\s*(none|100%)/);
    expect(lessonCss).toMatch(/\.lesson-panel--embedded\s+\.lesson-exercise[\s\S]*max-width:\s*min\(680px,\s*100%\)/);
  });

  it("579 统一宽度策略：2/4 八小节与 4/4 八小节在 928px 均不出横向滚动（svgWidth <= 926），仅连一小节放不下时才滚动", () => {
    const m24Eight: ScoreModel = {
      timeSignature: { numerator: 2, denominator: 4 },
      notes: [{ id: "k8", pitch: 72, startBeats: 14, lengthBeats: 1 }] // 8 小节 2/4
    };
    const h24 = mountWithDynamicWidth(928, "sixteenth", m24Eight);
    try {
      const svgW = Number(h24.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgW).toBeLessThanOrEqual(926);
      // 只有连 1 小节 2/4 都放不下（如 260px）才出横向滚动
      h24.triggerResize(260);
      const svgNarrow = Number(h24.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgNarrow).toBeGreaterThan(258);
    } finally {
      h24.cleanup();
    }

    const m44Eight: ScoreModel = {
      timeSignature: { numerator: 4, denominator: 4 },
      notes: [{ id: "k8", pitch: 72, startBeats: 28, lengthBeats: 1 }] // 8 小节 4/4
    };
    const h44 = mountWithDynamicWidth(928, "sixteenth", m44Eight);
    try {
      const svgW = Number(h44.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgW).toBeLessThanOrEqual(926);
      // 4/4 十六分连 1 小节都放不下（如 420px）→ 出横向滚动
      h44.triggerResize(420);
      const svgNarrow = Number(h44.container.querySelector("[data-score-svg] svg")?.getAttribute("width"));
      expect(svgNarrow).toBeGreaterThan(418);
    } finally {
      h44.cleanup();
    }
  });
});
