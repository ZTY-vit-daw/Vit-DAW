# 611 EDU-INSTALLER-SINGLE-SETUP-1：Edu 安装包改为单一交互式安装器（去 cmd、内含课例工程包、可选安装目录与图标）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**设计已裁定，执行候用户排期**。用户 2026-12-03 晚原话：「现在的一键安装启动甚至无法选择安装地址、图标建立。能不能不要这个 cmd，就只有安装包，安装包正常走 inno setup 的安装界面，这样还可以选择安装地址和图标。」
- 验收负责人：lead（真栈腿占栈：装到临时目录实测）。
- 优先级 / 预估 / 依赖：P1 / 中 / 无；产出随下一次重出 Edu 包生效（与 612 一并异地机复装）。
- 目标：交付物只有一个 `Setup.exe`；双击走 Inno Setup 正常向导（可选安装目录、可选桌面图标）；装完后**无论从桌面图标、开始菜单还是安装目录启动**，课例工程包都能被找到，课可启动。

## 现状与缺陷（lead 2026-12-03 静态取证）

- 现交付 = zip：`Vit_DAW_Edu_1.0_Setup.exe` + `VitDAW-Edu-Project-1.0-…\`（课例工程包）+ `一键安装并启动.cmd` + `使用说明.md`。
- `一键安装并启动.cmd` 用 `/VERYSILENT /SUPPRESSMSGBOXES /NORESTART` 静默安装 → 没有安装目录与图标的选择；只有它传了 `-LessonRoot`。
- 安装器图标（`VitDAW_setup_1.0.iss:71-73`）启动 `Start-VitDAW.ps1` 时**不带课例根**，iss 也未写 `VITDAW_LESSON_ROOT` / 未把工程包并进 `{app}` → 走图标启动 = `bank_not_ready`「题库路径未注入，课不可启动」（`agent/internal/lessonrun/engine.go:194-197`）。而 `使用说明.md` 写的恰是「装完从桌面/开始菜单启动」。

## 目标形态（用户裁定）

1. 工程包并进安装目录（`{app}\coord\lesson-designs\music-creation-unit2\…` + `{app}\example-project\…`）。`Start-VitDAW.ps1:67-70` 已原生支持「合并布局」候选，启动脚本只需补缺省，不必新造机制。
2. 安装器走正常向导：保留 Inno 的安装目录页与任务页（桌面图标勾选）；依赖（VC++ / WebView2 / Surge）仍内嵌、缺了才装，UAC 仍只一次。
3. 删除 `一键安装并启动.cmd`；`使用说明.md` 改为安装器内的信息页/安装后说明（或随包 README），内容同步为「装完从桌面或开始菜单启动」。
4. 启动脚本与 `启动VitDAW.cmd`（安装目录内）保持可用，作为无图标机器的备用入口。

## 文件域

`scripts/assemble_exhibition_bundle.ps1`（App/Project 组装与 iss 生成）、安装器 iss 模板、`Start-VitDAW.ps1` 生成处、使用说明生成处、`scripts/verify_bundle.ps1`（增关键件：`{app}\coord\…\lesson-document.v0.yaml` 与三卷读数）；`coord/runs/611-EDU-INSTALLER-SINGLE-SETUP-1/`。越域 = 停下上报。

## 验收标准

- `verify_bundle.ps1` PASS；安装器内含课例工程包关键件清单。
- 干净临时目录安装（**不带 `/VERYSILENT`**，用脚本点掉向导或 `/SILENT` + 显式 `/DIR=`、`/TASKS=desktopicon`）exit 0。
- 以图标同样的命令行启动（`Start-VitDAW.ps1` 无参）→ `logs\launcher.log` 出现 `lesson-root=<安装目录>` 且 `corpus=3`。
- 同栈 `GET /agent/lesson/material_score?…ref=pitch-large-leap&first_bar=0&last_bar=4` → 200、notes=24；新建乐局可选到包内 YAML。
- 卸载 exit 0、程序件移除；拆栈还原 recents / Workspace 三文件并核哈希。

## 停止条件

- 用户另定排期 → 卡回 todo。

## 领取

- 2026-12-04 18:08 CST / 基线 `71d70ce97` / owner `installsingle611`（DeepSeek Harness 子代理，PC `ZTY\timoz`，非管理员）/ 分支 `pc-611-edu-installer` / worktree `D:/Vit_DAW_wt_installsingle611`；共享任务板 `task-2` 已由 lead 登记并 claim。

## 回执（≤15 行；完整证据见 [coord/runs/611-EDU-INSTALLER-SINGLE-SETUP-1/RUN.md](../../runs/611-EDU-INSTALLER-SINGLE-SETUP-1/RUN.md)）

1. 单一交付：`D:/Vit_DAW_handtest/_pkg/installer-out/Vit_DAW_Edu_0.94_Setup.exe`，998,975,529 B，sha256 `3d565041a5dd912027c099f8244894a9e21d4879af84418b42c9098113a602f6`；组装包 `D:/Vit_DAW_handtest/_pkg/VitDAW-Edu-App-0.94-20261204-1db0db515`（11,227 件 / 2.12 GiB）。
2. 组装 + ISCC 编译 exit 0（560.7 s）；`verify_bundle.ps1` **PASS**（11,227 件 sha256 全核；单安装器关键件 13 件、三卷读数、example .vit、许可 15 件）。
3. 零栈安装探针（同一生成 iss 的非提权同构变体）编译 / `/SILENT /DIR=<temp> /TASKS=desktopicon` 安装 / `/SILENT` 卸载均 exit 0；2,108 个安装件 size+sha256 对 MANIFEST 0 差异；桌面 + 开始菜单图标建立与移除；目录树关键件齐（`installer/`、`logs/` 仅空目录）。
4. 启动腿：安装目录 `Start-VitDAW.ps1` **无参**运行（VitShell 临时 stub，零栈）→ `logs\launcher.log` 实测 `lesson-root=<安装目录>` 与 `corpus=3`（快照 `evidence/launcher.log.snapshot`）。
5. 交付形态：iss 保留安装目录页 + 任务页桌面图标可选；VC++ / WebView2 / Surge XT 内嵌、缺了才装、一次 UAC；删除 `一键安装并启动.cmd` 及其生成，`使用说明.md` 改为安装器 InfoBefore/InfoAfter 信息页 + 安装目录内说明。
6. 随包：`{app}\resources\vst3\juicysfplugin.vst3`（Juicy SF 3.1.0，GPLv3）、`{app}\resources\soundfonts\GeneralUser-GS.sf2`（GeneralUser GS v2.0.3）、`{app}\resources\licenses\`（GPLv3 + 依赖 15 件 + GeneralUser 2 件）；课例工程包并入 `{app}\coord\lesson-designs\music-creation-unit2\...` + `{app}\coord\runs\LESSON-READINGS-1\readings.yaml` + `{app}\example-project\`。
7. 实现提交 `1db0db515`（`scripts/` 三件，消息含 611 + 卡 id；本卡回执与证据随下一提交入库）；**未 push**。
8. 边界：本会话非管理员，生产 Setup.exe 的交互 UAC 真装腿、真实三件套启动、`material_score` 200/notes=24 与新建乐局选包内 YAML 留 lead 真栈腿；其余零栈门禁全过。

## 验收

（lead 填）

## 验收（lead，2026-12-04 18:5x）

- **diff 亲审**：`assemble_exhibition_bundle.ps1` 增 `-SingleInstaller` 模式（课例包 + 示例工程 + `resources/{vst3,soundfonts,licenses}` 并入 app 包；iss 保留安装目录页 + 桌面图标任务页；InfoBefore/After；不再生成一键 cmd）与 `New-ExampleProjectPayload`（示例工程 blob 对拍）；`verify_bundle.ps1` 增单安装器关键件/课例根 token/随包音源 15 件许可；`PC-BUNDLE-590-README.md` 同步。越域检查：只动 `scripts/` 与 run 证据。
- **lead 门禁**：两脚本 `[Parser]::ParseFile` **0 error**；`-SingleInstaller -DryRun` **exit 0**——payload 1.32 GB / 2238 件 +12 生成件，布局 `{app}\coord\...` + `{app}\example-project\` + `{app}\resources\{vst3,soundfonts,licenses}`，无「一键安装并启动.cmd」。
- **执行侧证据**（详 [RUN.md](../../runs/611-EDU-INSTALLER-SINGLE-SETUP-1/RUN.md)）：`Setup.exe` 998,975,529 B sha256 `3d565041…`；ISCC exit 0；`verify_bundle.ps1` PASS（11,227 件 sha256 全核）；非提权同构探针 `/SILENT /DIR=… /TASKS=desktopicon` 安装/卸载 exit 0、2,108 件 size+sha256 对 MANIFEST 0 差异、图标建立/移除；安装目录 `Start-VitDAW.ps1` 无参 → `launcher.log` `lesson-root=<安装目录>` + `corpus=3`。
- **合入**：merge main `fcf6ff0a8`。
- **残差 / 端测边界（显式声明）**：① 生产 `Setup.exe` 的**交互 UAC 真装**与真实三件套启动、`material_score`、新建乐局选包内 YAML = 用户/lead 栈窗，本轮未做；② 本包由分支 `1db0db515` 构建，**早于 610/614 的内容改动**，最终交付包必须重出（与 613-D 随包音源一起）；③ 本机非管理员，探针用非提权同构变体，不能替代一次真实 UAC 安装。
