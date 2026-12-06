# 598 CHAT-CONFIRM-CONTINUATION-1 验收裁定

- 日期：2026-12-02
- 卡：[598](../cards/done/2026-12-02-598-CHAT-CONFIRM-CONTINUATION-1.md)
- 执行：`chatfix598`；分支 `pc-repair-chat598`；基线 `b6a91dd46`（566-A 已合入）
- 合入：main `b99a55ea5`（实现）+ `d46d2f250`（证据转码）
- 验收：**PASS**

## 一、改动复核

- **防御**（`goalrunner_chat.go`）：批准且 `plan.Workflow == agentLoopConfirmationWorkflow`、`plan.GoalContinuation.PendingToolCall == nil` 时，返回 `status:error` + `error_code:confirmation_expired` + 中文可恢复回执；**不** `CompleteGoal(failed)`，非终局 goal 保持 `waiting_confirmation`，回执以 `execution_receipt` 落 conversation/project_history；`decision_executed=false` / `mutation_performed=false`。未触碰 566-A 的两处文档注入。
- **根因**（`server.go` restore 重绑）：只有同 continuation 身份（`ContinuationID` 同，或旧记录 Goal/Slice/Turn 三元同）才替换；确认计划带 pending 时禁止换成 `PendingToolCall==nil` 的记录；否则保留计划自带 continuation，交防御层。mix/generic plan（无 `GoalContinuation`）路径不变。
- **留痕**（`continuation_scheduler.go` + 终局写者）：`[continuation.cancel]` 覆盖 restore 折叠、`clear_goal_continuation`、`record_goal_result_terminal` 三处；按 continuation 身份去重（防 250ms restore 回放刷屏）；另有 `[plan.rebind]` 保留计划 continuation 的留痕。
- **测试**：新增 `confirm_continuation_598_test.go` 4 测——过期回执/goal 不 failed、restore 不降级、mix/generic 保留、cancel 留痕；修复前 3 FAIL/1 PASS，修复后 4 PASS。

## 二、独立门禁（lead）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/chat -count=1` | **0**（`ok vit-daw-agent/internal/chat 149.160s`） |
| `go vet -unsafeptr=false ./internal/chat` | **0** |

- 执行侧定向 `Test.*Confirm|Test.*Restore|Test.*Plan` 全 0；红/绿日志与全包日志在 `coord/runs/598-CHAT-CONFIRM-CONTINUATION-1/`。

## 三、边界与残余

- 零栈单测；确认成功面是 nil-kernel harness 下「原 pending 工具被 dispatch」断言，**非内核真写入、非真栈结论**。真实确认卡轮（真 LLM/真实等待、确认前 checkpoint 被取消形态、正常确认执行 `midi.create_clip`）留 lead 真栈窗。
- **REPAIR-STACK-1（2026-12-02）未覆盖**：该栈窗只做 595/566 practice1 取证，未跑真实确认卡轮；该项留下一栈窗/用户手测。
- 596 的「10:24:31 取消调用者」仍未定位；本卡只做留痕，下次复现可按 `[continuation.cancel] source=…` 归因。
- 主实现 commit subject 带 UTF-8 BOM（执行侧 PowerShell 写文件所致，未 amend，遵守 AGENTS §12）；属提交消息卫生问题，不影响 diff/门禁，不追改历史。
- `continuationCancelLogSeen` 去重 map 不持久化、随 continuation 数增长；会话级规模可接受，若长期运行需要清理另开小卡。
- 本卡关闭；不改 597/599/566 的口径。
