# -*- coding: utf-8 -*-
"""482 LESSON-MATERIAL-FIX-1: independent audit of the three new MIDIs.

Zero shared code with build_lesson_fix_482.py: this file has its own
SMF parser and its own expectation tables, derived independently from

  * the card's page-17 reading of 我向党来唱支歌
    (5 5 5 5 | 5 5 6 5 | 2 2 2. 3 | 1 1 5̣, 1=F 2/4) with rhythms
    confirmed on the page image (four beamed 8ths / four 8ths /
    8th+8th+dotted-8th+16th / 8th+8th+quarter);
  * the page-18 image of 哆来咪 (1=C 2/4, three 4-bar ascending
    phrases: 5. 1 | 2 3 4 5 | 6 - | 6 - | 6. 2 | 3 #4 5 6 | 7 - | 7 -
    | 7. 3 | #4 #5 6 7 | i - | i -);
  * the page-17 lower half 烈士墓前 (1=C 2/4, 4 bars, octave dots and
    underlines page-verified).

Checks per card acceptance:
  v2 fixtures: (pitch, duration) sequence identical to v1 note-for-note;
  occupied bar counts 4 and 12; no empty bar; no same-tick same-pitch
  collision (and no same-pitch overlap); timesig/BPM/PPQ identical to
  v1; in-bar layout is the gapless page rhythm; total span integral.
  烈士墓前: readback identical to the page reading note-by-note, 4 bars
  of 2/4, total 8.0 beats, rests at the page's rest slots.

Writes a JSON verdict to coord/runs/LESSON-MATERIAL-FIX-1/verification_482.json
and exits 0 only if every check passes.
"""

from __future__ import annotations

import json
import os
import struct
import sys

PPQ_EXPECT = 480
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
MIDI_DIR = os.path.join(ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi")
RUNS = os.path.join(ROOT, "coord", "runs", "LESSON-MATERIAL-FIX-1")

V1_REPEAT = os.path.join(MIDI_DIR, "pitch-repeat_annotated-phrase_F_96bpm.mid")
V2_REPEAT = os.path.join(MIDI_DIR, "pitch-repeat_annotated-phrase_F_96bpm_v2.mid")
V1_STEPUP = os.path.join(MIDI_DIR, "pitch-step-up_textbook-excerpt_C_96bpm.mid")
V2_STEPUP = os.path.join(MIDI_DIR, "pitch-step-up_textbook-excerpt_C_96bpm_v2.mid")
LIESHI = os.path.join(MIDI_DIR, "pitch-repeat_lieshimuqian_C_80bpm.mid")

# --- page-derived expectation tables (1=F: 5=72 6=74 2=67 3=69 1=65, 5̣=60) ---
PAGE_REPEAT_BARS = [
    # bar 1: 5 5 5 5  (four beamed eighths on the page)
    [(72, 0.5), (72, 0.5), (72, 0.5), (72, 0.5)],
    # bar 2: 5 5 6 5
    [(72, 0.5), (72, 0.5), (74, 0.5), (72, 0.5)],
    # bar 3: 2 2 2. 3  (8th, 8th, dotted-8th, 16th)
    [(67, 0.5), (67, 0.5), (67, 0.75), (69, 0.25)],
    # bar 4: 1 1 5̣  (8th, 8th, quarter)
    [(65, 0.5), (65, 0.5), (60, 1.0)],
]
# 1=C: 5.=55 1=60 2=62 3=64 4=65 5=67 6=69 #4=66 7=71 #5=68 7̣=59 i=72
PAGE_STEPUP_BARS = [
    [(55, 1.5), (60, 0.5)],
    [(62, 0.5), (64, 0.5), (65, 0.5), (67, 0.5)],
    [(69, 2.0)],
    [(69, 2.0)],
    [(57, 1.5), (62, 0.5)],
    [(64, 0.5), (66, 0.5), (67, 0.5), (69, 0.5)],
    [(71, 2.0)],
    [(71, 2.0)],
    [(59, 1.5), (64, 0.5)],
    [(66, 0.5), (68, 0.5), (69, 0.5), (71, 0.5)],
    [(72, 2.0)],
    [(72, 2.0)],
]
# 烈士墓前 page reading: (onset_beat, midi_pitch, duration_beats)
PAGE_LIESHI_NOTES = [
    (0.0, 67, 0.75), (0.75, 67, 0.25), (1.0, 67, 0.5),
    (2.0, 69, 0.75), (2.75, 69, 0.25), (3.0, 69, 0.5),
    (4.0, 72, 0.75), (4.75, 72, 0.25), (5.0, 72, 0.5), (5.5, 69, 0.5),
    (6.0, 76, 0.5), (6.5, 72, 0.5), (7.0, 74, 0.5),
]
PAGE_LIESHI_REST_SLOTS = [(1.5, 2.0), (3.5, 4.0), (7.5, 8.0)]  # 0 = 8th rests


def read_smf(path: str) -> dict:
    """Self-contained SMF reader: notes, ts, tempo, ppq, eot (running status)."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise ValueError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    tempo_us = None
    timesig = None
    eot = None
    for _ in range(ntrk):
        if data[pos:pos + 4] != b"MTrk":
            raise ValueError("chunk mismatch in %s" % path)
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
                byte = chunk[idx]
                idx += 1
                span = (span << 7) | (byte & 0x7F)
                if not byte & 0x80:
                    break
            tick += span
            status = chunk[idx]
            if status & 0x80:
                run = status
                idx += 1
            elif run is None:
                raise ValueError("running status without status in %s" % path)
            else:
                status = run
            if status == 0xFF:
                mtype, mlen = chunk[idx], chunk[idx + 1]
                payload = chunk[idx + 2:idx + 2 + mlen]
                idx += 2 + mlen
                if mtype == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mtype == 0x58:
                    timesig = (payload[0], 2 ** payload[1])
                elif mtype == 0x2F:
                    eot = tick
            elif status & 0xF0 in (0x90, 0x80):
                note, vel = chunk[idx], chunk[idx + 1]
                idx += 2
                key = (status & 0x0F, note)
                if status & 0xF0 == 0x90 and vel > 0:
                    pending.setdefault(key, []).append(tick)
                else:
                    starts = pending.get(key)
                    if not starts:
                        raise ValueError("orphan note-off in %s" % path)
                    notes.append((starts.pop(0), note, tick))
            elif status & 0xF0 in (0xA0, 0xB0, 0xD0, 0xE0):
                idx += 2
            elif status & 0xF0 == 0xC0:
                idx += 1
            elif status in (0xF0, 0xF7):
                idx += 1 + chunk[idx]
            else:
                raise ValueError("status 0x%02x unhandled in %s" % (status, path))
    notes.sort(key=lambda n: (n[0], n[2], n[1]))
    return dict(format=fmt, ppq=div, tempo_us=tempo_us, timesig=timesig,
                eot=eot, notes=notes)


class Audit:
    def __init__(self):
        self.checks = []
        self.ok = True

    def check(self, cid, passed, detail):
        self.checks.append(dict(id=cid, result="PASS" if passed else "FAIL", detail=detail))
        if not passed:
            self.ok = False
        return passed


def beats(span, ppq):
    return [round(v / ppq, 6) for v in span]


def audit_fixture(a: Audit, tag, v1_path, v2_path, page_bars, expect_bars):
    v1 = read_smf(v1_path)
    v2 = read_smf(v2_path)
    bpm1 = round(60_000_000 / v1["tempo_us"], 1)
    bpm2 = round(60_000_000 / v2["tempo_us"], 1)

    # 1. metadata parity with v1
    a.check("%s.meta_parity" % tag,
            (v2["ppq"], v2["timesig"], bpm2, v2["format"]) ==
            (v1["ppq"], v1["timesig"], bpm1, v1["format"]),
            "v2 ppq=%r ts=%r bpm=%r fmt=%r vs v1 ppq=%r ts=%r bpm=%r fmt=%r"
            % (v2["ppq"], v2["timesig"], bpm2, v2["format"],
               v1["ppq"], v1["timesig"], bpm1, v1["format"]))

    # 2. (pitch, duration) sequence preserved note-for-note
    seq1 = [(p, round((e - s) / v1["ppq"], 6)) for s, p, e in v1["notes"]]
    seq2 = [(p, round((e - s) / v2["ppq"], 6)) for s, p, e in v2["notes"]]
    a.check("%s.pitch_dur_sequence" % tag, seq1 == seq2,
            "v1 %d notes vs v2 %d notes, sequences %s"
            % (len(seq1), len(seq2), "identical" if seq1 == seq2 else "DIFFER"))

    # 3. occupied bars / no empty bar / integral span
    ts = v2["timesig"]
    bar_beats = ts[0] * 4.0 / ts[1]
    bar_ticks = int(round(v2["ppq"] * bar_beats))
    n_bars = int(round(v2["eot"] / bar_ticks))
    occupied = set()
    for s, _p, e in v2["notes"]:
        for b in range(s // bar_ticks, max(s // bar_ticks, (e - 1) // bar_ticks) + 1):
            occupied.add(b)
    a.check("%s.occupied_bars" % tag, len(occupied) == expect_bars == n_bars,
            "occupied=%d expect=%d eot_bars=%d" % (len(occupied), expect_bars, n_bars))
    a.check("%s.no_empty_bar" % tag,
            occupied == set(range(n_bars)) and v2["eot"] == n_bars * bar_ticks,
            "bins=%s eot=%d expected_eot=%d"
            % (sorted(occupied), v2["eot"], n_bars * bar_ticks))

    # 4. per-bar content matches the page reading, laid gapless from bar start
    per_bar = [[] for _ in range(n_bars)]
    for s, p, e in v2["notes"]:
        per_bar[s // bar_ticks].append((p, round((e - s) / v2["ppq"], 6)))
    a.check("%s.page_content_per_bar" % tag, per_bar == page_bars,
            "v2 bars=%r" % (per_bar,))
    gapless = True
    for b in range(n_bars):
        bar_notes = [n for n in v2["notes"] if n[0] // bar_ticks == b]
        if not bar_notes:
            continue  # empty-bar case is separately asserted by check 3
        if bar_notes[0][0] != b * bar_ticks:
            gapless = False
        for k in range(len(bar_notes) - 1):
            if bar_notes[k + 1][0] != bar_notes[k][2]:
                gapless = False
    bar_starts_ok = all(any(n[0] == b * bar_ticks for n in v2["notes"]) for b in range(n_bars))
    a.check("%s.gapless_from_bar_start" % tag, gapless and bar_starts_ok,
            "each bar starts at its boundary and chains back-to-back: %s/%s"
            % (gapless, bar_starts_ok))

    # 5. collisions and overlaps
    coll = [(s, p) for k, (s, p, _e) in enumerate(v2["notes"])
            if any(s2 == s and p2 == p and j != k for j, (s2, p2, _e2) in enumerate(v2["notes"]))]
    a.check("%s.no_same_tick_same_pitch" % tag, not coll, "collisions=%r" % (coll[:5],))
    overlap = []
    by_pitch = {}
    for s, p, e in v2["notes"]:
        by_pitch.setdefault(p, []).append((s, e))
    for p, spans in by_pitch.items():
        spans.sort()
        for (s1, e1), (s2, _e2) in zip(spans, spans[1:]):
            if s2 < e1:
                overlap.append((p, s1, e1, s2))
    a.check("%s.no_same_pitch_overlap" % tag, not overlap, "overlaps=%r" % (overlap[:5],))

    # 6. sixteenth grid + integral total
    grid = v2["ppq"] // 4
    off = [s for s, _p, _e in v2["notes"] if s % grid]
    a.check("%s.sixteenth_grid" % tag, not off, "off-grid onsets=%r" % (off[:5],))
    total = max(e for _s, _p, e in v2["notes"])
    a.check("%s.integral_total" % tag, total == n_bars * bar_ticks,
            "last_end=%d eot=%d" % (total, v2["eot"]))


def audit_lieshi(a: Audit):
    m = read_smf(LIESHI)
    bpm = round(60_000_000 / m["tempo_us"], 1) if m["tempo_us"] else None
    a.check("lieshi.meta",
            (m["format"], m["ppq"], m["timesig"], bpm) == (0, PPQ_EXPECT, (2, 4), 80.0),
            "fmt=%r ppq=%r ts=%r bpm=%r" % (m["format"], m["ppq"], m["timesig"], bpm))
    got = [(round(s / m["ppq"], 6), p, round((e - s) / m["ppq"], 6)) for s, p, e in m["notes"]]
    a.check("lieshi.note_by_note_vs_page", got == PAGE_LIESHI_NOTES,
            "readback=%r" % (got,))
    total_span = m["eot"] / m["ppq"]
    last_end = max(e for _s, _p, e in m["notes"]) / m["ppq"]
    a.check("lieshi.four_bars_2_4_total_8",
            abs(total_span - 8.0) < 1e-9 and abs(last_end - 7.5) < 1e-9,
            "total_span=%.3f beats (expect 8.0 = 4x2/4), last_note_end=%.3f "
            "(expect 7.5; page bar 4 ends with an 8th rest)"
            % (total_span, last_end))
    coll = [(s, p) for k, (s, p, _e) in enumerate(m["notes"])
            if any(s2 == s and p2 == p and j != k for j, (s2, p2, _e2) in enumerate(m["notes"]))]
    a.check("lieshi.no_same_tick_same_pitch", not coll, "collisions=%r" % (coll[:5],))
    grid = m["ppq"] // 4
    off = [s for s, _p, _e in m["notes"] if s % grid]
    a.check("lieshi.sixteenth_grid", not off, "off-grid=%r" % (off[:5],))
    occupied = []
    for lo, hi in PAGE_LIESHI_REST_SLOTS:
        hit = [n for n in m["notes"] if n[0] < hi * m["ppq"] and n[2] > lo * m["ppq"]]
        occupied.append(bool(hit))
    a.check("lieshi.rest_slots_empty", not any(occupied),
            "notes inside rest slots=%r" % (occupied,))


def main() -> int:
    a = Audit()
    audit_fixture(a, "repeat_v2", V1_REPEAT, V2_REPEAT, PAGE_REPEAT_BARS, 4)
    audit_fixture(a, "stepup_v2", V1_STEPUP, V2_STEPUP, PAGE_STEPUP_BARS, 12)
    audit_lieshi(a)
    report = dict(
        schema="vit.lesson_fix_482.verification.v0",
        files=[os.path.basename(p) for p in (V2_REPEAT, V2_STEPUP, LIESHI)],
        checks=a.checks,
        result="PASS" if a.ok else "FAIL",
    )
    os.makedirs(RUNS, exist_ok=True)
    with open(os.path.join(RUNS, "verification_482.json"), "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    for c in a.checks:
        print("[%s] %s -- %s" % (c["result"], c["id"], c["detail"]))
    print("VERIFY:", report["result"])
    return 0 if a.ok else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:  # noqa: BLE001 -- audit reports parse defects as failures
        print("VERIFY: FAIL (exception) -- %r" % exc)
        sys.exit(1)
