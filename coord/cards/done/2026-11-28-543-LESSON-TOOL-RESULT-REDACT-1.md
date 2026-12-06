# 543 LESSON-TOOL-RESULT-REDACT-1：lesson 工具回执交给模型前去掉答案

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：[535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 复验轮 3 取证发现的红线缺陷（「LLM 不接触答案」）；主管裁定即修。续用 540–542 执行线。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0（红线）/ 零栈 1 轮（小）/ 依赖 main `313f71bde`。

## 证据

`coord/runs/535-REALSTACK-4/run_20261128_205845/llm_leg/run_1/.vit_history/.sessions/*/*/workspace/state/agent_runtime_state.json` 的续跑轨迹里，`lesson.enter_quiz` 的 tool_result = `{'ok': True, 'payload': {'answer': 'B', 'click_ordinals': None, 'highlight_ordinals': [1, 2, 3, 4], 'hint': '再听一遍开头…', …}}`——正确答案 `answer` 原样进入了模型可见的工具结果。

路径：`invokeLessonTeaching`（`agent/internal/chat/lesson_teaching.go`）把引擎 `ContinueReceipt` 整份作为工具结果返回；引擎在 teach→main 时把主用题载荷附在回执里（`lessonrun/engine.go` 的 Continue 尾部「呈现侧无需二次请求」）。

## 修复

**A.** 交给模型的 lesson 工具结果（`enter_quiz` / `continue` / `status` / `summary` / `close` 全部）经一层递归脱敏：删除 `answer` 及一切等价的答案字段（`correct` / `expected` / `answers` / 判分值等——以引擎载荷与题库字段的实际名为准，清单写进回执）；保留题目、选项、`hint`（引擎给学生的提示语，非答案）与学生已发生的作答回执。

**B.** webui 的 HTTP 端点回执不变（只改「模型工具结果」这一条出口）；若 HTTP 端点本身也把答案发到了前端，只在回执里登记，不在本卡改。

**C.** 不改引擎。

## 披露测试（先红后绿，红的输出留工件）

1. 模型可见的 `lesson.enter_quiz` 工具结果不含 `answer` 及等价字段；题目与选项仍在。
2. `continue` / `status` / `summary` / `close` 的结果同样不含答案字段（全量 JSON 负断言）。
3. `lesson_context.latest_result` 与 HTTP 端点回执的既有测试不变、全绿。

## 文件域

`agent/internal/chat/lesson_teaching.go` + 测试。越域先停卡上报。

## 自动门

`go build ./...`；`go vet ./internal/chat`；`go test ./internal/chat -count=1`。

- 领取（2026-11-28 21:0x，lead 代登记）：owner=`lessonwire540`（续用；免费车道）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`（先合入 main 再续）；基线 main `313f71bde`。
- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree/分支同 540–542；开工 `git merge main`（fast-forward 到 `68d067500`）。本卡单提交（见最新 commit），未 push、未合并。改动 2 文件：`agent/internal/chat/lesson_teaching.go`（全部改动在卡面文件域内，含截获出口的 Source 门控）+ 新增 `agent/internal/chat/lesson_tool_result_redact_test.go`；另工件 PROGRESS.md。
  - 修复 A：`lessonToolResultAnswerKeys` 黑名单 + `redactLessonToolResultForModel`（JSON 往返深拷贝 + 递归删键，不改引擎回执原对象）；应用点=`invokeLessonTeaching` 尾部按 `req.Source != "http"` 门控——模型出口（message_loop / message_loop_repair / agentloop）脱敏，同时覆盖模型 tool_result 与轨迹 recent_tool_result 两个可见面（535-REALSTACK-4 证据面即后者）；无答案面时 stripped=false 原样返回，类型化回执指针保持，既有 WIRE-1 类型断言零变化。
  - 脱敏字段清单：`answer`（复算答案选择题）、`click_ordinals`（复算点选集合=点选题答案，Grade 全等比对）、`highlight_ordinals`（Q5 老师高亮集合=答案位置等价面，SubmitAnswer 以 ClickOrdinals 作高亮回传）——以上为引擎/题库实际字段名；`correct` / `correct_answer` / `expected` / `expected_answer` / `answers` / `answer_key` / `solution` 为防御性同义名（当前载荷不含）。保留：prompt、options、hint（给学生的提示语，非答案）、materials、records[].result / summary rows（已发生的作答回执）。
  - 披露测试红→绿（`coord/runs/543-LESSON-TOOL-RESULT-REDACT-1/red_redact.log` EXIT=1）：
    1. `TestModelFaceEnterQuizStripsAnswerFaces`：红=模型面带 `answer:"B"`+`click_ordinals`（真栈证据同形态；真实题库夹具 ../lessonrun/testdata/unit2-engine-bank.yaml 只读加载）→绿=answer 面全删，prompt/options/hint/phase_advanced 仍在。
    2. `TestModelFaceOtherLessonToolsStripAnswerFaces`：红=continue 带答案面 →绿=continue/status/summary/close 合并 JSON 全量负断言零答案键，close(lesson_saved)/summary(lesson_id) 形态完好（close 用 active closing 步夹具 + fake saver 过 E9 保存门）。
    3. `TestInvokeLessonHTTPFaceKeepsReceiptUnchanged`：两侧绿=HTTP 面回执原样（`"answer"` 仍在）；lesson_context.latest_result（542 测试）与全部既有测试未改全绿。
  - **HTTP 端点登记（卡面 B）**：`/agent/invoke` 面的 lesson.* 回执**确实仍把 answer/click_ordinals/highlight_ordinals 发给调用方**（本卡按 B 未改，测试 3 钉住原样）；若 webui/前端经 /agent/invoke 调 lesson.* 则前端同样收到答案面，建议另开卡收口。`/agent/lesson/*` 端点不在本卡文件域，未逐一核对。
  - 自动门（worktree 内 `agent/` 下，全 EXIT=0）：`go build ./...`；`go vet ./internal/chat`；`go test ./internal/chat -count=1`（134.7s，`gate_full_test.log`，含 540/541/542 既有披露测试全绿）。
  - 真栈未跑（零栈小卡）；复验归 lead。
  - 工件目录：`coord/runs/543-LESSON-TOOL-RESULT-REDACT-1/`（PROGRESS.md、red_redact.log、gate_full_test.log）。

## 验收（lead，2026-11-28 晚窗）

- - **零栈腿 PASS，合入 main `4be67c31f`**（红线修复）；主管复跑全绿（`7f2df3ac4`），diff 抽审属实。[裁定](../../rulings/2026-11-28-543-LESSON-TOOL-RESULT-REDACT-1-pass.md)。
- 登记（未改，另卡）：`/agent/invoke` 面的 lesson.* 回执仍把答案字段发给调用方。真栈证据：535 复验轮 4 工具结果不再带答案面。
