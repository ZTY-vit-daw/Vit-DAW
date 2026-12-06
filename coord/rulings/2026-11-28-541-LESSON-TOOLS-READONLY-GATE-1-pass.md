# 裁定：541 LESSON-TOOLS-READONLY-GATE-1 — pass（2026-11-28 晚窗，lead）

- 合入：main `f15254c18`（分支 `pc-lesson-chat-wire-2` @ `cd21cdcf0`）。
- 内容：chat 侧注入 `lesson_context.session_tools`（与 Allowed tools 同一份相位最小集）；agentloop 只读闸（semantic entry 只读态与只读观察启发式两种来源）放行名单内的乐局会话工具，名单外照旧被拦；无 `lesson_context` 时行为逐字节不变。
- 主管复跑全绿（`cd21cdcf0`：go build / vet / chat·contextruntime·agentloop）。抽审：`messageLoopLessonSessionAllowedTool` 读 `session_tools` 精确匹配（含 `lesson_` 别名归一）；调用点仅加一条放行分支；`lesson_teaching.go` 只加注入。
- 披露测试先红后绿，含经 `runAgentLoopChat` resume 续轮的真实装配取证（红态占位句与 535 run 2 原话一致）。
- 真栈证据：535 复验轮 2 同意轮 2/2 通过（agent 调用 `lesson.enter_quiz`，引擎 teach→main）。证据 `D:/Vit_DAW_wt_lessonwire2/coord/runs/541-LESSON-TOOLS-READONLY-GATE-1/`。
