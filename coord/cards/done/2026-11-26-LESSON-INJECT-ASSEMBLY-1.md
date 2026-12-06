# 524 LESSON-INJECT-ASSEMBLY-1：课程引擎装配收尾（517 SoftReviewer + 522 TempoReader 的 server 注入，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——517/522 回执明记「装配点随装配卡」「装配注入一行随后续装配卡」；gate 2026-11-25 晚窗② 下一轮首排第一张。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1 / 零栈约半小时 / 依赖 517+522（已合入 main）。
- 目标：
  1. `agent/internal/chat/server.go` 装配段两处注入（沿 516 `lessonPresetRunner` 的 nil 守卫先例，`server.lessonRun = newLessonRunEngineFromEnv(...)` 现约 :666，装配函数 :705-753）：
     - **TempoReader（522）**：`lessonrun.Options` 增 `TempoReader`——内核发送缝可得时 `lessonpreset.NewTempoReader(send)`（`send` 复用 `s.lessonKernelSendFunc()`；nil→不注入，维持 522 的 fail-closed 披露）。`newLessonRunEngineFromEnv` 现为包级函数只收 presets 参数——改方法或加参均可（最小改动自选；测试缝 `lessonKernelSendOverride` 保持可用）。
     - **SoftReviewer（517）**：引擎构造后 `server.lessonRun.SetSoftReviewer(lessonrun.NewLLMSoftReviewer(lessonrun.SoftReviewOptions{...}))`——Completer=server LLM 缝（先例 `s.llm.CompleteRequest`，b4_eq_planner.go:44 等）、Config=引擎配置解析先例 `automationClarifyHandoffEngine()`（automation_clarify_handoff.go:70）、Source 用缺省、ConversationID 留空（引擎级单例；结构体注释已明示可空；按会话维度属后续评审端点卡）。llm 未配/配置不可得→不注入（引擎 reviewer 保持 nil=seam_not_configured 诚实披露，与 PresetRunner 同型）。
  2. 测试：两条装配断言（沿 516 chat 侧装配测试先例）——kernel 缝在→TempoReader 生效（行为级断言优先：loop 步换算下发或读缝可达）/缝断→不注入；llm 配→reviewer 非 nil/未配→nil。既有 511/516/517/522 测试零回退。
- 文件域：`agent/internal/chat/server.go`（装配段）、`agent/internal/chat/` 新测试文件、`coord/runs/LESSON-INJECT-ASSEMBLY-1/`。禁：lessonrun/lessonpreset 生产文件；server.go 装配段以外的大改。
- 验收标准：`go build ./...`、`go vet ./internal/chat`、`go test ./internal/chat ./internal/lessonrun ./internal/lessonpreset -count=1` 全 exit 0；回执 ≤10 行（注入点行号、两断言测试名、自决点）。
- 停止条件：SoftReviewOptions 构造需要 ConversationID 非空才可用 → 停下报告；改签名波及面超出装配段 → 停下报告。
- 领取：flash 子代理 `lessonwire524`（516 产线续任）；worktree `D:/Vit_DAW_wt_pc524` / 分支 `pc524-lessoninject`（基线 main `69976dc9`）。

## 回执（lessonwire524，2026-11-26）

1. 注入点行号：server.go :666 装配行（+lessonTempoReader 第三参）、:667-671 SetSoftReviewer nil 守卫注入块、:713/:736-737 变参 tempo 透传、:768-776/:779-790 两装配 helper。
2. 断言测试（4 条全 PASS）：TestLessonAssemblyInjectsRealTempoReaderWhenKernelSeamWired（行为腿=读缝可达）、TestLessonAssemblyNilKernelKeepsTempoReaderUninjected、TestLessonAssemblyInjectsSoftReviewerWhenLLMConfigured（经真实 New() 装配线，Source 缺省/ConversationID 空）、TestLessonAssemblyNilLLMKeepsSoftReviewerUninjected。
3. 自决点 a：newLessonRunEngineFromEnv 用变参 `tempo ...lessonrun.TempoReader` 加参——既有 lesson_wiring_test.go 两处调用零改动，波及面严格限装配段（516 测试零回退、既有测试文件零改动）。
4. 自决点 b：TempoReader 行为级断言取卡面降级选项「读缝可达」——DefaultCourse 无 loop 步且 bank 硬门禁，经生产 helper 驱动完整 loop 步超文件域；loop 换算已由 522 引擎测试+lessonpreset adapter 测试覆盖，无缺口。
5. 验收：go build ./... / go vet ./internal/chat / go test ./internal/chat ./internal/lessonrun ./internal/lessonpreset -count=1 全 exit 0；工作树零栈小卡，未占真实运行栈。中途两处失败均为新测试自身反射笔误（已修），非生产代码问题、未重跑凑过。
6. commit `e3419126c34413f47aef80117841338578f81329`（分支 pc524-lessoninject，2 文件 +197/-2，未 push）；工件 D:/Vit_DAW/coord/runs/LESSON-INJECT-ASSEMBLY-1/（baseline.txt + run_log.md）。停止条件均未触发。

## 验收（主管，2026-11-26 早窗）

**PASS，合入 main `af3cc8e8`**。基线亲核（69976dc9 干净领取，卡 diff=分支全量）；生产 diff 亲审（两 nil 守卫与 516 先例同型、变参加参波及面最小、llm 配置不可得不注入）；worktree 复跑三门全 0 + 合入后主检出复跑 chat 147.8s/lessonrun/lessonpreset 全 ok；两自决点（变参加参、读缝可达断言）裁定采纳。
