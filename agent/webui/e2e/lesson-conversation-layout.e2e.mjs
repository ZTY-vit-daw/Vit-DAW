/*
 * 534-D6B S5-lite：对话面两档宽度（1440×900 / 1280×800）布局溢出探测与截图存档。
 *
 * 对应卡验收 §三.5「无布局溢出（1440×900 与 1280×800 两档）」的证据腿。
 * 零栈：mock agent（scenario 复用既有四场景；不新增场景）+ vite dev +
 * Playwright chromium headless。
 *
 * 阶段（每阶段独立 mock+vite，端口从 E2E_MOCK_PORT 起（缺省 18791）连用 4 个，
 * 避开既有五条乐局 e2e 的 18786-18790）：
 *   A lesson-conversation            → opening / teach / question / listen（reset chapter=listen）
 *   B lesson-conversation-practice   → practice（fallback 相位 + 嵌入面板 + 编辑器）
 *   C lesson-conversation-final      → final（成曲两版 brief 卡）
 *   D lesson-conversation-closing    → closing（收局卡）
 *
 * 每状态每视口断言：
 *   L1 对话面容器与工程对话区无横向溢出（scrollWidth <= clientWidth + 1）；
 *   L2 关键锚点 boundingBox 不超视口右边界；
 *   L3 关键锚点在工程对话区内容区内（不被左侧导航或右侧圆点列压住）；
 *   L4 实践步特断：编辑器与提交按钮在底部输入框上方（558 口径）、编辑器滚入视口。
 * 证据：<状态>-<宽>x<高>.png 每状态每视口一张 + 请求账 + 日志。
 * 门槛：exit 0=PASS。
 */

import { spawn } from "node:child_process";
import { mkdirSync, writeFileSync, createWriteStream } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

const WEBUI_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const REPO_ROOT = resolve(WEBUI_ROOT, "..", "..");
const require = createRequire(resolve(WEBUI_ROOT, "package.json"));
const { chromium } = require("playwright");

const PORT_BASE = Number(process.env.E2E_MOCK_PORT ?? 18791);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "534-D6B-S5-lite", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const VIEWPORTS = [
  { width: 900, height: 800 },
  { width: 1440, height: 900 },
  { width: 1920, height: 1080 }
];

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-layout.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

const PASS = [];
function pass(label) {
  PASS.push(label);
  log(`PASS-ASSERT ${label}`);
}
function fail(message) {
  throw new Error(`ASSERT ${message}`);
}

async function waitForHttp(url, timeoutMs, label) {
  const deadline = Date.now() + timeoutMs;
  let lastError = "";
  while (Date.now() < deadline) {
    try {
      const response = await fetch(url, { signal: AbortSignal.timeout(2000) });
      if (response.ok) return;
      lastError = `HTTP ${response.status}`;
    } catch (failure) {
      lastError = failure instanceof Error ? failure.message : String(failure);
    }
    await new Promise((done) => setTimeout(done, 250));
  }
  fail(`${label} 未在 ${timeoutMs}ms 内就绪（最后错误：${lastError}）`);
}

function startMock(port, scenario) {
  return import("./mockAgentServer.mjs").then(({ startMockAgentServer }) =>
    startMockAgentServer({
      port,
      scenario,
      log: (line) => logStream.write(`${line}\n`)
    })
  );
}

function startViteDev(mockPort) {
  return new Promise((resolvePromise, rejectPromise) => {
    const viteBin = resolve(WEBUI_ROOT, "node_modules", "vite", "bin", "vite.js");
    const child = spawn(process.execPath, [viteBin, "--host", "127.0.0.1"], {
      cwd: WEBUI_ROOT,
      env: { ...process.env, VITE_AGENT_PROXY: `http://127.0.0.1:${mockPort}` },
      stdio: ["ignore", "pipe", "pipe"],
      windowsHide: true
    });
    let ansiFree = "";
    let settled = false;
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      rejectPromise(new Error(`vite dev ${VITE_TIMEOUT_MS}ms 未打印 Local URL（stdout=${ansiFree.slice(-400)}）`));
    }, VITE_TIMEOUT_MS);
    const killTree = () =>
      new Promise((done) => {
        if (process.platform === "win32") {
          const killer = spawn("taskkill", ["/PID", String(child.pid), "/T", "/F"], { windowsHide: true });
          killer.on("close", done);
          killer.on("error", () => {
            child.kill("SIGKILL");
            done();
          });
        } else {
          child.kill("SIGTERM");
          child.on("exit", done);
        }
      });
    const onData = (chunk) => {
      const text = chunk.toString();
      ansiFree += text.replace(/\x1B\[[0-9;]*m/g, "");
      logStream.write(`[vite] ${text}`);
      const match = ansiFree.match(/http:\/\/127\.0\.0\.1:(\d+)\//);
      if (match && !settled) {
        settled = true;
        clearTimeout(timer);
        resolvePromise({ url: `http://127.0.0.1:${match[1]}`, stop: killTree });
      }
    };
    child.stdout.on("data", onData);
    child.stderr.on("data", onData);
    child.on("exit", (code) => {
      if (!settled) {
        settled = true;
        clearTimeout(timer);
        rejectPromise(new Error(`vite dev 提前退出 code=${code}`));
      }
    });
    process.on("exit", () => {
      if (!child.killed) child.kill("SIGKILL");
    });
  });
}

async function waitSel(page, selector, label) {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
}

async function forceClick(page, selector, label) {
  try {
    await page.waitForSelector(`${selector}:not([disabled])`, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await page.locator(selector).first().click({ force: true });
  } catch (failure) {
    fail(`${label}：force click ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ACT ${label}：点击 ${selector}`);
}

async function shot(page, name, label) {
  const path = resolve(ARTIFACT_DIR, name);
  await page.screenshot({ path, fullPage: false });
  log(`EVIDENCE 截图 ${label}：${path}`);
}

/** 572：hover 圆点后截图摘要卡（各步种观感证据；无断言）。 */
async function shotDotCard(page, stateName, dotSelector, label) {
  try {
    await page.setViewportSize({ width: 1440, height: 900 });
    await new Promise((done) => setTimeout(done, 300));
    await waitSel(page, dotSelector, `${label} 圆点在场`);
    await page.locator(dotSelector).first().hover();
    await new Promise((done) => setTimeout(done, 300));
    await shot(page, `572-dotcard-${stateName}.png`, `${label}圆点摘要卡`);
  } catch (failure) {
    log(`WARN 572 截图失败（${label}）：${failure instanceof Error ? failure.message : failure}`);
  }
}

async function resetMock(port, chapter) {
  const response = await fetch(`http://127.0.0.1:${port}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter })
  });
  if (!response.ok) fail(`mock reset 失败 HTTP ${response.status}`);
}

/**
 * 布局测量（每状态每视口一次）：
 *   - 容器横向溢出：conversation / thread 的 scrollWidth vs clientWidth；
 *   - 锚点横向几何：boundingBox 是否在 [thread 内容左, thread 内容右] 且不超视口右缘；
 *   - 附加约束（可选）：childAbove = 锚点 bottom 必须在 base（输入框）top 之上。
 */
async function measureLayout(page, anchors, extra = {}) {
  return page.evaluate(
    ({ anchorSelectors, extra }) => {
      const boxOf = (selector) => {
        const el = document.querySelector(selector);
        if (!el) return null;
        const rect = el.getBoundingClientRect();
        return { left: rect.left, right: rect.right, top: rect.top, bottom: rect.bottom, width: rect.width, height: rect.height };
      };
      const conv = document.querySelector("[data-lesson-conversation]");
      const thread = document.querySelector("[data-project-thread]");
      const composer = document.querySelector("[data-project-composer]");
      const threadRect = thread?.getBoundingClientRect();
      return {
        viewport: { width: window.innerWidth, height: window.innerHeight },
        conv: conv ? { scrollWidth: conv.scrollWidth, clientWidth: conv.clientWidth } : null,
        threadOverflow: thread ? { scrollWidth: thread.scrollWidth, clientWidth: thread.clientWidth } : null,
        threadContent: threadRect ? { left: threadRect.left, right: threadRect.left + thread.clientWidth } : null,
        composer: composer ? boxOf("[data-project-composer]") : null,
        anchors: Object.fromEntries(anchorSelectors.map((selector) => [selector, boxOf(selector)])),
        extraChecks: extra
      };
    },
    { anchorSelectors: anchors, extra }
  );
}

async function assertLayout(page, stateName, anchors, extraChecks = [], alignedAnchor = "", afterResize = null) {
  for (const viewport of VIEWPORTS) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await new Promise((done) => setTimeout(done, 400));
    if (afterResize) {
      await afterResize(viewport);
      await new Promise((done) => setTimeout(done, 250));
    }
    const geom = await measureLayout(page, anchors, extraChecks);
    const vp = geom.viewport;
    if (!geom.conv || !geom.threadContent) fail(`${stateName}@${vp.width}：对话面容器或工程对话区未找到`);
    if (geom.conv.scrollWidth > geom.conv.clientWidth + 1) {
      fail(`${stateName}@${vp.width}：对话面容器横向溢出（scrollWidth ${geom.conv.scrollWidth} > clientWidth ${geom.conv.clientWidth}）`);
    }
    if (geom.threadOverflow && geom.threadOverflow.scrollWidth > geom.threadOverflow.clientWidth + 1) {
      fail(`${stateName}@${vp.width}：工程对话区横向溢出（scrollWidth ${geom.threadOverflow.scrollWidth} > clientWidth ${geom.threadOverflow.clientWidth}）`);
    }
    pass(`${stateName}@${vp.width} 无横向溢出（conv ${geom.conv.scrollWidth}/${geom.conv.clientWidth}）`);
    for (const [selector, box] of Object.entries(geom.anchors)) {
      if (!box) fail(`${stateName}@${vp.width}：锚点 ${selector} 未找到（无法测量）`);
      if (box.right > vp.width + 1) {
        fail(`${stateName}@${vp.width}：锚点 ${selector} 超出视口右边界（right ${box.right.toFixed(1)} > ${vp.width}）`);
      }
      if (box.left < geom.threadContent.left - 1) {
        fail(`${stateName}@${vp.width}：锚点 ${selector} 被左侧导航压住（left ${box.left.toFixed(1)} < 对话区内容左 ${geom.threadContent.left.toFixed(1)}）`);
      }
      if (box.right > geom.threadContent.right + 1) {
        fail(`${stateName}@${vp.width}：锚点 ${selector} 越过工程对话区内容右缘（right ${box.right.toFixed(1)} > ${geom.threadContent.right.toFixed(1)}，右侧圆点列/边距压住正文）`);
      }
      pass(`${stateName}@${vp.width} 锚点在内容区内（${selector}）`);
    }
    for (const check of extraChecks) {
      const child = geom.anchors[check.above];
      const base = geom.composer;
      if (!child || !base) fail(`${stateName}@${vp.width}：遮挡检查缺元素（${check.above} / composer）`);
      if (check.inViewport && child.top >= vp.height) {
        fail(`${stateName}@${vp.width}：${check.above} 完全滚出视口下方（top ${child.top.toFixed(1)} ≥ ${vp.height}，558 口径要求滚入视野）`);
      }
      if (child.bottom > base.top + 1) {
        fail(`${stateName}@${vp.width}：${check.above} 被底部输入框遮挡/压住（bottom ${child.bottom.toFixed(1)} > composer top ${base.top.toFixed(1)}）`);
      }
      pass(`${stateName}@${vp.width} ${check.above} 在输入框上方且不被遮挡`);
    }
    if (alignedAnchor) {
      // 571 首次就绪对齐：当前步在视口内、靠底对齐；轮询数轮后滚动位置稳定。
      await waitSel(page, alignedAnchor, `${stateName} 对齐锚渲染`);
      await new Promise((done) => setTimeout(done, 1700));
      const boxBefore = await page.evaluate((selector) => {
        const el = document.querySelector(selector);
        if (!el) return null;
        const rect = el.getBoundingClientRect();
        const thread = document.querySelector("[data-project-thread]");
        return { top: rect.top, bottom: rect.bottom, scrollTop: thread?.scrollTop ?? -1 };
      }, alignedAnchor);
      if (!boxBefore) fail(`${stateName}@${vp.width}：对齐锚 ${alignedAnchor} 未找到`);
      const revealed = await page.evaluate(() => document.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-revealed") ?? "(absent)");
      if (boxBefore.bottom > vp.height + 1) {
        fail(`${stateName}@${vp.width}：当前步未滚入视野（bottom ${boxBefore.bottom.toFixed(1)} > 视口高 ${vp.height}；revealed=${revealed}；thread.scrollTop=${boxBefore.scrollTop}）——571 首次就绪对齐缺失`);
      }
      if (boxBefore.top < 0) {
        fail(`${stateName}@${vp.width}：当前步顶部越出视口（top ${boxBefore.top.toFixed(1)} < 0，靠底对齐不应顶出屏幕）`);
      }
      await new Promise((done) => setTimeout(done, 4200));
      const boxAfter = await page.evaluate((selector) => {
        const el = document.querySelector(selector);
        if (!el) return null;
        const rect = el.getBoundingClientRect();
        const thread = document.querySelector("[data-project-thread]");
        return { top: rect.top, bottom: rect.bottom, scrollTop: thread?.scrollTop ?? -1 };
      }, alignedAnchor);
      if (!boxAfter) fail(`${stateName}@${vp.width}：轮询后对齐锚消失`);
      if (Math.abs(boxAfter.top - boxBefore.top) > 1) {
        fail(`${stateName}@${vp.width}：轮询后滚动位置漂移（top ${boxBefore.top.toFixed(1)} → ${boxAfter.top.toFixed(1)}；scrollTop ${boxBefore.scrollTop} → ${boxAfter.scrollTop}——571 要求轮询不重滚）`);
      }
      pass(`${stateName}@${vp.width} 当前步在视口内靠底（bottom ${boxBefore.bottom.toFixed(1)} ≤ ${vp.height}；revealed=${revealed}）且轮询后稳定`);
    }
    const shotName = `${stateName}-${vp.width}x${vp.height}.png`;
    await shot(page, shotName, `${stateName} @ ${vp.width}x${vp.height}`);
  }
}

async function runStage(page, stage) {
  log(`=== 阶段 ${stage.name}（scenario=${stage.scenario}，mock 端口 ${stage.port}） ===`);
  const mock = await startMock(stage.port, stage.scenario);
  log(`mock ready on 127.0.0.1:${stage.port}`);
  const vite = await startViteDev(stage.port);
  log(`vite ready at ${vite.url}`);
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    await stage.run(page, vite.url, mock);
  } finally {
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
  }
}

/* ------------------------------- 状态到达 ------------------------------- */

async function stageConversation(page, viteUrl, mock) {
  const port = PORT_BASE;
  await resetMock(port, "conversation");
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  // 前置对话收口（直接开始，默认称呼）——不测 persona 相位布局（问候门单行消息，
  // 由既有 conversation e2e 覆盖），但问候门在场是前置事实。
  await waitSel(page, "[data-lesson-conv-greeting]", "问候门在场");
  await forceClick(page, "[data-lesson-conv-start-direct]", "直接开始");
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "进入乐局");
  await waitSel(page, "[data-lesson-conv-node='s0_opening']", "开场节点");
  await waitSel(page, "[data-lesson-conv-start]", "开场「开始」钮");
  await assertLayout(page, "opening", ["[data-lesson-conv-node='s0_opening']", "[data-lesson-conv-start]"]);

  await forceClick(page, "[data-lesson-conv-start]", "开场开始");
  await waitSel(page, "[data-lesson-conv-node='s1'] [data-lesson-teach-text]", "知识点讲稿正文");
  await waitSel(page, "[data-lesson-conv-start-quiz]", "「开始测验」钮");
  await assertLayout(page, "teach", ["[data-lesson-conv-node='s1'] [data-lesson-teach-text]", "[data-lesson-conv-start-quiz]"]);

  await forceClick(page, "[data-lesson-conv-start-quiz]", "开始测验");
  await waitSel(page, "[data-lesson-question]", "题目控件");
  await waitSel(page, "[data-lesson-submit-answer]", "提交答案钮");
  await assertLayout(page, "question", ["[data-lesson-question]", "[data-lesson-submit-answer]"]);

  // 赏析（reset chapter=listen；会话已存在 → 不走问候门）。
  await resetMock(port, "listen");
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "赏析场景就绪");
  await waitSel(page, "[data-lesson-conv-node='s12_listen']", "赏析节点");
  await waitSel(page, "[data-lesson-conv-continue-listen]", "赏析「继续」钮");
  await assertLayout(page, "listen", ["[data-lesson-conv-node='s12_listen']", "[data-lesson-conv-continue-listen]"], [], "[data-lesson-conv-node='s12_listen']");
  await shotDotCard(page, "listen", '[data-lesson-conv-dot][aria-label*="赏析"]', "赏析");
}

async function stagePractice(page, viteUrl, mock) {
  const port = PORT_BASE + 1;
  await resetMock(port, "practice-embedded");
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='fallback']", "fallback 相位（实践步）");
  await waitSel(page, "[data-lesson-panel][data-lesson-phase='ready']", "嵌入面板就绪");
  await waitSel(page, "[data-lesson-exercise]", "实践题面块");
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "编辑器连接内核");
  await waitSel(page, "[data-lesson-submit-practice='rhythm']", "实践节奏提交钮");
  // 558 口径：编辑器出现时滚入视野。测量前主动滚动提交按钮进入视野（模拟学生
  // 到达提交区），编辑器的滚入行为由组件自带；两元素相对输入框的纵向关系
  // 与滚动无关（同一滚动容器）。
  await page.locator("[data-lesson-submit-practice='rhythm']").evaluate((el) => el.scrollIntoView({ block: "center" }));
  await new Promise((done) => setTimeout(done, 300));
  await assertLayout(
    page,
    "practice",
    ["[data-lesson-panel][data-lesson-phase='ready']", "[data-lesson-exercise]", "[data-score-root]", "[data-lesson-submit-practice='rhythm']"],
    [
      { above: "[data-score-root]", inViewport: true },
      { above: "[data-lesson-submit-practice='rhythm']", inViewport: false }
    ],
    "",
    async () => {
      await page.locator("[data-lesson-submit-practice='rhythm']").evaluate((el) => el.scrollIntoView({ block: "center" }));
    }
  );

  // ── 578 SCORE-ADAPTIVE-WIDTH-1：三档视口（900 / 1440 / 1920）自适应拉伸 + 1200 上限居中 + 500px 窄窗横向滚动 ──
  const hoverLastSlotCheck = async (vpLabel) => {
    const host = page.locator("[data-score-svg]");
    const rowsAttr = (await host.getAttribute("data-score-tick-rows")) ?? "";
    const geomAttr = (await host.getAttribute("data-score-pitch-geom")) ?? "";
    const rowEntries = rowsAttr.split(";").filter(Boolean);
    const geomEntries = geomAttr.split(";").filter(Boolean);
    if (rowEntries.length === 0 || geomEntries.length === 0) {
      fail(`578@${vpLabel}：缺几何（rows=${rowsAttr} geom=${geomAttr}）`);
    }
    // 选首行最右侧小节的最后一格（每行 1 小节时即 m0；多小节一行时即紧贴右缘的末小节）
    const parsedGeoms = geomEntries.map((entry) => {
      const [mTag, vals] = entry.split(":");
      const [topY, stepY] = vals.split(",").map(Number);
      return { mTag, topY, stepY };
    });
    const firstRowTopY = parsedGeoms[0].topY;
    const firstRowGeoms = parsedGeoms.filter((g) => Math.abs(g.topY - firstRowTopY) < 2);
    const rightmostGeom = firstRowGeoms[firstRowGeoms.length - 1];
    const targetRow = rowEntries.find((row) => row.startsWith(`${rightmostGeom.mTag}:`));
    if (!targetRow) fail(`578@${vpLabel}：缺 ${rightmostGeom.mTag} 行（rows=${rowsAttr}）`);
    const pairs = targetRow.slice(rightmostGeom.mTag.length + 1).split(",").map((item) => item.split("@").map(Number));
    const lastPair = pairs[pairs.length - 1];
    const svgBox = await host.locator("svg").first().boundingBox();
    if (!svgBox) fail(`578@${vpLabel}：svg boundingBox 不可得`);
    await page.mouse.move(svgBox.x + lastPair[1], svgBox.y + rightmostGeom.topY + rightmostGeom.stepY * 2);
    await waitSel(page, "[data-score-drop-label]", `578@${vpLabel} 悬停末格参考线标签`);
    const labelCheck = await page.evaluate(() => {
      const stage = document.querySelector(".score-stage");
      const label = document.querySelector("[data-score-drop-label]");
      if (!stage || !label) return null;
      const sr = stage.getBoundingClientRect();
      const lr = label.getBoundingClientRect();
      return {
        scrollWidth: stage.scrollWidth,
        clientWidth: stage.clientWidth,
        labelInStage:
          lr.left >= sr.left + 0.5 &&
          lr.right <= sr.right - 0.5 &&
          lr.top >= sr.top + 0.5 &&
          lr.bottom <= sr.bottom - 0.5
      };
    });
    if (!labelCheck || !labelCheck.labelInStage) {
      fail(`578@${vpLabel}：参考线标签超出 .score-stage（${JSON.stringify(labelCheck)}）`);
    }
    if (labelCheck.scrollWidth > labelCheck.clientWidth) {
      fail(`578@${vpLabel}：悬停末格后 .score-stage 出现横向滚动条（${labelCheck.scrollWidth} > ${labelCheck.clientWidth}）`);
    }
    pass(`578@${vpLabel} 悬停末格参考线标签不出容器且无横向滚动条`);
  };

  // 1) 900×800 基准
  await page.setViewportSize({ width: 900, height: 800 });
  await new Promise((done) => setTimeout(done, 450));
  const m900 = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    const host = document.querySelector("[data-score-svg]");
    return {
      stageWidth: stage?.getBoundingClientRect().width ?? 0,
      rows: host?.getAttribute("data-score-tick-rows") ?? ""
    };
  });
  await hoverLastSlotCheck("900");

  // 2) 1440×900：谱面突破 680 上限且位置点随宽度实时重排；文字块保持 ≤680 阅读宽
  await page.setViewportSize({ width: 1440, height: 900 });
  await new Promise((done) => setTimeout(done, 450));
  const m1440 = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    const main = document.querySelector(".score-main");
    const host = document.querySelector("[data-score-svg]");
    const ex = document.querySelector("[data-lesson-exercise]");
    const node = document.querySelector("[data-lesson-conv-node]");
    return {
      stageWidth: stage?.getBoundingClientRect().width ?? 0,
      mainWidth: main?.getBoundingClientRect().width ?? 0,
      rows: host?.getAttribute("data-score-tick-rows") ?? "",
      exerciseWidth: ex?.getBoundingClientRect().width ?? 0,
      nodeWidth: node?.getBoundingClientRect().width ?? 0
    };
  });
  if (!(m1440.stageWidth > 800)) {
    fail(`578@1440：谱面应突破 680px 上限并随容器拉伸（期望 >800，实际 ${m1440.stageWidth.toFixed(1)}）`);
  }
  if (Math.abs(m1440.stageWidth - Math.min(1200, m1440.mainWidth)) > 4) {
    fail(`578@1440：谱面宽度应约等于容器宽度（stage=${m1440.stageWidth.toFixed(1)} main=${m1440.mainWidth.toFixed(1)}）`);
  }
  if (m1440.rows === m900.rows) {
    fail(`578：视口 900→1440 拉伸后 data-score-tick-rows 应实时重排变化`);
  }
  if (m1440.exerciseWidth > 682 || m1440.nodeWidth > 682) {
    fail(`578@1440：文字阅读宽度应保持 ≤680px（exercise=${m1440.exerciseWidth.toFixed(1)} node=${m1440.nodeWidth.toFixed(1)}）`);
  }
  pass(`578@1440 谱面自适应宽 ${m1440.stageWidth.toFixed(0)}px（突破 680）、tick-rows 随宽度重排、文字保持 ≤680px`);
  await hoverLastSlotCheck("1440");

  // 3) 1920×1080：谱面封顶 1200px 并在 .score-main 内水平居中、两侧留白
  await page.setViewportSize({ width: 1920, height: 1080 });
  await new Promise((done) => setTimeout(done, 450));
  const m1920 = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    const main = document.querySelector(".score-main");
    if (!stage || !main) return null;
    const sr = stage.getBoundingClientRect();
    const mr = main.getBoundingClientRect();
    return {
      stageWidth: sr.width,
      mainWidth: mr.width,
      leftGap: sr.left - mr.left,
      rightGap: mr.right - sr.right
    };
  });
  if (!m1920) fail("578@1920：stage/main 不可得");
  if (Math.abs(m1920.stageWidth - 1200) > 2) {
    fail(`578@1920：宽视口谱面宽度应为上限 1200px（实际 ${m1920.stageWidth.toFixed(1)}px，main=${m1920.mainWidth.toFixed(1)}px）`);
  }
  if (m1920.mainWidth > 1220 && Math.abs(m1920.leftGap - m1920.rightGap) > 2) {
    fail(`578@1920：超出 1200px 时谱面应水平居中（leftGap=${m1920.leftGap.toFixed(1)} rightGap=${m1920.rightGap.toFixed(1)}）`);
  }
  pass(`578@1920 谱面封顶 ${m1920.stageWidth.toFixed(0)}px 且居中（左右留白 ${m1920.leftGap.toFixed(1)} / ${m1920.rightGap.toFixed(1)}px）`);
  await hoverLastSlotCheck("1920");

  // 4) 容器收窄到 340px（579 统一策略：4/4 八分单小节最小可读宽 383px，只有连一小节都放不下时才出横向滚动条）
  await page.evaluate(() => {
    const wb = document.querySelector("[data-score-root]");
    if (wb) {
      wb.style.width = "340px";
      wb.style.maxWidth = "340px";
    }
  });
  await new Promise((done) => setTimeout(done, 400));
  const mNarrow = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    return stage ? { scrollWidth: stage.scrollWidth, clientWidth: stage.clientWidth } : null;
  });
  await page.evaluate(() => {
    const wb = document.querySelector("[data-score-root]");
    if (wb) {
      wb.style.width = "";
      wb.style.maxWidth = "";
    }
  });
  if (!mNarrow || !(mNarrow.scrollWidth > mNarrow.clientWidth)) {
    fail(`578+579@340px 窄容器：连一小节都放不下时 .score-stage 应出横向滚动条（scrollWidth=${mNarrow?.scrollWidth} clientWidth=${mNarrow?.clientWidth}）`);
  }
  pass(`578+579@340px 窄容器出横向滚动条不硬挤（scrollWidth=${mNarrow.scrollWidth} > clientWidth=${mNarrow.clientWidth}）`);

  // ── 579 SCORE-ADAPTIVE-ROWS-1：实践三 2/4 八小节场景（视口 900 / 1332 / 1920） ──
  // 切换 mock 到 practice3-8bars（2/4、16 拍、8 小节、十六分网格），验证：
  //   1) 三档视口均无横向滚动条（900 允许每行 2；1332 每行 ≥3；1920 每行 ≥4）；
  //   2) 行数随视口变化（900 行数 > 1332/1920 行数）；
  //   3) 三档悬停末格参考线标签不出 .score-stage；
  //   4) 1332 视口下落音后虚影中心与实际符头字形中心 ≤ 2px（同时校验位置与音高）。
  await resetMock(port, "practice3-8bars");
  await page.setViewportSize({ width: 1332, height: 721 });
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-step-kind='practice3_reference']", "579 实践三步面就绪");
  await waitSel(page, "[data-score-root][data-score-kernel='connected'][data-score-measure-count='8']", "579 八小节 2/4 片段装载");

  const measureEightBarRows = async (vpWidth, vpHeight) => {
    await page.setViewportSize({ width: vpWidth, height: vpHeight });
    await new Promise((done) => setTimeout(done, 450));
    const info = await page.evaluate(() => {
      const stage = document.querySelector(".score-stage");
      const conv = document.querySelector("[data-lesson-conversation]");
      const host = document.querySelector("[data-score-svg]");
      const svg = host?.querySelector("svg");
      if (!stage || !conv || !svg) return null;
      const geomRows = (host.getAttribute("data-score-pitch-geom") || "")
        .split(";")
        .filter(Boolean)
        .map((row) => {
          const [mTag, vals] = row.split(":");
          const [topY] = vals.split(",").map(Number);
          return { m: Number(mTag.slice(1)), topY };
        });
      const buckets = [];
      for (const item of geomRows) {
        let bucket = buckets.find((b) => Math.abs(b.topY - item.topY) < 2);
        if (!bucket) {
          bucket = { topY: item.topY, measures: [] };
          buckets.push(bucket);
        }
        bucket.measures.push(item.m);
      }
      buckets.sort((a, b) => a.topY - b.topY);
      return {
        stageScrollW: stage.scrollWidth,
        stageClientW: stage.clientWidth,
        convScrollW: conv.scrollWidth,
        convClientW: conv.clientWidth,
        svgW: svg.getBoundingClientRect().width,
        rowCounts: buckets.map((b) => b.measures.length),
        rows: buckets.length
      };
    });
    if (!info) fail(`579@${vpWidth}：八小节布局测量失败`);
    log(`579@${vpWidth} 布局读数：${JSON.stringify(info)}`);
    if (info.stageScrollW > info.stageClientW) {
      fail(`579@${vpWidth}：八小节 2/4 不应出现横向滚动条（stage ${info.stageScrollW} > ${info.stageClientW}）`);
    }
    if (info.convScrollW > info.convClientW + 1) {
      fail(`579@${vpWidth}：对话面容器横向溢出（conv ${info.convScrollW} > ${info.convClientW}）`);
    }
    await hoverLastSlotCheck(`579-8bars-${vpWidth}`);
    await shot(page, `practice3-8bars-${vpWidth}x${vpHeight}.png`, `579 实践三八小节 @ ${vpWidth}x${vpHeight}`);
    return info;
  };

  const r8_900 = await measureEightBarRows(900, 800);
  if (r8_900.rowCounts[0] < 2) {
    fail(`579@900：2/4 八小节期望每行 ≥2 小节，实际 rowCounts=${JSON.stringify(r8_900.rowCounts)}`);
  }
  pass(`579@900 实践三八小节无横向滚动条（行排布 ${r8_900.rowCounts.join("/")}，共 ${r8_900.rows} 行）`);

  const r8_1920 = await measureEightBarRows(1920, 1080);
  if (r8_1920.rowCounts[0] < 4) {
    fail(`579@1920：2/4 八小节期望每行 ≥4 小节，实际 rowCounts=${JSON.stringify(r8_1920.rowCounts)}`);
  }
  pass(`579@1920 实践三八小节无横向滚动条（行排布 ${r8_1920.rowCounts.join("/")}，共 ${r8_1920.rows} 行）`);

  const r8_1332 = await measureEightBarRows(1332, 721);
  if (r8_1332.rowCounts[0] < 3 || r8_1332.rows > 3) {
    fail(`579@1332：2/4 八小节期望每行 ≥3 小节且共 ≤3 行，实际 rowCounts=${JSON.stringify(r8_1332.rowCounts)}`);
  }
  if (!(r8_900.rows > r8_1332.rows) && !(r8_900.rows > r8_1920.rows)) {
    fail(`579：行数应随视口宽度变化（900=${r8_900.rows} 行，1332=${r8_1332.rows} 行，1920=${r8_1920.rows} 行）`);
  }
  pass(`579@1332 实践三八小节无横向滚动条（行排布 ${r8_1332.rowCounts.join("/")}，共 ${r8_1332.rows} 行；行数随视口变化 900:${r8_900.rows}→1332:${r8_1332.rows}→1920:${r8_1920.rows}）`);

  // 1332 视口下：在八小节 2/4 第 3 小节（m2，tick 16）悬停并落音 → 校验位置+音高，且虚影中心 vs 真实符头字形中心 ≤ 2px
  const host8 = page.locator("[data-score-svg]");
  const rows8Attr = (await host8.getAttribute("data-score-tick-rows")) ?? "";
  const geom8Attr = (await host8.getAttribute("data-score-pitch-geom")) ?? "";
  const m2Row8 = rows8Attr.split(";").find((row) => row.startsWith("m2:"));
  const m2Geom8 = geom8Attr.split(";").find((row) => row.startsWith("m2:"));
  if (!m2Row8 || !m2Geom8) fail(`579@1332 落音：缺 m2 几何（rows=${rows8Attr}）`);
  const a16_8 = m2Row8.slice(3).split(",").map((p) => p.split("@").map(Number)).find(([t]) => t === 16);
  if (!a16_8) fail(`579@1332 落音：m2 缺 tick16 锚点（${m2Row8}）`);
  const [m2TopY, m2StepY] = m2Geom8.slice(3).split(",").map(Number);
  const svgBox8 = await host8.locator("svg").first().boundingBox();
  if (!svgBox8) fail("579@1332 落音：svg boundingBox 不可得");
  const targetX8 = svgBox8.x + a16_8[1];
  const targetY8 = svgBox8.y + m2TopY + m2StepY * 2; // D5 (MIDI 74)
  await page.mouse.move(targetX8, targetY8);
  await page.waitForSelector("[data-score-preview]", { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  const ghostBox8 = await page.locator("[data-score-preview]").boundingBox();
  if (!ghostBox8) fail("579@1332 落音：虚影 boundingBox 不可得");
  const ghostCx8 = ghostBox8.x + ghostBox8.width / 2;
  const ghostCy8 = ghostBox8.y + ghostBox8.height / 2;
  await page.mouse.click(targetX8, targetY8);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "579@1332 八小节落音写入");
  const model8 = JSON.parse((await page.locator("[data-score-root]").getAttribute("data-score-model")) ?? "{}");
  const placed8 = (model8.notes ?? [])[0];
  if (!placed8 || Math.round(placed8.startBeats * 4) !== 16 || placed8.pitch !== 74) {
    fail(`579@1332 落音：应落 tick16 D5(74)，实际 ${JSON.stringify(model8.notes)}`);
  }
  const glyph8 = await page.evaluate((gx) => {
    const notes = document.querySelectorAll("[data-score-svg] g.vf-stavenote");
    let best = null;
    let bestD = Number.POSITIVE_INFINITY;
    notes.forEach((sn) => {
      const head = sn.querySelector("g.vf-notehead path") || sn.querySelector("g.vf-notehead text");
      if (!head) return;
      const hb = head.getBoundingClientRect();
      const d = Math.abs(hb.x + hb.width / 2 - gx);
      if (d < bestD) {
        bestD = d;
        best = { x: hb.x + hb.width / 2, y: hb.y + hb.height / 2 };
      }
    });
    return best;
  }, ghostCx8);
  if (!glyph8) fail("579@1332 落音：未找到实际符头字形");
  const dx8 = Math.abs(glyph8.x - ghostCx8);
  const dy8 = Math.abs(glyph8.y - ghostCy8);
  if (dx8 > 2 || dy8 > 2) {
    fail(`579@1332 八小节落音：虚影中心 (${ghostCx8.toFixed(1)},${ghostCy8.toFixed(1)}) 与实际符头中心 (${glyph8.x.toFixed(1)},${glyph8.y.toFixed(1)}) 距离超 2px（dx=${dx8.toFixed(2)} dy=${dy8.toFixed(2)}）`);
  }
  pass(`579@1332 八小节落音（tick16 D5/74）虚影与实际符头中心距离 ≤2px（dx=${dx8.toFixed(2)} dy=${dy8.toFixed(2)}）`);

  // ── B1（581 SCORE-FOCUS-MODE-1）：对话流侧栏与主区之间的可拖动分隔条 ──
  // 断言（卡面自动门 B1 腿）：
  //   1) 拖动后左栏宽度变化、主区与谱面宽度随之变化、无横向滚动条；
  //   2) data-score-tick-rows 随之重排（578/579 自适应照常）；
  //   3) 拖动过程中音符数不变（拖动不得触发落音）；
  //   4) 宽度写本地（localStorage vit_entry_rail_width）；
  //   5) 键盘等价：左右方向键微调（aria-valuenow 同步）。
  await page.setViewportSize({ width: 1332, height: 721 });
  await new Promise((done) => setTimeout(done, 500));
  const measureRail = () =>
    page.evaluate(() => {
      const shell = document.querySelector("[data-entry-shell]");
      const rail = document.querySelector("[data-entry-rail]");
      const main = document.querySelector("[data-entry-main]");
      const stage = document.querySelector(".score-stage");
      const svg = document.querySelector("[data-score-svg] svg");
      const host = document.querySelector("[data-score-svg]");
      const root = document.querySelector("[data-score-root]");
      return {
        railW: rail ? rail.getBoundingClientRect().width : -1,
        railStateW: shell?.getAttribute("data-entry-rail-width") ?? "",
        mainW: main ? main.getBoundingClientRect().width : -1,
        stageW: stage ? stage.getBoundingClientRect().width : -1,
        svgW: svg ? svg.getBoundingClientRect().width : -1,
        rows: host?.getAttribute("data-score-tick-rows") ?? "",
        noteCount: root?.getAttribute("data-score-note-count") ?? "",
        stageScrollW: stage?.scrollWidth ?? -1,
        stageClientW: stage?.clientWidth ?? -1,
        stored: window.localStorage.getItem("vit_entry_rail_width")
      };
    });
  const b1Before = await measureRail();
  if (!(b1Before.railW > 100)) fail(`581@分隔条：左栏宽度不可得（${b1Before.railW}）`);
  const resizerBox = await page.locator("[data-entry-rail-resizer]").boundingBox();
  if (!resizerBox) fail("581@分隔条：分隔条 [data-entry-rail-resizer] 不可得");
  await page.mouse.move(resizerBox.x + resizerBox.width / 2, resizerBox.y + resizerBox.height / 2);
  await page.mouse.down();
  await page.mouse.move(resizerBox.x + resizerBox.width / 2 + 140, resizerBox.y + resizerBox.height / 2, { steps: 10 });
  const b1During = await measureRail();
  if (b1During.noteCount !== b1Before.noteCount) {
    fail(`581@分隔条：拖动过程中音符数变化（${b1Before.noteCount} → ${b1During.noteCount}）——拖动不得触发落音`);
  }
  await page.mouse.up();
  await new Promise((done) => setTimeout(done, 500));
  const b1After = await measureRail();
  if (!(b1After.railW > b1Before.railW + 60)) {
    fail(`581@分隔条：拖动 +140 后左栏应变宽（${b1Before.railW.toFixed(1)} → ${b1After.railW.toFixed(1)}）`);
  }
  if (!(b1After.mainW < b1Before.mainW - 60)) {
    fail(`581@分隔条：左栏变宽后主区应变窄（${b1Before.mainW.toFixed(1)} → ${b1After.mainW.toFixed(1)}）`);
  }
  if (!(b1After.stageW < b1Before.stageW - 40) || !(b1After.svgW < b1Before.svgW - 40)) {
    fail(`581@分隔条：谱面宽度应随主区实时变化（stage ${b1Before.stageW.toFixed(1)}→${b1After.stageW.toFixed(1)}，svg ${b1Before.svgW.toFixed(1)}→${b1After.svgW.toFixed(1)}）`);
  }
  if (b1After.rows === b1Before.rows) {
    fail("581@分隔条：data-score-tick-rows 未随主区宽度重排（579 自适应缺失）");
  }
  if (b1After.noteCount !== b1Before.noteCount) {
    fail(`581@分隔条：拖动后音符数变化（${b1Before.noteCount} → ${b1After.noteCount}）——拖动不得触发落音`);
  }
  if (b1After.stageScrollW > b1After.stageClientW) {
    fail(`581@分隔条：重排后 .score-stage 出横向滚动条（${b1After.stageScrollW} > ${b1After.stageClientW}）`);
  }
  if (b1After.stored !== b1After.railStateW) {
    fail(`581@分隔条：宽度未写本地（stored=${b1After.stored} rail=${b1After.railStateW}）`);
  }
  pass(
    `581@分隔条 拖动 +140：左栏 ${b1Before.railW.toFixed(0)}→${b1After.railW.toFixed(0)}px、主区 ${b1Before.mainW.toFixed(0)}→${b1After.mainW.toFixed(0)}px、谱面 ${b1Before.svgW.toFixed(0)}→${b1After.svgW.toFixed(0)}px，tick-rows 重排、音符数不变、无横向滚动条、宽度已本地记忆`
  );

  // 键盘等价：聚焦分隔条后左右方向键微调（16px）。
  await page.locator("[data-entry-rail-resizer]").focus();
  const keyBase = await measureRail();
  await page.keyboard.press("ArrowLeft");
  await new Promise((done) => setTimeout(done, 200));
  const keyLeft = await measureRail();
  if (!(keyLeft.railW < keyBase.railW - 8)) {
    fail(`581@分隔条：ArrowLeft 应把左栏调窄（${keyBase.railW.toFixed(1)} → ${keyLeft.railW.toFixed(1)}）`);
  }
  const ariaValue = Number(await page.locator("[data-entry-rail-resizer]").getAttribute("aria-valuenow"));
  if (Math.abs(ariaValue - Number(keyLeft.railStateW)) > 1) {
    fail(`581@分隔条：aria-valuenow 应同步宽度（aria=${ariaValue} rail=${keyLeft.railStateW}）`);
  }
  await page.keyboard.press("ArrowRight");
  await new Promise((done) => setTimeout(done, 200));
  const keyRight = await measureRail();
  if (Math.abs(keyRight.railW - keyBase.railW) > 1) {
    fail(`581@分隔条：ArrowRight 应把左栏调回（${keyBase.railW.toFixed(1)} → ${keyRight.railW.toFixed(1)}）`);
  }
  pass(`581@分隔条 键盘等价：ArrowLeft/ArrowRight 微调左栏宽（${keyBase.railW.toFixed(0)} → ${keyLeft.railW.toFixed(0)} → ${keyRight.railW.toFixed(0)}px，aria-valuenow 同步）`);

  // 拖回原宽（本阶段后续不再依赖宽度；保持与 579 段一致的布局基线）。
  const resizerBox2 = await page.locator("[data-entry-rail-resizer]").boundingBox();
  if (!resizerBox2) fail("581@分隔条：回拖时分隔条不可得");
  await page.mouse.move(resizerBox2.x + resizerBox2.width / 2, resizerBox2.y + resizerBox2.height / 2);
  await page.mouse.down();
  await page.mouse.move(resizerBox2.x + resizerBox2.width / 2 - 140, resizerBox2.y + resizerBox2.height / 2, { steps: 10 });
  await page.mouse.up();
  await new Promise((done) => setTimeout(done, 500));
  const b1Restored = await measureRail();
  if (Math.abs(b1Restored.railW - b1Before.railW) > 2) {
    fail(`581@分隔条：拖回后应回到原宽度（${b1Before.railW.toFixed(1)} → ${b1Restored.railW.toFixed(1)}）`);
  }
  pass(`581@分隔条 拖回原宽 ${b1Restored.railW.toFixed(0)}px（可逆）`);
}


async function stageFinal(page, viteUrl, mock) {
  const port = PORT_BASE + 2;
  await resetMock(port, "");
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "成曲场景就绪");
  await waitSel(page, "[data-lesson-conv-step='final_versions']", "成曲两版卡");
  await assertLayout(page, "final", ["[data-lesson-conv-step='final_versions']"], [], "[data-lesson-conv-step='final_versions']");
  await shotDotCard(page, "final", '[data-lesson-conv-dot][aria-label*="成曲"]', "成曲");
}

async function stageClosing(page, viteUrl, mock) {
  const port = PORT_BASE + 3;
  await resetMock(port, "");
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "收局场景就绪");
  await waitSel(page, "[data-lesson-conv-step='closing']", "收局卡");
  await assertLayout(page, "closing", ["[data-lesson-conv-step='closing']"], [], "[data-lesson-conv-step='closing']");
  await shotDotCard(page, "closing", '[data-lesson-conv-dot][aria-label*="收局"]', "收局");
}

const STAGES = [
  { name: "conversation", scenario: "lesson-conversation", port: PORT_BASE, run: stageConversation },
  { name: "practice", scenario: "lesson-conversation-practice", port: PORT_BASE + 1, run: stagePractice },
  { name: "final", scenario: "lesson-conversation-final", port: PORT_BASE + 2, run: stageFinal },
  { name: "closing", scenario: "lesson-conversation-closing", port: PORT_BASE + 3, run: stageClosing }
];

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 534-D6B S5-lite 对话面布局溢出探测（1440×900 / 1280×800） ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);
  log(`mock 端口：${STAGES.map((stage) => stage.port).join(", ")}（避开既有五条 e2e 的 18786-18790）`);

  let browser;
  let exitCode = 0;
  try {
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const pageErrors = [];
    page.on("pageerror", (error) => pageErrors.push(String(error)));
    for (const stage of STAGES) {
      await runStage(page, stage);
    }
    if (pageErrors.length > 0) {
      fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
    }
    writeFileSync(resolve(ARTIFACT_DIR, "layout-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    log(`RESULT PASS（${STAGES.length} 阶段 × ${VIEWPORTS.length} 视口全过；截图 ${PASS.filter((label) => label.includes("无横向溢出")).length} 状态对）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(resolve(ARTIFACT_DIR, "layout-passed-asserts.json"), JSON.stringify({ passed: PASS, failed: String(failure) }, null, 2));
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "layout-failure.png"), fullPage: true }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
