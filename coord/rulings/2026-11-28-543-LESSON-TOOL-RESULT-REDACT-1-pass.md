# 裁定：543 LESSON-TOOL-RESULT-REDACT-1 — pass（2026-11-28 晚窗，lead；红线修复）

- 合入：main `4be67c31f`（分支 `pc-lesson-chat-wire-2` @ `7f2df3ac4`）。
- 内容：`invokeLessonTeaching` 的结果在非 http 来源（模型工具调用）时经递归脱敏——删除 `answer` / `click_ordinals` / `highlight_ordinals` 及 `correct` / `correct_answer` / `expected` / `expected_answer` / `answers` / `answer_key` / `solution`；保留题目、选项、`hint` 与作答回执；HTTP 端点回执不变。
- 主管复跑全绿（`7f2df3ac4`：go build / vet / chat）。抽审：只在「结果交给模型」这一条出口上脱敏，改动集中在一个文件加一份测试。
- 披露测试先红后绿（红态与真栈证据同形态：`{'answer': 'B', …}`）。证据 `coord/runs/543-LESSON-TOOL-RESULT-REDACT-1/`。
- 登记（未改，另卡）：`/agent/invoke` 面的 lesson.* 回执仍把 `answer` / `click_ordinals` / `highlight_ordinals` 发给调用方；`/agent/lesson/*` 端点未逐一核对。
- 真栈证据：535 复验轮 4 工具结果不再带答案面；轮 4 run 3 的答错反馈未泄露答案。
