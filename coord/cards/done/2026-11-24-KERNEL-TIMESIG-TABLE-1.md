# 485 KERNEL-TIMESIG-TABLE-1：内核拍号表命令面（set_time_signature_table）与明细披露（零栈段）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-24 晚窗会话）/ 2026-11-24
- 派发确认：已确认——用户 2026-11-24 晚窗裁定按小节切换拍号的功能要做（[课程设计裁定档](../../decisions/2026-11-23-simulated-lesson-coursedesign.md) §九），对「现在就发 M-1 和 M-4」答复「可以发卡」。依据勘察 [METER-CHANGE-RECON-1](../../runs/METER-CHANGE-RECON-1/REPORT.md) §1、§2、§6（拆卡建议里的 M-1）。
- 验收负责人：GLM 主管决策流（零栈段终审；命令在真实内核进程里的行为归 M-5 真栈烟测）
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5–2 小时（含测试目标冷构建）/ 依赖无；与 486 SCORE-METER-MAP-1 并行，文件域不相交
- 目标：
  1. **新命令 `set_time_signature_table`：整体替换工程拍号表。** 参数 `entries` 是数组，每项 `{start_bar, numerator, denominator}`。约束：非空；`start_bar` 从 1 起、严格递增、首项必须为 1；`numerator`、`denominator` 是 1..64 的 JSON 整数（与 `set_time_signature` 同值域、同严格解析）。**小节号按新表自身换算**：第 k 项的起点拍 = 前面各项「分子 × 4 ÷ 分母」拍之和（四分音符为 1 拍）；最后一项的拍号一直延续到曲末。效果：第 1 小节的拍号点就地改写（与 `set_time_signature` 写索引 0 同路）；其余拍号点，起点与新表重合的就地改写、多出的删除、缺的插入。幂等：同一张表连设两次，状态不变。fail-closed：任一项不合法则不改工程，回执写明原因。风险档、回执形状、UndoManager 用法、`markAsChanged` 与持久化沿 `set_time_signature` 先例。
  2. **披露。** `music_context` 新增 `time_signatures` 数组，每项 `{start_bar, numerator, denominator, on_bar_line}`，按起点排序，`start_bar` 从 1 起。既有字段 `time_signature`、`time_signature_numerator`、`time_signature_denominator`、`time_sig_setting_count` 的含义与取值不变。起点恰好落在小节线上时 `on_bar_line` 为 true；不在小节线上的拍号点（非本命令产生的旧状态）如实给所在小节号并置 false。
  3. **既有行为不变。** `set_time_signature` 仍只写第 1 小节的拍号点；既有测试一个不改、全部保持通过。
  4. **持久化兼容（AGENTS §11）。** 旧工程披露为单元素表；设表→保存→重开，表一致。
  5. **单元测试**（`VitApp/Tests/TimeSignatureTests.cpp` 新增一组，不改既有组）至少覆盖：
     - 设表 {1=2/4, 2=3/4, 3=2/4} → 逐点回读；小节起点：第 2 小节在 2 拍处、第 3 小节在 5 拍处，四小节共 9 拍。
     - 保存→重开，表一致。
     - 幂等：连设两次，拍号点数量与各点数值不变。
     - 三段表替换单段表后，多余拍号点消失。
     - 反例 fail-closed 至少六种，且工程不变：空数组、首项不是 1、小节号不递增、分子 0、分母 65、非整数。
     - 旧工程缺省：单元素 4/4。
- 文件域：`VitApp/Source/Service/TimeSignatureService.{h,cpp}`、`VitApp/Source/Service/CommandDispatcher.{h,cpp}`、`VitApp/Tests/TimeSignatureTests.cpp`；`VitApp/Tests/CMakeLists.txt` 仅当必须。`VitHeadlessService.cpp` 不动（新建工程不带表）；`agent/` 不动（归 M-2）。工件写 `coord/runs/KERNEL-TIMESIG-TABLE-1/`。构建目录用 `VitApp/Tests/build-485`，不得提交。
- 并行与资源：零栈——不启动 VitApp / Godot / agent 进程，只跑 ctest；独立 worktree；与 486（`agent/webui/`）并行。引擎源码用主检出路径（`-DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine`，沿 470 先例，见 `coord/runs/VST3-PROGRAM-LIST-1/REPORT.md` 40–44 行），不在 worktree 里建链接；若确需建 junction 或符号链接，回执写明路径。
- 验收标准（主管复跑，命令在 worktree 根目录执行）：
  1. `cmake -S VitApp/Tests -B VitApp/Tests/build-485 -G "Visual Studio 18 2026" -DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine` → exit 0
  2. `cmake --build VitApp/Tests/build-485 --target VitTimeSignatureTests --config Release` → exit 0
  3. 在 `VitApp/Tests/build-485` 下 `ctest -C Release -R VitTimeSignatureTests` → exit 0；测试程序自身的输出存进 `coord/runs/KERNEL-TIMESIG-TABLE-1/`，其中新增组全部 PASS、既有组不回退
  4. 在同一目录 `ctest -C Release` 全量 → exit 0（既有测试不回退；数目以实际为准）
  5. 回执不超过 15 行：diff 文件清单、上面四条命令与退出码、边界声明「零栈；命令在真实内核进程里的行为未验，归 M-5」
- 停止条件：引擎 `insertTimeSig` / `removeTimeSig` 在测试里的行为与「小节号按新表自身换算」的预期不符 → 停下报告并附最小复现，不改成绕路实现；必须改 `VitHeadlessService.cpp` 或 `agent/` 才能完成 → 停下报告；既有测试必须改动才能通过 → 停下报告，写明是哪条、为什么；configure 因缺依赖失败（JUCE 等）→ 停下报告缺什么，不要自行建链接绕过。
- 领取：2026-11-24 晚窗 / 领取时本地 main 见领取提交（origin 未同步，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `kerneltimesig485` / 分支 `pc485-timestable` / worktree `D:/Vit_DAW_wt_pc485`（基线 = 本卡的领取提交）
- 回执：（执行侧 `kerneltimesig485`，两轮）R1 `a2dd76ff`：`set_time_signature_table` + `music_context.time_signatures` + 测试组 E（E1–E7），并如实登记「非整拍表会被引擎吸附到整拍」未测。R2 `0c420622`：非整拍起点整表拒绝（E8 反例与正例）；解析改用局部向量，失败路径不触碰输出参数，头注释成立。ctest 定向 1/1、全量 18/18、主程序构建均 exit 0。零栈。
- 验收：**PASS，合入 main `512b3609`**（2026-11-24 晚窗）。主管复核：读服务层与分发层 diff；亲核引擎 `insertTimeSig`（按最近整拍定位；同起点返回既有点）与 `removeTimeSig`（索引 0 不删）；复跑 ctest 1/1 与 18/18（两轮各一次）；补跑卡面漏掉的主程序构建（`VitApp/build-485`，两轮均 exit 0）。R1 后主管续任两点（非整拍 fail-closed、注释与行为一致）已落地。真实内核进程里的行为未验，归 M-5。
