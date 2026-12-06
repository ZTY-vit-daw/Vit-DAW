// 520 LESSON-PANEL-1（W-1）：课程面板容器（契约 §1）。
// 挂点：ProjectSurface 工程面单挂线行（471 先例；App.tsx 不动）。
// 身份：ui/state → historyScopePartsFromUIState（project_path + project_history
// .project_uuid）；uuid 缺失=入口禁用（fail-closed，不从路径推断——binding.ts:26）。
// 进入/恢复唯一序列：E13 state → E1 start → E2 enter_step(work, 当前步)。
// 服务端回执是唯一进度权威；本地只有呈现态（lessonReducer 闭集事件）。

import { useCallback, useEffect, useMemo, useReducer, useRef, useState } from "react";
import { historyScopePartsFromUIState } from "../historyScope";
import type { SessionSummary, VersionsStatusReceipt } from "./types";
import type { AgentUIState } from "../types";
import {
  lessonAuditionStop,
  lessonClose,
  lessonContinue,
  lessonEnterStep,
  lessonEquivalent,
  lessonHint,
  lessonPreference,
  lessonState,
  lessonStart,
  lessonSubmitAnswer,
  lessonSubmitPractice,
  lessonVersionsCancel,
  lessonVersionsPrepare,
  lessonVersionsStatus,
  type LessonIdentity
} from "./lessonApi";
import { stopMaterialAuditionSession } from "../audioPlayer/lessonMaterialAudition";
import { initialLessonState, lessonErrorText, reduceLesson } from "./lessonReducer";
import { backoffTicksForFailure, externalAdvance, POLL_INTERVAL_MS } from "./lessonSync";
import { KnowledgeStep, ListenOnlyStep, ClosingStep, FinalStep, OpeningStep, PracticeStep, TeachBodyCard } from "./steps";
import { SnapshotReviewPanel, SummaryPanel } from "./review";
import { InteractionConfirmRegion } from "./confirmRegion";
import type { AnswerReceipt, ContinueReceipt, EnterReceipt, PracticeReceipt, StartReceipt, StateReceipt } from "./types";
import "./lesson.css";

function presetNoticeText(preset: StartReceipt["preset"] | EnterReceipt["preset"], answerArea: boolean): string | null {
  if (!preset) return null;
  if (answerArea) {
    return `已加四条轨：${(preset.tracks_added ?? []).join("、")}（全部静音；原有内容不动）。`;
  }
  const parts: string[] = [];
  if (preset.unmuted_track) parts.push(`已解静音 ${preset.unmuted_track}`);
  if (preset.meter) parts.push(`拍号 ${preset.meter}`);
  if (preset.loop_applied && preset.loop_region) parts.push(`循环 ${preset.loop_region[0]}–${preset.loop_region[1]} 拍`);
  parts.push(`节拍器 ${preset.click_enabled ? "开" : "关"}`);
  return parts.join(" · ");
}

export function LessonPanel({
  conversationUIState = null,
  contextPath = "",
  chrome = "full"
}: {
  conversationUIState?: AgentUIState | null;
  contextPath?: string;
  /**
   * 534-D6B1：渲染壳形态，默认 "full"（既有面板 DOM 逐字不变）。
   * "none" = 会话面流尾嵌入形态：只渲染当前步正文与该步动作（实践编辑器/成曲卡/
   * 收局摘要）+ 必要错误，不渲染面板标题、门/入口卡、步骤导航、面板级提示；
   * 身份就绪即自动执行既有 E13→E1→E2 进入序列（嵌入场景下课程已在会话里开始，
   * 不再经入口卡确认）。引擎与状态逻辑零改动。
   */
  chrome?: "full" | "none";
}) {
  const [state, dispatch] = useReducer(reduceLesson, undefined, initialLessonState);
  const [selectedKey, setSelectedKey] = useState("");
  const [selectedOrdinals, setSelectedOrdinals] = useState<number[]>([]);
  const [explanation, setExplanation] = useState("");
  const [technique, setTechnique] = useState("");
  const [projectName, setProjectName] = useState("");
  const [closeSummary, setCloseSummary] = useState<import("./types").LessonSummary | null>(null);
  const [lessonSaved, setLessonSaved] = useState(false);
  // FIX-S19-YUE2-SINGLE-1：「我听过了」确认（POST preference preferred="listened"）
  // 的现场呈现态——成功即服务端推进 s20，本步卸载；失败保留错误横幅。
  const [versionsListening, setVersionsListening] = useState(false);
  const [versionsListened, setVersionsListened] = useState(false);
  const [snapshotsOpen, setSnapshotsOpen] = useState(false);
  const [snapshotsRefresh, setSnapshotsRefresh] = useState(0);
  const [summaryRefresh, setSummaryRefresh] = useState(0);
  const stepKeyRef = useRef("");
  // 575：记录当前步号——跨步切换时清空上一题的提交说明/手法选择，同一步相位推进保留。
  const stepIDRef = useRef("");
  // LESSON-PANEL-SYNC-1：收局后停轮询（close 后 phase 仍是 ready）。
  const closedRef = useRef(false);

  const parts = useMemo(() => (conversationUIState ? historyScopePartsFromUIState(conversationUIState) : null), [conversationUIState]);
  // 532 E-2 真栈手测缺陷：identity 曾是每次渲染新建的对象字面量——所有以它为
  // 依赖的 useCallback 每帧换身份，versions 相位的 status effect（依赖
  // fetchVersionsStatus）随之每帧重跑 → GET /agent/lesson/versions/status 无限
  // 循环（真栈 8 秒 742 次），React 主线程被拖死，面板除音频试听外全部按钮失活。
  // 修法=按原始字段 memo（字段不变则 identity 恒等）。
  const identityProjectPath = parts?.projectPath || contextPath;
  const identityProjectUUID = parts?.projectUUID ?? "";
  const identity: LessonIdentity = useMemo(
    () => ({ projectPath: identityProjectPath, projectUUID: identityProjectUUID }),
    [identityProjectPath, identityProjectUUID]
  );
  const identityReady = Boolean(identity.projectPath && identity.projectUUID);
  // 534-D6B1：嵌入形态（chrome="none"）。默认 "full" 下所有嵌入分支都不命中。
  const embedded = chrome === "none";

  // ---- 进入/恢复序列（E13 → E1 → E2）----
  const enterLesson = useCallback(async () => {
    if (!identityReady) return;
    dispatch({ type: "enterRequested" });
    try {
      const stateReceipt: StateReceipt = await lessonState(identity);
      const start = await lessonStart(identity, "");
      if (!start.ok) {
        dispatch({ type: "errorRaised", code: start.error?.code ?? "unknown", message: start.error?.message ?? "start 失败" });
        return;
      }
      const session = start.session ?? null;
      dispatch({
        type: "sessionLoaded",
        session,
        resumed: start.resumed,
        restoreReport: stateReceipt.restore_report ?? null,
        presetNotice: presetNoticeText(start.preset, !start.resumed),
        preset: start.preset ?? null
      });
      const current = session?.current_step_id;
      if (!session?.completed && current) {
        const enter = await lessonEnterStep(identity, current, "work");
        if (!enter.ok) {
          dispatch({ type: "errorRaised", code: enter.error?.code ?? "unknown", message: enter.error?.message ?? "enter_step 失败" });
          return;
        }
        stepKeyRef.current = `${current}:${enter.step.phase}:work`;
        stepIDRef.current = current;
        dispatch({ type: "stepEntered", receipt: enter, presetNotice: presetNoticeText(enter.preset, false) });
        await reapplyResumeAids(enter);
      } else if (session?.completed) {
        dispatch({ type: "noticeRaised", notice: "课已完成——可在导航里重做任意步骤，或查看摘要。" });
      }
    } catch (failure) {
      dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    }
  }, [identity, identityReady]);

  // 534-D6B1 嵌入形态（chrome="none"）：由会话面在流尾挂载——进入序列的触发时机
  // 由「用户点入口卡」改为「身份就绪即自动执行」。会话面只在课程已存在且当前步为
  // practice/final/closing 时才回退挂载本面板，所以这里不经过入口卡确认；E13→E1
  // →E2 序列本身与默认路径逐字相同（引擎与状态逻辑零改动）。默认 "full" 路径
  // 不命中本 effect（autoEnteredRef 恒为 false、条件首项即返回）。
  const autoEnteredRef = useRef(false);
  useEffect(() => {
    if (!embedded || autoEnteredRef.current) return;
    if (!identityReady || state.phase !== "entry") return;
    autoEnteredRef.current = true;
    void enterLesson();
  }, [embedded, identityReady, state.phase, enterLesson]);

  // 恢复接续复显（511 §5.5）：attempt>=1 复显提示；phase=equivalent 复显等价题。
  const reapplyResumeAids = useCallback(
    async (enter: EnterReceipt) => {
      if (enter.step.kind !== "knowledge" || enter.mode !== "work") return;
      if (enter.step.attempt >= 1) {
        const hint = await lessonHint(identity);
        if (hint.ok && hint.available && hint.hint) {
          dispatch({ type: "feedbackPatched", patch: { hint: hint.hint } });
        }
      }
      if (enter.step.phase === "equivalent") {
        const equivalent = await lessonEquivalent(identity);
        if (equivalent.ok && equivalent.active && equivalent.payload) {
          dispatch({ type: "feedbackPatched", patch: { equivalent: equivalent.payload } });
        }
      }
    },
    [identity]
  );

  // ---- 步进导航 ----
  // FIX-PRACTICE-AUDITION-ADVANCE-1（2026-12-05 用户手测）：实践步「自己写的」返听
  // 是 Loop 循环；切步/提交/继续后旧步的「停止返听」控件随卡片卸载，出声通道不能
  // 残留。这里在动作发起前幂等停掉 answer 返听 + 课程/材料试听（webui 侧第一道）；
  // Go 线的 enter_step/submit_practice/continue 兜底停（route 以 Go 回执为准）。
  // 不 await、失败不阻断课程动作（停止是清理，不是业务前置条件）。
  const stopAuditionsBeforeAdvance = useCallback(() => {
    const stepID = state.step?.view.step_id ?? "";
    // 端点要求 step_id（缺=400）：首次进入课程尚无当前步，此时不可能有本面板起的
    // 返听，跳过即可（课程/材料试听仍走模块本地 stop，未播放=no-op）。
    if (stepID) {
      void lessonAuditionStop(identity, stepID).catch(() => {
        // 停返听失败不阻断切步/提交：Go 侧兜底，UI 不叠加二次错误。
      });
    }
    void stopMaterialAuditionSession().catch(() => {
      // 课程/材料试听 stop 失败同上（未播放时是本地空操作）。
    });
  }, [identity, state.step?.view.step_id]);

  const enterStep = useCallback(
    async (stepID: string, mode: "work" | "review" | "redo") => {
      stopAuditionsBeforeAdvance();
      dispatch({ type: "enterRequested" });
      try {
        const enter = await lessonEnterStep(identity, stepID, mode);
        if (!enter.ok) {
          dispatch({ type: "errorRaised", code: enter.error?.code ?? "unknown", message: enter.error?.message ?? "enter_step 失败" });
          return;
        }
        const nextKey = `${stepID}:${enter.step.phase}:${mode}`;
        if (stepKeyRef.current !== nextKey) {
          setSelectedKey("");
          setSelectedOrdinals([]);
          if (stepIDRef.current !== stepID) {
            setExplanation("");
            setTechnique("");
            setVersionsListening(false);
            setVersionsListened(false);
            stepIDRef.current = stepID;
          }
          stepKeyRef.current = nextKey;
        }
        dispatch({ type: "stepEntered", receipt: enter, presetNotice: presetNoticeText(enter.preset, false) });
        await reapplyResumeAids(enter);
      } catch (failure) {
        dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      }
    },
    [identity, reapplyResumeAids, stopAuditionsBeforeAdvance]
  );

  // ---- LESSON-PANEL-SYNC-1：外部相位对齐（只读轻量轮询）----
  // agent 在对话里经 lesson.* 工具推进课程（如 teach→main 出题）后，服务端 active
  // 步/相位已变、本地 reducer 仍停在旧相位。这里每 3s 只读 GET /agent/lesson/state，
  // 发现不一致再走既有 enterStep(activeStepID, "work") 重拉权威 StepView——不新增
  // 端点、不本地推导相位。busy（本地动作在飞）与「动作刚落地的一个宽限 tick」不覆盖
  // 本地；轮询失败静默退避（不弹错）；卸载/收局清 timer。
  const syncRef = useRef({ state, enterStep });
  const graceRef = useRef(0);
  const wasBusyRef = useRef(false);

  useEffect(() => {
    syncRef.current = { state, enterStep };
  }, [state, enterStep]);

  useEffect(() => {
    // busy:true→false 落地那一帧给一个 tick 宽限：本地动作的回执先站稳，避免双写/抖动。
    if (wasBusyRef.current && !state.busy) graceRef.current = 1;
    wasBusyRef.current = state.busy;
  }, [state.busy]);

  const sessionReady = Boolean(state.session);
  useEffect(() => {
    if (!identityReady || !sessionReady) return;
    let disposed = false;
    let inFlight = false;
    let skippedTicks = 0;
    let failures = 0;
    const tick = async () => {
      if (disposed || inFlight || closedRef.current) return;
      if (syncRef.current.state.busy) return; // 本地动作在飞：不覆盖本地状态
      if (graceRef.current > 0) {
        graceRef.current -= 1;
        return;
      }
      if (skippedTicks > 0) {
        skippedTicks -= 1;
        return;
      }
      inFlight = true;
      try {
        const receipt = await lessonState(identity);
        if (disposed) return;
        failures = 0;
        skippedTicks = 0;
        const current = syncRef.current;
        if (current.state.busy) return; // 请求在飞期间本地动作启动：仍然不覆盖
        const advance = externalAdvance(current.state, receipt.ok && receipt.exists ? receipt.state : null);
        if (advance) await current.enterStep(advance.stepID, "work");
      } catch {
        // 轮询失败=静默退避（不弹错、不打断面板）；服务端仍是权威，退避后再对齐。
        failures += 1;
        skippedTicks = backoffTicksForFailure(failures);
      } finally {
        inFlight = false;
      }
    };
    const timer = window.setInterval(() => {
      void tick();
    }, POLL_INTERVAL_MS);
    return () => {
      disposed = true;
      window.clearInterval(timer);
    };
  }, [identity, identityReady, sessionReady]);

  // ---- 客观题作答（E3）----
  const submitAnswer = useCallback(
    async (selection: { choice_key?: string; click_ordinals?: number[] }) => {
      const stepID = state.step?.view.step_id ?? "";
      dispatch({ type: "enterRequested" });
      try {
        const receipt: AnswerReceipt = await lessonSubmitAnswer(identity, selection, stepID);
        if (!receipt.ok) {
          dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "提交失败" });
          return;
        }
        dispatch({ type: "answerResolved", receipt });
        // 等价题相位在 highlight 回执已切换（reducer）；服务端状态权威——
        // correct/failed 的进入下一题由用户点按钮（feedback.nextStep）。
      } catch (failure) {
        dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      }
    },
    [identity, state.step?.view.step_id]
  );

  const gotoNextStep = useCallback(() => {
    const next = state.feedback.nextStep;
    if (next) void enterStep(next.step_id, "work");
  }, [enterStep, state.feedback.nextStep]);

  // ---- S19 成曲单版（YuE2，FIX-S19-YUE2-SINGLE-1）：进入 versions 相位自动拉
  // 就绪态（只读探测；失败保留旧值，错误经生成路径如实显形）----
  const fetchVersionsStatus = useCallback(async () => {
    try {
      const receipt: VersionsStatusReceipt = await lessonVersionsStatus(identity);
      dispatch({ type: "versionsStatusArrived", status: receipt.ok ? receipt : null });
    } catch {
      // 网络失败=保留旧值（reducer 语义），错误经生成钮路径如实显形。
      dispatch({ type: "versionsStatusArrived", status: null });
    }
  }, [identity]);

  useEffect(() => {
    if (state.step?.view.kind === "final_versions" && state.step.view.phase === "versions") {
      void fetchVersionsStatus();
    }
  }, [state.entryNonce, state.step?.view.kind, state.step?.view.phase, fetchVersionsStatus]);

  // 「生成 YuE2 成曲」（显式触发；**同步** prepare——两段生成可能数十秒到数分钟，
  // 在飞期间显示生成中并可取消）。成功后重拉 status（回执权威就绪面）；失败=
  // 现场错误 + status.last_error 如实披露，可重试（不拿旧版/第二条冒充）。
  const prepareVersions = useCallback(async () => {
    // 新一次生成 = 新的一条成曲（旧「已听过」不再成立）。
    setVersionsListened(false);
    setVersionsListening(false);
    dispatch({ type: "versionsPrepareStarted" });
    try {
      const receipt = await lessonVersionsPrepare(identity);
      if (!receipt.ok) {
        // 失败也重拉 status：失败码/文案落 status.last_error（重进相位可见）。
        await fetchVersionsStatus();
        dispatch({
          type: "versionsPrepareResolved",
          status: null,
          error: { code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "生成失败" }
        });
        return;
      }
      await fetchVersionsStatus();
      dispatch({ type: "versionsPrepareResolved", status: null });
    } catch (failure) {
      dispatch({
        type: "versionsPrepareResolved",
        status: null,
        error: { code: "network", message: failure instanceof Error ? failure.message : String(failure) }
      });
    }
  }, [identity, fetchVersionsStatus]);

  // 取消生成（幂等）：在飞的 prepare 以 versions_cancelled 收口；UI 按取消态
  // 呈现（不是失败），可立即重新生成。
  const cancelVersions = useCallback(async () => {
    dispatch({ type: "versionsCancelStarted" });
    try {
      const receipt = await lessonVersionsCancel(identity);
      dispatch({ type: "versionsCancelResolved", cancelled: Boolean(receipt.cancelled) });
    } catch {
      // 取消失败不伪造成功；生成中态由在飞 prepare 的终态收口。
      dispatch({ type: "versionsCancelResolved", cancelled: false });
    }
  }, [identity]);

  // 「我听过了」= S19 单版的完成确认（exec-answer 2026-12-05 契约：
  // POST /agent/lesson/preference preferred="listened" → record.result=passed、
  // next_step=s20）。只在成曲 ready 后可用；失败/取消不调用。
  const markVersionsListened = useCallback(async () => {
    setVersionsListening(true);
    try {
      const receipt = await lessonPreference(identity, "listened");
      if (!receipt.ok) {
        dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "记录「我听过了」失败" });
        return;
      }
      setVersionsListened(true);
      setSummaryRefresh((value) => value + 1);
      if (receipt.next_step) {
        await enterStep(receipt.next_step.step_id, "work");
      }
    } catch (failure) {
      dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    } finally {
      setVersionsListening(false);
    }
  }, [identity, enterStep]);

  // ---- 讲解继续 / 软条件选择（E7）----
  const continueStep = useCallback(async () => {
    stopAuditionsBeforeAdvance();
    dispatch({ type: "enterRequested" });
    try {
      const receipt: ContinueReceipt = await lessonContinue(identity);
      if (!receipt.ok) {
        dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "继续失败" });
        return;
      }
      dispatch({ type: "continueResolved", receipt });
      if (receipt.transition === "node_done" && receipt.next_step) {
        await enterStep(receipt.next_step.step_id, "work");
        return;
      }
      if (receipt.transition === "phase_advanced") {
        // 相位推进后重进当前步取权威 StepView（E2 幂等重放预置；teach→main 的
        // 出题载荷与 practice brief→rhythm/pitch 的新相位都由回执带到——
        // 面板不本地推导相位，仅呈现）。
        const currentID = state.step?.view.step_id;
        if (currentID) await enterStep(currentID, "work");
      }
    } catch (failure) {
      dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    }
  }, [identity, enterStep, state.step?.view.step_id, stopAuditionsBeforeAdvance]);

  const softReviewChoice = useCallback(
    async (reviewID: string, choice: string) => {
      try {
        const receipt = await lessonContinue(identity, reviewID, choice);
        if (!receipt.ok) {
          dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "记录选择失败" });
          return;
        }
        dispatch({ type: "continueResolved", receipt });
      } catch (failure) {
        dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      }
    },
    [identity]
  );

  // ---- 实践提交（E4；notes 不经客户端）----
  const submitPractice = useCallback(async () => {
    const step = state.step;
    if (!step) return;
    const phase = step.view.phase ?? "";
    stopAuditionsBeforeAdvance();
    dispatch({ type: "enterRequested" });
    try {
      const receipt: PracticeReceipt = await lessonSubmitPractice(identity, phase, technique, explanation);
      if (!receipt.ok) {
        dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "提交失败" });
        return;
      }
      dispatch({ type: "practiceResolved", receipt });
      if (receipt.outcome === "phase_advanced") {
        // 相位推进：重进当前步取权威 StepView（预置幂等重放）。
        const enter = await lessonEnterStep(identity, step.view.step_id, "work");
        if (enter.ok) {
          const nextKey = `${step.view.step_id}:${enter.step.phase}:work`;
          stepKeyRef.current = nextKey;
          dispatch({ type: "stepEntered", receipt: enter, presetNotice: presetNoticeText(enter.preset, false) });
        }
      }
    } catch (failure) {
      dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    }
  }, [identity, state.step, technique, explanation, stopAuditionsBeforeAdvance]);

  // ---- 收局（E9）；旧 E8 偏好 UI 已随 S19 单版下线（FIX-S19-YUE2-SINGLE-1）----
  const closeLesson = useCallback(async () => {
    dispatch({ type: "enterRequested" });
    try {
      const receipt = await lessonClose(identity, projectName);
      if (!receipt.ok) {
        dispatch({ type: "errorRaised", code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "保存失败" });
        return;
      }
      setLessonSaved(true);
      closedRef.current = true; // 收局后不再外部对齐（phase 仍是 ready）
      setCloseSummary(receipt.summary ?? null);
      dispatch({ type: "closed", lessonSaved: receipt.lesson_saved });
      setSummaryRefresh((value) => value + 1);
    } catch (failure) {
      dispatch({ type: "errorRaised", code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    }
  }, [identity, projectName]);

  // ---- 渲染 ----
  // 534-D6B1：嵌入形态的壳与状态位（默认 "full" 下不命中任何嵌入分支——下面所有
  // embedded 条件只在 chrome="none" 时改变渲染，默认路径的 DOM 逐字不变）。
  const panelClassName = embedded ? "lesson-panel lesson-panel--embedded" : "lesson-panel";
  const retryEmbeddedEntry = () => {
    autoEnteredRef.current = false;
    void enterLesson();
  };

  if (state.phase === "entry" || state.phase === "fatal") {
    if (embedded) {
      return (
        <div className={panelClassName} data-lesson-panel data-lesson-panel-chrome="none" data-lesson-phase={state.phase}>
          <LessonEmbeddedStatus identityReady={identityReady} error={state.error} onRetry={retryEmbeddedEntry} />
          <InteractionConfirmRegion />
        </div>
      );
    }
    return (
      <div className="lesson-panel" data-lesson-panel data-lesson-phase={state.phase}>
        <LessonEntryCard
          identityReady={identityReady}
          busy={state.busy}
          error={state.error}
          onEnter={() => void enterLesson()}
          onDismissError={() => dispatch({ type: "errorCleared" })}
        />
      </div>
    );
  }
  if (state.phase === "loading" && !state.session) {
    if (embedded) {
      return (
        <div className={panelClassName} data-lesson-panel data-lesson-panel-chrome="none" data-lesson-phase="loading">
          <LessonEmbeddedStatus identityReady={identityReady} error={state.error} onRetry={retryEmbeddedEntry} />
          <InteractionConfirmRegion />
        </div>
      );
    }
    return (
      <div className="lesson-panel" data-lesson-panel data-lesson-phase="loading">
        正在进入课程…
      </div>
    );
  }
  const step = state.step;
  const steps = state.session?.steps ?? [];
  const activeIndex = steps.findIndex((row) => row.step_id === (step?.view.step_id ?? state.session?.current_step_id));
  // FIX-LESSON-REVIEW-ENTRY-1：completed/review 步显示「重做本环节」（破坏性动作，
  // 步组件内二次确认后回调这里走既有 enter_step redo）。
  const stepRow = step ? steps.find((row) => row.step_id === step.view.step_id) ?? null : null;
  const stepRedoAvailable = Boolean(step) && (step?.mode === "review" || stepRow?.state === "done");
  const stepRedo = step && stepRedoAvailable ? () => void enterStep(step.view.step_id, "redo") : undefined;

  return (
    <div
      className={panelClassName}
      data-lesson-panel
      data-lesson-panel-chrome={embedded ? "none" : undefined}
      data-lesson-phase="ready"
      data-lesson-resumed={state.resumed ? "true" : "false"}
    >
      {embedded ? null : (
      <div className="lesson-header" data-lesson-header>
        <b>旋律写作</b>
        {state.resumed ? <span className="lesson-resumed-badge" data-lesson-resumed-badge>已恢复</span> : null}
        <span className="lesson-progress" data-lesson-progress={activeIndex + 1}>
          {activeIndex >= 0 ? `第 ${activeIndex + 1}/${steps.length} 步` : "步序"}
        </span>
        <button
          type="button"
          className="v5-btn v5-btn--text"
          data-lesson-snapshots-toggle
          onClick={() => {
            setSnapshotsOpen((value) => !value);
            setSnapshotsRefresh((value) => value + 1);
          }}
        >
          快照回看
        </button>
        <button
          type="button"
          className="v5-btn v5-btn--text"
          data-lesson-summary-toggle
          onClick={() => {
            dispatch({ type: "toggleSummary" });
            setSummaryRefresh((value) => value + 1);
          }}
        >
          摘要
        </button>
      </div>
      )}
      {embedded || !state.presetNotice ? null : (
        <div className="lesson-preset-notice" data-lesson-preset-notice>
          {state.presetNotice}
        </div>
      )}
      {embedded || !state.notice ? null : (
        <div className="lesson-notice" data-lesson-notice>
          {state.notice}
          <button type="button" className="v5-btn v5-btn--text" onClick={() => dispatch({ type: "dismissNotice" })}>
            知道了
          </button>
        </div>
      )}
      {state.error ? (
        <div className="lesson-error" data-lesson-error={state.error.code}>
          {lessonErrorText(state.error.code)} {state.error.message ? `（${state.error.message}）` : ""}
        </div>
      ) : null}
      {embedded ? null : (
      <nav className="lesson-step-nav" data-lesson-step-nav>
        {steps.map((row) => (
          <span key={row.step_id} className="lesson-step-nav-item">
            <button
              type="button"
              className="v5-btn v5-btn--text"
              data-lesson-step-item={row.step_id}
              data-lesson-step-state={row.state}
              data-lesson-step-result={row.result ?? ""}
              // 532 用户手测：pending 步以 review 打开会让"开始作答/提交"呈现为灰色
              // 死按钮（引擎按 active 步执法）——未到达的步不开放，如实提示。
              disabled={state.busy || row.state === "pending"}
              title={row.state === "pending" ? "未到本步：请先完成当前知识点/实践" : undefined}
              onClick={() => void enterStep(row.step_id, row.state === "active" ? "work" : "review")}
            >
              {row.title || row.step_id}
            </button>
            {row.state === "done" ? (
              <button
                type="button"
                className="v5-btn v5-btn--text lesson-redo"
                data-lesson-redo={row.step_id}
                // 533-D4：课未结（completed=false）时引擎守卫会拒 redo（active 步
                // 在场 → blocked_by_gate）——按钮置灰如实提示，引导课中点步骤名
                // 回看；结课后恢复 busy 门控原状。
                disabled={state.busy || state.session?.completed === false}
                title={state.session?.completed === false ? "结课后可重做；课中可点步骤名回看" : undefined}
                onClick={() => void enterStep(row.step_id, "redo")}
              >
                重做
              </button>
            ) : null}
          </span>
        ))}
      </nav>
      )}
      {!embedded && snapshotsOpen ? <SnapshotReviewPanel identity={identity} refreshKey={snapshotsRefresh} /> : null}
      {!embedded && state.summaryOpen ? <SummaryPanel identity={identity} refreshKey={summaryRefresh} /> : null}
      {step ? (
        <div className="lesson-step-stage" data-lesson-step-stage data-lesson-step-phase={step.view.phase ?? ""}>
          {/* FIX-PRACTICE-UI-2（2026-12-05）：非知识点的讲稿卡也按步号重挂——否则
              切换两个都带 teach.score 的步时，同一个 ScoreCardView 实例会把上一步
              谱面留在新步（s5 前长后短 → s7 切分）。 */}
          {step.view.kind !== "knowledge" ? <TeachBodyCard key={step.view.step_id} teach={step.teach} identity={identity} /> : null}
          {step.view.kind === "opening" ? <OpeningStep view={step} busy={state.busy} onContinue={() => void continueStep()} /> : null}
          {step.view.kind === "listen_only" ? <ListenOnlyStep view={step} busy={state.busy} onContinue={() => void continueStep()} /> : null}
          {step.view.kind === "knowledge" ? (
            <KnowledgeStep
              // 575/ FIX-PRACTICE-UI-2：按步号重挂——跨知识点步共用实例会让讲稿
              // 谱卡/选中项带上一步的状态（s5→s7 串谱的可信机制之一）。
              key={step.view.step_id}
              identity={identity}
              step={step}
              feedback={state.feedback}
              busy={state.busy}
              selectedKey={selectedKey}
              onSelectKey={setSelectedKey}
              selectedOrdinals={selectedOrdinals}
              onToggleOrdinal={(ordinal) =>
                setSelectedOrdinals((current) => (current.includes(ordinal) ? current.filter((item) => item !== ordinal) : [...current, ordinal]))
              }
              onSubmitChoice={() => void submitAnswer({ choice_key: selectedKey })}
              onSubmitClick={(ordinals) => void submitAnswer({ click_ordinals: ordinals })}
              onContinue={() => void continueStep()}
              onNextStep={gotoNextStep}
              onRedo={stepRedo}
            />
          ) : null}
          {step.view.kind === "practice1_form" || step.view.kind === "practice2_technique" || step.view.kind === "practice3_reference" ? (
            // 575 PRACTICE-STEP-REBIND-1：按步号设 key——进入下一道实践子题（或回看/
            // 重做另一道实践步）时重挂实例，自然清空上一题的 target/answerClip/submitNote
            // 与编辑器本地缓冲/选中/撤销栈；同一步内相位切换与回看/重做同一步保持语义。
            <PracticeStep
              key={step.view.step_id}
              step={step}
              feedback={state.feedback}
              busy={state.busy}
              uiState={conversationUIState}
              explanation={explanation}
              onExplanationChange={setExplanation}
              technique={technique}
              onTechniqueChange={setTechnique}
              onSubmitPractice={() => void submitPractice()}
              onContinue={() => void continueStep()}
              onNextStep={gotoNextStep}
              onSoftReviewChoice={(reviewID, choice) => void softReviewChoice(reviewID, choice)}
              identity={identity}
              preset={state.preset}
              onRedo={stepRedo}
            />
          ) : null}
          {step.view.kind === "final_versions" ? (
            <FinalStep
              step={step}
              busy={state.busy}
              status={state.versions.status}
              preparing={state.versions.preparing}
              cancelling={state.versions.cancelling}
              error={state.versions.error}
              listening={versionsListening}
              listened={versionsListened}
              onGenerate={() => void prepareVersions()}
              onCancel={() => void cancelVersions()}
              onListened={() => void markVersionsListened()}
              onContinue={() => void continueStep()}
              onRedo={stepRedo}
            />
          ) : null}
          {step.view.kind === "closing" ? (
            <ClosingStep
              step={step}
              busy={state.busy}
              projectName={projectName}
              onProjectNameChange={setProjectName}
              onClose={() => void closeLesson()}
              lessonSaved={lessonSaved}
              summary={closeSummary}
            />
          ) : null}
        </div>
      ) : null}
      <InteractionConfirmRegion />
    </div>
  );
}

function LessonEntryCard({
  identityReady,
  busy,
  error,
  onEnter,
  onDismissError
}: {
  identityReady: boolean;
  busy: boolean;
  error: { code: string; message: string } | null;
  onEnter: () => void;
  onDismissError: () => void;
}) {
  return (
    <div className="lesson-entry" data-lesson-entry data-lesson-entry-ready={identityReady ? "true" : "false"}>
      <b>旋律写作（模拟课）</b>
      <p className="lesson-entry-note" data-lesson-entry-note>
        进入前提示：会在工程里加四条轨（答题一/答题二/答题三/鼓，全部静音；原有内容不动）。
        {!identityReady ? "工程身份未就绪（ui/state 尚未披露 project_uuid）——打开工程后再进入。" : ""}
      </p>
      {error && error.code ? (
        <div className="lesson-error" data-lesson-error={error.code}>
          {lessonErrorText(error.code)} {error.message ? `（${error.message}）` : ""}
          <button type="button" className="v5-btn v5-btn--text" onClick={onDismissError}>
            知道了
          </button>
        </div>
      ) : null}
      <button type="button" className="v5-btn v5-btn--primary" data-lesson-enter disabled={!identityReady || busy} onClick={onEnter}>
        进入课程
      </button>
    </div>
  );
}

// 534-D6B1：嵌入形态（chrome="none"）在进入序列完成前/失败时的最小状态行。
// 只保留必要的错误/进度提示——入口卡、面板标题、步骤导航一律不渲染。
function LessonEmbeddedStatus({
  identityReady,
  error,
  onRetry
}: {
  identityReady: boolean;
  error: { code: string; message: string } | null;
  onRetry: () => void;
}) {
  if (error) {
    return (
      <div className="lesson-error" data-lesson-error={error.code}>
        {lessonErrorText(error.code)} {error.message ? `（${error.message}）` : ""}
        <button type="button" className="v5-btn v5-btn--text" data-lesson-embedded-retry onClick={onRetry}>
          重试
        </button>
      </div>
    );
  }
  return (
    <p className="lesson-embedded-status" data-lesson-embedded-status>
      {identityReady ? "正在进入课程…" : "工程身份未就绪——请先打开工程。"}
    </p>
  );
}

export default LessonPanel;
