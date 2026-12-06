# FIX-SCORE-GRID-DONGFANG-1：s3《东方之珠》谱面 grid_misaligned（v1 材料含三连音）

- 发卡：lead（DSH 决策会话）/ 2026-12-05 凌晨 gate 后
- 优先级：**P1**（s3 谱面不可用；不挡实践一）
- 来源：用户手测 2026-12-05 01:39；gate 报告 §3
- 验收负责人：lead

## 现象

s3 谱面报错：`score model error [grid_misaligned]: note m5 start=4 length=0.3333333333333333 not on 16th grid (multiples of 0.25)`。

## 现状锚点

- 前端：`agent/webui/src/lesson/midiScore.ts`（`grid_misaligned` fail-closed；不取整）。
- s3 谱例：设计源 `flow.nodes[s3].show[0].material = pitch-large-leap`（v1 历史件）；试听用 `pitch-large-leap-v2`（488 重制）。
- 课程文档 legacy `s3 teach.score.ref = pitch-large-leap`（同一 v1）。
- 静态判定：v1 MIDI 的 m5 音符长度 1/3 拍（三连音），记谱模型只接受十六分网格 → 抛错。属材料数据/引用缺陷，不是 S5/S6 引入。

## 修复口径

1. 先验证 `pitch-large-leap-v2` 是否 16 分网格干净（解析 MIDI 逐音：start/dur 均为 0.25 倍数）。
   - 干净 → s3 谱例改用 **v2**（与试听同源）：`design.v2.yaml` s3 `show[0]` 与 `lesson-document.v0.yaml` s3 `score.ref` **同一提交**改（双源同步，609-D 等价门依赖）。
   - 不干净 → 先修 v2 或另选材料，停上报。
2. 校验 v1 是否还有其它页面引用（若有，逐条评估）；不删 v1 历史件。
3. 加守卫：所有 `show[0]` / `teach.score` 材料必须过 score model（Go 侧可用 lessonbank MIDI 解析做 16 分网格断言，或 webui 测试对 fixture 解析）；新增守卫不得依赖易变轨道名。
4. 不改判分/题面/音高内容。

## 文件域

- 改：`coord/lesson-designs/music-creation-unit2/design.v2.yaml`（s3 show）、`lesson-document.v0.yaml`（s3 score）、`coord/lesson-designs/music-creation-unit2/assets/catalog.yaml`（若需 provenance 注记）、对应守卫测试。
- 新增：`coord/runs/FIX-SCORE-GRID-DONGFANG-1/`。
- 不改：v1 MIDI 详情（除非裁定修 v1）、题源、judge、webui 解析器（除非守卫测试需要）。

## 验收

- s3 谱面在浏览器 e2e/手测中正常渲染《东方之珠》，无 `grid_misaligned`。
- 守卫测试：所有 show/score 材料过网格检查（含 v1 反例说明）；全量 Go + webui 测试 0。
- 设计源与课程文档同提交、逐字对应（609-D 黄金门复跑绿）。

## 停止条件

- v2 也含三连音 → 停，列证据；需要重制材料 → 另开内容卡。
- 改 s3 谱例会影响已绑定工程/题库三验 → 停，先评估。

## 领取 / 回执

- 领取：2026-12-05 12:2x（lead 代登记；用户 12:07 确认「A. 三线全做」）
- owner：`fixmaterial`（线 B）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixmaterial` / 分支 `pc-fix-material`
- 同 worktree 顺序：FIX-TEACH-IMAGE-DESIGN-1 → 本卡
- 基线：`3d03e075d`（main 领取前 HEAD）；领取提交 = 本轮簿记提交
- 状态：**blocked（取证停手，已由新卡承接）**

## 裁定（2026-12-05 12:4x）

- 执行侧取证（`2ebaedbe2` / [REPORT](../runs/FIX-SCORE-GRID-DONGFANG-1/REPORT.md)）：v1 **与** v2 均为 24 音、各 12 音 1/3 拍（off-grid 起点 4.0/4.333/4.667…），「v2 干净 → 换 v2」前提不成立；未改任何 YAML。
- 用户 2026-12-05 12:47 在 s3 修法三选一中选 **B：今天加一条线做三连音支持**。
- 本卡停止于取证，不再执行；修法由 [SCORE-TUPLET-1](2026-12-05-SCORE-TUPLET-1.md) 承接（**不改 YAML**；v1/v2、题库、试听保持现状）。
- 新卡验收后本卡转 archive。
