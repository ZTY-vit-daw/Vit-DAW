// 534-D6B S1/S2：成曲两版与收局步在会话流内的原生步卡。
//
// 复用纪律：正文与动作全部来自 steps.tsx 的 FinalStep / ClosingStep（含
// MaterialAudition 试听与 SummaryTable 摘要——互斥通道与既有 data-lesson-*
// 锚点语义零改动），本文件只做会话面适配：
//   · variant="conversation"：suppress 可见 h4 标题（步标题只进节点 aria-label）；
//   · 只读经 step.mode 复写为 "review" 注入（复用组件自带只读门，不另造语义）；
//   · 新锚点一律 data-lesson-conv-* 且带步种标识（data-lesson-conv-step）。

import { ClosingStep, FinalStep } from "../steps";
import type { ActiveStep } from "../lessonReducer";
import type { LessonSummary, VersionsStatusReceipt } from "../types";

export function ConversationFinalCard({
  step,
  busy,
  readonly,
  status,
  preparing,
  cancelling,
  error,
  listening,
  listened,
  onGenerate,
  onCancel,
  onListened,
  onContinue,
  onRedo
}: {
  step: ActiveStep;
  busy: boolean;
  readonly: boolean;
  status: VersionsStatusReceipt | null;
  preparing: boolean;
  cancelling: boolean;
  error: { code: string; message: string } | null;
  listening: boolean;
  listened: boolean;
  onGenerate: () => void;
  onCancel: () => void;
  onListened: () => void;
  onContinue: () => void;
  /** FIX-LESSON-REVIEW-ENTRY-1：已完成成曲步的重做（容器走 enter_step redo）。 */
  onRedo?: () => void;
}) {
  // 只读注入：面板语义里 mode==="review" 即全动作禁用；会话面把「非当前步/
  // 已完成」统一复写为 review，复用组件不感知会话面的只读判定。
  const stepView = readonly ? { ...step, mode: "review" as const } : step;
  return (
    <div
      className="lesson-conv-step-card"
      data-lesson-conv-step="final_versions"
      data-lesson-conv-step-id={step.view.step_id}
      data-lesson-conv-readonly={readonly ? "true" : undefined}
    >
      <FinalStep
        step={stepView}
        busy={busy}
        status={status}
        preparing={preparing}
        cancelling={cancelling}
        error={error}
        listening={listening}
        listened={listened}
        onGenerate={onGenerate}
        onCancel={onCancel}
        onListened={onListened}
        onContinue={onContinue}
        onRedo={onRedo}
        variant="conversation"
      />
    </div>
  );
}

export function ConversationClosingCard({
  step,
  busy,
  readonly,
  projectName,
  onProjectNameChange,
  onClose,
  lessonSaved,
  summary,
  summaryUnavailable,
  closeError
}: {
  step: ActiveStep;
  busy: boolean;
  readonly: boolean;
  projectName: string;
  onProjectNameChange: (value: string) => void;
  onClose: () => void;
  lessonSaved: boolean;
  summary: LessonSummary | null;
  /** 重载回看时 E12 摘要取不到的原因（fail-honest 直显；不编造摘要行）。 */
  summaryUnavailable: string;
  /** close 失败的步卡域披露（驻留直至重试；不落会被轮询清掉的共享 error 槽）。 */
  closeError: { code: string; message: string } | null;
}) {
  const stepView = readonly ? { ...step, mode: "review" as const } : step;
  return (
    <div
      className="lesson-conv-step-card"
      data-lesson-conv-step="closing"
      data-lesson-conv-step-id={step.view.step_id}
      data-lesson-conv-readonly={readonly ? "true" : undefined}
    >
      <ClosingStep
        step={stepView}
        busy={busy}
        projectName={projectName}
        onProjectNameChange={onProjectNameChange}
        onClose={onClose}
        lessonSaved={lessonSaved}
        summary={summary}
        variant="conversation"
      />
      {closeError ? (
        <p className="lesson-conv-close-error" data-lesson-conv-close-error={closeError.code}>
          保存失败（{closeError.code}）：{closeError.message}
        </p>
      ) : null}
      {!summary && summaryUnavailable ? (
        <p className="lesson-conv-summary-missing" data-lesson-conv-summary-missing>
          摘要取不到（{summaryUnavailable}）——已保存的结果以工程与课记录为准，这里不编造摘要。
        </p>
      ) : null}
    </div>
  );
}
