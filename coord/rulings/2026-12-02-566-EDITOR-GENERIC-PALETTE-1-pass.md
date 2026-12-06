# 566 EDITOR-GENERIC-PALETTE-1 整卡验收裁定（A + B）

- 日期：2026-12-02
- 卡：[566](../cards/done/2026-11-29-566-EDITOR-GENERIC-PALETTE-1.md)
- 执行：`scoreedit553`；分支 `pc-repair-563-566`
- 合入：A `df43e993` → main `efba6e93b`；B `d38c263f` → main `633e05aed`（cherry-pick，卡冲突已按 A 验收段 + B 回执段合并解决）
- 验收：**PASS（整卡）**

## 一、A 段（已单独裁定）

- 文档 `answer.grid`（s13–s16 eighth）→ lessondoc → lessonrun → StepView → 编辑器/判分；21 步对照钉住；`chat/server.go` 仅两处已批准注入。裁定见 [2026-12-02-566A-...-pass.md](2026-12-02-566A-EDITOR-GENERIC-PALETTE-1-pass.md)。

## 二、B 段改动复核

- **先改规则再改代码**：`DERIVATION_RULES.md` 新增 R1.6「长音不拆（常规分组）」——4/4 第 1–2 / 3–4 拍二分、整小节全音符；3/4 第 1–2 拍二分、整小节附点二分；2/4 整小节二分；其余跨拍线音仍 R1.2 切分 + R3 延音链（R1.5 边界不变）。休止同规则（二分休止），整小节空仍 R2-W 全休止优先。
- 时值集合扩到 8 档（`1|2|3|4|6|8|12|16` 十六分 tick：全音符/二分/附点二分/四分/附点四分/八分/附点八分/十六分）；`ScoreDuration`/`DURATION_LABELS`/`ANSWER_DURATION_BY_NAME` 补齐 whole/half/dotted_half，A 段「闭集接受但面板未接」的边界由此补齐。
- `derive.ts`：R1.6 整组 span 不切分 + R2 整组单符号表（`w`/`h`/`h·`）+ 休止单符号；`render.ts`：VexFlow 映射、长音吸附 `durationStartAllowed`、白话提示；`edit.ts`：附点表补 8↔12。
- 落点吸附与 561 同口径：长音只落 R1.6 常规分组起点；放置/休止/光标/拖动四处共用 `longPlacementHint`，落不下给提示、不写入。
- 测试：先红后绿（记谱红 16 → 绿 22；落点红 12 → 绿 15）；新增 3 个测试文件共 37 测；既有两处休止期望按 R1.6 更新（规则变化，非弱化）。
- 未改内核/VexFlow 版本；课程文档未再改，sha256 保持 A 段 `9a255ac4…`。

## 三、独立门禁（lead）

命令：`gate-webui.sh /d/Vit_DAW_wt_scoreedit lead-566b 18890`（worktree HEAD `d38c263f`，`STATUS_LINES=0`）

| 步骤 | 结果 |
|---|---|
| vitest | 142 files / 1541 tests，0 |
| webui build | 0 |
| 五条乐局 e2e（conversation/practice/final/closing/journey） | 0 / 0 / 0 / 0 / 0 |

- 日志：`coord/runs/2026-11-30-gate/lead-566b*.log`。
- A 段独立门禁 r2 已在 A 裁定记录，不重复。

## 四、行为与边界

- 本课 practice1 面板保持 554 口径 `[4,2]`；practice3（十六分缺省）面板变为全时值 8 档——这是 B 的目标行为，五条 e2e + 全量单测已覆盖。
- 长音记谱用 jsdom + 真实 VexFlow 的符号数断言；**长音在真实浏览器/真栈中的视觉未单独做浏览器级旅程**（需实践三十六分网格场景，非本卡门禁），留 lead 栈窗按需复验；真栈复验并入 566 栈窗（新文档重绑 + 实践一/三判分 + 长音视觉抽看）。
- `SetAnswerBodies` 只覆盖命中的步、不清除旧值（与 556 同型）；文档热重载的通用化留 583。
- Edu 1.0 包未重出（用户口径：保底备份，不按包排期）。

## 五、处置

- 566 整卡关闭；563/595/574/597/598/599 的口径不变。
- 真栈栈窗待办：595 CDP 截图 + 566 新文档重绑/判分/长音视觉。
