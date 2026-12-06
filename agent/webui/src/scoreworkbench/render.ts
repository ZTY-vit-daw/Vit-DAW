// SCORE-WORKBENCH-1 M1：VexFlow 5 渲染薄适配层（风险 R4：锁版本 5.0.0，
// 唯一允许 import vexflow 的文件——API 漂移面收敛于此）。
// 369 spike 亲证：jsdom 无 canvas 只产生文本测量告警，渲染正常（生产浏览器无此问题）。
// 渲染形状：每小节一 stave（单声部）；beam 只连同拍内相邻 8/16 分（装饰性，不承担断言）；
// 延音 tie 用 VF5 camelCase 参数（firstNote/lastNote，369 实证漂移点）。
// 553 SCORE-ANSWER-CANVAS-1 增量：
//  - 最小总 tick 入参（RenderOptions.minTotalTicks → deriveNotation options）；
//  - 多小节布局：完整小节总数 ≤2 → 每行 1 小节（全宽，现状）；>2 → 每行 4 小节
//    （相邻 Stave x 连续放置=共用小节线；谱号只在每行第一个 Stave；拍号只在
//    首行首 Stave 或拍号变化处）；行高沿用 120；
//  - 空整小节渲染为 VexFlow `wr` 全休止（R2-W）；
//  - 位置点：每小节任务网格每格点的 x——有符号取符号起点，无符号用隐藏
//    GhostNote（第二声部，与真实声部一起 Formatter 对齐；VF5 实证：GhostNote
//    setWidth(0) 但参与 softmax 按tick 分布，格点 x 单调独立）；全休止小节用
//    Stave note 起点/终点线性内插。tickRows 增补格点；另出 gridAnchors；
//  - 拍线（整拍格点，谱表上下线之间，小节起终点不画，data-score-beat-line）
//    与小节序号（Stave 左上角，从 1 起，弱起行不占号，data-score-measure-number）；
//  - 命中检测由「按 y 找行」改为「按 (x, y) 找 Stave」（staveAt）。

import { Dot, Formatter, GhostNote, Renderer, Stave, StaveNote, StaveTie, Tuplet, Voice, Beam } from "vexflow";
import { deriveNotation, eventsAtMeasure, regularGroupSpanSize, SYMBOL_BY_SIZE, type DeriveOptions, type Notation, type NotationEvent, type NotationMeasureSpan, type SymbolSize } from "./derive";
import { beatsPerMeasure, GRID_PER_BEAT, type ModelGridPerBeat, type ScoreModel } from "./model";

export type TickXRow = Array<[tick: number, x: number]>;

/** 553：位置点（任务网格每格点的 x 坐标；命中吸附与光标/拍线共用）。 */
export type GridAnchor = { tick: number; x: number };

// ---- 508 SCORE-HIGHLIGHT-1：emphasis 图层（讲解高亮，纯呈现）----
// 高亮音集合由外部（课程/题库层）程序算出并传入，谱面只做呈现：不改推导语义、
// 不进内核回写、不占用既有选中/游标通道（三态并存测试见
// ScoreWorkbenchPanel.emphasis.test.tsx）。定位方式（卡面写明）：**pitch+onset**——
// {pitch: MIDI 0-127, startBeats: 拍（四分音符=1，相对 clip 起点，16 分网格）}。
// 匹配=与推导 note 事件 (pitch, tick) 精确比对（startBeats×GRID_PER_BEAT 回整数
// tick，无浮点容差，网格外目标直接不命中）；同一符号重复目标去重。未命中目标
// 不丢弃、不静默：如实在 RenderResult.emphasisUnmatched 披露（fail-honest——题库
// 登记与谱面内容不一致时显形，由消费端决定是否告警）。延音链按 onset 定位只高亮
// 起始符号（链上后续 tie 符号不扩高亮——集合语义=「哪些音出现的位置」，逐符号呈现）。
export type EmphasisTarget = { pitch: number; startBeats: number };

// 高亮样式：琥珀色系符头填充+描边——与既有选中态（蓝 #60a5fa 族）和随谱游标
// （红 rgba(239,68,68,.9) 竖线）视觉可区分；导出常量供单测/e2e data 层断言。
export const EMPHASIS_FILL = "#b45309";
export const EMPHASIS_STROKE = "#f59e0b";

export type EmphasisAnchor = {
  measure: number;
  tick: number;
  pitch: number;
  startBeats: number;
};

export type RenderResult = {
  svg: string;
  notation: Notation;
  // 每小节一行（553：键=小节序=推导行序；值含符号起点锚点 + 553 格点位置点）：
  // tick→x（命中检测与游标共用，行内单调；553 起锚点间隔 ≤1 tick 覆盖全行）。
  tickRows: Map<number, TickXRow>;
  // 每小节 stave 几何（命中检测定位 Stave——553 起 hitTest 按 (x,y)）。
  staveBounds: Map<number, { x: number; y: number; width: number; height: number }>;
  // 462 每小节谱线音高几何：topLineY=顶线（F5）的 y；stepY=一个自然音级的像素高
  // （半线距）。点击 y → pitchAtY；测试/烟测反算点击坐标 → yForPitch。
  pitchGeometry: Map<number, PitchGeometry>;
  // 553：位置点（每小节任务网格每格点的 x）——与 tickRows 同源（tickRows=
  // [tick,x] 对形式，gridAnchors=对象形式）；吸附/光标/拍线共用。
  gridAnchors: Map<number, GridAnchor[]>;
  // 508：emphasis 图层披露——实际渲染高亮的符号锚点（data 层断言「高亮数与位置」）
  // 与未命中目标集合（缺省空选项 = 两字段恒空数组，渲染面与改动前逐像素一致）。
  emphasisAnchors: EmphasisAnchor[];
  emphasisUnmatched: EmphasisTarget[];
  // 565 返修：实际绘制 x 读数（格式化后各 tickable 的 getAbsoluteX()——VexFlow
  // 画音符用的同一读数）。grid=ghost 格点、notes=符号起点（含网外）。anchors /
  // tickRows 必须逐 tick 等于这些值（±0.5px）；jsdom 相等性断言由此钉住「位置点
  // =实际字形位置」（零栈盲区：旧等式断言两边带同一偏差，量不出双加）。
  drawnX: {
    grid: Array<{ tick: number; x: number }>;
    notes: Array<{ tick: number; x: number }>;
  };
  height: number;
};

export type PitchGeometry = { topLineY: number; stepY: number };

export type RenderOptions = {
  width?: number;
  rowHeight?: number;
  // 508：外部传入高亮音集合（缺省 undefined = 无 emphasis 图层，行为与改动前一致）。
  emphasis?: EmphasisTarget[];
  // 553：最小总 tick（答题区画全）——透传 deriveNotation options（DERIVATION_RULES
  // §4）；缺席 = 推导与改动前逐项相同（谱面卡等只读路径零变化）。
  minTotalTicks?: number;
  // 554：任务网格声明（"eighth" = 八分网格：位置点只落偶数 tick；缺省 "sixteenth"
  // = 每 tick 一个位置点，553 行为）。只影响位置点（gridAnchors/吸附）；
  // 推导与既有内容渲染不受影响（16 分内容照常显示）。
  grid?: "eighth" | "sixteenth";
  // SCORE-TUPLET-1：网格比例（additive；缺省取 model.gridPerBeat ?? 4）。
  // 12 = 材料只读谱面（1/3 拍三连音）——渲染走「事件 tick 公式锚点」分支：
  // 不铺 GhostNote（1/12 拍无法用 VF 时值表示）、按 tupletGroup 画 Tuplet。
  // 编辑器不传 → 4=原路径逐字不变。
  gridPerBeat?: ModelGridPerBeat;
};

// resolveEmphasis：pitch+onset 目标 → 推导 note 事件锚点（见 EmphasisTarget 注）。
function resolveEmphasis(
  notation: Notation,
  targets: EmphasisTarget[]
): { anchors: EmphasisAnchor[]; unmatched: EmphasisTarget[] } {
  const eventByTick = new Map<number, { measure: number; pitch: number }>();
  for (const event of notation.events) {
    if (event.kind === "note" && event.pitch !== null) {
      eventByTick.set(event.tick, { measure: event.measure, pitch: event.pitch });
    }
  }
  const anchors: EmphasisAnchor[] = [];
  const unmatched: EmphasisTarget[] = [];
  const seen = new Set<number>();
  const grid = notation.gridPerBeat;
  for (const target of targets) {
    // SCORE-TUPLET-1：按推导网格换算（12 网格的 1/3 拍 tick 常带浮点尾数，
    // 用 1e-6 容差回整数；网格外目标仍不命中，不静默吸附）。
    const rawTick = target.startBeats * grid;
    const tick = Math.round(rawTick);
    const event = Math.abs(rawTick - tick) < 1e-6 ? eventByTick.get(tick) : undefined;
    if (!event || event.pitch !== target.pitch) {
      unmatched.push(target);
      continue;
    }
    if (seen.has(tick)) {
      continue;
    }
    seen.add(tick);
    anchors.push({ measure: event.measure, tick, pitch: target.pitch, startBeats: tick / grid });
  }
  return { anchors, unmatched };
}

// 553：缺省渲染宽度提到 720——多小节一行（每行 4 Stave）在 340px 下每 Stave 仅
// ~80px（谱头后不足 30px），点击精度不可用。只影响缺省宽度调用方（测试 + 宿主
// 无宽度时的面板回退）；只读卡均显式传宽（340/300）不受影响。
const DEFAULT_WIDTH = 720;
const DEFAULT_ROW_HEIGHT = 120;
const STAVE_LEFT = 12;
// 高音谱号+拍号占掉的谱头宽（每行第一个 Stave）——命中插值用拍线锚点而非谱头。
const CLEF_WIDTH = 52;
// 579 SCORE-ADAPTIVE-ROWS-1：按容器宽度、拍号与任务网格自适应计算每行小节数与最小宽。
// Chromium Bravura @40px 实测依据（配合 576 首格 12px + 末格 26px 留白）：
//  - 谱表左右外边距：STAVE_OUTER_MARGIN_PX = STAVE_LEFT(12) * 2 = 24px；
//  - 每行首谱表谱号+拍号额外预留：ROW_HEADER_RESERVE_PX = 64px（实测 m0 谱头 65.6px vs 无谱头 5px）；
//  - 每小节内部非格点留白：MEASURE_INTERNAL_PAD_PX = 43px（无谱头 5 + 首格 12 + 末格 26）；
//  - 十六分网格每格最小间距：MIN_SLOT_PX_SIXTEENTH = 24px（Bravura 符头 11.8px / 含描边 14px →
//    相邻符头净空 ≥10px；4/4 十六分 928px 每行 2 小节实测格距 25.1px、名义格宽 420/16 = 26.25px；
//    2/4 十六分最小体宽 211px → 928px 每行 3 小节、510px(900 视口) 每行 2 小节、480px 每行 1 小节）；
//  - 八分网格每格最小间距：MIN_SLOT_PX_EIGHTH = 36px（相邻八分+附点/符尾净空 ≥16px）；
//  - 短曲（≤2 小节，如实践一 4/4 两小节）保持每行 1 小节舒展阅读感，仅当每小节可用体宽
//    ≥ SHORT_SCORE_PAIR_MIN_BODY_PX(500px，即容器 ≥1088px 如 1198px) 才排 2 小节/行。
export const STAVE_OUTER_MARGIN_PX = STAVE_LEFT * 2;
export const ROW_HEADER_RESERVE_PX = 64;
export const MEASURE_INTERNAL_PAD_PX = 43;
export const MIN_SLOT_PX_SIXTEENTH = 24;
export const MIN_SLOT_PX_EIGHTH = 36;
export const SHORT_SCORE_PAIR_MIN_BODY_PX = 500;

export function minMeasureBodyWidth(beatsPerBar: number, grid: "eighth" | "sixteenth"): number {
  const safeBeats = Math.max(1, beatsPerBar);
  const slotsPerBeat = grid === "eighth" ? 2 : 4;
  const slots = Math.max(2, Math.round(safeBeats * slotsPerBeat));
  const slotPx = grid === "eighth" ? MIN_SLOT_PX_EIGHTH : MIN_SLOT_PX_SIXTEENTH;
  return (slots - 1) * slotPx + MEASURE_INTERNAL_PAD_PX;
}

export function minSingleMeasureScoreWidth(beatsPerBar: number, grid: "eighth" | "sixteenth"): number {
  return minMeasureBodyWidth(beatsPerBar, grid) + ROW_HEADER_RESERVE_PX + STAVE_OUTER_MARGIN_PX;
}

export function computeStavesPerRow(params: {
  width: number;
  measures: number;
  maxBeatsPerMeasure: number;
  grid: "eighth" | "sixteenth";
}): number {
  const total = Math.max(1, params.measures);
  if (total === 1) {
    return 1;
  }
  const usableBodyWidth = Math.max(0, params.width - STAVE_OUTER_MARGIN_PX - ROW_HEADER_RESERVE_PX);
  const baseBody = minMeasureBodyWidth(params.maxBeatsPerMeasure, params.grid);
  const perMeasureNeed = total <= 2 ? Math.max(baseBody, SHORT_SCORE_PAIR_MIN_BODY_PX) : baseBody;
  const fit = Math.floor(usableBodyWidth / perMeasureNeed);
  return Math.max(1, Math.min(total, fit));
}
// 553：拍线样式（浅色竖线；谱表上下线之间）与序号字体。
const BEAT_LINE_FILL = "rgba(120,120,128,0.35)";
const MEASURE_NUMBER_FONT_SIZE = 10;
const MEASURE_NUMBER_FILL = "#71717a";

export function midiPitchToKey(pitch: number): string {
  const names = ["c", "c#", "d", "d#", "e", "f", "f#", "g", "g#", "a", "a#", "b"];
  return `${names[pitch % 12]}/${Math.floor(pitch / 12) - 1}`;
}

// ---- 565：跨面板共享的音高/锚点常量 ----

// 虚影中心相对锚点（音符起点）的偏移：Bravura noteheadBlack 步进宽 ≈11.8px
// @40px 谱面字（567 REPORT 实测）→ 符头中心 = 起点 + 半宽 ≈5.9px。真栈验收
// （虚影中心 vs 落下音符头中心 ≤2px）依赖本常量与该字形一致。
export const NOTEHEAD_CENTER_OFFSET_PX = 5.9;

// 576 SCORE-LAST-SLOT-BARLINE-1：每小节首格左留白与末格右留白（Chromium Bravura
// @40px 实测）：
//  - 首格左留白（FIRST_SLOT_LEFT_PADDING_PX = 12）：stave.getNoteStartX() 紧挨
//    谱号/拍号右缘（实测 m0 拍号右缘 77.84 vs getNoteStartX 77.64；m2 谱号右缘
//    45.00 vs getNoteStartX 43.84），逐上下文抵消 VexFlow 默认左内边距后首格
//    音符会贴住谱头；补回 12px 后首格符头左缘距拍号/谱号右缘约 9.8–10.8px，
//    距无谱头小节的左小节线约 16px。
//  - 末格右留白（BARLINE_RIGHT_MARGIN_PX = 26）：slotX(rel) 是符头左缘（非中心）；
//    Bravura 实测黑符头右缘约 +13.0px（步进宽 11.8px）、附点音符右缘约 +19.8px、
//    孤立八分/十六分朝上符尾右缘约 +21.3–22.3px。留 26px 后：末格符头右缘距
//    小节线约 13px（>6px 清楚可见），附点与符尾均留在小节线内（≥3.7px 净空）。
export const NOTEHEAD_WIDTH_PX = NOTEHEAD_CENTER_OFFSET_PX * 2;
export const BARLINE_RIGHT_MARGIN_PX = 26;
export const FIRST_SLOT_LEFT_PADDING_PX = 12;

// 自然音级阶梯换算（568 拖动音高的唯一实现，替代 ScoreWorkbenchPanel 本地镜像）：
// steps 为谱面音级步数（y 向下=音更低，可为负）；经 c..b 阶梯取整并夹逼 C2..C7
//（与 pitchAtY 同口径；非自然音高的取整语义同 pitchAtY）。
export function pitchShiftedByStaffSteps(pitch: number, steps: number): number {
  if (steps === 0) {
    return pitch;
  }
  const raw = pitchForDiatonicIndex(diatonicIndexOfPitch(pitch) - steps);
  return Math.min(PITCH_CLAMP_HIGH, Math.max(PITCH_CLAMP_LOW, raw));
}

// ---- 462 SCORE-EDIT-PITCH-DRAG-1：谱线音高几何（点击位置→音高映射）----
// 高音谱号顶线（VF line 0）= F5（MIDI 77）；每半线距（spacing/2）= 一个自然音级。
// v1 音高输入面=自然音级（白键）：点击吸附最近谱线/间位；非自然音高（内核回写
// 数据）渲染仍走 midiPitchToKey（VF 自动画升号），yForPitch 按其自然字母位反算。

const DIATONIC_SEMITONES = [0, 2, 4, 5, 7, 9, 11]; // c d e f g a b
const PITCH_NAMES = ["C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"];
const F5_DIATONIC_INDEX = 5 * 7 + 3; // F5：octave*7+letter(F=3)
// 点击吸附的音高夹逼范围（C2..C7——谱面±数条加线的合理域；越界点击吸附到边界音级）。
const PITCH_CLAMP_LOW = 36;
const PITCH_CLAMP_HIGH = 96;

// pitch 的自然字母序位置（octave*7+letter）：非自然音级落到其低半音自然字母
// （VF 渲染惯例：c#/4 画在 c 线位上加升号）。
function diatonicIndexOfPitch(pitch: number): number {
  const octave = Math.floor(pitch / 12) - 1;
  const pc = ((pitch % 12) + 12) % 12;
  let letter = 0;
  for (let i = 0; i < DIATONIC_SEMITONES.length; i++) {
    if (DIATONIC_SEMITONES[i] <= pc) {
      letter = i;
    }
  }
  return octave * 7 + letter;
}

// 自然音级序位置 → MIDI 音高（F5 为原点，正 steps 向下）。
function pitchForDiatonicIndex(index: number): number {
  const octave = Math.floor(index / 7);
  const letter = index - octave * 7;
  return (octave + 1) * 12 + DIATONIC_SEMITONES[letter];
}

// pitchName：状态行/拖动反馈用（如 "C5"/"F#4"）。
export function pitchName(pitch: number): string {
  return `${PITCH_NAMES[((pitch % 12) + 12) % 12]}${Math.floor(pitch / 12) - 1}`;
}

// F5 顶线为原点的自然音级步数（正=顶线下方，负=上方）。
function stepsFromTopLine(pitch: number): number {
  return F5_DIATONIC_INDEX - diatonicIndexOfPitch(pitch);
}

// pitchAtY：行内点击 y → 最近谱线/间位的自然音高（clamp C2..C7）。y 越大=越靠下=
// 音越低（steps=顶线下方自然音级数）。几何缺席=null（调用方回退工具栏音高，不静默猜）。
export function pitchAtY(result: RenderResult, measure: number, y: number): number | null {
  const geo = result.pitchGeometry.get(measure);
  if (!geo || geo.stepY <= 0) {
    return null;
  }
  const steps = Math.round((y - geo.topLineY) / geo.stepY);
  const raw = pitchForDiatonicIndex(F5_DIATONIC_INDEX - steps);
  return Math.min(PITCH_CLAMP_HIGH, Math.max(PITCH_CLAMP_LOW, raw));
}

// yForPitch：pitchAtY 的逆（测试/烟测反算真实点击坐标用；非自然音高落其自然字母位）。
export function yForPitch(result: RenderResult, measure: number, pitch: number): number {
  const geo = result.pitchGeometry.get(measure);
  if (!geo) {
    throw new Error(`pitch geometry missing for measure ${measure}`);
  }
  return geo.topLineY + stepsFromTopLine(pitch) * geo.stepY;
}

// renderScoreInto：把模型推导结果渲染进容器（SVG），返回命中检测所需几何。
export function renderScoreInto(container: HTMLDivElement, model: ScoreModel, options: RenderOptions = {}): RenderResult {
  container.textContent = "";
  const width = options.width ?? DEFAULT_WIDTH;
  const rowHeight = options.rowHeight ?? DEFAULT_ROW_HEIGHT;
  // 553：最小总 tick 只在有值时传（缺席 = 推导与改动前逐项相同）。
  // SCORE-TUPLET-1：gridPerBeat 恒传（缺省 model.gridPerBeat ?? 4；编辑器=4 逐字不变）。
  const gridPerBeat: ModelGridPerBeat = options.gridPerBeat ?? model.gridPerBeat ?? GRID_PER_BEAT;
  const deriveOptions: DeriveOptions = {
    gridPerBeat,
    ...(options.minTotalTicks !== undefined && Number.isFinite(options.minTotalTicks) && options.minTotalTicks > 0
      ? { minTotalTicks: options.minTotalTicks }
      : {})
  };
  const notation = deriveNotation(model, deriveOptions);
  // 508：emphasis 目标解析在推导之后、渲染之前——只改符号样式，不动推导结果。
  const resolved = options.emphasis && options.emphasis.length > 0 ? resolveEmphasis(notation, options.emphasis) : { anchors: [], unmatched: [] };
  const emphasizedTicks = new Set(resolved.anchors.map((anchor) => anchor.tick));
  const renderer = new Renderer(container, Renderer.Backends.SVG);

  const staveWidth = width - STAVE_LEFT * 2;
  // 554：任务网格步长（八分网格=每 2 tick 一个位置点；缺省十六分=每 tick）。
  const gridStep = options.grid === "eighth" ? 2 : 1;
  // SCORE-TUPLET-1：12 网格走「公式锚点」分支（每模型 tick 一个锚点、不铺 ghost）。
  const isTupletGrid = gridPerBeat !== GRID_PER_BEAT;
  const anchorStep = isTupletGrid ? 1 : gridStep;
  const tickRows = new Map<number, TickXRow>();
  // 565 返修：实际绘制 x 读数（anchors 等式断言的对照面）
  const drawnGrid: Array<{ tick: number; x: number }> = [];
  const drawnNotes: Array<{ tick: number; x: number }> = [];
  const gridAnchors = new Map<number, GridAnchor[]>();
  const staveBounds = new Map<number, { x: number; y: number; width: number; height: number }>();
  const pitchGeometry = new Map<number, PitchGeometry>();
  const noteByTick = new Map<number, StaveNote>();

  // 492：渲染行序 = 推导行跨度（measureSpans）；弱起模型下行 0 是弱起行（照常画
  // 音符、不占小节号），其后为完整小节行。无弱起模型行数=notation.measures。
  // 579：每行小节数由容器宽度、最宽小节拍数与网格自适应决定；每行第一个 Stave
  // 额外预留 ROW_HEADER_RESERVE_PX 供谱号/拍号使用，后续 Stave 等宽，放不满的末行
  // 照常按同列宽排列、不拉伸。
  const spans: NotationMeasureSpan[] = notation.measureSpans;
  const rowCount = spans.length;
  const gridMode: "eighth" | "sixteenth" = options.grid === "eighth" ? "eighth" : "sixteenth";
  let maxBeats = beatsPerMeasure(model.timeSignature);
  for (const ts of notation.measureTimeSignatures.values()) {
    maxBeats = Math.max(maxBeats, beatsPerMeasure(ts));
  }
  const stavesPerRow = computeStavesPerRow({
    width,
    measures: rowCount,
    maxBeatsPerMeasure: maxBeats,
    grid: gridMode
  });
  const displayRows = Math.ceil(rowCount / stavesPerRow);
  const bodyWidthPerStave =
    stavesPerRow === 1 ? staveWidth : Math.max(60, (staveWidth - ROW_HEADER_RESERVE_PX) / stavesPerRow);
  const firstStaveWidth = stavesPerRow === 1 ? staveWidth : bodyWidthPerStave + ROW_HEADER_RESERVE_PX;
  const otherStaveWidth = bodyWidthPerStave;
  renderer.resize(width, rowHeight * displayRows + 8);
  const context = renderer.getContext();
  // 弱起行数（小节序号换算：完整小节从 1 编号，弱起行不占号——492）。
  const pickupRowCount = spans[0]?.pickup === true ? 1 : 0;

  for (let measure = 0; measure < rowCount; measure++) {
    const span = spans[measure];
    const displayRow = Math.floor(measure / stavesPerRow);
    const col = measure % stavesPerRow;
    const isFirstInRow = col === 0;
    const staveWidthThis = isFirstInRow ? firstStaveWidth : otherStaveWidth;
    const staveX = isFirstInRow ? STAVE_LEFT : STAVE_LEFT + firstStaveWidth + (col - 1) * otherStaveWidth;
    const staveY = 4 + displayRow * rowHeight;
    const stave = new Stave(staveX, staveY, staveWidthThis);
    // 486/553：谱号只在每行第一个 Stave；拍号只在首行首 Stave 或拍号 ≠ 前 Stave
    // （谱内换拍号）时在该 Stave 起点标出。旧模型每行拍号相同 → 除行 0 外零新增。
    const measureTs = notation.measureTimeSignatures.get(measure) ?? model.timeSignature;
    const previousTs = measure > 0 ? notation.measureTimeSignatures.get(measure - 1) ?? model.timeSignature : null;
    const meterChanged =
      measure === 0 ||
      (previousTs !== null &&
        (measureTs.numerator !== previousTs.numerator || measureTs.denominator !== previousTs.denominator));
    if (isFirstInRow) {
      stave.addClef("treble");
    }
    if (meterChanged) {
      stave.addTimeSignature(`${measureTs.numerator}/${measureTs.denominator}`);
    }
    stave.setContext(context).draw();
    const bounds = stave.getBoundingBox();
    staveBounds.set(measure, { x: bounds.getX(), y: bounds.getY(), width: bounds.getW(), height: bounds.getH() });

    // 462 谱线音高几何：VF5 Stave.getYForLine(0)=顶线（F5）y、getSpacingBetweenLines()=
    // 线距；stepY=半线距（一个自然音级）。API 缺席时按 bounds 反推（bounds 高=12 线距，
    // 顶线=上留白 4 线距——VF 默认 spaceAboveStaffLn=4/numLines=5/spaceBelow=3）。
    const hasStaveApi = typeof stave.getYForLine === "function" && typeof stave.getSpacingBetweenLines === "function";
    const spacing = hasStaveApi ? stave.getSpacingBetweenLines() : bounds.getH() / 12;
    const topLineY = hasStaveApi ? stave.getYForLine(0) : bounds.getY() + bounds.getH() / 3;
    pitchGeometry.set(measure, { topLineY, stepY: spacing / 2 });

    const measureEvents = eventsAtMeasure(notation, measure);
    const isWholeMeasureRest = measureEvents.length === 1 && measureEvents[0].wholeMeasure === true;
    const notes: StaveNote[] = [];
    // 565：符号 → 小节内相对 tick（C1 覆盖的「真音符 → 事件 tick」映射源；
    // 不得用 tickID 推——网外音符的 tickID 与 tick 脱钩，567 报告问题 2b）。
    const noteRelativeTick = new Map<StaveNote, number>();
    for (const event of measureEvents) {
      let note: StaveNote;
      if (event.wholeMeasure === true) {
        // 553 R2-W：整小节全休止 → VexFlow `wr`。
        note = new StaveNote({ keys: ["b/4"], duration: "wr", clef: "treble" });
      } else {
        const symbol = SYMBOL_BY_SIZE[event.sizeSixteenths as SymbolSize];
        const key = event.kind === "rest" ? "b/4" : midiPitchToKey(event.pitch ?? 60);
        note = new StaveNote({
          keys: [key],
          duration: symbol.duration + (event.kind === "rest" ? "r" : ""),
          clef: "treble"
        });
        if (symbol.dots > 0 && event.kind === "note") {
          Dot.buildAndAttach([note], { all: true });
        }
      }
      noteRelativeTick.set(note, event.tick - span.startTick);
      // 508：emphasis 命中的符号上高亮样式（琥珀填充+描边；VF applyStyle 落到
      // SVG fill/stroke 属性，data 层断言锚点）。与选中/游标通道无交集。
      if (emphasizedTicks.has(event.tick)) {
        note.setStyle({ fillStyle: EMPHASIS_FILL, strokeStyle: EMPHASIS_STROKE });
      }
      noteByTick.set(event.tick, note);
      notes.push(note);
    }

    // SCORE-TUPLET-1：三连音组 → VexFlow Tuplet。必须在 voice.addTickables 之前
    // 构造——Tuplet 构造函数 attach() 会给成员 setTuplet（即时把 tick 乘
    // notesOccupied/numNotes = 2/3），Voice 的 ticksUsed/Formatter 才按三连音计。
    const tuplets: Tuplet[] = [];
    if (isTupletGrid) {
      const groupNotes = new Map<number, StaveNote[]>();
      for (const event of measureEvents) {
        if (event.tupletGroup === undefined) {
          continue;
        }
        const note = noteByTick.get(event.tick);
        if (!note) {
          continue;
        }
        const bucket = groupNotes.get(event.tupletGroup);
        if (bucket) {
          bucket.push(note);
        } else {
          groupNotes.set(event.tupletGroup, [note]);
        }
      }
      for (const group of groupNotes.values()) {
        if (group.length === 0) {
          continue;
        }
        tuplets.push(new Tuplet(group, { numNotes: 3, notesOccupied: 2, bracketed: true, ratioed: false }));
      }
    }

    // beam：559——同拍内相邻可连符号（八分/十六分）组符杠。构造（generateBeams
    // 给音符挂 beam 标记 → voice.draw 抑制这些音的符尾、保留符杆）必须先于
    // format/voice.draw；**绘制**必须在 voice.draw 之后（此时音符坐标才就绪——
    // 旧实现在 draw 前构造又立刻绘制：标记吞了符杆符尾、beam 因无坐标画不出，
    // 两头落空）。generateBeams=VexFlow 默认分组：同拍连续可连音一组、休止断组、
    // 不相邻不组；混拍按默认规则。
    const beams: Beam[] = notes.length > 0 ? Beam.generateBeams(notes) : [];

    // 553 位置点：符号起点 x；无符号格点用隐藏 GhostNote（第二声部，与真实声部
    // 一起 Formatter 对齐）。565 起全休止小节同样铺 ghost（空/非空同一条排版
    // 路径——删掉线性内插分支，这是「空小节与落第一音后位置点 x 相等」的实现）。
    const voice = new Voice({
      numBeats: measureTs.numerator,
      beatValue: measureTs.denominator
    }).setMode(Voice.Mode.SOFT);
    voice.addTickables(notes);
    const formatter = new Formatter().joinVoices([voice]);
    const voices: Voice[] = [voice];
    const spanTicks = span.endTick - span.startTick;
    const ghosts: GhostNote[] = [];
    if (!isTupletGrid) {
      const ghostVoice = new Voice({
        numBeats: measureTs.numerator,
        beatValue: measureTs.denominator
      }).setMode(Voice.Mode.SOFT);
      // 554：位置点按任务网格铺——八分网格每 2 tick 一个 GhostNote（时长 "8"），
      // 十六分每 1 tick 一个（"16"，553 行为）。GhostNote 无视觉输出、不参与断言。
      for (let t = 0; t < spanTicks; t += gridStep) {
        ghosts.push(new GhostNote({ duration: gridStep === 2 ? "8" : "16" }));
      }
      ghostVoice.addTickables(ghosts);
      formatter.joinVoices([ghostVoice]);
      voices.push(ghostVoice);
    }
    // 486/553：format 宽度=本 Stave 宽减谱头预留（每行第一个 Stave 有谱号+拍号）。
    // 553：必须传 { stave }——VF5 format() 只在 stave 在场时跑 postFormat 调优遍。
    const formatWidth = Math.max(40, staveWidthThis - (isFirstInRow ? CLEF_WIDTH : 8));
    formatter.format(voices, formatWidth, { stave });
    // 565 C1 + 返修（567 REPORT / lead 真栈实测）：format 之后、voice.draw 之前，
    // 把每个 TickContext 的 x 覆盖为**相对**槽位（rel/spanTicks × slotSpan）。
    // 返修原因：VexFlow 画音符时 Note.getAbsoluteX() = tc.getX() +
    // stave.getNoteStartX() + Stave.padding（note.js:339-345）——旧实现 setX 了
    // 含 noteStartX 的绝对值，noteStartX 被加两次，画出的音符比锚点偏右
    // ≈88.7px（真栈五个位置 88.7–89.5px）。写相对槽位后由 VexFlow 自己加。
    // 上下文→tick 用**内容映射**（上下文里有 ghost → ghost 序号×gridStep；
    // 有真音符 → 其事件 tick；不得用 tickID 除以最小单位——网外音符的 tickID
    // 与 tick 脱钩）。Tickable.getAbsoluteX 活读 tc.getX()，音符/ghost/符杠/
    // 延音线全部跟随；voice.draw 与符杠/延音线绘制保持在覆盖之后。
    const ghostByInstance = new Map<GhostNote, number>(ghosts.map((ghost, index) => [ghost, index * gridStep]));
    const tickContexts = formatter.getTickContexts();
    const contextsArray = tickContexts?.array ?? [];
    const relByContext: Array<{ context: (typeof contextsArray)[number]; rel: number }> = [];
    const hijackedGhosts = new Set<GhostNote>();
    for (const tickContext of contextsArray) {
      let noteRel = -1;
      let ghostRel = -1;
      const ghostsInContext: GhostNote[] = [];
      for (const tickable of tickContext.getTickables()) {
        const asGhost = tickable as unknown as GhostNote;
        if (ghostByInstance.has(asGhost)) {
          ghostRel = ghostByInstance.get(asGhost)!;
          ghostsInContext.push(asGhost);
          continue;
        }
        const asNote = tickable as unknown as StaveNote;
        if (noteRelativeTick.has(asNote)) {
          noteRel = noteRelativeTick.get(asNote)!;
        }
      }
      // 565 返修：真音符优先——八分网格上网外十六分的 tickID 会与后一格点的
      // ghost 数字碰撞（不同实际 tick 共享上下文）；音符画在自己的 tick 上，
      // 被挤占的 ghost 不可见，其网格位由 anchors 公式保持（见下）。
      const rel = noteRel >= 0 ? noteRel : ghostRel;
      if (rel >= 0) {
        relByContext.push({ context: tickContext, rel });
        if (noteRel >= 0 && ghostRel >= 0 && noteRel !== ghostRel) {
          for (const g of ghostsInContext) hijackedGhosts.add(g);
        }
      }
    }
    // 565 返修二 + 576（lead 口径）：slotX = 谱表常量 + 相对槽位——**纯公式**，
    // 不再从 tickable 实测全局偏移（返修一的 drawOffset 取「第一个差值非零的
    // tickable」，内容一变取到的对象不同 → anchors/slotSpan 随内容漂移，真栈
    // 实测悬停第 4 拍虚影比落下的音符偏右 12.9px）。
    // staffConst（t0 槽位）= stave.getNoteStartX() + FIRST_SLOT_LEFT_PADDING_PX
    // （实测补回 12px 避免首格与谱号/拍号贴在一起）；barline = stave 右缘（小节线）；
    // slotSpan 使最后一个格点（rel=relMax）画在 barline − BARLINE_RIGHT_MARGIN_PX
    // （26px），确保符头右缘距小节线 ≥13px、附点与朝上符尾均不越过小节线。
    const staffConst = stave.getNoteStartX() + FIRST_SLOT_LEFT_PADDING_PX;
    const barline = stave.getX() + stave.getWidth();
    const relMax = spanTicks - anchorStep;
    const slotSpan =
      relMax > 0
        ? Math.max(0, (barline - BARLINE_RIGHT_MARGIN_PX - staffConst) * (spanTicks / relMax))
        : Math.max(0, barline - BARLINE_RIGHT_MARGIN_PX - staffConst);
    const slotX = (rel: number): number => staffConst + (rel / spanTicks) * slotSpan;
    // 逐上下文校正：先写槽位，量**该上下文自己**的 d = getAbsoluteX − getX()
    // （= noteStartX + Stave.padding + centerShift，逐音符可异），再写
    // slotX(rel) − d——实际绘制位置（getAbsoluteX）正好等于槽位。真音符优先
    // （挤占的 ghost 跟随音符所在上下文，不可见、不参与 anchors）。
    for (const { context, rel } of relByContext) {
      context.setX(slotX(rel));
      const first = context.getTickables()[0];
      if (first && typeof first.getAbsoluteX === "function") {
        const d = first.getAbsoluteX() - context.getX();
        context.setX(slotX(rel) - d);
      }
    }
    voice.draw(context, stave);
    // 559：符杠在音符（含符杆）画出之后绘制——坐标就绪才有可见符杠。
    for (const beam of beams) {
      try {
        beam.setContext(context).draw();
      } catch {
        // beam 是视觉增强；VF 对部分组合拒绝绘制不构成失败。
      }
    }
    // SCORE-TUPLET-1：连音符括号/数字在 voice（含符杆）之后绘制——Tuplet.draw
    // 读成员音 stemX/tieRightX 与首音所在谱表的 y，坐标就绪才有正确跨度。
    // 顺序：Tuplet 构造（attach 即时乘 tick）→ format → voice.draw → beam.draw
    // → tuplet.draw（369/SCORE-TUPLET-1 spike 亲证顺序）。
    for (const tuplet of tuplets) {
      tuplet.setContext(context).draw();
    }

    // 位置点（554：gridAnchors=任务网格位置点——八分网格每 gridStep tick 一个，
    // 奇数 tick 不进 gridAnchors=不可落音；tickRows=位置点 ∪ 网格外符号起点）。
    // 565 返修：anchors = 相对槽位 + 实测 delta——即非挤占 ghost 的 getAbsoluteX
    // 读回值（=VexFlow 画音符的 x：tc.getX()+noteStartX+padding）；被真音符挤占
    // 的 ghost 不可见、其上下文 x 已让位，网格位仍由公式保持。读回对照进
    // drawnX（挤占者除外）。
    const anchors: GridAnchor[] = [];
    const offGridRows: TickXRow = [];
    for (let t = 0; t < spanTicks; t += anchorStep) {
      anchors.push({ tick: span.startTick + t, x: slotX(t) });
    }
    // 网格外符号起点（八分网格上的十六分符号）：只进 tickRows（游标/披露），
    // 不进 gridAnchors（落点吸附不可达）。读回实际绘制位置。
    // 12 网格：锚点覆盖每个模型 tick（含 1/3 拍位），无网格外符号。
    const onGrid = new Set(anchors.map((anchor) => anchor.tick));
    if (!isTupletGrid) {
      for (const event of measureEvents) {
        if (onGrid.has(event.tick)) {
          continue;
        }
        const note = noteByTick.get(event.tick);
        if (note) {
          offGridRows.push([event.tick, note.getAbsoluteX()]);
        }
      }
    }
    anchors.sort((a, b) => a.tick - b.tick);
    const row: TickXRow = [...offGridRows, ...anchors.map((anchor) => [anchor.tick, anchor.x] as [number, number])];
    row.sort((a, b) => a[0] - b[0]);
    tickRows.set(measure, row);
    gridAnchors.set(measure, anchors);
    if (!isTupletGrid) {
      ghosts.forEach((ghost, index) => {
        if (hijackedGhosts.has(ghost)) return; // 被真音符挤占的 ghost 不作绘制读数
        drawnGrid.push({ tick: span.startTick + index * gridStep, x: ghost.getAbsoluteX() });
      });
    }
    for (const event of measureEvents) {
      const note = noteByTick.get(event.tick);
      if (note) {
        drawnNotes.push({ tick: event.tick, x: note.getAbsoluteX() });
      }
    }

    // 553 拍线：整拍格点（小节起点与终点不画）画浅色竖线（谱表上下线之间）。
    // x 取位置点；save/restore 防止 fill 样式泄漏进后续音符绘制。
    if (hasStaveApi) {
      const bottomLineY = stave.getYForLine(4);
      const anchorByTick = new Map(anchors.map((anchor) => [anchor.tick, anchor.x]));
      context.save();
      context.setFillStyle(BEAT_LINE_FILL);
      for (let b = 1; b < measureTs.numerator; b++) {
        const beatTick = span.startTick + b * gridPerBeat;
        const x = anchorByTick.get(beatTick);
        if (x === undefined) {
          continue;
        }
        const group = context.openGroup();
        group.setAttribute("data-score-beat-line", "true");
        group.setAttribute("data-score-beat-tick", String(beatTick));
        context.fillRect(x - 0.5, topLineY, 1, bottomLineY - topLineY);
        context.closeGroup();
      }
      context.restore();
    }
  }

  // R3 延音链渲染（跨小节线 tie 两端 noteObj 都在场）。
  for (const group of notation.tieGroups) {
    const first = noteByTick.get(group[0]);
    const last = noteByTick.get(group[group.length - 1]);
    if (first && last) {
      new StaveTie({ firstNote: first, lastNote: last }).setContext(context).draw();
    }
  }

  // 553 小节序号：每 Stave 左上角，从 1 起；弱起行不占号（492）。放最后画
  // （setFont/fill 属性不泄漏进音符绘制；文本在最上层不影响命中——命中走几何）。
  context.save();
  context.setFillStyle(MEASURE_NUMBER_FILL);
  context.setFont("Arial", MEASURE_NUMBER_FONT_SIZE, "");
  for (let measure = 0; measure < rowCount; measure++) {
    if (spans[measure].pickup === true) {
      continue;
    }
    const number = measure - pickupRowCount + 1;
    const bounds = staveBounds.get(measure);
    if (!bounds) {
      continue;
    }
    const group = context.openGroup();
    group.setAttribute("data-score-measure-number", String(number));
    context.fillText(String(number), bounds.x + 1, bounds.y + 10);
    context.closeGroup();
  }
  context.restore();

  const svg = container.innerHTML ?? "";
  return {
    svg,
    notation,
    tickRows,
    gridAnchors,
    staveBounds,
    pitchGeometry,
    emphasisAnchors: resolved.anchors,
    emphasisUnmatched: resolved.unmatched,
    drawnX: { grid: drawnGrid, notes: drawnNotes },
    height: rowHeight * displayRows + 8
  };
}

// ---- 命中检测（M2 点击放符/拖动共用）----
// 553：位置点（GhostNote/内插格点）保证每行锚点覆盖全部格点（间隔 ≤1 tick），
// 行内插值已覆盖全部"空白"点击位；命中 Stave 由「按 (x, y)」定位（多小节一行后
// y 不再唯一定位）。已知边界（374 既有）：measures=内容推导（derive.ts lastTick）
// 时 clip 尾部未渲染区不可点击——553 面板经 minTotalTicks 已画全。

export type HitTarget = {
  measure: number;
  tick: number;
  event: NotationEvent | null;
};

// rowAtY：命中行定位（y → 小节行；单小节一行布局的旧入口，553 起仅兼容保留）。
export function rowAtY(result: RenderResult, y: number): number {
  let best = -1;
  for (const [measure, bounds] of result.staveBounds) {
    if (y >= bounds.y && y <= bounds.y + bounds.height + 18) {
      best = measure;
    }
  }
  return best;
}

// staveAt：553 命中 Stave 定位——按 (x, y) 找包含该点的 Stave（多小节一行后
// 同行内多个 Stave 共享 y 区间，须以 x 区分）。无命中=-1。
export function staveAt(result: RenderResult, x: number, y: number): number {
  for (const [measure, bounds] of result.staveBounds) {
    if (
      x >= bounds.x &&
      x <= bounds.x + bounds.width &&
      y >= bounds.y &&
      y <= bounds.y + bounds.height + 18
    ) {
      return measure;
    }
  }
  return -1;
}

// xToTickContinuous：行内 x → 连续 tick 估计（符号锚点分段线性，行内单调；
// 369 spike L3 亲证模式）。553：位置点覆盖全部格点（间隔 ≤1 tick），插值更精。
// 行外 x 夹逼到首尾符号。
export function xToTickContinuous(row: TickXRow, x: number): number {
  if (row.length === 0) {
    return 0;
  }
  if (x <= row[0][1]) {
    return row[0][0];
  }
  const last = row[row.length - 1];
  if (x >= last[1]) {
    return last[0];
  }
  for (let i = 1; i < row.length; i++) {
    if (row[i][1] >= x) {
      const [tickA, xa] = row[i - 1];
      const [tickB, xb] = row[i];
      if (xb <= xa) {
        return tickB;
      }
      return tickA + ((x - xa) / (xb - xa)) * (tickB - tickA);
    }
  }
  return last[0];
}

// snapToGrid：连续 tick 吸附到 16 分网格。
export function snapToGrid(tick: number): number {
  return Math.max(0, Math.round(tick));
}

// nearestGridAnchor：554 落点吸附——该小节内、任务网格位置点中取离 x 最近的一个
// （按像素距离；行外 x 夹逼首尾位置点）。距离并列时取 tick 靠右（数组序靠后）的
// 锚点——与 553「连续插值+Math.round」对并列 x 的落点语义一致（混合时值内容下
// GhostNote 位置点可同 x，点击符号 x+ε 须落在带符号的那一格）。几何缺席=null
// （调用方回退旧换算）。
export function nearestGridAnchor(result: RenderResult, measure: number, x: number): GridAnchor | null {
  const anchors = result.gridAnchors.get(measure);
  if (!anchors || anchors.length === 0) {
    return null;
  }
  let best = anchors[0];
  for (let i = 1; i < anchors.length; i++) {
    if (Math.abs(anchors[i].x - x) <= Math.abs(best.x - x)) {
      best = anchors[i];
    }
  }
  return best;
}

// 561 SCORE-DUR-SNAP-1：时值相容吸附。候补位置点 = 任务网格位置点 ∩ 与所选时值
// 相容的起点：四分(4)/附点四分(6)/附点八分(3) 只落拍线（tick % GRID_PER_BEAT == 0；
// 附点八分同拍线口径——半拍起的附点八分必跨拍线被记谱切分）；八分(2) 落拍线与
// 半拍（tick % 2 == 0）；十六分(1) 任意格点。任务网格仍是上限（调用方传入的
// gridAnchors 已按任务网格过滤）。点击落音 / 悬停虚影 / 拖动落位共用（面板
// snapPlacementTick 同一函数同一结果）。
// 566 B：长音（二分/附点二分/全音符）不走本函数，改用 durationStartAllowed 的
// R1.6 常规分组起点口径（见下）。
export function durationCompatibleModulus(durationTicks: number): number {
  if (durationTicks >= 3) {
    return GRID_PER_BEAT;
  }
  if (durationTicks === 2) {
    return 2;
  }
  return 1;
}

// 566 B（B7 落点吸附）：该位置是否允许作为所选时值的起点——
//   - 长音（8/12/16）：只落 R1.6 常规分组起点（4/4 二分=小节内偏移 0/8；全音符=整小节
//     起点；3/4 二分=偏移 0、附点二分=整小节起点；2/4 二分=整小节起点）；否则落不下；
//   - 普通时值：沿用 561 durationCompatibleModulus 口径（全局 tick 判拍线/半拍/任意格点）。
// 面板放置/拖动/虚影与 snapAnchorForDuration 共用本函数，保证同口径。
export function durationStartAllowed(span: NotationMeasureSpan | null, tick: number, durationTicks: number): boolean {
  if (durationTicks >= 8) {
    if (!span || span.pickup === true) {
      return false;
    }
    return regularGroupSpanSize(span.timeSignature, tick - span.startTick, durationTicks) === durationTicks;
  }
  return tick % durationCompatibleModulus(durationTicks) === 0;
}

// 566 B：长音落不下的白话提示（B7「落不下并提示」）；普通时值=null（不受限）。
export function longDurationStartHint(durationTicks: number): string | null {
  if (durationTicks === 16) {
    return "全音符只能落在整小节起点（第 1 拍）";
  }
  if (durationTicks === 12) {
    return "附点二分只能落在整小节起点（3/4 整小节）";
  }
  if (durationTicks === 8) {
    return "二分只能落在常规分组起点（4/4：第 1、3 拍；3/4、2/4：第 1 拍）";
  }
  return null;
}

// spanAtTickOf：tick 所在推导行跨度（长音分组判定用；行数很小，线性扫描）。
export function spanAtTickOf(notation: Notation, tick: number): NotationMeasureSpan | null {
  for (const span of notation.measureSpans) {
    if (tick >= span.startTick && tick < span.endTick) {
      return span;
    }
  }
  return null;
}

// snapAnchorForDuration：该小节内、时值相容的位置点中取离 x 最近的一个（按像素
// 距离；并列取 tick 靠右——与 nearestGridAnchor 同一口径）。无位置点或无相容点
// → null（调用方回退 nearestGridAnchor / 连续换算，554 行为）。
// 566 B：长音（8/12/16）的相容点=R1.6 常规分组起点（durationStartAllowed）。
export function snapAnchorForDuration(result: RenderResult, measure: number, x: number, durationTicks: number): GridAnchor | null {
  const anchors = result.gridAnchors.get(measure);
  if (!anchors || anchors.length === 0) {
    return null;
  }
  const span = result.notation.measureSpans[measure] ?? null;
  const modulus = durationCompatibleModulus(durationTicks);
  let best: GridAnchor | null = null;
  for (const anchor of anchors) {
    const compatible =
      durationTicks >= 8 ? durationStartAllowed(span, anchor.tick, durationTicks) : anchor.tick % modulus === 0;
    if (!compatible) {
      continue;
    }
    if (best === null || Math.abs(anchor.x - x) <= Math.abs(best.x - x)) {
      best = anchor;
    }
  }
  return best;
}

// 587 SCORE-SPLIT-DRAG-1：拖动落位的唯一口径（面板 pointermove/pointerup 共用）。
// 根因：拆分可以产生「起点不在该时值相容网格点」的音符——四分 [0,4) 在内部 tick1
// 处拆开 → 余段 [1,4) 附点八分（起点 tick1 不在拍线）；八分也可能落在奇数 tick。
// 旧实现松手时无条件按 561 时值相容吸附重算时间位：附点八分只认拍线 → tick1 被算成
// tick0；八分只认偶数 tick → tick21 被算成 tick20/22。于是竖向拖动（只改音高）被误判
// tickChanged → 走 dragNote 重叠判定 → 与相邻音重叠 → 整次落位（含音高改动）被拒绝
// → 用户看到「拆分后的音符拖不动」。
// 本函数语义：指针仍停在本音起点所在格点（无横向移动意图）→ 保持 grabTick（音高
// 拖动/单击不动）；指针已移到别的格点 → 按被拖音时值相容起点吸附（561 拖动落位
// 行为不变）；几何缺席 → 连续换算兜底（554 行为）。
export function dragPlacementTick(
  result: RenderResult,
  measure: number,
  x: number,
  grabTick: number,
  durationTicks: number
): number {
  const free = nearestGridAnchor(result, measure, x);
  if (free && free.tick === grabTick) {
    return grabTick;
  }
  const anchor = snapAnchorForDuration(result, measure, x, durationTicks) ?? free;
  if (anchor) {
    return anchor.tick;
  }
  const row = result.tickRows.get(measure) ?? [];
  return snapToGrid(xToTickContinuous(row, x));
}

// hitTest：面板点击 → {行, 网格 tick, 最近符号事件}。553：按 (x, y) 找 Stave。
// 554：落点吸附到该小节的任务网格位置点（最近位置点），不再「连续换算+四舍五入」；
// 位置点几何缺席时回退旧换算路径。
export function hitTest(result: RenderResult, x: number, y: number): HitTarget | null {
  const measure = staveAt(result, x, y);
  if (measure < 0) {
    return null;
  }
  const row = result.tickRows.get(measure) ?? [];
  const anchor = nearestGridAnchor(result, measure, x);
  const tick = anchor ? anchor.tick : snapToGrid(xToTickContinuous(row, x));
  const event = result.notation.events.find((item) => item.measure === measure && item.tick === tick) ?? null;
  return { measure, tick, event };
}
