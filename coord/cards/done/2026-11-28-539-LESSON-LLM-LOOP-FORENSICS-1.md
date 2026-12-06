# 539 LESSON-LLM-LOOP-FORENSICS-1：535 同意轮连败的代码锚点取证（零栈、只读）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：主管依 AGENTS §8「同一断点连败两次禁止原样重跑，必须先补代码锚点、缩小假设或拆出取证卡」开出；是 [535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md)（用户已列为展演必做第一项）的止损后续。
- 验收负责人：lead
- 优先级 / 预估 / 依赖：P0 / 只读 1 轮 / 依赖 535 正式轮工件（已在）
- 背景：535 正式轮 2 run 均在 consent 阶段失败（装置分类 llm_behavior，0/2，止损）。取证摘录见 `coord/runs/535-REALSTACK/DIGEST.md` §4（56–153 行）。学生说「好，我们做一道小测验吧。」后：run1 agent 反问「这道小测验你想怎么出：A) 只在文字里看谱作答（当前只读模式立刻就能开始）；B) 要我把它真的写成「答题一」上的 MIDI 片段…」，零工具调用，`turn.completed status=waiting_clarification`；run2 agent 回占位句「我还在继续处理这个任务，完成后再向你汇报。」，仅调 `project.state`，`waiting_continue`。两轮的 goal_id / run_id 都与各自 free_2 轮相同（同意句被并入上一轮未结束的 goal）。**工件未记录模型当轮的工具清单与 system 提示。**

## 目标：判定失败属于哪一类（证据 + 锚点）

- **H-A 接线缺口（产品缺陷）**：`lesson.*` 工具没进聊天轮模型可见的工具面。
- **H-B 提示 / 行为**：工具在面内、教学环纪律已注入，模型仍不调用。
- **H-C 装置缺陷**：装置的聊天请求形态与产品前端不一致（缺字段 / 会话未绑定 / 同意句有歧义）。

## 七问

1. **模型工具面**：聊天轮 LLM 请求的工具清单从哪里来、怎么过滤？`agent/internal/tools/catalog.go:1522-1523` 的 `lesson_status` / `lesson_enter_quiz` 是否进入 `POST /agent/chat` 轮的模型工具面？对照先例：作曲计划族曾因「chat 白名单缺行」对模型不可达（509，`5faebd0b`，改动在 `agent/internal/chat/goalrunner_chat.go`），lesson 族有没有等价的路由 / 白名单行？WIRE-1（`e4060af2`）只在 `goalrunner_chat.go:916-921` 加了调用侧截获。
2. **提示注入**：教学环纪律提示（TEACHLOOP-PROMPT-1，ruleset.v5）在哪一层进入 system / 上下文？进入条件是什么（`lesson_context` 非空？参 `internal/chat/server.go:7540`、`internal/chat/lesson_teaching.go`、`internal/agentloop/helpers.go:129` 的「三步带法」）？装置这条请求链是否满足条件？
3. **循环语义**：新学生消息为何并入上一轮 goal（同 goal_id / run_id）？`waiting_continue` 与占位句「我还在继续处理这个任务，完成后再向你汇报。」在哪产生、何时触发？`waiting_clarification` 的判定条件是什么？乐局会话是否本就不该走通用 goal 循环？
4. **装置脚本**：`scripts/lesson_e2_stackwindow.py` LLM 腿的 free_1 / free_2 / consent 学生句原文是什么？结合 run2 free_2 agent 的上一句（主动问是否写示范旋律并要求指定轨道），同意句会不会被读成对该问题的回答？装置请求体与 webui 实际发送的是否一致（对照 `agent/webui/src` 的聊天发送与 `lesson_context` 携带方式）？
5. **现有测试**：零栈测试对「聊天轮请求体含 lesson 工具 / 教学环提示」有没有断言？列出相关测试名与断言内容（WIRE-1、TEACHLOOP-PROMPT-1、lesson_teaching 的测试）。
6. **请求体证据**：有没有现成的请求体调试开关 / 测试钩子，能在零栈下抓到一次聊天轮的真实 LLM 请求（工具清单 + system）？有就跑出来存证（零栈、假 LLM 端点）；没有就明确写「无」。
7. **结论**：H-A / H-B / H-C 各自成立与否及证据强度；给最小修复建议（文件级，不实现）与复验方案（改什么、跑什么，才能恢复 535 的 3 轮）。

## 文件域与边界

- **只读**：不改仓库任何文件、不建 worktree、不启栈、不跑真栈脚本、不做 git 写操作。唯一写入 = `coord/runs/539-FORENSICS-1/`（REPORT.md + PROGRESS.md + 抓到的请求体证据文件）。
- 可以跑现有 Go 测试（`agent/` 下 `go test ./internal/chat -run …`），可以设环境变量开调试日志；不得新增或修改测试 / 源码。
- 537 正在 worktree `D:/Vit_DAW_wt_persona1` 改 `agent/internal/chat/`（人设相关）——取证读主检出 main，不读那个 worktree。

## 验收

- REPORT.md：七问逐条有 `文件:行号`，每条标【读码确认】【运行证实】或【推断】；第 7 问的结论必须能回指前六问的证据。
- 回执 ≤15 行。

- 领取（2026-11-28 19:4x，lead 代登记）：owner=`llmforensic539`（免费车道 freeflash，GLM-5.3-Flash；PC；ZCode 主管会话派发）；基线 main（只读主检出）；无 worktree / 分支。
- 回执（`llmforensic539`，2026-11-28 19:4x–20:0x）：REPORT 131 行 + §8 补充（537 画像是否同缺口）；H-A 成立【强】、伴生缺口【中】、H-C 不成立【强】；4 组现有测试 EXIT=0。
- 验收：**PASS**（lead 2026-11-28 20:0x，四个锚点抽查属实），[裁定](../../rulings/2026-11-28-539-LESSON-LLM-LOOP-FORENSICS-1-pass.md)。修复转 [540](2026-11-28-540-LESSON-CHAT-WIRE-2.md)。
