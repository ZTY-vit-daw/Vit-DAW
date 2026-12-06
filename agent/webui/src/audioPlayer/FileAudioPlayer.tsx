import { useEffect, useId, useRef, useState } from "react";
import { audioPlayerSourceURL } from "../widgets/AudioPlayer";
import "../widgets/widgets.css";
import {
  acquireTransportWatcher,
  notifyBrowserPlaybackStart,
  useBrowserFaceNonce
} from "./playbackMutex";
import { ensureDefaultPlaybackPorts } from "./defaultPorts";
import {
  normalizeSegmentRange
} from "./projectSegmentAudition";

// W06-PLAYER-AB-1（池序 456）：文件面播放器——artifact URL 直连 + 区间播放
// （play_from_to v1 主管裁定 C2：文件面=浏览器 audio 元素区间，天然支持）。
//
// 与 widgets/AudioPlayer 的关系：消费层组件。外观复用 widget-audio 样式类
// （widgets.css 只读 import，不动 widgets/ 域）；差异点：
//  - 挂三态互斥（playbackMutex）：切入时调 transport.stop+audition.stop（C1），
//    接收全局 nonce 暂停（transport/audition 面启动时反向停浏览器面）；
//  - 区间播放（from/to）：起播先 seek 到 from，播放越过 to 即停（B1：时长以
//    onLoadedMetadata 实测为准，durationHint 只是缺测时的声明坐标披露）；
//  - <audio> 带 data-playback-face-id 标签：DOM 兜底暂停可排除自身实例。
//
// 诚实边界：无有效媒体引用时降级（禁用播放、占位披露），不伪造可播状态；
// 自动播放被浏览器策略拦截时 play() 的 promise 拒绝按未播报处理（停止条件
// 已在卡面声明：autoplay/artifact URL 权限致不可播按 §8 分类，真栈腿取证）。

export type FileAudioPlayerProps = {
  title: string;
  /** 工件 id：走既有 preview URL 机制（artifactFileURL） */
  artifactID?: string;
  /** 显式音频 URL，优先级高于 artifactID */
  src?: string;
  /** 区间起点（秒）：与 to 同给时启用区间播放（play_from_to v1 文件面） */
  from?: number;
  /** 区间终点（秒） */
  to?: number;
  /** 调用方声明的时长参考（秒）：仅实测时长缺测时披露，不冒充实测 */
  durationHint?: number;
  defaultExpanded?: boolean;
  expandable?: boolean;
  disabled?: boolean;
};

function formatTime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "--:--";
  const total = Math.floor(seconds);
  const minutes = Math.floor(total / 60);
  return `${String(minutes).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}

/** 区间播放推进判定（纯函数，单测锚点）：越过终点即停 */
export function shouldPauseAtRangeEnd(currentSeconds: number, to: number): boolean {
  return Number.isFinite(currentSeconds) && Number.isFinite(to) && currentSeconds >= to;
}

/** 区间起播位置：钳进 [0, to] */
export function clampRangeStart(from: number, to: number): number {
  const lower = Number.isFinite(from) ? Math.max(0, from) : 0;
  const upper = Number.isFinite(to) ? Math.max(lower, to) : lower;
  return Math.min(lower, upper);
}

export function FileAudioPlayer({
  title,
  artifactID,
  src,
  from,
  to,
  durationHint,
  defaultExpanded = false,
  expandable = true,
  disabled = false
}: FileAudioPlayerProps) {
  const faceID = useId();
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [expanded, setExpanded] = useState(defaultExpanded || !expandable);
  const [playing, setPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(Number.NaN);
  const nonce = useBrowserFaceNonce(faceID);
  const nonceRef = useRef(nonce);
  useEffect(() => {
    if (nonce !== nonceRef.current) {
      nonceRef.current = nonce;
      try {
        audioRef.current?.pause();
      } catch {
        // 暂停失败保留状态回调链
      }
    }
  }, [nonce]);
  // 互斥默认端口 + transport 观测（挂载注册/卸载撤册，幂等）
  useEffect(() => {
    ensureDefaultPlaybackPorts();
    return acquireTransportWatcher();
  }, []);

  const url = audioPlayerSourceURL({ artifactID, src });
  const playable = url !== "" && !disabled;
  const durationKnown = Number.isFinite(duration) && duration > 0;
  const displayTitle = title.trim() !== "" ? title.trim() : "音频";

  // 区间模式：from/to 均为合法有限数且 to>from 才启用；非法组合显形报错（不静默吞）
  const range = from !== undefined && to !== undefined ? normalizeSegmentRange(from, to) : null;
  const rangeActive = range !== null && !("error" in range);
  const rangeMin = rangeActive ? (range as { from: number }).from : 0;
  const rangeMax = rangeActive ? (range as { from: number; to: number }).to : 0;

  const togglePlay = () => {
    const audio = audioRef.current;
    if (!audio || !playable) return;
    if (audio.paused) {
      if (rangeActive) {
        audio.currentTime = clampRangeStart(rangeMin, rangeMax);
      }
      void audio.play().catch(() => setPlaying(false));
    } else {
      audio.pause();
    }
  };

  const seek = (value: number) => {
    const audio = audioRef.current;
    if (!audio || !durationKnown) return;
    let next = Math.min(Math.max(0, value), duration);
    if (rangeActive) {
      next = Math.min(Math.max(rangeMin, next), rangeMax);
    }
    audio.currentTime = next;
    setCurrentTime(next);
  };

  return (
    <div
      className={["widget-audio", playing ? "playing" : "", playable ? "" : "unavailable"].filter(Boolean).join(" ")}
      data-file-audio-player={displayTitle}
      data-file-audio-face-id={faceID}
      data-file-audio-range={rangeActive ? `${rangeMin}-${rangeMax}` : undefined}
      data-file-audio-range-invalid={range !== null && "error" in range ? (range as { error: string }).error : undefined}
      data-file-audio-expanded={expanded ? "true" : "false"}
      data-file-audio-playing={playing ? "true" : "false"}
      data-file-audio-unavailable={playable ? undefined : "true"}
    >
      <div className="widget-audio-head">
        <span className="widget-audio-icon" aria-hidden="true">
          <svg viewBox="0 0 12 12" className="ic-play" data-audio-file-icon="true">
            <path d="M2.5 1.5 10.5 6 2.5 10.5Z" fill="currentColor" />
          </svg>
        </span>
        <span className="widget-audio-title" data-file-audio-title={displayTitle}>{displayTitle}</span>
        {rangeActive && (
          <span className="widget-audio-hint" data-file-audio-range-badge="true">
            区间 {formatTime(rangeMin)}–{formatTime(rangeMax)}
          </span>
        )}
        <span
          className="widget-audio-time"
          data-file-audio-duration={durationKnown ? String(Math.round(duration)) : "unknown"}
          data-file-audio-duration-hint={typeof durationHint === "number" && Number.isFinite(durationHint) && durationHint > 0 ? String(durationHint) : undefined}
        >
          {formatTime(durationKnown ? duration : Number.NaN)}
        </span>
        {expandable && (
          <button
            type="button"
            className="widget-audio-expand"
            data-file-audio-expand-toggle="true"
            aria-expanded={expanded}
            aria-label={`${expanded ? "收起" : "展开"} ${displayTitle} 控制面`}
            onClick={() => setExpanded((current) => !current)}
          >
            {expanded ? "收起" : "展开"}
          </button>
        )}
      </div>
      {range !== null && "error" in range && (
        <span className="widget-audio-hint" data-file-audio-range-error="true">{range.error}</span>
      )}
      {expanded && (
        <div className="widget-audio-body" data-file-audio-body="true">
          <button
            type="button"
            className="widget-audio-play"
            data-file-audio-play-toggle={playing ? "pause" : "play"}
            aria-label={`${playing ? "暂停" : "播放"} ${displayTitle}${rangeActive ? ` 区间 ${formatTime(rangeMin)}–${formatTime(rangeMax)}` : ""}`}
            disabled={!playable}
            onClick={togglePlay}
          >
            <svg viewBox="0 0 12 12" className={playing ? "ic-pause" : "ic-play"} aria-hidden="true">
              {playing ? (
                <path d="M2.5 1.5h2.6v9H2.5zM6.9 1.5h2.6v9H6.9z" fill="currentColor" />
              ) : (
                <path d="M2.5 1.5 10.5 6 2.5 10.5Z" fill="currentColor" />
              )}
            </svg>
          </button>
          <input
            type="range"
            className="widget-audio-progress"
            data-file-audio-progress="true"
            min={rangeActive ? rangeMin : 0}
            max={rangeActive && rangeMax > rangeMin ? rangeMax : durationKnown ? duration : 0}
            step={0.1}
            value={Math.min(currentTime, rangeActive ? rangeMax : durationKnown ? duration : 0)}
            aria-label={`${displayTitle} 播放进度`}
            disabled={!playable || (!durationKnown && !rangeActive)}
            onChange={(event) => seek(Number(event.currentTarget.value))}
          />
          <span className="widget-audio-time" data-file-audio-time={formatTime(currentTime)}>
            {formatTime(currentTime)} / {formatTime(duration)}
          </span>
          {!playable && (
            <span className="widget-audio-hint" data-file-audio-unavailable="true">{disabled ? "播放已停用" : "音频源未就绪"}</span>
          )}
        </div>
      )}
      {playable && (
        <audio
          ref={audioRef}
          className="media-player widget-audio-element"
          src={url}
          preload="metadata"
          data-file-audio-element="true"
          data-playback-face-id={faceID}
          onPlay={() => {
            setPlaying(true);
            // C1 方向 1：browser 面切入 → transport.stop + audition.stop（互斥层）
            notifyBrowserPlaybackStart(faceID);
          }}
          onPause={() => setPlaying(false)}
          onEnded={() => setPlaying(false)}
          onTimeUpdate={(event) => {
            const value = event.currentTarget.currentTime;
            setCurrentTime(value);
            if (rangeActive && shouldPauseAtRangeEnd(value, rangeMax)) {
              event.currentTarget.pause();
            }
          }}
          onLoadedMetadata={(event) => {
            // B1：时长从 onLoadedMetadata 实测；transport 回执无时长字段（recon B1）
            const value = event.currentTarget.duration;
            if (Number.isFinite(value) && value > 0) {
              setDuration(value);
            }
          }}
        />
      )}
      {rangeActive && <span className="sr-only" data-file-audio-range-note={`${formatTime(rangeMin)}-${formatTime(rangeMax)}`} />}
    </div>
  );
}
