# LESSON-LLM-WIRE-1：聊天执行路径接 lesson.* + 教学上下文带作答回执

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 19:0x。发现来源：`llmloop535` 装置回执（task-5）的风险项，主管亲核执行链后确认。
- 派发确认：用户 2026-11-27 18:41「继续工作」；本卡为 535/演示的前置，P0。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 1.5–2.5 小时 / 无；零栈。
- 背景（主管亲核）：
  - `invokeLessonTeaching` 只在 `agent/internal/chat/server.go:3063`（`/agent/invoke` 处理器）被调用；聊天回合走 `goalrunner_chat.go:898 newAgentLoopExecutor → pluginGrabberWorkflowExecutor.RunToolCall → base(=executorpkg.New).RunToolCall → harness.Invoke`，链上没有 lesson 分支。
  - 结果：真实 LLM 在聊天里调用 `lesson.enter_quiz` 会被送到 harness，拿不到 `ContinueReceipt`，535 的「学生同意→引擎 teach→main→出题」无法成立；演示同断。
  - 另：`buildLessonTeachingContext`（`lesson_teaching.go:48`）只注入 card/node/assets/teach，不含最近一次作答的结果；学生答完后模型看不到回执，535 的「反馈只引用回执」有编造风险。

## 一、目标（两条，都在 Go 侧，零产品行为回归）

### A. 聊天执行路径截获 `lesson.*`

在 `pluginGrabberWorkflowExecutor.RunToolCall`（`agent/internal/chat/goalrunner_chat.go:911`）**最前面**加一条与 HTTP 路径同源的截获：

```go
if resp, handled := e.server.invokeLessonTeaching(ctx, harness.InvokeRequest{
    Tool: in.ToolCall.Tool, Args: cloneStringAnyMap(in.ToolCall.Args),
    Command: cloneStringAnyMap(in.ToolCall.Command), Context: cloneStringAnyMap(in.Context),
    Source: firstNonEmpty(in.Source, "agentloop"), Confirmed: in.Confirmed,
    GoalID: in.GoalID, RunID: in.RunID, ToolCallID: toolCallID,
}); handled {
    out := executorpkg.Result{ToolCallID: toolCallID, Tool: in.ToolCall.Tool, Status: fmt.Sprint(resp["status"])}
    if r, ok := resp["result"]; ok { out.Result = map[string]any{"result": r} }
    if msg, ok := resp["error"].(string); ok { out.Error = msg }
    e.server.emitToolItemCompleted(in, out, nil)
    return out, nil
}
```

要求：
1. 位置在任何 free-state 守卫与 typed-plugin 确认之前（lesson 工具不写内核，不需要那些门）。
2. **其它工具路径逐字节不变**：handled=false 时原样继续。
3. 失败如实：`status=error` 时 `Result.Status="error"`、`Error` 带引擎消息，不吞。
4. 轨迹项照常发（`emitToolItemCompleted`），UI 可见工具调用。
5. 不接受 args 里伪造 project_path/project_uuid：身份仍由 `harness.CurrentProjectIdentity(ctx)` 取（与 HTTP 路径一致）。

### B. `lesson_context` 带最近作答回执

`buildLessonTeachingContext` 在 `state.State` 里取当前步最近一条 `QuestionRecord`（`records`），additive 注入：

```json
"latest_result": {"attempt": 1, "verdict": "wrong", "pass": false,
                  "reasons": ["..."], "student_choice": "...", "at": "..."}
```

要求：
1. 只给**当前步**的最近一条；无记录时整个键缺席（不写空对象）。
2. 有界：`reasons` 最多 3 条、每条截断 200 字；不注入正确答案、不注入题库原文、不注入 raw package。
3. 不改现有键；schema_version 不升（additive）。
4. 补一条 builder 单测：有记录/无记录/超界截断三态。

## 二、文件域

- `agent/internal/chat/goalrunner_chat.go`（仅 RunToolCall 开头一处截获）。
- `agent/internal/chat/lesson_teaching.go`（context builder + 常量）。
- `agent/internal/chat/*_test.go`（新增测试；不改既有期望）。
- 越域（executor 接口、agentloop、engine、webui）先停卡上报。

## 三、验收（全 exit 0）

`cd agent`：

1. `go build ./...`
2. `go test ./internal/chat -run 'Test.*Lesson' -count=1`
3. `go test ./internal/chat ./internal/executor ./internal/agentloop -count=1`
4. 新测试至少覆盖：
   - 聊天执行器收到 `lesson.enter_quiz` → 走引擎（用 stub lessonRun），**不**调用 harness；返回 `status=ok` 且带 continue 回执；轨迹项发出。
   - 非 lesson 工具 → 原路径（harness 调用计数不变）。
   - 引擎报错 → `Result.Status=error` 且错误原文透传。
   - context builder：有最新记录时注入、无记录时键缺席、reasons 截断。

## 四、停止条件

- 需要改 `agentloop.ToolExecutor` 接口或 executor 包签名；
- 需要动 webui / 内核 / 判分；
- 既有测试必须弱化（不得弱化，停下上报）；
- 22:30 止损。

## 五、回执

worktree/分支/基线、改了什么、四门命令与退出码、未覆盖项（真栈/535 留窗口）。

## 六、执行回执（lessonwire，2026-11-27 19:0x）

- `goalrunner_chat.go`：`RunToolCall` 最前面截获 `lesson.*` → `invokeLessonTeaching`（与 `/agent/invoke` 同源；身份由 `harness.CurrentProjectIdentity` 取；`handled=false` 原路径不变；错误原文透传；轨迹项照发）。
- `lesson_teaching.go`：`latest_result`（attempt/verdict/pass/reasons≤3×200 字/student_choice/at；无作答整键缺席）+ 扩展 `last_attempt_wrong`/`wrong_at`/`wrong_attempt`（倒序扫 `state.Events`，遇 `node_done`/`question_presented` 即视为已消解）。
- 新测试 6 条：路由到引擎且 harness 零调用、非 lesson 原路径、引擎错误透传、context 有/无/截断、wrong 事件三键、wrong 后 node_done 三键不在。
- 命令：`go build ./...` 0；`go test ./internal/chat -run 'Test.*Lesson' -count=1` 0；`go test ./internal/chat ./internal/executor ./internal/agentloop -count=1` 0（执行侧全量，chat 159s）。

## 七、验收（lead，2026-11-27 19:1x）PASS

- 提交：`5734d12f2` → 合入 main `e4060af2f`。
- 主管复跑：`go build ./...` 0；`go test ./internal/chat -run 'Test.*Lesson' -count=1` 0；diff 亲核（截获在任何守卫之前、非 lesson 逐字不变、错误不吞）。
- 未覆盖：真栈/535 行为（工具是否被模型实际调用、回执是否驱动下一步）留窗口；本卡只证接线与上下文形状。
- 下一步：agent 重建（随 open-parent 修复一起）→ 535 真栈窗。
