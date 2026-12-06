# 2026-12-06 D PROJECT-AUTHORITY-TOGGLE-1：工程/乐局窗补回权限开关

- 发卡：lead（用户 2026-12-06 裁定：B+D；工程窗看不到完全权限切换，属覆盖缺口）
- owner：`exec-authority1206`
- 基线：main `408829064`；worktree `D:/Vit_DAW_wt_fixaudition` / branch `pc-project-authority-toggle-1206`

## 现象与根因

`AuthorityToggle` 只在主 `Composer`（`agent/webui/src/App.tsx` 的聊天壳）挂载；工程/乐局窗用 `ProjectSurface` 自己的 composer（`v5-project-composer`），没有渲染它；`ProjectSurface` 的 `projectService.sendMessage` 调 `sendChat({conversation_id,message})`，也没带 `authority_mode`。因此工程窗只能吃磁盘默认 `manual_confirmation`，用户切不了 `full_project_access`。

## 目标

1. App → ProjectSurface 传 `authorityMode` / `authorityLocked` / `onAuthorityModeChange`。
2. ProjectSurface composer 渲染 `AuthorityToggle`（直接 import `../topbar/AuthorityToggle`，避免 `../App` 循环依赖）；位置在 composer 工具区/输入区上方，保持现有布局不破。
3. `projectService.sendMessage` 接受 authority mode，`sendChat` 带 `authority_mode`；服务端 `/agent/chat` 走既有 authority 逻辑。
4. 切换行为与主 Composer 一致：调 `setAuthorityMode`，成功后更新 App state；任务运行中 `authorityLocked=true` 禁用；失败显示既有 `authoritySwitchNotice` 原因。
5. 旧 fixture/gallery/单测未传 props 时：默认 `manual_confirmation`、`authorityLocked=false`、no-op handler，不破现有测试/截图；live App 必须传真实 props。
6. 不新增权限档位、不改服务端语义、不改主 Composer 现有行为。

## 文件域

- `agent/webui/src/App.tsx`（ProjectSurface 传 props）
- `agent/webui/src/project/ProjectSurface.tsx`（props/渲染/发送）
- `agent/webui/src/project/projectService.ts`（sendChat authority_mode）
- `agent/webui/src/project/ProjectSurface.test.tsx`、`projectService.test.ts` 及必要 fixture
- 不改 `topbar/AuthorityToggle.tsx`（只消费）、不改服务端、不改 B/C/click。

## 验收

- webui `npm run test -- --silent --maxWorkers=4` 0；`npm run build` 0。
- 单测：
  - ProjectSurface 渲染 `AuthorityToggle`，显示当前档位；
  - 切档调用 `onAuthorityModeChange`，不会重复/越权；
  - `authorityLocked` 时禁用；
  - `projectService.sendMessage` 发出的 `/agent/chat` 请求体含 `authority_mode`（当前档位）；
  - 未传 props 的 fixture 仍渲染（默认）且旧测试不变。
- 真栈/用户：工程窗可见「普通确认/完全访问」下拉；切到完全访问后，同一窗口的 `sendChat` 请求带 `authority_mode=full_project_access`；服务端 authority 回执一致；主 Composer 行为不回归。
- 回执 ≤15 行；证据 `coord/runs/D-PROJECT-AUTHORITY-TOGGLE-1/`。

## 停止条件

- ProjectSurface 在无 App 状态的独立路由使用，无法安全传 props → 停，报最小可选方案。
- `sendChat` 请求形状/服务端不接受 `authority_mode` → 停，带证据（不改服务端）。
- 为放置开关必须重排 composer 布局或改设计稿 → 先报，不擅自改视觉。

## 执行回执（2026-12-06）

- 分支 `pc-project-authority-toggle-1206` commit `779a851f2`；main merge `ffa52b4d2`。
- 改动：`EntrySurfaceApp` 增工程窗 authority state/handler（从 `entryUIState.authority_mode` 恢复；切档走既有 `setAuthorityMode`，失败 `authoritySwitchNotice`）；三个 props 传 `ProjectSurface`；ProjectSurface composer 输入区上方渲染 `AuthorityToggle`（直接 import，无循环依赖）；`projectService.sendMessage(text,cid?,authorityMode?)` 带 `authority_mode`；fixture/旧测试未传 props 默认 manual/false/no-op。
- 门禁：定向红 8→绿 48/48；`npm run test -- --silent --maxWorkers=4` 152 文件/1666 测试 0；`npm run build` 0；Go `/agent/chat` authority 接受性 2 例 0。
- 待真栈/浏览器：工程窗下拉可见、切 full 后同窗请求带 `authority_mode=full_project_access` 且服务端回执一致、运行中 409 notice、主 Composer 不回归。
- 残留：入口壳 `ConvergedLauncher` 的 Composer 仍硬编码 manual/no-op（基线事实，卡外）。
- 证据：`coord/runs/D-PROJECT-AUTHORITY-TOGGLE-1/`。

## 决策验收（lead，2026-12-06 晚）

- 随用户冻结裁定收口（HEAD `9cfc8964f` 为展演线完成版）；本卡回执列的真栈耳听 / 浏览器腿未单独执行，不记为真栈 PASS。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
