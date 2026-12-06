# 607 LEGAME-AUDITION-MATERIAL-RUNTIME-1（S3b）验收裁定

- 日期：2026-12-02
- 卡：[607](../cards/done/2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1.md)
- 执行：`legamefmt603`；分支 `pc-legame-mat-607`；实现 `f17484e5d` + 卡 `9ee1f78e1`
- 合入：main `c63e18ef0` / `cf3fe87f2`
- 验收：**PASS（零栈 + 真栈 A1-audio/A1-midi）**

## 一、改动复核

- `agent/internal/auditionnode/material.go`：`MaterialTrackSpec`/`AssembleMaterialTrack`；audio=`add_track→rename_track→import_media_to_track`（无乐器）→`rack_add_node(fx)`→transport；midi=`import_midi_to_track`→`rack_add_node(instrument)`→`set_plugin_param×10`→fx→transport；track=已有轨定位、不重建。
- `chat/legame_audition_material.go` + `/agent/legame/audition/material{,/stop,/status,/switch_fx}`：显式 `plan_path` 或工程包 `legame/cards/<id>/<id>.audition.plan.json`；plan schema/card id/资产 sha 对账；`audio+instrument`/answer_track 走错端点/已有轨缺失/End=0 无 clip 长度均 fail-honest。
- `projectpackage.LoadLegameAuditionPlan`：工程包/显式两模式；S2 侧车 v0 未改。
- 探针 `scripts/audition_material_smoke.py/.ps1`（lead 跑）；S3a R1 断言未弱化。
- 零栈门禁：`go build ./...`、`go test ./internal/auditionnode ./internal/projectpackage`、`go test ./internal/chat`（154s）、`go vet` 三包全 0。

## 二、真栈证据（lead，REPAIR-STACK-3）

- 证据：[STACK3-RESULT.md](../runs/2026-12-02-repair-stack3/STACK3-RESULT.md)；run `coord/runs/607-LEGAME-AUDITION-MATERIAL-RUNTIME-1/stack-run_20261202_2303/`；探针 exit 0。
- **A1-audio PASS**：track 1034「原曲参考」/clip 1038；无乐器（params_verified=0）；FX 1042（Jeesonic EQ Pro）；window [0,2]s；is_playing；切 FX 1046 后继续播放；stop。
- **A1-midi PASS**：track 1047「MIDI参考」/clip 1050；instrument 1054（Surge）；params_verified=10；window [0,2]s；is_playing；stop。
- **RTLEVEL**：原曲参考 −12.04 dB；MIDI参考 −18.07~−23.84 dB；其它轨 −100；threshold −60；`verified=true`。
- **零 wav**：`start_render=0`、`audition.play_material=0`；音频材料走 `reference_original`（`audio_self_contained=false`，如实披露）。
- 环境：Pro-R 不在当前插件清单，FX 改用已安装 Jeesonic EQ Pro；探针 `/health`/BOM/驻留修正为脚本面（`daced5146`/`9b69fa328`）。
- 拆栈：五进程停、六端口 free；recents/Settings/default_project 哈希还原 `0D8F…`/`72F0…`/`2F08…`。

## 三、边界

- 真栈用**显式侧车 fixture**；工程包编译侧车/缓存导入未真栈（S4/S5）；`track` 来源未真栈；FX slot params 未应用（`fx_params_not_applied` 披露）。
- `audio_self_contained=false`：媒体未复制进包；移动风险留 S4/S5（可加 `media_copy_policy`）。
- 未改课程文档/题库/webui/`lessonrun` wav 调用点/scoreworkbench/内核；课程 UI 仍走 wav，S4 才切换。
- 单次真栈 PASS 不等于稳定性；音色耳听留用户/lead。

## 四、后续

- **S4**：课程材料试听切到本 runtime（ref→MIDI 材料/窗口），删课程 UI 的 wav `play_material` 调用点；成曲两版同轨切链/A-B；真栈耳听。
- **S5/S6**：unit2 设计源化；`DefaultCourse`/8 kind/四判定器退场；工程包侧车导入真栈。
- 本卡关闭。
