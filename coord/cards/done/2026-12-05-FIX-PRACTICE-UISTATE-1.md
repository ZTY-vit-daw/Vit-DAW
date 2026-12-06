# FIX-PRACTICE-UISTATE-1：实践一「轨道目录不可得（ui/state 未就绪）」卡死

- 发卡：lead（DSH 决策会话）/ 2026-12-05 凌晨 gate 后
- 优先级：**P0**（挡整节课，用户卡死在实践一）
- 来源：用户手测 2026-12-05 01:39；gate 报告 §4
- 验收负责人：lead（真栈浏览器 + 用户复测）

## 现象

进实践一，谱面编辑器报「轨道目录不可得（ui/state 未就绪）——稍后重试」，无法继续。

## 现状锚点

- `agent/webui/src/lesson/steps.tsx:647`：`if (!catalog || !answerTrackRow) { setClipError("轨道目录不可得（ui/state 未就绪）——稍后重试"); return null; }`
- `catalog = useMemo(() => scoreCatalog(uiState), [uiState])`（:591-599）；`answerTrackRow = catalog?.tracks.find(row => row.name === answerTrack)`。
- `uiState` 由父层传入（`LessonPanel`/上层轮询 `/agent/ui/state`）；未就绪时无等待/重试，直接落到错误文案。

## 待证假设（执行侧先复现，不改代码）

1. `uiState` 为空/请求失败（父层未就绪或 5xx）——浏览器 Network/console 取证；
2. `answerTrack`（应为「答题一」）与 ui/state 轨名不匹配——打印 StepView.answer_track 与轨表；
3. 设计源课程配置下 A2 轨目录时序问题/预置未完成。

## 修复口径

1. **未就绪 ≠ 失败**：uiState 为空时显示 loading（「正在获取轨道目录…」）并自动重试（有限次/退避），只有明确失败才给错误 + 重试按钮；不得一次性卡死。
2. 若 `answerTrack` 名字找不到：明确列出候选轨（或按 step 的 answer_track 精确匹配规则修），不静默。
3. 补 e2e：模拟 ui/state 延迟/失败 → 出现 loading → 恢复后编辑器可建片段；真实栈复测实践一可进、可新建片段、可写内核。
4. 不改判分/题面/课程内容；若根因在 agent `/agent/ui/state`（5xx），停止并转交后端修复卡。

## 文件域

- 改：`agent/webui/src/lesson/steps.tsx`（loading/重试）、上层 uiState 获取处（同文件/父组件）、对应单测/e2e。
- 新增：`coord/runs/FIX-PRACTICE-UISTATE-1/`。
- 不改：agent 后端（除非取证证明 5xx；先停上报）、lessonrun、课程内容。

## 验收

- e2e：ui/state 延迟 2s → loading → 编辑器可用；ui/state 失败一次后重试成功 → 可用；永不就绪 → 明确错误+重试按钮（不是卡死）。
- 真栈：实践一进入、`新建片段`/写内核成功；`data-lesson-editor-placeholder` 等既有断言不回归。
- 门禁：vitest/build/既有五条 e2e 0；真栈用户复测。

## 停止条件

- 取证证明 `/agent/ui/state` 本身 5xx/空返回（后端缺陷）→ 停，转后端卡。
- 需要改课程/引擎语义 → 停。

## 领取 / 回执

- 领取：2026-12-05 12:2x（lead 代登记；用户 12:07 确认「A. 三线全做」，本会话授权依据）
- owner：`fixuistate`（线 A）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixuistate` / 分支 `pc-fix-practice-uistate`
- 基线：`3d03e075d`（main 领取前 HEAD）；领取提交 = 本轮簿记提交（worktree 自其起）
- 领取时工作树：仅 `VitApp/Workspace/Settings/Settings.xml`、`VitApp/Workspace/default_project.xml` 两份运行态改动（不提交）；`git diff --stat` 2 文件 +20/−143
- 状态：**执行完成，已合入 main；用户复测待本轮收口**

## 验收（lead，2026-12-05 13:3x）

- 合入 main：`b1f84e94e`（执行侧 `63141fd3a`）。
- 根因（执行侧取证，lead 复核报告）：入口壳**单次** ui/state 快照缺课内 A1/A2 后建的「答题一」；mock 实证 8/8 次 200 正常返回，**非后端 5xx**；轨名闭集两端一致，**非命名不匹配**；全局 5xx 先被项目装载门拦截。旧码在目录非空但缺轨时先给「新建片段」，点击才报同一句且不重取（`insert_midi_clip=0`）。
- lead 门禁（合并后 main `b1f84e94e`）：`VITEST_MAX_FORKS=4 npm run test` **147 文件 / 1604 tests exit 0**、`npm run build` 0；全量 `npm run test:e2e` **10/10 PASS**（含新 `ui-state-practice` L1 loading→2s 延迟→可用 / L2 503→自动重试 / L3 永不就绪→错误+候选轨名+重试按钮→恢复）。日志 `coord/runs/2026-12-05-lead-gate/main-*.log`。
- 真栈/用户：实践一进入/新建片段/写内核由用户复测（本卡以浏览器 e2e mock 18790/18791 覆盖三态；609-A 装置不渲染 webui）。
- **真栈产品 CDP（2026-12-05 13:37，lead 亲跑）**：VitShell + CDP 9333 打开 620 工程（实际推进到 s14，同族 `practice1_form`），**6/6 PASS**——step=`practice1_form`/brief、目录门三态无死路、无 `data-lesson-catalog-error`、点「新建片段」后 `[data-score-root]` + `data-score-kernel=connected`、console.error 0；证据 `D:/Vit_DAW_handtest/LEAD-CDP-20261205/cdp/`（report.json + 截图）。s3/knowledge 步的目录门同源，用户整课复测覆盖。
- 边界：入口壳单次取数（`App.tsx`）域外未改，本卡为练习步内自愈重取（5 次/约 6.5s）；超时明确失败 + 手动重试；未改判分/课程/引擎。`LessonPanel.test.tsx` 仅卸载卫生不改断言；vitest 默认并行度 runner 噪声用 `VITEST_MAX_FORKS=4` 记录全量绿跑。
