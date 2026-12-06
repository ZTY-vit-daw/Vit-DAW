import { invokeAgent } from "../lib/api";
import { convergeProjectSegmentLoopIfArmed } from "./projectSegmentAudition";
import { configurePlaybackMutex, type PlaybackMutexPorts } from "./playbackMutex";

// W06-PLAYER-AB-1：互斥端口默认实现（消费组件挂载时按需补齐，幂等）。
//
// - stopTransport 默认端口：/agent/invoke `transport.stop` 直发（catalog.go
//   RiskDirect mutates=false，直发免确认；transport 命令不触发自由态 invoke
//   守卫——free_state_invoke_guard 只拦 MutatesProject/RefreshAfter）。
//   B3 附加：transport.stop 后若选段循环仍在挂（armed），强制 transport_clear_loop
//   收敛循环态——切面停 transport 不能把 looping 标志遗留在内核。
// - pauseBrowserElements 默认端口：DOM 兜底暂停所有 <audio>（排除带
//   data-playback-face-id=exceptFaceID 标签的自身实例）。jsdom/SSR 环境无
//   document 时为空操作。
// - stopAudition / activeAuditionSessionID 不在此设默认：audition 会话域属主
//   是 TrajectoryAuditionPanel（conversation 绑定在其 onStop 闭包里），由它
//   注册（C4：旧 audition 调用不动，只新增注册缝）。

function defaultPauseBrowserElements(exceptFaceID?: string): void {
  if (typeof document === "undefined") return;
  const elements = document.querySelectorAll("audio");
  elements.forEach((element) => {
    try {
      const faceID = (element as HTMLAudioElement).dataset?.playbackFaceId ?? "";
      if (exceptFaceID && faceID !== "" && faceID === exceptFaceID) return;
      element.pause();
    } catch {
      // 单个元素暂停失败不阻断其余
    }
  });
}

async function defaultStopTransport(): Promise<void> {
  const response = await invokeAgent({
    tool: "transport.stop",
    args: {},
    source: "ask_vit_webui_audio_player",
    confirmed: true
  });
  if (response.status === "error") {
    throw new Error(typeof response.error === "string" && response.error.trim() !== "" ? response.error : "transport.stop failed");
  }
  // B3：transport 停止后收敛可能残留的选段循环态（未挂起时空操作）。
  await convergeProjectSegmentLoopIfArmed();
}

/** 幂等补齐默认端口（只填未设置的字段；audition 域端口归属主注册）。 */
export function ensureDefaultPlaybackPorts(): void {
  const defaults: PlaybackMutexPorts = {
    stopTransport: defaultStopTransport,
    pauseBrowserElements: defaultPauseBrowserElements,
    convergeLoop: () => {
      void convergeProjectSegmentLoopIfArmed();
    }
  };
  configurePlaybackMutex(defaults);
}
