# 571 LESSON-CONV-REVEAL-CURRENT-1：重新进入工程时对话流滚到当前步

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（用户手测回执第 7 点）
- 派发确认：用户 2026-11-30 手测回执——「重新进入工程可以直接切到当前进度，这是大部分主流 agent 产品流行的交互逻辑」；[裁定记录](../../decisions/2026-11-30-handtest-feedback-evening.md) §7。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P1 / 无。对话面产线 `legamepersona537`。

## 现象

打开停在成曲相位的工程，对话流停在顶部的历史，要自己往下滚才看到成曲卡（lead 真栈截图 `coord/runs/HANDTEST-20261130/final-closing/01-final-versions.png`；DOM 断言都过，只是不在视口内）。实践步已有 558「编辑器就绪时滚入视野」，其它步种没有对应动作。

## 目标

1. 对话面在打开或刷新后**首次就绪**时（ready 相位、当前步节点或步卡已渲染），把当前步滚入视野，靠底对齐——像聊天窗口那样最新在底部。
2. 之后不因 3 秒轮询的重渲染再滚动；用户已手动滚动过就不再抢。
3. 实践步沿用 558 的编辑器滚入，不重复滚、不互相抢。
4. 回看（点圆点跳到某条消息）的语义不变。

## 文件域

`agent/webui/src/lesson/conversation/LessonConversation.tsx` 及测试；`agent/webui/e2e/lesson-conversation-layout.e2e.mjs`（加断言）或相应 conversation e2e。不碰 mock 脚本、`lesson/steps.tsx`、`scoreworkbench/**`、实践 e2e、Go。

## 自动门

- 先红后绿，留日志：打开停在收局相位的场景，收局卡在首屏视口内（boundingBox 在视口内且靠底）；再触发几次轮询，滚动位置不变；成曲、赏析两个场景同样。
- `npm run test`；`npm run build`；五条乐局 e2e（18786–18790）与 layout e2e（18796）全部 exit 0。

## 真栈验收（lead）

打开停在成曲相位的包 B 副本，首屏即见成曲卡。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`legamepersona537`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_d6b2`；分支 `pc-534-d6b-full`（快进到 main `8e4cefd39` 之后）。零栈；e2e 只用 18786–18790，layout e2e 用 18796。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537）：commit `14450864c`。对话面首次就绪（当前步回执已到）时把当前步节点滚到靠底：0 / 250 / 500 / 900 / 1400ms 校正序列 + resize 防抖再校正；wheel / touch 手势或贴底逻辑发生即让位；终态锚 `data-lesson-conv-revealed`。实测修正三项：`scrollIntoView` 被溢出中间层劫持 → 改显式 `host.scrollTo`；单次对齐被回执撑高内容推出视口 → 改校正序列；effect cleanup 杀在途链 → 链自终止。先红后绿（3 红）。执行侧门禁 vitest 1364 测、build、五条 e2e + layout e2e 全 0。
- **验收（lead）：零栈腿 PASS，合入 main `dbf91a480`**。主管复跑 vitest 124 文件、build、五条 e2e 与 layout e2e 全 0（`coord/runs/2026-11-30-gate/conv571.log`、`conv571.layout-e2e.log`）；layout e2e 截图里成曲卡在视口内靠底。
- **未做：真栈**——打开停在成曲相位的包 B 副本，首屏即见成曲卡。留下一栈窗。

## 真栈验收（2026-11-30 21:2x，lead；产品入口 main `f54b4781a`）

- 装置 `-StopBeforeClose` 出的包（成曲 versions 相位）的副本：打开后首屏即见成曲两版卡——卡 top 426 / bottom 644，容器 bottom 644，靠底差 0px；`data-lesson-conv-revealed=true`；console 0 错误。脚本 `coord/runs/HANDTEST-20261130/reveal-571-check.cjs`，日志 `reveal571.log`，截图 `reveal571/01-open-final.png`。**PASS，收口。**
