# 597 CHAT-BLACKBOARD-FASTPATH-1：收窄「工程黑板状态」兜底快路径，避免长任务指令被截

- 发卡：lead（2026-12-02，全面修补轮）
- 依据：[596 取证报告](../runs/596-CHAT-DEFECTS-FORENSICS-1/REPORT.md) §1.5 修法 1；用户 2026-12-02 20:3x 授权「不需要拍板就可以继续修的任务直接新派」。
- 派发确认：已确认（同上授权）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P1 / 0.5 天 / 无。**只改 `agent/internal/agentloop`，与 566-A 的 `chat/server.go` 不重叠。**
- owner：`chatfix597`（新线；worktree `D:/Vit_DAW_wt_chatfix597`，分支 `pc-repair-chat597`）。

## 背景

582 run 1 的作曲任务消息含「把这八小节写进**当前工程**」「**完成后**回报」，命中 `messageLoopProjectBlackboardStatusRequest` 的兜底分支（`project_blackboard_report.go:51-58`：`hasScope=工程` && `hasStatus=完成`），整轮被确定性模板消费并以 `completed` 收尾，未调用 LLM。兜底是纯词袋：不查句长、不查是否任务指令、不要求状态词处于问句结构。

## 目标

在兜底分支加两道闸（**显式报告短语仍在 `:43-50` 先返回 true，不受影响**）：

1. **文本长度闸**：`len([]rune(text)) > 60` → false。状态问句通常短；582 的 brief 700+ 字。
2. **任务动作词闸**：命中 `写进|写入|创建|新建|生成|作曲|写旋律|音符|MIDI|片段|小节|节拍|导出` 任一 → false，除非同时命中 `messageLoopExplicitProjectBlackboardReport`（`:79-85`）的显式报告短语（白名单优先）。
3. 保持既有正例、开放诊断 / 自然混音 / 声学观察 / clip fade 等排除项语义不变；不增删 fastpath 注册项（`DefaultEntryNames` 契约不动）。

## 文件域

- `agent/internal/agentloop/project_blackboard_report.go`
- `agent/internal/agentloop/message_loop_test.go`
- 不改 `chat/`、不改内核、不改其他 fastpath。

## 自动门

- 先红后绿：把 582 run 1 的 `original_intent` 原文（`coord/runs/582-THESIS-CH3-COMPOSE-AB-1/arm-a/run_20261202_180832/chat-response.json:7`）**逐字**作为负例，断言 `messageLoopProjectBlackboardStatusRequest(text) == false`；如可行，再加一条 loop 级断言证明会进入模型路径（沿用既有测试装置，不新造重装置）。
- 正例防误伤：既有「现在混音进展到哪个阶段了，给我一个工程状态汇报」仍 true；另补一条 70+ 字但含显式「工程状态汇报」的文本仍 true。
- `go build ./...`；`go test ./internal/agentloop -count=1`；`go vet -unsafeptr=false ./internal/agentloop`。
- 不弱化任何既有断言；若既有正例必须改才过 → 停手上报。

## 停止条件

- 需要改 `chat/` 或内核；或长状态问句无显式短语也应 true（口径冲突，停下上报）；或既有测试必须弱化才过。

## 端测边界

零栈 Go 单测；真实 LLM 轮不在本卡。修后按 596 建议在下一真栈窗复跑一条「长任务指令含工程+完成」样本（可并入 12/4 后真栈窗，不单独占栈）。

## 领取 / 回执 / 验收

- 领取：2026-12-02 20:26（UTC+8）/ origin/main `9c0be3359` / owner `chatfix597`（DeepSeek Harness 执行子代理，PC）/ 分支 `pc-repair-chat597` / worktree `D:/Vit_DAW_wt_chatfix597` / 领取提交：本分支首个 `coord(597)` commit。
- 回执（2026-12-02 20:3x，chatfix597）：实现 commit `7f53ad59e`（分支 `pc-repair-chat597`，基线 `9c0be3359`；claim commit `f1d956145`）。红→绿：定向测试修前 exit 1（`red-test.log`）、修后 exit 0（`green-targeted-test.log`）；`go build ./...` exit 0；`go test ./internal/agentloop -count=1` exit 0（ok 5.189s）；`go vet -unsafeptr=false ./internal/agentloop` exit 0。证据：`coord/runs/597-CHAT-BLACKBOARD-FASTPATH-1/`（README、red-test、commands、绿三日志；582 run 1 原文逐字入测试）。端测边界：零栈 Go 单测；真实 LLM/真栈 chat 轮不在本卡，按卡面留待下一真栈窗复跑。未做/风险：未动 `r.complete` 终局语义、未改 `chat/`/内核/注册面；模糊兜底面收窄后更多问句会走 LLM（慢/贵）。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-597-CHAT-BLACKBOARD-FASTPATH-1-pass.md](../../rulings/2026-12-02-597-CHAT-BLACKBOARD-FASTPATH-1-pass.md)。
- 独立门禁：`go build ./...` 0；`go test ./internal/agentloop -count=1` 0（5.192s）；`go vet -unsafeptr=false ./internal/agentloop` 0；记录 `coord/runs/597-CHAT-BLACKBOARD-FASTPATH-1/LEAD-GATE.md`。
- 合入：fix `f28b83a95` + claim `fb207e15e` / done `be2e503b9` / 证据归一 `83692d4e9`（main）。
- 边界：收窄后更多模糊/长问句走 LLM（接受）；真栈 LLM 轮复跑留下一栈窗；未动终局语义/注册面/空工程回落。
