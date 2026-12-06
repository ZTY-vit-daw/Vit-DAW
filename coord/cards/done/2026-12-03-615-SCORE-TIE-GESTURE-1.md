# 615 SCORE-TIE-GESTURE-1：谱面编辑器的延音线——手势与可发现性（候裁定范围）

- 发卡：GLM-5.4 / ZCode PC 主管决策会话 / 2026-12-03 晚窗
- 派发确认：**已确认，已派发**（2026-12-03 22:0x）。执行：新开谱面编辑器线子代理，worktree `D:/Vit_DAW_wt_scoretie615` / 分支 `pc-615-score-tie-gesture`；零栈开发，真栈腿 lead 亲跑、用户手测。原裁定记录：用户 2026-12-03 手测反馈第 5 条：「实践时发现谱例编辑不能自由在两个音符之间画连线，这个是 bug 吗？」→ lead 答复后用户补充：「是延音线，但是在刚才的测试中延音接续功能是灰色的，也有可能是他的交互使用方法不对，他并没有选择用选择按钮来选中音符。所以你说的对，很可能缺少的是一种更顺手的交互操作。」**裁定：做延音线（甲：加手势 + 可发现性）；圆滑线（丙）不做。**
- 「延音接续是灰色的」原因（lead 读码）：按钮 `disabled={!selection}`（`ScoreWorkbenchPanel.tsx:2352`）——必须先用「选择」工具点选一个音符才亮；灰按钮点不动，所以状态栏里「先点选一个音符再建立延音」的提示（`:1805`）永远出不来。本卡要把这个死角的提示补上。
- 验收负责人：lead；用户手测。
- 优先级 / 预估 / 依赖：P2 / 小–中 / 编辑器线（`scoreworkbench`，产线 `scoreedit553` 可续）；修补后排队。
- 目标：学生在编辑器里能用符合直觉的手势把两个相邻同音高音符连成延音，并看得出哪里能连。

## 结论（lead 读码 2026-12-03）：不是缺陷，是 v1 设计边界

- 延音只有两种来源：
  1. **自动推导**：一个音的时值跨过拍线/小节线，记谱层自动切成延音链（`agent/webui/src/scoreworkbench/DERIVATION_RULES.md` R1/R3；`render.ts:591-596` 用 VexFlow `StaveTie` 画弧）。
  2. **工具栏「延音接续」**（`ScoreWorkbenchPanel.tsx:1803-1822,2352`）：先点选一个音，再点按钮；系统自动找「**尾部 = 头部、同音高**」的下一个音（`edit.ts:227` `tieEstablish`），把两个内核音合并成一个长音，谱面随之出弧。「解除延音」在点选的符号边界把长音拆开（`edit.ts:255`）。
- 约束：**同音高 + 首尾严格相接**（中间隔休止或另一个音 → 状态栏「相邻同音高音符不存在」）；**不同音高之间的弧线（圆滑线/连音线）不支持**——规则明文「不造记谱层假延音」（R3.3），因为内核音符模型没有圆滑线这种数据。
- 没有「从一个音符拖到另一个音符画弧」的手势，也没有双选；入口只有工具栏里一个不起眼的按钮。

## 实施范围（裁定后）

- **手势（甲）**：从音符的**音尾**拖到下一个同音高符头 = 建立延音（语义同 `tieEstablish`：合并成一个长音）；抓符头/符杆仍是移动（11-29 交互模型不变，左键拖动不冲突）。非法目标（音高不同、中间隔音/休止）→ 不建，状态栏给原因并高亮「下一个音」。
- **可发现性**：「延音接续」按钮在未选中时不再纯灰——给出可读提示（「先点选一个音符」），或悬停说明；悬停音符时提示「拖音尾到后一个音可延长」。
- Ctrl+Z 撤销覆盖新手势；不动判分语义。

## 验收（裁定后补全）

- 零栈：`npm run test` / `npm run build` / 实践 e2e 0；新增浏览器级断言（拖拽建立、非法目标给出原因、Ctrl+Z 撤销）。
- 真栈：lead 用 `practice-561-562-check.cjs` 同款探针在实践步上核对；用户手测。

## 停止条件

- 用户未裁定 → 不动编辑器。

## 领取 / 回执 / 验收

### 领取（2026-12-03，GLM-5.3 / ZCode 执行子代理）

- worktree：`D:/Vit_DAW_wt_scoretie615`，分支 `pc-615-score-tie-gesture`。
- 基线：`git rev-parse HEAD` = `c566e713e19d6c245acfc003fbb42b9cc5e1b284`（= main）。
- `git status --short`：空；`git diff --stat`：空（领取前无 diff）。
- 零栈卡：不启内核/agent/Godot，不占端口；不 push（lead 负责同步 main）。

### 回执（2026-12-03，GLM-5.3 / ZCode 执行子代理）

**实现**（分支 `pc-615-score-tie-gesture`，全部在 `agent/webui/src/scoreworkbench/` + practice e2e）：

1. **手势**：`ScoreWorkbenchPanel.tsx` 新增纯函数层（`tieTailZoneForSegment` / `resolveTieTailAtPoint` / `nextTieCandidateNote` / `tieGestureVerdict`）+ 指针三段接线。建立路径=`edit.tieEstablish` 原语（两内核音合并长音），不改推导规则、不碰判分/内核数据。
2. **可发现性**：「延音接续」按钮去掉 `disabled={!selection}`（保留 `data-score-tie-establish`，新增 `data-score-tie-ready`），未选中=可点+`score-tool--hint` 弱化样式，点击走既有无选中分支给提示；按钮加 `title` 说明；悬停音符（其音尾后恰有相邻同音高音时）状态栏提示行追加「拖音尾到后一个音可延长」；悬停音尾热区披露 `data-score-tie-tail` 并给 `col-resize` 光标。
3. **Ctrl+Z**：手势经 `setBuffer` 走既有缓冲分叉监视自动压撤销栈——撤销天然覆盖（单测+e2e 各有断言）。

**热区定义（命中区域口径）**：音符时值段 `[xStart, xEnd)`（起止 tick 的渲染锚点 x）尾部的像素带 `[max(xStart+24, xEnd−20), xEnd−2]`；宽不足 4px 不设热区（十六分音字形占满段——该时值走按钮）。**与移动的冲突避免**：字形右界 `min(xEnd−1, xStart+22)`（与 580 拆分字形界同源）之外才开热区，抓符头/符杆/符尾仍走原移动拖动（两手势按按下点互斥，热区 armed 时不 armed `dragRef`）；热区右界 `xEnd−2` 给下一音符头 5px 左容差让路。热区内近零位移（<4px）=普通单击（只选中源音）。

**最终文案**：按钮 title=「延音接续：把选中的音与紧接其后的同音高音连成一个长音；也可以直接从音尾拖到下一个音（未选中时点击会提示先点选一个音符）」；未选中点击=「先点选一个音符再建立延音」（既有）；悬停提示=「…；拖音尾到后一个音可延长」；拖接中=「拖音尾延长：拖到紧接的下一个 C4 音上松开，连成延音」/「松开连接：与紧接的 C4 连成延音」；非法原因三类=音高不同（「延音未建立：下一个音是 E5，与 D5 音高不同——延音只连相同音高（不同音高的弧线是圆滑线，暂不支持）」）、隔休止（「…之间隔了休止——延音需要首尾相接」）、落点非下一个音（「把音尾拖到紧接的下一个音（C4）的符头上松开」）；成功=「延音建立 a + b」（与按钮路径同文案）。非法时高亮「下一个音」（`data-score-tie-hint="reject"` 红虚线盒；拖接中可连目标=绿盒 hover）。

**门禁（零栈，agent/webui 下）**：`npm run test` exit 0（144 文件/1570 测试，含新增 `ScoreWorkbenchPanel.tiegesture.test.tsx` 10 例：建立/撤销/音高不同/隔休止/空白落点/单击选中/符头移动回归/按钮可点+提示/悬停提示正反两例/热区纯函数）；`npm run build` exit 0；`node e2e/lesson-conversation-practice.e2e.mjs` exit 0（新增 T 段：拖拽建立、非法目标原因+reject 高亮+缓冲逐字节原样、Ctrl+Z、按钮可点提示、悬停提示、热区披露）。工件：`coord/runs/615-SCORE-TIE-GESTURE-1/`（README+截图+日志副本；完整 run 在 `coord/runs/534-D6B1-CONV/run_2026-12-03T14-07-58-502Z/`，单跑无重跑）。

**改动文件**：`agent/webui/src/scoreworkbench/ScoreWorkbenchPanel.tsx`（+352/−8）、`scoreworkbench.css`（+34）、`ScoreWorkbenchPanel.tiegesture.test.tsx`（新增 10 例）、`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`（+126，T 段）。未动：Go 侧、webui 其它模块、内核、判分、`edit.ts`/`derive.ts`/`DERIVATION_RULES.md`（约束未放宽）。

**未做/边界**：真栈腿（lead 探针 + 用户手测）不在本卡执行侧；`test:e2e`（run-all 聚合）不在卡面门禁、未跑（practice e2e 已含面板交互全路径回归 A–O 段）；十六分音（24px 段）无热区——按设计走按钮路径，已在热区口径注明。

## 验收（lead，2026-12-04 18:1x）

- **diff 亲审**：新增纯函数层（`tieTailZoneForSegment` / `resolveTieTailAtPoint` / `nextTieCandidateNote` / `tieGestureVerdict`）+ 指针三段接线；热区 `[max(glyphRight+2, xEnd−20), xEnd−2]`，字形右界 `min(xEnd−1, xStart+22)` 与 580 同源；热区命中不 armed `dragRef`（两手势按按下点互斥），抓符头/符杆仍走移动；建立走既有 `tieEstablish`，撤销走既有缓冲分叉栈；未改 `edit.ts`/`derive.ts`/判分/内核。
- **main 复跑**：`npm run test` exit 0（144 文件 / **1570 测**）；`npm run build` exit 0；`node e2e/lesson-conversation-practice.e2e.mjs` exit 0（T 段：拖接建立 / hover 高亮 / Ctrl+Z / 非法目标原因+reject 高亮 / 未选中可点提示 / 悬停提示 + 热区披露；run `coord/runs/534-D6B1-CONV/run_2026-12-04T10-12-31-747Z/`）。
- **合入**：merge 到 main `2bc022a8a`。
- **端测覆盖边界（显式声明）**：本卡是纯 webui 交互，无 agent/内核改动；浏览器级 e2e（真实 Chromium + mock agent）已覆盖手势与渲染面。**真栈（VitShell+agent+内核）探针未跑**——真实栈首验由用户手测承担（手测清单另发）；若用户手测发现问题，按返工处理，不把边界当已覆盖。
