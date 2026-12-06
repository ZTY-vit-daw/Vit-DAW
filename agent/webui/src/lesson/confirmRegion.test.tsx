// @vitest-environment jsdom
// 520 LESSON-PANEL-1：课程内治理确认卡区单测（契约 §6；501 B 腿情报）——
// pending_interaction 投影 → 卡渲染 → 批准走 /agent/interaction/respond（decision=approve）
// → 已消费台账盖章（interactionGuard 同源）→ 卡消失。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const fetchRuntimeStatusMock = vi.fn();
const respondInteractionMock = vi.fn();

vi.mock("../lib/api", () => ({
  fetchRuntimeStatus: (...args: unknown[]) => fetchRuntimeStatusMock(...args),
  respondInteraction: (...args: unknown[]) => respondInteractionMock(...args)
}));

import { InteractionConfirmRegion } from "./confirmRegion";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const pendingContinuation = {
  continuation_id: "c1",
  conversation_id: "conv-lesson-1",
  status: "waiting_interaction",
  pending_interaction: {
    interaction_id: "risk-1",
    kind: "confirmation",
    requests: [{ type: "approval.requested", title: "上轨确认", message: "把成曲写进工程（promote）" }]
  }
};

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

let mounted: Array<{ root: Root; container: HTMLElement }> = [];
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
  window.localStorage.clear();
});

beforeEach(() => {
  fetchRuntimeStatusMock.mockReset();
  respondInteractionMock.mockReset();
  respondInteractionMock.mockResolvedValue({ status: "ok" });
});

function qSA(container: HTMLElement, selector: string): HTMLElement[] {
  return Array.from(container.querySelectorAll(selector));
}

describe("InteractionConfirmRegion（§6 治理确认卡）", () => {
  it("scope 会话命中：渲染 RiskConfirm 卡（标题/消息/批准钮）", async () => {
    fetchRuntimeStatusMock.mockResolvedValue({ status: "ok", continuations: [pendingContinuation] });
    const pair = mount(createElement(InteractionConfirmRegion, { scopeConversationID: "conv-lesson-1" }));
    await act(async () => {
      await Promise.resolve();
    });
    const card = pair.container.querySelector("[data-lesson-confirm-card]");
    expect(card).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-confirm-id]")?.getAttribute("data-lesson-confirm-id")).toBe("risk-1");
    expect(pair.container.querySelector("[data-lesson-confirm-title]")?.textContent).toContain("上轨确认");
    expect(qSA(pair.container, "[data-lesson-confirm-approve]")).toHaveLength(1);
    expect(qSA(pair.container, "[data-lesson-confirm-reject]")).toHaveLength(1);
  });

  it("批准：respondInteraction({interaction_id, decision:'approve'}) + 台账盖章 + 卡消失", async () => {
    fetchRuntimeStatusMock.mockResolvedValue({ status: "ok", continuations: [pendingContinuation] });
    const pair = mount(createElement(InteractionConfirmRegion, { scopeConversationID: "conv-lesson-1" }));
    await act(async () => {
      await Promise.resolve();
    });
    act(() => {
      qSA(pair.container, "[data-lesson-confirm-approve]")[0].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(respondInteractionMock).toHaveBeenCalledWith({ interaction_id: "risk-1", decision: "approve" });
    const ledger = JSON.parse(window.localStorage.getItem("ask_vit_consumed_interactions") ?? "[]");
    expect(ledger).toContain("risk-1");
    expect(pair.container.querySelector("[data-lesson-confirm-card]")).toBeNull();
  });

  it("无 pending interaction：区域不渲染任何卡", async () => {
    fetchRuntimeStatusMock.mockResolvedValue({ status: "ok", continuations: [] });
    const pair = mount(createElement(InteractionConfirmRegion, {}));
    await act(async () => {
      await Promise.resolve();
    });
    expect(pair.container.querySelector("[data-lesson-confirm-card]")).toBeNull();
  });

  it("scope 缺失回退：最近一条可归属 waiting_interaction 仍投影（课程内必须可批准）", async () => {
    fetchRuntimeStatusMock.mockResolvedValue({ status: "ok", continuations: [pendingContinuation] });
    const pair = mount(createElement(InteractionConfirmRegion, {}));
    await act(async () => {
      await Promise.resolve();
    });
    expect(pair.container.querySelector("[data-lesson-confirm-id='risk-1']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-confirm-conversation]")?.getAttribute("data-lesson-confirm-conversation")).toBe("conv-lesson-1");
  });
});
