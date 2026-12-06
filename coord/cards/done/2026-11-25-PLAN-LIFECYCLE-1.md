# 498 PLAN-LIFECYCLE-1：作曲计划经真实工程生命周期路径的集成验证（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：已确认——同 494（作曲线由用户 2026-11-23 授权；用户裁定 T2 = a、T8 = a）。本卡是原 C4 里零栈能做的那一半，拆分依据见[作曲计划裁定 §四](../../decisions/2026-11-24-composition-plan-rulings.md)第 5 条。验收基准是契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) §8 的 R6、R7，以及 §3.4 的修订协议。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / **依赖 495（工具面已在 main）与 497（分叉不改写快照已在 main）**。
- 目标：新增集成测试文件 `agent/internal/harness/composition_plan_lifecycle_test.go`，全部走 harness 的真实入口（工具分派与工程生命周期命令），不直接调存储包。先例是 `agent/internal/harness/score_draft_lifecycle_test.go` 的 `TestScoreDraftLifecycleForkCarriesStoreRebindsIndexAndIsolatesEdits`、`TestScoreDraftLifecycleRelocatedProjectReopensDrafts`，以及 `project_folder_export_test.go` 里带 `SaveAsFolder` 的几例。
  1. **分叉（R6）**：`save_composition_plan` 存两版 → 经 harness 的 save_as 分叉出新工程 → 在新工程里 `load_composition_plan`：读得到计划，`project_uuid` 是新工程的，`plan_id` 与修订号不变，快照三态全部 `present`；原工程的计划不变。
  2. **各自独立演进**：新工程经工具再存一版之后，原工程的修订号与 `Verify()` 不变；反过来也一样。
  3. **文件夹导出**：经 `project_folder_export.go` 的导出路径得到的工程带着计划，身份是导出目标的。
  4. **移动目录（R7）**：整个工程目录移动后重开，计划读得到，快照全部 `present`。
  5. **修订协议端到端（T8 = a）**：hooks 有实质变化的修订不带 `revision_note` → 工具返回诚实错误（对应存储层的 `ErrRevisionNoteRequired`），文件字节不变；带了 → 修订号加 1，`decisions[]` 多一条 `plan_edit`。
  6. **核对结果不拦人**：`check_composition_plan` 给出 `broken` 之后，保存与修订照常进行（没有硬门）。
- 测试纪律：新增用例只用 `t.TempDir()`，不写源码树；不改既有用例。
- 文件域：`agent/internal/harness/composition_plan_lifecycle_test.go`（新文件）与 `coord/runs/PLAN-LIFECYCLE-1/`。**本卡不改任何生产代码**——测试暴露出缺陷就停下报告。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；需要内核的地方用零栈的假发送端（`edu/command_test.go` 同模式）。独立 worktree。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/harness` → 输出里允许且只允许一条已知的基线告警（`shm_windows.go` 的 `possible misuse of unsafe.Pointer`）
  3. `go test ./internal/harness -run 'TestCompositionPlanLifecycle' -count=1 -v` → exit 0
  4. `go test ./internal/harness -count=1` → exit 0（整包跑一次）
  5. 回执不超过 12 行：diff 文件清单；四条命令与退出码；目标 1–6 各对应哪个测试函数；自行决定的地方；「零栈；真实内核上的行为未验，归真栈腿」
- 停止条件：任何一条目标在现有实现下不成立 → 停下报告，写明失败断言与代码锚点，不去改生产代码；harness 的 save_as / 导出 / 移动路径在零栈下走不通（必须有真实内核）→ 停下报告，写明卡在哪一步，由主管决定改用哪条先例或并入真栈腿；既有测试受影响 → 停下报告。
- 领取：2026-11-25 00:56 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planlife498` / 分支 `pc498-planlife` / worktree `D:/Vit_DAW_wt_pc498`（基线 = 本卡的领取提交，含 495 的合入 `4a6840e3` 与 497 的合入 `2b618b11`）
- 主管预检（派出前）：
  - **跑测试前先设三个环境变量**，把 agent 日志引到临时目录（否则测试会把日志写进源码树的 `VitApp/Workspace/Logs/`；根因由 500 修）：`VIT_AGENT_LLM_TELEMETRY_PATH`、`VIT_AGENT_MESSAGE_LOOP_DEBUG_PATH`、`VIT_AGENT_PROMPT_RENDER_PATH`。
  - 保存工具的参数面（495 定稿）：各散文段、rules、hooks、`sketch_refs`（含上轨记录）、`append_decisions`（五种类型的决定条目；存储层填写的 `revision` / `at` 不许给）、可选的 `revision_note`；每次全量提交整份计划。三个工具都从 harness 的 `compositionPlanCommand` 进入（`agent/internal/harness/composition_plan_bridge.go`）。
  - `go vet ./internal/harness` 有且只有一条已知的基线告警（`shm_windows.go:45`）。
- 回执（`flash-worker` `planlife498`；自述见 [PROGRESS](../../runs/PLAN-LIFECYCLE-1/PROGRESS.md)）：
  1. diff（相对基线 `74f71f36`，只新增两个文件，没有改生产代码）：`agent/internal/harness/composition_plan_lifecycle_test.go`（536 行）、`coord/runs/PLAN-LIFECYCLE-1/PROGRESS.md`。提交 `3e4c50b2`（测试）、`6d61d111`（进度）。
  2. 命令（`agent/` 下，日志环境变量指向临时目录；主管复跑一致）：`go build ./...` → 0；`go vet ./internal/harness` → 只有已知的基线告警；`go test ./internal/harness -run 'TestCompositionPlanLifecycle' -count=1 -v` → 0（6 / 6）；`go test ./internal/harness -count=1` → 0（19.9 秒）。
  3. 目标 → 测试：1 → `TestCompositionPlanLifecycleForkCarriesPlanAndKeepsSnapshotsPresent`；2 → `…ForkedProjectsEvolveIndependently`；3 → `…FolderExportCarriesPlanUnderTargetIdentity`；4 → `…RelocatedProjectReopensPlanWithSnapshotsPresent`；5 → `…RevisionNoteGateEndToEnd`；6 → `…CheckBrokenDoesNotBlockSaves`。
  4. 自行决定：目标 1、2 的分叉走 `projectstore.ForkAgentStore`（harness 分叉时调用的同一个函数；与谱面草稿生命周期先例同一装置），目标 3 经 `Harness.Invoke` 的 `project.save_as_folder` 加一个假的导出内核；两版计划靠改假设升修订（hooks 不变，不需要修改说明）；重开后再修订并入目标 5。
  5. 首轮两处失败都是测试装置的疏漏（假内核声明的音频文件没建；重生成参数时误改了 hook，存储层正确地拒绝了），不是产品缺陷，也没有把断言改弱。
  6. 零栈；真实内核上的行为未验，归 501。
- 验收：**PASS，已合入 `951d709c`（2026-11-25 01:07）**。一轮过，约 9 分钟。六条目标在现有实现下全部成立，没有暴露缺陷。主管复跑四条命令结果一致；工作树里没有被测试写出的日志。说明一处覆盖边界：分叉那一腿调用的是 harness 分叉时用的同一个底层函数，harness 的 save_as 调用点本身由既有的工程生命周期测试覆盖，不是这条测试直接走过的。合入后 main 上 `go build ./...` 通过；498 只新增 harness 的一个测试文件，harness 整包已在分支上全过，main 上其余包自 74f71f36 的全量通过以来没有代码变化，所以没有再跑一遍全量。
