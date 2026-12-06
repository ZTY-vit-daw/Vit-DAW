# 2026-12-05 FIX-PRACTICE-AUDITION-ADVANCE-1：实践提交/切步停试听 + click 不常驻

- 发卡：lead（用户 2026-12-05 16:2x 手测：实践试听后点提交自动推进，试听循环/未播完就推进/推进后不停且找不到停止；实践二播放后节拍器常驻）
- owner：`exec-answer`（Go：chat 切步/提交停试听 + click）+ `exec-webui`（UI 停止入口/切步停）——文件域分开，不 commit
- 验收：lead；基线 main `bbb4bb656`

## 现象

1. 实践步「自己写的」试听（answer 返听，`Loop: true`）播放中，点提交 → 通过/相位推进/自动下一题；answer 试听**不停止**，循环继续；下一题 UI 没有停止入口；有时没播完就推进；有时推进后仍在响。
2. 实践二播放后节拍器常驻打开（step.click_enabled=true；切步/试听不改变 click）。

## 根因

- `LessonPanel` 的 `submitPractice`/`continueStep`/`gotoNextStep`/`enterStep` 只切 StepView，**不调用 audition stop**；answer 返听在 `lesson_audition_return.go:242` 是 `Loop: true`，停表只在 `/agent/legame/audition/stop`，切步后旧 UI 不再有该按钮。
- click 由 A2 `EnterStepPreset` 按新步 `click_enabled` 设置；实践步 s13-s18 均 true，s19/s20 false；试听启停不碰 click，所以用户感到「常驻」。

## 修法

1. **切步全局停试听**：`enter_step`/`submit_practice`/`continue`（或 webui 的 `enterStep`/`submitPractice`/`continueStep` 封装）在进入新步前调用 answer stop + course/material stop（幂等）；answer 状态翻 stopped、transport 停、loop clear。
2. **UI 停止入口**：当前步的 answer 试听播放中必须有可点的停止（与「听听我写的」同控件），切步后旧试听不再残留。
3. **click 口径**（需按用户裁定，先做安全默认）：answer/course 试听开始 → 关 click；试听 stop/被接管 → 恢复该步 `click_enabled`；切步由 A2 按新步设置。禁止「试听后 click 常驻」。
4. 测试：answer 播放中 `submit_practice`/`continue`/`enter_step` → answer stopped、loop cleared；切步后旧 UI 无残留；click 试听关/停恢复；零栈 + 真栈 620。

## 文件域

- Go：`agent/internal/chat/lesson_audition_*.go`、`lessonrun/engine.go`（切步/提交）、`server.go` 路由/装配、对应测试。
- WebUI：`agent/webui/src/lesson/LessonPanel.tsx`、`steps.tsx`（停止控件/切步调用）、测试。
- 不改：design/document/readings（内容线）、评测契约。

## 验收

- `go build ./...` 0；相关包 test 0；webui test/build 0。
- 真栈（lead）：620 实践一/二，answer 播放中提交 → 停、切步无残留；点击停止有效；click 不再常驻；609-A 不回归。
- 回执 ≤20 行。
