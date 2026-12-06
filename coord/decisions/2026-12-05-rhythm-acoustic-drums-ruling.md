# 2026-12-05 用户裁定：节奏训练谱例用原声鼓（Power, 128/16）

- 时间：2026-12-05 02:5x（用户手测回执同轮）
- 原话：「这种课程，当然是用原声鼓。其他没有问题了。」
- 裁定：
  1. 节奏训练谱例（`rhythm-*`，613-D 现有前缀规则）默认音色改为 **Power 原声鼓组**（GeneralUser GS **bank 128 / preset 16**）。
  2. **不用** 808/909 电子鼓（128/25）；该条保留为登记项，不消费。
  3. 范围沿用 `rhythm-*` 前缀（含 v1/v2 别名），不逐条列举。
  4. 单音高 C4（MIDI 60）在 GM 鼓组映射为 Hi Bongo；先用该映射渲染试听，若听感不适合「教节拍」再评估是否重制为 kick/snare 交替（后者另开内容卡，需重制 MIDI/读数/题库）。
- 实施落点（明日）：
  - 613-D `course_instruments.go`：`rhythm-*` → `bank 128 / preset 16`（`courseRhythmPreset` 或新增 `courseRhythmBank`）；测试同步（`TestCourseRhythmRefPrefixGuard` 断言 bank/preset）。
  - 620 装置：`rhythm-*` 断言 `instrument_bank=128`、`instrument_preset=16`；真栈听核。
  - 渲染一版 `rhythm-even` + `rhythm-long-short-v2` 给用户耳听（lead 栈窗）。
  - 不影响节奏/判分/谱面/内容。
- 关联卡：[Q-RHYTHM-DRUM-TIMBRE-1](../cards/todo/2026-12-05-Q-RHYTHM-DRUM-TIMBRE-1.md)（已由问题卡转为实施卡）。
