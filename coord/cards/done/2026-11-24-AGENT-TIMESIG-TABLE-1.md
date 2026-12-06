# 490 AGENT-TIMESIG-TABLE-1：把内核拍号表命令接进 agent 工具面（M-2；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 485：用户 2026-11-24 晚窗裁定按小节切换拍号的功能要做，对「现在就发 M-1 和 M-4」答复「可以发卡」。本卡是勘察 [METER-CHANGE-RECON-1](../../runs/METER-CHANGE-RECON-1/REPORT.md) §6 拆卡里的 M-2；内核命令面 485 已合入 `512b3609`。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 依赖 485（已合入）
- 目标：把内核命令 `set_time_signature_table` 接进 agent 工具面。四处都照 `set_time_signature` 的先例加：
  1. `agent/internal/tools/catalog.go`：登记 `set_time_signature_table`（域 `transport`，RiskUndoable，其余旗标与 1253 行的 `set_time_signature` 相同）；参数面在 394 行附近照 `set_time_signature` 的写法加——`entries` 是数组，每项 `{start_bar, numerator, denominator}`，三个都是 JSON 整数。
  2. `agent/internal/harness/harness.go` 9931 行附近：归一化分支。校验 `entries`：非空数组；每项三个整数；`start_bar` 不小于 1、严格递增、首项为 1；分子分母在 1..64。不合法 fail-closed 并写明原因；合法则透传给内核。
  3. `agent/internal/chat/goalrunner_chat.go` 5294 行附近：chat 能力白名单加 `transport.set_time_signature_table`。
  4. `agent/internal/presenter/reply.go` 211 行附近：回执文案（设了几段拍号表、首段拍号）。
- 测试（新增，不改既有用例）：catalog 登记、harness 归一化（合法一例、反例至少四例）、白名单、presenter 文案，各写进所在包既有的测试文件。
- 文件域：`agent/internal/tools/catalog.go`（含测试）、`agent/internal/harness/harness.go`（含测试）、`agent/internal/chat/goalrunner_chat.go`（含测试）、`agent/internal/presenter/reply.go`（含测试）。内核不动；`agent/internal/edu/`、`legamedesign/`、`coursetemplate/` 不动（课程接线归 M-6）；`agent/internal/chat/tutor_sim.go` 不动（491 在改）。工件写 `coord/runs/AGENT-TIMESIG-TABLE-1/`。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree；与 491、492、493 并行，文件域不相交。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/tools ./internal/harness ./internal/chat ./internal/presenter` → exit 0
  3. `go test ./internal/tools ./internal/harness ./internal/presenter -count=1` → exit 0
  4. `go test ./internal/chat -count=1` → exit 0（该包较慢，整包跑一次）
  5. 回执不超过 12 行：diff 文件清单、四条命令与退出码、新增测试名单、边界声明「零栈；经真实 agent 调用内核的行为未验，归 M-5」
- 停止条件：发现内核命令名或参数与 485 卡面不一致 → 停下报告（以 485 为准：命令名 `set_time_signature_table`，参数 `entries: [{start_bar, numerator, denominator}]`，回执带 `time_signatures`）；必须改内核或文件域外的文件 → 停下报告；既有测试必须改动才能通过 → 停下报告，写明哪条、为什么。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `agentsig490` / 分支 `pc490-agentsig` / worktree `D:/Vit_DAW_wt_pc490`（基线 = 本卡的领取提交）
- 回执：（执行侧 `agentsig490`）commit `26dd8d2c`。改动 9 个文件（+392 行）：`tools/catalog.go`（含测试）、`harness/harness.go`（入口校验 `validateTimeSignatureTableEntries` 与 `strictJSONInt`，含测试）、`chat/goalrunner_chat.go`（白名单，新增 `timesig_table_whitelist_test.go`）、`presenter/reply.go`（文案，新增 `reply_test.go`）、run 目录的 PROGRESS。`go build ./...` exit 0；`go vet` 四包 exit 1——唯一诊断是 `internal/harness/shm_windows.go:45:32 possible misuse of unsafe.Pointer`，属基线既有（执行侧在基线上复跑同报）；`go test` tools / harness / presenter 与 chat 整包（2 分 9 秒）均 exit 0。新增测试 4 组。零栈。
- 验收：**PASS（带偏差），合入 main `d18a431c`**（2026-11-24 晚窗）。主管复核：读 catalog、harness、白名单、presenter 的 diff——入口校验与内核 `parseTablePayload` 同口径，没有替内核放宽或收紧，整拍派生规则留给内核；复跑 `go build`、`go vet`、`go test`（tools、harness、presenter 与 chat 整包 122 秒），结果与回执一致；在 main 上（合入前）单跑 `go vet ./internal/harness` 得到同一条诊断，确认是基线既有。**偏差**：验收标准第 2 条（`go vet` 四包 exit 0）未达成，原因是 `shm_windows.go` 第 45 行把 `MapViewOfFile` 返回的地址转成指针去读共享内存——内存映射地址不是 Go 堆对象，属 `go vet` 认不出的良性写法，数据在解除映射前已拷走；该文件 8 月 27 日后未改，不在本卡文件域，未动，另记微卡候选（低优先）。worktree 已在合入后移除（链接检查 0 处、状态干净）。经真实 agent 调用内核的行为未验，归 M-5。
