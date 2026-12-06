# 596 CHAT-DEFECTS-FORENSICS-1 验收裁定

- 日期：2026-12-02
- 卡：[596](../cards/done/2026-12-02-596-CHAT-DEFECTS-FORENSICS-1.md)（只读取证）
- 执行：`llmforensic539`；报告：[REPORT.md](../runs/596-CHAT-DEFECTS-FORENSICS-1/REPORT.md)（204 行）
- 验收：**PASS**

## 一、抽查锚点（lead 亲核）

| # | 锚点 | 核对结果 |
|---|---|---|
| 1 | `agent/internal/agentloop/project_blackboard_report.go:51-58` 兜底 `hasScope && hasStatus` | 属实：纯词袋，无长度/指令形态闸，无回落 |
| 2 | `agent/internal/agentloop/message_loop.go:775-821` 快路径命中即 `r.complete` | 属实：两条分支都在 `:781`/`:820` 终局，无置信度回落 |
| 3 | `agent/internal/agentloop/message_loop.go:288-290` `PendingToolCall == nil` fail-closed | 属实：错误串与 582 回执逐字一致 |
| 4 | `agent/internal/chat/goalrunner_chat.go:2878-2893` 创建 PendingPlan 时 `GoalContinuation = res.Continuation` | 属实：创建瞬间来自确认轮 continuation |
| 5 | `agent/internal/chat/server.go:9258-9284` 恢复重绑 `plan.GoalContinuation = latestByGoal`，`:9260` 跳过 terminal | 属实：确认计划可被换成更早的非终局 checkpoint |
| 6 | 证据基线六文件 `git diff --stat 7b18e2b 7c5061d85` | 空（exit 0）：缺陷 1/2 锚点在二进制 revision、冻结 revision、HEAD 间一致 |

## 二、证据边界（重要）

- 582 甲臂二进制 `go version -m` = `vcs.revision=7b18e2bcb…`、**`vcs.modified=true`**（脏构建）。缺陷 1/2 的回执文本与 HEAD 生产代码逐字吻合，根因结论按 HEAD 成立。
- `artifact_id is required` 这条回执的字面量在 7b18e2b/7c5061d85/HEAD 的可达生产代码里**都不存在**（HEAD 同路径已改写为「本轮最终模型回复生成未完成」），来自未入库的 dirty overlay → **不能当 HEAD 行为**；`ARTIFACT-ARGS-REPAIR` 只登记，不据此开实现卡，先验证 HEAD 行为。
- 未查清：10:24:31.624 把确认 checkpoint 置 cancelled 的调用者（日志已轮转）。报告已给候选面与「先加 `[continuation.cancel]` 结构化日志」的取证建议，接受。

## 三、处置

1. 596 收口为 PASS；报告与裁定入库，产品代码零改动。
2. 建议的后续卡（**本轮不自行派发，候用户/主管排期**）：
   - `CHAT-BLACKBOARD-FASTPATH-1`（P1，低风险）：兜底分支加长度闸 + 任务动作词否决 + 显式报告短语白名单；文件域 `agentloop/project_blackboard_report.go` + `message_loop_test.go`。
   - `CHAT-CONFIRM-CONTINUATION-1`（P1，中风险）：confirm 面 pending 校验 + `confirmation_expired` 可恢复回执；恢复重绑不降级确认计划；waiting checkpoint 取消留痕；文件域 `chat/goalrunner_chat.go`、`chat/server.go`、`chat/continuation_scheduler.go`。
   - `BINARY-PROVENANCE-0`（卫生，零代码）：真栈取证只用干净构建并记录 `vcs.modified`。
   - `ARTIFACT-ARGS-REPAIR` / `CONVERSATION-TOOLTRACE`：待裁定/设计登记。
3. 本轮全面修补的四条执行线不受影响；本裁定只关闭 596，不改变 563/595/574/566 的验收口径。
