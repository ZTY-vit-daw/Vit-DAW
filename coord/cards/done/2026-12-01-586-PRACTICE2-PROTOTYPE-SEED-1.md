# 586 PRACTICE2-PROTOTYPE-SEED-1：实践二把原型给到学生（显示 + 一键放入答题轨）

- 发卡：lead（DSH 决策会话）/ 2026-12-01 晚窗。来源：用户第四轮全量手测第 8 条（原话：「你肯定不可能给我一个空轨道让我重新写啊」「我怎么知道原谱的音」）。
- 验收负责人：lead；用户复测（今晚全量手测继续）。
- 优先级：P0（阻断整节课推进）。
- 约束：**不改课程文档（`lesson-document.v0.yaml`）**——改文档会变哈希、需重出包、丢用户当前进度；本卡只做产品侧 additive。

## 现象与根因（lead 已查证）

- 实践二（`s17_technique`，kind `practice2_technique`）：题目让学生"选一段旋律作原型，再选一种手法，写出发展后的版本"，判分按 **教材原型 7 音**（`1 3 2 5｜3 6 5 -`，4/4）比对（`agent/internal/lessonjudge/technique.go:26-58`，子序列 + 添音）。
- 但 UI 只给空答题轨：s17 的 teach 块 `score: null / audition: []`（`lesson-document.v0.yaml` s17）；原型音符只在 seed manifest（`assets/seed-midi-manifest.json` 的 `exercise2-prototype`，`src/course.go:185` `ReferenceKey`）里，前端拿不到、学生看不见。
- 手法列表含第 4 项「节奏放大并改变节拍」——按 11-23 裁定 P3 前不启用（`technique.go:13-17`，判定返回 gated），在 UI 里是灰色死选项。

## 目标（今晚最小可完成集）

1. **引擎 additive 暴露原型**：`practice2_technique` 步的视图载荷增加只读字段（建议 `reference_key` + `reference_notes`，每音 `start_beats/duration_beats/pitch`，来源 = seed manifest `exercise2-prototype`；不新增内核命令、不改判分）。`practice3_reference` 行为不变（若同型字段顺带暴露，须保持既有字段不变）。
2. **webui 显示原型**：实践二步显示「原型（两小节，7 个音）」卡片（音符/谱面任一种，能与答题轨对照即可），并提示判分口径：原型的音高按顺序都要保留。
3. **一键放入答题轨**：卡片提供「把原型放进答题轨」——
   - 无片段时：新建答题片段（复用既有 `新建片段` 路径）→ 把 7 个音写入（复用既有 `createAgentScoreBridge` / `apply_note_patch`，`time_unit:"beats"`，`operations[].insert_note`）；
   - 已有片段时不覆盖，改为提示「答题轨里已有内容，未改动」；
   - 写入后编辑器显示这 7 个音（与判分同一份音符）。
4. **手法只显示前三种**：加花 / 改变节奏 / 旋律移位并作节奏变化；第 4 项不再渲染成可选（判分与文档不动）。
5. 不改课程文档、不改判分、不改内核。

## 文件域

- Go：`agent/internal/lessonrun/`（步视图 additive；不碰 `material.go`——585 正在改它）。
- webui：`agent/webui/src/lesson/{types.ts,steps.tsx,steps.*.test.tsx}` + 必要的 `lesson/` 组件与样式。
- 不碰 `scoreworkbench/render.ts`、不碰 Go 判定码、不碰 `lesson-document.v0.yaml`。

## 自动门

- 先红后绿，日志 `coord/runs/586-PRACTICE2-PROTOTYPE-SEED-1/`。
- Go：`cd agent && go build ./...`；`go vet -unsafeptr=false ./internal/lessonrun ./internal/chat`；`go test ./internal/lessonrun ./internal/chat -count=1`。
- webui：`npm run test`；`npm run build`；五条乐局 e2e（18781–18785，`E2E_MOCK_PORT` 显式给）。
- 新增测试至少覆盖：practice2 视图带 7 个原型音（起拍/时值/音高）、practice3 不受影响、「放入原型」在空轨 → 7 音、已有内容 → 不改动、手法只渲染 3 项。
- 零栈：不起真栈。

## 领取

- owner=`p2seed`（DSH 子代理）。worktree `D:/Vit_DAW_wt_p2seed`，分支 `pc-586-p2-prototype`，基线 main `6cb62690a`。

## 回执（2026-12-01 19:55，执行侧自验）

- commit `3f6ebc69e`（分支 `pc-586-p2-prototype`，基线 `6cb62690a`）。8 文件 +852/−12：`lessonrun/engine.go`（`StepView` additive `reference_key`/`reference_notes`，仅 practice2；practice3 两键不出现、既有字段不变）、`practice2_reference_test.go`、`lesson/{PrototypeCard.tsx, steps.tsx, types.ts, lesson.css, steps.prototype.test.tsx}`、`scoreworkbench/kernel.ts`（`createAgentScoreBridge` 新增 optional `insertNotes`：`apply_midi_note_patch`、`time_unit:"beats"`、`operations[].insert_note`；既有接口零改动）。
- 自动门全 0：`go build` / `go vet` / `go test ./internal/lessonrun ./internal/chat`；`npm run test`（136 文件 / 1478 测）、`npm run build`、五条 e2e 18781–18785。
- 原型音与种子逐音一致：起拍 0–6、时值 1,1,1,1,1,1,2、音高 60,64,62,67,64,69,67。
- 一键放入：空轨 `insert_midi_clip`（0/8 拍）→ `insert_note`×7 → 回读验证 → 编辑器 7 音；已有片段零写入 + 提示；手法只渲染 3 项。

## 验收（lead，2026-12-01 20:0x）**PASS**

- diff 复核：引擎 additive 只对 `practice2_technique` 生效（`referenceViewOf` 显式判 kind，practice3 两键缺席）；`insertNotes` 写后**回读逐音比对**，不一致即失败不面显；既有 `ScoreKernelBridge` 接口未破坏。
- **真栈**（产品入口 = main `5ab383a83`，agent sha256 `1E710743C506` 19:59；被测 = 用户当前手测工程 `music-creation-unit2_13.vit` 的整目录副本）：`proto-586-check.cjs` **6 过 / 0 败**——实践二步 `phase=technique`、原型卡「原型（两小节，7 个音）」、7 音与种子逐音一致、手法 3 项（无 `augment_meter`）、「放进答题轨」在空轨写入 7 音（60/64/62/67/64/69/67，tick 0/4/8/12/16/20/24+8）、再点不覆盖（7→7）、console 0 错误。
- **未做（如实登记）**：practice2 放入流程未纳入 e2e 场景（单测覆盖）；第 4 手法仍按 P3 未实现（只是不再渲染成可选）；课程文档未改（哈希不变，用户进度保留）。
- 合入：`5ab383a83`（merge commit）；产品入口已刷新。

