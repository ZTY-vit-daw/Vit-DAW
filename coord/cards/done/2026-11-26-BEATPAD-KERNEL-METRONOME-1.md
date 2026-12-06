# 525 BEATPAD-KERNEL-METRONOME-1（课程线 W-3 / M-3 / A5）：节拍器统一走内核（零栈段）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——503 拆卡 W-3；484 勘察 §5 M-3 与 503 REPORT:154；验收清单 A4/A5 行；P3 已过（504）。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约 3 小时 / 依赖 485/490/504（已合入 main）。
- 契约（主管冻结，实现一步走）：
  1. **Web Audio 合成退役**（A4「网页端自己不出声」）：BeatPad 不再创建 AudioContext/oscillator 出声；`clickSchedule.ts` 的 Metronome 出声面退役——表驱动调度逻辑仅当仍有非出声消费方才保留，否则一并退役（自决+回执说明去留）。
  2. **click 开关走内核**：BeatPad 增「节拍器」开关——`/agent/invoke` `set_click`（`beatPadApi.ts` invokeAgent 生产缝先例= set_tempo）；状态显示读回执 `click_track_enabled`（内核 TransportAudioService 回执自带，:247/:1219）。非请求时的一致性（A5「从工具面改拍号，控件随之变」）：复挂载/窗口聚焦时经 `get_project_state`（project.state，music_context）刷新；若该路径拼不出 click 态一致读数 → 停下报告（Go additive 披露归另卡，勿自行加端点）。
  3. **拍号显示以工程为准**（A5）：读 `music_context.time_signatures`（485 披露）——单段显示 `2/4`；多段显示首段+变化点（如 `2/4 → 3/4@5`）；「演示拍号（不写入工程）」标签与本地拍号选择器退役；`data-beatpad-timesig` 锚保留（内容改工程读数；读不到=空+如实披露）。
  4. **tap tempo 保留**（本地估计不变；应用速度仍走 set_tempo 回读核对）。
  5. 谱内换拍号重音=内核 ClickGenerator 行为（484 §3a：内核节拍器零额外工作跟表），webui 零重音合成、零新增视觉拍点。
- 测试：vitest 单测（拍号表显示分派/读回一致性/开关请求体/无 AudioContext）+ `beatpad-journey.e2e.mjs` 扩章（mock /agent/invoke 序列），断言含：开关后请求体 `set_click`、拍号显示随 mock music_context 变、无 Web Audio 发声路径触发。
- 文件域：`agent/webui/src/beatPad/*`、`agent/webui/e2e/beatpad-journey.e2e.mjs`、`agent/webui/e2e/mockAgentServer.mjs`（如需通用 mock 段）、`agent/webui/src/project/ProjectSurface.tsx`（仅限 BeatPadRhythmCard 挂载行，props 形状尽量不变）、`coord/runs/BEATPAD-KERNEL-METRONOME-1/`。**禁动**：`run-all.e2e.mjs`、`lessonMockScript.mjs`、`lesson-journey.e2e.mjs`、`lesson/` 目录、Go 侧一切文件（同窗 524/526 在飞，避撞）。
- 验收标准：`npm run test`、`npm run build`、`npm run test:e2e` 全 exit 0；回执 ≤15 行 + 渲染面覆盖边界声明（AGENTS §5）。
- 停止条件：读回缝拼不出（契约 2）；ProjectSurface 挂点需大改；与 518 playbackMutex 互斥语义冲突。
- 真栈断言（控件↔内核逐项一致、关 agent 窗声音不变、S7 拍点出声）→ E-2 真栈窗（用户在场），本卡零栈。
- 领取：flash 子代理 `beatpad525`（457 产线续任）；worktree `D:/Vit_DAW_wt_pc525` / 分支 `pc525-beatkernel`（基线 main `69976dc9`）。
- **停止记录（beatpad525 / 2026-11-26）**：停止条件「读回缝拼不出（契约 2）」触发——`get_project_state` 内核回执无 click 字段（CommandDispatcher.cpp:3789-3941），且 Go invoke 面经 shadow Summary 固定键投影丢弃 `music_context`（harness.go:1316→12578、shadow.go:180-233），拍号显示生产亦恒空；零实现零 commit，证据与最小解堵路径（内核 click 披露卡 + Go music_context/click 透传卡后重发）见 `coord/runs/BEATPAD-KERNEL-METRONOME-1/STOP-REPORT.md`。worktree 留存零 diff 待重发复用。
- 主管验收（2026-11-26 早窗）：**停止正确**（锚点亲核属实：内核 music_context 组装 CommandDispatcher.cpp:2240-2263 无 click；shadow.go:180-233 键集无 music_context；无只读 transport 端点）。裁定：卡面前提失效，转解堵链 **528（内核披露）+ 529（shadow 透传）**，两卡合入后本卡按原冻结契约重发。卡留 todo 挂起候触发。

回执（beatpad525 重发执行 / 2026-11-26 / worktree D:/Vit_DAW_wt_pc525 / 分支 pc525-beatkernel / 领取基线 e20d5fd4 → 提交 `0fb96c37`，未 push）：
1. 契约五条全落地：Web Audio 合成退役——clickSchedule.ts/.test.ts 整体退役（自决：全仓 grep 无非出声消费方，src 零 AudioContext 构造点，测试静态扫描+e2e 录音陷阱双锚）；「节拍器」开关走 /agent/invoke set_click{enabled} + 回执 click_track_enabled 回读校准（beatPadApi.setClick，fail-honest：缺回显/不一致不面显成功）；拍号读 music_context.time_signatures（单段「2/4」、多段「2/4 → 3/4@5」；读不到=锚空+「拍号不可用（工程未披露）」，本地拍号选择器与演示拍号退役）；tap tempo 保留（tapTempo 零改动，应用速度仍 set_tempo 回读）；零重音合成零新增视觉拍点。
2. 一致性读回（契约 2 A5）：复挂载+窗口聚焦经 get_project_state 刷 music_context（beatPadApi.fetchMusicContext，528/529 解堵面）；开关在途 ref 镜跳过刷新防乱序回包覆盖回执校准；未读数三态 unknown 不假报 on/off。
3. 验收（agent/webui）：npm run test=1168 全绿 exit 0；npm run build exit 0；npm run test:e2e 第三轮 8/8 exit 0——首两轮 lesson-journey 环境时序单败（失败点漂移：章节3快照60s超时/章节9点选靶0；隔离复跑过+第三轮整包全过+526 同型先例）定谳环境非代码，日志留证 coord/runs/BEATPAD-KERNEL-METRONOME-1/e2e/（该场景非本卡文件域，未触碰）。
4. e2e 扩章八点全过（beatpad-journey 章2）：set_click 请求体 {enabled:true}、拍号随 mock music_context 变（聚焦刷新→2/4→3/4@5，开关态跨读一致）、退役面（零 data-beatpad-sig/零演示文案/AudioContext 构造=0）；mockAgentServer 通用 mock 段（get_project_state/set_click 按 529 白名单同形 + invokeBodies 请求账证据面）。
5. ProjectSurface.tsx 仅挂载行注释更新（props 形状零变化）；文件域零越界（commit 0fb96c37 共 14 文件）；运行工件与三轮定谳证据见 coord/runs/BEATPAD-KERNEL-METRONOME-1/RUN-REPORT-REISSUE.md。
渲染面覆盖边界声明（AGENTS §5）：本卡覆盖=浏览器级 DOM 断言（beatpad-journey 章2：拍号锚读数、开关三态、set_click 请求账、AudioContext 录音陷阱零构造）+ jsdom 挂载测交互链；不覆盖真实内核出声（S7 拍点是否真响、控件↔内核逐项一致、关 agent 窗声音不变）——归 E-2 真栈窗用户在场验收，本卡零栈。

## 验收（主管，2026-11-26 早窗·重发轮）

**PASS，合入 main `040532b8`**（重发执行 `0fb96c37`）。diff 亲审：14 文件全在域、tapTempo 零触碰、musicContext.ts 纯函数整表 fail-honest、BeatPad 零 Web Audio 标识符亲验；主管复跑 vitest 1168/build/e2e 8/8 全 0。clickSchedule 整删自决采纳（全仓零非出声消费方）。**lesson-journey 环境时序单败累计三次（章节 3/5/9 漂移，均隔离+整包复跑定谳环境）→ 按 §11 重复出现开修复卡 531。**执行侧主检出簿记提交 927f9be8（单卡文件）采纳——系派发词口径模糊，此后统一：执行侧移卡不提交，主管合簿记。
