// SCORE-WORKBENCH-1 M2：本地编辑缓冲与编辑操作（治理粒度=本地缓冲+显式 apply
// 单次确认——主管工作假设，RiskConfirm 语义对齐：所有编辑只改本地 working 模型，
// 面板显式「写入内核」才产一次 replace_region 整段覆盖（A5 保存=整段覆盖语义）。
// 全部操作确定性、网格对齐（tick=16 分数）。
// 561 SCORE-DUR-SNAP-1：placeNote/dragNote（左键输入/移动）改为拒绝重叠——目标
// 区间撞任何已有音 → 原样返回不写入/不移动（用户裁定：左键永不切短别的音）；
// paint 覆盖语义（clearSpan）只保留在休止插入与改时值/附点路径。

import {
  GRID_PER_BEAT,
  beatsRoundedToTicks,
  serializeModel,
  validateModel,
  type KernelNote,
  type ScoreModel
} from "./model";

export type EditBuffer = {
  base: ScoreModel;
  working: ScoreModel;
  nextLocalID: number;
};

export function createEditBuffer(base: ScoreModel): EditBuffer {
  validateModel(base);
  // 486 SCORE-METER-MAP-1 目标 6：谱内换拍号的谱面只进只读显示路径（谱面卡）。
  // 多段拍号表进入编辑缓冲（编辑/草稿存盘/写内核的上游唯一入口）= fail-closed，
  // 错误信息写明「多段拍号的谱面目前只支持查看」。ScoreWorkbenchPanel 的渲染期
  // 错误边界与内核装载 catch 会把本错误显形（不卸载对话流/面板树）。
  if (base.timeSignatures && base.timeSignatures.length > 1) {
    throw new Error(
      `多段拍号的谱面目前只支持查看（${base.timeSignatures.length} 段拍号表；编辑/草稿/写内核 v1 仅支持单拍号）`
    );
  }
  // 492 SCORE-PICKUP-WEB-1 目标 7：带弱起的谱面同样只进只读显示路径（fail-closed，
  // 错误信息写明「带弱起的谱面目前只支持查看」）。
  if (base.pickupBeats !== undefined && base.pickupBeats > 0) {
    throw new Error(`带弱起的谱面目前只支持查看（弱起 ${base.pickupBeats} 拍；编辑/草稿/写内核 v1 不支持弱起）`);
  }
  return { base, working: cloneModel(base), nextLocalID: 1 };
}

function cloneModel(model: ScoreModel): ScoreModel {
  return {
    timeSignature: { ...model.timeSignature },
    notes: model.notes.map((note) => ({ ...note }))
  };
}

export function bufferDirty(buffer: EditBuffer): boolean {
  return serializeModel(buffer.base) !== serializeModel(buffer.working);
}

export function bufferDiffSummary(buffer: EditBuffer): { added: number; removed: number; changed: number } {
  const baseByID = new Map(buffer.base.notes.map((note) => [note.id, note]));
  const workingByID = new Map(buffer.working.notes.map((note) => [note.id, note]));
  let added = 0;
  let removed = 0;
  let changed = 0;
  for (const [id, note] of workingByID) {
    const before = baseByID.get(id);
    if (!before) {
      added++;
    } else if (before.pitch !== note.pitch || before.startBeats !== note.startBeats || before.lengthBeats !== note.lengthBeats) {
      changed++;
    }
  }
  for (const id of baseByID.keys()) {
    if (!workingByID.has(id)) {
      removed++;
    }
  }
  return { added, removed, changed };
}

// 557 SCORE-LOCAL-ID-1：本地编号派发（纯函数）——从 nextLocalID 起找第一个未被
// working.notes 占用的 local-N（防碰撞：极端情况如载入的内核音符恰好同名）；
// 调用方必须把返回的计数器写进**新**缓冲（旧实现 `local-${buffer.nextLocalID++}`
// 自增落在旧对象上，返回缓冲计数器不变 → 连落音同号 local-1，橡皮按编号删波及
// 同号音符）。拆段/tieRelease 的 `#split-*` 合成 id 含 `#`，与本命名空间互斥。
function nextLocalId(buffer: EditBuffer): { id: string; nextLocalID: number } {
  const taken = new Set(buffer.working.notes.map((note) => note.id));
  let counter = buffer.nextLocalID;
  let id = `local-${counter}`;
  while (taken.has(id)) {
    counter += 1;
    id = `local-${counter}`;
  }
  return { id, nextLocalID: counter + 1 };
}

function notesOverlapping(model: ScoreModel, startTick: number, endTick: number): KernelNote[] {
  return model.notes.filter((note) => {
    const noteStart = beatsRoundedToTicks(note.startBeats);
    const noteEnd = beatsRoundedToTicks(note.startBeats + note.lengthBeats);
    return noteStart < endTick && startTick < noteEnd;
  });
}

// 561 SCORE-DUR-SNAP-1：重叠判定（铅笔落音 / 光标处写音 / 拖动已有音三处共用）。
// 判定=闭开区间 [startTick,endTick) 与任何**其它**音符（excludeId 排除被拖音符
// 自身）时间相交；首尾相接不算重叠。命中=面板提示「这里已有音——先擦掉，或换
// 一个位置」且不写入/不移动；edit 层同一函数兜底拒绝（fail-honest 原样返回）。
export function spanOverlapsNote(model: ScoreModel, startTick: number, endTick: number, excludeId?: string): boolean {
  return model.notes.some((note) => {
    if (excludeId !== undefined && note.id === excludeId) {
      return false;
    }
    const noteStart = beatsRoundedToTicks(note.startBeats);
    const noteEnd = beatsRoundedToTicks(note.startBeats + note.lengthBeats);
    return noteStart < endTick && startTick < noteEnd;
  });
}

// clearSpan：paint 语义核心——把 [startTick,endTick) 内的旧音符时间清掉：
// 完全被覆盖的音符删除；部分覆盖的音符被截短（截短到 0 = 删除）。确定性：按 id 稳定排序。
// 570 起只服务于「改时值/附点」（setDuration/toggleDot，维持现状另议）；
// placeNote/dragNote 的左键输入/移动路径走 spanOverlapsNote 拒绝重叠（用户裁定：
// 左键永不切短别的音），休止工具改为纯光标定位（570：休止=输入休止，无清除
// 语义；insertRest 已删），都不再经过本函数。
function clearSpan(model: ScoreModel, startTick: number, endTick: number): void {
  const victims = notesOverlapping(model, startTick, endTick).sort((a, b) => a.id.localeCompare(b.id));
  const keep: KernelNote[] = [];
  for (const note of model.notes) {
    const victim = victims.find((item) => item.id === note.id);
    if (!victim) {
      keep.push(note);
      continue;
    }
    const noteStart = beatsRoundedToTicks(note.startBeats);
    const noteEnd = beatsRoundedToTicks(note.startBeats + note.lengthBeats);
    if (noteStart >= startTick && noteEnd <= endTick) {
      continue; // 完全覆盖 → 删除
    }
    if (noteStart < startTick && noteEnd > endTick) {
      // 跨越整个新区间 → 拆两段（保留前段+后段）
      keep.push({
        ...note,
        lengthBeats: (startTick - noteStart) / GRID_PER_BEAT
      });
      keep.push({
        ...note,
        id: `${note.id}#split-${startTick}`,
        startBeats: endTick / GRID_PER_BEAT,
        lengthBeats: (noteEnd - endTick) / GRID_PER_BEAT
      });
      continue;
    }
    if (noteStart < startTick) {
      keep.push({ ...note, lengthBeats: (startTick - noteStart) / GRID_PER_BEAT });
    } else {
      keep.push({ ...note, startBeats: endTick / GRID_PER_BEAT, lengthBeats: (noteEnd - endTick) / GRID_PER_BEAT });
    }
  }
  const withoutEmpty = keep.filter((note) => note.lengthBeats > 0);
  // 拆段产生的合成 id 防碰撞（同 note 二次拆）：
  model.notes = withoutEmpty;
}

// placeNote：点击放符。561 裁定（2026-11-29 23:0x 用户交互模型：左键只管输入与
// 移动、永不切短别的音）：目标区间与任何已有音符重叠（部分/完全）→ 原样返回
// （不写入、不截短、不删除旧音；提示由面板层给）。paint 覆盖语义自此退出本函数
// （clearSpan 只保留在 insertRest/setDuration 的休止与改时值路径）。557：编号经
// nextLocalId 派发（防碰撞），递增后的计数器随返回的新缓冲走——只在成功路径递增。
export function placeNote(buffer: EditBuffer, pitch: number, startTick: number, sizeTicks: number): EditBuffer {
  if (spanOverlapsNote(buffer.working, startTick, startTick + sizeTicks)) {
    return buffer;
  }
  const next = { ...buffer, working: cloneModel(buffer.working) };
  const local = nextLocalId(next);
  next.nextLocalID = local.nextLocalID;
  next.working.notes.push({
    id: local.id,
    pitch,
    startBeats: startTick / GRID_PER_BEAT,
    lengthBeats: sizeTicks / GRID_PER_BEAT
  });
  validateModel(next.working);
  return next;
}

// setDuration：时值切换（size 1/2/4；3=附点八分、6=附点四分由 toggleDot 产生）。
export function setDuration(buffer: EditBuffer, kernelId: string, sizeTicks: number): EditBuffer {
  const note = buffer.working.notes.find((item) => item.id === kernelId);
  if (!note) {
    return buffer;
  }
  const startTick = beatsRoundedToTicks(note.startBeats);
  const next = { ...buffer, working: cloneModel(buffer.working) };
  const target = next.working.notes.find((item) => item.id === kernelId);
  if (!target) {
    return buffer;
  }
  next.working.notes = next.working.notes.filter((item) => item.id !== kernelId);
  clearSpan(next.working, startTick, startTick + sizeTicks);
  next.working.notes.push({ ...target, lengthBeats: sizeTicks / GRID_PER_BEAT });
  validateModel(next.working);
  return next;
}

// 附点开关表（DERIVATION_RULES 之上的编辑语义层）：2↔3、4↔6、8↔12（二分↔附点二分）；
// 1 无附点格（1.5 不在网格）、16 无附点格（附点全音符=24 tick 超出本卡）→ 原样返回。
const DOT_TOGGLE: Record<number, number> = { 2: 3, 3: 2, 4: 6, 6: 4, 8: 12, 12: 8 };

// dotToggleTargetTicks：附点切换的目标时值（553 面板越界预检用；编辑语义保持本文件单源）。
// 无附点格（十六分/全音符）返回 null。
export function dotToggleTargetTicks(lengthBeats: number): number | null {
  const currentTicks = beatsRoundedToTicks(lengthBeats);
  return DOT_TOGGLE[currentTicks] ?? null;
}

export function toggleDot(buffer: EditBuffer, kernelId: string): EditBuffer {
  const note = buffer.working.notes.find((item) => item.id === kernelId);
  if (!note) {
    return buffer;
  }
  const currentTicks = beatsRoundedToTicks(note.lengthBeats);
  const targetTicks = DOT_TOGGLE[currentTicks];
  if (!targetTicks) {
    return buffer;
  }
  return setDuration(buffer, kernelId, targetTicks);
}

// tieEstablish：延音建立——相邻（尾部=头部）同音高两音符合并为一个内核音符
// （推导层自然产生延音链）。不满足相邻/同音高 → 原样返回（fail-honest 无隐藏副作用）。
export function tieEstablish(buffer: EditBuffer, kernelIdA: string, kernelIdB: string): EditBuffer {
  const a = buffer.working.notes.find((item) => item.id === kernelIdA);
  const b = buffer.working.notes.find((item) => item.id === kernelIdB);
  if (!a || !b || a.pitch !== b.pitch) {
    return buffer;
  }
  const aEnd = beatsRoundedToTicks(a.startBeats + a.lengthBeats);
  const bStart = beatsRoundedToTicks(b.startBeats);
  const bEnd = beatsRoundedToTicks(b.startBeats + b.lengthBeats);
  const aStart = beatsRoundedToTicks(a.startBeats);
  if (aEnd !== bStart && bEnd !== aStart) {
    return buffer;
  }
  const [first, second] = aEnd === bStart ? [a, b] : [b, a];
  const next = { ...buffer, working: cloneModel(buffer.working) };
  next.working.notes = next.working.notes.filter((item) => item.id !== first.id && item.id !== second.id);
  next.working.notes.push({
    id: first.id,
    pitch: first.pitch,
    startBeats: first.startBeats,
    lengthBeats: first.lengthBeats + second.lengthBeats
  });
  validateModel(next.working);
  return next;
}

// tieRelease：延音解除——在指定 tick 处把一个内核音符拆成两个（推导层延音链消失）。
// atTick 必须严格在音符内部；否则原样返回。
export function tieRelease(buffer: EditBuffer, kernelId: string, atTick: number): EditBuffer {
  const note = buffer.working.notes.find((item) => item.id === kernelId);
  if (!note) {
    return buffer;
  }
  const startTick = beatsRoundedToTicks(note.startBeats);
  const endTick = beatsRoundedToTicks(note.startBeats + note.lengthBeats);
  if (atTick <= startTick || atTick >= endTick) {
    return buffer;
  }
  const next = { ...buffer, working: cloneModel(buffer.working) };
  next.working.notes = next.working.notes.filter((item) => item.id !== kernelId);
  next.working.notes.push({
    id: kernelId,
    pitch: note.pitch,
    startBeats: note.startBeats,
    lengthBeats: (atTick - startTick) / GRID_PER_BEAT
  });
  next.working.notes.push({
    id: `${kernelId}#split-${atTick}`,
    pitch: note.pitch,
    startBeats: atTick / GRID_PER_BEAT,
    lengthBeats: (endTick - atTick) / GRID_PER_BEAT
  });
  validateModel(next.working);
  return next;
}

// deleteNote：删除（空档由推导层自动落休止）。
export function deleteNote(buffer: EditBuffer, kernelId: string): EditBuffer {
  const next = { ...buffer, working: cloneModel(buffer.working) };
  next.working.notes = next.working.notes.filter((item) => item.id !== kernelId);
  validateModel(next.working);
  return next;
}

// dragNote：拖动（16 分网格步进）。561 裁定：拖动到与别的音重叠 → 不移动（原样
// 返回；判定=spanOverlapsNote 排除自身——与铅笔落音/光标写音同一函数）。paint
// 覆盖语义退出本函数。462：toPitch 可选——同时拖动音高与时间位（竖直拖=改音高）；
// 省略时行为与 374 完全一致（纯时间位移动）。
export function dragNote(buffer: EditBuffer, kernelId: string, toStartTick: number, toPitch?: number): EditBuffer {
  const note = buffer.working.notes.find((item) => item.id === kernelId);
  if (!note || toStartTick < 0) {
    return buffer;
  }
  const lengthTicks = beatsRoundedToTicks(note.lengthBeats);
  if (spanOverlapsNote(buffer.working, toStartTick, toStartTick + lengthTicks, kernelId)) {
    return buffer;
  }
  const next = { ...buffer, working: cloneModel(buffer.working) };
  const target = next.working.notes.find((item) => item.id === kernelId);
  if (!target) {
    return buffer;
  }
  next.working.notes = next.working.notes.filter((item) => item.id !== kernelId);
  const moved = { ...target, startBeats: toStartTick / GRID_PER_BEAT };
  if (toPitch !== undefined && Number.isInteger(toPitch) && toPitch >= 0 && toPitch <= 127) {
    moved.pitch = toPitch;
  }
  next.working.notes.push(moved);
  validateModel(next.working);
  return next;
}

// setPitch：音高改写（462：选中音符后改音高/竖直拖动的落位原语）。时间跨度不变
// → 不走 clearSpan（不触碰相邻音符时间）；越界/未知 id 原样返回（fail-honest）。
export function setPitch(buffer: EditBuffer, kernelId: string, pitch: number): EditBuffer {
  const note = buffer.working.notes.find((item) => item.id === kernelId);
  if (!note || !Number.isInteger(pitch) || pitch < 0 || pitch > 127) {
    return buffer;
  }
  const next = { ...buffer, working: cloneModel(buffer.working) };
  const target = next.working.notes.find((item) => item.id === kernelId);
  if (!target) {
    return buffer;
  }
  target.pitch = pitch;
  validateModel(next.working);
  return next;
}

// buildApplyPatch：显式 apply 的载荷（A5 保存=整段覆盖：单 replace_region）。
// notes 不带 id——内核 replace_region 自assign 新 id，回读后重绑（A2 映射稳定由
// 回读重建链保证，非 id 保号）。
export function buildApplyPatch(buffer: EditBuffer, clipLengthBeats: number): {
  op: "replace_region";
  region_start: number;
  region_length: number;
  time_unit: "beats";
  notes: Array<{ pitch: number; start: number; length: number }>;
} {
  const lengthTicks = beatsRoundedToTicks(clipLengthBeats);
  const notes = [...buffer.working.notes]
    .sort((a, b) => beatsRoundedToTicks(a.startBeats) - beatsRoundedToTicks(b.startBeats))
    .map((note) => ({
      pitch: note.pitch,
      start: note.startBeats,
      length: note.lengthBeats
    }));
  return {
    op: "replace_region",
    region_start: 0,
    region_length: lengthTicks / GRID_PER_BEAT,
    time_unit: "beats",
    notes
  };
}
