# 573 SCORE-TOOLBAR-FOCUS-1：点过工具栏按钮后，回车 / 空格 / Ctrl+Z 到不了编辑器

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（lead 真栈核对 564 / 569 / 570 时发现）
- 派发确认：主管开卡——564 的键盘手势（回车、空格、撤销）必须可用；用户 11-30 裁定「逐音输入是写节奏的主路径」。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P0 / 564（已合入 main `f54b4781a`）。

## 现象（真栈，产品入口 main `f54b4781a`）

探针 `coord/runs/HANDTEST-20261130/probe-focus.log`：

| 操作 | 焦点在哪 | 结果 |
|---|---|---|
| 点「四分」后按回车 | 时值按钮 | 不写音 |
| 点谱面后按回车 | 编辑器根 | 写音 |
| 再点「四分」后按回车 / 空格 | 时值按钮 | 都不生效 |

即：点过工具栏上的任何按钮（时值、工具、附点）之后，回车、空格、`Ctrl+Z` 都到不了编辑器；要再点一下谱面才行，而点谱面空白处本身会落音。lead 之前的核对脚本每次按键前手动把焦点放回编辑器，把这个坑盖住了。

## 根因

`onRootKeyDown` 只在事件目标是编辑器根时接管（554 的设计：焦点在工具栏按钮 / 输入框上时保留原生激活语义）。按钮被鼠标点击后拿走焦点，按键全部落在按钮上（回车 / 空格 = 再次激活按钮）。

## 目标

1. **鼠标点击工具栏按钮不把焦点从编辑器拿走**（时值、工具、附点、拆分、清空、在光标处写一个音等）：点击前焦点在编辑器根则保持；不在则点击后把焦点交给编辑器根。键盘用户用 Tab 选中按钮再按回车 / 空格激活的原生语义保留。
2. 结果：写一个音 → 点「八分」→ 按回车 → 新音是八分；用橡皮删一个音 → 按 `Ctrl+Z` → 恢复；点「附点」→ 按空格 → 光标前进。
3. 下拉与文本输入（音高下拉、说明框）有焦点时不劫持按键（现状不变）。

## 文件域

`agent/webui/src/scoreworkbench/ScoreWorkbenchPanel.tsx` 及测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。

## 自动门

- 先红后绿，红日志先落盘：点击时值按钮后按回车 → 落音；点击橡皮删除后按 `Ctrl+Z` → 恢复；点击附点后按空格 → 光标前进。**测试里不得手动把焦点放到编辑器根**（之前的 e2e 正是这样绕过去的，要把那些手动 focus 去掉，改为真实点击序列）。
- `agent/webui` 下全部 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。
- 真栈验收（lead）：同上三步。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（快进到 main 最新）。零栈；e2e 只用 18781–18785。

## 零栈验收与真栈发现（2026-11-30 21:2x）

- 执行回执：commit `8d43c674c`。工具栏 fieldset 级 `onMouseDown` 守卫阻断鼠标点击的焦点转移（select / input / textarea 不拦，键盘 Tab 激活保留）；点击前焦点不在编辑器内则点击后交回编辑器根；单测的按键助手改为走 `document.activeElement` 的真实焦点链。先红后绿（3 例中 2 例真红）。执行侧门禁 vitest 1420 测、build、五条 e2e 全 0。
- **lead 真栈发现 P0（随 573 派回修正）**：564 在覆盖层 pointerdown 里调用 `focus()` 让编辑器根获得焦点，默认行为会把元素滚进可视区。实测：进入实践步 → 新建片段 → 编辑器滚入视野（svg y = 289）→ 悬停虚影在 D5 线（y = 342.78）→ 点下去，scrollTop 6392 → 6461（内容高度不变），谱面上移 69px，落下的音是 D3（pitch 50），低 15 个音级；之后正常。即**每道子题的第一次点击音高必错**。证据 `coord/runs/HANDTEST-20261130/probe-first-session.log`。
- 修正要求：所有程序化 focus 一律 `focus({ preventScroll: true })`；回归断言「第一次点击后 scrollTop 不变、落音 pitch = 虚影 pitch」。

## 零栈验收（2026-11-30 21:3x）

- **PASS，合入 main `6cbb21ce8`**：主管复跑 vitest 131 文件、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/573.log`）。抽审：工具栏 fieldset 的 `onMouseDown` 对非 select / input / textarea 目标 `preventDefault()` 阻断焦点转移；点击前焦点不在编辑器内则交回编辑器根（此处与覆盖层 pointerdown 的 `focus()` 都还缺 `preventScroll`，由「573 修正」补）。
- 待办：「573 修正」与 565 返修二同批在飞；合入后 lead 真栈复验「点时值按钮后回车落音」「橡皮删除后 Ctrl+Z 恢复」「第一次点击谱面不改滚动位置、音高 = 虚影」。

## 真栈验收（2026-11-30 22:0x，产品入口 main `6d78ad58e`）：PASS

- 「573 修正」commit `802c963f5`：覆盖层 pointerdown 与工具栏交回焦点两处改为 `focus({ preventScroll: true })`；e2e F 段断言「点击谱面前后滚动容器 scrollTop 不变、落音 pitch = 指针所指」。零栈门禁 vitest 131 文件、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/editor-r3.log`；journey e2e 一次已知不稳定，隔离复跑 2/2 过，另开 [574](2026-11-30-574-E2E-JOURNEY-SNAPSHOT-TIMING-1.md)），合入 main `2ddfd71c5`。
- **lead 真栈**（`coord/runs/HANDTEST-20261130/round3-first-session.log`、`round3-focus.log`、`round3-editor.log`）：首次会话悬停虚影 D5 → 点击落 D5、scrollTop 6392 → 6392 不滚动；点「四分」后回车落音，再点时值按钮后回车落音、空格前进；564 / 569 / 570 全套 12 过 / 0 败（上一轮因焦点失败的那条也过了）。
- 执行侧子代理在写最终回执时因套餐额度到限中断；两个 commit 在中断前已提交，工作树干净，主管直接验收。卡归档 done。
