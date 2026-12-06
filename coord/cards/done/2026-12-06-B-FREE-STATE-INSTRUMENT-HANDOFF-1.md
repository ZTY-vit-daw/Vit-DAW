# 2026-12-06 B FREE-STATE-INSTRUMENT-HANDOFF-1：自由态音源替换 handoff（封包版）

- 发卡：lead（用户 2026-12-06 裁定：C 完整动作族留重做；封包版按 B+D 做）
- owner：`exec-handoff1206`
- 基线：main `408829064`；worktree `D:/Vit_DAW_wt_pc524` / branch `pc-free-state-handoff-1206`
- 依据：free-state 默认方向（2026-10-04/10-11），但 C 的 FS6–FS8 动作族不在封包版实现；B 是过渡 handoff，不把 `preset.*` 塞进中性观察面。

## 现象与根因

乐局 s4「帮我把鼓点音色改成808」被 free-state 判成 `minimal_audio_closure`；free-state 决策面只有 `ccb.* + plugin.get_parameters + automation.*`，没有音源工具，模型在 FS6/FS7 门口返回 `capability_blocked`。不是 authority 档位问题；是 free-state 工具面与普通 `preset.*` 面之间没有 handoff。

## 目标（B）

在 free-state **FS6 目标确认之后**，当目标是已有乐器的轨、用户目标属于“音源/音色/预设替换”时：

1. free-state 返回 `status=handoff`（不是终态 `capability_blocked`），携带：
   - `target_ref`（track id/name）
   - `evidence_refs`（已取得的 CCB 观察/目标证据）
   - `required_capability = "instrument_preset"`（v1 唯一值）
   - `reason` / `original_intent`
2. chat host 在同一用户回合内**重新进入普通 capability-pack loop**（`disable_free_state_reasoning=true`，带 handoff 目标/证据），由普通 chat 的 `preset.*` 面执行 `preset.list/current/load`。
3. 用户只看到一条最终回复（实际执行结果/确认），不显示“能力边界”。
4. handoff 只做一次；普通 loop 失败/仍无工具时如实报错，不无限重入。
5. 普通 loop 保留 lesson 上下文、authority、确认链；不重新问“哪条轨”。
6. 窄兜底：free-state 仍返回 `capability_blocked` 时，若 `loop` 已有 target 且原始意图命中窄音源/音色词表（换音色/换音源/预设/808/909/鼓组/soundfont/preset/instrument），服务端把它转成 handoff；不命中则保持原边界。不得把“把鼓调亮/加压缩”误转。

## 非目标

- 不实现 C 的 FS6–FS8 `instrument_source` 动作族；不改 `experiment`/dB 模型。
- 不把 `preset.*` / `instrument.*` 加入 free-state neutral 决策面。
- 不改 `design.v2`、answer 返听、DAW UI、installer。
- 不改普通 chat 的 `preset.*` 语义（本日 `FIX-PRESET-FACE-JUICY-SF-1` 已修）。
- D（工程窗 authority 开关）另卡，不在本卡。

## 契约

- `agentloop.FreeStateDecision` 新增：
  - `Status = "handoff"`
  - `Handoff *FreeStateHandoff`：`{target_ref, evidence_refs, required_capability, reason}`
- 校验：handoff 必须有 target_ref + required_capability；`required_capability` v1 只认 `instrument_preset`；handoff 不得带 tool_calls / mutation；只在 FS6+ 允许（FS0–FS5 只能继续观察或带候选边界）。
- 终态集合加入 `handoff`；持久化 loop 状态 `handoff`，不再 active；新用户消息开新 loop。
- 提示词：neutral family prompt 增加 handoff 形状与一条规则——目标已确认且是“音源/预设替换”时返回 handoff，不返回 capability_blocked；仍不暴露任何音色工具。
- 普通 loop 的 handoff 上下文：`free_state_handoff`（loop_id/target_ref/evidence_refs/required_capability/original_intent）+ `disable_free_state_reasoning=true` + `free_state_handoff_used=true`；prompt 增加一句“目标已由自由态定位，直接用 preset.list {track_id} 查/换，不要重复问目标”。

## 宿主重入

- 在 `runAgentLoopChat` 记录 free-state decision 之后、settled boundary 响应之前检测 handoff（含窄兜底转换）。
- 把 free-state loop 标 terminal/handoff，构造 handoffContext，调用现有 `messageLoop.Start`（或等价普通 loop 入口）跑同一 userText。
- 普通 loop 的 `agentLoopToolContext` 因“音色”意图命中 `instrument_preset`，包含 `preset.*`。
- 返回普通 loop 的 response，并把 `workflow_data.free_state_handoff` 回执（from_loop_id/target_ref/required_capability）合并进去；不要同时返回 free-state 边界。
- 复用同一 conversation；goal/run 生命周期按现有 continuation/新 goal 机制处理；若必须深改 goal/run 才能重入，先报停止条件。
- 若 handoff target 为空/空轨：普通 loop 的 `preset.list` 会返回 `no_instrument + tracks_with_instruments`；把该候选面返回给用户，不伪造执行。

## 文件域

- `agent/internal/agentloop/free_state_reasoning.go`（decision 类型/校验/终态）
- `agent/internal/agentloop/ccb_model_prompt.go`（handoff 形状/规则；neutral 面不加工具）
- `agent/internal/agentloop/message_loop.go`（handoff 状态处理，如需）
- `agent/internal/chat/free_state_reasoning_loop.go`（loop 持久化/终态/窄兜底）
- `agent/internal/chat/goalrunner_chat.go`（重入普通 loop、handoffContext、响应合并）
- 对应零栈测试；不改 webui/kernel。

## 验收

- `go build ./...` 0；`go test ./...` 0。
- 零栈：
  - handoff decision 通过校验；FS0–FS5 不允许 handoff；handoff 无 tool_calls/mutation。
  - 重入后普通 toolContext 含 `preset.*`；fake model 调 `preset.list/load`；最终 response 成功；无边界文案。
  - 窄兜底：capability_blocked + target + “换808” → handoff；capability_blocked + “把鼓调亮” → 原边界（不转）。
  - 只重入一次；普通 loop 失败时如实报错；旧 free-state/automation 提案零回归。
- 真栈（lead/用户）：乐局 s4「帮我把鼓点音色改成808」→ 无 capability boundary，实际走 `preset.*` 换到 128/25，回读一致；「把鼓调亮一点」仍走 free-state/automation。
- 回执 ≤15 行；证据 `coord/runs/B-FREE-STATE-INSTRUMENT-HANDOFF-1/`。

## 停止条件

- 重入必须深改 goal/run 生命周期或现有 continuation 机制，卡面文件域外 → 停，带证据。
- `disable_free_state_reasoning` 无法阻止再次进入 free-state → 停。
- handoff 目标/lesson 上下文无法跨重入保留 → 停。
- 需要实现 C 的 FS7/FS8 动作族或改 `experiment` → 越界，停。
- 需要改 webui/kernel/design.v2 → 另卡，停。

## 执行回执（2026-12-06）

- 分支 `pc-free-state-handoff-1206` commit `59c2357d4`；main merge `22653142c`。
- 契约：`status=handoff` + `FreeStateHandoff{target_ref,evidence_refs,required_capability=instrument_preset,reason}`；校验 target/v1 capability、禁 tool_calls/semantic_action/proposal、仅 FS6+；loop 持久化 handoff 终态；neutral prompt 仅 FS6+ 增形状/规则，未加 `preset.*` 工具。
- 宿主：`runAgentLoopChat` 记录 decision 后检测 handoff/窄兜底（target + 窄音源词表；`把鼓调亮`/`加压缩` 不转），标 loop terminal，构造 `free_state_handoff` + `disable_free_state_reasoning=true` 同回合重入普通 `messageLoop.Start`（新 goal、同 conversation、lesson/authority/确认链保留），普通 toolContext 强制含 `preset.*`，只重入一次，失败如实报；返回普通 response + `workflow_data.free_state_handoff` 回执。
- 门禁：`go build ./...` 0；`go test ./...` 0；`go vet ./internal/agentloop ./internal/chat` 0；`-run Handoff` 0。
- 未做/待真栈：乐局 s4「帮我把鼓点音色改成808」无 boundary、走 `preset.*` 换 128/25 并回读一致（`preset.load` RiskConfirm 会先出确认卡）；「把鼓调亮一点」仍走 free-state/automation；空轨候选核对。
- 证据：`coord/runs/B-FREE-STATE-INSTRUMENT-HANDOFF-1/`。

## 决策验收（lead，2026-12-06 晚）

- 用户 2026-12-06 手测通过（原话「换音色已经手测」），并裁定 HEAD `9cfc8964f` 为展演线完成版、可以冻结；据此验收通过，卡转 done。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 边界：真栈证据 = 用户手测，未留 run 工件；回执里列的其余真栈细项未逐条单独复验，随冻结裁定收口。运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
