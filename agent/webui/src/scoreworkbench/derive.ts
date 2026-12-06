// SCORE-WORKBENCH-1 M1：确定性记谱推导（DERIVATION_RULES.md v1 的实现）。
// 内核平音符 → 记谱符号+延音链。R1 切分点/R2 段内贪心/R3 延音链——编号与
// DERIVATION_RULES.md 一一对应，改规则先改文档。全部整数 tick 运算，同输入同输出。
// 369 spike 亲证基础（27 断言）+ 教材语汇精化（拍内附点归并=段长3单符号、
// 弱起延音链=R1.4、休止填充表=R2 表）。

import {
  GRID_PER_BEAT,
  TUPLET_GRID_PER_BEAT,
  measureLengthTicks,
  beatsPerMeasure,
  beatsRoundedToTicks,
  ModelError,
  validateModel,
  type ModelGridPerBeat,
  type ScoreModel,
  type TimeSignature
} from "./model";

export type NotationEvent = {
  measure: number;
  tick: number;
  /** 普通符号 ∈ {1,2,3,4}（R2 表）；R1.6 整组符号 ∈ {8,12,16}；R2-W 整小节全休止=该小节拍数
   *  （4/4=16、3/4=12、2/4=8）。**记谱时值**（不是模型 tick）。 */
  sizeSixteenths: number;
  /**
   * SCORE-TUPLET-1：本事件在模型网格上的实际长度（tick，=网格比例单位）。
   * 4 网格下恒等于 sizeSixteenths（逐项不变）；12 网格下普通符号 = sizeSixteenths×3，
   * 三连音成员 = 4（1/3 拍）或 8（2/3 拍）。
   */
  durationTicks: number;
  /** 553 R2-W：整小节空（完整小节无任何音符覆盖）→ 全休止标记（渲染为 VexFlow `wr`）。 */
  wholeMeasure?: true;
  kind: "note" | "rest";
  kernelId: string | null;
  pitch: number | null;
  /** SCORE-TUPLET-1：三连音组 id（同组事件共享；跨行组=推导拒绝，不会出现）。 */
  tupletGroup?: number;
  /** SCORE-TUPLET-1：3:2 连音符比率（numNotes=3、notesOccupied=2）。 */
  tupletNum?: 3;
  tupletOccupied?: 2;
  tieNext?: true;
  tiePrev?: true;
};

export type Notation = {
  events: NotationEvent[];
  tieGroups: Array<number[]>;
  /** SCORE-TUPLET-1：本次推导所用网格比例（4=16 分旧行为；12=材料三连音）。 */
  gridPerBeat: ModelGridPerBeat;
  /**
   * 完整小节数。492 SCORE-PICKUP-WEB-1：弱起段**不计入**（卡面目标 3：总小节数
   * 不含弱起段）；无弱起模型数值与改动前一致。渲染行数 = measureSpans.length
   * （弱起模型 = 1 弱起行 + measures 个完整小节行）。
   */
  measures: number;
  /**
   * 486 SCORE-METER-MAP-1：每行（行序号 = 键，全键覆盖）的有效拍号。
   * 492：键是**行号**——弱起模型下行 0 = 弱起行（拍号 = timeSignature / 表首项），
   * 行 1..measures = 完整小节（卡面：第一个完整小节的编号是 1，弱起段不占小节号）。
   * 渲染契约：行 0 画谱号+拍号（既有行为）；其后行仅当拍号 ≠ 前一行时在行起点
   * 标出拍号（卡面目标 5）。旧模型（无表无弱起）= 每行同一拍号，渲染与改动前一致。
   */
  measureTimeSignatures: Map<number, TimeSignature>;
  /**
   * 492：全部行的跨度列表（渲染行序=本数组顺序；行 0=弱起行（在场时，pickup=true），
   * 其后为完整小节行）。披露面（TutorWidgets 的 data-tutor-score-barline-beats）与
   * 渲染行循环都以此为准；无弱起模型=与旧小节序列逐一相同。
   */
  measureSpans: NotationMeasureSpan[];
  /**
   * 492：弱起段跨度（tick 0 到弱起结束的不足小节）；无弱起 = 字段缺席。
   */
  pickup?: { startTick: number; endTick: number };
};

/** 492：推导行跨度（弱起行 pickup=true；timeSignature=该行有效拍号）。 */
export type NotationMeasureSpan = {
  startTick: number;
  endTick: number;
  timeSignature: TimeSignature;
  pickup?: true;
};

// 566 B：R1.6 整组单符号 → 记谱时值（DERIVATION_RULES §2；8=二分、12=附点二分、
// 16=全音符）。普通段长 1..4 仍由 R2 表映射。
export type SymbolSize = 1 | 2 | 3 | 4 | 8 | 12 | 16;

// 566 B：R1.6 常规分组长音——按行拍号（分母=4）判断 (小节内起点偏移, 长度) 是否
// 精确落在常规分组上，是则返回整组符号 tick 数（8/12/16），否则 null。
//   4/4：二分 = 偏移 0 或 8、长 8（第 1–2 / 3–4 拍）；全音符 = 偏移 0、长 16（整小节）。
//   3/4：二分 = 偏移 0、长 8（第 1–2 拍）；附点二分 = 偏移 0、长 12（整小节）。
//   2/4：二分 = 偏移 0、长 8（整小节）。
// 起点必须在拍线上；不跨小节（调用方保证长度不越界）。其余长度/偏移=null（走 R1.2 切分）。
export function regularGroupSpanSize(
  timeSignature: TimeSignature,
  offsetTicks: number,
  lengthTicks: number,
  gridPerBeat: ModelGridPerBeat = GRID_PER_BEAT
): 8 | 12 | 16 | null {
  if (!Number.isInteger(offsetTicks) || offsetTicks < 0 || !Number.isInteger(lengthTicks) || lengthTicks <= 0) {
    return null;
  }
  if (offsetTicks % gridPerBeat !== 0) {
    return null;
  }
  const beats = beatsPerMeasure(timeSignature); // 2 | 3 | 4（denominator=4；其他拍号由 validateModel 拒绝）
  const barTicks = beats * gridPerBeat;
  if (offsetTicks === 0 && lengthTicks === barTicks) {
    if (beats === 4) return 16; // 4/4 整小节全音符
    if (beats === 3) return 12; // 3/4 整小节附点二分
    if (beats === 2) return 8; // 2/4 整小节二分
    return null;
  }
  if (lengthTicks === 2 * gridPerBeat) {
    if (beats === 4 && (offsetTicks === 0 || offsetTicks === 2 * gridPerBeat)) return 8; // 4/4 第 1–2 / 3–4 拍
    if (beats === 3 && offsetTicks === 0) return 8; // 3/4 第 1–2 拍
    return null;
  }
  return null;
}

// R2 符号表：段长 → 记谱时值（DERIVATION_RULES §2；段长 ≤4 由 R1.3 保证，
// 8/12/16 由 R1.6 整组授权）。
export const SYMBOL_BY_SIZE: Record<SymbolSize, { duration: "16" | "8" | "q" | "h" | "w"; dots: 0 | 1 }> = {
  1: { duration: "16", dots: 0 },
  2: { duration: "8", dots: 0 },
  3: { duration: "8", dots: 1 },
  4: { duration: "q", dots: 0 },
  8: { duration: "h", dots: 0 },
  12: { duration: "h", dots: 1 },
  16: { duration: "w", dots: 0 }
};

type Span = {
  kernelId: string | null;
  pitch: number | null;
  startTick: number;
  endTick: number;
  /** 553 R2-W：整小节全休止 span（不做 R1 拍线切分、不做 R2 贪心——单事件直出）。 */
  wholeMeasure?: true;
};

/**
 * measureSpansOf：拍号表/弱起 → 逐行跨度（486 目标 4：小节长度 = 分子×4÷分母拍；
 * 492 目标 3：弱起大于 0 时第一段是 tick 0 到弱起结束的不足小节，其后从弱起结束
 * 处起按拍号表逐小节铺）。
 * - 旧模型（无表无弱起）= 单拍号均匀铺，边界/总小节数/totalTicks 与改动前逐 tick 同式；
 * - 表模型 = 每个表项在自己的段内逐小节铺；**表项位置是绝对坐标**（startBeat 从
 *   谱的起点数；492 R2 主管裁定：material_score 线格式 start_beat = tick ÷ division、
 *   parseMidiScore startBeat = event.tick ÷ division，两个来源的原点都是谱起点，
 *   弱起不平移表——弱起是表首段的开头部分，不是计量之外）。只有第 1 项段的
 *   「起铺点」取 origin（无弱起=0 与 486 逐 tick 同式；弱起模型=弱起结束处）：
 *   第 1 项段从 origin 铺到第 2 项的绝对 startBeat；第 2 项起各项在自己的绝对
 *   startBeat 处起铺、铺到下一项的绝对位置；末段铺到内容末尾并补整小节。
 *   良构谱中「弱起结束处→第 2 项起点」恰为第 1 项拍号的整数个整小节；不是整数
 *   时沿用既有确定性铺法（ceil 到 ≥ 段长，可能与后段起点重叠，小节归属由
 *   measureIndexAt 游标单调推进接管；切点集=并集）；
 * - 弱起模型（492）= 行 0 是弱起段（pickup=true，拍号=timeSignature/表首项）。
 * - 553 最小总 tick：minTotalTicks 在场（正整数）且短于内容铺出的总长时，末段
 *   按末小节拍号**补整小节**铺到 ≥ minTotalTicks（DERIVATION_RULES §4；补出的
 *   完整小节按 R2-W 落全休止）。缺席/非正=零变化。
 */
function measureSpansOf(
  model: ScoreModel,
  gridPerBeat: ModelGridPerBeat,
  minTotalTicks?: number
): { spans: NotationMeasureSpan[]; totalTicks: number } {
  const lastTick = model.notes.reduce(
    (max, note) => Math.max(max, beatsRoundedToTicks(note.startBeats + note.lengthBeats, gridPerBeat)),
    0
  );
  const table = model.timeSignatures;
  const pickupBeats = model.pickupBeats ?? 0;
  const pickupTicks = pickupBeats > 0 ? beatsRoundedToTicks(pickupBeats, gridPerBeat) : 0;

  // 从 origin 起铺完整小节行；表项位置=绝对 startBeat（不加 origin），仅第 1 项
  // 段的起铺点=origin（492 R2 主管裁定）。
  const fullSpansFrom = (origin: number): NotationMeasureSpan[] => {
    const spans: NotationMeasureSpan[] = [];
    if (!table || table.length === 0) {
      const measureTicks = measureLengthTicks(model.timeSignature, gridPerBeat);
      const measures = Math.max(1, Math.ceil((lastTick - origin) / measureTicks));
      for (let m = 0; m < measures; m++) {
        spans.push({
          startTick: origin + m * measureTicks,
          endTick: origin + (m + 1) * measureTicks,
          timeSignature: model.timeSignature
        });
      }
      return spans;
    }
    for (let i = 0; i < table.length; i++) {
      const entry = table[i];
      const entryTicks = Math.round(entry.startBeat * gridPerBeat);
      const measureTicks = beatsPerMeasure(entry) * gridPerBeat;
      // 段起铺点：第 1 项=origin（弱起结束处/0），其余项=自己的绝对 startBeat。
      const segmentStartTicks = i === 0 ? origin : entryTicks;
      const segmentLengthTicks =
        i + 1 < table.length
          ? Math.round(table[i + 1].startBeat * gridPerBeat) - segmentStartTicks
          : Math.max(measureTicks, lastTick - segmentStartTicks);
      const measureCount = Math.max(1, Math.ceil(segmentLengthTicks / measureTicks));
      for (let m = 0; m < measureCount; m++) {
        spans.push({
          startTick: segmentStartTicks + m * measureTicks,
          endTick: segmentStartTicks + (m + 1) * measureTicks,
          timeSignature: { numerator: entry.numerator, denominator: entry.denominator }
        });
      }
    }
    return spans;
  };

  if (pickupTicks > 0) {
    const pickupSpan: NotationMeasureSpan = {
      startTick: 0,
      endTick: pickupTicks,
      timeSignature: model.timeSignature,
      pickup: true
    };
    const spans = [pickupSpan, ...fullSpansFrom(pickupTicks)];
    extendToMinTicks(spans, gridPerBeat, minTotalTicks);
    return { spans, totalTicks: spans[spans.length - 1].endTick };
  }
  const spans = fullSpansFrom(0);
  extendToMinTicks(spans, gridPerBeat, minTotalTicks);
  return { spans, totalTicks: spans[spans.length - 1].endTick };
}

// extendToMinTicks：553 最小总 tick——末段按末小节拍号补整小节铺到 ≥ minTotalTicks
// （DERIVATION_RULES §4；缺席/非正/已达 = 原样，与改动前逐 tick 相同）。
function extendToMinTicks(spans: NotationMeasureSpan[], gridPerBeat: ModelGridPerBeat, minTotalTicks?: number): void {
  if (minTotalTicks === undefined || !Number.isFinite(minTotalTicks) || minTotalTicks <= 0) {
    return;
  }
  const target = Math.ceil(minTotalTicks);
  let last = spans[spans.length - 1];
  while (last.endTick < target) {
    const span: NotationMeasureSpan = {
      startTick: last.endTick,
      endTick: last.endTick + measureLengthTicks(last.timeSignature, gridPerBeat),
      timeSignature: { ...last.timeSignature }
    };
    spans.push(span);
    last = span;
  }
}

// deriveNotation：R1 切分 → 段落收集（音符段+休止段）→ R2 符号化 → R3 延音链。
// 492：行号=弱起模型下行 0 是弱起行（不占小节号），完整小节从 1 编号；无弱起
// 模型的行号/推导与改动前完全一致。
// 553：options.minTotalTicks（可选最小总 tick；缺席=与改动前逐项相同，见 §4）。
export type DeriveOptions = {
  /** 最小总 tick（正整数；正整数外的值视为缺席）。答题区画全用；只读路径不传。 */
  minTotalTicks?: number;
  /**
   * SCORE-TUPLET-1：网格比例（additive；缺省取 model.gridPerBeat ?? 4）。
   * 12 时按 1/12 拍换算 tick 并把 1/3、2/3 拍整拍组标成三连音事件。
   */
  gridPerBeat?: ModelGridPerBeat;
};

export function deriveNotation(model: ScoreModel, options?: DeriveOptions): Notation {
  validateModel(model);
  const gridPerBeat: ModelGridPerBeat = options?.gridPerBeat ?? model.gridPerBeat ?? GRID_PER_BEAT;
  if (gridPerBeat !== GRID_PER_BEAT && gridPerBeat !== TUPLET_GRID_PER_BEAT) {
    throw new ModelError("bad_grid", `gridPerBeat ${String(gridPerBeat)} not supported (only 4 or 12)`);
  }
  const scale = gridPerBeat / GRID_PER_BEAT; // 4 网格=1；12 网格=3（1 个 16 分 = 3 tick）
  const gridTicks = (beats: number): number => beatsRoundedToTicks(beats, gridPerBeat);
  const { spans: measureSpans, totalTicks } = measureSpansOf(model, gridPerBeat, options?.minTotalTicks);
  const pickupSpan = measureSpans[0]?.pickup === true ? measureSpans[0] : null;
  const measures = measureSpans.length - (pickupSpan ? 1 : 0);

  // R1 切分点：小节线（R1.1）+ 拍线（R1.2，每小节按自己拍号的分子铺）。
  // 492（卡面目标 3）：弱起段内不画拍线——弱起行只贡献起点/终点切点（跨弱起
  // 边界的音符在此切开、交 R3 连延音链），不铺内部拍线。
  const cutPoints = new Set<number>();
  for (const span of measureSpans) {
    cutPoints.add(span.startTick);
    if (span.pickup === true) {
      continue;
    }
    for (let b = 1; b < beatsPerMeasure(span.timeSignature); b++) {
      cutPoints.add(span.startTick + b * gridPerBeat);
    }
  }
  cutPoints.add(totalTicks);
  const nextCutAfter = (tick: number): number => {
    let best = totalTicks;
    for (const cut of cutPoints) {
      if (cut > tick && cut < best) {
        best = cut;
      }
    }
    return best;
  };
  // 事件按 tick 升序产生 → 小节序号游标单调推进（tick 回退时重扫兜底）。
  let measureCursor = 0;
  const measureIndexAt = (tick: number): number => {
    if (tick < measureSpans[measureCursor].startTick) {
      measureCursor = 0;
    }
    while (measureCursor + 1 < measureSpans.length && tick >= measureSpans[measureCursor + 1].startTick) {
      measureCursor++;
    }
    return measureCursor;
  };
  // 566 B：tick 所在行跨度（R1.6 判定"不跨小节/小节内偏移"用；线性扫描，行数很小）。
  const spanAtTick = (tick: number): NotationMeasureSpan | null => {
    for (const span of measureSpans) {
      if (tick >= span.startTick && tick < span.endTick) {
        return span;
      }
    }
    return null;
  };

  // 音符跨度按切分点切段（R1.3/R1.4：弱起跨拍即产生多段，交 R3 连延音链）。
  // 566 B（R1.6）：音符若精确落在常规分组（二分/附点二分/全音符）且不跨小节 →
  // 整组单 span 直出，不做 R1.2 拍线切分（不产生延音链）。
  const spans: Span[] = [];
  const covered = new Set<number>();
  for (const note of model.notes) {
    let cursor = gridTicks(note.startBeats);
    const end = gridTicks(note.startBeats + note.lengthBeats);
    const groupSpan = spanAtTick(cursor);
    if (groupSpan && groupSpan.pickup !== true && end <= groupSpan.endTick) {
      const groupSize = regularGroupSpanSize(groupSpan.timeSignature, cursor - groupSpan.startTick, end - cursor, gridPerBeat);
      if (groupSize !== null) {
        spans.push({ kernelId: note.id, pitch: note.pitch, startTick: cursor, endTick: end });
        for (let tick = cursor; tick < end; tick++) {
          covered.add(tick);
        }
        continue;
      }
    }
    while (cursor < end) {
      const segEnd = Math.min(nextCutAfter(cursor), end);
      spans.push({ kernelId: note.id, pitch: note.pitch, startTick: cursor, endTick: segEnd });
      for (let tick = cursor; tick < segEnd; tick++) {
        covered.add(tick);
      }
      cursor = segEnd;
    }
  }
  // R2-W（553）：完整小节（非弱起）内无任何音符覆盖 → 整小节全休止（单事件，
  // 不做 R1 拍线切分）。部分为空的小节仍按拍分休止；弱起段不适用。
  const wholeRestByStartTick = new Map<number, NotationMeasureSpan>();
  for (const span of measureSpans) {
    if (span.pickup === true) {
      continue;
    }
    let anyCovered = false;
    for (let tick = span.startTick; tick < span.endTick; tick++) {
      if (covered.has(tick)) {
        anyCovered = true;
        break;
      }
    }
    if (!anyCovered) {
      wholeRestByStartTick.set(span.startTick, span);
    }
  }
  // 空档跨度（休止填充表同 R2 表）：同样按切分点切段；整小节空段（R2-W）在切段
  // 游标推进时就地接管（空档可能从前一小节尾部延续进来，须逐段检查）。
  for (let tick = 0; tick < totalTicks; ) {
    if (covered.has(tick)) {
      tick++;
      continue;
    }
    let end = tick;
    while (end < totalTicks && !covered.has(end)) {
      end++;
    }
    let cursor = tick;
    while (cursor < end) {
      const wholeHere = wholeRestByStartTick.get(cursor);
      if (wholeHere && end >= wholeHere.endTick) {
        spans.push({ kernelId: null, pitch: null, startTick: wholeHere.startTick, endTick: wholeHere.endTick, wholeMeasure: true });
        cursor = wholeHere.endTick;
        continue;
      }
      // 566 B（R1.6 休止同规则）：空档若从常规分组起点起、且整组完整落在空档内 →
      // 该组单休止 span（二分休止；整小节空已由 R2-W 优先接管）。其余照旧按 R1.2 切段。
      const restGroup = ((): number | null => {
        const groupSpan = spanAtTick(cursor);
        if (!groupSpan || groupSpan.pickup === true) {
          return null;
        }
        for (const candidate of [12, 8] as const) {
          const candidateTicks = candidate * scale;
          if (cursor + candidateTicks > end || cursor + candidateTicks > groupSpan.endTick) {
            continue;
          }
          if (
            regularGroupSpanSize(groupSpan.timeSignature, cursor - groupSpan.startTick, candidateTicks, gridPerBeat) ===
            candidate
          ) {
            return candidateTicks;
          }
        }
        return null;
      })();
      if (restGroup !== null) {
        spans.push({ kernelId: null, pitch: null, startTick: cursor, endTick: cursor + restGroup });
        cursor += restGroup;
        continue;
      }
      const segEnd = Math.min(nextCutAfter(cursor), end);
      spans.push({ kernelId: null, pitch: null, startTick: cursor, endTick: segEnd });
      cursor = segEnd;
    }
    tick = end;
  }
  spans.sort((a, b) => a.startTick - b.startTick);

  // ---- SCORE-TUPLET-1：三连音整组标记（仅 12 网格启用）----
  // 规则（卡面口径：整组同小节、非整组拒绝、不得静默改时值）：
  // - 只在 12 网格（scale=3）启用；4 网格整段跳过 → 旧模型推导逐字不变
  //   （编辑器可有意叠音渲染，不能被三连音校验误伤）。
  // - 只在非弱起行的拍窗内识别（弱起行按行尾/小节线向前对齐的拍窗）；
  // - 拍窗含「16 分网格外」成员（=1/3、2/3 拍）时，整窗必须由 1/3（4 tick）/
  //   2/3（8 tick）拍成员完整铺满且总和=1 拍（12 tick）；
  // - 不满足 → throw tuplet_incomplete（凑不齐、混入整拍成员、组跨拍等）。
  const tupletGroupOf = new Map<Span, number>();
  let tupletGroupSeq = 0;
  const markTupletWindow = (windowStart: number, windowEnd: number): void => {
    const inWindow: Span[] = [];
    for (const span of spans) {
      if (span.startTick >= windowStart && span.endTick <= windowEnd) {
        inWindow.push(span);
      }
    }
    // 空 = 该拍被更长的 R1.6 整组 span 覆盖（长音/全休止）→ 不是三连音组。
    if (inWindow.length === 0) {
      return;
    }
    // 无网格外成员 = 普通 16 分内容（含历史叠音渲染）→ 不是三连音组，原路径接管。
    const hasOffGridMember = inWindow.some((span) => (span.endTick - span.startTick) % scale !== 0);
    if (!hasOffGridMember) {
      return;
    }
    let cursor = windowStart;
    for (const span of inWindow) {
      if (span.startTick !== cursor) {
        throw new ModelError(
          "tuplet_incomplete",
          `triplet beat ${windowStart}-${windowEnd} not tiled (gap/overlap at tick ${cursor})`
        );
      }
      cursor = span.endTick;
    }
    if (cursor !== windowEnd) {
      throw new ModelError(
        "tuplet_incomplete",
        `triplet beat ${windowStart}-${windowEnd} not tiled (ends at ${cursor})`
      );
    }
    const thirdTicks = TUPLET_GRID_PER_BEAT / 3; // 4 tick = 1/3 拍
    let sum = 0;
    for (const span of inWindow) {
      const lengthTicks = span.endTick - span.startTick;
      if (lengthTicks !== thirdTicks && lengthTicks !== 2 * thirdTicks) {
        throw new ModelError(
          "tuplet_incomplete",
          `triplet beat ${windowStart} contains non-1/3|2/3 member (${lengthTicks} ticks at ${span.startTick})`
        );
      }
      sum += lengthTicks;
      tupletGroupOf.set(span, tupletGroupSeq);
    }
    if (sum !== TUPLET_GRID_PER_BEAT) {
      throw new ModelError(
        "tuplet_incomplete",
        `triplet beat ${windowStart} total ${sum} ticks != ${TUPLET_GRID_PER_BEAT}`
      );
    }
    tupletGroupSeq += 1;
  };
  if (gridPerBeat === TUPLET_GRID_PER_BEAT) {
    for (const row of measureSpans) {
      if (row.pickup === true) {
        // 弱起行：拍窗从小节线（行尾）向前对齐——anacrusis 的拍位从小节线反数。
        for (let windowEnd = row.endTick; windowEnd - gridPerBeat >= row.startTick; windowEnd -= gridPerBeat) {
          markTupletWindow(windowEnd - gridPerBeat, windowEnd);
        }
        continue;
      }
      const beats = beatsPerMeasure(row.timeSignature);
      for (let b = 0; b < beats; b++) {
        markTupletWindow(row.startTick + b * gridPerBeat, row.startTick + (b + 1) * gridPerBeat);
      }
    }
  }

  // R2 段内贪心：段长 ∈ {1..4} → 单符号（表驱动；确定性无歧义）。
  // R1.6（566 B）：整组 span（长 8/12/16）单事件直出（SYMBOL_BY_SIZE 整组表）。
  // R2-W（553）：整小节全休止 span 单事件直出（sizeSixteenths=小节拍数）。
  // SCORE-TUPLET-1：三连音成员单事件（记谱时值 1/3 拍→8 分=2、2/3 拍→4 分=4），
  // 其余 span 必须能被 scale 整除（否则=非整组 1/3 拍，fail-closed 不取整）。
  const events: NotationEvent[] = [];
  const sixteenthsOf = (lengthTicks: number): number => {
    if (lengthTicks % scale !== 0) {
      throw new ModelError(
        "tuplet_incomplete",
        `off-grid span (${lengthTicks} ticks on ${gridPerBeat}-tick grid) not part of a complete 3:2 triplet beat`
      );
    }
    return lengthTicks / scale;
  };
  for (const span of spans) {
    const lengthTicks = span.endTick - span.startTick;
    const tupletGroup = tupletGroupOf.get(span);
    if (tupletGroup !== undefined) {
      const sizeSixteenths = lengthTicks === TUPLET_GRID_PER_BEAT / 3 ? 2 : 4;
      events.push({
        measure: measureIndexAt(span.startTick),
        tick: span.startTick,
        sizeSixteenths,
        durationTicks: lengthTicks,
        kind: span.kernelId ? "note" : "rest",
        kernelId: span.kernelId,
        pitch: span.pitch,
        tupletGroup,
        tupletNum: 3,
        tupletOccupied: 2
      });
      continue;
    }
    if (span.wholeMeasure === true) {
      events.push({
        measure: measureIndexAt(span.startTick),
        tick: span.startTick,
        sizeSixteenths: sixteenthsOf(lengthTicks),
        durationTicks: lengthTicks,
        wholeMeasure: true,
        kind: "rest",
        kernelId: null,
        pitch: null
      });
      continue;
    }
    if (lengthTicks > 4 * scale) {
      events.push({
        measure: measureIndexAt(span.startTick),
        tick: span.startTick,
        sizeSixteenths: sixteenthsOf(lengthTicks),
        durationTicks: lengthTicks,
        kind: span.kernelId ? "note" : "rest",
        kernelId: span.kernelId,
        pitch: span.pitch
      });
      continue;
    }
    let cursor = span.startTick;
    while (cursor < span.endTick) {
      const roomSixteenths = sixteenthsOf(span.endTick - cursor);
      let size: SymbolSize = 1;
      for (const candidate of [4, 3, 2] as const) {
        if (candidate <= roomSixteenths) {
          size = candidate;
          break;
        }
      }
      events.push({
        measure: measureIndexAt(cursor),
        tick: cursor,
        sizeSixteenths: size,
        durationTicks: size * scale,
        kind: span.kernelId ? "note" : "rest",
        kernelId: span.kernelId,
        pitch: span.pitch
      });
      cursor += size * scale;
    }
  }

  // R3 延音链：同 kernelId 相邻符号 tieNext/tiePrev；休止不参与（R3.3）。
  const byKernel = new Map<string, NotationEvent[]>();
  for (const event of events) {
    if (!event.kernelId) {
      continue;
    }
    const bucket = byKernel.get(event.kernelId);
    if (bucket) {
      bucket.push(event);
    } else {
      byKernel.set(event.kernelId, [event]);
    }
  }
  const tieGroups: Array<number[]> = [];
  for (const bucket of byKernel.values()) {
    bucket.sort((a, b) => a.tick - b.tick);
    if (bucket.length > 1) {
      tieGroups.push(bucket.map((event) => event.tick));
      for (let i = 0; i + 1 < bucket.length; i++) {
        bucket[i].tieNext = true;
        bucket[i + 1].tiePrev = true;
      }
    }
  }

  // 486：每行有效拍号（全键覆盖；旧模型=每行同一拍号）。492：键=行号，
  // 弱起模型下行 0=弱起行，行 1..measures=完整小节。
  const measureTimeSignatures = new Map<number, TimeSignature>();
  measureSpans.forEach((span, index) => {
    measureTimeSignatures.set(index, span.timeSignature);
  });

  const notation: Notation = { events, tieGroups, measures, measureTimeSignatures, measureSpans, gridPerBeat };
  if (pickupSpan) {
    notation.pickup = { startTick: pickupSpan.startTick, endTick: pickupSpan.endTick };
  }
  return notation;
}

// eventsAtMeasure：渲染/命中检测按小节取事件（保持推导顺序）。
export function eventsAtMeasure(notation: Notation, measure: number): NotationEvent[] {
  return notation.events.filter((event) => event.measure === measure);
}
