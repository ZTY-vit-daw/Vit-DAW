// 520 LESSON-PANEL-1：/agent/lesson/* 端点封装（E1–E13 + E14 additive）。
// 直连 fetch（apiPath 复用 lib/api 的代理面）——课程流程零 LLM、非 chat 面
// （契约 §0；与 511 挂线纪律一致）。回执统一封套 {ok, error?}；HTTP 非 2xx
// 时引擎错误体仍是 {ok:false,error:{code,message}} 形状（server.go
// writeLessonError），本层原样透传给调用方按 ok 分派。

import { apiPath } from "../lib/api";
import type {
  AnswerClipReceipt,
  AnswerReceipt,
  CloseReceipt,
  ContinueReceipt,
  EnterReceipt,
  EquivalentReceipt,
  GradeSelection,
  HintReceipt,
  MaterialScoreReceipt,
  PersonaReceipt,
  PreferenceReceipt,
  PracticeReceipt,
  SnapshotReceipt,
  SnapshotsReceipt,
  StartReceipt,
  StateReceipt,
  SummaryRequestReceipt,
  VersionsCancelReceipt,
  VersionsPrepareReceipt,
  VersionsStatusReceipt
} from "./types";

export type LessonIdentity = { projectPath: string; projectUUID: string };

async function postLesson<T>(path: string, body: Record<string, unknown>): Promise<T> {
  const response = await fetch(apiPath(path), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
  return (await response.json()) as T;
}

async function getLesson<T>(path: string, query: Record<string, string>): Promise<T> {
  const params = new URLSearchParams(query);
  const response = await fetch(apiPath(`${path}?${params.toString()}`));
  return (await response.json()) as T;
}

// E1 start（幂等：已有会话 resumed=true）。
export function lessonStart(identity: LessonIdentity, conversationID = ""): Promise<StartReceipt> {
  return postLesson<StartReceipt>("/agent/lesson/start", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    conversation_id: conversationID
  });
}

// E2 enter_step（mode: work | review | redo）。
export function lessonEnterStep(identity: LessonIdentity, stepID: string, mode: "work" | "review" | "redo"): Promise<EnterReceipt> {
  return postLesson<EnterReceipt>("/agent/lesson/enter_step", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    step_id: stepID,
    mode
  });
}

// E3 submit_answer（choice_key 或 click_ordinals 二选一；可选 step_id 供 review 拒收面）。
export function lessonSubmitAnswer(identity: LessonIdentity, selection: GradeSelection, stepID = ""): Promise<AnswerReceipt> {
  return postLesson<AnswerReceipt>("/agent/lesson/submit_answer", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    step_id: stepID || undefined,
    choice_key: selection.choice_key || undefined,
    click_ordinals: selection.click_ordinals
  });
}

// E4 submit_practice（notes 不经客户端——服务端从答题轨权威读）。
export function lessonSubmitPractice(
  identity: LessonIdentity,
  phase: string,
  technique = "",
  explanation = ""
): Promise<PracticeReceipt> {
  return postLesson<PracticeReceipt>("/agent/lesson/submit_practice", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    phase,
    technique: technique || undefined,
    explanation: explanation || undefined
  });
}

// E5 hint（复显；只读）。
export function lessonHint(identity: LessonIdentity): Promise<HintReceipt> {
  return postLesson<HintReceipt>("/agent/lesson/hint", identityBody(identity));
}

// E6 equivalent（复显；只读幂等）。
export function lessonEquivalent(identity: LessonIdentity): Promise<EquivalentReceipt> {
  return postLesson<EquivalentReceipt>("/agent/lesson/equivalent", identityBody(identity));
}

// E7 continue（讲解跳过 / 软条件学生选择）。
export function lessonContinue(identity: LessonIdentity, reviewID = "", studentChoice = ""): Promise<ContinueReceipt> {
  return postLesson<ContinueReceipt>("/agent/lesson/continue", {
    ...identityBody(identity),
    review_id: reviewID || undefined,
    student_choice: studentChoice || undefined
  });
}

// E8 preference：FIX-S19-YUE2-SINGLE-1 起 S19 只用作**完成确认**——
// preferred="listened"（「我听过了」；服务端归一旧 a/b 兼容，其它值 400）。
// A/B 偏好选择 UI 已下线；不再有 version_a/version_b 的业务语义。
export function lessonPreference(identity: LessonIdentity, preferred: string): Promise<PreferenceReceipt> {
  return postLesson<PreferenceReceipt>("/agent/lesson/preference", { ...identityBody(identity), preferred });
}

// E9 close（命名+保存门+摘要）。
export function lessonClose(identity: LessonIdentity, projectName = ""): Promise<CloseReceipt> {
  return postLesson<CloseReceipt>("/agent/lesson/close", {
    ...identityBody(identity),
    project_name: projectName || undefined
  });
}

// E10 snapshots（只读列表；stepID 空=全量）。
export function lessonSnapshots(identity: LessonIdentity, stepID = ""): Promise<SnapshotsReceipt> {
  return getLesson<SnapshotsReceipt>("/agent/lesson/snapshots", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    step_id: stepID
  });
}

// E11 snapshot（只读渲染素材）。
export function lessonSnapshot(identity: LessonIdentity, snapshotID: string): Promise<SnapshotReceipt> {
  return getLesson<SnapshotReceipt>("/agent/lesson/snapshot", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    snapshot_id: snapshotID
  });
}

// 562 answer_clip（只读；实践步进入时调一次——刷新/重进后编辑器绑定的数据源。
// 引擎按步 AnswerTrack+JudgeWindow 从内核轨面找本题片段；影子 ui/state 行只有
// 秒无拍键，这条是窗口匹配的真实数据源）。found=false → 调用方落回占位。
export function lessonAnswerClip(identity: LessonIdentity, stepID: string): Promise<AnswerClipReceipt> {
  return getLesson<AnswerClipReceipt>("/agent/lesson/answer_clip", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    step_id: stepID
  });
}

// ---- 606 S3a：返听答题轨 MIDI（/agent/legame/audition/*；工程轨+乐器+FX+transport）----

// LessonAuditionReceipt 是返听端点回执（成功面 {ok:true,...}；失败面 {ok:false,error:{code,message}}）。
export type LessonAuditionReceipt = {
  ok: boolean;
  error?: { code?: string; message?: string };
  active?: boolean;
  message?: string;
  step_id?: string;
  answer_track?: string;
  track_id?: string;
  clip_id?: string;
  plugin_id?: string;
  fx_plugin_id?: string;
  window_seconds?: number[];
  params_verified?: number;
  is_playing?: boolean;
  position_seconds?: number;
  commands?: string[];
  degraded?: boolean;
  degraded_reason?: string;
  removed_plugin_id?: string;
  new_plugin_id?: string;
  produces_audio_asset?: boolean;
};

// lessonAuditionAnswer：点「听听我写的」——answer_clip 定位→答题轨挂乐器→loop/play。
export function lessonAuditionAnswer(identity: LessonIdentity, stepID: string): Promise<LessonAuditionReceipt> {
  return postLesson<LessonAuditionReceipt>("/agent/legame/audition/answer", {
    ...identityBody(identity),
    step_id: stepID
  });
}

// lessonAuditionStop：停止返听（幂等）。
export function lessonAuditionStop(identity: LessonIdentity, stepID: string): Promise<LessonAuditionReceipt> {
  return postLesson<LessonAuditionReceipt>("/agent/legame/audition/stop", {
    ...identityBody(identity),
    step_id: stepID
  });
}

// lessonAuditionStatus：只读最近一次返听状态（未开始=active:false）。
export function lessonAuditionStatus(identity: LessonIdentity, stepID: string): Promise<LessonAuditionReceipt> {
  return postLesson<LessonAuditionReceipt>("/agent/legame/audition/status", {
    ...identityBody(identity),
    step_id: stepID
  });
}

// lessonAuditionSwitchFX：停播→换尾部效果器→再播（删节点不可用时降级保留旧 FX 并如实回执）。
export function lessonAuditionSwitchFX(
  identity: LessonIdentity,
  stepID: string,
  fx: { pluginIdentifier?: string; needle?: string }
): Promise<LessonAuditionReceipt> {
  return postLesson<LessonAuditionReceipt>("/agent/legame/audition/switch_fx", {
    ...identityBody(identity),
    step_id: stepID,
    fx_plugin_identifier: fx.pluginIdentifier ?? "",
    fx_needle: fx.needle ?? ""
  });
}

// E12 summary（只读投影）。
export function lessonSummary(identity: LessonIdentity): Promise<SummaryRequestReceipt> {
  return getLesson<SummaryRequestReceipt>("/agent/lesson/summary", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID
  });
}

// E13 state（恢复读显式口）。
export function lessonState(identity: LessonIdentity): Promise<StateReceipt> {
  return getLesson<StateReceipt>("/agent/lesson/state", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID
  });
}

// 537 LEGAME-PERSONA-1：工程级画像读面（会话面问候门数据源；只读）。
export function lessonPersona(identity: LessonIdentity): Promise<PersonaReceipt> {
  return getLesson<PersonaReceipt>("/agent/lesson/persona", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID
  });
}

// E14 material_score（契约 §8-G1 additive；只读——音符序=SegmentNotes 序，
// ordinal=数组下标+1，与程序复算 click_ordinals 同源）。
export function lessonMaterialScore(
  identity: LessonIdentity,
  ref: string,
  firstBar: number,
  lastBar: number
): Promise<MaterialScoreReceipt> {
  return getLesson<MaterialScoreReceipt>("/agent/lesson/material_score", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    ref,
    first_bar: String(firstBar),
    last_bar: String(lastBar)
  });
}

// LESSON-TEACH-IMAGE-1：讲稿教材页图端点 URL（GET /agent/lesson/document/image）。
// 返回给 <img src> 直接使用；file=文档 teach.images 登记的相对路径（服务端按
// 文档登记面 + 文档目录守卫复核，非图片/未登记/越界一律 4xx JSON）。
export function lessonDocumentImageURL(identity: LessonIdentity, file: string): string {
  const params = new URLSearchParams({
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID,
    file
  });
  return apiPath(`/agent/lesson/document/image?${params.toString()}`);
}

// ---- S19 成曲单版（YuE2）面（FIX-S19-YUE2-SINGLE-1；旧 A/B 两版字段删除）----

// versions/status（只读就绪态披露；ready=单版 ready∧non_silent 的服务端解禁信号）。
export function lessonVersionsStatus(identity: LessonIdentity): Promise<VersionsStatusReceipt> {
  return getLesson<VersionsStatusReceipt>("/agent/lesson/versions/status", {
    project_path: identity.projectPath,
    project_uuid: identity.projectUUID
  });
}

// versions/prepare（显式「生成 YuE2 成曲」；**同步**——两段生成可能数十秒到
// 数分钟，HTTP 在飞期间 UI 显示「生成中」；无 job_id / 无 progress 轮询端点）。
// 失败回执 {ok:false,error:{code,message}}（versions_source_empty /
// yue_engine_unavailable / yue_timeout / versions_cancelled / yue_parse_error /
// yue_generation_failed），同码会落 status.last_error。
export function lessonVersionsPrepare(identity: LessonIdentity): Promise<VersionsPrepareReceipt> {
  return postLesson<VersionsPrepareReceipt>("/agent/lesson/versions/prepare", identityBody(identity));
}

// versions/cancel（生成中可取消；幂等）。cancelled=false=当前没有在生成；
// 在飞的 prepare 以 error.code=versions_cancelled 收口（UI 按取消态呈现，不算失败）。
export function lessonVersionsCancel(identity: LessonIdentity): Promise<VersionsCancelReceipt> {
  return postLesson<VersionsCancelReceipt>("/agent/lesson/versions/cancel", identityBody(identity));
}

function identityBody(identity: LessonIdentity): Record<string, unknown> {
  return { project_path: identity.projectPath, project_uuid: identity.projectUUID };
}
