// W07-BEATPAD-1 + 525 BEATPAD-KERNEL-METRONOME-1：set_tempo / set_click /
// get_project_state 调用形状单测（注入缝 fake invoke，不真发）。
// 断言 /agent/invoke payload 形状（tool/args/confirmed/source）+ 回执回读核对
// 分支（一致/不一致/缺回显/出错）；全程零网络——invokeAgent 不在测试路径上。

import { describe, expect, it } from "vitest";
import type { AgentInvokeResponse, JsonRecord } from "../types";
import {
  applyTempo,
  fetchMusicContext,
  setClick,
  type BeatPadInvokeFn,
  type BeatPadResultEvent
} from "./beatPadApi";

/** fake invoke：记录 payload，按脚本回放响应；绝不触网。 */
function fakeInvoke(responses: AgentInvokeResponse[]) {
  const calls: Array<{ tool?: string; args?: JsonRecord; confirmed?: boolean; source?: string }> = [];
  const invoke: BeatPadInvokeFn = async (payload) => {
    calls.push({ ...payload });
    const next = responses.shift();
    if (!next) {
      throw new Error("fake invoke：脚本耗尽（测试断言失效）");
    }
    return next;
  };
  return { invoke, calls };
}

function okTempo(bpm: number): AgentInvokeResponse {
  return { status: "ok", tool: "set_tempo", result: { status: "ok", message: "Tempo updated", bpm } };
}

describe("applyTempo：调用形状（不真发）", () => {
  it("payload 形状：tool=set_tempo / args={bpm} / confirmed=true / source=ask_vit_webui_beatpad", async () => {
    const { invoke, calls } = fakeInvoke([okTempo(120)]);
    const result = await applyTempo(invoke, 120);
    expect(result).toEqual({ ok: true, bpm: 120 });
    expect(calls.length).toBe(1);
    expect(calls[0].tool).toBe("set_tempo");
    expect(calls[0].args).toEqual({ bpm: 120 });
    expect(calls[0].confirmed).toBe(true);
    expect(calls[0].source).toBe("ask_vit_webui_beatpad");
  });

  it("自定义 source 透传（消费端可换源标识）", async () => {
    const { invoke, calls } = fakeInvoke([okTempo(90)]);
    await applyTempo(invoke, 90, { source: "ask_vit_webui_journey" });
    expect(calls[0].source).toBe("ask_vit_webui_journey");
  });

  it("bpm 非法（<=0/NaN）fail-fast：不发起 invoke", async () => {
    const { invoke, calls } = fakeInvoke([]);
    const zero = await applyTempo(invoke, 0);
    expect(zero.ok).toBe(false);
    if (!zero.ok) {
      expect(zero.error).toContain("bpm");
    }
    const nan = await applyTempo(invoke, Number.NaN);
    expect(nan.ok).toBe(false);
    expect(calls.length).toBe(0);
  });
});

describe("applyTempo：回执回读核对（fail-honest）", () => {
  it("回执 bpm 与所发一致 → ok（内核回执 {status,message,bpm} 形状）", async () => {
    const { invoke } = fakeInvoke([okTempo(120.5)]);
    const result = await applyTempo(invoke, 120.5);
    expect(result).toEqual({ ok: true, bpm: 120.5 });
  });

  it("回执 bpm 与所发不一致 → fail-honest（不面显成功）", async () => {
    const { invoke } = fakeInvoke([okTempo(119)]);
    const result = await applyTempo(invoke, 120);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("回读不一致");
    }
  });

  it("回执缺 bpm 回显 → fail-honest（回读不可用不假报）", async () => {
    const { invoke } = fakeInvoke([{ status: "ok", result: { status: "ok", message: "Tempo updated" } }]);
    const result = await applyTempo(invoke, 120);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("未回显 bpm");
    }
  });

  it("invoke 状态异常（error）→ fail-honest 透传 error", async () => {
    const { invoke } = fakeInvoke([{ status: "error", error: "No active edit loaded" }]);
    const result = await applyTempo(invoke, 120);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("No active edit");
    }
  });

  it("invoke 抛异常（网络/栈层）→ fail-honest 捕获不冒泡", async () => {
    const invoke: BeatPadInvokeFn = async () => {
      throw new Error("connection refused");
    };
    const result = await applyTempo(invoke, 120);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("connection refused");
    }
  });
});

describe("applyTempo：结果事件回调（消费端接口）", () => {
  it("成功 → tempo_applied 事件（bpm=回读值）", async () => {
    const events: BeatPadResultEvent[] = [];
    const { invoke } = fakeInvoke([okTempo(132)]);
    await applyTempo(invoke, 132, { onResult: (event) => events.push(event) });
    expect(events).toEqual([{ kind: "tempo_applied", bpm: 132 }]);
  });

  it("失败 → tempo_apply_failed 事件（含 error 文案）", async () => {
    const events: BeatPadResultEvent[] = [];
    const { invoke } = fakeInvoke([okTempo(119)]);
    await applyTempo(invoke, 120, { onResult: (event) => events.push(event) });
    expect(events.length).toBe(1);
    expect(events[0].kind).toBe("tempo_apply_failed");
    if (events[0].kind === "tempo_apply_failed") {
      expect(events[0].bpm).toBe(120);
      expect(events[0].error).toContain("回读不一致");
    }
  });

  it("无监听（消费端留空）→ 不抛不阻（默认路径）", async () => {
    const { invoke } = fakeInvoke([okTempo(120)]);
    const result = await applyTempo(invoke, 120);
    expect(result.ok).toBe(true);
  });
});

/* ------------------------- 525：set_click（契约 2） ------------------------- */

function okClick(enabled: boolean): AgentInvokeResponse {
  return {
    status: "ok",
    tool: "set_click",
    result: {
      status: "ok",
      message: enabled ? "Click track enabled" : "Click track disabled",
      is_playing: false,
      click_track_enabled: enabled
    }
  };
}

describe("setClick：调用形状（不真发）", () => {
  it("payload 形状：tool=set_click / args={enabled} / confirmed=true / source=ask_vit_webui_beatpad", async () => {
    const { invoke, calls } = fakeInvoke([okClick(true)]);
    const result = await setClick(invoke, true);
    expect(result).toEqual({ ok: true, enabled: true });
    expect(calls.length).toBe(1);
    expect(calls[0].tool).toBe("set_click");
    expect(calls[0].args).toEqual({ enabled: true });
    expect(calls[0].confirmed).toBe(true);
    expect(calls[0].source).toBe("ask_vit_webui_beatpad");
  });

  it("enabled 非 boolean fail-fast：不发起 invoke（内核 handleSetClick fail-closed 同语义面）", async () => {
    const { invoke, calls } = fakeInvoke([]);
    const bad = await setClick(invoke, "yes" as unknown as boolean);
    expect(bad.ok).toBe(false);
    expect(calls.length).toBe(0);
  });
});

describe("setClick：回执回读核对（fail-honest）", () => {
  it("回执 click_track_enabled 与所发一致 → ok（buildTransportReply 形状面）", async () => {
    const { invoke } = fakeInvoke([okClick(false)]);
    const result = await setClick(invoke, false);
    expect(result).toEqual({ ok: true, enabled: false });
  });

  it("回执回显与所发不一致 → fail-honest（不面显成功）", async () => {
    const { invoke } = fakeInvoke([okClick(true)]);
    const result = await setClick(invoke, false);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("回读不一致");
    }
  });

  it("回执缺 click_track_enabled 回显 → fail-honest（回读不可用不假报）", async () => {
    const { invoke } = fakeInvoke([
      { status: "ok", result: { status: "ok", message: "Click track enabled" } }
    ]);
    const result = await setClick(invoke, true);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("未回显 click_track_enabled");
    }
  });

  it("invoke 状态异常（error）→ fail-honest 透传 error", async () => {
    const { invoke } = fakeInvoke([{ status: "error", error: "No active edit loaded" }]);
    const result = await setClick(invoke, true);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("No active edit");
    }
  });

  it("invoke 抛异常（网络/栈层）→ fail-honest 捕获不冒泡", async () => {
    const invoke: BeatPadInvokeFn = async () => {
      throw new Error("connection refused");
    };
    const result = await setClick(invoke, true);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("connection refused");
    }
  });
});

describe("setClick：结果事件回调（消费端接口）", () => {
  it("成功 → click_applied 事件（enabled=回读值）", async () => {
    const events: BeatPadResultEvent[] = [];
    const { invoke } = fakeInvoke([okClick(true)]);
    await setClick(invoke, true, { onResult: (event) => events.push(event) });
    expect(events).toEqual([{ kind: "click_applied", enabled: true }]);
  });

  it("失败 → click_apply_failed 事件（含 error 文案）", async () => {
    const events: BeatPadResultEvent[] = [];
    const { invoke } = fakeInvoke([okClick(true)]);
    await setClick(invoke, false, { onResult: (event) => events.push(event) });
    expect(events.length).toBe(1);
    expect(events[0].kind).toBe("click_apply_failed");
    if (events[0].kind === "click_apply_failed") {
      expect(events[0].enabled).toBe(false);
      expect(events[0].error).toContain("回读不一致");
    }
  });
});

/* ------------------ 525：get_project_state 只读刷新（A5 一致性缝） ------------------ */

describe("fetchMusicContext：调用形状（不真发）", () => {
  it("payload 形状：tool=get_project_state / args={} / confirmed=true / source=ask_vit_webui_beatpad", async () => {
    const { invoke, calls } = fakeInvoke([
      { status: "ok", result: { status: "ok", music_context: { click_track_enabled: false } } }
    ]);
    const result = await fetchMusicContext(invoke);
    expect(result.ok).toBe(true);
    expect(calls.length).toBe(1);
    expect(calls[0].tool).toBe("get_project_state");
    expect(calls[0].args).toEqual({});
    expect(calls[0].confirmed).toBe(true);
    expect(calls[0].source).toBe("ask_vit_webui_beatpad");
  });

  it("回执 music_context 四键齐全 → 全保真（528/529 合入面）", async () => {
    const { invoke } = fakeInvoke([
      {
        status: "ok",
        result: {
          status: "ok",
          music_context: {
            tempo_bpm: 96,
            time_signatures: [
              { start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true },
              { start_bar: 5, numerator: 3, denominator: 4, on_bar_line: true }
            ],
            click_track_enabled: true
          }
        }
      }
    ]);
    const result = await fetchMusicContext(invoke);
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.context.clickEnabled).toBe(true);
      expect(result.context.tempoBpm).toBe(96);
      expect(result.context.timeSignatures).toHaveLength(2);
    }
  });

  it("music_context 块缺席 → ok 面但键 null（fail-honest 不编造）", async () => {
    const { invoke } = fakeInvoke([{ status: "ok", result: { status: "ok" } }]);
    const result = await fetchMusicContext(invoke);
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.context.clickEnabled).toBeNull();
      expect(result.context.timeSignatures).toBeNull();
    }
  });

  it("invoke 状态异常 → ok:false 透传 error（刷新失败=如实不可用）", async () => {
    const { invoke } = fakeInvoke([{ status: "error", error: "kernel offline" }]);
    const result = await fetchMusicContext(invoke);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("kernel offline");
    }
  });

  it("invoke 抛异常（网络/栈层）→ ok:false 捕获不冒泡", async () => {
    const invoke: BeatPadInvokeFn = async () => {
      throw new Error("connection refused");
    };
    const result = await fetchMusicContext(invoke);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toContain("connection refused");
    }
  });
});
