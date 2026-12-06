# 500 FIX-TEST-AGENT-LOGS-1：agent 的测试不再往源码树写运行日志（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：已确认——主管验收 496 时发现的既有缺陷（AGENTS §5「测试不得写源码树」；历史上有 `.vit_history` 泄漏一例，T3 已修）。不在今晚任何卡的文件域内。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 1 小时 / 依赖无。可在下一个 flash 窗口派。
- 背景（主管实测）：`agent/internal/llm/telemetry.go` 把遥测的默认路径定在 `<根或工作目录>/VitApp/Workspace/Logs/agent_llm_telemetry.jsonl`；`agent/internal/agentloop/message_loop.go` 把消息循环调试日志与 prompt 渲染日志放在同一目录。三个环境变量可以改路径：`VIT_AGENT_LLM_TELEMETRY_PATH`、`VIT_AGENT_MESSAGE_LOOP_DEBUG_PATH`、`VIT_AGENT_PROMPT_RENDER_PATH`。测试不设它们就写进源码树：在干净的工作树里跑一次 `go test ./internal/chat ./internal/agentloop`，`VitApp/Workspace/Logs/` 下多出三个文件（565 KB、387 KB、40 MB）。主检出里 `agent_prompt_render.jsonl` 已累积到 1.17 GB（2026-11-25 实测）。
- 目标：
  1. **测试进程的默认路径不落在源树里**：在 Go 测试二进制里、没有设环境变量时，这三个日志默认写到进程专属的临时目录；产品运行时的默认路径不变。落点集中在 `internal/llm/telemetry.go` 的路径解析处做一次（agentloop 的两个路径跟它同目录），不要逐个包加 `TestMain`。判断「是不是测试进程」可用 `flag.Lookup("test.v") != nil`（只有 `go test` 构建的二进制才注册这个标志）。先勘察哪些包的测试会写这三个文件，结果写进自述。
  2. **绊线测试**：新增一例——测试进程里不设环境变量时，解析出的三个路径都在源码树之外；设了环境变量时照环境变量。
  3. **既有用例零改动**：显式把环境变量设到临时文件的既有测试不受影响。
- 文件域：`agent/internal/llm/telemetry.go`（路径解析与它的注释）、`agent/internal/llm/` 下新增的测试文件、`agent/internal/agentloop/message_loop.go`（仅当两个派生路径必须跟着改时）、`coord/runs/FIX-TEST-AGENT-LOGS-1/`。既有测试文件不改。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。
- 验收标准（在 `agent/` 下，**不设任何环境变量**）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/llm ./internal/agentloop` → exit 0（这两个包没有已知的基线告警）
  3. `go test ./internal/llm ./internal/agentloop ./internal/chat -count=1` → exit 0
  4. 跑完之后 `git status --short --ignored -- VitApp/Workspace/Logs` 没有输出（工作树的 `VitApp/Workspace/Logs/` 下没有新文件）；回执里贴出这条命令的输出
  5. 回执不超过 10 行：diff 清单；四条命令与退出码；哪些包的测试会写这三个文件；绊线测试名；自行决定的地方；「零栈」
- 停止条件：必须改既有测试才能通过 → 停下报告；产品运行时的默认路径会因此改变 → 停下报告（本卡不改产品行为）；发现别的运行时状态也被测试写进源码树（列出文件）→ 写进自述，不扩域去修。
- 领取：flash 子代理（legamefix499 产线续任）2026-11-25 18:15 主管派发；worktree `D:/Vit_DAW_wt_pc500` / 分支 `pc500-testlogs`；基线 = main `76b4b12c`。
- 回执：执行侧 `d64de5e4`（分支 pc500-testlogs，一轮完成）：telemetry.go +36（`agentTestProcessLogDir` OnceValue + `DefaultTelemetryPath` 测试分支）、新增绊线 telemetry_default_path_test.go（+104，两例）；message_loop.go 零改动（派生路径跟随）。四门全 0；工作树 VitApp/Workspace/Logs 零新文件。会写三个文件的包（修复前实测）：llm（telemetry）、agentloop（msg_loop+prompt_render）、chat（三个都写）。自行决定：MkdirTemp 失败回落 os.TempDir/pid；绊线以「派生目录+三文件名」覆盖 agentloop 侧（in-package 不能 import 成环）。自述 `coord/runs/FIX-TEST-AGENT-LOGS-1/PROGRESS.md`。
- 验收：**PASS，合入 main `f0951d51`**（2026-11-25 晚窗）。主管复核：读 diff 亲核（只在测试二进制分流，产品默认路径原样未动）；复跑四门（build/vet/test 三包/树净检查）全部 exit 0。绊线覆盖面＝llm 包内以目录断言覆盖 agentloop 派生路径，若未来 agentloop 改为不从该目录派生则绊线探不到——由验收第 4 条（树净检查）兜底，可接受。worktree 已清，分支保留。
