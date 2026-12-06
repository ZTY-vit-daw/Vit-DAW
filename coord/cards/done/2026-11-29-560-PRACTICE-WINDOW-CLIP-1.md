# 560 PRACTICE-WINDOW-CLIP-1：编辑器绑定到本题窗口的片段（实践一第二道起绑错）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：主管开卡（用户手测包 A 第二道子题时发现；主管经 agent 只读接口读现场确认）。
- 验收负责人：lead；真栈复验由 lead 在产品入口刷新后做（需要用户先关现场）。
- 优先级 / 依赖：P0（实践一只有第一道子题能做，第二至第四道都做不了）/ 无。

## 现象（2026-11-29 21:58–22:0x，用户现场，产品入口 main `ea8bffb85`）

- 包 A 停在实践一第二道子题「平直线」（s14，第 3–4 小节 = 第 8–16 拍）。打开这一题，编辑器里显示的是**上一题**（自由曲线）的音符。
- 用户改了之后也过不了；session 记录 s14 提交数为 0，agent 日志里没有任何写入内核或提交的调用。
- 现场（只读）：`/agent/ui/state` 里答题一轨只有一个 MIDI 片段（`clip_id 1019`，`start_seconds 0`，`length_seconds 5.45` = 8 拍），即第一道子题的片段；第 8–16 拍没有片段。

## 根因（读码确认）

实践一的四道子题共用「答题一」轨的不同窗口（判定窗口 `JudgeWindow` 依次为 [0,8] / [8,16] / [16,24] / [24,32]）。webui 的 `PracticeStep`（`agent/webui/src/lesson/steps.tsx`）：

1. **编辑器绑定取该轨的首个 MIDI 片段**（`targetFor(catalog, answerTrackRow, answerTrackRow.clips[0].clipID)`）——第二道起绑到的是上一题的片段，学生的修改落在上一题的片段里。
2. **「新建片段」的起点缺省为 0**（`clipStart = loopUsable ? loop[0] : 0`；实践一步没有 loop 预置）——即使新建也落在第 0–8 拍，与第一题的片段重叠。
3. `StepView` 没有把判定窗口给前端；`/agent/ui/state` 的片段行只有秒（`start_seconds`），没有拍。

判分读的是答题轨在本题窗口内的音符（`lessonrender` 的 `AnswerTrackNotes(…, cs.JudgeWindow)`），窗口里没有音符，所以怎么改都过不了。

- 既有缺陷：11-26 的 21 步真栈是由装置直接下发内核命令写入各窗口片段的，没走这个界面；用户此前也没测过编辑器。

## 目标

1. **引擎把窗口给前端**：`lessonrun.StepView` 增 `answer_window`（`[]float64`，`omitempty`；取 `cs.JudgeWindow`，仅当 `End > 0` 的闭区间——实践一四步与实践三）。无窗口的步（知识点、实践二开区间）不带该键。
2. **片段的拍位置进 UI 状态**：`harness` 的 ui/state 片段披露增 `start_beats`（内核 `get_project_state` 的片段行有 `start_beat`，`lessonrender/reader.go` 已在用）；内核行若带拍长则一并披露 `length_beats`，没有就不加（不得用秒反推）。additive，既有键不动。
3. **按窗口绑片段**（`lesson/steps.tsx` 的 `PracticeStep`，`scoreworkbench/binding.ts` 的 `scoreCatalog`）：有 `answer_window` 时，选答题轨上起点落在 `[w0, w1)` 内的 MIDI 片段（有 `length_beats` 则用「包含 w0」判断，否则用「起点等于 w0」，容差 1e-6）：
   - 找到 → 编辑器绑定它；
   - 没找到 → 显示占位与「新建片段（第 w0–w1 拍）」，新建时 `start = w0`、`length = w1 − w0`；
   - 没有 `answer_window` 的步（实践二）维持现状（首个片段；新建沿用 loop 预置或缺省）。
4. 回看 / 重做（533-D4）沿用同一绑定：回看哪一步就绑哪一步的窗口。

## 文件域

- Go：`agent/internal/lessonrun/engine.go`（`StepView`）及其测试；`agent/internal/harness/harness.go`（仅 ui/state 片段行的 additive 字段）及其测试。
- webui：`agent/webui/src/types.ts`、`agent/webui/src/scoreworkbench/binding.ts`、`agent/webui/src/lesson/steps.tsx` 及其测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs` 与 `e2e/lessonMockScript.mjs`（种两个片段的场景）。
- 不碰：记谱推导、判分引擎、内核。

## 自动门

- 先红后绿，留日志：
  - Go：实践步 `StepView.answer_window` = 判定窗口；知识点步无该键；ui/state 片段行带 `start_beats`（内核行有 `start_beat` 时）。
  - webui 单测：答题轨上有 0–8 与 8–16 两段时，s14 绑 8–16 那段、s13 绑 0–8 那段；只有 0–8 一段时，s14 出占位且新建参数为 start 8 / length 8；无窗口的步行为不变。
  - e2e：practice 场景种入两段，断言 `data-score-clip-id` 是窗口内那段。
- `agent/` 下全 exit 0：`go build ./...`；`go vet ./internal/lessonrun ./internal/harness ./internal/chat`；`go test ./internal/lessonrun ./internal/harness ./internal/chat ./internal/lessonrender -count=1`。
- `agent/webui` 下全 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。

## 停止条件

内核 `get_project_state` 的片段行没有 `start_beat`（给最小复现，改走内核 `get_midi_clip_data` 取拍位并说明）；需要改判分引擎或内核；既有断言必须弱化。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（同 553–559 线；付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（先快进到 main `503477341`）。**零栈**：无启栈权——用户现场开着期间未启栈、未碰端口。

## 回执（执行侧，2026-11-29）

- commit `d14072b1f`（19 文件，+2269 / −71）。Go：`lessonrun/engine.go`（`StepView.AnswerWindow`，`answerWindowOf`：仅 `End > 0` 的闭区间披露）、`chat/server.go`（ui/state 片段行 additive 披露 `start_beats` / `length_beats`——内核行有拍键才加，不用秒反推）；新测试 `lessonrun/answer_window_test.go`、`chat/ui_state_projection_test.go`。webui：`types.ts`（`answer_window`）、`scoreworkbench/binding.ts`（`ScoreClip` 拍位置、`clipForWindow`）、`lesson/steps.tsx`（按窗口绑定；新建 `start = w0`、`length = w1 − w0`；无窗口的步维持现状）、新测试 `steps.window.test.tsx`；e2e 与 mock 种两段。
- 窗口匹配：起点落在 `[w0, w1)`——有 `length_beats` 用「包含 w0」，否则「起点等于 w0」（容差 1e-6）；无拍披露的片段不参与匹配。
- 真红后绿（Go 与 webui 四方红日志）→ 绿。门禁：go build / vet / test 四包、vitest 122 文件 / 1357 测、build、五条 e2e 全 0。
- 登记：ui/state 片段行的落点在 `chat/server.go`（非 `harness.go`）；`go vet ./internal/harness` 报 `shm_windows.go:45` unsafe.Pointer——**基线同样失败，非本卡引入**（域外，另开卡）。

## 验收（lead，2026-11-29 晚窗）

- **PASS，合入 main `8a2a44273`。** 主管在独立只读检出复跑：go build 0、vet 0、四包测试 0、vitest 1357、build、五条 e2e 全 0（`coord/runs/2026-11-29-gate/verify560_gate.log`）。
- **真栈端到端通过（产品入口 `8a2a44273`，用户手测包 A 的副本，停在 s14）**：第二道子题显示占位与「新建片段（第 8–16 拍）」，不再绑上一题的片段；新建后编辑器绑到新片段（`clip 1020`，起点 5.455 秒 = 第 8 拍）；写满 8 拍 → 节奏提交通过 → 音高提交通过 → **s14 `passed`、提交数 2、课进到第三道子题**。工件 `coord/runs/HANDTEST-20261129/s14check/`。核对脚本有两条「通过提示」断言因提示一闪而过未抓到（已改为时序容忍），以 session 记录为准。
- 遗留观感（另卡，小）：占位文案「答题轨（答题一）上还没有 MIDI 片段」在本题窗口没有片段、但轨上有别题片段时不准确，宜改成「本题的第 w0–w1 拍还没有片段」。卡归档 done。
