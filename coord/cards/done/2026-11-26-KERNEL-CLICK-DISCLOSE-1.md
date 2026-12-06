# 528 KERNEL-CLICK-DISCLOSE-1：内核 music_context 增 click_track_enabled 披露（525 解堵①，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，早窗会话）/ 2026-11-26
- 派发确认：已确认——525 停止报告实锤（主管亲核锚点）：`get_project_state` 回执无 click 字段，click 态只在 set_click/toggle_click/start_recording 请求回执（TransportAudioService.cpp:247/:1219）；A5「控件显示与内核状态逐项一致」需要只读披露。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P1（W-3 解堵链）/ 零栈约 1 小时 / 无。
- 目标：
  1. `VitApp/Source/Service/CommandDispatcher.cpp` music_context 组装处（~:2240-2263，tempo_bpm 同段）增一行：`click_track_enabled`（读 `edit.clickTrackEnabled`，TransportAudioService.cpp:247 同源 bool）。放 music_context 内（与 tempo_bpm 同居——同为工程运行态；顶层另放一处不必要）。
  2. 测试：内核状态测试增断言——get_project_state 回执 music_context 含 click_track_enabled 两态（先找 music_context 既有断言位置：TimeSignatureTests 或状态快照测试，沿其模式加；若无宿主则新增最小测试文件）。既有 ctest 零回退。
  3. §11 旧记录兼容不适用（回执面非持久化面）；对旧 agent 消费方为 additive 新键，无既义变更。
- 文件域：`VitApp/Source/Service/CommandDispatcher.cpp`（一行）、`VitApp/Tests/`（断言）、`coord/runs/KERNEL-CLICK-DISCLOSE-1/`。禁：内核其他文件、agent/webui 一切。
- 验收标准：ctest 全绿（`ctest -C Release` 全组，含新增断言）+ 主程序构建 exit 0；回执 ≤8 行（行号、断言位置、ctest 计数）。真栈披露断言（经 agent 全链读到）挂 E-2 真栈窗清单，本卡零栈。
- 停止条件：clickTrackEnabled 读取需非平凡线程/设备前提 → 停下报告。
- 领取：flash 子代理 `kernclick528`（510/515 内核命令面产线续任）；worktree `D:/Vit_DAW_wt_pc528` / 分支 `pc528-clickdisc`（基线 main `69976dc9`）。
- 解堵关系：与 529（Go shadow 透传）合入后，525 按原冻结契约重发。

## 回执（kernclick528，2026-11-26）
- 披露行：CommandDispatcher.cpp :2245（music_context 内，tempo_setting_count 后），全文件 diff 仅 1 行，读 edit.clickTrackEnabled 与 TransportAudioService.cpp:247/:1219 同源。
- 断言位置：VitApp/Tests/MusicContextDisclosureTests.cpp（新文件，144 行）——经公开 dispatch("get_project_state") 走真实回执链，music_context 两态断言（默认 false；set_click 同源面写 true 后回执 true）+ tempo_bpm 邻居锚点；宿主勘察：Tests 内原无 music_context 可运行断言宿主（TimeSignatureTests 仅注释提及），按卡面后备分支新增最小测试文件，链接 dispatcher 闭包（排除 headless/Zmq 层）。
- ctest：`ctest -C Release` 全组 20/20 passed（19 组既有零回退，新增 VitMusicContextDisclosureTests 第 16 项）；红→绿对照：撤披露行 5 处断言红、恢复后绿。
- 主程序构建：VitApp target exit 0（VitApp.exe 产出）。
- 提交：pc528-clickdisc @ 8631b2e9（仅 git add 三个具体文件，+253 行；未 push origin）。
- 工件：D:/Vit_DAW/coord/runs/KERNEL-CLICK-DISCLOSE-1/（baseline.txt / PROGRESS.md / ctest_full_green.txt / ctest_red_probe.txt / build_vitapp_log.txt）。
- 事故记录：红探针 sed -i 曾把 CommandDispatcher.cpp 行尾改 LF（无 BOM+中文注释 MSVC cp936 解析异常报 C2653），已恢复 CRLF 并实证；该文件禁用 sed -i 直改。
- 停止条件未触发；真栈「经 agent 全链读到 click_track_enabled」按卡面挂 E-2 真栈窗清单，本卡零栈。

## 验收（主管，2026-11-26 早窗）

**PASS，合入 main `e20d5fd4`**。内核 diff 亲审=单行披露（与 set_click 回执同源 bool）；CMakeLists +108=新测试 target 的 dispatcher 闭包源清单（匿名命名空间测试所需，合理）；主管复跑 ctest 20/20 全过；红探针锚定采纳。**525 解堵双卡凑齐（528+529），已按原契约重发**（beatpad525 续任）。
