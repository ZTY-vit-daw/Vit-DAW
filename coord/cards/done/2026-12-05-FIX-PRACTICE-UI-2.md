# 2026-12-05 FIX-PRACTICE-UI-2：跨步谱卡 / 软评议位置 / 实践二目录 loading

- 发卡：lead（用户 2026-12-05 14:36 确认；软评议位置沿用其「谱例下、下一实践行上」）
- owner：执行子代理 `exec-webui`（`agent/webui/src/lesson` 文件域；主检出；不 commit，lead 验收后提交）
- 验收负责人：lead
- 基线：main `21e2ffb80`

## 目标

1. **跨步谱卡残留（P1）**：
   - `LessonPanel.tsx` 的 `<KnowledgeStep>` 增加 `key={step.view.step_id}`（PracticeStep 已有）；或对 `TeachBodyCard` 谱卡加 key；
   - `questions.tsx` `ScoreCardView` 在 material/bars 变化时先清空旧 model（loading/空态），不得在新请求在飞/失败时继续显示旧谱面；
   - 测试：s5→s6→s7 切步后，`data-lesson-score-card` 必须等于当前 step 的 `teach.score.ref`；旧 ref 不得残留。
2. **软评议位置（P2）**：`SoftReviewRegion`（`steps.tsx` ~1228）移到「谱例下面、下一实践行（如实践一·平缓进行（第5–6小节））上面」，作为离底栏最近的回复点；按 DOM 顺序调整并补断言。
3. **实践二目录 loading UX（P1）**：「答题轨目录还在获取中（正在自动重试）」语义保留，但「放进答题轨」/新建片段按钮在 catalog loading 时应 loading/禁用（或显示进度），不能点了才提示；未就绪≠失败。
4. 不改变既有相位机、作答轨/评分契约；不改 Go/内容。

## 文件域

- `agent/webui/src/lesson/LessonPanel.tsx`、`steps.tsx`、`questions.tsx`、相关 `*.css`、`*.test.tsx` / `*.e2e.mjs`
- 不改：Go、design/document/bank/readings

## 验收

- `npm run test`（vitest）0；`npm run build` 0；新增/更新测试覆盖上述三项。
- e2e（或 lead CDP）：s5→s7 谱卡不串；软评议在目标位置；catalog loading 时按钮不可点/有 loading。
- 真栈（lead 跑）：实践二 s17 目录加载期间按钮行为；s5→s7 视觉核对。
- 回执 ≤20 行：改动文件、测试命令/退出码、截图/断言路径、遗留风险。
