# -*- coding: utf-8 -*-
"""482 LESSON-MATERIAL-FIX-1 R3: (re)build the four fixtures from the
supervisor-ruled page readings (2026-11-24 R3 ruling; page-verified in R2).

Outputs (assets/midi/):
  1. pitch-repeat_annotated-phrase_F_96bpm_v2.mid   (P17 reading; mixed
     2/4 3/4 meter -- FF58 events at ticks 0/960/2400; 15 notes, 9 beats)
                                                          [file replaced]
  2. pitch-step-up_textbook-excerpt_C_96bpm_v2.mid  (P18 reading; 21 notes,
     24 beats; three tie merges into 4-beat notes)        [file replaced]
  3. rhythm-long-short_4bars_GM37_80bpm_v2.mid      (P21 reading; v1 with
     ONLY bar 2 tie-merged; GM37 on channel 10)           [new file]
  4. contour-flat_chengsheng-first8_Bb_120bpm_v2.mid (P22 reading; 24
     notes, 16 beats; bars 5/6 third note = quarter, no rest)  [new file]

Note values come from the ruled readings below (identical to the R2 page
verification: A/C matched; B/D corrected per R3 ruling).  The script never
re-reads its own output for validation -- independent audit lives in
tools/verify_lesson_fix_482_r3.py (zero shared code with this file).

The R1 script build_lesson_fix_482.py is superseded by this file and
refuses to overwrite the two v2 fixtures (see its docstring).

610 LESSON-DOREMI-FIRST-NOTE-OCTAVE-1 (user ruling 2026-12-04): target B's
three phrase-start notes have NO low octave dot on P18 -> G4/A4/B4
(67/69/71).  The 482 R3 transcription had them an octave low
(55/57/59); only those three pitches changed in the 610 rerun.
"""

from __future__ import annotations

import hashlib
import json
import os
import struct
import sys

PPQ = 480
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
MIDI_DIR = os.path.join(ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi")
RUNS = os.path.join(ROOT, "coord", "runs", "LESSON-MATERIAL-FIX-1")

VEL_ON, VEL_OFF = 80, 0

# --- Target A: 我向党来唱支歌 (1=F; 5=72 6=74 2=67 3=69 1=65, 5̣=60) ---
A_OUT = "pitch-repeat_annotated-phrase_F_96bpm_v2.mid"
A_TRACK = "482 LESSON-MATERIAL-FIX-1 pitch-repeat v2 (page remake, 2/4+3/4, 96 BPM)"
A_METER = [(0, (2, 4)), (960, (3, 4)), (2400, (2, 4))]
A_NOTES = [  # (onset_beat, pitch, dur_beats)
    (0.0, 72, 0.5), (0.5, 72, 0.5), (1.0, 72, 0.5), (1.5, 72, 0.5),
    (2.0, 72, 0.5), (2.5, 72, 0.5), (3.0, 74, 1.0), (4.0, 72, 1.0),
    (5.0, 67, 0.5), (5.5, 67, 0.5), (6.0, 67, 0.75), (6.75, 69, 0.25),
    (7.0, 65, 0.5), (7.5, 65, 0.5), (8.0, 60, 1.0),
]
A_TOTAL_BEATS = 9.0
A_SRC_FOR_META = "pitch-repeat_annotated-phrase_F_96bpm.mid"   # 96 BPM, ch0

# --- Target B: 哆来咪 (1=C; 1=60, i=72; 610 用户 2026-12-04 裁定：三句首音
#     5/6/7 均无低音点 → 67/69/71，原 55/57/59 低了一个八度) ---
B_OUT = "pitch-step-up_textbook-excerpt_C_96bpm_v2.mid"
B_TRACK = "482 LESSON-MATERIAL-FIX-1 pitch-step-up v2 (page remake, ties merged, 96 BPM)"
B_METER = [(0, (2, 4))]
B_NOTES = [
    (0.0, 67, 1.5), (1.5, 60, 0.5),
    (2.0, 62, 0.5), (2.5, 64, 0.5), (3.0, 65, 0.5), (3.5, 67, 0.5),
    (4.0, 69, 4.0),   # bars 3-4 tied half+half
    (8.0, 69, 1.5), (9.5, 62, 0.5),
    (10.0, 64, 0.5), (10.5, 66, 0.5), (11.0, 67, 0.5), (11.5, 69, 0.5),
    (12.0, 71, 4.0),  # bars 7-8 tied
    (16.0, 71, 1.5), (17.5, 64, 0.5),
    (18.0, 66, 0.5), (18.5, 68, 0.5), (19.0, 69, 0.5), (19.5, 71, 0.5),
    (20.0, 72, 4.0),  # bars 11-12 tied
]
B_TOTAL_BEATS = 24.0
B_SRC_FOR_META = "pitch-step-up_textbook-excerpt_C_96bpm.mid"  # 96 BPM, ch0

# --- Target C: rhythm-long-short v2 = v1 with ONLY bar 2 tie-merged ---
C_OUT = "rhythm-long-short_4bars_GM37_80bpm_v2.mid"
C_TRACK = "482 LESSON-MATERIAL-FIX-1 rhythm-long-short v2 (GM37 ch10, bar2 tie merged, 80 BPM)"
C_SRC = "rhythm-long-short_4bars_GM37_80bpm.mid"
C_BAR2 = [  # bar-relative beats 0..4 (abs 4..8): half tied into first eighth
    (4.0, 37, 2.5), (6.5, 37, 0.5), (7.0, 37, 0.5), (7.5, 37, 0.5),
]
C_BAR2_SPAN = (4.0, 8.0)
C_EXPECT_CHANNEL = 9  # GM ch10, as v1

# --- Target D: 乘胜追击 (1=♭B; 3=74, 6=79, ♯2=73, ♯5=78 per v1) ---
D_OUT = "contour-flat_chengsheng-first8_Bb_120bpm_v2.mid"
D_TRACK = "482 LESSON-MATERIAL-FIX-1 contour-flat v2 (page remake, 120 BPM)"
D_METER = [(0, (2, 4))]
D_NOTES = [
    (0.0, 74, 0.75), (0.75, 74, 0.25), (1.0, 74, 0.5),   # 8th rest 1.5-2.0
    (2.0, 74, 0.75), (2.75, 74, 0.25), (3.0, 74, 0.5),   # 8th rest 3.5-4.0
    (4.0, 74, 0.5), (4.5, 74, 0.5), (5.0, 74, 0.5), (5.5, 74, 0.5),
    (6.0, 73, 0.5), (6.5, 74, 0.5),                       # qtr rest 7-8
    (8.0, 79, 0.75), (8.75, 79, 0.25), (9.0, 79, 1.0),   # third note QUARTER
    (10.0, 79, 0.75), (10.75, 79, 0.25), (11.0, 79, 1.0),
    (12.0, 79, 0.5), (12.5, 79, 0.5), (13.0, 79, 0.5), (13.5, 79, 0.5),
    (14.0, 78, 0.5), (14.5, 79, 0.5),                     # qtr rest 15-16
]
D_TOTAL_BEATS = 16.0
D_SRC_FOR_META = "contour-flat_chengsheng-first8_Bb_120bpm.mid"  # 120 BPM, ch0


class BuildError(Exception):
    pass


def vlq(n: int) -> bytes:
    out = bytearray([n & 0x7F])
    n >>= 7
    while n:
        out.insert(0, 0x80 | (n & 0x7F))
        n >>= 7
    return bytes(out)


def read_smf_events(path: str) -> dict:
    """Full event read of a source fixture: notes (abs ticks), meter events,
    tempo, ppq, channel of first note, eot."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise BuildError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    meters = []
    tempo_us = None
    channel = None
    eot = None
    for _ in range(ntrk):
        tlen = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + tlen]
        pos += 8 + tlen
        i = 0
        cur = 0
        opened = {}
        while i < len(body):
            d = 0
            while True:
                b = body[i]
                i += 1
                d = (d << 7) | (b & 0x7F)
                if not (b & 0x80):
                    break
            cur += d
            st = body[i]
            i += 1
            if st == 0xFF:
                mt, ln = body[i], body[i + 1]
                payload = body[i + 2:i + 2 + ln]
                i += 2 + ln
                if mt == 0x58:
                    meters.append((cur, (payload[0], 2 ** payload[1])))
                elif mt == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mt == 0x2F:
                    eot = cur
            elif st & 0xF0 in (0x90, 0x80):
                pitch, vel = body[i], body[i + 1]
                i += 2
                if channel is None:
                    channel = st & 0x0F
                if st & 0xF0 == 0x90 and vel > 0:
                    opened.setdefault(pitch, []).append(cur)
                else:
                    notes.append((opened.get(pitch, []).pop(0), pitch, cur))
            else:
                raise BuildError("unhandled status 0x%02x in %s" % (st, path))
    notes.sort(key=lambda n: (n[0], n[2], n[1]))
    return dict(fmt=fmt, ppq=div, tempo_us=tempo_us, meters=meters,
                channel=channel, eot=eot, notes=notes)


def write_smf(path, notes_ticks, meters, tempo_us, ppq, name, eot_tick, channel=0):
    """Format-0 writer; meter events at absolute ticks (must precede notes
    at the same tick in the event sort)."""
    flat = []
    for t, m in meters:
        flat.append((t, 0, ("m58", m)))
    flat.append((0, 0, ("m51", tempo_us)))
    for tick, pitch, end in notes_ticks:
        flat.append((tick, 1, ("on", pitch)))
        flat.append((end, 0, ("off", pitch)))
    flat.sort(key=lambda e: (e[0], e[1]))
    body = bytearray()
    body += vlq(0) + b"\xff\x03" + vlq(len(name.encode("utf-8"))) + name.encode("utf-8")
    cur = 0
    for tick, _prio, payload in flat:
        if payload[0] == "m58":
            num, den = payload[1]
            body += vlq(tick - cur) + bytes([0xFF, 0x58, 0x04, num, 2, 24, 8])
        elif payload[0] == "m51":
            body += vlq(tick - cur) + bytes([0xFF, 0x51, 0x03]) + struct.pack(">I", payload[1])[1:]
        elif payload[0] == "on":
            body += vlq(tick - cur) + bytes([0x90 | channel, payload[1], VEL_ON])
        else:
            body += vlq(tick - cur) + bytes([0x80 | channel, payload[1], VEL_OFF])
        cur = tick
    body += vlq(max(0, eot_tick - cur)) + bytes([0xFF, 0x2F, 0x00])
    tmp = path + ".tmp"
    with open(tmp, "wb") as f:
        f.write(b"MThd" + struct.pack(">IHHH", 6, 0, 1, ppq))
        f.write(b"MTrk" + struct.pack(">I", len(body)) + bytes(body))
    os.replace(tmp, path)
    return os.path.getsize(path)


def sha256(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        h.update(f.read())
    return h.hexdigest()


def page_to_ticks(notes_beats, ppq):
    return [(int(round(b * ppq)), p, int(round((b + d) * ppq)))
            for b, p, d in notes_beats]


def run_page_piece(out, track, notes_beats, meters, src_for_meta, total_beats):
    meta = read_smf_events(os.path.join(MIDI_DIR, src_for_meta))
    if len(meta["meters"]) != 1 or meta["meters"][0][0] != 0:
        raise BuildError("%s: source has no single t0 meter event" % src_for_meta)
    if meta["channel"] != 0:
        raise BuildError("%s: unexpected source channel %r" % (src_for_meta, meta["channel"]))
    out_path = os.path.join(MIDI_DIR, out)
    notes = page_to_ticks(notes_beats, meta["ppq"])
    eot = int(round(total_beats * meta["ppq"]))
    size = write_smf(out_path, notes, meters, meta["tempo_us"], meta["ppq"], track,
                     eot, channel=0)
    return dict(out=out, out_sha256=sha256(out_path), bytes=size, notes=len(notes),
                ppq=meta["ppq"], tempo_us=meta["tempo_us"],
                meters=["%d/%d@%d" % (m[1][0], m[1][1], m[0]) for m in meters],
                eot_tick=eot)


def run_rls_v2() -> dict:
    """v1 with ONLY bar 2 replaced by the tied reading; everything else
    (notes outside bar 2, channel, tempo, ts, EOT) preserved from v1."""
    v1 = read_smf_events(os.path.join(MIDI_DIR, C_SRC))
    if v1["channel"] != C_EXPECT_CHANNEL:
        raise BuildError("v1 channel %r != expected %d" % (v1["channel"], C_EXPECT_CHANNEL))
    if len(v1["meters"]) != 1 or v1["meters"][0] != (0, (4, 4)):
        raise BuildError("v1 meter map unexpected: %r" % (v1["meters"],))
    lo, hi = (int(round(b * v1["ppq"])) for b in C_BAR2_SPAN)
    kept = [n for n in v1["notes"] if not (lo <= n[0] < hi)]
    removed = len(v1["notes"]) - len(kept)
    if removed != 5:
        raise BuildError("v1 bar2 had %d notes, expected 5" % removed)
    for s, _p, e in v1["notes"]:
        if lo <= n_chk_bound(s, e, lo, hi):
            raise BuildError("v1 note (%d,%d) crosses bar-2 span" % (s, e))
    notes = sorted(kept + page_to_ticks(C_BAR2, v1["ppq"]), key=lambda n: (n[0], n[2], n[1]))
    out_path = os.path.join(MIDI_DIR, C_OUT)
    size = write_smf(out_path, notes, v1["meters"], v1["tempo_us"], v1["ppq"],
                     C_TRACK, v1["eot"], channel=v1["channel"])
    return dict(out=C_OUT, out_sha256=sha256(out_path), bytes=size, notes=len(notes),
                ppq=v1["ppq"], tempo_us=v1["tempo_us"], meters=["4/4@0"],
                eot_tick=v1["eot"], channel=v1["channel"], v1_bar2_removed=removed)


def n_chk_bound(s, e, lo, hi):
    """Return a truthy marker when the note straddles the span boundary."""
    if s < lo and e > lo:
        return 1
    if s < hi and e > hi:
        return 1
    return 0


def main() -> int:
    manifest = dict(schema="vit.lesson_fix_482_r3.build.v0", jobs=[])
    for tag, r in [
        ("A", run_page_piece(A_OUT, A_TRACK, A_NOTES, A_METER, A_SRC_FOR_META, A_TOTAL_BEATS)),
        ("B", run_page_piece(B_OUT, B_TRACK, B_NOTES, B_METER, B_SRC_FOR_META, B_TOTAL_BEATS)),
        ("D", run_page_piece(D_OUT, D_TRACK, D_NOTES, D_METER, D_SRC_FOR_META, D_TOTAL_BEATS)),
        ("C", run_rls_v2()),
    ]:
        manifest["jobs"].append(r)
        print("BUILT[%s] %s (%d bytes, %d notes)" % (tag, r["out"], r["bytes"], r["notes"]))
    os.makedirs(RUNS, exist_ok=True)
    with open(os.path.join(RUNS, "build_manifest_482_r3.json"), "w", encoding="utf-8") as f:
        json.dump(manifest, f, ensure_ascii=False, indent=2)
    print("MANIFEST coord/runs/LESSON-MATERIAL-FIX-1/build_manifest_482_r3.json")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except BuildError as exc:
        print("BUILD FAIL: %s" % exc)
        sys.exit(1)
