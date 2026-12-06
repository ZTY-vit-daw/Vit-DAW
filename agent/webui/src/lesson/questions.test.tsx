// @vitest-environment jsdom
// 520 LESSON-PANEL-1：题型组件单测（契约 §2）——
// - ChoiceQuestion：选项渲染 + 提交回调 + **answer 不进 DOM**（§8-G2 呈现纪律）。
// - ScoreClickQuestion：E14 mock 供读数 → 点击靶序号（1 基）→ toggle → 提交集合。
// - MaterialAuditionButton：518 未合入的禁用占位（disabled 断言）。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";

const materialScoreMock = vi.fn();
const submitSpy = vi.fn();

vi.mock("./lessonApi", () => ({
  lessonMaterialScore: (...args: unknown[]) => materialScoreMock(...args)
}));

import { ChoiceQuestion, ClickPulseIndicator, MaterialAuditionButton, ScoreCardView, ScoreClickQuestion, formatMaterialBarsLabel } from "./questions";
import type { LessonIdentity } from "./lessonApi";
import type { PayloadMaterial, QuestionPayload } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

const identity: LessonIdentity = { projectPath: "D:/e2e-mock/demo.vitproj", projectUUID: "uuid-1" };

const clickPayload: QuestionPayload = {
  question_id: "q-click",
  knowledge_point: "s1",
  type: "score_click",
  prompt: "点出所有同音反复的音",
  options: {},
  materials: [{ ref: "mat1", bars: [1, 2], listen_gate: "", segment_note_count: 4 }],
  answer: "1,3",
  click_ordinals: [1, 3],
  phrase_only: true
};

// E14 回执：窗口起点 4 拍、4 音（16 分网格）。
materialScoreMock.mockResolvedValue({
  ok: true,
  ref: "mat1",
  bars: [1, 2],
  notes: [
    { start_beats: 4, duration_beats: 1, pitch: 60 },
    { start_beats: 5, duration_beats: 1, pitch: 64 },
    { start_beats: 6, duration_beats: 1, pitch: 60 },
    { start_beats: 7, duration_beats: 1, pitch: 72 }
  ],
  window_start_beats: 4,
  ordinal_base: 1,
  time_signature: { numerator: 4, denominator: 4 }
});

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
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
});

function qSA(container: HTMLElement, selector: string): HTMLElement[] {
  return Array.from(container.querySelectorAll(selector));
}

describe("ChoiceQuestion（选择题共用作答面）", () => {
  const payload: QuestionPayload = {
    question_id: "q1",
    knowledge_point: "s1",
    type: "choice_listen",
    prompt: "这段主题使用了哪种手法？",
    options: { A: "级进", B: "同音反复" },
    materials: [{ ref: "mat1", bars: [1, 2], listen_gate: "", segment_note_count: 5 }],
    answer: "B",
    click_ordinals: [],
    phrase_only: true
  };

  it("选项渲染 + 选中态切换 + 提交回调携带 choice_key", () => {
    let selected = "";
    const pair = track(
      createElement(ChoiceQuestion, {
        payload,
        identity,
        disabled: false,
        selectedKey: "",
        onSelect: (key: string) => {
          selected = key;
          rerender("B");
        },
        onSubmit: () => submitSpy({ choice_key: selected })
      })
    );
    const rerender = (key: string) => {
      act(() => {
        pair.root.render(
          createElement(ChoiceQuestion, {
            payload,
            identity,
            disabled: false,
            selectedKey: key,
            onSelect: () => {},
            onSubmit: () => submitSpy({ choice_key: key })
          })
        );
      });
    };
    const options = qSA(pair.container, "[data-lesson-option]");
    expect(options.map((node) => node.getAttribute("data-lesson-option"))).toEqual(["A", "B"]);
    options[1].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    expect(selected).toBe("B");
    expect(qSA(pair.container, "[data-lesson-option-selected='true']")).toHaveLength(1);
    qSA(pair.container, "[data-lesson-submit-answer]")[0].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    expect(submitSpy).toHaveBeenCalledWith({ choice_key: "B" });
  });

  it("呈现纪律：payload.answer 与 click_ordinals 不进 DOM（§8-G2）", () => {
    const pair = track(
      createElement(ChoiceQuestion, {
        payload,
        identity,
        disabled: false,
        selectedKey: "",
        onSelect: () => {},
        onSubmit: () => {}
      })
    );
    expect(qSA(pair.container, "[data-lesson-answer]")).toHaveLength(0);
    expect(qSA(pair.container, "[data-lesson-click-ordinals]")).toHaveLength(0);
    expect(pair.container.textContent).not.toContain("正确答案");
    expect(pair.container.textContent).not.toContain("答案：");
  });

  it("未选中时提交按钮禁用（busy/disabled 透传）", () => {
    const pair = track(
      createElement(ChoiceQuestion, { payload, identity, disabled: true, selectedKey: "", onSelect: () => {}, onSubmit: () => {} })
    );
    const submit = qSA(pair.container, "[data-lesson-submit-answer]")[0] as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
    expect(qSA(pair.container, "[data-lesson-option]")[0].hasAttribute("disabled")).toBe(true);
  });
});

describe("ScoreClickQuestion（谱面点选写侧）", () => {
  it("E14 读数→点击靶 1 基序号→toggle→计数→提交排序集合", async () => {
    await act(async () => {});
    let latest: number[] = [];
    const pair = track(
      createElement(ScoreClickQuestion, {
        payload: clickPayload,
        identity,
        disabled: false,
        selectedOrdinals: [],
        onToggleOrdinal: (ordinal: number) => {
          latest = latest.includes(ordinal) ? latest.filter((item) => item !== ordinal) : [...latest, ordinal];
          rerender(latest);
        },
        onSubmit: (ordinals: number[]) => submitSpy(ordinals)
      })
    );
    const rerender = (ordinals: number[]) => {
      act(() => {
        pair.root.render(
          createElement(ScoreClickQuestion, {
            payload: clickPayload,
            identity,
            disabled: false,
            selectedOrdinals: ordinals,
            onToggleOrdinal: () => {},
            onSubmit: (ords: number[]) => submitSpy(ords)
          })
        );
      });
    };
    // E14 mock promise 落地 → 渲染 + 锚点。
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const targets = qSA(pair.container, "[data-lesson-score-click-target]");
    expect(targets.length).toBe(4); // 每音一个点击靶
    expect(targets.map((node) => node.getAttribute("data-lesson-score-click-target"))).toEqual(["1", "2", "3", "4"]);

    targets[0].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    targets[2].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    await act(async () => {});
    rerender([1, 3]);
    expect(pair.container.querySelector("[data-lesson-click-set-count]")?.getAttribute("data-lesson-click-set-count")).toBe("2");
    expect(qSA(pair.container, "[data-lesson-score-click-selected='true']")).toHaveLength(2);

    qSA(pair.container, "[data-lesson-submit-answer]")[0].dispatchEvent(new MouseEvent("click", { bubbles: true }));
    expect(submitSpy).toHaveBeenCalledWith([1, 3]);
    // 呈现纪律：复算答案序列不进 DOM。
    expect(pair.container.textContent).not.toContain("1,3");
  });

  it("material_score 失败：如实披露不静默", async () => {
    materialScoreMock.mockResolvedValueOnce({ ok: false, error: { code: "snapshot_missing", message: "读数缺失" } });
    const pair = track(
      createElement(ScoreClickQuestion, {
        payload: clickPayload,
        identity,
        disabled: false,
        selectedOrdinals: [],
        onToggleOrdinal: () => {},
        onSubmit: () => {}
      })
    );
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(qSA(pair.container, "[data-lesson-score-error]").length).toBeGreaterThan(0);
    expect(pair.container.textContent).toContain("读数缺失");
  });
});

describe("MaterialAuditionButton（533-D5：接真实试听端点）", () => {
  it("有 audio_file_path → 渲染真实试听控件（非禁用占位）", () => {
    const material: PayloadMaterial = {
      ref: "mat1",
      bars: [3, 4],
      listen_gate: "passed",
      segment_note_count: 7,
      audio_file_path: "D:/assets/mat1.wav"
    };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    expect(pair.container.querySelector("[data-lesson-audition-play]")).toBeNull();
    const widget = pair.container.querySelector("[data-material-audition]");
    expect(widget).not.toBeNull();
    expect(pair.container.querySelector("[data-material-audition-play-toggle]")).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-audition-gate='passed']")).not.toBeNull();
  });

  it("无 audio_file_path → 如实禁用并标注未就绪", () => {
    const material: PayloadMaterial = { ref: "mat1", bars: [3, 4], listen_gate: "passed", segment_note_count: 7 };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    const play = pair.container.querySelector("[data-lesson-audition-play]") as HTMLButtonElement;
    expect(play.disabled).toBe(true);
    expect(play.getAttribute("data-lesson-audition-missing")).toBe("mat1");
    expect(play.textContent).toContain("试听未就绪");
    expect(pair.container.querySelector("[data-lesson-audition-gate='passed']")).not.toBeNull();
  });

  // 592 LESSON-AUDITION-BARS-1：载荷带 start_seconds/duration_seconds →
  // 试听控件按题面小节区间声明（不再整条播放）；缺席 → 维持整条（无 declaredRange）。
  it("有 start_seconds/duration_seconds → 按题面小节区间声明试听", () => {
    const material: PayloadMaterial = {
      ref: "rhythm-even",
      bars: [3, 3],
      listen_gate: "",
      segment_note_count: 4,
      audio_file_path: "D:/assets/rhythm-even.wav",
      start_seconds: 6,
      duration_seconds: 3
    };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    const widget = pair.container.querySelector("[data-material-audition]");
    expect(widget).not.toBeNull();
    // s4 甲：4/4 第 3 小节=拍窗 [8,12)、80bpm → 6.0–9.0 秒。
    expect(widget?.getAttribute("data-material-audition-requested")).toBe("6-9");
    expect(pair.container.querySelector("[data-material-audition-range-badge]")?.textContent).toContain("区间 00:06–00:09");
  });

  it("无区间字段 → 维持整条播放（不声明请求区间）", () => {
    const material: PayloadMaterial = {
      ref: "mat1",
      bars: [3, 4],
      listen_gate: "",
      segment_note_count: 7,
      audio_file_path: "D:/assets/mat1.wav"
    };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    const widget = pair.container.querySelector("[data-material-audition]");
    expect(widget).not.toBeNull();
    expect(widget?.hasAttribute("data-material-audition-requested")).toBe(false);
    expect(pair.container.querySelector("[data-material-audition-range-badge]")).toBeNull();
  });
});

// 601 LESSON-MATERIAL-LABELS-1：材料/试听/讲解片段小节号 1 基显示（0 基闭区间
// 换算；弱起小节不占页号，永不出现「第 0」）。
describe("601 formatMaterialBarsLabel（bars 0 基闭区间 → 学生面 1 基文案）", () => {
  it("弱起窗 [0,4] → 「第 1–4 小节」（弱起不占号），不出现「第 0」", () => {
    const label = formatMaterialBarsLabel([0, 4]);
    expect(label.titled).toBe("第 1–4 小节");
    expect(label.plain).toBe("第 1–4 小节");
    expect(label.titled).not.toContain("第 0");
    expect(label.plain).not.toContain("第 0");
  });

  it("纯弱起窗 [0,0] → 「弱起小节」（无小节号）", () => {
    const label = formatMaterialBarsLabel([0, 0]);
    expect(label.titled).toBe("弱起小节");
    expect(label.plain).toBe("弱起小节");
    expect(label.titled).not.toContain("第 0");
  });

  it("非 0 起点窗口保持现状文案（不做未验证的 +1；含 [1,4]/[2,2]）", () => {
    expect(formatMaterialBarsLabel([1, 4])).toEqual({ titled: "第 1–4 小节", plain: "1–4 小节" });
    expect(formatMaterialBarsLabel([2, 2])).toEqual({ titled: "第 2–2 小节", plain: "2–2 小节" });
    expect(formatMaterialBarsLabel([3, 4])).toEqual({ titled: "第 3–4 小节", plain: "3–4 小节" });
  });
});

describe("601 材料试听/讲解片段显示（浏览器呈现面单元）", () => {
  it("MaterialAuditionButton：bars [0,4] 显示「第 1–4 小节」不出现 0 基", () => {
    const material: PayloadMaterial = {
      ref: "pitch-large-leap",
      bars: [0, 4],
      listen_gate: "",
      segment_note_count: 24,
      audio_file_path: "D:/assets/pitch-large-leap.wav"
    };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    const widget = pair.container.querySelector("[data-material-audition]");
    expect(widget?.getAttribute("data-material-audition")).toBe("试听 第 1–4 小节");
    expect(pair.container.textContent).not.toContain("第 0");
    expect(pair.container.textContent).not.toContain("0–4 小节");
  });

  it("MaterialAuditionButton：非 0 起点 [3,4] 保持现状文案「试听 3–4 小节」", () => {
    const material: PayloadMaterial = {
      ref: "mat1",
      bars: [3, 4],
      listen_gate: "",
      segment_note_count: 7,
      audio_file_path: "D:/assets/mat1.wav"
    };
    const pair = track(createElement(MaterialAuditionButton, { material }));
    expect(pair.container.querySelector("[data-material-audition]")?.getAttribute("data-material-audition")).toBe("试听 3–4 小节");
  });

  it("ScoreCardView：弱起窗 [0,4] 的讲解片段旗与材料标题均 1 基、无「第 0」", async () => {
    materialScoreMock.mockResolvedValueOnce({
      ok: true,
      ref: "pitch-large-leap",
      bars: [0, 4],
      notes: [
        { start_beats: -0.5, duration_beats: 0.5, pitch: 60 },
        { start_beats: 0.5, duration_beats: 1, pitch: 64 }
      ],
      window_start_beats: -0.5,
      ordinal_base: 1,
      time_signature: { numerator: 4, denominator: 4 }
    });
    const material: PayloadMaterial = { ref: "pitch-large-leap", bars: [0, 4], listen_gate: "", segment_note_count: 2 };
    const pair = track(createElement(ScoreCardView, { identity, material, highlightWindow: true }));
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const flag = pair.container.querySelector("[data-lesson-highlight-window]");
    expect(flag?.textContent).toContain("第 1–4 小节");
    expect(flag?.textContent).not.toContain("第 0");
    const meta = pair.container.querySelector(".lesson-score-meta");
    expect(meta?.textContent).toContain("第 1–4 小节");
    expect(pair.container.textContent).not.toContain("第 0");
  });
});

// 601 item 2：choice_listen_click 的节拍器拍点 chips = 状态标签（自动/非入口）。
describe("601 ClickPulseIndicator（节拍器拍点 chips 措辞）", () => {
  it("明示自动/状态且非入口：文案含「自动」「状态」「非入口」，不是可点控件", () => {
    const pair = track(createElement(ClickPulseIndicator, { enabled: true }));
    const chip = pair.container.querySelector<HTMLElement>("[data-lesson-click-pulse]");
    expect(chip).not.toBeNull();
    expect(chip!.tagName).toBe("SPAN");
    expect(chip!.getAttribute("role")).toBeNull();
    expect(chip!.getAttribute("tabindex")).toBeNull();
    expect(chip!.textContent).toContain("自动");
    expect(chip!.textContent).toContain("状态");
    expect(chip!.textContent).toContain("非入口");
    // 旧文案「随播（内核出声）」不再出现（避免被当成可点入口）。
    expect(chip!.textContent).not.toContain("随播（内核出声）");
    expect(chip!.getAttribute("title") ?? "").toContain("状态");
  });

  it("enabled=false 不渲染（P3 门以服务端为准）", () => {
    const pair = track(createElement(ClickPulseIndicator, { enabled: false }));
    expect(pair.container.querySelector("[data-lesson-click-pulse]")).toBeNull();
  });
});

// FIX-PRACTICE-UI-2（2026-12-05 用户手测）：跨步谱卡残留的组件侧根因——
// ScoreCardView 在 material/bars 变化时旧实现只清 error、不清旧 model；新请求在飞/
// 失败期间上一条材料的谱面仍渲染（s5 前长后短 → s7 切分）。新契约：
//   材料变 → 立刻 loading（data-lesson-score-card=新 ref，旧 ref/旧音数/旧 SVG 不在）；
//   回执到 → 新谱面；失败 → 错误面（也不留旧谱面）。
describe("FIX-PRACTICE-UI-2 ScoreCardView 换材料先清旧谱面", () => {
  const materialA: PayloadMaterial = { ref: "rhythm-long-short-v2", bars: [1, 1], listen_gate: "", segment_note_count: 3 };
  const materialB: PayloadMaterial = { ref: "rhythm-syncopation", bars: [1, 1], listen_gate: "", segment_note_count: 2 };

  function receiptFor(material: PayloadMaterial, notes: Array<{ start_beats: number; duration_beats: number; pitch: number }>) {
    return {
      ok: true,
      ref: material.ref,
      bars: material.bars,
      notes,
      window_start_beats: 0,
      ordinal_base: 1,
      time_signature: { numerator: 4, denominator: 4 }
    };
  }

  async function realFlush(times = 4): Promise<void> {
    for (let index = 0; index < times; index += 1) {
      await act(async () => {
        await new Promise((resolve) => setTimeout(resolve, 0));
      });
    }
  }

  it("材料 A→B：B 在飞期间只出 loading（B 的 ref），旧 A 的谱面/音数/SVG 不得残留", async () => {
    let resolveB: (value: unknown) => void = () => {};
    materialScoreMock
      .mockResolvedValueOnce(receiptFor(materialA, [
        { start_beats: 0, duration_beats: 4, pitch: 60 },
        { start_beats: 4, duration_beats: 2, pitch: 64 },
        { start_beats: 6, duration_beats: 2, pitch: 67 }
      ]))
      .mockImplementationOnce(() => new Promise((resolve) => { resolveB = resolve; }));

    const pair = track(createElement(ScoreCardView, { identity, material: materialA }));
    await realFlush();
    const loadedA = pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']");
    expect(loadedA).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-notes]")?.getAttribute("data-lesson-score-notes")).toBe("3 音");
    expect(pair.container.querySelector("svg")).not.toBeNull();

    act(() => {
      pair.root.render(createElement(ScoreCardView, { identity, material: materialB }));
    });
    const loading = pair.container.querySelector("[data-lesson-score-loading]");
    expect(loading).not.toBeNull();
    // loading 卡已经标成新材料的 ref：断言面不会把旧材料当成当前材料。
    expect(loading!.getAttribute("data-lesson-score-card")).toBe("rhythm-syncopation");
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-notes]")).toBeNull();
    expect(pair.container.querySelector("svg")).toBeNull();
    expect(pair.container.textContent).not.toContain("rhythm-long-short-v2");
    expect(pair.container.textContent).not.toContain("3 音");

    await act(async () => {
      resolveB(receiptFor(materialB, [
        { start_beats: 0, duration_beats: 2, pitch: 62 },
        { start_beats: 2, duration_beats: 2, pitch: 66 }
      ]));
      await Promise.resolve();
      await Promise.resolve();
    });
    await realFlush();
    const loadedB = pair.container.querySelector("[data-lesson-score-card='rhythm-syncopation']");
    expect(loadedB).not.toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-notes]")?.getAttribute("data-lesson-score-notes")).toBe("2 音");
    expect(pair.container.querySelector("[data-lesson-score-loading]")).toBeNull();
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).toBeNull();
  });

  it("材料 A→B 且 B 失败：旧 A 清空，只留如实错误（不静默回退旧谱面）", async () => {
    materialScoreMock
      .mockResolvedValueOnce(receiptFor(materialA, [{ start_beats: 0, duration_beats: 1, pitch: 60 }]))
      .mockResolvedValueOnce({ ok: false, error: { code: "snapshot_missing", message: "读数缺失" } });
    const pair = track(createElement(ScoreCardView, { identity, material: materialA }));
    await realFlush();
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).not.toBeNull();

    act(() => {
      pair.root.render(createElement(ScoreCardView, { identity, material: materialB }));
    });
    await realFlush();
    const error = pair.container.querySelector("[data-lesson-score-error]");
    expect(error).not.toBeNull();
    expect(error!.getAttribute("data-lesson-score-card")).toBe("rhythm-syncopation");
    expect(pair.container.textContent).toContain("读数缺失");
    expect(pair.container.querySelector("[data-lesson-score-card='rhythm-long-short-v2']")).toBeNull();
    expect(pair.container.querySelector("svg")).toBeNull();
  });
});
