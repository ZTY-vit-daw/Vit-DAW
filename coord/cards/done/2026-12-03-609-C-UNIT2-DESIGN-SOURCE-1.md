# 609-C UNIT2-DESIGN-SOURCE-1：unit2 课程写成乐局设计源（vit.legame_design.v0 + v2 词汇）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**。授权依据同 609/609-A/609-B。零栈。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 大 / 依赖 **609-B 合入 main**（v2 词汇与校验器）。是 609-D（编译桥接 + 双跑黄金对比）的输入。
- 目标：把 `coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml` 的 21 步课程**逐字段转写**成一份可解析、可校验、可编译的设计源 `design.v2.yaml`——不改课程内容，不改现有运行路径。

## 依据

- [609 预勘报告](../../runs/609-LEGAME-S5-PRECON-1/REPORT.md) §1（无上交点）、§3（逐字段映射）、§8 卡 3；逐行映射表 `coord/runs/609-LEGAME-S5-PRECON-1/MAP.csv`（365 行 = 顶层 31 + 21 步 334；列：`step_id, field, value_summary, class, design_source_mapping, code_anchor`；A 直接可表达 158 / B 映射表给缺省 144 / C 需 v2 词汇 27 / D 需运行时能力 36）。
- [格式修订草案 v2](../../decisions/2026-12-03-legame-format-v2-draft.md)（609-B 回改后的版本为准）与 609-B 卡 `609-B LEGAME-FORMAT-V2-1`（卡池 doing/done）的「口径」「校验规则表」。
- 源文档：课程文档（21 步：`s0_opening, s1…s11, s12_listen, s13_form_free_curve, s14_form_flat_line, s15_form_gentle_motion, s16_form_undulating, s17_technique, s18_reference, s19_versions, s20_closing`）；`lessonbank/bank.yaml`（32 题，等价关系由题库自描述）；读数卷三份（主体卷 `coord/runs/LESSON-READINGS-1/readings.yaml`、`lessonbank/unit2-core-materials.readings.yaml`、`lessonbank/unit2-lieshimuqian.readings.yaml`）；`assets/catalog.yaml`、`assets/seed-midi-manifest.json`。
- 现有 `design.v1.yaml` 是 W01 时期的演示设计（id `music-creation-unit2-demo`，节点 id 与 21 步不对应），**只作格式参照，不动**。

## 口径（lead 定）

1. **纯转写**：本卡不改任何教学文案、题目、素材。614（小草鉴赏文案）与 610（哆来咪首音）是内容修订，另卡处理；614 落地时须**同一提交**改课程文档与 `design.v2.yaml` 两处，避免双源漂移。
2. **节点 = 步**：`flow.nodes[].id` 与课程文档步 id 一一相同、顺序相同、恰 21 个（编译桥接 609-D 与真栈装置 609-A 都按步 id 对账）。
3. **逐行对照 MAP.csv**：A 类直接落；B 类按 `design_source_mapping` 列落；C 类用 609-B 的 v2 词汇落；D 类（运行时能力）**不硬塞进格式**，在覆盖表里写明「现由引擎哪段代码承担、S6 归属」。每行都要有落点或理由，不留「待定」。
4. **小节号**：设计源一律 1 基页面小节号。课程文档 `[0, n]`（弱起）→ 设计源 `[1, n]`，并在该材料上登记 `pickup_beats`；课程文档 `[a, b]`（a ≥ 1）→ 原样。`pickup_beats` 的取值 = 读数卷里**第 1 小节的起始拍**（弱起小节起点记 0 拍）；逐材料列出取值依据，并与 MIDI 文件首个强拍位置对得上。对不上 = 停。
5. **题库区**：`bank.sources[]` 登记四条——`unit2-questions`（question_bank → `lessonbank/bank.yaml`）、`unit2-readings-main`（readings → `lessonbank/unit2-main.readings.yaml`，**本卡新建：主体卷的逐字节副本**）、`unit2-readings-v2`、`unit2-readings-lieshimuqian`。节点 `asks[].ref` 写 `unit2-questions#<题 id>`，只登记主用题；等价题是题库内部关系，不进格式。
6. **主读数卷副本**：`coord/runs/LESSON-READINGS-1/readings.yaml` → `coord/lesson-designs/music-creation-unit2/lessonbank/unit2-main.readings.yaml`，逐字节相同，回执记两份 sha256；原件不动，课程线的缺省加载路径（`agent/internal/chat/server.go` `lessonDefaultCorpusRels`）**不动**。为防两份漂移，新增一条零栈守护测试：副本 sha256 ≠ 原件即 fail（文件不存在则 skip）。
7. **乐器按现状转写**：`instruments[]` 写今天运行时实际使用的插件标识与参数（Surge，出处要在覆盖表给代码锚点），不写尚未到位的 Juicy SF。613 换音源时只改这一段数据。
8. **节点计量**：课程文档声明了 `meter` 的步骤（实践一至实践三）在设计源里声明节点 `timing`，并各配一条指向它的 `set_timing` 操作（否则 609-B 的 W-TIMING 会提示）；桥接时对 4/4 是否也发内核命令，由 609-D 按引擎现状对照决定。
9. **加锁**：本课不声明任何 `locks`——现有题目都与音色无关、知识点题都带等价题。覆盖表里记一句依据；613 换音源后复核。`locks` 闭集经用户 12-03 晚续裁扩为 `{instrument, fx, question, metronome, tempo}`；unit2 要不要真的用节拍器/速度锁（如节奏练习锁节拍器）是内容决定，默认不用，候用户。
10. **旧文件不动**：`design.v1.yaml`、`lesson-document.v0.yaml`、题库、其余读数卷、MIDI 与图片素材、agent 代码（除下述新测试文件）一律不改。

## 文件域

- 新增：`coord/lesson-designs/music-creation-unit2/design.v2.yaml`；`coord/lesson-designs/music-creation-unit2/lessonbank/unit2-main.readings.yaml`；`agent/internal/legamedesign/design_v2_unit2_test.go`；`coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/`（覆盖表与证据）。
- 仅填两节：本卡「领取实测」「回执」。
- **不改**：上述以外的任何文件。越域 = 停下上报。

## 做法

1. 领取实测后先对旧文件做 sha256 快照（课程文档、`design.v1.yaml`、题库、三份读数卷、catalog、seed manifest），存 run 目录 `baseline/`；完工后复核一致。
2. 通读课程文档、MAP.csv、609-B 回改后的草案 v2；对 MAP 里每条映射先核一眼代码锚点是否仍成立（锚点行号可能漂移，以符号为准）。
3. 写 `design.v2.yaml`。顺序建议：顶层骨架（`schema_version`/`id`/`title`/`brief`/`objectives`）→ `materials[]`（全部被引用的素材，`file` 为包内相对路径，须真实存在）→ `bank` → `instruments` / `fx_chains` → `workspace`（轨、区域、计量）→ `checks` → `runtime_operations` → `flow.nodes[]`（21 个，带 `guidance` / `show` / `audition` / `asks` / `answer` / `timing`）→ 顶层 `guidance` / `persona` / `completion` 等。设计源 `id` 用目录安全名 `music-creation-unit2`。
4. 写守护测试 `design_v2_unit2_test.go`（设计源文件不存在则 `t.Skip`，不得因此失败）：
   - `Parse` + `Validate` 0 E；
   - `ValidateAssetFiles(d, <课例包目录>)` 0 E；
   - `ValidateCompileReadiness(d, CompileOverrides{})` 0 E；
   - `Compile`（用 `LessonCourseCapabilityBridge`，其余输入按 `projectpackage/legame.go` 的组法或既有编译测试的组法）0 E；
   - 21 个节点 id 与课程文档 `course.steps[].id` 逐项相同（课程文档只做最小 YAML 读取，取 id）；
   - 课程文档里每个带题的步，在设计源对应节点上都有一条 `asks[].ref`，且 `#` 前缀 ∈ `bank.sources[].id`；
   - 主读数卷副本与原件 sha256 相同。
   编译产物写入 `t.TempDir()`，不得写源码树。
5. 出覆盖表 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/COVERAGE.csv`（列：`step_id, field, class, 落点或理由, 备注`，365 行）+ `COVERAGE.md`（计数汇总；C 类 27 行逐条说明用了哪个 v2 词汇；D 类 36 行逐条给出承担它的引擎代码锚点；弱起材料的 `pickup_beats` 取值表；`pickup`/小节号换算对照）。
6. 门禁与证据落 run 目录；回执 ≤15 行写进卡。

## 验收标准

- 守护测试全绿：`go test ./internal/legamedesign -run 'TestUnit2DesignV2|TestUnit2MainReadings' -count=1 -v` 0，且日志显示未 skip。
- `go build ./...` 0；`go test ./...` 全量 0 fail（课程线三包 `lessonbank` / `lessonrun` / `chat` 必须仍为 ok）。
- 旧文件 sha256 与领取时一致（回执列出）。
- 覆盖表 365 行无「待定」，计数与 609 报告一致（A158 / B144 / C27 / D36）。
- `design.v2.yaml` 里 `locks` 为空、`instruments[]` 为现状插件、`bank.sources[]` 四条且文件都存在。
- lead 抽查：随机抽 10 行 MAP（A/B/C/D 各若干）核对落点与原文一致。

## 停止条件

- MAP 的映射列与实际字段对不上，或需要 609-B 之外的词汇才能表达 → 停，列清单交 lead（可能回 609-B 补词或修映射表）。
- 需要改课程文档、题库、读数卷、素材或 agent 代码（新测试文件除外）才能成立。
- 弱起材料的 `pickup_beats` 在读数卷与 MIDI 之间对不上，或设计源小节窗换算后与课程文档语义不等价。
- `design.v2.yaml` 在 `Validate` / `ValidateAssetFiles` / `Compile` 出现无法靠改文档本身消除的 E。

## 领取

- 候 609-B 合入 main 后派发；**续用** `legamefmt609b` 执行子代理与 worktree `D:/Vit_DAW_wt_legamefmt609b`（先把分支推进到合入后的 main，再从其上新开分支 `pc-609c-unit2-design-source`）。执行侧回执里写 `git rev-parse HEAD`、`git status --short`、`git diff --stat`。
- 领取实测（legamefmt609b，2026-12-03）：`pc-609b-legame-format-v2` 已 `git merge --ff-only main` 快进至 `5a8154db7`（= main，含 609-B merge `507dd4d85`），自其新开分支 `pc-609c-unit2-design-source`；`git rev-parse HEAD` = `5a8154db7b2b166f808f2c9992b6baa9ff99c343`；`git status --short` = 空（干净）；`git diff --stat` = 空。

## 回执

（≤15 行摘要；完整证据见 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/`）

- 分支 `pc-609c-unit2-design-source` @ worktree `D:/Vit_DAW_wt_legamefmt609b`，领取 HEAD `5a8154db7`（= main，干净）。提交：① 课例包（design.v2.yaml 21 节点 + 主读数卷副本）② 守护测试 ③ run 证据+本回执（hash 见 git log）。
- **停止条件触发（Compile 门）**：`TestUnit2DesignV2/compile-zero-errors` FAIL——包内 `assets/catalog.yaml:621/:646` 同一 MIDI（sanshilipu-first8_rhythm-only）双登记（589 有意别名），触发 `legamedesign.loadMaterialCatalog`「文件路径重复登记」fail-closed；改 design.v2 无法消除，catalog 在不改清单+快照内。守护其余六项全 PASS 且无 skip：Parse/Validate 0 E、ValidateAssetFiles 0 E、ValidateCompileReadiness 0 E、21 节点 id 逐项对齐、11 带题步 asks.ref 前缀合法、主读数卷副本 sha 一致。处置选项（catalog 去重 / loadMaterialCatalog 允许别名）均域外，候 lead 裁定；测试未 skip 未弱化。
- 门禁：守护测试 exit 1（上述唯一红）；`go build ./...`=0；`go vet ./internal/legamedesign/...`=0；全量 `go test ./...`=1（唯一 FAIL=legamedesign 同因；课程线 lessonbank/lessonrun/chat 均 ok）。日志 gates/01–04。
- 旧文件 sha256：8 份改前/完工后逐字节一致（baseline/sha256-old-files*.txt）。
- 覆盖表：COVERAGE.csv 365 行无待定，A158/B144/C27/D36 与 609 报告一致；C27 逐条 v2 词汇、D36 逐条引擎锚点见 COVERAGE.md。
- pickup_beats 取值：pitch-large-leap(+v2)=1、contour-smooth(+v2)=0.5、contour-wave(+v2)=1（读数卷弱起小节 beats + MIDI 首强拍对拍双证，baseline/pickup-midi-check.log 全 PASS；其余材料读数 pickup:false 不声明）。
- 转写要点：locks 空（口径 9 依据记覆盖表）；instruments=Surge 现状（keys-neutral 10 参数 ParamID 键 + keys-ep1 display-only，preset 绝对路径待随包化）；六实践节点 timing+set_timing；[0,n]→[1,n] 换算 6 处；主读数卷副本逐字节（69727de4…41c4）。
- 判断点候 lead 复核：①多试听条目（s1/s2/s5/s12 第二条）由 show[] 承载、还原规则=audition+show(midi) 按 show 序（草案 §2.2「展示与试听同源」；COVERAGE.md 桥接契约）②tempo_bpm:80/budget 200/400 为 R5 编译就绪声明（课程不显式定速，运行时读工程速度）③teach.score 历史条目按课程文档原样转写（含 catalog 标 superseded 的 v1 文件）。
- 端测覆盖边界：零栈卡——无真实栈腿、无 run ID、无计费。未决：catalog 处置（上）；614/610 内容修订另卡（同提交双改约束已记口径 1）。
- **收尾增录（609-C 闭门，合入 main d0478d267 后）**：①第一层 catalog 阻塞由 609-E 收口（main 6134efb17），merge 后消除；②第二层 23 E：2 E-MAP 自修（r-s17 区域改 scope=prototype_and_variant——格式既有口径非新引；补 capability_requests compose-ui/tempo-and-meter——T-17 写面声明，MAP 无对应行=预勘盲点），21 E-FLOW 按 lead 裁定新增 `Unit2LessonJudgementRegistry()`（deterministic 24 条=答题轨 track_non_empty 最弱结构叶+语义张力注释；user_judgment 15 条=user_confirmed×14/user_chose×1，事件闭集 edu.LevelEventNames 六值）+ design.v2 补 15 条 c-*-ack 检查与教学步 complete_when；③守护测试 Compile 改用 unit2 表。**Compile 现 E=0 / W=34 / I=24**（W-MAT 22=transcribed_unverified 9+image 13；W-MAP 12=evidence_checks 11+pullback 1；W-CHK 0；不为消 W 改源）。门禁（gates/12–15）：守护全绿 **0 SKIP**；`go build ./...`=0；`go vet ./internal/legamedesign/...`=0；全量 `go test ./...`=**0 fail**（legamedesign/lessonbank/lessonrun/chat 全 ok=既有回归证据）。旧文件 sha256 终复核：8/8 一致（行尾归一后比对，baseline/sha256-old-files-final.txt）。未 skip 证据：gates/12 `--- PASS: TestUnit2DesignV2` 六子项+`TestUnit2MainReadings`，`grep -c SKIP`=0。登记表为新增函数，未动既有函数/格式/编译器。

## 验收

（lead 填）

2026-12-03 晚：执行侧回执——分支三提交 `32ee31a92` / `f5742699d` / `d03f78866`；守护测试唯一红 = `compile-zero-errors`（unit2 `assets/catalog.yaml:621/:646` 同一 MIDI 别名登记 → `loadMaterialCatalog` fail-closed，域外，按停止条件停，测试保持硬红未弱化）。lead 裁定：保留别名，改加载器准入规则 → [609-E](../todo/2026-12-03-609-E-CATALOG-ALIAS-1.md)；609-E 合入后把 main 合进本分支续收 Compile 门，再验收。回执里三个判断点（s1/s2/s5/s12 第二试听由 `show[]` 承载；tempo 80 / budget 200/400 为 R5 就绪声明；`teach.score` 历史条目按课程文档原样）验收时复核。
2026-12-03 21:1x：合入 main 后 Compile 门露出**第二层**——21 条 E-FLOW（每个节点都「无可编译完成条件」）。lead 判定根因：unit2 无专属判定面登记表（守护测试传的是 first-course 的 `FirstCourseJudgementRegistry()`，23 条 W-MAP 即其漂移）；教学步没有可编译完成条件，T-16 `buildNodes` 对 0 叶节点出 E-FLOW（`compile_card.go:754-756`）。裁定：不改编译器、不改格式——在 `legamedesign/compile_tables.go` 新增 `Unit2LessonJudgementRegistry()`；教学/试听/知识点步各补一条 `user_judgment` 完成检查登记到「学员确认/继续」事件叶；实践步 deterministic 检查登记为答题轨 `track_non_empty`（最弱可运行结构叶，语义张力写明，同 first-course 对 c-reports 的先例）；s19 登记为学员选择类事件；事件名取 `edu.LevelEventNames` 闭集。旧 13 份设计文档诊断必须不变。执行侧文件域就此扩一项（该文件仅新增函数）。

2026-12-03 21:4x：**PASS，合入 main `a5dfe4c54`**（执行提交 `32ee31a92` / `f5742699d` / `d03f78866` / `50d97b1a8`；合并前已含 609-E）。lead 复核：`Unit2LessonJudgementRegistry()` 仅新增（deterministic 24 条全 `track_non_empty` 最弱结构叶、语义张力已注明；user_judgment 15 条 = `user_confirmed`×14 + `user_chose`×1，事件取 `edu.LevelEventNames` 六值闭集），未动既有函数；抽查覆盖表 11 行（A4 / B3 / C2 / D2）落点与课程原文一致：s6 标题、s7 id、s9/s11 主用题引用（等价题不进格式）、s13 answer.grid 与 hint_ladder（易错逐条加前缀）、s17 听点、s20 结束问句→on_stuck、多试听还原 s1/s2/s5、弱起 [0,4]→[1,4]；locks 为空、题库区四源、乐器仍为现状 Surge。三个判断点认可：多试听由 `show[]` 承载（桥接契约①）、tempo 80 / budget 为 R5 就绪声明、`teach.score` 历史条目按课程文档原样。门禁：main 守护测试 `TestUnit2DesignV2` / `TestUnit2MainReadings` PASS、build 0、vet 0、全量 `go test ./...` 115 ok / 0 fail（`gates/16-lead-main-go-test-all.log`）；Compile E=0 / W=34 / I=24（W 未为消而改源）。边界：零栈卡，无真栈腿；运行时仍走课程文档，切换由 609-D 桥 + 609-F 入口完成。后续约束：614 等内容卡改课程文档时须同一提交改 `design.v2.yaml`。
