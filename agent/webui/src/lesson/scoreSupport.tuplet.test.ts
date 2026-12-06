// @vitest-environment jsdom
// SCORE-TUPLET-1：材料谱面端到端（E14 回执 → materialScoreModel → renderScoreInto）。
// 覆盖卡面守门：s3 fixture 24 音（12 个 1/3 拍）不再 grid_misaligned、组件无
// data-lesson-score-error、SVG 含 4 个 vf-tuplet 组；16 分材料仍走 4 网格旧路径；
// 脏材料（1/5 拍）仍 fail-closed 显形。不触碰编辑器/judge 面。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

const materialScoreMock = vi.fn();

vi.mock("./lessonApi", () => ({
  lessonMaterialScore: (...args: unknown[]) => materialScoreMock(...args)
}));

import { ScoreCardView, ScoreClickQuestion } from "./questions";
import { materialScoreModel } from "./scoreSupport";
import { deriveNotation, SYMBOL_BY_SIZE } from "../scoreworkbench/derive";
import type { LessonIdentity } from "./lessonApi";
import type { MaterialScoreNote, PayloadMaterial, QuestionPayload } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "D:/e2e-mock/demo.vitproj", projectUUID: "uuid-1" };

// s3 [0,4] 窗读数：window_start_beats=-0.5 → 相对 0.5..13 的 24 音（12 个 1/3 拍分 4 组）。
// 权威取值见 coord/runs/SCORE-TUPLET-1/extract-notes-v2.log（v2 MIDI 与 readings 逐音一致）。
const S3_RELATIVE: Array<{ startBeats: number; lengthBeats: number; pitch: number }> = [
  { startBeats: 0.5, lengthBeats: 0.5, pitch: 62 },
  { startBeats: 1, lengthBeats: 1.5, pitch: 67 },
  { startBeats: 2.5, lengthBeats: 0.5, pitch: 59 },
  { startBeats: 3, lengthBeats: 1, pitch: 74 },
  { startBeats: 4, lengthBeats: 1 / 3, pitch: 73 },
  { startBeats: 4 + 1 / 3, lengthBeats: 1 / 3, pitch: 71 },
  { startBeats: 4 + 2 / 3, lengthBeats: 1 / 3, pitch: 69 },
  { startBeats: 5, lengthBeats: 1.5, pitch: 69 },
  { startBeats: 6.5, lengthBeats: 0.5, pitch: 74 },
  { startBeats: 7, lengthBeats: 1, pitch: 66 },
  { startBeats: 8, lengthBeats: 1 / 3, pitch: 62 },
  { startBeats: 8 + 1 / 3, lengthBeats: 1 / 3, pitch: 66 },
  { startBeats: 8 + 2 / 3, lengthBeats: 1 / 3, pitch: 71 },
  { startBeats: 9, lengthBeats: 0.5, pitch: 69 },
  { startBeats: 9.5, lengthBeats: 0.5, pitch: 69 },
  { startBeats: 10, lengthBeats: 1 / 3, pitch: 61 },
  { startBeats: 10 + 1 / 3, lengthBeats: 1 / 3, pitch: 64 },
  { startBeats: 10 + 2 / 3, lengthBeats: 1 / 3, pitch: 71 },
  { startBeats: 11, lengthBeats: 0.5, pitch: 69 },
  { startBeats: 11.5, lengthBeats: 0.5, pitch: 69 },
  { startBeats: 12, lengthBeats: 1 / 3, pitch: 67 },
  { startBeats: 12 + 1 / 3, lengthBeats: 1 / 3, pitch: 64 },
  { startBeats: 12 + 2 / 3, lengthBeats: 1 / 3, pitch: 71 },
  { startBeats: 13, lengthBeats: 4, pitch: 69 }
];
const S3_WINDOW_START = -0.5;
const S3_NOTES: MaterialScoreNote[] = S3_RELATIVE.map((note) => ({
  start_beats: note.startBeats + S3_WINDOW_START,
  duration_beats: note.lengthBeats,
  pitch: note.pitch
}));

function s3Receipt(pickup?: number) {
  return {
    ok: true,
    ref: "pitch-large-leap",
    bars: [0, 4],
    notes: S3_NOTES,
    window_start_beats: S3_WINDOW_START,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 },
    ...(pickup !== undefined ? { pickup_beats: pickup } : {})
  };
}

function mount(element: React.ReactElement): { root: Root; container: HTMLElement } {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  act(() => {
    root.render(element);
  });
  return { root, container };
}

let mounted: Array<{ root: Root; container: HTMLElement }> = [];
function track(element: React.ReactElement) {
  const pair = mount(element);
  mounted.push(pair);
  return pair;
}
async function flush(): Promise<void> {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
}
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
});

const material: PayloadMaterial = { ref: "pitch-large-leap", bars: [0, 4], listen_gate: "", segment_note_count: 24 };

describe("SCORE-TUPLET-1 materialScoreModel：材料网格自动检测", () => {
  it("s3 24 音（含 1/3 拍）→ gridPerBeat=12，推导出 4 个三连音组", () => {
    const model = materialScoreModel(S3_NOTES, S3_WINDOW_START, { numerator: 4, denominator: 4 }, undefined, 1);
    expect(model.gridPerBeat).toBe(12);
    const notation = deriveNotation(model);
    expect(notation.measureSpans[0].pickup).toBe(true);
    const groups = new Set(notation.events.filter((event) => event.tupletGroup !== undefined).map((event) => event.tupletGroup));
    expect(groups.size).toBe(4);
    const tuplets = notation.events.filter((event) => event.tupletGroup !== undefined);
    expect(tuplets).toHaveLength(12);
    for (const event of tuplets) {
      expect(event.sizeSixteenths).toBe(2);
      expect(SYMBOL_BY_SIZE[event.sizeSixteenths as 2]).toEqual({ duration: "8", dots: 0 });
    }
  });

  it("纯 16 分材料仍走 4 网格（旧行为逐字不变）", () => {
    const model = materialScoreModel(
      [
        { start_beats: 4, duration_beats: 1, pitch: 60 },
        { start_beats: 5, duration_beats: 0.5, pitch: 62 }
      ],
      4,
      { numerator: 4, denominator: 4 }
    );
    expect(model.gridPerBeat).toBeUndefined();
    expect(deriveNotation(model).gridPerBeat).toBe(4);
  });

  it("脏材料（1/5 拍）仍 fail-closed：grid_misaligned 显形，不取整", () => {
    expect(() =>
      materialScoreModel([{ start_beats: 0.2, duration_beats: 0.5, pitch: 60 }], 0, { numerator: 4, denominator: 4 })
    ).toThrowError(/grid_misaligned/);
  });
});

describe("SCORE-TUPLET-1 组件端到端：s3 谱卡/点选不再报错", () => {
  it("ScoreCardView（弱起回执）：24 音渲染出 4 个 vf-tuplet 组、无 data-lesson-score-error", async () => {
    materialScoreMock.mockResolvedValueOnce(s3Receipt(1));
    const pair = track(createElement(ScoreCardView, { identity, material, highlightWindow: true }));
    await flush();
    expect(pair.container.querySelector("[data-lesson-score-error]")).toBeNull();
    const card = pair.container.querySelector("[data-lesson-score-card]");
    expect(card).not.toBeNull();
    expect(card?.getAttribute("data-lesson-score-card")).toBe("pitch-large-leap");
    expect(pair.container.querySelector(".lesson-score-meta")?.textContent).toContain("24 音");
    const svg = pair.container.querySelector(".lesson-score-host")?.innerHTML ?? "";
    expect((svg.match(/vf-tuplet/g) ?? []).length).toBe(4);
  });

  it("ScoreCardView（运行时无 pickup_beats 回执形状）：同样无错、4 组同小节", async () => {
    materialScoreMock.mockResolvedValueOnce(s3Receipt());
    const pair = track(createElement(ScoreCardView, { identity, material }));
    await flush();
    expect(pair.container.querySelector("[data-lesson-score-error]")).toBeNull();
    const svg = pair.container.querySelector(".lesson-score-host")?.innerHTML ?? "";
    expect((svg.match(/vf-tuplet/g) ?? []).length).toBe(4);
  });

  it("ScoreCardView 讲解高亮：ordinals [5,6,7] → 三连音组 3 个 emphasis 锚点（4 / 4.333 / 4.667 拍）", async () => {
    materialScoreMock.mockResolvedValueOnce(s3Receipt(1));
    const pair = track(
      createElement(ScoreCardView, { identity, material, highlightOrdinals: [5, 6, 7], highlightWindow: true })
    );
    await flush();
    const host = pair.container.querySelector(".lesson-score-host");
    expect(host?.getAttribute("data-score-emphasis-count")).toBe("3");
    expect(host?.getAttribute("data-score-emphasis-positions")).toBe("4,4.333333333333333,4.666666666666667");
    expect(pair.container.querySelector("[data-lesson-emphasis-unmatched]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-error]")).toBeNull();
  });

  it("ScoreClickQuestion：s3 24 音全部生成点击靶（1/3 拍音也命中 tickRows），无错误披露", async () => {
    materialScoreMock.mockResolvedValueOnce(s3Receipt(1));
    const payload: QuestionPayload = {
      question_id: "q-s3-click",
      knowledge_point: "s3",
      type: "score_click",
      prompt: "在《东方之珠》里点出所有大跳的后一个音。",
      options: {},
      materials: [{ ...material }],
      answer: "",
      click_ordinals: [],
      phrase_only: true
    };
    const pair = track(
      createElement(ScoreClickQuestion, {
        payload,
        identity,
        disabled: false,
        selectedOrdinals: [],
        onToggleOrdinal: () => {},
        onSubmit: () => {}
      })
    );
    await flush();
    expect(pair.container.querySelector("[data-lesson-score-error]")).toBeNull();
    const targets = pair.container.querySelectorAll("[data-lesson-score-click-target]");
    expect(targets.length).toBe(24);
    const svg = pair.container.querySelector(".lesson-score-host")?.innerHTML ?? "";
    expect((svg.match(/vf-tuplet/g) ?? []).length).toBe(4);
  });
});
