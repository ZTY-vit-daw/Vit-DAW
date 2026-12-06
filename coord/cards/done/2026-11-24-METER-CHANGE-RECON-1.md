# 484 METER-CHANGE-RECON-1：按小节切换拍号（谱内换拍号的节拍器）可行性勘察（只读，零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-24 晚窗：「传统 DAW 是有根据小节或时间切换拍号的节拍器切换功能的，这个我们能补吗？如果有这种谱例，我们需要这种功能。」教材谱例《我向党来唱支歌》为 2/4、3/4 混合（主管对原页核实）。课程设计裁定档 §九 第 1 条。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1（课程设计线）/ 零栈约 1 小时 / 无依赖
- 目标：只读勘察，回答「要补什么、改哪里、怎么拆卡」。每条结论带代码锚点（路径:行号）。六个问题：
  1. **现状·内核拍号**：375 KERNEL-TIMESIG-1（`coord/cards/done/2026-11-16-KERNEL-TIMESIG-1.md`）合入后的命令面与数据模型——`VitApp/Source/Service/TimeSignatureService.{h,cpp}`、`CommandDispatcher.cpp`、`VitHeadlessService.cpp`、`VitApp/Tests/TimeSignatureTests.cpp`。工程是否只有一个全曲拍号；它怎样写进引擎（是不是引擎 TempoSequence 的拍号点）；读回与披露路径（`music_context.time_signature`）。
  2. **引擎能力**：仓库内的 tracktion engine（子模块，位置自行定位）是否支持多个拍号点——定位 TempoSequence / TimeSig 的插入、删除、按位置查询接口，给出头文件锚点；工程保存时拍号点是否随引擎状态持久化；transport 的小节/拍位置是否随之变化。只读源码，不编译、不跑栈。
  3. **现状·节拍器**：(a) agent 工具 `toggle_click` / `set_click`（`agent/internal/tools/catalog.go` 1245–1246 行附近）在内核侧落到哪里、是否真有内核侧 click、它是否读拍号、无头或无 GUI 下能否出声；(b) webui `agent/webui/src/beatPad/clickSchedule.ts` 与 `BeatPad.tsx` 的拍点调度（现只认一个 numerator）、状态存在哪里、与工程拍号是否同一份；(c) 两者会不会同时出声。
  4. **现状·谱面推导**：`agent/webui/src/project/midiScore.ts`、`agent/webui/src/scoreworkbench/derive.ts` 及其测试：读 MIDI 时是否只取第一个时间签名事件、遇到谱内换拍号会怎样；小节线与拍号表头怎样推导。
  5. **课程脚本接线面**：按已裁定机制（进入某题时，固定脚本把工程拍号切到该题），现有固定脚本 / 导师循环里拍号切换从哪里发起（`agent/internal/edu`、`coursetemplate`、`legamedesign`、`harness` 中 time signature 相关处）；若把「单一拍号」换成「拍号表」，要动哪里。
  6. **拆卡建议**：按「内核命令面与披露 → agent 工具面 → 节拍器读拍号表 → 谱面按小节画线 → 课程脚本接线 → 真栈烟测」给卡清单：每卡目标、文件域、验收命令、依赖与并行关系、风险；标明哪些可零栈、哪些必须真栈。
- 文件域：只写 `coord/runs/METER-CHANGE-RECON-1/`（`REPORT.md`，必要时 `ANCHORS.md`）。不改任何源码、卡片、索引、名册。
- 并行与资源：只读主检出 `D:/Vit_DAW`（零生产代码，无 worktree）；零栈、零构建、零 LLM 调用；不启栈、不编译；不提交、不推送。
- 验收标准：
  1. `REPORT.md` 六个问题逐条有答案，每条结论带锚点；凡是读源码没能确认的，明确标「未确认」并写明需要什么证据（哪条真栈命令或哪个测试），不得把推断写成事实。
  2. 第 6 项给出卡清单表。
  3. 回执不超过 12 行，明确「零栈、只读、未改任何文件（run 目录除外）」。
- 停止条件：需要编译或启栈才能回答的问题 → 列为「未确认 + 所需证据」，不自行启栈；发现与本卡无关的缺陷 → 只记录。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `meterrecon484` / 只读主检出，无 worktree、无分支
- 回执：（执行侧 `meterrecon484`）报告 `coord/runs/METER-CHANGE-RECON-1/REPORT.md`：六个问题逐条有结论与锚点；未确认 4 项（U1 无头下内核 click 是否实际出声、U2 两套节拍器同响、U3 `insertTimeSig` 在 VitApp 无头路径的行为、U4 click 重拍音色默认）；拆卡建议 6 张（M-1 内核拍号表命令面与披露 / M-2 agent 工具面 / M-3 节拍器读表 / M-4 谱面按小节画线 / M-5 真栈烟测 / M-6 课程接线）。零栈、只读、未做 git 写操作。
- 验收：**PASS**（2026-11-24 晚窗，主管抽查）。亲核 7 处锚点全部属实：引擎 `insertTimeSig` / `removeTimeSig` / `getTimeSigAt`（`tracktion_TempoSequence.h` 134、137、150、153、159、72、75 行）；`midiScore.ts` 228–230 行遇多段拍号抛错；`TransportAudioService.cpp` 731、747、760 行只翻 `edit.clickTrackEnabled`；`ClickNode.cpp` 的 `getBeatInfo` 以 `getBarsBeats().getWholeBeats() == 0` 判小节首拍（读完整拍号序列）；`edu/command.go` 对 `TimeSigSettingCount > 1` 显式拒绝；`compile_tables.go` 155 行的 `tempo-and-meter` 闭包只有 `set_tempo`；VitApp 对 `emphasiseBars` 零写点。结论采信：引擎原生支持多段拍号点，内核节拍器自动跟随；缺口在内核命令面、谱面推导、课程接线与网页节拍器统一。未确认 4 项留真栈窗。实施卡（M-1 至 M-6）是否现在发，候用户裁定。
