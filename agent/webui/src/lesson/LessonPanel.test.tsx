// @vitest-environment jsdom
// 520 LESSON-PANEL-1：面板容器旅程单测（契约 §1 进入/恢复序列 + §7 data 面）——
// lessonApi 全脚本化（零网络）；覆盖：身份未就绪禁用入口 / 进入序列请求账 /
// opening→knowledge teach→main 出题 / 答对推进 / practice retry 条件面 /
// 隔离空态（state exists=false）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({
  lessonState: vi.fn(),
  lessonStart: vi.fn(),
  lessonEnterStep: vi.fn(),
  lessonSubmitAnswer: vi.fn(),
  lessonSubmitPractice: vi.fn(),
  lessonContinue: vi.fn(),
  lessonHint: vi.fn(),
  lessonEquivalent: vi.fn(),
  lessonPreference: vi.fn(),
  lessonClose: vi.fn(),
  lessonSnapshots: vi.fn(),
  lessonSummary: vi.fn(),
  lessonMaterialScore: vi.fn(),
  lessonVersionsStatus: vi.fn(),
  lessonVersionsPrepare: vi.fn(),
  lessonVersionsCancel: vi.fn(),
  lessonAnswerClip: vi.fn(),
  lessonAuditionStop: vi.fn()
}));

vi.mock("./lessonApi", () => api);
vi.mock("../historyScope", () => ({
  historyScopePartsFromUIState: (uiState: unknown) => {
    const record = (uiState ?? {}) as { project?: { project_path?: unknown }; project_history?: { project_uuid?: unknown } | null };
    const text = (value: unknown) => (typeof value === "string" ? value : "");
    return {
      projectPath: text(record.project?.project_path),
      projectUUID: text(record.project_history?.project_uuid)
    };
  }
}));

import { LessonPanel } from "./LessonPanel";
import { POLL_INTERVAL_MS } from "./lessonSync";
import type { QuestionPayload, SessionState, StepView, TeachPayload } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const IDENTITY = { projectPath: "D:/e2e-mock/demo.vitproj", projectUUID: "uuid-1" };
const uiState = {
  status: "ok",
  project: { project_path: IDENTITY.projectPath },
  project_history: { project_uuid: IDENTITY.projectUUID }
};

const stepView = (overrides: Partial<StepView> = {}): StepView => ({
  step_id: "s0_opening",
  kind: "opening",
  title: "开场",
  state: "active",
  attempt: 0,
  click_enabled: false,
  ...overrides
});

const choicePayload: QuestionPayload = {
  question_id: "q1",
  knowledge_point: "s1",
  type: "choice_listen",
  prompt: "这段主题使用了哪种手法？",
  options: { A: "级进", B: "同音反复" },
  materials: [{ ref: "mat1", bars: [1, 2], listen_gate: "", segment_note_count: 5 }],
  answer: "B",
  click_ordinals: [],
  phrase_only: true
};

const summary = (current: string, steps: StepView[]) => ({
  lesson_id: "music-creation-unit2",
  project_uuid: IDENTITY.projectUUID,
  current_step_id: current,
  completed: false,
  steps
});

let mounted: Array<{ root: Root; container: HTMLElement }> = [];
// FIX-PRACTICE-UISTATE-1 测试卫生：实践步的「轨道目录」门带 0.5/1/2/3s 有界退避
// 重试定时器；本文件历史上只有部分用例把 mount 结果 push 进 `mounted`，未登记的
// 根不卸载会让定时器跨测试存活（vitest 报 teardown 后仍有 pending timer）。
// 统一在 mount 内登记全部根，afterEach 只按登记表卸载一次（mounted 仅用于清容器）。
const createdRoots: Root[] = [];
function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  createdRoots.push(root);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

afterEach(() => {
  for (const root of createdRoots.splice(0)) {
    act(() => {
      root.unmount();
    });
  }
  for (const pair of mounted) {
    pair.container.remove();
  }
  mounted = [];
  vi.clearAllMocks();
});

beforeEach(() => {
  api.lessonState.mockResolvedValue({ ok: true, exists: false });
  api.lessonStart.mockResolvedValue({
    ok: true,
    resumed: false,
    session: summary("s0_opening", [stepView()]),
    preset: { tracks_added: ["答题一", "答题二", "答题三", "鼓"], all_muted: true, meter_applied: false, click_enabled: false, existing_content_untouched: true }
  });
  api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: stepView() });
  api.lessonAnswerClip.mockResolvedValue({ ok: true, found: false });
  api.lessonAuditionStop.mockResolvedValue({ ok: true, is_playing: false });
});

function qSA(container: HTMLElement, selector: string): HTMLElement[] {
  return Array.from(container.querySelectorAll(selector));
}
async function flush(times = 3) {
  for (let index = 0; index < times; index += 1) {
    await act(async () => {
      await Promise.resolve();
    });
  }
}

describe("LessonPanel（契约 §1 进入/恢复 + §7 data 面）", () => {
  it("身份未就绪（ui/state 无 uuid）：入口禁用 fail-closed", () => {
    const pair = mount(createElement(LessonPanel, { conversationUIState: { status: "ok", project: { project_path: IDENTITY.projectPath } } }));
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    expect(enter.disabled).toBe(true);
    expect(pair.container.querySelector("[data-lesson-entry-ready='false']")).not.toBeNull();
  });

  it("进入序列：E13→E1→E2 请求账 + 加轨提示 + opening 步渲染", async () => {
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    await flush();
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    expect(enter.disabled).toBe(false);
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(api.lessonState).toHaveBeenCalledWith(IDENTITY);
    expect(api.lessonStart).toHaveBeenCalledWith(IDENTITY, "");
    expect(api.lessonEnterStep).toHaveBeenCalledWith(IDENTITY, "s0_opening", "work");
    expect(pair.container.querySelector("[data-lesson-panel][data-lesson-phase='ready']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-preset-notice]")?.textContent).toContain("四条轨");
    expect(pair.container.querySelector("[data-lesson-step-stage]")?.getAttribute("data-lesson-step-phase")).toBe("");
    expect(pair.container.querySelector("[data-lesson-step-kind='opening']")).not.toBeNull();
    expect(qSA(pair.container, "[data-lesson-step-item='s0_opening']")).toHaveLength(1);
  });

  it("隔离（A13）：state exists=false 的空视图走新课路径；E13/E1 顺序在场", async () => {
    api.lessonState.mockResolvedValue({ ok: true, exists: false });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    await flush();
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    const stateCall = api.lessonState.mock.invocationCallOrder[0];
    const startCall = api.lessonStart.mock.invocationCallOrder[0];
    expect(stateCall).toBeLessThan(startCall);
    expect(pair.container.querySelector("[data-lesson-resumed='false']")).not.toBeNull();
  });

  it("恢复（A12）：exists=true + resumed=true → 恢复徽标 + attempt>=1 自动复显提示（E5）", async () => {
    api.lessonState.mockResolvedValue({ ok: true, exists: true, state: { schema_version: "vit.lessonrun_state.v0", lesson_id: "l", project_uuid: IDENTITY.projectUUID, conversation_id: "", steps: [], records: [], events: [] }, restore_report: { dropped_unknown_steps: 0, dropped_unknown_states: 0, kept_unknown_events: 0 } });
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary("s1", [stepView({ step_id: "s0_opening", state: "done" }), stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "main", attempt: 1 })]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({
      ok: true,
      mode: "work",
      step: stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "main", attempt: 1 }),
      payload: choicePayload
    });
    api.lessonHint.mockResolvedValue({ ok: true, available: true, attempt: 1, hint: "数一数开头有几个相同的音" });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    await flush();
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(api.lessonHint).toHaveBeenCalledWith(IDENTITY);
    expect(pair.container.querySelector("[data-lesson-resumed='true']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-resumed-badge]")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-hint]")?.textContent).toContain("数一数开头");
    expect(pair.container.querySelector("[data-lesson-question-type='choice_listen']")).not.toBeNull();
  });

  it("knowledge main 出题→答对→下一知识点按钮→E2 work 推进", async () => {
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: false,
      session: summary("s1", [stepView({ step_id: "s0_opening", state: "done" }), stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "main" })]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({
      ok: true,
      mode: "work",
      step: stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "main" }),
      payload: choicePayload
    });
    api.lessonSubmitAnswer.mockResolvedValue({
      ok: true,
      outcome: "correct",
      result: "correct",
      next_step: stepView({ step_id: "s2", kind: "knowledge", title: "级进", state: "active", phase: "teach" })
    });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    await flush();
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    act(() => {
      (pair.container.querySelector("[data-lesson-option='B']") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    act(() => {
      (pair.container.querySelector("[data-lesson-submit-answer]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(api.lessonSubmitAnswer).toHaveBeenCalledWith(IDENTITY, { choice_key: "B" }, "s1");
    expect(pair.container.querySelector("[data-lesson-result='correct']")).not.toBeNull();
    act(() => {
      (pair.container.querySelector("[data-lesson-next-step]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s2", "work");
  });

  it("practice retry：条件白话逐条 + 快照 toast（A9）", async () => {
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: false,
      session: summary("s13_form_free_curve", [stepView({ step_id: "s0_opening", state: "done" }), stepView({ step_id: "s13_form_free_curve", kind: "practice1_form", title: "实践一·自由曲线", phase: "rhythm" })]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({
      ok: true,
      mode: "work",
      step: stepView({ step_id: "s13_form_free_curve", kind: "practice1_form", title: "实践一·自由曲线", phase: "rhythm" })
    });
    api.lessonSubmitPractice.mockResolvedValue({
      ok: true,
      outcome: "retry",
      snapshot: { snapshot_id: "snap1", seq: 1, step_id: "s13_form_free_curve", phase: "rhythm", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
      judgment: { pass: false, conditions: [{ id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" }] }
    });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    await flush();
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(pair.container.querySelector("[data-lesson-practice-editor-present='true']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-editor-placeholder]")).not.toBeNull(); // mock ui/state 无 clip → 占位
    act(() => {
      (pair.container.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush();
    expect(api.lessonSubmitPractice).toHaveBeenCalledWith(IDENTITY, "rhythm", "", "");
    expect(pair.container.querySelector("[data-lesson-condition-pass='false']")?.textContent).toContain("7.5");
    expect(pair.container.querySelector("[data-lesson-snapshot-toast='1']")).not.toBeNull();
  });
});

// FIX-PRACTICE-AUDITION-ADVANCE-1（2026-12-05 用户手测）：实践返听是 Loop 循环，
// 切步/提交/继续后旧步的「停止返听」控件随卡片卸载——webui 侧必须先调 answer stop
// （幂等；Go 线在 enter_step/submit_practice/continue 兜底停，路由以 Go 回执为准）。
describe("FIX-PRACTICE-AUDITION-ADVANCE-1 切步/提交/继续前停返听", () => {
  const PRACTICE_ID = "s13_form_free_curve";

  function practiceSession() {
    const practice = stepView({ step_id: PRACTICE_ID, kind: "practice1_form", title: "实践一·自由曲线", phase: "rhythm" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary(PRACTICE_ID, [practice]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: practice });
  }

  it("实践提交：进入 submitPractice 前调 answer stop（带当前步号）", async () => {
    practiceSession();
    api.lessonSubmitPractice.mockResolvedValue({
      ok: true,
      outcome: "retry",
      snapshot: { snapshot_id: "snap1", seq: 1, step_id: PRACTICE_ID, phase: "rhythm", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
      judgment: { pass: false, conditions: [] }
    });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState, chrome: "none" }));
    mounted.push(pair);
    await flush(10);
    const submit = pair.container.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLElement;
    expect(submit).not.toBeNull();
    act(() => {
      submit.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonAuditionStop).toHaveBeenCalledWith(IDENTITY, PRACTICE_ID);
    expect(api.lessonSubmitPractice).toHaveBeenCalled();
    // 顺序：先停返听，再发提交（旧步循环不等提交回执）。
    const stopIndex = api.lessonAuditionStop.mock.calls.findIndex((call) => call[1] === PRACTICE_ID);
    expect(stopIndex).toBeGreaterThanOrEqual(0);
    expect(api.lessonAuditionStop.mock.invocationCallOrder[stopIndex]).toBeLessThan(
      api.lessonSubmitPractice.mock.invocationCallOrder[0]
    );
  });

  it("讲解继续（continueStep）：课次推进前调 answer stop（带当前步号）", async () => {
    const opening = stepView({ step_id: "s0_opening", kind: "opening", title: "开场", state: "active" });
    const s1 = stepView({ step_id: "s1", kind: "knowledge", title: "知识点 1", state: "active", phase: "teach" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s0_opening", [opening, s1]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: opening });
    api.lessonContinue.mockResolvedValue({ ok: true, transition: "node_done", next_step: s1 });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const continueButton = pair.container.querySelector("[data-lesson-continue]") as HTMLElement;
    expect(continueButton).not.toBeNull();
    act(() => {
      continueButton.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonAuditionStop).toHaveBeenCalledWith(IDENTITY, "s0_opening");
    expect(api.lessonContinue).toHaveBeenCalled();
    const stopIndex = api.lessonAuditionStop.mock.calls.findIndex((call) => call[1] === "s0_opening");
    expect(stopIndex).toBeGreaterThanOrEqual(0);
    expect(api.lessonAuditionStop.mock.invocationCallOrder[stopIndex]).toBeLessThan(
      api.lessonContinue.mock.invocationCallOrder[0]
    );
  });

  it("导航切步（enterStep）：进入新步前调 answer stop（带切走前的步号）", async () => {
    const opening = stepView({ step_id: "s0_opening", kind: "opening", title: "开场", state: "active" });
    const s1 = stepView({ step_id: "s1", kind: "knowledge", title: "知识点 1", state: "done", phase: "teach" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s0_opening", [opening, s1]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: opening });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const navS1 = pair.container.querySelector("[data-lesson-step-item='s1']") as HTMLElement;
    expect(navS1).not.toBeNull();
    expect(navS1.hasAttribute("disabled")).toBe(false);
    act(() => {
      navS1.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonAuditionStop).toHaveBeenCalledWith(IDENTITY, "s0_opening");
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s1", "review");
    const stopIndex = api.lessonAuditionStop.mock.calls.findIndex((call) => call[1] === "s0_opening");
    const enterIndex = api.lessonEnterStep.mock.calls.findIndex((call) => call[1] === "s1");
    expect(stopIndex).toBeGreaterThanOrEqual(0);
    expect(enterIndex).toBeGreaterThanOrEqual(0);
    expect(api.lessonAuditionStop.mock.invocationCallOrder[stopIndex]).toBeLessThan(
      api.lessonEnterStep.mock.invocationCallOrder[enterIndex]
    );
  });
});

// 532 E-2 真栈手测缺陷回归：进入 s19 versions 相位后，versions/status 只能拉
// 一次（identity 对象字面量每帧新建 → effect 依赖抖动 → 真栈 8 秒 742 次请求，
// 面板被拖死）。无关 state 变化的重渲染也不得再触发。
// FIX-S19-YUE2-SINGLE-1（2026-12-05 用户裁定）：S19 从 A/B 两版+偏好改为
// 「生成一条 YuE2 成曲」——本组锁：单版 ready=一条试听 + 我听过了；生成中
// 可取消；失败如实+重试；DOM 不再出现 A/B、偏好、两版字样。
describe("LessonPanel S19 单版 YuE2（FIX-S19-YUE2-SINGLE-1）", () => {
  const VERSIONS_ID = "s19_versions";

  function versionsStep(): StepView {
    return stepView({ step_id: VERSIONS_ID, kind: "final_versions", title: "听 YuE2 生成的一版", phase: "versions" });
  }

  function readyStatus() {
    return {
      ok: true,
      exists: true,
      ready: true,
      seq: 1,
      fingerprint: "fp-1",
      source_fresh: true,
      version: {
        state: "ready",
        non_silent: true,
        duration_seconds: 81,
        sha256: "aa",
        audio_file_path: "D:/e2e-mock/versions/yue2.wav",
        rendered_at: "2026-12-05T22:00:00Z",
        timbre: { kind: "yue2_generated", preset_id: "yue-local", preset_name: "YuE2 · 学员八小节" }
      }
    };
  }

  function emptyStatus(extra: Record<string, unknown> = {}) {
    return { ok: true, exists: false, ready: false, seq: 0, fingerprint: "", source_fresh: true, ...extra };
  }

  async function enterVersions(statusSequence: unknown[]): Promise<{ container: HTMLElement }> {
    const step = versionsStep();
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary(VERSIONS_ID, [step]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step });
    if (statusSequence.length === 1) {
      api.lessonVersionsStatus.mockResolvedValue(statusSequence[0]);
    } else {
      api.lessonVersionsStatus.mockReset();
      for (const reply of statusSequence) api.lessonVersionsStatus.mockResolvedValueOnce(reply);
    }
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLElement;
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    return pair;
  }

  it("status 只拉一次；ready=一条 YuE2 试听 + 「我听过了」（无 A/B/偏好/两版字样）", async () => {
    const pair = await enterVersions([readyStatus()]);
    expect(api.lessonVersionsStatus).toHaveBeenCalledTimes(1);

    // 无关重渲染（快照回看开关）不重拉 status（532 E-2 教训）。
    api.lessonSnapshots.mockResolvedValue({ ok: true, exists: true, items: [] });
    const snapshotsButton = Array.from(pair.container.querySelectorAll("[data-lesson-panel] button")).find((button) =>
      (button.textContent || "").includes("快照回看")
    ) as HTMLButtonElement | undefined;
    if (snapshotsButton) {
      act(() => {
        snapshotsButton.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      });
      await flush(4);
    }
    expect(api.lessonVersionsStatus).toHaveBeenCalledTimes(1);

    const card = pair.container.querySelector("[data-lesson-versions]");
    expect(card).not.toBeNull();
    expect(pair.container.querySelectorAll("[data-lesson-version]")).toHaveLength(1);
    expect(pair.container.querySelector("[data-lesson-version='single']")?.getAttribute("data-lesson-version-ready")).toBe("true");
    expect(pair.container.querySelector("[data-lesson-version='a']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-version='b']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-version-audition='single']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-preference]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-preference-recorded]")).toBeNull();
    const text = card!.textContent ?? "";
    expect(text).not.toContain("版本 A");
    expect(text).not.toContain("版本 B");
    expect(text).not.toContain("偏好");
    expect(text).not.toContain("两版");
    expect(text).toContain("YuE2");
    expect(pair.container.querySelector("[data-lesson-version-meta]")?.textContent).toContain("81 秒");

    // 「我听过了」= POST preference preferred="listened" → 服务端进 s20。
    const closing = stepView({ step_id: "s20_closing", kind: "closing", title: "收局", phase: "" });
    api.lessonPreference.mockResolvedValue({
      ok: true,
      record: { step_id: VERSIONS_ID, kind: "final_versions", result: "passed", preference: "listened", cycle_attempt: 1, submission_count: 1 },
      next_step: closing
    });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: closing });
    act(() => {
      (pair.container.querySelector("[data-lesson-versions-listened]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonPreference).toHaveBeenCalledWith(IDENTITY, "listened");
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s20_closing", "work");
  });

  it("生成中（同步在飞）→ 显示进度且可取消；取消以 versions_cancelled 收口（不算失败、可重新生成）", async () => {
    let resolvePrepare: (value: unknown) => void = () => {};
    const pair = await enterVersions([
      emptyStatus(),
      emptyStatus({ last_error: { code: "versions_cancelled", message: "已取消" } })
    ]);
    api.lessonVersionsPrepare.mockImplementation(() => new Promise((resolve) => { resolvePrepare = resolve; }));
    api.lessonVersionsCancel.mockResolvedValue({ ok: true, cancelled: true });

    const generate = pair.container.querySelector("[data-lesson-versions-generate]") as HTMLElement;
    expect(generate).not.toBeNull();
    act(() => {
      generate.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(4);
    expect(pair.container.querySelector("[data-lesson-versions-generating]")).not.toBeNull();
    const cancel = pair.container.querySelector("[data-lesson-versions-cancel]") as HTMLButtonElement;
    expect(cancel).not.toBeNull();
    expect(cancel.disabled).toBe(false); // busy 期取消必须可点
    act(() => {
      cancel.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(4);
    expect(api.lessonVersionsCancel).toHaveBeenCalledWith(IDENTITY);

    await act(async () => {
      resolvePrepare({ ok: false, error: { code: "versions_cancelled", message: "已取消" } });
      await Promise.resolve();
      await Promise.resolve();
    });
    await flush(6);
    expect(pair.container.querySelector("[data-lesson-versions-error]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-versions-cancelled]")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-versions-generate]")).not.toBeNull();
  });

  it("生成失败如实披露 + 重试；重试成功后只出一条 YuE2 可听（不出现 A/B）", async () => {
    const pair = await enterVersions([
      emptyStatus(),
      emptyStatus({ last_error: { code: "yue_engine_unavailable", message: "YuE2 未启动/不可达" } }),
      readyStatus()
    ]);
    api.lessonVersionsPrepare
      .mockResolvedValueOnce({ ok: false, error: { code: "yue_engine_unavailable", message: "YuE2 未启动/不可达" } })
      .mockResolvedValueOnce({ ok: true, reused: false, seq: 1, fingerprint: "fp-1", version: readyStatus().version });

    act(() => {
      (pair.container.querySelector("[data-lesson-versions-generate]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const error = pair.container.querySelector("[data-lesson-versions-error]");
    expect(error?.getAttribute("data-lesson-versions-error")).toBe("yue_engine_unavailable");
    expect(error?.textContent).toContain("YuE2 未启动/不可达");
    const retry = pair.container.querySelector("[data-lesson-versions-generate]") as HTMLElement;
    expect(retry.textContent).toContain("重试生成");

    act(() => {
      retry.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(10);
    expect(pair.container.querySelector("[data-lesson-versions-error]")).toBeNull();
    expect(pair.container.querySelectorAll("[data-lesson-version]")).toHaveLength(1);
    expect(pair.container.querySelector("[data-lesson-version-audition='single']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-version='a']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-version='b']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-versions-listened]")).not.toBeNull();
  });

  it("source_empty：生成按钮置灰 + 可见原因（Go message + 去答题三写八小节）", async () => {
    const pair = await enterVersions([
      emptyStatus(),
      emptyStatus({ last_error: { code: "versions_source_empty", message: "答题三窗口为空——没有可生成的成曲内容" } })
    ]);
    api.lessonVersionsPrepare.mockResolvedValueOnce({
      ok: false,
      error: { code: "versions_source_empty", message: "答题三窗口为空——没有可生成的成曲内容" }
    });
    act(() => {
      (pair.container.querySelector("[data-lesson-versions-generate]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const retry = pair.container.querySelector("[data-lesson-versions-generate]") as HTMLButtonElement;
    expect(retry).not.toBeNull();
    expect(retry.textContent).toContain("重试生成");
    expect(retry.disabled).toBe(true);
    const reason = pair.container.querySelector("[data-lesson-versions-disabled-reason]");
    expect(reason?.getAttribute("data-lesson-versions-disabled-reason")).toBe("source_empty");
    expect(reason?.textContent).toContain("答题三窗口为空");
    expect(reason?.textContent).toContain("答题三");
    expect(reason?.textContent).toContain("去写答题三");
    expect(reason?.textContent).toContain("写满八小节");
  });
});

// 532 用户段缺陷回归：回顾模式点开 done 步骤后，动作按钮必须禁用——否则
// 「继续」会打到当前 active 步（例如 closing）并显示 invalid_input 报错。
describe("LessonPanel 回顾模式（532 E-2 回归）", () => {
  it("回顾打开开场讲解：continue 禁用（不再向引擎发错请求）", async () => {
    const activeStep = stepView({ step_id: "s19_versions", kind: "final_versions", phase: "versions", title: "成曲两版比较" });
    const reviewStep = stepView({ step_id: "s0_opening", kind: "opening", state: "done", phase: "teach", title: "开场讲解" });
    const navStep = stepView({ step_id: "s0_opening", kind: "opening", state: "done", phase: "teach", title: "开场讲解" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s19_versions", [navStep, activeStep]), preset: null });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string) =>
      stepID === "s0_opening" ? { ok: true, mode: "review", step: reviewStep } : { ok: true, mode: "work", step: activeStep }
    );
    api.lessonVersionsStatus.mockResolvedValue({ ok: true, exists: true, ready: true, seq: 1, fingerprint: "fp", versions: {} });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const nav = Array.from(pair.container.querySelectorAll("[data-lesson-step-nav] button")).find((button) =>
      (button.textContent || "").includes("开场讲解")
    ) as HTMLButtonElement | undefined;
    expect(nav).toBeTruthy();
    act(() => {
      nav!.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(6);
    const continueButton = pair.container.querySelector("[data-lesson-continue]") as HTMLButtonElement | null;
    expect(continueButton).not.toBeNull();
    expect(continueButton?.disabled).toBe(true);
  });
});

// 532 用户段第三轮回归：未到达（pending）步骤不可进入——此前以 review 打开会让
// 「开始作答/提交」呈现为灰色死按钮，用户误以为功能坏了。
describe("LessonPanel pending 步（532 E-2 回归）", () => {
  it("pending 步骤导航按钮禁用（不再以 review 打开）", async () => {
    const activeStep = stepView({ step_id: "s1", kind: "knowledge", state: "active", phase: "main", title: "知识点 1：同音反复" });
    const pendingStep = stepView({ step_id: "s2", kind: "knowledge", state: "pending", phase: "teach", title: "知识点 2：级进" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s1", [activeStep, pendingStep]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: activeStep });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const pendingButton = pair.container.querySelector("[data-lesson-step-item='s2']") as HTMLButtonElement | null;
    expect(pendingButton).not.toBeNull();
    expect(pendingButton?.disabled).toBe(true);
    expect(pendingButton?.getAttribute("title") || "").toContain("未到本步");
  });
});

// 532 P3b：乐局文档 teach 讲稿块渲染（要点/正文/听点/谱例/试听/易错/口吻提示）。
describe("LessonPanel teach 讲稿块（532 P3b 回归）", () => {
  it("teach 载荷带讲稿字段时逐项渲染", async () => {
    const teachStep = stepView({ step_id: "s1", kind: "knowledge", state: "active", phase: "teach", title: "知识点 1：同音反复" });
    const teachPayload = {
      materials: [],
      points: ["要点一", "要点二", "要点三"],
      text: "这一段是同音反复：音高不变，变化的只有节奏。",
      score: { ref: "pitch-repeat-v2", bars: [1, 4] },
      audition: [{ ref: "pitch-repeat-v2", bars: [1, 4], listen_for: "听音高", audio_file_path: "D:/tmp/material.wav" }],
      listening_focus: "听开头四个音的高度",
      common_mistakes: ["把节奏变化误听成音高变化"],
      check_question: "要不要来一道小测验？"
    };
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s1", [teachStep]), preset: null });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: teachStep, teach: teachPayload });
    api.lessonMaterialScore.mockResolvedValue({
      ok: true,
      ref: "pitch-repeat-v2",
      bars: [1, 4],
      notes: [{ start_beats: 0, duration_beats: 0.5, pitch: 72 }],
      window_start_beats: 0,
      ordinal_base: 1
    });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(10);
    expect(pair.container.querySelector("[data-lesson-teach-text]")?.textContent || "").toContain("同音反复");
    expect(pair.container.querySelectorAll("[data-lesson-teach-points] li").length).toBe(3);
    expect(pair.container.querySelector("[data-lesson-teach-focus]")?.textContent || "").toContain("高度");
    expect(pair.container.querySelector("[data-lesson-teach-score='pitch-repeat-v2']")).not.toBeNull();
    expect(pair.container.querySelectorAll("[data-lesson-teach-audition] [data-material-audition]").length).toBeGreaterThan(0);
    expect(pair.container.querySelector("[data-lesson-teach-mistakes]")?.textContent || "").toContain("误听");
    expect(pair.container.querySelector("[data-lesson-teach-check]")?.textContent || "").toContain("测验");
  });
});

// 533-D4：「重做」展前最小修复回归。根因 1（redo 被 steps.tsx 的 mode!=="work"
// 误判为只读）、根因 2（redo 回执不带讲稿卡/题目）、根因 3（课中点重做被引擎守卫
// 拒收却仍可点）。只读判定已收窄为 mode==="review"：本组走默认面板（chrome 缺省
// =full）；嵌入形态（chrome="none"）由上方 534-D6B1 组保证零回归——两种渲染共用
// 同一套 steps.tsx 组件，判定收窄后 full/none 同步生效。
describe("LessonPanel 重做模式（533-D4）", () => {
  const PRACTICE_ID = "s13_form_free_curve";
  const practiceDone = stepView({ step_id: PRACTICE_ID, kind: "practice1_form", title: "实践一·自由曲线", state: "done", phase: "rhythm" });
  const completedSession = {
    lesson_id: "music-creation-unit2",
    project_uuid: IDENTITY.projectUUID,
    completed: true,
    steps: [stepView({ step_id: "s0_opening", kind: "opening", state: "done", title: "开场" }), practiceDone]
  };

  it("completed=false（课中）：重做按钮禁用且带提示 title；步骤名回看仍可点", async () => {
    const activeStep = stepView({ step_id: "s1", kind: "knowledge", state: "active", phase: "main", title: "知识点 1：同音反复" });
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary("s1", [stepView({ step_id: "s0_opening", kind: "opening", state: "done", title: "开场" }), activeStep]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: activeStep, payload: choicePayload });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const redo = pair.container.querySelector("[data-lesson-redo='s0_opening']") as HTMLButtonElement;
    expect(redo).not.toBeNull();
    expect(redo.disabled).toBe(true);
    expect(redo.getAttribute("title")).toBe("结课后可重做；课中可点步骤名回看");
    // 锚点保留：课中回看仍走步骤名（review），不依赖重做钮。
    const nav = pair.container.querySelector("[data-lesson-step-item='s0_opening']") as HTMLButtonElement;
    expect(nav).not.toBeNull();
    expect(nav.disabled).toBe(false);
  });

  it("收局（E9 保存成功）后同一面板会话内重做钮即放开（不再停在课中灰态）", async () => {
    const closingStep = stepView({ step_id: "s20_closing", kind: "closing", state: "active", title: "收局" });
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary("s20_closing", [
        stepView({ step_id: "s0_opening", kind: "opening", state: "done", title: "开场" }),
        stepView({ step_id: "s1", kind: "knowledge", state: "done", title: "知识点 1" }),
        closingStep
      ]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: closingStep });
    api.lessonClose.mockResolvedValue({ ok: true, lesson_saved: true, summary: null });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const before = pair.container.querySelector("[data-lesson-redo='s0_opening']") as HTMLButtonElement;
    expect(before.disabled).toBe(true);
    act(() => {
      (pair.container.querySelector("[data-lesson-close]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonClose).toHaveBeenCalledWith(IDENTITY, "");
    const after = pair.container.querySelector("[data-lesson-redo='s0_opening']") as HTMLButtonElement;
    expect(after).not.toBeNull();
    expect(after.disabled).toBe(false);
    expect(after.getAttribute("title")).toBeNull();
  });

  it("completed=true（结课）：重做钮可点；redo 打开实践步编辑/提交可用（不再被当只读），非 knowledge 讲稿卡照常挂", async () => {
    const teachPayload = { materials: [], text: "重做讲解：这一句再走一遍。", points: ["要点一"] };
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: completedSession, preset: null });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: string) =>
      stepID === PRACTICE_ID
        ? { ok: true, mode, step: { ...practiceDone, state: "active" as const }, teach: mode === "redo" ? teachPayload : undefined }
        : { ok: true, mode, step: practiceDone }
    );
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const redo = pair.container.querySelector(`[data-lesson-redo='${PRACTICE_ID}']`) as HTMLButtonElement;
    expect(redo).not.toBeNull();
    expect(redo.disabled).toBe(false); // 结课后维持 busy 门控（此刻 busy=false）
    expect(redo.getAttribute("title")).toBeNull();
    act(() => {
      redo.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, PRACTICE_ID, "redo");
    const explanation = pair.container.querySelector("[data-lesson-explanation]") as HTMLInputElement;
    expect(explanation).not.toBeNull();
    expect(explanation.disabled).toBe(false);
    const submit = pair.container.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLButtonElement;
    expect(submit).not.toBeNull();
    expect(submit.disabled).toBe(false);
    expect(pair.container.querySelector("[data-lesson-review-badge]")).toBeNull();
    // 根因 2：非 knowledge 步的讲稿卡（面板渲染路径）在 redo 回执中照常呈现。
    expect(pair.container.querySelector("[data-lesson-teach-text]")?.textContent || "").toContain("重做讲解");
  });

  it("review 打开同一步仍只读（提交/说明禁用 + 回顾徽标在场）", async () => {
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: completedSession, preset: null });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, _stepID: string, mode: string) => ({ ok: true, mode, step: practiceDone }));
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const nav = pair.container.querySelector(`[data-lesson-step-item='${PRACTICE_ID}']`) as HTMLButtonElement;
    act(() => {
      nav.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, PRACTICE_ID, "review");
    const explanation = pair.container.querySelector("[data-lesson-explanation]") as HTMLInputElement;
    expect(explanation.disabled).toBe(true);
    const submit = pair.container.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
    expect(pair.container.querySelector("[data-lesson-review-badge]")).not.toBeNull();
  });

  it("redo 打开 knowledge 步（teach 相）：讲稿卡在场（根因 2）且「继续」可点；题目不出（P5）", async () => {
    const teachPayload = { materials: [], text: "重做讲解：同音反复再听一遍。", points: ["要点一"] };
    const sessionWithS1 = {
      ...completedSession,
      steps: [
        stepView({ step_id: "s0_opening", kind: "opening", state: "done", title: "开场" }),
        stepView({ step_id: "s1", kind: "knowledge", state: "done", title: "知识点 1：同音反复", phase: "teach" })
      ]
    };
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: sessionWithS1, preset: null });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: string) =>
      stepID === "s1"
        ? { ok: true, mode, step: stepView({ step_id: "s1", kind: "knowledge", state: "active", phase: "teach", title: "知识点 1：同音反复" }), teach: teachPayload }
        : { ok: true, mode, step: practiceDone }
    );
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const redo = pair.container.querySelector("[data-lesson-redo='s1']") as HTMLButtonElement;
    expect(redo).not.toBeNull();
    expect(redo.disabled).toBe(false);
    act(() => {
      redo.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s1", "redo");
    expect(pair.container.querySelector("[data-lesson-step-kind='knowledge'][data-lesson-step-phase='teach']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-teach-text]")?.textContent || "").toContain("重做讲解");
    const continueButton = pair.container.querySelector("[data-lesson-step-kind='knowledge'] [data-lesson-continue]") as HTMLButtonElement;
    expect(continueButton).not.toBeNull();
    expect(continueButton.disabled).toBe(false);
    // P5：teach 相 redo 回执不带题目载荷——题目/提交面不得出现。
    expect(pair.container.querySelector("[data-lesson-question-type]")).toBeNull();
  });
});

// LESSON-PANEL-SYNC-1：外部相位对齐（只读 3s 轮询）。agent 在对话里经
// lesson.* 工具推进后，服务端 active 步/相位已变而本地 reducer 仍停在旧相位；
// 面板靠只读 GET /agent/lesson/state 发现差异，再走既有 enterStep(work) 重拉。
// 全程 fake timers：宽限 tick / 退避 tick 都是可数的节拍。
describe("LessonPanel 外部相位对齐（LESSON-PANEL-SYNC-1）", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: false,
      session: summary("s1", [stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "teach" })]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({
      ok: true,
      mode: "work",
      step: stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "teach" })
    });
  });

  afterEach(() => {
    // 先按 fake timers 在场时卸载（interval 清理走 fake clearInterval），再还原真计时器。
    for (const pair of mounted) {
      act(() => {
        pair.root.unmount();
      });
      pair.container.remove();
    }
    mounted = [];
    vi.useRealTimers();
  });

  async function advance(ms: number) {
    await act(async () => {
      await vi.advanceTimersByTimeAsync(ms);
    });
  }

  async function enterPanel(): Promise<{ root: Root; container: HTMLElement }> {
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    const enter = pair.container.querySelector("[data-lesson-enter]") as HTMLButtonElement;
    expect(enter.disabled).toBe(false);
    act(() => {
      enter.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(pair.container.querySelector("[data-lesson-panel][data-lesson-phase='ready']")).not.toBeNull();
    return pair;
  }

  it("外部推进到新步：3s 轮询发现 active 步变化→既有 enterStep(work) 刷新一次", async () => {
    const pair = await enterPanel();
    const baseline = api.lessonState.mock.calls.length;
    expect(pair.container.querySelector("[data-lesson-step-stage]")?.getAttribute("data-lesson-step-phase")).toBe("teach");
    // agent 在对话里推进：服务端 active 步变成 s2 main（本地仍停在 s1 teach）。
    api.lessonState.mockResolvedValue({
      ok: true,
      exists: true,
      state: serverState([{ step_id: "s2", kind: "knowledge", state: "active", phase: "main", attempt: 0 }])
    });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string) =>
      stepID === "s2"
        ? {
            ok: true,
            mode: "work",
            step: stepView({ step_id: "s2", kind: "knowledge", title: "级进", state: "active", phase: "main" }),
            payload: choicePayload
          }
        : { ok: true, mode: "work", step: stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "teach" }) }
    );

    await advance(POLL_INTERVAL_MS); // 进入动作的宽限 tick：不轮询
    expect(api.lessonState.mock.calls.length).toBe(baseline);
    await advance(POLL_INTERVAL_MS); // 首次对齐轮询
    expect(api.lessonState.mock.calls.length).toBe(baseline + 1);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s2", "work");
    expect(pair.container.querySelector("[data-lesson-question-type='choice_listen']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-step-stage]")?.getAttribute("data-lesson-step-phase")).toBe("main");

    const refreshed = api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s2").length;
    expect(refreshed).toBe(1);
    await advance(POLL_INTERVAL_MS * 4); // 已对齐：不再重进（不抖动）
    expect(api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s2").length).toBe(1);
  });

  it("外部相位变化（同一步 teach→main）：重进同一步 work 取权威 StepView", async () => {
    const pair = await enterPanel();
    const entryCalls = api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s1").length;
    api.lessonState.mockResolvedValue({
      ok: true,
      exists: true,
      state: serverState([{ step_id: "s1", kind: "knowledge", state: "active", phase: "main", attempt: 0 }])
    });
    api.lessonEnterStep.mockResolvedValue({
      ok: true,
      mode: "work",
      step: stepView({ step_id: "s1", kind: "knowledge", title: "同音反复", phase: "main" }),
      payload: choicePayload
    });

    await advance(POLL_INTERVAL_MS * 2);
    expect(api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s1").length).toBe(entryCalls + 1);
    expect(pair.container.querySelector("[data-lesson-question-type='choice_listen']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-step-stage]")?.getAttribute("data-lesson-step-phase")).toBe("main");
  });

  it("busy（本地动作在飞）时不轮询覆盖本地状态", async () => {
    const pair = await enterPanel();
    const baseline = api.lessonState.mock.calls.length;
    let release: (value: unknown) => void = () => {};
    api.lessonContinue.mockImplementation(
      () =>
        new Promise((resolve) => {
          release = resolve;
        })
    );
    api.lessonState.mockResolvedValue({
      ok: true,
      exists: true,
      state: serverState([{ step_id: "s2", kind: "knowledge", state: "active", phase: "main", attempt: 0 }])
    });
    act(() => {
      (pair.container.querySelector("[data-lesson-continue]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(4);
    expect((pair.container.querySelector("[data-lesson-continue]") as HTMLButtonElement).disabled).toBe(true); // busy 已生效
    await advance(POLL_INTERVAL_MS * 3);
    expect(api.lessonState.mock.calls.length).toBe(baseline);
    expect(api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s2")).toHaveLength(0);
    release({ ok: true, transition: "soft_review_recorded", student_choice: "keep_opinion" });
    await flush(6);
  });

  it("轮询失败静默退避：不弹错，且下一轮延后（不连发）", async () => {
    const pair = await enterPanel();
    const baseline = api.lessonState.mock.calls.length;
    api.lessonState.mockRejectedValue(new Error("ECONNREFUSED"));

    await advance(POLL_INTERVAL_MS); // 宽限 tick
    expect(api.lessonState.mock.calls.length).toBe(baseline);
    await advance(POLL_INTERVAL_MS); // 第一次失败
    expect(api.lessonState.mock.calls.length).toBe(baseline + 1);
    await advance(POLL_INTERVAL_MS); // 退避：跳过 1 个 tick
    expect(api.lessonState.mock.calls.length).toBe(baseline + 1);
    await advance(POLL_INTERVAL_MS); // 退避结束再试
    expect(api.lessonState.mock.calls.length).toBe(baseline + 2);
    expect(pair.container.querySelector("[data-lesson-error]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-panel][data-lesson-phase='ready']")).not.toBeNull();
  });

  it("卸载清理 timer：卸载后不再轮询/刷新", async () => {
    const pair = await enterPanel();
    const baseline = api.lessonState.mock.calls.length;
    api.lessonState.mockResolvedValue({
      ok: true,
      exists: true,
      state: serverState([{ step_id: "s2", kind: "knowledge", state: "active", phase: "main", attempt: 0 }])
    });
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
    mounted = mounted.filter((item) => item !== pair);
    await advance(POLL_INTERVAL_MS * 5);
    expect(api.lessonState.mock.calls.length).toBe(baseline);
    expect(api.lessonEnterStep.mock.calls.filter((call) => call[1] === "s2")).toHaveLength(0);
  });
});

function serverState(steps: SessionState["steps"]): SessionState {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: "music-creation-unit2",
    project_uuid: IDENTITY.projectUUID,
    conversation_id: "",
    steps,
    records: [],
    events: []
  };
}

// 534-D6B1：chrome 渲染壳形态（默认 "full" = 既有面板逐字不变；"none" = 会话面
// 流尾嵌入形态）。纪律：none 只隐藏 chrome（标题/入口卡/步骤导航/面板级提示），
// 当前步正文与动作（实践编辑器/提交）必须照常在场可交互；引擎与状态逻辑零改动。
describe("LessonPanel chrome 形态（534-D6B1）", () => {
  const PRACTICE_ID = "s13_form_free_curve";
  const practiceStep = stepView({ step_id: PRACTICE_ID, kind: "practice1_form", title: "实践一·自由曲线", phase: "rhythm" });

  function mockPracticeLesson(): void {
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary(PRACTICE_ID, [stepView({ step_id: "s0_opening", state: "done" }), practiceStep]),
      preset: null
    });
    api.lessonEnterStep.mockResolvedValue({ ok: true, mode: "work", step: practiceStep });
    api.lessonSubmitPractice.mockResolvedValue({
      ok: true,
      outcome: "retry",
      snapshot: { snapshot_id: "snap1", seq: 1, step_id: PRACTICE_ID, phase: "rhythm", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
      judgment: { pass: false, conditions: [{ id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" }] }
    });
  }

  async function mountEmbeddedPractice(): Promise<{ root: Root; container: HTMLElement }> {
    mockPracticeLesson();
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState, chrome: "none" }));
    mounted.push(pair);
    await flush(8);
    return pair;
  }

  it("缺省 chrome（full）：既有面板 DOM 不变——入口卡/标题/步骤导航在卷，无嵌入标记", async () => {
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    expect(pair.container.querySelector("[data-lesson-entry]")).not.toBeNull();
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const panel = pair.container.querySelector("[data-lesson-panel]") as HTMLElement;
    expect(panel.getAttribute("data-lesson-phase")).toBe("ready");
    expect(panel.hasAttribute("data-lesson-panel-chrome")).toBe(false);
    expect(panel.classList.contains("lesson-panel--embedded")).toBe(false);
    expect(pair.container.querySelector("[data-lesson-header]")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-step-nav]")).not.toBeNull();
  });

  it("chrome=none：身份就绪即自动进入（无需点入口卡），标题/入口卡/步骤导航不渲染", async () => {
    const pair = await mountEmbeddedPractice();
    // 自动进入：E13→E1→E2 与默认路径同一序列，只是不再等用户点入口卡。
    expect(api.lessonEnterStep).toHaveBeenCalledWith(IDENTITY, PRACTICE_ID, "work");
    const panel = pair.container.querySelector("[data-lesson-panel]") as HTMLElement;
    expect(panel.getAttribute("data-lesson-phase")).toBe("ready");
    expect(panel.getAttribute("data-lesson-panel-chrome")).toBe("none");
    expect(panel.classList.contains("lesson-panel--embedded")).toBe(true);
    expect(pair.container.querySelector("[data-lesson-entry]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-header]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-step-nav]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-preset-notice]")).toBeNull();
    // 当前步正文与动作仍在卷。
    expect(pair.container.querySelector("[data-lesson-step-stage]")?.getAttribute("data-lesson-step-phase")).toBe("rhythm");
    expect(pair.container.querySelector("[data-lesson-step-kind='practice1_form']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-practice-editor-present='true']")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-submit-practice='rhythm']")).not.toBeNull();
  });

  it("chrome=none：实践可提交——既有 E4 路径与 mock 回执照常呈现", async () => {
    const pair = await mountEmbeddedPractice();
    act(() => {
      (pair.container.querySelector("[data-lesson-submit-practice='rhythm']") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonSubmitPractice).toHaveBeenCalledWith(IDENTITY, "rhythm", "", "");
    expect(pair.container.querySelector("[data-lesson-condition-pass='false']")?.textContent).toContain("7.5");
    expect(pair.container.querySelector("[data-lesson-snapshot-toast='1']")).not.toBeNull();
  });

  it("chrome=none：身份未就绪时不出入口卡（fail-honest 状态行，无禁用死钮）", async () => {
    const pair = mount(
      createElement(LessonPanel, {
        chrome: "none",
        conversationUIState: { status: "ok", project: { project_path: IDENTITY.projectPath } }
      })
    );
    mounted.push(pair);
    await flush(6);
    expect(pair.container.querySelector("[data-lesson-entry]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-enter]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-embedded-status]")?.textContent ?? "").toContain("身份未就绪");
  });
});

describe("575 PRACTICE-STEP-REBIND-1（LessonPanel 跨实践步切换）", () => {
  it("从有片段的实践步 A 通过并进入无片段的实践步 B：清旧绑定与提交说明，出新窗口占位", async () => {
    const s15 = stepView({
      step_id: "s15_form_smooth",
      kind: "practice1_form",
      title: "实践一·平缓进行（第 5–6 小节）",
      state: "active",
      phase: "pitch",
      answer_window: [16, 24]
    });
    const s16 = stepView({
      step_id: "s16_form_undulating",
      kind: "practice1_form",
      title: "实践一·跌宕起伏（第 7–8 小节）",
      state: "pending",
      phase: "rhythm",
      answer_window: [24, 32]
    });
    const uiWithClips = {
      status: "ok",
      project: { project_path: IDENTITY.projectPath },
      project_history: { project_uuid: IDENTITY.projectUUID },
      tracks: [
        {
          track_id: "t-ans1",
          name: "答题一",
          clips: [
            { id: "clip-1021", clip_id: "clip-1021", name: "bar5-6", clip_type: "midi", start_seconds: 8, end_seconds: 12, length_seconds: 4 }
          ]
        }
      ]
    };

    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary("s15_form_smooth", [s15, s16]),
      preset: null
    });
    api.lessonEnterStep.mockImplementation(async (_id, stepID: string) => {
      if (stepID === "s16_form_undulating") {
        return { ok: true, mode: "work", step: { ...s16, state: "active" } };
      }
      return { ok: true, mode: "work", step: s15 };
    });
    api.lessonAnswerClip.mockImplementation(async (_id, stepID: string) => {
      if (stepID === "s15_form_smooth") {
        return { ok: true, step_id: stepID, found: true, clip_id: "clip-1021", track_id: "t-ans1" };
      }
      return { ok: true, step_id: stepID, found: false };
    });
    api.lessonSubmitPractice.mockResolvedValue({
      ok: true,
      outcome: "node_done",
      next_step: { ...s16, state: "active" }
    });

    const pair = mount(createElement(LessonPanel, { conversationUIState: uiWithClips as never, chrome: "none" }));
    mounted.push(pair);
    await flush(10);

    // 步 A（s15）绑定 clip-1021
    expect(pair.container.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id")).toBe("clip-1021");

    // 填写提交说明
    const explInput = pair.container.querySelector("[data-lesson-explanation]") as HTMLInputElement;
    expect(explInput).not.toBeNull();
    act(() => {
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set;
      setter?.call(explInput, "第三道说明");
      explInput.dispatchEvent(new Event("input", { bubbles: true }));
    });
    expect(explInput.value).toBe("第三道说明");

    // 提交通过 → 点「进入下一题」进入 s16
    act(() => {
      (pair.container.querySelector("[data-lesson-submit-practice='pitch']") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const nextBtn = pair.container.querySelector("[data-lesson-next-step]") as HTMLElement;
    expect(nextBtn).not.toBeNull();
    act(() => {
      nextBtn.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(10);

    // 步 B（s16，窗口 24–32 无片段）：不再绑定 clip-1021，出现新建占位，且说明已清空
    expect(pair.container.querySelector("[data-score-root]")).toBeNull();
    const newClipBtn = pair.container.querySelector("[data-lesson-new-clip]") as HTMLElement;
    expect(newClipBtn).not.toBeNull();
    expect(newClipBtn.textContent).toContain("第 7–8 小节"); // 563：窗口 [24,32) 4/4 = 第 7–8 小节（1 基，与题面同单位）
    const explAfter = pair.container.querySelector("[data-lesson-explanation]") as HTMLInputElement;
    expect(explAfter.value).toBe("");
  });
});

// FIX-PRACTICE-UI-2（2026-12-05 用户手测 / 第三轮诊断 §5）：「切分步看到前长后短
// 3 音」的可信机制——LessonPanel 的 <KnowledgeStep> 缺 key，跨知识点步复用同一实例，
// 而 ScoreCardView 换材料时只清 error 不清旧 model。本组按用户路径 s5 前长后短 →
// s7 切分：切步后 data-lesson-score-card 必须等于当前步的 teach.score.ref；旧 ref
// 的谱卡/音数不得残留（新材料在飞期间也只出 loading）。
describe("FIX-PRACTICE-UI-2 跨步谱卡不残留（s5 前长后短 → s7 切分）", () => {
  function knowledgeStep(stepID: string, title: string, state: StepView["state"]): StepView {
    return stepView({ step_id: stepID, kind: "knowledge", title, state, phase: "teach" });
  }

  function teachOf(ref: string): TeachPayload {
    return { materials: [], text: `讲解 ${ref}`, score: { ref, bars: [1, 1] } };
  }

  function scoreReceipt(ref: string, pitches: number[]) {
    return {
      ok: true,
      ref,
      bars: [1, 1],
      notes: pitches.map((pitch, index) => ({ start_beats: index, duration_beats: 1, pitch })),
      window_start_beats: 0,
      ordinal_base: 1,
      time_signature: { numerator: 4, denominator: 4 }
    };
  }

  it("切到 s7 后谱卡 ref = rhythm-syncopation；旧 rhythm-long-short-v2 的谱面/音数不残留（在飞时也只出 loading）", async () => {
    const s5 = knowledgeStep("s5_long_short", "知识点 5：前长后短", "active");
    const s6 = knowledgeStep("s6_short_long", "知识点 6：前短后长", "done");
    const s7 = knowledgeStep("s7_syncopation", "知识点 7：切分", "done");
    api.lessonStart.mockResolvedValue({
      ok: true,
      resumed: true,
      session: summary("s5_long_short", [s5, s6, s7]),
      preset: null
    });
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string) => {
      if (stepID === "s7_syncopation") {
        return { ok: true, mode: "review", step: s7, teach: teachOf("rhythm-syncopation") };
      }
      return { ok: true, mode: "work", step: s5, teach: teachOf("rhythm-long-short-v2") };
    });
    // s5 图谱立即到；s7 切分的读数先挂起——专门验证「在飞期间不得显示旧谱面」。
    let resolveSyncopation: (value: unknown) => void = () => {};
    api.lessonMaterialScore.mockImplementation((_identity: unknown, ref: string) => {
      if (ref === "rhythm-long-short-v2") return Promise.resolve(scoreReceipt(ref, [60, 64, 67]));
      return new Promise((resolve) => {
        resolveSyncopation = resolve;
      });
    });

    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(4);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);

    // s5：讲稿谱卡 = 前长后短 3 音。
    expect(api.lessonEnterStep).toHaveBeenCalledWith(IDENTITY, "s5_long_short", "work");
    expect(pair.container.querySelector("[data-lesson-teach-score]")?.getAttribute("data-lesson-teach-score")).toBe("rhythm-long-short-v2");
    const initialCard = pair.container.querySelector("[data-lesson-score-card]");
    expect(initialCard?.getAttribute("data-lesson-score-card")).toBe("rhythm-long-short-v2");
    expect(pair.container.querySelector("[data-lesson-score-notes]")?.getAttribute("data-lesson-score-notes")).toBe("3 音");

    // 切到 s7（导航里 done 步可点 → review 进入）。
    const navS7 = pair.container.querySelector("[data-lesson-step-item='s7_syncopation']") as HTMLElement | null;
    expect(navS7).not.toBeNull();
    expect(navS7!.hasAttribute("disabled")).toBe(false);
    act(() => {
      navS7!.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s7_syncopation", "review");
    expect(pair.container.querySelector("[data-lesson-teach-score]")?.getAttribute("data-lesson-teach-score")).toBe("rhythm-syncopation");
    // 断言面：卡已经是当前步的 ref（loading 也带 ref），旧 ref / 旧音数不得在卷。
    const loadingCard = pair.container.querySelector("[data-lesson-score-card]");
    expect(loadingCard?.getAttribute("data-lesson-score-card")).toBe("rhythm-syncopation");
    expect(loadingCard?.getAttribute("data-lesson-score-loading")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-notes]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).toBeNull();
    expect(pair.container.textContent).not.toContain("rhythm-long-short-v2");
    expect(pair.container.textContent).not.toContain("3 音");

    // s7 读数到 → 新谱卡（2 音），旧谱卡仍不出现。
    await act(async () => {
      resolveSyncopation(scoreReceipt("rhythm-syncopation", [62, 66]));
      await Promise.resolve();
      await Promise.resolve();
    });
    await flush(4);
    const finalCard = pair.container.querySelector("[data-lesson-score-card]");
    expect(finalCard?.getAttribute("data-lesson-score-card")).toBe("rhythm-syncopation");
    expect(pair.container.querySelector("[data-lesson-score-notes]")?.getAttribute("data-lesson-score-notes")).toBe("2 音");
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-loading]")).toBeNull();
  });
});

// FIX-LESSON-REVIEW-ENTRY-1（2026-12-06 用户裁定 B）：completed/review 的步面板
// 直接给「重做本环节」——二次确认后走既有 E2 enter_step mode=redo（不绕轨迹条）。
describe("FIX-LESSON-REVIEW-ENTRY-1 review 步面板重做", () => {
  it("回顾知识点：重做本环节 → 确认文案 → enter_step redo（当前可编辑步不显示重做）", async () => {
    const opening = stepView({ step_id: "s0_opening", kind: "opening", title: "开场", state: "done", phase: "teach" });
    const s1 = stepView({ step_id: "s1", kind: "knowledge", title: "知识点 1", state: "done", phase: "teach" });
    const s2 = stepView({ step_id: "s2", kind: "knowledge", title: "知识点 2", state: "active", phase: "teach" });
    api.lessonStart.mockResolvedValue({ ok: true, resumed: true, session: summary("s2", [opening, s1, s2]), preset: null });
    const teach = { materials: [], text: "讲稿：同音反复。" };
    api.lessonEnterStep.mockImplementation(async (_identity: unknown, stepID: string, mode: "work" | "review" | "redo") => {
      if (stepID === "s1") return { ok: true, mode, step: s1, teach };
      if (stepID === "s2") return { ok: true, mode: "work", step: s2, teach };
      return { ok: true, mode: "work", step: opening, teach };
    });
    const pair = mount(createElement(LessonPanel, { conversationUIState: uiState }));
    mounted.push(pair);
    await flush(6);
    act(() => {
      (pair.container.querySelector("[data-lesson-enter]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    // 当前可编辑知识点（s2）没有重做按钮。
    expect(pair.container.querySelector("[data-lesson-step-redo]")).toBeNull();
    // 导航打开 done 步 s1 → review → 出现「重做本环节」。
    const navS1 = pair.container.querySelector("[data-lesson-step-item='s1']") as HTMLElement;
    expect(navS1).not.toBeNull();
    act(() => {
      navS1.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    const redo = pair.container.querySelector("[data-lesson-step-redo]") as HTMLElement | null;
    expect(redo).not.toBeNull();
    expect(redo!.textContent).toContain("重做本环节");
    act(() => {
      redo!.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    const confirm = pair.container.querySelector("[data-lesson-step-redo-confirm]");
    expect(confirm?.textContent).toContain("重做会清掉该步完成记录");
    expect(api.lessonEnterStep).not.toHaveBeenLastCalledWith(IDENTITY, "s1", "redo");
    act(() => {
      (pair.container.querySelector("[data-lesson-step-redo-approve]") as HTMLElement).dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
    await flush(8);
    expect(api.lessonEnterStep).toHaveBeenLastCalledWith(IDENTITY, "s1", "redo");
  });
});
