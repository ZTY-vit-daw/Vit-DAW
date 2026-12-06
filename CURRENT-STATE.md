# CURRENT-STATE.md — 当前状态与 docs/ 文档三态索引

## PC 窗口线更新（2026-11-18）

409 `SHELL-WIN-ZPRODUCT-1` 已由 Codex PC 主管验收当前 Windows 官方 Godot 4.6.1 editor/project 产品开发入口并合入：前端 `bc8daf6`、主仓验收工具 `83bd5e77`。真实 shell 前台及独立 Codex 前台两轮 script/wrapper/host 均 exit 0；首次普通显示在对话窗下、16 DIP、观测消息区间零激活/焦点、未用后纠正。原失败/未覆盖轮次及采样/导出/稳定性边界保留，详见 [409 回执](coord/runs/SHELL-WIN-ZPRODUCT-1/RULING.md)。391 整体手测仍待 395 兼容复核、组合真栈和实际入口产物刷新；当前不授权新运行。

## 当前工程状态（2026-09-07）

本节记录需要随开发推进更新的动态事实；长期协作规则见仓库根目录 [AGENTS.md](AGENTS.md)。具体运行日志和完整验收证据仍以 `C:\Users\timoz\.zcode\workspace\default\queue\reports\` 下对应报告为准。

- **仓库**：`D:\Vit_DAW`；远程私有仓 `https://github.com/ZTY-vit-daw/Vit-DAW.git`（2026-09-16 首推；推送前完成历史清洗，**全部 commit 哈希与旧记录不可比**，含 30 分支/10 标签）。读取本文件时必须重新核对 `git rev-parse HEAD` 与 `git status --short`，不得把此处快照当作实时 Git 状态。
- **移植主线（2026-09-16 起）**：Mac 移植启动。U4 已裁定（推私有仓）、D1 已完成（大文件剥离 + `.gitmodules` + 全量推送）；Mac 执行侧按 [docs/MAC_SESSION_HANDOVER_2026-09-16.md](docs/MAC_SESSION_HANDOVER_2026-09-16.md) 开工，工作计划见 [docs/PORT_AUDIT_2026-09.md](docs/PORT_AUDIT_2026-09.md)。
- **工作树**：2026-09-06 gate 记录为多条未提交代码线并存（DIAG3-1/2/3、MILESTONE-B-1、PCA-1 等）；已有改动是权威输入，禁止丢弃。验收通过后按代码线分批提交，再领取重叠文件域的新卡。
- **模型 B**：双预算与 bounded mix probe 已通过单测和真栈进度验证；p01 已证明覆盖/候选供给不再触发旧的 model evidence ceiling。p03 已走到 proposal accepted、domain route、`processor_selection` 和真实插件装载 mutation。
- **当前阻塞**：PCA-1 的规划期准入契约修补已完成代码与局部测试，但 2026-09-06 首轮真栈被 CPU 瞬态中断，p03 三轮及 p01 回归尚待有效运行证据。模型 B 端到端里程碑在出现 evaluator 通过且真实栈 exit 0 前仍不得标记完成。
- **下一步优先级**：先复跑 PCA-1 的 p03 三轮与 p01 回归；若仍在同一确定性 PCA 断点失败，停止原样重跑并转返工/blocked 裁定；真栈验收后执行 COMMIT-1 分线提交。
- **已知不稳定项**：chat 包 `TestProcessorCertificationStart*` 与 `TestWorkspaceSwitchSettlesInFlightChainExplicitly` 存在 Windows TempDir 清理竞态（同族；后者 2026-09-30 同日两卡全量 run 各命中一次，修复卡 FIX-CHAT-TMPDIR-FLAKE-1 已开）。每次出现都需保留原始输出，按 AGENTS.md §11 的隔离复跑与整包复跑规则处理，不得仅凭一次重跑通过而永久忽略。

- **开放录音棚协作设计（2026-11-07）**：用户确认[Vit 开放录音棚协作方案 v1](coord/decisions/2026-11-07-vit-open-studio-collaboration-v1.md)定稿落档。**设计已定调，尚未实施/端侧验证，未发实施卡或改变排期**；Vit 工程公共现场为基础，成员带自身 harness 入群，邀请批次首轮回应，后续管理员选择性投递/唤醒；公共发言与制作操作按结构化接口分流，操作独立进入 Vit 权限与执行层。讨论摘要、项目调研为过程与证据，后续以定稿为统一设计入口。

维护边界：本节可以更新当前 HEAD、工作树、里程碑、阻塞和下一步；历史 run 的细节放 gate/回执报告，文档三态索引的变更仍按下文维护规则执行。

本文件是 `docs/` 全部文档的**现行清单权威索引**（T6 产出，2026-08-23）。AGENTS.md §4 的规则以此为准：**只把标记为「现行」的文档当作现状描述来读**。

三态定义：

- **现行**：内容与当前实现一致，可作为现状/契约依据直接阅读。
- **历史记录**：基线、验证记录、审计、ADR、设计草案快照等纯记录性文档。保留原位，可查证当时的设计决策，**不得当作现状**。
- **已废弃**：内容已被实现超越且会误导 agent 的文档，已迁至 `docs/archive/`。

汇总：`docs/` 顶层共 126 份现行/历史文档（现行 60 / 历史记录 66），另有 `docs/archive/` 已废弃文档 4 份；两者合计 130 份。`docs/vsp/` 子目录 13 份文档单独索引（见末节）。

---

## 一、现行（62）

### 观察投影与上下文

| 文档 | 说明 |
|---|---|
| [OBSERVATION_PROJECTION_MANIFEST.md](docs/OBSERVATION_PROJECTION_MANIFEST.md) | 观察投影拓扑 ground truth（DAD + peer 投影，AGENTS.md 白名单收录） |
| [AGENTIC_OBSERVATION_ROADMAP_2026-09-25.md](docs/AGENTIC_OBSERVATION_ROADMAP_2026-09-25.md) | Agentic Observation 架构路线图（AGENTIC-OBSERVATION 蓝图，2026-09-25）：**规划（部分实现）**，中期检查收口版本之后全部开发的现行计划来源——统一 ref schema、多维坐标集、物化索引与 audio-grep、四层稳定前缀与可变窗口、音频编译器三层、质询-确权协议、memory 系统、两线五段一汇合排程与质量门 G1–G3；线 1 各段状态行内标注：L1-1 定版/L1-2 完工/L1-3 收官/L1-4 收官（IMPL-A/B/C/D 全合入，2026-10-08）/L1-5 设计完成待验收（2026-10-09） |
| [REF_SCHEMA_V1.md](docs/REF_SCHEMA_V1.md) | 统一 Ref Schema V1 定版规格（L1-1-REFSCHEMA-1 G1 终审产出，2026-10-07）：五元组字段语义、BNF+canonical form、kind 双注册表（15 legacy 翻译条目——observation: 2026-10-07 REFSCHEMA-M1 补入——+4 prefix-less kind）、时间坐标三层（采样点权威）、对象类型轴与 memory 预留、CAS 对接约定（sha256 16hex 截断）、六不变式、解析三态（parsed/legacy/opaque）；权威实现 agent/internal/agentprotocol/refschema.go+内核 RefSchema.h 镜像；迁移余量 M2-M8 排程见 coord/runs/L1-1-REFSCHEMA-1/G1_FINAL_REVIEW.md |
| [TIM_ASSERTER_V1_DESIGN.md](docs/TIM_ASSERTER_V1_DESIGN.md) | TIM 结构断言器 v1 设计（L2-1-TIM-DESIGN-1 产出，2026-09-26）：**规划未实现**，D8 编译器第一层承载者——TIM 现状盘点（`tim.projection.v0`）+ 5 断言器五要素（信号卫生/电平上限/采样率一致性/路由完整性/插件合法性，v1 全 agent 侧零内核改动）+ 实现锚点 + 红测试 T1-T9 + 端侧烟测草案 + 内核腿缺口清单 8 项；实现卡 L2-1-TIM-1 依赖本文档 |
| [OBSERVE_OUTPUT_LAYERING_V1_DESIGN.md](docs/OBSERVE_OUTPUT_LAYERING_V1_DESIGN.md) | 观察问答输出分层设计（OPT-OBSERVE-OUTPUT-1 设计先行段，2026-09-30）：**规划未实现**——摘要/证据/追溯三层，两期落地（P1 webui 呈现重排零 agent 改动 / P2 agent presentation 结构化真三层，旧消息 fail-open 退化）；判定谓词保守阈值+水合等价约束+E2E 断言面；M8 便签结果卡复用同构 |
| [QUERY_ENGINE_V1_DESIGN.md](docs/QUERY_ENGINE_V1_DESIGN.md) | 查询引擎与 audio-grep 工具面设计（L1-3-DESIGN-1 产出，2026-09-27）：接口层已实现——queryengine 包+MaterializedStore v0 bootstrap+ref.query/ref.diff 工具面已合入 main（IMPL-A/B/C，2026-09-29）；三动词 observe/query/diff.evidence、谓词路由 R1-R10、成本分级（index/compile/probe 进响应元数据）、T1-T11 测试计划与 B1-B7 延迟基准（BENCH 未跑）；content 级 diff 委托接线留 IMPL-D |
| [CONTEXT_LAYERING_V1_DESIGN.md](docs/CONTEXT_LAYERING_V1_DESIGN.md) | 上下文管理设计：四层稳定前缀+退场机制（L1-4-DESIGN-1 产出，2026-10-01 验收 pass）：**已实现收官**（IMPL-A PrefixService+物理分离 / IMPL-B 四层载体 / IMPL-C 退场执行器+伴随索引+三态重拉 / IMPL-D 双入口接线+真栈烟测，2026-10-08 全链 pass）——L1 ruleset manifest/L2 user_profile/L3 env_instance/L4 project_ledger 载体、PrefixService+AssemblyReport（P1 字节级 append-only/P2 断裂归因封闭枚举/P3 动态隔离三判据）、ExitExecutor 退场三态（retain-ref-drop+安全不变式）、重拉=query+Expand 零工具面改动 |
| [HARNESS_V1_DESIGN.md](docs/HARNESS_V1_DESIGN.md) | 新 harness 设计+实现（L1-5 全链 2026-10-09 收官：设计 pass+IMPL-A/B/C/D+独立复核/取消修复/补证返工三轮质量链）：**已实现+G3 终裁落账——pull=可选生产模式（env/config 显式开启），生产缺省维持 push；轮级调用成本为唯一实质差距，重开条件两条登记（rulings/2026-10-09-G3-FINAL-ruling.md）**——OQ-1 裁决（turn=工具循环节，OnTurnBoundary 触发点映射 T1 轮内/T2 终局）、pull loop 骨架（pullharness 包/PrefixService 注入/零动词新增/观察预算止损 budget_exhausted 独立分类）、相位降级冷启动（AdvancePhase 不消费+冷启动底座复用 GENESIS 三事实组+披露位迁移表）、快路径路由（preflight 族归并 FastPathRouter+diagnostic 旁路保留）、G3 A/B 方案（flag=env+config 键缺省 push/旅程工程双模式/质量成本前缀命中三层指标）、IMPL-A→D 排程 |
| [COM_V1_CONTRACT.md](docs/COM_V1_CONTRACT.md) | Compression Observation Model 契约（`com.projection.v1`，COM-1 已实现） |
| [COM_V1_TEST_CONTRACT.md](docs/COM_V1_TEST_CONTRACT.md) | COM v1 测试契约（COM-1–COM-5 测试已实现） |
| [DOM_V1_CONTRACT.md](docs/DOM_V1_CONTRACT.md) | Dynamics Observation Model 契约（`dom.projection.v1`，source_only 已落地） |
| [MOM_FREQUENCY_RELATIONSHIP_V1.md](docs/MOM_FREQUENCY_RELATIONSHIP_V1.md) | MOM 频率关系投影（`mom.frequency_relationship.v1`，MOM v1.5 已实现） |
| [CONTEXT_GRAPH_V1_DESIGN_DRAFT.md](docs/CONTEXT_GRAPH_V1_DESIGN_DRAFT.md) | Graph Context v1 权威设计记录（v1 已实施 2026-08-13） |
| [AGENT_STORE_V2_DESIGN.md](docs/AGENT_STORE_V2_DESIGN.md) | Agent 工程存储格式 v2（Part 1 已实现并通过验收；Part 2 未开始） |

### 自由态与语义循环

| 文档 | 说明 |
|---|---|
| [FREE_STATE_MINIMUM_IMPROVEMENT_WORKFLOW_UPDATE_2026-08-22.md](docs/FREE_STATE_MINIMUM_IMPROVEMENT_WORKFLOW_UPDATE_2026-08-22.md) | 自由态工作流修订（AGENTS.md 白名单收录） |
| [FREE_STATE_CCB_OBSERVATION_PROTOCOL_V1.md](docs/FREE_STATE_CCB_OBSERVATION_PROTOCOL_V1.md) | 自由态 CCB 只读观察协议（模型是决策所有者） |
| [FREE_STATE_DIAGNOSTIC_ONLY_V1.md](docs/FREE_STATE_DIAGNOSTIC_ONLY_V1.md) | 自由态只读诊断边界契约 |
| [FREE_STATE_PHASE_TRANSITION_TABLE_V1.md](docs/FREE_STATE_PHASE_TRANSITION_TABLE_V1.md) | 自由态 FS0–FS9 相位转移表与四层状态机映射（implemented 且生产可达（Phase B 接线收口）：audioclosure/phase.go 相位机（守卫由 DerivePhaseGuardInput 从 State 实证推导）+ events.go phase_transition 事件 + chat 轮边界 AdvancePhase 生产驱动 + free_state_phase 上下文键；M01/M02 及接线测试已落地） |
| [FREE_STATE_DIAGNOSTIC_ROUND_AND_PRIORITY_QUEUE_SCHEMA_V1.md](docs/FREE_STATE_DIAGNOSTIC_ROUND_AND_PRIORITY_QUEUE_SCHEMA_V1.md) | 诊断轮次与优先队列 schema（implemented 且生产可达（Phase B 接线收口）：audioclosure/diagnostic_round.go schema + 三准入（准入 1 需新 unresolved question）+ 轮闭合时生产写入事件流（G4 数据源接通）；chat 循环持 current_round_id/current_phase/priority_queue/budget（队列由 audioclosure.QueueFromRounds 从事件流派生、syncFreeStateSpine 镜像，malformed fail-closed）；M03–M05 及队列接线/负例测试已落地） |
| [FREE_STATE_NEEDS_EXPERIMENT_GATE_V1.md](docs/FREE_STATE_NEEDS_EXPERIMENT_GATE_V1.md) | needs_experiment 七项准入契约（implemented 且生产可达（Phase B 接线收口）：agentloop/free_state_gate.go G1–G7 整体替换弱门，门失败唯一出口 needs_observation；G4/G7 生产数据源（diagnostic round 事件流 + ledger project_binding/freshness 透传）已接通；M06/M07 已落地） |
| [FREE_STATE_IMPROVEMENT_EXECUTION_RECEIPT_V1.md](docs/FREE_STATE_IMPROVEMENT_EXECUTION_RECEIPT_V1.md) | 最小改进执行回执 schema（已实现（Phase C 收口）：experiment/receipt.go 类型与机检校验（含 ambiguous 不得 continue_once、continue_once 全局一次、五层分离红线）；M08/M09/M19 测试落地；真实音频 Apply/Rollback/Settlement 留待下一阶段） |
| [FREE_STATE_TEST_AND_REPLAY_MATRIX_V1.md](docs/FREE_STATE_TEST_AND_REPLAY_MATRIX_V1.md) | 自由态四层测试与回放矩阵（已实现（Phase C 收口）：L1 M01–M10、L2 回放 M11–M17（free_state_replay_test.go + testdata/free_state_replay/ fixture 家族）、L4 M19 全部落地；L3 验收脚本按 journal/events 实际观察计数 + 运行时接口终态（含 free_state_limitations 终态成因）） |
| [SEMANTIC_ENTRY_V1.md](docs/SEMANTIC_ENTRY_V1.md) | 模型侧语义入口决策（`semantic_entry_decision.v1`，现行入口路径） |
| [SEMANTIC_PRE_FAMILY_DISCLOSURE_V1.md](docs/SEMANTIC_PRE_FAMILY_DISCLOSURE_V1.md) | 语义 pre-family 披露边界 |
| [SEMANTIC_PROCESSOR_INTENT_V1.md](docs/SEMANTIC_PROCESSOR_INTENT_V1.md) | `semantic_processor_intent.v1` 观察目标→处理器族交接 |
| [SEMANTIC_PROGRESSIVE_DISCLOSURE_V1.md](docs/SEMANTIC_PROGRESSIVE_DISCLOSURE_V1.md) | 语义渐进披露共享工作流边界 |
| [DUAL_MODE_ARCHITECTURE_V2.md](docs/DUAL_MODE_ARCHITECTURE_V2.md) | 双模式架构（自由对话 + 编排混音），Active |
| [DUAL_MODE_QUICK_START.md](docs/DUAL_MODE_QUICK_START.md) | 双模式架构快速上手指南 |
| [OBSERVABLE_TRAJECTORY_PROTOCOL_V1.md](docs/OBSERVABLE_TRAJECTORY_PROTOCOL_V1.md) | 可观察轨迹协议（`vit.observable_trajectory.v1`，已实现/mock reducer） |
| [PROJECT_CHANGE_RECEIPT_V1.md](docs/PROJECT_CHANGE_RECEIPT_V1.md) | `project_change_receipt.v1`：Shadow/Mixboard ↔ 自由态 agent 的变更回执 |
| [AUDITION_AB_AND_USER_JUDGMENT_V1.md](docs/AUDITION_AB_AND_USER_JUDGMENT_V1.md) | Audition A/B 与用户判断（G0 设计冻结） |
| [KERNEL_AUDITION_PREVIEW_CONTRACT_V1.md](docs/KERNEL_AUDITION_PREVIEW_CONTRACT_V1.md) | 内核试听预览契约（G0 设计冻结，Kernel/JUCE 拥有渲染） |

### 处理器控制契约（PCA 体系）

| 文档 | 说明 |
|---|---|
| [PCA_PLUGIN_LOAD_GATE_V1.md](docs/PCA_PLUGIN_LOAD_GATE_V1.md) | PCA 约束的插件加载门（AGENTS.md 白名单收录） |
| [PROCESSOR_CONTROL_ATTESTATION_V1.md](docs/PROCESSOR_CONTROL_ATTESTATION_V1.md) | PCA v1 准入库（static_eq / broadband_compressor） |
| [PROCESSOR_CONTROL_ATTESTATION_V2.md](docs/PROCESSOR_CONTROL_ATTESTATION_V2.md) | PCA v2 身份无关 typed 控制器准入词汇表 |
| [PROCESSOR_CERTIFICATION_ENTRY_V1.md](docs/PROCESSOR_CERTIFICATION_ENTRY_V1.md) | 处理器能力认证产品入口（Plugin Manager 设置页） |
| [INSTRUMENT_ADAPTER_MANIFEST_V1.md](docs/INSTRUMENT_ADAPTER_MANIFEST_V1.md) | 音源适配器清单契约（467 首版，现行）：每插件一份接口描述 manifest（identity+版本哈希/preset 通道/surface 映射+控制类型域/族标签/音域性格/健康面/出处），载入即校验+版本失配 surface_diff_review 降级；实现 agent/internal/instruments/adapters+srcpreset manifest 驱动+preset.load 查表；Surge 首条目（66 ct+290 aliases）已固化，对拍等价证据 coord/runs/INSTRUMENT-ADAPTER-MANIFEST-1/ |
| [COMPRESSOR_CONTROL_V1.md](docs/COMPRESSOR_CONTROL_V1.md) | 通用宽带压缩控制 v1.1（已过实现与产品路径门） |
| [COMPRESSOR_REFERENCE_PRO_C_2.md](docs/COMPRESSOR_REFERENCE_PRO_C_2.md) | 压缩语义规划权威示例（Pro-C 2 worked example） |
| [GATE_EXPANDER_CONTROL_V1.md](docs/GATE_EXPANDER_CONTROL_V1.md) | 门/扩展器控制 V1 |
| [LIMITER_CONTROL_V1.md](docs/LIMITER_CONTROL_V1.md) | 限制器控制 V1 |
| [MULTIBAND_DYNAMICS_CONTROL_V1.md](docs/MULTIBAND_DYNAMICS_CONTROL_V1.md) | 多段动态控制 V1 |
| [TRANSIENT_SHAPER_CONTROL_V1.md](docs/TRANSIENT_SHAPER_CONTROL_V1.md) | 瞬态塑形控制 V1 |
| [SPECTRAL_DYNAMICS_CONTROL_V1.md](docs/SPECTRAL_DYNAMICS_CONTROL_V1.md) | 频谱动态控制 V1（inspect-only 边界冻结） |
| [COM_6_COMPRESSOR_SEMANTIC_WORKFLOW.md](docs/COM_6_COMPRESSOR_SEMANTIC_WORKFLOW.md) | COM-6 压缩语义工作流（已实现契约） |
| [COM_7_COMPRESSOR_EXECUTION_CONTRACT.md](docs/COM_7_COMPRESSOR_EXECUTION_CONTRACT.md) | COM-7 压缩语义执行契约 |

### 混音能力与编排

| 文档 | 说明 |
|---|---|
| [C1_FREQUENCY_CLEANUP_V1.md](docs/C1_FREQUENCY_CLEANUP_V1.md) | C1 频率清理能力（`fine_mix.frequency_cleanup.v1`） |
| [C1_FREQUENCY_CLEANUP_SMOKE_CONTRACT.md](docs/C1_FREQUENCY_CLEANUP_SMOKE_CONTRACT.md) | C1 冒烟契约（安全边界：fixture/临时存储） |
| [C2_DYNAMIC_CONTROL_V1.md](docs/C2_DYNAMIC_CONTROL_V1.md) | C2 动态控制能力（`fine_mix.dynamic_control.v1`） |
| [B4_EQ_CLOSED_LOOP_SMOKE_CONTRACT.md](docs/B4_EQ_CLOSED_LOOP_SMOKE_CONTRACT.md) | B4 抽象 EQ 闭环冒烟契约 |
| [MIXBOARD_DECISION_LEDGER_V1.md](docs/MIXBOARD_DECISION_LEDGER_V1.md) | Mixboard 决策账本与混音报告 v1（Normative） |
| [PROJECT_AWARE_CAPABILITY_ORCHESTRATION_ARCHITECTURE_V1.md](docs/PROJECT_AWARE_CAPABILITY_ORCHESTRATION_ARCHITECTURE_V1.md) | 项目感知能力编排架构（Normative v1） |
| [VITNOTE_V1_DESIGN.md](docs/VITNOTE_V1_DESIGN.md) | vit note（框选便签子代理）v1 设计（VITNOTE-DESIGN 产出，2026-09-30）：**规划未实现**，子代理语义单代理实现——事实基线 F1–F14（RECON 采信+clip_scope/自动化现状）+ 统一框选交互（形变提示）+ 便签三态 + 液态玻璃 v1 基线 + note 上下文协议（range_context 富化）+ RiskCeiling 执行闸 + 工程级写租约 + webui 徽章 + 辖区执行面边界与演进（§7.5，clip_scope 开放裁定）；IMPL 骨架 6 张 + 关联卡 CLIPSCOPE-AGENT-1（§10）；便签池方案待用户拍板（§9/§13）；M8 手测节点判据（§11） |

### 基线与仓库治理

| 文档 | 说明 |
|---|---|
| [G0_C2_BASELINE_2026-08-17.md](docs/G0_C2_BASELINE_2026-08-17.md) | G0 基线记录；AGENTS.md §6 健康检查命令的权威来源（白名单收录） |
| [REPO_OPTIMIZATION_TODO_2026-08-22.md](docs/REPO_OPTIMIZATION_TODO_2026-08-22.md) | 本轮仓库优化任务清单 T1–T11（白名单收录） |
| [LITERATURE_ENGINEERING_BORROW_2026-09-07.md](docs/LITERATURE_ENGINEERING_BORROW_2026-09-07.md) | 文献工程借点清单（开发动作域，2026-09-07）：RIME/DAWZY/LLM2Fx 五条候选 L1–L5（失败语义/axis 单源化/freshness 不变式/护栏审计/fail-closed 硬化）；现行参考，状态随卡片推进更新，落地后迁历史记录 |
| [PORT_AUDIT_2026-09.md](docs/PORT_AUDIT_2026-09.md) | Mac 移植审计报告（PORT-AUDIT-1，2026-09-15）：六项勘察、层 A–D 工时表（16.5–25 人日）、风险 R1–R9、§5 修正开工顺序、§7 真机待办回填位；移植期现行计划来源 |
| [MAC_SESSION_HANDOVER_2026-09-16.md](docs/MAC_SESSION_HANDOVER_2026-09-16.md) | Mac 执行会话移交文档（MAC-HANDOVER-1，2026-09-16）：双端协作模型、首次开仓自检、协作协议（port/* 分支、回执、验收门槛）、U5 环境清单、不在仓库内的内容；Mac 侧首次开仓必读 |
| [MAC_OPEN_RECEIPT_2026-09-16.md](docs/MAC_OPEN_RECEIPT_2026-09-16.md) | Mac 开仓回执（MAC-OPEN-1，2026-09-16，port/c1-plugin-scan-paths 分支）：自检 2/3、阻断项 B-1（tracktion_engine pin 上游不可达）/B-2（tmp_sodium_* 裸 gitlink 残留）上报、C1 交付回执、U5 环境绕行记录；待决策侧裁定 |

### 跨端契约与运维

| 文档 | 说明 |
|---|---|
| [VIT_IPC_CONTRACT.md](docs/VIT_IPC_CONTRACT.md) | Godot ↔ Bridge ↔ ZMQ IPC 契约（UDP 4444/4445 桥仍在现役链路中） |
| [VIT_MESSAGE_LIFECYCLE_COPY_SYSTEM_V1.md](docs/VIT_MESSAGE_LIFECYCLE_COPY_SYSTEM_V1.md) | WebUI 消息生命周期与复制系统（messageLifecycle 测试对应契约） |
| [ROUTING_CONSTITUTION.md](docs/ROUTING_CONSTITUTION.md) | Vit 路由宪法（横线=机架 DAG、竖线=Clip 事件作用域） |
| [Vit-DAW 发布模式一键启动配置清单.md](docs/Vit-DAW%20发布模式一键启动配置清单.md) | 发布模式一键启动配置 |
| [Vit-DAW_项目白皮书.md](docs/Vit-DAW_项目白皮书.md) | 项目白皮书（定位与三层架构总述） |

---

## 二、历史记录（66，保留原位，不得当作现状）

### ADR / 决策记录

| 文档 | 说明 |
|---|---|
| [ADR_AUDIO_CLOSURE_EXPERIMENT_V1.md](docs/ADR_AUDIO_CLOSURE_EXPERIMENT_V1.md) | Audio Closure 实验 ADR（2026-08-15，accepted/planned） |
| [ADR_FREE_STATE_EXPERIMENT_RUNTIME_AND_OBSERVABLE_TRAJECTORY_V1.md](docs/ADR_FREE_STATE_EXPERIMENT_RUNTIME_AND_OBSERVABLE_TRAJECTORY_V1.md) | 自由态实验运行时 + 可观察轨迹 ADR（proposed 草案） |
| [SPAL_VPS_RETIREMENT_ADR.md](docs/SPAL_VPS_RETIREMENT_ADR.md) | SPAL/VPS 退役 ADR（accepted & implemented） |

### 验证 / 验收 / 盲测记录

| 文档 | 说明 |
|---|---|
| [FREE_STATE_PHASE_D_D1_CLOSEOUT_2026-08-25.md](docs/FREE_STATE_PHASE_D_D1_CLOSEOUT_2026-08-25.md) | Phase D D1-S1 执行链收口：两次真实栈 PASS 证据、修复层提交映射、明确未竟事项与非目标 |
| [FREE_STATE_PHASE_D_D1_POSTACTION_CHAIN_FIXES_2026-08-25.md](docs/FREE_STATE_PHASE_D_D1_POSTACTION_CHAIN_FIXES_2026-08-25.md) | D-B1~B5 post-action 链修复记录（blocked 门/FS8 评估准入/交互 park/报告入账）与剩余缺口定位 |
| [FREE_STATE_PHASE_D_D1_FIX_A_ROUNDBOUNDARY_HANDOFF_2026-08-25.md](docs/FREE_STATE_PHASE_D_D1_FIX_A_ROUNDBOUNDARY_HANDOFF_2026-08-25.md) | Fix A（capability route 竞态）与 round 记录修复交接（ZCode/DeepSeek 会话间） |
| [FREE_STATE_PHASE_D_D1_DIMENSION_MAPPING_FIX_2026-08-25.md](docs/FREE_STATE_PHASE_D_D1_DIMENSION_MAPPING_FIX_2026-08-25.md) | CCB 维度映射三阶段修复设计（A 结构/B 措辞/C 模式识别 prompt） |
| [FREE_STATE_PHASE_D_D1_S1_CONTINUATION_2026-08-25.md](docs/FREE_STATE_PHASE_D_D1_S1_CONTINUATION_2026-08-25.md) | Phase D D1-S1 中续交接（confirmation 一致性修复后、execution smoke 前） |
| [PHASE_D_TEST_GUIDE.md](docs/PHASE_D_TEST_GUIDE.md) | 维度映射修复的快速验证与 D1 烟测操作指南 |
| [FREE_STATE_PHASE_D_D1_S1_PAUSED_HANDOFF_2026-08-23.md](docs/FREE_STATE_PHASE_D_D1_S1_PAUSED_HANDOFF_2026-08-23.md) | Phase D D1-S1 主动暂停交接：未提交实现、已报告验证、`spv1_p01 not_exercised` 缺口与续开发入口（非 D1 closeout） |
| [FREE_STATE_PHASE_C_CLOSEOUT_2026-08-23.md](docs/FREE_STATE_PHASE_C_CLOSEOUT_2026-08-23.md) | Phase C 自由态运行时与真实开放意图验收收口记录（本文件） |
| [COMPRESSOR_CONTROL_V11_VALIDATION.md](docs/COMPRESSOR_CONTROL_V11_VALIDATION.md) | 压缩控制 v1.1 验证（2026-08-04 通过） |
| [COMPRESSOR_CONTROL_V12_VALIDATION.md](docs/COMPRESSOR_CONTROL_V12_VALIDATION.md) | 压缩控制 v1.2 验证（关闭 round-2 三项失败） |
| [COMPRESSOR_OPEN_SEMANTIC_ROUTING_V1_VALIDATION.md](docs/COMPRESSOR_OPEN_SEMANTIC_ROUTING_V1_VALIDATION.md) | 压缩开放语义路由验证（通过） |
| [COM_6_VALIDATION.md](docs/COM_6_VALIDATION.md) | COM-6 验证（通过） |
| [COM_V1_AUDIT_AND_GAP_MATRIX.md](docs/COM_V1_AUDIT_AND_GAP_MATRIX.md) | COM v1 审计与差距矩阵（进度快照已过时） |
| [GATE_EXPANDER_CONTROL_V1_VALIDATION.md](docs/GATE_EXPANDER_CONTROL_V1_VALIDATION.md) | 门/扩展器验证 |
| [LIMITER_CONTROL_V1_VALIDATION.md](docs/LIMITER_CONTROL_V1_VALIDATION.md) | 限制器验证（2026-08-06） |
| [MULTIBAND_DYNAMICS_CONTROL_V1_VALIDATION.md](docs/MULTIBAND_DYNAMICS_CONTROL_V1_VALIDATION.md) | 多段动态验证 |
| [SPECTRAL_DYNAMICS_CONTROL_V1_VALIDATION.md](docs/SPECTRAL_DYNAMICS_CONTROL_V1_VALIDATION.md) | 频谱动态验证（冻结证据矩阵） |
| [TRANSIENT_SHAPER_CONTROL_V1_VALIDATION.md](docs/TRANSIENT_SHAPER_CONTROL_V1_VALIDATION.md) | 瞬态塑形验证（2026-08-07） |
| [EQ_AUXILIARY_EXCLUSION_FIX_VALIDATION.md](docs/EQ_AUXILIARY_EXCLUSION_FIX_VALIDATION.md) | EQ 辅助参数污染修复验证（2026-07-28） |
| [EQ_DECREASING_SENTINEL_CURVE_FIX_VALIDATION.md](docs/EQ_DECREASING_SENTINEL_CURVE_FIX_VALIDATION.md) | EQ 递减曲线/inactive sentinel 修复验证 |
| [EQ_FREQUENCY_SUFFIX_AND_SECTION_FEASIBILITY_FIX_VALIDATION.md](docs/EQ_FREQUENCY_SUFFIX_AND_SECTION_FEASIBILITY_FIX_VALIDATION.md) | EQ 频率后缀与 section 可行性修复验证 |
| [EQ_LEXICAL_CLOSURE_VALIDATION.md](docs/EQ_LEXICAL_CLOSURE_VALIDATION.md) | EQ 通用词法层收尾验证 |
| [EQ_PROPERTY_SENTINEL_CUT_FIX_VALIDATION.md](docs/EQ_PROPERTY_SENTINEL_CUT_FIX_VALIDATION.md) | EQ property-sentinel cut 修复验证 |
| [SEMANTIC_EQ_COMPRESSOR_GUIDANCE_AUDIT_BASELINE.md](docs/SEMANTIC_EQ_COMPRESSOR_GUIDANCE_AUDIT_BASELINE.md) | 语义入口变更前行为基线（自声明 historical） |
| [PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V1_ROUND1.md](docs/PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V1_ROUND1.md) | PA 压缩盲测 round 1（failed，冻结判定） |
| [PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V2_ROUND2.md](docs/PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V2_ROUND2.md) | PA 压缩盲测 round 2（failed，冻结判定） |
| [PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V3_FINAL.md](docs/PLUGIN_ALLIANCE_COMPRESSOR_BLIND_V3_FINAL.md) | PA 压缩盲测 final round 3（passed） |
| [PLUGIN_ALLIANCE_EQ_TWO_LEVEL_HOLDOUT_20260728.md](docs/PLUGIN_ALLIANCE_EQ_TWO_LEVEL_HOLDOUT_20260728.md) | PA EQ 双层外部烟测记录 |
| [PLUGIN_ALLIANCE_EQ_THIRD_HOLDOUT_20260728.md](docs/PLUGIN_ALLIANCE_EQ_THIRD_HOLDOUT_20260728.md) | PA EQ 第三轮分层随机烟测记录 |
| [PLUGIN_ALLIANCE_EQ_FINAL_LIKELY_HOLDOUT_20260728.md](docs/PLUGIN_ALLIANCE_EQ_FINAL_LIKELY_HOLDOUT_20260728.md) | PA EQ 最终高通过概率烟测记录 |
| [SEMANTIC_PROCESSOR_OPEN_EXPERIMENT_V1.md](docs/SEMANTIC_PROCESSOR_OPEN_EXPERIMENT_V1.md) | 语义处理器开放实验（completed with failures） |
| [SEMANTIC_PROCESSOR_AGENT_PROJECT_SMOKE_V1.md](docs/SEMANTIC_PROCESSOR_AGENT_PROJECT_SMOKE_V1.md) | 语义处理器项目烟测（设计冻结，被观察门阻塞） |
| [G4_REAL_AUDITION_AUDIO_SPIKE_V1.md](docs/G4_REAL_AUDITION_AUDIO_SPIKE_V1.md) | G4 真实内核试听音频 spike 记录 |
| [G4_REAL_AUDITION_AUDIO_VALIDATION_2026-08-19.md](docs/G4_REAL_AUDITION_AUDIO_VALIDATION_2026-08-19.md) | G4 真实试听音频验证记录 |
| [OBSERVATION_V1_ACCEPTANCE.md](docs/OBSERVATION_V1_ACCEPTANCE.md) | 观察系统 v1 验收（2026-06-28） |
| [phase-2.1-real-e2e-validation.md](docs/phase-2.1-real-e2e-validation.md) | Phase 2.1 真实 E2E 验证门（2026-06-20） |
| [V0_3_AGENT_TOOLS_CLOSEOUT.md](docs/V0_3_AGENT_TOOLS_CLOSEOUT.md) | v0.3 工具收口清单（2026-05-20） |

### 研究 / 设计阶段记录

| 文档 | 说明 |
|---|---|
| [EQ_CONTROL_TOPOLOGY_MONOTONIC_REDESIGN_RESEARCH.md](docs/EQ_CONTROL_TOPOLOGY_MONOTONIC_REDESIGN_RESEARCH.md) | EQ 拓扑单调重做研究（生产识别器未按此修改） |
| [WAVES_EQ_CONTROL_TOPOLOGY_CENSUS_PHASE1.md](docs/WAVES_EQ_CONTROL_TOPOLOGY_CENSUS_PHASE1.md) | Waves EQ 拓扑普查第一阶段 |
| [WAVES_STATIC_EQ_RECOGNIZER_PHASE2.md](docs/WAVES_STATIC_EQ_RECOGNIZER_PHASE2.md) | 通用静态 EQ 识别器设计第二阶段 |
| [WAVES_STATIC_EQ_PRODUCTION_PHASE3.md](docs/WAVES_STATIC_EQ_PRODUCTION_PHASE3.md) | 通用静态 EQ 生产实现第三阶段 |
| [SPECTRAL_DYNAMICS_DEVELOPMENT_TASKS_V1.md](docs/SPECTRAL_DYNAMICS_DEVELOPMENT_TASKS_V1.md) | 频谱动态开发任务清单 |
| [ROUTING_ENGINE_DIAGNOSIS.md](docs/ROUTING_ENGINE_DIAGNOSIS.md) | V0.5 路由引擎架构审计与诊断（2026-04-18） |
| [ROUTING_IMPLEMENTATION_PLAN_FINAL.md](docs/ROUTING_IMPLEMENTATION_PLAN_FINAL.md) | `te::RackType` 终极重构方案（已实施架构的决策记录） |
| [ROUTING_EXECUTION_TASKBOOK.md](docs/ROUTING_EXECUTION_TASKBOOK.md) | V0.5 路由引擎执行任务书 |
| [DAW_NATIVE_AGENT_HARNESS_PLAN.md](docs/DAW_NATIVE_AGENT_HARNESS_PLAN.md) | DAW 原生 agent harness 架构规划（v0.2+ 时期） |
| [agent_action_workflow_v1_master_plan.md](docs/agent_action_workflow_v1_master_plan.md) | Agent Action Workflow v1 总规划（草案 v0.3，后被能力族表述取代） |
| [automation_envelope_tool_layer_v0.md](docs/automation_envelope_tool_layer_v0.md) | Automation/Envelope 工具层 v0 架构设计稿 |
| [project_prep_capability_layer_v0.md](docs/project_prep_capability_layer_v0.md) | 项目准备能力层 v0（A 阶段的能力族重表述） |
| [static_mix_capability_contract_v0.md](docs/static_mix_capability_contract_v0.md) | Static Mix 能力族契约 v0 |
| [mix_benchmark_manifest_v0.md](docs/mix_benchmark_manifest_v0.md) | 本地真实工程素材登记册（2026-06-29） |
| [contextruntime_fix_spec.md](docs/contextruntime_fix_spec.md) | ContextRuntime 上下文瘦身修复规格（2026-08-11，修复已完成） |
| [PROJECT_AWARE_CAPABILITY_RUNTIME_V1_GATES.md](docs/PROJECT_AWARE_CAPABILITY_RUNTIME_V1_GATES.md) | 能力运行时 v1 迁移门（2026-07-13 快照，迁移已完成） |

### 旧跨端审计与路线图快照

| 文档 | 说明 |
|---|---|
| [V1_1_CROSS_END_AUDIT_SUMMARY.md](docs/V1_1_CROSS_END_AUDIT_SUMMARY.md) | V1.1 跨端架构审计（Python bridge 时期） |
| [v1.2 cross end audit summary.md](docs/v1.2%20cross%20end%20audit%20summary.md) | V1.2 跨端只读体检提示词 |
| [V1_2_CROSS_END_HEALTH_CHECK.md](docs/V1_2_CROSS_END_HEALTH_CHECK.md) | V1.2 跨端体检结果（2026-05-06） |
| [VIT_KERNEL_SERVICE_BOUNDARY.md](docs/VIT_KERNEL_SERVICE_BOUNDARY.md) | 内核服务边界审计（2026-05-17） |
| [V0.8 plan.md](docs/V0.8%20plan.md) | V0.8 路线图快照 |
| [Vit-DAW_V1.1_Roadmap.md](docs/Vit-DAW_V1.1_Roadmap.md) | V1.1 攻坚阶段蓝图快照 |
| [Vit-DAW 项目功能总览.md](docs/Vit-DAW%20项目功能总览.md) | 已实现功能总览（以代码为准的旧快照） |
| [Vit-DAW 展示版发布前检查清单.md](docs/Vit-DAW%20展示版发布前检查清单.md) | 展示版发布前检查清单（2026-03） |
| [Vit-DAW 调试开关热切指令.md](docs/Vit-DAW%20调试开关热切指令.md) | Godot 运行中热切调试日志指令 |
| [Vit-DAW 频谱漂移问题复盘.md](docs/Vit-DAW%20频谱漂移问题复盘.md) | 频谱漂移问题复盘（2026-03） |

---

## 三、已废弃（4，已迁至 docs/archive/）

| 文档 | 废弃原因 |
|---|---|
| [ROUTING_IMPLEMENTATION_PLAN.md](docs/archive/ROUTING_IMPLEMENTATION_PLAN.md) | 被 `ROUTING_IMPLEMENTATION_PLAN_FINAL.md` 明确取代 |
| [ARCHITECTURE_V1_IMPLEMENTATION_STATUS.md](docs/archive/ARCHITECTURE_V1_IMPLEMENTATION_STATUS.md) | 2026-07-13 实施状态快照，已与现状严重脱节，易误导 |
| [TRAE_MIGRATION_PROMPT.md](docs/archive/TRAE_MIGRATION_PROMPT.md) | Trae 迁移提示词包，一次性工具产物，与现行工作流无关 |
| [TRAE_MIGRATION_SKILL.md](docs/archive/TRAE_MIGRATION_SKILL.md) | 同上（Trae 迁移执行 skill） |

---

## 四、docs/vsp/ 子目录（13 份 + schema/）

VSP（Vit Session Protocol）是现役的会话契约体系，入口见 [docs/vsp/README.md](docs/vsp/README.md)。

| 文档 | 状态 | 说明 |
|---|---|---|
| vsp/README.md | 现行 | VSP v1 Foundation 入口与文档导航 |
| vsp/VSP_V1_FOUNDATION_SPEC.md | 现行 | v1 Foundation 规格（角色/通道/传输/状态/资产/权限） |
| vsp/VSP_V1_EXECUTION_TARGET.md | 现行 | v1 可执行目标说明 |
| vsp/VSP_V1_CONFORMANCE_AND_SMOKE.md | 现行 | 一致性测试与烟测矩阵 |
| vsp/VSP_PHASE1_SCHEMA_AND_CHANNELS.md | 现行 | envelope / 五通道骨架 / legacy IPC adapter 设计 |
| vsp/VSP_TRANSPORT_BINDING_V1.md | 现行 | 传输绑定契约 v1 |
| vsp/VSP_HUB_ARCHITECTURE.md | 现行 | 独立 VspHub 长期架构 |
| vsp/VSP_HUB_TRANSPORTS.md | 现行 | Hub 传输（POST /vsp、/vsp/stream、端口与环境变量） |
| vsp/VSP_HUB_EXTENSION_API.md | 现行 | Hub 第三方扩展接入 API |
| vsp/VSP_MIGRATION_FROM_LEGACY_BRIDGE.md | 现行 | legacy bridge → VSP Hub 迁移边界与收口门槛 |
| vsp/VSP_PHASE0_AUDIT.md | 历史记录 | 迁移前通信链路审计快照 |
| vsp/VSP_HUB_VERIFICATION_2026_07_02.md | 历史记录 | Hub 验证记录（2026-07-02） |
| vsp/VSP_V1_CLOSEOUT_REPORT.md | 历史记录 | v1 Foundation 收口报告 |

---

## 维护规则

1. 新文档合入 `docs/` 时必须同步在本索引登记并标注三态；未登记视为未合入。
2. 文档状态发生实质变化（被实现超越/成为记录）时，更新本索引相应条目。
3. 新增废弃文档一律 `git mv docs/<name>.md docs/archive/<name>.md`，保留历史，并更新第三节。
