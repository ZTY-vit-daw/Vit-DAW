# 592 LESSON-AUDITION-BARS-1：听辨题试听按题面小节区间播放（不再整条 4 小节）

- 发卡：lead / 2026-12-01 夜窗。来源：591 设计一致性审计 P0-1（题面与谱例按小节，产品试听传整条 wav）。
- 验收负责人：lead（真栈听核/区间核对）；用户复测。
- 优先级：P0（s4–s7 节奏听辨题的题干/谱例与听到的音频不一致，学生听不准）。

## 现象与根因（591 审计）

- 题面：「甲 = 均分节奏例第 3 小节，乙 = 前长后短节奏例第 3 小节」（`lessonbank/bank.yaml:133-137` 等，bars [3,3]）；谱例窗口正确（按 bars 渲染）。
- 试听：`webui/src/lesson/questions.tsx:27-37` 的 `MaterialAuditionButton` 只传 `title/audio_file_path/materialID`，不传小节区间；`MaterialAudition` 组件**已支持** `startSeconds/durationSeconds`（`:93-105`）但调用方不传；载荷只有 `ref/bars/audio_file_path`（`lessonbank/payload.go:111-118`）。内核 `audition.play_material` 支持 `start_seconds/duration_seconds`（510）。
- 结论：音频窗口没有从「小节」换算到「秒」并下发。

## 目标

1. **引擎侧换算（权威）**：讲稿/题目载荷的材料项新增 `start_seconds` / `duration_seconds`（omitempty）：由材料读数（拍号 + 速度）把该材料条目的 `bars [first,last]` 换算成窗口 `[startBeat, endBeat)` → 秒；`audio_file_path` 仍按既有映射。
   - 换算口径：`seconds = beats * 60 / bpm`；bpm 取读数/目录登记的 demo_bpm；小节起点按读数 `SegmentWindow`（与 material_score 同源，0 基闭区间语义）。
   - 无 bpm 或无发度量 → 两字段缺席（fail-honest，前端回退整条播放）。
2. **前端**：`MaterialAuditionButton` 把 `startSeconds/durationSeconds` 传给 `MaterialAudition`（组件已支持）；缺席时保持现值（整条）。
3. **测试**：载荷带正确区间（以 s4 甲 = rhythm-even bars[3,3]、4/4、80bpm 为例，断言 start/duration 与手算一致）；无 bpm 时缺席；既有载荷字段不弱化。
4. 不改课程文档、不改内核、不改题库 bars。

## 文件域

`agent/internal/lessonbank/**`（payload 扩展 + 换算）、`agent/internal/lessonrun/**`（如需透传）、`agent/internal/chat/**`（载荷出口）、`agent/webui/src/lesson/{questions.tsx,types.ts,*.test.tsx}`、必要时 `audioPlayer/MaterialAudition*` 测试。不碰 `scoreworkbench/**`。

## 自动门

- 先红后绿，日志 `coord/runs/592-LESSON-AUDITION-BARS-1/`。
- Go：`cd agent && go build ./...`；`go vet -unsafeptr=false ./internal/lessonbank ./internal/lessonrun ./internal/chat`；`go test ./internal/lessonbank ./internal/lessonrun ./internal/chat -count=1`。
- webui：`npm run test`（注意本机 vitest worker RPC 偶发超时：如 exit 1 但全测 PASS，用 `VITEST_MAX_FORKS=4` 复跑并留对照）；`npm run build`；五条 e2e（`E2E_MOCK_PORT` 18781–18785）。
- 真栈由 lead：核对 s4 甲/乙 两题的 `play_material` 请求参数（start/duration）与听感。

## 领取

- owner=`audbars`（DSH 子代理）。worktree `D:/Vit_DAW_wt_audbars`，分支 `pc-592-audition-bars`，基线 main `f51d12f4c`。零栈。

## 验收（lead，2026-12-01 21:2x）**PASS**

- 零栈门禁 lead 复跑：vitest **138 files / 1490 tests**、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/592-lead.*`）。
- 载荷新增 `start_seconds/duration_seconds`（指针+omitempty，0 秒起点不吞）：由读数小节窗 `SegmentWindow`（与 material_score 同源）× 课例目录 `demo_tempo_bpm`（含 v1→v2 链）换算；无 bpm/无拍窗/弱起负起点→缺席并回退整条（fail-honest）。
- s4 甲实测：`rhythm-even` bars[3,3]、4/4、80bpm → **start 6.0s / duration 3.0s**（乙同值）。
- 合入 `f27913d8c`。真栈听核留 12/2 全量（s4 需从头走）；讲稿前端卡（steps.tsx 直连 MaterialAudition）未接线（引擎载荷已带字段）。
