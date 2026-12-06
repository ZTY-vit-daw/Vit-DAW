/*
 * 600 LESSON-HINT-RELOAD-1：对话面答错提示在刷新/重进后可复看（浏览器级 DOM 旅程）。
 *
 * 装置：mock agent（缺省端口 18817，scenario="lesson-conversation"）+ vite dev
 * （VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 断言（卡片 §目标 1/2 + 自动门）：
 *   A attempt=0（开场/知识点 teach 相位）跨 3s 轮询不请求 /agent/lesson/hint；
 *   B 答错提交（内存回执 hint）→ 具体提示当场可见（既有行为，不弱化）；
 *   C 刷新页面（内存 hint 丢失）→ 组件经既有只读 E5 hint 恢复具体提示（具体文案
 *     在场、通用兜底「还不对——再听一遍…」不再出现），且 hint 请求计数增加；
 *   D 再次重进（第二次 reload）→ 仍能恢复（每次重挂一次只读恢复，不重复叠加）；
 *   E 恢复后课程不被阻塞：选对提交 → 进入 s2 级进节点（判分/相位推进零变化）。
 *
 * 可观察终态驱动：用 mock 请求账里的 `GET /agent/lesson/state` 计数增量作为
 * 「3s 轮询拍」终态信号；提示文案/DOM 锚点作为恢复终态；无固定 sleep 断言。
 *
 * 工件：coord/runs/600-LESSON-HINT-RELOAD-1/run_<时间戳>/（截图/请求账/日志；
 * 不进 git 索引；E2E_ARTIFACT_DIR 可覆盖）。门槛：exit 0 = PASS。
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

// 600 端口：18817（18810+ 段；与 598/597 线运行前错峰，本 run 记录实际占用）。
const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 18817);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "600-LESSON-HINT-RELOAD-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;

// mock 侧 s1 主用题的具体提示（lessonMockScript.mjs LESSON_CONV_Q1.hint 的可见文案面）。
const SPECIFIC_HINT = "再听一遍开头四个音：它们的音高相同吗？";
const GENERIC_FALLBACK = "还不对——再听一遍，留意刚才听到的音高变化。";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload.log"), { flags: "a" });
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

/* ------------------------------ mock 助手 ------------------------------ */

async function postMock(pathname, body) {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}${pathname}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body ?? {})
  });
  const text = await response.text();
  if (!response.ok) fail(`mock POST ${pathname} 失败 HTTP ${response.status}: ${text.slice(0, 300)}`);
  let parsed = null;
  try {
    parsed = JSON.parse(text);
  } catch {
    parsed = null;
  }
  log(`MOCK-ACT POST ${pathname} -> ${response.status}`);
  return parsed;
}

function routeCount(mock, route) {
  return mock.state.requests.filter((row) => row.route === route).length;
}

async function waitStateTicks(mock, count, label) {
  const baseline = routeCount(mock, "GET /agent/lesson/state");
  const deadline = Date.now() + 20_000;
  while (Date.now() < deadline) {
    if (routeCount(mock, "GET /agent/lesson/state") >= baseline + count) return;
    await new Promise((done) => setTimeout(done, 100));
  }
  fail(`${label}：等待 ${count} 拍 3s 状态轮询超时（GET /agent/lesson/state 基线 ${baseline}）`);
}

/* ------------------------------ DOM 助手 ------------------------------ */

async function waitSel(page, selector, label) {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：${selector}`);
}

async function waitText(page, selector, text, label) {
  const deadline = Date.now() + ASSERT_TIMEOUT_MS;
  let actual = "";
  while (Date.now() < deadline) {
    actual = (await page.locator(selector).first().textContent().catch(() => "")) ?? "";
    if (actual.includes(text)) return;
    await new Promise((done) => setTimeout(done, 100));
  }
  fail(`${label}：等待 ${selector} 含「${text}」失败；实际「${actual.slice(0, 200)}」`);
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

/* -------------------------------- 旅程 -------------------------------- */

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  await postMock("/__e2e/lesson/reset", { chapter: "conversation" });
  // 预启动：直接种「已开课、当前=开场」，避免 537 人设问候门改变旅程；本卡不测问候。
  await postMock("/agent/lesson/start", {});

  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });
  // 预热：吸收 vite 首次 Re-optimizing 的 full page reload（既有做法；非断言）。
  for (let attempt = 1; attempt <= 3; attempt += 1) {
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

  // ── A：attempt=0 时不请求只读 hint ──
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "会话面 ready 相位");
  await waitSel(page, "[data-lesson-conv-node='s0_opening'][data-lesson-conv-node-current='true']", "开场节点为当前步");
  await forceClick(page, "[data-lesson-conv-start]", "开场「开始」");
  await waitSel(page, "[data-lesson-conv-node='s1'][data-lesson-conv-node-current='true']", "s1 知识点为当前步");
  await waitSel(page, "[data-lesson-conv-start-quiz]", "「开始测验」在场");
  await waitStateTicks(mock, 1, "A：s1 teach 相位 3s 轮询拍");
  const hintRequestsAtZeroAttempt = routeCount(mock, "POST /agent/lesson/hint");
  if (hintRequestsAtZeroAttempt !== 0) {
    fail(`A：attempt=0 不得请求 /agent/lesson/hint，实际 ${hintRequestsAtZeroAttempt} 次`);
  }
  pass("A：attempt=0 阶段跨 3s 轮询不请求只读 hint（请求账=0）");

  // ── B：答错提交 → 内存回执具体提示在场（既有行为） ──
  await forceClick(page, "[data-lesson-conv-start-quiz]", "「开始测验」");
  await waitSel(page, "[data-lesson-question]", "题目卡进入消息流");
  await waitSel(page, "[data-lesson-option='A']", "选项 A 在场");
  await forceClick(page, "[data-lesson-option='A']", "选择错项 A");
  await forceClick(page, "[data-lesson-submit-answer]", "提交错误答案");
  await waitText(page, "[data-lesson-conv-feedback='wrong']", SPECIFIC_HINT, "B：答错提交后具体提示当场可见（内存回执）");
  pass("B：答错提交后具体提示当场可见（内存回执，既有行为）");
  await shot(page, "00-hint-in-session.png", "答错后内存提示");

  // 之后的一次 3s 轮询不得把具体提示替换掉（有本次反馈=不覆盖）。
  await waitStateTicks(mock, 1, "B：答错后的 3s 轮询拍");
  const feedbackAfterTick = await page.locator("[data-lesson-conv-feedback='wrong']").first().textContent();
  if (!(feedbackAfterTick ?? "").includes(SPECIFIC_HINT)) {
    fail(`B：3s 轮询后具体提示被改掉：${(feedbackAfterTick ?? "").slice(0, 200)}`);
  }
  const hintRequestsInSession = routeCount(mock, "POST /agent/lesson/hint");
  log(`EVIDENCE 内存提示阶段 hint 请求计数=${hintRequestsInSession}（竞赛窗口内可能为 0 或 1，均不覆盖已有反馈）`);
  pass("B：跨 3s 轮询后内存具体提示未被覆盖");

  // ── C：刷新后内存 hint 丢失 → 经 lessonHint 恢复具体提示 ──
  const hintRequestsBeforeReload = routeCount(mock, "POST /agent/lesson/hint");
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conv-phase='ready']", "C：刷新后会话面 ready");
  await waitText(page, "[data-lesson-conv-feedback='wrong']", SPECIFIC_HINT, "C：刷新后经只读 hint 恢复具体提示");
  const hintRequestsAfterReload = routeCount(mock, "POST /agent/lesson/hint");
  if (!(hintRequestsAfterReload > hintRequestsBeforeReload)) {
    fail(`C：刷新后应发出 /agent/lesson/hint 只读恢复请求（前 ${hintRequestsBeforeReload} 后 ${hintRequestsAfterReload}）`);
  }
  const textAfterReload = (await page.locator("[data-lesson-conv-stream]").first().textContent()) ?? "";
  if (textAfterReload.includes(GENERIC_FALLBACK)) {
    fail("C：刷新后仍出现通用兜底话（具体提示恢复失败或被兜底覆盖）");
  }
  pass(`C：刷新后自动恢复具体提示（hint 请求 ${hintRequestsBeforeReload}→${hintRequestsAfterReload}，无通用兜底）`);
  await shot(page, "01-hint-restored-after-reload.png", "刷新后恢复的具体提示");

  // ── D：再次重进（第二次刷新）→ 仍能恢复（恢复幂等、不阻塞） ──
  const hintRequestsBeforeReenter = routeCount(mock, "POST /agent/lesson/hint");
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conv-phase='ready']", "D：再次重进后会话面 ready");
  await waitText(page, "[data-lesson-conv-feedback='wrong']", SPECIFIC_HINT, "D：再次重进后仍恢复具体提示");
  const hintRequestsAfterReenter = routeCount(mock, "POST /agent/lesson/hint");
  if (!(hintRequestsAfterReenter > hintRequestsBeforeReenter)) {
    fail(`D：再次重进应再次只读恢复（前 ${hintRequestsBeforeReenter} 后 ${hintRequestsAfterReenter}）`);
  }
  pass(`D：再次重进仍恢复具体提示（hint 请求 ${hintRequestsBeforeReenter}→${hintRequestsAfterReenter}）`);
  await shot(page, "02-hint-restored-after-reenter.png", "再次重进后恢复的具体提示");

  // ── E：恢复不阻塞课程：选对提交 → s2 级进节点出现 ──
  await forceClick(page, "[data-lesson-option='B']", "选择正确项 B");
  await forceClick(page, "[data-lesson-submit-answer]", "提交正确答案");
  await waitSel(page, "[data-lesson-conv-node='s2'][data-lesson-conv-node-current='true']", "E：正确提交后 s2 级进节点为当前步");
  pass("E：提示恢复后判分/相位推进不受影响（s1→s2）");

  if (pageErrors.length > 0) fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  pass("整轮无未捕获页面异常");
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return {
    consoleErrors,
    hintRequests: {
      atZeroAttempt: hintRequestsAtZeroAttempt,
      inSession: hintRequestsInSession,
      afterReload: hintRequestsAfterReload,
      afterReenter: hintRequestsAfterReenter
    }
  };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 600 LESSON-HINT-RELOAD-1 对话面答错提示重载复看 E2E ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);
  log(`mock port: ${MOCK_PORT}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const evidence = await runJourney(page, vite.url, mock);
    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload-mock-requests.json"),
      JSON.stringify(
        { scenario: "lesson-conversation", hintRequests: evidence.hintRequests, requests: mock.state.requests, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload-console-errors.json"), JSON.stringify(evidence.consoleErrors, null, 2));
    log(`RESULT PASS（答错提示刷新/重进恢复断言全过；截图 3 张）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) {
          await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload-failure.png"), fullPage: false }).catch(() => {});
        }
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-hint-reload-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
