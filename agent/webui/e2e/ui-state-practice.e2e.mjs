/*
 * FIX-PRACTICE-UISTATE-1 场景：实践一「轨道目录」未就绪 ≠ 失败（浏览器级 DOM 旅程）。
 *
 * 装置：mock agent（缺省 18791，scenario="lesson-conversation-practice"，
 * uiStateControl=true 启用 /agent/ui/state 可编程闸）
 * + vite dev（VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 闸门（POST /__e2e/ui_state/mode）：
 *   { mode: "ok" }                              正常 200；
 *   { mode: "no_answer_track" }                 200 但轨道表剔除全部「答题*」——复现
 *                                               A1 建轨前抓到的陈旧 ui/state 快照；
 *   { mode: "delay", delayMs }                  delayMs 后 200；
 *   { mode: "fail", failures }                  前 failures 次 5xx（<0 = 永不成功）。
 *
 * 三条腿（卡面验收）：
 *   L1 未就绪持续 >2s → 显示「正在获取轨道目录…」loading（无「新建片段」）→
 *      切 2s 延迟的 ui/state → 编辑器可用且绑定本题片段（不再一次性卡死）。
 *   L2 未就绪 → 一次 5xx → 自动退避重试成功（有 503 证据、无终态错误、编辑器可用）。
 *   L3 重试用尽仍缺答题轨 → 明确错误 + 候选轨名 + 「重新获取轨道目录」按钮
 *      （不是卡死）→ 点重试 + 目录恢复 → 编辑器可用。
 *
 * 工件：每跑新目录 `coord/runs/FIX-PRACTICE-UISTATE-1/run_<时间戳>/`
 * （命中仓库既有「coord/runs/<卡>/run_<时间戳>/」运行工件忽略规则；E2E_ARTIFACT_DIR 可覆盖）。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 18791);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "FIX-PRACTICE-UISTATE-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const PRACTICE_STEP_ID = "s13_form_free_curve";
const APP_URL = "/app/?surface=project&lessonSurface=conversation";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "ui-state-practice.log"), { flags: "a" });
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
const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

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
    await sleep(250);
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

async function waitSel(page, selector, label, state = "visible", timeout = ASSERT_TIMEOUT_MS) {
  try {
    await page.waitForSelector(selector, { timeout, state });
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

async function shot(page, name, label) {
  const path = resolve(ARTIFACT_DIR, name);
  await page.screenshot({ path, fullPage: false });
  log(`EVIDENCE 截图 ${label}：${path}`);
}

/* ------------------------------- 闸门 ------------------------------- */

async function setGate(mock, gate) {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/ui_state/mode`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(gate)
  });
  if (!response.ok) fail(`设置 ui/state 闸门失败 HTTP ${response.status}`);
  await response.json();
  mock.state.uiStateRequests.length = 0;
  log(`GATE ${JSON.stringify(gate)}`);
}

async function loadPracticePage(page, viteUrl, mock, gate) {
  await setGate(mock, gate);
  await page.goto(`${viteUrl}${APP_URL}`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-practice-editor-present='true']", "实践编辑器区在场");
}

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  // ── 热身：吸收 vite 首次 optimize 的 full reload（不触断言）。 ──
  await page.goto(`${viteUrl}${APP_URL}`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-practice-editor-present='true']", "热身：实践编辑器区");
  await sleep(800);

  // ── L1：未就绪持续 >2s → loading（无新建片段/无终态错误）→ 2s 延迟到货 → 编辑器可用 ──
  await loadPracticePage(page, viteUrl, mock, { mode: "no_answer_track" });
  await waitSel(page, "[data-lesson-catalog-loading]", "L1 未就绪显示 loading");
  const loadingText = ((await page.locator("[data-lesson-catalog-loading]").first().innerText()) ?? "").trim();
  if (!loadingText.includes("正在获取轨道目录…")) fail(`L1 loading 文案应含「正在获取轨道目录…」，实际「${loadingText}」`);
  pass("L1 loading 文案为「正在获取轨道目录…」");
  await assertCount(page, "[data-lesson-new-clip]", 0, "L1 未就绪时不渲染「新建片段」");
  await assertCount(page, "[data-lesson-catalog-error]", 0, "L1 未就绪时不是终态错误");
  const attemptBefore = Number(await page.locator("[data-lesson-catalog-loading]").first().getAttribute("data-lesson-catalog-attempt"));
  await sleep(1500);
  const attemptAfter = Number(await page.locator("[data-lesson-catalog-loading]").first().getAttribute("data-lesson-catalog-attempt"));
  if (!(attemptAfter > attemptBefore)) {
    fail(`L1 未就绪 1.5s 后应仍在自动退避重试（attempt ${attemptBefore} → ${attemptAfter}），实际没有新增尝试`);
  }
  pass(`L1 未就绪期间自动退避重试（第 ${attemptBefore} → ${attemptAfter} 次），未卡死`);
  await shot(page, "L1-loading.png", "L1 轨道目录 loading（未就绪，自动重试）");
  // 目录恢复但回执有 2s 网络延迟：成功那一次请求本身延迟 2s。
  await setGate(mock, { mode: "delay", delayMs: 2000 });
  const recoveryStartedAt = Date.now();
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "L1 目录到货后编辑器可用", "visible", 40_000);
  const recoveryMs = Date.now() - recoveryStartedAt;
  if (recoveryMs < 1800) fail(`L1 成功回执应带 2s 延迟（实测 ${recoveryMs}ms 就绪）——延迟腿未生效`);
  const clipID = await page.locator("[data-score-root]").getAttribute("data-score-clip-id");
  if (clipID !== "clip-answer-1") fail(`L1 编辑器应绑定本题片段 clip-answer-1（窗口 0–8），实际 ${clipID}`);
  pass(`L1 2s 延迟 ui/state 到货后编辑器可用（${recoveryMs}ms；绑定 ${clipID}）`);
  await shot(page, "L1-editor-ready.png", "L1 目录到货后编辑器可用");
  await setGate(mock, { mode: "ok" });

  // ── L2：未就绪 → 一次 5xx → 自动退避重试成功（无终态错误） ──
  await loadPracticePage(page, viteUrl, mock, { mode: "no_answer_track" });
  await waitSel(page, "[data-lesson-catalog-loading]", "L2 未就绪显示 loading");
  await setGate(mock, { mode: "fail", failures: 1 });
  // 等到 mock 真的发出过一次 503（该次由目录门的重试请求消费）。
  let saw503 = false;
  const deadline = Date.now() + 20_000;
  while (Date.now() < deadline) {
    if (mock.state.uiStateRequests.some((entry) => entry.status === 503)) {
      saw503 = true;
      break;
    }
    await sleep(100);
  }
  if (!saw503) fail("L2 未观测到 /agent/ui/state 503（失败腿未生效）");
  pass("L2 mock 发出过 /agent/ui/state 503（失败一次）");
  if ((await page.locator("[data-lesson-catalog-error]").count()) > 0) {
    fail("L2 单次 5xx 不应直接进入终态错误（应继续退避重试）");
  }
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "L2 重试成功后编辑器可用", "visible", 40_000);
  const l2Clip = await page.locator("[data-score-root]").getAttribute("data-score-clip-id");
  if (l2Clip !== "clip-answer-1") fail(`L2 重试成功后应绑定 clip-answer-1，实际 ${l2Clip}`);
  const ledger = mock.state.uiStateRequests.map((entry) => entry.status);
  const firstFailIndex = ledger.indexOf(503);
  if (firstFailIndex < 0 || !ledger.slice(firstFailIndex + 1).includes(200)) {
    fail(`L2 请求账应为「503 之后还有 200」（实际 ${JSON.stringify(ledger)}）`);
  }
  pass(`L2 失败一次后自动重试成功（请求账 503→200；绑定 ${l2Clip}）`);
  await setGate(mock, { mode: "ok" });

  // ── L3：重试用尽仍缺答题轨 → 明确错误 + 候选轨名 + 重试按钮；点重试恢复 ──
  await loadPracticePage(page, viteUrl, mock, { mode: "no_answer_track" });
  await waitSel(page, "[data-lesson-catalog-error]", "L3 重试用尽后出现明确错误", "visible", 30_000);
  const errorKind = await page.locator("[data-lesson-catalog-error]").getAttribute("data-lesson-catalog-error-kind");
  if (errorKind !== "missing_track") fail(`L3 错误类型应为 missing_track，实际 ${errorKind}`);
  const errorText = ((await page.locator("[data-lesson-catalog-error-text]").first().innerText()) ?? "").trim();
  if (!errorText.includes("找不到答题轨「答题一」")) fail(`L3 错误应披露缺失的答题轨名，实际「${errorText}」`);
  if (!errorText.includes("已自动重试") && !errorText.includes("多次重试后")) fail(`L3 错误应披露重试次数语义，实际「${errorText}」`);
  const candidates = ((await page.locator("[data-lesson-catalog-candidates]").first().innerText()) ?? "").trim();
  if (!candidates.includes("Track 1")) fail(`L3 应披露候选轨名（Track 1），实际「${candidates}」`);
  pass(`L3 明确错误 + 候选轨名披露（${errorKind}；${candidates}）`);
  const retryButton = page.locator("[data-lesson-catalog-retry]").first();
  if ((await page.locator("[data-lesson-catalog-retry]").count()) === 0) fail("L3 失败态缺少「重新获取轨道目录」重试按钮");
  if (((await retryButton.innerText()) ?? "").trim() !== "重新获取轨道目录") fail("L3 重试按钮文案应为「重新获取轨道目录」");
  await assertCount(page, "[data-lesson-new-clip]", 0, "L3 失败态不渲染「新建片段」（避免点下去才报错）");
  await shot(page, "L3-failed-retry.png", "L3 重试用尽：明确错误 + 候选轨名 + 重试按钮");
  // 目录恢复 → 点重试 → 编辑器可用（证明失败态不是死路）。
  await setGate(mock, { mode: "ok" });
  await retryButton.click({ force: true });
  await waitSel(page, "[data-score-root][data-score-kernel='connected']", "L3 点重试后编辑器可用", "visible", 40_000);
  const l3Clip = await page.locator("[data-score-root]").getAttribute("data-score-clip-id");
  if (l3Clip !== "clip-answer-1") fail(`L3 重试后应绑定 clip-answer-1，实际 ${l3Clip}`);
  pass(`L3 失败态可重试恢复（绑定 ${l3Clip}）——不是卡死`);
  await shot(page, "L3-retry-recovered.png", "L3 点重试后编辑器可用");

  // 步骤身份不回归：仍是实践一（practice1_form）。
  await waitSel(page, "[data-lesson-step-kind='practice1_form']", "仍是实践一步");
  if (pageErrors.length > 0) fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors, mockLedger: mock.state.uiStateRequests };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log("=== FIX-PRACTICE-UISTATE-1 实践一 ui/state 未就绪 ≠ 失败 e2e ===");
  log(`artifact dir: ${ARTIFACT_DIR}`);
  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation-practice",
    uiStateControl: true,
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation-practice，uiStateControl）`);
  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const { consoleErrors, pageErrors, mockLedger } = await runJourney(page, vite.url, mock);
    writeFileSync(
      resolve(ARTIFACT_DIR, "ui-state-practice-evidence.json"),
      JSON.stringify(
        {
          scenario: "ui-state-practice",
          practiceStepID: PRACTICE_STEP_ID,
          gate: mock.state.uiStateGate,
          uiStateRequests: mock.state.uiStateRequests,
          requests: mock.state.requests,
          passed: PASS,
          consoleErrors,
          pageErrors
        },
        null,
        2
      )
    );
    log(`RESULT PASS（卡面三条验收腿全过；最后请求账尾 ${JSON.stringify(mockLedger.slice(-6))}）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "ui-state-practice-evidence.json"),
        JSON.stringify({ failed: true, error: String(failure?.message ?? failure), gate: mock.state.uiStateGate, uiStateRequests: mock.state.uiStateRequests, passed: PASS }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "ui-state-practice-failure.png"), fullPage: false }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "ui-state-practice-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
