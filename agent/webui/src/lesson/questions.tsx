// 520 LESSON-PANEL-1：题型交互组件（契约 §2）。
// - ChoiceQuestion：选择题四变体共用（听一段/听辨两条/看谱/听+拍点）——
//   变体差异只在材料呈现与徽标，作答面统一（选项键）。
// - ScoreClickQuestion：谱面点选（写侧）——E14 片段谱面 + 逐音点击靶
//   （data-lesson-score-click-target={ordinal}，1 基 SegmentNotes 序），
//   已点集合以 508 emphasis 通道呈现（琥珀系，与讲解高亮同一图层）。
// - ScoreCardView：材料片段只读谱面（E14 → renderScoreInto）。
// - MaterialAuditionButton：518（W-4）未合入的禁用占位——播放/停止不可用、
//   区间与 listen_gate 如实披露（fail-honest，不伪装可用）。
// 呈现纪律（契约 §8-G2）：payload.answer / payload.click_ordinals 不渲染、
// 不进 DOM、不进任何 data-* 属性。

import { useEffect, useMemo, useRef, useState } from "react";
import { renderScoreInto, type EmphasisTarget } from "../scoreworkbench/render";
import type { ScoreModel } from "../scoreworkbench/model";
import { clickAnchors, materialScoreModel, ordinalsToEmphasis } from "./scoreSupport";
import { MaterialAudition } from "../audioPlayer/MaterialAudition";
import { lessonMaterialScore, type LessonIdentity } from "./lessonApi";
import type { MaterialScoreNote, PayloadMaterial, QuestionPayload } from "./types";

export function promptText(payload: QuestionPayload): string {
  return payload.prompt;
}

// 601 LESSON-MATERIAL-LABELS-1：材料/试听/讲解片段小节范围 → 学生面 1 基文案。
// 依据：课程文档/题库/读数的 bars 是 0 基闭区间，且读数 index 与页面小节号一致、
// 弱起小节可以为 0（agent/internal/lessonbank/readings.go:129；585 卡已核）——
// 弱起小节不占页号。因此只转换 bars[0]===0 的弱起窗：
//   bars[1]===0 → 「弱起小节」；bars[1]>=1 → 「第 1–bars[1] 小节」。
// 非 0 起点窗口保持现状显示（当前数据没有非 0 起点的弱起用例，不做未验证的 +1；
// 有意的保守边界——待引擎暴露 pickup_beats 后再统一权威换算）。
// titled=带「第」的文案（讲解片段旗/材料标题/试听标题）；plain=沿用现状的无「第」
// 文案（试听控件 range、材料 meta）。
export type MaterialBarsLabel = { titled: string; plain: string };

export function formatMaterialBarsLabel(bars: readonly number[]): MaterialBarsLabel {
  const start = Number(bars[0]);
  const end = Number(bars[1]);
  if (start === 0) {
    if (end === 0) {
      return { titled: "弱起小节", plain: "弱起小节" };
    }
    return { titled: `第 1–${end} 小节`, plain: `第 1–${end} 小节` };
  }
  return { titled: `第 ${start}–${end} 小节`, plain: `${start}–${end} 小节` };
}

/* ---------------------------- 材料呈现 ---------------------------- */

export function MaterialAuditionButton({ material }: { material: PayloadMaterial }) {
  // 533-D5：题目材料试听接真实 audition 端点（audio_file_path 来自 E7 载荷，
  // lessonbank 530 已映射）；缺失=「试听未就绪」如实禁用，不假装可播。
  // 声音统一由内核出（A4 红线）。
  // 592 LESSON-AUDITION-BARS-1：载荷带 start_seconds/duration_seconds（引擎按
  // 题面小节窗换算）时原样透传——试听只放题面区间，不再整条；字段缺席=
  // 引擎无法可靠换算（fail-honest），控件维持整条播放（不前端口算区间）。
  // 601：材料小节范围 1 基显示（弱起窗 [0,x] → 第 1–x 小节，不出现「第 0」）。
  const range = `试听 ${formatMaterialBarsLabel(material.bars).plain}`;
  return (
    <span className="lesson-audition" data-lesson-audition={material.ref}>
      {material.audio_file_path ? (
        <MaterialAudition
          title={range}
          audioFilePath={material.audio_file_path}
          materialID={material.ref}
          startSeconds={material.start_seconds}
          durationSeconds={material.duration_seconds}
          clickEnabled={material.click}
          clickLocked={material.click_locked}
        />
      ) : (
        <button
          type="button"
          className="v5-btn v5-btn--secondary"
          data-lesson-audition-play
          data-lesson-audition-missing={material.ref}
          disabled
          title="试听未就绪：该材料没有音频映射（内核不出声，如实披露）"
        >
          {range}（试听未就绪）
        </button>
      )}
      {material.listen_gate ? (
        <span className="lesson-audition-gate" data-lesson-audition-gate={material.listen_gate}>
          材料门：{material.listen_gate}
        </span>
      ) : null}
    </span>
  );
}

export function MaterialAuditionList({ materials }: { materials: PayloadMaterial[] }) {
  if (materials.length === 0) return null;
  return (
    <div className="lesson-materials" data-lesson-materials>
      {materials.map((material, index) => (
        <span key={`${material.ref}-${material.bars[0]}`} className="lesson-material" data-lesson-material-role={materials.length > 1 ? (index === 0 ? "甲" : index === 1 ? "乙" : `条${index + 1}`) : ""}>
          {materials.length > 1 ? <b className="lesson-material-role">{materials.length > 1 && index === 0 ? "甲" : index === 1 ? "乙" : `条${index + 1}`}</b> : null}
          <MaterialAuditionButton material={material} />
        </span>
      ))}
    </div>
  );
}

// 材料片段只读谱面（E14 读数 → ScoreModel → renderScoreInto）。
// highlightOrdinals：E3 highlight.kind=ordinals（讲解高亮）——组件内部拿
// 到读数后换算 emphasis 目标（ordinals=SegmentNotes 序，1 基）；未命中数
// data-lesson-emphasis-unmatched 如实披露（题库/读数不一致显形）。
//
// FIX-PRACTICE-UI-2（2026-12-05）：材料身份（工程 + ref + 小节窗）变化时**先清旧
// model**（loading），不得在新请求在飞/失败期间继续渲染上一条材料的谱面。旧实现
// 只清 error——跨步切换时同一个 ScoreCardView 实例把上一步的谱面留在新步讲稿里
// （s5 前长后短 → s7 切分）。loading 卡保留 data-lesson-score-card={当前 ref}，
// 断言面能立刻看到「卡已经是新材料的」，而谱面内容等回执。
type ScoreCardState = {
  /** 该 state 属于哪一条材料（渲染期判断 stale：props 的 materialKey ≠ state 的键
   *  → 立即按 loading 渲染，不等 effect——避免换材料后有一帧「新 ref + 旧谱面」）。 */
  materialKey: string;
  status: "loading" | "ready" | "error";
  model: ReturnType<typeof materialScoreModel> | null;
  windowStart: number;
  notesCount: number;
  notes: MaterialScoreNote[];
  unmatched: number;
  error: string;
};

const emptyScoreCardState = (materialKey: string): ScoreCardState => ({
  materialKey,
  status: "loading",
  model: null,
  windowStart: 0,
  notesCount: 0,
  notes: [],
  unmatched: 0,
  error: ""
});

export function ScoreCardView({
  identity,
  material,
  highlightOrdinals,
  highlightWindow,
  width = 320
}: {
  identity: LessonIdentity;
  material: PayloadMaterial;
  highlightOrdinals?: number[];
  highlightWindow?: boolean;
  width?: number;
}) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  // 材料身份键：只把「换了材料」当重置条件——highlightOrdinals 的数组身份每次
  // 父层渲染都可能变，不能拿它当清空条件（否则选选项时谱面会闪 loading）。
  const materialKey = `${identity.projectPath}\u0000${identity.projectUUID}\u0000${material.ref}\u0000${material.bars[0]}\u0000${material.bars[1]}`;
  const [state, setState] = useState<ScoreCardState>(() => emptyScoreCardState(materialKey));
  const materialKeyRef = useRef(materialKey);
  useEffect(() => {
    let cancelled = false;
    const materialChanged = materialKeyRef.current !== materialKey;
    materialKeyRef.current = materialKey;
    if (materialChanged) {
      setState(emptyScoreCardState(materialKey));
    } else {
      setState((prev) => (prev.error ? { ...prev, error: "", status: "loading" } : prev));
    }
    lessonMaterialScore(identity, material.ref, material.bars[0], material.bars[1])
      .then((receipt) => {
        if (cancelled) return;
        if (!receipt.ok) {
          setState({ ...emptyScoreCardState(materialKey), status: "error", error: receipt.error?.message ?? "material_score 失败" });
          return;
        }
        const model = materialScoreModel(
          receipt.notes,
          receipt.window_start_beats,
          receipt.time_signature,
          receipt.time_signatures,
          receipt.pickup_beats
        );
        const converted = highlightOrdinals && highlightOrdinals.length > 0
          ? ordinalsToEmphasis(receipt.notes, receipt.window_start_beats, highlightOrdinals)
          : null;
        setState({
          materialKey,
          status: "ready",
          model,
          windowStart: receipt.window_start_beats,
          notesCount: receipt.notes.length,
          notes: receipt.notes,
          unmatched: converted ? converted.unmatchedOrdinals.length : 0,
          error: ""
        });
      })
      .catch((failure) => {
        if (!cancelled) setState({ ...emptyScoreCardState(materialKey), status: "error", error: failure instanceof Error ? failure.message : String(failure) });
      });
    return () => {
      cancelled = true;
    };
  }, [materialKey, identity.projectPath, identity.projectUUID, material.ref, material.bars[0], material.bars[1], highlightOrdinals]);

  const emphasisTargets = useMemo<EmphasisTarget[] | undefined>(() => {
    if (!highlightOrdinals || highlightOrdinals.length === 0 || state.notes.length === 0) return undefined;
    return ordinalsToEmphasis(state.notes, state.windowStart, highlightOrdinals).targets;
  }, [highlightOrdinals, state.notes, state.windowStart]);

  useEffect(() => {
    const host = hostRef.current;
    const model = state.model;
    if (!host || !model || state.materialKey !== materialKey) return;
    try {
      const result = renderScoreInto(host, model, { width, emphasis: emphasisTargets });
      // 508 断言面同款（data 层断言「高亮数与位置」；e2e/测试锚点）。
      host.setAttribute("data-score-emphasis-count", String(result.emphasisAnchors.length));
      host.setAttribute("data-score-emphasis-positions", result.emphasisAnchors.map((anchor) => `${anchor.startBeats}`).join(","));
    } catch (failure) {
      setState((prev) => ({ ...prev, error: failure instanceof Error ? failure.message : String(failure) }));
    }
  }, [state.model, state.materialKey, materialKey, emphasisTargets, width]);

  const stale = state.materialKey !== materialKey;
  if (!stale && state.error) {
    return (
      <div className="lesson-score-card lesson-score-error" data-lesson-score-error data-lesson-score-card={material.ref}>
        谱面读数失败（如实披露，不静默）：{state.error}
      </div>
    );
  }
  if (stale || state.status === "loading") {
    return (
      <div
        className="lesson-score-card lesson-score-loading"
        data-lesson-score-card={material.ref}
        data-lesson-score-window={highlightWindow ? "true" : "false"}
        data-lesson-score-loading
      >
        {highlightWindow ? <div className="lesson-score-window-flag" data-lesson-highlight-window>讲解片段：{formatMaterialBarsLabel(material.bars).titled}（整窗）</div> : null}
        <div className="lesson-score-meta">正在读取谱面…</div>
      </div>
    );
  }
  return (
    <div className="lesson-score-card" data-lesson-score-card={material.ref} data-lesson-score-window={highlightWindow ? "true" : "false"}>
      {highlightWindow ? <div className="lesson-score-window-flag" data-lesson-highlight-window>讲解片段：{formatMaterialBarsLabel(material.bars).titled}（整窗）</div> : null}
      {state.unmatched > 0 ? (
        <div className="lesson-emphasis-unmatched" data-lesson-emphasis-unmatched={state.unmatched}>
          高亮目标未命中 {state.unmatched} 处（题库登记与谱面读数不一致，如实披露）
        </div>
      ) : null}
      <div className="lesson-score-meta" data-lesson-score-notes={`${state.notesCount} 音`}>
        {material.ref} · {formatMaterialBarsLabel(material.bars).plain} · {state.notesCount} 音
      </div>
      <div ref={hostRef} className="lesson-score-host" />
    </div>
  );
}

/* ---------------------------- 选择题 ---------------------------- */

export function ChoiceQuestion({
  payload,
  disabled,
  selectedKey,
  onSelect,
  onSubmit,
  identity,
  highlightOrdinals,
  highlightWindow
}: {
  payload: QuestionPayload;
  disabled: boolean;
  selectedKey: string;
  onSelect: (key: string) => void;
  onSubmit: () => void;
  identity: LessonIdentity;
  highlightOrdinals?: number[];
  highlightWindow?: boolean;
}) {
  const options = Object.entries(payload.options ?? {});
  return (
    <div className="lesson-question" data-lesson-question={payload.question_id} data-lesson-question-type={payload.type}>
      <p className="lesson-question-prompt" data-lesson-question-prompt>
        {promptText(payload)}
      </p>
      <MaterialAuditionList materials={payload.materials} />
      {payload.type === "choice_score" || payload.type === "choice_listen_pair" ? (
        <div className="lesson-question-materials-score" data-lesson-material-scores>
          {payload.materials.map((material) => (
            <ScoreCardView key={`${material.ref}-${material.bars[0]}`} identity={identity} material={material} highlightOrdinals={highlightOrdinals} highlightWindow={highlightWindow} />
          ))}
        </div>
      ) : null}
      {payload.type === "choice_listen_click" ? <ClickPulseIndicator enabled /> : null}
      <div className="lesson-options" data-lesson-options>
        {options.map(([key, text]) => (
          <button
            key={key}
            type="button"
            className={`v5-btn ${selectedKey === key ? "v5-btn--primary" : "v5-btn--secondary"}`}
            data-lesson-option={key}
            data-lesson-option-selected={selectedKey === key ? "true" : "false"}
            disabled={disabled}
            onClick={() => onSelect(key)}
          >
            <b className="lesson-option-key">{key}</b> {text}
          </button>
        ))}
      </div>
      <button
        type="button"
        className="v5-btn v5-btn--primary"
        data-lesson-submit-answer
        disabled={disabled || !selectedKey}
        onClick={onSubmit}
      >
        提交答案
      </button>
    </div>
  );
}

// 听+拍点徽标（choice_listen_click）：拍点出声=内核 click（W-3/W-4 域），
// 面板只呈现状态——click_enabled=false 时不渲染本组件（P3 门以服务端为准）。
// 601：chips 措辞明示「自动/状态、非入口」，避免被当成可点开关（不改行为）。
export function ClickPulseIndicator({ enabled }: { enabled: boolean }) {
  if (!enabled) return null;
  return (
    <span
      className="lesson-click-pulse"
      data-lesson-click-pulse="on"
      title="节拍器拍点随材料自动播放（内核出声；状态提示，非操作入口）"
    >
      节拍器拍点：自动随播（内核出声，状态提示，非入口）
    </span>
  );
}

/* ---------------------------- 谱面点选 ---------------------------- */

export function ScoreClickQuestion({
  payload,
  identity,
  disabled,
  selectedOrdinals,
  onToggleOrdinal,
  onSubmit,
  highlightOrdinals,
  highlightWindow
}: {
  payload: QuestionPayload;
  identity: LessonIdentity;
  disabled: boolean;
  selectedOrdinals: number[];
  onToggleOrdinal: (ordinal: number) => void;
  onSubmit: (ordinals: number[]) => void;
  highlightOrdinals?: number[];
  highlightWindow?: boolean;
}) {
  const material = payload.materials[0];
  const hostRef = useRef<HTMLDivElement | null>(null);
  const surfaceRef = useRef<HTMLDivElement | null>(null);
  const [score, setScore] = useState<{ model: ScoreModel; notes: MaterialScoreNote[]; windowStart: number } | null>(null);
  const [anchors, setAnchors] = useState<Array<{ ordinal: number; x: number; y: number }>>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    if (!material) return;
    lessonMaterialScore(identity, material.ref, material.bars[0], material.bars[1])
      .then((receipt) => {
        if (cancelled) return;
        if (!receipt.ok) {
          setError(receipt.error?.message ?? "material_score 失败");
          return;
        }
        const model = materialScoreModel(
          receipt.notes,
          receipt.window_start_beats,
          receipt.time_signature,
          receipt.time_signatures,
          receipt.pickup_beats
        );
        setScore({ model, notes: receipt.notes, windowStart: receipt.window_start_beats });
        setError("");
      })
      .catch((failure) => {
        if (!cancelled) setError(failure instanceof Error ? failure.message : String(failure));
      });
    return () => {
      cancelled = true;
    };
  }, [identity.projectPath, identity.projectUUID, material?.ref, material?.bars[0], material?.bars[1]]);

  // 已点集合（琥珀=点选预览）与讲解高亮（E3 ordinals）同通道合并呈现。
  // useMemo 钉住引用相等——渲染 effect 以它为依赖，避免 setAnchors→重渲染→
  // 新数组→effect 重跑的无限环（否则 jsdom 下直接挂死）。
  const emphasisTargets = useMemo(
    () => emphasisForSelection(score, selectedOrdinals, highlightOrdinals),
    [score, selectedOrdinals, highlightOrdinals]
  );

  // 渲染 + 锚点计算（emphasis=已点集合∪讲解高亮；模型 notes 序=SegmentNotes 序）。
  useEffect(() => {
    const host = hostRef.current;
    if (!host || !score) return;
    let result: ReturnType<typeof renderScoreInto> | null = null;
    try {
      result = renderScoreInto(host, score.model, { width: 340, emphasis: emphasisTargets });
      host.setAttribute("data-score-emphasis-count", String(result.emphasisAnchors.length));
      host.setAttribute("data-score-emphasis-positions", result.emphasisAnchors.map((anchor) => `${anchor.startBeats}`).join(","));
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : String(failure));
      return;
    }
    if (result) {
      const relative = score.notes.map((note) => ({ pitch: note.pitch, startBeats: Math.max(0, note.start_beats - score.windowStart) }));
      setAnchors(clickAnchors(result, relative));
    }
  }, [score, emphasisTargets]);

  if (!material) {
    return <div className="lesson-score-error" data-lesson-score-error>点选题缺少材料引用（题库完整性缺口，如实披露）。</div>;
  }
  const selectedSet = new Set(selectedOrdinals);
  return (
    <div className="lesson-question" data-lesson-question={payload.question_id} data-lesson-question-type={payload.type}>
      <p className="lesson-question-prompt" data-lesson-question-prompt>
        {promptText(payload)}
      </p>
      <MaterialAuditionList materials={payload.materials} />
      {error ? <div className="lesson-score-error" data-lesson-score-error>谱面读数失败（如实披露）：{error}</div> : null}
      <div className="lesson-score-click" data-lesson-score-click-surface ref={surfaceRef}>
        <div ref={hostRef} className="lesson-score-host" />
        {anchors.map((anchor) => (
          <button
            key={anchor.ordinal}
            type="button"
            className="lesson-click-target"
            data-lesson-score-click-target={anchor.ordinal}
            data-lesson-score-click-selected={selectedSet.has(anchor.ordinal) ? "true" : "false"}
            disabled={disabled}
            style={{ left: anchor.x - 11, top: anchor.y - 11 }}
            title={`第 ${anchor.ordinal} 个音`}
            onClick={() => onToggleOrdinal(anchor.ordinal)}
          />
        ))}
      </div>
      <div className="lesson-click-summary">
        已点 <span data-lesson-click-set-count={selectedOrdinals.length}>{selectedOrdinals.length}</span> 个音（多点/少点都不算对）
      </div>
      <button
        type="button"
        className="v5-btn v5-btn--primary"
        data-lesson-submit-answer
        disabled={disabled || selectedOrdinals.length === 0}
        onClick={() => onSubmit([...selectedOrdinals].sort((a, b) => a - b))}
      >
        提交点选
      </button>
    </div>
  );
}

// 已点集合与讲解高亮（E3 ordinals）合并换算为 emphasis 目标（纯函数，无 hook）。
function emphasisForSelection(
  score: { notes: MaterialScoreNote[]; windowStart: number } | null,
  selectedOrdinals: number[],
  highlightOrdinals?: number[]
): EmphasisTarget[] | undefined {
  if (!score) return undefined;
  const ordinals = [...selectedOrdinals, ...(highlightOrdinals ?? [])];
  if (ordinals.length === 0) return undefined;
  return ordinalsToEmphasis(score.notes, score.windowStart, ordinals).targets;
}

export { ordinalsToEmphasis };
export type { QuestionPayload, PayloadMaterial };
