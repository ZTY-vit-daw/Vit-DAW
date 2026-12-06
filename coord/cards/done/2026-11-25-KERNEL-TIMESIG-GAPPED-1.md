# 515 KERNEL-TIMESIG-GAPPED-1：拍号表跳段条目的 start_bar 处理缺陷（内核，零栈）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——513 渲染腿 run2 抓到、lead 真栈探针实锤：设跳段表 `{1:2/4, 2:3/4, 4:2/4}`（第 2 项跨 2–3 小节）→ `set_time_signature_table` 回 ok，但 `music_context.time_signatures` 披露第三项 `start_bar:3`（应为 4）。探针证据：`coord/runs/PLAN-REALSTACK-TAX-1/probe_20261125_gapped_table/`（本卡附件，set 回执与披露全文）。485 既有测试（ctest 组 E）与 504 M-5 真栈腿全部只测连段表（1,2,3），跳段未覆盖。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖无。影响面：任何「某拍号段跨多于一个小节」的材料（首例《怀念战友》2/4、3/4、3/4、2/4）的披露与按小节寻址。
- 目标：
  1. **定位**：缺陷在 485 的 `TimeSignatureService`（设表的 拍号点插入定位 或 披露的 beat→bar 换算——两者其一，以测试实锤定谳并写进自述；先写红测试再修）。
  2. **修复**：跳段表设表后 `music_context.time_signatures` 逐项回读与设入完全一致（含 `on_bar_line`）；连段表与既有行为零变化。
  3. **测试**（`VitApp/Tests/TimeSignatureTests.cpp` 新增一组，不改既有组）：跳段表 {1:2/4,2:3/4,4:2/4} 设入→回读逐项一致；更大跳段（如 {1:2/4,2:5/4,5:3/4}）一例；小节起点拍换算（第 2 项起点 2 拍、第 3 项起点 8 拍）。
  4. 内核二进制由主管重建（修复合入后），513 渲染腿重渲 huainian 一条归本卡验收后的主管腿。
- 文件域：`VitApp/Source/Service/TimeSignatureService.{h,cpp}`（及 `CommandDispatcher` 仅当必须）、`VitApp/Tests/TimeSignatureTests.cpp`、`coord/runs/KERNEL-TIMESIG-GAPPED-1/`。引擎源码用主检出路径（485 先例）；构建目录 `VitApp/Tests/build-515` 不得提交。
- 验收标准：configure / build 测试目标 / ctest 定向新组 / ctest 全量（既有 19+ 组不回退）四条 exit 0；红→绿证据在自述；回执 ≤12 行（缺陷定位一行、diff 清单、四命令退出码、边界声明「零栈；真实内核行为候主管重渲腿」）。
- 停止条件：发现缺陷其实在引擎 insertTimeSig 的吸附语义（改引擎才能修）→ 停下报告最小复现与两方案，不改引擎。
- 领取：flash 子代理 `kernaudition510` 线续任（同 worktree）2026-11-25 晚；分支 `pc515-gapfix`。
- 回执：执行侧 `a4954ef1`：缺陷定位=parseTablePayload 起点拍累加把每条目当一小节（跳段第三点落 beat 5=bar 3）；修为按新表网格推进 (startBar_k−startBar_{k-1})×前条拍长；组 F 红 11 败→全绿、组 A–E 零回退、全量 19/19；连段表与 485 逐字节一致。
- 验收：**PASS，合入 main `8639528f`**（2026-11-25 晚窗）。主管复跑 ctest 全量 19/19 一致；内核重建后 513 补渲腿亲证（huainian NON-SILENT 且拍号核对过）。commit subject 尾部截断残迹（5:4?）记录在案不返工。
