# LESSON-NEWPROJ-COLLIDE-1：新建乐局默认工程名撞名时自动避让

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 19:1x。来源：用户 19:0x 手测——「使用提供的 yaml 无法新建乐局工程，会通知我已有建立工程」。
- 派发确认：用户 2026-11-27 18:41「继续工作」；本卡为演示入口 P0。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 30–50 分钟 / 无；零栈。

## 根因（主管亲核）

- `agent/internal/lessondoc/service.go:286-302 resolveCreateTarget`：无 `project_path` 时，`project_name`（缺省=文档 `id`）拼成 `~/.vit/projects/<id>.vit`。
- `service.go:227-232`：该路径已存在 → `ErrCodeProjectExists`「目标工程文件已存在（create 不覆盖已有工程）」。
- 课程文档 `id: music-creation-unit2`；`C:\Users\timoz\.vit\projects\music-creation-unit2.vit` 是 11-26 测试工程，仍在 → 用户第二次（及任何重跑）都必然撞名。
- webui 调用点 `ConvergedLauncher.tsx:795` 只传 `document_path`，没有 `project_name/project_path`，所以每次都走默认名。

## 目标

**默认目标名撞名时自动避让**，其余语义不变：

1. 无显式 `project_path` 且默认 `<id>.vit` 不存在 → 行为逐字不变。
2. 默认名存在 → 依次尝试 `<id>_2.vit`、`<id>_3.vit` …（上限 99），返回第一个不存在的路径；`project_name` 仍按原逻辑传给建工程缝（空则内核自理）。
3. **显式 `project_path` 已存在 → 仍返回 `ErrCodeProjectExists`**（用户点名要的路径不许悄悄改名）。
4. 不改 `safeFileName` 的清洗规则；不改绑定/回执/接口字段。
5. 并发两次 create 的竞态不在本卡（上层仍会拿到内核错误）；只需单线程唯一化。

## 文件域

- `agent/internal/lessondoc/service.go`（仅 `resolveCreateTarget` 一处 + 必要的辅助函数）。
- `agent/internal/lessondoc/service_test.go`（新增用例；不改既有期望）。
- 越域（webui/内核/handler 契约）先停卡上报。

## 验收（全 exit 0）

在 `agent/`：

1. `go build ./...`
2. `go test ./internal/lessondoc -count=1`
3. 新用例至少：
   - 默认名可用 → 返回原路径；
   - 预置 `<id>.vit` 已存在 → 返回 `<id>_2.vit`；
   - `<id>.vit` 与 `<id>_2.vit` 都存在 → 返回 `<id>_3.vit`；
   - 显式 `project_path` 已存在 → `ErrCodeProjectExists`（不得改名）；
   - 文件名清洗（CJK/空格）行为不变。

## 停止条件

- 需要改接口字段或内核契约；
- 既有测试必须弱化（不得弱化，停下上报）；
- 22:30 止损。

## 回执

worktree/分支/基线、改了什么、两条命令与退出码、未覆盖项（真栈 create 留窗口）。

## 验收（簿记追认，lead 2026-11-28 补记）

- **PASS**——实现合入 main `2fe31389`；用户 11-27 真栈手测确认新建乐局默认名撞名自动避让（`music-creation-unit2_3.vit`）。[裁定](../../rulings/2026-11-28-LESSON-NEWPROJ-COLLIDE-1-pass.md)。
