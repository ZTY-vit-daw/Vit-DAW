# 563 LESSON-EDITOR-HYGIENE-1：编辑器线遗留小项

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗（gate 时开卡）
- 派发确认：主管开卡（不影响手测，排 P2）。
- 验收负责人：lead。
- 优先级 / 依赖：P2 / 无。
- **派发确认（2026-12-02 19:5x，用户确认全面修补轮）**：本轮做第 1 项；第 2 项已 PASS 收口（见下）。
- **编号口径裁定（lead，2026-12-02）**：面向学生的编号一律 1 基，且与题面同单位。占位与「新建片段」优先显示 1 基小节号（必要时括号附 1 基拍号）；不得再出现 0 基拍号（现「第 16–24 拍」实为 0 基起点，题面写「第 5–6 小节」）。换算用 `step.view.answer_window` + 步 `meter`；`measureNumberOffset` 是 0 基偏移，显示时 +1。

## 两项

1. **占位文案与编号口径**：有判定窗口的步找不到片段时，占位写「本题的第 a–b 小节还没有片段——新建后即可在谱面上写节奏与音高」，按钮写「新建片段（第 a–b 小节）」；a/b = 1 基小节号。若该步不是整小节窗口，括号内附 1 基拍号。文件：`agent/webui/src/lesson/steps.tsx`；同步单测与 e2e 的文案断言（不弱化），并加一条「不出现第 0 小节/第 0 拍」的断言。
2. **`go vet ./internal/harness` 的既有失败**：`shm_windows.go:45` unsafe.Pointer（基线同样失败，560 执行侧登记）。只勘察定性：是 Windows 平台的 vet 误报还是真实问题；给结论与最小修法建议，**不在本卡改 `harness`**（另开卡）。

## 自动门

`agent/webui`：`npm run test`；`npm run build`；`E2E_MOCK_PORT=18782 node e2e/lesson-conversation-practice.e2e.mjs`。第 2 项只读勘察，产出写 `coord/runs/563-LESSON-EDITOR-HYGIENE-1/REPORT.md`。

## 领取

- **第 1 项（占位文案，563-1）2026-12-02 领取**：owner=`scoreedit553`（DSH 执行子代理 / PC / 会话 scoreedit553）；分支 `pc-repair-563-566`；worktree `D:/Vit_DAW_wt_scoreedit`；领取基线 `d882b9cc6`（main）。
- 第 2 项（`go vet ./internal/harness` 只读勘察）2026-11-30 晚窗由 `legamepersona537` 线先行完成并 PASS（见下），本卡不再重复。

## 回执（第 1 项，2026-12-02）

- commit：`337b6825`（分支 `pc-repair-563-566`）；lead cherry-pick 合入 main = `adf96b74c`（2026-12-02 20:1x）。
- 改动：`steps.tsx` 占位/「新建片段」文案改 1 基小节号（有判定窗口的步按 `answer_window`+步 meter 换算，非整小节窗口附 1 基拍号；`measureNumberOffset` 与文案共用 `beatsPerBar`）；`steps.window.test.tsx`/`LessonPanel.test.tsx` 文案断言同步并新增「不出现第 0 小节/第 0 拍」与非整小节窗口断言；`lesson-conversation-practice.e2e.mjs` 新增 N 段浏览器级断言（拦 `answer_clip`→found=false 固定无片段态）。
- 门（均 exit 0）：`npm run test`（138 files / 1492 tests）；`npm run build`；`E2E_MOCK_PORT=18782 node e2e/lesson-conversation-practice.e2e.mjs`（N 断言 PASS，既有断言不弱化）。
- 环境备注：多执行流并发高负载下 vitest worker 偶发 RPC 超时（全测 PASS 但 exit 1）；最终单独复跑 exit 0，失败摘要留档。
- 证据：`coord/runs/563-LESSON-EDITOR-HYGIENE-1/`（RECEIPT.md、三份门日志、e2e passed-asserts、`e2e-practice/practice-placeholder-563.png`）。
- 端测边界：零栈实现 + 浏览器级 DOM 断言（mock agent + vite + Chromium）；未起真实内核栈，无新增真栈面。

## 第 2 项回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537，只读）：`shm_windows.go:45:32` 是 vet 的 unsafeptr 分析器对「syscall（`LazyProc.Call`）返回的映射视图地址转回指针」的保守报警（fail-closed），不是真实的内存安全缺陷。规范上只有 syscall 参数方向有豁免、返回值方向没有，所以没有既不改语义又能过默认 vet 的改写法。全仓同类共两处：`internal/harness/shm_windows.go:45`、`internal/vsphub/audio_feature_shm_windows.go:52`。
- **验收（lead）：PASS（第 2 项）**。主管在 main 上亲跑验证：`go vet ./...` exit 1，恰好这两条；`go vet -unsafeptr=false ./...` exit 0（`coord/runs/2026-11-30-gate/go_vet_default_main.log`、`go_vet_nounsafe_main.log`）。
- lead 处置：验收门禁里的 vet 改用 `-unsafeptr=false`（`coord/runs/2026-11-30-gate/gate-webui.sh` 已改）。全仓非测试代码用 unsafe 的只有 4 个文件，报警仅这两处 Windows 映射视图，损失最小。更干净的办法是把这两处从 `LazyProc.Call` 换成 `syscall.SyscallN`（编译器与 vet 认可其返回值转指针），可恢复默认 vet——展后另开小卡，不在本卡改。
- 残余真实风险（与 vet 无关，登记备查）：映射区大小与 `floatCount` 的跨进程契约；调用点已校验大于 0。
- **第 1 项验收（lead，2026-12-02）：PASS**。裁定见 [2026-12-02-563-LESSON-EDITOR-HYGIENE-1-pass.md](../../rulings/2026-12-02-563-LESSON-EDITOR-HYGIENE-1-pass.md)；lead 独立复跑定向 vitest 35/35，执行侧 138/1492 + build + e2e 日志复核在卷。本卡两项均收口。
