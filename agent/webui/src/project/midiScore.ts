/*
 * SIM-MUSIC-WIDGET-1（池序 441）：装置侧 MIDI 材料文件只读解析器（纯函数）。
 *
 * 数据源裁定（卡面领取节）：tutor workflow_data.materials 只含摘要（Go 侧
 * tutorsim.go 不下发音符序列），按卡面授权走「装置侧材料文件只读解析」——
 * 本文件是 UI 侧（webui 域内）的解析面，不落新后端端点、不改 Go/内核；
 * live 装载链内核回读（createAgentScoreBridge.reload，374 既有协议）由调用方
 * 接线（ProjectSurface tutorScoreLoader 接缝），后续真栈卡接入。
 *
 * 语法面：与 agent/internal/tutorsim/midi.go 同款既证集（SMF format 0/1、
 * metrical division、delta VLQ + running status、note on/off 配对），另解析
 * 拍号 meta 0x58 与 tempo meta 0x51（Go summary 不含拍号，谱面渲染需要）。
 * 确定性：beats=ticks/division；音符按 (start, pitch) 排序（同 Go），id 用
 * 排序序号（m1..mN）；网格/音域/时值校验复用 scoreworkbench/model.ts 的
 * validateModel（fail-honest），单声部守门同 kernel.reload（同刻多音 fail-closed）。
 */

import {
  GRID_PER_BEAT,
  ModelError,
  validateModel,
  type ModelGridPerBeat,
  type ScoreModel,
  type TimeSignature,
  type TimeSignatureChange
} from "../scoreworkbench/model";

export type MidiScoreSummary = {
  noteCount: number;
  durationBeats: number;
  tempoBPM: number;
  timeSignatureLabel: string;
};

export type MidiScoreDocument = {
  model: ScoreModel;
  summary: MidiScoreSummary;
};

const DEFAULT_TEMPO_BPM = 120; // SMF 缺省（500000 µs/qn），与 tutorsim/midi.go 同缺省

/**
 * 492 SCORE-PICKUP-WEB-1：弱起 marker 约定（与 491 MATERIAL-PICKUP-GO-1 一字不差）——
 * tick 0 的 marker meta（类型 0x06），文本恰为 `VIT_PICKUP_BEATS=<n>`，n=弱起小节
 * 拍数（四分音符=1，可有小数，按最短精确写法，如 0.5）。没有该 marker = 无弱起（0）。
 */
const PICKUP_MARKER_PREFIX = "VIT_PICKUP_BEATS=";

/** 492：轨内 marker meta 事件（0x06；文本保留原文供 fail-closed 报错写明原文）。 */
type TrackMarkerEvent = { tick: number; text: string };

/**
 * resolvePickupBeats：弱起 marker 列表 → 弱起拍数（492 目标 4，fail-closed）。
 * - 无 marker → 0（无弱起）；
 * - 多个 `VIT_PICKUP_BEATS=` marker → 抛错（写明个数与各 tick）；
 * - 不在 tick 0 → 抛错（写明 tick 与原文）；
 * - 文本不符合 `VIT_PICKUP_BEATS=<有限非负数>`（按最短精确写法，正则
 *   /^\d+(\.\d+)?$/，拒绝空值/负号/指数/Infinity 等）→ 抛错（写明原文）。
 * 非 VIT_PICKUP_BEATS 前缀的 marker（曲名等任意文本）不受影响、照常忽略。
 */
function resolvePickupBeats(markers: TrackMarkerEvent[]): number {
  if (markers.length === 0) {
    return 0;
  }
  if (markers.length > 1) {
    throw new Error(
      `midi score: 弱起 marker 重复（fail-closed）：${markers.length} 个 ${PICKUP_MARKER_PREFIX} marker（tick ${markers.map((marker) => marker.tick).join("、")}）`
    );
  }
  const marker = markers[0];
  if (marker.tick !== 0) {
    throw new Error(`midi score: 弱起 marker 不在 tick 0（fail-closed）：tick ${marker.tick} 处「${marker.text}」`);
  }
  const valueText = marker.text.slice(PICKUP_MARKER_PREFIX.length);
  if (!/^\d+(\.\d+)?$/.test(valueText)) {
    throw new Error(
      `midi score: 弱起 marker 文本格式不对（fail-closed）：「${marker.text}」（期望 ${PICKUP_MARKER_PREFIX}<有限非负数>）`
    );
  }
  const value = Number(valueText);
  if (!Number.isFinite(value) || value < 0) {
    throw new Error(
      `midi score: 弱起 marker 数值不合法（fail-closed）：「${marker.text}」（数值必须是有限非负数）`
    );
  }
  return value;
}

function u16(data: Uint8Array, pos: number): number {
  return (data[pos] << 8) | data[pos + 1];
}

function u32(data: Uint8Array, pos: number): number {
  return ((data[pos] << 24) | (data[pos + 1] << 16) | (data[pos + 2] << 8) | data[pos + 3]) >>> 0;
}

function ascii(data: Uint8Array, start: number, end: number): string {
  let out = "";
  for (let i = start; i < end; i++) out += String.fromCharCode(data[i]);
  return out;
}

// readVLQ：delta time 可变长数量（≤4 字节），失败 fail-closed。
function readVLQ(data: Uint8Array, pos: number): [value: number, next: number] {
  let value = 0;
  for (let i = 0; i < 4; i++) {
    if (pos >= data.length) throw new Error("midi score: VLQ 截断");
    const byte = data[pos];
    pos += 1;
    value = (value << 7) | (byte & 0x7f);
    if ((byte & 0x80) === 0) return [value, pos];
  }
  throw new Error("midi score: VLQ 超过 4 字节");
}

// parseMidiScore：SMF 字节 → 谱面模型 + 确定性摘要。
// 只读纯语法映射，不做音乐推断；不支持 format 2 / SMPTE division / 未闭合音符
// / 网格外时值 / 非单声部（全部 fail-closed，显形不乱补）。
export function parseMidiScore(data: Uint8Array): MidiScoreDocument {
  if (data.length < 14 || ascii(data, 0, 4) !== "MThd") {
    throw new Error("midi score: 缺 MThd 头");
  }
  const headerLen = u32(data, 4);
  if (headerLen < 6 || 8 + headerLen > data.length) {
    throw new Error("midi score: header 长度非法");
  }
  const format = u16(data, 8);
  const division = u16(data, 12);
  if (format > 1) {
    throw new Error(`midi score: 不支持 format ${format}（只认 0/1）`);
  }
  if (division === 0) {
    throw new Error("midi score: division=0");
  }
  if ((division & 0x8000) !== 0) {
    throw new Error(`midi score: 不支持 SMPTE division（0x${division.toString(16).padStart(4, "0")}）`);
  }

  let pos = 8 + headerLen;
  let tempoUSPerQN = 0;
  let tracks = 0;
  const raw: RawNote[] = [];
  // 486：逐轨收集 0x58（拍号）事件（tick 升序，同轨同刻同值已合并）。
  const trackMeterLists: TrackMeterEvent[][] = [];
  // 492：逐轨收集弱起 marker（文本以 VIT_PICKUP_BEATS= 开头的 0x06 事件）。
  const pickupMarkers: TrackMarkerEvent[] = [];
  while (pos < data.length) {
    if (pos + 8 > data.length) {
      throw new Error("midi score: chunk 头截断");
    }
    const chunkType = ascii(data, pos, pos + 4);
    const chunkLen = u32(data, pos + 4);
    pos += 8;
    if (pos + chunkLen > data.length) {
      throw new Error(`midi score: chunk ${chunkType} 长度越界`);
    }
    const bodyStart = pos;
    const bodyEnd = pos + chunkLen;
    pos = bodyEnd;
    if (chunkType !== "MTrk") continue; // 未知 chunk 跳过（SMF 规范允许）
    tracks += 1;
    const track = parseMidiTrack(data, bodyStart, bodyEnd, division);
    raw.push(...track.notes);
    if (tempoUSPerQN === 0 && track.tempoUSPerQN > 0) {
      tempoUSPerQN = track.tempoUSPerQN;
    }
    if (track.meterEvents.length > 0) {
      trackMeterLists.push(track.meterEvents);
    }
    for (const marker of track.markerEvents) {
      if (marker.text.startsWith(PICKUP_MARKER_PREFIX)) {
        pickupMarkers.push(marker);
      }
    }
  }
  if (tracks === 0) {
    throw new Error("midi score: 无 MTrk 轨道");
  }

  const meterTable = meterTableFromTracks(trackMeterLists, division);
  const firstMeter = meterTable[0];
  const model = scoreModelFromNotes(
    raw,
    { numerator: firstMeter.numerator, denominator: firstMeter.denominator },
    meterTable,
    resolvePickupBeats(pickupMarkers)
  );

  let duration = 0;
  for (const note of model.notes) {
    if (note.startBeats + note.lengthBeats > duration) duration = note.startBeats + note.lengthBeats;
  }
  const tempoBPM = tempoUSPerQN > 0 ? 60_000_000 / tempoUSPerQN : DEFAULT_TEMPO_BPM;
  return {
    model,
    summary: {
      noteCount: model.notes.length,
      durationBeats: duration,
      tempoBPM,
      timeSignatureLabel: `${model.timeSignature.numerator}/${model.timeSignature.denominator}`
    }
  };
}

type RawNote = { pitch: number; startBeats: number; lengthBeats: number };

/** 486：轨内 0x58 事件（tick 域；轨内同刻同值已合并、同刻异值已抛错）。 */
type TrackMeterEvent = { tick: number; numerator: number; denominator: number };

/**
 * meterTableFromTracks：轨内 0x58 事件列表 → 全局拍号表（486 目标 2a）。
 * - 无任何 0x58 → 单项 4/4（既有缺省惯例）；
 * - 单轨有表 → 直接采用；多轨都有表 → 序列必须完全一致（长度、每个 tick、
 *   每个值），否则 fail-closed 并写明位置与两边值（卡面：跨轨冲突不静默合并）；
 * - 每项换算 startBeat = tick ÷ division（拍域），分母非 4 / 网格外位置在
 *   此处 fail-closed（写明 tick 与 beat）。
 */
function meterTableFromTracks(trackLists: TrackMeterEvent[][], division: number): TimeSignatureChange[] {
  if (trackLists.length === 0) {
    return [{ startBeat: 0, numerator: 4, denominator: 4 }];
  }
  const source = trackLists[0];
  for (let t = 1; t < trackLists.length; t++) {
    const other = trackLists[t];
    if (other.length !== source.length) {
      throw new Error(
        `midi score: 跨轨拍号序列不一致（fail-closed）：轨 1 有 ${source.length} 项、轨 ${t + 1} 有 ${other.length} 项`
      );
    }
    for (let i = 0; i < source.length; i++) {
      const a = source[i];
      const b = other[i];
      if (a.tick !== b.tick || a.numerator !== b.numerator || a.denominator !== b.denominator) {
        throw new Error(
          `midi score: 跨轨拍号冲突（fail-closed）：tick ${a.tick} 处 轨 1=${a.numerator}/${a.denominator}、轨 ${t + 1}=${b.numerator}/${b.denominator}`
        );
      }
    }
  }
  return source.map((event, index) => {
    if (event.denominator !== 4) {
      throw new Error(
        `midi score: [bad_timesig] 拍号表第 ${index + 1} 项（tick ${event.tick}）denominator=${event.denominator} 不是 4（v1 谱面只支持分母 4，fail-closed）`
      );
    }
    const startBeat = event.tick / division;
    const gridTicks = startBeat * GRID_PER_BEAT;
    if (Math.abs(gridTicks - Math.round(gridTicks)) >= 1e-9) {
      throw new Error(
        `midi score: 拍号表第 ${index + 1} 项位置不在 16 分网格（tick ${event.tick} = ${startBeat} 拍，fail-closed 不取整）`
      );
    }
    return { startBeat, numerator: event.numerator, denominator: event.denominator };
  });
}

/**
 * scoreModelFromNotes：beats 域音符数组 → 谱面模型（SIM-LIVE-SCORE-LINK-1
 * 443 回读链与 441 装置解析共用的同语义尾段）：按 (start,pitch) 排序 →
 * 单声部守门（同 kernel.reload：同刻多音=和弦，v1 fail-closed）→ id=m1..mN →
 * validateModel（网格/音域/时值 fail-honest）。拍号缺省 4/4（SMF 无拍号 meta
 * 的既有惯例；Go 回读端点复用 tutorsim.ParseMidi，不解析拍号 meta 0x58——
 * 装置侧 midiScore.ts 解析链保留完整拍号支持，见 443 卡边界登记）。
 * 486：可选第三参 timeSignatures（拍号表，单位=拍）——material_score 回读透传
 * 缝。表在场时模型 timeSignature 取表首项（首项必须与显式传入的 timeSignature
 * 一致，validateModel fail-closed）；不传表时行为与改动前完全一致。
 * 492：可选第四参 pickupBeats（弱起拍数，单位=拍）——marker/线格式透传缝。
 * undefined 或 0 = 无弱起（模型不落字段，与改动前完全一致）；非法值（非有限
 * 非负数）fail-closed；正值落字段后由 validateModel 做网格校验（网格外
 * fail-closed 不取整）。既有调用方式（≤3 参）保持可用。
 * SCORE-TUPLET-1：可选第五参 gridPerBeat（4|12；缺省 4=旧行为）——材料只读
 * 谱面传 12（1/3 拍三连音合法）；midiScore 解析/编辑器/内核链路不传（4）。
 */
export function scoreModelFromNotes(
  raw: ReadonlyArray<RawNote>,
  timeSignature?: TimeSignature,
  timeSignatures?: ReadonlyArray<TimeSignatureChange>,
  pickupBeats?: number,
  gridPerBeat?: ModelGridPerBeat
): ScoreModel {
  // SCORE-TUPLET-1：网格 additive（缺省 4=旧行为）；同刻单声部守门必须按同一
  // 网格取整，否则 1/3 拍音会被 16 分取整折叠成「同刻多音」而误报。
  const grid = gridPerBeat ?? 4;
  if (grid !== 4 && grid !== 12) {
    throw new ModelError("bad_grid", `gridPerBeat ${String(grid)} not supported (only 4 or 12)`);
  }
  const notes = [...raw].sort((a, b) => a.startBeats - b.startBeats || a.pitch - b.pitch);
  const byTick = new Map<number, number>();
  for (const note of notes) {
    const tick = Math.round(note.startBeats * grid);
    byTick.set(tick, (byTick.get(tick) ?? 0) + 1);
  }
  for (const [tick, count] of byTick) {
    if (count > 1) {
      throw new Error(`midi score: 非单声部（tick ${tick} 有 ${count} 个同刻音符）——v1 不支持和弦`);
    }
  }
  const hasTable = Array.isArray(timeSignatures) && timeSignatures.length > 0;
  // 显式传入的 timeSignature 优先（validateModel 守门：与表首项不一致 fail-closed）；
  // 未传且带表 → 取表首项；未传且无表 → 4/4 缺省（既有惯例）。
  const effectiveTimeSignature =
    timeSignature ??
    (hasTable
      ? { numerator: timeSignatures[0].numerator, denominator: timeSignatures[0].denominator }
      : { numerator: 4, denominator: 4 });
  const model: ScoreModel = {
    timeSignature: effectiveTimeSignature,
    notes: notes.map((note, index) => ({ id: `m${index + 1}`, pitch: note.pitch, startBeats: note.startBeats, lengthBeats: note.lengthBeats }))
  };
  // SCORE-TUPLET-1：只在显式传 12 时落字段（材料路径；编辑器/midiScore 缺省不落，
  // 旧模型 JSON/序列化逐字不变）。
  if (grid === 12) {
    model.gridPerBeat = 12;
  }
  if (hasTable) {
    model.timeSignatures = timeSignatures.map((entry) => ({
      startBeat: entry.startBeat,
      numerator: entry.numerator,
      denominator: entry.denominator
    }));
  }
  if (pickupBeats !== undefined) {
    // 参数级守门：非法值显形（不静默丢弃）；0=无弱起（不落字段，与缺省同义）；
    // 正值落字段，网格校验归 validateModel（grid_misaligned fail-closed 不取整）。
    if (!Number.isFinite(pickupBeats) || pickupBeats < 0) {
      throw new ModelError("bad_pickup", `pickupBeats must be a finite non-negative number (got ${pickupBeats})`);
    }
    if (pickupBeats > 0) {
      model.pickupBeats = pickupBeats;
    }
  }
  validateModel(model);
  return model;
}

function parseMidiTrack(
  data: Uint8Array,
  start: number,
  end: number,
  division: number
): { notes: RawNote[]; tempoUSPerQN: number; meterEvents: TrackMeterEvent[]; markerEvents: TrackMarkerEvent[] } {
  let pos = start;
  let tick = 0;
  let runningStatus = 0;
  let tempoUSPerQN = 0;
  // 486：0x58 事件保留 tick 位置；同刻同值合并为一项，同刻异值 fail-closed。
  const meterEvents: TrackMeterEvent[] = [];
  // 492：0x06 marker 事件保留 tick 与原文（弱起语义归 parseMidiScore 的
  // resolvePickupBeats；其余文本 marker 收集但不影响解析）。
  const markerEvents: TrackMarkerEvent[] = [];
  type OpenNote = { startTick: number; velocity: number };
  const open = new Map<number, OpenNote>(); // key=(channel<<7)|pitch
  const notes: RawNote[] = [];

  const closeNote = (key: number, endTick: number) => {
    const opened = open.get(key);
    if (!opened) return; // 未配对 note off 忽略（同 tutorsim/midi.go closeNote）
    let lengthTicks = endTick - opened.startTick;
    if (lengthTicks < 0) lengthTicks = 0;
    notes.push({
      pitch: key & 0x7f,
      startBeats: opened.startTick / division,
      lengthBeats: lengthTicks / division
    });
    open.delete(key);
  };

  while (pos < end) {
    const [delta, afterDelta] = readVLQ(data, pos);
    pos = afterDelta;
    tick += delta;
    if (pos >= end) throw new Error("midi score: 事件状态字节截断");
    const first = data[pos];
    let status: number;
    if (first & 0x80) {
      status = first;
      runningStatus = first;
      pos += 1;
    } else {
      if (runningStatus === 0) throw new Error("midi score: running status 前缺状态字节");
      status = runningStatus;
    }
    if (status === 0xff) {
      // meta：type + VLQ length + data
      if (pos >= end) throw new Error("midi score: meta 事件截断");
      const metaType = data[pos];
      pos += 1;
      const [metaLen, afterMetaLen] = readVLQ(data, pos);
      pos = afterMetaLen;
      if (pos + metaLen > end) throw new Error(`midi score: meta 数据越界（type 0x${metaType.toString(16).padStart(2, "0")}）`);
      if (metaType === 0x51 && metaLen === 3) {
        tempoUSPerQN = (data[pos] << 16) | (data[pos + 1] << 8) | data[pos + 2];
      } else if (metaType === 0x06) {
        markerEvents.push({ tick, text: ascii(data, pos, pos + metaLen) });
      } else if (metaType === 0x58 && metaLen >= 4) {
        // nn/dd/cc/bb：dd=2 的负对数（0xE0 低半字节域）
        const numerator = data[pos];
        const denominator = 2 ** data[pos + 1];
        const last = meterEvents[meterEvents.length - 1];
        if (last && last.tick === tick) {
          // 486：同一 tick 重复出现——相同值合并为一项，不同值 fail-closed（写明 tick 与两边值）。
          if (last.numerator !== numerator || last.denominator !== denominator) {
            throw new Error(
              `midi score: 同一位置拍号冲突（fail-closed）：tick ${tick} 处 ${last.numerator}/${last.denominator} 与 ${numerator}/${denominator} 相邻出现`
            );
          }
        } else {
          meterEvents.push({ tick, numerator, denominator });
        }
      }
      pos += metaLen;
    } else if (status === 0xf0 || status === 0xf7) {
      const [length, afterLength] = readVLQ(data, pos);
      pos = afterLength;
      if (pos + length > end) throw new Error("midi score: SysEx 数据越界");
      pos += length;
    } else if ((status & 0xf0) === 0x90) {
      if (pos + 2 > end) throw new Error("midi score: note on 数据截断");
      const pitch = data[pos];
      const velocity = data[pos + 1];
      pos += 2;
      const key = ((status & 0x0f) << 7) | pitch;
      if (velocity === 0) {
        closeNote(key, tick);
      } else if (open.has(key)) {
        throw new Error(`midi score: 同一音符重复开启（channel ${status & 0x0f} pitch ${pitch}）`);
      } else {
        open.set(key, { startTick: tick, velocity });
      }
    } else if ((status & 0xf0) === 0x80) {
      if (pos + 2 > end) throw new Error("midi score: note off 数据截断");
      const pitch = data[pos];
      pos += 2;
      closeNote(((status & 0x0f) << 7) | pitch, tick);
    } else if ((status & 0xf0) === 0xa0 || (status & 0xf0) === 0xb0 || (status & 0xf0) === 0xe0) {
      if (pos + 2 > end) throw new Error("midi score: 通道事件数据截断");
      pos += 2;
    } else if ((status & 0xf0) === 0xc0 || (status & 0xf0) === 0xd0) {
      if (pos + 1 > end) throw new Error("midi score: 通道事件数据截断");
      pos += 1;
    } else {
      throw new Error(`midi score: 不支持的状态字节 0x${status.toString(16).padStart(2, "0")}`);
    }
  }
  if (open.size > 0) {
    throw new Error(`midi score: ${open.size} 个音符未闭合（fail-closed）`);
  }
  return { notes, tempoUSPerQN, meterEvents, markerEvents };
}
