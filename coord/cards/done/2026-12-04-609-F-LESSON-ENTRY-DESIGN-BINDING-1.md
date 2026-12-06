# 609-F LESSON-ENTRY-DESIGN-BINDING-1：入口/绑定切到设计源（S5 收口；legacy 文档降为旧格式）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候执行**（用户已同意方案 A；609-D v3 已验收）。这是 S5 的最后一块，S6（`DefaultCourse` 退场）的前置。
- 验收负责人：lead（零栈 + 真栈 609-A 装置 + 用户手测）。
- 优先级 / 预估 / 依赖：P0 / 中–大 / 依赖 609-D 已合入（`a82cd675b`+`3318ae1c6`）与 618 设计源（`a05b2bff4`）。
- 目标：让**设计源 `design.v2.yaml` 成为课程入口与绑定的主产物**——新建/加载乐局默认认设计源，`binding.json` 记设计源哈希；旧 `lesson-document.v0.yaml` 保留为**旧格式读取/转译**路径（Edu 1.0 包等旧工件），不再作为主编辑面。装配来源默认切到 design（由 609-D 的开关承载），design 缺失/损坏 → 显式 `course_unavailable`（609-D 已实现），**不回落 DefaultCourse/旧文档**。

## 现状锚点

- 入口/绑定：`agent/internal/lessondoc/{service,document,binding}.go`（`Create/Open` 读课程文档；`binding.json` 记 `document_sha256`，gate 依据 hash match）；webui 启动台/乐局面板（新建/加载文档入口）。
- 装配来源开关（609-D）：`chat/server.go` `VIT_LESSON_ASSEMBLY_SOURCE` 缺省 `document`、`VIT_LESSON_DESIGN_PATH` 缺省 unit2 设计源；design 失败 → 503 `course_unavailable`（已验收）。
- 设计源（618）：`coord/lesson-designs/music-creation-unit2/design.v2.yaml`，v3 词汇，21 节点；sha `435255ae…`。
- 旧文档：`lesson-document.v0.yaml`（sha `6e7c5a17…`），614 后的 s12 文案；Edu 1.0 旧包仍带它。

## 口径（lead 定）

1. **入口识别**：按 YAML `schema_version` + `flow.nodes` 判「设计源」；`vit.lesson_document.v0` 判「旧文档」。新建乐局默认列表给设计源；旧文档入口保留但标「旧格式（legacy）」。
2. **绑定升级**：`binding.json` 增 `source_kind`（`design|document`）与 `design_sha256`（design 时必填）；新绑定一律绑设计源字节 sha。旧绑定（只有 `document_sha256`）→ **gate 关闭并给显式原因 `legacy_binding_needs_rebind`**（UI 给「重绑到设计源」动作）；不得静默重绑、不得假装绑定。
3. **装配默认**：`VIT_LESSON_ASSEMBLY_SOURCE` 缺省从 `document` 改为 `design`；`document` 仍可显式开启（旧包/回退诊断用），行为不变。design 缺失/解析失败/桥失败 = `/agent/lesson/start` 503 `course_unavailable`（609-D 已实现，不得改回 200）。
4. **旧文档读取**：`lesson-document.v0.yaml` 仍可加载（旧格式），但**不再作为新绑定主产物**；若旧文档与设计源同时在场，默认用设计源（显式来源可覆盖）。
5. **不改**：`lessonrun` machine/judge、`legamedesign`/`compile*.go`、`design.v2.yaml`、`lesson-document.v0.yaml`、课例内容、题源素材；`DefaultCourse` 本卡不动（S6 退场）。
6. **多课例边界**：当前产品只有 unit2 一课；本卡不引入多课例路由（`VIT_LESSON_DESIGN_PATH` 单文件）。多课例是后续卡，不在本卡假装支持。

## 文件域

- 改：`agent/internal/lessondoc/{binding.go,service.go,document.go}`（来源识别/绑定字段/旧绑定识别）；`agent/internal/chat/server.go`（缺省来源改 design；旧包显式 document 路径不变）；`agent/webui/src/` 启动台/乐局面板（接受设计源、旧格式标记、重绑提示）；对应单测/e2e。
- 新增：`coord/runs/609-F-LESSON-ENTRY-DESIGN-BINDING-1/`。
- 仅填两节：本卡「领取」「回执」。越域 = 停下上报。

## 测试

- Go：`go test ./internal/lessondoc ./internal/chat ./internal/legameassembly -count=1`；全量 0 fail。
- 绑定：新绑定 design → `binding.json` 有 `source_kind=design`+`design_sha256` 且 gate 开；改设计源字节 → gate 关；旧 `document_sha256` 绑定 → `legacy_binding_needs_rebind`（不自动重绑）；重绑动作后 gate 开。
- 入口：新建乐局选设计源 → 21 步课程可 start；选旧文档 → 旧格式加载路径可用（显式标记）；两者同时在场默认设计源。
- webui：启动台/重绑提示的浏览器级 e2e（真实 Chromium + mock）；既有 e2e 五条不回归。
- 真栈（lead）：609-A 装置**不设** `VIT_LESSON_ASSEMBLY_SOURCE`（用新默认 design）→ 21 步 ALL GREEN；旧文档工程 → 显式 rebind 提示；负对照：设计源缺失 → start 503 `course_unavailable`。
- 用户手测：新建乐局默认看到设计源；旧工程进面板提示重绑。

## 停止条件

- 绑定字段升级需要改变旧 `binding.json` 语义且无法兼容读 → 停，回 lead 定迁移方案。
- 默认来源切 design 后，旧文档工程无法通过显式路径恢复 → 停（旧包兼容是硬要求）。
- 需要改 lessonrun/judge 或设计源格式 → 停。

## 领取 / 回执

### 领取

- 执行：`legamefmt609b`（DSH 执行子代理，同产线续用 worktree）/ 2026-12-04 晚窗。
- worktree `D:/Vit_DAW_wt_legamefmt609b`；分支 **`pc-609f-entry-design-binding`**（自 main `27454d277`，含 609-D 修复 `3318ae1c6`）。
- 领取基线：HEAD `27454d2777d60ff4ca13a52c586522c4b2634b55`（= main）；`git status --short` 空；`git diff --stat` 空（干净）。
- 卡首见于 main `27454d277`（领取前 worktree 无此文件，已请 lead 补交）；lead 2026-12-04 补充口径（binding schema / 启动台验收）已并入实现。
- run 目录：`coord/runs/609-F-LESSON-ENTRY-DESIGN-BINDING-1/`（REPORT.md + gates + e2e-artifacts）。

### 回执

- commit：两逻辑提交——① Go 面（lessondoc 入口识别/binding design|document 升级/装配缺省切 design）② webui 面（启动台默认设计源/legacy 重绑提示/浏览器级 e2e）+ run 证据 + 本回执；消息含 `609-F` 与卡 id；均未 push（hash 见执行侧最终回报）。
- **绑定**：新绑定 `source_kind=design` + `design_sha256`（64 位小写 hex，绑设计源字节）；改设计源字节 → gate 关 `design_hash_mismatch`；**旧 `binding.json`（缺 source_kind）兼容读**；旧绑定/显式 document 绑定 → gate 关 + `legacy_binding_needs_rebind` + UI「重新绑定到设计源…」；**不自动重绑**（未点击前 load 端点零调用）；显式重绑回执披露写前旧值（`rebound_from_legacy`/previous_*），旧文件不被静默改写；旧文档仍可加载并标 `legacy`（不假装设计源）。
- **装配默认**：`VIT_LESSON_ASSEMBLY_SOURCE` 缺省 `document`→**`design`**；`document` 显式开启行为不变（chat 全量 0 fail）；design 失败仍 `/agent/lesson/start` 503 `course_unavailable`（609-D 语义未改）。
- **计数**：lessondoc 新增 6 用例（识别/design gate/legacy 重绑与旧 JSON 兼容/绑定校验/create design）；chat 新增 2 端点用例（design 入口 gate、legacy 重绑）；webui 单测新增 5（gate legacy 3 + 启动台 2），144 文件 / **1575** 用例全过；浏览器 e2e 新增 1 条（A/B 双旅程，真实 Chromium+mock，逐条 PASS）。
- **门禁退出码**：`go build ./...`=0；`go vet ./internal/lessondoc/... ./internal/chat/...`=0；`go test ./internal/lessondoc ./internal/chat ./internal/legameassembly -count=1`=0；全量 `go test ./... -count=1`=0（117 ok / 0 FAIL）；`npm run test`（`npx vitest run --silent`）=0 / `npm run build`=0；乐局 e2e 五条=0；新 e2e=0。
- **未改**：lessonrun machine/judge、`legamedesign`/`compile*.go`、`design.v2.yaml`、`lesson-document.v0.yaml`、课例内容、题源素材、`DefaultCourse`；多课例路由未引入（单文件路径，卡面边界）。
- 说明：webui 单测用 `--silent` 隔离复跑（jsdom canvas stderr 风暴→vitest worker RPC 超时为 609-D 已登记工具链环境问题，本卡 webui 改动非原因；静默下 21.8s 全过）。

### 兼容口径修订（task-13，2026-12-04 晚；lead 实证后）

- 触发：① 609-A 装置 A0b（`scripts/lesson_e2_stackwindow.py:11-16`）要求 document load 后
  `bound=true`+`hash_match=true`——原「source_kind!=design 一律关 gate」使真栈必红；② Edu 1.0 旧包无
  `design.v2.yaml`，旧工程无文件可重绑 → 违反卡面停止条件「旧包兼容是硬要求」。
- 修订（已落地）：document/旧绑定（缺 source_kind）`document_sha256` 匹配 → **gate 开**
  （bound+hash_match）；`legacy_binding_needs_rebind=true` 降为 **advisory**（新字段
  `legacy_binding_advisory` 文案，`problem` 为空、不挡面板），UI 显示「旧格式，建议重绑设计源」条；
  hash mismatch/来源不可读仍关 gate（problem 原样）；design 绑定按 `design_sha256`（实现保留）；
  重绑仍只由显式动作触发、不静默改写、回执披露写前旧值。
- e2e B 改为「旧格式绑定 → 面板开 + advisory + 显式重绑 → advisory 清空、source=design」；
  A0b（document load → bound/hash_match=true）兼容成立。
- 单测调整：旧绑定 gate 开 + advisory true + problem 空；hash 不匹配 gate 关；design 绑定 gate 开；
  重绑后 advisory=false 且 source_kind=design；webui 面板 advisory 条 + 显式重绑动作用例。
- 门禁（修订后重跑，日志 run 目录 `gates/rev-*`）：`go build ./...`=0；`go vet ./internal/lessondoc/... ./internal/chat/...`=0；`go test ./internal/lessondoc ./internal/chat ./internal/legameassembly -count=1`=0（lessondoc 1.1s/chat 138.8s/legameassembly 0.7s）；全量 `go test ./... -count=1`=0（117 ok / 0 FAIL）；`npx vitest run --silent`=0（144 文件/**1576** 用例）/`npm run build`=0；改后新 e2e=0（A/B 双旅程逐条 PASS）；既有乐局 e2e 五条=0。A0b（document load→bound+hash_match）兼容成立；Edu 1.0 旧包 gate 可用（advisory 不挡）。
- commit：本修订单一提交（消息含 `609-F` 与卡 id；未 push；hash 见执行侧最终回报）。

## 验收（lead，2026-12-04 20:3x）

- **diff 亲审**：`lessondoc` 入口识别（schema_version+flow.nodes）、binding additive 字段（source_kind/design_sha256）、旧绑定兼容读 + gate 开 + advisory；`chat` 装配缺省 design、document 显式仍可用；webui 启动台默认设计源 + 旧格式 advisory + 显式重绑；e2e A/B。兼容口径修订（task-13）已落地：document/旧绑定匹配时 gate 开、`legacy_binding_needs_rebind` 降 advisory、hash mismatch 仍关。
- **lead 门禁**：`go build` 0 / `go vet` 0 / `go test ./internal/lessondoc ./internal/chat ./internal/legameassembly` 0；全量 `go test ./...` **0 FAIL**；`npm run build` 0；vitest **144 文件 / 1576 用例**（首跑 exit 1 为既有 jsdom canvas stderr 风暴、单次 `Errors 1`，隔离重跑 exit 0——已知工具链问题，非本卡回归）；新 e2e **A/B 双旅程 PASS**（旧 binding → 面板开 + advisory + 未自动重绑 → 显式重绑 → advisory 清空）。
- **真栈**（`run_20261204_203551`，不设 env、走新默认 design）：A0b document load 后 `bound=True hash_match=True problem=None`；609-A 装置 21 步 **ALL GREEN**（driver exit 0、拆栈还原哈希亲证）。agent `03343E74…`（20:35 构建）。
- **合入**：`d4a7ae4eb` + `bfe76e85c` + `576733de3` → main `f6e0dc7bc`。
- **端测边界**：重绑 UI 仅浏览器级 e2e（mock）；真栈默认入口走查已过；用户手测建议看「旧工程 advisory + 重绑」一次。多课例路由未引入（单文件路径，卡面边界）。
- **后续**：S6 = 621（`DefaultCourse` 退场）。
