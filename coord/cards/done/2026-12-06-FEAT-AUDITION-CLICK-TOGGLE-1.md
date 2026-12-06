# 2026-12-06 FEAT-AUDITION-CLICK-TOGGLE-1：试听卡节拍器改为手动开关

- 发卡：lead（用户 2026-12-06 15:4x：既然卡片上已经有「节拍器：开/关」，干脆做成手动切换的开关）
- owner：`exec-click1206`（复用同线）
- 依据：用户 2026-12-06 裁定——学生/agent 需要能在试听面板临时切 click；先做面板手动开关；作者用 `locks: [metronome]` 锁定，锁定时开关只读。agent 聊天工具、DAW 工具栏 UI 不在本卡。
- 基线：main `41cd72b91`；worktree `D:/Vit_DAW_wt_fixaudition` / branch `pc-click-toggle-1206`

## 目标

把 `MaterialAudition` 里的只读 chip「节拍器：开/关（本试听）」改成**手动开关**：

1. 开关初值=本试听 effective click（装配层已算好，`click` 字段）。
2. 播放中切换：立即经 `/agent/invoke` `set_click {enabled}` 改内核 click（不重启试听、不打断 transport）；失败回退开关并显示原因。
3. 未播放时切换：只改本地状态，下一次试听请求携带新值。
4. 停止/切步/重播结束：开关回到本试听的文档默认值（临时性，不写文档）。
5. 节点 `locks` 含 `metronome` 时：开关禁用，显示「本步固定」；不得发命令。
6. 旧载荷无 `click`/无 `click_locked`：不显示开关，行为同现在。

## 数据链

- `lessonrun.StepConfig` 增 `ClickLocked bool`（来自设计节点 `locks` 含 `metronome`）；`legameassembly/design.go` 映射；旧 document 路径=false。
- `lessonrun.StepView` 增 `click_locked`；`TeachAudition` / `PayloadMaterial` 增 `click_locked`（可选；缺席=旧载荷）。
- webui `MaterialAudition` 增 `clickLocked?: boolean`；父组件传 `material.click_locked` / `step.view.click_locked`。
- 不开新服务端端点：播放中切换复用现有 `/agent/invoke set_click`（与 BeatPad 同面）；服务端的 `play_ref` 初始 click 与 stop 恢复逻辑不变。

## 文件域

- `agent/internal/lessonrun/{course.go,engine.go,teach_body.go}` + 测试
- `agent/internal/legameassembly/design.go` + 测试
- `agent/internal/lessonbank/payload.go` + 测试
- `agent/webui/src/audioPlayer/MaterialAudition.tsx` + 测试
- `agent/webui/src/lesson/{steps.tsx,questions.tsx,types.ts}` + 测试
- 不改：`design.v2` 内容、answer/practice 返听、DAW 工具栏、agent 聊天 allowlist、SF2 音色面、installer

## 验收

- `go build ./...` 0；`go test ./...` 0；webui `npm run test -- --silent --maxWorkers=4` 0；`npm run build` 0。
- webui 测试覆盖：开关初值/切换；播放中切换调 `/agent/invoke` 且不重播；未播放只改本地；锁定禁用零调用；停止回默认；play 请求带本地值。
- Go 测试覆盖：locks→StepConfig.ClickLocked→StepView/payload `click_locked`；旧文档 false。
- 真栈耳听：s1/s7 播放中关/开，拍点立即停/响；锁定步开关禁用；停止/切步回默认。
- 回执 ≤15 行；证据 `coord/runs/FEAT-AUDITION-CLICK-TOGGLE-1/`。

## 停止条件

- `/agent/invoke set_click` 在课程会话上下文不可用/需要确认链 → 停，报证据；可改专用端点但需先报。
- 需要改 `design.v2`、answer 返听、DAW UI 或 agent 聊天工具 → 越界，停。
- 浏览器级渲染断言缺失时，回执显式声明端测边界，不把单测当渲染面 PASS。

## 执行回执（2026-12-06）

- 分支 `pc-click-toggle-1206` commit `f6da08451`；main merge `c55d1fdad`。
- 开关：初值=effective click；播放中切换经 `/agent/invoke set_click`（不重播/不停 transport，回读 `click_track_enabled` 一致才翻值，失败回退+原因）；未播放只改本地、下次 play 携带；停止/播尽/接管回默认；切步由父组件重挂载重置。
- 锁定：节点 `locks: [metronome]` → `StepConfig.ClickLocked` → `StepView.click_locked` + `TeachAudition/PayloadMaterial.click_locked`；开关 disabled、「本步固定」、零命令；旧文档 false。
- 门禁：`go build ./...` 0；`go test ./...` 0；webui `npm run test -- --silent --maxWorkers=4` 152 文件/1657 测试 0；`npm run build` 0。
- 端测边界：jsdom React DOM 断言（渲染/交互/请求值/回退/锁定/停止回默认）；**无真浏览器 E2E/截图**，真栈耳听（s1/s7 播放中关开、停止/切步回默认）待用户/lead。
- 残留：当前 `design.v2` 无 `locks: [metronome]` 节点，锁定真栈需临时设计源/fixture；切换失败只回退开关、不补发补偿命令；服务端 stop 恢复「本次步值」，未来覆盖场景另卡。
- 证据：`coord/runs/FEAT-AUDITION-CLICK-TOGGLE-1/`。

## 决策验收（lead，2026-12-06 晚）

- 随用户冻结裁定收口（HEAD `9cfc8964f` 为展演线完成版）；本卡回执列的真栈耳听 / 浏览器腿未单独执行，不记为真栈 PASS。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
