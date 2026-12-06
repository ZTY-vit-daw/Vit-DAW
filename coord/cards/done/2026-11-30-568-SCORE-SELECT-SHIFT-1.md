# 568 SCORE-SELECT-SHIFT-1：点选或拖动音符时谱表下移，音高被改

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（手测里程碑真栈核对时 lead 亲测发现）
- 派发确认：主管开卡——561 真栈放行条件之内（拖动落位必须正确；用户 11-29 裁定「左键管输入与现有音符的移动」）。
- 验收负责人：lead；真栈复验由 lead 做，用户手测。
- 优先级 / 依赖：P0（学生一点已有音符就出错）/ 561（已合入）、555（选中信息行）。

## 现象（2026-11-30 19:2x，产品入口 main `a6d30bc67`，手测包 A 的副本，实践一第二道，VitShell 视口 1332×721）

铅笔工具下按下谱面上一个已有音符（D5）：「选中信息」一行出现在工具栏里，工具栏从一行撑成两行，谱表整体下移 46px（svg 的 y 从 293 变 339；对话流 `div.v5-project-thread` 的可滚动高度增加 47）。指针留在原地，相对谱面高了约 9 个音级（每音级 5px）。`onOverlayPointerUp` 按松开时的 y 重算音高 → 状态行「音高 local-5 → F6（时值位不变）」，音符 pitch 74 → 89。

即：**单击选中一个音，音高就被改高一个八度多**；拖动时落位的音高也不是指针指的那个。探针原始输出：`coord/runs/HANDTEST-20261130/probe-drag.log`。

## 根因

1. `data-score-selection-info`（`ScoreWorkbenchPanel.tsx` 约 1349 行）放在工具栏行内，空内容时不占宽，有内容时把工具栏撑高一行 → 谱表位移。
2. 拖动的音高在 `onOverlayPointerUp` / `onOverlayPointerMove` 里用指针当前 y 现算（`pitchAtY(result, measure, y)`），不相对按下点；按下后布局一变，音高就错。
3. 「按下后没有移动」与「拖动」不区分：单击也走落位逻辑。

mock 的 e2e 没发现：那条拖动断言走的是「重叠被拦」分支，在改音高之前就返回了，且没有断言音高。

## 目标

1. **选中信息不挤动谱表**：给选中信息一个高度恒定的位置（空时占位），选中前后谱表的 boundingBox 不变。
2. **单击 = 只选中**：按下后指针没有移动（或位移小于半个音级）→ 只选中，不改音高、不移动。
3. **拖动的音高按相对位移算**：以按下时的音高为基准，按指针相对按下点的纵向位移换算音级；拖动中布局变化不影响落位音高。横向落位仍按 561 的吸附。
4. 悬停与拖动中的状态行读数与最终落位一致。

## 文件域

`agent/webui/src/scoreworkbench/{ScoreWorkbenchPanel.tsx, scoreworkbench.css}` 及测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。不碰记谱推导规则、Go、`lesson/`。

## 自动门

- 先红后绿，留日志：选中前后 svg 的 boundingBox 相等；单击已有音（按下、原地松开）→ 音高、位置不变；拖到另一个音高位置 → 落位音高 = 指针所示音高；拖动中布局位移（测试里改一个外层元素高度）→ 落位音高仍按相对位移。
- `agent/webui` 下全部 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。
- **真栈验收（lead，放行条件）**：点选音符后谱表不动、音高不变；拖动到新位置落位正确。

## 停止条件

需要改记谱推导规则或 Go；既有断言必须弱化；选中信息挪位置会动到 555 的既有 e2e 锚点且无法零栈确认。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（同 561 / 562 线；付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（快进到 main `342f9fc04`）。**零栈**：无启栈权。e2e 只用 18781–18785。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（scoreedit553）：commit `dbb0efef2`（4 文件）。选中信息改为固定高度的独立行（空时占位）；拖动的音高按指针相对按下点的纵向位移换算（`dragPitchForDelta`）；单击门：位移小于半个音级且横向落位不变 → 只选中；pointermove 读数与 pointerup 落位同一函数。先红后绿（5 / 5 红，`expected 89 to be 74` 逐字复现探针）。执行侧门禁 vitest 1390 测、build、五条 e2e 全 0。
- **验收（lead）：PASS，合入 main `76480cc99`**（[裁定](../../rulings/2026-11-30-568-SCORE-SELECT-SHIFT-1-pass.md)）；主管复跑 vitest 124 文件、build、五条 e2e 全 0。
- **真栈放行条件满足**：点选已有音，谱表 y 292.6 → 292.6 不动，音高 74 → 74；拖动到重叠处不移动并提示。全脚本 16 过 / 0 败（`coord/runs/HANDTEST-20261130/final-76480cc99-r2.log`）。
- 登记：`dragPitchForDelta` 的音级阶梯表是 `render.ts` 私有表的本地镜像，565 实施时改为复用导出；非自然音被拖动后落到自然音级阶梯（本课不触发）。
