# 486 SCORE-METER-MAP-1：谱面卡按小节画线（拍号表；只读显示路径；含 material_score 回读透传）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——同 485：用户 2026-11-24 晚窗裁定按小节切换拍号的功能要做，并对「现在就发 M-1 和 M-4」答复「可以发卡」。依据勘察 [METER-CHANGE-RECON-1](../../runs/METER-CHANGE-RECON-1/REPORT.md) §4、§6（拆卡建议里的 M-4）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖无；与 485（`VitApp/`）、487（`agent/` 的 Go 侧）并行，文件域不相交
- 目标：
  1. **统一的数据形状。** 拍号表是数组，每项 `{start_beat, numerator, denominator}`：`start_beat` 是从谱的起点数的拍数（四分音符为 1 拍，可以是小数），按升序，首项为 0，最后一项的拍号延续到曲末。网页端模型里的字段名用 `timeSignatures`，每项 `{startBeat, numerator, denominator}`，单位是拍，**不是** `ScoreModel` 内部 `GRID_PER_BEAT` 网格的 tick。
  2. **两条入口产出同一个模型字段。**
     - (a) `agent/webui/src/project/midiScore.ts` 的 `parseMidiScore`（直接解析 MIDI 字节）：由 0x58 事件建表，`startBeat = tick ÷ ppq`。同一轨内多段拍号不再抛错。没有 0x58 → 单项 4/4。同一位置重复出现相同值合并。跨轨冲突（同一位置两个不同值，或两轨的拍号序列不一致）仍 fail-closed，报错写明位置与两边的值。
     - (b) `agent/webui/src/project/projectService.ts` 的 material_score 回读（`TutorMaterialScoreResponse`、`createTutorScoreLoader`）：响应若带 `time_signatures`，透传给 `scoreModelFromNotes`，后者增加一个可选的拍号表参数。响应不带该字段 → 单拍号 4/4，与现状完全一致（旧版 agent 的缺省语义）。字段格式不合法（不是数组、空数组、`start_beat` 不是升序或首项不为 0、分子分母不是正整数）→ fail-closed，报错写明原因。
     - `scoreModelFromNotes` 现有的调用方式（只传 notes 与单个拍号）保持可用。
  3. **模型带表，旧状态零变化。** `ScoreModel` 增加可选的 `timeSignatures`。没有该字段的旧模型与草稿按单拍号（既有 `timeSignature`）处理，推导结果与改动前完全一致（AGENTS §11 缺省语义）。表只有一项时，该项与 `timeSignature` 必须一致，不一致 fail-closed。
  4. **推导按表。** `agent/webui/src/scoreworkbench/derive.ts` 的小节线、小节号、总小节数、每小节的拍线全部按拍号表逐小节推导（小节长度 = 该小节拍号的「分子 × 4 ÷ 分母」拍）；换拍号的小节起点给出该小节的拍号，供渲染标出。
  5. **渲染。** `render.ts` 与谱面卡消费处按新推导结果画小节线，并在每个换拍号的小节起点标出拍号。布局与交互不变。
  6. **编辑路径不动。** 谱面工作台的编辑、草稿存盘、写入内核（`draft.ts`、`kernel.ts`、`edit.ts`、`ScoreWorkbenchPanel.tsx`）仍只支持单拍号；带多段拍号表的谱进入这些路径时 fail-closed，错误信息写明「多段拍号的谱面目前只支持查看」。`save_score_draft` 契约不变。
  7. **分母边界。** 沿用现状（v1 只认分母 4）；拍号表里任何一项分母不是 4，整个解析 fail-closed 并写明位置。
  8. **测试（新增；唯一允许改动的既有测试见第一条）。**
     - 允许改动的既有测试只有一条：`agent/webui/src/project/midiScore.test.ts` 164–174 行「多段拍号（值不同）：fail-closed」。把它的断言改成新行为（4/4@0 与 3/4@480 → 两项表 `{0,4,4}`、`{1,3,4}`，不再抛错），测试名同步改。其余既有测试文件与用例一个不改。
     - vitest 解析：含三段拍号事件的 MIDI（2/4@tick 0、3/4@960、2/4@2400，PPQ 480）→ 表三项 `{0,2,4}`、`{2,3,4}`、`{5,2,4}`。夹具可用 main 上的 `coord/lesson-designs/music-creation-unit2/assets/midi/pitch-repeat_annotated-phrase_F_96bpm_v2.mid`（只读加载或按字节内联，不得修改夹具）。
     - vitest 推导（同一夹具）：小节边界在 0、2、5、7、9 拍（即模型网格 tick 0、8、20、28、36），共 4 小节，各小节拍线数为 2、3、2、2。
     - vitest 其余：跨轨冲突仍抛错；无 0x58 → 单项 4/4；单项表与 `timeSignature` 不一致 → 抛错；分母 8 → 抛错；`time_signatures` 字段格式不合法 → 抛错；无表字段的旧模型推导与单拍号路径一致；多段谱进入草稿与编辑路径 fail-closed。
     - e2e：`agent/webui/e2e/` 新增一个场景，沿用既有装置（mock agent + vite dev + Playwright Chromium headless，见 `coord/runs/E2E-WEBUI-SKELETON-1/gates.md`）：mock 的 `/agent/tutor/material_score` 返回带三项 `time_signatures` 的响应（音符照夹具的 15 音），断言谱面 SVG 画出 4 个小节、第 2 小节起点出现 3/4 标记。不自建另一套测试机制。
- 文件域：`agent/webui/src/project/midiScore.ts`（含测试）、`agent/webui/src/project/projectService.ts`（仅 material_score 回读类型与 `createTutorScoreLoader` 的透传，含测试）、`agent/webui/src/scoreworkbench/model.ts`、`derive.ts`、`render.ts`（含测试）、`agent/webui/src/project/TutorWidgets.tsx`（仅谱面卡消费处）、`agent/webui/e2e/`、`agent/webui/package.json`（仅当新场景需要登记脚本）。`draft.ts`、`kernel.ts`、`edit.ts`、`ScoreWorkbenchPanel.tsx` 只允许加 fail-closed 守门。Go 侧不动（归 487 TUTORSIM-TIMESIG-1）；`agent/webui/src/beatPad/` 不动（归 M-3）。工件写 `coord/runs/SCORE-METER-MAP-1/`。
- 并行与资源：零栈；独立 worktree；与 485、487 并行。worktree 里的 `node_modules` 沿 445 先例从主检出 robocopy 成真副本（R1 已就位）；浏览器用本机已装的 Chromium headless shell，不联网安装。`node_modules` 与构建产物不得提交。
- 验收标准（主管复跑，在 `agent/webui` 下）：
  1. `npm run test` → exit 0；除授权的那一条外既有测试一个不改、全绿，新增测试全部通过
  2. `npm run build` → exit 0
  3. `npm run test:e2e` → exit 0，含新增场景
  4. 回执不超过 15 行：diff 文件清单、三条命令与退出码、端测覆盖边界声明、「零真栈」
- 停止条件：必须改 Go 侧或 `save_score_draft` 契约才能完成 → 停下报告；除授权的那一条以外，既有测试必须改动才能通过 → 停下报告，写明哪条、为什么；既有 e2e 装置在扩域后仍无法把带三段拍号的谱送到谱面卡 → 停下报告缺什么，不要交付只有 vitest 的半成品。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `scoremeter486` / 分支 `pc486-scoremeter` / worktree `D:/Vit_DAW_wt_pc486`（基线 = 本卡的领取提交）
- 回执：（执行侧 `scoremeter486`）R1 `05a6140e` 停止报告（卡面与既有测试矛盾；material_score 数据链在 `projectService.ts`，属域外）。R2 `5f085ac0`：源码与测试改 10、增 7，另有 e2e 新场景 `score-meter-journey.e2e.mjs`；`npm run test` 89 文件 / 1054 用例（改前 83 / 1003），`npm run build` exit 0，`npm run test:e2e` 4 个场景 PASS 4。
- 验收：**PASS，合入 main `2b7fdbd6`**（2026-11-24 晚窗）。主管复核：读 derive、model、midiScore、projectService、edit 的 diff 与授权改动的唯一一条既有测试；复跑 `npm run test`（1054 全过）、`npm run build`、`npm run test:e2e`（4/4）均 exit 0。登记两点：
  1. 三个旧 e2e 场景脚本把运行工件固定写到主检出的证据目录（`resolve(REPO_ROOT, "..", "Vit_DAW", …)`）。主管在工作树里复跑时改动了主检出 6 个既有证据文件；已另存到 `coord/runs/SCORE-METER-MAP-1/supervisor-rerun-spill/`，并把那 6 个文件恢复为各卡验收时的版本。今后复跑须设 `E2E_ARTIFACT_DIR`；脚本默认值另开卫生卡。
  2. 合并后主检出复验 `npm run test` 首跑 exit 1：1054 项全过，但 vitest 另报 1 个未处理错误（`ScoreWorkbenchPanel.test.tsx` 在测试环境拆除后 React 调度任务 `window is not defined`）。原始输出尾部已存（同目录 `vitest-main-unhandled-tail.log`）；隔离复跑 3 次、整包复跑 2 次均 exit 0。按不稳定测试首次失败记录，再出现则开修复卡。

  端测覆盖边界：换拍号渲染由浏览器级 e2e 覆盖；弱起的小节线偏移未做（另开卡）；真实材料链待真栈或手测窗。
- 修订记录：R1（commit `05a6140e`，只含 PROGRESS）停止报告两条成立——① 卡面目标与既有测试 `midiScore.test.ts` 164–174 行期望相反，卡面没有消解；② material_score 的数据链经 `projectService.ts`，不在文件域，mock 传入的拍号表会被映射层丢掉。主管改卡（2026-11-24 晚窗）：显式授权改那一条测试；文件域加入 `projectService.ts`；定死拍号表用「拍」做单位；Go 侧拆出为 487 TUTORSIM-TIMESIG-1（`ParseMidi` 现在不读 0x58，material_score 响应没有拍号，网页端一律按 4/4 画线）。
