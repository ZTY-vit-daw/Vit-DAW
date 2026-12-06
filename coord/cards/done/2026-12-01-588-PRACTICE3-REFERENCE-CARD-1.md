# 588 PRACTICE3-REFERENCE-CARD-1：实践三把《三十里铺》参照节奏给到答题轨

- 发卡：lead / 2026-12-01 夜窗。来源：用户第四轮手测续报第 2 条（「实践3，没有谱例试听」）。
- 验收负责人：lead；用户复测。
- 优先级：P0（实践三是整节课最后一题，答题轨空着、参照不可见；阻断）。
- 约束：**不改课程文档**（改会变哈希、丢用户进度）；只做产品侧 additive，复用 586 的机制。

## 现象与根因（lead 已查证）

- 题面写「答题轨上已放好《三十里铺》前两句的参照节奏：先照这个节奏写满八小节，再给每个音写音高」（`lesson-document.v0.yaml` s18 `exercise.task`）。
- 实际：s18 的 teach `score: null / audition: []`；产品也没有「参照节奏预置」（`lessonpreset/preset.go:28-31` 明写未并入）；答题轨为空、学生看不到参照。参照只在 seed manifest（`sanshilipu-first-two-phrases-rhythm`，22 音、2/4、第 1–8 小节 = 拍 `[0,16)`）。
- 仓内**没有**该参照的渲染 wav（`assets/wav/material-wav-manifest.json` 无 sanhilipu 条目），所以本轮做不出真实试听——不要放假按钮。

## 目标（复用 586 机制）

1. **引擎**：`referenceViewOf` 从「仅 practice2」扩展到 `practice3_reference`：practice3 步视图下发 `reference_key` + `reference_notes`（来源 = seed manifest `sanshilipu-first-two-phrases-rhythm`，22 音，`start_beats/duration_beats` 按拍、`pitch` 用 **60**）。
   - 说明：种子里的音高是 GM37（纯节奏占位，画在谱表外）；本卡在**呈现/写入**时统一用 60（C4）作「同音占位」，并在卡片文案写清「先把节奏写满，再拖音高」。判分（s18）不看音高（`lessonjudge.go:150-202`：总拍 16 + 起点十六分网格），所以不影响通过。
   - practice2 行为不变；其余步两键仍不出现。
2. **webui**：实践三步显示「参照节奏（八小节，22 个音，2/4）」卡（可复用/改造 `lesson/PrototypeCard.tsx`），列出每音的拍位与时值；按钮「把参照节奏放进答题轨」——空轨时 `insert_midi_clip` + `insertNotes`（同 586 的 `createAgentScoreBridge.insertNotes`，回读核对）；已有内容不覆盖、给提示。
3. **试听**：明确不做假入口；卡片上如实显示「试听未就绪（缺少渲染件）」，或在没有音频时不出试听按钮。真实试听另卡（需渲染 wav）。
4. 5. 不改课程文档、不改判分、不改内核；practice2 既有行为与 586 测试保持通过。

## 文件域

- Go：`agent/internal/lessonrun/engine.go`（`referenceViewOf` 的 kind 判定）+ 测试。
- webui：`agent/webui/src/lesson/{PrototypeCard.tsx,steps.tsx,types.ts,lesson.css}` + 测试。
- 不碰 `scoreworkbench/**`（587 在改）、课程文档、Go 判定。

## 自动门

- 先红后绿，日志 `coord/runs/588-PRACTICE3-REFERENCE-CARD-1/`。
- Go：`cd agent && go build ./...`；`go vet -unsafeptr=false ./internal/lessonrun ./internal/chat`；`go test ./internal/lessonrun ./internal/chat -count=1`。
- webui：`npm run test`；`npm run build`；五条乐局 e2e（`E2E_MOCK_PORT` 18781–18785）。
- 新增测试至少：practice3 视图带 22 个参照音（起拍/时值）、pitch 全部 60、practice2 仍 7 音且行为不变、空轨一键放入后 22 音、已有内容不覆盖。

## 领取

- owner=`p3ref`（DSH 子代理）。worktree `D:/Vit_DAW_wt_p3ref`，分支 `pc-588-p3-reference`，基线 main `5236180cb`。零栈。

## 验收（lead，2026-12-01 21:2x）**PASS**

- 零栈门禁 lead 复跑：vitest **137 files / 1484 tests**、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/588-lead.*`）。
- 真栈（装置 `-StopAfter s18_reference` 出的实践三包 + leadcheck）：参照卡「参照节奏（八小节，22 个音，2/4）」在场；22 音全 60（C4 占位）、起拍与种子逐音一致（0,0.5,1.5,2,2.5,3.5,4,4.75,5,5.5,6,8,8.5,9.5,10,10.5,11.5,12,12.75,13,13.5,14）；**真试听 state=playing**（内核 `play_material`）；「放进答题轨」后编辑器 22 音（同音占位）。
- 合入 `7ab689170`。未做：放入流程未进 e2e（单测覆盖）；真栈首轮我的探针有一次「未清空即点放入」的脚本错误，已排除（首轮已证 count=22）。
