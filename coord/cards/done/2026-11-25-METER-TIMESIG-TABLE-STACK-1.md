# 504 METER-TIMESIG-TABLE-STACK-1（M-5）：拍号表 set_time_signature_table 真栈烟测（真栈；装置腿零栈先行）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——用户 2026-11-25 晚窗放行今晚真栈窗；清单 P3 的 M-5 腿。485 已合入 `512b3609`（命令面 + ctest 18/18），真实内核行为未验；现有 `-TimesigSmoke` 只覆盖 375 的单值命令，本卡装置是新的。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 装置腿零栈约 1 小时 + 真栈腿约 0.5 小时 / 依赖 485（已合入）。与 501 共用一次内核与 agent 的重建、同一个真栈窗。
- 目标，分两段：
  1. **装置腿（零栈，子代理）**：新文件 `scripts/timesig_table_smoke.py`（形态照 `scripts/timesig_smoke.py`：内核 ZMQ 命令面直连，不依赖 agent HTTP）+ `scripts/dev_agent_smoke.ps1` 加开关 `-TimesigTableSmoke`（照 `-TimesigSmoke` 段落模式）。断言腿：
     - 三段表 `{1=2/4, 2=3/4, 3=2/4}` 设表 → `music_context.time_signatures` 逐项回读一致（含 `on_bar_line` 全 true）；
     - 幂等：同一张表连设两次，回读不变；
     - fail-closed 反例逐例工程不变（至少：首项非 1、小节号不递减递增违例、分子 0、分母 65、非整数、非整拍起点〔485 E8 先例〕），每例回执写明原因；
     - `save_project` → `open_project` 重开，表逐项一致（持久化往返）；
     - 旧工程缺省：无表字段的工程披露单元素 4/4 表。
     - 装置自检零栈（语法、参数、帮助），不启动内核。
  2. **真栈腿（主管亲跑）**：重建内核（含 11-23 以来全部合入，含 485）→ `dev_agent_smoke.ps1 -StartKernel -TimesigTableSmoke`（配 `-KernelExe` 指运行时二进制）→ 退出码 0。真栈纪律：PC-RUNTIME-STACK 登记 owner；recents 快照强制还原 + 哈希核对；工件按 AGENTS §9（新 run 目录、完整命令、HEAD、退出码、原始日志）。
- 文件域：`scripts/dev_agent_smoke.ps1`（只加开关与调用段）、`scripts/timesig_table_smoke.py`（新）、`coord/runs/METER-TIMESIG-TABLE-STACK-1/`。不改内核与 agent 生产代码。
- 停止条件：装置发现命令在真实内核里的行为与 485 的 ctest 断言不符 → 停下报告，附失败断言与最小复现，不改内核凑通过；栈被占用 → 不抢，报告。
- 通过标准：真栈腿退出码 0 = P3 的 M-5 达成；此后清单 P3 的「谱内换拍号材料只展示」限制解除、502 之外实践二「节奏放大并改变节拍」的启用前提就绪（是否启用仍按清单 §5 第 4 点等 P3 通过）。
- 领取：装置腿 = flash 子代理 `stackdev501`（worktree `D:/Vit_DAW_wt_pc501dev` / 分支 `pc501-devices`，基线 = main `76b4b12c`；与 501 装置同 worktree；2026-11-25 晚派发）；真栈腿 = 主管亲跑（用户已放行今晚真栈窗）。
- 回执：装置腿 = stackdev501 三提交（`33aa27e1`/`efae3eac`/`0a3e375e`），干跑全 0，合入 `f7354909`。真栈腿 = lead 亲跑 `realstack_20261125_1912`：**退出码 0，TT1–TT5 全绿**（三段表逐项回读 on_bar_line 全 true、幂等、六反例 fail-closed 零写入、save→open 往返一致、旧工程缺省单元素 4/4）；内核二进制 grep 亲证含 `set_time_signature_table`（sha256 `b1b71f33…`）；recents 零漂移双证；RESULT.md 在卷。
- 验收：**PASS，M-5 达成**（2026-11-25 晚窗）。清单 P3 解锁（谱内换拍号材料不再限于只展示；实践二「节奏放大并改变节拍」启用前提就绪）。残留进程由 lead 清零（脚本收尾留活为既有行为，非本腿异常）。
