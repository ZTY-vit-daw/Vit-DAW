# VERSIONB-ARRANGE-1：成曲 B 版真编配（方案 A）

- 发卡：lead 主管决策流 / 2026-11-26 晚（用户裁定方案 A：B=真编配版，非只换音色）
- 领取基线：`aa9481d68`（main）
- worktree / 分支：`D:/Vit_DAW_wt_versionb1` / `pc-versionb-1`
- 文件域（只准动这些）：`agent/internal/lessonrender/**`（renderer/新增编配模块 + 测试）、
  `coord/runs/LESSON-E2-STACKWINDOW-1/VERSIONB-ARRANGE.md`（新增实现说明；可选）
- **禁动**：`agent/internal/chat/**`、`agent/internal/lessonrun/**`、`VitApp/**`、内容 YAML、其他 worktree

## 背景

S19 双版现状：同一段学生作答（答题三 16 拍）用两种 Surge 音色各渲一遍（A=soft-keys，B=EP1）。
用户裁定升级：**B 版要有可听出的编配差异**（不是只换音色）。内核命令面已具备：
`insert_midi_clip/add_midi_notes/add_track/rename_track/set_mute/import_midi_to_track/
set_plugin_parameter/start_render/delete_track`（见 CommandDispatcher.cpp 与现有 renderer.go 的用法）。

## 目标

在现有 `lessonrender.Renderer` 里给 **version B** 增加确定性编配配方（A 版保持原样）：

1. 主旋律：沿用现有渲染色轨 + Surge 预设（B 的 preset 仍来自 `lessonDefaultVersionBPreset`）。
2. **加一轨低音**：由学生音符按确定性规则生成（例如每小节根音=该小节首音低八度，时值=小节长）。
3. **加一轨和声垫**：由学生音符首音构三和弦（根音+三度+五度，低八度），每两拍或每小节换一次。
   （不用鼓：本机无鼓音源；用低音+和声垫即可听出“编配”）。
4. 混音渲染：三轨同时非静音、其余轨按既有 mute 台账纪律处理；`start_render` 出 wav；
   渲染后清理新增轨（A6 纪律：渲染轨零残留、逐轨台账还原）。
5. 失败诚实：任一轨创建/写音/渲染失败 → 返回错误并披露阶段；不得产出“静音也报成功”。

## 验收（零栈单测；真栈由 lead 跑）

- `cd agent && go build ./... && go test ./internal/lessonrender -count=1` 全绿。
- 新增单测：B 配方生成的音符满足确定性规则（低音=小节首音低八度、和声=根/三/五）、
  与 A 的产物指纹不同（同一学生音符输入）、渲染轨台账清理调用序列正确、失败注入返回错误。
- 不启动内核/agent/真栈。

## 停止条件

- 需要改 `lessonrender` 之外的文件才能继续 → 停并回报最小改动建议。
- 同断点两连败 → 停（§8）。

## 回执（≤12 行）

基线/分支、实现文件、命令与退出码、断言清单、B 编配规则摘要、未做边界。

## 回执（versionb1 / 2026-11-26）

- 完成：worktree `D:/Vit_DAW_wt_versionb1` / 分支 `pc-versionb-1`，commit `503c2a219`（基线 `05ed03f6a`；未 push）。
- 实现：`lessonrender/arrange.go`（新增编配规则）、`renderb.go`（新增 B 三轨管线）、`renderer.go`（B 分支接线 + restoreLedger 三轨按名兜底）、`lessonrender_test.go`（fake 命令台账/失败注入/内容派生 wav）、`versionb_test.go`（6 测试）。
- 自验：`cd agent && go build ./...` exit 0；`go test ./internal/lessonrender -count=1` exit 0（20 tests 全 PASS）；`go test ./internal/lessonrun -count=1` exit 0。
- B 规则：melody=学生音符原样；bass=每小节首音低八度、起点=小节起点、时值=小节长；harmony=每 `min(小节长,2)` 拍窗口首音构大三和弦（根/三/五各低八度基准）。三轨均套 `VIT_LESSON_VERSION_B_PRESET`（不挂乐器则无声，装配未改）。
- 清理：一次 `start_render` 后按建轨序 delete 三轨（旋律→低音→和声）→ 按账还原 mute → restoreLedger 轨数/mute 终值亲证；失败路径同清理（created_tracks 逐条披露）。
- A 不变：`renderOne` 未改；`TestRenderPairVersionACommandSequenceUnchanged` 以命令级 golden 锚定 A 段逐条不变（含 10 个 soft-keys 参数与 version_a.wav）。
- 失败诚实：低音/和声 SMF 先落盘自检（mutation 前）；import/add_track 注入失败返回 *lessonrun.Error 并披露轨道名+阶段，零残留、mute 还原。
- 断言清单：低音规则、和声规则、非法拍号 fail-closed、A/B wav 指纹不同、清理调用序列、两类失败注入、A 命令序列。
- 未做边界：全为零栈 fake 内核，未跑真栈/内核/LLM——三轨真实发声、3×Surge 装载时长、听感/时长/混音电平未证；低音/和声沿用同一 B 预设（无独立 bass/pad 音色）；和声固定大三和弦；越界音跳过计数。真栈验收点见 `coord/runs/LESSON-E2-STACKWINDOW-1/VERSIONB-ARRANGE.md`。

## 主管验收（2026-11-26 晚）

- 验收通过：文件域未越界、主管独立复跑构建与测试全绿、diff 与回执一致。
- 分支已合入 main（merge commit 见 git log）；本卡移入 done。
