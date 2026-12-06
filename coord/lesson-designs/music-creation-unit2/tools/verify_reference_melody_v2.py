# -*- coding: utf-8 -*-
"""SEED-MIDI-FIX-1: independent beat-for-beat audit of melody v2.

Gate rule (coord/rulings/2026-11-21-unverified-transcription-gate.md):
transcribed_unverified material entering teaching templates must pass a
cross-check against a checked same-source reference. This verifier is the
gate for reference-sanshilipu-melody_first8_C_80bpm_v2.mid:

  a) onsets asserted note-by-note against the CHECKED rhythm-only MIDI
     (sanshilipu-first8_rhythm-only_GM37_80bpm.mid), plus against the
     card-stated checked onset pattern (double anchoring);
  b) pitches asserted against the catalog symbolic reading
     (assets/catalog.yaml excerpt: 1̇2̇2̇|5̇1̇6|5.6 5 2|5 - x2, 1=C);
  c) total span asserted = 16.0 quarter beats (8 bars of 2/4);
  plus: durations, format 0 / PPQ 480 / 2/4 / 80 BPM metadata.

Deliberately NOT a generator self-readback: this file shares no code with
build_reference_melody_v2.py and re-parses both MIDI files from bytes.
"""

from __future__ import annotations

import json
import os
import struct
import sys

PPQ_EXPECTED = 480
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))

RHYTHM_REF = os.path.join(
    ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi",
    "sanshilipu-first8_rhythm-only_GM37_80bpm.mid",
)
MELODY_V2 = os.path.join(
    ROOT, "coord", "lesson-designs", "music-creation-unit2", "assets", "midi",
    "reference-sanshilipu-melody_first8_C_80bpm_v2.mid",
)
DEFAULT_OUT = os.path.join(ROOT, "coord", "runs", "SEED-MIDI-FIX-1", "verification_v2.json")

# Catalog symbolic reading (assets/catalog.yaml -> reference-sanshilipu-melody).
CATALOG_PITCHES = [72, 74, 74, 79, 72, 69, 67, 69, 67, 62, 67] * 2
# Card-stated checked onset basis (quarter beats), 11 notes per phrase x2.
CHECKED_ONSETS = [0.0, 0.5, 1.5, 2.0, 2.5, 3.5, 4.0, 4.75, 5.0, 5.5, 6.0,
                  8.0, 8.5, 9.5, 10.0, 10.5, 11.5, 12.0, 12.75, 13.0, 13.5, 14.0]
# Card-stated durations (quarter beats): bar-4 final note = half note.
CHECKED_DURATIONS = [0.5, 1.0, 0.5, 0.5, 1.0, 0.5, 0.75, 0.25, 0.5, 0.5, 2.0] * 2
TOTAL_BEATS = 16.0


def read_smf(path: str) -> dict:
    """Independent SMF parser (meta + notes, running-status aware)."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise ValueError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    notes = []
    tempo_us = None
    timesig = None
    name = ""
    for _ in range(ntrk):
        if data[pos:pos + 4] != b"MTrk":
            raise ValueError("expected MTrk at %d in %s" % (pos, path))
        tlen = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + tlen]
        pos += 8 + tlen
        i = 0
        cur = 0
        last_status = None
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
            if st & 0x80:
                last_status = st
                i += 1
            else:
                st = last_status
                if st is None:
                    raise ValueError("running status with no prior status in %s" % path)
            if st == 0xFF:
                mt = body[i]
                ln = body[i + 1]
                payload = body[i + 2:i + 2 + ln]
                i += 2 + ln
                if mt == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mt == 0x58:
                    timesig = (payload[0], 2 ** payload[1])
                elif mt == 0x03:
                    name = payload.decode("utf-8", "replace")
            elif st & 0xF0 in (0x90, 0x80):
                pitch, vel = body[i], body[i + 1]
                i += 2
                if st & 0xF0 == 0x90 and vel > 0:
                    opened.setdefault(pitch, []).append(cur)
                else:
                    starts = opened.get(pitch)
                    if not starts:
                        raise ValueError("note-off without on (pitch %d) in %s" % (pitch, path))
                    s = starts.pop(0)
                    notes.append((s, pitch, cur))
            elif st & 0xF0 in (0xA0, 0xB0, 0xE0):
                i += 2
            elif st & 0xF0 in (0xC0, 0xD0):
                i += 1
            elif st == 0xF0 or st == 0xF7:
                ln = body[i]
                i += 1 + ln
            else:
                raise ValueError("unhandled status 0x%02x in %s" % (st, path))
    notes.sort(key=lambda n: (n[0], n[1]))
    return dict(format=fmt, ppq=div, tempo_us=tempo_us, timesig=timesig,
                name=name, notes=notes)


def main() -> int:
    out_path = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_OUT
    checks = []

    def check(cid, ok, detail):
        checks.append(dict(id=cid, result="PASS" if ok else "FAIL", detail=detail))
        return ok

    ok_all = True
    try:
        ref = read_smf(RHYTHM_REF)
        melody = read_smf(MELODY_V2)
    except Exception as exc:  # noqa: BLE001 -- audit must report parse defects
        checks.append(dict(id="parse", result="FAIL", detail=str(exc)))
        report = dict(schema="vit.seed_midi_fix_v2.v0", checks=checks, result="FAIL")
        os.makedirs(os.path.dirname(out_path), exist_ok=True)
        with open(out_path, "w", encoding="utf-8") as f:
            json.dump(report, f, ensure_ascii=False, indent=2)
        print("VERIFY: FAIL (parse) -- %s" % exc)
        return 1

    ref_onsets = [s / ref["ppq"] for s, _, _ in ref["notes"]]
    mel = [(s / melody["ppq"], p, (e - s) / melody["ppq"]) for s, p, e in melody["notes"]]
    mel_onsets = [s for s, _, _ in mel]
    mel_pitches = [p for _, p, _ in mel]
    mel_durs = [d for _, _, d in mel]

    # Precondition: the checked reference itself matches the card-stated basis.
    ok_all &= check("rhythm_ref_count", len(ref["notes"]) == 22,
                    "checked rhythm-only notes=%d (expect 22)" % len(ref["notes"]))
    ok_all &= check("rhythm_ref_onsets_vs_card",
                    all(abs(a - b) < 1e-9 for a, b in zip(ref_onsets, CHECKED_ONSETS)),
                    "checked onsets=%s" % ref_onsets)

    # (a) v2 onsets == checked reference onsets, note by note.
    same_len = len(mel) == len(ref["notes"])
    ok_all &= check("v2_count_vs_checked", same_len,
                    "v2 notes=%d vs checked=%d" % (len(mel), len(ref["notes"])))
    onset_diffs = [abs(a - b) for a, b in zip(mel_onsets, ref_onsets)] if same_len else [1.0]
    ok_all &= check("v2_onsets_vs_checked_beat_for_beat",
                    same_len and all(d < 1e-9 for d in onset_diffs),
                    "max onset delta=%r beats" % (max(onset_diffs) if onset_diffs else None))
    ok_all &= check("v2_onsets_vs_card_pattern",
                    same_len and all(abs(a - b) < 1e-9 for a, b in zip(mel_onsets, CHECKED_ONSETS)),
                    "v2 onsets=%s" % mel_onsets)

    # (b) pitches == catalog symbolic reading.
    ok_all &= check("v2_pitches_vs_catalog", mel_pitches == CATALOG_PITCHES,
                    "v2 pitches=%s (catalog=%s)" % (mel_pitches, CATALOG_PITCHES))

    # (c) total span = 16.0 quarter beats.
    total = max((s + d) for s, _, d in mel) if mel else -1.0
    ok_all &= check("v2_total_beats_16", abs(total - TOTAL_BEATS) < 1e-9,
                    "last note end=%r beats (expect %r)" % (total, TOTAL_BEATS))
    phrase1_end = max((s + d) for s, _, d in mel[:11]) if len(mel) >= 11 else -1.0
    ok_all &= check("v2_phrase1_end_8", abs(phrase1_end - 8.0) < 1e-9,
                    "phrase-1 end=%r beats (expect 8.0)" % phrase1_end)

    # Durations per card spec (bar-4 final note = half note 2.0).
    dur_ok = same_len and all(abs(a - b) < 1e-9 for a, b in zip(mel_durs, CHECKED_DURATIONS))
    ok_all &= check("v2_durations_vs_card", dur_ok, "v2 durations=%s" % mel_durs)

    # Metadata: format 0 / PPQ 480 / 2/4 / 80 BPM (same meta family as v1).
    bpm = round(60_000_000 / melody["tempo_us"], 1) if melody["tempo_us"] else None
    meta_ok = (melody["format"] == 0 and melody["ppq"] == PPQ_EXPECTED
               and melody["timesig"] == (2, 4) and bpm == 80.0)
    ok_all &= check("v2_metadata", meta_ok,
                    "format=%r ppq=%r ts=%r bpm=%r name=%r"
                    % (melody["format"], melody["ppq"], melody["timesig"], bpm, melody["name"]))

    report = dict(
        schema="vit.seed_midi_fix_v2.v0",
        melody_file=os.path.relpath(MELODY_V2, ROOT).replace("\\", "/"),
        checked_reference=os.path.relpath(RHYTHM_REF, ROOT).replace("\\", "/"),
        gate="coord/rulings/2026-11-21-unverified-transcription-gate.md",
        checks=checks,
        result="PASS" if ok_all else "FAIL",
    )
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    for c in checks:
        print("[%s] %s -- %s" % (c["result"], c["id"], c["detail"]))
    print("VERIFY:", report["result"])
    return 0 if ok_all else 1


if __name__ == "__main__":
    sys.exit(main())
