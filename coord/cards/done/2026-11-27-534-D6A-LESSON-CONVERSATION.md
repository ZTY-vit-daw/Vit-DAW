# 534-D6A：乐局对话化 · 架构与首段（4 节点纵切）

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 晚。依据 [用户更正](../decisions/2026-11-27-d6-pre-exhibition-correction.md) 与 [D6 修改稿](../transfer/2026-11-27-534-d6-legame-conversation-draft.md)。
- 派发确认：用户 2026-11-27 18:17 同意「今晚 D6-A + AB 并行」。
- 验收负责人：lead；用户看可点的样。
- 优先级 / 预估 / 依赖：P0 / 3–3.5 小时（硬止损 22:30）/ 无产品依赖；零栈。
- 目标：在**真实 webui** 里长出「课程内容在对话流中」的第二种呈现面，先覆盖 `opening` 与 `knowledge` 两类步（开场→同音反复→测验→级进），带开关、旧面板不动、其余步种回退旧面板。

## 一、必须守住的红线

1. **零 Go 改动**；不改 `lessonrun`、不改判分、不改 `LessonPanel.tsx` 的引擎与状态逻辑。
2. **既有测试不得弱化**：`agent/webui` 的 vitest 全量、`npm run build`、`node e2e/lesson-journey.e2e.mjs`（开关关闭时）必须 exit 0。
3. **DOM 锚点**：复用 `steps.tsx` / `questions.tsx` 时，`data-lesson-*` 系列锚点原样保留；新面自己的锚点用 `data-lesson-conv-*`。
4. **开关默认关**：`?lessonSurface=conversation` 或 `localStorage["vit.lessonSurface"]="conversation"` 才启用；默认路径逐字节维持现状。
5. 只写下列文件域；越域先停卡上报。

## 二、文件域

- 新增 `agent/webui/src/lesson/conversation/`：`timeline.ts`、`timeline.test.ts`、`LessonConversation.tsx`、`LessonConversation.test.tsx`、`LessonDotRail.tsx`、`LessonDotRail.test.tsx`、`conversation.css`。
- 改动（最小）：`agent/webui/src/project/ProjectSurface.tsx` — 只在 `LessonDocumentGate` 的 bound 分支里按开关选面（约 1 处 JSX 与 1 个 `useMemo`）；`ProjectSurface.tsx` 的其余逻辑不动。
- 新增 `agent/webui/e2e/lesson-conversation.e2e.mjs`；必要时只在 `agent/webui/e2e/mockAgentServer.mjs` / `lessonMockScript.mjs` 加**新场景分支**（不改既有场景的断言）。
- 运行工件：`coord/runs/534-D6A-CONV/`（截图、命令、退出码、diff 摘要）。

## 三、数据与投影（只读权威）

- **时间轴权威 = `/agent/lesson/state` 的 `state.events`**（`LessonEvent{seq, kind, step_id, at, detail}`）。节点边界用 `node_entered`（`detail.phase` 给首相），开场用 `lesson_started`，出题用 `question_presented`，判错用 `attempt_wrong`，完成用 `node_done`。未知 `kind` 一律忽略并计数（fail-open 展示、fail-honest 记录），不得猜。
- **节点内容** = `enter_step` 回执的 `step`（含 `title` / `kind` / `phase` / `teach`）。当前节点=实时回执；**过去节点 = `enter_step(step_id, "review")` 只读回执**，按 `step_id` 缓存（内存 + `sessionStorage`，键含 `project_uuid`+`lesson_id`；重载可重建）。
- **消息** = `ProjectSurface` 的 `thread` 里 `kind==="message"` 的项。消息目前无时间戳：本卡允许在 reducer 侧给 message 项补 `at: number`（`Date.now()`），只在 `projectData.ts` 已有事件分支加字段，不改事件语义。
- **合并规则**：按 `at` 升序；同毫秒时节点在消息前；无 `at` 的消息按到达序追加在末尾。重载后消息可能不存在（本 surface 的 thread 是会话内的）——**这是本轮如实边界**：重载只需保证节点与已发材料按 `state.events` 重建、无重复控件；消息缺失在回执里明说，不得用 YAML 补造消息。
- **进度权威**：当前节点 = `state.steps` 里 `state==="active"` 的步（无 active 时取第一个非 done）；圆点的「当前进度」只看这个，不看 UI 本地状态。

## 四、界面与交互（首段）

1. 消息流内按时间显示：开场节点（Vit 开场话 + 「开始」按钮）→ 同音反复节点（讲稿正文/要点/谱例/试听 + 追问消息）→ 测验（题目控件，提交后反馈消息）→ 级进（引擎 `node_entered` 后才出现）。
2. **渐进披露**：只渲染 `state.events` 里已发生的节点与当前节点。不显示未来标题、灰色占位、总步数、步骤列表。
3. **纯圆点列**：贴消息流一侧。小实心点=普通对话位置；大点=关键节点（`node_entered`）；空心圆=测验（`question_presented`）；绿色实心=当前进度；外圈=学生正在回看的位置。点圆点滚动到对应消息；点当前进度圆点回到最新。每个点是 `<button>`，带 `aria-label`（如「知识点 2：级进」仅在 aria 中出现），常态不显示文字。
4. **回看只读**：回看旧节点时讲稿/谱例/试听可重放，已提交题目只读显示当时结果；不写课程状态、不重新判分、不推进。
5. **对话动作**：本段内学生可直接在输入框追问（走现有 `send()`），Vit 的回复照常进 thread；出题只由现有「开始测验」动作 + `enter_step`/`continue` 触发，UI 不自行造题。
6. 非 `opening`/`knowledge` 的当前步（practice/final/closing）：**回退渲染现有 `LessonPanel`**（同一 gate 内切换），并在回执记录这个接缝。

## 五、验收（全部要退出码）

在 `agent/webui/`：

1. `npm ci`（worktree 首次）→ `npm run test` exit 0（含新单测：时间轴合并 6 例、圆点状态 4 例、渐进披露 3 例、只读回看 2 例）。
2. `npm run build` exit 0。
3. `node e2e/lesson-journey.e2e.mjs` exit 0（开关关闭，既有断言零改动）。
4. `node e2e/lesson-conversation.e2e.mjs` exit 0，至少断言：
   - 初始只有开场点，DOM 无未来标题/占位/总步数；
   - 追问两轮期间 `[data-lesson-question]` 计数为 0；
   - 学生点「开始测验」后，`[data-lesson-question]` 恰好 1 个；
   - 提交后反馈消息出现在同一流内，且旧题变为只读（`data-lesson-conv-readonly`）；
   - `级进` 在引擎回执后才出现，`[data-lesson-conv-node="s2"]` 恰好 1 个；
   - 回看 s1 时 `[data-lesson-conv-review]` 存在且当前进度点仍在 s2；刷新后无重复控件。
5. 截图存 `coord/runs/534-D6A-CONV/`：初始、追问、出题、判分反馈、回看、级进，共 6 张；`RUN.md` 记命令、退出码、HEAD、文件 diff 摘要。

## 六、停止条件

- 需要改 Go/引擎/判分，或需要新持久化字段；
- 既有测试必须改写期望才能过（不得弱化，停下上报）；
- e2e 装置两次修不好：降级为组件测试 + 截图，并如实声明 e2e 缺口，不占用整晚；
- 22:30 未达到「6 张截图可点」：砍到「开场 + 同音反复 + 测验」3 节点，级进留 D6-B。

## 七、回执

≤15 行：worktree/分支、领取基线、改了什么、四门命令与退出码、截图路径、未覆盖边界（重载消息、接缝、review 只读性的实测结论）。

## 八、执行回执（lessonconv，2026-11-27 18:22–18:37）

- worktree `D:/Vit_DAW_wt_d6conv` @ `pc-d6-conversation`，领取基线 `94fe0fc6`，`git status` 空。
- 新增 `agent/webui/src/lesson/conversation/`（timeline/LessonConversation/LessonDotRail/css + 3 测试 29 例）；`ProjectSurface` 只加 gate 选面与 thread prop；`projectData` message 补 `at`；`steps.tsx` 只加 `variant="conversation"`；e2e 新脚本 + mock 新场景（既有场景零改动）。
- 四门：test 0（109/1228）、build 0、lesson-journey 0（13 章节）、lesson-conversation 0（六断言，console.error=0）。
- 截图 6 张 + `RUN.md`（含 3 次失败迭代原文）。
- 边界：重载不重建会话消息；过去 knowledge 步 teach 依赖会话缓存；practice/final/closing 回退面板（接缝）；mock DOM 证据。

## 九、验收（lead，2026-11-27 18:38）PASS

- 提交：实现 `db25ef69`；合入 main `8e5525bb`（merge --no-ff）。
- 主管亲核：文件域与卡一致；默认（开关关）仍挂 `LessonPanel`，旧面板分支零改动（`steps.tsx` 仅加 variant，默认值 panel）；零 Go/引擎/判分改动；`data-lesson-*` 锚点保留。
- 四门复跑：`npm run test` 首次 exit 1 为**环境**（与执行侧收尾测试并发，`scoreworkbench/cursor.test.ts` 报 jsdom canvas not implemented），隔离单跑与无并发整包复跑均 exit 0（109 files/1228 tests）；build 0；lesson-journey 0；lesson-conversation 0。摘要见 [FINAL-GATES](../../runs/534-D6A-CONV/FINAL-GATES.md)。
- 呈现退回改毕（3 处）：试听标题去掉资产 ID；缺素材改「这段试听暂时不可用」；fallback 提示去掉 step_id。
- 只读回看：e2e 在回看前后比对 `/agent/lesson/state` 的 steps 逐字节一致、零 submit/continue；真实引擎侧留真栈复核。
- 未覆盖边界（承接执行回执，不夸大）：重载不重建会话消息；过去 knowledge 步 teach 依赖会话缓存；practice/final/closing 回退面板的接缝；本卡只有 mock DOM 证据。
- 开关：`?lessonSurface=conversation` 或 `localStorage["vit.lessonSurface"]="conversation"`；默认旧面板。
- 下一步：D6-B（实践/成曲/收局迁入、接缝消除、默认开、真栈证据）。
