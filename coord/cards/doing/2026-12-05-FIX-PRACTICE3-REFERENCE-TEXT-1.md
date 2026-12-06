# 2026-12-05 FIX-PRACTICE3-REFERENCE-TEXT-1：实践三参照卡改文字题面

- 发卡：lead（用户 2026-12-05 16:2x：实践三题目不需要大量拍号罗列，「直接文字性把题目要求写好」）
- owner：`exec-webui`（`PrototypeCard.tsx`/`steps.tsx` 参照卡渲染）+ `content-audit`（design/document s18 task/reference 文案）
- 验收：lead；基线 main `bbb4bb656`

## 现象

实践三参照卡当前渲染「参照节奏（八小节，22 个音，2/4）」+ 22 行「第 x 拍起 · y 拍」，阅读价值低；用户要**文字题面**。

## 修法

1. 参照卡（实践三 variant=reference）不再逐音罗列；改为：
   - 题面/要求文字（来自 design/document s18 task/reference，如「答题三已预置《三十里铺》前两句参照节奏（八小节，2/4）。先照这个节奏写满八小节，再给每个音写音高，自选旋律线，提交时说明」）；
   - 一行摘要「参照节奏已预置（八小节 / 2/4）」；
   - 保留「放进答题轨」按钮与状态（已有内容→未改动）；
   - 试听入口保持 593 的原旋律试听（不在参照卡内）。
2. 实践二原型卡（variant=prototype）可保留原型音符/一键写入的简洁呈现，不在此卡范围。
3. 测试：reference variant 不出现逐音「第 x 拍起」列表；出现题面关键词/摘要；「放进答题轨」流程不变。

## 文件域

- `agent/webui/src/lesson/PrototypeCard.tsx`、`steps.tsx`、`lesson.css`、测试
- `coord/lesson-designs/music-creation-unit2/design.v2.yaml`、`lesson-document.v0.yaml`（s18 task/reference 文字）
- 不改：判分/引擎/readings

## 验收

- `npm run test` 0、`npm run build` 0（cmd native 重定向）。
- 真栈/CDP（lead）：实践三卡显示文字题面 + 摘要，无 22 行列表；流程不变。
- 回执 ≤20 行。

## 内容回执（content-audit，2026-12-05 16:2x）

- `design.v2.yaml` s18：`task` = 「答题三已预置《三十里铺》前两句参照节奏（八小节，2/4）。先照这个节奏写满八小节，再给每个音写音高，自选旋律线，提交说明。」；`guidance.teaching_points`「参照：」= 「参照节奏已预置（八小节 / 2/4）；教材第 30 页编创实践三与《三十里铺》前两句的谱。」
- `lesson-document.v0.yaml` s18：`exercise.task` 同义；`exercise.reference` 同义（字段不含「参照：」前缀）。
- 未改 `reference_notes`/判分/readings；v1 数据保留。
- 文案字段沿用现有 `ExerciseSpec.task` / `ExerciseSpec.reference`（exec-webui 的 `PrototypeCard`/`steps.tsx` reference variant 读取）；「参照节奏已预置（八小节 / 2/4）」可直接作一行摘要。
- 测试：`go test ./internal/legamedesign ./internal/lessonbank ./internal/legameassembly` **0**（含 exec-answer 的 Go 修复后的 bridge 黄金门；s3/seed 未回退）；`npm test`/`npm run build` 由 exec-webui；真栈/CDP 由 lead。
- 未 commit。
