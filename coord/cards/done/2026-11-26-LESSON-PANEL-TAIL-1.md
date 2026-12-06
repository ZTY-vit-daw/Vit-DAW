# 526 LESSON-PANEL-TAIL-1（520 尾工）：课程面板补三场景 + teach 相位材料卡（零栈）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——520 回执「待补 3 场景与 teach 相位材料卡 v0 未呈现记录在案」；gate 2026-11-25 晚窗② 下一轮首排第三张。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约 3 小时 / 依赖 520+518+523（已合入 main `bbb9aee2`）。
- 目标：
  1. 补 3 e2e 场景（520 契约 §7 清单 #3/#4/#11 的缺口，沿既有 8 章节旅程先例，mock 剧本进 `lessonMockScript.mjs`）：
     - **L-Q-SCORE**（#3）：choice_score 并排 ScoreCardView 答错链一轮 + score_click 点选 toggle（`data-lesson-score-click-target` 序号断言）→ 多点一错 → 修正提交全对；断言 click_ordinals 请求体=已点集合（mock 请求账）。
     - **L-Q6-FAIL**（#4）：failed → 讲解呈现 → 下一知识点；StepNav 该步 done+failed 徽标+redo 钮在场。
     - **listen_only 单列**（#11 的 listen_only 腿独立成场景）：listen_only 步继续链；closing 腿（命名→E9→摘要）若顺手并入（不强制，可留 E-1 余量）。
  2. **teach 相位材料卡呈现**：teach 相位挂材料卡——只读谱面渲染（沿 520 SnapshotReview 的 scoreModelFromNotes/renderScoreInto 先例）+ MaterialAudition 试听控件（518 缝，含 gallery 装置页先例的挂载形状）；数据源=E2 enter 回执 payload 的 `materials[]`（520 契约 §4 已用其 `bars` 窗边界）。v0=在场可读可听（mock 载荷）；Q1 完整形态候真栈腿。E2 回执形状撑不起 teach 相位材料 → 停下报告（可能需 lessonrun additive，本卡禁改 Go 侧）。
  3. vitest 组件测试随新呈现面补；既有 8 章节 88 断言与 523 修复零回退。
- 文件域：`agent/webui/src/lesson/*`、`agent/webui/e2e/lesson-journey.e2e.mjs`、`agent/webui/e2e/lessonMockScript.mjs`、`agent/webui/e2e/run-all.e2e.mjs`（仅当新增场景文件需注册时）、`coord/runs/LESSON-PANEL-TAIL-1/`。禁：`beatPad/*`、`mockAgentServer.mjs`、`ProjectSurface.tsx`、Go 侧一切文件（同窗 524/525 在飞，避撞）。
- 验收标准：`npm run test`、`npm run build`、`npm run test:e2e` 全 exit 0；回执 ≤15 行（新场景断言数、teach 材料卡挂点、覆盖边界声明）。
- 停止条件：E2 回执无 teach 相位材料形状；与 518 MaterialAudition 挂载冲突；既有章节需要弱化才能过。
- 领取：flash 子代理 `lessonpanel526`（520 产线续任）；worktree `D:/Vit_DAW_wt_pc526` / 分支 `pc526-lessontail`（基线 main `69976dc9`）。

## 回执（lessonpanel526，2026-11-26）

- 完成：worktree `D:/Vit_DAW_wt_pc526` / `pc526-lessontail`，commit `08d088ef`（基线 main `69976dc9`；未 push）。改 4 文件全在文件域：lessonMockScript.mjs、lesson-journey.e2e.mjs、lessonReducer.ts(+test)。
- 三场景落地：章节 9 L-Q-SCORE 30 条 PASS 行（choice_score 并排 ScoreCardView×2、点选靶序号断言、click_ordinals 请求体 [2,4,5]→修正 [2,4] 请求账断言）；章节 10 L-Q6-FAIL 10 条（failed 徽标+讲解谱面在场+StepNav done+failed+redo）；章节 11 listen_only 4 条（继续链进实践 brief）。closing 腿沿用章节 5（§7 #11 并入认定）。
- 支撑改动（goal1 必需）：reducer failed 保服务端 highlight 讲解在场（Q6 讲解呈现）+ correct/failed 按回执 record 同步 StepNav 徽标；vitest +1（总 1145 全过）。
- 验收：`npm run test`=1145 全过 / `npm run build` / `npm run test:e2e`=8 场景 PASS 8 FAIL 0，全 exit 0；既有章节 1–8 断言与 520 基线**逐行 diff 空**（87 行一致；证据 coord/runs/LESSON-PANEL-TAIL-1/ch1-8-*.txt）。首轮 e2e 曾失败一次（q6fail reset 未置 main 相位，执行偏差），修锚后复跑全过，失败日志留卷。
- **goal 2 teach 相位材料卡：按停止条件 1 停止**——E2 回执无 teach 相位材料形状（engine.go:492-497 仅 main 相位附 payload；StepConfig 无 teach 材料字段；audition 腿另缺 audio_file_path 与 lesson-journey mock 路由）。证据与补救建议（lessonrun additive）见 `coord/runs/LESSON-PANEL-TAIL-1/STOP-REPORT-goal2-teach-material-card.md`。未改 Go 侧，未伪造 mock teach 载荷。
- 渲染面覆盖边界声明：本卡改动过面板渲染行为两处（failed 讲解保持、StepNav 徽标同步）——由 e2e 章节 10 的浏览器级 DOM 断言覆盖（Chromium headless 真渲染），webui 渲染面门槛以该 e2e 为准；未新增面板布局/样式面（lesson.css 未动）。零栈：未触真实栈，Q1 完整形态与真栈验收留后续腿。

## 验收（主管，2026-11-26 早窗）

**goal 1+3 PASS，合入 main `d86fc084`**；goal 2 停止正确（锚点亲核：engine.go:493-497 仅 Main 相位附载荷、course.go 无 teach 材料字段）→ 转 **530 LESSON-TEACH-MATERIAL-1**（已写卡候领）。主管复跑 vitest 1145/build/e2e；e2e 含一次环境时序单败（重 vitest 后章节 5 waitForSelector 超时）——隔离复跑 11 章节全过+整包复跑 8/8 全过，与 diff 无关联，定谳环境单次事件非代码缺陷（不标记 known flaky，再发即开修）。
