# 618 UNIT2-DESIGN-V3-RESYNC-1：unit2 设计源转写 v3 词汇（kind / form / click / auditions / figures）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候 617 合入后派**（用户 2026-12-04 已同意方案 A）。本卡是 609-C 的续卡（纯搬移，不改教学文案/题目/素材）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 中 / **依赖 617**（v3 词汇解析与校验落地）。
- 目标：把 `coord/lesson-designs/music-creation-unit2/design.v2.yaml` 的 21 个节点重写成 v3 词汇——逐节点 `kind`、`click_enabled`、`auditions[]`（带 `listen_for`）、`figures[]`（带 caption）、实践一节点 `answer.form`——使 609-D 的桥能以设计源为唯一事实源对齐旧路径。

## 权威来源（逐字段，不得凭记忆）

| v3 字段 | 权威来源 |
|---|---|
| `kind` | 课程文档 `course.steps[].kind`（21 步，8 值闭集；与 `lessonrun/types.go` 常量一致） |
| `click_enabled` | `agent/internal/lessonrun/course.go` `DefaultCourse()` 的 `StepConfig.ClickEnabled`（运行时真值：**s2–s11、s13–s18 = true；s0/s1/s12/s19/s20 = false**；逐节点抄，不用 kind 推） |
| `answer.form` | `DefaultCourse()` 的 `StepConfig.Form`（s13 free_curve / s14 flat_line / s15 gentle_motion / s16 undulating） |
| `auditions[]` | 课程文档 `course.steps[].teach.audition[]` 逐条（`source_kind` / `material` / `bars` / `listen_for`），按声明序；bars 换算沿用 609-C 覆盖说明（`[0,n]` → `[1,n]` + 材料 `pickup_beats`；`[a,b] a≥1` 原样）。**例外（lead 2026-12-04 裁定）**：`s18_reference` 保留 609-C 登记的引擎写死试听 `reference-sanshilipu-melody-v2`（593「先听原旋律」显式化，锚点 `lessonrun/engine.go:454`），故 auditions 总数 = 课程文档 19 + 1 = **20**；`V3-RESYNC.md` 单列 +1 来源与依据 |
| `figures[]` | 课程文档 `course.steps[].teach.images[]` 逐条（`file` → materials 里同 `file` 的 id；`caption` 原文），按声明序 |
| `show[]` | 保持 609-C 现状（= `teach.score` 的单条映射） |

- **删除单数 `audition`**：v3 教学局统一写 `auditions[]`（含单条也写列表）；`audition` 保留给旧文档兼容。
- **materials 段不动**（purpose 原文保留；逐节点文案以 `figures[].caption` / `auditions[].listen_for` 为准，渲染不读材料 purpose）。**不改**任何教学文案、题目、素材文件、题库、读数卷。
- 计数自检（写入回执）：21 个 kind、21 个 click_enabled、4 个 form、`auditions[]` 总条数（应 = 课程文档 `teach.audition` 条目总数）、`figures[]` 总条数（应 = `teach.images` 条目总数）。

## 文件域

- 改：`coord/lesson-designs/music-creation-unit2/design.v2.yaml`。
- 改/增：`agent/internal/legamedesign/design_v2_unit2_test.go`（只许**加**断言：21 节点五类字段齐全、闭集、s12 两条 auditions、逐节点 figures 计数；**不得删弱**既有断言）。
- 增：`coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/V3-RESYNC.md`（五族逐行对照 + 计数 + 与课程文档的 spot-check 记录）。
- 仅填两节：本卡「领取」「回执」。
- **不改**：`lesson-document.v0.yaml`、`lessonrun`、`lessonjudge`、`chat`、`legamedesign` 其他文件、题源、素材。越域 = 停下上报。

## 验收

- `go test ./internal/legamedesign -count=1` 全绿（含 `compile-zero-errors` 守护与 unit2 测试；新增断言不得 skip）。
- `go build ./...` + 全量 `go test ./...` 0 fail。
- 抽查（lead）：随机 3 个节点，把 `kind/click_enabled/form/auditions/figures` 与 `DefaultCourse()`、课程文档逐项对拍一致；s12 两条试听与 `listen_for` 逐字一致；弱起三材料（s3/s10/s11）bars = `[1,4]`。
- 13 份旧设计文档诊断不变；`design.v2.yaml` 的 `schema_version` 仍为 `vit.legame_design.v0`（v3 是加法词汇，不升版本）。

## 停止条件

- 课程文档与 `DefaultCourse()` 对同一节点给出矛盾值（kind/click/form 不一致）→ 停，列冲突交 lead。
- 某步的 `teach.images` caption 在 material purpose 里找不到对应 id（映射歧义）→ 停，带锚点。
- 需要改 `lesson-document.v0.yaml` 才能转写 → 停（本卡必须纯搬移）。

## 执行侧做法

1. 基线 = main 含 617 与 614（614 的 s12 文案必须在基线里；若不在，先停并报告）。
2. 逐节点改写；先改一个知识步 + 一个实践步跑通解析，再全量。
3. 门禁日志落 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/`。
4. 一个提交（消息含 `618` 与卡 id；不 push）；回执 ≤15 行。

## 领取

- 执行：`legamefmt609b`（DSH 执行子代理，同产线续用 worktree）/ 2026-12-04 晚窗。
- worktree `D:/Vit_DAW_wt_legamefmt609b`；分支 **`pc-618-unit2-design-v3`**（自 main `27463284d` 新开，含 617 与 614）。
- 领取基线：HEAD `27463284d1899ed9405514c9fc836d99d4342ed1`（= main）；`git status --short` 空；`git diff --stat` 空（干净）。
- 基线快照（`coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/v3-resync/baseline/`）：design.v2.yaml sha256 `37b6b1d8…`、lesson-document.v0.yaml sha256 `6e7c5a17…`（= 614 合入态，s12 赏析文案在场）、guard test 改前副本。
- 勘察探针（临时、已删）：`lessonrun/zz_618_probe_test.go` 从课程文档 + `DefaultCourse()` 派生 `v3-resync/baseline/v3-target.json`；kind/click/form **0 冲突**、22 张 teaches.images **0 映射歧义**、auditions 文档 19 条。
- 口径修订（lead 2026-12-04 裁定 b）：s18 保留 609-C 对 593 引擎写死 ref 的显式登记 → auditions 总数 **20 = 文档 19 + 登记 1**；V3-RESYNC 单列 +1 来源。

## 回执

（执行侧自验完成；五族逐行对照/计数/spot-check 见 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/V3-RESYNC.md`，完整证据见同目录 `v3-resync/`：before 快照、目标 JSON、核验脚本、13 份旧文档对拍、gates 日志）

- commit：实现提交 `2d9ed7f8e`（消息含 `618` 与卡 id）+ 追加 `fix(618)` 提交（**工件归位**：首提交误放 `coord/runs/618-UNIT2-DESIGN-V3-RESYNC-1/`，按卡面归位到 `coord/runs/609-C-UNIT2-DESIGN-SOURCE-1/V3-RESYNC.md` + `v3-resync/`；代码与 design.v2.yaml 字节零变化）；两提交均未 push，`git show --stat --oneline HEAD` 由执行侧回报。
- **五类计数**：`kind` **21/21**；`click_enabled` **21/21**；`answer.form` **4**（s13 free_curve / s14 flat_line / s15 gentle_motion / s16 undulating）；`auditions[]` **20 = 课程文档 19 + s18 引擎写死 ref 登记 1**（lead 2026-12-04 裁定 b）；`figures[]` **22**（= 课程文档 `teach.images` 总条数）。单数 `audition` 已全部删除。
- 转写来源：kind/click/form 逐节点对拍课程文档 + `DefaultCourse()`（**0 冲突**；click 逐节点抄真值 s2–s11、s13–s18=true，不用 kind 推）；auditions 逐条含 bars（弱起 s3/s10/s11/s15/s16 `[0,4]→[1,4]`）与 listen_for 原文按声明序；figures 逐条 `file`→image material id + caption 原文（**0 映射歧义/缺失**）。
- 教学文案零改动亲证：去掉 v3 新增/搬移行后，改前/改后设计源**逐行相同（674 行）**（`v3-resync/baseline/integrity-check.log`）；materials/show/guidance/bank/instruments 原样；614 的 s12 赏析文案在（lesson-document 本卡未改，sha256 仍 `6e7c5a17…`）。
- 设计源 sha256：改前 `37b6b1d8…` → 改后 `435255ae…`；`schema_version` 仍 `vit.legame_design.v0`（v3 是加法词汇，不升版本）。
- 守护测试：`design_v2_unit2_test.go` **只加** `TestUnit2DesignV3Resync`（21 节点逐项动态对拍 + 闭集 + s12 两条 listen_for 逐字 + figures 逐节点计数/非空 + click 真值），既有断言零删弱；`compile-zero-errors` 守护绿、无 skip。
- 13 份旧设计文档诊断：实现后与 617 合入基线**逐行一致（153 行）**。
- 门禁（`cd agent`，日志 `v3-resync/gates/`）：`go build ./...`=**0**；`go vet ./internal/legamedesign/...`=**0**；`go test ./internal/legamedesign -count=1`=**0**；全量 `go test ./... -count=1`=**0**（116 ok / 0 FAIL）。
- 未改：`lesson-document.v0.yaml` / `lessonrun` / `lessonjudge` / `chat` / webui / legamedesign 其他文件 / 题源 / 素材。
- 停止条件核对：kind/click/form 三源 0 冲突；22 张 `teach.images` 全部可映射；纯搬移无需改 lesson-document → 三条均未触发。

## 验收（lead，2026-12-04 19:0x）

- **diff 亲审**：只改 `design.v2.yaml` 的节点段（kind/click_enabled/auditions[]/figures[]/answer.form；单数 audition 全删）与 `design_v2_unit2_test.go`（只加 `TestUnit2DesignV3Resync`）；materials/show/guidance/bank/instruments 未动，614 的 s12 文案在；s18 保留引擎写死试听（裁定 b）。两个提交：实现 `2d9ed7f8e` + 工件归位 `dab3ed478`（后者只动 coord 工件；`git diff 2d9ed7f8e..dab3ed478 -- agent coord/lesson-designs` 为空）。
- **lead 复跑**：`go build ./...` 0；`go test ./internal/legamedesign -count=1` 0；全量 `go test ./... -count=1` **0 FAIL**（lead 亲跑）。
- **合入**：merge main `a05b2bff4`。
- **下一步**：609-D 桥重启（新分支 `pc-609d-bridge-v3`；旧分支含 308MB blob 不复用；黄金基线在 618 后重采）。
