# 裁定：568 SCORE-SELECT-SHIFT-1 PASS

- 日期：2026-11-30 晚窗；验收人：lead（GLM 主管决策流，ZCode PC）。
- 范围：点选或拖动音符时谱表下移、音高被改（[568](../cards/done/2026-11-30-568-SCORE-SELECT-SHIFT-1.md)）——lead 在手测里程碑真栈核对时发现。
- 执行回执：`scoreedit553`（付费 flash-worker），commit `dbb0efef2`（分支 `pc-553-554-score-canvas-entry`，基线 main `9bc59328d`）。4 文件：`ScoreWorkbenchPanel.tsx`、`scoreworkbench.css`、新增 `ScoreWorkbenchPanel.selectshift.test.tsx`、实践 e2e K 段。先红后绿：红日志 5 / 5 失败，`expected 89 to be 74` 逐字复现探针。
- 实现：① 选中信息移出工具栏，改为固定高度（16px）的独立行，空时占位（`data-score-selection-info` 锚保留，新增 `data-score-selection-line`）；② 拖动的音高按指针相对按下点的纵向位移换算（`dragPitchForDelta`，经自然音级阶梯，夹逼 C2–C7）；③ 单击门：纵向位移小于半个音级且横向落位不变 → 只选中；④ pointermove 读数与 pointerup 落位同一函数。横向落位仍走 561 的吸附。
- 执行侧门禁：vitest 1390 测、build、五条 e2e 全 0。
- **主管复跑**（`coord/runs/2026-11-30-gate/568.log`，HEAD `dbb0efef2`）：vitest 124 文件、build、五条 e2e 全 0。

## 真栈验收（lead，产品入口 main `76480cc99`，手测包 A 的副本）

日志 `coord/runs/HANDTEST-20261130/final-76480cc99-r2.log`：

- 点选已有音：谱表 y 按下前 292.6 / 按下后 292.6（不动）；音高 74 → 74；状态行「已选中 local-4 · D5」。
- 拖动到与别的音重叠处：不移动，提示「这里已有音——先擦掉，或换一个位置」。
- 全脚本 16 过 / 0 败，console 0 错误。

**结论：PASS，合入 main `76480cc99`；真栈放行条件满足。**

## 教训与登记

- **教训**：mock e2e 的拖动断言走的是「重叠被拦」分支，在改音高之前就返回，且没有断言音高，所以漏过了这个缺陷。拖动类断言必须断言音高与位置两项；「界面路径必须有走界面的验证」再次成立——真栈第一轮就撞上。
- `dragPitchForDelta` 的音级阶梯表是 `render.ts` 私有表的本地镜像（当时 `render.ts` 不在文件域）。565 实施时把阶梯表从 `render.ts` 导出、改为复用，消掉重复。
- 限制：非自然音（带升降号）的音被拖动后会落到自然音级阶梯上；本课全是自然音，不触发。
