# 2026-12-06 B2-A FIX-FREE-STATE-HANDOFF-TARGET-1：活跃试听目标 + handoff 守卫 + 有界重入

- 发卡：lead（用户 2026-12-06 17:2x：s8 试听轨是 `材料试听·contour-free-v2` 1099/1131，agent 改的是 1059；目标错误）
- owner：`exec-handoff1206`（复用同线）
- 基线：main `cea49e493`；worktree `D:/Vit_DAW_wt_pc524` / branch `pc-free-state-target-1206`

## 根因

- chat 请求只带 conversation_id/message/authority，没有“当前试听轨”；`freeStateTargetRef` 退到 DAW 选中轨 1024（空「鼓」）。
- `resolveFreeStateUserNamedTarget` 只匹配用户话里的轨名；「这段/现在试听」不命中，保留 1024。
- 窄兜底只查 target + 词表，把空 1024 转 handoff；普通 loop 的 `preset.list` 返回 `tracks_with_instruments`，模型从清单里挑了 1059（上一轮 808 的轨）。
- 服务端 `courseAuditions`/`auditionMaterials` 有当前 session 的 `TrackID`/`ClipID`，但目标链没用它。

## 契约：active_audition（与 B2-C 共用）

`/agent/chat` 的 `context.active_audition`：

```json
{
  "session_id": "material-audition-...",
  "ref": "contour-free-v2",
  "track_id": "1131",
  "clip_id": "1134",
  "source_kind": "material_midi",
  "is_playing": true
}
```

- 前端由 `MaterialAudition` 起播/状态回执提供；服务端也可从 `courseAuditions` / `auditionMaterials` 状态兜底（最近 active，或最后 started）。
- 目标优先级：用户点名轨 > `active_audition.track_id` > DAW 选中轨 > 问。
- “这段/现在试听/这个 clip”等指示语存在 active_audition 时，禁止用 `tracks_with_instruments` 静默换轨。

## 目标

1. **服务端目标链**：`freeStateTargetRef` / `freeStateInstrumentHandoffTarget` / ordinary handoff context 读取 `active_audition`；无 context 时读 audition session 状态兜底；不猜。
2. **Handoff 守卫**：只有 target 是**含 Juicy SF / Surge 乐器的轨**才 handoff。
   - 纯音频轨/空轨：不 handoff，返回最终说明：音频片段的音色不是乐器预设能换的（需重新演奏/渲染/音色转换）；空轨给 `tracks_with_instruments` 候选，问用户选哪条。
   - 模型仍返回 `capability_blocked` 时，窄兜底先做乐器检查，不满足就不转。
3. **普通 prompt 守卫**：handoff 后普通 loop 的提示词写明“用户指的是当前试听轨 X；用它；不要改指其它轨；无乐器时解释音频限制”。
4. **有界重入**：handoff 的普通 loop 限 4–5 turn；到限返回最终解释/候选，不排 continuation、不再出现“我还在继续处理”。
5. **测试**：s8 试听轨 1131 + 用户「把这段音频音色改成小提琴」→ target 1131，不得 1059；1131 是 MIDI/乐器时改 1131；纯音频时零写入+解释；空轨给候选；808 handoff 仍成功；bounded 无 continuation；旧 automation/processor 零回归。

## 文件域

- `agent/internal/chat/free_state_reasoning_loop.go`、`goalrunner_chat.go`
- `agent/internal/chat/lesson_audition_course.go`、`legame_audition_material.go`（只加 active session 查询访问器，不改起播语义）
- `agent/internal/agentloop/ccb_model_prompt.go`、`message_loop.go`（handoff prompt/预算/continuation 守卫）
- 对应测试；不改 harness SF2 名字（B2-B 另卡）、不改 webui（B2-C 另卡）、不改 design.v2/kernel/installer。

## 停止条件

- active audition 状态在服务端取不到且 B2-C 的 context 未落地 → 先报契约缺口。
- 有界重入必须深改 continuation/goal 生命周期 → 停，带证据。
- 乐器检查需要 harness/plugin 语义新面 → 先报；可复用 shadow 的 `track.plugins`/`plugin_name`。

## 验收

- `go build ./...` 0；`go test ./...` 0。
- 零栈：target 优先级；1131 不被 1059 替代；音频零写入；空轨候选；bounded 无 continuation；808 仍成功。
- 真栈（lead/用户）：s8 试听轨上说「把这段音色改成小提琴」→ 目标正确；音频/空轨解释正确；808 仍可用。
- 回执 ≤15 行；证据 `coord/runs/B2-A-FREE-STATE-HANDOFF-TARGET-1/`。

## 执行回执（2026-12-06）

- 分支 `pc-free-state-target-1206` commit `9d695e586`；main merge `2b5e8964f`。
- 目标链：`context.active_audition` 优先于 DAW 选中；用户点名最高；无 context 从 `courseAuditions`/`auditionMaterials` 兜底；仅 playing 或指示语时启用；free-state target/handoff/回执统一读该指针。
- 守卫：仅含 Juicy SF/Surge 乐器的轨才 handoff；音频/空轨不重入，确定性说明+候选，零写入、无 continuation；窄兜底先做乐器检查。
- ordinary prompt 写明当前试听轨、不许改指其它轨；handoff 普通 loop 限 4 turn/6 tool calls，到限最终解释、丢 continuation、goal completed。
- 门禁：`go build ./...` 0；`go test ./...` 0；`-run TestB2A` 0；旧 automation/processor 零回归。
- 待真栈：s8 试听轨（1131）换 violin 目标正确；音频零写入解释；808 回归；B2-C 前端 context 携带。
- 证据：`coord/runs/B2-A-FREE-STATE-HANDOFF-TARGET-1/`。

## 决策验收（lead，2026-12-06 晚）

- 用户 2026-12-06 手测通过（原话「换音色已经手测」），并裁定 HEAD `9cfc8964f` 为展演线完成版、可以冻结；据此验收通过，卡转 done。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 边界：真栈证据 = 用户手测，未留 run 工件；回执里列的其余真栈细项未逐条单独复验，随冻结裁定收口。运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
