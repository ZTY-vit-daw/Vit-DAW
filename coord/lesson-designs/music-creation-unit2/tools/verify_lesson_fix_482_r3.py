# -*- coding: utf-8 -*-
"""482 LESSON-MATERIAL-FIX-1 R3: independent audit of the four (re)built
fixtures against the SUPERVISOR-RULED PAGE READINGS (2026-11-24 R3 ruling),
which the R2 stop report verified against the source page images.

Zero shared code with build_lesson_fix_482_r3.py: own SMF parser (incl.
meter-event and channel capture), own expectation tables.

Checks (each PASS line states what it means):
  A pitch-repeat v2 : note-by-note == P17 reading; FF58 events
       (0,2/4)(960,3/4)(2400,2/4); pitch sequence == v1's (content kept);
       duration diff vs v1 confined to notes 7/8 (0.5 -> 1.0, bar 2);
       9 beats, 4 occupied bars, no empty bar; no same-tick same-pitch;
       no same-pitch overlap; sixteenth grid; BPM/PPQ/format == v1.
  B pitch-step-up v2: note-by-note == P18 reading; ALSO equal to v1 after
       exactly three named transforms (drop empty bars, merge contiguous
       same-pitch tie pairs, 610 ruled phrase-start octave corrections:
       bars 1/5/9 start notes 55/57/59 -> 67/69/71); 21 notes, 24 beats;
       structure/metadata clean.
  C rhythm-long-short v2: bars 1/3/4 byte-note-identical to v1 (onset,
       pitch, duration); bar 2 == P21 reading (half tied into first eighth
       = 2.5 + three eighths); EOT/channel/BPM/PPQ == v1.  (589
       LESSON-RHYTHM-AUDIO-1 normalized the rhythm examples' pitches
       37 -> 60 placeholder C4; the expected table carries the later ruling.)
  D contour-flat v2 : note-by-note == P22 reading (bars 5/6 third note =
       quarter, no rest); 24 notes, 16 beats; v1 defect evidence asserted
       (same-tick 74 collisions at ticks 960/1920; wrong-pitch 74 sixteenth
       at tick 4200) so the catalog defect_note is grounded; structure clean.
  lieshimuqian      : unchanged from R1; re-asserted for one complete R3
       verdict JSON.

Writes coord/runs/LESSON-MATERIAL-FIX-1/verification_482_r3.json; exits 0
only if every check passes.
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
V1_RLS = os.path.join(MIDI_DIR, "rhythm-long-short_4bars_GM37_80bpm.mid")
V2_RLS = os.path.join(MIDI_DIR, "rhythm-long-short_4bars_GM37_80bpm_v2.mid")
V1_FLAT = os.path.join(MIDI_DIR, "contour-flat_chengsheng-first8_Bb_120bpm.mid")
V2_FLAT = os.path.join(MIDI_DIR, "contour-flat_chengsheng-first8_Bb_120bpm_v2.mid")
LIESHI = os.path.join(MIDI_DIR, "pitch-repeat_lieshimuqian_C_80bpm.mid")

# --- ruled page readings (identical to build_lesson_fix_482_r3 tables,
#     restated here independently) ---
PAGE_A = [
    (0.0, 72, 0.5), (0.5, 72, 0.5), (1.0, 72, 0.5), (1.5, 72, 0.5),
    (2.0, 72, 0.5), (2.5, 72, 0.5), (3.0, 74, 1.0), (4.0, 72, 1.0),
    (5.0, 67, 0.5), (5.5, 67, 0.5), (6.0, 67, 0.75), (6.75, 69, 0.25),
    (7.0, 65, 0.5), (7.5, 65, 0.5), (8.0, 60, 1.0),
]
PAGE_A_METER = [(0, (2, 4)), (960, (3, 4)), (2400, (2, 4))]
A_DUR_DIFF_ALLOWED_IDX = {6, 7}  # bar-2 notes 3/4: v1 0.5 -> page 1.0

PAGE_B = [
    (0.0, 67, 1.5), (1.5, 60, 0.5),
    (2.0, 62, 0.5), (2.5, 64, 0.5), (3.0, 65, 0.5), (3.5, 67, 0.5),
    (4.0, 69, 4.0),
    (8.0, 69, 1.5), (9.5, 62, 0.5),
    (10.0, 64, 0.5), (10.5, 66, 0.5), (11.0, 67, 0.5), (11.5, 69, 0.5),
    (12.0, 71, 4.0),
    (16.0, 71, 1.5), (17.5, 64, 0.5),
    (18.0, 66, 0.5), (18.5, 68, 0.5), (19.0, 69, 0.5), (19.5, 71, 0.5),
    (20.0, 72, 4.0),
]

# 610 LESSON-DOREMI-FIRST-NOTE-OCTAVE-1（用户 2026-12-04 裁定）：P18 三句首音
# 5/6/7 均无低音点 -> G4/A4/B4。v1 仍是历史工件（55/57/59），故 v1->v2 的
# 「命名变换」多一条：三处首音按起始 tick 精确改八度（其余 18 音不变）。
B_PITCH_CORRECTIONS = {0: 67, 8 * 480: 69, 16 * 480: 71}

# 589 LESSON-RHYTHM-AUDIO-1 裁定：节奏例音高 GM37 -> 同音占位 C4（60）。
# （本表是 482 R3 的历史期望；C 段随 589 的后续裁定同步到 60。）
PAGE_C_BAR2 = [(4.0, 60, 2.5), (6.5, 60, 0.5), (7.0, 60, 0.5), (7.5, 60, 0.5)]

PAGE_D = [
    (0.0, 74, 0.75), (0.75, 74, 0.25), (1.0, 74, 0.5),
    (2.0, 74, 0.75), (2.75, 74, 0.25), (3.0, 74, 0.5),
    (4.0, 74, 0.5), (4.5, 74, 0.5), (5.0, 74, 0.5), (5.5, 74, 0.5),
    (6.0, 73, 0.5), (6.5, 74, 0.5),
    (8.0, 79, 0.75), (8.75, 79, 0.25), (9.0, 79, 1.0),
    (10.0, 79, 0.75), (10.75, 79, 0.25), (11.0, 79, 1.0),
    (12.0, 79, 0.5), (12.5, 79, 0.5), (13.0, 79, 0.5), (13.5, 79, 0.5),
    (14.0, 78, 0.5), (14.5, 79, 0.5),
]
D_V1_DEFECT_TICKS = [(960, 74), (1920, 74)]   # pushed-eighth same-tick collisions
D_V1_WRONG_PITCH_NOTE = (4200, 74, 120)       # beat 8.75, pitch 74, sixteenth (0.25 beat)

PAGE_LIESHI = [
    (0.0, 67, 0.75), (0.75, 67, 0.25), (1.0, 67, 0.5),
    (2.0, 69, 0.75), (2.75, 69, 0.25), (3.0, 69, 0.5),
    (4.0, 72, 0.75), (4.75, 72, 0.25), (5.0, 72, 0.5), (5.5, 69, 0.5),
    (6.0, 76, 0.5), (6.5, 72, 0.5), (7.0, 74, 0.5),
]
LIESHI_REST_SLOTS = [(1.5, 2.0), (3.5, 4.0), (7.5, 8.0)]


def read_smf(path: str) -> dict:
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise ValueError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    meters = []
    tempo_us = None
    channel = None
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
                raise ValueError("running status without prior status in %s" % path)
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
                if channel is None:
                    channel = status & 0x0F
                if status & 0xF0 == 0x90 and vel > 0:
                    pending.setdefault(note, []).append(tick)
                else:
                    starts = pending.get(note)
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
    return dict(format=fmt, ppq=div, tempo_us=tempo_us, meters=meters,
                timesig=(meters[0][1] if meters else None),
                channel=channel, eot=eot, notes=notes)


class Audit:
    def __init__(self):
        self.checks = []
        self.ok = True

    def check(self, cid, passed, detail):
        self.checks.append(dict(id=cid, result="PASS" if passed else "FAIL", detail=detail))
        if not passed:
            self.ok = False
        return passed


def beats3(notes, ppq):
    return [(round(s / ppq, 6), p, round((e - s) / ppq, 6)) for s, p, e in notes]


def collisions(notes):
    out = []
    for k, (s, p, _e) in enumerate(notes):
        for j, (s2, p2, _e2) in enumerate(notes):
            if j != k and s2 == s and p2 == p:
                out.append((s, p))
                break
    return sorted(set(out))


def overlaps(notes):
    by = {}
    for s, p, e in notes:
        by.setdefault(p, []).append((s, e))
    out = []
    for p, spans in by.items():
        spans.sort()
        for (s1, e1), (s2, _e2) in zip(spans, spans[1:]):
            if s2 < e1:
                out.append((p, s1, e1, s2))
    return out


def audit_a(a: Audit):
    v1 = read_smf(V1_REPEAT)
    v2 = read_smf(V2_REPEAT)
    b1 = round(60_000_000 / v1["tempo_us"], 1)
    b2 = round(60_000_000 / v2["tempo_us"], 1)
    a.check("A.page_reading_note_by_note", beats3(v2["notes"], v2["ppq"]) == PAGE_A,
            "v2 %d notes vs P17 ruled reading" % len(v2["notes"]))
    a.check("A.meter_events", v2["meters"] == PAGE_A_METER,
            "FF58 events=%r (ruled 2/4@0, 3/4@960, 2/4@2400)" % (v2["meters"],))
    a.check("A.meta_parity_with_v1",
            (v2["ppq"], b2, v2["format"], v2["channel"]) == (v1["ppq"], b1, v1["format"], 0),
            "ppq=%r bpm=%r fmt=%r ch=%r vs v1 ppq=%r bpm=%r fmt=%r" %
            (v2["ppq"], b2, v2["format"], v2["channel"], v1["ppq"], b1, v1["format"]))
    p1 = [p for _s, p, _e in v1["notes"]]
    p2 = [p for _s, p, _e in v2["notes"]]
    a.check("A.pitch_sequence_equals_v1", p1 == p2,
            "15-pitch sequences identical: %s" % (p1 == p2))
    d1 = [e - s for s, _p, e in v1["notes"]]
    d2 = [e - s for s, _p, e in v2["notes"]]
    diff = {i for i in range(min(len(d1), len(d2))) if d1[i] != d2[i]}
    a.check("A.dur_diff_confined_to_named_notes",
            len(d1) == len(d2) == 15 and diff == A_DUR_DIFF_ALLOWED_IDX,
            "duration diffs at (0-based) %r, allowed %r (bar-2 notes 3/4: 0.5->1.0)"
            % (sorted(diff), sorted(A_DUR_DIFF_ALLOWED_IDX)))
    a.check("A.span_9_beats", v2["eot"] == 4320,
            "eot=%d ticks = 9.0 beats (4 bars: 2+3+2+2)" % v2["eot"])
    a.check("A.no_collision", not collisions(v2["notes"]), "collisions=%r" % (collisions(v2["notes"]),))
    a.check("A.no_overlap", not overlaps(v2["notes"]), "overlaps=%r" % (overlaps(v2["notes"]),))
    off = [s for s, _p, _e in v2["notes"] if s % (v2["ppq"] // 4)]
    a.check("A.sixteenth_grid", not off, "off-grid=%r" % (off,))


def derive_b_from_v1(v1_notes, ppq):
    """v1 -> (drop empty 2/4 bars, merge contiguous same-pitch ties)."""
    bar = ppq * 2  # 2/4
    occ = {}
    for s, p, e in v1_notes:
        occ.setdefault(s // bar, []).append((s, p, e))
    out = []
    for nb, (_ob, grp) in enumerate(sorted(occ.items())):
        t = nb * bar
        for _s, p, e in sorted(grp, key=lambda n: (n[0], n[2], n[1])):
            dur = e - _s
            out.append([t, p, t + dur])
            t += dur
    merged = []
    for n in out:
        if merged and merged[-1][1] == n[1] and merged[-1][2] == n[0]:
            merged[-1][2] = n[2]
        else:
            merged.append(list(n))
    return [tuple(m) for m in merged]


def audit_b(a: Audit):
    v1 = read_smf(V1_STEPUP)
    v2 = read_smf(V2_STEPUP)
    b1 = round(60_000_000 / v1["tempo_us"], 1)
    b2 = round(60_000_000 / v2["tempo_us"], 1)
    got = beats3(v2["notes"], v2["ppq"])
    a.check("B.page_reading_note_by_note", got == PAGE_B,
            "v2 %d notes vs P18 ruled reading (21 notes, 24 beats)" % len(v2["notes"]))
    derived = derive_b_from_v1(v1["notes"], v1["ppq"])
    corrected = [(s, B_PITCH_CORRECTIONS.get(s, p), e) for s, p, e in derived]
    a.check("B.equals_v1_plus_named_transforms",
            corrected ==
            [(s, p, e) for s, p, e in v2["notes"]],
            "v2 == v1 with (empty bars dropped + 3 tie merges + 610 ruled "
            "phrase-start octave corrections at ticks %r) and nothing else"
            % (sorted(B_PITCH_CORRECTIONS),))
    a.check("B.meta_parity_with_v1",
            (v2["ppq"], b2, v2["format"], v2["meters"], v2["channel"]) ==
            (v1["ppq"], b1, v1["format"], v1["meters"], 0),
            "ppq=%r bpm=%r fmt=%r meters=%r" % (v2["ppq"], b2, v2["format"], v2["meters"]))
    a.check("B.span_24_beats", v2["eot"] == 11520, "eot=%d ticks = 24.0 beats" % v2["eot"])
    a.check("B.no_collision", not collisions(v2["notes"]), "collisions=%r" % (collisions(v2["notes"]),))
    a.check("B.no_overlap", not overlaps(v2["notes"]), "overlaps=%r" % (overlaps(v2["notes"]),))
    off = [s for s, _p, _e in v2["notes"] if s % (v2["ppq"] // 4)]
    a.check("B.sixteenth_grid", not off, "off-grid=%r" % (off,))


def audit_c(a: Audit):
    v1 = read_smf(V1_RLS)
    v2 = read_smf(V2_RLS)
    b1 = round(60_000_000 / v1["tempo_us"], 1)
    b2 = round(60_000_000 / v2["tempo_us"], 1)
    lo, hi = 4 * v1["ppq"], 8 * v1["ppq"]
    out1 = [n for n in v1["notes"] if not (lo <= n[0] < hi)]
    out2 = [n for n in v2["notes"] if not (lo <= n[0] < hi)]
    a.check("C.bars_1_3_4_identical_to_v1", out1 == out2,
            "%d notes outside bar 2 identical (onset/pitch/duration)" % len(out2))
    a.check("C.bar2_equals_page_reading", beats3([n for n in v2["notes"] if lo <= n[0] < hi],
                                                 v2["ppq"]) == PAGE_C_BAR2,
            "bar 2 = tied half (2.5) + three eighths")
    a.check("C.meta_channel_eot_parity",
            (v2["ppq"], b2, v2["format"], v2["meters"], v2["channel"], v2["eot"]) ==
            (v1["ppq"], b1, v1["format"], v1["meters"], v1["channel"], v1["eot"]),
            "ppq/bpm/fmt/meter/channel/EOT all == v1 (ch=%r eot=%d)" % (v2["channel"], v2["eot"]))
    a.check("C.no_collision", not collisions(v2["notes"]), "collisions=%r" % (collisions(v2["notes"]),))


def audit_d(a: Audit):
    v1 = read_smf(V1_FLAT)
    v2 = read_smf(V2_FLAT)
    b1 = round(60_000_000 / v1["tempo_us"], 1)
    b2 = round(60_000_000 / v2["tempo_us"], 1)
    a.check("D.page_reading_note_by_note", beats3(v2["notes"], v2["ppq"]) == PAGE_D,
            "v2 %d notes vs P22 ruled reading (bars 5/6 third note = quarter, no rest)"
            % len(v2["notes"]))
    a.check("D.meta_parity_with_v1",
            (v2["ppq"], b2, v2["format"], v2["meters"], v2["channel"]) ==
            (v1["ppq"], b1, v1["format"], v1["meters"], 0),
            "ppq=%r bpm=%r fmt=%r meters=%r" % (v2["ppq"], b2, v2["format"], v2["meters"]))
    a.check("D.span_16_beats", v2["eot"] == 7680, "eot=%d ticks = 16.0 beats" % v2["eot"])
    a.check("D.no_collision", not collisions(v2["notes"]), "collisions=%r" % (collisions(v2["notes"]),))
    a.check("D.no_overlap", not overlaps(v2["notes"]), "overlaps=%r" % (overlaps(v2["notes"]),))
    off = [s for s, _p, _e in v2["notes"] if s % (v2["ppq"] // 4)]
    a.check("D.sixteenth_grid", not off, "off-grid=%r" % (off,))
    coll1 = collisions(v1["notes"])
    a.check("D.v1_defect_evidence",
            all(t in coll1 for t in D_V1_DEFECT_TICKS)
            and any(s == D_V1_WRONG_PITCH_NOTE[0] and p == D_V1_WRONG_PITCH_NOTE[1]
                    and e - s == D_V1_WRONG_PITCH_NOTE[2] for s, p, e in v1["notes"]),
            "v1 has ruled defects: collisions %r found in %r; wrong-pitch note %r present"
            % (list(D_V1_DEFECT_TICKS), coll1, (D_V1_WRONG_PITCH_NOTE,)))


def audit_lieshi(a: Audit):
    m = read_smf(LIESHI)
    bpm = round(60_000_000 / m["tempo_us"], 1) if m["tempo_us"] else None
    a.check("lieshi.meta",
            (m["format"], m["ppq"], m["timesig"], bpm) == (0, PPQ_EXPECT, (2, 4), 80.0),
            "fmt=%r ppq=%r ts=%r bpm=%r (unchanged from R1)" % (m["format"], m["ppq"], m["timesig"], bpm))
    got = beats3(m["notes"], m["ppq"])
    a.check("lieshi.page_reading_note_by_note", got == PAGE_LIESHI, "readback %d notes" % len(got))
    a.check("lieshi.span_8_beats", m["eot"] == 3840, "eot=%d ticks = 8.0 beats" % m["eot"])
    hits = [1 for lo, hi in LIESHI_REST_SLOTS
            if any(n[0] < hi * m["ppq"] and n[2] > lo * m["ppq"] for n in m["notes"])]
    a.check("lieshi.rest_slots_empty", not hits, "rest slots occupied=%r" % (hits,))
    a.check("lieshi.no_collision", not collisions(m["notes"]), "collisions=%r" % (collisions(m["notes"]),))


def main() -> int:
    # 610：支持 --out <path> 把本次复验报告写到调用方 run 目录，避免改写 482
    # 历史报告（coord/runs/LESSON-MATERIAL-FIX-1/verification_482_r3.json）。
    out_path = os.path.join(RUNS, "verification_482_r3.json")
    if "--out" in sys.argv:
        out_path = os.path.abspath(sys.argv[sys.argv.index("--out") + 1])
    a = Audit()
    audit_a(a)
    audit_b(a)
    audit_c(a)
    audit_d(a)
    audit_lieshi(a)
    report = dict(
        schema="vit.lesson_fix_482_r3.verification.v0",
        ruling="482 R3 (2026-11-24): readings re-anchored to source pages; "
               "610 (2026-12-04): P18 phrase-start octave corrections + "
               "589 rhythm-example pitch normalization synced",
        files=[os.path.basename(p) for p in (V2_REPEAT, V2_STEPUP, V2_RLS, V2_FLAT, LIESHI)],
        checks=a.checks,
        result="PASS" if a.ok else "FAIL",
    )
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    print("REPORT", out_path)
    for c in a.checks:
        print("[%s] %s -- %s" % (c["result"], c["id"], c["detail"]))
    print("VERIFY:", report["result"])
    return 0 if a.ok else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:  # noqa: BLE001
        print("VERIFY: FAIL (exception) -- %r" % exc)
        sys.exit(1)
