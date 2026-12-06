# 2026-12-06 FIX-PRESET-FACE-JUICY-SF-1：音色面按工程实际乐器分支（Juicy SF / Surge）

- 发卡：lead（用户 2026-12-06 手测：课程工程材料轨是 Juicy SF，agent 却查 Surge 并说没有 808）
- owner：`exec-preset1206`
- 依据：用户 2026-12-06 裁定——先按建议修；不做防复发守卫/动态注册表；P2 后置。808/909=GeneralUser GS bank 128 preset 25；课程默认仍 Power 128/16。
- 基线：main `049cce73e`；worktree `D:/Vit_DAW_wt_pc524` / branch `pc-preset-sf2-face-1206`

## 根因

- 能力包 `instrument_preset` 硬编码 Surge（`agent/internal/tools/capability_pack.go:497-532`）；路由命中「音色」只给 `preset.*` + 只读 `plugin.get_parameters`（`agent/internal/chat/goalrunner_chat.go:4987-4993` / `5451-5457`）。
- 工程实际材料轨是 `juicysfplugin`（`daw_state_summary.loaded_plugins`），但模型无 SF2 写面；只能按包查 Surge，结论误导。
- 「鼓」轨 1024 是空占位（无 instrument、muted）；发声的是 `材料试听·rhythm-even`（Juicy SF + Power 128/16）。

## 目标（最小修，不做防复发架构）

1. 让 `preset.list` / `preset.current` / `preset.load` 按目标轨实际乐器分支：
   - Juicy SF：列出 GeneralUser GS 程序（bank/preset/name；至少 128/16 Power、128/25 808/909、0/2 Electric Grand Piano、0/115 Wood Block 等登记项）；读当前 bank/preset；写 bank/preset 并回读。
   - Surge：保留现有 `.fxp` 行为。
   - 空轨：返回 `no_instrument` + 含乐器的轨清单（track_id/name/plugin/current program），不报「808 不存在」。
2. 能力包文案/示例改为「按实际乐器：Juicy SF SF2 程序 或 Surge 出厂预设」，不再写「Timbre requests = Surge XT」。
3. 不改课程默认音色、不改 `design.v2`、不动 legacy Surge fallback（登记为残留）。
4. 不做守卫测试/动态注册表/全仓 Surge 清理。

## 文件域

- `agent/internal/tools/capability_pack.go`
- `agent/internal/harness/preset_wire.go`、`harness.go`（dispatch）、对应测试
- `agent/internal/chat/goalrunner_chat.go`（仅必要 allowed tools/包选择）
- 可能：`agent/internal/chat/course_instruments.go` 复用常量（bank/program param id）
- 不改：kernel C++、webui、`design.v2`、legacy audition 行为

## 验收

- Go build/test 0。
- 单测：Juicy SF 轨 `preset.list` 返回 SF2 程序且含 808/909 128/25；`preset.load` bank=128 preset=25 下发正确 param 并回读；空轨返回 `no_instrument` + 候选轨；Surge 轨旧行为不回归。
- 真栈腿 lead 亲跑：课程工程上对 `材料试听·rhythm-even` 轨执行 128/25，回读一致，播放非静音（用户耳听可选）。
- 回执 ≤15 行，证据 `coord/runs/FIX-PRESET-FACE-JUICY-SF-1/`。

## 停止条件

- kernel `plugin_list_programs` 不暴露 SF2 程序名/无法按 bank/preset 写入 → 停，带证据。
- 需要改 kernel C++ 或 webui → 越界，停。
- 需要改 `design.v2`/legacy fallback 才能完成 → 另卡，停。

## 执行回执（2026-12-06）

- 分支 `pc-preset-sf2-face-1206` commit `cab9875e6`；main merge `eccb3b406`。
- 改动：`preset.list/load/current` 按轨实际乐器分流（Juicy SF SF2 / Surge .fxp / 空轨 `no_instrument` + `tracks_with_instruments`）；能力包/工具 schema/allowlist 改口径；未改 kernel、webui、`design.v2`、legacy。
- 门禁：`go build ./...` 0；`go test ./...` 0；针对性 `Preset` 测试 0。
- 残留：bank-128 仅静态登记 Power / 808-909 两个名称；无 track_id 的 list 仍只列 Surge 摘要；真栈 128/25 回读+非静音待 lead。
- 证据：`coord/runs/FIX-PRESET-FACE-JUICY-SF-1/`。

## 决策验收（lead，2026-12-06 晚）

- 用户 2026-12-06 手测通过（原话「换音色已经手测」），并裁定 HEAD `9cfc8964f` 为展演线完成版、可以冻结；据此验收通过，卡转 done。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 边界：真栈证据 = 用户手测，未留 run 工件；回执里列的其余真栈细项未逐条单独复验，随冻结裁定收口。运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
