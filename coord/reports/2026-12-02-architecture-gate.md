# 2026-12-02 架构主线 gate（S1–S4）

- 时间：2026-12-02 23:1x
- 结论：**S1–S4 全部 PASS，今日 gate 通过**；`main 06e775d61`（**未 push**）。
- 范围：用户 2026-12-02 裁定「按展后阶段全速做；Edu 1.0 包只作展演保险备案；legame 架构重排 + 试听/返听=DAW MIDI 轨+乐器/FX+transport 最优先；材料不止 MIDI」。
- 工作树：产品代码无未提交改动；仅 `VitApp/Workspace/Settings.xml`、`default_project.xml` 运行时状态为 M（真栈还原值，不提交）。栈空闲、端口 free、无 active 执行 agent。旧 `coord/runs/2026-11-28/29/30-gate` 等未跟踪历史工件非本轮产生，未动。
- 未 push（用户决定）；Edu 包未重出（保险备案，不重建）。

## 一、交付（全部合入 main）

| 步 | 卡 | 裁定 | 结果 |
|---|---|---|---|
| S1 格式 | 603 LEGAME-FORMAT-V1-1 | [ruling](../rulings/2026-12-02-603-LEGAME-FORMAT-V1-1-pass.md) | `vit.legame_design.v0` 扩 instruments/fx_chains/audition(source_kind 四值)/persona/asks/runtime_operations、materials.kind=audio、必需段最小化/白页；校验器+四示例；旧 v0 仍通过 |
| S2 编译 | 605 LEGAME-COMPILE-AUDITION-1 | [ruling](../rulings/2026-12-02-605-LEGAME-COMPILE-AUDITION-1-pass.md) | 侧车 `vit.legame_audition_plan.v0`（乐器/FX/轨/节点/audio_clip/answer_track/runtime_ops/缓存）；卡 v0 本体未动；旧 design.v1 卡 sha 不变 |
| S3a 返听 | 606 LEGAME-AUDITION-RETURN-RUNTIME-1 | [ruling](../rulings/2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1-pass.md) | `auditionnode` + `/agent/legame/audition/*` + 实践步「听听我写的」；真栈 R1 PASS |
| S3b 材料 | 607 LEGAME-AUDITION-MATERIAL-RUNTIME-1 | [ruling](../rulings/2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1-pass.md) | material_audio/material_midi/track；侧车加载/资产 sha/HTTP；真栈 audio+MIDI PASS |
| S4 课程接入 | 608 LEGAME-AUDITION-COURSE-WIRING-1 | [ruling](../rulings/2026-12-02-608-LEGAME-AUDITION-COURSE-WIRING-1-pass.md) | 课程 ref→MIDI/audio 源；`play_ref/stop_ref/status_ref`；webui 切新端点，课程 UI 不再调 wav；真栈 PASS |

- 前置审计：[583 PASS](../rulings/2026-12-02-583-LEGAME-GENERIC-AUDIT-1-pass.md)、[584 PASS](../rulings/2026-12-02-584-LEGAME-AUDITION-MIDI-1-pass.md)、[604 PASS](../rulings/2026-12-02-604-LEGAME-AUDITION-AUDIO-RETURN-1-pass.md)。
- 架构事实：两条线仍并存；`DefaultCourse()` 21 步/8 kind/四判定器**未退场**（S5/S6 未做），但格式/编译/运行时/课程试听接入已通。

## 二、门禁

| 门 | 结果 | 证据 |
|---|---|---|
| **main 全量 `go test ./...`** | **exit 0；115 包 ok / 0 fail** | [go-test-all.log](../runs/2026-12-02-architecture-gate/go-test-all.log) |
| S4 零栈门禁 | `go build ./...` 0；`go vet` 三包 0；`go test ./internal/lessonbank ./internal/lessonrun ./internal/chat` 0；`npm run test` 143 files / 1560 tests 0；`npm run build` 0；五条课程 e2e 0 | `coord/runs/608-LEGAME-AUDITION-COURSE-WIRING-1/` |
| S4 材料 e2e | PASS；`play_ref=3/stop_ref=1/status_ref=3/legacy=0` | `coord/runs/2026-12-02-repair-stack4/lead-608-material/` |
| 真栈 R1（S3a） | AnswerClip track 1007/clip 1020/[8,16]；Surge 1025 + 10 参；RTLEVEL −18.58/−22.42 dB；零 wav | [STACK2-RESULT](../runs/2026-12-02-repair-stack2/STACK2-RESULT.md) |
| 真栈材料（S3b） | audio 原曲 −12.04 dB（无乐器/FX 1042/切 1046）；MIDI −18~−24 dB（Surge 1054/10 参）；零 wav | [STACK3-RESULT](../runs/2026-12-02-repair-stack3/STACK3-RESULT.md) |
| 真栈课程（S4） | pitch-repeat-v2（1055/1058/1062/10 参/6.136s/−19.22 dB）、rhythm-even（1063/1066/1070/10 参/10.909s/−18.83 dB）；零 render/play_material/legacy | [STACK4-RESULT](../runs/2026-12-02-repair-stack4/STACK4-RESULT.md) |
| 拆栈还原 | 五进程停/六端口 free；recents `0D8F…` / Settings `72F0…` / default_project `2F08…` 哈希一致 | stack2/3/4 各窗 |

## 三、边界（如实）

- **S5/S6 未开始**：课程仍是 `DefaultCourse()` 21 步/8 kind/四判定器；unit2 还没写成设计源；这是最后、最大的一块。
- **前端就绪位仍按 payload `audio_file_path`**：纯 MIDI 且无 wav 渲染件的 ref 面板不出试听按钮（S5 改成源解析可用性披露）；S4 真栈用端点探针验证 runtime。
- s19 成曲两版仍 legacy wav（S4b 可选：同轨切链/A-B）。
- 音频媒体仍 `reference_original`（`audio_self_contained=false`）；装配轨不自动删；MIDI 默认 513 soft-keys。
- 单次真栈 PASS 不等于稳定性；耳听音色/音乐性留用户/lead。
- S1 格式是 **additive 草案**（`coord/decisions/2026-12-02-legame-format-v1-draft.md`），未覆盖冻结的 `docs/LEGAME_DESIGN_CONTRACT_V0.md`；S8 才做产品内格式入口。

## 四、下一会话

- **建议新开会话接 S5/S6**（本会话 172M token，已过长）；入口：`coord/decisions/NEXT-SESSION-BRIEF.md` 顶部「架构主线 S1–S4 PASS」+ `POOL-INDEX` + 583/584/604/603/605/606/607/608 裁定。
- 顺序：**S5** unit2 写成设计源（课程文档成为 legame 文档；ref 用设计源 materials 表达；前端就绪位改源解析可用性）→ **S6** `DefaultCourse()`/8 kind/四判定器退场、判定并入登记表。
- 可选：S4b s19 同轨切链/A-B；S7 素材/包统一；S8 格式入口；S9 `lesson`→`legame` 软迁移。
- 不做：Edu 包重建（保险备案）；Mac（用户去 Mac 派）；main push（用户决定）。
