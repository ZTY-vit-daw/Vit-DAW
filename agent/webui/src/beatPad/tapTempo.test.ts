// W07-BEATPAD-1：tap 算法单测（固定间隔→BPM、异常间隔剔除、误触防抖、换段切割）。
// 纯函数测试：时间戳为任意相对量（ms），不依赖真实时钟。

import { describe, expect, it } from "vitest";
import {
  TAP_MAX_SAMPLES,
  TAP_MIN_INTERVAL_MS,
  TAP_SESSION_GAP_MS,
  clearTaps,
  estimateBPM,
  registerTap
} from "./tapTempo";

/** 等间隔序列：起点 1000，间隔 intervalMs，共 n 个 tap。 */
function regularTaps(intervalMs: number, n: number, start = 1000): number[] {
  return Array.from({ length: n }, (_, i) => start + i * intervalMs);
}

describe("estimateBPM：固定间隔序列 → BPM", () => {
  it("500ms 等间隔 ×6 → 120 BPM，零剔除", () => {
    const estimate = estimateBPM(regularTaps(500, 6));
    expect(estimate).not.toBeNull();
    expect(estimate?.bpm).toBe(120);
    expect(estimate?.sampleCount).toBe(5);
    expect(estimate?.rejectedCount).toBe(0);
  });

  it("300ms 等间隔 → 200 BPM（换算 60000/interval）", () => {
    const estimate = estimateBPM(regularTaps(300, 5));
    expect(estimate?.bpm).toBe(200);
  });

  it("600ms 等间隔 → 100 BPM", () => {
    const estimate = estimateBPM(regularTaps(600, 4));
    expect(estimate?.bpm).toBe(100);
  });

  it("两个 tap（单间隔）即给出估计", () => {
    const estimate = estimateBPM(regularTaps(400, 2));
    expect(estimate?.bpm).toBe(150);
    expect(estimate?.sampleCount).toBe(1);
  });

  it("不足两个 tap → null（诚实缺测，不编造）", () => {
    expect(estimateBPM(clearTaps())).toBeNull();
    expect(estimateBPM([1000])).toBeNull();
  });

  it("1 位小数：非整 BPM 序列保精度", () => {
    // 520ms → 60000/520 = 115.38... → 115.4
    const estimate = estimateBPM(regularTaps(520, 4));
    expect(estimate?.bpm).toBe(115.4);
  });
});

describe("estimateBPM：异常间隔剔除", () => {
  it("常态 500ms 序列混入 1000ms 异常间隔 → 剔除后仍 120 BPM", () => {
    const taps = [1000, 1500, 2000, 2500, 3500, 4000]; // 第4间隔=1000ms（漏拍）
    const estimate = estimateBPM(taps);
    expect(estimate?.rejectedCount).toBe(1);
    expect(estimate?.bpm).toBe(120);
    expect(estimate?.sampleCount).toBe(4);
  });

  it("混入过短异常间隔：早拍污染相邻两间隔（350ms+650ms）均剔除，估计不受扰", () => {
    const taps = [1000, 1500, 2000, 2350, 3000, 3500]; // 第3个 tap 偏早 → 350/650 两间隔超容差
    const estimate = estimateBPM(taps);
    expect(estimate?.rejectedCount).toBe(2);
    expect(estimate?.bpm).toBe(120);
    expect(estimate?.sampleCount).toBe(3);
  });

  it("无异常时 rejectedCount=0（正常序列不受影响）", () => {
    const estimate = estimateBPM(regularTaps(500, 8));
    expect(estimate?.rejectedCount).toBe(0);
    expect(estimate?.bpm).toBe(120);
  });
});

describe("registerTap：误触防抖与窗口", () => {
  it("间隔 < TAP_MIN_INTERVAL_MS 的连击被丢弃（返回原序列）", () => {
    const taps = regularTaps(500, 3);
    const next = registerTap(taps, taps[2] + 50);
    expect(next).toBe(taps as unknown as number[]);
    expect(next.length).toBe(3);
  });

  it("间隔恰为 TAP_MIN_INTERVAL_MS 时接受（边界内含）", () => {
    const taps = regularTaps(500, 2);
    const next = registerTap(taps, taps[1] + TAP_MIN_INTERVAL_MS);
    expect(next.length).toBe(3);
  });

  it("滚动窗口最多保留 TAP_MAX_SAMPLES 个 tap", () => {
    let taps = clearTaps();
    for (let i = 0; i < TAP_MAX_SAMPLES + 5; i++) {
      taps = registerTap(taps, 1000 + i * 500);
    }
    expect(taps.length).toBe(TAP_MAX_SAMPLES);
    expect(taps[0]).toBe(1000 + 5 * 500);
  });
});

describe("estimateBPM：换段切割", () => {
  it("间隔超 TAP_SESSION_GAP_MS 的旧 tap 不参与估计（新会话从头累计）", () => {
    const taps = [...regularTaps(500, 4, 1000), 6000, 6500, 7000];
    const estimate = estimateBPM(taps);
    expect(estimate?.tapCount).toBe(3);
    expect(estimate?.bpm).toBe(120);
  });

  it("换段后新会话仅 1 个 tap → null", () => {
    const taps = [...regularTaps(500, 4, 1000), 6000];
    expect(estimateBPM(taps)).toBeNull();
  });

  it("间隔恰为 TAP_SESSION_GAP_MS 时同会话（边界内含）：2500ms → 24 BPM", () => {
    const taps = [1000, 1000 + TAP_SESSION_GAP_MS];
    const estimate = estimateBPM(taps);
    expect(estimate?.bpm).toBe(24);
  });
});
