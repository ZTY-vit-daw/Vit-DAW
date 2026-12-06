# KERNEL-NEWPROJ-NAME-1：内核 new_project 命令面接受工程名——新建《X》名实相符

- 发卡：GLM 主管决策流 / 2026-11-15 晚窗（承接=SHELL-4 验收遗留边界①③，用户裁定「内核随窗就绪」语义内的名实缺口）
- 派发确认：候排期（内核 C++ 域，非本轮 webui 线）
- 验收负责人：主管决策流 + 用户手测（新建工程名实相符）
- 池序 363；P2 / 0.5 天 / 依赖=无（SHELL-4 已合入）；PC

## 背景（SHELL-4 遗留边界，如实）

SHELL-4 已实现新建链端到端，但内核 `new_project` 命令面**不接受工程名参数**——「新建工程《X》」最终落草稿 `Unsaved.vit`（正式 run 三轮 `new_project_context_name=Unsaved.vit` 亲证）。用户语义期望：新建即得名。

## 目标

1. 内核侧：`new_project` 命令面接受可选工程名（或等价 save_as 命名链），落盘文件名/工程身份携带该名；旧调用缺名=现行为（草稿 Unsaved.vit）零回退。
2. agent 侧接线：launcher 新建指令（launcher_flow.go 已带 ProjectName）透传内核；回执/工程面显示名实相符。
3. 边界③一并裁定：空白 boot 草稿是否豁免首开治理三键卡（SHELL-4 验收采纳「语义正确」，本卡定夺豁免与否并实现）。
4. 持久化兼容（AGENTS §11）：新增字段/命令参数的旧状态缺省语义+旧记录往返测试。

## 非目标

- close-project/多工程热切换（既有降级维持）。
- 模板/参数化新建（后续）。

## 文件域

`VitApp/Source/...`（内核命令面+headless 服务）+ `agent/internal/`（接线）+ `agent/webui/src/`（显示名，如需）+ 烟测脚本断言扩展（新建名亲证）+ coord 工件；领取时回填精确清单。

## 验收标准

- 真栈烟测：新建《名字》→ 进工程 → 工程面/内核身份/落盘文件名实相符（替换/扩展 SHELL-4 新建腿断言）；
- go/vitest 三门+内核构建不回退；旧调用（缺名）行为回归测试；
- 用户手测名实相符。

## 停止条件

内核命令面改动牵动 VSP 契约或工程文件格式不兼容→取证上交裁定，不硬改。

## 领取/回执/验收：待回填

### 回执（kname363，2026-11-21）

- **执行**：分支 pc363-kname 提交 fd6a3f0c（11 文件 +571/-2）→ 合入 main 4e24ec3d（merge）。领取提交 ffb5c735（coord only）。
- **内核**：new_project 接受可选 `project_name`（fail-closed：缺名=现行为零回退；空/超长128/控制字符=整命令拒绝，沿 KERNEL-TIMESIG-1 先例）；具名写入 edit state `vit_project_name`（设在自动保存之后+`reloadProjectFromDefaultXml` 装载净化——boot/reload 草稿恒无名，防名字残留泄入 boot XML 污染显示面）；回执 echo `project_name`（仅具名时）；`get_project_state` 披露该键（仅非空时，未名回执形状逐位不变）。新增 `ProjectNamePayload.h`（解析/属性 ID 单一来源）。
- **落盘文件名语义（验收裁量留痕）**：新建链保持既有草稿机制（boot 草稿/recents/治理面负载不动）；名字随 edit state 进工程身份，经 save_as/save（内核直接序列化 edit->state）落盘携名（往返测试 B1/B2 亲证）；save_as 文件名仍由调用方提供——未立即物化《X》.vit 文件（boot 草稿/F11/recents 语义负载大，属停止条件邻域），如需「新建即落盘具名文件」由决策侧另卡。
- **agent 接线**：shadow Summary 镜像 `project_name`→`/agent/ui/state` project 记录透传（仅在场时设键）→webui `projectContextFromUIState` 优先显式名（缺席回退路径派生名=旧内核零回退）。launcher_flow/project_flow 两 directive 位已带 ProjectName（无需改）；Godot start_page `_create_new_project` 既有 `options["project_name"]` 透传自此被内核消费。
- **边界③裁定：登记不实现候裁定**——豁免触发点在仓库外宿主 launcher_bridge.cpp RunChain（`need_confirm=!current_path.empty()`）；仓内豁免只能 /agent/state 报空路径=说谎+破坏 LAUNCHER-CHAT-BE-1 同源对账。已登记 `coord/PENDING-DECISIONS.md`（2026-11-21 条目，含宿主域小改建议）。
- **验收门（各门原始输出末 5 行见 coord/runs/KERNEL-NEWPROJ-NAME-1/*.log）**：
  1. VitApp 主工程 Release 构建 exit 0：`VitApp.vcxproj -> D:\Vit_DAW_wt_pc363kname\VitApp\build\VitApp_artefacts\Release\VitApp.exe`（build_release.log）；
  2. ctest（独立 Tests 工程）exit 0：`100% tests passed, 0 tests failed out of 17`（+1=新 VitProjectNameTests：payload 解析 9 案/往返 2 案/旧兼容 2 案；ctest.log）；
  3. `go build ./...` exit 0；`go test ./internal/shadow -count=1` exit 0；`go test ./internal/chat -run 'Test.*(Launcher|ProjectFlow)' -count=1` exit 0（新增 TestSummaryMirrorsProjectName/TestUIProjectStatePassesThroughProjectName PASS）；
  4. vitest exit 0：`Tests 857 passed (857)`（含本卡 projectService 3 新案）；webui 生产构建（tsc+vite）exit 0。
- **过程缺陷（均已修，原始记录见 PROGRESS S4a/S6c）**：①后台构建采集方式缺陷（管道尾 exit 失真）重跑；②ProjectNamePayload.h `charAt` 不存在（C2039）改 `operator[]`；③UTF-8 无 BOM CJK 注释在 GBK 码页吞换行→C4716，新增文件全 ASCII 化；④tracktion saveAs dirty 门跳写（测试装置形态）C2 改存新目标。四处均非产品缺陷。
- **测试卫生**：VitProjectNameTests 纯 ASCII（含缘由注释）；新文件/新测试零 sealed fixture 触碰；worktree 构建产物（build-tests/）未跟踪未入库。
- **真栈烟测+用户手测**：留 lead（本卡零栈腿）。手测预期：启动台说「新建工程《X》」→ 进工程 → 工程面显示《X》（内核状态面携名）而非 Unsaved.vit；缺名新建=Unsaved.vit 现行为。
- **文件域**（领取时承诺回填）：VitApp/Source/Service/{ProjectNamePayload.h,VitHeadlessService.cpp,CommandDispatcher.cpp}、VitApp/Tests/{ProjectNameTests.cpp,CMakeLists.txt}、agent/internal/{shadow/shadow.go,shadow/shadow_test.go,chat/server.go,chat/ui_project_state_name_test.go}、agent/webui/src/project/{projectService.ts,projectService.test.ts}、coord 工件（PENDING-DECISIONS.md/runs/卡面/ROSTER）。443（SIM-LIVE-SCORE-LINK-1）webui 域零重叠（其已合入 main 后本卡分支才建）。

### 验收

- 状态：执行完成（done 待验收）。验收负责人：主管决策流 + 用户手测（新建工程名实相符）。
- 证据目录：D:/Vit_DAW/coord/runs/KERNEL-NEWPROJ-NAME-1/（PROGRESS.md 全程+各门日志+基线记录）。

### 领取（2026-11-21）

- owner：kname363（GLM-5.3-Flash / PC / 免费车道执行子代理会话）
- 领取基线：main 8b8fbaac（读卡时点 3dd4cd4c，两读之间 main 被并行 coord 收口推进，3dd4cd4c 为其祖先；本卡文件域与该两提交零重叠）
- 分支：pc363-kname；worktree：D:/Vit_DAW_wt_pc363kname
- 领取时主工作树：71 条其他会话既有改动（CURRENT-STATE.md、VitApp Workspace、coord/runs UI-* 工件等）——文件域与本卡不相交，不触碰。
- 执行边界：零栈腿（真栈烟测+用户手测留 lead）；边界③勘察裁定=登记不实现候裁定（触发点在仓外宿主 launcher_bridge.cpp，仓内豁免只能以 /agent/state 报空路径实现=对状态说谎且破坏 LAUNCHER-CHAT-BE-1 同源对账——证据见 coord/runs/KERNEL-NEWPROJ-NAME-1/PROGRESS.md S1）。
