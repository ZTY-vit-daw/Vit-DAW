# 487 TUTORSIM-TIMESIG-1：material_score 回读带出拍号表（Go 侧，零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——与 485、486 同一授权（用户 2026-11-24 晚窗：按小节切换拍号的功能要做；对「现在就发 M-1 和 M-4」答复「可以发卡」）。本卡是 M-4「谱面卡按小节画线」的 Go 侧那一半：486 R1 停止报告查出 `tutorsim.ParseMidi` 不解析 0x58，`GET /agent/tutor/material_score` 的响应里没有拍号，网页端一律按 4/4 画小节线——连单拍号的 2/4、3/4、5/4 谱例都画错。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 依赖无；与 485（`VitApp/`）、486（`agent/webui/`）并行，文件域不相交
- 目标：
  1. **`ParseMidi` 记录时间签名。** `agent/internal/tutorsim/midi.go`：`MidiDocument` 增 `TimeSignatures []MidiTimeSig`，每项 `{Start float64; Numerator int; Denominator int}`；`Start` 是拍数（tick ÷ division），按升序。规则：首个事件不在 tick 0 → 前面按 4/4 补一项；没有 0x58 → 单项 `{0, 4, 4}`；同一位置重复出现相同值合并为一项；同一位置两个不同值、或 format 1 下多轨的拍号序列不一致 → 返回错误（fail-closed），错误信息写明位置与两边的值；分子、分母不在 1..64 → 返回错误。`MidiNote`、`MidiSummary`、`SummarizeMidi` 与 `Notes` 的既有行为和字段不变。
  2. **响应带出拍号表。** `GET /agent/tutor/material_score`（`agent/internal/chat/tutor_sim.go` 的 `tutorSimMaterialScoreResponse` 与 `handleTutorMaterialScore`）增 `time_signatures`：数组，每项 `{"start_beat": number, "numerator": int, "denominator": int}`，与 486 卡面冻结的线格式一致；解析成功时必有且非空。其余字段不变。
  3. **测试（新增，不改既有测试）。**
     - `tutorsim` 包：三段拍号（2/4@tick 0、3/4@960、2/4@2400，PPQ 480）→ `[{0,2,4},{2,3,4},{5,2,4}]`；没有 0x58 → `[{0,4,4}]`；首个事件不在 0 → 前置 4/4；同值重复合并；同位置不同值 → 错误；format 1 多轨不一致 → 错误；分子 0 → 错误。SMF 字节在测试里构造，沿用该包既有测试的构造写法。
     - `chat` 包：`handleTutorMaterialScore` 的响应含 `time_signatures` 且内容正确。沿用该 handler 既有测试的夹具与写法；若它没有既有测试，按 `tutor_sim_test.go` 里 `load_material` 测试的写法新建。
- 文件域：`agent/internal/tutorsim/midi.go`（含测试）、`agent/internal/chat/tutor_sim.go`（仅 `tutorSimMaterialScoreResponse` 与 `handleTutorMaterialScore` 的装配处，含测试）。网页端与内核不动。工件写 `coord/runs/TUTORSIM-TIMESIG-1/`。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree；Go 模块缓存在本机（先例卡均直接 `go build` / `go test`）。
- 验收标准（主管复跑，在 `agent/` 下）：
  1. `go build ./...` → exit 0
  2. `go vet ./internal/tutorsim ./internal/chat` → exit 0
  3. `go test ./internal/tutorsim -count=1` → exit 0
  4. `go test ./internal/chat -count=1` → exit 0（既有测试不回退；该包较慢，整包跑一次）
  5. 回执不超过 15 行：diff 文件清单、四条命令与退出码、新增测试名单、边界声明「零栈；真实栈上的 material_score 响应未验，随 M-5 或手测窗」
- 停止条件：必须改网页端或内核才能完成 → 停下报告；既有测试必须改动才能通过 → 停下报告，写明哪条、为什么；`ParseMidi` 的其他调用方因新增字段受影响 → 停下报告是哪一个、怎么受影响。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `gomiditsig487` / 分支 `pc487-tutortimesig` / worktree `D:/Vit_DAW_wt_pc487`（基线 = 本卡的领取提交）
- 回执：（执行侧 `gomiditsig487`）commit `0e8e047a`；`agent/internal/tutorsim/midi.go`（`ParseMidi` 记录 0x58，`MidiDocument.TimeSignatures`；新增 `midi_timesig_test.go`）、`agent/internal/chat/tutor_sim.go`（响应增 `time_signatures`；`tutor_sim_test.go` 追加 1 例）。新增测试 9 个。`go build ./...` exit 0；`go vet ./internal/tutorsim` exit 0；`go vet ./internal/chat` exit 1（领取基线即如此：`semantic_treatment_strategy.go` 1106、1382 行 unreachable code，域外未动）；`go test ./internal/tutorsim`、`./internal/chat` 均 exit 0。零栈。
- 验收：**PASS（带偏差），合入 main `f4eca4f7`**（2026-11-24 晚窗）。主管复核：亲跑 go build、go vet、go test（tutorsim、chat 整包 127 秒），结果与回执一致；读 diff——线格式 `{start_beat, numerator, denominator}` 与 486 冻结的一致，0x58 的分母换算 `1 << dd` 正确，同位置冲突与多轨不一致 fail-closed，没有 0x58 时给单项 4/4。**偏差**：验收标准第 2 条（`go vet` 两包 exit 0）未达成，原因是基线既有的两处 unreachable code，不在本卡文件域——另开清理卡。真实栈上的 material_score 响应未验，随 M-5 或手测窗。
