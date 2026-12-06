# LESSON-OPEN-PARENT-1：父工程路径未知时打开播报不得整体失败

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 19:1x。来源：用户手测——新建乐局后进入工程，页面提示「agent 尚未装载工程上下文」，无法交互。
- 派发确认：用户 2026-11-27 18:41「继续工作」；本卡为演示/P0 入口阻塞。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 1–1.5 小时 / 无；零栈。

## 根因（主管亲核，证据链完整）

1. 新建乐局走 `/agent/lesson/document/create` → `lessonDocKernelCreator`（`chat/server.go:1446`）只调内核 `save_as_project`（未传 `project_name` 时不调 `new_project`）。
2. 内核 `save_as` 回执：`project_uuid=vitproj_c010…`、`parent_project_uuid=vitproj_ce9e…`（当前空白工程）。
3. UI 随后 `open_project` 打开新工程；Godot `start_page.gd` 发 `version.project_opened`（带 parent uuid）。
4. `Harness.applyExternalProjectOpened`（`harness.go:3272`）→ `shouldRecoverParentProjectHistory` 为真 → `history.RecoverMissingProjectFork("", ce9e, c010)` → `ProjectPathForUUID` 找不到 ce9e 的 workspace → 返回 `parent project path not found for UUID vitproj_ce9e…`。
5. 该错误被当成致命 → `/agent/invoke` 400 → workspace 未激活 → `projectService.fetchContext()` 抛「agent 尚未装载工程上下文」。
6. 证据：Godot 日志 `WARNING: start_page: Project History lifecycle notify failed: HTTP 400 result 0: parent project path not found for UUID vitproj_ce9e…`；agent 日志 `[timing] harness.invoke ... tool=version.project_opened status=error`；内核日志 `save_as_project` 回执含 parent。

## 目标

**父工程路径未知时，跳过父 fork 恢复并如实披露，不让打开播报整体失败。** 其余恢复错误保持致命。

1. 在 `applyExternalProjectOpened` 里，把 `RecoverMissingProjectFork` 的「parent project path not found for UUID …」这一类错误单独识别：
   - 不返回错误；
   - 结果里加 `"parent_history_recovery": "skipped_parent_path_unknown"`；
   - 日志 WARN 一行（含 parent uuid），不阻塞。
2. 其它错误（canonical 失败、fork 失败、session 失败）仍然原样返回错误（fail-closed 不变）。
3. 不改 `shouldRecoverParentProjectHistory` 的判定条件，不改 v2 快照的独立打开语义。
4. 不改 HTTP 契约；回执 additive 字段。

## 文件域

- `agent/internal/harness/harness.go`（仅 `applyExternalProjectOpened` 的父恢复分支 + 一个小 helper）。
- `agent/internal/harness/*_test.go`（新增用例；不改既有期望）。
- 越域（history 包、chat 建工程缝、Godot 宿主）先停卡上报。

## 验收（全 exit 0）

在 `agent/`：

1. `go build ./...`
2. `go test ./internal/harness -count=1`（或先 `-run 'Test.*(ProjectOpen|Parent|Opened)'` 再整包）
3. 新用例至少：
   - 父 uuid 有路径 → 行为不变（走恢复）；
   - 父 uuid 无路径 → 打开成功、`parent_history_recovery=skipped_parent_path_unknown`、无错误；
   - 父恢复的其它错误（可用注入/构造）→ 仍然返回错误（不得一并吞掉）；
   - v2 快照独立打开用例仍绿（既有用例不改）。

## 停止条件

- 需要改 history 包或 Godot 宿主；
- 既有 harness 测试必须弱化（不得弱化，停下上报）；
- 22:30 止损。

## 回执

worktree/分支/基线、改了什么、命令与退出码、新测试名、未覆盖项（真栈重测留窗口）。

## 六、执行回执（lessonopened，2026-11-27 19:1x）

- `harness.go`：识别父恢复错误 `parent project path not found for UUID` → 记 `parent_history_recovery=skipped_parent_path_unknown` + WARN，不返回错误；后续 Bind/OpenSession/Activate 照常；其它错误仍 fail-closed。
- 新测试 3 条：已知父路径正常恢复、未知父路径跳过且回执/会话/存储仍在、其它错误仍失败；既有 v2 独立打开用例仍绿。
- 命令：`go build ./...` 0；`go test ./internal/harness -count=1` 0（20s）。

## 七、验收（lead，2026-11-27 19:1x）PASS

- 提交：`d4dd8f18c` → 合入 main `7e4978456`。
- 主管复跑：build 0、harness 整包 0；diff 亲核（仅父恢复分支、additive 字段、后续激活未被跳过）。
- 真栈确认：同窗用户手测进入新工程，不再出现「agent 尚未装载工程上下文」。
- 未修同类点：`applyProjectLifecycle` 的 open 分支（harness.go 附近）未改；本卡域外，若走该路径复现另开卡。
