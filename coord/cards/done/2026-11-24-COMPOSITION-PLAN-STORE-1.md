# 494 COMPOSITION-PLAN-STORE-1：作曲计划的存储（C1；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-24 裁定 T2 = a、T8 = a（[作曲计划裁定](../../decisions/2026-11-24-composition-plan-rulings.md)）；作曲线本身由用户 2026-11-23 授权。设计规格是契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md)，本卡落实其中 §2（schema v0）、§3.2（生命周期）、§3.4（版本化）、§6（决策日志）的存储层。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖无。后续两张（工具与核对、注入）都依赖本卡的包。
- 目标：新建包 `agent/internal/compositionplans/`（`types.go`、`store.go`、`verify.go` 与同包测试，全部是新文件），提供作曲计划的读写与校验。对外接口的命名由执行侧按仓库惯例定，但必须满足：
  1. **文件布局**：agent store 根下 `<projectUUID>/composition_plans/plan.json`（当前计划）与 `revisions/rev_<n>.json`（每次修订的不可变快照）。全部是 `.json`；计划文档顶层必须有键 `project_uuid`（工程分叉时的自动改写只认 `.json` 文件和这个键名，契约 P3）。
  2. **schema v0**（契约 §2.2 字段表逐条落实）：`schema_version` 恒为 `vit_composition_plan.v0`，其他值读写都拒绝；`plan_id` 为 `plan_` 加 16 位小写十六进制，创建后不变；`revision` 从 1 起单调递增；各散文段与列表的条数、长度上界按字段表（hooks 最多 5 条、sketch_refs 最多 4 条、assumptions 最多 4 条、rules 3–5 条、decisions 每条不超过 240 runes 等）；`open_questions` 允许 0–5 条；`plan.json` 全文 32 KB 是软上界——超限如实披露，不拒绝。
  3. **保存**：原子写（临时文件再改名）。相对当前修订有实质变化（任一散文段或 hooks 有变化）才升修订号并先写快照、再更新 `plan.json`；只改时间戳或披露字段不升修订号。hooks 有实质变化时必须带修改说明，修改说明成为 `decisions[]` 的一条（这是软约束，不设别的硬门）。
  4. **决策日志**（T2 = a）：`decisions[]` 在计划文件内、只追加；`kind` 取 `plan_edit`、`music_edit`、`question_resolved`、`rejected_attempt`、`audition_feedback` 之一，未知值拒绝。
  5. **重开**：`plan.json` 缺失 = 没有计划，返回空缺省，不预创建文件、不报错；JSON 损坏 = 明确报错，不静默重建；`revisions_index` 逐条核对 sha256，快照状态为 `present`、`missing`、`integrity_mismatch` 三态，如实披露，不删除也不改写。
  6. **兼容**（AGENTS §11）：旧工程没有 `composition_plans` 目录，语义就是没有计划；未来版本多出来的字段原样保留并标记 `unknown_fields`，不因未知字段拒绝读取。
- 测试（新增；用 `t.TempDir()`，不得写源码树）：把契约 §8 的 R1–R5 与 R7 做成单元测试——
  - R1 新建并保存：两个文件都在；`plan_id` 格式合法；`revisions_index` 的 sha256 等于实测值。
  - R2 重开往返一致；没有计划的工程重开得到空缺省，且没有创建任何文件。
  - R3 修订：修订号变 2；上一版快照字节不变；`decisions[]` 多一条；hooks 超过 5 条被拒绝；只改时间戳不升修订号。
  - R4 未知 `schema_version`：读拒绝、写拒绝，原文件字节不变。
  - R5 损坏与缺失：JSON 损坏明确报错；快照缺失披露为 `missing`；都不静默重建。
  - R7 移动目录后重开：引用不断，`revisions_index` 全部 `present`。
  - 另加两条：目录下所有文件都是 `.json` 且顶层有 `project_uuid` 键（分叉自动携带所依赖的两个性质）；`project_uuid` 与所在目录的工程身份不符时拒绝（fail-closed）。
- 文件域：只写 `agent/internal/compositionplans/`（新目录）与 `coord/runs/COMPOSITION-PLAN-STORE-1/`。其余任何文件不改；参照的先例只读：`agent/internal/scoredrafts/`（存储与三态先例）、`agent/internal/projectstore/store.go`（fork 时的整树复制与键名改写）。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。本窗无其他在飞卡。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/compositionplans` → exit 0
  3. `go test ./internal/compositionplans -count=1` → exit 0
  4. 回执不超过 12 行：diff 文件清单；三条命令与退出码；对外接口一览（类型与函数签名）；R1–R5、R7 各对应哪个测试函数；与契约不一致或契约没写清、由执行侧自行决定的地方逐条列出；「零栈」
- 停止条件：发现必须改 `scoredrafts`、`projectstore` 或任何既有文件才能实现 → 停下报告；契约字段表自相矛盾、或与仓库现状冲突以致无法按字面实现 → 停下报告，写明是哪一条、冲突在哪，不自行改规格；既有测试受影响 → 停下报告。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planstore494` / 分支 `pc494-planstore` / worktree `D:/Vit_DAW_wt_pc494`（基线 = 本卡的领取提交）
- 回执（`flash-worker` `planstore494`；完整自述见 [PROGRESS](../../runs/COMPOSITION-PLAN-STORE-1/PROGRESS.md)）：
  1. diff（新包 4 个文件，共 2535 行，文件域内）：`agent/internal/compositionplans/types.go`、`store.go`、`verify.go`、`compositionplans_test.go`；另 `coord/runs/COMPOSITION-PLAN-STORE-1/PROGRESS.md`。
  2. 命令（`agent/` 下）：`go build ./...` exit 0；`go vet ./internal/compositionplans` exit 0；`go test ./internal/compositionplans -count=1` exit 0（13 个测试函数，含子测试 22 个）。
  3. 对外接口：`Store{Root, ProjectUUID}`；`New(root, projectUUID)`、`RootForAgentStore(agentStoreRoot)`、`(*Store).Load / Save / Verify / LoadSnapshot / Ensure`；哨兵错误 `ErrUnsupportedSchema`、`ErrProjectMismatch`、`ErrPathEscape`、`ErrInvalidPlanID`、`ErrInvalidSpec`、`ErrCorruptPlan`、`ErrRevisionNotFound`、`ErrRevisionNoteRequired`。
  4. 契约验收项 → 测试函数：R1 `TestSaveCreatesPlanAndSnapshotR1`；R2 `TestReopenRoundTripAndEmptyDefaultR2`；R3 `TestRevisionBumpSnapshotImmutableAndBoundsR3`；R4 `TestUnknownSchemaVersionFailClosedR4`；R5 `TestCorruptionAndMissingSnapshotR5`；R7 `TestRelocationKeepsReferencesR7`。
  5. 自行决定 7 处（PROGRESS「执行侧自行决定点」1–7）：快照不含 revisions_index；实质变化取全部内容面；240 runes 按分字段计；未知枚举的读写策略；binds_rule 双向一致；revision_note 自动成为一条 `plan_edit` 决定；孤儿快照与索引缺口只披露。
  6. 零栈。
- 验收：**PASS，已合入 `03abfdf5`（2026-11-25 00:00）**。两轮。R1（`46eea005`）主管读 diff 查出两处与裁定不符：hooks 有实质变化却缺修改说明时只披露、不拒绝（已裁定为写前拒绝；T8 = a 管的是核对结果不拦人，不是这一条）；未知的 rule check 在写入路径被拒，与回执声明的相反。R2（`5f98ba13`）两处改正，并补 `TestUnknownEnumValuesKeptAndDisclosed`。主管复跑三条命令全部 exit 0，测试连跑 3 次；读 `Save` 确认拒绝发生在任何写入之前，快照先写、`plan.json` 后写，都是临时文件加重命名。worktree 已在合入后移除，分支保留。未验：工程分叉时的自动携带与键名改写，归 C4。
