# 545 LESSON-FINAL-GATE-EXEMPT-1：乐局轮豁免终答闸门的「写 MIDI」前提（+ 口语回复免修复）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：依 [544 取证](../../runs/544-FORENSICS-1/REPORT.md) Q1 / Q6 / Q8 的推荐（A2 为一晚首步，A4 次选）；lead 裁定采纳「A 先行、B 列中期」，用户知会。续用 540–543 执行线。
- 验收负责人：lead；真栈复验 = [535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md) 卡剩余 3 run。
- 优先级 / 预估 / 依赖：P0 / 零栈 1 轮 / 依赖 main（543 合入后）。

## 根因（544 Q1）

`messageLoopFinalIssue`（`agentloop/message_loop.go:10491-10511`）的 MIDI 分支读 `state.input.UserText`（10501 `messageLoopUserRequestedMIDINotes`）；乐局自由对话首句含「旋律」「写」→ 前提恒真；UserText 在 goal 生命周期内只追加、永不刷新（`chat/goalrunner_chat.go:514-515`、`4514-4521`；Summary 恒为首句，`runner.go:816`），每个续跑片继承（`message_loop.go:181`）。每个 `final:true` 都过闸（11167-11171），issue 非空 → 追加 `<final_gate>` 消息并重试 → 模型反复重答直到片预算耗尽 → 占位句。

## 修复（两个独立提交，A2 先）

**A2（必做）**：`messageLoopFinalIssue` 开头——`state.input.Context` 含 `edu_jam_lesson_context` 时跳过 MIDI 分支（10501-10510）；`mix.observe` 分支保留。

**A4（应做；若实现复杂或测试不稳可停在 A2 并说明）**：乐局轮的口语回复免修复——在 `interpretModelReply`（约 10902）或 `parseMessageLoopOutput`（约 4636）：乐局轮、零 JSON 候选、无 invoke 标记 → 按 `{"final":true,"reply":<原文>}` 收下；另加 DSML 剥壳候选（包裹内为合法 JSON 时直解）。**有 invoke 标记（模型想调工具）时必须按工具调用处理，不得当作纯文本终答。**

## 测试（先红后绿，红的输出留工件）

1. A2：`lesson_context` 在场 + UserText 含「旋律…写」+ 零写工具 → final 放行；无 `lesson_context` → 闸门原判（逐字节同行为）。
2. A2 回归：535 形态（续跑片继承 UserText）下 `final_gate` 不再产生 issue。
3. A4：DSML 包裹的合法 JSON 调用被直解为工具调用；纯口语回复在乐局轮收为终答（零额外模型调用）；含 invoke 标记的文本不被当作纯文本；非乐局轮解析行为逐字节不变。
4. 既有 agentloop / chat 字节锁定与 parity 测试零改动、全绿。

## 文件域

`agent/internal/agentloop/message_loop.go` + 测试。越域先停卡上报。

## 自动门

`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`。

## 真栈复验（lead）

重建独立 agent → 535 第 4 次装置调用（第 7–9 run，卡面预算内最后一次）。

- 领取（2026-11-28 21:2x，lead 代登记）：owner=`lessonwire540`（续用；免费车道）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`（先合入 main 再续）。
- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree/分支同 540–543；开工 `git merge main`（fast-forward 到 `0723f121a`；541/542 工件目录 main 未含，已从本地折回为未跟踪文件保证据链）。两个独立提交：A2=`f26f74e72`、A4=`e8d2fe9b8`（A2 先）；未 push、未合并。改动 3 文件（`agent/internal/agentloop/message_loop.go` + 2 新测试文件），全部在卡面文件域内。
  - A2：`messageLoopFinalIssue` 在 MIDI 前提前按 `messageLoopLessonSessionActive`（requestContext 含 edu_jam_lesson_context 载荷，与 540–542 同谓词形态）跳过 MIDI 分支；media/compressor/mix.observe 分支保持（测试 1 钉 mix.observe 乐局轮仍拦）。
  - A4：折叠 `messageLoopFoldLessonPlainReply`——活跃乐局会话 + 原文无非原文 JSON 候选 + 无 invoke 标记（`<invoke`/`<tool_call`/`<tool-use`/`"tool_calls"`）→ `{"final":true,"reply":<原文>}` 收下，零修复调用、turnsUsed 不增；DSML 剥壳 `dsmlWrappedJSONCandidates`——`<tag>…</tag>` 内层以 `{` 开头才收候选（decode 形状校验兜底）。开发途中探针发现候选列表恒含原文自身、`len>0` 判据恒真——改为「非原文候选」判据（已在代码注释与测试佐证）。
  - 披露测试红→绿（工件 `coord/runs/545-LESSON-FINAL-GATE-EXEMPT-1/`）：
    1. `TestLessonSessionTurnSkipsMIDIFinalGatePremise`：红=`red_a2.log` EXIT=1（544 Q1 issue 原文）→绿=lesson_context 在场 final 放行；同测非乐局腿两侧绿=无 lesson_context 闸门原判逐字节一致。
    2. `TestLessonContinuationShapeNoFinalGateIssue`（535 形态：续跑片继承旋律 UserText）：红=同日志 →绿=final_gate 无 issue；mix.observe 分支保留钉两侧绿。
    3. A4：`TestLessonTurnPlainReplyFoldsWithoutRepair` 红=`red_a4.log` EXIT=1（乐局口语腿烧 2 次模型调用且 goal failed）→绿=恰 1 次调用收为终答；`TestNonLessonPlainReplyKeepsRepairBehavior`（非乐局仍走修复链失败）与 `TestLessonTurnInvokeMarkerNotFolded`（invoke 标记不折叠）两侧绿钉；DSML：`TestParseMessageLoopOutputStripsTagWrappedJSON` 与 `TestDSMLWrappedToolCallDirectDecode` 两侧绿——如实报告：balanced 候选已覆盖「包裹内合法 JSON」主形态，剥壳候选为纵深加法（红腿在口语折叠）。
    4. 既有 agentloop/chat 字节锁定与 parity 测试零改动、全绿（gate_full_test.log）。
  - 自动门（两提交后重跑，`agent/` 下全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`（chat 136.1s / agentloop 5.7s）。
  - 未做边界：544 B（乐局轮独立循环语义）与续轮预算继承语义未动；引擎/判分/catalog/前端/ruleset 文本未碰；非乐局轮解析与闸门行为逐字节不变（四钉+全量回归佐证）。真栈未跑，复验归 lead（535 第 4 次装置调用，第 7–9 run）。
  - 工件目录：`coord/runs/545-LESSON-FINAL-GATE-EXEMPT-1/`（PROGRESS.md、red_a2.log、red_a4.log、gate_full_test.log）。

## 验收返工回执（lessonwire540，2026-11-28，A4 invoke 标记收紧）

- 洞确认（探针）：DeepSeek 真栈形态 `<｜DSML｜ calls><｜DSML｜ invoke name="lesson.enter_quiz"></｜DSML｜ invoke></｜DSML｜ calls>` 在原判据下 marker=false、foldable=true——会被折叠成纯文本终答吞掉工具意图（同意轮 4/4 所依赖的 planner_error→repairOutput 通路被绕开）。
- 新判据（保守取向，写在 messageLoopReplyHasInvokeMarker 注释）：误报=退回既有修复链（=改动前行为，多烧一次修复调用）；漏报=吞工具调用。故 (1) 词面标记不区分大小写：`invoke`/`dsml`/`<tool`/`function`/`"tool_calls"`；(2) 正则兜底 `(?s)<.{0,16}invoke`——`<` 后 16 字符内出现 invoke，覆盖全角/Unicode 分隔符与属性形态。
- 披露测试红→绿（`red_a4_rework.log` EXIT=1）：a. `TestLessonTurnDSMLEmptyInvokeNotFolded`（真栈原文逐字）红=1 次调用折叠 → 绿=走修复链（≥2 次调用、DSML 文本不漏为终答）；d. `TestLessonTurnEnglishMarkerWordsNotFolded`（invoke/dsml/function 英文口语三例）红 → 绿=一律不折叠。b（DSML 合法 JSON 工具调用直解）与 c（纯中文口语恰 1 次折叠）保留既有测试两侧绿。
- 自动门（返工后重跑全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`（chat 132.3s / agentloop 5.8s，`gate_full_test_rework.log`）。返工提交：见分支最新 commit（A4 之上）。
- 工件增补：`red_a4_rework.log`、`gate_full_test_rework.log`。

## 验收（lead，2026-11-28 晚窗）

- - **零栈腿 PASS，合入 main `7f5b13dda`**；主管验收返工一次（A4 的工具调用标记探测认不出 DSML 形态，已改为保守取向并以真轨原文补测试）；返工后 `5b9521432` 主管复跑全绿。[裁定](../../rulings/2026-11-28-545-LESSON-FINAL-GATE-EXEMPT-1-pass.md)。
- 真栈证据：535 复验轮 4——每轮响应 2–6 秒、无占位句，run 3 整条旅程通过。余项 A1 / A3 / B 候用户。
