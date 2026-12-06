import { useEffect, useState } from "react";
import {
  projectSegmentAuditionArmed,
  releaseProjectSegmentAudition,
  startProjectSegmentAudition,
  stopProjectSegmentAudition,
  type SegmentAuditionPorts
} from "./projectSegmentAudition";
import { acquireTransportWatcher } from "./playbackMutex";
import { ensureDefaultPlaybackPorts } from "./defaultPorts";

// W06-PLAYER-AB-1（池序 456）：工程面选段试听控制（C2 v1）。
//
// 语义（recon REPORT §1.4-A2 + 主管裁定）：transport_set_loop 模拟区间播放，
// transport.play 起播，区间循环；结束/卸载强制 clear_loop 收敛循环态（B3）。
// 组件卸载即收尾（release）——选段试听不跨组件存续。
//
// B2 纪律：armed 只表示「set_loop+play 已下发」，不冒充播放态（命令回执无
// is_playing）；真实播放态以 ui/state 键族轮询为准（互斥层 transport watcher
// 在挂——外部（如 TopStatusBar）停 transport 时由 watcher 触发循环态收敛）。
//
// C1：本组件属 transport 面——start 即 notifyTransportPlaybackStart（立即停
// browser 面，不等轮询）。
//
// 命令面：transport.set_loop / transport.play / transport.stop /
// transport.clear_loop（全部 RiskDirect mutates=false，catalog.go:1150-1151；
// 工程面试听不改工程内容）。

export type SegmentAuditionControlProps = {
  label?: string;
  /** 区间起点（秒） */
  from: number;
  /** 区间终点（秒） */
  to: number;
  disabled?: boolean;
  /** 测试/宿主注入端口（缺省 /agent/invoke 直发） */
  ports?: Partial<SegmentAuditionPorts>;
};

function formatTime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "--:--";
  const total = Math.floor(seconds);
  return `${String(Math.floor(total / 60)).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}

export function SegmentAuditionControl({ label = "选段试听", from, to, disabled = false, ports }: SegmentAuditionControlProps) {
  const [armed, setArmed] = useState(() => projectSegmentAuditionArmed() !== null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    ensureDefaultPlaybackPorts();
    return acquireTransportWatcher();
  }, []);
  // B3：组件卸载强制收敛循环态（未挂起时空操作）
  useEffect(() => {
    return () => {
      releaseProjectSegmentAudition(ports);
    };
    // ports 以引用稳定性由调用方保证；卸载收尾只用当次闭包
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const start = async () => {
    if (disabled || busy) return;
    setBusy(true);
    setError("");
    try {
      const result = await startProjectSegmentAudition(from, to, ports);
      if (result.ok) {
        setArmed(true);
      } else {
        setArmed(projectSegmentAuditionArmed() !== null);
        setError(result.error);
      }
    } finally {
      setBusy(false);
    }
  };

  const stop = async () => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      const result = await stopProjectSegmentAudition(ports);
      setArmed(projectSegmentAuditionArmed() !== null);
      if (!result.ok) setError(result.error);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      className="widget-segment-audition"
      data-segment-audition={label}
      data-segment-state={armed ? "armed" : "idle"}
      data-segment-busy={busy ? "true" : "false"}
    >
      <span className="widget-audio-title" data-segment-label={label}>{label}</span>
      <span className="widget-audio-hint" data-segment-range={`${formatTime(from)}-${formatTime(to)}`}>
        区间 {formatTime(from)}–{formatTime(to)}
      </span>
      {armed ? (
        <>
          <span className="widget-audio-hint" data-segment-status="looping">选段循环已下发 · 播放态以 transport 面为准</span>
          <button
            type="button"
            className="widget-audio-expand"
            data-segment-stop="true"
            disabled={disabled || busy}
            onClick={() => void stop()}
          >
            停止选段
          </button>
        </>
      ) : (
        <button
          type="button"
          className="widget-audio-expand"
          data-segment-start="true"
          disabled={disabled || busy}
          onClick={() => void start()}
        >
          试听选段
        </button>
      )}
      {error !== "" && <span className="widget-audio-hint" data-segment-error="true">{error}</span>}
    </div>
  );
}
