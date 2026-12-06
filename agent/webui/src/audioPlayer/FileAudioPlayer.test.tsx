import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { FileAudioPlayer, clampRangeStart, shouldPauseAtRangeEnd } from "./FileAudioPlayer";

// W06-PLAYER-AB-1（456）：文件面播放器 SSR 渲染断言。
// 交互（互斥切入 nonce/端口）逻辑由 playbackMutex.test.ts 覆盖；此处锚定
// 渲染契约：artifact URL 直连、区间播放披露（C2 v1 文件面）、B1 时长诚实披露。

describe("FileAudioPlayer 渲染（文件面 artifact URL 直连）", () => {
  it("artifactID → 既有 preview URL 通道；audio 元素带互斥 face-id 标签", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="示范旋律.wav" artifactID="art-demo-1" />);
    expect(markup).toContain('data-file-audio-player="示范旋律.wav"');
    expect(markup).toContain('src="/agent/artifact/file?id=art-demo-1"');
    expect(markup).toContain("data-file-audio-element");
    expect(markup).toContain("data-playback-face-id=");
    expect(markup).toContain("media-player");
  });

  it("显式 src 优先于 artifactID", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="x" src="data:audio/wav;base64,AAAA" artifactID="art-1" />);
    expect(markup).toContain('src="data:audio/wav;base64,AAAA"');
  });

  it("负向：无源 → 诚实降级（无 audio 元素、占位披露）", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="缺失.wav" />);
    expect(markup).toContain('data-file-audio-unavailable="true"');
    expect(markup).not.toContain("<audio");
    expect(markup).not.toContain("/agent/artifact/file");
  });

  it("disabled → 播放停用披露，不伪造可播", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="x" src="data:audio/wav;base64,AAAA" expandable={false} disabled />);
    expect(markup).toContain('data-file-audio-unavailable="true"');
    expect(markup).toContain("disabled");
    expect(markup).toContain("播放已停用");
  });

  it("B1：durationHint 只作声明坐标披露；实测时长缺测显示 --:--（不冒充）", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="b.wav" src="data:audio/wav;base64,AAAA" expandable={false} durationHint={42} />);
    expect(markup).toContain('data-file-audio-duration-hint="42"');
    expect(markup).toContain("--:--");
  });
});

describe("FileAudioPlayer 区间播放（C2 v1 文件面：浏览器 audio 元素区间）", () => {
  it("from/to 合法 → 区间披露：data-file-audio-range + 区间徽标 + 越界即停的 aria 语义", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="a.wav" src="data:audio/wav;base64,AAAA" from={1} to={3} />);
    expect(markup).toContain('data-file-audio-range="1-3"');
    expect(markup).toContain("区间 00:01–00:03");
    expect(markup).not.toContain("data-file-audio-range-invalid");
  });

  it("非法区间（终点≤起点）→ 显形报错，不进入区间模式（不静默吞）", () => {
    const markup = renderToStaticMarkup(<FileAudioPlayer title="a.wav" src="data:audio/wav;base64,AAAA" from={3} to={1} />);
    expect(markup).not.toContain('data-file-audio-range="');
    expect(markup).toContain('data-file-audio-range-invalid="选段终点必须大于起点"');
  });
});

describe("区间推进纯函数（play_from_to v1 推进语义）", () => {
  it("shouldPauseAtRangeEnd：越过终点即停", () => {
    expect(shouldPauseAtRangeEnd(2.9, 3)).toBe(false);
    expect(shouldPauseAtRangeEnd(3, 3)).toBe(true);
    expect(shouldPauseAtRangeEnd(3.2, 3)).toBe(true);
  });

  it("clampRangeStart：起播位置钳进 [0, to]", () => {
    expect(clampRangeStart(1, 3)).toBe(1);
    expect(clampRangeStart(-1, 3)).toBe(0);
    expect(clampRangeStart(0.5, 3)).toBe(0.5);
  });
});
