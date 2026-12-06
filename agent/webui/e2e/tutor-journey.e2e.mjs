/*
 * E2E-WEBUI-SKELETON-1（池序 445，第一腿）：浏览器级 DOM 旅程烟测装置——场景 1 驱动。
 *
 * 编排：mock agent HTTP 服务（7878，可 E2E_MOCK_PORT）+ vite dev（既有 /agent 代理，
 * VITE_AGENT_PROXY 同步指向 mock）+ Playwright 真实 Chromium headless。
 * 断言 = DOM locator（data-tutor-* 属性，437/443 手工流程同选择器）。
 *
 * 已知伪象（437/443 两次亲证）：Playwright 常规 locator.click 对 tutor 步骤卡按钮
 * 有 actionability 拦截。本驱动绕开：
 *   - 步骤表单提交 = fill + form.requestSubmit()（DOM 级激活，React onSubmit 直达）；
 *   - 按钮（装载/谱面开关）= click({ force: true })（跳过 actionability，事件仍为
 *     浏览器可信 click）。
 *
 * 门槛：本脚本 exit 0 = PASS（npm run test:e2e）。工件（日志/请求账/截图）写
 * E2E_ARTIFACT_DIR（缺省 coord/runs/E2E-WEBUI-SKELETON-1/run_<时间戳>/，每次运行新目录）。
 *
 * 环境红线：不写源码树运行时状态；vite 缓存仅落 worktree node_modules/.vite。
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
// 证据目录：本仓库根下 coord/runs/E2E-WEBUI-SKELETON-1/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "E2E-WEBUI-SKELETON-1", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000; // 首次 dev 编译 App.tsx 较慢，放宽首屏等待

mkdirSync(ARTIFACT_DIR, { recursive: true }); // 先建目录再开日志流
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "tutor-journey.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

/** { route, status } 请求账（mock 回执证据）。 */
const mockRequestLog = [];

function fail(message) {
  throw new Error(message);
}

/** 等待 HTTP 端点就绪（轮询 fetch，无外部依赖）。 */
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

/** 启动 vite dev（复用仓库既有 vite 6.4.3；/agent 代理指向 mock）。返回 { url, stop }。 */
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
    let ansiFree = ""; // vite 输出带 ANSI 色码（Local URL 端口被色码切开），匹配前剥离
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
    // 兜底：任何未捕获失败都树杀 vite（避免孤儿 dev server）。
    process.on("exit", () => {
      if (!child.killed) child.kill("SIGKILL");
    });
  });
}

/* ---------------- 旅程断言助手（DOM locator，data-tutor-* 面） ---------------- */

async function waitTutorProgress(page, step, total, completed, label) {
  const selector = `[data-tutor-progress][data-tutor-progress-step="${step}"][data-tutor-progress-total="${total}"][data-tutor-progress-completed="${completed ? "true" : "false"}"]`;
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：进度卡断言失败（等待 ${selector}）——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：进度卡 ${step}/${total}${completed ? " 已完成" : ""}`);
}

async function assertPromptContains(page, expected, label) {
  const locator = page.locator("[data-tutor-step-prompt]").last();
  try {
    await locator.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    const text = (await locator.textContent()) ?? "";
    if (!text.includes(expected)) {
      fail(`${label}：步骤问题断言失败——期望含「${expected}」，实际「${text}」`);
    }
  } catch (failure) {
    if (failure.message?.startsWith?.("ASSERT")) throw failure;
    fail(`${label}：步骤问题元素等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：步骤问题含「${expected}」`);
}

async function assertInputKind(page, kind, label) {
  const input = page.locator("[data-tutor-step-input]");
  try {
    await input.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    const kindAttr = await input.getAttribute("data-tutor-step-input-kind");
    const typeAttr = await input.getAttribute("type");
    if (kindAttr !== kind || typeAttr !== kind) {
      fail(`${label}：输入型断言失败——期望 kind/type=${kind}，实际 kind=${kindAttr} type=${typeAttr}`);
    }
  } catch (failure) {
    if (failure.message?.startsWith?.("ASSERT")) throw failure;
    fail(`${label}：输入元素等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：输入型 kind/type=${kind}`);
}

/** 步骤作答：fill + form.requestSubmit()（已知伪象绕开路径，见文件头）。 */
async function submitStepAnswer(page, value, label) {
  const input = page.locator("[data-tutor-step-input]");
  const form = page.locator("[data-tutor-step-form]");
  try {
    await input.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await input.fill(value);
    await form.evaluate((element) => element.requestSubmit());
  } catch (failure) {
    fail(`${label}：步骤提交失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ACT ${label}：作答「${value}」已提交`);
}

/** 按钮强制点击（已知伪象绕开路径）。 */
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

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  log(`STEP 打开工程面：${viteUrl}/app/?surface=project`);
  await page.goto(`${viteUrl}/app/?surface=project`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  // 点 1：surface=project 自动开场 1/3（数字输入；进度卡+步骤卡+简报+材料卡在卷）
  await waitTutorProgress(page, 1, 3, false, "自动开场 1/3");
  await assertInputKind(page, "number", "开场数字输入型");
  await assertPromptContains(page, "第一步", "开场问题");
  await page.waitForSelector(`[data-tutor-brief][data-tutor-brief-open="false"]`, { timeout: ASSERT_TIMEOUT_MS });
  await page.waitForSelector(`[data-tutor-material][data-tutor-material-title="${"主题片段"}"][data-tutor-material-loaded="false"]`, { timeout: ASSERT_TIMEOUT_MS });
  log("PASS-ASSERT 简报卡（默认收起）与材料卡（未装载）在场");

  // 点 2：错输入不推进
  await submitStepAnswer(page, "999", "错误输入 999");
  await assertPromptContains(page, "不对哦", "错答反馈送达");
  await waitTutorProgress(page, 1, 3, false, "错输入后仍 1/3（不推进）");

  // 点 3：对输入推进 2/3
  await submitStepAnswer(page, "4", "正确输入 4");
  await waitTutorProgress(page, 2, 3, false, "推进 2/3");

  // 点 4：文本输入型切换（444 面：answer_kind=text → 文本框）
  await assertInputKind(page, "text", "第 2 步文本输入型切换");
  await page.waitForSelector('[data-tutor-step-input][placeholder="输入文本答案"]', { timeout: ASSERT_TIMEOUT_MS });
  log("PASS-ASSERT 文本框 placeholder=输入文本答案");

  // 点 5：completed 双禁用（对文本输入提交到 3/3）
  await submitStepAnswer(page, "模进", "文本答案 模进");
  await waitTutorProgress(page, 3, 3, true, "完成 3/3");
  const input = page.locator("[data-tutor-step-input]");
  const submit = page.locator("[data-tutor-step-submit]");
  if (!(await input.isDisabled())) fail("completed 双禁用断言失败：输入框未禁用");
  if (!(await submit.isDisabled())) fail("completed 双禁用断言失败：提交按钮未禁用");
  await page.waitForSelector('[data-tutor-step-done]', { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  await assertInputKind(page, "text", "完成后输入型保持 text");
  log("PASS-ASSERT completed 双禁用（输入+提交）与完成徽标在场");

  // 点 6a：装载材料（midi_clip → loaded + 挂音源；按钮禁用防重复装载）
  await forceClick(page, "[data-tutor-material-load]", "装载到工程");
  await page.waitForSelector('[data-tutor-material][data-tutor-material-loaded="true"]', { timeout: ASSERT_TIMEOUT_MS });
  const loadButton = page.locator("[data-tutor-material-load]");
  if (!(await loadButton.isDisabled())) fail("装载后按钮应禁用（已装载/防重复装载）");
  const loadButtonText = (await loadButton.textContent()) ?? "";
  if (!loadButtonText.includes("已装载")) fail(`装载按钮文案期望含「已装载」，实际「${loadButtonText}」`);
  await page.waitForSelector('[data-tutor-material-instrument][data-tutor-material-instrument-attached="true"]', { timeout: ASSERT_TIMEOUT_MS });
  log("PASS-ASSERT 材料已装载+已挂音源+按钮禁用");

  // 点 6b：谱面回读 → 查看谱面 SVG（441/443 面：notes→ScoreModel→VexFlow）
  await page.waitForSelector('[data-tutor-material][data-tutor-score-available="true"]', { timeout: ASSERT_TIMEOUT_MS });
  await forceClick(page, "[data-tutor-score-toggle]", "查看谱面");
  await page.waitForSelector("[data-tutor-score-view]", { timeout: ASSERT_TIMEOUT_MS });
  await page.waitForSelector("[data-tutor-score-svg] svg", { timeout: ASSERT_TIMEOUT_MS });
  const notesText = (await page.locator("[data-tutor-score-notes]").textContent()) ?? "";
  const timesigText = (await page.locator("[data-tutor-score-timesig]").textContent()) ?? "";
  if (!notesText.includes("3 音")) fail(`谱面音符数期望「3 音」，实际「${notesText}」`);
  if (timesigText !== "4/4") fail(`谱面拍号期望「4/4」，实际「${timesigText}」`);
  log("PASS-ASSERT 谱面 SVG 渲染（3 音 · 4/4）");

  // 页面错误门：旅程内不允许未捕获异常（console.error 只记证据不判死——
  // 开发期热更/资源 404 噪声不归本装置管）。
  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  mkdirSync(ARTIFACT_DIR, { recursive: true });
  log(`=== E2E-WEBUI-SKELETON-1 场景 1：tutor 控件全旅程 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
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

    // 工件落盘（证据面）。
    const shotPath = resolve(ARTIFACT_DIR, "tutor-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log(`RESULT PASS（场景 1：tutor 控件全旅程六点断言全过）`);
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
        const shotPath = resolve(ARTIFACT_DIR, "tutor-journey-failure.png");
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
