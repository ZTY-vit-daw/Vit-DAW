// @vitest-environment jsdom
// 534-D6A：时间轴导航组件单测（圆点状态 4 例在 timeline.test 已覆盖投影；这里
// 覆盖 DOM 契约——aria-label 承载语义、按钮无可见文字、点击回调分派）。
// 534-D6B1-RAIL-2 增量：细刻度 class 按 kind/current/reviewing、摘要卡 tooltip
// 结构（标题/正文/当前/回看标）、窄屏回退 class 与 data 属性。

import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { LessonDotRail, RAIL_NARROW_QUERY } from "./LessonDotRail";
import type { TimelineDot } from "./timeline";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

let container: HTMLDivElement | null = null;
let root: Root | null = null;
const originalMatchMedia = window.matchMedia;

function dot(overrides: Partial<TimelineDot> & Pick<TimelineDot, "key" | "itemKey" | "kind" | "label">): TimelineDot {
  return {
    size: "small",
    shape: "filled",
    stepID: "",
    current: false,
    reviewing: false,
    summaryTitle: "",
    summaryText: "",
    ...overrides
  };
}

async function render(
  dots: TimelineDot[],
  onSelect: (dot: TimelineDot) => void,
  extra: { onRedo?: (dot: TimelineDot) => void; redoableStepIDs?: readonly string[] } = {}
): Promise<HTMLDivElement> {
  container = document.createElement("div");
  document.body.appendChild(container);
  root = createRoot(container);
  await act(async () => {
    root?.render(<LessonDotRail dots={dots} onSelect={onSelect} onRedo={extra.onRedo} redoableStepIDs={extra.redoableStepIDs} />);
  });
  return container;
}

/** 窄屏判定桩：matchMedia 命中 = 窗口 <900px。 */
function stubMatchMedia(matches: boolean): void {
  (window as unknown as { matchMedia: (query: string) => MediaQueryList }).matchMedia = ((query: string) => ({
    matches,
    media: query,
    onchange: null,
    addEventListener: () => {},
    removeEventListener: () => {},
    addListener: () => {},
    removeListener: () => {},
    dispatchEvent: () => false
  })) as unknown as (query: string) => MediaQueryList;
}

beforeEach(() => {
  container = null;
  root = null;
});

afterEach(() => {
  act(() => {
    root?.unmount();
  });
  root = null;
  container?.remove();
  container = null;
  if (originalMatchMedia) {
    (window as unknown as { matchMedia: typeof window.matchMedia }).matchMedia = originalMatchMedia;
  } else {
    delete (window as unknown as { matchMedia?: unknown }).matchMedia;
  }
});

describe("LessonDotRail：时间轴导航（寻常态零可见文字）", () => {
  it("每个刻度是 button，语义只在 aria-label；按钮内无可见文字", async () => {
    const dom = await render(
      [
        dot({ key: "d1", itemKey: "m1", kind: "message", label: "对话：学生：追问", summaryTitle: "你", summaryText: "追问" }),
        dot({
          key: "d2",
          itemKey: "n1",
          kind: "node",
          size: "large",
          stepID: "s1",
          label: "知识点 1：同音反复",
          summaryTitle: "同音反复",
          summaryText: "同一个音连续出现。"
        })
      ],
      () => {}
    );
    const buttons = dom.querySelectorAll("[data-lesson-conv-dot]");
    expect(buttons).toHaveLength(2);
    buttons.forEach((button) => {
      expect(button.tagName).toBe("BUTTON");
      expect((button.textContent ?? "").trim()).toBe("");
      expect(button.getAttribute("aria-label") ?? "").not.toBe("");
    });
  });

  it("当前进度点：current=true + aria-current=step（绿色语义）", async () => {
    const dom = await render(
      [
        dot({
          key: "d1",
          itemKey: "n1",
          kind: "node",
          size: "large",
          stepID: "s2",
          current: true,
          label: "知识点 2：级进",
          summaryTitle: "级进"
        })
      ],
      () => {}
    );
    const button = dom.querySelector("[data-lesson-conv-dot]");
    expect(button?.getAttribute("data-lesson-conv-dot-current")).toBe("true");
    expect(button?.getAttribute("aria-current")).toBe("step");
    expect(button?.getAttribute("aria-label")).toBe("知识点 2：级进");
  });

  it("测验=空心、回看=reviewing：属性可判定，且 current 不被回看抢走", async () => {
    const dom = await render(
      [
        dot({ key: "d1", itemKey: "q1", kind: "question", size: "large", shape: "hollow", reviewing: true, label: "测验：同音反复", summaryTitle: "测验：同音反复" }),
        dot({ key: "d2", itemKey: "n2", kind: "node", size: "large", stepID: "s2", current: true, label: "知识点 2：级进", summaryTitle: "级进" })
      ],
      () => {}
    );
    const question = dom.querySelector('[data-lesson-conv-dot-kind="question"]');
    const current = dom.querySelector('[data-lesson-conv-dot-current="true"]');
    expect(question?.getAttribute("data-lesson-conv-dot-shape")).toBe("hollow");
    expect(question?.getAttribute("data-lesson-conv-dot-reviewing")).toBe("true");
    expect(current?.getAttribute("data-lesson-conv-dot-kind")).toBe("node");
    expect(current?.getAttribute("data-lesson-conv-dot-reviewing")).toBe("false");
  });

  it("点击刻度交给容器分派（本件零状态，不做滚动/推进）", async () => {
    const onSelect = vi.fn();
    const dotSpec = dot({ key: "d1", itemKey: "n1", kind: "node", size: "large", stepID: "s1", label: "知识点 1：同音反复", summaryTitle: "同音反复" });
    const dom = await render([dotSpec], onSelect);
    await act(async () => {
      dom.querySelector<HTMLButtonElement>("[data-lesson-conv-dot]")?.click();
    });
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(onSelect.mock.calls[0]?.[0]).toMatchObject({ itemKey: "n1", stepID: "s1" });
  });
});

describe("RAIL-2 细刻度 class 与摘要卡", () => {
  it("刻度 class 按 kind/size/shape/current/reviewing 分组（细刻度替代圆点）", async () => {
    const dom = await render(
      [
        dot({ key: "d1", itemKey: "m1", kind: "message", label: "对话：Vit", summaryTitle: "Vit" }),
        dot({ key: "d2", itemKey: "n1", kind: "node", size: "large", stepID: "s1", label: "知识点 1：同音反复", summaryTitle: "同音反复" }),
        dot({ key: "d3", itemKey: "q1", kind: "question", size: "large", shape: "hollow", label: "测验：同音反复", summaryTitle: "测验：同音反复" }),
        dot({ key: "d4", itemKey: "n2", kind: "node", size: "large", stepID: "s2", current: true, label: "知识点 2：级进", summaryTitle: "级进" }),
        dot({ key: "d5", itemKey: "n3", kind: "node", size: "large", stepID: "s3", reviewing: true, label: "知识点 3：跳进", summaryTitle: "跳进" })
      ],
      () => {}
    );
    const buttons = Array.from(dom.querySelectorAll<HTMLButtonElement>("[data-lesson-conv-dot]"));
    expect(buttons[0]?.classList.contains("lesson-conv-dot--small")).toBe(true);
    expect(buttons[0]?.classList.contains("lesson-conv-dot--filled")).toBe(true);
    expect(buttons[1]?.classList.contains("lesson-conv-dot--large")).toBe(true);
    expect(buttons[2]?.classList.contains("lesson-conv-dot--hollow")).toBe(true);
    expect(buttons[3]?.classList.contains("lesson-conv-dot--current")).toBe(true);
    expect(buttons[4]?.classList.contains("lesson-conv-dot--reviewing")).toBe(true);
    expect(buttons[3]?.classList.contains("lesson-conv-dot--reviewing")).toBe(false);
  });

  it("摘要卡 = 可聚焦 group（点击/Enter=回看），含标题与正文；无正文时只显示标题；当前/回看带小标", async () => {
    const dom = await render(
      [
        dot({
          key: "d1",
          itemKey: "n1",
          kind: "node",
          size: "large",
          stepID: "s1",
          current: true,
          label: "知识点 1：同音反复",
          summaryTitle: "同音反复",
          summaryText: "同一个音连续出现，音高保持不变。"
        }),
        dot({ key: "d2", itemKey: "q1", kind: "question", size: "large", shape: "hollow", reviewing: true, label: "测验：级进", summaryTitle: "测验：级进" })
      ],
      () => {}
    );
    const cards = Array.from(dom.querySelectorAll("[data-lesson-conv-dot-card]"));
    expect(cards).toHaveLength(2);
    cards.forEach((card) => {
      expect(card.getAttribute("role")).toBe("group");
      expect(card.getAttribute("tabindex")).toBe("0");
    });
    expect(cards[0]?.getAttribute("data-lesson-conv-dot-card-title")).toBe("同音反复");
    expect(cards[0]?.getAttribute("data-lesson-conv-dot-card-text")).toBe("同一个音连续出现，音高保持不变。");
    expect(cards[0]?.textContent ?? "").toContain("同音反复");
    expect(cards[0]?.textContent ?? "").toContain("同一个音连续出现");
    expect(cards[0]?.querySelector('[data-lesson-conv-dot-card-badge="current"]')?.textContent).toBe("当前");
    // 无正文：不渲染正文节点，只显示标题。
    expect(cards[1]?.querySelector("[data-lesson-conv-dot-card-text-text]")).toBeNull();
    expect(cards[1]?.getAttribute("data-lesson-conv-dot-card-text")).toBe("");
    expect(cards[1]?.querySelector('[data-lesson-conv-dot-card-badge="reviewing"]')?.textContent).toBe("回看");
    // 卡片与刻度是兄弟节点：刻度按钮内不出现卡片文字（既不改变按钮语义也不引起布局位移）。
    const firstButton = dom.querySelector("[data-lesson-conv-dot]");
    expect((firstButton?.textContent ?? "").trim()).toBe("");
  });
});

// FIX-LESSON-REVIEW-ENTRY-1（2026-12-06 用户裁定 B）：摘要卡可交互——
// 点击刻度/卡片=回看（onSelect）；「重做这个环节」是显式按钮（stopPropagation，
// 二次确认后 onRedo）；移入卡片不消失、键盘 focus 打开、Esc 关闭。
describe("FIX-LESSON-REVIEW-ENTRY-1 摘要卡交互", () => {
  function eventOf(type: string, related?: EventTarget | null): MouseEvent {
    return new MouseEvent(type, { bubbles: true, cancelable: true, relatedTarget: related ?? null });
  }
  const redoDot = () =>
    dot({
      key: "d1",
      itemKey: "n1",
      kind: "node",
      size: "large",
      stepID: "s1",
      label: "知识点 1：同音反复",
      summaryTitle: "同音反复",
      summaryText: "同一个音连续出现。"
    });

  it("鼠标移入刻度打开卡片；移入卡片不消失；离开立即关闭（无定时器重渲染）", async () => {
    const dom = await render([redoDot()], () => {}, { onRedo: () => {}, redoableStepIDs: ["s1"] });
    const wrap = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-wrap]")!;
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    const dotButton = dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!;
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    // 动作按钮常挂载（不随开合卸载）——这是真栈 click 不再被 detachment 吞的保证。
    expect(card.querySelector("[data-lesson-conv-dot-redo]")).not.toBeNull();
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("true");
    // 移入卡片：离开刻度、进入卡片（同一 wrap 子树）——不关闭。
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseout", card));
      card.dispatchEvent(eventOf("mouseover"));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("true");
    // 离开 wrap → 立即关闭；按钮仍在 DOM（只是 CSS 隐去，不重渲染卸载）。
    await act(async () => {
      wrap.dispatchEvent(eventOf("mouseout", document.body));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    expect(card.querySelector("[data-lesson-conv-dot-redo]")).not.toBeNull();
  });

  it("卡片定位钳制在视口内（真栈 CDP y=-310 回归）：贴刻度且不越出上缘", async () => {
    const dom = await render([redoDot()], () => {}, { onRedo: () => {}, redoableStepIDs: ["s1"] });
    const wrap = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-wrap]")!;
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    const dotButton = dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!;
    Object.defineProperty(wrap, "getBoundingClientRect", {
      configurable: true,
      value: () => ({ x: 900, y: -300, top: -300, left: 900, right: 926, bottom: -286, width: 26, height: 14, toJSON: () => ({}) })
    });
    Object.defineProperty(card, "offsetHeight", { configurable: true, value: 126 });
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    // 视口上缘 8px：相对 wrap 的 top = 8 - (-300) = 308（而不是 -363 跑出视口）。
    expect(parseFloat(card.style.top)).toBe(308);
    expect(card.style.transform).toBe("none");
  });

  it("卡片定位钳制在滚动容器内（真栈主区接管 elementFromPoint 的回归）", async () => {
    const dom = await render([redoDot()], () => {}, { onRedo: () => {}, redoableStepIDs: ["s1"] });
    // 把组件放进对话流滚动容器：容器底部 600px，刻度在 560px（卡片若居中会
    // 超出容器底 → 被 overflow 裁掉 → 主区 .v5-project-main 接管命中）。
    const thread = document.createElement("div");
    thread.setAttribute("data-project-thread", "");
    document.body.appendChild(thread);
    thread.appendChild(dom);
    Object.defineProperty(thread, "getBoundingClientRect", {
      configurable: true,
      value: () => ({ x: 0, y: 0, top: 0, left: 0, right: 900, bottom: 600, width: 900, height: 600, toJSON: () => ({}) })
    });
    const wrap = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-wrap]")!;
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    const dotButton = dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!;
    Object.defineProperty(wrap, "getBoundingClientRect", {
      configurable: true,
      value: () => ({ x: 800, y: 560, top: 560, left: 800, right: 826, bottom: 574, width: 26, height: 14, toJSON: () => ({}) })
    });
    Object.defineProperty(card, "offsetHeight", { configurable: true, value: 126 });
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    // 容器底 600 - 8 边距 - 126 高 = 466；相对 wrap(560) = -94（卡片完整留在容器内）。
    expect(parseFloat(card.style.top)).toBe(-94);
  });

  it("键盘回看：卡正文 Enter/Space = onSelect；卡内按钮按键不误触回看", async () => {
    const onSelect = vi.fn();
    const onRedo = vi.fn();
    const dom = await render([redoDot()], onSelect, { onRedo, redoableStepIDs: ["s1"] });
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    const dotButton = dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!;
    const key = (target: Element, k: string) =>
      target.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true }));
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
      card.focus();
    });
    expect(document.activeElement).toBe(card);
    await act(async () => {
      key(card, "Enter");
    });
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    // 重开：Space 同语义。
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
      card.focus();
    });
    await act(async () => {
      key(card, " ");
    });
    expect(onSelect).toHaveBeenCalledTimes(2);
    // 卡内「重做」按钮上的 Enter 不冒泡成回看。
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    const redo = card.querySelector<HTMLElement>("[data-lesson-conv-dot-redo]")!;
    await act(async () => {
      redo.focus();
      key(redo, "Enter");
    });
    expect(onSelect).toHaveBeenCalledTimes(2);
    expect(onRedo).not.toHaveBeenCalled();
  });

  it("点击刻度/卡片=回看：onSelect 调用；卡内无单独「回看」按钮；重做按钮 stopPropagation", async () => {
    const onSelect = vi.fn();
    const onRedo = vi.fn();
    const dom = await render([redoDot()], onSelect, { onRedo, redoableStepIDs: ["s1"] });
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    const dotButton = dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!;
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    expect(dom.querySelector("[data-lesson-conv-dot-review]")).toBeNull();
    // 点卡片正文（非按钮）= 回看。
    await act(async () => {
      card.dispatchEvent(eventOf("click"));
    });
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    // 重新打开，点「重做这个环节」→ 只进确认，不触发回看。
    await act(async () => {
      dotButton.dispatchEvent(eventOf("mouseover"));
    });
    const redo = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-redo]");
    expect(redo?.textContent).toContain("重做这个环节");
    await act(async () => {
      redo!.dispatchEvent(eventOf("click"));
    });
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(onRedo).not.toHaveBeenCalled();
    const confirm = dom.querySelector("[data-lesson-conv-dot-redo-confirm]");
    expect(confirm?.textContent).toContain("重做会清掉该步完成记录");
    expect(confirm?.textContent).toContain("后续步骤可能需要重做/重新生成");
  });

  it("确认重做 → onRedo（不触发 onSelect）；取消回退；不可重做步无重做按钮", async () => {
    const onSelect = vi.fn();
    const onRedo = vi.fn();
    const dom = await render([redoDot()], onSelect, { onRedo, redoableStepIDs: ["s1"] });
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    await act(async () => {
      dom.querySelector<HTMLElement>("[data-lesson-conv-dot]")!.dispatchEvent(eventOf("mouseover"));
    });
    await act(async () => {
      dom.querySelector<HTMLElement>("[data-lesson-conv-dot-redo]")!.dispatchEvent(eventOf("click"));
    });
    await act(async () => {
      dom.querySelector<HTMLElement>("[data-lesson-conv-dot-redo-cancel]")!.dispatchEvent(eventOf("click"));
    });
    expect(dom.querySelector("[data-lesson-conv-dot-redo-confirm]")).toBeNull();
    expect(dom.querySelector("[data-lesson-conv-dot-redo]")).not.toBeNull();
    await act(async () => {
      dom.querySelector<HTMLElement>("[data-lesson-conv-dot-redo]")!.dispatchEvent(eventOf("click"));
    });
    await act(async () => {
      dom.querySelector<HTMLElement>("[data-lesson-conv-dot-redo-approve]")!.dispatchEvent(eventOf("click"));
    });
    expect(onRedo).toHaveBeenCalledTimes(1);
    expect(onRedo.mock.calls[0]?.[0]).toMatchObject({ stepID: "s1" });
    expect(onSelect).not.toHaveBeenCalled();
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");

    // 历史非当前步兜底可重做（服务端 done 集短暂缺失/回看态下按钮不消失）；
    // 当前步不可重做。
    const onRedo2 = vi.fn();
    const dom2 = await render(
      [{ ...redoDot(), current: true }],
      () => {},
      { onRedo: onRedo2, redoableStepIDs: [] }
    );
    await act(async () => {
      dom2.querySelector<HTMLElement>("[data-lesson-conv-dot]")!.dispatchEvent(eventOf("mouseover"));
    });
    expect(dom2.querySelector("[data-lesson-conv-dot-redo]")).toBeNull();
    const dom3 = await render(
      [{ ...redoDot(), kind: "message", summaryTitle: "成曲反馈" }],
      () => {},
      { onRedo: onRedo2, redoableStepIDs: [] }
    );
    await act(async () => {
      dom3.querySelector<HTMLElement>("[data-lesson-conv-dot]")!.dispatchEvent(eventOf("mouseover"));
    });
    expect(dom3.querySelector("[data-lesson-conv-dot-redo]")).not.toBeNull();
  });

  it("键盘聚焦打开卡片；Esc 关闭并把焦点还给刻度", async () => {
    const dom = await render([redoDot()], () => {}, { onRedo: () => {}, redoableStepIDs: ["s1"] });
    const dotButton = dom.querySelector<HTMLButtonElement>("[data-lesson-conv-dot]")!;
    const card = dom.querySelector<HTMLElement>("[data-lesson-conv-dot-card]")!;
    await act(async () => {
      dotButton.focus();
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("true");
    await act(async () => {
      dotButton.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    });
    expect(card.getAttribute("data-lesson-conv-dot-card-open")).toBe("false");
    expect(document.activeElement).toBe(dotButton);
    // Esc 抑制标记：焦点回到刻度不会立刻把卡片重新打开（CSS 消费该属性）。
    expect(card.closest("[data-lesson-conv-dot-wrap]")?.getAttribute("data-lesson-conv-dot-card-dismissed")).toBe("true");
  });
});

describe("RAIL-2 窄屏回退 class", () => {
  it("窗口 <900px（matchMedia 命中）：轨迹条回退列内形态的 class/data 在场", async () => {
    stubMatchMedia(true);
    const dom = await render([dot({ key: "d1", itemKey: "m1", kind: "message", label: "对话：Vit", summaryTitle: "Vit" })], () => {});
    const rail = dom.querySelector("[data-lesson-conv-dots]");
    expect(rail?.getAttribute("data-lesson-conv-dots-narrow")).toBe("true");
    expect(rail?.classList.contains("lesson-conv-dots--inline")).toBe(true);
    expect(window.matchMedia).toBeDefined();
  });

  it("宽屏（matchMedia 未命中/缺失）：保持贴右缘形态", async () => {
    stubMatchMedia(false);
    const first = await render([dot({ key: "d1", itemKey: "m1", kind: "message", label: "对话：Vit", summaryTitle: "Vit" })], () => {});
    expect(first.querySelector("[data-lesson-conv-dots]")?.getAttribute("data-lesson-conv-dots-narrow")).toBe("false");
    act(() => {
      root?.unmount();
    });
    root = null;
    container?.remove();
    container = null;
    delete (window as unknown as { matchMedia?: unknown }).matchMedia;
    const dom = await render([dot({ key: "d2", itemKey: "m2", kind: "message", label: "对话：Vit", summaryTitle: "Vit" })], () => {});
    expect(dom.querySelector("[data-lesson-conv-dots]")?.getAttribute("data-lesson-conv-dots-narrow")).toBe("false");
  });

  it("RAIL_NARROW_QUERY 与 <900px 断点同源（899 命中、900 不命中由 CSS/media 语义承担）", () => {
    expect(RAIL_NARROW_QUERY).toBe("(max-width: 899px)");
  });
});
