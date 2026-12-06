# SCORE-DRAFT-STORE-1：谱面草稿存储包（400 实施子卡 5.1）

- 池序 449；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=用户 free 车道授权+T1-T7/T9 裁定生效（[裁定档](../../rulings/2026-11-21-score-draft-tradeoffs-T1T9.md)）；验收负责人=lead。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 draftstore449）
- 领取时 main HEAD：`bde395ceb697eb2dd2c40119a747b55709f74b01`（契约锚点基线 c3f0e8e4 已漂移，§3 语义按 bde395ce 重新复核：rebindTree 键名 `project_uuid` 改写、writeFileAtomic 模式、Ensure 惰性创建、ForkAgentStore 整树携带均与契约一致，不触发停止条件。领取后 main 被并行会话推进至 4435fda1，卡面由 c64dbf24 入库，合并改三方 merge）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 draftstore449）／PC（Windows Git Bash）
- 分支：`pc449-draftstore`；worktree：`D:/Vit_DAW_wt_pc449draft`（基线=领取时 main HEAD，干净检出）
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：47 files changed, 4587+/4624-（CURRENT-STATE.md、VitApp/Workspace 设置、POOL-INDEX、ROSTER、CONVERGE-SHELL-1 等渲染工件、tracktion_engine）
- 本轮范围：新包 `agent/internal/scoredrafts/`（types.go/store.go/verify.go/scoredrafts_test.go）零栈+软上限+防逃逸；对外零接线（不改 harness/tools/webui 任何既有文件）；文件域=新包+`coord/runs/SCORE-DRAFT-STORE-1/**`+本卡卡面
- 执行进度日志：`coord/runs/SCORE-DRAFT-STORE-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：draftstore449（worktree D:/Vit_DAW_wt_pc449draft，分支 pc449-draftstore，基于领取时 main bde395ce）。
- 提交：22b9fbcc（新包 4 文件+run 工件 PROGRESS，5 files changed, 1989+）；merge b2bfef3d 合入本地 main（三方 merge 无冲突；无 push/rebase/amend）。
- 验收命令+退出码（worktree 与合入后 main 双跑一致）：`cd agent && go build ./...` exit 0；`go test ./internal/scoredrafts -count=1` exit 0（18 用例全 PASS）；`go vet ./internal/scoredrafts/` exit 0。
- 矩阵覆盖：R1（新建草稿文件面+manifest 全字段+实测哈希）、R2（reopen 身份/几何保持+全 present）、R3（编辑保 ID+哈希更新+容器长度 verbatim 12 与 0.5 均不被 max(noteEnd,4) 改写）、R4（休止草稿 0 音符/4 拍 round-trip+SMF 可解析零 note-on）、R8（旧工程空集+零文件创建+惰性 Ensure）、R9（missing 披露+index 行不静默删）、R10（integrity_mismatch 披露+哈希不静默替换）、R11（未知 schema 读写双拒+原字节不变）、R12（未知字段条目保留+unknown 披露+PromotionBlocked 判定面+载荷仍可读）、R16（顺序写幂等+assetID 唯一键无重复）；另覆盖软上限披露不拒绝（201 条+10MB 双超限+超限下写入成功）、防逃逸负例（11 组敌意路径+坏 ID+tampered index 逃逸路径不跟随）、project_uuid 身份失配 fail-closed、SMF meta divergence 披露（拍号/tempo/note 数）、fork 携带前提验证（ForkAgentStore 后 index project_uuid 重绑+payload 字节一致+OriginProjectUUID）、移目录相对引用无断链+无绝对路径泄漏。
- 语义要点：assetID=`draft_`+16 位小写 hex（crypto/rand）创建后永不变；content_sha256 独立校验；三态 present/missing/integrity_mismatch 原样披露不静默删/重建；schema `vit_score_drafts.v1` fail-closed（读拒+写拒覆盖）；单 index.json+`items/<assetID>.mid` 全相对路径；原子写镜像 projectstore temp+rename 模式；软上限 200 条/10MB 披露值不拒绝（裁定 T7）；对外零接线。
- 测试卫生：全部状态写 t.TempDir()（含 projectstore Ensure/ForkAgentStore 调用，断言 store 根前缀不出隔离目录）；未触碰 sealed/holdout、源码树运行态与真实栈；本卡零真实栈占用（R5/R7 完整集成验证留 453 生命周期腿，本卡只做零栈前提验证）。
- 遗留/风险：①SMF meta 解析为最小只读实现（tempo/拍号/note-on/VLQ/running status），SMPTE timing 只披露不解码——v1 载荷均 PPQ，若未来要 SMPTE 需扩卡；②容器长度直传语义已落码，但 SMF 编码（含 meta event 写入）由 450 接口卡/上游负责，本包只存字节；③T8 裁定=a 谱面侧栏，451 卡消费本包；④本包未接线任何工具面（对外零接线，按卡）。
- 证据：`coord/runs/SCORE-DRAFT-STORE-1/`（PROGRESS.md 全日志）。

## 背景

400 契约（`coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md`）已裁定：方案 C=草稿以 `.mid` 载荷+单条 manifest 记录取舍，存储根=agent V2 store `.vit_agent/<uuid>/score_drafts/`，单 index.json，软上限 200 条/10MB（超限披露不拒绝），转正=复制、绝不自动落轨。本卡=依赖链头（5.1 存储），后续 450 接口/451 UI/452 转正/453 生命周期都建在其上。

## 目标

- 新包 `agent/internal/scoredrafts/`：`types.go`（草稿记录/manifest/index 结构）、`store.go`（index 读写+原子写+路径约束防逃逸）、`verify.go`（哈希校验/三态 good-stale-missing/fail-closed）+ 同包 `_test.go`。
- 契约 §3 全部零栈语义落码；§4 矩阵中 R1-R4/R8-R12/R16 单测化（fork 携带语义以 V2 store 既有 ForkAgentStore 机制为前提，本卡只测自己不改动它——若发现携带需改产品代码，停手上交证据）。
- 软上限：计数/体积统计+超限披露值（不拒绝写入）。
- 对外零接线：不改 harness/tools/webui（那是 450/451 的事）。

## 约束与验收

- 文件域：`agent/internal/scoredrafts/**` 新包+`coord/runs/SCORE-DRAFT-STORE-1/**`；不改任何既有文件。
- 验收：`cd agent && go build ./...` + `go test ./internal/scoredrafts -count=1` exit 0（用例覆盖 R1-R4/R8-R12/R16+软上限+防逃逸负例）；测试卫生 t.TempDir；§12 worktree+领取基线+合入 main；回执≤15 行。
- 停止条件：契约 §3 某语义与 V2 store 实际机制冲突 → 停卡上交锚点与冲突点，不擅自改契约。

## 证据索引

- 契约：`coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md` §3 §4 §5.1（行号以其基线 c3f0e8e4 grep 为准，领取时按当前 HEAD 复核）。
- worktree：新建 `D:/Vit_DAW_wt_pc449draft`，分支 `pc449-draftstore`（自当前 main HEAD）。
