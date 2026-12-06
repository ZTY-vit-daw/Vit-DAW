# 495 COMPOSITION-PLAN-BRIDGE-1：作曲计划的工具面与核对（C2；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 494（用户 2026-11-24 裁定 T2 = a、T8 = a，见[作曲计划裁定](../../decisions/2026-11-24-composition-plan-rulings.md)）。规格是契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) 的 §5（hooks 核对）与 §7（工具面）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 2 小时 / **依赖 494 COMPOSITION-PLAN-STORE-1 合入 main**（用到它的包）；与 496 文件域不相交，可在 494 合入后并行。
- 目标：
  1. **三个工具**（契约 §7.1，登记进 `agent/internal/tools/catalog.go`）：
     - `save_composition_plan`（别名 `composition_plan.save`，RiskConfirm，与 `save_score_draft` 同档）：参数是各散文段、rules、open_questions、assumptions、hooks 与可选的 `revision_note`；全缺省拒绝（不许存空计划）。
     - `load_composition_plan`（`composition_plan.load`，RiskDirect）：返回计划全文、快照三态与软上界用量；没有计划时如实返回空态。
     - `check_composition_plan`（别名 `score.plan_check`，RiskDirect）：参数 `hook_ids?`、`overrides?`（临时寻址覆盖，不落盘）。
  2. **桥接**：新文件 `agent/internal/harness/composition_plan_bridge.go`——保存与读取走 494 的包，存储根的取法照 `score_draft_bridge.go` 的先例。`harness.go` 里只加分派必需的行，不超过 10 行。
  3. **核对**：新文件 `agent/internal/harness/composition_plan_check.go`，按契约 §5：四类 hook（`interval_compare`、`transformation_present`、`property_window`、`structure_shape`）；每个 hook 的结论是 `held`、`broken`、`unverifiable` 三者之一，`unverifiable` 必须带原因；用到小节寻址的 hook 先过单速度与单拍号的守门（照 `edu/command.go` 里 analyze 的做法），守门不过就标 `unverifiable`，不猜；判定复用 `edu` 包已有的三个判定器与变换检测，语义不改；`evidence_refs` 的形态对齐 `analyze_midi_transformations`；核对结果只披露，不自动改计划、不自动改音乐。已上轨片段的引用在核对时重新解析，解析不到就标 `unverifiable`。
  4. **接线面**：`save_score_draft` 等谱面草稿工具在哪里登记、归一化、进白名单、写回执文案，这三个工具就照着做；逐处在回执里列出。修订协议不设硬门（T8 = a）——存储层已有的「hooks 有实质变化必须带修改说明」是唯一的约束，工具层不再加别的门。
- 测试（新增，不改既有用例；用 `t.TempDir()`）：契约 §8 的 R8 与 R10——
  - R8：计划里有未知类型的 hook（模拟未来版本）：条目保留并披露，未知的拒绝执行，其余照跑。
  - R10：draft 范围的核对，用零栈的假内核发送端（`edu/command_test.go` 同模式）：`held`、`broken`、`unverifiable` 三路各至少一例；`broken` 附出错音的定位；守门不过时 `unverifiable` 带原因。
  - 另加工具登记、参数归一化各一例；真实的 live clip 核对留给 C4 的真栈腿。
- 文件域：`agent/internal/tools/catalog.go`（含测试）；`agent/internal/harness/` 下的新文件与 `harness.go` 的分派增量；接线确有需要时，`agent/internal/chat/goalrunner_chat.go` 的白名单与 `agent/internal/presenter/reply.go` 的文案分支（各含测试）；`coord/runs/COMPOSITION-PLAN-BRIDGE-1/`。不改 `compositionplans` 包、不改 `edu` 包、不改内核。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/tools ./internal/harness` → 输出里允许且只允许一条已知的基线告警（`shm_windows.go` 的 `possible misuse of unsafe.Pointer`），不得有别的
  3. `go test ./internal/harness -run 'TestCompositionPlan' -count=1` → exit 0
  4. `go test ./internal/tools -count=1` → exit 0
  5. 若动了白名单或文案：`go test ./internal/chat -count=1`、`go test ./internal/presenter -count=1` → exit 0
  6. 回执不超过 12 行：diff 文件清单；各条命令与退出码；接线面逐处清单；R8、R10 各对应哪个测试函数；自行决定的地方；「零栈；真实内核上的核对未验，归 C4」
- 停止条件：需要改 494 的包的语义 → 停下报告；需要改 `edu` 的判定核 → 停下报告；内核缺命令 → 按 `unverifiable` 处理并在回执里列出；既有测试受影响 → 停下报告。
- 领取：2026-11-25 00:25（11-24 晚窗的延续，flash 窗口之外派出的） / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planbridge495` / 分支 `pc495-planbridge` / worktree `D:/Vit_DAW_wt_pc495`（基线 = 本卡的领取提交，含 494 的合入 `03abfdf5`）
- 主管预检（派出前，2026-11-25 00:20）：
  - 接线面已核对：`save_score_draft` 的登记、归一化与分派都在 `agent/internal/tools/catalog.go` 与 `agent/internal/harness/`（`score_draft_bridge.go`、`harness.go`）；`chat` 包的非测试代码不引用它；`agentloop/execution_memory.go` 只登记了 `promote_score_draft`。三个新工具都不需要登记到执行记忆。白名单与回执文案确有需要再动（照 490 的先例：`goalrunner_chat.go` 加行并另起测试文件，`presenter/reply.go` 加分支与测试）。
  - 授权：为登记新工具而在 `tools/catalog_test.go` 里新增用例属于本卡范围；既有用例要改则停下报告。
  - 存储包的对外接口：`compositionplans.New(root, projectUUID)`、`RootForAgentStore(agentRoot)`、`(*Store).Load / Save / Verify / LoadSnapshot`，哨兵错误 `ErrRevisionNoteRequired` 等（`agent/internal/compositionplans/store.go` 顶部）；自述 `coord/runs/COMPOSITION-PLAN-STORE-1/PROGRESS.md`。
- 回执（`flash-worker` `planbridge495`；自述见 [PROGRESS](../../runs/COMPOSITION-PLAN-BRIDGE-1/PROGRESS.md)）：
  1. diff（相对基线 `425ef1eb`）：`agent/internal/tools/catalog.go`（+18）、`catalog_test.go`（+66）、`agent/internal/harness/harness.go`（+6，一条 case 三个命令）、新文件 `harness/composition_plan_bridge.go`、`composition_plan_check.go`、`composition_plan_bridge_test.go`、`composition_plan_check_test.go`；第二轮 `composition_plan_bridge.go`（+33）、`composition_plan_bridge_test.go`（+215 / −5）。最终提交 `d4aeebcf`（第一轮 `09d6047c`）。
  2. 命令（`agent/` 下，主管复跑）：`go build ./...` → 0；`go vet ./internal/tools ./internal/harness` → 只有已知的基线告警；`go test ./internal/harness -run 'TestCompositionPlan' -count=1` → 0（12 个测试函数）；`go test ./internal/tools -count=1` → 0；`go test ./internal/harness -count=1` → 0。卡面第 5 条不触发：白名单与回执文案都没动（`save_score_draft` 的先例同样不在 chat 的能力白名单里，也没有 presenter 分支）。
  3. 接线面：登记 = `tools/catalog.go`（argHint 三个 case 与三条 spec）；归一化 = `harness/composition_plan_bridge.go` 的 `compositionPlanSpecFromArgs`；分派 = `harness.go` 一条 case 进 `compositionPlanCommand`；白名单、回执文案、执行记忆 = 未动。
  4. R8 → `TestCompositionPlanCheckUnknownHookKindR8`；R10 → `TestCompositionPlanCheckThreeVerdictsR10`（held / broken / unverifiable 三路，broken 附错音定位，多段速度的守门失败带原因；零栈的假内核发送端）。另有保存的归一化与往返、全缺省拒绝、修订说明的门、空态读取、无内核时的片段寻址、`hook_ids` 与 `overrides` 各一例；第二轮加决定日志追加四例。
  5. 自行决定 12 处（PROGRESS 逐条），要点：`property_window` 的属性名闭集六个；`structure_shape` 复用 property 字段承载指标名；按轨寻址的音符级 hook 判 `unverifiable`；草稿侧的小节门依据取自草稿 SMF 的元事件；空窗口的判定（音高属性无证据不判成立）；`overrides` 与 `hook_ids` 不认识就报错，不静默忽略；核对回执补 `kernel_connected`、`unknown_fields` 等披露字段。
  6. 零栈；真实内核上的核对未验，归 498 与 501。
- 验收：**PASS，已合入 `4a6840e3`（2026-11-25 00:55）**。两轮。第一轮主管复跑通过，读 diff 抽查了两处高风险逻辑（来源拿不到或证据不足时会不会默认成立；片段陈旧时会不会误判成不成立）——都不会：属性名不认识、来源拿不到、缺阈值、窗口里没有音，一律 `unverifiable`；只有找出越界的音才判 `broken`。执行侧在自行决定第 9 条里登记「工具面不暴露决定日志的追加」，主管裁定为缺口：用户为 T2 选的是决定内嵌在计划里，工具面只收 `revision_note` 的话，五种条目类型里有四种记不进去。作为第二轮发回同一个子代理，补上 `append_decisions`（存储层填写的字段不许调用方给，未知类型与空摘要拒绝，文件字节不变）。第二轮主管复跑五条命令全 0。`sketch_refs`（含上轨记录）第一轮就已接上。遗留边界：chat 的计划模式下看不到 `load` / `check` 两个工具（与谱面草稿工具族同状），是否加白名单行留待后续裁定。
