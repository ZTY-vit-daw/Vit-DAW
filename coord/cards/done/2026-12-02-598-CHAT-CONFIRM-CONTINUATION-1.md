# 598 CHAT-CONFIRM-CONTINUATION-1：确认续跑缺 pending 的可恢复回执 + 恢复重绑不降级

- 发卡：lead（2026-12-02，全面修补轮）
- 依据：[596 取证报告](../runs/596-CHAT-DEFECTS-FORENSICS-1/REPORT.md) §2.5；用户 2026-12-02 20:3x 授权「不需要拍板就可以继续修的任务直接新派」。
- 派发确认：已确认（同上授权）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P1 / 1–1.5 天 / **依赖 566-A 合入**（同改 `agent/internal/chat/server.go`；566-A 先合，避免同文件双改）。
- owner：待定（建议沿用 `scoreedit553` 之外的 chat 线，或新 `chatfix598`）。

## 背景

596 取证：确认轮 checkpoint `cont_e453f2ef…` 在用户点确认前 4 秒被置 cancelled；恢复重绑（`chat/server.go:9274-9284`，`:9260` 跳过 terminal）把确认计划的 `GoalContinuation` 换成了更早的、`PendingToolCall=nil` 的澄清 checkpoint `cont_f5f08363…`。`ResumeAfterConfirmation`（`agentloop/message_loop.go:288-290`）只校验 `PendingToolCall != nil`，于是 fail-closed 报 `confirmation continuation is missing pending tool call`，goal 置 failed，确认卡已消费、无自动重规划。

## 目标（两层，可同卡）

### 1. 防御（低风险，先做）

- 文件：`agent/internal/chat/goalrunner_chat.go`（`resolveAgentLoopConfirm`，`:3195-3218`）。
- 批准且 `plan.Workflow == agentLoopConfirmationWorkflow` 时，在 `cont := *plan.GoalContinuation` 后显式校验 `cont.PendingToolCall == nil`：
  - 返回结构化可恢复回执：`status:"error"` + `error_code:"confirmation_expired"` + 中文「该确认已过期/计划已失效，请重发本轮需求，我会重新给出确认卡」；
  - **不**调用 `CompleteGoal(...failed)`；goal 保持 `waiting_confirmation` 或可重试态；
  - `project_history`/conversation 节点照常落一条可读回执，不吞上下文。

### 2. 根因（中风险）

- 文件：`agent/internal/chat/server.go`（恢复重绑 `:9274-9284`，必要时 `:9258-9272`）。
- 重绑前要求「同 continuation 身份」（`ContinuationID` 或 `CurrentSliceID/CurrentTurnID` 三元同）才替换；确认计划带 `pending` 时禁止换成 `PendingToolCall == nil` 的记录；否则保留计划自带 continuation，交由防御层出过期回执。
- 等待用户确认的 durable checkpoint 被置终局时加结构化日志（如 `[continuation.cancel]`），把「waiting checkpoint 被 cancel」显式化（596 未查清取消调用者，本卡先加留痕）。
- 覆盖 mix/generic plan 的恢复路径回归，不能只测 agentLoop confirmation。

## 文件域

- `agent/internal/chat/goalrunner_chat.go`
- `agent/internal/chat/server.go`
- `agent/internal/chat/continuation_scheduler.go`（仅取消留痕/必要时）
- 对应 `_test.go`；不改 `agentloop` 契约（除非停手上报）。

## 自动门

- 先红后绿：
  - 构造 `PendingPlan{Workflow: agentLoopConfirmationWorkflow, GoalContinuation: &Continuation{...PendingToolCall:nil}}` → POST `/agent/confirm` → 断言 `error_code=="confirmation_expired"`、`goal_status != failed`、无 `execution_recovery` run。
  - 构造 state.json 形态（pending plan + 旧 durable checkpoint）→ `restoreProjectAgentRuntimeStateLocked` → 断言 plan continuation 身份/pending 未被降级；再走确认断言执行原 pending 工具。
- `go build ./...`；`go test ./internal/chat -count=1`；定向 `Test.*Confirm|Test.*Restore|Test.*Plan`；`go vet -unsafeptr=false ./internal/chat`。
- 不弱化既有断言；影响 mix/generic plan 恢复路径且测试覆盖不了 → 停手上报拆卡。

## 端测边界

零栈单测。真实确认卡轮（真 LLM/真实等待）不在本卡；修复后需在 lead 真栈窗复现「确认前 checkpoint 被取消」形态，验证过期回执不置 failed，且正常确认仍执行 `midi.create_clip`。不得用 mock 冒充真栈结论。

## 停止条件

- 必须改 agentloop 契约；或恢复重绑改动无法由现有测试覆盖 mix/generic 路径；或需要改产品语义（确认 TTL 设计）才能自洽 → 停手上报。

## 领取 / 回执 / 验收

- 领取：2026-12-02 20:26 / origin/main `b6a91dd46`（566-A 已合入）/ owner `chatfix598`（DeepSeek Harness 子代理，PC，团队任务板 task-8 rev2）/ 分支 `pc-repair-chat598` / worktree `D:\Vit_DAW_wt_chatfix598` / 领取记录：team_task claim（本分支提交未 push main，随本卡交 lead 验收）。
- 回执：
  - commit：见本卡 done 提交（分支 `pc-repair-chat598`，未合 main、未 push main、未 rebase）。
  - 文件域：`agent/internal/chat/goalrunner_chat.go`、`server.go`、`continuation_scheduler.go` + 新增 `confirm_continuation_598_test.go`；未改 agentloop 契约；未触碰 566-A 两处文档注入。
  - 先红后绿：新增 4 测试；修复前 3 FAIL（过期回执缺失/goal=failed；restore 把 plan continuation 降级到 `cont_598_old`；无 `[continuation.cancel]`）+ 1 PASS（mix/generic 回归钉）；修复后 4 PASS。
  - 门 exit code：`go build ./...`=0；`go test ./internal/chat -count=1`=0；定向 `Test.*Confirm|Test.*Restore|Test.*Plan`=0；`go vet -unsafeptr=false ./internal/chat`=0。
  - 证据：`coord/runs/598-CHAT-CONFIRM-CONTINUATION-1/`（README/red-tests/green-tests/gates/全包测试日志）。
  - 端测边界：零栈单测；确认成功面为 nil-kernel harness 的「原 pending 工具 dispatch」断言（非内核真写入、非真栈结论）；真实确认卡轮（真 LLM/真实等待、取消前形态、正常确认执行 `midi.create_clip`）留 lead 真栈窗；596 取消调用者未定位，本卡只做留痕。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-598-CHAT-CONFIRM-CONTINUATION-1-pass.md](../../rulings/2026-12-02-598-CHAT-CONFIRM-CONTINUATION-1-pass.md)。
- lead 独立门禁：`go build ./...` 0；`go test ./internal/chat -count=1` 0（149.160s）；`go vet -unsafeptr=false ./internal/chat` 0。
- 合入：实现 `b99a55ea5` + 证据转码 `d46d2f250`（main）。
- 边界：零栈单测；真实确认卡轮留 lead 真栈窗。主 commit subject 带 UTF-8 BOM（未 amend，§12 合规），属消息卫生、不影响门禁。`continuationCancelLogSeen` 去重 map 不持久化（会话级可接受）。596 取消调用者仍未定位，本卡只留痕。
