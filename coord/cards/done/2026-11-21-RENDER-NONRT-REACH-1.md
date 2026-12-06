# RENDER-NONRT-REACH-1：渲染 non-realtime 生效链勘察+修（331 回炉卡）

- 池序 455；P2；PC；发卡=lead（2026-11-21 晨会，331 真栈腿 FAIL 转出）；派发确认=free 车道授权；验收负责人=lead（真栈 A/B+E3/E5/E4 矩阵归 lead）。

## 背景

331 真栈 E4 A/B 腿（`coord/runs/VST3-SIGNAL-HYGIENE-1/stackleg_20261121_1830/RESULT.md`）：门开时 VIT331 判定键未达成。实证：渲染实例 prepareToPlay 以 nonRealtime=0 进入，1ms 后渲染 process perCallMode=kOffline，后无二次 prepare——331 的 prepareToPlay 模式感知守卫无触发机会。但静态代码 `tracktion_NodeRenderContext.cpp:137-139` 次序正确（先 setAllPluginsRealtime 再 nodePlayer->prepareToPlay，注释明确）——次序对而效果无，机理未定谳。

## 目标

1. **勘察定谳两假设**（先取证后动手，证据入 run 工件）：
   - H1 懒实例化空集：`findAllPlugins(*nodePlayer->getNode())` 在未 prepare 节点上取不到 VST3 wrapper 实例（实例在 prepare 期间才建），翻转落在空集；
   - H2 flag 语义脱钩：wrapper 的 setNonRealtime/isNonRealtime 与 processAudio 实际查询的 flag 不同源（node 层另行传播）。
   - 允许的取证手段：只读代码追踪+最小 log-only 插桩（env 门控 VIT455_TRACE，默认关，仿 331 面样式）在自有分支构建，不得改生产行为。
2. **修法**：落「non-realtime 翻转确实先于且达及 wrapper 实例的 prepareToPlay」——按勘察结论选最小侵入点（候选：翻转时机后移到实例集合可枚举后+prepare 前重翻转；或 node 层传播修正）。修后 VIT331_CONSISTENT_SETUP=1 时 331 判定键应达成（VIT331_SETUP prepareToPlay mode=kOffline + SIGNAL consistent=1）。
3. **回归红线**：门关（默认）生产行为零变化；门开 E3/E5/E4 矩阵（GR 直挂/rack/Surge）不回退——fix-B 行为不假设不变，E3/E5 按 309 口径复验（出声+披露在场）。
4. 零栈轮交付：勘察结论+修法 diff+冷构建 exit 0+ctest；真栈矩阵留 lead。

## 约束与验收

- 文件域：`tracktion_engine`（engine 分支，自 pc331-sighyg 续切 `pc455-nonrtreach`）+`coord/runs/RENDER-NONRT-REACH-1/`；VitApp/Go/webui 零改动。
- 验收：configure+冷构建 exit 0；ctest 既有面全绿；勘察证据链完整（H1/H2 判定+锚点）；§12 纪律；回执≤15 行。
- 停止条件：两假设均被证伪（翻转确实先于且达及 prepare）→ 停卡上交新证据（说明 331 判定键失败另有成因），不盲改。

## 证据索引

- 331 RESULT：`coord/runs/VST3-SIGNAL-HYGIENE-1/stackleg_20261121_1830/RESULT.md`（A/B 日志+锚点）。
- 锚点：`tracktion_Renderer.cpp:344`（setAllPluginsRealtime）、`tracktion_NodeRenderContext.cpp:137-139/161/196`（调用点三处）、`juce_VST3PluginFormatImpl.h`（wrapper 面与 VIT331 断言）。

## 领取（2026-11-21）

- 领取时间：2026-11-21 晚（PC，free 车道产线 nonrt455）
- 领取基线：engine 仓 `D:/Vit_DAW/tracktion_engine` HEAD=`98fb02009bc56be29007a930588b95016ef5f0dc`（pc331-sighyg）工作树干净，无领取前改动；主仓 main 工作树未触碰（本卡零主仓代码改动）
- owner：免费车道执行子代理 nonrt455（GLM-5.3 flash）／PC（Windows Git Bash）
- 分支：engine 仓 `pc455-nonrtreach`（自 pc331-sighyg@98fb0200 续切）；主仓 worktree `D:/Vit_DAW_wt_pc455`（branch `pc455-nonrtreach`，自当时 main HEAD 检出，仅作内核构建面）
- 本轮范围：勘察定谳（H1/H2）+修法 diff+冷构建+ctest 既有面；真栈 A/B+E3/E5/E4 矩阵归 lead
- 文件域：`tracktion_engine`（engine 分支）+`coord/runs/RENDER-NONRT-REACH-1/`+本卡 coord 文件；VitApp/Go/webui 零改动
- 执行进度日志：`coord/runs/RENDER-NONRT-REACH-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：nonrt455；engine 分支 `pc455-nonrtreach` 提交 `989e5638`（单文件 tracktion_NodeRenderContext.cpp +60/-1，未 push）；勘察定谳 H1/H2 双证伪，真机理=时序错位（wrapper prepare 在建图期 PluginNode ctor，翻转在其后、无二次 prepare，331 守卫不可达）。
- 修法：NodeRenderContext 构造内翻转后对已装载 ExternalPlugin 实例补 `prepareToPlay`（复用 331 wrapper 模式感知守卫重 setupProcessing）；env 门 `VIT331_CONSISTENT_SETUP` 镜像 wrapper parse，默认关=结构性 no-op；门开新增 log-only 标记 `VIT455_REPREPARE`（仿 331 面，供真栈腿亲证二进制身份与路径可达）。门开预期判定键：`VIT331_SETUP phase=prepareToPlay mode=kOffline nonRealtime=1` + `VIT331_SIGNAL setupMode=kOffline perCallMode=kOffline consistent=1`。
- 验收命令+退出码：configure exit 0（`cmake -S D:/Vit_DAW_wt_pc455/VitApp -B build_release -G "Visual Studio 18 2026" -DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine`）；冷构建 exit 0；增量收口构建 exit 0（吸收 VIT455_REPREPARE）；`ctest -C Release --test-dir build_tests` 17/17 全绿 exit 0。
- 被测二进制：VitApp.exe SHA256 `1c675ac667a3967d9e5fd4616fa604deceff805db07347fbbd4002c4d135e018`（2026-11-21 19:07，构建时 engine=pc455-nonrtreach@989e5638 前身工作树，最终增量含全部代码）；tr 探测 VIT455_REPREPARE/VIT331_SETUP/VIT331_SIGNAL 三标记在场。
- 证据：`coord/runs/RENDER-NONRT-REACH-1/`（SURVEY.md 勘察定谳+锚点索引；PROGRESS.md 全程）。331 B 腿原始内核日志原件：`D:/Vit_DAW_wt_pc331/VitApp/Workspace/Logs/VitHeadlessServer2026-11-21_18-21-30.log`（line 32027→32038 判定键时序亲证）。
- 边界与遗留：真栈 A/B+E3/E5/E4 矩阵（GR 直挂/rack/Surge、门开门关）归 lead；门开下 wrapper 以 kOffline 重建后 plugin 上报 latency 若与 kRealtime 不同属插件自身语义，渲染延迟补偿按 build 期（kRealtime）口径——如 E4 出声正常即无影响，异常时记新证据停卡；card 位于 todo/ 待 lead 验收后流转。
