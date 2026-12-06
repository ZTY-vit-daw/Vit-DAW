# 549 E2E-ARTIFACT-UNTRACK-1：e2e 工件目录移出 git 跟踪并按 run 建目录

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：主管开卡（[538 裁定](../../rulings/2026-11-28-538-D6B-PRECON-1-pass.md)卫生债；AGENTS §9「每次运行使用新的工件目录」）。
- 验收负责人：lead。
- 优先级 / 依赖：P2（卫生）/ 无。零栈。

## 背景

`agent/webui/e2e/lesson-conversation*.e2e.mjs` 把工件写死到 `coord/runs/534-D6A-CONV`、`534-D6B1-CONV`，这些目录被 git 跟踪；每次 e2e 运行都改写主检出的被跟踪文件（11-28 实证：预勘察与复跑共弄脏 8 个 png / log / json）。

## 修复

1. 两脚本的工件目录改为 `coord/runs/<场景>/run_<时间戳>/`（先读 493 E2E-ARTIFACT-DIR-1 的先例做法并沿用它）。
2. 纯运行工件（png / log / mock-requests.json / passed-asserts.json）移出 git 跟踪（`git rm --cached`）并加入 `.gitignore`；裁定性文件（RESULT / README 等，如有）保留。
3. 全仓排查同类写死目录（`grep -rn "coord/runs" agent/webui/e2e`）。

## 禁止

不得改断言；不得动主检出的其他未提交改动；不得使用 reset / clean / 覆盖式 checkout。

## 文件域

`agent/webui/e2e/**`、`.gitignore`、被移出跟踪的工件路径。

## 自动门

两场景 e2e（`E2E_MOCK_PORT=18779` 的 `lesson-conversation` 与 `18780` 的 `lesson-conversation-practice`）exit 0，新工件目录落在未跟踪路径；`npm run test`、`npm run build` exit 0；跑完后 `git status` 不新增被跟踪文件的改动（本卡改动除外）。

- 领取（2026-11-28 21:5x，lead 代登记）：owner=`e2ehygiene549`（免费车道 freeflash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_e2ehygiene`；分支 `pc-549-e2e-artifact-untrack`；基线 main `64b4945c8`（领取时两目录下被跟踪工件 30 个：png 9 / log 9 / json 9 / md 3）。
- 回执：待执行侧。

## 回执（执行侧，e2ehygiene549，2026-11-28）

- worktree / 分支 / 基线：`D:/Vit_DAW_wt_e2ehygiene` / `pc-549-e2e-artifact-untrack` / 领取 HEAD `64b4945c8`，`git merge main` 快进到 `ae9564ac0`（带入卡面领取记录）后开工；开工时 status 干净。
- 改动清单（commit 见分支）：
  - 10 个 e2e 脚本工件目录改 `coord/runs/<场景>/run_<时间戳>/`（每次运行新目录，`E2E_ARTIFACT_DIR` 覆盖保留，断言零改动）：`lesson-conversation.e2e.mjs`、`lesson-conversation-practice.e2e.mjs`（本卡目标 2 个）+ 同型 8 个（见下）；
  - 同型排查（`grep -rn "coord/runs" agent/webui/e2e`）：除目标 2 个外，`tutor-journey`、`lesson-journey`（同写 `E2E-WEBUI-SKELETON-1/artifacts`，tracked=11 运行工件）、`project-journey`（E2E-WEBUI-SCENARIO-2/artifacts）、`beatpad-journey`（SIM-WIDGET-MOUNT-1/e2e）、`material-audition-journey`（LESSON-AUDITION-WIDGET-1/e2e）、`score-highlight-journey`（SCORE-HIGHLIGHT-1/artifacts）、`score-meter-journey`（SCORE-METER-MAP-1/artifacts）、`score-pickup-journey`（SCORE-PICKUP-WEB-1/artifacts）缺省目录均为被跟踪目录，按卡面第 3 步一并只改工件目录（+相邻注释），不改断言；`lessonMockScript.mjs`/`mockAgentServer.mjs` 仅注释引用契约文档路径，非工件目录，不改；`run-all.e2e.mjs` 无工件路径引用。
  - `.gitignore` 末尾追加（置于既有 `!coord/runs/**/*.log` 豁免之后，后规则覆盖前规则）：`coord/runs/*/run_*/` + 两个 534 目录的 `*.png`/`*.log`/`*.json`。
- 移出 / 保留清单（git rm --cached 仅动索引，工作区文件未删）：
  - 移出跟踪（27 = png 9 / log 9 / json 9）：534-D6A-CONV 的 01–06 六张 png、lesson-conversation{,-gate}.log、lesson-journey-gate.log、console-errors/mock-requests/passed-asserts/lesson-journey-gate-mock-requests 4 个 json；534-D6B1-CONV 的 practice-embedded(-submitted).png、lesson-journey-final.png、gate-{build,lesson-conversation-practice,lesson-journey,test-summary}.log、lesson-conversation-practice.log、lesson-conversation-regression.log、lesson-journey-gate.log、console-errors/mock-requests/passed-asserts/regression-passed-asserts/lesson-journey-gate-mock-requests 5 个 json。逐个判断：全部为脚本每次运行改写的纯运行工件。
  - 保留跟踪（3，裁定性/回执 md）：`534-D6A-CONV/RUN.md`、`534-D6A-CONV/FINAL-GATES.md`（主管四门验收记录）、`534-D6B1-CONV/RUN.md`。
- 自动门（均在 worktree `agent/webui` 下执行）：
  1. `E2E_MOCK_PORT=18779 node e2e/lesson-conversation.e2e.mjs` → exit 0，RESULT PASS（六条断言全过）；新工件 `coord/runs/534-D6A-CONV/run_2026-11-28T13-56-45-586Z/`，`git check-ignore -v` 实证命中 `.gitignore` 新规则；
  2. `E2E_MOCK_PORT=18780 node e2e/lesson-conversation-practice.e2e.mjs` → exit 0，RESULT PASS（五条断言全过）；新工件 `coord/runs/534-D6B1-CONV/run_2026-11-28T13-57-28-323Z/`；
  3. `npm run test` → exit 0（110 files / 1268 tests 全过）；
  4. `npm run build` → exit 0（tsc --noEmit && vite build）；
  5. 跑后 `git status --short`：仅本卡改动（.gitignore、10 脚本、27 个 D、本卡 run 目录），被跟踪文件零新增改动。
- 工件：`coord/runs/549-E2E-ARTIFACT-UNTRACK-1/`（PROGRESS.md + 门 2/3/4 stdout 留档）。
- 执行偏差（如实记录）：首次 commit `013c73f0e` 误把门 3 vitest 全量 stdout 日志（44MB/375,903 行）add 进库，超出派发 add 清单；派发禁 reset/amend，以补丁 commit `git rm --cached` + `.gitignore` 收口（文件保留在磁盘作门 3 证据）。**注意：44MB blob 在分支历史中仍被 `013c73f0e` 引用（最终树不含它）；主管合入建议走 squash/cherry-pick（常规 merge 会把 blob 永久带入 main），由决策侧裁定。**
- 边界声明：仅改工件目录与相邻注释 + 索引/忽略规则；diff 经逐行过滤核验无断言、选择器、期望值改动。

## 验收（lead，2026-11-28 晚窗）

- **PASS，squash 合入 main `77fa484a3`**（分支历史含误入库的 44MB 日志 blob，不走常规 merge）。主管复跑全绿（两场景 e2e、vitest 1268、build；跑后工作区干净）；断言零改动。[裁定](../../rulings/2026-11-28-549-E2E-ARTIFACT-UNTRACK-1-pass.md)。
