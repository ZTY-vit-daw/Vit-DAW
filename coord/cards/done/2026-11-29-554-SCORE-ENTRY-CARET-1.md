# 554 SCORE-ENTRY-CARET-1：落点吸附到位置点 + 光标逐音输入 + 悬停预览 + 时值面板按网格

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：同 [553](../done/2026-11-29-553-SCORE-ANSWER-CANVAS-1.md)（交互规则 4、5、6，以及规则 7 的悬停预览；按下—拖动—松开的提交手势展后做）。
- 执行经过：首任执行者（免费车道 freeflash）在 554 做到一半时因车道额度用尽被中断（**环境中断**，非任务失败）——553 已在断点前提交，554 的半成品（`render.ts`、`ScoreWorkbenchPanel.tsx` 部分改动与两份未入库的新测试）留在 worktree；20:1x 换付费 flash-worker 从断点续做，步骤账沿用 `coord/runs/553-554-SCORE-EDITOR/PROGRESS.md`。
- 验收负责人：lead；手测由用户做。
- 优先级 / 依赖：P0（展前必须）/ 553。

## 背景（基线手测 2026-11-29）

点击按像素换算后四舍五入到十六分（`render.ts` `snapToGrid`），谱面又没有拍线提示，点在 0.25 / 0.75 拍处落的音从半格起、跨拍线，记谱层拆成「附点八分连十六分」，学生以为「选四分却成了附点」；这些音提交后被判不在八分网格。

## 目标

1. **网格由任务声明**：`ScoreWorkbenchPanel` 增 `grid?: "eighth" | "sixteenth"` 入参（缺席 = 现状十六分）。`PracticeStep`（`lesson/steps.tsx`）按步种传：`practice1_*` → eighth；`practice2_*` → sixteenth；`practice3_*` → sixteenth（依据 `internal/lessonjudge` 的网格条件：实践一八分、实践三十六分）。
2. **落点吸附到位置点**：点击命中 Stave 后，在「该小节内、任务网格上的位置点」里取最近的一个（符号起点 ∪ 格点），不再按像素连续换算后四舍五入；小节末尾的格点不可落音；超出片段长度的格点不可落音。状态行显示「第 N 小节第 X 拍」。
3. **时值面板按网格**：八分网格给四分、八分；附点开关只对四分生效（附点四分），八分不可加附点。十六分网格保持现状（四分、附点八分、八分、十六分；附点开关现状）。既有 `data-score-dur` 锚保留。
4. **光标逐音输入**：落音后输入光标移到该音末尾（片段长度内）；画光标线（`data-score-caret`、`data-score-caret-tick`）。铅笔工具下，按回车 / 空格（编辑器获得焦点时）或点「在光标处写一个音」按钮（`data-score-step`），在光标处落一个所选时值的音，音高沿用上一个音（没有则取音高下拉的当前值），光标再前进。放不下（超出答题范围）时拒绝并提示。
5. **悬停预览**：铅笔工具下鼠标在谱表上移动时，显示半透明的预览音符（覆盖层元素，`data-score-preview`，带 tick / 音高 / 时值），位置取吸附结果；移出即隐藏。落音仍是点击即写入。

## 文件域

`agent/webui/src/scoreworkbench/**`（`DERIVATION_RULES.md` 不再改）、`agent/webui/src/lesson/steps.tsx`（仅向 `ScoreWorkbenchPanel` 传 `grid`）、`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。

## 自动门（`agent/webui` 下，全 exit 0）

同 553 的门。新增先红后绿：八分网格下在空小节第一拍中段偏右点击 → 落在第 1 拍或第 1 拍后半拍（不出现 0.25 / 0.75）；回车逐音写入连续相邻；时值面板按网格显隐；e2e 断言 `data-score-model` 里没有起点不在网格上的音；悬停预览在场。

## 停止条件

需要改记谱推导规则；键盘事件与 VitShell 宿主的交互无法在零栈确认（如实登记，留真栈窗）；既有断言需要弱化。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（同 553 线；首任免费车道 freeflash，续任付费 flash-worker；PC）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`；基线 main `a39b5df6a`。零栈。

## 回执（执行侧，2026-11-29；步骤账 `coord/runs/553-554-SCORE-EDITOR/PROGRESS.md`）

- commit `972ba6cde`（16 文件，+1217 / −43）：`render.ts`（`gridAnchors` 构建修正、`nearestGridAnchor`、`hitTest` 改按位置点吸附，位置点缺席时回退旧换算）、`ScoreWorkbenchPanel.tsx`（`grid` 入参、时值面板按网格、附点限制、光标与逐音输入、悬停预览、小节与拍的读数）、`scoreworkbench.css`；新测试 `render.grid.test.ts`、`ScoreWorkbenchPanel.grid.test.tsx`；`lesson/steps.tsx` 仅传 `grid`（`practice1_*` → eighth）；practice e2e 加 G 段。
- 对首任半成品的处置：沿用渲染层的网格步进 / 位置点 / 吸附骨架与面板的 grid / caret / preview 状态；改写 `gridAnchors` 构建循环（原实现把奇数 tick 以 x=0 混入）；补齐时值面板、附点限制、逐音输入与预览；修两处测试半成品缺陷，断言未弱化。
- 过程中修掉两个真问题：`steps.tsx` 括号内的 JSX 注释容器导致 esbuild 收集失败；混合时值内容下 GhostNote 位置点同 x，最近位置点并列时须取靠右者。
- 执行侧门禁：vitest 116 文件 / 1322 测、build、五条 e2e 全 0。新增锚点：`data-score-caret`、`-caret-tick`、`data-score-step`、`data-score-preview`（及 tick / pitch / duration）。

## 验收（lead，2026-11-29 晚窗）

- **零栈腿 PASS，合入 main `b173617bc`。** 主管在独立只读检出（`972ba6cde`）复跑：vitest 116 文件 / 1322 测、build、五条 e2e 全 0（`coord/runs/2026-11-29-gate/verify554_gate.log`；journey 13 章节亦过）。抽审：`steps.tsx` 只传 `grid`；吸附取最近位置点、并列取靠右；时值面板在八分网格下只给四分与八分。
- **未做**：真栈呈现与 VitShell 宿主键盘事件留手测窗；按下—拖动—松开手势展后。卡归档 done。
