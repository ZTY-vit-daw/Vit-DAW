/*
 * 595 D6B-S6-FOCUS-1：乐局对话面 · 焦点稳定性探针（浏览器级 DOM，mock agent + Chromium）。
 *
 * 目标：证明对话面 3s 只读轮询 / 面板同步 / 消息流刷新 / 步骤切换跨多个 tick 后，
 * document.activeElement 不被产品代码抢走。两态：
 *   A 实践步编辑器（fallback 相位嵌入面板）：焦点在编辑器根 [data-score-root] 与
 *     编辑器内工具栏控件时，跨 3s 面板同步 tick + App 8s ui/state 全局刷新后仍在
 *     原元素（或仍在编辑器子树内）。
 *   B 对话输入框：焦点在 [data-project-composer] input 时，跨 3s tick、外部 lesson.*
 *     推进引起的消息流刷新 / 相位刷新 / 步骤切换后仍在同一输入框，且未发送的草稿
 *     文本不被重挂清掉。
 *
 * 装置（零栈）：mock agent（scenario="lesson-conversation-focus"，本场景只在
 * lessonMockScript.mjs 的 pollHeartbeat 钩子下工作；既有场景回执/事件字节零变化）
 * + vite dev（VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 「tick 可观察终态」纪律（卡片要求，禁止固定 sleep 代替断言）：
 *   - mock 每收到一次 GET /agent/lesson/state 追加一条本面不认识的 e2e 心跳事件，
 *     时间轴按产品既有 fail-honest 口径把它计入 [data-lesson-conv-unknown-events]
 *     计数；探针等「计数 > 上一拍」作为一拍轮询已渲染完成的终态信号（不是 sleep）。
 *   - App 级全局刷新（8s 周期轮询为常规来源）用 mock 请求账里的
 *     GET /agent/ui/state 计数增量作为终态信号；观察到增量后再等下一拍 3s
 *     轮询落地，确保全局刷新已在某个渲染提交里生效。
 *   - 每拍记录 activeElement 的 tag/class/data-* 快照（ticks-*.json）；失败时额外
 *     落 focus-failure.json（拍前/拍后快照 + focusin/focusout 事件轨迹 + 截图）。
 *   - 另注入 focusin/focusout 记录器：即使焦点被瞬移后又被还原，也会被抓住。
 *
 * 相位 B 的步骤切换/消息流刷新由探针直接调 mock 的既有 lesson.* 路由完成——
 * 模拟「agent 在对话里经 lesson.* 工具推进，UI 只靠 3s 只读轮询对齐」的真实路径；
 * 不点产品按钮，避免点击本身造成合法焦点转移、污染断言。
 *
 * 工件：coord/runs/595-D6B-S6/run_<时间戳>/（每次运行新目录；截图/日志不进 git；
 * E2E_ARTIFACT_DIR 可覆盖）。门槛：exit 0 = PASS。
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

// 595 端口段 18810–18819（避开 18780–18795 与 18820+ 的其他线占用）。
const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 18811);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "595-D6B-S6", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const TICK_TIMEOUT_MS = 25_000;
// 对话面缺省轮询间隔（LessonConversation / LessonPanel 均 3s；此处只用于超时注释，
// 断言本身全部由可观察终态驱动）。
const PRACTICE_STEP_ID = "s13_form_free_curve";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-focus.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

const PASS = [];

function fail(message, extra = null) {
  if (extra) {
    try {
      writeFileSync(resolve(ARTIFACT_DIR, "focus-failure.json"), JSON.stringify(extra, null, 2));
    } catch {
      // 失败证据落盘尽力而为。
    }
  }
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

/* ------------------------------ 可观察终态助手 ------------------------------ */

/** mock 请求账里某路由（"METHOD path"）的累计数——轮询/刷新是否真的发生。 */
function routeCount(mock, route) {
  return mock.state.requests.filter((row) => row.route === route).length;
}

/** 时间轴 unknown 计数 = 已渲染完成的 3s 状态轮询拍数（heartbeat 场景）。 */
async function readTickCounter(page) {
  return page.evaluate(() => {
    const el = document.querySelector("[data-lesson-conv-unknown-events]");
    if (!el) return 0;
    const value = Number(el.getAttribute("data-lesson-conv-unknown-events") ?? "0");
    return Number.isFinite(value) ? value : 0;
  });
}

/** 等下一拍 3s 面板同步在 DOM 上落地（计数 +1），再让出两帧让提交收敛。 */
async function waitNextPollTick(page, previous, label) {
  try {
    await page.waitForFunction(
      (prev) => {
        const el = document.querySelector("[data-lesson-conv-unknown-events]");
        const value = el ? Number(el.getAttribute("data-lesson-conv-unknown-events") ?? "0") : 0;
        return Number.isFinite(value) && value > prev;
      },
      previous,
      { timeout: TICK_TIMEOUT_MS }
    );
  } catch (failure) {
    fail(
      `${label}：等待下一拍 3s 面板同步（[data-lesson-conv-unknown-events] > ${previous}）失败——${
        failure instanceof Error ? failure.message : failure
      }`,
      await captureFailure(page, `tick-timeout:${label}`)
    );
  }
  const next = await readTickCounter(page);
  await flushFrames(page);
  return next;
}

async function flushFrames(page) {
  await page
    .evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(null)))))
    .catch(() => {});
}

async function waitUntil(check, label, timeoutMs = 20_000, intervalMs = 100) {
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
  fail(`${label} 未在 ${timeoutMs}ms 内达成${lastError ? `（最后错误：${lastError}）` : ""}`);
}

/* ------------------------------ DOM / 焦点助手 ------------------------------ */

async function waitSel(page, selector, label, state = "visible") {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`, await captureFailure(page, `wait:${label}`));
  }
  log(`PASS-ASSERT ${label}：${selector}`);
}

async function assertCount(page, selector, expected, label) {
  const actual = await page.locator(selector).count();
  if (actual !== expected) fail(`${label}：${selector} 期望 ${expected}，实际 ${actual}`, await captureFailure(page, `count:${label}`));
  pass(`${label}（${selector}=${expected}）`);
}

async function waitText(page, selector, snippet, label) {
  try {
    await page.waitForFunction(
      ({ sel, needle }) => {
        const el = document.querySelector(sel);
        return Boolean(el && (el.textContent ?? "").includes(needle));
      },
      { sel: selector, needle: snippet },
      { timeout: ASSERT_TIMEOUT_MS }
    );
  } catch (failure) {
    fail(`${label}：等待 ${selector} 含「${snippet}」失败——${failure instanceof Error ? failure.message : failure}`, await captureFailure(page, `text:${label}`));
  }
  pass(`${label}（消息流出现「${snippet}」）`);
}

/** activeElement 快照（tag、class、data-*、语义归属区域）——每拍落盘。 */
async function readActiveElement(page) {
  return page.evaluate(() => {
    const el = document.activeElement;
    if (!el || el === document.documentElement) {
      return { tag: "HTML_DOCUMENT", id: "", classes: [], data: {}, region: "document", connected: false, text: "", path: [] };
    }
    const data = {};
    if (el.attributes) {
      for (const attr of Array.from(el.attributes)) {
        if (attr.name.startsWith("data-")) data[attr.name] = attr.value;
      }
    }
    const path = [];
    let node = el;
    while (node && node !== document.body && path.length < 5) {
      path.unshift(node.tagName.toLowerCase() + (node.id ? `#${node.id}` : ""));
      node = node.parentElement;
    }
    const inEditor = Boolean(el.closest?.("[data-score-root]"));
    const inComposer = Boolean(el.closest?.("[data-project-composer]"));
    const inConversation = Boolean(el.closest?.("[data-lesson-conversation]"));
    const classes = typeof el.className === "string" ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 8) : [];
    return {
      tag: el.tagName,
      id: el.id || "",
      classes,
      data,
      inEditor,
      inComposer,
      inConversation,
      region: inEditor ? "editor" : inComposer ? "composer" : inConversation ? "conversation" : "outside",
      connected: el.isConnected,
      text: (el.textContent ?? "").trim().replace(/\s+/g, " ").slice(0, 60),
      path
    };
  });
}

/** 聚焦并返回 {handle, snapshot}；handle 用于后续真实身份比较（不是 CSS 再查）。 */
async function focusElement(page, selector, label) {
  const locator = page.locator(selector).first();
  await locator.waitFor({ state: "attached", timeout: ASSERT_TIMEOUT_MS }).catch(async (failure) => {
    fail(`${label}：${selector} 不在 DOM——${failure instanceof Error ? failure.message : failure}`, await captureFailure(page, `focus:${label}`));
  });
  await locator.focus();
  const handle = await page.evaluateHandle(() => document.activeElement);
  const snapshot = await readActiveElement(page);
  log(`FOCUS ${label}：${JSON.stringify(snapshot)}`);
  return { handle, snapshot };
}

/**
 * 断言焦点未被抢走。
 * exact=true  → activeElement 必须仍是同一 DOM 元素；
 * exact=false → 同一元素，或仍在该子树（rootSelector）内（卡片允许「编辑器子树内」）。
 */
async function assertFocusKept(page, handle, beforeSnapshot, { label, rootSelector = "", exact = true, tick = null }) {
  const same = await handle.evaluate((el) => el === document.activeElement).catch(() => false);
  const active = await readActiveElement(page);
  const within = rootSelector ? Boolean(active.inEditor && rootSelector === "[data-score-root]") || Boolean(active.inComposer && rootSelector === "[data-project-composer]") : false;
  const kept = exact ? same : same || within;
  if (!kept) {
    fail(
      `${label}：焦点被抢走（期望 ${exact ? "原元素" : `原元素或 ${rootSelector} 子树内`}；same=${same} within=${within}；` +
        `tick=${tick ?? "n/a"}）`,
      {
        label,
        tick,
        before: beforeSnapshot,
        after: active,
        same,
        within,
        focusEvents: await focusEvents(page),
        recentRequests: []
      }
    );
  }
  pass(`${label}：焦点未丢（same=${same}${exact ? "" : ` within=${within}`}）→ ${active.tag}${active.data["data-score-root"] !== undefined ? "[data-score-root]" : ""}`);
  return active;
}

/** 焦点事件轨迹（focusin/focusout 由 addInitScript 注入记录）——瞬移也抓得住。 */
async function focusEvents(page) {
  return page
    .evaluate(() => (window.__focusProbe?.events ?? []).slice(-80))
    .catch(() => []);
}

async function markFocus(page) {
  await page.evaluate(() => {
    if (!window.__focusProbe) window.__focusProbe = { events: [], mark: 0 };
    window.__focusProbe.mark = window.__focusProbe.events.length;
  });
}

/** 标记之后是否出现「跑到允许区域之外」的 focusin（瞬移/还原也算失败）。 */
async function assertNoStrayFocus(page, allowedRegion, label) {
  const stray = await page
    .evaluate((region) => {
      const probe = window.__focusProbe ?? { events: [], mark: 0 };
      return probe.events
        .slice(probe.mark ?? 0)
        .filter((event) => event.type === "focusin")
        .filter((event) => {
          const target = event.target ?? {};
          if (region === "editor") return !target.inEditor;
          if (region === "composer") return !target.inComposer;
          if (region === "conversation") return !target.inConversation;
          return true;
        })
        .map((event) => ({ at: event.at, type: event.type, target: event.target }))
        .slice(0, 10);
    }, allowedRegion)
    .catch(() => []);
  if (stray.length > 0) {
    fail(`${label}：标记窗口内出现 ${stray.length} 次越界 focusin（焦点瞬移证据）`, {
      label,
      stray,
      focusEvents: await focusEvents(page)
    });
  }
  pass(`${label}：标记窗口内无越界 focusin（${allowedRegion} 区域）`);
}

/** 每拍记录 activeElement 快照并落卷。 */
async function recordTick(page, records, label) {
  const tick = await readTickCounter(page);
  const activeElement = await readActiveElement(page);
  const record = { label, tick, at: new Date().toISOString(), activeElement };
  records.push(record);
  log(
    `TICK ${label}：tickCounter=${tick} activeElement=${JSON.stringify({
      tag: activeElement.tag,
      classes: activeElement.classes,
      region: activeElement.region,
      dataKeys: Object.keys(activeElement.data)
    })}`
  );
  return record;
}

async function captureFailure(page, label) {
  try {
    const activeElement = await readActiveElement(page);
    const focusEventLog = await focusEvents(page);
    const tickCounter = await readTickCounter(page);
    const dom = await page.evaluate(() => ({
      url: window.location.href,
      phase: document.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-phase") ?? "",
      currentStep: document.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-current-step") ?? "",
      fallbackStep: document.querySelector("[data-lesson-conversation]")?.getAttribute("data-lesson-conv-fallback-step") ?? "",
      unknownEvents: document.querySelector("[data-lesson-conv-unknown-events]")?.getAttribute("data-lesson-conv-unknown-events") ?? "",
      hasEditor: Boolean(document.querySelector("[data-score-root]")),
      hasComposer: Boolean(document.querySelector("[data-project-composer]")),
      hasQuestion: Boolean(document.querySelector("[data-lesson-conv-question]")),
      nodes: [...document.querySelectorAll("[data-lesson-conv-node]")].map((el) => ({
        step: el.getAttribute("data-lesson-conv-node"),
        current: el.getAttribute("data-lesson-conv-node-current"),
        state: el.getAttribute("data-lesson-conv-node-state")
      }))
    }));
    return { label, at: new Date().toISOString(), activeElement, focusEventLog, tickCounter, dom };
  } catch (failure) {
    return { label, captureError: failure instanceof Error ? failure.message : String(failure) };
  }
}

/* ------------------------------ mock 路线助手 ------------------------------ */

async function postMock(pathname, body) {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}${pathname}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body ?? {})
  });
  const text = await response.text();
  if (!response.ok) {
    fail(`mock POST ${pathname} 失败 HTTP ${response.status}: ${text.slice(0, 400)}`);
  }
  let parsed = null;
  try {
    parsed = JSON.parse(text);
  } catch {
    parsed = null;
  }
  log(`MOCK-ACT POST ${pathname} -> ${response.status}`);
  return parsed;
}

async function resetMock(chapter) {
  await postMock("/__e2e/lesson/reset", { chapter });
}

/** 等 App 级 /agent/ui/state 全局刷新发生（请求账增量=可观察终态；8s 周期轮询为
 *  常规来源），随后等一拍 3s 轮询落地。 */
async function expectGlobalUiRefresh(page, mock, baseline, label) {
  await waitUntil(
    () => routeCount(mock, "GET /agent/ui/state") > baseline,
    `${label}：等待 App 8s /agent/ui/state 全局刷新`,
    25_000
  );
  const count = routeCount(mock, "GET /agent/ui/state");
  log(`PASS-ASSERT ${label}：8s 全局刷新已发生（GET /agent/ui/state=${count}，基线 ${baseline}）`);
  // 8s 刷新的提交与下一拍 3s 轮询之间不保证顺序；再等一拍轮询落地，确保 8s
  // 刷新已被某个完整渲染提交吸收后再断言焦点（仍由可观察终态驱动）。
  const tick = await readTickCounter(page);
  const nextTick = await waitNextPollTick(page, tick, `${label}：8s 刷新后的下一拍`);
  await flushFrames(page);
  return { uiStateCount: count, tick: nextTick };
}

/** 注入 focusin/focusout 记录器（页面加载前）。 */
async function installFocusRecorder(page) {
  await page.addInitScript(() => {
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
        classes: typeof el.className === "string" ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 6) : [],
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

async function screenshot(page, name, label) {
  const path = resolve(ARTIFACT_DIR, name);
  await page.screenshot({ path, fullPage: false });
  log(`EVIDENCE 截图 ${label}：${path}`);
}

/* ------------------------------- 旅程 A：编辑器 ------------------------------- */

async function runEditorLeg(page, viteUrl, mock) {
  log(`=== 腿 A：实践步编辑器焦点稳定性 ===`);
  await resetMock("practice-embedded");
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  // 预热：吸收 vite 首次 Re-optimizing 的 full page reload（既有一致做法；非断言）。
  for (let attempt = 1; attempt <= 3; attempt++) {
    await page.waitForSelector("[data-lesson-conversation]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await page.evaluate(() => {
      window.__e2ePreheatToken = Date.now();
    }).catch(() => {});
    await new Promise((done) => setTimeout(done, 1200));
    const stable = await page.evaluate(() => Boolean(window.__e2ePreheatToken)).catch(() => false);
    if (stable) {
      log(`PREHEAT 收敛（attempt ${attempt}）`);
      break;
    }
    log(`PREHEAT 被 full-reload 重置（attempt ${attempt}），重等收敛`);
  }

  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='fallback']", "fallback 相位（实践步嵌入面板）");
  const fallbackStep = await page.locator("[data-lesson-conversation]").first().getAttribute("data-lesson-conv-fallback-step");
  if (fallbackStep !== PRACTICE_STEP_ID) {
    fail(`fallback-step 期望 ${PRACTICE_STEP_ID}，实际 ${fallbackStep}`, await captureFailure(page, "fallback-step"));
  }
  pass(`fallback-step 指向实践步（${fallbackStep}）`);
  await waitSel(page, "[data-lesson-panel][data-lesson-phase='ready']", "嵌入面板就绪");
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "实践编辑器连接内核（谱面桥装载完成）");
  await waitSel(page, "[data-score-root]", "实践编辑器根在场");

  // 等第一拍心跳，确认轮询通道已建立（此后每拍都有可观察计数）。
  const tick0 = await waitNextPollTick(page, 0, "腿 A：轮询通道建立");
  log(`PASS-ASSERT 腿 A：3s 面板同步通道已建立（unknown 计数=${tick0}）`);

  const ticks = [];

  // ── A1：焦点在编辑器根，跨 3 拍 3s 面板同步 ──
  const editorFocus = await focusElement(page, "[data-score-root]", "腿 A：编辑器根");
  if (editorFocus.snapshot.region !== "editor" || editorFocus.snapshot.tag !== "DIV") {
    fail(`腿 A：聚焦后 activeElement 应为编辑器根 div，实际 ${JSON.stringify(editorFocus.snapshot)}`, await captureFailure(page, "a1-focus"));
  }
  pass("腿 A：焦点已落在编辑器根 [data-score-root]");
  await markFocus(page);
  let tick = tick0;
  for (let index = 1; index <= 3; index += 1) {
    tick = await waitNextPollTick(page, tick, `腿 A：第 ${index} 拍 3s 面板同步`);
    await recordTick(page, ticks, `A1-editor-root-tick-${index}`);
    await assertFocusKept(page, editorFocus.handle, editorFocus.snapshot, {
      label: `腿 A A1：编辑器根跨第 ${index} 拍仍持焦点`,
      tick
    });
  }
  await assertNoStrayFocus(page, "editor", "腿 A A1：3 拍内编辑器区域无越界 focusin");
  await screenshot(page, "01-editor-root-focus.png", "腿 A：编辑器根持焦点");

  // ── A2：焦点在编辑器内工具栏控件，跨 3 拍仍在编辑器子树内 ──
  const toolbarFocus = await focusElement(page, "[data-score-mode-note]", "腿 A：编辑器工具栏「铅笔」");
  if (toolbarFocus.snapshot.region !== "editor") {
    fail(`腿 A：工具栏控件应在编辑器子树内，实际 ${JSON.stringify(toolbarFocus.snapshot)}`, await captureFailure(page, "a2-focus"));
  }
  pass("腿 A：焦点已落在编辑器内工具栏控件（[data-score-mode-note]）");
  await markFocus(page);
  for (let index = 1; index <= 3; index += 1) {
    tick = await waitNextPollTick(page, tick, `腿 A：工具栏第 ${index} 拍 3s 面板同步`);
    await recordTick(page, ticks, `A2-editor-toolbar-tick-${index}`);
    await assertFocusKept(page, toolbarFocus.handle, toolbarFocus.snapshot, {
      label: `腿 A A2：编辑器工具栏跨第 ${index} 拍仍持焦点（或仍在编辑器子树内）`,
      rootSelector: "[data-score-root]",
      exact: false,
      tick
    });
  }
  await assertNoStrayFocus(page, "editor", "腿 A A2：3 拍内编辑器区域无越界 focusin");

  // ── A3：跨 App 8s 全局 /agent/ui/state 刷新后仍持焦点 ──
  await page.locator("[data-score-root]").focus();
  await flushFrames(page);
  const editorRefocus = await page.evaluateHandle(() => document.activeElement);
  const editorRefocusSnapshot = await readActiveElement(page);
  await markFocus(page);
  const uiBaseline = routeCount(mock, "GET /agent/ui/state");
  const globalRefresh = await expectGlobalUiRefresh(page, mock, uiBaseline, "腿 A：全局刷新");
  tick = globalRefresh.tick;
  await recordTick(page, ticks, "A3-editor-root-after-global-refresh");
  await assertFocusKept(page, editorRefocus, editorRefocusSnapshot, {
    label: "腿 A A3：跨 App 8s 全局刷新后编辑器根仍持焦点",
    tick: globalRefresh.tick
  });
  await assertNoStrayFocus(page, "editor", "腿 A A3：全局刷新窗口内编辑器区域无越界 focusin");

  // 终态：编辑器根仍持焦点且仍在编辑器子树内。
  const finalActive = await readActiveElement(page);
  if (finalActive.region !== "editor") {
    fail(`腿 A 终态：activeElement 应仍在编辑器区域，实际 ${JSON.stringify(finalActive)}`, await captureFailure(page, "a-final"));
  }
  pass(`腿 A 终态：activeElement 仍在编辑器子树内（${finalActive.tag}，tick=${tick}）`);

  writeFileSync(resolve(ARTIFACT_DIR, "ticks-editor.json"), JSON.stringify({ fallbackStep, ticks }, null, 2));
  return ticks;
}

/* ------------------------------- 旅程 B：输入框 ------------------------------- */

async function runComposerLeg(page, viteUrl, mock) {
  log(`=== 腿 B：对话输入框焦点稳定性（消息流刷新/相位刷新/步骤切换）===`);
  // 切到缺省会话 roster（同 mock server 内 reset），并预启动乐局——避免 537
  // 人设问候门占据相位；随后整页重载让会话面从 /agent/lesson/state 对齐。
  await resetMock("focus-chat");
  await postMock("/agent/lesson/start", {});
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "会话面 ready 相位");
  await waitSel(page, "[data-lesson-conv-node='s0_opening'][data-lesson-conv-node-current='true']", "开场节点为当前步");
  await waitSel(page, "[data-project-composer] input.v5-composer-input:not([disabled])", "对话输入框可用");
  const tick0 = await waitNextPollTick(page, 0, "腿 B：轮询通道建立");
  log(`PASS-ASSERT 腿 B：3s 面板同步通道已建立（unknown 计数=${tick0}）`);

  const ticks = [];
  let tick = tick0;

  // ── B1：输入框持焦点 + 未发送草稿，跨 2 拍 3s 面板同步 ──
  const composerSelector = "[data-project-composer] input.v5-composer-input";
  const composerFocus = await focusElement(page, composerSelector, "腿 B：对话输入框");
  if (!composerFocus.snapshot.inComposer) {
    fail(`腿 B：聚焦后 activeElement 应在输入框，实际 ${JSON.stringify(composerFocus.snapshot)}`, await captureFailure(page, "b1-focus"));
  }
  pass("腿 B：焦点已落在对话输入框");
  await page.keyboard.type("先记一半：", { delay: 10 });
  const draft = "先记一半：";
  const inputValue = () => page.locator(composerSelector).inputValue();
  if ((await inputValue()) !== draft) fail(`腿 B：键盘输入后草稿期望「${draft}」，实际「${await inputValue()}」`);
  await markFocus(page);
  for (let index = 1; index <= 2; index += 1) {
    tick = await waitNextPollTick(page, tick, `腿 B：第 ${index} 拍 3s 面板同步`);
    await recordTick(page, ticks, `B1-composer-tick-${index}`);
    await assertFocusKept(page, composerFocus.handle, composerFocus.snapshot, {
      label: `腿 B B1：输入框跨第 ${index} 拍仍持焦点`,
      tick
    });
    if ((await inputValue()) !== draft) {
      fail(`腿 B B1：第 ${index} 拍后未发送草稿被改动（期望「${draft}」，实际「${await inputValue()}」）`, await captureFailure(page, "b1-draft"));
    }
  }
  await assertNoStrayFocus(page, "composer", "腿 B B1：2 拍内无越界 focusin");

  // ── B2：消息流刷新（真实 chat 往返）后焦点仍回输入框并跨拍稳定 ──
  const stream = "[data-lesson-conv-stream]";
  await page.locator(composerSelector).fill("同音反复是什么意思？");
  await page.locator("[data-project-composer] .v5-composer-send").click();
  await waitText(page, stream, "同一个音连续出现", "腿 B B2：对话回复进入消息流");
  // 发送点击会把焦点短暂交给发送按钮（人工动作）；消息流刷新后把焦点放回输入框，
  // 再跨拍断言——输入框不会因消息流刷新被重挂/抢焦点。
  await page.locator(composerSelector).focus();
  const composerRefocus = await page.evaluateHandle(() => document.activeElement);
  const composerRefocusSnapshot = await readActiveElement(page);
  if (!composerRefocusSnapshot.inComposer) {
    fail(`腿 B B2：消息流刷新后重新聚焦输入框失败：${JSON.stringify(composerRefocusSnapshot)}`, await captureFailure(page, "b2-focus"));
  }
  await markFocus(page);
  tick = await waitNextPollTick(page, tick, "腿 B：消息流刷新后的 3s 面板同步");
  await recordTick(page, ticks, "B2-composer-after-chat-reply");
  await assertFocusKept(page, composerRefocus, composerRefocusSnapshot, {
    label: "腿 B B2：消息流刷新后输入框持焦点",
    tick
  });
  await assertNoStrayFocus(page, "composer", "腿 B B2：消息流刷新窗口内无越界 focusin");

  // ── B3：外部 lesson.* 推进引起的步骤切换（s0 开场 → s1 知识点），
  //        焦点在输入框；UI 只经 3s 只读轮询对齐。 ──
  await postMock("/agent/lesson/continue", {});
  await waitSel(page, "[data-lesson-conv-node='s1'][data-lesson-conv-node-current='true']", "步骤切换后 s1 为当前步");
  tick = await waitNextPollTick(page, tick, "腿 B：步骤切换后的 3s 面板同步");
  await recordTick(page, ticks, "B3-composer-after-step-switch");
  await assertFocusKept(page, composerRefocus, composerRefocusSnapshot, {
    label: "腿 B B3：步骤切换（s0→s1）后输入框仍持焦点",
    tick
  });
  await assertNoStrayFocus(page, "composer", "腿 B B3：步骤切换窗口内无越界 focusin");

  // ── B4：相位刷新（s1 teach → main 并发题，消息流新增题目卡）后焦点稳定 ──
  await postMock("/agent/lesson/continue", {});
  await waitSel(page, "[data-lesson-conv-question]", "相位刷新后题目卡进入消息流");
  await waitSel(page, "[data-lesson-option='B']", "选项 B 在场");
  tick = await waitNextPollTick(page, tick, "腿 B：相位刷新后的 3s 面板同步");
  await recordTick(page, ticks, "B4-composer-after-phase-advance");
  await assertFocusKept(page, composerRefocus, composerRefocusSnapshot, {
    label: "腿 B B4：相位刷新（teach→main 出题）后输入框仍持焦点",
    tick
  });

  // ── B5：判分反馈消息进流（attempt_wrong 事件经轮询渲染）后焦点稳定 ──
  await postMock("/agent/lesson/submit_answer", { choice_key: "C" });
  await waitSel(page, "[data-lesson-conv-feedback='wrong']", "错误判分反馈进入消息流");
  tick = await waitNextPollTick(page, tick, "腿 B：判分反馈后的 3s 面板同步");
  await recordTick(page, ticks, "B5-composer-after-feedback");
  await assertFocusKept(page, composerRefocus, composerRefocusSnapshot, {
    label: "腿 B B5：判分反馈消息刷新后输入框仍持焦点",
    tick
  });

  // ── B6：圆点状态更新（s2 节点入流、圆点数增加）+ 步骤切换后焦点稳定 ──
  const dotsBefore = await page.locator("[data-lesson-conv-dot]").count();
  await postMock("/agent/lesson/submit_answer", { choice_key: "B" });
  await waitSel(page, "[data-lesson-conv-node='s2'][data-lesson-conv-node-current='true']", "正确提交后 s2 为当前步（步骤切换）");
  tick = await waitNextPollTick(page, tick, "腿 B：圆点更新后的 3s 面板同步");
  await recordTick(page, ticks, "B6-composer-after-dot-update");
  await assertFocusKept(page, composerRefocus, composerRefocusSnapshot, {
    label: "腿 B B6：步骤切换（s1→s2）与圆点更新后输入框仍持焦点",
    tick
  });
  const dotsAfter = await page.locator("[data-lesson-conv-dot]").count();
  if (!(dotsAfter > dotsBefore)) {
    fail(`腿 B B6：圆点状态应更新（步骤切换增加节点圆点），前后均为 ${dotsBefore}`, await captureFailure(page, "b6-dots"));
  }
  pass(`腿 B B6：圆点数随步骤切换更新（${dotsBefore} → ${dotsAfter}）`);
  await assertNoStrayFocus(page, "composer", "腿 B B4–B6：无越界 focusin");
  await screenshot(page, "02-composer-focus.png", "腿 B：输入框持焦点（步骤切换后）");

  // 终态：输入框仍是 activeElement（精确同一元素）。
  const finalActive = await readActiveElement(page);
  if (!finalActive.inComposer) {
    fail(`腿 B 终态：activeElement 应在输入框，实际 ${JSON.stringify(finalActive)}`, await captureFailure(page, "b-final"));
  }
  pass(`腿 B 终态：activeElement 仍在对话输入框（tick=${tick}）`);

  writeFileSync(resolve(ARTIFACT_DIR, "ticks-composer.json"), JSON.stringify({ ticks, dotsBefore, dotsAfter }, null, 2));
  return ticks;
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 595 D6B-S6-FOCUS-1 对话面焦点稳定性探针 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);
  log(`mock port: ${MOCK_PORT}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation-focus",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation-focus）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    await installFocusRecorder(page);

    const consoleErrors = [];
    const pageErrors = [];
    page.on("console", (message) => {
      if (message.type() === "error") consoleErrors.push(message.text());
    });
    page.on("pageerror", (error) => pageErrors.push(String(error)));

    const editorTicks = await runEditorLeg(page, vite.url, mock);
    const composerTicks = await runComposerLeg(page, vite.url, mock);

    // 页面不得有未捕获异常（渲染层稳定性的硬门槛；console.error 落卷不判门槛）。
    if (pageErrors.length > 0) {
      fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`, await captureFailure(page, "page-errors"));
    }
    pass("整轮无未捕获页面异常");
    log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);

    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-conversation-focus-mock-requests.json"),
      JSON.stringify({ scenario: "lesson-conversation-focus", requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-focus-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-conversation-focus-focus-events.json"),
      JSON.stringify(await focusEvents(page), null, 2)
    );
    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-conversation-focus-summary.json"),
      JSON.stringify(
        {
          scenario: "lesson-conversation-focus",
          mockPort: MOCK_PORT,
          editorTicks: editorTicks.length,
          composerTicks: composerTicks.length,
          lessonStateRequests: routeCount(mock, "GET /agent/lesson/state"),
          uiStateRequests: routeCount(mock, "GET /agent/ui/state"),
          consoleErrorCount: consoleErrors.length,
          passed: PASS
        },
        null,
        2
      )
    );
    log(`RESULT PASS（腿 A 编辑器 ${editorTicks.length} 拍 / 腿 B 输入框 ${composerTicks.length} 拍）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-focus-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) {
          await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-focus-failure.png"), fullPage: false }).catch(() => {});
        }
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-focus-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
