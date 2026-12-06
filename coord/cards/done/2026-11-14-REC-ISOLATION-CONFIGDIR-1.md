# REC-ISOLATION-CONFIGDIR-1：装置内核用户配置目录隔离（VIT_DAW_USER_CONFIG_DIR）

- 发卡：GLM 主管决策流 / 2026-11-14 晚窗（依据=[RECENTS-HYGIENE-1 终验裁定](../../rulings/2026-11-14-RECENTS-HYGIENE-1-pass.md) a 案采纳）
- 派发确认：已确认（主管发卡；**P3——栈空闲窗口执行，不占展演前主线**）
- 验收负责人：GLM 主管决策流
- 池序 351；P3 / 1 天 / 依赖=零（真栈腿候 PC 栈空闲，与 343 错峰）；L1-L2 / PC

## 背景

342 取证钉死：内核 open/save/save_as 成功后无条件 `prependRecentProject`（`VitApp/Source/Service/VitHeadlessService.cpp:1207/1353/1475`）写用户级 `%APPDATA%\Vit-DAW\global_project_config.json`——装置与用户旅程同权，纯纪律兜底（AGENTS §10 新条款）有崩溃窗口与竞态盲区。结构性根除=装置走独立用户配置目录。

## 目标

1. 内核加 env 覆盖入口：`VIT_DAW_USER_CONFIG_DIR`，`VitGlobalProjectConfig::getConfigFile()` 优先读该 env（含 projects 根的派生路径如受影响一并处理）；**fail-open**——未设时行为与现完全一致（老二进制语义不变）。
2. 装置 launcher（`scripts/dev_agent_smoke.ps1` 及同族装置脚本）统一注入 per-run 临时目录（与 VIT309_*/VIT301_GUARD 同款机制）；teardown 连目录清理。
3. 隔离面烟测断言：装置 run 后**用户真实 `global_project_config.json` 哈希零漂移**（不止净差零——是根本不被打开写入）。
4. 339 的 recents 种子机制改为种隔离文件（探针语义不变，自种自验更干净）；未发现其他断言依赖用户真实 recents（342 取证在案，若实现中发现反例→停止上报）。

## 文件域

`VitApp/Source/Core/VitGlobalProjectConfig.cpp/.h`（env 读取）+ `VitApp/Source/Service/VitHeadlessService.cpp` 仅在路径派生需跟随时的最小改动 + `scripts/` 装置 launcher 注入 + 测试/烟测断言 + `coord/runs/REC-ISOLATION-CONFIGDIR-1/`。禁动：prependRecentProject 写入逻辑本体（不改变用户旅程行为）、agent/WebUI。

## 验收标准

- C++ 编译 + 既有测试不回退；新增单测覆盖 env 设/未设两态。
- 真栈烟测（装置 run）：exit 0 + 用户真实 global_project_config.json 哈希前后零漂移亲证 + 隔离目录内 recents 正常工作（种子→读出链路活）。
- AGENTS §10 b 条款保留声明（兜底不撤销）。

## 停止条件

- env 覆盖导致内核启动/加载用户工程回归 → 停，取证上报。
- 发现烟测断言依赖用户真实 recents 内容且无法改种隔离文件 → 停，上交清单候裁定。

## 领取记录（2026-11-21 cfgiso351）

- 领取时间：2026-11-21；领取时基线：main 4d785180e2039fc36f348b91f1d5ce82734cc117（工作树已有改动均为他卡渲染面工件/CURRENT-STATE，与本卡文件域不相交）。
- 执行 owner：cfgiso351（GLM-5.3-Flash 免费车道执行子代理，PC）。
- 分支：pc351-cfgiso；worktree：D:/Vit_DAW_wt_pc351（自 4d785180 建立）。
- 文件域：VitApp/Source/Core/VitGlobalProjectConfig.cpp/.h + scripts/ 装置 launcher 注入 + coord/runs/REC-ISOLATION-CONFIGDIR-1/；与并行卡 398/444（webui 域）互斥不相交。
- 真栈烟测腿留 lead 候栈窗，本腿零栈（构建+单测+dry-run）。

## 回执（2026-11-21 cfgiso351，零栈腿完成）

- **commit**：分支 pc351-cfgiso 实现 commit d1248e4d（7 文件，510+/36-）；合入 main merge commit 85019adf。领取 coord 提交 f8430875+85c7e086。
- **run ID**：零栈腿无真栈 run；工件目录 coord/runs/REC-ISOLATION-CONFIGDIR-1/（构建/测试日志、dry-run 脚本、parse_check、PROGRESS）。
- **验收命令与退出码**（自证）：
  1. VitApp Release 构建 exit 0：`cmake -S D:/Vit_DAW_wt_pc351/VitApp -B .../build -G "Visual Studio 18 2026" -DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine` + `cmake --build ... --config Release` → `VitApp.vcxproj -> D:\Vit_DAW_wt_pc351\VitApp\build\VitApp_artefacts\Release\VitApp.exe`（末 5 行逐字见 PROGRESS/S7）。
  2. ctest exit 0：`ctest -C Release` → "100% tests passed, 0 tests failed out of 16 / Total Test time (real) =   2.43 sec"；Test #12 VitGlobalProjectConfigTests Passed（env 设/未设两态+隔离目录 recents 往返+用户真实文件字节级零漂移）。
  3. 装置脚本解析 4/4 PARSE OK（dev_agent_smoke / ui_bridge_smoke / vitshell_full_smoke 新改动 + 既有）；dry_run_isolation.ps1 exit 0（A1-A6）。
- **哈希对账现状**：单测 T3 用户真实 global_project_config.json 字节级零漂移已证（隔离 env 下内核不打开写入该文件）；装置脚本 teardown 的 SHA256 哈希零漂移亲证与隔离目录 recents 种子→读出链路活**属真栈腿，留 lead 候栈窗执行**。
- **实现边界**：VitHeadlessService.cpp 零改动（勘察确认内核 APPDATA 派生仅 VitGlobalProjectConfig.cpp 一处，无 projects 根派生需跟随）；prependRecentProject 写入逻辑本体未动；vitshell_zproduct_smoke 已有注入零改动；conv_cross_combo/legame_bind/w02_a1c 已适配 Get-RecentsPath 零改动；restart_agent_env_passthrough_check/run_entry_management_acceptance 不启动内核零改动。
- **端测覆盖边界声明**：本腿零栈——真实栈三断言（装置 run exit 0 + 用户真实 recents 哈希前后零漂移亲证 + 隔离目录内 recents 种子→读出链路活）未执行，真栈烟测腿留 lead 候 PC 栈空闲窗口。已识别边界：dev_agent_smoke 中途 throw 不触发尾部 teardown（与该脚本既有无全局 finally 模式一致），owner 手工 teardown 协议兜底；已知内核老二进制走 -SkipUserConfigIsolation 兜底（AGENTS §10 b 保留）。
- **构建偏差记录**：worktree tracktion_engine submodule 未检出，显式 -DVIT_TRACKTION_ENGINE_DIR=D:/Vit_DAW/tracktion_engine 借用主仓库检出树（98fb02009=pc331-sighyg，pinned b43974980 的后代，merge-base ancestor 已验证；与主仓库生产 VitApp/build 增量基线一致）。本卡改动不涉引擎接口。

## 验收

- 裁定文件 / 验收 commit：待回填（零栈腿待主管验收；真栈烟测腿候栈窗另记）
