# 576 SCORE-LAST-SLOT-BARLINE-1：落在每小节最后一拍的音符压在小节线上

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（用户第二轮手测回执第 2 点）
- 派发确认：用户原话「音符超出了小节线」；lead 读码确认。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P1 / 565 返修二、返修三（已合入）。

## 现象

落在每小节最后一拍（最后一格）的音符，音符头压在小节线上，右半个在小节线外。

## 根因（lead 读码）

`render.ts` 的槽位公式（565 返修二）：`slotSpan = (barline − NOTEHEAD_CENTER_OFFSET_PX − staffConst) × spanTicks / relMax`，`slotX(rel) = staffConst + rel / spanTicks × slotSpan`。最后一个格点 `slotX(relMax) = barline − 5.9`，这是音符头的**左缘**；音符头宽 11.8px，于是中心正好落在小节线上。返修二把 5.9 当成了「半符头留边」，实际留的是左缘到小节线的距离。

## 目标

1. 每小节最后一个格点上的音符，音符头右缘与下一小节线之间留出清楚可见的间距（建议 ≥ 6px，以实测为准），任何时值的音符（含附点、符杠、符尾）都不得越过小节线。
2. 固定间距的其余性质不变：位置点只由 tick 决定、两份不同内容的渲染位置点逐像素相等、虚影中心 = 落下音符头中心。
3. 顺带核对每行第一个格点与谱头（谱号 / 拍号）之间的间距，不得贴在一起（以实测为准，写进注释）。

## 文件域

`agent/webui/src/scoreworkbench/render.ts` 及测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。

## 自动门

- 先红后绿，留日志：在每小节最后一格落一个四分 → 音符头右缘 < 小节线 x − 间距；八分、附点四分各一例；位置点稳定与虚影 = 字形的既有断言不得弱化（期望值按新间距更新并在回执列出）。
- `agent/webui` 下全部 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（付费 flash-worker）。零栈；e2e 只用 18781–18785。与 [575](2026-11-30-575-PRACTICE-STEP-REBIND-1.md) 同批，排在 575 之后，一个 commit。

## 回执与验收（2026-11-30 深夜）

- 执行回执（scoreedit553）：commit `b05cc255c`。实测常量 `BARLINE_RIGHT_MARGIN_PX = 26`（末格符头右缘距小节线 13px，含符尾 / 附点余量）与 `FIRST_SLOT_LEFT_PADDING_PX = 12`（首格与谱头间距约 10px）；固定间距纯公式不变。先红后绿（2 红）；一条既有断言按新常量加强（未弱化）。执行侧门禁 vitest 1443 测、build、五条 e2e 全 0。
- **零栈验收（lead）：PASS，合入 main `f1211fb45`**；主管复跑全 0，e2e L6 段实测末格符头距小节线 13.0px。
- **真栈验收（lead，产品入口 `f1211fb45`）：PASS**——两小节末格各落一个八分，音符头右缘距小节线 **14.2px**，小节线清楚可见（`coord/runs/HANDTEST-20261130/round5-lastslot2/last-slot.png`）。565 的 5 次虚影在本卡新常量下仍为 0.00–0.01px。
