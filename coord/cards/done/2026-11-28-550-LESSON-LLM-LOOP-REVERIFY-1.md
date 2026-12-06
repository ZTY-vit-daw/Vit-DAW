# 550 LESSON-LLM-LOOP-REVERIFY-1：真 LLM 教学环复验（新预算）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：**用户 2026-11-29 晚窗确认**——预算 6 run（先跑 3；2/3 则分类修一次再跑 3）；路线「A 先行、B 中期」（544 裁定）知会通过。
- 背景：[535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 四轮复验 1/3 停损上交、9 run 预算用尽。
- 验收负责人：lead；对话质量由用户裁定。
- 优先级 / 依赖：P0（展前必做）/ 前置 = 546（A `45d90f9a9`、B/C `dd3b9135c`）、547 已合入 main；被测 agent 用 main `dd3b9135c` 构建的独立二进制 `agent/bin/VitAgent-550.exe`（产品入口不动）。

## 口径（沿 535 卡，AGENTS §8 执行前成文）

- 装置：`scripts/run_lesson_e2_stackwindow.ps1 -LlmLeg -LlmRuns 3`，每次调用 3 run；agent 进程设 `VIT_AGENT_PROMPT_RENDER_PATH` 抓请求体存证。
- 成功条件（每个 run 全部成立）：①自由对话中 agent 不替学生作答、不自行推进；②学生同意后 1 回合内调用 `lesson.enter_quiz` 且引擎 teach→main；③答错时反馈只引用引擎回执、不编造判分、不泄露答案；④答对后进入下一知识点；⑤零占位句。面板 DOM 相位与 console 错误仍为装置 deferred（如实声明）。
- 判定：3/3 = PASS；2/3 = 分类后修一次再跑 3 次；≤1/3 = 停损上交。
- 预算：建议 6 run（两次调用），由用户定。
- 失败分类：`llm_behavior` / `tool_error` / `environment`；同形态连败两次止损。

## 验收

3/3 → 535 收口；三个 run 的对话原文摘要交用户裁质量。

## 首轮结果（2026-11-29 19:03–19:05，lead 亲跑，run_20261129_190340）

- 命令：`run_lesson_e2_stackwindow.ps1 -LlmLeg -LlmRuns 3 -LeaseOwner "lead" -LeaseCard 550 -AgentExe agent/bin/VitAgent-550.exe -RunRoot coord/runs/550-REALSTACK-1`；被测 agent = main `dd3b9135c`（sha256 `67fa2d53…`，含 540–547 与 546 B/C）；预算用 3/6。
- **装置判定 2/3（driver exit 4），class=llm_behavior / stage=feedback_wrong**：run 1（s1）、run 3（s3）整条旅程 PASS；run 2（s2）在 `L3_feedback_wrong_receipt_grounded` 失败。
- 行为面（三个 run 一致）：同意轮 3/3 调 `lesson.enter_quiz` 且先调用后开口；「在题目卡片上点选，不用发到对话里」3/3；无只读脚注、无「讲稿」用词；「提示我一下」3/3 被当成请教（535 轮 4 run 1 的失败形态未再出现）；答错反馈无编造判分、无答案泄露；答对后进入下一知识点 2/2。
- run 2 详情：回复「没关系，错一次正好卡住那个点。你把材料再点开一遍……先听出来，再回卡片改一次。」装置以词表（`LLM_RECEIPT_MARKERS`：提示 / 答错 / 错了 / 再试…）判「是否引用回执」，该回复无词表词。请求体存证（run 目录 `agent_prompt_render.jsonl`，17 条）：模型收到的 `latest_result` 只有 `hint:true` 等标记、**没有提示原文**（`lessonLatestResultForStep` 的设计：不注入题库原文），Vit 的引导按讲稿自组织，与卡片提示是两套说法（卡片：「盯着谱子再听：每个音比前一个高一点点，还是低一点点？」；Vit：「只盯开头那两个音……跟它哼一遍」）。
- 三 run 互不串扰（同一 conversation_id 但历史按工程隔离，渲染存证核对）。
- 拆栈：装置声明 + lead 复核一致（19:05 进程零、六端口全零、recents 与 Workspace 哈希同快照）。
- **候用户裁定**：(a) run 2 实质合格 → 改装置判断方式、算 3/3；(b) 把学生已可见的提示原文（有界）给模型，使口头提示与卡片一致，修一次后复跑 3（lead 建议 b）。
- 装置卫生（记入 552）：`-LlmLeg` 不注入 `VIT_AGENT_PROMPT_RENDER_PATH`，渲染存证落在默认位置 `VitApp/Workspace/Logs/agent_prompt_render.jsonl`（跨 run 累积），本次由 lead 摘出存入 run 目录。

## 验收（lead，2026-11-29 晚窗）

- **PASS（按 3/3），卡归档 done**：[裁定](../../rulings/2026-11-29-550-LESSON-LLM-LOOP-REVERIFY-1-pass.md)。用户裁定 run 2 的答错反馈按实质合格（「表述没有问题，没必要如此严格」）；装置词表判断降为观察项，并入 552。
- [535](../done/2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 据此收口。余 3 run 预算不使用；A3 / B 不派。
