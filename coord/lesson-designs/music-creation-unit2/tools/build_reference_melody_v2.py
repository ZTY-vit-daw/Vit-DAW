# -*- coding: utf-8 -*-
"""SEED-MIDI-FIX-1: rebuild reference-sanshilipu-melody v2.

Root cause of v1 (MATERIAL-TRANSCRIBE-2 batch4, transcribe_batch4.py line 102):
bar-3 pair "5 2" was anchored at ``t+2*Q`` although the dotted-eighth +
sixteenth pair (DE=360 + S=120) spans exactly one quarter (480 ticks), so the
correct anchor is ``t+Q`` (= t+DE+S). The extra quarter pushed 5.0/5.5 to
6.0/6.5 and made bar-4's half note collide on the same tick/pitch, which the
459 zero-stack parse then deduplicated (long note lost, 22 -> 20 notes).

This v2 builder anchors every onset on the CHECKED rhythm-only reference
(sanshilipu-first8_rhythm-only_GM37_80bpm.mid, status generated_symbolic_checked)
and pairs it with the catalog pitch reading. It never re-reads its own output
for validation -- an independent verifier (verify_reference_melody_v2.py)
performs the beat-for-beat audit.

SMF conventions kept from v1: format 0 / single track / 480 PPQ / 2/4 /
80 BPM demo tempo / C major (no key-signature meta, same meta set as v1).
"""

from __future__ import annotations

import json
import os
import struct
import sys

PPQ = 480
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
RUNS = os.path.join(ROOT, "coord", "runs", "SEED-MIDI-FIX-1")

RHYTHM_REF = os.path.join(
    ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi",
    "sanshilipu-first8_rhythm-only_GM37_80bpm.mid",
)
OUT = os.path.join(
    ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi",
    "reference-sanshilipu-melody_first8_C_80bpm_v2.mid",
)

# Catalog excerpt (assets/catalog.yaml, reference-sanshilipu-melody):
#   1=C 2/4: 1̇2̇2̇ | 5̇1̇6 | 5.6 5 2 | 5 -  (x2 phrases)
#   1̇=72 2̇=74 5̇=79 6=69 5=67 2=62
CATALOG_PITCHES = [72, 74, 74, 79, 72, 69, 67, 69, 67, 62, 67] * 2

# Card-stated checked onset basis (quarter beats), one phrase of 11 notes.
EXPECTED_ONSETS_PER_PHRASE = [0.0, 0.5, 1.5, 2.0, 2.5, 3.5, 4.0, 4.75, 5.0, 5.5, 6.0]

BPM = 80
TS = (2, 4)
TRACK_NAME = "SEED-MIDI-FIX-1 reference-sanshilipu-melody v2 (80 BPM)"


def vlq(n: int) -> bytes:
    out = bytearray([n & 0x7F])
    n >>= 7
    while n:
        out.insert(0, 0x80 | (n & 0x7F))
        n >>= 7
    return bytes(out)


def parse_smf_notes(path: str) -> dict:
    """Independent minimal SMF parser: note on/off -> (start_tick, pitch, end_tick)."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd":
        raise ValueError("not a SMF file: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    while pos + 8 <= len(data):
        if data[pos:pos + 4] != b"MTrk":
            break
        tlen = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + tlen]
        i = 0
        cur = 0
        opened = []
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
            if st == 0xFF:
                ln = body[i + 2]
                i += 3 + ln
            elif st in (0x90, 0x80, 0x99, 0x89):
                pitch, vel = body[i + 1], body[i + 2]
                i += 3
                if st in (0x90, 0x99) and vel > 0:
                    opened.append([cur, pitch])
                else:
                    for k in range(len(opened)):
                        if opened[k][1] == pitch:
                            s, p = opened.pop(k)
                            notes.append((s, p, cur))
                            break
            else:
                i += 2
        pos += 8 + tlen
    return dict(format=fmt, ppq=div, notes=sorted(notes))


def write_smf(path: str, notes, ts, bpm: int, name: str) -> int:
    """Same meta set and byte layout conventions as the v1 batch writer."""
    body = bytearray()
    body += vlq(0) + b"\xff\x03" + vlq(len(name.encode("utf-8"))) + name.encode("utf-8")
    body += vlq(0) + bytes([0xFF, 0x58, 0x04, ts[0], 2, 24, 8])  # 2/4 -> log2(4)=2
    body += vlq(0) + bytes([0xFF, 0x51, 0x03]) + struct.pack(">I", round(60_000_000 / bpm))[1:]
    flat = []
    for tick, pitch, dur in sorted(notes, key=lambda x: (x[0], x[1])):
        flat.append((tick, "on", pitch))
        flat.append((tick + dur, "off", pitch))
    flat.sort(key=lambda x: (x[0], 0 if x[1] == "off" else 1))
    cur = 0
    on, off = 0x90, 0x80
    for tick, kind, pitch in flat:
        body += vlq(tick - cur) + bytes([on if kind == "on" else off, pitch, 80 if kind == "on" else 0])
        cur = tick
    body += vlq(0) + bytes([0xFF, 0x2F, 0x00])
    tmp = path + ".tmp"
    with open(tmp, "wb") as f:
        f.write(b"MThd" + struct.pack(">IHHH", 6, 0, 1, PPQ))
        f.write(b"MTrk" + struct.pack(">I", len(body)) + bytes(body))
    os.replace(tmp, path)
    return os.path.getsize(path)


def main() -> int:
    ref = parse_smf_notes(RHYTHM_REF)
    beats = [s / ref["ppq"] for s, _, _ in ref["notes"]]
    if len(ref["notes"]) != 22:
        print("FAIL: rhythm reference note count %d != 22" % len(ref["notes"]))
        return 1
    expect = EXPECTED_ONSETS_PER_PHRASE + [b + 8.0 for b in EXPECTED_ONSETS_PER_PHRASE]
    for i, (got, want) in enumerate(zip(beats, expect)):
        if abs(got - want) > 1e-9:
            print("FAIL: rhythm reference onset %d = %r != %r (checked basis drift)"
                  % (i, got, want))
            return 1
    durs = [(e - s) / ref["ppq"] for s, _, e in ref["notes"]]
    notes = [(round(b * PPQ), p, round(d * PPQ))
             for b, p, d in zip(beats, CATALOG_PITCHES, durs)]
    size = write_smf(OUT, notes, TS, BPM, TRACK_NAME)
    print("WROTE %s (%d bytes)" % (OUT, size))
    print("notes=%d onsets(beats)=%s" % (len(notes), [n[0] / PPQ for n in notes]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
