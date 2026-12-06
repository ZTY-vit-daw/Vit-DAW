# 492 SCORE-PICKUP-WEB-1：谱面卡按弱起画小节线（网页端；零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 485 的授权（用户 2026-11-24 晚窗：按小节切换拍号的功能要做；「可以发卡」）。本卡是弱起这条链的网页端那一半，材料与 Go 侧是 491 MATERIAL-PICKUP-GO-1。前置：486 SCORE-METER-MAP-1 已合入 `2b7fdbd6`（谱面模型已带拍号表 `timeSignatures`，单位是拍）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖 486（已合入）
- 目标：
  1. **线格式**：material_score 响应可选 `pickup_beats`（JSON number，有限且不小于 0）。不带 → 0，与现状完全一致（旧版 agent 的缺省语义）；带了但不是有限非负数 → fail-closed，报错写明原因。
  2. **模型**：`ScoreModel` 增加可选 `pickupBeats`（单位是拍；缺省 0；没有该字段的旧模型推导结果与改动前完全一致）。`scoreModelFromNotes` 增加可选的弱起参数，现有调用方式保持可用。
  3. **推导**（`agent/webui/src/scoreworkbench/derive.ts`）：弱起大于 0 时，第一段是从 tick 0 到弱起结束的不足小节；其后从弱起结束处起，按拍号表逐小节铺。小节号从弱起后的第一个完整小节算 1，弱起段不占小节号。拍线：弱起段内不画拍线，其后每小节按自己的拍号画。总小节数不含弱起段。
  4. **直接解析入口**（`agent/webui/src/project/midiScore.ts` 的 `parseMidiScore`）：读 tick 0 的 marker meta（类型 0x06）文本 `VIT_PICKUP_BEATS=<n>`（与 491 的约定一致），作为弱起拍数；文本格式不对 → fail-closed。
  5. **谱面卡消费处**：`projectService.ts` 的 `createTutorScoreLoader` 把响应里的 `pickup_beats` 传给模型构造。
  6. **渲染**：`render.ts` 按新推导结果画；弱起段照常画音符，不画小节号。
  7. **编辑路径**：带弱起的谱进入编辑路径（`createEditBuffer`）fail-closed，错误信息写明「带弱起的谱面目前只支持查看」。
  8. **测试（新增；既有测试文件一个不改）**：
     - vitest 推导：弱起 0.5 拍、3/4、内容到第 12 拍——弱起段 0 到 0.5 拍；其后小节边界在 0.5、3.5、6.5、9.5 拍；总小节数不含弱起段；第一个完整小节的编号是 1。弱起为 0 时，推导结果与改动前一致。弱起与拍号表叠加（弱起 0.5 拍 + 2/4、3/4、2/4 三段表）一例。
     - vitest 其余：`pickup_beats` 线格式不合法 → 抛错；不带字段 → 0；`parseMidiScore` 读 marker 正例与反例；旧模型零变化；带弱起的谱进编辑路径 fail-closed。
     - e2e：新增一个场景，沿用既有装置（mock agent + vite dev + Playwright Chromium headless）：mock 的 `/agent/tutor/material_score` 返回带 `pickup_beats: 0.5` 与 3/4 的谱，断言第一条小节线画在弱起之后、谱面上有预期数量的小节线、第一个小节号是 1。
- 文件域：`agent/webui/src/project/midiScore.ts`（含测试）、`agent/webui/src/project/projectService.ts`（含测试）、`agent/webui/src/project/TutorWidgets.tsx`（仅谱面卡消费处）、`agent/webui/src/scoreworkbench/model.ts`、`derive.ts`、`render.ts`、`edit.ts`（含测试）、`agent/webui/e2e/`。Go 侧不动（归 491）；三个旧场景脚本 `tutor-journey.e2e.mjs`、`project-journey.e2e.mjs`、`beatpad-journey.e2e.mjs` 不动（493 在改它们的工件目录）。工件写 `coord/runs/SCORE-PICKUP-WEB-1/`。
- 并行与资源：零栈；独立 worktree；与 490、491、493 并行。worktree 里的 `node_modules` 沿 445 先例从主检出 `D:/Vit_DAW/agent/webui/node_modules` robocopy 成真副本（Git Bash 下给 robocopy 加 `MSYS_NO_PATHCONV=1`，否则 `/E` 会被转成路径）；浏览器用本机已装的 Chromium headless shell，不联网安装。`node_modules` 与构建产物不得提交。
- 验收标准（主管复跑，在 `agent/webui` 下）：
  1. `npm run test` → exit 0；既有测试文件一个不改、全绿
  2. `npm run build` → exit 0
  3. `E2E_ARTIFACT_DIR=<本卡 worktree>/coord/runs/SCORE-PICKUP-WEB-1/artifacts npm run test:e2e` → exit 0，含新增场景。**必须设 `E2E_ARTIFACT_DIR`**：三个旧场景脚本的默认工件目录指向主检出 `D:/Vit_DAW`，不设会把主检出里别的卡的证据文件改掉（493 未落地）。跑之前确认 127.0.0.1:7878 没被占用，遇到 `already listening` 停下报告。
  4. 回执不超过 15 行：diff 文件清单、三条命令与退出码、vitest 文件数与用例数（改动前后）、e2e 新场景名与断言点、端测覆盖边界声明、「零真栈」
- 停止条件：必须改 Go 侧 → 停下报告；既有测试必须改动才能通过 → 停下报告，写明哪条、为什么；既有 e2e 装置无法把带弱起的谱送到谱面卡 → 停下报告缺什么。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `pickupweb492` / 分支 `pc492-pickupweb` / worktree `D:/Vit_DAW_wt_pc492`（基线 = 本卡的领取提交）
- 回执：（执行侧 `pickupweb492`，两轮）R1 `a96101da`：模型、推导、渲染、回读透传、MIDI marker 解析、编辑路径守门；新增 6 个测试文件与 e2e 场景 `score-pickup-journey.e2e.mjs`；`npm run test` 96 文件 / 1105 用例的前一版为 95 / 1101，`npm run build` exit 0，`npm run test:e2e`（已设 `E2E_ARTIFACT_DIR`）5 个场景 PASS 5。R1 自定「拍号表原点 = 弱起结束处」。R2 `76cfed2a`：按主管裁定把表项位置改为绝对坐标（从谱的起点数），只改 `measureSpansOf` 的表循环；更新「弱起与拍号表叠加」一块测试；新增 `pickupTableConvergence.test.ts`（4 个用例，把直接解析 MIDI、material_score 线格式、直接构造模型三条入口钉在同一推导结果上）。零真栈。
- 验收：**PASS，合入 main `cf8d371d`**（2026-11-24 晚窗）。主管复核：R1 读 model、derive、projectService、midiScore 的 diff，复跑三条命令全 0，主检出 `coord/runs` 零改动；读 diff 时查出原点不一致——487、491 的线格式与 `parseMidiScore` 都从谱的起点数，R1 却从弱起结束处数，单一拍号时看不出来，「弱起 + 换拍号」时小节线会整体错位且不报错。原因是主管写卡时没写清原点，属卡面缺陷。R2 的 derive diff 与裁定一致；主管复跑 `npm run test`（96 文件 / 1105 用例）、`npm run build`、`npm run test:e2e`（5/5）均 exit 0，复跑工件另设目录，主检出零污染。复跑证据已存 `coord/runs/SCORE-PICKUP-WEB-1/supervisor-rerun-artifacts/`。worktree 已在合入后移除（链接检查 0 处）。真实材料链未验，随真栈或手测窗。派发经过：21:07 首次建工作树时 D 盘写满未建成，21:33 清理后重建，21:35 派出。
