/*
 * 534-D6B1 场景：乐局对话面 · 实践步接缝消除（fallback 嵌入面板）浏览器级 DOM 旅程。
 *
 * 装置：mock agent（缺省 7880，scenario="lesson-conversation-practice"，有状态脚本面
 * 见 lessonMockScript.mjs 的 createLessonConversationMock({ startAt: "practice" })）
 * + vite dev（VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 场景状态：前三个节点（开场/同音反复/级进）已完成、当前步 = 实践一（rhythm 相位）。
 * 会话面进入 fallback 相位——不再整体退回旧面板，而是「时间轴 + 圆点列保留，
 * 课程面板以 chrome="none" 接在流尾」。
 *
 * 断言（卡 §三.4）：
 *   A [data-lesson-conv-phase="fallback"] 存在（data-lesson-conv-fallback-step 指向实践步）；
 *   B 无「回到课程面板」可见文案（data-lesson-conv-fallback-note 已删除）；
 *   C [data-lesson-conv-node] ≥ 1（时间轴节点仍在 DOM）；
 *   D 面板标题/入口卡/步骤导航不在 DOM（[data-lesson-header]/[data-lesson-entry]/
 *     [data-lesson-step-nav] 计数 0），嵌入面板带 data-lesson-panel-chrome="none"；
 *   E 实践编辑器可见且可提交：点提交后 mock E4 回执的条件白话 + 快照 toast 在卷；
 *   J（561-补）：落点随时值吸附（四分只落拍线 / 八分落半拍）、铅笔落音/光标写音/
 *   拖动三处重叠不切短（不写入/不动 + 固定提示）、旧音时值原样；
 *   K（568）：点选/拖动不改错音高——单击只选中（音高/位置零变化）、选中前后
 *   svg boundingBox 相等、拖动落位音高=相对位移换算（指针所示）。
 *   N（563）：判定窗口内无片段时，占位与「新建片段」用 1 基小节号（本题窗口
 *   [0,8) 4/4 → 第 1–2 小节），不出现第 0 小节/第 0 拍（旧文案 0 基拍号）。
 *   O（566）：作答约束由 StepView 数据声明（mock s13 answer_grid=eighth →
 *   时值面板四分/八分），不依赖按步种名硬编码。
 *   T（615）：音尾拖接延音——拖音尾到下一个同音高音=建立（合并长音）、拖接中
 *   hover 高亮、Ctrl+Z 撤销、非法目标（音高不同）不建立+原因（圆滑线边界）+
 *   reject 高亮、未选中时「延音接续」可点并提示、悬停可延长音提示拖接、音尾
 *   热区披露 data-score-tie-tail。
 *
 * 工件：截图 practice-embedded.png（+ 提交后 supporting 截图）+ 请求账 + 日志，写
 * coord/runs/534-D6B1-CONV/run_<时间戳>/（每次运行新目录，运行工件不进 git；
 * E2E_ARTIFACT_DIR 可覆盖）。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 7880);
// 证据目录：本仓库根 coord/runs/534-D6B1-CONV/run_<时间戳>/（每次运行新目录，不再
// 改写本目录下被跟踪的历史工件/裁定记录；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "534-D6B1-CONV", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const PRACTICE_STEP_ID = "s13_form_free_curve";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-practice.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

const PASS = [];

function fail(message) {
  throw new Error(`ASSERT ${message}`);
}

function pass(label) {
  PASS.push(label);
  log(`PASS-ASSERT ${label}`);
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

async function startViteDev(mockPort) {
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

/* ------------------------------ DOM 助手 ------------------------------ */

async function waitSel(page, selector, label, state = "visible") {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：${selector}`);
}

async function assertCount(page, selector, expected, label) {
  const actual = await page.locator(selector).count();
  if (actual !== expected) fail(`${label}：${selector} 期望 ${expected}，实际 ${actual}`);
  pass(`${label}（${selector}=${expected}）`);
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

async function resetMock() {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter: "practice-embedded" })
  });
  if (!response.ok) fail(`mock reset 失败 HTTP ${response.status}`);
}

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  await resetMock();
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });

  // ── A：fallback 相位在场，fallback-step 指向实践步 ──
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='fallback']", "fallback 相位");
  const fallbackStep = await page.locator("[data-lesson-conversation]").first().getAttribute("data-lesson-conv-fallback-step");
  if (fallbackStep !== PRACTICE_STEP_ID) fail(`fallback-step 期望 ${PRACTICE_STEP_ID}，实际 ${fallbackStep}`);
  pass(`fallback-step 指向实践步（${fallbackStep}）`);

  // ── B：接缝提示的可见文案已删除（锚点保留供断言） ──
  await assertCount(page, "[data-lesson-conv-fallback-note]", 0, "接缝提示锚点已删除");
  const bodyText = await page.locator("body").innerText();
  if (bodyText.includes("回到课程面板")) fail("DOM 仍出现「回到课程面板」可见文案");
  pass("无「回到课程面板」可见文案");

  // ── C：时间轴节点与圆点列仍在 DOM ──
  const nodeCount = await page.locator("[data-lesson-conv-node]").count();
  if (nodeCount < 1) fail(`时间轴节点数期望 ≥1，实际 ${nodeCount}`);
  pass(`时间轴节点仍在 DOM（[data-lesson-conv-node]=${nodeCount}）`);
  const dotCount = await page.locator("[data-lesson-conv-dot]").count();
  if (dotCount < 1) fail(`圆点列期望 ≥1，实际 ${dotCount}`);
  pass(`圆点列仍在 DOM（[data-lesson-conv-dot]=${dotCount}）`);

  // ── D：嵌入面板就绪且无 chrome（标题/入口卡/步骤导航/面板级按钮都不在 DOM） ──
  await waitSel(page, "[data-lesson-panel][data-lesson-phase='ready']", "嵌入面板就绪");
  const chrome = await page.locator("[data-lesson-panel]").first().getAttribute("data-lesson-panel-chrome");
  if (chrome !== "none") fail(`嵌入面板应带 data-lesson-panel-chrome="none"，实际「${chrome}」`);
  pass('嵌入面板 data-lesson-panel-chrome="none"');
  await assertCount(page, "[data-lesson-header]", 0, "面板标题不在 DOM");
  await assertCount(page, "[data-lesson-entry]", 0, "入口卡不在 DOM");
  await assertCount(page, "[data-lesson-step-nav]", 0, "步骤导航不在 DOM");
  await assertCount(page, "[data-lesson-summary-toggle]", 0, "摘要按钮不在 DOM");
  await assertCount(page, "[data-lesson-snapshots-toggle]", 0, "快照回看按钮不在 DOM");
  await waitSel(page, "[data-lesson-step-stage]", "当前步正文容器在场");

  // ── E0：558 编辑器就绪滚入视野 + 对话流尾部净空（真实 boundingBox）──
  // 不做任何测试侧滚动：验证产品在内核回读完成（覆盖层可点）后自行把编辑器
  // 滚进视口；再滚到流底，验证实践卡片整体位于底部输入框（composer 停靠列）之上。
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "编辑器连接内核（谱面桥装载完成）");
  // 560：答题轨种了两段（顺序倒置）——s13 窗口 [0,8] 必须绑 0–8 段
  // （clip-answer-1），不能绑目录序首位的 8–16 段（clip-answer-2nd）。
  const boundClipID = await page.locator("[data-score-root]").getAttribute("data-score-clip-id");
  if (boundClipID !== "clip-answer-1") {
    fail(`s13（窗口 0–8）应绑定窗口内片段 clip-answer-1，实际 data-score-clip-id=${boundClipID}（560 窗口绑定缺失）`);
  }
  pass("s13 按判定窗口绑定 0–8 拍片段（与目录顺序无关）");
  // 566 EDITOR-GENERIC-PALETTE-1 A：作答约束由 StepView 数据声明（mock 的
  // s13 answer_grid=eighth，镜像引擎文档 answer.grid: eighth）→ 面板八分网格
  // 时值面板（四分/八分）。这是「数据声明→编辑器入参」链路的浏览器级断言，
  // 不依赖按步种名硬编码。
  const durChoices = await page.locator("[data-score-dur]").evaluateAll((nodes) =>
    nodes.map((node) => node.getAttribute("data-score-dur"))
  );
  if (JSON.stringify(durChoices) !== JSON.stringify(["4", "2"])) {
    fail(`s13 声明 answer_grid=eighth 后时值面板应为四分/八分（["4","2"]），实际 ${JSON.stringify(durChoices)}（566 数据声明链路缺失）`);
  }
  pass("s13 answer_grid=eighth → 时值面板四分/八分（数据声明链路）");
  const composerBoxTop = (await page.locator("[data-project-composer]").boundingBox())?.y ?? -1;
  await page.waitForFunction(
    (composerTop) => {
      const overlay = document.querySelector("[data-score-overlay]");
      if (!overlay) return false;
      const box = overlay.getBoundingClientRect();
      // 滚入完成判据：整体在视口内且底边不低于输入框顶（end+scroll-margin 的
      // 终态必然满足；滚动中间态不采信）。
      return box.height > 0 && box.top >= 0 && box.bottom <= composerTop + 1;
    },
    composerBoxTop,
    { timeout: 8000 }
  ).catch(async () => {
    const box = await page.locator("[data-score-overlay]").boundingBox();
    fail(`编辑器覆盖层应在内核就绪后滚入视野并停在输入框上方（558 滚入缺失/停位不对；boundingBox=${JSON.stringify(box)}）`);
  });
  const overlayBox = await page.locator("[data-score-overlay]").boundingBox();
  if (!overlayBox) fail("编辑器覆盖层 boundingBox 不可得");
  // 底部输入框 = EntryShell 工程面 frame 的 composer（thread 下方兄弟，非浮层）。
  const composerBox = await page.locator("[data-project-composer]").boundingBox();
  if (!composerBox) fail("底部输入框 [data-project-composer] boundingBox 不可得");
  if (overlayBox.y + overlayBox.height > composerBox.y) {
    fail(`编辑器覆盖层底边（${Math.round(overlayBox.y + overlayBox.height)}）应高于底部输入框顶边（${Math.round(composerBox.y)}）`);
  }
  pass("编辑器就绪后滚入视口且位于底部输入框之上");
  // 滚到流底（学生滚到底的动作）：实践卡片（含提交按钮）整体在输入框上方。
  await page.evaluate(() => {
    const stream = document.querySelector("[data-project-thread]");
    if (stream && typeof stream.scrollTo === "function") {
      stream.scrollTo({ top: stream.scrollHeight });
    } else if (stream) {
      stream.scrollTop = stream.scrollHeight;
    }
  });
  await page.waitForFunction(
    (composerTop) => {
      const submit = document.querySelector("[data-lesson-submit-practice]");
      if (!submit) return false;
      return submit.getBoundingClientRect().bottom <= composerTop + 1;
    },
    composerBox.y,
    { timeout: 8000 }
  ).catch(async () => {
    const submitBox = await page.locator("[data-lesson-submit-practice]").boundingBox();
    fail(`滚到流底后提交按钮应整体位于输入框之上（bottom=${submitBox ? Math.round(submitBox.y + submitBox.height) : "n/a"} composerTop=${Math.round(composerBox.y)}；558 尾部净空缺失）`);
  });
  pass("对话流尾部净空：滚到底后实践卡片完整位于底部输入框上方");

  // ── E：实践编辑器可见且可提交（mock 回执） ──
  await waitSel(page, "[data-lesson-step-kind='practice1_form']", "实践步形态");
  // 555（合入前修正）：题面挂步面顶部、各相位分支之前——进入步面即可见
  // （practice 场景当前相位=rhythm；brief 相位可见性由 steps.exercise.test.tsx
  // 单测覆盖——本场景 startAt=practice 无 brief 时点）。
  await waitSel(page, "[data-lesson-exercise]", "题面块在场（步面顶部，相位分支之前）");
  await waitSel(page, "[data-lesson-exercise-task]", "题面任务说明在场");
  await waitSel(page, "[data-lesson-practice-editor-present='true']", "实践编辑器区");
  await waitSel(page, "[data-lesson-submit-practice='rhythm']", "实践节奏提交钮");
  pass("实践编辑器可见 + 提交钮可用");
  // 558：不再测试侧滚动（原 scrollIntoViewIfNeeded 会掩盖「编辑器出现时滚入
  // 视野」的产品行为）；截图记录 E0 滚入后的自然状态。
  await shot(page, "practice-embedded.png", "实践步嵌入式面板（时间轴 + 流尾面板）");

  await forceClick(page, "[data-lesson-submit-practice='rhythm']", "实践节奏提交");
  await waitSel(page, "[data-lesson-conditions]", "硬条件白话区（mock E4 回执）");
  const conditionText = (await page.locator("[data-lesson-condition-pass='false']").first().textContent()) ?? "";
  if (!conditionText.includes("7.5")) fail(`条件白话应含 mock 事实 7.5，实际「${conditionText}」`);
  pass("mock E4 回执条件白话在嵌入面板内呈现");
  await waitSel(page, "[data-lesson-snapshot-toast]", "快照 toast（提交即存）");
  pass("提交后快照 toast 在场（E4 回执完整）");
  await page.locator("[data-lesson-conditions]").scrollIntoViewIfNeeded();
  await new Promise((done) => setTimeout(done, 200));
  await shot(page, "practice-embedded-submitted.png", "提交后（条件白话在嵌入面板内）");

  // 请求账：submit_practice 真实到达 mock 且 200。
  const submitRows = mock.state.requests.filter((row) => row.route === "POST /agent/lesson/submit_practice");
  if (submitRows.length === 0) fail("请求账缺少 POST /agent/lesson/submit_practice");
  if (submitRows[submitRows.length - 1].status !== 200) fail(`submit_practice 期望 200，实际 ${submitRows[submitRows.length - 1].status}`);
  pass(`请求账含 POST /agent/lesson/submit_practice（${submitRows.length} 次，末次 200）`);

  // ── F：553 编辑器旅程（答题区画全：8 拍空片段 → 两小节；第二小节中部点击落音）──
  // mock ui/state 已种入答题轨 8 拍空 MIDI clip → 编辑器自动绑定目标并经谱面桥
  // 装载（music_context_echo + clip 几何）。点击坐标由 data-score-tick-rows /
  // data-score-pitch-geom 换算（渲染面披露属性；点击走真实 pointer 事件管线）。
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "编辑器连接内核（谱面桥装载完成）");
  await waitSel(page, "[data-score-root][data-score-measure-count='2']", "8 拍空片段 → 两小节");
  await waitSel(page, "[data-score-measure-number='2']", "第二小节序号可见");
  const scoreHost = page.locator("[data-score-svg]");
  const tickRowsAttr = await scoreHost.getAttribute("data-score-tick-rows");
  const m1Row = (tickRowsAttr ?? "").split(";").find((row) => row.startsWith("m1:"));
  if (!m1Row) fail(`data-score-tick-rows 缺 m1 行：${tickRowsAttr}`);
  const midAnchor = m1Row
    .slice(3)
    .split(",")
    .map((pair) => pair.split("@").map(Number))
    .find(([tick]) => tick === 20); // 第二小节（4/4）中部 = 拍 5 = tick 20
  if (!midAnchor) fail(`m1 行缺 tick 20 格点：${m1Row}`);
  const pitchGeomAttr = await scoreHost.getAttribute("data-score-pitch-geom");
  const m1Geom = (pitchGeomAttr ?? "").split(";").find((row) => row.startsWith("m1:"));
  if (!m1Geom) fail(`data-score-pitch-geom 缺 m1 行：${pitchGeomAttr}`);
  const [topLineY, stepY] = m1Geom.slice(3).split(",").map(Number);
  const svgBox = await scoreHost.locator("svg").first().boundingBox();
  if (!svgBox) fail("svg boundingBox 不可得");
  // 首次交互 = 真栈同款序列：先悬停（虚影渲染 + 滚动锚定落定），再读一次 svg
  // 几何，然后点击——坐标与落点在同一份布局上。
  const hoverBoxF = await scoreHost.locator("svg").first().boundingBox();
  const hoverXF = hoverBoxF.x + midAnchor[1];
  const hoverYF = hoverBoxF.y + topLineY + stepY * 2;
  await page.mouse.move(hoverXF, hoverYF);
  await waitSel(page, "[data-score-preview]", "悬停预览 settle", "attached");
  const clickBoxF = await scoreHost.locator("svg").first().boundingBox();
  const clickX = clickBoxF.x + midAnchor[1];
  const clickY = clickBoxF.y + topLineY + stepY * 2; // 中线位（B4/D5）附近
  // 573 修正：点击谱面前后滚动容器 scrollTop 不得变化（真栈：pointerdown 的
  // focus() 把部分可见的编辑器滚进可视区，scrollTop +69 → 音高跳 15 音级）。
  const scrollBeforeF = await page.evaluate(() => {
    const el = document.querySelector("[data-project-thread]");
    return el ? el.scrollTop : null;
  });
  await page.mouse.click(clickX, clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "第二小节中部点击落音写入");
  const scrollAfterF = await page.evaluate(() => {
    const el = document.querySelector("[data-project-thread]");
    return el ? el.scrollTop : null;
  });
  if (scrollBeforeF !== null && scrollAfterF !== null && Math.abs(scrollAfterF - scrollBeforeF) > 1) {
    fail(`573 修正：第一次点击谱面后滚动容器不得滚动——scrollTop ${scrollBeforeF} → ${scrollAfterF}`);
  }
  const modelJson = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const placed = (modelJson.notes ?? [])[0];
  if (!placed) fail("落音后 data-score-model 无音符");
  if (!(placed.startBeats >= 4 && placed.startBeats < 8)) {
    fail(`音符应落在第二小节（4–8 拍），实际 startBeats=${placed.startBeats}`);
  }
  // 点击 y 是 D5 谱线（pitchGeom 中线 +2 音级）——落位音高必须等于指针所指音高
  // （真栈：第一次点击滚动 69px 后落成 D3/pitch50）。
  if (placed.pitch !== 74) {
    fail(`573 修正：落音音高应=指针所指 D5（74），实际 pitch=${placed.pitch}（573 缺陷：focus 滚动后音高跳 15 音级）`);
  }
  pass(`音符落在第二小节内（startBeats=${placed.startBeats}，tick=${Math.round(placed.startBeats * 4)}）`);
  await shot(page, "practice-editor-canvas.png", "编辑器答题区画全（第二小节 + 落音后）");

  // ── G：554 落点吸附 + 悬停预览（practice1=八分网格）──
  // 落点吸附：model 里所有音符起点必须在八分网格上（偶数 tick）——点击按最近
  // 位置点吸附，不再像素连续换算四舍五入（0.25/0.75 拍起步的音不允许出现）。
  const gridModelJson = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const offGrid = (gridModelJson.notes ?? []).filter((note) => Math.round(note.startBeats * 4) % 2 !== 0);
  if (offGrid.length > 0) fail(`data-score-model 存在起点不在八分网格上的音：${JSON.stringify(offGrid)}`);
  pass(`data-score-model 全部音符起点在八分网格（偶数 tick；共 ${(gridModelJson.notes ?? []).length} 音）`);
  // 悬停预览：铅笔工具下鼠标移入第一小节第一拍中部偏右（tick0/tick2 位置点间
  // 60% 处）→ data-score-preview 在场且 tick/音高/时值齐全；移出 → 隐藏。
  const tickRowsNow = await scoreHost.getAttribute("data-score-tick-rows");
  const m0Row = (tickRowsNow ?? "").split(";").find((row) => row.startsWith("m0:"));
  if (!m0Row) fail(`data-score-tick-rows 缺 m0 行：${tickRowsNow}`);
  const m0Pairs = m0Row
    .slice(3)
    .split(",")
    .map((pair) => pair.split("@").map(Number));
  const a0 = m0Pairs.find(([tick]) => tick === 0);
  const a2 = m0Pairs.find(([tick]) => tick === 2);
  if (!a0 || !a2) fail(`m0 行缺 tick0/tick2 位置点：${m0Row}`);
  const pitchGeomNow = await scoreHost.getAttribute("data-score-pitch-geom");
  const m0Geom = (pitchGeomNow ?? "").split(";").find((row) => row.startsWith("m0:"));
  if (!m0Geom) fail(`data-score-pitch-geom 缺 m0 行：${pitchGeomNow}`);
  const [m0TopY, m0StepY] = m0Geom.slice(3).split(",").map(Number);
  const hoverX = svgBox.x + a0[1] + (a2[1] - a0[1]) * 0.6;
  const hoverY = svgBox.y + m0TopY + m0StepY * 2;
  await page.mouse.move(hoverX, hoverY);
  await waitSel(page, "[data-score-preview]", "悬停预览在场（铅笔工具）", "attached");
  const previewEl = page.locator("[data-score-preview]");
  const previewTick = await previewEl.getAttribute("data-score-preview-tick");
  const previewDur = await previewEl.getAttribute("data-score-preview-duration");
  const previewPitch = Number(await previewEl.getAttribute("data-score-preview-pitch"));
  if (previewTick !== "2") fail(`悬停预览应吸附 tick 2（八分网格第一拍后半），实际 ${previewTick}`);
  if (previewDur !== "2") fail(`悬停预览时值应为八分（2 tick），实际 ${previewDur}`);
  if (!(previewPitch > 0)) fail(`悬停预览音高缺失：${previewPitch}`);
  pass(`悬停预览在场（tick=${previewTick} dur=${previewDur} pitch=${previewPitch}）`);
  await page.mouse.move(6, 6);
  await page.waitForSelector("[data-score-preview]", { state: "detached", timeout: ASSERT_TIMEOUT_MS });
  pass("鼠标移出谱面 → 悬停预览隐藏");

  // ── H：555 工具/清空/提交即写入（practice 步）──
  // 编辑器提示行只在编辑相位出现（题面断言已挪 E 段——步面顶部）。
  await waitSel(page, "[data-lesson-editor-hint]", "编辑器提示行在场");
  pass("编辑器提示行在场");
  // 橡皮删除：切橡皮工具 → 点击 G/F 段落的音（tick20 锚，clickX/clickY 复用）→ 全空
  await page.locator("[data-score-mode-erase]").click();
  await page.mouse.click(clickX, clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "橡皮点击删除音符");
  pass("橡皮工具删除音符（点音符即删）");
  // 清空流程：切铅笔再落一音 → 清空按钮 → 确认框（不得跳过）→ 确认 → 全空
  await page.locator("[data-score-mode-note]").click();
  await page.mouse.click(clickX, clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "铅笔再落一音（清空前）");
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "清空确认框在场（不得跳过）");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "确认清空后全空");
  pass("清空：确认框先行，确认后片段内全部音符清掉");
  // 提交即写入并提交：落一音（未写入修改在缓冲）→ 提交本步 → 面板确认框
  // （文案「写入内核并提交本步」）→ 确认 → 写入+回读就绪 → 原 submit_practice 才发出。
  await page.mouse.click(clickX, clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "提交前落一音（缓冲有未写入修改）");
  const submitCount = () => mock.state.requests.filter((row) => row.route === "POST /agent/lesson/submit_practice").length;
  const submitBefore = submitCount();
  await forceClick(page, "[data-lesson-submit-practice='rhythm']", "提交本步（带未写入修改）");
  await waitSel(page, "[data-score-confirm]", "写入确认框弹出（不得跳过）");
  const confirmText = (await page.locator("[data-score-confirm]").textContent()) ?? "";
  if (!confirmText.includes("写入内核并提交本步")) fail(`确认框应含「写入内核并提交本步」文案：${confirmText.slice(0, 120)}`);
  const submitDuring = submitCount();
  if (submitDuring !== submitBefore) fail(`确认前不应发出 submit_practice（实际已发 ${submitDuring - submitBefore} 次）`);
  await page.locator("[data-score-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-apply-state='saved']", "写入内核并回读就绪（apply-state=saved）");
  let submitAfter = submitDuring;
  for (let i = 0; i < 50 && submitAfter === submitDuring; i++) {
    await new Promise((done) => setTimeout(done, 100));
    submitAfter = submitCount();
  }
  if (submitAfter !== submitDuring + 1) fail(`确认后应恰好发出 1 次 submit_practice（实际 ${submitAfter - submitDuring} 次）`);
  const submitNoteCount = await page.locator("[data-lesson-submit-note]").count();
  if (submitNoteCount !== 0) fail("applied 提交后不应有提交说明行（data-lesson-submit-note）");
  pass("提交即写入并提交：确认框 → 写入+回读就绪 → submit_practice 恰好 1 次；applied 无说明行");

  // ── I：559 同拍相邻八分——符杆与符杠（DOM 计数断言）──
  // H 段后缓冲=1 个内核音符 @tick20（拍 5）；再落 tick22（拍 5 后半，同拍相邻
  // 八分）→ 模型 2 音 → g.vf-stem 数量必须等于应有时值的音符数 2（真栈现象：
  // 同拍相邻八分被 beam 标记吞掉符杆，只剩音符头）。y 沿用 clickY（m1 中线）。
  const tickRowsI = await scoreHost.getAttribute("data-score-tick-rows");
  const m1RowI = (tickRowsI ?? "").split(";").find((row) => row.startsWith("m1:"));
  if (!m1RowI) fail(`data-score-tick-rows 缺 m1 行：${tickRowsI}`);
  const pairsI = m1RowI
    .slice(3)
    .split(",")
    .map((pair) => pair.split("@").map(Number));
  const a22 = pairsI.find(([tick]) => tick === 22);
  if (!a22) fail(`m1 行缺 tick22 格点：${m1RowI}`);
  await page.mouse.click(svgBox.x + a22[1], clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "落第二音（同拍相邻八分 tick22）");
  const stemCount = await page.evaluate(() => document.querySelectorAll("[data-score-svg] g.vf-stem").length);
  if (stemCount !== 2) fail(`同拍相邻两八分应有 2 条符杆（g.vf-stem），实际 ${stemCount}——559 符杆缺陷`);
  const beamCount = await page.evaluate(() => document.querySelectorAll("[data-score-svg] g.vf-beam").length);
  if (beamCount < 1) fail(`同拍相邻两八分应组符杠（g.vf-beam ≥1），实际 ${beamCount}`);
  pass(`同拍相邻两八分：符杆 ${stemCount}/2、符杠 ${beamCount} 组在位`);
  // 橡皮点 tick22 的音 → 只删一个；stem 数随音符数回落到 1
  await page.locator("[data-score-mode-erase]").click();
  await page.mouse.click(svgBox.x + a22[1], clickY);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "橡皮删除第二音");
  const stemAfterErase = await page.evaluate(() => document.querySelectorAll("[data-score-svg] g.vf-stem").length);
  if (stemAfterErase !== 1) fail(`删除后剩 1 音应有 1 条符杆，实际 ${stemAfterErase}`);
  pass("橡皮删除后符杆数随音符数回落（1/1）");

  // ── J：561-补 落点随时值吸附 + 左键永不切短别的音（浏览器级断言；561 已合入）──
  // 状态：I 段后缓冲=1 音（m1 tick20 [20,22)，B4）；m0 为空整小节（全休止，
  // 位置点=Stave 起点/终点线性内插格点）。I 段末工具停在橡皮——切回铅笔再落音。
  // 位置点/音高几何/svg 框取法沿用本文件现写法（data-score-tick-rows 的 m 行 +
  // data-score-pitch-geom + svg boundingBox）。
  const modelNotesNow = async () => {
    const model = JSON.parse((await page.locator("[data-score-root]").getAttribute("data-score-model")) ?? "{}");
    return model.notes ?? [];
  };
  const anchorTickJ = async (measure, tick, label) => {
    const rows = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
    const row = rows.split(";").find((item) => item.startsWith(`m${measure}:`));
    if (!row) fail(`${label}：data-score-tick-rows 缺 m${measure} 行：${rows}`);
    const pair = row
      .slice(3)
      .split(",")
      .map((item) => item.split("@").map(Number))
      .find(([t]) => t === tick);
    if (!pair) fail(`${label}：m${measure} 行缺 tick ${tick} 格点：${row}`);
    return pair;
  };
  const geomYJ = async (measure, label) => {
    const geoms = (await scoreHost.getAttribute("data-score-pitch-geom")) ?? "";
    const row = geoms.split(";").find((item) => item.startsWith(`m${measure}:`));
    if (!row) fail(`${label}：data-score-pitch-geom 缺 m${measure} 行：${geoms}`);
    const [topY, stepYY] = row.slice(3).split(",").map(Number);
    return svgBox.y + topY + stepYY * 2;
  };
  const waitStatusContains = async (fragment, label) => {
    await page.waitForFunction(
      (needle) => (document.querySelector("[data-score-root]")?.getAttribute("data-score-status") ?? "").includes(needle),
      fragment,
      { timeout: ASSERT_TIMEOUT_MS }
    ).catch(async () => {
      const statusNow = (await page.locator("[data-score-root]").getAttribute("data-score-status")) ?? "";
      fail(`${label}：状态行未出现「${fragment}」，实际「${statusNow}」`);
    });
  };

  // 断言 1：选四分、空小节 m0 的 tick6 位置点点击 → 落拍线 tick4（startBeats*4===4、
  // 长 1 拍），绝不落半拍 tick6。点击取 tick6 位置点左 1px：正好压点会与两侧拍线
  // 锚点像素并列，并列取右会落 tick8（仍是拍线、但不符本断言钉值 4）。
  await page.locator("[data-score-mode-note]").click();
  await page.locator('[data-score-dur="4"]').click();
  const a6Empty = await anchorTickJ(0, 6, "断言1");
  const yJ = await geomYJ(0, "断言1");
  await page.mouse.click(svgBox.x + a6Empty[1] - 1, yJ);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "断言1：四分落音写入（共 2 音）");
  let notesJ = await modelNotesNow();
  const quarterJ = notesJ.find((note) => Math.round(note.startBeats * 4) === 4);
  if (!quarterJ || quarterJ.startBeats !== 1 || quarterJ.lengthBeats !== 1) {
    fail(`断言1：tick6 半拍位置点选四分应落拍线 tick4（startBeats=1，lengthBeats=1），实际 ${JSON.stringify(notesJ)}`);
  }
  if (notesJ.some((note) => Math.round(note.startBeats * 4) === 6)) {
    fail(`断言1：四分不得落在半拍 tick6，实际 ${JSON.stringify(notesJ)}`);
  }
  pass("断言1：四分 + tick6 半拍位置点 → 落拍线 tick4（startBeats=1，长 1 拍；无 tick6 音）");

  // 断言 3：铅笔在已有四分 [4,8) 的区间内再点（同一位置）→ 不写入：音符数不变、
  // 状态行出现固定提示、旧音 startBeats/lengthBeats 原样（不被切短）。
  await page.mouse.click(svgBox.x + a6Empty[1] - 1, yJ);
  await waitStatusContains("这里已有音——先擦掉，或换一个位置", "断言3");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "断言3：重叠点击不写入（仍 2 音）");
  notesJ = await modelNotesNow();
  const quarterAfterJ = notesJ.find((note) => Math.round(note.startBeats * 4) === 4);
  if (!quarterAfterJ || quarterAfterJ.startBeats !== 1 || quarterAfterJ.lengthBeats !== 1) {
    fail(`断言3：旧四分不得被切短/移动（startBeats=1，lengthBeats=1），实际 ${JSON.stringify(notesJ)}`);
  }
  pass("断言3：重叠区间再点 → 不写入 +「这里已有音——先擦掉，或换一个位置」+ 旧四分原样");

  // 清空（复用 H 段确认框流，不得跳过）→ 回到全空，供断言 2 在空小节取 tick6。
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "断言2 前置：清空确认框在场（不得跳过）");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "断言2 前置：确认清空后全空");

  // 断言 2：选八分、空小节 m0 的 tick6 位置点（正压点）点击 → 落半拍 tick6
  // （startBeats=1.5、长 0.5 拍）。
  await page.locator('[data-score-dur="2"]').click();
  const a6Empty2 = await anchorTickJ(0, 6, "断言2");
  await page.mouse.click(svgBox.x + a6Empty2[1], yJ);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "断言2：八分落音写入");
  notesJ = await modelNotesNow();
  if (notesJ.length !== 1 || notesJ[0].startBeats !== 1.5 || notesJ[0].lengthBeats !== 0.5) {
    fail(`断言2：八分 + tick6 位置点应落 tick6（startBeats=1.5，lengthBeats=0.5），实际 ${JSON.stringify(notesJ)}`);
  }
  pass("断言2：八分 + tick6 位置点 → 落半拍 tick6（startBeats=1.5，长 0.5 拍）");

  // 断言 4：光标处写音撞已有音——先在 tick4 放八分（光标前进到 6），再按
  // 「在光标处写一个音」→ 光标区间 [6,8) 与已有八分重叠 → 不写入、有提示、
  // 光标停在 6 不动。
  const a4J = await anchorTickJ(0, 4, "断言4");
  await page.mouse.click(svgBox.x + a4J[1], yJ);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "断言4 前置：tick4 八分写入（共 2 音）");
  const caretBeforeJ = (await page.locator("[data-score-root]").getAttribute("data-score-caret-tick")) ?? "";
  if (caretBeforeJ !== "6") fail(`断言4 前置：落音后光标应在 tick6，实际 ${caretBeforeJ}`);
  await page.locator("[data-score-step]").click();
  await waitStatusContains("这里已有音——先擦掉，或换一个位置", "断言4");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "断言4：光标写音撞音不写入（仍 2 音）");
  const caretAfterJ = (await page.locator("[data-score-root]").getAttribute("data-score-caret-tick")) ?? "";
  if (caretAfterJ !== "6") fail(`断言4：拒绝后光标应停在 tick6，实际 ${caretAfterJ}`);
  notesJ = await modelNotesNow();
  const shapeJ = notesJ.map((note) => `${Math.round(note.startBeats * 4)}:${note.lengthBeats}`).sort().join(",");
  if (shapeJ !== "4:0.5,6:0.5") fail(`断言4：缓冲应为 tick4/tick6 两个八分原样，实际 ${JSON.stringify(notesJ)}`);
  pass("断言4：光标处写音撞已有音 → 不写入 + 提示 + 光标停在 tick6");

  // 断言 5：拖动 [4,6) 八分到 tick6 → 目标 [6,8) 与另一八分重叠 → 不移动、有提示、
  // 被拖音 startBeats 原样（按下/松开同一小节——拖动落位吸附在被拖音所在行的
  // 位置点内）。
  const a4Drag = await anchorTickJ(0, 4, "断言5");
  const a6Drag = await anchorTickJ(0, 6, "断言5");
  await page.mouse.move(svgBox.x + a4Drag[1], yJ);
  await page.mouse.down();
  await page.mouse.move(svgBox.x + a6Drag[1], yJ, { steps: 4 });
  await page.mouse.up();
  await waitStatusContains("这里已有音——先擦掉，或换一个位置", "断言5");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "断言5：重叠拖动不落格（仍 2 音）");
  notesJ = await modelNotesNow();
  const draggedJ = notesJ.find((note) => Math.round(note.startBeats * 4) === 4);
  if (!draggedJ || draggedJ.startBeats !== 1 || draggedJ.lengthBeats !== 0.5) {
    fail(`断言5：被拖音 [4,6) 应原样不动（startBeats=1，lengthBeats=0.5），实际 ${JSON.stringify(notesJ)}`);
  }
  pass("断言5：拖动到与别的音重叠 → 不动 +「这里已有音——先擦掉，或换一个位置」");

  // 断言 6（时值选择重挂保留）：本 mock 场景没有稳定的「同 clipID 面板重挂」触发
  // 路径，按派发允许写明原因、不硬凑：
  //  - 嵌入 fallback 下步骤导航/重做/快照侧栏均不渲染（本文件 D 段断言 count=0；
  //    LessonPanel 的三个入口都带 !embedded 守卫）；
  //  - 相位推进（rhythm→pitch，需第二次 submit；本旅程只提交一次）是同位同级
  //    reconcile（PracticeStep 无 key、渲染位置不变）→ ScoreWorkbenchPanel 不卸载，
  //    时值由组件态天然保留——在此断言 data-score-duration 会「无 561 恢复逻辑也
  //    过」，属假覆盖，不做；
  //  - s13 pitch 提交后单向 advanceTo("s19_versions")：新步新 clipID（key 变）=
  //    「另一步回落缺省」，不是同 clip 恢复；
  //  - timeline 圆点回看只滚动/展开过去节点，流尾 LessonPanel 不卸载；
  //  - page.reload 会重置模块级时值记忆（新 JS 上下文），测不了恢复语义。
  // 重挂恢复语义由单测 ScoreWorkbenchPanel.dursnap.test.tsx（f 例：kernel 桥下同
  // clipID 卸载重挂 → duration=4；新 clipID → 缺省 2）覆盖。
  pass("断言6：mock 场景无稳定同 clipID 重挂路径，按派发说明跳过（原因见代码注释；单测 f 例覆盖）");

  // ── K：568 SCORE-SELECT-SHIFT-1 点选/拖动不改错音高（浏览器级断言）──
  // 状态：J 段后缓冲=2 音（m0 [4,6) 与 [6,8)，均 B4/pitch71）。真栈现象（探针
  // probe-drag.log）：「选中信息」把工具栏撑高一行 → svg 下移 46px → 绝对 y 现算
  // 把 D5 改成 F6。断言：①单击（按下原地松开）音高/位置零变化；②选中前后 svg
  // boundingBox 相等；③拖到另一音高位置 → 落位音高=指针相对位移换算的音高。
  const svgEl = () => scoreHost.locator("svg").first();
  const geomRowsK = await scoreHost.getAttribute("data-score-pitch-geom");
  const geomK = (() => {
    const g = (geomRowsK ?? "").split(";").find((row) => row.startsWith("m0:"));
    if (!g) fail(`K 段：data-score-pitch-geom 缺 m0 行`);
    const [topY, stepYY] = g.slice(3).split(",").map(Number);
    return { topY, stepY: stepYY };
  })();
  const rowsK = async (tick, label) => {
    const rows = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
    const row = rows.split(";").find((item) => item.startsWith("m0:"));
    if (!row) fail(`${label}：data-score-tick-rows 缺 m0 行`);
    const pair = row.slice(3).split(",").map((item) => item.split("@").map(Number)).find(([t]) => t === tick);
    if (!pair) fail(`${label}：m0 行缺 tick ${tick} 格点`);
    return pair;
  };
  const modelNotesK = async () =>
    (JSON.parse((await page.locator("[data-score-root]").getAttribute("data-score-model")) ?? "{}").notes) ?? [];

  const a4K = await rowsK(4, "K");
  const yDrag = svgBox.y + geomK.topY + geomK.stepY * 2; // D5 谱线（J 段落音=中线 D5/pitch74）
  const boxBeforeK = await svgEl().boundingBox();
  if (!boxBeforeK) fail("K 段：svg boundingBox 不可得");

  // K1：单击已有音（按下、原地松开）→ 只选中：音高/位置零变化 + 谱表不动。
  await page.mouse.move(svgBox.x + a4K[1], yDrag);
  await page.mouse.down();
  await page.mouse.up();
  await waitStatusContains("已选中", "K1");
  const notesK1 = await modelNotesK();
  const shapeK1 = notesK1.map((note) => `${Math.round(note.startBeats * 4)}:${note.lengthBeats}:${note.pitch}`).sort().join(",");
  if (shapeK1 !== "4:0.5:74,6:0.5:74") {
    fail(`K1：单击不得改音高/位置（应为 4:0.5:74,6:0.5:74），实际 ${JSON.stringify(notesK1)}（568 真栈现象：选中即改音高）`);
  }
  const boxAfterClick = await svgEl().boundingBox();
  if (!boxAfterClick) fail("K1：svg boundingBox 不可得");
  if (Math.abs(boxAfterClick.y - boxBeforeK.y) > 0.5 || Math.abs(boxAfterClick.x - boxBeforeK.x) > 0.5) {
    fail(`K1：选中前后谱表不得位移（568 真栈：下移 46px）——before y=${boxBeforeK.y} after y=${boxAfterClick.y}`);
  }
  pass(`K1：单击=只选中（音高/位置零变化；svg boundingBox y ${boxBeforeK.y} → ${boxAfterClick.y} 不变）`);

  // K2：拖到另一音高位置（向下 2 谱面音级）→ 落位音高=相对位移换算（D5 下 2 级
  // =G4/pitch67），状态行读数与落位一致；时值位不变；谱表仍不位移。
  await page.mouse.move(svgBox.x + a4K[1], yDrag);
  await page.mouse.down();
  const yTargetK2 = yDrag + 2 * geomK.stepY;
  await page.mouse.move(svgBox.x + a4K[1], yTargetK2, { steps: 4 });
  await waitStatusContains("B4", "K2 拖动中读数");
  await page.mouse.up();
  await waitStatusContains("（时值位不变）", "K2 落位");
  const notesK2 = await modelNotesK();
  const moved = notesK2.find((note) => Math.round(note.startBeats * 4) === 4);
  if (!moved || moved.pitch !== 71 || moved.lengthBeats !== 0.5) {
    fail(`K2：拖动落位应 D5→B4（pitch 71，时值位不变），实际 ${JSON.stringify(notesK2)}`);
  }
  const other = notesK2.find((note) => Math.round(note.startBeats * 4) === 6);
  if (!other || other.pitch !== 74) {
    fail(`K2：未拖动的音不得变（应为 D5/74），实际 ${JSON.stringify(notesK2)}`);
  }
  const boxAfterDrag = await svgEl().boundingBox();
  if (boxAfterDrag && Math.abs(boxAfterDrag.y - boxBeforeK.y) > 0.5) {
    fail(`K2：拖动后谱表不得位移——before y=${boxBeforeK.y} after y=${boxAfterDrag.y}`);
  }
  pass("K2：拖动音高按相对位移（D5→B4，落位=指针所示），谱表不位移");

  // ── L：565 悬停虚影必须就是落点（真浏览器坐标断言；jsdom 只测相等/结构）──
  // 虚影为零尺寸锚点容器（中心=left/top），应等于「锚点 + 半符头
  // （NOTEHEAD_CENTER_OFFSET_PX=5.9）」的音符头中心，且与 SVG 同一原点（4px
  // 内边距已移除）；落音后不移动鼠标，虚影按新布局重现于同 tick 同位。
  const a12L = await rowsK(12, "L"); // m0 tick12（空格点）
  const yDragL = svgBox.y + geomK.topY + geomK.stepY * 2; // D5 谱线（虚影音高=指针所示）
  await page.mouse.move(svgBox.x + a12L[1], yDragL);
  await waitSel(page, "[data-score-preview]", "L：悬停虚影在场", "attached");
  const ghostBox = await page.locator("[data-score-preview]").boundingBox();
  if (!ghostBox) fail("L：虚影 boundingBox 不可得");
  const ghostCenterX = ghostBox.x + ghostBox.width / 2;
  const ghostCenterY = ghostBox.y + ghostBox.height / 2;
  const expectedHeadX = svgBox.x + a12L[1] + 5.9; // 锚点 + 半符头（NOTEHEAD_CENTER_OFFSET_PX）
  const expectedHeadY = svgBox.y + geomK.topY + geomK.stepY * 2; // 音高线（D5）
  if (Math.abs(ghostCenterX - expectedHeadX) > 2 || Math.abs(ghostCenterY - expectedHeadY) > 2) {
    fail(`L：虚影中心应=音符头中心（≤2px）——ghost=(${ghostCenterX.toFixed(1)},${ghostCenterY.toFixed(1)}) expected=(${expectedHeadX.toFixed(1)},${expectedHeadY.toFixed(1)})`);
  }
  await waitSel(page, "[data-score-drop-line]", "L：落点参考线在场");
  const dropLabelText = (await page.locator("[data-score-drop-label]").textContent()) ?? "";
  if (!dropLabelText.includes("第 1 小节")) fail(`L：参考线标签应含「第 1 小节」，实际「${dropLabelText}」`);
  pass(`L：虚影中心=(${ghostCenterX.toFixed(1)},${ghostCenterY.toFixed(1)}) = 音符头中心 ±2px；参考线+标签在场（${dropLabelText.trim()}）`);

  // L2：点击落音 → 音符落在虚影 tick；不移动鼠标 → 虚影按新布局重现于同 tick 同位。
  const countBeforeL = Number(await page.locator("[data-score-root]").getAttribute("data-score-note-count"));
  await page.mouse.down();
  await page.mouse.up();
  await waitSel(page, `[data-score-root][data-score-note-count='${countBeforeL + 1}']`, "L2：点击落音写入");
  const modelL2 = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const placedL2 = (modelL2.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 12);
  if (!placedL2 || placedL2.pitch !== 74) fail(`L2：虚影 tick12/D5 处点击应落 tick12 D5，实际 ${JSON.stringify(modelL2.notes)}`);
  await waitSel(page, "[data-score-preview]", "L2：落音后虚影按新布局重现（不移动鼠标）", "attached");
  const ghostTickAfter = await page.locator("[data-score-preview]").getAttribute("data-score-preview-tick");
  if (ghostTickAfter !== "12") fail(`L2：重现虚影应仍在 tick12，实际 ${ghostTickAfter}`);
  const ghostBoxAfter = await page.locator("[data-score-preview]").boundingBox();
  if (ghostBoxAfter && Math.abs(ghostBoxAfter.x - ghostBox.x) > 0.5) {
    fail(`L2：固定间距——重现虚影 x 应与落点前一致，${ghostBox.x} → ${ghostBoxAfter.x}`);
  }
  pass("L2：点击落在虚影 tick/D5；不移动鼠标虚影重现于同 tick 同位（固定间距）");

  // L3（565 返修）：对**实际字形**断言——音符头取 g.vf-stavenote 内 g.vf-notehead
  // 的 path boundingBox 中心（组框高 161px 含谱表跨度，不能用）；与落音前虚影
  // 中心的距离 ≤2px（返修前偏移 ≈89px，真栈实测 88.7–89.5）。
  const glyphL3 = await page.evaluate((gx) => {
    const notes = document.querySelectorAll("[data-score-svg] g.vf-stavenote");
    let best = null;
    let bestD = Number.POSITIVE_INFINITY;
    notes.forEach((sn) => {
      const b = sn.getBoundingClientRect();
      const cx = b.x + b.width / 2;
      const d = Math.abs(cx - gx);
      if (d < bestD) {
        bestD = d;
        best = sn;
      }
    });
    if (!best) return { found: false };
    // 符头 = vf-notehead 组内的字形（真浏览器=path）；组框高 161px 不可用于中心
    const head = best.querySelector("g.vf-notehead path") || best.querySelector("g.vf-notehead text");
    if (!head) return { found: false };
    const hb = head.getBoundingClientRect();
    return { found: true, x: hb.x + hb.width / 2, y: hb.y + hb.height / 2 };
  }, ghostCenterX);
  if (!glyphL3.found) fail("L3：实际字形（音符头）不可得——SVG 结构与预期不符");
  else {
    const dxL3 = Math.abs(glyphL3.x - ghostCenterX);
    const dyL3 = Math.abs(glyphL3.y - ghostCenterY);
    if (dxL3 > 2 || dyL3 > 2) {
      fail(`L3：实际音符头中心 (${glyphL3.x.toFixed(1)},${glyphL3.y.toFixed(1)}) 与虚影中心 (${ghostCenterX.toFixed(1)},${ghostCenterY.toFixed(1)}) 距离应 ≤2px（实测 dx=${dxL3.toFixed(1)} dy=${dyL3.toFixed(1)}；返修前偏移 ≈89px）`);
    }
    pass(`L3：实际音符头中心 (${glyphL3.x.toFixed(1)},${glyphL3.y.toFixed(1)}) 与虚影中心 (${ghostCenterX.toFixed(1)},${ghostCenterY.toFixed(1)}) 距离 ≤2px`);
  }

  // ── L4（565 返修二）：位置点必须只由 tick 决定——复现 lead 真栈「m0 在
  // tick 0、8 落两个四分 → 悬停 tick 12 → 点击，虚影比落下的音符偏右 12.9px」。
  // 清空后：tick0/tick8 各落一个四分 → 记录 tick-rows → 悬停 tick12（记虚影
  // 中心）→ 点击 → 断言：①tick-rows 逐 tick 相等（布局不随内容变）；②实际
  // 符头字形中心 vs 虚影中心 ≤2px（L3 量法）。
  // 复现真栈几何：VitShell 视口 1332×721（lead 实测漂移 12.9px 的布局）
  await page.setViewportSize({ width: 1332, height: 721 });
  await new Promise((done) => setTimeout(done, 300));
  await forceClick(page, '[data-score-dur="4"]', "L4：选四分");
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "L4：清空确认框在场");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "L4：清空后全空");
  const rowsL4a = (await scoreHost.getAttribute("data-score-tick-rows") ?? "").split(";").find((row) => row.startsWith("m0:"));
  const pairL4 = (row, tick, label) => {
    if (!row) fail(label + "：缺 m0 行");
    const pair = row.slice(3).split(",").map((item) => item.split("@").map(Number)).find(([t]) => t === tick);
    if (!pair) fail(label + "：m0 行缺 tick " + tick + " 格点");
    return pair;
  };
  const a0L4 = pairL4(rowsL4a, 0, "L4");
  const a8L4 = pairL4(rowsL4a, 8, "L4");
  const geomL4 = ((await scoreHost.getAttribute("data-score-pitch-geom")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  if (!geomL4) fail("L4：缺 m0 音高几何");
  const [topY4, stepY4] = geomL4.slice(3).split(",").map(Number);
  const yD5L4 = svgBox.y + topY4 + stepY4 * 2; // D5 谱线（指针所指音高）
  await page.mouse.move(svgBox.x + a0L4[1], yD5L4);
  await page.mouse.click(svgBox.x + a0L4[1], yD5L4);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "L4：tick0 四分落音");
  const rowsL4b = ((await scoreHost.getAttribute("data-score-tick-rows")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  const a8L4b = pairL4(rowsL4b, 8, "L4");
  await page.mouse.move(svgBox.x + a8L4b[1], yD5L4);
  await page.mouse.click(svgBox.x + a8L4b[1], yD5L4);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "L4：tick8 四分落音");
  // 悬停 tick12（先悬停 settle 再读几何——真栈同款序列）
  const rowsL4c = ((await scoreHost.getAttribute("data-score-tick-rows")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  const a12L4 = pairL4(rowsL4c, 12, "L4");
  await page.mouse.move(svgBox.x + a12L4[1], yD5L4);
  await waitSel(page, "[data-score-preview]", "L4：悬停虚影在场", "attached");
  const ghostBoxL4 = await page.locator("[data-score-preview]").boundingBox();
  if (!ghostBoxL4) fail("L4：虚影 boundingBox 不可得");
  const ghostCxL4 = ghostBoxL4.x + ghostBoxL4.width / 2;
  const ghostCyL4 = ghostBoxL4.y + ghostBoxL4.height / 2;
  // 两份渲染（两音 vs 三音）的 tick-rows 逐 tick 相等（布局不随内容变）
  const rowsL4d = ((await scoreHost.getAttribute("data-score-tick-rows")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  const pairsA = rowsL4a.slice(3).split(",").map((item) => item.split("@").map(Number));
  const pairsD = rowsL4d.slice(3).split(",").map((item) => item.split("@").map(Number));
  if (pairsA.length !== pairsD.length) fail(`L4：两音/三音两份渲染格点数应相等（${pairsA.length} vs ${pairsD.length}）`);
  let maxDxL4 = 0;
  let worstTickL4 = -1;
  for (let i = 0; i < pairsA.length; i++) {
    const dx = Math.abs(pairsA[i][1] - pairsD[i][1]);
    if (dx > maxDxL4) { maxDxL4 = dx; worstTickL4 = pairsA[i][0]; }
  }
  if (maxDxL4 > 1) fail(`L4：位置点随内容变化（565 返修二缺陷）——最大漂移 ${maxDxL4.toFixed(1)}px @tick${worstTickL4}`);
  pass(`L4：两音/三音两份渲染位置点逐 tick 相等（最大漂移 ${maxDxL4.toFixed(2)}px）`);
  // 点击 tick12 → 实际符头字形中心 vs 虚影中心 ≤2px（L3 量法）
  await page.mouse.click(svgBox.x + a12L4[1], yD5L4);
  await waitSel(page, "[data-score-root][data-score-note-count='3']", "L4：tick12 四分落音");
  const glyphL4 = await page.evaluate((gx) => {
    const notes = document.querySelectorAll("[data-score-svg] g.vf-stavenote");
    let best = null;
    let bestD = Number.POSITIVE_INFINITY;
    notes.forEach((sn) => {
      const b = sn.getBoundingClientRect();
      const cx = b.x + b.width / 2;
      const d = Math.abs(cx - gx);
      if (d < bestD) { bestD = d; best = sn; }
    });
    if (!best) return { found: false };
    const head = best.querySelector("g.vf-notehead path") || best.querySelector("g.vf-notehead text");
    if (!head) return { found: false };
    const hb = head.getBoundingClientRect();
    return { found: true, x: hb.x + hb.width / 2, y: hb.y + hb.height / 2 };
  }, ghostCxL4);
  if (!glyphL4.found) fail("L4：实际字形（音符头）不可得");
  const dxL4 = Math.abs(glyphL4.x - ghostCxL4);
  const dyL4 = Math.abs(glyphL4.y - ghostCyL4);
  if (dxL4 > 2 || dyL4 > 2) {
    fail(`L4：实际符头字形中心 (${glyphL4.x.toFixed(1)},${glyphL4.y.toFixed(1)}) 与虚影中心 (${ghostCxL4.toFixed(1)},${ghostCyL4.toFixed(1)}) 距离应 ≤2px（实测 dx=${dxL4.toFixed(1)} dy=${dyL4.toFixed(1)}；返修二前偏移 ≈12.9px）`);
  }
  pass(`L4：实际符头字形中心与虚影中心距离 ≤2px（dx=${dxL4.toFixed(2)} dy=${dyL4.toFixed(2)}）`);
  pass();

  // ── M：564 右键拆音 + Ctrl+Z 撤销 + 空格空一格（真浏览器）──
  // 状态：L2 后缓冲=3 音（m0 [4,6)/[6,8)/[12,14)，m1 [20,22)）；时值=八分。
  // ① 选四分；② m1 tick16（空档）点落四分 [16,20)（D5 谱线）；③ 右键 tick18
  // （该音内部）→ 拆成两个八分（音高继承）；④ Ctrl+Z → 回到整四分；⑤ 空格 →
  // 光标前进（不落音）。右键被拦掉的 WebView 菜单在真栈由 lead 复核。
  await forceClick(page, '[data-score-dur="4"]', "M：选四分");
  const rowsM1 = await scoreHost.getAttribute("data-score-tick-rows");
  const m1RowM = (rowsM1 ?? "").split(";").find((row) => row.startsWith("m1:"));
  if (!m1RowM) fail(`M：data-score-tick-rows 缺 m1 行：${rowsM1}`);
  const pairOf = (row, tick) => row.slice(3).split(",").map((pair) => pair.split("@").map(Number)).find(([t]) => t === tick);
  const a16M = pairOf(m1RowM, 16);
  const a18M = pairOf(m1RowM, 18);
  if (!a16M || !a18M) fail(`M：m1 行缺 tick16/18 格点：${m1RowM}`);
  const countBeforeM = Number(await page.locator("[data-score-root]").getAttribute("data-score-note-count"));
  await page.mouse.click(svgBox.x + a16M[1], clickY);
  await waitSel(page, `[data-score-root][data-score-note-count='${countBeforeM + 1}']`, "M：四分落音 [16,20)");
  const modelM = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const quarterM = (modelM.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 16);
  if (!quarterM || quarterM.pitch !== 74 || quarterM.lengthBeats !== 1) {
    fail(`M：应落四分 D5 @tick16，实际 ${JSON.stringify(modelM.notes)}`);
  }
  // 右键拆音（Playwright right click 触发 contextmenu）
  await page.mouse.click(svgBox.x + a18M[1], clickY, { button: "right" });
  await waitSel(page, `[data-score-root][data-score-note-count='${countBeforeM + 2}']`, "M：右键拆音（一变二）");
  const modelSplit = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const leftM = (modelSplit.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 16);
  const rightM = (modelSplit.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 18);
  if (!leftM || !rightM || leftM.pitch !== 74 || rightM.pitch !== 74 || leftM.lengthBeats !== 0.5 || rightM.lengthBeats !== 0.5) {
    fail(`M：拆音应得 [16,18)/[18,20) 两个八分且音高继承 D5，实际 ${JSON.stringify(modelSplit.notes)}`);
  }
  pass("M：右键拆音（四分→两个八分，音高继承 D5；覆盖层拦默认菜单由 lead 真栈复核）");
  // Ctrl+Z 撤销拆音 → 回到整四分
  await page.keyboard.press("Control+z");
  await waitSel(page, `[data-score-root][data-score-note-count='${countBeforeM + 1}']`, "M：Ctrl+Z 撤销拆音");
  const modelUndo = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const undoQuarter = (modelUndo.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 16);
  if (!undoQuarter || undoQuarter.pitch !== 74 || undoQuarter.lengthBeats !== 1) {
    fail(`M：撤销拆音应回到四分 D5 @tick16，实际 ${JSON.stringify(modelUndo.notes)}`);
  }
  const statusM = (await page.locator("[data-score-root]").getAttribute("data-score-status")) ?? "";
  if (!statusM.includes("已撤销")) fail(`M：状态行应含「已撤销」，实际「${statusM}」`);
  pass("M：Ctrl+Z 撤销拆音（回到四分 D5，位置+音高核对）");
  // 空格 = 空一格：光标从四分末尾（tick20）前进一个四分（8 分音符时值…选四分 → +4）
  const caretBeforeSpace = Number(await page.locator("[data-score-root]").getAttribute("data-score-caret-tick"));
  await page.keyboard.press("Space");
  await page.waitForFunction(
    (expected) => (document.querySelector("[data-score-root]")?.getAttribute("data-score-caret-tick") ?? "") === String(expected),
    caretBeforeSpace + 4,
    { timeout: ASSERT_TIMEOUT_MS }
  ).catch(async () => {
    const caretNow = await page.locator("[data-score-root]").getAttribute("data-score-caret-tick");
    fail(`M：空格应把光标从 ${caretBeforeSpace} 前进到 ${caretBeforeSpace + 4}（所选时值=四分），实际 ${caretNow}`);
  });
  const notesAfterSpace = (JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model")).notes ?? []).length;
  const countAfterSpace = Number(await page.locator("[data-score-root]").getAttribute("data-score-note-count"));
  if (notesAfterSpace !== countAfterSpace) fail("M：空格不得落音");
  pass(`M：空格=空一格（光标 ${caretBeforeSpace} → ${caretBeforeSpace + 4}，不落音）`);

  // ── L5（565 返修三）：谱面宽度不得随竖滚动条抖动 ──
  // 真栈（lead 实测）：.score-stage（overflow:auto）内容偶尔比容器高 1-2px → 冒出
  // 竖滚动条 → 容器被挤窄 15px → SVG 宽度 644↔659 抖动 → 位置点整体移动（第 4 拍
  // 虚影与落下的音符差 12.85px；其余情形 0.0-0.01px）。
  // headless chromium 只有 overlay 滚动条（实测 scrollH>clientH 时 clientWidth 仍
  // 不变，::-webkit-scrollbar 与 --disable-features=OverlayScrollbar 都造不出占位
  // 滚动条；本机也无 chrome channel/headed 可执行）——按派发口径「造出滚动条」
  // 改为注入其**精确布局后果**：竖滚动条=在 stage 边框盒内吃掉 15px 内容宽而
  // border-box 不变 → 注入 .score-svg-host { width: calc(100% - 15px) } 复现同一
  // 读数（host clientWidth 658→643，stage offsetWidth 仍 660）。修前渲染宽度读
  // host.clientWidth → 643 → 抖动（红）；修后读 stage border-box（不受滚动条影
  // 响）→ 658 不变（绿）。
  // 旅程=卡面：清空 → m0 依次 0→1→3 个四分 → 第二小节落一个音 → 拖成带下加线的
  // 低音（C4/一条下加线）；每一步断言 SVG 实际宽度与 data-score-tick-rows 与
  // 第一步（清空后）完全相同。
  await page.setViewportSize({ width: 1332, height: 721 });
  await new Promise((done) => setTimeout(done, 300));
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "L5：清空确认框在场");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "L5：清空后全空");
  await forceClick(page, '[data-score-dur="4"]', "L5：选四分");
  const rowsL5Base = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
  if (!rowsL5Base) fail("L5：清空后 data-score-tick-rows 缺席");
  const svgWBaseL5 = (await scoreHost.locator("svg").first().boundingBox())?.width;
  if (svgWBaseL5 === undefined) fail("L5：清空后 svg boundingBox 不可得");
  await page.addStyleTag({ content: ".score-svg-host { width: calc(100% - 15px) !important; }" });
  // 注入后先把布局读数落日志（诊断面）：host 被挤窄 15px、stage 边框盒不变。
  const layoutL5 = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    const host = document.querySelector("[data-score-svg]");
    const svg = document.querySelector("[data-score-svg] svg");
    return stage && host && svg
      ? {
          stageClientW: stage.clientWidth,
          stageOffsetW: stage.offsetWidth,
          hostClientW: host.clientWidth,
          svgAttrW: svg.getAttribute("width"),
          svgW: svg.getBoundingClientRect().width
        }
      : null;
  });
  if (!layoutL5) fail("L5：注入后布局读数不可得");
  log(`L5 注入后布局：${JSON.stringify(layoutL5)}（基准 svgW=${svgWBaseL5.toFixed(2)}）`);
  const assertUnchangedL5 = async (label) => {
    const rows = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
    if (rows !== rowsL5Base) fail(`${label}：data-score-tick-rows 随内容/滚动条变化（565 返修三缺陷）\n  基准=${rowsL5Base}\n  实际=${rows}`);
    const w = (await scoreHost.locator("svg").first().boundingBox())?.width;
    if (w === undefined || Math.abs(w - svgWBaseL5) > 0.5) {
      fail(`${label}：SVG 宽度应与第一步完全相同（基准 ${svgWBaseL5.toFixed(2)}px），实际 ${w === undefined ? "不可得" : w.toFixed(2)}px`);
    }
  };
  const geomL5Rows = (await scoreHost.getAttribute("data-score-pitch-geom")) ?? "";
  const m0GeomL5 = geomL5Rows.split(";").find((row) => row.startsWith("m0:"));
  const m1GeomL5 = geomL5Rows.split(";").find((row) => row.startsWith("m1:"));
  if (!m0GeomL5 || !m1GeomL5) fail(`L5：data-score-pitch-geom 缺 m0/m1 行：${geomL5Rows}`);
  const [topY5, stepY5] = m0GeomL5.slice(3).split(",").map(Number);
  const [m1TopY5, m1StepY5] = m1GeomL5.slice(3).split(",").map(Number);
  const pairL5 = (row, tick, label) => {
    if (!row) fail(`${label}：缺行`);
    const pair = row
      .slice(3)
      .split(",")
      .map((item) => item.split("@").map(Number))
      .find(([t]) => t === tick);
    if (!pair) fail(`${label}：缺 tick ${tick} 格点`);
    return pair;
  };
  const m0RowL5 = rowsL5Base.split(";").find((row) => row.startsWith("m0:"));
  const m1RowL5 = rowsL5Base.split(";").find((row) => row.startsWith("m1:"));
  const svgBoxL5 = (await scoreHost.locator("svg").first().boundingBox());
  if (!svgBoxL5) fail("L5：svg boundingBox 不可得（点击基准）");
  const yD5L5 = svgBoxL5.y + topY5 + stepY5 * 2; // m0 行 D5 谱线
  const yD5M1L5 = svgBoxL5.y + m1TopY5 + m1StepY5 * 2; // m1 行（第二行）D5 谱线
  // m0 依次 1、2、3 个音（tick 0、8、12）
  for (const tick of [0, 8, 12]) {
    const aL5 = pairL5(m0RowL5, tick, "L5 m0");
    const want = tick === 0 ? 1 : tick === 8 ? 2 : 3;
    await page.mouse.move(svgBox.x + aL5[1], yD5L5);
    await waitSel(page, "[data-score-preview]", `L5：tick${tick} 悬停虚影在场`, "attached");
    await page.mouse.click(svgBox.x + aL5[1], yD5L5);
    await waitSel(page, `[data-score-root][data-score-note-count='${want}']`, `L5：tick${tick} 四分落音`);
    await assertUnchangedL5(`L5：m0 落 ${want} 音后`);
  }
  pass("L5：m0 依次 0→1→3 音，SVG 宽度与 tick-rows 每步与第一步完全相同");
  // 第二小节落一个音（m1 tick16，第二行 D5）
  const a16L5 = pairL5(m1RowL5, 16, "L5 m1");
  await page.mouse.move(svgBox.x + a16L5[1], yD5M1L5);
  await waitSel(page, "[data-score-preview]", "L5：m1 tick16 悬停虚影在场", "attached");
  await page.mouse.click(svgBox.x + a16L5[1], yD5M1L5);
  await waitSel(page, "[data-score-root][data-score-note-count='4']", "L5：m1 tick16 四分落音");
  await assertUnchangedL5("L5：m1 落音后");
  // 同一音拖成带下加线的低音（向下 8 音级 → C4/一条下加线；拖动音高=相对位移）
  await page.mouse.move(svgBox.x + a16L5[1], yD5M1L5);
  await page.mouse.down();
  await page.mouse.move(svgBox.x + a16L5[1], yD5M1L5 + m1StepY5 * 8, { steps: 4 });
  await page.mouse.up();
  await waitSel(page, "[data-score-root][data-score-note-count='4']", "L5：拖动落位（数量不变）");
  const modelL5 = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const bassL5 = (modelL5.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 16);
  if (!bassL5 || bassL5.pitch !== 60 || bassL5.lengthBeats !== 1) {
    fail(`L5：下加线低音应 C4/pitch60 四分 @tick16，实际 ${JSON.stringify(bassL5)}`);
  }
  await assertUnchangedL5("L5：拖成下加线低音后");
  pass(`L5：m1 一音拖成下加线低音（C4/pitch60），宽度与 tick-rows 仍与第一步完全相同（svgW=${svgWBaseL5.toFixed(2)}）`);
  // 机制面：整个旅程中 .score-stage 的 clientWidth 必须始终=完整内容宽（未被
  // 竖滚动条挤窄）；注入高度只裁掉 SVG 底部 1px 空白边（可见内容不裁）。
  const stageWEndL5 = await page.evaluate(() => {
    const stage = document.querySelector(".score-stage");
    return stage ? { clientW: stage.clientWidth, offsetW: stage.offsetWidth } : null;
  });
  if (!stageWEndL5 || stageWEndL5.clientW !== stageWEndL5.offsetW - 2) {
    fail(`L5：竖滚动条不得挤窄谱面容器（clientWidth=${stageWEndL5?.clientW} 应=offsetWidth-2=${stageWEndL5 ? stageWEndL5.offsetW - 2 : "?"}）`);
  }
  pass(`L5：全程 .score-stage clientWidth=${stageWEndL5.clientW} = offsetWidth-2（未受竖滚动条影响）`);

  // ── L6（576 SCORE-LAST-SLOT-BARLINE-1）：末格音符不压小节线 + 首格不贴谱头 ──
  // 状态：L5 后 m0=[0,8,12] 三个四分，m1=[16] 一个低音四分 C4。
  // 1) 切八分，在 m1 最后一格 tick30 落一个 G4（朝上符杆带向右符尾）→ 校验位置+音高；
  // 2) 切附点四分，在 m1 tick20 落一个附点四分 → 校验位置+音高；
  // 3) 实测真实 Bravura 字形：末格符头右缘 < 小节线 − 6px、全部音符（含符尾/附点）
  //    整体右缘 < 小节线；首格符头左缘距拍号（m0）/谱号（m1）右缘 > 6px。
  await forceClick(page, '[data-score-dur="2"]', "L6：选八分");
  const a30L6 = pairL5(m1RowL5, 30, "L6 m1 tick30");
  const yG4M1L6 = svgBoxL5.y + m1TopY5 + m1StepY5 * 6; // F5(0) 下 6 自然音级 = G4 (MIDI 67，符杆朝上)
  await page.mouse.move(svgBoxL5.x + a30L6[1], yG4M1L6);
  await waitSel(page, "[data-score-preview]", "L6：m1 tick30 悬停虚影在场", "attached");
  await page.mouse.click(svgBoxL5.x + a30L6[1], yG4M1L6);
  await waitSel(page, "[data-score-root][data-score-note-count='5']", "L6：m1 末格 tick30 八分落音");
  const modelL6a = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const lastEighthL6 = (modelL6a.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 30);
  if (!lastEighthL6 || lastEighthL6.pitch !== 67 || lastEighthL6.lengthBeats !== 0.5) {
    fail(`L6：m1 末格应落 G4(67) 八分 @tick30，实际 ${JSON.stringify(modelL6a.notes)}`);
  }
  // 切选择点空白取消 L5 拖动留下的选中（569 附点双语义：无选中=切换输入时值附点），
  // 再切铅笔 + 四分 + 附点（duration=6）→ m1 tick24 落附点四分 G4（[24,30)）
  const a24L6 = pairL5(m1RowL5, 24, "L6 m1 tick24");
  await forceClick(page, "[data-score-mode-select]", "L6：切选择以取消选中");
  await page.mouse.click(svgBoxL5.x + a24L6[1], yG4M1L6);
  await waitSel(page, "[data-score-root][data-score-selection='']", "L6：选中已清空");
  await forceClick(page, "[data-score-mode-note]", "L6：切回铅笔");
  await forceClick(page, '[data-score-dur="4"]', "L6：选四分");
  await forceClick(page, "[data-score-toggle-dot]", "L6：开启附点（附点四分）");
  await waitSel(page, "[data-score-root][data-score-duration='6']", "L6：输入时值进入附点四分(6)");
  await page.mouse.move(svgBoxL5.x + a24L6[1], yG4M1L6);
  await page.mouse.click(svgBoxL5.x + a24L6[1], yG4M1L6);
  await waitSel(page, "[data-score-root][data-score-note-count='6']", "L6：m1 tick24 附点四分落音");
  const modelL6b = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const dottedQuarterL6 = (modelL6b.notes ?? []).find((note) => Math.round(note.startBeats * 4) === 24);
  if (!dottedQuarterL6 || dottedQuarterL6.pitch !== 67 || dottedQuarterL6.lengthBeats !== 1.5) {
    fail(`L6：m1 tick24 应落 G4(67) 附点四分，实际 ${JSON.stringify(modelL6b.notes)}`);
  }
  const geomCheckL6 = await page.evaluate(() => {
    const svg = document.querySelector("[data-score-svg] svg");
    if (!svg) return { ok: false, reason: "svg missing" };
    const sr = svg.getBoundingClientRect();
    // Stave 水平线路径定位小节线（每小节 5 根谱线右端对齐 barline）
    const stavePaths = [...svg.querySelectorAll("path")].filter((p) => {
      const b = p.getBoundingClientRect();
      return b.width > 200 && b.height <= 3;
    });
    if (stavePaths.length === 0) return { ok: false, reason: "stave lines missing" };
    const barlineX = Math.max(...stavePaths.map((p) => p.getBoundingClientRect().right - sr.left));
    const notes = [...svg.querySelectorAll("g.vf-stavenote")].map((sn) => {
      const head = sn.querySelector("g.vf-notehead path") || sn.querySelector("g.vf-notehead");
      const sb = sn.getBoundingClientRect();
      const hb = head ? head.getBoundingClientRect() : sb;
      return {
        headLeft: hb.left - sr.left,
        headRight: hb.right - sr.left,
        allRight: sb.right - sr.left,
        yMid: (hb.top + hb.bottom) / 2 - sr.top
      };
    });
    const m0Notes = notes.filter((n) => n.yMid < 120).sort((a, b) => a.headLeft - b.headLeft);
    const m1Notes = notes.filter((n) => n.yMid >= 120).sort((a, b) => a.headLeft - b.headLeft);
    const timeSig = svg.querySelector("g.vf-timesignature");
    const clefs = [...svg.querySelectorAll("g.vf-clef")].sort(
      (a, b) => a.getBoundingClientRect().top - b.getBoundingClientRect().top
    );
    return {
      ok: true,
      barlineX,
      maxHeadRight: Math.max(...notes.map((n) => n.headRight)),
      maxAllRight: Math.max(...notes.map((n) => n.allRight)),
      m1LastHeadRight: m1Notes[m1Notes.length - 1]?.headRight ?? -1,
      m1LastAllRight: m1Notes[m1Notes.length - 1]?.allRight ?? -1,
      m0FirstHeadLeft: m0Notes[0]?.headLeft ?? -1,
      m0TimeRight: timeSig ? timeSig.getBoundingClientRect().right - sr.left : -1,
      m1FirstHeadLeft: m1Notes[0]?.headLeft ?? -1,
      m1ClefRight: clefs[1] ? clefs[1].getBoundingClientRect().right - sr.left : -1
    };
  });
  if (!geomCheckL6.ok) fail(`L6：字形几何读取失败——${geomCheckL6.reason}`);
  const headGapL6 = geomCheckL6.barlineX - geomCheckL6.m1LastHeadRight;
  const allGapL6 = geomCheckL6.barlineX - geomCheckL6.maxAllRight;
  if (!(headGapL6 >= 6)) {
    fail(`L6：m1 末格符头右缘应 < 小节线 − 6px，实测 barline=${geomCheckL6.barlineX.toFixed(1)} headRight=${geomCheckL6.m1LastHeadRight.toFixed(1)} gap=${headGapL6.toFixed(2)}px`);
  }
  if (!(allGapL6 > 0)) {
    fail(`L6：音符整体（含符尾/附点）不得越过小节线，实测 barline=${geomCheckL6.barlineX.toFixed(1)} maxAllRight=${geomCheckL6.maxAllRight.toFixed(1)}`);
  }
  const m0LeftGap = geomCheckL6.m0FirstHeadLeft - geomCheckL6.m0TimeRight;
  const m1LeftGap = geomCheckL6.m1FirstHeadLeft - geomCheckL6.m1ClefRight;
  if (!(m0LeftGap >= 6) || !(m1LeftGap >= 6)) {
    fail(`L6：首格音符不得贴近谱头（应 ≥6px），实测 m0Gap=${m0LeftGap.toFixed(2)}px m1Gap=${m1LeftGap.toFixed(2)}px`);
  }
  pass(`L6：576 末格符头距小节线 ${headGapL6.toFixed(1)}px（≥6px）、含符尾/附点整体余量 ${allGapL6.toFixed(1)}px；首格距谱头 m0=${m0LeftGap.toFixed(1)}px / m1=${m1LeftGap.toFixed(1)}px`);

  // ── L7（577 SCORE-DROP-LABEL-OVERFLOW-1）：悬停末格/首格，参考线标签完整在容器内且无横向滚动条 ──
  // 切八分铅笔，分别悬停 m0 首格(tick0)、m0 末格(tick14)、m1 首格(tick16)、m1 末格(tick30)：
  // 每点断言：① data-score-drop-label 的真实 boundingBox 完全位于 .score-stage 内容盒内；
  // ② .score-stage.scrollWidth <= .score-stage.clientWidth（绝不出横向滚动条）。
  await forceClick(page, '[data-score-dur="2"]', "L7：选八分");
  const svgBoxL7 = await scoreHost.locator("svg").first().boundingBox();
  if (!svgBoxL7) fail("L7：svg boundingBox 不可得");
  const l7Points = [
    { name: "m0首格(tick0)", pair: pairL5(m0RowL5, 0, "L7 m0 tick0"), y: yD5L5 },
    { name: "m0末格(tick14)", pair: pairL5(m0RowL5, 14, "L7 m0 tick14"), y: yD5L5 },
    { name: "m1首格(tick16)", pair: pairL5(m1RowL5, 16, "L7 m1 tick16"), y: yD5M1L5 },
    { name: "m1末格(tick30)", pair: pairL5(m1RowL5, 30, "L7 m1 tick30"), y: yD5M1L5 }
  ];
  for (const pt of l7Points) {
    await page.mouse.move(svgBoxL7.x + pt.pair[1], pt.y);
    await waitSel(page, "[data-score-drop-label]", `L7 ${pt.name}：参考线标签在场`, "visible");
    const checkL7 = await page.evaluate(() => {
      const stage = document.querySelector(".score-stage");
      const label = document.querySelector("[data-score-drop-label]");
      if (!stage || !label) return { ok: false, reason: "stage/label missing" };
      const sr = stage.getBoundingClientRect();
      const lr = label.getBoundingClientRect();
      // stage 边框各 1px → 内边界为 [sr.left+1, sr.right-1] × [sr.top+1, sr.bottom-1]
      return {
        ok: true,
        scrollWidth: stage.scrollWidth,
        clientWidth: stage.clientWidth,
        stageLeft: sr.left + 1,
        stageRight: sr.right - 1,
        stageTop: sr.top + 1,
        stageBottom: sr.bottom - 1,
        labelLeft: lr.left,
        labelRight: lr.right,
        labelTop: lr.top,
        labelBottom: lr.bottom,
        text: (label.textContent || "").trim()
      };
    });
    if (!checkL7.ok) fail(`L7 ${pt.name}：读取失败 ${checkL7.reason}`);
    if (checkL7.scrollWidth > checkL7.clientWidth) {
      fail(`L7 ${pt.name}：悬停导致 .score-stage 出横向滚动条（scrollWidth=${checkL7.scrollWidth} > clientWidth=${checkL7.clientWidth}；577 缺陷）`);
    }
    if (
      checkL7.labelLeft < checkL7.stageLeft - 0.5 ||
      checkL7.labelRight > checkL7.stageRight + 0.5 ||
      checkL7.labelTop < checkL7.stageTop - 0.5 ||
      checkL7.labelBottom > checkL7.stageBottom + 0.5
    ) {
      fail(
        `L7 ${pt.name}：标签「${checkL7.text}」超出 .score-stage——label=[${checkL7.labelLeft.toFixed(1)},${checkL7.labelRight.toFixed(1)}]×[${checkL7.labelTop.toFixed(1)},${checkL7.labelBottom.toFixed(1)}] stage=[${checkL7.stageLeft.toFixed(1)},${checkL7.stageRight.toFixed(1)}]×[${checkL7.stageTop.toFixed(1)},${checkL7.stageBottom.toFixed(1)}]`
      );
    }
  }
  pass("L7：577 悬停首格/末格（m0/m1）参考线标签完全在 .score-stage 内且无横向滚动条");

  // ── L8（580 SCORE-SPLIT-UX-1）：右键拆音命中（符头/符杆/音尾/空白/最短时值）+ 悬停高亮提示 ──
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "L8：清空确认框");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "L8：清空后全空");
  await forceClick(page, "[data-score-mode-note]", "L8：切铅笔");
  await forceClick(page, '[data-score-dur="4"]', "L8：选四分");
  const rowsL8 = ((await scoreHost.getAttribute("data-score-tick-rows")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  const a0L8 = pairL5(rowsL8, 0, "L8 tick0");
  const a4L8 = pairL5(rowsL8, 4, "L8 tick4");
  const a8L8 = pairL5(rowsL8, 8, "L8 tick8");
  const a12L8 = pairL5(rowsL8, 12, "L8 tick12");
  const svgBoxL8 = await scoreHost.locator("svg").first().boundingBox();
  if (!svgBoxL8) fail("L8：svg boundingBox 不可得");
  await page.mouse.click(svgBoxL8.x + a0L8[1], yD5L5);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "L8：tick0 四分落音");
  await page.mouse.click(svgBoxL8.x + a8L8[1], yD5L5);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "L8：tick8 四分落音");

  // 读 tick0 四分音符的真实符头与符杆 boundingBox（跳过休止符）
  const readFirstNoteGlyph = () =>
    page.evaluate(() => {
      const notes = [...document.querySelectorAll("[data-score-svg] g.vf-stavenote")];
      for (const sn of notes) {
        const stem = sn.querySelector("g.vf-stem");
        const head = sn.querySelector("g.vf-notehead path") || sn.querySelector("g.vf-notehead");
        if (!stem || !head) continue;
        const hb = head.getBoundingClientRect();
        const sb = stem.getBoundingClientRect();
        if (hb.width > 0 && sb.height > 0) {
          return {
            headX: hb.left + hb.width / 2,
            headY: hb.top + hb.height / 2,
            stemX: sb.left + sb.width / 2,
            stemY: sb.top + sb.height * 0.75
          };
        }
      }
      return null;
    });

  const gL8 = await readFirstNoteGlyph();
  if (!gL8) fail("L8：未能读取首个四分音符的符头/符杆 boundingBox");

  // 1) 悬停符头 → 高亮 + 状态栏提示「右键拆分」
  await page.mouse.move(gL8.headX, gL8.headY);
  await waitSel(page, "[data-score-split-highlight][data-score-split-highlight-splittable='true']", "L8：悬停可拆音符高亮");
  const hoverHintL8 = (await page.locator("[data-score-hover-hint]").textContent()) ?? "";
  if (!hoverHintL8.includes("右键拆分") || !hoverHintL8.includes("从中间拆开")) {
    fail(`L8：悬停符头应提示右键拆分与从中间拆开，实际「${hoverHintL8}」`);
  }

  // 2) 符头右键拆一次（吸附起点 → 走中点 tick2）
  await page.mouse.click(gL8.headX, gL8.headY, { button: "right" });
  await waitSel(page, "[data-score-root][data-score-note-count='3']", "L8：符头右键拆开（2→3 音）");
  const modelL8a = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const h1 = (modelL8a.notes ?? []).find((n) => Math.round(n.startBeats * 4) === 0);
  const h2 = (modelL8a.notes ?? []).find((n) => Math.round(n.startBeats * 4) === 2);
  if (!h1 || !h2 || h1.lengthBeats !== 0.5 || h2.lengthBeats !== 0.5 || h1.pitch !== 74 || h2.pitch !== 74) {
    fail(`L8：符头右键应拆成 [0,2)/[2,4) 两个八分 D5(74)，实际 ${JSON.stringify(modelL8a.notes)}`);
  }

  // 3) 八分网格下悬停+右键最短时值（八分音符）→ 不可拆高亮 + 原因提示
  await page.mouse.move(gL8.headX, gL8.headY);
  await waitSel(page, "[data-score-split-highlight][data-score-split-highlight-splittable='false']", "L8：悬停不可拆八分音符");
  const lockedHintL8 = (await page.locator("[data-score-hover-hint]").textContent()) ?? "";
  if (!lockedHintL8.includes("不能再拆")) fail(`L8：悬停最短时值应说明原因，实际「${lockedHintL8}」`);
  await page.mouse.click(gL8.headX, gL8.headY, { button: "right" });
  await waitStatusContains("八分音符在当前网格下不能再拆", "L8 最短时值右键提示");
  await waitSel(page, "[data-score-root][data-score-note-count='3']", "L8：最短时值右键不拆");

  // 4) Ctrl+Z 撤销后，符杆右键拆一次
  await page.keyboard.press("Control+z");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "L8：撤销拆音回到 2 音");
  const gL8Stem = await readFirstNoteGlyph();
  if (!gL8Stem) fail("L8：撤销后未能读取符杆 boundingBox");
  await page.mouse.click(gL8Stem.stemX, gL8Stem.stemY, { button: "right" });
  await waitSel(page, "[data-score-root][data-score-note-count='3']", "L8：符杆右键拆开（2→3 音）");

  // 5) 音尾（tick8 四分 [8,12) 靠近终点 a12-6 处）右键拆一次 → 走中点 tick10
  await page.mouse.click(svgBoxL8.x + a12L8[1] - 6, yD5L5, { button: "right" });
  await waitSel(page, "[data-score-root][data-score-note-count='4']", "L8：音尾右键拆开（3→4 音）");
  const modelL8b = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const t1 = (modelL8b.notes ?? []).find((n) => Math.round(n.startBeats * 4) === 8);
  const t2 = (modelL8b.notes ?? []).find((n) => Math.round(n.startBeats * 4) === 10);
  if (!t1 || !t2 || t1.lengthBeats !== 0.5 || t2.lengthBeats !== 0.5 || t1.pitch !== 74 || t2.pitch !== 74) {
    fail(`L8：音尾右键应拆成 [8,10)/[10,12) 两个八分 D5(74)，实际 ${JSON.stringify(modelL8b.notes)}`);
  }

  // 6) 空白处（tick4 休止区）右键 → 不拆并提示「这里没有可拆的音」
  await page.mouse.click(svgBoxL8.x + a4L8[1], yD5L5, { button: "right" });
  await waitStatusContains("这里没有可拆的音", "L8 空白处右键提示");
  await waitSel(page, "[data-score-root][data-score-note-count='4']", "L8：空白处右键不拆");
  pass("L8：580 右键拆音全项通过（符头/符杆/音尾走中点、空白不拆、最短时值给原因、悬停高亮与提示）");

  // ── L9（581 SCORE-FOCUS-MODE-1）：实践编辑器「放大 / 聚焦」浮层（A 腿）──
  // 断言（卡面自动门）：
  //   1) 点「放大」→ 卡片覆盖整个应用窗口（对话流与左栏被盖住）、焦点落编辑器根；
  //   2) 同一实例搬家：开/关前后 [data-score-root] 是同一个 DOM 节点（不重挂）；
  //   3) 浮层里谱面宽度 > 1200（宽视口；上限常量 1800），tick-rows 照常自适应；
  //   4) 浮层里悬停虚影中心 vs 实际符头字形中心 ≤ 2px；
  //   5) 浮层里落 3 个音（只进缓冲、不写入）→ 关闭 → 仍 3 音、撤销栈可撤销；
  //   6) Esc 关闭；关闭后回到原滚动位置；开合不写内核。
  await page.setViewportSize({ width: 1920, height: 1080 });
  await new Promise((done) => setTimeout(done, 500));
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "L9：清空确认框");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "L9：清空后全空");
  await forceClick(page, '[data-score-dur="2"]', "L9：选八分");
  // 放大按钮先滚入视野，再记录对话流滚动位置（之后点按钮不再改变滚动）。
  await page.locator("[data-lesson-editor-maximize]").evaluate((el) => el.scrollIntoView({ block: "center" }));
  await new Promise((done) => setTimeout(done, 300));
  const inlineL9 = await page.evaluate(() => {
    const svg = document.querySelector("[data-score-svg] svg");
    const thread = document.querySelector("[data-project-thread]");
    return {
      svgW: svg ? svg.getBoundingClientRect().width : 0,
      maxRender: document.querySelector("[data-score-root]")?.getAttribute("data-score-max-render-width") ?? "",
      scrollTop: thread ? thread.scrollTop : -1
    };
  });
  if (!(inlineL9.svgW > 0) || inlineL9.svgW > 1202) {
    fail(`L9：流内谱面宽应 ≤1200（实际 ${inlineL9.svgW.toFixed(1)}）——578 上限不得回退`);
  }
  if (inlineL9.maxRender !== "1200") fail(`L9：流内宽度上限应 1200，实际「${inlineL9.maxRender}」`);
  // 节点标记：浮层开/关不得重挂实例（标记随同一 DOM 节点存活）。
  await page.evaluate(() => {
    const root = document.querySelector("[data-score-root]");
    if (root) root.__e2eFocusMark = "same-node";
  });

  await forceClick(page, "[data-lesson-editor-maximize]", "L9：点放大");
  await waitSel(page, "[data-lesson-editor-card][data-lesson-editor-focus='true']", "L9：浮层开启");
  await new Promise((done) => setTimeout(done, 700));

  const coverL9 = await page.evaluate(() => {
    const card = document.querySelector("[data-lesson-editor-card]");
    const rail = document.querySelector("[data-entry-rail]");
    const root = document.querySelector("[data-score-root]");
    if (!card) return null;
    const rect = card.getBoundingClientRect();
    const probe = (x, y) => {
      const el = document.elementFromPoint(x, y);
      return { inCard: Boolean(el && card.contains(el)), inRail: Boolean(rail && el && rail.contains(el)) };
    };
    return {
      rect: { left: rect.left, top: rect.top, width: rect.width, height: rect.height },
      viewport: { width: window.innerWidth, height: window.innerHeight },
      railWidth: rail ? rail.getBoundingClientRect().width : -1,
      leftProbe: probe(20, Math.round(window.innerHeight / 2)),
      bottomProbe: probe(Math.round(window.innerWidth / 2), window.innerHeight - 12),
      focusOnRoot: document.activeElement === root,
      closePresent: Boolean(document.querySelector("[data-lesson-editor-focus-close]"))
    };
  });
  if (!coverL9) fail("L9：浮层卡片 [data-lesson-editor-card] 不可得");
  if (!(coverL9.railWidth > 100)) fail("L9：左栏不在场（无法证明侧栏被盖住）");
  if (
    coverL9.rect.left > 0.5 ||
    coverL9.rect.top > 0.5 ||
    coverL9.rect.width < coverL9.viewport.width - 1 ||
    coverL9.rect.height < coverL9.viewport.height - 1
  ) {
    fail(
      `L9：浮层应覆盖整个应用窗口（rect=${JSON.stringify(coverL9.rect)} viewport=${JSON.stringify(coverL9.viewport)}）`
    );
  }
  if (!coverL9.leftProbe.inCard || coverL9.leftProbe.inRail) {
    fail(`L9：左侧对话流栏未被浮层盖住（${JSON.stringify(coverL9.leftProbe)}）`);
  }
  if (!coverL9.bottomProbe.inCard) fail("L9：底部输入区未被浮层盖住");
  if (!coverL9.focusOnRoot) fail("L9：焦点进入浮层时应落在编辑器根 [data-score-root]");
  if (!coverL9.closePresent) fail("L9：浮层右上角应有「关闭」按钮");
  pass(
    `L9：浮层覆盖窗口（${coverL9.rect.width.toFixed(0)}×${coverL9.rect.height.toFixed(0)}；左栏 ${coverL9.railWidth.toFixed(0)}px 与底部输入区均被盖住），焦点在编辑器根`
  );

  // 浮层里宽度 > 1200（上限常量放宽到 1800），578/579 自适应照常。
  const widthL9 = await page.evaluate(() => {
    const root = document.querySelector("[data-score-root]");
    const stage = document.querySelector(".score-stage");
    const svg = document.querySelector("[data-score-svg] svg");
    return {
      svgW: svg ? svg.getBoundingClientRect().width : 0,
      stageW: stage ? stage.getBoundingClientRect().width : 0,
      maxRender: root?.getAttribute("data-score-max-render-width") ?? "",
      stageMax: stage ? getComputedStyle(stage).maxWidth : ""
    };
  });
  if (widthL9.maxRender !== "1800") fail(`L9：浮层宽度上限应为 1800，实际「${widthL9.maxRender}」`);
  if (!(widthL9.svgW > 1200)) {
    fail(`L9：浮层里谱面宽应 >1200（实际 ${widthL9.svgW.toFixed(1)}px，stage=${widthL9.stageW.toFixed(1)}px）`);
  }
  if (widthL9.svgW > 1802) fail(`L9：浮层里谱面宽不应超过 1800（实际 ${widthL9.svgW.toFixed(1)}px）`);
  pass(`L9：浮层谱面宽 ${widthL9.svgW.toFixed(0)}px（>1200，上限 1800，CSS max-width=${widthL9.stageMax}）`);

  const rowsL9 = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
  const geomL9 = (await scoreHost.getAttribute("data-score-pitch-geom")) ?? "";
  const m0RowL9 = rowsL9.split(";").find((row) => row.startsWith("m0:"));
  const m0GeomL9 = geomL9.split(";").find((row) => row.startsWith("m0:"));
  if (!m0RowL9 || !m0GeomL9) fail(`L9：缺 m0 几何（rows=${rowsL9} geom=${geomL9}）`);
  const [topYL9, stepYL9] = m0GeomL9.slice(3).split(",").map(Number);
  const pairL9 = (tick) => {
    const pair = m0RowL9
      .slice(3)
      .split(",")
      .map((item) => item.split("@").map(Number))
      .find(([t]) => t === tick);
    if (!pair) fail(`L9：m0 缺 tick${tick} 锚点（${m0RowL9}）`);
    return pair;
  };
  const svgBoxL9 = await scoreHost.locator("svg").first().boundingBox();
  if (!svgBoxL9) fail("L9：svg boundingBox 不可得");
  const yD5L9 = svgBoxL9.y + topYL9 + stepYL9 * 2; // D5(74) 谱线

  // 1) 悬停 → 虚影在场；落第一个音（tick0）→ 虚影中心 vs 实际符头字形中心 ≤2px
  const p0L9 = pairL9(0);
  await page.mouse.move(svgBoxL9.x + p0L9[1], yD5L9);
  await waitSel(page, "[data-score-preview]", "L9：浮层悬停虚影在场", "attached");
  const ghostL9 = await page.locator("[data-score-preview]").boundingBox();
  if (!ghostL9) fail("L9：浮层内虚影 boundingBox 不可得");
  const ghostCxL9 = ghostL9.x + ghostL9.width / 2;
  const ghostCyL9 = ghostL9.y + ghostL9.height / 2;
  await page.mouse.click(svgBoxL9.x + p0L9[1], yD5L9);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "L9：浮层落第 1 音");
  const glyphL9 = await page.evaluate((gx) => {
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
  }, ghostCxL9);
  if (!glyphL9) fail("L9：浮层里未找到实际符头字形");
  const dxL9 = Math.abs(glyphL9.x - ghostCxL9);
  const dyL9 = Math.abs(glyphL9.y - ghostCyL9);
  if (dxL9 > 2 || dyL9 > 2) {
    fail(
      `L9：浮层里虚影中心 (${ghostCxL9.toFixed(1)},${ghostCyL9.toFixed(1)}) 与实际符头中心 (${glyphL9.x.toFixed(1)},${glyphL9.y.toFixed(1)}) 距离超 2px（dx=${dxL9.toFixed(2)} dy=${dyL9.toFixed(2)}）`
    );
  }
  pass(`L9：浮层里虚影中心 vs 实际符头字形中心 ≤2px（dx=${dxL9.toFixed(2)} dy=${dyL9.toFixed(2)}）`);

  // 2) 再落 2 个音（tick2 / tick4，八分）→ 共 3 音，只进本地缓冲、不写内核。
  for (const item of [
    { tick: 2, want: 2 },
    { tick: 4, want: 3 }
  ]) {
    const pair = pairL9(item.tick);
    await page.mouse.move(svgBoxL9.x + pair[1], yD5L9);
    await page.mouse.click(svgBoxL9.x + pair[1], yD5L9);
    await waitSel(page, `[data-score-root][data-score-note-count='${item.want}']`, `L9：浮层落第 ${item.want} 音`);
  }
  const dirtyL9 = await page.locator("[data-score-root]").getAttribute("data-score-dirty");
  if (dirtyL9 !== "true") fail(`L9：浮层里落 3 音后缓冲应为 dirty（未写入），实际「${dirtyL9}」`);
  if ((await page.locator("[data-score-confirm]").count()) !== 0) fail("L9：浮层里落音不得弹写入确认框");
  pass("L9：浮层里落 3 个音（只进本地缓冲、未写内核）");

  // 3) 关闭 → 同一节点、仍 3 音、滚动位置还原；Ctrl+Z 仍可撤销。
  await forceClick(page, "[data-lesson-editor-focus-close]", "L9：关闭浮层");
  await page
    .waitForFunction(
      () => document.querySelector("[data-lesson-editor-card]")?.getAttribute("data-lesson-editor-focus") === "false",
      { timeout: ASSERT_TIMEOUT_MS }
    )
    .catch(() => fail("L9：点「关闭」后浮层未退出"));
  const afterCloseL9 = await page.evaluate(() => {
    const root = document.querySelector("[data-score-root]");
    const thread = document.querySelector("[data-project-thread]");
    return {
      sameNode: root?.__e2eFocusMark === "same-node",
      noteCount: root?.getAttribute("data-score-note-count") ?? "",
      maxRender: root?.getAttribute("data-score-max-render-width") ?? "",
      scrollTop: thread ? thread.scrollTop : -1
    };
  });
  if (!afterCloseL9.sameNode) fail("L9：浮层开合把编辑器重挂了（要求同一实例搬家，不重新挂载）");
  if (afterCloseL9.noteCount !== "3") {
    fail(`L9：关闭后缓冲里应仍是 3 个音，实际 ${afterCloseL9.noteCount}`);
  }
  if (afterCloseL9.maxRender !== "1200") fail(`L9：关闭后宽度上限应回到 1200，实际「${afterCloseL9.maxRender}」`);
  if (Math.abs(afterCloseL9.scrollTop - inlineL9.scrollTop) > 1) {
    fail(`L9：关闭后应回到原滚动位置（${inlineL9.scrollTop} → ${afterCloseL9.scrollTop}）`);
  }
  pass(`L9：关闭后同一编辑器节点、仍 3 音、上限回 1200、滚动位置还原（scrollTop=${afterCloseL9.scrollTop}）`);

  // 关闭后焦点回到「放大」按钮（a11y）——再敲 Ctrl+Z 前先把焦点放回编辑器根
  // （不点指针：点谱面会落音；focus() 不派发指针事件，只验证撤销栈仍可撤销）。
  await page.locator("[data-score-root]").focus();
  await page.keyboard.press("Control+z");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "L9：关闭后 Ctrl+Z 撤销浮层里的音");
  pass("L9：撤销栈保留（关闭后 Ctrl+Z 3 音 → 2 音）");

  // 4) Esc 关闭；缓冲不变。
  await forceClick(page, "[data-lesson-editor-maximize]", "L9：再次放大");
  await waitSel(page, "[data-lesson-editor-card][data-lesson-editor-focus='true']", "L9：浮层再次开启");
  await page.keyboard.press("Escape");
  await page
    .waitForFunction(
      () => document.querySelector("[data-lesson-editor-card]")?.getAttribute("data-lesson-editor-focus") === "false",
      { timeout: ASSERT_TIMEOUT_MS }
    )
    .catch(() => fail("L9：Esc 未关闭浮层"));
  const noteAfterEscL9 = await page.locator("[data-score-root]").getAttribute("data-score-note-count");
  if (noteAfterEscL9 !== "2") fail(`L9：Esc 关闭不应改动缓冲（期望 2 音，实际 ${noteAfterEscL9}）`);
  pass("L9：Esc 关闭浮层且缓冲不变（2 音）");

  // ── T（615 SCORE-TIE-GESTURE-1）：音尾拖接延音手势 + 可发现性（真浏览器）──
  // 断言：① 从音尾热区拖到下一个同音高音的符头 → 合并成一个长音（延音建立）；
  // ② 拖接中 hover 高亮在场；③ Ctrl+Z 撤销回到两音；④ 非法目标（音高不同）不改
  // 缓冲、状态行给原因（圆滑线边界）、高亮「下一个音」（reject）；⑤ 可发现性：
  // 未选中时「延音接续」按钮可点（非 disabled）且点击给「先点选一个音符再建立
  // 延音」；⑥ 悬停可延长的音 → 提示「拖音尾到后一个音可延长」；音尾热区悬停 →
  // data-score-tie-tail 披露。热区口径：[max(锚x+24, 尾x-20), 尾x-2]（面板
  // tieTailZoneForSegment 同源常量；测试取尾x-10）。
  await page.setViewportSize({ width: 1440, height: 900 });
  await new Promise((done) => setTimeout(done, 300));
  await page.locator("[data-score-root]").scrollIntoViewIfNeeded();
  await new Promise((done) => setTimeout(done, 200));
  // 重置：清空 → 两相邻四分 D5（m0 tick0/tick4）。
  await page.locator("[data-score-clear-all]").click();
  await waitSel(page, "[data-score-clear-confirm]", "T：清空确认框在场");
  await page.locator("[data-score-clear-confirm-apply]").click();
  await waitSel(page, "[data-score-root][data-score-note-count='0']", "T：清空后全空");
  await forceClick(page, "[data-score-mode-note]", "T：切铅笔");
  await forceClick(page, '[data-score-dur="4"]', "T：选四分");
  const rowsT = (await scoreHost.getAttribute("data-score-tick-rows")) ?? "";
  const m0RowT = rowsT.split(";").find((row) => row.startsWith("m0:"));
  if (!m0RowT) fail(`T：data-score-tick-rows 缺 m0 行：${rowsT}`);
  const pairT = (row, tick) =>
    row.slice(3).split(",").map((item) => item.split("@").map(Number)).find(([t]) => t === tick);
  const a0T = pairT(m0RowT, 0);
  const a4T = pairT(m0RowT, 4);
  if (!a0T || !a4T) fail(`T：m0 行缺 tick0/tick4 格点：${m0RowT}`);
  const geomT = ((await scoreHost.getAttribute("data-score-pitch-geom")) ?? "").split(";").find((row) => row.startsWith("m0:"));
  if (!geomT) fail("T：缺 m0 音高几何");
  const [topYT, stepYT] = geomT.slice(3).split(",").map(Number);
  const svgBoxT = await scoreHost.locator("svg").first().boundingBox();
  if (!svgBoxT) fail("T：svg boundingBox 不可得");
  const yD5T = svgBoxT.y + topYT + stepYT * 2; // D5 谱线（两音同高）
  const spanQT = a4T[1] - a0T[1]; // 四分时值段像素宽（热区存在性预检）
  if (spanQT < 30) fail(`T：四分段过窄（${spanQT}px），音尾热区不可用（布局异常）`);
  const tailXT = svgBoxT.x + a4T[1] - 10; // 音尾热区内（尾x-2 左侧 8px）
  const headBT = svgBoxT.x + a4T[1] + 6; // b 符头中心
  await page.mouse.click(svgBoxT.x + a0T[1], yD5T);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "T：tick0 四分落音");
  await page.mouse.click(svgBoxT.x + a4T[1], yD5T);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "T：tick4 四分落音（相邻同音高对）");

  // ⑥ 悬停 a 的符头 → 拖接提示；音尾热区悬停 → data-score-tie-tail 披露。
  await page.mouse.move(headBT - (a4T[1] - a0T[1]) - 6, yD5T);
  await page.waitForFunction(
    () => ((document.querySelector("[data-score-hover-hint]")?.getAttribute("data-score-hover-hint") ?? "").includes("拖音尾到后一个音可延长")),
    { timeout: ASSERT_TIMEOUT_MS }
  ).catch(async () => {
    const hintNow = (await page.locator("[data-score-hover-hint]").getAttribute("data-score-hover-hint")) ?? "";
    fail(`T：悬停可延长音应提示「拖音尾到后一个音可延长」，实际「${hintNow}」`);
  });
  await page.mouse.move(tailXT, yD5T);
  await page.waitForFunction(
    () => Boolean((document.querySelector("[data-score-root]")?.getAttribute("data-score-tie-tail") ?? "").length),
    { timeout: ASSERT_TIMEOUT_MS }
  ).catch(async () => {
    const tailNow = (await page.locator("[data-score-root]").getAttribute("data-score-tie-tail")) ?? "";
    fail(`T：悬停音尾热区应披露 data-score-tie-tail（实际「${tailNow}」）`);
  });
  pass("T：悬停提示可延长 + 音尾热区披露（data-score-tie-tail）");

  // ⑤ 可发现性：未选中时按钮可点 + 状态行提示（不再是纯灰 disabled）。
  const tieButtonT = page.locator("[data-score-tie-establish]");
  if (await tieButtonT.isDisabled()) fail("T：「延音接续」未选中时应可点（615：不再纯灰禁用）");
  const tieTitleT = (await tieButtonT.getAttribute("title")) ?? "";
  if (!tieTitleT.includes("从音尾拖到下一个音")) fail(`T：按钮 title 应说明拖接手势，实际「${tieTitleT}」`);
  if ((await page.locator("[data-score-root]").getAttribute("data-score-selection")) !== "") {
    fail("T：前置——此时不应有选中（后续点击提示的前提）");
  }
  await tieButtonT.click();
  await waitStatusContains("先点选一个音符再建立延音", "T：未选中点击按钮提示");
  pass("T：未选中时「延音接续」可点并提示「先点选一个音符再建立延音」");

  // ① 拖接建立：音尾按下 → 拖到 b 符头 → 松开 = 合并成一个长音。
  await page.mouse.move(tailXT, yD5T);
  await page.mouse.down();
  await page.mouse.move(headBT, yD5T, { steps: 4 });
  await waitSel(page, "[data-score-tie-hint='hover']", "T：拖接中 hover 高亮在场", "attached");
  await page.mouse.up();
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "T：拖接建立延音（两音合一）");
  const modelT = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const mergedT = (modelT.notes ?? [])[0];
  if (!mergedT || mergedT.startBeats !== 0 || mergedT.lengthBeats !== 2 || mergedT.pitch !== 74) {
    fail(`T：合并应得 D5 四分×2（start 0 / 长 2 拍 / pitch 74），实际 ${JSON.stringify(modelT.notes)}`);
  }
  await waitStatusContains("延音建立", "T：状态行确认建立");
  await shot(page, "practice-tie-gesture-615.png", "音尾拖接建立延音后");
  pass("T：音尾拖到下一个同音高音 → 延音建立（合并 D5 0–2 拍；hover 高亮在场）");

  // ③ Ctrl+Z 撤销覆盖新手势。
  await page.keyboard.press("Control+z");
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "T：Ctrl+Z 撤销延音（回到两音）");
  const undoNotesT = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model")).notes ?? [];
  const shapeT = undoNotesT.map((note) => `${note.startBeats}:${note.lengthBeats}:${note.pitch}`).sort().join(",");
  if (shapeT !== "0:1:74,1:1:74") fail(`T：撤销后应为两个四分 D5（0:1:74,1:1:74），实际 ${shapeT}`);
  pass("T：Ctrl+Z 撤销拖接延音（回到 0:1:74 + 1:1:74）");

  // ④ 非法目标（音高不同）：橡皮删 b → 落一个 E5 四分 @tick4 → 拖 a 音尾到它 →
  //    不建立 + 原因（圆滑线边界）+ reject 高亮在「下一个音」上。
  await forceClick(page, "[data-score-mode-erase]", "T：切橡皮删 b");
  await page.mouse.click(headBT, yD5T);
  await waitSel(page, "[data-score-root][data-score-note-count='1']", "T：橡皮删除第二个四分");
  await forceClick(page, "[data-score-mode-note]", "T：切回铅笔");
  await page.mouse.click(svgBoxT.x + a4T[1], svgBoxT.y + topYT + stepYT); // E5 谱线（F5 下一级）
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "T：tick4 落 E5 四分");
  const preRejectT = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model")).notes ?? [];
  await page.mouse.move(tailXT, yD5T);
  await page.mouse.down();
  await page.mouse.move(headBT, svgBoxT.y + topYT + stepYT, { steps: 4 });
  await page.mouse.up();
  await waitStatusContains("音高不同", "T：非法目标（音高不同）提示");
  const statusRejectT = (await page.locator("[data-score-root]").getAttribute("data-score-status")) ?? "";
  if (!statusRejectT.includes("圆滑线")) fail(`T：音高不同的原因应说明圆滑线边界，实际「${statusRejectT}」`);
  await waitSel(page, "[data-score-root][data-score-note-count='2']", "T：非法目标不建立（仍两音）");
  const afterRejectT = JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model")).notes ?? [];
  if (JSON.stringify(preRejectT) !== JSON.stringify(afterRejectT)) {
    fail(`T：非法目标不得改缓冲——before=${JSON.stringify(preRejectT)} after=${JSON.stringify(afterRejectT)}`);
  }
  const rejectElT = page.locator("[data-score-tie-hint='reject']");
  if ((await rejectElT.count()) !== 1) fail(`T：应恰有 1 个 reject 高亮（实际 ${await rejectElT.count()}）`);
  pass("T：非法目标（音高不同）→ 不建立 + 原因（含圆滑线边界）+ 缓冲原样 + reject 高亮");

  // ── N（563 LESSON-EDITOR-HYGIENE-1）：无片段占位/新建按钮的编号口径 ──
  // 判定窗口内没有片段时占位与「新建片段」必须用 1 基小节号（与题面同单位），
  // 不得出现 0 基拍号（旧文案把窗口 [0,8) 写成「第 0–8 拍」）。这里固定一次
  // 「本题窗口内没有片段」的加载：拦 GET /agent/lesson/answer_clip 回
  // found=false（其余请求仍走 mock、不是自建组件），让占位稳定出现后再断言。
  await resetMock();
  const answerClipFallback = async (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        ok: true,
        step_id: PRACTICE_STEP_ID,
        answer_track: "答题一",
        window: [0, 8],
        found: false,
        reason: "e2e-563-no-clip"
      })
    });
  await page.route("**/agent/lesson/answer_clip*", answerClipFallback);
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  await waitSel(page, "[data-lesson-editor-placeholder]", "N：本题无片段占位（563）");
  await waitSel(page, "[data-lesson-new-clip]", "N：新建片段按钮（563）");
  const nHintText = ((await page.locator("[data-lesson-new-clip-hint]").first().innerText()) ?? "").trim();
  const nButtonText = ((await page.locator("[data-lesson-new-clip]").first().innerText()) ?? "").trim();
  const nPlaceholderText = ((await page.locator("[data-lesson-editor-placeholder]").first().innerText()) ?? "").trim();
  if (!nHintText.includes("本题的第 1–2 小节还没有片段")) {
    fail(`N：占位应含 1 基小节号「本题的第 1–2 小节还没有片段」，实际「${nHintText}」`);
  }
  if (!nHintText.includes("新建后即可在谱面上写节奏与音高")) fail(`N：占位缺少引导文案，实际「${nHintText}」`);
  if (!nButtonText.includes("新建片段（第 1–2 小节）")) {
    fail(`N：新建按钮应含「新建片段（第 1–2 小节）」，实际「${nButtonText}」`);
  }
  if (/第\s*0\s*(小节|拍)/.test(nPlaceholderText)) {
    fail(`N：占位出现 0 基编号（第 0 小节/第 0 拍），实际「${nPlaceholderText}」`);
  }
  pass(`N：无片段占位=1 基小节号（${nButtonText}），无第 0 小节/第 0 拍`);
  // 截图证据：把占位滚进视口（只影响取证截图，不改状态/断言）。
  await page.locator("[data-lesson-editor-placeholder]").first().scrollIntoViewIfNeeded();
  await shot(page, "practice-placeholder-563.png", "563 无片段占位（1 基小节号）");
  await page.unroute("**/agent/lesson/answer_clip*", answerClipFallback);

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 534-D6B1 实践步接缝消除（fallback 嵌入面板）E2E ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation-practice",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation-practice）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

    // 预热：吸收 vite Re-optimizing 的 full page reload（531/534-D6A 加固同款；不触断言）。
    await resetMock();
    await page.goto(`${vite.url}/app/?surface=project&lessonSurface=conversation`, {
      timeout: VITE_TIMEOUT_MS,
      waitUntil: "domcontentloaded"
    });
    for (let attempt = 1; attempt <= 3; attempt++) {
      await page.waitForSelector("[data-lesson-conversation]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
      await page
        .evaluate(() => {
          window.__e2ePreheatToken = Date.now();
        })
        .catch(() => {});
      await new Promise((done) => setTimeout(done, 1200));
      const stable = await page.evaluate(() => Boolean(window.__e2ePreheatToken)).catch(() => false);
      if (stable) {
        log(`PREHEAT 收敛（attempt ${attempt}）`);
        break;
      }
      log(`PREHEAT 被 full-reload 重置（attempt ${attempt}），重等收敛`);
    }

    const { consoleErrors } = await runJourney(page, vite.url, mock);
    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-conversation-practice-mock-requests.json"),
      JSON.stringify(
        { scenario: "lesson-conversation-practice", requests: mock.state.requests, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-practice-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`RESULT PASS（卡 §三.4 五条断言全过；截图 practice-embedded.png）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-practice-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-practice-failure.png"), fullPage: false }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-practice-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
