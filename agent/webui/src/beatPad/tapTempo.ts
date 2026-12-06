// W07-BEATPAD-1：本地 tap 计时（纯函数，零依赖，不碰内核/工程）。
// 语义：用户手敲节拍 → 均化 BPM + 异常间隔剔除。全部纯本地计算，
// 不依赖 LLM、不发起网络请求、不写工程状态（主管裁定 2026-11-21）。
//
// 算法：
//  1. 滚动窗口保留最近 TAP_MAX_SAMPLES 个时间戳；
//  2. 相邻间隔 < TAP_MIN_INTERVAL_MS 视为误触双击，丢弃新 tap（防抖）；
//  3. 相邻间隔 > TAP_SESSION_GAP_MS 视为换段，旧 tap 全部作废（新会话）；
//  4. 间隔序列以中位数为基准做偏差剔除（>25% 偏离剔除），余量求均值；
//  5. BPM = 60000 / 平均间隔，保留 1 位小数。
// 中位数基准保证剔除集永不为空（中位数自身必然在容差内）。

/** 滚动窗口最大样本数（最近 N 个 tap 参与估计）。 */
export const TAP_MAX_SAMPLES = 12;

/** 最小可信间隔（ms）：低于此值的相邻 tap 视为误触双击。约 400 BPM 上限。 */
export const TAP_MIN_INTERVAL_MS = 150;

/** 会话间隔上限（ms）：相邻 tap 超过此间隔即作废旧会话。 */
export const TAP_SESSION_GAP_MS = 2500;

/** 异常剔除容差：间隔与中位数相对偏差超过此值即剔除。 */
export const TAP_OUTLIER_DEVIATION = 0.25;

/** tap 时间戳序列（ms；调用方用 performance.now()/Date.now() 皆可，纯相对量）。 */
export type TapSeries = readonly number[];

export interface TapEstimate {
  /** 估计 BPM（1 位小数）。 */
  bpm: number;
  /** 参与均化的间隔数（= 有效 tap 数 - 1）。 */
  sampleCount: number;
  /** 被剔除的异常间隔数。 */
  rejectedCount: number;
  /** 估计前实际保有的 tap 数（剔除误触/换段后）。 */
  tapCount: number;
}

/** 误触双击防护：新 tap 与最后一个 tap 间隔过近 → 原样返回。 */
export function registerTap(series: TapSeries, timestampMs: number): TapSeries {
  const last = series.length > 0 ? series[series.length - 1] : null;
  if (last !== null && timestampMs - last < TAP_MIN_INTERVAL_MS) {
    return series;
  }
  const next = [...series, timestampMs];
  return next.slice(Math.max(0, next.length - TAP_MAX_SAMPLES));
}

/** 清空 tap 会话（组件 reset / 应用后保留由调用方决定）。 */
export function clearTaps(): TapSeries {
  return [];
}

/**
 * 从 tap 序列估计 BPM；不足以估计（<2 个有效 tap）返回 null。
 * 纯函数：不修改输入序列。
 */
export function estimateBPM(series: TapSeries): TapEstimate | null {
  if (series.length < 2) {
    return null;
  }
  // 换段切割：从末尾向前收集，遇到超过会话间隔的断层即停。
  const kept: number[] = [series[series.length - 1]];
  for (let i = series.length - 1; i > 0; i--) {
    const gap = series[i] - series[i - 1];
    if (gap > TAP_SESSION_GAP_MS) {
      break;
    }
    kept.unshift(series[i - 1]);
  }
  if (kept.length < 2) {
    return null;
  }
  const intervals: number[] = [];
  for (let i = 1; i < kept.length; i++) {
    intervals.push(kept[i] - kept[i - 1]);
  }
  const sorted = [...intervals].sort((a, b) => a - b);
  const median =
    sorted.length % 2 === 1
      ? sorted[(sorted.length - 1) / 2]
      : (sorted[sorted.length / 2 - 1] + sorted[sorted.length / 2]) / 2;
  if (!Number.isFinite(median) || median <= 0) {
    return null;
  }
  const accepted: number[] = [];
  let rejectedCount = 0;
  for (const interval of intervals) {
    if (Math.abs(interval - median) <= median * TAP_OUTLIER_DEVIATION) {
      accepted.push(interval);
    } else {
      rejectedCount++;
    }
  }
  if (accepted.length === 0) {
    // 中位数必然在自身容差内，此分支按构造不可达；fail-honest 兜底。
    return null;
  }
  const mean = accepted.reduce((sum, value) => sum + value, 0) / accepted.length;
  const bpm = Math.round((60000 / mean) * 10) / 10;
  return {
    bpm,
    sampleCount: accepted.length,
    rejectedCount,
    tapCount: kept.length
  };
}
