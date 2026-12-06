# 603 LEGAME-FORMAT-V1-1（S1）验收裁定

- 日期：2026-12-02
- 卡：[603](../cards/done/2026-12-02-603-LEGAME-FORMAT-V1-1.md)
- 执行：`legamefmt603`；分支 `pc-legame-format-603`；实现 `ec1863d5e` + 卡 `885c49054` + 增量 `10f974a9e`/`07b5158c0`
- 合入：main `7755480f1` / `0f1dbc1e8` / `10b19d615` / `e99b72654`（cherry-pick）
- 验收：**PASS（S1）**

## 一、改动复核

- **材料形态中立**：`MaterialKinds` 补 `audio`（7 值全保留）；`AuditionSourceKinds` 四值 `material_midi|material_audio|answer_track|track`；`AudioMaterialExtensions` wav/aif/aiff/flac/mp3。
- **新词汇**：`instruments[]`（plugin/preset_file/sha/display_name）、`fx_chains[]`（槽位按信号序）、`tracks[].instrument/fx_chain`、节点 `audition`（source_kind/来源/材料或 step/track/instrument/chain/bars/transport/switchable/produces_audio_asset 恒 false）、`asks[]`、`answer{grid,durations}`、`persona`、`runtime_operations[]`。
- **必需段最小化**：schema_version/id/title/materials 非空；flow 0..N 白页合法；objectives/checks/workspace/complete_when 可缺省。
- **校验**：E-AUD（source_kind/来源混写/材料-kind 不匹配/audio 不得 instrument/槽位格式/produces_audio_asset）、E-MAT（preset 路径+sha、audio 扩展名）、E-REF/E-REQ/E-SCHEMA；`instrument_preset`/`fx_bypass` 降 W；`ValidateAssetFiles` 显式 IO。
- **写边界 B**：`runtime_operations.commands` 闭集含 `add_track/rename_track/import_midi_to_track/import_media_to_track/instantiate_plugin/rack_add_node/delete_plugin/set_plugin_param`；不进 CAP-BRIDGE write_boundary。
- 示例 4 份：MIDI 试听、音频（原曲）试听、answer_track 返听、白页 0 节点；旧 `design.v1.yaml` 仍 0 E。
- 草案：`coord/decisions/2026-12-02-legame-format-v1-draft.md`（273 行，未覆盖冻结 V0 契约）。

## 二、独立门禁（lead）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/legamedesign -count=1` | **0**（1.638s） |
| `go vet -unsafeptr=false ./internal/legamedesign` | **0** |
| `go test ./internal/projectpackage -count=1` | **0**（1.673s，执行侧附加） |

- 首轮复核发现 `runtime_operations.commands` 缺 `import_media_to_track`/`rename_track`，已打回由同线补 `10f974a9e`；补后门禁全 0，音频示例含 `assemble_track: add_track+rename_track+import_media_to_track`。
- 执行侧红→绿：`TestFormatV1` 修前 exit 1 → 修后 PASS；既有 legamedesign 测试仅按 S1 新口径更新（非弱化）。

## 三、边界

- S1 只做格式/校验器/示例：**未接 Compile 卡映射/侧车/runtime/webui/内核**（S2/S3）。
- `runtime_operations` 是格式声明，不是执行；装配/换 FX 运行时在 S3。
- 白页在既有编译入口仍受 R5+映射前置门拒绝（S2/S5 扩展）。
- preset 存在性只在显式 `ValidateAssetFiles` 检查，非 Parse 自动 IO。
- 零栈单测，无真栈面。

## 四、后续

- **S2**：设计源 → 卡 + `vit.legame_audition_plan.v0` 侧车；audio 材料/answer_track 步骤绑定；不改 `vit.level_card.v0` 本体；缓存键含侧车哈希。
- **S3**：runtime `auditionnode`；先 R1 返听（answer_track），再 A1 音频材料、MIDI 材料；零 `start_render`/`play_material`；顺带修 `edu_jam_chat.go:1699→1725` 自递归。
- **S4**：淘汰 wav 试听调用点；成曲两版同轨切链/A-B；真栈耳听。
- 本卡关闭；不改 583/584/604 的口径。
