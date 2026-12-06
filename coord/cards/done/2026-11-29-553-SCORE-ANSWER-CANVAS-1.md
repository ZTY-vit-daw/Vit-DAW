# 553 SCORE-ANSWER-CANVAS-1：答题区画全——固定长度、多小节布局、全休止、拍线与位置点

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-29 晚窗
- 派发确认：用户 2026-11-29 晚窗接受调研结论与交互规则草案（「按照调研后的结论进行修理然后再进行手测」），对应规则 1、2。
- 验收负责人：lead；手测由用户在下一手测里程碑做。
- 优先级 / 依赖：P0（展前必须）/ 无。

## 背景（基线手测 2026-11-29）

- 空片段只画一小节：`scoreworkbench/derive.ts` `measureSpansOf` 的小节数按已有音符推导（`lastTick`），空片段恒为一小节；`render.ts:308` 登记为「已知边界：clip 尾部未渲染区不可点击」。
- 渲染是「每小节一行」（`render.ts` `renderScoreInto` 每个 measure 一个全宽 Stave，行高 120）。只把小节画全，实践三的八小节会有八行。
- 空小节被画成四个四分休止，用户以为那是四个删不掉的对象。

## 目标

1. **最小小节数**：`deriveNotation` 增可选入参（最小总 tick）；面板在内核装载成功后传 `clipLengthBeats × GRID_PER_BEAT`。小节数 = max(内容推导, ceil(最小总 tick / 每小节 tick))，休止填充补到最后一小节末。入参缺席时推导结果与现在逐 tick 相同（谱面卡等多段拍号 / 弱起只读路径不受影响）。
2. **多小节一行**：完整小节总数 ≤ 2 时每行 1 小节（全宽，现状）；否则每行 4 小节（相邻 Stave 共用小节线；谱号只在每行第一个 Stave，拍号只在首行或拍号变化处）。行高沿用 120。命中检测由「按 y 找行」改为「按 (x, y) 找 Stave」。
3. **空整小节用全休止**：完整小节（非弱起）内没有任何音符覆盖时，只出一个休止事件（`sizeSixteenths` = 该小节 tick 数，新增 `wholeMeasure` 标记），渲染为 VexFlow `wr`。先改 `DERIVATION_RULES.md`（R2 休止填充表增「整小节空 → 全休止」）再改代码，测试锚定文档编号。部分为空的小节仍按拍分休止（现状）。
4. **位置点**：每小节在任务网格的每个格点上有 x 坐标——有符号的格点取符号起点；没有符号的格点用隐藏的 `GhostNote`（第二声部，与真实声部一起 Formatter 对齐）提供；全休止小节用 Stave 的 note 起点 / 终点线性内插。`tickRows` 增补这些格点（另出一份 `gridAnchors`）；既有 `data-score-tick-rows`、`data-score-pitch-geom` 属性保留并可读。
5. **拍线与小节序号**：格点 tick 为整拍处画浅色竖线（`data-score-beat-line`，谱表上下线之间；小节起点与终点不画）；每个 Stave 左上角画小节序号（`data-score-measure-number`，从 1 起）。
6. **超出答题范围**：落音 / 拖动 / 改时值若使音符末尾超过片段长度，拒绝并给状态行提示「超出答题范围」，不写入。

本卡不改落点吸附规则与工具栏（554 / 555 另做）；现有点击落音在本卡后仍可用。

## 文件域

`agent/webui/src/scoreworkbench/**`（含 `DERIVATION_RULES.md`、`scoreworkbench.css`、测试）、`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`、`agent/webui/e2e/lessonMockScript.mjs`（为编辑器旅程种入答题轨片段与谱面桥路由）。不碰 `lesson/steps.tsx`、`LessonPanel`、`LessonConversation`、Go。

## 自动门（`agent/webui` 下，全 exit 0）

- `npm run test`；`npm run build`；四条 conversation e2e（18781–18784）；`E2E_MOCK_PORT=18785 node e2e/lesson-journey.e2e.mjs`。
- 新增（先红后绿，留日志）：
  - 推导：空模型 + 最小总 tick 32 → 两小节；全休止事件；入参缺席时结果与基线逐项相等。
  - 渲染：九小节 → 三行（4 / 4 / 1）；各 Stave 范围互不重叠；格点数符合预期。
  - 面板：内核装载 8 拍空片段后 `data-score-measure-count="2"`。
  - e2e：种入 8 拍空片段 → 第二小节可见；在第二小节中部点击落音，音符落在第二小节内。
- e2e 端口只用 18780–18799。

## 停止条件

需要改 Go / 引擎 / 判分；VexFlow 不支持所需布局（GhostNote 对齐、相邻 Stave）且无等价做法；既有断言需要弱化。停下时把证据（文件:行号 + 最小复现）写进工件目录并回报。

## 领取（2026-11-29 晚窗，lead 代登记）

- owner=`scoreedit553`（新线；免费车道 freeflash；PC；ZCode 主管会话派发）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`；基线 main `a39b5df6a`（领取时工作树干净）。与 [554](2026-11-29-554-SCORE-ENTRY-CARET-1.md) 同线连续做，各自一个 commit。**零栈**：无启栈权；e2e 端口只用 18780–18799。

## 回执（执行侧 scoreedit553，2026-11-29；步骤账 `coord/runs/553-554-SCORE-EDITOR/PROGRESS.md` S1–S19）

- commit `89c34fa65`（17 文件，+1198 / −78）：`DERIVATION_RULES.md`（R2 休止填充表增 R2-W 行、§4 增 `wholeMeasure` 与最小总 tick 入参说明）、`derive.ts`（`DeriveOptions.minTotalTicks`、补整小节、R2-W 全休止）、`render.ts`（多小节一行、全休止 `wr`、GhostNote 位置点、拍线与小节序号、`staveAt` 命中）、`edit.ts`（改时值越界导出）、`ScoreWorkbenchPanel.tsx`（传最小总 tick、`data-score-measure-count`、落音 / 拖动 / 改时值越界拒绝）；新增三份测试（`derive.minTotalTicks`、`render.canvas`、`ScoreWorkbenchPanel.canvas`），三份既有测试按新规则更新；e2e 桩与 practice e2e 加 F 段断言。
- VexFlow 5.0.0 核实：`GhostNote` 可用，第二声部 8 × 16 分 GhostNote 与真实声部经 Formatter 对齐；`wr` 可渲染；相邻 Stave 共用小节线。
- 过程修正三处：GhostNote 的 x 在 format 之后取；`format(voices, width, { stave })` 统一坐标系；缺省渲染宽度 340 → 720（多小节一行时每 Stave 需要宽度；只读卡显式传宽，不受影响；面板回退宽度同步 720）。
- e2e 桩：`mockAgentServer.mjs` 加两个可选委托钩子（`uiState()` / `invokeTool()`，缺席时零变化）；`lessonMockScript.mjs` 加 `lessonPracticeUiState`（答题一 8 拍空片段）与 practice 场景的谱面桥四工具脚本。
- 执行侧门禁：vitest 114 文件 / 1308 测、build、五条 e2e（18781–18785）全 0；红日志 20 条失败断言摘要（`red553-evidence.log`）。
- **环境中断**：执行者在 554 中途因免费车道额度用尽被中断；553 已在断点前提交。

## 验收（lead，2026-11-29 晚窗）

- **零栈腿 PASS，合入 main `0e27c9157`。** 主管在独立的只读检出（`89c34fa65`）复核：vitest 114 文件 / 1308 测、build 全 0（`coord/runs/2026-11-29-gate/verify553_gate.log`）。抽审：记谱规则先行（R2-W 写进 `DERIVATION_RULES.md` 再改代码）；被改的旧断言都是按新规则更新（空小节变单一全休止、多小节一行后的行数 / 谱号数 / 按 (x, y) 定位），不是弱化；缺省宽度变更只影响无宽度调用方。
- e2e 以执行侧一轮为证，主管的 e2e 复跑并入下一手测里程碑前的 main 全门禁。
- **未做**：真栈 / CDP 截图留手测窗。卡归档 done。
