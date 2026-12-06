# STACKLEG-PRESET-TEMPO-1：470/457 真栈腿装置（预设通道渲染矩阵+set_tempo 应用）

- 池序 472；P1；PC；发卡=lead（2026-11-22 晚窗，470/471 零栈段合入 68bc4b30/f3260ff5 后）；派发确认=lead 自主派发（2026-11-17 授权；free 车道）；验收负责人=lead（装置审查+真栈窗亲跑）。

## 背景

- **470 已合入**：内核 `plugin_list_programs`/`plugin_set_program` 就绪；勘察=态②（headless 封装 programs 面对无 kIsProgramChange 参数插件为空，须宿主经 getPlatformSpecificData→queryInterface 主动查询）。真栈未知项：①独立 controller 插件 IComponent 上 query IUnitInfo 可能 no_interface（`unit_info_status` 诚实信号）；②FabFilter Twin3/One+Waves 四活逐件覆盖度未知。
- **457/471 已挂载**：set_tempo 真发缝（/agent/invoke，source=ask_vit_webui_beatpad，confirmed=true）就绪；真栈腿=应用速度真写+回读（457 卡面明写随 W06 窗）。
- 装置沿既有 ps1/py 体系扩展，不另起测试机制（AGENTS §5）。

## 目标

1. **新 ps1 驱动脚本**（`scripts/` 下新文件或 dev_agent_smoke.ps1 加参数，模式参照 `scripts/run_yue_transfer_smoke.ps1` 的腿参数化+lease 门（442 契约：`-LeaseOwner`/`-LeaseCard` 必填非空）+§10 recents 快照/还原+351 隔离默认），含两腿，lead 将亲跑：
   - **Leg A（470 预设通道矩阵）**：启动三件套→实例化 FabFilter Twin3/One + Waves 四活合成器（CODEX/Element/FlowMotion/OVox；标识符见 466 census 工件 `coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/`）→逐件 `plugin_list_programs`（诚实记录 unit_info_status/wrapper 程序数/清单）→**有清单**则挑键盘类程序 `plugin_set_program`→离线渲染→非静音判定（RT-SILENT 判别语义沿 309/455）；**无清单/​no_interface=有效观察非失败**（三态如实落盘）。渲染装置模式参照 468 交付（`coord/runs/FFPARSE-ADAPTER-1/` 的 ffp_keys_render_device.py）与 466 waves_keys_render_matrix.py。
   - **Leg B（457 set_tempo 应用）**：经 agent HTTP `/agent/invoke` 下发 set_tempo（args={bpm}，confirmed=true，source=ask_vit_webui_beatpad）→回读（ui/state 轮询键族或内核 tempo 查询）→容差断言（±0.01 沿 beatPadApi 语义）；authority/治理路径行为如实记录（RiskUndoable 免确认预期）。
2. **失败分类**按 §8（device_defect/environment_interrupt/真功能 FAIL 分记；同型两败止损线写进脚本头注释）；零 LLM。
3. **装置自验**：干跑模式（`-DryRun`：不启动栈，参数校验+计划打印 exit 0）；Leg B 对 mock agent HTTP（沿 e2e mockAgentServer 模式或最小内联 mock）干跑一遍。

## 约束与验收

- 文件域：`scripts/`（新脚本/增量）+`coord/runs/STACKLEG-PRESET-TEMPO-1/`。**零内核/零 webui/零 agent Go 改动**。
- **不启动真实栈**（装置交付后 lead 亲跑真栈窗）；不占 lease、不写用户工程。
- 验收门：`-DryRun` exit 0+Leg B mock 干跑 exit 0+脚本头含协议/止损/分类注释；§12；回执≤15 行。
- worktree：新建 `pc472-stackleg`（D:/Vit_DAW_wt_pc472）。
