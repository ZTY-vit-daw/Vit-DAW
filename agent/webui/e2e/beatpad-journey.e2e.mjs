/*
 * SIM-WIDGET-MOUNT-1（池序 471）+ 525 BEATPAD-KERNEL-METRONOME-1：BeatPad 挂载旅程 E2E。
 *
 * 章 1（471）：工程面 tutor 自动开场 → 导师面板节奏环节区 BeatPad 挂载可见
 * （data-beatpad-rhythm-card 在 tutor 块内）→ TAP 三击（>150ms 防抖间隔）
 * → BPM 显形（缺测占位消失）→「应用速度」→ /agent/invoke set_tempo 真发
 * （mock 按内核语义回显 bpm）→ 回读一致 → 反馈位 tempo_applied 显形。
 *
 * 章 2（525，契约 2/3/1/5）：拍号读工程 + 节拍器开关走内核 + Web Audio 退役面。
 * - 挂载刷新（复挂载一致性缝）：get_project_state（mock 529 白名单同形 music_context）
 *   → 拍号显工程读数 2/4、节拍器态 off（music_context.click_track_enabled=false）；
 * - 开关点击 → /agent/invoke set_click {enabled:true} 真发（mock handleSetClick
 *   同语义面回显 click_track_enabled）→ 回执即时校准显 on + 反馈位 click_applied；
 * - 拍号显示随 mock music_context 变：set_click 后 mock 递增拍号 generation
 *   （脚本面模拟「工具面并发改拍号」，mock 头注如实声明）→ 窗口聚焦触发
 *   get_project_state 刷新 → 变化点表「2/4 → 3/4@5」显形；开关态跨读一致（仍 on）；
 * - 退役面：零本地拍号选择器（data-beatpad-sig）/「演示拍号」「节拍试听」文案
 *   残留；AudioContext 全程零构造（addInitScript 录音陷阱——src 已无任何 Web Audio
 *   构造点，陷阱只对回归显形）。
 *
 * fail-honest 边界：回执回读不一致/状态异常的反馈位显形由包装组件单测
 * （beatPad/BeatPadRhythmCard.test.tsx 注入缝分支）覆盖；本场景只走卡面
 * 指定的回执成功旅程，不重复单测分支。
 *
 * 编排/红线同 tutor-journey.e2e.mjs：mock agent HTTP（7878，可 E2E_MOCK_PORT）
 * + vite dev（VITE_AGENT_PROXY 指向 mock）+ Playwright Chromium headless；
 * exit 0 = PASS；工件写 E2E_ARTIFACT_DIR（缺省本仓库根
 * coord/runs/SIM-WIDGET-MOUNT-1/run_<时间戳>/，每次运行新目录，运行工件不进 commit）。
 * 环境红线：不写源码树运行时状态。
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
// 证据目录：本仓库根下 coord/runs/SIM-WIDGET-MOUNT-1/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "SIM-WIDGET-MOUNT-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000;

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "beatpad-journey.log"), { flags: "a" });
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

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  log(`STEP 打开工程面：${viteUrl}/app/?surface=project`);
  await page.goto(`${viteUrl}/app/?surface=project`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  // 点 1：tutor 自动开场（mock /agent/tutor/start）→ 节奏环节区挂载可见。
  await page.waitForSelector("[data-tutor-progress]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  log("PASS-ASSERT tutor 自动开场（进度卡在场）");
  const rhythmCard = page.locator("[data-beatpad-rhythm-card]");
  await rhythmCard.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  const tutorBlock = page.locator("[data-project-tutor]");
  if ((await tutorBlock.locator("[data-beatpad-rhythm-card]").count()) !== 1) {
    fail("挂载可见性断言失败：节奏环节卡不在 tutor 块内或不唯一");
  }
  const surfaceWide = await page.locator("[data-beatpad-rhythm-card]").count();
  if (surfaceWide !== 1) fail(`挂载唯一性断言失败：surface 内节奏环节卡=${surfaceWide}（期望恰 1）`);
  const feedback = page.locator("[data-beatpad-feedback]");
  const feedbackState0 = await feedback.getAttribute("data-beatpad-feedback");
  if (feedbackState0 !== "empty") fail(`反馈位初态断言失败：${feedbackState0}（期望 empty）`);
  const bpmAttr0 = await page.locator("[data-beatpad-bpm]").getAttribute("data-beatpad-bpm");
  if (bpmAttr0 !== "") fail(`BPM 缺测诚实态断言失败：attr=${bpmAttr0}（期望空串 --.- 占位）`);
  const applyDisabled0 = await page.locator("[data-beatpad-apply]").isDisabled();
  if (!applyDisabled0) fail("无估计时应用速度钮应禁用（不出网结构面）");
  log("PASS-ASSERT BeatPad 挂载可见（tutor 块内恰一/反馈位空态/BPM 缺测/apply 禁用）");

  // 点 2：TAP 三击（>150ms 防抖间隔）→ BPM 显形 + apply 转可用。
  const tap = page.locator("[data-beatpad-tap]");
  for (let i = 0; i < 3; i += 1) {
    await tap.click({ force: true });
    await page.waitForTimeout(260); // > TAP_MIN_INTERVAL_MS(150)
  }
  await page.waitForFunction(
    () => {
      const node = document.querySelector("[data-beatpad-bpm]");
      return node !== null && (node.getAttribute("data-beatpad-bpm") ?? "") !== "";
    },
    { timeout: ASSERT_TIMEOUT_MS }
  );
  const bpmAttr = await page.locator("[data-beatpad-bpm]").getAttribute("data-beatpad-bpm");
  const bpmValue = Number(bpmAttr);
  if (!Number.isFinite(bpmValue) || bpmValue <= 0) fail(`BPM 显示断言失败：${bpmAttr}（期望有限正数）`);
  const applyDisabled1 = await page.locator("[data-beatpad-apply]").isDisabled();
  if (applyDisabled1) fail("tap 估计在场后应用速度钮应可用");
  log(`PASS-ASSERT tap 三击 → BPM 显形（${bpmAttr}）+ 应用速度钮转可用`);

  // 点 3：应用速度 → /agent/invoke set_tempo 真发（mock 按内核语义回显 bpm）
  // → 回读一致 → 反馈位 tempo_applied 显形。
  await forceClick(page, "[data-beatpad-apply]", "应用速度");
  await page.waitForSelector('[data-beatpad-feedback="tempo_applied"]', { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  const feedbackText = (await feedback.textContent()) ?? "";
  const appliedBpm = Number(feedbackText.match(/([\d.]+) BPM/)?.[1] ?? Number.NaN);
  if (!Number.isFinite(appliedBpm) || Math.abs(appliedBpm - bpmValue) > 0.01) {
    fail(`回执 BPM 断言失败：反馈位「${feedbackText}」（tap 显示 ${bpmAttr}）`);
  }
  log(`PASS-ASSERT 应用速度 mock 回执：反馈位 tempo_applied（${appliedBpm} BPM，回读一致）`);

  // 点 4（负断言）：应用速度链零 LLM 出账——set_tempo 直发免确认（invoke），
  // tutor 自动开场走 /agent/tutor/start（非 chat）；本旅程不作答 → chat=0。
  const invokeCalls = mockInvokeCalls.length;
  if (invokeCalls < 1) fail("invoke 证据缺失：/agent/invoke 未被调用");
  const chatPosts = mockChatPosts.length;
  if (chatPosts !== 0) fail(`chat 出账断言失败：/agent/chat 调用=${chatPosts}（期望 0——自动开场走 tutor/start，tap/应用零 LLM 依赖）`);
  const tutorStarts = mockTutorStarts.length;
  if (tutorStarts !== 1) fail(`tutor start 断言失败：/agent/tutor/start 调用=${tutorStarts}（期望恰 1）`);
  log(`PASS-ASSERT 零 LLM 依赖（chat=${chatPosts}，tutor/start=${tutorStarts}，invoke=${invokeCalls}）`);

  /* ---------------------- 章 2（525）：拍号读工程 + 节拍器走内核 ---------------------- */

  // 点 5：挂载刷新已把工程读数显形——get_project_state（mock 529 白名单同形
  // music_context）→ 拍号 2/4（gen0 单段）、节拍器态 off（click_track_enabled=false）。
  await page.waitForFunction(
    () => {
      const node = document.querySelector("[data-beatpad-timesig]");
      return node !== null && node.getAttribute("data-beatpad-timesig") === "2/4";
    },
    { timeout: ASSERT_TIMEOUT_MS }
  );
  const metroState0 = await page.locator("[data-beatpad-metro-toggle]").getAttribute("data-beatpad-metro-toggle");
  if (metroState0 !== "off") {
    fail(`节拍器初态读回断言失败：data-beatpad-metro-toggle=${metroState0}（期望 off——music_context.click_track_enabled=false）`);
  }
  const refreshBodies = mock.state.invokeBodies.filter((entry) => entry.tool === "get_project_state");
  if (refreshBodies.length < 1) fail("挂载刷新证据缺失：get_project_state 未被调用");
  log("PASS-ASSERT 点5 挂载刷新读回：拍号显工程读数 2/4 + 节拍器态 off（get_project_state 真发）");

  // 点 6：节拍器开关 → /agent/invoke set_click {enabled:true} 真发
  // → 回执 click_track_enabled 即时校准显 on + 反馈位 click_applied。
  await forceClick(page, "[data-beatpad-metro-toggle]", "节拍器开关（off→on）");
  await page.waitForFunction(
    () => document.querySelector("[data-beatpad-metro-toggle]")?.getAttribute("data-beatpad-metro-toggle") === "on",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  const setClickBodies = mock.state.invokeBodies.filter((entry) => entry.tool === "set_click");
  if (setClickBodies.length !== 1) {
    fail(`set_click 请求证据断言失败：${setClickBodies.length} 条（期望恰 1）`);
  }
  if (setClickBodies[0].args?.enabled !== true) {
    fail(`set_click 请求体断言失败：args=${JSON.stringify(setClickBodies[0].args)}（期望 {enabled:true}）`);
  }
  const metroStatus = (await page.locator("[data-beatpad-status]").textContent()) ?? "";
  if (!metroStatus.includes("节拍器已开启")) {
    fail(`回执校准状态断言失败：「${metroStatus}」（期望含「节拍器已开启（内核回读一致）」语义）`);
  }
  log("PASS-ASSERT 点6 set_click 请求体 {enabled:true} + 回执校准显 on（反馈位/状态行内核回读一致）");

  // 点 7：拍号显示随 mock music_context 变——set_click 已使 mock 拍号表进 gen1
  //（变化点表 2/4→3/4@5）；窗口聚焦触发复挂载同款刷新 → 工程读数更新显形；
  // 开关态跨读一致（mock clickEnabled=true → 刷新后仍 on，控件↔工程不漂移）。
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await page.waitForFunction(
    () => {
      const node = document.querySelector("[data-beatpad-timesig]");
      return node !== null && node.getAttribute("data-beatpad-timesig") === "2/4 → 3/4@5";
    },
    { timeout: ASSERT_TIMEOUT_MS }
  );
  const metroState1 = await page.locator("[data-beatpad-metro-toggle]").getAttribute("data-beatpad-metro-toggle");
  if (metroState1 !== "on") {
    fail(`开关态跨读一致断言失败：刷新后 data-beatpad-metro-toggle=${metroState1}（期望 on——music_context.click_track_enabled=true）`);
  }
  const focusReads = mock.state.invokeBodies.filter((entry) => entry.tool === "get_project_state").length;
  if (focusReads <= refreshBodies.length) fail("聚焦刷新证据缺失：get_project_state 未再发");
  log(`PASS-ASSERT 点7 拍号随 mock music_context 变（2/4 → 3/4@5）+ 开关态跨读一致（on，刷新 ${focusReads} 次）`);

  // 点 8（退役面，契约 1/3/5）：零本地拍号选择器、零演示拍号/节拍试听文案残留、
  // 零 Web Audio 构造（addInitScript 录音陷阱）。
  const sigSelectorCount = await page.locator("[data-beatpad-sig]").count();
  if (sigSelectorCount !== 0) fail(`本地拍号选择器退役断言失败：data-beatpad-sig 残留=${sigSelectorCount}`);
  const padText = (await page.locator("[data-beatpad]").textContent()) ?? "";
  if (padText.includes("演示拍号") || padText.includes("节拍试听")) {
    fail(`退役文案残留断言失败：面板出现「演示拍号/节拍试听」字样`);
  }
  const audioConstructions = await page.evaluate(() => {
    return typeof window.__audioContextConstructions === "number" ? window.__audioContextConstructions : -1;
  });
  if (audioConstructions !== 0) {
    fail(`Web Audio 退役断言失败：AudioContext 构造=${audioConstructions}（期望 0——出声统一走内核）`);
  }
  log("PASS-ASSERT 点8 退役面：零拍号选择器/零演示文案/零 AudioContext 构造（录音陷阱全程 0）");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

// mock 调用证据面（驱动侧对 mock 路由日志的计数包装）。
const mockInvokeCalls = [];
const mockChatPosts = [];
const mockTutorStarts = [];

async function main() {
  mkdirSync(ARTIFACT_DIR, { recursive: true });
  log(`=== SIM-WIDGET-MOUNT-1 E2E：BeatPad 挂载旅程 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
      log: (line) => {
        logStream.write(`${line}\n`);
        if (process.env.E2E_MOCK_VERBOSE) console.log(line);
        if (line.includes("POST /agent/invoke")) mockInvokeCalls.push(line);
        if (line.includes("POST /agent/chat")) mockChatPosts.push(line);
        if (line.includes("POST /agent/tutor/start")) mockTutorStarts.push(line);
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
    // 525 章 2 录音陷阱：AudioContext 构造计数（src 已无 Web Audio 构造点，
    // 陷阱只对回归显形；addInitScript 先于 goto 注入，旅程页内全程生效）。
    await page.addInitScript(() => {
      window.__audioContextConstructions = 0;
      class TrappedAudioContext {
        constructor() {
          window.__audioContextConstructions += 1;
        }
      }
      Object.defineProperty(window, "AudioContext", { value: TrappedAudioContext, configurable: true });
      Object.defineProperty(window, "webkitAudioContext", { value: TrappedAudioContext, configurable: true });
    });
    const { consoleErrors } = await runJourney(page, vite.url, mock);

    const shotPath = resolve(ARTIFACT_DIR, "beatpad-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify(
        { requests: mock.state.requests, invokeBodies: mock.state.invokeBodies, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log("RESULT PASS（章1 挂载可见/tap→BPM/应用速度 mock 回执/零额外 LLM 出账 + 章2 拍号读工程/set_click 开关回执校准/拍号随 music_context 变/退役面零 AudioContext 八点断言全过）");
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, invokeBodies: mock.state.invokeBodies, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
    } catch {
      // 失败时证据落盘尽力而为。
    }
    if (browser) {
      try {
        const shotPath = resolve(ARTIFACT_DIR, "beatpad-journey-failure.png");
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
