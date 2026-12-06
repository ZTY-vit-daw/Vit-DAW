# 508 SCORE-HIGHLIGHT-1（课程线 W-2）：谱面音符高亮图层（零栈 + e2e）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：同 505（503 拆卡 W-2：Q5/S7/S12 的老师讲解高亮——高亮的音集合由程序算出并传入，谱面只做呈现）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 2 小时 / 依赖无。与 505/506/507 并行（文件域不相交）。
- 输入：503 报告 §6 W-2 行（锚点：scoreworkbench 的 render/model 层）；验收清单 Q5（高亮音集合与题库登记一致）、S7/S12（讲解时在谱上高亮）。
- 目标：
  1. scoreworkbench 的渲染模型加 **emphasis 图层**：外部传入「音集合」（按索引或按 pitch+onset 定位，定位方式写明），渲染为高亮样式（颜色/描边，与选中态视觉可区分）；**不改投影语义、不进内核回写、不与既有选中/游标态冲突**（三态并存的测试一例）。
  2. 接口形态：作为渲染入参（props/loader 扩展），消费端（课层）后续接题库高亮数据；本轮在测试与 e2e 场景里用固定音集合驱动。
  3. e2e 场景一例：进入谱面 → 断言高亮音符数与位置（data 层断言即可，不强求像素）。
- 文件域：`agent/webui/src/scoreworkbench/`（render/model 及其测试）、`agent/webui/e2e/`（新增场景）、`coord/runs/SCORE-HIGHLIGHT-1/`。App.tsx 不动。
- 验收标准：`cd agent/webui && npm run test`、`npm run build`、`npm run test:e2e` 全 exit 0（真栈在线时 e2e 用 E2E_MOCK_PORT 覆盖）；回执 ≤15 行（diff 清单、三命令退出码、高亮定位方式、三态并存测试名、e2e 场景名、自行决定点、零栈声明）。
- 停止条件：高亮必须改 VexFlow 版本或渲染管线结构 → 停下报告候选与代价；与选中态语义冲突无法并存 → 停下报告冲突点。
- 领取：flash 子代理 `scorehi508`（scoreworkbench 域产线续任）2026-11-25 晚派发；worktree `D:/Vit_DAW_wt_pc508` / 分支 `pc508-scorehi`；基线 = main `f7354909`。
- 回执：执行侧 `scorehi508`（单轮）。diff：M `render.ts`（EmphasisTarget/EMPHASIS_FILL=#b45309/EMPHASIS_STROKE=#f59e0b/resolveEmphasis/RenderResult.emphasisAnchors+emphasisUnmatched）、M `ScoreWorkbenchPanel.tsx`（emphasis prop 透传渲染入参 + svg host `data-score-emphasis-count/positions/unmatched` 披露）、M `run-all.e2e.mjs`（登记一行）、A `render.emphasis.test.ts`（8 用例）、A `ScoreWorkbenchPanel.emphasis.test.tsx`（3 用例，三态并存=`emphasis, selection and cursor coexist in independent channels`）、A `emphasis-harness.html/.tsx`（dev-only e2e 装置页，gallery 多页先例，不进 build inputs）、A `score-highlight-journey.e2e.mjs`。高亮定位方式=pitch+onset（{pitch: MIDI 0-127, startBeats: 拍}，×GRID_PER_BEAT 整数 tick 精确比对，无浮点容差；未命中 fail-honest 披露不静默；延音链只高亮 onset 符号）。三命令（worktree `agent/webui`）：`npm run test` exit 0（98 文件/1116 用例，本卡 +2 文件 +11 用例）、`npm run build` exit 0、`E2E_MOCK_PORT=7879 npm run test:e2e` exit 0（6 场景 PASS 6，含新场景 `score-highlight-journey`：断言高亮数=3、位置=0.75,2.5,4.5 拍、未命中=0、琥珀字形 ≥3、选中通道空置）。7878 被真实 VitAgent.exe（PID 13752）占用→按卡面机制 E2E_MOCK_PORT=7879 覆盖，真栈未动。自决点：①定位选 pitch+onset（题库按乐理坐标登记更稳）②琥珀色系（≠选中蓝 #60a5fa/游标红）③未命中只披露不报错（呈现层无告警权）④harness 装置页按 gallery 先例放 scoreworkbench/ 下（不触 App.tsx/TutorWidgets，越域零）。worktree 内旧场景默认工件目录被 run-all 刷新（tracked artifacts 运行痕迹，不随分支提交，主检出 coord/runs 零改动）。零真栈（mock 装置 + 本地模式面板，无内核桥）；不 push 不合入，代码未提交待决策验收。工件：worktree 与主仓 `coord/runs/SCORE-HIGHLIGHT-1/`（PROGRESS.md/三命令日志/journey log+截图）。
- 验收：**PASS，合入 main `70582558`**（2026-11-25 晚窗）。主管三门复跑全绿 + render.ts diff 抽查；主检出与分支重复工件以分支版为准。
