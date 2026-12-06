// 534-D6A：乐局会话面（第二呈现面）——课程内容在工程对话流里长出。
//
// 数据纪律（卡 §三）：
//   · 时间轴权威 = /agent/lesson/state 的 state.events（timeline.ts 纯投影）；
//   · 节点内容 = enter_step 回执的 step（当前节点=work 实时回执；过去节点=review
//     只读回执，按 step_id 缓存（内存 + sessionStorage，键含 project_uuid+lesson_id）；
//   · 消息 = ProjectSurface thread 的 message 项（projectData 侧补 at；无 at 按到达序）；
//   · 进度权威 = state.steps 的 active 步（无 active 取第一个非 done），不看 UI 私有态；
//   · 渐进披露 = 只渲染 state.events 已发生的节点/题目；未来标题、占位、总步数不出现；
//   · 回看只读 = 点击圆点只切「回看位置」与滚动，零课程写、零重判、零推进。
//
// 复用 steps.tsx 的 TeachBodyCard、questions.tsx 的题目组件；既有 data-lesson-*
// 锚点原样保留（题目/讲稿/试听控件由复用组件自带），本面自有锚点一律
// data-lesson-conv-*。原生承载步种 = opening/knowledge/final_versions/closing/
// listen_only（S4a）；practice 当前步仍走 fallback 相位：时间轴与圆点列保留，
// 当前步由既有 LessonPanel 以 chrome="none" 无壳形态接在流尾继续（534-D6B1；
// 状态写入方仍是面板；S4b 去接缝）。

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { historyScopePartsFromUIState } from "../../historyScope";
import type { AgentUIState } from "../../types";
import { Message } from "../../components";
import {
  lessonClose,
  lessonContinue,
  lessonEnterStep,
  lessonHint,
  lessonPersona,
  lessonPreference,
  lessonStart,
  lessonState,
  lessonSubmitAnswer,
  lessonSummary,
  lessonVersionsCancel,
  lessonVersionsPrepare,
  lessonVersionsStatus,
  type LessonIdentity
} from "../lessonApi";
import type {
  EnterReceipt,
  GradeSelection,
  LessonSummary,
  PersonaReceipt,
  SessionState,
  StepStateName,
  StepView,
  VersionsStatusReceipt
} from "../types";
import { TeachBodyCard, StepRedoAction } from "../steps";
import type { ActiveStep } from "../lessonReducer";
import { ChoiceQuestion, ScoreClickQuestion } from "../questions";
import { LessonPanel } from "../LessonPanel";
import { ConversationClosingCard, ConversationFinalCard } from "./ConversationStepCards";
import {
  buildDotExcerpts,
  buildDots,
  buildTimeline,
  currentDotItemKey,
  currentStepIDOf,
  enteredStepIDs,
  firstSentence,
  truncateSummary,
  type DotNodeSummary,
  type DotTitleInfo,
  type TimelineDot,
  type TimelineItem
} from "./timeline";
import { LessonDotRail } from "./LessonDotRail";
import "../lesson.css";
import "./conversation.css";

/* ------------------------------------------------------------------ */
/* 可测纯函数：缓存键 / 回执合并 / 只读判定                             */
/* ------------------------------------------------------------------ */

const RECEIPT_CACHE_PREFIX = "vit.lessonConv.receipts.v1";

/** 534-D6B S3 选面开关的 storage 键（缺省对话面；显式设为 "panel"=kill switch）。 */
export const LESSON_SURFACE_STORAGE_KEY = "vit.lessonSurface";

export type LessonSurfaceMode = "panel" | "conversation";

/**
 * 选面开关（534-D6B S3 默认开=对话面）：`?lessonSurface=panel` 或
 * localStorage["vit.lessonSurface"]==="panel" 是显式 kill switch（回滚不重建，
 * LessonPanel 代码全保留）；`?lessonSurface=conversation` 显式开。优先级
 * URL > localStorage > 缺省对话面。纯函数（显式传入 search/storage）以便单测；
 * URL/存储读取失败=诚实回落缺省对话面（URL 可解析时仍按 URL，kill switch
 * 语义不受读失败影响）。
 */
export function lessonSurfaceMode(search: string, storage: Pick<Storage, "getItem"> | null): LessonSurfaceMode {
  let fromQuery = "";
  try {
    const query = search.startsWith("?") ? search.slice(1) : search;
    fromQuery = (new URLSearchParams(query).get("lessonSurface") ?? "").trim().toLowerCase();
  } catch {
    fromQuery = "";
  }
  if (fromQuery === "conversation") return "conversation";
  if (fromQuery === "panel") return "panel";
  let fromStorage = "";
  try {
    fromStorage = (storage?.getItem(LESSON_SURFACE_STORAGE_KEY) ?? "").trim().toLowerCase();
  } catch {
    fromStorage = "";
  }
  if (fromStorage === "panel") return "panel";
  return "conversation";
}

/** 会话内容回执缓存键：含 project_uuid + lesson_id（卡 §三；重载可重建）。 */
export function receiptCacheKey(projectUUID: string, lessonID: string): string {
  return `${RECEIPT_CACHE_PREFIX}:${projectUUID}:${lessonID}`;
}

export function loadReceiptCache(key: string): Record<string, EnterReceipt> {
  try {
    const raw = window.sessionStorage.getItem(key);
    if (!raw) return {};
    const parsed: unknown = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return {};
    return parsed as Record<string, EnterReceipt>;
  } catch {
    // 隐私模式 / 配额 / 脏数据：静默降级为内存缓存（不假装有缓存）。
    return {};
  }
}

export function saveReceiptCache(key: string, receipts: Record<string, EnterReceipt>): void {
  try {
    window.sessionStorage.setItem(key, JSON.stringify(receipts));
  } catch {
    // 配额/隐私模式：缓存失败不影响呈现（内存缓存仍有效）。
  }
}

/**
 * 同一步的 work / review 回执合并：后到回执的 step/preset 覆盖，teach/payload
 * 取「先到者优先的非空字段」——review 回执在 main 相位不附 teach（引擎语义），
 * 用 teach 相位的 work 回执保留讲稿，避免回看丢材料。opener（LESSON-LLM-OPENER-1）
 * 同理保留先到的已生成开场白（review 回执不生成 opener）。
 */
export function mergeReceiptContent(prev: EnterReceipt | undefined, next: EnterReceipt): EnterReceipt {
  if (!prev) return next;
  return {
    ...next,
    teach: next.teach ?? prev.teach,
    payload: next.payload ?? prev.payload,
    preset: next.preset ?? prev.preset,
    opener: next.opener ?? prev.opener
  };
}

/** 本面首段支持的两类步（卡 §四.6：其余步回退 LessonPanel）。 */
export function isConversationStepKind(kind: string): boolean {
  return kind === "opening" || kind === "knowledge";
}

/**
 * 534-D6B S1：会话面内原生承载的步种闭集——在 D6-A 两类之上补成曲两版
 * （final_versions）；S2 补收局（closing）。S4a 补 listen_only（赏析只讲步
 * 同知识点进消息流、不带测验按钮——用户裁定 2026-11-29；引擎 T2/T7 语义
 * listen_only 与 opening 同组 continue=node_done，非 knowledge 步的 teach
 * 按步下发不受相位限定）。practice 仍走 fallback（S4b 去接缝另行落地）。
 */
export function isConversationNativeStepKind(kind: string): boolean {
  return isConversationStepKind(kind) || kind === "final_versions" || kind === "closing" || kind === "listen_only";
}

/** SessionState 步行 → StepView 形（步卡在回执未落地时的兜底视图；零猜测字段）。 */
function stepViewFromRow(row: {
  step_id: string;
  kind: string;
  state: string;
  phase?: string;
  attempt: number;
  result?: string;
}): StepView {
  return {
    step_id: row.step_id,
    kind: row.kind as StepView["kind"],
    state: row.state as StepView["state"],
    phase: (row.phase ?? "") as StepView["phase"],
    attempt: row.attempt ?? 0,
    click_enabled: false,
    ...(row.result ? { result: row.result as StepView["result"] } : {})
  };
}

/** 已提交/已过去的题目只读（不重判、不推进）；当前未完成步可作答。 */
export function questionReadOnly(
  stepID: string,
  currentStepID: string | null,
  row: { state: StepStateName } | null | undefined
): boolean {
  if (!currentStepID || stepID !== currentStepID) return true;
  return row?.state === "done";
}

/* --------------------- 537 人设前置对话（纯函数） --------------------- */

/**
 * 537 人设问候门：返回生效阶段（greeting/q_name/q_persona/q_clarify/done）。
 * 回执不可用（网络失败/非 ok/缺阶段）= "" → 不门（fail-open 沿既有自动开始；
 * 问候/画像只影响表达，不得因读失败阻断乐局进入）。
 */
export function personaGateStage(receipt: PersonaReceipt | null | undefined): string {
  if (!receipt?.ok) return "";
  return (receipt.flow?.stage ?? "").trim();
}

/** 线程是否已含给定文本（chat 拦截回复与已发问题项去重；刷新后线程为空时
 * 已发问题按回执 asked_text 复用——「同一次提问在刷新或重连时复用已发文本」）。 */
export function threadHasText(items: ConversationThreadItem[], text: string): boolean {
  const needle = text.trim();
  if (!needle) return false;
  return items.some((item) => item.kind === "message" && typeof item.text === "string" && item.text.includes(needle));
}

export function resultLabel(result: string | undefined | null): string {
  switch (result) {
    case "correct":
      return "答对";
    case "passed_after_hint":
      return "提示后通过";
    case "failed":
      return "未过（课后可重做）";
    case "passed":
      return "已完成";
    default:
      return "";
  }
}

function feedbackTextFor(item: Extract<TimelineItem, { kind: "node_done" }>): string {
  switch (item.result) {
    case "correct":
      return "答对了，我们继续。";
    case "passed_after_hint":
      return "提示后通过——我们继续。";
    case "failed":
      return "这道题先过，课后可以回来重做。";
    case "passed":
      return "这一步完成，继续。";
    default:
      return "继续。";
  }
}

/* ------------------------------------------------------------------ */
/* 容器                                                                */
/* ------------------------------------------------------------------ */

/**
 * 线程消息项的结构子集（避免 lesson → project 的模块耦合）：ProjectThreadItem[]
 * 结构上可赋给本类型；本面只消费 kind==="message" 的项，其余线程卡不接管。
 */
export type ConversationThreadItem = {
  kind: string;
  id: string;
  author?: string;
  text?: string;
  at?: number;
};

export type LessonConversationProps = {
  conversationUIState?: AgentUIState | null;
  contextPath?: string;
  /** ProjectSurface thread（本面只消费 kind==="message" 的项；其余线程卡不接管）。 */
  thread?: ConversationThreadItem[];
  /** 轮询间隔（默认=lessonSync 的 3s；单测可注入小值）。 */
  pollIntervalMs?: number;
  /** 537：问候选项/跳过经工程对话发送（画像流程推进在 chat 拦截侧）。 */
  onSend?: (text: string) => void;
};

type ConversationPhase = "loading" | "ready" | "error" | "fallback" | "persona";

export function LessonConversation({
  conversationUIState = null,
  contextPath = "",
  thread = [],
  pollIntervalMs,
  onSend
}: LessonConversationProps) {
  const parts = useMemo(
    () => (conversationUIState ? historyScopePartsFromUIState(conversationUIState) : null),
    [conversationUIState]
  );
  // 真栈教训（LessonPanel 532 E-2）：identity 按原始字段 memo，字段不变则恒等——
  // 否则所有依赖它的 useCallback/useEffect 每帧换身份，轮询效应自我放大。
  const identityProjectPath = parts?.projectPath || contextPath;
  const identityProjectUUID = parts?.projectUUID ?? "";
  const identity: LessonIdentity = useMemo(
    () => ({ projectPath: identityProjectPath, projectUUID: identityProjectUUID }),
    [identityProjectPath, identityProjectUUID]
  );
  const identityReady = Boolean(identity.projectPath && identity.projectUUID);

  const [phase, setPhase] = useState<ConversationPhase>("loading");
  const [serverState, setServerState] = useState<SessionState | null>(null);
  const [receipts, setReceipts] = useState<Record<string, EnterReceipt>>({});
  const [error, setError] = useState<{ code: string; message: string } | null>(null);
  const [busy, setBusy] = useState(false);
  // 537 人设前置对话：生效阶段/已发问题文本（问候门数据源=GET persona 回执）。
  const [personaStage, setPersonaStage] = useState("");
  const [personaAsked, setPersonaAsked] = useState("");
  // 进度只启动一次：前置对话完结后的开始序列守卫（同一挂载实例只排队一次；
  // 服务端 start 幂等兜底 resumed=true，但 UI 不重发 E1）。
  const personaStartQueuedRef = useRef(false);
  // 卸载守卫（537）：轮询/回执 promise 在卸载后落地时不再 setState——避免
  // teardown 后的 React 调度任务（vitest 报 unhandled，真栈无此面但语义同向：
  // 卸载后的回执不落任何状态）。
  const aliveRef = useRef(true);
  useEffect(() => {
    aliveRef.current = true;
    return () => {
      aliveRef.current = false;
    };
  }, []);
  const [reviewingItemKey, setReviewingItemKey] = useState<string | null>(null);
  // 回看粒度：点同一环节的任一圆点（节点/出题/反馈事件）都把该 step 节点标为
  // 「回看中」——真栈 s19 的卡可能挂在 node_done 反馈圆点上，只比 item.key 会
  // 出现 reviewing=1 但节点 review 标记 0。
  const [reviewingStepID, setReviewingStepID] = useState<string | null>(null);
  const [selectedKey, setSelectedKey] = useState("");
  const [selectedOrdinals, setSelectedOrdinals] = useState<number[]>([]);
  const [answerHints, setAnswerHints] = useState<Record<string, string>>({});
  // 572：提交快照（本会话内；选项文本用于圆点摘要卡「已提交：B · …」行；重载丢失回落无提交行）。
  const submittedRef = useRef<Record<string, { key: string; optionText: string }>>({});
  const receiptsRef = useRef<Record<string, EnterReceipt>>({});
  // FIX-S19-YUE2-SINGLE-1：S19 单版 YuE2 成曲呈现态（服务端回执权威；生成中/
  // 取消/失败都在本面如实呈现，不再有 A/B 与偏好）。
  const [versionsStatus, setVersionsStatus] = useState<VersionsStatusReceipt | null>(null);
  const [versionsPreparing, setVersionsPreparing] = useState(false);
  const [versionsCancelling, setVersionsCancelling] = useState(false);
  const [versionsListening, setVersionsListening] = useState(false);
  const [versionsListened, setVersionsListened] = useState(false);
  const [versionsError, setVersionsError] = useState<{ code: string; message: string } | null>(null);
  // status 拉取锚：live=`${currentStepID}:versions`（相位离开即清，重进重拉）；
  // 回看=once-per-mount。effect 依赖全是原始值基元，3s 轮询不重拉（532 E-2 教训）。
  const versionsAnchorRef = useRef("");
  const versionsReviewFetchedRef = useRef(false);
  // 534-D6B S2：收局呈现态。close 回执是同挂载内的现场摘要源；重载回看从
  // 既有 E12 /agent/lesson/summary 取（用户裁定 2026-11-29），取不到如实披露。
  const [projectName, setProjectName] = useState("");
  const [closeSaved, setCloseSaved] = useState(false);
  const [closeSummary, setCloseSummary] = useState<LessonSummary | null>(null);
  // close 失败走步卡域专用披露（不落共享 error 槽——槽会被下一次成功轮询清掉，
  // 3s 内消失的报错不满足「close 失败如实报错」；面板语义=错误驻留直至重试）。
  const [closeError, setCloseError] = useState<{ code: string; message: string } | null>(null);
  const [reviewSummary, setReviewSummary] = useState<LessonSummary | null>(null);
  const [reviewSummaryError, setReviewSummaryError] = useState("");
  const closingSummaryFetchedRef = useRef(false);
  const rootRef = useRef<HTMLDivElement | null>(null);
  // 已发请求去重（work 按 step:phase、review 按 step；失败释放可重试）。
  const fetchedRef = useRef<Set<string>>(new Set());
  const cacheKeyRef = useRef("");
  const cacheLoadedRef = useRef(false);

  const applyReceipt = useCallback((receipt: EnterReceipt) => {
    const stepID = receipt.step.step_id;
    setReceipts((previous) => {
      const merged = { ...previous, [stepID]: mergeReceiptContent(previous[stepID], receipt) };
      receiptsRef.current = merged;
      return merged;
    });
  }, []);

  const fetchWorkReceipt = useCallback(
    async (stepID: string, phaseName: string) => {
      const key = `work:${stepID}:${phaseName}`;
      if (fetchedRef.current.has(key)) return;
      fetchedRef.current.add(key);
      try {
        const receipt = await lessonEnterStep(identity, stepID, "work");
        if (!aliveRef.current) return; // 卸载后的回执不落任何状态（537 卸载守卫）
        if (receipt.ok) {
          applyReceipt(receipt);
        } else {
          fetchedRef.current.delete(key);
        }
      } catch {
        fetchedRef.current.delete(key);
      }
    },
    [identity, applyReceipt]
  );

  const fetchReviewReceipt = useCallback(
    async (stepID: string) => {
      const key = `review:${stepID}`;
      if (fetchedRef.current.has(key)) return;
      fetchedRef.current.add(key);
      try {
        const receipt = await lessonEnterStep(identity, stepID, "review");
        if (!aliveRef.current) return; // 卸载后的回执不落任何状态（537 卸载守卫）
        if (receipt.ok) {
          applyReceipt(receipt);
        } else {
          fetchedRef.current.delete(key);
        }
      } catch {
        fetchedRef.current.delete(key);
      }
    },
    [identity, applyReceipt]
  );

  // 服务端 state 回执 → 呈现态（progress authority 只在这里读取）。
  const syncFromServer = useCallback(
    (next: SessionState) => {
      if (!aliveRef.current) return; // 卸载后的回执不落任何状态（537 卸载守卫）
      setServerState(next);
      if (!cacheLoadedRef.current && next.lesson_id) {
        cacheLoadedRef.current = true;
        const key = receiptCacheKey(next.project_uuid || identityProjectUUID, next.lesson_id);
        cacheKeyRef.current = key;
        const cached = loadReceiptCache(key);
        if (Object.keys(cached).length > 0) {
          setReceipts((previous) => ({ ...cached, ...previous }));
        }
      }
      const current = currentStepIDOf(next.steps);
      const row = current ? next.steps.find((entry) => entry.step_id === current) ?? null : null;
      if (!current || !row) {
        // 无 active 步（课完/未开始）：时间轴自己呈现已发生事实。
        setPhase("ready");
        return;
      }
      if (!isConversationNativeStepKind(row.kind)) {
        // 534-D6B1：opening/knowledge/final_versions/closing/listen_only 之外的
        // 当前步（practice）仍 = fallback 相位——时间轴保留、当前步由流尾
        // chrome="none" 的 LessonPanel 继续（S4b 去接缝另行落地）；对话面在
        // fallback 步不调 E2 work。
        setPhase("fallback");
        return;
      }
      setPhase("ready");
      void fetchWorkReceipt(row.step_id, row.phase ?? "");
    },
    [fetchWorkReceipt, identityProjectUUID]
  );

  const refreshFromServer = useCallback(async () => {
    try {
      const receipt = await lessonState(identity);
      if (!aliveRef.current) return; // 卸载后的回执不落任何状态（537 卸载守卫）
      if (!receipt.ok) {
        setError({ code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "乐局状态读取失败" });
        return;
      }
      if (!receipt.exists || !receipt.state) return;
      setError(null);
      syncFromServer(receipt.state);
    } catch (failure) {
      if (!aliveRef.current) return; // 卸载后的失败不落任何状态（537 卸载守卫）
      setError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
    }
  }, [identity, syncFromServer]);

  // 进入/恢复唯一序列：E13 state →（无会话时）537 画像问候门 →（流程未完结=
  // persona 相位挂起等待；完结或回执不可用 fail-open 才继续）E1 start → 再读
  // E13 → E2 enter(work)。问候与人设是工程前置对话：零课程写入、不启动首节点。
  const ensureLessonSession = useCallback(
    async (isLive: () => boolean): Promise<void> => {
      try {
        const first = await lessonState(identity);
        let next = first.ok && first.exists && first.state ? first.state : null;
        if (!next) {
          const persona = await lessonPersona(identity).catch(() => null);
          const stage = personaGateStage(persona);
          if (stage && stage !== "done") {
            if (isLive()) {
              setPersonaStage(stage);
              setPersonaAsked((persona?.flow?.asked_text ?? "").trim());
              setPhase("persona");
            }
            return;
          }
          const start = await lessonStart(identity, "");
          if (!start.ok) {
            if (isLive()) {
              setError({
                code: start.error?.code ?? "unknown",
                message: start.error?.message ?? "开始课程失败"
              });
              setPhase("error");
            }
            return;
          }
          const second = await lessonState(identity);
          next = second.ok && second.exists && second.state ? second.state : null;
        }
        if (!isLive()) return;
        if (!next) {
          setError({ code: "lesson_state_missing", message: "乐局状态回执缺少 state——不伪造会话" });
          setPhase("error");
          return;
        }
        syncFromServer(next);
      } catch (failure) {
        if (isLive()) {
          setError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
          setPhase("error");
        }
      }
    },
    [identity, syncFromServer]
  );

  useEffect(() => {
    if (!identityReady) return;
    let disposed = false;
    void ensureLessonSession(() => !disposed);
    return () => {
      disposed = true;
    };
  }, [identityReady, ensureLessonSession]);

  // 只读轮询：agent 在对话里经 lesson.* 工具推进后对齐（静默失败，不打断）。
  // 534-D6B S2：completed（ready 相位且无 active 步，服务端权威）后停轮询——
  // 课已收局，没有可对齐的推进（面板 closedRef 同语义；越域登记 5 的落地）。
  const sessionComplete = phase === "ready" && serverState !== null && currentStepIDOf(serverState.steps) === null;
  useEffect(() => {
    if (phase !== "ready" && phase !== "fallback") return;
    if (sessionComplete) return;
    let disposed = false;
    let inFlight = false;
    const timer = window.setInterval(
      () => {
        if (disposed || inFlight) return;
        inFlight = true;
        void refreshFromServer().finally(() => {
          inFlight = false;
        });
      },
      pollIntervalMs ?? 3000
    );
    return () => {
      disposed = true;
      window.clearInterval(timer);
    };
  }, [phase, sessionComplete, refreshFromServer, pollIntervalMs]);

  // 537：前置对话相位轮询画像流程。完结（用户选直接开始/一次说齐/跳过——推进
  // 由 chat 拦截侧写穿同一份工程级状态）→ 恰好一次进入既有开始序列；或服务端
  // 已开始（已有进度的乐局按原进度恢复）→ 直接对齐，不再 start。
  useEffect(() => {
    if (phase !== "persona") return;
    let disposed = false;
    let inFlight = false;
    const timer = window.setInterval(
      () => {
        if (disposed || inFlight) return;
        inFlight = true;
        void (async () => {
          try {
            const receipt = await lessonPersona(identity);
            if (disposed) return;
            if (!receipt.ok) return; // 轮询失败静默（下轮重试；不打断前置对话）
            const stage = (receipt.flow?.stage ?? "").trim();
            setPersonaStage(stage);
            setPersonaAsked((receipt.flow?.asked_text ?? "").trim());
            if ((stage === "done" || receipt.started === true) && !personaStartQueuedRef.current) {
              personaStartQueuedRef.current = true;
              setPhase("loading");
              // 用组件级 aliveRef 而非本效应闭包的 disposed：setPhase("loading")
              // 会让本效应重跑并 dispose 旧闭包——开始序列必须活到 ready 落定。
              await ensureLessonSession(() => aliveRef.current);
            }
          } catch {
            // 静默：下轮重试（前置对话不被网络抖动打断）。
          } finally {
            inFlight = false;
          }
        })();
      },
      pollIntervalMs ?? 3000
    );
    return () => {
      disposed = true;
      window.clearInterval(timer);
    };
  }, [phase, identity, ensureLessonSession, pollIntervalMs]);

  // 会话内 + sessionStorage 内容缓存（重载重建已发材料；不补造未发送内容）。
  useEffect(() => {
    if (!cacheLoadedRef.current || !cacheKeyRef.current) return;
    saveReceiptCache(cacheKeyRef.current, receipts);
  }, [receipts]);

  const threadMessages = useMemo(
    () =>
      thread
        .filter((item) => item.kind === "message")
        .map((item) => ({
          id: item.id,
          author: item.author === "user" ? ("user" as const) : ("vit" as const),
          text: typeof item.text === "string" ? item.text : "",
          at: typeof item.at === "number" && Number.isFinite(item.at) ? item.at : undefined
        })),
    [thread]
  );
  const timeline = useMemo(
    () => buildTimeline(serverState?.events ?? [], threadMessages),
    [serverState, threadMessages]
  );

  const steps = serverState?.steps ?? [];
  const currentStepID = currentStepIDOf(steps);
  // S1：当前步的种/相位基元（effect 依赖用原始值；轮询换 serverState 对象不重触发）。
  // status 只读探测（面板 fetchVersionsStatus 同语义）：失败=保留旧值
  // （不把已呈现的可听面误降级），错误经生成路径如实显形。
  const fetchVersionsStatus = useCallback(async () => {
    try {
      const receipt: VersionsStatusReceipt = await lessonVersionsStatus(identity);
      if (!aliveRef.current) return;
      setVersionsStatus((previous) => (receipt.ok ? receipt : previous));
    } catch {
      // 网络失败保留旧值；下一次锚定变化/生成动作会再拉。
    }
  }, [identity]);
  const currentStepRow = currentStepID ? steps.find((entry) => entry.step_id === currentStepID) ?? null : null;
  const currentStepKind = currentStepRow?.kind ?? "";
  const currentStepPhase = currentStepRow?.phase ?? "";

  // 600 LESSON-HINT-RELOAD-1：刷新/重进工程后，当前步 attempt>=1 且本次组件内存
  // 没有该步具体提示时，经既有只读 E5 hint（POST /agent/lesson/hint，引擎已实现）
  // 恢复具体提示——与提交回执 hint 同一呈现位置（answerHints 键 `${step}:${attempt}`，
  // 由 renderItem 的 attempt_wrong 分支消费）。纪律：
  //   · 不覆盖已有本次反馈：内存已有该 key 的 hint 时直接跳过，不请求也不替换；
  //   · 不重复请求：每个 step:attempt 只读恢复一次（重挂=新的刷新/重进，才重试）；
  //   · available=false / 请求失败 → 保持通用兜底（fail-honest 不造假、不阻塞课程）；
  //   · 只在当前步是 knowledge（出题步）时恢复；不改判分/回执/相位推进。
  const hintRestoreRef = useRef<Set<string>>(new Set());
  const currentStepAttempt = currentStepRow?.attempt ?? 0;
  useEffect(() => {
    if (phase !== "ready") return;
    if (currentStepKind !== "knowledge" || !currentStepID || currentStepAttempt < 1) return;
    const key = `${currentStepID}:${currentStepAttempt}`;
    if (hintRestoreRef.current.has(key)) return;
    if ((answerHints[key] ?? "") !== "") return;
    hintRestoreRef.current.add(key);
    void (async () => {
      try {
        const receipt = await lessonHint(identity);
        if (!aliveRef.current) return;
        const restored = receipt.ok && receipt.available && typeof receipt.hint === "string" ? receipt.hint.trim() : "";
        if (!restored) return;
        // 恢复值为只读补显：并发落地的提交回执（同 key）优先，不覆盖。
        setAnswerHints((previous) => (previous[key] ? previous : { ...previous, [key]: restored }));
      } catch {
        // 只读恢复失败：保持通用兜底；下一次刷新/重进再试（不打断课程）。
      }
    })();
  }, [phase, identity, currentStepID, currentStepKind, currentStepAttempt, answerHints]);
  // 已入流时间轴里是否存在成曲节点（回看只读呈现需要 status 数据源）。
  const hasFinalNode = useMemo(
    () =>
      enteredStepIDs(timeline.items).some(
        (stepID) => steps.find((entry) => entry.step_id === stepID)?.kind === "final_versions"
      ),
    [timeline, steps]
  );
  // FIX-S19-YUE2-SINGLE-1：偏好展示随单版下线（旧 records.preference 不再渲染）。

  // S1：versions status 拉取锚（面板 entryNonce 语义的会话面等价物）。
  // live=当前步 final_versions 且 versions 相位：锚 `${stepID}:versions` 变化才拉
  // （相位离开即清锚，重进重拉）；当前步成曲但非 versions 相位（brief）不拉。
  // 其余场合（已过该步的回看/重载）once-per-mount 补拉一次。依赖全是原始值
  // 基元 → 3s 轮询不重拉。
  useEffect(() => {
    if (currentStepKind === "final_versions" && currentStepPhase === "versions" && currentStepID) {
      const anchor = `${currentStepID}:versions`;
      if (versionsAnchorRef.current !== anchor) {
        versionsAnchorRef.current = anchor;
        void fetchVersionsStatus();
      }
      return;
    }
    versionsAnchorRef.current = "";
    if (hasFinalNode && currentStepKind !== "final_versions" && !versionsReviewFetchedRef.current) {
      versionsReviewFetchedRef.current = true;
      void fetchVersionsStatus();
    }
  }, [hasFinalNode, currentStepID, currentStepKind, currentStepPhase, fetchVersionsStatus]);

  // S2：收局回看上下文（时间轴已有收局节点且它不是「活当前步」）。
  const hasClosingReview = useMemo(() => {
    for (const stepID of enteredStepIDs(timeline.items)) {
      const row = steps.find((entry) => entry.step_id === stepID);
      if (row?.kind !== "closing") continue;
      if (stepID === currentStepID && row.state !== "done") continue;
      return true;
    }
    return false;
  }, [timeline, steps, currentStepID]);

  // S2：重载回看收局步——摘要从既有 E12 /agent/lesson/summary 取（用户裁定
  // 2026-11-29「也可以」第 1 项）；同挂载内已有 close 回执摘要则不重复取；
  // 取不到→如实披露（不编造摘要行）。
  useEffect(() => {
    if (!hasClosingReview || closeSummary || closingSummaryFetchedRef.current) return;
    closingSummaryFetchedRef.current = true;
    lessonSummary(identity)
      .then((receipt) => {
        if (!aliveRef.current) return;
        setReviewSummary(receipt);
      })
      .catch((failure) => {
        if (!aliveRef.current) return;
        setReviewSummaryError(failure instanceof Error ? failure.message : String(failure));
      });
  }, [hasClosingReview, closeSummary, identity]);

  const titles = useMemo(() => {
    const out: Record<string, DotTitleInfo> = {};
    for (const stepID of enteredStepIDs(timeline.items)) {
      const receipt = receipts[stepID];
      const row = steps.find((entry) => entry.step_id === stepID);
      out[stepID] = { title: receipt?.step.title, kind: receipt?.step.kind ?? row?.kind };
    }
    return out;
  }, [timeline, receipts, steps]);

  // 534-D6B1-RAIL-2：摘要卡内容由容器生成（呈现面不读 YAML/不拼 ID）——节点标题取
  // enter_step 回执的 step.title，正文取学生实际看到的第一句（LESSON-LLM-OPENER-1：
  // 有 opener 用 opener，否则 teach.text）并截断 80 字；无内容留空。
  const nodeSummaries = useMemo(() => {
    const out: Record<string, DotNodeSummary> = {};
    for (const stepID of enteredStepIDs(timeline.items)) {
      const receipt = receipts[stepID];
      const spoken = (receipt?.opener ?? "").trim() || receipt?.teach?.text || "";
      out[stepID] = {
        title: (receipt?.step.title ?? "").trim(),
        text: truncateSummary(firstSentence(spoken))
      };
    }
    return out;
  }, [timeline, receipts]);

  // 572：圆点摘要卡节选（按步种归集该步的真实内容行；buildDotExcerpts 纯函数）。
  const dotExcerpts = useMemo(
    () =>
      buildDotExcerpts(timeline.items, {
        receipts,
        records: serverState?.records ?? [],
        answerHints,
        submitted: submittedRef.current,
        versionsStatus,
        projectName,
        closeSaved
      }),
    [timeline, receipts, serverState, answerHints, versionsStatus, projectName, closeSaved]
  );
  const dots = useMemo(
    () => buildDots(timeline.items, { currentStepID, titles, reviewingItemKey, nodeSummaries, excerpts: dotExcerpts }),
    [timeline, currentStepID, titles, reviewingItemKey, nodeSummaries]
  );

  // 过去节点内容：enter_step(step_id, "review") 只读回执，按 step_id 去重缓存。
  // 只读：不提交、不 continue、不写课程状态；缓存键含 project_uuid+lesson_id。
  // 534-D6B S1：final_versions/closing 过去节点同样经 review 回执重建（步卡
  // 只读呈现与圆点标题的数据源）。S4a：listen_only 过去节点同路（一次回执就够）。
  useEffect(() => {
    if (!serverState) return;
    const current = currentStepIDOf(serverState.steps);
    for (const stepID of enteredStepIDs(timeline.items)) {
      if (stepID === current) continue;
      const row = serverState.steps.find((entry) => entry.step_id === stepID);
      if (!row || !isConversationNativeStepKind(row.kind)) continue;
      const cached = receipts[stepID];
      // opening/赏析/成曲/收局步一次回执就够；knowledge 步还必须拿到题目载荷（review 补）。
      if (cached && (row.kind !== "knowledge" || cached.payload)) continue;
      void fetchReviewReceipt(stepID);
    }
  }, [serverState, timeline, receipts, fetchReviewReceipt]);
  const unknownCount = useMemo(
    () => Object.values(timeline.unknownEventKinds).reduce((sum, value) => sum + value, 0),
    [timeline]
  );

  const runAction = useCallback(
    async (task: () => Promise<void>) => {
      setBusy(true);
      setError(null);
      try {
        await task();
      } catch (failure) {
        setError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      } finally {
        setBusy(false);
      }
    },
    []
  );

  // 唯一推进动作：既有 E7 continue（开场「开始」/ 知识点「开始测验」同源；
  // UI 不自行造题、不本地推相位——出题以 question_presented 事件到达为准）。
  const handleContinue = useCallback(() => {
    void runAction(async () => {
      const receipt = await lessonContinue(identity);
      if (!receipt.ok) {
        setError({ code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "继续失败" });
        return;
      }
      await refreshFromServer();
    });
  }, [identity, refreshFromServer, runAction]);

  // 537：问候选项与跳过经工程对话发送（直接开始/先聊两句/跳过=chat 拦截侧的
  // 封闭选词；画像流程推进在服务端同一份工程级状态，本面按 persona 轮询对齐）。
  const handlePersonaSend = useCallback(
    (text: string) => {
      if (!onSend) return;
      onSend(text);
    },
    [onSend]
  );

  const handleSubmitAnswer = useCallback(
    (selection: GradeSelection) => {
      const stepID = currentStepID;
      if (!stepID) return;
      void runAction(async () => {
        const receipt = await lessonSubmitAnswer(identity, selection, stepID);
        if (!receipt.ok) {
          setError({ code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "提交失败" });
          return;
        }
        if (receipt.outcome === "hint" && receipt.hint) {
          const attempt = receipt.attempt ?? 0;
          setAnswerHints((previous) => ({ ...previous, [`${stepID}:${attempt}`]: receipt.hint as string }));
        }
        // 572：记录提交快照（摘要卡「已提交：key · 选项文字」行）。经 receiptsRef
        // 读当前回执——handler 的 useCallback 闭包会持有旧渲染的 receipts
        //（deps 不含 receipts，teach 相位创建的闭包 payload 未到）。
        if (typeof selection.choice_key === "string" && selection.choice_key !== "") {
          const optionText = receiptsRef.current[stepID]?.payload?.options?.[selection.choice_key];
          if (typeof optionText === "string" && optionText !== "") {
            submittedRef.current = { ...submittedRef.current, [stepID]: { key: selection.choice_key, optionText } };
          }
        }
        setSelectedKey("");
        setSelectedOrdinals([]);
        await refreshFromServer();
      });
    },
    [currentStepID, identity, refreshFromServer, runAction]
  );

  /* ------------------- FIX-S19-YUE2-SINGLE-1：成曲单版（YuE2/S19 面） ------------------- */

  // 「生成 YuE2 成曲」（显式触发；面板 prepareVersions 同语义）：同步生成可能
  // 数十秒到数分钟——在飞期间显示生成中；成败都重拉 status（失败码/文案经
  // status.last_error 如实披露）。versions_cancelled=用户取消，按取消态呈现。
  const handleGenerateVersions = useCallback(() => {
    void runAction(async () => {
      setVersionsPreparing(true);
      setVersionsError(null);
      // 新一次生成 = 新的一条成曲（旧「已听过」不再成立）。
      setVersionsListened(false);
      setVersionsListening(false);
      try {
        const receipt = await lessonVersionsPrepare(identity);
        await fetchVersionsStatus();
        if (!receipt.ok) {
          setVersionsError({
            code: receipt.error?.code ?? "unknown",
            message: receipt.error?.message ?? "生成失败"
          });
        }
      } catch (failure) {
        setVersionsError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      } finally {
        setVersionsPreparing(false);
      }
    });
  }, [identity, fetchVersionsStatus, runAction]);

  // 取消生成（幂等）：在飞 prepare 以 versions_cancelled 收口；UI 不伪造成功。
  const handleCancelVersions = useCallback(() => {
    void runAction(async () => {
      setVersionsCancelling(true);
      try {
        await lessonVersionsCancel(identity);
      } catch {
        // 取消失败不伪造；生成中态由在飞 prepare 的终态收口。
      } finally {
        setVersionsCancelling(false);
      }
    });
  }, [identity, runAction]);

  // 「我听过了」= S19 单版完成确认（POST preference preferred="listened"；
  // 成功 record.result=passed、next_step=s20 → refresh 让服务端事件推进）。
  const handleVersionsListened = useCallback(() => {
    void runAction(async () => {
      setVersionsListening(true);
      try {
        const receipt = await lessonPreference(identity, "listened");
        if (!receipt.ok) {
          setVersionsError({
            code: receipt.error?.code ?? "unknown",
            message: receipt.error?.message ?? "记录「我听过了」失败"
          });
          return;
        }
        setVersionsListened(true);
        await refreshFromServer();
      } catch (failure) {
        setVersionsError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      } finally {
        setVersionsListening(false);
      }
    });
  }, [identity, refreshFromServer, runAction]);

  /* --------------------- 534-D6B S2：收局（E9 面） --------------------- */

  // 收局保存（面板 closeLesson 同语义）：close 回执是同挂载内的现场摘要源；
  // 失败在步卡域如实报错并驻留（重试前不清）、不伪造完成（已存徽标缺席）；
  // 成功后 refresh 让服务端 completed 权威落地（无 active 步 → 只读轮询停止）。
  const handleCloseLesson = useCallback(() => {
    void runAction(async () => {
      setCloseError(null);
      try {
        const receipt = await lessonClose(identity, projectName);
        if (!receipt.ok) {
          setCloseError({ code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "保存失败" });
          return;
        }
        setCloseSaved(true);
        setCloseSummary(receipt.summary ?? null);
        await refreshFromServer();
      } catch (failure) {
        setCloseError({ code: "network", message: failure instanceof Error ? failure.message : String(failure) });
      }
    });
  }, [identity, projectName, refreshFromServer, runAction]);

  const scrollToElement = useCallback((element: Element | null) => {
    if (!element) return;
    const target = element as HTMLElement;
    if (typeof target.scrollIntoView === "function") {
      target.scrollIntoView({ block: "center" });
    }
  }, []);

  const handleSelectDot = useCallback(
    (dot: TimelineDot) => {
      const root = rootRef.current;
      if (!root) return;
      if (dot.current) {
        // 点当前进度圆点 = 回到最新（清回看位置）。
        setReviewingItemKey(null);
        setReviewingStepID(null);
        const host = root.closest("[data-project-thread]") as HTMLElement | null;
        if (host && typeof host.scrollTo === "function") {
          host.scrollTo({ top: host.scrollHeight });
        }
        return;
      }
      setReviewingItemKey(dot.itemKey);
      setReviewingStepID(dot.stepID || null);
      if (dot.kind === "question") {
        // 测验空心圆定位到出题消息（题目按 question_presented 时间单独入流）。
        scrollToElement(root.querySelector(`[data-lesson-conv-question-step="${dot.stepID}"]`));
      } else if (dot.stepID) {
        scrollToElement(root.querySelector(`[data-lesson-conv-node="${dot.stepID}"]`));
      } else {
        scrollToElement(root.querySelector(`[data-lesson-conv-item="${dot.itemKey}"]`));
      }
    },
    [scrollToElement]
  );

  // FIX-LESSON-REVIEW-ENTRY-1：已完成环节的显式重做——确认在卡片/步面板内完成，
  // 这里只走既有 POST enter_step {mode:"redo"}，回执落地后按服务端状态刷新。
  const handleRedoStep = useCallback(
    (stepID: string) => {
      if (!stepID) return;
      void runAction(async () => {
        const receipt = await lessonEnterStep(identity, stepID, "redo");
        if (!receipt.ok) {
          setError({ code: receipt.error?.code ?? "unknown", message: receipt.error?.message ?? "重做失败" });
          return;
        }
        applyReceipt(receipt);
        setReviewingItemKey(null);
        setReviewingStepID(null);
        await refreshFromServer();
      });
    },
    [identity, applyReceipt, refreshFromServer, runAction]
  );
  // 可重做 = 服务端 done 的步（当前/未完成步不显示重做入口）。
  const redoableStepIDs = useMemo(
    () => steps.filter((row) => row.state === "done").map((row) => row.step_id),
    [steps]
  );

  // 571 首次就绪对齐：打开/刷新后把当前步滚入视野、靠底对齐（block:"end" 的
  // 等价显式计算），像聊天窗口那样最新在底部。只启动一次定位过程
  // （revealCurrentRef）；定位 = 校正序列（0/250/500/900/1400ms 五次按实时
  // delta 重滚——历史节点 review 回执陆续落地会把内容撑高，单次对齐会被后续
  // 内容增长推出视口）+ 5 秒守护窗（每秒校正一次，防轮询窗口内的程序性滚动
  // 归零）。定位前/守护期内用户已手动滚动（滚轮/触摸）则永久停止自动校正
  // （userScrolledRef）。practice 走 fallback 相位，沿用 558 的编辑器滚入，
  // 不在此处理；回看跳转仍走 handleSelectDot 既有语义。data-lesson-conv-
  // revealed 记录定位终态（e2e 断言用）。
  const revealCurrentRef = useRef(false);
  const userScrolledRef = useRef(false);
  // 571：贴底已发生（新条目入流=课程推进）→ 对齐校正与守护让位（不再抢滚动）。
  const stickScrolledRef = useRef(false);
  useEffect(() => {
    if (phase !== "ready") return;
    if (revealCurrentRef.current) return;
    const root = rootRef.current;
    const host = root?.closest("[data-project-thread]") as HTMLElement | null;
    if (!root || !host) return;
    const targetSelector = currentStepID
      ? `[data-lesson-conv-node='${currentStepID}']`
      : "[data-lesson-conv-complete]";
    // 当前步回执未落地时步卡内容还没渲染，对齐会过早——等下一轮（回执落地
    // 会重触发本 effect）。无当前步（课完成）直接定位到流尾完成行。
    if (currentStepID && !receipts[currentStepID]) return;
    revealCurrentRef.current = true;
    if (userScrolledRef.current) {
      root.setAttribute("data-lesson-conv-revealed", "skipped-user-scroll");
      return;
    }
    const scrollTargetIntoView = (): void => {
      const target = root.querySelector(targetSelector);
      if (!target) return;
      // 显式 host.scrollTo（与回看跳转 handleSelectDot 同机制）：scrollIntoView
      // 会沿祖先链滚动，工程界面的 overflow 中间层会劫持滚动使 thread 不动
      // （e2e 实测）。靠底对齐 = 目标底边推到 thread 可视底。
      if (typeof host.scrollTo !== "function") return;
      const rect = target.getBoundingClientRect();
      const hostRect = host.getBoundingClientRect();
      const delta = rect.bottom - hostRect.bottom;
      if (Math.abs(delta) > 1) {
        host.scrollTo({ top: host.scrollTop + delta });
      }
    };
    // 注意：本 effect 不做 cleanup 清链——轮询会让 timeline/receipts 换引用，
    // cleanup 会在链跑到一半时把校正序列杀掉（实测）；链与守护窗自终止
    //（≤6.4s），卸载后对 detached DOM 的残余回调无害。
    const delays = [0, 250, 500, 900, 1400];
    let index = 0;
    const runAttempt = () => {
      if (userScrolledRef.current || stickScrolledRef.current) {
        root.setAttribute(
          "data-lesson-conv-revealed",
          userScrolledRef.current ? "skipped-user-scroll" : "done"
        );
        return;
      }
      scrollTargetIntoView();
      index += 1;
      if (index < delays.length) {
        // 用全局 setTimeout（不是 window.setTimeout）：jsdom teardown 会移除
        // window，但已排队的链回调仍会执行；引用 window 会在测试收尾后抛
        // ReferenceError（unhandled，假红）。全局 setTimeout 在浏览器/测试环境
        // 同语义，且对 detached DOM 的残余回调无害（见上注释）。
        setTimeout(runAttempt, delays[index] - delays[index - 1]);
        return;
      }
      root.setAttribute("data-lesson-conv-revealed", "true");
    };
    runAttempt();
  }, [phase, currentStepID, timeline, receipts]);

  // 571 视口变化再校正：宽度变化改变折行与内容高度（1440→1280 实测当前步
  // 下沉 ~22px），resize 防抖 300ms 后按实时 delta 重新靠底对齐；用户手动
  // 滚动豁免同样适用（滚过就不抢）。
  useEffect(() => {
    if (phase !== "ready" || !currentStepID) return;
    let timer: number | null = null;
    const onResize = () => {
      if (userScrolledRef.current) return;
      if (timer !== null) window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        const root = rootRef.current;
        const host = root?.closest("[data-project-thread]") as HTMLElement | null;
        const target = root?.querySelector(`[data-lesson-conv-node='${currentStepID}']`);
        if (!root || !host || !target || typeof host.scrollTo !== "function") return;
        const rect = target.getBoundingClientRect();
        const hostRect = host.getBoundingClientRect();
        const delta = rect.bottom - hostRect.bottom;
        if (Math.abs(delta) > 1) {
          host.scrollTo({ top: host.scrollTop + delta });
        }
      }, 300);
    };
    window.addEventListener("resize", onResize);
    return () => {
      window.removeEventListener("resize", onResize);
      if (timer !== null) window.clearTimeout(timer);
    };
  }, [phase, currentStepID]);

  // 571 用户手动滚动豁免：ready 相位监听主动滚动手势（滚轮/触摸，常驻至卸载/
  // 相位变化）；定位与守护期内用户主动滚动即永久停止自动校正。
  useEffect(() => {
    if (phase !== "ready") return;
    const host = rootRef.current?.closest("[data-project-thread]") as HTMLElement | null;
    if (!host) return;
    const mark = () => {
      userScrolledRef.current = true;
    };
    host.addEventListener("wheel", mark, { passive: true });
    host.addEventListener("touchstart", mark, { passive: true });
    return () => {
      host.removeEventListener("wheel", mark);
      host.removeEventListener("touchstart", mark);
    };
  }, [phase]);

  // 新消息/新节点到达时贴到最新（回看中不打扰）：与既有对话流滚动语义一致。
  // 571：首次定位归上方对齐 effect（首跑只记录基线不滚动），此后新消息才贴底。
  const threadItemCount = timeline.items.length;
  const lastItemCountRef = useRef<number | null>(null);
  useEffect(() => {
    if (phase !== "ready") return;
    if (lastItemCountRef.current === null) {
      lastItemCountRef.current = threadItemCount;
      return;
    }
    if (lastItemCountRef.current === threadItemCount) return;
    lastItemCountRef.current = threadItemCount;
    if (reviewingItemKey) return;
    const host = rootRef.current?.closest("[data-project-thread]") as HTMLElement | null;
    if (host && typeof host.scrollTo === "function") {
      stickScrolledRef.current = true; // 571：课程已推进（新条目入流），对齐/守护让位贴底。
      host.scrollTo({ top: host.scrollHeight });
    }
  }, [phase, threadItemCount, reviewingItemKey]);

  /* ---------------------------- 渲染 ---------------------------- */

  if (phase === "loading") {
    return (
      <div className="lesson-conv" data-lesson-conversation data-lesson-conv-phase="loading">
        正在进入乐局…
      </div>
    );
  }
  if (phase === "error") {
    return (
      <div className="lesson-conv" data-lesson-conversation data-lesson-conv-phase="error" data-lesson-conv-error={error?.code ?? "unknown"}>
        <p className="lesson-error">{error?.message ?? "乐局会话面不可用"}</p>
        <button type="button" className="v5-btn v5-btn--secondary" data-lesson-conv-retry onClick={() => void refreshFromServer()}>
          重试
        </button>
      </div>
    );
  }
  // 537 人设前置对话相位：问候 + 选项（直接开始/先聊两句）或已发问题复用 +
  // 跳过。推进全部经工程对话（onSend → chat 拦截侧）；本面零课程写入。已发
  // 问题与线程回复去重（线程已含则不重复渲染项）；刷新后线程为空 → 按回执
  // asked_text 复用同一次提问文本。
  if (phase === "persona") {
    const askedVisible = personaStage !== "greeting" && personaAsked !== "" && !threadHasText(thread, personaAsked);
    return (
      <div
        ref={rootRef}
        className="lesson-conv"
        data-lesson-conversation
        data-lesson-conv-phase="persona"
        data-lesson-conv-persona-stage={personaStage}
      >
        <div className="lesson-conv-layout">
          <div className="lesson-conv-stream" data-lesson-conv-stream>
            {personaStage === "greeting" ? (
              <div className="lesson-conv-line" data-lesson-conv-greeting data-lesson-conv-item="persona-greeting">
                <Message author="vit">你好，我是 Vit。这一局已经备好了——想直接开始，还是先聊两句？</Message>
              </div>
            ) : null}
            {threadMessages.map((item) => (
              <div
                key={item.id}
                className="lesson-conv-line"
                data-lesson-conv-item={`persona-msg:${item.id}`}
                data-lesson-conv-message={item.id}
              >
                <Message author={item.author}>{item.text}</Message>
              </div>
            ))}
            {askedVisible ? (
              <div
                className="lesson-conv-line"
                data-lesson-conv-persona-asked
                data-lesson-conv-persona-text={personaAsked}
                data-lesson-conv-item="persona-asked"
              >
                <Message author="vit">{personaAsked}</Message>
              </div>
            ) : null}
            <div className="lesson-conv-actions" data-lesson-conv-persona-actions>
              {personaStage === "greeting" ? (
                <>
                  <button
                    type="button"
                    className="v5-btn v5-btn--primary lesson-conv-action"
                    data-lesson-conv-start-direct
                    disabled={!onSend}
                    onClick={() => handlePersonaSend("直接开始")}
                  >
                    直接开始
                  </button>
                  <button
                    type="button"
                    className="v5-btn v5-btn--secondary lesson-conv-action"
                    data-lesson-conv-chat-first
                    disabled={!onSend}
                    onClick={() => handlePersonaSend("先聊两句")}
                  >
                    先聊两句
                  </button>
                </>
              ) : (
                <button
                  type="button"
                  className="v5-btn v5-btn--secondary lesson-conv-action"
                  data-lesson-conv-persona-skip
                  disabled={!onSend}
                  onClick={() => handlePersonaSend("跳过")}
                >
                  跳过，用默认开始
                </button>
              )}
            </div>
            {error ? (
              <div className="lesson-error" data-lesson-conv-error={error.code}>
                {error.message}
              </div>
            ) : null}
          </div>
        </div>
      </div>
    );
  }
  // 534-D6B1：fallback 相位的渲染体在 renderItem 定义之后（见文件末尾）——
  // 它复用同一套 renderItem，并在流尾挂 chrome="none" 的课程面板。

  // 534-D6B S1/S2：成曲两版/收局步卡——当前步（未完成）可交互；过去步/已完成步
  // 只读（mode 复写 review 注入复用组件）。视图取 work/review 回执的 step，回执未
  // 落地时用 state.steps 行兜底（零猜测字段）；两者皆缺（不应发生）不出卡。
  const renderStepCard = (stepID: string, kind: string, isCurrent: boolean, done: boolean) => {
    if (kind !== "final_versions" && kind !== "closing") return null;
    const row = steps.find((entry) => entry.step_id === stepID) ?? null;
    const receipt = receipts[stepID] ?? null;
    const readonly = !isCurrent || done;
    const view = receipt?.step ?? (row ? stepViewFromRow(row) : null);
    if (!view) return null;
    const activeStep: ActiveStep = {
      view,
      payload: null,
      teach: receipt?.teach ?? null,
      mode: readonly ? "review" : "work",
      presetApplied: false
    };
    if (kind === "closing") {
      return (
        <ConversationClosingCard
          step={activeStep}
          busy={busy}
          readonly={readonly}
          projectName={projectName}
          onProjectNameChange={setProjectName}
          onClose={handleCloseLesson}
          lessonSaved={closeSaved || done}
          summary={closeSummary ?? reviewSummary}
          summaryUnavailable={reviewSummaryError}
          closeError={closeError}
        />
      );
    }
    return (
      <ConversationFinalCard
        step={activeStep}
        busy={busy}
        readonly={readonly}
        status={versionsStatus}
        preparing={versionsPreparing}
        cancelling={versionsCancelling}
        error={versionsError}
        listening={versionsListening}
        listened={versionsListened}
        onGenerate={handleGenerateVersions}
        onCancel={handleCancelVersions}
        onListened={handleVersionsListened}
        onContinue={handleContinue}
        onRedo={done ? () => handleRedoStep(stepID) : undefined}
      />
    );
  };

  const renderNode = (item: Extract<TimelineItem, { kind: "node" }>) => {
    const stepID = item.stepID;
    const row = steps.find((entry) => entry.step_id === stepID) ?? null;
    const receipt = receipts[stepID] ?? null;
    const kind = receipt?.step.kind ?? row?.kind ?? "knowledge";
    const title = receipt?.step.title ?? stepID;
    const isCurrent = stepID === currentStepID;
    const done = row?.state === "done";
    const phaseName = row?.phase ?? receipt?.step.phase ?? "";
    const reviewing =
      reviewingItemKey === item.key || (reviewingStepID !== null && reviewingStepID === stepID);
    // LESSON-LLM-OPENER-1（C 层）：有现场开场白时优先呈现，讲稿正文置空避免重复；
    // 要点列表在会话面一律不呈现（用户反馈「要点列表生硬」——正文/谱例/试听/图片
    // 照旧；面板渲染与 steps.tsx 不动）。
    const opener = (receipt?.opener ?? "").trim();
    const teachForNode = receipt?.teach
      ? { ...receipt.teach, text: opener ? "" : receipt.teach.text, points: [] }
      : null;
    // 呈现纪律（534-D6A lead 裁定）：节点=Vit 的一段话——可见正文只有第一人称
    // 讲稿/要点/材料附件与动作；节点标题只进 aria-label / 圆点无障碍名，不做
    // 可见栏目标题、不套面板卡片 Chrome。题目/反馈按事件时间另起消息项，
    // 保证「按时间排列」（不把后到的题目塞回节点块内）。
    return (
      <section
        key={item.key}
        className="lesson-conv-node v5-message v5-message--vit"
        aria-label={title}
        data-lesson-conv-node={stepID}
        data-lesson-conv-node-title={title}
        data-lesson-conv-node-kind={kind}
        data-lesson-conv-node-current={isCurrent ? "true" : "false"}
        data-lesson-conv-node-state={row?.state ?? ""}
        data-lesson-conv-item={item.key}
        data-message-author="vit"
      >
        {reviewing ? (
          <span className="lesson-conv-review-badge" data-lesson-conv-review>
            回看中
          </span>
        ) : null}
        {opener ? (
          <p className="lesson-conv-speech" data-lesson-conv-opener>
            {opener}
          </p>
        ) : null}
        {teachForNode ? <TeachBodyCard teach={teachForNode} identity={identity} variant="conversation" /> : null}
        {renderStepCard(stepID, kind, isCurrent, done)}
        {isCurrent && !done && kind === "opening" ? (
          <button
            type="button"
            className="v5-btn v5-btn--primary lesson-conv-action"
            data-lesson-conv-start
            disabled={busy}
            onClick={handleContinue}
          >
            开始
          </button>
        ) : null}
        {isCurrent && !done && kind === "knowledge" && phaseName === "teach" ? (
          <button
            type="button"
            className="v5-btn v5-btn--primary lesson-conv-action"
            data-lesson-conv-start-quiz
            disabled={busy}
            onClick={handleContinue}
          >
            开始测验
          </button>
        ) : null}
        {isCurrent && !done && kind === "listen_only" ? (
          // 534-D6B S4a：赏析只讲步的推进钮（引擎 T2/T7：continue=node_done）。
          // 用户裁定「不带测验按钮」——本步无「开始测验」入口，文案与面板
          // ListenOnlyStep 的「继续」一致；回看（非当前/已完成）不出此钮。
          <button
            type="button"
            className="v5-btn v5-btn--primary lesson-conv-action"
            data-lesson-conv-continue-listen
            disabled={busy}
            onClick={handleContinue}
          >
            继续
          </button>
        ) : null}
        {/* FIX-LESSON-REVIEW-ENTRY-1：已完成知识点节点直接给「重做本环节」
            （与面板步种同锚点；练习/成曲步分别由 fallback 面板与成曲卡承担）。 */}
        {done && kind === "knowledge" ? <StepRedoAction onRedo={() => handleRedoStep(stepID)} /> : null}
      </section>
    );
  };

  // 出题事件 = 时间轴上的独立消息项（在 question_presented 时刻入流）。同一
  // 步的等价题连发只保留最新一个可提交实例（dots 仍保留每个出题事件圆点）。
  const latestQuestionKeyByStep = new Map<string, string>();
  for (const item of timeline.items) {
    if (item.kind === "question") latestQuestionKeyByStep.set(item.stepID, item.key);
  }

  const renderQuestion = (item: Extract<TimelineItem, { kind: "question" }>) => {
    if (latestQuestionKeyByStep.get(item.stepID) !== item.key) return null;
    const stepID = item.stepID;
    const row = steps.find((entry) => entry.step_id === stepID) ?? null;
    const receipt = receipts[stepID] ?? null;
    const payload = receipt?.payload ?? null;
    const record = serverState?.records.find((entry) => entry.step_id === stepID) ?? null;
    const readonly = questionReadOnly(stepID, currentStepID, row);
    const reviewing = reviewingItemKey === item.key;
    return (
      <div
        key={item.key}
        className="lesson-conv-question"
        data-lesson-conv-question
        data-lesson-conv-question-step={stepID}
        data-lesson-conv-readonly={readonly ? "true" : undefined}
        data-lesson-conv-item={item.key}
      >
        {reviewing ? (
          <span className="lesson-conv-review-badge" data-lesson-conv-review>
            回看中
          </span>
        ) : null}
        {payload ? (
          payload.type === "score_click" ? (
            <ScoreClickQuestion
              payload={payload}
              identity={identity}
              disabled={busy || readonly}
              selectedOrdinals={selectedOrdinals}
              onToggleOrdinal={(ordinal) =>
                setSelectedOrdinals((previous) =>
                  previous.includes(ordinal) ? previous.filter((value) => value !== ordinal) : [...previous, ordinal]
                )
              }
              onSubmit={(ordinals) => handleSubmitAnswer({ click_ordinals: ordinals })}
            />
          ) : (
            <ChoiceQuestion
              payload={payload}
              identity={identity}
              disabled={busy || readonly}
              selectedKey={selectedKey}
              onSelect={setSelectedKey}
              onSubmit={() => handleSubmitAnswer({ choice_key: selectedKey })}
            />
          )
        ) : (
          <p className="lesson-conv-question-pending" data-lesson-conv-question-pending>
            正在准备题目…
          </p>
        )}
        {readonly ? (
          <p className="lesson-conv-question-result" data-lesson-conv-question-result={record?.result ?? ""}>
            已提交：{resultLabel(record?.result) || "已记录"}
          </p>
        ) : null}
      </div>
    );
  };

  const renderItem = (item: TimelineItem) => {
    if (item.kind === "node") return renderNode(item);
    if (item.kind === "question") return renderQuestion(item);
    if (item.kind === "attempt_wrong") {
      const hint = answerHints[`${item.stepID}:${item.attempt}`];
      return (
        <div
          key={item.key}
          className="lesson-conv-feedback"
          data-lesson-conv-feedback="wrong"
          data-lesson-conv-item={item.key}
        >
          {reviewingItemKey === item.key ? (
            <span className="lesson-conv-review-badge" data-lesson-conv-review>
              回看中
            </span>
          ) : null}
          <Message author="vit">{hint ? hint : "还不对——再听一遍，留意刚才听到的音高变化。"}</Message>
        </div>
      );
    }
    if (item.kind === "node_done") {
      // 完成回执按步种分流：只有知识点给一句 Vit 的过渡话；开场/只讲等无题步
      // 的完成由下一节点自然揭示，不写「这一步完成，继续」类系统话术。
      const row = steps.find((entry) => entry.step_id === item.stepID) ?? null;
      const spoken = row?.kind === "knowledge" ? feedbackTextFor(item) : "";
      return (
        <div
          key={item.key}
          className="lesson-conv-feedback"
          data-lesson-conv-feedback="done"
          data-lesson-conv-feedback-step={item.stepID}
          data-lesson-conv-item={item.key}
        >
          {spoken ? <Message author="vit">{spoken}</Message> : null}
        </div>
      );
    }
    return (
      <div
        key={item.key}
        className="lesson-conv-line"
        data-lesson-conv-item={item.key}
        data-lesson-conv-message={item.id}
      >
        {reviewingItemKey === item.key ? (
          <span className="lesson-conv-review-badge" data-lesson-conv-review>
            回看中
          </span>
        ) : null}
        <Message author={item.author}>{item.text}</Message>
      </div>
    );
  };

  // 534-D6B1 fallback：时间轴 + 圆点列保留，当前步的课程面板以 chrome="none"
  // 接在流尾（只渲染当前步正文与动作）。锚点：data-lesson-conv-phase="fallback"
  // 与 data-lesson-conv-fallback-step 原样保留；可见接缝文案已删除。
  if (phase === "fallback") {
    return (
      <div
        ref={rootRef}
        className="lesson-conv lesson-conv--fallback"
        data-lesson-conversation
        data-lesson-conv-phase="fallback"
        data-lesson-conv-fallback-step={currentStepID ?? ""}
      >
        <div className="lesson-conv-layout">
          <div className="lesson-conv-stream" data-lesson-conv-stream>
            {timeline.items.map(renderItem)}
            {unknownCount > 0 ? (
              <p className="lesson-conv-unknown" data-lesson-conv-unknown-events={String(unknownCount)}>
                已忽略 {unknownCount} 条未识别的教学事件（原样保留，未猜测语义）。
              </p>
            ) : null}
            {error ? (
              <div className="lesson-error" data-lesson-conv-error={error.code}>
                {error.message}
              </div>
            ) : null}
            <div className="lesson-conv-embedded" data-lesson-conv-embedded>
              <LessonPanel chrome="none" conversationUIState={conversationUIState} contextPath={contextPath} />
            </div>
          </div>
          <LessonDotRail dots={dots} onSelect={handleSelectDot} onRedo={(dot) => handleRedoStep(dot.stepID)} redoableStepIDs={redoableStepIDs} />
        </div>
      </div>
    );
  }

  const currentDot = currentDotItemKey(dots);
  return (
    <div
      ref={rootRef}
      className="lesson-conv"
      data-lesson-conversation
      data-lesson-conv-phase="ready"
      data-lesson-conv-current-step={currentStepID ?? ""}
      data-lesson-conv-current-dot={currentDot ?? ""}
    >
      <div className="lesson-conv-layout">
        <div className="lesson-conv-stream" data-lesson-conv-stream>
          {timeline.items.map(renderItem)}
          {!currentStepID && serverState ? (
            <p className="lesson-conv-complete" data-lesson-conv-complete>
              本课已完成。
            </p>
          ) : null}
          {unknownCount > 0 ? (
            <p className="lesson-conv-unknown" data-lesson-conv-unknown-events={String(unknownCount)}>
              已忽略 {unknownCount} 条未识别的教学事件（原样保留，未猜测语义）。
            </p>
          ) : null}
          {error ? (
            <div className="lesson-error" data-lesson-conv-error={error.code}>
              {error.message}
            </div>
          ) : null}
        </div>
        <LessonDotRail dots={dots} onSelect={handleSelectDot} onRedo={(dot) => handleRedoStep(dot.stepID)} redoableStepIDs={redoableStepIDs} />
      </div>
    </div>
  );
}

export default LessonConversation;
