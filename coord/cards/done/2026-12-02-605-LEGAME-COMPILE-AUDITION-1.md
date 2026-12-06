# 605 LEGAME-COMPILE-AUDITION-1（S2）：设计源 → 卡 + 侧车 audition plan（音频/answer_track/乐器/FX）

- 发卡：lead（2026-12-02，架构主线 S2）
- 依据：[603 S1 裁定](../rulings/2026-12-02-603-LEGAME-FORMAT-V1-1-pass.md)；[583 审计](../runs/583-LEGAME-GENERIC-AUDIT-1/REPORT.md) S2；[584](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md) / [604](../runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md) 勘察。
- 派发确认：已确认（用户「按展后阶段全速做，架构最优先」）。
- 验收负责人：lead。
- 优先级 / 依赖：**P0 架构 S2** / 依赖 S1（已合入）。
- owner：`legamefmt603`（S1 同线续任；worktree `D:/Vit_DAW_wt_legamecompile605`，分支 `pc-legame-compile-605`，基线 `a44d0437a`）。

## 目标（只编译，不接运行时）

把 S1 的新格式编译为：

1. **现有卡 `vit.level_card.v0` 本体不动**（KnownFields fail-closed；不新增卡字段/资产 kind）。
2. **新增侧车** `vit.legame_audition_plan.v0`（JSON，随卡目录；例如 `cards/<id>.audition.plan.json`）：
   - `instruments[]`（id/plugin/preset_file/sha/display_name）
   - `fx_chains[]`（id/slots 按信号序：plugin/preset/params/display_name）
   - `tracks[]`（id/name/role/initial_material/source_kind/material/instrument/fx_chain）
   - `nodes[]`（node_id；`audition{source_kind, material?, step?, track?, instrument?, chain?, bars?, transport{loop,start_seconds,end_seconds,stop}, switchable[], produces_audio_asset:false}`）
   - `assets[]`（MIDI：引用卡 assets 的 midi_reference；音频：`audio_clip` {file,sha256,material_id}，**不写进卡 assets**）
   - `runtime_operations[]`（assemble_track/switch_fx + 命令闭集）
   - `produces_audio_asset` 恒 false
   - 秒域：`bars`/拍窗口按 `workspace.timing.tempo_bpm` 换算；`answer_track` 用步骤的 answer_window（End=0 开窗先留空/运行期由 AnswerClip 回执定尾，不猜）。
3. **编译准入**：`playableMaterialKinds` 扩 `audio`；audio 材料校验文件存在+扩展名 wav/aif/aiff/flac/mp3+sha256（不解析 SMF）；MIDI 仍走现有 T-13。answer_track 源不产资产，只编译 node→step 绑定。
4. **装配输入**：`runtime_operations` 进侧车；`workspace.tracks[].instrument/fx_chain` 进侧车；`initial_material` 为 audio 时侧车记录 `source_kind=material_audio`（卡 `preload` 保持 v0 语义，不为 audio 新造卡资产）。
5. **缓存/清单**：侧车内容进编译缓存键/装配输入哈希（`projectpackage/legame.go` 的 compile manifest/缓存键），侧车变→重编译；导入时侧车随 `legame/{cards}` 进包。
6. **黄金编译测试**：S1 四示例（MIDI 材料/音频材料/answer_track/白页）能编译出预期侧车/资产；旧 `design.v1.yaml` 编译结果不变（卡/资产逐字节或结构化 diff）；缺 tempo/budget 的示例在测试里用覆盖参数（R5 不变）。

## 文件域

- `agent/internal/legamedesign/{compile.go,compile_card.go,compile_tables.go,types.go?}` + `_test.go`/testdata
- `agent/internal/projectpackage/legame.go`（侧车落盘/缓存键/清单）+ `_test.go`
- `coord/runs/605-LEGAME-COMPILE-AUDITION-1/`
- **不改** `edu/lesson_card.go` 的卡 v0 字段/校验、`lessonrun`/`chat`/`webui`/内核；不接 runtime；不改 `docs/LEGAME_DESIGN_CONTRACT_V0.md`。

## 自动门

- `go build ./...`
- `go test ./internal/legamedesign ./internal/projectpackage -count=1`
- 黄金测试：四示例侧车快照；旧 design.v1 卡/资产不变；缺 tempo/budget 的示例在测试覆盖参数下编译 0E。
- `go vet -unsafeptr=false ./internal/legamedesign ./internal/projectpackage`
- 先红后绿（侧车/音频准入/answer_track 绑定）。

## 停止条件

- 必须改 `vit.level_card.v0` 本体才能承载；必须改 runtime/chat；旧 `design.v1.yaml` 编译结果变化；必需字段口径冲突 → 停手上报。

## 端测边界

零栈 Go 单测；无真栈面。S3 才接 `auditionnode`/HTTP/UI/真栈。

## 领取 / 回执 / 验收

- 领取：2026-12-02 21:52（UTC+8）；基线 `fc9733e8f`（工作树领取时干净）；owner `legamefmt603`
  （S1 同线续任 / DSH 实现子代理，PC）；分支 `pc-legame-compile-605`；worktree
  `D:/Vit_DAW_wt_legamecompile605`；任务板 `task-16`。
- 回执（完整证据 `coord/runs/605-LEGAME-COMPILE-AUDITION-1/README.md`）：
  - commit：`5b6002894`（分支 `pc-legame-compile-605`，基线 `fc9733e8f`）；本卡回执/归档 commit 紧随其后。
  - 侧车 schema：`vit.legame_audition_plan.v0`（JSON，`cards/<id>.audition.plan.json`）——
    instruments/fx_chains(按信号序槽位)/tracks(initial_material 的 midi/audio source_kind)/
    nodes(audition source_kind 四值 + transport 秒域)/assets(midi_reference 与卡对应；audio_clip
    仅侧车不写卡)/runtime_operations；`produces_audio_asset` 恒 false；秒域按 tempo 换算，
    answer_track End=0 开窗留运行期定尾。
  - 示例/黄金：S1 四示例 plan-only 快照 `agent/internal/legamedesign/testdata/format-v1/expected-plans/`
    （MIDI/audio/answer_track/白页各一份，逐字节金测 + 确定性）；端到端示例+最小编译必需段用 R5
    覆盖参数编译 0E（侧车落盘/manifest 侧车 sha/缓存命中/手改拒绝/缺失重编译/改窗重建秒域）。
  - 音频断言：`playableMaterialKinds` 扩 audio；文件存在+扩展名+sha256（不解析 SMF/不做解码）；
    audio_clip 只进侧车、卡 assets/notes 为空、卡 preload 保持 v0 语义=null。
  - answer_track 断言：只编译 step 绑定（`source_kind=answer_track`+`step=n1-write`），不产 assets，
    instrument/chain/switchable 进侧车，transport End=0 开窗。
  - 黄金 diff（旧 design.v1）：卡 yaml sha256=`f4ee46ab…a74e0`（len 12712）逐字节不变、2 份准入
    MIDI sha 不变、W 清单 23；新增仅侧车（旧设计 assets=2 midi_reference、无 audio/audition）。
  - 缓存/清单/包：版本 bump 使旧缓存重编译；manifest 增 audition_plan_file/sha256；侧车 sha 进
    装配输入哈希；`VerifyCompiled` 侧车缺失/手改 fail-closed；`projectpackage` 导入侧车随
    legame/{cards} 进包并回填 `AuditionPlanRel/AuditionPlanPath`。
  - 命令 exit code（`cd agent`）：`go build ./...` **0**；`go test ./internal/legamedesign -count=1`
    **0**；`go test ./internal/projectpackage -count=1` **0**；`go vet -unsafeptr=false
    ./internal/legamedesign ./internal/projectpackage` **0**。
  - 顺带修复 S1 干净检出缺陷：`testdata/format-v1/assets/audio/reference.wav` 被 `.gitignore *.wav`
    忽略未入库（`git add -f` 补跟踪）；format 测试对 CRLF 检出归一比较（autocrlf=true）。
  - 未做/边界：卡 v0 本体不动；不接 runtime/HTTP/UI/chat/webui/内核（S3）；白页 0 节点示例编译
    fail-closed（卡 v0 需 nodes/done_when，S5 才放宽；plan-only 入口出白页快照）；audio 的 catalog
    核验口径未查清故 S2 不要求 catalog；projectpackage 重编译路径沿用 first-course 登记表
    （工程包不持久化自定义判定表，S1/S2 既有边界）；`LoadCompiledCard` 未校验侧车（缓存门
    `VerifyCompiled` 已校验，S3 装载侧车时按 manifest sha 复核）；不改冻结 V0 契约文档。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-605-LEGAME-COMPILE-AUDITION-1-pass.md](../../rulings/2026-12-02-605-LEGAME-COMPILE-AUDITION-1-pass.md)。
- lead 独立门禁：go build 0；`go test ./internal/legamedesign` 1.775s 0；`go test ./internal/projectpackage` 1.852s 0；vet 0。
- 合入：`5b6002894` + `eef681036`（main `aa5898534`/`fa1a629e6`）。侧车 schema/四示例金测/旧 design.v1 卡 sha 不变均已核。
- 边界：卡 v0 未动；answer_track 的 step 是通用 flow 节点（课程线 R1 仍用 `AnswerClip`）；白页走既有编译入口仍 fail-closed；S3a 返听运行时下一卡。

