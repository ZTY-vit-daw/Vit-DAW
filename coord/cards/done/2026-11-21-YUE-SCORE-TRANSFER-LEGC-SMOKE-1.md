# YUE-SCORE-TRANSFER-LEGC-SMOKE-1：440 腿C 真栈驱动脚本（两段式端到端）

- 池序 454；P1；PC；发卡=lead（2026-11-21 晨会）；派发确认=free 车道授权；验收负责人=lead（真栈跑腿+用户听核归 lead/用户，不在本执行轮）。

## 背景

440 腿A+B 已合入 main（两段式 instrumental：pass1 生成→Go 谱迁移→pass2 固定谱重渲染）。腿C=真栈端到端 1 次生成（预算 1–2 次）+用户人耳判零人声。现有 `scripts/run_yue_wire_smoke.ps1`+`yue_wire_smoke.py` 是 372 装置（ebfee427 后未更新），断言体不认识两段式——**不改造它**，新增专用腿C驱动。

## 目标（零栈：脚本+假引擎干跑；真栈跑腿留 lead）

1. 新脚本 `scripts/run_yue_transfer_smoke.ps1` + 断言体 `scripts/yue_transfer_smoke.py`，**按 run_yue_wire_smoke.ps1 的既有模式**（六步栈协议前置、agent 自带引擎托管不预启、teardown 安全网、工件契约、-LeaseOwner/-LeaseCard/-ForensicsOwner 传参面按 442 契约、berth 三件套快照还原纪律）。允许直接复用/抽取 wire smoke 的公共函数（复制优于过早抽象，不反向修改 wire smoke）。
2. 断言面（腿C口径）：
   - W0-W2：provider 注册/内核 fixture/gen.jobs.start（instrumental=True，1 次生成）非阻塞；
   - W3 **两段式收据**：job 记录含 two_stage（双 job id、vocal/ins 守恒表、final_version_source=pass2）；pass1 工件留盘（abc/replay）；
   - W4 **迁移谱断言**：pass2 请求的 abc=迁移谱（vocal 音符数 0、ins 音符数=守恒表值）；
   - W5 **产物**：最终 WAV 落 run 工件+复制到 `LISTENING/` 子目录（供用户人耳）；时长比例窗 [0.6,1.5] 沿用 381-C8 口径；
   - W6 披露面：S6 文案含 two-stage/double cost/structural（grep 收据字段即可，不重复 440 单测）。
3. 概率运行协议（AGENTS §8，写进脚本头注释，执行前声明）：runs=1（预算 2）；失败分类=legT0..legT6 各腿名+env_failure（端口/引擎不可达/内核 agent 启动失败）+概率类 pass1 生成的 abc 偏离 native dialect→invalid generated abc（372 §8 legW8 同族，如实记录不重跑）；止损=同型失败两次→停，保工件上报。
4. 假引擎干跑单测：参照 genapi 既有假引擎测试模式，证明断言体逻辑可跑通（done/守恒/W4 各一正例+至少两负例：缺 two_stage、守恒不闭合）。

## 约束与验收

- 文件域：`scripts/run_yue_transfer_smoke.ps1`、`scripts/yue_transfer_smoke.py`（新文件）+`coord/runs/YUE-SCORE-TRANSFER-LEGC-SMOKE-1/`。**不改** wire smoke 既有两文件、不改 agent/go 代码、不占真栈。
- 验收：`python -m py_compile` 两文件过；假引擎干跑 exit 0；ps1 `-WhatIfCache` 级语法自检（或 PowerShell Parser 校验）通过；§12 纪律；回执≤15 行。
- 停止条件：复用 wire smoke 模式时发现其内部函数不可抽取（强耦合）→ 改为独立实现并如实登记差异，不停卡。

## 证据索引

- 440 卡+回执：`coord/cards/done/2026-11-20-YUE-INSTRUMENTAL-SCORE-TRANSFER-1.md`；裁定 `coord/rulings/2026-11-20-YUE-INSTRUMENTAL-SCORE-TRANSFER-1-zerostack-pass.md`。
- 模式母本：`scripts/run_yue_wire_smoke.ps1`（372）；两段式实现：`agent/internal/genapi`（main 已合入）。
- worktree：新建 `D:/Vit_DAW_wt_pc454legc`，分支 `pc454-legc`。

## 领取（2026-11-21）

- 领取时间：2026-11-21 晚（PC，free 车道执行子代理 legc454）
- 领取时 main HEAD：`bd69d4314ca3ee7954478d6614cad32c851bcf06`
- owner：免费车道执行子代理（GLM-5.3 flash 产线 legc454）／PC（Windows Git Bash）
- 分支：`pc454-legc`；worktree：`D:/Vit_DAW_wt_pc454legc`（基线=领取时 main HEAD，干净检出）
- 领取时 main 工作树 diff（与本卡无关、不重叠）：CURRENT-STATE.md / VitApp Workspace 2 件 / coord 若干（PENDING-DECISIONS、ROSTER、POOL-INDEX、runs 图片工件）/ tracktion_engine 未跟踪内容，均为领取前既有改动，不整理不覆盖
- 本轮范围：零栈（两件新脚本+假引擎干跑）；真栈跑腿+用户人耳留 lead（442 传参面就绪）
- 执行进度日志：`coord/runs/YUE-SCORE-TRANSFER-LEGC-SMOKE-1/PROGRESS.md`
- 注：执行中 main 由 lead 推进至 `c22f792b`（本卡由 c64dbf24 入池）；分支 `git merge main` 快进后落提交，无冲突

## 回执（执行完成待验收，2026-11-21）

- 执行：legc454（worktree D:/Vit_DAW_wt_pc454legc，分支 pc454-legc）；真栈跑腿+用户人耳未动，留 lead。
- 提交：f59d75ab（两件脚本+卡移 done+run 工件入卷）+ d503e52f（领取/回执补全）；merge c6c77564 合入 main（合入后 main 上复跑三门仍绿：py_compile / selftest 4 场景 / PS Parser）。
- 交付：`scripts/run_yue_transfer_smoke.ps1`（真栈驱动，wire smoke 兄弟件，母本两文件未动）+ `scripts/yue_transfer_smoke.py`（断言体 T0-T6 ↔ 卡面 W0-W6 + `--self-test` 假引擎干跑）。
- 验收命令+退出码：`python -m py_compile scripts/yue_transfer_smoke.py` exit 0；`python -I scripts/yue_transfer_smoke.py --self-test --self-test-dir coord/runs/YUE-SCORE-TRANSFER-LEGC-SMOKE-1/selftest_run3` exit 0；PowerShell Parser 校验 ps1 0 errors；442 门槛沙盒 5 例（bare/backtick/dquote owner 放行、release 事件拒绝、全角括号卡名容忍）+ 真 ledger（最新=释放）拒绝 + ps1 空 owner 全链 fail-closed 实跑 exit 2（env_failure、零进程启动、teardown 端口全零、recents 快照还原哈希亲证 24CE0281… 零漂移）。
- 断言腿数：T0-T6 七腿。W3 两段式收据=双 job id（pass1_task_id≠pass2_task_id）+守恒闭合（精确结构恒等式：unaltered+len(affected)==original、output==vocal_before+unaltered+Σsegments、vocal_after==0，不锚金样数值）+final_version_source=pass2+pass1 工件留盘（replay abc 与 generated_abc_chars 对账）；W4 迁移谱=pass2 replay 回显 abc vocal 声符 0+ins 数==守恒表 output；W5=最终 WAV RIFF+381-C8 比例窗 [0.6,1.5]+LISTENING/ 复制（ps1 落 LISTENING/final_pass2.wav，成败均复制留证）；W6=S6 披露 grep（two-stage/double generation cost/structural）。
- 干跑用例数：4 场景（positive done+守恒闭合+W4 计数+披露 → exit 0；missing_two_stage→legT3_two_stage_missing exit 1；conservation_broken→legT3_conservation exit 1；transferred_score_defect→legT4_transferred_score exit 1），selftest exit 0。
- 概率协议已入脚本头：runs=1（预算 2）、失败分类 legT0..legT6+env_failure+timeout+vram_over_budget+概率类 pass1_invalid_generated_abc（372 §8 同族，如实记录不重跑）、同型两次止损。
- 差异登记：442 门槛读本地 worktree 台账（六步协议第 3 步已复核 pushed 台账，run 内不 fetch）；wire smoke 内部函数可抽取（未触发停止条件），按卡「复制优于抽象」未反向修改母本。
- 测试卫生：干跑零进程/零真栈，只写指定工件目录与回环临时端口；未触 sealed/holdout/源码树运行态；未改 wire smoke 两文件、agent Go 代码、任何生产代码。
- 遗留/风险：①真栈腿未做——lead 按 442 面传 `-LeaseOwner`（匹配台账最新占用事件）+`-ForensicsOwner` 实跑，PASS 后用户人耳判零人声；②pass1 生成谱偏离 native dialect 属概率类，发生则如实记录；③ROSTER.md 登记留 lead（main 工作树该文件有领取前既有未提交改动，§12 不触碰）；④selftest_run1/2 可再生 WAV 已裁剪（run3 完整保留），登记见 PROGRESS.md。
- 证据：`coord/runs/YUE-SCORE-TRANSFER-LEGC-SMOKE-1/`（PROGRESS.md 全日志+selftest_run1-3+ps1_failclosed_test+sandbox_lease_gate_test）。

