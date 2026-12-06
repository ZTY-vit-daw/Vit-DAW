# 559 SCORE-BEAM-STEM-1：同拍相邻八分音符不画符杆与符杠

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：主管开卡（用户手测包 A 时发现；主管真栈截图 `coord/runs/HANDTEST-20261129/leadcheck3/05-three-notes.png` 同样复现）。
- 验收负责人：lead；真栈复验由 lead 在用户手测结束后重建入口并核对。
- 优先级 / 依赖：P0（学生写连续八分音符——实践一最常见的节奏——第一眼就撞上）/ 无。

## 现象

同一拍内相邻的两个八分音符：两个音都只剩音符头，**没有符杆、没有符杠**。不在同一拍相邻的八分音符正常（有符杆和符尾）。用户把两小节写满八分音符后整谱都是光音符头，以为「这好像不是八分音符」。

- 用户截图：`C:\Users\timoz\.zcode\cli\image-cache\sess_59554817-719f-407d-8781-2e8989a15d97\image-69d7fd0bee7a07342f27738256aff3aa.png`
- 主管截图：`coord/runs/HANDTEST-20261129/leadcheck3/05-three-notes.png`（第 1 小节：0.5 拍处的八分音符有符杆；1.0 与 1.5 拍处相邻的两个没有）

## 根因（读码确认）

`agent/webui/src/scoreworkbench/render.ts` 第 305–320 行：在 Formatter 排版（第 354 行）与 `voice.draw`（第 355 行）**之前**就 `new Beam([a, b]).setContext(context).draw()`。VexFlow 的 Beam 构造会给音符挂上 beam 标记，导致随后 `voice.draw` 不再画这些音的符杆；而 beam 本身是在音符还没有坐标时画的，画不出可见的符杠。结果两头落空。

- 既有缺陷，早于今晚的改动（该段注释自述「装饰性最小集；失败容忍」）。
- 今晚的核对脚本没有对符杆 / 符杠做断言，所以没拦住。

## 目标

1. 符杠在音符画出之后再建、再画：每个 Stave 的 `voice.draw` 之后，把同拍内连续的可连音符（八分与十六分）组成 beam 组（两个八分一组；四个十六分一组；混拍按 VexFlow 默认的分组规则）并绘制。不在同拍相邻的八分音符保持符杆 + 符尾。
2. 所有有时值的音符都有符杆（全休止与全音符除外）。
3. 位置点（GhostNote）与坐标属性不受影响；既有锚点语义不变。

## 文件域

`agent/webui/src/scoreworkbench/render.ts` 及其测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`（加 DOM 断言）。不碰其它。

## 自动门

- 先红后绿，留日志：
  - 渲染单测：两相邻八分（同拍）→ 两个音都有 `g.vf-stem`，且有 `g.vf-beam`；四个十六分（同拍）同理；两个不相邻同拍的八分各自有 stem、有 flag、无 beam。
  - e2e：在实践场景落两个同拍相邻八分音符后，`[data-score-svg] g.vf-stem` 的数量等于应有时值的音符数。
- `agent/webui` 下全 exit 0：`npm run test`；`npm run build`；`E2E_MOCK_PORT=18782 node e2e/lesson-conversation-practice.e2e.mjs`。

## 停止条件

VexFlow 5.0.0 在多小节一行的布局下无法在 `voice.draw` 后正确绘制 beam（给最小复现）；既有断言必须弱化。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（同 553–558 线；付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（先快进到 main `50e09b0a4`）。**零栈**：无启栈权——用户手测期间未启栈、未碰端口。

## 回执（执行侧，2026-11-29）

- commit `39c0825a7`（8 文件，+236 / −16）。`render.ts`：连音杠改用 `Beam.generateBeams(notes)`（VexFlow 默认分组：同拍连续可连音符一组，休止断组），构造（挂标记）在排版与 `voice.draw` 之前，**绘制移到 `voice.draw` 之后**；新测试 `render.beam.test.ts`（4 用例）；practice e2e 加 I 段符杆 / 符杠 DOM 计数断言。
- 真红后绿：红 `red559-unit-evidence.log` 与 `red559-e2e-18782.log`（实现前，同拍用例符杆全 0）→ 绿 4/4。自造用例「同拍不相邻两八分」在一拍内无几何空间，改为 16-8-16 混拍用例（PROGRESS S58 登记）。
- 门禁：vitest 121 文件 / 1354 测、build、practice e2e 全 0。

## 验收（lead，2026-11-29 晚窗）

- **PASS，合入 main `ea8bffb85`。** 主管在独立只读检出复跑：vitest 121 文件 / 1354 测、build、五条 e2e 全 0（`coord/runs/2026-11-29-gate/verify559_gate.log`）。
- **真栈复核通过（第四轮，产品入口 `ea8bffb85`，webui dist 21:55）**：19 过 / 0 败 / 0 跳过，新增断言「三个八分音符符杆 3 根、同拍相邻两音符杠 1 根」通过；截图 `coord/runs/HANDTEST-20261129/leadcheck4/05-three-notes.png`——单独的八分音符有符杆与符尾，同拍相邻两音以符杠相连。卡归档 done。
