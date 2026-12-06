# SCORE-PICKUP-RECEIPT-1：`material_score` 回传 `pickup_beats`（s3 弱起行补齐）

- 发卡：lead（DSH 决策会话）/ 2026-12-05 13:2x
- 状态：**todo（未派；P2，等用户 s3 复测后决定是否本轮做）**
- 来源：[SCORE-TUPLET-1](../../runs/SCORE-TUPLET-1/REPORT.md) §5 边界 1：`material_score` 不回传 `pickup_beats`（`agent/internal/lessonrun/material.go` 无该字段），s3 讲稿谱卡按 0/4/8 小节线渲染，弱起不单独成行（**不报错**，三连音组仍整组同小节）。
- 现状：webui `questions.tsx` 已经把 `receipt.pickup_beats` 传给 `materialScoreModel`（`types.ts` 字段可选）；只差 Go 回传。SCORE-TUPLET-1 的 `materialScoreModel` 已支持 `pickupBeats=1` 的弱起行（spike/测试覆盖两种形状）。
- 目标：`GET /agent/lesson/material_score` 回执增 additive `pickup_beats`（拍，可小数；无弱起=0/缺省），s3 讲稿谱卡显示弱起行、小节线 1/5/9…，与教材原页一致；其它材料（`contour-smooth` 0.5、`contour-wave` 1、`pitch-large-leap` 1）同样受益。
- 口径：
  1. 弱起来源优先复用既有读数窗/目录口径（609-A/606/486 的 pickup 语义；材料首小节 `pickup: true` 的 `beats` 或 `VIT_PICKUP_BEATS` marker），不新造第二套。
  2. 只在窗口 `first_bar=0` 时回传材料弱起；`first_bar>0` 回传 0（窗口已从整小节起，前端不铺弱起行）。
  3. 同刻/网格校验沿用现 `MaterialScore` 函数；不改音符序/窗口起点/既有字段。
- 文件域：`agent/internal/lessonrun/material.go`（receipt + notes func 透传）、`agent/internal/lessonbank`（暴露 entry 弱起）、`agent/internal/chat`（material_score handler/测试）；webui 只确认 `types.ts` 字段与 `questions.tsx` 透传（预期零改）。不改课程/设计源/题库/判分/编辑器。
- 验收：Go 三包 `-count=1` 0 + 全量 0；s3 `material_score` 回执 `pickup_beats=1`；`contour-smooth-v2` 0.5、`rhythm-*` 0/缺省；webui `scoreSupport` 用真实回执渲染弱起行（无 `grid_misaligned`）；真栈 HTTP + 浏览器核对（lead 栈窗）；用户 s3 复测。
- 停止条件：弱起来源在读数/目录/题库三处不一致且无法用现口径统一 → 停，回 lead；需要改材料/MIDI → 停。
- 领取 / 回执：（未派，待填）
