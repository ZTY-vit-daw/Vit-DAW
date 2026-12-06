# RECEIPT-VOCAB-ALIGN-1：goal_status 词汇两站点对齐（334 尾巴）

- 池序 458；P3；PC；发卡=lead（2026-11-21，[裁定档](../../rulings/2026-11-21-receipt-vocabulary-ruling.md)）；派发确认=free 车道授权；验收负责人=lead。

## 目标

1. 两站点自相矛盾对齐（completed+Error/拒绝 → failed）：
   - `agent/internal/chat/mix_tick_confirmation.go:235-242`（expired_pending_mix_tick_candidate）
   - `agent/internal/chat/mix_treatment_confirmation.go:107-116`（refused_d1_admission_mismatch）
2. 同步核对/更新钉死测试（confirm_chat_1、server_test 相关断言）：期望改到新口径=合规，**不得删除断言或弱化覆盖**。
3. 词汇约定落锚：chat 包内一处包级注释（或既有契约注释位）写明「goal_status=轮次收束状态；动作结果由 stop_reason/Error/blocked/refused/mutation_performed 承载；completed 与 Error/显式拒绝同卷=违例」。
4. 回归：`go build ./...` + `go test ./internal/chat -count=1` exit 0。

## 约束与验收

- 文件域：上述两文件+测试文件+`coord/runs/RECEIPT-VOCAB-ALIGN-1/`。不改其余五站点（裁定维持 completed）。
- §12 纪律；回执≤15 行。worktree：新建，分支 `pc458-vocab`。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 vocab458）
- 领取时 main HEAD：`900f9791f736b7fe9612b08e9b0e7cc4b6bf47b2`（=本卡派发提交）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 vocab458）／PC（Windows Git Bash）
- 分支：`pc458-vocab`；worktree：`D:/Vit_DAW_wt_pc458`（基线=领取时 main HEAD，干净检出）
- 领取时 main 工作树 diff（与本卡不重叠）：CURRENT-STATE.md / VitApp Workspace / 各 runs 工件 / .vit_derived 等——领取前既有改动，不整理不覆盖
- 本轮范围：两站点对齐+chat 包级词汇锚+钉死测试同步（agent/internal/chat 6 文件）+本卡 coord 文件
- 执行进度日志：`coord/runs/RECEIPT-VOCAB-ALIGN-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：vocab458（worktree `D:/Vit_DAW_wt_pc458`，分支 `pc458-vocab`）；提交 `f21991c9`（6 文件，+30/-3）；fast-forward 合入 main（900f9791→f21991c9，无冲突）；未 push 未 amend。
- 验收命令+退出码（worktree 与合入后 main 双跑一致）：`cd agent && go build ./...` exit 0；`go test ./internal/chat -count=1` exit 0（ok，~130s）。
- 站点1 `mix_tick_confirmation.go`（expired_pending_mix_tick_candidate）：`GoalStatus "completed"`→`string(agentruntime.StatusFailed)`，completed+Error 同卷违例消除，Reply/StopReason/Error 不变。
- 站点2 `mix_treatment_confirmation.go`（refused_d1_admission_mismatch）：`StatusCompleted`→`StatusFailed`，显式拒绝+completed 违例消除，refused 标记/mutation_performed:false 不变。
- 词汇锚：`internal/chat/server.go` 顶部新增 Package chat doc 注释（goal_status=轮次收束；动作结果由 stop_reason/Error/blocked/refused/mutation_performed 承载；唯一违例形态=completed 与 Error/显式拒绝同卷；登记防御分支提示）。
- 钉死测试同步（覆盖只增不减）：①`mix_treatment_d1_guard_test.go` approve-face 拒绝测试期望 StatusCompleted→StatusFailed（旧口径期望改新口径）；②`server_test.go` 两个 expiry 测试、③`continuation_scheduler_test.go` park 收束测试各补钉 `GoalStatus=="failed"`——原 StopReason/Error/park 断言全部原样保留；定向四钉复跑全 PASS。
- 测试卫生：纯 Go 单测（零真栈占用、零 fixture/sealed 触碰、运行态零落盘源码树）；confirm_chat_1 冒测脚本核对无涉（仅观察 goal_status，边界钉 waiting_*，不钉两站点）——无需改。
- 遗留/风险：①域外观察（不动，候裁定）：`goalrunner_chat.go:2704-2718` 同 stop_reason 的 goalrunner 面在 WaitingConfirmation+无 Continuation 时置 StatusCompleted+拒绝 reason，形似同卷违例——不在裁定两站点清单、不在本卡文件域，只登记；②裁定其余五站点维持 completed 未动；③`chatResponseFromPendingPlanDecision` 防御分支维持登记不修。
- 证据：`coord/runs/RECEIPT-VOCAB-ALIGN-1/`（PROGRESS.md 全步骤日志）。
