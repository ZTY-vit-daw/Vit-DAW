# 481 LLM-SAMPLING-CONFIG-1：采样参数配置面（两处温度可配 + 实际值入遥测）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗授权派发作曲线开发卡（见 479 卡面）。本卡对应摘要 §14.1「采样参数两处硬编码」与 §14.5 Q10「两处温度开配置面 + 实际值记入 run 工件」；事实依据 `coord/runs/COMPOSITION-CANARY-RECON-1/REPORT.md` 第 11 行（`agent/internal/llm/client.go:421` 恒写 0.2、`:462` 恒写 0.0，`reasoning_effort` 全包零命中）。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1 小时 / 无依赖（与 478/479/480、476 文件域不相交）
- 目标：让两处 temperature 可通过环境变量配置（缺省值等于现值，行为不变），可选透传 `reasoning_effort`，并把**每次请求实际使用的采样参数**写进遥测，供 canary 对齐与复现。
- 文件域（仅此一处）：`agent/internal/llm/` 下的 `client.go`、`telemetry.go` 及其测试文件；如配置读取已有既定入口（如 `config` 包的显式环境变量覆盖 `applyExplicitEnvOverrides`），只在 `llm` 包内读取，不改其他包。**不得改 `harness`、`tools`**（480 的域）。
- 并行与资源：worktree `D:/Vit_DAW_wt_pc481`、分支 `pc481-samplingcfg`；不启栈、零真实 LLM 调用（测试用假客户端 / 本地 httptest）。
- 验收标准：
  1. 环境变量（命名沿用仓库既有前缀与风格，先在 `agent/README.md` 与 `llm` 包内查先例）分别覆盖 `requestBody`（现 0.2）与 `visionRequestBody`（现 0.0）的 temperature；可选 `reasoning_effort`：未设置时请求体**与现在逐字节一致**；设置了才加入字段。
  2. 非法值处理 fail-closed 且可诊断：解析失败或越界（temperature 不在 [0, 2]）时不得静默回退——启动或首次请求时给出明确错误日志并保持缺省，同时在遥测里记 `sampling_config_error`；具体选「报错拒启」还是「报错用缺省」须在回执写明理由（倾向后者：不阻断产品，但实验记录必须能看出没生效）。
  3. 遥测：每条请求遥测记录新增实际生效的 `temperature`、`reasoning_effort`（未设置为 null）、以及来源标记（default / env）。字段名与 `telemetry.go` 既有风格一致；旧记录缺这些字段时的读法不受影响。
  4. 测试：环境变量缺省时请求体与改动前逐字节一致（回归，对 responses 与 chat 两种形态都测）；覆盖生效；非法值的三种情形（非数字 / 越界 / 空串）；`reasoning_effort` 设置与未设置；遥测字段齐备。全部不触网。
  5. 命令与期望：`cd agent && go build ./...` exit 0；`go test ./internal/llm/` exit 0；`go vet ./internal/llm/` exit 0。
  6. 在 `pc481-samplingcfg` 上形成 commit（消息含卡 ID 481），**不合入 main、不 push**。
- 停止条件：两处请求体之外还有别的硬编码采样参数且本卡域内改不动 → 记录上报；遥测 schema 有消费者依赖严格字段集、加字段会破坏它 → 停下上报；需要改 `llm` 包之外的文件 → 停下上报。
- 领取：2026-11-23 晚窗 / 领取时本地 main `c5cec297`（origin 未同步：main 领先约 195，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `sampling481` / 分支 `pc481-samplingcfg` / worktree `D:/Vit_DAW_wt_pc481`
- 回执：flash-worker `sampling481`，2026-11-23 晚窗；零栈、零真实 LLM 调用。分支 `pc481-samplingcfg` 一提交 `0c5f55ab`：`agent/internal/llm/client.go`（+172）、`telemetry.go`（+20/−9）、新测试 `client_sampling_test.go`（627 行）。环境变量：`VIT_AGENT_LLM_TEMPERATURE`（text，缺省 0.2）、`VIT_AGENT_LLM_VISION_TEMPERATURE`（vision，缺省 0.0）、`VIT_AGENT_LLM_REASONING_EFFORT`（可选透传；设了但为空视为非法）。非法值处理选「报错用缺省」（与同包 M3-LLM-TIMEOUT-ADAPT-1 策略一致），遥测记 `sampling_config_error` 与 `temperature_source=default`。遥测新增字段：`temperature`、`temperature_source`、`reasoning_effort`（未设置为显式 null）、`reasoning_effort_source`、`sampling_config_error`（omitempty）；schema 仍为 v1。测试新增 5 个顶层测试 / 28 个用例（本地 httptest），含请求体逐字节回归（改动前捕获、改动后仍过）。子代理用量：约 302 万 token / 70 次工具调用 / 723 秒。
- 验收：**PASS 合入 main**，GLM-5.4 主管 2026-11-23。主管复跑：`go build ./...` 0、`go test ./internal/llm/` ok、`go vet ./internal/llm/` 0；改动仅 `agent/internal/llm/` 三文件。未做边界：未在真实栈上端到端验证环境变量生效（随 canary 真栈腿验证）。
