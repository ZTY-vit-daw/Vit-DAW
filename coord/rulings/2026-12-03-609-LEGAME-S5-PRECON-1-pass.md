# 609 LEGAME-S5-PRECON-1 — PASS（lead 裁定，2026-12-03 晚窗）

- 被验物：`coord/runs/609-LEGAME-S5-PRECON-1/REPORT.md`（128 行）+ `MAP.csv`（365 数据行）。
- 方式：只读预勘（L2-worker，主检出只读、零栈）；lead 读全文 + 抽查 6 处 `file:line`。

## 结论

**PASS。** 报告可直接用于拆 S5 实施卡；无上交点（S1–S4 实现与既有裁定一致）。

- 映射四类：A 158 / B 144 / C 27 / D 36。C 类集中在六个词汇缺口（题库/读数声明、等价题角色、谱例呈现、步级拍号、s18 原旋律 ref 写死、s19 乐器切换）；D 类是判定与流程运行时（客观题相位机、四判定器参数化、成曲两版、软评/快照/摘要/保存门、教学环、节拍器），归 S6。
- 抽查：6 处锚点 5 处属实；1 处文件名写错（`compile_tables.go:118` 应为 `legamedesign/types.go:118`，`RuntimeOperationCommands` 闭集无 `set_time_signature`），结论不受影响。

## lead 采纳

- `lessondoc` 去向：**甲为目标、乙为过渡**——S5 实施期设计源与 lesson-document 并存、双跑黄金 diff 守等价；S6 退场时切甲。
- 黄金面：`/agent/lesson/*` 回执的状态机与判定语义逐项一致；允许差异四类（试听通道、s19 两版、文档/binding 哈希来源、S6 才发生的 kind 退场）。
- 装置文档驱动（609-A）先行：它是 S5/S6 的回归门，不依赖任何待裁定点。

## 候用户裁定（6 条，见报告 §2；未裁定前 609-B/C 不开）

1. 题库/读数是否进设计源格式（甲 materials 建模 / 乙 新顶层段 / 丙 装配配置承载）。
2. 等价题角色 `asks[].role=main|equivalent` 是否进词汇。
3. 谱例呈现 `teach.score{ref,bars}` 是否进词汇。
4. 步级拍号切换的三种做法。
5. s19 两版乐器切换（S4b）与 S5 的先后。
6. 教学文案拼进 guidance 是否可接受。

lead 建议见当晚回执；用户另有裁定时以用户为准。
