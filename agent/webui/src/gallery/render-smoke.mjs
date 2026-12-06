/*
 * UI-FOUNDATION-1 浏览器渲染烟测（npm run test:render）。
 *
 * 验收面（卡面）：
 *  1. gallery DOM 断言：23 symbol、16/20/24px × 浅/深/选中矩阵、各组件全状态、
 *     V 标不进标题栏样例、fixture 标注在卷；
 *  2. 1440×900 截图（视口 + 全页）；
 *  3. 对比度：正文 ≥4.5:1、图形 ≥3:1（页面实测，含祖先底色合成）；
 *  4. 无裁切 / 无横向溢出；最小字号 ≥13px；
 *  5. 无外部网络请求（仅本机 dev server 与 data: URL）。
 *
 * 运行方式：node src/gallery/render-smoke.mjs（自起 vite dev server，随机端口）。
 * 工件：coord/runs/UI-FOUNDATION-1/{render-smoke-report.json, screens/*.png}
 * 退出码 0 = 全部通过；任何断言失败退出码 1。
 *
 * UI-LAUNCHER-1（345）扩展：追加 launcher fixture 页（gallery.html?surface=launcher）
 * 渲染烟测——标题栏 Vit 文本/抽屉真实 recent 数/建议/输入/加载/错误/空态
 * DOM 断言 + 对比度/字号/裁切扫描 + 1440×900 截图；工件落
 * coord/runs/UI-LAUNCHER-1/{render-smoke-launcher-report.json, screens/*.png}。
 * UI-PROJECT-1（346）扩展：追加工程内主窗 fixture 页（gallery.html?surface=project）
 * 渲染烟测——上下文头/消息流/宏卡四态/快照撤销/轨迹四态/输入四态/A-B 四态
 * DOM 断言 + 对比度/字号/裁切扫描 + 截图；工件落
 * coord/runs/UI-PROJECT-1/{render-smoke-project-report.json, screens/*.png}。
 * UI-LOADING-1（347）扩展：追加装载生命周期 fixture 页（gallery.html?surface=loading）
 * 渲染烟测——状态卡四态/三步轨迹/磁带带量三帧/完成回执/错误中断路径/装载门
 * 输入禁用-恢复/无假倒计时 DOM 断言 + 扫描 + 截图；工件落
 * coord/runs/UI-LOADING-1/{render-smoke-loading-report.json, screens/*.png}。
 * UI-SPRITE-MOUNT-1（361）扩展：
 *  a) 图标断言去空转化——gallery/launcher/project/loading 四 fixture 面与
 *     fidelity 两 live 面全部新增「sprite 图标元素（svg.v5-icon[data-graphic=icon]）
 *     计数 ≥1」与「图形对比度检查集合非空（graphics ≥1）」断言；此前图形 ≥3:1
 *     断言在集合为空时空过（graphicChecks=0 仍 PASS），无法拦截图标缺席；
 *  b) 新增真实入口渲染烟测段（§11，index.html → src/main.tsx → App）——断言
 *     .v5-sprite 恰一次挂载 + 23 symbol 全在 + sprite.css 生效（计算宽 0px/
 *     absolute）+ use[href^=#i-] 全部可解析；修复前真实入口不挂 sprite，
 *     fixture 面自挂导致烟测无法拦截本缺陷；
 *  c) 本卡工件：coord/runs/UI-SPRITE-MOUNT-1/{render-smoke-appentry-report.json,
 *     screens/}；launcher/project 两面截图另存本卡 screens（345/346 原路径不变）。
 * UI-MSG-SHADOWBOX-1（362）扩展：用户消息阴影框标识渲染断言（用户裁定 2026-11-15）——
 *  a) launcher/project 两 fixture 面新增 computed 断言：用户消息（.v5-launcher-msg--user /
 *     .v5-project-thread .v5-message--user）边框 solid ≥1px + box-shadow 非空 + 右对齐
 *     维持；--assistant/--vit 无框负断言（无边框+无阴影，防回归）；
 *  b) 两面汇总报告 + 两面截图落 coord/runs/UI-MSG-SHADOWBOX-1/
 *     {render-smoke-shadowbox-report.json, screens/}（345/346/361 原路径不变）。
 * UI-REC-TAPE-1（365）扩展：启动台磁带盒整卡 + 进工程收起回归守卫
 * （用户裁定 2026-11-15 第 1/4 条）——
 *  a) launcher fixture 面新增断言：磁带头像在 recents 每行在场（壳+窗+双带轮拓扑）、
 *     建议卡工程位同款；氛围色=工程名 FNV-1a 哈希（烟测内移植 6 色对逐行核对）；
 *     带轮盘对窗口对比度 ≥3:1（computed fill 实测）；墨描边元素以 data-graphic="tape"
 *     并入全页 ≥3:1 图形扫描；
 *  b) 真实入口收起守卫（§12）：entrySurfaceBridge 生产路径驱动（addInitScript 注入
 *     chrome.webview mock 捕获取证回执，dispatch 真实 vit_surface MessageEvent）——
 *     ?surface=launcher 直开语义保留；vit_surface=project 分发后 React ack 回执在场 +
 *     data-launcher-*（root/drawer/recents/new/greeting/thread）零残留 +
 *     data-tape-card 零残留 + data-loading-gate 接管；负对照=无桥页不分发不切换；
 *  c) 本卡工件：coord/runs/UI-REC-TAPE-1/{render-smoke-rec-tape-report.json, screens/}
 *     （345/346/361/362 原路径不变）。
 * UI-SMOKE-AUTOASSERT-1（376）扩展：LAUNCHER 面 directive 断言对齐 SHELL-5 自动执行
 * 态（产品=用户裁定口径；旧「待执行占位（准备打开…）+手动执行按钮」断言过时致
 * test:render LAUNCHER+SHADOWBOX 两面红）——state=auto + 执行语态 headline（正在打开
 * 《X》…）+「已自动经 Vit 桥」note + 无手动执行按钮（data-launcher-directive-execute）
 * 与不虚报「已打开」负断言；SHADOWBOX 报告为 launcher/project failures 聚合，随
 * LAUNCHER 转绿。零产品行为改动（diff 仅断言）。
 * WIDGET-KIT-1（379）扩展：追加音乐控件 fixture 页（gallery.html?surface=widgets）
 * 渲染烟测——audio_player 轻量播放器三态（收起/展开/不可播诚实降级，preview URL
 * 通道在场）、compare_pair A/B 对比组合（两实例+偏好四态+理由输入；异长版本
 * duration-hint 各自绑定坐标；容器 position-rule=per-side；无共享轴标记；页面级
 * 零 data-audition-session=比较面不路由混音裁决落账）、interactionCardKit 卡内
 * 挂载（collapse 布局容器 + audio_player/compare_pair 字段 + group-rest 隐式尾组
 * 不丢字段 + 动作回流按钮）+ 对比度/字号/裁切扫描 + 截图；工件落
 * coord/runs/WIDGET-KIT-1/{render-smoke-widget-report.json, screens/}
 * （344/345/346/347/361/362/365 路径不变）。fixture 音频全为 data URI（零网络）。
 * 全离线 fixture（零真实端点请求）；344/345/346 的断言与工件路径不变。
 * CONVERGE-SHELL-1（387）扩展：追加收敛壳 fixture 页（gallery.html?surface=converged）
 * 渲染烟测——366 磁带卡整卡（recents 每行壳/窗/带轮三类结构节点+底标名/路径 +
 * 氛围色 FNV-1a computed 核对 + 建议卡 compact 同形态）、对话流复用（MessageStream
 * 文本段 + 用户阴影框裁定 + 治理三键卡 + directive 自动执行态 + Composer 输入区）、
 * v5 令牌生效（根类三件 + 令牌解析实色）、打开…桥路径实证（webview mock live 挂载
 * 点点击 → launcher_choose_file postMessage 捕获）+ 对比度/字号/裁切扫描 + 截图；
 * 工件落 coord/runs/CONVERGE-SHELL-1/{render-smoke-converged-report.json, screens/}。
 * SIM-WIDGET-MOUNT-1（471）扩展：追加节拍控件挂载面 fixture 页
 * （gallery.html?surface=beatpad）渲染烟测——生产挂载组件 BeatPadRhythmCard
 * （导师面板节奏环节区产品入口）挂载可见性（tutor 槽位内恰一处/反馈位空态/BPM
 * 缺测诚实态/应用钮无估计禁用）+ tap 三击交互（BPM 显形+应用钮转可用，不点击
 * ——真发链路由 E2E mock 覆盖）+ 演示拍号不写工程披露 + 对比度/字号/裁切扫描
 * + 截图；工件落 coord/runs/SIM-WIDGET-MOUNT-1/{render-smoke-beatpad-report.json,
 * screens/}。
 */

import { chromium } from "playwright";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createServer } from "vite";

const here = dirname(fileURLToPath(import.meta.url)); // agent/webui/src/gallery
const webuiRoot = resolve(here, "../.."); // agent/webui
const repoRoot = resolve(webuiRoot, "../.."); // 仓库根
// 独立自验 run 可指定输出根，避免覆盖已有权威渲染工件。
const runArtifactDir = (card) => resolve(process.env.VIT_RENDER_SMOKE_OUTPUT_ROOT || resolve(repoRoot, "coord/runs"), card);
const outDir = runArtifactDir("UI-FOUNDATION-1");
const screensDir = resolve(outDir, "screens");
// UI-LAUNCHER-1（345）：launcher 渲染烟测工件独立落卡目录（344 产物路径不变）。
const launcherOutDir = runArtifactDir("UI-LAUNCHER-1");
const launcherScreensDir = resolve(launcherOutDir, "screens");
// UI-PROJECT-1（346）：工程内主窗渲染烟测工件独立落卡目录（344/345 产物路径不变）。
const projectOutDir = runArtifactDir("UI-PROJECT-1");
const projectScreensDir = resolve(projectOutDir, "screens");
// UI-SPRITE-MOUNT-1（361）：本卡工件目录（真实入口渲染烟测报告 + 两面截图）。
const spriteMountOutDir = runArtifactDir("UI-SPRITE-MOUNT-1");
const spriteMountScreensDir = resolve(spriteMountOutDir, "screens");
// UI-MSG-SHADOWBOX-1（362）：用户消息阴影框渲染烟测工件目录（两面 computed 断言报告 + 两面截图）。
const shadowboxOutDir = runArtifactDir("UI-MSG-SHADOWBOX-1");
const shadowboxScreensDir = resolve(shadowboxOutDir, "screens");
// UI-REC-TAPE-1（365）：磁带盒整卡 + 收起回归守卫工件目录（launcher tape 断言 +
// 真实入口守卫报告 + 磁带特写/整面/守卫前后截图）。
const recTapeOutDir = runArtifactDir("UI-REC-TAPE-1");
const recTapeScreensDir = resolve(recTapeOutDir, "screens");
// WIDGET-KIT-1（379）：音乐控件 fixture 页工件目录（audio_player/compare_pair/
// 卡内挂载渲染断言报告 + 截图）。
const widgetsOutDir = runArtifactDir("WIDGET-KIT-1");
const widgetsScreensDir = resolve(widgetsOutDir, "screens");

/** 与 src/design/sprite.tsx 同源（23 symbol）。 */
const SYMBOL_IDS = [
  "i-project", "i-new", "i-open", "i-minimize", "i-send", "i-stop",
  "i-track", "i-bus", "i-fx", "i-macro", "i-ab", "i-play", "i-record",
  "i-render", "i-undo", "i-snapshot", "i-attach", "i-idle", "i-busy",
  "i-done", "i-error", "i-alert", "i-vit",
];

function contrastRatio(rgbA, rgbB) {
  const lin = (c) => {
    const v = c / 255;
    return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
  };
  const lum = ([r, g, b]) => 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
  const [a, b] = [lum(rgbA), lum(rgbB)].sort((x, y) => y - x);
  return (a + 0.05) / (b + 0.05);
}

function parseColor(s) {
  // "rgb(r, g, b)" | "rgba(r, g, b, a)" | "transparent"
  const m = /rgba?\(([^)]+)\)/.exec(s);
  if (!m) return null;
  const parts = m[1].split(",").map((x) => parseFloat(x.trim()));
  if (parts.length === 3) return [parts[0], parts[1], parts[2], 1];
  return [parts[0], parts[1], parts[2], parts[3]];
}

function composite(fg, bg) {
  const [fr, fg_, fb, fa] = fg;
  const [br, bgc, bb, ba] = bg;
  const outA = fa + ba * (1 - fa);
  if (outA === 0) return [0, 0, 0, 0];
  const mix = (f, b) => Math.round((f * fa + b * ba * (1 - fa)) / outA);
  return [mix(fr, br), mix(fg_, bgc), mix(fb, bb), outA];
}

async function main() {
  mkdirSync(screensDir, { recursive: true });
  const failures = [];
  const notes = [];

  // ---- 1. 自起 vite dev server（显式 host；端口被占时 vite 自动 +1 并在 resolvedUrls 报告实际值） ----
  const server = await createServer({
    root: webuiRoot,
    logLevel: "error",
    server: { port: 5391, strictPort: false, host: "127.0.0.1" },
  });
  await server.listen();
  const base = (server.resolvedUrls?.local ?? [])[0] ?? "";
  if (!base) throw new Error("vite dev server 未返回 resolvedUrls");
  const galleryUrl = `${base.replace(/\/$/, "").replace("localhost", "127.0.0.1")}/gallery.html`;
  notes.push(`devServer=${galleryUrl}`);

  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext({
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1,
    reducedMotion: "reduce", // 设计要求减少动态偏好下停转；截图即静帧
  });
  const page = await context.newPage();

  const requests = [];
  page.on("request", (r) => requests.push(r.url()));

  await page.goto(galleryUrl, { waitUntil: "networkidle" });
  await page.waitForSelector(".v5-gal-root");
  await page.waitForTimeout(200);

  const origin = new URL(page.url()).origin;
  const externalRequests = requests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(origin);
  });

  // ---- 2. DOM 断言 ----
  const dom = await page.evaluate((ids) => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    const out = {};

    out.spriteMounted = !!$(".v5-sprite");
    out.symbolCount = $$(".v5-sprite symbol").length;
    out.symbolIdsInDom = $$(".v5-sprite symbol").map((s) => s.id).sort();
    out.expectedIds = [...ids].sort();

    // 图标矩阵：每枚 symbol 在 light/dark × 16/20/24 与 selected 上下文各至少一次
    out.matrix = {};
    for (const id of ids) {
      const cell = {};
      for (const bg of ["light", "dark"]) {
        for (const size of [16, 20, 24]) {
          cell[`${bg}-${size}`] = $$(
            `[data-bg="${bg}"] svg[data-icon-size="${size}"] use[href="#${id}"]`
          ).length;
        }
      }
      cell["selected-20"] = $$(
        `[data-bg="selected"] svg[data-icon-size="20"] use[href="#${id}"]`
      ).length;
      out.matrix[id] = cell;
    }

    // 组件全状态
    out.macroStates = $$("[data-macro-state]").map((e) => e.getAttribute("data-macro-state"));
    out.ringStates = ["idle", "busy", "done", "error"].map(
      (st) => $$(`.v5-ring--${st}`).length
    );
    out.statusCardStates = $$("[data-status-card-state]").map((e) =>
      e.getAttribute("data-status-card-state")
    );
    out.actionConsequences = $$("[data-action-consequence]").map((e) =>
      e.getAttribute("data-action-consequence")
    );
    out.inputStates = $$("[data-input-state]").map((e) => e.getAttribute("data-input-state"));
    out.buttonVariants = ["primary", "secondary", "danger", "text"].map(
      (v) => $$(`.v5-btn--${v}`).length
    );
    out.messageAuthors = $$("[data-message-author]").map((e) =>
      e.getAttribute("data-message-author")
    );
    out.snapshotReceipt = $$("[data-snapshot-receipt]").length;
    out.fixtureNotice = !!$('[data-fixture="notice"]');
    out.contextTargets = $$("[data-gallery='context-target'] .v5-context-target").length;
    out.selectedContextTargets = $$(
      "[data-gallery='context-target'] .v5-context-target.is-selected"
    ).length;

    // V 标纪律：标题栏样例内不得出现 i-vit；组件样例中 i-vit 只在 OS 身份样例出现；
    // S3 图标矩阵（资产文档）必须含 i-vit 样张，不计入组件样例。
    out.vitInTitlebar = $$('[data-gallery="titlebar"] use[href="#i-vit"]').length;
    out.vitMarkSamples = $$("[data-vit-mark]").length;
    out.osSamples = $$("[data-os-sample]").length;
    out.vitInIconMatrix = $$('[data-gallery="icon-matrix"] use[href="#i-vit"]').length;
    out.vitOutsideOsSample = $$("use[href='#i-vit']").filter(
      (u) =>
        !u.closest("[data-os-sample]") &&
        !u.closest('[data-gallery="icon-matrix"]')
    ).length;

    // token 面板与页面主结构
    out.tokenSwatches = $$(".v5-gal-token").length;
    out.sectionCount = $$("[data-gallery]").length;
    out.disabledApplyButtons = $$(
      "[data-gallery='macro-cards'] .v5-btn--primary:disabled"
    ).length;
    // UI-SPRITE-MOUNT-1（361）：sprite 图标实件计数（去空转断言的计数面）
    out.iconElements = $$("svg.v5-icon[data-graphic='icon']").length;
    return out;
  }, SYMBOL_IDS);

  const domAssert = (name, ok, detail) => {
    if (!ok) failures.push(`DOM: ${name} — ${detail}`);
  };

  domAssert("sprite mounted", dom.spriteMounted, ".v5-sprite 不存在");
  // UI-SPRITE-MOUNT-1（361）：图标实件 ≥1——sprite 挂载必须伴随至少一枚
  // svg.v5-icon[data-graphic=icon] 实件（防「挂载存在但引用全空」退化）。
  domAssert(
    "sprite 图标实件 ≥1",
    (dom.iconElements ?? 0) >= 1,
    `iconElements=${dom.iconElements}`
  );
  domAssert(
    "23 symbols",
    dom.symbolCount === 23 && JSON.stringify(dom.symbolIdsInDom) === JSON.stringify(dom.expectedIds),
    `count=${dom.symbolCount} ids=${JSON.stringify(dom.symbolIdsInDom)}`
  );
  for (const id of SYMBOL_IDS) {
    const m = dom.matrix[id] ?? {};
    const missing = Object.entries(m)
      .filter(([, n]) => n < 1)
      .map(([k]) => k);
    domAssert(`matrix ${id}`, missing.length === 0, `缺上下文: ${missing.join(",")}`);
  }
  const stateSet = (arr) => new Set(arr);
  domAssert(
    "macro 四态",
    stateSet(dom.macroStates).size === 4 &&
      ["default", "auditioning", "applied", "failed"].every((s) => stateSet(dom.macroStates).has(s)),
    JSON.stringify(dom.macroStates)
  );
  domAssert(
    "状态环四态",
    dom.ringStates.length === 4 && dom.ringStates.every((n) => n >= 1),
    JSON.stringify(dom.ringStates)
  );
  domAssert(
    "状态卡三态",
    ["running", "completed", "failed"].every((s) => stateSet(dom.statusCardStates).has(s)),
    JSON.stringify(dom.statusCardStates)
  );
  domAssert(
    "动作卡三后果",
    ["reversible", "confirm", "irreversible"].every((s) =>
      stateSet(dom.actionConsequences).has(s)
    ),
    JSON.stringify(dom.actionConsequences)
  );
  domAssert(
    "输入框三态",
    ["default", "disabled", "busy"].every((s) => stateSet(dom.inputStates).has(s)),
    JSON.stringify(dom.inputStates)
  );
  domAssert(
    "按钮四变体",
    dom.buttonVariants.length === 4 && dom.buttonVariants.every((n) => n >= 1),
    JSON.stringify(dom.buttonVariants)
  );
  domAssert(
    "消息双作者",
    stateSet(dom.messageAuthors).has("user") && stateSet(dom.messageAuthors).has("vit"),
    JSON.stringify(dom.messageAuthors)
  );
  domAssert("快照回执", dom.snapshotReceipt >= 1, "缺快照回执");
  domAssert("fixture 标注", dom.fixtureNotice, "缺 data-fixture=notice");
  domAssert("上下文目标含选中态", dom.contextTargets >= 2 && dom.selectedContextTargets >= 1,
    `targets=${dom.contextTargets} selected=${dom.selectedContextTargets}`);
  domAssert("V 标不进标题栏", dom.vitInTitlebar === 0, `titlebar 内 i-vit=${dom.vitInTitlebar}`);
  domAssert(
    "V 标只在 OS 身份样例（S3 矩阵样张除外）",
    dom.vitMarkSamples >= 2 &&
      dom.osSamples >= 2 &&
      dom.vitOutsideOsSample === 0 &&
      dom.vitInIconMatrix >= 1,
    `marks=${dom.vitMarkSamples} os=${dom.osSamples} outside=${dom.vitOutsideOsSample} matrix=${dom.vitInIconMatrix}`
  );
  domAssert("未选择时应用禁用", dom.disabledApplyButtons >= 1, "缺禁用应用按钮");

  // ---- 3. 对比度 / 字号 / 裁切扫描 ----
  // UI-LAUNCHER-1（345）：同一扫描函数复用于 launcher fixture 页（见 §7）；
  // gallery 页行为不变。
  // UI-VISUAL-FIDELITY-1：扫描函数接受目标 page 参数（多分辨率 live 形态页复用，
  // §10）；缺省仍为 1440×900 主 page，既有断言行为不变。
  const scanFn = (target = page) =>
    target.evaluate(() => {
    const results = { text: [], graphics: [], tooSmall: [], clipped: [] };

    const parseColor = (s) => {
      const m = /rgba?\(([^)]+)\)/.exec(s);
      if (!m) return null;
      const p = m[1].split(",").map((x) => parseFloat(x.trim()));
      return p.length === 3 ? [p[0], p[1], p[2], 1] : [p[0], p[1], p[2], p[3]];
    };
    const composite = (fg, bg) => {
      const [fr, fgc, fb, fa] = fg;
      const [br, bgc, bb, ba] = bg;
      const outA = fa + ba * (1 - fa);
      if (outA === 0) return [0, 0, 0, 0];
      const mix = (f, b) => Math.round((f * fa + b * ba * (1 - fa)) / outA);
      return [mix(fr, br), mix(fgc, bgc), mix(fb, bb), outA];
    };
    const lin = (c) => {
      const v = c / 255;
      return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
    };
    const lum = ([r, g, b]) => 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
    const ratio = (a, b) => {
      const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x);
      return (hi + 0.05) / (lo + 0.05);
    };
    const fmt = (c) => `rgb(${c[0]},${c[1]},${c[2]})`;

    // 有效底色：沿祖先链合成（含自身）
    const effectiveBg = (el) => {
      let acc = null;
      let node = el;
      while (node && node.nodeType === 1) {
        const bg = parseColor(getComputedStyle(node).backgroundColor);
        if (bg && bg[3] > 0) {
          acc = acc ? composite(acc, bg) : bg;
          if (acc[3] >= 1) return acc;
        }
        node = node.parentElement;
      }
      return acc ? composite(acc, [255, 255, 255, 1]) : [255, 255, 255, 1];
    };

    const visible = (el) => {
      const cs = getComputedStyle(el);
      if (cs.visibility === "hidden" || cs.display === "none") return false;
      const rect = el.getBoundingClientRect();
      return rect.width > 0 && rect.height > 0;
    };

    // 正文对比度：所有可见文本节点
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    let minRatio = Infinity;
    let minSample = null;
    while (walker.nextNode()) {
      const node = walker.currentNode;
      const text = node.textContent.trim();
      if (!text) continue;
      const el = node.parentElement;
      if (!el || el.closest(".v5-sprite") || el.closest("svg")) continue;
      if (!visible(el)) continue;
      const cs = getComputedStyle(el);
      let fg = parseColor(cs.color);
      if (!fg) continue;
      const bg = effectiveBg(el);
      if (fg[3] < 1) fg = composite(fg, bg);
      const r = ratio(fg, bg);
      if (r < minRatio) {
        minRatio = r;
        minSample = { text: text.slice(0, 24), ratio: Number(r.toFixed(3)), fg: fmt(fg), bg: fmt(bg) };
      }
      if (r < 4.5) {
        results.text.push({ text: text.slice(0, 40), ratio: Number(r.toFixed(3)), fg: fmt(fg), bg: fmt(bg), tag: el.tagName });
      }
      // placeholder 颜色
      if (el.matches("input, textarea")) {
        const pcs = getComputedStyle(el, "::placeholder");
        const pfg = parseColor(pcs.color);
        if (pfg) {
          const pr = ratio(pfg[3] < 1 ? composite(pfg, bg) : pfg, bg);
          if (pr < 4.5) {
            results.text.push({ text: `placeholder:${text.slice(0, 30)}`, ratio: Number(pr.toFixed(3)), fg: fmt(pfg), bg: fmt(bg), tag: "placeholder" });
          }
        }
      }
      // 最小字号 13px
      const fs = parseFloat(cs.fontSize);
      if (fs < 13) {
        results.tooSmall.push({ text: text.slice(0, 24), fontSize: fs, tag: el.tagName });
      }
    }
    results.textMin = minSample;

    // 图形对比度：[data-graphic] 元素（icon 描边 / 曲线 / 进度条 / 状态点 / chip 边）
    for (const el of document.querySelectorAll("[data-graphic]")) {
      if (!visible(el)) continue;
      const cs = getComputedStyle(el);
      const selfBg = parseColor(cs.backgroundColor);
      // 图形色优先级：stroke > border > 自身 bg（对父底）> color
      let fg = null;
      let kind = null;
      if (cs.stroke && cs.stroke !== "none" && parseColor(cs.stroke)) {
        fg = parseColor(cs.stroke);
        kind = "stroke";
      } else if (
        cs.borderTopWidth !== "0px" &&
        cs.borderTopStyle !== "none" &&
        parseColor(cs.borderTopColor)
      ) {
        fg = parseColor(cs.borderTopColor);
        kind = "border";
      } else if (selfBg && selfBg[3] >= 1) {
        fg = selfBg;
        kind = "fill";
      } else {
        fg = parseColor(cs.color);
        kind = "color";
      }
      if (!fg) continue;
      // 参照底色：stroke/color 相对「元素所在的表面」（可含自身 bg）；
      // border/fill 相对「周围的表面」（不含自身，元素自身填充不是它的背景）。
      const bg =
        kind === "border" || kind === "fill"
          ? effectiveBg(el.parentElement)
          : effectiveBg(el);
      const eff = fg[3] < 1 ? composite(fg, bg) : fg;
      const r = ratio(eff, bg);
      const rec = {
        kind: el.getAttribute("data-graphic"),
        mode: kind,
        ratio: Number(r.toFixed(3)),
        fg: fmt(eff),
        bg: fmt(bg),
      };
      results.graphics.push(rec);
      if (r < 3) results.graphicsFail = results.graphicsFail ?? [];
      if (r < 3) (results.graphicsFail ??= []).push(rec);
    }

    // 裁切 / 溢出：hidden|auto|scroll|clip 容器内容超出；文档横向溢出。
    // UI-PROJECT-1（346）：带 data-scroll-intentional 的容器是设计声明的滚动区
    // （如对话线程 overflow-y:auto）——内容超出=可滚动而非裁切，跳过；
    // 其余未声明容器照常报告（344/345 页面无此标记，行为不变）。
    for (const el of document.querySelectorAll("body *")) {
      const cs = getComputedStyle(el);
      const clips = [cs.overflowX, cs.overflowY].some((v) =>
        ["hidden", "auto", "scroll", "clip"].includes(v)
      );
      if (!clips) continue;
      if (el.hasAttribute("data-scroll-intentional")) continue;
      if (
        el.scrollWidth > el.clientWidth + 1 ||
        el.scrollHeight > el.clientHeight + 1
      ) {
        results.clipped.push({
          tag: el.tagName,
          cls: (el.className?.baseVal ?? el.className ?? "").toString().slice(0, 60),
          scrollW: el.scrollWidth,
          clientW: el.clientWidth,
          scrollH: el.scrollHeight,
          clientH: el.clientHeight,
        });
      }
    }
    results.docScrollWidth = document.documentElement.scrollWidth;
    return results;
    });
  const scan = await scanFn();

  const contrastAssert = (name, ok, detail) => {
    if (!ok) failures.push(`CONTRAST: ${name} — ${detail}`);
  };
  contrastAssert("正文 ≥4.5:1", scan.text.length === 0, JSON.stringify(scan.text.slice(0, 6)));
  // UI-SPRITE-MOUNT-1（361）：去空转——图形检查集合必须非空，否则「图形 ≥3:1」
  // 在零图形页面上空过（本缺陷逃逸口）。
  contrastAssert(
    "图形检查集合非空",
    scan.graphics.length >= 1,
    `graphics=${scan.graphics.length}`
  );
  contrastAssert(
    "图形 ≥3:1",
    !scan.graphicsFail || scan.graphicsFail.length === 0,
    JSON.stringify((scan.graphicsFail ?? []).slice(0, 6))
  );
  contrastAssert(
    "最小字号 ≥13px",
    scan.tooSmall.length === 0,
    JSON.stringify(scan.tooSmall.slice(0, 6))
  );

  if (scan.clipped.length > 0) failures.push(`CLIP: 裁切/溢出 ${JSON.stringify(scan.clipped.slice(0, 6))}`);
  if (scan.docScrollWidth > 1440)
    failures.push(`OVERFLOW: 文档横向溢出 scrollWidth=${scan.docScrollWidth} > 1440`);
  if (externalRequests.length > 0)
    failures.push(`NETWORK: 外部请求 ${JSON.stringify(externalRequests.slice(0, 6))}`);

  // ---- 4. reduced-motion 动效停转检查 ----
  const motion = await page.evaluate(() => {
    const ring = document.querySelector(".v5-ring--busy");
    if (!ring) return { found: false, anim: null };
    const cs = getComputedStyle(ring);
    return { found: true, anim: `${cs.animationName} ${cs.animationDuration} ${cs.animationPlayState}` };
  });
  if (!motion.found || motion.anim.startsWith("none")) {
    notes.push(`reduced-motion: busy 环 animation=${motion.anim ?? "element-missing"}`);
  } else {
    failures.push(`MOTION: reduced-motion 下 busy 环仍在动 ${motion.anim}`);
  }

  // ---- 4b. 状态环旋转轴心（SHELL-RING-SPIN-FIX-1/416） ----
  // 16/20/24 三档样张的 transform-origin 必须落在自身几何中心（旧值 12px 12px 只在
  // 24px 档居中，16px 偏 4px / 20px 偏 2px → 呈现为绕轴环绕）。本检查在
  // reduced-motion 下同样有效（transform-origin 不受动画停转影响）。
  const ringOrigins = await page.evaluate(() =>
    [...document.querySelectorAll('[data-gallery="status-rings"] .v5-gal-ringcell > .v5-ring')].map((ring) => {
      const cs = getComputedStyle(ring);
      const size = { width: Number.parseFloat(cs.width), height: Number.parseFloat(cs.height) };
      const [rawX, rawY] = cs.transformOrigin.split(" ");
      const resolveAxis = (raw, length) =>
        raw.endsWith("%") ? (Number.parseFloat(raw) / 100) * length : Number.parseFloat(raw);
      return {
        iconSize: ring.getAttribute("data-icon-size"),
        transformOrigin: cs.transformOrigin,
        offset: {
          x: Number((resolveAxis(rawX, size.width) - size.width / 2).toFixed(3)),
          y: Number((resolveAxis(rawY, size.height) - size.height / 2).toFixed(3)),
        },
      };
    })
  );
  const ringSizes = [...new Set(ringOrigins.map((row) => row.iconSize))];
  const ringOffCenter = ringOrigins.filter(
    (row) => Math.abs(row.offset.x) > 0.01 || Math.abs(row.offset.y) > 0.01
  );
  if (ringOrigins.length === 0) {
    failures.push("RING: 状态环三档样张缺失（防空过）");
  } else if (
    !["16", "20", "24"].every((size) => ringSizes.includes(size)) ||
    ringOffCenter.length > 0
  ) {
    failures.push(
      `RING: 状态环轴心偏离几何中心 ${JSON.stringify(ringOffCenter.length ? ringOffCenter.slice(0, 6) : ringOrigins.slice(0, 6))}`
    );
  } else {
    notes.push(
      `status-ring origins centered: ${[...new Set(ringOrigins.map((row) => `${row.iconSize}px→${row.transformOrigin}`))].join(", ")}`
    );
  }

  // ---- 5. 截图（1440×900 视口 + 全页） ----
  const viewportShot = resolve(screensDir, "gallery-viewport-1440x900.png");
  const fullShot = resolve(screensDir, "gallery-full.png");
  await page.screenshot({ path: viewportShot, type: "png" });
  await page.screenshot({ path: fullShot, type: "png", fullPage: true });

  // ---- 6. 报告 ----
  const report = {
    run: "UI-FOUNDATION-1 render smoke",
    date: new Date().toISOString(),
    url: galleryUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: externalRequests.length,
    externalRequests,
    dom,
    textContrastMin: scan.textMin,
    graphicChecks: scan.graphics.length,
    graphicMinRatio: Math.min(...scan.graphics.map((g) => g.ratio)),
    clipIssues: scan.clipped,
    docScrollWidth: scan.docScrollWidth,
    fontTooSmall: scan.tooSmall,
    failures,
    notes,
    screenshots: [viewportShot, fullShot],
    result: failures.length === 0 ? "PASS" : "FAIL",
  };
  const reportPath = resolve(outDir, "render-smoke-report.json");
  writeFileSync(reportPath, JSON.stringify(report, null, 2), "utf-8");

  // ---- 7. UI-LAUNCHER-1（345）：launcher fixture 页渲染烟测 ----
  // gallery.html?surface=launcher 全离线 fixture 渲染（零真实端点请求）；
  // live surface 的真实端点消费由 ?surface=launcher 主面承担（端到端待 343/348）。
  const launcherFailures = [];
  const launcherNotes = [];
  mkdirSync(launcherScreensDir, { recursive: true });
  const launcherUrl = `${galleryUrl}?surface=launcher`;
  const launcherRequests = [];
  const onLauncherRequest = (r) => launcherRequests.push(r.url());
  page.on("request", onLauncherRequest);
  await page.goto(launcherUrl, { waitUntil: "networkidle" });
  await page.waitForSelector("[data-launcher-root]");
  await page.waitForTimeout(200);
  const launcherOrigin = new URL(page.url()).origin;
  const launcherExternalRequests = launcherRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(launcherOrigin);
  });
  page.off("request", onLauncherRequest);
  launcherNotes.push(`launcherUrl=${launcherUrl}`);

  const ldom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    // 就绪全尺寸样例 = DOM 中首个 launcher root；样例计数只在该 root 内取，
    // 不与加载/错误/空态紧凑样例混计。
    const rootEl = $("[data-launcher-root]");
    const within = (sel) => [...(rootEl?.querySelectorAll(sel) ?? [])];
    const titlebar = $("[data-launcher-titlebar]");
    const recents = within("[data-launcher-recent]");
    const directive = within("[data-launcher-directive]")[0] ?? null;
    const suggestions = within("[data-launcher-suggestion]");
    const out = {};
    out.rootState = rootEl?.getAttribute("data-launcher-state") ?? "(missing)";
    out.fixtureNotices = {
      page: !!$('[data-fixture="notice"]'),
      surface: !!$('[data-fixture="converged-launcher"]'),
    };
    out.titlebarPresent = !!titlebar;
    out.titlebarBrandText =
      titlebar?.querySelector(".v5-launcher-titlebar-brand")?.textContent?.trim() ?? "";
    out.titlebarFullText = titlebar?.textContent?.trim() ?? "";
    out.titlebarVitUse = $$("[data-launcher-titlebar] use[href='#i-vit']").length;
    out.titlebarProjectBadge = $$("[data-launcher-titlebar] [data-project-badge]").length;
    out.drawerState = $("[data-launcher-drawer]")?.getAttribute("data-drawer-state") ?? "(missing)";
    out.recentsInDom = recents.length;
    out.declaredRecentsCount =
      $("[data-launcher-recents-count]")?.getAttribute("data-launcher-recents-count") ?? "";
    out.recentsLabeledFixture = recents.map((e) => (e.textContent ?? "").includes("fixture"));
    out.greetingPresent = !!$("[data-launcher-greeting]");
    out.threadPresent = !!$("[data-launcher-thread]");
    out.resultCards = within("[data-launcher-card]").length;
    out.directiveState = directive?.getAttribute("data-launcher-directive-state") ?? "(missing)";
    out.directiveHeadline = directive?.querySelector(".v5-launcher-directive-headline")?.textContent ?? "";
    out.directiveNote = directive?.querySelector(".v5-launcher-directive-note")?.textContent ?? "";
    // UI-SMOKE-AUTOASSERT-1（376）：SHELL-5 移除手动执行按钮——负断言数据（旧按钮
    // data-launcher-directive-execute「让 Vit 打开/新建」，回归=非 0 计数）。
    out.directiveExecuteButtons = $$("[data-launcher-directive-execute]").length;
    out.suggestions = suggestions.length;
    out.inputPresent = !!$("[data-launcher-input] textarea");
    out.loadingSample = !!$('[data-launcher-sample="loading"] [data-drawer-state="loading"]');
    out.loadingText = $("[data-launcher-drawer-loading]")?.textContent ?? "";
    out.errorSample = !!$('[data-launcher-sample="error"] [data-launcher-agent-error]');
    out.errorRetryButtons = $$("[data-launcher-retry]").length;
    out.drawerErrorRetryButtons = $$("[data-launcher-drawer-retry]").length;
    out.emptySample = !!$('[data-launcher-sample="empty"] [data-drawer-state="empty"]');
    out.emptyText = $("[data-launcher-drawer-empty]")?.textContent ?? "";
    // 389：收敛壳 recents 整卡实件计数（CSS 磁带拓扑，非旧 SVG badge）。
    out.tapeCardElements = within("[data-tape-card]").length;
    // UI-MSG-SHADOWBOX-1（362）：用户消息阴影框标识 computed 断言数据（1px 灰边+柔影
    // 非空、右对齐维持；--assistant 无框负断言数据）。
    const msgFrameOf = (el) => {
      if (!el) return null;
      const cs = getComputedStyle(el);
      return {
        alignSelf: cs.alignSelf,
        textAlign: cs.textAlign,
        borderStyle: cs.borderTopStyle,
        borderWidth: cs.borderTopWidth,
        boxShadow: cs.boxShadow,
        backgroundColor: cs.backgroundColor,
        paddingTop: cs.paddingTop,
        maxWidth: cs.maxWidth,
      };
    };
    const launcherUserRows = within(".message-row.user");
    const launcherUserMsgs = within(".message-row.user .message-body > p");
    const launcherAsstMsgs = within(".message-row.assistant .message-body > p");
    out.userMsgCount = launcherUserMsgs.length;
    out.userMsgFrame = msgFrameOf(launcherUserMsgs[0] ?? null);
    out.userMsgRightAligned = launcherUserRows.length > 0 &&
      getComputedStyle(launcherUserRows[0].querySelector(".message-body")).textAlign === "right" &&
      getComputedStyle(launcherUserRows[0].querySelector(".message-avatar")).order === "2";
    out.assistantMsgFrame = msgFrameOf(launcherAsstMsgs[0] ?? null);
    // UI-REC-TAPE-1（365）：磁带盒整卡——recents 每行在场 + 拓扑要素 +
    // 氛围壳色（fill 属性逐字核对）+ 带轮盘/窗底对比度实测（computed fill）。
    const lum = (c) => {
      const lin = (v) => {
        const x = v / 255;
        return x <= 0.03928 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4);
      };
      return 0.2126 * lin(c[0]) + 0.7152 * lin(c[1]) + 0.0722 * lin(c[2]);
    };
    const contrast = (a, b) => {
      const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x);
      return (hi + 0.05) / (lo + 0.05);
    };
    const opaqueFill = (el) => {
      if (!el) return null;
      const m = /rgba?\(([^)]+)\)/.exec(getComputedStyle(el).backgroundColor);
      if (!m) return null;
      const parts = m[1].split(",").map((x) => parseFloat(x.trim()));
      return parts.length >= 3 ? parts.slice(0, 3) : null;
    };
    const tapeBadges = within("[data-tape-shell]");
    out.tapeBadgeCount = tapeBadges.length;
    out.tapeBadges = tapeBadges.map((b) => {
      const win = b.querySelector("[data-tape-window]");
      const reelFill = opaqueFill(b.querySelector(".v5-tape-card-reel-disc"));
      const winFill = opaqueFill(win);
      return {
        reels: b.querySelectorAll("[data-tape-reel]").length,
        window: !!win,
        label: !!b.querySelector("[data-tape-label]"),
        shell: getComputedStyle(b).backgroundColor.replace(/\s/g, ""),
        reelWindowContrast:
          reelFill && winFill ? Number(contrast(reelFill, winFill).toFixed(3)) : null,
      };
    });
    out.tapeRecentRows = within("[data-launcher-recent]").filter((row) =>
      row.matches("[data-tape-card]") && row.querySelector("[data-tape-shell]")
    ).length;
    out.tapeResultCards = within("[data-launcher-card]").filter((card) =>
      card.querySelector("[data-tape-shell]")
    ).length;
    return out;
  });

  const launcherAssert = (name, ok, detail) => {
    if (!ok) launcherFailures.push(`LAUNCHER: ${name} — ${detail}`);
  };

  launcherAssert("surface root ready", ldom.rootState === "ready", ldom.rootState);
  launcherAssert(
    "fixture 标注（页面 + surface）",
    ldom.fixtureNotices.page && ldom.fixtureNotices.surface,
    JSON.stringify(ldom.fixtureNotices)
  );
  launcherAssert(
    "标题栏 = Vit 文本（V 品牌标/工程标不进标题栏）",
    ldom.titlebarPresent &&
      ldom.titlebarBrandText === "Vit" &&
      ldom.titlebarVitUse === 0 &&
      ldom.titlebarProjectBadge === 0,
    `brand=${ldom.titlebarBrandText} vitUse=${ldom.titlebarVitUse} badge=${ldom.titlebarProjectBadge}`
  );
  launcherAssert(
    "抽屉 ready + 真实 recent 数一致（声明数 = DOM 行数 = 3 fixture）",
    ldom.drawerState === "ready" &&
      ldom.recentsInDom === 3 &&
      ldom.declaredRecentsCount === String(ldom.recentsInDom),
    `state=${ldom.drawerState} dom=${ldom.recentsInDom} declared=${ldom.declaredRecentsCount}`
  );
  launcherAssert(
    "recent 行全部带 fixture 标注（不冒充真实工程）",
    ldom.recentsLabeledFixture.length === 3 && ldom.recentsLabeledFixture.every(Boolean),
    JSON.stringify(ldom.recentsLabeledFixture)
  );
  launcherAssert("问候语在卷", ldom.greetingPresent, "缺 data-launcher-greeting");
  launcherAssert("会话线程在卷", ldom.threadPresent, "缺 data-launcher-thread");
  launcherAssert("结果卡数据展示（3 张 fixture 卡）", ldom.resultCards === 3, `cards=${ldom.resultCards}`);
  // UI-SMOKE-AUTOASSERT-1（376）：directive 断言对齐 SHELL-5 自动执行态（产品行为
  // =用户裁定口径，SHEE-5/367 验收缺口致断言漂移；旧「待执行占位（准备打开…，
  // 不虚报已打开）+手动执行按钮」期望已废）。
  launcherAssert(
    "directive = 自动执行态（state=auto + 执行语态 headline 正在打开《X》… + Vit 桥已发出 note）",
    ldom.directiveState === "auto" &&
      ldom.directiveHeadline.startsWith("正在打开《") &&
      ldom.directiveHeadline.endsWith("》…") &&
      ldom.directiveNote.includes("已自动经 Vit 桥"),
    `state=${ldom.directiveState} headline=${ldom.directiveHeadline} note=${ldom.directiveNote}`
  );
  launcherAssert(
    "directive 无手动执行按钮（不回归「让 Vit 打开/新建」）+ 不虚报已打开",
    ldom.directiveExecuteButtons === 0 &&
      !ldom.directiveHeadline.includes("已打开") &&
      !ldom.directiveNote.includes("已打开"),
    `execButtons=${ldom.directiveExecuteButtons} headline=${ldom.directiveHeadline} note=${ldom.directiveNote}`
  );
  launcherAssert("上下文建议 3–4 个", ldom.suggestions >= 3 && ldom.suggestions <= 4, `count=${ldom.suggestions}`);
  launcherAssert("输入框在卷", ldom.inputPresent, "缺 data-launcher-input input");
  launcherAssert("加载态样例", ldom.loadingSample && ldom.loadingText.includes("正在读取"), ldom.loadingText);
  launcherAssert(
    "错误态样例（agent 不可用 banner + 双重试按钮）",
    ldom.errorSample && ldom.errorRetryButtons >= 1 && ldom.drawerErrorRetryButtons >= 1,
    `agent=${ldom.errorSample} retry=${ldom.errorRetryButtons} drawerRetry=${ldom.drawerErrorRetryButtons}`
  );
  launcherAssert("空态样例", ldom.emptySample && ldom.emptyText.includes("还没有"), ldom.emptyText);
  // 389：launcher 工程位现为 CSS 磁带整卡；继续要求实件与图形检查集合非空，
  // sprite 真实挂载/引用解析仍由基础页与真实入口独立守卫。
  launcherAssert(
    "收敛壳磁带整卡实件=3",
    ldom.tapeCardElements === 3,
    `tapeCardElements=${ldom.tapeCardElements}`
  );
  // UI-MSG-SHADOWBOX-1（362）：用户消息阴影框标识（computed 边框+柔影非空，防回归）
  const msgBoxShadowPresent = (v) => typeof v === "string" && v !== "" && v !== "none";
  // 共享 MessageStream 的右对齐由 body text-align=right + 头像换至第二列实现。
  launcherAssert(
    "用户消息阴影框标识（边框 solid ≥1px + 柔影非空 + 右对齐维持）",
    ldom.userMsgCount >= 1 &&
      ldom.userMsgFrame &&
      ldom.userMsgFrame.borderStyle === "solid" &&
      parseFloat(ldom.userMsgFrame.borderWidth) >= 1 &&
      msgBoxShadowPresent(ldom.userMsgFrame.boxShadow) &&
      ldom.userMsgRightAligned,
    `count=${ldom.userMsgCount} frame=${JSON.stringify(ldom.userMsgFrame)}`
  );
  launcherAssert(
    "Vit 消息维持无框（无边框+无阴影，用户裁定仅用户消息加标识）",
    ldom.assistantMsgFrame &&
      (ldom.assistantMsgFrame.borderStyle === "none" ||
        parseFloat(ldom.assistantMsgFrame.borderWidth) === 0) &&
      !msgBoxShadowPresent(ldom.assistantMsgFrame.boxShadow),
    `frame=${JSON.stringify(ldom.assistantMsgFrame)}`
  );

  // UI-REC-TAPE-1（365）：磁带盒整卡断言（用户裁定第 1 条）。
  // recents 3 行 + 建议卡 3 枚 = 6 枚 tape badge（ready 全尺寸样例内）。
  launcherAssert(
    "磁带盒整卡在 recents 每行在场（3/3 行）",
    ldom.recentsInDom === 3 && ldom.tapeRecentRows === 3,
    `recents=${ldom.recentsInDom} tapeRows=${ldom.tapeRecentRows}`
  );
  launcherAssert(
    "建议卡工程位磁带整卡（3/3 卡）",
    ldom.resultCards === 3 && ldom.tapeResultCards === 3,
    `cards=${ldom.resultCards} tapeCards=${ldom.tapeResultCards}`
  );
  launcherAssert(
    "磁带盒拓扑（窗+双带轮+底标线，每枚在场）",
    ldom.tapeBadgeCount === 6 &&
      ldom.tapeBadges.every((b) => b.window && b.reels === 2 && b.label),
    `count=${ldom.tapeBadgeCount} badges=${JSON.stringify(ldom.tapeBadges)}`
  );
  // 氛围色=工程名 FNV-1a 哈希（tape_atmosphere.gd 移植源逐字；烟测内独立重算，
  // 行级核对——recents 行在前、建议卡在后，文档序=fixture 序）。
  const TAPE_PAIRS = [
    [[0x73, 0xb8, 0xf5], [0x06, 0x5b, 0xc7]], [[0xfa, 0xcc, 0x1a], [0x73, 0xb8, 0xf5]],
    [[0x06, 0x5b, 0xc7], [0xfa, 0xcc, 0x1a]], [[0x73, 0xb8, 0xf5], [0xfa, 0xcc, 0x1a]],
    [[0x06, 0x5b, 0xc7], [0x73, 0xb8, 0xf5]], [[0xfa, 0xcc, 0x1a], [0x06, 0x5b, 0xc7]],
  ];
  const tapeHash = (s) => {
    let h = 0x811c9dc5;
    for (let i = 0; i < s.length; i++) {
      const c = s.charCodeAt(i);
      h = (h ^ (c & 0xff)) >>> 0;
      h = Math.imul(h, 0x01000193) >>> 0;
      if (c > 0xff) {
        h = (h ^ ((c >> 8) & 0xff)) >>> 0;
        h = Math.imul(h, 0x01000193) >>> 0;
      }
    }
    return h >>> 0;
  };
  // 与 gallery/main.tsx LAUNCHER_FIXTURE_CARDS 同源 fixture 名（仅测试域）。
  const TAPE_FIXTURE_NAMES = ["示例工程甲（fixture）", "示例工程乙（fixture）", "示例工程丙（fixture）"];
  const expectedShells = TAPE_FIXTURE_NAMES.map((n) => {
    const p = TAPE_PAIRS[tapeHash(n) % 6];
    return `rgba(${p[0][0]},${p[0][1]},${p[0][2]},0.62)`;
  });
  launcherAssert(
    "氛围色=工程名哈希（FNV-1a 色对逐枚一致，recents 行+建议卡）",
    JSON.stringify(ldom.tapeBadges.map((b) => b.shell)) ===
      JSON.stringify([...expectedShells, ...expectedShells]),
    `shells=${JSON.stringify(ldom.tapeBadges.map((b) => b.shell))} expected=${JSON.stringify(expectedShells)}`
  );
  launcherAssert(
    "磁带图形对比度 ≥3:1（带轮盘 vs 窗底 computed fill 实测，每枚）",
    ldom.tapeBadgeCount >= 1 &&
      ldom.tapeBadges.every((b) => b.reelWindowContrast !== null && b.reelWindowContrast >= 3),
    `contrasts=${JSON.stringify(ldom.tapeBadges.map((b) => b.reelWindowContrast))}`
  );

  const lscan = await scanFn();
  const launcherContrastAssert = (name, ok, detail) => {
    if (!ok) launcherFailures.push(`LAUNCHER-CONTRAST: ${name} — ${detail}`);
  };
  launcherContrastAssert("正文 ≥4.5:1", lscan.text.length === 0, JSON.stringify(lscan.text.slice(0, 6)));
  launcherContrastAssert(
    "图形检查集合非空",
    lscan.graphics.length >= 1,
    `graphics=${lscan.graphics.length}`
  );
  launcherContrastAssert(
    "图形 ≥3:1",
    !lscan.graphicsFail || lscan.graphicsFail.length === 0,
    JSON.stringify((lscan.graphicsFail ?? []).slice(0, 6))
  );
  launcherContrastAssert("最小字号 ≥13px", lscan.tooSmall.length === 0, JSON.stringify(lscan.tooSmall.slice(0, 6)));
  if (lscan.clipped.length > 0)
    launcherFailures.push(`LAUNCHER-CLIP: 裁切/溢出 ${JSON.stringify(lscan.clipped.slice(0, 6))}`);
  if (lscan.docScrollWidth > 1440)
    launcherFailures.push(`LAUNCHER-OVERFLOW: 文档横向溢出 scrollWidth=${lscan.docScrollWidth} > 1440`);
  if (launcherExternalRequests.length > 0)
    launcherFailures.push(`LAUNCHER-NETWORK: fixture 页出现外部请求 ${JSON.stringify(launcherExternalRequests.slice(0, 6))}`);

  // launcher 页截图（1440×900 视口 + 全页）→ 卡目录工件
  const launcherViewportShot = resolve(launcherScreensDir, "launcher-viewport-1440x900.png");
  const launcherFullShot = resolve(launcherScreensDir, "launcher-full.png");
  await page.screenshot({ path: launcherViewportShot, type: "png" });
  await page.screenshot({ path: launcherFullShot, type: "png", fullPage: true });
  // UI-SPRITE-MOUNT-1（361）：本卡工件另存（345 路径不变）
  const uispriteLauncherShot = resolve(spriteMountScreensDir, "launcher-fixture-viewport-1440x900.png");
  await page.screenshot({ path: uispriteLauncherShot, type: "png" });
  // UI-MSG-SHADOWBOX-1（362）：本卡工件另存（345/361 路径不变）
  const shadowboxLauncherViewport = resolve(shadowboxScreensDir, "launcher-fixture-viewport-1440x900.png");
  const shadowboxLauncherFull = resolve(shadowboxScreensDir, "launcher-fixture-full.png");
  await page.screenshot({ path: shadowboxLauncherViewport, type: "png" });
  await page.screenshot({ path: shadowboxLauncherFull, type: "png", fullPage: true });
  // UI-REC-TAPE-1（365）：本卡工件——磁带头像特写（recents 区+单徽）+ 整面另存
  //（345/361/362 路径不变）
  const recTapeRecentsShot = resolve(recTapeScreensDir, "launcher-recents-tape-closeup.png");
  await page.locator("[data-launcher-recents]").first().screenshot({ path: recTapeRecentsShot });
  const recTapeBadgeShot = resolve(recTapeScreensDir, "launcher-tape-badge-closeup.png");
  await page.locator("[data-tape-card]").first().screenshot({ path: recTapeBadgeShot });
  const recTapeLauncherViewport = resolve(recTapeScreensDir, "launcher-fixture-viewport-1440x900.png");
  const recTapeLauncherFull = resolve(recTapeScreensDir, "launcher-fixture-full.png");
  await page.screenshot({ path: recTapeLauncherViewport, type: "png" });
  await page.screenshot({ path: recTapeLauncherFull, type: "png", fullPage: true });

  const launcherReport = {
    run: "UI-LAUNCHER-1 launcher render smoke",
    date: new Date().toISOString(),
    url: launcherUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: launcherExternalRequests.length,
    dom: ldom,
    textContrastMin: lscan.textMin,
    graphicChecks: lscan.graphics.length,
    graphicMinRatio: Math.min(...lscan.graphics.map((g) => g.ratio)),
    clipIssues: lscan.clipped,
    docScrollWidth: lscan.docScrollWidth,
    fontTooSmall: lscan.tooSmall,
    failures: launcherFailures,
    notes: launcherNotes,
    screenshots: [launcherViewportShot, launcherFullShot],
    foundationReport: reportPath,
    result: launcherFailures.length === 0 ? "PASS" : "FAIL",
  };
  const launcherReportPath = resolve(launcherOutDir, "render-smoke-launcher-report.json");
  writeFileSync(launcherReportPath, JSON.stringify(launcherReport, null, 2), "utf-8");

  // ---- 8. UI-PROJECT-1（346）：工程内主窗 fixture 页渲染烟测 ----
  // gallery.html?surface=project 全离线 fixture 渲染（零真实端点请求）；
  // 断言：上下文头（i-project+工程名，无 i-vit）/消息流/宏卡四态/快照回执与撤销
  // 留痕/轨迹四态/输入四态/A-B 四态/上下文错误态 + 对比度/字号/裁切扫描 + 截图。
  const projectFailures = [];
  const projectNotes = [];
  mkdirSync(projectScreensDir, { recursive: true });
  const projectUrl = `${galleryUrl}?surface=project`;
  const projectRequests = [];
  const onProjectRequest = (r) => projectRequests.push(r.url());
  page.on("request", onProjectRequest);
  await page.goto(projectUrl, { waitUntil: "networkidle" });
  await page.waitForSelector("[data-project-root]");
  await page.waitForTimeout(200);
  const projectOrigin = new URL(page.url()).origin;
  const projectExternalRequests = projectRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(projectOrigin);
  });
  page.off("request", onProjectRequest);
  projectNotes.push(`projectUrl=${projectUrl}`);

  const pdDom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    // 就绪全尺寸样例 = DOM 中首个 project root；样例计数只在该 root 内取。
    const rootEl = $("[data-project-root]");
    const within = (sel) => [...(rootEl?.querySelectorAll(sel) ?? [])];
    const titlebar = rootEl?.querySelector("[data-project-titlebar]") ?? null;
    const out = {};
    out.rootState = rootEl?.getAttribute("data-project-state") ?? "(missing)";
    out.contextSource = rootEl?.getAttribute("data-project-context-source") ?? "(missing)";
    out.fixtureNotices = {
      page: !!$('[data-fixture="notice"]'),
      surface: !!$('[data-fixture="project-surface"]'),
    };
    out.titlebarPresent = !!titlebar;
    out.contextName = titlebar?.querySelector("[data-project-context-name]")?.getAttribute("data-project-context-name") ?? "";
    // V 标纪律查全文档任何 project 标题栏；badge 计数只取首个 root 的标题栏。
    out.titlebarVitUse = $$("[data-project-titlebar] use[href='#i-vit']").length;
    out.titlebarProjectBadge = titlebar?.querySelectorAll("[data-project-badge]").length ?? 0;
    out.titlebarDetail = titlebar?.querySelector(".v5-project-titlebar-detail")?.textContent ?? "";
    out.threadPresent = !!$("[data-project-thread]");
    out.threadScrollDeclared = $$("[data-project-thread][data-scroll-intentional='thread']").length;
    out.messageAuthors = $$("[data-message-author]").map((e) => e.getAttribute("data-message-author"));
    out.macroStates = $$("[data-macro-state]").map((e) => e.getAttribute("data-macro-state"));
    out.appliedFlags = $$("[data-macro-state='applied']").length;
    out.failedReasons = $$(".v5-macro-reason").length;
    out.retryButtons = $$("[data-macro-state='failed'] .v5-btn").map((b) => b.textContent?.trim() ?? "");
    out.statusCardStates = $$("[data-status-card-state]").map((e) => e.getAttribute("data-status-card-state"));
    out.trajIdle = $$("[data-project-trajectory-state='idle']").length;
    out.snapshotReceipts = $$("[data-snapshot-receipt]").length;
    out.snapshotUndone = $$("[data-project-snapshot-undone]").length;
    out.abStates = $$("[data-project-ab-state]").map((e) => e.getAttribute("data-project-ab-state"));
    out.abReadyLabels = $$("[data-project-ab-state='ready'] .v5-project-ab-label").map((e) => e.textContent?.trim() ?? "");
    out.composerStates = $$("[data-project-composer-state]").map((e) => e.getAttribute("data-project-composer-state"));
    out.composerPlaceholders = $$("[data-project-composer-state='disabled'] input").map((e) => e.getAttribute("placeholder") ?? "");
    out.busyPlaceholders = $$("[data-project-composer-state='replying'] input").map((e) => e.getAttribute("placeholder") ?? "");
    out.contextError = !!$("[data-project-context-error]");
    out.contextRetry = $$("[data-project-retry]").length;
    out.appliedWithoutSelection = $$("[data-macro-state='applied']").filter(
      (el) => !el.querySelector(".v5-macro-option.is-selected")
    ).length;
    // UI-SPRITE-MOUNT-1（361）：sprite 图标实件计数（标题栏 ProjectBadge/宏卡/输入区 Icon）
    out.iconElements = $$("svg.v5-icon[data-graphic='icon']").length;
    // UI-MSG-SHADOWBOX-1（362）：工程面用户消息阴影框 computed 断言数据（与 launcher
    // 同款 1px 灰边+柔影；--vit 无框负断言数据）。
    const msgFrameOf = (el) => {
      if (!el) return null;
      const cs = getComputedStyle(el);
      return {
        alignSelf: cs.alignSelf,
        textAlign: cs.textAlign,
        borderStyle: cs.borderTopStyle,
        borderWidth: cs.borderTopWidth,
        boxShadow: cs.boxShadow,
        backgroundColor: cs.backgroundColor,
        paddingTop: cs.paddingTop,
        maxWidth: cs.maxWidth,
      };
    };
    const projectUserMsgs = within(".v5-message--user");
    const projectVitMsgs = within(".v5-message--vit");
    out.userMsgCount = projectUserMsgs.length;
    out.userMsgFrame = msgFrameOf(projectUserMsgs[0] ?? null);
    out.vitMsgFrame = msgFrameOf(projectVitMsgs[0] ?? null);
    return out;
  });

  const projectAssert = (name, ok, detail) => {
    if (!ok) projectFailures.push(`PROJECT: ${name} — ${detail}`);
  };
  const pStateSet = (arr) => new Set(arr);

  projectAssert("surface root ready", pdDom.rootState === "ready", pdDom.rootState);
  projectAssert(
    "fixture 标注（页面 + surface）",
    pdDom.fixtureNotices.page && pdDom.fixtureNotices.surface,
    JSON.stringify(pdDom.fixtureNotices)
  );
  projectAssert(
    "标题栏 = i-project + 工程名（V 品牌标不进标题栏）",
    pdDom.titlebarPresent &&
      pdDom.contextName.includes("fixture") &&
      pdDom.titlebarVitUse === 0 &&
      pdDom.titlebarProjectBadge === 1,
    `name=${pdDom.contextName} vitUse=${pdDom.titlebarVitUse} badge=${pdDom.titlebarProjectBadge}`
  );
  projectAssert("上下文行 ≤2 项元信息", pdDom.titlebarDetail.length > 0 && !pdDom.titlebarDetail.includes("·"), pdDom.titlebarDetail);
  projectAssert(
    "线程滚动区声明（overflow-y:auto 必须带 data-scroll-intentional）",
    pdDom.threadPresent && pdDom.threadScrollDeclared >= 1,
    `thread=${pdDom.threadPresent} declared=${pdDom.threadScrollDeclared}`
  );
  projectAssert("消息流在卷（user+vit）", pStateSet(pdDom.messageAuthors).has("user") && pStateSet(pdDom.messageAuthors).has("vit"), JSON.stringify(pdDom.messageAuthors));
  // UI-MSG-SHADOWBOX-1（362）：工程面用户消息阴影框标识（computed 边框+柔影非空，防回归）
  const projectBoxShadowPresent = (v) => typeof v === "string" && v !== "" && v !== "none";
  const projectAlignEnd = (v) => typeof v === "string" && /^(flex|flow|self)-end$/.test(v);
  projectAssert(
    "用户消息阴影框标识（边框 solid ≥1px + 柔影非空 + 右对齐维持，与 launcher 同款）",
    pdDom.userMsgCount >= 1 &&
      pdDom.userMsgFrame &&
      pdDom.userMsgFrame.borderStyle === "solid" &&
      parseFloat(pdDom.userMsgFrame.borderWidth) >= 1 &&
      projectBoxShadowPresent(pdDom.userMsgFrame.boxShadow) &&
      projectAlignEnd(pdDom.userMsgFrame.alignSelf) &&
      pdDom.userMsgFrame.textAlign === "right",
    `count=${pdDom.userMsgCount} frame=${JSON.stringify(pdDom.userMsgFrame)}`
  );
  projectAssert(
    "Vit 消息维持无框（无边框+无阴影，用户裁定仅用户消息加标识）",
    pdDom.vitMsgFrame &&
      (pdDom.vitMsgFrame.borderStyle === "none" ||
        parseFloat(pdDom.vitMsgFrame.borderWidth) === 0) &&
      !projectBoxShadowPresent(pdDom.vitMsgFrame.boxShadow),
    `frame=${JSON.stringify(pdDom.vitMsgFrame)}`
  );
  projectAssert(
    "宏卡四态",
    pStateSet(pdDom.macroStates).size === 4 &&
      ["default", "auditioning", "applied", "failed"].every((s) => pStateSet(pdDom.macroStates).has(s)),
    JSON.stringify(pdDom.macroStates)
  );
  projectAssert("已应用样例在卷（可撤销语义）", pdDom.appliedFlags >= 1, `applied=${pdDom.appliedFlags}`);
  projectAssert(
    "失败样例带原因与重试（保留未应用事实）",
    pdDom.failedReasons >= 1 && pdDom.retryButtons.some((t) => t.includes("重试")),
    `reasons=${pdDom.failedReasons} retries=${JSON.stringify(pdDom.retryButtons)}`
  );
  projectAssert(
    "无伪造已应用：applied 卡必须带选中选项",
    pdDom.appliedWithoutSelection === 0,
    `appliedWithoutSelection=${pdDom.appliedWithoutSelection}`
  );
  projectAssert(
    "轨迹四态（running/completed/failed + idle 行）",
    ["running", "completed", "failed"].every((s) => pStateSet(pdDom.statusCardStates).has(s)) && pdDom.trajIdle >= 1,
    `cards=${JSON.stringify(pdDom.statusCardStates)} idle=${pdDom.trajIdle}`
  );
  projectAssert("快照回执在卷", pdDom.snapshotReceipts >= 1, `receipts=${pdDom.snapshotReceipts}`);
  projectAssert("撤销留痕行在卷", pdDom.snapshotUndone >= 1, `undone=${pdDom.snapshotUndone}`);
  projectAssert(
    "A/B 四态（idle/preparing/ready/failed）",
    pStateSet(pdDom.abStates).size === 4 &&
      ["idle", "preparing", "ready", "failed"].every((s) => pStateSet(pdDom.abStates).has(s)),
    JSON.stringify(pdDom.abStates)
  );
  projectAssert(
    "A/B ready 绑定真实渲染引用语义（就绪标签，不伪造播放）",
    pdDom.abReadyLabels.some((t) => t.includes("已就绪")),
    JSON.stringify(pdDom.abReadyLabels)
  );
  projectAssert(
    "输入四态（default/focus/disabled/replying）",
    pStateSet(pdDom.composerStates).size === 4 &&
      ["default", "focus", "disabled", "replying"].every((s) => pStateSet(pdDom.composerStates).has(s)),
    JSON.stringify(pdDom.composerStates)
  );
  projectAssert(
    "禁用/回复中占位文案（装载完成后可继续输入 / Vit 正在回复…）",
    pdDom.composerPlaceholders.some((t) => t.includes("继续输入")) &&
      pdDom.busyPlaceholders.some((t) => t.includes("正在回复")),
    `disabled=${JSON.stringify(pdDom.composerPlaceholders)} busy=${JSON.stringify(pdDom.busyPlaceholders)}`
  );
  projectAssert("上下文错误态 + 重试", pdDom.contextError && pdDom.contextRetry >= 1, `error=${pdDom.contextError} retry=${pdDom.contextRetry}`);
  // UI-SPRITE-MOUNT-1（361）：图标实件 ≥1 + 图形检查集合非空（去空转）
  projectAssert(
    "sprite 图标实件 ≥1",
    (pdDom.iconElements ?? 0) >= 1,
    `iconElements=${pdDom.iconElements}`
  );

  const pscan = await scanFn();
  const projectContrastAssert = (name, ok, detail) => {
    if (!ok) projectFailures.push(`PROJECT-CONTRAST: ${name} — ${detail}`);
  };
  projectContrastAssert("正文 ≥4.5:1", pscan.text.length === 0, JSON.stringify(pscan.text.slice(0, 6)));
  projectContrastAssert(
    "图形检查集合非空",
    pscan.graphics.length >= 1,
    `graphics=${pscan.graphics.length}`
  );
  projectContrastAssert(
    "图形 ≥3:1",
    !pscan.graphicsFail || pscan.graphicsFail.length === 0,
    JSON.stringify((pscan.graphicsFail ?? []).slice(0, 6))
  );
  projectContrastAssert("最小字号 ≥13px", pscan.tooSmall.length === 0, JSON.stringify(pscan.tooSmall.slice(0, 6)));
  if (pscan.clipped.length > 0)
    projectFailures.push(`PROJECT-CLIP: 裁切/溢出 ${JSON.stringify(pscan.clipped.slice(0, 6))}`);
  if (pscan.docScrollWidth > 1440)
    projectFailures.push(`PROJECT-OVERFLOW: 文档横向溢出 scrollWidth=${pscan.docScrollWidth} > 1440`);
  if (projectExternalRequests.length > 0)
    projectFailures.push(`PROJECT-NETWORK: fixture 页出现外部请求 ${JSON.stringify(projectExternalRequests.slice(0, 6))}`);

  // project 页截图（1440×900 视口 + 全页）→ 卡目录工件
  const projectViewportShot = resolve(projectScreensDir, "project-viewport-1440x900.png");
  const projectFullShot = resolve(projectScreensDir, "project-full.png");
  await page.screenshot({ path: projectViewportShot, type: "png" });
  await page.screenshot({ path: projectFullShot, type: "png", fullPage: true });
  // UI-SPRITE-MOUNT-1（361）：本卡工件另存（346 路径不变）
  const uispriteProjectShot = resolve(spriteMountScreensDir, "project-fixture-viewport-1440x900.png");
  await page.screenshot({ path: uispriteProjectShot, type: "png" });
  // UI-MSG-SHADOWBOX-1（362）：本卡工件另存（346/361 路径不变）
  const shadowboxProjectViewport = resolve(shadowboxScreensDir, "project-fixture-viewport-1440x900.png");
  const shadowboxProjectFull = resolve(shadowboxScreensDir, "project-fixture-full.png");
  await page.screenshot({ path: shadowboxProjectViewport, type: "png" });
  await page.screenshot({ path: shadowboxProjectFull, type: "png", fullPage: true });

  const projectReport = {
    run: "UI-PROJECT-1 project render smoke",
    date: new Date().toISOString(),
    url: projectUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: projectExternalRequests.length,
    dom: pdDom,
    textContrastMin: pscan.textMin,
    graphicChecks: pscan.graphics.length,
    graphicMinRatio: Math.min(...pscan.graphics.map((g) => g.ratio)),
    clipIssues: pscan.clipped,
    docScrollWidth: pscan.docScrollWidth,
    fontTooSmall: pscan.tooSmall,
    failures: projectFailures,
    notes: projectNotes,
    screenshots: [projectViewportShot, projectFullShot],
    foundationReport: reportPath,
    launcherReport: launcherReportPath,
    result: projectFailures.length === 0 ? "PASS" : "FAIL",
  };
  const projectReportPath = resolve(projectOutDir, "render-smoke-project-report.json");
  writeFileSync(projectReportPath, JSON.stringify(projectReport, null, 2), "utf-8");

  // UI-MSG-SHADOWBOX-1（362）：用户消息阴影框两面断言汇总报告（launcher+project
  // computed frame 数据 + 两面 failures；result=两面阴影框断言与其余断言均零失败）。
  mkdirSync(shadowboxScreensDir, { recursive: true });
  const shadowboxFailures = [...launcherFailures, ...projectFailures];
  const shadowboxReport = {
    run: "UI-MSG-SHADOWBOX-1 user message shadowbox render smoke",
    date: new Date().toISOString(),
    ruling:
      "coord/decisions/2026-11-15-user-message-shadowbox-ruling.md",
    surfaces: {
      launcher: {
        url: launcherUrl,
        userMsgCount: ldom.userMsgCount,
        userMsgFrame: ldom.userMsgFrame,
        assistantMsgFrame: ldom.assistantMsgFrame,
      },
      project: {
        url: projectUrl,
        userMsgCount: pdDom.userMsgCount,
        userMsgFrame: pdDom.userMsgFrame,
        vitMsgFrame: pdDom.vitMsgFrame,
      },
    },
    failures: shadowboxFailures,
    screenshots: [
      shadowboxLauncherViewport,
      shadowboxLauncherFull,
      shadowboxProjectViewport,
      shadowboxProjectFull,
    ],
    foundationReports: { launcher: launcherReportPath, project: projectReportPath },
    result: shadowboxFailures.length === 0 ? "PASS" : "FAIL",
  };
  const shadowboxReportPath = resolve(shadowboxOutDir, "render-smoke-shadowbox-report.json");
  writeFileSync(shadowboxReportPath, JSON.stringify(shadowboxReport, null, 2), "utf-8");

  // ---- 9. UI-LOADING-1（347）：P2 装载生命周期 fixture 页渲染烟测 ----
  // gallery.html?surface=loading 全离线 fixture 渲染（零真实端点请求）；
  // 断言：状态卡四态/三步轨迹 ≤3/磁带带量三帧/完成回执+轨迹展开/错误（重试）
  // /中断（重新打开）/装载门输入禁用-恢复/无假倒计时文案 + 对比度/字号/裁切
  // 扫描 + 截图；工件落 coord/runs/UI-LOADING-1/{render-smoke-loading-report.json, screens/*.png}。
  const loadingFailures = [];
  const loadingNotes = [];
  const loadingOutDir = runArtifactDir("UI-LOADING-1");
  const loadingScreensDir = resolve(loadingOutDir, "screens");
  mkdirSync(loadingScreensDir, { recursive: true });
  const loadingUrl = `${galleryUrl}?surface=loading`;
  const loadingRequests = [];
  const onLoadingRequest = (r) => loadingRequests.push(r.url());
  page.on("request", onLoadingRequest);
  await page.goto(loadingUrl, { waitUntil: "networkidle" });
  await page.waitForSelector("[data-gallery-page='loading']");
  await page.waitForTimeout(200);
  const loadingOrigin = new URL(page.url()).origin;
  const loadingExternalRequests = loadingRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(loadingOrigin);
  });
  page.off("request", onLoadingRequest);
  loadingNotes.push(`loadingUrl=${loadingUrl}`);

  const ldDom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    const out = {};
    out.fixtureNotice = !!$('[data-fixture="notice"]');
    out.pagePresent = !!$("[data-gallery-page='loading']");
    out.cardPhases = $$("[data-loading-card] > [data-loading-phase], section[data-loading-phase]").map((e) =>
      e.getAttribute("data-loading-phase")
    );
    out.cards = $$("[data-loading-card]").length;
    out.currentSteps = $$("section[data-loading-phase='loading'] [data-loading-step-status='current']").length;
    out.doneSteps = $$("section[data-loading-phase='loading'] [data-loading-step-status='done']").length;
    // 磁带带量帧（data-loading-tape-l/r 属性）
    out.tapeFrames = $$("[data-loading-tape]").map((e) => `${e.getAttribute("data-loading-tape-l")}/${e.getAttribute("data-loading-tape-r")}`);
    out.tapeSvgCount = $$("[data-loading-tape] svg").length;
    out.receipts = $$("section[data-loading-phase='completed']").length;
    out.receiptTexts = $$("section[data-loading-phase='completed'] [data-loading-title]").map((e) => e.textContent?.trim() ?? "");
    out.histories = $$("[data-loading-history]").length;
    out.failureReasons = $$("[data-loading-failure-reason]").map((e) => e.textContent?.trim() ?? "");
    out.retryButtons = $$("[data-loading-retry]").map((b) => b.textContent?.trim() ?? "");
    // 装载门：error 态 children 不渲染（禁用）；ok 态 composer 在场（恢复）
    out.gateStates = $$("[data-loading-gate]").map((e) => e.getAttribute("data-loading-gate-state"));
    out.gateHiddenChildren = $$("[data-gate-child-hidden]").length;
    out.gateComposer = $$("[data-loading-gate-state='ok'] [data-project-composer]").length;
    out.inputDisabledFlags = $$("section[data-loading-phase='loading'][data-loading-input-disabled='true']").length;
    // 无假倒计时：页面文本不出现预计/剩余/倒计时
    out.countdownText = $$("body *").filter((el) => el.children.length === 0 && /预计|剩余|倒计时/.test(el.textContent ?? "")).length;
    out.inputDisabledSample = !!$("[data-project-composer-state='disabled']");
    // UI-SPRITE-MOUNT-1（361）：sprite 图标实件计数（done 步骤/完成回执 Icon）
    out.iconElements = $$("svg.v5-icon[data-graphic='icon']").length;
    return out;
  });

  const loadingAssert = (name, ok, detail) => {
    if (!ok) loadingFailures.push(`LOADING: ${name} — ${detail}`);
  };
  const lSet = (arr) => new Set(arr);

  loadingAssert("fixture 标注在卷", ldDom.fixtureNotice && ldDom.pagePresent, `notice=${ldDom.fixtureNotice} page=${ldDom.pagePresent}`);
  loadingAssert(
    "状态卡四态（loading/completed/failed/interrupted）",
    ["loading", "completed", "failed", "interrupted"].every((s) => lSet(ldDom.cardPhases).has(s)),
    JSON.stringify(ldDom.cardPhases)
  );
  loadingAssert(
    "三步轨迹样张（done×2 + current×1，同屏 ≤3）",
    ldDom.doneSteps === 2 && ldDom.currentSteps === 1,
    `done=${ldDom.doneSteps} current=${ldDom.currentSteps}`
  );
  loadingAssert(
    "磁带带量三帧（待机 1.00/0.20 · 进行 0.49/0.71 · 完成 0.20/1.00）",
    lSet(ldDom.tapeFrames).has("1.00/0.20") && lSet(ldDom.tapeFrames).has("0.49/0.71") && lSet(ldDom.tapeFrames).has("0.20/1.00"),
    JSON.stringify(ldDom.tapeFrames)
  );
  loadingAssert("磁带 SVG 实件在场（tapeSVG 结构）", ldDom.tapeSvgCount >= 3, `svg=${ldDom.tapeSvgCount} cards=${ldDom.cards}`);
  loadingAssert("完成回执在卷（已打开《…》文案）", ldDom.receipts >= 1 && ldDom.receiptTexts.some((t) => t.includes("已打开《")), JSON.stringify(ldDom.receiptTexts));
  loadingAssert("完成轨迹可展开（details）", ldDom.histories >= 1, `histories=${ldDom.histories}`);
  loadingAssert(
    "错误路径：原因+重试入口（不只测顺利完成）",
    ldDom.failureReasons.length >= 2 && ldDom.retryButtons.some((t) => t.includes("重试")) && ldDom.retryButtons.some((t) => t.includes("重新打开")),
    `reasons=${JSON.stringify(ldDom.failureReasons)} retries=${JSON.stringify(ldDom.retryButtons)}`
  );
  loadingAssert(
    "装载门：error=children 不渲染（输入禁用）；ok=composer 在场（恢复）",
    lSet(ldDom.gateStates).has("error") && lSet(ldDom.gateStates).has("ok") && ldDom.gateHiddenChildren === 0 && ldDom.gateComposer >= 1,
    `gates=${JSON.stringify(ldDom.gateStates)} hidden=${ldDom.gateHiddenChildren} composer=${ldDom.gateComposer}`
  );
  loadingAssert("装载中输入禁用声明在卷（data-loading-input-disabled）", ldDom.inputDisabledFlags >= 1, `flags=${ldDom.inputDisabledFlags}`);
  loadingAssert("无假倒计时文案（预计/剩余/倒计时）", ldDom.countdownText === 0, `countdown=${ldDom.countdownText}`);
  // UI-SPRITE-MOUNT-1（361）：图标实件 ≥1 + 图形检查集合非空（去空转）
  loadingAssert(
    "sprite 图标实件 ≥1",
    (ldDom.iconElements ?? 0) >= 1,
    `iconElements=${ldDom.iconElements}`
  );

  const ldscan = await scanFn();
  const loadingContrastAssert = (name, ok, detail) => {
    if (!ok) loadingFailures.push(`LOADING-CONTRAST: ${name} — ${detail}`);
  };
  loadingContrastAssert("正文 ≥4.5:1", ldscan.text.length === 0, JSON.stringify(ldscan.text.slice(0, 6)));
  loadingContrastAssert(
    "图形检查集合非空",
    ldscan.graphics.length >= 1,
    `graphics=${ldscan.graphics.length}`
  );
  loadingContrastAssert(
    "图形 ≥3:1",
    !ldscan.graphicsFail || ldscan.graphicsFail.length === 0,
    JSON.stringify((ldscan.graphicsFail ?? []).slice(0, 6))
  );
  loadingContrastAssert("最小字号 ≥13px", ldscan.tooSmall.length === 0, JSON.stringify(ldscan.tooSmall.slice(0, 6)));
  if (ldscan.clipped.length > 0)
    loadingFailures.push(`LOADING-CLIP: 裁切/溢出 ${JSON.stringify(ldscan.clipped.slice(0, 6))}`);
  if (ldscan.docScrollWidth > 1440)
    loadingFailures.push(`LOADING-OVERFLOW: 文档横向溢出 scrollWidth=${ldscan.docScrollWidth} > 1440`);
  if (loadingExternalRequests.length > 0)
    loadingFailures.push(`LOADING-NETWORK: fixture 页出现外部请求 ${JSON.stringify(loadingExternalRequests.slice(0, 6))}`);

  // loading 页截图（1440×900 视口 + 全页）→ 卡目录工件
  const loadingViewportShot = resolve(loadingScreensDir, "loading-viewport-1440x900.png");
  const loadingFullShot = resolve(loadingScreensDir, "loading-full.png");
  await page.screenshot({ path: loadingViewportShot, type: "png" });
  await page.screenshot({ path: loadingFullShot, type: "png", fullPage: true });

  const loadingReport = {
    run: "UI-LOADING-1 loading render smoke",
    date: new Date().toISOString(),
    url: loadingUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: loadingExternalRequests.length,
    dom: ldDom,
    textContrastMin: ldscan.textMin,
    graphicChecks: ldscan.graphics.length,
    graphicMinRatio: Math.min(...ldscan.graphics.map((g) => g.ratio)),
    clipIssues: ldscan.clipped,
    docScrollWidth: ldscan.docScrollWidth,
    fontTooSmall: ldscan.tooSmall,
    failures: loadingFailures,
    notes: loadingNotes,
    screenshots: [loadingViewportShot, loadingFullShot],
    foundationReport: reportPath,
    launcherReport: launcherReportPath,
    projectReport: projectReportPath,
    result: loadingFailures.length === 0 ? "PASS" : "FAIL",
  };
  const loadingReportPath = resolve(loadingOutDir, "render-smoke-loading-report.json");
  writeFileSync(loadingReportPath, JSON.stringify(loadingReport, null, 2), "utf-8");

  // ---- 10. UI-VISUAL-FIDELITY-1：多分辨率 live 形态渲染断言 ----
  // 背景：宿主窗口尺寸=96%/94% 夹取+用户 DPI（agent_chat_window.gd，SHELL 域移交）；
  // webui 侧承诺=窗口尺寸不确定时不裁切、输入区/建议始终可达、线程内滚动兜底。
  // 视口组：1440×900@1（样图基准）/ 1920×1080@1 / 1536×864@1.25（Windows 125%
  // 缩放等价）/ 1280×720@1.5（Windows 150% 缩放等价）。
  // 断言面（每视口 × launcher-live / project-live）：①文档无横向溢出 ②无未声明
  // 裁切容器 ③输入框 bounding rect 在视口内（launcher 另含首条建议卡）④正文对比度
  // /最小字号扫描 ⑤零外部请求 ⑥fixture 标注在卷（surface root data-fixture）。
  // 工件：coord/runs/UI-VISUAL-FIDELITY-1/{render-smoke-fidelity-report.json, screens/}。
  // 既有 344/345/346/347 断言与工件路径不变。
  const fidelityOutDir = runArtifactDir("UI-VISUAL-FIDELITY-1");
  const fidelityScreensDir = resolve(fidelityOutDir, "screens");
  mkdirSync(fidelityScreensDir, { recursive: true });
  const fidelityViewports = [
    { label: "1440x900@1", width: 1440, height: 900, deviceScaleFactor: 1 },
    { label: "1920x1080@1", width: 1920, height: 1080, deviceScaleFactor: 1 },
    { label: "1536x864@1.25", width: 1536, height: 864, deviceScaleFactor: 1.25 },
    { label: "1280x720@1.5", width: 1280, height: 720, deviceScaleFactor: 1.5 },
  ];
  const fidelitySurfaces = [
    {
      key: "launcher-live",
      url: `${galleryUrl}?surface=launcher-live`,
      waitSelector: "[data-launcher-root]",
      fixtureAttr: '[data-fixture="converged-launcher"]',
      visibilitySelectors: ["[data-launcher-input] textarea", "[data-launcher-suggestion]"],
    },
    {
      key: "project-live",
      url: `${galleryUrl}?surface=project-live`,
      waitSelector: "[data-project-root]",
      fixtureAttr: '[data-fixture="project-surface"]',
      visibilitySelectors: ["[data-project-composer] input"],
    },
  ];
  const fidelityFailures = [];
  const fidelityResults = [];
  for (const vp of fidelityViewports) {
    const vpContext = await browser.newContext({
      viewport: { width: vp.width, height: vp.height },
      deviceScaleFactor: vp.deviceScaleFactor,
      reducedMotion: "reduce",
    });
    const vpPage = await vpContext.newPage();
    const vpRequests = [];
    vpPage.on("request", (r) => vpRequests.push(r.url()));
    for (const surf of fidelitySurfaces) {
      const surfFailures = [];
      vpRequests.length = 0;
      await vpPage.goto(surf.url, { waitUntil: "networkidle" });
      await vpPage.waitForSelector(surf.waitSelector);
      await vpPage.waitForTimeout(200);
      const vpOrigin = new URL(vpPage.url()).origin;
      const vpExternal = vpRequests.filter((u) => {
        if (u.startsWith("data:") || u.startsWith("blob:")) return false;
        return !u.startsWith(vpOrigin);
      });

      // ①文档横向溢出 ②裁切容器 ④对比度/字号（同一扫描函数，live 形态页）
      const fscan = await scanFn(vpPage);
      if (fscan.docScrollWidth > vp.width) {
        surfFailures.push(`docScrollWidth=${fscan.docScrollWidth} > ${vp.width}`);
      }
      if (fscan.clipped.length > 0) {
        surfFailures.push(`clip=${JSON.stringify(fscan.clipped.slice(0, 4))}`);
      }
      if (fscan.text.length > 0) {
        surfFailures.push(`contrast=${JSON.stringify(fscan.text.slice(0, 4))}`);
      }
      if (fscan.tooSmall.length > 0) {
        surfFailures.push(`tooSmall=${JSON.stringify(fscan.tooSmall.slice(0, 4))}`);
      }
      // UI-SPRITE-MOUNT-1（361）：live 形态面同验——图标实件 ≥1 + 图形检查集合非空
      const fIcons = await vpPage.evaluate(
        () => document.querySelectorAll("svg.v5-icon[data-graphic='icon']").length
      );
      const fTapeCards = await vpPage.locator(".v5-converged-launcher [data-tape-card]").count();
      if (surf.key === "launcher-live" ? fTapeCards !== 3 : fIcons < 1) {
        surfFailures.push(surf.key === "launcher-live"
          ? `tapeCardElements=${fTapeCards} != 3（收敛壳实件）`
          : `iconElements=${fIcons} < 1`);
      }
      if (fscan.graphics.length < 1) {
        surfFailures.push(`graphics=${fscan.graphics.length}（图形对比度检查集合为空）`);
      }
      if (vpExternal.length > 0) {
        surfFailures.push(`external=${JSON.stringify(vpExternal.slice(0, 4))}`);
      }

      // ③关键控件在视口内 + ⑥fixture 标注（surface root）
      const vis = await vpPage.evaluate(
        (sels) => {
          const rectOf = (sel) => {
            const el = document.querySelector(sel);
            if (!el) return null;
            const r = el.getBoundingClientRect();
            return { top: r.top, bottom: r.bottom, left: r.left, right: r.right };
          };
          return {
            fixtureMarked: !!document.querySelector('[data-gallery-page]') &&
              !!document.querySelector(sels.fixtureAttr),
            rects: sels.visibilitySelectors.map((sel) => ({ sel, rect: rectOf(sel) })),
            vw: window.innerWidth,
            vh: window.innerHeight,
          };
        },
        { fixtureAttr: surf.fixtureAttr, visibilitySelectors: surf.visibilitySelectors }
      );
      if (!vis.fixtureMarked) surfFailures.push("fixture 标注缺失（surface root data-fixture）");
      for (const { sel, rect } of vis.rects) {
        if (!rect) {
          surfFailures.push(`viewport 可见性：${sel} 不在 DOM`);
          continue;
        }
        const inside =
          rect.top >= -1 && rect.bottom <= vis.vh + 1 && rect.left >= -1 && rect.right <= vis.vw + 1;
        if (!inside) {
          surfFailures.push(
            `viewport 可见性：${sel} rect=${JSON.stringify(rect)} 超出 ${vis.vw}x${vis.vh}`
          );
        }
      }

      // 截图（每视口 × surface 一张）
      const shot = resolve(fidelityScreensDir, `fidelity-${surf.key}-${vp.label.replace(/[.@]/g, "")}.png`);
      await vpPage.screenshot({ path: shot, type: "png" });

      for (const f of surfFailures) {
        fidelityFailures.push(`FIDELITY[${surf.key} @ ${vp.label}]: ${f}`);
      }
      fidelityResults.push({
        surface: surf.key,
        viewport: vp.label,
        docScrollWidth: fscan.docScrollWidth,
        clipIssues: fscan.clipped,
        textContrastMin: fscan.textMin,
        tooSmall: fscan.tooSmall,
        iconElements: fIcons,
        tapeCardElements: fTapeCards,
        graphicChecks: fscan.graphics.length,
        externalRequests: vpExternal,
        visibilityRects: vis.rects,
        screenshot: shot,
        failures: surfFailures,
        result: surfFailures.length === 0 ? "PASS" : "FAIL",
      });
    }
    await vpContext.close();
  }
  const fidelityReport = {
    run: "UI-VISUAL-FIDELITY-1 multi-resolution fidelity smoke",
    date: new Date().toISOString(),
    viewports: fidelityViewports,
    surfaces: fidelitySurfaces.map((s) => s.key),
    results: fidelityResults,
    screenshotsDir: fidelityScreensDir,
    foundationReport: reportPath,
    launcherReport: launcherReportPath,
    projectReport: projectReportPath,
    loadingReport: loadingReportPath,
    failures: fidelityFailures,
    result: fidelityFailures.length === 0 ? "PASS" : "FAIL",
  };
  const fidelityReportPath = resolve(fidelityOutDir, "render-smoke-fidelity-report.json");
  writeFileSync(fidelityReportPath, JSON.stringify(fidelityReport, null, 2), "utf-8");

  // ---- 11. UI-SPRITE-MOUNT-1（361）：真实入口渲染烟测（index.html → src/main.tsx → App） ----
  // 背景：v5 sprite（DesignSprite + sprite.css）此前只在 gallery fixture 面挂载
  // （gallery/main.tsx 各面自挂），真实入口从不挂载 → 全应用 <use href="#i-*">
  // 落空（发送键黑方块/回复中无指示）；fixture 面烟测因自挂而无法拦截本缺陷。
  // 本段加载真实入口（离线：agent API 走同源相对路径，fetch 失败=错误态，
  // .app-shell 同步渲染不受影响），断言：
  //  ①.app-shell 渲染（真实入口可达）
  //  ②.v5-sprite 恰一次挂载（本卡修复面——挂载回归守卫）
  //  ③23 symbol 全在且 id 与 sprite.tsx 同源清单一致
  //  ④sprite.css 生效：.v5-sprite 计算样式 absolute + 0×0（不导入会退化为
  //    默认 300×150 裸 svg = 样式泄漏级故障）
  //  ⑤页面内所有 use[href^=#i-] 引用全部可解析（主 surface 为 lucide 内联
  //    图标体系，use 计数可为 0；>0 时逐一核对 symbol 存在）
  //  ⑥零外部请求（真实入口 API 走同源相对路径）
  // 工件：coord/runs/UI-SPRITE-MOUNT-1/{render-smoke-appentry-report.json,
  // screens/appentry-viewport-1440x900.png, screens/appentry-full.png}。
  const appFailures = [];
  const appNotes = [];
  mkdirSync(spriteMountScreensDir, { recursive: true });
  const appUrl = `${base.replace(/\/$/, "").replace("localhost", "127.0.0.1")}/`;
  appNotes.push(`appUrl=${appUrl}`);
  const appRequests = [];
  const onAppRequest = (r) => appRequests.push(r.url());
  page.on("request", onAppRequest);
  try {
    await page.goto(appUrl, { waitUntil: "domcontentloaded", timeout: 30000 });
    await page.waitForSelector(".app-shell", { timeout: 30000 });
    await page.waitForTimeout(300);
    const appOrigin = new URL(page.url()).origin;
    const appExternalRequests = appRequests.filter((u) => {
      if (u.startsWith("data:") || u.startsWith("blob:")) return false;
      return !u.startsWith(appOrigin);
    });
    const appDom = await page.evaluate((ids) => {
      const $ = (sel) => document.querySelector(sel);
      const $$ = (sel) => [...document.querySelectorAll(sel)];
      const sprite = $(".v5-sprite");
      const out = {};
      out.appShellPresent = !!$(".app-shell");
      out.spriteCount = $$(".v5-sprite").length;
      out.spriteMounted = !!sprite;
      out.symbolCount = sprite ? sprite.querySelectorAll("symbol").length : 0;
      out.symbolIdsInDom = sprite
        ? [...sprite.querySelectorAll("symbol")].map((s) => s.id).sort()
        : [];
      out.expectedIds = [...ids].sort();
      const cs = sprite ? getComputedStyle(sprite) : null;
      out.spriteCss = cs
        ? { position: cs.position, width: cs.width, height: cs.height, overflow: cs.overflow }
        : null;
      const uses = $$("use[href^='#i-']");
      out.spriteUseCount = uses.length;
      out.unresolvedUses = uses.filter((u) => {
        const id = (u.getAttribute("href") ?? "").slice(1);
        return !(sprite && sprite.querySelector(`symbol[id="${id}"]`));
      }).length;
      return out;
    }, SYMBOL_IDS);

    const appAssert = (name, ok, detail) => {
      if (!ok) appFailures.push(`APPENTRY: ${name} — ${detail}`);
    };
    appAssert("app-shell 渲染（真实入口离线可达）", appDom.appShellPresent, "缺 .app-shell");
    appAssert(
      ".v5-sprite 恰一次挂载（真实入口）",
      appDom.spriteCount === 1,
      `spriteCount=${appDom.spriteCount}`
    );
    appAssert(
      "23 symbols（真实入口）",
      appDom.symbolCount === 23 &&
        JSON.stringify(appDom.symbolIdsInDom) === JSON.stringify(appDom.expectedIds),
      `count=${appDom.symbolCount} ids=${JSON.stringify(appDom.symbolIdsInDom)}`
    );
    appAssert(
      "sprite.css 生效（absolute + 0×0，非裸 svg 300×150）",
      appDom.spriteCss?.position === "absolute" &&
        appDom.spriteCss?.width === "0px" &&
        appDom.spriteCss?.height === "0px",
      JSON.stringify(appDom.spriteCss)
    );
    appAssert(
      "use 引用全部可解析",
      appDom.unresolvedUses === 0,
      `unresolved=${appDom.unresolvedUses}/${appDom.spriteUseCount}`
    );
    appAssert(
      "零外部请求（真实入口 API 同源相对路径）",
      appExternalRequests.length === 0,
      JSON.stringify(appExternalRequests.slice(0, 6))
    );
    appNotes.push(`spriteUseCount=${appDom.spriteUseCount}（主 surface=lucide 内联体系，可为 0）`);

    const appViewportShot = resolve(spriteMountScreensDir, "appentry-viewport-1440x900.png");
    const appFullShot = resolve(spriteMountScreensDir, "appentry-full.png");
    await page.screenshot({ path: appViewportShot, type: "png" });
    await page.screenshot({ path: appFullShot, type: "png", fullPage: true });

    const appReport = {
      run: "UI-SPRITE-MOUNT-1 real entry render smoke",
      date: new Date().toISOString(),
      url: appUrl,
      viewport: "1440x900@1",
      externalRequestCount: appExternalRequests.length,
      externalRequests: appExternalRequests,
      dom: appDom,
      notes: appNotes,
      screenshots: [appViewportShot, appFullShot],
      fixtureReports: {
        foundation: reportPath,
        launcher: launcherReportPath,
        project: projectReportPath,
        loading: loadingReportPath,
        fidelity: fidelityReportPath,
      },
      result: appFailures.length === 0 ? "PASS" : "FAIL",
    };
    writeFileSync(
      resolve(spriteMountOutDir, "render-smoke-appentry-report.json"),
      JSON.stringify(appReport, null, 2),
      "utf-8"
    );
    console.log(`[test:render] appentryReport=${resolve(spriteMountOutDir, "render-smoke-appentry-report.json")}`);
    console.log(`[test:render] APPENTRY_RESULT=${appReport.result}`);
  } catch (err) {
    appFailures.push(`APPENTRY: 真实入口加载/断言异常 — ${String(err)}`);
    console.log(`[test:render] APPENTRY_RESULT=FAIL`);
  } finally {
    page.off("request", onAppRequest);
  }

  // ---- 12. UI-REC-TAPE-1（365）：进工程收起回归守卫（真实入口 surface 分发） ----
  // 用户裁定第 4 条前半（2026-11-15）：进工程后启动台面（含工程列表）整体卸载。
  // 机制已在（App.tsx surface 分发 subscribeEntrySurface → setSurface → 卸载
  // ConvergedLauncher），本段守卫防退化。驱动=生产路径：entrySurfaceBridge 订阅
  // chrome.webview "message"（宿主 vit_surface）；浏览器无宿主 webview →
  // addInitScript 注入桥 mock（只补宿主事件面，不改任何应用代码），再以真实
  // MessageEvent 分发 vit_surface——消费生产订阅/回执路径，非测试开关。
  // 断言：
  //  ① ?surface=launcher 直开语义保留：data-launcher-root 在场（含 drawer）
  //  ② vit_surface=project 分发后 React 取证回执 ack=project（ack 在场=React 真收
  //    在场证明，参照 entrySurfaceBridge 纪律）
  //  ③ 启动台标记零残留：root/drawer/recents/new/greeting/thread 全部卸载
  //  ④ 磁带整卡零残留：data-tape-card=0（随启动台卸载）
  //  ⑤ 工程面形态接管：data-loading-gate 在场（离线真实入口装载门渲染）
  //  ⑥ 负对照：桥不可用（无 webview mock）分发 vit_surface 不切换（诚实降级，
  //    343 不变量：surface 切换只走桥，禁止整页导航）
  const recTapeFailures = [];
  const recTapeNotes = [];
  const guardAssert = (name, ok, detail) => {
    if (!ok) recTapeFailures.push(`REC-TAPE-GUARD: ${name} — ${detail}`);
  };
  const guardCommon = {
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1,
    reducedMotion: "reduce",
  };
  const guardContext = await browser.newContext(guardCommon);
  await guardContext.addInitScript(() => {
    const acks = [];
    const listeners = [];
    window.chrome = {
      webview: {
        postMessage: (msg) => acks.push(msg),
        addEventListener: (type, listener) => {
          if (type === "message") listeners.push(listener);
        },
        removeEventListener: (type, listener) => {
          const i = listeners.indexOf(listener);
          if (i >= 0) listeners.splice(i, 1);
        },
      },
    };
    window.__vitSurfaceAcks = acks;
    window.__vitSurfaceListeners = listeners;
  });
  // 389：只替换 HTTP 数据，仍装配真实 App/ConvergedLauncher 与生产桥订阅。
  // 先证明磁带整卡实件在场，再分发切换，防止空列表令卸载负断言空过。
  const guardRecents = TAPE_FIXTURE_NAMES.map((name, i) => ({
    kind: "launcher_project", type: "project_open_candidate", id: `guard_fixture_${i}`,
    name, file_path: `D:/design-fixtures/guard-${i}.vit`, exists: true,
    launcher_directive: { action: "open_project", file_path: `D:/design-fixtures/guard-${i}.vit`, requires_governance: true },
  }));
  await guardContext.route("**/agent/launcher/greeting", (route) => route.fulfill({
    contentType: "application/json", body: JSON.stringify({ status: "ok", reply: "fixture greeting", recent_count: 3 }),
  }));
  await guardContext.route("**/agent/launcher/recent-projects", (route) => route.fulfill({
    contentType: "application/json", body: JSON.stringify({ status: "ok", project_result_cards: guardRecents }),
  }));
  const guardPage = await guardContext.newPage();
  const guardUrl = `${base.replace(/\/$/, "").replace("localhost", "127.0.0.1")}/?surface=launcher`;
  recTapeNotes.push(`guardUrl=${guardUrl}`);
  let guardBefore = null;
  let guardAfter = null;
  try {
    await guardPage.goto(guardUrl, { waitUntil: "domcontentloaded", timeout: 30000 });
    await guardPage.waitForSelector("[data-launcher-root]", { timeout: 30000 });
    // SHELL-ENTRY-RAIL-1（417）：live 入口的工程抽屉已门户迁入窗口级左栏
    // （data-entry-rail-slot），磁带整卡的 DOM 祖先不再是 .v5-converged-launcher——
    // 守卫改为按「rail 门户内的真实 drawer/磁带整卡」断言（仍是生产 App 装配面）。
    await guardPage.waitForSelector("[data-entry-rail] [data-launcher-drawer] [data-tape-card]", { timeout: 15000 });
    const before = await guardPage.evaluate(() => ({
      launcherRoot: !!document.querySelector("[data-launcher-root]"),
      convergedRoot: !!document.querySelector(".v5-converged-launcher[data-launcher-root]"),
      tapeCards: document.querySelectorAll("[data-tape-card]").length,
      drawer: !!document.querySelector("[data-launcher-drawer]"),
      listenerCount: (window.__vitSurfaceListeners ?? []).length,
    }));
    guardBefore = before;
    guardAssert(
      "?surface=launcher 直开语义保留（真实入口收敛壳 root 在场）",
      before.launcherRoot && before.convergedRoot,
      JSON.stringify(before)
    );
    guardAssert("启动台 drawer+3枚磁带整卡在场（卸载守卫前置）", before.drawer && before.tapeCards === 3, JSON.stringify(before));
    guardAssert(
      "桥 mock 订阅在场（entrySurfaceBridge 已挂 listener）",
      before.listenerCount >= 1,
      `listeners=${before.listenerCount}`
    );
    const beforeShot = resolve(recTapeScreensDir, "realentry-collapse-guard-before.png");
    await guardPage.screenshot({ path: beforeShot, type: "png" });

    // 生产路径分发：真实 MessageEvent + vit_surface=project（走订阅回调，无测试开关）
    await guardPage.evaluate(() => {
      const evt = new MessageEvent("message", { data: { type: "vit_surface", surface: "project" } });
      for (const l of window.__vitSurfaceListeners ?? []) l(evt);
    });
    await guardPage.waitForSelector("[data-launcher-root]", { state: "detached", timeout: 15000 });
    await guardPage.waitForSelector("[data-loading-gate]", { timeout: 15000 });
    await guardPage.waitForTimeout(300);
    guardAfter = await guardPage.evaluate(() => ({
      acks: window.__vitSurfaceAcks ?? [],
      launcherMarkers: ["root", "drawer", "recents", "new", "greeting", "thread"]
        .map((k) => `${k}:${document.querySelectorAll(`[data-launcher-${k}]`).length}`)
        .join(" "),
      tapeCards: document.querySelectorAll("[data-tape-card]").length,
      loadingGate: !!document.querySelector("[data-loading-gate]"),
    }));
    const ackOk = guardAfter.acks.some(
      (a) => a && a.type === "vit_surface_ack" && a.surface === "project"
    );
    guardAssert("React 取证回执 ack=project（vit_surface_ack 在场）", ackOk, JSON.stringify(guardAfter.acks));
    guardAssert(
      "启动台标记零残留（root/drawer/recents/new/greeting/thread 全卸载）",
      guardAfter.launcherMarkers.split(" ").every((kv) => kv.endsWith(":0")),
      `markers=${guardAfter.launcherMarkers}`
    );
    guardAssert(
      "磁带整卡零残留（data-tape-card=0，随启动台卸载）",
      guardAfter.tapeCards === 0,
      `tape=${guardAfter.tapeCards}`
    );
    guardAssert("工程面形态接管（data-loading-gate 在场）", guardAfter.loadingGate, `gate=${guardAfter.loadingGate}`);
    const afterShot = resolve(recTapeScreensDir, "realentry-collapse-guard-after.png");
    await guardPage.screenshot({ path: afterShot, type: "png" });
  } catch (err) {
    recTapeFailures.push(`REC-TAPE-GUARD: 守卫运行异常 — ${String(err)}`);
  } finally {
    await guardContext.close();
  }

  // 负对照（⑥）：无 webview mock 的页面 → subscribeEntrySurface 空订阅 → 分发
  // vit_surface 不切换（诚实降级不伪造）。
  const negContext = await browser.newContext(guardCommon);
  const negPage = await negContext.newPage();
  try {
    await negPage.goto(guardUrl, { waitUntil: "domcontentloaded", timeout: 30000 });
    await negPage.waitForSelector("[data-launcher-root]", { timeout: 30000 });
    await negPage.evaluate(() => {
      window.dispatchEvent(new MessageEvent("message", { data: { type: "vit_surface", surface: "project" } }));
    });
    await negPage.waitForTimeout(500);
    const neg = await negPage.evaluate(() => ({
      launcherRoot: !!document.querySelector("[data-launcher-root]"),
      gate: !!document.querySelector("[data-loading-gate]"),
    }));
    guardAssert(
      "负对照：无桥不分发不切换（launcher root 维持在场）",
      neg.launcherRoot && !neg.gate,
      JSON.stringify(neg)
    );
  } catch (err) {
    recTapeFailures.push(`REC-TAPE-GUARD: 负对照异常 — ${String(err)}`);
  } finally {
    await negContext.close();
  }

  const tapeGraphicChecks = lscan.graphics.filter((g) => g.kind === "tape");
  const recTapeReport = {
    run: "CONVERGE-CLEANUP-1 tape card + collapse guard render smoke",
    date: new Date().toISOString(),
    launcherTape: {
      recentsRows: ldom.tapeRecentRows,
      resultCards: ldom.tapeResultCards,
      badgeCount: ldom.tapeBadgeCount,
      badges: ldom.tapeBadges,
      expectedShells,
      tapeGraphicChecks: tapeGraphicChecks.length,
      tapeGraphicMinRatio: tapeGraphicChecks.length
        ? Math.min(...tapeGraphicChecks.map((g) => g.ratio))
        : null,
    },
    collapseGuard: {
      url: guardUrl,
      before: guardBefore,
      after: guardAfter,
      notes: recTapeNotes,
    },
    screenshots: {
      recentsCloseup: recTapeRecentsShot,
      badgeCloseup: recTapeBadgeShot,
      launcherViewport: recTapeLauncherViewport,
      launcherFull: recTapeLauncherFull,
      guardBefore: resolve(recTapeScreensDir, "realentry-collapse-guard-before.png"),
      guardAfter: resolve(recTapeScreensDir, "realentry-collapse-guard-after.png"),
    },
    failures: recTapeFailures,
    result: recTapeFailures.length === 0 ? "PASS" : "FAIL",
  };
  const recTapeReportPath = resolve(recTapeOutDir, "render-smoke-rec-tape-report.json");
  writeFileSync(recTapeReportPath, JSON.stringify(recTapeReport, null, 2), "utf-8");

  // ---- 13. WIDGET-KIT-1（379）：音乐控件 fixture 页渲染烟测 ----
  // gallery.html?surface=widgets 全离线 fixture（音频=data URI 静音 WAV，零网络
  // 零代理）。断言面（卡面）：
  //  ① audio_player 三态：收起（展开钮在场/控制面不在场）、展开（播放+进度+时值）、
  //    不可播诚实降级（data-audio-unavailable + 禁用控制 + 零 audio 元素）；
  //  ② compare_pair：两实例（standalone + 卡内）、每实例 A/B 两侧、偏好四态齐备、
  //    理由输入在场、position-rule=per-side、异长 duration-hint（12/30）各自披露、
  //    负向=零共享轴标记、页面级零 data-audition-session（比较面不路由混音裁决）；
  //  ③ 卡内挂载：data-card-layout=collapse、组容器（fold-compare + group-rest 隐式
  //    尾组）、details 折叠语义、字段类型锚点、动作回流按钮；
  //  ④ 全页对比度/字号/裁切扫描 + 零外部请求 + 截图。
  const widgetFailures = [];
  const widgetNotes = [];
  mkdirSync(widgetsScreensDir, { recursive: true });
  const widgetsUrl = `${galleryUrl}?surface=widgets`;
  const widgetRequests = [];
  const onWidgetRequest = (r) => widgetRequests.push(r.url());
  page.on("request", onWidgetRequest);
  await page.goto(widgetsUrl, { waitUntil: "networkidle" });
  await page.waitForSelector("[data-widgets-fixture]");
  await page.waitForTimeout(200);
  const widgetOrigin = new URL(page.url()).origin;
  const widgetExternalRequests = widgetRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(widgetOrigin);
  });
  page.off("request", onWidgetRequest);
  widgetNotes.push(`widgetsUrl=${widgetsUrl}`);

  const widgetDom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    const root = $("[data-widgets-fixture]");
    const within = (sel) => [...(root?.querySelectorAll(sel) ?? [])];
    return {
      rootPresent: !!root,
      fixtureNotice: !!$('[data-fixture="notice"]'),
      audioPlayers: within("[data-widget-audio-player]").length,
      audioExpandedTrue: within('[data-audio-expanded="true"]').length,
      audioExpandedFalse: within('[data-audio-expanded="false"]').length,
      expandToggles: within("[data-audio-expand-toggle]").length,
      playToggles: within("[data-audio-play-toggle]").length,
      progressBars: within("[data-audio-progress]").length,
      unavailablePlayers: within('[data-audio-unavailable="true"]').length,
      disabledPlayToggles: within("[data-audio-play-toggle]:disabled").length,
      audioElements: within("audio[data-audio-element]").length,
      previewURLPlayers: within('audio[data-audio-element][src*="/agent/artifact/file"]').length,
      comparePairs: within("[data-widget-compare-pair]").length,
      compareSideA: within('[data-compare-side="a"]').length,
      compareSideB: within('[data-compare-side="b"]').length,
      preferenceValues: within("[data-compare-preference]").map((e) => e.getAttribute("data-compare-preference")),
      reasonInputs: within("[data-compare-reason]").length,
      positionRulePerSide: within('[data-compare-position-rule="per-side"]').length,
      syncedAxisMarkers: within("[data-compare-synced],[data-compare-sync],[data-timeline-shared],[data-shared-axis]").length,
      durationHints: within("[data-audio-duration-hint]").map((e) => e.getAttribute("data-audio-duration-hint")),
      auditionSessionMarkers: document.querySelectorAll("[data-audition-session]").length,
      cardSchemas: within("[data-card-schema]").length,
      cardLayoutCollapse: within('[data-layout-type="collapse"]').length,
      layoutGroups: within("[data-layout-group]").map((e) => e.getAttribute("data-layout-group")),
      collapseDetails: within("details.interaction-collapse").length,
      fieldAudioPlayers: within('[data-field-type="audio_player"]').length,
      fieldComparePairs: within('[data-field-type="compare_pair"]').length,
      actionIDs: within("[data-action-id]").map((e) => e.getAttribute("data-action-id")),
    };
  });

  const widgetAssert = (name, ok, detail) => {
    if (!ok) widgetFailures.push(`WIDGETS: ${name} — ${detail}`);
  };

  widgetAssert("fixture 根节点在场", widgetDom.rootPresent && widgetDom.fixtureNotice, JSON.stringify({ root: widgetDom.rootPresent, notice: widgetDom.fixtureNotice }));
  // ① audio_player 四样张（收起/展开/不可播收起/不可播展开）+ compare 2×2 实例 + 卡内 player = 9 播放器
  widgetAssert("audio_player 计数 ≥9（独立四样张 + 两对比组四实例 + 卡内一播放器）", widgetDom.audioPlayers >= 9, `audioPlayers=${widgetDom.audioPlayers}`);
  widgetAssert("收起态在场（展开钮 ≥1，收起播放器 ≥2）", widgetDom.expandToggles >= 1 && widgetDom.audioExpandedFalse >= 2, `toggles=${widgetDom.expandToggles} collapsed=${widgetDom.audioExpandedFalse}`);
  widgetAssert("展开态控制面在场（播放钮 ≥7、进度 ≥7）", widgetDom.playToggles >= 7 && widgetDom.progressBars >= 7, `play=${widgetDom.playToggles} progress=${widgetDom.progressBars}`);
  widgetAssert("不可播诚实降级（unavailable ≥2 且展开态播放钮禁用）", widgetDom.unavailablePlayers >= 2 && widgetDom.disabledPlayToggles >= 1, `unavailable=${widgetDom.unavailablePlayers} disabled=${widgetDom.disabledPlayToggles}`);
  widgetAssert("audio 元素只随可播声明在场（≤7，缺媒体声明不出 audio）", widgetDom.audioElements >= 7 && widgetDom.audioElements <= 7, `audioElements=${widgetDom.audioElements}`);
  // ② compare_pair（standalone + 卡内）
  widgetAssert("compare_pair 两实例（standalone+卡内）", widgetDom.comparePairs === 2 && widgetDom.compareSideA === 2 && widgetDom.compareSideB === 2, `pairs=${widgetDom.comparePairs} a=${widgetDom.compareSideA} b=${widgetDom.compareSideB}`);
  widgetAssert("偏好四态齐备（每实例 a/b/neither/unsure）", JSON.stringify(widgetDom.preferenceValues) === JSON.stringify(["a", "b", "neither", "unsure", "a", "b", "neither", "unsure"]), `values=${JSON.stringify(widgetDom.preferenceValues)}`);
  widgetAssert("理由输入在场（standalone+卡内 ≥2）", widgetDom.reasonInputs >= 2, `reasonInputs=${widgetDom.reasonInputs}`);
  widgetAssert("position-rule=per-side（两实例）", widgetDom.positionRulePerSide === 2, `perSide=${widgetDom.positionRulePerSide}`);
  widgetAssert("异长 duration-hint 各自披露（12 与 30 各 ≥2）", widgetDom.durationHints.filter((v) => v === "12").length >= 2 && widgetDom.durationHints.filter((v) => v === "30").length >= 2, `hints=${JSON.stringify(widgetDom.durationHints)}`);
  widgetAssert("负向：零共享轴标记", widgetDom.syncedAxisMarkers === 0, `synced=${widgetDom.syncedAxisMarkers}`);
  widgetAssert("负向：页面零 audition 会话标记（比较面不路由混音裁决落账）", widgetDom.auditionSessionMarkers === 0, `auditionMarkers=${widgetDom.auditionSessionMarkers}`);
  // ③ 卡内挂载（collapse 布局 + 控件字段 + 动作）
  widgetAssert("卡内挂载：声明卡在场且布局=collapse", widgetDom.cardSchemas === 1 && widgetDom.cardLayoutCollapse === 1, `schemas=${widgetDom.cardSchemas} collapse=${widgetDom.cardLayoutCollapse}`);
  widgetAssert("布局组容器：声明组 + 隐式尾组（不丢字段）", JSON.stringify(widgetDom.layoutGroups) === JSON.stringify(["fold-compare", "group-rest"]), `groups=${JSON.stringify(widgetDom.layoutGroups)}`);
  widgetAssert("折叠语义 details 在场（collapse 类型所有组可折叠：声明组+隐式尾组）", widgetDom.collapseDetails === 2, `details=${widgetDom.collapseDetails}`);
  widgetAssert("控件字段类型锚点（audio_player/compare_pair 各 1）", widgetDom.fieldAudioPlayers === 1 && widgetDom.fieldComparePairs === 1, `audio=${widgetDom.fieldAudioPlayers} compare=${widgetDom.fieldComparePairs}`);
  widgetAssert("动作回流按钮（submit+cancel）", JSON.stringify(widgetDom.actionIDs) === JSON.stringify(["submit", "cancel"]), `actions=${JSON.stringify(widgetDom.actionIDs)}`);
  widgetAssert("fixture 零外部请求（data URI 音频，不出网）", widgetExternalRequests.length === 0, JSON.stringify(widgetExternalRequests.slice(0, 6)));

  const wscan = await scanFn();
  widgetAssert("正文对比度 ≥4.5:1", wscan.text.length === 0, JSON.stringify(wscan.text.slice(0, 6)));
  widgetAssert("最小字号 ≥13px", wscan.tooSmall.length === 0, JSON.stringify(wscan.tooSmall.slice(0, 6)));
  if (wscan.clipped.length > 0) widgetFailures.push(`WIDGETS-CLIP: 裁切/溢出 ${JSON.stringify(wscan.clipped.slice(0, 6))}`);
  if (wscan.docScrollWidth > 1440) widgetFailures.push(`WIDGETS-OVERFLOW: 文档横向溢出 scrollWidth=${wscan.docScrollWidth} > 1440`);

  const widgetsViewportShot = resolve(widgetsScreensDir, "widgets-viewport-1440x900.png");
  const widgetsFullShot = resolve(widgetsScreensDir, "widgets-full.png");
  await page.screenshot({ path: widgetsViewportShot, type: "png" });
  await page.screenshot({ path: widgetsFullShot, type: "png", fullPage: true });

  const widgetsReport = {
    run: "WIDGET-KIT-1 widgets render smoke",
    date: new Date().toISOString(),
    url: widgetsUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: widgetExternalRequests.length,
    dom: widgetDom,
    textContrastMin: wscan.textMin,
    clipIssues: wscan.clipped,
    docScrollWidth: wscan.docScrollWidth,
    fontTooSmall: wscan.tooSmall,
    failures: widgetFailures,
    notes: widgetNotes,
    screenshots: [widgetsViewportShot, widgetsFullShot],
    result: widgetFailures.length === 0 ? "PASS" : "FAIL",
  };
  const widgetsReportPath = resolve(widgetsOutDir, "render-smoke-widget-report.json");
  writeFileSync(widgetsReportPath, JSON.stringify(widgetsReport, null, 2), "utf-8");

  // ---- 14. CONVERGE-SHELL-1（387）：收敛壳 fixture 渲染烟测 ----
  // gallery.html?surface=converged 全离线 fixture（零真实端点/零桥）。断言面（卡面）：
  //  ① recents 磁带卡整卡：每个工程条目三类结构节点在场（壳 data-tape-shell ×1 /
  //    窗 data-tape-window ×1 / 带轮 data-tape-reel ×2）+ 底标文本位（工程名/路径
  //    排布进卡结构）+ 氛围色=工程名 FNV-1a 哈希（TAPE_PAIRS 逐行核对 computed bg）；
  //  ② 对话流建议卡工程位同形态（compact 磁带卡，三类节点齐备）；
  //  ③ 对话流复用：MessageStream 文本段（.message-row user/assistant）+ 治理三键卡
  //    + directive 自动执行态 + Composer 输入区（textarea+发送钮）在卷；
  //  ④ v5 令牌生效：根类 v5-design + v5-converged-launcher，--v5-* 令牌解析为实色；
  //  ⑤ 打开…（桥面）在 webview mock 的 live 挂载点在场，点击经真实桥路径发出
  //    launcher_choose_file（五 type 面零新增零改名的一枚实证）；
  //  ⑥ 空态样例 + 全页对比度/字号/裁切扫描 + 零外部请求 + 截图。
  // 工件：coord/runs/CONVERGE-SHELL-1/{render-smoke-converged-report.json, screens/}。
  const convergedOutDir = runArtifactDir("CONVERGE-SHELL-1");
  const convergedScreensDir = resolve(convergedOutDir, "screens");
  mkdirSync(convergedScreensDir, { recursive: true });
  const convergedUrl = `${galleryUrl}?surface=converged`;
  const convergedFailures = [];
  const convergedNotes = [];
  convergedNotes.push(`convergedUrl=${convergedUrl}`);
  const convergedRequests = [];
  const onConvergedRequest = (r) => convergedRequests.push(r.url());
  page.on("request", onConvergedRequest);
  await page.goto(convergedUrl, { waitUntil: "networkidle" });
  await page.waitForSelector('[data-gallery-page="converged"] [data-launcher-root]');
  await page.waitForTimeout(200);
  const convergedOrigin = new URL(page.url()).origin;
  const convergedExternalRequests = convergedRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(convergedOrigin);
  });
  page.off("request", onConvergedRequest);

  const cDom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => [...document.querySelectorAll(sel)];
    // 就绪全尺寸样例 = 页面首个 launcher root（主 fixture 样例）；桥 mock live 样例
    // 与空态样例单独按容器取。
    const rootEl = $$("[data-launcher-root]")[0] ?? null;
    const within = (sel) => [...(rootEl?.querySelectorAll(sel) ?? [])];
    const parseRgba = (s) => {
      const m = /rgba?\(([^)]+)\)/.exec(s ?? "");
      if (!m) return null;
      const p = m[1].split(",").map((x) => parseFloat(x.trim()));
      return p.length >= 3 ? { rgb: p.slice(0, 3), a: p.length > 3 ? p[3] : 1 } : null;
    };
    const tapeRowOf = (row) => {
      const shell = row.querySelector("[data-tape-shell]");
      const win = row.querySelector("[data-tape-window]");
      const label = row.querySelector("[data-tape-label]");
      const reels = [...row.querySelectorAll("[data-tape-reel]")];
      const shellBg = shell ? getComputedStyle(shell).backgroundColor : "";
      const name = label?.querySelector("[data-tape-card-name], .v5-tape-card-name")?.textContent?.trim() ?? "";
      const path = label?.querySelector(".v5-tape-card-path")?.textContent?.trim() ?? "";
      return {
        shell: shell ? 1 : 0,
        window: win ? 1 : 0,
        reels: reels.length,
        reelsHaveDisc: reels.every((r) => !!r.querySelector(".v5-tape-card-reel-disc")),
        reelsHaveHub: reels.every((r) => !!r.querySelector(".v5-tape-card-reel-hub")),
        label: label ? 1 : 0,
        name,
        path,
        shellFill: parseRgba(shellBg),
        shellFillRaw: shellBg,
      };
    };
    const out = {};
    out.rootState = rootEl?.getAttribute("data-launcher-state") ?? "(missing)";
    out.fixtureMarks = {
      page: !!$('[data-gallery-page="converged"]'),
      notice: !!$('[data-fixture="notice"]'),
      surface: rootEl?.getAttribute("data-fixture") ?? "(missing)",
    };
    // v5 令牌生效：根类 + 令牌解析为实色。
    const rootClassList = rootEl ? [...rootEl.classList] : [];
    out.v5Classes = {
      design: rootClassList.includes("v5-design"),
      converged: rootClassList.includes("v5-converged-launcher"),
      launcher: rootClassList.includes("v5-launcher"),
    };
    const rootStyle = rootEl ? getComputedStyle(rootEl) : null;
    out.v5Tokens = {
      readBgVar: rootStyle?.getPropertyValue("--v5-read-bg")?.trim() ?? "",
      inkVar: rootStyle?.getPropertyValue("--tape-ink")?.trim() ?? "",
      frameBg: parseRgba($("[data-launcher-frame]") ? getComputedStyle($("[data-launcher-frame]")).backgroundColor : ""),
    };
    // 抽屉与磁带卡。
    out.drawerState = $("[data-launcher-drawer]")?.getAttribute("data-drawer-state") ?? "(missing)";
    out.recentsCount = within("[data-launcher-recents] > [data-launcher-recent]").length;
    out.declaredRecentsCount = $("[data-launcher-recents-count]")?.getAttribute("data-launcher-recents-count") ?? "";
    out.recentsTape = within("[data-launcher-recents] > [data-launcher-recent]").map(tapeRowOf);
    // LAUNCHER-RECENTS-CLICK-1（383）：每行=可点整卡按钮（在场+可点性）。
    out.recentsOpenButtons = within("[data-launcher-recents] [data-launcher-recent-open]").length;
    out.recentsOpenDisabled = within("[data-launcher-recents] [data-launcher-recent-open]:disabled").length;
    // 缺失置灰档样例（exists=false 的独立样例根）。
    const missingRoot = $('[data-converged-sample="recents-missing"]');
    out.missingSample = !!missingRoot;
    out.missingRowAttr = missingRoot?.querySelector("[data-launcher-recent]")?.getAttribute("data-launcher-recent-missing") ?? "(missing)";
    out.missingButtonDisabled = missingRoot?.querySelector("[data-launcher-recent-open]")?.disabled ?? null;
    out.missingNoteText = missingRoot?.querySelector("[data-launcher-recent-missing-note]")?.textContent?.trim() ?? "";
    out.missingTapeNodes = missingRoot
      ? {
          shell: missingRoot.querySelectorAll("[data-tape-shell]").length,
          window: missingRoot.querySelectorAll("[data-tape-window]").length,
          reels: missingRoot.querySelectorAll("[data-tape-reel]").length
        }
      : null;
    out.threadCards = within("[data-launcher-card]").map(tapeRowOf);
    out.newButton = within("[data-launcher-new]").length;
    out.newButtonMode = $("[data-launcher-new]")?.getAttribute("data-launcher-new-mode") ?? "(missing)";
    // 对话流复用：MessageStream 文本段 + launcher 专有块 + Composer。
    out.messageRows = within(".message-row").length;
    out.userRows = within(".message-row.user").length;
    out.assistantRows = within(".message-row.assistant").length;
    out.userRowFrames = within(".message-row.user")
      .slice(0, 1)
      .map((row) => {
        const p = row.querySelector(".message-body > p");
        if (!p) return null;
        const cs = getComputedStyle(p);
        return { border: cs.borderTopStyle, borderWidth: cs.borderTopWidth, shadow: cs.boxShadow };
      });
    out.threadPresent = !!$('[data-gallery-page="converged"] [data-launcher-thread]');
    out.greeting = within("[data-launcher-greeting]").length;
    out.directiveState = within("[data-launcher-directive]")[0]?.getAttribute("data-launcher-directive-state") ?? "(missing)";
    out.directiveHeadline = within("[data-launcher-directive] .v5-launcher-directive-headline")[0]?.textContent ?? "";
    out.governance = within("[data-launcher-governance]").length;
    out.governanceSave = within("[data-launcher-governance-save]").length;
    out.governanceSwitch = within("[data-launcher-governance-switch]").length;
    out.governanceCancel = within("[data-launcher-governance-cancel]").length;
    out.governanceHeadline = within("[data-launcher-governance-headline]")[0]?.textContent ?? "";
    out.suggestions = within("[data-launcher-suggestion]").length;
    out.composerTextarea = within("[data-launcher-input] textarea").length;
    out.composerSend = within("[data-launcher-input] .send-button").length;
    // 空态样例。
    out.emptySample = !!$('[data-converged-sample="empty"] [data-launcher-drawer-empty]');
    out.emptyText = $('[data-converged-sample="empty"] [data-launcher-drawer-empty]')?.textContent ?? "";
    // 桥 mock live 样例（打开…钮的挂载点）。
    const liveRoot = $('[data-converged-sample="bridge-live"] [data-launcher-root]');
    out.liveRoot = !!liveRoot;
    out.liveBridgeAttr = liveRoot?.getAttribute("data-launcher-bridge") ?? "(missing)";
    out.liveChooseFile = liveRoot?.querySelectorAll("[data-launcher-choose-file]").length ?? 0;
    return out;
  }, SYMBOL_IDS);

  const convergedAssert = (name, ok, detail) => {
    if (!ok) convergedFailures.push(`CONVERGED: ${name} — ${detail}`);
  };

  convergedAssert("收敛壳 root ready + fixture 三标注（页面/notice/surface）", cDom.rootState === "ready" && cDom.fixtureMarks.page && cDom.fixtureMarks.notice && cDom.fixtureMarks.surface === "converged-launcher",
    `state=${cDom.rootState} marks=${JSON.stringify(cDom.fixtureMarks)}`);
  convergedAssert("v5 令牌生效（根类三件 + --v5/--tape 令牌解析 + frame 实色）",
    cDom.v5Classes.design && cDom.v5Classes.converged && cDom.v5Classes.launcher &&
    cDom.v5Tokens.readBgVar.length > 0 && cDom.v5Tokens.inkVar.length > 0 && cDom.v5Tokens.frameBg !== null,
    `classes=${JSON.stringify(cDom.v5Classes)} tokens=${JSON.stringify(cDom.v5Tokens)}`);
  convergedAssert("抽屉 ready + 声明数=DOM 行数=3", cDom.drawerState === "ready" && cDom.recentsCount === 3 && cDom.declaredRecentsCount === "3",
    `state=${cDom.drawerState} dom=${cDom.recentsCount} declared=${cDom.declaredRecentsCount}`);
  convergedAssert("新建钮在卷（直连 directive 档）", cDom.newButton === 1 && cDom.newButtonMode === "direct",
    `new=${cDom.newButton} mode=${cDom.newButtonMode}`);
  // 366 核心：磁带卡整卡——每行三类结构节点（壳/窗/带轮×2）+底标文本位（名/路径）。
  convergedAssert(
    "recents 每行=磁带卡整卡（壳×1/窗×1/带轮×2/底标×1，盘毂齐备）",
    cDom.recentsTape.length === 3 &&
      cDom.recentsTape.every((t) => t.shell === 1 && t.window === 1 && t.reels === 2 && t.label === 1 && t.reelsHaveDisc && t.reelsHaveHub),
    `rows=${JSON.stringify(cDom.recentsTape)}`
  );
  convergedAssert(
    "磁带卡底标=工程名/路径排布进卡结构（每行名+路径非空且带 fixture 标注）",
    cDom.recentsTape.every((t) => t.name.includes("fixture") && t.path.includes("design-fixtures")),
    JSON.stringify(cDom.recentsTape.map((t) => ({ name: t.name, path: t.path })))
  );
  convergedAssert(
    "对话流建议卡工程位同形态（compact 磁带卡，三类节点齐备，3/3）",
    cDom.threadCards.length === 3 && cDom.threadCards.every((t) => t.shell === 1 && t.window === 1 && t.reels === 2 && t.label === 1),
    `cards=${JSON.stringify(cDom.threadCards.map((t) => ({ shell: t.shell, window: t.window, reels: t.reels, label: t.label })))}`
  );
  // 氛围色=工程名哈希（TAPE_PAIRS/FNV-1a 与 launcher 段同源表；computed bg 逐行核对）。
  const convergedExpectedShells = TAPE_FIXTURE_NAMES.map((n) => {
    const p = TAPE_PAIRS[tapeHash(n) % 6];
    return { rgb: [p[0][0], p[0][1], p[0][2]], a: 0.62 };
  });
  const shellFillMatches = (fill, expected) =>
    !!fill && expected.rgb.every((c, i) => fill.rgb[i] === c) && Math.abs(fill.a - expected.a) < 0.01;
  convergedAssert(
    "氛围色=工程名 FNV-1a 哈希（recents 磁带卡壳填充 rgba(c1,0.62) 逐行一致）",
    cDom.recentsTape.length === 3 &&
      cDom.recentsTape.every((t, i) => shellFillMatches(t.shellFill, convergedExpectedShells[i])),
    `fills=${JSON.stringify(cDom.recentsTape.map((t) => t.shellFillRaw))} expected=${JSON.stringify(convergedExpectedShells)}`
  );
  // LAUNCHER-RECENTS-CLICK-1（383）：recents 磁带卡整卡可点——每行按钮在场且可点；
  // exists=false 缺失档=置灰不可点+如实注记+磁带卡结构不丢（列表不失联）。
  convergedAssert(
    "recents 每行=可点整卡按钮（3/3 按钮在场且无禁用，383 可点底座）",
    cDom.recentsOpenButtons === 3 && cDom.recentsOpenDisabled === 0,
    `buttons=${cDom.recentsOpenButtons} disabled=${cDom.recentsOpenDisabled}`
  );
  convergedAssert(
    "缺失置灰档（exists=false：行标记+按钮 disabled+如实注记+磁带卡结构在卷）",
    cDom.missingSample &&
      cDom.missingRowAttr === "true" &&
      cDom.missingButtonDisabled === true &&
      cDom.missingNoteText.includes("文件已不在原位置") &&
      cDom.missingTapeNodes !== null &&
      cDom.missingTapeNodes.shell === 1 &&
      cDom.missingTapeNodes.window === 1 &&
      cDom.missingTapeNodes.reels === 2,
    `sample=${cDom.missingSample} attr=${cDom.missingRowAttr} disabled=${cDom.missingButtonDisabled} note=${cDom.missingNoteText} tape=${JSON.stringify(cDom.missingTapeNodes)}`
  );
  // 对话流复用（MessageStream/Composer import）。
  convergedAssert("对话流：MessageStream 文本段（user×2 + assistant×2）", cDom.messageRows === 4 && cDom.userRows === 2 && cDom.assistantRows === 2,
    `rows=${cDom.messageRows} user=${cDom.userRows} assistant=${cDom.assistantRows}`);
  convergedAssert(
    "用户消息阴影框裁定维持（右对齐行 1px 灰边 + 柔影）",
    cDom.userRowFrames.length === 1 && cDom.userRowFrames[0] &&
      cDom.userRowFrames[0].border === "solid" && parseFloat(cDom.userRowFrames[0].borderWidth) >= 1 &&
      typeof cDom.userRowFrames[0].shadow === "string" && cDom.userRowFrames[0].shadow !== "" && cDom.userRowFrames[0].shadow !== "none",
    JSON.stringify(cDom.userRowFrames)
  );
  convergedAssert("问候语 + directive 自动执行态（正在打开《…》…）",
    cDom.greeting >= 1 && cDom.directiveState === "auto" && cDom.directiveHeadline.startsWith("正在打开《") && cDom.directiveHeadline.endsWith("》…"),
    `greeting=${cDom.greeting} state=${cDom.directiveState} headline=${cDom.directiveHeadline}`);
  convergedAssert("治理三键卡在卷（headline+保存/切换/取消）",
    cDom.governance === 1 && cDom.governanceSave === 1 && cDom.governanceSwitch === 1 && cDom.governanceCancel === 1 &&
      cDom.governanceHeadline.includes("切换"),
    `gov=${cDom.governance} save=${cDom.governanceSave} switch=${cDom.governanceSwitch} cancel=${cDom.governanceCancel} headline=${cDom.governanceHeadline}`);
  convergedAssert("上下文建议 3 个 + Composer 输入区（textarea+发送钮）",
    cDom.suggestions === 3 && cDom.composerTextarea === 1 && cDom.composerSend === 1,
    `sug=${cDom.suggestions} textarea=${cDom.composerTextarea} send=${cDom.composerSend}`);
  convergedAssert("空态样例（还没有最近工程记录）", cDom.emptySample && cDom.emptyText.includes("还没有"), cDom.emptyText);
  // 打开…（桥面）：live 挂载点在卷（主 pass 无 mock → 桥不可用为 345 诚实语义，
  // 「打开…」不出钮；桥可用断言在下方 mock pass 做）。
  convergedAssert("桥面 live 挂载点在卷（无 mock=桥不可用诚实语义）",
    cDom.liveRoot && cDom.liveBridgeAttr === "unavailable" && cDom.liveChooseFile === 0,
    `live=${cDom.liveRoot} bridge=${cDom.liveBridgeAttr} choose=${cDom.liveChooseFile}`);

  // ⑤ 桥路径实证：独立 context 注入 chrome.webview mock（生产桥消费面零改动），
  // live 挂载点桥转可用 → 打开…在场，点击 → postMessage 捕获 launcher_choose_file
  // 请求（五 type 面零新增零改名的一枚实证）。
  // LAUNCHER-RECENTS-CLICK-1（383）扩展：mock 的 addEventListener 记录监听器（可由
  // 测试侧回投 vit_launcher_result 终态）+ 同源 route mock 供给 greeting/recents
  // （离线；不触真实端点）→ ①recents 磁带卡真实 DOM 点击 → 捕获 launcher_directive
  // （action/file_path/requires_governance 逐字段核对）+ waiting 装载态；②回投
  // failed 终态 → 降级文案+重试钮+列表不失联。
  const convergedBridgeContext = await browser.newContext({
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1,
    reducedMotion: "reduce",
  });
  await convergedBridgeContext.addInitScript(() => {
    window.__launcherPosts = [];
    window.__launcherListeners = {};
    window.chrome = {
      webview: {
        postMessage: (msg) => {
          window.__launcherPosts.push(msg);
        },
        addEventListener: (type, listener) => {
          (window.__launcherListeners[type] ??= []).push(listener);
        },
        removeEventListener: () => {},
      },
    };
  });
  // 同源离线数据（route mock）：greeting + recents list（一在位一缺失——缺失档在
  // live 挂载点上同样成立）。
  const ROUTE_RECENTS = [
    {
      kind: "launcher_project",
      type: "project_open_candidate",
      id: "route_fixture_project_healthy",
      name: "点击取证工程（route fixture）",
      file_path: "D:/route-fixtures/点击取证工程.vit",
      exists: true,
      launcher_directive: { action: "open_project", file_path: "D:/route-fixtures/点击取证工程.vit", requires_governance: true }
    },
    {
      kind: "launcher_project",
      type: "project_open_candidate",
      id: "route_fixture_project_missing",
      name: "移走取证工程（route fixture）",
      file_path: "D:/route-fixtures/移走取证工程.vit",
      exists: false,
      launcher_directive: { action: "open_project", file_path: "D:/route-fixtures/移走取证工程.vit", requires_governance: true }
    }
  ];
  const routeJson = (body) => JSON.stringify(body);
  await convergedBridgeContext.route("**/agent/launcher/greeting", (route) =>
    route.fulfill({
      contentType: "application/json",
      body: routeJson({ status: "ok", launcher: true, reply: "我在。（route fixture greeting）", recent_count: 2 })
    })
  );
  await convergedBridgeContext.route("**/agent/launcher/recent-projects", (route) =>
    route.fulfill({
      contentType: "application/json",
      body: routeJson({
        status: "ok",
        conversation_id: "webui_launcher_route_fixture",
        reply: "最近的工程有 2 个——点卡片直接打开，或直接跟我说名字：",
        context_flow: "launcher",
        project_result_cards: ROUTE_RECENTS
      })
    })
  );
  const convergedBridgePage = await convergedBridgeContext.newPage();
  try {
    await convergedBridgePage.goto(convergedUrl, { waitUntil: "networkidle", timeout: 30000 });
    await convergedBridgePage.waitForSelector('[data-converged-sample="bridge-live"] [data-launcher-choose-file]', { timeout: 15000 });
    const bridgeDom = await convergedBridgePage.evaluate(() => {
      const liveRoot = document.querySelector('[data-converged-sample="bridge-live"] [data-launcher-root]');
      return {
        bridge: liveRoot?.getAttribute("data-launcher-bridge") ?? "(missing)",
        choose: liveRoot?.querySelectorAll("[data-launcher-choose-file]").length ?? 0,
        newMode: liveRoot?.querySelector("[data-launcher-new]")?.getAttribute("data-launcher-new-mode") ?? "(missing)",
      };
    });
    convergedAssert("桥 mock 后 live 挂载点：data-launcher-bridge=available + 打开…/＋新建在场",
      bridgeDom.bridge === "available" && bridgeDom.choose === 1 && bridgeDom.newMode === "direct",
      JSON.stringify(bridgeDom));
    // 383：live 挂载点 recents（route 数据）：2 行——在位可点 + 缺失禁用。
    await convergedBridgePage.waitForSelector('[data-converged-sample="bridge-live"] [data-launcher-recent]', { timeout: 15000 });
    const recentsDom = await convergedBridgePage.evaluate(() => {
      const liveRoot = document.querySelector('[data-converged-sample="bridge-live"] [data-launcher-root]');
      const buttons = [...(liveRoot?.querySelectorAll("[data-launcher-recents] [data-launcher-recent-open]") ?? [])];
      return {
        rows: liveRoot?.querySelectorAll("[data-launcher-recents] [data-launcher-recent]").length ?? 0,
        buttons: buttons.length,
        enabled: buttons.filter((b) => !b.disabled).length,
        missingAttrs: [...(liveRoot?.querySelectorAll("[data-launcher-recent][data-launcher-recent-missing]") ?? [])].map((e) => e.getAttribute("data-launcher-recent-missing")),
      };
    });
    convergedAssert("live 挂载点 recents（route 数据）：2 行=1 可点+1 缺失禁用（exists 链 live 生效）",
      recentsDom.rows === 2 && recentsDom.buttons === 2 && recentsDom.enabled === 1 &&
        recentsDom.missingAttrs.length === 1 && recentsDom.missingAttrs[0] === "true",
      JSON.stringify(recentsDom));
    // 打开… 桥路径实证（387 原断言维持）。
    await convergedBridgePage.click('[data-converged-sample="bridge-live"] [data-launcher-choose-file]');
    await convergedBridgePage.waitForTimeout(300);
    let posts = await convergedBridgePage.evaluate(() => window.__launcherPosts ?? []);
    const choosePost = posts.find((p) => p && p.type === "launcher_choose_file");
    convergedAssert("打开…点击经真实桥路径（postMessage 捕获 launcher_choose_file，request_id 在卷）",
      !!choosePost && typeof choosePost.request_id === "string" && choosePost.request_id.length > 0,
      JSON.stringify(posts));
    // 回投 choose_file 终态（dialog_shown）清桥在飞态，让 recents 点击可发。
    if (choosePost) {
      await convergedBridgePage.evaluate((requestId) => {
        for (const listener of window.__launcherListeners.message ?? []) {
          listener({ data: { type: "vit_launcher_result", request_id: requestId, status: "dialog_shown", action: "choose_file", message: "Vit 已弹出原生文件对话框——请在对话框中选择工程文件（取消则不打开）。" } });
        }
      }, choosePost.request_id);
      await convergedBridgePage.waitForTimeout(200);
    }
    // 383 核心：recents 磁带卡真实 DOM 点击 → launcher_directive 桥请求逐字段核对 + 装载反馈。
    await convergedBridgePage.click('[data-converged-sample="bridge-live"] [data-launcher-recent-open="' + ROUTE_RECENTS[0].id + '"]');
    await convergedBridgePage.waitForTimeout(300);
    posts = await convergedBridgePage.evaluate(() => window.__launcherPosts ?? []);
    const directivePost = posts.find((p) => p && p.type === "launcher_directive");
    const clickDom = await convergedBridgePage.evaluate(() => {
      const liveRoot = document.querySelector('[data-converged-sample="bridge-live"] [data-launcher-root]');
      return {
        execState: liveRoot?.querySelector("[data-launcher-bridge-exec]")?.getAttribute("data-launcher-bridge-exec-state") ?? "(missing)",
        directiveHeadline: liveRoot?.querySelector("[data-launcher-directive] .v5-launcher-directive-headline")?.textContent ?? "",
        recentsRowsStill: liveRoot?.querySelectorAll("[data-launcher-recents] [data-launcher-recent]").length ?? 0,
      };
    });
    convergedAssert("recents 磁带卡点击经真实桥路径（launcher_directive：action=open_project+file_path 逐卡一致+requires_governance=true）",
      !!directivePost &&
        directivePost.directive?.action === "open_project" &&
        directivePost.directive?.file_path === ROUTE_RECENTS[0].file_path &&
        directivePost.directive?.requires_governance === true &&
        typeof directivePost.request_id === "string" && directivePost.request_id.length > 0,
      JSON.stringify(directivePost ?? null));
    convergedAssert("点击后装载反馈可见（directive 占位「正在打开《…》…」+ 桥执行 waiting 态 + 列表不失联）",
      clickDom.directiveHeadline.startsWith("正在打开《") &&
        clickDom.directiveHeadline.endsWith("》…") &&
        clickDom.execState === "waiting" &&
        clickDom.recentsRowsStill === 2,
      JSON.stringify(clickDom));
    // 383 失败降级：回投宿主 failed 终态（文件已移动/损坏形态）→ 明确文案+重试+列表仍在。
    if (directivePost) {
      await convergedBridgePage.evaluate((requestId) => {
        for (const listener of window.__launcherListeners.message ?? []) {
          listener({ data: { type: "vit_launcher_result", request_id: requestId, status: "failed", action: "open_project", message: "工程文件不存在或已移动" } });
        }
      }, directivePost.request_id);
      await convergedBridgePage.waitForTimeout(200);
    }
    const failDom = await convergedBridgePage.evaluate(() => {
      const liveRoot = document.querySelector('[data-converged-sample="bridge-live"] [data-launcher-root]');
      return {
        execState: liveRoot?.querySelector("[data-launcher-bridge-exec]")?.getAttribute("data-launcher-bridge-exec-state") ?? "(missing)",
        execMessage: liveRoot?.querySelector("[data-launcher-bridge-exec] .v5-launcher-bridge-exec-message")?.textContent ?? "",
        retryButton: liveRoot?.querySelectorAll("[data-launcher-bridge-retry]").length ?? 0,
        recentsRowsStill: liveRoot?.querySelectorAll("[data-launcher-recents] [data-launcher-recent]").length ?? 0,
      };
    });
    convergedAssert("失败降级（宿主 failed 回执）：明确文案（打开未完成+宿主原因）+ 重试钮 + 列表不失联",
      failDom.execState === "failed" &&
        failDom.execMessage.includes("打开未完成") &&
        failDom.execMessage.includes("工程文件不存在或已移动") &&
        failDom.retryButton === 1 &&
        failDom.recentsRowsStill === 2,
      JSON.stringify(failDom));
    // 383 工件：recents 点击取证截图（点击后线程+抽屉同框）。
    const convergedClickShot = resolve(convergedScreensDir, "converged-recents-click-failed-degradation.png");
    try {
      await convergedBridgePage.locator('[data-converged-sample="bridge-live"] [data-launcher-root]').screenshot({ path: convergedClickShot });
      convergedNotes.push(`recentsClickShot=${convergedClickShot}`);
    } catch {
      convergedNotes.push("recents click screenshot failed (non-fatal)");
    }
  } catch (err) {
    convergedFailures.push(`CONVERGED: 桥路径实证异常 — ${String(err)}`);
  } finally {
    await convergedBridgeContext.close();
  }

  const cscan = await scanFn();
  const convergedContrastAssert = (name, ok, detail) => {
    if (!ok) convergedFailures.push(`CONVERGED-CONTRAST: ${name} — ${detail}`);
  };
  convergedContrastAssert("正文 ≥4.5:1", cscan.text.length === 0, JSON.stringify(cscan.text.slice(0, 6)));
  convergedContrastAssert("图形检查集合非空（磁带卡 data-graphic=tape 在卷）", cscan.graphics.length >= 1 &&
    cscan.graphics.some((g) => g.kind === "tape"),
  `graphics=${cscan.graphics.length} tape=${cscan.graphics.filter((g) => g.kind === "tape").length}`);
  convergedContrastAssert("图形 ≥3:1", !cscan.graphicsFail || cscan.graphicsFail.length === 0,
    JSON.stringify((cscan.graphicsFail ?? []).slice(0, 6)));
  convergedContrastAssert("最小字号 ≥13px", cscan.tooSmall.length === 0, JSON.stringify(cscan.tooSmall.slice(0, 6)));
  if (cscan.clipped.length > 0) convergedFailures.push(`CONVERGED-CLIP: 裁切/溢出 ${JSON.stringify(cscan.clipped.slice(0, 6))}`);
  if (cscan.docScrollWidth > 1440) convergedFailures.push(`CONVERGED-OVERFLOW: 文档横向溢出 scrollWidth=${cscan.docScrollWidth} > 1440`);
  if (convergedExternalRequests.length > 0)
    convergedFailures.push(`CONVERGED-NETWORK: fixture 页出现外部请求 ${JSON.stringify(convergedExternalRequests.slice(0, 6))}`);

  // converged 页截图（1440×900 视口 + 全页 + 磁带卡特写）→ 卡目录工件。
  const convergedViewportShot = resolve(convergedScreensDir, "converged-viewport-1440x900.png");
  const convergedFullShot = resolve(convergedScreensDir, "converged-full.png");
  await page.screenshot({ path: convergedViewportShot, type: "png" });
  await page.screenshot({ path: convergedFullShot, type: "png", fullPage: true });
  const convergedRecentsShot = resolve(convergedScreensDir, "converged-recents-tape-closeup.png");
  try {
    await page.locator("[data-launcher-recents]").first().screenshot({ path: convergedRecentsShot });
  } catch {
    convergedNotes.push("recents closeup screenshot failed (non-fatal)");
  }

  const convergedReport = {
    run: "CONVERGE-SHELL-1 converged launcher render smoke",
    date: new Date().toISOString(),
    url: convergedUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: convergedExternalRequests.length,
    dom: cDom,
    textContrastMin: cscan.textMin,
    graphicChecks: cscan.graphics.length,
    tapeGraphicChecks: cscan.graphics.filter((g) => g.kind === "tape").length,
    graphicMinRatio: Math.min(...cscan.graphics.map((g) => g.ratio)),
    clipIssues: cscan.clipped,
    docScrollWidth: cscan.docScrollWidth,
    fontTooSmall: cscan.tooSmall,
    expectedShells: convergedExpectedShells,
    failures: convergedFailures,
    notes: convergedNotes,
    screenshots: [convergedViewportShot, convergedFullShot, convergedRecentsShot],
    result: convergedFailures.length === 0 ? "PASS" : "FAIL",
  };
  const convergedReportPath = resolve(convergedOutDir, "render-smoke-converged-report.json");
  writeFileSync(convergedReportPath, JSON.stringify(convergedReport, null, 2), "utf-8");

  // ---- 15. SIM-WIDGET-MOUNT-1（471）：BeatPad 挂载面渲染烟测 ----
  // gallery.html?surface=beatpad 全离线 fixture（渲染生产挂载组件本体
  // BeatPadRhythmCard——导师面板节奏环节区产品入口）。断言面（卡面）：
  //  ① 挂载可见性：tutor 槽位（v5-project-tutor）内 data-beatpad-rhythm-card 恰一、
  //    TAP/反馈位空态/BPM 缺测诚实态（--.-）/应用速度无估计禁用（不出网的结构面）；
  //  ② 交互断言：TAP 三击（>150ms 防抖间隔）→ BPM 显形（非缺测）+ 应用钮转可用
  //    （不点击——apply 真发链路由 E2E mock /agent/invoke 覆盖）；
  //  ③ 演示拍号不写工程披露在场（4 档局部态钮 + 注记行）；
  //  ④ 对比度/字号/裁切扫描 + 零外部请求 + 截图。
  const beatpadFailures = [];
  const beatpadNotes = [];
  const beatpadOutDir = runArtifactDir("SIM-WIDGET-MOUNT-1");
  const beatpadScreensDir = resolve(beatpadOutDir, "screens");
  mkdirSync(beatpadScreensDir, { recursive: true });
  const beatpadUrl = `${galleryUrl}?surface=beatpad`;
  const beatpadRequests = [];
  const onBeatpadRequest = (r) => beatpadRequests.push(r.url());
  page.on("request", onBeatpadRequest);
  await page.goto(beatpadUrl, { waitUntil: "networkidle" });
  await page.waitForSelector("[data-beatpad-fixture]");
  await page.waitForTimeout(200);
  const beatpadOrigin = new URL(page.url()).origin;
  const beatpadExternalRequests = beatpadRequests.filter((u) => {
    if (u.startsWith("data:") || u.startsWith("blob:")) return false;
    return !u.startsWith(beatpadOrigin);
  });
  page.off("request", onBeatpadRequest);
  beatpadNotes.push(`beatpadUrl=${beatpadUrl}`);

  // ② TAP 三击（浏览器真实 click，间隔 >150ms 防抖线）→ BPM 显形 + apply 可用。
  const tapSel = "[data-beatpad-tap]";
  const tapLocator = page.locator(tapSel).first();
  for (let i = 0; i < 3; i += 1) {
    await tapLocator.click({ force: true });
    await page.waitForTimeout(220); // > TAP_MIN_INTERVAL_MS(150)，< 会话切割 2500ms
  }

  const beatpadDom = await page.evaluate(() => {
    const $ = (sel) => document.querySelector(sel);
    const root = $("[data-beatpad-fixture]");
    const card = $("[data-beatpad-rhythm-card]");
    const slot = $("[data-gallery-tutor-slot]");
    return {
      rootPresent: !!root,
      fixtureNotice: !!$('[data-fixture="notice"]'),
      tutorSlotPresent: !!slot,
      slotHasTutorClass: slot ? slot.classList.contains("v5-project-tutor") : false,
      rhythmCards: document.querySelectorAll("[data-beatpad-rhythm-card]").length,
      cardInSlot: slot ? !!slot.querySelector("[data-beatpad-rhythm-card]") : false,
      tapPresent: !!card?.querySelector("[data-beatpad-tap]"),
      bpmAttr: card?.querySelector("[data-beatpad-bpm]")?.getAttribute("data-beatpad-bpm") ?? null,
      bpmText: card?.querySelector("[data-beatpad-bpm]")?.textContent?.trim() ?? "",
      tapMetaText: card?.querySelector("[data-beatpad-tapmeta]")?.textContent?.trim() ?? "",
      feedbackState: card?.querySelector("[data-beatpad-feedback]")?.getAttribute("data-beatpad-feedback") ?? null,
      feedbackText: card?.querySelector("[data-beatpad-feedback]")?.textContent?.trim() ?? "",
      applyDisabled: card?.querySelector("[data-beatpad-apply]")?.disabled ?? null,
      applyPresent: !!card?.querySelector("[data-beatpad-apply]"),
      resetPresent: !!card?.querySelector("[data-beatpad-reset]"),
      timesigDefault: card?.querySelector("[data-beatpad-timesig]")?.getAttribute("data-beatpad-timesig") ?? null,
      sigOptions: [...(card?.querySelectorAll("[data-beatpad-sig]") ?? [])].map((e) => e.getAttribute("data-beatpad-sig")),
      sigNoteText: card?.querySelector(".beatpad-sig-note")?.textContent?.trim() ?? "",
      metroToggleState: card?.querySelector("[data-beatpad-metro-toggle]")?.getAttribute("data-beatpad-metro-toggle") ?? null,
    };
  });

  const beatpadAssert = (name, ok, detail) => {
    if (!ok) beatpadFailures.push(`BEATPAD: ${name} — ${detail}`);
  };

  beatpadAssert("fixture 根节点+标注在场", beatpadDom.rootPresent && beatpadDom.fixtureNotice, JSON.stringify({ root: beatpadDom.rootPresent, notice: beatpadDom.fixtureNotice }));
  beatpadAssert("tutor 槽位在场（v5-project-tutor 挂载形态）", beatpadDom.tutorSlotPresent && beatpadDom.slotHasTutorClass, `slot=${beatpadDom.tutorSlotPresent} class=${beatpadDom.slotHasTutorClass}`);
  beatpadAssert("挂载可见：节奏环节卡恰一处且在 tutor 槽位内", beatpadDom.rhythmCards === 1 && beatpadDom.cardInSlot, `cards=${beatpadDom.rhythmCards} inSlot=${beatpadDom.cardInSlot}`);
  beatpadAssert("控件锚点齐备（TAP/应用/重置/试听）", beatpadDom.tapPresent && beatpadDom.applyPresent && beatpadDom.resetPresent && beatpadDom.metroToggleState === "off", JSON.stringify({ tap: beatpadDom.tapPresent, apply: beatpadDom.applyPresent, reset: beatpadDom.resetPresent, metro: beatpadDom.metroToggleState }));
  beatpadAssert("反馈位空态引导在场", beatpadDom.feedbackState === "empty" && beatpadDom.feedbackText.includes("敲 TAP 测速"), `state=${beatpadDom.feedbackState} text=${beatpadDom.feedbackText}`);
  beatpadAssert("演示拍号默认 4/4 + 四档局部态钮齐备", beatpadDom.timesigDefault === "4/4" && JSON.stringify(beatpadDom.sigOptions) === JSON.stringify(["2/4", "3/4", "4/4", "6/8"]), `timesig=${beatpadDom.timesigDefault} sigs=${JSON.stringify(beatpadDom.sigOptions)}`);
  beatpadAssert("演示拍号不写工程披露在场", beatpadDom.sigNoteText.includes("演示拍号") && beatpadDom.sigNoteText.includes("不写入工程"), beatpadDom.sigNoteText);
  beatpadAssert("tap 后 BPM 显形（缺测占位消失，数值有限）", beatpadDom.bpmAttr !== null && beatpadDom.bpmAttr !== "" && Number.isFinite(Number(beatpadDom.bpmAttr)) && Number(beatpadDom.bpmAttr) > 0, `bpmAttr=${beatpadDom.bpmAttr} text=${beatpadDom.bpmText}`);
  beatpadAssert("tap 后 tapmeta 显示样本数（非「敲两下起测」）", beatpadDom.tapMetaText.includes("taps="), beatpadDom.tapMetaText);
  beatpadAssert("tap 后应用速度钮转可用（估计在场；本面不点击——真发链路由 E2E 覆盖）", beatpadDom.applyDisabled === false, `applyDisabled=${beatpadDom.applyDisabled}`);
  beatpadAssert("fixture 零外部请求（不出网）", beatpadExternalRequests.length === 0, JSON.stringify(beatpadExternalRequests.slice(0, 6)));

  const bscan = await scanFn();
  beatpadAssert("正文对比度 ≥4.5:1", bscan.text.length === 0, JSON.stringify(bscan.text.slice(0, 6)));
  beatpadAssert("最小字号 ≥13px", bscan.tooSmall.length === 0, JSON.stringify(bscan.tooSmall.slice(0, 6)));
  if (bscan.clipped.length > 0) beatpadFailures.push(`BEATPAD-CLIP: 裁切/溢出 ${JSON.stringify(bscan.clipped.slice(0, 6))}`);
  if (bscan.docScrollWidth > 1440) beatpadFailures.push(`BEATPAD-OVERFLOW: 文档横向溢出 scrollWidth=${bscan.docScrollWidth} > 1440`);

  const beatpadViewportShot = resolve(beatpadScreensDir, "beatpad-viewport-1440x900.png");
  const beatpadFullShot = resolve(beatpadScreensDir, "beatpad-full.png");
  await page.screenshot({ path: beatpadViewportShot, type: "png" });
  await page.screenshot({ path: beatpadFullShot, type: "png", fullPage: true });
  const beatpadCardShot = resolve(beatpadScreensDir, "beatpad-rhythm-card-closeup.png");
  try {
    await page.locator("[data-beatpad-rhythm-card]").first().screenshot({ path: beatpadCardShot });
  } catch {
    beatpadNotes.push("rhythm card closeup screenshot failed (non-fatal)");
  }

  const beatpadReport = {
    run: "SIM-WIDGET-MOUNT-1 beatpad mount render smoke",
    date: new Date().toISOString(),
    url: beatpadUrl,
    viewport: "1440x900@1",
    reducedMotion: "reduce",
    externalRequestCount: beatpadExternalRequests.length,
    dom: beatpadDom,
    textContrastMin: bscan.textMin,
    clipIssues: bscan.clipped,
    docScrollWidth: bscan.docScrollWidth,
    fontTooSmall: bscan.tooSmall,
    failures: beatpadFailures,
    notes: beatpadNotes,
    screenshots: [beatpadViewportShot, beatpadFullShot, beatpadCardShot],
    result: beatpadFailures.length === 0 ? "PASS" : "FAIL",
  };
  const beatpadReportPath = resolve(beatpadOutDir, "render-smoke-beatpad-report.json");
  writeFileSync(beatpadReportPath, JSON.stringify(beatpadReport, null, 2), "utf-8");

  // 388/401: production App entry, read-only HTTP stubs and host bridge only.
  // No real processes/LLM. Proves DOM journey, lifecycle semantics remain a real-stack gate.
  const entryFailures = [];
  const entryAssert = (name, ok, detail = "") => { if (!ok) entryFailures.push(`ENTRY388: ${name} ${detail}`); };
  const entryOutDir = runArtifactDir("CONVERGE-ENTRY-1");
  mkdirSync(entryOutDir, { recursive: true });
  const entryContext = await browser.newContext(guardCommon);
  await entryContext.addInitScript(() => {
    window.__entryPosts = [];
    const listeners = new Set();
    window.chrome = { webview: {
      postMessage: (message) => window.__entryPosts.push(message),
      addEventListener: (_type, listener) => listeners.add(listener),
      removeEventListener: (_type, listener) => listeners.delete(listener),
    } };
    window.__entryDispatch = (payload) => [...listeners].forEach((listener) => listener(new MessageEvent("message", { data: payload })));
  });
  let recentFailure = false;
  let chatRequests = 0;
  let configWrites = 0;
  let recentReads = 0;
  await entryContext.route("**/agent/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    let body = {};
    let status = 200;
    if (path === "/agent/launcher/recent-projects") {
      recentReads++;
      status = recentFailure ? 503 : 200;
      body = recentFailure ? { status: "error", error: "fixture kernel unavailable", kernel_unavailable: true } : { status: "ok", project_result_cards: ROUTE_RECENTS };
    } else if (path === "/agent/launcher/greeting") body = { status: "ok", reply: "fixture greeting", recent_count: 2 };
    else if (path === "/agent/ui/state") body = { project: { project_path: "D:/route-fixtures/current.vit" }, tracks: [] };
    else if (path === "/agent/config") {
      if (route.request().method() === "POST") configWrites++;
      body = { config: { baseUrl: "", defaultModel: "", apiKey: "" } };
    } else if (path === "/agent/chat") { chatRequests++; body = { error: "unexpected chat" }; }
    await route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
  });
  const entryPage = await entryContext.newPage();
  const entryUrl = `${appUrl}?surface=launcher`;
  try {
    await entryPage.goto(entryUrl, { waitUntil: "networkidle" });
    await entryPage.waitForSelector("[data-launcher-recent-open]");
    const bottomLeft = async (selector) => entryPage.locator(selector).evaluate((button) => {
      const b = button.getBoundingClientRect();
      return b.x < innerWidth / 3 && b.bottom > innerHeight - 80 && b.bottom <= innerHeight;
    });
    // SHELL-SETTINGS-DUP-1（426）：live entry 唯一设置入口=左栏 footer
    // [data-entry-rail-foot] [data-entry-rail-settings]（B2a/418 已提供）。converged
    // launcher 抽屉与 project footer 的旧设置按钮在 live entry 下不再渲染（App 不传
    // onOpenSettings），由下方唯一性断言守住；fixture/gallery 路径（无 rail context）
    // 保持各自原有断言不变。
    const railSettings = "[data-entry-rail-foot] [data-entry-rail-settings]";
    entryAssert("startup settings bottom left", await bottomLeft(railSettings));
    await entryPage.locator(railSettings).click();
    await entryPage.waitForSelector("[data-entry-settings][open] .settings-page");
    await entryPage.keyboard.press("Escape");
    entryAssert("Escape closes settings and restores focus", await entryPage.locator(railSettings).evaluate((button) => document.activeElement === button));
    entryAssert("startup settings entry is unique", await entryPage.locator(railSettings).count() === 1 && await entryPage.locator("[data-launcher-settings]").count() === 0 && await entryPage.locator("[data-project-settings]").count() === 0, `rail=${await entryPage.locator(railSettings).count()} drawer=${await entryPage.locator("[data-launcher-settings]").count()} project=${await entryPage.locator("[data-project-settings]").count()}`);
    await entryPage.evaluate(() => window.__entryDispatch({ type: "vit_surface", surface: "project" }));
    await entryPage.waitForSelector("[data-project-root]");
    entryAssert("project settings bottom left", await bottomLeft(railSettings));
    entryAssert("project settings entry is unique (no duplicate in conversation frame)", await entryPage.locator(railSettings).count() === 1 && await entryPage.locator("[data-project-settings]").count() === 0 && await entryPage.locator("[data-launcher-settings]").count() === 0, `rail=${await entryPage.locator(railSettings).count()} project=${await entryPage.locator("[data-project-settings]").count()} drawer=${await entryPage.locator("[data-launcher-settings]").count()}`);
    await entryPage.locator("[data-project-composer] textarea, [data-project-composer] input").fill("保留输入 fixture");
    await entryPage.locator("[data-project-view-launcher]").click();
    await entryPage.waitForSelector('[data-launcher-mode="project-management"]');
    await entryPage.waitForSelector('[data-launcher-drawer][data-drawer-state="ready"] [data-launcher-recent-open]');
    await entryPage.waitForSelector('[data-launcher-root][data-launcher-state="ready"]');
    entryAssert("management new/open usable", await entryPage.locator("[data-launcher-new]").isEnabled() && await entryPage.locator("[data-launcher-choose-file]").isEnabled());
    entryAssert("current project remains open", (await entryPage.locator("[data-launcher-active-project]").innerText()).includes("current.vit"));
    entryAssert("management composer/suggestions absent", await entryPage.locator("[data-launcher-input], [data-launcher-suggestion]").count() === 0);
    entryAssert("management recent list reads real GET contract", await entryPage.locator("[data-launcher-recent-open]").count() === 2 && recentReads >= 2);
    await entryPage.screenshot({ path: resolve(entryOutDir, "management-1440x900.png") });
    await entryPage.locator("[data-launcher-new]").click();
    const newDirective = await entryPage.evaluate(() => window.__entryPosts.filter((p) => p.type === "launcher_directive").at(-1));
    entryAssert("management new governed directive", newDirective?.directive?.action === "new_project" && newDirective?.directive?.requires_governance === true);
    await entryPage.evaluate((requestId) => window.__entryDispatch({ type: "vit_launcher_result", request_id: requestId, status: "canceled" }), newDirective.request_id);
    await entryPage.locator("[data-launcher-choose-file]").click();
    const fileRequest = await entryPage.evaluate(() => window.__entryPosts.filter((p) => p.type === "launcher_choose_file").at(-1));
    entryAssert("management open real file request", !!fileRequest?.request_id);
    await entryPage.evaluate((requestId) => window.__entryDispatch({ type: "vit_launcher_result", request_id: requestId, status: "canceled" }), fileRequest.request_id);
    await entryPage.locator("[data-launcher-return-project]").click();
    entryAssert("project input retained", await entryPage.locator("[data-project-composer] textarea, [data-project-composer] input").inputValue() === "保留输入 fixture");
    await entryPage.locator(railSettings).click();
    await entryPage.waitForSelector("[data-entry-settings][open] .settings-page");
    await entryPage.locator('[data-entry-settings] button[title="关闭设置"]').click();
    await entryPage.locator("[data-project-view-launcher]").click();
    await entryPage.locator('[data-launcher-recent-open="route_fixture_project_healthy"]').click();
    const directive = await entryPage.evaluate(() => window.__entryPosts.filter((p) => p.type === "launcher_directive").at(-1));
    entryAssert("recent card governed host directive", directive?.directive?.action === "open_project" && directive?.directive?.requires_governance === true);
    await entryPage.evaluate((requestId) => window.__entryDispatch({ type: "vit_launcher_result", request_id: requestId, status: "canceled" }), directive.request_id);
    recentFailure = true;
    await entryPage.locator("[data-launcher-return-project]").click();
    await entryPage.locator("[data-project-view-launcher]").click();
    await entryPage.waitForSelector("[data-launcher-drawer-error]");
    entryAssert("kernel failure stays error", await entryPage.locator("[data-launcher-drawer-empty]").count() === 0);
    recentFailure = false;
    await entryPage.locator("[data-launcher-drawer-retry]").click();
    await entryPage.waitForSelector("[data-launcher-recent-open]");
    await entryPage.evaluate(() => window.__entryDispatch({ type: "vit_surface", surface: "launcher" }));
    await entryPage.waitForSelector('[data-launcher-mode="startup"]');
    entryAssert("host launcher clears active project", await entryPage.locator("[data-launcher-return-project], [data-project-root]").count() === 0);
    entryAssert("zero chat/LLM and zero config writes", chatRequests === 0 && configWrites === 0, `chat=${chatRequests} config=${configWrites}`);
    const acks = await entryPage.evaluate(() => window.__entryPosts.filter((p) => p.type === "vit_surface_ack").map((p) => p.surface));
    entryAssert("both internal view directions acknowledge existing bridge", acks.includes("project") && acks.includes("launcher"), JSON.stringify(acks));
    for (const width of [420, 1440]) {
      await entryPage.setViewportSize({ width, height: 900 });
      entryAssert(`settings accessible at ${width}px`, await bottomLeft(railSettings));
      entryAssert(`settings entry stays unique at ${width}px`, await entryPage.locator(railSettings).count() === 1 && await entryPage.locator("[data-launcher-settings], [data-project-settings]").count() === 0);
    }
  } catch (err) { entryFailures.push(`ENTRY388: journey exception ${String(err)}`); }
  finally { await entryContext.close(); }
  writeFileSync(resolve(entryOutDir, "render-smoke-entry-report.json"), JSON.stringify({ date: new Date().toISOString(), url: entryUrl, recentReads, chatRequests, configWrites, failures: entryFailures, result: entryFailures.length ? "FAIL" : "PASS" }, null, 2));
  console.log(`[test:render] ENTRY388_RESULT=${entryFailures.length ? "FAIL" : "PASS"}`);

  await browser.close();
  await server.close();

  console.log(`[test:render] url=${galleryUrl}`);
  console.log(`[test:render] symbols=${dom.symbolCount} matrixOK=${SYMBOL_IDS.every((i) => Object.values(dom.matrix[i] ?? {}).every((n) => n >= 1))}`);
  console.log(`[test:render] textMin=${report.textContrastMin?.ratio} graphicMin=${report.graphicMinRatio} graphics=${report.graphicChecks}`);
  console.log(`[test:render] external=${externalRequests.length} clip=${scan.clipped.length} tooSmall=${scan.tooSmall.length}`);
  console.log(`[test:render] report=${reportPath}`);
  console.log(`[test:render] RESULT=${report.result}`);
  console.log(`[test:render] launcherReport=${launcherReportPath}`);
  console.log(`[test:render] LAUNCHER_RESULT=${launcherReport.result}`);
  console.log(`[test:render] projectReport=${projectReportPath}`);
  console.log(`[test:render] PROJECT_RESULT=${projectReport.result}`);
  console.log(`[test:render] loadingReport=${loadingReportPath}`);
  console.log(`[test:render] LOADING_RESULT=${loadingReport.result}`);
  console.log(`[test:render] fidelityReport=${fidelityReportPath}`);
  console.log(`[test:render] FIDELITY_RESULT=${fidelityReport.result}`);
  console.log(`[test:render] shadowboxReport=${shadowboxReportPath}`);
  console.log(
    `[test:render] SHADOWBOX_RESULT=${shadowboxReport.result} launcherUserFrame=${JSON.stringify(ldom.userMsgFrame)} projectUserFrame=${JSON.stringify(pdDom.userMsgFrame)}`
  );
  console.log(`[test:render] recTapeReport=${recTapeReportPath}`);
  console.log(
    `[test:render] REC-TAPE_RESULT=${recTapeReport.result} tapeBadges=${ldom.tapeBadgeCount} tapeRows=${ldom.tapeRecentRows} tapeMinContrast=${recTapeReport.launcherTape.tapeGraphicMinRatio}`
  );
  console.log(`[test:render] widgetsReport=${widgetsReportPath}`);
  console.log(
    `[test:render] WIDGETS_RESULT=${widgetsReport.result} audioPlayers=${widgetDom.audioPlayers} comparePairs=${widgetDom.comparePairs} cardCollapse=${widgetDom.cardLayoutCollapse} external=${widgetExternalRequests.length}`
  );
  console.log(`[test:render] convergedReport=${convergedReportPath}`);
  console.log(
    `[test:render] CONVERGED_RESULT=${convergedReport.result} tapeRows=${cDom.recentsTape.length} messageRows=${cDom.messageRows} governance=${cDom.governance} tapeGraphics=${convergedReport.tapeGraphicChecks}`
  );
  console.log(`[test:render] beatpadReport=${beatpadReportPath}`);
  console.log(
    `[test:render] BEATPAD_RESULT=${beatpadReport.result} rhythmCards=${beatpadDom.rhythmCards} bpm=${beatpadDom.bpmAttr} applyDisabled=${beatpadDom.applyDisabled} external=${beatpadExternalRequests.length}`
  );
  const allFailures = [...failures, ...launcherFailures, ...projectFailures, ...loadingFailures, ...fidelityFailures, ...appFailures, ...recTapeFailures, ...widgetFailures, ...convergedFailures, ...beatpadFailures, ...entryFailures];
  if (allFailures.length > 0) {
    for (const f of allFailures) console.error(`[test:render] FAIL: ${f}`);
    process.exit(1);
  }
  process.exit(0);
}

main().catch((err) => {
  console.error("[test:render] ABORT:", err);
  process.exit(1);
});
