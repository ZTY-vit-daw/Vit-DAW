# Mac 移植开工交接（PC lead → Mac 执行侧，2026-12-06）

> **怎么用**：Mac 上先取到本文件（`git -C ~/vit-transfer pull`；该目录若不是 git 仓，就 `git clone git@github.com:ZTY-vit-daw/transfer.git ~/vit-transfer-repo`，本文件在 `inbox-pc/`），然后按 §2 → §3 顺序做。路线、事实与后续阶段在主仓 `coord/decisions/2026-12-06-mac-port-kickoff.md`；阶段 1 的卡是 `coord/cards/todo/2026-12-06-MAC-STAGE1-BUILD-SMOKE-1.md`（克隆后就在检出里）。

## 0. 背景

展演进 Mac 线今晚开工。PC 展演线已冻结；Mac 的目标是把当前 PC 设计全量移植过来。第一步是在 macOS 上把 **agent 和内核**编出来、跑通最小两进程冒烟——内核两个月没在 Mac 上编过，是整条移植线最大的未知，所以排最先。

## 1. 已经为你准备好的（不用再做）

| 东西 | 在哪 | 校验 |
|---|---|---|
| 主仓 main **完整历史** bundle（632MB，头提交 `951a3fe04`） | Mac `~/vit-transfer/vit-daw-main-20261206.bundle`（局域网已传） | sha256 `06897f621632aa62baf2c926e3ccb986e05771089c8719e34738ce163f18cda9` |
| 内核引擎子模块增量 bundle（8.7KB） | Mac `~/vit-transfer/tracktion-engine-20261206.bundle`；同一份也在本投递目录 | sha256 `6c51861f05952566a5eb85ecb95fd72ff703ab3edc93b3ee8c0216b6fe763be6` |
| 前端仓最新 | GitHub `ZTY-vit-daw/vit-daw-frontend`，`origin/main` = `f3b410c` | — |
| 主仓 GitHub 快照（只作回退，单提交无历史） | 分支 `mac-port-snapshot-20261206` | — |

主仓不往 GitHub 推完整历史（未推送历史里有超限大文件）；之后 PC 有新提交，会打增量 bundle 经局域网传到同一目录。

## 2. 阶段 0：克隆主仓（Mac 终端，约 2 分钟）

新目录克隆，**不动**旧的 `~/Documents/Vit-DAW`：

```bash
cd ~/Documents
git clone ~/vit-transfer/vit-daw-main-20261206.bundle Vit-DAW-mac-port
cd Vit-DAW-mac-port
git remote set-url origin git@github.com:ZTY-vit-daw/Vit-DAW.git
git submodule update --init tracktion_engine
git -C tracktion_engine log -1 --oneline    # 应显示 f1c55ca6
```

子模块那步如果因为网络失败，改用离线取法：

```bash
git clone ~/Documents/Vit-DAW/tracktion_engine tracktion_engine
git -C tracktion_engine fetch ~/vit-transfer/tracktion-engine-20261206.bundle pc455-nonrtreach
git -C tracktion_engine checkout f1c55ca6194358fb74a788ae9d48b9268219b847
```

## 3. 阶段 1：开 Mac 会话

新开一个 ZCode 会话，工作目录选 `~/Documents/Vit-DAW-mac-port`，粘贴：

```text
读 coord/PROTOCOL.md、AGENTS.md、coord/decisions/2026-12-06-mac-port-kickoff.md
与 coord/cards/todo/2026-12-06-MAC-STAGE1-BUILD-SMOKE-1.md，担当 Mac 执行侧（模式：先报告再动手）。
不要在 main 上提交；需要提交就开 port/mac-stage1-1206。
先只汇报：git -C tracktion_engine log -1 --oneline（应为 f1c55ca6）、系统与芯片、各工具版本。
等我批准后再开始编译。
```

如果你想让会话代做阶段 0：在任意目录开会话，粘贴下面这段即可（它只做克隆和校验，不编译）：

```text
git -C ~/vit-transfer pull（该目录不是 git 仓就改：git clone git@github.com:ZTY-vit-daw/transfer.git ~/vit-transfer-repo），
读 inbox-pc/2026-12-06-MAC-PORT-KICKOFF.md，按 §2 把主仓克隆到 ~/Documents/Vit-DAW-mac-port（不要动 ~/Documents/Vit-DAW），
完成后汇报 git -C ~/Documents/Vit-DAW-mac-port log -1 --oneline 与 git -C ~/Documents/Vit-DAW-mac-port/tracktion_engine log -1 --oneline。先报告再动手。
```

## 4. Mac 环境（PC 侧 2026-12-06 只读探测）

- macOS 27.0.1、Apple Silicon（arm64）、磁盘剩约 67GB；Xcode 命令行工具在位；GNU Make 3.81；没有 ninja。
- 工具装在你的用户目录下，先 `export PATH="$HOME/opt/bin:$HOME/opt/go/bin:$PATH"`：`go` 1.24.1（`agent/go.mod` 要求 ≥ 1.24.1，刚好）、`cmake`、`python3` 3.9.6；Node v22.21.1 在 `~/opt/node-v22.21.1-darwin-arm64`。
- ZeroMQ / CppZMQ 没装：内核 CMake 找不到本地包时会联网下载（约几 MB）；连不上就报，不要自行装系统级软件。
- 旧检出 `~/Documents/Vit-DAW` 停在 `port/rlm-profile-2` @ `ae86b218`（10-15），前端仓停在 `255fa69`（10-16）；都先别动。

## 5. 回执怎么送回

阶段 1 的回执（≤15 行：系统与芯片、各步退出码、内核二进制 sha256、冒烟结果、分支与提交、未做项）贴回 PC 主管会话；大日志放 `~/vit-transfer/outbox-mac/MAC-STAGE1-BUILD-SMOKE-1/`。PC 据回执建下一阶段的卡（webui 宿主方案）。

## 6. 不要做

- 不在 `main` 上提交；需要提交就开 `port/mac-<阶段>-<日期>` 分支。
- 不在 GitHub 快照分支上提交。
- 不装系统级软件（brew / Xcode 等），除非你当场批准；不下载大文件。
- 展演现场不用 YuE2；内核缺 Windows 专属能力时如实报告，不改源码硬编。
