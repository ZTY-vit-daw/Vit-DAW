// LESSON-PANEL-SYNC-1：外部相位对齐判据 / 退避参数的纯函数单测（零网络、零 React）。
import { describe, expect, it } from "vitest";
import { initialLessonState, type LessonState } from "./lessonReducer";
import { backoffTicksForFailure, externalAdvance, MAX_BACKOFF_TICKS, POLL_INTERVAL_MS } from "./lessonSync";
import type { SessionState, StepPhase, StepStateName, StepView } from "./types";

function localState(stepID: string, phase: StepPhase, mode: "work" | "review" | "redo"): LessonState {
  const base = initialLessonState();
  const view: StepView = {
    step_id: stepID,
    kind: "knowledge",
    state: "active",
    phase,
    attempt: 0,
    click_enabled: true
  };
  return {
    ...base,
    phase: "ready",
    session: {
      lesson_id: "music-creation-unit2",
      project_uuid: "uuid-1",
      current_step_id: stepID,
      completed: false,
      steps: [view]
    },
    step: { view, payload: null, teach: null, mode, presetApplied: false }
  };
}

function serverState(rows: Array<{ step_id: string; state?: StepStateName; phase?: StepPhase }>): SessionState {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: "music-creation-unit2",
    project_uuid: "uuid-1",
    conversation_id: "",
    steps: rows.map((row) => ({ kind: "knowledge" as const, attempt: 0, ...row, state: row.state ?? "active" })),
    records: [],
    events: []
  };
}

describe("lessonSync.externalAdvance（轮询对齐判据）", () => {
  it("active 步变化（agent 推进到下一步）→ 目标=服务端 active 步", () => {
    expect(externalAdvance(localState("s1", "teach", "work"), serverState([{ step_id: "s1", state: "done" }, { step_id: "s2", phase: "main" }]))).toEqual({
      stepID: "s2",
      phase: "main"
    });
  });

  it("同一步相位变化（teach→main）→ 目标=同一步新相位", () => {
    expect(externalAdvance(localState("s1", "teach", "work"), serverState([{ step_id: "s1", phase: "main" }]))).toEqual({
      stepID: "s1",
      phase: "main"
    });
  });

  it("一致（步与相位相同）→ null（不重进，不抖动）", () => {
    expect(externalAdvance(localState("s1", "main", "work"), serverState([{ step_id: "s1", phase: "main" }]))).toBeNull();
  });

  it("review 只读模式：用户翻旧步时不拽回当前步", () => {
    expect(externalAdvance(localState("s0_opening", "teach", "review"), serverState([{ step_id: "s3", phase: "main" }]))).toBeNull();
  });

  it("服务端无 active 步（未开始/已完成）或 state 缺席 → null", () => {
    expect(externalAdvance(localState("s1", "teach", "work"), serverState([{ step_id: "s1", state: "done" }, { step_id: "s2", state: "pending" }]))).toBeNull();
    expect(externalAdvance(localState("s1", "teach", "work"), null)).toBeNull();
    expect(externalAdvance(localState("s1", "teach", "work"), undefined)).toBeNull();
  });
});

describe("lessonSync 轮询参数与失败退避", () => {
  it("间隔 3s；连续失败按 1/2/4/8 tick 退避并封顶", () => {
    expect(POLL_INTERVAL_MS).toBe(3000);
    expect(backoffTicksForFailure(0)).toBe(0);
    expect(backoffTicksForFailure(1)).toBe(1);
    expect(backoffTicksForFailure(2)).toBe(2);
    expect(backoffTicksForFailure(3)).toBe(4);
    expect(backoffTicksForFailure(4)).toBe(MAX_BACKOFF_TICKS);
    expect(backoffTicksForFailure(9)).toBe(MAX_BACKOFF_TICKS);
    expect(MAX_BACKOFF_TICKS).toBe(8);
  });
});
