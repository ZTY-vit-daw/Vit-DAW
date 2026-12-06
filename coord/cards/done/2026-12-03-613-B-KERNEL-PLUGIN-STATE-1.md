# 613-B KERNEL-PLUGIN-STATE-1：内核 get_plugin_state / set_plugin_state 命令 + 真栈烟测

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认**。授权依据：用户 2026-12-03 裁定「底座就用 Juicy SF」+「未来打包进新版本安装包」；2026-11-17 自主子代理执行裁定。执行侧零栈；真栈腿由 lead 在合入前亲跑。
- 验收负责人：lead。
- 优先级 / 预估 / 依赖：P0 / 中 / 无前置（613-C agent 接线依赖本卡）。
- 目标：让 agent 能读写外部插件的**状态块**（不是参数）。今天内核只能设自动化参数；Juicy SF 的音色库路径只存在于插件状态里，没有这两个命令，课程永远加载不了音色库。

## 依据（lead 真栈实测，2026-12-03）

- 报告 [613 REPORT](../../runs/613-INSTRUMENT-PLUGIN-SELECTION-1/REPORT.md)：Juicy SF 3.1.0 + GeneralUser GS 已在内核里出声；走的是「带状态的明文工程 → `open_project`」，证明**内核把 `state` 属性递给 `setStateInformation` 这条路是通的**，缺的只是运行期写入口。
- 状态块线格式（全部已对拍）：
  - 引擎插件节点的 `state` 属性 = `juce::MemoryBlock::toBase64Encoding()`（`<字节数>.` + 每 6 bit 一字符，字母表 `.A–Za–z0–9+`，LSB 先行；**不是 RFC 4648**，`fromBase64Encoding` 无 `.` 即返回 false）。
  - 解开后 = JUCE `AudioProcessor::copyXmlToBinary`（魔数 `56 43 32 21` + LE32 长度 + UTF-8 XML）包着 `<VST3PluginState><IComponent>…</IComponent></VST3PluginState>`。
  - 落盘/恢复代码：`tracktion_ExternalPlugin.cpp` `flushPluginStateToValueTree()`（:1012）/ `restorePluginStateFromValueTree()`（:1069）。
- 参考实现（只读副本，可直接搬进 `scripts/`，注明出处）：`coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/ref.craft_project.py`（JUCE base64 编解码 `juce_b64_encode/decode`、分层 `real_state_layers`、补丁 `patched_inner_xml`）、`ref.instrument_probe.py`（内核 ZMQ 直连 `vsp_hello` / `send_vsp_command`、SMF 读写、`wav_stats`）、`ref.run_kernel_probe.ps1`（442 租约门、端口预检、快照→还原→哈希亲证、`KERNEL_PROBE_VERDICT` 行）。
- 内核锚点：`VitApp/Source/Service/CommandDispatcher.cpp` :3460（`get_plugin_parameters` 注册）、:3468（`plugin_list_programs`）；`PluginRackControlService.cpp` :1963（`handleSetPluginParam`，线程/回执样式参照）、:3217（`handleInstantiatePlugin`，实例定位参照）、:3360（`handleGetPluginParameters`）；`VspKernelReference.cpp` :150 起 `legacyReadOnlyCommands()`。

## 命令契约（lead 定）

1. **`get_plugin_state`**，参数 `{track_id, plugin_id}`（rack 内插件沿用 `get_plugin_parameters` 既有的定位口径）。
   - 回执：`status:"ok"`、`plugin_id`、`state_encoding:"juce-memoryblock-base64"`、`size_bytes`（解码后字节数）、`state_base64`（= 引擎 `state` 属性原串，**不做任何转换**）。
   - 取数前先 `ExternalPlugin::flushPluginStateToValueTree()`（与保存同源，否则拿到的是旧块）。
   - 只读命令：加入 `legacyReadOnlyCommands()`。
2. **`set_plugin_state`**，参数 `{track_id, plugin_id, state_base64}`。
   - 校验（全部回 `status:"error"` + 明确 `message`）：工程/轨/插件不存在；插件不是已装载实例的外部插件（`te::ExternalPlugin` 且 `getAudioPluginInstance()` 非空）；`state_base64` 为空；`juce::MemoryBlock::fromBase64Encoding` 失败或解码后 0 字节；解码后 > 16 MiB。
   - 应用（命令本就在 JUCE 消息线程上执行）：`pi->suspendProcessing(true)` → `pi->setStateInformation(data, size)` → `pi->suspendProcessing(false)` → `external->flushPluginStateToValueTree()` → `edit.markAsChanged()`。
   - 回执：`status:"ok"`、`plugin_id`、`bytes_applied`、`readback_size_bytes`（应用后立即按第 1 条重取一次的大小，供调用方判断插件是否真吃进去了）。
   - 写类命令：不进只读集，分类随既有 `isLegacyCommandWriteLike` 走。
   - 日志一行 `VIT_PLUGIN_STATE_SET plugin=<id> bytes=<n>`；**不得**把状态块内容写进日志。
3. 不加 VSP 别名、不动参数持久化通道（`VitPluginParamPersist.h`）、不动其它命令。已知交互（不在本卡处理，写进回执即可）：`set_plugin_param` 写过的参数会进 `parameters` 覆盖通道，重开工程时在状态块之后回放，对同一参数以覆盖通道为准。

## 文件域

- 改：`VitApp/Source/Service/PluginRackControlService.h` / `.cpp`（新增两个 handler）；`VitApp/Source/Service/CommandDispatcher.cpp`（两条注册，紧邻 :3460）；`VitApp/Source/Service/VspKernelReference.cpp`（**仅** `legacyReadOnlyCommands()` 增一行）。
- 新增：`scripts/plugin_state_smoke.py`（ZMQ driver：建工程→装载→取状态→补丁→写状态→断言→持久化往返→拆栈前校验；SMF 自生成，不依赖课例素材）、`scripts/run_plugin_state_smoke.ps1`（包装器：租约门 + 快照还原 + `cmake --build` + 起内核 + 调 driver + finally 拆栈 + 退出码）、`VitApp/Tests/`（仅当既有测试宿主可无加载实例地走到回执链时补三条拒绝分支断言）、`coord/runs/613-B-KERNEL-PLUGIN-STATE-1/`。
- 仅填两节：本卡「领取」「回执」。
- **不改**：`tracktion_engine/`、agent / webui / Godot、其它内核命令、`VitApp/Workspace/*`（运行态只经快照还原）。越域 = 停下上报。

## 烟测契约（脚本以退出码 0 = PASS）

`scripts/run_plugin_state_smoke.ps1 -PluginPath <juicysfplugin.vst3> -SoundFontPath <GeneralUser-GS.sf2>`，berth = **仅内核一个进程**。断言序列：

1. `new_project` → `add_track` → `import_midi_to_track`（driver 自生成的 C 大调音阶 SMF，写在 run 工件目录）→ `instantiate_plugin {plugin_path}` 得 `plugin_id`。
2. **负对照**：`plugin_list_programs` 首项形如 `Preset 0`（无音色库）。
3. `get_plugin_state` → 非空；driver 用参考编解码解到插件 XML，含 `<soundFont path=""`。
4. driver 把 `soundFont/path` 改成 `-SoundFontPath`（只改这一个属性，两个 fxBank 长度字段同步；做法照 `ref.craft_project.py`）→ `set_plugin_state` → `status:"ok"`。
5. `get_plugin_state` 回读含该路径；`plugin_list_programs` 首项为 `Grand Piano`（非 `Preset N`）。
6. `set_plugin_param` bank 0 / preset 0 → `start_render` → wav 峰值 > −60 dBFS。
7. **持久化往返**：`save_as_project` → `new_project` → `open_project`（内核自存的加密 `.vit`）→ `plugin_list_programs` 首项仍为 `Grand Piano`。
8. **空操作分支**：`set_plugin_state` 传一个外层魔数被改坏的块 → 回执 `ok`（内核不校验插件内部格式）但回读状态与写入前逐字符相同（插件拒收、无半套用）。
9. 拒绝分支：`state_base64` 为空、非法 base64、未知 `plugin_id` → 三条 `status:"error"`。
10. 卫生：finally 停内核、5555/5556 空闲亲证、recents / `VitApp/Workspace/Settings/Settings.xml` / `default_project.xml` 强制还原并核哈希；还原失败按环境中断非零退出。每次运行新工件目录，不覆盖旧 run。

退出码：0 = 全部断言通过；1 = 断言失败；2 = 环境中断（端口占用、构建失败、还原失败）；3 = 用法错误。最后一行打印 `PLUGIN_STATE_SMOKE_VERDICT <pass|assertion_failed|env_failure> exit=<n> recents_restore_ok=<bool> workspace_restore_ok=<bool>`。

## 执行侧做法（零栈）

1. 在 `D:/Vit_DAW_wt_kernel613b` 建 worktree，分支 `pc-613b-plugin-state`，基线 = `git rev-parse main`；领取时记 HEAD / `git status --short` / `git diff --stat`。
2. **先查 D 盘余量**（`Get-PSDrive D`）：可用 < 30 GB 就停，报 lead（11-24 有写满事故）。够则按既有内核卡的做法配置并构建：`cmake --build <worktree>\VitApp\build --config Release --target VitApp --parallel 4`，exit 0 为门。
3. 实现两个 handler + 注册 + 只读集一行。`CommandDispatcher.cpp` 是无 BOM + CRLF + 中文注释，**禁用 `sed -i` 直改**（528 事故：行尾变 LF 后 MSVC cp936 报 C2653）。
4. `ctest -C Release` 全组：既有组零回退；新增组（若有）绿。
5. 写两个烟测脚本。脚本自检只做零栈部分：`python -m py_compile`、PowerShell `[scriptblock]::Create()` 解析、`-?` 用法分支退出 3；**不要启栈**。把参考实现里的 JUCE base64 编解码做成 driver 内的自测（对拍 `coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/probe_full.crafted.doremi.xml` 的 `state` 属性：原样重打包逐字符相同）。
6. 一个提交（消息含卡 id），不 push；回执 ≤15 行写进卡并回报。

## 验收标准

- 执行侧：diff 只落在文件域；VitApp 构建 exit 0；`ctest -C Release` 全绿；脚本零栈自检通过。
- lead：diff 亲审（消息线程、`suspendProcessing` 配对、日志不含状态块、拒绝分支齐全）→ 合入 main → main 增量构建 → **lead 占栈亲跑烟测 exit 0**（run ID、工件、还原哈希入回执）。真栈腿在执行侧回执到达前不启动，避免同栈交错。
- 烟测在 main 上失败 → 带原始日志退回执行侧，不算通过。

## 停止条件

- 需要改 `tracktion_engine/`、参数持久化通道或 agent 侧才能成立。
- `getAudioPluginInstance()` 对直挂轨槽与 rack 内插件需要两套定位且既有口径不覆盖 → 停下报告，不自行发明定位规则。
- 既有 ctest 组变红且与本卡改动无关。
- 磁盘余量不足或构建环境缺件。

## 领取

- 执行侧：kernstate613b（GLM-5.3 / ZCode PC 子代理，2026-11-17 自主子代理执行裁定）。2026-12-03 晚窗。
- worktree `D:/Vit_DAW_wt_kernel613b`，分支 `pc-613b-plugin-state`。
- 基线：HEAD `95bbbaf064d2ec0e96df2cd4356bbd3dd0428d31`（= 领取时 main）；`git status --short` 空；`git diff --stat` 空。
- worktree 的 `tracktion_engine` 子模块按 gitlink `f1c55ca` 从主工作树本地补齐（主树只读克隆）。

## 回执

1. 实现：`PluginRackControlService.{h,cpp}` 新增 `handleGetPluginState`（先 `flushPluginStateToValueTree`，回引擎 `state` 属性原串 `juce-memoryblock-base64` + `size_bytes`）与 `handleSetPluginState`（校验链：非空→JUCE base64 合法且 >0 字节→≤16 MiB；`suspendProcessing` 包夹 `setStateInformation`→flush→`markAsChanged`；回 `bytes_applied`/`readback_size_bytes`；日志 `VIT_PLUGIN_STATE_SET plugin=<id> bytes=<n>`，不含状态内容）；定位沿用 `get_plugin_parameters` 口径（track+pluginBelongsToTrackGraph，rack 内含）。注册紧邻 :3460；`legacyReadOnlyCommands` 仅增 `get_plugin_state` 一行。
2. VitApp 构建：`cmake --build <wt>\VitApp\build --config Release --target VitApp --parallel 4` → **exit 0**（VS 18 2026；网络取 libzmq 失败 → `-DFETCHCONTENT_SOURCE_DIR_*` 指主构建树已解包源，仓库文件未动）。
3. `ctest -C Release`（`VitApp/Tests/build` 独立配置）：**20/20 Passed, 0 failed**（主树旧 Tests 构建只注册 7 组=陈旧；本构建为现行 CMakeLists 全量，零回退）。
4. 烟测脚本：`scripts/plugin_state_smoke.py`（ZMQ driver，10 条断言 + `--selftest`）+ `scripts/run_plugin_state_smoke.ps1`（442 租约门/端口预检/快照→强制还原→哈希亲证/build 门/finally 拆栈/`PLUGIN_STATE_SMOKE_VERDICT` 行，UTF-8 BOM+CRLF）。
5. 零栈自检全绿：py_compile exit 0；selftest 8/8（对拍 `probe_full.crafted.doremi.xml` state 属性原样重打包逐字符相同）；ps1 解析 OK；两脚本用法分支 exit 3；ps1 DryRun exit 0。
6. `VitApp/Tests/` 未补三条拒绝分支断言（卡允许写明原因）：拒绝分支在 edit/轨/插件定位之后，需活 Edit+已装载外部实例才走到回执链；PluginRackControlService 未编入任何既有测试宿主。
7. 已知交互（卡面要求写明）：`set_plugin_param` 写过的参数进 `parameters` 覆盖通道，重开工程时在状态块之后回放，同参数以覆盖通道为准。
8. 提交：`4f4835fdd`（分支 `pc-613b-plugin-state`，7 文件 +1334 行，仅文件域；未 push）。真栈腿未跑（按分工 lead 亲跑）；证据 `coord/runs/613-B-KERNEL-PLUGIN-STATE-1/EXECUTION-NOTES.md`（worktree 内，随提交入库）。
9. 真栈首跑 run_20261203_214418 环境中断（driver `zmq` 懒导入 NameError 被 wait_for_kernel 重试循环吞成超时，非内核结论）→ 修复提交 `5e0b68682`（分支已 merge main `c566e713e`；`zmq` 改模块级健壮导入，`run()` 在 `zmq is None` 时 exit 2；断言序列与补丁逻辑未动；selftest 新增不可达探针回归门——9/9 PASS 非 skip；py_compile / `-DryRun` exit 0 / 用法分支 exit 3 全绿；内核源码未变未重建）。待 lead 占栈重跑。

## 验收

（lead 填）

2026-12-03 21:5x：执行侧回执到达（`4f4835fdd`：两个 handler、注册、只读集一行、两个烟测脚本；worktree 构建 exit 0、ctest 20/20、脚本零栈自检 8/8）。lead：diff 亲审通过（消息线程、`suspendProcessing` 配对、16 MiB 上限、拒绝分支齐全、日志不含状态块）→ 合入 main `784d6c0ef` → main 增量构建 exit 0（`VitApp.exe` sha256 `15EC81AA…`）。**真栈烟测首跑以环境中断结束**（`run_20261203_214418`）：包装器全过、内核起、拆栈还原哈希一致；driver 首步 `name 'zmq' is not defined`（脚本缺陷：`zmq` 只在 `run()` 内懒导入）。未得到功能结论。已退回执行侧修脚本并补零栈自检，修好后 lead 重新占栈重跑。

2026-12-04 18:09 **真栈烟测重跑 PASS（整卡通过）**：main `4ff67c08d`（含 613-B 内核改动与脚本修复），run `run_20261204_180842`（`D:/Vit_DAW_handtest/LEAD-613B-20261204/runs/`）。lease owner=`lead` / card=613-B；kernel-only berth；main 增量构建 exit 0（`VitApp.exe` sha256 `15EC81AA40C692FF6079F564185ED719C86D415426919B245C28314E1B54D9BA`）；driver **10/10 PASS**：①建工程装插件 ②无音色库时程序名 `Preset N` ③get_plugin_state 非空且解出空 soundFont 路径 ④set_plugin_state 回 bytes_applied/readback ⑤回读含 sf2 路径且首程序 `Grand Piano` ⑥bank/preset 0 渲染峰值 > −60 dBFS ⑦存/新开工程往返仍是 Grand Piano ⑧坏块空操作状态逐字符不变 ⑨三条拒绝分支 ⑩卫生腿。拆栈：kernel 17844 停、5555/5556 释放、进程 0；recents / Settings / default_project 还原哈希亲证；`PLUGIN_STATE_SMOKE_VERDICT pass exit=0`。**卡移 done；613-C 解锁。**

