# 499 FIX-LEGAME-FIXTURE-EOL-1：乐局设计源副本的漂移守卫在换行符不同的检出里误报（零栈）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：已确认——主管验收 497 时发现的既有缺陷（不在今晚任何卡的文件域内），按 AGENTS §11「重复出现应开修复卡」处理；它是 main 全量 Go 测试的唯一失败项，挡着共用代码改动后的回归关口。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P2 / 零栈约 20 分钟 / 依赖无。
- 背景（主管实测，取证 `../../runs/GO-FULLTEST-20261125/README.md`）：`agent/internal/legamedesign/legamedesign_test.go` 的 `TestFixtureMatchesDesignSource` 用 `bytes.Equal` 比较 `testdata/design.v1.yaml`（副本）与 `coord/lesson-designs/music-creation-unit2/design.v1.yaml`（原件）。仓库 `core.autocrlf=true`、两个路径都是 `text=auto`。主检出里原件是 LF（11-12 由工具直接写入，之后没被重新检出）、副本是检出的 CRLF（`git ls-files --eol`：原件 `i/lf w/lf`，副本 `i/lf w/crlf`）；去掉回车符后两份内容相同。于是在主检出里该测试失败、在全新检出里通过。**你的全新工作树里两个文件都是 CRLF，这条测试在你那里本来就是通过的**——所以第 2 目标要用临时文件把两种情况都造出来。
- 目标：让这条守卫与换行符无关。
  1. 把比较改成对换行符归一后的内容（CRLF → LF）逐字节比较；原件不可达时跳过的行为不变。先例：`agent/internal/fastpath/gain_staging_ref_drift_test.go` 的 `TestGainStagingRefCopiesStayVerbatimWithOriginal`（它先做归一再比较）。
  2. 加两个子测试，在 `t.TempDir()` 里写临时文件、调用同一个比较函数：只差换行符的两份 → 判一致；内容差一个字节 → 判不一致。
- 文件域：`agent/internal/legamedesign/legamedesign_test.go`（只动这一个测试与它新增的子测试）；`coord/runs/FIX-LEGAME-FIXTURE-EOL-1/`。不改任何非测试代码，不改两个 yaml，不改 `.gitattributes` 或 git 配置。
- 并行与资源：零栈——不启动 agent / 内核 / Godot 进程，不调 LLM；独立 worktree。
- 验收标准：
  1. `go vet ./internal/legamedesign` → exit 0
  2. `go test ./internal/legamedesign -count=1` → exit 0
  3. 主管合入后在主检出（原件 LF、副本 CRLF 的状态）复跑第 2 条 → exit 0
  4. 回执不超过 8 行：diff 清单；两条命令与退出码；新子测试名；自行决定的地方；「零栈」
- 停止条件：归一化后原件与副本确实不一致 → 停下报告（那是真的漂移，要交主管）；需要改非测试代码 → 停下报告。
- 领取：2026-11-25 00:38 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `legamefix499` / 分支 `pc499-legamefix` / worktree `D:/Vit_DAW_wt_pc499`（基线 = 本卡的领取提交）
- 回执（`flash-worker` `legamefix499`；自述见 [README](../../runs/FIX-LEGAME-FIXTURE-EOL-1/README.md)）：
  1. diff：只动了 `agent/internal/legamedesign/legamedesign_test.go`（+56 / −4）——抽出 `normalizeCRLF` 与 `designSourceBytesEqual` 两个纯函数，原测试改用归一后的比较，原件不可达时跳过的行为不变；另 `coord/runs/FIX-LEGAME-FIXTURE-EOL-1/`。提交 `57b63aea`。
  2. 命令（`agent/` 下）：`go vet ./internal/legamedesign`、`go test ./internal/legamedesign -count=1` → exit 0。
  3. 新子测试：`TestDesignSourceBytesEqualEOLSemantics` 下的 `eol-only-difference-matches`、`one-byte-content-difference-mismatches`。
  4. 自行决定：归一只折叠 CRLF，不动孤立的回车；开工前先核对了两个 yaml 在索引里是同一个 blob，确认没有真漂移。
  5. 零栈。
- 验收：**PASS，已合入 `b7678b03`（2026-11-25 00:42）**。一轮过，约 2 分钟。主管读 diff 无异议；合入后在主检出（副本 CRLF、原件 LF 的状态）复跑 `go vet` 与 `go test ./internal/legamedesign -count=1` → exit 0，原测试与两个子测试都过。
