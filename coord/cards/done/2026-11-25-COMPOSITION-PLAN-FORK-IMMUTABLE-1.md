# 497 COMPOSITION-PLAN-FORK-IMMUTABLE-1：分叉与移动工程时不改写作曲计划的修订快照（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：已确认——作曲线由用户 2026-11-23 授权；本卡是主管对契约前提失效的修正（[作曲计划裁定 §四](../../decisions/2026-11-24-composition-plan-rulings.md)），取证见 [COMPOSITION-PLAN-FORK-PROBE-1](../../runs/COMPOSITION-PLAN-FORK-PROBE-1/REPORT.md)。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 依赖 494（已在 main）。与在飞的 495、496 文件域不相交，可并行。
- 背景（主管已实测，见取证报告）：`projectstore.rebindTree` 把 agent 存储下所有 `.json` 解析后重新编码写回，并把 `project_uuid` 换成新工程的。作曲计划的修订快照 `composition_plans/revisions/rev_<n>.json` 也是带 `project_uuid` 的 `.json`，于是工程分叉（`ForkAgentStore`）或整目录移动（`rebindRelocatedStore`）之后，子工程里每一条快照的字节都变了，`revisions_index` 里的 sha256 全部对不上：`Verify()` 报 `integrity_mismatch`，`LoadSnapshot` 把它当成被篡改的快照拒绝。把 `revisions/` 排除在改写之外后，同一个探针全部 `present`。
- 目标：
  1. **改写规则**：`agent/internal/projectstore/store.go` 的 `rebindTree` 跳过 agent 存储根下 `composition_plans/revisions/` 目录里的文件——不读、不改写、不重新编码。加一段注释写明原因（哈希索引的不可变快照；分叉、移动目录、文件夹导出三条路径都经过这里；先例是谱面草稿的 `.mid` 载荷本来就不被改写）。其余文件的行为一字不变。
  2. **改写层的测试**（`store_test.go` 里新增用例，不改既有用例；用 `t.TempDir()`）：store 里放 `composition_plans/plan.json`（带源工程的 `project_uuid`）、`composition_plans/revisions/rev_1.json`（同样带源 UUID；内容故意用非字母序的键和 4 空格缩进，好看出有没有被重新编码）、另一个普通 `.json`。经 `ForkAgentStore` 之后：普通 `.json` 与 `plan.json` 的 `project_uuid` 是新工程的；`rev_1.json` 与源文件逐字节相同；源 store 的文件字节不变。再经 `RebindProjectTree`（移动目录与导出用的入口）验一遍同样的断言。
  3. **计划层的测试**（新文件 `agent/internal/compositionplans/fork_test.go`，包内测试，可以导入 `projectstore`——取证报告里的探针就是这么写的）：
     - 分叉：`projectstore.Ensure` 建源工程 → 用 `Save` 存两版计划（修订 1、2）→ `Verify()` 全部 `present` → `projectstore.ForkAgentStore` → 子工程里 `Load()` 的 `project_uuid` 是子工程的、`plan_id` 与修订号不变；`Verify()` 的两条快照都是 `present`、没有计划级分歧；`LoadSnapshot(1)`、`LoadSnapshot(2)` 都读得出，内容与父工程同名快照相等（包括快照里的 `project_uuid` 仍是父工程的——断言这一点）；父工程 `Verify()` 仍全部 `present`。
     - 各自独立演进：子工程再 `Save` 一版（修订 3）后，父工程的修订号仍是 2、`Verify()` 仍全部 `present`；子工程是修订 3、三条都 `present`。
     - 移动目录：把整个工程目录（`.vit` 文件与旁边的 `.vit_agent`）复制到新路径后 `projectstore.Ensure(新路径, 同一个 UUID)` → `Verify()` 全部 `present`。
  4. **自述**里如实写出这条语义：「快照里的 `project_uuid` 是写下它时的工程身份，分叉后不随子工程改写」。
- 文件域：`agent/internal/projectstore/store.go`（只动 `rebindTree` 与它的注释）；`agent/internal/projectstore/store_test.go`（只新增用例）；`agent/internal/compositionplans/fork_test.go`（新文件）；`coord/runs/COMPOSITION-PLAN-FORK-IMMUTABLE-1/`。不改 `compositionplans` 的非测试代码，不改 harness、history、projectworkspace，不改任何既有用例。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。与 495、496 并行，文件域不相交。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/projectstore ./internal/compositionplans` → exit 0
  3. `go test ./internal/projectstore -count=1` → exit 0
  4. `go test ./internal/compositionplans -count=1` → exit 0
  5. `go test ./internal/history ./internal/harness ./internal/projectworkspace -run 'Fork|Rebind|Relocat|SaveAs|Export' -count=1` → exit 0（经过 `rebindTree` 的各条路径不回归）
  6. 回执不超过 12 行：diff 文件清单；五条命令与退出码；目标 2、3 各对应哪个测试函数；`rebindTree` 的实际改动（贴出那几行）；自行决定的地方；「零栈」
- 停止条件：跳过规则让任何既有测试失败 → 停下报告，贴失败输出；发现还有别的路径会改写或重新编码 `revisions/` 下的文件（例如打包、导出时转换 JSON）→ 停下报告，写明锚点；必须改 `compositionplans` 的非测试代码才能让目标 3 通过 → 停下报告，贴失败断言；`RebindProjectTree` 的现有调用方依赖「所有 `.json` 都被重新编码」这一行为 → 停下报告。
- 领取：2026-11-25 00:22 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planstore494`（同产线名新建的子代理：做 494 的那个 agent 在主管会话压缩后取不到句柄，续用不了；494 的 worktree 也已在合入后移除）/ 分支 `pc497-planfork` / worktree `D:/Vit_DAW_wt_pc497`（基线 = 本卡的领取提交，含 494 的合入 `03abfdf5`）
- 回执（`flash-worker` `planstore494` 同名新建；自述见 [PROGRESS](../../runs/COMPOSITION-PLAN-FORK-IMMUTABLE-1/PROGRESS.md)）：
  1. diff（相对基线 `3dfd0dde`，+407 行）：`agent/internal/projectstore/store.go`（+15）、`store_test.go`（+133，新增用例）、`agent/internal/compositionplans/fork_test.go`（新，+213）、`coord/runs/COMPOSITION-PLAN-FORK-IMMUTABLE-1/PROGRESS.md`；最终提交 `a542b826`（代码 `9f8bcc40`）。
  2. 命令（`agent/` 下）：`go build ./...`、`go vet ./internal/projectstore ./internal/compositionplans`、`go test ./internal/projectstore -count=1`、`go test ./internal/compositionplans -count=1`、`go test ./internal/history ./internal/harness ./internal/projectworkspace -run 'Fork|Rebind|Relocat|SaveAs|Export' -count=1` → 全部 exit 0。
  3. 未改代码时先跑红（exit 1）：三条计划层测试都失败在「snapshot 1 state = integrity_mismatch」，分叉与移动目录两腿同型。
  4. `rebindTree` 的改动：`IsDir` 判断之后、扩展名分派之前，`filepath.Rel(root, path)` 的目录部分不分大小写等于 `composition_plans/revisions` 就 `return nil`，配 12 行注释。
  5. 目标 2 → `TestRebindSkipsCompositionPlanRevisionSnapshots`；目标 3 → `TestForkAgentStoreCarriesSnapshotsVerbatim`、`TestForkChildEvolvesWithoutTouchingParentHistory`、`TestRelocatedProjectKeepsSnapshotsVerifiable`。
  6. 自行决定：用 `EqualFold` 的目录级精确匹配（防 `revisions_old` 这类目录被误伤）；跳过放在扩展名分派之前；夹具里顺带验了 `project_path` 的改写没有回归。
  7. 零栈。
- 验收：**PASS，已合入 `2b618b11`（2026-11-25 00:31）**。一轮过。主管复跑五条命令全部 exit 0（`compositionplans` 16 个测试函数），并用自己的 overlay 探针在该分支上独立验证：分叉出的子工程修订 1、2都是 `present`，`LoadSnapshot(1)` 可用，父工程不变。那次探针第一次跑的时候 overlay 映射的是主检出路径、命令却跑在工作树里，输出「no tests to run」，主管没有采信，改正路径重跑后才算数。合入后在 main 上跑了一遍 `go test ./internal/...`：105 个有测试的包里 104 个通过，唯一失败是 `internal/legamedesign` 的 `TestFixtureMatchesDesignSource`——主检出里设计源原件是 LF、测试副本是 CRLF，逐字节比较误报；全新检出里通过，11-18 起就如此，与本卡无关，另开 499（[取证](../../runs/GO-FULLTEST-20261125/README.md)）。未验：经 harness 真实 save_as、导出、移动路径的集成，归 498。
