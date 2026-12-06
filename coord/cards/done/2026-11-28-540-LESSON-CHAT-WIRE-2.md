# 540 LESSON-CHAT-WIRE-2：把乐局教学环接到真实聊天路径（工具面 + 上下文 + 纪律段）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-28 晚窗
- 派发确认：[535](2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md)（用户列为展演必做第一项）的止损修复；依据 [539 取证报告](../../runs/539-FORENSICS-1/REPORT.md)（H-A 成立【强】+ 提示 / 上下文伴生缺口【中】），AGENTS §8 要求先补锚点再修。主管裁定开卡。
- 验收负责人：lead；真栈复验 3/3 后交用户裁对话质量。
- 优先级 / 预估 / 依赖：P0（展前必做）/ 零栈实现 1 轮 + 真栈 3 轮 / 依赖 main（含 WIRE-1 调用侧截获）。与 537 共用 `goalrunner_chat.go`，合入顺序由 lead 串行处理。

## 缺陷（539 结论，锚点见报告）

真实产品聊天路径（`runAgentLoopChat` → goal 循环 → `message_loop.go`）上：

1. **模型工具面没有 `lesson.*`**。工具面是 system 文本「Allowed tools」（`agentloop/message_loop.go:4278-4289`）；续轮把原文与新句合并后重算 capability，原文关键词把集合钉在某个包上（如「旋律」→ midi），包求交白名单无 lesson 行（`chat/goalrunner_chat.go:4622-4674`、`5197-5203`），CatalogSummary 同步收窄（`tools/capability_pack.go:23-45`）；模型强调用也会被 `allowedTool` 拒（`message_loop.go:657`）。
2. **教学环纪律段与 `lesson_context` 都到不了模型**。ordinary 路径的 system 是硬编码骨架、不渲染任何 ruleset 段（`message_loop.go:4392-4489`）；`injectLessonTeachingContext` 唯一生产调用点在直连 chat 路径（`chat/server.go:7541`，只有斜杠命令轮到达），agentloop 入口只调了 `injectCompositionPlanContext`（`goalrunner_chat.go:209-211`）。

## 修复（只做加法；按会话状态触发，不靠消息文本）

**A. 工具面（状态触发为主）**：当前工程存在活跃乐局会话时，无论消息文本与 capability 集如何，`AllowedTools` 与 CatalogSummary 都包含 lesson 族——在包求交之后追加（与 `agentLoopBaseTools()` 同层的恒在集），并按步相位给最小集：
- 讲解相位（teach）→ `lesson.status` + `lesson.enter_quiz`；
- 答题相位（main）→ `lesson.status` + `lesson.summary` + `lesson.continue`；
- 其余相位 → `lesson.status`（收局步是否放 `lesson.close`，按引擎语义定并在回执写明理由）。

相位以引擎状态为准（`lessonrun.State`）；取不到状态 → 不放行任何推进类工具（fail-closed）。可以另加 509 同型的关键词 intent 作补充，但不得作为唯一触发。

**B. 上下文**：`runAgentLoopChat` 入口补 `s.injectLessonTeachingContext(ctx, chatContext)`，与 `injectCompositionPlanContext` 并排，覆盖 fresh / resume / continue 三个分支（续轮也要带 `lesson_context`，含最近作答回执）。

**C. 纪律段**：ordinary 路径的 system 在 `lesson_context` 在场时追加 `shared.discipline.lesson_loop`（与 ruleset 同源渲染，不另复制一份文本）；无 `lesson_context` 时 system 逐字节不变。

**D. 披露测试（零栈；必须先红后绿）**：
1. 活跃乐局 + 续轮合并文本（原文含「旋律」）→ `AllowedTools` 与 CatalogSummary 含 `lesson.enter_quiz`。
2. 活跃乐局各相位的工具最小集；无乐局会话 → 不含任何 `lesson.*`；取不到状态 → 无推进类工具。
3. fresh / resume / continue 三个分支的循环上下文都带 `lesson_context`。
4. prompt 渲染断言（用 `VIT_AGENT_PROMPT_RENDER_PATH` 钩子或等价的装配函数）：乐局轮 system 含 lesson_loop 段与 `lesson.enter_quiz`；非乐局轮 system 与基线逐字节一致（既有 parity / 字节锁定测试保持绿）。

先写测试跑出红，再实现到绿；红的原始输出留在工件目录。

## 文件域

- `agent/internal/chat/goalrunner_chat.go`（入口注入 + 工具面恒在集）、`agent/internal/agentloop/message_loop.go`（system 追加纪律段）、`agent/internal/tools/capability_pack.go`（仅在 CatalogSummary 需要时做加法）、`agent/internal/chat/lesson_teaching.go`（只加辅助函数）、对应测试文件。
- 越域（`lessonrun` 引擎、判分、catalog 工具定义、前端）先停卡上报。续轮 `turnsUsed` 继承与 `limit_reached` 预算语义是遗留观察点（539 §复验），不在本卡修。

## 自动门（worktree 内，全部 exit 0）

`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`。

## 停止条件

需要改引擎 / 判分 / catalog 定义；非乐局轮 system 无法保持逐字节一致；既有 parity 或字节锁定测试需要修改才能过。

## 真栈复验（lead 另行放行，本卡零栈实现不含启栈权）

重建 agent → `run_lesson_e2_stackwindow.ps1 -LlmLeg -LlmRuns 3`（新工件目录，累计上限 9 run），agent 进程设 `VIT_AGENT_PROMPT_RENDER_PATH=<run 工件>/agent_prompt_render.jsonl` 抓同意轮 system 存证；按 535 卡口径判 3/3。

- 领取（2026-11-28 20:0x，lead 代登记）：owner=`lessonwire540`（免费车道 freeflash，GLM-5.3-Flash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_lessonwire2`；分支 `pc-lesson-chat-wire-2`；基线 main `d1f8fad18`（领取时主检出只有两个内核运行态 XML 改动与未跟踪 run 工件）。
- 回执（执行侧 lessonwire540，2026-11-28，零栈完成；未经决策验收）：
  - worktree `D:/Vit_DAW_wt_lessonwire2` / 分支 `pc-lesson-chat-wire-2` / 基线 main `c0a40fb72`（领取时干净）；本卡两个提交 `257a6a906`（披露测试红态先行）→ `0f374ab38`（实现 A+B+C）；未 push、未合并、未碰主检出。改动 5 文件（3 源 +2 测试，+759/-2）：`agent/internal/chat/lesson_teaching.go`、`agent/internal/chat/goalrunner_chat.go`、`agent/internal/agentloop/message_loop.go`、新增测试 `agent/internal/chat/lesson_chat_wire2_test.go` 与 `agent/internal/agentloop/lesson_loop_prompt_test.go`。
  - 披露测试红→绿（红原始输出 `coord/runs/540-LESSON-CHAT-WIRE-2/red_chat_disclosure.log`、`red_chat_e2e.log`，均 EXIT=1）：
    - D.1 `TestLessonActiveSessionDisclosesQuizToolOnMergedResumeTurn`：红=合并旋律续轮 Allowed tools 缺 lesson 行（缺行即遮蔽复现）→绿=Allowed tools 与 CatalogSummary 均含 lesson.enter_quiz。
    - D.2 `TestLessonActiveSessionPhaseMinimalToolSets`（10 相位子测）+ `TestLessonNoSessionKeepsToolFaceByteIdentical`（3 负例）+ `TestLessonOverlayDoesNotLeakIntoFreeStateFace`：红=各相位缺 lesson.status →绿=相位最小集精确匹配（加法之外零增删）；无会话/无引擎/损坏会话三负例实现前后均绿（钉字节不变与 fail-closed）；free-state ccb 面实现前后均绿。
    - D.3 `TestLessonContextReachesLoopContextsOnAllThreeChatBranches`（经 runAgentLoopChat 真实入口 + httptest 假 LLM + `VIT_AGENT_PROMPT_RENDER_PATH` 钩子）：红=fresh 分支模型快照无 lesson_context（red_chat_e2e.log）→绿=fresh/resume/continue 三分支快照均带 lesson_context，且 resume（合并旋律轮=535 形态）system 的 Allowed tools 行含 lesson.enter_quiz。
    - D.4 `TestLessonLoopDisciplineAppendedOnlyWithLessonContext`（装配函数级）+ `TestNonLessonChatTurnKeepsSystemPromptClean`（产品路径负例）：红=system 无 lesson_loop 段 →绿=lesson 轮 system 尾块与 ruleset embed 段逐字节同源（HasSuffix 钉死），非乐局轮与非 map 载荷与基线表达式逐字节一致；既有 parity/字节锁定测试（ruleset_parity_test 等）未改全绿。
  - 自动门（worktree 内，`agent/` 下，全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/agentloop -count=1`（chat 134.5s / agentloop 6.3s）。
  - 相位最小集与裁定理由：相位按引擎状态泛化——讲解相={teach,brief}（lessonrun.Continue 的引擎合法前提相，machine.go 守卫表），答题相={main,equivalent,rhythm,pitch,technique,versions}（SubmitAnswer/SubmitPractice/Preference 的受理相），收局步 kind=closing→放 `lesson.close`（E9 Close 是收局步唯一引擎合法出口，machine.go 对 closing 的 continue 直接拒收，LessonSaved 要求 active closing 步），其余/未知相位→只读 status；取不到状态/无会话→零 lesson 行（fail-closed）。卡面括号只标 knowledge 的 teach/main，实践/成曲步按同语义映射，未扩卡面集合。
  - 文件域内披露两点：(1) `lesson.continue` 补了 `req.Args` 的 review_id/student_choice 透传（lesson_teaching.go 辅助 lessonSoftReviewChoiceArgs+一行 call site）——无透传则答题相的 continue 是必错工具（引擎 "continue only valid from teach phase"），A7 软评议选择路径（引擎无相位守卫）才使卡面答题相集合引擎合法；(2) contextruntime 投影未动——node.phase/kind 是 chat 侧 raw requestContext 的判定源，模型可见 lesson_context schema（契约字段）不变。
  - 边界与未做：catalog 只注册 status/enter_quiz/summary 三行，lesson.continue/close 无描述行→CatalogSummary 点不了名（补行=改 catalog 定义=停止条件，未越域）；Allowed tools 行与 allowedTool 门、WIRE-1 截获按名单匹配，调用面完整。free-state ccb 面与零 capability 全量面不加不改（全量面本就含 lesson 族）。真栈未跑（本卡零栈无启栈权）；复验按卡面：重建 agent → `run_lesson_e2_stackwindow.ps1 -LlmLeg -LlmRuns 3`，`VIT_AGENT_PROMPT_RENDER_PATH` 抓同意轮 system 存证。遗留观察点（539 §复验）：续轮 turnsUsed 继承与 limit_reached 预算语义不在本卡修。
  - 工件目录：`coord/runs/540-LESSON-CHAT-WIRE-2/`（PROGRESS.md、red_chat_disclosure.log、red_chat_e2e.log、gate_full_test.log）。

## 验收返工回执（lessonwire540，2026-11-28，四步全落地，零栈）

1. **卡面回执提交**：`4c760b4d6`（先于 merge 单独提交）。
2. **merge main**：合并提交 `2d7b1bee1`，唯一冲突 `agent/internal/chat/goalrunner_chat.go`（入口注入区），按裁定解为两行并存（教学上下文在前、画像在后），最终形态（goalrunner_chat.go:211-218）：
   ```go
   injectCompositionPlanContext(chatContext) // COMPOSITION-PLAN-INJECT-1：有界作曲计划注入（无计划时不动）
   // LESSON-CHAT-WIRE-2 (540) 修复 B：活跃乐局会话 ⇒ lesson_context 注入。……
   s.injectLessonTeachingContext(ctx, chatContext)
   // 537 LEGAME-PERSONA-1（返工 R2，539 §8.1）：工程级画像有界注入挂到真实循环
   // 入口——fresh 与 resume 续轮都从本 chatContext 继承（collected 才写；additive）。
   s.injectLessonPersonaContext(ctx, chatContext)
   ```
   其余 537 文件（lesson_persona.go/-test、contextruntime、helpers、webui、簿记）自动并入无冲突。
3. **相位收紧**（先改测试红→再改实现绿；红证 `coord/runs/540-LESSON-CHAT-WIRE-2/red_phase_tighten.log` EXIT=1，恰 5 个收紧相位失败）：
   - teach / brief → `lesson.status` + `lesson.enter_quiz`（保持）；
   - **main** → `lesson.status` + `lesson.summary` + `lesson.continue`（唯一保留 continue 的相位：仅带 review_id/student_choice 的 A7 软评议选择路径引擎合法，无参必错）；
   - **equivalent / rhythm / pitch / technique / versions** → `lesson.status` + `lesson.summary`（不再暴露 lesson.continue；ContinuePassed 只接受 teach/brief 出发，machine.go:107）；
   - closing → `lesson.status` + `lesson.close`（保持）；取不到状态 → 零 lesson 行（保持）。
4. **工具说明块**：`agent/internal/agentloop/message_loop.go` 新增常量 `messageLoopLessonToolUsageNote`，在 `messageLoopLessonLoopDisciplineBlock` 内紧随 shared.discipline.lesson_loop 段之后追加——continue：仅用于学生在软条件评议做出选择后带 review_id+student_choice 调用，讲解推进用 lesson.enter_quiz；close：仅收局步、学生给出工程名后调用。只在 lesson_context 在场渲染，非乐局轮逐字节不变；未进 ruleset embed（该段 applies_to 两族，进段会改中性族字节面）、未加 catalog 行。红证 `red_usage_note.log` EXIT=1（缺说明块）→绿，D.4 增字节组合断言（baseline+段+说明块）。

自动门（返工后，`agent/` 下全 EXIT=0）：`go build ./...`；`go vet ./internal/chat ./internal/agentloop`；`go test ./internal/chat ./internal/contextruntime ./internal/agentloop -count=1`（chat 127.3s / contextruntime 1.0s / agentloop 5.0s，`gate_full_test_rework.log`）。合并后七条披露测试全绿。未 push、未合并回 main；真栈复验仍待 lead 放行。

## 验收（lead，2026-11-28 20:1x）

- **零栈腿 PASS，合入 main `1a2516c5a`**（`--no-ff`；分支 `dd65da3f4`，已含与 537 的入口相邻行合并：教学上下文注入在前、画像注入在后）。
- 主管复跑两轮全绿（`0f374ab38`、返工后 `dd65da3f4`）：go build / vet / chat·contextruntime·agentloop 三包。
- 主管抽审：`goalrunner_chat.go:211-218` 两行注入并存；`message_loop.go` 的纪律段与说明块仅在 `lesson_context` 在场时渲染，否则为空串（非乐局轮逐字节不变）；相位映射 `agentLoopLessonSessionTools` 与收紧后的集合逐项一致。
- 主管核对引擎：`lessonrun/machine.go:107 ContinuePassed` 只接受从 teach / brief 出发的 continue，作答相位一律拒绝——不存在绕过提交的路径；据此把 continue 从 equivalent / rhythm / pitch / technique / versions 相位移出。
- 证据已复制到主检出 `coord/runs/540-LESSON-CHAT-WIRE-2/`（红态日志四份 + 门日志 + PROGRESS）。
- 域内披露：`lesson.continue` 补 review_id / student_choice 透传（软条件评议路径）。未加 catalog 行（会改非乐局轮全量目录文本），改以仅乐局可见的说明块交代 continue / close 的使用条件。
- **真栈复验**：535 重跑 3 轮（被测 agent `agent/bin/VitAgent-540.exe`，main `1a2516c5a` 构建，sha256 `464aeb7e…`），结果记入 535 卡。卡待真栈结果后收口。
