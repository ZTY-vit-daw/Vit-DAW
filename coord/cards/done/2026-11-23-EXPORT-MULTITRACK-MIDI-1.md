# 480 EXPORT-MULTITRACK-MIDI-1：多轨 MIDI 导出工具（agent-local，零内核改动）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗授权派发作曲线开发卡（见 479 卡面）。本卡对应 `coord/runs/COMPOSITION-CANARY-RECON-1/REPORT.md`「最小新增开发」第 2 项与 canary 第 8 步硬挡点：多轨 MIDI 导出在 agent 工具面与内核命令面均不存在。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5–2 小时 / 无依赖（与 478/479/481、476 文件域不相交）
- 目标：新增 agent 工具 `export_midi`（别名 `midi.export`）：把当前工程里指定的 MIDI 轨 / clip 导出为 **format 1 多轨 SMF**（.mid），带轨道名、clip 偏移、速度与拍号；全部在 agent 侧用既有只读命令拼装，**不改内核**。
- 文件域（仅此四处）：
  - 新建包 `agent/internal/midiexport/`（SMF 编码与轨道装配，纯 Go，标准库）；
  - 新建 `agent/internal/harness/midi_export.go`（工具实现：取数、装配、落盘、回执）；
  - `agent/internal/harness/harness.go`：**只加一处** `export_midi` 分派（紧邻 score draft 分派，`harness.go:2950-2977` 一带）；
  - `agent/internal/tools/catalog.go`：参数面一行 + spec 一行（对齐 `save_score_draft` / `start_render` 的写法）。
- 并行与资源：worktree `D:/Vit_DAW_wt_pc480`、分支 `pc480-midiexport`；不启栈、零 LLM；不碰 `agent/internal/llm/`（481 的域）。
- 验收标准：
  1. 工具参数面：`project` 范围内的 MIDI 轨选择（全部，或 `track_ids`）、`file_path`（必填）、可选 `ppq`（缺省 480，与 `harness/score_draft_bridge.go:58` 一致）。回执含：文件路径、字节数、轨道数、每轨音符数、速度与拍号来源；失败分类明确（无 MIDI 轨 / 路径不可写 / 取数失败），fail-closed，不写半截文件（先写临时文件再改名）。
  2. 取数只用既有只读命令：`get_project_state`（轨与 clip 元数据、速度、拍号）、`get_midi_clip_notes` / `get_midi_clip_data`（音符）；clip 在轨上的偏移须计入绝对拍位；多 clip 同轨按时间合并。
  3. 风险等级与路径策略**对齐 `start_render`**（同样把文件写到指定路径）；不得绕过既有工具策略，不得把导出记成工程变更（`MutatesProject=false`）。在回执写明所对齐的先例与行号。
  4. 单元测试（写 `tempfile`）：三轨两 clip 的夹具导出后，用仓库既有的 MIDI 解析面（`ParseMidi` 一类，443 的 `material_score` 用的同一份）读回，断言轨道数、每轨音符的音高 / 起始拍 / 时值、速度、拍号、PPQ；单轨退化正确；空轨不导出；同一输入两次导出字节一致（确定性）；format 1 头正确。
  5. 命令与期望：`cd agent && go build ./...` exit 0；`go test ./internal/midiexport/ ./internal/harness/ ./internal/tools/` exit 0（既有用例不回退）。
  6. 在 `pc480-midiexport` 上形成 commit（消息含卡 ID 480），**不合入 main、不 push**。
- 停止条件：仓库没有可复用的 MIDI 解析面可用于读回验证 → 停下上报（不要自写两套编解码互证）；工具策略要求新增风险类别或改 `toolpolicy` → 停下上报；需要改内核 → 停下上报。
- 领取：2026-11-23 晚窗 / 领取时本地 main `c5cec297`（origin 未同步：main 领先约 195，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `midiexp480` / 分支 `pc480-midiexport` / worktree `D:/Vit_DAW_wt_pc480`
- 回执：flash-worker `midiexp480`，2026-11-23 晚窗；零栈、零 LLM（内核面走 fakeKernelClient 脚本回执）。分支 `pc480-midiexport` 一提交 `5fd034f8`：新包 `agent/internal/midiexport/`（`midiexport.go` 388 行 + 测试 275 行）、`agent/internal/harness/midi_export.go`（285 行 + 测试 485 行）；既有文件仅 `harness.go` +6（一处分派，紧邻 save_score_draft）与 `catalog.go` +3（参数提示一处 + spec 一行）。对齐先例：风险等级与确认面对齐 `start_render`（`catalog.go:1423`，RiskConfirm + confirm；toolpolicy 无特殊处理）；MutatesProject=false；clip 秒→拍换算基线沿 `edu/command.go`（tempo_setting_count≠1 时以 tempo_basis_unavailable 拒导）；MIDI clip 判定沿 `edu_jam_chat.go:1009`；PPQ 480。读回验证用既有解析面 `tutorsim.ParseMidi` 与 `genctx.ParseSMF`（未自写第二套编解码）；测试 12 个用例（fail-closed 表含 10 个子场景）。落盘走 `midiexport.WriteFileAtomic`（临时文件再改名）。子代理用量：约 506 万 token / 92 次工具调用 / 1086 秒。
- 验收：**PASS 合入 main**，GLM-5.4 主管 2026-11-23。主管复核：改动范围仅六文件；`harness.go` 与 `catalog.go` 的 9 行改动逐行读过；主管复跑 `go build ./...` 0、`go test ./internal/midiexport/ ./internal/harness/ ./internal/tools/ -count=1` 三包 ok。未做边界：零真栈——工具在真实内核上的端到端导出未验（随 canary 真栈腿验证）；`go vet` 对域外既有文件 `shm_windows.go:45` 的告警未动。产品入口的 `VitAgent.exe` 未随本次合入重建（手测窗放行记录的被测哈希不变）。
