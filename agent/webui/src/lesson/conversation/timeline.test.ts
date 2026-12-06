// 534-D6A：会话面时间轴纯投影单测（卡 §五.1：时间轴合并 6 例）。
// 纪律：断言只用卡 §三 的合并规则；不硬编码课程标题/轨道名；不读时钟。

import { describe, expect, it } from "vitest";
import type { LessonEvent } from "../types";
import {
  buildDotExcerpts,
  buildDots,
  buildTimeline,
  currentStepIDOf,
  enteredStepIDs,
  firstSentence,
  parseEventTime,
  questionStepIDs,
  SUMMARY_MAX_CHARS,
  truncateSummary,
  type TimelineItem
} from "./timeline";

function event(
  seq: number,
  kind: string,
  stepID: string,
  at: string | undefined,
  detail?: Record<string, unknown>
): LessonEvent {
  return { seq, kind, step_id: stepID, at, detail };
}

const T0 = "2026-11-27T10:00:00.000Z";
const T1 = "2026-11-27T10:00:01.000Z";
const T2 = "2026-11-27T10:00:02.000Z";

function keys(items: TimelineItem[]): string[] {
  return items.map((item) => `${item.kind}:${"stepID" in item ? item.stepID : item.id}`);
}

describe("buildTimeline：时间轴合并（6 例）", () => {
  it("1. 教学事件按 at 升序排列（输入乱序也按时间归位）", () => {
    const built = buildTimeline([
      event(2, "node_entered", "s1", T2, { phase: "teach" }),
      event(1, "lesson_started", "", T1),
      event(3, "node_entered", "s2", T1, { phase: "teach" })
    ]);
    expect(keys(built.items)).toEqual(["node:s2", "node:s1"]);
  });

  it("2. 同毫秒时节点（教学事件）排在消息前", () => {
    const built = buildTimeline([event(1, "node_entered", "s1", T0, { phase: "teach" })], [
      { id: "m1", author: "user", text: "学生消息", at: Date.parse(T0) }
    ]);
    expect(keys(built.items)).toEqual(["node:s1", "message:m1"]);
  });

  it("3. 无 at 的消息按到达序追加在末尾（不猜时间）", () => {
    const built = buildTimeline([event(1, "node_entered", "s1", T0, { phase: "teach" })], [
      { id: "m-late-1", author: "vit", text: "先到的无时间消息" },
      { id: "m-late-2", author: "user", text: "后到的无时间消息" }
    ]);
    expect(keys(built.items)).toEqual(["node:s1", "message:m-late-1", "message:m-late-2"]);
  });

  it("4. 未知事件 kind 一律忽略并计数（不猜语义）", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "teach" }),
      event(2, "future_event_kind", "s1", T1),
      event(3, "also_unknown", "s2", T1)
    ]);
    expect(enteredStepIDs(built.items)).toEqual(["s1"]);
    expect(built.unknownEventKinds).toEqual({ future_event_kind: 1, also_unknown: 1 });
  });

  it("5. 引擎已登记但本面不渲染的 kind 计入 ignored、不计 unknown", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "teach" }),
      event(2, "hint_shown", "s1", T1),
      event(3, "continue_passed", "s1", T1),
      event(4, "equivalent_presented", "s1", T1)
    ]);
    expect(built.unknownEventKinds).toEqual({});
    expect(built.ignoredEventKinds).toEqual({ hint_shown: 1, continue_passed: 1, equivalent_presented: 1 });
  });

  it("6. node_entered / question_presented / attempt_wrong / node_done 映射（detail 字段不猜）", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "teach" }),
      event(2, "question_presented", "s1", T1, { variant: "main", question_id: "q-main" }),
      event(3, "attempt_wrong", "s1", T1, { attempt: 2, phase: "main" }),
      event(4, "node_done", "s1", T2, { result: "passed_after_hint" }),
      event(5, "node_entered", "s2", T2, { phase: "teach" })
    ]);
    expect(keys(built.items)).toEqual(["node:s1", "question:s1", "attempt_wrong:s1", "node_done:s1", "node:s2"]);
    const question = built.items.find((item) => item.kind === "question");
    expect(question && question.kind === "question" ? { variant: question.variant, questionID: question.questionID } : null).toEqual({
      variant: "main",
      questionID: "q-main"
    });
    const wrong = built.items.find((item) => item.kind === "attempt_wrong");
    expect(wrong && wrong.kind === "attempt_wrong" ? wrong.attempt : -1).toBe(2);
    const done = built.items.find((item) => item.kind === "node_done");
    expect(done && done.kind === "node_done" ? done.result : "").toBe("passed_after_hint");
  });
});

describe("timeline：投影辅助（时间/进度/渐进披露来源）", () => {
  it("parseEventTime：合法 RFC3339 → ms；缺失/非法 → null（不猜时间）", () => {
    expect(parseEventTime(T0)).toBe(Date.parse(T0));
    expect(parseEventTime("")).toBeNull();
    expect(parseEventTime(undefined)).toBeNull();
    expect(parseEventTime("not-a-time")).toBeNull();
  });

  it("currentStepIDOf：active 优先；无 active 取第一个非 done；空/全 done → null", () => {
    expect(
      currentStepIDOf([
        { step_id: "s0", state: "done" },
        { step_id: "s1", state: "active" },
        { step_id: "s2", state: "pending" }
      ])
    ).toBe("s1");
    expect(
      currentStepIDOf([
        { step_id: "s0", state: "done" },
        { step_id: "s2", state: "pending" }
      ])
    ).toBe("s2");
    expect(currentStepIDOf([{ step_id: "s0", state: "done" }])).toBeNull();
    expect(currentStepIDOf([])).toBeNull();
  });

  it("enteredStepIDs / questionStepIDs 只来自事件（渐进披露的唯一数据源）", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "teach" }),
      event(2, "question_presented", "s1", T1, { variant: "main" })
    ]);
    expect(enteredStepIDs(built.items)).toEqual(["s1"]);
    expect(questionStepIDs(built.items)).toEqual(["s1"]);
  });
});

describe("buildDots：纯圆点列状态（4 例）", () => {
  const built = buildTimeline(
    [
      event(1, "node_entered", "s0", T0, { phase: "" }),
      event(2, "node_entered", "s1", T1, { phase: "teach" }),
      event(3, "question_presented", "s1", T1, { variant: "main" }),
      event(4, "node_done", "s1", T2, { result: "correct" }),
      event(5, "node_entered", "s2", T2, { phase: "teach" })
    ],
    [{ id: "m1", author: "user", text: "追问一句话", at: Date.parse(T1) + 500 }]
  );
  const titles = {
    s0: { title: "开场", kind: "opening" },
    s1: { title: "知识点1 同音反复", kind: "knowledge" },
    s2: { title: "知识点2 级进", kind: "knowledge" }
  };

  it("1. 普通消息 = 小实心点（带稳定消息标识）", () => {
    const dots = buildDots(built.items, { currentStepID: "s2", titles });
    const messageDot = dots.find((dot) => dot.kind === "message");
    expect(messageDot).toMatchObject({ size: "small", shape: "filled", itemKey: "message:m1" });
    expect(messageDot?.label).toContain("对话：学生");
  });

  it("2. 关键节点 = 大实心点；进度权威指向的节点标 current", () => {
    const dots = buildDots(built.items, { currentStepID: "s2", titles });
    const nodeDots = dots.filter((dot) => dot.kind === "node");
    expect(nodeDots.every((dot) => dot.size === "large" && dot.shape === "filled")).toBe(true);
    expect(nodeDots.filter((dot) => dot.current).map((dot) => dot.stepID)).toEqual(["s2"]);
  });

  it("3. 测验 = 空心圆（不抢当前进度的绿色实心语义）", () => {
    const dots = buildDots(built.items, { currentStepID: "s2", titles });
    const questionDot = dots.find((dot) => dot.kind === "question");
    expect(questionDot).toMatchObject({ size: "large", shape: "hollow", current: false });
    expect(questionDot?.label).toContain("测验");
  });

  it("4. 回看位置 = reviewing 外圈；题名只进 aria-label 不进可见文字", () => {
    const nodeS1 = built.items.find((item) => item.kind === "node" && item.stepID === "s1");
    const dots = buildDots(built.items, {
      currentStepID: "s2",
      titles,
      reviewingItemKey: nodeS1?.key ?? null
    });
    expect(dots.filter((dot) => dot.reviewing)).toHaveLength(1);
    expect(dots.find((dot) => dot.reviewing)?.stepID).toBe("s1");
    const label = dots.find((dot) => dot.stepID === "s2")?.label ?? "";
    expect(label).toBe("知识点 2：级进");
  });
});

/* ------------------- 534-D6B1-RAIL-2：摘要卡内容（纯投影） ------------------- */

describe("摘要文本工具（RAIL-2）", () => {
  it("truncateSummary：折叠空白；≤80 字原样；超 80 字截断加省略号（≤81 字符）", () => {
    expect(truncateSummary("  第一句。\n第二句。  ")).toBe("第一句。 第二句。");
    expect(truncateSummary("")).toBe("");
    const short = "级进：音高一步一步地移动。";
    expect(truncateSummary(short)).toBe(short);
    const long = "同".repeat(120);
    const cut = truncateSummary(long);
    expect(cut.endsWith("…")).toBe(true);
    expect(cut.length).toBe(SUMMARY_MAX_CHARS + 1);
    expect(cut.slice(0, SUMMARY_MAX_CHARS)).toBe("同".repeat(SUMMARY_MAX_CHARS));
  });

  it("firstSentence：取首个句末标点（含标点）；无标点=整段；空白=空串", () => {
    expect(firstSentence("欢迎来到旋律写作模拟课。我们先听一段。")).toBe("欢迎来到旋律写作模拟课。");
    expect(firstSentence("级进是音高逐步移动")).toBe("级进是音高逐步移动");
    expect(firstSentence("")).toBe("");
    expect(firstSentence("   \n  ")).toBe("");
  });
});

describe("buildDots：摘要卡内容（RAIL-2）", () => {
  const built = buildTimeline(
    [
      event(1, "node_entered", "s0", T0, { phase: "" }),
      event(2, "node_entered", "s1", T1, { phase: "teach" }),
      event(3, "question_presented", "s1", T1, { variant: "main", question_id: "q-s1" }),
      event(4, "node_done", "s1", T2, { result: "correct" }),
      event(5, "node_entered", "s2", T2, { phase: "teach" })
    ],
    [
      { id: "m1", author: "user", text: "同音反复是什么意思？", at: Date.parse(T1) + 500 },
      { id: "m2", author: "vit", text: "同".repeat(100), at: Date.parse(T1) + 600 }
    ]
  );
  const titles = {
    s0: { title: "开场", kind: "opening" },
    s1: { title: "知识点1 同音反复", kind: "knowledge" },
    s2: { title: "知识点2 级进", kind: "knowledge" }
  };

  it("1. 节点摘要只取容器给的 nodeSummaries；缺省回退 label 且不含内部 ID", () => {
    const dots = buildDots(built.items, {
      currentStepID: "s2",
      titles,
      nodeSummaries: {
        s1: { title: "同音反复", text: "同一个音连续出现，音高保持不变。" }
      }
    });
    const s1 = dots.find((dot) => dot.kind === "node" && dot.stepID === "s1");
    expect(s1?.summaryTitle).toBe("同音反复");
    expect(s1?.summaryText).toBe("同一个音连续出现，音高保持不变。");
    // 容器没给摘要 → 回退到无障碍名同源的 label，不拼 step_id。
    const s2 = dots.find((dot) => dot.kind === "node" && dot.stepID === "s2");
    expect(s2?.summaryTitle).toBe("知识点 2：级进");
    expect(s2?.summaryText).toBe("");
    for (const dot of dots) {
      if (dot.kind !== "message") expect(dot.summaryTitle).not.toContain("s1");
    }
  });

  it("2. 消息摘要：标题「你」/「Vit」，正文截断 80 字（结果 ≤81）", () => {
    const dots = buildDots(built.items, { currentStepID: "s2", titles });
    const userDot = dots.find((dot) => dot.kind === "message" && dot.itemKey === "message:m1");
    const vitDot = dots.find((dot) => dot.kind === "message" && dot.itemKey === "message:m2");
    expect(userDot?.summaryTitle).toBe("你");
    expect(userDot?.summaryText).toBe("同音反复是什么意思？");
    expect(vitDot?.summaryTitle).toBe("Vit");
    expect(vitDot?.summaryText.length).toBe(SUMMARY_MAX_CHARS + 1);
    expect(vitDot?.summaryText.endsWith("…")).toBe(true);
  });

  it("3. 反馈/测验无正文时 summaryText 为空（卡片只显示标题）", () => {
    const dots = buildDots(built.items, { currentStepID: "s2", titles });
    const question = dots.find((dot) => dot.kind === "question");
    expect(question?.summaryTitle).toBe("测验：知识点1 同音反复");
    expect(question?.summaryText).toBe("");
    const feedback = dots.filter((dot) => dot.kind === "message" && dot.stepID === "s1");
    expect(feedback.length).toBeGreaterThanOrEqual(1);
    expect(feedback.every((dot) => dot.summaryText === "")).toBe(true);
  });
});

/* ------------------- 534-D6B S4a-补：nodeLabel 步种前缀 ------------------- */

describe("buildDots：nodeLabel 按步种给前缀（S4a-补，非 knowledge 不再一律「开场：」）", () => {
  const kindTitles = {
    s0: { title: "开场讲解", kind: "opening" },
    s12: { title: "板块四赏析（只讲不设题）", kind: "listen_only" },
    s13: { title: "实践一 自由曲线", kind: "practice1_form" },
    s14: { title: "实践二 模仿写作", kind: "practice2_technique" },
    s15: { title: "实践三 参照改编", kind: "practice3_reference" },
    s19: { title: "成曲两版", kind: "final_versions" },
    s20: { title: "收局", kind: "closing" }
  };
  const kindItems: TimelineItem[] = Object.keys(kindTitles).map((stepID, index) => ({
    kind: "node",
    key: `node:${index + 1}:${stepID}`,
    at: null,
    order: index,
    stepID,
    phase: ""
  }));

  function labelOf(stepID: string): string {
    const dots = buildDots(kindItems, { currentStepID: null, titles: kindTitles });
    return dots.find((dot) => dot.kind === "node" && dot.stepID === stepID)?.label ?? "";
  }

  it("opening 仍是「开场」系；listen_only=赏析、practice=实践、final_versions=成曲、closing=收局", () => {
    // 「开场讲解」按既有 clean 规则剥成空 → 沿用旧回落「开场」。
    expect(labelOf("s0")).toBe("开场");
    expect(labelOf("s12")).toBe("赏析：板块四赏析（只讲不设题）");
    expect(labelOf("s13")).toBe("实践：实践一 自由曲线");
    expect(labelOf("s14")).toBe("实践：实践二 模仿写作");
    expect(labelOf("s15")).toBe("实践：实践三 参照改编");
    expect(labelOf("s19")).toBe("成曲：成曲两版");
    expect(labelOf("s20")).toBe("收局：收局");
  });

  it("knowledge 编号分支与未知步种缺省不变（既有行为零变化）", () => {
    const extendedItems: TimelineItem[] = [
      ...kindItems,
      { kind: "node", key: "node:91:s1", at: null, order: 91, stepID: "s1", phase: "teach" },
      { kind: "node", key: "node:92:s9", at: null, order: 92, stepID: "s9", phase: "" }
    ];
    const dots = buildDots(extendedItems, {
      currentStepID: null,
      titles: { ...kindTitles, s1: { title: "知识点1 同音反复", kind: "knowledge" }, s9: { title: "神秘步", kind: "mystery_kind" } }
    });
    const label = (stepID: string) => dots.find((dot) => dot.stepID === stepID)?.label ?? "";
    expect(label("s1")).toBe("知识点 1：同音反复");
    // 未知 kind 缺省沿用旧回落（不猜新语义）。
    expect(label("s9")).toBe("开场：神秘步");
  });
});

/* ------------------- 572：圆点摘要卡节选（dotExcerpts） ------------------- */

describe("buildDots：dotExcerpts 按步种多行节选（572）", () => {
  const excerptTitles = { s1: { title: "知识点1 同音反复", kind: "knowledge" } };
  const excerptEvents = [
    event(1, "node_entered", "s1", T0, { phase: "teach" }),
    event(2, "question_presented", "s1", T1, { variant: "main", question_id: "q-s1" }),
    event(3, "attempt_wrong", "s1", T1, { attempt: 1, phase: "main" }),
    event(4, "node_done", "s1", T2, { result: "correct" })
  ];

  it("question/attempt_wrong/node_done 用 excerpts 多行节选；缺失键回落现状", () => {
    const built = buildTimeline(excerptEvents);
    const dots = buildDots(built.items, {
      currentStepID: "s1",
      titles: excerptTitles,
      nodeSummaries: { s1: { title: "知识点1 同音反复", text: "讲稿首句。" } },
      excerpts: {
        "question:s1": ["听听开头四个音：它们的音高有变化吗？", "已提交：B · 四个音的音高相同"],
        "attempt_wrong:s1": ["再听一遍开头四个音：它们的音高相同吗？"],
        "node_done:s1": ["答对了，我们继续。"]
      }
    });
    const question = dots.find((dot) => dot.kind === "question");
    expect(question?.summaryText).toBe("听听开头四个音：它们的音高有变化吗？\n已提交：B · 四个音的音高相同");
    const wrong = dots.find((dot) => dot.kind === "message" && dot.stepID === "s1" && (dot.key.includes("attempt_wrong")));
    expect(wrong?.summaryText).toBe("再听一遍开头四个音：它们的音高相同吗？");
    const done = dots.find((dot) => dot.kind === "message" && dot.stepID === "s1" && dot.key.includes("node_done"));
    expect(done?.summaryText).toBe("答对了，我们继续。");
    // 无 excerpts 键的 node 圆点回落现状（nodeSummaries.text）。
    const node = dots.find((dot) => dot.kind === "node" && dot.stepID === "s1");
    expect(node?.summaryText).toBe("讲稿首句。");
  });

  it("node 圆点的 excerpts（讲稿首句 + 题目一行）优先于 nodeSummaries；超过三行截到三行", () => {
    const built = buildTimeline(excerptEvents);
    const dots = buildDots(built.items, {
      currentStepID: "s1",
      titles: excerptTitles,
      nodeSummaries: { s1: { title: "知识点1 同音反复", text: "讲稿首句。" } },
      excerpts: {
        "node:s1": ["讲稿首句。", "听听开头四个音：它们的音高有变化吗？", "第三行", "第四行不应出现"]
      }
    });
    const node = dots.find((dot) => dot.kind === "node" && dot.stepID === "s1");
    expect(node?.summaryText).toBe("讲稿首句。\n听听开头四个音：它们的音高有变化吗？\n第三行");
  });

  it("无 excerpts 时全部回落现状：question/反馈 summaryText 为空、node 用 nodeSummaries", () => {
    const built = buildTimeline(excerptEvents);
    const dots = buildDots(built.items, {
      currentStepID: "s1",
      titles: excerptTitles,
      nodeSummaries: { s1: { title: "知识点1 同音反复", text: "讲稿首句。" } }
    });
    const question = dots.find((dot) => dot.kind === "question");
    expect(question?.summaryText).toBe("");
    const done = dots.find((dot) => dot.kind === "message" && dot.key.includes("node_done"));
    expect(done?.summaryText).toBe("");
    const node = dots.find((dot) => dot.kind === "node" && dot.stepID === "s1");
    expect(node?.summaryText).toBe("讲稿首句。");
  });
});

describe("buildDotExcerpts：按 stepID 归集各步种节选行（572，纯函数）", () => {
  const receipt = (stepID: string, kind: string, extra: Record<string, unknown> = {}) =>
    ({
      ok: true,
      mode: "work",
      step: { step_id: stepID, kind, title: `标题-${stepID}`, state: "active", phase: "", attempt: 0, click_enabled: false },
      ...extra
    }) as never;

  it("knowledge：讲稿首句一行，出题后加题目 prompt 一行", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "teach" }),
      event(2, "question_presented", "s1", T1, { variant: "main", question_id: "q-s1" })
    ]);
    const excerpts = buildDotExcerpts(built.items, {
      receipts: {
        s1: receipt("s1", "knowledge", {
          teach: { materials: [], text: "同音反复：同一个音连续出现，音高保持不变。" },
          payload: {
            question_id: "q-s1",
            knowledge_point: "s1",
            type: "choice_listen",
            prompt: "听听开头四个音：它们的音高有变化吗？",
            options: { A: "四个音都不一样", B: "四个音的音高相同" },
            materials: [],
            answer: "B",
            click_ordinals: [],
            phrase_only: true
          }
        })
      },
      records: [],
      answerHints: {},
      submitted: {},
      versionsStatus: null,
      projectName: "",
      closeSaved: false
    });
    expect(excerpts["node:s1"]).toEqual(["同音反复：同一个音连续出现，音高保持不变。", "听听开头四个音：它们的音高有变化吗？"]);
    expect(excerpts["question:s1"]).toEqual(["听听开头四个音：它们的音高有变化吗？"]);
  });

  it("提交后有选项行（question）；attempt_wrong 用提示 hint；node_done 用步种话术", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s1", T0, { phase: "main" }),
      event(2, "question_presented", "s1", T0, { variant: "main", question_id: "q-s1" }),
      event(3, "attempt_wrong", "s1", T1, { attempt: 1, phase: "main" }),
      event(4, "node_done", "s1", T2, { result: "correct" })
    ]);
    const excerpts = buildDotExcerpts(built.items, {
      receipts: {
        s1: receipt("s1", "knowledge", {
          teach: { materials: [], text: "同音反复讲稿。" },
          payload: {
            question_id: "q-s1",
            knowledge_point: "s1",
            type: "choice_listen",
            prompt: "听听开头四个音：它们的音高有变化吗？",
            options: { A: "四个音都不一样", B: "四个音的音高相同" },
            materials: [],
            answer: "B",
            click_ordinals: [],
            phrase_only: true
          }
        })
      },
      records: [],
      answerHints: { "s1:1": "再听一遍开头四个音：它们的音高相同吗？" },
      submitted: { s1: { key: "B", optionText: "四个音的音高相同" } },
      versionsStatus: null,
      projectName: "",
      closeSaved: false
    });
    expect(excerpts["question:s1"]).toEqual(["听听开头四个音：它们的音高有变化吗？", "已提交：B · 四个音的音高相同"]);
    expect(excerpts["attempt_wrong:s1"]).toEqual(["再听一遍开头四个音：它们的音高相同吗？"]);
    expect(excerpts["node_done:s1"]).toEqual(["答对了，我们继续。"]);
  });

  it("final_versions：单版 YuE2 状态（无偏好行）；closing：工程名与保存状态", () => {
    const built = buildTimeline([
      event(1, "node_entered", "s19", T0, { phase: "versions" }),
      event(2, "node_done", "s19", T1, { result: "passed" }),
      event(3, "node_entered", "s20", T2, { phase: "" })
    ]);
    const excerpts = buildDotExcerpts(built.items, {
      receipts: {
        s19: receipt("s19", "final_versions"),
        s20: receipt("s20", "closing")
      },
      records: [],
      answerHints: {},
      submitted: {},
      versionsStatus: {
        ok: true,
        exists: true,
        ready: true,
        seq: 2,
        fingerprint: "fp-2",
        source_fresh: true,
        version: { state: "ready", non_silent: true, audio_file_path: "D:/e2e-mock/versions/yue2.wav", timbre: { kind: "yue2_generated" } }
      } as never,
      projectName: "我的第一课",
      closeSaved: true
    });
    expect(excerpts["node:s19"]).toEqual(["YuE2 成曲已生成"]);
    expect(excerpts["node:s20"]).toEqual(["我的第一课", "已保存"]);
  });

  it("回退：无回执/无条目步不产节选（只标题）；final 未生成时如实行", () => {
    const built = buildTimeline([event(1, "node_entered", "s9", T0, { phase: "rhythm" })]);
    const excerpts = buildDotExcerpts(built.items, {
      receipts: {},
      records: [],
      answerHints: {},
      submitted: {},
      versionsStatus: null,
      projectName: "",
      closeSaved: false
    });
    expect(excerpts["practice1_form:s9"]).toBeUndefined();
    const builtFinal = buildTimeline([event(1, "node_entered", "s19", T0, { phase: "brief" })]);
    const excerptsFinal = buildDotExcerpts(builtFinal.items, {
      receipts: { s19: receipt("s19", "final_versions") },
      records: [],
      answerHints: {},
      submitted: {},
      versionsStatus: null,
      projectName: "",
      closeSaved: false
    });
    expect(excerptsFinal["node:s19"]).toEqual(["YuE2 成曲尚未生成"]);
  });
});
