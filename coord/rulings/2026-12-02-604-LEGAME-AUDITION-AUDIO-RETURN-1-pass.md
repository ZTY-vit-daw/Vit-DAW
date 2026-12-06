# 604 LEGAME-AUDITION-AUDIO-RETURN-1 验收裁定（勘察）

- 日期：2026-12-02
- 卡：[604](../cards/done/2026-12-02-604-LEGAME-AUDITION-AUDIO-RETURN-1.md)
- 执行：`audition584`（只读勘察；主检出只读，无 worktree/构建/栈/commit）
- 报告：[REPORT.md](../runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md)（180 行）+ `capability-table.csv`（26 数据行）
- 验收：**PASS（勘察段）**；实现未做

## 一、抽查锚点（lead 亲核）

| 锚点 | 核对结果 |
|---|---|
| `legamedesign/types.go:48` `MaterialKinds` | 属实：`text/image/symbolic_reference/midi_or_audio/midi/material_group`，**无 `audio`** |
| `legamedesign/compile_tables.go:308` `playableMaterialKinds` | 属实：只 `{midi, midi_or_audio}` |
| `lessonrun/answer_clip.go:64` `AnswerClip` | 属实：按 step 的 AnswerTrack+JudgeWindow 从 `get_project_state` 命中 clip |
| `ImportService.cpp:1096` `import_media_to_track` | 属实：audio 导入回 clip_id |
| `lessonpreset/preset.go:43-46` 答题轨 A1 | 属实：只 add/rename/mute，**不挂乐器** |
| `capability-table.csv` | 26 数据行（+表头），能力项/现有/缺口/最小改法 |

## 二、结论

- **材料形态中立**：MIDI 材料不是唯一；音频（原曲音频等）是正式材料。当前格式缺 `materials.kind=audio`，编译准入只认 midi/midi_or_audio。
- **音频材料路径**：`import_media_to_track`/`import_audio`/`add_audio_clip`/`import_folder_as_stems` 等命令现成，audio 轨 + FX 链 + transport 可复用同一套；与 MIDI 差异=**无乐器、无 SMF 保真读回、需媒体自包含**。真正缺口=活工程内单文件导入不消费 `media_copy_policy`（只有 `import_folder_as_stems` 与 `save_project_copy` 有复制+相对绑定），最小改法=给单文件导入加 `media_copy_policy` 或运行期自复制。
- **答题轨返听**：定位链路已现成（`AnswerClip`，真栈命中过 clip 1022、webui 562 在用）；**最大缺口=答题轨没有乐器**（A1 只 add/rename/mute，`add_track` 只挂 volume/pan/level meter），默认课程不设 loop、无 auto-play；所以今天只能等 s19 离线渲染 wav。返听装配可复用 584 的 Surge/FX/transport + `LoopSeconds`，**不需内核新命令、不渲染**。
- **最小切片**：
  - **A1 音频**：`add_track`+`import_media_to_track`（包内原曲）→挂 Pro-R→loop/seek/play（RTLEVEL 非静音）→停播删 FX 换第二 FX 再播；探针零 `start_render`。
  - **R1 返听**：进实践步→`AnswerClip` 定位→答题轨 rack 挂 Surge+soft-keys→(可选 FX)→`LoopSeconds(answer_window)`+play→改一个音（`apply_midi_note_patch`）→stop 重读 notes→再播；断言音符变+仍非静音，零 `start_render`/`play_material`。
- **格式/侧车**：`audition.source_kind ∈ {material_midi, material_audio, answer_track, track}`；`instrument` 仅 MIDI 语义，`material_audio` 出现 instrument=E；`produces_audio_asset` 恒 false；audio 资产 `audio_clip`（file+sha256，无 notes_ref）；answer_track 只编译步骤绑定。
- **S1/S2/S3 回填**：S1 加 `audio` kind + source_kind/answer_track + 示例；S2 扩 `playableMaterialKinds`、audio 资产、answer_track 步骤绑定、sidecar；S3 分 MIDI/audio/answer_track 三支，返听分支不渲染、不等 s19。

## 三、残余/未查清（接受）

- 音频轨 insert FX→实时播放无单独现役证据；活工程媒体相对绑定/复制未查清；A2 重入是否保留返听挂载的插件未验；返听“声音随改音变化”只能证音符变+非静音，听感需耳/测量型 render 差分；audio 材料 catalog 核验口径未查；s19 改实时切链后的指纹/偏好/证据面待设计；工程迁移重开 `playback_source_valid` 未实测。
- 返听与成曲两版：s19 建议改为同一答题轨两套链实时切 A/B，迁移期 wav 保留兜底，用户耳听后再删。
- 本卡只读，未改产品；S2/S3 实现补运行证据。

## 四、处置

- 604 收口 PASS；604 的 source_kind/audio/answer_track 口径与 584 的 MIDI 路径合并为 S2/S3 的输入。
- **S1 格式继续**：加 `audio` kind、`source_kind` 四值、instrument 仅 MIDI、`produces_audio_asset:false`、音频/返听示例。
- **S2**：编译 audio_clip 资产 + answer_track 步骤绑定 + sidecar；**S3**：先 R1 返听（第一用户可见），再 A1 音频、MIDI 材料；S3 前修 `edu_jam_chat.go:1699→1725` 自递归。
- 不改 583/584/603 的口径；以本裁定补充「材料不限于 MIDI」。
