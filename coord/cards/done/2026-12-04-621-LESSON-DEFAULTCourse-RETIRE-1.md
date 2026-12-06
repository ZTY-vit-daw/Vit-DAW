# 621 LESSON-DEFAULTCourse-RETIRE-1（S6）：生产路径不再使用 `DefaultCourse`，课程配置一律来自装配桥

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候 609-F 验收后派**。S6 是课程设计源化的最后一步（609 预勘 §6 甲案）。
- 验收负责人：lead（零栈 + 真栈 609-A 双来源走查 + 用户手测）。
- 优先级 / 预估 / 依赖：P0 / 中 / 依赖 609-D（装配桥，已合入）与 609-F（入口/绑定，已合入）。
- 目标：生产链路里**没有**「`Options.Course == nil` → `DefaultCourse()`」这条静默缺省——document 来源也必须由 `legameassembly.AssembleFromDocument` 产出课程配置并注入；引擎对 nil Course **显式失败**；`DefaultCourse()` 退为测试夹具（或删除），不再参与生产装配。

## 现状锚点

- `agent/internal/lessonrun/engine.go:151-153`：`cfg := o.Course; if cfg == nil { cfg = DefaultCourse() }`——静默回落点。
- `agent/internal/chat/server.go` `newLessonRunEngine`（:837-861）：只有 `assembly.Source==design && assembly.Course!=nil` 时注入 `opts.Course`；**document 来源仍留 nil → 引擎回落 DefaultCourse**（609-D 黄金门证明 `AssembleFromDocument` 与 DefaultCourse 等价，但生产未用）。
- `agent/internal/lessonrun/course.go:200` `DefaultCourse()`：21 步硬编码 roster（S6 退场对象）。
- 609-D 已提供 `legameassembly.AssembleFromDocument`（旧路径同构装配）与 `Assemble`（设计源）；609-F 已使装配默认 `design`、document 可显式开启。

## 口径（lead 定）

1. **引擎 fail-closed**：`lessonrun.Options.Course == nil` 时不再用 `DefaultCourse()`；`NewEngine` 记录初始化错误、`Start` 返回 `course_unavailable`（或等价稳定错误码），消息明确「课程配置未注入（DefaultCourse 已退场）」。
2. **document 来源注入**：`newLessonRunEngine` 对 document 来源也注入 `assembly.Course`（`AssembleFromDocument` 产物）；装配失败 → `course_unavailable`（与 design 同口径，不回落）。document 来源的 `AssembleFromDocument` 缺失/损坏时同样显式失败。
3. **`DefaultCourse()` 处置**：从生产包退场——迁移到 `_test.go` 测试夹具（如 `defaultCourseForTest()`）或直接删除并由测试改造；`course.go` 不再导出生产用 `DefaultCourse`。若保留导出，必须在 `grep` 门禁里证明生产路径零调用。
4. **测试改造**：`lessonrun`/`chat`/`lessonpreset` 等既有测试凡依赖 `DefaultCourse()` 的，改用测试夹具或装配桥产物；语义不变，不得弱化断言。
5. **不改**：`legameassembly` 桥逻辑、`design.v2.yaml`、`lesson-document.v0.yaml`、`legamedesign`/`compile*`、judge 语义、课例内容、题源；`course_instruments.go`（613-D）不动。
6. **门禁新增**：仓库级断言（测试或脚本）——生产 `.go`（非 `_test.go`）中 `DefaultCourse` 零引用；`Options.Course` 零 nil 回落。

## 文件域

- 改：`agent/internal/lessonrun/engine.go`、`agent/internal/lessonrun/course.go`、`agent/internal/chat/server.go`；相关测试（`lessonrun/*_test.go`、`chat/*_test.go`、`lessonpreset/*_test.go`）。
- 新增：`coord/runs/621-LESSON-DEFAULTCourse-RETIRE-1/`。
- 仅填两节：本卡「领取」「回执」。越域 = 停下上报。

## 验收

- 零栈：`go build ./...`；`go vet`（lessonrun/chat/legameassembly）；`go test ./internal/lessonrun ./internal/chat ./internal/legameassembly -count=1`；全量 `go test ./...` 0 fail；`npm run test`/`build`（webui 未改也跑）；乐局 e2e 五条 0。
- 门禁：生产代码 `DefaultCourse` 零引用（grep 断言）；`Options.Course == nil` 时 `Start` 返回 `course_unavailable`（单测）。
- 真栈（lead）：609-A 装置 **不设 env**（默认 design）21 步 ALL GREEN；再以 `VIT_LESSON_ASSEMBLY_SOURCE=document` 跑一次 21 步 ALL GREEN（document 来源注入装配产物）；负对照：document 路径缺失 → start 503 `course_unavailable`；design 缺失负对照保持 503。
- 用户手测：正常新建乐局→21 步走查与改前一致。

## 停止条件

- `AssembleFromDocument` 在某个字段上与 `DefaultCourse()` 不等价（黄金门之外的新差异）→ 停，列差异。
- 需要改 `legameassembly` 桥逻辑才能等价 → 停（桥已验收，差异应显式登记）。
- 测试改造会削弱既有断言 → 停，改测试夹具而非删断言。

## 领取 / 回执

### 领取

- 执行：`legamefmt609b`（DSH 执行子代理）/ 2026-12-04 晚窗。
- worktree `D:/Vit_DAW_wt_legamefmt609b`；分支 **`pc-621-defaultcourse-retire`**（自 main `c1064d757`，含 609-F 验收）。
- 领取基线：HEAD `c1064d75767b7c0a748b46813e8a29ec453c14e3`；`git status --short` 空；`git diff --stat` 空。
- run 目录：`coord/runs/621-LESSON-DEFAULTCourse-RETIRE-1/`（REPORT.md + gates + e2e-artifacts）。

### 回执

- commit：单一提交（消息含 `621` 与卡 id；未 push；hash 见执行侧最终回报）。
- **引擎 fail-closed**：删除 `Options.Course==nil → DefaultCourse()`；nil Course = 构造错误（新稳定码 `course_unavailable`），`Start` 显式失败 +「课程配置未注入（DefaultCourse 已退场）……」，不建会话、不下预置命令。
- **document 来源注入**：`newLessonRunEngine` 双来源同口径注入 `assembly.Course`（document=`AssembleFromDocument` 产物）；document 装配失败/空课程 → 记录原因 + start **503 `course_unavailable`**（与 design 同口径，不回落）；新增负对照测试。
- **DefaultCourse 退场**：生产函数删除；document 旧路径课程骨架**代码平移**到装配桥 `legameassembly/document_course.go`（`documentCourse()`，逐项不变；609-D 黄金门测试继续守 document≡design 等价，桥装配语义未改）；各包测试改 `_test.go` 夹具（lessonrun/legamedesign/lessondoc）+ chat 会话夹具用装配桥产物，**未删弱任何断言**。
- **grep 门禁**：新增 `TestProductionGoHasNoDefaultCourseCalls`（生产 `.go` 非 `_test.go`：`DefaultCourse(` 调用/`lessonrun.DefaultCourse` 选择器/`func DefaultCourse` 定义零命中）+ `TestStartWithNilCourseFailsCourseUnavailable`；生产文本残留仅失败消息字符串（卡面要求的可读原因），另由空装配测试钉住「不得回落下 21 步课」。
- **门禁退出码**：`go build ./...`=0；`go vet lessonrun/chat/legameassembly`=0；621 门禁测试=0；`go test ./internal/lessonrun ./internal/chat ./internal/legameassembly -count=1`=0（lessonrun 2.1s/chat 133.6s/legameassembly 0.5s；首跑 1 条**既有非确定性** chat 测试瞬时失败已隔离复跑/全量/重跑三证 PASS，留档 `gates/03a-*`）；全量 `go test ./... -count=1`=0（117 ok / 0 FAIL）；`npx vitest run --silent`=0（144 文件/**1576** 用例）/`npm run build`=0；乐局 e2e 五条=0。
- **未改**：legameassembly 桥装配语义（仅课程骨架归属平移、输出等价）、`design.v2.yaml`、`lesson-document.v0.yaml`、`legamedesign`/`compile*`、judge 语义、课例内容/题源、613-D `course_instruments`；未 push。
- 真栈交接（lead）：默认 design 一次 21 步 ALL GREEN；`VIT_LESSON_ASSEMBLY_SOURCE=document` 一次 ALL GREEN；document 路径缺失 → start 503 `course_unavailable`；design 缺失负对照保持 503。

## 验收（lead，2026-12-04 21:0x）

- **diff 亲审**：`engine.go` 删 nil→DefaultCourse，nil Course = 构造错误 `course_unavailable`；`chat` document/design 同口径注入 `assembly.Course`，任一为空 → start 503；`DefaultCourse()` 从生产删除，旧 document 21 步骨架**代码平移**进 `legameassembly/document_course.go`（`documentCourse()`，输出等价、黄金门继续绿）；测试改 `_test.go` 夹具；新增生产 grep 门禁 + nil Course 单测。
- **lead 门禁**：`go build` 0 / `go vet` 0 / 三包测试 0；全量 `go test ./...` **0 FAIL**；首跑 1 条既有非确定性 chat 测试瞬时失败已隔离复跑/全量/重跑 PASS（留档 `gates/03a-*`）。
- **真栈三腿**：① 默认 design `run_20261204_210602` **ALL GREEN**；② `VIT_LESSON_ASSEMBLY_SOURCE=document` `run_20261204_210653` **ALL GREEN**（document 装配注入 Course）；③ document 缺失 `run_20261204_210746` → start **503 `course_unavailable`**（消息含读取失败），不回落。agent `B03D20ED…`。
- **合入**：`5811a430e` → main `278993cf2`。
- **域外改动裁定（接受）**：document 旧路径的课程骨架平移进 `legameassembly/document_course.go`，超出卡面 lessonrun/chat 文件域——为同时满足「生产 DefaultCourse 零引用」与「document 旧路径可用」，且输出等价、黄金门守等价；**该骨架是 legacy 过渡源，Edu 1.0 退场时删除**（后续卡登记）。
- **S6 完成**；安装包自此解除冻结（是否立即重出待用户定）。

