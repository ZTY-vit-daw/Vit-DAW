// 534-D6A：乐局会话面（第二呈现面）时间轴投影（纯函数，零 React/零 IO）。
//
// 权威来源（卡 §三）：
//   节点边界 = /agent/lesson/state 的 state.events 里 node_entered（detail.phase=首相）；
//   开场 = lesson_started（不单独出点，开场节点本身承接）；出题 = question_presented；
//   判错 = attempt_wrong；完成 = node_done。
//   消息 = ProjectSurface thread 里 kind==="message" 的项（本卡在 projectData 的
//   消息事件分支补 at: number；无 at 的消息按到达序追加在末尾）。
//
// 合并规则（卡 §三）：按 at 升序；同毫秒时节点（教学事件项）在消息前；无 at 的
// 消息按到达序追加在末尾。未知事件 kind 一律忽略并计数（fail-open 展示、
// fail-honest 记录），不猜语义、不用 state.steps 反推事件。

import type { LessonEvent } from "../types";
import type { EnterReceipt, VersionsStatusReceipt } from "../types";

/** 输入消息（ProjectSurface thread 的 message 项结构子集；at 可选）。 */
export type ConversationMessageInput = {
  id: string;
  author: "user" | "vit";
  text: string;
  at?: number;
};

export type TimelineItem =
  | {
      kind: "message";
      key: string;
      at: number | null;
      order: number;
      id: string;
      author: "user" | "vit";
      text: string;
    }
  | { kind: "node"; key: string; at: number | null; order: number; stepID: string; phase: string }
  | {
      kind: "question";
      key: string;
      at: number | null;
      order: number;
      stepID: string;
      variant: string;
      questionID: string;
    }
  | {
      kind: "attempt_wrong";
      key: string;
      at: number | null;
      order: number;
      stepID: string;
      attempt: number;
      phase: string;
    }
  | {
      kind: "node_done";
      key: string;
      at: number | null;
      order: number;
      stepID: string;
      result: string;
    };

export type TimelineBuild = {
  items: TimelineItem[];
  /** 未知事件 kind → 出现次数（fail-honest 计数；不驱动呈现）。 */
  unknownEventKinds: Record<string, number>;
  /** 引擎已登记但本面不渲染的 kind（不计入 unknown；保留原样不猜）。 */
  ignoredEventKinds: Record<string, number>;
};

/** 本面渲染的事件 kind（= 卡 §三 列出的 5 类 + node_done 反馈）。 */
const RENDERED_EVENT_KINDS = new Set(["node_entered", "question_presented", "attempt_wrong", "node_done"]);

/**
 * 引擎事件闭集里本卡不渲染的 kind：已知但不在首段呈现面清单（continue_passed /
 * hint_shown / highlight_shown / equivalent_presented …）。逐字登记，避免把它们
 * 误记成「未知」；不参与时间轴。
 */
const IGNORED_EVENT_KINDS = new Set([
  "lesson_started",
  "continue_passed",
  "hint_shown",
  "highlight_shown",
  "equivalent_presented",
  "redo_started",
  "snapshot_saved",
  "soft_review_recorded",
  "preference_recorded",
  "lesson_saved",
  "node_preset_applied"
]);

/** RFC3339 → epoch ms；缺失/非法 = null（不猜时间）。 */
export function parseEventTime(at: string | undefined): number | null {
  if (typeof at !== "string" || at.trim() === "") return null;
  const parsed = Date.parse(at);
  return Number.isFinite(parsed) ? parsed : null;
}

function eventItemFor(event: LessonEvent, order: number): TimelineItem | null {
  const at = parseEventTime(event.at);
  const stepID = event.step_id ?? "";
  const detail = event.detail ?? {};
  switch (event.kind) {
    case "node_entered":
      if (!stepID) return null;
      return { kind: "node", key: `node:${event.seq}:${stepID}`, at, order, stepID, phase: String(detail.phase ?? "") };
    case "question_presented":
      if (!stepID) return null;
      return {
        kind: "question",
        key: `question:${event.seq}:${stepID}`,
        at,
        order,
        stepID,
        variant: String(detail.variant ?? ""),
        questionID: String(detail.question_id ?? "")
      };
    case "attempt_wrong":
      if (!stepID) return null;
      return {
        kind: "attempt_wrong",
        key: `attempt_wrong:${event.seq}:${stepID}`,
        at,
        order,
        stepID,
        attempt: Number(detail.attempt ?? 0),
        phase: String(detail.phase ?? "")
      };
    case "node_done":
      if (!stepID) return null;
      return {
        kind: "node_done",
        key: `node_done:${event.seq}:${stepID}`,
        at,
        order,
        stepID,
        result: String(detail.result ?? "")
      };
    default:
      return null;
  }
}

/** 同毫秒排序权重：教学事件（节点/测验/反馈）在消息前（卡 §三）。 */
function kindRank(item: TimelineItem): number {
  return item.kind === "message" ? 1 : 0;
}

/** 无 at 项的追加权重：教学事件按事件序在前，消息按到达序在后。 */
function untimedRank(item: TimelineItem): number {
  return item.kind === "message" ? 1 : 0;
}

/**
 * 事件 + 消息 → 单一时间轴。纯函数；不读时钟、不读 state.steps、不补造事件。
 * messages 的到达序 = 传入数组序（含 at 的消息按 at 合并，无 at 的追加末尾）。
 */
export function buildTimeline(events: LessonEvent[], messages: ConversationMessageInput[] = []): TimelineBuild {
  const unknownEventKinds: Record<string, number> = {};
  const ignoredEventKinds: Record<string, number> = {};
  const items: TimelineItem[] = [];

  events.forEach((event, index) => {
    const item = eventItemFor(event, index);
    if (item) {
      items.push(item);
      return;
    }
    if (RENDERED_EVENT_KINDS.has(event.kind)) {
      // 登记为已渲染 kind 但缺 step_id：不可呈现，按未知计数（fail-honest）。
      unknownEventKinds[event.kind] = (unknownEventKinds[event.kind] ?? 0) + 1;
      return;
    }
    if (IGNORED_EVENT_KINDS.has(event.kind)) {
      ignoredEventKinds[event.kind] = (ignoredEventKinds[event.kind] ?? 0) + 1;
      return;
    }
    unknownEventKinds[event.kind] = (unknownEventKinds[event.kind] ?? 0) + 1;
  });

  messages.forEach((message, index) => {
    if (!message.text) return;
    items.push({
      kind: "message",
      key: `message:${message.id}`,
      at: typeof message.at === "number" && Number.isFinite(message.at) ? message.at : null,
      order: index,
      id: message.id,
      author: message.author,
      text: message.text
    });
  });

  const timed = items.filter((item) => item.at !== null);
  const untimed = items.filter((item) => item.at === null);
  timed.sort((left, right) => {
    const delta = (left.at as number) - (right.at as number);
    if (delta !== 0) return delta;
    const rank = kindRank(left) - kindRank(right);
    if (rank !== 0) return rank;
    return left.order - right.order;
  });
  untimed.sort((left, right) => {
    const rank = untimedRank(left) - untimedRank(right);
    if (rank !== 0) return rank;
    return left.order - right.order;
  });

  return { items: [...timed, ...untimed], unknownEventKinds, ignoredEventKinds };
}

/**
 * 进度权威（卡 §三）：state.steps 里 state==="active" 的步；无 active 时取第一个
 * 非 done 的步；全部 done/空 → null。只读服务端投影，不看 UI 本地态。
 */
export function currentStepIDOf(steps: Array<{ step_id: string; state: string }> | null | undefined): string | null {
  if (!Array.isArray(steps) || steps.length === 0) return null;
  const active = steps.find((row) => row.state === "active");
  if (active) return active.step_id || null;
  const pending = steps.find((row) => row.state !== "done");
  return pending?.step_id ?? null;
}

/** 已发生节点 step_id（按事件序；渐进披露的唯一来源）。 */
export function enteredStepIDs(items: TimelineItem[]): string[] {
  const out: string[] = [];
  for (const item of items) {
    if (item.kind === "node" && !out.includes(item.stepID)) out.push(item.stepID);
  }
  return out;
}

/** 已出题 step_id（渐进披露：未来题目内容不得提前出现）。 */
export function questionStepIDs(items: TimelineItem[]): string[] {
  const out: string[] = [];
  for (const item of items) {
    if (item.kind === "question" && !out.includes(item.stepID)) out.push(item.stepID);
  }
  return out;
}

export type DotTitleInfo = { title?: string; kind?: string };

/** 534-D6B1-RAIL-2：摘要卡正文截断上限（字；超出加省略号）。 */
export const SUMMARY_MAX_CHARS = 80;

/**
 * 摘要化（RAIL-2）：折叠空白、去首尾空格；超 80 字截断并加「…」。
 * 结果长度 ≤ 81（80 字 + 省略号）；空输入 → 空串（卡片只显示标题）。
 */
export function truncateSummary(text: string, max = SUMMARY_MAX_CHARS): string {
  const normalized = typeof text === "string" ? text.replace(/\s+/g, " ").trim() : "";
  if (!normalized) return "";
  if (normalized.length <= max) return normalized;
  return `${normalized.slice(0, max).trimEnd()}…`;
}

/** 首句（RAIL-2）：取第一个句末标点前的内容（含标点）；无标点 = 整段；纯空白 = 空串。 */
export function firstSentence(text: string): string {
  const normalized = typeof text === "string" ? text.replace(/\s+/g, " ").trim() : "";
  if (!normalized) return "";
  const match = normalized.match(/^(.+?[。！？!?])/);
  return match ? match[1] : normalized;
}

/** 节点摘要（RAIL-2）：容器按 step_id 生成的标题 + 截断首句；buildDots 只透传不造内容。 */
export type DotNodeSummary = {
  title?: string;
  text?: string;
};

export type TimelineDot = {
  key: string;
  itemKey: string;
  kind: "message" | "node" | "question";
  size: "small" | "large";
  shape: "filled" | "hollow";
  stepID: string;
  current: boolean;
  reviewing: boolean;
  label: string;
  /** 534-D6B1-RAIL-2 摘要卡标题（节点标题 /「你」/「Vit」/ 测验题名；无内部 ID）。 */
  summaryTitle: string;
  /** 534-D6B1-RAIL-2 摘要卡正文（已截断；空串 → 卡片只显示标题）。 */
  summaryText: string;
};

function knowledgeOrdinal(titles: Record<string, DotTitleInfo>, stepID: string): number {
  // 只按调用方给的标题表里的 knowledge 顺序编号（呈现面不复用 YAML 步序）。
  let ordinal = 0;
  for (const key of Object.keys(titles)) {
    if (titles[key]?.kind === "knowledge") ordinal += 1;
    if (key === stepID) return ordinal;
  }
  return 0;
}

/**
 * 步种 → 圆点标签前缀（534-D6B S4a-补）：前端无既有显示名映射（面板/圆点列
 * 只透传），叫法沿本卡口径（开场/赏析/实践/成曲/收局，与 Go 备课话术
 * lessonOpenerKindLabel 同向）。未知/缺失 kind 沿旧回落「开场」（不猜新语义）。
 */
const KIND_LABEL_PREFIX: Record<string, string> = {
  opening: "开场",
  listen_only: "赏析",
  practice1_form: "实践",
  practice2_technique: "实践",
  practice3_reference: "实践",
  final_versions: "成曲",
  closing: "收局"
};

function nodeLabel(stepID: string, titles: Record<string, DotTitleInfo>): string {
  const info = titles[stepID] ?? {};
  const rawTitle = (info.title ?? "").trim();
  const cleaned = rawTitle.replace(/^知识点\s*\d+\s*/, "").replace(/^开场(讲解)?\s*/, "").trim();
  if (info.kind === "knowledge") {
    const ordinal = knowledgeOrdinal(titles, stepID);
    return cleaned ? `知识点 ${ordinal}：${cleaned}` : `知识点 ${ordinal}`;
  }
  const prefix = KIND_LABEL_PREFIX[info.kind ?? ""] ?? "开场";
  return cleaned ? `${prefix}：${cleaned}` : prefix;
}

function messageLabel(author: "user" | "vit", text: string): string {
  const who = author === "user" ? "学生" : "Vit";
  const snippet = text.length > 24 ? `${text.slice(0, 24)}…` : text;
  return `对话：${who}：${snippet}`;
}

function feedbackLabel(stepID: string, titles: Record<string, DotTitleInfo>): string {
  const info = titles[stepID] ?? {};
  const title = (info.title ?? "").trim();
  return title ? `反馈：${title}` : "反馈";
}

/**
 * 圆点列状态（卡 §四.3）：小实心=普通对话位置；大实心=关键节点；空心圆=测验；
 * current=进度权威指向的当前节点（绿）；reviewing=学生正在回看的位置（外圈）。
 * 只由时间轴 + 权威当前步 + 回看点推导，不引入 UI 私有进度。
 *
 * 534-D6B1-RAIL-2：每个点附摘要卡内容——节点摘要只来自容器传入的 nodeSummaries
 * （容器从 enter_step 回执的 step.title + teach.text 首句生成并截断），本函数不造
 * 内容、不读 step_id 以外的身份；消息摘要来自消息正文（截断 80 字），标题用
 * 「你」/「Vit」；反馈与测验无正文时 summaryText 留空（卡片只显示标题）。
 */
export function buildDots(
  items: TimelineItem[],
  options: {
    currentStepID: string | null;
    titles?: Record<string, DotTitleInfo>;
    reviewingItemKey?: string | null;
    nodeSummaries?: Record<string, DotNodeSummary>;
    /** 572：按 `${kind}:${stepID}` 归集的节选行（容器经 buildDotExcerpts 生成）；缺键回落现状。 */
    excerpts?: Record<string, string[]>;
  }
): TimelineDot[] {
  const titles = options.titles ?? {};
  const nodeSummaries = options.nodeSummaries ?? {};
  const reviewingItemKey = options.reviewingItemKey ?? null;
  // 572：节选行 → 摘要卡正文（至多三行，末行超长由 CSS line-clamp 截断）。
  const excerpts = options.excerpts ?? {};
  const excerptOf = (kind: string, stepID: string): string => {
    const lines = excerpts[`${kind}:${stepID}`];
    if (!lines || lines.length === 0) return "";
    return lines.slice(0, 3).map((line) => truncateSummary(line)).join("\n");
  };
  const dots: TimelineDot[] = [];
  for (const item of items) {
    if (item.kind === "message") {
      dots.push({
        key: `dot:${item.key}`,
        itemKey: item.key,
        kind: "message",
        size: "small",
        shape: "filled",
        stepID: "",
        current: false,
        reviewing: item.key === reviewingItemKey,
        label: messageLabel(item.author, item.text),
        summaryTitle: item.author === "user" ? "你" : "Vit",
        summaryText: truncateSummary(item.text)
      });
      continue;
    }
    if (item.kind === "attempt_wrong" || item.kind === "node_done") {
      // 反馈事件在时间轴上不是可复读的正文：卡片只给标题（内容为空时不编造）。
      // 572：节选由容器归集（hint/话术），缺失时维持空（不编造）。
      const summaryText = excerptOf(item.kind, item.stepID);
      dots.push({
        key: `dot:${item.key}`,
        itemKey: item.key,
        kind: "message",
        size: "small",
        shape: "filled",
        stepID: item.stepID,
        current: false,
        reviewing: item.key === reviewingItemKey,
        label: feedbackLabel(item.stepID, titles),
        summaryTitle: feedbackLabel(item.stepID, titles),
        summaryText
      });
      continue;
    }
    if (item.kind === "node") {
      const current = options.currentStepID !== null && item.stepID === options.currentStepID;
      const summary = nodeSummaries[item.stepID] ?? {};
      const summaryTitle = (summary.title ?? "").trim() || nodeLabel(item.stepID, titles);
      const nodeExcerpt = excerptOf("node", item.stepID);
      dots.push({
        key: `dot:${item.key}`,
        itemKey: item.key,
        kind: "node",
        size: "large",
        shape: "filled",
        stepID: item.stepID,
        current,
        reviewing: item.key === reviewingItemKey,
        label: nodeLabel(item.stepID, titles),
        summaryTitle,
        summaryText: nodeExcerpt || truncateSummary(summary.text ?? "")
      });
      continue;
    }
    // question_presented：空心圆（不抢当前进度的绿色实心语义）。
    const questionTitle = (titles[item.stepID]?.title ?? "").trim() || "听辨题";
    dots.push({
      key: `dot:${item.key}`,
      itemKey: item.key,
      kind: "question",
      size: "large",
      shape: "hollow",
      stepID: item.stepID,
      current: false,
      reviewing: item.key === reviewingItemKey,
      label: `测验：${questionTitle}`,
      summaryTitle: `测验：${questionTitle}`,
      summaryText: excerptOf("question", item.stepID)
    });
  }
  return dots;
}

/** 当前进度点的 itemKey（无当前节点 → null）。 */
export function currentDotItemKey(dots: TimelineDot[]): string | null {
  return dots.find((dot) => dot.current)?.itemKey ?? null;
}

/* ------------------- 572：圆点摘要卡节选归集（纯函数） ------------------- */

/** 归集输入：容器持有的回执/记录/本地提示与提交快照（窄形状，不耦合容器态）。 */
export type DotExcerptInput = {
  receipts: Record<string, EnterReceipt>;
  records: Array<{ step_id: string; kind?: string; result?: string; preference?: string }>;
  /** 容器 answerHints：`${stepID}:${attempt}` → 提示文本。 */
  answerHints: Record<string, string>;
  /** 容器提交快照（本会话内；重载丢失时回落为无提交行）。 */
  submitted: Record<string, { key: string; optionText: string }>;
  versionsStatus: VersionsStatusReceipt | null;
  projectName: string;
  closeSaved: boolean;
};

/** 与容器 feedbackTextFor 同款话术（knowledge 步完成回执的反馈文案）。 */
function nodeDoneSpoken(result: string): string {
  switch (result) {
    case "correct":
      return "答对了，我们继续。";
    case "passed_after_hint":
      return "提示后通过——我们继续。";
    case "failed":
      return "这道题先过，课后可以回来重做。";
    case "passed":
      return "这一步完成，继续。";
    default:
      return "";
  }
}

/** 引擎结果 → 学生视角短行（非 knowledge 步的完成行）。 */
function resultShortLine(result: string): string {
  switch (result) {
    case "passed":
    case "correct":
    case "passed_after_hint":
      return "已完成";
    case "failed":
      return "未过（课后可重做）";
    default:
      return "";
  }
}

/**
 * 572：从对话流已有条目（items）+ 容器回执/记录归集每个圆点的节选行
 * （键 = `${kind}:${stepID}`，至多三行）。流里没有该步条目时不产键——
 * buildDots 回落到现状（摘要表文字或只标题）；不编造内容。
 * practice 步在 fallback 相位无回执数据源，不产节选（只标题），待 S4b
 * 步卡入流后由回执 exercise 补。
 */
export function buildDotExcerpts(items: TimelineItem[], input: DotExcerptInput): Record<string, string[]> {
  const out: Record<string, string[]> = {};
  const pushLines = (key: string, lines: string[]) => {
    const cleaned = lines.map((line) => (typeof line === "string" ? line.trim() : "")).filter(Boolean);
    if (cleaned.length === 0) return;
    out[key] = cleaned.slice(0, 3);
  };
  const kindOf = (stepID: string): string =>
    input.receipts[stepID]?.step.kind ?? input.records.find((record) => record.step_id === stepID)?.kind ?? "";

  const promptOf = (stepID: string): string => {
    const payload = input.receipts[stepID]?.payload;
    return payload && typeof payload.prompt === "string" ? payload.prompt.trim() : "";
  };

  for (const item of items) {
    if (item.kind === "node") {
      const receipt = input.receipts[item.stepID];
      const kind = kindOf(item.stepID);
      if (!receipt) continue;
      if (kind === "final_versions") {
        // FIX-S19-YUE2-SINGLE-1：成曲单版（YuE2）——不再有 A/B / 偏好行。
        const v = input.versionsStatus;
        const lines: string[] = [];
        if (v && v.exists && v.ready) {
          lines.push(v.source_fresh === false ? "YuE2 成曲已生成（答题已修改，可重新生成）" : "YuE2 成曲已生成");
        } else if (v && v.exists && !v.ready && v.last_error) {
          lines.push("上次生成失败，可重试");
        } else {
          lines.push("YuE2 成曲尚未生成");
        }
        pushLines(`node:${item.stepID}`, lines);
        continue;
      }
      if (kind === "closing") {
        const lines = [input.projectName.trim() || "尚未命名", input.closeSaved ? "已保存" : "尚未保存"];
        pushLines(`node:${item.stepID}`, lines);
        continue;
      }
      // opening / knowledge / listen_only：讲稿（opener 优先，同呈现面口径）。
      const spoken = (receipt.opener ?? "").trim() || receipt.teach?.text || "";
      const lines = [firstSentence(spoken)];
      if (kind === "knowledge") {
        const prompt = promptOf(item.stepID);
        if (prompt) lines.push(prompt);
      }
      pushLines(`node:${item.stepID}`, lines);
      continue;
    }
    if (item.kind === "question") {
      const lines: string[] = [];
      const prompt = promptOf(item.stepID);
      if (prompt) lines.push(prompt);
      const submitted = input.submitted[item.stepID];
      if (submitted) {
        lines.push(`已提交：${submitted.key} · ${submitted.optionText}`);
      }
      pushLines(`question:${item.stepID}`, lines);
      continue;
    }
    if (item.kind === "attempt_wrong") {
      const hint = input.answerHints[`${item.stepID}:${item.attempt}`];
      pushLines(`attempt_wrong:${item.stepID}`, [hint || "还不对——再听一遍，留意刚才听到的变化。"]);
      continue;
    }
    if (item.kind === "node_done") {
      const spoken = nodeDoneSpoken(item.result) || resultShortLine(item.result);
      pushLines(`node_done:${item.stepID}`, [spoken]);
      continue;
    }
  }
  return out;
}
