# SCORE-TUPLET-1：谱面引擎支持三连音（1/12 网格 + VexFlow 连音符），恢复 s3《东方之珠》谱卡/高亮

- 发卡：lead（DSH 决策会话）/ 2026-12-05 12:5x
- 派发确认：**已确认**——用户 12:47 在 s3 修法三选一中选 **B「今天加一条线做三连音支持」**。授权依据=本会话用户选择。
- 验收负责人：lead（零栈门禁 + 浏览器/真栈核对 + 用户复测）
- 来源：[FIX-SCORE-GRID-DONGFANG-1](../blocked/2026-12-05-FIX-SCORE-GRID-DONGFANG-1.md) 取证停手（v1/v2 均含 12 个 1/3 拍音符）；gate 报告 §3。
- 优先级 / 预估 / 依赖：P1 / 大（spike + 实现）/ 依赖既有 `scoreworkbench`；**不改**课程/设计源/题库/判分/Go/内核。

## 目标

让**只读材料谱面**（讲稿谱卡 `ScoreCardView`、题目材料卡、答对后高亮反馈）渲染 1/3 拍三连音；s3 的 `pitch-large-leap` 谱面不再抛 `grid_misaligned`。编辑器输入仍是十六分网格，判分语义不变。

## 已核事实（lead 12:4x，见 `coord/runs/FIX-SCORE-GRID-DONGFANG-1/REPORT.md`）

- s3 读数 `pitch-large-leap`：bar 0 弱起 1 拍；bar 1/2 各有三连音组（onset 3.5 / 23/6 / 25/6，dur 1/3；bar 2 同型）。v1/v2 MIDI 均 12 个 1/3 拍音符，仅八度修正不同。
- 现链路：`materialScoreModel`（`agent/webui/src/lesson/scoreSupport.ts`）→ `scoreModelFromNotes`（`agent/webui/src/project/midiScore.ts`）→ `validateModel`（`agent/webui/src/scoreworkbench/model.ts`，`GRID_PER_BEAT=4` fail-closed）→ `renderScoreInto`（`render.ts`）→ `deriveNotation`（`derive.ts`，tick 比例 4）。
- s3 使用面：`design.v2.yaml:275` s3 `show[0]=pitch-large-leap [1,4]`；`lesson-document.v0.yaml:126` s3 `score.ref` 同 v1；`bank.yaml:104/109/115/119` 主问题材料/highlight 与 `s3-click-large-leap-landings`（设计源 `asks` 未抽该题）；试听 v2。**本次不改这些 YAML。**

## 口径

### Phase 1：spike（必须先做，≤30 分钟，不改生产代码）

写独立 fixture/测试（`coord/runs/SCORE-TUPLET-1/` 或临时 vitest），用 s3 读数音符（含 1/3）验证 VexFlow 5：
1. 模型能否携带 1/12 tick 比例（`gridPerBeat=12` additive）而不动编辑器链路（`roundTripTicks`/kernel 仍是 4）；
2. `deriveNotation` 的切分/休止/连音链在 12 比例下如何工作；三连音组（3×1/3 拍）怎样落组、是否跨拍/跨小节（s3 的 bar 1 组从 3.5 拍起，弱起 1 拍会把小节线挪到 1/5/9 拍——spike 要证明组在同一小节内，或给出 VexFlow 可接受的跨小节方案）；
3. `Formatter`/`Voice`/`Beam`/`GhostNote`/高亮 emphasis 与 `Tuplet` 的兼容；输出 SVG 里应有连音符标记（`vf-tuplet` 或数字 3）。
**产出**：`DESIGN-NOTE.md`（≤80 行：结论/所选方案/函数清单/风险/测试计划）+ 一张 SVG 证据。若 VexFlow 5 无法稳定表达（尤其跨拍/跨小节），停，回执列限制与替代方案（不得静默错位/取整）。

### Phase 2：实现（spike 通过后同一轮继续）

1. **模型层**：`ScoreModel` 增 additive `gridPerBeat?: 4 | 12`（缺省 4=旧行为）；`validateModel` 按该字段校验（12 时 1/12 倍数合法；4 时保持原 fail-closed）；`scoreModelFromNotes` 增可选参数（材料路径传 12；`midiScore`/编辑器不传=4）；`beatsRoundedToTicks`/`roundTripTicks` 保持 4 给编辑/内核链路，材料路径另走 12（不得改编辑器语义）。
2. **推导层**：`deriveNotation` 增 `gridPerBeat` 选项（缺省 4）；内部 tick 计算统一到该比例；新增连音事件字段（如 `tupletGroup`/`tupletNum=3`/`tupletOccupied=2`）；符号映射：1/3 拍→8 分（3:2 tuplet），2/3 拍→4 分；三连音组必须整组同小节；跨小节按 spike 结论处理（拆组+连音线或拒绝），不得静默改时值。
3. **渲染层**：`renderScoreInto` 增 `gridPerBeat`，对连音组创建并 draw `Tuplet`（与 beam/Formatter 顺序正确）；高亮/emphasis、弱起、拍号、休止填充、ghost voice、既有 16 分渲染不回归；编辑器 `ScoreWorkbenchPanel` 不启用三连音（不传 12）。
4. **接线**：`materialScoreModel` 自动检测含 1/3 音符的材料并传 `gridPerBeat=12`；`ScoreCardView`/`ScoreClickQuestion` 沿用模型字段（**不改 `steps.tsx`**，避免与线 A 冲突）；s3 的 teach score、main highlight（以及若被抽到的 score_click）可渲染。
5. **守门**：单测覆盖 12 网格正/负例、三连音组推导、非整组拒绝、渲染 SVG 含 tuplet 标记；s3 fixture 端到端（24 音 → 无 `grid_misaligned`、无 `data-lesson-score-error`）；既有 vitest 1576 + build + e2e 全绿；编辑器/判分测试零改动。
6. **不改**：`design.v2.yaml` / `lesson-document.v0.yaml` / `bank.yaml` / catalog / Go / 内核 / 判分 / 编辑器输入网格。v1/v2 保持现状。

## 文件域

- 改：`agent/webui/src/scoreworkbench/model.ts`、`derive.ts`、`render.ts`（+ 对应 `*.test.ts` 新增；不改既有断言语义）；`agent/webui/src/project/midiScore.ts`（`scoreModelFromNotes` 选项）；`agent/webui/src/lesson/scoreSupport.ts`、`agent/webui/src/lesson/questions.tsx`（接线）；必要时新增 s3 渲染 e2e（`agent/webui/e2e/`）。
- 新增：`coord/runs/SCORE-TUPLET-1/`（DESIGN-NOTE、SVG、日志、REPORT）。
- 不改：`agent/webui/src/lesson/steps.tsx`（线 A 域）、课程/设计源/题库 YAML、Go、内核、`agent/webui/src/scoreworkbench/edit.ts`/`cursor.ts` 的 16 分输入语义。

## 验收

- Phase 1：DESIGN-NOTE + SVG，结论明确（可行/不可行 + 方案）。
- 零栈：`cd agent/webui && npm run test` / `npm run build` / `npm run test:e2e` 全 0；新增 s3 fixture 渲染断言；既有 1576 用例不回归；编辑器 practice e2e 不回归。
- 真栈/浏览器（lead）：s3 讲稿谱卡渲染（无 `grid_misaligned`/`data-lesson-score-error`）、答对后高亮谱面可见；用户复测。
- 边界：s3-click 若仍不被课程流程抽出，登记为「已可渲染但未抽题」；tuplet 只读路径不改变学生输入/判分。

## 停止条件

- VexFlow 5 无法稳定表达跨拍/跨小节 tuplet，且拆组会产生错误时值 → 停，交 DESIGN-NOTE 与替代方案。
- 必须改编辑器输入网格/判分语义 → 停（本卡只读路径）。
- 必须改 Go/内核/课程 YAML → 停。
- 既有 16 分渲染/editor e2e 出现回归且无法在不改语义的前提下修 → 停。

## 领取 / 回执

- 领取：2026-12-05 12:5x（lead 代登记；用户 12:47 选 B）
- owner：`fixtuplets`（线 D）/ 机器 PC / worktree `D:/Vit_DAW_wt_fixtuplets` / 分支 `pc-score-tuplet-1`
- 基线：`8a8bbcb1d`（main 合入 B/C 后）；领取提交 = 本轮簿记提交
- 状态：**执行完成，已合入 main；真浏览器/用户复测待本轮收口**

## 验收（lead，2026-12-05 13:2x）

- 合入 main：`a9f1f0208`（实现）、`2a0b9a84d`（spike 证据）、`9e8cfe295`（门禁日志）。
- spike：VexFlow 5 `Tuplet(3:2)` 稳定；s3 四组（4/8/10/12 拍）整组同小节（弱起 1 拍与真实回执无 pickup 两种形状）；跨 Stave 组不可稳定表达 → fail-closed 拒绝。证据 `coord/runs/SCORE-TUPLET-1/DESIGN-NOTE.md` + `s3-tuplet-spike.svg`。
- lead 门禁：vitest 1554 + 隔离 43 = **1597 通过**、build 0；`npm run test:e2e` **9/9 PASS**（E2E_MOCK_PORT=18782）；main 定向 21 新用例 + build 0（日志 `D:/Vit_DAW_handtest/LEAD-SCORE-TUPLET/`）。
- 真浏览器/用户：s3 谱卡/高亮渲染待用户复测；组件端到端测试已断言 24 音 → 4 个 `vf-tuplet`、无 `data-lesson-score-error`。
- 边界：`material_score` 不回传 `pickup_beats` → s3 弱起不单独成行（**不报错**、三连音组仍整组同小节）；另开 [SCORE-PICKUP-RECEIPT-1](../todo/2026-12-05-SCORE-PICKUP-RECEIPT-1.md)（P2，候用户复测后决定）；12 网格 `tickRows` 为公式锚点（只读材料路径）；跨拍/非整组 fail-closed。
