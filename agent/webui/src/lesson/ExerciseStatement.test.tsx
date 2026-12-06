// @vitest-environment jsdom
// 556 LESSON-EXERCISE-STATEMENT-1：实践步题面展示组件单测——
//   1. 完整题面：四子块（任务/范围徽标/参照/通过标准）按锚点渲染、逐字一致；
//   2. 缺席/空题面：不渲染（fail-honest）；
//   3. 可选子块缺席：scope/reference 锚点不出现，任务与通过标准仍在；
//   4. 空白 criteria 条目被过滤，不产生空 li。
import { createElement } from "react";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, describe, expect, it } from "vitest";

import { ExerciseStatement } from "./ExerciseStatement";
import type { StepExercise } from "./types";

(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// 夹具类型：criteria 在线上可省（引擎 omitempty），本夹具保证带全量条件
//（交叉类型让用例内的 .criteria 无需空值守卫）。
const fullExercise: StepExercise & { criteria: string[] } = {
  task: "在下面两小节里写一条「自由曲线」的旋律：先把所有音放在同一个音高上写节奏，再拖动改音高，让旋律有升有降。",
  scope: "4/4 拍，第 1–2 小节（共 8 拍）",
  reference: "教材第 29 页编创实践一第一行；本步试听",
  criteria: ["填满 8 拍", "每个音的起点落在八分音符的格子上", "至少 4 个音", "既有上行也有下行"]
};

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
afterEach(() => {
  for (const pair of mounted) {
    act(() => {
      pair.root.unmount();
    });
    pair.container.remove();
  }
  mounted = [];
});

function query(container: HTMLElement, selector: string): Element | null {
  return container.querySelector(selector);
}

describe("ExerciseStatement", () => {
  it("renders the full exercise with all four blocks and anchors", () => {
    const pair = mount(createElement(ExerciseStatement, { exercise: fullExercise }));
    mounted.push(pair);
    const { container } = pair;
    expect(container.querySelector("[data-lesson-exercise]")).not.toBeNull();
    expect(query(container, "[data-lesson-exercise-task]")?.textContent).toBe(fullExercise.task);
    expect(query(container, "[data-lesson-exercise-scope]")?.textContent).toBe(fullExercise.scope);
    expect(query(container, "[data-lesson-exercise-reference]")?.textContent).toBe(`参照：${fullExercise.reference}`);
    const criteria = container.querySelectorAll("[data-lesson-exercise-criterion]");
    expect(criteria.length).toBe(fullExercise.criteria.length);
    criteria.forEach((node, index) => {
      expect(node.textContent).toBe(fullExercise.criteria[index]);
      expect(node.getAttribute("data-lesson-exercise-criterion")).toBe(String(index + 1));
    });
    expect(query(container, "[data-lesson-exercise-criteria]")).not.toBeNull();
    expect(query(container, ".lesson-exercise-badge")?.textContent).toBe("题目");
  });

  it("renders nothing when exercise is absent", () => {
    const pair = mount(createElement(ExerciseStatement, {}));
    mounted.push(pair);
    const { container } = pair;
    expect(container.querySelector("[data-lesson-exercise]")).toBeNull();
    expect(container.childElementCount).toBe(0);
  });

  it("renders nothing when task is blank", () => {
    const pair = mount(createElement(ExerciseStatement, { exercise: { ...fullExercise, task: "   " } }));
    mounted.push(pair);
    const { container } = pair;
    expect(container.querySelector("[data-lesson-exercise]")).toBeNull();
  });

  it("omits optional blocks when scope and reference are missing", () => {
    const pair = mount(
      createElement(ExerciseStatement, { exercise: { task: fullExercise.task, criteria: fullExercise.criteria } })
    );
    mounted.push(pair);
    const { container } = pair;
    expect(query(container, "[data-lesson-exercise-task]")?.textContent).toBe(fullExercise.task);
    expect(query(container, "[data-lesson-exercise-scope]")).toBeNull();
    expect(query(container, "[data-lesson-exercise-reference]")).toBeNull();
    expect(container.querySelectorAll("[data-lesson-exercise-criterion]").length).toBe(fullExercise.criteria.length);
  });

  it("filters blank criteria entries", () => {
    const pair = mount(
      createElement(ExerciseStatement, { exercise: { task: fullExercise.task, criteria: ["填满 8 拍", "  ", "至少 4 个音"] } })
    );
    mounted.push(pair);
    const { container } = pair;
    const criteria = container.querySelectorAll("[data-lesson-exercise-criterion]");
    expect(criteria.length).toBe(2);
    expect(criteria[0].textContent).toBe("填满 8 拍");
    expect(criteria[1].textContent).toBe("至少 4 个音");
  });

  it("renders without the criteria block when criteria is missing", () => {
    const pair = mount(createElement(ExerciseStatement, { exercise: { task: fullExercise.task } }));
    mounted.push(pair);
    const { container } = pair;
    expect(query(container, "[data-lesson-exercise-task]")).not.toBeNull();
    expect(query(container, "[data-lesson-exercise-criteria]")).toBeNull();
  });
});
