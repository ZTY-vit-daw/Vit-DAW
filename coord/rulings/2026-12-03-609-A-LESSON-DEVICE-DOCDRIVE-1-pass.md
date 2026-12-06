# 609-A LESSON-DEVICE-DOCDRIVE-1 — PASS（lead 裁定，2026-12-03 晚窗）

- 交付：执行侧 `b2db4cf21`（worktree `D:/Vit_DAW_wt_lessondev609a`，分支 `pc-609a-lesson-device-docdrive`，基线 `920b97a8c`）→ merge **main `bba2b28e5`**。
- 范围：只改测试装置（`scripts/lesson_e2_stackwindow.py`、`run_lesson_e2_stackwindow.ps1` 传参面、新自测 `scripts/tests/test_lesson_e2_stackwindow_roster.py`）；产品代码零改动。

## 结论

**PASS（零栈 + 真栈）。**

- 零栈（lead 在 worktree 与合入后的 main 各复跑一次）：`py_compile` 0 / 自测 24 OK / `--help` 0 / 步 id 字面量零命中 / 两脚本 BOM 保持。
- 真栈（lead 亲跑，台账 `609-A 装置文档驱动真栈复跑`）：零 LLM 完整旅程 **ALL GREEN**，driver_exit=0、wrapper_exit=0；10 断言全过；`course_plan.roster_source=engine_state`、21 步、含题步 18；journey 45 行。
- 与改前完整 run 对照（11-30 `LEAD-LISTEN-20261130/s11/run_20261130_193807`，旧脚本）：步序与动作名逐行一致；唯一差异 = S7 点击门的二次 `enter_step/work` 行由 s7 移到 s2——旧脚本把该门写死在 s7，新脚本按引擎披露的 `click_enabled` 触发，引擎配置里 s2–s11 都是 click_enabled，首个走到的是 s2。属预期差异，不是回归。
- 拆栈与还原：agent / kernel 两进程停、7878/5555/5556 空闲；recents / Settings / default_project 与占用前快照哈希一致（`0D8F23AD…` / `72F0F511…` / `2F08B077…`），装置自证 + lead 独立复核。

## 采纳的结构口径

- roster（步序 + 步种）取引擎 `/agent/lesson/state` 的 `steps[]`；实践窗口 / 网格 / form / 答题轨 / 参照键取课程文档；两源皆无或不一致即报错退出，无写死回落。
- 实践一音高 per-form 表与实践三轮廓保留（引擎状态未披露 form / 旋律语义）——S5 设计源化时若在 StepView 披露 form，可再收窄。

## 边界

- 单次真栈 PASS，不等于稳定性结论；装置改动的下一次使用（S5 各卡走查）继续提供重复证据。
- 装置报告面有变化（新增 `course_plan` 段；论文 case 工件/报告键改名 `paper_case*`）——lead 全仓 grep（排除 `coord/runs` 与装置自身）未见其它消费者，无需同步。

## 可清

- worktree `D:/Vit_DAW_wt_lessondev609a` 与分支 `pc-609a-lesson-device-docdrive` 已合入，可按 PROTOCOL §2 流程清理（候用户授权）。
