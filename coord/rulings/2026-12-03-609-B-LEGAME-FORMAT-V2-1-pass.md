# 609-B LEGAME-FORMAT-V2-1 — PASS（lead 裁定，2026-12-03 晚窗）

- 交付：执行侧 `5f872df55` + `48484dc8e` + `d0f198ffd`（worktree `D:/Vit_DAW_wt_legamefmt609b`，分支 `pc-609b-legame-format-v2`，领取基线 `659856e9d`）→ merge **main `507dd4d85`**。
- 范围：`agent/internal/legamedesign/{types,validate,diagnostics}.go` + 测试 + `testdata/format-v2/`（9 新）+ 草案 v2 回改 + run 证据；`compile*.go` 零改动。

## 结论

**PASS（零栈卡，无真栈腿）。**

- lead 在 worktree 复跑：`go build ./...` 0 / `go vet ./internal/legamedesign/...` 0 / `go test ./internal/legamedesign -count=1` ok。
- 合入后 lead 在 main 复跑全量 `go test ./...`：**115 包 ok / 0 fail，exit 0**（HEAD `5a8154db7`；日志 `coord/runs/609-B-LEGAME-FORMAT-V2-1/gates/08-lead-main-go-test-all.log`）。执行侧分支上的全量同为 115 ok。
- 定向 diff 复核（types / diagnostics / validate 三件全读）：与卡「口径」「校验规则表」逐条一致；用户 12-03 晚续裁的 `locks` 五值闭集已并入实现与测试。
- 旧文档回归：13 份 `vit.legame_design.v0` 文档改前/改后诊断逐条一致，唯一差异 = `audition.switchable` 处新增 I-NOTE（`format-v1/design-midi-audition.yaml` 1 条、`design-answer-track.yaml` 1 条）；改前已有 E 的 3 份保持原 E；`expected-plans` 逐字节不变。

## 验收尾项（lead 定，已并入 `d0f198ffd`）

- `kind=set_timing` 的操作里出现 `TimingOperationCommands` 以外的命令 = E-SCHEMA（与反向规则对称，从严）。
- `(*Instrument).ParamValues()`：`instruments[].params` 的带类型读取口（数值 / 字符串 / 别名 / 非法节点四类有单测），供 609-D 消费；线上形态 `map[string]yaml.Node` 不动。

## 卡面勘误

- 卡「验收标准」写 `design-answer-track.yaml` 有 2 处 switchable，实际 1 处（该文件只有 1 个 switchable 块）；不影响结论。

## 边界

- 本卡只做解析与语义校验：弱起窗口换算、`show` 的呈现、`plugin` 路径形态在运行期如何交给内核（`plugin_path`）、`set_timing` 如何变成内核命令，都归 609-C / 609-D / 613。
- 613 实测已暴露一处与格式无关的产品缺口：Juicy SF 3.1.0 没有「音色库文件」参数，装载 sf2 只能靠写插件状态，而内核现无「写插件状态」命令——`instruments[].params` 能切音色号，但不能让它出声。另开内核卡处理，不在本卡范围。

## 后续

- 609-C 已续派同一子代理（分支 `pc-609c-unit2-design-source`，自 main `5a8154db7` 起）。
