# KERNEL-GODOT-REFRESH-1：内核 clip 变更后 Godot DAW GUI 不回刷（用户手测 2026-11-21）

- 池序 463；P1；PC；发卡=lead（2026-11-21 VitShell 手测反馈）；派发确认=free 车道授权；验收负责人=lead（+用户复测）。

## 用户报告（原话意旨）

写入内核后 DAW GUI 上没有更新——怀疑只做了内核保存、忘了同步到 Godot 前端（钢琴卷帘/clip 视图不刷新）。

## 目标

1. **勘察**（Godot 前端仓 `D:/Godot/project/vit-daw-frontend`）：Godot 侧如何获知内核工程变化——事件订阅（ZMQ SUB 面）/轮询/仅用户操作触发重读？谱面工作台 apply（mutate_midi_notes/save 整段覆盖）后的变更事件是否在 SUB 面发布、Godot 是否订阅。
2. **修**：内核 clip 内容变更→Godot 活动视图（钢琴卷帘/clip）回刷。按勘察结论选最小面：Godot 订阅既有 kernel 事件流刷新选中 clip；或 apply 完成回执携带变更信号→宿主桥→Godot 刷新钩子（与 448 宿主域相邻，注意文件域边界——本卡限 Godot 前端仓+必要的 agent 披露字段只读消费）。
3. **验收**：Godot 侧验证方式按其真实构建面（勘察后如实记录）；真栈腿=用户手测（谱面改音→apply→Godot 卷帘立即可见）。

## 约束与验收

- 文件域：`D:/Godot/project/vit-daw-frontend`（独立 git 仓，单独提交消息含 463，**禁止 push**）+`coord/runs/KERNEL-GODOT-REFRESH-1/`；agent/内核侧原则上零改动（若勘察证明必须新增事件发布，停卡上交证据候裁定）。
- §12；回执≤15 行。worktree：Godot 仓内分支 `pc463-godotrefresh`。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 godotrefresh463）。
- 基线：Godot 仓 `D:/Godot/project/vit-daw-frontend` HEAD=`0f728874da9c1d6318975d4e573072bf08cdee3a`（main；即 448 宿主合入点）；status 含领取前既有改动（M extension/bin/vit_extension.windows.template_debug.x86_64.dll=448 遗留构建产物 + untracked 运行态目录），均不碰不提交。
- owner：免费车道执行子代理（GLM-5.3 flash 产线 godotrefresh463）／PC（Windows Git Bash）。
- 分支：Godot 仓内 `pc463-godotrefresh`（主检出直接开分支——仓内未跟踪运行态必须留原检出，分支隔离语义等价，提交仅含本卡 3 个 .gd 文件）。
- 执行进度/勘察/验证日志：`coord/runs/KERNEL-GODOT-REFRESH-1/`（PROGRESS.md、RECON.md、VERIFY.md、uistate_probe_20261121.json）。

## 回执（执行完成待验收，2026-11-21）

- 执行：godotrefresh463；Godot 仓分支 `pc463-godotrefresh` 提交 `f3e68ac`（3 文件 +204 行，未 push）；agent/内核侧零改动。
- 勘察结论（RECON.md 有 file:line 链）：内核 PUB 5556 对音符内容**无事件**（delta listener 仅挂 edit->state 根，VitDeltaProbe.h:55-74+VitHeadlessService.cpp:538；tracktion 音符为深层 ValueTree 不冒泡；MidiService/save 无 publish）→ 卡面选项①不成立；改走选项②的**只读披露消费**：agent 写类命令（apply_midi_note_patch RefreshAfter=true）后 harness 刷新 shadow 落 `latest_change` 回执（shadow/change.go + harness.go:1860-1896），经 `/agent/ui/state` 披露（UserStateSummary 不剥该键）；指纹输入含内核每 clip `clip_state_revision`（CommandDispatcher.cpp:947=clip 子树 XML 哈希，音符变更必变），实测在卷（uistate_probe）。
- 改动（Godot 仓 3 文件）：①`telemetry_manager.gd`：1.5s 轮询 /agent/ui/state，latest_change.change_id 边沿+回执过滤（kind=track 且 fields.path=clips，或 kind=project）→ 新信号 `agent_clip_content_changed` + 复用既有 `_schedule_project_refresh_from_delta` 防抖项目刷新；首轮播种防启动风暴；agent 不可达静默；env 开关 `VIT_GUI_AGENT_CHANGE_WATCHER_DISABLE`。②`PianoRollView.gd`：`vit_refresh_notes_from_kernel()`——可见性+编辑手势守卫（_note_drag_active/_grid_lmb_down/_clip_handle_dragging/_trimming_note_id）→清空+既有 `_schedule_ipc_fetch_midi_clip_notes` 内核真读；③`midi_timeline_2d_layer.gd`：`vit_invalidate_notes_cache_for_track()` 清预览缓存+既有调度逐 clip 重拉（原 apply_backend_midi_clips 缓存命中即短路=外部变更后预览永陈旧的缺口）。两消费面经 `_ready` 连 autoload 信号，track_ids 过滤；双宿主（VitDockRoot/legacy vit_control 均在 main_ui_controller 组）共用。
- 验收命令+退出码（VERIFY.md 全录）：`godot --headless --path . --import` exit 0（SCRIPT ERROR=0，两次）；三文件 `--check-only`（PianoRollView 零错误；另两件仅既有 VitDebugFlags script-mode 伪影——未改动文件 midi_clip_container.gd:123 同型佐证）；`VIT_SKIP_DEV_AUTOSTART=1 --headless --quit-after 180` 真实主场景启动 exit 0（autoload 全注册含新 watcher，SCRIPT ERROR=0）；GET /agent/ui/state 实测 15.6KB、latest_change 缺席=播种路径覆盖、clips 行含 clip_state_revision（链路输入在场）。
- 遗留/边界：①latest_change 触发的实弹验证=真栈腿，卡面既定用户手测复测（谱面改音→apply→卷帘立即可见），执行侧未注入真栈（栈所有权在用户手测窗）；②回执只到 track 粒度（clips 为指纹非逐 clip），卷帘/预览按行级重拉，开销=每次回执边沿每个 MIDI clip 一次 get_midi_clip_data（既有防洪调度约束）；③轮询滞后≤1.5s+0.22s 刷新防抖；④webui chat 路径与 mutation 桥行为未动，与新触发面双触发时靠既有 in-flight/pending 防抖收敛；⑤Godot 侧无自动化旅程烟测（JOURNEY-1 债），本卡以 headless 编译/装载/启动门+用户手测补足。
- 证据：`coord/runs/KERNEL-GODOT-REFRESH-1/`（PROGRESS.md 步骤日志、RECON.md 勘察、VERIFY.md 验证、uistate_probe_20261121.json）。
