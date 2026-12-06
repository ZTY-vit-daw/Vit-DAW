# 2026-12-05 FIX-PRACTICE2-SEED-1：实践二答题二自动预置原型片段

- 发卡：lead（用户 2026-12-05 14:36「答题卡应有预置片段，现在没有」；R2 取证 [seed-gap-evidence](../runs/2026-12-05-FIX-AUDITION-ANSWER-1/seed-gap-evidence.md)）
- owner：`exec-answer`（Go：`legamedesign` / `legameassembly` / `lessonrun` / `lessonpreset` / `chat` + 测试）；内容 YAML 由 `content-audit` 在 s3 后补；lead 验收/真栈。
- 验收负责人：lead
- 基线：main `21e2ffb80`（R2 未 commit 改动在树）

## 目标

进入 s17 `practice2_technique` 时，「答题二」自动含教材 P29 原型 `exercise2-prototype`（7 音 / 2 小节）；学生编辑后重进**不覆盖、不重复**；redo 仅在答题轨仍空时重放；不改变学生已有内容/作答轨 mute 语义。

## 设计声明（content-audit 在 s3 后写）

- `design.v2.yaml` s17：`answer_seed: {material: exercise2-prototype, clip_alias: answer2-exercise2-prototype, bars: 2}`
- `lesson-document.v0.yaml` s17 同义；材料 purpose 补「预置进答题二」。
- 618/内容守卫：允许 practice2 `answer_seed`，与 `ReferenceKey`/`uses_materials` 一致；v1 数据保留。

## 内容回执（content-audit，2026-12-05 15:1x）

- `design.v2.yaml` s17：`answer_seed {material: exercise2-prototype, clip_alias: answer2-exercise2-prototype, bars: 2}`；材料 `exercise2-prototype` purpose 补「预置进答题二」。
- `lesson-document.v0.yaml` s17 同义；618 `unit2LessonDocument` 增 `ReferenceKey`/`AnswerSeed`；内容守卫增 s17 校验（material/alias/bars、uses_materials、document reference_key 一致，material kind=midi）。
- 未改 Go 运行时。**当前 `legameassembly` 黄金门失败于 legacy `lessondoc.Step` 未知 `answer_seed`（lesson-document.v0.yaml:523）——待 exec-answer 的 Go schema（`lessondoc.Step.AnswerSeed`）**；`legamedesign`/`lessonbank` 已 0，s3 的 `TestBridgePickupWindowConversion` 0。
- v1 数据保留；未 commit。

## Go（exec-answer）

- `legamedesign`：`Node.AnswerSeed *AnswerSeed`（material / clip_alias / bars）+ 校验（仅 practice2/3；material 存在且 MIDI；bars>0；clip_alias 非空唯一；v3 兼容）+ 测试。
- `legameassembly`：`StepConfig.AnswerSeed`（Material/ClipAlias/Bars）映射 + 测试。
- `lessonrun`：进题 preset 后读答题二判定窗现有音符（现有 `TrackNotes`/`Notes` 读缝）；空且 AnswerSeed 非空 → 调新 seam；非空跳过；redo 仅在空轨重放；测试空/非空/redo。
- `lessonpreset`：新 seam `SeedAnswerClip`/`AddMidiNotes`（`insert_midi_clip`/`add_midi_notes`，**`time_unit: beats`**；幂等；A-5 契约扩展）+ 测试。
- `chat/server`：注入 seam，保证真栈入口可用。

## 验收

- `go build ./...` 0；相关包 `go test` 0；schema/bridge/engine empty+non-empty+redo/preset/chat 测试。
- 真栈（lead）：s17 进入 → 答题二 7 音/2 小节；编辑后重进不覆盖/不重复；609-A s17 不回归；互斥/mute 不回退。
- 回执 ≤20 行：字段/命令面、文件、测试/退出码、真栈步骤、遗留。

## 边界

- 不改 webui；v1 数据保留；A-5 契约扩展须在回执注明；若字段/命令面需 lead 裁定，先回执停止。
- 619 click 不并入。
