# vit.legame_design.v0 格式修订草案（S1 / 603 LEGAME-FORMAT-V1-1）

- 状态：**草案（S1 交付；待人读/评审，未覆盖冻结的 V0 契约）**。本文件是格式修订的**人+agent 可读说明**；
  生产解析/校验已按本草案在 `agent/internal/legamedesign` 落地（603 S1），但 **`docs/LEGAME_DESIGN_CONTRACT_V0.md`
  （v0-frozen）原样不动**——修订被接受后另走契约修订卡（改契约+覆盖核验+本草案升格）。
- owner：`legamefmt603`（603 实现子代理）/ 验收：lead；日期 2026-12-02（架构主线 S1）。
- 依据：[603 卡](../../cards/todo/2026-12-02-603-LEGAME-FORMAT-V1-1.md)、[583 审计](../../runs/583-LEGAME-GENERIC-AUDIT-1/REPORT.md)
  §3.2/§3.4/§6 S1、[584 试听 MIDI 勘察](../../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md)、
  用户 2026-12-02「按展后阶段全速做，架构重排最优先；试听=DAW MIDI 轨+可切换效果器链」及 21:3x 更正
  （材料不只有 MIDI；audition 三类来源；audio 源不需要 instrument；至少三份示例）、
  604 音频/返听勘察三条补充（audio kind/扩展名；source_kind 四值 + produces_audio_asset 恒 false；
  audio_clip/answer_track 编译注记）。
- 范围：**只做格式/校验器/示例**。不改 lessonrun/edu/chat/内核/webui，不接 Compile 卡映射（S2）。

## 0. 一句话口径

`vit.legame_design.v0` 扩展为“**最小骨架 + 可引用词汇**”：必需段只有 4 段；`instruments`/`fx_chains`/
`audition`/`asks`/`answer`/`persona`/`runtime_operations` 全部**可选、可引用、非必经环节**。
**试听=DAW MIDI 轨/音频轨 + 乐器 + FX 链，不是 wav**；一个乐局可以完全没有试听，也可以是白页（0 节点）。

## 1. 必需段最小化（与 V0 冻结契约的差异）

| 段 | V0 冻结契约（旧） | 603 S1 修订 |
|---|---|---|
| `schema_version` | 必填 | **必填**（唯一版本键；启用判定仍在项目包元数据） |
| `id` / `title` | 可选（编译期才 E） | **必填且非空**（E-REQ） |
| `materials` | 必填非空 | **必填非空**（E-REQ；kind 全闭集，见 §2.1） |
| `objectives` | 必填非空 | **可缺省** |
| `checks` | 必填非空 | **可缺省** |
| `flow` | 必填且 nodes 非空 | **可缺省；声明时 0..N 节点（白页合法）**；`progression` 声明 flow 时仍必填 |
| `workspace.regions` | 必填非空 | **可缺省** |
| `flow.nodes[].complete_when` | 必填非空 | **可缺省**（纯对话/纯试听环合法；非空时引用/映射规则不变） |
| 其余段 | 见契约 §4 | 一律**可缺省**，不强制固定环节模板/版式 |

**旧文档兼容**：既有 `vit.legame_design.v0` 文档（`coord/lesson-designs/music-creation-unit2/design.v1.yaml`
与 `agent/internal/legamedesign/testdata/design.v1.yaml`）字段全部保留、仍解析/校验通过（0 E 与既有 W/I 不变）。
不新增固定环节模板校验；不把“白页 0 节点”当错误。

## 2. 新词汇（全部 additive、可选、可引用）

### 2.1 材料 `materials[]`（不只有 MIDI）

`kind` 闭集保留 V0 六值并**补 `audio`**（共 7）：
`text | image | symbolic_reference | midi | audio | midi_or_audio | material_group`。

- `file` 仍为可空包内 POSIX 相对路径；`file: null` = 登记未备料（W-MAT，不阻塞编译）。
- 用户可按设计需求用原曲音频（`audio`）等；**MIDI 不是唯一/必需材料**，只是本次实验材料。
- 试听节点引用的材料须为可加载 kind：`midi | audio | midi_or_audio`（否则 E-AUD）。
- **audio 材料文件形态校验（604 S1）**：`kind: audio` 且 file 非空时，扩展名须 ∈
  `{wav, aif, aiff, flac, mp3}`（大小写不敏感；只做形态检查，**不做 SMF/音频解码/听核**，
  解码与听核在装配/运行期）；文件存在性由 `ValidateAssetFiles`/装配期 MAT-FILE 检查。
- `midi_or_audio` 保留（过渡材料），不做扩展名约束。

### 2.2 乐器 `instruments[]`（顶层可选）

```yaml
instruments:
  - id: keys-soft                  # 必填，段内唯一（E-REF）
    plugin: "VST3-Surge XT-1e1bcfb-190e4fbd"  # 必填：插件标识 token
    preset_file: assets/presets/soft-keys.fxp  # 可选：包内 POSIX 相对路径（MAT-PATH/E-MAT）
    preset_sha256: "<64 位小写十六进制>"        # 可选；声明则必须同时有 preset_file，装配期对账
    display_name: 中性键盘           # 必填：显示名
```

乐器**只对 MIDI 源有意义**（MIDI 材料 / 答题轨返听 / MIDI 工程轨）；audio 源不声明乐器。

### 2.3 效果器链 `fx_chains[]`（顶层可选；槽位按信号序）

```yaml
fx_chains:
  - id: chain-hall                 # 必填，段内唯一
    display_name: 大厅混响链        # 必填
    slots:                         # 信号序=列表顺序；空 slots=直通链（A/B 的“不加效果器”基线）
      - id: slot-reverb            # 必填，链内唯一（E-AUD 槽位格式）
        plugin: "VST3-FabFilter Pro-R-4a9c6a0"  # 必填
        preset_file: assets/presets/pro-r-hall.fxp  # 可选
        preset_sha256: "<64 hex>"  # 可选，须绑定 preset_file
        params: {mix: 0.3}         # 可选：参数名→归一值（有限数；E-AUD）
```

引用：`workspace.tracks[].instrument`（⊆ instruments[].id）、`workspace.tracks[].fx_chain`（⊆ fx_chains[].id），
节点 `audition.instrument/chain` 同理。**不强制所有轨都有乐器**；audio 轨通常只有 `initial_material`/`fx_chain`。

### 2.4 试听 facet `flow.nodes[].audition`（可选；不是新环节类型）

试听是**通用 flow 节点的可选 facet**，不新增环节类型；**试听=DAW MIDI 轨/音频轨+乐器+FX 链，不是 wav**；
**`produces_audio_asset` 恒 false（试听/返听不产 wav）**。

```yaml
flow:
  progression: ordered
  nodes:
    - id: n1-listen
      title: 听参考动机
      task: 在 DAW 轨上播放参考动机并切换效果器链
      lead: human
      audition:
        source_kind: material_midi    # 必填；四值：material_midi|material_audio|answer_track|track（604）
        material: motif-midi          # source_kind=material_*：⊆ materials[].id
        # step: n1-write              # source_kind=answer_track：⊆ flow.nodes[].id（运行期 AnswerClip 定位）
        # track: reference-track      # source_kind=track：⊆ tracks[].id
        instrument: keys-soft         # 可选；仅 MIDI 语义有意义（material_audio 出现= E-AUD）
        chain: chain-clean            # 可选；MIDI/audio 都可
        bars: [1, 8]                  # 可选小节窗口 [起,止]（1 基；E-AUD 形态）
        transport: {loop: true, stop: user}  # 可选：loop；start=regions[].id 窗口；stop ∈ {user, range_end}
        switchable:                   # 可选：可切换项；kind v0 仅 fx_load
          - {id: sw-chain, kind: fx_load, options: [chain-clean, chain-hall]}
        produces_audio_asset: false   # 恒 false（试听/返听不产 wav；true=E-AUD）
```

- **source_kind 四值（604 勘察口径）**：`material_midi`（MIDI 材料）/ `material_audio`（音频材料）/
  `answer_track`（答题轨返听，用 `{step: <step_id>}` 运行期定位 AnswerClip，不渲染 wav）/ `track`（工程内已有轨）。
  按 source_kind 校验来源引用：material_midi↔材料 kind `midi|midi_or_audio`；material_audio↔`audio|midi_or_audio`；
  answer_track↔`step`（flow.nodes[].id，REF-AUD-STEP）；track↔`track`（tracks[].id）。
  非当前来源的其余来源字段多声明=来源混写（E-AUD）。
- 语义对应（旧卡面词汇）：`range` ≙ `transport.start`（+`bars` 窗口）；`loop` ≙ `transport.loop`；
  `compare/switch` ≙ `switchable[]`；`source` ≙ `source_kind` 四值。
- `switchable.kind`：**v0 只接受 `fx_load`**（换效果器/链）。`instrument_preset` / `fx_bypass` 内核当前
  无对应命令（`plugin_load_preset` 未实现、无 bypass 命令，见 584 §2.2/§2.3），**出 W-CHK 降级诊断、不生效**
  （不静默、不冒充可用）；其他取值 E-SCHEMA。
- `switchable` 需要链上下文：`audition.chain`；`track` 来源也可用来源轨的 `fx_chain`；`answer_track`/material
  来源须显式 `audition.chain`（否则 E-AUD）。
- **audio 材料源不得声明 `instrument`**（E-AUD；音频不经乐器）；`midi_or_audio` 允许声明（过渡材料）。
  `instrument` 只对 `material_midi`/`answer_track`/MIDI `track` 语义有意义。
- **`answer_track` 返听**直接播工程内学生答题轨的 MIDI clip + 乐器/FX，**不渲染 wav、不等 s19**（604/S3 口径）。

### 2.5 题面 `flow.nodes[].asks[]`（可选）

```yaml
asks:
  - {id: q1, question: 这段旋律用了哪种进行？, options: [级进, 跳进]}  # 内联题面
  - {id: q2, ref: "bank#q2"}                                        # 题库/题面引用（装配期解析）
```

`ref` 与 `question` **恰选一种**（E-REQ）；id 节点内唯一（E-REF）；`options` 可选。

### 2.6 作答约束 `flow.nodes[].answer`（可选；沿用 566 词汇）

```yaml
answer:
  grid: eighth                       # 闭集 {eighth, sixteenth}
  durations: [quarter, eighth]       # 闭集 {whole, half, dotted_half, quarter, dotted_quarter,
                                     #        eighth, dotted_eighth, sixteenth}；不重复
```

### 2.7 人设 `persona`（顶层可选）

```yaml
persona:
  name: 和弦老师
  style: 先听再讲，每次只给一条可操作的提示
  greeting: 我们先用 MIDI 轨听一遍，再决定要不要加效果器。
  # 或 form/source：form=卡 persona_slot.form；source=人设文件（包内相对路径，MAT-PATH/E-MAT）
```

persona 若声明须至少含一项内容（否则 E-REQ）；`id` 可选（映射 persona_slot.id，S2）。编译落卡
`persona_slot`（S2）、运行时注入（S3）。

### 2.8 装配/换 FX 操作 `runtime_operations[]`（顶层可选；lead 裁定 B）

```yaml
runtime_operations:            # 装配/换 FX 的确定性 runtime 操作；不进 CAP-BRIDGE write_boundary / LLM 写面
  - id: assemble-audition
    kind: assemble_track       # 闭集 {assemble_track, switch_fx}
    node: n1-listen            # 可选 ⊆ flow.nodes[].id
    track: reference-track     # 可选 ⊆ workspace.tracks[].id
    commands: [add_track, import_midi_to_track, instantiate_plugin, rack_add_node, set_plugin_param]
```

示例②（音频材料装配）对应 `commands: [add_track, rename_track, import_media_to_track]`。

v0 `commands` 闭集（装配/换 FX 写命令）：`add_track, rename_track, import_midi_to_track,
import_media_to_track, instantiate_plugin, rack_add_node, delete_plugin, set_plugin_param`
（`rename_track`/`import_media_to_track` 为 lead 复核增量：604 音频最小切片=
`add_track + rename_track + import_media_to_track`）。**只读+transport 控制命令**（get_project_state/
list_tracks/get_midi_clip_notes/play/stop/seek/transport_set_loop）**不进本段**，归 CAP-BRIDGE 闭包表
（`audition-midi` 闭包只登记只读+transport 控制——写边界 B）。本段 S1 只做格式+校验，S2 才接编译。

## 3. 校验规则增量（E/W/I）

规则号沿用 V0 §5.2；**新增 E-AUD**。源校验（Parse/Validate）保持零 IO。

| 规则 | 触发 | 示例诊断路径 |
|---|---|---|
| E-REQ（最小化） | `id`/`title` 为空；`materials` 缺失/空 | `id` / `title` / `materials` |
| E-REQ（新词汇必填） | instrument `plugin`/`display_name`；fx_chain `display_name`；slot 必填位；switchable id/kind/options；题面 id 与 ref/question 恰一；runtime op kind/commands；persona 非空；transport.start 空串 | 对应字段路径 |
| E-SCHEMA | 未知字段（KnownFields fail-closed）；枚举外：`answer.grid/durations`、`switchable.kind`、`transport.stop`、`runtime_operations.kind/commands`、材料 kind | 对应字段路径 |
| E-REF | instrument/fx_chain/material/region/node/track 悬空引用与段内 id 重复：`REF-TRACK-INST`/`REF-TRACK-FX`/`REF-AUD-TRACK`/`REF-AUD-MAT`/`REF-AUD-INST`/`REF-AUD-FX`/`REF-AUD-REGION`/`REF-AUD-SW`/`REF-OP-NODE`/`REF-OP-TRACK`、slot id 重复 | 对应引用项 |
| E-MAT | preset 路径（MAT-PATH：绝对路径/`..`/反斜杠/空串）；`preset_sha256` 形态非法或未绑定 preset_file；persona.source 路径；**audio 材料扩展名/clip 形态**（须 wav/aif/aiff/flac/mp3） | `instruments[i].preset_file` / `materials[i].file` 等 |
| E-AUD | `source_kind` 必填/四值以外（E-REQ/E-SCHEMA）；来源字段与 source_kind 混写；材料 kind 与 source_kind 不匹配；audio 材料声明 instrument；`produces_audio_asset: true`；switchable 缺链上下文；槽位格式（id/plugin/params）；bars 形态 | `flow.nodes[i].audition...` / `fx_chains[i].slots[k]...` |
| E-CAP | 既有：required capability 无闭包登记（表由 S2/装配接线；S1 保持表接口 stub 语义） | `capability_requests[i]` |
| W-CHK | 既有判定面映射降级；**新增**：`switchable.kind=instrument_preset/fx_bypass` 内核无命令→降级不生效 | `...switchable[k].kind` |
| W-MAT | 既有：file:null 未备料 / source 未听核待转写 等 | `materials[i].file` |
| I-NOTE | 既有设计层字段提示；**新增**：`runtime_operations` 不进写边界提示 | `runtime_operations` |

**显式 IO 检查入口（新增，不自动调用）**：`ValidateAssetFiles(d, sourceDir)` 检查
materials/preset/persona 文件存在性（MAT-FILE：缺失/目录/不可读=E-MAT）并对声明的 preset_sha256
做 sha256 对账（不匹配=E-MAT）。设计期检查器用；Parse/Validate 仍零 IO，装配期 MAT-FILE 收口不变。

## 4. 示例（S1 交付，随测试读入校验）

| 示例 | 路径 | 演示 |
|---|---|---|
| ① MIDI 材料试听 | `agent/internal/legamedesign/testdata/format-v1/design-midi-audition.yaml` | `source_kind: material_midi` + MIDI 材料 + 轨上乐器 + 两条 FX 链 + `audition{instrument/chain/transport/switchable}` + `asks/answer/persona/runtime_operations` |
| ② 音频材料（原曲）试听 | `.../testdata/format-v1/design-audio-audition.yaml` | `materials.kind: audio`；`source_kind: material_audio`（**无 instrument**，有 fx_chain/transport）；轨上 audio 材料 |
| ③ 答题轨返听 | `.../testdata/format-v1/design-answer-track.yaml` | 实践节点 + 返听节点：`source_kind: answer_track` + `step: n1-write`（工程内答题轨 MIDI clip + 乐器 + FX，**不渲染 wav、不产音频资产**）+ switchable |
| ④ 白页 | `.../testdata/format-v1/design-blank.yaml` | 仅核心四段；`flow.nodes: []`（0 节点合法） |
| 旧 v0 文档 | `agent/internal/legamedesign/testdata/design.v1.yaml`（= 设计源 revision 3 副本） | 仍 0 E 解析/校验（既有测试守卫） |

示例资产占位（`assets/midi/motif.mid`、`assets/audio/reference.wav`、`assets/presets/*.fxp`、
`assets/symbolic/answer-template.json`）为**格式示例夹具**，仅用于存在性/结构演示；真实素材/听核在装配期。

## 5. 术语表（人+agent 共用）

| 词 | 定义 |
|---|---|
| 设计源 | `vit.legame_design.v0` YAML，人类与 agent 可读的权威；单向编译成运行时卡 |
| 最小骨架 | 仅 `schema_version/id/title/materials` 四段必需；白页（0 节点）合法 |
| 材料 material | 设计源内地址+类型条目（`materials[]`）；MIDI/audio/符号/文本/图片/材料组 |
| 乐器 instrument | 可引用插件定义（plugin 标识 + 可选 preset 文件/sha + 显示名）；仅 MIDI 源有意义 |
| 效果器链 fx_chain | 按信号序的槽位列表（插件/preset/params）；空链=直通；可被轨/试听引用 |
| 槽位 slot | 链内一个效果器位（`fx_chains[].slots[]`）；id 链内唯一 |
| 试听 audition | 节点可选 facet：在 DAW 轨上播放（MIDI 轨+乐器+FX / 音频轨+FX / 答题轨返听），不是 wav |
| 来源 source_kind（设计源/编译侧） | `material_midi` / `material_audio` / `answer_track` / `track` 四值；设计源必填，侧车同值 |
| 返听 answer_track | 直接播放工程内学生答题轨的 MIDI clip + 乐器/FX，不渲染 wav |
| produces_audio_asset | 试听/返听是否产生音频资产；**恒 false**（不是 wav 捷径） |
| audio_clip（S2 资产） | `materials.kind=audio` 编译出的音频资产形态：file+sha256、无 notes_ref（S2 实现） |
| 可切换项 switchable | 试听运行期可切换的项；v0 仅 `fx_load`（换效果器/链） |
| 作答约束 answer | 节点 `{grid, durations}`（566 词汇）：判分网格与可用时值 |
| 题面 ask | 节点 `asks[]`：题库引用 `ref` 或内联 `question` |
| 人设 persona | 乐局级称呼/语气/开场白；编译落卡 persona_slot |
| 装配操作 runtime_operations | 建轨/载素材/挂乐器与 FX/换 FX 的确定性 runtime 操作；不进 LLM 写边界 |
| W-CHK / W-MAT / I-NOTE | 既有降级/待核/提示分级；E-AUD 为 S1 新增结构阻断级 |

## 6. 与冻结 V0 契约的关系

- 本草案**不修改** `docs/LEGAME_DESIGN_CONTRACT_V0.md`（v0-frozen 原样保留，历史有效）。
- 差异仅 §1 必需段最小化 + §2 新词汇 + §3 校验增量；字段全部 additive（旧文档全保留）；
  `schema_version` 不升版（“扩展 vit.legame_design.v0，不另起格式”——用户 12-01/12-02 口径）。
- 接受方式：契约修订卡（改契约 + schema 草案 + 覆盖核验三件套），本草案届时升格；S1 期间以本草案为
  实现与评审依据。

## 7. 给 S2 的编译注记（不在 S1 实现）

1. **卡本体不变**：`vit.level_card.v0` 仍是 KnownFields fail-closed，不塞未登记字段（584 §3.1 原则 2）。
2. 新增侧车 `vit.legame_audition_plan.v0`（同目录，与 compile manifest 并列）：轨/乐器/FX 链/节点
   `source/transport/switchable`；`source` 必带 `source_kind: material_midi|material_audio|answer_track|track`；
   `produces_audio_asset` 恒 false；秒域在编译期按 tempo 换算（复用 592 bars→秒口径）；缓存键含侧车哈希
   （契约 §6.5 装配输入清单）。
3. **audio 材料进卡资产（604 注记）**：S2 为 `materials.kind=audio` 产 `audio_clip` 资产（file+sha256，
   **无 notes_ref**，不做 SMF 解析）；`playableMaterialKinds` 现只 `{midi, midi_or_audio}`，S2 扩 `audio`。
4. **answer_track 编译（604 注记）**：S2 为 `source_kind=answer_track` 的 audition 编译**步骤绑定**（step→答题
   轨/AnswerClip 定位），运行期直接播工程内答题轨 + 乐器/FX，不渲染、不等 s19。
5. runtime **分三条装配路径**（S3）：MIDI（材料/答题轨/工程轨：载 MIDI→乐器→FX→transport）、audio
   （音频轨→FX→transport）、answer_track（复用工程内答题轨 clip + 乐器/FX，零渲染）。**返听不产 wav**。
6. CAP-BRIDGE（写边界 B）：`audition-midi` 闭包只登记只读+transport 控制
   （get_project_state/list_tracks/get_midi_clip_notes/play/stop/seek/transport_set_loop）；
   装配/换 FX 写命令只经 `runtime_operations`（确定性 runtime），不进 `write_boundary.allow`/LLM 写面。
7. 设计期 `ValidateAssetFiles` 可作为装配前检查器入口复用（存在性+preset sha 对账；audio 扩展名在 Parse 期查）。

## 8. 未做 / 边界（S1）

- 未接 Compile 卡映射、未实现侧车、未改任何运行时（lessonrun/edu/chat/内核/webui 零改动）；
- 未做产品内格式说明/校验器 CLI 入口（S8 方向，见 583 §6 S8）；
- 设计源源校验不全量查文件存在性（保持既有零 IO 边界；显式 `ValidateAssetFiles` 才查）；
- 白页/仅核心四段的文档在既有编译入口仍会因 R5（tempo/budget fail-closed）与映射前置条件被拒
  ——这是 **S2/S5 的编译扩展面**，不在 S1 偷跑；S1 只保证“设计源格式合法、可被解析”。
- 示例夹具资产为占位（不含真实听核内容）；真实素材/听核/插件健康仍按 584 §5.3 风险清单在 S3/S4 处理。

## 9. 实现与证据锚点

- 代码：`agent/internal/legamedesign/types.go`（新词汇结构/枚举）、`validate.go`（最小骨架 + E-AUD/E-MAT/E-REF
  增量 + `ValidateAssetFiles`）、`diagnostics.go`（E-AUD 规则号）。
- 测试：`format_v1_test.go`（先红后绿；示例 0 E、负例 E/W、IO 检查、audio 扩展名、source_kind 四值、
  produces_audio_asset 恒 false、runtime 命令闭集）、`legamedesign_test.go`（必需段口径按修订更新；
  其余既有断言不动）。
- 示例：§4 表；证据/命令退出码：`coord/runs/603-LEGAME-FORMAT-V1-1/`。
