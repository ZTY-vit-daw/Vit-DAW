import type { AgentUIState, JsonRecord } from "../types";

export type ScoreTarget = {
  projectKey: string;
  trackID: string;
  clipID: string;
  trackName: string;
  clipName: string;
};

export type ScoreClip = {
  clipID: string;
  name: string;
  // 560：片段拍位置（ui/state 片段行 start_beats/length_beats；harness additive
  // 披露——内核行无拍键时不出现，不得用秒反推）。
  startBeats?: number;
  lengthBeats?: number;
};

export type ScoreTrack = {
  trackID: string;
  name: string;
  clips: ScoreClip[];
  otherClipCount: number;
  unknownClipCount: number;
};

export type ScoreCatalog = { projectKey: string; tracks: ScoreTrack[] };
export type ScoreSessionState = { dirty: boolean; busy: boolean; loaded: boolean };

function text(value: unknown): string {
  return typeof value === "string" || typeof value === "number" ? String(value).trim() : "";
}

// /agent/ui/state.project discloses project_path, not project_uuid. Never infer
// identity from the title or the last GUI selection (which can be stale).
export function scoreCatalog(state: AgentUIState): ScoreCatalog {
  const projectKey = text(state.project?.project_path).replace(/\\/g, "/");
  if (!projectKey) throw new Error("工程身份不可得，请重新打开工程后刷新轨道");
  const tracks: ScoreTrack[] = [];
  for (const row of state.tracks ?? []) {
    const trackID = text(row.track_id ?? row.id);
    if (!trackID) continue;
    const track: ScoreTrack = {
      trackID, name: text(row.name ?? row.track_name) || "未命名轨道",
      clips: [], otherClipCount: 0, unknownClipCount: 0
    };
    for (const clip of (Array.isArray(row.clips) ? row.clips : []) as JsonRecord[]) {
      const clipID = text(clip.clip_id ?? clip.id);
      if (!clipID) continue;
      const kind = text(clip.clip_type).toLowerCase();
      if (kind === "midi") {
        // 560：拍位置只在内核行带拍键时解析（数值才收；缺失=undefined → 不参与
        // 窗口匹配的「拍长包含」分支，也不得从秒反推）。
        const startBeats = typeof clip.start_beats === "number" ? clip.start_beats : undefined;
        const lengthBeats = typeof clip.length_beats === "number" ? clip.length_beats : undefined;
        track.clips.push({ clipID, name: text(clip.name) || "未命名片段", startBeats, lengthBeats });
      } else if (!kind) track.unknownClipCount++;
      else track.otherClipCount++;
    }
    tracks.push(track);
  }
  return { projectKey, tracks };
}

export function scoreTargetKey(target: ScoreTarget | null): string {
  return target ? JSON.stringify([target.projectKey, target.trackID, target.clipID]) : "";
}

export function targetInCatalog(catalog: ScoreCatalog | null, target: ScoreTarget | null): boolean {
  return !!catalog && !!target && catalog.projectKey === target.projectKey &&
    catalog.tracks.some((track) => track.trackID === target.trackID && track.clips.some((clip) => clip.clipID === target.clipID));
}

// 560：判定窗口选片段——起点落在 [w0, w1) 的 MIDI 片段。有 length_beats 用
// 「包含 w0」判断（start ≤ w0 < start+len），否则用「起点等于 w0」，容差 1e-6。
// 无拍披露（startBeats 缺失）的片段不参与匹配（fail-honest，不从秒反推）。
export function clipForWindow(track: ScoreTrack, w0: number, w1: number): ScoreClip | null {
  const tol = 1e-6;
  void w1;
  for (const clip of track.clips) {
    if (clip.startBeats === undefined) continue;
    if (clip.lengthBeats !== undefined) {
      if (clip.startBeats - tol <= w0 && w0 < clip.startBeats + clip.lengthBeats - tol) return clip;
    } else if (Math.abs(clip.startBeats - w0) <= tol) {
      return clip;
    }
  }
  return null;
}

export function targetFor(catalog: ScoreCatalog, track: ScoreTrack, clipID: string): ScoreTarget | null {
  const clip = track.clips.find((item) => item.clipID === clipID);
  return clip ? { projectKey: catalog.projectKey, trackID: track.trackID, clipID, trackName: track.name, clipName: clip.name } : null;
}

// 398：GUI 跟随落点与手动点击同一契约——clip 须属于当前轨且 MIDI（targetFor 守卫，
// clips 只含 MIDI）。GUI clip 提示合法则优先（用户在 Godot 真实选中）；否则单
// MIDI clip 自动装载、多 clip 等显式选择（397 语义不变）。
export function followTargetFor(catalog: ScoreCatalog, trackID: string, guiClipID: string): ScoreTarget | null {
  const track = catalog.tracks.find((item) => item.trackID === trackID);
  if (!track) return null;
  const hinted = guiClipID ? targetFor(catalog, track, guiClipID) : null;
  if (hinted) return hinted;
  return track.clips.length === 1 ? targetFor(catalog, track, track.clips[0].clipID) : null;
}
