# 509 CHAT-COMPLAN-VISIBILITY-1：作曲计划与谱面草稿工具族的 chat 可达性（零栈）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——501 B 腿真栈实锤的产品缺口（非模型能力、非装置、非内核）。证据：`coord/runs/PLAN-REALSTACK-TAX-1/realstack_20261125_2024_legB/`（两轮 no_candidate 止损，模型唯一工具调用 `mix.observe`；goal_summary 明示工具名但 chat 白名单遮蔽——「缺行即遮蔽」机理见 `agent/internal/chat/goalrunner_chat.go:5240` 起的 allowlist 家族注释）。同族先例：490 给拍号表工具加白名单行（`d18a431c`）。
- 验收负责人：GLM 主管决策流
- 优先级 / 预估 / 依赖：P1 / 零栈约 1.5 小时 / 依赖无（495/496/501 均已合入）。
- 目标：
  1. **勘察先行**：画出「写一份作曲计划」类消息在 chat 里的实际路由（哪个能力包、哪个 allowlist 生效；两轮都收窄进 mix 观察包的原因——是分类器判定还是 neutral 兜底），锚点落报告。
  2. **可达性修复**：让 `save_composition_plan` / `load_composition_plan` / `check_composition_plan`（495 族）与 `save_score_draft` / `promote_score_draft` / `list_score_drafts`（450 族）在**语义正确的轮次**可见。形态自选但要论证：a) 新建作曲能力包 allowlist + 路由分类；b) 挂进既有合适的 allowlist；c) neutral 兜底面。RiskConfirm 链不动（promote/save 的确认语义维持 450/495 现状）。
  3. **测试**：白名单行在卷（缺行即遮蔽的同型测试，先例 `timesig_table_whitelist_test.go`）+ 至少一条「收窄轮能看到工具族」的披露断言；路由分类的判定测试（作曲类消息 → 目标包）。
  4. **不动**：A 腿直连的 /agent/invoke 面已经可用（501 A 腿 PASS 证明），本卡只修 chat 可见性；不引入行为指导文案（那是 502 第二步）。
- 文件域：`agent/internal/chat/`（allowlist 与路由判定）、`agent/internal/agentloop/`（若中性族白名单要带行，照 496 三步带法先例）、相关测试文件、`coord/runs/CHAT-COMPLAN-VISIBILITY-1/`。
- 验收标准：`cd agent && go build ./...`、`go vet ./internal/chat`、`go test ./internal/chat ./internal/agentloop -count=1` 全 exit 0（vet 以基线为准）；回执 ≤15 行（路由勘察结论一行、所选形态与理由、diff 清单、三命令退出码、测试名、自行决定点）。
- 真栈复核：本卡合入后 501 B 腿重跑（续任，占用一次栈与 3 轮 LLM 预算，§8 约定不变）。
- 停止条件：路由分类器的语义归属需要用户裁定（如「作曲计划」该进哪个产品域）→ 停下报告选项；发现 496 注入键与白名单有更深耦合 → 如实上报，不硬绕。
- 领取：GLM-5.3 flash 执行子代理（complanvis509 产线，主管 2026-11-17 自主子代理裁定授权）/ 2026-11-25 晚窗 / PC / worktree `D:/Vit_DAW_wt_pc509` / 分支 `pc509-complanvis` / 领取基线 `93df0a22`（main tip，工作树干净）
- 回执：路由勘察=「作曲计划」零作曲包命中，被「提升/clip/note」附带拖进 mix/clip/midi 包（goalrunner_chat.go agentLoopCapabilityNames :4652 + 包互斥序 :4831），白名单族（:4566 求交）无作曲行→整族遮蔽，非 neutral 兜底。形态=(a) 作曲能力包：agentLoopCompositionIntent 加法路由 + agentLoopCompositionTools 白名单（278 生成域先例同型；不注册 capability_pack.go 条目，pack 行为文案属 502）。diff=goalrunner_chat.go +57 / complan_chat_routing_test.go +141，commit `19dca247`（未 push 未合入）。三命令 exit 0（build / vet ./internal/chat / test chat+agentloop）。测试=TestAgentLoopCompositionToolsCarryCompPlanAndScoreDraftFamilies、TestCompositionIntentArmsCompositionPack、TestCompositionIntentKeepsExistingPacksArmed、TestCompositionTurnDisclosesCompPlanAndScoreDraftTools（LegB 逐字消息收窄轮披露断言）。自决点 1：白名单行用模型工具面名（composition_plan.save/score.plan_check/score_draft.*）——命令面名（save_composition_plan 等）不参与求交；模型面与 goal 文本命令名的映射差已记 PROGRESS.md 域外事实 1，别名化留裁定。自决点 2：score_draft.load/delete 不入行（工作台缓冲/破坏面，卡面未点名）。自决点 3：agentloop 未动（全量路径本就披露该族）。详：coord/runs/CHAT-COMPLAN-VISIBILITY-1/PROGRESS.md
- 验收：**PASS，合入 main `5faebd0b`**（2026-11-25 晚窗）。主管复跑 build/vet/四定向测一致。域外事实上报采纳为候裁定项（模型面名与命令面名不一致，别名需动 catalog 全局面）：暂维持现状，501 B 腿重跑即用模型面名验证。
