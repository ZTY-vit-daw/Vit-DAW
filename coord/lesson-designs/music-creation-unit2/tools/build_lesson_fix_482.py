# -*- coding: utf-8 -*-
"""482 LESSON-MATERIAL-FIX-1: build the two _v2 bar-compressed fixtures and
the new 烈士墓前 transcription (zero-stack; stdlib only, no mido).

Outputs (assets/midi/):
  1. pitch-repeat_annotated-phrase_F_96bpm_v2.mid   (from v1, 7 -> 4 bars)
  2. pitch-step-up_textbook-excerpt_C_96bpm_v2.mid  (from v1, 23 -> 12 bars)
  3. pitch-repeat_lieshimuqian_C_80bpm.mid          (new, page 17 lower half)

Compression algorithm (minimal-change by construction):
  - parse v1 notes; bar length from v1's own 2/4 meta + PPQ;
  - assert every note lies fully inside its bar (no sustain crosses a
    barline -> the card's stop condition is checked here, not assumed);
  - keep occupied bars in original order, renumbered consecutively;
  - inside each occupied bar, re-lay the notes back-to-back from the bar
    start in their original (onset, end, pitch) order.  For
    pitch-step-up this is the identity on every bar (v1 is already
    gapless within bars); for pitch-repeat it is the identity on bars
    3/5/7 and re-lays bar 1's four eighths sequentially (v1 stacked all
    four at tick 0, which contradicts the page, which shows four beamed
    eighths, and would violate the card's "no same-tick same-pitch
    collision" acceptance criterion for v2).
  - assert each occupied bar's durations sum to exactly one bar, the
    occupied-bar count equals the card-stated target (4 / 12), and the
    (pitch, duration) sequence is preserved note-for-note.

Pitch/duration sequences are read from the v1 bytes at build time; the
script never re-reads its own output for validation -- that is the job
of the independent verifier tools/verify_lesson_fix_482.py (zero shared
code with this file).

烈士墓前 content is transcribed from the cached page image
source/pages/pdf-022_book-017.png (1=C 2/4, page-verified under-lines
and octave dots; textbook prints no BPM -> 80 BPM demo setting, same
demo convention as the other no-BPM entries).

SMF conventions follow the 464 v2 precedent: format 0 / single track /
480 PPQ / timesig+tempo meta copied from v1 (for the new piece: 2/4,
80 BPM) / velocity 80 on, 0 off / FF 03 track name / EOT at the last
bar boundary.

SUPERSEDED (482 R3, 2026-11-24): the R2 page verification found the v1
rhythms themselves wrong (P17 mixed 2/4 3/4 meter; P18 tie lines to be
merged), so this script's compressed-v2 readings are obsolete.  The two
v2 fixtures are rebuilt from the page readings by
build_lesson_fix_482_r3.py, which also writes the guard below refuses
to clobber.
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

COMPRESS_JOBS = [
    dict(
        src="pitch-repeat_annotated-phrase_F_96bpm.mid",
        out="pitch-repeat_annotated-phrase_F_96bpm_v2.mid",
        expect_occupied_bars=4,
        track_name="482 LESSON-MATERIAL-FIX-1 pitch-repeat v2 (compressed 7->4 bars, 96 BPM)",
    ),
    dict(
        src="pitch-step-up_textbook-excerpt_C_96bpm.mid",
        out="pitch-step-up_textbook-excerpt_C_96bpm_v2.mid",
        expect_occupied_bars=12,
        track_name="482 LESSON-MATERIAL-FIX-1 pitch-step-up v2 (compressed 23->12 bars, 96 BPM)",
    ),
]

# 烈士墓前 (page 17 lower half), read from source/pages/pdf-022_book-017.png.
# Bars: 5. 5 5 0 | 6. 6 6 0 | i. i i 6 | 3(dot-up) i(dot-up) 2(dot-up) 0
# Rhythm (page-verified): dotted-8th + 16th + 8th + 8th-rest in bars 1-2;
# bar 3 same rhythm but last note is an 8th (no rest); bar 4 four 8ths
# then 8th-rest.  Octave dots (page-verified): bars 1-2 plain 5/6 (G4/A4),
# bar 3 i = C5, bar 4 3/i/2 all dotted ABOVE (E5/C5/D5).
LIESHI_OUT = "pitch-repeat_lieshimuqian_C_80bpm.mid"
LIESHI_TRACK_NAME = "482 LESSON-MATERIAL-FIX-1 lieshimuqian first phrase (80 BPM demo)"
LIESHI_BPM = 80
LIESHI_NOTES_BEATS = [
    # bar 1: 5.  5  5  0(rest 1.5-2.0)
    (0.0, 67, 0.75), (0.75, 67, 0.25), (1.0, 67, 0.5),
    # bar 2: 6.  6  6  0(rest 3.5-4.0)
    (2.0, 69, 0.75), (2.75, 69, 0.25), (3.0, 69, 0.5),
    # bar 3: i.  i  i  6
    (4.0, 72, 0.75), (4.75, 72, 0.25), (5.0, 72, 0.5), (5.5, 69, 0.5),
    # bar 4: 3(upper) i 2(upper) 0(rest 7.5-8.0)
    (6.0, 76, 0.5), (6.5, 72, 0.5), (7.0, 74, 0.5),
]
LIESHI_TOTAL_BEATS = 8.0  # 4 bars of 2/4


class BuildError(Exception):
    pass


def vlq(n: int) -> bytes:
    out = bytearray([n & 0x7F])
    n >>= 7
    while n:
        out.insert(0, 0x80 | (n & 0x7F))
        n >>= 7
    return bytes(out)


def parse_v1(path: str) -> dict:
    """Minimal reader for the v1 fixtures: notes + ts + tempo + ppq + eot."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise BuildError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    timesig = None
    tempo_us = None
    eot_tick = None
    for _ in range(ntrk):
        if data[pos:pos + 4] != b"MTrk":
            raise BuildError("expected MTrk in %s" % path)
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
                mt = body[i]
                ln = body[i + 1]
                payload = body[i + 2:i + 2 + ln]
                i += 2 + ln
                if mt == 0x58:
                    timesig = (payload[0], 2 ** payload[1])
                elif mt == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mt == 0x2F:
                    eot_tick = cur
            elif st & 0xF0 == 0x90:
                pitch, vel = body[i], body[i + 1]
                i += 2
                if vel > 0:
                    opened.setdefault(pitch, []).append(cur)
                else:
                    s = opened.get(pitch, []).pop(0)
                    notes.append((s, pitch, cur))
            elif st & 0xF0 == 0x80:
                pitch = body[i]
                i += 2
                s = opened.get(pitch, []).pop(0)
                notes.append((s, pitch, cur))
            else:
                raise BuildError("unhandled status 0x%02x in %s" % (st, path))
    notes.sort(key=lambda n: (n[0], n[2], n[1]))
    return dict(format=fmt, ppq=div, timesig=timesig, tempo_us=tempo_us,
                eot_tick=eot_tick, notes=notes)


def compress_layout(notes, bar_ticks: int):
    """Regroup occupied bars consecutively; gapless in-bar relayout."""
    occupied = {}  # bar index -> [notes in original order]
    for s, p, e in notes:
        b = s // bar_ticks
        if e > (b + 1) * bar_ticks:
            raise BuildError(
                "stop-condition guard: note %d/%d crosses barline (bar %d)" % (s, e, b))
        occupied.setdefault(b, []).append((s, p, e))
    new_notes = []
    for new_b, (old_b, group) in enumerate(sorted(occupied.items())):
        base = new_b * bar_ticks
        t = base
        for _s, p, e in sorted(group, key=lambda n: (n[0], n[2], n[1])):
            dur = e - _s
            new_notes.append((t, p, t + dur))
            t += dur
        if t != base + bar_ticks:
            raise BuildError(
                "occupied bar %d (old %d) durations do not fill exactly one bar"
                % (new_b, old_b))
    return new_notes, sorted(occupied.keys())


def write_smf(path: str, notes, ts, tempo_us: int, ppq: int, name: str, eot_tick: int) -> int:
    body = bytearray()
    body += vlq(0) + b"\xff\x03" + vlq(len(name.encode("utf-8"))) + name.encode("utf-8")
    body += vlq(0) + bytes([0xFF, 0x58, 0x04, ts[0], 2, 24, 8])
    body += vlq(0) + bytes([0xFF, 0x51, 0x03]) + struct.pack(">I", tempo_us)[1:]
    flat = []
    for tick, pitch, end in notes:
        flat.append((tick, 1, pitch))
        flat.append((end, 0, pitch))
    flat.sort(key=lambda x: (x[0], x[1]))  # offs before ons at same tick
    cur = 0
    for tick, kind, pitch in flat:
        body += vlq(tick - cur) + bytes([0x90 if kind else 0x80, pitch, 80 if kind else 0])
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


def run_compress(job) -> dict:
    src_path = os.path.join(MIDI_DIR, job["src"])
    out_path = os.path.join(MIDI_DIR, job["out"])
    v1 = parse_v1(src_path)
    if v1["timesig"][1] != 4 or v1["ppq"] <= 0:
        raise BuildError("unsupported timesig %s in %s" % (v1["timesig"], job["src"]))
    beats_per_bar = v1["timesig"][0] * (4.0 / v1["timesig"][1])
    bar_ticks = int(round(v1["ppq"] * beats_per_bar))
    new_notes, occupied_old = compress_layout(v1["notes"], bar_ticks)
    if len(occupied_old) != job["expect_occupied_bars"]:
        raise BuildError("%s: occupied bars %d != card-stated %d"
                         % (job["src"], len(occupied_old), job["expect_occupied_bars"]))
    # content preservation: (pitch, duration) sequence identical note-for-note
    seq_v1 = [(p, e - _s) for _s, p, e in v1["notes"]]
    seq_v2 = [(p, e - s) for s, p, e in new_notes]
    if seq_v1 != seq_v2:
        raise BuildError("%s: (pitch,duration) sequence changed" % job["src"])
    n_bars = len(occupied_old)
    eot_tick = n_bars * bar_ticks
    size = write_smf(out_path, new_notes, v1["timesig"], v1["tempo_us"], v1["ppq"],
                     job["track_name"], eot_tick)
    return dict(src=job["src"], out=job["out"], src_sha256=sha256(src_path),
                out_sha256=sha256(out_path), bytes=size, notes=len(new_notes),
                occupied_bars=len(occupied_old), ppq=v1["ppq"],
                timesig="%d/%d" % v1["timesig"],
                tempo_us=v1["tempo_us"], eot_tick=eot_tick)


def run_lieshi() -> dict:
    out_path = os.path.join(MIDI_DIR, LIESHI_OUT)
    notes = [(int(round(b * PPQ)), p, int(round((b + d) * PPQ)))
             for b, p, d in LIESHI_NOTES_BEATS]
    for s, _p, e in notes:
        if e > LIESHI_TOTAL_BEATS * PPQ:
            raise BuildError("lieshimuqian note %d ends past 8.0 beats" % s)
    tempo_us = int(round(60_000_000 / LIESHI_BPM))
    size = write_smf(out_path, notes, (2, 4), tempo_us, PPQ, LIESHI_TRACK_NAME,
                     int(LIESHI_TOTAL_BEATS * PPQ))
    return dict(out=LIESHI_OUT, out_sha256=sha256(out_path), bytes=size,
                notes=len(notes), ppq=PPQ, timesig="2/4", tempo_us=tempo_us,
                eot_tick=int(LIESHI_TOTAL_BEATS * PPQ), bpm=LIESHI_BPM)


def main() -> int:
    if "--allow-superseded" not in sys.argv:
        print("SUPERSEDED: 482 R3 ruling replaced the compressed-v2 readings; "
              "use build_lesson_fix_482_r3.py. Pass --allow-superseded to run anyway.")
        return 2
    manifest = dict(schema="vit.lesson_fix_482.build.v0", jobs=[])
    for job in COMPRESS_JOBS:
        r = run_compress(job)
        manifest["jobs"].append(r)
        print("BUILT %s (%d bytes, %d notes, %d bars)"
              % (job["out"], r["bytes"], r["notes"], r["occupied_bars"]))
    r = run_lieshi()
    manifest["jobs"].append(r)
    print("BUILT %s (%d bytes, %d notes, 4 bars)" % (LIESHI_OUT, r["bytes"], r["notes"]))
    os.makedirs(RUNS, exist_ok=True)
    with open(os.path.join(RUNS, "build_manifest_482.json"), "w", encoding="utf-8") as f:
        json.dump(manifest, f, ensure_ascii=False, indent=2)
    print("MANIFEST coord/runs/LESSON-MATERIAL-FIX-1/build_manifest_482.json")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except BuildError as exc:
        print("BUILD FAIL: %s" % exc)
        sys.exit(1)
