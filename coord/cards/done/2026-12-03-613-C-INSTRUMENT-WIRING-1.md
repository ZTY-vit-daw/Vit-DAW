# 613-C INSTRUMENT-WIRING-1：agent 侧接线——设计源乐器带音色库时让 Juicy SF 真正出声

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**（授权依据同 613 / 613-B；零栈开发 + 真栈腿 lead 亲跑）。**613-B 合入 main 后才领取。**
- 验收负责人：lead；用户耳听终验。
- 优先级 / 预估 / 依赖：P0 / 中 / 依赖 **613-B**（内核 `get_plugin_state` / `set_plugin_state`）。
- 目标：乐局/课程的乐器声明里可以带一个音色库文件；运行时 agent 装载 Juicy SF 后，自动把音色库写进插件状态、校验音色库真的载入，再设 bank / 音色号。做完这卡，课程默认乐器才有可能从 Surge 换成 Juicy SF（实际切换随 613-D/611 随包落地，不在本卡）。

## 依据

- [613 报告](../../runs/613-INSTRUMENT-PLUGIN-SELECTION-1/REPORT.md) §3 状态块格式与 §6 裁定；参考实现 `…/lead-renders/ref.craft_project.py`（`juce_b64_encode/decode`、`real_state_layers`、`patched_inner_xml`）与对拍工件 `probe_full.crafted.doremi.xml`。
- 613-B 命令契约：`get_plugin_state {track_id, plugin_id}` → `state_base64`（引擎 `state` 属性原串）；`set_plugin_state {track_id, plugin_id, state_base64}` → `bytes_applied` / `readback_size_bytes`。
- 现行乐器计划与实例化：`agent/internal/chat/legame_audition_material.go`（`planInstrumentToRuntime`）、`agent/internal/lessonrun/course_audition.go`、`material.go`；内核调用经 `vspclient`（`instantiate_plugin` / `set_plugin_param` / `plugin_list_programs`）。
- 格式 v2：609-B 卡与草案 v2（`coord/decisions/2026-12-03-legame-format-v2-draft.md`）——`instruments[].plugin`（路径形态：含 `/` 或以 `.vst3` 结尾 = 包内相对路径）与 `instruments[].params`。

## 口径（lead 定）

1. **格式增一个可选字段**：`instruments[].soundfont`——字符串，包内相对路径（沿用 `plugin` 的路径形态规则与 MAT-PATH 校验：不得绝对路径、不得越界；`ValidateAssetFiles` 时文件须存在，扩展名 `.sf2` / `.sf3`）。只有采样器类乐器才写；缺省 = 不动插件状态。旧设计源没有这个字段 → 行为不变（§11：新增字段缺省语义 = 不启用）。
2. **新包 `agent/internal/pluginstate`**（纯函数，零 IO）：JUCE `MemoryBlock` base64 编解码；`SplitEngineState(stateBase64) → 外层/内层`；`PatchSoundFontPath(stateBase64, absPath) (string, error)`——只改插件 XML 的 `soundFont/path`，fxBank 的 `byteSize` 与 `content.data.size` 同步，其余字节保留。布局不是 Juicy SF 的（`VstW` / `CcnK` / `MYPLUGINSETTINGS` 对不上）→ 返回明确错误，不猜。
3. **运行时流程**（乐器声明带 `soundfont` 时）：`instantiate_plugin` → `get_plugin_state` → `PatchSoundFontPath` → `set_plugin_state` → **载入校验**：`plugin_list_programs` 首项不是 `Preset N` 形态（音色库真载入）→ 再 `set_plugin_param` 设 bank / 音色号。任一步失败 = 该乐器装载失败，按现有失败口径上报（不得静默回退到无音色库继续播放静音）。
4. **补丁缓存**：同一 (插件路径, 音色库绝对路径) 只做一次 get/patch，缓存补丁后的状态串；缓存键含两者的规范化路径与文件修改时间。缓存只在进程内。
5. **路径解析顺序**：设计源相对路径 → 课例包根；找不到再到 **随包资源根**（`<可执行文件目录>/resources/`）下按同一相对路径找（613-D/611 的安装布局）。两处都没有 = 装载失败并给出两处候选路径。
6. **课程默认乐器不切**：本卡不改任何课例的默认乐器声明，只加能力；默认音色已由用户裁定（[裁定记录](../../decisions/2026-12-03-instrument-default-timbres-ruling.md)），按表切换另开 613-D，不并入本卡。
7. 诊断面：装载结果里带 `soundfont_loaded: true/false` 与 `program_name_sample`（首个音色名），供回执与烟测断言。

## 文件域

- 新增：`agent/internal/pluginstate/`（实现 + 黄金测试）；`agent/internal/chat/` 内乐器装载流程的改动（`legame_audition_material.go` 及必要的调用点）；`agent/internal/legamedesign/{types,validate}.go`（`soundfont` 字段 + 校验）与 `testdata/format-v2/` 一份含 `soundfont` 的示例；`scripts/plugin_state_wiring_smoke.py` + `scripts/run_plugin_state_wiring_smoke.ps1`（经 agent HTTP 面的端到端：课程材料 → 乐器装载 → 出声）；`coord/runs/613-C-INSTRUMENT-WIRING-1/`。
- 文档回改：草案 v2 的 `instruments[]` 节补 `soundfont` 一行。
- 仅填两节：本卡「领取」「回执」。
- **不改**：内核、`lessonrun` machine/judge、课例内容与默认乐器、webui。越域 = 停下上报。

## 零栈黄金测试（`pluginstate` 包）

- 编解码：对拍 `coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/probe_full.crafted.doremi.xml` 与 `probe_full_drums.crafted.drums-rock.xml` 的 `state` 属性——解码→原样重编码逐字符相同；对拍 `probe_full_drums.crafted.*.xml`：从 doremi 的**默认态**（`run_20261203_200647` 的 dump 在 lead 手测目录，本卡用 `ref.craft_project.py` 的自检口径等价替代：以任一已补丁状态把路径改回空串再改成原路径 = 原串）。
- 补丁：改路径后内层 XML 只有 `soundFont/path` 一个属性变化；两个 fxBank 长度字段 = 新 chunk 长度；`VstW`/`CcnK`/`JUCEPrivateData` 尾逐字节保留。
- 拒绝：乱码、非 JUCE base64、布局不符 → 错误且不含状态块内容。
- 全部写 `t.TempDir()`，不写源码树。

## 真栈腿（lead 亲跑）

`scripts/run_plugin_state_wiring_smoke.ps1 -PluginPath <juicysfplugin.vst3> -SoundFontPath <GeneralUser-GS.sf2>`（经 agent 全链，真实三件套，按 AGENTS §5 的真实栈口径与现有 ps1 体系）：临时课例（复制到隔离工作区，不碰仓库样例）声明一件带 `soundfont` 的 Juicy SF 乐器 → 课程材料试听 → 断言：内核侧 `plugin_list_programs` 首项为真实音色名、RTLEVEL 出声、回执 `soundfont_loaded=true`；负对照：音色库路径不存在 → 装载失败且无静音播放。脚本 exit 0 = PASS。recents / Settings / default_project 快照还原纪律照旧。

## 执行侧做法

1. 续用/新建 worktree（由 lead 派发时指定），基线 = main 含 613-B 的提交。领取记 HEAD / status / diff --stat。
2. 顺序：`pluginstate` 包 + 黄金测试（先）→ 格式字段与校验 → 运行时接线 → 烟测脚本。先有黄金再写实现。
3. 门禁：`go build ./...`；`go vet`（三包）；`go test ./internal/pluginstate ./internal/legamedesign ./internal/chat -count=1`；全量 `go test ./...` 0 fail；旧设计源全量回归（13 份旧文档诊断不变）。日志落 run 目录。
4. 提交按逻辑变更分开（包 + 黄金测试 / 格式字段 / 接线 / 脚本），消息含卡 id，不 push。回执 ≤15 行。

## 验收标准

- 黄金测试全绿未 skip；13 份旧设计文档诊断不变（唯一差异 = 新示例里出现 `soundfont`）。
- 旧课例行为零变化：现有 e2e 与全量测试不变。
- 真栈腿 exit 0；负对照成立。
- lead 抽查：补丁函数 diff、缓存键、失败不静默。

## 停止条件

- 613-B 的命令契约与卡面不一致（以合入 main 的实现为准，差异上报）。
- 现行乐器装载流程没有适合的注入点，必须改 `lessonrun` 语义或 webui 才能接线。
- `plugin_list_programs` 在带音色库后仍返回 `Preset N`（说明内核侧另有问题）→ 停，带证据回 lead。
- 需要切课程默认乐器或改课例内容。

## 领取

- 执行侧：agent 子代理 `instrumentwire613c`（DSH，lead 派发）。
- worktree / 分支：`D:/Vit_DAW_wt_instrumentwire613c` / `pc-613c-instrument-wiring`。
- 领取基线：HEAD `ff8b250d7e6eadcf6f094fd14b167da70b765d96`（= main，含 613-B 合入）；`git status --short` 空；`git diff --stat` 空。基线记录 `coord/runs/613-C-INSTRUMENT-WIRING-1/baseline/claim.txt`。
- 领取时间：2026-12-04T18:15+08:00。
- 约束确认：零栈开发 + 真栈腿 lead 亲跑；不改内核 / `lessonrun` machine+judge / 课例默认乐器声明 / 课例内容 / webui；不 push。

## 回执

- 提交（分支 `pc-613c-instrument-wiring`，不 push；消息含 613-C 与卡 id）：`af2afc5e1` 包+黄金 / `84f6bec5d` 格式字段 / `067f3dd60` 运行时接线 / `082430996` 烟测脚本；本回执随 coord 运行报告提交。
- 门禁退出码：`go build ./...`=0；`go vet` 三包=0；`go test ./internal/pluginstate ./internal/legamedesign ./internal/chat -count=1`=0；全量 `go test ./... -count=1`=0（0 FAIL）；旧 13 份设计文档诊断基线 vs 当前逐行 diff=identical（154=154 行）。
- 黄金测试先红后绿：`gates/00-golden-red.log`（build failed 未定义）→ `gates/01-pluginstate-green.log`；对拍 doremi/drums-rock/dongfang：codec 原样重编码、repack 逐字符还原、补丁只改 `soundFont/path`+两长度字段、`VstW`/`CcnK` 段内其余与 `JUCEPrivateData` 尾保留、改空再改回=原串、乱码/布局不符报错且不含状态块内容。
- 缓存键=`(插件引用[路径形态时=规范化绝对路径+mtime], 音色库规范化绝对路径+mtime)`，仅进程内 map；证据 `TestSoundFontCacheAcrossInstances`（第二次无 `get_plugin_state`、set 每实例 1 次）与 `TestSoundFontCacheInvalidatedByMtime`（mtime 变→重取）。
- 失败不静默：缺音色库=422 `soundfont_not_found`（消息列课例包根+`resources` 两候选、**零内核命令**）；布局不符/程序仍 `Preset N`/参数不可应用=503 `soundfont_load_failed`，不设参数、不播放（对应测试见 run REPORT §5）。
- 格式字段：`instruments[].soundfont`（MAT-PATH + `.sf2/.sf3` + `ValidateAssetFiles` 存在性）；编译侧车携带 `soundfont` + 数值型 `params`（运行时 bank/音色号取值来源，必要桥）；新示例 0 E/0 W；13 份旧文档诊断不变、旧侧车黄金快照不变。
- 零栈脚本自检（执行侧）：`py_compile`=0；driver `--selftest` `SELFTEST PASS failures=0`；ps1 解析 0 errors；ps1 无参用法分支 exit 3；ps1 `-DryRun` exit 0；两脚本 UTF-8 BOM+CRLF。
- 真栈腿未跑（卡面：lead 亲跑）：命令与断言见 `coord/runs/613-C-INSTRUMENT-WIRING-1/REPORT.md` §4；端测覆盖边界=agent HTTP+kernel ZMQ+RTLEVEL 日志（kernel+agent berth，Godot/UI 不参与该面，脚本显式声明，按 532 D5 先例）。
- 未越域：内核 C++/`lessonrun`/课例/webui 零改动；唯一包外必要桥=legamedesign 编译侧车携带字段（理由见 run REPORT §1）。
- 完整证据：`coord/runs/613-C-INSTRUMENT-WIRING-1/`（REPORT.md + baseline/ + gates/）。
- 装置缺陷修复（真栈首跑 `run_20261204_183939` check 15 由 lead 判为装置缺陷、非产品缺陷）：RTLEVEL 日志窗口改**字节偏移**语义——新增 `read_kernel_log_from_offset`（`read_bytes()` + `data[offset:]` + UTF-8 decode；offset≥EOF 返回空，删除整文件回退），`wait_rtlevel`/`count_rtlevel_lines` 统一；负对照窗口日志被截断时记 `kernel_log_warning` 并按 0 行。提交 `e50b5e633`。
- 装置回归自检（零栈）：`--selftest` 新增中文多字节日志 + 字节 offset 用例（offset 前 RTLEVEL 行不计、offset 后新行计 1、EOF 外返回 0、`wait_rtlevel` 双向）；`SELFTEST PASS failures=0`（6 条 device regression 全 PASS）；`py_compile`=0；ps1 解析 0；未跑真栈、未改产品代码。
- 失败 run 日志零栈复算：271582 字节 / 271546 字符；旧字符切+整文件回退在 EOF 处=1（复现 check 15），新字节语义=0；全篇 RTLEVEL 仅正例 track 1007 一条。

## 验收

（lead 填）

## 验收（lead，2026-12-04 18:4x）

- **diff 亲审**：`pluginstate` 编码/补丁对拍 613 crafted 工件（字节级保留、布局不符不猜）；`legamedesign` 字段/校验/侧车携带（`compile.go` 为必要扩域，已核）；`chat` 运行时（解析→patch→set→programs 校验→bank/preset、进程内缓存、失败 422/503 不静默）；装置脚本。未改内核/lessonrun/课例/webui。
- **lead 门禁**：`go build ./...` 0；`go vet` 三包 0；全量 `go test ./...` **0 FAIL**（首轮）。真栈烟测首跑 `run_20261204_183939` **15/16**——第 15 条经取证判定为**装置缺陷**（RTLEVEL 偏移按字节取、按字符切，EOF 时 `offset > len(text)` 触发整文件回退，把正例那一行计入；产品侧 422 无 `commands`/`is_playing`，无新播放）；执行侧修复 `e50b5e633`（字节语义 + 删回退 + 6 条装置回归，selftest PASS 0），lead 复跑 `run_20261204_184307` **17/17 PASS、exit 0**（含负对照零播放、缓存命中、RTLEVEL 非静音）。
- **合入**：`c15c3059c`（实现）+ `213929fe6`（装置修复）。
- **端测覆盖边界（显式声明）**：真栈腿 = kernel+agent（无 Godot/UI）；断言面 = agent HTTP + kernel ZMQ + RTLEVEL 日志，UI 渲染面不在本卡；用户耳听终验随 613-D（课程默认音色）一起做。
- **残差**：无（613-D 的课程默认值切换与 click 音色另卡）。
