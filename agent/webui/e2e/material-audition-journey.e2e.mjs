/*
 * LESSON-AUDITION-WIDGET-1（池序 518 / 503-W-4）：材料试听控件旅程 E2E（增量场景，沿 445/446 装置）。
 *
 * 旅程（src/audioPlayer/material-audition-harness.html 装置页挂载生产组件本体；
 * 523 落库：原 gallery.html?surface=material-audition 挂载面随 518 worktree
 * 未提交装置页散佚，现沿 508 emphasis-harness dev-only 先例补齐）：
 *   双样例 idle → 正常样例播放 → /agent/lesson/audition/play_ref 真发
 *   （mock 按 510 回执形状：playback_range 越界裁剪 requested 0–99 → effective
 *   0.5–2.5 clipped=true）→ 区间披露直显 → status 轮询自动停（内核缓冲播尽
 *   模拟：status 前两次 playing 其后 stopped）→ 回执披露保留（stopped 态区间
 *   仍在）→ 重播 → interrupted_session_id 接管披露 → 坏文件样例播放 →
 *   candidate_audio_unreadable 直显（fail-honest，不静默）→ 正常样例停止。
 *
 * fail-honest 边界：原因码/message 原样直显断言在本场景；网络不可达/停止失败
 * 分支由包装单测（audioPlayer/MaterialAudition.test.tsx + materialAudition.test.ts
 * 端口注入缝三分支）覆盖，本场景只走 mock 脚本化回执旅程。
 *
 * 零 LLM 出账断言（beatpad-journey 同款）：本旅程 chat=0、invoke=0——材料试听
 * 走 /agent/lesson/audition/* 直连端点（非 /agent/invoke 工具面、非 chat 白名单）。
 *
 * 编排/红线同 tutor-journey.e2e.mjs：mock agent HTTP（7878，可 E2E_MOCK_PORT）
 * + vite dev（VITE_AGENT_PROXY 指向 mock）+ Playwright Chromium headless；
 * exit 0 = PASS；工件写 E2E_ARTIFACT_DIR（缺省本仓库根
 * coord/runs/LESSON-AUDITION-WIDGET-1/run_<时间戳>/，每次运行新目录，运行工件不进 commit）。
 * 环境红线：不写源码树运行时状态；零栈（不起内核/Godot/agent 真进程）。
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
// 证据目录：本仓库根下 coord/runs/LESSON-AUDITION-WIDGET-1/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "LESSON-AUDITION-WIDGET-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000;

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "material-audition-journey.log"), { flags: "a" });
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

/** 启动 vite dev（/agent 代理指向 mock）；与 tutor-journey 同实现（逐字搬运）。 */
async function startViteDev(mockPort) {
  return new Promise((resolvePromise, rejectPromise) => {
    const viteBin = resolve(WEBUI_ROOT, "node_modules", "vite", "bin", "vite.js");
    const child = spawn(process.execPath, [viteBin, "--host", "127.0.0.1"], {
      cwd: WEBUI_ROOT,
      env: { ...process.env, VITE_AGENT_PROXY: `http://127.0.0.1:${mockPort}` },
      stdio: ["ignore", "pipe", "pipe"],
      windowsHide: true
    });
    let stdout = "";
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
      stdout += text;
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

/** 按钮强制点击（445 已知伪象绕开路径，同 tutor-journey）。 */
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

/** 样例作用域选择器（good/broken 两挂载样例互不串行）：见各断言点内联模板。 */

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  log(`STEP 打开挂载面：${viteUrl}/app/src/audioPlayer/material-audition-harness.html`);
  await page.goto(`${viteUrl}/app/src/audioPlayer/material-audition-harness.html`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  // 点 1：双样例挂载可见 + 初态 idle（诚实待播，无错误无区间断言冒充）。
  const goodRoot = page.locator('[data-material-audition-sample="good"] [data-material-audition]');
  const brokenRoot = page.locator('[data-material-audition-sample="broken"] [data-material-audition]');
  await goodRoot.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  await brokenRoot.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  if ((await goodRoot.getAttribute("data-material-audition-state")) !== "idle") {
    fail("初态断言失败：正常样例非 idle");
  }
  if ((await brokenRoot.getAttribute("data-material-audition-state")) !== "idle") {
    fail("初态断言失败：坏文件样例非 idle");
  }
  const requested0 = await goodRoot.getAttribute("data-material-audition-requested");
  if (requested0 !== "0-99") fail(`声明区间披露断言失败：requested=${requested0}（期望 0-99）`);
  log("PASS-ASSERT 双样例挂载可见（idle / 声明区间 requested=0-99）");

  // 点 2：正常样例播放 → mock DAW runtime 回执 → playing + 区间披露直显（clipped/effective）。
  await forceClick(page, '[data-material-audition-sample="good"] [data-material-audition-play-toggle]', "正常样例播放");
  await page.waitForSelector('[data-material-audition-sample="good"] [data-material-audition][data-material-audition-state="playing"]', { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  const goodRoot2 = page.locator('[data-material-audition-sample="good"] [data-material-audition]');
  const effective = await goodRoot2.getAttribute("data-material-audition-effective");
  const clipped = await goodRoot2.getAttribute("data-material-audition-clipped");
  const fileDuration = await goodRoot2.getAttribute("data-material-audition-file-duration");
  if (effective !== "0.5-2.5") fail(`实际区间披露断言失败：effective=${effective}（期望 0.5-2.5）`);
  if (clipped !== "true") fail(`裁剪披露断言失败：clipped=${clipped}（期望 true）`);
  if (fileDuration !== "2.5") fail(`文件时长披露断言失败：file-duration=${fileDuration}（期望 2.5）`);
  const badgeText = (await goodRoot2.locator("[data-material-audition-range-badge]").textContent()) ?? "";
  if (!badgeText.includes("实际区间")) fail(`区间徽标断言失败：「${badgeText}」期望含「实际区间」（clipped 措辞）`);
  const clippedNote = (await goodRoot2.locator("[data-material-audition-clipped-note]").textContent()) ?? "";
  if (!clippedNote.includes("越界裁剪")) fail(`越界裁剪注记断言失败：「${clippedNote}」`);
  log("PASS-ASSERT 播放 → playing + 区间披露直显（effective 0.5-2.5 / clipped / 请求区间注记 / 文件时长）");

  // 点 3：自动停收敛（status 轮询：mock 前两次 playing 其后 stopped）→ stopped 态，
  // 回执披露保留（区间仍显形，不冒充已清空）。
  await page.waitForSelector('[data-material-audition-sample="good"] [data-material-audition][data-material-audition-state="stopped"]', { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  const clippedAfterStop = await goodRoot2.getAttribute("data-material-audition-clipped");
  if (clippedAfterStop !== "true") fail(`停止后披露保留断言失败：clipped=${clippedAfterStop}`);
  log("PASS-ASSERT 自动停收敛（status 轮询 → stopped；区间披露保留）");

  // 点 4：重播 → 接管披露（mock 全局第二次 play_ref 披露 interrupted_session_id）。
  await forceClick(page, '[data-material-audition-sample="good"] [data-material-audition-play-toggle]', "正常样例重播");
  await page.waitForSelector('[data-material-audition-sample="good"] [data-material-audition-interrupted-note="material-audition-preempted-1"]', { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  const interrupted = await goodRoot2.getAttribute("data-material-audition-interrupted");
  if (interrupted !== "material-audition-preempted-1") fail(`接管披露断言失败：interrupted=${interrupted}`);
  log("PASS-ASSERT 重播 → interrupted_session_id 接管披露（最后激活者赢披露面）");

  // 点 5：坏文件样例播放 → candidate_audio_unreadable 直显（fail-honest，不静默），
  // 且不进入 playing（坏文件不出声、不冒充播放态）。
  await forceClick(page, '[data-material-audition-sample="broken"] [data-material-audition-play-toggle]', "坏文件样例播放");
  await page.waitForSelector('[data-material-audition-sample="broken"] [data-material-audition][data-material-audition-error="candidate_audio_unreadable"]', { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  const errorNote = (await brokenRoot.locator("[data-material-audition-error-note]").textContent()) ?? "";
  if (!errorNote.includes("candidate_audio_unreadable") || !errorNote.includes("could not decode material wav")) {
    fail(`原因码直显断言失败：「${errorNote}」期望含原因码与 message 原文`);
  }
  const brokenState = await brokenRoot.getAttribute("data-material-audition-state");
  if (brokenState !== "idle") fail(`坏文件态断言失败：state=${brokenState}（期望 idle——不冒充播放）`);
  log("PASS-ASSERT 坏文件 → candidate_audio_unreadable + message 原样直显（state 保持 idle）");

  // 点 6：正常样例停止 → stopped（stop_ref 真发）。
  await forceClick(page, '[data-material-audition-sample="good"] [data-material-audition-stop-toggle]', "正常样例停止");
  await page.waitForSelector('[data-material-audition-sample="good"] [data-material-audition][data-material-audition-state="stopped"]', { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  log("PASS-ASSERT 停止 → stop_ref 真发 + stopped 态");

  // 点 7（负断言）：零 LLM 出账——材料试听走 /agent/lesson/audition/* 直连端点，
  // chat=0、invoke=0；audition 三端点均有出账。
  const chatPosts = mockChatPosts.length;
  const invokeCalls = mockInvokeCalls.length;
  const auditionPlays = mockMaterialPlays.length;
  const auditionStops = mockMaterialStops.length;
  const auditionStatuses = mockMaterialStatuses.length;
  if (chatPosts !== 0) fail(`chat 出账断言失败：/agent/chat 调用=${chatPosts}（期望 0）`);
  if (invokeCalls !== 0) fail(`invoke 出账断言失败：/agent/invoke 调用=${invokeCalls}（期望 0——非 LLM 面）`);
  if (auditionPlays < 2) fail(`play_ref 出账断言失败：${auditionPlays}（期望 ≥2：首播+重播）`);
  if (auditionStops < 1) fail(`stop_ref 出账断言失败：${auditionStops}（期望 ≥1）`);
  if (auditionStatuses < 2) fail(`status_ref 出账断言失败：${auditionStatuses}（期望 ≥2：自动停轮询）`);
  if (legacyMaterialCalls.length !== 0) fail(`零 legacy wav 面断言失败：旧 *_material 端点被调 ${legacyMaterialCalls.length} 次（课程 UI 不得再走 wav 捷径）`);
  log(`PASS-ASSERT 零 LLM 出账 + 零 legacy wav 面（chat=${chatPosts}，invoke=${invokeCalls}；lesson/audition play_ref=${auditionPlays} stop_ref=${auditionStops} status_ref=${auditionStatuses}；legacy=${legacyMaterialCalls.length}）`);

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

// mock 调用证据面（驱动侧对 mock 路由日志的计数包装）。
const mockChatPosts = [];
const mockInvokeCalls = [];
const mockMaterialPlays = [];
const mockMaterialStops = [];
const mockMaterialStatuses = [];
// 608 S4：课程材料试听切 DAW runtime——零 legacy wav 面断言（旧 *_material 端点）。
const legacyMaterialCalls = [];

async function main() {
  mkdirSync(ARTIFACT_DIR, { recursive: true });
  log(`=== LESSON-AUDITION-WIDGET-1 E2E：材料试听控件旅程 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
      scenario: "material-audition",
      log: (line) => {
        logStream.write(`${line}\n`);
        if (process.env.E2E_MOCK_VERBOSE) console.log(line);
        if (line.includes("POST /agent/chat")) mockChatPosts.push(line);
        if (line.includes("POST /agent/invoke")) mockInvokeCalls.push(line);
        if (line.includes("POST /agent/lesson/audition/play_ref")) mockMaterialPlays.push(line);
        if (line.includes("POST /agent/lesson/audition/stop_ref")) mockMaterialStops.push(line);
        if (line.includes("POST /agent/lesson/audition/status_ref")) mockMaterialStatuses.push(line);
        if (line.includes("POST /agent/lesson/audition/play_material") || line.includes("POST /agent/lesson/audition/stop_material") || line.includes("POST /agent/lesson/audition/status_material")) legacyMaterialCalls.push(line);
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

    const shotPath = resolve(ARTIFACT_DIR, "material-audition-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log("RESULT PASS（挂载可见/区间披露/自动停收敛/接管披露/坏文件直显/零 LLM 出账 七点断言全过）");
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
        const shotPath = resolve(ARTIFACT_DIR, "material-audition-journey-failure.png");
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
