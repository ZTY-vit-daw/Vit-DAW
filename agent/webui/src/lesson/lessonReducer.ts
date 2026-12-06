// 520 LESSON-PANEL-1：面板状态机（呈现态；进度权威全在服务端回执）。
// 闭集事件 + 纯函数 reduce（契约 §1）。本地只保存：进入态、会话摘要、当前步
// 视图、反馈（提示/高亮/等价题/实践判定/软条件）、错误与横幅。

import type {
  AnswerReceipt,
  ContinueReceipt,
  EnterReceipt,
  HighlightBody,
  PayloadMaterial,
  PracticeReceipt,
  PresetReceipt,
  QuestionPayload,
  RestoreReport,
  SessionSummary,
  StepView,
  SnapIndexRow,
  TeachPayload,
  VersionsStatusReceipt
} from "./types";

export type LessonPhase = "entry" | "loading" | "ready" | "fatal";

// 当前步的呈现包（E2 回执 + 相位反馈）。
export type ActiveStep = {
  view: StepView;
  payload: QuestionPayload | null; // main/equivalent 相位的题目载荷
  teach: TeachPayload | null; // 530：teach 相位瘦身材料载荷（答案面零到达）
  mode: "work" | "review" | "redo";
  presetApplied: boolean; // A2 预置回执在场（work/redo）
};

export type StepFeedback = {
  outcome: "correct" | "hint" | "highlight" | "failed" | null;
  hint: string | null;
  highlight: HighlightBody | null;
  highlightMaterials: PayloadMaterial[] | null; // 高亮时所对题的材料（等价题切换后讲解谱面仍可呈现，Q5）
  equivalent: QuestionPayload | null;
  practice: PracticeReceipt | null; // 实践判定（conditions 逐条/快照/软条件 id）
  softReviewChoice: string; // A7 学生选择（keep_opinion | proceed），落记录后回显
  doneResult: string | null; // 客观题终态徽标（correct/failed/passed_after_hint）
  nextStep: StepView | null;
};

export type LessonState = {
  phase: LessonPhase;
  // entryNonce：步骤进入序号（stepEntered 每次递增）——重进同一步（kind/phase 不变）时
  // 让「进入即拉一次」的派生请求仍然重新触发（532 E-2 重进回归）。
  entryNonce: number;
  busy: boolean;
  resumed: boolean;
  restoreReport: RestoreReport | null;
  preset: PresetReceipt | null; // 最近一次 A1/A2 预置回执（unmuted_track/meter 供实践编辑器寻址）
  presetNotice: string | null; // 预置状态行（只披露，不含题目信息）
  session: SessionSummary | null;
  step: ActiveStep | null;
  feedback: StepFeedback;
  snapshotToast: SnapIndexRow | null; // 实践提交后的「第 N 份快照已记录」
  notice: string | null; // 信息横幅（软条件记录、恢复披露等）
  error: { code: string; message: string } | null;
  summaryOpen: boolean;
  versions: VersionsPanelState; // 527 S19 成曲两版呈现态（服务端回执权威，零本地推导）
};

// VersionsPanelState 是 S19 单版成曲相位的呈现态（FIX-S19-YUE2-SINGLE-1）。
// status 原样保服务端回执（ready=单版解禁信号；source_fresh/last_error 原样披露）；
// error 是本次生成请求的现场失败（status 未及刷新时的 fail-honest 面）；
// cancelled=用户在飞取消（versions_cancelled 不算失败，给「可重新生成」态）。
export type VersionsPanelState = {
  status: VersionsStatusReceipt | null;
  preparing: boolean; // YuE2 生成请求在飞（同步端点；busy 期按钮语义）
  cancelling: boolean; // 取消请求在飞
  error: { code: string; message: string } | null;
  cancelled: boolean;
};

export const emptyVersionsPanelState: VersionsPanelState = {
  status: null,
  preparing: false,
  cancelling: false,
  error: null,
  cancelled: false
};

export const emptyFeedback: StepFeedback = {
  outcome: null,
  hint: null,
  highlight: null,
  highlightMaterials: null,
  equivalent: null,
  practice: null,
  softReviewChoice: "",
  doneResult: null,
  nextStep: null
};

export function initialLessonState(): LessonState {
  return {
    phase: "entry",
    entryNonce: 0,
    busy: false,
    resumed: false,
    restoreReport: null,
    preset: null,
    presetNotice: null,
    session: null,
    step: null,
    feedback: emptyFeedback,
    snapshotToast: null,
    notice: null,
    error: null,
    summaryOpen: false,
    versions: emptyVersionsPanelState
  };
}

export type LessonEvent =
  | { type: "enterRequested" }
  | { type: "sessionLoaded"; session: SessionSummary | null; resumed: boolean; restoreReport: RestoreReport | null; presetNotice: string | null; preset: PresetReceipt | null }
  | { type: "stepEntered"; receipt: EnterReceipt; presetNotice: string | null }
  | { type: "answerResolved"; receipt: AnswerReceipt }
  | { type: "practiceResolved"; receipt: PracticeReceipt }
  | { type: "continueResolved"; receipt: ContinueReceipt }
  | { type: "closed"; lessonSaved: boolean }
  | { type: "phaseRefreshed"; view: StepView; payload: QuestionPayload | null }
  | { type: "feedbackPatched"; patch: Partial<StepFeedback> }
  | { type: "noticeRaised"; notice: string }
  | { type: "versionsStatusArrived"; status: VersionsStatusReceipt | null }
  | { type: "versionsPrepareStarted" }
  | { type: "versionsPrepareResolved"; status: VersionsStatusReceipt | null; error?: { code: string; message: string } }
  | { type: "versionsCancelStarted" }
  | { type: "versionsCancelResolved"; cancelled: boolean }
  | { type: "errorRaised"; code: string; message: string }
  | { type: "errorCleared" }
  | { type: "dismissNotice" }
  | { type: "dismissFeedback" }
  | { type: "toggleSummary" }
  | { type: "backToEntry" };

export function reduceLesson(state: LessonState, event: LessonEvent): LessonState {
  switch (event.type) {
    case "enterRequested":
      return { ...state, phase: "loading", busy: true, error: null, notice: null };
    case "sessionLoaded":
      return {
        ...state,
        phase: "ready",
        busy: false,
        resumed: event.resumed,
        restoreReport: event.restoreReport,
        preset: event.preset,
        presetNotice: event.presetNotice,
        session: event.session,
        notice: event.restoreReport && (event.restoreReport.dropped_unknown_steps + event.restoreReport.dropped_unknown_states + event.restoreReport.kept_unknown_events) > 0
          ? `恢复披露：丢弃未知步骤 ${event.restoreReport.dropped_unknown_steps}、未知状态 ${event.restoreReport.dropped_unknown_states}、保留未知事件 ${event.restoreReport.kept_unknown_events}`
          : state.notice
      };
    case "stepEntered": {
      const receipt = event.receipt;
      return {
        ...state,
        phase: "ready",
        busy: false,
        error: null,
        preset: receipt.preset ?? state.preset,
        presetNotice: event.presetNotice ?? state.presetNotice,
        session: state.session
          ? {
              ...state.session,
              current_step_id: receipt.step.step_id,
              steps: state.session.steps.map((row) => (row.step_id === receipt.step.step_id ? { ...row, state: receipt.step.state, phase: receipt.step.phase, attempt: receipt.step.attempt } : row))
            }
          : state.session,
        entryNonce: state.entryNonce + 1,
        step: { view: receipt.step, payload: receipt.payload ?? null, teach: receipt.teach ?? null, mode: receipt.mode, presetApplied: Boolean(receipt.preset) },
        feedback: receipt.mode === "work" || receipt.mode === "redo" ? emptyFeedback : state.feedback, // 533-D4：redo 与 work 一致清空反馈；review 保留只读回执面
        snapshotToast: null,
        // 步切换=versions 呈现态复位（status 随新相位的 status 拉取重建——服务端权威）。
        versions: emptyVersionsPanelState
      };
    }
    case "answerResolved": {
      const receipt = event.receipt;
      const feedback: StepFeedback = {
        ...state.feedback,
        outcome: receipt.outcome,
        hint: receipt.hint ?? null,
        // Q6 failed（T8）：讲解高亮保持在场（契约 §4 failed 行「讲解区仍呈现」；
        // 高亮本身仍是服务端 highlight 回执所发，面板只延长其呈现生命周期，
        // 不本地推导新讲解内容——等价题答案谱面讲解候 lessonrun additive，526 停止报告已登记）。
        highlight: receipt.highlight ?? (receipt.outcome === "failed" ? state.feedback.highlight : null),
        // 高亮时所对题的材料（等价题切换后讲解谱面仍可呈现——Q5「高亮并讲解」）
        highlightMaterials: receipt.highlight ? state.step?.payload?.materials ?? null : state.feedback.highlightMaterials,
        equivalent: receipt.equivalent ?? null,
        doneResult: receipt.outcome === "correct" || receipt.outcome === "failed" ? receipt.result ?? receipt.outcome : null,
        nextStep: receipt.next_step ?? null
      };
      // highlight 相位切换：等价题载荷成为当前题（服务端权威——本地仅呈现面跟随）
      const step = receipt.equivalent && state.step ? { ...state.step, payload: receipt.equivalent } : state.step;
      // T3/T8（correct/failed）节点已 done：StepNav 三态/结果徽标按回执 record 同步
      // （record 是服务端权威记录；无 record 的回执不改动导航，维持现状）。
      const terminal = receipt.outcome === "correct" || receipt.outcome === "failed";
      const session =
        terminal && receipt.record && state.session
          ? {
              ...state.session,
              steps: state.session.steps.map((row) =>
                row.step_id === receipt.record?.step_id ? { ...row, state: "done" as const, result: receipt.record?.result ?? row.result } : row
              )
            }
          : state.session;
      return { ...state, busy: false, feedback, step, session };
    }
    case "practiceResolved": {
      const receipt = event.receipt;
      const feedback: StepFeedback = { ...state.feedback, practice: receipt, nextStep: receipt.next_step ?? null };
      return { ...state, busy: false, feedback, snapshotToast: receipt.snapshot ?? null };
    }
    case "continueResolved": {
      const receipt = event.receipt;
      if (receipt.transition === "soft_review_recorded") {
        return {
          ...state,
          busy: false,
          feedback: { ...state.feedback, softReviewChoice: receipt.student_choice ?? "" },
          notice: "你的选择已记录（评议不拦路，可继续）"
        };
      }
      if (receipt.transition === "phase_advanced") {
        const step = state.step
          ? { ...state.step, payload: receipt.payload ?? state.step.payload }
          : state.step;
        return { ...state, busy: false, step, feedback: emptyFeedback };
      }
      return { ...state, busy: false, feedback: { ...emptyFeedback, nextStep: receipt.next_step ?? null } };
    }
    case "closed":
      // 533-D4：E9 保存成功=课已完成。导航「重做」门控读 session.completed
      // （课中置灰、结课后放开）；若不同步该快照，收局后同一次挂载内按钮仍是
      // 课中的灰态，用户结课当下点不开重做（根因 3 的收局侧）。保存失败不伪造
      // 完成（fail-honest，保持 false）。
      return {
        ...state,
        busy: false,
        session: state.session && event.lessonSaved ? { ...state.session, completed: true } : state.session,
        notice: event.lessonSaved ? "工程已保存，课已收局。" : "保存未完成——请重试或检查工程状态。"
      };
    case "phaseRefreshed":
      return state.step
        ? { ...state, busy: false, step: { ...state.step, view: event.view, payload: event.payload ?? state.step.payload } }
        : state;
    case "feedbackPatched":
      return { ...state, busy: false, feedback: { ...state.feedback, ...event.patch } };
    case "noticeRaised":
      return { ...state, busy: false, notice: event.notice };
    case "versionsStatusArrived":
      // 服务端回执是唯一就绪态权威；null=读取失败（保留旧值，错误走 error 面）。
      return { ...state, versions: { ...state.versions, status: event.status ?? state.versions.status } };
    case "versionsPrepareStarted":
      // FIX-S19-YUE2-SINGLE-1：YuE2 同步生成开始——清上一轮失败/取消态，进入生成中。
      return {
        ...state,
        busy: true,
        error: null,
        versions: { ...state.versions, preparing: true, cancelling: false, error: null, cancelled: false }
      };
    case "versionsPrepareResolved":
      // 成功=回执 status 替换（ready 面）；失败=保留旧 status + 现场错误
      // （fail-honest：不假装可听、不伪造第二条）。versions_cancelled=用户主动
      // 取消，记 cancelled（不是失败，给「可重新生成」态）。
      return {
        ...state,
        busy: false,
        // 失败/取消都在 S19 卡内呈现（不叠全局错误横幅；status.last_error 跨
        // status 请求可见，重进相位仍如实披露）。
        error: null,
        versions: {
          ...state.versions,
          preparing: false,
          cancelling: false,
          status: event.status ?? state.versions.status,
          error: event.error ?? null,
          cancelled: event.error?.code === "versions_cancelled"
        }
      };
    case "versionsCancelStarted":
      return { ...state, versions: { ...state.versions, cancelling: true } };
    case "versionsCancelResolved":
      // 取消请求本身成功（cancelled=true/false 都幂等）；生成中态由在飞 prepare
      // 的终态（versions_cancelled / 成功）收口，这里只解 cancelling。
      return { ...state, versions: { ...state.versions, cancelling: false } };
    case "errorRaised":
      return { ...state, busy: false, error: { code: event.code, message: event.message } };
    case "errorCleared":
      return { ...state, error: null };
    case "dismissNotice":
      return { ...state, notice: null };
    case "dismissFeedback":
      return { ...state, feedback: emptyFeedback, snapshotToast: null };
    case "toggleSummary":
      return { ...state, summaryOpen: !state.summaryOpen };
    case "backToEntry":
      return { ...initialLessonState(), phase: "entry", versions: emptyVersionsPanelState };
    default:
      return state;
  }
}

// 错误码 → 白话（fail-honest 直显；未知码原样带出）。
export function lessonErrorText(code: string): string {
  switch (code) {
    case "no_session":
      return "这个工程还没有课程会话。";
    case "project_mismatch":
      return "工程身份不符——请确认在原工程里继续课程。";
    case "blocked_by_gate":
      return "硬条件未过：先完成当前题，再前进。";
    case "step_not_done":
      return "该步尚未完成。";
    case "review_mode_no_submit":
      return "回顾模式只读：提交被拒绝。";
    case "not_active_step":
      return "提交目标不是当前进行中的步骤。";
    case "bank_integrity":
      return "题库完整性缺口：该题不可用（已如实上报）。";
    case "bank_not_ready":
      return "题库未就绪：课程内容尚未装配。";
    case "seam_not_configured":
      return "课程引擎装配未完成（预置/读数缝未接线）。";
    case "reference_missing":
      return "参照音符缺失（seed manifest 缺键）。";
    case "preset_failed":
      return "预置执行失败：答题区状态未就绪。";
    case "schema_unsupported":
      return "课程数据版本不受支持（fail-closed）。";
    case "snapshot_missing":
      return "快照文件缺失（如实披露，不静默跳过）。";
    case "save_failed":
      return "保存失败——请检查工程状态后重试。";
    case "lesson_complete":
      return "课已完成：没有进行中的步骤（可用重做）。";
    case "step_not_found":
      return "步骤不在课程步序里。";
    // 527 versions 失败诚实闭集（契约 §5：不假装完成，失败直出白话）。
    case "versions_source_empty":
      return "答题轨是空的——没有可渲染的成曲内容（如实披露）。";
    case "versions_render_failed":
      return "两版生成失败（渲染链路问题）——已如实记录，可重试；偏好保持禁用。";
    case "versions_render_timeout":
      return "两版生成超时——渲染未在预算内完成，可重试。";
    case "versions_teardown_incomplete":
      return "两版已生成，但工程瞬态还原未完成（已如实披露，不影响试听与偏好）。";
    default:
      return `课程端点错误（${code}）`;
  }
}
