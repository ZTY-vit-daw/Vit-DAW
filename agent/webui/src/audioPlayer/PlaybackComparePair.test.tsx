import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { PlaybackComparePair, composeCompareEventHandlers } from "./PlaybackComparePair";
import { compareAuditionEvent, comparePreferenceEvent, compareReasonEvent, normalizeCompareContext } from "../widgets/ComparePair";

// W06-PLAYER-AB-1（456）：ComparePair 消费层包装渲染断言。
// 红线（379 壳）随组件保持：偏好零路由（C3 零 POST）、比较上下文白名单、
// per-side 位置规则。互斥切入逻辑由 composeCompareEventHandlers 纯函数 +
// playbackMutex.test.ts 覆盖。

const context = normalizeCompareContext({ context_id: "cmp-1", surface_id: "mix-review" });

describe("PlaybackComparePair 渲染（widgets/ComparePair 只读复用）", () => {
  it("双侧播放器 + 比较上下文 + per-side 规则在场（红线③不共轴披露）", () => {
    const markup = renderToStaticMarkup(
      <PlaybackComparePair
        a={{ label: "改动前", artifactID: "art-a" }}
        b={{ label: "改动后", artifactID: "art-b" }}
        context={context}
      />
    );
    expect(markup).toContain('data-compare-context="cmp-1"');
    expect(markup).toContain('data-compare-position-rule="per-side"');
    expect(markup).toContain('data-compare-side="a"');
    expect(markup).toContain('data-compare-side="b"');
    expect(markup).toContain('src="/agent/artifact/file?id=art-a"');
    expect(markup).toContain('src="/agent/artifact/file?id=art-b"');
    // 零路由红线：不出现任何判定/裁决接口痕迹
    expect(markup).not.toContain("audition/judgment");
  });

  it("偏好四态控件在场（偏好只记录，不路由裁决）", () => {
    const markup = renderToStaticMarkup(
      <PlaybackComparePair a={{ label: "A" }} b={{ label: "B" }} context={context} />
    );
    expect(markup).toContain('data-compare-preference="a"');
    expect(markup).toContain('data-compare-preference="neither"');
    expect(markup).toContain('data-compare-preference="unsure"');
  });
});

describe("composeCompareEventHandlers（互斥切入组合，纯函数）", () => {
  it("audition 事件：触发互斥切入（side+contextID）并透传原事件", () => {
    const onAuditionStart = vi.fn();
    const forwarded: unknown[] = [];
    const handler = composeCompareEventHandlers((event) => forwarded.push(event), onAuditionStart);
    const event = compareAuditionEvent(context, "b");
    handler(event);
    expect(onAuditionStart).toHaveBeenCalledTimes(1);
    expect(onAuditionStart).toHaveBeenCalledWith("b", "cmp-1");
    expect(forwarded).toEqual([event]);
  });

  it("preference/reason 事件：只透传（零路由红线——不触发任何切入/命令）", () => {
    const onAuditionStart = vi.fn();
    const forwarded: unknown[] = [];
    const handler = composeCompareEventHandlers((event) => forwarded.push(event), onAuditionStart);
    handler(comparePreferenceEvent(context, "a", "更像完成品"));
    handler(compareReasonEvent(context, "", "高频更亮"));
    expect(onAuditionStart).not.toHaveBeenCalled();
    expect(forwarded).toHaveLength(2);
  });

  it("切入回调异常被吞，事件透传不中断", () => {
    const forwarded: unknown[] = [];
    const handler = composeCompareEventHandlers(
      (event) => forwarded.push(event),
      () => {
        throw new Error("mutex port missing");
      }
    );
    expect(() => handler(compareAuditionEvent(context, "a"))).not.toThrow();
    expect(forwarded).toHaveLength(1);
  });
});
