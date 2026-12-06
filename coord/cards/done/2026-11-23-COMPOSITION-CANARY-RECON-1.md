# 475 COMPOSITION-CANARY-RECON-1：作曲摘要 §9 缺口表对码核实与 canary 最小集（零栈只读勘察）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗确认 `coord/transfer/2026-11-22-composition-agent-discussion-summary.md` 为作曲内容最终摘要，并提问「是否需要额外开发、是否插入进度」。主管裁定：先只读核实缺口，不插展演关键路径（展演内容 = 模拟课乐局，其中作曲的是学生、agent 是导师；论文已移出本线）；canary 本体待 DG2 旅程装置落地后另发卡（与 J5 学生谱闭环同面）。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P2（与展演线并行） / 零栈只读约 1 小时 / 无依赖
- 目标：把摘要 §9「当前缺口与 v0 最小集」表逐行对到实际代码，给出「证实 / 部分 / 证伪」判定与 `file:line` 锚点；并把 §9 的 canary（agent 写 8–16 小节 2–3 轨 → 读回 → 保存重开 → 导出多轨 MIDI → 渲染 → 核对 3 个 plan hooks）拆成逐步清单，标注每步「现有工具可直接做 / 被哪个缺口挡住」。摘要 §11 明言「引用仓库状态时以实际代码为准」。
- 文件域：全仓只读；**唯一可写** = `coord/runs/COMPOSITION-CANARY-RECON-1/`。
- 并行与资源：不启栈、不跑烟测、零 LLM；与 474/476/477 文件域不相交。
- 验收标准：`coord/runs/COMPOSITION-CANARY-RECON-1/REPORT.md` 三节——
  1. **缺口核实表**（每行：能力｜摘要原话｜实际｜锚点｜判定）：
     - `get_midi_clip_notes` 的范围 / 上限 / 摘要能力；`apply_midi_note_patch` 的区域、保护范围、diff、回读、事务与幂等；
     - 多轨 MIDI 导出是否存在（agent 工具面 + 内核命令面）；`render.start` 的 agent 侧形态与「渲染→分析→比较」现状；
     - 作曲计划工件是否存在；`vit.project_intent.v0` 实际承载的内容；`legame.json` 是否有 method 策略挂点；
     - LLM 采样：temperature 是否硬编码 0.2、有无 reasoning_effort；`agent/internal/contextruntime/context.go` 的 MIDI 摘要；
     - `agent/internal/scoredrafts` 的 schema / 上限 / fork 语义（能否承载计划工件）；
     - 谱面工作台模型与推导规则里**今天已可计算**的符号事实（音域、密度、重复、声部等）；
     - CC/MPE：内核 `VitApp/Source/Service/MidiService.cpp` 的 `MidiList` 与 IPC 暴露。
  2. **canary 步骤清单**：逐步列工具调用与前置，标 as-is / blocked-by（缺口名）；末尾给「让 canary 跑起来所需的最小新增开发」并排序。
  3. **未核实项**：显式列出。
  锚点必须真实、可核对；聊天回执 ≤15 行。
- 停止条件：只读卡——不改任何文件（报告目录除外）；不替用户做论文或产品裁定；摘要前提被代码推翻时只记录。
- 领取：2026-11-23 晚窗 / 领取时本地 main `a5dae8db`（origin 未同步：main 领先 188，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `canaryrecon475` / 无分支（主检出只读）/ 无 worktree
- 回执：flash-worker `canaryrecon475`，2026-11-23 18:50；只读，零栈零 LLM。报告 `coord/runs/COMPOSITION-CANARY-RECON-1/REPORT.md`（三节）。§9 主表 12 行：证实 7 / 部分 4 / 未核实（流程项）1 / 证伪 0；§14.1 五项「已有能力」锚点全部证实（preset 行号 ±2 记正）。一处事实修正：`apply_midi_note_patch` 内核 reply 自带 patch 后全量回读（`MidiService.cpp:1681`），缺口收窄为无 protected scope、agent 无独立二次核对、无幂等键。canary 11 步中 7 步现有工具可直接做；硬挡 2 处 = 多轨 MIDI 导出（agent 与内核两侧均无）、plan 工件与 hooks 核对。子代理用量：约 352 万 token / 73 次工具调用 / 557 秒。
- 验收：**PASS（勘察交付）**，GLM-5.4 主管 2026-11-23。抽查 5 处锚点全部对上（`MidiService.cpp:1681`、`client.go:421/462`、catalog 与 CommandDispatcher 零 `export_midi`、`catalog.go:592-593`、agent 零 `composition_plan`）。后续：最小新增开发三项转卡（多轨 MIDI 导出 / 作曲计划工件与 hooks 核对面 / 采样配置面），排序见 POOL-INDEX。
