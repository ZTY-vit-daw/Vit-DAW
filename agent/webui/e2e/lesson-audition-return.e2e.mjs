/*
 * 606 LEGAME-AUDITION-RETURN-RUNTIME-1（S3a）：实践步「听听我写的」返听按钮浏览器级旅程。
 *
 * 装置：mock agent（缺省 7881，scenario="lesson-audition-return"——practice 种子 +
 * /agent/legame/audition/* 路由 + no_clip 控制腿）+ vite dev（VITE_AGENT_PROXY→mock）+
 * Playwright chromium headless。真栈 R1 由 lead 按 scripts/audition_answer_smoke.py 跑。
 *
 * 断言：
 *   A 实践步（rhythm 相位）「听听我写的」按钮在场且可用（答题轨已有片段）；
 *   B 点击→返听回执 playing：按钮变「停止返听」、请求账含 POST /agent/legame/audition/answer 200；
 *   C 再点→停止：状态回 idle、请求账含 stop 200；
 *   D 零 wav 面：请求账无 /agent/lesson/audition/play_material、无 start_render；
 *   E 无片段态（POST /__e2e/audition/no_clip 后 reload）：按钮禁用 + 中文说明
 *     「先在谱面上写一个片段」，点击不发返听请求。
 *
 * 工件：coord/runs/606-LEGAME-AUDITION-RETURN-RUNTIME-1/e2e-run_<时间戳>/（每次新目录；
 * E2E_ARTIFACT_DIR 可覆盖）。门槛：exit 0=PASS。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 7881);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "606-LEGAME-AUDITION-RETURN-RUNTIME-1", `e2e-run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const PRACTICE_STEP_ID = "s13_form_free_curve";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-audition-return.log"), { flags: "a" });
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

async function waitSel(page, selector, label, state = "visible") {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：${selector}`);
}

async function shot(page, name, label) {
  const path = resolve(ARTIFACT_DIR, name);
  await page.screenshot({ path, fullPage: false });
  log(`EVIDENCE 截图 ${label}：${path}`);
}

function auditionRequests(mock) {
  return mock.state.requests.filter((row) => row.route.includes("/agent/legame/audition/"));
}

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=conversation`, {
    timeout: VITE_TIMEOUT_MS,
    waitUntil: "domcontentloaded"
  });

  // ── A：实践步返听按钮在场且可用（答题轨已有片段）──
  await waitSel(page, "[data-lesson-practice-editor-present='true']", "实践编辑器区");
  await waitSel(page, "[data-lesson-audition-return]", "返听按钮容器");
  await waitSel(page, "[data-lesson-audition-button='start']", "「听听我写的」按钮");
  const disabledAtStart = await page.locator("[data-lesson-audition-button]").first().isDisabled();
  if (disabledAtStart) fail("答题轨已有片段时「听听我写的」应可用（不因预览态误禁用）");
  if ((await page.locator("[data-lesson-audition-disabled-reason]").count()) !== 0) {
    fail("可用态不应渲染禁用说明");
  }
  pass("A：实践步「听听我写的」按钮在场且可用");
  await shot(page, "practice-audition-idle.png", "返听按钮（idle）");

  // ── B：点击→返听 playing ──
  await page.locator("[data-lesson-audition-button='start']").first().click();
  await page.waitForFunction(
    () => document.querySelector("[data-lesson-audition-return]")?.getAttribute("data-lesson-audition-state") === "playing",
    undefined,
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await waitSel(page, "[data-lesson-audition-button='stop']", "停止返听按钮（播放中）");
  const answerRows = mock.state.requests.filter((row) => row.route === "POST /agent/legame/audition/answer");
  if (answerRows.length !== 1 || answerRows[0].status !== 200) {
    fail(`请求账应有 1 次 POST /agent/legame/audition/answer 200，实际 ${JSON.stringify(answerRows)}`);
  }
  if (mock.auditionReturn.answerCount !== 1 || mock.auditionReturn.playing !== true) {
    fail(`mock 返听态应为播放中（answerCount=${mock.auditionReturn.answerCount}）`);
  }
  pass("B：点击「听听我写的」→ 返听回执 playing（answer 200，按钮变停止返听）");
  await shot(page, "practice-audition-playing.png", "返听播放中");

  // ── C：再点→停止 ──
  await page.locator("[data-lesson-audition-button='stop']").first().click();
  await page.waitForFunction(
    () => document.querySelector("[data-lesson-audition-return]")?.getAttribute("data-lesson-audition-state") === "idle",
    undefined,
    { timeout: ASSERT_TIMEOUT_MS }
  );
  const stopRows = mock.state.requests.filter((row) => row.route === "POST /agent/legame/audition/stop");
  if (stopRows.length !== 1 || stopRows[0].status !== 200) {
    fail(`请求账应有 1 次 POST /agent/legame/audition/stop 200，实际 ${JSON.stringify(stopRows)}`);
  }
  if (mock.auditionReturn.playing !== false) fail("停止后 mock 返听态应非播放");
  pass("C：再点→停止（stop 200，状态回 idle）");

  // ── D：零 wav 面（不渲染 wav、不调文件试听/渲染）──
  const wavRows = mock.state.requests.filter(
    (row) => row.route.includes("/audition/play_material") || row.route.includes("start_render")
  );
  if (wavRows.length !== 0) fail(`返听产品路径不得出现 wav 面请求：${JSON.stringify(wavRows)}`);
  pass("D：请求账零 wav 面（无 play_material/start_render）");

  // ── E：无片段态 → 按钮禁用 + 中文说明，点击不发请求 ──
  const control = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/audition/no_clip`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ noClip: true })
  });
  if (!control.ok) fail(`no_clip 控制腿失败 HTTP ${control.status}`);
  await page.reload({ waitUntil: "domcontentloaded", timeout: VITE_TIMEOUT_MS });
  await waitSel(page, "[data-lesson-audition-return]", "返听按钮容器（无片段态）");
  await waitSel(page, "[data-lesson-audition-disabled-reason]", "禁用说明");
  const reasonText = (await page.locator("[data-lesson-audition-disabled-reason]").first().textContent()) ?? "";
  if (!reasonText.includes("先在谱面上写一个片段")) {
    fail(`禁用说明应含「先在谱面上写一个片段」，实际「${reasonText.trim()}」`);
  }
  const disabledNoClip = await page.locator("[data-lesson-audition-button]").first().isDisabled();
  if (!disabledNoClip) fail("无答题片段时「听听我写的」应禁用（不放假按钮）");
  const answerCountBefore = auditionRequests(mock).filter((row) => row.route.includes("/audition/answer")).length;
  await page.locator("[data-lesson-audition-button]").first().click({ force: true }).catch(() => {});
  await new Promise((done) => setTimeout(done, 300));
  const answerCountAfter = auditionRequests(mock).filter((row) => row.route.includes("/audition/answer")).length;
  if (answerCountAfter !== answerCountBefore) fail("禁用态点击不得发出返听请求");
  pass("E：无片段态按钮禁用 + 中文说明（点击零请求）");
  await shot(page, "practice-audition-disabled.png", "无片段态（禁用+说明）");

  if (consoleErrors.length > 0 || pageErrors.length > 0) {
    fail(`浏览器 console/page 错误不得出现：console=${JSON.stringify(consoleErrors)} page=${JSON.stringify(pageErrors)}`);
  }
  return { consoleErrors, pageErrors };
}

async function main() {
  log("=== 606 S3a 返听按钮（实践步「听听我写的」）E2E ===");
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-audition-return",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-audition-return）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const summary = await runJourney(page, vite.url, mock);
    writeFileSync(resolve(ARTIFACT_DIR, "summary.json"), JSON.stringify({ pass: PASS, ...summary, requests: mock.state.requests }, null, 2));
    log(`PASS ${PASS.length} 项断言`);
  } catch (failure) {
    exitCode = 1;
    log(`FAIL ${failure instanceof Error ? failure.stack ?? failure.message : failure}`);
    if (browser) {
      const page = (await browser.pages())[0];
      if (page) {
        await page.screenshot({ path: resolve(ARTIFACT_DIR, "failure.png") }).catch(() => {});
      }
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop();
    await mock.close();
  }
  process.exit(exitCode);
}

await main();
