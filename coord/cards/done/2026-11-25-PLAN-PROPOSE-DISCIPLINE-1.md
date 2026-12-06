# 502 PLAN-PROPOSE-DISCIPLINE-1：「先提出方案、至多问几个关键问题」的行为指导落位（零栈；分两步，第一步只出草案）
- 发卡：GLM-5.4 / ZCode PC 主管决策流（11-24 晚窗会话，零点后）/ 2026-11-25
- 派发确认：**候用户看过文案与适用范围再派**——它改 prompt，影响 chat 与中性族两类轮次的交互行为，属产品层面（作曲计划裁定 T8 把「修订协议的强制力」列为须用户裁定，同一类）。勘察依据：[496 的落点勘察](../../runs/COMPOSITION-PLAN-INJECT-1/PROMPT-PLACEMENT-RECON.md)。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P3 / 零栈约 1 小时 / 依赖 496（已合入）。效果只能用真实 LLM 轮验证，验证归 501 的 B 腿或单独的真栈窗。
- 规格：契约 [COMPOSITION-PLAN-CONTRACT-1](../../runs/COMPOSITION-PLAN-CONTRACT-1/CONTRACT.md) §7.1——计划生成时 agent 先给完整方案（各轴的决定都有值），至多 5 个高杠杆问题进 `open_questions`，其余写 `assumptions`，最后给 `first_move`。
- 背景（496 只读勘察的结论）：这条行为指导目前不在任何 prompt 层文件里。L1 规则载体是 `agent/rules/ruleset/resources/`（go:embed），现为 `ruleset.v3`、9 段。推荐落点是新增跨族纪律段 `shared.discipline.propose_first`（purpose = discipline，applies_to = chat 与 neutral_family），完全复刻 `shared.discipline.ask_anchors` 的新增段先例。
- 目标，分两步：
  1. **第一步（本卡到此为止）：出草案，不落位。** 在 `coord/runs/PLAN-PROPOSE-DISCIPLINE-1/` 里交三样东西——
     - 纪律段正文的**两个版本的文案草案**：甲版只管「需要计划的作曲、编曲类任务」（用户说「写一段旋律」「编个伴奏」这类）；乙版对所有轮次生效。两版都写明：先给完整方案、至多几个关键问题、其余默认选择写成显式假设、最后给第一步；并写明什么时候**不**适用（简单问答、用户只是要一个事实或一次操作时照常直接回答）。语言与口吻照 `ask_anchors` 段的现文。
     - **影响面清单**：这段会进入哪些轮次的 system 提示（文件与函数锚点）、对既有对照锁定测试的影响、`ruleset_version` 是否要递增为 v4、递增会波及哪些持久化或遥测面。
     - **验证办法**：零栈能验什么（段被装载、渲染进 system、对照测试通过）；真实 LLM 轮怎么验（给什么提示、看模型输出里的 `open_questions` 条数与是否先给方案），写清运行次数、成功条件、失败分类与止损线（AGENTS §8）。
     交完就停，回执不超过 10 行。主管带用户看过文案与适用范围后，再发续任做第二步。
  2. **第二步（续任，主管另行下达）**：按用户选定的版本落位——新文件 `agent/rules/ruleset/resources/sections/shared.discipline.propose_first.txt`；`manifest.json` 在 `shared.discipline.ask_anchors` 行后增行；`ruleset.go` 增段 ID 常量并加进 `postMigrationSectionIDs`；装载、渲染与对照测试同步。
- 文件域：第一步只写 `coord/runs/PLAN-PROPOSE-DISCIPLINE-1/`，不改任何源码或 prompt 文件。第二步的文件域（续任时再确认）：`agent/rules/ruleset/resources/sections/shared.discipline.propose_first.txt`（新）、`agent/rules/ruleset/resources/manifest.json`、`agent/rules/ruleset/ruleset.go` 及其测试。
- 并行与资源：零栈；只读勘察为主；独立 worktree。
- 验收标准（第一步，主管复核）：
  1. 回执不超过 10 行：两个文案草案的位置；影响面清单的要点（进哪些轮次、是否要递增版本、波及面）；零栈与真实 LLM 的验证办法各一行。
  2. 没有改 `coord/runs/PLAN-PROPOSE-DISCIPLINE-1/` 之外的任何文件（`git status --short` 只有该目录）。
- 停止条件：勘察发现这段一旦加入就会改变某些既有轮次的对照锁定结果，而且没有不递增版本的办法 → 停下报告；发现行为指导其实已有落点（与 496 的勘察结论不符）→ 停下报告。
- 领取：flash 子代理（planinject496 产线续任）2026-11-25 晚派发；用户已确认适用范围按主管默认（只管需要计划的作曲、编曲类任务）；worktree `D:/Vit_DAW_wt_pc502` / 分支 `pc502-discipline`；基线 = main `76b4b12c`。
- 回执：执行侧 `2fc0bc9e`（分支 pc502-discipline，一轮完成）：DRAFT-SECTIONS.md（甲乙两版段文案 + 适用/不适用判据表）、IMPACT.md（渲染点锚点、RulesetVersion CacheKey、v3→v4 须递增、仅遥测波及无持久化面）、VERIFICATION.md（零栈三门 + 真实 LLM A/B 组各 5 轮 ≥4/5、五类失败分记、同断点两败止损）。两条停止条件均未触发；git status 只有目标目录。
- 验收：**第一步 PASS，合入 main（coord 工件，零源码改动）**（2026-11-25 晚窗）。主管复核：读两版草案全文（口吻与 ask_anchors 同构、甲版=用户默认范围）；抽查锚点属实（chat/server.go RenderChatLayers、agentloop/ccb_model_prompt.go、ruleset.go postMigrationSectionIDs 排除面先例成立）。**第二步执行侧**：bbb63184+8d39a4cb（甲版逐字落位+v4+双渲染面 canary；EOF 换行一次失败按锚点修）。
- 验收（第二步）：**PASS，整卡闭环，合入 main `e9c79964`**（2026-11-25 晚窗）。主管复跑 build/vet/ruleset+chat 定向+agentloop 整包全 0；四条对照锁定测试零弱化亲证。**真实 LLM 行为验证（VERIFICATION §3：A/B 组各 5 轮 ≥4/5）与 B 腿重跑候真栈窗另派。**
