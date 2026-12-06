# VST3-PROGRAM-LIST-1：VST3 官方预设通道勘察+内核暴露（FabFilter/Waves 预设解锁正路）

- 池序 470；P1；PC；发卡=lead（2026-11-22，用户确认「肯定要」——用户实证自己就是经宿主预设下拉菜单看到预设列表的）；派发确认=用户 2026-11-22；验收负责人=lead（真栈程序切换+渲染验证）。

## 背景（通道认知定谳）

- 预设与参数是**两条通道**：参数面=当前状态读写（已通用于全部插件）；预设库=VST3 规范的 **IUnitInfo/IProgramList** 宿主级接口（用户在宿主里看到的预设下拉菜单=此接口）。
- 此前只查过「参数面有无 Program 参数」（FabFilter Twin3/One+Waves 四活合成器=无）——**未查内核宿主壳是否消费 IUnitInfo**。
- 三家现状：Surge=.fxp 全通（467 适配器）；FabFilter=.ffp 匿名槽位对齐卡死（Twin3 证伪/One 待验）；Waves=壳内嵌无文件。若 program list 通道可用→**FabFilter+Waves 预设库可能一并解锁**，免文件解析免 GUI 腿。

## 目标

1. **勘察（零栈）**：JUCE VST3 封装层（juce_VST3PluginFormat* / headless 变体）是否已取到 IUnitInfo/ProgramList 数据——grep `IUnitInfo|ProgramList|getProgramList|getUnitData` 系；结论三态：已取到未暴露 / 取到但需查询调用 / 封装未实现。
2. **内核暴露（若数据可得）**：命令面新增 `plugin_list_programs`（plugin_id→程序清单：名称/索引/program list id）+ `plugin_set_program`（切换+回读确认）；ZMQ 契约沿既有命令模式；fail-honest（插件不实现 IUnitInfo=诚实空）。
3. **真栈验证（lead）**：FabFilter Twin3/One + Waves 四活合成器逐件 list→挑键盘类程序→set→渲染非静音→**Keys 预设听核轮**（用户）。
4. 若 JUCE 封装未实现：评估最小实现面（VST3 SDK 头在 SDK 目录/接口查询代码量）或如实上交阻塞。

## 约束与验收

- 零栈门：勘察结论+（若实现）内核改动+ctest/build 绿+命令契约测试；真栈腿留 lead。
- 文件域：VitApp 内核域（勘察+命令面）+测试+`coord/runs/VST3-PROGRAM-LIST-1/`。
- §12；回执≤15 行。worktree：新建 `pc470-programs`（内核域）。
