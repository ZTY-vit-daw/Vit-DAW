# 605 LEGAME-COMPILE-AUDITION-1（S2）验收裁定

- 日期：2026-12-02
- 卡：[605](../cards/done/2026-12-02-605-LEGAME-COMPILE-AUDITION-1.md)
- 执行：`legamefmt603`；分支 `pc-legame-compile-605`；实现 `5b6002894` + 卡 `eef681036`
- 合入：main `aa5898534` + `fa1a629e6`（cherry-pick）
- 验收：**PASS（S2）**

## 一、改动复核

- 新增侧车 `vit.legame_audition_plan.v0`：`cards/<id>.audition.plan.json`，随卡/manifest 同目录进包。含 `instruments`（preset sha 物化）、`fx_chains`（槽位按信号序）、`tracks`（initial_material → source_kind material_midi/material_audio）、`nodes.audition`（source_kind 四值 + material/step/track/instrument/chain/bars + transport 秒域 + switchable）、`assets`（MIDI 引用卡 midi_reference；audio `audio_clip` 只在侧车）、`runtime_operations`；`produces_audio_asset` 恒 false。
- **卡 `vit.level_card.v0` 本体未动**：audio 不进卡 assets、卡 preload 保持 v0 语义（null）；answer_track 只编译 step 绑定、零资产。
- 编译准入：`playableMaterialKinds` 扩 `audio`（文件存在+扩展名 wav/aif/aiff/flac/mp3+sha256，不解析 SMF）；旧 `design.v1` 卡 yaml sha `f4ee46ab…` 逐字节不变、2 份 MIDI sha 不变（W=23）。
- 黄金：四示例 plan-only 快照（MIDI/音频/answer_track/白页）；端到端编译 0E、侧车落盘/manifest sha/缓存命中/手改拒绝/缺失重编译/改窗重建。
- 侧车进缓存键/清单/包；旧设计无音频/audition，仅新增侧车。

## 二、独立门禁（lead）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/legamedesign -count=1` | **0**（1.775s） |
| `go test ./internal/projectpackage -count=1` | **0**（1.852s） |
| `go vet -unsafeptr=false` 两包 | **0** |

- 执行侧红→绿日志在 `coord/runs/605-LEGAME-COMPILE-AUDITION-1/`。
- 顺带修 S1 干净检出缺陷：`reference.wav`（44 B 占位）被 `.gitignore *.wav` 忽略，已 `git add -f` 入库；format 测试对 CRLF 检出归一。

## 三、边界

- **answer_track 的 `step` 是通用 flow 节点 id**（如 `n1-write`），不是 lessonrun 的 `s18_reference`；当前课程线 R1 返听仍用 `Engine.AnswerClip(lesson step)`，不依赖该侧车。S5 课程设计源化时再做适配。
- 白页 0 节点：plan-only 入口可出白页侧车快照；走既有编译入口仍 fail-closed（卡 v0 需 nodes/done_when），S5 才放宽。
- audio 材料 catalog 核验口径未查清，S2 不要求 catalog；projectpackage 重编译沿用 first-course 登记表（自定义表不持久化，既有边界）；`LoadCompiledCard` 未校验侧车，缓存门 `VerifyCompiled` 已校验，S3 装载时按 manifest sha 复核。
- 零栈 Go 单测；无 runtime/HTTP/UI/chat/webui/内核/真栈。

## 四、后续

- **S3a（R1 返听，下一步）**：`auditionnode` runtime + `/agent/legame/audition/*` + 实践步「听听我写的」按钮；`AnswerClip` 定位 → 答题轨挂 Surge + 可选 FX → loop/play → 改音重读再播；零 `start_render`/`play_material`；顺带修 `edu_jam_chat.go:1699→1725` 自递归；真栈探针由 lead 跑。
- **S3b**：A1 音频材料（audition plan 的 material_audio/audio_clip）与 MIDI 材料（material_midi）运行时；FX 切换/开关；随后 S4 淘汰 wav 调用点、成曲两版同轨切链。
- 本卡关闭；不改 603/584/604 的口径。
