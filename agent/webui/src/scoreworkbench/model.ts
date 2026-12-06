// SCORE-WORKBENCH-1 M1：beat-grid 记谱模型（kernel 形状，推导规则的输入）。
// 契约：DERIVATION_RULES.md §0——GRID_PER_BEAT=4（16 分网格），内核形状音符
// {id, pitch, startBeats, lengthBeats}（beats 相对 clip 起点，time_unit:"beats"），
// id 为内核稳定音符 ID（一等公民，编辑/延音/回读映射全挂它）。
// 确定性：beats↔tick 换算只用整除，无浮点累积；网格外值 fail-honest 不取整。
//
// SCORE-TUPLET-1（additive）：材料只读谱面可有 1/3 拍三连音 → ScoreModel 增
// gridPerBeat?: 4|12（缺省 4=旧行为/编辑器/内核链路）。12 网格只由
// lesson/scoreSupport（material_score 材料路径）落字段，编辑器/内核仍按
// GRID_PER_BEAT=4 换算（beatsToTicks/ticksToBeats/beatsRoundedToTicks 缺省即 4）。

export const GRID_PER_BEAT = 4;

/** SCORE-TUPLET-1：12 网格常量（每拍 12 tick；1/3 拍=4 tick、2/3 拍=8 tick）。 */
export const TUPLET_GRID_PER_BEAT = 12;

/** SCORE-TUPLET-1：模型网格（additive；缺省 4）。 */
export type ModelGridPerBeat = 4 | 12;

export type TimeSignature = {
  numerator: number;
  denominator: number;
};

// 内核形状音符（get_midi_clip_notes 回读对齐）
export type KernelNote = {
  id: string;
  pitch: number;
  startBeats: number;
  lengthBeats: number;
};

export type ScoreModel = {
  timeSignature: TimeSignature;
  notes: KernelNote[];
  /**
   * 486 SCORE-METER-MAP-1：可选拍号表——谱内换拍号的只读显示路径。
   * 单位是「拍」（四分音符=1，可有小数），**不是** GRID_PER_BEAT 网格 tick。
   * 升序、首项 startBeat=0、首项与 timeSignature 一致；缺省/undefined=旧单拍号
   * 模型，推导与渲染走既有路径，结果与改动前完全一致（AGENTS §11 缺省语义）。
   * 编辑/草稿/写内核仍只支持单拍号（多段表进编辑路径 fail-closed，见 edit.ts）。
   */
  timeSignatures?: TimeSignatureChange[];
  /**
   * 492 SCORE-PICKUP-WEB-1：可选弱起拍数——单位是「拍」（四分音符=1，可有小数），
   * 缺省/undefined/0 = 无弱起（旧模型，推导结果与改动前完全一致，AGENTS §11）。
   * 弱起段 = tick 0 到弱起结束的不足小节（derive.ts：不占小节号、不画拍线、
   * 总小节数不含它）。必须落在 16 分网格（与拍号表位置同规则，网格外 fail-closed
   * 不取整）。带弱起的谱进编辑路径 fail-closed（只支持查看，见 edit.ts）。
   */
  pickupBeats?: number;
  /**
   * SCORE-TUPLET-1：可选网格比例（additive；缺省/undefined=4=16 分网格旧行为）。
   * 12 = 每拍 12 tick，容纳 s3 材料的 1/3 拍三连音（只读材料谱面路径：
   * materialScoreModel 自动检测后落本字段；编辑器/内核/判分链路不传）。
   * 在场时 validateModel 按该网格校验全部 startBeats/lengthBeats/弱起/拍号位置；
   * 12 网格是 4 网格的超集（12 被 4 整除），旧内容逐项等价。
   */
  gridPerBeat?: ModelGridPerBeat;
};

// 486：拍号表项（start_beat 线格式的模型侧同形，单位=拍）。
export type TimeSignatureChange = {
  startBeat: number;
  numerator: number;
  denominator: number;
};

export type ModelErrorCode =
  | "grid_misaligned"
  | "bad_pitch"
  | "negative_length"
  | "bad_timesig"
  | "bad_pickup"
  | "empty_id"
  | "bad_grid"
  | "tuplet_incomplete";

export class ModelError extends Error {
  readonly code: ModelErrorCode;
  constructor(code: ModelErrorCode, detail: string) {
    super(`score model error [${code}]: ${detail}`);
    this.code = code;
  }
}

export function beatsToTicks(beats: number): number {
  return beats * GRID_PER_BEAT;
}

export function ticksToBeats(ticks: number): number {
  return ticks / GRID_PER_BEAT;
}

// beatsPerMeasure：v1 仅 denominator=4（DERIVATION_RULES §0/§6），其余 fail-honest。
export function beatsPerMeasure(timeSignature: TimeSignature): number {
  if (timeSignature.denominator !== 4) {
    throw new ModelError(
      "bad_timesig",
      `v1 supports denominator=4 only (got ${timeSignature.numerator}/${timeSignature.denominator})`
    );
  }
  if (!Number.isInteger(timeSignature.numerator) || timeSignature.numerator < 1 || timeSignature.numerator > 8) {
    throw new ModelError("bad_timesig", `unusable numerator ${timeSignature.numerator}`);
  }
  return timeSignature.numerator;
}

export function measureLengthTicks(timeSignature: TimeSignature, gridPerBeat: ModelGridPerBeat = GRID_PER_BEAT): number {
  return beatsPerMeasure(timeSignature) * gridPerBeat;
}

// SCORE-TUPLET-1：模型有效网格（缺省 4；非法值由 validateModel 显形）。
export function modelGridPerBeat(model: ScoreModel): ModelGridPerBeat {
  return model.gridPerBeat ?? GRID_PER_BEAT;
}

// validateGridPerBeat：additive 字段运行时守门（TS 字面量外的 JSON 输入 fail-closed）。
export function validateGridPerBeat(model: ScoreModel): void {
  const grid = model.gridPerBeat;
  if (grid === undefined) {
    return;
  }
  if (grid !== GRID_PER_BEAT && grid !== TUPLET_GRID_PER_BEAT) {
    throw new ModelError("bad_grid", `gridPerBeat ${String(grid)} not supported (only 4 or 12)`);
  }
}

/** SCORE-TUPLET-1：在格文案（4 网格保持旧文案逐字不变；12 网格换比例说明）。 */
function gridDescription(gridPerBeat: number): string {
  return gridPerBeat === GRID_PER_BEAT
    ? "16th grid (multiples of 0.25)"
    : `${gridPerBeat}th grid (multiples of 1/${gridPerBeat})`;
}

// validateTimeSignatures：拍号表校验（486；字段缺席=旧模型零变化）。
// 规则（卡面目标 1/3/7 + 逐小节推导的整数 tick 前提）：
// - 数组非空；startBeat 升序且首项为 0；分子正整数 1..8；分母 v1 只认 4；
// - startBeat 落 16 分网格（网格外拍号点会破坏推导的整数 tick 不变量，fail-closed 不取整）；
// - 首项必须与 timeSignature 一致（单项表同值约束的推广：表是 timeSignature 的权威细化）。
// 注：拍号段不要求是整小节倍数——卡面授权样例（4/4@0 拍 + 3/4@1 拍）首段只有
// 1 拍；推导层对不足/超出小节长的段按确定性规则铺（见 derive.measureSpansOf）。
export function validateTimeSignatures(model: ScoreModel, gridPerBeat: ModelGridPerBeat = modelGridPerBeat(model)): void {
  const table = model.timeSignatures;
  if (!table) {
    return;
  }
  if (!Array.isArray(table) || table.length === 0) {
    throw new ModelError("bad_timesig", "timeSignatures must be a non-empty array");
  }
  table.forEach((entry, index) => {
    if (!Number.isFinite(entry.startBeat) || entry.startBeat < 0) {
      throw new ModelError("bad_timesig", `timeSignatures[${index}] invalid startBeat ${entry.startBeat}`);
    }
    if (!Number.isInteger(entry.numerator) || entry.numerator < 1 || entry.numerator > 8) {
      throw new ModelError("bad_timesig", `timeSignatures[${index}] unusable numerator ${entry.numerator}`);
    }
    if (entry.denominator !== 4) {
      throw new ModelError(
        "bad_timesig",
        `timeSignatures[${index}] denominator ${entry.denominator} not supported (v1 supports denominator=4 only)`
      );
    }
    if (!onGridAt(entry.startBeat, gridPerBeat)) {
      throw new ModelError(
        "grid_misaligned",
        `timeSignatures[${index}] startBeat ${entry.startBeat} not on ${gridDescription(gridPerBeat)}`
      );
    }
    if (index === 0) {
      if (entry.startBeat !== 0) {
        throw new ModelError("bad_timesig", `timeSignatures[0] startBeat must be 0 (got ${entry.startBeat})`);
      }
      if (
        entry.numerator !== model.timeSignature.numerator ||
        entry.denominator !== model.timeSignature.denominator
      ) {
        throw new ModelError(
          "bad_timesig",
          `timeSignatures[0] (${entry.numerator}/${entry.denominator}) must match timeSignature (${model.timeSignature.numerator}/${model.timeSignature.denominator})`
        );
      }
    } else if (entry.startBeat <= table[index - 1].startBeat) {
      throw new ModelError(
        "bad_timesig",
        `timeSignatures[${index}] startBeat ${entry.startBeat} not ascending after ${table[index - 1].startBeat}`
      );
    }
  });
}

// validatePickupBeats：弱起拍数校验（492；字段缺席=旧模型零变化）。
// 规则（卡面目标 2/3）：undefined 或 0 = 无弱起（合法）；在场必须有限非负且落
// 16 分网格（网格外弱起点会破坏推导的整数 tick 不变量，fail-closed 不取整）。
export function validatePickupBeats(model: ScoreModel, gridPerBeat: ModelGridPerBeat = modelGridPerBeat(model)): void {
  const pickup = model.pickupBeats;
  if (pickup === undefined) {
    return;
  }
  if (!Number.isFinite(pickup) || pickup < 0) {
    throw new ModelError("bad_pickup", `pickupBeats must be a finite non-negative number (got ${pickup})`);
  }
  if (!onGridAt(pickup, gridPerBeat)) {
    throw new ModelError(
      "grid_misaligned",
      `pickupBeats ${pickup} not on ${gridDescription(gridPerBeat)}`
    );
  }
}

// validateModel：模型入口校验（fail-honest；网格外/越界 pitch/负长度/空 id 显形）。
// SCORE-TUPLET-1：网格取 model.gridPerBeat ?? 4（12=1/12 倍数合法；4=原 16 分
// fail-closed，逐字不变）。
export function validateModel(model: ScoreModel): void {
  validateGridPerBeat(model);
  const gridPerBeat = modelGridPerBeat(model);
  beatsPerMeasure(model.timeSignature);
  validateTimeSignatures(model, gridPerBeat);
  validatePickupBeats(model, gridPerBeat);
  for (const note of model.notes) {
    if (!note.id || typeof note.id !== "string") {
      throw new ModelError("empty_id", `note id missing: ${JSON.stringify(note)}`);
    }
    if (!Number.isFinite(note.pitch) || !Number.isInteger(note.pitch) || note.pitch < 0 || note.pitch > 127) {
      throw new ModelError("bad_pitch", `note ${note.id} pitch ${note.pitch} outside 0-127`);
    }
    if (!(note.startBeats >= 0) || !(note.lengthBeats > 0)) {
      throw new ModelError("negative_length", `note ${note.id} start=${note.startBeats} length=${note.lengthBeats}`);
    }
    if (!onGridAt(note.startBeats, gridPerBeat) || !onGridAt(note.lengthBeats, gridPerBeat)) {
      throw new ModelError(
        "grid_misaligned",
        `note ${note.id} start=${note.startBeats} length=${note.lengthBeats} not on ${gridDescription(gridPerBeat)}`
      );
    }
  }
}

/** SCORE-TUPLET-1：任意网格上的在格判定（缺省 4 = 旧 onGrid 逐字语义）。 */
export function onGridAt(beats: number, gridPerBeat: number = GRID_PER_BEAT): boolean {
  const ticks = beats * gridPerBeat;
  return Number.isFinite(ticks) && Math.abs(ticks - Math.round(ticks)) < 1e-9;
}

// roundTripTicks：内核往返换算的唯一入口（读写两端共用，防漂移）。
// SCORE-TUPLET-1：第二参 additive（缺省 4=编辑器/内核原语义）；材料推导层传 12。
export function beatsRoundedToTicks(beats: number, gridPerBeat: number = GRID_PER_BEAT): number {
  const ticks = beats * gridPerBeat;
  const rounded = Math.round(ticks);
  if (Math.abs(ticks - rounded) >= 1e-9) {
    throw new ModelError(
      "grid_misaligned",
      gridPerBeat === GRID_PER_BEAT ? `beats=${beats} not on grid` : `beats=${beats} not on grid (${gridPerBeat} ticks/beat)`
    );
  }
  return rounded;
}

// defaultScoreModel：本地起步模型（2/4 两小节空谱——点击放符开始编辑；
// 课程硬需求拍号=2/4，内核工程拍号语义候 375 卡，见 DERIVATION_RULES §6）。
export function defaultScoreModel(): ScoreModel {
  return { timeSignature: { numerator: 2, denominator: 4 }, notes: [] };
}

export function serializeModel(model: ScoreModel): string {  return JSON.stringify({
    timeSignature: model.timeSignature,
    notes: model.notes.map((note) => ({
      id: note.id,
      pitch: note.pitch,
      startBeats: note.startBeats,
      lengthBeats: note.lengthBeats
    })),
    // SCORE-TUPLET-1 additive：只在非缺省时落字段（旧模型 JSON 逐字节不变）。
    ...(model.gridPerBeat !== undefined ? { gridPerBeat: model.gridPerBeat } : {})
  });
}

export function deserializeModel(json: string): ScoreModel {
  const parsed = JSON.parse(json) as ScoreModel;
  if (!parsed || typeof parsed !== "object" || !parsed.timeSignature || !Array.isArray(parsed.notes)) {
    throw new ModelError("bad_timesig", "serialized model shape mismatch");
  }
  const model: ScoreModel = {
    timeSignature: {
      numerator: parsed.timeSignature.numerator,
      denominator: parsed.timeSignature.denominator
    },
    notes: parsed.notes.map((note) => ({
      id: String(note.id),
      pitch: Number(note.pitch),
      startBeats: Number(note.startBeats),
      lengthBeats: Number(note.lengthBeats)
    }))
  };
  if (parsed.gridPerBeat !== undefined) {
    model.gridPerBeat = parsed.gridPerBeat;
  }
  validateModel(model);
  return model;
}
