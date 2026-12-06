# 609-A LESSON-DEVICE-DOCDRIVE-1：教学环真栈装置改为状态/文档驱动（消除写死步 ID）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**。授权依据同 609（用户 2026-12-02「legame 架构重排最优先」+ 2026-12-03「开始今天的工作」+ AGENTS §0 决策流自主子代理执行）。零栈。
- 验收负责人：lead（真栈腿由 lead 占栈复跑）。
- 优先级 / 预估 / 依赖：P0 / 中 / 依赖 609 预勘 PASS；是 S5/S6 的回归门前置（583 §6：「测试装置按步编号写死，需在 S5 前改文档驱动，否则 S6 无回归门」）。
- 目标：`scripts/lesson_e2_stackwindow.py` 不再按步编号写死课程结构——步序、步种、实践窗口、答题轨名、「下一步」断言都取自引擎状态或课程文档；对**现有课程**的走查行为不变（同一剧本、同一断言结果）。

## 依据

- `coord/runs/609-LEGAME-S5-PRECON-1/REPORT.md` §5：写死位置全清单（`:131-132,166-197,200-203,920,1004,1056,1247-1318` 及 `:1015,1151,1157,1860,2922-2944,1027-1028,1233-1234,1295-1296,1336-1337,1387-1388,1033,1039,1043,1266-1291,1299-1335,1340-1388,1390-1408,3405`）。
- 引擎状态已披露步表：`agent/internal/lessonrun/types.go:187`（`Steps []StepState`，`/agent/lesson/state`）。

## 做法（lead 定）

1. **结构来源优先级**：引擎 `/agent/lesson/state` 的 `steps[]` → 课程文档 YAML（经绑定 `document_path`）。两者都拿不到 → 明确报错退出，**不回落到写死表**。
2. `ROSTER` / `LLM_KNOWLEDGE_STEPS` / `LLM_DEFAULT_TARGET_STEPS` / `PRACTICE1`（步 id、窗口起点、form）/ 轨名闭集：改为启动时解析一次并缓存；保留「断言真实引擎走这份 roster」的原意——引擎状态与文档不一致时 fail-honest。
3. 「下一步必须是 sX」的绝对 id 断言 → 按 roster 相对序断言。
4. 答案生成器（`P1_RHYTHM` / `P1_PITCH` / `S18_CONTOUR`）：节拍窗口与网格从状态披露（window / answer_grid）推；form / technique 语义若状态未披露，保留 per-form 测试数据表并在代码注释与回执里注明（不算阻塞）。
5. `-StopAfter` / `-StopBeforeClose` / `--llm-target-steps` 的参数语义与退出码不变。

## 文件域

`scripts/lesson_e2_stackwindow.py`；ps1 wrapper `scripts/run_lesson_e2_stackwindow.ps1` 仅在传参确需时；新增自测放 `scripts/tests/`（或同目录 `lesson_e2_stackwindow_roster_test.py`）；`coord/runs/609-A-LESSON-DEVICE-DOCDRIVE-1/`。**不改** agent / VitApp / webui / 课程文档。越域 = 停下上报。

## 验收标准

- 零栈：`python -m py_compile scripts/lesson_e2_stackwindow.py` 0；新增自测（用固定状态夹具 / 文档夹具解析 roster，断言与当前 21 步一致；含「状态与文档不一致→报错」「两者皆无→报错」两例）exit 0；`python scripts/lesson_e2_stackwindow.py --help` exit 0。
- 全仓 grep：脚本内不再出现 `"s\d+[_a-z]*"` 形式的步 id 字面量（保留处仅限 form 语义数据表与注释，须在回执逐处列出及理由）。
- 真栈（**不在本卡执行**，lead 占栈）：同一装置对现有课程完整走查 exit 0，21 步事件序列与改前 run 对照一致。

## 停止条件

- 状态与文档都拿不到结构信息；或改造必须改 agent / webui 才成立 → 停，出取证报告。

## 领取

- 2026-12-03 晚窗 / 基线 = lead 领取提交后的 main HEAD（执行侧回执里写 `git rev-parse HEAD`、`git status --short`、`git diff --stat`）/ owner = flash-worker 子代理（新产线 `lessondev609a`）/ PC / 分支 `pc-609a-lesson-device-docdrive` / worktree `D:/Vit_DAW_wt_lessondev609a`。
- 领取实测（worktree 内）：`git rev-parse HEAD` = `920b97a8cd1ff838774037f9bd7a0db3cfe0ade8`；`git status --short` = 空；`git diff --stat` = 空。

## 回执

-（≤15 行摘要；完整证据见 `coord/runs/609-A-LESSON-DEVICE-DOCDRIVE-1/REPORT.md` 与 01–04 日志）
- 分支/worktree：`pc-609a-lesson-device-docdrive` @ `D:/Vit_DAW_wt_lessondev609a`；领取 HEAD `920b97a8c`（status/diff 均空）。
- 实现 commit：见 `git log`（提交信息含 609-A）；改动 = `scripts/lesson_e2_stackwindow.py` + `scripts/run_lesson_e2_stackwindow.ps1`（传参面）+ 新增 `scripts/tests/test_lesson_e2_stackwindow_roster.py` + 本 run 目录 + 本卡两节。
- 门禁（均 exit 0，日志 01–04）：py_compile 0；自测 24 tests OK 0；`--help` 0；步 id grep 无匹配（门禁模式零命中）。
- 步 id 字面量保留（大写卡位标签/注释，共 4 处）：`:36` docstring「S7」、`:1551` 注释「S7 P3 gate」、`:1558` 断言名 `S7_click_step_enabled`、`:1732` 断言名 `S19_versions_ready`——保留为跨 run 断言对照稳定，非步 id 值。
- 结构来源：roster（步序+步种）取引擎 `/agent/lesson/state` `steps[]`（StepState 仅披露 step_id/kind/state/phase/attempt/result/entered_at，**无**窗口/网格/form/轨名）；窗口/网格/form/answer_track/reference_key/click_enabled 取课程文档 YAML（`--document` 或绑定回执 `document_path`）；两源皆无或 roster 不一致 → fail-honest 报错退出，无写死回落。轨名闭集改取 `/agent/lesson/start` 回执 tracks_added+tracks_skipped，文档 answer_track 须落在其中。
- 答案生成器：实践一节奏由窗口+网格推（逐音符复现改前 8 拍夹具）；实践一音高 per-form 表与实践三轮廓按卡做法 4 保留（form/旋律语义状态未披露）；实践二/三参照键改由文档披露。
- 参数语义：`-StopAfter`（新增 roster 校验）/ `-StopBeforeClose` / `--llm-target-steps`（缺省=文档前三个知识点步，现课程结果不变）退出码不变；ps1 `-LlmTargetSteps` 缺省改空、`-DryRun` 两模式实测 exit 0。
- 装置报告面差异（如实声明）：新增 `course_plan` 段；论文 case 工件/报告键改名 `paper_case*`（含 step_id 回指）；断言名、journey note 动作名、detail 格式不变，引擎事件序列不受影响。
- **端测覆盖边界：零栈已过（四项门禁 + DryRun）；真栈未跑**——完整走查与 21 步事件序列对照由 lead 占栈复跑。
- 无越域、无未完成项。

## 验收

- **零栈腿（lead，2026-12-03 19:0x）PASS**：在 worktree 复跑四门禁——`py_compile` 0 / 自测 `python -I scripts/tests/test_lesson_e2_stackwindow_roster.py` 24 OK / `--help` 0 / 步 id 字面量零命中；两脚本 BOM 保持；读 `resolve_course_plan`（状态优先 → 文档兜底 → 皆无即 Defect；两源 roster 不一致即 Defect；实践步缺文档补充即 Defect）与 `practice1_rhythm_notes`，与卡面做法 1–4 一致。
- **合入 main `bba2b28e5`**（merge of `b2db4cf21`；合入后主检出 py_compile 0、自测 24 OK）。同 552 先例：零栈过后先合入，真栈走查由 lead 从 main 占栈复跑；查出缺陷即开返修。
- **真栈腿（lead 亲跑，2026-12-03 19:11–19:12）PASS**：台账 `609-A 装置文档驱动真栈复跑`；零 LLM 完整旅程 **ALL GREEN**（driver_exit=0、wrapper_exit=0；10 断言全过；`course_plan.roster_source=engine_state`、21 步、含题步 18；journey 45 行；S7 门 `step.click_enabled=True kernel.click=True`）。与改前完整 run（11-30 `LEAD-LISTEN-20261130/s11/run_20261130_193807`）对照：步序与动作名逐行一致，唯一差异 = S7 点击门的二次 `enter_step/work` 行由 s7（旧脚本写死）移到 s2（引擎标记的首个 click_enabled 步；引擎配置 s2–s11 均为 click_enabled，旧位置本身是写死造成的任意选择）。拆栈：两进程停、三端口空闲；recents / Settings / default_project 与占用前快照哈希一致。证据 `coord/runs/609-A-LESSON-DEVICE-DOCDRIVE-1/stack-lead/`（run-new.log、两份 report、before/）。**边界：单次真栈 PASS；本卡只改测试装置，产品代码零改动。**
- 裁定文件：`coord/rulings/2026-12-03-609-A-LESSON-DEVICE-DOCDRIVE-1-pass.md`。
