/*
 * 534-D6B S2 场景：乐局对话面 · 收局步入流（closing 原生呈现）浏览器级 DOM 旅程。
 *
 * 装置：mock agent（缺省 18784，scenario="lesson-conversation-closing"，有状态脚本面
 * 见 lessonMockScript.mjs 的 createLessonConversationMock({ startAt: "closing" })）
 * + vite dev（VITE_AGENT_PROXY→mock）+ Playwright chromium headless。
 *
 * 场景状态：开场/知识点/实践/成曲（已「听过」listened）已完成，当前步=收局；
 * 首次「保存并结课」注入一次失败（fail-honest→重试成功）。
 *
 * 断言（卡「领取与裁定 2026-11-29」S2 + FIX-S19-YUE2-SINGLE-1）：
 *   A 收局步卡在流内原生呈现：不落 fallback、无嵌面板、命名输入与保存钮可交互；
 *     每个节点只出现一次（s0/s1/s2/s13/s19/s20 各 1，DOM 顺序=事件时间序）；
 *   B 活收局步不预取 E12 摘要（请求账=0；现场摘要源=close 回执）；
 *   C close 失败如实报错：步卡域错误驻留（save_failed）+ 无已存徽标；
 *   D close 成功：已存徽标 + 回执摘要表（S19 单版无偏好行）+「本课已完成」行；
 *   E completed 后停会话面轮询：/agent/lesson/state 请求账 4.5s 窗口零增长；
 *   F 重载回看：收局摘要从既有 E12 /agent/lesson/summary 取（恰好 1 次）、
 *     步卡只读带已存徽标、命名输入禁用、节点无重复、轮询保持停止。
 *
 * 工件：截图 + 请求账 + 日志写 coord/runs/534-D6B-S1S2/e2e-closing/run_<时间戳>/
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

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 18784);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ?? resolve(REPO_ROOT, "coord", "runs", "534-D6B-S1S2", "e2e-closing", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const CLOSING_STEP_ID = "s20_closing";
const NODE_ORDER = ["s0_opening", "s1", "s2", "s13_form_free_curve", "s19_versions", CLOSING_STEP_ID];

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-conversation-closing.log"), { flags: "a" });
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

// FIX-LESSON-REVIEW-ENTRY-1 真栈可达性：按钮中心 elementFromPoint 命中自身、
// pointer-events/visibility 可点、且整张卡在视口内（CDP 曾抓到卡定位到 y=-310）。
async function assertReachable(locator, label) {
  const result = await locator.first().evaluate((element) => {
    const rect = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    const card = element.closest("[data-lesson-conv-dot-card]");
    const cardRect = card ? card.getBoundingClientRect() : null;
    const thread = element.closest("[data-project-thread]");
    const threadRect = thread ? thread.getBoundingClientRect() : null;
    const cx = rect.left + rect.width / 2;
    const cy = rect.top + rect.height / 2;
    const hit = document.elementFromPoint(cx, cy);
    return {
      rect: { x: rect.x, y: rect.y, w: rect.width, h: rect.height },
      cardRect: cardRect ? { x: cardRect.x, y: cardRect.y, w: cardRect.width, h: cardRect.height } : null,
      threadRect: threadRect ? { x: threadRect.x, y: threadRect.y, w: threadRect.width, h: threadRect.height } : null,
      cardOpen: card?.getAttribute("data-lesson-conv-dot-card-open") ?? "",
      visibility: style.visibility,
      pointerEvents: style.pointerEvents,
      hitSelf: hit === element || (hit !== null && element.contains(hit)),
      hitTag: hit?.tagName ?? null,
      hitClass: typeof hit?.className === "string" ? hit.className : "",
      inViewport: rect.top >= 0 && rect.left >= 0 && rect.bottom <= window.innerHeight && rect.right <= window.innerWidth,
      cardInViewport: cardRect ? cardRect.top >= 0 && cardRect.bottom <= window.innerHeight : false,
      cardInThread: cardRect && threadRect
        ? cardRect.top >= threadRect.top && cardRect.bottom <= threadRect.bottom && cardRect.left >= threadRect.left && cardRect.right <= threadRect.right
        : false
    };
  });
  const detail = JSON.stringify(result);
  if (result.cardOpen !== "true") fail(`${label}：卡片 open 非 true——${detail}`);
  if (result.visibility !== "visible") fail(`${label}：按钮 visibility=${result.visibility}——${detail}`);
  if (result.pointerEvents === "none") fail(`${label}：按钮 pointer-events=none——${detail}`);
  if (!result.hitSelf) fail(`${label}：elementFromPoint 未命中按钮（hit=${result.hitTag}.${result.hitClass}）——${detail}`);
  if (!result.inViewport) fail(`${label}：按钮不在视口内——${detail}`);
  if (!result.cardInViewport) fail(`${label}：卡片不在视口内——${detail}`);
  if (!result.cardInThread) fail(`${label}：卡片越出滚动容器（会被 overflow 裁剪/主区接管命中）——${detail}`);
  pass(`${label}（可达：${result.rect.x.toFixed(0)},${result.rect.y.toFixed(0)}；cardY=${(result.cardRect?.y ?? 0).toFixed(0)}；open=${result.cardOpen}）`);
}

function countRoute(mock, route) {
  return mock.state.requests.filter((row) => row.route === route).length;
}

async function resetMock() {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter: "conversation-closing" })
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

  // ── A：收局步卡流内原生呈现；节点各一次、按事件时间序 ──
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "会话面 ready 相位");
  await assertCount(page, "[data-lesson-panel]", 0, "嵌面板不挂载");
  const nodeIDs = await page.locator("[data-lesson-conv-node]").evaluateAll((nodes) =>
    nodes.map((node) => node.getAttribute("data-lesson-conv-node"))
  );
  if (JSON.stringify(nodeIDs) !== JSON.stringify(NODE_ORDER)) {
    fail(`节点顺序应=${JSON.stringify(NODE_ORDER)}，实际 ${JSON.stringify(nodeIDs)}`);
  }
  pass(`节点按事件时间入流且各一次（${nodeIDs.join(" → ")}）`);
  await waitSel(page, "[data-lesson-conv-step='closing']", "收局步卡在场");
  await assertCount(page, "[data-lesson-conv-step='closing']", 1, "收局步卡唯一");
  await waitSel(page, "[data-lesson-conv-step='closing'] [data-lesson-project-name]", "命名输入在场");
  const nameInput = page.locator("[data-lesson-conv-step='closing'] [data-lesson-project-name]").first();
  if (await nameInput.isDisabled()) fail("活收局步命名输入不应禁用");
  if (await page.locator("[data-lesson-close]").first().isDisabled()) fail("活收局步保存钮不应禁用");
  pass("命名输入与保存钮可交互");

  // ── B：活收局步不预取 E12 摘要 ──
  const summaryBefore = countRoute(mock, "GET /agent/lesson/summary");
  if (summaryBefore !== 0) fail(`活收局步不得预取 E12 摘要（已 ${summaryBefore} 次）`);
  pass("活收局步不预取 E12 摘要（现场摘要源=close 回执）");
  await page.locator("[data-lesson-conv-step='closing']").scrollIntoViewIfNeeded();
  await shot(page, "closing-live.png", "收局步卡（活当前步在流内）");


  // ── C：命名 → 首次保存注入失败：步卡域错误驻留 + 无已存徽标 ──
  await nameInput.fill("我的第一支旋律");
  await forceClick(page, "[data-lesson-close]", "保存并结课（首次，注入失败）");
  await waitSel(page, "[data-lesson-conv-close-error='save_failed']", "close 失败披露（步卡域驻留）");
  const closeErrorText = (await page.locator("[data-lesson-conv-close-error='save_failed']").first().textContent()) ?? "";
  if (!closeErrorText.includes("close failed")) fail(`close 失败应如实直出 mock 原因，实际「${closeErrorText}」`);
  await assertCount(page, "[data-lesson-saved]", 0, "失败后无已存徽标（不伪造完成）");
  pass("close 失败如实报错且不伪造完成");
  await page.locator("[data-lesson-conv-close-error='save_failed']").scrollIntoViewIfNeeded();
  await new Promise((done) => setTimeout(done, 200));
  await shot(page, "closing-failed.png", "保存失败披露（驻留）");
  // 驻留性：错误跨 ≥2 个轮询周期（~4s）仍在（不落会被成功轮询清掉的共享槽）。
  await page.waitForTimeout(4000);
  await assertCount(page, "[data-lesson-conv-close-error='save_failed']", 1, "失败披露驻留（跨轮询周期）");

  // ── D：重试保存成功：徽标 + 回执摘要表 + 本课已完成 ──
  await forceClick(page, "[data-lesson-close]", "保存并结课（重试）");
  await waitSel(page, "[data-lesson-saved]", "已存徽标");
  await waitSel(page, "[data-lesson-closing-summary] [data-lesson-summary-row='s1']", "回执摘要表行（知识点）");
  // FIX-S19-YUE2-SINGLE-1：S19 单版不再有偏好行（旧 preference 记录字段不呈现）。
  await assertCount(page, "[data-lesson-closing-summary] .lesson-summary-preference", 0, "摘要不出现偏好行");
  pass("close 成功：已存徽标 + 回执摘要表（无偏好行）");
  await waitSel(page, "[data-lesson-conv-complete]", "本课已完成行");
  await shot(page, "closing-saved.png", "保存成功（摘要 + 完成行）");

  // ── E：completed 后停会话面轮询 ──
  const stateCountAfterClose = countRoute(mock, "GET /agent/lesson/state");
  await page.waitForTimeout(4500);
  const stateCountAfterWindow = countRoute(mock, "GET /agent/lesson/state");
  if (stateCountAfterWindow !== stateCountAfterClose) {
    fail(`completed 后应停会话面轮询（state 请求 ${stateCountAfterClose} → ${stateCountAfterWindow}）`);
  }
  pass(`completed 后停轮询（4.5s 窗口 state 请求零增长：${stateCountAfterClose}）`);
  const summaryAfterClose = countRoute(mock, "GET /agent/lesson/summary");
  if (summaryAfterClose !== 0) fail(`同挂载内已有 close 回执摘要，不得再取 E12（已 ${summaryAfterClose} 次）`);
  pass("同挂载内不重复取 E12 摘要");

  // ── F：重载回看——摘要从既有 E12 取、步卡只读带徽标、无重复、轮询保持停止 ──
  await page.reload({ timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await waitSel(page, "[data-lesson-conversation][data-lesson-conv-phase='ready']", "重载后会话面就绪");
  for (const stepID of NODE_ORDER) {
    await assertCount(page, `[data-lesson-conv-node='${stepID}']`, 1, `重载后节点 ${stepID} 唯一`);
  }
  await waitSel(page, "[data-lesson-conv-step='closing']", "重载后收局步卡在场");
  const summaryAfterReload = countRoute(mock, "GET /agent/lesson/summary");
  if (summaryAfterReload !== 1) fail(`重载回看应恰取一次 E12 摘要，实际 ${summaryAfterReload}`);
  pass("重载回看摘要从既有 E12 端点取（恰好 1 次）");
  await waitSel(page, "[data-lesson-closing-summary] [data-lesson-summary-row='s1']", "E12 摘要表行呈现");
  await waitSel(page, "[data-lesson-saved]", "重载回看带已存徽标（收局 done=已保存结课）");
  const reviewInput = page.locator("[data-lesson-conv-step='closing'] [data-lesson-project-name]").first();
  if (!(await reviewInput.isDisabled())) fail("重载回看命名输入应禁用（只读）");
  if (!(await page.locator("[data-lesson-close]").first().isDisabled())) fail("重载回看保存钮应禁用（只读）");
  pass("重载回看收局步卡只读");
  await page.locator("[data-lesson-conv-step='closing']").scrollIntoViewIfNeeded();
  await shot(page, "closing-reload-review.png", "重载后回看（E12 摘要）");
  const stateCountAfterReload = countRoute(mock, "GET /agent/lesson/state");
  await page.waitForTimeout(4500);
  const stateCountAfterReloadWindow = countRoute(mock, "GET /agent/lesson/state");
  if (stateCountAfterReloadWindow !== stateCountAfterReload) {
    fail(`重载后（completed）应保持停轮询（state 请求 ${stateCountAfterReload} → ${stateCountAfterReloadWindow}）`);
  }
  pass(`重载后轮询保持停止（4.5s 窗口 state 请求零增长：${stateCountAfterReload}）`);

  // ── A2（FIX-LESSON-REVIEW-ENTRY-1）：摘要卡可交互 ──
  //  hover 打开 → 移入卡片不消失 → 点卡片=回看（review 标记）→ 卡内
  //  「重做这个环节」可点（不再是 hover 态重渲染吞点击）→ 确认 → enter_step redo
  //  → s19 回当前步 work/brief。
  // 真栈用户点的是反馈/消息圆点（kind=message，带 step_id）：按点序枚举后选
  // s19 的 message 点，验「消息/反馈点也能回看+重做」，而不是只测 node 大点。
  const dotMeta = await page.locator("[data-lesson-conv-dot]").evaluateAll((nodes) =>
    nodes.map((node, index) => ({
      i: index,
      kind: node.getAttribute("data-lesson-conv-dot-kind") ?? "",
      item: node.getAttribute("data-lesson-conv-dot-item") ?? "",
      step: node.getAttribute("data-lesson-conv-dot-step") ?? "",
      label: node.getAttribute("aria-label") ?? ""
    }))
  );
  log(`PROBE dots（${dotMeta.length}）：${JSON.stringify(dotMeta)}`);
  const messageDotIndex = dotMeta.findIndex((row) => row.kind === "message" && row.step === "s19_versions");
  if (messageDotIndex < 0) {
    fail(`未找到 s19 的消息/反馈圆点；枚举=${JSON.stringify(dotMeta)}`);
  }
  log(`PROBE 选中 s19 消息点 #${messageDotIndex + 1}：${JSON.stringify(dotMeta[messageDotIndex])}`);
  const finalDot = page.locator("[data-lesson-conv-dot]").nth(messageDotIndex);
  const wrap = finalDot.locator("xpath=..");
  const card = wrap.locator("[data-lesson-conv-dot-card]");
  await finalDot.hover();
  await waitSel(page, "[data-lesson-conv-dot-card][data-lesson-conv-dot-card-open='true']", "摘要卡 hover 打开");
  await card.hover();
  await page.waitForTimeout(400); // 覆盖旧实现的 250ms 关闭缓冲窗口
  if ((await card.getAttribute("data-lesson-conv-dot-card-open")) !== "true") fail("移入摘要卡后卡片消失");
  pass(`摘要卡移入不消失（message 点 #${messageDotIndex + 1}）`);
  // 消息/反馈点回看态也必须带「重做这个环节」（真栈卡高 125 vs 76 的回归）。
  const beforeReview = await card.evaluate((element) => ({
    h: element.getBoundingClientRect().height,
    redo: element.querySelectorAll("[data-lesson-conv-dot-redo]").length
  }));
  if (beforeReview.redo !== 1) fail(`s19 消息点回看前缺重做按钮：${JSON.stringify(beforeReview)}`);
  if (beforeReview.h < 110) fail(`s19 消息点卡片高度异常：${JSON.stringify(beforeReview)}`);
  pass(`s19 消息/反馈点卡含重做按钮（高 ${beforeReview.h.toFixed(0)}）`);
  // 点卡片正文 = 回看：出现回看标记（不会落到重做）。
  await card.locator("[data-lesson-conv-dot-card-title-text]").click();
  await waitSel(page, "[data-lesson-conv-node='s19_versions'] [data-lesson-conv-review]", "点卡正文=回看（s19 节点「回看中」标记）");
  if ((await page.locator("[data-lesson-conv-dot][data-lesson-conv-dot-reviewing='true']").count()) === 0) {
    fail("点卡正文后刻度 reviewing=true 未出现");
  }
  if ((await card.getAttribute("data-lesson-conv-dot-card-open")) !== "false") fail("点卡片回看后卡片应关闭");
  const closedCardBox = await card.evaluate((element) => {
    const rect = element.getBoundingClientRect();
    return { h: rect.height, redo: element.querySelectorAll("[data-lesson-conv-dot-redo]").length };
  });
  log(`PROBE 回看后关闭态卡片 ${JSON.stringify(closedCardBox)}`);
  pass("点击摘要卡正文 = 回看（reviewing 刻度 + 节点「回看中」标记）");
  // 重新打开 → 卡内「重做这个环节」→ 确认 → redo 请求与步态变化。
  await page.mouse.move(5, 5); // 先移出摘要卡/轨迹区，模拟真实鼠标离开再回来
  await finalDot.hover();
  await waitSel(page, "[data-lesson-conv-dot-card][data-lesson-conv-dot-card-open='true']", "重做前卡片再次打开");
  const reopenedCard = await card.evaluate((element) => ({
    h: element.getBoundingClientRect().height,
    redo: element.querySelectorAll("[data-lesson-conv-dot-redo]").length
  }));
  if (reopenedCard.redo !== 1) fail(`回看后重开卡缺「重做这个环节」：${JSON.stringify(reopenedCard)}`);
  if (reopenedCard.h < 110) fail(`回看后卡片高度异常（应含重做按钮）：${JSON.stringify(reopenedCard)}`);
  pass(`回看后重开卡仍含重做按钮（高 ${reopenedCard.h.toFixed(0)}）`);
  const redoButton = card.locator("[data-lesson-conv-dot-redo]");
  if (!(await redoButton.isVisible())) fail("卡内「重做这个环节」不可见");
  // 先真实悬停到按钮上（指针从刻度移入卡片）——复现 CDP「移入后 open=false」路径。
  await redoButton.hover();
  await assertReachable(redoButton, "重做按钮真栈可达（按钮中心命中自身 + 卡片在视口内）");
  await shot(page, "redo-card-visible.png", "摘要卡打开且重做按钮可达（视口内）");
  try {
    await redoButton.click({ timeout: 10_000 });
  } catch (failure) {
    fail(`卡内「重做这个环节」点击失败——${failure instanceof Error ? failure.message : failure}`);
  }
  await waitSel(page, "[data-lesson-conv-dot-redo-confirm]", "重做确认文案出现");
  const confirmText = (await page.locator("[data-lesson-conv-dot-redo-confirm]").first().textContent()) ?? "";
  if (!confirmText.includes("重做会清掉该步完成记录")) fail(`确认文案不符：「${confirmText}」`);
  pass("卡内重做按钮可点 + 确认文案在场");
  const redoRequest = page.waitForRequest(
    (request) => request.url().includes("/agent/lesson/enter_step") && request.method() === "POST",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await page.locator("[data-lesson-conv-dot-redo-approve]").first().click();
  const redoBody = (await redoRequest).postDataJSON?.() ?? {};
  if (redoBody.mode !== "redo" || redoBody.step_id !== "s19_versions") {
    fail(`redo 请求体不符：${JSON.stringify(redoBody)}`);
  }
  pass("确认重做 → POST enter_step mode=redo（s19_versions）");
  await waitSel(page, "[data-lesson-conv-node='s19_versions'][data-lesson-conv-node-current='true']", "重做后 s19 回到当前步");
  await waitSel(page, "[data-lesson-conv-step='final_versions']:not([data-lesson-conv-readonly='true'])", "重做后成曲卡回可编辑态");
  await waitSel(page, "[data-lesson-conv-step='final_versions'] [data-lesson-step-phase='brief']", "重做后 s19 回 brief（work）");
  pass("重做后 s19 回 work/brief（render 由服务端状态权威驱动）");
  await shot(page, "redo-after.png", "摘要卡重做后 s19 回 work/brief");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  log(`=== 534-D6B S2 收局入流 E2E（lessonSurface=conversation） ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-conversation-closing",
    log: (line) => logStream.write(`${line}\n`)
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-conversation-closing）`);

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
      resolve(ARTIFACT_DIR, "lesson-conversation-closing-mock-requests.json"),
      JSON.stringify(
        { scenario: "lesson-conversation-closing", requests: mock.state.requests, unknownPaths: mock.state.unknownPaths },
        null,
        2
      )
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-closing-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`RESULT PASS（S2 收局入流六组断言全过）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-conversation-closing-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
      if (browser) {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "lesson-conversation-closing-failure.png"), fullPage: false }).catch(() => {});
      }
    } catch {
      // 失败证据落盘尽力而为。
    }
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-conversation-closing-passed-asserts.json"), JSON.stringify({ passed: PASS }, null, 2));
    logStream.end();
  }
  process.exit(exitCode);
}

main().catch((failure) => {
  console.error(failure);
  process.exit(1);
});
