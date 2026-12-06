# 563 LESSON-EDITOR-HYGIENE-1 验收裁定（第 1 项）

- 日期：2026-12-02
- 卡：[563](../cards/done/2026-11-29-563-LESSON-EDITOR-HYGIENE-1.md)（第 1 项；第 2 项已于 2026-11-30 PASS）
- 执行：`scoreedit553`；分支 `pc-repair-563-566`；执行 commit `337b6825`
- 合入：`adf96b74c`（lead cherry-pick 到 main，2026-12-02 20:1x）
- 验收：**PASS**

## 一、改动复核

- `agent/webui/src/lesson/steps.tsx`：新增 `formatBeatRangeLabel(start, length, beatsPerBar)`，内部 0 基拍 → 学生面 1 基小节号；非整小节窗口附 1 基拍号。`beatsPerBar` 从 575 的 `measureNumberOffset` 内联逻辑抽出共用；占位改为「本题的第 a–b 小节还没有片段」，按钮改为「新建片段（第 a–b 小节）」，不再出现「第 16–24 拍」这类 0 基拍号。
- 单测：`steps.window.test.tsx` 同步 s14/s16 文案，新增 `[0,8)`「第 1–2 小节」+「不出现第 0 小节/第 0 拍」、非整小节 `[2,4)`「第 1 小节（第 3–4 拍）」两条；`LessonPanel.test.tsx` 同步跨步断言。**未弱化既有断言**。
- e2e：`lesson-conversation-practice.e2e.mjs` 新增 N 段——`page.route` 拦 `answer_clip` 回 `found=false`（固定无片段态，非自建组件），断言占位/按钮 1 基小节号、无 0 基编号，并留截图。既有断言零改动。
- 无窗口步（实践二）按钮也从裸拍号变为 1 基小节号；与编号口径裁定一致，接受。

## 二、独立验证（lead）

- `npx vitest run src/lesson/steps.window.test.tsx src/lesson/LessonPanel.test.tsx`：**35/35 exit 0**（2026-12-02 20:08，worktree `D:/Vit_DAW_wt_scoreedit`）。
- 执行侧门禁日志复核：`green-563-npm-test.log` = 138 files / 1492 tests 全过；`green-563-npm-build.log` = `✓ built in 4.30s`；`e2e-563-practice.log` 末尾 `RESULT PASS`，N 断言在卷。
- 环境备注：并行高负载首次 `npm run test` 出现 vitest worker RPC 超时（全测 PASS 但 exit 1，摘要 `563-npm-test-run1-envload-summary.txt`）；最终单独复跑 exit 0。按 AGENTS §11 保留原始输出，不标 known flaky。

## 三、端测边界

零栈实现 + 浏览器级 DOM 断言（mock agent + vite + Chromium）；占位文案不依赖真实内核回读（`answer_clip` 缝只用于固定「无片段」态）。本卡无新增真栈面；真栈整节课手测在 12/2 全量手测已覆盖该文案路径，未在本卡重复占栈。

## 四、残余

- 563 第 2 项（`go vet ./internal/harness`）已 PASS 收口；`syscall.SyscallN` 恢复默认 vet 的干净做法留展后小卡，不在本卡。
- 566-A 继续在同分支执行；本裁定不改变 566 的验收口径。
