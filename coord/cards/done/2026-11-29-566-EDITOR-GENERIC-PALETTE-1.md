# 566 EDITOR-GENERIC-PALETTE-1：时值面板与网格由数据声明 + 全时值面板（草案，候用户讨论）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗（gate 后）
- 派发确认：**用户 2026-11-29 23:2x 认可原则**（「谱面编辑器其实是通用的，只是哪道题激活或不激活，我们不可能为了每道题单做编辑器」）——A（通用化）与 B（全时值面板）均可排；排期见 NEXT-SESSION-BRIEF。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P1（二分 / 全音符展前要用的部分见下）/ 561（吸附随时值）之后更顺；可与 564 / 565 并行。
- **派发确认（2026-12-02 19:5x，用户确认全面修补轮）**：A、B 两段都做；A 先行、B 续做；owner=`scoreedit553`（同线续任，一条分支按卡出提交）。
- **排期口径（lead，2026-12-02）**：Edu 1.0 包只作保底备份，不按包排期——本轮允许改课程文档哈希，不要求重出包；A 完成先合入跑门禁，B 再续。

## 现状（读码）

- **编辑器本体是通用组件**（`ScoreWorkbenchPanel`）：用于 `App.tsx`、`TutorWidgets.tsx`、`ScoreTrackWorkbench.tsx` 等多处；554 加的 `grid` 是入参，缺省十六分网格、面板 = 四分 / 附点八分 / 八分 / 十六分——非乐局场景行为未变。
- **「跟随题目」写死在两处**，都是本课专用：
  1. `lesson/steps.tsx`：`grid = step.view.kind.startsWith("practice1") ? "eighth" : "sixteenth"`——按步种名硬编码。
  2. `internal/lessonjudge`：实践一按八分网格判、实践三按十六分网格判——按步种硬编码。
- **时值集合**：`ScoreDuration = 1 | 2 | 3 | 4`（十六分 / 八分 / 附点八分 / 四分），附点开关 2↔3、4↔6；**没有二分、全音符、附点二分**。记谱规则 R1.2 在每条拍线切分、R1.5 不做整小节归并，二分会被画成两个四分延音链。
- 三十二分：模型 / 记谱 / 内核回读都建在十六分网格（`GRID_PER_BEAT = 4`）。

## 目标

### A. 通用化：约束由数据声明，编辑器只认入参

1. **乐局文档**在每个实践步声明作答约束（放在 `exercise` 块或新增 `answer` 块）：`grid`（`eighth` / `sixteenth`）、可选 `durations`（允许的时值清单；缺省 = 该网格下的全部可用时值）。引擎步配置与 `StepView` 透传（`answer_grid`、`answer_durations`，`omitempty`）。**本课 4 个 practice1 步同批写 `grid: eighth`**（否则旧文档缺省十六分会改变实践一的判分/落点行为）。
2. **`PracticeStep` 改读 `step.view.answer_grid` / `answer_durations`**，删掉按步种名的硬编码。旧文档没有这些字段 → 缺省十六分网格 + 全时值面板（编辑器的通用缺省）。
3. **编辑器入参**：`grid?`、`allowedDurations?`；缺省 = 十六分网格 + 全时值面板。非乐局场景（轨道谱面工作台、谱面卡、tutor widgets）行为不变或只多出长时值按钮。
4. **判分的网格口径**随之从步配置读（`lessonjudge` 的网格参数由调用方传入，不再按步种写死）；本课的判定结果不变（补对照测试钉住）。

### B. 全时值面板

5. 时值集合扩到：**全音符、二分、附点二分、四分、附点四分、八分、附点八分、十六分**（三十二分不在本卡）。
6. **记谱规则升级**（先改 `DERIVATION_RULES.md` 再改代码）：按拍号允许「长音不拆」的常规分组——X/4 拍号里，4/4：占第 1–2 拍、第 3–4 拍的二分音符，整小节全音符；3/4：占第 1–2 拍的二分、整小节附点二分；2/4：整小节二分。其余跨拍线的音照旧拆成延音链。休止同理（二分休止；整小节全休止已有）。
7. 落点吸附与 561 一致：二分 / 全音符只落在其常规分组的起点（4/4 的第 1、3 拍），否则落不下并提示。

## 文件域

- Go：`internal/lessondoc`、`internal/lessonrun`、`internal/lessonjudge`（网格参数化）及其测试。
- webui：`scoreworkbench/{model.ts, edit.ts, render.ts, ScoreWorkbenchPanel.tsx, DERIVATION_RULES.md}`、`lesson/{types.ts, steps.tsx}`、乐局文档 `exercise` / `answer` 块、e2e。
- 不碰内核、VexFlow 版本。

## 自动门

- 先红后绿：
  - 记谱：4/4 第 1 拍起的二分 → 一个二分音符；第 2 拍起的二分 → 两个四分延音链；整小节 → 全音符；3/4 与 2/4 各自的规则；二分休止。
  - 通用化：文档声明 `grid: eighth` → 面板只给八分网格可用时值；无声明 → 全时值面板；旧文档（无字段）可解析且行为 = 缺省。
  - 判分对照：本课 21 步的网格口径与改动前一致。
- `agent/`：`go build ./...`；`go vet` 相关包；`go test ./internal/lessondoc ./internal/lessonrun ./internal/lessonjudge ./internal/chat ./internal/lessonrender -count=1`。
- `agent/webui`：`npm run test`；`npm run build`；五条 e2e。

## 工作量与排期建议

- A（通用化）小：半天以内。B（全时值 + 记谱规则）约半天到一天，含 4/4、3/4、2/4 三种拍号的规则与测试。
- 展前最小集：本课只用到 4/4 与 2/4；三十二分与更多拍号展后。建议排在 561 / 562 / 565 之后、D6-B2 S4 之前或并行（文件域与 561 / 565 同在 `scoreworkbench`，需串行同线）。

## 停止条件

记谱分组规则在 2/4（实践三）与现有切分规则冲突且无法自洽；需要改内核；既有断言必须弱化。

## 领取

- **A 段（566-A）2026-12-02 领取**：owner=`scoreedit553`（DSH 执行子代理 / PC / 会话 scoreedit553）；分支 `pc-repair-563-566`（基线 `d882b9cc6` + 563-1 `337b6825`）；worktree `D:/Vit_DAW_wt_scoreedit`。
- B 段同线续做（A 合入后；本卡保持在 doing）。

## A 段回执（566-A，2026-12-02）

- commit：见 `git log --grep 566-EDITOR-GENERIC-PALETTE` 本条（分支 `pc-repair-563-566`；未合并 main、未 push main）。
- **越域（lead 批准）**：`agent/internal/chat/server.go` 两处文档注入（新增 `lessonDocumentAnswerBodies()` + 启动 `SetAnswerBodies`，照 556 同型）；依据=556 先例（「chat/server.go 越域已先报备」）+ lead 2026-12-02 20:1x 消息批准。同批新增 chat 包测试 `lesson_answer_wire_test.go`（文档→引擎→StepView 透传）。
- 文档：`coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml` 的 4 个 practice1 步（s13–s16）新增 `answer: { grid: eighth }`；**新 sha256=`9a255ac40313a07f3bc341625a04e023a3dd1186fa00bdce58947e7ea5c70536`**（Edu 包按 lead 口径作保底、未重出）。
- Go：lessondoc `Answer` 块解析/校验（grid 闭集、durations 符号名闭集/去重/仅实践步）与 `AnswerBodies()`；lessonrun `AnswerSpec`/`StepConfig.AnswerGrid/AnswerDurations`/`With/SetAnswerBodies`/`StepView.answer_grid,answer_durations`，`judgePractice` 网格从步配置读（`lessonjudge.ParseGrid`，空=缺省十六分、非法 fail-closed）；lessonjudge `JudgePractice1Rhythm/JudgePractice3Rhythm` 改为接收 `Grid`（删步种硬编码），本课条件 ID/白话不变。
- webui：`StepView.answer_grid/answer_durations` 类型；`PracticeStep` 删掉 `kind.startsWith("practice1")` 硬编码、改读数据；`ScoreWorkbenchPanel` 新增 `allowedDurations` 入参 + `parseAnswerDurations`/`defaultDurationChoices`（声明清单权威；缺省=网格全部可用时值）。
- e2e：mock practice 场景 s13/journey s13 声明 `answer_grid: eighth`；practice e2e 新增 O 断言（s13 时值面板=四分/八分，数据声明链路）。
- 测试钉住：lessondoc `TestRepoCourseAnswerGridPins21Steps`（本课 21 步：4 个 practice1 声明 eighth、其余无 answer；p1=eighth/p3=缺省 sixteenth 与改动前一致）；另有 lessondoc/lessonrun/lessonjudge/chat/webui 新增单测（见 RECEIPT-A）。
- 门（均 exit 0）：`go build ./...`；`go test ./internal/lessondoc ./internal/lessonrun ./internal/lessonjudge ./internal/chat ./internal/lessonrender -count=1`；`npm run test`（139 files / 1502 tests）；`npm run build`；五条乐局 e2e（conversation/practice/final/closing/journey，端口 18786–18790）。
- 证据：`coord/runs/566-EDITOR-GENERIC-PALETTE-1/RECEIPT-A.md`（门日志、五条 e2e 日志与 passed-asserts、practice 截图）。
- 端测边界：Go/单测 + mock agent + vite dev + Chromium 浏览器级 DOM 断言（五条乐局 e2e）；未起真实内核栈（A 段无新增内核面）。

## A 段验收（lead，2026-12-02）

- **A PASS**（裁定 [2026-12-02-566A-EDITOR-GENERIC-PALETTE-1-pass.md](../../rulings/2026-12-02-566A-EDITOR-GENERIC-PALETTE-1-pass.md)）。执行 commit `df43e993` → main `efba6e93b`。
- lead 独立门禁 `lead-566a-r2`：go build 0、go vet 0、5 包 go test 0、vitest 139/1502、build 0、五条 e2e 0（日志 `coord/runs/2026-11-30-gate/lead-566a-r2*.log`）。
- 首轮 `lead-566a` 的 GO_* exit 1 是 lead 传参少了 `./`（包名被当标准库路径），非代码失败，未采信。
- diff 复核：14 文件；`chat/server.go` 仅两处注入（已批准）；judge 条件 ID/白话逐字不变；`TestRepoCourseAnswerGridPins21Steps` 钉住 21 步。
- **文档 sha256 `9a255ac4…`**：真栈旧绑定会 `hash_match=false`，栈窗需重绑；Edu 包按口径未重出。
- 边界：A 的 durations 闭集接受 whole/half/dotted_half，但 A 面板只支持 1/2/3/4/6，B 补；`SetAnswerBodies` 只覆盖不清除（文档热重载留 583）。

## B 段回执（566-B，2026-12-02）

- commit：见 `git log --grep 566-EDITOR-GENERIC-PALETTE` 的 B 段提交（分支 `pc-repair-563-566`；A 段已 lead 验收 PASS 合入 main `efba6e93b`，B 提交按内容 cherry-pick）。
- 先改 `DERIVATION_RULES.md` 再改代码：新增 **R1.6 长音不拆（常规分组）**——4/4 第 1–2/3–4 拍二分、整小节全音符；3/4 第 1–2 拍二分、整小节附点二分；2/4 整小节二分；其余跨拍线音照旧切分延音链（R1.5 边界不变）；休止同规则（二分休止），整小节空仍 R2-W 全休止优先。
- 时值集合扩到 8 档（全音符/二分/附点二分/四分/附点四分/八分/附点八分/十六分；三十二分不在本卡）；`ScoreDuration`/`DURATION_LABELS`/`ANSWER_DURATION_BY_NAME` 补齐 whole/half/dotted_half（A 段闭集已接受、面板映射未接的边界由此补齐）；十六分网格缺省面板=全时值 8 档，八分网格保持 554 口径（本课 practice1 面板不变）。
- 记谱：`derive.ts` R1.6 整组 span 不切分（不产生延音链）+ R2 整组单符号表（w/h/h·）+ 休止单符号；`render.ts` 符号映射到 VexFlow；`edit.ts` 附点表补 8↔12。
- 落点吸附与 561 一致：长音只落 R1.6 常规分组起点（`durationStartAllowed`），无有效起点/落不下给白话提示（放置/休止/光标写入/拖动四处同口径）；普通时值 561 口径不变。
- 测试：先红后绿（记谱红 16 失败→绿 22 测；落点红 12 失败→绿 15 测）；新增 `derive.longDurations.test.ts`(16)、`render.longDurations.test.ts`(6)、`ScoreWorkbenchPanel.longdur.test.tsx`(15)；既有两处休止期望按 R1.6 更新（规则变化，非弱化）。
- 门（均 exit 0）：`npm run test`（142 files / 1541 tests）；`npm run build`；五条乐局 e2e（conversation/practice/final/closing/journey，端口 18786–18790）。
- 未改内核/VexFlow 版本；课程文档未再改（sha256 保持 `9a255ac40313a07f3bc341625a04e023a3dd1186fa00bdce58947e7ea5c70536`，本课无需声明 durations）。
- 证据：`coord/runs/566-EDITOR-GENERIC-PALETTE-1/RECEIPT-B.md`、`red-566b-*.log`/`green-566b-*.log`、五条 e2e 日志与 passed-asserts。
- 端测边界：长音记谱渲染=jsdom 真实 VexFlow 符号数断言；浏览器级=五条乐局 e2e 全 0（practice 的 O 断言=数据声明链路）；长音在浏览器中的可视化未单独做浏览器级旅程（需实践三十六分网格场景，非本卡门禁），真栈/浏览器长音视觉由 lead 按需复验。

## 整卡验收（lead，2026-12-02）

- **PASS（A + B）**。裁定见 [2026-12-02-566-EDITOR-GENERIC-PALETTE-1-pass.md](../../rulings/2026-12-02-566-EDITOR-GENERIC-PALETTE-1-pass.md)。
- B 合入：`d38c263f` → main `633e05aed`（cherry-pick 时卡 doing→done 冲突已按 A 验收段 + B 回执段合并）。
- lead 独立门禁 `lead-566b`（worktree `d38c263f`，`STATUS_LINES=0`）：vitest **142 files / 1541 tests** 0；build 0；五条乐局 e2e 0/0/0/0/0（日志 `coord/runs/2026-11-30-gate/lead-566b*.log`）。
- 行为：practice1 面板保持 `[4,2]`；practice3 十六分缺省变全时值 8 档（B 目标）；课程文档 sha256 保持 `9a255ac4…`；未改内核/VexFlow。
- 边界：长音真实浏览器/真栈视觉未单独做浏览器级旅程，留 lead 栈窗抽看；`SetAnswerBodies` 只覆盖不清除（文档热重载留 583）；Edu 包未重出。
- **真栈 REPAIR-STACK-1（2026-12-02）**：修补后 dev 入口 + 新文档重绑工程 s14；DOM 实读 `step=practice1_form/pitch`、`[data-score-dur]=["4","2"]`、surface=conversation——practice1 面板与 `answer.grid: eighth` 一致（`answer_grid` 数据链路由 e2e O 钉住）。**未覆盖**：practice3 十六分网格 8 档面板/长音视觉（需 s18 工程，未另起）。
