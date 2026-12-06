# 裁定：556 LESSON-EXERCISE-STATEMENT-1 — 零栈腿 pass（2026-11-29 晚窗，lead）

- 交付：commits `b5b34dcbf` + `c358989cd`，合入 main `9c61487c8`。
- 内容：乐局文档六个实践步各加 `exercise` 块（任务说明 / 范围 / 参照 / 通过标准）；`lessondoc` 严格解析与校验（未知字段仍拒绝；task 与 criteria 非空、限长）；经 `CourseConfig` 透传到 `StepView.exercise`（`omitempty`，旧文档与旧会话无此键、行为不变）；`chat/server.go` 把读文档抽成 `lessonDocumentParsed()` 并在启动时注入题面；webui 新增 `ExerciseStatement` 展示组件（**未挂载**）。
- 主管复核：
  - 审两轮。措辞退回三处：s15 / s16「四度以上」改「四度及以上」（判定含四度本身）；s13 题干统一为「在第 1–2 小节里写」。s17 的通过标准裁定维持「共同前提一条 + 三种已启用手法各一条」。
  - 主管复跑：go build 0、vet 0、`lessondoc` / `lessonbank` / `lessonrun` / `lessonrender` / `chat` / `agentloop` 六包 0；vitest 1289、build 0。
- 题面原文：`coord/runs/556-LESSON-EXERCISE-STATEMENT-1/EXERCISES.md`，措辞待用户过目。

## 不稳定登记（AGENTS §11）

- 主管首次全量 vitest 出现 1 条卸载后未捕获异常：`scoreworkbench/ScoreWorkbenchPanel.test.tsx`，`ReferenceError: window is not defined`（React 调度任务在 jsdom 拆除后触发）。
- 556 的 diff 不含 `scoreworkbench/**`；隔离复跑 0、整包复跑 0。原始输出：`coord/runs/2026-11-29-gate/556_vitest.log`。清理并入谱面编辑器线（555）；重复出现则开修复卡。

## 未做

- 组件挂载进 `PracticeStep`（谱面编辑器线做）。
- 文档哈希已变：旧的手测工程需重新加载文档；D3 分支与当前 main 仍可无冲突合并（`git merge-tree` 核对）。
- `teach` 块里仍有 5 处「四度以上」，属 D3 分支的改动域，随 D3 审稿处理。
