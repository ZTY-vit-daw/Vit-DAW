// W07-BEATPAD-1 + 525 BEATPAD-KERNEL-METRONOME-1：Tap 与节拍控件（面板组件）。
// 组成：本地 tap 计时（tapTempo 纯函数，契约 4 保留）+ 工程拍号显示（读
// music_context.time_signatures，485/529 披露；读不到=空+如实披露）+
// 节拍器开关（/agent/invoke set_click，回执 click_track_enabled 回读校准）+
// 工程读回一致性（复挂载/窗口聚焦经 get_project_state 刷 music_context）+
// 应用速度（beatPadApi → set_tempo，回执回读核对）。
// 525 退役面：Web Audio 浏览器合成出声零残留（静态扫描测试锚定零标识符）——
// 节拍器出声统一走内核（谱内换拍号重音=内核 ClickGenerator 行为，webui 零重音
// 合成、零新增视觉拍点，契约 5）；演示拍号局部态/本地选择器退役（契约 3）。
// 本模块自包含未挂载 App：消费端（ProjectSurface tutor 块）挂载并订阅 onResult。
// invoke 注入缝供单测使用；生产走 lib/api invokeAgent。

import { useEffect, useMemo, useRef, useState } from "react";
import { invokeAgent } from "../lib/api";
import type { BeatPadInvokeFn, BeatPadResultListener } from "./beatPadApi";
import { applyTempo, fetchMusicContext, setClick } from "./beatPadApi";
import {
  formatTimeSignatureTable,
  type TimeSignaturePoint
} from "./musicContext";
import {
  clearTaps,
  estimateBPM,
  registerTap,
  type TapSeries
} from "./tapTempo";
import "./beatPad.css";

/** 节拍器开关三态：true/false=内核披露；null=未读数（刷新未完成或未披露）。 */
type MetroToggleState = boolean | null;

/** 拍号显示来源（诚实披露面）：unread=刷新未完成；project=工程读数；unavailable=读不到。 */
type TimesigSource = "unread" | "project" | "unavailable";

export interface BeatPadProps {
  /** invoke 注入缝（测试用；默认生产 invokeAgent）。 */
  invoke?: BeatPadInvokeFn;
  /** 结果事件监听（消费端接口；ProjectSurface tutor 块经 RhythmCard 订阅）。 */
  onResult?: BeatPadResultListener;
  className?: string;
}

export function BeatPad({ invoke, onResult, className }: BeatPadProps) {
  const [taps, setTaps] = useState<TapSeries>(clearTaps());
  const [metroOn, setMetroOn] = useState<MetroToggleState>(null);
  const [metroApplying, setMetroApplying] = useState(false);
  const [timesig, setTimesig] = useState<TimeSignaturePoint[] | null>(null);
  const [timesigSource, setTimesigSource] = useState<TimesigSource>("unread");
  const [applying, setApplying] = useState(false);
  const [status, setStatus] = useState("");
  // 刷新在途镜（ref）：窗口聚焦刷新不得覆盖 set_click 回执的在途校准窗。
  const metroApplyingRef = useRef(false);
  const invokeFn: BeatPadInvokeFn = useMemo(
    () => invoke ?? ((payload) => invokeAgent(payload)),
    [invoke]
  );

  const estimate = useMemo(() => estimateBPM(taps), [taps]);

  // 一致性读回：复挂载 + 窗口聚焦 → get_project_state 刷 music_context
  // （529 透传面）。开关在途时跳过（回执校准优先，避免乱序回包覆盖）。
  useEffect(() => {
    let cancelled = false;
    const refresh = async (): Promise<void> => {
      if (metroApplyingRef.current) {
        return;
      }
      const result = await fetchMusicContext(invokeFn);
      if (cancelled) {
        return;
      }
      if (!result.ok) {
        setTimesig(null);
        setTimesigSource("unavailable");
        return;
      }
      setMetroOn(result.context.clickEnabled);
      const label = formatTimeSignatureTable(result.context.timeSignatures);
      if (result.context.timeSignatures !== null && label !== null) {
        setTimesig(result.context.timeSignatures);
        setTimesigSource("project");
      } else {
        setTimesig(null);
        setTimesigSource("unavailable");
      }
    };
    const onFocus = (): void => {
      void refresh();
    };
    void refresh();
    window.addEventListener("focus", onFocus);
    return () => {
      cancelled = true;
      window.removeEventListener("focus", onFocus);
    };
  }, [invokeFn]);

  const handleTap = (): void => {
    setTaps((current) => registerTap(current, performance.now()));
  };

  const handleReset = (): void => {
    setTaps(clearTaps());
    setStatus("");
  };

  // 节拍器开关（契约 2）：set_click 直发 + 回执 click_track_enabled 即时校准。
  // 未读数（null）时首次点击按「开」意图发（fail-honest：回执说了算）。
  const handleMetroToggle = async (): Promise<void> => {
    if (metroApplying) {
      return;
    }
    const target = metroOn === null ? true : !metroOn;
    setMetroApplying(true);
    metroApplyingRef.current = true;
    setStatus("");
    try {
      const result = await setClick(invokeFn, target, { onResult });
      if (result.ok) {
        setMetroOn(result.enabled);
        setStatus(`节拍器已${result.enabled ? "开启" : "关闭"}（内核回读一致）`);
      } else {
        setStatus(`节拍器开关未生效：${result.error}`);
      }
    } finally {
      metroApplyingRef.current = false;
      setMetroApplying(false);
    }
  };

  const handleApply = async (): Promise<void> => {
    if (!estimate || applying) {
      return;
    }
    setApplying(true);
    setStatus("");
    try {
      const result = await applyTempo(invokeFn, estimate.bpm, { onResult });
      setStatus(
        result.ok
          ? `已应用速度 ${result.bpm} BPM（回读一致）`
          : `应用失败：${result.error}`
      );
    } finally {
      setApplying(false);
    }
  };

  const timesigLabel =
    timesigSource === "project" ? formatTimeSignatureTable(timesig) ?? "" : "";
  const timesigNote =
    timesigSource === "project"
      ? "工程拍号"
      : timesigSource === "unread"
        ? "拍号读数中…"
        : "拍号不可用（工程未披露）";

  const cls = ["beatpad", className].filter(Boolean).join(" ");
  return (
    <div className={cls} data-beatpad="true">
      <div className="beatpad-head">
        <span className="beatpad-title">节拍</span>
        <span
          className="beatpad-timesig"
          data-beatpad-timesig={timesigLabel}
          title={timesigNote}
        >
          {timesigSource === "project" ? timesigLabel : timesigNote}
        </span>
      </div>

      <button
        type="button"
        className="beatpad-tap"
        data-beatpad-tap="true"
        onClick={handleTap}
      >
        TAP
      </button>

      <div className="beatpad-bpm" data-beatpad-bpm={estimate ? String(estimate.bpm) : ""}>
        {estimate ? estimate.bpm.toFixed(1) : "--.-"}
        <span className="beatpad-bpm-unit"> BPM</span>
      </div>
      <div className="beatpad-tapmeta" data-beatpad-tapmeta="true">
        {estimate
          ? ` taps=${estimate.sampleCount}${
              estimate.rejectedCount > 0 ? ` 剔除=${estimate.rejectedCount}` : ""
            }`
          : " 敲两下起测"}
      </div>

      <div className="beatpad-actions">
        <button
          type="button"
          className="beatpad-btn"
          data-beatpad-metro-toggle={
            metroOn === null ? "unknown" : metroOn ? "on" : "off"
          }
          aria-pressed={metroOn === true}
          disabled={metroApplying}
          onClick={() => {
            void handleMetroToggle();
          }}
        >
          {metroApplying
            ? "节拍器切换中…"
            : metroOn === null
              ? "节拍器（未读数）"
              : metroOn
                ? "关闭节拍器"
                : "开启节拍器"}
        </button>
        <button
          type="button"
          className="beatpad-btn beatpad-btn--primary"
          data-beatpad-apply="true"
          disabled={!estimate || applying}
          onClick={() => {
            void handleApply();
          }}
        >
          应用速度
        </button>
        <button type="button" className="beatpad-btn" data-beatpad-reset="true" onClick={handleReset}>
          重置
        </button>
      </div>

      <div className="beatpad-status" data-beatpad-status={status ? "set" : "empty"}>
        {status}
      </div>
    </div>
  );
}
