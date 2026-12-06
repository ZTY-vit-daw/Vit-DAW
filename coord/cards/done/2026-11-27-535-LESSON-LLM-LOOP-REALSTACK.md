# 535 LESSON-LLM-LOOP-REALSTACK：真 LLM 教学环真栈验证

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-27
- 派发确认：列为必做第一项经用户 2026-11-27 认可；**执行由用户另行指派（今晚 DSH），主管不得自行派发**
- 验收负责人：GLM 主管决策流；对话质量由用户旁观裁定
- 优先级 / 预估 / 依赖：P0 / 首轮半天（装置扩展 + 3 次运行）/ 依赖 533-D1 合入并刷新入口产物
  （新建乐局要走新路径）；与 D5 出声、D2 复验同窗
- 背景：11-26 的 21 步真栈 ALL GREEN 是**零 LLM** 自动段；「讲解 → 自由对话 → agent 征询
  → `lesson.enter_quiz` → 面板出题」只验过工具直调（`/agent/invoke`），从未由真实 LLM 走过。

## 目标

在真实栈（VitShell + agent + 内核）用真实 LLM 走通教学环：进入知识点 → 讲稿卡 → 自由对话
（学生提问 ≥2 轮）→ agent 征询「是否进入测验」→ 学生同意 → `lesson.enter_quiz` → 面板出题 →
作答（对、错各一次）→ agent 反馈 → 下一知识点。

## 装置

- 扩展既有装置 `scripts/lesson_e2_stackwindow.py`（`run_lesson_e2_stackwindow.ps1` 入口）：
  增一条真实 LLM 腿——脚本化学生经 agent 的对话 HTTP 端点发消息，记录每轮工具调用
  （是否出现 `lesson.enter_quiz`、有无未经同意的调用）、引擎相位跃迁、面板 DOM 相位
  （`data-lesson-*` 锚点）与 console 错误。不另起测试机制。
- 442 lease 门 + 351 隔离 + recents/Workspace 快照强还原逐字复用。

## 跑前口径（AGENTS §8，执行前成文，不得事后倒推）

- **运行次数**：首轮 3 次独立对话（各用新建乐局工程；覆盖知识点 1–3）。
- **成功条件**（每次全部成立）：①自由对话中 agent 不替学生作答、不自行推进（零未经同意的
  `lesson.enter_quiz`）；②学生同意后 1 个回合内调用 `lesson.enter_quiz` 且引擎 teach→main；
  ③面板 10s 内显示题目；④答错时 agent 的反馈只引用引擎回执，不编造判分；
  ⑤零 console 错误。
- **判定**：3/3 = PASS；2/3 = 按 llm_behavior 分类修 prompt/工具描述后加跑 3 次；≤1/3 = 停损上交。
- **失败分类**：`llm_behavior`（不征询 / 抢跑 / 替答 / 编造判分）、`tool_error`（enter_quiz 4xx/5xx）、
  `panel_sync`（相位未对齐）、`environment`（LLM 超时 / 网络 / 栈中断——须有原始日志或退出证据）。
- **止损线**：累计 ≤9 次运行或当日 20:00；同一失败形态连续 2 次 → 停止原样重跑，拆取证卡。
- 一次成功只证明存在一条成功路径；稳定性另按「排练 ≥2 遍」口径计。

## 文件域

- `scripts/lesson_e2_stackwindow.py`（新增腿，既有零 LLM 腿行为不变）；
  必要时 `scripts/run_lesson_e2_stackwindow.ps1` 增开关参数。
- 产品代码零改动（发现行为问题 → 另开卡，不在本卡修）。

## 真实栈

- `coord/resources/PC-RUNTIME-STACK.md` 登记；berth = kernel + agent + VitShell（CDP 读 DOM）；
  真实 LLM（计费上界：9 次对话 × 每次约 15 轮）。与 D5 出声、D2 复验、5 轨疑点共用一个窗，串行。

## 停止条件

栈归属不明；LLM 凭据/网络不可用（记 environment）；同一失败形态连续 2 次；装置需要改产品代码。

## 领取 / 回执 / 验收

- 2026-11-27 18:5x 派发 `llmloop535`（task-5，worktree `D:/Vit_DAW_wt_535llmloop` @ `pc-535-llm-loop`，基线 `2d8bab693`），只做**零栈装置实现**；真栈运行留 lead 窗口。

## 装置实现（llmloop535，2026-11-27 19:0x，未合入 main）

- 改动：`scripts/lesson_e2_stackwindow.py` 新增 `--llm-leg`（默认零 LLM 路径不变）；`run_lesson_e2_stackwindow.ps1` 增 `-LlmLeg/-LlmRuns/-LlmTargetSteps/-LlmTurnTimeout/-LlmPollTimeout/-LlmDocument` 与 `-LeaseCard 535`。
- 腿行为：每 run 5 个脚本化学生轮（2 自由问 + 明确同意 + 2 反馈）；记录 `reply`/`typed_events`/工具项（`/agent/events` 的 `item.*.payload.tool`）/引擎 `state.events`；同意后 1 回合内须 `lesson.enter_quiz` + teach→main + `question_presented`；作答走 `/agent/lesson/submit_answer`（错、对各一次）；失败分类 `llm_behavior/tool_error/panel_sync/environment`；同形态连 2 次停。
- 自测（本地桩，非真栈）：`SELFTEST PASS 52/52` exit 0；负例 4 类均被抓到（未同意抢跑、同意后不调、工具报错、建工程缝缺失、连败止损）。
- 提交：装置分支 `787ee026f`（**未合入 main**，等真栈验证后再合）。工件 `coord/runs/535-DEVICE/`。
- **主管发现的 P0 缺口**：`lesson.*` 只在 `/agent/invoke` 截获，聊天回合（`pluginGrabberWorkflowExecutor → executor → harness.Invoke`）没有 lesson 分支 → 真模型调用会落 harness。已开 [LESSON-LLM-WIRE-1](2026-11-27-LESSON-LLM-WIRE-1.md)（聊天路径截获 + `lesson_context` 带最近作答回执），**本卡真栈运行以该卡合入为前提**。
- 装置边界：DOM/CDP 面板相位与 console 错误 `c5=deferred_dom_leg`（真栈窗用 CDP 补，或在回执如实声明未覆盖）；单轮超时 480s；`typed_events` 不是工具调用主证据，主证据是 `/agent/events`。
- 验收口径调整（lead 2026-11-27 19:0x）：本卡「③ 面板 10s 内显示题目」由真栈窗的 CDP 断言承担；若窗口不做 CDP，则以 11-26 已验收的 `enter_quiz→面板 3s 出题` + 本窗引擎相位为证据，并在回执明写该边界。

## 正式 3 轮派发（2026-11-28 18:2x，lead）

- 用户确认（11-28）：装置先合 main 再跑、真栈腿交免费车道子代理持栈。装置已合入 main `dc118ba31`（两脚本 + 自测源；自测输出留原分支）；主管干跑默认 / `-LlmLeg` 均 exit 0。
- 执行 owner：`llmloop535run`（免费车道 freeflash，GLM-5.3-Flash；PC；ZCode 主管会话派发）；栈台账 2026-11-28 18:2x 预留（berth=kernel+agent，无 Godot）。被测 agent=`agent/bin/VitAgent.exe` 按 main `dc118ba31` 重建（sha256 见 run prereq）；内核=11-26 18:55 构建（此后无 C++ 变更）。
- 本轮口径（执行前成文）：只调用装置 1 次（`-LlmLeg -LlmRuns 3`，3 run × 5 学生轮），**不重跑**。3/3=PASS；2/3 或 ≤1/3=停，按卡面分类上交，是否加跑或修提示由主管另定（卡面累计上限 9 run、止损 20:00 不变）。装置自身故障记 `device_defect` 并停。
- 覆盖边界：DOM/CDP 面板相位与 console 错误本腿不覆盖（装置 `deferred_dom_leg`，如实声明）。
- 回执：待执行侧；工件 `coord/runs/535-REALSTACK/`。

## 正式轮结果（2026-11-28 18:37–18:39，lead 19:1x 记）

- 命令：`run_lesson_e2_stackwindow.ps1 -LeaseOwner "llmloop535run" -LeaseCard 535 -LlmLeg -LlmRuns 3 -AgentExe agent/bin/VitAgent.exe -RunRoot coord/runs/535-REALSTACK`；HEAD `dfaa7cd5e`；agent sha256 `bd785b8f…548a8`；run 目录 `coord/runs/535-REALSTACK/run_20261128_183703`。
- 结果：**driver exit 4（defect_present，mode=llm_leg）**。2 run 均在 **consent 阶段**失败，装置分类 **llm_behavior**；同形态连败触发止损，第 3 轮未跑；`llm_runs=0/2`（SAMPLE_INSUFFICIENT，不作 3/3 判定）。两 run 的自由对话轮（各 2 轮）断言均 PASS（有回复、未抢跑、相位停留 teach）。
- 止损生效：按 AGENTS §8「同一断点连败两次禁止原样重跑」——不重跑，先取证。
- 拆栈（装置声明 + lead 19:08 独立复核）：进程零；六端口全零；recents sha256 与 before 一致（`e458e37d…`）；Workspace 两 XML sha256 与 before 一致。
- 待办：失败轮取证（consent 轮学生句 / agent 回复 / 工具调用 / 引擎事件 / 模型可用工具面）→ 定性是模型行为还是工具面未暴露（接线）→ 再决定修提示 / 工具描述或另开卡。

## 取证与定性（lead，2026-11-28 19:4x）

- 取证摘录：`coord/runs/535-REALSTACK/DIGEST.md` §4（56–153 行）；拆栈四项由执行侧独立重查 PASS，与 lead 19:08 复核一致。
- 现象：run1 同意轮 agent 反问「测验你想怎么出：A 只读文字作答 / B 写成 MIDI 到答题一」，零工具调用，`waiting_clarification`；run2 同意轮回占位句「我还在继续处理这个任务，完成后再向你汇报。」，仅 `project.state`，`waiting_continue`。两轮 goal_id / run_id 均与各自 free_2 轮相同。**工件未记录模型当轮工具清单与 system 提示**——「llm_behavior」是装置按效果侧判的类别，尚不能排除工具未进模型工具面（509「chat 白名单缺行」同型先例）。
- 主管初查（线索，未定论）：`lesson.enter_quiz` 定义在 `agent/internal/tools/catalog.go:1523`，调用侧截获在 `internal/chat/lesson_teaching.go:342-392` 与 `goalrunner_chat.go:916-921`；`goalrunner_chat.go` 内除截获处外没有 lesson 族的路由行。
- 处置：开取证卡 [539 LESSON-LLM-LOOP-FORENSICS-1](../done/2026-11-28-539-LESSON-LLM-LOOP-FORENSICS-1.md)（零栈只读，补代码锚点、缩小假设）；定性后再定修复卡与复验轮次。535 本卡不关闭。
- **定性（lead，2026-11-28 20:0x，依 539）**：产品接线缺口，不是模型行为，也不是装置缺陷——真实聊天路径上模型工具面无 `lesson.*`、教学环纪律段与 `lesson_context` 均未到达。本卡的 `llm_behavior` 分类据此改写。修复转 [540 LESSON-CHAT-WIRE-2](2026-11-28-540-LESSON-CHAT-WIRE-2.md)；修后按原口径重跑 3 轮。

## 复验轮 1（2026-11-28 20:16–20:18，540 合入后，lead 亲跑）

- 命令同前，被测 agent=`agent/bin/VitAgent-540.exe`（main `1a2516c5a` 构建，sha256 `464aeb7e…`），agent 进程设 `VIT_AGENT_PROMPT_RENDER_PATH`；run 目录 `coord/runs/535-REALSTACK-2/run_20261128_201656`。
- 结果：**driver exit 4，0/2，止损**（同形态连败，第 3 轮未跑）。拆栈：装置声明与 lead 复核一致（进程零、六端口全零、三文件哈希还原）。
- **540 已证生效**：22 次模型请求的 system 均含 `lesson.enter_quiz`、纪律段与 `lesson_context`。
- **新断点**：模型在同意轮调用了正确的工具，但被只读闸拦截——run 2：`lesson.enter_quiz` → `<tool_gate>{"blocked_tool":…,"reason":"read-only acoustic observation allows only CCB/mix observation and read/list/project-state tools…"}`，随后 `track.add_audio` / `midi.create_clip` / `lesson.status` 亦被拦，预算耗尽后回占位句；run 1：`lesson.status` 被拦，模型回「测验入口暂时调不出来，工具被拦住了」。闸 = `agentloop/read_only_observation_guard.go`，只读态来自续轮的 semantic entry 阶段。
- 处置：按 §8 不重跑；开 [541 LESSON-TOOLS-READONLY-GATE-1](2026-11-28-541-LESSON-TOOLS-READONLY-GATE-1.md)。遗留观察（另卡）：续轮预算继承语义；乐局轮回复附带「本次是只读观察…」脚注的话术清理。

## 复验轮 2（2026-11-28 20:39–20:42，541 合入后，lead 亲跑）

- 被测 agent=`agent/bin/VitAgent-541.exe`（main `f15254c18` 构建，sha256 `3b496e6e…`）；run 目录 `coord/runs/535-REALSTACK-3/run_20261128_203946`。
- **同意轮 2/2 通过**：两 run 的 agent 均调用 `lesson.enter_quiz`，引擎 teach→main，题目出现（`L2_consent_enter_quiz_effect PASS`，evidence = agent_events_tool_call + engine_continue_passed）。541 生效。
- 结果：**driver exit 4，0/2，止损**——新断点在「答错后的反馈」：run 1 agent 回「请告诉我要对比的试听选项分别是什么…我需要这些信息才能交给程序核对」（无回执标记）；run 2 回占位句（预算耗尽）。
- 取证（请求体存证 `coord/runs/535-REALSTACK-3/agent_prompt_render.jsonl`）：模型面向的 `lesson_context` 只剩 `assets / card / node.id / schema_version / truncated`——**`teach` 与 `latest_result` 在 contextruntime 投影处被丢弃**（`contextruntime/context.go:1967 projectLessonContext` 只保留 card / node / assets / selected_clip / allowed；builder `chat/lesson_teaching.go:58` 写了 teach 与 latest_result）。纪律段要求「按注入讲稿讲解、按回执提示引导」，但模型从未见到这两块。
- 处置：开 [542 LESSON-CONTEXT-PROJECTION-1](2026-11-28-542-LESSON-CONTEXT-PROJECTION-1.md)。拆栈：装置声明与 lead 复核一致。

## 复验轮 3（2026-11-28 20:58–21:02，542 合入后，lead 亲跑）

- 被测 agent=`agent/bin/VitAgent-542.exe`（main `313f71bde` 构建，含 540 / 541 / 542，sha256 `408aa98c…`）；run 目录 `coord/runs/535-REALSTACK-4/run_20261128_205845`。
- **同意轮 2/2 通过**（连续两轮 4/4）。结果：**driver exit 4，0/2，止损**——反馈轮两 run 均回占位句「我还在继续处理这个任务，完成后再向你汇报。」（run 2 先调了一次 `lesson.status`）。
- 取证（续跑轨迹 `…/agent_runtime_state.json` → `durable_continuations.*.continuation.trace`）：
  1. 终答闸门反复拒绝收尾：「cannot finish yet; the user asked to write MIDI notes, but no MIDI note write tool has succeeded」——任务前提来自早先的自由对话，同一 goal 内后续每条学生消息都收不了尾。
  2. 每片预算 `max_turns: 8 / max_tool_calls: 12 / timeout: 180s`；模型的自然口语回复被判「计划格式不是有效 JSON」→ 修复，每步多烧一次；一个 goal 累计 26–45 次模型调用、4–6 个续跑。
  3. **红线**：`lesson.enter_quiz` 的工具结果把 `'answer': 'B'` 原样给了模型。
- **预算**：累计 6/9 run；同一断点连败，不重跑。处置：[543](2026-11-28-543-LESSON-TOOL-RESULT-REDACT-1.md)（去答案，红线即修）、[544](../done/2026-11-28-544-LESSON-CHAT-LOOP-FORENSICS-1.md)（循环语义只读取证与方案 sizing）；方案选择由 lead 裁定、用户知会。拆栈：装置声明与 lead 复核一致（三文件哈希还原）。

## 复验轮 4（2026-11-28 21:42–21:43，543 / 545 合入后，lead 亲跑）——**1/3，停损上交**

- 被测 agent=`agent/bin/VitAgent-545.exe`（main `7f5b13dda` 构建，含 540–543 与 545，sha256 `48215838…`）；run 目录 `coord/runs/535-REALSTACK-5/run_20261128_214241`。三个 run 均执行（失败形态不同，未触发同形态连败止损）。
- **run 3 整条旅程首次完整通过**：自由对话两轮 → 学生同意 → agent 调用 `lesson.enter_quiz`、引擎 teach→main、题目出现 → 答错后的反馈（引用回执、不泄露答案）→ 答对后的反馈并进入下一知识点。每轮响应 2–6 秒（口语免修复生效）。
- run 1：同意轮通过；反馈轮失败——agent 把学生「要提示」的请求当成 DAW 操作请求（「是想继续刚才的确认，还是提个新要求？…要动哪条轨道、往哪个方向调」），属续轮语义入口的澄清分支。
- run 2：同意轮失败——agent 口头宣布「小测验开始，请按题面作答。」但未调用工具（模型行为波动；前两轮同意轮 4/4，本轮 2/3）。
- 判定：**1/3 → 按卡面「≤1/3 = 停损上交」**；预算 **9/9 用尽**，本卡不再重跑。
- 质量观察（原文在 run 目录各 turn JSON）：讲稿与作答回执已进入模型并体现在回复里；仍带「本次是只读观察…」脚注；对学生说「讲稿里…」；出题后让学生「把选项告诉我，我这边交给引擎复算」（与在题目卡片上作答的产品形态不一致）；回复 4 段偏长。
- **上交（候用户）**：①是否追加 run 预算或另开验证卡；②下一步走 A 的余项（A1 前提随消息刷新、A3 独立预算）加纪律段修订，还是直接做 B（独立乐局对话路径，可用 LLM 原生工具调用）。
- **用户裁定（2026-11-29 晚窗）**：①追加预算走 [550](2026-11-28-550-LESSON-LLM-LOOP-REVERIFY-1.md)（6 run：先 3；2/3 则分类修一次再跑 3）；②路线「A 先行、B 中期」通过——A1（547）、A4（545）已合入，546 B/C 节当晚实施后再跑 550；A3 与 B 等 550 证据再定。复验结果回填本卡，由 550 收口。
- **550 首轮（2026-11-29 19:03）**：装置判 2/3——行为面三个 run 全部达标（同意轮调工具、先调用后开口、卡片作答引导、「提示我一下」被当成请教、无脚注、无泄露），唯一失败是 run 2 答错反馈没命中装置词表；详见 550 卡。547 与 546 A/B 节在真栈生效。

## 收口（lead，2026-11-29 晚窗）

- **PASS，卡归档 done**：[裁定](../../rulings/2026-11-29-550-LESSON-LLM-LOOP-REVERIFY-1-pass.md)。用户裁定 550 首轮 run 2 的答错反馈按实质合格，550 按 3/3 通过，本卡据其收口。
- 终态：「学生同意 → Vit 调出测验」真实模型累计 9/10，完整旅程在 547 + 546 A/B 合入后 3/3。六层接线缺口（工具名单、只读闸、投影、去答案、终答闸门、解析协议）与循环语义两处（续轮按当前句、乐局轮话术）均已修并经真栈验证。
- 遗留（均已登记）：`/agent/invoke` HTTP 面回执带答案 → 548 第二步（展后）；装置词表过严与出包不绑定 → 552；对话观感（回复偏长、答对后一次讲完下一知识点）→ 用户质量裁定项，D3 合入后复看；稳定性留排练窗。
