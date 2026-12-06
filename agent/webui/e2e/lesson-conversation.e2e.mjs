/*
 * 534-D6A 场景：乐局对话化首段（课程内容在工程对话流）浏览器级 DOM 旅程。
 *
 * 装置：mock agent（缺省 7879，scenario="lesson-conversation"，有状态脚本面见
 * lessonMockScript.mjs 的 createLessonConversationMock）+ vite dev
 * （VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 开关：页面以 ?lessonSurface=conversation 打开（默认关；默认路径由既有
 * lesson-journey.e2e.mjs 在开关关闭状态下覆盖，本脚本不改其断言）。
 *
 * 断言（卡 §五.4 六条 + 537 LEGAME-PERSONA-1 前置对话三程）：
 *   P1 问候门：问候先出现、无课程节点、/agent/lesson/start 未被调用（进度不启动）；
 *   P2 先聊两句 → 第一问进同一流；刷新后同一次提问文本复用（asked_text）、仍未启动；
 *   P3 一次说齐（双方称呼+人设）→ 完结回话 → 进度恰好启动一次；画像回执
 *      小林/阿维/collected（称呼未颠倒、原意保留）；
 *   P4 直接开始 → 默认称呼（你/Vit/default）收口并恰好启动一次（另一局画像不串场）；
 *   A 初始只有开场点；DOM 无未来标题/占位/总步数；
 *   B 追问两轮期间 [data-lesson-question] 计数为 0；
 *   C 点「开始测验」后 [data-lesson-question] 恰好 1 个；
 *   D 提交后反馈消息进同一流，旧题只读（data-lesson-conv-readonly）；
 *   E 「级进」节点在引擎 node_entered 回执后才出现，[data-lesson-conv-node="s2"] 恰好 1；
 *   F 回看 s1 时 [data-lesson-conv-review] 在场且当前进度点仍在 s2；刷新后无重复控件。
 *   G（534-D6B1-RAIL-2 追加）轨迹条贴工程对话区右缘（差 ≤16px、在 680px 正文列外）；
 *     hover 第一项出现 role=tooltip 摘要卡（标题+截断正文，无内部 ID）；点击刻度跳转
 *     （scrollTop 变化+回看标记+回看刻度唯一）；当前进度刻度仍为绿色 #16a34a。
 *   H（534-D6B1-RAIL-2 追加）1280×800 贴右缘且不遮挡正文；<900px 回退列内形态。
 * 另附：只读回看前后 /agent/lesson/state 的 steps（state/phase/result）逐字节一致
 * （回看零课程写实测）。
 *
 * 工件：截图 8 张（初始/追问/出题/判分反馈/回看/级进/rail-hover/rail-narrow）+ 请求账 +
 * 日志，写 coord/runs/534-D6A-CONV/run_<时间戳>/（每次运行新目录，运行工件不进 git；
 * E2E_ARTIFACT_DIR 可覆盖；RAIL-2 门用 coord/runs/534-D6B1-RAIL-2）。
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 7879);
// 证据目录：本仓库根 coord/runs/534-D6A-CONV/run_<时间戳>/（每次运行新目录，不再
// 改写本目录下被跟踪的历史工件/裁定记录；549 E2E-ARTIFACT-UNTRACK-1）。
// 可用 E2E_ARTIFACT_DIR 覆盖。
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "534-D6A-CONV", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
// 537：mock 侧乐局工程身份（GET persona 断言用；与 LESSON_UI_STATE 同源）。
const { LESSON_PROJECT_PATH, LESSON_PROJECT_UUID } = await import("./lessonMockScript.mjs");

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

const mockRequestLog = [];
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
}

async function waitCount(page, selector, expected, label) {
  const deadline = Date.now() + ASSERT_TIMEOUT_MS;
  let actual = -1;
  while (Date.now() < deadline) {
    actual = await page.locator(selector).count();
    if (actual === expected) return;
    await new Promise((done) => setTimeout(done, 100));
  }
  fail(`${label}：期望 ${selector} 计数 ${expected}，${ASSERT_TIMEOUT_MS}ms 后实际 ${actual}`);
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

async function waitAttr(page, selector, attribute, needle, label) {
  const deadline = Date.now() + ASSERT_TIMEOUT_MS;
  let actual = "";
  while (Date.now() < deadline) {
    actual = (await page.locator(selector).first().getAttribute(attribute).catch(() => "")) ?? "";
    if (actual.includes(needle)) return;
    await new Promise((done) => setTimeout(done, 100));
  }
  fail(`${label}：等待 ${selector} 的 ${attribute} 含「${needle}」失败；实际「${actual}」`);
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

async function assertCount(page, selector, expected, label) {
  const actual = await page.locator(selector).count();
  if (actual !== expected) fail(`${label}：${selector} 期望 ${expected}，实际 ${actual}`);
  pass(`${label}（${selector}=${expected}）`);
}

async function textOf(page, selector) {
  return (await page.locator(selector).first().textContent().catch(() => "")) ?? "";
}

/* ------------------------------ 课程状态 ------------------------------ */

async function fetchSteps() {
  const url = `http://127.0.0.1:${MOCK_PORT}/agent/lesson/state`;
  const response = await fetch(url);
  if (!response.ok) fail(`读取 /agent/lesson/state 失败 HTTP ${response.status}`);
  const payload = await response.json();
  const steps = payload?.state?.steps ?? [];
  return steps.map((row) => ({ step_id: row.step_id, state: row.state, phase: row.phase ?? "", result: row.result ?? "" }));
}

async function resetMock(chapter = "conversation") {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter })
  });
  if (!response.ok) fail(`mock reset 失败 HTTP ${response.status}`);
}

/** 537：/agent/lesson/start 累计调用数（进度只启动一次的计数面）。 */
function startCallCount(mock) {
  return mock.state.requests.filter((row) => row.route === "POST /agent/lesson/start").length;
}

/** 537：读 mock 画像回执（称呼收口断言）。 */
async function fetchPersona() {
  const params = new URLSearchParams({ project_path: LESSON_PROJECT_PATH, project_uuid: LESSON_PROJECT_UUID });
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/agent/lesson/persona?${params.toString()}`);
  if (!response.ok) fail(`读取 /agent/lesson/persona 失败 HTTP ${response.status}`);
  return await response.json();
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
  // ── 537 LEGAME-PERSONA-1：问候门 → 先聊两句 → 刷新复用已发文本 → 一次说齐
  //    → 进度恰好启动一次（问候与人设零课程写入）。 ──
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='persona']", "前置对话相位（问候门生效）");
  await waitSel(page, "[data-lesson-conv-greeting]", "Vit 问候在场");
  await assertCount(page, "[data-lesson-conv-node]", 0, "问候期无课程节点（进度不启动）");
  if (startCallCount(mock) !== 0) fail(`问候期不得启动乐局（/agent/lesson/start 已被调用 ${startCallCount(mock)} 次）`);
  pass("问候先出现且进度未启动（问候与人设属于工程前置对话）");
  await shot(page, "00-persona-greeting.png", "问候门（直接开始/先聊两句）");

  await forceClick(page, "[data-lesson-conv-chat-first]", "「先聊两句」");
  await waitText(page, "[data-lesson-conv-stream]", "我怎么称呼你", "第一问（称呼交换）进同一流");
  // 刷新/重连复用已发文本：asked_text 原样重现为已发问题项（线程重建为空后由
  // 服务端回执恢复同一次提问）。
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='persona']", "刷新后仍在前置对话相位");
  await waitAttr(page, "[data-lesson-conv-persona-asked]", "data-lesson-conv-persona-text", "我怎么称呼你", "刷新后复用已发问题文本");
  if (startCallCount(mock) !== 0) fail(`刷新复用期间不得启动乐局（start 已 ${startCallCount(mock)} 次）`);
  pass("刷新后同一次提问文本复用、进度仍未启动");
  await shot(page, "00b-persona-asked-reuse.png", "刷新后复用已发文本");

  await page.waitForSelector("[data-project-composer] input.v5-composer-input:not([disabled])", {
    timeout: ASSERT_TIMEOUT_MS,
    state: "visible"
  });
  await page.fill("[data-project-composer] input.v5-composer-input", "叫我小林，我叫你阿维。你像我乐队里那个说话很直的朋友就行。");
  await forceClick(page, "[data-project-composer] .v5-composer-send", "一次说齐发送");
  await waitText(page, "[data-lesson-conv-stream]", "妥了，小林", "一次说齐完结回话（称呼未颠倒）");
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "画像收口后进入乐局");
  if (startCallCount(mock) !== 1) fail(`进度应恰好启动一次（start 已 ${startCallCount(mock)} 次）`);
  pass("一次说齐 → 进度恰好启动一次（不重复启动首节点）");
  const personaReceipt = await fetchPersona();
  const personaView = personaReceipt?.persona ?? {};
  if (personaView.user_address !== "小林" || personaView.vit_address !== "阿维" || personaView.status !== "collected") {
    fail(`画像回执未按一次说齐收口：${JSON.stringify(personaView)}`);
  }
  pass("画像回执：小林/阿维/collected（双方称呼与原话人设已收口）");
  await shot(page, "00c-persona-done.png", "一次说齐收口并开始");

  // ── A：初始只有开场节点（无未来标题/占位/总步数） ──
  await waitSel(page, "[data-lesson-conv-node='s0_opening']", "开场节点在场");
  await waitCount(page, "[data-lesson-conv-node]", 1, "初始节点数=1（渐进披露）");
  // 537 对齐：前置对话的消息项合法出现在开场节点前（时间轴本就含 thread 消息项）
  // ——渐进披露本意保持：开场节点大点恰 1、无测验空心点；消息小点数随线程，
  // 不在此钉死。
  await assertCount(page, "[data-lesson-conv-dot-kind='node']", 1, "初始只有开场节点圆点");
  await assertCount(page, "[data-lesson-conv-dot-kind='question']", 0, "初始无测验圆点");
  await assertCount(page, "[data-lesson-question]", 0, "初始未出题");
  const initialText = await textOf(page, "[data-lesson-conv-stream]");
  if (initialText.includes("同音反复") || initialText.includes("级进") || initialText.includes("跳进")) {
    fail(`初始 DOM 出现未来标题：${initialText.slice(0, 200)}`);
  }
  if (/\d+\s*\/\s*\d+\s*步|第\s*\d+\s*\/\s*步|总步数/.test(initialText)) {
    fail(`初始 DOM 出现总步数/步骤列表：${initialText.slice(0, 200)}`);
  }
  pass("初始无未来标题/占位/总步数");
  // 呈现纪律（lead 2026-11-27 裁定）：新面不出现面板栏目标签/系统话术/可见节点标题。
  const initialChrome = await textOf(page, "[data-lesson-conv-stream]");
  for (const banned of ["听点", "常见错误", "继续（出题）", "这一步完成", "本课路线"]) {
    if (initialChrome.includes(banned)) fail(`初始正文出现面板栏目标签/系统话术「${banned}」`);
  }
  await assertCount(page, "[data-lesson-teach-focus]", 0, "讲稿无「听点」栏目锚点");
  await assertCount(page, "[data-lesson-teach-mistakes]", 0, "讲稿无「常见错误」栏目锚点");
  const openingAria = await page.locator("[data-lesson-conv-node='s0_opening']").getAttribute("aria-label");
  if ((openingAria ?? "").trim() === "") fail("开场节点缺少 aria-label（标题应只进无障碍名）");
  pass(`开场节点标题仅在 aria-label（${openingAria}）`);
  await shot(page, "01-initial.png", "初始（只有开场点）");

  // ── 开始 → 同音反复节点（讲稿正文/谱例/试听 + 追问消息） ──
  // D6-B S0 对齐（OPENER-1 已合入行为）：会话面节点正文只有 opener/讲稿正文与
  // 材料，要点列表一律不呈现（vitest LessonConversation.test.tsx 同口径断言
  // data-lesson-teach-points 计数 0）——陈旧的「要点在场」断言按现行为改写。
  await forceClick(page, "[data-lesson-conv-start]", "开场「开始」");
  await waitSel(page, "[data-lesson-conv-node='s1']", "同音反复节点入流");
  await waitSel(page, "[data-lesson-conv-start-quiz]", "「开始测验」在场");
  await waitAttr(page, "[data-lesson-conv-node='s1']", "aria-label", "同音反复", "同音反复节点可达名");
  await assertCount(page, "[data-lesson-question]", 0, "讲稿阶段未出题");
  await waitSel(page, "[data-lesson-conv-node='s1'] [data-lesson-teach-text]", "讲稿正文");
  await assertCount(page, "[data-lesson-conv-node='s1'] [data-lesson-teach-points]", 0, "要点列表不呈现（OPENER-1 现行为）");
  const s1Chrome = await textOf(page, "[data-lesson-conv-node='s1']");
  for (const banned of ["听点", "常见错误", "知识点1"]) {
    if (s1Chrome.includes(banned)) fail(`同音反复节点可见正文出现面板栏目标签/标题「${banned}」`);
  }
  pass("同音反复节点含讲稿正文（无要点列表/栏目标签/可见标题）");

  // ── B：追问两轮期间不出题 ──
  async function ask(text, replySnippet, label) {
    await page.waitForSelector("[data-project-composer] input.v5-composer-input:not([disabled])", {
      timeout: ASSERT_TIMEOUT_MS,
      state: "visible"
    });
    await page.fill("[data-project-composer] input.v5-composer-input", text);
    await forceClick(page, "[data-project-composer] .v5-composer-send", `${label}发送追问`);
    await waitText(page, "[data-lesson-conv-stream]", replySnippet, `${label}回复进同一流`);
  }
  await ask("同音反复是什么意思？", "同一个音连续出现", "追问一");
  await assertCount(page, "[data-lesson-question]", 0, "追问一期间未出题");
  await ask("我听到四个音是一样的，对吗？", "开头四个音音高相同", "追问二");
  await assertCount(page, "[data-lesson-question]", 0, "追问二期间未出题");
  pass("两轮追问都在同一流内且未出题");
  await shot(page, "02-followup.png", "追问两轮");

  // ── C：开始测验 → 恰好一个题目控件 ──
  await assertCount(page, "[data-lesson-conv-node='s2']", 0, "测验前无级进节点");
  await forceClick(page, "[data-lesson-conv-start-quiz]", "「开始测验」");
  await waitCount(page, "[data-lesson-question]", 1, "出题后题目控件恰好 1 个");
  await waitSel(page, "[data-lesson-option='B']", "选项 B 在场");
  pass("开始测验后恰好 1 个题目控件");
  await shot(page, "03-question.png", "出题");

  // ── D/E：提交 → 反馈进流 + 旧题只读 + 级进在回执后出现 ──
  await assertCount(page, "[data-lesson-conv-node='s2']", 0, "提交前无级进节点（渐进披露）");
  await forceClick(page, "[data-lesson-option='B']", "选择 B");
  await forceClick(page, "[data-lesson-submit-answer]", "提交答案");
  // 无题步的完成回执不写系统话术（DOM 仅有空锚点）；等带「答对了」的那条反馈。
  try {
    await page.waitForSelector("[data-lesson-conv-feedback]:has-text('答对了')", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`判分反馈：等待含「答对了」的反馈消息失败——${failure instanceof Error ? failure.message : failure}`);
  }
  pass("判分反馈消息进入同一流（Vit 口吻）");
  await waitSel(page, "[data-lesson-conv-readonly='true'][data-lesson-conv-question-step='s1']", "旧题只读");
  await waitCount(page, "[data-lesson-conv-node='s2']", 1, "级进节点在 node_entered 后出现且恰好 1");
  await waitAttr(page, "[data-lesson-conv-node='s2']", "aria-label", "级进", "级进节点可达名");
  await assertCount(page, "[data-lesson-question]", 1, "同一时刻仅一个题目实例（只读）");
  pass("提交后反馈进同一流、旧题只读、级进按回执出现");

  // ── 572 圆点摘要卡节选：各步种圆点的卡片正文取自该步真实条目 ──
  async function dotCardText(page, dotSelector, label) {
    await waitSel(page, dotSelector, `${label} 圆点在场`);
    await page.locator(dotSelector).first().hover();
    await new Promise((done) => setTimeout(done, 250));
    return page.evaluate((sel) => {
      const dot = document.querySelector(sel);
      const wrap = dot?.closest(".lesson-conv-dot-wrap") ?? dot?.parentElement;
      return wrap?.querySelector("[data-lesson-conv-dot-card]")?.getAttribute("data-lesson-conv-dot-card-text") ?? "";
    }, dotSelector);
  }
  const nodeDotSel = '[data-lesson-conv-dot][aria-label*="同音反复"]:not([aria-label*="测验"])';
  const nodeExcerpt = await dotCardText(page, nodeDotSel, "知识点讲稿");
  if (!(nodeExcerpt.includes("第 1–4 小节") && nodeExcerpt.includes("听听开头四个音"))) {
    fail(`572 知识点圆点节选应为「讲稿首句 + 题目 prompt」两行，实际「${nodeExcerpt.split(String.fromCharCode(10)).join(" ⏎ ")}」`);
  }
  pass("572 知识点圆点节选 = 讲稿首句 + 题目一行");
  await shot(page, "572-dotcard-node.png", "知识点圆点摘要卡（两行节选）");
  const questionExcerpt = await dotCardText(page, '[data-lesson-conv-dot][aria-label*="测验"]', "测验题目");
  if (!(questionExcerpt.includes("听听开头四个音") && questionExcerpt.includes("已提交：B · 四个音的音高相同"))) {
    fail(`572 测验圆点节选应为「题目 prompt + 已提交选项」两行，实际「${questionExcerpt.split(String.fromCharCode(10)).join(" ⏎ ")}」`);
  }
  pass("572 测验圆点节选 = 题目 + 已提交选项行");
  await shot(page, "572-dotcard-question.png", "测验圆点摘要卡（题目+提交）");
  const doneExcerpt = await dotCardText(page, '[data-lesson-conv-dot][aria-label*="反馈：知识点1"]', "判分反馈");
  if (!doneExcerpt.includes("答对了，我们继续。")) {
    fail(`572 反馈圆点节选应为判分话术一行，实际「${doneExcerpt}」`);
  }
  pass("572 反馈圆点节选 = 判分话术");
  await shot(page, "572-dotcard-feedback.png", "反馈圆点摘要卡（话术行）");

  await shot(page, "04-feedback.png", "判分反馈");

  // ── F：回看 s1（只读）＋ 当前进度点仍在 s2 ──
  const stepsBefore = await fetchSteps();
  const dots = page.locator("[data-lesson-conv-dot]");
  const dotLabels = await dots.evaluateAll((nodes) => nodes.map((node) => node.getAttribute("aria-label") ?? ""));
  const s1DotIndex = dotLabels.findIndex((label) => label.includes("同音反复"));
  if (s1DotIndex < 0) fail(`未找到回看 s1 的圆点；现有 aria-label=${JSON.stringify(dotLabels)}`);
  await dots.nth(s1DotIndex).click({ force: true });
  log(`PASS-ACT 回看 s1 圆点：第 ${s1DotIndex + 1} 个圆点`);
  await waitSel(page, "[data-lesson-conv-review]", "回看标记在场");
  const currentDotLabel = await page.locator("[data-lesson-conv-dot-current='true']").first().getAttribute("aria-label");
  if (!(currentDotLabel ?? "").includes("级进")) fail(`回看时当前进度点应仍在级进，实际 aria-label=${currentDotLabel}`);
  await assertCount(page, "[data-lesson-conv-dot-current='true']", 1, "回看时当前进度点唯一");
  const stepsAfter = await fetchSteps();
  if (JSON.stringify(stepsBefore) !== JSON.stringify(stepsAfter)) {
    fail(`只读回看写入了课程状态：before=${JSON.stringify(stepsBefore)} after=${JSON.stringify(stepsAfter)}`);
  }
  pass("回看 s1 只读（回看前后 state.steps 逐字节一致），当前进度仍在 s2");
  await shot(page, "05-review.png", "回看 s1");

  // 点当前进度圆点回到最新 → 回看标记消失（外圈语义）
  const currentIndex = dotLabels.findIndex((label) => label.includes("级进"));
  if (currentIndex < 0) fail(`未找到当前进度圆点；aria-label=${JSON.stringify(dotLabels)}`);
  await dots.nth(currentIndex).click({ force: true });
  log(`PASS-ACT 点当前进度圆点回到最新：第 ${currentIndex + 1} 个圆点`);
  await waitCount(page, "[data-lesson-conv-review]", 0, "回到最新后回看标记清除");
  pass("点当前进度圆点回到最新");
  await shot(page, "06-advance.png", "级进（最新）");

  // ── G（534-D6B1-RAIL-2）：轨迹条贴工程对话区右缘 + hover 摘要卡 + 点击跳转 ──
  // 用户手测反馈：「右侧有非常大的空余地带，为什么不把圆点贴着右侧放」，
  // 「想要显示内容摘要」。断言：右缘差 ≤16px、刻度在 680px 正文列之外、
  // hover 第一项出现 role=tooltip 摘要卡（标题 + 截断正文）、点击跳转/回看标记。
  const railGeom = await page.evaluate(() => {
    const thread = document.querySelector("[data-project-thread]");
    const rail = document.querySelector("[data-lesson-conv-dots]");
    const host = document.querySelector("[data-lesson-conv-stream]");
    const ticks = Array.from(document.querySelectorAll("[data-lesson-conv-dot]"));
    if (!thread || !rail || !host || ticks.length === 0) return null;
    const threadRect = thread.getBoundingClientRect();
    const railRect = rail.getBoundingClientRect();
    const streamRect = host.getBoundingClientRect();
    const tickRects = ticks.map((tick) => tick.getBoundingClientRect());
    return {
      // 工程对话区可见右缘：clientWidth 不含滚动条（滚动条不是对话内容区）。
      contentRight: threadRect.left + thread.clientWidth,
      railRight: railRect.right,
      tickRight: Math.max(...tickRects.map((rect) => rect.right)),
      streamRight: streamRect.right,
      tickCount: ticks.length
    };
  });
  if (!railGeom) fail("RAIL-2：未找到轨迹条/刻度/正文列");
  const railGap = railGeom.contentRight - railGeom.tickRight;
  if (!(railGap >= 0 && railGap <= 16)) {
    fail(`RAIL-2：轨迹条未贴工程对话区右缘——刻度右缘差 ${railGap.toFixed(1)}px（要求 0–16px）`);
  }
  const outsideColumn = railGeom.tickRight - railGeom.streamRight;
  if (outsideColumn < 100) {
    fail(`RAIL-2：轨迹条仍在 680px 正文列内（刻度右缘=${railGeom.tickRight.toFixed(1)}，正文列右缘=${railGeom.streamRight.toFixed(1)}）`);
  }
  pass(`轨迹条贴工程对话区右缘（刻度右缘差 ${railGap.toFixed(1)}px；正文列外 ${outsideColumn.toFixed(1)}px；刻度 ${railGeom.tickCount} 个）`);

  const firstTick = page.locator("[data-lesson-conv-dot]").first();
  await firstTick.hover({ force: true });
  const firstCard = page.locator("[data-lesson-conv-dot-card]").first();
  try {
    await firstCard.waitFor({ state: "visible", timeout: ASSERT_TIMEOUT_MS });
  } catch (failure) {
    fail(`RAIL-2：hover 第一项未出现摘要卡——${failure instanceof Error ? failure.message : failure}`);
  }
  const cardTitle = ((await firstCard.getAttribute("data-lesson-conv-dot-card-title")) ?? "").trim();
  const cardText = ((await firstCard.getAttribute("data-lesson-conv-dot-card-text")) ?? "").trim();
  const cardRole = await firstCard.getAttribute("role");
  const cardVisibleText = ((await firstCard.textContent()) ?? "").trim();
  if (cardRole !== "tooltip") fail(`RAIL-2：摘要卡 role=${cardRole}（要求 tooltip）`);
  if (!cardTitle) fail("RAIL-2：摘要卡缺标题");
  if (!cardText || !cardVisibleText.includes(cardText)) {
    fail(`RAIL-2：摘要卡缺截断正文（title=${cardTitle}；text=${cardText}；card=${cardVisibleText.slice(0, 120)}）`);
  }
  if (cardText.length > 81) fail(`RAIL-2：摘要正文未截断到 80 字（实际 ${cardText.length} 字符）`);
  if (/step_id|s\d+_|dot:|asset_/.test(`${cardTitle} ${cardText}`)) {
    fail(`RAIL-2：摘要卡出现内部 ID（${cardTitle} / ${cardText}）`);
  }
  pass(`hover 第一项出现摘要卡（role=tooltip；标题=${cardTitle}；正文 ${cardText.length} 字）`);
  // 120ms 出现/消失过渡收敛后再截图（避免上一张悬停卡的残影混入证据）。
  await new Promise((done) => setTimeout(done, 200));
  await shot(page, "rail-hover.png", "轨迹条 hover 摘要卡");

  const threadScrollBefore = await page.evaluate(() => document.querySelector("[data-project-thread]")?.scrollTop ?? 0);
  const railLabels = await page.locator("[data-lesson-conv-dot]").evaluateAll((nodes) => nodes.map((node) => node.getAttribute("aria-label") ?? ""));
  const reviewTickIndex = railLabels.findIndex((label) => label.includes("同音反复"));
  if (reviewTickIndex < 0) fail(`RAIL-2：未找到回看刻度；aria-label=${JSON.stringify(railLabels)}`);
  await page.locator("[data-lesson-conv-dot]").nth(reviewTickIndex).click({ force: true });
  await waitSel(page, "[data-lesson-conv-review]", "点击刻度后回看标记出现");
  await waitCount(page, "[data-lesson-conv-dot-reviewing='true']", 1, "点击刻度后回看刻度唯一");
  const threadScrollAfter = await page.evaluate(() => document.querySelector("[data-project-thread]")?.scrollTop ?? 0);
  if (threadScrollAfter === threadScrollBefore) {
    fail(`RAIL-2：点击刻度未跳转（scrollTop 仍为 ${threadScrollBefore}）`);
  }
  pass(`点击刻度跳转：scrollTop ${threadScrollBefore} → ${threadScrollAfter}，回看标记出现`);
  // 刻度颜色/宽度有 120ms 过渡（hover 离开时从加深色回绿）——等过渡收敛再读计算色。
  await new Promise((done) => setTimeout(done, 250));
  const currentTick = page.locator("[data-lesson-conv-dot-current='true']");
  await assertCount(page, "[data-lesson-conv-dot-current='true']", 1, "回看时当前进度刻度唯一");
  const currentTickClass = (await currentTick.first().getAttribute("class")) ?? "";
  if (!currentTickClass.includes("lesson-conv-dot--current")) {
    fail(`RAIL-2：当前进度刻度缺 lesson-conv-dot--current class（实际 ${currentTickClass}）`);
  }
  const currentColor = await currentTick.first().evaluate((node) => getComputedStyle(node).backgroundColor);
  if (currentColor !== "rgb(22, 163, 74)") fail(`RAIL-2：当前进度刻度应为绿色 #16a34a，实际 ${currentColor}`);
  pass("当前进度刻度仍为绿色（data-lesson-conv-dot-current=true + #16a34a）");
  // 回到最新（清回看），供后续刷新断言。
  await currentTick.first().click({ force: true });
  await waitCount(page, "[data-lesson-conv-review]", 0, "回到最新后回看标记清除");

  // ── F 续：刷新后按 state.events + 缓存重建，无重复控件 ──
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "刷新后会话面就绪");
  await waitCount(page, "[data-lesson-conv-node]", 3, "刷新后节点数=3（s0/s1/s2 各 1，无重复）");
  await assertCount(page, "[data-lesson-conv-node='s1']", 1, "刷新后 s1 唯一");
  await assertCount(page, "[data-lesson-conv-readonly='true'][data-lesson-conv-question-step='s1']", 1, "刷新后历史题仍只读且唯一");
  await waitCount(page, "[data-lesson-conv-start-quiz]", 1, "刷新后当前步「开始测验」唯一");
  await assertCount(page, "[data-lesson-question]", 1, "刷新后无重复题目控件");
  const reloadedText = await textOf(page, "[data-lesson-conv-stream]");
  if (reloadedText.includes("题目准备中")) fail("刷新后仍有未收敛的题目占位");
  pass("刷新后按 state.events 重建、无重复控件");

  // ── H（534-D6B1-RAIL-2）：1280×800 贴边不遮正文 + 窄屏回退截图 ──
  // 停止条件：贴边在 1280×800 遮挡正文必须回退，不得硬贴。
  await page.setViewportSize({ width: 1280, height: 800 });
  await new Promise((done) => setTimeout(done, 400));
  const wideGeom = await page.evaluate(() => {
    const thread = document.querySelector("[data-project-thread]");
    const host = document.querySelector("[data-lesson-conv-stream]");
    const ticks = Array.from(document.querySelectorAll("[data-lesson-conv-dot]"));
    if (!thread || !host || ticks.length === 0) return null;
    const threadRect = thread.getBoundingClientRect();
    const streamRect = host.getBoundingClientRect();
    const tickRects = ticks.map((tick) => tick.getBoundingClientRect());
    return {
      contentRight: threadRect.left + thread.clientWidth,
      tickRight: Math.max(...tickRects.map((rect) => rect.right)),
      tickLeft: Math.min(...tickRects.map((rect) => rect.left)),
      streamRight: streamRect.right
    };
  });
  if (!wideGeom) fail("RAIL-2：1280×800 未找到轨迹条/刻度/正文列");
  const overlap1280 = wideGeom.tickLeft - wideGeom.streamRight;
  if (overlap1280 < 0) fail(`RAIL-2：1280×800 轨迹条压到正文列 ${(-overlap1280).toFixed(1)}px（必须回退，不得硬贴）`);
  const gap1280 = wideGeom.contentRight - wideGeom.tickRight;
  if (!(gap1280 >= 0 && gap1280 <= 16)) {
    fail(`RAIL-2：1280×800 轨迹条右缘差 ${gap1280.toFixed(1)}px（要求 0–16px）`);
  }
  pass(`1280×800 轨迹条贴右缘（差 ${gap1280.toFixed(1)}px）且不遮挡正文（间距 ${overlap1280.toFixed(1)}px）`);

  await page.setViewportSize({ width: 860, height: 800 });
  await new Promise((done) => setTimeout(done, 500));
  try {
    await page.waitForSelector("[data-lesson-conv-dots-narrow='true']", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`RAIL-2：窄屏 <900px 未回退到列内形态——${failure instanceof Error ? failure.message : failure}`);
  }
  const narrowGeom = await page.evaluate(() => {
    const conv = document.querySelector("[data-lesson-conversation]");
    const thread = document.querySelector("[data-project-thread]");
    if (!conv || !thread) return null;
    const convRect = conv.getBoundingClientRect();
    const threadRect = thread.getBoundingClientRect();
    return { convWidth: convRect.width, convRight: convRect.right, threadContentRight: threadRect.left + thread.clientWidth };
  });
  if (!narrowGeom) fail("RAIL-2：窄屏未找到会话面/工程对话区");
  if (narrowGeom.convWidth > 680.5) fail(`RAIL-2：窄屏会话面宽度 ${narrowGeom.convWidth.toFixed(1)}px（要求 ≤680）`);
  if (narrowGeom.convRight > narrowGeom.threadContentRight + 1) {
    fail(`RAIL-2：窄屏会话面溢出工程对话区（${narrowGeom.convRight.toFixed(1)} > ${narrowGeom.threadContentRight.toFixed(1)}）`);
  }
  pass(`窄屏 <900px 回退列内形态（data-lesson-conv-dots-narrow=true；会话面 ${narrowGeom.convWidth.toFixed(1)}px ≤680）`);
  await shot(page, "rail-narrow.png", "窄屏回退（轨迹条在正文列内）");

  // ── 537 第二程：直接开始（默认称呼/默认语气；上一局的画像不串场）──
  await resetMock();
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='persona']", "第二程问候门");
  await waitSel(page, "[data-lesson-conv-greeting]", "第二程问候在场");
  const startBefore = startCallCount(mock);
  await forceClick(page, "[data-lesson-conv-start-direct]", "「直接开始」");
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "直接开始进入乐局");
  if (startCallCount(mock) - startBefore !== 1) {
    fail(`第二程进度应恰好启动一次（start 计数 ${startBefore} → ${startCallCount(mock)}）`);
  }
  pass("直接开始 → 进度恰好启动一次");
  const personaReceipt2 = await fetchPersona();
  const personaView2 = personaReceipt2?.persona ?? {};
  if (personaView2.user_address !== "你" || personaView2.vit_address !== "Vit" || personaView2.status !== "default") {
    fail(`直接开始应使用默认称呼（另一局画像不串场）：${JSON.stringify(personaView2)}`);
  }
  pass("直接开始使用默认称呼（你/Vit/default），上一局画像未带过来");
  await shot(page, "07-start-direct.png", "直接开始（默认称呼）");

  // ── 534-D6B S4a-补：listen_only 赏析步原生呈现（reset chapter=listen 种
  //    「前序完成、s12_listen active」场景；会话已存在 → 不走问候门）──
  await resetMock("listen");
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  // 相位：会话面就绪且不是 fallback（赏析步原生呈现，不再走流尾面板接缝）。
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "赏析场景会话面就绪（会话已存在，不走问候门）");
  const listenPhase = await page.locator("[data-lesson-conversation]").getAttribute("data-lesson-conv-phase");
  if (listenPhase === "fallback") fail(`赏析步不得落 fallback 相位（实际 ${listenPhase}）`);
  pass(`对话面相位不是 fallback（${listenPhase}）`);
  // 节点消息：恰好 1、kind=listen_only、讲稿正文在场。
  await waitCount(page, "[data-lesson-conv-node='s12_listen']", 1, "赏析节点恰好 1");
  await waitAttr(page, "[data-lesson-conv-node='s12_listen']", "data-lesson-conv-node-kind", "listen_only", "赏析节点 kind=listen_only");
  await waitSel(page, "[data-lesson-conv-node='s12_listen'] [data-lesson-teach-text]", "赏析讲稿正文在场");
  const listenText = await textOf(page, "[data-lesson-conv-node='s12_listen']");
  if (!listenText.includes("一问一答")) fail(`赏析讲稿内容不在场（正文=${listenText.slice(0, 120)}）`);
  pass("赏析步讲稿内容入流");
  // 无测验按钮、无「进入测验」类入口、赏析步自身无题目控件（场景 events 含
  // s1 的历史出题事件——既有旅程遗留的只读题合法在场，不属赏析步）。
  await assertCount(page, "[data-lesson-conv-start-quiz]", 0, "赏析场景无「开始测验」按钮");
  await assertCount(page, "[data-lesson-conv-question-step='s12_listen']", 0, "赏析步无题目实例");
  await assertCount(page, "[data-lesson-conv-readonly='true'][data-lesson-conv-question-step='s1']", 1, "历史题只读唯一（s1 旅程遗留）");
  await shot(page, "08-listen-only.png", "赏析步原生呈现（无测验按钮）");
  // 推进：点「继续」→ node_done（roster 末步 → 课完成；服务端权威核对）。
  // 只讲步的完成回执不写系统话术——DOM 只有空反馈锚（高 0 不可见），用计数
  // 断言存在性（主旅程 D 段同口径：无题步完成无话术）。
  await forceClick(page, "[data-lesson-conv-continue-listen]", "赏析「继续」");
  await waitCount(page, "[data-lesson-conv-feedback-step='s12_listen']", 1, "赏析 node_done 推进证据（空反馈锚在场）");
  await waitCount(page, "[data-lesson-conv-continue-listen]", 0, "完成后「继续」钮消失（只读）");
  await waitSel(page, "[data-lesson-conv-complete]", "roster 末步推进证据（课完成标记在场）");
  const listenSteps = await fetchSteps();
  const listenRow = listenSteps.find((row) => row.step_id === "s12_listen");
  if (!listenRow || listenRow.state !== "done") {
    fail(`点继续后赏析步未完成（state=${JSON.stringify(listenRow)}）`);
  }
  pass("点「继续」后 s12_listen=done（服务端权威），等价推进证据齐");
  await shot(page, "09-listen-done.png", "赏析步完成（课收口）");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 534-D6A 乐局对话化首段 E2E（lessonSurface=conversation） ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation",
    log: (line) => {
      mockRequestLog.push(line);
      logStream.write(`${line}\n`);
    }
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

    // 预热：吸收 vite Re-optimizing 的 full page reload（531 加固同款；不触断言）。
    await resetMock();
    await page.goto(`${vite.url}/app/?surface=project&lessonSurface=conversation`, {
      timeout: VITE_TIMEOUT_MS,
      waitUntil: "domcontentloaded"
    });
    for (let attempt = 1; attempt <= 3; attempt++) {
      await page.waitForSelector("[data-lesson-conversation]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
      await page.evaluate(() => {
        window.__e2ePreheatToken = Date.now();
      }).catch(() => {});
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
      resolve(ARTIFACT_DIR, "lesson-conversation-mock-requests.json"),
      JSON.stringify(
        { scenario: "lesson-conversation", requests: mock.state.requests, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`RESULT PASS（六条断言全过；截图 6 张）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-failure.png"), fullPage: false }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
