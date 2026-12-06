# 532 LESSON-E2-STACKWINDOW-1（E-2 真栈集中腿）：展演内容测试跑通（需用户在场）
- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-26
- 派发确认：主管裁定——课程线零栈面基本收口（524/525/526/527/528/529+530 在飞），真栈集中腿是展演线冲刺「展演内容测试跑通」的最后一公里；503 拆卡 E-2；gate 2026-11-25 排序 D-5+E-2 需用户在场。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：**P0（展演线最高优先）** / 真栈窗约 2–3 小时 / 依赖：527 真栈腿 PASS（跑通后并入本窗复验或直接引用）、530 合入（teach 材料链）、**用户在场**。
- 触发条件：用户说开真栈窗/晚间开工并确认在场。
- 窗口内容（lead 亲跑装置+用户耳朵/手测，逐项断言+工件）：
  1. **A4/A5 断言**：关 agent 窗口声音不变（内核 click/试听不随 webui 关闭停）；BeatPad 控件↔内核状态逐项一致（528 披露经 agent 全链读 click_track_enabled+time_signatures——525 的 E-2 断言清单兑现）。
  2. **S7 拍点出声**：内核 click 真出声用户耳听（题型「听且同时出节拍器拍点」链路；P3 已过）。
  3. **试听出声**：材料试听（K-1 命令链）真出声用户耳听；teach 材料卡（530）谱面+试听完整形态 Q1 现场核对。
  4. **成曲音色听感**（D-5 联动）：527 双版 A/B 用户试听——版本 B=EP 1 终审或按备选序换选（换选=D-5 裁定点）；偏好记录端到端（E8→E13）。
  5. **分账**：A14 软评议用量行（517 装配后生产首次真实走通；如有评议轮）。
  6. **A3 断言**：试听前后 get_project_state 轨/clip 一致（工程零污染）。
  7. **展演内容试跑**：模拟课旅程在真实栈上走一遍关键段（开局→S1 出题→答错链→实践步→成曲两版→收局），记录断点与缺陷（这就是「展演内容测试跑通」本体）。
- 装置：复用 stackdev501/513/527 装置族+必要扩展；442 lease/recents/351 纪律照旧；RunRoot 新目录。
- 文件域：待窗口执行后按缺口拆卡（本卡=窗口组织卡，预期产出=缺陷清单+验收记录，不是实现卡）。
- 验收标准：窗口结束出报告（逐项 PASS/FAIL/登记卡）；用户听感结论落卷。
- 停止条件：栈健康但链路断 → 按缺陷拆卡不强凑；用户时间不够 → 分窗续。
- 领取：lead 亲跑（用户在场触发）；不派执行子代理。
- 领取（lead / 2026-11-26 18:35 +0800）：主检出 main `1529db32`；装置 `scripts/run_lesson_e2_stackwindow.ps1` + `scripts/lesson_e2_stackwindow.py`（527 装置族兄弟，527 装置未改）；栈租约=PC-RUNTIME-STACK.md 顶部 532 行；分两段执行——**自动段**（零 LLM，kernel+agent，本窗）与**用户段**（UI/耳朵：A4 关窗声音不变、S7/试听出声、EP1 A/B 听感，另窗）。

## 自动段回执（2026-11-26 18:36–18:58，lead 亲跑）

- **结果：ALL GREEN**（`coord/runs/LESSON-E2-STACKWINDOW-1/run_20261126_185739/`，driver exit 0；stack_report outcome=finished，recents+Workspace 两文件哈希还原亲证，端口全零）。断言 8 项全过：A0 空视图 → A1 四轨预置 → A5 set_click/set_tempo 三面一致（receipt+agent music_context=529+kernel music_context=528）→ S7 click 步 click_enabled+内核 click 开 → A3 试听只读（play/status/stop 200，轨/clip 投影逐字节相等）→ S19 双版 ready（a peak 3744/rms 470，b peak 1064/rms 161，sha 互异）→ s20 保存门 + 摘要 18/18 行 completed → A6 台账零残留。
- **旅程证据**：45 条 journey 事件覆盖 s0→s20 全 21 步；s1 答错链= hint→highlight(window)→等价题答对 `passed_after_hint`；实践一四形态两步作答（rhythm→pitch）全过；实践二加花 node_done；实践三《三十里铺》参照节奏 22 音 + 音高步通过，**论文案例工件**=`s18_student_answer.mid` + `s18_student_answer.json`（run 目录）。
- **本窗挖出并修复的五个真栈缺口**（均生产接线缺口，非装置缺陷；每处带零栈回归锚）：
  1. 生产语料只读 483 单卷 → 519 题库 27 项三验拒绝（`bank_not_ready`）：505 v2 卷只存在于 lessonbank testdata、烈士墓前卷未入缺省列表 → 生产卷落位 `lessonbank/unit2-core-materials.readings.yaml` + 多卷装配（`lessonDefaultCorpusRels`）。
  2. D-4 题目绑定从未接线 → `bank_integrity`（11 步"题目绑定未配置"）：题库自描述派生（`lessonbank.DeriveStepBindings`，主用题=带 `equivalent_question` 的题）+ s3 主用题补等价链（术语题）。
  3. VSP state 面丢 `music_context` → BeatPad 读回三面不一致（agent 侧 None）：`VspKernelReference.cpp` compact snapshot 携带 + **哈希排除**（click/tempo 翻转不得顶 project_revision）。
  4. VSP 不支持 `audition.play/stop/status_material` → 试听 409：补三条 canonical 映射 + 只读清单。
  5. 答题 clip 非 0 拍起时读缝按 clip 局部拍过滤 → s14 实践提交"空片段"：内核 `clips[].start_beat` 新增披露 + `lessonrender` 读缝回加 clip 起始拍（带回归测试）。
  6. 附带：E9 保存门未注入 → close 恒 `save_failed`：补 `lessonProjectSaver` 薄适配（内核 `save_project`，失败如实上抛）。
- **边界（不得计入本卡已完成）**：用户段（A4 关 agent 窗口声音不变、S7/试听/EP1 A/B 耳朵听感、webui DOM 面 A5）未跑；本段只证状态链与离线渲染出声，不证设备出声。
- **验证**：`go build ./...` exit 0；`go test ./internal/chat ./internal/lessonbank ./internal/lessonrun ./internal/lessonrender` 全绿；真栈 run 全绿。

## 用户段第一轮（2026-11-26 19:30，用户手测 VitShell）

- 用户报告：教学面板在 Vit 主窗；完整课程内容在；**除音频试听外按钮全部不可交互**；五线谱等可视化控件未出现。
- **根因（CDP 直读实锤）**：`LessonPanel` 的 `identity` 对象字面量每帧新建 → s19 versions 相位 status effect 每帧重跑 → 8 秒 **742 次** `/agent/lesson/versions/status`，React 主线程被拖死。修复=按字段 `useMemo`；回归测试 + 真栈复测（4 次调用，按钮全可用）；快照谱面已在真栈证渲染。
- 取证与边界：`coord/runs/LESSON-E2-STACKWINDOW-1/UI-PROBE/REPORT.md`。
- 新登记缺口：practice 回顾态编辑器目标未绑定（回顾无预置 → 显示"待绑定"，未显示快照谱面）；知识步主用题均为听辨选择（主流程无谱面，属绑定的设计口径）。

## 用户段第二轮（2026-11-26 20:03 用户手测）

- 用户点击「我偏好版本 A」**已生效**并推进到 closing（21/21），说明第一轮死循环修复奏效；随后回看各步暴露 review 模式缺陷。
- 修复：①review 模式动作按钮（continue/next-step/生成/偏好/收局）全部禁用；②practice review 渲染该步快照谱面（只读）；③重进同步时 versions/status 重拉（`entryNonce`）。回归：vitest 34/34 + e2e 13 章 PASS。
- 新登记：practice 工作态空轨缺「新建片段」桥（真学生从零会卡住；今晚手测工程已预置空 clip 绕过）；knowledge review 无讲解面；StepNav 横向布局待美化（P3）。
- 取证：`coord/runs/LESSON-E2-STACKWINDOW-1/UI-PROBE/REPORT.md` 第二轮。

## 用户段第三轮（2026-11-26 21:05 起）：实践编辑器致命缺口修复

- 用户澄清手测=从零体验整课；此前给的是定点/已完成工程（只能回看）——沟通与对象选择失误，已改为「新建工程→进课→从开场走」。
- **真栈缺口**：①练习步空答题轨没有「新建片段」；②ScoreWorkbenchPanel 从未收到 `target` → 编辑器永远显示"尚未装载"（即使轨上有 clip 也编辑不了）。
- 修复：新建片段走 `insert_midi_clip` 命令面（窗口取预置 loop_region，缺省按题型）+ `target/targetValid` 透传。
- 真栈验证 PASS：新建片段 invoke 200 → 编辑器「已从内核装载（4/4 @ 88bpm，clip 8 拍）与内核一致」，零 console 错误。
- 证据：`coord/runs/LESSON-E2-STACKWINDOW-1/UI-PROBE/REPORT.md` 第三轮 + `new-clip.json`/`editor-bind.json`。
