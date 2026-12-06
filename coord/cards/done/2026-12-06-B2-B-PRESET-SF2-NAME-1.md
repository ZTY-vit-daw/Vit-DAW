# 2026-12-06 B2-B FIX-PRESET-SF2-NAME-1：SF2 程序名一致 + 禁止 GM 编号猜测

- 发卡：lead（用户 2026-12-06 17:2x：violin 请求 load 回执显示 Brush，current 显示 Violin；模型按 GM 40 猜）
- owner：`exec-sf2name1206`
- 基线：main `cea49e493`；worktree `D:/Vit_DAW_wt_lessonwire3` / branch `pc-sf2-name-1206`

## 根因

- 1059 当前 bank 128（808）时，`plugin_list_programs` 返回的是 **当前 bank 的鼓组表**（index 40 = Brush）；`preset.list query:"Violin"` 把这个表当通用程序表。
- 模型按 GM 编号猜 bank 0/program 40 = Violin，调用 `preset.load`；load 在写完后用**切换前**的 bank 128 表解析名字 → 显示 Brush。
- `preset.current` 用参数面回读 + 名称表 → 显示 Violin；同一个 0/40 两个名字，导致模型怀疑/undo。

## 目标

1. **bank 语义显式**：`preset.list` 每行带 `bank`；bank 0 的 GM 名单来自参数面 `get_plugin_parameters` 的程序标签（index 40 = Violin），bank 128 鼓组来自已登记表/内核列表；不要用“当前 bank 的程序表”冒充全表。
2. **load/current 名称同源**：`preset.load` 在 bank+preset 写入后，用**写入后的 bank**对应表解析名字；`preset.current` 用同一函数/表；两者对同一地址必须同名。
3. **禁止 GM 猜测**：`preset.load` 必须带 `preset_name`，或 bank/preset 来自 `preset.list` 行证据；带 `preset_name` 时先 resolve 到地址并校验；不允许只凭 GM 编号写一个未在行里出现的地址。
4. **fail-honest**：名字解析不到/两表冲突 → 不声称成功；回执披露 `name_source` 与 `bank`；不把 Brush 写成 Violin。
5. **回归**：808/909 128/25、Power 128/16、钢琴 0/2 仍可 list/load/current；Surge `.fxp` 路径不变。

## 文件域

- `agent/internal/harness/preset_wire.go` + `preset_wire_test.go`
- 可能：`agent/internal/chat/course_instruments.go` 复用常量（只读）
- 不改 kernel/webui/chat/free-state/design.v2/installer。

## 验收

- Go build/test 0。
- 单测：
  - 808 轨上 `preset.list query:"Violin"` 返回 bank 0/preset 40 Violin（不是 Brush），并带 bank；
  - `preset.load {preset_name:"Violin"}` → 0/40，回执 name=Violin，`preset.current` 同名；
  - `preset.load {bank:0,preset:40}` 无 preset_name 但有行证据 → 允许；无行证据 → 拒绝；
  - 808/909、Power、钢琴 0/2 回归；Surge 回归；
  - 名字表不可用 → degrade，不编造。
- 真栈（lead/用户）：s8 试听轨（MIDI）换 violin 成功且回执名一致；808 仍可用。
- 回执 ≤15 行；证据 `coord/runs/B2-B-PRESET-SF2-NAME-1/`。

## 停止条件

- 参数面程序标签不可用/与 `plugin_list_programs` 无法对齐 → 停，带证据。
- 需要改 kernel C++ 或 webui → 越界，停。

## 执行回执（2026-12-06）

- 分支 `pc-sf2-name-1206`，HEAD `b323e0181`（3 个 commit，均含卡号）；main merge `7f6d5eb01`。
- bank 显式：`preset.list` 行带 `bank`/`name_source`；bank 0 用 GM Level 1 表（0/40 Violin、0/2 Electric Grand Piano），bank 128 用课程登记鼓组 + 内核表属于 128 时的鼓组行；不再用当前 bank 表冒充全表。
- 同名：`preset.load` 写后按写入后 bank 的同一 catalog 取名；`preset.current` 同函数/表；回执 `name/name_source/name_verified`；同一地址同名。
- 禁猜：无 `preset_name` 时必须显式 bank，且地址须出现在本会话 `preset.list` 返回行，否则 `sf2_address_not_listed`/`sf2_requires_bank` 零写入；`preset_name` 先 resolve 并校验。
- fail-honest：名字解析不到 → `sf2_program_name_unresolved`；两表冲突 → `sf2_name_conflict`；内核表不可读 → degrade 不编造。
- 重要偏离（需知）：参数面 `Program` 标签是按**当前 bank** 实时生成的（bank 128 时 index 40 会是 Brush），故 bank 0 名改用仓库 reviewed GM Level 1 表，`name_source=gm_standard_table`；若真栈证明标签不随 bank 变，只需改取表处。
- 门禁：`go build ./...` 0；`go test ./...` 0；7 个卡验收用例绿；baseline-red 复现旧 Brush 病。
- 待真栈：s8 试听轨换 violin 回执名一致；808 回归。
- 证据：`coord/runs/B2-B-PRESET-SF2-NAME-1/`。

## 决策验收（lead，2026-12-06 晚）

- 用户 2026-12-06 手测通过（原话「换音色已经手测」），并裁定 HEAD `9cfc8964f` 为展演线完成版、可以冻结；据此验收通过，卡转 done。
- lead 在该提交复跑零栈门禁：`go build ./...` 0；`go test ./...` 117 包 ok / 0 FAIL；webui `tsc --noEmit` 0、vitest 152 文件 / 1679 测试 0。
- 边界：真栈证据 = 用户手测，未留 run 工件；回执里列的其余真栈细项未逐条单独复验，随冻结裁定收口。运行件重建后的包上回归见 PKG-1.2-EXHIBITION-FREEZE-1。
