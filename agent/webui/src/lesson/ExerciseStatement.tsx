// 556 LESSON-EXERCISE-STATEMENT-1：实践步题面展示组件（纯展示、零推导）。
// 数据源 = 引擎 StepView.exercise（乐局文档 exercise 块：任务说明 / 范围 /
// 参照 / 通过标准）。criteria 与 lessonjudge 硬条件逐条对应，这里只作陈述——
// 判定权威全在服务端，面板不复述判分逻辑。
// 挂载由谱面编辑器线完成（本卡不改 lesson/steps.tsx）；exercise 缺席或 task
// 为空=不渲染（fail-honest，旧文档/非实践步零变化）。

import type { StepExercise } from "./types";

function textOf(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

export function ExerciseStatement({ exercise }: { exercise?: StepExercise | null }) {
  const task = textOf(exercise?.task);
  if (!task) {
    return null;
  }
  const scope = textOf(exercise?.scope);
  const reference = textOf(exercise?.reference);
  const criteria = Array.isArray(exercise?.criteria)
    ? exercise.criteria.map((criterion) => textOf(criterion)).filter((criterion) => criterion !== "")
    : [];
  return (
    <div className="lesson-exercise" data-lesson-exercise>
      <div className="lesson-exercise-head">
        <span className="lesson-exercise-badge">题目</span>
        {scope ? (
          <span className="lesson-exercise-scope" data-lesson-exercise-scope>
            {scope}
          </span>
        ) : null}
      </div>
      <p className="lesson-exercise-task" data-lesson-exercise-task>
        {task}
      </p>
      {reference ? (
        <p className="lesson-exercise-reference" data-lesson-exercise-reference>
          参照：{reference}
        </p>
      ) : null}
      {criteria.length > 0 ? (
        <div className="lesson-exercise-criteria" data-lesson-exercise-criteria>
          <span className="lesson-exercise-criteria-label">通过标准</span>
          <ul className="lesson-exercise-criteria-list">
            {criteria.map((criterion, index) => (
              <li key={index} className="lesson-exercise-criterion" data-lesson-exercise-criterion={index + 1}>
                {criterion}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </div>
  );
}
