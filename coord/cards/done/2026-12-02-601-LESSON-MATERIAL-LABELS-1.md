# 601 LESSON-MATERIAL-LABELS-1：材料/试听小节号 1 基显示 + 节拍器 chips 措辞

- 发卡：lead（2026-12-02，修补轮 gate 后）
- 依据：[591 审计](../runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md) #1/#17；[585 卡](../cards/done/2026-12-01-585-LESSON-MATERIAL-SCORE-BARS-1.md) 明说「前端第 0–4 小节 0 基显示另开卡，归 563 同族」；用户 12-01 手测第 ⑤ 项；用户 20:3x 授权未拍板项直接续修。
- 派发确认：已确认（同上授权）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P2 / 2–4 小时 / 无（webui-only；不改 Go/API/题库）。
- owner：`scoreedit553`（编辑器/课程 UI 线续任；worktree `D:/Vit_DAW_wt_scoreedit`，分支 `pc-repair-material601`，领取基线 **`31fbb4cc3`**——卡面原写 `b1fda25d0` 为 gate 前旧值，lead 2026-12-02 20:5x 消息裁定以 31fbb4cc3 为准）。

## 背景

- 585 已确认：课程文档/题库的 `bars` 是 **0 基闭区间**，`[0,4]` = 弱起小节 0 + 第 1–4 小节；`/agent/lesson/material_score` 已接受 0 基；但前端 `questions.tsx`（`:34` 试听标题、`:171` 讲解片段旗、`:178` 材料标题）与 `steps.tsx`（`:149/177/251/357` 试听标题）把 `material.bars[0]–bars[1]` 原样显示，出现「第 0–4 小节」。
- 节拍器 chips：`questions.tsx:255`「节拍器拍点：随播（内核出声）」是状态标签，不是可点入口（用户 12-01 已报 ③）；措辞需明确为自动/状态，避免误导。

## 目标

1. **材料/试听小节号 1 基显示**：学生可见的材料/试听/讲解片段小节范围一律 1 基完整小节编号，不出现「第 0 小节」。
   - 先核实可用的权威换算信息（`material_score` 回执的 `bars`/`window_start_beats`、题库/文档的弱起标记、或推导行 `pickup`）；`[0,4]` 且弱起 → 显示「第 1–4 小节」（弱起不占号）。
   - **不得猜**：若回执/数据没有足够的弱起/首完整小节信息、无法区分 `[0,4]` 的弱起与非弱起，停下报告，不在本卡改 API/题库。
   - 不改 `lessonMaterialScore` 的入参（仍 0 基）、不改 bank/doc 数据。
2. **节拍器 chips 措辞**：把「随播（内核出声）」改为明示自动/状态、非入口的表述（例如「随播：内核自动出声」或「状态：随播（内核出声）」；具体文案执行侧定，但不得暗示可点击）。不改行为。

## 文件域

- `agent/webui/src/lesson/questions.tsx`
- `agent/webui/src/lesson/steps.tsx`
- `agent/webui/src/audioPlayer/MaterialAudition.tsx`（仅当显示面在此）
- 同域单测 / `agent/webui/e2e/lesson-conversation*.e2e.mjs`（必要断言）
- `coord/runs/601-LESSON-MATERIAL-LABELS-1/`
- **不改 Go/API/scoreworkbench/题库/课程文档**。

## 自动门

- 先红后绿：至少覆盖 ①弱起 0 基窗 `[0,4]` 显示 1 基且无「第 0」；②非弱起窗的可判定用例；③节拍器 chips 新文案。
- `npm run test`；`npm run build`；五条乐局 e2e（端口与在用线错峰，记录）。
- 不弱化既有断言；若旧断言写死「第 0–4」属缺陷断言，按新口径更新并在回执列明。

## 停止条件

- 需要改 Go/API/题库/课程文档；或现有数据无法判定弱起/首完整小节；或需要产品语义裁定（如是否显示「含弱起」）→ 停手上报。

## 端测边界

零栈 webui + mock + Chromium；真栈材料卡在 lead 栈窗/用户手测抽看。不得把 mock 通过写成真栈结论。

## 领取 / 回执 / 验收

- 领取（2026-12-02）：owner=`scoreedit553`（DSH 执行子代理 / PC / 会话 scoreedit553）；分支 `pc-repair-material601`；worktree `D:/Vit_DAW_wt_scoreedit`；基线 `31fbb4cc3`（卡面旧值 b1fda25d0 为 gate 前）。卡生命周期：todo→doing→done（单 commit 落 done）。
- 回执（2026-12-02）：
  - commit：见 `git log --grep 601`（分支 `pc-repair-material601`；未合并 main、未 push）。
  - 前置核查：`material_score` 回执不足判定弱起（contour-smooth 弱起窗 window_start_beats=0.0；3 个 v2 试听 ref 不在 corpus、无 pickup 字段）；经 lead 裁定走 **A 坐标约定**（readings.go:129 的 0=弱起约定 + 三卷 corpus 不变式 + catalog v2 pickup_beats）。见 `coord/runs/601-LESSON-MATERIAL-LABELS-1/RECEIPT.md`。
  - 折算口径：唯一 helper `formatMaterialBarsLabel(bars)`（questions.tsx 导出，questions/steps 共用）：`[0,0]`→「弱起小节」；`[0,b≥1]`→「第 1–b 小节」（弱起不占号，不出现「第 0」）；非 0 起点保持现状文案（不做未验证的 +1，有意的保守边界）。
  - chips：`questions.tsx` 节拍器拍点 chips 改「自动随播（内核出声，状态提示，非入口）」，不改行为。
  - 红→绿：questions 6 失败 + teachImages 2 失败 → 2 files/23 tests 全过；全量 `npm run test` 142 files/1556 tests、`npm run build`、五条乐局 e2e（端口 18791–18795）全 exit 0。
  - 残余风险：未来出现「非弱起 bars[0]===0」数据会按弱起误标（当前不变式下不会）；后续建议另开卡暴露引擎 `pickup_beats` 权威换算（不在 601）。
  - 证据：`coord/runs/601-LESSON-MATERIAL-LABELS-1/`（RECEIPT.md、红/绿日志、门日志、五条 e2e 日志与 passed-asserts）。端测边界：零栈 webui+mock+Chromium；真栈材料卡视觉由 lead 栈窗/用户手测抽看。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-601-LESSON-MATERIAL-LABELS-1-pass.md](../../rulings/2026-12-02-601-LESSON-MATERIAL-LABELS-1-pass.md)。
- lead 独立门禁 `lead-601`：vitest **142 files / 1556 tests** 0；build 0；五条 e2e 0/0/0/0/0（18920–18924）。
- 合入：`df267251f` → main `36660b105`。
- 残余：未来「非弱起 bars[0]===0」会误标（当前数据不变式下不会）；引擎 `pickup_beats` 权威字段与 `lesson_opener.go` 0 基文本另卡。真栈材料卡视觉留栈窗/用户手测。
