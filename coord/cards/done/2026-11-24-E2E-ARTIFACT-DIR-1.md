# 493 E2E-ARTIFACT-DIR-1：三个旧 e2e 场景脚本的工件目录改为仓库内相对路径（零栈，微卡）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认（主管发卡，卫生清理）。来源：486 验收时，主管在 486 的工作树里复跑整套 e2e，`tutor-journey.e2e.mjs`、`project-journey.e2e.mjs`、`beatpad-journey.e2e.mjs` 三个脚本按默认值把日志和截图写进了主检出 `D:/Vit_DAW` 里别的卡的证据目录，改动了 6 个已入库的证据文件。与 PROTOCOL §6.1「run 工件在独立 worktree 上入库，禁止在主检出留副本」和 AGENTS §5「测试不得写源码树」不一致。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 20 分钟 / 依赖无
- 目标：这三个脚本的工件目录默认值改为**本仓库根下**的相对路径——`resolve(REPO_ROOT, "coord", "runs", <原目录>, …)`，不再用 `resolve(REPO_ROOT, "..", "Vit_DAW", …)` 归一到主检出。各脚本保留的目标目录不变（`coord/runs/E2E-WEBUI-SKELETON-1/artifacts`、`coord/runs/E2E-WEBUI-SCENARIO-2/artifacts`、`coord/runs/SIM-WIDGET-MOUNT-1/e2e`）。`E2E_ARTIFACT_DIR` 环境变量的覆盖行为保留。脚本头部关于「主仓证据目录」的注释同步改成如实描述。场景逻辑、断言、启动方式一个字符不改。
- 文件域：仅 `agent/webui/e2e/tutor-journey.e2e.mjs`、`agent/webui/e2e/project-journey.e2e.mjs`、`agent/webui/e2e/beatpad-journey.e2e.mjs`。工件写 `coord/runs/E2E-ARTIFACT-DIR-1/`。
- 并行与资源：零栈（e2e 起的是本机的 vite dev 与 mock，不启动真实栈）；独立 worktree；与 490、491、492 并行（492 不碰这三个脚本）。worktree 里的 `node_modules` 沿 445 先例从主检出 robocopy 成真副本（Git Bash 下给 robocopy 加 `MSYS_NO_PATHCONV=1`）；浏览器用本机已装的 Chromium headless shell，不联网安装。
- 验收标准（主管复跑，在 `agent/webui` 下）：
  1. 三个脚本各自单跑 exit 0；工件出现在**本 worktree** 的对应目录，主检出 `D:/Vit_DAW` 的 `git status --short` 没有新增改动（回执须写明这一点，主管会复核）
  2. `E2E_ARTIFACT_DIR=<某个临时目录> node e2e/tutor-journey.e2e.mjs` → exit 0，工件出现在该临时目录
  3. `npm run test:e2e` → exit 0
  4. 回执不超过 8 行：diff（应只有三个脚本里各一两行加注释）、命令与退出码、主检出状态核对结果
- 停止条件：发现其他脚本或测试也把工件固定写到主检出 → 只在回执里列出锚点，不扩域修改；改动需要触碰场景逻辑 → 停下报告。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `e2edir493` / 分支 `pc493-e2edir` / worktree `D:/Vit_DAW_wt_pc493`（基线 = 本卡的领取提交）
- 回执：（执行侧 `e2edir493`）commit `4946272f`。三个脚本各只改缺省工件目录的一行 `resolve`（去掉 `"..", "Vit_DAW"`）加注释；`E2E_ARTIFACT_DIR` 覆盖保留。三个脚本单跑 exit 0；覆盖验证 exit 0 且工件落在指定临时目录；`npm run test:e2e` exit 0（卡面基线上是 4 个场景）。工件落在 worktree 内；主检出前后 `git status --short` 对比零新增。零栈。
- 验收：**PASS，合入 main `ded0f646`**（2026-11-24 晚窗）。主管复核：读 diff，代码行只有三处 `resolve`；在 worktree 复跑 `npm run test:e2e`（4/4）、用环境变量覆盖跑一次（工件落在指定目录）、主检出状态零改动；合入后在主检出跑 `npm run test:e2e`，5 个场景 PASS 5（多出的一个是 492 的弱起场景），运行日志里的工件目录都是本仓库路径。主检出这次运行刷新的证据另存到 `coord/runs/E2E-ARTIFACT-DIR-1/main-rerun-20261124/`，被刷新的已入库证据文件已恢复为各卡验收时的版本。worktree 已在合入后移除（链接检查 0 处）。派发经过：21:07 首次建工作树时 D 盘写满未建成；为避开与 492 的 e2e 端口冲突，等 492 跑完后于 22:09 派出。
