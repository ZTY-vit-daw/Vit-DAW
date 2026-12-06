# 537 LEGAME-PERSONA-1：乐局展开与人设对话

- 发卡：Codex PC 辅助决策流「复核乐局命名与回流方案」，2026-11-28。
- 派发确认：用户确认设计并要求入卡，11 月 28 日下午开工后领取、实现并准备手测。执行 owner 和主线顺序由 PC 主管开工时登记。
- 验收负责人：PC 主管决策流。用户手测评估自然程度及人设效果。
- 依赖：D6-A 乐局对话面和 C 层开场白已合入。与 D6-B2 串行修改共享对话组件。535 真栈窗口与本卡按栈台账串行。
- 依据：[乐局命名与人设流程](../../decisions/2026-11-28-legame-naming-and-persona-flow.md)。

## 行为

1. 从已绑定且尚未开始的乐局工程进入同一条工程对话。Vit 问候并允许直接开始。选聊两句时开启人设对话。用户确认或跳过后才进入现有乐局内容。问候和人设属于工程前置对话，课程节点与轨迹进度从现有首节点开始。已有进度的乐局按原进度恢复。
2. 两问起步，最多三个问题。第一问自然交换称呼，例如「我叫 Vit，你也可以给我起个名字。我怎么称呼你？」用户只提供自己的称呼时沿用 Vit。第二问只了解希望 Vit 像什么样的人、用什么口吻交流。首问答复已给出人设时，直接采用。第三问只在需要澄清时使用。用户跳过时使用已有信息和默认值（「你」、Vit、当前乐局默认语气）。
3. 人设主问题支持从已审核的预设随机抽取。用户已透露部分偏好时，允许 LLM 围绕剩余信息现场组织一句，预设可作生成失败时的回退。每次只发一条问题，同一次提问在刷新或重连时复用已发文本。用户主动给出的「说话直点」「别太客套」等表达偏好可以进入人设。
4. 保存工程级双向称呼和简短人设描述，保留用户原意。按工程身份隔离，旧工程缺少画像时使用默认值。以有界字段注入后续工程聊天和启用时的 C 层节点开场白，既有称呼、角色或语气有修改时按本工程更新。画像只调整称呼、语气和措辞，课程状态、判分、动作授权和工具规则由现有机制决定。若 C 层开场白有缓存，画像变化后使用对应画像的新缓存结果。

## 人设问句预设

- 「这局，你想跟什么样的人聊音乐？」
- 「这局里，你希望我是个什么样的搭档？」
- 「聊音乐的时候，你跟什么样的人最聊得来？」
- 「要是咱们坐在一块儿聊音乐，你希望坐你旁边的是个什么样的人？」
- 「这局你想让我带点什么性格？」
- 「这局跟我聊天，你希望是个什么感觉？」
- 「你想把我当成什么样的人，跟你一起聊这段音乐？」
- 「什么样的人跟你聊音乐，你会觉得特别合拍？」

现场追问示例：「你说的‘像朋友’，是希望我说话随意一点吗？」用户说「像我乐队里那个说话很直的朋友」时即可用一句自然回应确认并进入乐局。三问上限、默认值和开始条件由程序执法。

## 文件与验收

- 文件域：`agent/internal/chat/` 的乐局人设、实际聊天和节点开场接线及对应测试。`agent/webui/src/project/ProjectSurface.tsx` 的乐局挂载，`agent/webui/src/lesson/conversation/`、对应 API 接线和浏览器旅程。工程级画像复用现有工程存储约定。若需改课程引擎、判分、宿主入口或通用历史协议，先报主管核对文件域。
- 自动门：在 `agent/` 跑 `go test ./internal/chat -count=1`，在 `agent/webui/` 跑 `npm run test`、`npm run build`、`node e2e/lesson-conversation.e2e.mjs`，均需 exit 0。覆盖一次说齐后直接开始、跳过及模型回退、三问上限、进度只启动一次、刷新/重开恢复、旧工程默认值、另一工程隔离。检查实际模型请求携带用户设置的双方称呼和人设。
- 真栈：沿 `scripts/run_lesson_e2_stackwindow.ps1` 扩展现有装置，按栈台账占用并留 DOM、模型请求及进度证据。验证退出 0 后刷新并核对 `启动VitShell.cmd` 实际启动的产物，再交用户手测。真模型预先固定 3 条对话（一次说齐、两问完成、需要一次追问），每条一轮独立旅程，3/3 满足称呼与人设准确、三问内结束及正常启动。分别记录表达偏差、进度或界面错误、环境中断。同一确定性故障连续两次停止原样重跑。

## 下午手测

1. 用 `启动VitShell.cmd` 打开新建的模拟课乐局。确认问候先出现，内容和进度还在起点。选择先聊两句，回复「叫我小林，我叫你阿维。你像我乐队里那个说话很直的朋友就行。」确认 Vit 顺势接话并开始，称呼没有颠倒，开场以后仍能看出这个口吻。
2. 另开一局，只回复「叫我小林」。确认 Vit 沿用原名，问一句关于这局人设的问题。回复「像个温和的老师，说话别太客套」，开始后问一个音乐问题，确认措辞体现约定。重开后进度和画像可继续使用。
3. 再开一局，选「直接开始」。确认使用默认称呼和语气，乐局正常进入，且另一局的画像没有带过来。

- 领取（2026-11-28 18:2x，lead 代登记）：owner=`legamepersona537`（免费车道 freeflash，GLM-5.3-Flash；PC；ZCode 主管会话派发）；worktree `D:/Vit_DAW_wt_persona1`；分支 `pc-legame-persona-1`；基线 main `dc118ba31`（领取时主检出只有两个内核运行态 XML 改动和未跟踪 run 工件，没有待提交实现）。先做零栈实现（无启栈权）；真栈腿由 lead 在 535 释放栈后另行放行。e2e 须用 `E2E_MOCK_PORT` 避开 7878/7879/7880（与真栈端口重合）。
- 回执：待实现。记录测试命令和退出码、真实栈 run ID、用户手测路径与实际结果。

### 执行回执（2026-11-28 晚，legamepersona537，零栈腿）

- 执行位置：worktree `D:/Vit_DAW_wt_persona1`，分支 `pc-legame-persona-1`，领取基线 `dfaa7cd5e`（干净）；未 push、未合并、未碰 main。分支提交：`2cd542734`（D6-B S0，e2e 陈旧断言对齐，主管另批）→ `aa4237f40`（Go 腿）→ `4d4a786f6`（webui 腿）→ `635a8611b`（e2e 腿）。
- 改动清单（14 文件）：
  - Go 新建 `agent/internal/chat/lesson_persona.go`（工程级画像 `​.vit_agent/<uuid>/lesson/persona.json`，schema `vit.lesson_persona.v1`；流程机：两问起步/最多三问程序执法/一次说齐/跳过默认/asked_text 单值复用/含糊答案一次澄清；LLM 现场问句 `VIT_LESSON_PERSONA_LLM` 默认关、失败/超时回退 8 条卡面预设随机；GET `/agent/lesson/persona`；chat 拦截面 `handleLessonPersonaChat` 挂 goalrunner `handleEduJamChat` 之后——greeting 只吃封闭选词、q_* 期作答收口、done 放行；上下文有界注入 `lesson_persona` 仅 collected 时写）+ `lesson_persona_test.go`（13 例）。
  - Go 接线：`lesson_opener.go`（开场白 system prompt 并入画像 + 缓存键追加画像指纹→画像变化重新生成）、`server.go`（mux 注册 + 注入点）、`goalrunner_chat.go`（拦截面插点）。
  - webui：`lessonApi.ts`/`types.ts`（persona 读面封装）、`LessonConversation.tsx`（persona 相位：问候门 fail-open、选项经新 prop onSend 走工程对话、asked 复用+线程去重、done→start 恰一次、aliveRef 卸载守卫）、`ProjectSurface.tsx`（onSend 透传）、`conversation.css`（persona 相位并入裸消息隐藏选择器）、`LessonConversation.test.tsx`（+6 例，既有 17 例断言逐字未动）。
  - e2e：`lessonMockScript.mjs`（persona 状态机 + GET persona + chatReply 拦截面，reset 连带）、`mockAgentServer.mjs`（lesson 场景 chat 先经 chatReply，其余场景逐字不变）、`lesson-conversation.e2e.mjs`（P1–P4 前置对话断言 + 断言 A 按渐进披露本意对齐：开场节点点=1、测验点=0，前置对话消息点合法在场）。
- 自动门（全 exit 0）：
  - `cd agent && go build ./...` → 0
  - `cd agent && go test ./internal/chat -count=1` → 0（137.9s，含 537 前既有全量）
  - `cd agent/webui && npm run test` → 0（110 文件 / 1268 测试 / 0 unhandled errors）
  - `cd agent/webui && npm run build` → 0
  - `cd agent/webui && E2E_MOCK_PORT=18779 node e2e/lesson-conversation.e2e.mjs` → 0（P1 问候先出现且进度未启动、P2 刷新复用已发文本、P3 一次说齐→进度恰好启动一次+画像回执小林/阿维/collected、P4 直接开始→默认称呼且上一局画像不串场；既有 A–H 断言原样全过）
  - 附：practice 场景回归 `E2E_MOCK_PORT=18780 node e2e/lesson-conversation-practice.e2e.mjs` → 0（共享 mock 改动无回归）。
- 七情形覆盖落点：一次说齐（Go 测试+e2e P3）、跳过及模型回退（Go 测试）、三问上限（Go 测试）、进度只启动一次（webui 测试+e2e P3/P4）、刷新/重开恢复（webui 测试+e2e P2）、旧工程默认值（Go 测试+e2e P4 fail-open）、另一工程隔离（Go 测试）；「实际模型请求携带双方称呼和人设」= Go 测试断言 opener 请求 system 含双方称呼与人设原文、且画像变化→缓存键换键重生成。
- 实现要点补充（供验收参照）：问候门只挂在会话面（`?lessonSurface=conversation`，默认关的面板路径行为逐字不变）；问候文本为确定性模板（「你好，我是 Vit。这一局已经备好了——想直接开始，还是先聊两句？」）；Vit 侧问句与完结回话均为确定性模板，人设口吻由 C 层开场白（LLM）消费画像承载。
- 未做边界：真栈腿未跑（无启栈权）——`scripts/run_lesson_e2_stackwindow.ps1` 扩展、真模型 3 条对话预固定、DOM/模型请求/进度证据留痕、`启动VitShell.cmd` 入口产物核对均待真栈窗口； VitShell 手测三条待真栈放行后执行。e2e 工件：`coord/runs/LEGAME-PERSONA-1/e2e/`（截图 9 张 + 请求账 + 日志）。

### 返工回执（2026-11-28 深夜，legamepersona537，零栈腿）

- 执行位置：同 worktree `D:/Vit_DAW_wt_persona1`、分支 `pc-legame-persona-1`；开工先 `git merge main` → `bfc32b513`（无冲突；coord/runs/534-D6A-CONV 等既有工件有主管复跑留下的未提交改动，按纪律未 add 未还原）。零栈、无启栈权、e2e 端口 18779/18780。
- 【1 必修·跳过用已收集信息】`lesson_persona.go`：新增 `lessonPersonaCompleteWithGathered`——跳过时任一非缺省段（双向称呼/人设）→ `status=collected` + 新增持久化字段 `completed_via:"skip"`（`vit.lesson_persona.v1` 内 additive，omitempty，旧记录零迁移），下游注入门与 C 层开场白门（都查 collected）照常消费；什么都没说 → 纯默认值不变。测试：改掉钉死现状的 `TestLessonPersonaTwoQuestionsThenSkip`（原 :290-293 断 default → 改断 collected+skip+称呼保留），新增 `TestLessonPersonaSkipKeepsGatheredInfoDownstream`（先聊两句→叫我小林→跳过→注入 user_address=小林/vit=Vit、开场白 prompt 含小林且不含未收集的阿维）。
- 【2 必修·画像到达真实聊天路径】（文件域扩三处，全 additive，照 lesson_context 既有带法）：
  - a. `contextruntime/context.go`：新增 `LessonPersonaContextKey/"lesson_persona"`、`LessonPersonaSchemaVersion`、边界常量；`Snapshot` 加 `LessonPersonaContext`（`lesson_persona,omitempty`）；`Build` 调 `projectLessonPersonaContext`（缺键/空/形状不符/schema-only=nil=无画像；字段越界在快照边界截断并记 truncated；render_note 不进快照）。旧状态缺省语义=无画像，补旧记录往返测试（`TestLessonPersonaSnapshotLegacyRoundTrip`：旧 JSON 无该字段→反序列化→再序列化不引入键）。
  - b. `agentloop/helpers.go`：neutral 重建拷贝（`modelSnapshot.LessonPersonaContext = full.LessonPersonaContext`，:104 区域）+ 投影后重挂（`projected["lesson_persona"]`）+ `dropLessonPersonaOmission` 孪生（fresh/resume/continue 三支共用 buildModelContextSnapshot，单点覆盖）。
  - c. `chat/goalrunner_chat.go:214`：runAgentLoopChat 入口 `injectCompositionPlanContext` 旁加 `s.injectLessonPersonaContext(ctx, chatContext)`（540 的 injectLessonTeachingContext 相邻行按主管预案合入时处理）。
  - d. 披露测试先红后绿：`agentloop/lesson_persona_model_context_test.go`（`TestFreeStateNeutralModelSnapshotKeepsBoundedLessonPersona` + `TestModelSnapshotKeepsLessonPersonaOutsideFreeState`，用真实装配函数 buildContextSnapshot+buildModelContextSnapshot 取证）。红证据：`coord/runs/LEGAME-PERSONA-1/rework/r2-disclosure-RED.txt`（exit 1，两测运行期失败：「真实装配的 full snapshot 丢失 lesson_persona——Build 无投影、键写了没人读」）；绿证据：同两测 PASS（free-state neutral 分支画像在场且 plugin 身份照旧剥离、degradation 不假报 omitted；非 free-state 分支在场；无画像基线模型 JSON 不含 lesson_persona 键=与改动前逐字节一致面）。C 层开场白链不动（主管已确认不受影响）。
- 【3 应修·词形归一化】`lesson_persona.go` 新增 `lessonPersonaNormalizeUtterance`（去首尾空白+句末标点 。！？!?；;、，,~～… 后比对封闭词形；只作用于匹配，作答原文/抽取/存储仍保原意）；greeting 与 q_* 跳过比对都走归一化。测试：新增 `TestLessonPersonaGreetingWordFormNormalization`（「直接开始吧。」拦到收口、「先聊两句？」问出 Q1、「跳过！」收口、「随便说说嘛。」原样放行不偷轮）。
- 【4 清理】e2e 删除补丁引入的重复「A」块头+重复 `waitSel(s0_opening)`；`lessonPersonaOpenerSystemPrompt` 注入前重申截断（称呼≤16、人设≤160，防手改 persona.json 越界），`TestLessonPersonaOpenerSystemPrompt` 补越界断言。
- 返工自动门（worktree 内，全 exit 0）：`cd agent && go build ./...`=0；`go test ./internal/chat ./internal/contextruntime ./internal/agentloop -count=1`=0（134.1s/0.72s/5.2s）；`npm run test`=0（110 文件/1268 测试/0 unhandled）；`npm run build`=0；`E2E_MOCK_PORT=18779 node e2e/lesson-conversation.e2e.mjs`=0（P1–P4+A–H 全过）；`E2E_MOCK_PORT=18780 node e2e/lesson-conversation-practice.e2e.mjs`=0。工件：`coord/runs/LEGAME-PERSONA-1/rework/`（r2-disclosure-RED.txt、e2e/、e2e-practice/）。
- 未做边界：真栈腿仍未跑（无启栈权）；539 §Q7 的 H-A 工具面/纪律段修复归 540 卡，本卡未动；assembleChatInput 直连路径注入保持原样（其键现已由 contextruntime 投影接读，死点消除）。

### 真栈腿装置回执（2026-11-28 深夜，legamepersona537，零栈装置部分）

- 装置改动（全部 additive，默认路径逐字不变）：
  - `scripts/lesson_e2_stackwindow.py`：新增 `--persona-leg`（+944/−0，git diff 实证纯加法）——`PersonaLegJourney` 四旅程（speak_all 一次说齐 / two_questions 两问完成 / clarify 需要一次追问·自适应 / control_direct 直接开始对照），每旅程各自 `POST /agent/lesson/document/create` 新建乐局工程；复用 535 腿的建工程/L0 身份核对/逐轮取证/失败分类/同形态×2 止损机制，不另起机制。硬断言只锁确定性面：P0 未开始+greeting 门、P1 第一问闭式模板+asked_count=1、P2 人设对话零课程写入（逐轮 steps/events 前后逐字节）+ 画像落盘内容（小林/阿维/直；小林/Vit/温和；clarify ≤3 问；直接开始=你/Vit/default 且 completed_via 空）、P3 start 恰一次（resumed=false→node_entered(s0)=1→二次 start resumed=true 且不再进节点）、P4 聊天轮不改写画像、P5 工程隔离（另开一局后逐字段重读旧工程画像）。`--persona-opener-switch/--persona-llm-switch` 只记录开关状态（clarify 旅程：stage=done 时如实记「生产未发澄清问（说齐路径）」，问题数 ≤3 硬断言不受影响，不判失败）；`--persona-render-path` 解析 VIT_AGENT_PROMPT_RENDER_PATH 的 jsonl，按会话归属报告「开始后的音乐问题」轮是否携带双方称呼与人设（记录面，不判）。模型回复措辞只记录原文。报告=`lesson_e2_persona_report.json` + `lesson_e2_persona_summary.md`。
  - `scripts/run_lesson_e2_stackwindow.ps1`：`-PersonaLeg`（默认关）+ `-PersonaOpener/-PersonaLLMQuestion/-PersonaTurnTimeout/-PersonaDocument`；agent 进程 env 注入 VIT_AGENT_PROMPT_RENDER_PATH=<run>/agent_prompt_render.jsonl（开关开时另设 VIT_LESSON_LLM_OPENER=1+DEBUG / VIT_LESSON_PERSONA_LLM=1）；-PersonaLeg 与 -LlmLeg 互斥校验；DryRun 计划/prereq/report/verdict 面齐。
- 自测桩（零栈，桩绑 127.0.0.1 临时端口，从不触碰 7878/7879/8787/5555/5556，不启内核/agent/VitShell/Godot）：`coord/runs/LEGAME-PERSONA-1/device/stub_persona_agent_face.py`（生产镜像状态机：封闭词形/抽取/一次说齐/跳过收口/完结模板 + `--render-file` 模拟 prompt render 落盘 + `--opener-on` 模拟 C 层回执）+ `selftest_persona_leg.ps1`（5 场景走真实驱动体）。
- 自动门（全 exit 0）：`-DryRun`=0；`-DryRun -PersonaLeg`=0；535 `selftest_llm_leg.ps1` 回归 52/52=0（默认路径与 llm-leg 零回归）；`selftest_persona_leg.ps1` 43/43=0（正例 2 案 × 4 旅程全过、披露解析 disclosed=true、开关记录面；负例 3：说齐后仍发第二问→product_defect 且被 `P2_speak_all_no_second_question` 捕获、直接开始带上一局画像→product_defect 且被 `P2_direct_default_receipt` 捕获、create_fail→environment）。
- 自测期间修复的桩/装置缺陷（均在源码内，记档备查）：stub 渲染写盘在 handler 锁内二次取非重入锁→死锁（改同锁约定注释）；驱动 `_journey_state` 未初始化→device_defect（补 __init__）；selftest repo-root 少一层目录；selftest 对 isolation_leak 失败 stage 的期望写错（实际 persona_receipt）。
- 未做边界：真栈运行未跑（等 lead 放行窗口；跑时按 535 口径 `-LeaseOwner/-LeaseCard 537 -PersonaLeg`，工件目录新一轮）；DOM/CDP 不在本腿（无 VitShell，报告如实 deferred）；模型措辞质量记录不判，交用户；VIT_LESSON_LLM_OPENER=1 时的 [lesson_opener] agent 日志原文不解析（以 enter_step 回执 opener 字段为 C 层证据）。
- 自测工件：`coord/runs/LEGAME-PERSONA-1/device/selftest_run5/`（43 checks 明细）、`.../device/llm_leg_regression/`（535 回归 52 checks）。
## 验收（lead，2026-11-28 20:0x）

- **零栈腿 PASS，合入 main `f940316e9`**（`--no-ff`，含 D6-B S0）。[裁定](../../rulings/2026-11-28-537-LEGAME-PERSONA-1-pass-zerostack.md)。
- 主管复跑两轮全绿（返工前 `cd5b834cf`、返工后 `8834f965f`）：go build / vet / chat·contextruntime·agentloop 三包 / vitest 1268 / build / 两条 e2e；主检出合入后复验见裁定。
- 只读复核（R4）：10 过 / 1 问题——skip 后已收集称呼不进下游注入；539 §8：画像在真实聊天路径到不了模型。两项均已在返工中修复，主管抽审属实（红→绿证据在案）。
- 带注接受：挂载 effect 重跑无同级 start 守卫（服务端幂等兜底，既有姿态，非本卡新增）；`VIT_LESSON_PERSONA_LLM` 默认关（演示需显式设，与 C 层开场白同策略）。
- **未做**：真栈腿（装置扩展 + 真模型 3 条对话）、用户手测三条。卡保持 doing，待真栈腿回执后收口。
- **真栈腿装置（零栈部分）PASS，合入 main**：主管复跑 `selftest_persona_leg.ps1` 43/43、535 腿回归 52/52；diff 核对——py 无删改，ps1 仅卡名/模式标签扩展。真栈运行（`-PersonaLeg`）与用户手测三条仍未做。

## 真栈腿结果（2026-11-28 21:04–21:05，lead 亲跑）

- 命令：`run_lesson_e2_stackwindow.ps1 -LeaseOwner "lead" -LeaseCard 537 -PersonaLeg -AgentExe agent/bin/VitAgent-542.exe -RunRoot coord/runs/537-REALSTACK-1`；被测 agent = main `313f71bde` 构建（sha256 `408aa98c…`）；run 目录 `coord/runs/537-REALSTACK-1/run_20261128_210435`。
- **装置 exit 0，四条旅程 4/4 PASS**（speak_all / two_questions / clarify / control_direct）：问候门在乐局开始前生效；第一问「先自我介绍一下：我叫Vit，你也可以给我起个名字。我怎么称呼你？」；一次说齐后不再发第二问，回「妥了，小林——那咱们开始这一局。」；只说称呼后有第二问（预设）；直接开始零问题、默认画像（你 / Vit / default）；进度只启动一次（首节点进入 1 次，resume 幂等）；工程隔离（对照局不带上一局画像）；聊天轮不改写画像。
- **模型请求披露**（`model_request_persona_disclosure`）：音乐问题轮的请求携带双方称呼与人设（speak_all：小林 / 阿维 / 原话；two_questions：小林 / 像个温和的老师，说话别太）。回复可见：一次说齐局「小林，这课的“旋律线”说的就是…」；直接开始局不带名字。
- 开关：`VIT_LESSON_PERSONA_LLM` 关（clarify 旅程走说齐路径，未发第三问，如实记录）；C 层开场白关。
- 未覆盖：DOM / CDP 呈现与 console 错误（装置 deferred）；模型措辞质量（交用户）。拆栈：装置声明与 lead 复核一致。
- 观感遗留（另卡，演示前清理）：回复末尾的「本次是只读观察，未生成待执行候选，也没有修改工程」脚注；模型对学生说「讲稿里那句」（纪律段用词被照搬）；回复 4 段偏长（纪律段要求 ≤3 段）。
- **剩余**：刷新产品入口（agent + webui dist）后交用户手测三条。
