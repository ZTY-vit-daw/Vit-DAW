/*
 * 508 SCORE-HIGHLIGHT-1 e2e 装置页（dev-only，不进 build inputs）。
 * 形态同 gallery.html 多页先例：vite dev 直接按路径伺服；vite build 只含
 * index/gallery 两入口，本页不进产物。
 *
 * 装置内容：固定模型 + 固定高亮音集合驱动 ScoreWorkbenchPanel 的 emphasis 图层
 * （本地模式面板，无内核桥=零栈；不轮询 /agent）。e2e（score-highlight-journey）
 * 打开本页后按 data 层断言高亮数与位置。
 */

import { createElement } from "react";
import { createRoot } from "react-dom/client";
import { ScoreWorkbenchPanel } from "./ScoreWorkbenchPanel";
import type { ScoreModel } from "./model";
import type { EmphasisTarget } from "./render";

// 2/4 三小节固定模型（与单测 fixture 同族，含跨小节延音符号 h5）。
const model: ScoreModel = {
  timeSignature: { numerator: 2, denominator: 4 },
  notes: [
    { id: "h1", pitch: 72, startBeats: 0, lengthBeats: 0.75 },
    { id: "h2", pitch: 67, startBeats: 0.75, lengthBeats: 0.25 },
    { id: "h3", pitch: 71, startBeats: 1.5, lengthBeats: 0.5 },
    { id: "h4", pitch: 76, startBeats: 2.5, lengthBeats: 1.0 },
    { id: "h5", pitch: 79, startBeats: 3.5, lengthBeats: 1.0 },
    { id: "h6", pitch: 74, startBeats: 4.5, lengthBeats: 0.5 }
  ]
};

// 固定高亮音集合（题库高亮数据替身；定位=pitch+onset，见 render.ts）：
// h2（0.75 拍 G4）、h4（2.5 拍 E5）、h6（4.5 拍 D5）→ 期望 3 锚点。
const emphasis: EmphasisTarget[] = [
  { pitch: 67, startBeats: 0.75 },
  { pitch: 76, startBeats: 2.5 },
  { pitch: 74, startBeats: 4.5 }
];

const host = document.getElementById("score-harness-root");
if (host) {
  createRoot(host).render(
    createElement(
      "section",
      { "data-score-emphasis-harness": "true" },
      createElement(ScoreWorkbenchPanel, { initialModel: model, emphasis })
    )
  );
}
