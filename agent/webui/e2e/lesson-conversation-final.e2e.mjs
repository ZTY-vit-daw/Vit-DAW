/*
 * 534-D6B S1 场景：乐局对话面 · S19 单版 YuE2 成曲步入流（final_versions 原生呈现）
 * 浏览器级 DOM 旅程（FIX-S19-YUE2-SINGLE-1：A/B 两版与偏好已下线）。
 *
 * 装置：mock agent（缺省 18783，scenario="lesson-conversation-final"，有状态脚本面
 * 见 lessonMockScript.mjs 的 createLessonConversationMock({ startAt: "final" })）
 * + vite dev（VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 场景状态：开场/知识点/实践已完成，当前步=听 YuE2 生成的一版（brief 相位）；
 * 首次生成注入一次失败（不假装完成→重试成功）。
 *
 * 断言（卡「领取与裁定 2026-11-29」S1 + FIX-S19-YUE2-SINGLE-1）：
 *   A 不落 fallback：无 [data-lesson-panel]，无 data-lesson-conv-phase="fallback"；
 *   B 每个节点只出现一次（s0/s1/s2/s13/s19 各 1），DOM 顺序=事件时间序；
 *   C brief 相位不拉 versions/status（请求账=0）；点「继续」进 versions 恰拉 1 次，
 *     之后多轮轮询不重拉（请求账仍=1）；
 *   D 生成 YuE2 成曲：首挂失败如实披露（yue_generation_failed）+ 无偏好/A-B；
 *     再生成成功 → 一条试听位 ready + 「我听过了」、生成钮退场；
 *   E 「我听过了」→ preference listened → 服务端推进：收局节点入流（恰好一次）、
 *     成曲卡转只读（data-lesson-conv-readonly="true"）、嵌面板不复活；
 *   F 回看只读：点成曲圆点出回看标记，state.steps 逐字节不变、零课程写请求；
 *   G 重载无重复：节点仍各 1、无重复步卡、成曲回看卡保持只读。
 *
 * 工件：截图 + 请求账 + 日志写 coord/runs/534-D6B-S1S2/e2e-final/run_<时间戳>/
 * （运行工件不进 git；E2E_ARTIFACT_DIR 可覆盖）。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 18783);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "534-D6B-S1S2", "e2e-final", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const FINAL_STEP_ID = "s19_versions";
const CLOSING_STEP_ID = "s20_closing";
const NODE_ORDER = ["s0_opening", "s1", "s2", "s13_form_free_curve", FINAL_STEP_ID];

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-final.log"), { flags: "a" });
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

async function waitSel(page, selector, label) {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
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

function countRoute(mock, route) {
  return mock.state.requests.filter((row) => row.route === route).length;
}

async function fetchSteps() {
  const url = `http://127.0.0.1:${MOCK_PORT}/agent/lesson/state`;
  const response = await fetch(url);
  if (!response.ok) fail(`读取 /agent/lesson/state 失败 HTTP ${response.status}`);
  const payload = await response.json();
  const steps = payload?.state?.steps ?? [];
  return steps.map((row) => ({ step_id: row.step_id, state: row.state, phase: row.phase ?? "", result: row.result ?? "" }));
}

async function resetMock() {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter: "conversation-final" })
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

  // ── A：不落 fallback——成曲步原生在流内（无嵌面板、无 fallback 相位） ──
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "会话面 ready 相位");
  const phase = await page.locator("[data-lesson-conversation]").first().getAttribute("data-lesson-conv-phase");
  if (phase === "fallback") fail("成曲步不得落 fallback 相位");
  pass("成曲步不落 fallback");
  await assertCount(page, "[data-lesson-panel]", 0, "嵌面板不挂载");

  // ── B：节点各出现一次，DOM 顺序=事件时间序 ──
  const nodeIDs = await page.locator("[data-lesson-conv-node]").evaluateAll((nodes) =>
    nodes.map((node) => node.getAttribute("data-lesson-conv-node"))
  );
  const expectedOrder = JSON.stringify(NODE_ORDER);
  if (JSON.stringify(nodeIDs) !== expectedOrder) {
    fail(`节点顺序应=${expectedOrder}，实际 ${JSON.stringify(nodeIDs)}`);
  }
  pass(`节点按事件时间入流且各一次（${nodeIDs.join(" → ")}）`);

  // ── C：brief 相位步卡 + status 拉取锚（brief 不拉；进 versions 恰拉一次） ──
  await waitSel(page, "[data-lesson-conv-step='final_versions']", "成曲步卡在场");
  await waitSel(page, "[data-lesson-conv-step='final_versions'] [data-lesson-step-kind='final_versions'][data-lesson-step-phase='brief']", "brief 相位");
  await assertCount(page, "[data-lesson-conv-step='final_versions']", 1, "成曲步卡唯一");
  const statusBefore = countRoute(mock, "GET /agent/lesson/versions/status");
  if (statusBefore !== 0) fail(`brief 相位不得拉 versions/status（已 ${statusBefore} 次）`);
  pass("brief 相位不拉 versions/status");
  await shot(page, "final-brief.png", "成曲步卡（brief 相位在流内）");

  await forceClick(page, "[data-lesson-conv-step='final_versions'] [data-lesson-continue]", "成曲 brief 继续");
  await waitSel(page, "[data-lesson-conv-step='final_versions'] [data-lesson-step-phase='versions']", "versions 相位步卡");
  const statusAfterEnter = countRoute(mock, "GET /agent/lesson/versions/status");
  if (statusAfterEnter !== 1) fail(`进 versions 应恰拉 1 次 status，实际 ${statusAfterEnter}`);
  pass("进 versions 相位恰拉一次 status");
  // 多轮轮询（3s）不重拉：等 ~4s 请求账不变。
  await page.waitForTimeout(4000);
  const statusAfterPolls = countRoute(mock, "GET /agent/lesson/versions/status");
  if (statusAfterPolls !== 1) fail(`轮询不得重拉 status（${statusAfterPolls} 次）`);
  pass("3s 轮询不重拉 status（锚 currentStepID+phase）");

  // ── D：生成 YuE2 成曲——首挂失败如实披露，重试成功出单条试听 + 我听过了 ──
  await forceClick(page, "[data-lesson-versions-generate]", "生成 YuE2 成曲（首次，注入失败）");
  await waitSel(page, "[data-lesson-versions-error='yue_generation_failed']", "生成失败披露（卡内）");
  const errorText = (await page.locator("[data-lesson-versions-error]").first().textContent()) ?? "";
  if (!errorText.includes("yue_generation_failed")) fail(`失败码应直出 yue_generation_failed，实际「${errorText}」`);
  pass("prepare 失败如实披露");
  await assertCount(page, "[data-lesson-preference]", 0, "失败面不出现偏好控件");
  await assertCount(page, "[data-lesson-version-audition]", 0, "失败面不出现试听位");
  await shot(page, "final-prepare-failed.png", "生成失败披露");
  await forceClick(page, "[data-lesson-versions-generate]", "生成 YuE2 成曲（重试）");
  await waitSel(page, "[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']", "单条 YuE2 试听位就绪");
  await assertCount(page, "[data-lesson-version]", 1, "ready 后只有一条 YuE2 成曲");
  await assertCount(page, "[data-lesson-preference]", 0, "ready 后不出现偏好控件");
  const listenedCount = await page.locator("[data-lesson-versions-listened]").count();
  if (listenedCount !== 1) fail(`ready 后应有「我听过了」入口（实际 ${listenedCount}）`);
  pass("单版 ready → 一条试听 + 我听过了（无 A/B/偏好）");
  await assertCount(page, "[data-lesson-versions-generate]", 0, "fresh 面无生成钮");
  await shot(page, "final-versions-ready.png", "YuE2 单版就绪");

  // ── E：「我听过了」→ 服务端推进，收局节点入流、成曲卡转只读 ──
  // （S1 片内收局节点已是原生步种但步卡呈现归 S2——本片断言节点入流且唯一，
  //   用 attached 口径：节点 section 此刻无可见正文。）
  const listenedReq = page.waitForRequest(
    (request) => request.url().includes("/agent/lesson/preference") && request.method() === "POST",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await forceClick(page, "[data-lesson-versions-listened]", "我听过了");
  const listenedBody = (await listenedReq).postDataJSON?.() ?? {};
  if (listenedBody.preferred !== "listened") fail(`完成确认请求体应为 listened：${JSON.stringify(listenedBody)}`);
  try {
    await page.waitForSelector(`[data-lesson-conv-node='${CLOSING_STEP_ID}']`, { timeout: ASSERT_TIMEOUT_MS, state: "attached" });
  } catch (failure) {
    fail(`收局节点入流：等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT 收局节点入流（attached）");
  await assertCount(page, `[data-lesson-conv-node='${CLOSING_STEP_ID}']`, 1, "收局节点恰好一次");
  const finalCard = page.locator("[data-lesson-conv-step='final_versions']").first();
  const finalReadonly = await finalCard.getAttribute("data-lesson-conv-readonly");
  if (finalReadonly !== "true") fail(`「听过」推进后成曲卡应转只读，实际 data-lesson-conv-readonly=${finalReadonly}`);
  pass("听过推进：收局入流、成曲卡转只读");
  await assertCount(page, "[data-lesson-panel]", 0, "嵌面板不因收局复活");
  await shot(page, "final-preference-advanced.png", "听过确认后收局入流");

  // ── F：回看只读——点成曲圆点，state.steps 逐字节不变 ──
  const stepsBefore = await fetchSteps();
  const dotLabels = await page
    .locator("[data-lesson-conv-dot]")
    .evaluateAll((nodes) => nodes.map((node) => node.getAttribute("aria-label") ?? ""));
  const finalDotIndex = dotLabels.findIndex((label) => label.includes("YuE2"));
  if (finalDotIndex < 0) fail(`未找到成曲圆点；aria-label=${JSON.stringify(dotLabels)}`);
  await page.locator("[data-lesson-conv-dot]").nth(finalDotIndex).click({ force: true });
  await waitSel(page, "[data-lesson-conv-review]", "回看标记在场");
  const stepsAfterReview = await fetchSteps();
  if (JSON.stringify(stepsBefore) !== JSON.stringify(stepsAfterReview)) {
    fail(`回看写入课程状态：before=${JSON.stringify(stepsBefore)} after=${JSON.stringify(stepsAfterReview)}`);
  }
  const prefCalls = countRoute(mock, "POST /agent/lesson/preference");
  if (prefCalls !== 1) fail(`回看期间不得新增完成确认请求（preference 共 ${prefCalls} 次）`);
  pass("回看只读（state.steps 逐字节一致；完成确认请求仍为旅程中的 1 次）");
  // 回到最新。
  const currentLabels = await page
    .locator("[data-lesson-conv-dot]")
    .evaluateAll((nodes) => nodes.map((node) => node.getAttribute("data-lesson-conv-dot-current") ?? ""));
  const currentIndex = currentLabels.findIndex((value) => value === "true");
  if (currentIndex < 0) fail("未找到当前进度圆点");
  await page.locator("[data-lesson-conv-dot]").nth(currentIndex).click({ force: true });
  log(`PASS-ACT 点当前进度圆点回到最新`);

  // ── G：重载无重复（按 state.events + 缓存重建） ──
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "重载后会话面就绪");
  for (const stepID of [...NODE_ORDER, CLOSING_STEP_ID]) {
    await assertCount(page, `[data-lesson-conv-node='${stepID}']`, 1, `重载后节点 ${stepID} 唯一`);
  }
  await assertCount(page, "[data-lesson-conv-step='final_versions']", 1, "重载后成曲步卡唯一");
  const reloadedFinalCard = page.locator("[data-lesson-conv-step='final_versions']").first();
  const reloadedReadonly = await reloadedFinalCard.getAttribute("data-lesson-conv-readonly");
  if (reloadedReadonly !== "true") fail(`重载后成曲回看卡应只读，实际 ${reloadedReadonly}`);
  pass("重载无重复、成曲回看卡只读");
  await shot(page, "final-reload-review.png", "重载后回看");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== FIX-S19-YUE2-SINGLE-1 S19 单版 YuE2 入流 E2E（lessonSurface=conversation） ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation-final",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation-final）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

    // 预热：吸收 vite Re-optimizing 的 full page reload（531/534 加固同款；不触断言）。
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
      resolve(ARTIFACT_DIR, "lesson-conversation-final-mock-requests.json"),
      JSON.stringify(
        { scenario: "lesson-conversation-final", requests: mock.state.requests, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-final-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`RESULT PASS（S1 成曲入流七组断言全过）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-final-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-final-failure.png"), fullPage: false }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-final-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
