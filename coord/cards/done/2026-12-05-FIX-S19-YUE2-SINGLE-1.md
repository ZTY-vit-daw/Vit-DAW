# 2026-12-05 FIX-S19-YUE2-SINGLE-1：S19 成曲生成改为 YuE2 单版

- 发卡：lead（用户 2026-12-05 22:5x 手测：前面都过；S19 现在是两版 MIDI 音色 A/B，改为把八小节 MIDI 交 YuE2 生成一条；实际不需要 AB，YuE2 只给一条）
- owner：`exec-answer`（Go：engine/chat/genapi 接线）+ `exec-webui`（S19 UI）+ `content-audit`（design/document s19）；lead 真栈 YuE2
- 验收：lead；基线 main `a37466b81`

## 现状

- S19 = `KindFinalVersions`；`lessonrun.Engine.Versions`（`VersionsRenderer`，生产 `lessonrender`）生成 **A/B 两版**（A 中性键盘/B EP1）；`Preference`/`c-s19-choice` 记录偏好；设计 guidance 明写「两版」。
- YuE2 已在 `agent/internal/genapi`：`yue-local` provider（`E:/AI/YuE2/yue-server.exe`）、`YuePrepareRequest`（学生 score→ABC、Vocal 休止=器乐、style tags）、`gen.generate`、`yue_twostage`/result path；**S19 没接**。

## 目标

S19 取学员八小节 MIDI（答题三/最终作）→ `YuePrepareRequest`（score→ABC、器乐 recipe）→ `gen.generate`（yue-local）→ **一条**生成音频 → 播放；**去掉 A/B 两版与偏好选择**；`c-s19-choice` 改为「听过生成的一版（或生成失败如实披露）」；生成中显示进度/可取消；生成失败 fail-honest（不伪造第二条）。

## 分工/文件域

- Go（exec-answer）：`lessonrun` 的 `Versions`/`Preference`/`KindFinalVersions` 改为 YuE2 单版；`chat` 的 versions 端点/`genapi` 接线；`lessonrender` 旧两版路径下线或保留仅测试；`genapi` 复用（不改 provider 配置）；测试。
- WebUI（exec-webui）：S19 面板从 A/B 播放+偏好 → 一条生成（生成中/成功播放/失败重试），去掉偏好 UI；测试。
- 内容（content-audit）：design/document s19 标题/task/guidance/`music_task`/`final_deliverable`/`complete_when`/bank `c-s19-choice` 改为单版 YuE2；文档 s20 摘要相应。
- 真栈（lead）：启动 `E:/AI/YuE2`（若未运行）→ 620/609-A 到 s19 → 生成一条 → 播放；记录时延/失败面。

## 验收

- Go/UI tests 0；S19 不再出现 A/B/偏好；真栈 YuE2 一条音频可听；用户复测通过 → 1.1 包。
- 边界：YuE2 单进程单模型；生成时延可能长（UI 进度/取消）；歌词/风格按 `YuePrepareRequest` 的器乐 recipe 缺省，若用户另有指定再调。

## 内容回执（content-audit，2026-12-05 22:5x）

- design/document s19：标题/task/guidance/teach 改为「听 YuE2 生成的一版」；生成进度/可取消、失败如实披露（不伪造第二版），去掉 A/B 与偏好文案。
- design/document brief `music_task`/`final_deliverable`：成曲一版（YuE2）、课堂摘要；s20 摘要随 `final_deliverable` 同步。
- design `c-s19-choice` criterion：听过 YuE2 生成的一版（或生成失败如实披露，不伪造第二版）；`complete_when: [c-s19-choice]` 不变。
- document s19 删除 `versions`/`version_a`/`version_b`（A/B 预设）与偏好字段。
- 未改 `reference_notes`/判分/readings；v1 数据保留。
- 内容守卫/618 doc struct 增 s19/s20 断言（YuE2、无两版/偏好、versions 空、c-s19-choice）。
- 测试：`internal/lessonbank` **0**；`legamedesign`/`legameassembly` 当前被 exec-answer 正在改的 `lessonrun/versions.go`（`TimbreA/TimbreB/Versions` 未定义）与 legacy `lessondoc` 仍要求 `version_a/version_b` 挡住，属 Go 线；Go 落定后复跑。
- `npm` 由 exec-webui；真栈 YuE2 由 lead；未 commit。

## 复核（content-audit，2026-12-05 23:2x）

- `lesson-document.v0.yaml` 的 brief 位于顶层 `brief:`（`music_task`/`final_deliverable` 已是「成曲一版（YuE2）/ 课堂摘要」）；此前 guard 读 `doc.Course.MusicTask`（空）。
- 已把 618 `unit2LessonDocument` 增顶层 `Brief`，`TestUnit2ContentGuard` 改读 `doc.Brief`；`go test ./internal/legamedesign` **0**。
- `legameassembly` 的 legacy `lessondoc` 仍要求 `final_versions` 有 `version_a/version_b`（Go 线，exec-answer 放行）；内容不再有 A/B。
- 未 commit；`git diff --check` 0。
