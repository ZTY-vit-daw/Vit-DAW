# 607 LEGAME-AUDITION-MATERIAL-RUNTIME-1（S3b）：材料试听 runtime（音频/MIDI/工程轨）

- 发卡：lead（2026-12-02，架构主线 S3b）
- 依据：[606 S3a PASS](2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1-pass.md)；[584](../runs/584-LEGAME-AUDITION-MIDI-1/REPORT.md) §4；[604](../runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md) §1/§4 A1；S2 侧车 `vit.legame_audition_plan.v0` 已合入。
- 派发确认：已确认（用户明确：材料不止 MIDI，音频/符号等按设计需求；MIDI 使用路径要补齐）。
- 验收负责人：lead；真栈由 lead 跑。
- 优先级：**P0 架构 S3b** / 依赖 S2/S3a（已合入）。
- owner：`legamefmt603`（同线续任；worktree `D:/Vit_DAW_wt_auditionmat607`，分支 `pc-legame-mat-607`，基线 `43d9eaaea`）。

## 目标

消费 S2 侧车 `vit.legame_audition_plan.v0`，把 **material_audio / material_midi / track** 三种来源接到 `auditionnode`：

1. **material_audio**（原曲音频等）：
   - `runtime_operations.assemble_track`：`add_track`→`rename_track`→`import_media_to_track`（file 取侧车 `assets[].audio_clip.file`，按包相对路径解析；sha 校验，缺失 fail-honest）；
   - 挂 `fx_chain`（rack_add_node 尾部串接；无乐器）；
   - `transport{loop,start,end}` + `seek`/`play`；停播/切 FX 复用 S3a 的 stop/switch 语义。
2. **material_midi**：
   - `add_track`→`rename_track`→`import_midi_to_track`（MIDI 资产走卡 midi_reference/包路径）；
   - 挂 `instrument`（Surge/soft-keys 10 参读回）+ `fx_chain`；
   - 窗口/loop/play 同 S3a；改音重读可选。
3. **track**：已有轨；按侧车 instrument/fx_chain 补挂，不重建轨；只播指定窗口。
4. **加载/校验**：从工程包 `legame/cards/<id>.audition.plan.json` 或显式 plan 路径加载；校验 `schema_version`/卡 id/资产 sha；与卡/manifest 对齐。
5. **HTTP**：`POST /agent/legame/audition/material`（body：project/identity、plan/card id、node/source 或直接 source_kind + material/track）；`stop/status/switch_fx` 复用/扩；失败码中文；状态隔离。
6. **负向审计**：全路径零 `start_render`/零 `audition.play_material`（请求账+单测）；wav 只允许作为 audio_clip 的输入文件，不是试听渲染产物。
7. **探针**：`scripts/audition_material_smoke.py` + `.ps1`（A1 音频、MIDI 材料两腿；kernel+agent berth；**只写不跑**，lead 跑；A1 探针可按 604 §4 的 `import_media_to_track`→Pro-R→loop/play→切 FX）。

## 文件域

- `agent/internal/auditionnode/`（扩 Source/Plan/Player）
- `agent/internal/chat/{server.go,lesson_audition_return.go,legame_audition_material*.go}` + 测试
- `agent/internal/projectpackage/legame.go`（侧车读回；只读/小改）或 `agent/internal/legamedesign` 读侧车
- `scripts/audition_material_smoke.py/.ps1`
- `coord/runs/607-LEGAME-AUDITION-MATERIAL-RUNTIME-1/`
- **不改**课程文档/题库/`lessonrun` wav 调用点/scoreworkbench/内核/C++/webui；不改 S2 侧车格式（若需扩字段，先停手上报）。

## 自动门

- 先红后绿：auditionnode 三种 source 命令序列；plan 加载/sha 失败；audio 无乐器；MIDI 有乐器；track 不重建；零 render/play_material。
- `go build ./...`；`go test ./internal/auditionnode ./internal/chat -count=1`；`go vet` 两包。
- 现有 S3a R1 测试不弱化；A1/MIDI 测试用 temp 工程/假 send，不启栈。

## 停止条件

- 需要新内核命令/改 C++；侧车格式不够承载；audio 导入必须改 `media_copy_policy` 才能自包含（可先 reference_original + 包内相对路径，回执写明）；必须改课程文档/编辑器；测试必须弱化 → 停手上报。

## 端测边界

零栈单测；真栈 A1/MIDI 材料由 lead 按探针跑；“出声/音色”耳听由 lead/用户。S4 才把课程 wav 试听切换点删掉、接这套 runtime；S5 课程设计源化。

## 领取 / 回执 / 验收

- 领取：2026-12-02 22:35（UTC+8）；基线 `b3ff95259`（工作树领取时干净）；owner `legamefmt603`
  （S1/S2/S3a 同线续任 / DSH 实现子代理，PC）；分支 `pc-legame-mat-607`；
  worktree `D:/Vit_DAW_wt_auditionmat607`；任务板 `task-18`。
- 回执（完整证据 `coord/runs/607-LEGAME-AUDITION-MATERIAL-RUNTIME-1/README.md`）：
  - commit：`f17484e5d`（分支 `pc-legame-mat-607`，基线 `b3ff95259`）；本卡回执/归档 commit 紧随其后。
  - 三种 source 命令序列（单测/端点测试钉死）：
    **material_audio** = `add_track→rename_track→import_media_to_track{media_type:audio,start_time:0}`
    →（无乐器）→`rack_add_node(fx)×槽位`→`[transport_set_loop]→seek→play`；**material_midi** =
    `add_track→rename_track→import_midi_to_track{start_time_beats:0}`→`rack_add_node(乐器)`
    →`set_plugin_param×10`（读回 Δ≤1e-3）→`rack_add_node(fx)`→transport；**track** = 只读
    `get_project_state` 按侧车轨名定位（**零 add/import**）→补挂 instrument/fx→transport；
    stop=`stop→transport_clear_loop`；switch_fx=停播→[delete_plugin]→rack_add_node→再播
    （删节点不可用=降级保留旧 FX+回执 degraded）。全程零 start_render/零 audition.play_material。
  - plan 加载：新增 `projectpackage.LoadLegameAuditionPlan`——工程包自动定位
    `legame/cards/<id>/<id>.audition.plan.json` + 编译 manifest 对齐（audition_plan_file/sha256/
    card_file）+ 资产逐个 sha256 对账；显式 `plan_path` 模式亦校验 schema/card_id/produces/资产 sha；
    **侧车 v0 格式未改**。负向：侧车缺失=404 `audition_plan_missing`；schema/card id/produces
    非法=422 `audition_plan_invalid`；资产缺失/sha 不符=422 `audition_plan_asset_mismatch`；
    answer_track 材料端点 422（指向 S3a R1）；audio+instrument 冲突 422；已有轨找不到 409 中文；
    End=0 无 clip 长度=422 窗口未定尾（不猜）。
  - HTTP：`POST /agent/legame/audition/material` + `/material/{stop,status,switch_fx}`；同键重播复用
    已装配轨（不重复 add_track）；状态键 project_uuid|card_id|node|source|material|track 隔离；
    回执含 plan_sha256/track/clip/instrument/params_verified=10/fx/window/is_playing/commands/
    `produces_audio_asset=false`/`audio_self_contained`。
  - 探针（lead 跑；执行侧不启栈）：`scripts/audition_material_smoke.py`（A1-audio + A1-midi 两腿 +
    RTLEVEL 非静音 + agent 日志零 wav 面）+ `scripts/run_audition_material_smoke.ps1`（RUNBOOK，
    未授权 exit 3、recents 快照/还原 sha256 亲证、lease 记录、每次新 run 目录）。
  - 命令 exit code：`go build ./...` **0**；`go test ./internal/auditionnode -count=1` **0**；
    `go test ./internal/projectpackage -count=1` **0**；`go test ./internal/chat -count=1` **0**
    （全包 ~155s）；`go vet -unsafeptr=false` 三包 **0**；S3a R1 定向 `go test -run
    'TestLegameAudition|TestEduJamSessionCardLegacy' -v` **0**（606 断言未弱化，见 green 日志）。
  - 红→绿：基线缺失红证 `red-baseline-absence.log`（基线无 material runtime/端点/侧车加载器，
    新测试在基线必然 build-fail）；实现后 `gate-*.log` 全绿。
  - 未做/风险：侧车 v0 不改 → instruments 无 params 字段，MIDI 材料默认 513 soft-keys 10 参
    （非 Surge 插件只挂载不猜参）；`fx_chains[].slots[].params` 本卡不应用（回执
    fx_params_not_applied 披露）——扩字段需先停手上报；audio 走 reference_original，
    `audio_self_contained=false`（媒体未复制进包，工程移动风险留 S4/S5）；track 来源窗口须侧车给定；
    真栈 A1/MIDI 材料未跑（执行侧不启栈），耳听/RTLEVEL 真值待 lead 真栈确认；不改课程文档/
    题库/lessonrun wav 调用点/scoreworkbench/内核/C++/webui。
- 验收：**PASS**（lead，2026-12-02；零栈 + 真栈 A1-audio/A1-midi）。裁定见 [2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1-pass.md](../../rulings/2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1-pass.md)。真栈证据：[STACK3-RESULT.md](../../runs/2026-12-02-repair-stack3/STACK3-RESULT.md)：原曲音频 −12.04 dB（无乐器/FX 1042/切 FX 1046）、MIDI 参考 −18~−24 dB（Surge 1054/10 参）；两腿 play/stop；零 render/play_material。

