/*
 * E2E-WEBUI-SKELETON-1（池序 445，第一腿）：浏览器级 DOM 旅程烟测装置——mock agent HTTP 服务。
 *
 * 装置红线（卡面）：
 * - 不做真 LLM：/agent/* 全部脚本化响应；脚本数据只服务本装置（不读不改仓库 fixture）；
 * - 不动产品代码/server：本文件是新增独立 node:http 服务，不 import 任何 src/ 代码；
 * - 响应形状以 webui 读取面为准（src/lib/api.ts / src/project/projectService.ts
 *   的回执映射是唯一权威——字段名、枚举值与真服务同 face）。
 *
 * 场景 1 = tutor 控件全旅程（复刻 437/443 手工流，卡面六点）：
 *   自动开场 1/3（数字输入）→ 错输入 999 不推进 → 对输入 4 推进 2/3（answer_kind=text
 *   文本框切换）→ 对输入「模进」到 3/3 completed 双禁用 → 装载 midi_clip 材料 →
 *   material_score 回读 3 音 4/4 谱面。
 *
 * SIM-WIDGET-MOUNT-1（471）增量路由：POST /agent/invoke——BeatPad「应用速度」
 * set_tempo 脚本面（bpm>0 数值校验 + 回执回显 bpm，内核 handleSetTempo 同语义面）；
 * 脚本外 tool 诚实 400（不伪造回执形状）。既有场景零改动（此前 /agent/invoke
 * 未脚本化=404 分支，仅 beatpad-journey 消费）。
 *
 * 525 BEATPAD-KERNEL-METRONOME-1 通用 mock 段（additive，全场景可用）：
 * - get_project_state：BeatPad 复挂载/聚焦只读刷新面（529 shadow Summary 白名单
 *   透传同形——music_context {tempo_bpm,time_signature,time_sig_setting_count,
 *   time_signatures,click_track_enabled}，485 bar 域拍号表）；
 * - set_click：内核 TransportAudioService handleSetClick 同语义面（enabled 必须
 *   boolean fail-closed；回执=buildTransportReply 形状，含 click_track_enabled 回显）；
 * - 行为脚本：mock 工程音乐态（mockMusicState）可变——set_click 真改 clickEnabled，
 *   并递增 timesig generation（脚本面模拟「开关动作期间工具面并发改了工程拍号」，
 *   供「拍号显示随 mock music_context 变」断言；非产品语义，此处如实声明）；
 * - 证据面：解析后的 invoke 请求体全量入 state.invokeBodies（驱动侧落盘断言）。
 *
 * 端口：7878（vite.config.ts 既有 /agent 代理默认目标；可用 E2E_MOCK_PORT 覆盖，
 * 覆盖时驱动侧会同步设 VITE_AGENT_PROXY）。
 */

import { createServer } from "node:http";
import { createLessonMock, LESSON_UI_STATE } from "./lessonMockScript.mjs";
// 534-D6A：乐局对话化场景（lesson-conversation）——新场景分支；既有场景零改动。
// 534-D6B1：lesson-conversation-practice（当前步=practice 的 fallback 嵌入场景）。
import {
  createLessonConversationMock,
  LESSON_CONVERSATION_CHAT_REPLIES,
  LESSON_CONVERSATION_TUTOR_UNAVAILABLE
} from "./lessonMockScript.mjs";

export const MOCK_PROJECT_PATH = "D:/e2e-mock/tutor-demo.vitproj";
export const TUTOR_CONVERSATION_ID = "tutor-conv-e2e-1";
export const MATERIAL_TITLE = "主题片段";

/** material_score 回读音符（16 分网格对齐、单声部、音域内——midiScore.validateModel 面）。 */
const SCORE_NOTES = [
  { pitch: 60, start: 0, length: 1, velocity: 96 },
  { pitch: 64, start: 1, length: 1, velocity: 96 },
  { pitch: 67, start: 2, length: 1, velocity: 96 }
];

const MATERIALS = [
  {
    kind: "midi_clip",
    title: MATERIAL_TITLE,
    path: "D:/e2e-mock/materials/theme.mid",
    note_count: 3,
    duration_beats: 3,
    tempo_bpm: 120,
    loaded: false,
    loading: false
  }
];

/** ui/state：装载门探测 + fetchContext（project.project_path 是 tutor 自动开场触发器）。 */
const UI_STATE = {
  status: "ok",
  project: { project_path: MOCK_PROJECT_PATH, name: "tutor-demo.vitproj" },
  transport: { status: "ok" },
  tracks: [{ id: "trk-1", name: "Track 1" }],
  selected_track: null,
  selected_plugin: null,
  plugin_rack: null,
  ui_context: null,
  goal: null,
  agent_plan: null,
  artifacts: [],
  project_history: null,
  authority_mode: "supervised",
  checkout_blocked: false,
  capabilities: null,
  macro_controls: []
};

/** 步骤回复表：按提交文本寻址（内容寻址比调用序号计数更稳——UI 意外多发不串行）。 */
const STEP_REPLIES = {
  // 错输入：不推进（step_index 保持 1；answer_kind 缺省→number 不粘带）
  "999": {
    reply: "不对哦——再听一遍主题，数一数它有几个小节，然后重新输入。",
    workflow_data: { step_index: 1, step_total: 3, completed: false }
  },
  // 对输入：推进到第 2 步，文本输入型切换（444 面：answer_kind="text"）
  "4": {
    reply: "很好！第二步：请用一个词描述这段主题的发展手法（提示：每隔两小节整体移高）。",
    workflow_data: { step_index: 2, step_total: 3, completed: false, answer_kind: "text" }
  },
  // 对输入：完成（completed 双禁用面；answer_kind=text 保持文本框）
  模进: {
    reply: "漂亮！实验完成。最后一步：把材料装载到工程，看看它的谱面。",
    workflow_data: { step_index: 3, step_total: 3, completed: true, answer_kind: "text" }
  }
};

const START_RESPONSE = {
  status: "ok",
  conversation_id: TUTOR_CONVERSATION_ID,
  experiment_id: "exp-e2e-1",
  schema_version: "vit.tutor_sim.v1",
  project_path: MOCK_PROJECT_PATH,
  step_index: 1,
  step_total: 3,
  step_id: "s1",
  reply: "欢迎来到导师实验。第一步：这段主题有几个小节？（数字作答）",
  workflow_data: {
    step_index: 1,
    step_total: 3,
    completed: false,
    brief: "教学简报：先听主题，再数小节，最后装载材料查看谱面。",
    materials: MATERIALS
  }
};

const LOAD_MATERIAL_RESPONSE = {
  status: "ok",
  already_loaded: false,
  load: {
    loaded: true,
    track_id: "trk-1",
    clip_id: "clip-e2e-1",
    plugin_id: "vit-e2e-instrument",
    instrument_attached: true,
    instrument_error: ""
  }
};

const MATERIAL_SCORE_RESPONSE = {
  status: "ok",
  title: MATERIAL_TITLE,
  kind: "midi_clip",
  path: "D:/e2e-mock/materials/theme.mid",
  summary: { note_count: 3, duration_beats: 3, tempo_bpm: 120, division: 480 },
  notes: SCORE_NOTES
};

/* ────────────────────────────────────────────────────────────────────────────
 * 场景 3（486 SCORE-METER-MAP-1）：谱内换拍号的谱面卡只读显示。
 * 复用场景 1 的 tutor 控件旅程面（开场/装载/谱面开关），只换材料与
 * material_score 回执：mock 返回带三项 time_signatures（拍域线格式，
 * 487 TUTORSIM-TIMESIG-1 的服务端同形）的 15 音谱（= 教材夹具
 * pitch-repeat_annotated-phrase_F_96bpm_v2 的逐字节亲证音符序列）。
 * 场景 1 的脚本数据与回执形状零改动（仅 scenario="tutor-score-meter" 启用）。
 * ──────────────────────────────────────────────────────────────────────────── */

export const METER_MATERIAL_TITLE = "变拍号主题";

/** 15 音（beats 域，16 分网格、单声部）——夹具提取脚本逐字节亲证。 */
const METER_SCORE_NOTES = [
  { pitch: 72, start: 0, length: 0.5, velocity: 96 },
  { pitch: 72, start: 0.5, length: 0.5, velocity: 96 },
  { pitch: 72, start: 1, length: 0.5, velocity: 96 },
  { pitch: 72, start: 1.5, length: 0.5, velocity: 96 },
  { pitch: 72, start: 2, length: 0.5, velocity: 96 },
  { pitch: 72, start: 2.5, length: 0.5, velocity: 96 },
  { pitch: 74, start: 3, length: 1, velocity: 96 },
  { pitch: 72, start: 4, length: 1, velocity: 96 },
  { pitch: 67, start: 5, length: 0.5, velocity: 96 },
  { pitch: 67, start: 5.5, length: 0.5, velocity: 96 },
  { pitch: 67, start: 6, length: 0.75, velocity: 96 },
  { pitch: 69, start: 6.75, length: 0.25, velocity: 96 },
  { pitch: 65, start: 7, length: 0.5, velocity: 96 },
  { pitch: 65, start: 7.5, length: 0.5, velocity: 96 },
  { pitch: 60, start: 8, length: 1, velocity: 96 }
];

const METER_MATERIALS = [
  {
    kind: "midi_clip",
    title: METER_MATERIAL_TITLE,
    path: "D:/e2e-mock/materials/pitch-repeat_annotated-phrase_F_96bpm_v2.mid",
    note_count: 15,
    duration_beats: 9,
    tempo_bpm: 96,
    loaded: false,
    loading: false
  }
];

const METER_START_RESPONSE = {
  status: "ok",
  conversation_id: TUTOR_CONVERSATION_ID,
  experiment_id: "exp-e2e-meter-1",
  schema_version: "vit.tutor_sim.v1",
  project_path: MOCK_PROJECT_PATH,
  step_index: 1,
  step_total: 3,
  step_id: "s1",
  reply: "欢迎来到导师实验。第一步：这段主题有几个小节？（数字作答）",
  workflow_data: {
    step_index: 1,
    step_total: 3,
    completed: false,
    brief: "教学简报：先听主题，再数小节（注意谱内换拍号），最后装载材料查看谱面。",
    materials: METER_MATERIALS
  }
};

const METER_MATERIAL_SCORE_RESPONSE = {
  status: "ok",
  title: METER_MATERIAL_TITLE,
  kind: "midi_clip",
  path: "D:/e2e-mock/materials/pitch-repeat_annotated-phrase_F_96bpm_v2.mid",
  summary: { note_count: 15, duration_beats: 9, tempo_bpm: 96, division: 480 },
  notes: METER_SCORE_NOTES,
  time_signatures: [
    { start_beat: 0, numerator: 2, denominator: 4 },
    { start_beat: 2, numerator: 3, denominator: 4 },
    { start_beat: 5, numerator: 2, denominator: 4 }
  ]
};

/* ────────────────────────────────────────────────────────────────────────────
 * 场景 4（492 SCORE-PICKUP-WEB-1）：带弱起的谱面卡只读显示。
 * 复用场景 1 的 tutor 控件旅程面（开场/装载/谱面开关），只换材料与
 * material_score 回执：mock 返回带 pickup_beats: 0.5 与单项 3/4 time_signatures
 * 的 24 音谱（弱起 0.5 拍 + 3/4，内容到 12 拍——492 卡面锚点形状；线格式与 491
 * MATERIAL-PICKUP-GO-1 的响应约定一字不差）。场景 1 的脚本数据与回执形状零改动
 * （仅 scenario="tutor-score-pickup" 启用）。
 * ──────────────────────────────────────────────────────────────────────────── */

export const PICKUP_MATERIAL_TITLE = "弱起主题";

/** 24 音（beats 域）：弱起 1 个 0.5 拍音符 + 其后 0.5 拍步进连续覆盖到 12 拍。 */
const PICKUP_SCORE_NOTES = Array.from({ length: 24 }, (_, index) => ({
  pitch: 60 + (index % 5),
  start: index * 0.5,
  length: 0.5,
  velocity: 96
}));

const PICKUP_MATERIALS = [
  {
    kind: "midi_clip",
    title: PICKUP_MATERIAL_TITLE,
    path: "D:/e2e-mock/materials/pickup-theme.mid",
    note_count: 24,
    duration_beats: 12,
    tempo_bpm: 96,
    loaded: false,
    loading: false
  }
];

const PICKUP_START_RESPONSE = {
  status: "ok",
  conversation_id: TUTOR_CONVERSATION_ID,
  experiment_id: "exp-e2e-pickup-1",
  schema_version: "vit.tutor_sim.v1",
  project_path: MOCK_PROJECT_PATH,
  step_index: 1,
  step_total: 3,
  step_id: "s1",
  reply: "欢迎来到导师实验。第一步：这段主题有几个小节？（数字作答）",
  workflow_data: {
    step_index: 1,
    step_total: 3,
    completed: false,
    brief: "教学简报：先听主题（注意弱起），再数小节，最后装载材料查看谱面。",
    materials: PICKUP_MATERIALS
  }
};

const PICKUP_MATERIAL_SCORE_RESPONSE = {
  status: "ok",
  title: PICKUP_MATERIAL_TITLE,
  kind: "midi_clip",
  path: "D:/e2e-mock/materials/pickup-theme.mid",
  summary: { note_count: 24, duration_beats: 12, tempo_bpm: 96, division: 480 },
  notes: PICKUP_SCORE_NOTES,
  time_signatures: [{ start_beat: 0, numerator: 3, denominator: 4 }],
  pickup_beats: 0.5
};

/* ────────────────────────────────────────────────────────────────────────────
 * 场景 5（518 LESSON-AUDITION-WIDGET-1）：材料试听控件旅程脚本面（mock 端点形状）。
 * 形状权威 = 510 MaterialAuditionService 回执面（coord/runs/
 * KERNEL-MATERIAL-AUDITION-1/PROGRESS.md §实现记录）：ok 面
 * {status,command,message,session:{session_id,command_face,status,material_id,
 * source_ref,playback_range{requested/effective/file_duration/clipped},
 * audition_preview_plane,output_channel,duration_seconds,interrupted_session_id?}}；
 * error 面 {status,command,code,message}（510 原因码直通）。
 * 端点：POST /agent/lesson/audition/{play,stop,status}_material（518 只读桥面）。
 * 行为脚本：broken.wav → candidate_audio_unreadable（fail-honest 直显旅程）；
 * good wav → playback_range 越界裁剪披露（requested 0–99 → effective 0.5–2.5）；
 * 同会话 status 前两次 playing、其后 stopped（内核缓冲播尽自动停模拟）；
 * 全局第二次 play_material 披露 interrupted_session_id（最后激活者赢披露面）。
 * 场景 1–4 脚本数据与回执形状零改动（仅 scenario="material-audition" 启用）。
 * ──────────────────────────────────────────────────────────────────────────── */

export const MATERIAL_AUDITION_GOOD_PATH = "D:/e2e-mock/materials/theme.wav";
export const MATERIAL_AUDITION_BROKEN_PATH = "D:/e2e-mock/materials/broken.wav";
export const MATERIAL_AUDITION_PREEMPTED_SESSION = "material-audition-preempted-1";

const MATERIAL_AUDITION_RANGE = {
  requested_start_seconds: 0,
  requested_duration_seconds: 99,
  effective_start_seconds: 0.5,
  effective_duration_seconds: 2,
  file_duration_seconds: 2.5,
  clipped: true
};

function materialAuditionSession(sessionID, status, interruptedSessionID) {
  const session = {
    session_id: sessionID,
    command_face: "material",
    status,
    material_id: "theme",
    source_ref: MATERIAL_AUDITION_GOOD_PATH,
    playback_range: { ...MATERIAL_AUDITION_RANGE },
    audition_preview_plane: {
      plane: "audition_preview",
      session_id: sessionID,
      status,
      audio_source_prepared: true,
      audio_source_active: true,
      audio_position_seconds: 0,
      audio_is_playing: status === "playing"
    },
    output_channel: { plane: "audition_preview_plane", exclusive: true, active_session_id: sessionID },
    preview_ref: "e2e-mock-preview-ref",
    preview_revision: "preview-e2e-1",
    sample_rate: 44100,
    channel_count: 1,
    duration_seconds: 2
  };
  if (interruptedSessionID) session.interrupted_session_id = interruptedSessionID;
  return session;
}

/* ────────────────────────────────────────────────────────────────────────────
 * 场景 2（E2E-WEBUI-SCENARIO-2-PROJECT-JOURNEY，池序 446）：工程面/对话流旅程脚本面。
 * 旅程：启动台 recents 磁带卡点击 → launcher_directive（宿主桥真实链；宿主侧假体由
 * 驱动侧 Playwright addInitScript 注入，本文件不改产品代码、只补 agent HTTP 脚本面）
 * → 工程态对话流（用户消息+assistant 回复+加载中间态）→ tutor 控件挂载 → 返回启动台。
 * 场景 1 的脚本数据与回执形状零改动（tutor 路径逐字节同面）；场景 2 增量路由仅在
 * scenario="project-journey" 时启用。
 * ──────────────────────────────────────────────────────────────────────────── */

export const JOURNEY_PROJECT_PATH = "D:/e2e-mock/journey-demo.vitproj";
export const JOURNEY_PROJECT_NAME = "旅程演示工程";
export const JOURNEY_USER_MESSAGE = "移高一度";

/** 场景 2 ui/state：工程已打开（project_name 显式名=KERNEL-NEWPROJ-NAME-1 面）。 */
const JOURNEY_UI_STATE = {
  status: "ok",
  project: { project_path: JOURNEY_PROJECT_PATH, project_name: JOURNEY_PROJECT_NAME, name: "journey-demo.vitproj" },
  transport: { status: "ok" },
  tracks: [{ id: "trk-1", name: "Track 1" }],
  selected_track: null,
  selected_plugin: null,
  plugin_rack: null,
  ui_context: null,
  goal: null,
  agent_plan: null,
  artifacts: [],
  project_history: null,
  authority_mode: "supervised",
  checkout_blocked: false,
  capabilities: null,
  macro_controls: []
};

/** GET /agent/launcher/greeting（确定性模板面，零 LLM）。 */
const JOURNEY_GREETING = {
  status: "ok",
  launcher: true,
  reply: "欢迎回来。下方磁带卡是最近工程，点击即可打开；也可以直接告诉我下一步。",
  recent_count: 1,
  recent_project: { name: JOURNEY_PROJECT_NAME, file_path: JOURNEY_PROJECT_PATH }
};

/** GET /agent/launcher/recent-projects（recents 磁带卡数据面；exists=true 可点）。 */
const JOURNEY_RECENT_PROJECTS = {
  status: "ok",
  kernel_unavailable: false,
  project_result_cards: [
    {
      id: "card-journey-1",
      kind: "project",
      name: JOURNEY_PROJECT_NAME,
      file_path: JOURNEY_PROJECT_PATH,
      exists: true
    }
  ]
};

/** 场景 2 步骤回复表：按 composer 提交文本寻址（内容寻址，与场景 1 同策略）。
 * 命中后延迟回执（JOURNEY_CHAT_DELAY_MS）→ 驱动侧可断言 replying 加载中间态。 */
export const JOURNEY_CHAT_DELAY_MS = 700;
const JOURNEY_CHAT_REPLIES = {
  [JOURNEY_USER_MESSAGE]: {
    reply: "很好！第二步：请用一个词描述这段主题的发展手法（提示：每隔两小节整体移高）。",
    workflow_data: { step_index: 2, step_total: 3, completed: false, answer_kind: "text" }
  }
};

/* ────────────────────────────────────────────────────────────────────────────
 * 525 BEATPAD-KERNEL-METRONOME-1：mock 工程音乐态（可变脚本面）。
 * time_signatures 为内核 485 披露的 bar 域表（{start_bar,numerator,denominator,
 * on_bar_line}，start_bar 从 1 起）；generation>=1 时返回变化点表（「2/4 → 3/4@5」
 * 卡面示例形状）。
 * ──────────────────────────────────────────────────────────────────────────── */

const SINGLE_TIME_SIGNATURES = [
  { start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true }
];

const MULTI_TIME_SIGNATURES = [
  { start_bar: 1, numerator: 2, denominator: 4, on_bar_line: true },
  { start_bar: 5, numerator: 3, denominator: 4, on_bar_line: true }
];

function readBody(request) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    request.on("data", (chunk) => chunks.push(chunk));
    request.on("end", () => resolve(Buffer.concat(chunks).toString("utf8")));
    request.on("error", reject);
  });
}

function sendJSON(response, statusCode, payload) {
  const body = JSON.stringify(payload);
  response.writeHead(statusCode, {
    "Content-Type": "application/json; charset=utf-8",
    "Content-Length": Buffer.byteLength(body)
  });
  response.end(body);
}

export function startMockAgentServer({
  port = 7878,
  host = "127.0.0.1",
  log = () => {},
  // "tutor"（场景 1，缺省=445 面零变化）| "project-journey"（场景 2）|
  // "tutor-score-meter"（486 场景 3）| "tutor-score-pickup"（492 场景 4）|
  // "material-audition"（518 场景 5）| "lesson-journey"（520 课程面板旅程；
  // 530 起 lesson-journey 同启 /agent/lesson/audition/* 路由——teach 材料卡
  // 可听腿 mock；520 既有旅程脚本面零改动）|
  // "lesson-conversation"（534-D6A 会话面）|
  // "lesson-conversation-practice"（534-D6B1 practice 当前步 fallback 嵌入面）|
  // "lesson-conversation-final"（534-D6B S1 成曲两版入流旅程）|
  // "lesson-conversation-closing"（534-D6B S2 收局入流旅程）|
  // "lesson-conversation-focus"（595 D6B-S6：焦点稳定性探针——practice 种子 +
  // 每次 /agent/lesson/state 轮询追加一条 e2e 心跳事件，令 3s 面板同步在 DOM
  // 上可观察；reset chapter="focus-chat" 可切到缺省会话 roster 供输入框腿）|
  // "lesson-audition-return"（606 S3a：practice 种子 + /agent/legame/audition/* 返听
  // 路由；POST /__e2e/audition/no_clip 切「答题轨无片段」态，供按钮禁用断言）
  scenario = "tutor",
  // FIX-PRACTICE-UISTATE-1：/agent/ui/state 可编程闸（缺省 false = 既有场景零变化）。
  // 仅新 e2e（ui-state-practice.e2e.mjs）显式开启；POST /__e2e/ui_state/mode 设
  // mode/delayMs/failures——用于复现「竞态未就绪/5xx/目录缺答题轨」三态。
  uiStateControl = false
} = {}) {
  const journey = scenario === "project-journey";
  const lessonJourney = scenario === "lesson-journey";
  // 534-D6A：乐局对话化场景（课程内容在对话流；state.events 时间轴权威）。
  // 534-D6B1：practice 当前步的 fallback 嵌入场景（同会话面 mock，种入 practice 步）。
  // 534-D6B S1：final 当前步的成曲两版入流场景（种入 final 步 + versions 面）。
  // 534-D6B S2：closing 当前步的收局入流场景（种入收局步 + 首次 close 注入失败）。
  // 595：focus 探针场景（practice 种子 + 轮询心跳钩子；只由新探针消费）。
  // 606：返听场景（practice 种子 + 返听端点；no_clip 控制态）。
  const lessonConversation = scenario === "lesson-conversation";
  const lessonConversationPractice = scenario === "lesson-conversation-practice";
  const lessonConversationFinal = scenario === "lesson-conversation-final";
  const lessonConversationClosing = scenario === "lesson-conversation-closing";
  const lessonConversationFocus = scenario === "lesson-conversation-focus";
  const lessonAuditionReturn = scenario === "lesson-audition-return";
  const lessonMock = lessonJourney
    ? createLessonMock()
    : lessonConversationPractice
      ? createLessonConversationMock({ startAt: "practice" })
      : lessonConversationFinal
        ? createLessonConversationMock({ startAt: "final" })
        : lessonConversationClosing
          ? createLessonConversationMock({ startAt: "closing" })
          : lessonConversationFocus
            ? createLessonConversationMock({ startAt: "practice", pollHeartbeat: true })
            : lessonAuditionReturn
              ? createLessonConversationMock({ startAt: "practice" })
              : lessonConversation
                ? createLessonConversationMock()
                : null;
  const meterScenario = scenario === "tutor-score-meter";
  const pickupScenario = scenario === "tutor-score-pickup";
  const materialAuditionScenario = scenario === "material-audition";
  // 530：lesson-journey 场景同启材料试听路由（teach 相位材料卡可听腿 mock）。
  // 路由脚本面共用 518 形状（good wav 播放/停止/轮询、broken fail-honest 直显）。
  // 534-D6A 会话面场景的 audition 由 lessonMock 自身脚本面承接（同形状），
  // 不启用本段路由，避免改变既有场景判定。
  const auditionRoutesEnabled = materialAuditionScenario || lessonJourney;
  const uiState =
    // 553：场景自带 ui/state 种子缝（lessonMock.uiState() 返回 truthy 即采用；
    // 缺省场景无此缝 → 既有选择链零变化）。答题轨片段种子见 lessonMockScript.mjs。
    lessonMock && typeof lessonMock.uiState === "function" && lessonMock.uiState()
      ? lessonMock.uiState()
      : lessonJourney || lessonConversation || lessonConversationPractice || lessonConversationFinal || lessonConversationClosing || lessonConversationFocus || lessonAuditionReturn
        ? LESSON_UI_STATE
        : journey
          ? JOURNEY_UI_STATE
          : UI_STATE;
  const chatReplies = lessonConversation || lessonConversationPractice || lessonConversationFinal || lessonConversationClosing || lessonConversationFocus || lessonAuditionReturn ? LESSON_CONVERSATION_CHAT_REPLIES : journey ? JOURNEY_CHAT_REPLIES : STEP_REPLIES;
  const startResponse = lessonConversation || lessonConversationPractice || lessonConversationFinal || lessonConversationClosing || lessonConversationFocus || lessonAuditionReturn
    ? LESSON_CONVERSATION_TUTOR_UNAVAILABLE
    : pickupScenario
      ? PICKUP_START_RESPONSE
      : meterScenario
        ? METER_START_RESPONSE
        : START_RESPONSE;
  const materialScoreResponse = pickupScenario
    ? PICKUP_MATERIAL_SCORE_RESPONSE
    : meterScenario
      ? METER_MATERIAL_SCORE_RESPONSE
      : MATERIAL_SCORE_RESPONSE;
  const materialTitle = pickupScenario ? PICKUP_MATERIAL_TITLE : meterScenario ? METER_MATERIAL_TITLE : MATERIAL_TITLE;
  // 场景 5 脚本态：材料会话表（status 轮询计数 → 自动停）+ 全局 play 计数（接管披露）。
  const materialSessionPolls = new Map();
  let materialPlayCount = 0;
  // 525 通用脚本态：mock 工程音乐态（get_project_state 读 / set_click 写）。
  const mockMusicState = { clickEnabled: false, generation: 0 };
  // 606 S3a 返听脚本态：playing=返听播放中；noClip=答题轨无片段（按钮禁用腿）。
  const auditionReturnState = { playing: false, noClip: false, answerCount: 0, stopCount: 0 };
  const state = {
    server: null,
    requests: [], // 证据面：{ method, path, status }——驱动侧落盘 run 工件
    invokeBodies: [], // 525 证据面：解析后的 /agent/invoke 请求体 {tool,args}
    unknownPaths: [],
    // FIX-PRACTICE-UISTATE-1：ui/state 逐次取证面（mode/status/耗时）——红/绿跑都落盘。
    uiStateGate: { mode: "ok", delayMs: 0, remainingFailures: 0 },
    uiStateRequests: []
  };

  const server = createServer(async (request, response) => {
    const url = new URL(request.url ?? "/", `http://${host}:${port}`);
    const route = `${request.method} ${url.pathname}`;
    let status = 200;
    try {
      if (uiStateControl && request.method === "POST" && url.pathname === "/__e2e/ui_state/mode") {
        // FIX-PRACTICE-UISTATE-1：驱动侧逐腿设置闸门（每次页面加载前调用）。
        // mode: "ok" 正常 | "delay" 延迟 delayMs 后 200 | "fail" 前 failures 次 5xx
        // （failures<0 = 永不成功）| "no_answer_track" 200 但轨道表剔除全部「答题*」
        // （复现 A1 预置前抓到的陈旧 ui/state 快照）。
        const body = await readBody(request);
        let parsed = {};
        try {
          parsed = JSON.parse(body || "{}");
        } catch {
          parsed = {};
        }
        const mode = ["ok", "delay", "fail", "no_answer_track"].includes(parsed?.mode) ? parsed.mode : "ok";
        state.uiStateGate = {
          mode,
          delayMs: Number.isFinite(parsed?.delayMs) && parsed.delayMs > 0 ? Math.min(parsed.delayMs, 30_000) : 0,
          remainingFailures: Number.isFinite(parsed?.failures) ? parsed.failures : 0
        };
        log(`[mock] ui/state gate -> ${JSON.stringify(state.uiStateGate)}`);
        sendJSON(response, 200, { ok: true, ...state.uiStateGate });
      } else if (request.method === "GET" && url.pathname === "/agent/ui/state") {
        // FIX-PRACTICE-UISTATE-1：可编程闸（缺省 uiStateControl=false 时行为与旧版逐字一致）。
        const gate = uiStateControl ? state.uiStateGate : { mode: "ok", delayMs: 0, remainingFailures: 0 };
        const startedAt = Date.now();
        if (gate.mode === "delay" && gate.delayMs > 0) {
          await new Promise((done) => setTimeout(done, gate.delayMs));
        }
        let gateStatus = 200;
        if (gate.mode === "fail") {
          const failing = gate.remainingFailures !== 0;
          if (gate.remainingFailures > 0) gate.remainingFailures -= 1;
          if (failing) gateStatus = 503;
        }
        if (gateStatus !== 200) {
          // 5xx 失败腿：错误体只给状态行（前端不得把它当 uiState 用）。
          sendJSON(response, gateStatus, { status: "error", error: "e2e mock: ui/state unavailable" });
        } else {
          const payload =
            gate.mode === "no_answer_track"
              ? { ...uiState, tracks: (uiState.tracks ?? []).filter((row) => !String(row.name ?? row.track_name ?? "").startsWith("答题")) }
              : lessonAuditionReturn && auditionReturnState.noClip
                ? LESSON_UI_STATE
                : uiState;
          sendJSON(response, 200, payload);
        }
        state.uiStateRequests.push({ mode: gate.mode, status: gateStatus, ms: Date.now() - startedAt });
      } else if (request.method === "POST" && url.pathname === "/agent/tutor/start") {
        await readBody(request);
        sendJSON(response, 200, startResponse);
      } else if (request.method === "POST" && url.pathname === "/agent/chat") {
        const body = await readBody(request);
        let message = "";
        try {
          const parsed = JSON.parse(body);
          message = typeof parsed?.message === "string" ? parsed.message.trim() : "";
        } catch {
          // 非 JSON 载荷按未知输入处理（脚本面不推进）。
        }
        // 537：lesson 场景先经画像拦截面（lessonMock.chatReply 内部未拦截时回落
        // 场景脚本表）；其余场景保持 chatReplies 逐字匹配，行为零变化。
        const scripted = lessonMock && typeof lessonMock.chatReply === "function" ? lessonMock.chatReply(message) : chatReplies[message];
        if (scripted) {
          // 场景 2：延迟回执——驱动侧断言 replying 加载中间态（产品语义不变，
          // 只是网络慢一点；场景 1 缺省 0ms 面不变）。
          if (journey && JOURNEY_CHAT_DELAY_MS > 0) {
            await new Promise((done) => setTimeout(done, JOURNEY_CHAT_DELAY_MS));
          }
          sendJSON(response, 200, {
            status: "ok",
            conversation_id: TUTOR_CONVERSATION_ID,
            reply: scripted.reply,
            workflow: scripted.workflow ?? "tutor_sim",
            workflow_data: scripted.workflow_data ?? null
          });
        } else {
          // 未脚本化输入：诚实显形（不推进、不伪装步骤回执），驱动侧会记证据。
          status = 200;
          sendJSON(response, 200, {
            status: "ok",
            conversation_id: TUTOR_CONVERSATION_ID,
            reply: "E2E-MOCK-UNKNOWN-INPUT（装置未脚本化该输入，步骤不推进）"
          });
        }
      } else if (request.method === "POST" && url.pathname === "/agent/tutor/load_material") {
        await readBody(request);
        sendJSON(response, 200, LOAD_MATERIAL_RESPONSE);
      } else if (request.method === "GET" && url.pathname === "/agent/tutor/material_score") {
        const title = url.searchParams.get("title") ?? "";
        if (title !== materialTitle) {
          status = 404;
          sendJSON(response, 404, { status: "error", reason: "material_not_found" });
        } else {
          sendJSON(response, 200, materialScoreResponse);
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/play_ref") {
        // 608 S4：课程材料试听切 DAW runtime 的脚本面（请求 {session_id, ref}；
        // 回执沿用 518 线形状 + source_kind/audition_node_mode 披露位；不再消费
        // audio_file_path——课程 UI 不再走 wav 材料面）。broken ref → 510 原因码直通。
        const body = await readBody(request);
        let sessionID = "";
        let ref = "";
        let requestedStart = 0;
        let requestedDuration = 99;
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
          ref = typeof parsed?.ref === "string" ? parsed.ref : "";
          if (Number.isFinite(parsed?.start_seconds)) requestedStart = parsed.start_seconds;
          if (Number.isFinite(parsed?.duration_seconds)) requestedDuration = parsed.duration_seconds;
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "" || ref === "") {
          status = 400;
          sendJSON(response, 400, { status: "error", command: "audition.play_ref", code: "validation_error", message: "session_id and ref are required" });
        } else if (ref === "broken") {
          // fail-honest：源不可解码原因码直通（课程材料试听失败面）。
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.play_ref", code: "candidate_audio_unreadable", message: "e2e mock: could not decode material wav" });
        } else {
          materialPlayCount += 1;
          const interrupted = materialPlayCount > 1 ? MATERIAL_AUDITION_PREEMPTED_SESSION : "";
          materialSessionPolls.set(sessionID, 0);
          const session = materialAuditionSession(sessionID, "playing", interrupted);
          session.ref = ref;
          session.source_kind = "midi";
          session.playback_range = { ...MATERIAL_AUDITION_RANGE, requested_start_seconds: requestedStart, requested_duration_seconds: requestedDuration };
          session.audition_preview_plane = { ...session.audition_preview_plane, audition_node_mode: "daw_track" };
          session.produces_audio_asset = false;
          sendJSON(response, 200, { status: "ok", command: "audition.play_ref", message: "material audition updated", session });
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/stop_ref") {
        const body = await readBody(request);
        let sessionID = "";
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "") {
          status = 400;
          sendJSON(response, 400, { status: "error", command: "audition.stop_ref", code: "validation_error", message: "session_id is required" });
        } else if (!materialSessionPolls.has(sessionID)) {
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.stop_ref", code: "session_not_found", message: "No material audition session with this session_id" });
        } else {
          sendJSON(response, 200, { status: "ok", command: "audition.stop_ref", message: "material audition stopped", session: materialAuditionSession(sessionID, "stopped", "") });
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/status_ref") {
        const body = await readBody(request);
        let sessionID = "";
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "" || !materialSessionPolls.has(sessionID)) {
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.status_ref", code: "session_not_found", message: "No material audition session with this session_id" });
        } else {
          const playingPollLimit = materialAuditionScenario ? 2 : 8;
          const polls = materialSessionPolls.get(sessionID) + 1;
          materialSessionPolls.set(sessionID, polls);
          const materialStatus = polls <= playingPollLimit ? "playing" : "stopped";
          sendJSON(response, 200, { status: "ok", command: "audition.status_ref", message: "material audition updated", session: materialAuditionSession(sessionID, materialStatus, "") });
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/play_material") {
        // 518 场景 5：材料试听 play_material 脚本面（510 回执形状，见场景 5 头注）。
        const body = await readBody(request);
        let sessionID = "";
        let audioFilePath = "";
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
          audioFilePath = typeof parsed?.audio_file_path === "string" ? parsed.audio_file_path : "";
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "" || audioFilePath === "") {
          status = 400;
          sendJSON(response, 400, { status: "error", command: "audition.play_material", code: "validation_error", message: "session_id and audio_file_path are required" });
        } else if (audioFilePath === MATERIAL_AUDITION_BROKEN_PATH) {
          // fail-honest：510 原因码直通（坏文件按 kernel 面原样 409）。
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.play_material", code: "candidate_audio_unreadable", message: "e2e mock: could not decode material wav" });
        } else {
          materialPlayCount += 1;
          const interrupted = materialPlayCount > 1 ? MATERIAL_AUDITION_PREEMPTED_SESSION : "";
          materialSessionPolls.set(sessionID, 0);
          sendJSON(response, 200, {
            status: "ok",
            command: "audition.play_material",
            message: "material audition updated",
            session: materialAuditionSession(sessionID, "playing", interrupted)
          });
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/stop_material") {
        const body = await readBody(request);
        let sessionID = "";
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "") {
          status = 400;
          sendJSON(response, 400, { status: "error", command: "audition.stop_material", code: "validation_error", message: "session_id is required" });
        } else if (!materialSessionPolls.has(sessionID)) {
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.stop_material", code: "session_not_found", message: "No material audition session with this session_id" });
        } else {
          sendJSON(response, 200, {
            status: "ok",
            command: "audition.stop_material",
            message: "material audition stopped",
            session: materialAuditionSession(sessionID, "stopped", "")
          });
        }
      } else if (auditionRoutesEnabled && request.method === "POST" && url.pathname === "/agent/lesson/audition/status_material") {
        const body = await readBody(request);
        let sessionID = "";
        try {
          const parsed = JSON.parse(body);
          sessionID = typeof parsed?.session_id === "string" ? parsed.session_id : "";
        } catch {
          // 非 JSON 载荷按校验失败处理。
        }
        if (sessionID === "" || !materialSessionPolls.has(sessionID)) {
          status = 409;
          sendJSON(response, 409, { status: "error", command: "audition.status_material", code: "session_not_found", message: "No material audition session with this session_id" });
        } else {
          // 自动停模拟：status 前两次 playing（缓冲在响），其后 stopped（播尽）。
          // 530：lesson-journey 场景放宽到 8 次（4s）——旅程断言「播放中→显式
          // 停止」窗口需要，518 场景收敛语义零改动。
          const playingPollLimit = materialAuditionScenario ? 2 : 8;
          const polls = materialSessionPolls.get(sessionID) + 1;
          materialSessionPolls.set(sessionID, polls);
          const materialStatus = polls <= playingPollLimit ? "playing" : "stopped";
          sendJSON(response, 200, {
            status: "ok",
            command: "audition.status_material",
            message: "material audition updated",
            session: materialAuditionSession(sessionID, materialStatus, "")
          });
        }
      } else if (request.method === "POST" && url.pathname === "/agent/invoke") {
        // SIM-WIDGET-MOUNT-1（471）：BeatPad「应用速度」→ set_tempo 脚本面。
        // 内核 handleSetTempo 语义：bpm>0 数值校验，回执回显 bpm（webui 侧做
        // 回读核对，容差 0.01——mock 按内核行为原样回显请求 bpm）。
        // 525 通用段：get_project_state（只读刷新）/ set_click（内核
        // handleSetClick 同语义面），见文件头注。
        const body = await readBody(request);
        let parsed = null;
        try {
          parsed = JSON.parse(body);
        } catch {
          parsed = null;
        }
        const tool = typeof parsed?.tool === "string" ? parsed.tool : "";
        state.invokeBodies.push({ tool, args: parsed?.args ?? null });
        if (tool === "set_tempo") {
          const bpm = Number(parsed?.args?.bpm);
          if (Number.isFinite(bpm) && bpm > 0) {
            sendJSON(response, 200, {
              status: "ok",
              tool: "set_tempo",
              result: { status: "ok", message: `Tempo set to ${bpm} BPM`, bpm }
            });
          } else {
            // 非法 bpm：诚实报错（不伪造回执形状）。
            status = 400;
            sendJSON(response, 400, { status: "error", error: `e2e mock: invoke tool not scripted (${tool})` });
          }
        } else if (tool === "get_project_state") {
          const timeSignatures =
            mockMusicState.generation >= 1 ? MULTI_TIME_SIGNATURES : SINGLE_TIME_SIGNATURES;
          sendJSON(response, 200, {
            status: "ok",
            tool: "get_project_state",
            result: {
              status: "ok",
              project_path: MOCK_PROJECT_PATH,
              music_context: {
                tempo_bpm: 96,
                time_signature: `${timeSignatures[0].numerator}/${timeSignatures[0].denominator}`,
                time_sig_setting_count: timeSignatures.length,
                time_signatures: timeSignatures,
                click_track_enabled: mockMusicState.clickEnabled
              }
            }
          });
        } else if (tool === "set_click") {
          const enabled = parsed?.args?.enabled;
          if (typeof enabled !== "boolean") {
            // 内核 handleSetClick fail-closed 同语义面：enabled 必须 boolean。
            status = 400;
            sendJSON(response, 400, { status: "error", error: "e2e mock: set_click requires a boolean enabled field" });
          } else {
            mockMusicState.clickEnabled = enabled;
            // 脚本面：开关动作同时递增拍号 generation——模拟「工具面并发改拍号」，
            // 供「拍号显示随 mock music_context 变」断言（非产品语义）。
            mockMusicState.generation += 1;
            sendJSON(response, 200, {
              status: "ok",
              tool: "set_click",
              result: {
                status: "ok",
                message: enabled ? "Click track enabled" : "Click track disabled",
                is_playing: false,
                click_track_enabled: mockMusicState.clickEnabled
              }
            });
          }
        } else if (lessonMock && typeof lessonMock.invokeTool === "function") {
          // 553：谱面桥路由缝——lessonMock.invokeTool 脚本化的 tool（答题轨
          // analyze_midi_transformations / get_midi_clip_notes / get_midi_clip_data /
          // apply_midi_note_patch）原样回执；未脚本化仍诚实 400（不伪造形状）。
          // 缺省场景无此缝 → 既有固定 tool 表行为零变化。
          const scriptedInvoke = lessonMock.invokeTool(tool, parsed?.args ?? {});
          if (scriptedInvoke) {
            sendJSON(response, 200, { status: "ok", tool, result: scriptedInvoke });
          } else {
            status = 400;
            sendJSON(response, 400, { status: "error", error: `e2e mock: invoke tool not scripted (${tool})` });
          }
        } else {
          // 脚本外 tool：诚实报错（不伪造回执形状）。
          status = 400;
          sendJSON(response, 400, { status: "error", error: `e2e mock: invoke tool not scripted (${tool || "unknown"})` });
        }
      } else if (request.method === "GET" && (url.pathname === "/health" || url.pathname === "/agent/health")) {
        sendJSON(response, 200, { status: "ok" });
      } else if (journey && request.method === "GET" && url.pathname === "/agent/launcher/greeting") {
        sendJSON(response, 200, JOURNEY_GREETING);
      } else if (journey && request.method === "GET" && url.pathname === "/agent/launcher/recent-projects") {
        sendJSON(response, 200, JOURNEY_RECENT_PROJECTS);
      } else if (lessonAuditionReturn && request.method === "POST" && url.pathname === "/__e2e/audition/no_clip") {
        // 606 控制腿：切「答题轨无片段」态（按钮禁用+说明断言；不伪造别的形状）。
        const controlBody = JSON.parse((await readBody(request)) || "{}");
        auditionReturnState.noClip = controlBody?.noClip !== false;
        sendJSON(response, 200, { status: "ok", no_clip: auditionReturnState.noClip });
      } else if (lessonAuditionReturn && request.method === "GET" && url.pathname === "/agent/lesson/answer_clip") {
        const stepID = url.searchParams.get("step_id") || "s13_form_free_curve";
        if (auditionReturnState.noClip) {
          sendJSON(response, 200, {
            ok: true, step_id: stepID, answer_track: "答题一", window: [0, 8],
            found: false, reason: "no_midi_clip_matching_window"
          });
        } else {
          sendJSON(response, 200, {
            ok: true, step_id: stepID, answer_track: "答题一", window: [0, 8],
            found: true, clip_id: "clip-answer-1", track_id: "trk-answer-1",
            start_beats: 0, length_beats: 8
          });
        }
      } else if (lessonAuditionReturn && request.method === "POST" && url.pathname === "/agent/legame/audition/answer") {
        await readBody(request);
        if (auditionReturnState.noClip) {
          status = 409;
          sendJSON(response, 409, {
            ok: false,
            error: {
              code: "answer_clip_not_found",
              message: "这一步还没有写入内容——先在谱面上写一个片段，再回来听自己写的。"
            }
          });
        } else {
          auditionReturnState.playing = true;
          auditionReturnState.answerCount += 1;
          sendJSON(response, 200, {
            ok: true, step_id: "s13_form_free_curve", answer_track: "答题一",
            track_id: "trk-answer-1", clip_id: "clip-answer-1", plugin_id: "plugin-e2e-surge",
            instrument_mode: "direct_identifier", window_beats: [0, 8], window_seconds: [0, 6],
            tempo_bpm: 80, params_verified: 10, is_playing: true, position_seconds: 0,
            commands: ["transport_set_loop", "seek", "play"], produces_audio_asset: false
          });
        }
      } else if (lessonAuditionReturn && request.method === "POST" && url.pathname === "/agent/legame/audition/stop") {
        await readBody(request);
        auditionReturnState.playing = false;
        auditionReturnState.stopCount += 1;
        sendJSON(response, 200, { ok: true, is_playing: false, commands: ["stop", "transport_clear_loop"] });
      } else if (lessonAuditionReturn && request.method === "POST" && url.pathname === "/agent/legame/audition/status") {
        await readBody(request);
        sendJSON(response, 200, {
          ok: true, active: auditionReturnState.playing || auditionReturnState.answerCount > 0,
          is_playing: auditionReturnState.playing, step_id: "s13_form_free_curve",
          clip_id: "clip-answer-1", track_id: "trk-answer-1", params_verified: 10,
          produces_audio_asset: false
        });
      } else if (lessonAuditionReturn && request.method === "POST" && url.pathname === "/agent/legame/audition/switch_fx") {
        await readBody(request);
        auditionReturnState.playing = true;
        sendJSON(response, 200, {
          ok: true, removed_plugin_id: "", new_plugin_id: "plugin-e2e-pro-r",
          degraded: true,
          degraded_reason: "e2e mock：rack 内节点删除未证——停播换 FX 再播（旧 FX 保留）",
          is_playing: true,
          commands: ["stop", "transport_clear_loop", "rack_add_node", "transport_set_loop", "seek", "play"],
          produces_audio_asset: false
        });
      } else if (lessonMock) {
        // 520 LESSON-PANEL-1（E-1 骨架腿）：/agent/lesson/* + runtime/status +
        // interaction/respond + mock 专用 reset（/__e2e/lesson/reset）。
        let body = {};
        if (request.method === "POST") {
          try {
            body = JSON.parse((await readBody(request)) || "{}");
          } catch {
            body = {};
          }
        }
        const lessonRoute = await lessonMock.handle(request.method, url.pathname, url, body);
        if (lessonRoute.handled) {
          status = lessonRoute.status;
          sendJSON(response, lessonRoute.status, lessonRoute.payload);
        } else if (request.method === "GET" && url.pathname.startsWith("/agent/")) {
          state.unknownPaths.push(route);
          sendJSON(response, 200, {});
        } else {
          status = 404;
          state.unknownPaths.push(route);
          sendJSON(response, 404, { error: "e2e mock: not scripted (lesson)" });
        }
      } else if (request.method === "GET" && url.pathname.startsWith("/agent/")) {
        // 兜底：旅程外偶发只读探测回空对象（webui 侧对多数探测失败本就静默降级）。
        state.unknownPaths.push(route);
        sendJSON(response, 200, {});
      } else {
        status = 404;
        state.unknownPaths.push(route);
        sendJSON(response, 404, { error: "e2e mock: not scripted" });
      }
    } catch (failure) {
      status = 500;
      sendJSON(response, 500, { error: failure instanceof Error ? failure.message : String(failure) });
    }
    state.requests.push({ route, status });
    log(`[mock] ${route} -> ${status}`);
  });

  return new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(port, host, () => {
      state.server = server;
      log(`[mock] agent mock listening on http://${host}:${port}`);
      resolve({
        port,
        state,
        auditionReturn: auditionReturnState,
        close: () =>
          new Promise((done) => {
            server.close(() => done());
          })
      });
    });
  });
}

/* CLI 直跑入口（手动调试；npm run test:e2e 走 run-all.e2e.mjs 聚合两场景）。 */
if (process.argv[1] && import.meta.url === new URL(`file://${process.argv[1].replace(/\\/g, "/")}`).href) {
  const port = Number(process.env.E2E_MOCK_PORT ?? 7878);
  await startMockAgentServer({
    port,
    scenario: process.env.E2E_MOCK_SCENARIO === "project-journey" ? "project-journey" : "tutor",
    log: (line) => console.log(line)
  });
  console.log(`[mock] CLI 模式运行中（Ctrl+C 退出）`);
}
