# 572 LESSON-DOT-SUMMARY-EXCERPT-1：圆点摘要卡改为节选该步的真实内容

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（用户手测回执第 7 点）
- 派发确认：用户 2026-11-30 手测回执——「圆点被选中后出现的摘要内容，现在看起来是固定的？可以设计成就像 ZCode 现在的列表摘要这样的，有节选的内容」，并附参考图（标题 + 三行节选，末行截断）；[裁定记录](../../decisions/2026-11-30-handtest-feedback-evening.md) §7。
- 验收负责人：lead 抽看截图；用户看观感。
- 优先级 / 依赖：P1 / 排在 571 之后（同一产线）。

## 现状

圆点的摘要卡在悬停或键盘聚焦时出现，显示标题 + 摘要表文字。测验圆点与反馈圆点只有标题（`timeline.ts` 的 `buildDots`：这两类 `summaryText` 为空），所以用户看到的是「固定的」。

## 目标

1. **每个圆点的摘要卡 = 标题 + 至多三行节选**，内容取自该步在对话流里的真实条目（按 stepID 归集，纯前端，不加后端接口）：
   - 开场 / 知识点：讲稿首句；有题目时加题目问题一行；
   - 测验圆点：题目问题；有提交时加一行「已提交：<选项文字>」；
   - 反馈圆点：反馈文案（如「答对了，我们继续。」）；
   - 实践步：题面任务说明首句；有判分时加「节奏通过 / 未过」「音高通过」；
   - 成曲：两版状态与偏好（如「偏好：B 版」）；
   - 收局：保存状态与工程名；
   - 对话消息：「你 / Vit」+ 消息节选（现状）。
2. 流里没有该步条目时（重载后只回看历史步）回落到摘要表文字（现状），再没有就只显示标题。
3. 末行超长截断；卡片宽度与行高沿用现有摘要卡。
4. 锚点 `data-lesson-conv-dot-card-text` 保留，内容变为节选文本（多行如何拼成一个属性值由实现定，写进回执）。

## 文件域

`agent/webui/src/lesson/conversation/{timeline.ts, LessonDotRail.tsx, conversation.css}` 及测试；e2e 断言加在 `e2e/lesson-conversation.e2e.mjs`。不碰 mock 脚本、`lesson/steps.tsx`、`scoreworkbench/**`、实践 e2e、Go。

## 自动门

- 先红后绿，留日志：各步种各一条断言（节选文本来自真实条目；反馈圆点不再只有标题；无条目时回落）。
- `npm run test`；`npm run build`；五条乐局 e2e（18786–18790）与 layout e2e（18796）全部 exit 0。
- 回执附**每个步种摘要卡的截图**（mock 场景），供用户过目。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`legamepersona537`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_d6b2`；分支 `pc-534-d6b-full`。零栈；e2e 只用 18786–18790，layout e2e 用 18796。排在 571 之后，两个 commit。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（legamepersona537）：commit `d19b18ea6`。`timeline.ts` 新增纯函数 `buildDotExcerpts`，`buildDots` 消费；容器（`LessonConversation.tsx`）把提交快照与回执作为数据源传入——域外的最小必要延伸，已登记；`conversation.css` 三行截断、末行省略。节选按步种：知识点 = 讲稿首句 + 题目；测验 = 题目 +「已提交：<选项>」；反馈 = 判分话术；成曲 / 收局 = 状态。多行以换行拼进 `data-lesson-conv-dot-card-text`。先红后绿（timeline 6 红、容器 2 红）。执行侧门禁 vitest 1403 测、build、五条 e2e + layout e2e 全 0。
- **验收（lead）：零栈腿 PASS，合入 main `dbf91a480`**。主管复跑全 0，并抽看知识点 / 测验 / 成曲三张摘要卡截图（`coord/runs/HANDTEST-20261130/572-preview/`）。
- 登记：实践步仍在 fallback 相位，圆点摘要没有数据源，只显示标题——S4b（展后）把实践步卡并入流后由题面补。
- **未做**：用户看观感；真栈截图留下一栈窗。
