import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { SegmentAuditionControl } from "./SegmentAuditionControl";
import { projectSegmentAuditionArmed, startProjectSegmentAudition, stopProjectSegmentAudition } from "./projectSegmentAudition";
import { resetPlaybackMutexForTests } from "./playbackMutex";

// W06-PLAYER-AB-1（456）：工程面选段试听控制 SSR 渲染断言。
// armed 为模块单例（诚实反映内核 transport 循环区单例），测试后强制复位。

function noopPorts() {
  return {
    setLoop: async () => undefined,
    play: async () => undefined,
    stop: async () => undefined,
    clearLoop: async () => undefined
  };
}

beforeEach(() => resetPlaybackMutexForTests());
afterEach(async () => {
  await stopProjectSegmentAudition(noopPorts());
  resetPlaybackMutexForTests();
});

describe("ProjectSegmentAudition 渲染（C2 v1 工程面）", () => {
  it("idle：试听选段按钮 + 区间披露；不冒充播放态", () => {
    const markup = renderToStaticMarkup(<SegmentAuditionControl from={2} to={6} />);
    expect(markup).toContain('data-segment-state="idle"');
    expect(markup).toContain('data-segment-start="true"');
    expect(markup).toContain("区间 00:02–00:06");
    expect(markup).not.toContain("选段循环已下发");
  });

  it("armed：停止选段按钮 + B2 诚实措辞（已下发≠在响）", async () => {
    await startProjectSegmentAudition(1, 4, noopPorts());
    const markup = renderToStaticMarkup(<SegmentAuditionControl from={1} to={4} />);
    expect(markup).toContain('data-segment-state="armed"');
    expect(markup).toContain('data-segment-stop="true"');
    expect(markup).toContain("选段循环已下发 · 播放态以 transport 面为准");
  });

  it("armed 状态被 stop 后复位（模块单例与组件显示一致）", async () => {
    await startProjectSegmentAudition(1, 4, noopPorts());
    await stopProjectSegmentAudition(noopPorts());
    expect(projectSegmentAuditionArmed()).toBeNull();
    const markup = renderToStaticMarkup(<SegmentAuditionControl from={1} to={4} />);
    expect(markup).toContain('data-segment-state="idle"');
  });
});
