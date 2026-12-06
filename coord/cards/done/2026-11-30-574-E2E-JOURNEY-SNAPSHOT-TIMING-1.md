# 574 E2E-JOURNEY-SNAPSHOT-TIMING-1：journey e2e「章节 3 快照列表」等待不稳（第二次出现）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗
- 派发确认：主管开卡——AGENTS §11「不稳定测试重复出现应开修复卡，不能永久豁免」。
- 验收负责人：lead。
- 优先级 / 依赖：P2 / 无。不挡任何在飞卡。
- **派发确认（2026-12-02 19:5x，用户确认全面修补轮）**：本轮做；owner=`e2estab531`（e2e 稳定性线续任）。

## 现象

`e2e/lesson-journey.e2e.mjs` 在「章节 3」点击 `[data-lesson-snapshots-toggle]` 后，等待 `[data-lesson-snapshot-item='snap-3']` 可见超时（60s），整条 e2e 退出码 1。

- 第一次：2026-11-29（S3 验收时，端口 18785 首跑），当时定性为 step 导航后对 header toggle 的 force-click 竞态；隔离复跑 0，run-all 内复证 0；原始输出 `coord/runs/534-D6B-S3/gate-s3-e2e-18785.log`。
- 第二次：2026-11-30 21:56（lead 门禁复跑 `coord/runs/2026-11-30-gate/editor-r3.e2e_lesson-journey.log`，端口 18795，机器同时在跑别的 e2e）。同一断言、同一形态。随后隔离复跑两次均 0（`editor-r3.journey-rerun1.log`、`-rerun2.log`）。同一晚前两次门禁（21:06、21:30）该条均过；当晚改动不经过面板路径。

## 目标

把这条等待做成确定性的：定位点击 toggle 之后列表不出现的原因（点击时机早于步切换完成 / toggle 状态没翻转 / 快照数据未就绪），按原因加固（例如先等步切换的可观察终态再点、点后断言 toggle 的开合状态、用 `state: "attached"` 等合理的可见性口径），**不得靠加长超时或重试凑过**。若查出的是产品缺陷（快照列表在某些时序下真的打不开），停下上报并另开产品卡。

## 文件域

`agent/webui/e2e/lesson-journey.e2e.mjs`（必要时 `e2e/lessonMockScript.mjs` 的场景就绪时序）。不改产品源码，除非上报后另开卡。

## 自动门

- 连跑 10 次全 0（其中至少 3 次与另一条 e2e 并行跑，制造与门禁相同的负载）。
- 既有断言不得弱化。

## 领取

- 时间：2026-12-02 19:48+08（全面修补轮）
- 基线：共享 main `d882b9cc6`（origin/main 核对一致）
- owner：`e2estab531`（e2e 稳定性线续任子代理；PC / 会话 e2estab531）
- 分支 / worktree：`pc-repair-574` / `D:\Vit_DAW_wt_pc531`（领取时 HEAD=9ac83dd60 为旧线 worktree，已按基线建新分支；无未跟踪文件挡 checkout）
- 协调提交：随本卡实现 commit（`574`）落 `pc-repair-574`

## 根因（2026-12-02，executor 取证）

- 现象：章节 3 点 next-step 后立刻 force click 快照 toggle；浏览器记到点击（脚本 PASS-ACT 在卷），
  但 mock 无 `GET /agent/lesson/snapshots`、面板不出现、等 snap-3 60s 超时。三次同型
  （11-29 18785、11-30 18795、12-01 卷外 run）失败工件签名一致。
- 受控实验实证：`enter_step(s19_versions)` 回执的 React 提交若落在 toggle 点击的
  mousedown/mouseup 之间，步切换使页面高度收缩+滚动 clamp，toggle 视口内位移 124px；
  mouseup 落到别处，浏览器把 click 派发到公共祖先，toggle 的 React onClick 静默丢失。
- 定性：e2e 装置与异步提交的输入时序竞态，**非产品缺陷**（布局稳定后点击功能正常；
  真栈无本脚本的点击/提交同窗口时序）。产品源码零改动。
- 证据：`coord/runs/574-E2E-JOURNEY-SNAPSHOT-TIMING-1/ROOT-CAUSE.md`、
  `probe-lost-click/console.log`（确定性复现）、`probe-fix-slowenter/console.log`（修后同条件过）。

## 加固（e2e-only，断言零弱化）

1. next-step 后先等步切换可观察终态（StepNav s19=active + final_versions/brief，布局稳定）；
2. 再点 toggle；
3. 点后断言 toggle 开态（`[data-lesson-snapshots]` 面板容器可见）→ 既有 snap-3 可见断言原样保留。
不加长超时、无重试、mock 剧本零改动。

## 回执

- commit：`a418db679`（分支 `pc-repair-574`，父=`d882b9cc6`；**未合并 main、未 push、未 rebase**）
- 自动门：10/10 轮 `journey exit 0`（每轮 RESULT PASS·13 章节）；第 3/6/9 轮与
  lesson-conversation **并行**（journey mock 18820–18829 / 并行 conv mock 18830–18832；
  并行腿 3/3 RESULT PASS、stderr 0、时间窗与 journey 实测重叠）。逐轮端口/耗时/环境负载见
  `coord/runs/574-E2E-JOURNEY-SNAPSHOT-TIMING-1/gate/SUMMARY.txt` 与 `gate/ROUNDS.md`。
- 取证：`ROOT-CAUSE.md`（根因+受控复现）、`probe-lost-click/console.log`（mousedown/mouseup
  目标不一致实证）、`probe-fix-slowenter/console.log`（修后同确定性条件章节 3 过）、
  并行轮原始日志 `gate/round{3,6,9}-{journey,conversation}.log`。
- 端测边界：零栈浏览器级 DOM 旅程（mock agent + 真实 vite dev + Playwright chromium），
  覆盖章节 3 快照回看全链；**不覆盖** VitApp 内核/Godot 真栈。不改产品源码，真栈行为不受影响。
- 剩余风险：同类竞态（布局位移落在 mousedown/mouseup 之间）理论上可影响其他
  「步切换后立刻点固定按钮」的用例；本卡仅按 574 现场加固章节 3，其余 7 场景零改动
  （历史零失败，531 报告已登记该理论暴露），如复现另开卡。

## 验收（lead，2026-12-02）

- **PASS**。裁定：[2026-12-02-574-E2E-JOURNEY-SNAPSHOT-TIMING-1-pass.md](../../rulings/2026-12-02-574-E2E-JOURNEY-SNAPSHOT-TIMING-1-pass.md)。
- diff 复核：仅 `agent/webui/e2e/lesson-journey.e2e.mjs` +27 行；步切换终态等待 + toggle 开态断言 + 既有 snap-3 断言原样；无超时/重试/mock/产品改动。
- 独立复跑：solo `18850` exit 0（13 章节）；并行 journey `18851` exit 0 + conversation `18852` exit 0；日志 `coord/runs/574-E2E-JOURNEY-SNAPSHOT-TIMING-1/lead-rerun/`。
- 执行侧门禁复核：`gate/SUMMARY.txt` fail=0/10；并行 3/3 日志 RESULT PASS + stderr 0；并行腿 ExitCode 未程序化记录已按边界接受。
- 合入：`a418db679` → main `8b605dee1`；卡回执 `d9e8eff0c` → `8bec87ab2`。


