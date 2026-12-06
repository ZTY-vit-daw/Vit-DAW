/*
 * UI-PROJECT-1（346）P3 工程内对话主窗 surface（?surface=project）。
 *
 * 组成（卡面）：工程上下文头（标题栏 = i-project + 工程名，v5.1：V 标不进标题栏）
 * + 消息流 + 宏卡四态 + 快照回执/撤销 + A/B 动作行 + 执行轨迹 + 输入框四态。
 * 左缘抽屉（新建/打开）不在本卡目标清单，另卡接入。
 *
 * 语义红线（projectData.ts 同源）：选择 ≠ 应用；「已应用」只来自服务端真实
 * 成功回执；失败显示原因与重试并保留未应用事实；撤销绑定真实 snapshotRef；
 * A/B 只到 ready（开始方式待用户裁定），不伪造播放。
 *
 * 数据（卡面）：live 模式消费真实端点（ui_state / chat / stop_turn，见
 * projectService.ts）；宏/A/B 无 agent 协议 → live 不入口（service 抛错被拦截），
 * 仅 fixture 模式演示且显式标注（卡面 fixture 例外）。不硬编码示例工程名。
 *
 * fixture 接缝：props 传入 ProjectFixtureOverrides 时完全离线（gallery /
 * render-smoke 使用），真实端点零请求；不传即 live 模式。
 */

import { useCallback, useEffect, useMemo, useReducer, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { FormEvent } from "react";
import {
  Button,
  Icon,
  MacroCard,
  Message,
  ProjectBadge,
  SnapshotReceipt,
  StatusCard,
  StatusRing,
  TextField
} from "../components";
import {
  composerStateOf,
  emptyProjectState,
  nextProjectItemID,
  projectThreadItemsFromOutcome,
  reduceProject,
  tutorAnswerKindFromWorkflowData,
  tutorBriefFromWorkflowData,
  tutorMaterialsFromWorkflowData,
  tutorProgressFromSteps,
  tutorProgressFromWorkflowData,
  type ABActionView,
  type MacroCardView,
  type ProjectComposerState,
  type ProjectContextView,
  type ProjectEvent,
  type ProjectService,
  type ProjectSurfaceState,
  type ProjectThreadItem,
  type SnapshotReceiptView,
  type TrajectoryView,
  type TutorMaterialView
} from "./projectData";
import { createProjectLiveService, type ProjectAuthorityService } from "./projectService";
import { abReadyLabel } from "./projectFixtures";
// SIM-MUSIC-WIDGET-1（441）：谱面模型复用 374 scoreworkbench 记谱形状（只读 import）。
import type { ScoreModel } from "../scoreworkbench/model";
// TUTOR-SIM-3（437）：导师进度卡 + 步骤输入卡（对话流内控件；数据只来自 workflow_data）。
// TUTOR-SIM-4（438）：材料卡（midi_clip 装载 / audio schema 位）。
// SIM-MUSIC-WIDGET-1（441）：MidiMaterialCard 谱面展开（MaterialScoreView 卡内挂载）。
import { AudioMaterialCard, MidiMaterialCard, TutorProgressCard, TutorStepCard } from "./TutorWidgets";
// SIM-WIDGET-MOUNT-1（471）：导师面板节奏环节区挂载 BeatPad（tap 测速/演示拍号/
// 应用速度→set_tempo；onResult 反馈位在包装组件内）。消费端包装自包含，
// invoke 走生产缝（/agent/invoke），本 surface 不注入测试替身。
import { BeatPadRhythmCard } from "../beatPad/BeatPadRhythmCard";
import { LessonPanel } from "../lesson/LessonPanel";
// B2-C ACTIVE-AUDITION-CONTEXT-1：最近一次材料试听轨（MaterialAudition 模块单例，
// 起播/status/stop 发布；本工程面订阅并以 ref 持有，send 时随 /agent/chat 透传）。
import {
  activeAuditionContext,
  subscribeActiveAuditionContext
} from "../audioPlayer/MaterialAudition";
// 534-D6B S3：乐局呈现面缺省=对话面（课程内容在对话流）；?lessonSurface=panel
// 或 localStorage["vit.lessonSurface"]==="panel" 是显式 kill switch（挂旧
// LessonPanel，回滚不重建）；gate bound 分支按 lessonSurfaceMode 选面并输出
// data-lesson-surface 锚。
import {
  LessonConversation,
  lessonSurfaceMode,
  type ConversationThreadItem
} from "../lesson/conversation/LessonConversation";
// SHELL-6（池序 367）：工程面交互链复用 launcher 面的桥客户端与纯文案/视图件
//（import-only，零修改 launcher/）。同一 ask_vit_launcher 契约、同一
// vit_governance_required 页内治理载荷——宿主（VitShell LauncherBridge）对
// 整个 webview 生效，不区分 surface；工程面只差订阅与渲染。
import {
  createLauncherBridgeRequestID,
  isLauncherBridgeAvailable,
  postLauncherChooseFile,
  postLauncherDirective,
  postLauncherGovernanceChoice,
  subscribeGovernanceRequests,
  subscribeLauncherResults,
  type LauncherBridgeResult,
  type LauncherGovernanceChoice
} from "../launcher/launcherBridge";
import {
  LAUNCHER_BRIDGE_DIALOG_SHOWN_TEXT,
  LAUNCHER_BRIDGE_UNAVAILABLE_TEXT,
  LAUNCHER_BRIDGE_WAITING_TEXT,
  LAUNCHER_GOVERNANCE_CANCEL_TEXT,
  LAUNCHER_GOVERNANCE_SAVE_TEXT,
  LAUNCHER_GOVERNANCE_SWITCH_TEXT,
  launcherDirectiveResultText,
  launcherDirectiveResultRetryable,
  launcherGovernanceAnsweredText,
  launcherGovernanceHeadline,
  type LauncherDirectiveState
} from "../launcher/launcherData";
import type { LauncherDirective } from "../api/launcher";
import "../styles/tokens.css";
import "../components/components.css";
import "./project.css";
import { NativeFocusHint, WindowLaunchFeedback, isWindowLaunchBusy, useWindowPresentation } from "./loading/windowPresentation";
import { useEntryRail } from "../entry/entryRail";
// CONV-RAIL-1（418，B2a）：对话流左栏树 + 只读预览 + 继续/新对话。
// 数据源=App 注入的 /agent/ui/state 投影；动作走生产缝 /agent/invoke（version.checkout /
// version.branch_create），参数/上下文复用 history/tree 的 historyToolArgs /
// buildHistoryInvokeContext（与 HistoryPane 同一套组装，避免第二套协议）。
import { ConversationRail } from "../entry/ConversationRail";
import {
  conversationActiveBranchName,
  conversationActiveNodeCommitID,
  conversationActiveNodeId,
  conversationBranchMessages,
  conversationHasProjectIdentity,
  nextConversationBranchName,
  type ConversationBranchTarget,
  type ConversationWorktreeStatus,
  type ConversationWorktreeStatusMap
} from "../entry/conversationData";
import { invokeAgent, fetchLessonDocumentStatus, loadLessonDocument } from "../lib/api";
import { buildHistoryInvokeContext, historyToolArgs } from "../history/tree";
import { historyScopePartsFromUIState } from "../historyScope";
import { asRecord, textValue } from "../lib/util";
import type { ActiveAuditionContext, AgentInvokeResponse, AgentUIState, AuthorityMode } from "../types";
// D-PROJECT-AUTHORITY-TOGGLE-1：工程窗 composer 补回权限开关。直接从 topbar 消费
// （不经 ../App 的 re-export），避免 App ↔ ProjectSurface 循环依赖。
import { AuthorityToggle, authoritySwitchNotice } from "../topbar/AuthorityToggle";

export interface ProjectFixtureOverrides {
  /** fixture 工程上下文（离线注入；source 必须为 "fixture"）。 */
  context?: ProjectContextView;
  /** fixture：上下文拉取失败文案（live 上下文不可用态样例）。 */
  contextErrorText?: string;
  /** fixture 初始线程（离线渲染各组件态）。 */
  thread?: ProjectThreadItem[];
  /** fixture 输入禁用（装载中样例）。 */
  inputDisabled?: boolean;
  /** fixture 输入区状态强制样例（仅 gallery 展示；live 不用）。 */
  forceComposerState?: ProjectComposerState;
  /** fixture 服务替身（离线交互；省略 = 纯静态展示）。 */
  service?: ProjectService;
  /** SIM-MUSIC-WIDGET-1（441）：fixture 注入的谱面模型（按材料名索引；gallery/
   * 测试离线注入——装置侧材料文件解析 midiScore.ts 的产物可经此喂入）。 */
  tutorScores?: Record<string, ScoreModel>;
}

export interface ProjectSurfaceProps {
  /** gallery / 渲染烟测 fixture 模式（离线，不出网）。 */
  fixture?: ProjectFixtureOverrides;
  /** 撑满视口（live surface 用）。 */
  fill?: boolean;
  /** SCORE-ENTRY-REACH-1（382）：「打开工作台」入口回调——把谱面/媒体/历史/宏
   * 工作台接进工程面可达旅程（App 级 React 内部切 surface，零导航零重载）。
   * 未传（gallery fixture/独立渲染）=按钮不渲染，行为零变化。 */
  onOpenWorkbench?: () => void;
  /** 查看启动页的工程管理视图；工程保持打开，不能用作退出成功回执。 */
  onViewLauncher?: (projectName: string) => void;
  onOpenSettings?: () => void;
  /** 隐藏的工程页保留本地对话，但不消费工程管理视图的治理请求。 */
  active?: boolean;
  /** CONV-RAIL-1（418）：live App 注入的 /agent/ui/state 投影（含 project_history
   * 对话图 / checkout_blocked）。fixture/gallery/静态渲染不传 → 对话流左栏树与只读
   * 预览不渲染，既有渲染树逐字不变。 */
  conversationUIState?: AgentUIState | null;
  /** CONV-RAIL-1（418）：动作成功后刷新对话流数据（App 重新 fetchUIState；不传=不刷新，
   * 动作成功事实不受刷新失败影响）。 */
  onRefreshConversationState?: () => void | Promise<unknown>;
  /** SIM-MUSIC-WIDGET-1（441）/ SIM-LIVE-SCORE-LINK-1（443）：live 谱面数据接缝
   * （midi_clip 材料装载成功后回读音符序列；未传=无谱面数据，入口不渲染，
   * fail-honest 不伪造）。443 起由 App project surface 容器注入
   * createTutorScoreLoader()（GET /agent/tutor/material_score 回读链）；receipt
   * 带 conversationID——导师会话状态在 surface 内部，调用方无从得知。 */
  tutorScoreLoader?: (
    title: string,
    receipt: { conversationID: string; trackID: string; clipID: string }
  ) => Promise<ScoreModel | null>;
  /** D-PROJECT-AUTHORITY-TOGGLE-1：工程窗当前权限档（App 传服务端权威档；fixture/
   * 旧渲染未传 = manual_confirmation，旧测试/静态渲染树零语义变化）。 */
  authorityMode?: AuthorityMode;
  /** D-PROJECT-AUTHORITY-TOGGLE-1：切换在途/任务运行中锁定（App 传 authorityBusy；
   * surface 自身回复中亦锁定）。未传 = false。 */
  authorityLocked?: boolean;
  /** D-PROJECT-AUTHORITY-TOGGLE-1：切档回调（live 由 App 走既有 /agent/authority，
   * 成功后更新 App state）。返回非空字符串 = 失败原因（surface 用既有 notice 呈现）；
   * 未传 = no-op（fixture/gallery 静态面）。 */
  onAuthorityModeChange?: (mode: AuthorityMode) => void | Promise<string | null | void>;
}

/** 轨迹视图 → 344 StatusCard 三态映射（idle 由 surface 渲染为待机行）。 */
function statusCardState(view: TrajectoryView): "running" | "completed" | "failed" {
  if (view.state === "busy") return "running";
  if (view.state === "done") return "completed";
  return "failed";
}

/** 宿主回执 status → 桥执行态（与 launcher 面同表；未知一律 failed，不静默）。 */
function mapBridgeResultState(status: string): LauncherDirectiveState {
  switch (status) {
    case "opened":
      return "opened";
    case "canceled":
      return "canceled";
    case "unsupported":
      return "unsupported";
    case "dialog_shown":
      return "dialog_shown";
    case "invalid":
      return "invalid";
    case "failed":
      return "failed";
    default:
      return "failed";
  }
}

/** SHELL-6：桥执行块（单活跃执行；终态只来自宿主 vit_launcher_result 回执）。 */
interface ProjectBridgeExecState {
  requestId: string;
  action: string;
  state: LauncherDirectiveState;
  message: string;
}

function bridgeExecStateLabel(state: ProjectBridgeExecState["state"]): string {
  switch (state) {
    case "waiting":
    case "pending":
      return "Vit 执行中…";
    case "opened":
      return "已完成";
    case "canceled":
      return "已取消";
    case "unsupported":
      return "暂未开放";
    case "dialog_shown":
      return "对话框已弹出";
    case "invalid":
      return "指令无效";
    default:
      return "未完成";
  }
}

/**
 * CONV-RAIL-CROSS-1（421）：version.conversation_open 失败文案——如实披露回执里的
 * target_materialized（目标副本是否已物化）与 branch_warning，不静默、不美化失败。
 */
function conversationOpenFailureText(response: AgentInvokeResponse): string {
  const result = asRecord(response.result);
  const parts = [response.error || "打开工作树并继续对话失败。"];
  const materialized = result.target_materialized;
  if (materialized === true || materialized === false) {
    parts.push(`目标副本已物化：${materialized ? "是" : "否"}`);
  } else if (typeof materialized === "string" && materialized.trim()) {
    parts.push(`目标副本物化状态：${materialized.trim()}`);
  }
  const branchWarning = textValue(result.branch_warning, "");
  if (branchWarning) {
    parts.push(`分支提示：${branchWarning}`);
  }
  const switchWarning = textValue(result.switch_autosave_warning, "");
  if (switchWarning) {
    parts.push(`切换前保存提示：${switchWarning}`);
  }
  return parts.join("；");
}

function TrajectoryItem({ view }: { view: TrajectoryView }) {
  if (view.state === "idle") {
    return (
      <p className="v5-project-traj-idle" data-project-trajectory-state="idle">
        <StatusRing state="idle" size={16} />
        <span>{view.title || "待机"}</span>
      </p>
    );
  }
  return (
    <div className="v5-project-traj" data-project-trajectory-state={view.state}>
      <StatusCard
        title={view.title}
        steps={view.steps}
        state={statusCardState(view)}
        failureReason={view.failureReason}
      />
    </div>
  );
}

function ABItem({
  view,
  onPrepare,
  busy
}: {
  view: ABActionView;
  onPrepare: () => void;
  busy: boolean;
}) {
  const label = abReadyLabel(view);
  return (
    <div className="v5-project-ab" data-project-ab-state={view.state}>
      {view.state === "preparing" ? (
        <StatusRing state="busy" size={16} />
      ) : view.state === "ready" ? (
        <Icon name="i-done" size={16} />
      ) : view.state === "failed" ? (
        <StatusRing state="error" size={16} />
      ) : (
        <Icon name="i-ab" size={16} />
      )}
      <span className="v5-project-ab-label">{label}</span>
      {view.state === "failed" && view.failureReason ? (
        <span className="v5-project-ab-reason">{view.failureReason}</span>
      ) : null}
      {view.state === "idle" || view.state === "failed" ? (
        <Button variant="secondary" icon="i-ab" disabled={busy} onClick={onPrepare}>
          {view.state === "failed" ? "重试" : "对比 A/B"}
        </Button>
      ) : null}
      {view.state === "ready" ? (
        <span className="v5-project-ab-note">渲染引用已绑定，可随时对比。</span>
      ) : null}
    </div>
  );
}

function SnapshotItem({
  view,
  onUndo
}: {
  view: SnapshotReceiptView;
  onUndo: (ref: string) => void;
}) {
  if (view.undone) {
    return (
      <p className="v5-project-undone" data-project-snapshot-undone="true">
        <Icon name="i-undo" size={16} />
        <span>
          已撤销（{view.time} 的快照）
        </span>
      </p>
    );
  }
  return <SnapshotReceipt time={view.time} onUndo={() => onUndo(view.snapshotRef)} />;
}

function MacroItem({
  itemId,
  view,
  onEvent,
  pending,
  service,
  onError
}: {
  itemId: string;
  view: MacroCardView;
  onEvent: (event: ProjectEvent) => void;
  pending: boolean;
  service: ProjectService | null;
  onError: (text: string) => void;
}) {
  const apply = useCallback(() => {
    // 应用守卫（与 requestMacroApply 同语义，reducer 再验一次）：default + 已选择 + 无在途。
    if (pending || view.state !== "default" || !view.selectedId || !service) return;
    const optionId = view.selectedId;
    void (async () => {
      onEvent({ type: "macroApplyStarted", id: itemId });
      try {
        const outcome = await service.applyMacro(itemId, optionId);
        if (outcome.ok) {
          onEvent({
            type: "macroApplySucceeded",
            id: itemId,
            optionId,
            snapshotRef: outcome.snapshotRef,
            time: outcome.time
          });
        } else {
          onEvent({ type: "macroApplyFailed", id: itemId, reason: outcome.reason });
        }
      } catch (error) {
        onEvent({
          type: "macroApplyFailed",
          id: itemId,
          reason: error instanceof Error ? error.message : "应用请求失败"
        });
      }
    })();
  }, [pending, service, view, itemId, onEvent]);

  return (
    <MacroCard
      object={view.object}
      name={view.name}
      options={view.options}
      selectedId={view.selectedId}
      onSelect={(optionId) => onEvent({ type: "macroSelect", id: itemId, optionId })}
      state={view.state}
      failureReason={view.failureReason}
      onApply={apply}
      onUndo={() => {
        if (!view.appliedSnapshotRef || !service) return;
        const ref = view.appliedSnapshotRef;
        void (async () => {
          try {
            await service.undoSnapshot(ref);
            onEvent({ type: "macroUndo", id: itemId, snapshotRef: ref });
          } catch (error) {
            onError(error instanceof Error ? error.message : "撤销请求失败");
          }
        })();
      }}
      onAudition={(optionId) => onEvent({ type: "macroAuditionStart", id: itemId, optionId })}
      onCancelAudition={() => onEvent({ type: "macroAuditionCancel", id: itemId })}
      onRetry={() => onEvent({ type: "macroRetry", id: itemId })}
    />
  );
}

/* ------------------------------------------------------------------ */
/* LESSON-DOC-LOAD-1：乐局文档 gate（面板挂载门）                        */
/*                                                                    */
/* 语义（decisions/2026-11-26-lesson-as-level-document.md §2）：课程面板 */
/* 只在工程绑定存在且文档 hash 与绑定时一致（bound && hash_match）时挂载； */
/* 未绑定/文档变化/状态读取失败一律不给假面板，显式披露原因并提供「加载乐局 */
/* 文档…」入口（文件选择走既有宿主 choose_file 桥；桥不可用=诚实降级文案，   */
/* React 不伪造已加载）。身份取 ui/state（historyScope 同源），uuid 缺失时   */
/* 不查状态也不出结论（不把「未知」说成「不是乐局工程」）。                  */
/* ------------------------------------------------------------------ */

export type LessonDocumentGateView =
  | { state: "idle" }
  | { state: "checking" }
  /** 609-F 修订口径：旧格式绑定（document_sha256 匹配）= gate 开 + advisory 提示
   * （advisory 非空时面板上方显示「建议重绑设计源」条；重绑仍只由显式动作触发）。 */
  | { state: "bound"; advisory?: string }
  | { state: "unbound" }
  | { state: "mismatch"; message: string }
  | { state: "error"; code: string; message: string };

/** 609-F：旧绑定/旧格式绑定的 advisory 文案（不挡面板；建议显式重绑设计源）。 */
const LESSON_LEGACY_REBIND_ADVISORY =
  "旧格式绑定（document_sha256）：面板可用；建议显式重绑到设计源（design.v2.yaml）以启用设计源主产物（不会自动重绑）。";

export function LessonDocumentGate({
  conversationUIState = null,
  contextPath = "",
  thread = [],
  onSend
}: {
  conversationUIState?: AgentUIState | null;
  contextPath?: string;
  /** 534-D6A：工程对话线程（会话面按 at 与教学事件合并时间轴；其余线程卡不接管）。 */
  thread?: ConversationThreadItem[];
  /** 537 LEGAME-PERSONA-1：问候选项/跳过经工程对话发送（chat 拦截侧推进画像流程）。 */
  onSend?: (text: string) => void;
}) {
  // 534-D6B S3 选面开关（默认开=对话面）：query 优先，其次 localStorage；
  // 显式 "panel" 是 kill switch；读取失败=缺省对话面。
  const surfaceMode = useMemo(
    () =>
      lessonSurfaceMode(
        typeof window === "undefined" ? "" : window.location.search,
        typeof window === "undefined" ? null : window.localStorage
      ),
    []
  );
  const parts = useMemo(
    () => (conversationUIState ? historyScopePartsFromUIState(conversationUIState) : null),
    [conversationUIState]
  );
  const projectPath = (parts?.projectPath || contextPath || "").trim();
  const projectUUID = (parts?.projectUUID ?? "").trim();
  const identityReady = Boolean(projectPath && projectUUID);
  const [view, setView] = useState<LessonDocumentGateView>({ state: "idle" });
  const [loadNotice, setLoadNotice] = useState("");
  const pendingChooseRef = useRef("");

  const check = useCallback(async (): Promise<void> => {
    if (!identityReady) {
      setView({ state: "idle" });
      return;
    }
    setView({ state: "checking" });
    try {
      const status = await fetchLessonDocumentStatus(projectPath, projectUUID);
      if (!status.ok) {
        setView({
          state: "error",
          code: status.error?.code ?? "unknown",
          message: status.error?.message ?? "乐局文档状态读取失败（回执缺原因）"
        });
        return;
      }
      if (status.bound && status.hash_match) {
        // 609-F 修订口径：document_sha256 匹配即 gate 开（532 装置 A0b / Edu 1.0 旧包
        // 兼容硬要求）；旧格式绑定只给 advisory 提示，不挡面板。
        setView({
          state: "bound",
          advisory: status.legacy_binding_needs_rebind
            ? status.legacy_binding_advisory || LESSON_LEGACY_REBIND_ADVISORY
            : ""
        });
        return;
      }
      if (status.bound) {
        setView({
          state: "mismatch",
          message: status.problem_message || "乐局文档内容与绑定时不一致，需要重新加载。"
        });
        return;
      }
      setView({ state: "unbound" });
    } catch (failure) {
      setView({
        state: "error",
        code: "network",
        message: failure instanceof Error ? failure.message : String(failure)
      });
    }
  }, [identityReady, projectPath, projectUUID]);

  useEffect(() => {
    void check();
  }, [check]);

  // 加载：先选文件（宿主 choose_file），拿到路径后调 load 端点；失败原因原样披露。
  const loadFromPath = useCallback(
    async (documentPath: string): Promise<void> => {
      setLoadNotice("正在校验并加载乐局文档…");
      try {
        const receipt = await loadLessonDocument({
          project_path: projectPath,
          project_uuid: projectUUID,
          document_path: documentPath
        });
        if (!receipt.ok) {
          setLoadNotice(
            `加载失败（${receipt.error?.code ?? "unknown"}）：${receipt.error?.message ?? "回执缺原因"}`
          );
          return;
        }
        if (receipt.legacy || receipt.source_kind === "document") {
          // 609-F 修订口径：旧格式可加载且面板可用（document_sha256 已写入绑定）；
          // legacy 只作 advisory（建议显式重绑设计源，不挡进入）。
          setLoadNotice(
            `已按旧格式（legacy）加载（${receipt.steps ?? 0} 步）：课程面板可用；建议重绑设计源（design.v2.yaml）以启用主产物（不阻断）。`
          );
          setView({ state: "bound", advisory: LESSON_LEGACY_REBIND_ADVISORY });
          return;
        }
        const reboundNote = receipt.rebound_from_legacy ? "（已从旧绑定显式重绑）" : "";
        setLoadNotice(
          `已加载设计源${reboundNote}（${receipt.steps ?? 0} 步 / ${receipt.teach_blocks ?? 0} 个讲稿块）——课程面板已启用。`
        );
        setView({ state: "bound", advisory: "" });
      } catch (failure) {
        setLoadNotice(`加载失败（network）：${failure instanceof Error ? failure.message : String(failure)}`);
      }
    },
    [projectPath, projectUUID]
  );

  const chooseDocument = useCallback((): void => {
    if (!identityReady) {
      setLoadNotice("工程身份未就绪（缺 project_uuid）——暂不能加载乐局文档。");
      return;
    }
    if (!isLauncherBridgeAvailable()) {
      setLoadNotice(LAUNCHER_BRIDGE_UNAVAILABLE_TEXT);
      return;
    }
    const requestId = createLauncherBridgeRequestID();
    pendingChooseRef.current = requestId;
    setLoadNotice("请选择乐局设计源（design.v2.yaml，v3 设计源）；旧格式 lesson-document.v0.yaml 仍可选但会标「旧格式（legacy）」。");
    // 551：工程内「加载乐局文档」的 choose_file 带 purpose——宿主只弹 YAML 对话框
    // 并把路径以 status:"picked" 回给页面，不再 StartChain(open_project) 拉旧启动页。
    if (!postLauncherChooseFile(requestId, { purpose: "lesson_document" })) {
      pendingChooseRef.current = "";
      setLoadNotice(LAUNCHER_BRIDGE_UNAVAILABLE_TEXT);
    }
  }, [identityReady]);

  // 宿主 choose_file 回执：拿到真实 file_path 才调 load（终态只来自服务端回执）。
  useEffect(() => {
    if (!identityReady) return;
    return subscribeLauncherResults((result: LauncherBridgeResult) => {
      const pending = pendingChooseRef.current;
      if (!pending || result.request_id !== pending) return;
      const status = result.status || "failed";
      if (status === "dialog_shown") {
        setLoadNotice(LAUNCHER_BRIDGE_DIALOG_SHOWN_TEXT);
        return;
      }
      if (status === "canceled") {
        pendingChooseRef.current = "";
        setLoadNotice("已取消文件选择——乐局文档未加载。");
        return;
      }
      const documentPath = (result.file_path ?? "").trim();
      if (!documentPath) {
        pendingChooseRef.current = "";
        setLoadNotice(
          `未能取得所选文档路径（宿主回执 status=${status}${result.message ? `：${result.message}` : ""}）。`
        );
        return;
      }
      pendingChooseRef.current = "";
      void loadFromPath(documentPath);
    });
  }, [identityReady, loadFromPath]);

  if (view.state === "bound") {
    // 534-D6B S3：缺省挂对话面（课程内容在对话流）；显式 panel 走旧面板
    // （kill switch 回滚缝，LessonPanel 代码全保留）。包装层只承载
    // data-lesson-surface 锚（display:contents 不生成盒子，渲染树几何与
    // 直接挂载逐字节等价；两类呈现面在此都同层）。
    // 609-F 修订：旧格式绑定 = 面板可用 + advisory 条（建议重绑设计源，显式动作）。
    return (
      <div className="lesson-surface-host" data-lesson-surface={surfaceMode}>
        {view.advisory ? (
          <div className="lesson-notice lesson-legacy-advisory" data-lesson-legacy-advisory>
            <span data-lesson-legacy-advisory-text>{view.advisory}</span>
            <button
              type="button"
              className="v5-btn v5-btn--secondary"
              data-lesson-document-rebind
              onClick={chooseDocument}
            >
              重新绑定到设计源…
            </button>
          </div>
        ) : null}
        {surfaceMode === "conversation" ? (
          <LessonConversation
            conversationUIState={conversationUIState}
            contextPath={contextPath}
            thread={thread}
            onSend={onSend}
          />
        ) : (
          <LessonPanel conversationUIState={conversationUIState} contextPath={contextPath} />
        )}
      </div>
    );
  }
  if (view.state === "idle" || view.state === "checking") {
    // 身份未就绪/正在确认：不出「不是乐局工程」的结论（未知 ≠ 否定）。
    return null;
  }

  const headline = view.state === "mismatch" ? "乐局文档已变化" : "这不是乐局工程";
  const detail =
    view.state === "mismatch"
      ? view.message
      : "这个工程还没有绑定乐局设计源，课程面板不显示。可以加载一份设计源（design.v2.yaml，v3 格式）把工程转成乐局；旧格式 lesson-document.v0.yaml 仍可加载（面板可用，建议重绑设计源）。";
  return (
    <section className="lesson-panel lesson-entry" data-lesson-document-gate={view.state}>
      <div className="lesson-header">
        <strong data-lesson-document-gate-headline>{headline}</strong>
      </div>
      <p className="lesson-entry-note" data-lesson-document-gate-note>
        {detail}
      </p>
      {view.state === "error" ? (
        <div className="lesson-error" data-lesson-document-gate-error={view.code}>
          {view.code}：{view.message}
        </div>
      ) : null}
      <div className="lesson-header">
        <button
          type="button"
          className="v5-btn v5-btn--primary"
          data-lesson-document-load
          onClick={chooseDocument}
          disabled={!identityReady}
        >
          加载乐局设计源…
        </button>
        {view.state === "error" ? (
          <button
            type="button"
            className="v5-btn v5-btn--secondary"
            data-lesson-document-retry
            onClick={() => void check()}
          >
            重试
          </button>
        ) : null}
      </div>
      {loadNotice ? (
        <p className="lesson-notice" data-lesson-document-gate-notice>
          {loadNotice}
        </p>
      ) : null}
    </section>
  );
}

export function ProjectSurface({
  fixture,
  fill = false,
  onOpenWorkbench,
  onViewLauncher,
  onOpenSettings,
  active = true,
  conversationUIState,
  onRefreshConversationState,
  tutorScoreLoader,
  authorityMode = "manual_confirmation",
  authorityLocked = false,
  onAuthorityModeChange
}: ProjectSurfaceProps) {
  const presentation = useWindowPresentation();
  const launchBusy = isWindowLaunchBusy(presentation.state);
  // CONV-RAIL-1（418，B2a）：live 入口壳 rail context + App 注入的 ui state → 左栏对话流树。
  // 无 context（fixture/gallery/静态渲染）或未注入数据 = 不渲染树 → 既有渲染树逐字不变。
  const entryRail = useEntryRail();
  const railHost = entryRail?.host ?? null;
  const conversationLive =
    !fixture && Boolean(railHost) && entryRail?.surface === "project" && conversationUIState !== undefined;
  const fixtureService = fixture?.service ?? null;
  const [state, dispatch] = useReducer(
    (s: ProjectSurfaceState, e: ProjectEvent) => reduceProject(s, e),
    undefined,
    (): ProjectSurfaceState => ({
      ...emptyProjectState(),
      context: fixture?.context ?? null,
      thread: fixture?.thread ?? [],
      inputDisabled: fixture?.inputDisabled ?? false
    })
  );
  const [contextError, setContextError] = useState(fixture?.contextErrorText ?? "");
  const [contextLoading, setContextLoading] = useState(!fixture);
  const [input, setInput] = useState("");
  const [notice, setNotice] = useState("");
  const serviceRef = useRef<ProjectAuthorityService | null>(fixtureService);
  const contextRunRef = useRef(0);
  // TUTOR-SIM-2（436）：自动开场「每工程一次」守卫 + 导师 conversation_id 寻址。
  // - started：已请求过 start 的工程路径集合（重渲染/重进同一工程不重复请求）；
  // - conversations：工程 → 服务端签发的导师会话 id（切换回来仍能续聊）；
  // - currentPath：当前生效工程路径（切换工程后旧回执不得落进新工程线程）；
  // - mounted：卸载后不再落任何异步回执（StrictMode 双跑时 setup 会复位为 true）。
  const tutorStartedProjectsRef = useRef<Set<string>>(new Set());
  const tutorConversationsRef = useRef<Map<string, string>>(new Map());
  const tutorConversationRef = useRef<string | null>(null);
  const tutorCurrentPathRef = useRef("");
  const mountedRef = useRef(true);
  // B2-C ACTIVE-AUDITION-CONTEXT-1：最近一次材料试听轨（MaterialAudition 起播/
  // status/stop 发布）。用 ref 持有而非 state：500ms status 刷新不重渲染工程面；
  // 发送时读当前快照交给 projectService（从未试听 = null → 请求体不加字段）。
  const activeAuditionRef = useRef<ActiveAuditionContext | null>(activeAuditionContext());

  // ── CONV-RAIL-1（418，B2a）/ CONV-RAIL-CROSS-1（421，B2b）：对话流左栏 + 只读预览 ──
  // 数据源=App 注入的 /agent/ui/state（project_history 对话图 + checkout_blocked）；
  // 其它工作树展开时懒加载 version.status（只读），缓存于本组件（跨 surface 切换不丢）。
  // 浏览一律不写：当前工作树分支走 version.checkout，其它工作树走 version.conversation_open。
  const conversationHistory = asRecord(conversationUIState?.project_history);
  const conversationActiveBranch = conversationActiveBranchName(conversationHistory);
  const conversationActiveNode = conversationActiveNodeId(conversationHistory);
  const conversationCheckoutBlocked = Boolean(conversationUIState?.checkout_blocked);
  const [previewTarget, setPreviewTarget] = useState<ConversationBranchTarget | null>(null);
  const [conversationBusy, setConversationBusy] = useState(false);
  const [conversationError, setConversationError] = useState("");
  const [expandedWorktreeKeys, setExpandedWorktreeKeys] = useState<string[]>([]);
  const [worktreeStatus, setWorktreeStatus] = useState<ConversationWorktreeStatusMap>({});
  const worktreeStatusRef = useRef<ConversationWorktreeStatusMap>({});
  const worktreeRequestRef = useRef<Set<string>>(new Set());
  const previewing = Boolean(previewTarget);
  const previewMessages = useMemo(
    () => (previewTarget ? conversationBranchMessages(previewTarget.history, previewTarget.branch) : []),
    [previewTarget]
  );
  // 离开工程面（切回管理视图）时清掉只读预览：下次进入工程面仍在当前对话。
  useEffect(() => {
    if (!active) {
      setPreviewTarget(null);
      setConversationError("");
    }
  }, [active]);

  const applyWorktreeStatus = useCallback((key: string, next: ConversationWorktreeStatus) => {
    worktreeStatusRef.current = { ...worktreeStatusRef.current, [key]: next };
    setWorktreeStatus(worktreeStatusRef.current);
  }, []);

  /**
   * 懒加载其它工作树 version.status（只读，不 checkout/不 open_project/不重载 DAW）。
   * 展开一次只取一次：已缓存或已失败时不自动重取（失败由用户显式点重试）；force=手动刷新。
   */
  const loadWorktreeStatus = useCallback(
    async (key: string, projectFilePath: string, force = false) => {
      if (!key || !projectFilePath || worktreeRequestRef.current.has(key)) {
        return;
      }
      const current = worktreeStatusRef.current[key];
      if (!force && (current?.history || current?.error)) {
        return;
      }
      worktreeRequestRef.current.add(key);
      applyWorktreeStatus(key, { loading: true, error: "", history: current?.history ?? null });
      try {
        const response = await invokeAgent({
          tool: "version.status",
          args: { project_path: projectFilePath },
          confirmed: false,
          source: "ask_vit_webui_conversation"
        });
        if (response.error || response.status === "error") {
          throw new Error(response.error || "读取工作树历史失败。");
        }
        const result = asRecord(response.result ?? response.project_history);
        applyWorktreeStatus(key, { loading: false, error: "", history: result });
      } catch (error) {
        applyWorktreeStatus(key, {
          loading: false,
          error: error instanceof Error ? error.message : "读取工作树历史失败。",
          history: current?.history ?? null
        });
      } finally {
        worktreeRequestRef.current.delete(key);
      }
    },
    [applyWorktreeStatus]
  );

  const toggleWorktree = useCallback(
    (key: string, projectFilePath: string) => {
      setExpandedWorktreeKeys((previous) =>
        previous.includes(key) ? previous.filter((item) => item !== key) : [...previous, key]
      );
      const current = worktreeStatusRef.current[key];
      if (!current?.history && !current?.loading && !current?.error) {
        void loadWorktreeStatus(key, projectFilePath);
      }
    },
    [loadWorktreeStatus]
  );

  const refreshWorktree = useCallback(
    (key: string, projectFilePath: string) => {
      void loadWorktreeStatus(key, projectFilePath, true);
    },
    [loadWorktreeStatus]
  );

  const refreshConversationState = useCallback(async () => {
    try {
      await onRefreshConversationState?.();
    } catch {
      // 刷新失败不改变动作成功的事实；左栏保持旧数据，用户可再次操作刷新。
    }
  }, [onRefreshConversationState]);

  const exitConversationPreview = useCallback(() => {
    setPreviewTarget(null);
    setConversationError("");
  }, []);

  const selectConversationBranch = useCallback(
    (target: ConversationBranchTarget) => {
      setConversationError("");
      // 点当前分支=清预览；点其它分支（含其它工作树/未归属分支）=只读预览，
      // 浏览本身不调任何写工具、不重载工程。
      if (target.isActiveWorktree && target.branch === conversationActiveBranch) {
        setPreviewTarget(null);
        return;
      }
      setPreviewTarget(target);
    },
    [conversationActiveBranch]
  );

  const continueConversation = useCallback(
    async (target: ConversationBranchTarget) => {
      if (!target || conversationBusy) {
        return;
      }
      if (target.isActiveWorktree && target.branch === conversationActiveBranch) {
        return;
      }
      if (conversationCheckoutBlocked) {
        setConversationError("Agent Turn 正在运行；请先 Stop Turn 再继续该对话。");
        return;
      }
      if (target.readOnly) {
        setConversationError("该分支未归属任何可打开的工作树，仅支持只读浏览。");
        return;
      }
      // 继续=单次工程重载；跨工作树=组合缝 version.conversation_open（一次 reload）。
      // 先显式确认「将回到/打开该对话对应的工程状态」。
      const confirmText = target.isActiveWorktree
        ? "继续此对话会回到该对话对应的工程状态（当前工程未保存的改动按既有自动保存语义处理）。是否继续？"
        : `打开工作树「${target.worktreeLabel}」并继续此对话？这会切换到该工作树对应的工程状态（当前工程未保存的改动按既有自动保存语义处理）。是否继续？`;
      if (!window.confirm(confirmText)) {
        return;
      }
      setConversationBusy(true);
      setConversationError("");
      try {
        if (target.isActiveWorktree) {
          const response = await invokeAgent({
            tool: "version.checkout",
            args: historyToolArgs(conversationHistory, { branch: target.branch }),
            confirmed: true,
            source: "ask_vit_webui_conversation",
            context: buildHistoryInvokeContext(conversationUIState ?? null, conversationHistory)
          });
          if (response.error || response.status === "error") {
            throw new Error(response.error || "继续对话失败。");
          }
        } else {
          // 组合缝：目标工作树副本 + 分支 + head 节点；agent 侧做校验/autosave/物化/
          // 恰一次内核 reload。失败时回执仍披露 target_materialized/branch_warning。
          const response = await invokeAgent({
            tool: "version.conversation_open",
            args: {
              project_file_path: target.projectFilePath,
              branch: target.branch,
              node_id: target.headNodeId
            },
            confirmed: true,
            source: "ask_vit_webui_conversation"
          });
          if (response.error || response.status === "error") {
            throw new Error(conversationOpenFailureText(response));
          }
        }
        // 先等 ui state 刷新到位再清预览：loading 期间仍保留「正在切换工程状态」的
        // 可读态，避免旧树/旧高亮短暂复现。
        await refreshConversationState();
        setPreviewTarget(null);
      } catch (error) {
        // 失败保留只读预览并显示原因；不自动重试（重试=用户再次点击动作按钮）。
        setConversationError(error instanceof Error ? error.message : "继续对话失败。");
      } finally {
        setConversationBusy(false);
      }
    },
    [
      conversationActiveBranch,
      conversationBusy,
      conversationCheckoutBlocked,
      conversationHistory,
      conversationUIState,
      refreshConversationState
    ]
  );

  const startNewConversation = useCallback(async () => {
    if (conversationBusy) {
      return;
    }
    if (conversationCheckoutBlocked) {
      setConversationError("Agent Turn 正在运行；请先 Stop Turn 再新建对话。");
      return;
    }
    // SHELL-PROJECT-STREAM-FIX-1（427）：无活动节点不再提前报错。只要工程身份
    // （project_path/active branch/head）存在，就按当前 HEAD 分叉——agent 侧
    // version.branch_create 省略 from_node_id/commit_id 时即按当前 HEAD 建分支。
    if (!conversationActiveNode && !conversationHasProjectIdentity(conversationHistory)) {
      setConversationError("当前工程还没有可用的工程状态，暂时不能新建对话。");
      return;
    }
    // 新对话=从当前活动节点分叉（分支名确定性生成，避免与既有分支撞名）。
    const name = nextConversationBranchName(Object.keys(asRecord(conversationHistory.branches)));
    const commitID = conversationActiveNode ? conversationActiveNodeCommitID(conversationHistory) : "";
    setConversationBusy(true);
    setConversationError("");
    try {
      const response = await invokeAgent({
        tool: "version.branch_create",
        // 有活动节点：from_node_id + commit_id 精确落在该节点；无活动节点：工具字段只带
        // name（historyToolArgs 仅补 project_path 这一全部历史工具共用的寻址参数）。
        args: historyToolArgs(
          conversationHistory,
          conversationActiveNode
            ? {
                name,
                from_node_id: conversationActiveNode,
                ...(commitID ? { commit_id: commitID } : {})
              }
            : { name }
        ),
        confirmed: true,
        source: "ask_vit_webui_conversation",
        context: buildHistoryInvokeContext(conversationUIState ?? null, conversationHistory)
      });
      if (response.error || response.status === "error") {
        throw new Error(response.error || "新建对话失败。");
      }
      // 生产实现 version.branch_create 会物化并切到新分支（写 refs/HEAD + active_branch）；
      // 若回执证明未自动 checkout，再补一次 checkout（卡面「若未自动 checkout 再补」）。
      const created = asRecord(response.result);
      const createdBranch = textValue(created.branch, "");
      const checkedOutTo = textValue(created.checked_out_to, "");
      if (!createdBranch || createdBranch !== name || !checkedOutTo) {
        const checkout = await invokeAgent({
          tool: "version.checkout",
          args: historyToolArgs(conversationHistory, { branch: name }),
          confirmed: true,
          source: "ask_vit_webui_conversation",
          context: buildHistoryInvokeContext(conversationUIState ?? null, conversationHistory)
        });
        if (checkout.error || checkout.status === "error") {
          throw new Error(checkout.error || "新对话已创建，但切换工程状态失败。");
        }
      }
      await refreshConversationState();
      setPreviewTarget(null);
    } catch (error) {
      setConversationError(error instanceof Error ? error.message : "新建对话失败。");
    } finally {
      setConversationBusy(false);
    }
  }, [
    conversationActiveNode,
    conversationBusy,
    conversationCheckoutBlocked,
    conversationHistory,
    conversationUIState,
    refreshConversationState
  ]);

  // ── SHELL-6：工程面交互链（桥执行 + 页内治理三键卡 + 确认承接卡）──
  const bridgeAvailable = useMemo(() => !fixture && isLauncherBridgeAvailable(), [fixture]);
  const [bridgeExec, setBridgeExec] = useState<ProjectBridgeExecState | null>(null);
  const lastDirectiveRef = useRef<LauncherDirective | null>(null);
  const sendRef = useRef<(text: string) => Promise<void>>(async () => {});

  const refreshContextQuietly = useCallback(() => {
    // 切换工程成功后（宿主回执 opened）刷新标题栏工程名；失败静默（标题栏
    // 旧名保持，下一次显式重试仍可用）。
    const service = serviceRef.current;
    if (!service) return;
    const run = ++contextRunRef.current;
    void service
      .fetchContext()
      .then((view) => {
        if (contextRunRef.current !== run) return;
        dispatch({ type: "contextLoaded", view });
      })
      .catch(() => undefined);
  }, []);

  // 桥执行：请求经宿主治理 + 公共链；终态只来自 vit_launcher_result（与
  // launcher 面同一诚实边界——React 不伪造「已切换」）。
  const executeDirective = useCallback(
    (directive: LauncherDirective) => {
      if (fixture) return;
      lastDirectiveRef.current = directive;
      if (!isLauncherBridgeAvailable()) {
        setBridgeExec({
          requestId: createLauncherBridgeRequestID(),
          action: directive.action ?? "",
          state: "failed",
          message: LAUNCHER_BRIDGE_UNAVAILABLE_TEXT
        });
        return;
      }
      const requestId = createLauncherBridgeRequestID();
      const path = directive.file_path?.replace(/\\/g, "/").split("/").pop() || "";
      presentation.begin(requestId, directive.project_name || path);
      setBridgeExec({ requestId, action: directive.action ?? "", state: "waiting", message: LAUNCHER_BRIDGE_WAITING_TEXT });
      const posted = postLauncherDirective(directive as unknown as Record<string, unknown>, requestId);
      if (!posted) {
        presentation.result(requestId, "failed", LAUNCHER_BRIDGE_UNAVAILABLE_TEXT);
        setBridgeExec({
          requestId,
          action: directive.action ?? "",
          state: "failed",
          message: LAUNCHER_BRIDGE_UNAVAILABLE_TEXT
        });
      }
    },
    [fixture, presentation.begin, presentation.result]
  );

  const retryLastDirective = useCallback(() => {
    const directive = lastDirectiveRef.current;
    if (directive) executeDirective(directive);
  }, [executeDirective]);

  // 宿主回执订阅：更新桥执行态；opened 后静默刷新工程上下文（切工程全链收口）。
  useEffect(() => {
    if (fixture) return;
    return subscribeLauncherResults((result: LauncherBridgeResult) => {
      setBridgeExec((prev) => {
        if (!prev) return prev;
        if (result.request_id && result.request_id !== prev.requestId) return prev;
        const status = result.status || "failed";
        const state = mapBridgeResultState(status);
        const message = launcherDirectiveResultText(status, result.message ?? "", result.action || prev.action);
        if (state === "opened") {
          refreshContextQuietly();
        }
        return { ...prev, state, message };
      });
    });
  }, [fixture, refreshContextQuietly]);

  // 页内治理三键卡（SHELL-2 语义全 surface 覆盖——工程面同样渲染；宿主
  // vit_governance_required → 线程卡；选择经 launcher_governance_choice 回投）。
  const answerGovernance = useCallback((itemId: string, requestID: string, choice: LauncherGovernanceChoice) => {
    dispatch({ type: "governanceAnswered", id: itemId, choice });
    postLauncherGovernanceChoice(requestID, choice);
  }, []);

  useEffect(() => {
    if (fixture || !active) return;
    return subscribeGovernanceRequests((request) => {
      dispatch({
        type: "governanceRequested",
        id: nextProjectItemID("governance"),
        view: {
          requestID: request.request_id,
          action: request.action,
          currentProject: request.current_project
        }
      });
    });
  }, [fixture, active]);

  useEffect(() => {
    if (!fixture && active) refreshContextQuietly();
  }, [fixture, active, refreshContextQuietly]);

  // 确认承接卡：按钮=把用户本可亲口说的确认/取消话术走同一对话通道（真实
  // 协议，不硬造）；已作答后固定呈报不重放。
  const answerConfirm = useCallback(
    (itemId: string, choice: "approve" | "cancel", approveText: string, cancelText: string) => {
      dispatch({ type: "confirmAnswered", id: itemId, choice });
      void sendRef.current?.(choice === "approve" ? approveText : cancelText);
    },
    []
  );

  // live 模式：服务与上下文各就位（fixture 模式零网络）。
  useEffect(() => {
    if (fixture) {
      serviceRef.current = fixtureService;
      return;
    }
    serviceRef.current = createProjectLiveService();
    const run = ++contextRunRef.current;
    setContextLoading(true);
    setContextError("");
    const service = serviceRef.current;
    void service
      .fetchContext()
      .then((view) => {
        if (contextRunRef.current !== run) return;
        dispatch({ type: "contextLoaded", view });
        setContextLoading(false);
        // 427：工程上下文就绪后同步刷新左栏对话流数据（active node/branches/新对话
        // 可用性跟上服务端 ui state；失败静默保留旧数据）。
        void refreshConversationState();
      })
      .catch((error: unknown) => {
        if (contextRunRef.current !== run) return;
        setContextError(error instanceof Error ? error.message : "工程上下文暂不可用");
        setContextLoading(false);
      });
    return () => {
      contextRunRef.current += 1;
    };
  }, [fixture, fixtureService, refreshConversationState]);

  const retryContext = useCallback(() => {
    if (fixture) return;
    const service = serviceRef.current ?? createProjectLiveService();
    serviceRef.current = service;
    const run = ++contextRunRef.current;
    setContextLoading(true);
    setContextError("");
    void service
      .fetchContext()
      .then((view) => {
        if (contextRunRef.current !== run) return;
        dispatch({ type: "contextLoaded", view });
        setContextLoading(false);
        void refreshConversationState();
      })
      .catch((error: unknown) => {
        if (contextRunRef.current !== run) return;
        setContextError(error instanceof Error ? error.message : "工程上下文暂不可用");
        setContextLoading(false);
      });
  }, [fixture, refreshConversationState]);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  // B2-C ACTIVE-AUDITION-CONTEXT-1：订阅试听轨单例（挂载即对齐；退订随卸载）。
  useEffect(() => {
    activeAuditionRef.current = activeAuditionContext();
    return subscribeActiveAuditionContext(() => {
      activeAuditionRef.current = activeAuditionContext();
    });
  }, []);

  // TUTOR-SIM-2（436）：工程自动开场。active 且工程路径就绪时，每工程恰好请求一次
  // /agent/tutor/start（只经 ProjectService 接缝）；status=ok 才把 LLM 开场作为
  // assistant 消息加入当前线程并记录导师 conversation_id 供 composer 发送。
  // unavailable / 异常一律静默（普通工程零变化、不新增状态/进度控件）。
  const tutorProjectPath = (state.context?.path ?? "").trim();
  useEffect(() => {
    // 当前工程路径先行落 ref：切换工程后旧请求的回执按路径不一致丢弃。
    tutorCurrentPathRef.current = tutorProjectPath;
    if (!active || !tutorProjectPath) return;
    if (tutorStartedProjectsRef.current.has(tutorProjectPath)) {
      tutorConversationRef.current = tutorConversationsRef.current.get(tutorProjectPath) ?? null;
      return;
    }
    const service = serviceRef.current;
    if (!service) return;
    tutorStartedProjectsRef.current.add(tutorProjectPath);
    tutorConversationRef.current = null;
    void service
      .startTutorSim(tutorProjectPath)
      .then((outcome) => {
        // 卸载或已切到别的工程：旧回执既不落线程，也不覆盖新工程的会话 id。
        if (!mountedRef.current || tutorCurrentPathRef.current !== tutorProjectPath) return;
        if (outcome.status !== "ok" || !outcome.conversationID) return;
        tutorConversationsRef.current.set(tutorProjectPath, outcome.conversationID);
        tutorConversationRef.current = outcome.conversationID;
        const reply = outcome.reply.trim();
        // TUTOR-SIM-3：start 回执的 step_index/step_total 直接生成 1/Y 进度与步骤卡；
        // 字段非法时不落控件（fail-closed，不用回复文本猜测步骤）。
        const startProgress = tutorProgressFromSteps(outcome.stepIndex, outcome.stepTotal, false);
        if (startProgress) {
          dispatch({
            type: "tutorViewUpdated",
            projectPath: tutorProjectPath,
            view: {
              ...startProgress,
              prompt: reply,
              brief: outcome.brief,
              materials: outcome.materials,
              // TUTOR-INPUT-TYPE-1（444）：开场回执的输入型（v0 无 workflow_data
              // 时 undefined，reducer 按缺省 number 处理）。
              answerKind: outcome.answerKind
            }
          });
        }
        if (!reply) return;
        dispatch({ type: "vitReplied", id: nextProjectItemID("msg-tutor"), text: reply });
      })
      .catch(() => undefined);
  }, [active, tutorProjectPath]);

  const send = useCallback(
    async (text: string) => {
      const trimmed = text.trim();
      const service = serviceRef.current;
      // 只读预览期间输入被蒙版禁用：即使事件绕过 UI 也不得发送。
      if (!trimmed || previewing || state.inputDisabled || state.replying || launchBusy || !service) return;
      dispatch({ type: "userSent", id: nextProjectItemID("msg-user"), text: trimmed });
      setInput("");
      dispatch({ type: "replyStarted" });
      try {
        // SHELL-6：完整回执载荷 → 线程卡批（消息/结果卡/directive 占位/确认
        // 承接卡——映射单点在 projectThreadItemsFromOutcome，不变式在那里断言）。
        // TUTOR-SIM-2：导师会话在场时用服务端签发的 conversation_id 走 tutor 分支。
        // D-PROJECT-AUTHORITY-TOGGLE-1：当前权限档随 /agent/chat 请求体透传。
        // B2-C：最近材料试听轨随 context.active_audition 透传（未试听=undefined）。
        const outcome = await service.sendMessage(
          trimmed,
          tutorConversationRef.current ?? undefined,
          authorityMode,
          activeAuditionRef.current ?? undefined
        );
        // TUTOR-SIM-3：tutor 会话回执的 workflow_data 是进度唯一数据源（LLM 文本只做
        // 步骤问题/反馈）。字段缺失/非法时保留上一次服务端状态。
        if (outcome.workflow === "tutor_sim") {
          const progress = tutorProgressFromWorkflowData(outcome.workflowData);
          if (progress && tutorProjectPath) {
            dispatch({
              type: "tutorViewUpdated",
              projectPath: tutorProjectPath,
              // TUTOR-SIM-4：brief/materials 随回执更新（缺省由 reducer 回退旧值）。
              // TUTOR-INPUT-TYPE-1（444）：输入型随回执更新（服务端 answer_kind
              // 单点投影；缺省/非 "text" 均为 number，v0 行为不变）。
              view: {
                ...progress,
                prompt: outcome.text,
                brief: tutorBriefFromWorkflowData(outcome.workflowData),
                materials: tutorMaterialsFromWorkflowData(outcome.workflowData) ?? undefined,
                answerKind: tutorAnswerKindFromWorkflowData(outcome.workflowData)
              }
            });
          }
        }
        const mapped = projectThreadItemsFromOutcome(outcome);
        dispatch({ type: "outcomeItemsArrived", items: mapped.items });
        // directive 到达即自动经桥执行（SHELL-5 语义平移到工程面；治理确认
        // 由宿主按 337 语义仅在需要时出页内三键卡）。
        if (mapped.autoDirective) {
          executeDirective(mapped.autoDirective);
        }
      } catch (error) {
        const message = error instanceof Error ? error.message : "请求失败";
        dispatch({ type: "vitReplied", id: nextProjectItemID("msg-err"), text: `这轮没送达（${message}）。确认 VitAgent 在运行后重发一次。` });
        setInput(trimmed); // 失败还原输入
      } finally {
        dispatch({ type: "replySettled" });
        // 427：发送完成后刷新 /agent/ui/state，让左栏 active node/branches/新对话
        // 状态跟上（失败静默保留旧数据，不打断对话）。
        void refreshConversationState();
      }
    },
    [state.inputDisabled, state.replying, launchBusy, executeDirective, previewing, refreshConversationState, tutorProjectPath, authorityMode]
  );

  // 确认卡/建议入口要调 send：以 ref 解回调环（send 定义于桥执行块之后）。
  useEffect(() => {
    sendRef.current = send;
  }, [send]);

  const stopReply = useCallback(() => {
    const service = serviceRef.current;
    if (!service || !state.replying) return;
    void service
      .stopReply()
      .catch(() => undefined)
      .finally(() => dispatch({ type: "replySettled" }));
  }, [state.replying]);

  const onSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void send(input);
  };

  // D-PROJECT-AUTHORITY-TOGGLE-1：工程窗权限切换。与主 Composer 同语义——切档
  // 走 App 注入的既有 /agent/authority 回调（成功后 App 更新权威 state）；切换在途/
  // 回复中/App 报运行中一律锁定防重复；失败原因用既有 authoritySwitchNotice 文案
  // 呈现（本 surface 的 notice 位），不改服务端语义、不新增权限档位。
  const [authoritySwitchBusy, setAuthoritySwitchBusy] = useState(false);
  const authorityToggleLocked = authorityLocked || authoritySwitchBusy || state.replying;
  const handleAuthorityModeChange = async (nextMode: AuthorityMode) => {
    if (nextMode === authorityMode || authorityToggleLocked) return;
    if (!onAuthorityModeChange) return;
    setAuthoritySwitchBusy(true);
    try {
      const failure = await onAuthorityModeChange(nextMode);
      if (typeof failure === "string" && failure.trim()) {
        setNotice(failure);
      }
    } catch (error) {
      setNotice(authoritySwitchNotice({ ok: false, error }) ?? "权限模式切换失败");
    } finally {
      setAuthoritySwitchBusy(false);
    }
  };

  const composerState: ProjectComposerState =
    fixture?.forceComposerState ?? composerStateOf(state);
  const composerDisabled = composerState === "disabled" || launchBusy;
  const composerBusy = composerState === "replying";

  const frameClass = ["v5-project-frame", fill ? "v5-project-frame--fill" : ""].filter(Boolean).join(" ");
  // 根容器 fill 修饰（UI-VISUAL-FIDELITY-1 W2）：同 launcher--fill，裁切修复。
  const rootClass = ["v5-design v5-project", fill ? "v5-project--fill" : ""].filter(Boolean).join(" ");
  const contextName = state.context?.name ?? "";
  const contextSource = state.context?.source ?? "none";
  // TUTOR-SIM-3：只渲染当前工程的导师控件（普通工程无条目 → 零 UI 变化）。
  const tutorView = tutorProjectPath ? state.tutorViews[tutorProjectPath] ?? null : null;
  // TUTOR-SIM-4（438）：材料装载在途（同名材料按钮禁用防重复）。
  const [loadingMaterial, setLoadingMaterial] = useState<string | null>(null);
  // SIM-MUSIC-WIDGET-1（441）：已装载材料的谱面模型（按材料名索引）。
  // fixture 注入（gallery/测试离线喂入）或 live tutorScoreLoader 接缝回读；
  // 无数据=谱面入口不渲染（fail-honest，不伪造谱面）。
  const [tutorScores, setTutorScores] = useState<Record<string, ScoreModel>>(
    () => fixture?.tutorScores ?? {}
  );
  // 装载回执处理中查材料 kind / loader 用 ref（避免 loadTutorMaterial 随
  // tutorViews/props 频繁重建；回调依赖面保持 438 原状）。
  const tutorMaterialsRef = useRef<TutorMaterialView[]>([]);
  tutorMaterialsRef.current = tutorView?.materials ?? [];
  const tutorScoreLoaderRef = useRef(tutorScoreLoader);
  tutorScoreLoaderRef.current = tutorScoreLoader;
  const loadTutorMaterial = useCallback(
    (title: string) => {
      const service = serviceRef.current;
      const conversationID = tutorConversationRef.current;
      if (!service) return;
      if (!conversationID) {
        setNotice("导师会话未就绪，暂时无法装载材料。");
        return;
      }
      setLoadingMaterial(title);
      void service
        .loadTutorMaterial(conversationID, title)
        .then((outcome) => {
          if (!mountedRef.current || tutorCurrentPathRef.current !== tutorProjectPath) return;
          if (outcome.ok) {
            dispatch({
              type: "tutorMaterialLoaded",
              projectPath: tutorProjectPath,
              title,
              trackID: outcome.trackID,
              clipID: outcome.clipID,
              instrumentAttached: outcome.instrumentAttached
            });
            // SIM-MUSIC-WIDGET-1（441）/ SIM-LIVE-SCORE-LINK-1（443）：谱面数据
            // 接缝——只对 midi_clip 材料经 tutorScoreLoader 回读（443 起 App 容器
            // 注入 createTutorScoreLoader，走 GET /agent/tutor/material_score 只读
            // 端点；receipt 带 conversationID=本 surface 的导师会话）。三态：
            // 非 midi_clip（守门不调）/ 失败（loader 降级 null 或抛错）=无谱面
            // 数据，入口不渲染；成功=ScoreModel 入簿。
            const material = tutorMaterialsRef.current.find((item) => item.title === title);
            const loader = tutorScoreLoaderRef.current;
            if (material?.kind === "midi_clip" && loader) {
              void loader(title, {
                conversationID: tutorConversationRef.current ?? "",
                trackID: outcome.trackID,
                clipID: outcome.clipID
              })
                .then((model) => {
                  if (!mountedRef.current || !model) return;
                  setTutorScores((prev) => ({ ...prev, [title]: model }));
                })
                .catch(() => undefined);
            }
          } else {
            setNotice(`材料装载失败：${outcome.reason}`);
          }
        })
        .catch(() => setNotice("材料装载失败：请求未送达。"))
        .finally(() => {
          if (mountedRef.current) setLoadingMaterial(null);
        });
    },
    [tutorProjectPath]
  );

  // CONV-RAIL-CROSS-1（421，B2b）：工程面左栏内容 = 工作区→工作树→分支对话流树
  //（数据=App 注入的 ui state + 其它工作树 version.status 懒加载缓存）；点击任何
  // 非当前分支只进入只读预览，不调 checkout/open_project、不重载工程。
  const conversationRailPortal =
    conversationLive && railHost
      ? createPortal(
          <ConversationRail
            uiState={conversationUIState ?? null}
            expandedWorktreeKeys={expandedWorktreeKeys}
            worktreeStatus={worktreeStatus}
            previewTarget={previewTarget ? { worktreeKey: previewTarget.worktreeKey, branch: previewTarget.branch } : null}
            checkoutBlocked={conversationCheckoutBlocked}
            busy={conversationBusy}
            error={conversationError}
            onSelectBranch={selectConversationBranch}
            onToggleWorktree={toggleWorktree}
            onRefreshWorktree={refreshWorktree}
            onNewConversation={() => void startNewConversation()}
          />,
          railHost
        )
      : null;

  // CONV-RAIL-1（418，B2a）/ CONV-RAIL-CROSS-1（421，B2b）：只读预览内容——
  // 上方动作卡（继续/打开此工作树并继续 + 确认/守卫/失败原因/重试）+ 分支 head
  // 回溯 parent 链的消息路径（Message 组件只读渲染）。
  const previewKind = previewTarget
    ? previewTarget.readOnly
      ? "readonly"
      : previewTarget.isActiveWorktree
        ? "current"
        : "cross"
    : "";
  const conversationPreview = previewTarget ? (
    <div
      className="v5-project-preview"
      data-project-preview
      data-project-preview-branch={previewTarget.branch}
      data-project-preview-worktree={previewTarget.worktreeLabel}
      data-project-preview-kind={previewKind}
    >
      <div className="v5-project-preview-card" data-project-preview-card>
        <div className="v5-project-preview-head">
          <span className="v5-project-preview-title" data-project-preview-title>
            {previewKind === "current"
              ? "正在只读浏览历史对话"
              : previewKind === "cross"
                ? `正在只读浏览「${previewTarget.worktreeLabel}」的历史对话`
                : "正在只读浏览未归属分支"}
          </span>
          <span className="v5-project-preview-branch" data-project-preview-branch-name>
            {previewKind === "current" ? previewTarget.branch : `${previewTarget.worktreeLabel} · ${previewTarget.branch}`}
          </span>
        </div>
        <p className="v5-project-preview-note" data-project-preview-note>
          {previewKind === "current"
            ? "浏览历史对话不切换工程、不重载 DAW，输入已暂停。继续此对话会回到该对话对应的工程状态（当前工程未保存的改动按既有自动保存语义处理）。"
            : previewKind === "cross"
              ? "浏览其它工作树不切换工程、不重载 DAW，输入已暂停。打开此工作树并继续此对话会切换到该工作树的工程状态（当前工程未保存的改动按既有自动保存语义处理）。"
              : "该分支未归属任何可打开的工作树，仅供只读浏览；输入已暂停。"}
        </p>
        {conversationError ? (
          <p className="v5-project-preview-error" data-project-preview-error>
            {conversationError}
          </p>
        ) : null}
        <div className="v5-project-preview-actions" data-project-preview-actions>
          {previewKind === "readonly" ? (
            <span className="v5-project-preview-readonly-note" data-project-preview-readonly-note>
              未归属分支仅支持只读浏览
            </span>
          ) : (
            <button
              type="button"
              className="v5-btn v5-btn--primary"
              data-project-preview-continue
              data-project-preview-action={previewKind}
              disabled={conversationBusy || conversationCheckoutBlocked}
              onClick={() => void continueConversation(previewTarget)}
            >
              {previewKind === "current" ? "继续此对话" : "打开此工作树并继续此对话"}
            </button>
          )}
          <button
            type="button"
            className="v5-btn v5-btn--secondary"
            data-project-preview-return
            disabled={conversationBusy}
            onClick={exitConversationPreview}
          >
            返回当前对话
          </button>
          {conversationCheckoutBlocked ? (
            <span className="v5-project-preview-blocked" data-project-preview-blocked>
              Agent Turn 正在运行；请先 Stop Turn 再继续。
            </span>
          ) : null}
          {conversationBusy ? (
            <span className="v5-project-preview-busy" data-project-preview-busy>
              {previewKind === "current" ? "正在切换工程状态…" : "正在打开工作树并切换工程状态…"}
            </span>
          ) : null}
        </div>
      </div>
      <div className="v5-project-preview-thread" data-project-preview-thread>
        {previewMessages.length === 0 ? (
          <p className="v5-project-preview-empty" data-project-preview-empty>
            该对话流还没有可预览的消息。
          </p>
        ) : (
          previewMessages.map((message) => (
            <Message key={message.id} author={message.author}>
              {message.text}
            </Message>
          ))
        )}
      </div>
    </div>
  ) : null;

  return (
    <div
      className={rootClass}
      data-project-root
      data-project-state={contextLoading ? "loading" : contextError ? "error" : "ready"}
      data-project-context-source={contextSource}
      data-project-bridge={bridgeAvailable ? "available" : fixture ? "fixture" : "unavailable"}
      data-fixture={fixture ? "project-surface" : undefined}
      data-native-focus={presentation.state.window?.foreground ?? "unknown"}
    >
      {conversationRailPortal}
      <div className={frameClass} data-project-frame>
        <header className="v5-project-titlebar" data-project-titlebar>
          <ProjectBadge size={20} />
          <span className="v5-project-titlebar-name" data-project-context-name={contextName}>
            {contextName || "…"}
          </span>
          {state.context?.detail ? (
            <span className="v5-project-titlebar-detail">{state.context.detail}</span>
          ) : null}
          <NativeFocusHint />
          {onViewLauncher ? (
            <button type="button" className="v5-btn v5-btn--secondary v5-project-view-launcher" data-project-view-launcher onClick={() => onViewLauncher(contextName)} disabled={state.replying || bridgeExec?.state === "waiting" || bridgeExec?.state === "pending"} title="查看工程管理；当前工程保持打开">
              查看启动页
            </button>
          ) : null}
          {onOpenWorkbench ? (
            <button
              type="button"
              className="v5-btn v5-btn--secondary v5-project-open-workbench"
              data-project-open-workbench
              onClick={onOpenWorkbench}
            >
              打开工作台
            </button>
          ) : null}
        </header>
        <div className="v5-project-main">
          {contextLoading && !fixture ? (
            <p className="v5-project-context-status" data-project-context-loading>
              正在读取工程上下文…
            </p>
          ) : null}
          {contextError ? (
            <div className="v5-project-context-error" data-project-context-error>
              <span>{contextError || "工程上下文暂不可用"}</span>
              <button type="button" className="v5-btn v5-btn--secondary v5-project-retry" onClick={retryContext} data-project-retry>
                重试
              </button>
            </div>
          ) : null}
          {/* 429：线程内容体模式（live=当前对话，preview=只读分支预览）——只驱动内容体
              过渡动画（CSS 按模式切换重播），titlebar/composer/窗口壳保持静止。 */}
          <div
            className="v5-project-thread"
            data-project-thread
            data-scroll-intentional="thread"
            // fixture/gallery 静态渲染不带模式属性（不做入场动画，渲染树逐字不变）；
            // 仅 live 工程面按 live/preview 模式驱动内容体过渡。
            data-project-thread-mode={fixture ? undefined : conversationPreview ? "preview" : "live"}
          >
            {/* B2a：只读预览优先——浏览非当前对话流时整个线程切换为该分支路径消息，
                实时线程/桥执行块暂时让位；返回或继续后恢复。 */}
            {conversationPreview}
            {conversationPreview ? null : (
              <>
            {/* SHELL-PROJECT-STREAM-FIX-1（427）：工程加载卡（WindowLaunchFeedback/
                LoadingCard）是对话历史里的「装载记录」，固定在消息列表之前——用户/
                agent 消息一律排在它之后；同一时刻只渲染这一张卡（全文件唯一）。 */}
            <div data-project-bridge-exec={bridgeExec?.requestId === presentation.state.requestId ? "" : undefined}
              data-project-bridge-exec-state={bridgeExec?.requestId === presentation.state.requestId ? bridgeExec.state : undefined}>
              <WindowLaunchFeedback onRetry={bridgeExec && bridgeExec.requestId === presentation.state.requestId && lastDirectiveRef.current ? retryLastDirective : undefined} />
            </div>
            {state.thread.map((item) => {
              if (item.kind === "message") {
                return (
                  <Message key={item.id} author={item.author === "user" ? "user" : "vit"}>
                    {item.text}
                  </Message>
                );
              }
              if (item.kind === "trajectory") {
                return <TrajectoryItem key={item.id} view={item.view} />;
              }
              if (item.kind === "macro") {
                return (
                  <div key={item.id} className="v5-project-macro" data-project-macro-id={item.id}>
                    <MacroItem
                      itemId={item.id}
                      view={item.view}
                      onEvent={dispatch}
                      pending={state.pendingMacroId === item.id}
                      service={serviceRef.current}
                      onError={setNotice}
                    />
                  </div>
                );
              }
              if (item.kind === "snapshot") {
                return (
                  <SnapshotItem
                    key={item.id}
                    view={item.view}
                    onUndo={(ref) => {
                      const service = serviceRef.current;
                      const macroItem = state.thread.find(
                        (t) => t.kind === "macro" && t.view.appliedSnapshotRef === ref
                      );
                      if (!service || !macroItem || macroItem.kind !== "macro") return;
                      void (async () => {
                        try {
                          await service.undoSnapshot(ref);
                          dispatch({ type: "macroUndo", id: macroItem.id, snapshotRef: ref });
                        } catch (error) {
                          setNotice(error instanceof Error ? error.message : "撤销请求失败");
                        }
                      })();
                    }}
                  />
                );
              }
              if (item.kind === "directive") {
                // SHELL-6：directive 占位卡（自动执行语态；终态以桥执行块为准）。
                return (
                  <div
                    key={item.id}
                    className="v5-project-directive"
                    data-project-directive
                    data-project-directive-state="auto"
                  >
                    <span className="v5-project-directive-headline">{item.view.headline}</span>
                    {item.view.detail ? <span className="v5-project-directive-detail">{item.view.detail}</span> : null}
                    <span className="v5-project-directive-note">{item.view.note}</span>
                    {item.directive && !bridgeAvailable ? (
                      <span className="v5-project-bridge-note" data-project-bridge-note>
                        {LAUNCHER_BRIDGE_UNAVAILABLE_TEXT}
                      </span>
                    ) : null}
                  </div>
                );
              }
              if (item.kind === "cards") {
                // SHELL-6：结果卡（多命中/最近清单）——点卡=执行该卡 directive。
                return (
                  <div key={item.id} className="v5-project-cards" data-project-cards>
                    {item.cards.map((card) => (
                      <button
                        key={card.id}
                        type="button"
                        className="v5-project-card"
                        data-project-card={card.id}
                        onClick={() => {
                          const cardDirective = card.directive ?? undefined;
                          const mapped = projectThreadItemsFromOutcome({
                            text: "",
                            directive: cardDirective ?? null
                          });
                          dispatch({ type: "outcomeItemsArrived", items: mapped.items });
                          if (mapped.autoDirective) {
                            executeDirective(mapped.autoDirective);
                          }
                        }}
                      >
                        <span className="v5-project-card-name">{card.name || card.filePath}</span>
                        {card.filePath ? <span className="v5-project-card-path">{card.filePath}</span> : null}
                      </button>
                    ))}
                  </div>
                );
              }
              if (item.kind === "governance") {
                // SHELL-6：页内治理三键卡（SHELL-2 语义全 surface 覆盖；选择经
                // 真实桥路径回投宿主执行；已作答后固定呈报不重放）。
                return (
                  <div
                    key={item.id}
                    className="v5-project-governance"
                    data-project-governance
                    data-project-governance-request={item.view.requestID}
                    data-project-governance-answered={item.answered ?? ""}
                  >
                    <span className="v5-project-governance-headline" data-project-governance-headline>
                      {launcherGovernanceHeadline(item.view)}
                    </span>
                    <span className="v5-project-governance-note">
                      请选择保存后切换、直接切换，或留在当前工程。
                    </span>
                    {item.answered ? (
                      <span className="v5-project-governance-answered" data-project-governance-answered-text>
                        {launcherGovernanceAnsweredText(item.answered)}
                      </span>
                    ) : (
                      <div className="v5-project-governance-actions" data-project-governance-actions>
                        <button
                          type="button"
                          className="v5-btn v5-btn--primary"
                          data-project-governance-save
                          disabled={!bridgeAvailable}
                          onClick={() => answerGovernance(item.id, item.view.requestID, "save")}
                        >
                          {LAUNCHER_GOVERNANCE_SAVE_TEXT}
                        </button>
                        <button
                          type="button"
                          className="v5-btn v5-btn--secondary"
                          data-project-governance-switch
                          disabled={!bridgeAvailable}
                          onClick={() => answerGovernance(item.id, item.view.requestID, "switch")}
                        >
                          {LAUNCHER_GOVERNANCE_SWITCH_TEXT}
                        </button>
                        <button
                          type="button"
                          className="v5-btn v5-btn--secondary"
                          data-project-governance-cancel
                          disabled={!bridgeAvailable}
                          onClick={() => answerGovernance(item.id, item.view.requestID, "cancel")}
                        >
                          {LAUNCHER_GOVERNANCE_CANCEL_TEXT}
                        </button>
                      </div>
                    )}
                  </div>
                );
              }
              if (item.kind === "confirm") {
                // SHELL-6：确认承接卡（不变式面——「需要确认」语义回复必伴随
                // 可点交互面；按钮=用户本可亲口说的确认/取消话术走同一通道）。
                return (
                  <div
                    key={item.id}
                    className="v5-project-confirm"
                    data-project-confirm
                    data-project-confirm-answered={item.answered ?? ""}
                  >
                    <span className="v5-project-confirm-note" data-project-confirm-note>{item.view.note}</span>
                    {item.answered ? (
                      <span className="v5-project-confirm-answered" data-project-confirm-answered-text>
                        {item.answered === "approve" ? "已发送「确认执行」。" : "已发送「取消」。"}
                      </span>
                    ) : (
                      <div className="v5-project-confirm-actions" data-project-confirm-actions>
                        <button
                          type="button"
                          className="v5-btn v5-btn--primary"
                          data-project-confirm-approve
                          onClick={() => answerConfirm(item.id, "approve", item.view.approveText, item.view.cancelText)}
                        >
                          {item.view.approveText}
                        </button>
                        <button
                          type="button"
                          className="v5-btn v5-btn--secondary"
                          data-project-confirm-cancel
                          onClick={() => answerConfirm(item.id, "cancel", item.view.approveText, item.view.cancelText)}
                        >
                          {item.view.cancelText}
                        </button>
                      </div>
                    )}
                  </div>
                );
              }
              return (
                <ABItem
                  key={item.id}
                  view={item.view}
                  busy={false}
                  onPrepare={() => {
                    const service = serviceRef.current;
                    if (!service) return;
                    dispatch({ type: "abPrepareStarted", id: item.id });
                    void (async () => {
                      try {
                        const result = await service.prepareAB(item.id);
                        dispatch({ type: "abPrepareSucceeded", id: item.id, bypassRef: result.bypassRef, processedRef: result.processedRef });
                      } catch (error) {
                        dispatch({
                          type: "abPrepareFailed",
                          id: item.id,
                          reason: error instanceof Error ? error.message : "A/B 准备失败"
                        });
                      }
                    })();
                  }}
                />
              );
            })}
            {tutorView ? (
              // key=工程路径：切换工程时重建步骤卡，未提交的草稿不跨工程泄漏。
              <div key={tutorProjectPath} className="v5-project-tutor" data-project-tutor>
                <TutorProgressCard view={tutorView} />
                <TutorStepCard
                  key={`tutor-step-${tutorView.stepIndex}`}
                  view={tutorView}
                  pending={state.replying}
                  onSubmit={(value) => void send(value)}
                />
                {tutorView.materials && tutorView.materials.length > 0 ? (
                  // TUTOR-SIM-4：当前步材料卡（装载态只来自服务端回执）。
                  <div data-tutor-materials>
                    {tutorView.materials.map((material) =>
                      material.kind === "midi_clip" ? (
                        <MidiMaterialCard
                          key={material.title}
                          view={material}
                          pending={loadingMaterial === material.title}
                          onLoad={() => loadTutorMaterial(material.title)}
                          score={tutorScores[material.title]}
                        />
                      ) : (
                        <AudioMaterialCard key={material.title} view={material} />
                      )
                    )}
                  </div>
                ) : null}
                {/* SIM-WIDGET-MOUNT-1（471）+ 525：节奏环节区（W07 Tap 控件产品入口）。
                    拍号显示读工程（music_context.time_signatures）；节拍器开关经
                    /agent/invoke set_click 走内核出声；应用速度经 set_tempo 真发，
                    回执回读核对 fail-honest（反馈位在包装组件内）。
                    挂载锚点=组件自带 data-beatpad-rhythm-card（仅此一处挂载）。 */}
                <BeatPadRhythmCard />
              </div>
            ) : null}
            {/* 520 LESSON-PANEL-1（W-1）+ LESSON-DOC-LOAD-1：课程面板（入口卡+
                流程容器）不再无条件挂载——先读 /agent/lesson/document/status，
                只有 bound && hash_match 才挂 LessonPanel；未绑定/文档变化/读取
                失败显示真实原因与「加载乐局文档…」入口。仅 live 工程面渲染
                （fixture/gallery 渲染树逐字不变）。 */}
            {!fixture && conversationUIState !== undefined ? (
              <LessonDocumentGate
                conversationUIState={conversationUIState}
                contextPath={(state.context?.path ?? "").trim()}
                thread={state.thread}
                onSend={(text) => void send(text)}
              />
            ) : null}
            {notice ? (
              <p className="v5-project-notice" data-project-notice>
                {notice}
                <button type="button" className="v5-btn v5-btn--text" onClick={() => setNotice("")}>
                  知道了
                </button>
              </p>
            ) : null}
            {bridgeExec && bridgeExec.requestId !== presentation.state.requestId ? (
              <div
                className={`v5-project-bridge-exec v5-project-bridge-exec--${
                  bridgeExec.state === "opened" || bridgeExec.state === "dialog_shown"
                    ? "ok"
                    : bridgeExec.state === "waiting" || bridgeExec.state === "pending"
                      ? "wait"
                      : "bad"
                }`}
                data-project-bridge-exec
                data-project-bridge-exec-state={bridgeExec.state}
              >
                <span className="v5-project-bridge-exec-label">{bridgeExecStateLabel(bridgeExec.state)}</span>
                <span className="v5-project-bridge-exec-message">{bridgeExec.message}</span>
                {bridgeExec.state !== "waiting" && bridgeExec.state !== "pending" && launcherDirectiveResultRetryable(bridgeExec.state) ? (
                  <button
                    type="button"
                    className="v5-btn v5-btn--secondary v5-project-bridge-retry"
                    onClick={retryLastDirective}
                    data-project-bridge-retry
                  >
                    重试
                  </button>
                ) : null}
              </div>
            ) : null}
              </>
            )}
          </div>
          <form className="v5-project-composer" data-project-composer onSubmit={onSubmit}>
            {/* D-PROJECT-AUTHORITY-TOGGLE-1：权限开关进工程窗 composer 工具区
                （输入区上方，沿用主 Composer 的 toolbar 形态；不重排既有输入区）。 */}
            <div
              className="composer-toolbar v5-project-composer-toolbar"
              data-project-composer-toolbar
              style={{ marginBottom: 6 }}
            >
              <AuthorityToggle
                authorityMode={authorityMode}
                authorityLocked={authorityToggleLocked}
                onAuthorityModeChange={(mode) => void handleAuthorityModeChange(mode)}
              />
            </div>
            <div
              className="v5-project-composer-slot"
              data-project-composer-state={composerState}
              onFocusCapture={() => dispatch({ type: "composerFocus", focused: true })}
              onBlurCapture={() => dispatch({ type: "composerFocus", focused: false })}
            >
              <TextField
                value={input}
                placeholder={
                  previewing
                    ? "只读浏览中，返回当前对话后可继续输入"
                    : composerDisabled
                      ? "装载完成后可继续输入"
                      : composerBusy
                        ? "Vit 正在回复…"
                        : "告诉 Vit 下一步做什么"
                }
                disabled={composerDisabled || previewing}
                disabledHint="返回当前对话后可继续输入"
                busy={composerBusy}
                onChange={setInput}
                onSend={() => void send(input)}
                onStop={stopReply}
              />
              {/* B2a/B2b：只读预览时输入蒙版——禁用输入并保留「返回当前对话」入口。 */}
              {previewTarget ? (
                <div className="v5-project-composer-mask" data-project-composer-mask>
                  <span className="v5-project-composer-mask-text" data-project-composer-mask-text>
                    正在只读浏览历史对话，输入已暂停
                  </span>
                  <button
                    type="button"
                    className="v5-btn v5-btn--secondary"
                    data-project-composer-mask-return
                    onClick={exitConversationPreview}
                  >
                    返回当前对话
                  </button>
                </div>
              ) : null}
            </div>
          </form>
        </div>
        {onOpenSettings ? (
          <footer className="v5-project-footer">
            <button type="button" className="v5-btn v5-btn--secondary" onClick={onOpenSettings} data-project-settings>
              设置
            </button>
          </footer>
        ) : null}
      </div>
    </div>
  );
}

export default ProjectSurface;
