// 520 LESSON-PANEL-1：快照回看（E10/E11）与派生摘要（E12）。
// - 快照音符（start/duration=拍）→ ScoreModel → renderScoreInto 只读谱面；
//   item 缺失（snapshot_missing）如实披露。
// - 摘要=服务端纯函数投影的行表（正文零 LLM 文字由数据面保证）；软条件评议
//   原文按 review_id 经 E13 state 另取（「可点开」）。

import { useEffect, useRef, useState } from "react";
import { renderScoreInto } from "../scoreworkbench/render";
import { snapshotScoreModel } from "./scoreSupport";
import { lessonSnapshots, lessonSnapshot, lessonSummary, lessonState, type LessonIdentity } from "./lessonApi";
import type { LessonSummary, SnapIndexRow, SoftReviewRecord } from "./types";

export function SummaryTable({ summary }: { summary: LessonSummary }) {
  return (
    <div className="lesson-summary" data-lesson-summary>
      <div className="lesson-summary-head" data-lesson-summary-head>
        <span data-lesson-summary-completed={summary.completed ? "true" : "false"}>{summary.completed ? "课已完成" : "课进行中"}</span>
        <span data-lesson-summary-llm-free={summary.llm_free ? "true" : "false"}>{summary.llm_free ? "程序生成（正文零 LLM 文字）" : "来源未知"}</span>
        {!summary.exists ? <span data-lesson-summary-empty>该工程没有课的数据（A13 空视图）。</span> : null}
      </div>
      {summary.rows.map((row) => (
        <div key={row.step_id} className="lesson-summary-row" data-lesson-summary-row={row.step_id} data-lesson-summary-result={row.result ?? ""}>
          <span className="lesson-summary-step">
            {row.step_id} {row.title ?? ""}
          </span>
          <span className="lesson-summary-result">{row.result || "—"}</span>
          <span className="lesson-summary-count">
            提交 {row.submission_count} 次 · 快照 {row.snapshot_count} 份{row.redo_count ? ` · 重做 ${row.redo_count} 次` : ""}
          </span>
          {/* FIX-S19-YUE2-SINGLE-1：S19 不再有 A/B 偏好，摘要不渲染 preference
              （服务端旧记录字段保留兼容，不呈现）。 */}
          {row.soft_review_refs && row.soft_review_refs.length > 0 ? (
            <span className="lesson-summary-softrefs">评议 {row.soft_review_refs.length} 条（原文可点开）</span>
          ) : null}
        </div>
      ))}
    </div>
  );
}

// 摘要面板（Header 抽屉）：E12 拉取 + 软条件原文点开（E13 state）。
export function SummaryPanel({ identity, refreshKey }: { identity: LessonIdentity; refreshKey: number }) {
  const [summary, setSummary] = useState<LessonSummary | null>(null);
  const [error, setError] = useState("");
  const [softReviews, setSoftReviews] = useState<SoftReviewRecord[] | null>(null);
  useEffect(() => {
    let cancelled = false;
    lessonSummary(identity)
      .then((receipt) => {
        if (!cancelled) setSummary(receipt as LessonSummary);
      })
      .catch((failure) => {
        if (!cancelled) setError(failure instanceof Error ? failure.message : String(failure));
      });
    return () => {
      cancelled = true;
    };
  }, [identity.projectPath, identity.projectUUID, refreshKey]);
  return (
    <div className="lesson-summary-panel" data-lesson-summary-panel>
      {error ? <div data-lesson-summary-error>摘要读取失败：{error}</div> : null}
      {summary ? <SummaryTable summary={summary} /> : <div>摘要读取中…</div>}
      <button
        type="button"
        className="v5-btn v5-btn--text"
        data-lesson-softreview-open
        onClick={() => {
          lessonState(identity)
            .then((receipt) => {
              setSoftReviews(receipt.state?.soft_reviews ?? []);
            })
            .catch(() => setSoftReviews([]));
        }}
      >
        点开软条件评议原文
      </button>
      {softReviews ? (
        softReviews.length === 0 ? (
          <div data-lesson-softreview-empty>暂无软条件评议记录。</div>
        ) : (
          softReviews.map((review) => (
            <div key={review.review_id} className="lesson-softreview-full" data-lesson-softreview-full={review.review_id} data-lesson-softreview-status={review.status}>
              <b>{review.step_id}</b> {review.status === "reviewed" ? `评议：${review.verdict ?? ""}${review.pass === null ? "（无法判定，fail-honest）" : ""}` : "评议排队中"}
              {review.reasons && review.reasons.length > 0 ? <div>理由：{review.reasons.join("；")}</div> : null}
              {review.student_choice ? <div>学生选择：{review.student_choice}</div> : null}
            </div>
          ))
        )
      ) : null}
    </div>
  );
}

// 快照回看面板（Header 抽屉）：E10 列表 → E11 渲染素材。
export function SnapshotReviewPanel({ identity, stepID = "", refreshKey }: { identity: LessonIdentity; stepID?: string; refreshKey: number }) {
  const [items, setItems] = useState<SnapIndexRow[] | null>(null);
  const [exists, setExists] = useState(true);
  const [error, setError] = useState("");
  const [openID, setOpenID] = useState("");
  useEffect(() => {
    let cancelled = false;
    lessonSnapshots(identity, stepID)
      .then((receipt) => {
        if (cancelled) return;
        setExists(receipt.exists);
        setItems(receipt.items ?? []);
      })
      .catch((failure) => {
        if (!cancelled) setError(failure instanceof Error ? failure.message : String(failure));
      });
    return () => {
      cancelled = true;
    };
  }, [identity.projectPath, identity.projectUUID, stepID, refreshKey]);
  return (
    <div className="lesson-snapshots" data-lesson-snapshots>
      {error ? <div data-lesson-snapshots-error>快照列表读取失败：{error}</div> : null}
      {!error && items && !exists ? <div data-lesson-snapshots-empty>该工程没有课的数据（A13 空视图，不建目录）。</div> : null}
      {items && items.length === 0 && exists ? <div data-lesson-snapshots-empty>还没有快照（提交实践后生成）。</div> : null}
      {(items ?? []).map((row) => (
        <div key={row.snapshot_id} className="lesson-snapshot-row" data-lesson-snapshot-item={row.snapshot_id}>
          <button
            type="button"
            className="v5-btn v5-btn--text"
            data-lesson-snapshot-open={row.snapshot_id}
            onClick={() => setOpenID(row.snapshot_id)}
          >
            #{row.seq} {row.step_id} {row.phase ?? ""} · {row.note_count} 音
          </button>
        </div>
      ))}
      {openID ? <SnapshotScoreView identity={identity} snapshotID={openID} /> : null}
    </div>
  );
}

// 单份快照谱面（E11 → 模型 → 只读渲染）。
function SnapshotScoreView({ identity, snapshotID }: { identity: LessonIdentity; snapshotID: string }) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const [error, setError] = useState("");
  const [meta, setMeta] = useState("");
  useEffect(() => {
    let cancelled = false;
    const host = hostRef.current;
    if (!host) return;
    lessonSnapshot(identity, snapshotID)
      .then((receipt) => {
        if (cancelled) return;
        if (!receipt.ok) {
          setError(receipt.error?.message ?? "快照读取失败（如实披露）");
          return;
        }
        const model = snapshotScoreModel(receipt.item.notes, receipt.item.meta.phase === "pitch" || receipt.item.meta.phase === "rhythm" ? { numerator: 4, denominator: 4 } : undefined);
        try {
          renderScoreInto(host, model, { width: 340 });
          setMeta(`${receipt.item.meta.step_id} ${receipt.item.meta.phase ?? ""}`);
        } catch (failure) {
          setError(failure instanceof Error ? failure.message : String(failure));
        }
      })
      .catch((failure) => {
        if (!cancelled) setError(failure instanceof Error ? failure.message : String(failure));
      });
    return () => {
      cancelled = true;
    };
  }, [identity.projectPath, identity.projectUUID, snapshotID]);
  return (
    <div className="lesson-snapshot-view" data-lesson-snapshot-view={snapshotID}>
      <div className="lesson-snapshot-meta" data-lesson-snapshot-meta={meta}>
        快照 {snapshotID} {meta}
      </div>
      {error ? <div data-lesson-snapshot-error>{error}</div> : null}
      <div ref={hostRef} className="lesson-score-host" data-lesson-snapshot-svg />
    </div>
  );
}
