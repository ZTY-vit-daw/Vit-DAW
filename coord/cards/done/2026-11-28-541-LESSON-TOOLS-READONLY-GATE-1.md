# 541 LESSON-TOOLS-READONLY-GATE-1：乐局会话工具穿过只读闸

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：535 复验（540 合入后，`coord/runs/535-REALSTACK-2/run_20261128_201656`）的新断点取证；AGENTS §8「补锚点后才能再跑」。主管裁定开卡，续用 540 的执行线。
- 验收负责人：lead；真栈复验 3 轮。
- 优先级 / 预估 / 依赖：P0（展前必做）/ 零栈 1 轮 + 真栈 3 轮 / 依赖 main `1a2516c5a`（540）。

## 证据（535 复验 run_20261128_201656）

- **540 生效**：22 次模型请求的 system 均含 `lesson.enter_quiz`（Allowed tools 与目录行）、纪律段与 `lesson_context`（`coord/runs/535-REALSTACK-2/agent_prompt_render.jsonl`）。
- **run 2 同意轮**：模型调用了 `lesson.enter_quiz` → 被 `<tool_gate>{"blocked_tool":…,"reason":"read-only acoustic observation allows only CCB/mix observation and read/list/project-state tools…"}` 拦截；随后 `track.add_audio`、`midi.create_clip`、`lesson.status` 也被拦，预算耗尽后回占位句「我还在继续处理这个任务，完成后再向你汇报。」。
- **run 1 同意轮**：`lesson.status` 被同一闸拦截，模型回「测验入口暂时调不出来，工具被拦住了，回执还没到…」。
- **闸的位置**：`agent/internal/agentloop/read_only_observation_guard.go`（`messageLoopReadOnlyAllowedTool` / `messageLoopReadOnlyGuardIssue`；调用点 `message_loop.go` 5011、5594、6212 等）。只读态来源（`message_loop.go:4344`）：`messageLoopSemanticEntryReadOnly(state)`（续轮需重做 semantic entry，该阶段只读）或只读观察请求启发式。乐局会话工具不在放行名单。

## 修复（只做加法；按会话状态）

**A. 单一事实源**：chat 侧注入 `lesson_context` 时写入 `session_tools`——与 Allowed tools 用的同一份相位最小集（`agentLoopLessonSessionTools` 的结果）。

**B. 只读闸放行**：请求上下文带 `lesson_context.session_tools` 时，名单内的工具调用放行（不论只读态来自 semantic entry 还是观察启发式）；名单外的工具照旧被拦。无 `lesson_context` 时行为逐字节不变。

**C. 不在本卡**：乐局轮回复里附带的「本次是只读观察…」脚注等话术清理（另开卡）；续轮预算继承语义（另议）。

## 披露测试（先红后绿，红的输出留工件）

1. `lesson_context` 在场、phase=teach：`lesson.enter_quiz` / `lesson.status` 穿过只读闸（两种只读来源各一条）；`track.add_audio`、`midi.create_clip` 仍被拦。
2. phase=main：`lesson.continue`、`lesson.summary` 放行。
3. 无 `lesson_context`：既有只读闸测试全绿，判定与基线逐项一致。
4. 真实装配取证：经 `runAgentLoopChat` 的 resume 续轮（535 形态，假 LLM 在该轮返回 `lesson.enter_quiz` 调用）不产生 `tool_call_blocked`，调用到达 lesson 截获面。

## 文件域

- `agent/internal/chat/lesson_teaching.go`（注入 `session_tools`）、`agent/internal/agentloop/read_only_observation_guard.go` 及其在 `message_loop.go` 的调用点、对应测试。
- 越域（引擎、判分、catalog、前端）先停卡上报。

## 自动门

`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop ./internal/contextruntime -count=1`。

## 真栈复验（lead）

重建独立 agent → 535 重跑 3 轮（累计已用 4 run，上限 9）→ 抓请求体与运行态存证。

- 领取（2026-11-28 20:3x，lead 代登记）：owner=`lessonwire540`（续用 540 执行线；免费车道 freeflash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`（先合入 main 再续）；基线 main `8c724291d`。
- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree/分支同 540；开工 `git merge main`（fast-forward 到 `4906f59ce`，540 工件经 main 并入，本地未跟踪副本核对一致后移除）。本卡单提交（见最新 commit），含源码+测试+本回执；未 push、未合并。
  - 改动 5 文件（2 源 +2 测试 +1 工件）：`agent/internal/chat/lesson_teaching.go`（修复 A）、`agent/internal/agentloop/read_only_observation_guard.go` 与 `agent/internal/agentloop/message_loop.go`:5593 调用点（修复 B）、新增 `agent/internal/agentloop/lesson_session_tools_gate_test.go` 与 `agent/internal/chat/lesson_tools_gate_e2e_test.go`。
  - 修复 A（单一事实源）：相位最小集派生收敛为 `lessonSessionToolsForPayload`（lesson_teaching.go）；`injectLessonTeachingContext` 把结果写入 `lesson_context.session_tools`；`agentLoopToolContext` 的 Allowed tools 追加用同一派生——闸名单与披露面同源，不可能漂移。contextruntime 投影只保留契约字段，session_tools 不进模型面（schema 零变化）。
  - 修复 B（只读闸放行）：`read_only_observation_guard.go` 新增 `messageLoopLessonSessionAllowedTool`（读 session_tools，接受 []string 与 JSON 往返后的 []any 形；lesson_ 前缀别名归一与 chat 侧 normalizeLessonToolName 同型）；`messageLoopToolGuardIssue` 的只读分支（message_loop.go:5593）先查名单放行、再回落既有 `messageLoopReadOnlyGuardIssue`。名单外照旧被拦；无 lesson_context/无 session_tools ⇒ 判定逐字节不变。`messageLoopReadOnlyGuardIssue` 本体未改（既有直调测试零变化）。
  - 披露测试红→绿（红输出在本工件目录）：
    1. `TestLessonSessionToolsPassReadOnlyGateOnTeachPhase`：红=`red_gate_unit.log` EXIT=1（teach 相位两只读源 lesson.enter_quiz/lesson.status 仍被拦，拦截原文与 535 run2 `<tool_gate>` 一致）→绿=两源全放行且 track.add_audio/midi.create_clip 仍拦。
    2. `TestLessonSessionToolsPassReadOnlyGateOnMainPhase`：红=同日志（lesson.continue 被拦）→绿=continue/summary 放行、名单外 enter_quiz 仍拦。
    3. `TestLessonGateVerdictsUnchangedWithoutLessonContext`：绿（两侧）=无 lesson_context 与有 lesson_context 无 session_tools 两形态、两只读源下，6 个探针工具判定与 `messageLoopReadOnlyGuardIssue` 基线逐项相等；既有只读闸测试（read_only_observation_guard_test.go 等）未改全绿。
    4. `TestConsentTurnLessonEnterQuizPassesReadOnlyGateOnResumeBranch`（复用 540 D.3 装置：runAgentLoopChat resume 续轮+假 LLM 该轮发 lesson.enter_quiz，只读态=持久化 continuation 上下文携带 verified discussion decision，即 535 同机制）：红=`red_gate_e2e.log` EXIT=1（call 未执行、占位句「我还在继续处理这个任务，完成后再向你汇报。」与 535 run2 回复原话一致）→绿=不产生 tool_call_blocked、调用到达 WIRE-1 截获面（引擎 teach→main 推进、ExecutedKernelReply 非空）。
  - 自动门（worktree 内 `agent/` 下，全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop ./internal/contextruntime -count=1`（chat 117.1s / agentloop 4.7s / contextruntime 0.7s，`gate_full_test.log`）。
  - 未做边界：只读尾注话术清理（卡面 C，另卡）；续轮预算继承语义未动；引擎/判分/catalog/前端未碰；free-state ccb 面与零 capability 全量面零变化。真栈未跑，复验归 lead（重建 agent → 535 重跑，累计 4/9 run）。
  - 工件目录：`coord/runs/541-LESSON-TOOLS-READONLY-GATE-1/`（PROGRESS.md、red_gate_unit.log、red_gate_e2e.log、gate_full_test.log）。

## 验收（lead，2026-11-28 晚窗）

- - **零栈腿 PASS，合入 main `f15254c18`**；主管复跑全绿（返工后 `cd21cdcf0`），diff 抽审属实。[裁定](../../rulings/2026-11-28-541-LESSON-TOOLS-READONLY-GATE-1-pass.md)。
- 真栈证据：535 复验轮 2 同意轮 2/2 通过（agent 调用 `lesson.enter_quiz`，引擎 teach→main）。
