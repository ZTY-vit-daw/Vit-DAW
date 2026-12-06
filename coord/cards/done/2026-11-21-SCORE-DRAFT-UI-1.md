# SCORE-DRAFT-UI-1：谱面工作台草稿侧栏（400 实施子卡 5.3，T8=a）

- 池序 451；P2；PC；发卡=lead（2026-11-21 晨会）；派发确认=T8 用户裁定「谱面工作台侧栏」；验收负责人=lead。
- **依赖：450 SCORE-DRAFT-BRIDGE-1 合入后方可领取**。

## 领取（2026-11-21）

- 领取时间：2026-11-21（PC，free 车道子代理 draftui451）
- 领取时 main HEAD：`0ec92f0ce5bbf661be28897816c37d26d13abd8c`（450=9a57ee6f 已在卷，依赖满足；执行期间 main 被并行会话推进至 df4ccfcb，经核对 0ec92f0c..df4ccfcb 与本卡文件域零交集，合入按派发规则走 merge 不 rebase）
- owner：免费车道执行子代理（GLM-5.3 flash 产线 draftui451）／PC（Windows Git Bash）
- 分支：`pc451-draftui`；worktree：`D:/Vit_DAW_wt_pc451`（新建，基于 main 0ec92f0ce，检出干净 status=0 行）
- 领取时 main 工作树 diff：48 文件他卡改动（coord/runs 工件+CURRENT-STATE+Settings.xml 等），与本卡文件域（`agent/webui/src/scoreworkbench/`）零交集，不触碰不整理
- 本轮范围：`draft.ts`（新）+`draft.test.ts`（新）+`ScoreWorkbenchPanel.tsx` 增量（侧栏+确认框+守卫）+`ScoreTrackWorkbench.tsx`（draftBridge 生产接线）+`ScoreWorkbenchPanel.draft.test.tsx`（新）+`scoreworkbench.css` 增量+`render-smoke.mjs`（451 场景+工件目录参数）+`ScoreTrackWorkbench.test.tsx`（一处计数断言按原意收窄，见回执）
- 执行进度日志：`coord/runs/SCORE-DRAFT-UI-1/PROGRESS.md`

## 回执（执行完成待验收，2026-11-21）

- 执行：draftui451（worktree `D:/Vit_DAW_wt_pc451`，分支 `pc451-draftui`，基于领取时 main 0ec92f0ce）。
- 验收命令+退出码（worktree 实测）：`npm run test` exit 0（979/979，含新增 25 例）；`npm run build` exit 0；`npm run test:render` exit 0；`node src/scoreworkbench/render-smoke.mjs 451_ui <本卡runs>/render` PASS（21 断言，含 3 条 451 新增）。合入后 main 复跑 `npm run test` 979/979 exit 0。
- 侧栏能力（T8=a）：草稿列表（三态 present/missing/integrity_mismatch 原样披露+T7 软上限超限披露）/新建（清空工作缓冲；dirty 拒绝不静默丢弃）/载入（16 分网格 fail-honest 守卫；拍号/tempo/非默认力度差异如实披露；missing 行禁载入）/保存为草稿（确认框→RiskConfirm confirmed:true 单次提交；载荷=工作台本地缓冲+显式 container_length_beats/tempo_bpm/拍号，绝不从音符推导）/休止草稿显示（data-score-draft-rest 标签+0 音符载入按休止渲染）；保存/载入后 asset_id 保身份原地编辑（§3.1）。
- T9 红线在卷（双面断言）：侧栏全流程仅草稿四命令调用、无 apply_midi_note_patch（单测+render-smoke「apply-only writes」）；转正入口 `disabled`+`data-score-draft-promote-state="pending-452"`+文案披露，待 452 SCORE-DRAFT-PROMOTE-1 命令面合入后接线。
- 452 未合入如实登记：save 载荷=工作台本地缓冲入参（450 save 命令面原样消费）；本卡无任何转正/落位调用面。
- 已知边界：草稿编辑与 clip 编辑共享面板缓冲（载入草稿=替换 working 音符行；写入内核仍走既有显式 apply 确认链，非自动写轨）；不绑轨独立草稿模式重构不在本卡域；工作台 v1 无力度面（非默认力度只披露不保留）。
- 测试卫生：零栈（jsdom+Playwright HTTP fixture）；未触碰 sealed/holdout、内核、工程样例与真实栈；未占用真实运行栈；无 push/amend/reset。
- 证据：`coord/runs/SCORE-DRAFT-UI-1/`（PROGRESS.md 全日志+render/451_ui 烟测工件）；commit `70499bf2` → merge `f01f2bc4`（merge(451)，8 文件 +1516/-22）。

## 目标（依 CONTRACT §5.3 + T8 裁定）

- `agent/webui/src/scoreworkbench/`：draft.ts、ScoreWorkbenchPanel.tsx 增量、scoreworkbench.css 增量+测试。
- 392 §二「新建草稿」入口落地：侧栏草稿列表/新建/加载/保存/休止渲染（rest 草稿显示）。
- **不默认落位红线（T9 维持）**：UI 无任何自动写轨路径；转正入口显式且走 452 命令面（452 未合入前按钮可置灰/隐藏，如实登记）。
- 渲染面验收：vitest+render smoke（test:render 底座）断言侧栏在卷；E2E 场景可后续增量。
- 验收：`npm run test`+`npm run build`+render 面 exit 0；§12 纪律；回执≤15 行。

## 证据索引

- 契约 §5.3；裁定档 T8/T9 节；392 裁定档 §二。worktree：新建，分支 `pc451-draftui`。
