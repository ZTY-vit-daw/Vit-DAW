# 544 LESSON-CHAT-LOOP-FORENSICS-1：乐局对话在通用 goal 循环里的语义摩擦（只读取证与方案 sizing）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：[535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 复验轮 3 的断点（反馈轮两 run 均为占位句）；AGENTS §8 不原样重跑，先补锚点。方案选择（循环内点调 vs 独立乐局对话路径）属设计裁决，由 lead 定、用户知会；本卡只出证据与 sizing。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 只读 1 轮 / 依赖 539 报告（Q3 循环语义）与 535 复验轮 3 工件。

## 证据（`coord/runs/535-REALSTACK-4/`）

- 同意轮 2/2 通过；反馈轮 0/2，均为占位句「我还在继续处理这个任务，完成后再向你汇报。」
- 续跑轨迹（`run_20261128_205845/llm_leg/run_*/.vit_history/.sessions/*/*/workspace/state/agent_runtime_state.json` → `durable_continuations.*.continuation.trace`）：
  1. `final_gate` 反复拒绝收尾：「cannot finish yet; the user asked to write MIDI notes, but no MIDI note write tool has succeeded」——任务前提来自早先一句自由对话（提到「写旋律」），同一 goal 内后续每条学生消息（同意、反馈）都收不了尾。
  2. 每片预算 `max_turns: 8 / max_tool_calls: 12 / timeout: 180s`；模型的自然口语回复（如「小测验来了。就一道听力题…听完把选项告诉我，A、B 还是 C？」）被判 `planner_error`「Agent 返回的计划格式不是有效 JSON」→ `planner_repair`，每步多烧一次；模型偶尔用 DeepSeek 原生工具调用格式 `<｜DSML｜invoke name="lesson.enter_quiz">`，同样被判错。一个 goal 累计 26–45 次模型调用、4–6 个续跑。
  3. （另卡 [543](2026-11-28-543-LESSON-TOOL-RESULT-REDACT-1.md)）工具回执把答案给了模型。

## 八问

1. 终答闸门那条「用户要求写 MIDI」从哪来（任务前提如何抽取、存在哪、何时更新）？为什么后续学生消息不刷新它？给出锚点。
2. 续跑合并语义：新学生消息在什么条件下并入上一 goal（resume 分支）？在乐局会话里，让每条学生消息成为独立对话轮（新 goal、新预算）有哪些改法、各自风险？
3. 片预算与格式摩擦：一次自然口语回复平均烧多少次模型调用？`planner_error → planner_repair` 的触发条件与修复方式；LLM 客户端有没有原生工具调用解析（为什么 DSML 格式被判错）；有无「对话型回复免 JSON 协议」的既有通道（如 semantic_entry / clarification 路径）。
4. 占位句的四个产生点（`chat/capability_routing.go:993`、`chat/continuation_scheduler.go:1373`、`chat/goalrunner_chat.go:2820`、`chat/terminal_report_wording.go:283`）各自何时触发；后台续跑的最终回复如何回到对话；对学生而言回复延迟多大。
5. 乐局会话的特殊性：有无既有先例让某类对话绕开 goal 循环（如 edu_jam、persona 截获面 `handleLessonPersonaChat`、mix 的只读观察轮）？它们的结构与可复用部分。
6. **方案 A（循环内点调）**：乐局会话下——任务前提随每条学生消息刷新、终答闸门不要求写类工具成功、每条消息独立预算或预算放宽、口语回复免 planner 修复。逐项列改动点、测试、风险、对非乐局轮的零影响保证。
7. **方案 B（独立乐局对话路径）**：活跃乐局会话的学生消息走专用执行器——组装 system（普通族骨架 + 纪律段）+ `lesson_context` + 对话历史，工具面 = 相位最小集，1–3 次模型调用，无 goal / 终答闸门 / 续跑。改动点、可复用件、风险、与 537 persona 截获面的衔接、工作量估计（人·日）。
8. **推荐**：A / B / 组合及理由；若只能做一个晚上的量，先做哪一步能让 535 的反馈轮通过。

## 文件域与边界

只读：不改仓库、不建 worktree、不启栈、不跑真栈脚本、不做 git 写操作。唯一写入 = `coord/runs/544-FORENSICS-1/`（REPORT.md + PROGRESS.md）。可跑现有 Go 测试取证。

## 验收

REPORT.md（≤260 行）：八问逐条带 `文件:行号`，标【读码确认】【运行证实】【推断】；方案 A / B 的改动点清单与工作量。回执 ≤15 行。

- 领取（2026-11-28 21:1x，lead 代登记）：owner=`llmforensic539`（续用 539 取证线；免费车道）；只读主检出 main `da2ea1998`。
- 回执（`llmforensic539`，2026-11-28 21:1x–21:2x）：REPORT 109 行，八问齐；运行测试全 EXIT=0。
- 验收：**PASS**（lead 2026-11-28 21:2x），[裁定](../../rulings/2026-11-28-544-LESSON-CHAT-LOOP-FORENSICS-1-pass.md)——采纳「A 先行、B 列中期」，修复转 [545](2026-11-28-545-LESSON-FINAL-GATE-EXEMPT-1.md)。
