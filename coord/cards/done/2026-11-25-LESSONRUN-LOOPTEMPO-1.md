# 522 LESSONRUN-LOOPTEMPO-1：实践步循环区换算的速度来源（lessonrun additive，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——516 挂账：StepConfig 的 loop 用拍、lessonpreset 的 LoopRegion 用秒，缺速度字段，适配层 fail-closed 拒配（实践步循环暂不可用）。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P2 / 零栈约 1 小时 / 依赖 511/516（已合入）。
- 目标：
  1. `lessonrun` StepAudioConfig/课程配置 additive 增每步速度来源（取工程 music_context.tempo_bpm 的运行时读数缝或步配置显式 bpm——形态自选论证，默认=读工程实际速度，避免配置与工程漂移）；引擎把「loop 区间（拍）+速度」交给 PresetRunner，适配层拍→秒换算启用（换算在 lessonpreset 侧完成，带显式注释）。
  2. 516 的 fail-closed 拒配改为：速度可得→换算下发；不可得→维持拒配+回执披露原因。
  3. 测试：换算正反例（96bpm 16 拍=10s）；速度不可得拒配披露；既有测试零回退。
- 文件域：`agent/internal/lessonrun/`（additive）、`agent/internal/lessonpreset/`（换算与测试）、`coord/runs/LESSONRUN-LOOPTEMPO-1/`。
- 验收标准：`go build ./...`、`go vet ./internal/lessonrun ./internal/lessonpreset`、`go test ./internal/lessonrun ./internal/lessonpreset -count=1` 全 0；回执 ≤10 行。
- 停止条件：速度读取缝需要内核新命令 → 停下报告（music_context 已有 tempo_bpm，应不需）。
- 领取：flash 子代理 `lessonrun511` 线续任；worktree `D:/Vit_DAW_wt_pc522` / 分支 `pc522-looptempo`。
- 回执：执行侧自提交 0b15beee：两级速度来源（默认工程运行时同源）+TempoReader 缝+披露闭集+换算正反例；38+17 全绿零回退。
- 验收：**PASS，合入 main `a73d6bcd`**（2026-11-25 晚窗）。主管复跑三命令全 0；装配注入一行随后续装配卡。
