// 520 LESSON-PANEL-1：五形态步骤组件（契约 §1 StepStage 分派 + §3/§4/§5）。
// 数据权威=服务端回执；本文件只做呈现分派与作答回调。
// 实践编辑器绑定：ui/state 轨道目录找该步答题轨（A2 解静音轨）的 MIDI clip
// → ScoreWorkbenchPanel（createAgentScoreBridge，App 零注入）；找不到=占位
// 呈现（fail-honest）——预置缝（516）与「新建片段」（insert_midi_clip 命令面，
// 契约 §8-D3）就绪后自然启用。

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { MaterialAudition } from "../audioPlayer/MaterialAudition";
import { SCORE_FOCUS_MAX_RENDER_WIDTH, ScoreWorkbenchPanel, parseAnswerDurations, type ScorePanelSubmitOutcome, type ScoreWorkbenchPanelHandle } from "../scoreworkbench/ScoreWorkbenchPanel";
import { ExerciseStatement } from "./ExerciseStatement";
import { PrototypeCard, type ReferenceCardVariant } from "./PrototypeCard";
import { createAgentScoreBridge } from "../scoreworkbench/kernel";
import { fetchUIState, invokeAgent } from "../lib/api";
import { defaultScoreModel } from "../scoreworkbench/model";
import { clipForWindow, scoreCatalog, targetFor, type ScoreCatalog, type ScoreTarget, type ScoreTrack } from "../scoreworkbench/binding";
import type { AgentUIState } from "../types";
import { ChoiceQuestion, ScoreClickQuestion, ScoreCardView, formatMaterialBarsLabel } from "./questions";
import { SnapshotReviewPanel, SummaryTable } from "./review";
import { lessonAnswerClip, lessonDocumentImageURL, type LessonIdentity } from "./lessonApi";
import { PracticeAuditionButton } from "./PracticeAuditionButton";
import type { ActiveStep, StepFeedback } from "./lessonReducer";
import type { LessonSummary, PresetReceipt, QuestionPayload, TeachImage, TeachPayload, VersionAsset, VersionsStatusReceipt } from "./types";

// 586 PRACTICE2-PROTOTYPE-SEED-1：只显示前三种手法（第 4 项「节奏放大并改变
// 节拍」按 11-23 裁定 P3 前不启用、判分返回 gated——不再渲染成灰色死选项；
// 判分闭集与课程文档不动，服务端仍按原闭集校验）。
const TECHNIQUES = [
  { key: "ornament", label: "加花" },
  { key: "rhythm_change", label: "改变节奏" },
  { key: "melody_shift", label: "旋律移位并作节奏变化" }
] as const;

/* ---------------------- 563：1 基小节/拍号展示（学生面口径） ---------------------- */

// 563 LESSON-EDITOR-HYGIENE-1：面向学生的编号一律 1 基、与题面同单位。判定
// 窗口 / 新建片段区间内部以拍（工程时间轴、0 基偏移）表示，展示换算成 1 基
// 小节号；非整小节窗口附 1 基拍号（拍号=该步 meter，见 PracticeStep）。
const BEAT_EPSILON = 1e-6;

function beatNumberText(value: number): string {
  const rounded = Math.round(value * 1000) / 1000;
  return String(rounded);
}

// formatBeatRangeLabel：把 [startBeats, startBeats+lengthBeats) 渲染成学生面
// 的 1 基小节号（整小节窗口=「第 a–b 小节」；非整小节窗口再附 1 基拍号）。
// 例（4/4）：[0,8)→第 1–2 小节；[16,24)→第 5–6 小节；[2,4)→第 1 小节（第 3–4 拍）。
export function formatBeatRangeLabel(startBeats: number, lengthBeats: number, beatsPerBar: number): string {
  const safeBeatsPerBar = Number.isFinite(beatsPerBar) && beatsPerBar > 0 ? beatsPerBar : 4;
  const start = Number.isFinite(startBeats) && startBeats > 0 ? startBeats : 0;
  const length = Number.isFinite(lengthBeats) && lengthBeats > 0 ? lengthBeats : 1;
  const end = start + length;
  const startBar = Math.floor(start / safeBeatsPerBar + BEAT_EPSILON) + 1;
  const endBar = Math.floor((end - BEAT_EPSILON) / safeBeatsPerBar) + 1;
  const wholeBars =
    Math.abs(start / safeBeatsPerBar - Math.round(start / safeBeatsPerBar)) < BEAT_EPSILON &&
    Math.abs(end / safeBeatsPerBar - Math.round(end / safeBeatsPerBar)) < BEAT_EPSILON;
  const barLabel = startBar === endBar ? `第 ${startBar} 小节` : `第 ${startBar}–${endBar} 小节`;
  if (wholeBars) return barLabel;
  const startBarIndex = Math.floor((start + BEAT_EPSILON) / safeBeatsPerBar);
  const startBeatInBar = start - startBarIndex * safeBeatsPerBar + 1;
  const endBarIndex = Math.floor((end - 1 - BEAT_EPSILON) / safeBeatsPerBar);
  const endBeatInBar = end - 1 - endBarIndex * safeBeatsPerBar + 1;
  if (startBarIndex === endBarIndex) {
    return `${barLabel}（第 ${beatNumberText(startBeatInBar)}–${beatNumberText(endBeatInBar)} 拍）`;
  }
  return `第 ${startBar} 小节第 ${beatNumberText(startBeatInBar)} 拍–第 ${endBar} 小节第 ${beatNumberText(endBeatInBar)} 拍`;
}

/* ---------------------------- 讲稿卡（乐局文档 teach） ---------------------------- */

// TeachImages：教材页图（LESSON-TEACH-IMAGE-1）。src 走文档图片端点
// （project_path/project_uuid + file）；加载失败换成「图片未就绪（caption）」
// 文案，不留破图 icon。无登记图=整块不渲染（无图不占位）。
function TeachImages({ images, identity }: { images: TeachImage[]; identity: LessonIdentity }) {
  const [failed, setFailed] = useState<Record<string, boolean>>({});
  return (
    <div className="lesson-teach-images" data-lesson-teach-images>
      {images.map((image, index) => {
        const key = `${image.file}-${index}`;
        const caption = image.caption || image.file;
        if (failed[key]) {
          return (
            <p key={key} className="lesson-teach-image-missing" data-lesson-teach-image-missing={image.file}>
              图片未就绪（{caption}）
            </p>
          );
        }
        return (
          <figure key={key} className="lesson-teach-image" data-lesson-teach-image={image.file}>
            <img
              src={lessonDocumentImageURL(identity, image.file)}
              alt={image.caption ?? ""}
              loading="lazy"
              onError={() => setFailed((previous) => ({ ...previous, [key]: true }))}
            />
            {image.caption ? <figcaption>{image.caption}</figcaption> : null}
          </figure>
        );
      })}
    </div>
  );
}

// TeachConversationBody（534-D6A）：会话面以「Vit 说话」呈现讲稿——第一人称
// 正文 + ≤3 条短语要点 + 附件化谱例/试听/材料；不带面板栏目标签（听点/常见
// 错误/检查问题均不渲染）、不套面板卡片底。只在 variant="conversation" 分支
// 启用（默认面板分支逐字不变）。
function TeachConversationBody({ teach, identity }: { teach: TeachPayload; identity: LessonIdentity }) {
  const points = teach.points ?? [];
  const materials = teach.materials ?? [];
  const auditions = teach.audition ?? [];
  const hasBody = Boolean(
    teach.text ||
      points.length > 0 ||
      (teach.images && teach.images.length > 0) ||
      materials.length > 0 ||
      teach.score ||
      auditions.length > 0
  );
  if (!hasBody) return null;
  return (
    <div className="lesson-conv-teach-body" data-lesson-teach-body data-lesson-teach-variant="conversation">
      {teach.text ? (
        <p className="lesson-conv-speech" data-lesson-teach-text>
          {teach.text}
        </p>
      ) : null}
      {points.length > 0 ? (
        <ul className="lesson-conv-points" data-lesson-teach-points>
          {points.slice(0, 3).map((point, index) => (
            <li key={`teach-conv-point-${index}`}>{point}</li>
          ))}
        </ul>
      ) : null}
      {teach.images && teach.images.length > 0 ? <TeachImages images={teach.images} identity={identity} /> : null}
      {materials.length > 0 ? (
        <div className="lesson-conv-attachments" data-lesson-teach-materials>
          {materials.map((material) => (
            <div
              key={`${material.ref}-${material.bars[0]}`}
              className="lesson-conv-attachment"
              data-lesson-teach-material={material.ref}
              data-lesson-teach-audition-ready={material.audio_file_path ? "true" : "false"}
            >
              <ScoreCardView identity={identity} material={material} />
              {material.audio_file_path ? (
                <MaterialAudition
                  title={`讲解试听（${formatMaterialBarsLabel(material.bars).titled}）`}
                  audioFilePath={material.audio_file_path}
                  materialID={material.ref}
                  clickEnabled={material.click}
                  clickLocked={material.click_locked}
                />
              ) : (
                <span className="lesson-teach-audition-missing" data-lesson-teach-audition-missing={material.ref}>
                  这段试听暂时不可用
                </span>
              )}
            </div>
          ))}
        </div>
      ) : (
        <>
          {teach.score ? (
            <div className="lesson-conv-attachment" data-lesson-teach-score={teach.score.ref}>
              <ScoreCardView
                identity={identity}
                material={{ ref: teach.score.ref, bars: teach.score.bars, listen_gate: "", segment_note_count: 0 }}
              />
            </div>
          ) : null}
          {auditions.length > 0 ? (
            <div className="lesson-conv-attachments" data-lesson-teach-audition>
              {auditions.map((entry) =>
                entry.audio_file_path ? (
                  <MaterialAudition
                    key={`teach-conv-audition-${entry.ref}-${entry.bars[0]}`}
                    title={`讲解试听（${formatMaterialBarsLabel(entry.bars).titled}）`}
                    audioFilePath={entry.audio_file_path}
                    materialID={entry.ref}
                    clickEnabled={entry.click}
                    clickLocked={entry.click_locked}
                  />
                ) : (
                  <span key={`teach-conv-audition-${entry.ref}-${entry.bars[0]}`} data-lesson-teach-audition-missing={entry.ref}>
                    这段试听暂时不可用
                  </span>
                )
              )}
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}

// TeachBodyCard：讲稿块统一渲染（知识点在 teach 相内用；其余步由 LessonPanel 统一挂）。
// 缺席字段不渲染；谱例走 E14（ScoreCardView），试听缺 audio_file_path 时如实标注。
// 534-D6A：variant 默认 "panel"——面板渲染逐字不变；"conversation" 走会话面
// 轻量分支（只有正文/要点/材料，不带栏目标签）。
export function TeachBodyCard({
  teach,
  identity,
  variant = "panel"
}: {
  teach: TeachPayload | null | undefined;
  identity: LessonIdentity;
  variant?: "panel" | "conversation";
}) {
  if (!teach) return null;
  if (variant === "conversation") {
    return <TeachConversationBody teach={teach} identity={identity} />;
  }
  const hasBody = Boolean(
    teach.text ||
      (teach.points && teach.points.length > 0) ||
      (teach.images && teach.images.length > 0) ||
      teach.score ||
      (teach.audition && teach.audition.length > 0) ||
      teach.listening_focus ||
      (teach.common_mistakes && teach.common_mistakes.length > 0) ||
      teach.check_question
  );
  if (!hasBody) return null;
  return (
    <div className="lesson-teach-body" data-lesson-teach-body>
      {teach.text ? <p className="lesson-teach-text" data-lesson-teach-text>{teach.text}</p> : null}
      {teach.points && teach.points.length > 0 ? (
        <ul className="lesson-teach-points" data-lesson-teach-points>
          {teach.points.map((point, index) => (
            <li key={`teach-point-${index}`}>{point}</li>
          ))}
        </ul>
      ) : null}
      {teach.images && teach.images.length > 0 ? <TeachImages images={teach.images} identity={identity} /> : null}
      {teach.listening_focus ? (
        <p className="lesson-teach-focus" data-lesson-teach-focus>听点：{teach.listening_focus}</p>
      ) : null}
      {teach.score ? (
        <div className="lesson-teach-score" data-lesson-teach-score={teach.score.ref}>
          <ScoreCardView
            identity={identity}
            material={{ ref: teach.score.ref, bars: teach.score.bars, listen_gate: "", segment_note_count: 0 }}
          />
        </div>
      ) : null}
      {teach.audition && teach.audition.length > 0 ? (
        <div className="lesson-teach-audition" data-lesson-teach-audition>
          {teach.audition.map((entry) =>
            entry.audio_file_path ? (
              <MaterialAudition
                key={`teach-audition-${entry.ref}-${entry.bars[0]}`}
                title={`讲解试听 ${entry.ref}（${formatMaterialBarsLabel(entry.bars).plain}）`}
                audioFilePath={entry.audio_file_path}
                materialID={entry.ref}
                clickEnabled={entry.click}
                clickLocked={entry.click_locked}
              />
            ) : (
              <span key={`teach-audition-${entry.ref}-${entry.bars[0]}`} data-lesson-teach-audition-missing={entry.ref}>
                试听未就绪（{entry.ref}；材料音频映射缺失，如实披露）
              </span>
            )
          )}
        </div>
      ) : null}
      {teach.common_mistakes && teach.common_mistakes.length > 0 ? (
        <div className="lesson-teach-mistakes" data-lesson-teach-mistakes>
          <b>常见错误：</b>
          {teach.common_mistakes.join("；")}
        </div>
      ) : null}
      {teach.check_question ? (
        <p className="lesson-teach-check" data-lesson-teach-check>{teach.check_question}</p>
      ) : null}
    </div>
  );
}

/* ------------------- FIX-LESSON-REVIEW-ENTRY-1：环节重做入口 ------------------- */

// completed/review 的步面板显式「重做本环节」——破坏性动作，先卡内二次确认；
// 确认后由容器走既有 POST enter_step {mode:"redo"}（引擎语义不改）。
// 文案固定：重做会清掉该步完成记录；后续步骤可能需要重做/重新生成。
export function StepRedoAction({ onRedo }: { onRedo: () => void }) {
  const [confirming, setConfirming] = useState(false);
  return (
    <div className="lesson-step-redo" data-lesson-step-redo-region>
      {confirming ? (
        <div className="lesson-step-redo-confirm" data-lesson-step-redo-confirm>
          <p className="lesson-step-redo-confirm-text">重做会清掉该步完成记录；后续步骤可能需要重做/重新生成。</p>
          <div className="lesson-step-redo-confirm-actions">
            <button type="button" className="v5-btn v5-btn--primary" data-lesson-step-redo-approve onClick={onRedo}>
              确认重做本环节
            </button>
            <button type="button" className="v5-btn v5-btn--secondary" data-lesson-step-redo-cancel onClick={() => setConfirming(false)}>
              取消
            </button>
          </div>
        </div>
      ) : (
        <button type="button" className="v5-btn v5-btn--secondary" data-lesson-step-redo onClick={() => setConfirming(true)}>
          重做本环节
        </button>
      )}
    </div>
  );
}

/* ---------------------------- 开场 / 只讲 ---------------------------- */

export function OpeningStep({ view, busy, onContinue }: { view: ActiveStep; busy: boolean; onContinue: () => void }) {
  // 533-D4：只有 review 只读；redo 可编辑（重做回看讲解后可继续推进）。
  const review = view.mode === "review";
  return (
    <div className="lesson-step" data-lesson-step-kind={view.view.kind}>
      <h4 className="lesson-step-title">{view.view.title ?? "开场"}</h4>
      <p className="lesson-step-note">本课路线：知识点 → 实践写作 → YuE2 成曲 → 命名保存。讲解可以点「继续」跳过看。</p>
      <button type="button" className="v5-btn v5-btn--primary" data-lesson-continue disabled={busy || review} onClick={onContinue}>
        继续
      </button>
    </div>
  );
}

export function ListenOnlyStep({ view, busy, onContinue }: { view: ActiveStep; busy: boolean; onContinue: () => void }) {
  // 533-D4：只有 review 只读；redo 可编辑。
  const review = view.mode === "review";
  return (
    <div className="lesson-step" data-lesson-step-kind={view.view.kind}>
      <h4 className="lesson-step-title">{view.view.title ?? "只讲不设题"}</h4>
      <p className="lesson-step-note">本步只讲不设题（展示与试听见材料卡；谱内换拍号材料依赖拍号表展示限制）。</p>
      <button type="button" className="v5-btn v5-btn--primary" data-lesson-continue disabled={busy || review} onClick={onContinue}>
        继续
      </button>
    </div>
  );
}

/* ---------------------------- 知识点 ---------------------------- */

export function KnowledgeStep({
  identity,
  step,
  feedback,
  busy,
  selectedKey,
  onSelectKey,
  selectedOrdinals,
  onToggleOrdinal,
  onSubmitChoice,
  onSubmitClick,
  onContinue,
  onNextStep,
  onRedo
}: {
  identity: LessonIdentity;
  step: ActiveStep;
  feedback: StepFeedback;
  busy: boolean;
  selectedKey: string;
  onSelectKey: (key: string) => void;
  selectedOrdinals: number[];
  onToggleOrdinal: (ordinal: number) => void;
  onSubmitChoice: () => void;
  onSubmitClick: (ordinals: number[]) => void;
  onContinue: () => void;
  onNextStep: () => void;
  /** FIX-LESSON-REVIEW-ENTRY-1：completed/review 步的重做（容器走 enter_step redo）。 */
  onRedo?: () => void;
}) {
  const phase = step.view.phase ?? "teach";
  const payload: QuestionPayload | null = phase === "equivalent" ? feedback.equivalent ?? step.payload : step.payload;
  // 533-D4：只有 review 只读；redo 可编辑（作答/提交在重做下恢复可用）。
  const review = step.mode === "review";
  const highlightOrdinals = feedback.highlight?.kind === "ordinals" ? feedback.highlight.ordinals ?? [] : undefined;
  const highlightWindow = feedback.highlight?.kind === "window";

  return (
    <div className="lesson-step" data-lesson-step-kind={step.view.kind} data-lesson-step-phase={phase}>
      <h4 className="lesson-step-title">{step.view.title ?? "知识点"}</h4>
      {review ? <span className="lesson-review-badge" data-lesson-review-badge>回顾模式（只读）</span> : null}
      {phase === "teach" ? (
        <div className="lesson-teach" data-lesson-teach>
          <p className="lesson-step-note">先听讲解与原例；题目随「继续」出。讲解材料（只读谱面 + 试听）在下方，试听缺席的材料如实标注。</p>
          <TeachBodyCard teach={step.teach} identity={identity} />
          {step.teach && step.teach.materials.length > 0 ? (
            <div className="lesson-teach-materials" data-lesson-teach-materials>
              {step.teach.materials.map((material) => (
                <div key={`${material.ref}-${material.bars[0]}`} className="lesson-teach-material" data-lesson-teach-material={material.ref} data-lesson-teach-audition-ready={material.audio_file_path ? "true" : "false"}>
                  <ScoreCardView identity={identity} material={material} />
                  {material.audio_file_path ? (
                    <MaterialAudition
                      title={`讲解试听 ${material.ref}（${formatMaterialBarsLabel(material.bars).plain}）`}
                      audioFilePath={material.audio_file_path}
                      materialID={material.ref}
                      clickEnabled={material.click}
                      clickLocked={material.click_locked}
                    />
                  ) : (
                    <span className="lesson-teach-audition-missing" data-lesson-teach-audition-missing={material.ref}>
                      试听未就绪（材料音频映射缺席，如实披露）
                    </span>
                  )}
                </div>
              ))}
            </div>
          ) : null}
          <button type="button" className="v5-btn v5-btn--primary" data-lesson-continue disabled={busy || review} onClick={onContinue}>
            继续（出题）
          </button>
        </div>
      ) : null}
      {feedback.hint ? (
        <div className="lesson-hint" data-lesson-hint>
          提示：{feedback.hint}
        </div>
      ) : null}
      {feedback.highlight && feedback.highlightMaterials && feedback.highlightMaterials.length > 0 && payload?.type !== "score_click" ? (
        // Q5「老师在谱上高亮并讲解」：等价题切换后讲解谱面仍在场
        // （ordinals=逐音高亮走 508 emphasis 通道；window=整窗描边）。
        <div className="lesson-highlight-card" data-lesson-highlight-card>
          <div className="lesson-highlight-title" data-lesson-highlight-title>老师讲解（谱面高亮）：</div>
          <ScoreCardView
            identity={identity}
            material={feedback.highlightMaterials[0]}
            highlightOrdinals={feedback.highlight.kind === "ordinals" ? feedback.highlight.ordinals ?? [] : undefined}
            highlightWindow={feedback.highlight.kind === "window"}
          />
        </div>
      ) : null}
      {(phase === "main" || phase === "equivalent") && payload ? (
        payload.type === "score_click" ? (
          <ScoreClickQuestion
            payload={payload}
            identity={identity}
            disabled={busy || review}
            selectedOrdinals={selectedOrdinals}
            onToggleOrdinal={onToggleOrdinal}
            onSubmit={onSubmitClick}
            highlightOrdinals={highlightOrdinals}
            highlightWindow={highlightWindow}
          />
        ) : (
          <ChoiceQuestion
            payload={payload}
            identity={identity}
            disabled={busy || review}
            selectedKey={selectedKey}
            onSelect={onSelectKey}
            onSubmit={onSubmitChoice}
            highlightOrdinals={highlightOrdinals}
            highlightWindow={highlightWindow}
          />
        )
      ) : null}
      {feedback.doneResult ? (
        <div className="lesson-result-banner" data-lesson-result={feedback.doneResult}>
          {feedback.doneResult === "correct"
            ? "答对，通过。"
            : feedback.doneResult === "passed_after_hint"
              ? "提示后通过（等价题复验）。"
              : "未过——老师用等价题答案讲了一遍；课后可回来重做（导航里该步的「重做」）。"}
          {feedback.nextStep ? (
            <button type="button" className="v5-btn v5-btn--primary" data-lesson-next-step disabled={busy || review} onClick={onNextStep}>
              进入下一知识点
            </button>
          ) : null}
        </div>
      ) : null}
      {onRedo ? <StepRedoAction onRedo={onRedo} /> : null}
    </div>
  );
}

/* ---------------------------- 实践（两步作答） ---------------------------- */

/* ------------- FIX-PRACTICE-UISTATE-1：答题轨目录的「未就绪 ≠ 失败」门 ------------- */

// 真实栈现象（2026-12-05 用户手测，gate 报告 §4）：实践一步报「轨道目录不可得
// （ui/state 未就绪）——稍后重试」，且重试无效、整步卡死。锚点：实践步的
// uiState 由上层传入，而入口壳的 conversationUIState 只在工程面挂载时**取一次**
//（真实课内 A1/A2 建「答题一/二/三」发生在这次取数之后）——目录快照里没有答题轨。
// 旧代码两种入口都会踩同一句死路文案：
//   ① 目录非空但没有本步答题轨（陈旧快照）→ 先出「新建片段」，点下去才报错；
//   ② brief 相位把 catalogDone 置真后相位推进到编辑相位，uiState 仍为空 →
//      同上，报错且不重取（入口壳单次取数永不刷新）。
// 本门把目录分三态（未就绪可重试 ≠ 失败）：
//   ready   = 目录里有本步答题轨（含空片段轨）→ 照常出「新建片段」/绑定编辑器；
//   loading = 目录未到/仍缺答题轨 → 显示「正在获取轨道目录…」，按 0.5/1/2/3s
//             有界退避自动重取（最多 5 次；父层 uiState 就绪即停手，不重复打）；
//   failed  = 重试用尽仍无 → 明确错误 +「重新获取轨道目录」按钮（不静默卡死）。
// 失败原因分三类并如实披露：请求连续失败 / 目录里没有答题轨（列出候选轨名）/
// 目录本身构造失败（scoreCatalog 抛错，如工程身份缺 project_path）——不再把
// 「未就绪」「轨名不匹配」「构造失败」混成同一句文案。
const ANSWER_CATALOG_MAX_ATTEMPTS = 5;
const ANSWER_CATALOG_RETRY_DELAYS_MS = [500, 1000, 2000, 3000];

type AnswerCatalogFailureKind = "request_failed" | "missing_track" | "no_catalog";

type AnswerCatalogGate = {
  status: "loading" | "failed";
  attempt: number;
  kind: AnswerCatalogFailureKind;
  detail: string;
  candidates: string[];
};

const ANSWER_CATALOG_INITIAL_GATE: AnswerCatalogGate = {
  status: "loading",
  attempt: 1,
  kind: "no_catalog",
  detail: "",
  candidates: []
};

type AnswerCatalogView = {
  catalog: ScoreCatalog | null;
  answerTrackRow: ScoreTrack | null;
  ready: boolean;
  gate: AnswerCatalogGate;
};

// scoreCatalog 的异常（工程身份不可得）单独收在这里：与「uiState 为 null」区分开，
// 失败态才能给出真实原因（binding.ts 唯一 throw 点 = project_path 为空）。
function safeScoreCatalog(state: AgentUIState | null): { catalog: ScoreCatalog | null; error: string } {
  if (!state) return { catalog: null, error: "" };
  try {
    return { catalog: scoreCatalog(state), error: "" };
  } catch (error) {
    return { catalog: null, error: error instanceof Error ? error.message : String(error) };
  }
}

function answerTrackRowOf(catalog: ScoreCatalog | null, answerTrack: string): ScoreTrack | null {
  return catalog ? catalog.tracks.find((row) => row.name === answerTrack) ?? null : null;
}

function catalogCandidateNames(catalog: ScoreCatalog | null): string[] {
  return catalog ? catalog.tracks.map((row) => row.name).filter((name) => Boolean(name)) : [];
}

// 失败态人话：只描述真实原因（请求失败 / 缺答题轨 / 目录构造失败），并给候选轨名。
function describeCatalogFailure(gate: AnswerCatalogGate, answerTrack: string): string {
  if (gate.kind === "missing_track") {
    const candidates = gate.candidates.length > 0 ? gate.candidates.join("、") : "（没有任何轨道）";
    return `多次重试后仍找不到答题轨「${answerTrack}」——轨道目录里当前是：${candidates}。可能是这一步的答题轨还没预置好（A1 建轨），或 ui/state 快照过期`;
  }
  if (gate.kind === "no_catalog") {
    return `轨道目录不可得（ui/state 未就绪）——已自动重试 ${gate.attempt} 次仍拿不到${gate.detail ? `（${gate.detail}）` : ""}`;
  }
  return `轨道目录获取失败（连续 ${gate.attempt} 次请求失败${gate.detail ? `：${gate.detail}` : ""}）`;
}

function useAnswerTrackCatalog(
  uiState: AgentUIState | null,
  answerTrack: string,
  enabled: boolean,
  resetKey: string
): AnswerCatalogView & { retry: () => void } {
  const propInfo = useMemo(() => safeScoreCatalog(uiState), [uiState]);
  const propRow = useMemo(() => answerTrackRowOf(propInfo.catalog, answerTrack), [propInfo.catalog, answerTrack]);
  const [fetched, setFetched] = useState<AgentUIState | null>(null);
  const fetchedInfo = useMemo(() => safeScoreCatalog(fetched), [fetched]);
  const fetchedRow = useMemo(() => answerTrackRowOf(fetchedInfo.catalog, answerTrack), [fetchedInfo.catalog, answerTrack]);
  const ready = Boolean(propRow) || Boolean(fetchedRow);
  // 就绪优先父层；未就绪时展示最新一次重取到的目录（用于候选轨名披露）。
  const catalog = propRow ? propInfo.catalog : fetchedInfo.catalog ?? propInfo.catalog;
  const answerTrackRow = propRow ?? fetchedRow;
  const [gate, setGate] = useState<AnswerCatalogGate | null>(null);
  const [retryNonce, setRetryNonce] = useState(0);
  const retry = useCallback(() => setRetryNonce((current) => current + 1), []);

  useEffect(() => {
    if (!enabled || ready) return;
    // 换步（resetKey 变化）时从第 1 次重新起算，不沿用上一步的失败态。
    setGate({ status: "loading", attempt: 1, kind: "no_catalog", detail: "", candidates: [] });
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | null = null;
    let lastCatalog: ScoreCatalog | null = null;
    let lastCatalogError = "";
    let lastRequestError = "";

    const fail = (attempt: number) => {
      if (cancelled) return;
      if (lastCatalog && !answerTrackRowOf(lastCatalog, answerTrack)) {
        setGate({ status: "failed", attempt, kind: "missing_track", detail: "", candidates: catalogCandidateNames(lastCatalog) });
      } else if (lastCatalogError) {
        setGate({ status: "failed", attempt, kind: "no_catalog", detail: lastCatalogError, candidates: catalogCandidateNames(lastCatalog) });
      } else {
        setGate({ status: "failed", attempt, kind: "request_failed", detail: lastRequestError, candidates: [] });
      }
    };

    const runAttempt = async (attemptIndex: number) => {
      if (cancelled) return;
      setGate({ status: "loading", attempt: attemptIndex + 1, kind: "no_catalog", detail: "", candidates: [] });
      try {
        const next = await fetchUIState();
        if (cancelled) return;
        const info = safeScoreCatalog(next);
        lastCatalog = info.catalog;
        lastCatalogError = info.error;
        lastRequestError = "";
        setFetched(next);
        // 以本次回执直接判就绪（不依赖闭包里的旧 ready）：就绪后本 effect 会因
        // ready 依赖变化被清理，不再发下一拍。
        if (answerTrackRowOf(info.catalog, answerTrack)) return;
      } catch (error) {
        if (cancelled) return;
        lastRequestError = error instanceof Error ? error.message : String(error);
      }
      const attempt = attemptIndex + 1;
      if (attempt >= ANSWER_CATALOG_MAX_ATTEMPTS) {
        fail(attempt);
        return;
      }
      const delay = ANSWER_CATALOG_RETRY_DELAYS_MS[attemptIndex] ?? ANSWER_CATALOG_RETRY_DELAYS_MS[ANSWER_CATALOG_RETRY_DELAYS_MS.length - 1];
      timer = setTimeout(() => void runAttempt(attempt), delay);
    };

    void runAttempt(0);
    return () => {
      cancelled = true;
      if (timer) clearTimeout(timer);
    };
  }, [enabled, ready, retryNonce, answerTrack, resetKey]);

  return { catalog, answerTrackRow, ready, gate: gate ?? ANSWER_CATALOG_INITIAL_GATE, retry };
}

export function PracticeStep({
  step,
  feedback,
  busy,
  uiState,
  explanation,
  onExplanationChange,
  technique,
  onTechniqueChange,
  onSubmitPractice,
  onContinue,
  onNextStep,
  onSoftReviewChoice,
  identity,
  preset,
  onRedo
}: {
  step: ActiveStep;
  feedback: StepFeedback;
  busy: boolean;
  uiState: AgentUIState | null;
  explanation: string;
  onExplanationChange: (value: string) => void;
  technique: string;
  onTechniqueChange: (value: string) => void;
  onSubmitPractice: () => void;
  onContinue: () => void;
  onNextStep: () => void;
  onSoftReviewChoice: (reviewID: string, choice: string) => void;
  identity: LessonIdentity;
  preset: PresetReceipt | null;
  /** FIX-LESSON-REVIEW-ENTRY-1：completed/review 步的重做（容器走 enter_step redo）。 */
  onRedo?: () => void;
}) {
  const phase = step.view.phase ?? "brief";
  const stepID = step.view.step_id;
  // 533-D4：只有 review 只读；redo 可编辑（编辑器/说明/提交在重做下恢复可用）。
  const review = step.mode === "review";
  const answerTrack = step.view.kind === "practice2_technique" ? "答题二" : step.view.kind === "practice3_reference" ? "答题三" : "答题一";
  // 555：提交即写入并提交——面板命令式接口（clean/applied 才放行原提交；
  // canceled/failed 不提交，并在按钮旁给一行说明）。确认框不得跳过。
  const panelRef = useRef<ScoreWorkbenchPanelHandle | null>(null);
  const [submitNote, setSubmitNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const handleSubmitPracticeWithWrite = async () => {
    if (submitting) return;
    setSubmitting(true);
    try {
      const outcome: ScorePanelSubmitOutcome = panelRef.current ? await panelRef.current.submitForLesson() : "clean";
      if (outcome === "canceled") {
        setSubmitNote("已取消写入内核，本步未提交（缓冲里的修改保留，可继续编辑）");
        return;
      }
      if (outcome === "failed") {
        setSubmitNote("写入内核失败，本步未提交（原因见谱面状态行）");
        return;
      }
      setSubmitNote("");
      onSubmitPractice();
    } finally {
      setSubmitting(false);
    }
  };
  const [target, setTarget] = useState<ScoreTarget | null>(null);
  // 581 SCORE-FOCUS-MODE-1：实践编辑器卡片的「放大 / 聚焦」浮层。
  // 同一个编辑器实例搬家——不做 portal / 不换挂载点：聚焦时卡片容器改
  // position:fixed 铺满应用窗口（CSS，见 lesson.css），DOM 节点与 React 实例不变，
  // 未写入缓冲/选中/撤销栈/时值选择天然保留；关闭只还原 CSS 与滚动位置。
  const [editorFocused, setEditorFocused] = useState(false);
  const [editorSpacerHeight, setEditorSpacerHeight] = useState(0);
  const editorCardRef = useRef<HTMLDivElement | null>(null);
  const editorMaximizeRef = useRef<HTMLButtonElement | null>(null);
  const editorScrollRef = useRef<{ host: HTMLElement | null; top: number }>({ host: null, top: 0 });
  // 只在「曾经打开过浮层」之后做关闭还原（初版挂载不得抢焦点/改滚动）。
  const editorFocusTouchedRef = useRef(false);
  const openEditorFocus = () => {
    const card = editorCardRef.current;
    // 记录对话流滚动位置（关闭后原样恢复；打开/关闭都不改工程/课程状态）。
    const host = (card?.closest("[data-project-thread]") as HTMLElement | null) ?? null;
    editorScrollRef.current = { host, top: host?.scrollTop ?? 0 };
    editorFocusTouchedRef.current = true;
    // 占位块保留卡片原高度：浮层期间对话流布局不塌缩、滚动位置不被浏览器夹逼改写。
    setEditorSpacerHeight(card ? Math.round(card.getBoundingClientRect().height) : 0);
    setEditorFocused(true);
  };
  const closeEditorFocus = useCallback(() => {
    setEditorFocused(false);
    setEditorSpacerHeight(0);
  }, []);
  // 浮层内 Esc 关闭（捕获阶段：先于编辑器根键盘处理；Esc 不是谱面编辑手势）。
  useEffect(() => {
    if (!editorFocused) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      event.stopPropagation();
      closeEditorFocus();
    };
    document.addEventListener("keydown", onKeyDown, true);
    return () => document.removeEventListener("keydown", onKeyDown, true);
  }, [editorFocused, closeEditorFocus]);
  // 焦点进入浮层时落在编辑器根上（[data-score-root] tabIndex=0）。
  useEffect(() => {
    if (!editorFocused) return;
    const root = editorCardRef.current?.querySelector<HTMLElement>("[data-score-root]");
    root?.focus();
  }, [editorFocused]);
  // 关闭后：还原对话流滚动位置（浮层期间卡片不在流内），焦点回到「放大」按钮。
  useLayoutEffect(() => {
    if (editorFocused) return;
    if (!editorFocusTouchedRef.current) return;
    editorFocusTouchedRef.current = false;
    const saved = editorScrollRef.current;
    if (saved.host) {
      saved.host.scrollTop = saved.top;
      editorScrollRef.current = { host: null, top: 0 };
    }
    editorMaximizeRef.current?.focus({ preventScroll: true });
  }, [editorFocused]);
  // FIX-PRACTICE-UISTATE-1：目录门只驱动占位内容（loading/ready/failed）；
  // 不再保留旧的 catalogDone 一次性闸（brief 相位置真会泄漏到编辑相位）。
  const [creatingClip, setCreatingClip] = useState(false);
  const [clipError, setClipError] = useState("");
  // 586/588：参照卡「放进答题轨」的本地状态（写入结果如实披露，不假装成功）。
  const [prototypeBusy, setPrototypeBusy] = useState(false);
  const [prototypeStatus, setPrototypeStatus] = useState("");
  const [prototypeFailed, setPrototypeFailed] = useState(false);
  // 双保险：连点两下「放入」不得建两个片段/写两遍（state 更新到重渲染之间有窗口）。
  const prototypeInFlightRef = useRef(false);
  const [answerClip, setAnswerClip] = useState<{ clipID: string; trackID: string } | null | undefined>(null);
  const answerClipQueried = useRef("");
  // 575 PRACTICE-STEP-REBIND-1：步号变化时防御性清空绑定与相关本地状态
  // （LessonPanel 已按 step_id 设 key 重挂；本守卫同时保障直接复用同一实例
  // 切换 step 时的语义一致，并用 currentStepIDRef 拦截上一题在途异步回执）。
  const [boundStepID, setBoundStepID] = useState(stepID);
  const currentStepIDRef = useRef(stepID);
  currentStepIDRef.current = stepID;
  if (boundStepID !== stepID) {
    setBoundStepID(stepID);
    setTarget(null);
    setCreatingClip(false);
    setClipError("");
    setSubmitNote("");
    setSubmitting(false);
    setAnswerClip(null);
    setPrototypeBusy(false);
    setPrototypeStatus("");
    setPrototypeFailed(false);
    prototypeInFlightRef.current = false;
  }
  useEffect(() => {
    return () => {
      answerClipQueried.current = "";
    };
  }, [stepID]);
  // FIX-PRACTICE-UISTATE-1：目录三态门（loading 自动退避重试 / ready / failed+重试按钮）。
  // 父层 uiState 就绪即用（不再重复打 /agent/ui/state）；未就绪或目录里缺本步答题轨
  // （入口壳单次取数造成的陈旧快照）时由本门重取——没有目标绑定时才取，避免与
  // 编辑器游标轮询叠加。
  const catalogGate = useAnswerTrackCatalog(uiState, answerTrack, phase !== "brief" && !review && !target, stepID);
  const { catalog, answerTrackRow, ready: catalogReady, gate: catalogState, retry: retryCatalog } = catalogGate;
  // 586/588：参照音符（引擎 StepView.reference_notes，只读；与判分同一份）。
  // 实践二=原型（原音高）；实践三=参照节奏（引擎 pitch 已统一 60=C4 同音占位）。
  const referenceCardKind =
    step.view.kind === "practice2_technique" || step.view.kind === "practice3_reference";
  const referenceNotes = referenceCardKind ? step.view.reference_notes ?? [] : [];
  const referenceVariant: ReferenceCardVariant =
    step.view.kind === "practice3_reference" ? "reference" : "prototype";
  const referenceLabel = referenceVariant === "reference" ? "参照节奏" : "原型";
  // FIX-PRACTICE-UI-2（2026-12-05 用户手测）：目录三态门在 loading 时「放进答题轨」
  // 不能仍可点（旧行为：点了才显示「答题轨目录还在获取中」）。loading/禁用 +
  // 显示第几次自动重试；未就绪≠失败（不给错误样式，失败态才走错误文案）。
  const catalogLoading =
    !catalogReady &&
    catalogState.status === "loading" &&
    phase !== "brief" &&
    !review;
  const catalogLoadingProgress = catalogLoading
    ? { attempt: catalogState.attempt, maxAttempts: ANSWER_CATALOG_MAX_ATTEMPTS }
    : null;

  // 532 E-2 真栈手测缺口：答题轨为空时编辑器无目标可绑，真学生从零写作答会卡死。
  // 「新建片段」= 既有 insert_midi_clip 命令面（契约 §8-D3），窗口优先取本步预置
  // loop_region（拍），缺省按题型（实践三 16 拍、其余 8 拍）。
  const loop = preset?.loop_region;
  const loopUsable = Boolean(preset?.loop_applied) && Array.isArray(loop) && loop.length === 2 && loop[1] > loop[0];
  // 560：有判定窗口的步——新建参数直接取窗口（start=w0、length=w1−w0，不与
  // 上一题的片段重叠）；无窗口的步维持现状（loop 预置或题型缺省）。
  const answerWindow = step.view.answer_window;
  const clipStart = answerWindow ? answerWindow[0] : loopUsable && loop ? loop[0] : 0;
  const clipLength = answerWindow ? answerWindow[1] - answerWindow[0] : loopUsable && loop ? loop[1] - loop[0] : step.view.kind === "practice3_reference" ? 16 : 8;
  // 575：谱面小节号偏移——按窗口起点拍数换算工程小节偏移（例如 4/4 下 [24, 32]
  // → 偏移 6 → 显示第 7、8 小节，与题面一致；不改内核片段数据）。
  // 563：同一换算也用于占位/「新建片段」的 1 基小节号文案——拍号取该步 meter
  // （引擎进题 A2 预置回执 preset.meter），缺省按步种兜底（实践三 2/4、其余 4/4）。
  const beatsPerBar = useMemo(() => {
    const meterMatch = preset?.meter?.match(/^(\d+)\s*\/\s*(\d+)$/);
    if (meterMatch && Number(meterMatch[2]) > 0) {
      const beats = Number(meterMatch[1]) * (4 / Number(meterMatch[2]));
      if (Number.isFinite(beats) && beats > 0) return beats;
    }
    return step.view.kind === "practice3_reference" ? 2 : 4;
  }, [preset?.meter, step.view.kind]);
  const measureNumberOffset = useMemo(() => {
    if (!answerWindow || answerWindow.length < 2 || answerWindow[0] <= 0) return 0;
    return Math.floor(answerWindow[0] / beatsPerBar);
  }, [answerWindow, beatsPerBar]);
  // 563：学生面区间文案（1 基小节号；非整小节窗口附 1 基拍号）。
  const clipRangeLabel = formatBeatRangeLabel(clipStart, clipLength, beatsPerBar);
  // 566 EDITOR-GENERIC-PALETTE-1 A：作答约束由乐局文档声明（StepView.answer_grid /
  // answer_durations 经引擎步配置透传）；缺省十六分网格 + 全时值面板（编辑器通用
  // 缺省），不再按 step kind 硬编码（旧文档无字段=缺省，行为不变）。
  const answerGrid: "eighth" | "sixteenth" = step.view.answer_grid === "eighth" ? "eighth" : "sixteenth";
  const answerDurations = parseAnswerDurations(step.view.answer_durations);

  // 586：新建答题片段抽成独立函数——既有「新建片段」按钮与「把原型放进答题轨」
  // 共用同一条 insert_midi_clip 命令路径（契约 §8-D3，不另造命令面）。
  const createAnswerClip = async (): Promise<ScoreTarget | null> => {
    if (!catalog || !answerTrackRow) {
      // FIX-PRACTICE-UISTATE-1：不再一次性报「ui/state 未就绪」死路——未就绪时
      // 如实说明正在/可以重取；失败态给出具体原因（候选轨名等）并触发一次重取。
      if (catalogState.status === "failed") {
        setClipError(describeCatalogFailure(catalogState, answerTrack));
        retryCatalog();
      } else {
        setClipError("轨道目录还在获取中——正在自动重试，就绪后再点「新建片段」。");
      }
      return null;
    }
    const startedStepID = stepID;
    setCreatingClip(true);
    setClipError("");
    try {
      const response = await invokeAgent({
        tool: "insert_midi_clip",
        args: { track_id: answerTrackRow.trackID, start: clipStart, length: clipLength, time_unit: "beats" },
        confirmed: true,
        source: "ask_vit_webui_lesson"
      });
      if (currentStepIDRef.current !== startedStepID) return null;
      if ((response.status ?? "") !== "ok") {
        setClipError(response.error || `新建片段失败（${response.status || "unknown"}）`);
        return null;
      }
      const clipID = String((response.result ?? {}).clip_id ?? "");
      if (!clipID) {
        setClipError("新建片段回执缺少 clip_id（不假装可编辑）");
        return null;
      }
      const nextTarget: ScoreTarget = {
        projectKey: catalog.projectKey,
        trackID: answerTrackRow.trackID,
        clipID,
        trackName: answerTrackRow.name,
        clipName: ""
      };
      setTarget(nextTarget);
      return nextTarget;
    } catch (error) {
      if (currentStepIDRef.current !== startedStepID) return null;
      setClipError(error instanceof Error ? error.message : String(error));
      return null;
    } finally {
      if (currentStepIDRef.current === startedStepID) {
        setCreatingClip(false);
      }
    }
  };
  const insertAnswerClip = async () => {
    await createAnswerClip();
  };

  // 586/588：一键把参照卡放进答题轨——空轨才写入（新建片段 → insertNotes
  // insert_note×N + 回读核对）；已有内容不覆盖，如实提示「答题轨里已有内容，未改动」。
  const putPrototypeIntoAnswerTrack = async () => {
    if (prototypeInFlightRef.current) return;
    prototypeInFlightRef.current = true;
    setPrototypeBusy(true);
    setPrototypeStatus("");
    setPrototypeFailed(false);
    const startedStepID = stepID;
    try {
      if (referenceNotes.length === 0) {
        setPrototypeFailed(true);
        setPrototypeStatus(`${referenceLabel}未就绪（参照音符表不可用），未写入`);
        return;
      }
      if (target || (answerTrackRow?.clips.length ?? 0) > 0) {
        setPrototypeStatus("答题轨里已有内容，未改动");
        return;
      }
      if (!catalogReady) {
        // FIX-PRACTICE-UISTATE-1：目录未就绪时不走死路——如实说明并让目录门继续重取。
        setPrototypeFailed(true);
        setPrototypeStatus(
          catalogState.status === "failed"
            ? `${describeCatalogFailure(catalogState, answerTrack)}。请点「重新获取轨道目录」后再放进答题轨。`
            : "答题轨目录还在获取中（正在自动重试）——稍后再点「放进答题轨」。"
        );
        return;
      }
      const created = await createAnswerClip();
      if (currentStepIDRef.current !== startedStepID) return;
      if (!created) {
        setPrototypeFailed(true);
        setPrototypeStatus("新建答题片段失败，未写入（原因见上方提示）");
        return;
      }
      const bridge = createAgentScoreBridge({ clipID: created.clipID, trackID: created.trackID });
      const insertNotes = bridge.insertNotes;
      if (!insertNotes) {
        setPrototypeFailed(true);
        setPrototypeStatus("写入缝不可用（谱面桥不支持插入音符），未写入");
        return;
      }
      const result = await insertNotes.call(
        bridge,
        referenceNotes.map((note) => ({ pitch: note.pitch, start: note.start_beats, length: note.duration_beats }))
      );
      if (currentStepIDRef.current !== startedStepID) return;
      if (!result.ok) {
        setPrototypeFailed(true);
        setPrototypeStatus(`${referenceLabel}写入失败：${result.error}`);
        return;
      }
      setPrototypeStatus(`已把${referenceLabel}放进答题轨（${referenceNotes.length} 个音）。`);
    } finally {
      prototypeInFlightRef.current = false;
      setPrototypeBusy(false);
    }
  };

  // 编辑器绑定：ui/state 轨道目录里找该步答题轨的首个 MIDI clip；没有=等「新建片段」。
  // FIX-PRACTICE-UISTATE-1：占位内容由目录门三态驱动，本 effect 只管绑定，不再写
  // 一次性 catalogDone（那会把 brief 相位的「已就绪」泄漏到编辑相位）。
  useEffect(() => {
    if (phase === "brief" || review) return;
    if (target || !catalog || !answerTrackRow) return;
    // 560：有判定窗口的步按 [w0,w1) 选片段（与目录顺序无关；回看/重做沿用同一
    // 绑定——本 effect 按 step.view 的窗口走）；无窗口的步维持现状（首个片段）。
    const resolved = (() => {
      if (answerWindow) {
        const clip = clipForWindow(answerTrackRow, answerWindow[0], answerWindow[1]);
        return clip ? targetFor(catalog, answerTrackRow, clip.clipID) : null;
      }
      return answerTrackRow.clips.length > 0 ? targetFor(catalog, answerTrackRow, answerTrackRow.clips[0].clipID) : null;
    })();
    if (resolved) setTarget(resolved);
  }, [catalog, answerTrackRow, phase, review, target, answerWindow]);

  // 562：进入实践步（编辑相位）查一次本题答题片段——GET /agent/lesson/answer_clip
  // （引擎按步 AnswerTrack+JudgeWindow 从内核轨面找；真实链路上影子 ui/state 片段
  // 行只有秒无拍键，560 的按窗口挑片段在刷新/重进步后不可达，这条是绑定主数据源）。
  // found → 记下 clip_id/track_id（目录里出现该片段即绑定，见下一 effect）；没找到
  // 或接口不可用 → undefined，落回既有 uiState 匹配与「新建片段」占位（560 的新建
  // 回执直接绑定语义不变）。每步只查一次（ref 防目录轮询重放）。
  useEffect(() => {
    if (phase === "brief" || review || target) return;
    if (!answerWindow || !catalog || !answerTrackRow) return;
    if (answerClip !== null || answerClipQueried.current === stepID) return;
    const queriedStepID = stepID;
    answerClipQueried.current = queriedStepID;
    // 无 cleanup/alive 守卫：目录轮询（ui/state 数秒一次）会让本 effect 频繁
    // 重跑——cleanup 会把在途回执的处理函数杀掉，而 once-ref 又拦住重查，回执
    // 永远落不了地（562 首轮 e2e 实证）。575 改以 currentStepIDRef 校验步号：
    // 同一步目录轮询不打断在途回执，跨步切换后的过期回执则被丢弃。
    void lessonAnswerClip(identity, queriedStepID)
      .then((receipt) => {
        if (currentStepIDRef.current !== queriedStepID) return;
        if (receipt.ok && receipt.found && receipt.clip_id) {
          setAnswerClip({ clipID: receipt.clip_id, trackID: receipt.track_id ?? "" });
        } else {
          setAnswerClip(undefined);
        }
      })
      .catch(() => {
        if (currentStepIDRef.current !== queriedStepID) return;
        setAnswerClip(undefined);
      });
  }, [phase, review, target, answerWindow, catalog, answerTrackRow, identity, stepID, answerClip]);

  // 562：answer_clip 命中且目录里出现该片段 → 建目标绑定（影子行的 id/clip_id/
  // track_id 身份键足以建 ScoreTarget，无需拍键；目录滞后的刷新场景等下一次
  // uiState 到达补绑）。answer 轨优先，fallback 其它轨（理论不发生：读缝按答题
  // 轨找的 clip）。
  useEffect(() => {
    if (!answerClip || target || !catalog) return;
    const track =
      catalog.tracks.find((row) => row.name === answerTrack && row.clips.some((clip) => clip.clipID === answerClip.clipID)) ??
      catalog.tracks.find((row) => row.clips.some((clip) => clip.clipID === answerClip.clipID));
    if (track) {
      setTarget(targetFor(catalog, track, answerClip.clipID));
    }
  }, [answerClip, target, catalog, answerTrack]);

  const judgment = feedback.practice?.judgment ?? null;
  const snapshot = feedback.practice?.snapshot ?? null;
  const softReviewID = feedback.practice?.soft_review_id ?? "";
  const outcome = feedback.practice?.outcome ?? null;
  // 606 S3a：「听听我写的」返听按钮的可用性——编辑相位且有答题片段/已绑定目标才可听；
  // 否则禁用并给一句人话说明（不放假按钮；不渲染 wav）。
  const auditionReady = !review && phase !== "brief" && Boolean(target || answerClip?.clipID);
  const auditionDisabledReason = review
    ? "复习相位只读——退出回顾后才能返听。"
    : phase === "brief"
      ? "先进入实践相位并写入答题片段，再来听自己写的。"
      : auditionReady
        ? ""
        : "先在谱面上写一个片段（或点「新建片段」），再来听自己写的。";

  return (
    <div className="lesson-step" data-lesson-step-kind={step.view.kind} data-lesson-step-phase={phase}>
      <h4 className="lesson-step-title">{step.view.title ?? "实践"}</h4>
      {review ? <span className="lesson-review-badge" data-lesson-review-badge>回顾模式（只读）</span> : null}
      {/* 555（合入前修正）：题面在步面顶部、各相位分支之前，只渲染一次——
          brief / rhythm / pitch / review 都能看到，学生点「开始作答」前即见题目；
          exercise 缺席不渲染。编辑提示行仍只在编辑相位出现（见下方编辑器容器）。 */}
      <ExerciseStatement exercise={step.view.exercise} />
      {/* 593 PRACTICE3-LISTEN-RHYTHM-USE-1（用户现场判定）：实践三参照区**先**
          放《三十里铺》前两句原旋律试听（听原曲），**后**放参照节奏卡（写作用，
          卡片不含试听按钮）。路径=引擎 reference_melody_audio_path（固定 ref 经
          材料音频映射解析）；缺席=如实「试听未就绪（缺少渲染件）」不出假按钮。
          与节奏表披露解耦：节奏 seed 缺席时仍可听原曲。 */}
      {step.view.kind === "practice3_reference" ? (
        <div className="lesson-reference-melody" data-lesson-reference-melody>
          {step.view.reference_melody_audio_path ? (
            <MaterialAudition
              title="试听：《三十里铺》前两句（原旋律）"
              audioFilePath={step.view.reference_melody_audio_path}
              materialID="reference-sanshilipu-melody-v2"
              clickEnabled={step.view.click_enabled}
              clickLocked={step.view.click_locked}
            />
          ) : (
            <p className="lesson-reference-melody-missing" data-lesson-reference-melody-missing>
              试听未就绪（缺少渲染件）
            </p>
          )}
        </div>
      ) : null}
      {/* 586/588/593：参照卡（只读参照音符 + 判分口径 + 一键放进答题轨）。
          实践二=原型卡；实践三=参照节奏卡（八小节 22 音，只用于放进答题轨写作，
          卡内无试听入口——试听位只有上面的原旋律）。引擎 reference_notes 缺席=
          不渲染（fail-honest）；音符与判分同源。 */}
      {referenceCardKind ? (
        <PrototypeCard
          variant={referenceVariant}
          notes={referenceNotes}
          busy={prototypeBusy || creatingClip}
          canInsert={!review}
          catalogLoading={catalogLoadingProgress}
          // FIX-PRACTICE3-REFERENCE-TEXT-1：实践三参照卡改文字题面——文字来自
          // StepView.exercise.task（design/document s18，内容线维护；缺席=卡内静态回退）。
          referenceTask={referenceVariant === "reference" ? step.view.exercise?.task ?? "" : ""}
          status={prototypeStatus}
          statusFailed={prototypeFailed}
          onInsert={() => void putPrototypeIntoAnswerTrack()}
        />
      ) : null}
      {phase === "brief" ? (
        <div className="lesson-brief" data-lesson-brief>
          <p className="lesson-step-note">
            两步作答：先写节奏（所有音同一音高），再拖动改音高；在谱面上直接编辑；每次提交留一份快照（不删除）。硬条件不过会停在本步。
          </p>
          <button type="button" className="v5-btn v5-btn--primary" data-lesson-continue disabled={busy || review} onClick={onContinue}>
            开始作答
          </button>
        </div>
      ) : null}
      {phase === "technique" ? (
        <div className="lesson-techniques" data-lesson-techniques>
          {/* 586：只渲染前三种可选手法（第 4 项 P3 前不启用，不再渲染死选项）。 */}
          {TECHNIQUES.map((item) => (
            <label key={item.key} className="lesson-technique">
              <input
                type="radio"
                name="lesson-technique"
                data-lesson-technique={item.key}
                disabled={busy || review}
                checked={technique === item.key}
                onChange={() => onTechniqueChange(item.key)}
              />
              {item.label}
            </label>
          ))}
        </div>
      ) : null}
      {phase !== "brief" ? (
        <div className="lesson-practice-editor" data-lesson-practice-editor-present="true">
          {!review ? (
            <p className="lesson-editor-hint" data-lesson-editor-hint>
              休止符是还没写的时间。选好时值，在谱上点一下就落一个音，落点处的休止会被替换；写错用橡皮擦掉或拖动。
            </p>
          ) : null}
          {review ? (
            <SnapshotReviewPanel identity={identity} stepID={step.view.step_id} refreshKey={0} />
          ) : target ? (
            // 581 SCORE-FOCUS-MODE-1：编辑器卡片（标题 + 放大/关闭）包住同一个面板实例。
            // 浮层=卡片定位切到 position:fixed（lesson.css），实例与 DOM 不搬家；
            // 聚焦时谱面宽度上限放宽到 SCORE_FOCUS_MAX_RENDER_WIDTH（流内仍 1200）。
            // 占位块在浮层期间保留卡片原高度，对话流滚动位置不被改写。
            <>
              <div className="lesson-editor-card" data-lesson-editor-card data-lesson-editor-focus={editorFocused ? "true" : "false"} ref={editorCardRef}>
                <div className="lesson-editor-card-head" data-lesson-editor-card-head>
                  <span className="lesson-editor-card-title" data-lesson-editor-card-title>
                    {editorFocused ? "谱面编辑器（放大）" : "谱面编辑器"}
                  </span>
                  {editorFocused ? (
                    <button
                      type="button"
                      className="v5-btn v5-btn--secondary lesson-editor-card-toggle"
                      data-lesson-editor-focus-close
                      title="关闭放大（Esc）"
                      onClick={closeEditorFocus}
                    >
                      关闭
                    </button>
                  ) : (
                    <button
                      type="button"
                      className="v5-btn v5-btn--secondary lesson-editor-card-toggle"
                      data-lesson-editor-maximize
                      ref={editorMaximizeRef}
                      title="放大谱面（覆盖整个窗口，Esc 关闭）"
                      aria-label="放大谱面"
                      onClick={openEditorFocus}
                    >
                      放大
                    </button>
                  )}
                </div>
                <div className="lesson-editor-card-body" data-lesson-editor-card-body>
                  {/* 566：任务网格/允许时值由乐局文档 answer 块声明（StepView
                      answer_grid/answer_durations 透传）；无声明=十六分网格+
                      全时值面板（编辑器通用缺省）。不再按步种名硬编码。
                      575：key 含步号且传 measureNumberOffset 使谱面小节号与题面窗口一致。 */}
                  <ScoreWorkbenchPanel key={`${stepID}:${target.clipID}`} ref={panelRef} initialModel={defaultScoreModel()} kernelFactory={createAgentScoreBridge} target={target} targetValid grid={answerGrid} allowedDurations={answerDurations} measureNumberOffset={measureNumberOffset} maxRenderWidth={editorFocused ? SCORE_FOCUS_MAX_RENDER_WIDTH : undefined} />
                </div>
              </div>
              {editorFocused ? (
                <div className="lesson-editor-card-spacer" data-lesson-editor-spacer style={{ height: `${editorSpacerHeight}px` }} aria-hidden="true" />
              ) : null}
            </>
          ) : (
            <div className="lesson-editor-placeholder" data-lesson-editor-placeholder>
              {catalogReady ? (
                <>
                  {/* 563：有判定窗口的步按 1 基小节号说清本题范围（与题面同单位，
                      不出现 0 基拍号「第 16–24 拍」误当小节）；无窗口的步沿用答题
                      轨措辞，按钮仍给 1 基区间。 */}
                  <p data-lesson-new-clip-hint>
                    {answerWindow
                      ? `本题的${clipRangeLabel}还没有片段——新建后即可在谱面上写节奏与音高。`
                      : `答题轨（${answerTrack}）上还没有 MIDI 片段——新建后即可在谱面上写节奏与音高。`}
                  </p>
                  <button
                    type="button"
                    className="v5-btn v5-btn--primary"
                    data-lesson-new-clip
                    disabled={busy || creatingClip}
                    onClick={() => void insertAnswerClip()}
                  >
                    {creatingClip ? "新建中…" : `新建片段（${clipRangeLabel}）`}
                  </button>
                  {clipError ? <p className="lesson-editor-error" data-lesson-new-clip-error>{clipError}</p> : null}
                </>
              ) : catalogState.status === "loading" ? (
                // FIX-PRACTICE-UISTATE-1：未就绪=loading（自动退避重试），不是错误。
                <div data-lesson-catalog-loading data-lesson-catalog-attempt={catalogState.attempt}>
                  <p data-lesson-catalog-loading-text>正在获取轨道目录…</p>
                  <p className="lesson-editor-hint" data-lesson-catalog-loading-note>
                    目录还没就绪，正在自动重试（第 {catalogState.attempt}/{ANSWER_CATALOG_MAX_ATTEMPTS} 次）；不会卡住，就绪后这里会出现「新建片段」。
                  </p>
                </div>
              ) : (
                // 只有明确失败（请求连续失败 / 多次重试后仍无 / 目录构造失败）才给错误 + 重试按钮。
                <div data-lesson-catalog-error data-lesson-catalog-error-kind={catalogState.kind}>
                  <p className="lesson-editor-error" data-lesson-catalog-error-text>
                    {describeCatalogFailure(catalogState, answerTrack)}。
                  </p>
                  {catalogState.kind === "missing_track" ? (
                    <p className="lesson-editor-hint" data-lesson-catalog-candidates>
                      轨道目录里当前有：{catalogState.candidates.length > 0 ? catalogState.candidates.join("、") : "（没有任何轨道）"}
                    </p>
                  ) : null}
                  <button
                    type="button"
                    className="v5-btn v5-btn--primary"
                    data-lesson-catalog-retry
                    disabled={busy}
                    onClick={retryCatalog}
                  >
                    重新获取轨道目录
                  </button>
                </div>
              )}
            </div>
          )}
          {/* FIX-PRACTICE-UI-2（2026-12-05 用户手测）：软条件评议区移到「谱例下面、
              说明/提交/下一题行上面」——紧接实践编辑器卡（含「写入内核…」底栏）之后
              的第一块回复区，离底栏最近；不再排在提交区/条件/快照之后。评议只记录、
              不拦路（A7）；DOM 顺序由 steps.softreview.test.tsx 钉住。 */}
          {softReviewID ? (
            <SoftReviewRegion
              reviewID={softReviewID}
              busy={busy}
              chosen={feedback.softReviewChoice ?? ""}
              onChoice={(choice) => onSoftReviewChoice(softReviewID, choice)}
            />
          ) : null}
          <div className="lesson-explanation">
            <label>
              说明（可选，交给软条件评议）：
              <input type="text" data-lesson-explanation value={explanation} disabled={busy || review} onChange={(event) => onExplanationChange(event.target.value)} />
            </label>
          </div>
          <button
            type="button"
            className="v5-btn v5-btn--primary"
            data-lesson-submit-practice={phase}
            disabled={busy || review || submitting || (step.view.kind === "practice2_technique" && !technique)}
            onClick={() => void handleSubmitPracticeWithWrite()}
          >
            提交本步（{phase === "rhythm" ? "节奏" : phase === "pitch" ? "音高" : "手法"}）
          </button>
          {/* 555：canceled/failed 不提交——按钮旁一行说明；applied/clean 不渲染。 */}
          {submitNote ? (
            <p className="lesson-submit-note" data-lesson-submit-note>
              {submitNote}
            </p>
          ) : null}
          {/* 606 S3a：实践后返听答题轨 MIDI（DAW 工程轨+乐器+FX+transport；不产/不播 wav）。 */}
          <PracticeAuditionButton
            identity={identity}
            stepID={stepID}
            disabled={busy || !auditionReady}
            disabledReason={auditionDisabledReason}
          />
        </div>
      ) : null}
      {judgment && outcome === "retry" ? (
        <div className="lesson-conditions" data-lesson-conditions>
          <div className="lesson-conditions-title">硬条件未过（停在本步，可改后重新提交）：</div>
          {judgment.conditions.map((condition) => (
            <div key={condition.id} className="lesson-condition" data-lesson-condition data-lesson-condition-pass={condition.pass ? "true" : "false"}>
              {condition.pass ? "✓" : "✗"} {condition.phrase || condition.id}
              {condition.fact ? <span className="lesson-condition-fact">（事实：{condition.fact}）</span> : null}
            </div>
          ))}
        </div>
      ) : null}
      {outcome === "phase_advanced" ? <div className="lesson-phase-advanced" data-lesson-phase-advanced>节奏过——开始改音高。</div> : null}
      {outcome === "node_done" ? (
        <div className="lesson-result-banner" data-lesson-result="passed">
          本题通过。
          {feedback.nextStep ? (
            <button type="button" className="v5-btn v5-btn--primary" data-lesson-next-step disabled={busy || review} onClick={onNextStep}>
              进入下一题
            </button>
          ) : null}
        </div>
      ) : null}
      {snapshot ? (
        <div className="lesson-snapshot-toast" data-lesson-snapshot-toast={snapshot.seq}>
          第 {snapshot.seq} 份快照已记录（{snapshot.snapshot_id}）——提交 N 次有 N 份，可回看。
        </div>
      ) : null}
      {onRedo ? <StepRedoAction onRedo={onRedo} /> : null}
    </div>
  );
}

/* ---------------------------- 软条件评议区（A7） ---------------------------- */

export function SoftReviewRegion({
  reviewID,
  busy,
  chosen,
  onChoice
}: {
  reviewID: string;
  busy: boolean;
  chosen: string;
  onChoice: (choice: string) => void;
}) {
  return (
    <div className="lesson-soft-review" data-lesson-soft-review={reviewID} data-lesson-soft-review-status={chosen ? "recorded" : "pending"}>
      <div className="lesson-soft-review-title">软条件评议（排队中——评议只记录，不拦路）</div>
      <div className="lesson-soft-review-actions" data-lesson-continue-choice>
        <button type="button" className="v5-btn v5-btn--secondary" data-lesson-continue-keep-opinion disabled={busy || Boolean(chosen)} onClick={() => onChoice("keep_opinion")}>
          保留我的观点
        </button>
        <button type="button" className="v5-btn v5-btn--secondary" data-lesson-continue-proceed disabled={busy || Boolean(chosen)} onClick={() => onChoice("proceed")}>
          同意并继续
        </button>
        <span className="lesson-soft-review-note">理由输入待 A-4 定形（占位禁用）：</span>
        <input type="text" data-lesson-soft-review-reason disabled placeholder="理由（待软条件评议卡定形后开放）" />
      </div>
    </div>
  );
}

/* ---------------------------- 成曲单版（S19，YuE2；FIX-S19-YUE2-SINGLE-1） ---------------------------- */

// FIX-S19-YUE2-SINGLE-1（2026-12-05 用户裁定）：S19 从本地 A/B 两版 MIDI 音色
// 改为把学员八小节交 YuE2 生成**一条**成曲。旧 A/B 试听位与偏好选择全部下线
// （Go 侧 versions/version_a/version_b 与 preference 字段已删）。
// 生成是**同步** POST versions/prepare（两段生成可能数十秒到数分钟；无 job_id /
// 无 progress 轮询），在飞期间显示「生成中」并可经 versions/cancel 取消；成功=
// 一条音频播放；失败=如实错误 + 重试（不拿旧版/第二条冒充）。
function versionDurationText(asset: VersionAsset | undefined): string {
  const seconds = asset?.duration_seconds;
  if (typeof seconds !== "number" || !Number.isFinite(seconds) || seconds <= 0) return "";
  return `时长 ${Math.round(seconds)} 秒`;
}

export function FinalStep({
  step,
  busy,
  status,
  preparing,
  cancelling,
  error,
  listening,
  listened,
  onGenerate,
  onCancel,
  onListened,
  onContinue,
  onRedo,
  variant = "panel"
}: {
  step: ActiveStep;
  busy: boolean;
  status: VersionsStatusReceipt | null;
  preparing: boolean;
  cancelling: boolean;
  error: { code: string; message: string } | null;
  /** 「我听过了」记录请求在飞（POST preference preferred="listened"）。 */
  listening: boolean;
  /** 「我听过了」已记录（服务端 result=passed；随后推进 s20）。 */
  listened: boolean;
  onGenerate: () => void;
  onCancel: () => void;
  onListened: () => void;
  onContinue: () => void;
  /** FIX-LESSON-REVIEW-ENTRY-1：completed/review 步的重做（容器走 enter_step redo）。 */
  onRedo?: () => void;
  /**
   * 534-D6B S1：会话面变体——只 suppress 可见 h4 标题（步标题只进节点
   * aria-label / 圆点无障碍名），其余锚点与结构逐字同面板；默认 "panel"
   * 渲染零变化。
   */
  variant?: "panel" | "conversation";
}) {
  const phase = step.view.phase ?? "brief";
  // 533-D4：只有 review 只读；redo 可编辑（重做成曲可再生成）。
  const review = step.mode === "review";
  // 服务端回执是唯一就绪态权威（ready=单版 state==ready ∧ non_silent 的服务端
  // 解禁信号；前端零推导）。
  const version = status?.version;
  const versionReady = Boolean(status?.ready === true && version?.state === "ready" && version.audio_file_path);
  // stale（source_fresh=false）=答题轨已变：给「重新生成」（旧版不自动替换）。
  const versionsStale = Boolean(status?.exists && status.ready && !status.source_fresh);
  // 失败面优先级：本次生成请求的现场错误 > status.last_error > 资产自身 failure。
  // versions_cancelled=用户主动取消（不是失败态）。
  const failure =
    error ??
    (status?.last_error && status.last_error.code !== "versions_cancelled" ? status.last_error : null) ??
    (version?.state === "failed"
      ? { code: "yue_generation_failed", message: version.failure ?? "YuE2 生成失败（原因未披露）" }
      : null);
  const cancelled = !preparing && !versionReady && (error?.code === "versions_cancelled" || status?.last_error?.code === "versions_cancelled");
  // 取消不是失败：versions_cancelled 不渲染错误面（只给「已取消，可重新生成」）。
  const shownFailure = versionReady || failure?.code === "versions_cancelled" ? null : failure;
  // FIX-S19-YUE2-SINGLE-1（2026-12-05 用户手测）：按钮置灰必须给可见原因——
  //   review = 回看只读（重做 s19 后可再生成）；busy = 加载/其他动作在飞；
  //   source_empty = 答题三窗口为空（Go 可读 message + 去答题三写八小节提示）。
  // 只在**本次**生成失败时按 source_empty 禁用（status.last_error 是跨请求游标，
  // 若也禁用会让学生写完答题三回来仍无法重试；此处只解释不禁用）。
  const sourceEmptyBlocked = !versionReady && error?.code === "versions_source_empty";
  const actionBlocked = review || busy || sourceEmptyBlocked;
  const disabledReason = review
    ? { kind: "review" as const, text: "回看只读：重做 s19 后可重新生成。" }
    : busy
      ? { kind: "busy" as const, text: "加载生成状态中…" }
      : sourceEmptyBlocked
        ? {
            kind: "source_empty" as const,
            text: `${(error?.message ?? "").trim() || "答题三窗口为空——没有可生成的成曲内容。"} 去写答题三（实践三 s18）：写满八小节后再回来生成。`
          }
        : null;
  // 原因只在真的有禁用动作时出现：brief 的「继续」；versions 的生成/重试/重新生成。
  const showDisabledReason = disabledReason !== null && (phase === "brief" || (!preparing && (!versionReady || versionsStale)));
  return (
    <div className="lesson-step" data-lesson-step-kind={step.view.kind} data-lesson-step-phase={phase}>
      {variant === "panel" ? <h4 className="lesson-step-title">{step.view.title ?? "成曲生成"}</h4> : null}
      {phase === "brief" ? (
        <div className="lesson-brief" data-lesson-brief>
          <p className="lesson-step-note">用你写的八小节交给 YuE2 生成一条成曲；生成可能需数十秒到数分钟，完成后在这里完整听一遍。生成失败会如实报告，不拿旧版冒充。</p>
          <button type="button" className="v5-btn v5-btn--primary" data-lesson-continue disabled={busy || review} onClick={onContinue}>
            继续（进入生成）
          </button>
          {showDisabledReason && disabledReason ? (
            <p className="lesson-versions-disabled-reason" data-lesson-versions-disabled-reason={disabledReason.kind}>
              {disabledReason.text}
            </p>
          ) : null}
        </div>
      ) : null}
      {phase === "versions" ? (
        <div className="lesson-versions" data-lesson-versions>
          {showDisabledReason && disabledReason ? (
            <p className="lesson-versions-disabled-reason" data-lesson-versions-disabled-reason={disabledReason.kind}>
              {disabledReason.text}
            </p>
          ) : null}
          {preparing ? (
            // 生成中：同步 prepare 在飞；无进度百分比（Go 无 progress 端点），给
            // 不确定性文案 + 可点取消（不受 busy 禁用——取消正是 busy 期动作）。
            <div className="lesson-versions-preparing" data-lesson-versions-generating>
              <span data-lesson-versions-progress>
                YuE2 正在生成一条成曲…（两段生成，约需数十秒到数分钟）
              </span>
              <button
                type="button"
                className="v5-btn v5-btn--secondary"
                data-lesson-versions-cancel
                disabled={review || cancelling}
                onClick={onCancel}
              >
                {cancelling ? "取消中…" : "取消生成"}
              </button>
            </div>
          ) : versionReady && version ? (
            <>
              <div className="lesson-version" data-lesson-version="single" data-lesson-version-ready="true">
                <b>YuE2 成曲</b>
                <span
                  className="lesson-version-audition"
                  data-lesson-version-audition="single"
                  data-lesson-version-audition-ready="true"
                >
                  <MaterialAudition
                    title="YuE2 生成成曲试听"
                    audioFilePath={version.audio_file_path ?? ""}
                    materialID="version_single"
                    legacy
                  />
                </span>
                {versionDurationText(version) ? (
                  <span className="lesson-version-meta" data-lesson-version-meta>
                    {versionDurationText(version)}
                  </span>
                ) : null}
              </div>
              {review ? (
                <span className="lesson-versions-note" data-lesson-versions-review>
                  回看（只读）：成曲已生成，可播放回听；「我听过了」只在当前步可记。
                </span>
              ) : (
                <div className="lesson-versions-listened-row" data-lesson-versions-listened-row>
                  <button
                    type="button"
                    className="v5-btn v5-btn--primary"
                    data-lesson-versions-listened
                    data-lesson-versions-listened-recorded={listened ? "true" : "false"}
                    disabled={listening || listened}
                    onClick={onListened}
                  >
                    {listened ? "已记录：我听过了" : listening ? "记录中…" : "我听过了，继续"}
                  </button>
                  <span className="lesson-versions-note" data-lesson-versions-listened-note>
                    {listened ? "已记录「听过一版」，课程会进入收局。" : "完整听一遍后点这里；失败/取消不会记录。"}
                  </span>
                </div>
              )}
              {versionsStale ? (
                <>
                  <span className="lesson-versions-note" data-lesson-versions-stale>
                    答题轨内容已变化——可重新生成；旧版不会自动替换。
                  </span>
                  <button
                    type="button"
                    className="v5-btn v5-btn--primary"
                    data-lesson-versions-generate
                    disabled={actionBlocked}
                    onClick={onGenerate}
                  >
                    重新生成
                  </button>
                </>
              ) : null}
            </>
          ) : (
            <>
              {cancelled ? (
                <span className="lesson-versions-note" data-lesson-versions-cancelled>
                  已取消生成，可重新生成。
                </span>
              ) : null}
              {shownFailure ? (
                <span className="lesson-versions-error" data-lesson-versions-error={shownFailure.code}>
                  生成失败（{shownFailure.code}）：{shownFailure.message}
                </span>
              ) : null}
              <button
                type="button"
                className="v5-btn v5-btn--primary"
                data-lesson-versions-generate
                disabled={actionBlocked}
                onClick={onGenerate}
              >
                {shownFailure ? "重试生成" : "生成 YuE2 成曲"}
              </button>
              {!shownFailure && !cancelled ? (
                <span className="lesson-versions-note" data-lesson-versions-note>
                  用你写的八小节生成一条 YuE2 成曲；生成完在这里试听。
                </span>
              ) : null}
            </>
          )}
        </div>
      ) : null}
      {onRedo ? <StepRedoAction onRedo={onRedo} /> : null}
    </div>
  );
}

/* ---------------------------- 收局（S20/E9） ---------------------------- */

export function ClosingStep({
  step,
  busy,
  projectName,
  onProjectNameChange,
  onClose,
  lessonSaved,
  summary,
  variant = "panel"
}: {
  step: ActiveStep;
  busy: boolean;
  projectName: string;
  onProjectNameChange: (value: string) => void;
  onClose: () => void;
  lessonSaved: boolean;
  summary: LessonSummary | null;
  /**
   * 534-D6B S2：会话面变体——只 suppress 可见 h4 标题（步标题只进节点
   * aria-label / 圆点无障碍名），其余锚点与结构逐字同面板；默认 "panel"
   * 渲染零变化。
   */
  variant?: "panel" | "conversation";
}) {
  // 533-D4：只有 review 只读；redo 可编辑（重做收局可再命名/保存）。
  const review = step.mode === "review";
  return (
    <div className="lesson-step" data-lesson-step-kind={step.view.kind}>
      {variant === "panel" ? <h4 className="lesson-step-title">{step.view.title ?? "收局"}</h4> : null}
      <div className="lesson-closing">
        <label>
          工程命名：
          <input type="text" data-lesson-project-name value={projectName} disabled={busy || review || lessonSaved} onChange={(event) => onProjectNameChange(event.target.value)} />
        </label>
        <button type="button" className="v5-btn v5-btn--primary" data-lesson-close disabled={busy || review || lessonSaved} onClick={onClose}>
          保存并结课
        </button>
        {lessonSaved ? <span className="lesson-saved-badge" data-lesson-saved>已保存并结课。</span> : null}
      </div>
      {summary ? (
        <div className="lesson-closing-summary" data-lesson-closing-summary>
          <SummaryTable summary={summary} />
        </div>
      ) : null}
    </div>
  );
}

