# 551 LESSON-LOAD-ENTRY-PURPOSE-1：工程内「加载乐局文档」choose_file 缺 purpose → 宿主走打开工程链

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：主管开卡（2026-11-17 自主子代理裁定；533-D1 的漏改调用点，用户当晚手测中发现并报告）。
- 验收负责人：lead；真栈复验并入基线手测后的产品入口刷新窗。
- 优先级 / 依赖：P1 / 无（与 534-D6B S1+S2 文件域不相交）。

## 现象与证据（2026-11-29 18:29，用户产品入口手测）

- 在已打开的工程里点「加载乐局文档」并选 YAML → 宿主跑打开工程链（旧启动页出现），绑定未写成。
- 内核日志 `VitApp/Workspace/Logs/VitHeadlessServer2026-11-29_18-29-29.log:39379-39392`：末命令 `open_project`，`file_path` = `D:\Vit_DAW\coord\lesson-designs\music-creation-unit2\lesson-document.v0.yaml`，`open_project failed`。

## 根因（读码确认）

- `agent/webui/src/project/ProjectSurface.tsx:546`（`chooseDocument`）调用 `postLauncherChooseFile(requestId)` **不带 purpose**。
- 宿主 `launcher_bridge.cpp:459-540`：purpose 缺省 = 既有「选文件 + 打开链」，`StartChain(open_project)`；只有 `purpose == "lesson_document"` 才是「只选文档、回 `picked`、不启链」。
- 533-D1 只给新建乐局入口加了 purpose（`ConvergedLauncher.tsx:758`）；启动台「打开…」（`:718`）不带 purpose 属既有行为，不动。

## 范围

1. `ProjectSurface.tsx` 的 `chooseDocument`：改为 `postLauncherChooseFile(requestId, { purpose: "lesson_document" })`。其余逻辑不动（回执 `picked` → `loadFromPath` → `/agent/lesson/document/load` 已在位）。
2. 披露测试先红后绿：工程内加载发出的桥消息带 `purpose: "lesson_document"`；启动台「打开…」仍不带 purpose（既有断言不弱化）。
3. 只核对不修：取消与失败文案在工程内加载语境下是否通顺（宿主 `lesson_document` 分支的取消文案写的是「未新建乐局」）；webui 侧已有自己的取消文案（`已取消文件选择——乐局文档未加载。`）则无需改，回执说明即可。

## 文件域

`agent/webui/src/project/ProjectSurface.tsx` 及其测试（`ProjectSurface.lessonGate.test.tsx` 或同目录新测试）。宿主侧（Godot 仓）不动。越域停卡上报。

## 自动门

`agent/webui` 下全 exit 0：`npm run test`；`npm run build`；`E2E_MOCK_PORT=18785 node e2e/lesson-journey.e2e.mjs`（面板旅程，钉 `?lessonSurface=panel` 的既有形态不变）。e2e 端口只用 18780–18799。

## 停止条件

需要改宿主、Go 或 `LessonPanel` / `LessonConversation`；既有 launcher 测试因本改动需改期望。

## 真栈复验（lead，产品入口刷新后）

已打开的未绑定工程 → 「加载乐局文档」→ 选 YAML → 回执「已加载乐局文档」→ 面板 / 对话面挂载；全程无旧启动页、内核日志无 `open_project(…yaml)`。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`lessonload551`（新线；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_lessonload`；分支 `pc-551-lesson-load-purpose`；基线 main `a77e9dc43`（领取时工作树干净）。**零栈**：无启栈权（今晚真栈 = 用户基线手测 + 550）。

## 回执（执行侧 lessonload551，2026-11-29，零栈完成）

- commit `3871920e8`：`ProjectSurface.tsx`（`chooseDocument` 一处调用 + 两行注释，其余逻辑不动）与 `ProjectSurface.lessonGate.test.tsx`（+1 披露测试）。
- 先红后绿：红 = `expected undefined to be 'lesson_document'` → 绿（该文件 9/9）。
- 自动门（`agent/webui` 下，全 exit 0）：`npm run test`（110 文件 / 1269 测）；`npm run build`；`E2E_MOCK_PORT=18785 node e2e/lesson-journey.e2e.mjs`（13 章节）。
- 回归钉：启动台「打开…」不带 purpose 由既有 `launcherBridge.test.ts:173` 钉住，launcher 测试期望零改动。
- 文案核对：工程内加载的取消文案由 webui 自设（`已取消文件选择——乐局文档未加载。`），不消费宿主的「未新建乐局」，无需改。
- 工件：`coord/runs/551-LESSON-LOAD-ENTRY-PURPOSE-1/`（PROGRESS、红绿日志、三份门禁日志；45MB 完整测试日志留盘不入索引）。

## 验收（lead，2026-11-29 晚窗）

- **零栈腿 PASS，合入 main `6ffe44e35`**（[裁定](../../rulings/2026-11-29-551-LESSON-LOAD-ENTRY-PURPOSE-1-pass.md)）。主管审 diff：产品改动仅该调用点；主管复跑两个测试文件 20/20。
- **真栈复验未做**：留产品入口刷新窗（见上节口径）。卡归档 done，复验结果回填本节。
