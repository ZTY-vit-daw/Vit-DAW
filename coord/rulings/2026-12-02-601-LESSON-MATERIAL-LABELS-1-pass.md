# 601 LESSON-MATERIAL-LABELS-1 验收裁定

- 日期：2026-12-02
- 卡：[601](../cards/done/2026-12-02-601-LESSON-MATERIAL-LABELS-1.md)
- 执行：`scoreedit553`；分支 `pc-repair-material601`；基线 `31fbb4cc3`；实现 `df267251f`
- 合入：main `36660b105`（cherry-pick）
- 验收：**PASS**

## 一、裁定与实现

- 前置核查确认：`material_score` 回执不足以判定弱起（`contour-smooth` 弱起窗 `window_start_beats=0.0`；3 个 v2 试听 ref 不在 corpus、无 pickup 字段）。lead 裁定 **A（webui-only 坐标约定）**：`readings.go:129` 的「index=页面小节号、弱起可为 0」+ 三卷 corpus index0 全 pickup + catalog v2 `pickup_beats`。
- 唯一 helper `formatMaterialBarsLabel(bars)`（`questions.tsx` 导出，questions/steps 共用）：
  - `[0,0]` → 「弱起小节」；
  - `[0,b≥1]` → 「第 1–b 小节」，不出现「第 0」；
  - 非 0 起点保持现状文案（有意的保守边界，不做未验证 +1）。
- 应用：`MaterialAuditionButton` range、`ScoreCardView` 讲解片段旗/材料 meta、`steps.tsx` 讲稿材料/试听标题 4 处。
- chips：`questions.tsx` 改「节拍器拍点：自动随播（内核出声，状态提示，非入口）」，行为零变化。
- 无 API/Go/题库/课程文档改动；无 ref 硬编码。

## 二、独立门禁（lead）

命令：`gate-webui.sh /d/Vit_DAW_wt_scoreedit lead-601 18920`（worktree HEAD `df267251f`，`STATUS_LINES=0`）

| 步骤 | 结果 |
|---|---|
| vitest | **142 files / 1556 tests，0** |
| webui build | **0** |
| 五条乐局 e2e（conversation/practice/final/closing/journey） | 0 / 0 / 0 / 0 / 0 |

- 执行侧红→绿：questions 6 失败 + teachImages 2 失败 → 2 files/23 tests 全过；覆盖 `[0,4]`、`[0,0]`、`[1,4]`/`[2,2]`/`[3,4]` 现状文案、材料/讲解/讲稿（会话+面板）无「第 0」、chips 新文案。

## 三、残余与后续

- 残余风险：未来若出现「非弱起且 `bars[0]===0`」的数据，会按弱起误标；当前 corpus 不变式下不会，测试已钉住现状边界。
- 后续建议另卡（**不在 601**）：
  1. 引擎在 `TeachAudition`/`PayloadMaterial` 暴露 `pickup_beats`（catalog/readings 权威 flag），前端据此替换坐标约定；
  2. `agent/internal/chat/lesson_opener.go:334-338` 开场白文本仍用 0 基 bars（域外 Go 文本面），随同一后续卡处理。
- 端测边界：零栈 webui + mock + Chromium；真栈材料卡视觉留 lead 栈窗/用户手测抽看。
- 本卡关闭；不改 600/566/595 的口径。
