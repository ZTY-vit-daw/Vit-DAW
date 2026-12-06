/*
 * 492 SCORE-PICKUP-WEB-1：浏览器级 DOM 旅程烟测——场景 4 驱动（带弱起的谱面卡）。
 *
 * 装置：复用 445 既有装置形态（mock agent HTTP 服务 + vite dev + Playwright
 * Chromium headless；断言 = DOM locator data-tutor-*），见
 * coord/runs/E2E-WEBUI-SKELETON-1/gates.md。mock 用 scenario="tutor-score-pickup"
 * （mockAgentServer.mjs 场景 4；场景 1 脚本数据与回执形状零改动）。
 *
 * 旅程：surface=project 自动开场 → 材料卡（弱起主题，未装载）→ 装载 → 查看谱面 →
 * 断言（mock 回执 pickup_beats=0.5 + 单项 3/4，内容到 12 拍）：
 *   A. 第一条小节线画在弱起之后：data-tutor-score-barline-beats 首值 "0.5"
 *      （= 弱起结束处），全序列 "0.5,3.5,6.5,9.5,12.5"（5 条小节线）；
 *   B. 谱面行数：1 弱起行 + 4 完整小节 = 5 个 g.vf-stave；
 *      data-tutor-score-measures="4"（总小节数不含弱起段）；
 *   C. 第一个小节号是 1：data-tutor-score-first-full-measure="1"；弱起披露
 *      data-tutor-score-pickup="0.5"；谱面头 24 音 · 3/4；
 *      拍号只在小节 0 谱头出现 1 组（3/4 全程不变）。
 *
 * 已知伪象绕开（437/443/445/486 同款）：按钮 force click。门槛：exit 0 = PASS。
 * 工件缺省写 coord/runs/SCORE-PICKUP-WEB-1/run_<时间戳>/（每次运行新目录，可用
 * E2E_ARTIFACT_DIR 覆盖），不落源码树、不进 git。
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
// 工件目录：本仓库根下 coord/runs/SCORE-PICKUP-WEB-1/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "SCORE-PICKUP-WEB-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000;

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "score-pickup-journey.log"), { flags: "a" });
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

async function forceClick(page, selector, label) {
  const locator = page.locator(selector);
  try {
    await locator.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await locator.click({ force: true });
  } catch (failure) {
    fail(`${label}：强制点击 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ACT ${label}：已 force click ${selector}`);
}

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  log(`STEP 打开工程面：${viteUrl}/app/?surface=project`);
  await page.goto(`${viteUrl}/app/?surface=project`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  // 自动开场（tutor 控件挂载=开场成功）
  await page.waitForSelector("[data-tutor-progress]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  log("PASS-ASSERT 自动开场（tutor 控件在场）");

  // 材料卡（弱起主题，未装载）
  await page.waitForSelector('[data-tutor-material][data-tutor-material-title="弱起主题"][data-tutor-material-loaded="false"]', {
    timeout: ASSERT_TIMEOUT_MS
  });
  log("PASS-ASSERT 材料卡在场（弱起主题，未装载）");

  // 装载 → 已装载 + 挂音源
  await forceClick(page, "[data-tutor-material-load]", "装载到工程");
  await page.waitForSelector('[data-tutor-material][data-tutor-material-loaded="true"]', { timeout: ASSERT_TIMEOUT_MS });
  await page.waitForSelector('[data-tutor-material-instrument][data-tutor-material-instrument-attached="true"]', {
    timeout: ASSERT_TIMEOUT_MS
  });
  log("PASS-ASSERT 材料已装载+已挂音源");

  // 查看谱面（带弱起谱：24 音，pickup_beats=0.5 + 单项 3/4）
  await page.waitForSelector('[data-tutor-material][data-tutor-score-available="true"]', { timeout: ASSERT_TIMEOUT_MS });
  await forceClick(page, "[data-tutor-score-toggle]", "查看谱面");
  await page.waitForSelector("[data-tutor-score-view]", { timeout: ASSERT_TIMEOUT_MS });
  await page.waitForSelector("[data-tutor-score-svg] svg", { timeout: ASSERT_TIMEOUT_MS });

  // 断言 C：谱面头披露（24 音；拍号 3/4）+ 弱起披露 + 第一个完整小节号
  const notesText = (await page.locator("[data-tutor-score-notes]").textContent()) ?? "";
  if (!notesText.includes("24 音")) fail(`谱面音符数期望含「24 音」，实际「${notesText}」`);
  const timesigText = (await page.locator("[data-tutor-score-timesig]").textContent()) ?? "";
  if (timesigText !== "3/4") fail(`谱面拍号期望「3/4」，实际「${timesigText}」`);
  const pickupAttr = await page.locator("[data-tutor-score-svg]").getAttribute("data-tutor-score-pickup");
  if (pickupAttr !== "0.5") fail(`弱起披露期望「0.5」，实际「${String(pickupAttr)}」`);
  const firstFullAttr = await page
    .locator("[data-tutor-score-svg]")
    .getAttribute("data-tutor-score-first-full-measure");
  if (firstFullAttr !== "1") fail(`第一个完整小节号期望「1」，实际「${String(firstFullAttr)}」`);
  log("PASS-ASSERT 谱面头披露：24 音 · 3/4 · 弱起 0.5 · 首个完整小节号=1");

  // 断言 A：第一条小节线画在弱起之后（barline 序列首值=0.5；共 5 条小节线）
  const barlineAttr = await page.locator("[data-tutor-score-svg]").getAttribute("data-tutor-score-barline-beats");
  if (barlineAttr !== "0.5,3.5,6.5,9.5,12.5") {
    fail(`小节线位置期望「0.5,3.5,6.5,9.5,12.5」，实际「${String(barlineAttr)}」`);
  }
  const barlines = String(barlineAttr).split(",");
  if (barlines.length !== 5 || Number(barlines[0]) !== 0.5) {
    fail(`小节线数量/首线位置不符：${JSON.stringify(barlines)}`);
  }
  log("PASS-ASSERT 第一条小节线画在弱起之后（0.5 拍）且共 5 条小节线");

  // 断言 B：1 弱起行 + 4 完整小节 = 5 个 stave；总小节数不含弱起段（=4）
  await page.waitForSelector('[data-tutor-score-svg][data-tutor-score-measures="4"]', { timeout: ASSERT_TIMEOUT_MS });
  const staveCount = await page.locator("[data-tutor-score-svg] g.vf-stave").count();
  if (staveCount !== 5) fail(`谱面 SVG 期望 5 行（1 弱起行 + 4 小节，g.vf-stave），实际 ${staveCount}`);
  log("PASS-ASSERT 谱面 SVG 画 5 行（弱起行 + 4 个完整小节；总小节数不含弱起段=4）");

  // 拍号标记：3/4 全程不变 → 仅行 0（弱起行谱头）1 组，组内 2 个符元
  const timesigCount = await page.locator("[data-tutor-score-svg] g.vf-timesignature").count();
  if (timesigCount !== 1) fail(`谱面 SVG 期望 1 处拍号标记（g.vf-timesignature），实际 ${timesigCount}`);
  const timesigTexts = await page.locator("[data-tutor-score-svg] g.vf-timesignature").evaluateAll((groups) =>
    groups.map((group) => group.querySelectorAll("text").length)
  );
  if (timesigTexts.some((count) => count !== 2)) {
    fail(`每组拍号应为分子/分母 2 个符元，实际 ${JSON.stringify(timesigTexts)}`);
  }
  log("PASS-ASSERT 拍号只在弱起行谱头 1 组（3/4）");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

async function main() {
  log(`=== 492 SCORE-PICKUP-WEB-1 场景 4：带弱起的谱面卡 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
      scenario: "tutor-score-pickup",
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

    const shotPath = resolve(ARTIFACT_DIR, "score-pickup-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log(`RESULT PASS（场景 4：带弱起的谱面卡——首线在弱起后 + 行数/小节号断言全过）`);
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
        const shotPath = resolve(ARTIFACT_DIR, "score-pickup-journey-failure.png");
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
