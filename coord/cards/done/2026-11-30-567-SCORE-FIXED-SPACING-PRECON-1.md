# 567 SCORE-FIXED-SPACING-PRECON-1：位置点固定间距的可行性勘察（只读）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗
- 派发确认：主管开卡——[565](../todo/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md) 目标第 1 条要求「执行侧先勘察 VexFlow 5 的做法，给最小可行性证据再实现」；把它提成前置只读卡，与编辑器线并行。用户 11-30 18:1x 确认并行。
- 验收负责人：lead。
- 优先级 / 依赖：P0（565 乃至编辑器线今天最大的不确定项）/ 无；产出供 565 实施卡直接使用。
- 目标：回答「VexFlow 5.0.0 下，位置点的 x 能否只由 tick 决定、不随内容变」，给最小可行性证据与建议方案。

## 要回答的问题

1. **x 由什么决定**：VexFlow 5.0.0（`agent/webui/node_modules/vexflow`）里，一个 TickContext 的 x 是怎么算出来的（`Formatter` 的 preFormat / format、`TickContext` 的宽度与 `setX`、声部与小节宽度）。有没有现成接口能做到「同一 tick 恒定间距」。结论带源码锚点。
2. **最小实验**：照 `scoreworkbench/render.ts` 现在的做法（多小节一行、位置点是 GhostNote）在 Node 里渲染，量同一个 tick 的 x——空模型、加一个音、再加长时值或带临时记号的音，三份渲染里差多少。原始输出存档。
3. **候选做法逐个试**：手工设定每个 TickContext 的宽度或 x、让每个格点可占宽一致、其它在源码里找到的接口。每种做法给「同 tick 的 x 是否相等」的实测表。
4. **与现有渲染的兼容性**：符杠、延音线、休止、整小节全休止在固定间距下是否仍正确；`render.ts` 的哪些位置要改（文件与行号）。
5. **建议**：最小改动方案、风险、工作量估计；若 VexFlow 5 做不到，自绘 x 标尺的替代方案长什么样。顺带登记 565 第 2–4 条的代码锚点（虚影与光标线的坐标原点、`.score-svg-host` 的 4px 内边距、悬停处理函数的位置），只登记不实现。

## 文件域

- **只读**。实验脚本放系统临时目录，经绝对路径引用 `D:/Vit_DAW_wt_scoreedit/agent/webui/node_modules`（vexflow 5.0.0、jsdom）；不落源码树、不建 worktree、不改任何跟踪文件、不装依赖。
- 产出写 `D:/Vit_DAW/coord/runs/567-SCORE-FIXED-SPACING-PRECON-1/`（REPORT.md、实验脚本副本、原始输出）。
- 零栈：不启动内核 / agent / VitShell / Godot，不碰任何端口。

## 验收标准

- REPORT.md 对问题 1–5 逐条给结论；每条结论带代码锚点或实验原始输出；分「已证」与「推断」。
- 实验可复跑：脚本副本 + 运行命令写在报告里。

## 停止条件

无法在源码树外跑起最小实验 → 退到读 VexFlow 源码给结论，并标明证据等级，不硬凑。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreprobe567`（付费 flash-worker——免费车道本会话不可用）；PC；只读。参考检出 `D:/Vit_DAW_wt_scoreedit`（main `8478d51d5`）。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（`scoreprobe567`）：报告 `coord/runs/567-SCORE-FIXED-SPACING-PRECON-1/REPORT.md`（脚本副本 `scripts/`、原始输出 `raw/`，真 Chromium 与 jsdom 双跑，全部 exit 0）。只读纪律：主检出与两个 worktree 的跟踪文件零改动（主管核对 `git status`）。
- **结论**：能做到。VexFlow 5.0.0 没有现成的恒定间距接口，但 `Tickable.getAbsoluteX()` 活读 `TickContext.getX()`——每小节 `Formatter.format()` 之后、`voice.draw()` 之前，按上下文内容把 tick 映射成纯 tick 公式并 `setX` 覆盖，真浏览器实测三种内容下 16 个格点逐像素相等；符杠、延音线、休止、全休止、小节号绘制正常。空小节的线性内插路径可删，改用同一公式。
- 现状不稳定源有两个：空小节 ↔ 有内容小节切换（最大 24.79px）；八分网格下出现网格外的十六分音符（最大 22.87px，且该音符画错位置——既有缺陷，C1 顺带修）。
- **验收（lead）：PASS**（[裁定](../../rulings/2026-11-30-567-SCORE-FIXED-SPACING-PRECON-1-pass.md)）。主管通读报告，抽查三条源码论断（`tickable.js:188-191`、`formatter.js:304`、`ghostnote.js:24`）属实。实施口径写入 [565](../todo/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md)。
- 未验证边界：多小节一行的全链路只做了密度模拟；jsdom 下字形宽度退化为 0（单测只能断相等，不能断绝对位置）。
