// W07-BEATPAD-1 + 525 BEATPAD-KERNEL-METRONOME-1：面板渲染锚点单测
// （house 模式 renderToStaticMarkup，node 环境——静态渲染不跑 effect，
// 刷新/开关交互归 jsdom 挂载测与 e2e）。
// 断言语义锚点（data-*）与诚实缺测态：拍号读工程（初始未读数面）、
// 节拍器开关三态（unknown/on/off）、Web Audio 合成退役零残留（模块面
// 无「节拍试听」/「演示拍号」字样；运行面无 AudioContext 归 e2e 断言）。

import { renderToStaticMarkup } from "react-dom/server";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { BeatPad } from "./BeatPad";

const BEATPAD_DIR = dirname(fileURLToPath(import.meta.url));

describe("BeatPad 渲染锚点", () => {
  it("根锚点+TAP 按钮+应用速度无估计禁用+重置在场", () => {
    const markup = renderToStaticMarkup(<BeatPad />);
    expect(markup).toContain('data-beatpad="true"');
    expect(markup).toContain('data-beatpad-tap="true"');
    expect(markup).toContain("TAP");
    expect(markup).toContain('data-beatpad-apply="true"');
    expect(markup).toContain("disabled");
    expect(markup).toContain("应用速度");
    expect(markup).toContain('data-beatpad-reset="true"');
    expect(markup).toContain("重置");
  });

  it("节拍器开关初始 unknown 三态锚点（未读数不假报 on/off）", () => {
    const markup = renderToStaticMarkup(<BeatPad />);
    expect(markup).toContain('data-beatpad-metro-toggle="unknown"');
    expect(markup).toContain("节拍器（未读数）");
    expect(markup).not.toContain('aria-pressed="true"');
  });

  it("无 tap 估计 → BPM 缺测占位 --.-（不编造数值）", () => {
    const markup = renderToStaticMarkup(<BeatPad />);
    expect(markup).toContain("--.-");
    expect(markup).toContain("敲两下起测");
    expect(markup).toContain('data-beatpad-bpm=""');
  });

  it("拍号显示初始未读数：data-beatpad-timesig 锚空值 + 诚实披露文案（读不到=空）", () => {
    const markup = renderToStaticMarkup(<BeatPad />);
    expect(markup).toContain('data-beatpad-timesig=""');
    expect(markup).toContain("拍号读数中…");
    // 退役面零残留：本地拍号选择器与「演示拍号」披露不再出现。
    expect(markup).not.toContain("演示拍号");
    expect(markup).not.toContain("data-beatpad-sig=");
  });

  it("状态区空态锚点在场（status=empty）", () => {
    const markup = renderToStaticMarkup(<BeatPad />);
    expect(markup).toContain('data-beatpad-status="empty"');
  });

  it("className 透传（消费端挂载点样式扩展）", () => {
    const markup = renderToStaticMarkup(<BeatPad className="extra-slot" />);
    expect(markup).toContain("beatpad extra-slot");
  });
});

describe("BeatPad 退役面（契约 1：Web Audio 合成退役）", () => {
  it("组件源零 AudioContext/oscillator/Metronome 残留（模块面静态核查）", () => {
    const source = readFileSync(resolve(BEATPAD_DIR, "BeatPad.tsx"), "utf8");
    expect(source).not.toContain("AudioContext");
    expect(source).not.toContain("oscillator");
    expect(source).not.toContain("createOscillator");
    expect(source).not.toContain("Metronome");
    expect(source).not.toContain("clickSchedule");
    expect(source).not.toContain("节拍试听");
  });

  it("clickSchedule 模块已退役（出声面无消费方，文件不存在）", () => {
    const exists = (file: string): boolean => {
      try {
        readFileSync(resolve(BEATPAD_DIR, file), "utf8");
        return true;
      } catch {
        return false;
      }
    };
    expect(exists("clickSchedule.ts")).toBe(false);
    expect(exists("clickSchedule.test.ts")).toBe(false);
  });

  it("tap tempo 保留锚定（tapTempo 模块仍在卷，契约 4）", () => {
    expect(existsModule("tapTempo.ts")).toBe(true);
  });

  function existsModule(file: string): boolean {
    try {
      readFileSync(resolve(BEATPAD_DIR, file), "utf8");
      return true;
    } catch {
      return false;
    }
  }
});
