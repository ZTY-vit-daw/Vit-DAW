# 558 SCORE-EDITOR-REVEAL-1：编辑器出现时滚入视野 + 对话流尾部净空

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：主管开卡（手测里程碑前真栈 DOM 核对第二轮发现；属 D6-B2 的 S6「编辑器在流内」范畴，由谱面编辑器线做）。
- 验收负责人：lead；真栈复验由 lead 在产品入口刷新后重跑 DOM 核对。
- 优先级 / 依赖：P0（学生点「新建片段」后第一眼就撞上）/ 557。

## 现象（真栈，2026-11-29 21:16，产品入口 main `88e10655e`）

手测包的新副本从 brief 相位走：点「开始作答」→「新建片段」后，编辑器出现在视口底部，只看得到谱表最上一条，其余被底部固定的输入框挡住，页面没有把它滚进可见区域。截图：`coord/runs/HANDTEST-20261129/leadcheck2/04-preview.png`（第一遍）。

对照：核对脚本把编辑器滚进视野后，17 项全过（`coord/runs/HANDTEST-20261129/leadcheck2/report.json`）。所以交互本身没问题，缺的是「出现时让人看见」。

## 目标

1. **编辑器就绪时滚入视野**：内核回读完成、覆盖层可点之后，自动把编辑器滚进可见区域，每次挂载只滚一次（3 秒轮询的重渲染不重复滚）。写入确认框弹出时若不在视野内，同样滚入。
2. **对话流尾部净空**：对话面的滚动容器底部留出固定输入框的高度，使实践卡片（含编辑器）能完整滚到输入框上方。只改对话面；旧面板路径与谱面卡不受影响。
3. **e2e 断言**（practice 旅程，对话面 fallback）：进入实践并建片段后，编辑器覆盖层在视口内、且整体位于底部输入框之上（用真实 boundingBox）。

## 文件域

`agent/webui/src/scoreworkbench/ScoreWorkbenchPanel.tsx`（就绪时滚入视野）、`agent/webui/src/lesson/conversation/LessonConversation.tsx` 与 `conversation.css`（仅底部净空；D6-B2 线的文件，该线当前不在飞）、`agent/webui/src/lesson/steps.tsx`（如确需）、`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。不碰 Go。

## 自动门

- 先红后绿（e2e 的可见性断言要真红：实现前跑出失败并落盘）。
- `agent/webui` 下全 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。

## 停止条件

需要改 Go 或引擎；旧面板路径的既有断言必须改动；滚动行为与 VitShell 宿主的交互无法在零栈确认（如实登记，留真栈窗）。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（同 553–557 线；付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（先快进到 main `67bdac3df`）。**零栈**：无启栈权。

## 回执（执行侧，2026-11-29）

- commit `1f0566a05`（10 文件，+243 / −60）。`ScoreWorkbenchPanel.tsx`：内核回读就绪后 `scrollIntoView({ block: "end" })` 一次（`revealedRef` 防重复，瞬时滚动），确认框弹出时 `nearest`；`scoreworkbench.css`：`scroll-margin-bottom: 96px`；`conversation.css`：`.lesson-conv--fallback { margin-bottom: 144px }`（只加 fallback 变体）；e2e E0 段真实 boundingBox 断言并移除测试侧滚动；`ScoreWorkbenchPanel.tools.test.tsx` 加「只滚一次」用例。
- 真红后绿：红 `red558-e2e-18782.log`（实现前跑，「558 滚入缺失」）→ 绿。过程修正：composer 与滚动容器锚按实际布局取 `[data-project-composer]` / `[data-project-thread]`；center 在内容不足时底边压进输入框 20px → 改 `end` + scroll-margin。
- 门禁：vitest 120 文件 / 1350 测、build、五条 e2e 全 0。

## 验收（lead，2026-11-29 晚窗）

- **PASS，合入 main `085854201`。** 主管在独立只读检出复跑：vitest 120 文件 / 1350 测、build、五条 e2e 全 0（`coord/runs/2026-11-29-gate/verify558_gate.log`）。
- **真栈复核通过（放行核对，第三轮）**：产品入口 `085854201`，手测包新副本从说明相位走完整条，探针侧不滚动——**18 过 / 0 败 / 0 跳过**；编辑器出现时覆盖层在视口内（上 289 / 下 545，视口 721），控制台 0 错误。工件 `coord/runs/HANDTEST-20261129/leadcheck3/`。遗留观感：编辑器滚入后，「说明」输入框与「提交本步」按钮在输入框上方一点，需再滚一下才够得着——留用户手测裁定是否要调。卡归档 done。
