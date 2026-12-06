# 2026-12-06 FIX-AUDITION-CLICK-PER-AUDITION-1：试听按节点/试听声明触发节拍器

- 发卡：lead（用户 2026-12-06 14:5x 手测：对话流试听面板听材料完全没拍点；内核 set_click=true 但每次 play 前被 set_click false）
- owner：`exec-click1206`
- 依据：用户 2026-12-06 裁定——节拍器按试听需求启用，不是全局一开全关；学生/agent 临时切换与面板触发按钮暂不做，本次先做 per-audition + 运行期只读；DAW 工具栏 click UI 后置。
- 基线：main `049cce73e`；worktree `D:/Vit_DAW_wt_fixaudition` / branch `pc-click-per-audition-1206`

## 现象与根因

- s1–s4 进入时 `click_enabled=true`，kernel `CLICKTRACK active=1`；但每次 `play` 前紧接 `set_click false`，停后 `set_click true`。
- 12-05 repair2 的 `muteClickForAudition` 被套在 course/material/answer 三条试听路径；课程面板唯一播放入口=试听，故永远听不到拍点。
- s7 `choice_listen_click` 题面要求「循环放切分节奏例第 1 小节，同时出节拍器拍点」，被此静音打破；与 12-05 `FIX-AUDITION-EXCLUSIVE-1` 的「材料试听按 step.click_enabled」口径冲突。

## 口径（用户裁定）

1. click 是节点/试听属性，不是全局开关。节点级 `click_enabled` 保留；新增 `auditions[].click`（可选 `*bool`，缺省继承节点）。
2. 运行期只读：学生/agent 本次不做切换；面板不做触发按钮；DAW 工具栏 click UI 后置。
3. 节点 `locks` 含 `metronome` 时，`auditions[].click` 必须与节点值一致，否则 E。
4. answer/practice 返听不在本卡：保留现状（临时静音），不扩面。

## 目标

- 课程/材料试听起播按 effective click 设置：audition click 有值用值，无值用节点 `click_enabled`；停止/切步/失败恢复节点值。删除 course/material 路径的全局 mute。
- 前端试听卡显示只读「节拍器：开/关（本试听）」；不加按钮。
- 旧文档/旧 design 源无 `auditions[].click` → 行为=继承节点，解析不变。

## 文件域

- `agent/internal/legamedesign/{types,validate,format_*}.go` + testdata/fixtures
- `agent/internal/legameassembly/*`（compile bridge 携带 click）
- `agent/internal/lessonbank/*`（PayloadMaterial 增 click）
- `agent/internal/lessonrun/engine.go`（payload 透传）
- `agent/internal/chat/lesson_audition_course.go`、`legame_audition_material.go`（删 mute；按 effective click 设定/恢复）
- `agent/webui/src/lesson/*`（只读 chip；不加按钮）
- 测试：零栈 Go + webui 单测；真栈腿 lead 亲跑（s1/s7 试听耳听）
- 不改：practice answer 返听、DAW 工具栏、SF2 音色面、design.v2 内容

## 验收

- `go build ./...` 0；`go test ./...` 0；webui `npm run test` / `npm run build` 0。
- 零栈：s1 click=true 试听 → 无 `set_click false`（或 `set_click true`）；s7 click=true 同；click=false 试听 → `set_click false`；audition click 缺省继承节点；locks 矛盾 E；旧文档解析不变。
- 真栈：s1/s7 试听能听到拍点；click=false 的试听无拍点；停后不残留异常；不回归 12-05 切步停试听。
- 回执 ≤15 行，完整证据 `coord/runs/FIX-AUDITION-CLICK-PER-AUDITION-1/`。

## 停止条件

- 若 `play_ref` 请求无法唯一解析当前 audition（同 ref 多条）→ 停，带证据上交；可改为前端 payload 携带 effective click，但需先报。
- 若删除 mute 会破坏 12-05 的切步停试听/互斥 → 停，报告。
- 若需要改 answer 返听或 DAW UI 才能完成 → 越界，停。

## 执行回执（2026-12-06）

- 分支 `pc-click-per-audition-1206` commit `832c4cfad`；main merge `b27e3c086`。
- 改动：`auditions[].click` + 装配 effective + payload/前端只读 chip + `play_ref`/legacy 请求携带 + 服务端请求优先/本次步回退/未知零命令 + 停/切步/播尽恢复；answer/practice 返听不变。
- 门禁：`go build ./...` 0；`go test ./...` 0；webui `npm run test -- --silent --maxWorkers=4` 152 文件/1646 测试 0；`npm run build` 0。
- 未做：学生/agent 临时切换、面板触发按钮、DAW 工具栏 UI（按用户裁定后置）；真栈 s1/s7 耳听待 lead/用户。
- 证据：`coord/runs/FIX-AUDITION-CLICK-PER-AUDITION-1/`。

## 决策验收（lead，2026-12-06 晚）

- 随用户冻结裁定收口（HEAD `9cfc8964f` 为展演线完成版）；本卡回执列的真栈耳听 / 浏览器腿未单独执行，不记为真栈 PASS。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
