# 520 LESSON-PANEL-1（课程线 W-1）：课程面板（webui 主体卡，契约先行）
- 发卡：GLM 主管决策流（ZCode PC，晚间会话）/ 2026-11-25
- 派发确认：已确认——503 拆卡 W-1（E-1 e2e 的宿主）；A-3 端点已合入（511 CONTRACT §3 E1–E13 为接口权威）、W-2 高亮已合入、518 控件在飞。
- 验收负责人：GLM 主管决策流；优先级 / 预估 / 依赖：P0（课程线关键路径） / 第一步契约约 1 小时 + 实现约 5 小时 / 依赖 511（已合入）。
- 目标，分两步（沿 511 先例：**契约先行，主管冻结后实现**）：
  1. **第一步（契约）**：`coord/runs/LESSON-PANEL-1/CONTRACT.md`——
     - 组件树与状态面：课程容器（进入/恢复态、步进导航、当前步渲染分派：opening/knowledge/practice/final/closing 五形态）；
     - 七种题型的交互组件清单（含谱面点选=508 emphasis 通道的写侧、听辨两条=518 试听控件挂载、看谱并排三小节、听+拍点〔P3 门控〕）；
     - 两步作答（节奏步/音高步的 UI 状态机，接 E4 submit_practice；notes 不经客户端——显示从工程回读）；
     - 提示/高亮/等价题/Q6 讲解呈现流（接 E3/E5/E6/E7 回执 outcome 分派）；
     - 快照回看（E10/E11 → 谱面渲染）、摘要页（E12）、偏好选择（E8 两版对比挂 518/W-5 缝，占位）；
     - **治理确认卡渲染**（501 B 腿情报：RiskConfirm 工具会弹 interaction 卡，面板须能渲染并回 `/agent/interaction/respond` 批准——课程内 promote 等触发时学生/老师点确认）；
     - e2e 场景清单（E-1 先行腿的骨架：Q 全流程/答错链/两步作答/恢复/隔离/软条件继续/P5 负例）。
     交完停下候冻结，回执 ≤10 行。
  2. **第二步（实现，冻结后）**：`webui/src/lesson/` 新目录 + ProjectSurface 挂点（沿 tutor_sim 先例）；vitest 组件测试 + e2e 按 E-1 骨架先行铺（假 agent mock 端点形状）。
- 文件域：第一步只写 `coord/runs/LESSON-PANEL-1/`；第二步 `agent/webui/src/lesson/`、ProjectSurface 挂线行、`agent/webui/e2e/`。App.tsx 原则不动（挂点沿 471 先例）。
- 验收标准：第一步=契约五节齐、主管冻结；第二步=npm test/build/test:e2e 全 exit 0 + e2e 骨架场景绿。
- 停止条件：E1–E13 端点形状撑不起某题型交互 → 停下报告（可能需 511 additive）；与 tutor_sim 挂点冲突 → 停下报告挂点方案。
- 领取：flash 子代理 `lessonpanel520`（第一步契约）；worktree `D:/Vit_DAW_wt_pc520` / 分支 `pc520-lessonpanel`。
- 回执：第一步契约 PASS 冻结（R1–R7+G1=E14 批准+G2/D2–D6 裁定）；第二步执行侧 a8920502（27 文件：lesson/ 15+api.ts+E14+e2e 旅程 8 章节 88 断言）；20:55 flash 限额截停一次（盘上无损失，恢复后续完）；vitest 1144/build/go 两包全 0；待补 3 场景与 teach 相位材料卡 v0 未呈现记录在案；一次 taskkill /FI node.exe 过宽按环境中断自首。
- 验收：**整卡 PASS，合入 main `bb138056`**（2026-11-25 晚窗）。主管复跑 build/旅程场景/Go build/lessonrun+chat 全 0；api.ts 修复追认（518 遗留 tsc 红实锤）；518 gallery 装置页缺陷主管 main 亲证→转 523。确认卡回退归属自决点采纳（课程内 RiskConfirm 必须可批准）。
