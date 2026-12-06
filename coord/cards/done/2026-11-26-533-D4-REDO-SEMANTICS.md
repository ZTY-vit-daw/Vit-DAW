# 533-D4：「重做」展前最小修复（D4-min）

- 报告：用户手测 2026-11-26 晚「回溯到前面步骤无法重新编辑」；原卡要求先裁 4 个产品问题
- 修订：GLM 主管决策流（ZCode PC）2026-11-27——展前只做本卡范围；其余展后裁
  （`decisions/2026-11-27-exhibition-dec15-plan-ruling.md` §四）
- 派发确认：范围与排序经用户 2026-11-27 认可；**执行由用户另行指派（今晚 DSH），主管不得自行派发**
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P0 / 半天到一天 / 无

## 根因（2026-11-27 主管静态读码，未真栈复现）

1. `Engine.EnterStep` 的 `redo` 分支回执 `Mode` 原样为 `"redo"`；`webui/src/lesson/steps.tsx`
   各步组件以 `mode !== "work"` 判只读 → 重做时编辑控件被禁用。
2. `redo` 回执不附 `Teach` / `Payload`（`work` 分支附）→ 重做进来讲稿卡/题目是空的。
3. 引擎 `RedoStep` 在有活动步时拒绝 redo（`machine.go`，裁定 D3；`engine_test.go` 锁定）→
   课中点「重做」报错，而面板对所有 done 步都渲染可点的「重做」。

## 范围（D4-min）

- 引擎：`redo` 分支按 `work` 同规则附 `Teach`（knowledge 步仅 teach 相；非 knowledge 步恒附）
  与 `Payload`（knowledge 步 main 相）。`RedoStep` 的记录语义不变（RedoCount 递增、下游步保持 done）。
- UI：只有 `review` 是只读；`redo` 可编辑。redo 进入时清空 feedback（与 work 一致）。
- UI：课未完成（快照 `completed === false`）时「重做」按钮禁用，
  title「结课后可重做；课中可点步骤名回看」。`data-lesson-redo` 锚点保留。
- 展后再裁（不在本卡）：课中回溯重做、重做是否重置下游、摘要取哪次、回看/重做文案区分。

## 文件域（越域 = 停下上报）

- `agent/internal/lessonrun/engine.go` 及其测试；
- `agent/webui/src/lesson/steps.tsx`、`LessonPanel.tsx`、`lessonReducer.ts` 及 `src/lesson` 下测试。

## 并行与资源

- 零栈。与 533-D1（launcher / VitShell）文件域不相交。不得启动真实栈。

## 验收标准

- `cd agent && go test ./internal/lessonrun -count=1` exit 0（新增：redo 回执带 Teach / Payload 的断言；
  既有 `TestEngineRedoRestoreLifecycle` 与「active 期间 redo → blocked_by_gate」保持）。
- `cd agent/webui && npm ci && npm run test -- src/lesson` exit 0（新增：redo 模式下编辑控件可用、
  review 仍只读、`completed=false` 时重做按钮 disabled 且带 title）。
- `npm run build` exit 0；`npm run test:e2e` 全绿（`lesson-journey` 含 redo 段，不得弱化）。
- 真栈（主管开窗，排练 1 内）：结课后点「重做」可编辑并提交；课中「重做」为灰并带提示。

## 停止条件

需要改 `RedoStep` 的守卫或记录语义；e2e 既有 redo 断言与新行为冲突；域外缺陷 → 只给锚点与最小复现。

## 领取（已收回，卡回到 todo，可领）

- 2026-11-27 10:5x 主管曾派 ZCode 子代理 `lessonredo`（flash-worker）领取——**该派发未经用户授权**
  （用户开场要求先讨论不派发，主管误读为放行）；2026-11-27 11:4x 用户指令停止，子代理已停。
- **未完成、未验收、未提交**。基线：主仓 `b7edf8198`。
- worktree `D:/Vit_DAW_wt_d4redo`（分支 `pc-lesson-d4-redo`）原样保留，里面有**未提交、未验证的半成品**，
  续任者可自行决定接着用或弃用：已改 `lessonrun/engine.go`、`engine_test.go`、`lesson/steps.tsx`、
  `LessonPanel.tsx`、`lessonReducer.ts` 及两个测试文件；另有 e2e 跑过时改写的
  `coord/runs/E2E-WEBUI-*/artifacts/*`（测试产物，非本卡改动）。

## 回执

（无）

## 验收

（待回填）

## 2026-11-27 19:4x 派发（D4-min，今晚）

- 用户 19:44 指定今晚目标：先做 D4-min，再至少完成 C 层。
- 基线改为**当前 main `6017a12a5`**；**新建分支/worktree，不要直接用旧 `D:/Vit_DAW_wt_d4redo`**（它基于 `b7edf8198`，之后 steps.tsx/LessonPanel.tsx 被 D6-A/B1 改过，直接续用会大量冲突）。旧 worktree 的 diff 只作参考。
- 新增约束：`LessonPanel` 现在有 `chrome="full"|"none"`（D6-B1），`steps.tsx` 现在有 `TeachBodyCard variant="panel"|"conversation"`。D4 的只读/可编辑判断必须同时覆盖面板与会话面两种渲染。
- 课未完成判定：`state.session?.completed === false`（`LessonPanel.tsx` 已有该字段）。
- 不许改 `RedoStep` 守卫/记录语义；e2e 既有 redo 段不得弱化。

## 回执 / 验收（lessonredo + lead，2026-11-27 20:0x）PASS

- 提交 `be5a7bf56` → 合入 main `cad3af863`。
- 引擎：redo 分支按 work 同规则附 Teach（knowledge 仅 teach 相；非 knowledge 恒附）与 Payload（knowledge main 相）；`RedoStep` 守卫/记录零改动。
- UI：仅 `review` 只读、`redo` 可编辑；`LessonPanel` 重做钮 `disabled = busy || session?.completed === false`，课中 title「结课后可重做；课中可点步骤名回看」，`data-lesson-redo` 保留；reducer redo 清 feedback、E9 保存成功后把 `completed` 同步为 true。
- 主管复跑：`go test ./internal/lessonrun` 0；`npm run test -- src/lesson` 104/104 0；`npm run build` 0；`lesson-journey` 首跑在 `snap-3` 可见性处超时，**隔离复跑 PASS**（同版本、无中间改动；按 531 已知 e2e 稳定性债记 flake，不计本卡回归）。
- 未覆盖：真栈「结课后重做可编辑 / 课中灰态+提示」需走完 21 步，留 12/2 全量手测。
