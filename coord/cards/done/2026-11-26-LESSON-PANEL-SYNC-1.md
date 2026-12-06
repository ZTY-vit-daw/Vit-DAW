# LESSON-PANEL-SYNC-1：教学面板相位外部刷新

- 发卡：lead 主管决策流 / 2026-11-26 晚（P2 教学环配套：agent 通过工具推进后，面板要跟上）
- 领取基线：`da2533b0d`（main）
- worktree / 分支：`D:/Vit_DAW_wt_lessonsync1` / `pc-lessonsync-1`
- 文件域（只准动这些）：`agent/webui/src/lesson/**`（含测试）
- **禁动**：`agent/internal/**`、`agent/webui/src/project/**`、`agent/webui/src/launcher/**`、e2e mock 之外的文件

## 背景

P2 已接线：chat 模型可调用 `lesson.enter_quiz`（服务端截获 → 引擎 Continue，teach→main）。
但教学面板状态是客户端本地 reducer，只在「进入课程/继续/提交」时拉取；agent 在对话里推进后，
面板仍停在旧相位（用户看到“讲解”，引擎已到“测验”）。

## 目标

在 `LessonPanel` 就绪态加**轻量轮询对齐**（只读，幂等）：

1. 面板 ready 且非 busy 时，每 3s `GET /agent/lesson/state`（既有 api 封装；不新增端点）。
2. 若返回的 active step/phase/session 与本地不同（agent 推进、redo、偏好写入等外部变化），
   调既有 `enterStep(activeStepID, mode)` 重新拉取并用返回载荷刷新（work 模式；review 保持不变）。
3. 本地刚发出的动作（busy=true 或 1 次轮询宽限期）不覆盖本地状态，避免抖动/双写。
4. 轮询失败静默退避（不弹错）；卸载时清理 timer；测试用 fake timers 断言：
   外部相位变化→刷新一次、busy 时不刷新、失败不抛错、卸载后无 timer。

## 验收

- `cd agent/webui && npx tsc --noEmit && npx vitest run src/lesson && npm run build` 全 exit 0。
- 新增测试覆盖上述 4 条断言；不得弱化既有 LessonPanel 测试（当前 10 例全过）。
- 不改 api.ts 之外的既有接口签名（如需新增 state 拉取函数，走既有 lessonState）。

## 停止条件

- 需要改 `agent/internal/**` 或 mock 才能通过 → 停并回报。
- 不启动真栈/浏览器（lead 另跑）。

## 回执（≤12 行）

基线/分支、实现要点、测试命令与退出码、轮询参数（间隔/宽限/退避）、未做边界。

## 执行回执（lessonsync1 / 2026-11-26）

1. 基线/分支：实际领取 HEAD `f8151b962`（worktree `D:/Vit_DAW_wt_lessonsync1` / 分支 `pc-lessonsync-1`；卡面第 4 行 `da2533b0d` 为派发前 main，按实际 HEAD 记录）；代码 commit `c33ab1277`。
2. 实现：新增 `agent/webui/src/lesson/lessonSync.ts`（判据 `externalAdvance` + 退避 `backoffTicksForFailure` 纯函数）；`LessonPanel.tsx` 加只读轮询 effect——GET 既有 `lessonState`，发现差异走既有 `enterStep(activeStepID, "work")` 重拉权威 StepView（不新增端点、不本地推导相位）。
3. 轮询参数：间隔 **3000ms**；`busy=true` 整轮跳过；`busy→idle` 后 **1 个 tick 宽限**；失败静默退避（连续失败跳过 **1/2/4/8 tick**，cap 8=最长 24s）；卸载/收局清 timer（`disposed` + `clearInterval`）。
4. 判据边界：只比服务端 active 步的 `step_id`+`phase`（`enter_step` 回执必然刷新这两项；纳入 `lesson_id`/steps 数会每轮抖动）；review 模式不拽回、无 active 步不刷、`exists=false`/`ok=false` 不刷。
5. 测试：`LessonPanel.test.tsx` 既有 10 例**零改动**；新增 5 例（外部换步→刷新一次且不抖、同一步相位变化、busy 不覆盖、失败退避不弹错、卸载后不轮询）以 fake timers 钉 3s 节拍；新增 `lessonSync.test.ts` 7 例纯函数（review 只读、无 active、退避封顶）。
6. 测试命令与退出码（真实执行）：`npx tsc --noEmit`=**0**；`npx vitest run src/lesson`=**0**（6 文件/47 测试）；`npm run build`=**0**；三连 `&&` 链=**0**。额外全量 `npx vitest run`=**0**（105 文件/1195 测试）。
7. 未做边界：未改 `lessonApi.ts` 签名、未新增端点/未改 mock；不做跨标签页/多面板同步；刷新所用 `enter_step` 若失败，错误经既有 error 横幅透出并按轮询退避重试（静默只针对 state 轮询本身）；webui 渲染面端测（E2E-WEBUI-1）与真栈未跑（卡面禁启，lead 另跑）。只动 `agent/webui/src/lesson/**`（2 改 + 2 新增），未动 `agent/internal/**`。
- 验收：**PASS**（簿记追认，lead 2026-11-28 补记）——实现 `c33ab1277`、回执 `182e22c1e`、合入 `0e938e87a`；真栈证据 532 P2 相位同步（11-26 22:10）；[裁定](../../rulings/2026-11-26-LESSON-PANEL-SYNC-1-pass.md)。

