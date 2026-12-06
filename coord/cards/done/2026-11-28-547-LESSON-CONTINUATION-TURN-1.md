# 547 LESSON-CONTINUATION-TURN-1：乐局会话的续轮按当前学生消息判定（A1）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：主管依「A 先行」裁定开卡（[544 裁定](../../rulings/2026-11-28-544-LESSON-CHAT-LOOP-FORENSICS-1-pass.md)），用户知会；真栈复验依赖 [550](2026-11-28-550-LESSON-LLM-LOOP-REVERIFY-1.md) 的预算。
- 验收负责人：lead。
- 优先级 / 依赖：P1 / 依赖 main `7f5b13dda`；建议与 546 同窗实施后一并复验。

## 背景

[544](../done/2026-11-28-544-LESSON-CHAT-LOOP-FORENSICS-1.md) Q2 与 535 复验轮 4 run 1：续轮把原文与新句合并（`agent/internal/chat/goalrunner_chat.go:514-515`、`4514-4521`：`original + "\n\nUser clarification: " + current`），语义入口与 capability 面都按合并文本判定。学生答错后说「你能提示我一下吗」，被判成对先前请求的澄清，回「我没太明白你的意思——是想继续刚才的确认，还是提个新要求？…要动哪条轨道、往哪个方向调」。

## 修复（条件 = `lesson_context` 在场；非乐局轮逐字节不变）

乐局会话的续轮 `cont.UserText` 取当前学生消息（Summary 不动），使语义入口、capability 面与终答闸门都读当前句；核对 540 / 541 的工具面恒在集不受影响。

## 测试（先红后绿，红的输出留工件）

1. 乐局续轮 `UserText` = 当前句；非乐局续轮合并文本逐字节不变。
2. 用真轨原文当输入：答错后「我刚才试了一下，好像答错了，你能提示我一下吗？」不再落入工程操作澄清分支。
3. 同意句续轮仍能调用 `lesson.enter_quiz`（535 形态回归）。

## 文件域

`agent/internal/chat/goalrunner_chat.go` + 测试。越域先停卡上报。

## 自动门

`go build ./...`；`go vet ./internal/chat`；`go test ./internal/chat ./internal/agentloop -count=1`。

- 领取（2026-11-28 22:0x，lead 代登记）：owner=`lessonwire540`（续用 540–545 执行线；免费车道）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`（先合入 main 再续）；与 546 A 节同窗实施。

- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree/分支同 540–545；开工 `git merge main`（fast-forward 到 `56f8fde8e`）。提交：见分支最新 commit（547）。改动 2 文件：`agent/internal/chat/goalrunner_chat.go`（resume 分支条件替换）+ 新增 `agent/internal/chat/lesson_continuation_turn_test.go`；辅助 `lessonSessionContextActive` 落在 `agent/internal/chat/lesson_teaching.go`（540–547 同谓词形态，属既有 lesson 文件域）。
  - 修复 A1：resume 分支 `lessonSessionContextActive(chatContext) && 当前句非空 ⇒ cont.UserText = userText（当前句；Summary 不动）`，否则 `agentLoopContinuationUserText` 既有合并逐字节不变。bare「继续」分支未动（非本卡缺陷面）。
  - 披露测试红→绿（`coord/runs/547-LESSON-CONTINUATION-TURN-1/red_a1.log` EXIT=1）：
    1. `TestContinuationUserTextMergeShapeUnchanged`（非乐局合并形状钉）：两侧绿。
    2. `TestLessonContinuationTurnJudgesCurrentStudentMessage`（真轨原文：旋律句 + 「我刚才试了一下，好像答错了，你能提示我一下吗？」，续跑片携带 discussion decision）：红=模型面 user_text=合并文本（「…\n\nUser clarification: 我刚才试了一下…」544 Q2 形态逐字）→ 绿=user_text=当前句、全快照无 "User clarification:" 字节（语义入口/capability 面与终答闸读当前句；配合 545 A2/A4 不再落入工程操作澄清分支的输入面）。
    2b. `TestNonLessonContinuationTurnKeepsMergedUserText`：两侧绿=非乐局续轮模型面 user_text=合并文本逐字节。
    3. `TestLessonConsentResumeTurnStillCallsEnterQuiz`（535 同意形态回归）：两侧绿=enter_quiz 穿只读闸到引擎（teach→main、ExecutedKernelReply 非空）。
  - 工具面恒在集核对（540/541）：resume 分支 agentLoopToolContext 按 cont.UserText 计算——A1 后乐局续轮按当前句；同意句/提示句零 capability 词→全量面（lesson 族恒在，539 反事实面）；541 session_tools 只读闸按上下文（session_tools 在 cont.Context，不受 UserText 影响）。540 D.3/D.1、541 e2e、542/543/545 全部既有披露测试在门内全绿。
  - 自动门（`agent/` 下全 EXIT=0）：`go build ./...`；`go vet ./internal/chat`；`go test ./internal/chat ./internal/agentloop -count=1`（chat 141.7s / agentloop 4.8s，`gate_full_test.log`）。
  - 未做边界：bare「继续」分支未动；引擎/判分/catalog/前端/ruleset 未碰；真栈未跑，复验走 550。
  - 工件目录：`coord/runs/547-LESSON-CONTINUATION-TURN-1/`（PROGRESS.md、red_a1.log、gate_full_test.log）。

## 验收（lead，2026-11-28 晚窗）

- **零栈腿 PASS，合入 main `45d90f9a9`**（与 546 A 节同批）。主管复跑全绿（`04b5c7fb8`：go build / vet / chat·agentloop）；抽审：仅一处条件分支加判定辅助函数，工具面恒在集不受影响；分支历史无大对象。[裁定](../../rulings/2026-11-28-547-LESSON-CONTINUATION-TURN-1-pass.md)。
- **未做**：真栈复验待 550（候用户确认预算）。卡回 todo 候复验后收口。
