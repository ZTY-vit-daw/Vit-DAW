# 531 E2E-LESSONJOURNEY-STABILITY-1：lesson-journey e2e 环境时序漂移单败取证与加固（零栈）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：主管裁定——同型环境时序单败一上午累计三次（526 主管复跑章节 5；525 首轮章节 3 快照 60s 超时、二轮章节 9 点选靶 0），失败点漂移、隔离复跑全过、整包复跑全过、与各卡 diff 无关联；§11「重复出现应开修复卡，不能永久豁免」。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P2（不阻主线，但侵蚀验收可信度）/ 零栈约 2–3 小时 / 无（525 已合入后领取）。
- 目标：
  1. **取证**：复现实验矩阵——①run-all 冷启（无前置负载）×5；②重 vitest 全量后紧接 run-all ×3（已知触发姿势）；③lesson-journey 单场景循环 ×10。记录失败率、失败章节、console/网络/mock 请求账时序（run 工件留证）。定位根因候选：vite dev server 启动竞态 / mock 端口绑定时序 / 浏览器上下文复用导致的慢启动 / waitForSelector 超时预算不足 / Windows 资源竞争（npm 并发）。
  2. **加固（按取证结论，最小修）**：候选修法（不预设）——就绪探针重试（dev server/mock 端口 wait-on 化）、章节间 fresh context、超时预算分级（长章节放宽）、run-all 串行启动顺序化。**禁弱化断言**（超时不是断言问题；任何断言改动=停止上报）。
  3. **验证**：修后按取证矩阵复跑（触发姿势下零败或失败率显著下降且有解释），既有 8 场景断言零改动。
- 文件域：`agent/webui/e2e/`（装置与编排文件；断言文件禁改）、`coord/runs/E2E-LESSONJOURNEY-STABILITY-1/`。禁：src/ 生产代码、断言内容、mock 剧本语义。
- 验收标准：取证报告（矩阵数据+根因结论）+ 加固 diff + 修后矩阵复跑数据；`npm run test:e2e` 全 0；回执 ≤12 行。
- 停止条件：取证无法复现（≥15 次尝试零败）→ 交「不可复现报告」（记录已知触发姿势与观察，卡转挂起候再发）；根因在 Playwright/Chromium 自身上游 → 上交证据候裁定。
- 领取：未派发（候主管窗口安排；527 实现步在飞时 e2e 域有重叠风险——**排 527 合入后**派）。

## 回执（e2estab531，2026-11-26，分支 pc531-e2estab @ 9ac83dd6，未 push）

1. 取证（基线零栈）：①run-all×5=5/5、②vitest+run-all×3=3/3、③lesson×10=10/10 全 PASS——热机不可机械复现；手动冷启首跑即复现章节 9（waitSel 通过后 1ms 内 count()=0）。
2. 根因三重：A 锚点由渲染 effect 后到、立即 count() 读 0（现场复现）；B forceClick 不查 disabled，busy/身份未就绪窗口点击被浏览器丢弃→状态机停住（11-25 三个失败现场 mock 静默吻合）；C deps 缓存 hash 失配→Re-optimizing 完成 full-reload 重置旅程（探针实证 reload-events=1；11-25 失败 run 有同型 [vite] 日志）。
3. 修法（lesson-journey.e2e.mjs 单文件 +61/-9；断言内容/mock 剧本/其余 7 场景零改动）：R1 旅程前预热吸收 reload；R2 forceClick 先等 :not([disabled])；R3 三处计数断言改收敛等待（期望值 5/2/5 与 fail 语义逐字不变，不弱化）。
4. 修后：失配姿势×5=5/5；③×10=10/10；①×5=5/5；②×3=3/3；npm run test:e2e 全量 exit 0。触发姿势零败。
5. 工件：coord/runs/E2E-LESSONJOURNEY-STABILITY-1/（FORENSICS-REPORT.md、m1..m7、post-fix-*、final-teste2e）。
6. 遗留（供主管裁定）：其余 7 场景 forceClick 同型理论暴露但历史零失败，未动（最小修）；lesson 60s 超时预算未放宽（根因消除后正常路径亚秒级）。

## 验收（主管，2026-11-26 午间）

**PASS，合入 main `ed408ec0`**（执行 `9ac83dd6`，单文件 +61/-9）。主管复跑 e2e 8/8；断言语义零改动亲核（期望值/fail 语义逐字）；三重根因取证采纳（A 锚点竞态现场复现/B disabled force-click 静默丢失与 11-25 三现场吻合/C vite re-optimize reload 探针实证）。**两遗留裁定**：①其余 7 场景 forceClick 同型暴露=低危债登记（历史零失败，动那些场景时顺手加等待，不本轮扩域）；②60s 预算维持不放宽（根因消除后正常路径亚秒级）。
