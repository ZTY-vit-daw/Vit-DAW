# 496 COMPOSITION-PLAN-INJECT-1：作曲计划注入上下文（C3；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 494（用户 2026-11-24 裁定 T2 = a、T8 = a，见[作曲计划裁定](../../decisions/2026-11-24-composition-plan-rulings.md)）。规格是契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) 的 §4（注入）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / **依赖 494 COMPOSITION-PLAN-STORE-1 合入 main**（读它的计划文档）；与 495 文件域不相交，可在 494 合入后并行。
- 目标：
  1. **快照上的附加字段**：`agent/internal/contextruntime/context.go` 新增 `Snapshot.CompositionPlanContext`（可缺省的附加字段，与既有的 `LessonContext` 同型）和请求上下文键 `composition_plan_context`。
  2. **注入内容**（契约 §4.1，有界）：计划编号与修订号、goal 的决定、palette 的决定、form_hypothesis 的决定、rules（只带正文与核对档）、open_questions 最近 3 条、assumptions、first_move、hooks（只带编号、类型、claim、绑定的 rule，不带寻址细节）、decisions 最近 5 条、limitations 里关于小节寻址的那一行。**各段的理由（rationale）不注入**——需要全文时由读取工具拉。各段长度按契约 §4.1 的提案上界，合计不超过 4000 runes；超限就截断并标明 `truncated=true`，不静默截。
  3. **写入者**：`agent/internal/chat/` 下新文件（照 `edu_jam_lesson_context.go` 的先例）：有计划时把它写进请求上下文。
  4. **缺省语义**（AGENTS §11）：没有计划，字段不出现在快照里，旧快照的 JSON 字节不变；计划文件损坏，注入一条警告并让字段缺席，不猜内容。
  5. **边界**（契约 §4.2）：计划不进 legame.json、不进设计源的解析路径；与乐局的 lesson overlay 是互相独立的两个字段，不合并、不互相推导；它不是观察投影，不产生 evidence refs。
  6. **附一项只读勘察，不改 prompt**：agent「先提出完整方案、至多问三五个关键问题」这条行为指导应该落在哪个 prompt 或 prompt 层文件——只勘察，把锚点与建议写进 run 目录的报告，不落位。
- 测试（新增，不改既有用例）：契约 §8 的 R9——没有计划时字段缺席、旧快照不含该键；有计划时各段长度上界生效、截断带披露；rationale 不出现在注入块里。另加旧快照反序列化兼容一例。
- 文件域：`agent/internal/contextruntime/context.go`（含测试）、`agent/internal/chat/` 下新的写入者文件（含测试）、`coord/runs/COMPOSITION-PLAN-INJECT-1/`。不改 harness、tools、presenter、`compositionplans` 包，也不改任何 prompt 文件。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/contextruntime ./internal/chat` → exit 0
  3. `go test ./internal/contextruntime -count=1` → exit 0
  4. `go test ./internal/chat -count=1` → exit 0（该包较慢，整包跑一次）
  5. 回执不超过 12 行：diff 文件清单；各条命令与退出码；R9 对应的测试函数；prompt 落点勘察的结论（文件与锚点）；自行决定的地方；「零栈」
- 停止条件：勘察发现必须改 prompt 文件才能让注入生效 → 停下报告，不扩域；需要改 494 的包 → 停下报告；既有测试受影响 → 停下报告。
- 领取：2026-11-25 00:25（11-24 晚窗的延续，flash 窗口之外派出的） / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planinject496` / 分支 `pc496-planinject` / worktree `D:/Vit_DAW_wt_pc496`（基线 = 本卡的领取提交，含 494 的合入 `03abfdf5`）
- 主管预检（派出前，2026-11-25 00:20）：
  - 存储根不必经 harness：harness 自己也是用 `projectstore.Current()` 取当前工程的活动存储根（`agent/internal/harness/score_draft_bridge.go` 的 `scoreDraftStoreFromActiveProject`），`chat` 包已有两处导入 `projectstore`。写入者照此取根：`projectstore.Current()` → `compositionplans.RootForAgentStore(roots.Agent)` → `compositionplans.New(...)` → `Load()`；没有活动工程、或读失败（含计划文件损坏）就按目标 4 的缺省语义处理。**不需要，也不许改 harness。**
  - 授权：写入者要在 `agent/internal/chat/` 既有的「组装请求上下文」处加调用，这一处调用行（尽量少）属于本卡范围，位置在回执里列出。`contextruntime` 里照 `LessonContext` 的投影方式（`projectLessonContext`）做克隆与截断。
  - 存储包的对外接口：`compositionplans.New(root, projectUUID)`、`RootForAgentStore(agentRoot)`、`(*Store).Load / Save / Verify / LoadSnapshot`，哨兵错误 `ErrRevisionNoteRequired` 等（`agent/internal/compositionplans/store.go` 顶部）；自述 `coord/runs/COMPOSITION-PLAN-STORE-1/PROGRESS.md`。
- 主管复核与第二轮（2026-11-25 00:29）：
  - 第一轮（`4b918c77`，分支头 `2aef2292`）主管复跑四条验收命令全部 exit 0（chat 整包 166 秒）；读 diff：投影按契约 §4.1 逐段裁剪，合计超 4000 字按固定顺序整段丢并标 `truncated`；计划损坏只给警告、字段缺席。
  - 执行侧如实登记了一条覆盖边界：自由态的中性轮里，`agentloop` 按白名单重建上下文，`composition_plan_context` 会被剥掉（乐局课程上下文当初也在这里丢过，W02-A1b/A1c 用三步带法补回）。主管裁定这是本卡目标的缺口——作曲主要发生在自由态——**作为第二轮发回同一个子代理**，不另开卡。
  - **文件域因此新增**：`agent/internal/agentloop/helpers.go`（只动 `buildModelContextSnapshot` 与一个同型的小函数）与该目录下新增的测试文件。验收标准因此新增三条：`go vet ./internal/agentloop`、`go test ./internal/agentloop -count=1`、`go test ./internal/contextruntime ./internal/chat -count=1`，都要求 exit 0。
- 回执（`flash-worker` `planinject496`；自述与 prompt 落点勘察见 [PROGRESS](../../runs/COMPOSITION-PLAN-INJECT-1/PROGRESS.md)、[PROMPT-PLACEMENT-RECON](../../runs/COMPOSITION-PLAN-INJECT-1/PROMPT-PLACEMENT-RECON.md)）：
  1. diff（相对基线 `425ef1eb`）：`agent/internal/contextruntime/context.go`（+328）、`context_test.go`（+326）、`agent/internal/chat/composition_plan_context.go`（新，153 行）、`composition_plan_context_test.go`（新，298 行）、`goalrunner_chat.go`（+1，调用行）；第二轮新增 `agent/internal/agentloop/helpers.go`（+58）、`composition_plan_model_context_test.go`（新，242 行）。最终提交 `f4a00a53`（第一轮 `4b918c77`、`2aef2292`）。
  2. 命令（`agent/` 下，主管复跑）：`go build ./...`、`go vet ./internal/contextruntime ./internal/chat ./internal/agentloop`、`go test ./internal/contextruntime -count=1`、`go test ./internal/chat -count=1`（149 秒）、`go test ./internal/agentloop -count=1` → 全部 exit 0。
  3. 写入者调用处：`agent/internal/chat/goalrunner_chat.go` 的 `runAgentLoopChat`，`chatContext` 组装后一行 `injectCompositionPlanContext(chatContext)`；存储根照预检取自 `projectstore.Current()`，没有改 harness。
  4. R9 → `TestBuildProjectsBoundedCompositionPlanContext`、`TestBuildCompositionPlanContextTotalBudgetDropsSections`、`TestBuildOmitsCompositionPlanContextWithoutKey`；旧快照兼容 → `TestCompositionPlanContextLegacySnapshotRoundTrip`；损坏警告 → `TestBuildCompositionPlanContextWarningKeepsFieldAbsent`；第二轮（自由态中性轮）→ `TestFreeStateNeutralModelSnapshotKeepsBoundedCompositionPlanContext`、`TestFreeStateNeutralModelSnapshotOmitsCompositionPlanWithoutKey`、`TestFreeStateNeutralModelSnapshotCarriesCompositionPlanCorruptionWarning`。
  5. prompt 落点勘察（只读）：「先提出完整方案、至多问三五个关键问题」这条行为指导在 prompt 层目前不存在；建议另立跨族段 `shared.discipline.propose_first`，锚点 `agent/rules/ruleset/resources/manifest.json` 与 `ruleset.go` 的 `postMigrationSectionIDs`。没有落位。
  6. 自行决定：decisions 只带修订号、类型、摘要，first_move 只带正文（与「不注入理由」同一口径）；合计预算按键名加正文计，超限按固定的逆优先序整段丢（顺序有测试锁定）；未知字段标记不单独注入。模型可见面在中性轮本来就不带 `warnings` 段：计划损坏的警告内容留在完整快照与审计里，模型只看得到「warnings 已省略」的记账——边界已写进自述。
  7. 零栈。
- 验收：**PASS，已合入 `713090d2`（2026-11-25 00:43）**。两轮。第一轮主管复跑四条命令全 0、读 diff 无异议；执行侧如实登记了一条覆盖边界——自由态的中性轮里 agentloop 按白名单重建上下文，会把 `composition_plan_context` 剥掉。主管裁定这是本卡目标的缺口（作曲主要发生在自由态），文件域加上 `agentloop/helpers.go`，作为第二轮发回同一个子代理；它照 lesson overlay 的三步带法补齐，并先删掉转移行确认测试变红、恢复后变绿。第二轮主管复跑七条命令全 0。未验：真实模型是否真的照计划行事（要真实 LLM 轮）；行为指导的落位另开卡。
