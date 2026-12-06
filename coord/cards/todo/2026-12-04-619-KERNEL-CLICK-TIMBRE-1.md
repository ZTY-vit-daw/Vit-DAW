# 619 KERNEL-CLICK-TIMBRE-1：内核打拍子 click 换 Wood Block（引擎采样 hook + 随包资产）

- 发卡：lead（DSH 决策会话）/ 2026-12-04 晚窗
- 派发确认：**候用户/lead 排期**。依据：用户 2026-12-03 耳听裁定「打拍子 = Wood Block（0/115）」；[613-D click 只读勘察](../runs/613-D-COURSE-INSTRUMENT-DEFAULTS-1/CLICK-RECON.md)结论——现有命令面不可达，必须加内核 C++ 命令（本卡即该卡）。
- 验收负责人：lead（CTest + 真栈听核）；用户耳听终验。
- 优先级 / 预估 / 依赖：P2 / 中 / 依赖 611 的随包资源布局（`resources/`）；与 613-D 无代码依赖（613-D 只登记不消费）。
- 目标：内核新增「设置 click 采样」命令（含只读回读），让节拍器用随包 Wood Block WAV；打拍子音色从引擎内嵌默认换成用户裁定音色；失败 fail-honest，不改用户 Settings 永久状态。

## 勘察结论（已核，613-D CLICK-RECON.md）

- click ≠ 插件轨：引擎 `ClickNode` 是渲染图叶子节点（`tracktion_ClickNode.{h,cpp}`），无插件/FX 挂点；「挂 Juicy SF 轨当拍子」被禁止。
- 引擎**有采样 hook**：`Click::setClickWaveFile(engine, big/little, filename)` / `setMidiClickNote`（`tracktion_ClickNode.cpp:305-359`），写 `engine.getPropertyStorage()` 的 `clickTrackSampleBig/Small`；`Click::getClickWaveFile` 在文件缺失时回落内嵌 `bigclick_wav/littleclick_wav`（`:82-102`）。
- **VitApp 零调用点**：`VitApp/Source` 全量 grep `setClickWaveFile`/`clickTrackSample`/`ClickNode` 零命中；VSP 命令面只有 `toggle_click`/`set_click`（bool）与只读 `music_context.click_track_enabled`。
- 作用域风险：采样设置是 **engine 全局 PropertyStorage**，默认落 `<project root>/Workspace/Settings/Settings.xml`，**非按工程/课例**；需定义注入作用域与还原纪律（AGENTS §10 recents/Settings 纪律）。
- 现状 click 恒用 little 采样：`edit.clickTrackEmphasiseBars` 在 VitApp 零写点，重拍不区分。

## 口径（lead 定，落地前可复核）

1. **新命令**（VSP canonical）：`set_click_sound { big_path?, little_path?, restore? }` 或等价——只接受**绝对路径**（由 agent 从随包资源根解析后传入；内核不拼包内相对路径），路径须存在且可读，失败 fail-honest（不静默回落、不改半个设置）。
2. **只读命令/披露**：`get_click_sound` 返回当前 big/little 采样路径、是否随包、是否引擎内嵌默认（`embedded`），并进 `music_context`/只读清单与 `VspKernelReference` 闭包（AGENTS 陷阱：新增命令必须同时进 canonicalCommandMap/只读清单，否则 agent 侧 409）。
3. **作用域与还原**：命令设置 engine PropertyStorage；必须提供 `restore` 语义（或退出/换工程时恢复默认内嵌），不得永久改写用户 `Workspace/Settings/Settings.xml` 而无提示；真栈断言要做「设置→回读→还原→哈希/回读证明」。
4. **资产**：Wood Block（GeneralUser GS bank 0 / preset 115）先渲成 WAV（用 Juicy SF + 613-B/C 状态补丁与离线渲染腿；单发/重拍两条或同一条），随包落 `resources/click/woodblock.wav`（611 布局）；许可与来源进 `resources/licenses` 与 `resources/README.md`。
5. **不改**：不建插件轨冒充拍子、不改 `clickTrackEmphasiseBars`（除非另裁）、不动课程文档/设计源。
6. 重拍（big）与弱拍（little）是否用同一 WAV：先用同一 Wood Block 两条（可后续区分）；在回执说明。

## 文件域

- 内核：`VitApp/Source/Service/CommandDispatcher.cpp`（注册/只读清单）、`VitApp/Source/Service/TransportAudioService.{h,cpp}`（handler 调 `Click::setClickWaveFile`/`getClickWaveFile`；**注意 CommandDispatcher.cpp 无 BOM + CRLF + 中文注释，禁 sed -i**）、`VitApp/Tests/`（CTest 组）、必要时 `VitApp/Source/Service/VitHeadlessService.cpp`（只读披露）。
- 脚本/资产：`scripts/run_click_timbre_smoke.ps1` + driver（真栈腿 lead 亲跑；照 613-B 同型：442 租约门/快照还原/VERDICT）；渲染 Wood Block WAV 的生成器与产物（`coord/runs/619-KERNEL-CLICK-TIMBRE-1/`）。
- 包：611 的 `assemble_exhibition_bundle.ps1` 增 `resources/click/` 关键件（由 lead 在 611 重出包时合入；本卡只在回执给清单）。
- 仅填两节：本卡「领取」「回执」。越域 = 停下上报。

## 验收

- 零栈：VitApp 构建 exit 0；`ctest -C Release` 全组绿（新增 click 采样设置/回读/拒绝分支组）；脚本零栈自检（py_compile/selftest/ps1 解析/DryRun）。
- 真栈（lead 亲跑，kernel-only 或 kernel+agent）：设置随包 Wood Block WAV → `get_click_sound` 回读路径一致 → 开启 click 播放 → RTLEVEL/听核出声（音色为木鱼，用户耳朵）→ 还原默认 → 回读证明；负对照：路径不存在 → 明确错误且不静默回落、不改设置。
- 用户耳听：打拍子音色 = 木鱼；不刺耳、与课程材料不冲突。

## 停止条件

- 引擎 `Click::setClickWaveFile` 在当前子模块版本不可用/签名不同 → 停，带锚点证据。
- 设置必须永久改写用户 Settings 且无法还原 → 停，回 lead 改口径（可能需要工程级隔离层）。
- 需要改引擎源码（而非调用 API）→ 停，另裁。

## 领取

（执行侧填）

## 回执

（执行侧填；含 commit、CTest 组数、真栈 run ID、资产 sha256、还原证据）
