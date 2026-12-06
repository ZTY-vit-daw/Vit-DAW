# 596 CHAT-DEFECTS-FORENSICS-1：582 暴露的对话/执行缺陷只读取证

- 发卡：lead（2026-12-02，全面修补轮）
- 派发确认：已确认（用户 2026-12-02 19:5x 选择「先开只读取证卡」）
- 验收负责人：lead
- 优先级 / 预估 / 依赖：P2 / 2–4 小时 / 无；只读、零栈

## 目标

对 582 甲臂暴露的两个产品缺陷给出根因、代码锚点、最小修法建议与风险；**不改产品代码**。

1. **黑板快路径误截**：「工程黑板状态」确定性快路径截走含「工程+完成」的消息（582 run 1，回复变成混音状态汇报，未进入作曲任务）。查：触发词/路由判据、命中后为何不回落、与普通工程会话意图的边界。
2. **确认续跑缺 pending**：`waiting_confirmation` 续跑报 `confirmation continuation is missing pending tool call`（582 run 2；同族另见 `artifact_id is required`）。查：pending_interaction 的持久化/重建、续跑入口读的是哪一面、何时被清空。
3. **附带登记（不扩域）**：对话面只存最终回执、中间工具态不可见；只写影响与证据，不给修法。

## 证据源

- `coord/runs/582-THESIS-CH3-COMPOSE-AB-1/README.md` §五（run 1–4 表、两个缺陷）；
- `coord/runs/582-THESIS-CH3-COMPOSE-AB-1/arm-a/run_20261202_180832/`（对话全文、`agent_message_loop_debug.jsonl`、plan.json、日志）；
- 代码（只读）：`agent/internal/chat`、`agent/internal/agentloop`、`agent/internal/goalrunner`、`agent/internal/harness`。

## 产出

`coord/runs/596-CHAT-DEFECTS-FORENSICS-1/REPORT.md`（≤300 行）。每个缺陷给：

- 触发条件与可复现步骤（引用 582 日志行/消息 ID）；
- 调用链与 `文件:行` 锚点；
- 现有兜底/降级行为；
- 最小修法 1–2 个（标文件域、风险、测试点）；
- 不修的理由（如属设计）；
- 未查清项与已排除项。

## 文件域

- 只读全仓；唯一写入 `coord/runs/596-CHAT-DEFECTS-FORENSICS-1/`。

## 验收

- lead 抽查 ≥5 个锚点属实；修法建议能直接转成 1 张实现卡（目标/文件域/自动门/停止条件齐全）。

## 停止条件

- 证据不足 → 如实写「未查清 + 已排除什么」，不猜。

## 领取

- 2026-12-02 20:0x / 基线 `d882b9cc6` / owner=`llmforensic539`（只读线续任；主检出只读，不建 worktree）/ 无分支。
- 由 lead 代登记：执行侧按卡面只读约束未动卡状态。

## 回执

- 报告：[REPORT.md](../../runs/596-CHAT-DEFECTS-FORENSICS-1/REPORT.md)（204 行；唯一写入 `coord/runs/596-CHAT-DEFECTS-FORENSICS-1/`，未改产品文件、未 commit、未启栈）。
- 缺陷 1 锚点：`agentloop/project_blackboard_report.go:51-58`（兜底纯词袋）、`message_loop.go:438-439/501`（fastpath 注册+TryMatch 短路）、`:775-821`（命中即 `r.complete`，无回落）；582 证据 `chat-response.json:7-8/11-199/200-203`。
- 缺陷 2 锚点：`chat/goalrunner_chat.go:2878-2893`（计划持 `res.Continuation`）→ `:3200/:3217`（confirm 浅拷贝后 Resume）→ `agentloop/message_loop.go:288-290`（`PendingToolCall == nil` fail）；唯一换 continuation 的代码面 `chat/server.go:9274-9284`（`:9260` 跳过 terminal）。持久态证据 `cont_e453f2ef…`（10:24:31.624 cancelled）与 `cont_f5f08363…`（旧澄清、无 pending）。
- 同族 `artifact_id is required`：`artifacts/commands.go:97-104` + `agentloop/runner.go:667-671` 连续错误预算熔断；该文案来自 582 的 dirty overlay（`vcs.modified=true`），不能当 HEAD 行为。
- 未查清：10:24:31.624 取消确认 checkpoint 的调用者（日志轮转）；dirty overlay 内容不可见。已排除：chat/agentloop 无清空 `PendingToolCall` 写入、计划创建瞬间 pending 非空、`takePendingPlan` 正常、非用户取消。

## 验收

- **PASS**（lead，2026-12-02）：裁定见 [2026-12-02-596-CHAT-DEFECTS-FORENSICS-1-pass.md](../../rulings/2026-12-02-596-CHAT-DEFECTS-FORENSICS-1-pass.md)。
- 抽查 6 处锚点属实；证据边界（dirty build、`artifact_id` 文案不可归 HEAD）已在裁定中登记。
- 后续实现卡（`CHAT-BLACKBOARD-FASTPATH-1` / `CHAT-CONFIRM-CONTINUATION-1` / `BINARY-PROVENANCE-0`）候排期，本轮不自行派发。
