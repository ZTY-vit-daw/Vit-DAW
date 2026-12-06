// SIM-WIDGET-MOUNT-1（471）+ 525 BEATPAD-KERNEL-METRONOME-1：BeatPad 消费端
// 挂载包装——导师面板节奏环节区（ProjectSurface tutor 块）的产品入口面。
//
// 挂载面裁定（勘察结论，依据 coord/runs/SIM-WIDGET-MOUNT-1/REPORT.md §1）：
// - 教学/导师面板节奏环节区（ProjectSurface tutor 块，437/441/443 既有 SIM
//   控件挂载面）；谱面工作台侧栏候选不采纳——W05 工作台是通用编辑面
//   （462 已是指针编辑面），教学演示控件不入编辑工具面。
// - onResult 事件落 feedback 槽（fail-honest：apply_failed 的 error 原样显形，
//   不粉饰成功）。525 增 click 两态事件（节拍器开关走内核 set_click）。
// - invoke 注入缝原样透传（测试零网络；生产默认 invokeAgent /agent/invoke）。
// 红线（525 更新）：拍号显示读工程（music_context.time_signatures）；
// 本组件零 audioPlayer 域接触（456 互斥逻辑只读不动）；零 Web Audio 合成。

import { useState } from "react";
import { BeatPad } from "./BeatPad";
import type { BeatPadInvokeFn, BeatPadResultEvent } from "./beatPadApi";

export interface BeatPadRhythmCardProps {
  /** invoke 注入缝（测试用；透传 BeatPad，默认生产 invokeAgent）。 */
  invoke?: BeatPadInvokeFn;
  className?: string;
}

/** 反馈位文案（fail-honest 面）：成功=回读一致；失败=错误原样显形。 */
function feedbackText(event: BeatPadResultEvent): string {
  if (event.kind === "tempo_applied") {
    return `工程速度已写入：${event.bpm} BPM（内核回读一致）`;
  }
  if (event.kind === "tempo_apply_failed") {
    return `速度应用未生效：${event.error}`;
  }
  if (event.kind === "click_applied") {
    return `节拍器已${event.enabled ? "开启" : "关闭"}（内核回读一致）`;
  }
  return `节拍器开关未生效：${event.error}`;
}

export function BeatPadRhythmCard({ invoke, className }: BeatPadRhythmCardProps) {
  const [result, setResult] = useState<BeatPadResultEvent | null>(null);
  const cls = ["beatpad-rhythm-card", className].filter(Boolean).join(" ");
  return (
    <div className={cls} data-beatpad-rhythm-card="true">
      <BeatPad invoke={invoke} onResult={setResult} />
      <div
        className="beatpad-rhythm-feedback"
        data-beatpad-feedback={result ? result.kind : "empty"}
        role="status"
      >
        {result
          ? feedbackText(result)
          : "敲 TAP 测速；「应用速度」写入工程速度；「节拍器」开关走内核出声。"}
      </div>
    </div>
  );
}
