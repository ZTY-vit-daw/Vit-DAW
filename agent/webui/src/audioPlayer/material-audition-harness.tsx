/*
 * 523 MAT-AUD-GALLERY-FIX-1（518 LESSON-AUDITION-WIDGET-1 线续任）：材料试听
 * e2e 装置页（dev-only，不进 build inputs）。形态沿 508 emphasis-harness 先例：
 * vite dev 直接按路径伺服；vite build 只含 index/gallery 两入口，本页不进产物。
 *
 * 装置内容：good/broken 两态宿主真实挂载生产组件本体 MaterialAudition（518
 * worktree 未提交 gallery 面的挂载形状原样搬运——本页只做装置落库，不重复走
 * gallery surface 方案，避免装置页进 build inputs）。端点消费走 vite /agent
 * 代理，mock = e2e/mockAgentServer.mjs scenario="material-audition"（518 场景
 * 现有形状，场景文件零改动）；下方两条材料路径必须与该文件
 * MATERIAL_AUDITION_GOOD_PATH / MATERIAL_AUDITION_BROKEN_PATH 逐字对齐。
 *
 * e2e（material-audition-journey）打开本页后按 data 层断言：双样例挂载可见、
 * 区间披露直显、自动停收敛、接管披露、坏文件 fail-honest 直显。
 */

import { createElement } from "react";
import { createRoot } from "react-dom/client";
import { MaterialAudition } from "./MaterialAudition";

// e2e mock 脚本面材料路径（与 mockAgentServer.mjs 常量逐字对齐；勿改）。
const MOCK_GOOD_PATH = "D:/e2e-mock/materials/theme.wav";
const MOCK_BROKEN_PATH = "D:/e2e-mock/materials/broken.wav";

const host = document.getElementById("material-audition-harness-root");
if (host) {
  createRoot(host).render(
    createElement(
      "section",
      { "data-material-audition-harness": "true" },
      createElement(
        "div",
        { "data-material-audition-sample": "good" },
        createElement("h2", null, "正常样例（声明区间 0–99s：越界由内核裁剪并披露 clipped/effective）"),
        createElement(MaterialAudition, {
          title: "示范旋律.wav",
          audioFilePath: MOCK_GOOD_PATH,
          materialID: "theme",
          startSeconds: 0,
          durationSeconds: 99
        })
      ),
      createElement(
        "div",
        { "data-material-audition-sample": "broken" },
        createElement("h2", null, "坏文件样例（candidate_audio_unreadable：原因码直显，不静默）"),
        createElement(MaterialAudition, {
          title: "坏文件.wav",
          audioFilePath: MOCK_BROKEN_PATH,
          materialID: "broken"
        })
      )
    )
  );
}
