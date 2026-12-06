# 609-D LESSON-COMPILE-BRIDGE-1：设计源 → lessonrun 装配桥（结构等价黄金门，零栈）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**（授权依据同 609 系列；零栈；真栈腿 lead 亲跑）。**609-C 合入 main 后才领取。**
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 大 / 依赖 **609-C 合入 main**（`design.v2.yaml` 与守护测试）与 609-E（catalog 别名）。是 S6（`DefaultCourse` 退场）的前置。
- 目标：新增一层**装配桥**，把 `vit.legame_design.v0`（v2 词汇）设计源装配成 lessonrun 今天运行所需的同一组输入（课程配置、讲/练/答三组内容、题目绑定、材料引用、乐器计划），并用**结构等价黄金门**证明：对 unit2，桥的产物与今天「`DefaultCourse()` + 课程文档」这条手写路径逐字段相同（差异只允许是显式登记过的）。本卡不切入口、不改运行行为。

## 依据

- [609 预勘报告](../../runs/609-LEGAME-S5-PRECON-1/REPORT.md) §8 卡 4；§3 逐字段映射与 D 类 36 行。
- 609-C 覆盖说明（合入后在 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/COVERAGE.md`）：D 类 36 行的承担者锚点；**桥接契约两条**——① 步的试听清单 = `[node.audition] + node.show[] 中 kind=midi 的条目`（按 show 声明序）；② 节点 audition 不声明 instrument = 运行时缺省 Surge + soft-keys。
- 现行装配代码：`agent/internal/chat/server.go`（`DefaultCourse()` + `SetTeachBodies/SetExerciseBodies/SetAnswerBodies` + 题目绑定派生 + `lessonDefaultCorpusRels` 缺省资产锚，约 :740-830、:972-1020，行号以符号为准）；`agent/internal/lessonrun/{course.go,engine.go:185-250,course_audition.go,material.go}`；`agent/internal/chat/legame_audition_material.go` `planInstrumentToRuntime`；`agent/internal/lessonbank/{payload.go,readings.go}`。
- 609-A 装置（文档/状态驱动的真栈走查，`scripts/lesson_e2_stackwindow.py` + `run_lesson_e2_stackwindow.ps1`）= 真栈腿的现成验收入口。

## 口径（lead 定）

1. **新包承载桥**：`agent/internal/legameassembly`。入口一个纯函数式 API：`Assemble(d *legamedesign.Design, inputs) (*Assembly, error)`。`Assembly` 是 lessonrun 需要的全部输入的一等结构（课程配置、三组内容、题目绑定、材料引用表、乐器计划、诊断），**不直接依赖 `chat.Server`**。
2. **只按 kind 写缺省，不写 unit2 专属常量**：D 类行（相位机 kind、`click_enabled`、判定窗、手法闭集、成曲两版）在桥里是「节点 kind → 运行时缺省」的表；桥代码里不得出现步 id 字符串或 unit2 文案。
3. **装配段抽函数**：把 `chat/server.go` 里现行装配段抽成可测函数（如 `buildLessonAssembly(source, …)`），加一个来源开关（环境变量或配置，**默认 = 现行课程文档路径**，行为零变化）；`design` 来源只在测试与真栈腿里显式打开。入口/绑定切换不在本卡（另卡 609-F）。
4. **桥接契约照 609-C 写的两条实现**，并由黄金门钉住。
5. **不动**：`lessonrun` 的 machine / judge 语义（只允许注入缝）、`legamedesign` 包、`lessonjudge`、课程文档、`design.v2.yaml`、题库与读数卷。桥发现设计源表达不了 → 停下上报（回格式卡补词汇），不得在桥里绕。
6. 小节窗与拍窗换算：设计源 1 基页面小节号 + 材料 `pickup_beats` → 运行时窗口；规则以 609-C 覆盖说明「小节号与拍窗换算对照」为准，黄金门会直接验证等价。

## 文件域

- 新增：`agent/internal/legameassembly/`（实现 + 测试 + 黄金夹具）；`coord/runs/609-D-LESSON-COMPILE-BRIDGE-1/`。
- 改：`agent/internal/chat/server.go`（**仅装配段**抽函数与来源开关）；如需注入缝，`agent/internal/lessonrun/` 仅限把现有装配入口改成可从外部注入同一结构（不改语义），改动在回执里逐行说明。
- 仅填两节：本卡「领取」「回执」。
- **不改**：上述以外任何文件。越域 = 停下上报。

## 黄金门（零栈，本卡的核心验收）

测试 `TestBridgeMatchesLegacyAssembly_Unit2`（设计源或课程文档不存在则 `t.Skip`）：

1. **旧路径**：按 `chat/server.go` 现行做法构造——`lessonrun.DefaultCourse()` + 课程文档三组内容 + 题库派生绑定 + 缺省资产锚。
2. **新路径**：`legamedesign.Parse(design.v2.yaml)` → `Validate` → `legameassembly.Assemble(...)`。
3. **比较**：两边序列化成规范化结构（稳定键序 JSON 或反射深比较）后逐字段 diff。**允许的差异 = 空集**，或仅限测试里用一张显式登记表列出的差异（每条写明：字段、旧值、新值、为什么是等价表达）。出现登记表之外的任何差异 = 测试红，并打印差异路径。
4. 另三条钉住桥接契约：多试听还原顺序（s1/s2/s5/s12 两条试听）；乐器缺省分支；弱起材料窗口换算（三个弱起材料 × v1/v2）。
5. 不写源码树；不调 LLM；不启栈。

## 真栈腿（lead 亲跑，执行侧回执后）

来源开关置 `design`，跑 609-A 装置 21 步完整走查；通过标准与 609-A 相同：`driver_exit=0`、`wrapper_exit=0`、断言全过，并与 main 上旧路径的走查工件对照（步序、动作名一致）。执行侧不启栈。

## 执行侧做法

1. 续用 `D:/Vit_DAW_wt_legamefmt609b`：先让分支跟上 main，再从 main 新开 `pc-609d-compile-bridge`。领取时记 HEAD / `git status --short` / `git diff --stat`。
2. 先写黄金门的**旧路径一侧**并让它对今天的行为绿（只读现行装配代码，不改语义）；再写桥；最后打开 diff 比较。顺序不得反——先有黄金再有实现。
3. 门禁：`go build ./...`；`go vet ./internal/legameassembly/... ./internal/chat/... ./internal/lessonrun/...`；`go test ./internal/legameassembly -count=1 -v`（黄金门不得 skip）；全量 `go test ./...` 0 fail；乐局 e2e 五条全 0；`npm run test` + `npm run build`（webui 未改也要跑，证明零波及）。日志落 run 目录。
4. 提交建议两条：`refactor(chat) …装配段抽函数（零行为变化）`、`feat(legameassembly) …桥 + 黄金门`；消息含卡 id；不 push。回执 ≤15 行写进卡并回报。

## 验收标准

- 黄金门在 main 上复跑：差异 = 空集或显式登记表（lead 逐条复核登记理由）；登记表条数写进裁定。
- 抽查 5 条 D 类行的 kind 缺省表与锚点代码一致。
- 全量门禁 0 fail；e2e 五条 0；webui 测试与构建 0。
- 真栈腿：lead 在 main 上以 `design` 来源跑 609-A 装置 exit 0，并与旧路径工件对照一致。
- 默认来源仍是课程文档：未打开开关时，现有测试/e2e/真栈行为与改前逐项一致。

## 停止条件

- 黄金门出现无法用「等价表达」解释的差异（例如题量、相位、判定窗、绑定 id 不同）→ 停，列差异交 lead，不得改登记表凑绿。
- 设计源缺某类信息，只能靠桥里的 unit2 专属常量才能等价 → 停（回格式卡）。
- 需要改 `lessonrun` machine/judge 语义、`legamedesign`、课程文档或 `design.v2.yaml`。
- 装配段抽函数无法做到零行为变化（现有测试变红且确由重构引起）。

## 领取

- 执行：`legamefmt609b`（DSH 执行子代理，同产线续用 worktree）/ 2026-12-04 晚窗（**v3 重启**）。
- worktree `D:/Vit_DAW_wt_legamefmt609b`；分支 **`pc-609d-bridge-v3`**（自 main `a341276b9` 新开，含 617/618/613-D；**不复用**旧分支 `pc-609d-compile-bridge`——历史含 308MB blob）。
- 领取基线：HEAD `a341276b99857e0cece0fcb7e4c5b461b4e2e5a6`（= main，含 618 `a05b2bff4` 与 613-D `0b13c93d5`）；`git status --short` 空；`git diff --stat` 空（干净）。
- 旧证据**只作形状/缺口参考**（`coord/runs/609-D-LESSON-COMPILE-BRIDGE-1/{REPORT.md,legacy-assembly.json,gates/02-verify-gaps.log}`）；旧 `13bfa660…` sha 是 610/614 之前采的，不硬编码。
- 新 run 目录：`coord/runs/609-D-BRIDGE-V3-1/`；旧路径基线在当前 main 重新采集（`baseline/legacy-assembly-v3.json` sha256 `9e8d7a5b7762ee76a5d170b0e9cd4cb0e03c86ecfc974a1aa0e037b6b33cb687`）。

## 回执

（v3 重启执行侧自验完成；完整证据见 `coord/runs/609-D-BRIDGE-V3-1/`：旧路径基线、黄金门 5 条登记差异、门禁与 e2e 工件）

- commit：两提交（逻辑分开）——① `fb3a2095654a39104ef78d15079a0293f1dd17f5` 装配段抽函数+来源开关+v3 设计源装配桥（默认来源=课程文档）；② 本报告提交（黄金门+契约钉住测试+run 证据+本回执，hash 见执行侧最终回报）；均未 push。
- 领取基线：main `a341276b9`（含 618 `a05b2bff4`、613-D `0b13c93d5`），分支 `pc-609d-bridge-v3`，干净树。
- 旧路径基线（当前 main 重采）：`baseline/legacy-assembly-v3.json` sha256 `9e8d7a5b…`（21 steps / 11 bindings / 21 teach / 6 exercise / 5 answer）；新路径快照 `6ac8a9a7…`；旧 `13bfa660…` 只作形状参考、不硬编码。
- **黄金门** `TestBridgeMatchesLegacyAssembly_Unit2` = PASS：**差异=空集**；登记表 **5 条**显式等价差异（`anchors.source`、`anchors.source_path`、`anchors.corpus[0]`、`teach_bodies.s18_reference.audition`、`answer_bodies.s18_reference.grid`；旧值/新值/为何等价见 run REPORT §4，corpus 原件/副本另做 sha256 亲证）。
- 三条钉住：多试听顺序（s1/s2/s5/s12 声明序+listen_for 逐字）、乐器缺省分支（缺省=设计源 instruments[0] `keys-neutral`；显式/无乐器/悬空分支）、弱起窗口换算（三材料×v1/v2 `[1,4]`+pickup→`[0,4]`，非弱起原样）；另 kind/click_enabled/practice1 form/exercise scope 缺失即 error（不回落常量）。
- 来源开关：`VIT_LESSON_ASSEMBLY_SOURCE` 缺省 document（chat 全量测试 0 fail=零行为变化）；design 显式开、装配失败=空装配不回落（临时探针验证后已删）；`lessonrun` 零改动（课程配置经既有 `Options.Course` 注入口）。
- 门禁（`cd agent`）：go build **0**；go vet 三包 **0**；`go test ./internal/legameassembly` **0**（不 skip）；`go test ./internal/chat` **0**；全量 `go test ./...` **0**（117 ok / 0 FAIL）。
- webui：`npm run build` **0**；`npm run test` 被 jsdom canvas stderr 风暴（319MB，旧 609-D 曾记录同源）拖致 vitest worker 超时 exit1（两次运行均 144/144 文件、1570/1570 用例全过）→ `npx vitest run --silent` 隔离复跑 **0**（21.8s）；webui 本卡零改动。
- 乐局 e2e 五条 exit **0**（conversation / practice / final / closing / journey；截图等工件 `e2e-artifacts/`）。
- 未改：design.v2.yaml / lesson-document / legamedesign / compile* / lessonrun / lessonjudge / webui / 题源素材 / 613-D 的 `course_instruments.go` 与 `lesson_audition_*`。
- 停止条件核对：无登记表外差异；五族均来自设计源（桥内无 unit2 步 id 常量）；未改设计源/课程文档/机器语义——均未触发。

## 验收

（lead 填）

## 验收（lead，2026-12-03 22:2x）

**执行侧按停止条件第 2 条停在桥之前**：先做完黄金门旧路径一侧（`coord/runs/609-D-LESSON-COMPILE-BRIDGE-1/legacy-assembly.json`，canonical sha256 `13bfa660…fab7db`）并逐条核出五族等价缺口——① `StepConfig.Kind`（8 值闭集，无设计源词汇且形状有歧义）；② `StepConfig.Form`（4 值）；③ `ClickEnabled`（kind 内不均匀，证伪本卡口径 2 的「kind→缺省表」前提）；④ 逐条试听的 `listen_for`（609-C 聚合进材料 purpose，信息损失）；⑤ 共享页 per-step caption（被「／」合并）。另指出桥接契约①应修正为 Score = `show[0]`、试听 = `[node.audition] + show[1:]`。证据推翻卡面前提 → **blocked，候裁定**。分支 `pc-609d-compile-bridge`（`ed557a3ca` + `b0669bb90`）**未合入 main**：`ed557a3ca` 误含 308 MB 的 `gates/06-webui-test.log` 原始版，合入时须 cherry-pick `b0669bb90` 或手工搬运 run 目录，不得整支合并。

**lead 建议（未裁定，交下一会话）**：走方案 A——先开格式卡补教学流词汇（节点显式 `kind`、`answer.form`、`click_enabled`、试听改为逐条 `auditions[]` 带 `listen_for`、`show[]` 条目带 per-step `caption`），再由 609-C 同步纯搬移并重钉黄金基线，本卡才继续。理由：S5/S6 的目标是让设计源成为唯一事实源；把 kind / form / click / listen_for 藏进桥里的 unit2 常量等于在代码里留第二事实源。这与用户 12-03 的设计方向一致（教学乐局需要在文档里有自己的分栏分区）。

## 恢复裁定与重启计划（lead，2026-12-04）

**方案 A 已落地，卡解除 blocked**：617 格式 v3（main `27463284d`）+ 618 unit2 设计源转写（main `a05b2bff4`）已合入。五族缺口全部可由设计源表达：

| 缺口 | v3 落点（618 后的 unit2 设计源） |
|---|---|
| StepConfig.Kind | `flow.nodes[].kind`（21/21） |
| StepConfig.Form | `flow.nodes[].answer.form`（s13–s16，4 条） |
| ClickEnabled | `flow.nodes[].click_enabled`（21/21，逐节点抄 DefaultCourse 真值） |
| 逐条 listen_for | `flow.nodes[].auditions[]`（20 条 = 文档 19 + s18 引擎写死登记 1） |
| per-step caption | `flow.nodes[].figures[]`（22 条，共享页拆回各步） |

**桥接契约（v3，替代本卡原口径 ① 与 609-C 覆盖说明的旧还原规则）**：
- **Score** = `show[0]`（无 show = 无谱例面）；
- **试听清单** = `auditions[]`（按声明序）；无 `auditions` 时 = `[audition]`（若存在）；**不再从 `show[1:]` 反推**；
- **教材页图** = `figures[]`（按声明序，带本步 caption）；
- 相位机 kind / form / click 门 = 节点字段逐节点读；缺失即桥的停止条件，**不得回落 unit2 常量或 kind→缺省表**。

**黄金基线重钉**：旧 `legacy-assembly.json`（sha `13bfa660…`）是 610/614 之前采的，只作「结构形状与五族缺口」参考；重启后必须在当前 main 上**重新采集旧路径基线**（`DefaultCourse()` + 课程文档 + 派生绑定 + 缺省资产锚），新 sha 写进 run 目录与回执；比较仍以「测试时旧路径 vs 新路径」为准，不拿旧 sha 硬编码。

**分支/文件域（重启版）**：
- **新分支** `pc-609d-bridge-v3` 自当前 main；**不得复用旧分支** `pc-609d-compile-bridge`（历史含 308 MB 日志 blob）；旧分支工件已搬入 main `coord/runs/609-D-LESSON-COMPILE-BRIDGE-1/`（0.83 MB），新 run 目录另建 `coord/runs/609-D-BRIDGE-V3-1/`。
- 新增 `agent/internal/legameassembly/`（桥 + 测试 + 夹具）；`agent/internal/chat/server.go` 仅装配段抽函数 + 来源开关（默认=现行课程文档，行为零变化）；如需注入缝，`lessonrun` 仅限把现有装配入口改成可注入同结构（不改语义）。
- **不改**：`design.v2.yaml` / `lesson-document.v0.yaml` / `legamedesign` / `compile*.go` / `lessonrun` machine+judge / `lessonjudge` / webui / 题源与素材。
- 真栈腿（lead）：来源开关置 design，跑 609-A 装置 21 步完整走查；与旧路径走查工件对照（步序/动作名一致）。

**停止条件（重启版）**：黄金门出现登记表外的差异（题量/相位/判定窗/绑定 id 等）；某一族仍需 unit2 常量才能等价；需要改 `design.v2.yaml`/课程文档/机器语义；装配段抽函数无法零行为变化。

## 真栈腿结果与退回修复（lead，2026-12-04 19:5x）

- **零栈部分通过**：`go build`/`go vet`/`go test ./internal/legameassembly`/全量 `go test ./...` 全 0；黄金门差异空集 + 5 条登记；三条契约钉住 PASS。merge main `a82cd675b`。
- **真栈正跑**（`VIT_LESSON_ASSEMBLY_SOURCE=design`，run `run_20261204_194551`）：609-A 装置 21 步 **ALL GREEN**（driver exit 0、拆栈还原哈希亲证）。
- **真栈负对照暴露缺陷**（`VIT_LESSON_DESIGN_PATH` 指向不存在文件，run `run_20261204_194909`）：agent 日志有 `[WARN] [lesson] assembly source=design read failed ... no fallback`，**但装置仍 ALL GREEN**——根因 `chat/server.go newLessonRunEngine` 对 design 空装配保留 `opts.Course=nil`，`lessonrun.Engine` 对 nil Course 回落 `DefaultCourse()`（`engine.go:151-153`），违反卡面「design 失败不得回落 DefaultCourse/课程文档」。
- **处置**：卡**不验收**，退回执行侧修（task-9）——design 装配失败时 `POST /agent/lesson/start` 必须显式失败（如 409/503 `course_unavailable`），不得调引擎走 DefaultCourse；document 来源行为零变化；补单测/路由测试。修后 lead 重跑正跑 + 负对照（负对照必须失败）。

## 负对照缺陷与修复（2026-12-04 晚，lead 真栈负对照实证后）

- 缺陷（lead 实证，main `a82cd675b`）：`VIT_LESSON_ASSEMBLY_SOURCE=design` + `VIT_LESSON_DESIGN_PATH=<不存在>` 时，agent 日志有
  `[WARN] [lesson] assembly source=design read failed ... no fallback`，但 609-A 装置仍 ALL GREEN。根因：`chat/server.go newLessonRunEngine`
  在 design 空装配（`assembly.Course==nil`）时不设 `opts.Course`，`lessonrun.NewEngine` 对 nil Course 回落 `DefaultCourse()`
  （`engine.go:151-153`）→ 静默骑旧课程，违反卡面「design 失败不得回落 DefaultCourse/课程文档」。
- 修复（fail-honest 最小面；**未改 lessonrun 语义**）：
  1. design 来源装配失败/空课程时 `Server` 记录失败原因（`lessonAssemblySrc` / `lessonAssemblyReason`）；
  2. `POST /agent/lesson/start` 前置检查 → **503 + `error.code=course_unavailable`** + 原因消息（设计源路径 + 读/解析/桥错误摘要）；
     **不得 200、不得回落 DefaultCourse/课程文档**；
  3. `newLessonRunEngine`：design 来源**绝不**把 Course 留空（空装配=显式空 `CourseConfig`，引擎侧不可据此开课；不再向 lessonrun 传 nil 触发缺省回落）；
  4. document 来源路径逐项不变（继续走引擎缺省 `DefaultCourse`；既有测试全绿）。
- 测试（零栈 httptest，`chat/lessonrun_endpoints_test.go` 追加，4/4 PASS）：
  - design + 不存在路径 → start 503 + `course_unavailable`，消息含设计源路径与 `read failed`；
  - design + 正常 unit2 设计源 → start 200 且 session 21 步（来自设计源课程配置）；
  - document 来源 → start 200、无 `course_unavailable`（行为零变化）；
  - 直接单测 `newLessonRunEngine`：design 空装配时 `Start` 必须失败（若回落 `DefaultCourse` 则 21 步会话会成功建出）。
- 门禁（`cd agent`，日志 `coord/runs/609-D-BRIDGE-V3-1/gates/negctl-*`）：`go build ./...`=0；`go vet ./internal/chat/...`=0；
  `go test ./internal/chat ./internal/lessonrun ./internal/legameassembly -count=1`=0；全量 `go test ./... -count=1`=0（117 ok / 0 FAIL）。
- 负对照预期（lead 重跑）：正跑（design 正常设计源）609-A 装置仍 ALL GREEN；负对照（design 不存在）装置应在**首个
  `/agent/lesson/start` 调用断言失败**——HTTP **503**、body `{ok:false,error:{code:"course_unavailable",message:"lesson course unavailable:
  assembly source=design read failed path=...: ..."}}`；agent 日志同时出现 `[WARN] [lesson] assembly source=design read failed ... no fallback`
  与 start→503 记录。
- commit：本提交（单一提交，HEAD；消息含 `609-D` 与卡 id；hash 见执行侧最终回报）；不 push、未跑真栈（lead 重跑正/负对照）。

## 验收（lead，2026-12-04 20:0x）

- **零栈**：`go build` / `go vet` / `go test ./internal/legameassembly` / `chat` / `lessonrun` / 全量 `go test ./...` 全 0；黄金门 **差异空集 + 5 条登记**（逐条核过：anchors.source / source_path、corpus 原件 vs 副本 sha256 亲证相同、s18 引擎写死试听显式化、s18 grid 缺省十六分显式化）。
- **真栈正跑**（`VIT_LESSON_ASSEMBLY_SOURCE=design`，`run_20261204_200057`）：609-A 装置 21 步 **ALL GREEN**（driver exit 0、拆栈还原哈希亲证）。
- **真栈负对照**（design 指向不存在路径，`run_20261204_200144`）：`/agent/lesson/start` **HTTP 503 `course_unavailable`**，消息含 `assembly source=design read failed path=...`；装置 DEFECT、driver exit 4——**不再回落 DefaultCourse**，修复成立。
- **合入**：`a82cd675b`（桥+黄金门）+ `3318ae1c6`（负对照修复）。agent 二进制 `884F3CA3…`（20:00 构建，含修复）。
- **端测边界**：真栈腿=kernel+agent（无 Godot/UI）；来源开关默认 `document`，生产行为零变化，`design` 仅显式 env。
- **后续**：609-F（入口/绑定切换）→ S6（`DefaultCourse` 退场）；两者完成前安装包冻结。

