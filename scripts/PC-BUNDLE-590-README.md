# 590 PC-BUNDLE-1：展演 PC 包组装 / 校验脚本（611 起 Edu 交付=单一交互式安装器）

本目录两脚本（卡 590 建立；卡 611 EDU-INSTALLER-SINGLE-SETUP-1 把 Edu 交付改为单一交互式 Inno 安装器。零栈：组装与校验**不启动** VitShell / VitApp 内核 / VitAgent / Godot）：

| 文件 | 作用 |
|---|---|
| `assemble_exhibition_bundle.ps1` | 从冻结 commit + 本机构建件组装交付包，产出 `MANIFEST.json` / `RUNBOOK.md` / 启动脚本 / Inno Setup 脚本（可选真编译）。**611 `-SingleInstaller`**：课例工程包 + 示例工程 + 随包音源并进 app 包，只产出一个 `Setup.exe`。不带该开关时仍可组装旧的双包（app 不含课例 + project 工程包）。 |
| `verify_bundle.ps1` | 零栈核对组装产物：MANIFEST 逐件 sha256+字节、关键件在场、launch 段路径与包内一致、启动脚本契约、运行时状态/未列文件 fail-closed；611 起在单一安装器 app 包上追加**合并布局课例根 + 三卷读数 + 随包音源三件**关键件检查。 |

详细勘察（dev-root 语义、agent 根解析、Godot 必须随编辑器+工程、排除清单、Surge XT 依赖、双包布局、尺寸）见 `coord/runs/590-PC-BUNDLE-1/RECON.md`（工控工件，不提交）。

## 611 单一交互式安装器（Edu 交付入口）

- 交付物：`<OutDir>/installer-out/Vit_DAW_Edu_<ver>_Setup.exe`，双击走 Inno 正常向导（安装目录页可改路径 + 任务页桌面图标可选）。
- 安装布局：`{app}\coord\lesson-designs\music-creation-unit2\...`、`{app}\example-project\...`、`{app}\resources\{vst3,soundfonts,licenses}\...`。
- 依赖（VC++ / WebView2 / Surge XT）仍内嵌、缺了才装，一次 UAC。
- `Start-VitDAW.ps1` 无参启动即命中合并布局课例根（`logs\launcher.log` 出现 `lesson-root=` 与 `corpus=3`），桌面/开始菜单/`启动VitDAW.cmd` 三个入口等价。
- 不再生成 `一键安装并启动.cmd`；安装说明在安装器信息页（`installer/info-before.txt`、`installer/info-after.txt`）与安装目录 `使用说明.md`。
- 随包音源（仓库外下载件）默认取本机 staging 路径，也可显式传 `-BundledVst3Path` / `-BundledSoundFontPath`，或设 `VIT_DAW_JUICYSF_VST3` / `VIT_DAW_GENERALUSER_SF2`。

```powershell
# 611 Edu 单一安装器：组装 + 真编译（零栈）
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\assemble_exhibition_bundle.ps1 `
    -SingleInstaller -MakeInstaller -RuntimeSourceRoot D:/Vit_DAW

# 零栈校验（单一安装器 app 包）
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\verify_bundle.ps1 `
    -BundleDir D:/Vit_DAW_handtest/_pkg/VitDAW-Edu-App-<ver>-<date>-<shortsha>
```

## 快速使用（590 双包模式，保留）

```powershell
# 1) 计划（不写盘；全源在场时 exit 0）
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\assemble_exhibition_bundle.ps1 -DryRun

# 2) 冻结 commit 后组装两个包（安装器需 Inno Setup 6）
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\assemble_exhibition_bundle.ps1 `
    -Commit 24bd26a80 -OutDir D:/Vit_DAW_handtest/_pkg -Mode All -MakeInstaller

# 3) 零栈校验（每个包 exit 0 才算过）
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\verify_bundle.ps1 -BundleDir D:/Vit_DAW_handtest/_pkg/VitDAW-App-<...>
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\verify_bundle.ps1 -BundleDir D:/Vit_DAW_handtest/_pkg/VitDAW-Project-<...>
```

真实启动/“从空目录启动 + 新建乐局”验收由 lead 在已登记的 PC-RUNTIME-STACK 窗口用安装器/包内入口执行，不在本脚本内。

## 关键参数

| 参数 | 默认 | 说明 |
|---|---|---|
| `-Commit` | `HEAD` | 冻结 commit；课例/图标/示例 fixture 均用 `git archive` 从该 commit 抽取（工作树脏改动不会泄漏进包） |
| `-OutDir` | `D:/Vit_DAW_handtest/_pkg` | 输出根；**禁止**在 git 工作树内 |
| `-Mode` | `All` | `App` / `Project` / `All` |
| `-PackageVersion` | `0.94` | 包名/安装器版本号 |
| `-RuntimeSourceRoot` | `D:/Vit_DAW`（存在时） | 提供构建件：`VitApp/build/.../VitApp.exe`、`agent/bin/{VitAgent,VspHub}.exe`、`agent/webui/dist` |
| `-FrontendRoot` | `D:/Godot/project/vit-daw-frontend` | Godot 前端工程（VitShell.exe 也在其 `VitShell/build/Release`） |
| `-GodotDir` | `D:/Godot` | Godot 编辑器 exe 所在目录 |
| `-MinimalFrontend` | 关 | 去掉 `addons/godot_cef`（392.7MB）与 `.godot` 缓存（174.3MB）；首启需重导入，默认全安全集 |
| `-MakeInstaller` | 关 | 调 ISCC.exe 真编译安装器；产物在 `<OutDir>/installer-out`（不污染包目录） |
| `-ExampleProject` / `-ExampleSidecar` | 冻结 commit 的 legame 手测 fixture | 最终展演示例工程建议 lead 手测窗生成后覆盖 |
| `-RequireSourceCommit` | 关 | 严格门：运行件来源检出 HEAD 必须等于冻结 commit |
| `-Force` / `-DryRun` | 关 | 覆盖既有包（仅 `VitDAW-App-*`/`VitDAW-Project-*` 叶子）/ 只计划不写盘 |

退出码：`0` 成功 / DryRun 通过；`2` fail-closed（缺件、OutDir 在仓内、目标不安全等，原因逐条打印）。

## 包结构（详见 RECON §6）

- app：`VitShell/`、`tools/godot/`、`frontend/`（allowlist 子集）、`agent/bin/`、`agent/webui/dist/`、`VitApp/build/VitApp_artefacts/Release/VitApp.exe`、`VitApp/CMakeLists.txt`+`VitApp/Source/`（内核 workspace 根判定占位）、`启动VitDAW.cmd`、`Start-VitDAW.ps1`、`Reset-VitDAW.ps1`、`RUNBOOK.md`、`MANIFEST.json`、`installer/`。
- 包根就是 VitShell 的 `--dev-root`；启动链 `启动VitDAW.cmd → Start-VitDAW.ps1 → VitShell.exe → VitAgent.exe → (VspHub + VitApp)`。
- 运行时状态隔离在包内（`VIT_DAW_USER_CONFIG_DIR=<包根>/user-config`、内核 Workspace 落 `<包根>/VitApp/Workspace`），不写 `%APPDATA%`。
- project：`coord/lesson-designs/music-creation-unit2/**` + `coord/runs/LESSON-READINGS-1/readings.yaml` + `example-project/` + `RUNBOOK.md` + `MANIFEST.json`；挂接 app 用 `Start-VitDAW.ps1 -LessonRoot <project包>`（5 个 `VIT_LESSON_*` env）或把 `coord/` 合并进 app 包根。

## 已实测（零栈，2026-12-01）

- `-DryRun` exit 0：App payload 1.23GB/2083 文件 + Project 48.1MB/131 文件（合计 1.27GB/2214 文件）。
- project 包真实组装 + verify **PASS**（132 文件 sha256 全核、launch 路径、示例工程 blob 亲证）；篡改 1 字节 / 增加未列文件 → verify FAIL（fail-closed 反证）。
- app 包用合成 fixture 跑通真实 copy 流程 + verify app kind **PASS**（34 文件/17 关键件/launch 路径/启动脚本契约）；同一夹具 `-MakeInstaller` Inno Setup 6 编译成功（假安装器 2.27MB），生成的 `Start-VitDAW.ps1`/`Reset-VitDAW.ps1` 均通过 PowerShell 语法解析。
- 缺件红测（`-FrontendRoot` 不存在、`-OutDir` 在 git 工作树内）均 exit 2 并列出原因。
- app 真实 payload 组装 / 安装器真实体积 / 真实启动按 lead 指示推迟到冻结 commit 与栈窗口。

## 打包踩坑备忘

1. `git archive` 的 tar 在 Windows bsdtar 默认按 ANSI 解码成员名 → 中文文件名乱码；脚本用 `tar --options hdrcharset=UTF-8` 并对示例工程做 git blob 级字节亲证。
2. 前端仓 `extension/bin` / `addons/godot_cef/bin` 有 183MB 隐藏 `~*.TMP` 构建残片；脚本过滤 `~*`、`*.TMP`，`extension/bin` 只带 3 个 DLL（1.08MB）。
3. 内核 `VitPaths.h::looksLikeVitAppRoot()` 需要 `<root>/CMakeLists.txt`+`<root>/Source`；包内放说明性存根，保证 Workspace 落 `<包根>/VitApp/Workspace`。
4. `runtimehost` 除 dev-root 外还会回退探测 canonical `D:/Vit_DAW`（按 mtime 排序）；展演机应无该检出（包自包含），开发机验收时注意。
5. Surge XT VST3 与预设不随包：课例试听用预渲染 wav；**成曲两版渲染**需机器预装（VST3 ~29.5MB + `C:/ProgramData/Surge XT` ~370MB）；另一案“随包 + 管理员安装 + GPL 声明”留后续卡。
