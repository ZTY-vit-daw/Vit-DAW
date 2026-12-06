# 593 PRACTICE3-LISTEN-RHYTHM-USE-1：实践三「先听原旋律、再用参照节奏」

- 发卡：lead / 2026-12-01 夜窗。来源：用户第四轮手测现场反馈——「第一个试听应该是《三十里铺》这个片段的试听，然后才是这个节奏片段；这个节奏片段很好，可以直接拿来放在答题卡上用，但是它不是用来试听的，它是用来用的」。
- 验收负责人：lead；用户复测。
- 优先级：P0（实践三是最后一题，试听顺序与语义错了）。
- 约束：不改课程文档（哈希不变）。

## 现状与问题

- 588 给实践三做了「参照节奏卡」（22 音、C4 占位）+ 一个试听按钮（播的是**参照节奏** wav）+「放进答题轨」。
- 用户判定：**试听应该是《三十里铺》原旋律片段**（听原曲），**参照节奏不是用来听的、是用来放进答题轨写的**。
- 原旋律材料已存在并已渲染：`reference-sanshilipu-melody-v2`（22 音、2/4、80bpm、NON-SILENT，wav 在 `assets/wav/reference-sanshilipu-melody-v2.wav`，manifest 已有条目，sha256 `b27c63a6…`）。

## 目标

1. **引擎**：practice3 步视图新增 `reference_melody_audio_path`（omitempty）——按材料音频映射解析固定 ref `reference-sanshilipu-melody-v2`（常量写在引擎，不动课程文档）；无映射则缺席（fail-honest）。
2. **webui（实践三参照区）**：
   - **先**渲染「试听：《三十里铺》前两句（原旋律）」——`MaterialAudition`，路径 = `reference_melody_audio_path`；缺席时显示「试听未就绪（缺少渲染件）」而不是假按钮。
   - **后**渲染参照节奏卡（22 音 / 2/4 / 每音拍位与时值）——**去掉它的试听按钮**，只保留「放进答题轨」与判分口径说明。
   - practice2 原型卡行为不变（它的试听是另一回事；若 practice2 也用同一组件，用 variant 区分）。
3. 测试：practice3 载荷带 melody 路径；节奏卡不再渲染试听按钮；放进答题轨仍 22 音；practice2 回归不变。

## 文件域

`agent/internal/lessonrun/engine.go` + 测试；`agent/webui/src/lesson/{steps.tsx,PrototypeCard.tsx,types.ts,lesson.css}` + 测试。不碰 `scoreworkbench/**`、课程文档、判分、内核。

## 自动门

- 先红后绿，日志 `coord/runs/593-PRACTICE3-LISTEN-RHYTHM-USE-1/`。
- Go：`go build ./...`；`go vet -unsafeptr=false ./internal/lessonrun ./internal/chat`；`go test ./internal/lessonrun ./internal/chat -count=1`。
- webui：`npm run test`（vitest worker 偶发 RPC 超时：exit 1 但全测 PASS 时用 `VITEST_MAX_FORKS=4` 复跑并留对照）；`npm run build`；五条 e2e（`E2E_MOCK_PORT` 18791–18795）。

## 领取

- owner=`p3ref`（同线续任，原 588 子代理）。worktree `D:/Vit_DAW_wt_p3ref`，分支 `pc-588-p3-reference`（先 ff 到最新 main）。零栈。

## 验收（lead，2026-12-01 22:0x）**PASS**

- 零栈门禁 lead 复跑：vitest **138 files / 1490 tests**、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/593-lead.*`）。
- 真栈（实践三包新副本 + leadcheck，`HANDTEST-20261201/lead-593`）：参照区**先**「试听：《三十里铺》前两句（原旋律）」且 `state=playing`（内核 `play_material`）；参照节奏卡**无试听按钮**（卡内 `[data-material-audition]`=0）、22 音与「放进答题轨」仍在。
- 引擎：`reference_melody_audio_path` 由固定 ref 经材料音频映射解析（无映射缺席）；课程文档未动。
- 合入 `7b18e2bcb`；产品入口刷新（agent sha256 `24284661F2AD` 22:02）。
- 未做：melody 试听的整段区间（原旋律 8 小节整条播，题面未要求按小节）。
