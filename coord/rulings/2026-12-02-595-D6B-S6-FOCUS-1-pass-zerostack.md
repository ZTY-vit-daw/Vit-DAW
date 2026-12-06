# 595 D6B-S6 零栈腿验收裁定（真栈腿待栈窗）

- 日期：2026-12-02
- 卡：[595](../cards/done/2026-12-02-595-D6B-S6-FOCUS-1.md)
- 执行：`legamepersona537`；分支 `pc-repair-595`；执行 commit `a48777446`
- 合入：main `54f3af822`（lead cherry-pick；卡 todo→done 重命名冲突按执行侧 done 版本解决）
- 验收：**零栈腿 PASS / 整卡未终验**（真栈 VitShell CDP 截图与断言待 lead 栈窗）

## 一、改动复核

- 新增 `agent/webui/e2e/lesson-conversation-focus.e2e.mjs`（mock 两态探针）与 `lesson-conversation-focus-stack.mjs`（真栈 CDP attach 腿，不启栈、不推进课程、不发消息）。
- `lessonMockScript.mjs` +34/−2：`createLessonConversationMock({pollHeartbeat})` 缺省 false；`reset chapter="focus-chat"` 仅新场景使用。既有场景事件/回执默认零变化。
- `mockAgentServer.mjs` +21/−9：新 scenario `lesson-conversation-focus` 接线；既有 scenario 选择链不变。
- **产品源码零改动**（diff 仅 `agent/webui/e2e/` 两文件 + `coord/`）。

## 二、独立复核（lead）

| 检查 | 命令 / 端口 | 结果 |
|---|---|---|
| 新探针 3 连跑 | `E2E_MOCK_PORT=18870/18871/18872 node e2e/lesson-conversation-focus.e2e.mjs` | **0 / 0 / 0**；每轮 30 条 PASS 断言、编辑器 7 拍 + 输入框 7 拍快照 |
| 既有对话面回归 | `E2E_MOCK_PORT=18874 node e2e/lesson-conversation.e2e.mjs` | **0**（六条断言全过） |
| 全量单测 | `npm run test -- --silent` | **0**：138 files / 1490 tests |
| 构建 | `npm run build` | **0**（built in 2.84s） |

证据：`coord/runs/2026-12-02-repair-gate/lead-595/`（3 轮探针 + 回归 + 单测/构建日志）。

## 三、plain `npm run test` 的边界（不冒充通过）

- 执行侧 plain `npm run test` 在并发高负载下 exit 1：同次运行 **1490/1490 断言全过**，8 条 `[vitest-worker]: Timeout calling "snapshotSaved"`；根因指向 jsdom/vexflow 巨量 console 输出（~553 MB 同步写）占住 worker 通道（环境/装置，diff 不 import 任何 `src/`）。
- 本会话独立复跑 `--silent` 整包 exit 0；**不把 `--silent` 的 0 写成 plain 命令的 0**。
- 处置：接受该环境边界；建议安静终端复跑 plain 一次，若仍 exit 1 则另开基线测试装置卫生卡，不在 595 文件域内修。
- 原始失败日志由执行侧保留（`gate-npm-test.log`，553 MB，未入库）。

## 四、仍未做（整卡终验条件）

1. 真栈 VitShell 入口 CDP 截图与断言：按 [VITSHELL-CDPSHOT-RUNBOOK.md](../runs/595-D6B-S6/VITSHELL-CDPSHOT-RUNBOOK.md) 在 lead 栈窗执行 `lesson-conversation-focus-stack.mjs --cdp-port 9333` + 8 张状态截图存档；产物落 `coord/runs/595-D6B-S6/stack_<时间戳>/`。
2. 实践步内部相位切换（rhythm→音高）mock 不可达，真栈由 lead 手测并记录 `[data-score-root]` 同一 DOM 节点 / 焦点仍在编辑器子树。
3. 新探针未登记 `run-all`（卡未要求；接受）。mock 心跳钩子后续须保持缺省关闭。

**最终 PASS 待上述真栈腿完成；本裁定只关闭零栈腿。**
