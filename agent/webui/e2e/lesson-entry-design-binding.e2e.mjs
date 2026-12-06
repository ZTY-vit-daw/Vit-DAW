/*
 * 609-F LESSON-ENTRY-DESIGN-BINDING-1：入口/绑定切设计源·浏览器级 e2e
 * （真实 Chromium + mock agent + 宿主桥假体；零真内核、零 LLM）。
 *
 * 覆盖两条主旅程（卡面「浏览器级 e2e 至少覆盖」）：
 *   A 设计源新建 → 绑定 → 面板开：
 *     launcher「新建乐局（设计源）」→ choose_file（purpose=lesson_document）→ 宿主回
 *     design.v2.yaml → POST /agent/lesson/document/create（回执 source_kind=design）→
 *     open_project directive → 宿主通知 surface=project → 乐局面板 gate 开
 *     （data-lesson-surface=conversation 在 DOM）。
 *   B 旧格式绑定 → 面板开 + advisory + 重绑动作（609-F 修订口径）：
 *     工程面 status 回 document 绑定（document_sha256 匹配 → bound+hash_match gate 开）
 *     + legacy_binding_needs_rebind/legacy_binding_advisory（advisory 不挡面板）→
 *     面板挂载 + 「建议显式重绑设计源」条 + 显式「重新绑定到设计源…」动作（未点击前
 *     load 零调用=不自动重绑）→ 点击 → choose_file → 选 design.v2.yaml → POST load
 *     （回执 source_kind=design）→ advisory 清空、source_kind=design、面板保持可用。
 *
 * 装置说明（零产品代码改动）：
 * - mock agent：本文件内嵌 node:http（只脚本化本旅程所需端点；未知路径回显
 *   {ok:true,status:"ok"}，live 请求账全量落工件），不 import 任何 src/ 代码；
 * - 宿主桥假体：addInitScript 注入 chrome.webview，协议忠实回执
 *   （launcher_choose_file → vit_launcher_result picked；launcher_directive →
 *   opened + vit_surface project），并记 received 账；
 * - 工件写 E2E_ARTIFACT_DIR（缺省本 run 目录 e2e-artifacts/run_<时间戳>/）。
 *
 * 门槛：本脚本 exit 0 = PASS。
 */

import { spawn } from "node:child_process";
import { createServer } from "node:http";
import { mkdirSync, writeFileSync, createWriteStream } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

const WEBUI_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const REPO_ROOT = resolve(WEBUI_ROOT, "..", "..");
const require = createRequire(resolve(WEBUI_ROOT, "package.json"));
const { chromium } = require("playwright");

const MOCK_PORT = Number(process.env.E2E_MOCK_PORT ?? 7878);
const RUN_STAMP = new Date().toISOString().replace(/[:.]/g, "-");
const ARTIFACT_DIR =
  process.env.E2E_ARTIFACT_DIR ??
  resolve(REPO_ROOT, "coord", "runs", "609-F-LESSON-ENTRY-DESIGN-BINDING-1", "e2e-artifacts", `run_${RUN_STAMP}`);
const VITE_TIMEOUT_MS = 120_000;
const ASSERT_TIMEOUT_MS = 60_000;
const BRIDGE_TIMEOUT_MS = 15_000;

const DESIGN_FILE = "D:/e2e-mock/design.v2.yaml";
const LEGACY_FILE = "D:/e2e-mock/lesson-document.v0.yaml";
const CREATED_PROJECT = "D:/e2e-mock/lesson-design-created.vit";
const PROJECT_UUID = "uuid-609f-e2e";

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-entry-design-binding.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}
function fail(message) {
  throw new Error(`ASSERT ${message}`);
}

/* ------------------------------ mock agent ------------------------------ */

function startMockAgent() {
  const state = {
    mode: "legacy", // legacy=旧绑定工程；design=设计源绑定
    createCalls: [],
    loadCalls: [],
    requests: []
  };
  const server = createServer((req, res) => {
    const chunks = [];
    req.on("data", (chunk) => chunks.push(chunk));
    req.on("end", () => {
      const url = new URL(req.url, "http://127.0.0.1");
      const body = chunks.length ? JSON.parse(Buffer.concat(chunks).toString("utf8") || "{}") : {};
      state.requests.push({ method: req.method, path: url.pathname, body });
      const json = (status, payload) => {
        res.writeHead(status, { "Content-Type": "application/json" });
        res.end(JSON.stringify(payload));
      };
      if (url.pathname === "/__e2e/mode" && req.method === "POST") {
        state.mode = String(body.mode ?? "legacy");
        return json(200, { ok: true, mode: state.mode });
      }
      if (url.pathname === "/__e2e/state") {
        return json(200, { ok: true, ...state });
      }
      if (url.pathname === "/agent/launcher/greeting") {
        return json(200, { status: "ok", launcher: true, reply: "我在。（609-F e2e fixture greeting）", recent_count: 0 });
      }
      if (url.pathname === "/agent/launcher/recent-projects") {
        return json(200, { status: "ok", projects: [] });
      }
      if (url.pathname === "/agent/ui/state") {
        return json(200, {
          status: "ok",
          project: { project_path: CREATED_PROJECT, name: "lesson-design-created.vit" },
          project_history: { project_uuid: PROJECT_UUID },
          transport: { status: "ok" },
          tracks: []
        });
      }
      if (url.pathname === "/agent/lesson/document/status") {
        if (state.mode === "design") {
          return json(200, {
            ok: true,
            bound: true,
            hash_match: true,
            lesson_id: "music-creation-unit2",
            schema_version: "vit.legame_design.v0",
            source_kind: "design",
            design_sha256: "d".repeat(64),
            document_path: DESIGN_FILE
          });
        }
        // 609-F 修订口径：document_sha256 匹配即 gate 开；legacy 仅 advisory（不挡面板）。
        return json(200, {
          ok: true,
          bound: true,
          hash_match: true,
          lesson_id: "unit2",
          schema_version: "vit.lesson_document.v0",
          document_sha256: "a".repeat(64),
          source_kind: "document",
          legacy_binding_needs_rebind: true,
          legacy_binding_advisory:
            "旧格式绑定（document，document_sha256）：面板可用；建议显式重绑到设计源（design.v2.yaml）以启用设计源主产物（不会自动重绑）。"
        });
      }
      if (url.pathname === "/agent/lesson/document/create" && req.method === "POST") {
        state.createCalls.push(body);
        state.mode = "design";
        return json(200, {
          ok: true,
          lesson_id: "fixture-design",
          project_path: CREATED_PROJECT,
          project_uuid: PROJECT_UUID,
          source_kind: "design",
          design_sha256: "d".repeat(64),
          steps: 21,
          teach_blocks: 21,
          schema_version: "vit.legame_design.v0"
        });
      }
      if (url.pathname === "/agent/lesson/document/load" && req.method === "POST") {
        state.loadCalls.push(body);
        if (String(body.document_path ?? "").includes("design.v2.yaml")) {
          state.mode = "design";
          return json(200, {
            ok: true,
            lesson_id: "fixture-design",
            source_kind: "design",
            design_sha256: "d".repeat(64),
            rebound_from_legacy: true,
            steps: 21,
            teach_blocks: 21
          });
        }
        return json(200, { ok: true, lesson_id: "unit2", source_kind: "document", legacy: true, steps: 21 });
      }
      if (url.pathname === "/agent/lesson/state") {
        return json(200, { ok: true });
      }
      if (url.pathname === "/agent/lesson/start" && req.method === "POST") {
        return json(200, {
          ok: true,
          session: { lesson_id: "music-creation-unit2", project_uuid: PROJECT_UUID, completed: false, steps: [] }
        });
      }
      return json(200, { ok: true, status: "ok" });
    });
  });
  return new Promise((resolvePromise, rejectPromise) => {
    server.once("error", rejectPromise);
    server.listen(MOCK_PORT, "127.0.0.1", () => {
      resolvePromise({
        state,
        close: () => new Promise((done) => server.close(() => done()))
      });
    });
  });
}

/* ------------------------------ vite dev ------------------------------ */

function startViteDev(mockPort) {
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
    child.stdout.on("data", (chunk) => {
      const text = chunk.toString();
      ansiFree += text.replace(/\x1B\[[0-9;]*m/g, "");
      logStream.write(`[vite] ${text}`);
      const match = ansiFree.match(/http:\/\/127\.0\.0\.1:(\d+)\//);
      if (match && !settled) {
        settled = true;
        clearTimeout(timer);
        resolvePromise({ url: `http://127.0.0.1:${match[1]}`, stop: killTree });
      }
    });
    child.stderr.on("data", (chunk) => logStream.write(`[vite:err] ${chunk.toString()}`));
    child.on("exit", (code) => {
      if (!settled) {
        settled = true;
        clearTimeout(timer);
        rejectPromise(new Error(`vite dev 提前退出 code=${code}`));
      }
    });
  });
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

/* ------------------------------ DOM helpers ------------------------------ */

async function assertVisible(page, selector, label, timeout = ASSERT_TIMEOUT_MS) {
  try {
    await page.locator(selector).first().waitFor({ timeout, state: "visible" });
  } catch (failure) {
    fail(`${label}：${selector} 不可见——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}`);
}

async function assertTextContains(page, selector, text, label) {
  try {
    await page.waitForFunction(
      ({ selector: sel, text: want }) => {
        const nodes = Array.from(document.querySelectorAll(sel));
        return nodes.some((node) => (node.textContent ?? "").includes(want));
      },
      { selector, text },
      { timeout: ASSERT_TIMEOUT_MS }
    );
  } catch (failure) {
    fail(`${label}：${selector} 文本未包含「${text}」——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}`);
}

/* ------------------------------ 旅程 ------------------------------ */

async function installFakeHost(page) {
  await page.addInitScript(
    ({ designFile, createdProject }) => {
      const listeners = new Set();
      const received = [];
      const dispatchToPage = (payload) => {
        for (const listener of Array.from(listeners)) {
          try {
            listener({ data: payload });
          } catch {
            // 假体不吞产品异常：监听器异常原样放行。
          }
        }
      };
      const webview = {
        postMessage: (message) => {
          received.push(message);
          if (!message || message.channel !== "ask_vit_launcher") return;
          if (message.type === "launcher_choose_file") {
            const requestId = typeof message.request_id === "string" ? message.request_id : "";
            // 设计源默认：宿主文件对话框选中的是 v3 设计源（旧格式路径仍可选，这里走默认）。
            window.setTimeout(() => {
              dispatchToPage({
                type: "vit_launcher_result",
                request_id: requestId,
                status: "picked",
                action: "choose_file",
                file_path: designFile,
                message: ""
              });
            }, 120);
            return;
          }
          if (message.type === "launcher_directive") {
            const requestId = typeof message.request_id === "string" ? message.request_id : "";
            const directive = message.directive && typeof message.directive === "object" ? message.directive : {};
            window.setTimeout(() => {
              dispatchToPage({
                type: "vit_launcher_result",
                request_id: requestId,
                status: "opened",
                action: typeof directive.action === "string" ? directive.action : "open_project",
                project_name: "lesson-design-created.vit",
                file_path: createdProject,
                message: ""
              });
            }, 200);
            window.setTimeout(() => {
              dispatchToPage({ type: "vit_surface", surface: "project" });
            }, 500);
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
    },
    { designFile: DESIGN_FILE, createdProject: CREATED_PROJECT }
  );
}

async function runJourney(page, viteUrl, mock) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));
  await installFakeHost(page);

  /* ===== A：设计源新建 → 绑定 → 面板开 ===== */
  log(`STEP A 打开启动台：${viteUrl}/app/?surface=launcher`);
  await page.goto(`${viteUrl}/app/?surface=launcher`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  await assertVisible(page, "[data-launcher-new-lesson]", "A1 启动台「新建乐局（设计源）」入口在场");
  const newLessonText = await page.locator("[data-launcher-new-lesson]").textContent();
  if (!(newLessonText ?? "").includes("设计源")) {
    fail(`A1 新建乐局按钮须显式标设计源，实际「${newLessonText}」`);
  }
  log("PASS-ASSERT A1 新建乐局按钮标设计源");

  await page.click("[data-launcher-new-lesson]");
  // choose_file 请求带 purpose（宿主收到）+ 启动台 choosing 态。
  await page.waitForFunction(
    () => (window.__vitHostBridge?.received ?? []).some((message) => message?.type === "launcher_choose_file"),
    undefined,
    { timeout: BRIDGE_TIMEOUT_MS }
  );
  const chooseFile = await page.evaluate(
    () => (window.__vitHostBridge.received ?? []).find((message) => message?.type === "launcher_choose_file") ?? null
  );
  if (chooseFile?.purpose !== "lesson_document") {
    fail(`A2 choose_file 须带 purpose=lesson_document，实际 ${JSON.stringify(chooseFile)}`);
  }
  log("PASS-ASSERT A2 choose_file 请求 purpose=lesson_document");

  // 宿主回 picked 设计源 → create 调用（请求账断言 document_path=design.v2.yaml）。
  await page.waitForFunction(
    () => {
      const node = document.querySelector("[data-launcher-lesson-create-state]");
      return node?.getAttribute("data-launcher-lesson-create-state") === "created";
    },
    undefined,
    { timeout: BRIDGE_TIMEOUT_MS }
  );
  if (mock.state.createCalls.length !== 1) {
    fail(`A3 create 端点应调用 1 次，实际 ${mock.state.createCalls.length}`);
  }
  if (!String(mock.state.createCalls[0]?.document_path ?? "").includes("design.v2.yaml")) {
    fail(`A3 create 须绑设计源路径，实际 ${JSON.stringify(mock.state.createCalls[0])}`);
  }
  await assertTextContains(page, "[data-launcher-lesson-create-state]", "设计源", "A3 新建乐局回执文案标设计源");
  await assertTextContains(page, "[data-launcher-lesson-create-state]", "正在进入", "A3 新建乐局进入工程链");

  // 宿主 surface=project → 工程面 gate 查 status（design 绑定）→ 面板开。
  await assertVisible(page, '[data-project-root][data-project-state="ready"]', "A4 工程态 ready", BRIDGE_TIMEOUT_MS);
  await assertVisible(page, "[data-lesson-surface='conversation']", "A5 乐局面板 gate 开（对话面挂载）", BRIDGE_TIMEOUT_MS);
  await assertVisible(page, "[data-lesson-conversation]", "A5 课程对话面在 DOM", BRIDGE_TIMEOUT_MS);
  if (await page.locator("[data-lesson-document-gate]").count()) {
    fail("A5 gate 应消失（design 绑定 hash 匹配）");
  }
  log("PASS-ASSERT A5 设计源绑定后面板开（gate 消失）");

  /* ===== B：旧 binding → 提示 + 重绑动作 → 面板开 ===== */
  const modeResp = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/mode`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ mode: "legacy" })
  });
  if (!modeResp.ok) fail(`B0 切 mock 旧绑定态失败 HTTP ${modeResp.status}`);
  log("STEP B 切 mock 为旧绑定工程，打开工程面验证重绑提示");
  await page.goto(`${viteUrl}/app/?surface=project`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" });
  // 修订口径：旧格式绑定 document_sha256 匹配 → gate 开 + advisory（不挡面板）。
  await assertVisible(page, "[data-lesson-surface='conversation']", "B1 旧绑定面板可用（gate 开）", BRIDGE_TIMEOUT_MS);
  await assertVisible(page, "[data-lesson-legacy-advisory]", "B1 旧格式 advisory 提示在场", BRIDGE_TIMEOUT_MS);
  await assertTextContains(
    page,
    "[data-lesson-legacy-advisory-text]",
    "建议显式重绑到设计源",
    "B1 advisory 文案（建议重绑设计源）"
  );
  await assertTextContains(page, "[data-lesson-document-rebind]", "重新绑定到设计源", "B1 显式重绑动作在场");
  if (await page.locator("[data-lesson-document-gate]").count()) {
    fail("B1 旧格式绑定不得关 gate（面板须可用）");
  }
  if (mock.state.loadCalls.length !== 0) {
    fail("B1 旧绑定不得自动重绑（未点击前 load 端点零调用）");
  }
  log("PASS-ASSERT B1 旧绑定面板开 + advisory + 未自动重绑");

  await page.click("[data-lesson-document-rebind]");
  // 宿主回 picked 设计源 → load 端点调用 → advisory 清空、面板保持可用。
  await page.waitForFunction(
    () => document.querySelector("[data-lesson-legacy-advisory]") === null,
    undefined,
    { timeout: BRIDGE_TIMEOUT_MS }
  );
  if (mock.state.loadCalls.length !== 1) {
    fail(`B2 重绑动作应调用 load 端点 1 次，实际 ${mock.state.loadCalls.length}`);
  }
  if (!String(mock.state.loadCalls[0]?.document_path ?? "").includes("design.v2.yaml")) {
    fail(`B2 重绑须加载设计源，实际 ${JSON.stringify(mock.state.loadCalls[0])}`);
  }
  await assertVisible(page, "[data-lesson-surface='conversation']", "B2 重绑后面板保持可用", BRIDGE_TIMEOUT_MS);
  await assertVisible(page, "[data-lesson-conversation]", "B2 重绑后课程对话面挂载", BRIDGE_TIMEOUT_MS);
  if (mock.state.mode !== "design") {
    fail("B2 重绑后 mock 绑定态应切 design");
  }
  log("PASS-ASSERT B2 重绑动作 → advisory 清空 → 面板保持可用");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* ------------------------------ 编排 ------------------------------ */

async function main() {
  log(`=== 609-F 入口/绑定切设计源·浏览器级 e2e ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);
  const mock = await startMockAgent();
  log(`mock agent ready on 127.0.0.1:${MOCK_PORT}`);
  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const { consoleErrors } = await runJourney(page, vite.url, mock);
    const shotPath = resolve(ARTIFACT_DIR, "lesson-entry-design-binding-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ createCalls: mock.state.createCalls, loadCalls: mock.state.loadCalls, requests: mock.state.requests }, null, 2)
    );
    writeFileSync(
      resolve(ARTIFACT_DIR, "host-bridge-ledger.json"),
      JSON.stringify(await page.evaluate(() => window.__vitHostBridge?.received ?? []), null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log("RESULT PASS（A 设计源新建→绑定→面板开；B 旧 binding→提示→重绑→面板开）");
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    if (browser) {
      try {
        const pages = browser.contexts()[0]?.pages() ?? [];
        if (pages[0]) await pages[0].screenshot({ path: resolve(ARTIFACT_DIR, "failure.png"), fullPage: true }).catch(() => {});
      } catch {
        // 截图尽力而为。
      }
    }
    writeFileSync(
      resolve(ARTIFACT_DIR, "mock-requests.json"),
      JSON.stringify({ createCalls: mock.state.createCalls, loadCalls: mock.state.loadCalls, requests: mock.state.requests }, null, 2)
    );
  } finally {
    if (browser) await browser.close().catch(() => {});
    await vite.stop().catch(() => {});
    await mock.close().catch(() => {});
    logStream.end();
  }
  process.exit(exitCode);
}

await main();
