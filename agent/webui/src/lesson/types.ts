// 520 LESSON-PANEL-1（W-1）：课程面板回执类型镜像。
// 字段名逐字对齐已合入引擎（agent/internal/lessonrun/engine.go 回执形态 +
// chat/server.go 挂线段；契约 coord/runs/LESSON-PANEL-1/CONTRACT.md §0 基线
// 更正表 R1–R7）。本文件只声明形状——判定/进度权威全在服务端，面板零推导。

export type Envelope = {
  ok: boolean;
  error?: { code: string; message: string };
};

export type LessonErrorCode = string; // 闭集见引擎 errors.go；面板按字符串白话映射

export type StepKind =
  | "opening"
  | "knowledge"
  | "listen_only"
  | "practice1_form"
  | "practice2_technique"
  | "practice3_reference"
  | "final_versions"
  | "closing";

export type StepStateName = "pending" | "active" | "done";

export type StepPhase = "teach" | "main" | "equivalent" | "brief" | "rhythm" | "pitch" | "technique" | "versions" | "";

export type StepResultName = "" | "correct" | "passed_after_hint" | "failed" | "passed";

// 556 LESSON-EXERCISE-STATEMENT-1：实践步题面（引擎 StepView.exercise；乐局
// 文档 exercise 块经步配置透传的镜像）。task/criteria 由文档校验保证非空；
// scope/reference 缺席=引擎 omitempty。exercise 键缺席=旧文档/非实践步
// （fail-honest，面板不渲染题面区）。
export type StepExercise = {
  task: string;
  scope?: string;
  reference?: string;
  criteria?: string[];
};

// 586 / 588：参照音符的只读行（引擎 lessonrun.ReferenceNote；来源=D-3 seed
// manifest，与判分同一份音符）：
//   - practice2_technique → exercise2-prototype 原型（音高原样）；
//   - practice3_reference → sanhilipu-first-two-phrases-rhythm 参照节奏
//     （22 音，2/4 第 1–8 小节；pitch 呈现统一 60=C4 同音占位）。
// 字段名逐字对齐引擎 JSON。
export type ReferenceNote = {
  start_beats: number;
  duration_beats: number;
  pitch: number;
};

// 引擎 StepView（engine.go:269）。
export type StepView = {
  step_id: string;
  kind: StepKind;
  title?: string;
  state: StepStateName;
  phase?: StepPhase;
  result?: StepResultName;
  attempt: number;
  click_enabled: boolean;
  exercise?: StepExercise;
  // 560 PRACTICE-WINDOW-CLIP-1：实践步判定窗口 [w0, w1]（拍，工程时间轴；
  // 引擎 cs.JudgeWindow，End=0=开区间不披露）。answerTrack 按 [w0,w1) 选片段。
  answer_window?: number[];
  // 566 EDITOR-GENERIC-PALETTE-1 A：实践步作答约束（乐局文档 answer 块经引擎
  // 步配置透传）。answer_grid 是落点网格（eighth/sixteenth）；answer_durations
  // 是允许时值符号名清单（缺省=该网格下全部可用时值）。两键缺席=旧文档/
  // 未声明 → 编辑器缺省十六分网格+全时值面板（判分同源缺省十六分）。
  answer_grid?: string;
  answer_durations?: string[];
  // 588 / 593：参照试听与参照音符的只读披露（引擎 StepView.*）：
  //   - reference_melody_audio_path（593）：实践三「先听《三十里铺》前两句原
  //     旋律」的 wav 绝对路径（引擎固定 ref 经材料音频映射解析）；缺席=无渲染件
  //     /无映射 → 面板如实「试听未就绪（缺少渲染件）」，不出假按钮。
  //   - reference_audio_path（588）：参照节奏 wav 绝对路径（引擎兼容披露；
  //     593 后节奏不是用来听的，面板不再为它渲染试听按钮）。
  //   - reference_key / reference_notes：参照音符表；仅 practice2_technique
  //     （原型）与实践三 practice3_reference（参照节奏）且参照表可解析时出现；
  //     缺席=fail-honest（面板不渲染参照卡，不猜音符）。
  reference_key?: string;
  reference_notes?: ReferenceNote[];
  reference_audio_path?: string;
  reference_melody_audio_path?: string;
  // FEAT-AUDITION-CLICK-TOGGLE-1：本步节拍器是否被设计节点 locks（含 metronome）
  // 锁定；true=试听卡开关禁用、显示「本步固定」，运行期不得发 set_click 切换。
  click_locked?: boolean;
};

// 引擎 SessionSummary（engine.go:296）。
export type SessionSummary = {
  lesson_id: string;
  project_uuid: string;
  current_step_id?: string;
  completed: boolean;
  steps: StepView[];
};

// lessonbank.PayloadMaterial（payload.go）。ref+bars 是 E14 material_score
// 的寻址键；segment_note_count 供呈现核对；audio_file_path 是 530 材料音频
// manifest 解析所得（可选；缺席=试听不可用，面板如实披露，不冒充可听）。
// 592 LESSON-AUDITION-BARS-1 additive：start_seconds/duration_seconds 是引擎
// 按材料读数小节窗 + 目录 demo_bpm 换算的试听区间（秒）；缺席=无法可靠换算
// （fail-honest）→ 控件维持整条播放，不猜区间。
// FIX-AUDITION-CLICK-PER-AUDITION-1 additive：click 是本试听的 effective 节拍器
// 真值（引擎按题目绑定步计算：auditions[].click 缺省继承节点 click_enabled）；
// 缺席=来源未声明 → 面板不显示 chip、请求不携带 click（老载荷兼容）。
export type PayloadMaterial = {
  ref: string;
  bars: [number, number];
  listen_gate: string;
  segment_note_count: number;
  audio_file_path?: string;
  start_seconds?: number;
  duration_seconds?: number;
  click?: boolean;
  // FEAT-AUDITION-CLICK-TOGGLE-1：true=本步节拍器被节点 locks 锁定（开关禁用、
  // 显示「本步固定」）。缺席=旧载荷/无步绑定 → 不显示开关。
  click_locked?: boolean;
};

// 530：E2 teach 相位瘦身载荷（lessonrun.TeachPayload）——只带材料切片，
// 不带题目/选项/答案/点选集合（P5：答案面不得在 teach 相到达客户端）。
// 532 课程线：乐局文档的 teach 讲稿块（要点/正文/谱例/试听/听点/易错/口吻提示）
// 经同一瘦身载荷下发；缺席键不出现（fail-honest）。
export type TeachScoreRef = { ref: string; bars: [number, number] };
// FIX-AUDITION-CLICK-PER-AUDITION-1：click 是装配层算好的 effective 节拍器真值
//（auditions[].click 有值用值，缺省继承节点 click_enabled）；缺席=旧载荷。
// FEAT-AUDITION-CLICK-TOGGLE-1：click_locked=节点 locks 含 metronome（开关禁用）。
export type TeachAudition = TeachScoreRef & {
  listen_for?: string;
  audio_file_path?: string;
  click?: boolean;
  click_locked?: boolean;
};
// LESSON-TEACH-IMAGE-1：讲稿教材页图（文档 teach.images[] 的呈现镜像）。
// file=文档目录内的登记相对路径（端点白名单键）；caption=页图说明（alt/小字）。
export type TeachImage = { file: string; caption?: string };
export type TeachPayload = {
  materials: PayloadMaterial[];
  points?: string[];
  text?: string;
  score?: TeachScoreRef;
  audition?: TeachAudition[];
  images?: TeachImage[];
  listening_focus?: string;
  common_mistakes?: string[];
  check_question?: string;
};

// lessonbank.QuestionPayload（payload.go:26）。answer/click_ordinals 是复算
// 答案——呈现纪律（契约 §8-G2）：不渲染、不进 DOM、不进 data-*。
export type QuestionPayload = {
  question_id: string;
  knowledge_point: string;
  type: string; // choice_listen | choice_listen_pair | choice_score | choice_listen_click | score_click
  prompt: string;
  options: Record<string, string>;
  materials: PayloadMaterial[];
  answer: string;
  click_ordinals: number[];
  hint?: string;
  phrase_only: boolean;
};

// 引擎 PresetReceipt（engine.go:35）。
export type PresetReceipt = {
  tracks_added?: string[];
  tracks_renamed?: string[];
  all_muted?: boolean;
  unmuted_track?: string;
  muted_tracks?: string[];
  meter_applied: boolean;
  meter?: string;
  loop_applied?: boolean;
  loop_region?: [number, number];
  click_enabled: boolean;
  existing_content_untouched: boolean;
};

// lessonbank 高亮体（engine.go:479）：点选题=复算序号集；选择题=整窗 fallback（D1）。
export type HighlightBody = {
  kind: "ordinals" | "window";
  ordinals?: number[];
  materials?: PayloadMaterial[];
};

// 引擎 RecordSnapRef / RecordSoftRef（types.go:123/130）。
export type RecordSnapRef = { snapshot_id: string; seq: number; phase?: string; at?: string };
export type RecordSoftRef = { review_id: string; status: string; student_choice?: string; at?: string };

// 引擎 QuestionRecord（types.go:139）。
export type QuestionRecord = {
  step_id: string;
  kind: StepKind;
  knowledge_point?: string;
  title?: string;
  main_question_id?: string;
  equivalent_question_id?: string;
  last_question_id?: string;
  result?: StepResultName;
  cycle_attempt: number;
  submission_count: number;
  redo_count: number;
  snapshots?: RecordSnapRef[];
  soft_reviews?: RecordSoftRef[];
  preference?: string;
  updated_at?: string;
};

// 引擎 SoftReviewRecord（types.go:165；517 additive pass *bool）。
export type SoftReviewRecord = {
  review_id: string;
  step_id: string;
  phase?: string;
  status: string; // pending | reviewed
  facts?: string[];
  condition_text?: string;
  student_explanation?: string;
  verdict?: string;
  pass?: boolean | null;
  reasons?: string[];
  student_choice?: string;
  at?: string;
};

// 引擎 LessonEvent（types.go:113）。
export type LessonEvent = { seq: number; kind: string; step_id?: string; at?: string; detail?: Record<string, unknown> };

// 引擎 SessionState（types.go:181）——E13 的 state 字段。
export type SessionState = {
  schema_version: string;
  lesson_id: string;
  project_uuid: string;
  conversation_id: string;
  steps: Array<{ step_id: string; kind: StepKind; state: StepStateName; phase?: StepPhase; attempt: number; result?: StepResultName; entered_at?: string }>;
  records: QuestionRecord[];
  soft_reviews?: SoftReviewRecord[];
  events: LessonEvent[];
};

export type RestoreReport = { dropped_unknown_steps: number; dropped_unknown_states: number; kept_unknown_events: number };

// lessonjudge.ConditionReport / StepResult（lessonjudge.go:37-49）。
export type ConditionReport = { id: string; pass: boolean; phrase?: string; fact?: string };
export type StepJudgment = { pass: boolean; conditions: ConditionReport[] };

// 引擎 SnapIndexRow / SnapItem（snapshots.go:35/64）。
export type SnapIndexRow = {
  snapshot_id: string;
  seq: number;
  step_id: string;
  phase?: string;
  at?: string;
  source_track?: string;
  note_count: number;
  content_sha256: string;
  relative_path: string;
};
export type SnapNote = { start: number; duration: number; pitch: number };
export type SnapItem = { schema_version: string; snapshot_id: string; notes: SnapNote[]; meta: { step_id: string; phase?: string; at?: string } };

// 摘要行（summary.go:11）。
export type SummaryRow = {
  step_id: string;
  title?: string;
  kind: StepKind;
  knowledge_point?: string;
  result?: StepResultName;
  submission_count: number;
  snapshot_count: number;
  redo_count: number;
  soft_review_refs?: string[];
  preference?: string;
};
export type LessonSummary = {
  lesson_id: string;
  project_uuid: string;
  completed: boolean;
  exists: boolean;
  rows: SummaryRow[];
  llm_free: boolean;
};

// ---- E1–E13 回执 ----

export type StartReceipt = Envelope & {
  session?: SessionSummary;
  preset?: PresetReceipt;
  resumed: boolean;
};

export type EnterReceipt = Envelope & {
  mode: "work" | "review" | "redo";
  step: StepView;
  preset?: PresetReceipt;
  payload?: QuestionPayload;
  teach?: TeachPayload; // 530：teach 相位瘦身材料载荷（答案面零到达）
  // LESSON-LLM-OPENER-1（C 层 additive）：进入讲解步时 LLM 现场生成的开场白
  // （server.go handleLessonEnterStep 注入；开关 VIT_LESSON_LLM_OPENER 默认关）。
  // 缺席/空=静默回退 teach.text。
  opener?: string;
};

export type AnswerReceipt = Envelope & {
  outcome: "correct" | "hint" | "highlight" | "failed";
  attempt?: number;
  result?: StepResultName;
  hint?: string;
  highlight?: HighlightBody;
  equivalent?: QuestionPayload;
  record?: QuestionRecord;
  next_step?: StepView;
};

export type PracticeReceipt = Envelope & {
  snapshot?: SnapIndexRow;
  judgment?: StepJudgment;
  outcome: "retry" | "phase_advanced" | "node_done";
  soft_review_id?: string;
  record?: QuestionRecord;
  next_step?: StepView;
};

export type HintReceipt = Envelope & { available: boolean; hint?: string; attempt?: number; step_id?: string };
export type EquivalentReceipt = Envelope & { active: boolean; step_id?: string; payload?: QuestionPayload };
export type ContinueReceipt = Envelope & {
  transition?: "phase_advanced" | "node_done" | "soft_review_recorded";
  next_step?: StepView;
  payload?: QuestionPayload;
  review_id?: string;
  student_choice?: string;
};
export type PreferenceReceipt = Envelope & { record?: QuestionRecord; next_step?: StepView };
export type CloseReceipt = Envelope & { lesson_saved: boolean; summary?: LessonSummary };
export type SnapshotsReceipt = Envelope & { exists: boolean; items: SnapIndexRow[] };
export type SnapshotReceipt = Envelope & { row: SnapIndexRow; item: SnapItem };
export type SummaryRequestReceipt = LessonSummary & { ok?: boolean };
export type StateReceipt = Envelope & { exists: boolean; state?: SessionState; restore_report?: RestoreReport };

// ---- E14 material_score（契约 §8-G1；additive 只读）----

export type MaterialScoreNote = { start_beats: number; duration_beats: number; pitch: number };
export type MaterialScoreReceipt = Envelope & {
  ref: string;
  bars: [number, number];
  notes: MaterialScoreNote[]; // 片段音符序（=SegmentNotes 序；ordinal=数组下标+1）
  window_start_beats: number;
  ordinal_base: 1;
  time_signature?: { numerator: number; denominator: number };
  time_signatures?: Array<{ start_beat: number; numerator: number; denominator: number }>;
  pickup_beats?: number;
};

// 客观题作答选择（E3 入参二选一）。
export type GradeSelection = { choice_key?: string; click_ordinals?: number[] };

// ---- S19 成曲单版（YuE2；FIX-S19-YUE2-SINGLE-1）----
//
// 2026-12-05 用户裁定：S19 不再出本地 A/B 两版 MIDI 音色，改为把学员八小节交
// YuE2（genapi yue-local）生成**一条**成曲。旧 A/B 的 versions/version_a/
// version_b 与偏好字段 Go 侧已删除（exec-answer 2026-12-05 契约），本文件同步：
// 单版资产键名 `version`，偏好 UI/事件下线。

// 引擎 VersionTimbre（lessonrun/versions.go；YuE2 单版 kind=yue2_generated）。
export type VersionTimbre = {
  kind: string; // yue2_generated（旧 soft_keys_v1 | transcript 仅历史记录）
  preset_id?: string;
  preset_name?: string;
  transcript_sha256?: string;
};

// 引擎 VersionAsset（versions.go）。state 闭集 ready|missing|failed；
// audio_file_path 是 510 play_material 直用的落盘绝对路径（YuE2 产出的 wav）。
export type VersionAsset = {
  state: "ready" | "missing" | "failed";
  non_silent: boolean;
  duration_seconds?: number;
  sha256?: string;
  audio_file_path?: string;
  rendered_at?: string;
  timbre: VersionTimbre;
  failure?: string;
};

// 引擎 AnswerClipReceipt（562：GET /agent/lesson/answer_clip）。found=true 时
// clip_id/track_id/start_beats/length_beats 在场；found=false 时 reason 必非空
// （fail-honest——调用方落回「新建片段」占位，不猜 clip）。窗口匹配与引擎
// AnswerClip 同口径（有拍长「包含 w0」、无拍长「起点等 w0」）。
export type AnswerClipReceipt = Envelope & {
  step_id: string;
  answer_track: string;
  window: [number, number];
  found: boolean;
  clip_id?: string;
  track_id?: string;
  start_beats?: number;
  length_beats?: number;
  reason?: string;
};

// 引擎 VersionsStatusReceipt（GET /agent/lesson/versions/status）。
// ready = 单版 state==ready ∧ non_silent（服务端权威解禁信号；前端零推导）；
// source_fresh=false = 答题轨已变（可重新生成）；version 缺席 = 尚未生成。
export type VersionsStatusReceipt = Envelope & {
  exists: boolean;
  ready: boolean;
  seq: number;
  fingerprint?: string;
  source_fresh: boolean;
  version?: VersionAsset;
  last_error?: { code: string; message: string; at?: string };
};

// 引擎 VersionsPrepareReceipt（POST /agent/lesson/versions/prepare）。
// **同步**：YuE2 两段生成可能数十秒到数分钟，HTTP 在飞期间 UI 显示「生成中」
// 并可经 POST /agent/lesson/versions/cancel 取消（无 job_id / 无 progress 轮询）。
export type VersionsPrepareReceipt = Envelope & {
  reused: boolean;
  seq: number;
  fingerprint: string;
  source: { track: string; note_count: number; first_note_beat?: number; tempo_bpm: number; fingerprint: string };
  snapshot_crosscheck?: { seq: number; note_count: number; match: boolean };
  version?: VersionAsset;
};

// 引擎 VersionsCancelReceipt（POST /agent/lesson/versions/cancel）。
// cancelled=false = 当前没有在生成（幂等）；在飞的 prepare 终以
// {ok:false,error:{code:"versions_cancelled"}} 收口（UI 按取消态呈现，不算失败）。
export type VersionsCancelReceipt = Envelope & {
  cancelled: boolean;
};

/* ---------------------------------------------------------------------- */
/* 537 LEGAME-PERSONA-1：工程级画像回执（GET /agent/lesson/persona，只读）。  */
/* 会话面问候门数据源；阶段权威在服务端 persona.json（旧工程缺文件=缺省画像）。*/
/* ---------------------------------------------------------------------- */

export type PersonaStage = "greeting" | "q_name" | "q_persona" | "q_clarify" | "done";

export type PersonaFlowView = {
  stage: PersonaStage | string;
  asked_text?: string;
  asked_kind?: string;
  asked_count?: number;
};

export type PersonaView = {
  user_address: string;
  vit_address: string;
  persona_text: string;
  status: string;
  is_default?: boolean;
};

export type PersonaReceipt = Envelope & {
  started?: boolean;
  persona?: PersonaView;
  flow?: PersonaFlowView;
};
