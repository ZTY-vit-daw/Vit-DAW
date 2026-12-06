# 562 LESSON-ANSWER-CLIP-RELOAD-1：刷新或重进步后，编辑器找不到本题已建的片段

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗（gate 时开卡，次日派发）
- 派发确认：主管开卡（560 在真实链路上的缺口；不用用户定）。
- 验收负责人：lead；真栈复验由 lead 做。
- 优先级 / 依赖：P0（第二道子题刷新后无法继续作答）/ 560（已合入 `8a2a44273`）。

## 现象（2026-11-29 22:38，用户现场只读 + lead 复盘）

560 让 `PracticeStep` 按本题判定窗口选片段，依赖 `/agent/ui/state` 片段行的 `start_beats` / `length_beats`。真实链路上这两个键**没有出现**：

- 现场 `/agent/ui/state` 答题一轨的片段行键：`active_take_id, asset_job_id, asset_ref, asset_state, clip_id, clip_state_revision, clip_type, end_seconds, ghost_state, id, length_seconds, name, offset_in_source_seconds, start_seconds, take_stack_id, track_id, warp_state`——没有拍字段。
- 内核 `get_project_state` 的片段行**有** `start_beat` / `end_beat` / `length_beats`（内核日志实证；`lessonrender/reader.go` 用的就是它）。

所以：`clipForWindow` 找不到任何片段 → 刷新页面或相位切换重进这一步后，编辑器不绑定本题片段，重新显示「新建片段（第 8–16 拍）」；再点会试图在同一位置再建一个片段。

560 的真栈端到端之所以通过，是因为那一次是从「没有片段」开始、经新建回执直接绑定的，没有走「按窗口找已有片段」这条路；lead 的复核没覆盖刷新路径。

## 根因（读码）

`chat/server.go` 的 `uiStateProjection` 在 560 加的拍披露，只在传入的片段行本身带 `start_beat` 时才生效；而 `handleUIState` 的行来自 `harness.UserStateSummary`（影子状态，只有秒），拍字段在更上游就没有。零栈单测直接喂了带 `start_beat` 的行，所以是绿的。

## 目标（二选一，执行侧先勘察再定，回执说明理由）

- **甲：UI 状态片段行带上拍位置**。让 `/agent/ui/state` 的片段行真实带 `start_beats` / `length_beats`：从内核 `get_project_state`（有拍字段）取，按 clip id 合并；注意 ui/state 每 3 秒被轮询两次，不能每次都打内核——按工程修订（`clip_state_revision` 等）缓存，或在影子状态刷新时一并带出。不得用秒乘速度反推（速度可变）。
- **乙：新增只读接口 `GET /agent/lesson/answer_clip`**：引擎按步的 `AnswerTrack` + `JudgeWindow` 返回 `{clip_id, start_beats, length_beats}`（走 `lessonrender` 的读缝），`PracticeStep` 进入时调一次；找到就绑定，没找到才出占位与新建。内核读只在进步时发生一次。

无论哪种，560 的「新建后经回执直接绑定」保持不变。

## 文件域

甲：`agent/internal/chat/server.go`、`agent/internal/harness/`（影子状态的片段行）及其测试、webui 不动。乙：`agent/internal/lessonrun` / `lessonrender`（只读查询）、`agent/internal/chat/server.go`（路由）、`agent/webui/src/lesson/{lessonApi.ts, steps.tsx}` 及测试、e2e mock。先勘察给出锚点再实现。

## 自动门

- 先红后绿：用**真实形状**的行做测试——零栈测试的输入必须照内核 / 影子状态的真实键来写，不许喂带目标键的合成行。
- `agent/` 下：`go build ./...`；`go vet` 相关包；`go test ./internal/lessonrun ./internal/lessonrender ./internal/chat ./internal/harness -count=1`。
- `agent/webui` 下（如改）：`npm run test`；`npm run build`；五条 e2e。
- **真栈验收（lead，放行条件）**：第二道子题建片段、写音、写入内核 → 刷新页面 → 编辑器仍绑定本题片段、音符还在；相位切到音高后同样绑定。

## 停止条件

需要改内核；影子状态无法拿到拍位置且乙的内核读会阻塞轮询；既有断言必须弱化。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（同 561 线；付费 flash-worker）。PC / ZCode 主管会话派发。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（派发时快进到 main `b4ce79436`）。
- **零栈**：无启栈权。e2e 只用 18781–18785。
- **方案口径（派发时钉住）**：主管倾向**乙**——新增只读接口 `GET /agent/lesson/answer_clip`，进步时调一次。它不碰每 3 秒轮询两次的 `/agent/ui/state` 热路径，也不需要按工程修订做缓存。执行侧仍先勘察：若发现乙不可行（例如 `lessonrender` 的读缝拿不到片段行，或进步时的内核读会阻塞），改走甲并在回执写明理由。
- 文件域（乙）：Go `internal/lessonrun` / `internal/lessonrender`（只读查询）、`internal/chat/server.go`（路由）；webui `src/lesson/{lessonApi.ts, steps.tsx}` 及测试；e2e mock（`lessonMockScript.mjs`、`mockAgentServer.mjs`）与 `e2e/lesson-conversation-practice.e2e.mjs`。走甲则按卡面「甲」的文件域，webui 不动。
- 测试输入照真实键形状写（560 的教训：不得喂带目标键的合成行）。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（scoreedit553）：commit `b5b4a59b5`（11 文件），勘察后落地**乙方案**——新增只读接口 `GET /agent/lesson/answer_clip?project_path&project_uuid&step_id` → `{ok, step_id, answer_track, window, found, clip_id, track_id, start_beats, length_beats, reason?}`；引擎按步的 AnswerTrack + JudgeWindow 从内核轨面找本题片段，`PracticeStep` 进入时查一次；不碰 ui/state 轮询热路径；560 的 uiState 拍匹配保留为回退。测试夹具照内核与影子状态的真实键集合写。执行侧门禁全 0。
- **验收（lead）：零栈腿 PASS，合入 main `a6d30bc67`**；主管复跑 Go 四包 build / vet / test 与 vitest 123 文件、build、五条 e2e 全 0（[裁定](../../rulings/2026-11-30-562-LESSON-ANSWER-CLIP-RELOAD-1-pass.md)）。
- **真栈放行条件满足**（产品入口 main `76480cc99`，手测包 A 副本）：写入内核 → 刷新 →「保存并切换」→ 仍绑片段 1020、三个音原样；`answer_clip` 恰一次返回 `found:true`；节奏通过进入音高相位后仍绑定、8 个音在。日志 `coord/runs/HANDTEST-20261130/final-76480cc99-r2.log`。
- 真栈上弄清的语义（非缺陷）：「写入内核」不保存工程文件；刷新后在治理确认里选「直接切换」会丢未保存的片段，要保住须选「保存并切换」或先保存。
- 登记：前端在途回执未按步号校验（毫秒级窗口，人工触发不了，展后加固）；新接口并入 548 第二步的答案面审计。
