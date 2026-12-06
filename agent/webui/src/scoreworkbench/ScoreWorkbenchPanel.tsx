// SCORE-WORKBENCH-1 M2：谱面工作台面板（React）。
// 治理粒度：本地编辑缓冲 + 显式 apply 单次确认（主管工作假设 369-R2；卡面 M2）。
// 所有编辑只改本地 buffer.working（edit.ts 确定性操作）；「写入内核」按钮弹
// 确认摘要（diff 计数+音符清单），确认后单次 replace_region 整段覆盖（A5）。
// 交互全集：点击放符/时值切换/附点开关/休止插入/延音建立解除（按钮 + 615 音尾拖接
// 手势）/删除/拖动（16 分网格）。
// data-score-* 属性=渲染面烟测锚点（DG3 门槛 1/2 用）。
// SCORE-EDIT-PITCH-DRAG-1 (462) 增量：点击谱面位置=目标音高（点击空白按谱线音高
// 放符；点击音符=选中并可拖动——竖直拖改音高、横向拖改时间位）；选中音符后改
// 音高下拉=显式改写该音符音高；写入（apply）重载后新内核 id 音符可继续拖动。
// SCORE-DRAFT-UI-1 (451) 增量：草稿侧栏（draftBridge 传入即渲染）——草稿列表/
// 新建/载入/保存为草稿/休止草稿显示；保存载荷=工作台本地缓冲（经 450 save 命令面
// 入 449 存储）；**无任何自动写轨路径**（裁定 T9）。
// SCORE-DRAFT-PROMOTE-1 (452) 增量：每行「转正…」显式入口（唯一写轨路径）——
// 确认对话框（目标轨必填=显式选轨、起拍缺省 0=轨首）后单次 confirmed 提交
// promote_score_draft；回读核对一致才面显成功；draft_still_present 披露复制语义。

import { Component, forwardRef, useCallback, useEffect, useImperativeHandle, useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode, type Ref } from "react";

import { deriveNotation } from "./derive";
import {
  bufferDirty,
  bufferDiffSummary,
  buildApplyPatch,
  createEditBuffer,
  deleteNote,
  dotToggleTargetTicks,
  dragNote,
  placeNote,
  setDuration,
  setPitch,
  spanOverlapsNote,
  tieEstablish,
  tieRelease,
  toggleDot,
  type EditBuffer
} from "./edit";
import { beatsPerMeasure, GRID_PER_BEAT, serializeModel, type KernelNote, type ScoreModel } from "./model";
import { dragPlacementTick, durationStartAllowed, hitTest, longDurationStartHint, minSingleMeasureScoreWidth, NOTEHEAD_CENTER_OFFSET_PX, nearestGridAnchor, pitchAtY, pitchName, pitchShiftedByStaffSteps, renderScoreInto, snapAnchorForDuration, snapToGrid, spanAtTickOf, staveAt, xToTickContinuous, yForPitch, type EmphasisTarget, type RenderResult } from "./render";
import { clearEditHistory, createEditHistory, pushEditHistory, redoEdit, undoEdit, type EditHistory } from "./editHistory";
import { cursorPosition, playheadClipBeats } from "./cursor";
import { createNoKernelBridge, type ScoreClipSnapshot, type ScoreKernelBridgeFactory } from "./kernel";
// SCORE-DRAFT-UI-1 (451)+PROMOTE-1 (452)：草稿侧栏桥（/agent/invoke → 450 四命令
// + 452 promote_score_draft → 449 存储/内核转正装配）。
// 红线（裁定 T9）：侧栏无任何自动写轨路径；转正=每行显式入口+确认对话框+显式
// 目标轨，单次 confirmed 提交。
import {
  DRAFT_FALLBACK_TEMPO,
  DRAFT_SOURCE_NOTE,
  type ScoreDraftBridge,
  type ScoreDraftRow,
  type ScoreDraftUsage
} from "./draft";
import { scoreTargetKey, type ScoreTarget, type ScoreSessionState } from "./binding";
import { fetchUIState } from "../lib/api";
import "./scoreworkbench.css";

function firstFinite(...values: unknown[]): number | null {
  for (const value of values) {
    if (typeof value === "number" && Number.isFinite(value)) {
      return value;
    }
  }
  return null;
}

// 566 EDITOR-GENERIC-PALETTE-1 B：时值集合扩到 8 档（全音符/二分/附点二分/四分/
// 附点四分/八分/附点八分/十六分；三十二分不在本卡）。值为 GRID_PER_BEAT=4 下的
// tick 数（16=全音符、12=附点二分、8=二分、6=附点四分、4=四分、3=附点八分、2=八分、1=十六分）。
export type ScoreDuration = 1 | 2 | 3 | 4 | 6 | 8 | 12 | 16;

export const DURATION_LABELS: Record<ScoreDuration, string> = {
  1: "十六分",
  2: "八分",
  3: "附点八分",
  4: "四分",
  6: "附点四分",
  8: "二分",
  12: "附点二分",
  16: "全音符"
};

// 566 EDITOR-GENERIC-PALETTE-1 A/B：文档 answer.durations 的时值符号名 → ScoreDuration。
// 缺省（未声明 durations）= 任务网格下的全部可用时值（见 defaultDurationChoices）。
export const ANSWER_DURATION_BY_NAME: Record<string, ScoreDuration> = {
  sixteenth: 1,
  eighth: 2,
  dotted_eighth: 3,
  quarter: 4,
  dotted_quarter: 6,
  half: 8,
  dotted_half: 12,
  whole: 16
};

// parseAnswerDurations 把文档声明的时值符号名转成面板可用时值（保持声明顺序、
// 去重、未知符号忽略）。空/全部未知 → undefined（走网格缺省，fail-honest）。
export function parseAnswerDurations(names: string[] | undefined): ScoreDuration[] | undefined {
  if (!names || names.length === 0) {
    return undefined;
  }
  const out: ScoreDuration[] = [];
  for (const raw of names) {
    const value = ANSWER_DURATION_BY_NAME[String(raw).trim().toLowerCase()];
    if (value !== undefined && !out.includes(value)) {
      out.push(value);
    }
  }
  return out.length > 0 ? out : undefined;
}

// defaultDurationChoices 是任务网格下的全部可用时值（566 B：十六分网格=全时值
// 面板 8 档；八分网格保持 554 口径四分/八分——本课 practice1 面板行为不变）。
export function defaultDurationChoices(grid: "eighth" | "sixteenth"): ScoreDuration[] {
  return grid === "eighth" ? [4, 2] : [16, 12, 8, 6, 4, 3, 2, 1];
}

// 561 SCORE-DUR-SNAP-1：时值选择跨重挂保留。面板以 key={clipID} 重挂（同一实践步
// 内编辑器重建）时恢复**同一步内**上一次选择的时值，不回落缺省八分。模块级 Map
// （寿命=页面会话；键=clipID=步身份）；无 target 的本地模式（clipID=""）不恢复、
// 恒缺省 2——生产（lesson PracticeStep 每步各一个 clipID）与本地测试两确定性。
const lastDurationByClipID = new Map<string, ScoreDuration>();

const PITCH_OPTIONS = [
  { value: 79, label: "G5" },
  { value: 76, label: "E5" },
  { value: 74, label: "D5" },
  { value: 72, label: "C5" },
  { value: 71, label: "B4" },
  { value: 67, label: "G4" },
  { value: 64, label: "E4" },
  { value: 60, label: "C4" }
];

type Selection = { kernelId: string; tick: number } | null;

// 555 SCORE-TOOLS-SUBMIT-1：面板命令式提交接口（PracticeStep「提交本步」先调
// submitForLesson——clean/applied 才放行原提交；canceled/failed 不提交）。
// applied 必须在内核回读就绪（applyPatch 完成+缓冲重基）后才返回。
export type ScorePanelSubmitOutcome = "clean" | "applied" | "canceled" | "failed";

export type ScoreWorkbenchPanelHandle = {
  submitForLesson: () => Promise<ScorePanelSubmitOutcome>;
};

// 555 输入工具（互斥）：选择（单击选中/拖动/点空白取消，不落音）、铅笔（落音）、
// 休止（写空位+光标前移）、橡皮（点删+拖过连续擦）。
export type ScorePanelMode = "select" | "note" | "rest" | "erase";

// 578 + 579 SCORE-ADAPTIVE-ROWS-1：与 render.ts 同源的统一宽度策略——
//  - 上限 SCORE_MAX_RENDER_WIDTH = 1200（与 scoreworkbench.css --score-stage-max-width 对齐）；
//  - 谱面宽度 = min(容器宽度, 1200)，且不小于单小节最小可读宽（minSingleMeasureScoreWidth，
//    按最宽小节拍号与任务网格的格数算）；放得下 ≥1 小节时由 render.ts 按容器宽自适应决定
//    每行小节数（永不无谓出横向滚动条），只有连一小节都放不下时才出横向滚动条。
export const SCORE_MAX_RENDER_WIDTH = 1200;

// 581 SCORE-FOCUS-MODE-1：放大 / 聚焦浮层里的宽度上限（放宽 578 的 1200）。
// 只在实践步编辑器卡片进入聚焦浮层时由 steps.tsx 传入；流内嵌挂载形态不变。
export const SCORE_FOCUS_MAX_RENDER_WIDTH = 1800;

export function computeScoreRenderWidth(
  measuredStageInnerWidth: number,
  measures: number,
  grid: "eighth" | "sixteenth",
  maxBeatsPerMeasure = 4,
  maxRenderWidth = SCORE_MAX_RENDER_WIDTH
): number {
  void measures;
  if (!(measuredStageInnerWidth > 80)) {
    // jsdom / 隐藏容器无布局读数：保持 553/565 既有 720 回退。
    return 720;
  }
  const minSingle = minSingleMeasureScoreWidth(maxBeatsPerMeasure, grid);
  const limit = Number.isFinite(maxRenderWidth) && maxRenderWidth > 0 ? maxRenderWidth : SCORE_MAX_RENDER_WIDTH;
  const capped = Math.min(limit, measuredStageInnerWidth);
  return Math.max(minSingle, capped);
}

// 577 SCORE-DROP-LABEL-OVERFLOW-1：估算参考线标签宽度（首帧未实测前偏保守，
// 避免任何一帧撑出容器右缘；渲染后由 useLayoutEffect 用真实 boundingBox 精调）。
function estimateDropLabelWidth(text: string): number {
  let width = 12; // padding 4px×2 + 留边
  for (const ch of text) {
    width += ch.charCodeAt(0) > 127 ? 12 : 7;
  }
  return Math.max(48, width);
}

// 577：参考线标签布局纯函数——始终落在谱面容器（及当前可见横向视口）内：
//  - 默认居中于参考线；靠右放不下 → 翻到竖线左侧（align="left"）；靠左放不下 →
//    翻到竖线右侧（align="right"）；最终硬夹逼在 [minLeft, maxRight - labelWidth]；
//  - 纵向优先参考线上方；靠顶放不下（如第一行 staveY=4）→ 放参考线顶部内侧并
//    硬夹逼在 [vPad, containerHeight - vPad - labelHeight]，不得裁切。
export function computeDropLabelLayout(params: {
  anchorX: number;
  lineTop: number;
  lineHeight: number;
  labelWidth: number;
  labelHeight: number;
  containerWidth: number;
  containerHeight: number;
  viewportLeft?: number;
  viewportWidth?: number;
  edgePad?: number;
}): { left: number; top: number; align: "center" | "left" | "right" } {
  const pad = params.edgePad ?? 4;
  const vPad = 2;
  const labelW = Math.max(0, params.labelWidth);
  const labelH = Math.max(12, params.labelHeight);
  const contentWidth = Math.max(pad * 2 + labelW, params.containerWidth);
  const contentHeight = Math.max(vPad * 2 + labelH, params.containerHeight);

  let minLeft = pad;
  let maxRight = contentWidth - pad;
  if (
    params.viewportWidth !== undefined &&
    params.viewportWidth > 0 &&
    params.viewportWidth < contentWidth
  ) {
    const vpMin = Math.max(pad, (params.viewportLeft ?? 0) + pad);
    const vpMax = Math.min(contentWidth - pad, (params.viewportLeft ?? 0) + params.viewportWidth - pad);
    if (vpMax - vpMin >= labelW) {
      minLeft = vpMin;
      maxRight = vpMax;
    }
  }
  const maxLeft = Math.max(minLeft, maxRight - labelW);
  const clampX = (value: number): number => Math.max(minLeft, Math.min(value, maxLeft));

  const centered = params.anchorX - labelW / 2;
  let left: number;
  let align: "center" | "left" | "right";
  if (centered + labelW > maxRight) {
    left = clampX(params.anchorX - labelW - 6);
    align = "left";
  } else if (centered < minLeft) {
    left = clampX(params.anchorX + 6);
    align = "right";
  } else {
    left = clampX(centered);
    align = "center";
  }

  const maxTop = Math.max(vPad, contentHeight - vPad - labelH);
  const above = params.lineTop - labelH - 2;
  const top =
    above >= vPad && above <= maxTop
      ? above
      : Math.max(vPad, Math.min(params.lineTop + 2, maxTop));

  return { left, top, align };
}

function clampBoxInStage(
  x: number,
  y: number,
  width: number,
  height: number,
  stageWidth: number,
  stageHeight: number
): { left: number; top: number; height: number } {
  const safeW = Math.max(width, stageWidth);
  const safeH = Math.max(height, stageHeight);
  const left = Math.max(0, Math.min(x, safeW - width));
  const top = Math.max(0, Math.min(y, safeH));
  const clampedH = Math.max(0, Math.min(height, safeH - top));
  return { left, top, height: clampedH };
}

// 580 SCORE-SPLIT-UX-1：右键拆音与悬停提示共用的命中/拆点纯函数。
// 命中语义：落在某音的字形体（符头/符杆/符尾/附点/连杆）或其时值范围 [start, end)
// 内的任意位置均命中该音；两音之间空白/休止不命中（返回 null）。
// 拆点语义：点在时值范围内内部格点 → 用该格点；点在符头/符杆上或吸附到起终点 →
// 回退该音中点所在格点（中点落在两格之间取靠后的格点）。
export type SplitHitResult = {
  note: KernelNote;
  measure: number;
  startTick: number;
  endTick: number;
  onGlyph: boolean;
  splittable: boolean;
  splitTick: number | null;
  splitSource: "cursor" | "midpoint" | null;
  reason: string;
  highlightBox: { left: number; top: number; width: number; height: number };
};

function xAtTickInMeasure(
  row: Array<[number, number]>,
  spanStart: number,
  spanEnd: number,
  barline: number,
  tick: number
): number {
  if (tick >= spanEnd) {
    return barline;
  }
  const exact = row.find(([t]) => t === tick);
  if (exact) {
    return exact[1];
  }
  if (row.length === 0) {
    return barline;
  }
  if (tick <= row[0][0]) {
    return row[0][1];
  }
  for (let i = 1; i < row.length; i++) {
    const [t0, x0] = row[i - 1];
    const [t1, x1] = row[i];
    if (tick <= t1 && t1 > t0) {
      return x0 + ((tick - t0) / (t1 - t0)) * (x1 - x0);
    }
  }
  const [lastT, lastX] = row[row.length - 1];
  if (spanEnd > lastT) {
    return lastX + ((tick - lastT) / (spanEnd - lastT)) * (barline - lastX);
  }
  return lastX;
}

export function resolveSplitTargetAtPoint(params: {
  result: RenderResult;
  notes: KernelNote[];
  x: number;
  y: number;
  gridStepTicks: number;
  domGlyphNoteTick?: number | null;
}): SplitHitResult | null {
  const { result, notes, x, y, gridStepTicks, domGlyphNoteTick = null } = params;
  let measure = staveAt(result, x, y);
  if (measure < 0 && domGlyphNoteTick !== null) {
    measure = rowOfTick(result, domGlyphNoteTick);
  }
  if (measure < 0) {
    return null;
  }
  const span = result.notation.measureSpans[measure];
  const bounds = result.staveBounds.get(measure);
  const row = result.tickRows.get(measure) ?? [];
  if (!span || !bounds || row.length === 0) {
    return null;
  }
  const barline = bounds.x + bounds.width;

  const candidates = notes
    .map((note) => {
      const startTick = Math.round(note.startBeats * GRID_PER_BEAT);
      const endTick = Math.round((note.startBeats + note.lengthBeats) * GRID_PER_BEAT);
      return { note, startTick, endTick };
    })
    .filter((item) => item.startTick < span.endTick && item.endTick > span.startTick)
    .sort((a, b) => a.startTick - b.startTick);

  if (candidates.length === 0) {
    return null;
  }

  const segments = candidates.map((item) => {
    const segStart = Math.max(item.startTick, span.startTick);
    const segEnd = Math.min(item.endTick, span.endTick);
    const xStart = xAtTickInMeasure(row, span.startTick, span.endTick, barline, segStart);
    const xEnd = xAtTickInMeasure(row, span.startTick, span.endTick, barline, segEnd);
    const glyphRight = Math.min(xEnd - 1, xStart + 22);
    return { ...item, segStart, segEnd, xStart, xEnd, glyphRight };
  });

  let matched: (typeof segments)[number] | null = null;
  let onGlyph = false;

  // 1) 真实 DOM 字形（符头/符杆/符尾/附点）优先命中
  if (domGlyphNoteTick !== null) {
    const byDom = segments.find((seg) => domGlyphNoteTick >= seg.startTick && domGlyphNoteTick < seg.endTick);
    if (byDom) {
      matched = byDom;
      onGlyph = true;
    }
  }

  // 2) 字形体几何区命中（兼容 jsdom 与未落入 path 边界的符头/符杆附近点）
  if (!matched) {
    let bestDist = Number.POSITIVE_INFINITY;
    for (let i = 0; i < segments.length; i++) {
      const seg = segments[i];
      const prev = i > 0 ? segments[i - 1] : null;
      // 若前一个音的右缘已紧贴本音起点，不把前一个音尾抢成当前音的左容差
      const leftMargin = prev && prev.segEnd === seg.segStart ? Math.min(2, (seg.xStart - prev.xStart) / 4) : 5;
      const glyphLeft = seg.xStart - leftMargin;
      const glyphRight = Math.max(seg.xStart + 12, seg.glyphRight);
      const boundedRight = Math.min(seg.xEnd - 4, glyphRight);
      if (x >= glyphLeft && x <= Math.max(glyphLeft + 12, boundedRight)) {
        const d = Math.abs(x - (seg.xStart + NOTEHEAD_CENTER_OFFSET_PX));
        if (d < bestDist) {
          bestDist = d;
          matched = seg;
          onGlyph = true;
        }
      }
    }
  }

  // 3) 时值范围命中（[xStart, xEnd - 4) 内任意位置：给后续休止符/下一音起点留 4px 边界，
  // 避免点在下一拍休止符左缘时误命中前一个音符）
  if (!matched) {
    const byRange = segments.find((seg) => {
      const rangeRight = Math.max(seg.xStart + 12, seg.xEnd - 4);
      return x >= seg.xStart && x < rangeRight;
    });
    if (byRange) {
      matched = byRange;
      onGlyph = false;
    }
  }

  if (!matched) {
    return null;
  }

  // 收集音符内部合法任务网格拆点
  const internalTicks: number[] = [];
  const firstCandidate = Math.ceil((matched.startTick + 1) / gridStepTicks) * gridStepTicks;
  for (let t = firstCandidate; t < matched.endTick; t += gridStepTicks) {
    if (t > matched.startTick && t < matched.endTick) {
      internalTicks.push(t);
    }
  }

  const hlLeft = Math.max(bounds.x, matched.xStart - 4);
  const hlRight = Math.min(barline, Math.max(matched.xEnd - 2, matched.xStart + 18));
  const highlightBox = {
    left: hlLeft,
    top: bounds.y + 18,
    width: Math.max(16, hlRight - hlLeft),
    height: Math.max(24, bounds.height - 28)
  };

  if (internalTicks.length === 0) {
    const spanLen = matched.endTick - matched.startTick;
    const reason =
      gridStepTicks === 2 && spanLen <= 2
        ? "八分音符在当前网格下不能再拆"
        : gridStepTicks === 1 && spanLen <= 1
          ? "十六分音符已是最短时值，不能再拆"
          : "该音在当前网格下不能再拆";
    return {
      note: matched.note,
      measure,
      startTick: matched.startTick,
      endTick: matched.endTick,
      onGlyph,
      splittable: false,
      splitTick: null,
      splitSource: null,
      reason,
      highlightBox
    };
  }

  // 计算中点所在格点（中点落在两格之间时取靠后的格子点）
  const exactMid = (matched.startTick + matched.endTick) / 2;
  let midSplitTick = internalTicks[0];
  let bestMidDist = Math.abs(midSplitTick - exactMid);
  for (let i = 1; i < internalTicks.length; i++) {
    const candidate = internalTicks[i];
    const dist = Math.abs(candidate - exactMid);
    if (dist < bestMidDist - 1e-6 || Math.abs(dist - bestMidDist) <= 1e-6) {
      bestMidDist = dist;
      midSplitTick = candidate;
    }
  }

  const snapped = nearestGridAnchor(result, measure, x)?.tick ?? -1;
  const useCursor = !onGlyph && internalTicks.includes(snapped);
  return {
    note: matched.note,
    measure,
    startTick: matched.startTick,
    endTick: matched.endTick,
    onGlyph,
    splittable: true,
    splitTick: useCursor ? snapped : midSplitTick,
    splitSource: useCursor ? "cursor" : "midpoint",
    reason: "",
    highlightBox
  };
}

// ---- 615 SCORE-TIE-GESTURE-1：音尾拖接延音手势（纯函数层；面板手势与单测共用） ----
// 语义同工具栏「延音接续」（edit.tieEstablish）：把「尾部 = 头部、同音高」的两个
// 内核音合并成一个长音（推导层自然出延音弧）。本手势不改任何记谱推导规则
// （DERIVATION_RULES R3.3 不造记谱层假延音——不同音高/隔休止一律拒绝并给原因）。

// 音尾热区口径（像素；Chromium Bravura @40px，与 580 拆分的字形界同源）：
//  - 字形右界 glyphRight = min(xEnd - 1, xStart + 22)——符头 11.8px、孤立朝上
//    符尾右缘约 +21~22px（见 render.ts BARLINE_RIGHT_MARGIN_PX 注）。热区必须从
//    glyphRight + 2 起：抓符头/符杆/符尾仍是移动（11-29 交互模型不变），两手势
//    按「按下处是否在热区」互斥。
//  - 热区右界 = xEnd - 2：紧接的下一个音符头左容差 5px（580 同款 leftMargin），
//    不抢下一音的符头点击。
//  - 热区宽至多 TIE_TAIL_ZONE_MAX_PX；不足 TIE_TAIL_ZONE_MIN_PX 不设热区（如
//    十六分音：字形已占满时值段，音尾无处可抓——该时值用工具栏按钮建延音）。
export const TIE_TAIL_ZONE_MAX_PX = 20;
export const TIE_TAIL_ZONE_MIN_PX = 4;
export const TIE_TAIL_GLYPH_RIGHT_PX = 22;

export type TieTailHit = {
  note: KernelNote;
  measure: number;
  xStart: number;
  xEnd: number;
  zoneStart: number;
  zoneEnd: number;
};

// tieTailZoneForSegment：单段（音符在某小节内的可视段）的音尾热区；无热区=null。
export function tieTailZoneForSegment(xStart: number, xEnd: number): { start: number; end: number } | null {
  const glyphRight = Math.min(xEnd - 1, xStart + TIE_TAIL_GLYPH_RIGHT_PX);
  const start = Math.max(glyphRight + 2, xEnd - TIE_TAIL_ZONE_MAX_PX);
  const end = xEnd - 2;
  if (end - start < TIE_TAIL_ZONE_MIN_PX) {
    return null;
  }
  return { start, end };
}

// resolveTieTailAtPoint：按下点 → 音尾热区命中（命中即进入延音拖接手势）。
export function resolveTieTailAtPoint(params: {
  result: RenderResult;
  notes: KernelNote[];
  x: number;
  y: number;
}): TieTailHit | null {
  const { result, notes, x, y } = params;
  const measure = staveAt(result, x, y);
  if (measure < 0) {
    return null;
  }
  const span = result.notation.measureSpans[measure];
  const bounds = result.staveBounds.get(measure);
  const row = result.tickRows.get(measure) ?? [];
  if (!span || !bounds || row.length === 0) {
    return null;
  }
  const barline = bounds.x + bounds.width;
  const segments = notes
    .map((note) => {
      const startTick = Math.round(note.startBeats * GRID_PER_BEAT);
      const endTick = Math.round((note.startBeats + note.lengthBeats) * GRID_PER_BEAT);
      return { note, startTick, endTick };
    })
    .filter((item) => item.startTick < span.endTick && item.endTick > span.startTick)
    .sort((a, b) => a.startTick - b.startTick)
    .map((item) => {
      const segStart = Math.max(item.startTick, span.startTick);
      const segEnd = Math.min(item.endTick, span.endTick);
      const xStart = xAtTickInMeasure(row, span.startTick, span.endTick, barline, segStart);
      const xEnd = xAtTickInMeasure(row, span.startTick, span.endTick, barline, segEnd);
      return { ...item, xStart, xEnd };
    });
  for (const seg of segments) {
    const zone = tieTailZoneForSegment(seg.xStart, seg.xEnd);
    if (zone && x >= zone.start && x <= zone.end) {
      return { note: seg.note, measure, xStart: seg.xStart, xEnd: seg.xEnd, zoneStart: zone.start, zoneEnd: zone.end };
    }
  }
  return null;
}

// nextTieCandidateNote：source 音之后时间上最早的音符（不含自身）——「下一个音」
// 判定基准（首尾相接 = 它的 startTick 恰等于 source 的 endTick；更晚=中间隔休止）。
export function nextTieCandidateNote(notes: KernelNote[], sourceEndTick: number, sourceId: string): KernelNote | null {
  let best: KernelNote | null = null;
  let bestStart = Number.POSITIVE_INFINITY;
  for (const note of notes) {
    if (note.id === sourceId) {
      continue;
    }
    const startTick = Math.round(note.startBeats * GRID_PER_BEAT);
    if (startTick >= sourceEndTick && startTick < bestStart) {
      best = note;
      bestStart = startTick;
    }
  }
  return best;
}

// tieGestureVerdict：拖接松手落点判定（纯函数）。droppedId=null=松手处没有音符。
// 拒绝分支给原因与是否高亮「下一个音」（highlightNext）。
export type TieGestureVerdict = { kind: "establish" } | { kind: "rejected"; reason: string; highlightNext: boolean };

export function tieGestureVerdict(params: { notes: KernelNote[]; sourceId: string; droppedId: string | null }): TieGestureVerdict {
  const { notes, sourceId, droppedId } = params;
  const source = notes.find((note) => note.id === sourceId);
  if (!source) {
    return { kind: "rejected", reason: "延音未建立：源音符已不存在", highlightNext: false };
  }
  const endTick = Math.round((source.startBeats + source.lengthBeats) * GRID_PER_BEAT);
  const next = nextTieCandidateNote(notes, endTick, source.id);
  if (!next) {
    return { kind: "rejected", reason: "延音未建立：音尾后面没有紧接的音符——延音需要首尾相接的同音高音", highlightNext: false };
  }
  const nextStart = Math.round(next.startBeats * GRID_PER_BEAT);
  if (nextStart !== endTick) {
    return {
      kind: "rejected",
      reason: `延音未建立：音尾与下一个音（${pitchName(next.pitch)}）之间隔了休止——延音需要首尾相接`,
      highlightNext: true
    };
  }
  if (next.pitch !== source.pitch) {
    return {
      kind: "rejected",
      reason: `延音未建立：下一个音是 ${pitchName(next.pitch)}，与 ${pitchName(source.pitch)} 音高不同——延音只连相同音高（不同音高的弧线是圆滑线，暂不支持）`,
      highlightNext: true
    };
  }
  if (!droppedId || droppedId !== next.id) {
    return {
      kind: "rejected",
      reason: `延音未建立：把音尾拖到紧接的下一个音（${pitchName(next.pitch)}）的符头上松开`,
      highlightNext: true
    };
  }
  return { kind: "establish" };
}

// tieNoteHighlightBox：延音提示高亮盒（拖接中的候选目标 hover / 非法落点后的
// 「下一个音」reject 引导）；几何口径同 580 拆分高亮（该音起始小节时值段）。
function tieNoteHighlightBox(result: RenderResult, note: KernelNote): { left: number; top: number; width: number; height: number } | null {
  const startTick = Math.round(note.startBeats * GRID_PER_BEAT);
  const endTick = Math.round((note.startBeats + note.lengthBeats) * GRID_PER_BEAT);
  const measure = rowOfTick(result, startTick);
  const span = result.notation.measureSpans[measure];
  const bounds = result.staveBounds.get(measure);
  const row = result.tickRows.get(measure) ?? [];
  if (!span || !bounds || row.length === 0) {
    return null;
  }
  const barline = bounds.x + bounds.width;
  const xStart = xAtTickInMeasure(row, span.startTick, span.endTick, barline, startTick);
  const xEnd = xAtTickInMeasure(row, span.startTick, span.endTick, barline, Math.min(endTick, span.endTick));
  const left = Math.max(bounds.x, xStart - 4);
  const right = Math.min(barline, Math.max(xEnd - 2, xStart + 18));
  return {
    left,
    top: bounds.y + 18,
    width: Math.max(16, right - left),
    height: Math.max(24, bounds.height - 28)
  };
}

// 580：真实浏览器中检查指针是否直接落在某个真音符的 SVG 字形（符头/符杆/符尾/附点）上。
// jsdom 中 getBoundingClientRect 全为 0 → 自动返回 null，平滑落回几何判定。
function findDomGlyphNoteTickAt(
  host: HTMLElement | null,
  result: RenderResult,
  clientX: number,
  clientY: number
): number | null {
  if (!host) {
    return null;
  }
  const svg = host.querySelector("svg");
  if (!svg) {
    return null;
  }
  const svgRect = svg.getBoundingClientRect();
  if (svgRect.width <= 0 || svgRect.height <= 0) {
    return null;
  }
  const noteEvents = result.notation.events.filter((ev) => ev.kind === "note");
  if (noteEvents.length === 0) {
    return null;
  }
  const pad = 3;
  const stavenotes = host.querySelectorAll("g.vf-stavenote");
  for (const sn of stavenotes) {
    const rect = sn.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) {
      continue;
    }
    if (
      clientX < rect.left - pad ||
      clientX > rect.right + pad ||
      clientY < rect.top - pad ||
      clientY > rect.bottom + pad
    ) {
      continue;
    }
    const head = sn.querySelector("g.vf-notehead path") || sn.querySelector("g.vf-notehead");
    if (!head) {
      continue;
    }
    const hb = head.getBoundingClientRect();
    const headX = hb.left - svgRect.left;
    const headY = (hb.top + hb.bottom) / 2 - svgRect.top;
    const measure = staveAt(result, headX + NOTEHEAD_CENTER_OFFSET_PX, headY);
    if (measure < 0) {
      continue;
    }
    const row = result.tickRows.get(measure) ?? [];
    let bestTick: number | null = null;
    let bestDist = 8;
    for (const ev of noteEvents) {
      if (ev.measure !== measure) {
        continue;
      }
      const entry = row.find(([t]) => t === ev.tick);
      if (!entry) {
        continue;
      }
      const d = Math.abs(entry[1] - headX);
      if (d < bestDist) {
        bestDist = d;
        bestTick = ev.tick;
      }
    }
    if (bestTick !== null) {
      return bestTick;
    }
  }
  return null;
}

type ScorePanelProps = {
  initialModel: ScoreModel;
  clipLengthBeats?: number;
  kernelFactory?: ScoreKernelBridgeFactory | null;
  // 451 草稿侧栏桥：传入即渲染侧栏（生产=ScoreTrackWorkbench 传 createAgentDraftBridge()；
  // 缺省 null=无侧栏，既有挂载形态不变）。草稿库全程不触内核/轨道。
  draftBridge?: ScoreDraftBridge | null;
  // 508 SCORE-HIGHLIGHT-1：emphasis 图层外部入参——讲解高亮音集合（pitch+onset
  // 定位，语义见 render.ts EmphasisTarget）。集合由外部（课程/题库层）程序算出，
  // 面板只透传给渲染层呈现：不改缓冲/编辑/写内核路径，不占用选中/游标通道
  // （三态并存测试 ScoreWorkbenchPanel.emphasis.test.tsx）。缺省 undefined=无图层，
  // 既有挂载形态不变。消费端（课层）后续接题库高亮数据。
  emphasis?: EmphasisTarget[];
  // 554 SCORE-ENTRY-CARET-1：任务网格声明——"eighth" = 八分网格（位置点=偶数 tick、
  // 时值面板缺省四分/八分、附点只对四分生效）；缺省 "sixteenth" = 十六分网格。
  // 566 A：网格由乐局文档 answer.grid 经 PracticeStep 传入（不再按步种硬编码）。
  grid?: "eighth" | "sixteenth";
  // 566 EDITOR-GENERIC-PALETTE-1 A：允许时值清单（ScoreDuration tick 值；文档
  // answer.durations 经 PracticeStep 声明）。缺省 undefined=任务网格下的全部可用
  // 时值（defaultDurationChoices）；声明后面板只给清单内时值（保持声明顺序）。
  allowedDurations?: ScoreDuration[];
  // 575 PRACTICE-STEP-REBIND-1：小节号显示偏移（缺省 0，不改动内核/模型数据；
  // 例如第 7–8 小节窗口传 6，使谱面小节号与位置读数显示 7、8 与题面一致）。
  measureNumberOffset?: number;
  // 581 SCORE-FOCUS-MODE-1：渲染宽度上限（缺省 578 的 1200；聚焦浮层传
  // SCORE_FOCUS_MAX_RENDER_WIDTH=1800）。只改呈现宽度，不改渲染/编辑/写内核路径。
  maxRenderWidth?: number;
  target?: ScoreTarget | null;
  targetValid?: boolean;
  validateTarget?: (target: ScoreTarget) => Promise<boolean>;
  onSessionChange?: (state: ScoreSessionState) => void;
  // 555：命令式接口的 ref 注入缝（forwardRef 由外层透传；不进公共 props 面）。
  imperativeRef?: Ref<ScoreWorkbenchPanelHandle> | null;
};

// SCORE-ENTRY-REACH-1 (D4) 渲染期错误边界：ModelError/渲染异常不再卸载整面板
//（377 实证：buildApplyPatch useMemo 渲染期抛 grid_misaligned → 无边界 → 整树
// 卸载白板）。降级=错误显形+「重试」（重挂子树清状态）；面板本体逻辑零变化。
export class ScorePanelErrorBoundary extends Component<
  { children: ReactNode },
  { error: Error | null; attempt: number }
> {
  constructor(props: { children: ReactNode }) {
    super(props);
    this.state = { error: null, attempt: 0 };
  }

  static getDerivedStateFromError(error: unknown): { error: Error | null; attempt: number } | null {
    return { error: error instanceof Error ? error : new Error(String(error)), attempt: Date.now() };
  }

  render(): ReactNode {
    if (this.state.error) {
      const message = this.state.error.message || String(this.state.error);
      return (
        <div
          className="score-workbench score-panel-error"
          data-score-error-boundary="true"
          data-score-error-message={message}
        >
          <p className="score-panel-error-title">谱面渲染中止（错误已捕获，面板未卸载）</p>
          <p className="score-panel-error-detail">{message}</p>
          <button
            type="button"
            className="v5-btn v5-btn--secondary"
            data-score-error-retry
            onClick={() => this.setState({ error: null })}
          >
            重试（重挂面板）
          </button>
        </div>
      );
    }
    return this.props.children;
  }
}

export const ScoreWorkbenchPanel = forwardRef<ScoreWorkbenchPanelHandle, ScorePanelProps>(function ScoreWorkbenchPanel(props, ref) {
  return (
    <ScorePanelErrorBoundary>
      <ScorePanelBody {...props} imperativeRef={ref} />
    </ScorePanelErrorBoundary>
  );
});

// 555 工具图标（内联 SVG，currentColor——浅色/深色主题均清晰；尺寸/边距由 CSS 管，
// 按钮文字=可读名称，图标只是冗余通道）。
function ToolIconSelect() {
  return (
    <svg className="score-tool-icon" viewBox="0 0 16 16" aria-hidden="true">
      <path d="M5 2v11l2.6-2.3 1.6 3.1 1.7-.9-1.6-3L12 9.6z" fill="currentColor" stroke="none" />
    </svg>
  );
}
function ToolIconPencil() {
  return (
    <svg className="score-tool-icon" viewBox="0 0 16 16" aria-hidden="true">
      <path d="M3 13l1-3.2L11.2 2.6l2.2 2.2L6.2 12z" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" />
      <path d="M3 13l3.2-1" fill="none" stroke="currentColor" strokeWidth="1.2" />
    </svg>
  );
}
function ToolIconRest() {
  return (
    <svg className="score-tool-icon" viewBox="0 0 16 16" aria-hidden="true">
      <path d="M10.5 2.5 7 8h3.4L6.5 13.5" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
function ToolIconErase() {
  return (
    <svg className="score-tool-icon" viewBox="0 0 16 16" aria-hidden="true">
      <path d="M5.5 10.5 9 7l3 3-3.5 3.5H7z" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" />
      <path d="M2.5 13.5h11" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
    </svg>
  );
}

function ScorePanelBody({
  initialModel,
  clipLengthBeats: fallbackClipLengthBeats = 8,
  kernelFactory,
  draftBridge = null,
  emphasis,
  grid,
  allowedDurations,
  measureNumberOffset = 0,
  maxRenderWidth,
  target = null,
  targetValid = true,
  validateTarget,
  onSessionChange,
  imperativeRef = null
}: ScorePanelProps) {
  const targetKey = scoreTargetKey(target);
  const clipID = target?.clipID ?? "";
  // 554/566：任务网格（缺省十六分=编辑器通用缺省）；网格由乐局文档 answer.grid
  // 声明、PracticeStep 传入。gridStepTicks=位置点步长（八分=2）。
  const gridMode = grid ?? "sixteenth";
  const gridStepTicks = gridMode === "eighth" ? 2 : 1;
  // 566 A：时值面板 = 文档 answer.durations 声明清单（保持声明顺序）；未声明=
  // 该网格下的全部可用时值（554 口径；B 段扩展十六分网格长时值）。
  const durationChoices: ScoreDuration[] =
    allowedDurations && allowedDurations.length > 0 ? allowedDurations : defaultDurationChoices(gridMode);
  // 575：有效小节号显示偏移（非负整数；0=现状从 1 起，零影响）。
  const effectiveMeasureOffset = Number.isInteger(measureNumberOffset) && measureNumberOffset > 0 ? measureNumberOffset : 0;
  // 581：有效渲染宽度上限（缺省=1200；非法/未传回退缺省，不出现 NaN 宽度）。
  const effectiveMaxRenderWidth =
    typeof maxRenderWidth === "number" && Number.isFinite(maxRenderWidth) && maxRenderWidth > 0
      ? maxRenderWidth
      : SCORE_MAX_RENDER_WIDTH;
  const activeKernel = useMemo(
    () => (kernelFactory && target ? kernelFactory({ clipID: target.clipID, trackID: target.trackID }) : null),
    // Display names do not rebind the editor or discard its working buffer.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [kernelFactory, targetKey]
  );
  const [buffer, setBuffer] = useState<EditBuffer>(() => createEditBuffer(initialModel));
  // 555：输入工具互斥（选择/铅笔/休止/橡皮）；缺省铅笔=既有落音行为（M2 既有
  // 测试与本步作答流零变化）。
  const [mode, setMode] = useState<ScorePanelMode>("note");
  // 561：重挂恢复同 clip（=同一步）上一次选择的时值；兼容防御（不在当前面板
  // choices 内 → 缺省 2，2 不在清单则取清单首项）；无 target 本地模式不恢复。
  const [duration, setDurationValue] = useState<ScoreDuration>(() => {
    const remembered = clipID ? lastDurationByClipID.get(clipID) : undefined;
    if (remembered !== undefined && durationChoices.includes(remembered)) {
      return remembered;
    }
    return durationChoices.includes(2) ? 2 : durationChoices[0];
  });
  // 462：setter 名改 setPitchValue——edit.ts 的 setPitch（音高改写操作）同名避碰。
  const [pitch, setPitchValue] = useState(72);
  const [selection, setSelection] = useState<Selection>(null);
  const [status, setStatus] = useState("就绪");
  const [confirmOpen, setConfirmOpen] = useState(false);
  // 555：确认框用途（manual=显式「写入内核」按钮原样；lesson=提交即写入，
  // 文案「写入内核并提交本步」）。既有确认框复用、不得跳过。
  const [confirmPurpose, setConfirmPurpose] = useState<"manual" | "lesson">("manual");
  // 555：「清空」确认框（data-score-clear-all → 确认清空片段内全部音符）。
  const [clearConfirmOpen, setClearConfirmOpen] = useState(false);
  const [applyState, setApplyState] = useState<"idle" | "busy" | "saved" | "error">("idle");
  const [snapshot, setSnapshot] = useState<ScoreClipSnapshot | null>(null);
  const [loadedKey, setLoadedKey] = useState("");
  const [loading, setLoading] = useState(false);
  const [retry, setRetry] = useState(0);
  const generation = useRef(0);
  const applying = useRef(false);
  const live = useRef({ targetKey, targetValid });
  live.current = { targetKey, targetValid };
  // 555：提交即写入的 promise 解析缝（确认框不得跳过——确认→applied/failed，
  // 取消→canceled；clean 路径不进确认框）。
  const lessonSubmitResolve = useRef<((outcome: ScorePanelSubmitOutcome) => void) | null>(null);
  // 555：橡皮拖过连续擦（pointerdown 命中音符时置位，pointerup 复位）。
  const eraseRef = useRef(false);
  const ready = !!activeKernel && targetValid && loadedKey === targetKey && !!targetKey;
  const editingLocked = !!kernelFactory && (!ready || loading || applyState === "busy");
  const [clipLengthBeats, setClipLengthBeats] = useState(fallbackClipLengthBeats);
  // 553 SCORE-ANSWER-CANVAS-1：答题范围——内核装载成功后把 clip 拍长换算成最小
  // 总 tick 传给推导（答题区画全；缺席=现状 1 小节）。clipEndTicks=片段末边界
  // （落音/拖动/改时值越界拒绝用，与装载/本地模式一致取 clipLengthBeats）。
  const clipLengthTicks = Math.round(clipLengthBeats * GRID_PER_BEAT);
  const minTotalTicks = ready ? clipLengthTicks : undefined;
  // 554/566：任务网格与时值面板已在顶部按入参解析（durationChoices）。
  // 554：输入光标（tick；落音后=该音末尾，片段长度内；初始 0=片段起点）。
  const [caretTick, setCaretTick] = useState(0);
  // 554：悬停预览（铅笔工具下 mousemove 吸附结果；移出即 null）。
  // 565：悬停虚影状态——x/y 已含半符头中心偏移（NOTEHEAD_CENTER_OFFSET_PX）；
  // splitTick/splitX=所选时值从半拍起被写成延音链时的第二符头（近似呈现）；
  // lineTop/lineHeight=落点参考线的贯穿范围（所在小节 staveBounds）。
  const [preview, setPreview] = useState<{
    measure: number;
    tick: number;
    pitch: number;
    x: number;
    y: number;
    splitTick: number | null;
    splitX: number | null;
    lineTop: number;
    lineHeight: number;
  } | null>(null);
  // 565：最近指针位置（渲染面重算后虚影跟随——不等鼠标再动）。
  const lastPointerRef = useRef<{ clientX: number; clientY: number } | null>(null);
  // 577：参考线标签真实 DOM 引用与实测宽高（浏览器绘制前同步精调，jsdom 退回估算宽）。
  const dropLabelRef = useRef<HTMLDivElement | null>(null);
  const [dropLabelMeasured, setDropLabelMeasured] = useState<{ text: string; width: number; height: number } | null>(null);
  // 580 SCORE-SPLIT-UX-1：悬停在音符（字形或时值范围）时的拆分高亮与提示态。
  const [hoverSplit, setHoverSplit] = useState<SplitHitResult | null>(null);
  // 615 SCORE-TIE-GESTURE-1：音尾拖接延音手势。tieDragRef=进行中的手势（armed 时
  // dragRef 必为空——两手势按按下点互斥）；tieHint=拖接中候选目标（hover）或非法
  // 落点后「下一个音」引导高亮（reject）；tieTailHover=悬停在音尾热区的音符 id
  // （披露 data-score-tie-tail 供测试与光标样式）。
  const tieDragRef = useRef<{ kernelId: string; startClientX: number; startClientY: number } | null>(null);
  const [tieHint, setTieHint] = useState<{ kind: "hover" | "reject"; noteId: string; box: { left: number; top: number; width: number; height: number } } | null>(null);
  const [tieTailHover, setTieTailHover] = useState("");
  // 564：本地编辑撤销历史——lastBufferRef 与 buffer 同步；两者引用分叉=一次本地
  // 编辑（压栈、清重做）。装载/写入成功/放弃修改/草稿载入走「重基」路径：预同步
  // lastBufferRef 并整栈清空（不进撤销历史）。
  const editHistoryRef = useRef(createEditHistory());
  const lastBufferRef = useRef(buffer);
  // 渲染版本号：渲染 effect 完成 SVG 重绘后递增，驱动光标线用最新几何重排。
  const [renderSeq, setRenderSeq] = useState(0);
  // M4 随谱游标：playhead 秒轮询（/agent/ui/state ui_context 白名单键）+单 tempo 门内换算。
  const [playheadSeconds, setPlayheadSeconds] = useState<number | null>(null);
  const [transportPlaying, setTransportPlaying] = useState(false);

  // 451 草稿侧栏状态：列表/三态/软上限披露 + 侧栏动作簿记。草稿库与内核编辑会话
  // 共享面板缓冲：载入/新建只改 working（base 不动，「放弃修改」可回基线）；保存
  // 载荷=工作台本地缓冲（450 save 命令面）；452：转正=每行显式入口+确认对话框
  // （T9 红线：唯一写轨路径，无默认目标轨）。
  const [draftRows, setDraftRows] = useState<ScoreDraftRow[] | null>(null);
  const [draftUsage, setDraftUsage] = useState<ScoreDraftUsage | null>(null);
  const [draftState, setDraftState] = useState<"idle" | "loading" | "ready" | "error">("idle");
  const [draftError, setDraftError] = useState("");
  const [draftActiveID, setDraftActiveID] = useState("");
  const [draftName, setDraftName] = useState("");
  const [draftTempo, setDraftTempo] = useState("");
  const [draftBusy, setDraftBusy] = useState(false);
  const [draftSaveOpen, setDraftSaveOpen] = useState(false);
  const [draftDeleteTarget, setDraftDeleteTarget] = useState<ScoreDraftRow | null>(null);
  // 452 转正确认对话框状态：目标行 + 目标轨（id 或名称，必填）+ 起拍（缺省 0）。
  const [draftPromoteTarget, setDraftPromoteTarget] = useState<ScoreDraftRow | null>(null);
  const [draftPromoteTrack, setDraftPromoteTrack] = useState("");
  const [draftPromoteStart, setDraftPromoteStart] = useState("");
  const draftGeneration = useRef(0);

  // 397: only a successful reload binds the buffer to this explicit target.
  // Invalidating a target preserves edits for inspection but revokes all writes.
  useEffect(() => {
    const token = ++generation.current;
    setLoadedKey("");
    setSnapshot(null);
    setConfirmOpen(false);
    setLoading(false);
    applying.current = false;
    setApplyState("idle");
    if (!activeKernel || !target || !targetValid) return;
    if (bufferDirty(buffer)) {
      setStatus("本地修改已保留；请先放弃修改，再重新装载片段");
      return;
    }
    const current = () => generation.current === token && live.current.targetKey === targetKey && live.current.targetValid;
    setLoading(true);
    setStatus("正在装载所选片段…");
    void (async () => {
      try {
        if (validateTarget && !(await validateTarget(target))) throw new Error("工程或片段已变化，请重新选择");
        if (!current()) return;
        const result = await activeKernel.reload();
        if (!current()) return;
        if (result.ok && result.value) {
          if (validateTarget && !(await validateTarget(target))) throw new Error("装载期间工程或片段已变化，请重新选择");
          if (!current()) return;
          const rebased = createEditBuffer(result.value.model);
          lastBufferRef.current = rebased;
          editHistoryRef.current = createEditHistory(); // 564：装载=新编辑会话，撤销栈清空
          setBuffer(rebased);
          setSnapshot(result.value);
          setLoadedKey(targetKey);
          setApplyState("idle");
          setClipLengthBeats(result.value.clipLengthBeats);
          // D4（SCORE-ENTRY-REACH-1）：raw 网格值不一致=clip 尾被桥面网格化，显形披露。
          const raw = result.value.clipLengthBeatsRaw;
          const gridNote =
            raw !== undefined && Math.abs(raw - result.value.clipLengthBeats) > 1e-9
              ? `，clip 拍长 ${raw.toFixed(4)} 非网格已上取整`
              : "";
          setStatus(`已从内核装载（${result.value.timeSignatureLabel} @ ${result.value.tempoBPM}bpm，clip ${result.value.clipLengthBeats} 拍${gridNote}）`);
        } else {
          setStatus(`内核装载失败：${result.ok ? "空模型" : result.error}`);
        }
      } catch (failure) {
        if (current()) setStatus(`内核装载失败：${failure instanceof Error ? failure.message : String(failure)}`);
      } finally {
        if (current()) setLoading(false);
      }
    })();
    return () => { generation.current++; };
    // target names are labels; identity and validation govern this effect.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeKernel, targetKey, targetValid, validateTarget, retry]);

  const svgHostRef = useRef<HTMLDivElement | null>(null);
  const overlayRef = useRef<HTMLDivElement | null>(null);
  const rootRef = useRef<HTMLDivElement | null>(null);
  const renderResultRef = useRef<RenderResult | null>(null);
  const dragRef = useRef<{ kernelId: string; lengthTicks: number; grabTick: number; grabPitch: number; grabClientY: number; grabStepY: number; pointerId: number } | null>(null);
  // 558 SCORE-EDITOR-REVEAL-1：编辑器出现时滚入视野——每次挂载只滚一次
  //（3 秒 playhead 轮询等重渲染不重复滚）；写入确认框弹出时按需滚入。
  const revealedRef = useRef(false);
  const revealIntoView = useCallback((block: ScrollLogicalPosition) => {
    const el = rootRef.current;
    // jsdom 无 scrollIntoView：缺席即跳过（零栈测试面零影响）。瞬时滚动
    //（behavior 缺省 auto）：smooth 动画期间采到中间态会让「滚入完成」判据失真。
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ block });
    }
  }, []);
  useEffect(() => {
    // 内核回读完成（ready ⟺ 覆盖层可点：非 loading 且目标已装载）→ 滚进可见
    // 区域一次（block:end + .score-workbench 的 scroll-margin-bottom=底部输入框
    // 留边——center 在内容不足被滚动边界 clamp 时底边仍会压进输入框区，e2e
    // 实测差 20px；end+scroll-margin 停位确定）。此后轮询/编辑引起的重渲染不再触发。
    if (ready && !loading && !revealedRef.current) {
      revealedRef.current = true;
      revealIntoView("end");
    }
  }, [ready, loading, revealIntoView]);
  useEffect(() => {
    // 写入确认框弹出（lesson 提交或手动写入）：nearest=已在视野内零滚动。
    if (confirmOpen) {
      revealIntoView("nearest");
    }
  }, [confirmOpen, revealIntoView]);

  const dirty = bufferDirty(buffer);
  useEffect(() => {
    // 451：draftBusy 计入会话 busy——草稿动作进行中父层（ScoreTrackWorkbench）
    // 禁止切换目标，防目标重挂截断在途草稿请求。
    onSessionChange?.({ dirty, busy: loading || applyState === "busy" || draftBusy, loaded: ready });
  }, [dirty, loading, applyState, draftBusy, ready, onSessionChange]);
  const diff = useMemo(() => bufferDiffSummary(buffer), [buffer]);
  // 553：最小总 tick（内核装载成功后）→ 推导画全答题区；缺席=现状逐项相同。
  const notation = useMemo(
    () => deriveNotation(buffer.working, minTotalTicks !== undefined ? { minTotalTicks } : undefined),
    [buffer.working, minTotalTicks]
  );
  const selectedNote = selection ? buffer.working.notes.find((note) => note.id === selection.kernelId) ?? null : null;
  const selectionChainTicks = useMemo(() => {
    if (!selectedNote) {
      return [];
    }
    return notation.events.filter((event) => event.kernelId === selectedNote.id).map((event) => event.tick);
  }, [notation, selectedNote]);

  // M4：游标轮询（250ms；快照在场才轮询——无 tempo/clip 起点不画游标=单 tempo
  // fail-honest，不静默错位）。读取缝=/agent/ui/state ui_context（服务端白名单
  // playhead/current_playhead/transport_position/is_playing 键族）。
  useEffect(() => {
    if (!snapshot) {
      return;
    }
    let stopped = false;
    const tickPlayhead = async () => {
      try {
        const state = await fetchUIState();
        const context = state.ui_context ?? {};
        const seconds = firstFinite(context.playhead_seconds, context.current_playhead_seconds, context.transport_position_seconds);
        if (!stopped && seconds !== null) {
          setPlayheadSeconds(seconds);
          setTransportPlaying(context.is_playing === true || context.playing === true);
        }
      } catch {
        // 轮询失败静默保留上一位置（面不可达由装载状态显形；不重复报错刷屏）。
      }
    };
    void tickPlayhead();
    const timer = window.setInterval(() => void tickPlayhead(), 250);
    return () => {
      stopped = true;
      window.clearInterval(timer);
    };
  }, [snapshot]);

  // 451：草稿列表装载（桥在场即拉取；token 守卫防卸载/重挂后 setState）。
  // 三态行原样披露（missing/integrity_mismatch 不删行——契约 §3.6）；软上限超限
  // 只披露不拒绝（裁定 T7）。
  const refreshDrafts = useCallback(async () => {
    if (!draftBridge || draftBridge.kind !== "agent") {
      return;
    }
    const token = ++draftGeneration.current;
    setDraftState("loading");
    try {
      const result = await draftBridge.list();
      if (token !== draftGeneration.current) {
        return;
      }
      if (!result.ok) {
        setDraftState("error");
        setDraftError(result.error);
        return;
      }
      setDraftRows(result.value.drafts);
      setDraftUsage(result.value.usage);
      setDraftState("ready");
      setDraftError("");
    } catch (failure) {
      if (token === draftGeneration.current) {
        setDraftState("error");
        setDraftError(failure instanceof Error ? failure.message : String(failure));
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [draftBridge]);

  useEffect(() => {
    if (!draftBridge) {
      return;
    }
    void refreshDrafts();
    return () => {
      draftGeneration.current++;
    };
  }, [draftBridge, refreshDrafts]);

  // 推导重绘：working 变化即重渲染（369 spike 模式：编辑→推导→重绘全链）。
  // data-score-tick-rows：符号+网格外推锚点几何可见性（m<measure>:<tick>@<x>,...; 分号分行）——
  // 渲染面烟测/真栈腿据此换算真实指针点击坐标（点击仍走 pointer 事件管线）。
  // data-score-pitch-geom（462）：谱线音高几何（m<measure>:<topLineY>,<stepY>）——
  // 烟测反算"指定音高的真实点击 y"用。
  // 579：当前模型的最大单小节拍数（与 render.ts 一致，用于按格数算单小节最小可读宽）。
  const maxBeatsPerMeasure = useMemo(() => {
    let best = beatsPerMeasure(buffer.working.timeSignature);
    for (const ts of notation.measureTimeSignatures.values()) {
      best = Math.max(best, beatsPerMeasure(ts));
    }
    return best;
  }, [buffer.working.timeSignature, notation.measureTimeSignatures]);
  // 565 返修三：最近一次渲染实际使用的宽度（容器宽度是否「真变化」的对照面）。
  const lastRenderWidthRef = useRef(0);
  // 578 + 579：供 ResizeObserver 回调读取最新布局元信息，精确判断目标渲染宽度是否变化。
  const widthCalcMetaRef = useRef({ measures: notation.measures, grid: gridMode, maxBeats: maxBeatsPerMeasure, maxWidth: effectiveMaxRenderWidth });
  widthCalcMetaRef.current = { measures: notation.measures, grid: gridMode, maxBeats: maxBeatsPerMeasure, maxWidth: effectiveMaxRenderWidth };
  // 565 返修三：容器宽度真变化时的重渲染信号（见下方 ResizeObserver）。
  const [containerWidthTick, setContainerWidthTick] = useState(0);
  useEffect(() => {
    const host = svgHostRef.current;
    if (!host) {
      return;
    }
    // 565 返修三 + 578 + 579：从 .score-stage 边框盒量可用宽（不受竖滚动条挤窄影响），
    // 再经 computeScoreRenderWidth 套用安全上限 1200 与单小节最小可读宽（只有连一小节都
    // 放不下时才撑出横向滚动条；放得下 ≥1 小节时由 render.ts 自适应决定每行小节数）。
    const stage = host.parentElement;
    const measured = stage ? stage.offsetWidth - 2 : 0;
    const width = computeScoreRenderWidth(measured, notation.measures, gridMode, maxBeatsPerMeasure, effectiveMaxRenderWidth);
    lastRenderWidthRef.current = width;
    // 508：emphasis 图层只进渲染入参（呈现面）；缓冲/推导/编辑路径零接触。
    // 553：minTotalTicks 同步进渲染（谱面画全答题区）。554：grid 位置点步长。
    const result = renderScoreInto(host, buffer.working, { width, emphasis, minTotalTicks, grid: gridMode });
    // 575：按题面窗口偏移显示谱面小节号（不改动 render.ts 与内核片段数据）。
    if (effectiveMeasureOffset > 0) {
      host.querySelectorAll<Element>("[data-score-measure-number]").forEach((group) => {
        const base = Number(group.getAttribute("data-score-measure-number"));
        if (!Number.isInteger(base) || base <= 0) {
          return;
        }
        const shifted = String(base + effectiveMeasureOffset);
        group.setAttribute("data-score-measure-number", shifted);
        const textNode = group.querySelector("text");
        if (textNode) {
          textNode.textContent = shifted;
        }
      });
    }
    renderResultRef.current = result;
    const rows = [...result.tickRows.entries()]
      .map(([measure, row]) => `m${measure}:${row.map(([tick, x]) => `${tick}@${Math.round(x)}`).join(",")}`)
      .join(";");
    host.setAttribute("data-score-tick-rows", rows);
    const geom = [...result.pitchGeometry.entries()]
      .map(([measure, g]) => `m${measure}:${g.topLineY.toFixed(2)},${g.stepY.toFixed(2)}`)
      .join(";");
    host.setAttribute("data-score-pitch-geom", geom);
    // 508：高亮数据层披露（e2e/渲染面断言锚点）——高亮符号数、位置（拍，升序
    // 跟随锚点解析序=pitch+onset 目标序）、未命中目标数（fail-honest 显形）。
    host.setAttribute("data-score-emphasis-count", String(result.emphasisAnchors.length));
    host.setAttribute(
      "data-score-emphasis-positions",
      result.emphasisAnchors.map((anchor) => `${anchor.startBeats}`).join(",")
    );
    host.setAttribute("data-score-emphasis-unmatched", String(result.emphasisUnmatched.length));
    // 554：渲染完成 → 光标线按最新几何重排（一次性 setState，不形成循环）。
    setRenderSeq((value) => value + 1);
  }, [buffer.working, notation.measures, maxBeatsPerMeasure, emphasis, minTotalTicks, gridMode, containerWidthTick, effectiveMeasureOffset, effectiveMaxRenderWidth]);

  // 565 返修三 + 578 + 579：容器宽度**真变化**导致目标渲染宽度改变才触发重渲染
  // （视口拉伸、侧栏开合即时重排；滚动条出现/消失不改 offsetWidth，高于 1200
  // 上限或低于单小节最小可读宽时目标宽稳定不变，避免任何渲染反馈环）。
  // 581：上限随聚焦浮层切换（1200 ↔ 1800）也走同一「真变化」判据。
  useEffect(() => {
    const stage = svgHostRef.current?.parentElement;
    if (!stage || typeof ResizeObserver === "undefined") {
      return;
    }
    const observer = new ResizeObserver(() => {
      const measured = stage.offsetWidth - 2;
      if (measured <= 80) {
        return;
      }
      const { measures, grid: currentGrid, maxBeats, maxWidth } = widthCalcMetaRef.current;
      const nextWidth = computeScoreRenderWidth(measured, measures, currentGrid, maxBeats, maxWidth);
      if (nextWidth !== lastRenderWidthRef.current) {
        setContainerWidthTick((value) => value + 1);
      }
    });
    observer.observe(stage);
    return () => observer.disconnect();
  }, []);

  // 462：指针坐标→渲染坐标。渲染几何（tickRows/pitchGeometry）以 **svg 元素**原点
  // 为基准（svg-host 有 4px 纵向 padding，svg 元素是其子节点）——故取 svg 元素 rect
  // （缺席时回退 host rect）。jsdom rect 全 0 → 点击坐标=渲染坐标，与既有测试口径一致。
  const toRenderCoords = useCallback((event: { clientX: number; clientY: number }) => {
    const svg = (svgHostRef.current?.querySelector("svg") as HTMLElement | null) ?? svgHostRef.current;
    const rect = svg?.getBoundingClientRect();
    const left = rect ? rect.left : 0;
    const top = rect ? rect.top : 0;
    return { x: event.clientX - left, y: event.clientY - top };
  }, []);

  // 561：落点吸附唯一入口——点击落音 / 悬停虚影 / 拖动落位共用同一函数同一结果。
  // 候补 = 任务网格位置点 ∩ 与时值相容的起点（四分/附点只落拍线；八分落拍线与
  // 半拍；十六分任意格点）；无相容锚点或几何缺席 → 回退 554 最近位置点 → 连续换算。
  const snapPlacementTick = useCallback(
    (result: RenderResult, measure: number, x: number, durationTicks: number): { tick: number; x: number | null } => {
      const anchor = snapAnchorForDuration(result, measure, x, durationTicks) ?? nearestGridAnchor(result, measure, x);
      if (anchor) {
        return { tick: anchor.tick, x: anchor.x };
      }
      const row = result.tickRows.get(measure) ?? [];
      return { tick: snapToGrid(xToTickContinuous(row, x)), x: null };
    },
    []
  );

  // 566 B（B7）：长音落点约束——二分/附点二分/全音符只落 R1.6 常规分组起点；
  // 不满足返回白话提示（落不下并提示），普通时值返回 null（561 口径不受限）。
  const longPlacementHint = useCallback((result: RenderResult, tick: number, durationTicks: number): string | null => {
    const hint = longDurationStartHint(durationTicks);
    if (hint === null) {
      return null;
    }
    const span = spanAtTickOf(result.notation, tick);
    return durationStartAllowed(span, tick, durationTicks) ? null : hint;
  }, []);

  // 565：悬停虚影计算（pointermove 与「布局变化后跟随重算」共用同一函数——虚影
  // 就是落点：tick=561 时值相容吸附，x=锚点+半符头中心偏移，y=落点音高的谱线位；
  // 所选时值从半拍起被记谱写成延音链时给出切分点（第二个符头位置），近似呈现。
  const computePreview = useCallback(
    (clientX: number, clientY: number) => {
      const result = renderResultRef.current;
      if (!result) {
        return null;
      }
      const { x, y } = toRenderCoords({ clientX, clientY });
      const hit = hitTest(result, x, y);
      if (!hit) {
        return null;
      }
      const previewPitch = pitchAtY(result, hit.measure, y) ?? pitch;
      const placement = snapPlacementTick(result, hit.measure, x, duration);
      // 延音链近似：下一拍线严格落在 (tick, tick+duration) 内 → 该长音会被 R1
      // 切分 + R3 延音（记谱规则不变，虚影只给出「两个头 + 连线」的近似）。
      const nextBeatTick = (Math.floor(placement.tick / GRID_PER_BEAT) + 1) * GRID_PER_BEAT;
      const crossesBeat = placement.tick % GRID_PER_BEAT !== 0 && nextBeatTick < placement.tick + duration;
      const splitTick = crossesBeat ? nextBeatTick : null;
      const splitX =
        splitTick !== null
          ? (result.gridAnchors.get(hit.measure) ?? []).find((anchor) => anchor.tick === splitTick)?.x ?? null
          : null;
      const bounds = result.staveBounds.get(hit.measure);
      return {
        measure: hit.measure,
        tick: placement.tick,
        pitch: previewPitch,
        x: (placement.x ?? x) + NOTEHEAD_CENTER_OFFSET_PX,
        y: yForPitch(result, hit.measure, previewPitch),
        splitTick,
        splitX,
        lineTop: bounds?.y ?? 0,
        lineHeight: bounds?.height ?? 0
      };
    },
    [toRenderCoords, pitch, duration]
  );

  // 565：布局变化后虚影跟随——渲染面重算完成（renderSeq 推进）后，最近指针仍在
  // 谱面内就按新布局重算虚影，不等鼠标再动（铅笔工具下；拖动/擦除手势中不出）。
  useEffect(() => {
    if (mode !== "note" || editingLocked) {
      return;
    }
    const last = lastPointerRef.current;
    if (!last) {
      return;
    }
    setPreview(computePreview(last.clientX, last.clientY));
  }, [renderSeq, computePreview, mode, editingLocked]);

  // 554：tick → 「第 N 小节第 X 拍」（状态行位置读数；小节号=完整小节从 1，弱起不占号）。
  const measureBeatLabel = useCallback(
    (tick: number): string => {
      const spans = notation.measureSpans;
      let index = 0;
      for (let i = 0; i < spans.length; i++) {
        if (spans[i].startTick <= tick) {
          index = i;
        }
      }
      const span = spans[index];
      const pickupCount = spans[0]?.pickup === true ? 1 : 0;
      const number = index - pickupCount + 1 + effectiveMeasureOffset;
      const beat = Math.floor((tick - span.startTick) / GRID_PER_BEAT) + 1;
      return `第 ${number} 小节第 ${beat} 拍`;
    },
    [notation, effectiveMeasureOffset]
  );

  // 577：悬停参考线标签文本与绘制前实测宽高（浏览器实测精确到小数像素；jsdom 宽=0 跳过）。
  const previewLabelText = preview ? measureBeatLabel(preview.tick) : "";
  useLayoutEffect(() => {
    const el = dropLabelRef.current;
    if (!el || !previewLabelText) {
      return;
    }
    const rect = el.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) {
      return;
    }
    setDropLabelMeasured((current) => {
      if (
        current &&
        current.text === previewLabelText &&
        Math.abs(current.width - rect.width) <= 0.5 &&
        Math.abs(current.height - rect.height) <= 0.5
      ) {
        return current;
      }
      return { text: previewLabelText, width: rect.width, height: rect.height };
    });
  }, [previewLabelText, preview?.x, preview?.lineTop]);

  const onOverlayPointerDown = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (editingLocked) return;
      const result = renderResultRef.current;
      if (!result || !overlayRef.current) {
        return;
      }
      const { x, y } = toRenderCoords(event);
      // 554：落音即写入——清掉悬停预览（避免预览叠在新音符上）。
      // 565：记下最近指针位置——落音后的重渲染会按新布局把虚影重算重现。
      lastPointerRef.current = { clientX: event.clientX, clientY: event.clientY };
      setPreview(null);
      const hit = hitTest(result, x, y);
      if (!hit) {
        return;
      }
      if (event.button !== 0) {
        return;
      }
      // 615 SCORE-TIE-GESTURE-1：按下点在音符「音尾热区」（时值段尾部、与字形区
      // 分离，见 resolveTieTailAtPoint 口径注）→ 进入延音拖接手势：拖到下一个同
      // 音高音上松开=建立延音（语义同工具栏「延音接续」edit.tieEstablish）。抓
      // 符头/符杆/符尾仍是移动（11-29 交互模型不变）——两手势按按下点互斥，
      // 本分支不 armed dragRef。热区之外的击点零变化。
      if (mode === "note" || mode === "select") {
        const tieTail = resolveTieTailAtPoint({ result, notes: buffer.working.notes, x, y });
        if (tieTail) {
          setTieHint(null);
          tieDragRef.current = { kernelId: tieTail.note.id, startClientX: event.clientX, startClientY: event.clientY };
          overlayRef.current.setPointerCapture?.(event.pointerId);
          setStatus(`拖音尾延长：拖到紧接的下一个 ${pitchName(tieTail.note.pitch)} 音上松开，连成延音`);
          return;
        }
      }
      const hitEvent = hit.event;
      const isNoteHit = hitEvent?.kind === "note" && !!hitEvent.kernelId;
      // 选择/铅笔：单击命中音符=选中并可拖动（555：选择工具同语义）。
      if ((mode === "note" || mode === "select") && isNoteHit && hitEvent.kernelId) {
        setSelection({ kernelId: hitEvent.kernelId, tick: hit.tick });
        const note = buffer.working.notes.find((item) => item.id === hitEvent.kernelId);
        if (note) {
          dragRef.current = {
            kernelId: note.id,
            lengthTicks: Math.round(note.lengthBeats * GRID_PER_BEAT),
            grabTick: hit.tick,
            grabPitch: note.pitch,
            // 568：拖动音高按相对纵向位移换算的基准——按下时指针的 clientY 与
            // 按下小节的音级像素高（stepY）。用 client 位移（不随布局位移漂移）
            // × 按下时的 stepY，拖动中布局变化不影响落位音高。
            grabClientY: event.clientY,
            grabStepY: result.pitchGeometry.get(hit.measure)?.stepY ?? 0,
            pointerId: event.pointerId
          };
          overlayRef.current.setPointerCapture?.(event.pointerId);
          // 462：音高下拉跟随选中音符（实时读数；选中态下改下拉=显式改写音高）。
          setPitchValue(note.pitch);
          setStatus(`已选中 ${note.id} · ${pitchName(note.pitch)}（拖动=移动/改音高，松开落格）`);
        }
        return;
      }
      // 555 选择工具：点空白（无符号/休止位）=取消选中，不落音。
      if (mode === "select") {
        setSelection(null);
        setStatus("已取消选中");
        return;
      }
      // 555 橡皮：点音符即删；按住拖过连续擦（eraseRef 置位，move/up 接力）。
      if (mode === "erase") {
        if (isNoteHit && hitEvent.kernelId) {
          const eraseID = hitEvent.kernelId;
          setBuffer((current) => deleteNote(current, eraseID));
          setSelection(null);
          setStatus(`擦除 ${eraseID}`);
          eraseRef.current = true;
          overlayRef.current.setPointerCapture?.(event.pointerId);
        }
        return;
      }
      if (mode === "rest") {
        // 570：休止 = 输入休止——落点按所选时值吸附（与铅笔同一 snapPlacementTick）；
        // 目标区间有音 → 不动、统一提示（与铅笔/拖动同一判定同一文案）；越界 →
        // 「超出答题范围」；为空 → 光标移到该段末尾（谱面不变：空档本来画成休止），
        // 随后回车写的音从该处开始。不再有清除语义（insertRest 已删）。
        const placement = snapPlacementTick(result, hit.measure, x, duration);
        const restTick = placement.tick;
        if (restTick + duration > clipLengthTicks) {
          setStatus("超出答题范围");
          return;
        }
        // 566 B：长音休止同样只落常规分组起点（二分休止），否则提示不写入。
        const restBlocked = longPlacementHint(result, restTick, duration);
        if (restBlocked) {
          setStatus(restBlocked);
          return;
        }
        if (spanOverlapsNote(buffer.working, restTick, restTick + duration)) {
          setStatus("这里已有音——先擦掉，或换一个位置");
          return;
        }
        setCaretTick(Math.min(restTick + duration, clipLengthTicks));
        setStatus(`休止 @ ${measureBeatLabel(restTick)}（长 ${duration / GRID_PER_BEAT} 拍）`);
        return;
      }
      // 462：点击空白=按谱线音高放符（点击 y → 最近谱线/间位音高；几何缺席回退下拉值）。
      const targetPitch = pitchAtY(result, hit.measure, y) ?? pitch;
      // 561：落点按所选时值吸附（候补=任务网格位置点 ∩ 时值相容起点；与悬停虚影
      // 同一函数同一结果——四分只落拍线、八分落拍线与半拍、十六分任意格点）。
      const placement = snapPlacementTick(result, hit.measure, x, duration);
      const placeTick = placement.tick;
      // 553：超出答题范围（片段长度）拒绝写入。
      if (placeTick + duration > clipLengthTicks) {
        setStatus("超出答题范围");
        return;
      }
      // 566 B（B7）：二分/附点二分/全音符只落常规分组起点，否则落不下并提示。
      const placementBlocked = longPlacementHint(result, placeTick, duration);
      if (placementBlocked) {
        setStatus(placementBlocked);
        return;
      }
      // 561：重叠不写入（左键永不切短别的音；与光标写音/拖动同一判定同一提示）。
      if (spanOverlapsNote(buffer.working, placeTick, placeTick + duration)) {
        setStatus("这里已有音——先擦掉，或换一个位置");
        return;
      }
      setBuffer((current) => placeNote(current, targetPitch, placeTick, duration));
      setPitchValue(targetPitch);
      // 554：落音后输入光标移到该音末尾（片段长度内）；状态行读数=第 N 小节第 X 拍。
      setCaretTick(Math.min(placeTick + duration, clipLengthTicks));
      setStatus(`放置音符 @ ${measureBeatLabel(placeTick)} · ${pitchName(targetPitch)}`);
    },
    [buffer.working, duration, toRenderCoords, snapPlacementTick, mode, pitch, editingLocked, clipLengthTicks, measureBeatLabel, longPlacementHint]
  );

  const onOverlayPointerMove = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      const result = renderResultRef.current;
      if (!result) {
        return;
      }
      // 555 橡皮拖过连续擦：move 命中音符即删（缓冲内仍存在才删，防重复处理）。
      if (eraseRef.current) {
        const { x, y } = toRenderCoords(event);
        const hit = hitTest(result, x, y);
        const eraseID = hit?.event?.kind === "note" ? hit.event.kernelId ?? null : null;
        if (eraseID && buffer.working.notes.some((note) => note.id === eraseID)) {
          setBuffer((current) => deleteNote(current, eraseID));
          setStatus(`擦除 ${eraseID}`);
        }
        return;
      }
      // 615：延音拖接中——高亮指针下的可连接目标 + 状态行读数（不写缓冲；落点
      // 判定在 pointerup 的 tieGestureVerdict）。hover 高亮与拒绝引导共用
      // data-score-tie-hint 元素（kind 区分）。
      const tieDrag = tieDragRef.current;
      if (tieDrag) {
        const source = buffer.working.notes.find((note) => note.id === tieDrag.kernelId);
        if (!source) {
          tieDragRef.current = null;
          return;
        }
        const { x: tx, y: ty } = toRenderCoords(event);
        const domTick = findDomGlyphNoteTickAt(svgHostRef.current, result, event.clientX, event.clientY);
        const hovered = resolveSplitTargetAtPoint({
          result,
          notes: buffer.working.notes,
          x: tx,
          y: ty,
          gridStepTicks,
          domGlyphNoteTick: domTick
        });
        const endTick = Math.round((source.startBeats + source.lengthBeats) * GRID_PER_BEAT);
        const next = nextTieCandidateNote(buffer.working.notes, endTick, source.id);
        const onTarget = Boolean(
          hovered &&
            next &&
            hovered.note.id === next.id &&
            next.pitch === source.pitch &&
            Math.round(next.startBeats * GRID_PER_BEAT) === endTick
        );
        if (onTarget && hovered) {
          const box = tieNoteHighlightBox(result, hovered.note);
          setTieHint(box ? { kind: "hover", noteId: hovered.note.id, box } : null);
          setStatus(`松开连接：与紧接的 ${pitchName(source.pitch)} 连成延音`);
        } else {
          setTieHint(null);
          setStatus("拖音尾延长：拖到紧接的下一个同音高音的符头上松开");
        }
        return;
      }
      const drag = dragRef.current;
      lastPointerRef.current = { clientX: event.clientX, clientY: event.clientY };
      if (drag) {
        const { x, y } = toRenderCoords(event);
        const measure = rowOfTick(result, drag.grabTick);
        const row = result.tickRows.get(measure) ?? [];
        if (row.length === 0) {
          return;
        }
        // 轻量状态：拖动中只更新状态行（落格在 pointer up）。
        // 587：拖动落位口径上收 render.ts dragPlacementTick——指针仍在本音起点格点
        // （无横向移动意图）保持起点 tick，移到别的格点才按被拖音时值相容起点吸附
        // （561 拖动语义不变）；修复拆分产生的「起点不在时值相容网格点」的音符
        // 竖向拖动被误判 tickChanged → 重叠拒绝 → 音高改动被丢弃。
        // 568：音高读数=相对位移换算（与 pointerup 落位同一函数），布局位移不影响。
        const tick = dragPlacementTick(result, measure, x, drag.grabTick, drag.lengthTicks);
        const pitch = dragPitchForDelta(drag.grabPitch, drag.grabClientY, drag.grabStepY, event.clientY) ?? pitchAtY(result, measure, y);
        setStatus(`拖动中 → ${tick / GRID_PER_BEAT} 拍${pitch !== null ? ` · ${pitchName(pitch)}` : ""}（松开落格）`);
        return;
      }
      // 580：铅笔或选择工具下悬停在音符（符头/符杆/符尾/附点或时值范围）上 →
      // 淡淡高亮并提示右键拆分方式或不可拆原因；空白处清空。
      if (!editingLocked && (mode === "note" || mode === "select")) {
        const { x: hx, y: hy } = toRenderCoords(event);
        const domTick = findDomGlyphNoteTickAt(svgHostRef.current, result, event.clientX, event.clientY);
        const hitSplit = resolveSplitTargetAtPoint({
          result,
          notes: buffer.working.notes,
          x: hx,
          y: hy,
          gridStepTicks,
          domGlyphNoteTick: domTick
        });
        setHoverSplit(hitSplit);
        // 615：音尾热区悬停披露（光标样式 + 测试锚点；值不变不重置状态）。
        const tieTailNow = resolveTieTailAtPoint({ result, notes: buffer.working.notes, x: hx, y: hy });
        const tailId = tieTailNow?.note.id ?? "";
        setTieTailHover((prev) => (prev === tailId ? prev : tailId));
      } else {
        setHoverSplit(null);
        setTieTailHover((prev) => (prev === "" ? prev : ""));
      }
      // 554 悬停预览：铅笔工具下鼠标在谱表上移动 → 半透明预览音符（位置=吸附
      // 结果）；移出由 onPointerLeave 隐藏。落音仍是点击即写入（pointerdown 清
      // 预览，重渲染后由 renderSeq effect 按新布局重算重现）。
      // 565：虚影就是落点——与点击落音共用 computePreview（同一吸附、同一中心
      // 偏移、同一延音链近似）。
      if (mode !== "note" || editingLocked) {
        return;
      }
      const { x, y } = toRenderCoords(event);
      const hit = hitTest(result, x, y);
      if (!hit) {
        setPreview(null);
        return;
      }
      setPreview(computePreview(event.clientX, event.clientY));
    },
    [toRenderCoords, snapPlacementTick, computePreview, mode, editingLocked, pitch, duration, buffer.working, gridStepTicks]
  );

  const onOverlayPointerUp = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      const drag = dragRef.current;
      dragRef.current = null;
      // 555：橡皮拖擦手势结束（拖动与擦除互斥，同一手势只占一路）。
      eraseRef.current = false;
      if (editingLocked) return;
      const result = renderResultRef.current;
      // 615 SCORE-TIE-GESTURE-1：延音拖接收口——落点判定走 tieGestureVerdict 纯
      // 函数（与单测同一口径）。建立成功=setBuffer(tieEstablish)（缓冲分叉监视
      // 自动压撤销栈 → Ctrl+Z 天然覆盖）；非法目标不改缓冲，状态行给原因并高亮
      // 「下一个音」（tieHint reject）。近零位移=普通单击：只选中源音，不进任何
      // 落位/延音逻辑。
      const tieDrag = tieDragRef.current;
      tieDragRef.current = null;
      if (tieDrag && result) {
        const source = buffer.working.notes.find((note) => note.id === tieDrag.kernelId);
        if (!source) {
          return;
        }
        const dx = event.clientX - tieDrag.startClientX;
        const dy = event.clientY - tieDrag.startClientY;
        if (Math.hypot(dx, dy) < 4) {
          setSelection({ kernelId: source.id, tick: Math.round(source.startBeats * GRID_PER_BEAT) });
          setPitchValue(source.pitch);
          setStatus(`已选中 ${source.id} · ${pitchName(source.pitch)}（拖动=移动/改音高，松开落格）`);
          return;
        }
        const { x: ux, y: uy } = toRenderCoords(event);
        const domTick = findDomGlyphNoteTickAt(svgHostRef.current, result, event.clientX, event.clientY);
        const dropped = resolveSplitTargetAtPoint({
          result,
          notes: buffer.working.notes,
          x: ux,
          y: uy,
          gridStepTicks,
          domGlyphNoteTick: domTick
        });
        const verdict = tieGestureVerdict({ notes: buffer.working.notes, sourceId: source.id, droppedId: dropped?.note.id ?? null });
        const endTick = Math.round((source.startBeats + source.lengthBeats) * GRID_PER_BEAT);
        const next = nextTieCandidateNote(buffer.working.notes, endTick, source.id);
        if (verdict.kind === "establish") {
          setTieHint(null);
          if (next) {
            setBuffer((current) => tieEstablish(current, source.id, next.id));
            setStatus(`延音建立 ${source.id} + ${next.id}`);
          }
          return;
        }
        setStatus(verdict.reason);
        const rejectBox = verdict.highlightNext && next ? tieNoteHighlightBox(result, next) : null;
        setTieHint(rejectBox ? { kind: "reject", noteId: next ? next.id : "", box: rejectBox } : null);
        return;
      }
      if (!drag || !result) {
        return;
      }
      const { x, y } = toRenderCoords(event);
      const measure = rowOfTick(result, drag.grabTick);
      const row = result.tickRows.get(measure) ?? [];
      if (row.length === 0) {
        setStatus("拖动取消（无网格行）");
        return;
      }
      // 587：拖动落位口径上收 render.ts dragPlacementTick——指针仍在本音起点格点时
      // 保持起点 tick（竖向拖动=只改音高，不再被时值相容吸附误判为横向移动）；
      // 移到别的格点才按被拖音时值相容起点吸附（561 拖动落位语义不变）；
      // 无相容锚点/几何缺席 → 内部回退 554 最近位置点 / 连续换算。
      const tick = dragPlacementTick(result, measure, x, drag.grabTick, drag.lengthTicks);
      // 568：单击门——纵向位移小于半个音级且横向落位不变=原地松开，只保留选中
      // （状态行维持「已选中…」），不进落位逻辑（音高/位置零变化；真栈探针：
      // 选中信息撑高工具栏 → 谱表下移 46px → 绝对 y 现算把 D5 改成 F6）。
      const dyClient = event.clientY - drag.grabClientY;
      if (drag.grabStepY > 0 && Math.abs(dyClient) < drag.grabStepY / 2 && tick === drag.grabTick) {
        return;
      }
      // 568：音高=按下音高按相对纵向位移换算（同一函数同一读数，拖动中布局位移
      // 不影响落位）；几何缺席回退绝对 y 现算（pitchAtY）。
      const pitch = dragPitchForDelta(drag.grabPitch, drag.grabClientY, drag.grabStepY, event.clientY) ?? pitchAtY(result, measure, y);
      const note = buffer.working.notes.find((item) => item.id === drag.kernelId);
      if (!note) {
        return;
      }
      const tickChanged = tick !== drag.grabTick;
      const pitchChanged = pitch !== null && pitch !== drag.grabPitch;
      if (!tickChanged && !pitchChanged) {
        setStatus("拖动取消（未移动）");
        return;
      }
      const newStart = Math.max(0, tick);
      // 553：拖动落位不得使音符末尾超出片段长度。
      if (tickChanged && newStart + drag.lengthTicks > clipLengthTicks) {
        setStatus("超出答题范围");
        return;
      }
      // 566 B：长音拖动落位同样只允许常规分组起点（否则落不下并提示）。
      if (tickChanged) {
        const dragBlocked = longPlacementHint(result, newStart, drag.lengthTicks);
        if (dragBlocked) {
          setStatus(dragBlocked);
          return;
        }
      }
      // 561：重叠不移动（左键永不切短别的音；与铅笔落音/光标写音同一判定同一提示）。
      if (tickChanged && spanOverlapsNote(buffer.working, newStart, newStart + drag.lengthTicks, drag.kernelId)) {
        setStatus("这里已有音——先擦掉，或换一个位置");
        return;
      }
      if (tickChanged && pitchChanged) {
        setBuffer((current) => dragNote(current, drag.kernelId, newStart, pitch));
        setStatus(`移动 ${drag.kernelId} → ${newStart / GRID_PER_BEAT} 拍 · ${pitchName(pitch)}`);
      } else if (pitchChanged) {
        // 462：竖直拖=只改音高（时间跨度不变，不走 paint 覆盖）。
        setBuffer((current) => setPitch(current, drag.kernelId, pitch));
        setStatus(`音高 ${drag.kernelId} → ${pitchName(pitch)}（时值位不变）`);
      } else {
        setBuffer((current) => dragNote(current, drag.kernelId, newStart));
        setStatus(`移动 ${drag.kernelId} → ${newStart / GRID_PER_BEAT} 拍`);
      }
    },
    [buffer.working, toRenderCoords, snapPlacementTick, editingLocked, clipLengthTicks, longPlacementHint, gridStepTicks]
  );

  // 554 光标逐音输入：在光标处落一个所选时值的音——音高沿用上一个音（没有则取
  // 音高下拉当前值），写入后光标前进到该音末尾（放不下=超出答题范围，拒绝并提示，
  // 光标不动）。回车/空格（铅笔工具下、编辑器获得焦点时）与「在光标处写一个音」
  // 按钮（data-score-step）共用本入口。
  const stepAtCaret = useCallback(() => {
    if (editingLocked) return;
    if (caretTick + duration > clipLengthTicks) {
      setStatus("超出答题范围");
      return;
    }
    // 566 B（B7）：长音在光标处写入同样只允许常规分组起点，否则落不下并提示。
    const caretResult = renderResultRef.current;
    if (caretResult) {
      const caretBlocked = longPlacementHint(caretResult, caretTick, duration);
      if (caretBlocked) {
        setStatus(caretBlocked);
        return;
      }
    }
    // 561：光标处写音撞已有音 → 不写入（与铅笔落音/拖动同一判定同一提示），
    // 光标不动。逐音输入主路径不受影响（光标在上一音末尾，不重叠）。
    if (spanOverlapsNote(buffer.working, caretTick, caretTick + duration)) {
      setStatus("这里已有音——先擦掉，或换一个位置");
      return;
    }
    const notes = buffer.working.notes;
    const stepPitch = notes.length > 0 ? notes[notes.length - 1].pitch : pitch;
    setBuffer((current) => placeNote(current, stepPitch, caretTick, duration));
    setPitchValue(stepPitch);
    setCaretTick(Math.min(caretTick + duration, clipLengthTicks));
    setStatus(`逐音写入 @ ${measureBeatLabel(caretTick)} · ${pitchName(stepPitch)}`);
  }, [editingLocked, caretTick, duration, clipLengthTicks, buffer.working, pitch, measureBeatLabel, longPlacementHint]);

  // 564：本地编辑撤销（覆盖落音/删除/拆音/延音/时值/清空/拖动等一切缓冲变化）；
  // 重做对称。空栈 fail-honest 提示不动作。撤销后清选中（被撤销的音可能不存在）。
  const undoLastEdit = useCallback(() => {
    const result = undoEdit(editHistoryRef.current, buffer);
    if (!result) {
      setStatus("没有可撤销的编辑");
      return;
    }
    editHistoryRef.current = result.history;
    lastBufferRef.current = result.buffer;
    setBuffer(result.buffer);
    setSelection(null);
    setStatus(`已撤销（还可撤销 ${result.history.undoStack.length} 步）`);
  }, [buffer]);

  const redoLastEdit = useCallback(() => {
    const result = redoEdit(editHistoryRef.current, buffer);
    if (!result) {
      setStatus("没有可重做的编辑");
      return;
    }
    editHistoryRef.current = result.history;
    lastBufferRef.current = result.buffer;
    setBuffer(result.buffer);
    setSelection(null);
    setStatus(`已重做（还可重做 ${result.history.redoStack.length} 步）`);
  }, [buffer]);

  // 缓冲分叉监视：任何未经「重基」路径的缓冲变化=一次本地编辑 → 压栈、清重做。
  useEffect(() => {
    if (buffer === lastBufferRef.current) {
      return;
    }
    editHistoryRef.current = pushEditHistory(editHistoryRef.current, lastBufferRef.current);
    lastBufferRef.current = buffer;
  }, [buffer]);

  // 564：空格 = 空一格——光标前进一个所选时值、不落音（超出答题范围提示且
  // 光标不动）。光标移动不入撤销栈（输入位置，非编辑内容）。
  const skipCaretForward = useCallback(() => {
    if (editingLocked) return;
    if (caretTick + duration > clipLengthTicks) {
      setStatus("超出答题范围");
      return;
    }
    setCaretTick(caretTick + duration);
    setStatus(`空一格 @ ${measureBeatLabel(caretTick)}`);
  }, [editingLocked, caretTick, duration, clipLengthTicks, measureBeatLabel]);

  // 554/564：回车=在光标处写一个音；空格=空一格。只在事件目标=编辑器根（根 div
  // 获得焦点）时接管——焦点在工具栏按钮/输入框上时保留原生激活语义，不劫持。
  const onRootKeyDown = useCallback(
    (event: React.KeyboardEvent<HTMLDivElement>) => {
      // 564：Ctrl+Z / Ctrl+Shift+Z 撤销 / 重做（任意工具；输入控件焦点时不劫持）。
      if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === "z") {
        const target = event.target as HTMLElement | null;
        const tag = target?.tagName ?? "";
        if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") {
          return;
        }
        event.preventDefault();
        if (event.shiftKey) {
          redoLastEdit();
        } else {
          undoLastEdit();
        }
        return;
      }
      if (mode !== "note") return;
      if (event.target !== event.currentTarget) return;
      if (event.key === "Enter") {
        event.preventDefault();
        stepAtCaret();
        return;
      }
      if (event.key === " ") {
        event.preventDefault();
        skipCaretForward();
      }
    },
    [mode, stepAtCaret, skipCaretForward, undoLastEdit, redoLastEdit]
  );

  // 580：布局或模型变更（如拆音/撤销/切工具）后同步重算悬停高亮态。
  useEffect(() => {
    if (editingLocked || (mode !== "note" && mode !== "select")) {
      setHoverSplit(null);
      return;
    }
    const last = lastPointerRef.current;
    const result = renderResultRef.current;
    if (!last || !result) {
      setHoverSplit(null);
      return;
    }
    const { x, y } = toRenderCoords(last);
    const domTick = findDomGlyphNoteTickAt(svgHostRef.current, result, last.clientX, last.clientY);
    setHoverSplit(
      resolveSplitTargetAtPoint({
        result,
        notes: buffer.working.notes,
        x,
        y,
        gridStepTicks,
        domGlyphNoteTick: domTick
      })
    );
  }, [renderSeq, mode, editingLocked, buffer.working.notes, gridStepTicks, toRenderCoords]);

  // 564 + 580：右键拆音——谱面覆盖层内拦掉浏览器原生右键菜单。
  // 命中语义：右键点在音符（符头/符杆/符尾/连杆/附点，或其时值范围内任意位置）
  // = 拆开该音；拆点优先取点击处内部网格点，若点在字形上或吸附到起终点则回退中点
  // 所在格点（等距取靠后格点）。空白处提示「这里没有可拆的音」；最短时值说明原因。
  const onOverlayContextMenu = useCallback(
    (event: React.MouseEvent<HTMLDivElement>) => {
      event.preventDefault();
      if (editingLocked) return;
      const result = renderResultRef.current;
      if (!result) return;
      const { x, y } = toRenderCoords(event);
      const domTick = findDomGlyphNoteTickAt(svgHostRef.current, result, event.clientX, event.clientY);
      const resolved = resolveSplitTargetAtPoint({
        result,
        notes: buffer.working.notes,
        x,
        y,
        gridStepTicks,
        domGlyphNoteTick: domTick
      });
      if (!resolved) {
        setStatus("这里没有可拆的音");
        return;
      }
      if (!resolved.splittable || resolved.splitTick === null) {
        setStatus(resolved.reason || "该音在当前网格下不能再拆");
        return;
      }
      const splitTick = resolved.splitTick;
      setBuffer((current) => tieRelease(current, resolved.note.id, splitTick));
      setStatus(`拆分 ${resolved.note.id} @ ${splitTick / GRID_PER_BEAT} 拍`);
    },
    [editingLocked, toRenderCoords, buffer.working.notes, gridStepTicks]
  );

  // 564：拆分等价按钮（无右键的设备）——选中音从中点拆成两半。
  const onSplitSelected = useCallback(() => {
    if (!selection) {
      setStatus("先点选一个音符再拆分（或直接右键点音的中间）");
      return;
    }
    const note = buffer.working.notes.find((item) => item.id === selection.kernelId);
    if (!note) {
      return;
    }
    const startTick = Math.round(note.startBeats * GRID_PER_BEAT);
    const endTick = Math.round((note.startBeats + note.lengthBeats) * GRID_PER_BEAT);
    const midTick = startTick + Math.floor((endTick - startTick) / 2);
    if (midTick <= startTick || midTick >= endTick) {
      setStatus("音太短，拆不出两半");
      return;
    }
    setBuffer((current) => tieRelease(current, selection.kernelId, midTick));
    setStatus(`拆分 ${selection.kernelId} @ ${midTick / GRID_PER_BEAT} 拍`);
  }, [selection, buffer.working]);

  // 569：时值面板只管下一个要落的音——不改任何已有音（修改已有音的时值：
  // 展前右键拆音缩短 + 延音接续加长；批量改时值展后项）。附点四分（6 tick）经
  // 「附点」按钮进入输入时值集（561 吸附口径：≥3 tick 的时值只落拍线）。
  const setDurationInput = useCallback(
    (next: ScoreDuration) => {
      setDurationValue(next);
      // 561：记录同 clip 的时值选择（重挂恢复载体；无 target 本地模式不记录）。
      if (clipID) {
        lastDurationByClipID.set(clipID, next);
      }
    },
    [clipID]
  );

  // 573：工具栏按钮点击不抢编辑器焦点——mousedown preventDefault 阻断焦点转移
  // （浏览器在 mousedown 默认动作里转移焦点，事件冒泡到 fieldset 时取消仍有效）；
  // 点击前焦点在编辑器根或根内控件（音高下拉）→ 保持不动；不在（body/说明框）→
  // 点击后把焦点交给根。键盘 Tab+回车激活按钮不产生 mousedown → 原生语义保留。
  // 下拉/输入框目标不拦（原生语义不变）。
  const onToolbarMouseDown = useCallback((event: React.MouseEvent) => {
    const target = event.target as HTMLElement | null;
    const tag = target?.tagName ?? "";
    if (tag === "SELECT" || tag === "INPUT" || tag === "TEXTAREA") {
      return;
    }
    event.preventDefault();
    const root = rootRef.current;
    if (!root) {
      return;
    }
    const active = document.activeElement;
    if (active && root.contains(active)) {
      return; // 点击前焦点已在编辑器内 → 保持
    }
    root.focus({ preventScroll: true }); // 573 修正：不引起滚动
  }, []);
  const onToggleDot = useCallback(() => {
    if (!selection) {
      // 569：无选中音 = 切换**输入时值**的附点（四分↔附点四分；八分↔附点八分；
      // 566 B：二分↔附点二分），只在任务网格允许的时值集合内切换（八分网格下
      // 八分/附点八分不在面板集 → 提示）；十六分/全音符无附点格 → 提示。下一个
      // 落的音带附点并按 561 只落拍线。
      // dotToggleTargetTicks 入参=拍（它内部换算 tick）；duration 是 tick。
      const targetTicks = dotToggleTargetTicks(duration / GRID_PER_BEAT);
      if (targetTicks === null) {
        setStatus(duration === 16 ? "全音符没有附点格（本卡不含附点全音符）" : "十六分没有附点格（选八分或四分再加附点）");
        return;
      }
      // 允许集（569/561 追问口径）：八分网格只允许 四分↔附点四分（4↔6）；
      // 十六分网格 附点开关 2↔3、4↔6 全允许（554 时值面）。
      const targetAllowed =
        gridMode === "eighth"
          ? (duration === 4 && targetTicks === 6) || (duration === 6 && targetTicks === 4)
          : true;
      if (!targetAllowed) {
        setStatus("八分不可加附点（八分网格：附点只对四分生效）");
        return;
      }
      setDurationInput(targetTicks as ScoreDuration);
      setStatus(`输入时值 = ${DURATION_LABELS[targetTicks as ScoreDuration]}（下一个音带附点）`);
      return;
    }
    const note = buffer.working.notes.find((item) => item.id === selection.kernelId);
    if (note) {
      // 554：八分网格下八分不可加附点（附点只对四分生效）——模型不变，状态行显形。
      if (gridMode === "eighth" && Math.round(note.lengthBeats * GRID_PER_BEAT) === 2) {
        setStatus("八分不可加附点（八分网格：附点只对四分生效）");
        return;
      }
      // 553：附点切换若使音符末尾超出片段长度 → 拒绝（不写入）。
      const targetTicks = dotToggleTargetTicks(note.lengthBeats);
      if (targetTicks !== null) {
        const startTicks = Math.round(note.startBeats * GRID_PER_BEAT);
        if (startTicks + targetTicks > clipLengthTicks) {
          setStatus("超出答题范围");
          return;
        }
      }
    }
    setBuffer((current) => toggleDot(current, selection.kernelId));
    setStatus(`附点切换 ${selection.kernelId}`);
  }, [selection, buffer.working, clipLengthTicks, gridMode, duration, durationChoices, setDurationInput]);

  const onSetDuration = useCallback(
    (next: ScoreDuration) => {
      setDurationInput(next);
      setStatus(`输入时值 = ${DURATION_LABELS[next]}（下一个音）`);
    },
    [setDurationInput]
  );

  // 462：音高下拉双语义——无选中=设定下一次放符音高（显示用）；有选中=显式改写
  // 选中音符音高（edit.setPitch；与竖直拖动同原语，时间跨度不变）。
  const onPitchSelect = useCallback(
    (next: number) => {
      setPitchValue(next);
      if (selection) {
        const note = buffer.working.notes.find((item) => item.id === selection.kernelId);
        if (note && note.pitch !== next) {
          setBuffer((current) => setPitch(current, selection.kernelId, next));
          setStatus(`音高改写 ${selection.kernelId} → ${pitchName(next)}`);
          return;
        }
      }
      setStatus(`放置音高 → ${pitchName(next)}（点击谱面按谱线落音高）`);
    },
    [selection, buffer.working]
  );

  const onTieEstablish = useCallback(() => {
    if (!selection) {
      setStatus("先点选一个音符再建立延音");
      return;
    }
    const note = buffer.working.notes.find((item) => item.id === selection.kernelId);
    if (!note) {
      return;
    }
    const endTick = Math.round((note.startBeats + note.lengthBeats) * GRID_PER_BEAT);
    const nextNote = buffer.working.notes
      .filter((item) => item.pitch === note.pitch && Math.round(item.startBeats * GRID_PER_BEAT) === endTick)
      .sort((a, b) => a.id.localeCompare(b.id))[0];
    if (!nextNote) {
      setStatus("相邻同音高音符不存在：延音建立需要尾部相接的同音高音符");
      return;
    }
    setBuffer((current) => tieEstablish(current, selection.kernelId, nextNote.id));
    setStatus(`延音建立 ${selection.kernelId} + ${nextNote.id}`);
  }, [buffer.working, selection]);

  const onTieRelease = useCallback(() => {
    if (!selection) {
      setStatus("先点选延音链上的符号再解除延音");
      return;
    }
    if (selectionChainTicks.length <= 1) {
      setStatus("选中音符不是延音链（单符号）");
      return;
    }
    // 在点击符号之后断链：点的是链首符号→在其末符号边界断；否则在点击符号起点断。
    const idx = selectionChainTicks.indexOf(selection.tick);
    const splitTick = idx <= 0 ? selectionChainTicks[1] : selection.tick;
    setBuffer((current) => tieRelease(current, selection.kernelId, splitTick));
    setStatus(`延音解除 ${selection.kernelId} @ ${splitTick / GRID_PER_BEAT} 拍`);
  }, [selection, selectionChainTicks]);

  const onDelete = useCallback(() => {
    if (!selection) {
      setStatus("先点选一个音符再删除");
      return;
    }
    setBuffer((current) => deleteNote(current, selection.kernelId));
    setStatus(`删除 ${selection.kernelId}`);
    setSelection(null);
  }, [selection]);

  // 555 清空：确认后清掉片段内全部音符（只改本地缓冲；写入仍需「写入内核」
  // 确认，「放弃修改」可回到内核状态）。
  const onClearAllConfirm = useCallback(() => {
    const count = buffer.working.notes.length;
    setBuffer((current) => ({
      base: current.base,
      working: { timeSignature: current.working.timeSignature, notes: [] },
      nextLocalID: current.nextLocalID
    }));
    setSelection(null);
    setClearConfirmOpen(false);
    setStatus(`已清空片段内全部音符（${count} 个）；「放弃修改」可回到内核状态`);
  }, [buffer.working]);

  const onDiscard = useCallback(() => {
    if (applying.current || loading) return;
    const rebased = createEditBuffer(buffer.base);
    lastBufferRef.current = rebased;
    editHistoryRef.current = createEditHistory(); // 564：放弃修改=全丢，撤销栈清空
    setBuffer(rebased);
    setSelection(null);
    setConfirmOpen(false);
    setClearConfirmOpen(false);
    setApplyState("idle");
    setStatus("已放弃本地修改（回到基线）");
    if (!ready) setRetry((value) => value + 1);
  }, [buffer.base, loading, ready]);

  // 555：切换工具即清悬停预览（预览语义只在铅笔工具下成立）。615：延音提示态同清。
  useEffect(() => {
    setPreview(null);
    setTieHint(null);
    setTieTailHover("");
    tieDragRef.current = null;
  }, [mode]);

  // ---- 451 草稿侧栏动作 -----------------------------------------------------
  // 守卫基线：内核装载/写入进行中、草稿请求进行中一律锁定；缓冲有未写入修改时
  // 载入/新建拒绝执行（fail-honest 显形，不静默丢弃用户内容）。
  const draftLocked = draftBusy || loading || applyState === "busy";
  // 保存 tempo：空输入=用会话 tempo（内核快照值；本地模式退缺省 120），非空输入
  // 必须为有限正值——保存载荷的 tempo 是显式快照，不参与任何推导（契约 §3.4）。
  const draftSessionTempo = snapshot?.tempoBPM ?? DRAFT_FALLBACK_TEMPO;
  const draftTempoValue = draftTempo.trim() === "" ? null : Number(draftTempo);
  const draftTempoValid =
    draftTempoValue === null || (Number.isFinite(draftTempoValue) && draftTempoValue > 0);
  const draftEffectiveTempo = draftTempoValue !== null && draftTempoValid ? (draftTempoValue as number) : draftSessionTempo;
  const draftNameValid = draftName.trim().length > 0;

  const onDraftNew = useCallback(() => {
    if (!draftBridge || draftLocked) return;
    if (dirty) {
      setStatus("有未写入的修改：先保存为草稿或放弃修改，再新建草稿（不静默丢弃）");
      return;
    }
    // 新建=清空工作缓冲（0 音符；记谱层按休止渲染）；base 不动，放弃修改可回基线。
    const rebased = { base: buffer.base, working: { timeSignature: buffer.working.timeSignature, notes: [] }, nextLocalID: buffer.nextLocalID };
    lastBufferRef.current = rebased;
    editHistoryRef.current = createEditHistory(); // 564：草稿载入/新建=缓冲替换会话，撤销栈清空
    setBuffer(rebased);
    setDraftActiveID("");
    setDraftName("");
    setStatus("已新建空白草稿缓冲（0 音符；编辑后用「保存为草稿」入库，不写轨道）");
  }, [draftBridge, draftLocked, dirty, buffer]);

  const onDraftLoad = useCallback(
    async (row: ScoreDraftRow) => {
      if (!draftBridge || draftBridge.kind !== "agent" || draftLocked) return;
      if (dirty) {
        setStatus("有未写入的修改：先保存为草稿或放弃修改，再载入草稿（不静默丢弃）");
        return;
      }
      setDraftBusy(true);
      try {
        const result = await draftBridge.load(row.assetID);
        if (!result.ok) {
          setStatus(`草稿载入失败：${result.error}`);
          return;
        }
        const loaded = result.value;
        // 载入=替换工作音符行；会话拍号/容器/tempo 保持（应用目标仍是当前绑定
        // 片段的既有治理链），草稿自身的快照在行内与状态行如实披露。
        setBuffer({
          base: buffer.base,
          working: { timeSignature: buffer.working.timeSignature, notes: loaded.notes },
          nextLocalID: buffer.nextLocalID
        });
        setDraftActiveID(row.assetID);
        setDraftName(loaded.record.displayName || "");
        const sigLabel = (sig: { numerator: number; denominator: number }) => `${sig.numerator}/${sig.denominator}`;
        const restLabel = loaded.notes.length === 0 ? "（休止草稿：记谱按休止渲染）" : "";
        const sigNote =
          loaded.record.timeSignature.denominator !== buffer.working.timeSignature.denominator ||
          loaded.record.timeSignature.numerator !== buffer.working.timeSignature.numerator
            ? `；草稿拍号 ${sigLabel(loaded.record.timeSignature)} 与当前 ${sigLabel(buffer.working.timeSignature)} 不同——仅载入音符行`
            : "";
        const tempoNote =
          loaded.record.tempoBPM > 0 && Math.abs(loaded.record.tempoBPM - draftSessionTempo) > 1e-9
            ? `；草稿 tempo ${loaded.record.tempoBPM}bpm（当前会话 ${draftSessionTempo}bpm）`
            : "";
        const velocityNote =
          loaded.nonDefaultVelocityCount > 0
            ? `；${loaded.nonDefaultVelocityCount} 个非默认力度（v1 工作台不保留力度，保存按 100）`
            : "";
        setStatus(
          `已载入草稿「${loaded.record.displayName || row.assetID}」${restLabel}（${loaded.notes.length} 音符）${sigNote}${tempoNote}${velocityNote}`
        );
      } finally {
        setDraftBusy(false);
      }
    },
    [draftBridge, draftLocked, dirty, buffer, draftSessionTempo]
  );

  const onDraftSaveAsk = useCallback(() => {
    if (!draftBridge || draftLocked) return;
    setDraftDeleteTarget(null);
    setDraftSaveOpen(true);
  }, [draftBridge, draftLocked]);

  const onDraftSaveConfirm = useCallback(async () => {
    if (!draftBridge || draftBridge.kind !== "agent" || draftBusy || !draftTempoValid) return;
    setDraftBusy(true);
    try {
      const result = await draftBridge.save({
        displayName: draftName,
        timeSignature: buffer.working.timeSignature,
        tempoBPM: draftEffectiveTempo,
        containerLengthBeats: clipLengthBeats,
        notes: buffer.working.notes,
        assetID: draftActiveID || undefined,
        sourceNote: DRAFT_SOURCE_NOTE
      });
      setDraftSaveOpen(false);
      if (!result.ok) {
        setStatus(`草稿保存失败：${result.error}`);
        return;
      }
      setDraftActiveID(result.value.assetID);
      setStatus(
        `已保存草稿「${result.value.displayName}」（${result.value.noteCount === 0 ? "休止草稿" : `${result.value.noteCount} 音符`}，容器 ${result.value.containerLengthBeats} 拍；存于工程包，未写入轨道）`
      );
      await refreshDrafts();
    } finally {
      setDraftBusy(false);
    }
  }, [draftBridge, draftBusy, draftTempoValid, draftName, buffer.working, draftEffectiveTempo, clipLengthBeats, draftActiveID, refreshDrafts]);

  const onDraftDeleteAsk = useCallback(
    (row: ScoreDraftRow) => {
      if (!draftBridge || draftLocked) return;
      setDraftSaveOpen(false);
      setDraftPromoteTarget(null);
      setDraftDeleteTarget(row);
    },
    [draftBridge, draftLocked]
  );

  const onDraftDeleteConfirm = useCallback(async () => {
    const row = draftDeleteTarget;
    if (!draftBridge || draftBridge.kind !== "agent" || draftBusy || !row) return;
    setDraftBusy(true);
    try {
      const result = await draftBridge.remove(row.assetID);
      setDraftDeleteTarget(null);
      if (!result.ok) {
        setStatus(`草稿删除失败：${result.error}`);
        return;
      }
      if (draftActiveID === row.assetID) {
        setDraftActiveID("");
        setDraftName("");
      }
      setStatus(`已删除草稿「${row.displayName || row.assetID}」（剩余 ${result.value.remainingDraftCount} 条）`);
      await refreshDrafts();
    } finally {
      setDraftBusy(false);
    }
  }, [draftBridge, draftBusy, draftDeleteTarget, draftActiveID, refreshDrafts]);

  // SCORE-DRAFT-PROMOTE-1 (452)：显式转正（T9 唯一写轨路径）。每行「转正…」
  // 打开确认对话框（目标轨必填=显式选轨；起拍缺省 0=轨首），确认后经 452
  // promote_score_draft 单次 confirmed 提交；回执含 harness 回读核对结果与
  // draft_still_present（复制语义）。回读不一致=桥面 fail-honest，不面显成功。
  const onDraftPromoteAsk = useCallback(
    (row: ScoreDraftRow) => {
      if (!draftBridge || draftLocked) return;
      setDraftSaveOpen(false);
      setDraftDeleteTarget(null);
      setDraftPromoteTrack("");
      setDraftPromoteStart("");
      setDraftPromoteTarget(row);
    },
    [draftBridge, draftLocked]
  );

  const draftPromoteStartValue = Number(draftPromoteStart); // Number("")=0；NaN=非法
  const draftPromoteStartValid = Number.isFinite(draftPromoteStartValue) && draftPromoteStartValue >= 0;
  const draftPromoteTrackValid = draftPromoteTrack.trim().length > 0;

  const onDraftPromoteConfirm = useCallback(async () => {
    const row = draftPromoteTarget;
    if (!draftBridge || draftBridge.kind !== "agent" || draftBusy || !row) return;
    if (!draftPromoteTrackValid || !draftPromoteStartValid) return;
    setDraftBusy(true);
    try {
      const result = await draftBridge.promote({
        assetID: row.assetID,
        targetTrack: draftPromoteTrack,
        startBeats: draftPromoteStartValue
      });
      setDraftPromoteTarget(null);
      if (!result.ok) {
        setStatus(`草稿转正失败：${result.error}`);
        return;
      }
      const value = result.value;
      const trackLabel = value.trackName || value.trackID || "目标轨";
      if (!value.draftStillPresent) {
        setStatus(
          `已转正 clip ${value.clipID}（轨道 ${trackLabel}），但草稿库回执未确认草稿仍在（draft_still_present=false）——请刷新草稿列表核对，此异常如实披露`
        );
      } else if (value.restPromote) {
        setStatus(
          `已把草稿「${row.displayName || row.assetID}」转正为轨道 ${trackLabel} 的休止 clip ${value.clipID}（容器 ${value.containerLengthBeats} 拍回读一致；草稿保留，可重复转正）`
        );
      } else {
        setStatus(
          `已把草稿「${row.displayName || row.assetID}」转正到轨道 ${trackLabel}：clip ${value.clipID}，${value.noteCount} 音符回读一致（草稿保留，可重复转正）`
        );
      }
      await refreshDrafts();
    } finally {
      setDraftBusy(false);
    }
  }, [draftBridge, draftBusy, draftPromoteTarget, draftPromoteTrack, draftPromoteTrackValid, draftPromoteStartValue, draftPromoteStartValid, refreshDrafts]);

  const applyPatch = useMemo(() => buildApplyPatch(buffer, clipLengthBeats), [buffer, clipLengthBeats]);

  // 555：提交即写入的 promise 解析（每条出口恰好解析一次；重复调用无害）。
  const resolveLessonSubmit = (outcome: ScorePanelSubmitOutcome) => {
    const resolve = lessonSubmitResolve.current;
    if (resolve) {
      lessonSubmitResolve.current = null;
      resolve(outcome);
    }
  };

  // 555 提交即写入并提交：未修改=clean（不进确认框）；有修改=弹**既有**确认框
  // （文案「写入内核并提交本步」，不得跳过）。确认→写入并等内核回读就绪
  // （applyPatch 完成+缓冲重基）后返回 applied；取消→canceled；失败→failed。
  const submitForLesson = useCallback(async (): Promise<ScorePanelSubmitOutcome> => {
    if (!dirty) {
      return "clean";
    }
    if (applyState === "busy" || loading) {
      return "failed";
    }
    return new Promise<ScorePanelSubmitOutcome>((resolve) => {
      lessonSubmitResolve.current = resolve;
      setConfirmPurpose("lesson");
      setConfirmOpen(true);
    });
  }, [dirty, applyState, loading]);

  useImperativeHandle(imperativeRef, () => ({ submitForLesson }), [submitForLesson]);

  const onConfirmApply = useCallback(async () => {
    if (applying.current) return;
    if (!activeKernel || !target || !ready || loading) {
      setStatus(kernelFactory ? "尚未成功装载当前片段，无法写入；请重新选择或装载" : "未连接内核（本地模式）：apply 需真实 agent 栈");
      setApplyState("error");
      // 555：提交即写入路径——确认框关闭并如实解析 failed（不静默挂起）。
      if (lessonSubmitResolve.current) {
        setConfirmOpen(false);
        resolveLessonSubmit("failed");
      }
      return;
    }
    const token = generation.current;
    const current = () => generation.current === token && live.current.targetKey === targetKey && live.current.targetValid;
    applying.current = true;
    setApplyState("busy");
    try {
      if (validateTarget && !(await validateTarget(target))) throw new Error("工程或片段已变化，未执行写入");
      if (!current()) return;
      // M3：applyPatch 内部已完成 回读+验证（A5：比对一致才返回 ok；桥即真栈链）。
      const applied = await activeKernel.applyPatch(applyPatch);
      if (!current()) return;
      if (!applied.ok) {
        setStatus(`写入失败：${applied.error}`);
        setApplyState("error");
        // 失败也关确认框：错误已在状态行显形，缓冲保留可继续编辑或放弃
        // （渲染面烟测实证：留开的模态会遮挡后续操作）。
        setConfirmOpen(false);
        resolveLessonSubmit("failed");
        return;
      }
      if (validateTarget && !(await validateTarget(target))) throw new Error("写入后工程或片段已变化，请重新装载核对结果");
      if (!current()) return;
      const rebased = createEditBuffer(applied.value.model);
      lastBufferRef.current = rebased;
      editHistoryRef.current = createEditHistory(); // 564：写入内核后撤销栈清空（卡面语义）
      setBuffer(rebased);
      setSnapshot(applied.value);
      setClipLengthBeats(applied.value.clipLengthBeats);
      setStatus("已写入内核并回读验证一致（已保存）");
      setApplyState("saved");
      setConfirmOpen(false);
      setSelection(null);
      // 555：内核回读就绪（缓冲已重基）才解析 applied——判分读的是内核里的片段。
      resolveLessonSubmit("applied");
    } catch (failure) {
      if (current()) {
        setStatus(`写入未确认：${failure instanceof Error ? failure.message : String(failure)}`);
        setLoadedKey("");
        setApplyState("error");
        setConfirmOpen(false);
        resolveLessonSubmit("failed");
      }
    } finally {
      if (current()) applying.current = false;
    }
  }, [activeKernel, applyPatch, target, targetKey, ready, loading, validateTarget, kernelFactory]);

  const kernelTag = kernelFactory ? "connected" : "local";

  // M4 游标位置（快照+playhead 都在场才换算；clip 外或渲染范围外=不画）。
  const cursor =
    snapshot && playheadSeconds !== null && renderResultRef.current
      ? cursorPosition(
          renderResultRef.current,
          playheadClipBeats(playheadSeconds, snapshot.clipStartSeconds, snapshot.tempoBPM),
          buffer.working.timeSignature.numerator
        )
      : null;

  // 554 输入光标几何：渲染坐标（renderSeq 保证渲染 effect 重绘后用最新几何重排）。
  // 光标 tick 落在小节内位置点上取其 x；在两位置点之间（或末尾边界）取线性内插
  // /末点。纯呈现——断言锚在 data-score-caret-tick（根）与 data-score-caret（线）。
  const caretGeom = (() => {
    void renderSeq;
    const result = renderResultRef.current;
    if (!result) {
      return null;
    }
    const spans = notation.measureSpans;
    let index = 0;
    for (let i = 0; i < spans.length; i++) {
      if (spans[i].startTick <= caretTick) {
        index = i;
      }
    }
    const bounds = result.staveBounds.get(index);
    const anchors = result.gridAnchors.get(index);
    if (!bounds || !anchors || anchors.length === 0) {
      return null;
    }
    let x = anchors[anchors.length - 1].x;
    for (let i = 0; i < anchors.length; i++) {
      if (anchors[i].tick === caretTick) {
        x = anchors[i].x;
        break;
      }
      if (anchors[i].tick > caretTick && i > 0) {
        const a = anchors[i - 1];
        const b = anchors[i];
        x = b.tick === a.tick ? b.x : a.x + ((caretTick - a.tick) / (b.tick - a.tick)) * (b.x - a.x);
        break;
      }
    }
    return { x, y: bounds.y, height: bounds.height };
  })();

  // 555 选中信息读数（「第 N 小节第 X 拍起 · 长 Y 拍 · 音高」；无选中=空串）。
  // 561：从后半拍起的音若被记谱成两个八分延音链，补一句说明——让学生知道画面上
  // 两个连着的八分是同一个音。链条形态由推导事件核对（fail-honest：不是「两个
  // 八分」形态就不加注，不硬凑文案）。
  const selectionInfo = (() => {
    if (!selectedNote) {
      return "";
    }
    const startTick = Math.round(selectedNote.startBeats * GRID_PER_BEAT);
    const base = `${measureBeatLabel(startTick)}起 · 长 ${selectedNote.lengthBeats} 拍 · 音高 ${pitchName(selectedNote.pitch)}`;
    const chain = notation.events.filter((event) => event.kernelId === selectedNote.id && event.kind === "note");
    if (startTick % GRID_PER_BEAT === 2 && chain.length === 2 && chain.every((event) => event.sizeSixteenths === 2)) {
      return `${base}；从后半拍起，记谱写成两个八分延音`;
    }
    return base;
  })();

  // 577：谱面画布当前宽高与可见横向视口（供所有绝对定位覆盖元素边界夹逼，绝不撑出滚动条）。
  const stageElement = svgHostRef.current?.parentElement ?? null;
  const stageContentWidth = lastRenderWidthRef.current > 0 ? lastRenderWidthRef.current : 720;
  const stageContentHeight = renderResultRef.current?.height ?? 180;
  const stageViewportLeft = stageElement?.scrollLeft ?? 0;
  const stageViewportWidth = stageElement && stageElement.clientWidth > 0 ? stageElement.clientWidth : stageContentWidth;

  const cursorBox = cursor
    ? clampBoxInStage(cursor.x, cursor.y, 2, cursor.height, stageContentWidth, stageContentHeight)
    : null;
  const caretBox = caretGeom
    ? clampBoxInStage(caretGeom.x, caretGeom.y, 2, caretGeom.height, stageContentWidth, stageContentHeight)
    : null;
  const dropLineBox = preview
    ? clampBoxInStage(preview.x, preview.lineTop, 1, preview.lineHeight, stageContentWidth, stageContentHeight)
    : null;
  const dropLabelLayout = preview
    ? computeDropLabelLayout({
        anchorX: preview.x,
        lineTop: preview.lineTop,
        lineHeight: preview.lineHeight,
        labelWidth:
          dropLabelMeasured && dropLabelMeasured.text === previewLabelText
            ? dropLabelMeasured.width
            : estimateDropLabelWidth(previewLabelText),
        labelHeight:
          dropLabelMeasured && dropLabelMeasured.text === previewLabelText
            ? dropLabelMeasured.height
            : 14,
        containerWidth: stageContentWidth,
        containerHeight: stageContentHeight,
        viewportLeft: stageViewportLeft,
        viewportWidth: stageViewportWidth
      })
    : null;
  // 577：虚影半宽 6px / 半高 4.5px——常规格点全在安全区内原值不动（保持 565
  // 虚影中心=锚点+半符头），仅当极端音高或边界外指针才夹逼，防伸出容器。
  const previewX = preview ? Math.max(6, Math.min(preview.x, Math.max(6, stageContentWidth - 6))) : 0;
  const previewY = preview ? Math.max(5, Math.min(preview.y, Math.max(5, stageContentHeight - 5))) : 0;
  // 580：悬停拆音高亮盒与状态栏提示文案（不污染既有点击动作的 status 文案）。
  const hoverSplitBox = hoverSplit
    ? (() => {
        const clamped = clampBoxInStage(
          hoverSplit.highlightBox.left,
          hoverSplit.highlightBox.top,
          hoverSplit.highlightBox.width,
          hoverSplit.highlightBox.height,
          stageContentWidth,
          stageContentHeight
        );
        return {
          left: clamped.left,
          top: clamped.top,
          width: Math.min(hoverSplit.highlightBox.width, Math.max(0, stageContentWidth - clamped.left)),
          height: clamped.height
        };
      })()
    : null;
  // 615：悬停音符的延音可延长提示——该音尾部相接的下一个音同音高才提示（不硬凑：
  // 隔休止/音高不同不给「可延长」字样）。与 580 拆分提示拼在同一行。
  const hoverTieHintText = (() => {
    if (!hoverSplit) return "";
    const next = nextTieCandidateNote(buffer.working.notes, hoverSplit.endTick, hoverSplit.note.id);
    if (!next || next.pitch !== hoverSplit.note.pitch || Math.round(next.startBeats * GRID_PER_BEAT) !== hoverSplit.endTick) {
      return "";
    }
    return "拖音尾到后一个音可延长";
  })();
  const hoverHintText = (() => {
    if (!hoverSplit) return "";
    const tieSuffix = hoverTieHintText ? `；${hoverTieHintText}` : "";
    if (!hoverSplit.splittable || hoverSplit.splitTick === null) {
      return hoverSplit.reason + tieSuffix;
    }
    const span = notation.measureSpans[hoverSplit.measure];
    const beatNum = span ? Number(((hoverSplit.splitTick - span.startTick) / GRID_PER_BEAT + 1).toFixed(2)) : hoverSplit.splitTick / GRID_PER_BEAT + 1;
    if (hoverSplit.splitSource === "midpoint") {
      return `右键拆分：从中间拆开（第 ${beatNum} 拍）${tieSuffix}`;
    }
    return `右键拆分：在第 ${beatNum} 拍处拆开${tieSuffix}`;
  })();
  // 615：延音提示高亮盒（同 580 hoverSplitBox 的边界夹逼口径，绝不撑滚动条）。
  const tieHintBox = tieHint
    ? (() => {
        const clamped = clampBoxInStage(
          tieHint.box.left,
          tieHint.box.top,
          tieHint.box.width,
          tieHint.box.height,
          stageContentWidth,
          stageContentHeight
        );
        return {
          left: clamped.left,
          top: clamped.top,
          width: Math.min(tieHint.box.width, Math.max(0, stageContentWidth - clamped.left)),
          height: clamped.height
        };
      })()
    : null;

  return (
    <div ref={rootRef} className="score-workbench" data-score-root tabIndex={0} onKeyDown={onRootKeyDown} data-score-mode={mode} data-score-duration={duration} data-score-dirty={dirty ? "true" : "false"} data-score-kernel={kernelTag} data-score-note-count={buffer.working.notes.length} data-score-selection={selection?.kernelId ?? ""} data-score-status={status} data-score-apply-state={applyState} data-score-model={serializeModel(buffer.working)} data-score-timesig={snapshot?.timeSignatureLabel ?? "local-2/4"} data-score-tempo={snapshot ? String(snapshot.tempoBPM) : ""} data-score-clip-start-seconds={snapshot?.clipStartSeconds ?? ""} data-score-cursor-beat={cursor ? cursor.beat.toFixed(3) : ""} data-score-cursor-playing={transportPlaying ? "true" : "false"} data-score-clip-id={clipID} data-score-loaded-target={loadedKey} data-score-write-ready={ready ? "true" : "false"} data-score-measure-count={String(notation.measures)} data-score-caret-tick={String(caretTick)} data-score-max-render-width={String(effectiveMaxRenderWidth)} data-score-tie-tail={tieTailHover}>
      <fieldset className="score-toolbar" disabled={editingLocked} aria-label="谱面编辑工具" onMouseDown={onToolbarMouseDown}>
        <div className="score-tool-group" role="group" aria-label="输入模式">
          <button type="button" className={`score-tool ${mode === "select" ? "active" : ""}`} data-score-mode-select onClick={() => setMode("select")} title="选择：单击选中，拖动移动或改音高，点空白取消选中">
            <ToolIconSelect />
            选择
          </button>
          <button type="button" className={`score-tool ${mode === "note" ? "active" : ""}`} data-score-mode-note onClick={() => setMode("note")} title="铅笔：在谱上点一下落一个音">
            <ToolIconPencil />
            铅笔
          </button>
          <button type="button" className={`score-tool ${mode === "rest" ? "active" : ""}`} data-score-mode-rest onClick={() => setMode("rest")} title="休止：点在哪里，就从那里空出所选时值，光标移到后面">
            <ToolIconRest />
            休止
          </button>
          <button type="button" className={`score-tool ${mode === "erase" ? "active" : ""}`} data-score-mode-erase onClick={() => setMode("erase")} title="橡皮：点音符删除，按住拖过连续擦">
            <ToolIconErase />
            橡皮
          </button>
        </div>
        <div className="score-tool-group" role="group" aria-label="时值">
          {durationChoices.map((value) => (
            <button key={value} type="button" className={`score-tool ${duration === value ? "active" : ""}`} data-score-dur={value} onClick={() => onSetDuration(value)}>
              {DURATION_LABELS[value]}
            </button>
          ))}
        </div>
        <label className="score-tool score-pitch">
          音高
          <select data-score-pitch value={pitch} onChange={(event) => onPitchSelect(Number(event.currentTarget.value))}>
            {PITCH_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
        <div className="score-tool-group" role="group" aria-label="符号操作">
          {/* 569：附点双语义——无选中=切换输入时值的附点（常可用）；有选中=改选中音。 */}
          <button type="button" className="score-tool" data-score-toggle-dot onClick={onToggleDot}>
            附点
          </button>
          {/* 615 SCORE-TIE-GESTURE-1 可发现性：未选中不再纯灰禁用——保持可点击，
              点击给「先点选一个音符再建立延音」状态行提示（onTieEstablish 既有
              无选中分支）；title 悬停说明手势与按钮两条路径。样式用 score-tool--hint
              弱化但可点（fieldset disabled=编辑锁定时仍整体禁用）。 */}
          <button
            type="button"
            className={`score-tool${selection ? "" : " score-tool--hint"}`}
            data-score-tie-establish
            data-score-tie-ready={selection ? "true" : "false"}
            onClick={onTieEstablish}
            title="延音接续：把选中的音与紧接其后的同音高音连成一个长音；也可以直接从音尾拖到下一个音（未选中时点击会提示先点选一个音符）"
          >
            延音接续
          </button>
          <button type="button" className="score-tool" data-score-tie-release onClick={onTieRelease} disabled={!selection || selectionChainTicks.length <= 1}>
            解除延音
          </button>
          <button type="button" className="score-tool" data-score-delete onClick={onDelete} disabled={!selection}>
            删除
          </button>
          {/* 564 拆分（右键拆音的等价按钮，无右键设备用）：选中音从中间拆成两半。 */}
          <button
            type="button"
            className="score-tool"
            data-score-split
            onClick={onSplitSelected}
            disabled={!selection}
            title="拆分：把选中的音从中间拆成两个（各自继承音高、独立发音）；也可直接右键点音的中间"
          >
            拆分
          </button>
          {/* 555 清空：确认后清掉片段内全部音符；「放弃修改」可回到内核状态。 */}
          <button type="button" className="score-tool" data-score-clear-all onClick={() => setClearConfirmOpen(true)} disabled={editingLocked || buffer.working.notes.length === 0}>
            清空
          </button>
        </div>
        {/* 554 光标逐音输入：与回车/空格等效的光标落音入口（音高沿用上一个音）。 */}
        <div className="score-tool-group" role="group" aria-label="逐音输入">
          <button type="button" className="score-tool" data-score-step onClick={stepAtCaret} disabled={editingLocked} title="在光标处写一个所选时值的音（回车/空格等效）">
            在光标处写一个音
          </button>
        </div>
      </fieldset>
      {/* 568：选中信息独立恒高行——空时占位，选中/取消不改变工具栏与谱表布局
          （真栈：行内放时把工具栏撑高一行，谱表下移 46px，音高被改）。锚点
          data-score-selection-info 保留（555 断言面不变），data-score-selection-line
          为布局回归断言锚。 */}
      <div className="score-selection-line" data-score-selection-line>
        <span className="score-selection-info" data-score-selection-info={selectionInfo}>
          {selectionInfo}
        </span>
      </div>
      <div className="score-main">
        {/* 581：谱面容器宽度上限走行内自定义属性（同一常量同时驱动 SVG 渲染宽度
            与 CSS max-width/居中）——流内=1200（578 不回退），聚焦浮层=1800。 */}
        <div className="score-stage" data-score-stage style={{ "--score-stage-max-width": `${effectiveMaxRenderWidth}px` } as CSSProperties}>
          {/* 565：svg-host 的 4px 内边距已随 CSS 移除——虚影/光标线/随谱游标仍为
              stage 子元素，但 stage 原点=SVG 原点（重挂进 svg-host 不可行：
              renderScoreInto 每次清空容器会吞掉 React 子树）。 */}
          <div className="score-svg-host" ref={svgHostRef} data-score-svg />
          {/* 615 SCORE-TIE-GESTURE-1：延音拖接提示高亮——hover=拖接中指针下的可连接
              目标；reject=非法落点后高亮「下一个音」并配合状态行原因。不撑滚动条。 */}
          {tieHint && tieHintBox && (
            <div
              className={`score-tie-hint score-tie-hint--${tieHint.kind}`}
              data-score-tie-hint={tieHint.kind}
              data-score-tie-hint-note={tieHint.noteId}
              style={{
                left: `${tieHintBox.left}px`,
                top: `${tieHintBox.top}px`,
                width: `${tieHintBox.width}px`,
                height: `${tieHintBox.height}px`
              }}
            />
          )}
          {/* 580 SCORE-SPLIT-UX-1：悬停在音符（字形或时值范围）时的淡淡高亮（不撑滚动条）。 */}
          {hoverSplit && hoverSplitBox && (
            <div
              className={`score-split-highlight ${hoverSplit.splittable ? "score-split-highlight--splittable" : "score-split-highlight--locked"}`}
              data-score-split-highlight={hoverSplit.note.id}
              data-score-split-highlight-splittable={hoverSplit.splittable ? "true" : "false"}
              style={{
                left: `${hoverSplitBox.left}px`,
                top: `${hoverSplitBox.top}px`,
                width: `${hoverSplitBox.width}px`,
                height: `${hoverSplitBox.height}px`
              }}
            />
          )}
          {cursor && cursorBox && (
            <div
              className="score-cursor"
              data-score-cursor
              data-score-cursor-measure={cursor.measure}
              style={{ left: `${cursorBox.left}px`, top: `${cursorBox.top}px`, height: `${cursorBox.height}px` }}
            />
          )}
          {/* 554 输入光标线（落音后光标=该音末尾；回车/空格/按钮在光标处写音）。 */}
          {caretGeom && caretBox && (
            <div
              className="score-caret"
              data-score-caret
              data-score-caret-tick={String(caretTick)}
              style={{ left: `${caretBox.left}px`, top: `${caretBox.top}px`, height: `${caretBox.height}px` }}
            />
          )}
          {/* 554/565 悬停虚影：就是落点——中心=锚点+半符头，落在音高线上；从
              半拍起会被写成延音链的时值给两个头 + 连线（近似）；参考线 + 拍位
              标签让学生看清落的是哪一格。577：标签按容器与视口边界自动翻侧/夹逼，
              所有覆盖元素均不伸出 .score-stage。 */}
          {preview && dropLineBox && dropLabelLayout && (
            <>
              <div
                className="score-drop-line"
                data-score-drop-line
                style={{ left: `${dropLineBox.left}px`, top: `${dropLineBox.top}px`, height: `${dropLineBox.height}px` }}
              />
              <div
                ref={dropLabelRef}
                className="score-drop-label"
                data-score-drop-label
                data-score-drop-align={dropLabelLayout.align}
                style={{ left: `${dropLabelLayout.left}px`, top: `${dropLabelLayout.top}px` }}
              >
                {previewLabelText}
              </div>
              <div
                className="score-preview"
                data-score-preview
                data-score-preview-tick={String(preview.tick)}
                data-score-preview-pitch={String(preview.pitch)}
                data-score-preview-duration={String(duration)}
                data-score-preview-split={preview.splitTick !== null ? String(preview.splitTick) : undefined}
                style={{ left: `${previewX}px`, top: `${previewY}px` }}
              >
                <span className="score-preview-head" />
                {preview.splitTick !== null && preview.splitX !== null && (
                  <>
                    <span
                      className="score-preview-tie"
                      style={{ left: 0, width: `${Math.max(0, Math.min(preview.splitX, stageContentWidth - 6) - previewX)}px` }}
                    />
                    <span className="score-preview-head" style={{ left: `${Math.min(preview.splitX, stageContentWidth - 6) - previewX}px` }} />
                  </>
                )}
              </div>
            </>
          )}
          <div
            className="score-overlay"
            ref={overlayRef}
            data-score-overlay
            aria-disabled={editingLocked}
            style={{ width: `${stageContentWidth}px`, height: `${stageContentHeight}px` }}
            onPointerDown={(event) => {
              // 564：根 div 持焦点（tabIndex=0）——空格/回车/Ctrl+Z 等键盘手势
              // 在点过谱面后即可用（否则焦点留在 body，键盘事件到不了根）。
              // 573 修正：preventScroll——默认 focus 会把部分可见的编辑器滚进
              // 可视区（真栈 scrollTop +69 → 第一次点击音高跳 15 音级）。
              rootRef.current?.focus?.({ preventScroll: true });
              onOverlayPointerDown(event);
            }}
            onContextMenu={onOverlayContextMenu}
            onPointerMove={onOverlayPointerMove}
            onPointerUp={onOverlayPointerUp}
            onPointerLeave={() => {
              lastPointerRef.current = null;
              setPreview(null);
              setHoverSplit(null);
            }}
          />
        </div>
        {draftBridge && (
          <aside className="score-drafts" aria-label="草稿库" data-score-drafts data-score-drafts-state={draftState} data-score-draft-count={draftRows ? String(draftRows.length) : ""} data-score-draft-active={draftActiveID}>
            <div className="score-drafts-heading">
              <strong>草稿</strong>
              <span className="score-drafts-count">{draftRows ? `${draftRows.length} 条` : "…"}</span>
              <button type="button" className="score-tool secondary" data-score-draft-refresh onClick={() => void refreshDrafts()} disabled={draftLocked}>
                刷新
              </button>
            </div>
            <p className="score-drafts-note">草稿存于工程包内，绝不自动写入轨道。</p>
            {draftRows && draftRows.length === 0 && <p className="score-drafts-empty" data-score-drafts-empty>还没有草稿——编辑后点「保存为草稿」。</p>}
            {draftRows && draftRows.length > 0 && (
              <ul className="score-draft-list">
                {draftRows.map((row) => (
                  <li key={row.assetID} className="score-draft-row" data-score-draft-row data-score-draft-id={row.assetID} data-score-draft-state={row.state} data-score-draft-rest={row.isRest ? "true" : "false"} data-score-draft-active={draftActiveID === row.assetID ? "true" : "false"}>
                    <span className="score-draft-row-name">{row.displayName || row.assetID}</span>
                    <small>
                      {row.isRest ? "休止草稿" : `${row.noteCount} 音符`} · 容器 {row.containerLengthBeats} 拍 · {row.timeSignature.numerator}/{row.timeSignature.denominator} @ {row.tempoBPM}bpm
                    </small>
                    {row.state !== "present" && (
                      <small className="score-draft-warn">{row.state === "missing" ? "载荷文件丢失（行保留，可删除）" : "载荷与清单哈希不符（未静默替换）"}</small>
                    )}
                    {row.unknownFields && <small className="score-draft-warn">含未知字段（未来版本条目；转正将被拒绝）</small>}
                    <div className="score-draft-row-actions">
                      <button type="button" className="score-tool secondary" data-score-draft-load disabled={draftLocked || row.state === "missing"} onClick={() => void onDraftLoad(row)}>
                        载入
                      </button>
                      {/* 452：显式转正入口（T9）——确认对话框+显式目标轨后才写轨；
                          被标记（unknown_fields/哈希不符）或载荷缺失的行拒绝转正。 */}
                      <button
                        type="button"
                        className="score-tool secondary"
                        data-score-draft-promote
                        data-score-draft-promote-state="wired-452"
                        data-score-draft-promote-eligible={row.state === "present" && !row.promotionBlocked ? "true" : "false"}
                        disabled={draftLocked || row.state !== "present" || row.promotionBlocked}
                        title={
                          row.promotionBlocked
                            ? "该草稿被标记为不可转正（未知字段/哈希不符，R12）"
                            : row.state !== "present"
                              ? "载荷缺失或不一致，不能转正"
                              : "显式转正到目标轨（选轨+确认后单次执行；草稿保留）"
                        }
                        onClick={() => onDraftPromoteAsk(row)}
                      >
                        转正…
                      </button>
                      <button type="button" className="score-tool secondary" data-score-draft-delete disabled={draftLocked} onClick={() => onDraftDeleteAsk(row)}>
                        删除
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
            {draftState === "error" && (
              <p role="alert" className="score-drafts-error" data-score-drafts-error>
                草稿列表读取失败：{draftError}
              </p>
            )}
            {draftUsage && (draftUsage.countOver || draftUsage.bytesOver) && (
              <p className="score-draft-usage-over" data-score-draft-usage-over>
                草稿库超软上限（{draftUsage.detail || `${draftUsage.draftCount} 条 / ${draftUsage.totalBytes} 字节`}）——仅披露，不拒绝。
              </p>
            )}
            <div className="score-draft-save">
              <label className="score-draft-field">
                草稿名
                <input data-score-draft-name-input value={draftName} placeholder="如：八小节主题" onChange={(event) => setDraftName(event.currentTarget.value)} />
              </label>
              <label className="score-draft-field">
                保存 tempo（bpm；留空={draftSessionTempo}）
                <input data-score-draft-tempo-input value={draftTempo} placeholder={String(draftSessionTempo)} inputMode="decimal" onChange={(event) => setDraftTempo(event.currentTarget.value)} />
              </label>
              <div className="score-draft-actions-row">
                <button type="button" className="score-tool secondary" data-score-draft-new onClick={onDraftNew} disabled={draftLocked}>
                  新建草稿
                </button>
                <button type="button" className="score-tool primary" data-score-draft-save onClick={onDraftSaveAsk} disabled={draftLocked || !draftTempoValid}>
                  保存为草稿…
                </button>
              </div>
              <small className="score-draft-promote-note" data-score-draft-promote-note>
                转正=每行「转正…」显式入口（T9）：选轨+确认后才写轨，草稿保留可重复转正。
              </small>
            </div>
          </aside>
        )}
      </div>
      <div className="score-statusline">
        <span className="score-status-text" data-score-status-text>
          {status}
        </span>
        <span className="score-hover-hint" data-score-hover-hint={hoverHintText}>
          {hoverHintText}
        </span>
        <span className="score-diff" data-score-diff={dirty ? "true" : "false"}>
          {dirty ? `未保存：+${diff.added} -${diff.removed} ~${diff.changed}` : ready ? "与内核一致" : kernelFactory ? "尚未装载当前片段" : "本地模型"}
        </span>
      </div>
      <div className="score-actions">
        <button type="button" className="score-tool secondary" data-score-discard onClick={onDiscard} disabled={!dirty || loading || applyState === "busy"}>
          放弃修改
        </button>
        <button type="button" className="score-tool primary" data-score-apply onClick={() => { setConfirmPurpose("manual"); setConfirmOpen(true); }} disabled={!dirty || (!!kernelFactory && !ready) || loading || applyState === "busy"}>
          写入内核…
        </button>
      </div>
      {kernelFactory && !ready && targetValid && !loading && !dirty && <button type="button" className="score-tool secondary" data-score-reload onClick={() => setRetry((value) => value + 1)}>重新装载片段</button>}
      {confirmOpen && (
        <div className="score-confirm" data-score-confirm role="dialog" aria-label="写入确认">
          {/* 555：提交即写入复用本确认框（不得跳过）——lesson 用途加目的行文案。 */}
          {confirmPurpose === "lesson" && <p data-score-confirm-purpose>写入内核并提交本步</p>}
          <p>
            将以整段覆盖写入内核（replace_region，0–{applyPatch.region_length} 拍，{applyPatch.notes.length} 个音符，
            基线 +{diff.added} -{diff.removed} ~{diff.changed}）。此操作经治理确认链单次执行。
          </p>
          <div className="score-confirm-buttons">
            <button
              type="button"
              className="score-tool secondary"
              data-score-cancel-apply
              onClick={() => {
                setConfirmOpen(false);
                resolveLessonSubmit("canceled");
              }}
              disabled={applyState === "busy"}
            >
              取消
            </button>
            <button type="button" className="score-tool primary" data-score-confirm-apply onClick={() => void onConfirmApply()} disabled={applyState === "busy"}>
              {applyState === "busy" ? "写入中…" : "确认写入"}
            </button>
          </div>
        </div>
      )}
      {clearConfirmOpen && (
        <div className="score-confirm" data-score-clear-confirm role="dialog" aria-label="清空确认">
          <p>
            将清空本片段内全部音符（{buffer.working.notes.length} 个）；清掉的时间按休止呈现。此操作只改本地缓冲：
            写入仍需「写入内核」确认，「放弃修改」可回到内核状态。
          </p>
          <div className="score-confirm-buttons">
            <button type="button" className="score-tool secondary" data-score-clear-cancel onClick={() => setClearConfirmOpen(false)}>
              取消
            </button>
            <button type="button" className="score-tool primary" data-score-clear-confirm-apply onClick={onClearAllConfirm}>
              确认清空
            </button>
          </div>
        </div>
      )}
      {draftSaveOpen && (
        <div className="score-confirm" data-score-draft-save-confirm role="dialog" aria-label="保存草稿确认">
          <p data-score-draft-save-summary>
            {draftActiveID ? `将更新草稿 ${draftActiveID}` : "将新建草稿"}
            「{draftName.trim() || "（未命名——请填写草稿名）"}」：
            {buffer.working.notes.length === 0 ? "休止草稿" : `${buffer.working.notes.length} 音符`}，容器 {clipLengthBeats} 拍，
            {buffer.working.timeSignature.numerator}/{buffer.working.timeSignature.denominator} @ {draftEffectiveTempo}bpm。
            载荷为工作台本地缓冲；草稿存于工程包内，不写入轨道。
          </p>
          <div className="score-confirm-buttons">
            <button type="button" className="score-tool secondary" data-score-draft-save-confirm-cancel onClick={() => setDraftSaveOpen(false)} disabled={draftBusy}>
              取消
            </button>
            <button type="button" className="score-tool primary" data-score-draft-save-confirm-apply onClick={() => void onDraftSaveConfirm()} disabled={draftBusy || !draftNameValid || !draftTempoValid}>
              {draftBusy ? "保存中…" : draftActiveID ? "确认更新草稿" : "确认保存草稿"}
            </button>
          </div>
        </div>
      )}
      {draftDeleteTarget && (
        <div className="score-confirm" data-score-draft-delete-confirm role="dialog" aria-label="删除草稿确认">
          <p>
            将永久删除草稿「{draftDeleteTarget.displayName || draftDeleteTarget.assetID}」（{draftDeleteTarget.assetID}）的清单行与 .mid
            载荷。此操作不可撤销，列表/重开路径不会自行删行。
          </p>
          <div className="score-confirm-buttons">
            <button type="button" className="score-tool secondary" data-score-draft-delete-confirm-cancel onClick={() => setDraftDeleteTarget(null)} disabled={draftBusy}>
              取消
            </button>
            <button type="button" className="score-tool primary" data-score-draft-delete-confirm-apply onClick={() => void onDraftDeleteConfirm()} disabled={draftBusy}>
              {draftBusy ? "删除中…" : "确认删除"}
            </button>
          </div>
        </div>
      )}
      {draftPromoteTarget && (
        <div className="score-confirm" data-score-draft-promote-confirm role="dialog" aria-label="转正确认">
          <p data-score-draft-promote-summary>
            将把草稿「{draftPromoteTarget.displayName || draftPromoteTarget.assetID}」转正到目标轨（复制语义：草稿保留、可重复转正）。
            {draftPromoteTarget.isRest
              ? "休止草稿将生成空容器 clip（显式容器长度）。"
              : `${draftPromoteTarget.noteCount} 音符将写入新 clip。`}
            容器 {draftPromoteTarget.containerLengthBeats} 拍；写轨后 agent 回读核对一致才报成功，绝不自动选轨。
          </p>
          <label className="score-draft-field">
            目标轨（轨道 id 或名称；必填）
            <input
              data-score-draft-promote-track-input
              value={draftPromoteTrack}
              placeholder="如：旋律轨 或 1007"
              onChange={(event) => setDraftPromoteTrack(event.currentTarget.value)}
            />
          </label>
          <label className="score-draft-field">
            起拍（拍；留空=0=轨首）
            <input
              data-score-draft-promote-start-input
              value={draftPromoteStart}
              placeholder="0"
              inputMode="decimal"
              onChange={(event) => setDraftPromoteStart(event.currentTarget.value)}
            />
          </label>
          <div className="score-confirm-buttons">
            <button type="button" className="score-tool secondary" data-score-draft-promote-confirm-cancel onClick={() => setDraftPromoteTarget(null)} disabled={draftBusy}>
              取消
            </button>
            <button
              type="button"
              className="score-tool primary"
              data-score-draft-promote-confirm-apply
              onClick={() => void onDraftPromoteConfirm()}
              disabled={draftBusy || !draftPromoteTrackValid || !draftPromoteStartValid}
            >
              {draftBusy ? "转正中…" : "确认转正"}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

// 568→565：拖动音高的相对换算——以按下时的音高为基准，按指针相对按下点的纵向
// 位移（client px ÷ 按下时的 stepY）换算音级。阶梯换算已上收 render.ts
// pitchShiftedByStaffSteps（568 本地镜像按 565 卡并掉）；grabStepY<=0（几何缺席）
// → null，调用方回退绝对读数 pitchAtY。
function dragPitchForDelta(grabPitch: number, grabClientY: number, grabStepY: number, clientY: number): number | null {
  if (!(grabStepY > 0)) {
    return null;
  }
  return pitchShiftedByStaffSteps(grabPitch, Math.round((clientY - grabClientY) / grabStepY));
}

function rowOfTick(result: RenderResult, tick: number): number {
  for (const [measure, bounds] of result.staveBounds) {
    const measureTicks = (result.tickRows.get(measure) ?? []).map(([t]) => t);
    if (measureTicks.length === 0) {
      continue;
    }
    const min = Math.min(...measureTicks);
    const max = Math.max(...measureTicks);
    if (tick >= min && tick <= max) {
      return measure;
    }
  }
  return 0;
}

// 默认内核桥：无 kernel prop 时=本地模式（fail-honest apply）。
export { createNoKernelBridge };
