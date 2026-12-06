# YUE-STYLE-WORDING-MAP-1：中文 style→英文乐器描述词形映射层（440 遗留缺口）

- 池序 460；P2；PC；发卡=lead（2026-11-21，440 腿C 双轮对照证成：引擎音色映射只认英文描述性词形）；派发确认=free 车道授权；验收负责人=lead。

## 背景

440 腿C 终审实证：同管线同装置，中文短 style（欢快的钢琴独奏…）→引擎输出阿卡贝拉合唱（无视 no choir 负条件）；英文乐器描述长句（bright solo piano, cheerful melodic piano etude...）→纯钢琴独奏无叠置（用户人耳 PASS）。产品路径（SIM/对话）用户用中文提需求——**必须在 genapi 侧加词形规范化层**，否则用户中文请求会复现 run1 失败。

## 目标

1. **映射层**：genapi instrumental 路径上，prompt→style 构造时对中文（或非描述性短句）prompt 做词形规范化：乐器词→英文描述模板（复用 384 instruments GM 128 词表+Surge 预设语义索引做词映射），输出「乐器+织体+角色+时长」结构的英文描述句；无法识别的词**fail-honest 透传原文+披露「style 未经词形规范化」（不静默猜）**。
2. **词表最小集**：钢琴/吉他/弦乐/鼓+常见修饰（欢快/抒情/安静等情绪词→英文描述短语）；映射表数据文件可增量。
3. **单测**：中文输入→英文描述输出形状；未知词透传+披露；已英文输入直通。
4. 真栈验证留 lead（一轮中文 prompt→用户听核器乐性）。

## 约束与验收

- 文件域：`agent/internal/genapi`（style 构造缝）+映射数据文件+`coord/runs/YUE-STYLE-WORDING-MAP-1/`。
- 零栈门：go build+genapi test exit 0；§12；回执≤15 行。worktree：新建，分支 `pc460-stylemap`。
- 红线：不改变 440 两段式语义与披露红线（no engine-level suppression claims 保持）。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道执行子代理 stylemap460，GLM-5.3 flash）
- 领取时 main HEAD：`df4ccfcb4f53d27e7c4bb3800e8f0d256cdb1bff`（worktree 干净检出）
- owner：免费车道执行子代理 stylemap460／PC（Windows Git Bash）
- 分支：`pc460-stylemap`；worktree：`D:/Vit_DAW_wt_pc460`
- main 工作树领取前既有脏文件（与本卡无关、文件域不重叠）：CURRENT-STATE.md / VitApp Workspace 两文件 / 若干 coord runs / SCORE-DRAFT-UI-1 卡，不整理不覆盖
- 执行进度日志：`coord/runs/YUE-STYLE-WORDING-MAP-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：stylemap460（worktree D:/Vit_DAW_wt_pc460，分支 pc460-stylemap）；真栈验证（中文 prompt→用户听核器乐性）未动，留 lead（目标 4 条第 4 项）。
- 提交：7b0ec3aa（4 文件：yue_stylemap.go 新建+ yue_stylemap_test.go 新建+ yue_prepare.go 接线+ yue_prepare_test.go 三用例重写）；merge 96c58c6e 合入 main（无冲突；合入时 main 已前移至 f93ff008 coord/milestone 行，零 genapi 交叠）。
- 验收命令+退出码（worktree 与合入后 main 双跑一致）：`cd agent && go build ./...` exit 0；`go test ./internal/genapi -count=1` exit 0；另 `go test ./internal/harness -count=1` exit 0 防披露措辞回归。
- 映射层形状：接缝=YuePrepareRequest step 2（prompt→style 派生点；显式 style_tags 仍赢不动）。含汉字 prompt 按标点/符号切短语、最长匹配扫描（ASCII 别名大小写不敏感+词边界）：全部短语全覆盖且含乐器词→构造英文描述句（情绪+织体+乐器，角色，用户英文片段 verbatim，时长=请求 DurationSeconds>0 才写），如「欢快的钢琴独奏」+60s→`cheerful solo piano, about 60 seconds`；任一短语未识别或无乐器词→**整条原文 verbatim 透传+披露「NOT word-form normalized（fail-honest）… no silent guessing」**；无汉字输入直通+披露「no word-form mapping attempted」。
- 词表最小集：yue_stylemap.go 顶部数据文件 34 词项（乐器 17/情绪 12/织体 3/角色 3），可增量；乐器别名带 instruments.Class 锚，单测 TestYueStyleWordMapInstrumentsClassAlignment 对齐 ClassForQuery（防与 384 词源漂移）。Surge 预设索引未接运行时——词映射只需类语义，GM/class 对齐由锚定单测承担（卡片「复用 GM128+Surge 语义索引」以类对齐方式落实）。
- 单测覆盖（卡目标 3）：中文→英文形状（非 instrumental+instrumental recipe 包裹两态）/未知词透传+披露/英文直通/扫描构造边界（最长匹配、和声 vs 和、混合词边界、英文片段合并）/fail-honest 五边界/instruments 类对齐/别名序确定性，共 7 个新测试全 PASS。
- 红线核对：440 两段式语义未动（step 3 instrumental 归一化与两段式披露原样在映射层之后）；映射披露含 leg C run2 证据锚+「no engine suppression is claimed / user listening remains the acceptance gate」；381 反超卖禁词断言保持全绿。
- 测试卫生：纯零栈，无 t.TempDir 需求（无文件 I/O），未触碰 sealed/holdout 与源码树运行态。
- 遗留/风险：①真栈+人耳验证留 lead（本轮零栈门不构成「用户中文请求已可复现 run2 PASS」的宣称）；②词表 34 词项是最小集，未识别词走 fail-honest 透传（用户侧表现为中文原文照发+披露，需扩表或上游补 style_tags 才能规范化）；③中文「器」后缀（弦乐器/马林巴琴）与时长词（分钟/秒）未入表→透传，按需增量。
- 证据：`coord/runs/YUE-STYLE-WORDING-MAP-1/`（PROGRESS.md 全日志+RESULT.md）。
