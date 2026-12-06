# 521 LESSONBANK-ADDITIVE-1：题库 schema 的 additive 扩展（highlight 字段 + 四道装不下的题，零栈小卡）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——519 列报四题装不下 + 高亮 annex 29 条已定口径待字段（D1 裁定方向）。505 line 续任。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P2 / 零栈约 1.5 小时 / 依赖 505/519（已合入）。
- 目标：
  1. `lessonbank` schema additive：题目可选字段 `highlight`（逐音高亮集合，口径=519 的 `unit2-highlight-annex.yaml` 29 条已定死；缺省=无字段走整窗 fallback，D1 冻结口径不变）；`BuildPayload` 载荷透传该字段（P5 不变量不动）。
  2. 四道题的 schema 支持（按 519 §C 列报逐题落）：S2 小白菜下行主导、S2 级进点选、S3 术语题、S10 甲乙大跳听辨——只加装载面所需的最小字段/题型变体，**不改变既有 28 题的任何行为**；四题进 bank.yaml（内容按 519 附表的登记），加载三验照跑。
  3. 测试：highlight 字段有无两态的载荷断言；四新题各一条三验；既有测试零改动全绿。
- 文件域：`agent/internal/lessonbank/`、`coord/lesson-designs/music-creation-unit2/lessonbank/`（bank.yaml 增四题+highlight 注入）、`coord/runs/LESSONBANK-ADDITIVE-1/`。
- 验收标准：`go build ./...`、`go vet ./internal/lessonbank`、`go test ./internal/lessonbank -count=1` 全 0（32 题）；回执 ≤10 行。
- 停止条件：某题仍需改既有字段语义（非 additive）→ 停下报告该题。
- 领取：flash 子代理 `lessonbank521`（505 产线续任新会话）；worktree `D:/Vit_DAW_wt_pc521` / 分支 `pc521-bankadd`。
- 回执：执行侧自提交 4e6bb861：highlight 字段+三验第 [5] 门+四新题（bank.yaml 32 题）；12/12 全绿、28 题零回退；annex 实测 28 条注记；G4 口径=大跳≥2 处（v0 采纳）。
- 验收：**PASS，合入 main `dc7da4f1`**（2026-11-25 晚窗）。主管复跑全 0。G4 口径 v0 采纳、e2e 显弱再改内容（非 schema）。
