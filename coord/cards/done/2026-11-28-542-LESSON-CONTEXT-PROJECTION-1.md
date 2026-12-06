# 542 LESSON-CONTEXT-PROJECTION-1：模型可见的 lesson_context 带上讲稿与作答回执

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：[535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 复验轮 2 的新断点取证；AGENTS §8「补锚点后才能再跑」。主管裁定开卡，续用 540 / 541 执行线。
- 验收负责人：lead；真栈复验 3 轮。
- 优先级 / 预估 / 依赖：P0（展前必做）/ 零栈 1 轮 + 真栈 3 轮 / 依赖 main `f15254c18`（541）。

## 证据

- **535 复验轮 2**（`coord/runs/535-REALSTACK-3/run_20261128_203946`）：同意轮 2/2 通过（agent 调用 `lesson.enter_quiz`，引擎 teach→main）；答错后的反馈轮失败——agent 回「请告诉我要对比的试听选项分别是什么…我需要这些信息才能交给程序核对」，无回执标记。
- **请求体存证**（`coord/runs/535-REALSTACK-3/agent_prompt_render.jsonl`）：模型面向的 `lesson_context` = `{assets, card, node:{id}, schema_version, truncated}`——无 `teach`、无 `latest_result`、无 `node.phase`。
- **代码**：builder `agent/internal/chat/lesson_teaching.go:58 buildLessonTeachingContext` 写入 `card / node{id,kind,phase} / latest_result / assets / teach{points,text,listening_focus,common_mistakes,check_question}`；投影 `agent/internal/contextruntime/context.go:1967 projectLessonContext` 只保留 `card{id,title} / node{id,title,goal} / assets / selected_clip / allowed / truncated`。纪律段（ruleset `shared.discipline.lesson_loop`）要求按注入讲稿讲解、按回执提示引导——模型此前从未见到这两块。

## 修复（只做加法）

**A. 投影增补**：`projectLessonContext` 增加有界投影——`node.kind`、`node.phase`；`teach{points,text,listening_focus,common_mistakes,check_question}`（沿用 builder 的上限，投影处再截一次并记 `truncated`）；`latest_result`（沿用 `lessonLatestResultForStep` 的有界形态：不注入正确答案、不注入题库原文）。`session_tools` 不进模型可见面（它是只读闸的判定源，留在完整上下文）。

**B. schema**：仍是 `vit.edu_jam.lesson_context.v1` 的 additive 可选键（旧消费者忽略未知键）；若仓库有该 schema 的登记处（如 `docs/OBSERVATION_PROJECTION_MANIFEST.md`）记一笔，找不到就只写代码注释。

**C. 非乐局轮逐字节不变**：无 `lesson_context` 时不产生任何新字节。

## 披露测试（先红后绿，红的输出留工件）

1. 真实装配：乐局工程处于 main 相位且有答错记录 → 模型面向快照的 `lesson_context.latest_result` 含 outcome 与 hint，`teach.text` 在场，`node.phase=main`。
2. 有界：超长 `teach.text` / `points` / `latest_result` 理由在投影处被截断并标 `truncated=true`；不出现正确答案字段与题库原文。
3. 无 `lesson_context`：快照逐字节与基线一致；既有 contextruntime 测试全绿。
4. 旧记录：缺新键的 `lesson_context` 往返不引入新键。

## 文件域

- `agent/internal/contextruntime/context.go`（投影）+ 测试；`agent/internal/chat/lesson_teaching.go`（如需调整有界形态）；`agent/internal/agentloop` 侧的快照断言测试。
- 越域（引擎、判分、catalog、前端、ruleset 文本）先停卡上报——纪律段文本本轮不改。

## 自动门

`go build ./...`；`go vet ./internal/chat ./internal/agentloop ./internal/contextruntime`；`go test ./internal/chat ./internal/agentloop ./internal/contextruntime -count=1`。

## 真栈复验（lead）

重建独立 agent → 535 重跑 3 轮（累计已用 6 run，上限 9）。

- 领取（2026-11-28 20:5x，lead 代登记）：owner=`lessonwire540`（续用 540 / 541 执行线；免费车道 freeflash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`（先合入 main 再续）；基线 main `1428b99b4`。
- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree/分支同 540/541；开工 `git merge main`（fast-forward 到 `ca4fd4b01`）。本卡单提交（见最新 commit），未 push、未合并。改动 4 文件（`agent/internal/contextruntime/context.go`、`agent/internal/chat/lesson_teaching.go` + 2 新测试文件），另工件 PROGRESS.md。
  - 披露测试红→绿（红输出在 `coord/runs/542-LESSON-CONTEXT-PROJECTION-1/`）：
    1. `TestModelFacingLessonContextCarriesTeachAndLatestResultOnMainPhase`（chat 真实装配：lessonWire2 夹具改 main 相位 + 真实 vit.lesson_document.v0 讲稿文档 + attempt_wrong/hint_shown 事件面 → injectLessonTeachingContext → contextruntime.Build）：红=`red_projection_e2e.log` EXIT=1（model-facing node 只有 id，正是 535-REALSTACK-3 形态）→绿=teach.text/points 在场、node.phase=main、node.kind=knowledge、latest_result{outcome:attempt_wrong, hint:true, last_attempt_wrong:true}，且 session_tools 不在模型面。
    2. `TestLessonContextProjectionBoundsTeachAndLatestResult`（投影级有界）：红=`red_projection_unit.log` EXIT=1 →绿=2000 字 text 截到 1200、12 点截到 8、5×300 reasons 截到 3×200、mistakes 截到 8，全记 truncated=true；answer/question_text/main_question_id/题库原文/session_tools 零泄漏（含全快照 JSON 负断言）。
    3. `TestSnapshotWithoutLessonContextHasNoLessonBytes`：两侧绿=无键时 snap.LessonContext==nil 且全快照 JSON 无 "lesson_context" 字节。
    4. `TestLessonContextOldPayloadRoundTripGainsNoNewKeys`：两侧绿=旧 7 键载荷往返键集不变（node 无 kind/phase 增键、无 teach/latest_result/session_tools）。既有 TestBuildProjectsBoundedLessonContext 等未改全绿。
  - 投影后模型可见 lesson_context 键清单：schema_version；card{id,title}；node{id,title,goal,kind,phase}；assets[{id,kind}]；selected_clip{clip_id,track_id}；allowed[]；teach{points,text,listening_focus,common_mistakes,check_question}；latest_result{outcome,verdict,pass,reasons,student_choice,attempt,at,last_attempt_wrong,wrong_at,wrong_attempt,hint}；truncated。全部 additive 可选、缺席即整键缺席；session_tools 留在完整上下文（只读闸判定源），不进模型面。
  - schema 登记：docs/ 与 OBSERVATION_PROJECTION_MANIFEST.md 无 vit.edu_jam.lesson_context.v1 登记处 → 按卡面 B 只写代码注释（context.go 新增上限常量注释 + projectLessonContext 注释已记 additive 语义与 session_tools 边界）。
  - 自动门（worktree 内 `agent/` 下，全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop ./internal/contextruntime`；`go test ./internal/chat ./internal/agentloop ./internal/contextruntime -count=1`（chat 130.8s / agentloop 5.2s / contextruntime 0.7s，`gate_full_test.log`）。
  - 未做边界：ruleset 纪律段文本未改；引擎/判分/catalog/前端未碰；真栈未跑，复验归 lead（535 重跑 3 轮，累计 6/9 run）。
  - 工件目录：`coord/runs/542-LESSON-CONTEXT-PROJECTION-1/`（PROGRESS.md、red_projection_unit.log、red_projection_e2e.log、gate_full_test.log）。

## 验收（lead，2026-11-28 晚窗）

- - **零栈腿 PASS，合入 main `313f71bde`**；主管复跑全绿（`bc126bcee`），diff 抽审属实（非测试代码仅改注释，其余为加法）。[裁定](../../rulings/2026-11-28-542-LESSON-CONTEXT-PROJECTION-1-pass.md)。
- 真栈证据：535 复验轮 3 起模型请求带讲稿与作答回执；轮 4 的回复可看出讲稿内容进入模型。
