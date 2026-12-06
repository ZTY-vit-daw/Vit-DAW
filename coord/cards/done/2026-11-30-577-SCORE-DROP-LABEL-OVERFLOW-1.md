# 577 SCORE-DROP-LABEL-OVERFLOW-1：悬停参考线的标签靠右时伸出容器，谱面出横向滚动条

- 发卡：GLM 主管决策流（ZCode PC）/ 2026-11-30 晚窗（用户第二轮手测回执第 1 点，附截图）
- 派发确认：用户原话「我发现怎么小节看不清。窗口超了。」「就像这样，窗口有些不合适。」；lead 读截图定位。
- 验收负责人：lead；用户手测。
- 优先级 / 依赖：P1 / 565（已合入）。与 575、576 同线，排在它们之后。

## 现象（用户截图，产品入口 main `6d78ad58e`）

鼠标悬停在第二小节靠右的位置时，落点参考线的标签「第 2 小节第 4 拍」排在竖线右侧，伸出谱面容器右缘约 14px：标签被截掉半截，`.score-stage` 出现横向滚动条。谱面本身没有变宽。

同一条回执里的另外两件事不在本卡：每小节最后一格的音符头压在小节线上、把小节线盖住 → [576](2026-11-30-576-SCORE-LAST-SLOT-BARLINE-1.md)；「每行一小节、排得稀」是 553 的布局取舍，候用户决定是否改为两小节一行。

## 目标

1. 参考线标签始终完整显示在谱面容器内：标签靠右缘放不下时翻到竖线左侧，或夹在容器边界内；靠上 / 靠下同理，不得被裁。
2. 悬停在任何位置（含每小节最后一格、第一格）时，`.score-stage` 都不出现横向滚动条（`scrollWidth ≤ clientWidth`）。
3. 光标线、虚影、拖动预览等绝对定位元素同样不得伸出容器。

## 文件域

`agent/webui/src/scoreworkbench/{ScoreWorkbenchPanel.tsx, scoreworkbench.css}` 及测试；`agent/webui/e2e/lesson-conversation-practice.e2e.mjs`。

## 自动门

- 先红后绿，留日志：悬停在每小节最后一格 → 标签的 boundingBox 完全在 `.score-stage` 内；`.score-stage.scrollWidth ≤ clientWidth`；第一格同理。
- `agent/webui` 下全部 exit 0：`npm run test`；`npm run build`；五条 e2e（18781–18785）。
- 真栈验收（lead）：悬停最后一格，无横向滚动条、标签完整。

## 领取

- 未领取。owner=`scoreedit553`，排在 575、576 之后。

## 回执与验收（2026-12-01 00:2x）

- 执行回执（scoreedit553）：commit `b7856e39b`。去掉 `.score-drop-label` 的位移变换使布局盒与绘制盒一致；新增 `computeDropLabelLayout` + `useLayoutEffect` 实测标签宽高，靠右放不下翻到参考线左侧，靠左翻右侧，靠顶 / 底夹在容器边界内；光标线、虚影、参考线同样按 `.score-stage` 边界夹逼。先红后绿（单测 2 红；e2e 首格标签顶出容器 10px 的红）。执行侧门禁 vitest 1446 测、build、五条 e2e 全 0。
- **验收（lead）：零栈 PASS 合入 main `afea868f8`**（主管复跑 vitest 132 文件、build、五条 e2e + layout e2e 全 0，`coord/runs/2026-11-30-gate/editor-r5*.log`）；**真栈 PASS**（产品入口 `afea868f8`）：悬停两小节末格，标签「第 3 小节第 4 拍」「第 4 小节第 4 拍」完整在谱面容器内，`.score-stage` `scrollWidth = clientWidth`（`coord/runs/HANDTEST-20261130/round6-adaptive2.log`）。
