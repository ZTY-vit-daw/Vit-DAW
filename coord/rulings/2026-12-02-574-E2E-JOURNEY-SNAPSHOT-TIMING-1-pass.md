# 574 E2E-JOURNEY-SNAPSHOT-TIMING-1 验收裁定

- 日期：2026-12-02
- 卡：[574](../cards/done/2026-11-30-574-E2E-JOURNEY-SNAPSHOT-TIMING-1.md)
- 执行：`e2estab531`；分支 `pc-repair-574`；执行 commit `a418db679` + 卡回执 `d9e8eff0c`
- 合入：main `8b605dee1` + `8bec87ab2`（lead cherry-pick，2026-12-02 20:1x）
- 验收：**PASS**

## 一、改动复核

- 仅 `agent/webui/e2e/lesson-journey.e2e.mjs`（+27 行）：章节 3 在点 next-step 后先等步切换可观察终态（`[data-lesson-step-item='s19_versions'][data-lesson-step-state='active']` + `[data-lesson-step-kind='final_versions'][data-lesson-step-phase='brief']`），再点 toggle，点后断言 `[data-lesson-snapshots]` 面板展开，既有 `snap-3` 可见断言原样保留。
- 未加长超时、无重试、mock 剧本零改动、产品源码零改动；既有断言零弱化。
- 根因（受控实验）：`enter_step(s19_versions)` 的 React 提交落在 toggle 点击的 mousedown/mouseup 之间时，页面高度收缩 + 滚动 clamp 使 toggle 位移 124px，mouseup 落空，click 被派发到公共祖先，React onClick 静默丢失 → mock 无 snapshots 请求、面板不开、60s 超时。非产品缺陷。

## 二、执行侧证据复核

- `gate/SUMMARY.txt`：10 轮 journey exit 0，`GATE_RESULT fail=0 / 10`；第 3/6/9 轮与 `lesson-conversation` 并行，journey 耗时 16s，时间窗实测重叠。
- `gate/ROUNDS.md`：逐轮 4/4 新增章节 3 断言 + RESULT PASS 13 章节；根因取证 `ROOT-CAUSE.md`、`probe-lost-click/console.log`、`probe-fix-slowenter/console.log` 在卷。
- 边界记录：并行 conversation 腿的进程退出码因 `Start-Process -PassThru` 在该 pwsh 版本返回空，未程序化记录；以 conversation 日志末行 RESULT PASS + stderr 0 字节 + 时间窗重叠留证。接受，不据此抬高标准。

## 三、独立复跑（lead）

2026-12-02 20:09–20:10，worktree `D:/Vit_DAW_wt_pc531`：

| 腿 | 端口 | 结果 |
|---|---|---|
| journey 单跑 | 18850 | exit 0，RESULT PASS（13 章节） |
| journey 并行 | 18851 | exit 0，RESULT PASS（13 章节） |
| lesson-conversation 并行 | 18852 | exit 0，RESULT PASS（六条断言全过） |

日志与截图：`coord/runs/574-E2E-JOURNEY-SNAPSHOT-TIMING-1/lead-rerun/`（solo.log、parallel-journey.log、parallel-conversation.log + 三组 E2E_ARTIFACT_DIR）。

## 四、端测边界与残余

- 零栈浏览器级 DOM 旅程（mock agent + 真实 vite dev + Playwright Chromium）；不覆盖 VitApp 内核/Godot 真栈。本卡不改产品源码，真栈行为不受影响。
- 残余风险：同类「布局位移落在 mousedown/mouseup 之间」的竞态理论上可影响其他「步切换后立刻点固定按钮」的用例；本卡只加固章节 3，其余 7 场景零改动（历史零失败），复现另开卡。
- 本卡关闭；不改 563/595/566 的验收口径。
