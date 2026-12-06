# 600 LESSON-HINT-RELOAD-1 验收裁定

- 日期：2026-12-02
- 卡：[600](../cards/done/2026-12-02-600-LESSON-HINT-RELOAD-1.md)
- 执行：`legamepersona537`；分支 `pc-repair-hint600`；基线 `b4c906390`
- 合入：main `26d551048`（claim）+ `3ff554ec8`（实现/测试/e2e/回执）
- 验收：**PASS**

## 一、改动复核

- `LessonConversation.tsx` +32：刷新/重进后，当前步 `kind=knowledge`、`attempt>=1` 且本组件内存无该 `step:attempt` hint 时，调用既有只读 `lessonHint`（`POST /agent/lesson/hint`，引擎已在）恢复具体提示；与提交回执 hint 同一呈现位置（`answerHints` 键 `${step}:${attempt}`）。
- 纪律：不覆盖已有本次反馈（内存有值即跳过）；每 `step:attempt` 只读恢复一次；`available=false`/请求失败保持通用兜底（fail-honest）；只覆盖 knowledge 当前步；不改判分/回执/相位/Go。
- 测试：同域单测 +4（恢复/attempt=0 不请求/有 hint 不覆盖/失败兜底）；新增 `lesson-conversation-hint-reload.e2e.mjs`（390 行）；对话 mock 增补只读 `/agent/lesson/hint` 路由 +19 行（既有场景回执零变化）。
- 红→绿：单测修前 2 failed/30 passed、修后 32/32；e2e 换基线组件跑 exit 1（刷新后仍通用兜底）、实现后 exit 0（hint 请求 0→1→2）。

## 二、独立门禁（lead）

| 检查 | 端口 | 结果 |
|---|---|---|
| `gate-webui.sh … lead-600 18895`：vitest | — | **142 files / 1545 tests，0** |
| 同门：webui build | — | **0** |
| 同门：五条乐局 e2e | 18895–18899 | **0 / 0 / 0 / 0 / 0** |
| 新 hint e2e | 18900 | **0**（`RESULT PASS`，截图 3 张；日志 `coord/runs/2026-12-02-repair-gate/lead-600-hint.log`） |

- 门禁期间 worktree `STATUS_LINES=0`；本卡纯 webui，未起真实内核栈。
- 执行侧 plain `npm run test` 曾在并发负载下 exit 1（595 已登记 jsdom console/vitest worker RPC 环境问题），本 lead 门禁的 plain `npm run test` 本轮 exit 0；不把 silent 的 0 冒充 plain。

## 三、边界与残余

- 零栈 webui + mock + Chromium；真栈刷新/重进后的 hint 呈现留 lead 栈窗抽看；mock 只种 s1 具体提示文案。
- **REPAIR-STACK-1（2026-12-02）未覆盖**：该栈窗工程停在 s14 practice，未造 knowledge 步 `attempt>=1` 的刷新形态；hint 真栈刷新留用户手测/下一栈窗。零栈 e2e `lesson-conversation-hint-reload` 已覆盖刷新/重进路径。
- 恢复一次挂载一次只读，瞬时失败不自动重试（重进再试）；只覆盖 knowledge 当前步。
- 新 e2e 未登记 `run-all`（不改聚合语义/端口分配），接受。
- 本卡关闭；不改 595（真栈 CDP 待栈窗）、591-9（文档一致性）的口径。
