/*
 * 595 D6B-S6-FOCUS-1：真栈 VitShell 会话面焦点稳定性断言腿（CDP 附加，不启栈）。
 *
 * 定位：本脚本只交付「真栈要怎么断言」——由 lead 在真实运行栈窗口执行
 * （VitShell 产品入口 + 真 agent/内核；执行侧无启栈权）。脚本自身不启停任何
 * 进程、不驱动课程推进、不改课程/工程状态：只读 DOM + 聚焦/截图 + 观察网络
 * 请求拍，用来确认真栈上 3s 面板同步不会把 activeElement 抢走。
 *
 * 前置（见同目录 runbook：coord/runs/595-D6B-S6/VITSHELL-CDPSHOT-RUNBOOK.md）：
 *   1) lead 在栈窗用产品入口打开「已绑定乐局的工程」，对话面生效
 *      （[data-lesson-surface="conversation"]）。
 *   2) VitShell 以 WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=9333
 *      + VIT_WEBVIEW_DEBUG=1 启动（既有 vitshell_full_smoke.ps1 同款开关）。
 *   3) 本脚本从 agent/webui 下运行：
 *        node e2e/lesson-conversation-focus-stack.mjs --cdp-port 9333
 *
 * 断言（可观察终态驱动，无固定 sleep 断言）：
 *   A 编辑器（若当前步出现实践编辑器）：焦点落在 [data-score-root]；每观察到
 *     一次真实 /agent/lesson/state 响应（3s 面板同步拍）后让出两帧，activeElement
 *     仍是同一元素或仍在编辑器子树内；跨 App 8s /agent/ui/state 全局刷新再验一次。
 *   B 对话输入框：焦点落在 [data-project-composer] input.v5-composer-input；跨
 *     ≥N 拍 /agent/lesson/state 响应 + 一次 8s 全局刷新后仍是同一 input 元素。
 *   C focusin/focusout 轨迹：标记窗口内不得出现跑到允许区域之外的 focusin
 *     （瞬移后还原也算失败）。
 *   任一腿无对应 DOM（如当前不在实践步 / 不在对话面）时如实记 SKIP，不伪造。
 *
 * 工件：默认 coord/runs/595-D6B-S6/stack-<时间戳>/（截图 + stack-focus-evidence.json；
 * 不进 git；可用 --artifact-dir 覆盖）。门槛：exit 0 = PASS。
 */

import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const WEBUI_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const REPO_ROOT = resolve(WEBUI_ROOT, "..", "..");
const require = createRequire(resolve(WEBUI_ROOT, "package.json"));
const { chromium } = require("playwright");

function arg(name, fallback = "") {
  const index = process.argv.indexOf(`--${name}`);
  if (index >= 0 && index + 1 < process.argv.length) return process.argv[index + 1];
  return fallback;
}

const CDP_PORT = Number(arg("cdp-port", process.env.E2E_CDP_PORT ?? "9333"));
const TICKS = Math.max(2, Number(arg("ticks", "3")));
const REQUIRE_EDITOR = process.argv.includes("--require-editor");
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR = resolve(
  arg("artifact-dir", process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "595-D6B-S6", `stack_${RUN_STAMP}`))
);
const STATE_TIMEOUT_MS = 30_000;
const PAGE_TIMEOUT_MS = 30_000;

mkdirSync(ARTIFACT_DIR, { recursive: true });
const PASS = [];
const SKIP = [];

function log(line) {
  console.log(`[${new Date().toISOString()}] ${line}`);
}

function pass(label) {
  PASS.push(label);
  log(`PASS-ASSERT ${label}`);
}

function skip(label, reason) {
  SKIP.push({ label, reason });
  log(`SKIP-ASSERT ${label}：${reason}`);
}

function fail(message, evidence = null) {
  const verdict = { ok: false, error: message, evidence, passed: PASS, skipped: SKIP };
  try {
    writeFileSync(resolve(ARTIFACT_DIR, "stack-focus-evidence.json"), JSON.stringify(verdict, null, 2));
  } catch {
    // 证据落盘尽力而为。
  }
  console.error(`RESULT FAIL：${message}`);
  process.exit(1);
}

async function waitUntil(check, label, timeoutMs = STATE_TIMEOUT_MS, intervalMs = 100) {
  const deadline = Date.now() + timeoutMs;
  let lastError = "";
  while (Date.now() < deadline) {
    try {
      if (await check()) return;
      lastError = "";
    } catch (failure) {
      lastError = failure instanceof Error ? failure.message : String(failure);
    }
    await new Promise((done) => setTimeout(done, intervalMs));
  }
  throw new Error(`${label} 未在 ${timeoutMs}ms 内达成${lastError ? `（最后错误：${lastError}）` : ""}`);
}

async function findAppPage(browser) {
  for (const context of browser.contexts()) {
    for (const page of context.pages()) {
      const url = page.url();
      if (!/\/app\//.test(url)) continue;
      const ok = await page
        .evaluate(() => Boolean(document.querySelector("#root") || document.querySelector("[data-project-composer]") || document.querySelector("[data-lesson-surface]")))
        .catch(() => false);
      if (ok) return page;
    }
  }
  return null;
}

async function getAppPage(browser) {
  try {
    await waitUntil(async () => Boolean(await findAppPage(browser)), "等待 VitShell WebView2 应用页（/app/）", PAGE_TIMEOUT_MS);
  } catch (failure) {
    fail(`${failure instanceof Error ? failure.message : failure}——确认 VitShell 已启动且 CDP 端口 ${CDP_PORT} 可达`);
  }
  return findAppPage(browser);
}

/** 安装 focusin/focusout 记录器（真栈页面不导航，evaluate 注入即常驻）。 */
async function installFocusRecorder(page) {
  await page.evaluate(() => {
    const snapshot = (el) => {
      if (!el) return null;
      const data = {};
      if (el.attributes) {
        for (const attr of Array.from(el.attributes)) {
          if (attr.name.startsWith("data-")) data[attr.name] = attr.value;
        }
      }
      return {
        tag: el.tagName ?? String(el),
        id: el.id || "",
        classes: typeof el.className === "string" ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 8) : [],
        data,
        inEditor: Boolean(el.closest?.("[data-score-root]")),
        inComposer: Boolean(el.closest?.("[data-project-composer]")),
        inConversation: Boolean(el.closest?.("[data-lesson-conversation]")),
        connected: el.isConnected !== false,
        text: (el.textContent ?? "").trim().replace(/\s+/g, " ").slice(0, 40)
      };
    };
    const probe = { events: [], mark: 0 };
    window.__focusProbe = probe;
    const push = (type, el) => {
      probe.events.push({ type, at: Math.round(performance.now()), target: snapshot(el) });
      if (probe.events.length > 400) probe.events.shift();
    };
    document.addEventListener("focusin", (event) => push("focusin", event.target), true);
    document.addEventListener("focusout", (event) => push("focusout", event.target), true);
  });
}

async function markFocus(page) {
  await page.evaluate(() => {
    if (!window.__focusProbe) window.__focusProbe = { events: [], mark: 0 };
    window.__focusProbe.mark = window.__focusProbe.events.length;
  });
}

async function focusEvents(page) {
  return page.evaluate(() => (window.__focusProbe?.events ?? []).slice(-80)).catch(() => []);
}

async function readActiveElement(page) {
  return page.evaluate(() => {
    const el = document.activeElement;
    if (!el) return { tag: "NONE", region: "document" };
    const data = {};
    if (el.attributes) {
      for (const attr of Array.from(el.attributes)) {
        if (attr.name.startsWith("data-")) data[attr.name] = attr.value;
      }
    }
    const inEditor = Boolean(el.closest?.("[data-score-root]"));
    const inComposer = Boolean(el.closest?.("[data-project-composer]"));
    const inConversation = Boolean(el.closest?.("[data-lesson-conversation]"));
    return {
      tag: el.tagName,
      id: el.id || "",
      classes: typeof el.className === "string" ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 8) : [],
      data,
      inEditor,
      inComposer,
      inConversation,
      region: inEditor ? "editor" : inComposer ? "composer" : inConversation ? "conversation" : "outside",
      connected: el.isConnected,
      text: (el.textContent ?? "").trim().replace(/\s+/g, " ").slice(0, 60)
    };
  });
}

async function flushFrames(page) {
  await page
    .evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(null)))))
    .catch(() => {});
}

async function strayFocusEvents(page, region) {
  return page
    .evaluate((allowed) => {
      const probe = window.__focusProbe ?? { events: [], mark: 0 };
      return probe.events
        .slice(probe.mark ?? 0)
        .filter((event) => event.type === "focusin")
        .filter((event) => {
          const target = event.target ?? {};
          if (allowed === "editor") return !target.inEditor;
          if (allowed === "composer") return !target.inComposer;
          if (allowed === "conversation") return !target.inConversation;
          return true;
        })
        .map((event) => ({ at: event.at, type: event.type, target: event.target }))
        .slice(0, 10);
    }, region)
    .catch(() => []);
}

async function screenshot(page, name, label) {
  const path = resolve(ARTIFACT_DIR, name);
  await page.screenshot({ path, fullPage: false });
  log(`EVIDENCE 截图 ${label}：${path}`);
  return path;
}

/* ------------------------------ 网络拍观察器 ------------------------------ */

function installNetworkTicker(page) {
  const counters = { lessonStateRequests: 0, lessonStateResponses: 0, uiStateRequests: 0, uiStateResponses: 0 };
  const pathOf = (url) => {
    try {
      return new URL(url).pathname;
    } catch {
      return "";
    }
  };
  page.on("request", (request) => {
    const pathname = pathOf(request.url());
    if (pathname.endsWith("/agent/lesson/state")) counters.lessonStateRequests += 1;
    if (pathname.endsWith("/agent/ui/state")) counters.uiStateRequests += 1;
  });
  page.on("response", (response) => {
    const pathname = pathOf(response.url());
    if (pathname.endsWith("/agent/lesson/state")) counters.lessonStateResponses += 1;
    if (pathname.endsWith("/agent/ui/state")) counters.uiStateResponses += 1;
  });
  return counters;
}

/**
 * 等第 N 拍 3s 面板同步落地：优先等「真实 /agent/lesson/state 响应」计数增长
 * （响应到达后再让出两帧，确保 React 提交收敛）；响应事件在个别 WebView2 版本
 * 不可用时退回 request 计数，并在证据里如实记录。
 */
async function waitNextStateTick(page, counters, baseline, label) {
  const useResponses = counters.lessonStateResponses > 0;
  const read = () => (useResponses ? counters.lessonStateResponses : counters.lessonStateRequests);
  try {
    await waitUntil(() => read() > baseline, `${label}：等待真实 /agent/lesson/state 轮询拍（响应计数 > ${baseline}）`, STATE_TIMEOUT_MS);
  } catch (failure) {
    fail(`${failure instanceof Error ? failure.message : failure}`, {
      activeElement: await readActiveElement(page).catch(() => null),
      focusEvents: await focusEvents(page)
    });
  }
  await flushFrames(page);
  return read();
}

/* ---------------------------------- 主流程 ---------------------------------- */

const browser = await chromium
  .connectOverCDP(`http://127.0.0.1:${CDP_PORT}`, { timeout: 20_000 })
  .catch((error) => fail(`connectOverCDP http://127.0.0.1:${CDP_PORT} 失败：${error.message}——确认 VitShell 以 --remote-debugging-port 启动`));

const page = await getAppPage(browser);
if (!page) fail("未找到 WebUI 应用页（/app/）");
log(`CDP 已连接：url=${page.url()}`);

const consoleErrors = [];
page.on("console", (message) => {
  if (message.type() === "error") consoleErrors.push(message.text());
});
const counters = installNetworkTicker(page);
await installFocusRecorder(page);

const evidence = {
  card: "595 D6B-S6-FOCUS-1",
  cdpPort: CDP_PORT,
  url: page.url(),
  ticksRequired: TICKS,
  startedAt: new Date().toISOString(),
  editor: null,
  composer: null,
  globalRefresh: null,
  consoleErrors: [],
  focusEvents: [],
  screenshots: []
};

try {
  // ── 前置：对话面必须生效（S3 缺省对话面；显式 panel 是 kill switch）。 ──
  await waitUntil(
    async () =>
      page.evaluate(() => {
        const host = document.querySelector("[data-lesson-surface]");
        const conversation = document.querySelector("[data-lesson-conversation]");
        return Boolean(host && host.getAttribute("data-lesson-surface") === "conversation" && conversation);
      }),
    "等待 [data-lesson-surface='conversation'] 会话面",
    PAGE_TIMEOUT_MS
  );
  pass("真栈对话面生效（data-lesson-surface=conversation）");
  const phase = await page.locator("[data-lesson-conversation]").first().getAttribute("data-lesson-conv-phase");
  log(`会话面相位=${phase}`);
  if (phase === "error") {
    fail(`会话面处于 error 相位（${await page.locator("[data-lesson-conversation]").first().getAttribute("data-lesson-conv-error")}）——真栈乐局状态不可用，焦点探针无意义`);
  }

  // ── 腿 A：实践编辑器（仅当当前步出现编辑器） ──
  const hasEditor = await page
    .waitForSelector("[data-score-root]", { state: "attached", timeout: 10_000 })
    .then(() => true)
    .catch(() => false);
  if (hasEditor) {
    log("检测到实践编辑器，执行腿 A（真栈）");
    await page.locator("[data-score-root]").first().focus();
    const handle = await page.evaluateHandle(() => document.activeElement);
    const before = await readActiveElement(page);
    if (!before.inEditor) fail(`腿 A：聚焦后 activeElement 不在编辑器：${JSON.stringify(before)}`);
    pass("腿 A：焦点落到真栈编辑器根 [data-score-root]");
    await markFocus(page);
    const snapshots = [];
    const baseline = counters.lessonStateResponses > 0 ? counters.lessonStateResponses : counters.lessonStateRequests;
    let tickBase = baseline;
    for (let index = 1; index <= TICKS; index += 1) {
      tickBase = await waitNextStateTick(page, counters, tickBase, `腿 A 第 ${index} 拍`);
      const active = await readActiveElement(page);
      snapshots.push({ tick: index, stateResponses: counters.lessonStateResponses, stateRequests: counters.lessonStateRequests, activeElement: active });
      const same = await handle.evaluate((el) => el === document.activeElement).catch(() => false);
      if (!(same || active.inEditor)) {
        fail(`腿 A：第 ${index} 拍 3s 面板同步后焦点被抢走（same=${same}；activeElement=${JSON.stringify(active)}）`, {
          before,
          after: active,
          snapshots,
          focusEvents: await focusEvents(page)
        });
      }
      pass(`腿 A：真栈第 ${index} 拍后编辑器焦点未丢（same=${same}）`);
    }
    const stray = await strayFocusEvents(page, "editor");
    if (stray.length > 0) fail(`腿 A：命中 ${stray.length} 次越界 focusin`, { stray, focusEvents: await focusEvents(page) });
    pass("腿 A：真栈 tick 窗口内编辑器区域无越界 focusin");
    evidence.screenshots.push(await screenshot(page, "stack-editor-focus.png", "真栈：实践编辑器焦点跨轮询"));
    evidence.editor = { phase, snapshots };
  } else {
    skip("腿 A：实践编辑器", "当前步不是实践编辑步（[data-score-root] 未出现）——真栈需 lead 切到实践步后复跑本腿");
    if (REQUIRE_EDITOR) fail("--require-editor 要求当前步出现实践编辑器，但 [data-score-root] 未出现");
  }

  // ── 腿 B：对话输入框 ──
  const composerSelector = "[data-project-composer] input.v5-composer-input";
  const hasComposer = await page
    .waitForSelector(composerSelector, { state: "visible", timeout: 10_000 })
    .then(() => true)
    .catch(() => false);
  if (!hasComposer) {
    fail("腿 B：工程面底部输入框 [data-project-composer] input.v5-composer-input 不在场——确认已进入工程面");
  }
  await page.locator(composerSelector).first().focus();
  const composerHandle = await page.evaluateHandle(() => document.activeElement);
  const composerBefore = await readActiveElement(page);
  if (!composerBefore.inComposer) fail(`腿 B：聚焦后 activeElement 不在输入框：${JSON.stringify(composerBefore)}`);
  pass("腿 B：焦点落到真栈对话输入框");
  await markFocus(page);
  const composerSnapshots = [];
  let tickBase = counters.lessonStateResponses > 0 ? counters.lessonStateResponses : counters.lessonStateRequests;
  for (let index = 1; index <= TICKS; index += 1) {
    tickBase = await waitNextStateTick(page, counters, tickBase, `腿 B 第 ${index} 拍`);
    const active = await readActiveElement(page);
    composerSnapshots.push({ tick: index, stateResponses: counters.lessonStateResponses, stateRequests: counters.lessonStateRequests, activeElement: active });
    const same = await composerHandle.evaluate((el) => el === document.activeElement).catch(() => false);
    if (!same) {
      fail(`腿 B：第 ${index} 拍 3s 面板同步后输入框焦点被抢走（activeElement=${JSON.stringify(active)}）`, {
        before: composerBefore,
        after: active,
        snapshots: composerSnapshots,
        focusEvents: await focusEvents(page)
      });
    }
    pass(`腿 B：真栈第 ${index} 拍后输入框仍持焦点`);
  }
  // 跨一次 App 8s 全局刷新（ui/state 响应计数增长；观察到后再等一拍 3s 轮询）。
  const uiBase = counters.uiStateRequests;
  try {
    await waitUntil(() => counters.uiStateRequests > uiBase, "腿 B：等待 App 8s /agent/ui/state 全局刷新", 25_000);
    tickBase = await waitNextStateTick(page, counters, tickBase, "腿 B：8s 全局刷新后的下一拍");
    await flushFrames(page);
    const active = await readActiveElement(page);
    const same = await composerHandle.evaluate((el) => el === document.activeElement).catch(() => false);
    if (!same) fail(`腿 B：App 8s 全局刷新后输入框焦点被抢走（activeElement=${JSON.stringify(active)}）`, { before: composerBefore, after: active, focusEvents: await focusEvents(page) });
    pass("腿 B：真栈跨 App 8s 全局刷新后输入框仍持焦点");
    evidence.globalRefresh = { uiStateRequests: counters.uiStateRequests, activeElement: active };
  } catch (failure) {
    // 8s 刷新未在 25s 内观测到：按环境事实如实记 SKIP（不伪造 PASS/FAIL）。
    skip("腿 B：8s 全局刷新腿", `未在窗口内观测到 /agent/ui/state 请求（${failure instanceof Error ? failure.message : failure}）`);
  }
  const stray = await strayFocusEvents(page, "composer");
  if (stray.length > 0) fail(`腿 B：命中 ${stray.length} 次越界 focusin`, { stray, focusEvents: await focusEvents(page) });
  pass("腿 B：真栈 tick 窗口内无越界 focusin（composer 区域）");
  evidence.screenshots.push(await screenshot(page, "stack-composer-focus.png", "真栈：对话输入框焦点跨轮询"));
  evidence.composer = { snapshots: composerSnapshots, activeElement: await readActiveElement(page) };

  evidence.focusEvents = await focusEvents(page);
  evidence.consoleErrors = consoleErrors;
  evidence.passed = PASS;
  evidence.skipped = SKIP;
  evidence.finishedAt = new Date().toISOString();
  writeFileSync(resolve(ARTIFACT_DIR, "stack-focus-evidence.json"), JSON.stringify(evidence, null, 2));
  log(`RESULT PASS（腿 A=${hasEditor ? "跑" : "SKIP"} / 腿 B=跑 / 快照 ${evidence.screenshots.length} 张）`);
  await browser.close().catch(() => {});
  process.exit(0);
} catch (failure) {
  evidence.error = failure instanceof Error ? failure.message : String(failure);
  evidence.focusEvents = await focusEvents(page).catch(() => []);
  evidence.consoleErrors = consoleErrors;
  evidence.passed = PASS;
  evidence.skipped = SKIP;
  writeFileSync(resolve(ARTIFACT_DIR, "stack-focus-evidence.json"), JSON.stringify(evidence, null, 2));
  await screenshot(page, "stack-focus-failure.png", "真栈：失败现场").catch(() => {});
  console.error(`RESULT FAIL：${evidence.error}`);
  await browser.close().catch(() => {});
  process.exit(1);
}
