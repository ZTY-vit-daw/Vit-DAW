# 2026-12-05 FIX-AUDITION-ANSWER-1：答题轨返听纳入全局互斥 + 实践二答题轨预置原型

- 发卡：lead（用户 2026-12-05 14:36 确认「当然要做」「答题卡应有预置片段，现在没有」）
- owner：执行子代理 `exec-answer`（Go/agent 文件域；主检出，不与 webui/内容线重叠；不 commit，lead 验收后提交）
- 验收负责人：lead
- 基线：main `21e2ffb80`（诊断补证后；git status 仅运行时 XML）

## 目标

1. **答题轨返听互斥（P0）**：`POST /agent/legame/audition/answer` 纳入与课程 `play_ref` / legacy `play_material` 同一全局「最后激活者赢」协调，双向：
   - answer 起播前停掉课程/legacy 试听（transport + 状态 + track mute 口径）；
   - 课程/legacy 起播前停掉 answer 返听（不误伤学生作答轨的编辑内容）；
   - 保留 `legameAuditionReturnState` 现有的 stop/status/switch_fx 行为。
2. **实践二答题轨预置原型**：s17 `practice2_technique` 的「答题二」在进入/首次加载时应有教材 P29 原型片段（`exercise2-prototype`，7 音/2 小节），当前为空；设计源 s17 `uses_materials` 已含该材料、桥 `referenceKeyForNode` 已注入 `ReferenceKey`。
   - 预置到 AnswerTrack 的判定窗口/区域；幂等；不覆盖学生已有内容；重进不重复；redo/清空语义明确。
3. **s1 click 同步（一行）**：设计源 s1 改 true（内容线负责 design/document）；`DefaultCourse()` 若仍保留旧路径，s1 `ClickEnabled` 同步 true（只改这一行，不动其他 click 值）；618 设计测试由内容线改。

## 文件域

- `agent/internal/chat/lesson_audition_return.go`、`lesson_audition_course.go`、`lesson_audition_material.go`（互斥状态/停止）
- `agent/internal/lessonrun/course.go`（s1 click 一行）、`engine.go`/answer seed 相关
- 对应 `_test.go`
- 不改：webui、design/document/bank/readings（内容线）、coord 课程内容

## 验收

- 零栈：`go build ./...` 0；相关包 `go test` 0；新增测试覆盖：answer↔course 双向停止、answer stop/status 不回退、seed 幂等/不覆盖/重进不重复。
- 真栈（lead 跑）：620 项目 s13/s14 实践一，先播课程 `contour-free-v2`，再点「试听自己写的」→ 课程停；反向 → answer 停；内核状态/RTLEVEL 证据。
- 真栈（lead 跑）：s17 进入时答题二有 7 音原型（= exercise2-prototype），学生编辑后重进不被覆盖；609-A s17 行/装置不回归。
- 回执 ≤20 行：改动文件、测试命令/退出码、真栈步骤、遗留风险；若发现设计/引擎缺字段（如 s17 seed 声明），停在取证并回执，不擅自扩域。

## 边界

- 答题轨 mute/solo 是学生作答轨语义，不能照搬「材料试听·」轨的静音策略；停止以 transport + 状态为准。
- 619 click 不在本卡；软件乐器/legacy 路径不动。
