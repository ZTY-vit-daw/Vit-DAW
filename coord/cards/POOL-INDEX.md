# POOL-INDEX 顶部（2026-12-06 gate）

- S19 YuE2 单版完成（main `f47a245ee`）；用户已听生成并接受。
- 待用户拍板：回看入口 A/B/C（卡 `2026-12-06-FIX-LESSON-REVIEW-ENTRY-1`，默认 A+B）；1.1 包时机。
- 下一轮：回看 A+B → 真栈 CDP → 1.1 包 + 612。

---
- **2026-12-05 15:0x·R2 返听互斥完成 + 实践二 seed 拆卡**：answer 返听纳入全局双向互斥（9 测试、零栈 build/vet/test 0；未 commit/真栈待 lead）；s1 `document_course.go` true（内容 fixture/618 同轮）；实践二答题轨预置需跨 `legamedesign/lessonrun/lessonpreset/chat` + 内容 `answer_seed`，新卡 [FIX-PRACTICE2-SEED-1](doing/2026-12-05-FIX-PRACTICE2-SEED-1.md)（exec-answer + content-audit）；内容 s3 重制中。
- **2026-12-05 14:4x·第三轮手测修复开工（用户确认；main `21e2ffb80`）**：s1 click **从 S1 开**（查无教学理由：618 逐节点抄 `DefaultCourse()` 硬编码 s1=false；609-A 的 S7 门只是动态取首个 click 步、旧脚本写死 s7 所以落 s2）；s13/s14 讲解试听**保留**；节奏段**按原页 P21 重排**；实践二**答题轨预置原型**（现在没有，`exercise2-prototype` 7 音/2 小节）；答题轨返听互斥同轮。三线卡：[R1 内容](doing/2026-12-05-FIX-RHYTHM-CONTENT-1.md) / [R2 Go](doing/2026-12-05-FIX-AUDITION-ANSWER-1.md) / [R3 WebUI](doing/2026-12-05-FIX-PRACTICE-UI-2.md)；owner `content-audit` / `exec-answer` / `exec-webui`，主检出、文件域不相交、不 commit，lead 验收后提交。安装包继续冻结。
- **2026-12-05 14:4x·第三轮手测诊断（9 条，只读；未改代码/内容）**：S5/S6 架构工作（design 绑定、21 步、practice2 引擎 `proto_notes=7`）；问题分三类——**内容/数据**：s3 v1/v2 错音（v1 低八度、无 v2 读数）、节奏 v1/v2 双源 + v2 读数缺 + v1 缺 `demo_tempo_bpm`（s6/s7 题目整条播）+ s4 讲稿第2小节 vs 题目第3小节 + s5 show[1] 死、s1 click、s13 讲解试听；**平台/UI**：答题轨返听未纳入全局互斥（实践一叠加）、软评议位置、实践二按钮加载/原型可见性、`ScoreCardView`/`KnowledgeStep` 跨步串谱机制已定位（无 step key + 不清旧 model）；**路径**：题目材料仍走 legacy `play_material` wav，讲稿走 DAW `play_ref`。报告 [2026-12-05-handtest-3-diagnosis](../reports/2026-12-05-handtest-3-diagnosis.md)。待用户确认修复口径后建卡；安装包继续冻结。
- **2026-12-05 14:2x·试听互斥稳定性复跑（lead）**：`TestAuditionExclusive*` 8 例 **×10** + `internal/auditionnode` **×10** exit 0；`go vet` 五包 0。`-race` 不可用（CGO_ENABLED=0、gcc missing）；状态 map 独立 mutex/无嵌套锁，跨请求停/起无全局事务锁（UI 串行）登记边界。
- **2026-12-05 14:1x·出包示例 design 绑定完成（PKG-EXAMPLE-DESIGN-1，lead）**：产品端点建 `example-design-lesson.vit`（VIT1 2,198B、uuid `vitproj_b179…`、`source_kind=design`、`design_sha256=435255ae…`、s0）；611 脚本增 VIT1 侧车 uuid 取法 + design 绑定**包根相对**路径/包内 hash；Project 包组装 137 件/50.4MB + `verify_bundle` **PASS**；包根 cwd 探针 `bound/hash_match/design` + 图片 200；`-SingleInstaller -DryRun` 1.32GB/**2239** 件 exit 0。最终出包用该示例（安装后 Start 腿待 UAC 验收；失败回退默认 fixture）。
- **2026-12-05 13:5x·出包预检 DryRun PASS（lead；未写盘）**：`assemble_exhibition_bundle.ps1 -SingleInstaller -DryRun -PackageVersion 1.1` **exit 0**、无缺件；payload **1.32 GB / 2238 件 + 12 生成件**；app 根 `VitDAW-Edu-App-1.1-20261205-e4b56bf79`；含课例 50.4MB/131、三卷读数、Juicy SF + GeneralUser GS + 许可；无「一键安装并启动.cmd」。示例工程默认冻结 fixture，**最终包待用户通过后用产品内新建的 design 绑定干净工程经 `-ExampleProject` 重装**；最终 `-MakeInstaller` + `verify_bundle` + 真实 UAC 腿。版本提议 **1.1**（候用户确认）。
- **2026-12-05 13:44·试听互斥跨路径双向真栈 PASS（lead）**：product stack 上 legacy 材料↔课程 `rhythm-even` 双向——legacy→course：kernel 1007 **mute/stopped**、1016 **audible**；course→legacy：1016 **mute/stopped**、1007 **audible**；证据 `coord/runs/2026-12-05-lead-gate/exclusivity-crosspath.txt`。**RTLEVEL 未测**（产品栈 kernel 未设 `VIT309_RTLEVEL=1`；kernel 权威静音态 + transport stop + session 状态为准），用户耳听终验。CDP 实践一 **6/6 PASS**；s3 无法 review 切步，留用户整课复测。
- **2026-12-05 13:37·CDP 实践一真栈核对 PASS（lead）**：VitShell + CDP 9333 打开 620 工程（实际 s14，`practice1_form`）**6/6 PASS**——目录门无死路、无 catalog error、点「新建片段」后编辑器可用、`data-score-kernel=connected`、console 0；证据 `D:/Vit_DAW_handtest/LEAD-CDP-20261205/cdp/`。s3 无法用 `enter_step review` 切步（只读不持久化）→ s3 谱面留用户整课复测；拆栈六端口释放、三文件哈希复原。**试听互斥跨课程↔legacy RTLEVEL 仍未单独跑**（零栈四序列 + 用户耳听覆盖）。
- **2026-12-05 13:32·节奏鼓试听渲染完成（lead，kernel-only）**：`rhythm-even` / `rhythm-long-short` 以 Juicy SF + GeneralUser GS **bank 128 / program 16**（readback 128/16）渲染，两 wav NON-SILENT（peak −9.4 dBFS；rms −37.74/−35.7；12.0s）；试听页 `D:/Vit_DAW_handtest/LEAD-RHYTHM-20261205/listen.html`，候用户耳听。栈已释放、三文件哈希复原。**试听互斥跨课程↔legacy 的 RTLEVEL 与 CDP 真栈浏览器核对未单独跑**——用户 R2 复测即真实浏览器/耳朵；若要单独真栈腿，候用户复测后再占栈。
- **2026-12-05 13:3x·修复轮五卡全部验收合入；用户复测 R2 待跑**：A [FIX-PRACTICE-UISTATE-1](done/2026-12-05-FIX-PRACTICE-UISTATE-1.md) `b1f84e94e`（目录三态门 + 重试）、B [FIX-TEACH-IMAGE-DESIGN-1](done/2026-12-05-FIX-TEACH-IMAGE-DESIGN-1.md) `ced43f417`（design 图分支）、C [FIX-AUDITION-EXCLUSIVE-1](done/2026-12-05-FIX-AUDITION-EXCLUSIVE-1.md) `5ee5a82d3` + [Q-RHYTHM-DRUM-TIMBRE-1](done/2026-12-05-Q-RHYTHM-DRUM-TIMBRE-1.md) `8a8bbcb1d`（互斥/节奏鼓 128/16）、D [SCORE-TUPLET-1](done/2026-12-05-SCORE-TUPLET-1.md) `a9f1f0208`（1/12 网格 + VexFlow Tuplet）。lead 门禁 Go 0 / webui 147 文件 **1604** + build 0 / e2e **10/10**；真栈 609-A 21 步 ALL GREEN、620/612 5/5、教材图 agent-only 探针 PASS。gate 报告 [2026-12-05-repair-gate](../reports/2026-12-05-repair-gate.md)；用户复测清单 `D:/Vit_DAW_handtest/USER-HANDTEST-20261205-R2.md`；通过后重出安装包（619 不在包）。边界：s3 弱起行待 [SCORE-PICKUP-RECEIPT-1](todo/2026-12-05-SCORE-PICKUP-RECEIPT-1.md)（P2）；试听跨课程↔legacy 真栈 RTLEVEL 未做（用户耳听）；click 未静音。
- **2026-12-05 13:2x·线 D SCORE-TUPLET-1 验收合入**：main `a9f1f0208`（实现）+ `2a0b9a84d`（spike 证据）+ `9e8cfe295`（门禁日志）；只读材料谱面 1/12 网格 + VexFlow Tuplet(3:2)，s3 四组（4/8/10/12 拍）整组同小节、跨 Stave 组 fail-closed；lead vitest 1554 + 隔离 43 = **1597**、build 0、e2e **9/9**；编辑器/判分/Go/内核/YAML 零改动。边界：`material_score` 无 `pickup_beats`（s3 弱起行不单列，不报错），已建 [SCORE-PICKUP-RECEIPT-1](todo/2026-12-05-SCORE-PICKUP-RECEIPT-1.md)（P2，候用户复测后决定）；真浏览器/用户 s3 复测待收口。线 A 仍在跑。
- **2026-12-05 13:0x·真栈窗 1 完成（lead）**：609-A 默认 design 21 步 **ALL GREEN**（run `run_20261205_125938`；A0b/A1/A5/S7/A3/S19/A2 18/18/A6）；620/612 试听 **5/5 PASS**（三条弱起钢琴 0/2 + `rhythm-even` **bank 128/preset 16**；RTLEVEL 10/16/30/38/47 行；零 wav；run `run_20261205_130042`）；教材图 design 端点 **agent-only 真二进制探针 PASS**（200/png/155,155 B、越界 400、未登记 404、document 200 同字节）。拆栈进程 0/端口释放/三文件哈希亲证。线 A/D 仍在跑。
- **2026-12-05 12:5x·B/C 三卡合入并转 done；s3 改走三连音（用户选 B）；新线 D 开派**：教材图 `ced43f417`、试听互斥 `5ee5a82d3`、节奏鼓音色 `8a8bbcb1d` 已合入 main，三卡转 done（真栈待 lead 窗）；lead 门禁 `go build/test` 全 0、webui 1550+隔离 26=**1576 通过**、build 0（全量首跑 3 个 canvas 套件 jsdom 风暴，隔离复跑 26/26 0）。s3 取证卡 [FIX-SCORE-GRID-DONGFANG-1](blocked/2026-12-05-FIX-SCORE-GRID-DONGFANG-1.md) 转 blocked（v1/v2 均含 12 个 1/3 拍，换 v2 前提不成立）；新线 D [SCORE-TUPLET-1](doing/2026-12-05-SCORE-TUPLET-1.md)（owner `fixtuplets`，分支 `pc-score-tuplet-1`，基线 `8a8bbcb1d`）——只读材料谱面 1/12 网格 + VexFlow 连音符，不改 YAML/判分/编辑器输入。线 A（实践一 ui/state）仍在跑。
- **2026-12-05 12:2x·开工（用户 12:07 确认「A. 三线全做」）**：五卡领取、三条执行线自 `3d03e075d` 并行——A `fixuistate` [FIX-PRACTICE-UISTATE-1](doing/2026-12-05-FIX-PRACTICE-UISTATE-1.md)（webui）；B `fixmaterial` [FIX-TEACH-IMAGE-DESIGN-1](doing/2026-12-05-FIX-TEACH-IMAGE-DESIGN-1.md) → [FIX-SCORE-GRID-DONGFANG-1](doing/2026-12-05-FIX-SCORE-GRID-DONGFANG-1.md)（Go 材料/内容双源）；C `fixaudition` [FIX-AUDITION-EXCLUSIVE-1](doing/2026-12-05-FIX-AUDITION-EXCLUSIVE-1.md) → [Q-RHYTHM-DRUM-TIMBRE-1](doing/2026-12-05-Q-RHYTHM-DRUM-TIMBRE-1.md)（Go 播放/音色 + 620 装置）。worktree `D:/Vit_DAW_wt_fix{uistate,material,audition}`。619 click 不并、不在包。验收：lead 定向 diff + 零栈门禁 → 合入 → 真栈 609-A 21 步 + 620 5 refs + 612 三条弱起 + 试听互斥 RTLEVEL + CDP 浏览器核对 → 用户复测五条 → 重出安装包。
- **2026-12-05 02:0x gate·S5/S6 完成；用户手测四缺陷候明日修**：S5（609-F 入口/绑定）与 S6（621 DefaultCourse 退场）验收完成，真栈三腿全过；**用户手测暴露**：① 设计源绑定下教材页图 404（`lessonimg` 只认 lesson-document）；② 第二试听与第一 clip 叠加（`play_ref` 与 legacy `audition/material` 两套路径互不停）；③ s3《东方之珠》`grid_misaligned`（v1 含 1/3 拍）；④ 实践一「轨道目录不可得（ui/state 未就绪）」卡死；⑤ 节奏例是否改鼓音色——**已裁定：原声鼓 Power（128/16），范围 rhythm-* 全部**（[裁定](../decisions/2026-12-05-rhythm-acoustic-drums-ruling.md)）。**今晚不修、不出包**。gate 报告 [2026-12-05-gate](../runs/2026-12-05-gate/REPORT.md)；修复卡 FIX-PRACTICE-UISTATE-1 / FIX-AUDITION-EXCLUSIVE-1 / FIX-TEACH-IMAGE-DESIGN-1 / FIX-SCORE-GRID-DONGFANG-1 / Q-RHYTHM-DRUM-TIMBRE-1。
- **2026-12-04 21:1x·S6 完成（621 验收）；安装包解冻**：[621](done/2026-12-04-621-LESSON-DEFAULTCourse-RETIRE-1.md) `DefaultCourse` 退场——引擎 nil Course 显式 `course_unavailable`、document/design 均由装配桥注入、生产 `.go` 零 `DefaultCourse` 引用；真栈三腿全过（默认 design ALL GREEN / document ALL GREEN / document 缺失 503）；合入 `278993cf2`。**S5 + S6 均完成**。安装包解除冻结（是否立即重出待用户）。余项：[619 内核 click 音色](todo/2026-12-04-619-KERNEL-CLICK-TIMBRE-1.md)、612 异地复装、用户手测 §4 耳听。
- **2026-12-04 20:4x·609-F 验收（S5 完成）；S6（621）开派**：[609-F](done/2026-12-04-609-F-LESSON-ENTRY-DESIGN-BINDING-1.md) 入口/绑定切设计源——新绑定 `source_kind=design`+`design_sha256`，旧格式/旧绑定 gate 开 + legacy advisory（不静默重绑），装配缺省切 design；真栈 `run_20261204_203551` **不设 env** 21 步 ALL GREEN（A0b document load 后 bound/hash_match 仍成立）；lead 复跑 vitest **1576**（首跑 exit1 为 jsdom 风暴、隔离重跑 0）、build 0、新 e2e A/B PASS；合入 `f6e0dc7bc`。**S5 完成**。**S6 = [621 DefaultCourse 退场](todo/2026-12-04-621-LESSON-DEFAULTCourse-RETIRE-1.md)** 已派（`pc-621-defaultcourse-retire`）；安装包冻结至 S6 验收。
- **2026-12-04 20:0x·609-D 与 620 验收；609-F 开派（S5 收口）**：[609-D](done/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 装配桥 v3——零栈全绿、黄金门差异空集 + 5 条登记；真栈正跑 `run_20261204_200057` **ALL GREEN**，负对照 `run_20261204_200144` **503 `course_unavailable`**（不回落 DefaultCourse）→ 合入 `a82cd675b` + `3318ae1c6`。[620](done/2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md) 教学装置试听探针——**5/5 refs PASS**（612 三条弱起 + 613-D 钢琴/Marimba，RTLEVEL 10/16/30/38/47 行，零 wav 面）→ 合入 `6a10b6531`。[609-F](todo/2026-12-04-609-F-LESSON-ENTRY-DESIGN-BINDING-1.md) 入口/绑定切设计源**已派**（`pc-609f-entry-design-binding`）；S6（`DefaultCourse` 退场）其后。安装包冻结中。
- **2026-12-04 19:2x·613-D 课程默认音色验收合入；609-D 桥 v3 在飞**：[613-D](done/2026-12-04-613-D-COURSE-INSTRUMENT-DEFAULTS-1.md) 课程试听/返听切 Juicy SF + GeneralUser GS——默认 0/2 Electric Grand Piano、`rhythm-` 前缀 → 0/12 Marimba（含 v1 别名）、失败 422/503 零 play 不回落 Surge；click 只读勘察不可达 → 停项转 [619 内核卡](todo/2026-12-04-619-KERNEL-CLICK-TIMBRE-1.md)；合入 `0b13c93d5`，产品 agent 19:18 重建（`FAC8E30C…`），dev 资源根铺 `agent/bin/resources/`。[609-D](doing/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 桥 v3 重启在飞（新分支 `pc-609d-bridge-v3`，旧 308MB 分支不复用）。[620](todo/2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md) 装置试听探针承接 612+613-D 真栈腿。手测清单已加 §4 音色项。
- **2026-12-04 19:1x·617/618 验收合入；609-D 解除 blocked；619/620 建卡**：[617](done/2026-12-04-617-LEGAME-FORMAT-V3-1.md) 格式 v3（kind / click_enabled / auditions[] / figures[] / answer.form；8 类负例、无 grid 的 form 正例；build/vet/legamedesign/全量 0）→ `27463284d`。[618](done/2026-12-04-618-UNIT2-DESIGN-V3-RESYNC-1.md) unit2 设计源转写（21 kind/click、4 form、20 auditions（含 s18 引擎写死 +1）、22 figures；教学文案零改动 674 行）→ `a05b2bff4`。[609-D](todo/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 解除 blocked 回 todo，附 v3 恢复计划（新分支 `pc-609d-bridge-v3`、黄金基线重采、桥接契约 v3）。新增 [619 内核 click 音色](todo/2026-12-04-619-KERNEL-CLICK-TIMBRE-1.md)（引擎 `Click::setClickWaveFile` 有 API、VitApp 零调用，需内核卡）与 [620 教学装置试听探针](todo/2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md)（612 三条弱起 + 613-D 音色真栈腿）。
- **2026-12-04 18:5x·611/613-C 验收合入；617/613-D 在飞**：[611](done/2026-12-03-611-INSTALL-SHORTCUT-LESSONROOT-1.md) 单一交互式 Inno 安装器（Setup.exe 998,975,529 B sha256 `3d565041…`；ISCC 0；`verify_bundle` 11,227 件 PASS；非提权同构安装/卸载探针 0 差异、无参启动 `lesson-root`+`corpus=3`）→ merge `fcf6ff0a8`；真交互 UAC 安装与「最终包需重出」边界已声明。[613-C](done/2026-12-03-613-C-INSTRUMENT-WIRING-1.md) 音源接线（pluginstate + `instruments[].soundfont` + 运行时装载校验/缓存/失败不静默）→ `c15c3059c`；真栈烟测首跑 15/16（第 15 条为**装置缺陷**：RTLEVEL 偏移字节/字符混用）→ 修复 `e50b5e633` → 复跑 **17/17 PASS** → `213929fe6`；卡 done。**在飞**：[617](todo/2026-12-04-617-LEGAME-FORMAT-V3-1.md) 格式 v3（legamefmt609b）、[613-D](todo/2026-12-04-613-D-COURSE-INSTRUMENT-DEFAULTS-1.md) 课程默认音色（courseinstr613d）。栈空闲（613-C 烟测 18:43 释放）。
- **2026-12-04 18:2x·610 验收合入**：[610](done/2026-12-03-610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1.md) 三处首音 G4/A4/B4（67/69/71，用户裁定第 9 小节 B4）——lead 复跑 `verify_lesson_fix_482_r3.py` **32/32 PASS**、Go 三包 0；**legacy wav 已重渲**（kernel-only 栈窗 `run_20261204_182218`，NON-SILENT peak −19.26 dBFS / rms −34.16 dBFS）并回填 `material-wav-manifest.json`（sha `BACC7BB4…`，与文件哈希亲证）；合入 main `4e345bcae`；真栈 HTTP 首音核对边界已声明（用户 s2 看谱/听即首验）。
- **2026-12-04 18:1x·开工；615/614 验收合入、613-B 烟测 PASS、三条执行线在飞**：用户确认「按此执行」——610 第 9 小节按 B4、614 文案通过、609-D 走方案 A、不 push（无 12/4 定稿日，保底版已备份，继续推进修补与开发）。[613-B](done/2026-12-03-613-B-KERNEL-PLUGIN-STATE-1.md) 真栈烟测 **10/10 PASS**（`run_20261204_180842`；拆栈 recents/Settings/default_project 哈希亲证）→ 卡 done、613-C 解锁。**615 合入** `2bc022a8a`（main 复跑 vitest 144 文件/1570 测、build、practice e2e 全 0，含 T 段）；**614 合入** `047cc7bc2`（Go 四包 0；文档 sha256 变更 → 已绑定工程需重绑）。**在飞三条**：610（课程内容线，worktree `lessoncontent610`）、611（单一交互式安装器，`installsingle611`）、613-C（音源接线，`instrumentwire613c`）。**格式 v3 草案定稿 + [617](todo/2026-12-04-617-LEGAME-FORMAT-V3-1.md)**（kind/form/click_enabled/auditions[]/figures[]；等 613-C 合入后派）与 [618](todo/2026-12-04-618-UNIT2-DESIGN-V3-RESYNC-1.md) unit2 转写卡。手测清单 `D:/Vit_DAW_handtest/USER-HANDTEST-20261204.md`。
- **2026-12-03 22:4x·四条执行线全部回执；lead 会话按用户指示收工**：[610](blocked/2026-12-03-610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1.md) blocked——裁图显示第 9 小节首音也无低音点（B4），与卡面前提冲突，候用户裁定，未改内容；[614](doing/2026-12-03-614-LESSON-XIAOCAO-APPRECIATION-1.md) 执行侧完成（`f81bb9020`，未合入），待用户过目 s12 文案；615、613-B 脚本修复、609-D 见上。交接见 NEXT-SESSION-BRIEF 顶节。
- **2026-12-03 22:3x·615 执行侧完成（待验收，未合入）**：[615](doing/2026-12-03-615-SCORE-TIE-GESTURE-1.md) 延音线手势——分支 `pc-615-score-tie-gesture`（`15e65c694`）；音尾拖到下一个同音高音建立延音、非法目标给原因、Ctrl+Z 撤销；vitest 1570 / build / practice e2e T 段全 0。真栈腿与用户手测待下一会话。
- **2026-12-03 22:2x·609-D blocked（候裁定）**：执行侧按停止条件 2 停在桥之前——黄金门旧路径基线已采集（`legacy-assembly.json` sha256 `13bfa660…`），核出五族设计源表达不了的等价缺口（步 kind、形态 form、click_enabled、逐条 listen_for、per-step caption）→ [609-D](blocked/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 移 blocked。lead 建议：先开格式卡补教学流词汇（方案 A），609-C 同步搬移后再续桥；分支含 308 MB 日志 blob，合入只取 `b0669bb90`。
- **2026-12-03 22:0x·修补队列开跑；613-B 内核命令已合入**：用户裁定「修补以当前任务做完为准」→ 并行派出 [610](doing/2026-12-03-610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1.md)（哆来咪首音）→ [614](doing/2026-12-03-614-LESSON-XIAOCAO-APPRECIATION-1.md)（小草赏析文案，同一内容线子代理）与 [615](doing/2026-12-03-615-SCORE-TIE-GESTURE-1.md)（延音线手势，谱面编辑器线子代理）；611（单一交互式安装器，随包音源文件清单待 613-D 定）与 612（候远程证据 + 重出包）排其后。[613-B](doing/2026-12-03-613-B-KERNEL-PLUGIN-STATE-1.md) 内核 `get_plugin_state` / `set_plugin_state` 执行侧完成、lead 亲审后合入 main `784d6c0ef`、main 构建 exit 0；真栈烟测首跑因 driver 脚本缺陷（`zmq` 懒导入）以环境中断结束，退回修脚本后重跑。[609-D](doing/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 装配桥执行中。
- **2026-12-03 晚·用户耳听定音色；609-C PASS 合入**：[裁定记录](../decisions/2026-12-03-instrument-default-timbres-ruling.md)——默认钢琴 Electric Grand Piano（0/2）、弦乐 Viola（0/41）、节奏例 Marimba（0/12）、打拍子 Wood Block（0/115）、鼓组 Power（128/16）与 808/909（128/25）、合成垫不用；特殊音色 弦乐 05/06/07（0/44 颤音、0/45 拨弦、0/46 竖琴）；用户复核后确认整表。试听包三跑共 74 段（[613](todo/2026-12-03-613-INSTRUMENT-PLUGIN-SELECTION-1.md)）。[609-C](doing/2026-12-03-609-C-UNIT2-DESIGN-SOURCE-1.md) 合入 main `a5dfe4c54`（Compile 0 E；lead 抽查 11 行映射一致）→ [609-D](todo/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 已派同一子代理。用户另裁：「修补」以当前任务做完为准（之后排 610–615，再做等价题实验与 591 P0-2；unit2 节拍器/速度锁有空再做）。
- **2026-12-03 晚·609-E PASS → 609-C 续收；609-D / 613-B 卡已写**：[609-E](done/2026-12-03-609-E-CATALOG-ALIAS-1.md) catalog 同文件别名准入规则 **PASS**（main `6134efb17`，执行提交 `cc18257fb`；main 全量 115 ok）。[609-C](doing/2026-12-03-609-C-UNIT2-DESIGN-SOURCE-1.md) 续派同一子代理：把 main 合进分支，`compile-zero-errors` 应转绿，全门禁后回执。新卡（todo）：[609-D](todo/2026-12-03-609-D-LESSON-COMPILE-BRIDGE-1.md) 设计源 → lessonrun 装配桥 + 结构等价黄金门（609-C 合入后领）；[613-B](todo/2026-12-03-613-B-KERNEL-PLUGIN-STATE-1.md) 内核 `get_plugin_state` / `set_plugin_state` + 真栈烟测（新开内核线子代理；真栈腿 lead 亲跑）。**编号勘误**：609 预勘报告 §8 的「609-E LESSON-ENTRY-BINDING-1」（入口/绑定切换）尚未发卡，编号已被 catalog 别名小卡占用，发卡时改用 **609-F**。
- **2026-12-03 晚·613 lead 真栈实测出声 → 613-B 待发；609-C 停在 Compile 门 → 609-E 已派**：[613](todo/2026-12-03-613-INSTRUMENT-PLUGIN-SELECTION-1.md) Juicy SF 3.1.0 + GeneralUser GS 在内核里出声（48 段试听 `D:/Vit_DAW_handtest/LEAD-613-20261203/listen.html`，候用户耳听；[报告](../runs/613-INSTRUMENT-PLUGIN-SELECTION-1/REPORT.md)）；勘误：插件无音色库文件参数，音色库只走插件状态；内核无读/写插件状态命令 → 产品化 = 613-B（内核 get/set plugin state）→ 613-C（agent 接线 + 设计源 `instruments[].soundfont`）→ 613-D（随包）。[609-C](doing/2026-12-03-609-C-UNIT2-DESIGN-SOURCE-1.md) 执行侧三提交（`32ee31a92` / `f5742699d` / `d03f78866`）守护测试唯一红 = unit2 `assets/catalog.yaml:621/:646` 同一 MIDI 别名登记触发 `loadMaterialCatalog` fail-closed（域外，按停止条件停）；lead 裁定保留别名（两条都是现役链路），改加载器准入规则 → [609-E](todo/2026-12-03-609-E-CATALOG-ALIAS-1.md)（小卡，同一子代理，分支 `pc-609e-catalog-alias`，先于 609-C 合入）。
- **2026-12-03 晚·609-B PASS → 609-C 已派**：[609-B](done/2026-12-03-609-B-LEGAME-FORMAT-V2-1.md) 格式 v2 词汇与校验 **PASS**（[裁定](../rulings/2026-12-03-609-B-LEGAME-FORMAT-V2-1-pass.md)；`d0f198ffd` → main `507dd4d85`；main 全量 `go test ./...` 115 ok；旧 13 份设计文档诊断不变，唯一差异 = `audition.switchable` 处新增 I-NOTE）。[609-C](doing/2026-12-03-609-C-UNIT2-DESIGN-SOURCE-1.md) unit2 设计源**已续派**同一子代理（分支 `pc-609c-unit2-design-source`，自 main `5a8154db7` 起）。**613 实测发现**：内核能按路径装载 Juicy SF 3.1.0（标识 `VST3-juicysfplugin-8ae6639a-a9d34973`），但该插件没有「音色库文件」参数——装载 sf2 只能靠写插件状态（状态 XML 的 `soundFont/path`），而内核现无「写插件状态」命令 → 产品化需开内核卡；lead 正用「存工程 → 改状态块 → 重开工程」验证能否出声并出试听样本。
- **2026-12-03 晚·609-A PASS → 609-B 派发**：[609-A](done/2026-12-03-609-A-LESSON-DEVICE-DOCDRIVE-1.md) 已验收入库（main `81882c822`；零栈四门禁 + 真栈完整走查 ALL GREEN）。[609-B](doing/2026-12-03-609-B-LEGAME-FORMAT-V2-1.md) 格式 v2 词汇与校验**已派发**（L2-worker `legamefmt609b`，零栈；worktree `D:/Vit_DAW_wt_legamefmt609b`）。**lead 先行口径（候用户复核，可推翻，返工面小）**：弱起 = 1 基页面小节号、弱起量逐材料 `materials[].pickup_beats`；`locks` 闭集 `{instrument, fx, question}`；插件可写包内相对 `.vst3` 路径；补草案缺口——节点 `timing` 内容块 + 操作类型 `set_timing` 作速度/拍号命令的取值来源。[609-C](todo/2026-12-03-609-C-UNIT2-DESIGN-SOURCE-1.md) unit2 设计源**卡已备好**（纯转写、逐行对照 609 MAP 365 行；主读数卷复制进课例包 + 防漂移守护；乐器按现状转写、不声明 locks；614/610 内容修订另卡、614 须同一提交改两份文档），等 609-B 合入后续派同一子代理。下载目录 `_plugins/juicysf`、`_soundfonts` 仍为空。
- **2026-12-03 晚·续裁二**：用户对草案 v2 三点表态——弱起写法「可以」、插件路径引用「可以」、加锁「把节拍器、速度也加进去」→ `locks` 闭集 `{instrument, fx, question, metronome, tempo}`（已消息送达执行中的 609-B 子代理；[裁定记录 §七](../decisions/2026-12-03-teaching-legame-sections-and-rulings.md)）。音源下载件已到（Juicy SF 3.1.0 win-x64、GeneralUser GS v2.0.3；解压在 `D:/Vit_DAW_handtest/_staging/`），[613](todo/2026-12-03-613-INSTRUMENT-PLUGIN-SELECTION-1.md) 进入 lead 占栈实测。
- **2026-12-03 晚·续裁**：用户支持「题库区=索引」「加锁在节点级」，**底座音源 = Juicy SF**；lead 起草 [格式修订草案 v2](../decisions/2026-12-03-legame-format-v2-draft.md)（题库区 / 谱例面 / 默认可切换 + `locks` / 乐器 `params` 与路径引用 / 装配命令增速度与拍号组）**候用户审**，审过后开 609-B。核实：内核插件标识含安装路径哈希 → 随包音源用包内相对路径引用。613 候用户下载件（目录 `D:/Vit_DAW_handtest/_plugins/juicysf`、`_soundfonts`）。
- **2026-12-03 晚·用户裁定落地**（[裁定记录](../decisions/2026-12-03-teaching-legame-sections-and-rulings.md)）：S5 六点中四点已定（题库区=专门分区 + 题源素材；谱例=MIDI 源 + 五线谱控件；实践三放开设拍号命令；纯文字拼进引导），**第 5 点设计原则变更：乐器/效果器默认可切换、乐局文档只对强制项加锁；成曲走生成模型、s19 A/B 不再投入**；等价题=二错后 LLM 现出新题，难度调研 [616](done/2026-12-03-616-LESSON-EQUIV-QUESTION-LLM-FEASIBILITY-1.md) **PASS**（[裁定](../rulings/2026-12-03-616-LESSON-EQUIV-QUESTION-LLM-FEASIBILITY-1-pass.md)；结论=不难：32 题全部可程序重算，LLM 只出六字段题卡、答案程序复算；须预生成入池；前置 591 P0-2；候用户排期）。[611](todo/2026-12-03-611-INSTALL-SHORTCUT-LESSONROOT-1.md) 改写为**单一交互式安装器**（去 cmd、工程包并进安装目录、可选目录与图标）。[613](todo/2026-12-03-613-INSTRUMENT-PLUGIN-SELECTION-1.md) Juicy SF vs sfizz 对比已出（音质上限 sfizz 高、内核契合度 Juicy SF 好），候用户确认装机清单后实测 + 盲听。设计讨论线：教学乐局 = 最小骨架 + 可选分区（教学向分区 `bank`、节点上的讲稿/谱例/试听/题面/加锁面），待继续讨论两点。
- **2026-12-03 晚窗入口**：main `abe9b4ea7`（未 push）；栈空闲；S1–S4 PASS、S5/S6 未开始。本窗：[609](done/2026-12-03-609-LEGAME-S5-PRECON-1.md) S5 只读预勘 **PASS**（[裁定](../rulings/2026-12-03-609-LEGAME-S5-PRECON-1-pass.md)；映射 A158 / B144 / C27 / D36；**候用户裁定 6 条**）→ [609-A](done/2026-12-03-609-A-LESSON-DEVICE-DOCDRIVE-1.md) 装置文档驱动 **PASS**（[裁定](../rulings/2026-12-03-609-A-LESSON-DEVICE-DOCDRIVE-1-pass.md)；`b2db4cf21` → main `bba2b28e5`；lead 零栈四门禁 + **真栈完整走查 ALL GREEN**，与改前 run 对照唯一差异 = S7 门二次 enter 行由写死的 s7 移到引擎标记的 s2）；609-B/C 候用户裁定后才开。**用户 12-03 异地机手测六条（裁定：修补完成后再做）已建卡排修补后队列**：[610](todo/2026-12-03-610-LESSON-DOREMI-FIRST-NOTE-OCTAVE-1.md) 哆来咪首音低八度（已证实：教材 p18 `5.` 无低音点，读数/MIDI 记成 G3）· [611](todo/2026-12-03-611-INSTALL-SHORTCUT-LESSONROOT-1.md) 安装器桌面/开始菜单图标不带课例根 → 课不可启动（静态证实；**建议提前，候用户**）· [612](todo/2026-12-03-612-LESSON-DONGFANG-REMOTE-FAILURE-1.md) 东方之珠异地失败（**结论：Edu 包早于 12-02 修复**——冻结后只有 608/601 动过该路径；不再需要日志；重出包前在 main 验三条弱起谱例）· [613](todo/2026-12-03-613-INSTRUMENT-PLUGIN-SELECTION-1.md) 去 Surge 选型（sfizz + Salamander / VSCO 2 CE / AVL；含节奏例音色；候用户盲听裁定 + 下载）· [614](todo/2026-12-03-614-LESSON-XIAOCAO-APPRECIATION-1.md) 小草试听（**用户裁定：保留**；文案改鉴赏定位；并入 S5 同批）· [615](todo/2026-12-03-615-SCORE-TIE-GESTURE-1.md) 延音线手势（非 bug：v1 只有「延音接续」按钮，同音高首尾相接；lead 建议拖音尾手势；候用户确认是延音线还是圆滑线）。
- **2026-12-02 23:1x GATE**：架构 S1–S4 PASS（main `06e775d61`，未 push）；全量 `go test ./...` 115 包 ok / 0 fail；真栈 2/3/4 PASS；S5/S6 未开始，建议新会话接。报告 [2026-12-02-architecture-gate.md](../reports/2026-12-02-architecture-gate.md)。
# 共享卡池统一索引（POOL-INDEX）

- 维护：GLM 主管决策流（主线）/ 2026-11-06 建立（用户指令「按三线执行计划整理任务池」）
## 2026-12-02 21:0x 修补轮 gate（main `40ab484d6`）

- **9 卡全部验收合入**：563-1 `adf96b74c` · 574 `8b605dee1` · 566-A `efba6e93b` · 566-B `633e05aed` · 595 `54f3af822` · 596 `810bcdeb4` · 597 `f28b83a95` · 598 `b99a55ea5` · 599 `062abb997` · 600 `3ff554ec8`。gate 报告 [2026-12-02-repair-gate](../reports/2026-12-02-repair-gate.md)。
- **集成**：main 全量 `go test ./...` 114 包 ok / 0 FAIL；main practice + journey e2e 0；REPAIR-STACK-1 真栈 595 焦点两腿 PASS + 566 practice1 面板 `[4,2]`；拆栈还原核哈希一致。
- **未覆盖**：566 practice3/长音视觉、600 hint 真栈刷新、598 真确认卡轮、597 长任务 LLM、595 8 状态整课截图；Edu 包未重出；文档 sha `9a255ac4…` 旧绑定需重绑。
- **当前主线（2026-12-02 21:5x，用户明确）**：按**展后阶段**全速做；Edu 包只是保险备案；**legame 架构重排 + 试听/返听=DAW MIDI 轨+可切换效果器链**最优先。其它小修（602/591-9/591-14/591-13 等）暂停，不再分散。S1 格式（603）**PASS** → S2 编译侧车（605）**PASS** → S3a 返听运行时（606）**PASS（真栈 R1）**；S3b 音频/MIDI 材料试听 **PASS（真栈）** → S4 课程试听切 runtime **PASS（真栈）** → S5-S6 汇合/DefaultCourse 退场（建议新会话接）。
- 12/3 排练 1、12/4 定稿 push、12/15 展演；main 未 push。
## 2026-12-02 20:0x 全面修补轮开轮（用户确认 A + 566-A + 566-B；Edu 包只作保底备份）

- **用户裁定**：进入全面修补阶段；Edu 1.0 包是最终预答辩展示前的保底备份，不按包排期、不要求重出包；修补直接进 main / 开发线。
- **本轮范围**：563-1（占位/编号口径）· [595](todo/2026-12-02-595-D6B-S6-FOCUS-1.md)（S6 焦点探针）· [574](todo/2026-11-30-574-E2E-JOURNEY-SNAPSHOT-TIMING-1.md)（journey e2e 抖动）· [566-A/B](todo/2026-11-29-566-EDITOR-GENERIC-PALETTE-1.md)（数据驱动网格/时值 + 全时值/记谱规则）· [596](todo/2026-12-02-596-CHAT-DEFECTS-FORENSICS-1.md)（582 两缺陷只读取证）。
- **团队**：4 条执行线 + lead——`scoreedit553` 串行 563-1 → 566-A → 566-B；`legamepersona537` 做 595；`e2estab531` 做 574；`llmforensic539` 做 596。模型统一 `deepseek-account/deepseek-flash`（DeepSeek-V4.1-Flash）。
- **新派（20:2x，用户授权自主续修）**：[597 黑板快路径收窄](todo/2026-12-02-597-CHAT-BLACKBOARD-FASTPATH-1.md)（agentloop-only，已派 `chatfix597`）；[598 确认续跑可恢复回执](todo/2026-12-02-598-CHAT-CONFIRM-CONTINUATION-1.md)（依赖 566-A 合入，排队）。后续候派（566 收口后）：591-17 答错提示重载、591-13 P3 文案、591-9 文档↔DefaultCourse 一致性校验、0 基小节/chips/自动前进提示三个小文案项。
- **583 审计 PASS（21:4x）**：报告 301 行 + CSV 272 文件/112,293 行；两线并存、lesson 线 wav 试听捷径、通用线仅 chat 文本入口/无 UI/HTTP/不建轨不载 MIDI/不实例化插件；`DefaultCourse()`/8 kind/四判定器未动；`chat/edu_jam_chat.go:1699→1725` 自递归 P0。**584 勘察 PASS（21:5x）**：wav 试听全链、内核 MIDI/Surge/参数/transport/rack 能力、装配面/preload 无消费者、无 `plugin_load_preset`、最小切片 6 步；写边界裁定 B（CAP-BRIDGE 只读+transport；装配/换 FX 走 `runtime_operations`）。S1 格式在跑；**604 勘察 PASS（21:5x）**：材料形态中立（MIDI/音频/符号）；音频导入/FX/transport 现成，缺口=活工程媒体自包含；答题轨返听定位现成（AnswerClip），缺答题轨乐器+FX+transport 编排；R1 返听/A1 音频最小切片；S1 加 audio kind + source_kind 四值、instrument 仅 MIDI、试听/返听不产 wav。S1 格式 **PASS**（603，`7755480f1` 等；格式/校验器/示例，写边界 B）；S2 编译 **PASS**（605，`aa5898534`/`fa1a629e6`；侧车 `vit.legame_audition_plan.v0`/audio_clip/answer_track/缓存）；S3a 返听 **PASS**（606，`b9aed332c`/`47f1fc022`；真栈 R1：AnswerClip→Surge+10 参→loop/play→RTLEVEL −18.58/−22.42 dB→改音重读→再播；零 wav；UI「听听我写的」）。S3b 材料 **PASS**（607）；S4 课程试听切 runtime **PASS**（608，`ff28255da`/`24a18f2e1`/`d4df92f67`；真栈 pitch-repeat-v2/rhythm-even 均 MIDI、Surge 10 参、RTLEVEL −19.22/−18.83 dB；零 render/play_material/legacy；材料 e2e legacy=0）→ S5-S6 汇合/退场（建议新会话接）。
- **601 PASS（21:1x）**：`df267251f` → main `36660b105`；材料/试听/讲解片段小节号 1 基（弱起 `[0,b]`→第 1–b，不出现第 0）+ 节拍器 chips 状态措辞；lead 门禁 vitest 142/1556 + build + 五条 e2e 全 0。残余：非弱起 index0 未来会误标；引擎 pickup_beats/opener 0 基文本另卡。
- **595 PASS（整卡，21:0x）**：零栈腿 `a48777446` → main `54f3af822`（探针 3/3 + 回归 + silent 138/1490 + build 全 0）；**真栈腿 REPAIR-STACK-1 PASS**——编辑器 3 拍 `same=true`、输入框 3 拍 + 8s 全局刷新、2 图 + 证据 JSON；拆栈还原核哈希一致。8 状态整课截图/相位切换未覆盖（demo-capture/用户手测）。
- **600 PASS（20:5x）**：`3ff554ec8` → main；对话面刷新/重进后经只读 `lessonHint` 恢复具体提示（不覆盖已有反馈/失败保持兜底）；lead 门禁 vitest 142/1545 + build + 五条 e2e + 新 hint e2e 全 0。真栈刷新/重进留栈窗。
- **598 PASS（20:5x）**：`b99a55ea5` + `d46d2f250` → main；确认续跑缺 pending 改 `confirmation_expired` 可恢复回执（不置 failed）+ 恢复重绑同身份/不降级 + 三处 `[continuation.cancel]` 留痕；lead go 门禁 build/chat 149.2s/vet 全 0。真栈确认卡轮待栈窗。
- **599 PASS（20:3x）**：`062abb997` → main；第 4 手法拒绝理由改「判定器未实现」（保留 P3/ErrCodeInvalidInput），`ClickEnabled` 值未动；lead Go 门禁 build/test/vet 全 0。残余 phrases/preset/bank 同口径文案登记不阻塞。
- **597 PASS（20:3x）**：`f28b83a95`（fix）→ main；黑板兜底加 60-rune 长度闸 + 任务动作词闸，582 run1 逐字负例红→绿；lead Go 门禁 build/test/vet 全 0。真栈 LLM 轮复跑留下一栈窗。
- **566 PASS（整卡，20:4x）**：A `df43e993` → main `efba6e93b`；B `d38c263f` → main `633e05aed`。网格/时值由课程 `answer` 声明（21 步对照钉住）；B 加 R1.6 长音不拆（4/4 二分/全音符、3/4 二分/附点二分、2/4 二分）+ 8 档时值面板 + 落点吸附/提示。lead 门禁：A r2 全 0（go 5 包 / vitest 139/1502 / build / 五条 e2e）；B `lead-566b` vitest **142/1541** + build + 五条 e2e 全 0。**文档 sha256 `9a255ac4…`，真栈旧绑定需重绑**；REPAIR-STACK-1 已抽 practice1 面板 `[4,2]`；practice3/长音视觉未覆盖。
- **574 PASS（20:1x）**：`a418db679`/`d9e8eff0c` → main `8b605dee1`/`8bec87ab2`；journey 章节 3 改确定性等待（步切换终态 + toggle 开态），10/10 exit 0（3 并行），lead 独立复跑 solo + 并行均 0；产品源码零改动。
- **563-1 PASS（20:1x）**：`337b6825` → main `adf96b74c`；占位/「新建片段」改 1 基小节号（非整小节附 1 基拍号），定向 vitest 35/35 + 执行侧 138/1492/build/practice e2e 复核；无真栈新增面。
- **596 取证 PASS（20:0x）**：报告 204 行 + 裁定；两缺陷根因/锚点已核（黑板兜底纯词袋 + 快路径无回落；确认续跑读到旧 checkpoint）。边界：582 二进制 `vcs.modified=true`（dirty overlay），`artifact_id is required` 文案不归 HEAD。后续实现卡 `CHAT-BLACKBOARD-FASTPATH-1` / `CHAT-CONFIRM-CONTINUATION-1` 候排期。
- **不做/后置**：Edu 包重建（保险备案）；Mac 移植（用户去 Mac 派）；548-2（push 后）；D3（用户审）；小修 602/591-9/591-14/591-13 暂停，等架构主线让出文件域。
## 2026-12-02 论文 582 两臂交付（18:4x）

- **今日只做 582**（用户 18:0x 确认：先完成 582 实践，修补轮做完再看）。**已完成并归档**：[582](../cards/done/2026-12-01-582-THESIS-CH3-COMPOSE-AB-1.md)（甲臂真栈 run 4 + 乙臂 DSH 裸跑；两臂同一刻谱器出谱）。
- **甲臂**：`composition_plan.save` 18:28:15（`plan_862aba5e552cafb4`）→ clip 1013 → 22 音回读；计划 palette {69,71,74,76,78} 与实际一致。会话 `chat_68a061e72bbe8ee6`；authority=full_project_access。
- **乙臂**：`armb582` 裸跑（无框架/无 Vit），22 音、16 拍、0.25 网格；隔离 grep 0。
- **刻谱**：`tools/render_score.cjs`（VexFlow 5.0.0）两臂同参数，各自 20/20 PASS；MIDI 同一转换器回读 22 音。
- **交付**：[README](../runs/582-THESIS-CH3-COMPOSE-AB-1/README.md) + 两臂 JSON/MIDI/SVG/PNG + plan.json + Vit 谱面截图。**待用户**：从两张谱里定论文第三章用图。
- **栈**：已释放（五进程停、六端口空闲）；recents / Workspace 两 XML 还原并核哈希一致。
- **过程缺陷（如实留档）**：产品「工程黑板状态」快路径会截走含「工程+完成」的消息；`waiting_confirmation` 续跑出现 `confirmation continuation is missing pending tool call`；对话面只存最终回执 —— 证据链改用 `composition_plan.save` 的 plan.json。
- **19:3x 补记（5+5 复现）**：甲 5 条音频按各自 plan 执行（A1/A2/pilot 落宫；A4 计划徵终止、系统层面属；A3 计划理由有误导致 C 宫/属）；A5 在 `composition_plan.save` 工具契约失败（无音符，单列）。乙 5 条：4 徵（听感属）+ 1 宫（case5，合理）——「默认徵、能落宫」。交接包 [CHAPTER3-HANDOFF](../runs/582-THESIS-CH3-COMPOSE-AB-1/handoff/CHAPTER3-HANDOFF.md) + zip（不入库）；下一线修补（563 第 1 项 / 566-A / 566-B / S6）。
- **后置不变**：591 P0-2 / 点选题 / 循环+鼓模板 / 软条件 / 566-B / D3 / S6 / 563 第 1 项 / 566-A；12/3 排练 1、12/4 定稿 push。


## 2026-12-01 冻结与双包（23:2x）

- **冻结 commit = `7c5061d85`**（代码 `7b18e2bcb` + s18 文案删减；用户 22:16 手测通过：「流程大概如此没有问题」）。
- **双包已产出并真栈验收**：App 包 2091 文件/1.23GB（verify PASS）、Project 包 147 文件/50.4MB（verify PASS，含冻结 YAML/素材/题库/读数 + 已绑定示例工程）、安装器 644,562,776 B（sha256 `A35DB5AA…`）。路径 `D:/Vit_DAW_handtest/_pkg/`。
- **验收中发现并修掉三个打包缺陷**（脚本修 `9b9b5cb68`）：包内运行件 mtime freshness（曾从包内启动却拉开发树内核/hub）、示例侧车位置（bound=false）、绑定 document_path 改写 + 无 BOM（BOM 致 JSON 解析失败）。修后：包内启动四进程同源、示例 `bound+hash_match`、安装/启动/卸载全通。
- **开发线解冻**：按用户方案，备份包冻结后开发可全力继续修（P0-2 答错链、点选题、循环、软条件等按 12-01 裁定后置/展后）。Surge 按「目标机预装」处理（RUNBOOK 注明）。
- **权威规则**：领取凭证=**卡文件名（卡 ID）**；数字池序仅排序辅助。编号空间（2026-11-07 早窗主管裁定修订）：主线（混音/自由态/A-F/仪器）**258–275 封块**（269–274 为 11-07 凌晨连续发卡已成事实追认，275=B3-ABLATION 本次启用；原「267–275 留空」缓冲规则作废——消歧目的已被 11-07 凌晨发卡突破，回改成本>收益，[映射表](../reports/2026-11-05-nov-three-line-execution-plan.md)在案可查旧号）；三线（乐局/编曲/生成）**276–291**（原 260–275，2026-11-06 撞号协调改号）；**292 起两线共用递增序列，发卡时以本索引登记先后为准**。
- 状态口径：todo=可领取（含挂起待触发）；doing=执行中（worktree+分支登记）；done=执行侧自验完成待主管验收；archive=裁定退出执行的历史记录（不再领取）。

## 2026-12-01 gate 快照（23:4x；展演线冻结 + Edu 单包验收）

- **整节课手测通过**（用户 22:16：「流程大概如此没有问题」）；**Vit DAW Edu 1.0 安装验收通过**（用户 23:2x）。
- **冻结 commit `7c5061d85`**；main `a9ec9b819`（其后为脚本/簿记）；未 push，候 12/4。
- **交付**：`D:/Vit_DAW_handtest/_pkg/Vit_DAW_Edu_1.0_20261201_7c5061d85.zip`（975,907,088 B，sha256 `5079B9B9…`）= 一体化安装器（962MB，内嵌 VC++/Surge/WebView2，一次 UAC，桌面快捷方式默认）+ 工程包（冻结 YAML/素材/题库/读数/已绑定示例）+ 一键脚本 + 说明。Godot 随包；**包内无 API key**（读用户级 `~/.vit/config.json`）。
- **本窗卡池收口**：580/581/585/586/587/588/589/590/591/592/593/594 全部 done（591 审计 17 条：P0×1 已修、P0×2 候用户裁定后按「不做」收口）。
- **明日（12/2）**：七步作曲实践（582）——框架一页纸 → MuseScore → 甲臂真栈 → 乙臂 DSH → 同一刻谱器出两谱；不开新开发面。
- **后置**：答错链、点选题、循环+鼓模板、软条件闭环、566-B、D3、S6、563 第 1 项、566-A、Mac 移植。

## 2026-12-01 夜窗二快照（21:3x；第四轮手测修复链收口 + 设计一致性审计出报告）

- **本轮五卡全部验收合入**：587 拆分音拖动 `f72abbaf0`（根因=拆分产生非时值相容起点，松手被时值吸附误判横向位移→重叠拒绝；修 `dragPlacementTick`）；588 实践三参照卡+真试听 `7ab689170`（22 音 C4、试听 playing、一键放入 22 音）；589 节奏音高 37→60 + 两处 wav 渲染落地 `98f5fc5f0` / `24bd26a80`（NON-SILENT）；590 展演两包组装脚本 `f51d12f4c`（RECON：dev-root 走 env、Godot 必须随包、App 包待冻结后真打）；592 听辨按小节区间 `f27913d8c`（s4 甲 start 6.0s / duration 3.0s）。
- **产品入口 = main `f27913d8c`**（agent sha256 `368F2A78DBDE` 21:28）——含 587/588/589/592；栈已释放、三文件还原核哈希。
- **591 设计一致性审计已出报告**（17 条：P0×2 / P1×7 / P2×8 + 8 项待用户裁定 + 13 项已确认一致）：`coord/runs/591-LESSON-CONFORMANCE-AUDIT-1/REPORT.md`。P0-1 已修（592）；**P0-2（默认对话面答错链缺高亮/等价题）候用户裁定**——展演演答错链则必修。
- **候用户 8 项裁定**：点选题是否进流程 / 实践二自定义原型 / 循环+鼓模板 / 软条件评议闭环 / 节奏步同高 / 「一半以上」口径 / s7 拍点形态 / 展演是否演答错链。
- 冻结判据：**用户在开发环境手测整节课通过后**才冻结并出安装包+工程包；P0-1 已在冻结前修掉，P0-2 取决于裁定。

- **593 实践三试听语义修正 PASS 合入 `7b18e2bcb`**（用户现场判定：先听《三十里铺》原旋律、参照节奏是"用的"不是"听的"）：引擎新增 `reference_melody_audio_path`（固定 ref `reference-sanshilipu-melody-v2`，材料音频映射）；webui 参照区先试听原旋律（真栈 `state=playing`）、参照节奏卡去掉试听按钮只留放进答题轨（22 音）；原旋律 wav 已渲染 NON-SILENT 并入 manifest（`b43271d7c`）。产品入口 = `7b18e2bcb`（agent `24284661F2AD…` 22:02）。
- **手测续跑**：入口含 587/588/589/592/593；用户从实践三继续到收局。

## 2026-12-01 夜窗快照（20:1x；第四轮手测卡住后的两条 P0 修复已验收，手测续跑）

- **585 讲稿谱例 0 基窗 PASS 合入 `35c2afb92`**（[卡](done/2026-12-01-585-LESSON-MATERIAL-SCORE-BARS-1.md)）：`material_score` 守卫从 1 基放宽到 0 基（课程文档/题库/读数同约定，弱起小节 index=0），修复 pitch-large-leap / contour-smooth / contour-wave 三处 400；真栈 API 三处 `(0,4)` 全 200（notes 24 / 18 / 20）。
- **586 实践二原型 PASS 合入 `5ab383a83`**（[卡](done/2026-12-01-586-PRACTICE2-PROTOTYPE-SEED-1.md)）：引擎 `StepView` additive 下发 `reference_key`/`reference_notes`（种子 7 音，与判分同源，仅 practice2）；webui 原型卡 +「放进答题轨」（空轨建片段 + insert_note×7 + 回读核对；已有内容不覆盖）+ 手法只 3 项。真栈 6/0。**未改课程文档 → 哈希不变，用户进度保留。**
- **产品入口 = main `5ab383a83`**（agent sha256 `1E710743C506` 19:59）；栈已释放、三文件还原核哈希。
- **第四轮手测其余发现（用户 19:25 报告）待修**：① 节奏例 MIDI 音高太低（GM37）——读数/MIDI/试听一起改；② `rhythm-even` 缺渲染 wav（甲试听未就绪）；③ 节拍器「随播（内核出声）」是状态标签不是入口，内核 click 属 P3；④ 自动前进加可见提示（设计行为不变）；⑤ 五线谱 0 基小节显示（归 563 同族）。均不阻断推进，明天处理。
- 582 口径已按用户「按推荐走」定：七问口径（§2 七轴）+ 一页纸产出；甲臂普通工程会话（避教学红线）；参照 = REFERENCE-NOTES.md；框架文档走消息附件；刻谱待装 MuseScore（winget，须用户批准）。

## 2026-12-01 晚窗快照（19:0x；580 + 581 已验收、R4 全量手测就绪）

- **580 右键拆音 PASS 并合入 `aed0b0e32`**（[卡](done/2026-12-01-580-SCORE-SPLIT-UX-1.md)）：lead 零栈门禁 vitest 1458 / build / 五条 e2e 全 0；真栈 9 过 / 0 败，回归 564–570 12/0、565 8/0、561/562 15/1（唯一败 = 前置步断言）。
- **581 放大 / 聚焦浮层 + 分隔条 PASS 并合入 `198ee9e91`**（[卡](done/2026-12-01-581-SCORE-FOCUS-MODE-1.md)）：零栈门禁两次复跑（vitest 135 文件 / 1473 测、build、五条 e2e、layout e2e 全 0；**首轮 journey 一次 60s 超时 = 574 既有不稳定第 3 次出现**，隔离与整包复跑均过，原始日志留存）；真栈 15 过 / 0 败（拖动 544→560、主区/谱面重排、tick rows 变化、音符数不变、无横滚、键盘 16px、本地记忆；浮层覆盖 1332×721、谱面 1282>1200、虚影 0.19px、缓冲 3 音、滚动 6769.143 还原、Esc、关闭后 apply saved）。
- **产品入口 = main `198ee9e91`**（agent sha256 `9F1661F2…`、webui dist 18:54 构建）；栈已释放、recents / Workspace 还原核哈希。
- **用户 12-01 18:2x 裁定：580 与 581 合并为一轮手测，且今晚直接走完整节课**——R4 清单已发：`D:/Vit_DAW_handtest/USER-HANDTEST-20261201-R4.md`。
- 581 之后：563 第 1 项 → S6 焦点探针 → 566-A；**566-B 等用户手测结束再合**（改乐局文档哈希）；12/2 全量 `go test ./...`；12/3 排练 1；12/4 定稿 push。

## 2026-12-01 早窗入口快照

- 用户 12-01 凌晨第三轮手测回执：「基本上都解决了」，余两条 → 已建卡并派发（`scoreedit553`，同线串行，先 580 后 581）：[580 右键拆音的命中与可发现性](done/2026-12-01-580-SCORE-SPLIT-UX-1.md)（**执行侧完成 `910392537`，02:00；lead 未验收、未合入、未刷新入口**）· [581 谱面「放大 / 聚焦」浮层 + 对话栏分隔条](doing/2026-12-01-581-SCORE-FOCUS-MODE-1.md)（A + B1；导出展后再议；**未开始**，明天续派）。零栈；e2e 18781–18785、18796。
- 用户 12-01 凌晨定口径——作曲方法 = 七步作曲框架文档，DSH 裸跑，各跑一次，两份结果刻成谱放论文第三章——已建 [582 论文第三章案例：按七步作曲框架续写《三十里铺》 vs 裸跑](todo/2026-12-01-582-THESIS-CH3-COMPOSE-AB-1.md)，**未派**：只差七步作曲框架文档的路径（不在本仓）。包 B 是装置剧本跑出来的界面样本，不是 agent 写的产物，可弃。
- 用户 12-01 凌晨裁定：**乐局通用，课程只是案例；展前不动，展后按这个逻辑重构排序**——[裁定](../decisions/2026-12-01-lesson-generic-vs-course-case.md)（含乐局逻辑 = PPT 模型：格式公开、可拿给任何 agent；用户说明效果并给素材地址，agent 按格式编排；乐局文档 = 工程的外部文档，加载即新建工程、素材全进工程包；新的一局 = 一份新文档，不需要额外代码；内部命名 `legame` 已确认。**补查：仓库里已有通用设计源线 `vit.legame_design.v0`（legamedesign → 工程包导入 → edu 运行时），是开发模拟课前做的设计；展前 lesson 线未建在其上；展后目标是两线汇合；设计源格式由 lead 按实践后的状态修补，修订草案展后做——必需的格式与自由发挥的内容分开，白页优先**）。展后线：[583 乐局通用性审计（只读，两条线）](todo/2026-12-01-583-LEGAME-GENERIC-AUDIT-1.md) → [584 返听通用试听节点](todo/2026-12-01-584-LEGAME-NODE-PLAYBACK-1.md)，均未派。
- 基线：main `5837f3cae`（代码 = `b273d1d14`；01:28 二次收口在 `9fc47e19a`）；产品入口 agent `3f5a076583e1`（12-01 01:05 构建）；栈空闲；Mac 移植预勘察（536）：用户裁定要派也是去 Mac 上派，PC 开发完毕前不派。
- 编辑器线后续不变：563 第 1 项 → 566-A → 566-B（合入等用户手测结束）。

## 2026-11-30 晚窗入口快照（18:1x）

- 用户确认：编辑器线全序派发（561 → 562 → 566-A → 565 → 564 → 566-B → 563，同线 `scoreedit553` 串行）；并行 D6-B2 S4 与 565 勘察。`decisions/2026-11-30-music-production-model-and-environment.md` 是当天的头脑风暴，不进卡池、不涉当前开发。
- **派发前核对发现 S4 与编辑器线撞实践 e2e**（实践步在对话面即 `fallback` 相位，561 / 565 / 564 都往同一文件加断言）→ 拆 S4a（listen_only 进消息流，今晚并行）与 S4b（fallback 退场，待编辑器线让出实践 e2e）。
- **已领（doing，均零栈，付费 flash-worker）**：[561 落点随时值吸附 + 重叠不切短](doing/2026-11-29-561-SCORE-DUR-SNAP-1.md)（`scoreedit553`，e2e 18781–18785）· [534-D6B S4a](doing/2026-11-27-534-D6B-LESSON-CONVERSATION-FULL.md)（`legamepersona537`，e2e 18786–18790）· [567 固定间距可行性勘察（只读）](doing/2026-11-30-567-SCORE-FIXED-SPACING-PRECON-1.md)（`scoreprobe567`）。18:3x 免费车道 `freeflash` 启动报 `provider-not-found`（环境中断），三条线改付费 flash-worker。
- **S4a 零栈腿 PASS 合入 `b25e89a53`**（[裁定](../rulings/2026-11-30-534-D6B-S4a-pass.md)）：赏析步在对话面原生呈现、无测验按钮。未做：赏析步的浏览器级 e2e（mock 走不到）→ **S4a-补 在飞**（mock 最小场景 + 断言 + 圆点前缀），补完再派 562，避免两边同时改 mock；真栈呈现留产品入口刷新窗。
- **561 零栈腿 PASS 合入 `fb15b8dec`**（[裁定](../rulings/2026-11-30-561-SCORE-DUR-SNAP-1-pass.md)）：落点随时值吸附、左键永不切短别的音、时值选择保留。未做：浏览器级 e2e → **561-补 在飞**（实践 e2e 补断言）；真栈留手测里程碑。
- **567 只读勘察 PASS 归档**（[裁定](../rulings/2026-11-30-567-SCORE-FIXED-SPACING-PRECON-1-pass.md)，[报告](../runs/567-SCORE-FIXED-SPACING-PRECON-1/REPORT.md)）：固定间距可行（排版后覆盖位置点 x，真浏览器实测逐像素相等）；实施做法与「3 小节及以上每行 2 小节」的布局裁定已写入 [565](todo/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md)。
- **S4a-补 PASS 合入 `447cfb6e3`**：赏析步浏览器级 e2e（mock 加可选起始参数，缺省场景不变）+ 圆点标签按步种给前缀。S4a 的未做项收口。对话线续派 **S5-lite 在飞**（两档宽度溢出探测与截图存证；token 重构展后）。
- **561-补 PASS 合入 `b4ce79436`**：实践 e2e 补 561 新行为的 5 条断言。编辑器线续派 [562 刷新后找不到本题片段](doing/2026-11-29-562-LESSON-ANSWER-CLIP-RELOAD-1.md)（`scoreedit553`，在飞；主管倾向乙：新增只读接口，不碰 ui/state 热路径）。main `b4ce79436`；产品入口未刷新。
- **S5-lite PASS 合入 `a816f5a62`**：对话面两档宽度（1440×900、1280×800）溢出探测 e2e——七状态 × 两视口零溢出，CSS 未动；D6-B2 验收 §三.5 的零栈证据补上。对话线转做 563 第 2 项只读勘察（`go vet ./internal/harness` 既有失败）；**S4b 待编辑器线让出实践 e2e**。
- **563 第 2 项 PASS**（[卡](todo/2026-11-29-563-LESSON-EDITOR-HYGIENE-1.md)）：`go vet` 的两条既有失败是 unsafeptr 分析器对 syscall 映射地址转指针的保守报警，非缺陷；主管在 main 上亲验 `-unsafeptr=false` 后 exit 0，验收门禁的 vet 已改用该开关。展后另开小卡换 `syscall.SyscallN` 恢复默认 vet。563 第 1 项（占位文案）仍留编辑器线。
- **562 零栈腿 PASS 合入 `a6d30bc67`**（[卡](done/2026-11-29-562-LESSON-ANSWER-CLIP-RELOAD-1.md)）：新增只读接口 `GET /agent/lesson/answer_clip`，实践步进入时查一次。
- **里程碑完成（19:22–19:45，栈 = lead，已释放）**：**产品入口 = main `76480cc99`**（agent `bed2e95d…`、webui dist 19:42；旧入口留存 `VitAgent.pre-refresh-20261130.exe`）。真栈终验 **16 过 / 0 败**（561 吸附与重叠、[568](done/2026-11-30-568-SCORE-SELECT-SHIFT-1.md) 点选不动、[562](done/2026-11-29-562-LESSON-ANSWER-CLIP-RELOAD-1.md) 刷新「保存并切换」后仍绑定且 `answer_clip` 恰一次 found、音高相位仍绑定）；另 S4a 赏析步回看路径 7 条、S1 成曲 / S2 收局 8 条全过。568 是第一轮真栈核对查出的（「选中信息」行撑高工具栏使谱表下移 46px，点选即改音高），已修并合入。
- 栈空闲，**交用户手测包 A 第二道起**（清单 `D:\Vit_DAW_handtest\USER-HANDTEST-20261130.md`）。真栈弄清的一条语义：「写入内核」不保存工程文件，刷新后选「直接切换」会丢未保存的片段，须选「保存并切换」。
- **用户手测回执（20:0x，「大部分都解决了」）与七点裁定**：[裁定记录](../decisions/2026-11-30-handtest-feedback-evening.md)。新卡：[569 时值面板只管下一个音](todo/2026-11-30-569-SCORE-PALETTE-INPUT-ONLY-1.md) · [570 休止工具 = 输入休止](todo/2026-11-30-570-SCORE-REST-TOOL-1.md)（编辑器线，排在 565 → 564 → 569 → 570；564 并入「空格 = 空一格」）；[571 重进工程滚到当前步](doing/2026-11-30-571-LESSON-CONV-REVEAL-CURRENT-1.md) · [572 圆点摘要节选化](doing/2026-11-30-572-LESSON-DOT-SUMMARY-EXCERPT-1.md)（对话线，在飞）。**候用户**：S4b 展前还是展后。**565 零栈腿 PASS 合入 `2dece1489`，但真栈验收 FAIL → 返修中**：实际画出的音符比虚影 / 位置点偏右 89px（C1 覆盖把 `noteStartX` 加了两次；零栈测试是同一公式互比所以全绿）。**产品入口已退回用户手测过的 main `76480cc99`**（备份 `D:\Vit_DAW_handtest\_bin\good-76480cc99\`），返修并真栈复验之前不再刷新。**S4b 用户裁定展后做。** 566 与 D3 改乐局文档，合入须等用户当晚手测结束。
- **571 / 572 零栈腿 PASS 合入 `dbf91a480`**：重进工程时对话流滚到当前步；圆点摘要卡改为节选该步的真实内容（截图 `coord/runs/HANDTEST-20261130/572-preview/`）。**571 真栈 PASS**（成曲相位包首屏见成曲卡、靠底差 0px）。
- **第二轮真栈核对（21:08–21:27，main `f54b4781a` = 565 返修 + 564 / 569 / 570）**：564 / 569 / 570 目标达成并归档（右键拆音、默认菜单被拦、撤销重做、空格空一格、时值只管下一个音、休止定位），561 / 562 / 568 回归 16 过。**但抓到两处，产品入口已回退到 `76480cc99`**：① 564 的 pointerdown `focus()` 把编辑器滚进可视区，每道子题第一次点击音高低 15 个音级（P0）→ [573 修正](doing/2026-11-30-573-SCORE-TOOLBAR-FOCUS-1.md)（含工具栏按钮抢焦点的修复）；② [565](doing/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md) 返修后音符位置正确，但位置点随内容变，悬停第 4 拍的虚影偏右 12.9px → 第二次返修。两处当晚都已修并合入（573 修正 `802c963f5`、565 返修二 `edad833c7`，合入 `2ddfd71c5`）。
- **第三轮真栈（21:58–22:05）：产品入口 = main `6d78ad58e`**（573 修正 + 565 返修二 + 564 / 569 / 570 / 571 / 572）。通过：每道子题的第一次点击音高（D5，页面不滚动）、工具栏按钮后的键盘、564 / 569 / 570 共 12 条、561 / 562 / 568 回归 16 条；[573](done/2026-11-30-573-SCORE-TOOLBAR-FOCUS-1.md) 归档。**栈空闲，交用户第二轮手测**（清单 `D:/Vit_DAW_handtest/USER-HANDTEST-20261130-R2.md`）。**565 三次返修后 PASS 归档**：用户选「今晚继续修」→ 返修三（谱面宽度与竖滚动条解耦，合入 `835212244`）→ lead 真栈复验 5 次全部 0.00–0.01px、四种内容状态下谱面宽度恒 658（[裁定](../rulings/2026-11-30-565-SCORE-GHOST-WYSIWYG-1-pass.md)）。**用户第二轮手测回执（22:3x）**：① 小节看不清 / 窗口超了（候用户截图）；② 音符超出小节线 → [576](doing/2026-11-30-576-SCORE-LAST-SLOT-BARLINE-1.md)；③ 进入下一道子题编辑器没刷新 → [575](doing/2026-11-30-575-PRACTICE-STEP-REBIND-1.md)（P0：`PracticeStep` 挂载无 key，同一实例跨步复用；lead 只读现场确认）。两条都在编辑器线在飞。**产品入口 = main `835212244`**（23:11 构建）。另开 [574](todo/2026-11-30-574-E2E-JOURNEY-SNAPSHOT-TIMING-1.md)（journey e2e 不稳定第二次出现，P2）。
- 基线：main `8478d51d5`；两个 worktree 已快进。栈空闲（18:05 核对进程零、端口零；recents 与 Workspace 两 XML = 11-29 基线哈希）；产品入口仍 = main `8a2a44273`。名册见 `agents/ROSTER.md` 末节。
- 下一手测里程碑：561 + 562（+565）合入并刷新产品入口、lead 真栈核对（含刷新路径）之后——包 A 第二至第四道子题。

## 2026-11-29 晚窗入口快照（18:3x）

- 用户确认四项（[裁定记录](../decisions/2026-11-29-evening-dispatch-confirmations.md)）：550 预算 6 run 与路线「A 先行、B 中期」；546 B 节措辞；D6-B2 三项设计（收局回看用 `/agent/lesson/summary`、listen_only 同知识点入流不带测验按钮、scoreworkbench.css 不收口）；当晚做基线手测。
- **晚窗收尾（22:5x）**：在飞无。**产品入口 = main `8a2a44273`**。今晚合入：546 B/C、551、552（含返修）、556、553、554、555、557、558、559、560、D6-B2 S1 / S2 / S3；550 PASS → 535 收口；548 第一步 PASS。真栈：lead DOM 核对五轮（末两轮 18 过、19 过 / 0 败）+ 第二道子题端到端；用户手测三轮。
- **明日首排（todo，用户 23:0x 已确认交互模型）**：[561 落点随时值变粗 + 重叠不切短](todo/2026-11-29-561-SCORE-DUR-SNAP-1.md) · [565 悬停虚影必须是落点](todo/2026-11-29-565-SCORE-GHOST-WYSIWYG-1.md) · [564 右键拆音 + Ctrl+Z](todo/2026-11-29-564-SCORE-SPLIT-UNDO-1.md) · [562 刷新后找不到本题片段](todo/2026-11-29-562-LESSON-ANSWER-CLIP-RELOAD-1.md) · [563 遗留小项](todo/2026-11-29-563-LESSON-EDITOR-HYGIENE-1.md)；· [566 时值面板与网格由数据声明 + 全时值面板](todo/2026-11-29-566-EDITOR-GENERIC-PALETTE-1.md)（**用户 23:2x 认可原则：编辑器通用，题目只负责激活 / 停用**；可排）。gate 报告：[2026-11-29-gate-evening.md](../reports/2026-11-29-gate-evening.md)。
- **558 编辑器出现时滚入视野 PASS 合入 `085854201`**（[卡](done/2026-11-29-558-SCORE-EDITOR-REVEAL-1.md)）；**557 本地音符编号冲突 PASS 合入 `88e10655e`**（[卡](done/2026-11-29-557-SCORE-LOCAL-ID-1.md)）。**免费车道今晚额度已尽，执行走付费 Flash。**
- **553 / 554 / 555 零栈 PASS 合入**（`0e27c9157` / `b173617bc` / `27a58c937`）：答题区画全、落点吸附、光标逐音输入、悬停预览、时值面板按网格、四工具、清空、提交即写入并提交、题面挂步面顶部。**产品入口已按 `27a58c937` 刷新**（旧入口留存为 `VitAgent.pre-refresh-20261129.exe`）。**真栈 DOM 核对第一轮**（lead，手测包副本）：16 步 12 过；败因 = 既有缺陷 557 + 核对脚本三处；修后重跑为手测里程碑的放行条件。**免费车道今晚额度已尽，执行走付费 Flash。**
- **556 实践步题面零栈 PASS 合入 `9c61487c8`**（[裁定](../rulings/2026-11-29-556-LESSON-EXERCISE-STATEMENT-1-pass.md)）：六步题面进乐局文档并透传到前端，组件未挂载（由编辑器线挂）；措辞待用户过目（[原文](../runs/556-LESSON-EXERCISE-STATEMENT-1/EXERCISES.md)）；文档哈希已变。
- **552 装置卫生零栈 PASS 合入 `32065c2a3`**（[裁定](../rulings/2026-11-29-552-LESSON-DEVICE-BIND-1-pass.md)）：出包自动绑定乐局文档、`-LlmLeg` 请求存证落 run 目录、答错反馈改为「不编造判分 + 不泄露答案」。19:55 真栈出包发现 A0b 断言形状不符 → 返修（两步断言）合入 `bd45e43e1`，20:05 真栈复核通过；手测包 `D:\Vit_DAW_handtest\LESSON-EDIT-HANDTEST-2\run_20261129_200507`（绑定好，停在实践一 brief）。
- **534-D6B S3 零栈 PASS 合入 `1f2bc5baa`**（对话面缺省开，`?lessonSurface=panel` 为 kill switch；journey e2e 一次不稳定已登记，复跑与 run-all 8/8 为绿）。
- **编辑器线已派**：用户 19:2x 接受调研结论与 12 条交互规则（「按照调研后的结论进行修理然后再进行手测」）。排队：[555 工具图标化 + 清空 + 提交即写入](todo/2026-11-29-555-SCORE-TOOLS-SUBMIT-1.md)（同线续派）。下一手测里程碑 = 553–556 合入并刷新产品入口之后。
- **550 PASS、535 收口**（[裁定](../rulings/2026-11-29-550-LESSON-LLM-LOOP-REVERIFY-1-pass.md)）：首轮 19:03 三个 run 行为面全部达标；用户裁定 run 2 的答错反馈表述合格（装置词表判断太严）→ 按 3/3 通过；余 3 run 不用；A3 / B 不派。
- **基线手测结论**：编辑器能开，但空片段只画一小节（`render.ts:308` 登记多年的已知边界）+ 落点十六分吸附致半格起音；用户指出实践步**没有题目**。用户要求先做编辑器交互规范化设计、讨论清楚再动手——**未发编辑器修补卡**。调研摘要 `runs/SCORE-EDITOR-UX-RESEARCH-1/DIGEST.md`。详见 [534-D6B](doing/2026-11-27-534-D6B-LESSON-CONVERSATION-FULL.md)。
- **534-D6B S1+S2 零栈 PASS 合入 `08d4a6849`**（成曲两版、收局入对话流；真栈证据留栈窗）；S6 排在编辑器修复之后。
- **546 整卡 PASS 合入**：A 节 `45d90f9a9` + B/C 节 `dd3b9135c`（纪律段五处措辞 + ruleset v5→v6；[卡](done/2026-11-28-546-LESSON-DISCIPLINE-REVISION-1.md)）；真栈复验走 550，前置已满足（独立二进制 `VitAgent-550.exe`），候用户基线手测释放栈。
- **548 第一步 PASS**（[裁定](../rulings/2026-11-29-548-HTTP-ANSWER-FACE-1-step1-pass.md)，只读审计：带答案字段出口 5 个、webui 不依赖、事件流干净）；**第二步展后再做**，触发 = 12/4 push 之后（[卡](todo/2026-11-28-548-LESSON-HTTP-ANSWER-FACE-1.md)回 todo）。
- **真栈**：空闲（19:05 释放并复核）。550 已 PASS；下一步刷新产品入口（含 551、537、D6-B2 S1+S2）→ 真栈复验工程内「加载乐局文档」→ 用户手测 537 三条。
- **基线手测首次打开被打断（18:29）**：包内工程无 `binding.json`（装置零 LLM 腿不绑定 → [552](todo/2026-11-29-552-LESSON-DEVICE-BIND-1.md)，550 后做）；用户改用工程内「加载乐局文档」触发宿主打开链与旧启动页（D1 漏改调用点 → [551](done/2026-11-29-551-LESSON-LOAD-ENTRY-PURPOSE-1.md)）。lead 18:36 手工补绑定，用户重新手测。
- **551 零栈腿 PASS 合入 `6ffe44e35`**（[裁定](../rulings/2026-11-29-551-LESSON-LOAD-ENTRY-PURPOSE-1-pass.md)）：工程内「加载乐局文档」的 choose_file 带 purpose，不再走打开工程链；**真栈复验留产品入口刷新窗**。
- main `a27b5454e`；栈占用前核对（18:0x）：进程零、六端口全零；手测前快照 `coord/runs/HANDTEST-20261129/`。

## 2026-11-28 晚窗收尾快照（22:0x）

- **535** [LESSON-LLM-LOOP-REALSTACK](doing/2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md)：四轮复验后 **1/3 停损上交，预算 9/9 用尽**；六处缺口已修合入；候用户裁追加预算与下一步路线（gate 报告 §三）。
- **修复链（done，裁定入库）**：[539 取证](done/2026-11-28-539-LESSON-LLM-LOOP-FORENSICS-1.md) → [540 工具面 / 纪律段](done/2026-11-28-540-LESSON-CHAT-WIRE-2.md) → [541 只读闸](done/2026-11-28-541-LESSON-TOOLS-READONLY-GATE-1.md) → [542 投影](done/2026-11-28-542-LESSON-CONTEXT-PROJECTION-1.md) → [543 去答案](done/2026-11-28-543-LESSON-TOOL-RESULT-REDACT-1.md) → [544 循环语义取证](done/2026-11-28-544-LESSON-CHAT-LOOP-FORENSICS-1.md) → [545 终答闸门豁免 + 口语免修复](done/2026-11-28-545-LESSON-FINAL-GATE-EXEMPT-1.md)。
- **537** [LEGAME-PERSONA-1](doing/2026-11-28-537-LEGAME-PERSONA-1.md)：零栈腿 PASS 合入 `f940316e9`；装置腿 `0bd98b4a5`；**真栈腿 4/4 PASS**（`coord/runs/537-REALSTACK-1/`）；候基线手测后刷新产品入口与用户手测三条。
- **533-D3**：18 块写完（分支 `518446405`，未合），[对照稿](../decisions/2026-11-28-d3-full-script-draft.md)候用户审。
- **538** D6B-PRECON-1 PASS（done）；D6-B2 11/29 起由 537 同一 owner 续做。
- **基线手测**：工程已备（`D:\Vit_DAW_handtest\LESSON-EDIT-BASELINE-1\`），栈台账首行为该预留。
- gate 报告：[2026-11-28-gate-evening.md](../reports/2026-11-28-gate-evening.md)。
- **新发（todo）**：[546 话术清理与纪律段修订](todo/2026-11-28-546-LESSON-DISCIPLINE-REVISION-1.md)（A 节已合入 `45d90f9a9`；**B 节措辞候用户过目**）· [547 续轮按当前句判定（A1）](done/2026-11-28-547-LESSON-CONTINUATION-TURN-1.md)（零栈 PASS 合入 `45d90f9a9`，真栈待 550） · [548 HTTP 回执去答案（先核后修）](todo/2026-11-28-548-LESSON-HTTP-ANSWER-FACE-1.md) · [549 e2e 工件移出跟踪](done/2026-11-28-549-E2E-ARTIFACT-UNTRACK-1.md)（**PASS**，squash 合入 `77fa484a3`）· [550 教学环复验新预算](todo/2026-11-28-550-LESSON-LLM-LOOP-REVERIFY-1.md)（**候用户确认预算**）。

## 2026-11-28 晚窗入口快照（18:2x）

- **用户更正（18:1x）**：11-27 手测只覆盖试听、文字输入、选项选择；**五线谱编辑未测**。「实践步五线谱编辑」列为 D6-B2 改动前的基线手测（535 释放栈后做），并进 12/2 全量手测。
- **535**：装置腿已合 main `dc118ba31`（原「验证后再合」经用户确认改为先合再跑）。**正式轮（18:37–18:39）：2 run 均 consent 阶段失败（装置分类 llm_behavior），同形态连败止损，第 3 轮未跑（0/2）；不重跑，失败轮取证中**；拆栈 lead 独立复核一致。卡在 doing。
- **537** [LEGAME-PERSONA-1](doing/2026-11-28-537-LEGAME-PERSONA-1.md)：**零栈腿 PASS 合入 `f940316e9`**（[裁定](../rulings/2026-11-28-537-LEGAME-PERSONA-1-pass-zerostack.md)；含返工四项与 D6-B S0）；真栈腿（装置扩展 + 真模型 3 条对话）与用户手测三条未做。
- **533-D3** [TEACH-WORDING](doing/2026-11-26-533-D3-TEACH-WORDING.md)：18 块已写完（分支 `518446405`，未合 main），结构核对通过；[对照稿](../decisions/2026-11-28-d3-full-script-draft.md)候用户逐块审（事实修正 8 / 存疑 4）。
- **538** [D6B-PRECON-1](done/2026-11-28-538-D6B-PRECON-1.md)：**PASS**（[裁定](../rulings/2026-11-28-538-D6B-PRECON-1-pass.md)）；分片序 S0→S1→S2→S6→S3→S4→S5 采纳；listen_only 呈现面候用户裁决。
- **基线手测**：实践步五线谱编辑工程已备（`D:\Vit_DAW_handtest\LESSON-EDIT-BASELINE-1\`，装置 run_20261128_191037 exit 0），栈台账预留（lead），候用户手测。
- **539** [LESSON-LLM-LOOP-FORENSICS-1](done/2026-11-28-539-LESSON-LLM-LOOP-FORENSICS-1.md)：**PASS**（[裁定](../rulings/2026-11-28-539-LESSON-LLM-LOOP-FORENSICS-1-pass.md)）——535 连败定性为产品接线缺口：真实聊天路径上模型工具面无 `lesson.*`、教学环纪律段与 `lesson_context` 均未到达（`/agent/invoke` 直调 PASS 不代表聊天路径可达）。
- **540** [LESSON-CHAT-WIRE-2](doing/2026-11-28-540-LESSON-CHAT-WIRE-2.md)：修复卡（P0），`lessonwire540`（免费车道）——工具面恒在集（按会话状态与相位）+ agentloop 入口注入 + 纪律段 + 披露测试先红后绿；修后重跑 535 的 3 轮。
- **串行关系**：537 与 534-D6B 共用对话组件文件域，D6-B2 明天起由 537 同一 owner 续做；栈本窗仅 535 占用。
- **坑**：e2e 默认 mock 端口 7878/7879/7880 与真栈重合，真栈窗内跑 e2e 须用 `E2E_MOCK_PORT` 改端口。
- **簿记债已清**（11-28）：DOC-LOAD-1 / PANEL-SYNC-1 / TEACH-CONTENT-532-1 补追认裁定归档 done（合入 `6a96e7a9d` / `0e938e87a` / `b47f3185a`）；E2-STACKWINDOW-1（532 窗口组织卡）用户段未完，留 doing。

## 2026-11-28 下午待开工

- **537 乐局展开与人设对话**：[LEGAME-PERSONA-1](todo/2026-11-28-537-LEGAME-PERSONA-1.md)（用户确认问法与人设范围，待下午开工领取，卡内附手测）。

## 2026-11-27 晚窗快照（D6 转正 + 两条零栈执行线）

- **用户更正**：D6 乐局对话化是展演内容本体，必须在展演前完成；「不必全量」只指 Mac 移植，输入控件与 O1 乐谱卡留展后。裁定档 `decisions/2026-11-27-d6-pre-exhibition-correction.md`（取代 11-27 上午裁定中「D6 只做 token 级、排练 1 之后」一行）。
- **D6 拆卡**：`done/2026-11-27-534-D6A-LESSON-CONVERSATION`（已合入 `8e5525bb`；会话面/纯圆点/渐进披露，开关 `?lessonSurface=conversation`，默认旧面板）；`done/2026-11-27-534-D6B1-LESSON-EMBEDDED-PANEL`（已合入 `0ee01566`；实践步无壳嵌入，时间轴保留）；`todo/2026-11-27-534-D6B-LESSON-CONVERSATION-FULL`（11/29–12/2：成曲/收局 + 快照/摘要入口 + 默认开 + 真栈证据）。
- **AB 实验（done，验收 PASS）**：`done/2026-11-27-LESSON-TEACH-EXPRESSION-AB-1`；运行 16 段、有效 15（A 7/8 + B 8/8；A4r1 播放承诺裁 `unsupported_claim` invalid）；结论=**不采用 B 型**、修提示（A 型具体动作 + B 型去稿味 + 禁播放承诺/资产 ID/稿子元话语）。裁定 `rulings/2026-11-27-LESSON-TEACH-EXPRESSION-AB-1.md`，工件 `runs/LESSON-TEACH-EXPRESSION-AB-1/`。
- **D1（done，验收 PASS）**：`done/2026-11-26-533-D1-LESSON-YAML-PICKER`；主仓 `27efdb074` → merge `0354e662`，前端仓 `456d3d8` → merge `f3b410c`（pc463-godotrefresh）。launcher 52/52、build、cmake、ctest 3/3 全 0。真对话框目视与 **D2 复验**留明天真栈窗。
- **535 装置**：`llmloop535` 在跑（零栈实现 `--llm-leg` + 本地桩负例），真栈运行留明天窗口；DOM/CDP 相位在窗口补。
- **今晚后续（19:0x）**：`LESSON-NEWPROJ-COLLIDE-1` **done**（`2fe31389`）；`LESSON-LLM-WIRE-1` **done**（`e4060af2`）；`LESSON-OPEN-PARENT-1` **done**（`7e4978456`）；`534-D6B1-RAIL-2` **done**（`7e4978456`）；`533-D5`/`533-D2` 用户真栈手测 **PASS**。
- **19:2x gate（PASS）**：用户旅程通过；8 卡合入；栈 teardown 全零 + recents/Workspace 还原亲证。报告 `reports/2026-11-27-gate-evening.md`。535 正式 3 轮留 11/28 上午；内容方向 **A+C**（裁定 `decisions/2026-11-27-lesson-content-a-plus-c.md`）。
- **深夜续段（20:00–02:00）**：`533-D4-min` **done**（`cad3af863`）；`LESSON-LLM-OPENER-1` **done**（C 层 `b8a759d47`，提示词 v2 `506f4fd9a`）；用户确认 v2 可用；栈 02:04 复核空闲。明日：535 正式 3 轮 → D3 21 页全量 → D6-B2。
- **台词归属**（用户确认）：本轮 YAML 作者稿当台词 + LLM 接追问；LLM 现场说开场不在本轮。
- **顺序修订**：11/27 晚 D6-A ✅ + AB ✅ + D1 ✅ + D6-B1/535 装置在跑 → 11/28 真栈窗（D1 手测 + D2 复验 + 535 + D5 出声）→ 11/29–12/1 D6-B + D4-min + 5 轨 → 12/2 手测 → 12/3 排练 1 → 12/4 定稿 push。
- **栈**：空闲（11-27 18:0x 核对：无 Vit/Godot 进程）。工作树有两个内核运行态 XML 改动（Settings/default_project），不提交、不动。

## 2026-11-27 展演排期快照（12/15 · Mac）

- **用户裁定**：展演 12-15、Mac 现场 + PC 录播、内容=模拟课；push 候开发完成（12/4 必做定稿即推）；乐谱卡与输入控件非展演必要项，进度快才做。裁定档 `decisions/2026-11-27-exhibition-dec15-plan-ruling.md`。
- **卡池状态（11-27 11:5x 更正）**：主管上午未经用户授权派出了 4 个子代理（D1、D4、535 装置、536 勘察），已按用户指令全部停止、登记收回；**卡池无在飞卡**。`533-D1`、`533-D4`、`536` 回到 todo 可领；`535` 在 todo；`533-D5`（doing，修复已提交 `b7edf8198`，待真栈出声后验收）。
- **半成品**：D1/D4 的 worktree 里留有未提交、未验证的改动（见各卡「领取」节），续任者自行决定用或弃。今晚由 DSH 继续；主管不再自行派发。
- **新卡**：`535 LESSON-LLM-LOOP-REALSTACK`（真 LLM 教学环真栈验证；跑前口径已成文）。
- **11-27 下午独立实验**：[LESSON-TEACH-EXPRESSION-AB-1](todo/2026-11-27-LESSON-TEACH-EXPRESSION-AB-1.md)，高二「同音反复」讲解方式 A/B 共 16 段真实 LLM 对话，待执行侧领取。结果供 533-D3 和 535 使用。
- **顺序**：535 → D1(+D2) → D4-min → D5/B 版听感 → 5 轨疑点 → 12/3 排练 1 → 12/4 定稿 push。

## 2026-11-26 晚窗 gate 快照（课程线主线）

- **排序裁定（11-26 深夜）**：展演优先——D5→D1→D2→D4→D3→D6→展演前验证；输入控件/乐谱卡等新方向排展演后（草案 `decisions/2026-11-26-input-parts-and-output-widgets.md`）。新增 `2026-11-26-534-D6-LESSON-VISUAL-DESIGN`（todo）。

- **用户手测跑通**：「新建乐局 → 讲稿卡（图/文/要点/听点/谱例/试听/易错）→ 继续出题」链路成立（用户原话「如实跑了起来」）。栈已释放。
- **本窗合入 6 张**：LESSON-DOC-LOAD-1（P1）、LESSON-TEACH-CONTENT-532-1（P3a 内容）、TEACHLOOP-PROMPT-1（ruleset.v5）、VERSIONB-ARRANGE-1（B 三轨编配）、LESSON-PANEL-SYNC-1（面板相位轮询）、LESSON-TEACH-IMAGE-1（教材图端点+渲染）；主管另补 P2 接线（lesson_context 注入 + lesson.* 工具面）与图片管线断点（TeachBody.Images）。
- **真栈 PASS 证据**：gate 未绑定/hash 变化/重载；s1 讲稿卡（谱例 15 音 + 2 试听 + 教材图 naturalWidth=904）；`lesson.enter_quiz` 工具→面板 3s 自动出题。
- **手测缺陷 5 张（todo，明日首排）**：`2026-11-26-533-D1-LESSON-YAML-PICKER`、`-D2-LESSON-CREATE-STARTPAGE`、`-D3-TEACH-WORDING`、`-D4-REDO-SEMANTICS`、`-D5-QUIZ-AUDITION-GREY`。
- **待验证**：真 LLM 对话轮（agent 征询+enter_quiz）；B 版真机渲染听感；测试工程 5 轨疑点；push 仍候开发完成。


## 2026-11-26 早窗发卡（524–530）

- 早检：`go test ./internal/... -count=1` 全绿 exit 0（brief 建议项完成）；栈空闲；D 盘 290G 余。
- **合入三张**：524 装配小卡 `af3cc8e8`（517+522 server 注入；主管双复跑）；529 shadow 透传 `2f3ae047`（四键白名单 fail-honest；链路亲核）；526 尾工 goal1+3 `d86fc084`（三场景 e2e 8/8+1145+build；e2e 一次环境时序单败经隔离+整包双复跑定谳环境非代码）。
- **525 停止→解堵链**：停止正确（主管亲核三锚点）——产品缺口实锤：shadow Summary 丢弃 music_context（485 披露 webui 不可达）、click 态内核不披露。**528 内核披露（kernclick528，在飞）**；529 已合入。528 合入后 525 按原契约重发（beatpad525 续用 wt_pc525）。
- **527 W-5 成曲两版对比**：契约冻结+实现步 **PASS 合入 `62eab688`**（24 文件 +4773：versions 端点/lessonrender 新包含真 TrackNotesReader〔D6 解堵 E4〕/webui versionsReady 换线/e2e 13 章节；主管复跑 Go 四包+vitest 1148+build+e2e 8/8 全 0）。真栈腿 **整腿 PASS**（2026-11-26 午前 run5 ALL GREEN：双版 NON-SILENT/E8 落记录/幂等零 mutation/失败诚实/teardown 逐轨==写前账；五轮修复链=装置×2+产品×2 全闭环；**EP 1 在位出声证→459 证活表回填**；[REALSTACK-RESULT](../runs/LESSON-FINALVERSION-1/REALSTACK-RESULT.md)）——**527 整卡收口**。
- **530 LESSON-TEACH-MATERIAL-1 已 PASS 合入 `38eb0137`**（TeachPayload 瘦身载荷 P5 负例+manifest 缝+19 wav 资产+材料卡+e2e；主管复跑全门全 0；真栈听感留 532）。**531 e2e 稳定性取证卡已 PASS 合入 `ed408ec0`**（三重根因：锚点竞态/disabled force-click 静默丢失/vite re-optimize reload；R1-R3 加固断言语义零改动；修后触发姿势零败；同型 7 场景低危债登记）。
- 候用户（沿 11-25 晚 gate）：对账三处+count=3 终认；push origin（main 领先 350+）；D-5+E-2 真栈窗需用户在场（成曲音色听感+试听出声+S7 拍点+分账+A3/A4 断言+528 披露断言+527 真栈腿如未提前跑）。

## 2026-11-25 晚窗②入口快照（18:11–22:05 gate 收口）

- **本窗终态：24 卡全部合入（500–523）**——500 测试日志、502 整卡（草案+落位 `e9c79964`，用户定甲版）、503 课程勘察、504 M-5 真栈 PASS（**清单 P3 达成**）、501 A 腿 PASS+511/516/522/509/512/513/515/505/506/507/508/514/517/518/519/521。**三个生产缺陷修复**：452 promote 单位错（`d755adbb`）、485 跳段拍号（`8639528f`）、509 chat 白名单缺行（`5faebd0b`）。**P1 材料门达成**（用户听核 19/19 旋律全过，听核页 127.0.0.1:8123）。B 腿五轮终记=模型行为面开放项（工具面与治理链全证通，`coord/runs/PLAN-REALSTACK-TAX-1/B-LEG-SUMMARY.md`）。
- **课程线进度**：18 张拆卡已发 17 张、合入 15；520 面板整卡合入 `bb138056`+523 修复 `bbb9aee2`（截止线达成）。**未发**：W-3 节拍器统一、E-1 余下场景（随 520）、W-5 成曲对比、D-5 音色 craft、E-2 真栈集中腿、装配小卡（517/522 的注入行）。
- 用户裁定本窗：验收清单七点都按默认；今晚开真栈窗；Logs 清理（4.3GB→970MB）；502=甲版；S19=内核重渲双音色；K-1=路径 1（主管）；对账三处以复算为准候用户终认；G4 大跳≥2 口径 v0 采纳。
- 栈：空闲（B 腿 legB5 收口后释放；teardown 全零+recents 零漂移全程）。main 领先 origin 约 350+（push 候用户）。产品入口 agent/bin/VitAgent.exe=今晚 main；内核=515 修复后构建。
- gate 报告：[2026-11-25-gate-evening2](../reports/2026-11-25-gate-evening2.md)。候用户：对账三处+count=3 终认；push origin。下一轮首排见 gate §四。
- 验证终态：Go 全量 109 包绿；webui vitest 1144+e2e 8/8+build 绿；内核 ctest 19/19。

## 2026-11-24 晚窗入口快照

- **下一会话先读 `../decisions/NEXT-SESSION-BRIEF.md`**（更新到本窗收尾状态）；本节只作索引。
- 主线：模拟课课程设计。**已定稿（2026-11-24 晚）**——裁定档 §八至§十（板块二、板块三、按小节切换拍号、板块四只讲不设题、实践与收局六点、读数两处定案）。下一步：按导师面板这节课重写验收清单 → 统一拆实施卡 → 端到端自动测试。
- 材料：批量转写只对上了音高数字。读数在 `../runs/LESSON-READINGS-1/readings.yaml`（附 91 张取证图）；可按读数使用的 19 条（482 的 5 条 + 488 的 14 条 `_v2`），**全部未听核**；读数已无存疑项（两处由用户看图裁定）。
- 按小节切换拍号：已合入 485（内核拍号表命令）、486（谱面卡按小节画线）、487（Go 侧读拍号）、490（agent 工具面）、491 与 492（弱起：材料标记、Go 侧、谱面卡）。**真实内核行为与真实材料链均未验**。未发：M-6 课程接线、M-3 节拍器统一走内核、M-5 真栈烟测。勘察 `../runs/METER-CHANGE-RECON-1/REPORT.md`。
- **gate（11-24 晚窗）**：[gate 报告](../reports/2026-11-24-gate-evening.md)。本窗合入 482–493 共 12 张，全部 PASS、全部零栈（487、490 带 go vet 基线偏差；482、486、492 各经一轮纠偏）。22:20 之后续做：课程设计定稿、读数两处更正（`f011d132`）、`pc459` 日志清理、**494 作曲计划存储 PASS 合入 `03abfdf5`**（本窗共 13 张）。零点后又合入 494、497、496、499、495、498（见下面「作曲线」一行）。**卡池无在飞卡**。补记见 gate 报告 §九。下一轮首排见简报。
- D 盘：21:07 写满（主管的验收构建目录叠在未清的旧工作树上），清理后 285 GB；见 [清理记录](../reports/2026-11-24-disk-cleanup.md)。用户规则：D 盘内容不可移到其他盘，过期记录直接清。
- 候用户（其余）：验收清单的 7 个点与第 21 项（见 `../PENDING-DECISIONS.md`）；真栈窗时机（积压：重建内核与 agent、M-5、501、材料谱面卡、材料听核、耳朵门、渲染面烟测）；主检出 `VitApp/Workspace/Logs` 4.3 GB（其中约 1.24 GB 是测试写的 agent 日志）是否清。
- 栈：空闲（本窗未启栈）。main 领先 origin 约 301（push 候用户裁定）。产品入口的 `agent/bin/VitAgent.exe` 落后于 485 起的合入，放行手测前先重建。最终 main 上的 Go 全量测试 105 个包全部通过（`74f71f36`）。
- 名册里 inactive 旧行的 worktree 多数已移除（分支保留；未提交内容在 `D:/Vit_DAW_backup/worktree_salvage_2026-11-24/`）。
## 2026-11-23 晚窗入口快照

- 最高优先级（2026-11-22 用户裁定）：展演线冲刺 → 展演内容测试跑通 → Mac 移植；论文移出本线。
- 474/475 勘察 **done**（2026-11-23 晚窗 PASS）：474 J1–J10 全部为部分或缺失（J6/J7 缺失），**R1 契约×产品结构冲突候用户裁定**（`../PENDING-DECISIONS.md` 2026-11-23 条）；475 §9 12 行证实 7/部分 4，canary 11 步中 7 步现有工具可做，硬挡 = 多轨 MIDI 导出与 plan 工件。
- 晚窗已合入：476 描述子（零栈金样 PASS；真实素材待独奏渲染后再验）、477 耳朵门渲染装置（零栈段 PASS；单音刺激与独奏渲染契约两轮续任均已合入；真栈跑腿留 lead 窗）、481 采样配置面（PASS）。480 多轨 MIDI 导出 PASS 合入 1d2a2272——作曲线三卡（479 契约草案 / 480 导出 / 481 采样配置）全部落地；在跑：477 独奏渲染续任。候用户确认：模拟课补全方案（三方案取一 + 课的六环节清单）→ 重写 DG2 清单并发实施卡；作曲计划 T2 / T8 → 发 C1–C3。
- R1 定向（用户 2026-11-23 晚窗两次澄清）：**导师面板这条线就是展演要上的课（模拟课）**，它与课的内容是迭代关系，不存在「真课 / 模拟课」两极；下一步 = 把当前迭代补成完整模拟课（填内容、补控件、非文字完成条件按学生真实作品判定、成曲与收尾、教师侧派生摘要）。478 摸底中（前提已更正）；474 旧理解下的建设卡 A/B/C 作废；DG2 清单按这节课重写，候 478 回执后交用户确认；JOURNEY-1 建设卡随后发。edu_jam 实现只作零件来源。
- 作曲线已派（用户 2026-11-23 晚窗授权，依据摘要 §14.3）：479 作曲计划契约设计 / 480 多轨 MIDI 导出 / 481 采样配置面。
- 手测窗 A：2026-11-23 放行（`../runs/HANDTEST-RELEASE-20261123/RELEASE.md`），结果待回填。
- **gate（11-23 晚窗）**：模拟课的课程设计与机制已裁定（`../decisions/2026-11-23-simulated-lesson-coursedesign.md`）；工作稿 `../lesson-designs/music-creation-unit2/LESSON-V2-DRAFT.md` 从板块二续。todo：482 LESSON-MATERIAL-FIX-1（明日派）。候用户：作曲计划 T2 / T8。
- JOURNEY-1 口径：按 `docs/STACKGATE_DG1_DG3_V1.md` §4 DG2（乐局全旅程 J1–J10；装置锚 `vitshell_full_smoke.ps1` + CDP `journey-*` phase）。2026-11-22 brief 所写「沿 445/446 mock E2E」与契约不符，以契约为准。
- 候用户：M2 音色定版（现有预设，GUI 挑选 + lead 捕获固化）、462/463 谱面编辑复测、471 Tap 手测、乐局全程手测（433 真回合的手动版）。
- 候 lead 真栈窗（串行）：452 转正回读腿、456 audition 回归腿、464 重渲、460 听核、耳朵门渲染（476/477 合入后）。
- 栈：空闲（2026-11-23 18:0x 进程核对）；main 领先 origin 188（push 候用户裁定）。

## 2026-11-20 入口快照（421–439 已回填；全量行截至 439）

- done：**437 TUTOR-SIM-3（2026-11-20 真栈浏览器级 DOM 手测 PASS，[裁定](../rulings/2026-11-20-TUTOR-SIM-3-pass.md)）**、**390 YUE-INSTRUMENTAL-PATH-1（2026-11-20 整卡收口：技术两腿 pass+真栈新配方证成，用户听核=成段人声→fallback 带人声+披露终态，[裁定](../rulings/2026-11-20-YUE-INSTRUMENTAL-PATH-1-fallback.md)；教学素材转 MIDI clip 裁定）**、**425 G0-LEGAME-BIND-1（W01-C 真栈 PASS）**、**422 CONV-CROSS-COMBO-1（B2b 真栈 PASS，166 断言）**、**432 W02-A1（A1a/A1b/A1c 全 PASS）**、**435 TUTOR-SIM-1（真实 flash 三步导师循环 PASS）**、**436 TUTOR-SIM-2（VitShell 自动开场手测 PASS）**；397/409–421/423–428/430–431 见 gate 与 brief。
- doing：ARRLOOP-AUTHBRIDGE-1、WAVESHELL-LOADING-FORENSICS-1、LAUNCHER-ZEROFRICTION-1、SRC-PRESET-AGENT-1、GODOT-RETRY-LAUNCHER-1、WINDOW-TRANSITION-OBSERVER-1、433 W02-A2（A2a 装置已合；真回合未跑）、434 W02-A1-HANDTEST-V0（产品 v0 未过，superseded 待归档）。
- blocked：438 TUTOR-SIM-4 v1 已停卡归档（premise_falsified：无音频资产+done_when 非文本，证据 `coord/runs/TUTOR-SIM-4/README.md`）；v2 按用户裁定改道（材料主形态=MIDI clip 装载，audio 留 schema 位）。
- done（新增）：**438 TUTOR-SIM-4 v2（2026-11-20 零栈三门+真栈手测全过 PASS，[裁定](../rulings/2026-11-20-TUTOR-SIM-4-pass.md)——材料装载真内核收据 track/clip/plugin+Surge 实挂+幂等同 id；四步 completed；v0 兼容零新卡；SIM 线下一卡=音乐控件谱面/Tap/播放器）**。
- todo 首排：SIM 线音乐控件卡（谱面/Tap/播放器，W05/W06/W07）**未发卡候写**；433 W02-A2 真回合候栈窗口；384 M2/点音色演示候用户在场。
- 真栈：空闲；425 的 default_project 权威偏差见 `coord/runs/G0-LEGAME-BIND-1/real-stack/run_20261119_1818/DEVICE-NOTES.md`。

## 一、主线（混音/自由态/A-F/仪器）——GLM 主管决策流管辖

### A-F 进度计量（终局裁定口径：A=已证可拆 / H=harness 形态已测 / F=固定层推测）

**A=1（B4，2026-11-06 [264 裁定](../rulings/2026-11-06-B4-ABLATION-1-pass.md)）｜ C4=H（263 维持）｜ B1-B3/C1-C3/D1=F（B3 已拆未过维持 F——275 判定型负结果，263 组 3 同型）｜ D2/D3=判据薄层已点亮（265/266，族本体未建）｜ C5/D4/E/F=not_built**

### 活跃/待领

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 262 | MIXTICK-CONFIRM-CONTRACT-1 | done 已验收 pass 收口（G6 全链闭合） |
| 263 | C4-ABLATION-1 | done 已验收（维持 H，词表=入口识别薄层） |
| 264 | B4-ABLATION-1 | done 已验收（**A 态确认**） |
| 265 | D2-STEREO-THIN-1 | done 已验收 pass 收口（exit 0+1-mutation 主链首通） |
| 266 | D3-REF-ALIGN-THIN-1 | done 已验收 pass 终验收口（exit 0+D3 点亮） |
| 267 | MSGLOOP-FEEDBACK-LOSS-1 | **done 取证型 pass**（前提推翻+重定性；累积弹回史挂 262 验证腿读数） |
| 268 | D1GATE-SCRIPT-HYGIENE-1 | done 已验收 pass（主管亲跑复验） |
| 269 | EXPADMIT-EVIDENCE-RULE-1 | done 已验收 pass 收口（契约链整程真栈走通） |
| 270 | SMOKE-ENC-HYGIENE-2 | done 已验收 pass（主管亲跑） |
| 271 | CLOSURE-ROUTE-ADAPT-1 | blocked（11-17预算8轮实证，目标工具未达/9调用超8上限；终验未过，停止重跑，352不解锁） |
| 272 | OBSFACE-SELECTIVE-MISS-1 | done 取证型 pass（前提改写=agent 侧接线错位非 kernel；转卡 274） |
| 273 | ARRLOOP-AUTHBRIDGE-1 | doing（11-07 早窗重发；零栈段在派，验证腿候栈第 3 位） |
| 274 | D1D3-DIGEST-WIRING-1 | done 已验收 pass 合入（相邻两处转卡 292/293） |
| 275 | B3-ABLATION-1 | done 已验收 pass 收口（判定型负结果：B3 维持 F 不判 A；263 组 3 同型，B4=A 族内对照素材） |
| 292 | MIXBOARD-TRACKKEY-1 | done 已验收 pass 合入（四处同型候选记录→PD） |
| 293 | WE-MISMATCH-FORENSICS-1 | done 已验收 pass（取证型：设计内披露+物化链无罪+前提证伪；转卡 294；加固挂 PD-6） |
| 294 | FIXTURE-WE-HYGIENE-1 | done 已验收 pass（三处剔除+离线四情景验证；三休眠行记录接受） |
| 295 | CAPABILITYPACK-KEYADVERT-1 | done 已验收 pass 合入（A 案宣传面修正） |
| 296 | D1D3-REGRESS-STACK-1 | done 终验收口（实质 pass：274/292 substance 闭合三轮三型亲证；D1-settle/D3 活栈挂账搭便车；LLM 超时=环境模式记录） |
| 297 | KERNEL-OFFRENDER-FORENSICS-1 | done 已验收 pass（候选②fail-silent 守卫唯一不可排除；转卡 301 复现；PD-7=by-design 钉死） |
| 300 | PLUGIN-CONTROL-EVAL-RUNNER-1 | done 已验收 pass（**P 基线 5/6 落地**；T4=纪律非能力；typed 承重声明→305 缝卡；守卫误拒扩 302 域+ms 反演转卡 304） |
| 304 | DELAY-APPLY-MS-FIX-1 | done 已验收 pass 合入（分段反演+物理回读诚实降级） |
| 305 | PLUGIN-CONTROL-EVAL-SEAM-1 | done 已验收 pass 合入（四缝+A 臂三面亲证；S2 残留=A 口径声明项） |
| 307 | PLUGIN-CONTROL-EVAL-S1A-1 | done 已验收 pass（A=P=5/6 同构；两装置发现→S5/S2b 开卡 308；T4 疑似规则缺陷批次前修） |
| 308 | PLUGIN-CONTROL-EVAL-SEAM2-1 | done 已验收 pass 合入（S5 三出口裁族+S2b 渲染剥离+三态字节不变；control_shell=键名残留接受；310 解锁） |
| 310 | PLUGIN-CONTROL-EVAL-APURE-1 | done 终验 pass 收口（**A-pure 3/6 vs A 5/6 vs P 5/6：写入类=typed 承重，裸面 T1/T3/T4 全败/T2 裸写唯一过/读观察等价**；B 段 go 候手测后；开放录音棚=适配层须 typed 等价面） |
| 311 | M2-HANDTEST-PREP-1 | done 终验 pass 合入（exit 0 手测放行：工程布位亲证+VIT_EDU_LEVELS_DIR/YuE2 前置入清单 §〇；282 离线兑现；GUI 最后一米=用户本体） |
| 312 | PLUGIN-CONTROL-EVAL-S1B-1 | done 终验 pass 合入（B 零检索执行——主动性>可见性） |
| 317 | PLUGIN-CONTROL-EVAL-BR1-1 | done 终验 pass 合入（态三：提示在场仍零发起；**深夜修订：9/9 失败轮=守卫阻断非编码错误**，[结论档](../rulings/2026-11-08-plugin-control-eval-line-conclusion.md) ⓪ 节） |
| 318 | PLUGIN-CONTROL-EVAL-BAREFREE-1 | done 终验 pass 合入（**T3 3/3=真裸写能力证实**；T4=真实编码边界；T1 第三层守卫→319 补完） |
| 319 | PLUGIN-CONTROL-EVAL-BAREFREE-T1-1 | done 终验 pass 合入（**T1 3/3——barefree 线四案全清**：守卫许可下 T1/T2/T3 全 3/3，唯 T4=真实编码边界） |
| 320 | PLUGIN-CONTROL-EVAL-PROQ3-FREE-1 | done 终验 pass 收口（六批纪律链+三轮诚实对账：r1 提案链被断连/r2 LLM 超时/r3 能力边界拒调[频段测量真实]；产品面零 rogue 裸写；GUI 终审物交付；「实际调好 EQ」演示候 322 裁定） |
| 321 | RACK-PARAM-PERSIST-FIX-1 | done 终验 pass 合入（probe 3/3 存活亲证 0.7→reopen 0.7；320 解锁） |
| 322 | PROQ3-CERTIFY-AND-T7-1 | done 终验 pass 合入（**r1/r3 裸写逐项吻合+S5 零 typed 铁证+persisted×3**——Pro-Q 3 认证落库+derive 带锚修复；早期首碰壁目标闭环；GUI 终审物交付） |
| 323 | EQ-RECEIPT-VENDOR-EXPAND-1 | done 终验 pass 合入（vendor-scoped 最保守+双门干跑亲证——322 解锁） |
| 324 | BRIDGE-POC-1 | **todo 候用户确认**（控制面改革方向去风险：display probe 反演双锚验证 T4/r3；零栈优先零 LLM；改革主线排展演后——2026-11-09 用户定向） |
| 325 | FIX-CAPROUTE-RETRIEVAL-1 | done 已验收 pass 合入 a36df77d（**负结论**：sem 族三披露形态全可达零缺口+317 line18 实调亲证；防回归锚测试随卡；PENDING①条目关闭） |
| 326 | FIX-RESTARTAGENT-ENV-1 | done 已验收 pass 合入（取证翻案型：重启链本就全量透传零丢失；真实丢失面=复用路径冻结+会话缺 env（有意设计）；修复收敛=契约注释+断言工具；321 run1 归因消解；真栈轻腿 exit 0+§10 哈希亲证） |
| 327 | FIX-GOV-INTERACTION-TTL-1 | done 已验收 pass 合入 c8bb576e（勘察翻案：无 TTL，丢失=落错工作区+restore 替换+罐头伪造 completed；保活+两态回执活体 A/B 证成；park 腿降便车腿；330 解锁） |
| 328 | FIX-FREEFLOAT-EQ-ANCHOR-1 | done 已验收 pass 合入 a670c67a（TBTECH 落盘 static_eq 50+类缺口登记+322 计数随卡修复；主管亲测三 PASS） |
| 313 | LEGAME-UX-DESIGN-1 | done 终验 pass 合入（设计 v1 落档：L1 四件+三段式 onboarding+HUD+七卡清单；三裁定点[L1-d 案别/onboarding/HUD]候用户） |
| 314 | LEGAME-DIR-1 | done 终验 pass 合入（runA 零 env 产品级装载实证）
| 315 | LEGAME-AUTOINTRO-1 | done 终验 pass 合入（runB 白话开场+「接着上局 1/7」恢复播报亲证）
| 316 | LEGAME-FRESH-1 | done 终验 pass 合入（relay 幂等+用户工程哈希零触碰+runC 新工程语义） |
| 306 | GEN-VOCALSEP-1 | done 已验收 pass（三 vocals stem 候用户试听终审；集成腿候后续卡） |
| 301 | KERNEL-OFFRENDER-REPRO-1 | done 已验收 pass（**候选②排除+定性 WaveShell 插件兼容**；M3 证活渲染管线；转卡 309） |
| 298 | VSTI-PARAM-PROBE-1 | done 已验收 pass（两件内核面控制实证零 mismatch=准入链②证据到手；agent 面守卫误拦转卡 302） |
| 303 | GEN-CHAT-ROUTING-1 | done 已验收 pass 合入（token 边界+生成域扩表+b1/b2/b3 同面顺带修；278 末腿放行） |
| 302 | VSTI-WRITEGUARD-1 | done 已验收 pass 合入（单点族豁免+未知族 fail-closed 维持） |
| 299 | PLUGIN-CONTROL-EVAL-PREP-1 | done 已验收 pass（PREP 收口：模型=deepseek-flash 双证+A/B 四锚点污染定位；RUNNER 不含缝可先行，缝+模型矩阵候用户裁定） |
| 276 | EDU-SYMBOL-CORE-1 | done 已验收 pass 整卡收口（黄金三条真栈命中） |
| 277 | ARR-SRCLOAD-1 | done 已验收 pass 收口（装载链四环节实证；渲染静音=域外内核缺陷转卡 297；**注册链③解锁**） |
| 279 | EDU-LEVEL-CONTENT-1 | done 已验收 pass 整卡（首个乐局卡定稿+319 项复算） |
| 280 | EDU-LEVEL-RUNTIME-A | done 已验收 pass（runtime_slots+语义定案两裁定） |
| 281 | EDU-LEVEL-RUNTIME-B | done 已验收 pass 收口（smokerun3 双 0 全相绿；整链合入 a7c23dfe；**乐局线 276→279→280→281 全贯通**） |
| 239 | M3-LLM-TIMEOUT-ADAPT-1 | done 已验收 pass |

### 未成卡 backlog

C5 设计（E 前置=主总线处理）→ E 批次 → F rubric；E2E-WEBUI-1/JOURNEY-1 渲染面/旅程烟测债；154/155 卫生项；AF 体检下轮抽查（261 其余三腿）；**lease 门 owner 参数化**（408 runtime 发现：ps1 lease 门硬编码 owner 串与资源记录格式耦合，曾致预检假拒+现场格式修正绕行，窄修卡候 409 后）。

## 二、三线（乐局/编曲/生成）——按 [11 月三线执行排序](../reports/2026-11-05-nov-three-line-execution-plan.md)（领卡顺序权威）

- **首波收口**：276/277/278/279/280/281 全终验合入（**278 整卡 pass：chat 唱歌 exit 0=注册链③ 收口**，生成线对话式唱歌全链打通）；注册链④（282 实现腿轻验 pass 2026-11-08：引导段落 ruleset shared 段+四面注册+域外 4 行追认；真栈轻腿候栈）；
- **乐局线后置（2026-11-09 用户裁定）**：手测里程碑=AI-first 启动面（[裁定档](../decisions/2026-11-09-handtest-milestone-launcher-ruling.md)）；乐局线挂起候编曲/生成落地——283 注册链⑤暂缓、EDU 待发卡挂起；**编曲线优先级上调**（273 验证腿+ARR 待发卡）；生成线次之。
- 注册链串行：276→277→278→282→283；其余依赖见计划文档卡序表；
- 外部依赖（用户动作）：~~裁定 15 问询通用化~~（已裁 2026-11-08：方案 a 通用段）/Audiveris+music21 部署（286 前）/Suno key（288 前，可选）；
- 真栈窗口与主线按日协调（§9 一次一个 owner，登记 coord/resources/PC-RUNTIME-STACK.md）。

## 三、挂起待触发（留 todo，不可立即领）

| 卡 | 触发条件 |
|---|---|
| ARTIST-AUDITION-1（62） | 生成线首批落地+编曲线前置就绪（用户 2026-10-11 裁定后置） |
| VIS-FILM A1/B1/B2/C1（82-84/86） | Mac 生成线（ViTape）排期，链内并行 |
| VIS-FILM B4（85）/C3（87）/D1（88） | 链内前置（B1+B2 / C1 / B4+C3）合入后；D1 另挂 12 月评估点 |
| GENSHELL-AUDITION/GUI（98/100） | GENSHELL-AGENT-1（Mac 线） |
| FE-MOJIBAKE-CLEANUP-1（108） | Mac 线 P3 卫生（10 分钟随时可做） |
| VMT-1 | 就业预习线优先，不占主线窗口 |
| UX-AB-AUDITION-RESIDUAL-1（181） | P3 待命，触发后按 P1 处理 |

## 四、归档（退出执行的历史裁定记录）

- 2026-09-26-DEFENSE-SHOW-1：展演收敛到教学轨迹（录播），节目单整体退出（2026-11-05 用户裁定），本卡转历史裁定记录——2026-11-06 自 todo 移入 archive。

## 维护规则

1. 各线发卡后在本索引登记行；卡状态流转（领取/完成/验收）由执行侧回执+主管验收更新；
2. 新卡编号遵守编号空间裁定（主线 258–275 封块已满/三线 276–291 已分配；**292 起两线共用递增**，发卡登记本索引认领池序）；
3. 挂起卡触发条件达成时由管辖线主管移入各自活跃段。
| 309 | WAVESHELL-OFFRENDER-FIX-1 | done 已验收 pass 合入 317fce56（**M1=RT-SILENT 判别**：GR 四 harness 全静音→归属装载/license/壳层转 329；S1 运行时确证非 GR 成因转 331；修法 B warn_only+形态 3 落地；C 不转正） |
| 329 | WAVESHELL-LOADING-FORENSICS-1 | doing（**取证腿验收 pass 2026-11-09**：三代归并+闭源壳 license 状态机+本机授权链物证——H1=授权环境主嫌疑上报用户；判别腿 D1-D4 候栈候用户定向） |
| 330 | FIX-PLAN-STALE-STATUS-1 | done 已验收 pass 合入 14a105a3（plan 面两态回执+chat 投影第二伪造面一并修；红转绿在卷；334 清扫卡转出） |
| 331 | VST3-SIGNAL-HYGIENE-1 | todo P3（309 S1 卫生：setup/per-call 信令一致化——**不占展演前窗口**） |
| 332 | AI-LAUNCHER-DESIGN-1 | done 终验收口（2026-11-09主管与用户终审pass，实施链已另卡落地；本行2026-11-17消除旧状态） |
| 333 | LEGAME-GENSCOPE-1 | done 已验收 pass 合入 82f42846（手测 v2 旅程面收口：只走旅程 A，零生成前置；边界声明含 AI-first 衔接） |
| 334 | FIX-GOALSTATUS-FORGERY-SWEEP-1 | done 待验收（forge334 全树普查：真伪造 5〔三罐头兜底+no_candidate+F4 finalize 回填/运行时双守卫〕，红 4/4 活体→绿 7/7，chat 全包绿合入 9c0fd8c3；存疑 7+webui 登记候裁定） |
| 340 | LAUNCHER-GATE-FIX-1 | done 已验收 pass 合入（**门修复+腿1/2 双 exit 0——手测 v2 启动面就绪**；launcher 路由首次真栈走通+338 桥接段证成） |
| 341 | LAUNCHER-FE-LAYOUT-FIX-1 | **撤销归档**（2026-11-14 晚窗主管裁定：348 落地后修缮对象转 legacy 次面；后继=用户手测 v3 React 路径，排 347 后；[依据](../rulings/2026-11-14-UI-BRIDGE-1-pass.md)） |
| 342 | RECENTS-HYGIENE-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-RECENTS-HYGIENE-1-pass.md)：10 条 fixture 清出零残留+Settings.xml 零漂移亲证；泄漏锚点=VitHeadlessService 三处无条件写；隔离双轨——b 案已入 AGENTS §10 装置纪律 / a 案=351 新卡；recents 重建=用户裁 b 留空） |
| 335 | LAUNCHER-CHAT-FE-1 | done 已验收 pass（零栈段——探针 38/38 亲测+红线零触碰；渲染观感候 339+用户 GUI） |
| 336 | LAUNCHER-NAV-FE-1 | done 已验收 pass（探针 71/71 亲测+红线零触碰+前端 main 已合并——用户手测入口即刻可见） |
| 337 | LAUNCHER-CHAT-BE-1 | done 已验收 pass 合入（软动词分级+三分支+authority 三红线；契约增量对齐进 336/339） |
| 338 | LAUNCHER-BRIDGE-BE-1 | done 已验收 pass 合入（context_flow 三态+volume_switch+桥接两分支 315 承接零重写；跨工程路由登记候选） |
| 339 | LAUNCHER-SMOKE-1 | done 已验收 pass（装置+腿3 降级 exit 0+greeting 真栈全契约；**腿1/2 结构性门关取证→340 修复卡**：337 uuid 判据真栈不可达双层证据） |

### 主窗口 v5.1 UI 实施（2026-11-14 发卡，343–349）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 343 | UI-HOST-1 | done 已验收 pass 合入（**v5.1 链头落地**：autoload 承载结构成立——同 HWND/URL 跨场景存活真栈 exit 0 + legacy 回退；[裁定](../rulings/2026-11-14-UI-HOST-1-pass.md)；前端 caaef19/主仓精选合入；R0 §4 ①②③取证达成，DPI/多屏留边界） |
| 344 | UI-FOUNDATION-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-FOUNDATION-1-pass.md)：主管亲跑 test:render+build 复验 exit 0 + 28 文件全在授权域 + 设计哈希回指；**345 解锁，test:render=后续 UI 卡渲染面验收底座**） |
| 345 | UI-LAUNCHER-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-LAUNCHER-1-pass.md)：主管亲跑 498 测+双渲染烟测 PASS；App.tsx 7 行分发最小改动；open/new 留 348——**346 解锁，348 前置全齐**） |
| 346 | UI-PROJECT-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-PROJECT-1-pass.md)：529 测+三渲染面主管亲跑；选择≠应用红线单测在卷；宏快照/A-B agent 协议缺口登记候另卡） |
| 347 | UI-LOADING-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-LOADING-1-pass.md)：主管亲跑 560 测+四渲染面；无假倒计时红线全核——**v5.1 链全通：343→349 七卡单晚落地，React 启动面端到端可用（flag 门控），下一步=用户手测 v3**；live 装载分步事件候手测后裁定） |
| 348 | UI-BRIDGE-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-BRIDGE-1-pass.md)：真栈 exit 0 桥链全通——React→directive→治理三键→open→dock 同 HWND 承接→回执 React 真收；前端 380166e；零摩擦 finding 转 352；341 撤销；godot-cpp 转 353） |
| 349 | UI-OS-1 | done 已验收 pass 合入（[裁定](../rulings/2026-11-14-UI-OS-1-pass.md)：真栈 71 断言 exit 0——关闭≠收拢/前台门控通知/同 HWND 召回；WinRT toast 按钮与通知触发链边界登记留 348/另卡；前端 128477b 已推） |
| 350 | R0-CHAT-WINDOW-RECON-1 | done 已验收 pass 收口（取证型：设计侧预勘察收口为交付物，[裁定](../rulings/2026-11-14-R0-CHAT-WINDOW-RECON-1-pass.md)；真栈未知项移交 343） |
| 351 | REC-ISOLATION-CONFIGDIR-1 | **done 整卡 PASS（2026-11-21 真栈腿亲证：T1-T5+用户 recents SHA 零漂移脚本亲证+隔离目录种子→清理链路活；[WINDOW1-RESULT](../runs/REC-ISOLATION-CONFIGDIR-1/realstack_20261121_1831/WINDOW1-RESULT.md)）——隔离启用为默认装置纪律**（零栈段：fail-open env 隔离+三装置注入+老内核兜底 -SkipUserConfigIsolation） |
| 352 | LAUNCHER-ZEROFRICTION-1 | doing（**取证腿 pass+方案裁定采 A1**（launcher 卷门控不物化）——根因链=聊天落盘对话节点→物化 Unsaved 草稿→path hint→三键，主管亲证锚点；实施腿仍候271终验（11-17未过）后另领） |
| 353 | ENV-GODOTCPP-RESTORE-1 | done 已验收 pass 合入（双位置全空取证+根因高置信=拆除穿透 junction（归因 open，mtime 证明早于主管 force remove）+4.2.2 恢复+scons 双变体 exit 0 亲证；§3 rmdir 实测形式补遗；B 位不恢复裁定） |

- 推荐起手：**343 ∥ 344**（Godot 宿主 / WebUI 基座，文件域不相交）；345 在 344 合入后；346 在 345 后；347 在 346 后；348 等 343+345；349 等 343。
- **341 排序约束（主管 2026-11-14 晚窗）**：341（LAUNCHER-FE-LAYOUT-FIX-1）与 343 文件域重叠（前端仓 `app/startup/start_page*`），**排在 343 合入之后**才可领取；v5.1 链落地后 341 的价值面收缩（启动面主位将转 React launcher），届时由主管重新裁定 341 范围（可能降级为 legacy fallback 最小修缮或撤销）。
- 发卡：主设计会话（lead）/ 2026-11-14；派发确认=已确认（用户「把新更新的 UI 设计任务放进任务池」）；主管可调整排序与编号。
- R0 勘察卡已由主管确认收口（池序 350，done 归档；报告 `coord/runs/R0-CHAT-WINDOW-RECON-1/REPORT.md`）。
| 354 | UI-ENTRY-1 | done 已验收 pass 合入（P0（**手测 v3 返工主卡**：单窗入口——启动态 React 启动台独占+Godot 主窗隐藏+进工程展开+回退；surface 同窗不重载切换；[裁定](../rulings/2026-11-14-UI-ENTRY-1-pass.md)——**手测 v4 放行**，方案 B 当日闭环） |
| 355 | UI-ENTRY-2 | done 已验收 pass 合入（[裁定](../rulings/2026-11-15-UI-ENTRY-2-pass.md)：关窗三进程退出+失败链零 Godot 回退+splash 压制；降级采纳=关工程仅退出（内核 close 卡候选）；前端 83390f5——**手测 v5 放行**） |（手测 v4 反馈：关窗即退出+无 Godot 回退+工程态往返单窗+splash 压制；354 语义修正，start_page 代码保留仅退场门面） |

### VitShell 宿主线（2026-11-15 设计定稿发卡，356–360）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 356 | SHELL-1 | done 已验收 pass 合入（**主管亲跑 PASS**：VitShell→agent→React 真数据→关窗全树退→Vit 系进程零残留；extension 零 diff；「API 连不上」=agent cwd 探测链已固化；前端 b578525——**SHELL-2 解锁**）（宿主骨架：WebView2 主窗+agent 进程树+装载态+退出清理；零 Godot 启动；含「API 连不上」真实环境验收；**过夜可跑**） |
| 357 | SHELL-2 | done 已验收 pass 合入（**主管亲跑全旅程 PASS**：抽屉按钮→零摩擦首开→直启 DAW→同窗切换→页内三键二次开→全树净退+S10 还原；两真缺陷修复采纳；执行侧直推 main 偏差记录——**SHELL-3 解锁**）（启动态桥：抽屉手动按钮+页内治理确认（跟随发起方）+Godot 直启 DAW+关 DAW 回主窗；排 SHELL-1 合入后） |
| 358 | SHELL-3 | done 已验收 pass 合入（**主腿 3/3 轮 PASS**+失败注入三腿+legacy 腿；手测 v6 放行包在卷——**VitShell 架构全线贯通，候用户手测 v6**；裸双击需 --dev-root 开后续卡候选）（全链真栈烟测+手测 v6 放行；排 SHELL-2 后） |
| 359 | UI-VISUAL-FIDELITY-1 | done 技术面 pass 合入（[终验=用户目检 v6]；裁切双侧根因：webui 高度链已修+宿主 DPI 移交 SHELL-1；12 项修复+四分辨率烟测段；8 缺口上交清单在卷）（launcher/工程面视觉保真返工对照定稿稿+窗口裁切多分辨率修复；与 SHELL-1 并行，SHELL-2 前合入） |
| 360 | SHELL-4 | done 已验收 pass 合入（主管亲核 diff 栅栏+run 工件 3/3 轮+复跑 go/vitest 573+栈释放亲证；主仓精选 1600f9dc/4c02a287→a6c99f71、前端 2ede560→d05043e；**手测 v6「新建/列表/问候」复测腿候用户**；遗留=新建名不进内核身份→**363 内核域卡**）（[用户裁定：内核随窗就绪](../decisions/2026-11-15-kernel-ready-at-shell-start-ruling.md)——启动台内核在线+新建/列表/对话真数据+内核生命周期归属主窗；执行细节见卡面回执） |
| 361 | UI-SPRITE-MOUNT-1 | done 已验收 pass 合入（主管复跑三门+负对照亲证；实现 59842aa8→main 1ea32119；真实栈图标可见性候 SHELL-4/用户目检）（**实现 commit 59842aa8 @ port/ui-sprite-1 已推**：main.tsx 挂载 DesignSprite+导入 sprite.css；render-smoke 图标计数/非空断言×6 面+真实入口 APPENTRY 段；三门 exit 0（vitest 570/570）+负对照拦截实证；工件 coord/runs/UI-SPRITE-MOUNT-1/；真实栈图标可见性候用户目检；**DesignSprite 全局未挂载→全应用 sprite 图标渲染为空**（发送键黑方块/回复中无指示）已修；双图标体系清单在卷卡面） |
| 362 | UI-MSG-SHADOWBOX-1 | done 已验收 pass 合入（主管复跑三门+两面 computed 亲核+负对照采纳；实现 65c659bf→main 3a3d2973/合并 52641eb1；真实栈候用户目检）（[用户裁定：用户消息阴影框标识](../decisions/2026-11-15-user-message-shadowbox-ruling.md)——两面 1px 灰边+柔影+右对齐，assistant 无框；SPEC-V5 §8.1/§11 修订在卷） |
| 363 | KERNEL-NEWPROJ-NAME-1 | **done 整卡 PASS（2026-11-21 用户手测：新建工程名工程态可见名实一致；烟测 N1-N3+ctest 17/17 在卷；[裁定](../rulings/2026-11-21-vitshell-handtest-round.md)）** |
| 364 | SHELL-5 | done 已验收 pass 合入（主管亲核零绑定/按钮直建/意图自动执行 3/3 轮+三门复跑；实现三提交→main 10f97b12；attempt2 产品缺陷自修复链采纳；用户复测腿就绪）——细节见卡面回执 |
| 365 | UI-REC-TAPE-1 | done 已验收 pass 合入（主管复跑三门+**磁带造型目检亲证**（外壳+窗口+双带轮 20px 一眼可辨）+收起守卫采纳；实现 62fd380c→main b2eec1dd；氛围色真实名散布辨识度候用户目检）（磁带 cassette 头像 TapeBadge+§7.3/§7.3.1 v5.1.1 修订+§12 收起回归守卫，细节见卡面回执） |
| 366 | UI-REC-TAPECARD-1 | **终验 PASS（用户目检 2026-11-17 凌晨「磁带卡成立」）**——整卡闭环 |
| 367 | SHELL-6 | done 已验收 pass 合入（工程面意图执行+治理/确认卡全 surface 渲染；L3b 3/3 亲证+vitest 598；实现→main 4ce8862a；**不变式=任何确认必有可点交互面**；用户复测腿就绪） |
| 368 | UI-CONVERGE-RECON-1 | done 已验收 pass（技术面）——报告七节+分阶段卡草案在卷（阶段 1 五卡 5.5–8.5 天/阶段 2 七卡/关键路径 CONVERGE-SHELL-1）；**分阶段方案候用户过目发卡**；Godot 重试导航收编点纳入 ENTRY-1 |

### 展演能力线（2026-11-15 深夜进度驱动重排，[裁定](../decisions/2026-11-15-progress-driven-ruling.md)：无日期锚/无工期，按依赖就绪度并行）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 369 | G0-SCORE-SPIKE-1 | done 已验收 pass——**选型定案：VexFlow 5+自研 beat-grid**（双 spike exit 0 亲核；Verovio=材料显示可选件候裁定；内核无 set_time_signature→375 承接）；主开发卡草案→374 |
| 370 | G0-LEGAME-CONTRACT-1 | done 已验收 pass（技术面）——[docs/LEGAME_DESIGN_CONTRACT_V0.md](../../docs/LEGAME_DESIGN_CONTRACT_V0.md) 34 节+覆盖 119/119；**R1-R6 候用户裁定（主管整理带建议裁定单）**；W01-A/B/C 实施卡候裁定回填后发 |
| 371 | G0-STACKGATE-1 | done 已验收 pass 合入（[docs/STACKGATE_DG1_DG3_V1.md](../../docs/STACKGATE_DG1_DG3_V1.md)=现行关卡契约——DG1 三能力关/DG2 旅程 J1-J10/DG3 渲染手测 M1-M4+卡面引用模板；锚点抽核真实；CURRENT-STATE 索引登记随 gate） |
| 372 | GEN-YUE-WIRE-1 | done 已验收 pass 合入（**H6 六项真栈证成 W0-W8**：MIDI→方言/prompt 映射/纯器乐/请求卫生/后台 job/引擎托管；C1 逐音 16/16+C8 双版 WAV；W9=已知概率边界裁定在卡；**M1 用户听核 2026-11-16：可听性 PASS/纯器乐+v2 完整性 OPEN→381 取证**） |
| 373 | SRC-TEMPLATE-1 | done 已验收 pass 合入（**DG1-B 真栈 B1-B7 全绿**：melody-drum-v1 模板（2/4/80/C+Surge 血统+鼓 groove）+coursetemplate 包；save→.vit 语义发现入卷；**M2 用户听核 2026-11-16：机械面 PASS/音色域否决→换音源新裁定候用户**（lesson_project.vit）） |
| 374 | SCORE-WORKBENCH-1 | done 已验收 pass 合入（**M1-M5 全过**：模型/推导规则 v1/编辑全集（本地缓冲+显式 apply）/内核真写回读/随谱游标 fail-honest/DG1-A 十五断言真栈；vitest 668 主管复跑；A7/A8→377、D1-D3→378 承接；**M4 终验 PASS 2026-11-17（交互无问题）**；谱面产品语义升级→392 承接〔裁定档 2026-11-17〕） |
| 375 | KERNEL-TIMESIG-1 | done 已验收 pass 合入（set_time_signature+创建 2/4 应用+§11 全过亲证（ctest 15/15+T1-T5 真栈）；实现→main aea3c37a/456b96ef；**374 M3 解锁**；legacy.command 语义发现入卷） |
| 376 | UI-SMOKE-AUTOASSERT-1 | done 已验收 pass（渲染断言对齐 SHELL-5 自动执行态——主管复跑七段全 PASS 亲证；374 M5 阻塞解除；验收缺口归因闭环） |
| 377 | SCORE-DG1A-COMPLETE-1 | done 已验收 pass 合入（**DG1-A 全断言闭环**：A7 探针非静音+A8 差分 18334，十九断言真栈 exit 0；三门 668/668；attempt1-5 分记；**D4 域外锚点→382 承接**〔非 120bpm 谱面装载崩溃〕；栈协议全合规） |
| 378 | KERNEL-SAVE-FORENSICS-1 | done 已验收 pass 合入（**D1/D2 五腿证伪不重现**〔374 环境窗部署漂移归因〕；**D3 归因修正+最小修复**=effective_project_path 三层投影——374 归因被证伪；真栈 29/29 exit 0+栈协议全合规；config 事故已修复主管亲核零残留） |
| 379 | WIDGET-KIT-1 | done 已验收 pass 合入 fc85c016（AudioPlayer+ComparePair+卡挂载；三红线一正一负断言；**698/698 主管复跑**+render 9 段；App.tsx 零触碰；真实内核预览链路留真栈卡） |
| 380 | MATERIAL-TRANSCRIBE-1 | 部分完成（批1五条transcribed_unverified；批2-4十五条候续派，保留uncertain/未听核边界） |
| 381 | YUE-VOCAL-FORENSICS-1 | done 已验收 pass 合入 1001a216+补腿 731a7d9f→main（C8 双版时长比例窗 [0.6,1.5] 干跑 0；**人声定性后被 390 查证修正**：官方有 instrumental 工作流，差距在本地封装） |
| 390 | YUE-INSTRUMENTAL-PATH-1 | **done 整卡收口（2026-11-21）**：官方 instrumental 工作流接入两腿 PASS+真栈新配方证成（run_20261120_1832）；**终态口径（440 腿C 终审后升级）=已接通（谱迁移法两段式，style 须英文乐器描述词形）**，旧 fallback 披露勘误；教学素材=MIDI clip（用户裁定） |
| 391 | SHELL-WIN-BEHAVIOR-1 | **done 用户手测 PASS**（效果非常好；416 后续项已修；对话流列表另立 417-419；[终验](../rulings/2026-11-18-SHELL-WIN-BEHAVIOR-1-handtest-pass.md)） |
| 392 | SCORE-TRACK-BIND-1 | 父卡（397绑定→398跟随→399小条；400草稿契约先行，父卡不可重复领；谱面轨道绑定+双模式：轨道选择器+GUI 跟随+clip 小条+草稿 clip 资产不落位；374 痛点承接；裁定档 §二） |
| 393 | CHAT-STREAM-LIST-1 | **done superseded**（需求升级为 417/418/419 常驻左栏+对话流模型；未执行实现；[决定档](../decisions/2026-11-18-entry-rail-conversation-model.md)） |
| —— | music_score 对话流控件 | 登记阶段 2 承接（裁定档 §二：374 内核包装成卡内挂载组件；候 388/389 收口后随阶段 2 发卡） |
| 382 | SCORE-ENTRY-REACH-1 | done 已验收 pass 合入（**D4 归因翻案**：内核命令面正确〔377 归因撤销〕，真因=373 模板 MIDICLIP 拍数值被 tracktion loader 当秒读→**模板资产修正并入 384 腿 D**；ErrorBoundary+「打开工作台」入口+J1-J3 旅程断言；702/702 主管复跑+真栈 28/28；**用户 M4 重测就绪**〔VitShell 进工程→打开工作台〕） |
| 383 | LAUNCHER-RECENTS-CLICK-1 | done 已验收 pass 合入（**磁带卡可点=用户刚需落地**：点击→治理→打开全链+移走/损坏降级+置灰；706/706 port 分支主管亲证+真栈 RC1-RC3 exit 0；LLM 上界 7=attempt1 装置轮如实记；**用户终验 PASS 2026-11-17「可点击加载工程，没问题」**） |
| 384 | SRC-PRESET-AGENT-1 | doing 余两腿（**M2 音色域→459 预设直选执行中**；**点音色演示 2026-11-21 FAIL=capability_blocked**：instruments 预设机器在 harness/chat 零消费者从未接对话面，agent 诚实报告拒绝编造（[RESULT](../runs/SRC-PRESET-AGENT-1/timbre_demo_20261121/RESULT.md)）→转 461 接线卡；腿A/D pass 维持） |
| 291 | ARR-PRESET-1 | todo **提序候选**（384 勘察证成：运行时预设切换=本卡内核域（258 报告命令面草案）；用户底线的「预设级」一段需此卡——排期待主管与用户定，真栈队列 377→378→382→383 后） |
| 385 | T9-PRE-1A-1 | done 已验收 pass 合入 8720d5ee（App.tsx 11857→9448/七模块 2861 行/172/172 逐字亲证/**668=668 主管复跑**+build+render 8 段；386 解锁候 379） |
| 386 | T9-PRE-1B-1 | done 已验收 pass 合入 dd367207（App.tsx **9448→2335 行**/17 域模块；698=698 主管复跑+render 9 段；过程事故 2 起披露在卷无权威丢弃；**387 解锁**） |
| 387 | CONVERGE-SHELL-1 | done 技术面 pass 合入（**366 磁带卡落地**：磁带盒整卡结构主管截图亲核+渲染断言+真栈 ui_entry2 四腿；**366 用户目检已于2026-11-17终验PASS**；ui_entry_smoke 腿1 前提失效+data-tape-badge 断言对齐→389 承接） |
| 388 | CONVERGE-ENTRY-1 | done 主管PASS合入be43a2a2（Codex /root/entry388 / Sol-high；收敛阶段1卡4：工程管理挂载+进出语义；**387 合入后解锁**；Godot 收编点 A 另微改卡） |
| 389 | CONVERGE-CLEANUP-1 | done 主管技术PASS合入036b7eaf（收敛阶段1卡5：旧面退役+阶段出口入口已按用户11-17更新为VitShell.cmd；**388 合入后解锁**） |
| 394 | SHELL-WIN-NATIVE-1 | blocked（E2窗口仍iconic，待403恢复语义取证；391-A，Sol/xhigh；/root/window391；前端仓VitShell域，零栈先行） |
| 395 | SHELL-WIN-PRESENTATION-1 | blocked待复核（既有722测/31渲染与组合11报告保留；409已提供新窗口基线，须对齐协议并复核组合真栈，未自动领取或最终验收；391-B，真栈串行） |
| 396 | GODOT-RETRY-LAUNCHER-1 | doing（/root/retry396，Luna/high；收编点A独立微卡，前端仓gd域） |

- 2026-11-17协调说明：384重复todo快照保留至archive，doing为权威；390物理归位doing，既有owner未变。当前PC主管Codex /root，子代理自主执行授权见decisions/2026-11-17-autonomous-subagent-execution.md。

| 397 | SCORE-BINDING-SAFE-1 | **done PASS**（零栈 717+集成 733；真栈 attempt2 33/33 exit 0，run_20261118_202521；收口 e882267e→main aa3e9b47；S2/S3/S4 边界；[裁定](../rulings/2026-11-18-SCORE-BINDING-SAFE-1-pass.md)） |
| 398 | SCORE-GUI-FOLLOW-1 | todo（依397，GUI真实选择装配/反向回读） |
| 399 | SCORE-CLIP-STRIP-1 | **done 整卡 PASS（2026-11-21 真栈回归过：同窗 ScoreWorkbenchSmoke 面绿）**（零栈段：864 测+render 9 面；真实 start/end 几何+诚实降级） |
| 401 | LAUNCHER-RECENTS-READ-1 | done 主管PASS合入be43a2a2（388必要只读接缝，同owner独立提交；GET不经LLM/不物化工作区） |
| 402 | SHELL-WORKSPACE-READY-1 | blocked（最终验证ownerentry388，native bootstrap恢复未过；394取证必要接缝：生产装配+首份工程快照回执，配对失败/超时） |

| 403 | WIN32-NOACTIVATE-RESTORE-FORENSICS-1 | done 主管取证PASS（自窗6/6+404补独立Godot2/2；非产品修复，普通大窗geometry/z→405） |
| 404 | GODOT-MAIN-HWND-OBSERVATION-1 | done 主管取证PASS（精确主HWND+23纯关联/14门禁反例+实际Godot两条件0；测试装置合入，不含失败产品候选） |
| 405 | GODOT-NOACTIVATE-GEOMETRY-1 | blocked（R2首ordinary尺寸正确但engine4/紧邻门失败；试验具体化纠正→407，原FAIL保留） |
| 406 | WINDOW-TRANSITION-OBSERVER-1 | doing（Sol/high /root/restore403；测试专用自进程观察DLL+纯无窗策略，供405因果geometry证据；不改生产、不授启窗） |
| 407 | ORDINARY-LARGE-WINDOW-1 | blocked（R2尺寸/mode0/noFG过但rawdownprefix证child在guard前；目标自线程z事务→408） |
| 408 | TARGET-Z-TRANSACTION-1 | done 取证PASS收口（11-17晚GLM亲证：z事务机制全绿——1821/1821三phase配对+guard_after 5/5锚定已核reference+16DIP+窗口期零FG/focus；runtime_01停机期焦点违约=产品窗外known behavior〔用户裁定A〕；工件9873eaf1；external腿转409） |
| 409 | SHELL-WIN-ZPRODUCT-1 | done 已验收合入（11-18 Codex主管；shell06/external07真栈均exit0，首show在下/16DIP/消息区间零激活焦点/无后纠正；前端bc8daf6、主83bd5e77；仅当前Windows开发入口，391仍待395） |

### 窗口线收口（2026-11-18 晚，PC 主管交接后；用户批准方案 A）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 410 | SHELL-WIN-PRODUCER-1 | **done 实现面 PASS**（主管复跑 build+ctest 3/3；4d450b9→前端 main 3bceb3b；[裁定](../rulings/2026-11-18-SHELL-WIN-PRODUCER-1-pass.md)；真实链路待 414） |
| 411 | SHELL-READY-SEAM-1 | **done 实现面 PASS**（主管复跑 import+unit runner exit 0；4784f9b→前端 main cf33195b；[裁定](../rulings/2026-11-18-SHELL-READY-SEAM-1-pass.md)；真实装配待 414） |
| 412 | SHELL-WIN-PRES-MERGE-1 | **done 实现面 PASS**（主管独立复跑 722 测/build/31 渲染/全段 render；c44c9039→main 668078fd；[裁定](../rulings/2026-11-18-SHELL-WIN-PRES-MERGE-1-pass.md)；真实端侧待 414） |
| 413 | SHELL-ENTRY-REFRESH-1 | doing（lead/entry413；先隔离扩展 DLL 预构建，410/411 合入后主管放行刷新最终 VitShell/webui/入口产物；零栈） |
| 414 | SHELL-WIN-COMBO-1 | **done PASS**（attempt03 hands-off：409 分类器 PASS + 395 呈现 PASS + chain_detail=workspace_ready；零 LLM/卫生还原；[裁定](../rulings/2026-11-18-SHELL-WIN-COMBO-1-pass.md)；run_20261118_190253） |
| 415 | SHELL-WIN-STAGE-PARSE-FIX-1 | **done PASS**（主管复跑 ctest 3/3；真实链 workspace_ready 生效；8c2c2b44→前端 main 8c3801f；[裁定](../rulings/2026-11-18-SHELL-WIN-STAGE-PARSE-FIX-1-pass.md)） |
| 416 | SHELL-RING-SPIN-FIX-1 | **done PASS**（加载卡状态环轴心居中/去 translateY 覆盖；主管复跑 722 测+35 渲染+全段 render；2160104f→主仓 main 88f4f163；[裁定](../rulings/2026-11-18-SHELL-RING-SPIN-FIX-1-pass.md)） |
| 417 | SHELL-ENTRY-RAIL-1 | **done PASS**（B1 壳层+常驻左栏；主管复跑 722 测+50 渲染检查+全段 render；d231d67e→main f529e3f2；[裁定](../rulings/2026-11-18-SHELL-ENTRY-RAIL-1-pass.md)） |
| 418 | CONV-RAIL-1 | **done PASS**（B2a 对话流树/只读预览/继续/新对话/footer/持久化；主管 735 测+73 渲染检查+全段 render；9b1b2d58→main c2f7b2c2；[裁定](../rulings/2026-11-18-CONV-RAIL-1-pass.md)） |
| 419 | CONV-RAIL-CROSS-1 | todo 候 418（B2b：跨工作树只读浏览+【打开此工作树并继续此对话】+组合工具单次重载+真栈） |
| 420 | MATERIAL-TRANSCRIBE-2 | **done PASS**（15/15→transcribed_unverified；22=20 unverified+2 checked；主管复跑 validate/final_check 0；44ad301c→main 25b58b8a；[裁定](../rulings/2026-11-18-MATERIAL-TRANSCRIBE-2-pass.md)） |
| 419 | CONV-OPEN-TOOL-1 | **done PASS**（agent 组合工具 version.conversation_open：跨树 autosave+单 reload+turn 守卫+失败披露；e6184e1d/4554e8e8→main 8d9b8f4e；[裁定](../rulings/2026-11-18-CONV-OPEN-TOOL-1-pass.md)） |

- 目标链：410/411/412 并发零栈 → 413 重建 → 414 单次真栈组合 → 391 手测放行。409 RULING 不重开；395/402 原 blocked 卡待本批收口后归档/收口。
- 交接记录：[decisions/2026-11-18-pc-supervisor-handoff-planA.md](../decisions/2026-11-18-pc-supervisor-handoff-planA.md)。

### 对话流/入口收口 + W01 乐局编译 + TUTOR-SIM + audio.cpp spike（421–439 回填，2026-11-20 gate）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 421 | CONV-RAIL-CROSS-1 | done PASS 合入 7cea611f（跨工作树只读浏览+打开工作树继续对话；755 测/RWP 101 检查 0 失败） |
| 422 | CONV-CROSS-COMBO-1 | done 真栈 PASS（166 断言 S0–S6 single_reload=1；三轮=1905 瞬态环境类/1920 装置字段/1928 PASS；[裁定](../rulings/2026-11-19-CONV-CROSS-COMBO-1-pass.md)） |
| 423 | G0-LEGAME-PARSE-1 | done PASS（W01-A 设计源解析/语义校验门；legamedesign 191 RUN 全过） |
| 424 | G0-LEGAME-COMPILE-1 | done PASS（W01-B design→level_card 编译器+缺项诊断+manifest） |
| 425 | G0-LEGAME-BIND-1 | done 真栈 PASS（W01-C 工程绑定 S0–S7 run_20261119_1818；[裁定](../rulings/2026-11-19-G0-LEGAME-BIND-1-realstack-pass.md)） |
| 426 | SHELL-SETTINGS-DUP-1 | done PASS 合入 65142940（设置入口唯一化=左栏 footer；用户手测缺陷修复） |
| 427 | SHELL-PROJECT-STREAM-FIX-1 | done PASS 合入 7cea611f（新对话可用+工程页消息/加载卡顺序） |
| 428 | CONV-WINDOW-SHELL-1 | done PASS 合入 7b815d57（A 方案对话窗壳持久化+流内容切换不刷新） |
| 429 | CONV-WINDOW-MOTION-1 | done PASS 合入 ae832888（切换动效放慢/分层过渡） |
| 430 | CONV-WINDOW-MOTION-2 | done PASS 合入 c7195e18（放慢至 480ms 级） |
| 431 | CONV-WINDOW-MOTION-3 | done PASS 合入（左栏内容切换 800ms 试验→用户定稿；brief「左栏内容动效 800ms 定稿」在卷） |
| 432 | W02-A1-LESSON-CTX-CLIP-1 | done PASS（A1a clip 66ad1d66/A1b 上下文注入 dcee3135/A1c 真栈 20cb3657） |
| 433 | W02-A2-FEEDBACK-CHECKER | doing（A2a 装置已合 073d5f37；真实作品回合未跑） |
| 434 | W02-A1-HANDTEST-V0 | archive superseded（产品 v0 未过：命令面/无控件/非 LLM 主动；由 TUTOR-SIM 线接替，2026-11-20 归档） |
| 435 | TUTOR-SIM-1 | done 真栈 PASS（服务端三步导师循环+真实 flash smoke；97708aee） |
| 436 | TUTOR-SIM-2 | done 真栈 PASS（VitShell 自动开场手测，用户确认） |
| 437 | TUTOR-SIM-3 | done 真栈 PASS（2026-11-20 浏览器级 DOM 手测：1/3→错不推进→7/42/123→completed 禁用+普通工程零卡；[裁定](../rulings/2026-11-20-TUTOR-SIM-3-pass.md)） |
| 438 | TUTOR-SIM-4 | done PASS（v1 停卡归档→v2 MIDI 材料装载重发；零栈三门+真栈手测全过：材料装载真内核 track/clip/plugin+Surge 实挂+幂等+四步 completed+v0 兼容；[裁定](../rulings/2026-11-20-TUTOR-SIM-4-pass.md)） |
| 439 | AUDIO-CPP-INSTRUMENTAL-SPIKE-1 | done 负结果收口（四路单段证伪齐；[裁定](../rulings/2026-11-20-AUDIO-CPP-INSTRUMENTAL-SPIKE-1-negative.md)——**23 时重开附注在卷**：用户+Codex 发现第五路=谱迁移两段式，线以 440 重开） |
| 440 | YUE-INSTRUMENTAL-SCORE-TRANSFER-1 | **done 整卡 PASS（2026-11-21 用户人耳终审：run2 英文描述 style=纯钢琴独奏无叠置；run1 中文短 style=合唱 FAIL=对照）——谱迁移法两段式证成，前提=style 英文乐器描述词形（中文映射层转卡）；两轮 pass1 均未唱=迁移平凡通过（强实证仍以 Codex 214808 为准）；T5 时长窗=装置断言语义发现（pass2 固定谱时长与请求时长无因果）**；390 口径升级「已接通（谱迁移法）」 |
| 441 | SIM-MUSIC-WIDGET-1 | done 整卡 PASS（2026-11-21 真栈腿边界收口：装载 PASS+fail-honest PASS；live 链=443）（2026-11-20 23:45 主管复跑 821 测+build+render 11 段全绿；复用 374 renderScoreInto；midiScore.ts UI 解析 fail-closed；[裁定](../rulings/2026-11-20-SIM-MUSIC-WIDGET-1-zerostack-pass.md)；live 谱面链接缝留后续卡） |
| 334 | FIX-GOALSTATUS-FORGERY-SWEEP-1 | done PASS（2026-11-20 23:55 forge334/free 车道：普查 5 真伪造全修+红 4/4→绿 7/7 亲证+主管复跑 chat 131.8s ok；存疑 7 项挂账状态词汇语义债；[裁定](../rulings/2026-11-20-FIX-GOALSTATUS-FORGERY-SWEEP-1-pass.md)） |
| 331 | VST3-SIGNAL-HYGIENE-1 | **done 整卡闭环（2026-11-21）：首轮真栈 FAIL（守卫不可达）→455 回炉定谳真因=时序错位→修法（翻转后补 prepare）真栈判定键达成+翻默认 landed——331 缺陷（VST3 setup/per-call 信令不一致）engine 域修复闭环**（历史：[首败 RESULT](../runs/VST3-SIGNAL-HYGIENE-1/stackleg_20261121_1830/RESULT.md)） |
| 398 | SCORE-GUI-FOLLOW-1 | **done 整卡 PASS（2026-11-21 真栈回归过：ScoreWorkbenchSmoke 33 断言 exit 0（397/398/399 合入后面）；Godot 源跟随=并入用户 VitShell 手测窗观察项**（零栈段：837 测+gui_follow_1 场景；边沿触发/dirty 防抢回/回执核对/跨工程重置） |
| 442 | STACKLEASE-OWNER-PARAM-1 | done PASS（2026-11-21 leaseparam442/free：5 处 ledger 解析门参数化+容错+可诊断拒绝；自测 18 案例两轮 exit 0+主管复跑 exit 0+114 脚本硬编码 grep 零命中；**调用方契约变更：entry388 重跑须 -LeaseOwner/-LeaseCard、vitshell_smoke 取证须 -ForensicsOwner（空值 fail-closed）**） |
| 445 | E2E-WEBUI-SKELETON-1 | done PASS（2026-11-21 e2eskel445/free：agent/webui/e2e/ 装置=mock HTTP+vite+Playwright headless，`npm run test:e2e` 场景 1 tutor 全旅程六断言；主管复跑 exit 0 亲证；产品代码零改动；**渲染面债 E2E-WEBUI-1 第一腿落地**；后续场景扩展随 UI 卡增量加） |
| 443 | SIM-LIVE-SCORE-LINK-1 | done 整卡 PASS（2026-11-21 零栈 854 测+真栈手测 lead 亲跑：装载→查看谱面→svg 实体+42 音/4/4 meta live 出图；新只读端点 material_score 守门六态；teardown 哈希还原亲证） |
| 444 | TUTOR-INPUT-TYPE-1 | done 整卡 PASS（真栈腿已于 2026-11-21 随 443 窗执行：数字步 spinbutton/词步 textbox 直交模进→3/4；零栈段 845 测含新 8 例） |
| 400 | SCORE-DRAFT-CONTRACT-1 | done 报告交付 PASS 候取舍裁定（2026-11-21 draftct400/free：推荐方案 C=.mid+小 manifest 存 .vit_agent store；9 取舍点+5 子卡建议+R1-R16 矩阵；V2 store 生命周期前提修正入卷；T1-T9 候主管/用户晨会裁定后发实施卡）（2026-11-21 inputtype444/free：answer_kind 服务端判定（全数字=number 缺省 v0 兼容）+UI 显式 text 切换；845 测含新 8 例主管复跑亲证+437/438 零删减；**偏差登记：代理自行 push origin/main=越权但内容均系已盖章提交，后续派发词恢复禁令**；真栈 PASS（2026-11-21 与 443 同窗：数字步 spinbutton/词步 textbox 直交模进→3/4）） |
| 446 | E2E-WEBUI-SCENARIO-2-PROJECT-JOURNEY | **done 主管验收 PASS（2026-11-21）**：9 断言场景2+run-all 聚合器；三门绿（e2e×3+test 867+build）双树复跑；主管抽审=tutor 场景零 diff+聚合器正确；f925885c→merge d626dd06+coord bd69d431；**注意：真栈在线时跑 e2e 须 E2E_MOCK_PORT 覆盖（7878 冲突）**；E2E-WEBUI-1 渲染面债第二腿落地 |
| 447 | W06-PLAYER-CMD-RECON-1 | done 零栈勘察交付待验收（2026-11-21 playerrecon447/free：REPORT.md 203 行 64 锚点——内核 13 transport/track 命令+audition.*10、agent 13 可达；缺口 A3/B5/C4；W07 零新增命令；**最大风险=ComparePair 互斥纯浏览器层，跨面互斥候裁定**；草案 W06-PLAYER-AB-1/W07-BEATPAD-1 在报告附录未入池） |
| 448 | BOOT-DRAFT-PRISTINE-EXEMPT-1 | **done 整卡 PASS（2026-11-21 用户手测：空白草稿新建首开不弹三键卡确认；[裁定](../rulings/2026-11-21-vitshell-handtest-round.md)）**（零栈段：六门判据 fail-closed+宿主 cmake/ctest；merge 19a61449+宿主 0f72887） |
| 449 | SCORE-DRAFT-STORE-1 | **done 主管验收 PASS（2026-11-21）**：scoredrafts 新包 4 文件/18 用例（R1-R4/R8-R12/R16+软上限+防逃逸负例+fork 前提验证）；主管复跑 build+定向 test 亲证绿；22b9fbcc→merge b2bfef3d；450 解锁 |
| 450 | SCORE-DRAFT-BRIDGE-1 | **done 主管验收 PASS（2026-11-21）**：score_draft_bridge.go 装配+catalog 四 spec+harness 四 case；9a57ee6f→merge c1b73846；**主管裁定两上裁点：①4 命令=契约 §5.2 枚举正确（「五件」为发卡笔误）；②save/delete MutatesProject=false 正确（§3.6 草稿不进 history）**；451/452 解锁 |
| 451 | SCORE-DRAFT-UI-1 | **done 主管验收 PASS（2026-11-21）**：侧栏四命令+三态列表+软上限披露+载入网格守卫+保存确认框+休止显示；979 测+render 21 断言（主管抽审 scoreworkbench 136/136）；T9 双红线断言在卷（apply-only writes+转正 pending-452）；70499bf2→merge f01f2bc4 |
| 452 | SCORE-DRAFT-PROMOTE-1 | **done 主管验收 PASS（2026-11-22 抽审 promote 定向+harness 绿+scoreworkbench 153/153）**：显式 promote_score_draft+复制语义+空容器路径+回读核对+451 入口激活；81039d98→86b32c96；真栈转正回读腿随 M2 收口窗 |
| 453 | SCORE-DRAFT-LIFECYCLE-1 | **done 主管验收 PASS（2026-11-22 三用例复跑亲证）——判定性结论：R5/R6/R7 fork/rebind 携带零产品代码**（ForkAgentStore 整树+rebindTree 自动改写，集成测试三面证）；R15 披露增量恰 2 文件在授权内（双面披露句与清单同源）；adcc5b35→merge c85611cf；**400 五子卡链全落地（存储/工具/UI/转正/生命周期）** |
| 454 | YUE-SCORE-TRANSFER-LEGC-SMOKE-1 | **done PASS（2026-11-21 主管跑腿亲证）**：T0-T6 七腿+干跑 4 场景+442 门槛沙盒 5 例；c6c77564/f4402631；**真栈首跑暴露装置缺陷=lease 台账读取缺 -Encoding UTF8（中文标记 GBK 误读），主管关键路径修复 47d6cd66**；腿C run1 已执行（440 行） |
| 455 | RENDER-NONRT-REACH-1 | **done 整卡 PASS+landed（2026-11-21 真栈 A/B/C 九腿：B 门开判定键全中（REPREPARE+kOffline+consistent=1）+Surge 门开门关差 0.02dB+GR 双形态同形零恶化；翻默认 f1c55ca6+C 无 env 复跑亲证+ctest 17/17；main gitlink 已 land（含 331+455+翻默认三提交）——[RESULT](../runs/RENDER-NONRT-REACH-1/realstack_20261121_1940/RESULT.md)）——331 缺陷 engine 域闭环** |
| 456 | W06-PLAYER-AB-1 | **done 主管验收 PASS（2026-11-21）**：audioPlayer 域 12 文件+卡级互斥接线（C1 三态互斥/C2 loop 模拟+clear_loop 收尾/C3 零路由 B5 未做=边界/C4 旧调用零改动回归 954 全绿）；914→954 测+render 9 面（主管抽审 audioPlayer 45/45）；7ba83da4→merge 0ec92f0c；真栈三态互斥烟测+旧混音 audition 回归留 lead |
| 457 | W07-BEATPAD-1 | **done 主管验收 PASS（2026-11-21）**：beatPad 域 9 文件+1143 行——tap 本地（滚动窗/中位数±25%剔除）+演示拍号局部态（不写工程）+Web Audio 合成拍点+set_tempo 应用缝（回读容差 fail-honest）；907 测+build+render 9 面（主管抽审 beatPad 40/40）；2de4523b→merge 45d0cc21；**模块未挂载 App（自包含，消费端接线另派）**；真栈应用速度腿随 456 窗 |
| 458 | RECEIPT-VOCAB-ALIGN-1 | done 主管验收 PASS（2026-11-22 gate 盖章：334 词汇线三站点全清；域外 goalrunner_chat.go:2704 同形态观察=词汇语义债挂账不阻收；f21991c9→main；[PROGRESS](../runs/RECEIPT-VOCAB-ALIGN-1/PROGRESS.md)） |
| 459 | SRC-TIMBRE-V3-PRESET-1 | **真栈腿 PASS 候用户挑选（2026-11-21：capture 6/6+probe alive 6/6+sample 6 枚 LISTENING；[REALSTACK-RESULT](../runs/SRC-TIMBRE-V3-PRESET-1/REALSTACK-RESULT.md)）**（零栈段：60 候选/5 族+转录+桥接+装置；两处装置现场修=标识符动态解析+按 id 提取）；用户选定后 state 固化入模板收口 |
| 460 | YUE-STYLE-WORDING-MAP-1 | done 主管验收 PASS（2026-11-21 复跑亲证 7 用例；merge 96c58c6e；genapi 词形映射层+fail-honest 透传；真栈听核留 lead 窗） |
| 461 | SRC-PRESET-CHAT-WIRE-1 | **done 主管验收 PASS（2026-11-21 抽审 TestPreset 绿）**：preset 三件+能力路由；三裁量裁定采纳（preset.current=会话内装载记录诚实源；sidecar=459 模板腿专用物；non-midi 词表=既有行为不扩）；dc47a615→8a7e54b1；**演示重跑候 464 修复后与 M2 听核合并窗（lead+用户）** |
| 462 | SCORE-EDIT-PITCH-DRAG-1 | **done 主管验收 PASS（2026-11-21 抽审 scoreworkbench 146/146）**；伴生裁定=采纳（smoke clickSymbol 音高感知=新交互语义对齐，y=72 传参语义保真非弱化）；d2a06afb→651681af；**用户复测候 463 同窗**（点击改音高/拖动/Godot 回刷三项一次验） |
| 463 | KERNEL-GODOT-REFRESH-1 | **done 主管验收 PASS（2026-11-21 抽审：Godot 仓 f3e68ac 在+VERIFY.md 工件在+主仓 coord 已入）**；勘察负结果（内核 PUB 无音符事件）与零 agent/内核改动方案采纳；**用户复测候 462 同窗** |
| 468 | FFPARSE-ADAPTER-1 | **done 主管验收 PASS（2026-11-22 TestFFP 复跑亲证）**：ffparse（One FFPr 两代/Twin3 FT3i 三版本+CuSV 残留 31 枚诚实披露）+411 枚真样本金样普查+one/twin3 manifest 骨架+Twin3 槽域表+Keys 候选+F1-F3/听核装置；336bb676→merge f2835b40；真栈腿（面捕获+F1-F3+Keys 渲染）=lead 进行中 |
| 471 | SIM-WIDGET-MOUNT-1 | **done 主管验收 PASS 合入 f3260ff5（2026-11-22 晚窗）**：挂载面=ProjectSurface tutor 节奏环节区（唯一锚点 data-beatpad-rhythm-card；依据 W07 unit+437/441/443 先例，谱面工作台候选排除）+fail-honest 反馈位；render 探针实锤对比度缺陷域内修复；主管复跑 1003 测+build+render 11 面+E2E 3 场景双树亲证+合入后主仓四门绿；真栈 set_tempo 腿=472 装置+lead 窗——**SIM 音乐控件三件（谱面/播放器/Tap）齐** | 
| 470 | VST3-PROGRAM-LIST-1 | **done 整卡收口（2026-11-22 晚窗，零栈+真栈腿完成）**：内核 plugin_list_programs/plugin_set_program 通道能力 PASS（诚实三态+回读+flush 同径）；真栈七轮证成含 **UAF 根因修复**（回执构建悬垂 getDynamicObject→堆损坏楔死消息线程——lead 验收漏网亲认）+**IEditController 回退增量**；**终局通道地图=六件目标合成器预设库判负**（FabFilter 两件双路 no_interface；Waves 四件 IUnitInfo 可取但 program list=0 壳不披露）→预设解锁转参数面（One 转写候选卡）；[RESULT](../runs/STACKLEG-PRESET-TEMPO-1/RESULT.md) |
| 472 | STACKLEG-PRESET-TEMPO-1 | **done 整卡 PASS（2026-11-22 晚窗）**：装置交付（442/351/recents 逐字复用+DryRun/mock 干跑绿）+lead 亲跑真栈窗 runs1-7 收口（装置 v2 逐件容错/v3 换序判别两轮主管迭代）；**Leg A=470 通道地图终局+Leg B=457 set_tempo 真栈 PASS**（状态通道 96.5 亲证）；**盘上预设普查追加定谳：GUI 下拉=文件非接口——CODEX 789/Element2 553 条明文 XML+FabFilter 1290 .ffp+PA 4587**；456 audition 回归腿挂账候下窗；[RESULT](../runs/STACKLEG-PRESET-TEMPO-1/RESULT.md) |
| 473 | PRESET-LIB-KEYS-1 | **done 整卡收口（2026-11-22 晚窗）**：预设库清点（CODEX 789/Element2 1165/Surge 637+键盘 shortlist 38/41/22）+CODEX 映射 v2 27/174（域侦探+Tempo 语义旁证）+应用渲染装置（7 笔现场修；Leg S 三 WAV NON-SILENT）+**现场反查双例**（One=Old Piano 完美对齐 31/31 全通；Twin3=English Horn 指纹法 4 倍分离）——协作模式（用户手点=翻译器）验证；[DETECTION](../runs/PRESET-LIB-KEYS-1/DETECTION-20261122.md)；后续候选=预设对话面产品化接线（沿 461）/Twin3 标注积累/CODEX 消歧+锚复验微卡 |
| 469 | VOCAB-SITE3-1 | **done 主管验收 PASS（2026-11-22 新钉测试复跑亲证+chat 全包绿）**：第三同族站点对齐+词汇锚补登；c479e912——**334 词汇线三站点全清**（词汇裁定闭环） |
| 464 | SEED-MIDI-FIX-1 | **done 零栈 PASS（2026-11-21 主管复跑 verify 10/10）**：v2 MIDI 独立对拍过（checked 节奏版双锚+目录音高+总拍 16.0）；病灶钉死 transcribe_batch4.py:102/105；装置 MELODY_NOTES→v2 22 音；**模板随改前提被证伪=模板旋律本就是占位 p60 脚手架（用户「单音循环」初判的正解）**，错位旋律活体仅 catalog+装置两处均已修；unverified 转写对拍/听核门裁定落档；f9f14eb7→main 81918791；真栈重渲+alias 环+音区听核留 lead/用户 |
| 465 | SURGE-NORM-CONVERT-1 | **done 主管验收 PASS（2026-11-21 真栈亲证：recapture 476/476 写入读回全验证、关键参数全装载、oor 135→1；零栈重放把 out_of_range 135→1+64 族双源锚+对 XT 1.3.4 逐族核对；c544a274）**；装置读回核对域补丁（normalized 对账）随窗落地 |
| 466 | MULTIVENDOR-PRESET-CHANNEL-1 | **done 零栈勘察 PASS（2026-11-21 主管抽审：判定表+实锚亲证）**：FabFilter Twin3/One=**可转写装载**（One 纯归一化 float32 最简；Twin3 内部域同构 465；302+109 枚 .ffp 在用户文档目录）；Waves=厂预设不落盘（嵌入 shell）→通道只能参数面/state；PA=权威扫描无乐器（2 磁盘候选候 census）；Waves 渲染矩阵装置留 lead 晨跑；真栈验证腿 F1-F3 设计在 REPORT §2.4 |
| 467 | INSTRUMENT-ADAPTER-MANIFEST-1 | **done 主管验收 PASS（2026-11-22 复跑四包亲证绿）**：adapters 包（manifest/table/registry+版本门+出处字段）+surge-xt.manifest.json（66 控制类型+290 别名+健康面）+srcpreset manifest 驱动改造（**对拍零字节差+465 重放 6/6 等价证明**）+preset_wire 查表化+docs/INSTRUMENT_ADAPTER_MANIFEST_V1.md（用户「音源版 VPS 文档」契约落档）；7680c0d7；版本失配降级 stub 接口留好；461 假面域值红顺手修 |

### 2026-11-23 晚窗发卡（474–477，全零栈 flash 车道；GLM-5.4 主管决策流）

| 池序 | 卡 ID | 状态 |
|---|---|---|
| 474 | JOURNEY-DG2-RECON-1 | **done 勘察 PASS（2026-11-23 晚窗）**：J1–J10 映射（全部部分或缺失，J6/J7 缺失）+装置结构+三卡串行方案 A→B→C+风险 R1–R8；主管抽查 3 类锚点对上；**R1 契约×产品结构冲突、R4 报表面不存在→候用户裁定**（`../PENDING-DECISIONS.md` 2026-11-23 条）；[REPORT](../runs/JOURNEY-DG2-RECON-1/REPORT.md) |
| 475 | COMPOSITION-CANARY-RECON-1 | **done 勘察 PASS（2026-11-23 晚窗）**：§9 12 行证实 7/部分 4/证伪 0；§14.1 五项已有能力全部证实；修正=`apply_midi_note_patch` reply 自带全量回读；canary 11 步 7 步 as-is，硬挡=多轨 MIDI 导出+plan 工件；主管抽查 5 锚点对上；[REPORT](../runs/COMPOSITION-CANARY-RECON-1/REPORT.md) |
| 476 | TIMBRE-EAR-DESCRIPTORS-1 | **零栈金样 PASS 合入 0b647d99（2026-11-23 晚窗）**：`scripts/timbre_ear/` 描述子（34 维）+13 项金样，主管复跑 14/14；**真实渲染上的表现未验**（现有真实 WAV 为含鼓混音，须独奏渲染后再验）→ 续卡：477 改独奏渲染、476 补刺激锚定 |
| 477 | TIMBRE-EAR-GATE-DEVICE-1 | **零栈段 PASS 合入 693137eb（2026-11-23 晚窗）**：耳朵门渲染装置 library/sweep 两模式+sustain 刺激（模块属性覆盖，473 零改动）；442/351/recents 纪律段逐字复用；主管复跑 DryRun×4 与自检 9 checks exit 0；**真栈跑腿留 lead 窗** |
| 478 | TUTOR-LEGAME-BRIDGE-RECON-1 | **done 勘察 PASS（2026-11-23 晚窗）**：当前迭代有壳、缺课的正文六环节（开局导入 / 听辨改错 / 定速度 / 选方向 / 共同完成 / 命名导出）与非文字完成条件判定；判定核现成未接入（`edu_jam_chat.go:856-940`）；三方案、四张实施卡（桥-1…桥-4）；主管抽查 2 类锚点对上；DG2 清单重写与拆卡候用户确认；[REPORT](../runs/TUTOR-LEGAME-BRIDGE-RECON-1/REPORT.md) |
| 479 | COMPOSITION-PLAN-CONTRACT-1 | **done 契约草案 PASS（2026-11-23 晚窗）**：schema 22 字段、hooks 4 类、推荐 scoredrafts 同型宿主；取舍点 T1–T10（T2/T8 须用户裁定）；实施卡 C1–C4；候 T2/T8 裁定后发 C1–C3；[CONTRACT](../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) |
| 480 | EXPORT-MULTITRACK-MIDI-1 | **done PASS 合入（2026-11-23 晚窗）**：`export_midi` format 1 多轨 SMF，agent-local、零内核改动；风险面对齐 start_render；读回用既有解析面；主管复跑 build + 三包测试全 0；真栈端到端随 canary 验证 |
| 481 | LLM-SAMPLING-CONFIG-1 | **done PASS 合入 e17d1c3c（2026-11-23 晚窗）**：两处温度可配（`VIT_AGENT_LLM_TEMPERATURE` / `VIT_AGENT_LLM_VISION_TEMPERATURE`）+ `VIT_AGENT_LLM_REASONING_EFFORT` 可选透传 + 实际值入遥测；缺省请求体逐字节不变；主管复跑 build/test/vet 全 0；真栈端到端随 canary 验证 |
| 482 | LESSON-MATERIAL-FIX-1 | todo（明日派；两条谱例的空小节修复 + 《烈士墓前》补转写 + 全目录结构体检；零栈、flash 车道） |


























- 作曲线（2026-11-24 23:20 起，用户裁定 T2 = a、T8 = a）：**494** 存储 `03abfdf5`；**497** 分叉修正 `2b618b11`；**496** 注入 `713090d2`；**495** 工具与核对 `4a6840e3`；**498** 生命周期集成 `951d709c`——都 PASS，C1–C3 与生命周期验证合入完毕；**卡池无在飞卡**；todo：**501 PLAN-REALSTACK-TAX-1**（真栈腿与税单，候用户放行真栈窗）、**502 PLAN-PROPOSE-DISCIPLINE-1**（行为指导落位，第一步只出草案，候用户）、**500 FIX-TEST-AGENT-LOGS-1**（下一个窗口派）。取证 `../runs/COMPOSITION-PLAN-FORK-PROBE-1/REPORT.md`；裁定档 `../decisions/2026-11-24-composition-plan-rulings.md`；规格 `../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md`。
- 课程线（2026-11-25 凌晨）：**验收清单草稿 v1** 已写（`../lesson-designs/music-creation-unit2/ACCEPTANCE-CHECKLIST.md`），**候用户确认**——清单 §5 有 7 个点（主管默认在前，可整体回「都按默认」，见 `../PENDING-DECISIONS.md`）。确认后的顺序：只读勘察卡（逐行核对现状 + 两处技术未知）→ 主管拆实施卡 → e2e。M-6（课程接线）并入拆卡，不单独发。
- 卫生（2026-11-25 凌晨）：**499 FIX-LEGAME-FIXTURE-EOL-1** PASS 合入 `b7678b03`（在主检出复跑通过；main 的 Go 全量测试不再有已知失败项）；todo：**500 FIX-TEST-AGENT-LOGS-1**——agent 的测试把遥测与 prompt 渲染日志写进源码树的 `VitApp/Workspace/Logs/`（主检出里 `agent_prompt_render.jsonl` 已 1.17 GB，每跑一次全量再增加几十 MB）。

- **（12-01 00:0x 续）575 / 576 零栈 PASS 合入 `f1211fb45` 并真栈 PASS 归档**：575 进入下一道子题时编辑器按新窗口重绑（第三道出占位、小节号显示 3/4）；576 末格音符距小节线 14.2px。**产品入口 = main `f1211fb45`**（23:53 构建；含 565 终版、573、575、576）。**未闭合一项**：该版回归脚本 B3（被拒绝一次后于第 3 拍点击）真栈一次超时、原因未查到；零栈原样重放通过；用户 23:58 自行打开产品入口，栈归用户，**隔离复跑待栈空**（不得标为不稳定）。在飞：[577](todo/2026-11-30-577-SCORE-DROP-LABEL-OVERFLOW-1.md)（参考线标签溢出）→ [578](todo/2026-11-30-578-SCORE-ADAPTIVE-WIDTH-1.md)（谱面随窗口自适应拉伸，用户 23:2x 新需求）。并入 563 第 1 项：拍序号从 0 起数与题面小节号差 1。

- **（12-01 00:3x 续）577 / 578 零栈 PASS 合入 `afea868f8` 并真栈 PASS 归档**：参考线标签不出容器、无横向滚动条；谱面宽度随窗口自适应（默认视口 658 → 927px，封顶 1200，窄于最小可读宽度才出滚动条），回环一致，虚影 0.00–0.01px。**产品入口 = main `afea868f8`**（00:23 构建；备份 `_bin/good-afea868f8*`）。**上轮未解释的回归 B3 复跑通过**（16 过 / 0 败；定性为一次未复现的失败，原始输出留存）。**新开 [579](done/2026-12-01-579-SCORE-ADAPTIVE-ROWS-1.md)（在飞）**：实践三（2/4 拍八小节）在 1332 视口下每行两小节、谱面 1104px > 容器 928px 出横向滚动条、四行高于窗口——每行小节数写死、最小宽度未按拍号算；用户「给 8 小节能不能自适应」正指此层。栈空闲。
- **（12-01 01:1x 续）579 零栈 PASS 合入 `b273d1d14` 并真栈 PASS 归档**：实践三（2/4 拍八小节）在 1332 视口排成 3/3/2 三行、谱面 927px = 容器、无横向滚动条、编辑器高 582px；实践一回归 16 过、自适应 11 过、虚影 5 次 0.00–0.01px。**产品入口 = main `b273d1d14`**（01:05 构建；备份 `_bin/good-b273d1d14*`）。**在飞：无。栈空闲。** 交用户第三轮手测（清单 `D:/Vit_DAW_handtest/USER-HANDTEST-20261201-R3.md`）。
