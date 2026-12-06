# 裁定：Receipt/goal_status 状态词汇约定（334 survey §三 七站点）

- 时间：2026-11-21；裁定人：主管。依据：`coord/runs/FIX-GOALSTATUS-FORGERY-SWEEP-1/survey.md` §三 §四。

## 词汇约定（即日起为现行语义）

1. **`goal_status` = 轮次收束状态，不是动作结果**。动作结果由结构化字段承载：`stop_reason`/`Error`/`blocked`/`refused` 标记/`mutation_performed`。文案必须明示结果（明示=合规；歧义罐头=违例，维持 334 修复口径）。
2. 据此：澄清轮 completed、策略拦截收束 completed、plan 入口轮 completed、失效恢复 completed——**均维持不改**（轮次确实收束了，结构化字段与文案已诚实）。
3. **唯一违例形态=自相矛盾**：`completed` 与 `Error`/显式拒绝同卷。两站点对齐 failed：
   - `chat/mix_tick_confirmation.go:235-242`（expired_pending_mix_tick_candidate：approve 被验证拒绝却 completed+Error）
   - `chat/mix_treatment_confirmation.go:107-116`（refused_d1_admission_mismatch：拒绝+StatusCompleted）
   - 修复时同步核对钉死测试（confirm_chat_1/server_test），不得弱化断言只改期望到新口径。
4. `chat/server.go:3381-3393` 防御分支（当前不可达）：维持登记不修；若将来可达再按本约定处理。
5. §四 webui 呈现面（interactionGuard/StandardActionCard 旧罐头口径）：** backlog 登记**，随下一张 webui 域卡顺手对齐（stop_reason 结构化字段可用），不单独发卡。

## 生效

- 转卡 458 RECEIPT-VOCAB-ALIGN-1（两站点+词汇约定锚入 chat 包注释或 docs 现行索引）。
