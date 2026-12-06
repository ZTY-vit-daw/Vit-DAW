# 597 CHAT-BLACKBOARD-FASTPATH-1 验收裁定

- 日期：2026-12-02
- 卡：[597](../cards/done/2026-12-02-597-CHAT-BLACKBOARD-FASTPATH-1.md)
- 执行：`chatfix597`；分支 `pc-repair-chat597`；基线 `9c0be3359`
- 合入：main `f28b83a95`（fix）+ `fb207e15e`（claim）/ `be2e503b9`（done）/ `83692d4e9`（证据归一）
- 验收：**PASS**

## 一、改动复核

- `agent/internal/agentloop/project_blackboard_report.go` +17 行：在兜底分支前加两道闸——60 rune 长度闸；任务动作词闸（`写进|写入|创建|新建|生成|作曲|写旋律|音符|MIDI|片段|小节|节拍|导出`），命中且不命中显式报告短语时 false。显式报告短语仍在 `:43-50` 先返回 true；`DefaultEntryNames`/注册面、`r.complete` 终局语义、空工程回落均未动。
- `message_loop_test.go` +118 行：582 run 1 的 `original_intent` **逐字**（753 rune）作负例；loop 级断言模型路径；另 4 条长文本/任务指令负例与既有正例。既有断言未弱化。
- 仅此两文件；未改 `chat/`/内核/其他 fastpath。

## 二、独立门禁（lead，worktree `D:/Vit_DAW_wt_chatfix597`，HEAD `77ba388df`）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/agentloop -count=1` | **0**（`ok vit-daw-agent/internal/agentloop 5.192s`） |
| `go vet -unsafeptr=false ./internal/agentloop` | **0** |

- 执行侧红证：修前定向测试 exit 1——582 run 1 原文被判 `true`，loop 级整轮被确定性模板消费（`project.state` 执行、模型 0 调用）；修后定向 exit 0（`red-test.log` / `green-targeted-test.log` 在卷）。
- 端测边界：零栈 Go 单测；真实 LLM 轮与真栈 chat 行为不在本卡。按 596 建议，在下一真栈窗复跑一条「长任务指令含工程+完成」样本；不单独占栈。
- **REPAIR-STACK-1（2026-12-02）未覆盖**：该栈窗只做 595/566 practice1 取证，未跑长任务 LLM 轮；留下一栈窗/用户手测。

## 三、残余与接受边界

- 收窄后更多模糊/长问句会走 LLM（慢/贵），这是修法 1 的已知代价，接受；显式报告短语（「工程状态汇报」等）仍走确定性面。
- 60 rune 是经验阈值；若后续出现合法的长状态问句被误送 LLM，可再调，不在本卡预调。
- 未修「空工程回落模型」；596 已列为不建议本轮做的高风险项。
- 本卡关闭；不改 596 证据边界（582 二进制 dirty build）与 598 的口径。
