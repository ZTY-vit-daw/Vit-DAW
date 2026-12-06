# 2026-12-06 FIX-LESSON-REVIEW-ENTRY-1：回看/重做入口（用户选 B + 各环节重做）

- 发卡：lead（用户 2026-12-06 00:3x 选 B：摘要卡可点；卡片可点「重做」；并问各环节完成后能否加重做按钮——用户确认要）
- owner：`exec-webui`（`LessonDotRail.tsx`/`LessonConversation.tsx`/`steps.tsx`/`conversation.css` + 测试）；`exec-answer` 仅当 redo 端点语义需补
- 验收：lead；基线 main `2a3d6a0b2`

## 用户裁定

- **B**：摘要卡可点、移入不消失；卡片上能点「重做」。
- **各环节完成后加显式「重做」按钮**：完成态（review）的步面板直接重做，不用绕轨迹条。
- 回看仍只读（review），重做走 redo；重做是破坏性动作，需确认。

## 设计

1. **摘要卡**（`LessonDotRail` 的 `.lesson-conv-dot-card`）：
   - `pointer-events:auto`；hover 区域包含卡片（移入不消失）；键盘 focus 同。
   - 卡内两个动作：**「回看」**（review，只读；卡/刻度点击默认回看，保持现有 `onSelect` 语义）+ **「重做这个环节」**（redo；`data-lesson-conv-dot-redo`）。
   - 重做点击 → 确认（「重做会清掉该步完成记录；后续步骤可能需要重做/重新生成」）→ `POST /agent/lesson/enter_step {mode:"redo"}`。
2. **各环节完成后的重做按钮**：
   - completed/review 的步面板（Knowledge/Practice1/Practice2/Practice3/Final）显示 `data-lesson-step-redo`「重做本环节」；同样确认。
   - 重做后该步回 work/brief，按既有 redo 语义；下游受影响步骤在卡上标「可能需重做」提示（如 s19 成曲 source_fresh=false 已是既有面）。
3. **不改**：review 只读语义；redo 端点/引擎语义（若 `enter_step redo` 对 completed 步已可用则零 Go 改动；否则 exec-answer 补）。
4. **无障碍**：卡内按钮是 `<button>` 非嵌套（刻度 button 与卡片 button 不能嵌套——卡片需从 `<span>` 改 `<div>` 或把刻度按钮与卡片分离，避免 invalid nesting）；键盘可达；Esc 关闭。

## 验收

- 测试：卡移入不消失、卡内回看/重做可点、确认文案、各步面板重做按钮、键盘；`npm test/build` 0（cmd native）。
- 真栈/CDP：鼠标移入摘要卡不消失；点「回看」进 review；点「重做」确认后该步回 work；s19 redo 后可重新生成；截图入 `coord/runs/2026-12-06-FIX-LESSON-REVIEW-ENTRY-1/`。
- 用户复测通过 → 1.1 包。
- 回执 ≤20 行；未 commit。
