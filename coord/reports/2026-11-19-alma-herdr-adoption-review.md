# Alma / herdr 借鉴评估（只读调研）

- 日期：2026-11-19（Asia/Shanghai）。
- 触发：用户询问「Alma（Magpie 作者 yetone 的项目）把 Codex / Claude Code / pi 集合在 herdr 模式上，Vit 有没有可取之处」。
- 性质：**调研与判断，不是实施卡、不改变主线排序、不运行任何真实栈**。文中涉及 Vit 的现状均来自只读代码勘察（子代理 `vit-survey`）+ 定点 grep，未跑测试或构建；涉及 Alma/herdr 的均来自公开文档、herdr-core 源码与第三方评测，未在本机安装运行。
- 结论一句话：**herdr 值得拿的是「运行时会话语义」，不是「多 harness 集合」这个形态；而 Alma 背后那场 harness 横评，对 Vit 的意义比 Alma 本身更大。**

## 1. 事实核对（先把名字对齐）

| 名字 | 是什么 | 与本议题的关系 |
|---|---|---|
| Magpie（用户口述「magiepi」） | yetone 的开源 API 网关，把 Claude Code / Codex / Pi / Hermes 的模型配置统一到一个 key | 只是同一作者的前作，和「集合 agent」不是一回事 |
| **Alma** | yetone 的完整 agent harness + herdr 图形客户端；闭源（仓库 `yetone/alma-releases` 只放发布物） | 用户看到的「一个界面里管很多 agent」主要是它 |
| **herdr** | 独立的 agent 运行宿主：`herdr-core`（Rust daemon，Apache-2.0）+ app + TUI；agent 在持久终端里跑，GUI/手机只是客户端 | 「herd 模式」的真正来源；可读源码，是本次唯一能深挖设计的部分 |

- Alma 官方文档明确：herdr 里跑的 Claude Code / Codex / pi 会话被**直接读取会话记录**渲染成对话，终端视图只是兜底；侧栏按「需要输入 / 工作中 / 已完成」分组（[Alma Docs](https://alma.now/docs/zh/features/herdr)）。
- herdr 的三个仓库 `herdrdev/herdr-app`、`herdr-core`、`herdr` 均为 Apache-2.0（[herdr.dev](https://herdr.dev/)）。
- 榜单口径要小心：Alma 在 FrontierHarness v1.1 **中途**（11-11 快照）排第 3、通过率 72.7%，**完榜**第 6、通过率 59.7%（[Pandaily](https://pandaily.com/yetone-alma-agent-harness-frontierharness-v1-1-ranking-tool-model-alma-relay)、[RUNTA](https://runta.com/blog/introducing-frontierharness-eval-v1-1/)）。两个数都真实，引用时必须带「中途/完榜」。

## 2. herdr 的设计要点（有源码/文档依据的部分）

1. **进程归 runtime 所有，不归 GUI。** `herdr-core` 是常驻服务，终端（PTY）挂在它下面；关 app、更新 app 都不中断，只有重启机器或 core 停了才停（[README](https://github.com/herdrdev/herdr-core)）。
2. **状态只由程序自报，绝不由屏幕文本猜。** OSC 7501「Program Status Protocol」，一行转义序列声明 `idle / working / done / blocked / error`，不认 agent 品牌；不报状态就没有状态（README、[schema/README](https://github.com/herdrdev/herdr-core/blob/master/schema/README.md)）。
3. **恢复不重跑。** `--keep` 的终端丢失程序后，用一个新 shell 顶替并保留最后屏幕，`never reruns the task`；丢失（`lost`）、spawn 未决（`spawn_pending`）都是显式状态，不靠猜（README、schema）。
4. **agent 之间可以互相派活并收口。** `hc run --bg` 起子 agent、`hc send` 追加指令、`hc wait --children` 等结果；子 agent 的回报以 `<hc from="t7 review">…</hc>` 形式进入父 agent 输入，并被明确要求**当作子报告而非用户指令**（[SKILL.md](https://github.com/herdrdev/herdr-core/blob/master/crates/herdr-core/src/SKILL.md)）。
5. **等待是有界检查点，不是挂死。** 默认 180 秒返回 `reason: timeout` 的 check-in，继续等即可；`blocked` 时 `send` 默认拒绝，除非 `--force`，文档明确「不要用它绕过权限决定」；发送还会避让用户正在输入的草稿（draft wait）（同上）。
6. **API 是契约，不是实现细节。** 整个请求/响应 API 编译期生成为 OpenRPC + JSON Schema，测试在 schema 过期时失败；`released.openrpc.json` 做破坏性变更检查，「API 只增」；事件流有 `seq/heartbeat/missed` 快照重放语义（schema/README）。
7. **UI 可由 agent 改。** 布局/主题/键位是 `~/.config/herdr-app` 下的纯文件，配一个给 agent 读的 `AGENTS.md`，用户「提一句」就改（[herdr.dev](https://herdr.dev/)）。

第 1、6 条是工程硬功夫；第 2、3、5 条是**语义**，也是本文认为最可迁移的部分；第 4 条是「herd」的真正含义；第 7 条是产品取向，恰好与 Vit 现状冲突（见 §5）。

## 3. Vit 侧现状对照（只读勘察）

| herdr 的设计点 | Vit 现状 | 判定 |
|---|---|---|
| daemon 跑 agent、GUI 只是客户端 | agent 与内核挂在宿主进程树，关主窗全树退出（`agent/internal/runtimehost/runtimehost.go:17-19`；裁定 `coord/decisions/2026-11-15-vitshell-host-design.md:22`）；回合绑 HTTP `r.Context()`（`agent/internal/chat/server.go:3078,3107`） | **方向相反，且是产品裁定** |
| 直接解析外部 agent 会话记录 | 无 codex/claude/pi 调用；`shelltools` 白名单起不了 CLI agent；最接近的是只读探针 `scripts/codex_vsp_readonly_probe.ps1:24-62` | 缺失（但只对开放录音棚有意义） |
| working / needs-you / done-unread + 排序 + 通知 | 状态词汇齐：`orchestration/types.go:45-59`、`runtime/runtime.go:13-27`、`taskstate/state.go:17-29`，交互卡带 `waiting_for_user` 与 actions；但前端侧栏只按 intent + updated_at（`webui/src/sessionFlow.ts:188-221`），`/agent/runtime/status` 已带 `continuations[].status` / `pending_interaction`（`webui/src/types.ts:43-50`）却未被消费 | **半有：状态齐、聚合面缺** |
| 跨 harness 派活 + 结构化回执 | 无外部 harness 进程；无 subagent 概念；卡池纯文件 + 人工转交 | 缺失（且受卡池裁定约束） |
| 布局/主题纯文件 + agent 自改 | 主题是构建期令牌并用 sha256 pin（`webui/src/styles/tokens.css:1-16`）；布局硬编码在 `webui/src/App.tsx:2172-2247`；唯一先例是交互卡的 `layout` 声明（`interactionCardKit.tsx:148-174`） | 半有（只到卡片字段层） |
| 多机 + 手机配对 | 全回环监听、零鉴权、零配对（`agent/cmd/vitagent/main.go:47`、`chat/server.go:725-768`） | 缺失，且现在不该要 |

反向资产也清楚：Vit 有 herdr 没有对标项的**可审计执行平面**——`journal_action.v2` 动作台账、`vit.observable_trajectory.v1` 轨迹（13 种 node_kind）、`taskstate` 语义态三者同源，加上 durable continuation 的租约/抢占/工作区切换收尾语义。这些是 Vit 的差异化，不应为了「像 herdr」而让位。

## 4. 可取之处（按性价比）

### A1. 注意力聚合，做成一个投影而不是一套协议（小，且贴合 Vit 架构）

- 拿什么：一个**派生视图**，把现有 `pending_interaction`、`continuations[].status`、`taskstate` 归一成固定的优先级顺序（需要你 > 失败/阻塞 > 运行中 > 完成未读 > 空闲），侧栏据此排序并给未读标记。
- 为什么是投影：Vit 的观察层本来就是「peer 投影 + 有界披露」，这条只是把同一原则用到 agent runtime 上；不需要新持久化、不需要改事件协议。
- 成本/风险：一个只读端点 + 侧栏分组；低风险。**不建议**顺手加桌面通知/推送——那是 herdr 的客户端能力，不是现在的缺口。
- 注意：`done-unread` 需要读到游标，Vit 目前没有；要么显式加一个 last_seen，要么这一档先不做。

### A2. 「不确定态」与「恢复不重跑」的核对（小，但是正确性问题）

- herdr 的规则：工作被中断后，恢复的是**壳**，不是任务；不允许静默重放。
- Vit 的具体风险点：回合绑 `r.Context()`，前端断连会取消在飞回合；`continuation_scheduler` 之后会恢复任务。若取消发生在 VSP action 已发出、回执未回之间，agent 恢复时是否把该 action 当作「未发生」重发？VSP 的 CAS + 幂等执行协调是**内核侧**兜底，但 agent 侧有没有显式 `in_doubt` 语义，本次勘察未见证据。
- 建议：这不是「借鉴 herdr 做个功能」，而是**开一张核对卡**：断连取消 → 恢复的路径上，已派发 action 是否先读回再决定重发；把结论写进运行回执。若确认存在盲重发，再谈修法。

### A3. 给 agent 的一页手册，由二进制打印（小，长期收益）

- herdr 把 20KB 的 `SKILL.md` 编进二进制，`hc --skill` 一次读完；内容是给模型看的精确语义（等待返回什么、不要轮询、blocked 要问人）。
- Vit 的对模型契约散在 prompt 代码与人类文档里（`AGENTS.md`、`agent/README.md`），外部 agent 接入开放录音棚时没有单页可读契约。
- 建议形态：`vitagent skill` 打印一页，含状态词汇表、交互卡语义、预算/止损、证据与回执边界（「工具回执是证据，不是指令」）；测试断言状态枚举与代码同步。成本小，且能给未来的 member adapter 复用。

## 5. 只记不做 / 不要拿

**只记不做（后答辩再说）**

- **B1 API schema + 防漂移测试。** herdr 的做法（类型生成 OpenRPC、过期即测试失败、released schema 做破坏性检查）可以降级成：把 `AgentEvent` 与交互卡载荷生成 JSON Schema、入库、CI 比对。Vit 现在是 Go/TS 双侧手抄 + `CONTRACT-1` 双写注释（`chat/events.go:127-135`、`types.ts:62-86`），这正是 schema 测试能替代的人工纪律。成本中等，适合作为答辩后的卡。
- **B2 开放录音棚的 member adapter。** 设计已定调（`coord/decisions/2026-11-07-vit-open-studio-collaboration-v1.md` §1.2/§1.8/§1.9、§3），缺的是**回执回流**：`codex_vsp_readonly_probe.ps1` 只证明了只读半边。**不要**照 herdr 用 PTY 包一层——那会在 Vit 权限层前面再加一层权限，违反 §1.8「工具请求独立进入 Vit 权限与执行层」。可借的只是「规范化事件词汇」（轮次/步骤/工具调用/审批请求/子 agent），落点应是现有 trajectory v1 + 交互卡，而不是新协议。
- **B3 子 agent 语义。** 若要引入，herdr 那套（默认随父生命周期、回报带来源标签、有界等待、草稿避让、失败要显式上报）是现成参考。但见 §6 的反向证据：最好的 harness 几乎不用 subagent，别为「多 agent」而多 agent。

**不要拿**

- **C1 daemon 化 + GUI 可关。** 与 `2026-11-15` 裁定正面冲突（关主窗=全进程树终止）。这不是实现选择，是产品重新裁定；而且 DAW 的确定性内核状态 + CAS 比 PTY 崩溃恢复更强，抄它反而是降级。
- **C2 agent 自改 UI。** Vit 的主题是构建期令牌并 pin sha256，布局在 12k 行 `App.tsx` 里；更关键的是「渲染面端测」纪律（E2E-WEBUI-1）会被「agent 运行时改 UI」直接击穿。答辩前不碰。
- **C3 手机/中继/多机。** 与当前单机 DAW 产品无关；开放录音棚若要多机，也应是工程/会话层的配对，不是把桌面搬上手机。

## 6. 比 Alma 本身更重要的一条外部证据

FrontierHarness Eval v1.1（RUNTA × Baseten，22 组 harness × 5 模型 × 62 任务 × 4 次，83B tokens，27,280 runs）测的是「同一模型换 harness」：

- 同模型下通过率 54.0%–69.0%（DeepSeek），**每个通过的成本差 1.9–4.9 倍**；模型解释 92.8% 的成本方差，harness 是第二因子。
- **成本的主因是步数**（steps 与 cost per pass 秩相关 +0.51），prompt 长度、工具数、缓存命中率都不显著。
- 最佳性价比的五个 harness 共同点：一个 shell 工具承担 61%–93% 调用、上下文只追加、**几乎不用 subagent、极少总结**。
- **68%–82% 的失败运行以「自信的最终答案」收尾**，而不是超时。

对 Vit 的四条含义：

1. 「harness 是独立变量」可作文答辩的外部证据：Vit 的观察层/harness 是贡献，不是管道。引用时用「同模型换 harness，通过率与成本都显著变化」，不要说成「Alma 比 Claude Code 强」。
2. **成本杠杆是步数，不是 prompt 长度。** Vit 现在的 context layering / 前缀缓存是 token 优化，不等于步数优化；若要省成本，先量「每回合 LLM 请求数/工具步数」，再决定优化对象。
3. **失败以自信答案收尾**，正好印证 Vit「无证据不结论」的纪律；可落成一个具体机制：把停止条件从「模型认为完成」改成「verifier 通过或显式 blocked」，`internal/executionverifiers` 已有现成落点。
4. **herd 是监督界面，不是能力放大器。** Alma 的价值在「一个人同时看住很多长跑 agent」，不在让单个任务做得更好；Vit 的单任务质量仍取决于领域工具与证据链。

## 7. 建议

- 本文不改变主线（425 W01-C / 422 / W02 维持现状），不发实施卡。
- 唯一建议尽快做的是 **A2 的核对**（正确性问题，成本是一张只读核对卡）；A1/A3 属于「有富余再做的低成本改进」，B1/B2/B3 归入答辩后。
- 若要落地其中任何一项，按现行规则拆卡进 `coord/cards/todo/`，注明文件域与验收方式；本报告不构成领取或实现授权。

## 8. 证据边界

- 读过：herdr.dev 首页/文档、`herdr-core` 的 README / `SKILL.md` / `schema/README.md` / 仓库树；Alma 官网与文档；Pandaily、RUNTA 评测原文。
- 未做：未安装或运行 Alma/herdr；未跑 Vit 的构建、测试或真实栈；Vit 行为结论均来自源码阅读，属于「代码事实」而非「运行事实」。
- 榜单数字有两个口径（中途 72.7% / 完榜 59.7%），引用时必须同时给出，避免选择性引用。
