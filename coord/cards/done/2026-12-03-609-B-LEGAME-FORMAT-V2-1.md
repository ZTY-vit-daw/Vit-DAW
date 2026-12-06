# 609-B LEGAME-FORMAT-V2-1：乐局设计源格式 v2 词汇与校验（教学乐局分区）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**。授权依据同 609/609-A（用户 2026-12-02「legame 架构重排最优先」+ 2026-12-03 对 S5 六点裁定与「你的判断都合理」+ AGENTS §0 决策流自主子代理执行）。零栈。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 大 / 依赖 609 预勘 PASS 与 [格式修订草案 v2](../../decisions/2026-12-03-legame-format-v2-draft.md)；是 609-C（unit2 设计源）与 609-D（编译桥接）的前置。
- 目标：把草案 v2 的新增词汇落进 `vit.legame_design.v0` 的**解析与语义校验**（结构、闭集、规则、示例、测试）：同一 `schema_version`、纯加法；旧文档的诊断与编译产物不变。

## 依据

- 草案 v2 全文（§1 分区、§2 新增词汇、§4 校验增量、§5 落地顺序）；[12-03 裁定记录](../../decisions/2026-12-03-teaching-legame-sections-and-rulings.md)。
- [609 预勘报告](../../runs/609-LEGAME-S5-PRECON-1/REPORT.md) §2（候裁点 1–6）、§8 卡 2。
- 代码锚点（main `81882c822`）：`agent/internal/legamedesign/types.go:118`（`RuntimeOperationCommands`）、`:162-184`（`Design`）、`:204-211`（`Material`）、`:270`（`workspace.timing.pickup_beats` 已存在）、`:330-350`（`Node`）、`:357-363`（`Instrument`）、`:374-380`（`FXSlot`）、`:393-404`（`Audition`，`Bars` 1 基）、`:421-426`（`Ask`）、`:448-454`（`RuntimeOperation`）；`validate.go:341-422`（乐器/链/参数表）、`:508-589`（REG-METER：region 级须等于工程拍号，**不动**）、`:739-908`（`validateNodeAudition`；bars 形态 `:850-859`）、`:1058-1090`（`validateRuntimeOperations`）、`:1174-1231`（`ValidateAssetFiles`）；`diagnostics.go:34-62`（规则号常量）；`compile.go:768-780`（runtime 操作原样入侧车，无按命令名/类型的分支）；`compile_tables.go:187`（`LessonCourseCapabilityBridge` tempo-and-meter 组已登记三条命令）。
- 课程线现状（只读参照）：读数小节号 = 页面小节号、弱起小节可为 0（`agent/internal/lessonbank/readings.go` `ReadingBar.Index`）；课程文档/题库的小节窗因此写成 `[0,4]`（弱起）或 `[1,4]`（无弱起）。

## 口径（lead 定；用户对草案 §6 三点尚未表态，按倾向先行，可被推翻——返工面限于校验表与文档）

1. **弱起**（草案 §6 点 1）：`show[].bars` 与 `audition.bars` 一律是 **1 基的页面小节号，弱起不占号**。弱起量**逐材料**登记：`materials[].pickup_beats`（可选，≥0 有限数；缺省回落 `workspace.timing.pickup_beats`，再缺省 0；只允许 `midi` / `midi_or_audio` 材料声明，其它 kind 声明 = E-REQ）。语义（写入草案，609-D 实现换算，本卡不实现）：窗口起点是第 1 小节且材料弱起量 >0 时，试听/谱例带弱起导入；起点晚于第 1 小节的窗口不带。
2. **加锁**（§6 点 2）：`flow.nodes[].locks` 闭集 `{instrument, fx, question}`，缺省空（= 一切可切换）。闭集外或重复 = E-SCHEMA；节点没有对应面（`instrument`/`fx` 而无 `audition`，`question` 而无 `asks`）= **W-LOCK**（新规则号，不拦）；同节点 `locks` 含 `fx` 又声明 `audition.switchable` = E-AUD（自相矛盾）。其它加锁种类（节拍器/速度）以后按加法扩，本卡不加。
3. **插件引用**（§6 点 3）：`instruments[].plugin` 与 `fx_chains[].slots[].plugin` 既接受本机标识（v1 原样），也接受随包插件的**包内相对 `.vst3` 路径**。判别：含 `/` 或以 `.vst3` 结尾即按路径形态校验（MAT-PATH 形态 + 扩展名 `.vst3`，违例 E-MAT）；存在性归 `ValidateAssetFiles`（MAT-FILE）。路径形态在运行期如何交给内核（`plugin_path`）不在本卡（613 系后续）。
4. **草案 §2.5 缺口——速度/拍号命令的取值来源**：`runtime_operations[].kind` 闭集增 `set_timing`；节点增可选内容块 `timing: {time_signature, tempo_bpm}`。规则：三条新命令只属于 `set_timing`（出现在 `assemble_track` / `switch_fx` 下 = E-SCHEMA）；`set_timing` 必须指向节点、不得声明 `track`（E-REQ）；`set_time_signature` 要求目标节点有 `timing.time_signature`、`set_tempo` 要求 `timing.tempo_bpm`（缺 = E-REQ）；`set_time_signature_table` **仅登记**（表形态未启用，`compile_tables.go` 注释「登记≠启用」）：出现 = W-CHK 降级，不冒充可用；节点声明了 `timing` 但没有指向它的 `set_timing` 操作 = **W-TIMING**（新规则号）。理由：`runtime_operations` 是「运行期会做哪些确定性写」的登记（lead 裁定 B），值放声明面——沿用 v1「操作条目列命令名、取值在被引用对象上」的格局。
5. 其余按草案：题库区 `bank.sources[]`（索引，不内联题目）、谱例面 `show[]`、`instruments[].params`、`asks[].ref` 的 `<source>#<question_id>` 形态、`audition.switchable` 出即 I-NOTE、等价题不进格式、教学文案拼进 `guidance`（不扩格式）。
6. 草案 §4 表两处是笔误，以本卡「校验规则表」为准并回改草案：`locks` 闭集外应记 E-SCHEMA（包内枚举惯例），「`locks` 出现在不存在的节点」一行删除（`locks` 是节点字段，无处可悬空）。

## 校验规则表

| 位置 | 规则 |
|---|---|
| `bank.sources[]` | 段存在但 `sources` 空 = E-REQ；`id` 非空且段内唯一（E-REF，同其它段）；`kind` 闭集 `{question_bank, readings, seed_manifest}` 外 = E-SCHEMA；`file` 非空 + MAT-PATH 形态 = E-MAT；`ValidateAssetFiles` 查存在（MAT-FILE） |
| `asks[].ref` | 含 `#`：恰一个 `#` 且前后皆非空（否则 E-REF），前缀 ∈ `bank.sources[].id`（否则 E-REF）；不含 `#`：维持 v1（非空 token，装配期解析） |
| `show[]` | `material` 缺或空 = E-REQ；悬空 = E-REF；材料 kind ∉ `{midi, symbolic_reference}` = **E-SHOW**（新规则号）；`bars` 形态同 `audition.bars`（两元素、起点 ≥1、止 ≥ 起），违例 = E-SHOW |
| `materials[].pickup_beats` | 非 `midi`/`midi_or_audio` 材料声明 = E-REQ；负/NaN/Inf = E-SCHEMA |
| `locks` | 见口径 2 |
| `instruments[].params` | 值须为有限数或非空字符串（null/布尔/序列/映射 = E-SCHEMA）；键非空；含 `/` 的字符串值按包内文件引用：MAT-PATH 形态（E-MAT）+ `ValidateAssetFiles` 查存在。与 `preset_file` 可并存（顺序语义只写文档：先载 preset 再设 params） |
| `plugin` 路径形态 | 见口径 3 |
| `set_timing` / 节点 `timing` | 见口径 4；`timing.time_signature` 形态同 `workspace.timing.time_signature`（E-SCHEMA），`tempo_bpm` >0 有限数（E-SCHEMA） |
| `audition.switchable` | 每个声明了 `switchable` 的 audition 面出一条 I-NOTE（「v2 起缺省可切换，声明仅作备注」）；既有 W-CHK（`instrument_preset`/`fx_bypass`）与 E-AUD（缺链上下文等）不变 |

新增规则号：`E-SHOW`、`W-LOCK`、`W-TIMING`（`diagnostics.go` 常量 + `AllRules()`）。

## 补充口径（用户 2026-12-03 晚续裁；lead 已消息送达执行中的子代理）

- 用户对草案 §6 三点表态：弱起写法「可以」；插件路径引用「可以」；加锁「可以把节拍器、速度也加进去」。
- **第 2 点扩充**：`flow.nodes[].locks` 闭集由 `{instrument, fx, question}` 扩为 **`{instrument, fx, question, metronome, tempo}`**。`metronome` = 本节点的节拍器开关固定（对应引擎 click 门 / `click_enabled`）；`tempo` = 本节点速度固定。无作用面提示（W-LOCK）仍只针对 `instrument` / `fx`（无 `audition`）与 `question`（无 `asks`）；`metronome` / `tempo` 不做无作用面检查，且与节点 `timing`、指向本节点的 `set_timing` 操作不矛盾（课程自己设速度是设计行为，加锁约束的是运行期切换），不为此出 E。
- 其余口径不变。裁定记录见 [裁定记录 §七](../../decisions/2026-12-03-teaching-legame-sections-and-rulings.md)。

## YAML 形态（以草案 §2 示例为准，合并示意）

```yaml
schema_version: vit.legame_design.v0
bank:
  sources:
    - {id: unit2-questions, kind: question_bank, file: lessonbank/bank.yaml}
materials:
  - {id: dongfang-midi, kind: midi, file: assets/midi/dongfang.mid, purpose: …, source: …, pickup_beats: 1}
instruments:
  - id: gm-piano
    plugin: plugins/juicysf/JuicySF.vst3
    display_name: 钢琴
    params: {soundfont: assets/soundfonts/GeneralUser_GS.sf2, bank: 0, preset: 0}
runtime_operations:
  - {id: op-s18-meter, kind: set_timing, node: s18, commands: [set_time_signature]}
flow:
  nodes:
    - id: s18
      timing: {time_signature: "2/4"}
      show: [{material: dongfang-midi, bars: [1, 4]}]
      locks: [instrument, fx]
      asks: [{id: q1, ref: "unit2-questions#s18-main-contour"}]
```

## 做法

1. `types.go`：新结构/字段/闭集 + 包注释增量（标 609-B）。
2. `validate.go`：新校验器；诊断顺序确定（map 键排序，沿用 `validateSlotParams` 的做法）。
3. `ValidateAssetFiles`：增 `bank.sources[].file`、路径形态 `plugin`、`instruments[].params` 的文件型字符串值。
4. 编译层预期**零改动**（runtime 操作原样入侧车，新 `kind`/命令自然透传）。若发现必须改 `compile*.go` 才能过门禁 → 停，交 lead。
5. `testdata/format-v2/`：一份覆盖全部新词汇的正例（0 E，I/W 清单精确断言）+ 每条新规则至少一份反例；`testdata/notes.md` 同步。
6. 测试：表驱动；旧文档回归（见验收）。
7. 回改草案 v2：状态行、§2.2 弱起字段名、§2.5（`set_timing` + 节点 `timing`）、§4 规则表、§6 改为「已按倾向落地，候用户复核」。

## 文件域

`agent/internal/legamedesign/{types,validate,diagnostics}.go`、同目录 `*_test.go`、`testdata/`（新增 `format-v2/`；旧示例与 `expected-plans` 只读）；`coord/decisions/2026-12-03-legame-format-v2-draft.md`；`coord/runs/609-B-LEGAME-FORMAT-V2-1/`；本卡「领取实测」「回执」两节。**不改**：`compile*.go`、`docs/LEGAME_DESIGN_CONTRACT_V0.md`（冻结）、`projectpackage` / `chat` / `auditionnode` / webui、任何课程文档或题库。越域 = 停下上报。

## 验收标准

- 门禁全 0：`go build ./...`；`go vet ./internal/legamedesign/...`；`go test ./internal/legamedesign -count=1`；全量 `go test ./...` 0 fail（worktree 内跑，日志入 run 目录）。
- **旧文档回归**：仓库内全部 13 份 `vit.legame_design.v0` 文档（`rg -l 'schema_version:\s*"?vit\.legame_design\.v0' --glob '*.yaml'`），改前/改后诊断**逐条一致**，唯一允许差异 = `audition.switchable` 处新增的 I-NOTE（已知 `testdata/format-v1/design-midi-audition.yaml` 1 处、`design-answer-track.yaml` 2 处）；改前已有 E 的文档保持同样的 E。`testdata/format-v1/expected-plans` 逐字节不变。
- 新规则每条 ≥1 反例 + 1 正例测试；v2 正例 0 E。
- 草案 v2 与实现一致（字段名、闭集、规则号）。
- 回执列明：新增字段/闭集清单、规则号清单、旧文档差异清单（应只有 I-NOTE）、未决项。

## 停止条件

- 必须改 `compile*.go` 或包外文件才能通过门禁。
- 某份旧文档在新规则下出现改前没有的 E（非预期回归）→ 停，列清单交 lead。
- 认为上述口径与冻结契约 `docs/LEGAME_DESIGN_CONTRACT_V0.md` 冲突 → 停，交证据。

## 领取

- 2026-12-03 晚窗 / 基线 = lead 领取提交后的 main HEAD（执行侧回执里写 `git rev-parse HEAD`、`git status --short`、`git diff --stat`）/ owner = L2-worker 子代理（新产线 `legamefmt609b`；`legamefmt603` 跨会话不可续）/ PC / 分支 `pc-609b-legame-format-v2` / worktree `D:/Vit_DAW_wt_legamefmt609b`。
- 领取实测（legamefmt609b，2026-12-03）：`git rev-parse HEAD` = `659856e9d3ea865b6568cb2a126e9097ceb3fb2e`；`git status --short` = 空（干净）；`git diff --stat` = 空。与 lead 领取记录一致。

## 回执

（≤15 行摘要；完整证据见 `coord/runs/609-B-LEGAME-FORMAT-V2-1/`）

- 分支/worktree `pc-609b-legame-format-v2` @ `D:/Vit_DAW_wt_legamefmt609b`；领取 HEAD `659856e9d`（干净）。实现 commit：见 `git show --stat --oneline HEAD`（本卡三提交：feat(legamedesign) v2 词汇+校验+测试+示例；coord 草案回改+run 证据+本回执；验收尾项 = set_timing 严格化 + InstrumentParamValues 读取口）。
- 门禁（worktree `agent/` 下，日志入 run 目录 gates/）：`go build ./...`=0；`go vet ./internal/legamedesign/...`=0；`go test ./internal/legamedesign -count=1`=0；全量 `go test ./...`=0（0 fail）。
- 新增字段/结构：`bank.sources[]`（id/kind/file）、`materials[].pickup_beats`、`instruments[].params`、`Node.Show/Locks/Timing`（`ShowEntry`、`NodeTiming`）、`Design.Bank`。
- 新增/扩闭集：`BankSourceKinds{question_bank,readings,seed_manifest}`；`NodeLockKinds{instrument,fx,question,metronome,tempo}`（lead 12-03 晚续裁已并入）；`ShowMaterialKinds{midi,symbolic_reference}`；`PickupMaterialKinds{midi,midi_or_audio}`；`RuntimeOperationKinds`+`set_timing`；`RuntimeOperationCommands`+`set_tempo/set_time_signature/set_time_signature_table`（子闭集 `TimingOperationCommands` 只属 set_timing）。
- 新增规则号：`E-SHOW`、`W-LOCK`、`W-TIMING`（diagnostics.go 常量 + AllRules() + 负例覆盖）；`asks.ref` 增 `<题源 id>#<题 id>` 形态；路径形态 plugin（含 `/` 或 `.vst3` 结尾 → MAT-PATH+.vst3）；ValidateAssetFiles 增 bank/路径 plugin/params 文件值。
- 旧文档差异：13 份全部逐条一致，唯二差异 = 允许的 switchable I-NOTE（midi-audition +1、answer-track +1）；**卡面「answer-track 2 处」与实际不符（该文件仅 1 个 switchable 块）**；expected-plans 逐字节不变；改前已有 E 的 3 份保持原 E。
- 端测覆盖边界：零栈卡——无真实栈腿、无 run ID、无计费；编译层零改动（compile.go:768-780 原样透传验证）。
- 既有测试更新（域内）：`TestFormatV1RuntimeOperationCommandSet` 命令闭集 pin 增 3 命令；`TestEveryRuleHasNegativeCase` 增 3 新规则负例。草案 v2 已回改（状态行/§2.2/§2.3 续裁/§2.5/§4/§6，CRLF 无 BOM 保持）。
- 未决项：①卡面 answer-track I-NOTE 预计数 2 与实际 1（见上）；②已处理（验收尾项，lead 裁定从严）：`kind=set_timing` 里出现 `TimingOperationCommands` 以外命令 = E-SCHEMA（补反例测试；草案 §2.5 已同步），另按验收尾项增 `Instrument.ParamValues()` 带类型读取口（609-D 消费面，四类节点单测）；③pickup/show/timing 的运行期语义（弱起换算、plugin_path 交内核）归 609-C/609-D/613。

## 验收

- **PASS（lead，2026-12-03 晚窗；零栈卡，无真栈腿）**：worktree 复跑 build 0 / vet 0 / 包测试 ok；定向 diff 复核 types / diagnostics / validate 三件，与卡口径一致，`locks` 五值闭集已并入；合入 **main `507dd4d85`** 后 lead 在 main 复跑全量 `go test ./...` = **115 包 ok / 0 fail**（HEAD `5a8154db7`，日志 `gates/08-lead-main-go-test-all.log`）。
- 验收尾项已并入 `d0f198ffd`：`set_timing` 混入装配命令 = E-SCHEMA（从严）；`Instrument.ParamValues()` 带类型读取口（609-D 消费面）。
- 卡面勘误：`design-answer-track.yaml` 的 switchable 实为 1 处（卡写 2 处）。
- 边界：本卡只管解析与校验；613 实测暴露「Juicy SF 无音色库文件参数、内核无写插件状态命令」另开内核卡。
- 裁定文件：`coord/rulings/2026-12-03-609-B-LEGAME-FORMAT-V2-1-pass.md`。
