// 525 BEATPAD-KERNEL-METRONOME-1：工程音乐上下文读取面单测（纯函数，零出网）。
// 形状权威=内核 528（music_context.click_track_enabled）+ 485（time_signatures
// bar 域表）+ 529（agent 四键白名单透传，缺失键不出现）。断言 fail-honest：
// 缺席/非法 → null，不编造；拍号表单点非法 → 整表不可用；显示分派单段/多段。

import { describe, expect, it } from "vitest";
import {
  formatTimeSignatureTable,
  parseMusicContext,
  parseTimeSignatureTable
} from "./musicContext";

describe("parseMusicContext：fail-honest 缺席面", () => {
  it("result 无 music_context 块 → 全键 null（529 缺失键不出现语义）", () => {
    expect(parseMusicContext(undefined)).toEqual({
      clickEnabled: null,
      timeSignatures: null,
      tempoBpm: null
    });
    expect(parseMusicContext({})).toEqual({
      clickEnabled: null,
      timeSignatures: null,
      tempoBpm: null
    });
    expect(parseMusicContext({ music_context: "not-an-object" })).toEqual({
      clickEnabled: null,
      timeSignatures: null,
      tempoBpm: null
    });
  });

  it("click_track_enabled 缺席 → null；boolean 保真", () => {
    expect(parseMusicContext({ music_context: {} }).clickEnabled).toBeNull();
    expect(parseMusicContext({ music_context: { click_track_enabled: true } }).clickEnabled).toBe(true);
    expect(parseMusicContext({ music_context: { click_track_enabled: false } }).clickEnabled).toBe(false);
    expect(parseMusicContext({ music_context: { click_track_enabled: "yes" } }).clickEnabled).toBeNull();
  });

  it("tempo_bpm 有限正数保真；非法 → null", () => {
    expect(parseMusicContext({ music_context: { tempo_bpm: 96 } }).tempoBpm).toBe(96);
    expect(parseMusicContext({ music_context: { tempo_bpm: 0 } }).tempoBpm).toBeNull();
    expect(parseMusicContext({ music_context: { tempo_bpm: "96" } }).tempoBpm).toBeNull();
  });
});

describe("parseTimeSignatureTable：485 bar 域表", () => {
  it("合法表逐项解析（on_bar_line 缺省 → null 不编造）", () => {
    const table = parseTimeSignatureTable([
      { start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true },
      { start_bar: 5, numerator: 3, denominator: 4 }
    ]);
    expect(table).toEqual([
      { startBar: 1, numerator: 2, denominator: 4, onBarLine: true },
      { startBar: 5, numerator: 3, denominator: 4, onBarLine: null }
    ]);
  });

  it("fail-honest：空表/非数组/单项非法/乱序 → 整表 null（不 partial）", () => {
    expect(parseTimeSignatureTable([])).toBeNull();
    expect(parseTimeSignatureTable("2/4")).toBeNull();
    expect(
      parseTimeSignatureTable([{ start_bar: 0, numerator: 2, denominator: 4 }])
    ).toBeNull();
    expect(
      parseTimeSignatureTable([{ start_bar: 1, numerator: 0, denominator: 4 }])
    ).toBeNull();
    expect(
      parseTimeSignatureTable([{ start_bar: 1, numerator: 2, denominator: 4.5 }])
    ).toBeNull();
    expect(
      parseTimeSignatureTable([
        { start_bar: 5, numerator: 2, denominator: 4 },
        { start_bar: 3, numerator: 3, denominator: 4 }
      ])
    ).toBeNull();
    expect(parseTimeSignatureTable([{ start_bar: 1 }])).toBeNull();
  });
});

describe("formatTimeSignatureTable：显示分派（契约 3）", () => {
  it("单段 → 「2/4」", () => {
    expect(
      formatTimeSignatureTable([
        { startBar: 1, numerator: 2, denominator: 4, onBarLine: true }
      ])
    ).toBe("2/4");
  });

  it("多段 → 首段+变化点（「2/4 → 3/4@5」卡面示例形状）", () => {
    expect(
      formatTimeSignatureTable([
        { startBar: 1, numerator: 2, denominator: 4, onBarLine: true },
        { startBar: 5, numerator: 3, denominator: 4, onBarLine: true },
        { startBar: 9, numerator: 2, denominator: 4, onBarLine: true }
      ])
    ).toBe("2/4 → 3/4@5 → 2/4@9");
  });

  it("不可用 → null（读不到=空+如实披露由调用方面显）", () => {
    expect(formatTimeSignatureTable(null)).toBeNull();
    expect(formatTimeSignatureTable([])).toBeNull();
  });
});

describe("parseMusicContext 端到端形状（528/529 合入后的 get_project_state 回执面）", () => {
  it("mock 真栈同形回执：四键齐全 → 全保真", () => {
    const context = parseMusicContext({
      status: "ok",
      project_path: "D:/demo.vitproj",
      music_context: {
        tempo_bpm: 96,
        time_signature: "2/4",
        time_signature_numerator: 2,
        time_signature_denominator: 4,
        time_sig_setting_count: 2,
        time_signatures: [
          { start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true },
          { start_bar: 5, numerator: 3, denominator: 4, on_bar_line: true }
        ],
        click_track_enabled: false
      }
    });
    expect(context.clickEnabled).toBe(false);
    expect(context.tempoBpm).toBe(96);
    expect(formatTimeSignatureTable(context.timeSignatures)).toBe("2/4 → 3/4@5");
  });
});
