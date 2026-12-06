// LESSON-PANEL-SYNC-1：教学面板外部相位对齐的纯函数与参数。
//
// 背景：agent 在对话里经 lesson.* 工具推进课程后（例如 teach→main 出题），
// 服务端进度已变，而面板状态是本地 reducer（只在进入/继续/提交时拉取），
// 用户会看到旧相位。这里只做「发现差异 → 交既有 E2 enter_step(work) 重拉」：
// 不新增端点、不本地推导相位、不把轮询结果当进度权威（权威仍是服务端回执）。

import type { LessonState } from "./lessonReducer";
import type { SessionState } from "./types";

// 轮询间隔（卡面：3s；只读 GET /agent/lesson/state）。
export const POLL_INTERVAL_MS = 3000;

// 失败退避：连续失败 n 次后跳过 1/2/4/8 个 tick（即最长 24s 再试），封顶 8。
export const MAX_BACKOFF_TICKS = 8;

export function backoffTicksForFailure(consecutiveFailures: number): number {
  if (consecutiveFailures <= 0) return 0;
  const exponent = Math.min(consecutiveFailures - 1, 3); // 1<<3 = 8
  return Math.min(1 << exponent, MAX_BACKOFF_TICKS);
}

// 外部推进目标：服务端 active 步与新相位（toast 语义=重进该步 work 模式）。
export type ExternalAdvance = { stepID: string; phase: string };

// 比较「服务端 state 的 active 步/相位」与本地呈现面，返回需要重进的步；null=一致。
//
// 只比较 enter_step 回执必然刷新的两个字段（step_id/phase）：回执不更新
// session.lesson_id / steps 长度，若把这些纳入判据，一次刷新无法收敛，会退化成
// 每轮轮询都重进的抖动。步骤完成态由 active 步迁移本身覆盖（作答正确后引擎把
// 下一步置 active），不需要额外比较。
export function externalAdvance(local: LessonState, server: SessionState | null | undefined): ExternalAdvance | null {
  if (!server || !Array.isArray(server.steps)) return null;
  const active = server.steps.find((row) => row.state === "active") ?? null;
  // 无进行中步（课程未开始/已完成）：不打扰本地呈现（摘要/收局面由用户驱动）。
  if (!active) return null;
  // 回顾模式只读：用户正在翻旧步，不把他拽回当前步（卡面「review 保持不变」）。
  if (local.step?.mode === "review") return null;
  const localStepID = local.step?.view.step_id ?? local.session?.current_step_id ?? "";
  const localPhase = local.step?.view.phase ?? "";
  const serverPhase = active.phase ?? "";
  if (localStepID === active.step_id && localPhase === serverPhase) return null;
  return { stepID: active.step_id, phase: serverPhase };
}
