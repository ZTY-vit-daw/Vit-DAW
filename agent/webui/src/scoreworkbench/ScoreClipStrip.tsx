// SCORE-CLIP-STRIP-1（399，父 392）：轨内 clip 时间小条。
//
// 数据面：/agent/ui/state 的 tracks[].clips[] 由内核原样透传（shadow compactTrack
// 不改写 clips 行），真实内核行带 start_seconds/end_seconds/length_seconds
// （146 run 真栈捕获 + harness copyMixObservationClipStart 同键位）。本组件
// 自行解析这几个键，不改 binding.ts（卡片文件域栅栏）：缺键/非数值/end<=start
// 一律诚实降级为「位置未知」清单行，不伪造几何。
//
// 呈现面：只显示当前选中轨道的 MIDI clip（与 scoreCatalog 的 MIDI-only 口径
// 一致）；重叠 clip 用 data-score-clip-overlap + 琥珀色诚实标出（不掩盖不重排）；
// 空轨/删除后失效显式出文案；非 MIDI 片段计数披露不冒充。
//
// 交互面：点选 clip 走容器 choose()——397 的 busy notice、dirty 切换确认、398
// 守卫全部沿用，本组件不自带任何写入路径（零跨 clip 拼接写）。

import type { JsonRecord } from "../types";
import "./scoreclipstrip.css";

export type ClipStripEntry = {
  clipID: string;
  name: string;
  startSeconds: number | null;
  endSeconds: number | null;
  overlap: boolean;
};

function text(value: unknown): string {
  return typeof value === "string" || typeof value === "number" ? String(value).trim() : "";
}

// 内核数值只认 number/数值字符串；NaN/Infinity/空串一律不可得。
function num(value: unknown): number | null {
  if (typeof value === "number") return Number.isFinite(value) ? value : null;
  if (typeof value === "string" && value.trim() !== "") {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }
  return null;
}

function clipIDOf(clip: JsonRecord): string {
  return text(clip.clip_id ?? clip.id);
}

// clipStripLane：把一条原始轨道行解析为小条条目（仅 MIDI，保内核行序）。
// end 缺失但 start+length_seconds 可得时按 start+length 推 end（内核字段语义），
// 仍缺则 start/end 为 null = 几何不可得。overlap 只在几何完整的条目间计算。
export function clipStripLane(trackRow: JsonRecord | null | undefined): ClipStripEntry[] {
  const rows = trackRow && Array.isArray(trackRow.clips) ? (trackRow.clips as JsonRecord[]) : [];
  const entries: ClipStripEntry[] = [];
  for (const clip of rows) {
    if (!clip || typeof clip !== "object") continue;
    const clipID = clipIDOf(clip);
    if (!clipID) continue;
    if (text(clip.clip_type).toLowerCase() !== "midi") continue;
    const start = num(clip.start_seconds);
    let end = num(clip.end_seconds);
    if (end === null && start !== null) {
      const length = num(clip.length_seconds);
      if (length !== null) end = start + length;
    }
    entries.push({ clipID, name: text(clip.name ?? clip.clip_name) || "未命名片段", startSeconds: start, endSeconds: end, overlap: false });
  }
  // 重叠扫描：几何完整（start/end 可得且 span>0）的条目按 start 排序，running
  // max end 之后仍有更早的 start = 区间相交。零长/未知几何不参与，也不被误标。
  const measurable = entries
    .map((entry, index) => ({ entry, index }))
    .filter(({ entry }) => entry.startSeconds !== null && entry.endSeconds !== null && entry.endSeconds > entry.startSeconds)
    .sort((a, b) => (a.entry.startSeconds! - b.entry.startSeconds!) || (a.entry.endSeconds! - b.entry.endSeconds!));
  let runningEnd = -Infinity;
  for (const { entry } of measurable) {
    if (entry.startSeconds! < runningEnd) entry.overlap = true;
    runningEnd = Math.max(runningEnd, entry.endSeconds!);
  }
  return entries;
}

// 几何：origin 取 0 与最小 start 的较小者（负位 clip 不裁掉），horizon 保证
// span ≥1s；条形按真实秒数换算成百分比 left/width，可被 jsdom 逐字断言。
function stripGeometry(entries: ClipStripEntry[]): { origin: number; span: number } | null {
  const measurable = entries.filter((entry) => entry.startSeconds !== null && entry.endSeconds !== null && entry.endSeconds > entry.startSeconds);
  if (!measurable.length) return null;
  const origin = Math.min(0, ...measurable.map((entry) => entry.startSeconds!));
  const horizon = Math.max(origin + 1, ...measurable.map((entry) => entry.endSeconds!));
  return { origin, span: horizon - origin };
}

export function ScoreClipStrip({
  lane,
  selectedClipID = "",
  invalidSelection = false,
  hiddenClipCount = 0,
  disabled = false,
  onSelect
}: {
  lane: ClipStripEntry[];
  selectedClipID?: string;
  invalidSelection?: boolean;
  hiddenClipCount?: number;
  disabled?: boolean;
  onSelect?: (clipID: string) => void;
}) {
  const bars = lane.filter((entry) => entry.startSeconds !== null && entry.endSeconds !== null && entry.endSeconds > entry.startSeconds);
  const unknown = lane.filter((entry) => entry.startSeconds === null || entry.endSeconds === null || entry.endSeconds <= entry.startSeconds);
  const geometry = stripGeometry(lane);
  const empty = bars.length === 0 && unknown.length === 0;
  return (
    <div className="score-clip-strip" data-score-clip-strip data-score-clip-strip-invalid={invalidSelection ? "true" : "false"}>
      <div className="score-clip-strip-heading"><small>片段时间条</small>{hiddenClipCount > 0 && <small data-score-clip-strip-hidden={hiddenClipCount}>{`另有 ${hiddenClipCount} 个非 MIDI 片段未显示`}</small>}</div>
      {empty && <p className="score-clip-strip-message" data-score-clip-strip-empty="true">该轨道还没有可显示的 MIDI 片段</p>}
      {invalidSelection && <p role="alert" className="score-clip-strip-message" data-score-clip-strip-invalid-message>正在编辑的片段已不在该轨道（可能已删除或类型改变），写入保持锁定，请另选片段。</p>}
      {geometry && (
        <div className="score-clip-strip-lane" data-score-clip-lane aria-label="片段时间条">
          {bars.map((entry) => {
            const left = ((entry.startSeconds! - geometry.origin) / geometry.span) * 100;
            const width = ((entry.endSeconds! - entry.startSeconds!) / geometry.span) * 100;
            return (
              <button type="button" key={entry.clipID} className={`score-clip-strip-bar${entry.clipID === selectedClipID ? " is-selected" : ""}`}
                data-score-clip-bar={entry.clipID} data-score-clip-start-seconds={entry.startSeconds} data-score-clip-end-seconds={entry.endSeconds}
                data-score-clip-overlap={entry.overlap ? "true" : "false"} aria-pressed={entry.clipID === selectedClipID} disabled={disabled}
                title={entry.name} style={{ left: `${left}%`, width: `${width}%` }}
                onClick={() => onSelect?.(entry.clipID)}>
                <span>{entry.name}</span>
              </button>
            );
          })}
        </div>
      )}
      {unknown.length > 0 && (
        <div className="score-clip-strip-unknown" data-score-clip-unknown-list aria-label="位置未知的片段">
          {unknown.map((entry) => (
            <button type="button" key={entry.clipID} className="score-clip-strip-unknown-chip" data-score-clip-unknown={entry.clipID}
              aria-pressed={entry.clipID === selectedClipID} disabled={disabled} title="位置或长度不可得，无法按时间摆放"
              onClick={() => onSelect?.(entry.clipID)}>
              {`${entry.name}（位置未知）`}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
