# 裁定：540 LESSON-CHAT-WIRE-2 — pass（2026-11-28 晚窗，lead）

- 合入：main `1a2516c5a`（`--no-ff`，分支 `pc-lesson-chat-wire-2` @ `dd65da3f4`）。
- 内容：活跃乐局会话下模型工具面恒含 lesson 族（按步相位最小集）；`runAgentLoopChat` 入口注入 `lesson_context`（三分支都带）；ordinary 路径 system 在 `lesson_context` 在场时追加 ruleset 同源的 `lesson_loop` 纪律段与工具说明块；非乐局轮逐字节不变。
- 主管复跑两轮全绿（`0f374ab38`、返工后 `dd65da3f4`）：go build / vet / chat·contextruntime·agentloop 三包。抽审：入口两行注入并存；纪律段与说明块仅条件渲染；相位映射与收紧后的集合一致。主管核对引擎 `lessonrun/machine.go:107 ContinuePassed`：continue 只接受 teach / brief 出发，不存在绕过提交的路径。
- 真栈证据：535 复验轮 1 的 22 次模型请求 system 均含 `lesson.enter_quiz`、纪律段与 `lesson_context`（`coord/runs/535-REALSTACK-2/agent_prompt_render.jsonl`）。
- 后续缺口由 541（只读闸）、542（投影）、543（去答案）、545（终答闸门前提）接续；证据 `coord/runs/540-LESSON-CHAT-WIRE-2/`。
