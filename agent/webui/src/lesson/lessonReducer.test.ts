// 520 LESSON-PANEL-1：面板状态机纯函数单测（契约 §1 闭集事件）。
import { describe, expect, it } from "vitest";
import { emptyFeedback, initialLessonState, lessonErrorText, reduceLesson } from "./lessonReducer";
import type { AnswerReceipt, EnterReceipt, PracticeReceipt } from "./types";

const stepView = (overrides: Partial<EnterReceipt["step"]> = {}) => ({
  step_id: "s1",
  kind: "knowledge" as const,
  title: "同音反复",
  state: "active" as const,
  phase: "main" as const,
  attempt: 0,
  click_enabled: false,
  ...overrides
});

const enterReceipt = (overrides: Partial<EnterReceipt> = {}): EnterReceipt => ({
  ok: true,
  mode: "work",
  step: stepView(),
  payload: {
    question_id: "q1",
    knowledge_point: "s1",
    type: "choice_listen",
    prompt: "这段主题使用了哪种手法？",
    options: { A: "级进", B: "同音反复" },
    materials: [{ ref: "mat1", bars: [1, 2], listen_gate: "", segment_note_count: 5 }],
    answer: "B",
    click_ordinals: [],
    phrase_only: true
  },
  ...overrides
});

describe("lessonReducer（520 契约 §1 状态面）", () => {
  it("stepEntered：进入 work 步清空反馈、保存载荷；review 保留反馈面", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "sessionLoaded", session: { lesson_id: "l", project_uuid: "p", completed: false, steps: [stepView()] }, resumed: false, restoreReport: null, presetNotice: null, preset: null });
    state = reduceLesson(state, { type: "feedbackPatched", patch: { hint: "再听一遍起点" } });
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    expect(state.step?.payload?.question_id).toBe("q1");
    expect(state.step?.presetApplied).toBe(false);
    expect(state.feedback.hint).toBeNull();

    state = reduceLesson(state, { type: "feedbackPatched", patch: { hint: "再听一遍起点" } });
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt({ mode: "review" }), presetNotice: null });
    expect(state.feedback.hint).toBe("再听一遍起点");
  });

  it("stepEntered：redo 进入清空反馈（533-D4 与 work 一致，不带上一轮旧反馈）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "sessionLoaded", session: { lesson_id: "l", project_uuid: "p", completed: true, steps: [stepView()] }, resumed: false, restoreReport: null, presetNotice: null, preset: null });
    state = reduceLesson(state, { type: "feedbackPatched", patch: { hint: "上一轮提示", doneResult: "correct" } });
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt({ mode: "redo" }), presetNotice: null });
    expect(state.step?.mode).toBe("redo");
    expect(state.feedback).toEqual(emptyFeedback);
  });

  it("closed：E9 保存成功后会话快照 completed=true（533-D4 收局即放开重做门控）；保存失败不伪造完成", () => {
    const loaded = (): ReturnType<typeof initialLessonState> =>
      reduceLesson(initialLessonState(), { type: "sessionLoaded", session: { lesson_id: "l", project_uuid: "p", completed: false, steps: [stepView()] }, resumed: false, restoreReport: null, presetNotice: null, preset: null });
    const saved = reduceLesson(loaded(), { type: "closed", lessonSaved: true });
    expect(saved.session?.completed).toBe(true);
    const failed = reduceLesson(loaded(), { type: "closed", lessonSaved: false });
    expect(failed.session?.completed).toBe(false);
  });

  it("answerResolved：hint 分支（Q4）与 correct 分支（Q3）的反馈面", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    const hintReceipt: AnswerReceipt = { ok: true, outcome: "hint", attempt: 1, hint: "数一数开头有几个相同的音" };
    state = reduceLesson(state, { type: "answerResolved", receipt: hintReceipt });
    expect(state.feedback.outcome).toBe("hint");
    expect(state.feedback.hint).toBe("数一数开头有几个相同的音");
    expect(state.feedback.doneResult).toBeNull();

    const correctReceipt: AnswerReceipt = { ok: true, outcome: "correct", result: "correct", next_step: stepView({ step_id: "s2", state: "active", phase: "teach", attempt: 0 }) };
    state = reduceLesson(state, { type: "answerResolved", receipt: correctReceipt });
    expect(state.feedback.doneResult).toBe("correct");
    expect(state.feedback.nextStep?.step_id).toBe("s2");
  });

  it("answerResolved：highlight 分支切等价题载荷（Q5）；failed 分支记 doneResult（Q6）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    const highlightReceipt: AnswerReceipt = {
      ok: true,
      outcome: "highlight",
      attempt: 2,
      highlight: { kind: "ordinals", ordinals: [1, 3] },
      equivalent: { ...enterReceipt().payload!, question_id: "q1-eq" }
    };
    state = reduceLesson(state, { type: "answerResolved", receipt: highlightReceipt });
    expect(state.feedback.highlight?.kind).toBe("ordinals");
    expect(state.step?.payload?.question_id).toBe("q1-eq");

    const failedReceipt: AnswerReceipt = { ok: true, outcome: "failed", result: "failed" };
    state = reduceLesson(state, { type: "answerResolved", receipt: failedReceipt });
    expect(state.feedback.doneResult).toBe("failed");
  });

  it("answerResolved：failed 保讲解高亮（Q6 讲解呈现）+ record 同步 StepNav done/failed 徽标（526）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, {
      type: "sessionLoaded",
      session: { lesson_id: "l", project_uuid: "p", completed: false, steps: [stepView(), stepView({ step_id: "s13_form_free_curve", kind: "practice1_form", title: "实践一", state: "pending", phase: "brief" })] },
      resumed: false,
      restoreReport: null,
      presetNotice: null,
      preset: null
    });
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    const highlightReceipt: AnswerReceipt = {
      ok: true,
      outcome: "highlight",
      attempt: 2,
      highlight: { kind: "ordinals", ordinals: [1, 3] },
      equivalent: { ...enterReceipt().payload!, question_id: "q1-eq" }
    };
    state = reduceLesson(state, { type: "answerResolved", receipt: highlightReceipt });
    expect(state.feedback.highlightMaterials).not.toBeNull();
    const failedReceipt: AnswerReceipt = {
      ok: true,
      outcome: "failed",
      result: "failed",
      record: { step_id: "s1", kind: "knowledge", title: "同音反复", result: "failed", cycle_attempt: 3, submission_count: 3, redo_count: 0 },
      next_step: stepView({ step_id: "s13_form_free_curve", kind: "practice1_form", title: "实践一", state: "active", phase: "brief" })
    };
    state = reduceLesson(state, { type: "answerResolved", receipt: failedReceipt });
    expect(state.feedback.doneResult).toBe("failed");
    // Q6 讲解呈现：服务端 highlight 回执的讲解谱面保持在场（不被 failed 回执清掉）。
    expect(state.feedback.highlight?.kind).toBe("ordinals");
    expect(state.feedback.highlightMaterials).not.toBeNull();
    // StepNav 三态/结果徽标按回执 record 同步（T8 节点 done；面板不本地推导结果值）。
    const s1row = state.session?.steps.find((row) => row.step_id === "s1");
    expect(s1row?.state).toBe("done");
    expect(s1row?.result).toBe("failed");
  });

  it("practiceResolved：retry 条件面与快照；phase_advanced 清反馈", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt({ step: stepView({ kind: "practice1_form", phase: "rhythm", title: "实践一" }) }), presetNotice: null });
    const retryReceipt: PracticeReceipt = {
      ok: true,
      outcome: "retry",
      snapshot: { snapshot_id: "snap1", seq: 1, step_id: "s13", note_count: 6, content_sha256: "ab", relative_path: "items/snap_000001.json" },
      judgment: { pass: false, conditions: [{ id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" }] },
      soft_review_id: ""
    };
    state = reduceLesson(state, { type: "practiceResolved", receipt: retryReceipt });
    expect(state.feedback.practice?.outcome).toBe("retry");
    expect(state.snapshotToast?.seq).toBe(1);

    const advanced: PracticeReceipt = { ok: true, outcome: "phase_advanced" };
    state = reduceLesson(state, { type: "practiceResolved", receipt: advanced });
    expect(state.feedback.practice?.outcome).toBe("phase_advanced");
    expect(state.snapshotToast).toBeNull();
  });

  it("continueResolved：soft_review_recorded 记学生选择；node_done 带下一步", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    state = reduceLesson(state, { type: "continueResolved", receipt: { ok: true, transition: "soft_review_recorded", review_id: "rv1", student_choice: "keep_opinion" } });
    expect(state.feedback.softReviewChoice).toBe("keep_opinion");
    expect(state.notice).toContain("已记录");

    state = reduceLesson(state, { type: "continueResolved", receipt: { ok: true, transition: "node_done", next_step: stepView({ step_id: "s2", phase: "teach", state: "active" }) } });
    expect(state.feedback.nextStep?.step_id).toBe("s2");
  });

  it("restoreReport 非零计数 → 恢复披露横幅（A12 如实披露）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, {
      type: "sessionLoaded",
      session: { lesson_id: "l", project_uuid: "p", completed: false, steps: [] },
      resumed: true,
      restoreReport: { dropped_unknown_steps: 1, dropped_unknown_states: 0, kept_unknown_events: 2 },
      presetNotice: null,
      preset: null
    });
    expect(state.resumed).toBe(true);
    expect(state.notice).toContain("丢弃未知步骤 1");
    expect(state.notice).toContain("保留未知事件 2");
  });

  it("错误码白话映射（fail-honest 直显闭集）", () => {
    expect(lessonErrorText("blocked_by_gate")).toContain("硬条件未过");
    expect(lessonErrorText("review_mode_no_submit")).toContain("只读");
    expect(lessonErrorText("unknown_x")).toContain("unknown_x");
  });

  it("emptyFeedback 契约：全部空缺省（浅比较锚点防新增字段漏缺省）", () => {
    expect(Object.values(emptyFeedback).every((value) => value === null || value === "")).toBe(true);
  });
});

// FIX-S19-YUE2-SINGLE-1：S19 单版（YuE2）versions 呈现态纯函数单测。
describe("lessonReducer versions 面（S19 单版 YuE2）", () => {
  const readyStatus = {
    ok: true,
    exists: true,
    ready: true,
    seq: 1,
    fingerprint: "f1",
    source_fresh: true,
    version: {
      state: "ready" as const,
      non_silent: true,
      timbre: { kind: "yue2_generated", preset_id: "yue-local", preset_name: "YuE2 · 学员八小节" },
      sha256: "aa",
      audio_file_path: "C:/x/yue2.wav"
    }
  };

  it("versionsStatusArrived：status 就绪面落 state（服务端权威）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "versionsStatusArrived", status: readyStatus });
    expect(state.versions.status?.ready).toBe(true);
    expect(state.versions.status?.version?.state).toBe("ready");
    expect(state.versions.preparing).toBe(false);
    // null=读取失败保留旧值（不静默清空）。
    state = reduceLesson(state, { type: "versionsStatusArrived", status: null });
    expect(state.versions.status?.ready).toBe(true);
  });

  it("versionsPrepare 全周期：busy 抬起→成功落 status→失败保旧值+现场错误面", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "versionsStatusArrived", status: { ...readyStatus, ready: false, version: undefined } });
    state = reduceLesson(state, { type: "versionsPrepareStarted" });
    expect(state.busy).toBe(true);
    expect(state.versions.preparing).toBe(true);
    expect(state.versions.error).toBeNull();
    // 成功：status 替换为 ready 面（fetch 回填后 resolved 以 null 保旧）。
    state = reduceLesson(state, { type: "versionsStatusArrived", status: readyStatus });
    state = reduceLesson(state, { type: "versionsPrepareResolved", status: null });
    expect(state.busy).toBe(false);
    expect(state.versions.preparing).toBe(false);
    expect(state.versions.cancelling).toBe(false);
    expect(state.versions.status?.ready).toBe(true);
    expect(state.error).toBeNull();
    expect(state.versions.error).toBeNull();

    // 失败：现场错误面 + status 旧值保留（不假装可听）。
    state = reduceLesson(state, { type: "versionsPrepareStarted" });
    state = reduceLesson(state, { type: "versionsPrepareResolved", status: null, error: { code: "yue_generation_failed", message: "mount failed" } });
    expect(state.busy).toBe(false);
    expect(state.versions.error?.code).toBe("yue_generation_failed");
    expect(state.versions.status?.ready).toBe(true); // 旧 status 保留
    expect(state.error).toBeNull(); // 失败在 S19 卡内呈现，不落全局错误横幅
    expect(lessonErrorText("versions_source_empty")).toContain("答题轨是空的");

    // 用户取消：versions_cancelled 不算失败，记 cancelled 并给「可重新生成」态。
    state = reduceLesson(state, { type: "versionsPrepareStarted" });
    state = reduceLesson(state, { type: "versionsCancelStarted" });
    expect(state.versions.cancelling).toBe(true);
    state = reduceLesson(state, { type: "versionsPrepareResolved", status: null, error: { code: "versions_cancelled", message: "cancelled" } });
    expect(state.versions.cancelling).toBe(false);
    expect(state.versions.cancelled).toBe(true);
    expect(state.versions.error?.code).toBe("versions_cancelled");
    expect(state.error).toBeNull();
  });

  it("stepEntered：切换步时 versions 呈现态复位（status 随新相位重建）", () => {
    let state = initialLessonState();
    state = reduceLesson(state, { type: "versionsStatusArrived", status: readyStatus });
    state = reduceLesson(state, { type: "stepEntered", receipt: enterReceipt(), presetNotice: null });
    expect(state.versions.status).toBeNull();
    expect(state.versions.preparing).toBe(false);
    expect(state.versions.cancelled).toBe(false);
  });
});
