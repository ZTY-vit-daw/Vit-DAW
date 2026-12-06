# 533-D5：答题页「试听 1–4 小节」按钮灰色不可点

- 报告：用户手测 2026-11-26 晚（知识点 1 答题页复现）；指派：lead；状态：**已定位+修复（待真栈听感验收）**
- 现象：题目（main 相位）材料区的试听按钮灰、不可交互；同一材料的讲稿卡试听也显示
  「待播放」（是否可播未单独验）
- 假设（按代码形态）：
  1. 题目载荷 `PayloadMaterial.audio_file_path` 缺席（530 只在 teach 载荷解析 wav 映射？
     需 dump E7 回执对比 teach 回执）；
  2. 或 `MaterialAudition` 的 disabled 条件把“有谱例无音频”的材料也禁用；
  3. 或按钮可点但内核 `audition.play_material` 未接（误判为灰）
- 调查（下轮真栈）：
  1. `curl /agent/lesson/enter_step`（main）→ 检查 `payload.materials[].audio_file_path`；
  2. 对比 teach 回执同材料字段；
  3. `assert_disabled` / DOM 属性 + 点击后 `/agent/lesson/audition/play_material` 请求日志
- 验收：答题页试听按钮可点且真实出声（内核音频），无音频材料如实标注而不是灰按钮

## 根因（静态亲核，2026-11-26 23:30）

`agent/webui/src/lesson/questions.tsx` 的 `MaterialAuditionButton` 是 **518 时代的占位禁用按钮**：
`disabled` 硬编码，注释自述「课程材料 ref→wav 映射缝（K-1/D-5）未定——接缝前禁用」。
而 E7 题目载荷其实已带 `audio_file_path`（lessonbank payload.go 530 已映射 WavAudio），
即数据早就通了，只是按钮没接线。

## 修复

- `MaterialAuditionButton`：有 `audio_file_path` → 复用 `MaterialAudition`（真实 audition 端点，
  内核出声）；缺失 → 如实禁用并标「试听未就绪」；保留 `data-lesson-audition-gate` 披露。
- 测试：questions.test 50→51（有路径=真实控件/无路径=未就绪禁用；不再断言旧占位）。
- 真栈听感待验（下一轮开栈时点答题页试听，确认出声与区间）。

## 验收（lead，2026-11-27 19:2x）PASS

- 修复提交 `b7edf8198`（答题页试听按钮接线/置灰语义）。
- 真栈证据：用户 2026-11-27 19:2x 手测新建乐局后点答题页「试听 1–4 小节」，确认**出声**；同窗对话面/轨迹条正常。
- 结论：D5 收口（真栈 + 用户耳朵）。
- 栈账本 19:2x 释放行与 recents/Workspace 还原亲证在案。
