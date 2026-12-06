# 517 LESSON-SOFTREVIEW-1（课程线 A-4）：软条件评议的 LLM 缝（零栈 + 假 LLM 测试）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——503 拆卡 A-4；511 已落接口声明与 pending 记录（契约 §4.4），本卡做实现。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P2 / 零栈约 2 小时 / 依赖 511（已合入）。
- 目标：
  1. `SoftReviewer` 实现（放 `agent/internal/lessonrun` 内或其新文件 `softreview.go`，与 511 同包——**先确认 511 线无在飞卡再开工**）：程序事实（lessonjudge StepResult 的 Fact 行+程序统计）+ 学生说明 → LLM；回执 SoftReviewVerdict{Pass *bool（可空=无法判定）, Comment, Reasons}。
  2. 红线（清单 A7）：评议**只记录**（T13 已保「不驱动迁移」）；「继续」永远可用；**LLM 输入无音频**（请求体只含文本事实）；评议原文按 review_id 另存可取、摘要不含其文字。
  3. LLM 调用走既有 llm 客户端缝（chat 侧先例）；A14 分账：本腿的 LLM 用量进独立计量（遥测已有 per-conversation 记录，测试断言评议轮产生用量行）。
  4. 测试（假 LLM）：回「不过」时记录落 soft_reviews、继续仍可用；回畸形 JSON 时 fail-honest（Pass=nil+原因）不崩；输入组装断言（无音频字段）。
- 文件域：`agent/internal/lessonrun/`（softreview 实现+测试）、必要时 `chat/server.go` 一行装配、`coord/runs/LESSON-SOFTREVIEW-1/`。
- 验收标准：`go build ./...`、`go vet ./internal/lessonrun`、`go test ./internal/lessonrun -count=1` 全 exit 0；回执 ≤12 行（实现位置、四红线各一行测试名、假 LLM 两态结果、自行决定点）。
- 停止条件：llm 客户端缝不支撑无会话上下文的独立调用 → 停下报告可选缝；与 511 的 pending 记录形状不合 → 停下报告。
- 领取：flash 子代理 `softrev517`；worktree `D:/Vit_DAW_wt_pc517` / 分支 `pc517-softreview`。
- 回执：执行侧自提交 fabb2432：softreview.go+7 测；四红线各一测；假 LLM 两态+用量行；装配一行避让 516 域（点已记）。
- 验收：**PASS，合入 main `dfe170a6`**（2026-11-25 晚窗）。主管复跑三命令全 0；Pass *bool additive 采纳；装配点随 516。
