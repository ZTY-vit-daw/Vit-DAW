# 决策记录：Mac 移植开工与分阶段路线（2026-12-06 晚）

- 裁定人：用户；记录：lead（ZCode PC 主管会话）。
- 用户 2026-12-06 晚裁定：PC 展演线可冻结、按序出 1.2 包、可以 push；**Mac 由用户操作，lead 只给步骤**；展演现场不使用 YuE2，API key 在展演机另配。
- 沿用：[2026-11-27 展演排期](2026-11-27-exhibition-dec15-plan-ruling.md)（目标 = 当前 PC 设计全量移植，实现不完全可以接受）；[2026-12-01 裁定](2026-12-01-lesson-generic-vs-course-case.md) 之后 536 由用户在 Mac 上派。

## 一、PC 侧已核实的事实（2026-12-06，只读取证）

| 层 | 事实 | 锚点 |
|---|---|---|
| Go agent | `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...` exit 0（15 秒；只证明可编译，未在 macOS 运行） | — |
| Go 平台分支 | 7 个 `_windows.go` / 3 个 `_darwin.go` / 1 个 `_unix.go` / 4 个 `_other.go`；4 处 `runtime.GOOS`；`vst3host` 在非 Windows 走 `worker_unsupported.go`，对插件准入的影响未验证 | `agent/internal/{genapi,harness,runtimehost,orchestration,vsphub,vst3host}` |
| Windows 硬编码 | YuE2 默认引擎 `E:/AI/YuE2/yue-server.exe`；dev-root 回退探测 `D:/Vit_DAW` | `agent/internal/genapi/config.go:67`、`runtimehost/runtimehost.go:111` |
| 内核 C++ | JUCE + tracktion；共享内存有 Posix 实现；`_WIN32` 守卫除共享内存外只有一处；插件目录只认 Windows 环境变量名 | `VitApp/CMakeLists.txt:107`、`VitApp/Source/Service/SharedMemorySegment{Posix,Windows}.cpp`、`AuditionPreviewAudioPlane.h:187`、`PluginRackControlService.cpp:1593` |
| 内核依赖 | `tracktion_engine` 子模块钉 `f1c55ca61`（原先只在本机；分支 `pc455-nonrtreach` 已于 12-06 推到远端）；ZeroMQ 本地找不到包时走 FetchContent 联网；libsodium 用仓内 tarball | `VitApp/CMakeLists.txt:11-101` |
| 旧 Mac 路径 | 9–10 月在 Mac 上跑通过内核 + agent（`scripts/dev_agent_smoke_mac.sh`）和 Godot + CEF 前端（10-16 gate）；此后未再验证 | [2026-10-16-mac-gate-cef-line](../reports/2026-10-16-mac-gate-cef-line.md) |
| VitShell 宿主 | 约 5200 行 C++（不含测试），依赖 WebView2 / Win32，没有 macOS 对应物 | 前端仓 `VitShell/` |
| Godot 前端 | 导出预设、GDExtension（`extension/`）、CEF 二进制都只有 Windows x64 | 前端仓 `export_presets.cfg`、`extension/vit_extension.gdextension`、`addons/godot_cef/` |
| webui 宿主桥 | 没有 `chrome.webview` 时如实降级；启动台和工程窗有动作依赖桥（选设计源文件、经宿主执行的指令） | `agent/webui/src/launcher/launcherBridge.ts:73`、`ConvergedLauncher.tsx`、`project/ProjectSurface.tsx:583,1066` |
| 课程资产 | 1 处 Windows 绝对路径 | `coord/lesson-designs/music-creation-unit2/design.v2.yaml:92`（`C:/ProgramData/Surge`） |

## 二、远端状态（2026-12-06 晚）

- 前端仓：`origin/main` = `f3b410c`（含 VitShell 11-18 之后的改动）。
- tracktion_engine：`origin/pc455-nonrtreach` 含主仓钉住的 `f1c55ca61`；另备了增量 bundle（见下）。
- 主仓 main：**不走 GitHub 推完整历史**（用户 2026-12-06 裁定：太大，改走局域网）。事实备查：未推送历史里有 8 个 270–284MB 的 vitest 原始日志（合计约 2.1GB），超过 GitHub 单文件 100MB 上限；远端 main 仍停在 11-21 的 `26bad20dd`。历史清理展后再议。
- 局域网通道：PC 经 `ssh -i ~/.ssh/vit_daw_mac TimoZTY@TimoZTYdeMacBook-Air.local` scp（PROTOCOL §9）。
  - `vit-daw-main-<日期>.bundle`：main 完整历史（单文件约 0.62GB，哈希与 PC 本地 main 完全一致），落 Mac `~/vit-transfer/`。
  - `tracktion-engine-<日期>.bundle`：子模块 `b43974980..pc455-nonrtreach` 增量（Mac 旧检出已有 `b43974980`），供 Mac 连不上 GitHub 时离线取钉住的 `f1c55ca61`。
  - 两个 bundle 已于 12-06 18:56 scp 到 Mac `~/vit-transfer/`，两端 sha256 一致：主仓 `06897f62…cda9`（662,931,123 B，头提交 `951a3fe04`）；子模块 `6c51861f…be6`（8,701 B）。
- **交接文档在 GitHub**：transfer 仓 `inbox-pc/2026-12-06-MAC-PORT-KICKOFF.md`（`ZTY-vit-daw/transfer` @ `d79dcf4`，同目录附子模块增量 bundle）；主仓留档 [coord/transfer/2026-12-06-MAC-PORT-KICKOFF.md](../transfer/2026-12-06-MAC-PORT-KICKOFF.md)。Mac 侧 `git -C ~/vit-transfer pull` 即得。
- GitHub 上另有一个先行快照分支 `mac-port-snapshot-20261206`（单提交、无历史，= 当时 main 去掉 `coord/runs`），只作回退，不在它上面提交。
- Mac 侧环境（2026-12-06 SSH 只读探测）：macOS 27.0.1、arm64、磁盘剩 67GB；工具在用户目录：`~/opt/go/bin/go`（1.24.1）、`~/opt/bin/cmake`、`~/opt/node-v22.21.1-darwin-arm64`、GNU Make 3.81；没有 ninja，`~/homebrew` 里没有 zeromq / cppzmq（内核 CMake 会 FetchContent 联网取，约几 MB）。非交互 SSH shell 不加载 `~/.zshrc`，需自行把 `~/opt/bin:~/opt/go/bin` 加进 PATH。旧检出 `~/Documents/Vit-DAW` 停在 `port/rlm-profile-2` @ `ae86b218`（10-15），前端仓停在 `255fa69`（10-16）。

## 三、分阶段

| 阶段 | 内容 | 完成标准 | 卡 |
|---|---|---|---|
| 0 | 用户在 Mac 终端从 bundle 克隆 + 子模块 | `git -C tracktion_engine log -1` 显示 `f1c55ca6` | — |
| 1 | 在 macOS 上编 agent + 内核，跑最小两进程冒烟 | 内核 ZMQ 端口起、agent `/health` 通、`project.state` 通 | [MAC-STAGE1-BUILD-SMOKE-1](../cards/todo/2026-12-06-MAC-STAGE1-BUILD-SMOKE-1.md) |
| 2 | webui 在 Mac 上的宿主方案取证：无桥时课能走到哪一步；旧 Godot + CEF 宿主能否承载当前 webui | 取证报告 + lead 裁定 | 候阶段 1 结果建卡 |
| 3 | 宿主落地（11-27 裁定：以全量移植 VitShell 为目标；过渡方案由阶段 2 裁定） | 21 步课在 Mac 走通 | 候建 |
| 4 | Godot 前端 macOS 化（导出模板、GDExtension dylib、CEF）；Juicy SF mac 版 + GeneralUser GS；LLM key | 打开工程进 DAW | 候建 |

排序理由：内核在 macOS 上约两个月没编过，是最大的未知；内核编不过，宿主做完也没用。

## 四、同步方式（展前）

- **PC → Mac**：PC 打增量 bundle（`git bundle create x.bundle <Mac 现有 main>..main`）scp 到 Mac `~/vit-transfer/`，Mac `git pull <bundle> main`。
- **Mac → PC**：Mac 在 `port/mac-…` 分支上提交后，PC 经 SSH 直接取（`git fetch ssh://…/Documents/Vit-DAW-mac-port <分支>`），或 Mac 打 bundle 放 `~/vit-transfer/outbox-mac/`。
- 两边都是同一条历史、同一套哈希；GitHub 主仓推送与历史清理展后再议。

## 五、纪律备忘

- Mac 侧不直接在 `main` 上提交；要提交就开 `port/mac-<阶段>-<日期>` 分支。需要的脚本修正走正式提交，不再存补丁。
- 展前每一阶段的结果由用户贴回 PC 主管会话，lead 据此建下一阶段的卡。
