# 533-D1：新建乐局选文档走「只选文件」路径（YAML 过滤 + 不启打开链）

- 发卡：lead / 2026-11-26 晚建卡；GLM 主管决策流（ZCode PC）2026-11-27 修订根因与范围
- 派发确认：范围与排序经用户 2026-11-27 认可；**执行由用户另行指派（今晚 DSH），主管不得自行派发**
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P0 / 半天 / 无；真栈复验并入 D5 出声窗
- 目标：启动台「新建乐局」弹出的对话框只列 YAML；选中后宿主只把路径回给页面、不拉起 Godot；
  页面据此新建乐局并进工程。

## 根因（2026-11-27 主管静态亲核）

1. 对话框由 VitShell 宿主弹出（前端仓 `VitShell/file_dialog.cpp` 的 `ShowOpenProjectDialog`，
   过滤写死 `*.vit`）。原卡写「Godot FileDialog」有误。
2. 宿主 `VitShell/launcher_bridge.cpp` 的 `launcher_choose_file` 处理器在选到文件后固定
   `StartChain(open_project)`：关 DAW → 拉起 Godot 去打开所选文件 → 等 launch 回执。
   新建乐局选了 YAML 后，Godot 被多余地拉起一次；页面是靠这条链失败回执里的 `file_path`
   才继续新建的。这很可能就是 D2「先弹旧启动页」的成因（待 D1 合入后真栈复验）。

## 设计（接口冻结，下游不得改语义）

- 桥消息 `launcher_choose_file` 增可选字段 `purpose`。缺省或 `"open_project"` = 现行为，逐字节不变。
- `"lesson_document"` = 新路径：对话框过滤 `*.yaml;*.yml` + 所有文件，标题「选择乐局文档」；
  选中 → 回执 `status:"picked"` + `file_path`，**不调 StartChain**；取消 → `status:"canceled"`。
  烟测旁路（`config_.smoke_file_dialog` 非空）下同样只回 `picked`，不启链。
- webui：`postLauncherChooseFile(requestID, { purpose? })`——不带 purpose 时消息形状不变；
  `LauncherBridgeResultStatus` 增 `"picked"`；新建乐局只在 `picked` 时取路径，其余状态按失败
  披露宿主消息。「打开工程」的调用点（`ConvergedLauncher.chooseFileViaBridge`、
  `ProjectSurface`）不改。

## 文件域（越域 = 停下上报）

- 主仓：`agent/webui/src/launcher/launcherBridge.ts`、`agent/webui/src/launcher/ConvergedLauncher.tsx`
  及二者测试、`agent/webui/src/launcher/` 下新测试文件。
- 前端仓 `D:\Godot\project\vit-daw-frontend`：`VitShell/launcher_bridge.cpp`、
  `VitShell/launcher_bridge.h`、`VitShell/file_dialog.cpp`、`VitShell/file_dialog.h`、`VitShell/tests/*`。

## 并行与资源

- 零栈。与 533-D4（lessonrun / lesson 面板）文件域不相交。不得启动 VitShell / Godot / agent / 内核。

## 验收标准

- 主仓 worktree：`cd agent/webui && npm ci && npm run test -- src/launcher` exit 0
  （新增用例：无 purpose 消息形状不变；新建乐局带 purpose；仅 `picked` 取路径；`failed` 不再被当路径）；
  `npm run build` exit 0。
- 前端仓 worktree：
  `cmake -S VitShell -B VitShell/build-d1 -G "Visual Studio 18 2022" -A x64 -DVITSHELL_WEBVIEW2_DIR=D:/Godot/project/vit-daw-frontend/extension/third_party/webview2`
  与 `cmake --build VitShell/build-d1 --config Release` exit 0；`ctest --test-dir VitShell/build-d1 -C Release` 全过。
- 真栈（主管开窗）：桌面入口 → 新建乐局 → 对话框默认只列 YAML → 选中后无多余 Godot 拉起 →
  直接进工程（同窗复验 D2）。

## 停止条件

需要改 `purpose` 语义、触碰打开工程路径或治理链；构建环境缺件且无法在 worktree 内解决；
域外缺陷 → 只给锚点与最小复现，不扩修。

## 领取（已收回，卡回到 todo，可领）

- 2026-11-27 10:5x 主管曾派 ZCode 子代理 `pickerd1`（flash-worker）领取——**该派发未经用户授权**
  （用户开场要求先讨论不派发，主管误读为放行）；2026-11-27 11:4x 用户指令停止，子代理已停。
- **未完成、未验收、未提交**。基线：主仓 `b7edf8198`；前端仓 `f3e68ac`。
- worktree 原样保留（未丢弃，AGENTS §12），里面有**未提交、未验证的半成品**，续任者可自行决定接着用或弃用：
  - `D:/Vit_DAW_wt_d1picker`（分支 `pc-lesson-d1-picker`）：已改 `launcherBridge.ts`、
    `ConvergedLauncher.tsx`、`launcherBridge.test.ts`，新增 `ConvergedLauncher.lessonPicker.test.tsx`、
    `coord/runs/533-D1-PICKER/`。
  - `D:/Godot/vit-daw-frontend-wt-d1`（分支 `vitshell-lesson-picker-d1`）：已改 `VitShell/file_dialog.cpp/.h`、
    `launcher_bridge.cpp/.h`、`tests/launcher_presentation_test.cpp`；`VitShell/build-d1/` 为未验证的构建目录。

## 回执（pickerd1，2026-11-27 18:4x）

- 半成品**接着改、不重写**：接手时宿主 purpose 路由与两测试面已符合冻结接口，逐条审 diff 无缺项/语义偏差，仅复跑验收 + clean-first 重建排除陈旧产物。
- 主仓：`launcherBridge.ts`（purpose 可选，缺省消息形状不变）、`ConvergedLauncher.tsx`（只认 `picked`）、`launcherBridge.test.ts`（+8 用例）、`ConvergedLauncher.lessonPicker.test.tsx`（新）。
- 前端仓：`file_dialog.cpp/.h`（YAML 过滤 + 「选择乐局文档」）、`launcher_bridge.cpp/.h`（purpose 路由、只回 picked、不 StartChain、未知 purpose 降级 open_project）、`launcher_presentation_test.cpp`（+70，未弱化既有断言）。
- 四门 exit 0：webui `npm run test -- src/launcher`（4 files / 52 tests）、`npm run build`、cmake configure+build（生成器 `Visual Studio 18 2026`，卡面「18 2022」不存在）、`ctest` 3/3。
- 未覆盖：真实系统对话框的 YAML 过滤/标题目视、真实取消/失败面；未知 purpose 降级只有日志无自动化断言。

## 验收（lead，2026-11-27 18:46）PASS

- 提交：主仓 `27efdb074` → 合入 main `0354e662`；前端仓 `456d3d8` → 合入 `pc463-godotrefresh` `f3b410c`。
- 主管复跑：main 上 `npm run test -- src/launcher` 52/52 exit 0；D1 worktree `npm run build` exit 0；前端仓增量 `cmake --build ... --config Release` exit 0、`ctest` 3/3 exit 0。
- 接口亲核：缺省 `purpose` 消息键只有 `type`+`request_id`（逐字节不变）；`lesson_document` 分支在打开链之前短路、只回 `picked`、不 StartChain、smoke 计数器不推进；未知 purpose 记日志后按 open_project。
- 未覆盖（转入明天真栈窗）：真实对话框的 YAML 过滤与标题、真实取消/失败面、**D2 复验**（新建乐局不再弹旧启动页）、完整「桌面入口→新建乐局→选 YAML→进工程」旅程。
- 下一步：明天第一次真栈窗先跑 D1 手测 + D2 复验，再跑 535。
