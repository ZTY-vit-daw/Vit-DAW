# 479 COMPOSITION-PLAN-CONTRACT-1：作曲计划工件契约设计（只读，沿 400 草稿契约模式）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（2026-11-23 晚窗会话）/ 2026-11-23
- 派发确认：已确认——用户 2026-11-23 晚窗：「作曲计划，按照我们提出的作曲摘要文档中设计的方法论，如果需要实现它需要的开发计划卡，就可以派。」方法与顺序依据摘要 `coord/transfer/2026-11-22-composition-agent-discussion-summary.md`（§3 最小计划形式、§14.1 修正后 v0 口径、§14.3 顺序裁定、§14.4 新增问题 11–13、§14.5 倾向性回答）。缺口事实依据 `coord/runs/COMPOSITION-CANARY-RECON-1/REPORT.md`。
- 验收负责人：GLM-5.4 PC 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈只读约 1–1.5 小时 / 无依赖
- 目标：交付一份**契约草案**，把「作曲计划」这件工件设计到可以直接拆实施卡的程度，取舍点列清交用户裁定。本卡不写实现代码。
- 文件域：全仓只读；**唯一可写** = `coord/runs/COMPOSITION-PLAN-CONTRACT-1/`。
- 并行与资源：不启栈、不跑烟测、零 LLM；与 478/480/481、476 文件域不相交。
- 验收标准：`coord/runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md` 必含——
  1. **计划工件 schema v0**：按摘要 §3 的一页纸（Goal / Palette / Form hypothesis / 3–5 条可操作规则 / 2–3 个开放问题 / First move + sketch 引用）；每个轴写 Rationale 与 Decision 两栏（§3.5）；表示形态按 §14.5 Q1——散文为主、只有 hooks 清单结构化、不建 graph。给出字段表与一份示例。
  2. **宿主与生命周期**：按 score draft 的 agent-store 资产形态（`agent/internal/scoredrafts`：完整性、显式晋升、fork/rebind 携带）评估能否承载计划；计划 ↔ 草稿 → 上轨 clip 的互链方式；版本化与修订记录。
  3. **注入**：计划如何进入模型上下文（有界上下文块、大小上界、缺省语义）；与乐局设计源分离（摘要 §1.5、§7：同一工程两份文档）；method ≠ `vit.project_intent.v0`。
  4. **hooks 核对面**（`score.plan_check`，agent-local，§14.4 问题 11）：v0 的 3–5 个结构性 hooks 各自如何用**今天已有**的事实计算（`get_midi_clip_notes`、`analyze_midi_transformations`、edu 判定核的区间寻址），单速度假设显式声明（§14.4 问题 13）；输出形态（成立 / 破了 / 无法核对及原因）。
  5. **决策日志**：与 `journal` / `trajectory` / `history` 的关系——复用哪一份、为什么；不复用的说明理由（§14.4 问题 12）。
  6. **交互形态**：按「Propose, don't interrogate」（§3.4）给出工具面草案（先给默认提案、至多 5 个高杠杆问题、其余写成假设与开放问题），以及计划何时改、何时改音乐的修订协议草案（§10 问题 4）。
  7. **取舍点与建议**：列 T1–Tn，每条给选项、成本、建议；明确哪些须用户裁定。
  8. **实施卡拆分**：不超过 4 张；每张列文件域（互不相交，或注明须串行）、验收命令、零栈可验部分与真栈腿；并写明 canary 需要记录的量化税单口径（每次写入的 token 数、往返次数，§14.3）。
  锚点必须亲自核对、可点开；未核实项显式列出。聊天回执不超过 15 行。
- 停止条件：只读卡——不改任何文件（契约目录除外）；不替用户做论文或产品裁定；摘要前提被代码推翻时只记录。
- 领取：2026-11-23 晚窗 / 领取时本地 main `c5cec297`（origin 未同步：main 领先约 195，push 候用户裁定）/ owner = GLM-5.3-Flash `flash-worker` · PC · ZCode 主管子代理 `planct479` / 无分支（主检出只读）/ 无 worktree
- 回执：flash-worker `planct479`，2026-11-23 晚窗；只读；契约 `coord/runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md`（327 行）。schema 22 字段（含 revisions_index / decisions 两个只增面）；hooks 4 类（interval_compare / transformation_present / property_window / structure_shape，均以今天已有事实可算）；推荐宿主 = scoredrafts 同型 agent-store 资产（`.vit_agent/<uuid>/composition_plans/`，fork 与移目录零代码携带）；取舍点 T1–T10，其中须用户裁定 2 条（T2 决策日志宿主、T8 修订协议的强制力），其余 8 条主管可裁；实施卡 4 张：C1 PLAN-STORE（新包，零栈）、C2 PLAN-BRIDGE（catalog + harness 新文件，零栈）、C3 PLAN-INJECT（contextruntime + chat，零栈，与 C2 文件域不相交）、C4 PLAN-LIFECYCLE（fork 集成 + 真栈腿 + 税单）。未核实 5 条（契约 §11）。子代理用量：约 187 万 token / 42 次工具调用 / 619 秒。
- 验收：**PASS（契约草案交付）**，GLM-5.4 主管 2026-11-23。待用户裁定 T2、T8 后发 C1–C3。
