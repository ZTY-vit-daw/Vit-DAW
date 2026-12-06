# 555 SCORE-TOOLS-SUBMIT-1：工具图标化 + 清空 + 选中信息 + 提交即写入并提交

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：同 [553](../done/2026-11-29-553-SCORE-ANSWER-CANVAS-1.md)（交互规则 8、规则 10 的清空、11、12）。
- 验收负责人：lead；手测由用户做。
- 优先级 / 依赖：P0（展前必须）/ 554（已合入）。

## 目标

1. **四个工具**（图标 + 文字，互斥；`data-score-mode={select|note|rest|erase}`，保留既有 `data-score-mode-note`、`data-score-mode-rest`）：
   - 选择：单击选中，拖动移动或改音高，点空白取消选中，不落音。
   - 铅笔：554 的落音行为。
   - 休止：在吸附位置按所选时值写入空位，光标前移。
   - 橡皮：点音符即删；按住拖过连续擦。
2. **「清空」按钮**（`data-score-clear-all`）：确认后清掉片段内全部音符；「放弃修改」可回到内核状态。
3. **选中信息**（`data-score-selection-info`）：「第 N 小节第 X 拍起 · 长 Y 拍 · 音高」。
4. **提交即写入并提交**：面板暴露命令式接口——未修改返回 `clean`；有修改则弹出**既有**确认框（文案「写入内核并提交本步」），确认后写入、等待回读就绪返回 `applied`，取消返回 `canceled`，失败返回 `failed`。`PracticeStep` 的「提交本步」先调它：`clean` / `applied` 才调原提交；`canceled` / `failed` 不提交，并在按钮旁给一行说明（`data-lesson-submit-note`）。保留显式「写入内核」按钮；确认框不得跳过。
5. **编辑器上方一行提示**（`data-lesson-editor-hint`）：「休止符是还没写的时间。选好时值，在谱上点一下就落一个音，落点处的休止会被替换；写错用橡皮擦掉或拖动。」
6. **挂载题面**（556 的展示组件已在 main）：把 `agent/webui/src/lesson/ExerciseStatement.tsx` 挂进 `PracticeStep`，位于编辑器上方、提示行之上；`step.view.exercise` 缺席时不渲染。
7. **测试卫生**：`scoreworkbench/ScoreWorkbenchPanel.test.tsx` 在测试环境拆除后有异步任务触发（`ReferenceError: window is not defined`，React 调度任务；证据见 `coord/runs/2026-11-29-gate/556_vitest.log` 末尾「Unhandled Errors」段）。在该测试文件里等在途异步完成或卸载时清理，不改断言。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（同 553 / 554 线；553 / 554 已合入 main `0e27c9157` / `b173617bc`）。**执行引擎：付费 flash-worker**（免费车道额度已尽）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（先快进到 main `b173617bc`）。**零栈**：无启栈权；e2e 端口只用 18780–18799。

## 文件域

`agent/webui/src/scoreworkbench/**`、`agent/webui/src/lesson/steps.tsx`、`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。不碰 `LessonPanel.tsx`、`lesson.css`（提示行样式写在 `scoreworkbench.css`）。

## 自动门（`agent/webui` 下，全 exit 0）

同 553 的门。新增先红后绿：各工具的落音 / 删除行为；清空；提交流程（mock 内核：先写入后提交的请求顺序；取消不提交；写入失败不提交）；e2e：橡皮删除、清空、带未写入修改提交时先确认后提交。

## 停止条件

需要去掉或绕过写入确认；需要改 Go；既有断言需要弱化。

## 回执（执行侧 scoreedit553 线，付费 flash-worker，2026-11-29）

- commits `98c782529`（18 文件，+1273 / −430）与合入前修正 `a912f9b27`（6 文件）。先 `git merge --ff-only main` 快进到 `db7a17658`。
- `ScoreWorkbenchPanel.tsx`：四工具（选择 / 铅笔 / 休止 / 橡皮，内联 SVG；橡皮 `eraseRef` 接力做拖过连续擦）、清空确认（`data-score-clear-all`、`-clear-confirm`、`-clear-cancel`、`-clear-confirm-apply`）、选中信息、命令式接口 `submitForLesson()`（`clean` / `applied` / `canceled` / `failed`；确认用途 `lesson` 时文案「写入内核并提交本步」，`applied` 等回读就绪）。`lesson/steps.tsx`：「提交本步」先调 `submitForLesson`，`canceled` / `failed` 不提交并出说明（`data-lesson-submit-note`）；题面挂 `PracticeStep` 顶部各相位之前（合入前修正：原先只在编辑相位）；提示行只在编辑相位。
- 测试卫生：`ScoreWorkbenchPanel.test.tsx` 与 `grid.test.tsx` 在 afterEach 内 `act` 卸载全部 root 并等一轮调度；断言零改动；全量 vitest 无 Unhandled Errors。
- 执行侧门禁：vitest 119 文件 / 1346 测、build、五条 e2e 全 0。
- **偏差登记**：单测红跑晚于实现落盘（无 stash / reset 手段），单测的红只覆盖测试口径修正；功能面的红证据是 e2e 题面断言的真红。文件域最小延伸：`e2e/lessonMockScript.mjs`（种题面 + 视图透传一行）。e2e 场景 startAt=practice 直接进 rhythm，brief 相位可见性由单测覆盖。

## 验收（lead，2026-11-29 晚窗）

- **零栈腿 PASS，合入 main `27a58c937`。** 主管审两轮：题面只在编辑相位出现 → 退回改到步面顶部。主管在独立只读检出（`a912f9b27`）复跑：vitest 119 文件 / 1346 测、build、五条 e2e 全 0（`coord/runs/2026-11-29-gate/verify555_gate.log`、`verify555b_gate.log`）。偏差登记在案，不影响验收。
- **真栈（产品入口 `27a58c937`，lead 的 DOM 核对）**：四个工具、提示行、清空、题面在场、提交先确认后取消不提交、console 0 错误均通过；橡皮「点一个删一片」是既有缺陷 [557](../doing/2026-11-29-557-SCORE-LOCAL-ID-1.md)（本地音符编号冲突），另卡修复。卡归档 done。
