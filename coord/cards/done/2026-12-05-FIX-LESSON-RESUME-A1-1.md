# 2026-12-05 FIX-LESSON-RESUME-A1-1：恢复路径补 A1 + A2 四条答题轨 fail-closed

- 发卡：lead（真栈 620 复现；用户第 2/9 条：s14 编辑器打不开、A 卡“找不到答题轨「答题一」”）
- owner：`exec-answer`（Go：`chat` lesson start + `lessonpreset` + 测试）；主检出，不 commit，lead 验收/真栈
- 验收负责人：lead
- 基线：main `63af6871f`（R2/seed 改动在树，未 commit）

## 现象（620 真栈）

- `lesson/start` 返回 `resumed=true`、current=`s14_form_flat_line`；
- `preset` 回执：`unmuted_track=答题一`、`muted_tracks=答题二/三/鼓`——A2 认为四条答题轨都在；
- 紧接着 `get_project_state`：9 轨只有 答题三+鼓+7 条材料试听，**答题一/二不存在**；
- 下游：s14 编辑器找不到答题轨、A 卡“多次重试仍找不到答题轨「答题一」”、`answer_clip` s14 found=false、s13 answer 409、answer 互斥/seed 测试全部被阻断。

## 根因

1. `lesson/start` 的 **resumed（恢复）路径没有跑 A1 `PresetAnswerArea`**（A1 的逐名补轨被跳过）；
2. A2 `EnterStepPreset` 未复核四条答题轨是否真实存在，按“四条都在”返回成功回执。

## 修法

1. `lesson/start` 无论 fresh 还是 resumed，都在 A2 之前跑 A1 `PresetAnswerArea`（幂等；已存在轨只补静音）；
2. A2 `EnterStepPreset` 前置校验 `AnswerTrackNames` 四条答题轨真实存在；缺任一 → **fail-closed** 返回中文错误 + 回执，不假装成功；
3. 测试：
   - resumed + 缺答题轨 → A1 补出、A2 成功；
   - A1 后仍缺 → A2 fail-closed；
   - fresh 路径、幂等、闭集外轨零触碰；
   - `lesson/start` resumed 回执的 `tracks_added`/`preset` 正确。

## 文件域

- `agent/internal/chat/`（lesson start handler / preset 调用）
- `agent/internal/lessonpreset/`（A1/A2 + 测试）
- 对应 `_test.go`
- 不改：webui、design/document、readings

## 验收

- `go build ./...` 0；相关包 `go test` 0；新增测试全绿。
- 真栈（lead）：620 工程 `lesson/start` resumed → `get_project_state` **11 轨**（含答题一/二）；s14 编辑器可开；`answer_clip` s14 found=true；answer 双向互斥；s17 seed；CDP。
- 回执 ≤20 行：改动文件、测试命令/退出码、真栈步骤、边界。
