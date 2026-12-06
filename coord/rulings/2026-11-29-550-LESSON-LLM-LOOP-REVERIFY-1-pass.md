# 裁定：550 LESSON-LLM-LOOP-REVERIFY-1 — pass；535 据此收口（2026-11-29 晚窗，lead）

- 运行：`coord/runs/550-REALSTACK-1/run_20261129_190340/`；被测 agent = main `dd3b9135c`（sha256 `67fa2d53…`，含 540–547 与 546 B/C）；3 run，预算用 3/6；装置只调用一次。
- 装置判定 2/3（driver exit 4）：run 2 在 `L3_feedback_wrong_receipt_grounded` 失败——回复未命中词表 `LLM_RECEIPT_MARKERS`（提示 / 答错 / 错了 / 再试…）。
- **用户裁定（2026-11-29 19:2x，原话）**：「我觉得表述没有问题，没必要如此严格。」——run 2 的答错反馈按实质合格。
- lead 复核：run 2 的回复承认答错、引导重听、请学生回卡片重选，无编造判分、无答案泄露；与 run 1 / run 3 的差别只在是否用到词表词。请求体存证（run 目录 `agent_prompt_render.jsonl`）显示模型拿到的 `latest_result` 只有 `hint:true` 等标记、没有提示原文（`lessonLatestResultForStep` 既有设计：不注入题库原文），Vit 的引导按讲稿自组织。

## 结论

- **550 按 3/3 PASS。** 行为面三个 run 全部满足卡面五条：同意轮调 `lesson.enter_quiz` 且先调用后开口；引导在题目卡片上作答；答错反馈不编造、不泄露；答对后进入下一知识点；无占位句。面板 DOM 相位与 console 错误为装置 deferred，如实声明未覆盖。
- **535 LESSON-LLM-LOOP-REALSTACK 据此收口**：540–547 与 546 B/C 的修复链在真栈生效（「学生同意 → Vit 调出测验」本轮 3/3，累计 9/10；完整旅程本轮 3/3）。
- 余 3 run 预算不使用。A3（独立预算）与 B（独立乐局对话路径）没有启动依据，不派。
- 未覆盖：稳定性（「排练 ≥2 遍」口径）留排练窗；DOM / console 留真栈窗；D3 合入后讲稿文本变化，届时建议复跑 3 run。

## 衍生

- 装置的词表判断过严：按用户裁定把词表降为观察项，保留「不编造判分」并补「不泄露答案」硬检查——并入 [552](../cards/doing/2026-11-29-552-LESSON-DEVICE-BIND-1.md)。
