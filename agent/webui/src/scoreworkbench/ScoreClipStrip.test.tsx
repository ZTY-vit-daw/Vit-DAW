// @vitest-environment jsdom
// SCORE-CLIP-STRIP-1（399）：轨内 clip 时间小条断言。
// 几何（真实 start/end → 百分比 left/width 逐字可得）、点选（走容器 choose 守卫）、
// 重叠诚实标注、空轨/删除后失效/未知几何诚实显示。既有 ScoreTrackWorkbench.test.tsx
// 不动（卡片文件域栅栏），本文件只新增小条域断言。
import { act, createElement } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AgentUIState, JsonRecord } from "../types";
import { ScoreTrackWorkbench } from "./ScoreTrackWorkbench";
import { clipStripLane } from "./ScoreClipStrip";
import type { ApplyPatchOp, KernelBridgeResult, ScoreClipSnapshot, ScoreKernelBridgeFactory } from "./kernel";
import type { ScoreModel } from "./model";

const api = vi.hoisted(() => ({ fetchUIState: vi.fn(), invokeAgent: vi.fn() }));
vi.mock("../lib/api", () => ({ fetchUIState: api.fetchUIState, invokeAgent: api.invokeAgent }));
(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const model: ScoreModel = { timeSignature: { numerator: 2, denominator: 4 }, notes: [{ id: "n", pitch: 72, startBeats: 0, lengthBeats: .5 }] };
const snap = (value = model): ScoreClipSnapshot => ({ model: value, clipLengthBeats: 8, tempoBPM: 120, timeSignatureLabel: "2/4", clipStartSeconds: 0 });
function deferred<T>() { let resolve!: (value: T) => void; const promise = new Promise<T>((done) => { resolve = done; }); return { promise, resolve }; }
function fixture(path = "P:/first.vit"): AgentUIState {
  return { project: { project_path: path }, tracks: [
    { id: "a", name: "旋律甲", clips: [{ id: "a1", name: "主题甲", clip_type: "midi", start_seconds: 0, end_seconds: 8 }] },
    { id: "many", name: "多段轨", clips: [
      { id: "m1", name: "首段", clip_type: "midi", start_seconds: 0, end_seconds: 4 },
      { id: "m2", name: "尾段", clip_type: "midi", start_seconds: 4, end_seconds: 9 },
      { id: "m3", name: "叠段", clip_type: "midi", start_seconds: 2, end_seconds: 6 },
      { id: "m4", name: "幽灵段", clip_type: "midi", start_seconds: 10 },
      { id: "wave2", clip_type: "wave", start_seconds: 0, end_seconds: 2 }
    ] },
    { id: "empty", name: "空轨", clips: [] }
  ] };
}

let state: AgentUIState;
let root: Root;
let host: HTMLDivElement;
let writes: Array<{ clipID: string; patch: ApplyPatchOp }>;
let reloads: string[];
let load: (clipID: string) => Promise<KernelBridgeResult<ScoreClipSnapshot | null>>;
let apply: (clipID: string, patch: ApplyPatchOp) => Promise<KernelBridgeResult<ScoreClipSnapshot>>;
const factory: ScoreKernelBridgeFactory = ({ clipID = "", trackID }) => {
  expect(trackID).toBeTruthy();
  return { kind: "agent", reload: () => { reloads.push(clipID); return load(clipID); }, applyPatch: (patch) => { writes.push({ clipID, patch }); return apply(clipID, patch); } };
};
async function flush() { await act(async () => { await Promise.resolve(); }); }
async function mount() {
  host = document.createElement("div"); document.body.append(host); root = createRoot(host);
  await act(async () => root.render(createElement(ScoreTrackWorkbench, { kernelFactory: factory })));
}
function el<T extends HTMLElement = HTMLElement>(selector: string): T {
  const result = host.querySelector<T>(selector); if (!result) throw new Error(`Missing ${selector}`); return result;
}
async function click(selector: string) { await act(async () => el(selector).click()); }
async function dirty() {
  await act(async () => {
    const overlay = el("[data-score-overlay]");
    overlay.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true, clientX: 20, clientY: 20 }));
  });
  const rows = el("[data-score-svg]").getAttribute("data-score-tick-rows")!;
  const x = Number(rows.match(/m0:0@(\d+)/)![1]);
  await act(async () => el("[data-score-overlay]").dispatchEvent(new MouseEvent("pointerdown", { bubbles: true, clientX: x + 1, clientY: 20 })));
  // 569：点时值不再改已有音（不产生 dirty）——dirty 改由「空档落一音」设置。
  const allPairs = (el("[data-score-svg]").getAttribute("data-score-tick-rows") ?? "")
    .match(/m0:([^;]+)/)![1]
    .split(",")
    .map((pair) => pair.split("@").map(Number));
  const lastPair = allPairs[allPairs.length - 1];
  await act(async () =>
    el("[data-score-overlay]").dispatchEvent(new MouseEvent("pointerdown", { bubbles: true, clientX: lastPair[1] + 1, clientY: 20 }))
  );
  expect(el("[data-score-root]").getAttribute("data-score-dirty")).toBe("true");
}
async function refresh() { await click("[data-score-refresh]"); }

beforeEach(() => {
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({ measureText: () => ({ width: 0 }) } as unknown as CanvasRenderingContext2D);
  state = fixture(); writes = []; reloads = [];
  load = async () => ({ ok: true, value: snap() });
  apply = async (_clipID, patch) => ({ ok: true, value: snap({ ...model, notes: patch.notes.map((note, i) => ({ id: `saved-${i}`, pitch: note.pitch, startBeats: note.start, lengthBeats: note.length })) }) });
  api.fetchUIState.mockImplementation(async () => state);
  api.invokeAgent.mockImplementation(async (payload: { tool?: string; args?: { track_id?: string } }) =>
    payload.tool === "select_track" ? { status: "ok", result: { status: "ok", ui_action: "focus_track", track_id: payload.args?.track_id ?? "" } } : { status: "ok", result: {} });
});
afterEach(() => { if (root) act(() => root.unmount()); document.body.textContent = ""; vi.restoreAllMocks(); });

describe("399 clip strip lane parsing (pure)", () => {
  it("parses real start/end, falls back to start+length_seconds, and keeps kernel row order", () => {
    const lane = clipStripLane({ clips: [
      { clip_id: "c1", clip_type: "midi", name: "甲", start_seconds: 0, end_seconds: 2.2 },
      { clip_id: "c2", clip_type: "MIDI", name: "乙", start_seconds: "2.2", length_seconds: "3" },
      { clip_id: "c3", clip_type: "midi", start_seconds: 5, length_seconds: 2, end_seconds: 1 }
    ] } as JsonRecord);
    expect(lane.map((entry) => [entry.clipID, entry.startSeconds, entry.endSeconds])).toEqual([["c1", 0, 2.2], ["c2", 2.2, 5.2], ["c3", 5, 1]]);
    expect(lane[1].name).toBe("乙");
    expect(lane[2].name).toBe("未命名片段");
    expect(lane.every((entry) => !entry.overlap)).toBe(true);
  });

  it("filters non-MIDI and missing ids, and treats absent rows honestly", () => {
    expect(clipStripLane({ clips: [{ clip_id: "w", clip_type: "wave", start_seconds: 0 }, { clip_type: "midi" }, { id: "m", clip_type: "midi", start_seconds: 1, end_seconds: 2 }] } as JsonRecord))
      .toEqual([{ clipID: "m", name: "未命名片段", startSeconds: 1, endSeconds: 2, overlap: false }]);
    expect(clipStripLane(undefined)).toEqual([]);
    expect(clipStripLane({ clips: "not-an-array" } as unknown as JsonRecord)).toEqual([]);
    expect(clipStripLane({ clips: [{ clip_id: "m", clip_type: "midi", start_seconds: "abc", end_seconds: NaN }] } as JsonRecord))
      .toEqual([{ clipID: "m", name: "未命名片段", startSeconds: null, endSeconds: null, overlap: false }]);
  });

  it("marks only genuinely intersecting spans as overlapping; unknown geometry never counts", () => {
    const lane = clipStripLane({ clips: [
      { clip_id: "a", clip_type: "midi", start_seconds: 0, end_seconds: 4 },
      { clip_id: "b", clip_type: "midi", start_seconds: 2, end_seconds: 6 },
      { clip_id: "c", clip_type: "midi", start_seconds: 6, end_seconds: 9 },
      { clip_id: "d", clip_type: "midi", start_seconds: 7 },
      { clip_id: "e", clip_type: "midi", start_seconds: 9.5, end_seconds: 9.5 }
    ] } as JsonRecord);
    expect(lane.map((entry) => `${entry.clipID}:${entry.overlap}`)).toEqual(["a:false", "b:true", "c:false", "d:false", "e:false"]);
  });
});

describe("399 clip strip DOM (through the production container)", () => {
  it("renders bars from real start/end with honest percentage geometry", async () => {
    await mount(); await click('[data-score-track-id="many"]');
    const lane = el("[data-score-clip-lane]");
    const byID = (id: string) => lane.querySelector<HTMLButtonElement>(`[data-score-clip-bar="${id}"]`);
    expect(byID("m1")!.getAttribute("data-score-clip-start-seconds")).toBe("0");
    expect(byID("m1")!.getAttribute("data-score-clip-end-seconds")).toBe("4");
    expect(parseFloat(byID("m1")!.style.left)).toBeCloseTo(0, 6);
    expect(parseFloat(byID("m1")!.style.width)).toBeCloseTo(400 / 9, 6);
    expect(parseFloat(byID("m2")!.style.left)).toBeCloseTo(400 / 9, 6);
    expect(parseFloat(byID("m2")!.style.width)).toBeCloseTo(500 / 9, 6);
    expect(parseFloat(byID("m3")!.style.left)).toBeCloseTo(200 / 9, 6);
    // 非 MIDI 计数披露；未知几何 chip 不进几何 lane。
    expect(el("[data-score-clip-strip]").querySelector("[data-score-clip-strip-hidden]")!.getAttribute("data-score-clip-strip-hidden")).toBe("1");
    expect(el("[data-score-clip-unknown='m4']").textContent).toContain("位置未知");
    expect(lane.querySelector("[data-score-clip-unknown]")).toBeNull();
    expect(byID("wave2")).toBeNull();
  });

  it("selects a clip on click, highlights it, and keeps 397 dirty guards on strip clicks", async () => {
    await mount(); await click('[data-score-track-id="many"]');
    expect(reloads).toEqual([]);
    await click('[data-score-clip-bar="m2"]');
    expect(reloads).toEqual(["m2"]);
    expect(el("[data-score-editing-target]").textContent).toContain("多段轨 · 尾段");
    expect(el('[data-score-clip-bar="m2"]').getAttribute("aria-pressed")).toBe("true");
    expect(el('[data-score-clip-bar="m1"]').getAttribute("aria-pressed")).toBe("false");
    await dirty();
    await click('[data-score-clip-bar="m1"]');
    expect(host.querySelector("[data-score-switch-confirm]")).not.toBeNull();
    expect(el("[data-score-switch-confirm]").textContent).toContain("首段");
    expect(reloads).toEqual(["m2"]);
    await click("[data-score-switch-cancel]");
    expect(el("[data-score-root]").getAttribute("data-score-clip-id")).toBe("m2");
    expect(reloads).toEqual(["m2"]);
    // 同一段重复点选：无多余装载。
    await click('[data-score-clip-bar="m2"]');
    expect(reloads).toEqual(["m2"]);
  });

  it("marks overlapping bars honestly and leaves separated bars unmarked", async () => {
    await mount(); await click('[data-score-track-id="many"]');
    expect(el('[data-score-clip-bar="m1"]').getAttribute("data-score-clip-overlap")).toBe("false");
    expect(el('[data-score-clip-bar="m2"]').getAttribute("data-score-clip-overlap")).toBe("true");
    expect(el('[data-score-clip-bar="m3"]').getAttribute("data-score-clip-overlap")).toBe("true");
    await click('[data-score-track-id="a"]');
    expect(el('[data-score-clip-bar="a1"]').getAttribute("data-score-clip-overlap")).toBe("false");
  });

  it("shows an honest empty state for a track without MIDI clips", async () => {
    await mount(); await click('[data-score-track-id="empty"]');
    expect(el("[data-score-clip-strip-empty]").textContent).toContain("还没有");
    expect(host.querySelector("[data-score-clip-lane]")).toBeNull();
    expect(el("[data-score-clip-strip]").getAttribute("data-score-clip-strip-invalid")).toBe("false");
  });

  it("surfaces deletion invalidation honestly and stops offering the deleted clip", async () => {
    await mount(); await click('[data-score-track-id="a"]');
    expect(reloads).toEqual(["a1"]);
    state.tracks![0].clips = []; await refresh();
    const strip = el("[data-score-clip-strip]");
    expect(strip.getAttribute("data-score-clip-strip-invalid")).toBe("true");
    expect(el("[data-score-clip-strip-invalid-message]").textContent).toContain("已不在该轨道");
    expect(host.querySelector('[data-score-clip-bar="a1"]')).toBeNull();
    expect(host.querySelector("[data-score-clip-lane]")).toBeNull();
    expect(writes).toEqual([]);
    // 恢复后失效解除；397 面板在 targetValid false→true 会重新触发一次 load（既有
    // 行为，ScoreWorkbenchPanel load effect 依赖 targetValid），a1 之外不新增目标。
    state = fixture(); await refresh();
    expect(el("[data-score-clip-strip]").getAttribute("data-score-clip-strip-invalid")).toBe("false");
    expect(reloads).toEqual(["a1", "a1"]);
  });

  it("keeps unknown-geometry chips clickable into the normal editing path", async () => {
    await mount(); await click('[data-score-track-id="many"]');
    await click("[data-score-clip-unknown='m4']");
    expect(reloads).toEqual(["m4"]);
    expect(el("[data-score-editing-target]").textContent).toContain("幽灵段");
    expect(el("[data-score-clip-unknown='m4']").getAttribute("aria-pressed")).toBe("true");
  });

  it("disables strip interactions while a write is pending", async () => {
    const result = deferred<KernelBridgeResult<ScoreClipSnapshot>>(); apply = () => result.promise;
    await mount(); await click('[data-score-track-id="a"]'); await dirty();
    await click("[data-score-apply]"); await click("[data-score-confirm-apply]");
    expect(el<HTMLButtonElement>('[data-score-clip-bar="a1"]').disabled).toBe(true);
    await act(async () => result.resolve({ ok: true, value: snap() }));
    expect(el<HTMLButtonElement>('[data-score-clip-bar="a1"]').disabled).toBe(false);
    expect(writes.map((write) => write.clipID)).toEqual(["a1"]);
  });
});
