# 534-D6B1：实践步接缝消除（嵌入面板，无 chrome）

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 晚。依据 [D6 转正裁定](../decisions/2026-11-27-d6-pre-exhibition-correction.md) 与 D6-A 验收记录（[done 卡](2026-11-27-534-D6A-LESSON-CONVERSATION.md)）。
- 派发确认：用户 2026-11-27 18:41「继续工作」。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 2–3 小时（22:30 止损）/ 依赖 D6-A 已合入（`8e5525bb`）。
- 目标：当前步是 `practice` / `final` / `closing` 时，**对话时间轴继续可见**，现有 `LessonPanel` 以「无壳」形态接在流尾继续，不再出现「这一步回到课程面板继续」的接缝提示与面板标题/入口卡/步骤导航。

## 一、范围

1. `LessonPanel` 增 `chrome?: "full" | "none"`（默认 `"full"`）：`none` 只渲染当前步正文与该步动作（实践编辑器/成曲卡/收局摘要），隐藏面板标题、门/入口卡、步骤导航、面板级提示；引擎与状态逻辑零改动。
2. `LessonConversation` 的 fallback 分支改为：保留时间轴与圆点列 + 在流尾渲染 `<LessonPanel chrome="none">`；删除 `lesson-conv-fallback-note` 的可见文案（可保留 `data-lesson-conv-phase="fallback"` 供断言）。
3. 不改变谁写课程状态：非 opening/knowledge 步仍由 `LessonPanel` 驱动（D6-A 已确认对话面在这些步不调 E2 work）；对话面只保留只读轮询。
4. 不做：把练习步搬成时间轴节点、默认开开关、成曲/收局的时间轴回溯——留 D6-B2。

## 二、文件域

- `agent/webui/src/lesson/LessonPanel.tsx`（仅 chrome 分支与渲染裁剪）。
- `agent/webui/src/lesson/lesson.css`（新增 `--embedded` 作用域样式，默认路径不命中）。
- `agent/webui/src/lesson/conversation/LessonConversation.tsx`（fallback 分支）。
- `agent/webui/e2e/lesson-conversation*.e2e.mjs` + `lessonMockScript.mjs` / `mockAgentServer.mjs`（只加新场景/分支，既有场景断言零改动）。
- 工件：`coord/runs/534-D6B1-CONV/`。
- 越域（Go/引擎/判分/默认开）先停卡上报。

## 三、验收

在 `agent/webui/`：

1. `npm run test` exit 0（新增：chrome 默认 full 渲染不变；none 隐藏标题/导航；fallback 分支渲染时间轴 + 嵌入面板）。
2. `npm run build` exit 0。
3. `node e2e/lesson-journey.e2e.mjs` exit 0（面板路径零改动）。
4. 新 e2e 场景（可单文件）：种入一个「当前步=practice」的会话状态 + `lessonSurface=conversation`，断言：
   - `[data-lesson-conv-phase="fallback"]` 存在；
   - 无「回到课程面板」可见文案；
   - 时间轴节点仍在 DOM（`[data-lesson-conv-node]` ≥ 1）；
   - 面板标题/入口卡/步骤导航不在 DOM；
   - 实践编辑器可见且可提交（用 mock 回执）。
   - 截图 `practice-embedded.png`。
5. 命令、退出码、HEAD、diff 摘要写 `coord/runs/534-D6B1-CONV/RUN.md`。

## 四、停止条件

- 需要改引擎/判分/课程状态写入方；
- `chrome="none"` 导致既有面板测试必须弱化（不得弱化，停下上报）；
- 22:30 未到「截图 + 四条断言」：交已完成的 chrome 分支与测试，接缝集成留 D6-B2。

## 五、执行回执（lessonembed，2026-11-27 18:4x–18:5x）

- `LessonPanel` 加 `chrome?:"full"|"none"`（默认 full；none 隐藏标题/入口卡/步骤导航/面板级提示，只留当前步正文+动作+必要错误；嵌入形态身份就绪即自动 E13→E1→E2，引擎/状态逻辑零改动）。
- `LessonConversation` fallback 改为「时间轴+圆点列保留，流尾 `<LessonPanel chrome="none">`」，删可见接缝文案；`data-lesson-conv-phase="fallback"` / `-fallback-step` 保留。
- `lesson.css` 加 `--embedded` 作用域；新增 6 例单测；mock 加 `startAt:"practice"`；新 e2e `lesson-conversation-practice.e2e.mjs`。
- 四门 exit 0：test 109 files/1234、build、lesson-journey 13 章节、practice e2e 五断言；另跑 D6-A 会话面 e2e 回归 exit 0。
- 边界：e2e 只覆盖 practice1_form/rhythm；final_versions/closing 同走 chrome=none 但无截图；嵌入形态无快照回看/摘要入口。

## 六、验收（lead，2026-11-27 18:52）PASS

- 提交：`5af1f9155` → 合入 main `0ee015665`（merge --no-ff）。
- 主管复跑（worktree 终态）：test 1234/1234、build、lesson-journey、lesson-conversation（D6-A 回归）、lesson-conversation-practice 全 exit 0；截图见 [practice-embedded.png](../../runs/534-D6B1-CONV/practice-embedded.png)。
- 默认路径亲核：`chrome` 默认 `"full"`；所有嵌入分支都是 `embedded ? ... : null` 或等价守卫，`LessonPanel` 默认 DOM 与合入前一致；journey e2e 13 章节零改动通过。
- 状态写入方不变：practice/final/closing 仍由面板驱动；对话面在 fallback 相位只读轮询。
- 未覆盖（D6-B2）：final/closing 的嵌入截图与 e2e；快照回看/摘要入口；默认开开关；真栈证据。
- 观察（不阻塞）：`node_done` 反馈文案固定为「答对了，我们继续。」，连续知识点会重复；D6-B2 视觉/文案收口时一并处理。
