# C FREE-STATE-INSTRUMENT-SOURCE-1：自由态音源/音色替换动作族（设计稿，候审）

> **封包版不实现（用户 2026-12-06 裁定）**：本版走 B（free-state handoff）+ D（工程窗权限开关）；C 作为**重做输入**保留，不在本版实现。下面保留完整设计，供内核重做时决定 free-state 原生动作族 vs 一等 handoff。

- 状态：**设计稿，未实现**。用户 2026-12-06 要求先看 C 的设计；本卡只定契约、相位、门禁、证据与切分，不写生产代码。
- 背景：乐局 s4「帮我把鼓点音色改成 808」被 free-state 判成 `minimal_audio_closure`，但 free-state 决策面只有 `ccb.* + plugin.get_parameters + automation.*`，没有音源/预设工具，于是模型在 FS6/FS7 门口申报 `capability_blocked`。这是能力缺口，不是 authority 档位问题。
- 方向依据：[2026-10-04 裁定](../decisions/2026-10-04-region-op-path-and-freestate.md#L15-L18) 自由态为默认工作流方向；[2026-10-11 纪律](../decisions/2026-10-11-effect-integration-discipline-v2.md#L17-L19) 新能力以「自由态循环内可实现」为完成定义；FS0–FS9 统一收敛仍是 T10 答辩后任务。

## 1. 目标 / 非目标

**目标（v1）**
- 在 free-state 的治理相位内完成**已有乐器轨的音源/预设替换**：Juicy SF + GeneralUser GS 的 SF2 `bank/preset`（例如 Power `128/16` → 808/909 `128/25`、钢琴 `0/2`）。
- 目标轨由 free-state 自己的观察/目标确认产生，不靠词表猜。
- 保持 FS7「零直接 mutation」与 FS8「governed typed execution」的既有纪律；有 before/after 回读、保存门、回滚和证据。
- 不改中性观察面（FS0–FS5 仍不接触音色身份）；只在 FS6 目标确认后开放目标级只读音色检查。

**非目标（v1）**
- 不把 `preset.*` 原始工具塞进 free-state 决策面；不在 FS7 直接写。
- 不支持采样器装载/换插件/合成器音色设计/采样导入；空轨挂音源另属「instrument mount」族。
- 不首版支持 Surge XT `.fxp`（可作为 v1.1 分支；课程 808 走 SF2）。
- 不改 `design.v2` 内容；不改普通 chat 的 `preset.*` 面。

## 2. 现状与根因（代码锚点）

- free-state 激活时，`agentLoopToolContext` 只给 `ccb.observation_catalog/request`（[goalrunner_chat.go](../../agent/internal/chat/goalrunner_chat.go#L4664-L4672)）。
- 决策轮再由 `admitFreeStateDecisionRoundToolSurface` 并入 `plugin.get_parameters` + `automation.*`（[free_state_automation_surface.go](../../agent/internal/agentloop/free_state_automation_surface.go#L37-L42)）。
- free-state 启动条件：semantic entry `open_semantic + semantic_loop + action`，orchestration controller `minimal_audio_closure`（[free_state_reasoning_loop.go](../../agent/internal/chat/free_state_reasoning_loop.go#L298-L315)）。
- 相位表 FS7 只允许 proposal、FS8 才执行（[FREE_STATE_PHASE_TRANSITION_TABLE_V1.md](../../docs/FREE_STATE_PHASE_TRANSITION_TABLE_V1.md#L33-L35)）。
- 现有 `experiment.Admission` 是 dB/dose 模型（`ValidateD1S1`、dose bounds、materiality）；音源替换是**分类变更**，不能硬塞进 dB 剂量模型。

## 3. 设计原则

1. **相位分层**：FS0–FS5 中性观察；FS6 目标级只读音色检查；FS7 只提案；FS8 执行+验证；FS9 报告。
2. **不是权限扩张，是动作族扩张**：新增 `instrument_source` 族，不把原始 `preset.*` 暴露给自由态决策面。
3. **证据同源**：提案只能引用 FS6 实际取到的 `instrument.list/current` 行；执行前重读，执行后回读；不编造 bank/preset/name。
4. **一次一变更**：`experiment_budget=1`，一轮只换一个目标的一条音源；失败回滚，不保存半成品。
5. **作者锁优先**：乐局节点 `locks` 含 `instrument` 时禁止；锁信息从课程状态注入 free-state 上下文（缺失=课程会话 fail-closed，不猜）。
6. **旧流程零变化**：processor/automation 提案、旧 free-state 持久化循环、普通 chat `preset.*` 全不受影响。

## 4. 相位模型（增量）

```text
FS0 semantic_entry
FS1 project_bound
FS2 capacity_assessed
FS3 project_scan
FS4 diagnostic_round
FS5 candidate_frontier
FS6 target_confirmed          ← 仅此相位起开放目标级只读音色检查
FS7 improvement_proposal      ← 新增 kind=instrument_source（仍零 mutation）
FS8 experiment_verification   ← 新增 source-change runner（执行+回读+回滚）
FS9 terminal                  ← 报告 before/after/保存/回滚
```

### FS6：目标级只读音色检查（新增）

- 仅当目标已确认且目标是 MIDI/乐器轨时，Allowed tools 追加：
  - `instrument.list`（只读；包装 `preset.list {track_id}`，返回实际乐器 + SF2 rows / Surge rows / `no_instrument` + 候选轨）
  - `instrument.current`（只读；包装 `preset.current {track_id}`）
- 工具只在 FS6 及之后出现；FS0–FS5 的 allowed tools / 目录逐字节不变。
- 模型必须用返回行作为提案证据；`no_instrument` 时只能改指候选轨或返回带候选清单的边界，不能编造。

### FS7：音源替换提案（新增 kind）

`FreeStateDecision.ImprovementProposal` 增加一个分支（不新增 status，复用 `needs_experiment`）：

```json
{
  "schema_version": "improvement_proposal.v1",
  "kind": "instrument_source_change",
  "target": {"kind": "track", "id": "1024", "label": "鼓"},
  "evidence_refs": ["obs_...", "instrument_row_128_25"],
  "improvement_intent": "把鼓点音色从 Power 换成 808/909",
  "hypothesis": "当前鼓组是 Power 128/16；目标 808/909 128/25 在同一 SF2 音色库内可直接替换",
  "expected_effect": "鼓点音色变为 808/909；工程 tempo/结构不变",
  "action_domain": "instrument_source",
  "action_kind": "preset_load",
  "parameter_bounds": {
    "instrument_family": "juicysf_sf2",
    "current_bank": 128, "current_preset": 16, "current_name": "Power",
    "proposed_bank": 128, "proposed_preset": 25, "proposed_name": "808/909",
    "soundfont": "soundfonts/GeneralUser-GS.sf2"
  },
  "verification_plan": {
    "readback": ["bank", "preset", "program_name", "soundfont_loaded"],
    "audition": "optional"
  },
  "confidence": 0.9,
  "limitations": ["首次执行后才可耳听确认"]
}
```

- FS7 仍然**零 direct mutation 工具调用**；只产出提案。
- `parameter_bounds` 的 proposed 行必须与 FS6 `instrument.list` 的某一行逐字一致；current 行必须与 `instrument.current` 一致。
- `kind` 缺省=现有 processor 提案；旧持久化记录不变。

### FS8：source-change runner（新增）

新增 `agent/internal/sourcechange`（或 `experiment/sourcechange.go`，二选一，见 §9）：

```text
1. re-read current instrument + program（fresh；目标/乐器/当前 bank/preset）
2. re-enumerate allowed programs（fresh instrument.list）→ proposed 行必须仍在列
3. capture before: {instrument_family, bank, preset, name, project_revision}
4. execute: preset.load {track_id, bank, preset}（复用现有 SF2 写面：set_plugin_param bank+preset → 回读 → save）
5. verify: preset.current {track_id} 回读 bank/preset/name；soundfont_loaded
6. optional audition（有则记录；无则如实写"未耳听"）
7. on failure/mismatch: restore before bank/preset → 回读 → save（如已写）；classification=unsupported/ambiguous
8. return receipt: before/after/readback/saved/rolled_back/evidence_refs
```

- `classification`：`material`（回读一致且可选耳听通过）/ `ambiguous`（回读不一致/部分）/ `unsupported`（空轨、缺音色库、不支持的乐器）。
- `ambiguous` 不允许自动加剂量或换第二个程序；只能回滚/报告/请求用户。
- 保存门：只在第 5 步全一致后 save；失败不保存，回滚也应用 readback 证明。

### FS9：终态报告

- 目标轨/乐器、before→after、回读值、saved/rolled_back、audition 状态、证据 refs。
- 不把“写成功”写成“耳听通过”；没有 audition 就明说。

## 5. 契约与数据

- `improvement_proposal`：新增 `kind`（`processor` 缺省 / `instrument_source_change`）；`action_domain=instrument_source`、`action_kind=preset_load`；`parameter_bounds` 如上。旧提案零变化。
- FreeStateDecision：新增 `SourceChangeAdmission` / `SourceChangeReceipt` / `SourceChangeEvaluation`（或复用 `ExperimentAdmission` 的新 domain；推荐独立 `sourcechange` 包，见 §9）。
- `sourcechange.Admission`：target_ref、evidence_refs、hypothesis、typed_action（bank/preset/name/soundfont）、verification_plan、rollback_plan、authority_mode、experiment_budget=1；**不含 dB dose bounds**。
- `sourcechange.Receipt`：before/after/readback/saved/rolled_back/classification/limitations。
- 旧 `experiment.Admission` 与 D1-S1 域表不改；source-change 不进入 dB/dose 模型。

## 6. 门禁（fail-closed）

| 门 | 条件 | 失败 |
|---|---|---|
| G-S1 目标 | target 是 track 且有可定位乐器（Juicy SF v1） | `no_instrument` + 候选轨；提案拒绝 |
| G-S2 程序 | proposed bank/preset/name ∈ FS6 实际枚举行 | 拒绝；不猜 |
| G-S3 一致 | current 行与 `instrument.current` 一致 | 拒绝；重读 |
| G-S4 一次一变 | budget=1；FS7 零 mutation；同轮无其它 mutation | 拒绝 |
| G-S5 锁 | 乐局节点 `locks` 含 `instrument` | 拒绝；提示本步固定 |
| G-S6 authority | `preset.load` RiskConfirm；manual=确认卡，full=直执 | 不执行/等确认 |
| G-S7 回滚 | before 捕获 + rollback_plan 非空 | 拒绝 |
| G-S8 保存 | readback 全一致才 save | 不保存，回滚 |

## 7. 工具面

- FS6 只读：`instrument.list`、`instrument.current`（target-level；包装现有 `preset.list/current`，不新增内核命令）。
- FS8 执行：**不是模型工具**；由 server-side `sourcechange` runner 调用现有 `preset.load` SF2 写面（613-D / 本日 `FIX-PRESET-FACE-JUICY-SF-1`）。
- FS7 不暴露任何 mutation 工具。
- 普通 chat 的 `preset.*` 面不变；free-state 的 neutral 目录不变。

## 8. 与 B/D 的关系

- C 是“自由态内建音源动作族”，符合 10-11 的“循环内可达”。
- B（handoff）保留为**兜底**：G-S1/G-S2 失败、空轨、Surge v1 未支持、缺音色库时，返回 handoff/带候选的边界，交普通 chat `preset.*` 或用户选择；不把 B 当 C 的替代。
- D（工程窗 authority 开关）独立；C 的 manual/full 行为依赖 authority 正确透传。

## 9. 实现切分（建议）

**C1 — FS6 目标级只读（1–1.5 天）**
- `instrument.list/current` 只读包装；phase-aware allowed tools；FS0–FS5 零变化。
- 目标级 evidence 写入 loop ledger。
- 测试：FS6 有/无乐器、SF2 rows、候选轨、neutral 面零泄漏。

**C2 — FS7 提案 + FS8 source-change runner（2–3 天）**
- 提案 kind/fields、gate G-S1..S8、独立 `sourcechange` admission/receipt。
- runner：before/readback/save/rollback/classification；复用 `preset.load` SF2 面。
- 测试：808 成功、空轨拒绝、虚构行拒绝、锁拒绝、回读失败回滚、Surge/缺库 unsupported、旧 processor/automation 零回归。

**C3 — 真栈 + UI + 收口（1 天）**
- 乐局 s4 真栈：free-state 走到 FS6→FS7→FS8，`128/25` 回读，耳听；无 capability boundary。
- 确认卡/结果卡：若现有 experiment 卡不承载 source-change，补最小卡（不改普通 chat）。
- 真实栈烟测脚本扩展、run 工件、回执。

**估算**：4–5.5 个工作日（不含 B/D）；风险在 `experiment`/free-state 门与 UI 卡，不在内核（零 C++）。

## 10. 风险与未决

1. **实验模型分歧**：`experiment.Admission` 是 dB/dose 模型；source-change 是分类变更。建议独立 `sourcechange` 包，避免污染 D1-S1；若主管要求复用 experiment，需新增 categorical domain，风险更高。
2. **锁信息注入**：free-state 当前 `lesson_context` 只有 card/node；需从 lesson 状态注入 `instrument_locked`，否则课程锁无法 fail-closed。
3. **空「鼓」轨**：v1 只报候选轨，不自动挂音源；挂音源另开 instrument-mount 族。
4. **Surge**：v1 只做 Juicy SF SF2；Surge `.fxp` 作为 v1.1，避免两条写面同时改。
5. **UI 卡**：source-change 的确认/结果卡是否需要新组件；先复用现有实验卡，若字段不匹配再补。
6. **authority**：manual_confirmation 下每次换音色需确认；full 下直执。D 修复前工程窗无法切 full。
7. **回滚语义**：before 是 bank/preset；若执行中还改了别的状态（不应有），回滚只回 bank/preset，不碰其它。
8. **真实耳听**：无 audition 时只能报告“未耳听”，不能声称听感达标。

## 11. 验收（设计通过后的实现卡口径）

- 零栈：FS6/FS7/FS8 全链；808/909 128/25；空轨/虚构行/锁/回读失败/旧流程零回归；neutral 面无音色身份泄漏。
- 真栈：乐局 s4 说「帮我把鼓点音色改成808」→ 无 capability boundary，实际换到 128/25，回读一致，可耳听；「把鼓调亮一点」仍走 automation。
- 门禁：`go build ./...` / `go test ./...` / webui 相关测试 0；真实栈脚本 exit 0。
- 回执 ≤15 行；证据 `coord/runs/C-FREE-STATE-INSTRUMENT-SOURCE-1/`。

## 12. 待用户/主管裁定

1. v1 是否只做 Juicy SF SF2，Surge 留 v1.1？
2. 空「鼓」轨：只报候选轨，还是 v1 也要“挂音源”？（建议只报候选，另卡）
3. manual_confirmation 下是否每次都确认？（建议是）
4. source-change 用独立 `sourcechange` 包，还是并入 `experiment` 新 domain？（建议独立）
5. 锁信息注入面：从 lesson 状态注入 `instrument_locked` 是否可接受？（需要小改 chat/lessonrun 装配）
6. 是否要 feature flag 先只对乐局工程开启？（建议先 lesson-only，真栈通过后全开）
