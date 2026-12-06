# 599 LESSON-P3-WORDING-1 验收裁定

- 日期：2026-12-02
- 卡：[599](../cards/done/2026-12-02-599-LESSON-P3-WORDING-1.md)
- 执行：`lessonhyg599`；分支 `pc-repair-lessonhyg599`；基线 `610d5972e`
- 合入：main `db1c05c24`（claim）/ `062abb997`（fix）/ `47f9e9d4e`（done+证据）
- 验收：**PASS**

## 一、改动复核（5 文件，+17/−15，纯文字）

- `lessonrun/engine.go`：第 4 手法 `amplify_meter_change` 拒绝文案 → 「technique amplify_meter_change gated (P3 门：第 4 手法判定器未实现，展前不启用)」。保留 `P3` 字样与 `ErrCodeInvalidInput`；拒绝分支/时序不变。
- `lessonjudge/technique.go`：文件头与 `TODO(P3 门)` 改为「第 4 手法判定器未实现；展后再实现+启用」，并注明 P3/504 M-5 已达成、不再是启用前提。
- `lessonrun/course.go`：P3 门标签改 click 门；删除「未过真栈验收」旧归属；注明 P3 已过、值保留。**`ClickEnabled` 值零改动**（s1/s12 仍 false）。
- 测试：两个 `_test.go` 注释同步；engine 断言加严（保留 P3 语义 + 新增「判定器未实现」），未弱化。

## 二、独立门禁（lead）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **0** |
| `go test ./internal/lessonrun ./internal/lessonjudge -count=1` | **0**（1.257s / 0.188s） |
| `go vet -unsafeptr=false ./internal/lessonrun ./internal/lessonjudge` | **0** |

- 定向第 4 手法拒绝测试仍绿；`ClickEnabled` 值与拒绝行为未变。
- `gofmt -l` 的全仓列表是 `core.autocrlf=true` 环境态（未改动文件同样被列），非本卡门禁；执行侧已在 `gates.log` 注记。

## 三、残余（登记，不阻塞）

- `lessonjudge/phrases.go:122-124` 学生可见文案仍写「要等拍号表功能在真栈验收通过后才开放」；engine 在判定前已拒绝第 4 手法，该 Phrase 仅直调判定可达，正常课程流程不可见。
- `lessonpreset/preset.go:83` 注释、`lessonbank/unit2-s12-display.yaml:18` `meter_note` 同口径未改；均不在本卡文件域。
- 若后续要彻底清掉同口径文案，另开一张「P3 wording residual」小卡（lessonjudge/phrases.go + lessonpreset 注释 + bank 文案），不改行为。
- 本卡关闭；不改 566-A/B、597、598 的口径。
