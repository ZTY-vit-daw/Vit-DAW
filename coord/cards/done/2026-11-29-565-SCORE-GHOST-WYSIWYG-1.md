# 565 SCORE-GHOST-WYSIWYG-1：悬停虚影必须就是落点（草案，候用户确认）

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗（gate 后用户提出）
- 派发确认：**用户 2026-11-29 23:0x 确认**（「3.没问题」）。用户：「鼠标放置处音符高亮，这样能确定左键点下去是哪个音符，这个目前左键输入时就有音符虚影就非常好，但是这个虚影经常和我最后输入下去的位置不符，是因为我的鼠标 ppi 太高了吗？」
- 验收负责人：lead；真栈复验由 lead 做，用户手测。
- 优先级 / 依赖：P0（虚影是学生判断落点的唯一依据）/ 与 561 同批（561 改落点吸附，本卡改虚影与布局）。

## 现象

铅笔工具下鼠标悬停出现的半透明音符（虚影），与点击后真正落下的音符位置不一致。用户怀疑是鼠标 PPI。

## 根因（读码确认；与鼠标 PPI 无关——坐标用 `clientX/Y` 减 SVG 的 `getBoundingClientRect`，浏览器已处理 DPI 缩放）

1. **落音后整行重排（主因）**：每落一个音，记谱层重新排版，各位置点的 x 会变。虚影是按点击**之前**的布局算的；点击后新音按**之后**的布局画。空小节尤其明显——全休止小节的位置点是线性内插的，落第一个音后换成真实排版。点击时虚影被清掉、鼠标没动就不再出现，所以看到的是「虚影在 X，音符出现在 X′」。
2. **恒定小偏移**：虚影与输入光标是 `.score-stage` 的子元素，坐标却是相对 SVG 元素算的；`.score-svg-host` 有 `padding: 4px 0`，虚影比真实位置高约 4px。另外位置点取的是 `note.getAbsoluteX()`（音符的起点），虚影以它为居中点，于是比真实音符头中心偏左约半个音符头。

## 目标

1. **固定间距布局**：位置点的 x 只由 tick 决定，不随内容变——增加、删除、改时值都不移动其它位置点。执行侧先勘察 VexFlow 5 的做法（手工设定 TickContext 的 x、或让每个格点的可占宽一致），给最小可行性证据再实现。
2. **虚影锚在音符头中心，坐标系与 SVG 同一原点**（光标线一并修）。
3. **布局变化后虚影跟随鼠标重算**：记录最近一次指针位置，重渲染后若指针仍在谱面内则按新布局重算虚影，不等鼠标再动。
4. **落点参考线**：虚影处画一条贯穿谱表的细竖线，并在旁边标「第 N 小节第 X 拍」，让学生看清落的是哪一格。
5. 虚影的形状尽量贴近落下的样子：所选时值若会从半拍起被写成延音链，虚影也画成两个头 + 连线（或至少在参考线旁说明）。

## 文件域

`agent/webui/src/scoreworkbench/{render.ts, ScoreWorkbenchPanel.tsx, scoreworkbench.css}` 及测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。不碰记谱推导规则（切分与延音线不变）、Go。

## 自动门

- 先红后绿：
  - 布局稳定：模型 A 与 A + 一个音，两份渲染里相同 tick 的 x 完全相等；空小节与落第一个音后，位置点 x 相等。
  - 虚影中心 = 落下音符头的中心（同一坐标系；把 4px 偏移钉死）。
  - 落音后不移动鼠标，虚影按新布局重新出现。
- `agent/webui` 下全 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。
- **真栈验收（lead）**：悬停 → 记下虚影中心像素 → 点击 → 新音符头中心像素；两者距离 ≤ 2px（连续 5 次，含空小节第一音）。

## 停止条件

VexFlow 5 在现有多小节一行 + GhostNote 位置点的布局下做不到固定间距（给最小复现与替代方案：改为自绘 x 标尺）；需要改记谱推导规则或 Go。

## 领取（2026-11-30 晚窗，lead 代登记）

- owner=`scoreedit553`（同 561–568 线；付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（快进到 main `8e4cefd39`）。**零栈**：无启栈权。e2e 只用 18781–18785。
- 排在 566 之前：566 要改乐局文档，合入须等用户当晚手测结束（面板只在 `bound && hash_match` 时挂载）；本卡不碰文档。
- 顺带并入 568 的登记项：`dragPitchForDelta` 的音级阶梯表改为复用 `render.ts` 的导出。

## 勘察结论与实施口径（2026-11-30 晚窗，lead；前置勘察 [567](../done/2026-11-30-567-SCORE-FIXED-SPACING-PRECON-1.md) 已 PASS）

- **可行性已证**：报告 `coord/runs/567-SCORE-FIXED-SPACING-PRECON-1/REPORT.md`。VexFlow 5.0.0 无现成恒定间距接口，但 `Tickable.getAbsoluteX()` 活读 `TickContext.getX()`——排版后覆盖 x 可行。
- **实施做法（钉住）= 报告的 C1**：每小节 `Formatter.format()` 之后、`voice.draw()` 之前，遍历 `formatter.getTickContexts()`，按**上下文内容**映射 tick（上下文里有 ghost → ghost 序号 × gridStep；有真音符 → 其事件 tick；**不得用 tickID 除以最小单位**，网外音符的 tickID 与 tick 脱钩），再 `tc.setX(纯 tick 公式)`。`voice.draw()` 与符杠 / 延音线绘制保持在覆盖之后（现状顺序已满足）。
- **空小节同公式**：删除全休止小节的线性内插路径（`render.ts` 369–375 一带），锚点改同一公式——这是「空小节与落第一音后位置点 x 相等」的实现路径。
- **布局（lead 裁定）**：3 小节及以上改为**每行 2 小节**（现 `STAVES_PER_FULL_ROW = 4`）。依据：4 小节一行时每小节 formatWidth 仅 122–166px，十六分格 7.6–10.4px，小于符头字形 11.8px；每行 2 小节后十六分格约 18.5–21px。不做位置点下限截断（会破坏纯 tick 函数）。两小节及以下布局不变。
- **第 2–4 条的代码锚点**（567 登记，行号在 main `8478d51d5`）：虚影 `.score-preview` 与光标线是 `.score-stage` 的子元素（`ScoreWorkbenchPanel.tsx` 1312 一带），坐标却相对 SVG 算，而 `.score-svg-host` 有 `padding: 4px 0`（`scoreworkbench.css` 105–106）→ 恒定 4px 纵向偏差；`preview.x` 取 `note.getAbsoluteX()`（音符起点）→ 比符头中心偏左约半个符头。悬停处理 `onOverlayPointerMove`（625–681）；布局变化后重算挂在 renderSeq effect（512–514 一带）。
- **须覆盖的边界**：多小节一行的全链路（567 只做了密度模拟）；jsdom 下字形宽度为 0，单测只断相等、不断绝对位置。
- 顺带修掉的既有缺陷：八分网格下网格外十六分音符画错位置（C1 覆盖后即正）。

## 回执与验收（2026-11-30 晚窗）

- 执行回执（scoreedit553）：commit `60b9ed8e7`（8 文件）。固定间距按勘察做法 C1 落地：每小节 format 后、draw 前遍历 `getTickContexts()`，按上下文内容映射 tick 并 `setX(slotX(rel))`（`slotX = noteStartX + rel / spanTicks × (noteEndX − noteStartX)`）；全休止小节同铺 ghost，线性内插分支删除；`STAVES_PER_FULL_ROW` 4 → 2；虚影 / 光标线与 SVG 同原点（移除 `.score-svg-host` 内边距），虚影中心 = 锚点 + 半符头（`NOTEHEAD_CENTER_OFFSET_PX = 5.9`）；`lastPointerRef` + renderSeq effect 让虚影在布局变化后重现；落点参考线 `data-score-drop-line` + 拍位标签；`pitchShiftedByStaffSteps` 从 `render.ts` 导出复用。先红后绿（单测 9 例红）。执行侧门禁 vitest 1399 测、build、五条 e2e 全 0。
- 口径细化（lead 接受）：延音链虚影——561 的吸附让「半拍起的长音」在虚影路径上不可达（四分只落拍线），该分支留作 566 全时值面板的近似机制；槽位跨度用 `[noteStartX, noteEndX]`，末格不越过小节线。
- **验收（lead）：零栈腿 PASS，合入 main `2dece1489`**。主管复跑 vitest 126 文件、build、五条 e2e 全 0（`coord/runs/2026-11-30-gate/565.log`）；主管亲跑的实践 e2e L 段：虚影中心 (820.8, 334.5) = 音符头中心 ±2px，参考线标签「第 1 小节第 4 拍」，落音后不动鼠标虚影在同 tick 同位重现。
- **未做：真栈验收**（悬停 → 点击，距离 ≤ 2px，连续 5 次，含空小节第一音）。栈由用户手测占用期间不动；量完之前不刷新产品入口。卡留 doing，量完归档。

## 真栈验收：FAIL → 返修（2026-11-30 20:4x）

- lead 按含 565 的产品入口（main `73912480c`）在手测包 A 副本上量：虚影中心在拍位（tick 0 → x 394.1），**实际画出的音符头在 x 477.3–489.9，偏右 89.1px**；五个位置都是（88.7–89.5px）。工件 `coord/runs/HANDTEST-20261130/ghost565/`（`svg-peek.json`、`ghost565.log`）。
- **根因**：C1 覆盖写的是 `setX(noteStartX + 槽位)`，anchors 也用同一公式；而 VexFlow 画音符时 `Note.getAbsoluteX() = tickContext.getX() + noteStartX + padding`——**noteStartX 被加了两次**。
- **为什么零栈全绿**：单测与 e2e 都拿 `gridAnchors` / `tickRows` 互比，等式两边带着同一个偏差；L 段的「音符头中心」是按位置点算的期望值，不是实际字形。
- **处置**：产品入口已退回 main `76480cc99`（见栈台账）；返修派回 `scoreedit553`——覆盖改写相对槽位、anchors 改回读回实际位置、补「位置点 = 实际 `getAbsoluteX()`」的单测与「虚影中心 = 实际符头字形中心」的 e2e。返修后 lead 再做真栈 5 次测量，通过才刷新产品入口、归档。
- **教训**：几何类改动，「同一公式互比」证明不了正确，必须有对**实际渲染产物**的断言；真栈核对不能省。

## 真栈复验（返修后，2026-11-30 21:2x）：返修有效，残余一处 → 第二次返修

- 返修后音符已画在位置点上（89px 偏移消失）。lead 用真实字形（音符头 `<text>` 的基线原点）量 5 次：空小节第一音 0.00px、第 3 拍 0.01px、第二小节第一音 0.01px、第二小节第 4 拍 0.01px；**第 4 拍（前面已有第 1、3 拍两个音）12.85px——虚影偏右，音符本身在位置点上**。
- 根因：位置点随内容变。同一行谱两个音时 tickRows `…8@405,10@484,12@562,14@641`，三个音时 `…8@396,10@473,12@549,14@626`，最远处差 13px。返修里的 `drawOffset` 取「第一个差值非零的 tickable」的实测值，而 VexFlow 的 `Note.getAbsoluteX()` 含因音符而异的居中偏移（`isCenterAligned() ? getCenterXShift() : 0`），内容一变它就变。
- 处置：第二次返修已派（位置点只由公式决定；逐上下文用自己的偏移校正；补「两个音与三个音两份渲染 anchors 逐像素相等」的单测与「tick 0、8 有音时悬停 tick 12」的 e2e）。证据 `coord/runs/HANDTEST-20261130/round2-ghost2.log`、`probe-ghost-x.log`、`round2-ghost2/notes-vs-anchors.json`。

## 真栈复验（第二次返修后，2026-11-30 22:0x）：同一处仍 12.85px，根因换了 → 候用户定夺

- 「565 返修二」commit `edad833c7`（位置点纯公式 + 逐上下文校正；执行侧 e2e L4：两份渲染位置点漂移 0.00px、第 4 拍字形与虚影 0.11px），零栈门禁通过，合入 main `2ddfd71c5`。
- **lead 真栈复验仍是 4 / 5**：空小节第一音 0.00px、第 3 拍 0.01px、第二小节第一音 0.01px、第二小节第 4 拍 0.01px；第 4 拍（前面已有第 1、3 拍两个音）**12.85px**。执行侧的 e2e 在 mock 里量不出这一处，因为 mock 布局下谱面宽度不变。
- **根因（这次是真正的根）**：谱面宽度在两种状态间抖动。逐次落音读位置点：0 个音与 3 个音时「窄」（第 4 拍 548），1–2 个音时「宽」（561）；对应 SVG 宽度 644 ↔ 659（差 15px = 一条滚动条）。`ScoreWorkbenchPanel.tsx:528` 用 `host.clientWidth` 当渲染宽度，而 `.score-stage` 是 `overflow: auto`——内容偶尔比容器高出一两个像素时冒出竖滚动条，把容器挤窄，整行位置点随之移动。悬停时是旧宽度，点击落音后重渲染成新宽度，于是虚影与音符差约 13px。证据 `coord/runs/HANDTEST-20261130/round3-width.log`、`round3-anchors-stability.log`。
- **前两次返修修的都是别的**：返修一修 noteStartX 加两次（确有其事，89px），返修二把实测偏移改成纯公式（公式本身没错）。两次都因为只在 mock 里验证而没有在真栈上量宽度，没看到宽度在变。
- **处置**：卡面验收门「≤ 2px × 5」已连续两次未过，按 PROTOCOL §0.4 暂停继续返修，上交用户三选项（放宽 / 替代路径 / 授权继续）。修法已明确：`.score-stage` 的竖滚动条不得影响谱面宽度（隐藏纵向溢出或 `scrollbar-gutter: stable`），渲染宽度改从不受滚动条影响的来源量，并只在宽度真变时重渲染。

## 用户裁定（2026-11-30 22:0x）与第三次返修口径

- 用户在「今晚继续修 / 明天再修 / 放宽标准收口」三选项中选**今晚继续修**（与手测并行，不占栈）。
- **根因（lead 真栈实证）**：`ScoreWorkbenchPanel.tsx:528` 用 `host.clientWidth` 当渲染宽度；`.score-stage`（`scoreworkbench.css:96` 一带）是 `overflow: auto`。谱面内容偶尔比容器高出一两个像素时冒出竖滚动条，`host` 被挤窄 15px，SVG 宽度在 644 与 659 之间切换，位置点整体移动。证据：`coord/runs/HANDTEST-20261130/round3-width.log`、`round3-anchors-stability.log`。
- **要做的**：
  1. `.score-stage` 的竖滚动条不得影响谱面宽度：让谱面区域不因纵向溢出而出现滚动条（编辑器按 558 的设计本就应整块可见），或用 `scrollbar-gutter: stable` 固定留出滚动条槽。先查清是什么在溢出（SVG 的 `overflow: visible` 字形盒、覆盖层 / 参考线 / 光标线元素），确保没有任何可见内容被裁掉。
  2. 渲染宽度改从不受滚动条影响的来源量，并且只在宽度真的变化时才重渲染。
  3. 测试：真实浏览器 e2e——m0 依次 0 → 1 → 3 个音、再在第二小节落一个音和一个带下加线的低音，每一步断言 SVG 宽度与 `data-score-tick-rows` 与第一步完全相同；单测模拟「容器有 / 无 15px 滚动条」两种情形，渲染宽度一致。
  4. 565 的其余部分不动。
- **验收**：lead 真栈——宽度探针（各状态下 SVG 宽度不变）与虚影 5 次（含第 4 拍）全部 ≤ 2px。

## 第三次返修回执与零栈验收（2026-11-30 22:2x）

- 执行回执（`scoreedit553`，新建的同名产线执行者）：commit `91c2c6bf0`。溢出来源：`.score-stage`（`overflow: auto`）里绝对定位的子元素（光标线等）探出容器底 1–6px，触发竖滚动条，把 `host` 挤窄 15px（SVG 字形盒的大框是墨迹溢出，不计入滚动区）。做法：`.score-stage` 改 `overflow-x: auto; overflow-y: hidden`（SVG 底部本有 8px 空白边，可见内容零裁剪）；渲染宽度改量 `.score-stage` 的 `offsetWidth − 2`（边框盒，不受自身滚动条影响），新增 `ResizeObserver`，宽度真变化才重渲染。先红后绿（单测 '643' vs '658'；e2e 第 4 拍位置点 560 → 547，13px，与真栈 12.85px 吻合）。执行侧门禁 vitest 1437 测、build、五条 e2e 全 0。
- 与口径的出入（如实声明）：无头 Chromium 只有不占布局的悬浮滚动条，e2e 物化不出真滚动条；改在 e2e 里注入「滚动条出现的精确布局后果」（`.score-svg-host { width: calc(100% - 15px) }），断言谱面宽度与位置点全程不变。
- **零栈验收（lead）：PASS，合入 main `835212244`**；主管复跑 vitest 132 文件、build、五条 e2e（含 journey）全 0（`coord/runs/2026-11-30-gate/565r3.log`）。
- **未做：真栈复验**（宽度探针各状态 SVG 宽度不变；虚影 5 次含第 4 拍全部 ≤ 2px）。用户正在用产品入口（main `6d78ad58e`）手测，栈不空；等用户手测结束后：刷新产品入口到 main 最新 → lead 真栈复验 → 卡归档。
- 卡外登记：光标线因 VexFlow 谱表边界框膨胀探出 SVG 底约 2px（554 的几何源头在 `render.ts`），本卡未动；无头浏览器物化不出真滚动条，「真滚动条 e2e」在本环境做不了。
