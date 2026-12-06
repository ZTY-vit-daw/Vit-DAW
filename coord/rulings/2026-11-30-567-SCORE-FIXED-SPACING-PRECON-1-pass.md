# 裁定：567 SCORE-FIXED-SPACING-PRECON-1 PASS（只读勘察）

- 日期：2026-11-30 晚窗；验收人：lead（GLM 主管决策流，ZCode PC）。
- 范围：[567](../cards/done/2026-11-30-567-SCORE-FIXED-SPACING-PRECON-1.md)——VexFlow 5.0.0 下谱面位置点的 x 能否只由 tick 决定（565 目标第 1 条的前置勘察）。
- 执行：`scoreprobe567`（付费 flash-worker），只读。产出 `coord/runs/567-SCORE-FIXED-SPACING-PRECON-1/`（REPORT.md、`scripts/` 六份脚本副本、`raw/` 原始输出）。主检出与两个 worktree 的跟踪文件零改动。

## 主管核对

- 通读 REPORT.md（136 行），问题 1–5 逐条有结论，均带源码锚点或实测原始输出，并标注「已证 / 推断」。
- 抽查三条源码论断，属实：`tickable.js:188-191`（`getAbsoluteX()` 活读 `tickContext.getX()`）、`formatter.js:304`（`getTickContexts()` 公开）、`ghostnote.js:24`（`setWidth(0)`）。
- 实验在真 Chromium（playwright headless-shell，file://，无端口）与 jsdom 下双跑，命令全部 exit 0；脚本与复跑命令入档。

## 结论

- **能做到。** 最小方案 C1：每小节 `Formatter.format()` 之后、`voice.draw()` 之前，按「上下文内容 → 小节内相对 tick」把每个 `TickContext.setX` 覆盖为纯 tick 公式。三种内容场景 16 / 16 格点逐像素相等；符杠、延音线、休止、全休止、小节号绘制 0 异常。
- 现状真正的不稳定源：①空小节 ↔ 有内容小节切换（内插路径与 formatter 路径互换，最大 24.79px）；②八分网格下出现网格外十六分音符（最大 22.87px，且该音符画错位置——既有缺陷，C1 顺带修）。
- 密度（已量化）：现布局 4 小节一行时每小节 formatWidth 仅 122–166px，八分格 15–21px、十六分格 7.6–10.4px，小于符头字形 11.8px。**lead 裁定**：565 实施时把「3 小节及以上」改为每行 2 小节（十六分格约 18.5–21px），保持纯 tick 函数，不做位置点下限截断。实践一（两小节）布局不变。

## 处置

- **PASS，卡归档 done。** 实施口径与代码锚点已写入 [565](../cards/todo/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md)。
- 未验证边界随实施卡覆盖：多小节一行的全链路（565 红绿测试须覆盖）；jsdom 下只能断相等。
