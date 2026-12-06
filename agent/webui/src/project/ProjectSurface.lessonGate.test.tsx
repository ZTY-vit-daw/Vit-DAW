// @vitest-environment jsdom
// LESSON-DOC-LOAD-1：乐局文档 gate 单测。核心断言：未绑定（或文档 hash 不匹配 /
// 状态读取失败）时**不挂**课程面（[data-lesson-panel]/[data-lesson-conversation]
// 都不在 DOM），并显示「这不是乐局工程」+「加载乐局文档…」入口；bound &&
// hash_match 才挂面。534-D6B S3：缺省挂对话面（data-lesson-surface=conversation），
// 显式 ?lessonSurface=panel / storage panel 是 kill switch（挂旧 LessonPanel）。
// 桥不可用=诚实降级文案；桥可用时 choose_file 回执带真实 file_path 才调 load。

import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({
  fetchLessonDocumentStatus: vi.fn(),
  loadLessonDocument: vi.fn()
}));

vi.mock("../lib/api", async (importOriginal) => {
  const actual = await importOriginal<Record<string, unknown>>();
  return { ...actual, ...api };
});

import { LessonDocumentGate } from "./ProjectSurface";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const PROJECT_PATH = "D:/e2e-mock/lesson-demo.vit";
const PROJECT_UUID = "uuid-lessondoc-1";
const UI_STATE = {
  status: "ok",
  project: { project_path: PROJECT_PATH },
  project_history: { project_uuid: PROJECT_UUID }
} as never;

type BridgeListener = (event: MessageEvent) => void;

let listeners: BridgeListener[] = [];
let container: HTMLDivElement | null = null;
let root: Root | null = null;

function installBridge(): { postMessage: ReturnType<typeof vi.fn> } {
  listeners = [];
  const postMessage = vi.fn();
  const webview = {
    postMessage,
    addEventListener: (_type: "message", listener: BridgeListener) => {
      listeners.push(listener);
    },
    removeEventListener: (_type: "message", listener: BridgeListener) => {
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

// S3：选面开关的 URL / 存储控制（jsdom；每用例前后复位，避免串场）。
function setSurfaceSearch(search: string): void {
  window.history.replaceState(null, "", search || window.location.pathname);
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
    root?.render(<LessonDocumentGate conversationUIState={UI_STATE} contextPath={PROJECT_PATH} />);
    await flush();
  });
  return container;
}

beforeEach(() => {
  api.fetchLessonDocumentStatus.mockReset();
  api.loadLessonDocument.mockReset();
  removeBridge();
  window.localStorage.clear();
  setSurfaceSearch("");
});

afterEach(() => {
  act(() => {
    root?.unmount();
  });
  root = null;
  container?.remove();
  container = null;
  removeBridge();
  window.localStorage.clear();
  setSurfaceSearch("");
});

describe("LessonDocumentGate：status 三态与面板挂载门", () => {
  it("未绑定：不挂 LessonPanel，显示「这不是乐局工程」+加载入口", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    const dom = await render();
    expect(api.fetchLessonDocumentStatus).toHaveBeenCalledWith(PROJECT_PATH, PROJECT_UUID);
    const gate = dom.querySelector("[data-lesson-document-gate]");
    expect(gate?.getAttribute("data-lesson-document-gate")).toBe("unbound");
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    expect(dom.querySelector("[data-lesson-document-gate-headline]")?.textContent).toBe("这不是乐局工程");
    expect(dom.querySelector("[data-lesson-document-load]")?.textContent).toBe("加载乐局设计源…");
  });

  it("已绑定且 hash 匹配：缺省挂对话面（S3 默认开；gate 消失、属性=conversation）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: true,
      bound: true,
      hash_match: true,
      lesson_id: "unit2",
      schema_version: "vit.lesson_document.v0",
      document_sha256: "a".repeat(64)
    });
    const dom = await render();
    expect(dom.querySelector("[data-lesson-document-gate]")).toBeNull();
    expect(dom.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conversation]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
  });

  it("已绑定但文档 hash 不匹配：不挂面板 + 披露「乐局文档已变化」", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: true,
      bound: true,
      hash_match: false,
      problem: "document_hash_mismatch",
      problem_message: "乐局文档内容已变化（绑定 hash aa != 实测 bb）"
    });
    const dom = await render();
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    expect(dom.querySelector("[data-lesson-document-gate]")?.getAttribute("data-lesson-document-gate")).toBe("mismatch");
    expect(dom.querySelector("[data-lesson-document-gate-headline]")?.textContent).toBe("乐局文档已变化");
    expect(dom.querySelector("[data-lesson-document-gate-note]")?.textContent).toContain("乐局文档内容已变化");
  });

  it("status 读取失败：fail-honest 显示错误码+message，不挂面板", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: false,
      error: { code: "binding_failed", message: "绑定记录损坏（JSON 解析失败）" }
    });
    const dom = await render();
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    const error = dom.querySelector("[data-lesson-document-gate-error]");
    expect(error?.getAttribute("data-lesson-document-gate-error")).toBe("binding_failed");
    expect(error?.textContent).toContain("绑定记录损坏");
    expect(dom.querySelector("[data-lesson-document-retry]")).not.toBeNull();
  });

  it("身份缺 uuid：不查状态、不渲染结论（未知 ≠ 不是乐局工程）", async () => {
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
    await act(async () => {
      root?.render(
        <LessonDocumentGate
          conversationUIState={{ status: "ok", project: { project_path: PROJECT_PATH } } as never}
          contextPath={PROJECT_PATH}
        />
      );
      await flush();
    });
    expect(api.fetchLessonDocumentStatus).not.toHaveBeenCalled();
    expect(container.querySelector("[data-lesson-document-gate]")).toBeNull();
    expect(container.querySelector("[data-lesson-panel]")).toBeNull();
  });
});

describe("LessonDocumentGate：加载乐局文档入口", () => {
  it("桥不可用：诚实降级文案（不假装弹窗、不调 load）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    const dom = await render();
    const button = dom.querySelector("[data-lesson-document-load]") as HTMLButtonElement;
    await act(async () => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    const notice = dom.querySelector("[data-lesson-document-gate-notice]")?.textContent ?? "";
    expect(notice).toContain("Vit 桥不可用");
    expect(api.loadLessonDocument).not.toHaveBeenCalled();
  });

  it("桥可用：choose_file 回执带 file_path → 调 load；失败码原样披露且不挂面板", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    api.loadLessonDocument.mockResolvedValue({
      ok: false,
      error: { code: "invalid_document", message: "乐局文档校验失败 1 项: course.steps 数量 20 != 21", problems: ["course.steps 数量 20 != 21"] }
    });
    const { postMessage } = installBridge();
    const dom = await render();
    const button = dom.querySelector("[data-lesson-document-load]") as HTMLButtonElement;
    await act(async () => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    const posted = postMessage.mock.calls[0]?.[0] as { type?: string; request_id?: string };
    expect(posted?.type).toBe("launcher_choose_file");
    const requestId = posted?.request_id ?? "";
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: requestId,
        status: "opened",
        action: "choose_file",
        file_path: "D:/docs/lesson-document.yaml"
      });
      await flush();
    });
    expect(api.loadLessonDocument).toHaveBeenCalledWith({
      project_path: PROJECT_PATH,
      project_uuid: PROJECT_UUID,
      document_path: "D:/docs/lesson-document.yaml"
    });
    const notice = dom.querySelector("[data-lesson-document-gate-notice]")?.textContent ?? "";
    expect(notice).toContain("invalid_document");
    expect(notice).toContain("20 != 21");
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
    expect(dom.querySelector("[data-lesson-document-gate]")?.getAttribute("data-lesson-document-gate")).toBe("unbound");
  });

  it("桥可用：choose_file 请求带 purpose:\"lesson_document\"（551：宿主只选文档、不启 open_project 链）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    const { postMessage } = installBridge();
    const dom = await render();
    const button = dom.querySelector("[data-lesson-document-load]") as HTMLButtonElement;
    await act(async () => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    expect(postMessage).toHaveBeenCalled();
    const posted = postMessage.mock.calls[0]?.[0] as { type?: string; purpose?: string };
    expect(posted?.type).toBe("launcher_choose_file");
    expect(posted?.purpose).toBe("lesson_document");
  });

  it("桥可用：load 成功后才把面板挂上（gate → bound）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    api.loadLessonDocument.mockResolvedValue({ ok: true, steps: 21, teach_blocks: 21, lesson_id: "unit2" });
    const { postMessage } = installBridge();
    const dom = await render();
    const button = dom.querySelector("[data-lesson-document-load]") as HTMLButtonElement;
    await act(async () => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    const requestId = (postMessage.mock.calls[0]?.[0] as { request_id?: string })?.request_id ?? "";
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: requestId,
        status: "opened",
        action: "choose_file",
        file_path: "D:/docs/lesson-document.yaml"
      });
      await flush();
    });
    expect(dom.querySelector("[data-lesson-document-gate]")).toBeNull();
    expect(dom.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conversation]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-panel]")).toBeNull();
  });
});

/* ------------- 534-D6B S3：缺省对话面 + kill switch + data-lesson-surface 锚 ------------- */

describe("LessonDocumentGate：S3 选面（缺省对话面；显式 panel=kill switch）", () => {
  const BOUND = {
    ok: true,
    bound: true,
    hash_match: true,
    lesson_id: "unit2",
    schema_version: "vit.lesson_document.v0",
    document_sha256: "a".repeat(64)
  };

  it("kill switch：?lessonSurface=panel 挂旧面板（属性=panel；回滚路径不重建）", async () => {
    setSurfaceSearch("?lessonSurface=panel");
    api.fetchLessonDocumentStatus.mockResolvedValue(BOUND);
    const dom = await render();
    expect(dom.querySelector("[data-lesson-surface='panel']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-panel]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conversation]")).toBeNull();
  });

  it("kill switch：localStorage panel 同效；URL 参数优先于存储", async () => {
    window.localStorage.setItem("vit.lessonSurface", "panel");
    api.fetchLessonDocumentStatus.mockResolvedValue(BOUND);
    const dom = await render();
    expect(dom.querySelector("[data-lesson-surface='panel']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-panel]")).not.toBeNull();
    // URL 显式 conversation 覆盖存储 panel（优先级 URL > storage > 缺省）。
    setSurfaceSearch("?lessonSurface=conversation");
    const dom2 = await render();
    expect(dom2.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
    expect(dom2.querySelector("[data-lesson-panel]")).toBeNull();
    expect(dom2.querySelector("[data-lesson-conversation]")).not.toBeNull();
  });
});
/* ------------- 609-F 修订口径：旧格式绑定 = gate 开 + advisory 重绑建议 ------------- */

describe("LessonDocumentGate：旧格式绑定 advisory（面板可用，建议重绑设计源）", () => {
  it("旧绑定 document_sha256 匹配：面板开 + advisory 条 + 显式重绑动作（不自动重绑）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: true,
      bound: true,
      hash_match: true,
      source_kind: "document",
      document_sha256: "a".repeat(64),
      legacy_binding_needs_rebind: true,
      legacy_binding_advisory:
        "旧格式绑定（document，document_sha256）：面板可用；建议显式重绑到设计源（design.v2.yaml）以启用设计源主产物（不会自动重绑）。"
    });
    const dom = await render();
    // gate 开：面板挂载（532 装置 A0b / Edu 1.0 旧包兼容）。
    expect(dom.querySelector("[data-lesson-document-gate]")).toBeNull();
    expect(dom.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-conversation]")).not.toBeNull();
    // advisory 提示 + 显式重绑动作。
    expect(dom.querySelector("[data-lesson-legacy-advisory]")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-legacy-advisory-text]")?.textContent).toContain("建议显式重绑");
    expect(dom.querySelector("[data-lesson-document-rebind]")?.textContent).toBe("重新绑定到设计源…");
    // 不自动重绑：只查 status 一次，未调用 load。
    expect(api.fetchLessonDocumentStatus).toHaveBeenCalledTimes(1);
    expect(api.loadLessonDocument).not.toHaveBeenCalled();
  });

  it("advisory 上显式重绑：选设计源 → load → advisory 消失（面板保持开）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: true,
      bound: true,
      hash_match: true,
      source_kind: "document",
      legacy_binding_needs_rebind: true,
      legacy_binding_advisory: "旧格式绑定：面板可用；建议重绑设计源。"
    });
    api.loadLessonDocument.mockResolvedValue({
      ok: true,
      steps: 21,
      teach_blocks: 21,
      source_kind: "design",
      design_sha256: "b".repeat(64),
      rebound_from_legacy: true
    });
    const { postMessage } = installBridge();
    const dom = await render();
    expect(dom.querySelector("[data-lesson-legacy-advisory]")).not.toBeNull();
    const rebindButton = dom.querySelector("[data-lesson-document-rebind]") as HTMLButtonElement;
    await act(async () => {
      rebindButton.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    const requestId = (postMessage.mock.calls[0]?.[0] as { request_id?: string })?.request_id ?? "";
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: requestId,
        status: "picked",
        action: "choose_file",
        file_path: "D:/designs/design.v2.yaml"
      });
      await flush();
    });
    expect(api.loadLessonDocument).toHaveBeenCalledWith({
      project_path: PROJECT_PATH,
      project_uuid: PROJECT_UUID,
      document_path: "D:/designs/design.v2.yaml"
    });
    expect(dom.querySelector("[data-lesson-legacy-advisory]")).toBeNull();
    expect(dom.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
  });

  it("显式加载旧格式文档：面板开 + advisory（不阻断），notice 显式标旧格式", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({ ok: true, bound: false, hash_match: false });
    api.loadLessonDocument.mockResolvedValue({
      ok: true,
      steps: 21,
      source_kind: "document",
      legacy: true
    });
    const { postMessage } = installBridge();
    const dom = await render();
    const button = dom.querySelector("[data-lesson-document-load]") as HTMLButtonElement;
    await act(async () => {
      button.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      await flush();
    });
    const requestId = (postMessage.mock.calls[0]?.[0] as { request_id?: string })?.request_id ?? "";
    await act(async () => {
      emitBridgeResult({
        type: "vit_launcher_result",
        request_id: requestId,
        status: "picked",
        action: "choose_file",
        file_path: "D:/docs/lesson-document.v0.yaml"
      });
      await flush();
    });
    // 修订口径：旧格式可加载且面板可用（document_sha256 已绑定），advisory 提示建议重绑。
    expect(dom.querySelector("[data-lesson-surface='conversation']")).not.toBeNull();
    expect(dom.querySelector("[data-lesson-legacy-advisory]")).not.toBeNull();
  });

  it("hash 不匹配仍关 gate（既有行为不变）", async () => {
    api.fetchLessonDocumentStatus.mockResolvedValue({
      ok: true,
      bound: true,
      hash_match: false,
      source_kind: "document",
      legacy_binding_needs_rebind: true,
      problem: "document_hash_mismatch",
      problem_message: "乐局文档内容已变化（绑定 hash aa != 实测 bb）"
    });
    const dom = await render();
    expect(dom.querySelector("[data-lesson-document-gate]")?.getAttribute("data-lesson-document-gate")).toBe("mismatch");
    expect(dom.querySelector("[data-lesson-conversation]")).toBeNull();
  });
});
