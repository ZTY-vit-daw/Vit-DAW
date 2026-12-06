# 587 SCORE-SPLIT-DRAG-1：拆分后的音符无法拖动改音高

- 发卡：lead / 2026-12-01 夜窗。来源：用户第四轮手测续报（原话：「我不知道我刚才为什么拆分16分音符，拆分后的音符无法进行拖动调整音高。这应该是个bug」）。
- 验收负责人：lead；用户复测。
- 优先级：P0（实践二加花必须靠拆分+拖动改音高；阻断编辑）。

## 现象（用户现场，产品入口 main `5ab383a83`）

- 实践二放入原型（7 个四分）后，为做加花把音符拆到十六分；**拆分出来的音符无法拖动调整音高**（点击/拖动没有反应）。

## 复现要求（先红后绿；jsdom 面板面）

1. 写一条面板测试：模型含一个四分音符（如 `{id:"p1", pitch:60, startBeats:0, lengthBeats:1}`，16 分网格）→ 右键拆一次得两个八分 → 再拆一次得两个十六分（`[0,0.25)`、`[0.25,0.5)`）→ 在**第二个十六分**的符头位置 `pointerdown` → 纵向 `pointermove` → `pointerup` → 断言该音音高改变（且改的是 `p1#split-*` 这一条，不是别的音）。
2. 同时覆盖第一个十六分与八分/四分（回归：既有拖动必须仍可用）。
3. 若 jsdom 无法复现（几何/事件差异），**停下报告**，给代码锚点 + 需要真栈复现的最小步骤；lead 会在用户关栈时补真栈复现。

## 排查线索（lead 读码）

- `hitTest`（`render.ts:766`）先取「最近网格位置点」的 tick，再 `events.find(item => item.measure === measure && item.tick === tick)`（`render.ts` 内）——短音符符头窄，指针略偏就落到相邻格点，可能拿到休止/相邻音的事件。
- `onOverlayPointerDown`（`ScoreWorkbenchPanel.tsx:1186-1215`）只在 `hitEvent.kind === "note" && hitEvent.kernelId` 时进入选中/拖动分支；否则落到铅笔落音/擦除分支。
- 拖动结束（`ScoreWorkbenchPanel.tsx:1350-1410`）按 `drag.kernelId` 查找；拆分音 id 形如 `k1#split-6`（`edit.ts:143,273`），注意有无按 `#` 截断或与本地 id（`local-N`）混淆的地方（`edit.ts:80` 注释说明两者互斥）。
- 580 的右键命中已实现「真实字形 + 时值范围」几何（`resolveSplitTargetAtPoint`，`ScoreWorkbenchPanel.tsx` 内）——点选/拖动应能用同一类几何；复用或抽出共享函数均可。

## 修法方向（不强制）

- 让点选/拖动的命中优先按「覆盖 x 的音符/字形」（在最近锚点无音时回退到覆盖指针 x 的音），或在 `hitTest` 里对短音符增加容差；保证右键拆音、悬停虚影、落音吸附行为不变。
- **不得弱化** 561（吸附/重叠）、562（绑定）、564（撤销）、568（点选不动）、573（焦点）、578/579（宽度/行数）的既有断言。

## 文件域

`agent/webui/src/scoreworkbench/**` 与其测试（`*.test.tsx`）、必要时 `e2e/lesson-conversation-practice.e2e.mjs` 加断言。**不碰** `agent/webui/src/lesson/**`、Go、内核、课程文档。

## 自动门

- 先红后绿，日志 `coord/runs/587-SCORE-SPLIT-DRAG-1/`。
- `cd agent/webui`：`npm run test`、`npm run build`、五条乐局 e2e（`E2E_MOCK_PORT` 18781–18785）全部 exit 0。

## 领取

- owner=`splitdrag`（DSH 子代理）。worktree `D:/Vit_DAW_wt_splitdrag`，分支 `pc-587-split-drag`，基线 main `5236180cb`。零栈。

## 验收（lead，2026-12-01 21:3x）**PASS**

- 零栈门禁 lead 复跑：vitest **137 files / 1482 tests**、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/587-lead.*`）。
- diff 复核：`render.ts` 新增 `dragPlacementTick`（指针仍在本音起点格点→保持 grabTick；移到别的格点才按时值相容吸附），面板 pointermove/pointerup 改用；点选/落音/虚影/右键路径未改；既有 561/562/564/568/573 断言未弱化。
- 卡面 hitTest 前提被执行侧真浏览器探针推翻（符头中心=锚点+5.9px，偏差 ≤0.4px）；真红用例改为拆分余段/奇数 tick 八分；探针 13/15→15/15。
- 合入 `f72abbaf0`。**真栈未单独复验**：用户手测实践二时自然覆盖（拆分后竖拖改音高），若再复现即按卡回炉。
