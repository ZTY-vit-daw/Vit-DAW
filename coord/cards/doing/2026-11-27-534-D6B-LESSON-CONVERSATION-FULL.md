# 534-D6B：乐局对话化 · 全步种与收口（展演面）

- 发卡：DSH 主管决策流（lead）/ 2026-11-27 晚。依据 [D6 转正裁定](../decisions/2026-11-27-d6-pre-exhibition-correction.md)。
- 派发确认：用户 2026-11-29 晚窗确认当晚开工（S1 + S2 先行）。
- 验收负责人：lead；用户真栈手测。
- 优先级 / 预估 / 依赖：P0 / 2–3 天 / 依赖 D6-A 合入、535 真栈窗口。
- 目标：把实践、成曲两版、收局也搬进同一条对话流，去掉 A 卡的 fallback 接缝，开关默认开，完成展演可用的视觉收口。

## 一、范围

1. **步种覆盖**：`practice`（三相位编辑器）、`final`（成曲两版 + 偏好）、`closing`（收局摘要/保存）在对话流内呈现；`opening`/`knowledge` 沿用 D6-A。
2. **接缝消除**：删除 `lesson-conv--fallback` 分支与提示；任何已发生的步都在对话面内呈现，旧 `LessonPanel` 不再挂载（保留代码与测试一个版本周期，便于回滚）。
3. **默认开**：产品入口默认走对话面；保留 kill switch（`localStorage["vit.lessonSurface"]="panel"`）与 `data-lesson-surface` 属性，回滚不重建。
4. **视觉 token 收口**：颜色/字阶/间距/圆角/暗色适配先定 token 再改组件；不改 `data-lesson-*` 锚点语义。
5. **真栈证据**：VitShell 入口走完整节课（开场→知识点→实践→成曲→收局），CDP 截图 + 关键 DOM 断言；与 535 共用栈窗口，串行。

## 二、文件域

- `agent/webui/src/lesson/conversation/**`（主战场）。
- `agent/webui/src/lesson/{steps,questions,review,lesson.css}`：允许为对话面加 variant/样式，默认分支逐字不变。
- `agent/webui/src/project/ProjectSurface.tsx`：仅挂载与开关。
- `agent/webui/e2e/lesson-conversation.e2e.mjs` + mock 场景：扩到 21 步。
- 越域（Go/引擎/判分）先停卡上报，不在本卡修。

## 三、验收

1. `npm run test` / `npm run build` / `node e2e/lesson-journey.e2e.mjs` / `node e2e/lesson-conversation.e2e.mjs` 全 exit 0；既有断言不弱化。
2. 对话面 21 步旅程 e2e：每个节点只出现一次；题目/反馈/实践/成曲卡按事件时间入流；回看只读；重载无重复。
3. 实践编辑器在流内可用（改音符→试听→提交→回执反馈），不丢焦点、不因轮询重挂。
   - 用户 2026-11-28 更正：11-27 手测**没有测过五线谱编辑**（只测了试听、文字输入、选项选择）。本条以「当前 main 的基线手测」（535 释放栈后做）为对照；实施前锚点见 [538 D6B-PRECON-1](../doing/2026-11-28-538-D6B-PRECON-1.md)。
4. 真栈：VitShell → 新建/加载乐局 → 完整节课 → 收局保存；截图 8 张以上；console.error=0；退出码 0。
5. 视觉：与 D6 定稿样稿一致；无布局溢出（1440×900 与 1280×800 两档）。

## 四、停止条件

- 需要改引擎/判分语义，或新增持久化字段；
- 真栈窗口与 535 冲突（同栈唯一 owner，排队）；
- 视觉 token 改动导致既有截图证据大面积失效且无法在半天内收敛。

## 领取与裁定（2026-11-29 晚窗，lead 代登记）

- owner=`legamepersona537`（537 产线续任；新会话以同产线名新建；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_d6b2`（新起）；分支 `pc-534-d6b-full`；基线 main `a27b5454e`（领取时工作树干净）。
- **本次只领 S1 + S2**（[538 分片序](../../runs/538-D6B-PRECON-1/REPORT.md) Q7：S0 已随 537 合入；S6 → S3 → S4 → S5 按回执顺序续派，同一 owner）。**零栈**：无启栈权（今晚真栈 = 用户基线手测 + 550）。
  - S1 成曲两版入流：`final_versions` 在对话流内原生呈现（brief / versions 相位、生成、偏好、试听、失败披露；status 拉取锚 `currentStepID + phase`，不随轮询重拉）。
  - S2 收局入流：`closing` 在对话流内原生呈现（命名、保存、摘要、已存徽标；completed 后停轮询）。
- **用户裁定（2026-11-29 晚窗，「也可以」）**——538 候裁三项：
  1. 收局回看摘要源：重载后回看收局步，用既有 E12 `/agent/lesson/summary` 取摘要，不留白。
  2. listen_only（板块四赏析）：同知识点进消息流，不带测验按钮；在 S4 去接缝时落地。
  3. `scoreworkbench.css` 不纳入本轮视觉收口。
  4. E4 提交语义（客户端未写入内核的改动是否提示）仍待基线手测证据（用户当晚手测）。
- 本片文件域（越域停卡上报）：
  - 主战场 `agent/webui/src/lesson/conversation/**`（含 `conversation.css`）。
  - `agent/webui/src/lesson/review.tsx`：仅复用 SummaryTable；`agent/webui/src/lesson/steps.tsx`：仅复用 FinalStep / MaterialAudition——两处默认分支逐字不变，需要时加 variant。
  - `agent/webui/e2e/lesson-conversation*.e2e.mjs`（新增成曲 / 收局旅程）与 `agent/webui/e2e/lessonMockScript.mjs`（新增场景）。
  - 不碰：Go / 引擎 / 判分；`project/ProjectSurface.tsx`（S3）；`LessonPanel` 与 `lesson.css` 的默认分支。
- 本片自动门（`agent/webui` 下，全 exit 0）：`npm run test`；`npm run build`；`E2E_MOCK_PORT=18781 node e2e/lesson-conversation.e2e.mjs`；`E2E_MOCK_PORT=18782 node e2e/lesson-conversation-practice.e2e.mjs`；新增两条旅程 e2e。e2e 只用 18780–18799 段端口，**不得用 7878 / 7879 / 7880 / 8787 / 5555 / 5556 / 9333**（真栈口，今晚用户手测占用）。
- 回执：S1、S2 各一个 commit（消息带卡 ID），只 add 源码、测试与小的文本证据；截图、日志、node_modules、dist 不进索引；不合 main、不 push。

## 基线手测经过（2026-11-29 晚窗）

- **首次打开被打断（18:29–18:31）**：包内工程 `LESSON-EDIT-BASELINE-1` 有 `session.json`、无 `binding.json`——装置零 LLM 腿用内核命令建工程、从不绑定（开 [552](../todo/2026-11-29-552-LESSON-DEVICE-BIND-1.md)）；面板判「这不是乐局工程」。用户改用工程内「加载乐局文档」→ 触发宿主打开链与旧启动页，内核 `open_project(…yaml)` 失败（开 [551](../done/2026-11-29-551-LESSON-LOAD-ENTRY-PURPOSE-1.md)，当晚零栈腿 PASS 合入 `6ffe44e35`，真栈复验留产品入口刷新窗）。两处都是 lead 备包与 D1 漏改，不是 D6 改动引入。
- **lead 18:36 手工补绑定**：按 `lessondoc.SaveBinding` 同格式写 `binding.json`（lesson_id `unit2`、document_id `music-creation-unit2`、sha256 `f6f169ef…`）；核对文档哈希一致；进度未受两次启动影响（13/21 步完成，当前 `s13_form_free_curve` brief）。用户重新手测，结果待回填。
- 栈：18:33 核对进程零、六端口全零（用户已关）；快照 `coord/runs/HANDTEST-20261129/`，手测结束后还原 recents 与 Workspace。
- **基线结论（用户 18:41 截图 + lead 读码，19:0x）**：编辑器能打开，但空片段上这一步做不完——
  1. **谱面只画一小节（真缺陷）**：渲染的小节数按已有音符推导（`scoreworkbench/derive.ts:95-109`），空片段恒为一小节；`render.ts:308` 自己登记为「已知边界：clip 尾部未渲染区不可点击，候后续卡扩到 clipLengthBeats」，一直未做。题目要两小节八拍，第二小节不可见不可点。
  2. **落点按十六分吸附**（`render.ts` `snapToGrid` = 最近 16 分；谱面不画拍线）：点在 0.25 / 0.75 拍处落的音从半格起、跨拍线，记谱层按规则拆成「附点八分连十六分」等写法，用户看到「选四分却是附点」；这些音提交后被判不在八分网格。
  3. 休止符是推导层给空时间的填充显示（非对象，放音即替换），空小节画成四个四分休止而非全休止。
  4. 工具栏「休止」模式实为橡皮；无铅笔 / 橡皮图标，无多选 / 全选 / 框选。
  5. 用户指出**实践步没有题目**：学生只看到标题、通用说明与硬条件，不知道要在谱上写出什么（教学内容设计问题，非操作说明）。
- **处置**：用户要求先对编辑器做规范化的交互定义、讨论清楚再动手——**未发任何编辑器修补卡**。调研卡在跑（`coord/runs/SCORE-EDITOR-UX-RESEARCH-1/`：主流记谱工具与练习类工具的输入模型、网格、删除 / 休止、选择、谱面长度、题面构成）。用户方向：答题面是固定长度的谱（本课每步两小节 / 实践三八小节）；将来另设学生自续写、自收尾的开放谱模式；橡皮用图标并与真正的休止输入分开。
- 手测收尾（19:02）：进程零、六端口全零；recents 与 Workspace 两 XML 还原到手测前快照，三文件哈希一致。

## S1 + S2 回执与验收（2026-11-29 晚窗）

- 执行回执（legamepersona537）：S1 `07e461fdc`、S2 `e9730e792`（`ed8cede2d` 仅 PROGRESS 终态）。源码 5 文件：`conversation/LessonConversation.tsx`（+283）、新 `conversation/ConversationStepCards.tsx`、新 `LessonConversationFinalClosing.test.tsx`（14 测）、`conversation.css`、`steps.tsx`（FinalStep / ClosingStep 加 `variant="conversation"`，默认面板分支渲染零变化）；e2e：新 `lesson-conversation-final.e2e.mjs`、`lesson-conversation-closing.e2e.mjs`，`lessonMockScript.mjs` 新增场景、`mockAgentServer.mjs`；先红后绿三份日志。新增锚点：`data-lesson-conv-step`、`-step-id`、`-readonly`、`-summary-missing`、`-close-error`。
- 执行侧门禁（全 0）：vitest 111 文件 / 1282 测；build；e2e 18781–18784 四条。执行侧自报：过程中两次误删 mock 片段，当场恢复；close 失败改步卡域驻留披露（共享 error 槽会被 3s 内的成功轮询清掉）。
- **验收（lead）：零栈腿 PASS，合入 main `08d4a6849`。** 主管复跑（分支 `ed8cede2d`）：vitest 1282、build、四条 e2e 全 0（`coord/runs/2026-11-29-gate/d6b2_s1s2_gate.log`）。抽审：`steps.tsx` 只加 variant 且默认分支不变；status 拉取锚 `${stepID}:versions`、completed 停轮询、回看摘要取 `/agent/lesson/summary` 且取不到如实披露，均与裁定一致。两条新 e2e 各记 1 条 console.error，是浏览器对故意制造的 500（生成失败 / close 失败负例）的自动记录，非应用异常。
- **未做**：真栈证据（VitShell 入口走完整节课的 CDP 截图与 console=0）留产品入口刷新后的栈窗；`listen_only` 留 S4。
- **分片顺序调整**：S6（编辑器在流内验证）排在编辑器修复之后；S3（默认开 + kill switch）先行。

## S3 回执与验收（2026-11-29 晚窗）

- 执行回执（legamepersona537）：先 `git merge --ff-only main`（快进到 `36d2448e0`）；commit `47674ec86`。源码：`project/ProjectSurface.tsx`（gate bound 分支缺省对话面 + `div.lesson-surface-host[data-lesson-surface]` 包装层，`display:contents`）、`conversation/LessonConversation.tsx`（仅 `lessonSurfaceMode`：显式 `panel` 为 kill switch，URL > localStorage > 缺省 conversation，读失败回落缺省）、`conversation.css`；测试 `ProjectSurface.lessonGate.test.tsx`、`LessonConversation.test.tsx`；`e2e/lesson-journey.e2e.mjs` 两处 goto 钉 `?lessonSurface=panel`。
- 执行侧门禁：vitest 111 文件 / 1285 测、build、conversation e2e ×4、`run-all` 8/8 全 0；红日志 6 项失败 → 绿。
- 不稳定登记（AGENTS §11）：`lesson-journey` 18785 首跑败于「章节 3 快照列表」；失败前断言序列与 551 基线逐行一致；探针证伪包装层导致回归；定性 = step 导航后 +18ms 对 header toggle 的 force-click 竞态。隔离复跑 0，run-all 内复证 0，原始失败输出存档（`coord/runs/534-D6B-S3/gate-s3-e2e-18785.log`）。再次出现则开 journey 点击时机加固卡。
- **验收（lead）：零栈腿 PASS，合入 main `1f2bc5baa`。** 主管复跑 vitest 1285 与 build 全 0；抽审选面函数与 gate 包装层与卡面一致。e2e 以执行侧两轮为证，主管的 e2e 复跑并入下一手测里程碑前的 main 全门禁（多个 worktree 并行跑 e2e 会抢同一个开发服务器端口，不在并行期复跑）。
- **未做**：真栈证据（缺省对话面在 VitShell 入口的呈现）留产品入口刷新窗。分片现状：S1 / S2 / S3 已合入；S6 排在编辑器修复（553–555）之后；S4、S5 未动。

## 编辑器修复链与手测里程碑（2026-11-29 21:4x）

- 用户 19:2x 接受调研结论与 12 条交互规则后，编辑器线连做五片并全部合入：553 答题区画全 `0e27c9157`、554 落点与光标输入 `b173617bc`、555 工具与提交即写入 `27a58c937`、557 本地音符编号冲突 `88e10655e`、558 编辑器出现时滚入视野 `085854201`；题面 556 合入 `9c61487c8`。首任执行者在 554 中途因免费车道额度用尽中断（环境中断），换付费 Flash 续做。
- **真栈 DOM 核对三轮**（lead，产品入口 + 真实内核 / agent，手测包副本，`coord/runs/HANDTEST-20261129/`）：第一轮 12 过 / 4 败——抓到既有缺陷 557（连落的音同号，橡皮点一个删一片）；第二轮把编辑器滚入视野后 17 过——抓到 558（编辑器出现时被底部输入框遮挡）；第三轮从说明相位走完整条、探针不滚动，**18 过 / 0 败 / 0 跳过**，console 0 错误。
- 对 S6 的影响：S6 的 e2e 部分（编辑器旅程种入片段、落音、可见性断言）已随 553–558 落地；仍未做：焦点稳定性探针（跨轮询 tick 的 activeElement 断言）与 VitShell 入口的 CDP 截图存档。S4、S5 未动。
- **手测里程碑已交用户**：包 A（实践一）、包 B（成曲 versions 相位）与清单 `D:\Vit_DAW_handtest\USER-HANDTEST-20261129.md`。
- **用户手测回执（21:4x，包 A）**：流程正确——开始作答、新建片段、两小节写满八分、节奏提交通过并进入音高相位（用户先以为「还在实践一」是异常，随后确认是原题四道子题的流程）；**唯一问题：同拍相邻八分音符不画符杆与符杠**（开 [559](../done/2026-11-29-559-SCORE-BEAM-STEM-1.md)，既有缺陷）；用户称没有其它问题。主管的核对脚本原先没有符杆断言，已补（S9c）。
- **用户手测第二轮（21:58–22:1x，包 A 第二道子题）**：打开第二道看到上一题的音符、改了也过不了。主管经 agent 只读接口读现场确认（答题一轨只有第一题的片段、s14 提交数 0）→ 既有缺陷（编辑器取首个片段、新建缺省落在第 0 拍、`StepView` 不带判定窗口），开 [560](../done/2026-11-29-560-PRACTICE-WINDOW-CLIP-1.md)（Go + webui）。合入 `8a2a44273` 后 lead 在真栈上把第二道子题整道做完（新建第 8–16 拍 → 节奏通过 → 音高通过）。
- **今晚编辑器线合计**：553 / 554 / 555 / 557 / 558 / 559 / 560 七卡合入；遗留小项（另卡）：占位文案在轨上有别题片段时不准确；`go vet ./internal/harness` 的既有平台失败（`shm_windows.go`）。

## S4 拆分与 S4a 领取（2026-11-30 晚窗，lead）

- 用户 11-30 18:1x 确认今晚并行 D6-B2 S4 与 565 勘察。派发前核对文件域发现：实践步在对话面就是以 `fallback` 相位渲染，`e2e/lesson-conversation-practice.e2e.mjs`（199–203 行一带）断言该相位；编辑器线 561 / 565 / 564 都往同一文件加断言。S4 原样并行会撞文件，拆两半：
  - **S4a（今晚并行）**：listen_only 在对话面原生呈现（用户 11-29 裁定：同知识点进消息流，不带测验按钮）。不拆 fallback 分支，不改锚点名，不碰实践 e2e。
  - **S4b（编辑器线让出实践 e2e 之后）**：fallback 相位退场、`lesson-conv--fallback` 与 phase 值收口、实践 e2e 断言更新、LessonPanel 不再被 gate / 会话面挂载（代码与测试保留一个版本周期）。
- S4a 领取：owner=`legamepersona537`（同 S1–S3 线；新会话以同产线名新建，付费 flash-worker——免费车道本会话不可用）。worktree `D:/Vit_DAW_wt_d6b2`；分支 `pc-534-d6b-full`，已快进到 main `8478d51d5`（领取前 `git diff --stat` 为空）。零栈；e2e 只用 18786–18790。
- S4a 文件域：`agent/webui/src/lesson/conversation/{LessonConversation.tsx, ConversationStepCards.tsx, conversation.css}`、`LessonConversation.test.tsx`、`e2e/lesson-conversation.e2e.mjs`。不碰：`e2e/lesson-conversation-practice.e2e.mjs`、`lesson/steps.tsx`、`scoreworkbench/**`、`project/ProjectSurface.tsx`、mock 脚本（mock roster 已有 `s12_listen`）。
- S4a 自动门：先红后绿留日志；`npm run test`；`npm run build`；五条乐局 e2e（18786–18790，实践 e2e 只作回归）。

## S4a 回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537）：commit `4efc19d65`；源码 `conversation/LessonConversation.tsx`（+41 / −13）与 `LessonConversation.test.tsx`（+176）。原生步种闭集加 `listen_only`；当前赏析步给「继续」钮 `data-lesson-conv-continue-listen`（走既有 E7）；回看经 review 回执重建；fallback 分支、锚点名、phase 取值未动。先红后绿（4 红 → 28 / 28）。执行侧门禁 vitest 1362 测、build、五条 e2e 全 0。
- **验收（lead）：零栈腿 PASS，合入 main `b25e89a53`**（[裁定](../../rulings/2026-11-30-534-D6B-S4a-pass.md)）；主管复跑全 0（`coord/runs/2026-11-30-gate/s4a.log`）。
- **未做**：e2e 未覆盖赏析步（会话面 mock 走不到 s12_listen）→ **S4a-补 在飞**（授权改 `lessonMockScript.mjs` / `mockAgentServer.mjs` 加最小场景并补断言；顺带修 `conversation/timeline.ts` `nodeLabel` 对非 knowledge 节点的「开场：」前缀）。真栈呈现留产品入口刷新窗。

## S4a-补 回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537）：commit `e56fa6889`。`lessonMockScript.mjs` 的 reset 加可选参数 `chapter="listen"`（缺省场景的 roster / 事件 / 回执不变，`mockAgentServer.mjs` 零改动）；`lesson-conversation.e2e.mjs` 补赏析段断言（讲稿在场、无测验入口、有「继续」、非 fallback 相位、推进），既有断言一条未改；`timeline.ts` 加 `KIND_LABEL_PREFIX`（开场 / 赏析 / 实践 / 成曲 / 收局，未知步种回落「开场」）与 2 条单测。先红后绿。
- **验收（lead）：PASS，合入 main `447cfb6e3`**；主管复跑全 0（`coord/runs/2026-11-30-gate/s4a-b.log`）。
- S4a 的未做项就此收口；真栈呈现仍留产品入口刷新窗。

## S5-lite 领取（2026-11-30 晚窗，lead）

- 原 S5「视觉 token 收口」瘦身：本轮只做**两档宽度（1440×900、1280×800）的溢出探测与截图存证**（卡面验收 §三.5），发现溢出只用 CSS 修；token 重构展后再排。
- owner=`legamepersona537`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_d6b2`；分支 `pc-534-d6b-full`（快进到 main `447cfb6e3`）。零栈；e2e 只用 18786–18790。
- 文件域：新建 `e2e/lesson-conversation-layout.e2e.mjs`；`conversation.css`、`lesson.css`（仅对话面分支）。不碰 mock 脚本、`.tsx`、既有 e2e、实践 e2e、scoreworkbench、Go。

## S5-lite 回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537）：commit `6aece282a`，只新增 `e2e/lesson-conversation-layout.e2e.mjs`（410 行），CSS 零改动。七个关键状态（开场、讲稿、出题、实践含编辑器、成曲、收局、赏析）× 两档视口（1440×900、1280×800）：无横向溢出、锚点在内容区内、实践步编辑器与提交钮在输入框上方；46 断言 / 轮，两轮 exit 0。截图 14 张 / 轮，在 worktree 工件目录，不进索引。
- **验收（lead）：PASS，合入 main `a816f5a62`**。主管复跑标准门禁全 0（`coord/runs/2026-11-30-gate/s5lite.log`），亲跑 layout e2e exit 0（`s5lite.layout-e2e.log`），抽看 practice@1280×800 与 listen@1440×900 截图。
- 卡面验收 §三.5「无布局溢出（两档）」的零栈证据就此补上。「与 D6 定稿样稿一致」与真栈两档宽度证据留产品入口刷新窗；token 重构展后再排。
- 分片现状：S1 / S2 / S3 / S4a / S5-lite 已合入；**S4b 展后**；S6 余项（焦点稳定性探针 + VitShell 入口 CDP 截图存档）已拆出 [595](../todo/2026-12-02-595-D6B-S6-FOCUS-1.md)（2026-12-02 全面修补轮），本卡不再占 S6。

## 真栈证据（2026-11-30 晚窗，lead 亲跑；产品入口 main `a6d30bc67`；工件 `coord/runs/HANDTEST-20261130/`）

- **S3 对话面缺省开**：三次打开工程（包 L、包 B 副本、包 A 副本）`data-lesson-surface` 均为 `conversation`。
- **S4a 赏析步（回看路径）**：包 L = 装置跑完整节课的工程副本。`[data-lesson-conv-node='s12_listen']` 恰 1 个、kind `listen_only`、讲稿正文 113 字（来自真实乐局文档）、无题目、无「继续」；圆点 56 个的前缀分布：开场 1、知识点 1–11 各 1、赏析 1、实践 6、成曲 1、收局 1。console 0 错误（`listen-check.log`）。**未做**：赏析步作为「当前步」、点「继续」推进——装置停点只覆盖实践步，出不了停在赏析步的包；留展前整节课真栈走查。
- **S1 成曲两版 + S2 收局**：包 B 副本，8 条全过——成曲卡在流内（versions 相位）、两版试听就绪、记偏好后收局入流且成曲卡转只读、命名 → 保存并结课 → 已存徽标 + 摘要表 18 行 + 完成行、刷新后回看收局卡与摘要表仍在。console 0 错误（`final-closing-check.log`，截图 `final-closing/`）。
- **观感登记（候用户）**：重新进入工程时对话流不自动滚到当前步（打开停在成曲相位的工程，看到的是顶部的历史，要自己往下滚才见成曲卡）；实践步圆点只有「实践」二字、没有题目（其它步种有标题）。两处都留给 S6 或 S4b，由用户决定展前是否处理。
- 卡面验收 §三.4「VitShell 入口走完整节课，截图 8 张以上」仍未做：装置驱动的整节课 + CDP 截图存档排在展前（12/2 全量手测之前）。
- **571 / 572 合入 `dbf91a480`**（用户手测回执第 7 点）：重进工程滚到当前步；圆点摘要卡节选化。两卡的真栈呈现留下一栈窗。**S4b 用户裁定展后**（`decisions/2026-11-30-handtest-feedback-evening.md` §6）——本卡展前按「S1–S3、S4a、S5-lite、571、572 + 真栈证据 + S6」收口。
