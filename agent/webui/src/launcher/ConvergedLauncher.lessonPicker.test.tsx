// @vitest-environment jsdom
// 533-D1：新建乐局「只选文件」路径单测（真 launcherBridge + stub chrome.webview）。
// 断言面：请求带 purpose:"lesson_document"；仅 status:"picked" 且带非空 file_path
// 才调 createLessonDocument；failed 回执（旧行为把 file_path 当成功路径）不再触发
// create；canceled 维持取消文案。fixture 纪律：路径均为测试 fixture，零网络、
// 零宿主调用（宿主为 stub，不拉起任何进程）。

import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const launcherApi = vi.hoisted(() => ({
  cardsToEntries: vi.fn(),
  fetchLauncherGreeting: vi.fn(),
  fetchLauncherRecentProjects: vi.fn(),
  sendLauncherChat: vi.fn()
}));

const libApi = vi.hoisted(() => ({
  createLessonDocument: vi.fn()
}));

vi.mock("../api/launcher", async (importOriginal) => {
  const actual = await importOriginal<Record<string, unknown>>();
  return { ...actual, ...launcherApi };
});

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<Record<string, unknown>>();
  return { ...actual, ...libApi };
});

import { ConvergedLauncher } from "./ConvergedLauncher";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// jsdom 不实现 scrollIntoView；本文件挂载的 ConvergedLauncher → MessageStream
// 会在 rAF 回调里调它（MessageStream.tsx 底部滚动）。no-op 桩掉，避免 unhandled
// error 污染测试退出码。
Element.prototype.scrollIntoView = () => {};

type BridgeListener = (event: MessageEvent) => void;

let listeners: BridgeListener[] = [];
let container: HTMLDivElement | null = null;
let root: Root | null = null;

function installBridge(): { postMessage: ReturnType<typeof vi.fn> } {
  listeners = [];
  const postMessage = vi.fn();
  const webview = {
    postMessage,
    addEventListener: (_type: string, listener: BridgeListener) => {
      listeners.push(listener);
    },
    removeEventListener: (_type: string, listener: BridgeListener) => {
      listeners = listeners.filter((entry) => entry !== listener);
    }
  };
  (window as unknown as { chrome?: { webview?: unknown } }).chrome = { webview };
  return { postMessage };
}

function removeBridge(): void {
  delete (window as unknown as { chrome?: unknown }).chrome;
  listeners = [];
}

function emitBridgeResult(payload: Record<string, unknown>): void {
  for (const listener of [...listeners]) {
    listener({ data: payload } as MessageEvent);
  }
}

async function flush(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await new Promise((resolve) => setTimeout(resolve, 0));
  await Promise.resolve();
}

async function render(): Promise<HTMLDivElement> {
  container = document.createElement("div");
  document.body.appendChild(container);
  root = createRoot(container);
  await act(async () => {
    root?.render(<ConvergedLauncher />);
    await flush();
  });
  return container;
}

/** 点「新建乐局」并返回宿主收到的 choose_file 消息（真实桥路径）。 */
async function clickNewLesson(postMessage: ReturnType<typeof vi.fn>): Promise<Record<string, unknown>> {
  const dom = container as HTMLDivElement;
  const button = dom.querySelector("[data-launcher-new-lesson]") as HTMLButtonElement;
  expect(button).not.toBeNull();
  await act(async () => {
    button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    await flush();
  });
  const posted = postMessage.mock.calls
    .map((call) => call[0] as Record<string, unknown>)
    .find((message) => message.type === "launcher_choose_file");
  if (!posted) {
    throw new Error("launcher_choose_file message not posted");
  }
  return posted;
}

beforeEach(() => {
  launcherApi.cardsToEntries.mockReset();
  launcherApi.fetchLauncherGreeting.mockReset();
  launcherApi.fetchLauncherRecentProjects.mockReset();
  launcherApi.sendLauncherChat.mockReset();
  libApi.createLessonDocument.mockReset();
  launcherApi.fetchLauncherGreeting.mockResolvedValue({
    status: "ok",
    launcher: true,
    reply: "我在。（测试 fixture greeting）",
    recent_count: 0
  });
  launcherApi.fetchLauncherRecentProjects.mockResolvedValue([]);
  removeBridge();
});

afterEach(() => {
  act(() => {
    root?.unmount();
  });
  root = null;
  container?.remove();
  container = null;
  removeBridge();
});

describe("ConvergedLauncher 新建乐局：533-D1 只选文件路径", () => {
  it("请求带 purpose:lesson_document（其余字段与既有 choose_file 同形）", async () => {
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    expect(posted.channel).toBe("ask_vit_launcher");
    expect(posted.type).toBe("launcher_choose_file");
    expect(typeof posted.request_id).toBe("string");
    expect((posted.request_id as string).length).toBeGreaterThan(0);
    expect(posted.purpose).toBe("lesson_document");
    // 请求态在场（choosing），未虚构 create 结果。
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("choosing");
    expect(libApi.createLessonDocument).not.toHaveBeenCalled();
  });

  it("picked + file_path → 才调 createLessonDocument 并走进工程 directive", async () => {
    libApi.createLessonDocument.mockResolvedValue({
      ok: true,
      project_path: "D:/fixtures/lesson-demo-created.vit"
    });
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    const requestId = posted.request_id as string;
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: requestId,
        status: "picked",
        action: "choose_file",
        file_path: "D:/fixtures/lesson-document.yaml",
        message: "已选择乐局文档"
      });
      await flush();
    });
    expect(libApi.createLessonDocument).toHaveBeenCalledTimes(1);
    expect(libApi.createLessonDocument).toHaveBeenCalledWith({
      document_path: "D:/fixtures/lesson-document.yaml"
    });
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("created");
    // create 成功 → 沿用既有 open_project directive 链（进工程）。
    const directive = postMessage.mock.calls
      .map((call) => call[0] as Record<string, unknown>)
      .find((message) => message.type === "launcher_directive");
    expect(directive).toBeDefined();
    expect((directive as { directive?: { action?: string; file_path?: string } }).directive?.action).toBe("open_project");
    expect((directive as { directive?: { file_path?: string } }).directive?.file_path).toBe(
      "D:/fixtures/lesson-demo-created.vit"
    );
  });

  it("picked 但 file_path 为空 → 不调 create，按失败披露", async () => {
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: posted.request_id,
        status: "picked",
        action: "choose_file",
        file_path: "",
        message: ""
      });
      await flush();
    });
    expect(libApi.createLessonDocument).not.toHaveBeenCalled();
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("failed");
  });

  it("failed 回执不再把 file_path 当成功路径（旧行为回归断言）", async () => {
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: posted.request_id,
        status: "failed",
        action: "choose_file",
        file_path: "D:/fixtures/lesson-document.yaml",
        message: "文件对话框失败：模拟宿主故障"
      });
      await flush();
    });
    expect(libApi.createLessonDocument).not.toHaveBeenCalled();
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("failed");
    expect(stateNode?.textContent).toContain("failed");
    expect(stateNode?.textContent).toContain("模拟宿主故障");
  });

  it("canceled → 维持既有取消文案", async () => {
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: posted.request_id,
        status: "canceled",
        action: "choose_file",
        message: "已在文件对话框中取消——未新建乐局"
      });
      await flush();
    });
    expect(libApi.createLessonDocument).not.toHaveBeenCalled();
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("canceled");
    expect(stateNode?.textContent).toBe("已取消——未新建乐局。");
  });

  it("create 回执 source_kind=design → 新建乐局文案标「设计源」", async () => {
    libApi.createLessonDocument.mockResolvedValue({
      ok: true,
      project_path: "D:/fixtures/lesson-design-created.vit",
      source_kind: "design",
      design_sha256: "c".repeat(64)
    });
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: posted.request_id,
        status: "picked",
        action: "choose_file",
        file_path: "D:/fixtures/design.v2.yaml",
        message: "已选择乐局设计源"
      });
      await flush();
    });
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("created");
    expect(stateNode?.textContent).toContain("设计源");
    expect(stateNode?.textContent).not.toContain("legacy");
  });

  it("create 回执 legacy/旧文档 → 显式标「旧格式（legacy）」且不假装设计源", async () => {
    libApi.createLessonDocument.mockResolvedValue({
      ok: true,
      project_path: "D:/fixtures/lesson-legacy-created.vit",
      source_kind: "document",
      legacy: true
    });
    const { postMessage } = installBridge();
    await render();
    const posted = await clickNewLesson(postMessage);
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: posted.request_id,
        status: "picked",
        action: "choose_file",
        file_path: "D:/fixtures/lesson-document.v0.yaml",
        message: "已选择旧格式文档"
      });
      await flush();
    });
    const stateNode = container?.querySelector("[data-launcher-lesson-create-state]");
    expect(stateNode?.getAttribute("data-launcher-lesson-create-state")).toBe("created");
    expect(stateNode?.textContent).toContain("旧格式（legacy）");
    expect(stateNode?.textContent).toContain("建议重绑设计源");
    expect(stateNode?.textContent).toContain("不阻断");
  });
});
