// 586 PRACTICE2-PROTOTYPE-SEED-1 / 588 PRACTICE3-REFERENCE-CARD-1：参照卡
// （纯展示、零推导）。
//
// 数据源 = 引擎 StepView.reference_notes（只读，与判分消费同一份音符）：
//   - variant="prototype"（586）：实践二原型（D-3 seed exercise2-prototype，
//     7 音，音高原样）——保留逐音呈现（音高顺序是判分口径）；
//   - variant="reference"（588）：实践三参照节奏（D-3 seed
//     sanhilipu-first-two-phrases-rhythm，22 音，pitch 统一 60=C4 同音占位）。
//     FIX-PRACTICE3-REFERENCE-TEXT-1（2026-12-05 用户裁定）：参照卡不再逐音罗列
//     22 行「第 x 拍起」，改为**文字题面/要求**（design/document s18 exercise.task，
//     经 PracticeStep 透传）+ 一行「参照节奏已预置（八小节 / 2/4）」摘要；逐音表
//     只用于写入内核（reference_notes 数据面不变）。
//
// 593 PRACTICE3-LISTEN-RHYTHM-USE-1（用户现场判定）：参照节奏**不是用来听的**，
// 它是放进答题轨的写作参照——本卡不含任何试听控件；实践三的试听位在卡之前，
// 播《三十里铺》原旋律（见 steps.tsx melody 区）。「放进答题轨」按钮只做回调，
// 写入/新建片段/已有内容判定全在 PracticeStep（服务端仍是不变权威）。
// reference_notes 缺席（引擎 fail-honest/旧回执）=不渲染。

import { pitchName } from "../scoreworkbench/render";
import type { ReferenceNote } from "./types";

function beatText(beats: number): string {
  if (!Number.isFinite(beats)) return "?";
  return Number.isInteger(beats) ? String(beats) : String(Math.round(beats * 1000) / 1000);
}

export type ReferenceCardVariant = "prototype" | "reference";

// 两种变体的标题/口径/按钮文案（数值标题按实际音符数拼；文案不含未验证的承诺）。
const COPY: Record<ReferenceCardVariant, { badge: string; rule: string; hint: string; button: string; summary?: string }> = {
  prototype: {
    badge: "原型",
    rule: "判分口径：原型的音高按顺序都要保留。",
    hint: "可以把原型放进答题轨再改：加花 / 改变节奏 / 旋律移位并作节奏变化都行；答题轨已有内容时不会覆盖。",
    button: "把原型放进答题轨"
  },
  reference: {
    badge: "参照",
    rule: "判分口径：共 16 拍（2/4 八小节），每个音的起点落在十六分音符网格上。",
    hint: "先照这个节奏写满八小节（音高统一用 C4 占位），再给每个音拖音高；答题轨已有内容时不会覆盖。",
    button: "把参照节奏放进答题轨",
    // 用户 2026-12-05：一行摘要代替 22 行逐音列表（数据仍以 reference_notes 全文为准）。
    summary: "参照节奏已预置（八小节 / 2/4）"
  }
};

function titleText(variant: ReferenceCardVariant, count: number): string {
  return variant === "reference" ? `参照节奏（八小节，${count} 个音，2/4）` : `原型（两小节，${count} 个音）`;
}

export function PrototypeCard({
  variant = "prototype",
  notes,
  busy,
  canInsert,
  catalogLoading,
  referenceTask,
  status,
  statusFailed,
  onInsert
}: {
  variant?: ReferenceCardVariant;
  notes: ReferenceNote[];
  busy: boolean;
  canInsert: boolean;
  /**
   * FIX-PRACTICE-UI-2（2026-12-05 用户手测）：答题轨目录还在 loading（自动退避
   * 重试中）时的进度；非空=「放进答题轨」禁用并显示第几次重试。未就绪≠失败：
   * 这里只表示「还不能写」，不渲染错误样式。
   */
  catalogLoading?: { attempt: number; maxAttempts: number } | null;
  /**
   * FIX-PRACTICE3-REFERENCE-TEXT-1（2026-12-05 用户裁定）：实践三参照卡的题面/
   * 要求文字（StepView.exercise.task，来源 design/document s18；内容线维护）。
   * 只用于 variant="reference"；缺席=回退卡内静态写作说明（fail-honest，不空卡）。
   */
  referenceTask?: string;
  status: string;
  statusFailed: boolean;
  onInsert: () => void;
}) {
  if (!Array.isArray(notes) || notes.length === 0) {
    return null;
  }
  const copy = COPY[variant];
  const isReference = variant === "reference";
  const insertBlocked = busy || Boolean(catalogLoading);
  return (
    <div className="lesson-prototype" data-lesson-prototype data-lesson-reference-card={variant}>
      <div className="lesson-prototype-head">
        <span className="lesson-prototype-badge">{copy.badge}</span>
        <span className="lesson-prototype-title" data-lesson-prototype-title>
          {titleText(variant, notes.length)}
        </span>
      </div>
      {isReference ? (
        <>
          <p className="lesson-reference-summary" data-lesson-reference-summary>
            {copy.summary}
          </p>
          <p className="lesson-reference-task" data-lesson-reference-task>
            {referenceTask?.trim() || copy.hint}
          </p>
        </>
      ) : (
        <>
          <ol className="lesson-prototype-notes" data-lesson-prototype-notes>
            {notes.map((note, index) => (
              <li
                key={`reference-note-${index}`}
                className="lesson-prototype-note"
                data-lesson-reference-note
                data-lesson-reference-pitch={note.pitch}
                data-lesson-reference-start={note.start_beats}
              >
                {`${pitchName(note.pitch)} · 第 ${beatText(note.start_beats + 1)} 拍起 · ${beatText(note.duration_beats)} 拍`}
              </li>
            ))}
          </ol>
          <p className="lesson-prototype-rule" data-lesson-prototype-rule>
            {copy.rule}
          </p>
          <p className="lesson-prototype-hint" data-lesson-prototype-hint>
            {copy.hint}
          </p>
        </>
      )}
      {canInsert ? (
        <button
          type="button"
          className="v5-btn v5-btn--secondary"
          data-lesson-prototype-insert
          data-lesson-prototype-insert-busy={insertBlocked ? "true" : "false"}
          disabled={insertBlocked}
          onClick={onInsert}
        >
          {catalogLoading ? "目录获取中…" : busy ? "放入中…" : copy.button}
        </button>
      ) : null}
      {catalogLoading ? (
        <p
          className="lesson-prototype-loading"
          data-lesson-prototype-insert-loading
          data-lesson-prototype-insert-attempt={catalogLoading.attempt}
        >
          答题轨目录获取中（第 {catalogLoading.attempt}/{catalogLoading.maxAttempts} 次自动重试）——就绪后才能放进答题轨。
        </p>
      ) : null}
      {status ? (
        <p
          className="lesson-prototype-status"
          data-lesson-prototype-status
          data-lesson-prototype-status-failed={statusFailed ? "true" : "false"}
        >
          {status}
        </p>
      ) : null}
    </div>
  );
}
