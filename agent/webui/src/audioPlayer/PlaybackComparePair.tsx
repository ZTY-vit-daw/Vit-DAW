import { useEffect, type ComponentProps } from "react";
import { ComparePair, type CompareEvent, type CompareSide } from "../widgets/ComparePair";
import {
  acquireTransportWatcher,
  notifyBrowserPlaybackStart
} from "./playbackMutex";
import { ensureDefaultPlaybackPorts } from "./defaultPorts";

// W06-PLAYER-AB-1（池序 456）：ComparePair 消费层包装——widgets/ComparePair
// 只读复用（红线随壳保持），增量只在互斥接线：
//
//  1. 切侧/起播（kind="audition" 事件）→ notifyBrowserPlaybackStart(faceID,
//     skipDomCatchAll=true)：跨面停 transport+audition（C1 方向 1）；跳过 DOM
//     兜底——pair 内部 <audio> 无标签缝，无法排除刚起声实例，pair 内 A/B 互斥
//     由 ComparePair 自有 pauseNonce 语义处理（recon §3.2）。
//  2. transport/audition 面启动 → 全局互斥经 DOM 兜底暂停 pair 内发声元素
//     （C1 方向 2/3 接收侧；已挂 transport watcher 观测）。
//  3. 红线不动（壳 379 三红线）：不伪造旧实验身份、偏好只经 onCompareEvent
//     回流零路由（C3：v1 不做留痕端点——本包装不新增任何 POST，比较偏好
//     零工程 mutation）、异长版本不共轴。
//
// 已知覆盖边界（v1，回执声明）：两个 ComparePair 同时挂载时内部元素相互之间
// 不互斥（无注册缝）；本包装与 FileAudioPlayer（带标签实例）之间互斥完整。

type ComparePairProps = ComponentProps<typeof ComparePair>;

type PlaybackComparePairProps = Omit<ComparePairProps, "onCompareEvent"> & {
  onCompareEvent?: (event: CompareEvent) => void;
};

/**
 * 事件组合（纯函数，单测锚点）：audition 事件除透传外触发互斥切入；
 * preference/reason 事件只透传（零路由红线——不触发任何命令出账）。
 */
export function composeCompareEventHandlers(
  onCompareEvent: ((event: CompareEvent) => void) | undefined,
  onAuditionStart: (side: CompareSide, contextID: string) => void
): (event: CompareEvent) => void {
  return (event) => {
    if (event.kind === "audition") {
      try {
        onAuditionStart(event.side, event.contextID);
      } catch {
        // 互斥切入失败不阻断事件回流
      }
    }
    onCompareEvent?.(event);
  };
}

export function PlaybackComparePair({ onCompareEvent, ...pairProps }: PlaybackComparePairProps) {
  useEffect(() => {
    ensureDefaultPlaybackPorts();
    return acquireTransportWatcher();
  }, []);
  return (
    <ComparePair
      {...pairProps}
      onCompareEvent={composeCompareEventHandlers(onCompareEvent, (side, contextID) => {
        notifyBrowserPlaybackStart(`compare:${contextID}:${side}`, { skipDomCatchAll: true });
      })}
    />
  );
}
