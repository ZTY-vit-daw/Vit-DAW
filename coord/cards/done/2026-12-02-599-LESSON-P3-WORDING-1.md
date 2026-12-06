# 599 LESSON-P3-WORDING-1：第 4 手法拒绝理由改为「判定器未实现」，去掉过时的「拍号表真栈未过」

- 发卡：lead（2026-12-02，全面修补轮）
- 依据：[591 审计](../runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md) #13；用户 2026-12-02 20:3x 授权「不需要拍板就可以继续修的任务直接新派」。
- 派发确认：已确认（同上授权）。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P2 / 0.5 小时 / 无。
- owner：`lessonhyg599`（新线；worktree `D:/Vit_DAW_wt_lessonhyg599`，分支 `pc-repair-lessonhyg599`）。

## 背景

P3 已达成（504 M-5 真栈 PASS，`POOL-INDEX` 有记录），但 `lessonrun/engine.go` 对第 4 手法 `amplify_meter_change` 的拒绝文案仍写「拍号表真栈验收未过（清单 §5-4）」；`lessonjudge/technique.go` 的 TODO 与 `lessonrun/course.go` 的注释也用旧口径。真实原因是**第 4 手法判定器未实现、展前不启用**，不是拍号表未验收。

## 目标

1. `lessonrun/engine.go` 的拒绝文案改为准确理由（保留 `P3` 字样与 `ErrCodeInvalidInput`，例如「technique amplify_meter_change gated (P3 门：第 4 手法判定器未实现，展前不启用)」）；**拒绝行为不变**。
2. `lessonjudge/technique.go` 的 `TODO(P3 门)` 注释改为「第 4 手法判定器未实现；展后再实现+启用」，不再写「等拍号表真栈验收」。
3. `lessonrun/course.go` 中与第 4 手法/P3 相关的过时注释同步；**不改 `ClickEnabled` 行为**（s1/s12 的 click 门是另一回事，若注释混用只修文字、不动值）。
4. 若既有测试断言旧文案，改为等价新断言（至少保留 `P3` 与 `ErrCodeInvalidInput` 语义），不弱化。

## 文件域

- `agent/internal/lessonrun/engine.go`
- `agent/internal/lessonrun/course.go`（仅注释）
- `agent/internal/lessonjudge/technique.go`（仅注释）
- 对应 `_test.go`（如断言旧文案）

不改行为、不改内核、不改 `lessonjudge` 的判定逻辑。

## 自动门

- `go build ./...`
- `go test ./internal/lessonrun ./internal/lessonjudge -count=1`
- `go vet -unsafeptr=false ./internal/lessonrun ./internal/lessonjudge`
- 定向：第 4 手法仍被拒（既有 `Test...P3` 保持绿），错误码仍 `ErrCodeInvalidInput`。

## 停止条件

- 需要启用第 4 手法或改判定逻辑；改文案导致学生可见错误码变化；既有测试必须弱化才过。

## 端测边界

零栈 Go 单测；无真栈面。

## 领取 / 回执 / 验收

- 领取：2026-12-02 20:31 +0800 / 基线 `610d5972e` / owner `lessonhyg599`（DSH 子代理，PC）/ 分支 `pc-repair-lessonhyg599` / worktree `D:/Vit_DAW_wt_lessonhyg599` / 领取提交 `017a06e1a`（协调面由 lead 序列化推送，子代理不推 main）。
- 回执：实现 commit `001e9f413`。
  - 改动：`engine.go` 拒绝文案→「technique amplify_meter_change gated (P3 门：第 4 手法判定器未实现，展前不启用)」（保留 `P3` 与 `ErrCodeInvalidInput`，拒绝行为不变）；`technique.go` TODO/文件头、`course.go` P3→click 门注释同步（**`ClickEnabled` 值未动**）；两个 `_test.go` 注释同步，engine 测试断言加严（保留 P3 + 新增「判定器未实现」，不弱化）。
  - 命令 exit code：`go build ./...`=0；`go test ./internal/lessonrun ./internal/lessonjudge -count=1`=0；`go vet -unsafeptr=false` 两包=0；定向两测=0；`git diff --check`=0。
  - 端测边界：零栈 Go 单测；无真栈面、未改内核/判定逻辑。
  - 域外同口径未改（锚点交 lead 定扩域/另卡）：`lessonjudge/phrases.go:122-124`、`lessonpreset/preset.go:83`、`lessonbank/unit2-s12-display.yaml:18`。
  - 证据：`coord/runs/599-LESSON-P3-WORDING-1/{RESULT.md,gates.log,code.diff}`。
- 验收：**PASS**（lead，2026-12-02）。裁定见 [2026-12-02-599-LESSON-P3-WORDING-1-pass.md](../../rulings/2026-12-02-599-LESSON-P3-WORDING-1-pass.md)。
- lead 独立门禁：`go build ./...` 0；`go test ./internal/lessonrun ./internal/lessonjudge -count=1` 0（1.257s / 0.188s）；`go vet -unsafeptr=false` 两包 0。
- 合入：claim `db1c05c24` / fix `062abb997` / done+证据 `47f9e9d4e`（main）。
- 残余（登记不阻塞）：`lessonjudge/phrases.go:122-124` 同口径文案仅直调判定可达；`lessonpreset/preset.go:83` 注释、`lessonbank/unit2-s12-display.yaml:18` meter_note 未改；若要彻底清理另开 residual 小卡。
