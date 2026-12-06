// 525 BEATPAD-KERNEL-METRONOME-1：工程音乐上下文读取面（纯函数，零出网）。
// 形状权威：
// - 内核 appendMusicContextDisclosure（CommandDispatcher.cpp，528 后含
//   click_track_enabled，与 set_click 回执同源 bool）；
// - time_signatures=485 披露（TimeSignatureService.describeTimeSignatures：
//   {start_bar, numerator, denominator, on_bar_line}，start_bar 从 1 起排序）；
// - agent 侧 529 shadow Summary 四键白名单透传：tempo_bpm / time_signature /
//   time_signatures / click_track_enabled——缺失键不出现（fail-honest），
//   块缺席/非对象则整键不出现。
// 语义：解析面不抛不编造——任一键非法/缺席按「不可用」（null）如实呈报；
// 拍号表任一项非法 → 整表不可用（不 partial，避免半真半假显示）。

import type { JsonRecord } from "../types";

/** 单个拍号点（内核 485 披露的 bar 域表；on_bar_line 内核缺省时为 null）。 */
export interface TimeSignaturePoint {
  startBar: number;
  numerator: number;
  denominator: number;
  onBarLine: boolean | null;
}

/** music_context 读回面（null=该键未披露/非法，fail-honest 不可用）。 */
export interface ProjectMusicContext {
  clickEnabled: boolean | null;
  timeSignatures: TimeSignaturePoint[] | null;
  /** tempo_bpm（可选用途：当前无消费面；透传保真）。 */
  tempoBpm: number | null;
}

function isRecord(value: unknown): value is JsonRecord {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function asFiniteNumber(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function asPositiveInt(value: unknown): number | null {
  const n = asFiniteNumber(value);
  return n !== null && Number.isInteger(n) && n >= 1 ? n : null;
}

/** 解析 time_signatures 线格式数组；任一项非法/空表 → null（整表不可用）。 */
export function parseTimeSignatureTable(value: unknown): TimeSignaturePoint[] | null {
  if (!Array.isArray(value) || value.length === 0) {
    return null;
  }
  const points: TimeSignaturePoint[] = [];
  let previousStartBar = 0;
  for (const raw of value) {
    if (!isRecord(raw)) {
      return null;
    }
    const startBar = asPositiveInt(raw.start_bar);
    const numerator = asPositiveInt(raw.numerator);
    const denominator = asPositiveInt(raw.denominator);
    if (startBar === null || numerator === null || denominator === null) {
      return null;
    }
    // 内核 485 保序披露（start_bar 严格升序、首项 1）；乱序=不可信表，整表弃用。
    if (startBar <= previousStartBar) {
      return null;
    }
    previousStartBar = startBar;
    const onBarLine = typeof raw.on_bar_line === "boolean" ? raw.on_bar_line : null;
    points.push({ startBar, numerator, denominator, onBarLine });
  }
  return points;
}

/** 解析 get_project_state 回执（result 层）的 music_context 块。 */
export function parseMusicContext(result: unknown): ProjectMusicContext {
  const context: ProjectMusicContext = {
    clickEnabled: null,
    timeSignatures: null,
    tempoBpm: null
  };
  if (!isRecord(result) || !isRecord(result.music_context)) {
    return context;
  }
  const mc = result.music_context;
  if (typeof mc.click_track_enabled === "boolean") {
    context.clickEnabled = mc.click_track_enabled;
  }
  context.timeSignatures = parseTimeSignatureTable(mc.time_signatures);
  const tempo = asFiniteNumber(mc.tempo_bpm);
  if (tempo !== null && tempo > 0) {
    context.tempoBpm = tempo;
  }
  return context;
}

/**
 * 拍号表显示分派：单段「2/4」；多段「首段 → 变化点@start_bar」（如
 * 「2/4 → 3/4@5」）。不可用/空表 → null（调用方按读不到=空+如实披露面处理）。
 */
export function formatTimeSignatureTable(points: TimeSignaturePoint[] | null): string | null {
  if (!points || points.length === 0) {
    return null;
  }
  const first = points[0];
  let label = `${first.numerator}/${first.denominator}`;
  for (let i = 1; i < points.length; i += 1) {
    const point = points[i];
    label += ` → ${point.numerator}/${point.denominator}@${point.startBar}`;
  }
  return label;
}
