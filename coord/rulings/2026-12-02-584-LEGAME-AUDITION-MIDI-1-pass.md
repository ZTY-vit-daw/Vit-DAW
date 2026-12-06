# 584 LEGAME-AUDITION-MIDI-1 验收裁定（勘察/设计）

- 日期：2026-12-02
- 卡：[584](../cards/done/2026-12-02-584-LEGAME-AUDITION-MIDI-1.md)
- 执行：`audition584`（只读勘察/设计；主检出只读，无 worktree/构建/栈/commit）
- 报告：[REPORT.md](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md)（281 行）+ `capability-table.csv`（30 项）
- 验收：**PASS（勘察/设计段）**；实现未做（S2/S3 起）

## 一、抽查锚点（lead 亲核）

| 锚点 | 核对结果 |
|---|---|
| `legamedesign/compile_card.go:473-484` runtime_slots.preload | 属实：编译写 preload；**消费者只有 `edu/lesson_card.go:770-795` 的校验**，无生产装配 |
| `chat/edu_jam_chat.go:849-940` | 属实：只 observe 工程，不建轨/不载 MIDI/不实例化插件 |
| `PluginRackControlService.cpp:3217/3708/3789` | 属实：instantiate/delete/rack_add_node 命令在位 |
| `plugin_load_preset` 全仓 | **0 命中**；preset 切换今日只能参数级/加载删除插件 |
| `CommandDispatcher.cpp:3283/3301/3331` | 属实：play/transport_set_loop/seek 在位 |
| `capability-table.csv` | 30 行，表头=能力项/现有/缺口/最小改法 |

## 二、结论

- 当前试听/返听全部是“MIDI 源 → 离线渲染 wav → manifest → `audio_file_path` → `/agent/lesson/audition/*` → 内核 `audition.play_material`（Audition Preview Plane 播文件）”；成曲两版也是离线 wav。**不经工程轨/transport/乐器/FX**。
- 内核已有：`add_track`、`import_midi_to_track`、音符 CRUD、`instantiate_plugin`、`set_plugin_param`+参数读回、`rack_add_node`（尾插串接 instrument→FX→RACK_OUTPUT）、`play/stop/seek/transport_set_loop`；527/513/516 等有真栈证据。**缺的是装配面与试听 runtime，不是内核能力**。
- 三大缺口：①设计源/卡无 instruments/fx_chains/audition（需扩格式+侧车）；②运行时无装配执行器（preload 无消费者；不建轨/不载 MIDI/不实例化插件/不 transport）；③运行期换 FX 无编排面/无现役证据；preset 切换无内核命令（291 未实现、Surge 未测）。
- 关键坑：平铺插件链恒插 index0、`move_plugin` 废弃 → 必须走 rack 或逆序；`delete_plugin` 对 rack 内节点未证；无 bypass 命令；播放中换插件有加载窗口/爆音风险。

## 三、设计裁决（lead）

1. **试听 = 通用 flow 节点可选 facet**，不新增环节类型；不新增课程专用字段。
2. **不改 `vit.level_card.v0` 本体**：设计源补 `workspace.tracks[].instrument/fx_chain` + `flow.nodes[].audition`；编译产物 = 现有卡 + 侧车 `vit.legame_audition_plan.v0`（秒域、轨/乐器/FX/节点 source/transport/switchable；缓存键含侧车哈希）。
3. **写边界采用方案 B**：CAP-BRIDGE 的 `audition-midi` 闭包只登记“只读 + transport 控制”（get_project_state/list_tracks/get_midi_clip_notes/play/stop/seek/transport_set_loop）；装配/换 FX（add_track/import_midi_to_track/instantiate_plugin/rack_add_node/delete_plugin/set_plugin_param）走新增 `runtime_operations` 段，**不进 write_boundary/LLM 写面**。这是 S1 格式草案与 S2 编译的约束。
4. `switchable.kind` v0 只接受 `fx_load`；`instrument_preset`（无 `plugin_load_preset`）与 `fx_bypass`（无命令）先 W 诊断，不假装可用。
5. 命名 `legame.*` 先行：`vit.legame_audition_plan.v0`、`/agent/legame/audition/*`、`agent/internal/auditionnode`；lesson 名保留别名一轮。

## 四、最小可验证切片（S3）

`add_track`+`import_midi_to_track`（527 保真审计）→ rack 挂 Surge + soft-keys 10 参读回 → `rack_add_node` 挂 Pro-R（断言 instrument→FX→RACK_OUTPUT 边）→ `transport_set_loop`+`seek`+`play`（RTLEVEL 与离线峰值双出声证）→ 停播删 FX+挂第二 FX 再播。探针 `scripts/audition_midi_smoke.py/.ps1`，C++ 零改动；plain 链仅作对照（插入序坑）。最大不确定处=播放中换插件；失败退化为“停播换 FX 再播”，回执写明。

## 五、边界与后续

- wav 保留：内核对文件试听面、离线导出/对照、符号面、用户导入音频；必须淘汰的是“作为课程试听入口”的 `audio_file_path`/`reference_melody_audio_path`/`material-wav-manifest`/`/agent/lesson/audition/*` 课程依赖。
- 未查清：播放中换插件/rack 内删节点稳定性、master FX、Surge VST3 program list、实时出声最佳断言、wav↔MIDI 逐字节映射、Godot 前端现状；按报告 §7 接受。
- **前置修复**：`chat/edu_jam_chat.go:1699→1725` 自递归在 S3 接线前必须修掉（583 裁定已登记）。
- 后续：S1 格式（在跑）→ S2 编译侧车/装配输入 → S3 runtime + 真栈切片 → S4 淘汰 wav/切 FX/A-B/返听 → S5/S6 汇合/DefaultCourse 退场。
- 本卡关闭；不改 583/603 的口径。

## 补记（604，2026-12-02）

- 用户更正：**材料不限于 MIDI**，音频（原曲音频等）也是正式材料；本次实验用 MIDI，但格式按用户设计需求选择。
- 604 确认：audio 材料命令链现成（`import_media_to_track` 等），差异=无乐器/无 SMF 读回/需媒体自包含；答题轨返听定位现成（`AnswerClip`），缺的是答题轨挂乐器+FX+transport 的运行编排。
- 口径以 [604 裁定](2026-12-02-604-LEGAME-AUDITION-AUDIO-RETURN-1-pass.md) 为准：`source_kind` 四值（material_midi/material_audio/answer_track/track）、instrument 仅 MIDI、试听/返听不产 wav。
