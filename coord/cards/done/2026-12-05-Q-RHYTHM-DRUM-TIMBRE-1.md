# Q-RHYTHM-DRUM-TIMBRE-1：节奏例改用原声鼓（**已裁定 2026-12-05**，待实施）

- 发卡：lead（DSH 决策会话）/ 2026-12-05 凌晨 gate 后
- 状态：**执行中**（线 C；用户 2026-12-05 02:5x 裁定「这种课程，当然是用原声鼓。其他没有问题了。」；12:07 确认「A. 三线全做」）
- 裁定记录：[2026-12-05-rhythm-acoustic-drums-ruling](../decisions/2026-12-05-rhythm-acoustic-drums-ruling.md)
- 来源：用户手测 2026-12-05 01:39 原话：「rhythm-even · 3–3 小节 · 4 音——这两个教节拍的可以用鼓的音色来教吧？」
- **裁定**：`rhythm-*`（613-D 前缀规则，含 v1/v2 别名）→ **Power 原声鼓组（bank 128 / preset 16）**；不用 808/909；不逐条列举。
- 实施：
  1. `agent/internal/chat/course_instruments.go`：节奏类映射改 `bank 128 / preset 16`（注意当前 `courseInstrumentParams` 只发 bank/preset 两个参数；bank 128 需确认 GeneralUser GS 鼓组 bank 语义与 613 实测一致）。
  2. `course_instruments_test.go` / `TestCourseRhythmRefPrefixGuard`：断言 `instrument_bank=128`、`instrument_preset=16`（rhythm-*）；非节奏仍 0/2。
  3. 620 装置：`rhythm-*` 断言 bank 128 / preset 16；真栈听核。
  4. 渲染 `rhythm-even` 与 `rhythm-long-short-v2` 试听给用户耳朵（lead 栈窗）。
  5. 单音 C4（GM 60 = Hi Bongo）：先用该映射；若用户耳听认为不像「教节拍」，另开内容卡做 kick/snare 交替（重制 MIDI/读数/题库），不在本卡扩。
- 门禁：build/vet/chat+auditionnode/全量；620 装置真栈 5 refs（rhythm 两条断言新 preset）；用户耳听。
- 不改：节奏/判分/谱面/课程内容、808/909 登记项。

## 领取 / 回执

- 领取：2026-12-05 12:2x（lead 代登记；用户 12:07 确认「A. 三线全做」）
- owner：`fixaudition`（线 C）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixaudition` / 分支 `pc-fix-audition`
- 同 worktree 顺序：FIX-AUDITION-EXCLUSIVE-1 → 本卡
- 基线：`3d03e075d`（main 领取前 HEAD）；领取提交 = 本轮簿记提交
- 状态：**执行完成，已合入；真栈听核待 lead 窗**

## 验收（lead，2026-12-05 13:0x）

- 合入 main：`8a8bbcb1d`（执行侧 `5a1ce1b20`）。
- lead 零栈门禁：`go build ./...` 0、`go test ./... -count=1` 0；webui 1576 通过 + build 0；620 零栈自检 59 tests 由执行侧跑（报告在 `coord/runs/Q-RHYTHM-DRUM-TIMBRE-1/`）。
- 真栈（2026-12-05 13:0x，620 腿，run `run_20261205_130042`）：`rhythm-even` **instrument_bank=128 / instrument_preset=16**、bank_match/preset_match true、RTLEVEL 47 行非静音、零 wav 面；同栈 piano 四条仍 0/2。
- **lead 渲染（2026-12-05 13:31，kernel-only，613 装置）**：`rhythm-even` / `rhythm-long-short` 均 **bank 128 / program 16**（readback `bank_text=128`/`program_text=16`）、NON-SILENT（peak −9.4 dBFS；rms −37.74 / −35.7；dur 12.0s）；wav `D:/Vit_DAW_handtest/LEAD-RHYTHM-20261205/probe/wav/*.wav`，试听页 `D:/Vit_DAW_handtest/LEAD-RHYTHM-20261205/listen.html`；候用户耳听。
- 边界：GeneralUser GS bank 128 真栈装载未验；C4=Hi Bongo（若耳听不适合「教节拍」，另开 kick/snare 内容卡）；808/909 未消费。

