/*
 * 508 SCORE-HIGHLIGHT-1：浏览器级 DOM 旅程烟测——谱面音符高亮（emphasis 图层）。
 *
 * 装置：复用 445 既有装置形态（mock agent HTTP 服务 + vite dev + Playwright
 * Chromium headless；断言 = data 层 locator）。页面 = dev-only harness 装置页
 * （src/scoreworkbench/emphasis-harness.html，gallery.html 多页先例同款——
 * vite dev 按路径伺服，不进 build inputs）。零栈：面板本地模式（无内核桥、
 * 不轮询 /agent），mock agent 仅按既有装置形态在场兜底。
 *
 * 旅程：打开 harness 页 → 固定模型 + 固定高亮音集合（pitch+onset 定位）→ 断言：
 *   A. data-score-emphasis-count="3"（高亮音符数）；
 *   B. data-score-emphasis-positions="0.75,2.5,4.5"（高亮位置，拍域）；
 *   C. data-score-emphasis-unmatched="0"（题库登记与谱面一致，无未命中）；
 *   D. SVG 字形层：琥珀填充（EMPHASIS_FILL #b45309）元素 ≥3、琥珀描边在场——
 *      高亮是真实字形样式而非仅 data 属性；
 *   E. 面板根披露 note-count=6、layer 缺省通道不冲突（data-score-selection=""）。
 *
 * 门槛：exit 0 = PASS。工件缺省写 coord/runs/SCORE-HIGHLIGHT-1/run_<时间戳>/
 * （每次运行新目录，可用 E2E_ARTIFACT_DIR 覆盖），不落源码树、不进 git。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 7878);
// 证据目录：本仓库根下 coord/runs/SCORE-HIGHLIGHT-1/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "SCORE-HIGHLIGHT-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000;

// 高亮样式常量（与 render.ts EMPHASIS_FILL/EMPHASIS_STROKE 一致；漂移=断言显形）。
const EMPHASIS_FILL = "#b45309";
const EMPHASIS_STROKE = "#f59e0b";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "score-highlight-journey.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

function fail(message) {
  throw new Error(message);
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
        resolvePromise({
          url: `http://127.0.0.1:${match[1]}`,
          stop: killTree
        });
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

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  // 零栈旅程：harness 装置页（本地模式面板；无内核装载/无 /agent 轮询）。
  const harnessUrl = `${viteUrl}/app/src/scoreworkbench/emphasis-harness.html`;
  log(`STEP 打开 emphasis harness 页：${harnessUrl}`);
  await page.goto(harnessUrl, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  await page.waitForSelector('[data-score-emphasis-harness="true"]', { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  log("PASS-ASSERT harness 装置页在场");

  await page.waitForSelector("[data-score-svg] svg", { timeout: ASSERT_TIMEOUT_MS });
  log("PASS-ASSERT 谱面 SVG 已渲染（进入谱面）");

  // 断言 A/B/C：data 层高亮披露（数/位置/未命中）。
  const count = await page.locator("[data-score-svg]").getAttribute("data-score-emphasis-count");
  if (count !== "3") fail(`高亮音符数期望 3，实际「${String(count)}」`);
  const positions = await page.locator("[data-score-svg]").getAttribute("data-score-emphasis-positions");
  if (positions !== "0.75,2.5,4.5") fail(`高亮位置期望「0.75,2.5,4.5」（拍域），实际「${String(positions)}」`);
  const unmatched = await page.locator("[data-score-svg]").getAttribute("data-score-emphasis-unmatched");
  if (unmatched !== "0") fail(`未命中目标数期望 0，实际「${String(unmatched)}」`);
  log("PASS-ASSERT data 层：高亮 3 音 @ 0.75/2.5/4.5 拍，未命中 0");

  // 断言 D：字形层真实琥珀样式（填充 ≥3 元素 + 描边在场），非仅 data 属性。
  const fillCount = await page.locator(`[data-score-svg] [fill="${EMPHASIS_FILL}"]`).count();
  if (fillCount < 3) fail(`琥珀填充字形期望 ≥3，实际 ${fillCount}`);
  const strokeCount = await page.locator(`[data-score-svg] [stroke="${EMPHASIS_STROKE}"]`).count();
  if (strokeCount < 1) fail(`琥珀描边字形期望 ≥1，实际 ${strokeCount}`);
  log(`PASS-ASSERT 字形层：琥珀填充元素 ${fillCount} 个、描边元素 ${strokeCount} 个`);

  // 断言 E：面板通道并存面——6 音全谱披露；无交互时选中通道为空（不占选中态）。
  await page.waitForSelector('[data-score-root][data-score-note-count="6"]', { timeout: ASSERT_TIMEOUT_MS });
  const selection = await page.locator("[data-score-root]").getAttribute("data-score-selection");
  if (selection !== "") fail(`无交互时期望选中通道为空，实际「${String(selection)}」`);
  log("PASS-ASSERT 面板披露 6 音、选中通道空置（emphasis 不占选中/游标态）");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

async function main() {
  log(`=== 508 SCORE-HIGHLIGHT-1：谱面音符高亮（emphasis 图层）旅程 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
      scenario: "tutor",
      log: (line) => {
        logStream.write(`${line}\n`);
        if (process.env.E2E_MOCK_VERBOSE) console.log(line);
      }
    })
  );
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const { consoleErrors } = await runJourney(page, vite.url);

    const shotPath = resolve(ARTIFACT_DIR, "score-highlight-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log(`RESULT PASS（508 谱面高亮旅程：数/位置/未命中/字形样式/通道并存断言全过）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
    } catch {
      // 失败时证据落盘尽力而为。
    }
    if (browser) {
      try {
        const shotPath = resolve(ARTIFACT_DIR, "score-highlight-journey-failure.png");
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: shotPath, fullPage: true }).catch(() => {});
      } catch {
        // 截图尽力而为。
      }
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    logStream.end();
  }
  process.exit(exitCode);
}

await main();
