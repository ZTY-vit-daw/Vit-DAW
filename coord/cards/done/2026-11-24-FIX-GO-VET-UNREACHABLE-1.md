# 489 FIX-GO-VET-UNREACHABLE-1：chat 包 go vet 两处 unreachable code（零栈，微卡）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认（主管发卡，卫生清理）。来源：487 验收时查出 `go vet ./internal/chat` 在领取基线就是 exit 1——`agent/internal/chat/semantic_treatment_strategy.go` 1106、1382 行 unreachable code（93df0fcd 于 2026-10-21 引入），不在 487 的文件域，按 AGENTS §11 另开卡。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 20 分钟 / 依赖无（487 已合入，`chat` 包当前无在飞卡）
- 目标：让 `go vet ./internal/chat` exit 0。两处走不到的语句，删掉；**不改变任何运行时行为**。若读代码后认为其中某处其实是有意的写法（例如为了满足某个接口或防御式返回），停下报告，不要自行改写语义。
- 文件域：仅 `agent/internal/chat/semantic_treatment_strategy.go`。工件写 `coord/runs/FIX-GO-VET-UNREACHABLE-1/PROGRESS.md`。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree；与 485、486、488 并行，文件域不相交。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/chat` → exit 0
  3. `go test ./internal/chat -count=1` → exit 0（该包较慢，整包跑一次即可）
  4. 回执不超过 8 行：diff（应只有删行）、三条命令与退出码、对「行为不变」的依据一句话。
- 停止条件：删除会改变行为或语义 → 停下报告；需要动文件域外的文件 → 停下报告。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `govet489` / 分支 `pc489-govet` / worktree `D:/Vit_DAW_wt_pc489`（基线 = 本卡的领取提交）
- 回执：（执行侧 `govet489`）代码 commit `9f12a33e`，工件随后补提交；删 4 行走不到的 return，`planner` 局部变量改 `_` 两处（仅被删语句使用）。`go build`、`go vet ./internal/chat`、`go test ./internal/chat`（129 秒）均 exit 0。
- 验收：**PASS，合入 main `5b0c5270`**（2026-11-24 晚窗）。主管复核：读 diff（仅删行与两处未用变量改写，可达路径未动）；亲跑 `go build ./...`、`go vet`（chat 与 tutorsim）、`go test ./internal/chat`（124 秒）均 exit 0；合并后主检出 `go vet` 两包 exit 0。
