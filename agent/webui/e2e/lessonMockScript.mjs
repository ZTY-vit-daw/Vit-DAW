/*
 * 520 LESSON-PANEL-1（E-1 骨架腿）：课程面板旅程 mock 脚本面（有状态）。
 *
 * 纪律（同 mockAgentServer.mjs 文件头）：
 * - 不做真 LLM；/agent/lesson/* 全部脚本化；脚本数据只服务本装置；
 * - 回执形状以冻结契约为准（coord/runs/LESSON-PANEL-1/CONTRACT.md §0–§6，
 *   含基线更正表 R1–R7）；E14 material_score 形状=契约 §8-G1 提案。
 * - 状态面：内存 lesson state（章 reset 经 mock 专用控制路由
 *   POST /__e2e/lesson/reset——产品面板永不调用）。
 *
 * 526 LESSON-PANEL-TAIL-1 增量：roster 补 s3（choice_score）/s4（score_click）
 * /s12_listen（listen_only）三步与 reset 章节 score/q6fail/listenonly（契约 §7
 * 场景 #3/#4/#11 缺口）；correct/failed 回执补 record（engine.go:594-598 同款）。
 *
 * 527 LESSON-FINALVERSION-1 增量：versions/status + versions/prepare 路由
 * （契约 §4 形状）、audition 三路由（518 桥面 play/stop/status_material——
 * 本 mock 面内自足，不触 mockAgentServer.mjs）、reset 章节
 * versions/versionsstale/versionsempty（契约 §9 场景 L-S19-VERSIONS 八步）；
 * preference 路由改为就绪面放行（ready=true 才可记录——§5 失败诚实）。
 */

export const LESSON_PROJECT_PATH = "D:/e2e-mock/lesson-demo.vitproj";
export const LESSON_PROJECT_UUID = "lesson-uuid-e2e";

const PRESET_ANSWER_AREA = {
  tracks_added: ["答题一", "答题二", "答题三", "鼓"],
  all_muted: true,
  meter_applied: false,
  click_enabled: false,
  existing_content_untouched: true
};

const stepView = (stepID, kind, title, state, phase = "", extra = {}) => ({
  step_id: stepID,
  kind,
  title,
  state,
  phase,
  attempt: extra.attempt ?? 0,
  result: extra.result ?? "",
  click_enabled: extra.click_enabled ?? false
});

const MATERIAL_SCORES = {
  mat_theme: {
    ok: true,
    ref: "mat_theme",
    bars: [1, 2],
    notes: [
      { start_beats: 4, duration_beats: 1, pitch: 60 },
      { start_beats: 5, duration_beats: 1, pitch: 64 },
      { start_beats: 6, duration_beats: 1, pitch: 67 },
      { start_beats: 7, duration_beats: 1, pitch: 72 }
    ],
    window_start_beats: 4,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  },
  mat_duomi: {
    ok: true,
    ref: "mat_duomi",
    bars: [2, 3],
    notes: [
      { start_beats: 8, duration_beats: 1, pitch: 60 },
      { start_beats: 9, duration_beats: 1, pitch: 62 },
      { start_beats: 10, duration_beats: 1, pitch: 60 },
      { start_beats: 11, duration_beats: 1, pitch: 64 },
      { start_beats: 12, duration_beats: 1, pitch: 65 }
    ],
    window_start_beats: 8,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  },
  // 526 L-Q-SCORE：choice_score 甲/乙并排谱面与 score_click 点选材料（E14 形状同款）。
  mat_step_a: {
    ok: true,
    ref: "mat_step_a",
    bars: [1, 2],
    notes: [
      { start_beats: 4, duration_beats: 1, pitch: 60 },
      { start_beats: 5, duration_beats: 1, pitch: 62 },
      { start_beats: 6, duration_beats: 1, pitch: 64 },
      { start_beats: 7, duration_beats: 1, pitch: 65 }
    ],
    window_start_beats: 4,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  },
  mat_skip_b: {
    ok: true,
    ref: "mat_skip_b",
    bars: [3, 4],
    notes: [
      { start_beats: 8, duration_beats: 1, pitch: 60 },
      { start_beats: 9, duration_beats: 1, pitch: 64 },
      { start_beats: 10, duration_beats: 1, pitch: 67 },
      { start_beats: 11, duration_beats: 1, pitch: 72 }
    ],
    window_start_beats: 8,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  },
  mat_skip_click: {
    ok: true,
    ref: "mat_skip_click",
    bars: [5, 6],
    notes: [
      { start_beats: 16, duration_beats: 1, pitch: 60 },
      { start_beats: 17, duration_beats: 1, pitch: 64 },
      { start_beats: 18, duration_beats: 1, pitch: 65 },
      { start_beats: 19, duration_beats: 1, pitch: 69 },
      { start_beats: 20, duration_beats: 1, pitch: 71 }
    ],
    window_start_beats: 16,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  }
};

const Q1 = {
  question_id: "q_s1_main",
  knowledge_point: "s1",
  type: "choice_listen",
  prompt: "听这段主题：开头连续出现了几个相同的音，它用了哪种手法？",
  options: { A: "级进", B: "同音反复" },
  materials: [{ ref: "mat_theme", bars: [1, 2], listen_gate: "", segment_note_count: 4 }],
  answer: "B",
  click_ordinals: [],
  phrase_only: true
};

const Q2 = {
  question_id: "q_s2_main",
  knowledge_point: "s2",
  type: "score_click",
  prompt: "看谱点选：点出所有级进后折回的音（多点/少点都不算对）",
  options: {},
  materials: [{ ref: "mat_duomi", bars: [2, 3], listen_gate: "", segment_note_count: 5 }],
  answer: "1,3",
  click_ordinals: [1, 3],
  phrase_only: true
};

const Q2_EQUIV = {
  question_id: "q_s2_equiv",
  knowledge_point: "s2",
  type: "choice_listen",
  prompt: "（等价题）听两条旋律，哪一条级进后折回？",
  options: { A: "甲", B: "乙" },
  materials: [{ ref: "mat_theme", bars: [1, 2], listen_gate: "", segment_note_count: 4 }],
  answer: "A",
  click_ordinals: [],
  phrase_only: true
};

// 526 L-Q-SCORE（契约 §7 场景 #3）：choice_score 看谱选择题（甲/乙并排 ScoreCardView）
// 与 score_click 点选题（修正链：多点一错→撤点→全对）。
const Q3_SCORE = {
  question_id: "q_s3_main",
  knowledge_point: "s3",
  type: "choice_score",
  prompt: "看谱选择：哪一条旋律的开头用了跳进（三度及以上）？",
  options: { A: "甲", B: "乙" },
  materials: [
    { ref: "mat_step_a", bars: [1, 2], listen_gate: "", segment_note_count: 4 },
    { ref: "mat_skip_b", bars: [3, 4], listen_gate: "", segment_note_count: 4 }
  ],
  answer: "B",
  click_ordinals: [],
  phrase_only: true
};

const Q4_CLICK = {
  question_id: "q_s4_main",
  knowledge_point: "s4",
  type: "score_click",
  prompt: "看谱点选：点出所有与前一音构成跳进的音（多点/少点都不算对）",
  options: {},
  materials: [{ ref: "mat_skip_click", bars: [5, 6], listen_gate: "", segment_note_count: 5 }],
  answer: "2,4",
  click_ordinals: [2, 4],
  phrase_only: true
};

// correct/failed 回执的 record（engine.go:594-598 同款：T3/T8 节点 done 必带
// 记录——呈现侧用它同步 StepNav 三态/结果徽标，不本地推导）。
const recordFor = (stepID, result, attempts) => ({
  step_id: stepID,
  kind: "knowledge",
  title: `知识点 ${stepID}`,
  result,
  cycle_attempt: attempts,
  submission_count: attempts
});

// 530：teach 相位材料音频映射（engine 的材料 wav manifest mock 镜像）。
// 路径与 mockAgentServer.mjs 的 MATERIAL_AUDITION_GOOD_PATH 逐字对齐（该文件
// 是本文件的消费方——不反向 import 避免循环依赖，常量逐字对齐即可）。
// mat_theme / mat_step_a 可听（play 走 518 good-wav 脚本面）；其余 ref 无映射
// → audio_file_path 缺席 → 面板「试听未就绪」如实披露（fail-honest 两态）。
const MOCK_AUDITION_GOOD_PATH = "D:/e2e-mock/materials/theme.wav";
const TEACH_WAV = {
  mat_theme: MOCK_AUDITION_GOOD_PATH,
  mat_step_a: MOCK_AUDITION_GOOD_PATH
};

// teach 瘦身载荷（lessonrun.TeachPayload 镜像）：主用题 materials 切片 +
// audio_file_path；不带 question/options/answer/click_ordinals（P5 负例由
// e2e 在 DOM 断言）。
const withTeachAudio = (materials) =>
  materials.map((material) => ({ ...material, ...(TEACH_WAV[material.ref] ? { audio_file_path: TEACH_WAV[material.ref] } : {}) }));
const TEACH_PAYLOADS = {
  s1: { materials: withTeachAudio(Q1.materials) },
  s2: { materials: withTeachAudio(Q2.materials) },
  s3: { materials: withTeachAudio(Q3_SCORE.materials) },
  s4: { materials: withTeachAudio(Q4_CLICK.materials) }
};

function initialSteps() {
  return {
    s0_opening: { view: stepView("s0_opening", "opening", "开场", "active"), phase: "" },
    s1: { view: stepView("s1", "knowledge", "知识点1 同音反复", "pending", "teach"), qPhase: "teach", attempts: 0 },
    s2: { view: stepView("s2", "knowledge", "知识点2 级进", "pending", "teach"), qPhase: "teach", attempts: 0 },
    s3: { view: stepView("s3", "knowledge", "知识点3 跳进", "pending", "teach"), qPhase: "teach", attempts: 0 },
    s4: { view: stepView("s4", "knowledge", "知识点4 均分", "pending", "teach"), qPhase: "teach", attempts: 0 },
    s12_listen: { view: stepView("s12_listen", "listen_only", "板块四赏析（只讲不设题）", "pending") },
    // 566：s13 练习步声明八分网格（引擎 StepView.answer_grid 镜像；本课文档
    // answer.grid: eighth）。lesson-journey 场景无编辑器绑定，字段仅供形状一致。
    s13_form_free_curve: { view: { ...stepView("s13_form_free_curve", "practice1_form", "实践一 自由曲线", "pending", "brief"), answer_grid: "eighth" }, practicePhase: "brief", submissions: 0 },
    s19_versions: { view: stepView("s19_versions", "final_versions", "听 YuE2 生成的一版", "pending", "brief"), phase: "brief", preference: "" },
    s20_closing: { view: stepView("s20_closing", "closing", "收局", "pending") }
  };
}

const ROSTER_ORDER = ["s0_opening", "s1", "s2", "s3", "s4", "s12_listen", "s13_form_free_curve", "s19_versions", "s20_closing"];

function freshLessonState() {
  return {
    exists: true,
    resumed: false,
    current: "s0_opening",
    steps: initialSteps(),
    snapshots: [],
    snapSeq: 0,
    softReview: null, // {review_id, status, student_choice}
    saved: false,
    pendingInteraction: null,
    // 527 versions 面（契约 §4 形状的 mock 侧状态机；seq=0 即 A13 空视图）。
    versions: { seq: 0, ready: false, failOnce: false, emptySource: false, stale: false, lastError: null }
  };
}

export function createLessonMock() {
  let lesson = freshLessonState();

  function summary() {
    return {
      lesson_id: "music-creation-unit2",
      project_uuid: LESSON_PROJECT_UUID,
      current_step_id: lesson.current,
      completed: lesson.current === "",
      steps: ROSTER_ORDER.map((stepID) => {
        const entry = lesson.steps[stepID];
        return entry ? { ...entry.view } : stepView(stepID, "knowledge", stepID, "pending");
      })
    };
  }

  function presetFor(stepID) {
    if (stepID === "s13_form_free_curve") {
      return { unmuted_track: "答题一", muted_tracks: ["答题二", "答题三"], meter_applied: true, meter: "4/4", loop_applied: true, loop_region: [0, 8], click_enabled: true, existing_content_untouched: true };
    }
    if (stepID === "s19_versions") {
      return { unmuted_track: "答题三", muted_tracks: ["答题一", "答题二"], meter_applied: true, meter: "2/4", loop_applied: false, click_enabled: false, existing_content_untouched: true };
    }
    return { unmuted_track: "", muted_tracks: [], meter_applied: false, meter: "", loop_applied: false, click_enabled: false, existing_content_untouched: true };
  }

  function advanceTo(stepID) {
    if (lesson.current) {
      lesson.steps[lesson.current].view.state = "done";
    }
    if (stepID) {
      lesson.steps[stepID].view.state = "active";
      lesson.current = stepID;
    } else {
      lesson.current = "";
    }
  }

  function payloadFor(stepID) {
    const entry = lesson.steps[stepID];
    if (stepID === "s1") {
      return entry.qPhase === "main" ? Q1 : undefined;
    }
    if (stepID === "s2") {
      if (entry.qPhase === "main") return Q2;
      if (entry.qPhase === "equivalent") return Q2_EQUIV;
      return undefined;
    }
    if (stepID === "s3") {
      return entry.qPhase === "main" ? Q3_SCORE : undefined;
    }
    if (stepID === "s4") {
      return entry.qPhase === "main" ? Q4_CLICK : undefined;
    }
    return undefined;
  }

  function reset(chapter) {
    lesson = freshLessonState();
    if (chapter === "empty") {
      lesson.exists = false;
    } else if (chapter === "restore") {
      // 课中恢复：s1 已在 main、attempt=1（E5 可复显提示）；E1 回 resumed=true。
      // 注意 view 字段（phase/attempt）与脚本字段（qPhase/attempts）同步——
      // 面板按 StepView 渲染，只改脚本字段会造成「回执自相矛盾」。
      lesson.resumed = true;
      lesson.current = "s1";
      lesson.steps.s0_opening.view.state = "done";
      const s1 = lesson.steps.s1;
      s1.view.state = "active";
      s1.view.phase = "main";
      s1.view.attempt = 1;
      s1.qPhase = "main";
      s1.attempts = 1;
    } else if (chapter === "confirm") {
      lesson.current = "s19_versions";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s19_versions")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s19_versions.view.state = "active";
      lesson.steps.s19_versions.phase = "versions";
      lesson.pendingInteraction = {
        interaction_id: "lesson-risk-1",
        kind: "confirmation",
        requests: [{ type: "approval.requested", title: "成曲上轨确认", message: "把成曲两版写进工程（promote）。" }]
      };
    } else if (chapter === "closing") {
      lesson.current = "s20_closing";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s20_closing")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s20_closing.view.state = "active";
    } else if (chapter === "score") {
      // 526 L-Q-SCORE：s3（choice_score）active teach，s4（score_click）在册待进。
      lesson.current = "s3";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s3")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s3.view.state = "active";
    } else if (chapter === "q6fail") {
      // 526 L-Q6-FAIL：s2 fresh main（attempt=0）——两错换等价题、等价再错走 failed 腿。
      // 注意 view 字段（phase）与脚本字段（qPhase）同步（restore 章同款纪律）。
      lesson.current = "s2";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s2")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s2.view.state = "active";
      lesson.steps.s2.view.phase = "main";
      lesson.steps.s2.qPhase = "main";
    } else if (chapter === "listenonly") {
      // 526 L-S12-LISTEN-ONLY：listen_only 单列——只讲步 active，前序全 done。
      lesson.current = "s12_listen";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s12_listen")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s12_listen.view.state = "active";
    } else if (chapter === "versions" || chapter === "versionsstale" || chapter === "versionsempty") {
      // 527 L-S19-VERSIONS（契约 §9）：s19 versions 相位 active，前序全 done。
      //   versions      = 首次 prepare 注入一次失败（不假装完成→重试成功）
      //   versionsstale = 已就绪但 source_fresh=false（答题已修改需重渲披露）
      //   versionsempty = prepare 回 versions_source_empty（空源负例）
      lesson.current = "s19_versions";
      ROSTER_ORDER.slice(0, ROSTER_ORDER.indexOf("s19_versions")).forEach((stepID) => {
        lesson.steps[stepID].view.state = "done";
      });
      lesson.steps.s19_versions.view.state = "active";
      lesson.steps.s19_versions.view.phase = "versions";
      lesson.steps.s19_versions.phase = "versions";
      if (chapter === "versions") lesson.versions.failOnce = true;
      if (chapter === "versionsstale") {
        lesson.versions.seq = 1;
        lesson.versions.ready = true;
        lesson.versions.stale = true;
      }
      if (chapter === "versionsempty") lesson.versions.emptySource = true;
    }
  }

  async function handle(method, pathname, url, body) {
    if (pathname === "/__e2e/lesson/reset" && method === "POST") {
      reset(String(body?.chapter ?? "full"));
      return { handled: true, status: 200, payload: { ok: true, chapter: body?.chapter ?? "full" } };
    }
    if (pathname === "/agent/runtime/status" && method === "GET") {
      const continuations = lesson.pendingInteraction
        ? [
            {
              continuation_id: "c-lesson-1",
              conversation_id: "conv-lesson-e2e",
              status: "waiting_interaction",
              pending_interaction: lesson.pendingInteraction
            }
          ]
        : [];
      return { handled: true, status: 200, payload: { status: "ok", continuations } };
    }
    if (pathname === "/agent/interaction/respond" && method === "POST") {
      lesson.pendingInteraction = null; // 批准后权威撤卡（下轮 status 轮询为空）
      return { handled: true, status: 200, payload: { status: "ok", reply: "已批准。", interaction_id: body?.interaction_id ?? "" } };
    }

    // lesson 端点统一：project_path/project_uuid 只核对存在（脚本面不做隔离矩阵）。
    if (!pathname.startsWith("/agent/lesson/")) {
      return { handled: false };
    }
    // ---- 527：audition 三路由（518 桥面；本 mock 面内自足）----
    if (pathname === "/agent/lesson/audition/play_material" && method === "POST") {
      return {
        handled: true,
        status: 200,
        payload: {
          status: "playing",
          command: "audition.play_material",
          session: {
            status: "playing",
            session_id: String(body?.session_id ?? ""),
            audition_preview_plane: { audio_is_playing: true },
            playback_range: { effective_start_seconds: 0, effective_duration_seconds: 12, file_duration_seconds: 12 }
          }
        }
      };
    }
    if (pathname === "/agent/lesson/audition/stop_material" && method === "POST") {
      return { handled: true, status: 200, payload: { status: "stopped", command: "audition.stop_material" } };
    }
    if (pathname === "/agent/lesson/audition/status_material" && method === "POST") {
      return { handled: true, status: 200, payload: { status: "stopped", command: "audition.status_material" } };
    }
    // ---- 608 S4：课程材料试听 DAW runtime 三路由（play/stop/status_ref）----
    if (pathname === "/agent/lesson/audition/play_ref" && method === "POST") {
      return {
        handled: true,
        status: 200,
        payload: {
          status: "ok",
          command: "audition.play_ref",
          session: {
            status: "playing",
            session_id: String(body?.session_id ?? ""),
            ref: String(body?.ref ?? ""),
            source_kind: "midi",
            produces_audio_asset: false,
            audition_preview_plane: { audio_is_playing: true, audition_node_mode: "daw_track" },
            playback_range: {
              requested_start_seconds: 0,
              requested_duration_seconds: 12,
              effective_start_seconds: 0,
              effective_duration_seconds: 12,
              file_duration_seconds: 12,
              clipped: false
            }
          }
        }
      };
    }
    if (pathname === "/agent/lesson/audition/stop_ref" && method === "POST") {
      return {
        handled: true,
        status: 200,
        payload: {
          status: "ok",
          command: "audition.stop_ref",
          session: { status: "stopped", session_id: String(body?.session_id ?? ""), audition_preview_plane: { audio_is_playing: false } }
        }
      };
    }
    if (pathname === "/agent/lesson/audition/status_ref" && method === "POST") {
      return {
        handled: true,
        status: 200,
        payload: {
          status: "ok",
          command: "audition.status_ref",
          session: { status: "stopped", session_id: String(body?.session_id ?? ""), audition_preview_plane: { audio_is_playing: false } }
        }
      };
    }
    // ---- FIX-S19-YUE2-SINGLE-1：S19 单版 YuE2（status/prepare/cancel）----
    const versionAsset = (seq, ready) => ({
      state: ready ? "ready" : "failed",
      non_silent: ready,
      duration_seconds: ready ? 81 : 0,
      sha256: "aa",
      audio_file_path: ready ? `D:/e2e-mock/lesson-versions/seq_${seq}/yue2.wav` : "",
      rendered_at: ready ? "2026-12-05T22:00:00Z" : "",
      timbre: { kind: "yue2_generated", preset_id: "yue-local", preset_name: "YuE2 · 学员八小节" },
      ...(ready ? {} : { failure: "YuE2 生成失败（mock）" })
    });
    if (pathname === "/agent/lesson/versions/status" && method === "GET") {
      const v = lesson.versions;
      if (!v.seq) {
        return { handled: true, status: 200, payload: { ok: true, exists: false, ready: false, seq: 0, source_fresh: false } };
      }
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          exists: true,
          ready: v.ready,
          seq: v.seq,
          fingerprint: `fp-${v.seq}`,
          source_fresh: v.ready && !v.stale,
          version: versionAsset(v.seq, v.ready),
          ...(v.lastError ? { last_error: v.lastError } : {})
        }
      };
    }
    if (pathname === "/agent/lesson/versions/prepare" && method === "POST") {
      const v = lesson.versions;
      const entry = lesson.steps[lesson.current];
      if (lesson.current !== "s19_versions" || entry?.view.phase !== "versions") {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "not_active_step", message: "versions requires active final_versions step in versions phase" } } };
      }
      if (v.emptySource) {
        return { handled: true, status: 422, payload: { ok: false, error: { code: "versions_source_empty", message: "答题轨窗口为空——没有可渲染的成曲内容（mock 注入）" } } };
      }
      if (v.failOnce) {
        // 首次注入失败（不假装完成）；失败码/文案落 status.last_error。
        v.failOnce = false;
        v.seq += 1;
        v.ready = false;
        v.lastError = { code: "yue_generation_failed", message: "YuE2 生成失败（mock 注入一次）" };
        return { handled: true, status: 500, payload: { ok: false, error: v.lastError } };
      }
      v.seq += 1;
      v.ready = true;
      v.lastError = null;
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          reused: false,
          seq: v.seq,
          fingerprint: `fp-${v.seq}`,
          source: { track: "答题三", note_count: 16, first_note_beat: 0, tempo_bpm: 80, fingerprint: `fp-${v.seq}` },
          snapshot_crosscheck: { seq: 3, note_count: 16, match: true },
          version: versionAsset(v.seq, true)
        }
      };
    }
    if (pathname === "/agent/lesson/versions/cancel" && method === "POST") {
      // 生成中可取消（幂等；mock 的 prepare 是同步的，恒报「没有在生成」）。
      return { handled: true, status: 200, payload: { ok: true, cancelled: false } };
    }
    if (pathname === "/agent/lesson/document/status" && method === "GET") {
      // 532 P1：乐局文档 gate——mock 工程恒为已绑定且 hash 匹配（面板挂载前提）。
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          bound: true,
          hash_match: true,
          lesson_id: "music-creation-unit2",
          schema_version: "vit.lesson_document.v0",
          document_sha256: "mock-doc-sha256",
          document_path: "mock/lesson-document.v0.yaml"
        }
      };
    }
    if (pathname === "/agent/lesson/state" && method === "GET") {
      if (!lesson.exists) {
        return { handled: true, status: 200, payload: { ok: true } };
      }
      return {
        handled: true,
        status: 200,
        payload: { ok: true, exists: true, state: { schema_version: "vit.lessonrun_state.v0", lesson_id: "music-creation-unit2", project_uuid: LESSON_PROJECT_UUID, conversation_id: "", steps: [], records: [], events: [] }, restore_report: { dropped_unknown_steps: 0, dropped_unknown_states: 0, kept_unknown_events: 0 } }
      };
    }
    if (pathname === "/agent/lesson/start" && method === "POST") {
      if (!lesson.exists) {
        lesson = freshLessonState();
      }
      return {
        handled: true,
        status: 200,
        payload: { ok: true, resumed: lesson.resumed, session: summary(), preset: PRESET_ANSWER_AREA }
      };
    }
    if (pathname === "/agent/lesson/enter_step" && method === "POST") {
      const stepID = String(body?.step_id ?? "");
      const mode = String(body?.mode ?? "work");
      const entry = lesson.steps[stepID];
      if (!entry) {
        return { handled: true, status: 404, payload: { ok: false, error: { code: "step_not_found", message: `step ${stepID} not in roster` } } };
      }
      // 530：teach 相位瘦身载荷（lessonrun.TeachPayload 镜像）＝主用题 materials
      // 切片 + audio_file_path（mock 映射）；题目/选项/答案面零到达（e2e DOM 负例断言）。
      const teach = entry.view.kind === "knowledge" && entry.qPhase === "teach" ? TEACH_PAYLOADS[stepID] : undefined;
      const teachPatch = teach ? { teach } : {};
      if (mode === "work" || mode === "redo") {
        lesson.current = stepID;
        entry.view.state = "active";
        const payload = stepID === "s1" && entry.qPhase === "main" ? Q1 : payloadFor(stepID);
        return {
          handled: true,
          status: 200,
          payload: { ok: true, mode, step: { ...entry.view }, preset: presetFor(stepID), ...(payload ? { payload } : {}), ...teachPatch }
        };
      }
      // review：只读（payload 仍给——题目可见，提交会被 mock 以 review_mode_no_submit 拒）。
      const payload = payloadFor(stepID);
      return { handled: true, status: 200, payload: { ok: true, mode, step: { ...entry.view }, ...(payload ? { payload } : {}), ...teachPatch } };
    }
    if (pathname === "/agent/lesson/submit_answer" && method === "POST") {
      const stepID = lesson.current;
      const entry = lesson.steps[stepID];
      if (!entry) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "lesson_complete", message: "no active step" } } };
      }
      if (stepID === "s1") {
        if (body?.choice_key === "B") {
          entry.view.result = "correct";
          advanceTo("s2");
          return { handled: true, status: 200, payload: { ok: true, outcome: "correct", result: "correct", record: recordFor("s1", "correct", entry.attempts + 1), next_step: { ...lesson.steps.s2.view, state: "active", phase: "teach" } } };
        }
        entry.attempts += 1;
        if (entry.attempts === 1) {
          return { handled: true, status: 200, payload: { ok: true, outcome: "hint", attempt: 1, hint: "再听一遍开头：相同的音连续出现了几次？" } };
        }
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            outcome: "highlight",
            attempt: 2,
            highlight: { kind: "window", materials: Q1.materials },
            equivalent: Q2_EQUIV
          }
        };
      }
      if (stepID === "s2") {
        const ordinals = Array.isArray(body?.click_ordinals) ? body.click_ordinals : [];
        if (entry.qPhase === "equivalent") {
          if (body?.choice_key === "A") {
            entry.view.result = "passed_after_hint";
            advanceTo("s13_form_free_curve");
            return { handled: true, status: 200, payload: { ok: true, outcome: "correct", result: "passed_after_hint", record: recordFor("s2", "passed_after_hint", entry.attempts + 1), next_step: { ...lesson.steps.s13_form_free_curve.view, state: "active", phase: "brief" } } };
          }
          entry.view.result = "failed";
          advanceTo("s13_form_free_curve");
          return { handled: true, status: 200, payload: { ok: true, outcome: "failed", result: "failed", record: recordFor("s2", "failed", entry.attempts + 1), next_step: { ...lesson.steps.s13_form_free_curve.view, state: "active", phase: "brief" } } };
        }
        const joined = [...ordinals].sort((a, b) => a - b).join(",");
        if (joined === "1,3") {
          entry.view.result = "correct";
          advanceTo("s13_form_free_curve");
          return { handled: true, status: 200, payload: { ok: true, outcome: "correct", result: "correct", record: recordFor("s2", "correct", entry.attempts + 1), next_step: { ...lesson.steps.s13_form_free_curve.view, state: "active", phase: "brief" } } };
        }
        entry.attempts += 1;
        if (entry.attempts === 1) {
          return { handled: true, status: 200, payload: { ok: true, outcome: "hint", attempt: 1, hint: "找一找：哪个音走出一步后又折了回来？" } };
        }
        entry.qPhase = "equivalent";
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            outcome: "highlight",
            attempt: 2,
            highlight: { kind: "ordinals", ordinals: [1, 3] },
            equivalent: Q2_EQUIV
          }
        };
      }
      if (stepID === "s3") {
        // 526 L-Q-SCORE：choice_score 答错链一轮（一错提示→再答全对）；
        // 第二错无等价题登记 → 引擎同款 fail-closed（machine.go T5）。
        if (body?.choice_key === "B") {
          entry.view.result = "correct";
          advanceTo("s4");
          return { handled: true, status: 200, payload: { ok: true, outcome: "correct", result: "correct", record: recordFor("s3", "correct", entry.attempts + 1), next_step: { ...lesson.steps.s4.view, state: "active", phase: "teach" } } };
        }
        entry.attempts += 1;
        if (entry.attempts === 1) {
          return { handled: true, status: 200, payload: { ok: true, outcome: "hint", attempt: 1, hint: "对比两条开头第二音与第一音的距离：三度及以上才是跳进。" } };
        }
        return { handled: true, status: 409, payload: { ok: false, error: { code: "bank_integrity", message: "step s3: second wrong but no equivalent question registered (题库完整性缺口)" } } };
      }
      if (stepID === "s4") {
        // 526 L-Q-SCORE：score_click 修正链——多点一错（请求体=已点集合，e2e 请求账断言）
        // → 撤点修正 → 全对；第二错同 fail-closed。
        const ordinals = Array.isArray(body?.click_ordinals) ? body.click_ordinals : [];
        const joined = [...ordinals].sort((a, b) => a - b).join(",");
        if (joined === "2,4") {
          entry.view.result = "correct";
          advanceTo("s12_listen");
          return { handled: true, status: 200, payload: { ok: true, outcome: "correct", result: "correct", record: recordFor("s4", "correct", entry.attempts + 1), next_step: { ...lesson.steps.s12_listen.view, state: "active" } } };
        }
        entry.attempts += 1;
        if (entry.attempts === 1) {
          return { handled: true, status: 200, payload: { ok: true, outcome: "hint", attempt: 1, hint: "逐个看相邻两音的距离：三度及以上才是跳进。" } };
        }
        return { handled: true, status: 409, payload: { ok: false, error: { code: "bank_integrity", message: "step s4: second wrong but no equivalent question registered (题库完整性缺口)" } } };
      }
      return { handled: true, status: 422, payload: { ok: false, error: { code: "not_active_step", message: "objective submission requires knowledge step" } } };
    }
    if (pathname === "/agent/lesson/submit_practice" && method === "POST") {
      const stepID = lesson.current;
      const entry = lesson.steps[stepID];
      const phase = String(body?.phase ?? "");
      if (stepID !== "s13_form_free_curve") {
        return { handled: true, status: 422, payload: { ok: false, error: { code: "not_active_step", message: "practice submission requires practice step" } } };
      }
      entry.submissions += 1;
      lesson.snapSeq += 1;
      const snapshot = { snapshot_id: `snap-${lesson.snapSeq}`, seq: lesson.snapSeq, step_id: stepID, phase, at: "", source_track: "答题一", note_count: 6, content_sha256: "cafe", relative_path: `items/snap-${lesson.snapSeq}.json` };
      lesson.snapshots.push(snapshot);
      if (phase === "rhythm") {
        if (entry.submissions === 1) {
          lesson.softReview = { review_id: "rv-e2e-1", status: "pending", student_choice: "" };
          return {
            handled: true,
            status: 200,
            payload: {
              ok: true,
              outcome: "retry",
              snapshot,
              judgment: {
                pass: false,
                conditions: [
                  { id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" },
                  { id: "grid_onsets", pass: true, phrase: "起点都在八分网格上" }
                ]
              },
              soft_review_id: "rv-e2e-1"
            }
          };
        }
        entry.practicePhase = "pitch";
        entry.view.phase = "pitch";
        return { handled: true, status: 200, payload: { ok: true, outcome: "phase_advanced", snapshot, judgment: { pass: true, conditions: [{ id: "total_beats", pass: true, phrase: "合计 8 拍" }] } } };
      }
      if (phase === "pitch") {
        advanceTo("s19_versions");
        entry.view.result = "passed";
        return { handled: true, status: 200, payload: { ok: true, outcome: "node_done", snapshot, judgment: { pass: true, conditions: [{ id: "free_curve", pass: true, phrase: "方向变化 ≥ 2" }] }, next_step: { ...lesson.steps.s19_versions.view, state: "active", phase: "brief" } } };
      }
      return { handled: true, status: 400, payload: { ok: false, error: { code: "invalid_input", message: `phase ${phase} not submittable` } } };
    }
    if (pathname === "/agent/lesson/continue" && method === "POST") {
      const stepID = lesson.current;
      const entry = lesson.steps[stepID];
      if (body?.review_id && body?.student_choice) {
        if (lesson.softReview) {
          lesson.softReview.student_choice = String(body.student_choice);
          lesson.softReview.status = "recorded";
        }
        return { handled: true, status: 200, payload: { ok: true, transition: "soft_review_recorded", review_id: body.review_id, student_choice: body.student_choice } };
      }
      if (stepID === "s0_opening") {
        advanceTo("s1");
        return { handled: true, status: 200, payload: { ok: true, transition: "node_done", next_step: { ...lesson.steps.s1.view, state: "active", phase: "teach" } } };
      }
      if (stepID === "s12_listen") {
        // 526 L-S12-LISTEN-ONLY：只讲步继续（machine.go T7 同款：listen_only
        // continue = node_done 进下一节点，无相位）。
        advanceTo("s13_form_free_curve");
        return { handled: true, status: 200, payload: { ok: true, transition: "node_done", next_step: { ...lesson.steps.s13_form_free_curve.view, state: "active", phase: "brief" } } };
      }
      if (stepID === "s1" || stepID === "s2" || stepID === "s3" || stepID === "s4") {
        if (entry.qPhase === "teach") {
          entry.qPhase = "main";
          entry.view.phase = "main";
          const payload = payloadFor(stepID);
          return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced", ...(payload ? { payload } : {}) } };
        }
        return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
      }
      if (stepID === "s13_form_free_curve") {
        // brief→rhythm（两步作答第一步；pitch 相位由 submit_practice phase_advanced 推进）。
        if (entry.practicePhase === "brief") {
          entry.practicePhase = "rhythm";
          entry.view.phase = "rhythm";
        }
        return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
      }
      if (stepID === "s19_versions") {
        if (entry.phase === "brief") {
          entry.phase = "versions";
          entry.view.phase = "versions";
          return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
        }
        return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
      }
      return { handled: true, status: 422, payload: { ok: false, error: { code: "invalid_input", message: "continue not scripted here" } } };
    }
    if (pathname === "/agent/lesson/preference" && method === "POST") {
      // FIX-S19-YUE2-SINGLE-1：S19 单版完成确认 = preferred="listened"
      // （旧 a/b 归一兼容，其它 400）；只有生成 ready 才可记录。
      if (lesson.versions.ready && lesson.current === "s19_versions") {
        const rawPreferred = String(body?.preferred ?? "");
        if (rawPreferred !== "listened" && rawPreferred !== "version_a" && rawPreferred !== "version_b") {
          return { handled: true, status: 422, payload: { ok: false, error: { code: "invalid_input", message: "preferred must be listened" } } };
        }
        lesson.steps.s19_versions.view.state = "done";
        lesson.steps.s19_versions.view.result = "passed";
        advanceTo("s20_closing");
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            record: { step_id: "s19_versions", kind: "final_versions", title: "听 YuE2 生成的一版", preference: "listened", result: "passed", cycle_attempt: 1, submission_count: 1 },
            next_step: { ...lesson.steps.s20_closing.view, state: "active" }
          }
        };
      }
      return { handled: true, status: 409, payload: { ok: false, error: { code: "step_not_done", message: "YuE2 成曲未就绪，「我听过了」不可提交" } } };
    }
    if (pathname === "/agent/lesson/close" && method === "POST") {
      lesson.saved = true;
      advanceTo("");
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          lesson_saved: true,
          summary: {
            lesson_id: "music-creation-unit2",
            project_uuid: LESSON_PROJECT_UUID,
            completed: true,
            exists: true,
            llm_free: true,
            rows: [
              { step_id: "s1", title: "知识点1 同音反复", kind: "knowledge", result: "correct", submission_count: 1, snapshot_count: 0, redo_count: 0 },
              { step_id: "s2", title: "知识点2 级进", kind: "knowledge", result: "passed_after_hint", submission_count: 3, snapshot_count: 0, redo_count: 0 },
              { step_id: "s13_form_free_curve", title: "实践一 自由曲线", kind: "practice1_form", result: "passed", submission_count: 3, snapshot_count: 3, redo_count: 0, soft_review_refs: ["rv-e2e-1"] }
            ]
          }
        }
      };
    }
    if (pathname === "/agent/lesson/hint" && method === "POST") {
      const stepID = lesson.current;
      const entry = lesson.steps[stepID];
      const attempts = entry?.attempts ?? 0;
      const hints = { s1: "再听一遍开头：相同的音连续出现了几次？", s2: "找一找：哪个音走出一步后又折了回来？", s3: "对比两条开头第二音与第一音的距离：三度及以上才是跳进。", s4: "逐个看相邻两音的距离：三度及以上才是跳进。" };
      return { handled: true, status: 200, payload: { ok: true, available: attempts >= 1, attempt: attempts, hint: attempts >= 1 ? hints[stepID] ?? "" : "", step_id: stepID } };
    }
    if (pathname === "/agent/lesson/equivalent" && method === "POST") {
      const entry = lesson.steps[lesson.current];
      const active = lesson.current === "s2" && entry?.qPhase === "equivalent";
      return { handled: true, status: 200, payload: { ok: true, active, step_id: lesson.current, ...(active ? { payload: Q2_EQUIV } : {}) } };
    }
    if (pathname === "/agent/lesson/snapshots" && method === "GET") {
      return { handled: true, status: 200, payload: { ok: true, exists: true, items: lesson.snapshots } };
    }
    if (pathname === "/agent/lesson/snapshot" && method === "GET") {
      const snapshotID = url.searchParams.get("snapshot_id") ?? "";
      const row = lesson.snapshots.find((item) => item.snapshot_id === snapshotID);
      if (!row) {
        return { handled: true, status: 404, payload: { ok: false, error: { code: "snapshot_missing", message: "快照缺失（如实披露）" } } };
      }
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          row,
          item: {
            schema_version: "vit.lesson_snapshot.v0",
            snapshot_id: snapshotID,
            notes: [
              { start: 0, duration: 1, pitch: 60 },
              { start: 1, duration: 0.5, pitch: 60 },
              { start: 1.5, duration: 0.5, pitch: 64 },
              { start: 2, duration: 2, pitch: 67 }
            ],
            meta: { step_id: row.step_id, phase: row.phase ?? "rhythm", at: row.at ?? "" }
          }
        }
      };
    }
    if (pathname === "/agent/lesson/summary" && method === "GET") {
      return {
        handled: true,
        status: 200,
        payload: {
          lesson_id: "music-creation-unit2",
          project_uuid: LESSON_PROJECT_UUID,
          completed: lesson.saved,
          exists: true,
          llm_free: true,
          rows: [
            { step_id: "s1", title: "知识点1 同音反复", kind: "knowledge", result: "correct", submission_count: 1, snapshot_count: 0, redo_count: 0 },
            { step_id: "s2", title: "知识点2 级进", kind: "knowledge", result: "passed_after_hint", submission_count: 3, snapshot_count: 0, redo_count: 0 }
          ]
        }
      };
    }
    if (pathname === "/agent/lesson/material_score" && method === "GET") {
      const ref = url.searchParams.get("ref") ?? "";
      const score = MATERIAL_SCORES[ref];
      if (!score) {
        return { handled: true, status: 404, payload: { ok: false, error: { code: "invalid_input", message: `unknown material ref ${ref}` } } };
      }
      return { handled: true, status: 200, payload: score };
    }
    return { handled: false };
  }

  return {
    handle,
    reset,
    state: () => lesson
  };
}

export const LESSON_UI_STATE = {
  status: "ok",
  project: { project_path: LESSON_PROJECT_PATH, name: "lesson-demo.vitproj" },
  transport: { status: "ok" },
  tracks: [{ id: "trk-1", name: "Track 1" }],
  selected_track: null,
  selected_plugin: null,
  plugin_rack: null,
  ui_context: null,
  goal: null,
  agent_plan: null,
  artifacts: [],
  project_history: { project_uuid: LESSON_PROJECT_UUID, project_path: LESSON_PROJECT_PATH },
  authority_mode: "supervised",
  checkout_blocked: false,
  capabilities: null,
  macro_controls: []
};

// 562：影子 ui/state 片段行真实键形状（2026-11-29 现场观测——只有秒、无拍键；
// 562 卡面）：active_take_id, asset_job_id, asset_ref, asset_state, clip_id,
// clip_state_revision, clip_type, end_seconds, ghost_state, id, length_seconds,
// name, offset_in_source_seconds, start_seconds, take_stack_id, track_id,
// warp_state。真实链路上拍位置只来自内核（GET /agent/lesson/answer_clip 读缝），
// mock 不喂带拍键的合成行。
function shadowClipRow(clipID, name, startSeconds, lengthSeconds) {
  return {
    id: clipID,
    clip_id: clipID,
    clip_state_revision: 7,
    name,
    clip_type: "midi",
    start_seconds: startSeconds,
    end_seconds: startSeconds + lengthSeconds,
    length_seconds: lengthSeconds,
    offset_in_source_seconds: 0,
    asset_ref: "",
    asset_state: "",
    asset_job_id: "",
    warp_state: "",
    take_stack_id: "",
    active_take_id: "",
    ghost_state: ""
  };
}

// 553 SCORE-ANSWER-CANVAS-1：practice 场景的 ui/state——种入答题轨（答题一）上的
// 8 拍空 MIDI clip（4/4）。编辑器旅程据此自动绑定目标（steps.tsx scoreCatalog →
// ScoreWorkbenchPanel），谱面经 invokeTool 缝（见 createLessonConversationMock 尾部）
// 读到 music_context / clip 几何。其余对话场景不用本种子（uiState 缝返回 undefined）。
export function lessonPracticeUiState() {
  return {
    ...LESSON_UI_STATE,
    tracks: [
      ...LESSON_UI_STATE.tracks,
      {
        id: "trk-answer-1",
        name: "答题一",
        // 560：种两段（顺序倒置——8–16 段在前）。562 起 行形状=影子真实键（只有
        // 秒、无拍键）——practice 场景当前步=s13（窗口 0–8）→ 编辑器绑定走
        // GET /agent/lesson/answer_clip（本文件 createLessonConversationMock.handle
        // 的 mock 路由按同口径窗口匹配返回 clip-answer-1）；「绑首个片段」的旧病
        // 由 data-score-clip-id 断言抓着。
        clips: [
          shadowClipRow("clip-answer-2nd", "答题一 8–16 拍片段", 5.45, 5.45),
          shadowClipRow("clip-answer-1", "答题一 8 拍片段", 0, 5.45)
        ]
      },
      // 579：供 layout e2e 实践三八小节（2/4，16 拍）场景使用的答题三轨（既有实践一找答题一，零影响）。
      {
        id: "trk-answer-3",
        name: "答题三",
        clips: [shadowClipRow("clip-answer-3", "答题三 16 拍片段", 0, 8)]
      }
    ]
  };
}

/* ============================================================================
 * 534-D6A 场景：乐局对话化（lesson-conversation）——只读事件时间轴 + 渐进披露。
 *
 * 与 520 面板 journey 的差别：/agent/lesson/state 的 state.events 是权威，
 * mock 侧按真实引擎语义（machine.go）追加事件：
 *   start            → lesson_started + node_entered(s0, phase="")
 *   continue(opening) → continue_passed + node_done(s0, passed) + node_entered(s1, teach)
 *   continue(s1 teach) → continue_passed + question_presented(s1, variant=main)
 *   submit(正确)      → node_done(s1, correct) + node_entered(s2, teach)
 *   submit(错误)      → attempt_wrong + hint_shown（attempt 递增）
 * enter_step 按相位下发：teach 相位只给 teach 瘦身载荷（无答案面），main 相位只给
 * 主用题载荷；review 回执 knowledge 步在 teach 相位才附 teach（与引擎逐字同构，
 * 便于验证会话面「历史讲稿靠内存/会话缓存重建，不靠 review 回执伪造」）。
 * 既有 lesson-journey 场景的数据/回执形状零改动（本块只在 scenario=
 * "lesson-conversation" / "lesson-conversation-practice" 启用）。
 *
 * 534-D6B1 增量：createLessonConversationMock({ startAt: "practice" }) 种入
 * 「前三个节点已完成、当前步=实践一（practice1_form / rhythm 相位）」的会话
 * 状态与 events，并补 submit_practice 路由（rhythm 首次提交=硬条件未过）；
 * 既有默认构造（startAt 缺省）的 roster/事件/回执形状零改动。
 * ========================================================================== */

export const LESSON_CONVERSATION_LESSON_ID = "music-creation-unit2-conv";
const LESSON_CONV_AUDIO_PATH = "D:/e2e-mock/materials/theme.wav";

// 534-D6A 呈现纪律：mock 的 ref 即谱例卡可见名——不出现内部 ID 字样（只改本
// 新场景；既有 lesson-journey 场景的 mat_theme 等数据零改动）。
const LESSON_CONV_MATERIAL_REF = "我向党来唱支歌";
const LESSON_CONV_MATERIAL = {
  ref: LESSON_CONV_MATERIAL_REF,
  bars: [1, 4],
  listen_gate: "",
  segment_note_count: 4,
  audio_file_path: LESSON_CONV_AUDIO_PATH
};

// E14 material_score（讲稿谱例只读渲染；notes=教材夹具同形 4 音同高）。
const LESSON_CONV_SCORES = {
  [LESSON_CONV_MATERIAL_REF]: {
    ok: true,
    ref: LESSON_CONV_MATERIAL_REF,
    bars: [1, 4],
    notes: [
      { start_beats: 0, duration_beats: 1, pitch: 67 },
      { start_beats: 1, duration_beats: 1, pitch: 67 },
      { start_beats: 2, duration_beats: 1, pitch: 67 },
      { start_beats: 3, duration_beats: 1, pitch: 67 }
    ],
    window_start_beats: 0,
    ordinal_base: 1,
    time_signature: { numerator: 4, denominator: 4 }
  }
};

const LESSON_CONV_TEACH = {
  s0_opening: {
    materials: [],
    text: "欢迎来到《旋律写作》模拟课。我们先听一段《我向党来唱支歌》，留意开头四个音。",
    points: ["先听，不急着回答"]
  },
  s1: {
    materials: [LESSON_CONV_MATERIAL],
    text: "《我向党来唱支歌》第 1–4 小节。先听一遍，注意开头四个音。",
    points: ["开头四个音的音高相同——这叫同音反复", "同音反复让旋律有一个稳定的支点"],
    score: { ref: LESSON_CONV_MATERIAL_REF, bars: [1, 4] },
    audition: [
      {
        ref: LESSON_CONV_MATERIAL_REF,
        bars: [1, 4],
        listen_for: "开头四个音是不是同一个音",
        audio_file_path: LESSON_CONV_AUDIO_PATH
      }
    ],
    listening_focus: "开头四个音的音高有没有变化",
    common_mistakes: ["把同音反复听成级进"]
  },
  s2: {
    materials: [LESSON_CONV_MATERIAL],
    text: "级进：音高一步一步地移动，相邻两个音之间距离很小。",
    points: ["级进让旋律线条连贯", "同音反复是级进的特例：距离为 0"],
    score: { ref: LESSON_CONV_MATERIAL_REF, bars: [1, 4] },
    audition: [
      {
        ref: LESSON_CONV_MATERIAL_REF,
        bars: [1, 4],
        listen_for: "音高是一步一步移动的吗",
        audio_file_path: LESSON_CONV_AUDIO_PATH
      }
    ]
  },
  // 534-D6B S4a-补：赏析步讲稿（enterStepReceipt 的非 knowledge 分支按步下发，
  // 无需改路由；文本供 e2e 断言「讲稿内容入流」）。
  s12_listen: {
    materials: [],
    text: "这一段我们整体欣赏：两个乐句一问一答，结尾落回主音。不设题，听完我们继续。"
  }
};

const LESSON_CONV_Q1 = {
  question_id: "q_s1_main",
  knowledge_point: "s1",
  type: "choice_listen",
  prompt: "听听开头四个音：它们的音高有变化吗？",
  options: { A: "四个音都不一样", B: "四个音的音高相同" },
  materials: [LESSON_CONV_MATERIAL],
  answer: "B",
  click_ordinals: [],
  hint: "再听一遍开头四个音：它们的音高相同吗？",
  phrase_only: true
};

/** 会话面首段 roster：s3 是未来节点（只存在于 state.steps，不得提前出现）。 */
const LESSON_CONV_ROSTER = [
  { step_id: "s0_opening", kind: "opening", title: "开场讲解", phase: "" },
  { step_id: "s1", kind: "knowledge", title: "知识点1 同音反复", phase: "teach" },
  { step_id: "s2", kind: "knowledge", title: "知识点2 级进", phase: "teach" },
  { step_id: "s3", kind: "knowledge", title: "知识点3 跳进", phase: "teach" }
];

// 534-D6B1 场景：当前步=practice 的已开课会话（会话面进入 fallback：时间轴保留、
// 课程面板以 chrome="none" 接在流尾）。只在本场景的 roster 末尾追加；既有
// lesson-conversation 场景的 roster/事件数据零改动。
const LESSON_CONV_PRACTICE_STEP = {
  step_id: "s13_form_free_curve",
  kind: "practice1_form",
  title: "实践一 自由曲线",
  phase: "rhythm",
  // 560：判定窗口（引擎 StepView.answer_window 镜像）——前端按 [w0,w1) 选片段。
  answer_window: [0, 8],
  // 566：作答约束（引擎 StepView.answer_grid 镜像）——本课 practice1 步声明
  // 八分网格（乐局文档 answer.grid: eighth）；编辑器落点/时值面板与之同源。
  answer_grid: "eighth",
  // 555：题面数据（556 引擎 StepView.exercise 的镜像；556 卡只做展示组件、
  // 挂载归本线）。此处为 e2e 断言「题面块在场」种的最小数据——553 S5 同款
  // 文件域最小必要延伸（卡片文件域不含本文件，如实登记）。final/closing
  // 场景的 roster 复用本行（该步 done，编辑器不渲染）→ 对其零影响。
  exercise: {
    task: "在答题一上写一条 8 拍自由曲线：先用同一音高写节奏，再拖动改出音高起伏。",
    scope: "4/4 · 8 拍",
    reference: "我向党来唱支歌",
    criteria: ["全部音符落在八分网格上", "至少 4 个音符", "第一拍不留空"]
  }
};

// 579 SCORE-ADAPTIVE-ROWS-1：只用于 layout e2e 的实践三八小节（2/4、16 拍、十六分网格）场景步。
const LESSON_CONV_PRACTICE3_8BARS_STEP = {
  step_id: "s18_reference",
  kind: "practice3_reference",
  title: "实践三·独立写作（2/4 八小节）",
  phase: "rhythm",
  answer_window: [0, 16],
  exercise: {
    task: "在答题三上独立写一条 2/4 拍、8 小节（16 拍）的旋律。",
    scope: "2/4 · 16 拍（第 1–8 小节）",
    criteria: ["共 8 小节（16 拍）"]
  }
};

// 534-D6B S1：成曲两版 / 收局步（startAt="final"/"closing" 时追加到 roster 末尾；
// 默认与 practice 场景的 roster 字节不动）。
const LESSON_CONV_FINAL_STEP = {
  step_id: "s19_versions",
  kind: "final_versions",
  title: "听 YuE2 生成的一版",
  phase: "brief"
};
const LESSON_CONV_CLOSING_STEP = {
  step_id: "s20_closing",
  kind: "closing",
  title: "收局",
  phase: ""
};

// 534-D6B S4a-补：listen_only 赏析步（reset chapter="listen" 时追加到 roster
// 末尾；缺省场景的 roster 字节不动）。phase=""（引擎 T2/T7：无相位 continue=node_done）。
const LESSON_CONV_LISTEN_STEP = {
  step_id: "s12_listen",
  kind: "listen_only",
  title: "板块四赏析（只讲不设题）",
  phase: ""
};

/**
 * 534-D6B1：startAt="practice" 时种入「前三个节点已完成、当前步=实践一（rhythm
 * 相位）」的会话状态与 events（按真实引擎序 node_entered→question_presented→
 * node_done→下一 node_entered），供新 e2e 断言嵌入式面板形态。
 *
 * 534-D6B S1：startAt="final" 种入「前序（开场/知识点/实践）已完成、当前步=
 * S19 单版成曲（YuE2）brief 相位」；startAt="closing" 种入「成曲已「听过」（listened）done、
 * 当前步=收局」。默认（无 startAt）与 practice 的 roster/事件数据零改动。
 *
 * 534-D6B S4a-补：startAt="listen" 种入「前三节点已完成、当前步=赏析
 * （listen_only，无相位）」，roster 末尾追加 LESSON_CONV_LISTEN_STEP（课程
 * 尾步：continue=node_done 后无后续 → 课完成，引擎 advance 语义）。
 */
function lessonConvInitial(startAt = "") {
  const extendsRoster =
    startAt === "practice" ||
    startAt === "practice3_8bars" ||
    startAt === "final" ||
    startAt === "closing" ||
    startAt === "listen";
  const extendsTail = startAt === "final" || startAt === "closing";
  const roster = !extendsRoster
    ? LESSON_CONV_ROSTER
    : extendsTail
      ? [...LESSON_CONV_ROSTER, LESSON_CONV_PRACTICE_STEP, LESSON_CONV_FINAL_STEP, LESSON_CONV_CLOSING_STEP]
      : startAt === "listen"
        ? [...LESSON_CONV_ROSTER, LESSON_CONV_LISTEN_STEP]
        : startAt === "practice3_8bars"
          ? [...LESSON_CONV_ROSTER, LESSON_CONV_PRACTICE3_8BARS_STEP]
          : [...LESSON_CONV_ROSTER, LESSON_CONV_PRACTICE_STEP];
  const steps = {};
  for (const row of roster) {
    steps[row.step_id] = { ...row, state: "pending", attempt: 0 };
  }
  const mock = {
    exists: false,
    resumed: false,
    current: "",
    seq: 0,
    steps,
    events: [],
    records: [],
    attempts: 0,
    roster,
    // 534-D6B S1：versions 面状态（形状=520 journey mock 同面；seq=0 即空视图）。
    versions: { seq: 0, ready: false, failOnce: false, stale: false, lastError: null, preferred: "" },
    saved: false,
    closeFailOnce: false
  };
  const seed = (kind, stepID, detail) => {
    mock.seq += 1;
    mock.events.push({
      seq: mock.seq,
      kind,
      ...(stepID ? { step_id: stepID } : {}),
      at: new Date().toISOString(),
      ...(detail ? { detail } : {})
    });
  };
  if (extendsRoster) {
    mock.exists = true;
    mock.resumed = true;
    seed("lesson_started", "");
    for (const stepID of ["s0_opening", "s1", "s2"]) {
      const row = mock.steps[stepID];
      row.state = "active";
      seed("node_entered", stepID, { phase: row.phase ?? "" });
      // 历史题目只种 s1（review 回执为 s1 附主用题载荷，见 enterStepReceipt）——
      // 不为 s2 伪造题目事件，避免时间轴上出现无载荷的「正在准备题目…」占位。
      if (stepID === "s1") {
        row.phase = "main";
        seed("question_presented", stepID, { variant: "main", question_id: LESSON_CONV_Q1.question_id });
      }
      row.state = "done";
      row.result = "correct";
      seed("node_done", stepID, { result: "correct" });
      if (stepID !== "s0_opening") {
        mock.records.push({
          step_id: stepID,
          kind: row.kind,
          title: row.title,
          result: "correct",
          cycle_attempt: 0,
          submission_count: 1
        });
      }
    }
  }
  if (startAt === "practice") {
    const practice = mock.steps[LESSON_CONV_PRACTICE_STEP.step_id];
    practice.state = "active";
    mock.current = practice.step_id;
    seed("node_entered", practice.step_id, { phase: practice.phase ?? "rhythm" });
  }
  if (startAt === "practice3_8bars") {
    const practice3 = mock.steps[LESSON_CONV_PRACTICE3_8BARS_STEP.step_id];
    practice3.state = "active";
    mock.current = practice3.step_id;
    seed("node_entered", practice3.step_id, { phase: practice3.phase ?? "rhythm" });
  }
  if (startAt === "listen") {
    // S4a-补：赏析步 active（无相位；真栈回执 teach 由 enterStepReceipt 非
    // knowledge 分支按步下发）。roster 里的 s3（知识点3，缺省场景的「未来
    // 节点」）在本场景叙事中已在前序完成（板块四赏析在知识点3 之后）——置
    // done 但不种事件（渐进披露仍按事件呈现，s3 不入流）；否则 currentStepIDOf
    // 会指向 pending 的 s3，赏析完成后课不收口。
    mock.steps.s3.state = "done";
    const listen = mock.steps[LESSON_CONV_LISTEN_STEP.step_id];
    listen.state = "active";
    mock.current = listen.step_id;
    seed("node_entered", listen.step_id, { phase: "" });
  }
  if (extendsTail) {
    // 实践一已过（node_entered→node_done，相位保持 roster 默认 rhythm）。
    const practice = mock.steps[LESSON_CONV_PRACTICE_STEP.step_id];
    practice.state = "active";
    seed("node_entered", practice.step_id, { phase: practice.phase ?? "rhythm" });
    practice.state = "done";
    practice.result = "passed";
    seed("node_done", practice.step_id, { result: "passed" });
  }
  if (startAt === "final") {
    const finalRow = mock.steps[LESSON_CONV_FINAL_STEP.step_id];
    finalRow.state = "active";
    mock.current = finalRow.step_id;
    seed("node_entered", finalRow.step_id, { phase: finalRow.phase ?? "brief" });
    // 首次「生成两版」注入一次失败（契约 §5 不假装完成→重试成功）。
    mock.versions.failOnce = true;
  }
  if (startAt === "closing") {
    // 成曲已就绪并「听过」（listened）、已 done；收局 active（S2 场景的回看种子）。
    const finalRow = mock.steps[LESSON_CONV_FINAL_STEP.step_id];
    finalRow.state = "active";
    finalRow.phase = "versions";
    seed("node_entered", finalRow.step_id, { phase: "versions" });
    mock.versions.seq = 1;
    mock.versions.ready = true;
    mock.versions.preferred = "listened";
    finalRow.state = "done";
    finalRow.result = "passed";
    mock.records.push({
      step_id: finalRow.step_id,
      kind: "final_versions",
      title: finalRow.title,
      preference: "listened",
      result: "passed",
      cycle_attempt: 1,
      submission_count: 1
    });
    seed("preference_recorded", finalRow.step_id, { preference: "listened" });
    seed("node_done", finalRow.step_id, { result: "passed" });
    const closing = mock.steps[LESSON_CONV_CLOSING_STEP.step_id];
    closing.state = "active";
    mock.current = closing.step_id;
    seed("node_entered", closing.step_id, { phase: "" });
    // 首次「保存并结课」注入一次失败（fail-honest：不伪造完成→重试成功）。
    mock.closeFailOnce = true;
  }
  return mock;
}

function lessonConvStepView(mock, stepID) {
  const row = mock.steps[stepID];
  if (!row) return null;
  return {
    step_id: row.step_id,
    kind: row.kind,
    title: row.title,
    state: row.state,
    phase: row.phase ?? "",
    attempt: row.attempt ?? 0,
    click_enabled: false,
    ...(row.result ? { result: row.result } : {}),
    // 555：exercise 透传（LESSON_CONV_PRACTICE_STEP 种的数据；缺席场景零变化）。
    ...(row.exercise ? { exercise: row.exercise } : {}),
    // 560：判定窗口透传（引擎 StepView.answer_window 镜像；缺席零变化）。
    ...(row.answer_window ? { answer_window: row.answer_window } : {}),
    // 566：作答约束透传（引擎 StepView.answer_grid/answer_durations 镜像；
    // 缺席=缺省十六分网格+全时值面板，旧文档/旧场景零变化）。
    ...(row.answer_grid ? { answer_grid: row.answer_grid } : {}),
    ...(row.answer_durations ? { answer_durations: row.answer_durations } : {})
  };
}

function lessonConvSessionState(mock) {
  return {
    schema_version: "vit.lessonrun_state.v0",
    lesson_id: LESSON_CONVERSATION_LESSON_ID,
    project_uuid: LESSON_PROJECT_UUID,
    conversation_id: "",
    steps: mock.roster.map((row) => {
      const current = mock.steps[row.step_id];
      return {
        step_id: current.step_id,
        kind: current.kind,
        state: current.state,
        phase: current.phase ?? "",
        attempt: current.attempt ?? 0,
        ...(current.result ? { result: current.result } : {})
      };
    }),
    records: mock.records,
    events: mock.events
  };
}

/**
 * 595 D6B-S6-FOCUS-1：焦点稳定性探针的就绪钩子（只由 e2e 场景
 * "lesson-conversation-focus" 启用；缺省 pollHeartbeat=false → 既有场景
 * 回执/事件字节零变化）。
 *
 * 目的：让「3s 只读状态轮询真的命中并完成一次渲染」在 DOM 上可观察——每次
 * GET /agent/lesson/state 追加一条本面不认识的教学事件（e2e_focus_probe_tick），
 * 时间轴按既有 fail-honest 口径把它计入 [data-lesson-conv-unknown-events] 计数，
 * 于是探针可以「等计数 +1」而不是用固定 sleep 等轮询。事件不进入 steps/records，
 * 不推进课程、不改变 current/相位；真栈与产品路径永远不会产生该事件。
 */
export function createLessonConversationMock({ startAt = "", pollHeartbeat = false } = {}) {
  let mock = lessonConvInitial(startAt);
  // 595：轮询心跳只用于 e2e 可观察性（见上方注释）。
  let heartbeatSeq = 0;

  // 553：编辑器旅程腿（仅 startAt="practice" 暴露缝）——谱面桥 4 工具的 mock 脚本面。
  // clip 音符状态可写（apply_midi_note_patch=replace_region 整段覆盖语义 → 回读一致链）。
  // 4/4 @120bpm、clip 长 4 秒 = 8 拍、起点 0——与 ui/state 种子的 8 拍空片段一致。
  const scoreClipState = { notes: [] };
  const scoreInvokeHandlers = {
    analyze_midi_transformations: () => {
      const isEightBars24 = mock.current === LESSON_CONV_PRACTICE3_8BARS_STEP.step_id;
      return {
        music_context_echo: {
          tempo_bpm: 120,
          time_signature_numerator: isEightBars24 ? 2 : 4,
          time_signature_denominator: 4,
          tempo_setting_count: 1,
          time_sig_setting_count: 1
        }
      };
    },
    get_midi_clip_notes: () => ({ notes: scoreClipState.notes }),
    get_midi_clip_data: () => ({
      start_seconds: 0,
      length_seconds: mock.current === LESSON_CONV_PRACTICE3_8BARS_STEP.step_id ? 8 : 4
    }),
    apply_midi_note_patch: (args) => {
      const op = Array.isArray(args?.operations) ? args.operations[0] : null;
      if (!op || op.op !== "replace_region") {
        return { status: "error", error: "e2e mock: 仅脚本化 replace_region" };
      }
      scoreClipState.notes = (op.notes ?? []).map((note, index) => ({
        id: `mock-${index + 1}`,
        pitch: note.pitch,
        start: note.start,
        length: note.length
      }));
      return { status: "ok", message: "replace_region applied (mock)" };
    }
  };

  // 537 LEGAME-PERSONA-1：工程级画像前置对话状态机（mock 面，语义与
  // agent/internal/chat/lesson_persona.go 同形：封闭选词、一次说齐、跳过、
  // asked_text 复用；乐局已开始（mock.exists）= done 进度恢复优先）。
  let persona = lessonPersonaInitial();

  function personaReset() {
    persona = lessonPersonaInitial();
  }

  function personaAddressAck() {
    return persona.user_address || "你";
  }

  function personaExtractNames(message) {
    const pronouns = new Set(["你", "我", "他", "她", "它", "这", "那"]);
    const fillers = ["就行", "就好", "吧", "啦", "哦", "呀", "哈", "了", "呗", "嘛", "呢", "啊"];
    const pick = (patterns) => {
      for (const re of patterns) {
        const match = re.exec(message);
        if (!match) continue;
        let name = match[1].trim();
        for (let changed = true; changed && name; ) {
          changed = false;
          for (const filler of fillers) {
            if (name.endsWith(filler) && name.length > filler.length) {
              name = name.slice(0, -filler.length);
              changed = true;
            }
          }
        }
        if (!name || name.length > 16 || pronouns.has(name[0])) continue;
        return name;
      }
      return "";
    };
    const user = pick(LESSON_PERSONA_USER_PATTERNS);
    if (user) persona.user_address = user;
    const vit = pick(LESSON_PERSONA_VIT_PATTERNS);
    if (vit) persona.vit_address = vit;
  }

  function personaCompleteReply() {
    return `妥了，${personaAddressAck()}——那咱们开始这一局。`;
  }

  function personaAdvance(message) {
    const stage = persona.stage;
    if (stage === "greeting") {
      if (LESSON_PERSONA_START_WORDS.has(message)) {
        persona.stage = "done";
        return { reply: personaCompleteReply(), workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "done", persona_status: "default" } };
      }
      if (LESSON_PERSONA_CHAT_FIRST_WORDS.has(message)) {
        persona.stage = "q_name";
        persona.asked_kind = "name";
        persona.asked_count = 1;
        persona.asked_text = `先自我介绍一下：我叫Vit，你也可以给我起个名字。我怎么称呼你？`;
        return { reply: persona.asked_text, workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "q_name", asked_count: 1 } };
      }
      return null; // 问候期普通轮放行（不偷会话轮）
    }
    if (stage === "q_name") {
      if (LESSON_PERSONA_SKIP_WORDS.has(message)) {
        persona.stage = "done";
        return { reply: personaCompleteReply(), workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "done", persona_status: persona.status } };
      }
      personaExtractNames(message);
      if (LESSON_PERSONA_HINTS.some((token) => message.includes(token))) {
        // 一次说齐：首答已给出人设 → 直接采用并开始（第三问不问）。
        persona.persona_text = message.slice(0, 160);
        persona.status = "collected";
        persona.stage = "done";
        return { reply: personaCompleteReply(), workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "done", persona_status: "collected", user_address: persona.user_address, vit_address: persona.vit_address } };
      }
      persona.stage = "q_persona";
      persona.asked_kind = "persona";
      persona.asked_count = 2;
      persona.asked_text = "这局，你想跟什么样的人聊音乐？";
      return { reply: persona.asked_text, workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "q_persona", asked_count: 2 } };
    }
    if (stage === "q_persona") {
      if (LESSON_PERSONA_SKIP_WORDS.has(message)) {
        persona.stage = "done";
        return { reply: personaCompleteReply(), workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "done", persona_status: persona.status } };
      }
      persona.persona_text = message.slice(0, 160);
      persona.status = "collected";
      persona.stage = "done";
      return { reply: personaCompleteReply(), workflow: "lesson_persona", workflow_data: { schema_version: "vit.lesson_persona.v1", stage: "done", persona_status: "collected", user_address: persona.user_address, vit_address: persona.vit_address } };
    }
    return null;
  }

  function appendEvent(kind, stepID, detail) {
    mock.seq += 1;
    mock.events.push({
      seq: mock.seq,
      kind,
      ...(stepID ? { step_id: stepID } : {}),
      at: new Date().toISOString(),
      ...(detail ? { detail } : {})
    });
  }

  function enterNode(stepID) {
    const row = mock.steps[stepID];
    row.state = "active";
    row.phase = mock.roster.find((entry) => entry.step_id === stepID)?.phase ?? "";
    row.attempt = 0;
    delete row.result;
    mock.current = stepID;
    appendEvent("node_entered", stepID, { phase: row.phase });
  }

  function nodeDone(stepID, result) {
    const row = mock.steps[stepID];
    row.state = "done";
    row.result = result;
    appendEvent("node_done", stepID, { result });
    if (row.kind === "knowledge") {
      mock.records = mock.records.filter((record) => record.step_id !== stepID);
      mock.records.push({
        step_id: stepID,
        kind: row.kind,
        title: row.title,
        result,
        cycle_attempt: row.attempt ?? 0,
        submission_count: Math.max(1, row.attempt ?? 0)
      });
    }
  }

  function start() {
    if (mock.exists) return { resumed: true };
    mock.exists = true;
    appendEvent("lesson_started", "");
    enterNode("s0_opening");
    return { resumed: false };
  }

  function reset(chapter = "") {
    // S4a-补：chapter="listen" 在既有 startAt 场景之上种赏析场景（e2e 同一
    // mock server 内切换）；579：chapter="practice3-8bars" 种 2/4 八小节场景
    // （只用于 layout e2e）；其它值沿用构造场景。
    // 595：chapter="focus-chat" 在 focus 探针内切到「缺省会话 roster」（对话输入
    // 框+步骤切换腿用；play 前由探针自行 POST /agent/lesson/start 预启动）。
    const targetStartAt =
      chapter === "listen"
        ? "listen"
        : chapter === "practice3-8bars"
          ? "practice3_8bars"
          : chapter === "focus-chat"
            ? ""
            : startAt;
    mock = lessonConvInitial(targetStartAt);
    heartbeatSeq = 0;
    personaReset();
    scoreClipState.notes = [];
    return { ok: true };
  }

  function enterStepReceipt(stepID, mode) {
    const view = lessonConvStepView(mock, stepID);
    if (!view) return null;
    const receipt = { ok: true, mode, step: view };
    if (view.kind === "knowledge") {
      // 与引擎同构：review 任何相位都可取主用题载荷；work 只在 main 相位给题。
      if (mode === "review" || view.phase === "main") {
        if (stepID === "s1") receipt.payload = LESSON_CONV_Q1;
      }
      // teach 载荷（瘦身材料/讲稿，答案面零到达）只在 teach 相位下发。
      if (view.phase === "teach") receipt.teach = LESSON_CONV_TEACH[stepID];
    } else {
      receipt.teach = LESSON_CONV_TEACH[stepID];
    }
    return receipt;
  }

  // 534-D6B S2：E12 摘要投影（records → 行；与引擎 summary.go 面同形）。
  function lessonConvSummaryOf(current) {
    return {
      lesson_id: LESSON_CONVERSATION_LESSON_ID,
      project_uuid: LESSON_PROJECT_UUID,
      completed: current.saved || current.current === "",
      exists: true,
      llm_free: true,
      rows: current.records.map((record) => ({
        step_id: record.step_id,
        title: record.title ?? record.step_id,
        kind: record.kind,
        result: record.result,
        submission_count: record.submission_count ?? 1,
        snapshot_count: 0,
        redo_count: 0,
        ...(record.preference ? { preference: record.preference } : {})
      }))
    };
  }

  async function handle(method, pathname, url, body) {
    if (pathname === "/__e2e/lesson/reset" && method === "POST") {
      return { handled: true, status: 200, payload: reset(String(body?.chapter ?? "")) };
    }
    if (pathname === "/agent/runtime/status" && method === "GET") {
      return { handled: true, status: 200, payload: { status: "ok", continuations: [] } };
    }
    if (pathname === "/agent/lesson/document/status" && method === "GET") {
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          bound: true,
          hash_match: true,
          lesson_id: LESSON_CONVERSATION_LESSON_ID,
          schema_version: "vit.lesson_document.v0",
          document_sha256: "mock-conv-doc-sha256",
          document_path: "mock/lesson-conversation.v0.yaml"
        }
      };
    }
    if (pathname === "/agent/lesson/state" && method === "GET") {
      if (!mock.exists) return { handled: true, status: 200, payload: { ok: true, exists: false } };
      if (pollHeartbeat) {
        // 595：e2e 探针心跳——每次状态轮询追加一条未知教学事件，令时间轴的
        // unknown 计数产生每 tick 可观察变化（不推进课程；见 create 注释）。
        heartbeatSeq += 1;
        mock.seq += 1;
        mock.events.push({
          seq: mock.seq,
          kind: "e2e_focus_probe_tick",
          at: new Date().toISOString(),
          detail: { tick: heartbeatSeq }
        });
      }
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          exists: true,
          state: lessonConvSessionState(mock),
          restore_report: { dropped_unknown_steps: 0, dropped_unknown_states: 0, kept_unknown_events: 0 }
        }
      };
    }
    // 537：工程级画像读面（会话面问候门数据源；started=进度恢复优先 → stage done）。
    if (pathname === "/agent/lesson/persona" && method === "GET") {
      const started = mock.exists;
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          started,
          persona: {
            user_address: persona.user_address || "你",
            vit_address: persona.vit_address || "Vit",
            persona_text: persona.persona_text,
            status: persona.status,
            is_default: persona.status !== "collected"
          },
          flow: {
            stage: started ? "done" : persona.stage,
            asked_text: persona.asked_text,
            asked_kind: persona.asked_kind,
            asked_count: persona.asked_count
          }
        }
      };
    }
    // 562 LESSON-ANSWER-CLIP-RELOAD-1：实践步答题片段只读查询（引擎 AnswerClip
    // 的 mock——按步判定窗口从 mock 轨面找 MIDI 片段，窗口匹配与引擎同口径：
    // 有拍长「包含 w0」、容差 1e-6；回执形状=lessonrun.AnswerClipReceipt）。影子
    // ui/state 行已改回真实形状（只有秒无拍键），practice e2e 的编辑器绑定走的
    // 就是这条路（found → webui 按 clip_id 在目录建 ScoreTarget）。
    if (pathname === "/agent/lesson/answer_clip" && method === "GET") {
      const stepID = url.searchParams.get("step_id") || mock.current;
      if (stepID === LESSON_CONV_PRACTICE3_8BARS_STEP.step_id) {
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            step_id: stepID,
            answer_track: "答题三",
            window: [0, 16],
            found: true,
            clip_id: "clip-answer-3",
            track_id: "trk-answer-3",
            start_beats: 0,
            length_beats: 16
          }
        };
      }
      const windows = { s13_form_free_curve: [0, 8] };
      const win = windows[stepID];
      if (!win) {
        return { handled: true, status: 200, payload: { ok: true, step_id: stepID, answer_track: "", window: [0, 0], found: false, reason: "not_practice_step" } };
      }
      const tol = 1e-6;
      const answerClipTable = [
        { clip_id: "clip-answer-2nd", track_id: "trk-answer-1", start_beats: 8, length_beats: 8 },
        { clip_id: "clip-answer-1", track_id: "trk-answer-1", start_beats: 0, length_beats: 8 }
      ];
      const hit = answerClipTable.find((row) => row.start_beats - tol <= win[0] && win[0] < row.start_beats + row.length_beats - tol);
      return {
        handled: true,
        status: 200,
        payload: hit
          ? { ok: true, step_id: stepID, answer_track: "答题一", window: win, found: true, clip_id: hit.clip_id, track_id: hit.track_id, start_beats: hit.start_beats, length_beats: hit.length_beats }
          : { ok: true, step_id: stepID, answer_track: "答题一", window: win, found: false, reason: "no_midi_clip_matching_window" }
      };
    }
    if (pathname === "/agent/lesson/start" && method === "POST") {
      const started = start();
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          resumed: started.resumed,
          session: {
            lesson_id: LESSON_CONVERSATION_LESSON_ID,
            project_uuid: LESSON_PROJECT_UUID,
            current_step_id: mock.current,
            completed: false,
            steps: mock.roster.map((row) => lessonConvStepView(mock, row.step_id))
          },
          preset: {
            tracks_added: ["答题一", "答题二", "答题三", "鼓"],
            all_muted: true,
            meter_applied: false,
            click_enabled: false,
            existing_content_untouched: true
          }
        }
      };
    }
    if (pathname === "/agent/lesson/enter_step" && method === "POST") {
      const stepID = String(body?.step_id ?? "");
      const mode = String(body?.mode ?? "work");
      if (!mock.exists) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "not_started", message: "lesson not started" } } };
      }
      // FIX-LESSON-REVIEW-ENTRY-1：redo 语义（引擎同构的最小 mock）——只有已完成
      // 的步可重做；该步回 active/brief（knowledge 回 teach），后续步回 pending，
      // 当前步指向被重做步（时间轴事件历史保留，服务端 redo 不改写历史）。
      if (mode === "redo") {
        const row = mock.steps[stepID];
        if (!row) {
          return { handled: true, status: 404, payload: { ok: false, error: { code: "step_not_found", message: `step ${stepID} not in roster` } } };
        }
        if (row.state !== "done") {
          return { handled: true, status: 409, payload: { ok: false, error: { code: "not_active_step", message: "redo requires a completed step" } } };
        }
        let reached = false;
        for (const rosterRow of mock.roster) {
          const target = mock.steps[rosterRow.step_id];
          if (rosterRow.step_id === stepID) {
            reached = true;
            target.state = "active";
            target.phase = target.kind === "knowledge" ? "teach" : "brief";
            mock.current = stepID;
          } else if (reached) {
            target.state = "pending";
            target.result = "";
          }
        }
      }
      const receipt = enterStepReceipt(stepID, mode);
      if (!receipt) {
        return { handled: true, status: 404, payload: { ok: false, error: { code: "step_not_found", message: `step ${stepID} not in roster` } } };
      }
      return { handled: true, status: 200, payload: receipt };
    }
    // FIX-S19-YUE2-SINGLE-1：成曲单版面（versions status/prepare/cancel +
    // preference listened；回执形状与 520 lesson-journey mock 逐字同面）。
    const versionAsset = (seq, ready) => ({
      state: ready ? "ready" : "failed",
      non_silent: ready,
      duration_seconds: ready ? 81 : 0,
      sha256: "aa",
      audio_file_path: ready ? `D:/e2e-mock/lesson-conv-versions/seq_${seq}/yue2.wav` : "",
      rendered_at: ready ? "2026-12-05T22:00:00Z" : "",
      timbre: { kind: "yue2_generated", preset_id: "yue-local", preset_name: "YuE2 · 学员八小节" },
      ...(ready ? {} : { failure: "YuE2 生成失败（mock）" })
    });
    if (pathname === "/agent/lesson/versions/status" && method === "GET") {
      const v = mock.versions;
      if (!v.seq) {
        return { handled: true, status: 200, payload: { ok: true, exists: false, ready: false, seq: 0, source_fresh: false } };
      }
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          exists: true,
          ready: v.ready,
          seq: v.seq,
          fingerprint: `fp-${v.seq}`,
          source_fresh: v.ready && !v.stale,
          version: versionAsset(v.seq, v.ready),
          ...(v.lastError ? { last_error: v.lastError } : {})
        }
      };
    }
    if (pathname === "/agent/lesson/versions/prepare" && method === "POST") {
      const v = mock.versions;
      const row = mock.steps[mock.current];
      if (mock.current !== LESSON_CONV_FINAL_STEP.step_id || row?.phase !== "versions") {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "not_active_step", message: "versions requires active final_versions step in versions phase" } } };
      }
      if (v.failOnce) {
        // 首次注入失败（不假装完成）；失败码/文案落 status.last_error。
        v.failOnce = false;
        v.seq += 1;
        v.ready = false;
        v.lastError = { code: "yue_generation_failed", message: "YuE2 生成失败（mock 注入一次）" };
        return { handled: true, status: 500, payload: { ok: false, error: v.lastError } };
      }
      v.seq += 1;
      v.ready = true;
      v.lastError = null;
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          reused: false,
          seq: v.seq,
          fingerprint: `fp-${v.seq}`,
          source: { track: "答题三", note_count: 16, first_note_beat: 0, tempo_bpm: 80, fingerprint: `fp-${v.seq}` },
          snapshot_crosscheck: { seq: 3, note_count: 16, match: true },
          version: versionAsset(v.seq, true)
        }
      };
    }
    if (pathname === "/agent/lesson/versions/cancel" && method === "POST") {
      return { handled: true, status: 200, payload: { ok: true, cancelled: false } };
    }
    if (pathname === "/agent/lesson/preference" && method === "POST") {
      // FIX-S19-YUE2-SINGLE-1：S19 单版完成确认 = preferred="listened"
      // （旧 a/b 归一兼容）；记录后服务端推进：s19 done → 收局 node_entered。
      const v = mock.versions;
      if (!(v.ready && mock.current === LESSON_CONV_FINAL_STEP.step_id)) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "step_not_done", message: "YuE2 成曲未就绪，「我听过了」不可提交" } } };
      }
      const rawPreferred = String(body?.preferred ?? "");
      if (rawPreferred !== "listened" && rawPreferred !== "version_a" && rawPreferred !== "version_b") {
        return { handled: true, status: 422, payload: { ok: false, error: { code: "invalid_input", message: "preferred must be listened" } } };
      }
      v.preferred = "listened";
      const finalRow = mock.steps[LESSON_CONV_FINAL_STEP.step_id];
      mock.records = mock.records.filter((record) => record.step_id !== finalRow.step_id);
      mock.records.push({
        step_id: finalRow.step_id,
        kind: "final_versions",
        title: finalRow.title,
        preference: "listened",
        result: "passed",
        cycle_attempt: 1,
        submission_count: 1
      });
      appendEvent("preference_recorded", finalRow.step_id, { preference: "listened" });
      nodeDone(finalRow.step_id, "passed");
      enterNode(LESSON_CONV_CLOSING_STEP.step_id);
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          record: { step_id: finalRow.step_id, kind: "final_versions", title: finalRow.title, preference: "listened", result: "passed", cycle_attempt: 1, submission_count: 1 },
          next_step: lessonConvStepView(mock, LESSON_CONV_CLOSING_STEP.step_id)
        }
      };
    }
    // 534-D6B S2：收局面（close + E12 summary）。摘要行=records 投影（llm_free
    // 面与引擎 summary.go 同形：completed/exists/rows/preference）。
    if (pathname === "/agent/lesson/close" && method === "POST") {
      if (!mock.exists || mock.current !== LESSON_CONV_CLOSING_STEP.step_id) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "not_active_step", message: "close requires active closing step" } } };
      }
      if (mock.closeFailOnce) {
        // 注入一次保存失败（fail-honest：不伪造完成，错误原样回传）。
        mock.closeFailOnce = false;
        return { handled: true, status: 500, payload: { ok: false, error: { code: "save_failed", message: "close failed (mock 注入一次)" } } };
      }
      mock.saved = true;
      appendEvent("lesson_saved", "");
      // 结课（引擎语义：保存成功=课已完成）——全部步 done、无 active 步。
      for (const row of Object.values(mock.steps)) {
        row.state = "done";
      }
      mock.current = "";
      return { handled: true, status: 200, payload: { ok: true, lesson_saved: true, summary: lessonConvSummaryOf(mock) } };
    }
    if (pathname === "/agent/lesson/summary" && method === "GET") {
      return { handled: true, status: 200, payload: lessonConvSummaryOf(mock) };
    }
    if (pathname === "/agent/lesson/continue" && method === "POST") {
      if (!mock.exists) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "not_started", message: "lesson not started" } } };
      }
      const row = mock.steps[mock.current];
      if (!row) {
        return { handled: true, status: 409, payload: { ok: false, error: { code: "lesson_complete", message: "no active step" } } };
      }
      if (row.kind === "final_versions" && row.phase === "brief") {
        // 成曲 brief→versions（相位推进；同节点不出第二个 node_entered——
        // 引擎 machine.go 同语义，避免时间轴重复节点）。
        row.phase = "versions";
        appendEvent("continue_passed", row.step_id);
        return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
      }
      if (row.kind === "opening") {
        appendEvent("continue_passed", row.step_id);
        nodeDone(row.step_id, "passed");
        enterNode("s1");
        return { handled: true, status: 200, payload: { ok: true, transition: "node_done", next_step: lessonConvStepView(mock, "s1") } };
      }
      if (row.kind === "listen_only") {
        // S4a-补：只讲步继续（引擎 machine.go T2/T7 同款：continue_passed +
        // node_done，无相位）。赏析是本场景 roster 末步 → 无后续步，课完成
        // （current=""，与引擎 advance 到末尾同语义）。
        appendEvent("continue_passed", row.step_id);
        nodeDone(row.step_id, "passed");
        mock.current = "";
        return { handled: true, status: 200, payload: { ok: true, transition: "node_done" } };
      }
      if (row.kind === "knowledge" && row.phase === "teach") {
        row.phase = "main";
        appendEvent("continue_passed", row.step_id);
        appendEvent("question_presented", row.step_id, { variant: "main", question_id: LESSON_CONV_Q1.question_id });
        return { handled: true, status: 200, payload: { ok: true, transition: "phase_advanced" } };
      }
      return { handled: true, status: 409, payload: { ok: false, error: { code: "not_at_teach_phase", message: "continue only valid from teach phase" } } };
    }
    if (pathname === "/agent/lesson/submit_answer" && method === "POST") {
      const row = mock.steps[mock.current];
      if (!row || row.kind !== "knowledge" || row.phase !== "main") {
        return { handled: true, status: 422, payload: { ok: false, error: { code: "not_active_step", message: "objective submission requires active knowledge main phase" } } };
      }
      if (String(body?.choice_key ?? "") === LESSON_CONV_Q1.answer) {
        nodeDone(row.step_id, "correct");
        enterNode("s2");
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            outcome: "correct",
            attempt: (row.attempt ?? 0) + 1,
            result: "correct",
            record: mock.records.find((record) => record.step_id === row.step_id),
            next_step: lessonConvStepView(mock, "s2")
          }
        };
      }
      row.attempt = (row.attempt ?? 0) + 1;
      appendEvent("attempt_wrong", row.step_id, {
        attempt: row.attempt,
        phase: "main",
        question_id: LESSON_CONV_Q1.question_id
      });
      appendEvent("hint_shown", row.step_id, { attempt: row.attempt });
      return { handled: true, status: 200, payload: { ok: true, outcome: "hint", attempt: row.attempt, hint: LESSON_CONV_Q1.hint } };
    }
    // 534-D6B1：practice 当前步的 E4 实践提交（嵌入式面板驱动；回执形状与
    // 520 lesson-journey mock 的 rhythm 硬条件未过面同构——快照 + 条件逐条）。
    if (pathname === "/agent/lesson/submit_practice" && method === "POST") {
      const stepID = mock.current;
      const row = mock.steps[stepID];
      const phase = String(body?.phase ?? "");
      if (!row || row.kind !== "practice1_form") {
        return { handled: true, status: 422, payload: { ok: false, error: { code: "not_active_step", message: "practice submission requires practice step" } } };
      }
      mock.attempts += 1;
      mock.seq += 1;
      const snapshot = {
        snapshot_id: `snap-${mock.seq}`,
        seq: mock.seq,
        step_id: stepID,
        phase,
        at: new Date().toISOString(),
        source_track: "答题一",
        note_count: 6,
        content_sha256: "e2e-conv-practice",
        relative_path: `items/snap-${mock.seq}.json`
      };
      if (phase === "rhythm") {
        // 第一次节奏提交=硬条件未过（停在本步，可改后重新提交）——面板呈现条件白话区。
        return {
          handled: true,
          status: 200,
          payload: {
            ok: true,
            outcome: "retry",
            snapshot,
            judgment: {
              pass: false,
              conditions: [
                { id: "total_beats", pass: false, phrase: "合计拍数要 8 拍（现在 7.5）", fact: "7.5" },
                { id: "grid_onsets", pass: true, phrase: "起点都在八分网格上" }
              ]
            }
          }
        };
      }
      return { handled: true, status: 400, payload: { ok: false, error: { code: "invalid_input", message: `phase ${phase} not submittable` } } };
    }
    // 600 LESSON-HINT-RELOAD-1：E5 hint 只读复显（引擎 lessonrun.Engine.Hint 同语义：
    // attempt>=1 才 available+具体提示；否则 available=false）。只服务对话面
    // 刷新/重进后的答错提示恢复断言（既有场景的路由集合增量；不写课程状态）。
    if (pathname === "/agent/lesson/hint" && method === "POST") {
      const row = mock.steps[mock.current];
      const attempts = row?.attempt ?? 0;
      const hintText = row?.kind === "knowledge" && mock.current === "s1" ? LESSON_CONV_Q1.hint : "";
      return {
        handled: true,
        status: 200,
        payload: {
          ok: true,
          available: attempts >= 1 && hintText !== "",
          attempt: attempts,
          hint: attempts >= 1 ? hintText : "",
          step_id: mock.current
        }
      };
    }
    if (pathname === "/agent/lesson/material_score" && method === "GET") {
      const ref = url.searchParams.get("ref") ?? "";
      const score = LESSON_CONV_SCORES[ref];
      if (!score) {
        return { handled: true, status: 404, payload: { ok: false, error: { code: "invalid_input", message: `unknown material ref ${ref}` } } };
      }
      return { handled: true, status: 200, payload: score };
    }
    if (pathname === "/agent/lesson/audition/play_material" && method === "POST") {
      return {
        handled: true,
        status: 200,
        payload: {
          status: "ok",
          command: "audition.play_material",
          session: {
            status: "playing",
            session_id: "conv-audition-1",
            audition_preview_plane: { audio_is_playing: true },
            playback_range: { effective_start_seconds: 0, effective_duration_seconds: 2, file_duration_seconds: 12 }
          }
        }
      };
    }
    if (pathname === "/agent/lesson/audition/stop_material" && method === "POST") {
      return { handled: true, status: 200, payload: { status: "ok", command: "audition.stop_material" } };
    }
    if (pathname === "/agent/lesson/audition/status_material" && method === "POST") {
      return { handled: true, status: 200, payload: { status: "stopped", command: "audition.status_material" } };
    }
    // 未脚本化的 lesson 端点：交 mockAgentServer 的 /agent/* 兜底（回 {}）。
    return { handled: false };
  }

  return {
    handle,
    reset,
    state: () => mock,
    // 537：chat 拦截面——画像前置对话封闭选词/问题期作答收口；未拦截时回落
    // 场景既有脚本化回复（追问面不变）。
    chatReply(message) {
      const personaReply = personaAdvance(String(message ?? "").trim());
      if (personaReply) return personaReply;
      return LESSON_CONVERSATION_CHAT_REPLIES[message] ?? null;
    },
    // 553：编辑器旅程缝（仅 practice 场景暴露）——其余场景两缝均 undefined，
    // mockAgentServer 走既有选择链/固定 invoke tool 表（行为零变化）。
    ...(startAt === "practice"
      ? {
          uiState: () => lessonPracticeUiState(),
          invokeTool: (tool, args) => {
            const handler = scoreInvokeHandlers[tool];
            return handler ? handler(args) : null;
          }
        }
      : {})
  };
}

/* ------------------ 537 LEGAME-PERSONA-1：mock 画像面词形 ------------------ */

function lessonPersonaInitial() {
  return { stage: "greeting", asked_text: "", asked_kind: "", asked_count: 0, user_address: "", vit_address: "", persona_text: "", status: "default" };
}

const LESSON_PERSONA_START_WORDS = new Set(["直接开始", "直接开始吧", "开始吧", "开始"]);
const LESSON_PERSONA_CHAT_FIRST_WORDS = new Set(["先聊两句", "聊两句", "先聊聊", "聊聊", "随便聊聊", "先聊会", "先聊会儿", "先聊两句吧"]);
const LESSON_PERSONA_SKIP_WORDS = new Set(["跳过", "跳过吧", "不用了", "不用问", "别问了", "直接开始", "直接开始吧", "就这样", "就这样吧", "开始吧"]);
const LESSON_PERSONA_HINTS = [
  "像", "朋友", "老师", "搭档", "口吻", "语气", "说话", "性格", "客套", "幽默",
  "严肃", "活泼", "温柔", "随意", "轻松", "风格", "直点", "直些", "话直", "别太",
  "正经", "健谈", "话少", "高冷"
];
const LESSON_PERSONA_USER_PATTERNS = [
  /(?:叫|称呼)(?:我|咱)\s*([^\s，。！？,.!?;；、"']{1,8})/,
  /我(?:叫|是)\s*([^\s，。！？,.!?;；、"']{1,8})/
];
const LESSON_PERSONA_VIT_PATTERNS = [
  /(?:叫|称呼)\s*你\s*([^\s，。！？,.!?;；、"']{1,8})/,
  /你(?:叫|是)\s*([^\s，。！？,.!?;；、"']{1,8})/
];
/** 新增 scenario 的对话回复（tutor start 不可用——课程由乐局会话面承载）。
 *  537：chatReply 先经画像拦截面，未拦截再回落本表。 */
export const LESSON_CONVERSATION_CHAT_REPLIES = {
  "同音反复是什么意思？": {
    reply: "同音反复：同一个音连续出现、音高不变。开头四个音就是同一个音。"
  },
  "我听到四个音是一样的，对吗？": {
    reply: "对，你听对了——开头四个音音高相同，这就是同音反复。准备好就点「开始测验」。"
  }
};

export const LESSON_CONVERSATION_TUTOR_UNAVAILABLE = {
  status: "unavailable",
  reason: "lesson-conversation: 本节由乐局会话面承载，不启用导师实验开场"
};
