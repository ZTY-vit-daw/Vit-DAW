/*
 * 520 LESSON-PANEL-1（E-1 骨架腿）：课程面板浏览器级 DOM 旅程烟测。
 * 编排同 tutor-journey（445 先例）：mock agent（7878，scenario="lesson-journey"，
 * 有状态脚本面见 lessonMockScript.mjs）+ vite dev（VITE_AGENT_PROXY→mock）+
 * Playwright chromium headless；断言=DOM locator（data-lesson-* 面，契约 §7）。
 *
 * 章节覆盖（契约 §7 场景 → 本脚本章节）：
 *   1 L-Q-FULL（Q 全流程：入口→E13/E1/E2→opening→teach→出题→答对→推进）
 *   2 L-Q-WRONG-CHAIN（点选题答错链：hint→highlight+emphasis→等价题→passed_after_hint）
 *   3 L-PRACTICE-TWOSTEP + L-SOFT-CONTINUE（两步作答：retry 条件白话+快照 toast+软条件
 *     继续可用→phase_advanced→pitch→node_done→快照回看谱面）
 *   4 L-S19-PREFERENCE 偏好禁用态（518/W-5 缝未接：按钮禁用+不假装可听）
 *   5 L-S20-CLOSING + 摘要（命名→E9→摘要行表）
 *   6 L-CONFIRM（治理确认卡：runtime/status 注入→批准→interaction/respond 请求账）
 *   7 L-RESTORE（恢复：resumed 徽标+提示复显 E5）
 *   8 L-ISOLATION（隔离：exists=false 空视图新课路径）
 *   9 L-Q-SCORE（526 契约 §7 #3：choice_score 并排 ScoreCardView 答错链一轮 +
 *     score_click 点选 toggle→多点一错→修正提交全对；click_ordinals 请求体断言）
 *   10 L-Q6-FAIL（526 契约 §7 #4：等价题也错→failed→讲解谱面在场→下一知识点；
 *     StepNav done+failed 徽标+redo 钮）
 *   11 L-S12-LISTEN-ONLY（526 契约 §7 #11 listen_only 腿单列：只讲步继续链）
 *   12 L-S19-VERSIONS（527 契约 §9 八步：生成钮→注入失败如实披露→重试就绪→
 *      play_material 请求账→E8 偏好落记录→重进幂等零 prepare）
 *   13 stale 披露 + 空源负例（527 契约 §9 步骤 7/8：source_fresh=false 需重渲
 *      披露；versions_source_empty 白话横幅+偏好禁用）
 * （closing 腿已由章节 5 覆盖：命名→E9→摘要行表——§7 #11 顺手并入认定成立。）
 * 530：章节 9 s3 teach 相位增材料卡断言——E2 teach 瘦身载荷（materials 切片，
 * 答案面零到达 P5 负例）+ 只读谱面 + MaterialAudition 可听 mock 两态
 * （audio_file_path 在场=play/stop 收敛；缺席=「试听未就绪」如实披露）。
 *
 * 531 E2E-LESSONJOURNEY-STABILITY-1（装置加固，断言内容零改动）：
 *   R1 旅程前预热加载——吸收 vite Re-optimizing（deps 缓存 hash 失配）完成时的
 *      full page reload（531 探针实证 reload-events=1；11-25 失败 run 同型痕迹）；
 *   R2 forceClick 先等目标 :not([disabled]) 可点——disabled={busy} 窗口内
 *      force click 被浏览器丢弃（disabled button 不派发 click），状态机停住；
 *   R3 点选靶/并排卡计数断言改收敛等待（waitCount）——锚点由渲染 effect 在容器
 *      挂载后产出，立即 count() 在负载下读 0（531 冷启首跑现场复现）。
 *   期望值、选择器、fail 语义零改动；mock 剧本零改动。
 *
 * 574 E2E-JOURNEY-SNAPSHOT-TIMING-1（确定性等待，断言零弱化）：
 *   章节 3「进入成曲步」后立刻点 header 快照 toggle 存在步切换提交竞态——若
 *   enter_step(s19) 回执的 React 提交落在 toggle 点击的 mousedown/mouseup 之间，
 *   页面高度收缩 + 滚动 clamp 使 toggle 在视口内位移（受控实验实测 124px），
 *   mouseup 落到别处，click 被派发到公共祖先，toggle onClick 静默丢失（浏览器
 *   记到点击但 mock 无 snapshots 请求、面板永不打开→60s 超时；11-29/11-30 两次
 *   历史失败同型）。修法：先等步切换可观察终态（StepNav s19=active +
 *   final_versions/brief），点后再断言 toggle 开态（快照面板容器在场）→ 列表。
 *   无超时加长、无重试；mock 剧本与既有断言零改动。
 *
 * 已知伪象绕开（445 先例）：force click / form.requestSubmit（本旅程用 force click）。
 * 门槛：exit 0=PASS；工件写 E2E_ARTIFACT_DIR（缺省
 * coord/runs/E2E-WEBUI-SKELETON-1/run_<时间戳>/，每次运行新目录，运行工件不进 git）。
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
const ASSERT_TIMEOUT_MS = 60_000;

mkdirSync(ARTIFACT_DIR, { recursive: true });
const logStream = createWriteStream(resolve(ARTIFACT_DIR, "lesson-journey.log"), { flags: "a" });
function log(line) {
  const stamped = `[${new Date().toISOString()}] ${line}`;
  logStream.write(`${stamped}\n`);
  console.log(stamped);
}

const mockRequestLog = [];

function fail(message) {
  throw new Error(`ASSERT ${message}`);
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

/* ------------------- 旅程断言助手（data-lesson-* 面） ------------------- */

async function waitSel(page, selector, label) {
  try {
    await page.waitForSelector(selector, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  } catch (failure) {
    fail(`${label}：等待 ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ASSERT ${label}：${selector}`);
}

/**
 * 531 加固 R3：计数断言收敛等待。点选靶/并排谱面卡的锚点由渲染 effect 在容器
 * 挂载后才产出（questions.tsx：anchors 在 useEffect 内 renderScoreInto 完成后
 * setAnchors 才有值）——容器面先到、按钮后到。立即 locator.count() 读数在高
 * 负载下读到 0（531 手动冷启首跑现场：waitSel(score_click) 通过后 1ms 内
 * count()=0 判 FAIL）。本助手轮询到计数收敛为期望值；超时仍按实际值 fail。
 * 期望值与失败语义零改动（不弱化断言）。
 */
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

async function forceClick(page, selector, label) {
  try {
    // 531 加固 R2：先等目标可点（visible 且无 disabled 属性）再 force click。
    // 取证 531（11-25 章节1/章节3 失败现场）：按钮 disabled={!identityReady || busy}
    // / disabled={busy} 的窗口内，click({ force: true }) 跳过 actionability（含
    // enabled 检查），浏览器对 disabled button 不派发 click——点击丢失、状态机
    // 停住、后续断言 60s 超时（mock 无对应请求、仅剩 runtime/status 轮询）。
    // 语义不变：旅程期望态下按钮本应可点；若永久 disabled 仍按原超时 fail 上报。
    await page.waitForSelector(`${selector}:not([disabled])`, { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
    await page.locator(selector).first().click({ force: true });
  } catch (failure) {
    fail(`${label}：force click ${selector} 失败——${failure instanceof Error ? failure.message : failure}`);
  }
  log(`PASS-ACT ${label}：点击 ${selector}`);
}

/** 章节切换：mock reset + 页面重载（React 状态清零；mock 服务端状态持久）。 */
async function startChapter(page, viteUrl, chapter, label) {
  const response = await fetch(`http://127.0.0.1:${MOCK_PORT}/__e2e/lesson/reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ chapter })
  });
  if (!response.ok) fail(`${label}：mock reset 失败 HTTP ${response.status}`);
  await page.goto(`${viteUrl}/app/?surface=project&lessonSurface=panel`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" }); // 534-D6B S3：本旅程断言旧面板锚——显式钉 panel（缺省已改对话面）
  await waitSel(page, "[data-lesson-panel]", `${label} 面板在场`);
  log(`CHAPTER ${label}（reset=${chapter}）`);
}

async function enterLesson(page, label) {
  await forceClick(page, "[data-lesson-enter]", `${label} 进入课程`);
  await waitSel(page, "[data-lesson-panel][data-lesson-phase='ready']", `${label} 面板就绪`);
}

/* ------------------------------- 旅程主体 ------------------------------- */

async function runJourney(page, viteUrl) {
  const consoleErrors = [];
  const pageErrors = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });
  page.on("pageerror", (error) => pageErrors.push(String(error)));

  // ── 章节 1：L-Q-FULL（Q 全流程） ──
  await startChapter(page, viteUrl, "full", "章节1 Q全流程");
  await waitSel(page, "[data-lesson-entry-ready='true']", "入口身份就绪");
  const entryNote = await page.locator("[data-lesson-entry-note]").textContent();
  if (!entryNote.includes("四条轨")) fail("入口未提示会加四条轨（§5-7）");
  log("PASS-ASSERT 入口加轨提示在卷");
  const enterCall = page.waitForRequest((request) => request.url().includes("/agent/lesson/state"), { timeout: ASSERT_TIMEOUT_MS });
  await forceClick(page, "[data-lesson-enter]", "章节1 进入课程");
  await enterCall;
  await waitSel(page, "[data-lesson-panel][data-lesson-phase='ready']", "章节1 面板就绪");
  await waitSel(page, "[data-lesson-preset-notice]", "章节1 加轨状态行");
  await waitSel(page, "[data-lesson-step-kind='opening']", "章节1 opening 形态");
  await forceClick(page, "[data-lesson-step-kind='opening'] [data-lesson-continue]", "章节1 opening 继续");
  await waitSel(page, "[data-lesson-step-kind='knowledge'][data-lesson-step-phase='teach']", "章节1 knowledge teach 形态");
  await forceClick(page, "[data-lesson-step-kind='knowledge'] [data-lesson-continue]", "章节1 teach 继续出题");
  await waitSel(page, "[data-lesson-question-type='choice_listen']", "章节1 choice_listen 出题");
  await waitSel(page, "[data-lesson-option='B']", "章节1 选项 B 在场");
  // P5 面板侧断言：答案不进 DOM（选项文本合法在场，答案披露文案不在）。
  const bodyText = await page.locator("[data-lesson-panel]").textContent();
  if (bodyText.includes("正确答案") || bodyText.includes("答案：")) fail("P5 面板侧：答案披露文案出现在 DOM");
  log("PASS-ASSERT P5 面板侧答案不进 DOM");
  await forceClick(page, "[data-lesson-option='B']", "章节1 选 B");
  await forceClick(page, "[data-lesson-submit-answer]", "章节1 提交");
  await waitSel(page, "[data-lesson-result='correct']", "章节1 答对徽标");
  await forceClick(page, "[data-lesson-next-step]", "章节1 进入下一知识点");

  // ── 章节 2：L-Q-WRONG-CHAIN（点选题答错链） ──
  await waitSel(page, "[data-lesson-step-phase='teach']", "章节2 s2 teach");
  await forceClick(page, "[data-lesson-step-kind='knowledge'] [data-lesson-continue]", "章节2 teach 继续出题");
  await waitSel(page, "[data-lesson-question-type='score_click']", "章节2 score_click 出题");
  await waitSel(page, "[data-lesson-score-click-surface]", "章节2 点选谱面在场");
  await waitCount(page, "[data-lesson-score-click-target]", 5, "章节2 点选靶");
  log(`PASS-ASSERT 章节2 点选靶 5 个（1 基序号面）`);
  // 错答：点 2、4（mock 期望 {1,3}）
  await forceClick(page, "[data-lesson-score-click-target='2']", "章节2 点第 2 音");
  await forceClick(page, "[data-lesson-score-click-target='4']", "章节2 点第 4 音");
  const countText = await page.locator("[data-lesson-click-set-count]").getAttribute("data-lesson-click-set-count");
  if (countText !== "2") fail(`章节2 已点计数期望 2，实际 ${countText}`);
  log("PASS-ASSERT 章节2 已点计数=2");
  await forceClick(page, "[data-lesson-submit-answer]", "章节2 一错提交");
  await waitSel(page, "[data-lesson-hint]", "章节2 Q4 提示卡");
  await forceClick(page, "[data-lesson-submit-answer]", "章节2 二错提交");
  await waitSel(page, "[data-lesson-question-type='choice_listen']", "章节2 等价题切换（choice_listen）");
  // Q5「高亮并讲解」：讲解谱面卡在场，508 emphasis 通道命中 2 音（ordinals=[1,3]）。
  await waitSel(page, "[data-lesson-highlight-card]", "章节2 讲解高亮卡在场");
  await waitSel(page, "[data-lesson-highlight-card] [data-score-emphasis-count='2']", "章节2 emphasis 锚点数=2");
  await forceClick(page, "[data-lesson-option='A']", "章节2 等价题选 A");
  await forceClick(page, "[data-lesson-submit-answer]", "章节2 等价题提交");
  await waitSel(page, "[data-lesson-result='passed_after_hint']", "章节2 提示后通过徽标");
  await forceClick(page, "[data-lesson-next-step]", "章节2 进入实践一");

  // ── 章节 3：L-PRACTICE-TWOSTEP + L-SOFT-CONTINUE ──
  await waitSel(page, "[data-lesson-step-kind='practice1_form'][data-lesson-step-phase='brief']", "章节3 practice brief");
  await forceClick(page, "[data-lesson-step-kind='practice1_form'] [data-lesson-continue]", "章节3 开始作答");
  await waitSel(page, "[data-lesson-practice-editor-present='true']", "章节3 编辑器区在场");
  await waitSel(page, "[data-lesson-editor-placeholder]", "章节3 无 clip 占位（fail-honest）");
  await forceClick(page, "[data-lesson-submit-practice='rhythm']", "章节3 节奏步提交");
  await waitSel(page, "[data-lesson-conditions]", "章节3 硬条件白话区");
  const failLine = await page.locator("[data-lesson-condition-pass='false']").first().textContent();
  if (!failLine.includes("7.5")) fail(`章节3 条件白话应含事实 7.5，实际「${failLine}」`);
  log("PASS-ASSERT 章节3 条件白话含事实");
  await waitSel(page, "[data-lesson-snapshot-toast='1']", "章节3 快照 toast（提交即存）");
  await waitSel(page, "[data-lesson-soft-review-status='pending']", "章节3 软条件评议排队");
  // A7：软条件不拦人——「保留观点」可用并落记录。
  await forceClick(page, "[data-lesson-continue-keep-opinion]", "章节3 保留观点");
  await waitSel(page, "[data-lesson-soft-review-status='recorded']", "章节3 软条件选择已记录");
  await forceClick(page, "[data-lesson-submit-practice='rhythm']", "章节3 节奏步再提交");
  // 相位推进以权威刷新呈现（面板不保留本地横幅——服务端是进度唯一权威）：
  // 直接断言 StepView 相位到位（rhythm→pitch）。
  await waitSel(page, "[data-lesson-step-phase='pitch']", "章节3 pitch 相位（权威刷新后）");
  await forceClick(page, "[data-lesson-submit-practice='pitch']", "章节3 音高步提交");
  await waitSel(page, "[data-lesson-result='passed']", "章节3 node_done 通过");
  await forceClick(page, "[data-lesson-next-step]", "章节3 进入成曲步");
  // 快照回看（E10/E11→谱面）
  //
  // 574 E2E-JOURNEY-SNAPSHOT-TIMING-1 根因与确定性等待：
  // 历史两次失败（11-29 18785 首跑、11-30 18795 门禁并行负载）同型——点 next-step
  // 后立刻 force click header「快照回看」toggle，浏览器记到点击（脚本 PASS-ACT 在卷），
  // 但 mock 无 /agent/lesson/snapshots 请求、快照面板不出现、等 snap-3 60s 超时。
  // 取证（574 run，mousedown→等提交→mouseup 的受控实验）：点 next-step 触发
  // enter_step(s19)；若该回执的 React 提交恰好落在 toggle 点击的 mousedown 与
  // mouseup 之间，步切换会让页面内容高度收缩、滚动位置被 clamp，toggle 在视口内
  // 位移（实测 y=342→466，124px）——mouseup 落到别处，浏览器把 click 派发到
  // mousedown/mouseup 的公共祖先，toggle 的 React onClick 静默丢失（disabled/遮挡
  // 均不成立；toggle 全程可点）。故先等步切换的可观察终态（StepNav s19=active 且
  // 舞台进 final_versions/brief——进入提交已渲染、布局稳定，点击时无在飞位移源），
  // 再点 toggle；点后先断言 toggle 开态（快照面板容器在场）再等列表。不加长超时、
  // 不重试、不改 mock 剧本、不弱化既有断言（snap-3 可见断言原样保留）。
  await waitSel(page, "[data-lesson-step-item='s19_versions'][data-lesson-step-state='active']", "章节3 成曲步 StepNav 终态（步切换完成）");
  await waitSel(page, "[data-lesson-step-kind='final_versions'][data-lesson-step-phase='brief']", "章节3 成曲步 brief 相位终态（步切换完成）");
  await forceClick(page, "[data-lesson-snapshots-toggle]", "章节3 打开快照回看");
  await waitSel(page, "[data-lesson-snapshots]", "章节3 快照回看面板展开（toggle 开态）");
  await waitSel(page, "[data-lesson-snapshot-item='snap-3']", "章节3 快照列表（3 份）");
  await forceClick(page, "[data-lesson-snapshot-open='snap-3']", "章节3 打开第 3 份快照");
  await waitSel(page, "[data-lesson-snapshot-svg] svg", "章节3 快照谱面 SVG");
  await forceClick(page, "[data-lesson-snapshots-toggle]", "章节3 收起快照回看");

  // ── 章节 4：S19 单版 YuE2（未生成态；无 A/B/偏好） ──
  await waitSel(page, "[data-lesson-step-kind='final_versions'][data-lesson-step-phase='brief']", "章节4 final brief");
  await forceClick(page, "[data-lesson-step-kind='final_versions'] [data-lesson-continue]", "章节4 进入生成");
  await waitSel(page, "[data-lesson-versions]", "章节4 成曲单版卡");
  await waitSel(page, "[data-lesson-versions-generate]", "章节4 生成钮在场（未生成态）");
  if ((await page.locator("[data-lesson-preference]").count()) !== 0) fail("章节4 不应出现偏好控件（S19 单版）");
  if ((await page.locator("[data-lesson-version='a']").count()) !== 0) fail("章节4 不应出现版本 A 槽位");
  if ((await page.locator("[data-lesson-version='b']").count()) !== 0) fail("章节4 不应出现版本 B 槽位");
  await waitSel(page, "[data-lesson-versions-note]", "章节4 未生成文案");
  log("PASS-ASSERT 章节4 S19 单版生成入口（无 A/B/偏好）");

  // ── 章节 5：L-S20-CLOSING + 摘要 ──
  await startChapter(page, viteUrl, "closing", "章节5 收局");
  await enterLesson(page, "章节5");
  await waitSel(page, "[data-lesson-step-kind='closing']", "章节5 closing 形态");
  await page.fill("[data-lesson-project-name]", "我的第一支旋律");
  await forceClick(page, "[data-lesson-close]", "章节5 保存并结课");
  await waitSel(page, "[data-lesson-saved]", "章节5 保存徽标");
  await waitSel(page, "[data-lesson-summary-row='s1']", "章节5 摘要行 s1");
  const row1 = await page.locator("[data-lesson-summary-row='s1']").getAttribute("data-lesson-summary-result");
  if (row1 !== "correct") fail(`章节5 摘要行 s1 结果期望 correct，实际 ${row1}`);
  log("PASS-ASSERT 章节5 摘要行与记录一致（A11）");

  // ── 章节 6：L-CONFIRM（治理确认卡） ──
  await startChapter(page, viteUrl, "confirm", "章节6 确认卡");
  await enterLesson(page, "章节6");
  await waitSel(page, "[data-lesson-confirm-card]", "章节6 RiskConfirm 卡渲染");
  const respondPromise = page.waitForRequest(
    (request) => request.url().includes("/agent/interaction/respond") && request.method() === "POST",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await forceClick(page, "[data-lesson-confirm-approve]", "章节6 批准");
  const respondRequest = await respondPromise;
  const postData = respondRequest.postDataJSON?.() ?? {};
  if (postData.interaction_id !== "lesson-risk-1" || postData.decision !== "approve") {
    fail(`章节6 respond 请求体不符：${JSON.stringify(postData)}`);
  }
  log("PASS-ASSERT 章节6 interaction/respond 请求账（interaction_id+decision=approve）");
  // 权威撤卡：mock 清 pendingInteraction → 轮询后卡消失。
  await page.waitForSelector("[data-lesson-confirm-card]", { state: "detached", timeout: ASSERT_TIMEOUT_MS });
  log("PASS-ASSERT 章节6 批准后卡消失（interaction.resolved 面等价）");

  // ── 章节 7：L-RESTORE（恢复 A12） ──
  await startChapter(page, viteUrl, "restore", "章节7 恢复");
  await enterLesson(page, "章节7");
  await waitSel(page, "[data-lesson-panel][data-lesson-resumed='true']", "章节7 恢复徽标");
  await waitSel(page, "[data-lesson-resumed-badge]", "章节7 已恢复徽标");
  await waitSel(page, "[data-lesson-question-type='choice_listen']", "章节7 恢复到 s1 main 出题态");
  await waitSel(page, "[data-lesson-hint]", "章节7 提示复显（E5，attempt>=1）");

  // ── 章节 8：L-ISOLATION（隔离 A13） ──
  await startChapter(page, viteUrl, "empty", "章节8 隔离");
  await enterLesson(page, "章节8");
  await waitSel(page, "[data-lesson-panel][data-lesson-resumed='false']", "章节8 新课路径（非恢复）");
  const stateRequestSeen = mockRequestLog.some((entry) => entry.includes("/agent/lesson/state"));
  if (!stateRequestSeen) fail("章节8 请求账未见 /agent/lesson/state（E13 恢复读应在场）");
  log("PASS-ASSERT 章节8 E13 exists=false → 新课序列");

  // ── 章节 9：L-Q-SCORE（526 契约 §7 #3：choice_score 并排谱面 + score_click 修正链；
  //    530：s3 teach 相位材料卡——可读谱面 + 可听 mock 两态 + 答案面负例） ──
  await startChapter(page, viteUrl, "score", "章节9 L-Q-SCORE");
  await enterLesson(page, "章节9");
  await waitSel(page, "[data-lesson-step-kind='knowledge'][data-lesson-step-phase='teach']", "章节9 s3 teach 形态");
  // 530 teach 材料卡（E2 teach 瘦身载荷）：甲（mat_step_a）有 audio_file_path=
  // 试听位在场可播放；乙（mat_skip_b）无映射=「试听未就绪」如实披露。
  await waitSel(page, "[data-lesson-teach-materials]", "章节9 teach 材料卡区在场");
  await waitSel(page, "[data-lesson-teach-material='mat_step_a'][data-lesson-teach-audition-ready='true']", "章节9 甲材料试听就绪态");
  await waitSel(page, "[data-lesson-teach-material='mat_step_a'] [data-lesson-score-card='mat_step_a'] svg", "章节9 甲材料只读谱面 SVG（可读）");
  await waitSel(page, "[data-lesson-teach-material='mat_skip_b'][data-lesson-teach-audition-ready='false']", "章节9 乙材料试听缺席态");
  await waitSel(page, "[data-lesson-teach-audition-missing='mat_skip_b']", "章节9 乙材料「试听未就绪」如实披露");
  const teachOptionCount = await page.locator("[data-lesson-teach] [data-lesson-option]").count();
  if (teachOptionCount !== 0) fail(`章节9 teach 材料卡不得出现选项面（P5 负例），实际 ${teachOptionCount}`);
  const teachSubmitCount = await page.locator("[data-lesson-teach] [data-lesson-submit-answer]").count();
  if (teachSubmitCount !== 0) fail(`章节9 teach 材料卡不得出现提交面（P5 负例），实际 ${teachSubmitCount}`);
  log("PASS-ASSERT 章节9 teach 材料卡答案面零到达（P5 负例）");
  // 可听 mock 两态之「可听」：甲材料 play → 内核面 playing → 显式 stop → stopped。
  const teachPlayRoot = page.locator("[data-lesson-teach-material='mat_step_a'] [data-material-audition]").first();
  await teachPlayRoot.waitFor({ timeout: ASSERT_TIMEOUT_MS, state: "visible" });
  await teachPlayRoot.locator("[data-material-audition-play-toggle]").click({ force: true });
  await waitSel(page, "[data-lesson-teach-material='mat_step_a'] [data-material-audition-state='playing']", "章节9 teach 试听播放态（audition play_material 面通）");
  await teachPlayRoot.locator("[data-material-audition-stop-toggle]").click({ force: true });
  await waitSel(page, "[data-lesson-teach-material='mat_step_a'] [data-material-audition-state='stopped']", "章节9 teach 试听停止态（显式停止收敛）");
  await forceClick(page, "[data-lesson-step-kind='knowledge'] [data-lesson-continue]", "章节9 s3 teach 继续出题");
  await waitSel(page, "[data-lesson-question-type='choice_score']", "章节9 choice_score 出题");
  await waitSel(page, "[data-lesson-material-scores] [data-lesson-score-card='mat_step_a']", "章节9 甲谱面卡在场");
  await waitSel(page, "[data-lesson-material-scores] [data-lesson-score-card='mat_skip_b']", "章节9 乙谱面卡在场");
  await waitCount(page, "[data-lesson-material-scores] [data-lesson-score-card]", 2, "章节9 并排谱面卡");
  log("PASS-ASSERT 章节9 choice_score 并排 ScoreCardView×2");
  // 答错链一轮：选 A（错）→ 提示 → 改选 B → 全对。
  await forceClick(page, "[data-lesson-option='A']", "章节9 选 A（一错）");
  await forceClick(page, "[data-lesson-submit-answer]", "章节9 一错提交");
  await waitSel(page, "[data-lesson-hint]", "章节9 提示卡（答错链一轮）");
  await forceClick(page, "[data-lesson-option='B']", "章节9 改选 B");
  await forceClick(page, "[data-lesson-submit-answer]", "章节9 再提交");
  await waitSel(page, "[data-lesson-result='correct']", "章节9 s3 答对徽标");
  await forceClick(page, "[data-lesson-next-step]", "章节9 进入 s4");
  await waitSel(page, "[data-lesson-step-kind='knowledge'][data-lesson-step-phase='teach']", "章节9 s4 teach 形态");
  await forceClick(page, "[data-lesson-step-kind='knowledge'] [data-lesson-continue]", "章节9 s4 teach 继续出题");
  await waitSel(page, "[data-lesson-question-type='score_click']", "章节9 score_click 出题");
  await waitCount(page, "[data-lesson-score-click-target]", 5, "章节9 点选靶");
  log("PASS-ASSERT 章节9 点选靶 5 个（序号断言面）");
  // 多点一错：点 2、4、5（mock 期望 {2,4}）→ 提交（请求体断言）→ 提示。
  await forceClick(page, "[data-lesson-score-click-target='2']", "章节9 点第 2 音");
  await forceClick(page, "[data-lesson-score-click-target='4']", "章节9 点第 4 音");
  await forceClick(page, "[data-lesson-score-click-target='5']", "章节9 多点第 5 音");
  const overSubmitPromise = page.waitForRequest((request) => request.url().includes("/agent/lesson/submit_answer") && request.method() === "POST", { timeout: ASSERT_TIMEOUT_MS });
  await forceClick(page, "[data-lesson-submit-answer]", "章节9 多点提交");
  const overBody = (await (await overSubmitPromise)).postDataJSON();
  if (JSON.stringify(overBody?.click_ordinals) !== JSON.stringify([2, 4, 5])) {
    fail(`章节9 多点提交请求体 click_ordinals 期望 [2,4,5]，实际 ${JSON.stringify(overBody)}`);
  }
  log("PASS-ASSERT 章节9 多点提交请求体 click_ordinals=[2,4,5]=已点集合（请求账）");
  await waitSel(page, "[data-lesson-hint]", "章节9 一错提示卡");
  // 修正：撤点第 5 音（toggle off）→ 提交全对（请求体再次断言）。
  await forceClick(page, "[data-lesson-score-click-target='5']", "章节9 撤点第 5 音（toggle off）");
  const fixSubmitPromise = page.waitForRequest((request) => request.url().includes("/agent/lesson/submit_answer") && request.method() === "POST", { timeout: ASSERT_TIMEOUT_MS });
  await forceClick(page, "[data-lesson-submit-answer]", "章节9 修正后提交");
  const fixBody = (await (await fixSubmitPromise)).postDataJSON();
  if (JSON.stringify(fixBody?.click_ordinals) !== JSON.stringify([2, 4])) {
    fail(`章节9 修正提交请求体 click_ordinals 期望 [2,4]，实际 ${JSON.stringify(fixBody)}`);
  }
  log("PASS-ASSERT 章节9 修正提交请求体 click_ordinals=[2,4]=已点集合（请求账）");
  await waitSel(page, "[data-lesson-result='correct']", "章节9 s4 修正提交全对");

  // ── 章节 10：L-Q6-FAIL（526 契约 §7 #4：等价题也错 → failed → 讲解在场 → 下一步） ──
  await startChapter(page, viteUrl, "q6fail", "章节10 L-Q6-FAIL");
  await enterLesson(page, "章节10");
  await waitSel(page, "[data-lesson-question-type='score_click']", "章节10 s2 main 出题（score_click）");
  await forceClick(page, "[data-lesson-score-click-target='2']", "章节10 一错：点第 2 音");
  await forceClick(page, "[data-lesson-submit-answer]", "章节10 一错提交");
  await waitSel(page, "[data-lesson-hint]", "章节10 一错提示");
  await forceClick(page, "[data-lesson-submit-answer]", "章节10 二错提交（同集合）");
  await waitSel(page, "[data-lesson-question-type='choice_listen']", "章节10 等价题切换");
  await waitSel(page, "[data-lesson-highlight-card]", "章节10 讲解谱面卡在场（highlight 回执）");
  await forceClick(page, "[data-lesson-option='B']", "章节10 等价题选 B（再错）");
  await forceClick(page, "[data-lesson-submit-answer]", "章节10 等价题提交（failed）");
  await waitSel(page, "[data-lesson-result='failed']", "章节10 未过徽标（Q6）");
  await waitSel(page, "[data-lesson-highlight-card]", "章节10 failed 后讲解谱面仍在场（Q6 讲解呈现）");
  const s2nav = page.locator("[data-lesson-step-item='s2']");
  const s2state = await s2nav.getAttribute("data-lesson-step-state");
  if (s2state !== "done") fail(`章节10 StepNav s2 三态期望 done，实际 ${s2state}`);
  const s2result = await s2nav.getAttribute("data-lesson-step-result");
  if (s2result !== "failed") fail(`章节10 StepNav s2 结果徽标期望 failed，实际 ${s2result}`);
  log("PASS-ASSERT 章节10 StepNav s2 done+failed 徽标（回执 record 同步）");
  await waitSel(page, "[data-lesson-redo='s2']", "章节10 redo 钮在场");
  await forceClick(page, "[data-lesson-next-step]", "章节10 进入下一知识点");

  // ── 章节 11：L-S12-LISTEN-ONLY（526 契约 §7 #11 listen_only 腿单列） ──
  await startChapter(page, viteUrl, "listenonly", "章节11 listen_only");
  await enterLesson(page, "章节11");
  await waitSel(page, "[data-lesson-step-kind='listen_only']", "章节11 listen_only 形态");
  await forceClick(page, "[data-lesson-step-kind='listen_only'] [data-lesson-continue]", "章节11 只讲步继续");
  await waitSel(page, "[data-lesson-step-kind='practice1_form'][data-lesson-step-phase='brief']", "章节11 推进到实践一 brief（listen_only 继续链）");

  // ── 章节 12：S19 单版 YuE2（生成→失败诚实→重试→单条试听→我听过了→幂等） ──
  await startChapter(page, viteUrl, "versions", "章节12 S19 单版 YuE2");
  await enterLesson(page, "章节12");
  await waitSel(page, "[data-lesson-step-kind='final_versions'][data-lesson-step-phase='versions']", "章节12 versions 相位");
  await waitSel(page, "[data-lesson-versions-generate]", "章节12 生成钮在场（未生成态）");
  if ((await page.locator("[data-lesson-preference]").count()) !== 0) fail("章节12 不应出现偏好控件");
  if ((await page.locator("[data-lesson-version-audition]").count()) !== 0) fail("章节12 未生成时不应有试听位");
  log("PASS-ASSERT 章节12 未生成态（只有生成入口，无 A/B/偏好）");
  // 步骤 2–3：首次注入失败（卡内如实披露）→ 重试成功。
  await forceClick(page, "[data-lesson-versions-generate]", "章节12 生成（注入一败）");
  await waitSel(page, "[data-lesson-versions-error='yue_generation_failed']", "章节12 失败披露（卡内）");
  if ((await page.locator("[data-lesson-preference]").count()) !== 0) fail("章节12 失败后不应出偏好控件");
  log("PASS-ASSERT 章节12 生成失败如实披露（fail-honest）");
  const prepCount = () => mockRequestLog.filter((entry) => entry.includes("/agent/lesson/versions/prepare")).length;
  await forceClick(page, "[data-lesson-versions-generate]", "章节12 重试生成");
  await waitSel(page, "[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']", "章节12 单条试听位就绪");
  if ((await page.locator("[data-lesson-version]").count()) !== 1) fail("章节12 ready 后应只有一条 YuE2 成曲（不是 A/B 两条）");
  if ((await page.locator("[data-lesson-preference]").count()) !== 0) fail("章节12 ready 后不应出偏好控件");
  await waitSel(page, "[data-lesson-versions-listened]", "章节12 「我听过了」入口");
  // 步骤 4：YuE2 单版试听 → play_material 请求账（audio_file_path 直传 510 面）。
  const playPromise = page.waitForRequest(
    (request) => request.url().includes("/agent/lesson/audition/play_material") && request.method() === "POST",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await forceClick(page, "[data-lesson-version-audition='single'] [data-material-audition-play-toggle='true']", "章节12 播放 YuE2 成曲");
  const playBody = (await playPromise).postDataJSON?.() ?? {};
  if (!String(playBody.audio_file_path ?? "").includes("yue2.wav")) {
    fail(`章节12 play_material 请求体 audio_file_path 期望 yue2.wav，实际 ${JSON.stringify(playBody)}`);
  }
  log("PASS-ASSERT 章节12 play_material 请求账（YuE2 wav 直传内核面）");
  // 步骤 5：我听过了 → preference preferred="listened" → 服务端推进收局。
  const prefPromise = page.waitForRequest(
    (request) => request.url().includes("/agent/lesson/preference") && request.method() === "POST",
    { timeout: ASSERT_TIMEOUT_MS }
  );
  await forceClick(page, "[data-lesson-versions-listened]", "章节12 我听过了");
  const prefBody = (await prefPromise).postDataJSON?.() ?? {};
  if (prefBody.preferred !== "listened") fail(`章节12 完成确认请求体应为 listened：${JSON.stringify(prefBody)}`);
  await waitSel(page, "[data-lesson-step-kind='closing']", "章节12 「听过」后推进收局");
  log("PASS-ASSERT 章节12 E8 完成确认（preference=listened）");
  // 步骤 6：重进 s19（review）→ 幂等复用：零新增 prepare 调用（请求账）。
  const prepBefore = prepCount();
  await forceClick(page, "[data-lesson-step-item='s19_versions']", "章节12 回顾重进 s19");
  await waitSel(page, "[data-lesson-version-audition='single'][data-lesson-version-audition-ready='true']", "章节12 重进后试听位仍就绪");
  if (prepCount() !== prepBefore) fail(`章节12 重进触发 prepare（幂等破坏）：${prepBefore} -> ${prepCount()}`);
  log("PASS-ASSERT 章节12 重进幂等（零 prepare 请求账）");

  // ── 章节 13：stale 披露 + 空源负例 ──
  await startChapter(page, viteUrl, "versionsstale", "章节13 stale");
  await enterLesson(page, "章节13");
  await waitSel(page, "[data-lesson-versions-stale]", "章节13 答题已修改披露在场");
  await waitSel(page, "[data-lesson-versions-generate]", "章节13 生成钮再现（stale 态）");
  await startChapter(page, viteUrl, "versionsempty", "章节13 空源");
  await enterLesson(page, "章节13");
  await forceClick(page, "[data-lesson-versions-generate]", "章节13 空源生成");
  await waitSel(page, "[data-lesson-versions-error='versions_source_empty']", "章节13 空源披露（卡内如实）");
  if ((await page.locator("[data-lesson-preference]").count()) !== 0) fail("章节13 空源后不应出偏好控件");
  log("PASS-ASSERT 章节13 空源如实披露（负例，无偏好）");

  if (pageErrors.length > 0) {
    fail(`页面出现未捕获异常 ${pageErrors.length} 条：${pageErrors.slice(0, 3).join(" | ")}`);
  }
  log(`EVIDENCE console.error ${consoleErrors.length} 条（不判门槛，落卷）`);
  return { consoleErrors, pageErrors };
}

/* -------------------------------- 编排 -------------------------------- */

async function main() {
  mkdirSync(ARTIFACT_DIR, { recursive: true });
  log(`=== 520 LESSON-PANEL-1 E-1 骨架：课程面板旅程（13 章节，526 补 #3/#4/#11，527 补 §9 versions 八步） ===`);
  log(`artifact dir: ${ARTIFACT_DIR}`);

  const { startMockAgentServer } = await import("./mockAgentServer.mjs");
  const mock = await startMockAgentServer({
    port: MOCK_PORT,
    scenario: "lesson-journey",
    log: (line) => {
      mockRequestLog.push(line);
      logStream.write(`${line}\n`);
      if (process.env.E2E_MOCK_VERBOSE) console.log(line);
    }
  });
  log(`mock agent server ready on 127.0.0.1:${MOCK_PORT}（scenario=lesson-journey）`);

  const vite = await startViteDev(MOCK_PORT);
  log(`vite dev ready at ${vite.url}`);

  let browser;
  let exitCode = 0;
  try {
    await waitForHttp(`${vite.url}/app/`, VITE_TIMEOUT_MS, "vite app 入口");
    browser = await chromium.launch({ headless: true });
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    // 531 加固 R1：预热加载，吸收 vite Re-optimizing 的 full page reload。
    // 取证 531：deps 缓存 hash 失配（config/lockfile 变化，11-25 失败 run 的
    // [vite] "Re-optimizing dependencies because vite config has changed"）时，
    // optimize 在启动后异步进行——页面可以在 optimize 完成前加载；optimize 完成
    // 时 vite 对已加载页面发 full-reload（531 探针实证：metadata 失配 + 页面早期
    // 加载 → reload-events=1，旅程状态被重置回 entry）。预热页吃掉该 reload；
    // token 稳定（1.2s 观察窗内未被 reload 打断）后正式旅程不再遭遇 reload。
    // 装置编排改动，不触任何断言。
    await page.goto(`${vite.url}/app/?surface=project&lessonSurface=panel`, { timeout: VITE_TIMEOUT_MS, waitUntil: "domcontentloaded" }); // 534-D6B S3：预热也走面板（显式钉 panel）
    for (let attempt = 1; attempt <= 3; attempt++) {
      await page.waitForSelector("[data-lesson-panel]", { timeout: ASSERT_TIMEOUT_MS, state: "visible" });
      await page.evaluate(() => {
        window.__e2ePreheatToken = Date.now();
      }).catch(() => {});
      await new Promise((done) => setTimeout(done, 1200));
      const stable = await page.evaluate(() => Boolean(window.__e2ePreheatToken)).catch(() => false);
      if (stable) {
        log(`PREHEAT 收敛（attempt ${attempt}，vite optimize reload 已吸收）`);
        break;
      }
      log(`PREHEAT 被 full-reload 重置（attempt ${attempt}），重等收敛`);
    }
    const { consoleErrors } = await runJourney(page, vite.url);

    const shotPath = resolve(ARTIFACT_DIR, "lesson-journey-final.png");
    await page.screenshot({ path: shotPath, fullPage: true });
    writeFileSync(
      resolve(ARTIFACT_DIR, "lesson-mock-requests.json"),
      JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
    );
    writeFileSync(resolve(ARTIFACT_DIR, "lesson-console-errors.json"), JSON.stringify(consoleErrors, null, 2));
    log(`EVIDENCE 截图 ${shotPath}`);
    log(`RESULT PASS（课程面板旅程 13 章节断言全过）`);
  } catch (failure) {
    exitCode = 1;
    log(`RESULT FAIL：${failure instanceof Error ? failure.message : String(failure)}`);
    try {
      writeFileSync(
        resolve(ARTIFACT_DIR, "lesson-mock-requests.json"),
        JSON.stringify({ requests: mock.state.requests, unknownPaths: mock.state.unknownPaths }, null, 2)
      );
    } catch {
      // 失败时证据落盘尽力而为。
    }
    if (browser) {
      try {
        const shotPath = resolve(ARTIFACT_DIR, "lesson-journey-failure.png");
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
