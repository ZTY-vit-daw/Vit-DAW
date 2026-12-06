# -*- coding: utf-8 -*-
"""482 LESSON-MATERIAL-FIX-1: read-only structural lint over every catalog
MIDI (goal 3; R3 revision).  Checks per card:

  (a) same-tick same-pitch collisions (two notes, same pitch, same onset);
  (b) same-pitch notes overlapping in time (next onset < previous end);
  (c) occupied-bar count vs the bar count stated in the catalog excerpt
      (explicit expectation table below, each row quoting its basis;
      weak-beat 弱起 counting口径 stated per row);
  (d) total span integral over the meter map -- the file's own FF58 events
      build the bar-boundary map (mid-piece meter changes supported); a
      span shorter than the mapped bars is reported as a shortfall, with
      supervisor-ruled "accepted" annotations applied from RULINGS below;
  (e) note onsets fall on the sixteenth grid (tick % ppq/4 == 0).

Report-only: nothing is modified.  Writes a JSON verdict to
coord/runs/LESSON-MATERIAL-FIX-1/lint_482_r3.json and prints a per-entry
summary.  Exit 0 when every referenced file parsed (findings are data,
not failures); exit 1 if a file is missing or unparseable.

R3 changes vs the R1 revision: meter-map bar accounting; supervisor
rulings of 2026-11-24 applied as fact annotations (trailing-rest shortfalls
accepted, triplet off-grid accepted); expectation/defect tables updated for
the R3 remakes and the two new v2 entries.

Shares no code with the build/verify scripts.
"""

from __future__ import annotations

import json
import os
import struct
import sys

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
CATALOG = os.path.join(ROOT, "coord", "lesson-designs", "music-creation-unit2",
                       "assets", "catalog.yaml")
BASE = os.path.dirname(os.path.dirname(CATALOG))  # music-creation-unit2/
RUNS = os.path.join(ROOT, "coord", "runs", "LESSON-MATERIAL-FIX-1")

# (c) expectation table.  expected: occupied-bar count; pickup=True marks the
# 弱起 excerpts.  口径 A: pickup notes occupy their own (short) opening bar,
# "N 小节" counts the full bars after it -> occupied N+1 passes; 口径 B: the
# pickup is folded into bar 1 -> occupied N passes.  Raw bins are always
# reported so the supervisor can adjudicate.
EXPECT = {
    "pitch-repeat": (4, False, "excerpt「第 1-4 小节」（原页 2/4、3/4 混合）"),
    "pitch-repeat-v2": (4, False, "P17 页面读数（2/4、3/4 混合，第 2 小节 3/4）4 小节"),
    "pitch-repeat-lieshimuqian": (4, False, "excerpt「首句 4 小节」（卡面 482 目标 2）"),
    "pitch-step-up": (12, False, "excerpt「三段递进句共 12 小节」"),
    "pitch-step-up-v2": (12, False, "P18 页面读数 12 小节（三处延音线合并）"),
    "pitch-step-down": (4, False, "excerpt「图面所示 4 小节」"),
    "pitch-small-leap": (4, False, "excerpt「图面所示 4 小节」"),
    "pitch-large-leap": (4, True, "excerpt「弱起+4 小节」；口径 A/B 见上"),
    "rhythm-even": (4, False, "excerpt「第 1-4 小节」（第 5 小节三连音未选入）"),
    "rhythm-long-short": (4, False, "excerpt「图面全 4 小节」"),
    "rhythm-long-short-v2": (4, False, "P21 页面读数 4 小节（第 2 小节延音线合并）"),
    "rhythm-short-long": (4, False, "excerpt「图面全 4 小节」"),
    "rhythm-syncopation": (4, False, "excerpt「图面全 4 小节」（跨小节弧线未合并）"),
    "contour-free": (4, False, "excerpt「图面 4 小节」"),
    "contour-flat": (8, False, "excerpt「图面 8 小节」"),
    "contour-flat-v2": (8, False, "P22 页面读数 8 小节（第 5/6 小节第三音四分）"),
    "contour-smooth": (4, True, "excerpt「弱起 2 个十六分 + 图面 4 小节」；口径 A/B 见上"),
    "contour-wave": (4, True, "excerpt「弱起 0 3 + 图面第一行 4 小节」；口径 A/B 见上"),
    "analysis-huainian": (4, False, "excerpt「图面 4 小节」"),
    "analysis-xiaocao": (8, False, "excerpt「图面第一行 8 小节」"),
    "develop-prototype": (2, False, "excerpt「原页两小节全段」"),
    "develop-ornament": (2, False, "excerpt「图面 2 小节」"),
    "develop-rhythm": (2, False, "excerpt「图面 2 小节」"),
    "develop-augment-meter": (7, False, "excerpt「图面 7 小节」"),
    "develop-shift-rhythm": (4, False, "excerpt「图面 4 小节」"),
    "reference-sanshilipu-melody": (8, False, "excerpt「前两句 8 小节」（v1，已知缺陷）"),
    "reference-sanshilipu-melody-v2": (8, False, "excerpt「前两句 8 小节」"),
    "reference-sanshilipu-rhythm": (8, False, "excerpt「前两句8小节」"),
}

KNOWN_DEFECTS = {
    "pitch-repeat": "482 已裁定缺陷（空小节；第 1 小节同刻叠音；拍号误标纯 2/4 且第 2 小节后两音应 "
                    "为四分；R3 由 pitch-repeat-v2 按原页重制取代）",
    "pitch-step-up": "482 已裁定缺陷（空小节；三处延音线 6-6/7-7/i-i 未合并；R3 由 "
                     "pitch-step-up-v2 按原页重制取代）",
    "reference-sanshilipu-melody": "SEED-MIDI-FIX-1 已裁定缺陷（bar3 错位+bar4 碰撞），由 v2 取代",
    "contour-flat": "482 R3 已裁定缺陷（x. x x 0 小节第三个八分被排到下一小节起点造成同刻叠音；"
                    "第 5/6 小节第三个音被写成八分并多排一个休止位、十六分音高写成 74；"
                    "由 contour-flat-v2 取代）",
    "rhythm-long-short": "482 R3 已裁定缺陷（第 2 小节二分与后第一个八分之间延音线未合并；"
                         "由 rhythm-long-short-v2 取代）",
}

# supervisor rulings of 2026-11-24 (fact annotations, not fixes)
RULING_NOTES = {
    "contour-smooth": "(d) EOT 短 1.0 拍＝末尾休止未编码（接受，2026-11-24 主管裁定）",
    "analysis-xiaocao": "(d) EOT 短 0.5 拍＝末尾休止未编码（接受，2026-11-24 主管裁定）",
    "pitch-large-leap": "(d) 17.0 拍＝弱起 1 拍 + 4×4，口径闭合；(e) 8 个非网格起点＝三连音"
                        "组内音（接受，2026-11-24 主管裁定）",
    "contour-wave": "(d) 17.0 拍＝弱起 1 拍（0 3）+ 4×4，口径闭合",
}


def read_smf(path: str) -> dict:
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise ValueError("bad SMF header")
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    meters = []
    tempo_us = None
    eot = None
    for _ in range(ntrk):
        if data[pos:pos + 4] != b"MTrk":
            raise ValueError("chunk mismatch")
        tlen = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        chunk = data[pos + 8:pos + 8 + tlen]
        pos += 8 + tlen
        idx = 0
        tick = 0
        pending = {}
        run = None
        while idx < len(chunk):
            span = 0
            while True:
                b = chunk[idx]
                idx += 1
                span = (span << 7) | (b & 0x7F)
                if not b & 0x80:
                    break
            tick += span
            status = chunk[idx]
            if status & 0x80:
                run = status
                idx += 1
            elif run is not None:
                status = run
            else:
                raise ValueError("running status without prior status")
            if status == 0xFF:
                mtype, mlen = chunk[idx], chunk[idx + 1]
                payload = chunk[idx + 2:idx + 2 + mlen]
                idx += 2 + mlen
                if mtype == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mtype == 0x58:
                    meters.append((tick, (payload[0], 2 ** payload[1])))
                elif mtype == 0x2F:
                    eot = tick
            elif status & 0xF0 in (0x90, 0x80):
                note, vel = chunk[idx], chunk[idx + 1]
                idx += 2
                if status & 0xF0 == 0x90 and vel > 0:
                    pending.setdefault(note, []).append(tick)
                else:
                    starts = pending.get(note)
                    if not starts:
                        raise ValueError("orphan note-off (pitch %d)" % note)
                    notes.append((starts.pop(0), note, tick))
            elif status & 0xF0 in (0xA0, 0xB0, 0xD0, 0xE0):
                idx += 2
            elif status & 0xF0 == 0xC0:
                idx += 1
            elif status in (0xF0, 0xF7):
                idx += 1 + chunk[idx]
            else:
                raise ValueError("status 0x%02x unhandled" % status)
    notes.sort(key=lambda n: (n[0], n[2], n[1]))
    return dict(format=fmt, ppq=div, tempo_us=tempo_us, meters=meters,
                eot=eot, notes=notes)


def build_bar_map(meters, span_ticks, ppq):
    """Segments from FF58 events -> [(start, end, bar_ticks, n_bars)];
    total bar count and mapped span over the whole map."""
    if not meters or meters[0][0] != 0:
        meters = [(0, meters[0][1])] if meters else [(0, (4, 4))]
    segs = []
    for i, (t, (n, _d)) in enumerate(meters):
        nxt = meters[i + 1][0] if i + 1 < len(meters) else max(span_ticks, t + 1)
        bar_ticks = int(round(ppq * n * 4 / _d))
        if nxt <= t:
            nxt = t + bar_ticks
        n_bars = max(1, -(-(nxt - t) // bar_ticks))  # ceil
        segs.append(dict(start=t, end=nxt, bar_ticks=bar_ticks, n_bars=n_bars))
    return segs


def bar_index(tick, segs):
    off = 0
    for k, seg in enumerate(segs):
        if tick < seg["end"] or k == len(segs) - 1:
            return off + int((tick - seg["start"]) // seg["bar_ticks"])
        off += seg["n_bars"]
    return off


def lint_entry(item_id, path):
    m = read_smf(path)
    notes = m["notes"]
    ppq = m["ppq"]
    meters = sorted(m["meters"], key=lambda e: e[0])
    last_end = max((e for _s, _p, e in notes), default=0)
    span = max(m["eot"] or 0, last_end)
    segs = build_bar_map(meters, span, ppq)

    # (a) same-tick same-pitch
    seen = {}
    for s, p, _e in notes:
        seen[(s, p)] = seen.get((s, p), 0) + 1
    collisions = sorted(t for t, c in seen.items() if c > 1)

    # (b) same-pitch overlap
    by_pitch = {}
    for s, p, e in notes:
        by_pitch.setdefault(p, []).append((s, e))
    overlaps = []
    for p, spans in sorted(by_pitch.items()):
        spans.sort()
        for (s1, e1), (s2, _e2) in zip(spans, spans[1:]):
            if s2 < e1:
                overlaps.append(dict(pitch=p, prev=(s1, e1), next=(s2, _e2)))

    # (c) occupied bars via meter map
    occupied = set(bar_index(s, segs) for s, _p, _e in notes)
    for s, _p, e in notes:
        b = bar_index(s, segs)
        while b <= bar_index(max(e - 1, s), segs):
            occupied.add(b)
            b += 1
    occupied_sorted = sorted(occupied)

    # (d) span vs meter map
    total_bars = sum(seg["n_bars"] for seg in segs)
    mapped_span = sum(seg["n_bars"] * seg["bar_ticks"] for seg in segs)
    d_integral = mapped_span == span
    eot_beats = (m["eot"] or 0) / ppq
    last_end_beats = last_end / ppq

    # (e) sixteenth grid
    grid = ppq / 4.0
    off_grid = [s for s, _p, _e in notes if s % grid]

    entry = EXPECT.get(item_id)
    if entry is None:
        expected, pickup, basis, c_verdict = None, False, "（无期望表条目）", "待裁定"
    else:
        expected, pickup, basis = entry
        if pickup:
            if len(occupied_sorted) == expected + 1 and occupied_sorted[0] == 0:
                c_verdict = "PASS(口径A: 弱起独占第0箱)"
            elif len(occupied_sorted) == expected:
                c_verdict = "PASS(口径B: 弱起并入第1小节)"
            else:
                c_verdict = "待裁定"
        else:
            c_verdict = "PASS" if len(occupied_sorted) == expected else "MISMATCH"

    return dict(
        id=item_id,
        file=os.path.relpath(path, ROOT).replace("\\", "/"),
        format=m["format"], ppq=ppq,
        meters=["%d/%d@%d" % (mm[1][0], mm[1][1], mm[0]) for mm in meters],
        bpm=round(60_000_000 / m["tempo_us"], 1) if m["tempo_us"] else None,
        n_notes=len(notes),
        a_collision_groups=[dict(tick=t, pitch=p, count=seen[(t, p)]) for t, p in collisions],
        a_hit=bool(collisions),
        b_overlap_pairs=overlaps[:8],
        b_overlap_count=len(overlaps),
        b_hit=bool(overlaps),
        c_expected_bars=expected, c_pickup=pickup, c_basis=basis,
        c_occupied_bins=occupied_sorted,
        c_first_onset_beat=round(notes[0][0] / ppq, 4) if notes else None,
        c_verdict=c_verdict,
        c_known_defect=KNOWN_DEFECTS.get(item_id),
        d_span_beats=round(span / ppq, 4),
        d_total_bars=total_bars,
        d_mapped_span_beats=round(mapped_span / ppq, 4),
        d_integral=d_integral,
        d_ruling_note=RULING_NOTES.get(item_id),
        d_last_note_end_beats=round(last_end_beats, 4),
        e_off_grid_onsets=[round(t / ppq, 4) for t in off_grid[:10]],
        e_off_grid_count=len(off_grid),
    )


def main() -> int:
    doc = yaml.safe_load(open(CATALOG, encoding="utf-8"))
    results = []
    parse_errors = []
    for item in doc["items"]:
        rel = item["file"]
        path = os.path.join(BASE, rel)
        try:
            results.append(lint_entry(item["id"], path))
        except Exception as exc:  # noqa: BLE001 -- report and continue
            parse_errors.append(dict(id=item["id"], file=rel, error=repr(exc)))
    summary = dict(
        schema="vit.lesson_fix_482_r3.lint.v0",
        entries_total=len(doc["items"]),
        entries_linted=len(results),
        parse_errors=parse_errors,
        a_hits=[r["id"] for r in results if r["a_hit"]],
        b_hits=[r["id"] for r in results if r["b_hit"]],
        c_nonpass=[dict(id=r["id"], verdict=r["c_verdict"],
                        occupied=r["c_occupied_bins"], expected=r["c_expected_bars"])
                   for r in results if not r["c_verdict"].startswith("PASS")],
        d_nonintegral=[dict(id=r["id"], span=r["d_span_beats"], bars=r["d_total_bars"],
                            note=r["d_ruling_note"])
                       for r in results if not r["d_integral"]],
        e_hits=[dict(id=r["id"], off=r["e_off_grid_count"], note=r["d_ruling_note"])
                for r in results if r["e_off_grid_count"]],
    )
    os.makedirs(RUNS, exist_ok=True)
    out = os.path.join(RUNS, "lint_482_r3.json")
    with open(out, "w", encoding="utf-8") as f:
        json.dump(dict(summary=summary, entries=results), f, ensure_ascii=False, indent=2)
    print("a:", json.dumps(summary["a_hits"], ensure_ascii=False),
          "| b:", json.dumps(summary["b_hits"], ensure_ascii=False),
          "| c_nonpass:", json.dumps(summary["c_nonpass"], ensure_ascii=False))
    for r in results:
        print("%-30s meters=%-16s notes=%2d bars(exp=%s)=%s %s | a=%s b=%s d=%s(eot=%.2f/%d bars) e=%d%s%s"
              % (r["id"], ",".join(r["meters"]), r["n_notes"], r["c_expected_bars"],
                 r["c_occupied_bins"], r["c_verdict"], r["a_hit"], r["b_hit"],
                 r["d_integral"], r["d_span_beats"], r["d_total_bars"],
                 r["e_off_grid_count"],
                 " [KNOWN]" if r["c_known_defect"] else "",
                 " [裁定:%s]" % r["d_ruling_note"] if r["d_ruling_note"] else ""))
    for err in parse_errors:
        print("PARSE ERROR:", err)
    print("WROTE", os.path.relpath(out, ROOT).replace("\\", "/"))
    return 1 if parse_errors else 0


if __name__ == "__main__":
    sys.exit(main())
