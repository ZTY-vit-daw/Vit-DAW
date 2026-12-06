# 2026-12-06 MAC-STAGE1-BUILD-SMOKE-1：macOS 上编 agent + 内核并跑最小冒烟

- 发卡：lead（PC）；派发确认 = 用户在 Mac 上开流领取（用户 2026-12-06：Mac 由用户操作，lead 给步骤）
- owner：Mac 执行侧会话（用户新开）
- 验收负责人：lead（PC）
- 优先级 / 预估 / 依赖：P0 / 半天 / 阶段 0 已完成（从局域网 bundle 克隆 + 子模块在 `f1c55ca61`）
- 基线：main（经 `vit-daw-main-20261206.bundle` 克隆，完整历史、与 PC 同哈希）；路线见 [2026-12-06-mac-port-kickoff](../../decisions/2026-12-06-mac-port-kickoff.md)

## 目标

在 macOS 上把当前代码的 **Go agent** 与 **VitApp 内核**编出来，并证明最小两进程栈能起来、能通话。这是整条移植线的最大未知：内核上一次在 Mac 上构建是 2026-10 月，之后新增了插件状态读写等内核代码。

## 环境（PC 侧 2026-12-06 只读探测）

- macOS 27.0.1 / arm64；Xcode 命令行工具在位；GNU Make 3.81；没有 ninja。
- 工具在用户目录，先执行 `export PATH="$HOME/opt/bin:$HOME/opt/go/bin:$PATH"`：`go` 1.24.1（`agent/go.mod` 要求 ≥ 1.24.1，刚好）、`cmake`、`python3` 3.9.6。
- ZeroMQ / CppZMQ 没装：内核 CMake 找不到本地包时会 FetchContent 联网下载（约几 MB）；连不上再报，不要自行装系统级软件。

## 硬约束

- **不在 `main` 上提交**。需要提交（例如修脚本才能继续）就开分支 `port/mac-stage1-1206`，提交信息带卡号；怎么送回 PC 由 lead 定。
- 占用 Mac 真实运行栈前，在 `coord/resources/MAC-RUNTIME-STACK.md` 登记占用，结束后登记释放。
- 不安装系统级软件（brew / Xcode 等）除非用户当场批准；不下载大文件。
- 运行状态一律写临时工作目录，不写源码树；给内核设 `VIT_DAW_USER_CONFIG_DIR=<工作目录>/user-config`，不写 `~/Library/Application Support`。

## 步骤

1. **环境记录**（写 `<证据目录>/env.txt`）：`sw_vers`、`uname -m`、`xcode-select -p`、`clang --version`、`cmake --version`、`make --version`、`go version`、`python3 --version`。缺工具 → 报告并停。
2. **agent**：`cd agent && go build -o <工作目录>/bin/vitagent ./cmd/vitagent`，须 exit 0。再跑 `go vet ./internal/harness ./internal/vsphub`（已知两处 `syscall` 映射地址转指针的保守报警，可按 PC 口径加 `-unsafeptr=false`）。
3. **内核**：
   `cmake -S VitApp -B <工作目录>/build/vitapp -G "Unix Makefiles" -DVIT_TRACKTION_ENGINE_DIR="$PWD/tracktion_engine" -DCMAKE_BUILD_TYPE=Debug`
   然后 `cmake --build <工作目录>/build/vitapp -j <核数>`，产物在 `<工作目录>/build/vitapp/VitApp_artefacts/Debug/VitApp`。
   配置或编译失败时保存**第一个错误**及其 `文件:行`，并归类：缺工具 / 缺依赖 / Windows 专属代码。
4. **冒烟**：`./scripts/dev_agent_smoke_mac.sh --expected-waves 0 --output <证据目录>/summary.json`（该脚本 10 月之后未验证；`--expected-waves 0` 关掉与移植无关的 Waves 插件门）。若脚本本身失效（与产品无关），改用最小手动冒烟：起内核 → 起 agent（`-http 127.0.0.1:7878`）→ `curl http://127.0.0.1:7878/health` → `POST /agent/invoke` `project.state` → 拆栈。
5. **拆栈**：停掉本轮起的内核 / agent，确认 5555、5556、7878 无监听。

## 停止条件

- 需要装系统级软件 → 停，报清单，等用户批准。
- 内核编译失败且根因在 Windows 专属代码 → 停，带首个错误与锚点，不改源码硬编。
- 端口被占或已有产品进程 → 停，报告，不接管。
- 同一断点不要原样重跑超过一次。

## 验收标准

- agent `go build` exit 0；内核 cmake 配置 + 编译 exit 0；冒烟：内核 ZMQ 5555 起监听、agent `/health` 2xx、`project.state` 返回 ok；拆栈后端口释放。
- 失败也如实回执：失败在哪一步、首个错误、归类、已排除什么。

## 证据与回执

- 证据目录：`~/vit-transfer/outbox-mac/MAC-STAGE1-BUILD-SMOKE-1/`（`env.txt`、各步日志、`summary.json`）。
- 回执（≤15 行）由用户贴回 PC 主管会话：系统与芯片、各步退出码、内核二进制 sha256、冒烟结果、分支与提交（如有）、未做项。
