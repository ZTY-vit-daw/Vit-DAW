# 2026-12-01 夜窗 gate 报告（收工）

- 会话：DSH 主管决策流（lead）。用户 12-01 22:16 手测通过整节课；23:2x 安装验收通过；指令「到此先 gate，明天作曲实践」。
- 仓库：main `a9ec9b819`（代码 = 冻结 `7c5061d85`；其后均为脚本/簿记）。未 push（候选 12/4 定稿）。
- 栈：空闲（7878/5555/5556/8787/9333 全 free，产品进程零）。recents / Workspace 两 XML 未被本窗触碰（既有内核状态）。

## 一、交付（全部合入）

| 卡 | 交付 | 关键证据 |
|---|---|---|
| [580](../cards/done/2026-12-01-580-SCORE-SPLIT-UX-1.md) | 右键拆音：命中整个音符（符头/符杆/时值范围），起终点回退中点，悬停高亮与提示 | 真栈 9/0；回归 12/0、8/0、15/1（前置步） |
| [581](../cards/done/2026-12-01-581-SCORE-FOCUS-MODE-1.md) | 放大/聚焦浮层（同实例 position:fixed、缓冲/撤销栈保留、1800px、Esc、滚动还原）+ 分隔条（拖动/键盘/本地记忆） | 真栈 15/0；零栈 1490 门禁 |
| [585](../cards/done/2026-12-01-585-LESSON-MATERIAL-SCORE-BARS-1.md) | `material_score` 0 基小节窗（讲稿三处谱例 400 → 200） | API 三处 200（24/18/20 音） |
| [586](../cards/done/2026-12-01-586-PRACTICE2-PROTOTYPE-SEED-1.md) | 实践二原型卡 + 一键放进答题轨（7 音，与判分同源）+ 手法只 3 项 | 真栈 6/0 |
| [587](../cards/done/2026-12-01-587-SCORE-SPLIT-DRAG-1.md) | 拆分后的音可竖拖改音高（`dragPlacementTick` 唯一口径；根因不是 hitTest） | 1482 测 + 真浏览器探针 13/15→15/15 |
| [588](../cards/done/2026-12-01-588-PRACTICE3-REFERENCE-CARD-1.md) | 实践三参照卡（22 音 C4）+ 一键放入 + 真试听 | 真栈 6/0（放入 22 音） |
| [589](../cards/done/2026-12-01-589-LESSON-RHYTHM-AUDIO-1.md) | 节奏例音高 GM37→C4（188 音逐音）+ 两处试听 wav 渲染 | 题库三验 32/32；渲染 NON-SILENT |
| [590](../cards/done/2026-12-01-590-PC-BUNDLE-1.md) | **Vit DAW Edu 1.0**：一体化安装器 + 工程包 + 单 zip | 见 §二 |
| [591](../cards/done/2026-12-01-591-LESSON-CONFORMANCE-AUDIT-1.md) | 设计一致性审计（17 条：P0×2/P1×7/P2×8；8 项候裁定） | [REPORT](../runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md) |
| [592](../cards/done/2026-12-01-592-LESSON-AUDITION-BARS-1.md) | 听辨试听按题面小节区间（s4 甲 6.0s/3.0s） | 1490 门禁 |
| [593](../cards/done/2026-12-01-593-PRACTICE3-LISTEN-RHYTHM-USE-1.md) | 实践三先听原旋律、参照节奏只作写作用 | 真栈 4/4（playing） |
| 594（590 内容修，commit `7c5061d85`） | 实践三题面删逐小节节拍段（文档 sha256 `4fb24ec8…`，重出包） | 新文档重绑后旧段消失、新文案出现 |

## 二、冻结与交付物（用户验收通过）

- **冻结 commit `7c5061d85`**；用户 22:16 手测：「流程大概如此没有问题」；23:2x 安装验收通过。
- **单 zip**：`D:/Vit_DAW_handtest/_pkg/Vit_DAW_Edu_1.0_20261201_7c5061d85.zip` —— 975,907,088 B，sha256 `5079B9B95973A59E4AC5F6AC36CBD89ACCB2D2AC810A7D8CCAABED66C5FF25F5`。
  - 内含：`Vit_DAW_Edu_1.0_Setup.exe`（962,069,134 B，**VC++ / Surge XT / WebView2 内嵌**）、`VitDAW-Edu-Project-1.0-20261201/`（冻结 YAML+素材+题库+读数+已绑定示例）、`一键安装并启动.cmd`、`使用说明.md`。
- 安装：admin 一次 UAC；桌面快捷方式默认勾选；装到 `%LOCALAPPDATA%\Programs\Vit DAW Edu`；Godot 随包（用户无需安装）。
- **API key 不在包内**：应用读用户级 `%USERPROFILE%\.vit\config.json`（本机继承既有 key；新机自配，或 `VIT_AGENT_LLM_API_KEY` env）。
- 旧 `0.94` 两包仍留在 `_pkg`（约 1.3GB，可清）。

## 三、用户手测与真栈结论

- 整节课走通（讲稿→实践一→实践二→实践三→成曲→收局）；中途修复项：谱例读数、实践二原型、拆分音拖动、实践三参照/试听顺序、节奏音高、听辨区间、题面冗长。
- 真栈核对累计：580 9/0、581 15/0、586 6/0、588 6/0、592/593 4/4、打包四进程同源 + 示例 `bound+hash_match` + 安装/启动/卸载。
- 已知边界：首次启动多等十几秒（Godot 导入缓存未随包，避免 Windows 路径上限）；Surge 由安装器复制到 `Common Files\VST3`。

## 四、未完 / 明确后置（不挡展演）

- 591 审计的 **P0-2（默认对话面答错链：高亮卡/等价题）**：按用户 12-01 裁定「任务量大先不做」，展后做；演示如需答错链可切旧面板（`?lessonSurface=panel`）。
- 点选题进流程、实践步循环 + 鼓轨 4/4 模板、软条件评议闭环：后置（验收口径改如实）。
- 566-B（全时值面板）、D3（讲稿措辞）：**展后**（都改课程文档哈希）。
- S6 焦点探针、563 第 1 项（占位文案/拍号 1 基）、566-A：展后或修补轮。
- 小项（不挡冻结）：0 基小节显示「第 0–4 小节」、节拍器「随播」chips 措辞、通过后自动前进可见提示。
- 574 journey e2e 抖动（本窗第 3 次，隔离复跑均过）：下一轮出现即修。
- Mac 移植：用户裁定 PC 完成后再去 Mac 上派。

## 五、下一轮（12/2）：七步作曲实践（582）

- 前置产物已就绪：[阶段 0 报告](../runs/582-THESIS-CH3-COMPOSE-AB-1/STAGE0-REPORT.md)、[REFERENCE-NOTES](../runs/582-THESIS-CH3-COMPOSE-AB-1/REFERENCE-NOTES.md)；甲臂通路存在（chat 路径可写 MIDI）。
- 用户已定口径（12-01「按推荐走」）：**七问 + 一页纸产出**；甲臂走普通工程会话（避教学红线）；参照 = 22 音表；框架文档随消息附件；刻谱用 MuseScore（需装，winget）。
- 明日顺序：① lead 起草《七步作曲框架》一页纸 → 用户过目；② 装 MuseScore；③ 甲臂真栈跑（框架+题面+参照）→ 导出音符/MIDI/对话全文；④ 乙臂 DSH 裸跑；⑤ 同一刻谱器出两张谱 + 甲臂 Vit 谱面截图 → 交用户写论文第三章。
- 12/3 排练 1、12/4 定稿 push 不变。

## 六、教训（本窗）

1. **打包四坑**：包内二进制 mtime 与开发树同刻 → runtimehost 按 freshness 从开发树拉内核/hub（置 mtime=组装时间）；示例侧车必须落 `.vit_agent/<uuid>/`；binding `document_path` 须改写包内路径且 **无 BOM**（PS5.1 `-Encoding UTF8` 带 BOM → Go JSON 失败）；Inno 受 MAX_PATH 限制（排除 `frontend/.godot/shader_cache`）。
2. **PowerShell `Copy-Item` 对超长路径静默失败**：Surge 数据 800MB 需 `robocopy` 暂存。
3. **资源管理器对 .ps1 没有「以管理员身份运行」**：必须给 `.cmd` 入口或管理员 PowerShell。
4. **执行侧回执的根因要复核**：587 卡面 hitTest 前提被真浏览器探针推翻，真因是拖动落位被时值吸附误判。
5. **文档 hash 变更 = 重出包**：594 改一句文案即让旧绑定失效。
6. **工具链抖动**：vitest 3.2.7 worker RPC 超时（exit 1 但全测 PASS）；安静环境或 `VITEST_MAX_FORKS=4` 复跑。

## 七、终态

- 产品入口：**冻结包**（`_pkg` 内 Edu zip）；开发入口（`D:\Vit_DAW` + 桌面快捷方式）仍可用，代码 = 冻结 commit。
- 仓库脏文件：`VitApp/Workspace` 两 XML（内核既有写入，按纪律不动）；`coord/runs/LESSON-RENDER-MATERIALS-1/{HASH-MANIFEST.json,LISTENING-SHEET.md}`（本窗渲染更新，随本 gate 提交）。
- 磁盘：D 剩 143.4GB。
