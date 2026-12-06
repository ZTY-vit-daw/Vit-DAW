# 2026-12-02 全面修补轮 gate 报告

- 会话：DSH 主管决策流（lead）。用户 19:5x 确认进入全面修补；20:3x 授权「不需要拍板就可以继续修的任务直接新派」。
- 仓库：main `40ab484d6`（本轮起点 `d882b9cc6`）；代码仍以冻结 `7c5061d85` 为基线 + 本轮修补；**未 push**（候 12/4 定稿）。
- 交付物：Edu 1.0 包按用户口径只作保底、未重出；dev 入口已重建为修补后二进制（`agent/bin/VitAgent.exe` 42,824,192 B，备份 `VitAgent.pre-repair-20261202.exe`；webui dist 同批重建）。
- 栈：已释放（五进程停、六端口 free；recents / Settings / default_project 还原并核哈希一致 `0D8F23AD…` / `72F0F511…` / `2F08B077…`）。

## 一、交付（全部合入 main）

| 卡 | 交付 | 关键证据 |
|---|---|---|
| [563-1](../cards/done/2026-11-29-563-LESSON-EDITOR-HYGIENE-1.md) | 占位/「新建片段」改 1 基小节号（非整小节附 1 基拍号） | `adf96b74c`；lead 定向 vitest 35/35 + 执行侧 138/1492/build/practice e2e |
| [574](../cards/done/2026-11-30-574-E2E-JOURNEY-SNAPSHOT-TIMING-1.md) | journey 章节 3 快照等待确定性化（mousedown/mouseup 位移根因） | `8b605dee1`；10/10 + 3 并行；lead solo/并行复跑 0 |
| [566](../cards/done/2026-11-29-566-EDITOR-GENERIC-PALETTE-1.md) A+B | 网格/时值由课程 `answer` 声明；R1.6 长音不拆 + 8 档时值面板 + 落点吸附 | A `efba6e93b`（lead r2：go 5 包 / 139 文件 1502 测 / build / 5 e2e）；B `633e05aed`（lead-566b：142 文件 1541 测 / build / 5 e2e） |
| [595](../cards/done/2026-12-02-595-D6B-S6-FOCUS-1.md) | S6 焦点稳定性探针 + 真栈 CDP 腿 | `54f3af822`；零栈 3/3；REPAIR-STACK-1 真栈两腿 PASS（2 图 + JSON） |
| [596](../cards/done/2026-12-02-596-CHAT-DEFECTS-FORENSICS-1.md) | 582 两缺陷根因/锚点取证 | `810bcdeb4`；报告 204 行 + 裁定；dirty build 边界登记 |
| [597](../cards/done/2026-12-02-597-CHAT-BLACKBOARD-FASTPATH-1.md) | 黑板兜底 60-rune 长度闸 + 任务动作词闸 | `f28b83a95`；582 run1 逐字负例红→绿；lead Go 门禁 0 |
| [598](../cards/done/2026-12-02-598-CHAT-CONFIRM-CONTINUATION-1.md) | 确认续跑缺 pending → `confirmation_expired` 可恢复回执；恢复重绑不降级；cancel 留痕 | `b99a55ea5`；4 测红→绿；lead chat 149.2s 0 |
| [599](../cards/done/2026-12-02-599-LESSON-P3-WORDING-1.md) | 第 4 手法拒绝理由改「判定器未实现」 | `062abb997`；纯文字 + 测试加严；lead Go 门禁 0 |
| [600](../cards/done/2026-12-02-600-LESSON-HINT-RELOAD-1.md) | 对话面答错提示刷新/重进经只读 `lessonHint` 恢复 | `3ff554ec8`；lead-600：142 文件 1545 测 / build / 5 e2e + 新 e2e 18900 0 |

## 二、跨包/集成

- **main 全量 `go test ./...`**：**114 包 ok / 0 FAIL / 13 no test files，exit 0**（`coord/runs/2026-12-02-repair-gate/main-go-test.log`）。
- **main 集成 e2e**：practice（含 563 N 断言）exit 0、journey（含 574 加固）exit 0（`2026-12-02-repair-gate/main-*.log`）。
- **REPAIR-STACK-1**：595 焦点腿 A/B PASS；566 practice1 真栈面板 `[4,2]`；拆栈/还原核哈希一致。详见 [STACK-RESULT](../runs/2026-12-02-repair-stack/STACK-RESULT.md)。

## 三、未覆盖 / 风险（如实）

1. **真栈未覆盖**：566 practice3 十六分 8 档面板/长音视觉（需 s18 工程）；600 hint 真栈刷新（需 knowledge 步 attempt≥1）；598 真实确认卡轮；597 长任务 LLM 轮；595 RUNBOOK 的 8 状态整课截图（属 demo-capture）。均留下一栈窗/用户手测。
2. **plain `npm run test` 环境问题**：595/600 执行侧在并发高负载下遇 jsdom console 巨量输出 + vitest worker RPC 超时（同次断言全过但 exit 1）；lead 门禁多次 plain `npm run test` exit 0，未把 `--silent` 冒充 plain。若再现在安静窗复跑，必要时另开基线装置卫生卡。
3. **课程文档 hash**：566-A 改为 `9a255ac4…`，旧绑定工程需重绑；Edu 包未重出。
4. **598 主 commit subject 带 UTF-8 BOM**（执行侧 PowerShell 写文件；未 amend，§12 合规），不影响 diff/门禁。
5. **dev 入口**已切到本轮修补后二进制；Edu 1.0 冻结包未动。若 12/4 定稿需以本轮代码 push，需另决定是否重出包。

## 四、卡池与下一轮

- **Post-gate**：[601](2026-12-02-601-LESSON-MATERIAL-LABELS-1.md)（材料/试听小节 1 基 + 节拍器 chips）已验收 PASS：`df267251f` → main `36660b105`；lead 门禁 vitest 142/1556 + build + 五条 e2e 全 0。残余：非弱起 index0 未来会误标；引擎 `pickup_beats` 权威字段与 `lesson_opener.go` 0 基文本另卡。
- 本轮新卡全部 done/裁定入库；无在飞执行卡。
- 候派（不需要用户拍板）：[601 材料小节 1 基显示 + 节拍器 chips 措辞]（待新卡；`bars` 0 基/弱起约定需先核）、591-9 文档↔DefaultCourse 一致性、591-13 residual 文案、591-14 收局卡入口。
- 候用户裁定：591 P0-2 答错链、谱面点选题、循环+鼓模板、软条件闭环、节奏步同高、「一半以上」口径、s7 拍点形态、展演是否演答错链；583/584（展后）、548-2（12/4 push 后）、D3、Mac 移植。
- 排期不变：12/3 排练 1、12/4 定稿 push、12/15 展演。

## 五、纪律

- 未 push main（候 12/4）；未打开/修改 Edu 冻结包。
- 两处 `VitApp/Workspace` 运行态 XML 仍为启动前「已修改未提交」状态，按纪律不动。
- 真栈占用登记与释放已入 `coord/resources/PC-RUNTIME-STACK.md`；执行子代理均未合并 main，合入由 lead cherry-pick/复跑门禁完成。
