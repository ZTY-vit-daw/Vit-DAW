# 613 INSTRUMENT-PLUGIN-SELECTION-1：演示/课程默认音源去 Surge 化——选型、下载与打包

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**底座已裁定；下载件已到（12-03 晚），lead 真栈实测完成——出声，48 段试听候用户耳听**（见文末「真栈实测结果」）。用户 2026-12-03 反馈第 2、6 条：「修补完成后放弃 Surge 作为测试演示的音源效果器；至少要有传统钢琴、提琴等音色、鼓点，再考虑合成器；由 lead 找候选，用户去找下载，未来打包进新安装包」。**用户 2026-12-03 晚裁定：「底座就用 Juicy SF」**（+ GM 音色库）。`[等待用户: 下载件放进 D:/Vit_DAW_handtest/_plugins/juicysf/（.vst3）与 D:/Vit_DAW_handtest/_soundfonts/（.sf2）；不必装进系统 VST3 目录——内核 instantiate_plugin 支持 plugin_path]`
- 下载清单（lead 2026-12-03）：必取 Juicy SF（Windows x64，https://github.com/Birch-san/juicysfplugin/releases ）与 GeneralUser GS（https://www.schristiancollins.com/soundfonts ）；可选对照 MuseScore_General、FluidR3_GM、sfizz + Salamander。
- 验收负责人：lead；用户耳听终验。
- 优先级 / 预估 / 依赖：P1（同时解掉第 2 条「节奏训练谱例音色」）/ 中 / 依赖 S1 格式 `instruments[]`（603 已合入）；修补后开工。
- 目标：课程与演示的默认乐器不再绑定 Surge；按「钢琴 / 提弦 / 鼓 / 合成器」优先级换用可再分发、可离线、VST3 的音源，并进入新安装包；节奏训练谱例改用打击类音色。

## 硬约束（lead 核实）

- 内核只宿主 **VST3**（`VitApp/Source/Service/PluginRackControlService.cpp:1326,1690`：CLAP 未实现）；必须 Windows 64 位 VST3。
- 要随安装包分发 → 许可证必须允许再分发；不能依赖账号 / 在线激活 / 许可管理器（展演机离线）。
- Surge 在测试夹具与 e2e 里被大量引用（标识符、10 参回读），本卡只换**课程/演示默认值**，不清理测试夹具。

## 候选（lead 2026-12-03 初筛，许可证来自公开资料，落地前复核原文）

| 角色 | 候选 | 许可证 | 形态 / 体积 | 备注 |
|---|---|---|---|---|
| 采样器（宿主上述采样库） | **sfizz**（SFZTools） | BSD-2 | VST3/AU/LV2，Win/Mac | 开源、持续维护；一个插件承载钢琴/弦乐/鼓 |
| 钢琴 | **Salamander Grand Piano**（Yamaha C5） | CC BY 3.0 | SFZ+WAV，约 390–400 MB | 需署名 Alexander Holm；有更小的 Slender 版 |
| 提弦 / 管弦 | **VSCO 2 Community Edition**（Versilian） | CC0 | SFZ，全集约 3 GB | 可只取弦乐分包；含钢琴/管乐/打击，无署名义务 |
| 鼓 | **AVL Drumkits**（Black Pearl / Red Bluff 等） | CC-BY-SA 3.0 | SFZ | 需核对 GM 打击映射；节奏例现用 channel 10 提示 |
| 全能兜底（GM 全套） | SoundFont 播放器 **Juicy SF**（开源，VST/VST3）+ **FluidR3_GM**（MIT）或 **GeneralUser GS**（自定义宽松许可） | 见左 | 约 30–140 MB | 钢琴/弦乐/鼓/合成器一次到位、GM 程序号客观可复现；音质一般 |

- 已排除：Spitfire LABS（EULA 禁止再分发，且 2026-10-31 已停更）；Decent Samples 自家音色库（EULA 禁止再分发）；需账号下载的各家免费版。

## 建议路线（候用户）

甲（推荐起步）：sfizz + Salamander（钢琴）+ VSCO 2 CE 弦乐分包 + 鼓一件 → 音质好、许可干净；鼓若需 GM 映射再补 FluidR3_GM 兜底。
乙：先只上 Juicy SF + FluidR3_GM，一件解决全部四类，快速替换 Surge，钢琴/弦乐音质升级留后。

## 后续拆卡（选型定了之后，由 lead 发）

1. 本机装机探针：逐件 `instantiate_plugin` + 发 MIDI + RTLEVEL 电平行 + 用户耳听（真栈，lead 占栈）。
2. 设计源落位：课程 `instruments[]` / 节点 `audition.instrument` 按新插件标识与 preset 声明；节奏例绑打击乐器。
3. 安装包：robocopy 进 `Common Files\VST3` 与采样目录、`verify_bundle.ps1` 增关键件、署名文件（CC BY）随包。
4. Edu 包重出 + 异地机复装验证。

## 2026-12-03 晚：Juicy SF 与 sfizz 对比（用户：「这两个方案都可以，你再调查一下看看哪个效果更好」）

**结论：音质上限 sfizz + 专用采样库更高；与 Vit 现有内核的契合度 Juicy SF 明显更好。决定性因素是音色库而不是播放器，最终应本机实测 + 用户盲听。**

| 维度 | Juicy SF（+ GM 音色库） | sfizz（+ 采样库） |
|---|---|---|
| agent 运行期换乐器 | **现成**：音色库/音色编号是自动化参数，内核 `set_plugin_param` 可直接切 | **不现成**：sfizz 官方把「需重载 SFZ 的参数」设为不可自动化；需内核补「加载预设」或一件乐器一个实例 |
| 覆盖 | 一个文件装齐 128 种乐器 + 鼓 | 每件乐器一个库 |
| 音质 | 取决于音色库：FluidR3_GM（约 140 MB，老牌全科）不如较新的 MuseScore_General（其精修版，约 35 MB）/ GeneralUser GS（约 30 MB，最常被推荐「只选一个」）/ Timbres of Heaven（>1 GB，细节最多） | Salamander 钢琴口碑好；VSCO 2 CE 弦乐「免费里最好之一，但偏松、不够精致」；AVL 鼓「免费里很好，5 层力度」 |
| 稳定性 | 最新 3.1.0；Windows 有滚动崩溃的历史 issue（是否已修未核实）；用户评价「有些毛边」 | 开源、持续维护；当前版本号与稳定性本次未取到可靠资料（检索限流） |
| 许可 | 插件 GPLv3；音色库 MIT 或宽松许可 | 插件 BSD；库 CC BY / CC0 / CC-BY-SA |

- 依据：内核 `handleSetPluginParam`（`VitApp/Source/Service/PluginRackControlService.cpp:1963` 起）走 `getAutomatableParameterByID`，只认自动化参数；Juicy SF 的 preset/soundfont 是带监听的音频参数（其仓库 `FluidSynthModel.cpp`）；sfizz 的文件加载参数不可自动化（SFZTools 更新日志 / LibreAV 收录的变更说明）。口碑类结论来自检索摘要，无逐条原文链接，装机实测为准。
- lead 建议（候用户）：**底座用 Juicy SF + 一个好的 GM 音色库**（满足「随时在对话里换乐器」）；**钢琴加挂 sfizz + Salamander**（示范用）；其余看盲听结果。

## 下一步：本机装机实测（需用户下载，lead 占栈）

1. 用户下载：Juicy SF（Windows x64，VST3）、GM 音色库（建议 MuseScore_General 与 GeneralUser GS 各一）、sfizz（Windows VST3）、Salamander Grand Piano（SFZ）、VSCO 2 CE（弦乐分包）、AVL Drumkits。
2. lead 在内核里逐件：实例化成功、`set_plugin_param` 能否切音色（记录参数表）、同一段课程素材（哆来咪第 1–4 小节 / 三十里铺前两句 / 一条节奏例 + 鼓）各出一版 wav、记加载时间与 RTLEVEL。
3. 用户盲听定课程默认音色；结果回填本卡，再开「乐器切换能力」卡（GM 程序切换 / 预设加载）与打包卡。

## 停止条件

- 用户确认装机清单前不下载、不装机、不改课程默认值；装机实测须 lead 占栈并留 RTLEVEL 与参数表证据。

## 领取 / 回执 / 验收

-（待填）

## 2026-12-03 晚：用户耳听裁定（[裁定记录](../../decisions/2026-12-03-instrument-default-timbres-ruling.md)）

默认钢琴 = Electric Grand Piano（0/2）；默认弦乐 = Viola（0/41）；特殊音色 = 弦乐 05/06/07（0/44 颤音、0/45 拨弦、0/46 竖琴；用户已复核确认整表）；打拍子 = Wood Block（0/115）；节奏例默认 = Marimba（0/12）；鼓组标准参考 = Power（128/16）、流行 = 808/909（128/25）；合成垫不用。用户要求：名称都写着，直接按名称用。生效路径：613-B → 613-C → **613-D（按裁定表切课程默认值，并解决用户第 2 条节奏训练谱例音色）**。
## 2026-12-03 晚：真栈实测结果（lead 亲跑；报告 [REPORT](../../runs/613-INSTRUMENT-PLUGIN-SELECTION-1/REPORT.md)）

1. **能出声**：Juicy SF 3.1.0 + GeneralUser GS v2.0.3 在内核里装载、设 bank/program、离线渲染全部成功；48 段试听在 `D:/Vit_DAW_handtest/LEAD-613-20261203/listen.html`（哆来咪 11 音色 / 东方之珠 6 / 节奏例 8 / 摇滚鼓型 5 / 训练鼓型 4 / 和弦垫 5，另鼓组原力度 9 段）。
2. **勘误**：上文对比表「音色库/音色编号是自动化参数，`set_plugin_param` 可直接切」只对**音色编号**成立。Juicy SF 没有音色库文件参数，音色库只在插件状态 XML 的 `soundFont/path` 被写入时加载。
3. **内核缺口**：内核没有读/写插件状态的命令；今天 agent 无法让它加载任何音色库。取证用的「带状态的明文工程 → open_project」不是产品路径。
4. 产品化裁定（lead）：613-B 内核 get/set plugin state 命令 + 真栈烟测 → 613-C agent 接线（状态补丁、设计源 `instruments[].soundfont`、课程默认乐器换 Juicy SF）→ 613-D 随包（插件 + 音色库 + 许可文本，安装目录相对解析）。原「后续拆卡」四步里的第 1 步（装机探针）已完成。
5. 候用户：耳听定课程默认音色（钢琴 / 弦乐 / 节奏例用哪几件、鼓组选哪套）；是否仍加挂 sfizz + Salamander 作示范钢琴。

## 归档（lead，2026-12-04）

本卡的选型、真栈实测与用户耳听裁定已完成（裁定表见 [2026-12-03-instrument-default-timbres-ruling](../decisions/2026-12-03-instrument-default-timbres-ruling.md)）。产品化拆三条：**613-B** 内核 `get/set_plugin_state`（已合入、2026-12-04 真栈烟测 10/10 PASS、卡 done）；**613-C** agent 接线与设计源 `soundfont`（执行中）；**613-D** 按裁定表切课程默认音色（待写卡）。本卡不再单独推进，归档。
