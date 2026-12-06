# SCORE-DRAFT-LIFECYCLE-1：草稿生命周期集成验证（400 实施子卡 5.4）

- 池序 453；P3；PC；发卡=lead（2026-11-21 晨会）；派发确认=同批；验收负责人=lead。
- **依赖：449+450 合入后随时可插（测试为主）。**

## 目标（依 CONTRACT §5.4）

- `internal/harness/` 新 lifecycle 集成测试文件 + export_v2 披露增量 ≤2 文件。
- §4 R5/R6/R7/R15 集成验证：fork/rebind 携带、reopen 可见、export v1 不携带+披露（T5=a）。
- 确认 ForkAgentStore/rebind 携带无需产品代码；**若发现需要改产品代码，停手上交证据**（这是本卡的判定性产出）。
- 验收：`go test ./internal/harness -count=1` exit 0（新增用例全绿）；§12 纪律；回执≤15 行。

## 证据索引

- 契约 §5.4+R5/R6/R7/R15；裁定档 T5。worktree：新建，分支 `pc453-draftlife`。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 draftlife453）
- 领取时 main HEAD：`900f9791f736b7fe9612b08e9b0e7cc4b6bf47b2`
- owner：免费车道执行子代理（GLM-5.3 flash 产线 draftlife453）／PC（Windows Git Bash）
- 分支：`pc453-draftlife`；worktree：`D:/Vit_DAW_wt_pc453`（基线=领取时 main HEAD，干净检出，status/diff 均空）
- 领取时 main 工作树 diff：预存在改动（CURRENT-STATE.md、VitApp 设置、多份 runs 工件等）与本卡文件域零重叠，不整理不覆盖
- 本轮范围：`agent/internal/harness/score_draft_lifecycle_test.go`（新增）+ R15 披露增量 ≤2 产品文件（`agent/internal/projectpackage/export_v2.go`、`agent/internal/harness/project_folder_export.go`）+ 本卡 coord 文件
- 执行进度日志：`coord/runs/SCORE-DRAFT-LIFECYCLE-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：draftlife453（worktree D:/Vit_DAW_wt_pc453，分支 pc453-draftlife）。
- 判定性产出（卡面核心）：**R5/R6/R7 fork/rebind 携带无需产品代码成立**——ForkAgentStore 整树 copyDir+rebindTree 改写 index 的 project_uuid（projectstore/store.go:367/:588/:656-658）、rebindRelocatedStore（:224-243，Ensure→Load 路径失配分支）零改动通过集成测试；唯一产品改动=R15 披露增量（卡面授权 ≤2 文件，恰 2 个）。
- 提交：`adcc5b35`（lifecycle 测试 590 行+披露增量，3 文件 630+/0-）→ merge `c85611cf` 合入本地 main（--no-ff，无冲突；main 期间被 469 推进至 c479e912，ort 正常合入；未 push 未 amend）。
- 验收命令+退出码（worktree 与合入后 main 双跑一致）：`go build ./...` exit 0；`go test ./internal/harness ./internal/projectpackage ./internal/projectstore ./internal/scoredrafts -count=1` 四包全 ok，exit 0。
- 新用例：R5+R6 fork 携带/rebind 重绑/隔离（0.11s）、R7 移目录 reopen（0.08s）、R15 双 media policy 导出边界+披露（0.33s）全 PASS；无断言放宽。
- R15 诚实边界（披露双面）：导出清单（package_manifest 的 media 面）两 policy 下均不含草稿（T5=a，453 前已成立、测试钉死为回归）；草稿库经 agent-store fork 腿随导出目录走（契约 §3.2/§3.6 fork 语义，R5 同证）——save_as_folder 既是 fork 又是导出，披露句同时陈述两点，回执与清单字段同源一致。
- 测试卫生：全 t.TempDir + folderExportKernel fake kernel（零真实栈，未占用 PC-RUNTIME-STACK）；披露构造只读 LoadIndex 不建目录（旧工程 R8「不预创建」语义不受影响）；未触 sealed/holdout。
- 过程披露：首轮 gate 2 FAIL 为测试 helper 自身缺陷（os.WriteFile 不建父目录），修后全绿；非产品缺陷，无同因重复失败。
- 遗留/风险：真栈腿未跑（本卡零栈定位；契约「真栈腿至少 R1/R2/R13」由 449/452 真栈卡覆盖）；`copy_referenced_drafts` 策略留后续 additive（T5=a 明示）。
- 证据：`coord/runs/SCORE-DRAFT-LIFECYCLE-1/`（PROGRESS.md 全日志+baseline.md+gate_evidence.md）。
