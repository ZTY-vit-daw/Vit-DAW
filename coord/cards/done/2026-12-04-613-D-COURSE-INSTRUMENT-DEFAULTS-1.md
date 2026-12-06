# 613-D COURSE-INSTRUMENT-DEFAULTS-1：课程默认音色切 Juicy SF（钢琴 / 节奏 Marimba / 打拍子 Wood Block）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：用户 2026-12-03 耳听裁定默认音色表（[裁定记录](../decisions/2026-12-03-instrument-default-timbres-ruling.md)）；613-C 已合入 main（`instruments[].soundfont` + 运行时装载校验 + 补丁缓存）。**派发前由 lead 指定 worktree。**
- 验收负责人：lead（真栈渲染 + 用户耳听）。
- 优先级 / 预估 / 依赖：P0 / 中–大 / 依赖 613-C（已合入）。与 617/618 文件域不相交（本卡不动 `legamedesign`/`design.v2`）。
- 目标：课程链路不再使用 Surge XT——材料试听与答题轨返听改 **Juicy SF + GeneralUser GS**；knowledge 旋律例默认 **0/2 Electric Grand Piano**；节奏例（s4–s7）默认 **0/12 Marimba**；打拍子目标 **0/115 Wood Block**（先勘察引擎 click 面）；鼓组表登记 Power（128/16）与 808/909（128/25）供后续乐局，unit2 不消费。

## 现状锚点

- 课程 MIDI 材料试听写死 Surge：`agent/internal/chat/lesson_audition_course.go:302-308`（`auditionReturnSurgeIdentifier` + `auditionReturnSurgeNeedle` + `auditionReturnSoftKeysParams`）。
- 答题轨返听同源：`agent/internal/chat/lesson_audition_return.go`（Surge 标识与 10 参）。
- 613-C 现成能力：`legame_instrument_soundfont.go` 的 `applyInstrumentSoundFont` / `soundFontPatchCacheKey` / `resolveSoundFontPath` / 资源根 `<exe>/resources`；`auditionnode.Instrument` 只有 PluginID/Needle/Params，**没有** soundfont 字段。
- 打拍子：内核 click 走引擎 `edit.clickTrackEnabled`（`TransportAudioService.cpp:731-760`），不是插件轨；能否换音色未核实 → 勘察项。

## 口径（lead 定，不得自行放宽）

1. **课程默认乐器表**（新文件 `agent/internal/chat/course_instruments.go`）：一条默认 = `{plugin: "vst3/juicysfplugin.vst3", soundfont: "soundfonts/GeneralUser-GS.sf2", bank: 0, preset: 2}`；节奏例覆盖表（ref → preset 12）；返回桌同默认钢琴。资源解析顺序沿用 613-C：**课例包根 → `<exe>/resources/`**；另加 dev 覆盖 env `VIT_DAW_RESOURCES_ROOT`（仅当显式设置；产品路径不变）。
2. **MIDI 材料试听**：装配后按 613-C 同一条链——`get_plugin_state` → `PatchSoundFontPath` → `set_plugin_state`（校验 bytes/readback）→ `plugin_list_programs` 首项非 `Preset N` → `set_plugin_param` bank/preset。**任一步失败 = 该端点失败（不回落 Surge、不静音播放）**；回执带 `soundfont_loaded` / `program_name_sample` / `soundfont_path` / `soundfont_cache_hit`。
3. **答题轨返听**：同上；失败同样 fail-honest。
4. **节奏例**：`rhythm-even`、`rhythm-long-short-v2`、`rhythm-short-long-v2`、`rhythm-syncopation-v2` → preset 12（Marimba）；其余 MIDI 材料 → preset 2。
5. **打拍子（Wood Block 0/115）**：先做**只读勘察**——引擎 click track 是否支持换采样/挂插件/换音色；可达则实现并用真栈断言；不可达则**停**，交证据由 lead 另开内核卡（不得伪造、不得把「打拍子」偷换成插件轨）。
6. **鼓组**：只登记 preset 表（Power 128/16、808/909 128/25）与注释，unit2 不消费；不新建鼓轨。
7. 旧 Surge 常量的**测试夹具与既有 e2e 不动**（本卡只换课程默认路径；夹具清理另卡）。

## 文件域

- 改：`agent/internal/chat/lesson_audition_course.go`、`lesson_audition_return.go`、`legame_instrument_soundfont.go`（抽通用解析/应用口，供课程路径复用）、`server.go`（默认表/资源根注入缝）。
- 新增：`agent/internal/chat/course_instruments.go` + `course_instruments_test.go`（或等价测试文件）、`coord/runs/613-D-COURSE-INSTRUMENT-DEFAULTS-1/`。
- 仅填两节：本卡「领取」「回执」。
- **不改**：内核 C++（勘察结论另报）、`lessonrun` machine/judge、`legamedesign`、`design.v2.yaml`、课例内容、webui、测试夹具。越域 = 停下上报。

## 测试（零栈）

- 单测（fake kernel / fake player）：
  1. 默认钢琴：命令序含 `get_plugin_state → set_plugin_state → plugin_list_programs → set_plugin_param`，回执诊断字段齐全；
  2. 节奏 ref（四条）→ preset 12；其余 → preset 2；
  3. 音色库缺失 → 端点 4xx/5xx、**零 play 命令**、消息含两处候选；
  4. 返回桌（answer track）同默认钢琴；
  5. 未设置 soundfont 的旧路径（若存在）行为不变（零 get/set state）。
- 门禁：`go build ./...`；`go vet ./internal/chat/...`；`go test ./internal/chat ./internal/auditionnode -count=1`；全量 `go test ./... -count=1` 0 fail。
- 真栈腿（lead）：dev 资源根先放好 `resources/vst3/juicysfplugin.vst3` 与 `resources/soundfonts/GeneralUser-GS.sf2`（可直接从 `D:/Vit_DAW_handtest/_staging/` 复制/链接），渲染/试听 s2、s4、s12 各一条并听核（NON-SILENT + 音色正确）；用户耳朵终验。

## 停止条件

- 打拍子必须改引擎 click track（只读勘察证明无插件/采样挂点）→ 停，出证据交 lead（另开内核卡），本卡其余项照做。
- 需要改 `lessonrun` machine/judge 或设计源格式才能表达默认音色 → 停。
- 613-C 的补丁口无法在不复制代码的前提下复用到课程路径 → 停并说明最小抽象。

## 执行侧做法

1. 基线 = main 含 613-C 与 611；worktree 由 lead 指定。领取记 HEAD / status / diff --stat。
2. 先只读勘察 click；再写默认表 + 课程 MIDI 路径接线；最后返回桌与测试。
3. 每步门禁日志落 `coord/runs/613-D-.../`；真栈腿不启（lead 亲跑）。
4. 一个提交（消息含 `613-D` 与卡 id；不 push）；回执 ≤15 行。

## 领取

- 执行侧：DSH 执行子代理 `courseinstr613d`（lead 派发，共享任务板 task-5）。
- worktree / 分支：`D:/Vit_DAW_wt_courseinstr613d` / `pc-613d-course-instruments`（自 main `c5a05176a`，含 613-C）。
- 领取基线：HEAD `c5a05176af12908b9828a0894b9aabdaa74b1c66`（= main）；`git status --short` 空；`git diff --stat` 空（留档 `coord/runs/613-D-COURSE-INSTRUMENT-DEFAULTS-1/baseline/`）。
- 领取时间：2026-12-04T18:45+08:00。
- 约束确认：零栈开发、不启真栈；不改内核 C++ / `lessonrun` / `legamedesign` / `design.v2.yaml` / 课例内容 / webui / 613-C 既有夹具；click 只读勘察后按停止条件停项；不 push；一个代码提交 + 一个 coord 提交。

## 回执

- 提交（分支 `pc-613d-course-instruments`，不 push）：实现提交 `db371338e`；lead 扩表追加提交 `5b852083f`；本 coord 提交紧随其后（run 报告 + 卡领取/回执）。三个提交消息均含 613-D 与卡 id。
- 口径 1–3/6 落地：课程 MIDI 材料试听与答题轨返听切 Juicy SF + GeneralUser GS——默认 0/2 Electric Grand Piano；其余 MIDI → 0/2；鼓组 128/16、128/25 只登记不消费。应用链=`rack_add_node(plugin_path)`→`get_plugin_state`→补丁→`set_plugin_state`（校验 bytes/readback）→`plugin_list_programs` 首项非 `Preset N`→`set_plugin_param` bank/preset；失败=422/503 + 零 play + 不回落 Surge/不静音；回执带 `soundfont_loaded`/`program_name_sample`/`soundfont_path`/`soundfont_cache_hit`（材料回执在 session 内；返听在顶层与 status）。
- 口径 4 扩表（lead 2026-12-04 裁定，`5b852083f`）：节奏类材料按 **ref 前缀 `rhythm-`** → 0/12 Marimba，覆盖 v1 别名（`rhythm-long-short`/`rhythm-short-long`/`rhythm-syncopation`）与后续新增，不再用四条精确清单；守卫测试 `TestCourseRhythmRefPrefixGuard`（表级+端点级）。**待 lead 另裁**：`sanshilipu-first-two-phrases-rhythm`（实践三参照节奏）暂不扩、保持默认钢琴（已同测试断言边界）。
- 613-C 口通用化：抽 `bundledResourceRoots`/`resolveSoundFontPathInRoots`/`soundFontPatchCacheKeyInRoots`/`applySoundFont`（不依赖 `LegameAuditionPlanResult`）；613-C 原函数=薄包装，既有测试逐字未改、全绿。
- click 勘察（口径 5）：**不可达 → 按停止条件停项、零实现、未伪造**。证据 [CLICK-RECON.md](../../runs/613-D-COURSE-INSTRUMENT-DEFAULTS-1/CLICK-RECON.md)：内核命令面 206 条中 click 只有开关与 `click_track_enabled` 披露；引擎 click 是渲染图 `ClickNode`（非插件轨，无插件/采样挂点），换 Wood Block 需另开内核 C++ 命令（`Click::setClickWaveFile` 引擎 API 存在但 VitApp 源码零调用）。建议最小内核卡见 RECON §4。
- dev 资源根用法：显式设 env `VIT_DAW_RESOURCES_ROOT=<resources 根>`（其下 `vst3/juicysfplugin.vst3`、`soundfonts/GeneralUser-GS.sf2`）→ 仅显式设置时覆盖随包资源根；未设置=产品 `<vitagent.exe 目录>/resources/` 不变；Server 字段注入优先于 env（仅测试）。
- 门禁退出码：实现轮 `go build ./...`=0；`go vet ./internal/chat/...`=0；`go test ./internal/chat ./internal/auditionnode -count=1`=0；全量 `go test ./... -count=1`=0（116 ok / 0 FAIL，gates 01–04）。扩表追加后重跑：build=0 / vet=0 / 两包=0 / 全量=0（gates 05–08）。首跑 1 例既有无关 flaky（`TestAutomaticProposal...` TempDir 清理竞态）原始日志留档，隔离与重跑均过。
- 未越域：内核 C++、`lessonrun`、`legamedesign`、`design.v2.yaml`、课例内容、webui、613-C 既有测试夹具均未改；旧 Surge 常量与夹具保留（清理另卡）；未 push。边界声明：课程/返听端点既有测试断言及其共用假内核 `chatAuditionKernel` 因默认音色切换必要更新（详见 run REPORT §7），其余夹具/e2e 未动。
- 证据：`coord/runs/613-D-COURSE-INSTRUMENT-DEFAULTS-1/`（REPORT.md、CLICK-RECON.md、baseline/、gates/）。

## 验收（lead，2026-12-04 19:1x）

- **diff 亲审**：新 `course_instruments.go`（默认钢琴 0/2、`rhythm-` 前缀 → 0/12 Marimba、鼓组登记、click 只登记）；613-C 口通用化（`bundledResourceRoots`/`resolveSoundFontPathInRoots`/`applySoundFont`）为薄包装、613-C 测试未改；课程 MIDI 试听与答题轨返听接线；测试更新限于「默认音色切换」的必要断言（REPORT §7 列明），旧 Surge 常量/夹具未动；click 只读勘察结论成立（`ClickNode` 非插件轨，引擎有 `setClickWaveFile` API 但 VitApp 零调用）→ click 项按停止条件停、未伪造。
- **lead 复跑**：`go build ./...` 0；`go vet ./internal/chat/...` 0；`go test ./internal/chat ./internal/auditionnode -count=1` 0（chat 171s）；全量 `go test ./... -count=1` 0 FAIL。
- **合入**：merge main `0b13c93d5`；产品入口 agent 已重建（`agent/bin/VitAgent.exe` 19:18，sha `FAC8E30C…`），dev 资源根已铺 `agent/bin/resources/{vst3,soundfonts}`。
- **裁定**：扩表按 `rhythm-` 前缀（v1 别名同批）；`sanshilipu-first-two-phrases-rhythm` 暂保持钢琴（待后续裁定）。
- **端测边界（显式声明）**：零栈单测（fake kernel）覆盖默认钢琴/节奏 Marimba/缺音源零 play/返听钢琴；**课程 `play_ref` 真栈腿未跑**——由 [620 教学装置试听探针](../todo/2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md) 承接（同时覆盖 612 三条弱起谱例）；用户耳听在本轮手测清单 §4。
- **后续**：click 音色 = [619 内核卡](../todo/2026-12-04-619-KERNEL-CLICK-TIMBRE-1.md)；最终 Edu 包重出时随包 `resources/` 由 611 组装脚本负责。
