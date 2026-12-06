# 裁定：539 LESSON-LLM-LOOP-FORENSICS-1 — pass（2026-11-28 20:0x，lead）

- 交付：`coord/runs/539-FORENSICS-1/REPORT.md`，七问齐；只读、零栈；4 组现有测试 EXIT=0。
- 主管抽查（4/4 属实）：
  1. `agent/internal/agentloop/message_loop.go:552-561` — LLM 请求只带 Messages，无 tools 字段。
  2. `message_loop.go:4289 / 4401` — 模型工具面 = system 文本「Allowed tools」。
  3. `injectLessonTeachingContext` 生产调用点仅 `agent/internal/chat/server.go:7541`（直连 chat 路径）。
  4. `VIT_AGENT_PROMPT_RENDER_PATH` 钩子在 `message_loop.go:4921`。
- 结论采纳：535 同意轮连败 = **产品接线缺口**（H-A【强】+ 提示 / 上下文伴生缺口【中】），不是模型行为；装置无缺陷（H-C 不成立【强】）。535 的 `llm_behavior` 分类据此改写。11-26 的「enter_quiz 真栈 PASS」是 `/agent/invoke` 工具直调，不代表聊天路径可达。
- 处置：开修复卡 [540 LESSON-CHAT-WIRE-2](../cards/doing/2026-11-28-540-LESSON-CHAT-WIRE-2.md)；修后按 539 复验方案重跑 3 轮并用钩子抓 system 存证。遗留观察点（续轮 turnsUsed 继承 / limit_reached）不混入修复卡。
