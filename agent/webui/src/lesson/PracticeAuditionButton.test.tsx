// @vitest-environment jsdom
// 606 S3a：实践步「听听我写的」返听按钮单测（mock lessonApi；不连内核、不播 wav）。
// 覆盖：禁用+原因说明（无片段不放假按钮）、播放/停止状态、失败原因中文直显。
import { createElement, act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const answerMock = vi.fn();
const stopMock = vi.fn();

vi.mock("./lessonApi", () => ({
  lessonAuditionAnswer: (...args: unknown[]) => answerMock(...args),
  lessonAuditionStop: (...args: unknown[]) => stopMock(...args)
}));

import { PracticeAuditionButton } from "./PracticeAuditionButton";
import type { LessonIdentity } from "./lessonApi";

const identity: LessonIdentity = { projectPath: "D:/e2e/proj.vit", projectUUID: "uuid-audition-unit" };

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
  answerMock.mockReset();
  stopMock.mockReset();
  container = document.createElement("div");
  document.body.appendChild(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

async function renderButton(props: { disabled: boolean; disabledReason: string }) {
  await act(async () => {
    root.render(createElement(PracticeAuditionButton, { identity, stepID: "s13_form_free_curve", ...props }));
  });
}

async function waitUntil(predicate: () => boolean, label: string) {
  for (let i = 0; i < 50; i++) {
    if (predicate()) return;
    await act(async () => {
      await Promise.resolve();
    });
  }
  throw new Error(`超时未满足：${label}`);
}

const button = () => container.querySelector<HTMLButtonElement>("[data-lesson-audition-button]");
const returnRoot = () => container.querySelector<HTMLElement>("[data-lesson-audition-return]");

describe("PracticeAuditionButton", () => {
  it("无片段/未写入时禁用并给原因说明，点击不发请求", async () => {
    await renderButton({ disabled: true, disabledReason: "先在谱面上写一个片段（或点「新建片段」），再来听自己写的。" });
    expect(button()).not.toBeNull();
    expect(button()?.disabled).toBe(true);
    expect(button()?.textContent).toContain("听听我写的");
    const reason = container.querySelector("[data-lesson-audition-disabled-reason]");
    expect(reason?.textContent).toContain("先在谱面上写一个片段");
    expect(returnRoot()?.getAttribute("data-lesson-audition-state")).toBe("idle");
    act(() => button()?.click());
    await act(async () => {
      await Promise.resolve();
    });
    expect(answerMock).not.toHaveBeenCalled();
  });

  it("可听时点击=开始返听（状态 playing），再点=停止返听（状态 idle）", async () => {
    answerMock.mockResolvedValue({
      ok: true,
      is_playing: true,
      track_id: "trk-answer-1",
      clip_id: "clip-answer-1",
      plugin_id: "plugin-e2e-1",
      window_seconds: [0, 6],
      params_verified: 10,
      produces_audio_asset: false
    });
    stopMock.mockResolvedValue({ ok: true, is_playing: false });
    await renderButton({ disabled: false, disabledReason: "" });
    act(() => button()?.click());
    await waitUntil(() => returnRoot()?.getAttribute("data-lesson-audition-state") === "playing", "播放状态");
    expect(answerMock).toHaveBeenCalledTimes(1);
    expect(button()?.getAttribute("data-lesson-audition-button")).toBe("stop");
    expect(button()?.textContent).toContain("停止返听");
    expect(container.querySelector("[data-lesson-audition-note]")).toBeNull();

    act(() => button()?.click());
    await waitUntil(() => returnRoot()?.getAttribute("data-lesson-audition-state") === "idle", "停止状态");
    expect(stopMock).toHaveBeenCalledTimes(1);
    expect(stopMock.mock.calls[0][0]).toEqual(identity);
    expect(stopMock.mock.calls[0][1]).toBe("s13_form_free_curve");
  });

  it("失败时中文原因直显（不假装成功、状态回 idle）", async () => {
    answerMock.mockResolvedValue({
      ok: false,
      error: { code: "answer_clip_not_found", message: "这一步还没有写入内容——先在谱面上写一个片段，再回来听自己写的。" }
    });
    await renderButton({ disabled: false, disabledReason: "" });
    act(() => button()?.click());
    await waitUntil(() => (container.querySelector("[data-lesson-audition-note]")?.textContent ?? "").includes("还没有写入内容"), "失败原因");
    expect(returnRoot()?.getAttribute("data-lesson-audition-state")).toBe("idle");
    expect(button()?.textContent).toContain("听听我写的");
  });

  it("回执连上但未播放（is_playing=false）时如实说明，不显示播放中", async () => {
    answerMock.mockResolvedValue({ ok: true, is_playing: false });
    await renderButton({ disabled: false, disabledReason: "" });
    act(() => button()?.click());
    await waitUntil(() => (container.querySelector("[data-lesson-audition-note]")?.textContent ?? "").includes("没有开始播放"), "未播放说明");
    expect(returnRoot()?.getAttribute("data-lesson-audition-state")).toBe("idle");
  });
});
