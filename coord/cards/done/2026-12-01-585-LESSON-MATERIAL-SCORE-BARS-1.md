# 585 LESSON-MATERIAL-SCORE-BARS-1：讲稿谱例 0 基小节窗被 material_score 拒绝

- 发卡：lead（ZCode/DSH 决策会话）/ 2026-12-01 晚窗。来源：用户 12-01 第四轮全量手测第 1、5、6 条。
- 验收负责人：lead；用户复测。
- 优先级：P0（讲稿谱例三处以上不可用；不阻断推进，但教学内容缺失）。

## 现象（产品入口 main `198ee9e91`，用户现场）

- 《东方之珠》步：`谱面读数失败（如实披露，不静默）：material_score requires ref and 1<=first_bar<=last_bar (got ref="pitch-large-leap" bars=[0,4])`
- 《早晨的问候》：同型，`ref="contour-smooth" bars=[0,4]`
- 《海港之夜》：同型，`ref="contour-wave" bars=[0,4]`

## 根因（lead 读码）

- 课程文档/题库的小节窗是 **0 基闭区间**：`lesson-document.v0.yaml:126,295,319` 等写 `bars: [0, 4]`（= 弱起小节 0 + 第 1–4 小节）；`lessonbank` 的读数条目 `ReadingEntry.Bars[].Index` 也是 0 基（`agent/internal/lessonbank/readings.go:131,433-465`，`SegmentWindow` 直接按 0 基索引取窗），`bank.yaml`/`annex` 同约定。
- 而 `/agent/lesson/material_score` 的入口守卫是 1 基假设：`agent/internal/lessonrun/material.go:63` `if ref == "" || firstBar < 1 || lastBar < firstBar { ... }`（520 落地时写入，此后未改）。0 基窗 `[0,4]` 一律 400。
- 前端把文档 `bars[0]` 原样传入：`agent/webui/src/lesson/questions.tsx`（`lessonMaterialScore(identity, material.ref, material.bars[0], material.bars[1])` → `agent/webui/src/lesson/lessonApi.ts:186-192` `first_bar/last_bar`）。所以是「文档 0 基 × 接口 1 基」不一致，不是数据缺。

## 目标

1. `MaterialScore` 接受 0 基闭区间：合法条件改为 `ref != "" && firstBar >= 0 && lastBar >= firstBar`；错误文案同步（保留诊断信息）。
2. 行为不变：`corpusMaterialNotes` 仍把 firstBar/lastBar 原样交给 `ReadingEntry.SegmentNotes`（0 基）；回执 `Bars` 回声不变。
3. 补测试：`(0,4)` 返回音符且 `Bars==[0,4]`；`(-1,4)` 非法；`(4,0)` 非法；既有 `(1,4)`、`(2,3)` 用例保持通过。
4. 不扩大范围：**不改**课程文档、题库、前端显示文案（「第 0–4 小节」的 0 基显示另开卡，归 563 同族）。

## 文件域

`agent/internal/lessonrun/material.go`、`agent/internal/lessonrun/material_test.go`；若其他包断言了旧错误文案，只做文案同步。

## 自动门

- 先红后绿，留日志：`coord/runs/585-LESSON-MATERIAL-SCORE-BARS-1/`。
- `cd agent && go build ./...`；`go vet -unsafeptr=false ./internal/lessonrun ./internal/chat`；`go test ./internal/lessonrun ./internal/chat ./internal/lessonbank -count=1` 全 exit 0。
- 语料真数据补证：用 `agent/internal/lessonbank/testdata/unit2-core-materials.readings.yaml`（若含 pitch-large-leap / contour-smooth / contour-wave）断言 `(0,4)` 非空；不含则用 fixture 说明。

## 领取

- owner=`lessonmatfix`（DSH 子代理，Go 线）。worktree `D:/Vit_DAW_wt_matfix`，分支 `pc-585-material-bars`，基线 main `6cb62690a`。零栈。

## 回执（2026-12-01 19:34，执行侧自验）

- commit `4b4d4bddb`（worktree `D:/Vit_DAW_wt_matfix`；分支 `pc-585-material-bars`；基线 `6cb62690a`；未 reset/clean/rebase/amend）。2 文件 +109/−2：`material.go` +5/−2（守卫 `firstBar < 1` → `< 0`，文案同步 `0<=first_bar<=last_bar`，其余不动）、`material_test.go` +104。
- 根因核对与卡面一致：唯一 Go 调用方 `agent/internal/chat/server.go:1422-1428` 原样透传 query；前端 `questions.tsx:100` 原样传文档 0 基 `bars`；全仓无 1 基调用方、无旧文案断言。
- 自动门：`go build ./...` 0；`go vet -unsafeptr=false ./internal/lessonrun ./internal/chat` 0；`go test ./internal/lessonrun ./internal/chat ./internal/lessonbank -count=1` 0（3 包 ok，77 / 1774 / 19 个测试函数）。真数据断言（门 3 内）：pitch-large-leap `(0,4)` → notes=24、`Bars==[0,4]`、`window_start_beats=-0.5`（弱起窗）。先红后绿。
- **门点偏差（lead 裁定：接受）**：卡面点名的 `agent/internal/lessonbank/testdata/unit2-core-materials.readings.yaml` 实为 505 v2 补充卷，不含三个 ref，且其 bar index 全从 1 起；改用生产缺省主读数卷 `coord/runs/LESSON-READINGS-1/readings.yaml` 完成同一断言。根因与目标不变。

## 验收（lead，2026-12-01 19:4x）**PASS**

- diff 复核：只放宽 0 基守卫 + 文案 + 测试，`corpusMaterialNotes` 原样传参、回执回声与拍号表未动；未改课程文档/前端显示。
- lead 复跑（`D:/Vit_DAW_wt_matfix/agent`）：`go build ./...` exit 0；`go test ./internal/lessonrun -count=1` exit 0（1.651s）。
- 合入：`35c2afb92`（merge commit）。
- **真栈待验**：讲稿三处谱例的实际回读（API + 页面）并入今晚 586 的同一轮真栈核对。
- 未做（另卡）：前端「第 0–4 小节」0 基显示（归 563 同族），未在本次改。

