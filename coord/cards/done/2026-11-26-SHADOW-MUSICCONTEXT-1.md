# 529 SHADOW-MUSICCONTEXT-1：Go shadow Summary 透传 music_context 挑键（525 解堵②，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——525 停止报告实锤（主管亲核锚点）：`/agent/invoke get_project_state` 回执走 `shadow.Summary()` 固定键投影（shadow.go:180-233），music_context 整体丢弃（shadow 包 grep "music" 零命中）→ 485 的 `music_context.time_signatures` 生产缝上 webui 永远读不到。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1（W-3 解堵链）/ 零栈约 1.5 小时 / 与 528 并行（键集含 click_track_enabled，528 落内核后全链生效；本卡可先行——缺键时按 fail-honest 不出现）。
- 目标：
  1. `agent/internal/shadow/shadow.go` `Summary()` 增 `music_context` 键——从 `engine_snapshot` 的 music_context 块**挑键透传**（白名单最小面）：`tempo_bpm`、`time_signature`、`time_signatures`、`click_track_enabled`（528 落地后出现；缺失=键不出现，消费方按缺省，fail-honest）。整块透传不做（Summary 是白名单投影，控制披露面）。
  2. 测试：shadow 单测——engine_snapshot 带 music_context（含/不含 click_track_enabled、含/不含 time_signatures 四形态）→ Summary 键集断言；既有 shadow 测试零回退。
  3. 下游核对：harness publicResult / webui 消费面无需改动（键 additive）；若 chat/harness 有 Summary 精确形状断言被新增键打破 → 如实修断言（additive 键属预期演进，不算弱化）并在回执记录。
- 文件域：`agent/internal/shadow/shadow.go`、`agent/internal/shadow/` 测试、（如需）chat/harness 断言修、`coord/runs/SHADOW-MUSICCONTEXT-1/`。禁：webui、内核、chat/server.go（524 在飞）。
- 验收标准：`go build ./...`、`go vet ./internal/shadow`、`go test ./internal/shadow ./internal/harness ./internal/chat -count=1` 全 exit 0；回执 ≤10 行。
- 停止条件：music_context 块在 engine_snapshot 的实际落点与 :2240 组装形状不合（内核回执→shadow 入库链路有变形）→ 停下报告链路证据。
- 领取：flash 子代理 `shadowadd529`；worktree `D:/Vit_DAW_wt_pc529` / 分支 `pc529-shadowmusic`（基线 main `69976dc9`）。
- 解堵关系：与 528 合入后，525 按原冻结契约重发（beatpad525 续用 wt_pc525，零 diff 留存）。

## 回执（shadowadd529，2026-11-26）

- 透传键集：`tempo_bpm` / `time_signature` / `time_signatures` / `click_track_enabled`（白名单挑键，非白名单键不透传；块缺席/非对象→Summary 无 music_context 键，fail-honest）。链路核对相合未触发停止条件：内核 CommandDispatcher.cpp `appendMusicContextDisclosure`（:2238-2266，挂 ：3915 get_project_state 回执顶层）→ agent JSON clone 原样入库 engine_snapshot（shadow.go initializeLocked :64-67）；click_track_enabled 待 528 落内核。
- 断言测试名：`TestSummaryDisclosesWhitelistedMusicContextKeys`（四形态键集+非白名单键排除）、`TestSummaryMusicContextFailHonestShapes`（缺席/非对象/值保真/零变异）。
- 被修断言清单：无（chat/harness 全包 -count=1 通过，additive 键未打破断言）。
- 验收命令全 exit 0：`go build ./...`、`go vet ./internal/shadow`、`go test ./internal/shadow ./internal/harness ./internal/chat -count=1`。
- commit：`916bba88`（分支 `pc529-shadowmusic`，未 push；diff 纯新增 149 行 0 删改）。工件：`coord/runs/SHADOW-MUSICCONTEXT-1/run-2026-11-26-pc529.md`。
