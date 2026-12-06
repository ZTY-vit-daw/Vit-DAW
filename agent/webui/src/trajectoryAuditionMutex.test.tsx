import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { TrajectoryAuditionPanel } from "./trajectory/TrajectoryAuditionPanel";
import { emptyAuditionState, reduceAuditionEvents, type AuditionSession } from "./audition";
import { emptyTrajectoryState } from "./trajectory";
import type { AgentEvent } from "./types";

// W06-PLAYER-AB-1（456）回归锚点：面板增量（互斥端口注册 + playing 过渡上报）
// 不改变既有渲染契约（C4：旧调用不动）。SSR 不跑 effects——互斥逻辑断言在
// audioPlayer/playbackMutex.test.ts 与 audition.ts 纯 helper 单测；
// 此处锚定「增量后面板渲染契约不破」。

function playingEvent(seq: number): AgentEvent {
  return {
    seq,
    type: "audition.selected",
    item_id: "audition-1",
    conversation_id: "conversation-1",
    payload: {
      schema_version: "vit.kernel_audition.v1",
      session: {
        session_id: "audition-1",
        conversation_id: "conversation-1",
        status: "playing",
        active_candidate_id: "candidate-a",
        candidates: [
          { id: "candidate-a", label: "A", status: "ready", preview_ref: "audio-buffer://s/candidate-a:1ch@48000Hz" },
          { id: "candidate-b", label: "B", status: "ready", preview_ref: "audio-buffer://s/candidate-b:1ch@48000Hz" }
        ]
      }
    }
  };
}

function stateFromEvents(events: AgentEvent[]) {
  return reduceAuditionEvents(emptyAuditionState(), events);
}

function sessionsOf(state: ReturnType<typeof stateFromEvents>): AuditionSession[] {
  return Object.values(state.sessions);
}

describe("TrajectoryAuditionPanel 增量后渲染回归（C4 面不动）", () => {
  it("空轨迹+空会话仍返回 null（既有契约）", () => {
    const markup = renderToStaticMarkup(
      <TrajectoryAuditionPanel
        trajectory={emptyTrajectoryState()}
        audition={emptyAuditionState()}
        busySessionID=""
        onSelect={async () => {}}
        onStop={async () => {}}
      />
    );
    expect(markup).toBe("");
  });

  it("playing 会话渲染判定卡与试听中标签（增量 hooks 不破渲染）", () => {
    const state = stateFromEvents([playingEvent(1)]);
    const markup = renderToStaticMarkup(
      <TrajectoryAuditionPanel
        trajectory={emptyTrajectoryState()}
        audition={state}
        busySessionID=""
        onSelect={async () => {}}
        onStop={async () => {}}
      />
    );
    expect(markup).toContain('data-audition-session="audition-1"');
    expect(markup).toContain("试听中 · 候选 A");
    expect(sessionsOf(state)[0]?.status).toBe("playing");
  });
});
