# 581 SCORE-FOCUS-MODE-1：谱面「放大 / 聚焦」浮层 + 对话栏分隔条

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-12-01 早窗
- 派发确认：用户 12-01 凌晨手测后讨论——原话「我还想要的是对窗口的自由拉伸，或者做成 Zcode 现在用的这种……右上角带有可以导出，可以扩大焦点化到前面的这种效果……可以解决未来可能遇到的谱面过大在对话窗内看不全的问题」；lead 拆成 A（放大 / 聚焦）+ B1（分隔条）+ C（导出），用户答复「A + B1 可以」。C 展后再议。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P1 / 578、579（宽度与行数自适应，已合入）、577、565 返修三。与 [580](2026-12-01-580-SCORE-SPLIT-UX-1.md) 同线，排在其后。

## 目标

### A. 放大 / 聚焦

1. 实践步的编辑器卡片右上角加一个「放大」图标按钮。点击后编辑器进入**覆盖整个应用窗口的浮层**（对话流与侧栏被盖住），浮层右上角有「关闭」（并支持 `Esc`）。关闭后回到对话流里原来的滚动位置。
2. **同一个编辑器实例搬家**（用 portal 等方式，不重新挂载）：未写入的修改、选中、撤销栈、时值选择都保留；在浮层里落的音，关闭后还在缓冲里，可以照常「写入内核」。
3. 浮层里谱面宽度跟随浮层宽度；578 的 1200px 上限在浮层里放宽（另设一个常量，默认不设上限或 1800px，以实测为准），579 的每行小节数自适应照常生效。
4. 悬停虚影、落点参考线、右键拆音、键盘（回车 / 空格 / `Ctrl+Z`）在浮层里行为不变；焦点进入浮层时落在编辑器根上。
5. 浮层打开与关闭不得改动任何工程或课程状态。

### B1. 分隔条

6. 左侧「对话流」侧栏与主区域之间加一条可拖动的分隔条：拖动改变侧栏宽度，主区域（含谱面）随之变宽变窄，谱面实时重排（578 / 579 已具备）。拖动分隔条不得触发谱面落音；分隔条有键盘可达的等价操作（例如左右方向键微调）。现有「收起 / 展开」按钮保持。
7. 侧栏宽度记在本地（同一台机器下次打开保持），有最小 / 最大宽度限制。

## 不在本卡

导出（图片 / MIDI）展后再议；浮层本身拖大小（B2）不做；对话文字的阅读宽度不变。

## 文件域

`agent/webui/src/lesson/{steps.tsx, LessonPanel.tsx, lesson.css}`（编辑器卡片的「放大」按钮与浮层容器）；`agent/webui/src/scoreworkbench/{ScoreWorkbenchPanel.tsx, scoreworkbench.css}`（portal 搬家、浮层宽度上限）；主布局里侧栏与分隔条所在的组件与样式（先勘察定位，把文件名写进回执）；`agent/webui/e2e/lesson-conversation-layout.e2e.mjs` 与 `e2e/lesson-conversation-practice.e2e.mjs`。不碰 `render.ts` 的位置点公式、Go、乐局文档。

## 自动门

- 先红后绿，留日志：
  - 浮层：点「放大」→ 浮层覆盖窗口；在浮层里落 3 个音（不写入）→ 关闭 → 缓冲里仍是 3 个音、撤销栈仍可撤销；浮层里谱面宽度 > 1200px（宽视口下）；`Esc` 关闭。
  - 分隔条：拖动后主区域宽度变化、谱面宽度随之变化且无横向滚动条、`data-score-tick-rows` 随之变化；拖动过程中音符数不变。
  - 浮层里悬停：虚影中心与实际符头字形中心 ≤ 2px。
- `npm run test`；`npm run build`；五条乐局 e2e（18781–18785）与 layout e2e（18796）全部 exit 0。既有断言不得弱化。
- **真栈验收（lead）**：放大 → 落音 → 关闭 → 音还在且能写入；拖分隔条谱面跟着变；浮层里虚影 5 次 ≤ 2px。

## 领取（2026-12-01 早窗，lead 代登记）

- owner=`scoreedit553`（付费 flash-worker）。worktree `D:/Vit_DAW_wt_scoreedit`；分支 `pc-553-554-score-canvas-entry`（快进到 main 最新）。零栈；e2e 只用 18781–18785，layout e2e 18796。

## 回执（2026-12-01 18:47，执行侧自验）

- commit `64c7bf27a`（基线 `aed0b0e32`）；10 files，+1336 / −20；提交后工作树仅历史未跟踪 `coord/runs/*`。
- A 浮层：`steps.tsx` +108 / `lesson.css` +84——实践编辑器卡片右上「放大」→ 覆盖应用窗口（`position:fixed` 原地搬家；portal 会重挂丢状态，取等价方案）；「关闭」+ Esc、焦点落编辑器根、Spacer 保位 + 滚动位置还原；`ScoreWorkbenchPanel.tsx` +40：`SCORE_FOCUS_MAX_RENDER_WIDTH=1800`、`maxRenderWidth` 参数与 CSS 同源（流内仍 1200）。
- B1 分隔条：`EntryShell.tsx` +129 / `entryShell.css` +54；`[data-entry-rail-resizer]` 拖动 + ←/→（Shift 大步、Home/End 边界）、220–560 本地记忆、现有收起/展开保留；卡片壳与分隔条横向零占位。
- 测试：`entryShell.test.tsx`(173) / `steps.focus.test.tsx`(337) / `ScoreWorkbenchPanel.maxwidth.test.tsx`(102)；practice e2e L9 +222、layout e2e +107；先红日志 `red-unit-baseline.log`。vitest 135 文件 / 1473 测、build、五条 e2e + layout e2e 全 0。
- 关键发现（既有断言零改动）：B1 首轮 `579@900 每行≥2小节` 失败——阈值恰卡 stage 510px，被卡片 16px + 分隔条 6px 顶翻；改零占位后既有断言一字未改仍过。
- 已知边界：fixed 包含块依赖祖先无 transform（对话流入场 420ms 瞬时除外）；浮层里 Ctrl+Z 需焦点在编辑器内（关闭后焦点回「放大」按钮）。

## 验收（lead，2026-12-01 19:0x）**PASS**

- **零栈门禁**（lead 复跑两次）：第一次 `581-lead` vitest 1473 / build / 前四条 e2e 全 0，**journey e2e 一次超时**（等 `[data-lesson-snapshot-item='snap-3']` 60s；574 既有不稳定性第 3 次出现，与 581 文件域无关）；隔离复跑 PASS、整包复跑 `581-lead-r2` **全 0 PASS**、layout e2e 18796 PASS。原始日志留存（`coord/runs/2026-11-30-gate/581-lead.e2e_lesson-journey.log`）。
- **diff 复核**：10 文件，只动 webui。浮层用同实例 `position:fixed` 而非 portal（符合卡面「不重新挂载」），Spacer + 滚动还原；分隔条宽度只是 CSS 变量、不引入第二状态源；578 的 1200 上限在流内不变（e2e L9 断言 `data-score-max-render-width=1200` 且流内宽度 ≤1202）。
- **真栈**（产品入口 = main `198ee9e91`，agent sha256 `9F1661F2…` 18:54；手测包 A 副本）：`focus-581-check.cjs` **15 过 / 0 败**——
  - 分隔条：拖动 544→560（上限夹逼）主区 788→772、谱面 663→647、tick rows 变化、音符数 3→3、无横向滚动条；键盘 ← 16px；`vit_entry_rail_width` 已写入；
  - 浮层：覆盖 1332×721（`elementFromPoint(6,6)` 命中浮层、侧栏被盖住）「关闭」在场；浮层谱面 **1282 > 1200**；焦点落编辑器根；浮层内虚影对真实符头 **0.19px**（tick 12）；
  - 关闭：缓冲 3 音保留、滚动 6769.143→6769.143、Ctrl+Z→2、重做→3、Esc 关闭、关闭后 `[data-score-apply]` → 确认 → **apply-state=saved**。
- **合入**：`198ee9e91`（merge commit），产品入口已刷新到该 commit。
- **栈**：teardown 进程全零、六端口空闲；recents / Workspace 两 XML 与 `coord/runs/HANDTEST-20261201/lead-581/before/` 逐字节一致。
- **遗留**：574（journey e2e 不稳定）本次为第 3 次出现，**建议升 P1**：只在整包首跑出现、隔离与复跑不出现；下一次出现即按其卡面取证并修。

