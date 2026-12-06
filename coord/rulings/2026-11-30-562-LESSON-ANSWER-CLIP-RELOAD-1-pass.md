# 裁定：562 LESSON-ANSWER-CLIP-RELOAD-1 PASS

- 日期：2026-11-30 晚窗；验收人：lead（GLM 主管决策流，ZCode PC）。
- 范围：刷新或重进实践步后，编辑器找不到本题已建的片段（[562](../cards/done/2026-11-29-562-LESSON-ANSWER-CLIP-RELOAD-1.md)）。
- 执行回执：`scoreedit553`（付费 flash-worker），commit `b5b4a59b5`（分支 `pc-553-554-score-canvas-entry`，基线 main `fcb8065ef`）。11 文件。先勘察后落地**乙方案**：新增只读接口 `GET /agent/lesson/answer_clip?project_path&project_uuid&step_id` → `{ok, step_id, answer_track, window, found, clip_id, track_id, start_beats, length_beats, reason?}`；引擎按步的 AnswerTrack + JudgeWindow 从内核轨面找本题片段，`PracticeStep` 进入时查一次；不碰每 3 秒轮询两次的 `/agent/ui/state` 热路径。560 的 uiState 拍匹配保留为回退。
- 测试输入照真实键形状写（夹具头注抄了内核与影子两组真实键集合；mock 的 practice uiState 改回真实形状，实践 e2e 从此走 answer_clip 主路径）。
- 执行侧门禁：`go build`、`go vet` 三包、`go test` 四包、vitest 1385 测、build、五条 e2e 全 0。
- **主管复跑**（`coord/runs/2026-11-30-gate/562.log`，HEAD `b5b4a59b5`）：`go build` 0、`go vet -unsafeptr=false` 四包 0、`go test` 四包 0（chat 157.6s）、vitest 123 文件、build、五条 e2e 全 0。
- 抽审：处理函数只读、`step_id` 必填、只接受实践步；窗口匹配与前端 `clipForWindow` 同口径（有拍长「包含 w0」、无拍长「起点等 w0」，容差 1e-6）；`found=false` 必带 `reason`；拍长取内核拍键（`length_beats`，缺失时 `end_beat − start_beat`），不用秒反推；前端每步只查一次，命中后等目录出现该片段再绑定。

## 真栈验收（lead，产品入口 main `76480cc99`，手测包 A 的副本，实践一第二道）

脚本 `coord/runs/HANDTEST-20261130/practice-561-562-check.cjs`，日志 `final-76480cc99-r2.log`：

- 写入内核 → 刷新页面 → 治理确认选「保存并切换」→ 编辑器仍绑定片段 `1020`，三个音原样，无占位。
- 网络证据：重新进入时恰好一次 `GET /agent/lesson/answer_clip?…&step_id=s14_form_flat_line` → 200 `{found:true, clip_id:"1020", track_id:"1007", start_beats:8, length_beats:8}`。
- 清空 → 写满 8 个四分 → 节奏通过进入音高相位 → 编辑器仍绑定 `1020`、8 个音。

**结论：PASS，合入 main `a6d30bc67`；真栈放行条件满足。**

## 真栈上弄清的一条产品语义（非缺陷）

「写入内核」只把改动写进内核的内存工程，不保存工程文件。刷新页面后若在治理确认里选「**直接切换**」，内核从磁盘重载，没保存过的新建片段会丢（19:33 实测：接口如实返回 `found:false`，编辑器显示「新建片段」占位）。要保住未保存的改动须选「保存并切换」，或刷新前先保存工程。

## 登记

1. 前端 `answerClip` 的在途回执没有按步号校验：若在查询返回前步号就变了（毫秒级窗口），旧步的结果可能覆盖新步的。人工操作触发不了，展后加固。
2. 新接口是回执答案面之一（只返回学生自己的答题片段位置，不含参考答案），548 第二步审计时并入。
