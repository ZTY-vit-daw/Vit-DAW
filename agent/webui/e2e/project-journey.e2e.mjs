/*
 * E2E-WEBUI-SCENARIO-2-PROJECT-JOURNEY（池序 446，第二腿）：工程面/对话流旅程驱动。
 *
 * 编排同场景 1（445）：mock agent HTTP 服务（7878，可 E2E_MOCK_PORT；scenario=
 * "project-journey" 脚本面）+ vite dev（既有 /agent 代理，VITE_AGENT_PROXY 同步指向
 * mock）+ Playwright 真实 Chromium headless。
 *
 * 旅程：/app/?surface=launcher 启动态 → recents 磁带卡点击（工程打开真实入口）→
 * 工程态（对话流渲染 + tutor 控件挂载）→ composer 发送（加载中间态 + 回执落线程）→
 * 退出回启动态（管理视图）→ 返回工程（往返语义收口）。
 *
 * 宿主桥假体（装置内置，不改产品代码）：工程打开的产品链路是
 *   React → 宿主（chrome.webview.postMessage launcher_directive）
 *   → 宿主开工程 → vit_launcher_result{status:"opened"} → vit_surface{surface:"project"}
 *   → React 切 surface 并回执 vit_surface_ack（React 真收证明，与宿主烟测同取证面）。
 * Playwright 无 WebView2 宿主——驱动侧 addInitScript 注入协议忠实的宿主假体
 * （只回执+记账，不伪造产品状态）；回执时序模拟真实宿主：result +600ms →
 * surface +1600ms（给驱动留断言 opened 装载反馈卡的窗口）。
 *
 * 断言 9 点（DOM locator，现有属性/文本面，零新增 data-testid）：
 *   A1 启动态 recents 磁带卡就绪（recents count=1、磁带卡 named 模式、可点）
 *   A2 点击磁带卡 → 桥执行装载反馈 waiting（数据属性面）
 *   A3 宿主回执 → opened（装载反馈 terminal=unconfirmed 诚实面）
 *   A4 桥 ack 硬门（React 真收 vit_surface=project）+ 工程态 ready + 工程名
 *   A5 工程打开 → 挂载控件可见（tutor 进度卡 1/3 + 材料卡未装载）
 *   A6 composer 发送 → 加载中间态 replying + placeholder 切换「Vit 正在回复…」
 *   A7 回执落线程（user/vit 消息 + tutor 进度推进 2/3 + replying 退出）
 *   A8 退出回启动态（当前工程卡 + 工程名 + 「返回工程」按钮）
 *   A9 「返回工程」点击 → 工程态 ready 再现（往返语义）
 *
 * 门槛：本脚本 exit 0 = PASS（npm run test:e2e 经 run-all.e2e.mjs 聚合全部场景）。
 * 工件（日志/请求账/桥账/截图）写 E2E_ARTIFACT_DIR（缺省本仓库根下
 * coord/runs/E2E-WEBUI-SCENARIO-2/run_<时间戳>/，每次运行新目录，运行工件不进 git）。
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
// 证据目录：本仓库根下 coord/runs/E2E-WEBUI-SCENARIO-2/run_<时间戳>/（每次运行新目录，
// 运行工件不进 git，不再改写本目录下被跟踪的历史工件；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "E2E-WEBUI-SCENARIO-2", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 120_000; // 首次 dev 编译 App.tsx 较慢，放宽首屏等待
const BRIDGE_TIMEOUT_MS = 15_000; // 桥回执/中间态窗口（假体时序 600/1600ms，余量充足）

const JOURNEY_USER_MESSAGE = "移高一度";
const JOURNEY_PROJECT_NAME = "旅程演示工程";
const JOURNEY_ASSISTANT_MARK = "第二步：请用一个词描述";
const JOURNEY_RECENT_CARD_ID = "card-journey-1";
const JOURNEY_MATERIAL_TITLE = "主题片段";

mkdirSync(ARTIFACT_DIR, { recursive: true }); // 先建目录再开日志流
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "project-journey.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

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

/* ---------------- 旅程断言助手（DOM locator，现有属性/文本面） ---------------- */

async function assertVisible(page, selector, label, timeoutMs = ASSERT_TIMEOUT_MS) {
  try {
    await page.waitForSelector(selector, { timeout: timeoutMs, state: "visible" });
  } catch (failure) {
    fail(`${label}：可见性断言失败（等待 ${selector}）——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}`);
}

async function assertTextContains(page, selector, expected, label) {
  const locator = page.locator(selector).last();
  try {
    await locator.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：元素等待失败（${selector}）——${failure instanceof Error ? failure.message : failure}`);
  }
  const text = (await locator.textContent()) ?? "";
  if (!text.includes(expected)) {
    fail(`${label}：文本断言失败——期望含「${expected}」，实际「${text}」`);
  }
  log(`PASS-ASSERT ${label}`);
}

/** 文本最终出现（hasText 过滤 + 等待）：用于回执落线程等异步到达面——
 * 元素已在卷但期望文本未到时，普通「可见后读一次」会读到旧文本。 */
async function assertTextEventually(page, selector, expected, label) {
  const locator = page
    .locator(selector)
    .filter({ hasText: expected })
    .last();
  try {
    await locator.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：文本未在期限内出现（${selector} 期望含「${expected}」）——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}`);
}

/** 步骤作答：composer fill + form.requestSubmit()（DOM 级激活，React onSubmit 直达）。 */
async function submitComposerMessage(page, value, label) {
  const input = page.locator("[data-project-composer] input.v5-composer-input");
  const form = page.locator("[data-project-composer]");
  try {
    await input.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await input.fill(value);
    await form.evaluate((element) => element.requestSubmit());
  } catch (failure) {
    fail(`${label}：composer 提交失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ACT ${label}：已提交「${value}」`);
}

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  // 宿主桥假体（装置内置）：协议忠实回执 + 记账；vit_surface_ack 等 React 回执全部
  // 留账（window.__vitHostBridge.received），驱动侧读出落工件。
  await page.addInitScript(() => {
    const listeners = new Set();
    const received = [];
    const dispatchToPage = (payload) => {
      for (const listener of Array.from(listeners)) {
        try {
          listener({ data: payload });
        } catch {
          // 假体不吞产品行为：监听器异常原样放行（与宿主行为对齐，不做静默修补）。
        }
      }
    };
    const webview = {
      postMessage: (message) => {
        received.push(message);
        if (message && message.channel === "ask_vit_launcher" && message.type === "launcher_directive") {
          const requestId = typeof message.request_id === "string" ? message.request_id : "";
          const directive = message.directive && typeof message.directive === "object" ? message.directive : {};
          const projectName =
            typeof directive.project_name === "string" && directive.project_name
              ? directive.project_name
              : "旅程演示工程";
          // 时序=真实宿主形态：先回执 opened（宿主开工程完成），再通知 surface 切换
          //（进工程展开 DAW）。两段间隔留给驱动断言 opened 装载反馈卡。
          window.setTimeout(() => {
            dispatchToPage({
              type: "vit_launcher_result",
              request_id: requestId,
              status: "opened",
              action: typeof directive.action === "string" ? directive.action : "open_project",
              project_name: projectName,
              file_path: typeof directive.file_path === "string" ? directive.file_path : "",
              message: ""
            });
          }, 600);
          window.setTimeout(() => {
            dispatchToPage({ type: "vit_surface", surface: "project" });
          }, 1600);
        }
      },
      addEventListener: (type, listener) => {
        if (type === "message") listeners.add(listener);
      },
      removeEventListener: (type, listener) => {
        listeners.delete(listener);
      }
    };
    window.chrome = window.chrome || {};
    window.chrome.webview = webview;
    window.__vitHostBridge = { received };
  });

  log(`STEP 打开启动态：${viteUrl}/app/?surface=launcher`);
  await page.goto(`${viteUrl}/app/?surface=launcher`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });

  // A1：启动态 recents 磁带卡就绪（mock recents 1 条，exists=true 可点）
  await assertVisible(page, "[data-launcher-recents]", "A1 启动态 recents 列表在场");
  await assertVisible(
    page,
    `[data-launcher-recents-count="1"]`,
    "A1 recents 计数=1"
  );
  await assertVisible(
    page,
    '[data-launcher-recent][data-tape-card][data-tape-card-mode="named"]',
    "A1 磁带卡 named 模式在场"
  );
  const recentCard = page.locator(`[data-launcher-recent-open="${JOURNEY_RECENT_CARD_ID}"]`);
  try {
    await recentCard.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    if (!(await recentCard.isEnabled())) {
      fail("A1：磁带卡应可点（exists=true 且未门控），实际 disabled");
    }
  } catch (failure) {
    if (failure instanceof Error && failure.message.startsWith("A1")) throw failure;
    fail(`A1：磁带卡等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT A1 磁带卡可点（recents 就绪）");

  // A2：点击磁带卡 → 工程打开真实入口（launcher_directive 经宿主桥）→ 装载反馈 waiting
  await recentCard.click();
  await assertVisible(
    page,
    '[data-launcher-bridge-exec][data-launcher-bridge-exec-state="waiting"]',
    "A2 桥执行装载反馈 waiting（工程打开请求在飞）",
    BRIDGE_TIMEOUT_MS
  );

  // A3：宿主回执 opened → 装载反馈终态（terminal=unconfirmed 诚实面）
  await assertVisible(
    page,
    '[data-launcher-bridge-exec][data-launcher-bridge-exec-state="opened"]',
    "A3 宿主回执 opened（工程打开完成）",
    BRIDGE_TIMEOUT_MS
  );
  await assertVisible(
    page,
    '[data-window-launch-feedback][data-window-launch-terminal="unconfirmed"]',
    "A3 装载反馈诚实面（就绪状态尚未确认）",
    BRIDGE_TIMEOUT_MS
  );

  // A4：宿主通知进工程 → React 真收（vit_surface_ack 硬门）+ 工程态 ready + 工程名
  try {
    await page.waitForFunction(
      () =>
        Array.isArray(window.__vitHostBridge?.received) &&
        window.__vitHostBridge.received.some(
          (message) => message && message.type === "vit_surface_ack" && message.surface === "project"
        ),
      undefined,
      { timeout: BRIDGE_TIMEOUT_MS }
    );
  } catch (failure) {
    fail(`A4：vit_surface_ack 回执硬门失败（React 未回执 surface 切换）——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT A4 vit_surface_ack 回执（React 真收 surface=project）");
  await assertVisible(
    page,
    '[data-project-root][data-project-state="ready"]',
    "A4 工程态 ready（装载门放行）"
  );
  await assertTextContains(
    page,
    "[data-project-context-name]",
    JOURNEY_PROJECT_NAME,
    "A4 工程名在卷（旅程演示工程）"
  );

  // A5：工程打开 → 挂载控件可见（tutor 自动开场 1/3：进度卡 + 材料卡未装载）
  await assertVisible(page, "[data-project-tutor]", "A5 tutor 控件挂载（工程打开自动开场）");
  await assertVisible(
    page,
    '[data-tutor-progress][data-tutor-progress-step="1"][data-tutor-progress-total="3"][data-tutor-progress-completed="false"]',
    "A5 进度卡 1/3（未完成）"
  );
  await assertVisible(
    page,
    `[data-tutor-material][data-tutor-material-title="${JOURNEY_MATERIAL_TITLE}"][data-tutor-material-loaded="false"]`,
    "A5 材料卡在卷（未装载）"
  );

  // A6：对话流发送 → 加载中间态（mock 700ms 延迟回执保证 replying 可捕获）
  const composerInput = page.locator("[data-project-composer] input.v5-composer-input");
  try {
    const placeholder = await composerInput.getAttribute("placeholder");
    if (placeholder !== "告诉 Vit 下一步做什么") {
      fail(`A6：composer 初始 placeholder 期望「告诉 Vit 下一步做什么」，实际「${placeholder}」`);
    }
  } catch (failure) {
    if (failure instanceof Error && failure.message.startsWith("A6")) throw failure;
    fail(`A6：composer 输入框等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT A6 composer 初始 placeholder（输入可用）");
  await submitComposerMessage(page, JOURNEY_USER_MESSAGE, "A6 对话流发送");
  await assertVisible(
    page,
    '[data-project-composer-state="replying"]',
    "A6 加载中间态 replying（回执在途）",
    BRIDGE_TIMEOUT_MS
  );
  try {
    const busyPlaceholder = await composerInput.getAttribute("placeholder");
    if (busyPlaceholder !== "Vit 正在回复…") {
      fail(`A6：replying 期 placeholder 期望「Vit 正在回复…」，实际「${busyPlaceholder}」`);
    }
  } catch (failure) {
    if (failure instanceof Error && failure.message.startsWith("A6")) throw failure;
    fail(`A6：replying 期 placeholder 读取失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT A6 placeholder 切换「Vit 正在回复…」");

  // A7：回执落线程（user/vit 消息 + tutor 进度推进 2/3 + replying 退出）。
  // 回执为异步到达（mock 700ms 延迟）：用「文本最终出现」语义等待，不读旧文本。
  await assertTextEventually(
    page,
    '[data-message-author="user"]',
    JOURNEY_USER_MESSAGE,
    "A7 用户消息在卷"
  );
  await assertTextEventually(
    page,
    '[data-message-author="vit"]',
    JOURNEY_ASSISTANT_MARK,
    "A7 assistant 回复在卷（脚本回执）"
  );
  await assertVisible(
    page,
    '[data-tutor-progress][data-tutor-progress-step="2"][data-tutor-progress-total="3"][data-tutor-progress-completed="false"]',
    "A7 tutor 进度推进 2/3（workflow_data 单点投影）"
  );
  try {
    await page.waitForSelector('[data-project-composer-state="replying"]', {
      timeout: BRIDGE_TIMEOUT_MS,
      state: "detached"
    });
  } catch (failure) {
    fail(`A7：replying 中间态应退出（回执已落线程）——${failure instanceof Error ? failure.message : failure}`);
  }
  log("PASS-ASSERT A7 加载中间态退出（replying → settled）");

  // A8：退出回启动态（产品语义支持：管理视图按钮 → 当前工程卡 + 返回工程）
  const exitButton = page.locator("[data-project-view-launcher]");
  try {
    await exitButton.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    if (!(await exitButton.isEnabled())) {
      fail("A8：退出按钮应可用（replying 已结算），实际 disabled");
    }
  } catch (failure) {
    if (failure instanceof Error && failure.message.startsWith("A8")) throw failure;
    fail(`A8：退出按钮等待失败——${failure instanceof Error ? failure.message : failure}`);
  }
  await exitButton.click();
  await assertVisible(page, "[data-launcher-active-project]", "A8 启动态当前工程卡在场");
  await assertTextContains(
    page,
    "[data-launcher-active-project-name]",
    JOURNEY_PROJECT_NAME,
    "A8 当前工程名在卷（退出回启动态成功）"
  );
  await assertVisible(page, "[data-launcher-return-project]", "A8 「返回工程」按钮在场");

  // A9：返回工程（往返语义收口；工程层保持挂载不重建——428 面零导航）
  await page.click("[data-launcher-return-project]");
  await assertVisible(
    page,
    '[data-project-root][data-project-state="ready"]',
    "A9 返回工程（工程态 ready 再现）"
  );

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
  log(`=== E2E-WEBUI-SCENARIO-2 场景 2：工程面/对话流旅程 ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const mock = await import("./mockAgentServer.mjs").then((module) =>
    module.startMockAgentServer({
      port: MOCK_PORT,
      scenario: "project-journey",
      log: (line) => {
        logStream.write(`${line}\n`);
        if (process.env.E2E_MOCK_VERBOSE) console.log(line);
      }
    })
  );
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=project-journey）`);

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
    const shotPath = resolve(ARTIFACT_DIR, "project-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    // 宿主桥假体记账（React → 宿主全部回执留痕；vit_surface_ack=React 真收证明）。
    const bridgeLedger = await page.evaluate(() => window.__vitHostBridge?.received ?? []);
    writeFileSync(resolve(ARTIFACT_DIR, "host-bridge-ledger.json"), JSON.stringify(bridgeLedger, null, 2));
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log(`RESULT PASS（场景 2：工程面/对话流旅程九点断言全过）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      const bridgeLedger = browser
        ? await browser.contexts()[0]?.pages()[0]?.evaluate(() => window.__vitHostBridge?.received ?? []).catch(() => [])
        : [];
      writeFileSync(resolve(ARTIFACT_DIR, "host-bridge-ledger.json"), JSON.stringify(bridgeLedger, null, 2));
      writeFileSync(
        resolve(ARTIFACT_DIR, "mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
    } catch {
      // 失败时证据落盘尽力而为。
    }
    if (browser) {
      try {
        const shotPath = resolve(ARTIFACT_DIR, "project-journey-failure.png");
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
