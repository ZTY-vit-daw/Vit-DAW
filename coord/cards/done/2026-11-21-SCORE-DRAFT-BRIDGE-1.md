# SCORE-DRAFT-BRIDGE-1：谱面草稿工具面接线（400 实施子卡 5.2）

- 池序 450；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=T1-T9 裁定生效；验收负责人=lead。
- **依赖：449 SCORE-DRAFT-STORE-1 合入后方可领取**（本卡消费 scoredrafts 包）。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 draftbridge450）
- 领取时 main HEAD：`99b761f860051311e0c8af129345861d9f6bc4d5`（coord(449) 验收盖章+450 派发登记；契约 §5.2 行号按该 HEAD 复核：catalog spec 先例 import_midi_to_track=RiskConfirm,true,true,true,true、invokeLocal agent-local 拦截面 :2824、artifacts DefaultRoot store 解析先例，均与契约假设一致，不触发停止条件。执行期间 main 被并行会话推进至 47d6cd66，合并按派发规则走 merge 不 rebase）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 draftbridge450）／PC（Windows Git Bash）
- 分支：`pc450-draftbridge`；worktree：`D:/Vit_DAW_wt_pc449draft`（续用 449 worktree，`git checkout -b pc450-draftbridge main`，干净检出 status=0 行）
- 领取时 main 工作树 diff（与本卡无关、不重叠，不整理不覆盖）：main 树 77 行他卡未提交改动，经核对与本卡文件域（harness.go/catalog.go/新文件）零交集
- 本轮范围：`agent/internal/harness/score_draft_bridge.go`（新装配文件）+`score_draft_bridge_test.go`（新测试）+`harness.go` invokeLocal 四 case 增量（+15 行）+`tools/catalog.go` 四 spec+argHint 增量（+13 行）；不改既有命令语义；save 载荷=工作台本地缓冲入参（451 接线前命令面先行）
- 执行进度日志：`coord/runs/SCORE-DRAFT-BRIDGE-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：draftbridge450（worktree D:/Vit_DAW_wt_pc449draft，分支 pc450-draftbridge，基于领取时 main 99b761f8）。
- 验收命令+退出码（worktree 实测）：`cd agent && go build ./...` exit 0；`go test ./internal/harness ./internal/tools ./internal/scoredrafts -count=1` exit 0（harness 全套 18.9s 含既有回归全 ok；tools/scoredrafts 全 ok）。
- 工具面：四命令可 invoke——`list_score_drafts`(score_draft.list, RiskDirect 读)、`save_score_draft`(score_draft.save, RiskConfirm 沿 import_midi_to_track 先例+确认门)、`load_score_draft`(score_draft.load, RiskDirect 读)、`delete_score_draft`(score_draft.delete, RiskConfirm+确认门)；invokeLocal 先于内核分发拦截（草稿零内核改动）；catalog 注册是 invokeLocal 可达前提，已核。
- 语义要点：store 解析=projectstore.Current()（`.vit_agent/<uuid>/score_drafts/`，裁定 T1=a），未绑定工程=诚实失败不落临时目录；save 编码 PPQ480 标准 SMF（FF51 tempo+FF58 拍号 meta 与 manifest 对齐→Verify 零 divergence；零音符休止草稿合法 §3.5）；manifest 权威：container_length_beats verbatim 不做 max(noteEnd,4) 推导、note_count=实编行数、tempo 快照精确；load 返回 manifest+SMF 解码音符（工作台 {pitch,start_beats,length_beats,velocity} 形状，velocity 默认 100=内核先例）；list=Verify 三态 present/missing/integrity_mismatch+T7 软上限披露；delete 显式删行+删载荷。
- 档位说明：save/delete 的 MutatesProject=false（依契约 §3.6「草稿不进 working session/history」——避免 shouldAutoGoalBaseline 把草稿保存误升格为 project history checkpoint）；确认门由 RiskConfirm+RequiresConfirmation 承担（plan mode 仍拦 RiskConfirm）。RiskLevel 档位本身沿用 import 先例。
- 卡面计数说明：卡面「五件」与自身枚举（list/save/load/delete_score_draft=4）及契约 §5.2 注册清单（4）不符，全 coord grep 无第 5 命令出处，按枚举实现 4 命令；verify 三态已内嵌于 list_score_drafts（Verify()）——如主管本意另有第 5 命令，可另卡补独立命令面，不在本卡扩域。
- 测试卫生：全部状态写 t.TempDir()（projectstore.Activate 隔离目录+t.Cleanup(Deactivate)）；未触碰 sealed/holdout、源码树运行态与真实栈；本卡零真实栈占用（fork/移目录集成验证留 453 生命周期腿）。
- 测试覆盖：catalog 注册面（tool 名/档位/MutatesProject=false/确认旗）、invokeLocal 分发+unbound 诚实报错、save→list→load→delete 往返（R1 文件面+R2 身份几何+R3 编辑保 ID 容器 verbatim+R4 休止/空占位+R16 面上唯一键）、fail-honest 入参拒绝 13 例、store 直读锚点（relative_path 规范形/project_uuid rebind 键/Verify 干净）。
- 证据：`coord/runs/SCORE-DRAFT-BRIDGE-1/`（PROGRESS.md 全日志：勘察锚点、3 个实现缺陷修复记录、验收门记录）。

## 目标（依 CONTRACT §5.2）

- `agent/internal/harness/harness.go` 增量：草稿命令装配（list/save/load/delete_score_draft 五件→工具面可 invoke）；`agent/internal/tools/catalog.go` 增量注册；新 harness 侧装配文件+测试。
- RiskConfirm 档位沿用 import 先例；不改既有命令语义；save 载荷来自工作台本地缓冲（451 接线前的命令面先行）。
- 验收：`go build ./...`+`go test ./internal/harness ./internal/tools ./internal/scoredrafts -count=1` exit 0；契约 §4 相关行单测化；§12 纪律；回执≤15 行。
- 停止条件：harness 装配点与契约假设冲突→停卡上交锚点。

## 证据索引

- 契约 `coord/runs/SCORE-DRAFT-CONTRACT-1/CONTRACT.md` §3 §5.2；裁定档 `coord/rulings/2026-11-21-score-draft-tradeoffs-T1T9.md`。
- worktree：新建，分支 `pc450-draftbridge`。
