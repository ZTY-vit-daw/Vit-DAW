// 397 extension of the existing Vite + Playwright render-smoke pattern.
// 398 (SCORE-GUI-FOLLOW-1) extension: two-way selection sync DOM assertions —
// GUI track change drives the workbench (edge-triggered follow), explicit
// workbench picks echo select_track to the agent, dirty targets ask instead of
// forcing, and a cancelled target is never re-pushed by the poller.
// 451 (SCORE-DRAFT-UI-1) + 452 (SCORE-DRAFT-PROMOTE-1) extension: one draft-sidebar
// scenario on the same real App/Workbench mount — draft rows list (present + rest
// tags), per-row explicit promote entries (wired-452), and the T9 red line: promote
// only fires through the confirm dialog with an explicit target track (recorded in
// promotes[]; without a confirm, writes[] stays apply-only), and the count attribute.
// 462 (SCORE-EDIT-PITCH-DRAG-1) extension: click position = target pitch (staff
// line mapping via data-score-pitch-geom), vertical drag re-pitch with the time
// slot intact, and post-apply draggability of reloaded notes (fresh kernel ids).
// argv[3] overrides the artifact base directory (default
// unchanged: coord/runs/SCORE-GUI-FOLLOW-1/<argv[2]>).
// Runs the real index.html -> App -> Workbench -> ScoreTrackWorkbench mount.
// All HTTP state/tool replies below are fixtures: this is zero-stack rendering,
// not kernel, Godot selection, persistence, or J1-J3 real-stack acceptance.
import assert from "node:assert/strict";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createServer } from "vite";
import { chromium } from "playwright";

const webuiRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const outBase = process.argv[3] ? resolve(process.argv[3]) : resolve(webuiRoot, "../../coord/runs/SCORE-GUI-FOLLOW-1");
const outDir = resolve(outBase, process.argv[2] || `render_${new Date().toISOString().replace(/[^0-9]/g, "")}`);
mkdirSync(resolve(outDir, "screens"), { recursive: true });
const report = { schema_version: "score_binding_render.v1", boundary: "zero-stack, production App/Workbench mount, HTTP fixtures", assertions: [], errors: [] };
const check = (name, condition) => { report.assertions.push({ name, passed: !!condition }); assert.ok(condition, name); };
const original = [{ id: "note-a", pitch: 72, start: 0, length: .5 }];
const state = {
  status: "ok", project: { initialized: true, project_path: "fixture:/score-397.vit", track_count: 4 },
  tracks: [
    { id: "a", track_id: "a", name: "主题旋律", clips: [{ id: "a1", name: "八小节主题", clip_type: "midi" }] },
    { id: "b", track_id: "b", name: "第二旋律", clips: [{ id: "b1", name: "待读片段", clip_type: "midi" }] },
    { id: "many", track_id: "many", name: "多段旋律", clips: [{ id: "m1", name: "前奏", clip_type: "midi" }, { id: "m2", name: "尾声", clip_type: "midi" }, { id: "audio1", clip_type: "wave" }] },
    { id: "empty", track_id: "empty", name: "空轨道", clips: [] }
  ], ui_context: {}, artifacts: [], macro_controls: [], project_history: {}, authority_mode: "agent"
};
const notes = new Map(["a1", "b1", "m1", "m2"].map((id) => [id, [...original]]));
let failB = false;
const writes = [];
const selects = [];
// 451 draft fixtures: one normal row + one rest row; saves are recorded but never
// touch `notes`/`writes` (draft storage is agent-side, no track write path).
const draftRows = [
  { asset_id: "draft_0123456789abcdef", relative_path: "items/draft_0123456789abcdef.mid", display_name: "八小节主题", content_sha256: "fixture", size_bytes: 220, time_signature: { numerator: 2, denominator: 4 }, tempo_bpm: 120, container_length_beats: 8, note_count: 1, created_at: "2026-11-21T01:00:00Z", updated_at: "2026-11-21T01:00:00Z", source_note: "score_workbench_ui", unknown_fields: false, integrity: "", promotion_blocked: false, state: "present" },
  { asset_id: "draft_f00d000000000001", relative_path: "items/draft_f00d000000000001.mid", display_name: "四拍空拍", content_sha256: "fixture", size_bytes: 88, time_signature: { numerator: 2, denominator: 4 }, tempo_bpm: 120, container_length_beats: 4, note_count: 0, created_at: "2026-11-21T01:00:00Z", updated_at: "2026-11-21T01:00:00Z", source_note: "score_workbench_ui", unknown_fields: false, integrity: "", promotion_blocked: false, state: "present" }
];
const draftUsage = { draft_count: 2, total_bytes: 308, count_over: false, bytes_over: false };
const draftSaves = [];
const promotes = [];
let browser;
let server;
try {
  server = await createServer({ root: webuiRoot, server: { host: "127.0.0.1", port: 0, strictPort: false }, logLevel: "error" });
  await server.listen();
  const address = server.httpServer.address();
  const base = `http://127.0.0.1:${address.port}`;
  browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  page.on("pageerror", (error) => report.errors.push(error.message));
  await page.route("**/agent/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    let reply = { status: "ok" };
    if (path === "/agent/ui/state") reply = state;
    else if (path === "/agent/invoke") {
      const { tool, args = {}, confirmed } = request.postDataJSON();
      if (failB && args.clip_id === "b1") reply = { status: "error", error: "fixture: 片段读取失败" };
      else {
        let result = { status: "ok" };
        if (tool === "analyze_midi_transformations") result.music_context_echo = { tempo_bpm: 120, time_signature_numerator: 2, time_signature_denominator: 4, tempo_setting_count: 1, time_sig_setting_count: 1 };
        if (tool === "get_midi_clip_notes") result.notes = notes.get(args.clip_id) || [];
        if (tool === "get_midi_clip_data") Object.assign(result, { start_seconds: 0, length_seconds: 4 });
        if (tool === "apply_midi_note_patch") {
          writes.push({ args, confirmed });
          notes.set(args.clip_id, args.operations[0].notes.map((note, index) => ({ ...note, id: `saved-${index}` })));
        }
        if (tool === "list_score_drafts") result = { status: "ok", count: draftRows.length, usage: draftUsage, drafts: draftRows };
        if (tool === "save_score_draft") {
          draftSaves.push({ args, confirmed });
          result = { status: "ok", draft: { ...draftRows[0], display_name: args.display_name ?? "", note_count: Array.isArray(args.notes) ? args.notes.length : 0, container_length_beats: args.container_length_beats ?? 8, updated_at: "2026-11-21T02:00:00Z" }, usage: draftUsage };
        }
        if (tool === "load_score_draft") {
          const row = draftRows.find((item) => item.asset_id === args.asset_id) || draftRows[0];
          result = { status: "ok", draft: row, payload: { format: "smf", division: 480, size_bytes: row.size_bytes, tempo_bpm: row.tempo_bpm, tempo_count: 1, time_signature: row.time_signature, signature_count: 1, notes: row.note_count === 0 ? [] : [{ pitch: 72, velocity: 100, start_beats: 0, length_beats: 0.5 }] } };
        }
        if (tool === "delete_score_draft") result = { status: "ok", deleted: args.asset_id, remaining_draft_count: draftRows.length - 1, usage: draftUsage };
        if (tool === "promote_score_draft") {
          // 452: the harness does the read-back before reporting success; the
          // fixture returns a verified receipt (notes draft on 旋律轨 at beat 0).
          promotes.push({ args, confirmed });
          result = { status: "ok", promoted: true, asset_id: args.asset_id, draft_still_present: true, clip_id: "clip_452", new_clip_id: "clip_452", track_id: "a", track_name: "主题旋律", start_beats: args.start_beats ?? 0, container_length_beats: 8, note_count: 1, rest_promote: false, read_back: { notes_verified: 1, notes_match: true, length_match: true, length_beats: 8, length_seconds: 4 } };
        }
        if (tool === "select_track") {
          selects.push({ track_id: args.track_id, source: request.postDataJSON().source ?? "" });
          result = { status: "ok", ui_action: "focus_track", track_id: args.track_id };
        }
        reply = { status: "ok", result };
      }
    } else if (path === "/agent/config") reply = { status: "ok", config: {}, has_api_key: false };
    else if (path === "/agent/events") reply = { status: "ok", events: [] };
    else if (path === "/agent/artifacts") reply = { status: "ok", artifacts: [] };
    else if (path === "/agent/history/conversation") reply = { status: "ok", messages: [] };
    await route.fulfill({ contentType: "application/json", body: JSON.stringify(reply) });
  });
  await page.route("**/health", (route) => route.fulfill({ contentType: "application/json", body: '{"status":"ok"}' }));
  await page.goto(`${base}/app/?surface=workbench`, { waitUntil: "domcontentloaded" });
  await page.locator('[data-workbench-tab="score"]').click();
  await page.waitForSelector("[data-score-binding-root]");
  await page.waitForSelector('.score-track-item[data-score-track-id="a"]');
  check("production Workbench mounts the binding container", await page.locator(".app-shell-workbench [data-score-binding-root]").count() === 1);
  check("no implicit clip editing before track selection", await page.locator("[data-score-root]").count() === 0);
  await page.locator('.score-track-item[data-score-track-id="empty"]').click();
  check("empty track has an honest empty state", (await page.locator("[data-score-binding-empty]").textContent()).includes("还没有 MIDI"));
  await page.locator('.score-track-item[data-score-track-id="many"]').click();
  check("multi-clip track waits for explicit selection", await page.locator("[data-score-root]").count() === 0);
  check("clip picker excludes audio", JSON.stringify(await page.locator("[data-score-clip-select] option").evaluateAll((options) => options.map((option) => option.value))) === JSON.stringify(["", "m1", "m2"]));
  await page.selectOption("[data-score-clip-select]", "m2");
  await page.waitForSelector('[data-score-write-ready="true"]');
  check("selected track and clip identity visible", (await page.locator("[data-score-editing-target]").textContent()).includes("多段旋律 · 尾声"));
  await page.locator('.score-track-item[data-score-track-id="a"]').click();
  await page.waitForSelector('[data-score-write-ready="true"]');
  // 462 geometry helpers (used by edit() and the pitch/drag scenarios): the svg
  // element box is the render-coordinate origin; data-score-pitch-geom carries the
  // staff-line mapping (topLineY = F5 line, stepY = one natural diatonic step).
  const DIATONIC = [0, 2, 4, 5, 7, 9, 11];
  const stepsFromF5 = (pitch) => {
    const octave = Math.floor(pitch / 12) - 1;
    let letter = 0;
    for (let i = 0; i < DIATONIC.length; i++) if (DIATONIC[i] <= pitch % 12) letter = i;
    return 38 - (octave * 7 + letter); // F5 = octave 5, letter F(3)
  };
  const parseGeom = (raw) => {
    const map = new Map();
    for (const part of String(raw).split(";")) {
      const m = /^m([0-9]+):([0-9.]+),([0-9.]+)$/.exec(part);
      if (m) map.set(Number(m[1]), { top: Number(m[2]), step: Number(m[3]) });
    }
    return map;
  };
  const clickPos = async (tick, pitch) => {
    const geo = parseGeom(await page.locator("[data-score-svg]").getAttribute("data-score-pitch-geom")).get(0);
    const box = await page.locator("[data-score-svg] svg").boundingBox();
    const rows = await page.locator("[data-score-svg]").getAttribute("data-score-tick-rows");
    const row0 = String(rows).split(";").find((part) => part.startsWith("m0:")) ?? "";
    const pair = row0.split(",").map((item) => item.replace(/^m[0-9]+:/, "")).find((item) => item.startsWith(`${tick}@`));
    if (!pair) throw new Error(`no tick anchor m0:${tick} (rows=${rows})`);
    const x = Number(pair.split("@")[1]);
    return { x: box.x + x, y: box.y + geo.top + stepsFromF5(pitch) * geo.step };
  };
  const domModel = async () => JSON.parse(await page.locator("[data-score-root]").getAttribute("data-score-model"));
  const edit = async () => {
    // 462: click the tick-0 note head at its own staff position (select, not place —
    // a y picked off-staff would now carry pitch semantics), then resize to a quarter.
    const pos = await clickPos(0, 72);
    await page.mouse.click(pos.x, pos.y);
    await page.locator('[data-score-dur="4"]').click();
    await page.waitForSelector('[data-score-dirty="true"]');
  };
  await edit();
  const edited = await page.locator("[data-score-root]").getAttribute("data-score-model");
  await page.locator('.score-track-item[data-score-track-id="b"]').click();
  await page.waitForSelector("[data-score-switch-confirm]");
  await page.locator("[data-score-switch-cancel]").click();
  check("cancel keeps A identity and edited buffer", await page.locator("[data-score-root]").getAttribute("data-score-clip-id") === "a1" && await page.locator("[data-score-root]").getAttribute("data-score-model") === edited);
  await page.screenshot({ path: resolve(outDir, "screens/desktop-editing.png") });
  failB = true;
  await page.locator('.score-track-item[data-score-track-id="b"]').click();
  await page.locator("[data-score-switch-discard]").click();
  await page.waitForFunction(() => document.querySelector("[data-score-root]")?.getAttribute("data-score-status")?.includes("装载失败"));
  check("failed B reload cannot write old A buffer", await page.locator("[data-score-apply]").isDisabled() && writes.length === 0 && await page.locator("[data-score-root]").getAttribute("data-score-model") !== edited);
  failB = false; // 398: the failure fixture only guards that window; later legs load b1 normally.
  await page.screenshot({ path: resolve(outDir, "screens/failed-load.png") });
  await page.locator('.score-track-item[data-score-track-id="a"]').click();
  await page.waitForSelector('[data-score-write-ready="true"]');
  await edit();
  await page.locator("[data-score-apply]").click();
  await page.locator("[data-score-confirm-apply]").click();
  await page.waitForSelector('[data-score-apply-state="saved"]');
  check("explicit apply uses only loaded track/clip with confirmation", writes.length === 1 && writes[0].args.track_id === "a" && writes[0].args.clip_id === "a1" && writes[0].confirmed === true);

  // SCORE-EDIT-PITCH-DRAG-1 (462): click position = target pitch (staff-line mapping),
  // vertical drag re-pitches with the time slot intact, and notes stay draggable after
  // an apply+reload (fresh kernel ids). Real pointer events on the production bundle;
  // helpers (stepsFromF5/parseGeom/clickPos/domModel) are shared with edit() above.
  // P1/P3: two clicks on the same empty tick at two staff positions -> two pitches.
  const g4 = await clickPos(4, 67);
  await page.mouse.click(g4.x, g4.y);
  await page.waitForSelector('[data-score-dirty="true"]');
  check("462 click empty staff position places a note at the clicked pitch (G4)", await domModel().then((model) => model.notes.some((note) => note.startBeats === 1 && note.lengthBeats === 1 && note.pitch === 67)));
  await page.locator("[data-score-discard]").click();
  await page.waitForSelector('[data-score-dirty="false"]');
  const g5 = await clickPos(4, 79);
  await page.mouse.click(g5.x, g5.y);
  await page.waitForSelector('[data-score-dirty="true"]');
  check("462 another staff position at the same tick yields another pitch (G5)", await domModel().then((model) => model.notes.some((note) => note.startBeats === 1 && note.pitch === 79)));
  await page.locator("[data-score-discard]").click();
  await page.waitForSelector('[data-score-dirty="false"]');
  // P5: vertical drag on the loaded note (C5 -> E5), time slot unchanged, no auto write.
  const head0 = await clickPos(0, 72);
  const upP5 = await clickPos(0, 76);
  await page.mouse.move(head0.x, head0.y);
  await page.mouse.down();
  await page.mouse.move(head0.x, upP5.y, { steps: 6 });
  await page.mouse.up();
  await page.waitForSelector('[data-score-dirty="true"]');
  check("462 vertical drag re-pitches the note with the time slot unchanged (C5->E5)", await domModel().then((model) => {
    const note = model.notes.find((item) => item.startBeats === 0);
    return !!note && note.pitch === 76 && note.lengthBeats === 1;
  }));
  check("462 vertical drag stays a local-buffer edit (no auto kernel write)", writes.length === 1);
  await page.locator("[data-score-apply]").click();
  await page.locator("[data-score-confirm-apply]").click();
  await page.waitForSelector('[data-score-apply-state="saved"]');
  check("462 apply #2 carries the re-pitched note", writes.length === 2 && writes[1].args.operations[0].notes.some((note) => note.start === 0 && note.pitch === 76));
  // P7: after apply+reload the note carries a fresh kernel id and is still draggable.
  const head7 = await clickPos(0, 76);
  const upP7 = await clickPos(0, 79);
  await page.mouse.move(head7.x, head7.y);
  await page.mouse.down();
  await page.mouse.move(head7.x, upP7.y, { steps: 6 });
  await page.mouse.up();
  await page.waitForSelector('[data-score-dirty="true"]');
  check("462 reloaded note (new kernel id) is draggable after apply", await domModel().then((model) => {
    const note = model.notes.find((item) => item.startBeats === 0);
    return !!note && note.pitch === 79 && String(note.id).startsWith("saved-");
  }));
  await page.locator("[data-score-apply]").click();
  await page.locator("[data-score-confirm-apply]").click();
  await page.waitForSelector('[data-score-apply-state="saved"]');
  check("462 apply #3 carries the post-apply drag result", writes.length === 3 && writes[2].args.operations[0].notes.some((note) => note.start === 0 && note.pitch === 79));
  await page.screenshot({ path: resolve(outDir, "screens/pitch-drag-462.png") });

  // SCORE-DRAFT-UI-1 (451) + SCORE-DRAFT-PROMOTE-1 (452): one draft-sidebar scenario
  // on the same real mount — rows/tri-state/rest tags render, per-row promote entries
  // are wired, and the T9 red line holds: promote fires only through the confirm
  // dialog with an explicit target track, and nothing but apply_midi_note_patch ever
  // lands in the recorded writes[] (promotes are agent-side assembly, recorded apart).
  await page.waitForSelector('[data-score-drafts-state="ready"]');
  check("draft sidebar mounts on the real workbench with the full list", (await page.locator("[data-score-drafts]").getAttribute("data-score-draft-count")) === "2" && (await page.locator("[data-score-draft-row]").count()) === 2);
  check("rest draft is tagged and labelled (休止草稿显示)", await page.locator('[data-score-draft-row][data-score-draft-rest="true"]').count() === 1 && (await page.locator('[data-score-draft-row][data-score-draft-rest="true"]').textContent()).includes("休止草稿"));
  const promoteButtons = page.locator("[data-score-draft-promote]");
  check("per-row promote entries wired (452, T9 explicit only)", (await promoteButtons.count()) === 2 && (await promoteButtons.nth(0).getAttribute("data-score-draft-promote-state")) === "wired-452" && !(await promoteButtons.nth(0).isDisabled()) && (await promoteButtons.nth(1).getAttribute("data-score-draft-promote-eligible")) === "true");
  check("no confirm yet: zero promote invokes, writes stay apply-only (T9 red line)", promotes.length === 0 && writes.every((write) => write.args && write.args.operations !== undefined) && draftSaves.length === 0);
  // Full explicit promote journey: open dialog → empty target = disabled → explicit
  // track → confirm → single confirmed invoke → receipt in the status line.
  await promoteButtons.nth(0).click();
  await page.waitForSelector('[data-score-draft-promote-confirm]');
  check("promote dialog demands an explicit target track (no default)", await page.locator("[data-score-draft-promote-confirm-apply]").isDisabled());
  await page.locator("[data-score-draft-promote-track-input]").fill("主题旋律");
  check("explicit target unlocks the confirm (start beats default 0)", !(await page.locator("[data-score-draft-promote-confirm-apply]").isDisabled()));
  await page.locator("[data-score-draft-promote-confirm-apply]").click();
  await page.waitForFunction(() => (document.querySelector("[data-score-status]")?.textContent ?? "").includes("回读一致"), null, { timeout: 8000 });
  check("promote receipt verified by read-back and disclosed with copy semantics", promotes.length === 1 && promotes[0].confirmed === true && promotes[0].args.target_track === "主题旋律" && promotes[0].args.start_beats === 0 && (await page.locator("[data-score-status]").textContent()).includes("草稿保留"));
  check("promote journey adds no apply writes (agent-side assembly apart from apply)", writes.every((write) => write.args && write.args.operations !== undefined) && draftSaves.length === 0);
  await page.screenshot({ path: resolve(outDir, "screens/draft-sidebar.png") });

  // SCORE-GUI-FOLLOW-1 (398): two-way selection sync, zero-stack DOM face.
  check("explicit score picks echo select_track to the agent", selects.length >= 5 && selects.every((pick) => pick.track_id && pick.source === "ask_vit_webui_score"));
  check("gui follow disclosure attribute present", ["", "pending", "confirmed"].includes(await page.locator("[data-score-binding-root]").getAttribute("data-score-gui-follow")));
  state.selected_track = { track_id: "b", name: "第二旋律" };
  state.ui_context = { selected_track_id: "b", selected_clip_id: "b1" };
  await page.waitForFunction(() => document.querySelector("[data-score-root]")?.getAttribute("data-score-clip-id") === "b1", null, { timeout: 15000 });
  check("GUI track change drives the score workbench (followed once, clip bound)", (await page.locator("[data-score-editing-target]").textContent()).includes("第二旋律 · 待读片段") && (await page.locator('.score-track-item[data-score-track-id="b"]').getAttribute("aria-pressed")) === "true");
  await page.waitForSelector('[data-score-write-ready="true"]', { timeout: 15000 });
  await page.waitForFunction(() => document.querySelector("[data-score-binding-root]")?.getAttribute("data-score-gui-follow") === "confirmed", null, { timeout: 8000 });
  check("GUI state confirms our select (pending -> confirmed)", true);
  await edit();
  state.selected_track = { track_id: "many", name: "多段旋律" };
  await page.waitForSelector("[data-score-switch-confirm]", { timeout: 15000 });
  check("dirty GUI change asks instead of forcing", (await page.locator("[data-score-switch-confirm]").textContent()).includes("多段旋律") && (await page.locator("[data-score-root]").getAttribute("data-score-clip-id")) === "b1");
  await page.locator("[data-score-switch-cancel]").click();
  await page.waitForTimeout(2600);
  check("cancelled target is not re-pushed by the poller (no grab-back)", (await page.locator("[data-score-switch-confirm]").count()) === 0 && (await page.locator("[data-score-root]").getAttribute("data-score-clip-id")) === "b1" && (await page.locator("[data-score-root]").getAttribute("data-score-dirty")) === "true");
  state.selected_track = { track_id: "empty", name: "空轨道" };
  await page.waitForSelector("[data-score-switch-confirm]", { timeout: 15000 });
  check("a new GUI edge still asks under the dirty guard", (await page.locator("[data-score-switch-confirm]").textContent()).includes("空轨道"));
  await page.locator("[data-score-switch-cancel]").click();
  await page.screenshot({ path: resolve(outDir, "screens/gui-follow-dirty-guard.png") });

  await page.setViewportSize({ width: 420, height: 900 });
  await page.screenshot({ path: resolve(outDir, "screens/narrow.png") });
  const bounds = await page.locator("[data-score-binding-root]").boundingBox();
  check("binding rail fits narrow viewport", bounds.width <= 420 && bounds.x >= 0);
  check("no uncaught render errors", report.errors.length === 0);
  report.status = "PASS";
} catch (failure) {
  report.status = "FAIL";
  report.errors.push(failure.stack || String(failure));
  process.exitCode = 1;
} finally {
  if (browser) await browser.close();
  if (server) await server.close();
  writeFileSync(resolve(outDir, "render-smoke-report.json"), JSON.stringify(report, null, 2));
  console.log(JSON.stringify({ status: report.status, assertions: report.assertions.length, errors: report.errors, outDir }, null, 2));
}
