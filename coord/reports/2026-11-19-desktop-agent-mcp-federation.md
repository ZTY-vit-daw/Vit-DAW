# 桌面版 agent 接入 Vit：MCP 可行性判断（只读调研）

- 日期：2026-11-19（Asia/Shanghai）。
- 触发：用户实测 herdr 后确认它只驱动各家 **CLI**；真正想要的是**桌面版** agent（Claude 桌面端、Codex 桌面/IDE 端、Pi 等）。问题：能否用 MCP 把各家 agent 连到 Vit？
- 性质：调研与架构判断，**不发实施卡、不改主线**。结论基于公开文档与 Vit 只读代码勘察，**未实测任何桌面端连接**（证据边界见 §8）。

## 1. 结论

**可以，但方向是反的。** MCP 的 host 是桌面 app，server 是工具提供方；桌面 agent 是 host/client，不是 server。所以只能是**桌面 agent 连 Vit**（Vit 作 MCP server），不是 Vit 把它们接进来。由此：

- **能拿到**：工具调用（读工程、提议操作、拿回执）、公共发言、拉取未读、成员自报状态、通过 elicitation 向成员的人类提问。
- **拿不到**：Vit 启动一轮桌面 agent 的对话、知道成员是否正在工作（除非成员主动上报）、替成员规划。
- **因此**：herdr 式的「调度/唤醒/收报告」在桌面成员上不成立；桌面成员是**被邀请的工作台**，不是可远程唤醒的 worker。

这恰好与开放录音棚定稿的成员模型一致（成员保留自己的 harness 与循环，工具请求进入 Vit 权限层），只是要把「唤醒」从设计假设里拿掉。

## 2. 为什么 herdr 只能拉 CLI（不是配置问题）

- herdr-core 是 **PTY 宿主**：程序在伪终端里跑，状态靠程序自己发 OSC 7501；GUI 只是客户端（`herdr-core` README、schema/README）。
- 桌面 app 没有 TTY、不发 OSC，也没有「把会话交给外部宿主」的接口；Alma 的对话视图只解析 Claude Code / Codex / pi 三家 **CLI 的会话记录**（Alma Docs）。
- 所以没有「桌面 adapter」可配；要硬接只能做 UI 自动化，而仓库明令禁止 computer use / 键鼠模拟（`AGENTS.md` §5）。herdr 这条路对桌面版是死路，不是没调好。

## 3. 三家桌面端的 MCP 客户端现状（文档证据）

| 端 | 是否 MCP client | 接入方式 | 备注 |
|---|---|---|---|
| **Claude 桌面端**（含 Claude Code 集成） | 是 | 本地 `claude_desktop_config.json`（stdio）；远程走 HTTPS 自定义连接器（OAuth / 无鉴权 / mTLS） | MCP prompts 由用户在「+」菜单里选，模型不能自己启动；客户端能力表里 sampling 为否 |
| **Codex 桌面/IDE 端** | 是 | `~/.codex/config.toml` 的 `[mcp_servers.<id>]`，**与 Codex CLI 共用同一份配置** | 已有项目用 MCP elicitation 在 Codex 桌面端弹原生控件，说明 elicitation 可用 |
| **Pi** | 是 | `mcp.json`（全局 `~/.pi/agent/mcp.json` 或项目级），stdio / streamable HTTP，`/mcp`、`pi mcp add` | Pi 本体是 TUI；桌面形态是第三方 GUI（如 Wa-PiAgent），非官方 |

注：MCP 规范当前版本为 **2026-07-28**（latest）：请求无状态、逐请求能力协商；扩展里有 **Tasks**（长任务异步执行、轮询、中途输入、持久句柄）、**MCP Apps**（对话内交互 UI）、**Skills over MCP**。客户端能力在正文里只列 **Elicitation**（Sampling 已不在主列表，deprecated 页单列），所以「借桌面客户的模型」这条路不可依赖。

## 4. 能力边界

| 能力 | MCP 是否支持 | 说明 |
|---|---|---|
| 桌面 agent → Vit 调工具 | ✅ | 核心用法；Vit 作 server |
| Vit → 桌面 agent 派任务 | ❌ | server 不能发起一轮对话；MCP prompts 也需人点 |
| 成员自报状态（working/done/blocked） | ✅（靠约定） | 用工具调用模拟 OSC 7501：`member.report_state` |
| 向成员的人类提问 | ✅（elicitation） | 支持度视客户端；Claude 桌面端与 Codex 桌面端可用性不同 |
| 借成员的模型做推理 | ❌ | sampling 不在主能力表；不要把架构建在上面 |
| 观察成员的对话过程 | ❌ | MCP 只给调用，不给 presence；读桌面 app 本地会话库属私有格式，脆弱，不建议 |
| 长任务（渲染/探测） | ✅ | MCP Tasks 扩展或 `pending + status` 轮询 |

## 5. 推荐架构：Vit 作 MCP server，成员总线

**传输**：stdio shim（桌面 app 拉起一个瘦客户端，转发到 `127.0.0.1:7878/mcp`）+ 本机 Streamable HTTP；每成员一个 token，绑定 member_id。远程/跨机留到开放录音棚多机阶段，用 HTTPS 连接器。

**工具面（先只读后写）**：

- `vit.project.brief` — 有界工程简报（复用投影 `LLMContext`，不展开 raw package）
- `vit.group.inbox {cursor}` — 未读公共消息 + 事件，返回新游标
- `vit.member.report_state {state, note}` — working / done / blocked / error（对应 herdr 的 OSC 7501 语义）
- `vit.action.propose {typed_action, basis}` — 只出**提议**，走既有 authority/交互卡；返回 `pending_approval | accepted | rejected` + receipt_id
- `vit.action.status {receipt_id}` / 长任务走 Tasks
- `vit.group.say {text, refs}` — 显式公共发言；不把普通输出自动当发言（开放录音棚 §1.9）
- MCP prompt `join` / `next` — 人在桌面端「+」菜单里点一下，等于一次唤醒

**两条硬规则**：

1. **权限层不可绕过**：MCP 写工具只能产生提议；审批仍由 Vit 的 authority/交互卡决定；返回 `blocked` 时要求成员去问它自己的人，而不是 `force`（同 herdr 的 `blocked` 语义）。
2. **来源与信任**：工具回执与群消息都是 untrusted data；回执带 evidence refs，发言带 member 来源；成员自己的 harness 若把群消息当指令，是成员侧风险，Vit 至少要把 `source` / `trust` 标出来。

**成员能力协商加一个 `wake` 位**：`resident`（桌面，pull-only，`can_wake=false`）与 `scheduled`（CLI/ACP，可被 Vit 拉起）。这直接修订开放录音棚 §4「管理员安排投递和回复提醒」：对桌面成员只能**投递**，提醒只能到人（桌面通知/未读角标），不能替它开始一轮。

## 6. 与既有决策的衔接

- 开放录音棚定稿 §1.2/§1.8/§1.9 与 §3「成员适配器」已经是这个形状（成员保留 harness，工具进 Vit 权限层），本报告只补「桌面成员不可唤醒」这一条能力位。
- **285 GEN-MCP-DIALECT-1 是反方向的 MCP client**（Vit 调 Suno 的 MCP server），与本报告要的 MCP **server** 不是同一件东西；两者可共用传输/JSON-RPC 层，但不能互相替代。
- Go agent 目前**没有任何 MCP 代码**（`agent/**/*.go` 搜 `mcp` 零命中），所以这是新增面，不是改造。

## 7. 最小验证切片（建议）

只读两步，不碰写权限：

1. Vit 侧起一个本地 MCP server，只暴露 `project.brief` 与 `group.inbox`（工具 + 一个 `join` prompt）。
2. Claude 桌面端用 `claude_desktop_config.json` 挂 stdio shim，人工点 `join`，确认：能读到工程简报、能拿到未读、能看到工具结果在对话里正确渲染。
3. 通过后再加 `member.report_state`，最后才加 `action.propose`（走既有审批）。

验收：一次真实桌面端会话的截图/日志 + 工具调用回执；不以 mock 通过为准。

## 8. 证据边界

- 读过：MCP 2026-07-28 规范首页（能力表、扩展）、Claude 桌面端连接器/本地配置文档、ChatGPT/Codex MCP 文档与 `config.toml` 示例、Pi 0.99 changelog（`mcp.json`/`/mcp`）、Alma 与 herdr-core 文档、Vit 仓库相关决策与代码。
- **未做**：未在 Claude 桌面端 / Codex 桌面端 / Pi 上实测连接；未验证各端对 elicitation、Tasks、HTTP 传输的具体支持差异；未跑 Vit 构建。
- 结论中的「能/不能」按协议语义与各家文档判断；落地前应以一次真实桌面端最小连接为准。
