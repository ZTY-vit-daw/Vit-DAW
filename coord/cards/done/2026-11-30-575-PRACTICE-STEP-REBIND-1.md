# 575 PRACTICE-STEP-REBIND-1：进入下一道子题时，编辑器仍绑在上一题的片段

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（用户第二轮手测回执第 3 点）
- 派发确认：主管开卡——用户原话「好像又出现了下一题没刷新小节题目的 bug」；lead 读现场确认。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P0（实践一四道子题只有第一道能在同一次会话里做对）/ 562、560（已合入）。

## 现象（用户现场，产品入口 main `6d78ad58e`，22:13 进入第四道）

用户做完第三道「平缓进行」（s15）进入第四道「跌宕起伏」（s16，第 7–8 小节）后，编辑器里显示的还是第三道的片段与音符，小节号从片段自己起的 1、2，与题面的「第 7–8 小节」对不上。

lead 只读现场（`/agent/lesson/state`、`/agent/lesson/answer_clip`、`/agent/ui/state`）：当前步 s16、rhythm 相位；内核答题一轨有三个片段（1019 第 1–8 拍、1020 第 9–16 拍、1021 第 17–24 拍）；`answer_clip` 对 s16（窗口 25–32 拍）如实返回 `found:false`。第四道正确的显示应是「新建片段（第 25–32 拍）」占位。在第四道里写音，改的是第三道的答案，判分窗口里始终是空的。

## 根因（lead 读码）

`LessonPanel.tsx:603` 挂载 `<PracticeStep step={step} … />` 时没有 key。步号变化时 React 复用同一个组件实例，`target`（已绑到上一题的片段）、`answerClip` 等状态原样保留。562 加的查询 effect 以 `target` 已存在为由直接返回，560 的按窗口选片段也只在没有目标时生效。

这是 560 的同类问题换了一条触发路径：560 修的是「首次挂载时取首个片段」，没覆盖「同一实例跨步复用」。lead 之前的真栈核对都止于单步之内，没有在通过后检查下一道的绑定。

## 目标

1. 进入下一道实践子题（或回看 / 重做另一道实践步）时，编辑器必须按**新一步**的窗口重新绑定：有本题片段就绑它，没有就出占位与「新建片段（第 w0–w1 拍）」。
2. 上一题的本地编辑缓冲、选中、撤销栈、提交说明不得带进下一题。
3. 做法（二选一，实现者验证后定并说明）：挂载处按步号设 `key`（每步重新挂载，状态自然清零；注意 558 的滚入视野、561 的时值保留按 clipID 存放，重挂后应照常工作），或在步号变化时显式清空绑定与相关状态。回看 / 重做同一道步时保持现有语义。
4. 编辑器里的小节号应与题面一致（题面说第 7–8 小节，谱面就是 7、8），做法自定：显示时加上窗口起点所在小节的偏移，或在编辑器标题处写明「第 N–M 小节」。不得改动内核片段里的数据。

## 文件域

`agent/webui/src/lesson/{LessonPanel.tsx, steps.tsx}` 及测试；`agent/webui/src/scoreworkbench/{ScoreWorkbenchPanel.tsx}` 仅限小节号显示；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。

## 自动门

- 先红后绿，留日志：在同一挂载的步面里，从「窗口 A 有片段」的步切到「窗口 B 无片段」的步 → 出现占位、`data-score-clip-id` 不再是 A 的片段、缓冲为空；切到「窗口 C 有片段」的步 → 绑到 C 的片段；小节号显示与窗口一致。
- `agent/webui` 下全部 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。
- **真栈验收（lead，放行条件）**：第二道做完进入第三道 → 编辑器显示第三道的占位（不是第二道的片段）；重进同理。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（快进到 main 最新）。零栈；e2e 只用 18781–18785。与 [576](2026-11-30-576-SCORE-LAST-SLOT-BARLINE-1.md) 同批，两个 commit，先做本卡。

## 回执与验收（2026-11-30 深夜）

- 执行回执（scoreedit553）：commit `9672bf033`。双保险：`LessonPanel` 挂载 `<PracticeStep key={step.view.step_id}>` 并跨步清空说明 / 技法输入；`PracticeStep` 内按步号防御性清空 `target` / `answerClip` / 提交说明等并拦截过期异步回执；`ScoreWorkbenchPanel` 的 key 改为「步号:片段号」；计算 `measureNumberOffset` 让谱面小节号与状态行的拍位读数按窗口起点偏移（不改 `render.ts` 与内核数据）。先红后绿（3 红）。执行侧门禁 vitest 1441 测、build、五条 e2e 全 0。
- **零栈验收（lead）：PASS，合入 main `f1211fb45`**（主管复跑 vitest 132 文件、build、五条 e2e 全 0，`coord/runs/2026-11-30-gate/editor-r4.log`）。
- **真栈验收（lead，产品入口 `f1211fb45`）：PASS**——第二道谱面小节号显示 3、4；写满 8 拍通过后课自动前进到第三道，点「开始作答」编辑器出占位与「新建片段（第 16–24 拍）」，没有带第二道的片段（`coord/runs/HANDTEST-20261130/round5-*.log`、`round5-step3-placeholder.png`）。
- 顺带发现（并入 [563](../todo/2026-11-29-563-LESSON-EDITOR-HYGIENE-1.md) 第 1 项）：占位与新建按钮写「第 16–24 拍」，是从 0 起数的拍序号；题面写「第 5–6 小节」，按音乐习惯第 5 小节第一拍是第 17 拍。两处数法差 1，宜统一成从 1 起数并写成「本题的第 17–24 拍（第 5–6 小节）」。
- 关联：同版回归脚本 B3 一次未过（见栈台账），与本卡无证据关联，待栈空复跑。
