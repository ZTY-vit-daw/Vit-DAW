# E2E-WEBUI-SCENARIO-2-PROJECT-JOURNEY：E2E 场景2——工程面/对话流旅程

- 池序 446；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=用户 free 车道授权（2026-11-20 生效 + 2026-11-21 晨会「多用 flash 和 free 车道」）；验收负责人=lead。
- 所属建设面：E2E-WEBUI-1 渲染面装置债（445=骨架+场景1；本卡=场景2 增量腿）。

## 背景

445 落地 `agent/webui/e2e/` 装置（mock agent HTTP 脚本序列 + vite dev + Playwright Chromium headless），场景1=tutor 全旅程六断言，`npm run test:e2e` exit 0。E2E-WEBUI-1 的目标是对 webui 渲染面做浏览器级 DOM 断言覆盖，场景须随 UI 卡增量扩展。当前最大空白=工程态（对话流+控件挂载）。

## 目标

- 新场景文件 `e2e/project-journey.e2e.mjs`：mock 脚本序列驱动 webui 进入工程态——工程打开（recents/磁带卡点击或新建任一真实入口）→ 对话流渲染（用户消息+assistant 回复+加载中间态）→ 至少一个挂载控件可见（谱面卡/AudioPlayer/TutorStepCard 任一）→ 退出回启动态（如产品语义支持）。
- 断言 6–10 点，浏览器级 DOM（可见性/文本/属性），每点失败信息可定位。
- `test:e2e` 改为跑全部场景并聚合退出码：任一场景失败=非零；**不得弱化或删改场景1 既有断言**。
- 复用 `e2e/mockAgentServer.mjs` 既有模式扩脚本序列；选择器沿用 445 策略（现有属性/ARIA/文本），**不新增 data-testid**。
- 已知伪象沿用 445 绘制：tutor 按钮类 actionability 拦截用装置内置绕行，不改产品代码。

## 约束与验收

- 文件域：`agent/webui/e2e/**` + `agent/webui/package.json`（仅 test:e2e script 行）+ `coord/runs/E2E-WEBUI-SCENARIO-2/**`。**不改 webui src/ 产品代码**；mock 序列无法驱动工程态进入（无对应入口）=停止条件，停卡上报锚点。
- 验收：`npm run test:e2e` 连续 3 run exit 0（场景1+2）；`npm run test` 回归不破坏；工件（final 截图+journey log+mock 账）落 `coord/runs/E2E-WEBUI-SCENARIO-2/`；§12 worktree+领取基线记录+合入 main。
- 测试卫生：运行态写 t.TempDir/装置专属目录，不落源码树；不碰 sealed fixture。

## 证据索引

- 骨架：`agent/webui/e2e/`（445，main 已合入 cc636005 系列）；裁定 `coord/rulings/`（445 PASS，2026-11-21 盖章 bde395ce）。
- worktree：续用产线 e2eskel445 的 `D:/Vit_DAW_wt_pc445e2e`，新分支 `pc446-e2e`（自当前 main HEAD）。

## 领取（2026-11-21）

- 领取时间：2026-11-21 傍晚（PC，free 车道执行子代理 e2escn446，GLM-5.3 flash 产线，续 e2eskel445 产线）
- 领取时 main HEAD：`bde395ceb697eb2dd2c40119a747b55709f74b01`（445 盖章版；执行期间 main 又前进至 6a73eac0 stack(331) 等，与本卡文件域不相交，合入时无冲突）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 e2escn446）／PC（Windows Git Bash）
- 分支：`pc446-e2e`（自 bde395ce 新建）；worktree：`D:/Vit_DAW_wt_pc445e2e`（续用产线 worktree）
- 领取时 worktree 状态：43 条既有脏/untracked（coord/runs 各卡运行工件），与本卡文件域零重叠，不整理不覆盖；其中 untracked `coord/runs/E2E-WEBUI-SKELETON-1/artifacts/tutor-journey.log`（445 线遗留，与 main 已提交版本内容不同）在 checkout 前保全改名 `artifacts.pre446-backup/`（未删除、未提交）
- 领取基线 diff：`git diff --stat -- agent/webui/e2e agent/webui/package.json` 为空（本卡文件域 clean）
- 执行进度日志：`coord/runs/E2E-WEBUI-SCENARIO-2/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：e2escn446（worktree D:/Vit_DAW_wt_pc445e2e，分支 pc446-e2e）。
- 提交：f925885c（e2e 三件套：project-journey.e2e.mjs 新场景 + run-all.e2e.mjs 聚合入口 + mockAgentServer.mjs scenario 扩面 + package.json test:e2e 行；4 files, +669/-6）；merge d626dd06 合入本地 main（--no-ff，无冲突；未执行任何 push/origin 操作）。
- 验收命令+退出码（worktree）：`npm run test:e2e` 连续 3 run exit 0（18:17:53 / 18:18:13 / 18:18:25 本地，聚合 PASS 2 / FAIL 0）；`npm run test` exit 0（69 files / 867 tests，无 Unhandled）；`npm run build` exit 0（chunk 体积警告=既有面）。合入后主树复跑：`test:e2e` exit 0 + `test` exit 0（69/867）。
- 断言面：场景 2 新增 **9 点 DOM 断言**（A1 启动态 recents 磁带卡就绪 / A2 桥执行 waiting / A3 宿主回执 opened+诚实装载面 terminal=unconfirmed / A4 vit_surface_ack 硬门+工程态 ready+工程名 / A5 tutor 控件挂载进度 1/3+材料卡 / A6 composer replying 加载中间态+placeholder 切换 / A7 user+vit 消息落线程+进度 2/3+中间态退出 / A8 退出回启动态当前工程卡+工程名+返回工程 / A9 返回工程往返再现）+ pageerror 硬门。**场景 1 六点断言零改动**（聚合下每 run 复验全过）；src/ 产品代码零 diff；零新增 data-testid（全现有属性/文本面选择器）。
- 装置要点：工程打开走宿主桥**真实产品链**——recents 磁带卡点击 → launcher_directive（requires_governance:true）→ 驱动侧 addInitScript 宿主桥假体按协议回执（vit_launcher_result opened +600ms → vit_surface project +1600ms）→ React 内部 setState 切面并回执 vit_surface_ack（host-bridge-ledger.json 全程留痕=React 真收证明，与宿主烟测同取证面）。mock 走 scenario 参数（缺省 "tutor"=445 面零变化）；journey 面新增 ui/state（带 project_name）、launcher/greeting、launcher/recent-projects、chat 内容寻址回执+700ms 延迟（供 replying 中间态断言）。
- 测试卫生：运行工件只落主仓 `coord/runs/E2E-WEBUI-SCENARIO-2/`（E2E_ARTIFACT_DIR 缺省归一，worktree 提交不含工件）；不碰 sealed/holdout、仓库样例与真实栈（mock HTTP 全脚本化）；vite 缓存仅落 worktree node_modules/.vite。
- 环境中断登记（§8/§9）：主树首跑 EADDRINUSE——7878 被**真实 VitAgent.exe**（PID 8056，stack(331) 真栈腿 18:30 起占用）持有；未动外部 owner 进程，改用装置既有 `E2E_MOCK_PORT=17878` 覆盖复跑 exit 0。mock 绑定失败即崩=对真栈零请求（fail-closed 安全）。**遗留注意：VitAgent 真栈在线时跑 test:e2e 须带 E2E_MOCK_PORT 覆盖**。
- 遗留/风险：①宿主桥假体是 WebView2 宿主的装置替身，本装置证明的是 webui 侧桥协议消费面；真实宿主（VitShell/Godot）opened→surface 时序仍以真栈手测为准。②test:e2e 场景串行共享 mock 端口（缺省 7878；并行跑两份 npm test:e2e 会撞端口）。③场景 2 的 replying 中间态断言依赖 mock 700ms 延迟回执（装置参数，产品无延迟依赖）。④run1 曾因**驱动侧**断言语义缺陷 FAIL 一次（mock 延迟下 last() 读到 tutor 开场旧文本），修复=assertTextEventually（hasText 过滤+等待），非产品缺陷，失败截图留盘（project-journey-failure.png）。
- 证据：`coord/runs/E2E-WEBUI-SCENARIO-2/`（PROGRESS.md 全日志 + artifacts/：project-journey.log（4 worktree runs + 1 主树 run）、project-journey-final.png、mock-requests.json（20 请求全 200）、host-bridge-ledger.json（桥协议全程）、console-errors.json（0 条）、run1 失败截图）。
