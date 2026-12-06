# vit.legame_design.v0 格式修订草案 v2（教学乐局分区）

- 状态：**已按倾向落地（609-B 实现于分支 `pc-609b-legame-format-v2`，门禁全绿；候用户复核）**。§6 第 1/3 点用户 2026-12-03 已确认；第 2 点加锁闭集按用户 2026-12-03 晚续裁扩为 `{instrument, fx, question, metronome, tempo}`。在 v1 草案（[2026-12-02-legame-format-v1-draft.md](2026-12-02-legame-format-v1-draft.md)）之上只做加法；`docs/LEGAME_DESIGN_CONTRACT_V0.md`（v0-frozen）仍不动；校验细节以卡 609-B「校验规则表」为准。
- 依据：[2026-12-03 裁定记录](2026-12-03-teaching-legame-sections-and-rulings.md)、[609 预勘报告](../runs/609-LEGAME-S5-PRECON-1/REPORT.md) §2/§8、用户 12-01 原则「格式只规定引擎读得懂的最小骨架；素材地址指向任何东西；白页优先、预设模板以后再说」、用户 12-03「教学乐局不需要独立模板，但需要乐局文档里一些特殊的内容分区」。
- 一句话：**骨架不变；v2 加的是「题库区 + 节点内容块 + 默认可切换」三样，全部可选。** 非教学乐局一行都不用多写。

## 1. 文档分区一览

| 分区 | 必需 | 作用 | 来源 |
|---|---|---|---|
| `schema_version` / `id` / `title` / `materials` | **是** | 最小骨架；素材表指向任何东西 | v1 |
| `instruments` / `fx_chains` | 否 | 乐器与效果器，**默认可随时切换** | v1 + v2 §2.3/§2.4 |
| `bank` | 否 | **题库区（教学向）**：题源素材的索引 | **v2 §2.1** |
| `checks` | 否 | 判定登记 | V0 |
| `persona` | 否 | 人设 | v1 |
| `runtime_operations` | 否 | 装配/换 FX/设拍号的确定性操作 | v1 + v2 §2.5 |
| `workspace` / `objectives` / `guidance` 等 | 否 | 其余既有段 | V0 |
| `flow.nodes[]` | 否 | 流程；每个节点可带下列**内容块** | V0 + v1 + v2 |

节点上的内容块（全部可选）：`guidance`（讲稿：引入/要点/提示梯/卡住时）· **`show`（谱例，v2）** · `audition`（试听/返听）· `asks`（题目）· `answer`（作答约束）· **`locks`（加锁，v2）**。

## 2. 新增词汇（additive）

### 2.1 题库区 `bank.sources[]`（索引；题目本体在题源文件里）

```yaml
bank:
  sources:                              # 至少 1 条；只放索引，不内联题目
    - id: unit2-questions
      kind: question_bank               # 闭集 {question_bank, readings, seed_manifest}
      file: lessonbank/bank.yaml        # 包内相对路径（MAT-PATH 同款约束；装配期查存在）
    - id: unit2-readings-main
      kind: readings
      file: lessonbank/unit2-main.readings.yaml
    - id: unit2-readings-v2
      kind: readings
      file: lessonbank/unit2-core-materials.readings.yaml
    - id: unit2-seed
      kind: seed_manifest
      file: assets/seed-midi-manifest.json
```

- 节点引用题目：`asks[].ref: "unit2-questions#s2-main-step-up-listen"`（`<题源 id>#<题 id>`；`#` 前缀须 ⊆ `bank.sources[].id`，零 IO 可校验）。
- **等价题不进格式**：等价关系属于题源内部（现状：题库里登记 `equivalent_question`）；若 616 结论支持「二错后 LLM 现出」，机制在题库区背后（学习目标 + 规则 + 程序复算），乐局文档只在节点上用 `locks: [question]` 声明「此题不得被替换」。
- 前置（609-C）：主读数卷现位于 `coord/runs/LESSON-READINGS-1/readings.yaml`（乐局包目录之外），须**复制**一份进乐局包（原件不动），运行时缺省卷路径同步。

### 2.2 谱例面 `flow.nodes[].show[]`（从 MIDI 加载，用五线谱控件显示）

```yaml
    - id: n3-dongfang
      title: 知识点 3：跳进
      show:
        - material: dongfang-midi      # ⊆ materials[].id；kind ∈ {midi, symbolic_reference}
          bars: [1, 4]                 # 可选小节窗（1 基；弱起见 §2.6 备注）
```

- 一段素材一个条目；可多条（如板块四两首并排）。显示的数据源与试听同一份 MIDI（S4 后试听已读 MIDI；谱例由读数卷改读 MIDI——「看到的 = 听到的」）。
- 教材页图不走 `show`：作为 `materials.kind: image`，说明文字随讲稿文案（§2.6）。
- 弱起小节：课程文档/题库现用 0 基（`[0,4]` = 弱起 + 第 1–4 小节）；设计源统一 1 基，弱起写成 `[1, 4]`，弱起量由材料逐条登记 `materials[].pickup_beats`（609-B 已落地：可选 ≥0 有限数，仅 `midi`/`midi_or_audio` 材料可声明，缺省回落 `workspace.timing.pickup_beats` 再缺省 0；换算语义归 609-D 编译桥接；601 的「弱起不占页号」口径沿用；用户 12-03 已确认）。

### 2.3 默认可切换 + 节点级加锁 `flow.nodes[].locks`

- **缺省 = 一切可切换**：任何试听面（材料试听 / 答题轨返听 / 工程轨）上的乐器与效果器，用户都可以在对话里让 agent 换。
- 乐局文档只在需要强制的节点上加锁：

```yaml
      locks: [instrument, fx, metronome]   # 闭集 {instrument, fx, question, metronome, tempo}；缺省空
```

  `instrument` / `fx` = 本节点的试听固定；`question` = 本节点的题目不得被现出的等价题替换；`metronome` = 节拍器开关状态固定（click 门 / `click_enabled`）；`tempo` = 速度固定（用户 2026-12-03 晚裁定：加节拍器、速度）。
- 校验（609-B 落地）：闭集外或重复 = E-SCHEMA；节点没有对应面（`instrument`/`fx` 而无 `audition`、`question` 而无 `asks`）= W-LOCK 降级（不拦截）；`metronome`/`tempo` 每个节点都有对应面，不做无作用面检查，且与节点 `timing`、指向本节点的 `set_timing` 操作**不矛盾**（课程自己设速度是设计行为，加锁约束的是运行期切换）；同节点 `locks` 含 `fx` 又声明 `audition.switchable` = E-AUD（自相矛盾）。
- 兼容：v1 的 `audition.switchable[]` 仍解析（`fx_load` 照旧），但语义已是缺省，解析时出 I-NOTE「v2 起缺省可切换，声明仅作备注」；`instrument_preset` / `fx_bypass` 的 W-CHK 降级保留到内核命令落地。
- 「随时切换」的**能力**不在格式里：它是 agent 工具面 + 内核命令（GM 音色切换 / 预设加载），随音源卡（613 后续）做。

### 2.4 乐器参数 `instruments[].params` 与乐器的稳定引用

```yaml
instruments:
  - id: gm-piano
    plugin: plugins/juicysf/JuicySF.vst3    # 随包插件：包内相对路径（见下）；或本机标识 "VST3-…"
    display_name: 钢琴
    soundfont: soundfonts/GeneralUser-GS.sf2  # 可选：包内采样器音色库路径（MAT-PATH；.sf2/.sf3；613-C；缺省=不动插件状态）
    params:                            # 可选：参数名 → 数值或文本；内核 set_plugin_param 同款
      "3016252": 0                     # bank（Juicy SF 3.1.0 的 bank 自动化参数 id；例）
      "1167385311": 2                  # preset（GM 程序号：0 钢琴 / 40 小提琴 / 48 弦乐合奏 / 鼓走通道 10）
```

- **音色库文件路径**（613-C 落地）：`soundfont` 为包内采样器音色库相对路径，MAT-PATH 同口径（禁绝对路径/`..`/反斜杠；扩展名 `.sf2`/`.sf3`），`ValidateAssetFiles` 查存在。只有采样器类乐器（如 Juicy SF）声明；缺省 = 不声明音色库，运行时不动插件状态（旧设计源行为不变）。运行时路径解析：设计源相对路径 → 课例包根，找不到再 `<可执行文件目录>/resources/<同一相对路径>`（611 随包布局）；两处都没有 = 装载失败并列出候选。数值型 `params`（bank/音色号等）编译进试听侧车，运行时在音色库载入校验通过后按 `set_plugin_param` 应用。
- `params` 与 `preset_file` 可并存：先载 preset_file 再设 params。
- **为什么要允许路径引用**（lead 2026-12-03 核实）：内核的插件标识是 JUCE 的 `createIdentifierString()` = `格式-名称-<fileOrIdentifier 的哈希>-<uid>`（`tracktion_engine/modules/juce/modules/juce_audio_processors_headless/processors/juce_PluginDescription.cpp:48-68`），其中第三段含**安装路径的哈希**——同一插件装在别的路径，标识就变。课程文档要跟着安装包走，就不能写死标识。v2 让 `plugin` 既接受本机标识（兼容 v1），也接受随包插件的相对路径；内核 `instantiate_plugin` 本就支持 `plugin_path`（`PluginRackControlService.cpp` handleInstantiatePlugin）。
- 底座音源 = Juicy SF + GM 音色库（用户 2026-12-03 裁定）；钢琴是否另挂 sfizz + Salamander 由盲听定。

### 2.5 速度与拍号：`set_timing` 操作 + 节点 `timing` 取值来源（609-B 落地）

- `runtime_operations[].kind` 闭集增 `set_timing`；`commands` 闭集增 `set_tempo` / `set_time_signature` / `set_time_signature_table`（内核命令，已在 `LessonCourseCapabilityBridge` 的 tempo-and-meter 组登记，`compile_tables.go:187`，登记≠启用）。
- 节点增可选内容块 `timing: {time_signature, tempo_bpm}`（`time_signature` 形态同 `workspace.timing.time_signature`；`tempo_bpm` >0 有限数）。`runtime_operations` 是「运行期会做哪些确定性写」的登记，值放声明面——沿用 v1「操作条目列命令名、取值在被引用对象上」的格局。
- 规则（609-B 落地；验收尾项 lead 复核从严）：三条 timing 命令只属于 `set_timing`（出现在 `assemble_track`/`switch_fx` 下 = E-SCHEMA），反之 `kind=set_timing` 的操作里出现三条以外的命令（如 `add_track`）同样 = E-SCHEMA（混写属书写错误，不静默接受）；`set_timing` 必须指向节点、不得声明 `track`（E-REQ）；`set_time_signature` 要求目标节点有 `timing.time_signature`、`set_tempo` 要求 `timing.tempo_bpm`（缺 = E-REQ）；`set_time_signature_table` **仅登记**（表形态未启用）：出现 = W-CHK 降级，不冒充可用；节点声明了 `timing` 但没有指向它的 `set_timing` 操作 = W-TIMING（新规则号）。
- 实践三的 2/4 拍由节点级操作 `set_time_signature` 完成（值在目标节点的 `timing` 上）。

### 2.6 教学文案（不扩格式）

听点 / 易错 / 结束问句 / 题面范围与参照说明 → 拼进节点 `guidance`（要点进 `teaching_points`，听点与易错进 `introduction` / `hint_ladder`，结束问句进 `transition`）；页面图说明随材料 `purpose`。

## 3. 明确不进格式的事项

| 事项 | 处理 |
|---|---|
| 等价题机制 | 题源内部 / 运行时；616 结论后定，乐局格式不为其加词 |
| 实践三「先听原旋律」 | 现为引擎写死 ref（`engine.go:450-454`）→ 显式化为一条 MIDI 材料 + s18 节点的试听面 |
| 成曲两版 / 收局 | 方向 = 生成模型（用户 12-03）；S5 过渡期由编译桥接按节点 id 映射到现有课程步（DefaultCourse 保留对照），S6 退场 |
| 「教学模板」 | 之后做一份预填教学分区的起始文档（S8 方向）；本草案不做 |

## 4. 校验规则增量（609-B 已落地；与卡「校验规则表」一致）

| 规则 | 触发 |
|---|---|
| E-REQ | `bank` 声明但 `sources` 为空；`bank.sources[].id/file` 空；`show[]` 条目缺 `material`；`materials[].pickup_beats` 声明在非 `midi`/`midi_or_audio` 材料上；`set_timing` 缺 `node` 或声明 `track`；`set_time_signature`/`set_tempo` 的目标节点缺对应 `timing` 字段 |
| E-SCHEMA | `bank.sources[].kind` 闭集外；`instruments[].params` 值非有限数/非空字符串、键为空；`locks` 闭集外或重复；`pickup_beats` 负/NaN/Inf；节点 `timing.time_signature`/`tempo_bpm` 形态非法；timing 命令出现在 `assemble_track`/`switch_fx` 下 |
| E-REF | `asks[].ref` 含 `#` 但前缀不在 `bank.sources[].id`（或 `#` 形态非法）；`show[].material` 悬空；`bank.sources[].id` 段内重复 |
| E-MAT | `bank.sources[].file` 非包内相对路径（绝对路径 / `..` / 反斜杠）；路径形态 `plugin`（含 `/` 或以 `.vst3` 结尾）非 MAT-PATH 形态或扩展名非 `.vst3`；`instruments[].params` 含 `/` 的字符串值路径形态违例 |
| E-SHOW（新） | `show[].material` 的 kind ∉ {midi, symbolic_reference}；`bars` 形态非法（非两元素/起点 <1/止 <起） |
| E-AUD | 同节点 `locks` 含 `fx` 又声明 `audition.switchable`（自相矛盾）；既有 E-AUD（缺链上下文等）不变 |
| W-LOCK（新） | `locks` 声明 `instrument`/`fx` 但节点无 `audition`、声明 `question` 但无 `asks`（`metronome`/`tempo` 不检查） |
| W-TIMING（新） | 节点声明 `timing` 但无 `set_timing` 操作指向（登记未消费） |
| W-CHK | `set_time_signature_table` 出现（表形态未启用，仅登记降级）；既有 W-CHK 不变 |
| MAT-FILE | `ValidateAssetFiles` 查存在：`bank.sources[].file`、路径形态 `plugin`（乐器与 FX 槽位）、`instruments[].params` 的文件型字符串值 |
| I-NOTE | `audition.switchable` 在文档中出现（缺省已可切换；每个声明的 audition 面一条） |

## 5. 落地顺序

609-B（本草案 §2/§4 → 解析/校验/示例/测试）→ 609-C（unit2 写成设计源；前置：主读数卷复制进包；同批带 614 小草鉴赏文案，可顺带 610 哆来咪首音）→ 609-D（编译桥接 + 新旧双跑逐项对比）→ 609-E（入口与绑定）。

## 6. 原候审三点（609-B 已按倾向落地，候用户复核）

1. **弱起小节**（用户 2026-12-03 已确认）：`show[].bars` / `audition.bars` 统一 **1 基页面小节号、弱起不占号**，弱起量由材料 `pickup_beats` 逐条登记（缺省回落 `workspace.timing.pickup_beats` 再 0）——不沿用课程文档的 0 基写法。
2. **`locks` 闭集**（用户 2026-12-03 晚已裁定：加节拍器、速度）：`{instrument, fx, question, metronome, tempo}`；`metronome`/`tempo` 不做无作用面检查，且与节点 `timing` / `set_timing` 不矛盾。
3. **乐器引用**（用户 2026-12-03 已确认）：`instruments[].plugin` 接受随包插件的包内相对 `.vst3` 路径（判别：含 `/` 或以 `.vst3` 结尾即按路径形态校验，MAT-PATH + 扩展名 `.vst3`）；随包分发的新音源一律走路径引用；现有写死本机标识的旧文档保持可用。**此为新文档的推荐写法。**
