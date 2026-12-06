# -*- coding: utf-8 -*-
"""488 LESSON-REBUILD-1: independent audit of the 14 *_v2.mid fixtures
against the accepted 483 page readings (coord/runs/LESSON-READINGS-1/
readings.yaml) and the original fixtures' metadata.

Zero shared code with tools/build_from_readings.py: own SMF parser (with
running status, meta, sysex and channel capture), own expectation tables
derived here from the readings YAML.

Per entry the audit asserts (card 488 goal 2):
  note-by-note == readings (pitch, onset tick, end tick; grace notes
       skipped, tie pairs merged into one sounding note before compare);
  FF58 meter-event sequence == the readings bar meters (tick 0 = first
       bar, incl. pickup bar; later events only at meter changes);
  FF06 pickup marker (491 MATERIAL-PICKUP-GO-1): pickup: true first bars
       carry exactly one marker at tick 0 whose text is
       VIT_PICKUP_BEATS=<beats of that bar> (shortest exact decimal);
       non-pickup entries carry no VIT_PICKUP_BEATS= marker at all;
  format 0, PPQ 480;
  tempo / channel / note-on velocity == the ORIGINAL fixture's
       (velocity fallback 80 only if the source has no uniform velocity);
  every bar's readings notes+rests sum == the bar's beats;
  no same-tick same-pitch note;
  no same-pitch overlap;
  no empty bar in the MIDI (pickup bars exempt);
  EOT == total reading beats * 480.

Readings contradictions (bar sums off, tie endpoints of differing pitch,
events outside their bar window) are reported as FAIL of the corresponding
named check -- they are card stop conditions, not things this script fixes.

Writes coord/runs/LESSON-REBUILD-1/verification.json; exits 0 only if
every check of every entry passes.
"""

from __future__ import annotations

import json
import os
import struct
import sys
from fractions import Fraction

import yaml

PPQ = 480
SEMIS = {1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11}
ACC = {"sharp": 1, "flat": -1}
GM_CH, GM_NOTE, VEL_FALLBACK = 9, 37, 80
PICKUP_PREFIX = "VIT_PICKUP_BEATS="

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
UNIT = os.path.join(ROOT, "coord", "lesson-designs", "music-creation-unit2")
MIDI_DIR = os.path.join(UNIT, "assets", "midi")
CATALOG = os.path.join(UNIT, "assets", "catalog.yaml")
READINGS = os.path.join(ROOT, "coord", "runs", "LESSON-READINGS-1", "readings.yaml")
RUNS = os.path.join(ROOT, "coord", "runs", "LESSON-REBUILD-1")


def Q(value):
    """beats value -> exact Fraction (int / str / float)."""
    if isinstance(value, int):
        return Fraction(value)
    if isinstance(value, str):
        return Fraction(value)
    if isinstance(value, float):
        return Fraction(value)
    raise AssertionError("bad beats value %r" % (value,))


def ticks(beats: Fraction) -> int:
    t = beats * PPQ
    assert t.denominator == 1, "non-integer tick %s" % beats
    return int(t)


def meter_pair(text):
    n, d = str(text).split("/")
    return int(n), int(d)


class Smf:
    """Independent SMF reader: notes (start, pitch, end, vel), meters,
    tempo, channel set, eot, format, ppq."""

    def __init__(self, path: str):
        raw = open(path, "rb").read()
        assert raw[:4] == b"MThd" and len(raw) >= 14, "bad header %s" % path
        self.format, self.ntrk, self.ppq = struct.unpack(">HHH", raw[8:14])
        pos = 14
        self.notes = []       # (start_tick, pitch, end_tick, on_vel)
        self.meters = []      # (tick, num, den)
        self.markers = []     # (tick, latin-1 text) of every 0x06 meta
        self.tempo_us = None
        self.channels = set()
        self.eot = None
        self.unknown_status = None
        for _ in range(self.ntrk):
            assert raw[pos:pos + 4] == b"MTrk", "chunk mismatch %s" % path
            tlen = struct.unpack(">I", raw[pos + 4:pos + 8])[0]
            body = raw[pos + 8:pos + 8 + tlen]
            pos += 8 + tlen
            at = 0
            when = 0
            last = None
            open_on = {}      # pitch -> deque of (tick, vel)
            while at < len(body):
                step = 0
                while True:
                    b = body[at]
                    at += 1
                    step = (step << 7) | (b & 0x7F)
                    if not b & 0x80:
                        break
                when += step
                status = body[at]
                if status & 0x80:
                    last = status
                    at += 1
                else:
                    assert last is not None, "running status without status"
                    status = last
                if status == 0xFF:
                    mtype = body[at]
                    mlen = body[at + 1]
                    at += 2 + mlen
                    if mtype == 0x51:
                        self.tempo_us = int.from_bytes(body[at - mlen:at], "big")
                    elif mtype == 0x58:
                        pay = body[at - mlen:at]
                        self.meters.append((when, pay[0], 2 ** pay[1]))
                    elif mtype == 0x06:
                        self.markers.append((when, body[at - mlen:at].decode("latin-1")))
                    elif mtype == 0x2F:
                        self.eot = when
                elif status & 0xF0 in (0x90, 0x80):
                    pitch, vel = body[at], body[at + 1]
                    at += 2
                    self.channels.add(status & 0x0F)
                    if status & 0xF0 == 0x90 and vel > 0:
                        open_on.setdefault(pitch, []).append((when, vel))
                    else:
                        start, v = open_on[pitch].pop(0)
                        self.notes.append((start, pitch, when, v))
                elif status & 0xF0 in (0xA0, 0xB0, 0xD0, 0xE0):
                    at += 2
                elif status & 0xF0 == 0xC0:
                    at += 1
                elif status in (0xF0, 0xF7):
                    at += 1 + body[at]
                else:
                    self.unknown_status = status
        self.notes.sort(key=lambda n: (n[0], n[2], n[1]))
        self.meters.sort(key=lambda m: m[0])
        for pitch, q in open_on.items():
            assert not q, "unmatched note-on pitch %d" % pitch


class Audit:
    def __init__(self):
        self.checks = []
        self.ok = True

    def check(self, cid, passed, detail):
        self.checks.append(dict(id=cid, result="PASS" if passed else "FAIL",
                                detail=detail))
        if not passed:
            self.ok = False
        return passed


def expected_notes(entry):
    """Expected sounding notes (start_tick, pitch, end_tick) derived from
    the readings: shift so the first bar starts at tick 0, skip grace
    notes, merge same-pitch tie groups."""
    bars = entry["bars"]
    all_notes = []
    idx = 0
    for bar in bars:
        for n in bar["notes"]:
            all_notes.append(dict(i=idx, bar=bar["index"], onset=Q(n["onset"]),
                                  dur=Q(n["dur"]), deg=n["degree"],
                                  oct=n["octave"], acc=n.get("accidental")))
            idx += 1
    grace = set(entry.get("grace_notes") or [])

    # readings self-consistency (stop conditions)
    sums = {}
    for n in all_notes:
        sums[n["bar"]] = sums.get(n["bar"], Fraction(0)) + n["dur"]
    for bar in bars:
        tot = sums.get(bar["index"], Fraction(0))
        for r in bar.get("rests") or []:
            tot += Q(r["dur"])
        assert tot == Q(bar["beats"]), \
            "bar %s notes+rests %s != beats %s" % (bar["index"], tot, bar["beats"])
        assert bar["index"] not in grace or True

    def pitch(n):
        if entry["key_note_midi"] is None:
            return GM_NOTE
        p = int(entry["key_note_midi"]) + SEMIS[n["deg"]] + 12 * int(n["oct"])
        if n["acc"] is not None:
            p += ACC[n["acc"]]
        return p

    link = {}   # tie endpoints -> group buckets
    for a, b in entry.get("ties") or []:
        assert a not in grace and b not in grace, "tie touches grace note"
        link.setdefault(a, set()).add(b)
        link.setdefault(b, set()).add(a)
    seen = set()
    out = []
    for n in all_notes:
        if n["i"] in seen or n["i"] in grace:
            continue
        grp = [n]
        seen.add(n["i"])
        frontier = list(link.get(n["i"], []))
        while frontier:
            m = all_notes[frontier.pop()]
            if m["i"] in seen:
                continue
            seen.add(m["i"])
            grp.append(m)
            frontier.extend(link.get(m["i"], []))
        assert len({pitch(g) for g in grp}) == 1, "tie group differing pitch"
        grp.sort(key=lambda g: g["onset"])
        at = grp[0]["onset"]
        for g in grp:
            assert g["onset"] == at, "tie group not contiguous"
            at += g["dur"]
        out.append((grp[0]["onset"], pitch(grp[0]), sum((g["dur"] for g in grp), Fraction(0))))
    # shift: readings origin = first note onset; MIDI tick 0 = first bar
    leading = [Q(r["onset"]) for bar in bars for r in bar.get("rests") or []]
    leading += [o for o, _p, _d in out]
    origin = min(leading)
    base = origin if origin < 0 else Fraction(0)
    out2 = [(ticks(o - base), p, ticks(o - base + d)) for o, p, d in out]
    out2.sort()
    return out2, base, len(all_notes), len(grace), len(entry.get("ties") or [])


def expected_meters(entry):
    evs = []
    prev = None
    at = Fraction(0)
    for k, bar in enumerate(entry["bars"]):
        m = meter_pair(bar["meter"])
        if k == 0 or m != prev:
            evs.append((ticks(at), m[0], m[1]))
        prev = m
        at += Q(bar["beats"])
    return evs, ticks(at)


def pickup_beats_text(value: Fraction) -> str:
    """Independent shortest-exact-decimal rendering of the pickup beats
    (must equal the builder convention VIT_PICKUP_BEATS=<n>): minimal
    decimal places k with value*10**k integral, trailing zeros stripped."""
    assert value >= 0, "negative pickup beats %s" % value
    if value.denominator == 1:
        return str(value.numerator)
    k = 0
    while (value * 10 ** k).denominator != 1:
        k += 1
        assert k <= 12, "no finite decimal form for %s" % value
    scaled = int(value * 10 ** k)
    digits = str(scaled).rjust(k + 1, "0")
    return (digits[:-k] + "." + digits[-k:]).rstrip("0").rstrip(".")


def expected_pickup_marker(entry):
    """Exact marker text a pickup:true first bar must carry at tick 0;
    None when the entry has no pickup (then the file must carry no
    VIT_PICKUP_BEATS= marker at all)."""
    first = entry["bars"][0]
    if first.get("pickup"):
        return PICKUP_PREFIX + pickup_beats_text(Q(first["beats"]))
    return None


def audit_pickup_marker(entry, v2: Smf, a: Audit):
    eid = entry["id"]
    want_text = expected_pickup_marker(entry)
    got = [(t, text) for t, text in v2.markers if text.startswith(PICKUP_PREFIX)]
    if want_text is None:
        a.check(eid + ".pickup_marker", not got,
                "non-pickup entry: no VIT_PICKUP_BEATS= marker allowed, got %r"
                % (got,))
        return
    ok = len(got) == 1 and got[0][0] == 0 and got[0][1] == want_text
    a.check(eid + ".pickup_marker", ok,
            "pickup markers %r vs expected [(0, %r)]" % (got, want_text))


def audit_entry(entry, item, v2: Smf, src: Smf, a: Audit):
    eid = entry["id"]
    out_rel = item["file"][:-4] + "_v2.mid"
    exp_notes, base, n_read, n_grace, n_ties = expected_notes(entry)
    exp_meters, exp_eot = expected_meters(entry)
    want_ch = GM_CH if entry["key_note_midi"] is None else 0
    src_vels = {v for _s, _p, _e, v in src.notes}
    want_vel = next(iter(src_vels)) if len(src_vels) == 1 else VEL_FALLBACK

    a.check(eid + ".file_format", (v2.format, v2.ppq) == (0, 480),
            "format=%r ppq=%r (want 0/480)" % (v2.format, v2.ppq))
    got_meters = [(t, n, d) for t, n, d in v2.meters]
    a.check(eid + ".meter_events", got_meters == exp_meters,
            "FF58 %r vs readings %r" % (got_meters, exp_meters))
    audit_pickup_marker(entry, v2, a)
    a.check(eid + ".tempo_along_v1", v2.tempo_us == src.tempo_us,
            "tempo_us %r vs v1 %r" % (v2.tempo_us, src.tempo_us))
    a.check(eid + ".channel_along_v1", v2.channels == {want_ch} == src.channels,
            "channels %r (want {%d}, v1 %r)" % (v2.channels, want_ch, src.channels))
    vels = {v for _s, _p, _e, v in v2.notes}
    a.check(eid + ".velocity_along_v1", vels == {want_vel},
            "on-velocities %r (want {%d}, v1 %r)" % (vels, want_vel, src_vels))
    got_notes = [(s, p, e) for s, p, e, _v in v2.notes]
    a.check(eid + ".note_by_note_vs_readings", got_notes == exp_notes,
            "%d notes vs readings (%d readings notes, %d grace skipped, "
            "%d ties merged, shift %s beats)" % (len(got_notes), n_read,
                                                 n_grace, n_ties, str(-base) if base else "0"))
    seen = {}
    for s, p, _e in got_notes:
        seen[(s, p)] = seen.get((s, p), 0) + 1
    coll = sorted(t for t, c in seen.items() if c > 1)
    a.check(eid + ".no_same_tick_same_pitch", not coll, "collisions=%r" % (coll,))
    spans = {}
    for s, p, e in got_notes:
        spans.setdefault(p, []).append((s, e))
    ov = []
    for p, lst in spans.items():
        lst.sort()
        for (s1, e1), (s2, _e2) in zip(lst, lst[1:]):
            if s2 < e1:
                ov.append((p, s1, s2))
    a.check(eid + ".no_same_pitch_overlap", not ov, "overlaps=%r" % (ov,))
    a.check(eid + ".eot_total_beats", v2.eot == exp_eot,
            "eot=%r ticks vs readings total %r" % (v2.eot, exp_eot))
    # empty-bar check over the ACTUAL midi: pickup bars exempt
    bounds = []
    at = Fraction(0)
    for bar in entry["bars"]:
        bounds.append((bar, at, at + Q(bar["beats"])))
        at += Q(bar["beats"])
    empty = []
    for bar, lo, hi in bounds:
        if bar.get("pickup"):
            continue
        lo_t, hi_t = ticks(lo), ticks(hi)
        if not any(lo_t <= s < hi_t for s, _p, _e, _v in v2.notes):
            empty.append(bar["index"])
    a.check(eid + ".no_empty_bar", not empty, "empty bars=%r" % (empty,))


def main() -> int:
    catalog = {it["id"]: it for it in
               yaml.safe_load(open(CATALOG, encoding="utf-8"))["items"]}
    readings = yaml.safe_load(open(READINGS, encoding="utf-8"))["entries"]
    a = Audit()
    entries_report = []
    note_counts = {}
    for entry in readings:
        eid = entry["id"]
        item = catalog[eid]
        v2_path = os.path.join(UNIT, item["file"][:-4] + "_v2.mid")
        src_path = os.path.join(UNIT, item["file"])
        try:
            v2 = Smf(v2_path)
            src = Smf(src_path)
            note_counts[eid] = len(v2.notes)
            pre = a.check(eid + ".parse", v2.unknown_status is None,
                          "v2 %s parsed (unknown_status=%r)" % (
                              os.path.basename(v2_path), v2.unknown_status))
            if pre:
                audit_entry(entry, item, v2, src, a)
        except Exception as exc:  # noqa: BLE001 -- audit finding, not a crash
            a.check(eid + ".exception", False, "%r" % (exc,))
        entry_checks = [c for c in a.checks if c["id"].startswith(eid + ".")]
        entries_report.append(dict(
            id=eid, file=os.path.relpath(v2_path, ROOT).replace("\\", "/"),
            n_notes_midi=note_counts.get(eid),
            checks=entry_checks,
            result="PASS" if all(c["result"] == "PASS" for c in entry_checks) else "FAIL",
        ))
    report = dict(
        schema="vit.lesson_rebuild_488.verification.v0",
        readings="coord/runs/LESSON-READINGS-1/readings.yaml",
        builder="coord/lesson-designs/music-creation-unit2/tools/build_from_readings.py",
        entries=entries_report,
        result="PASS" if a.ok else "FAIL",
    )
    os.makedirs(RUNS, exist_ok=True)
    out = os.path.join(RUNS, "verification.json")
    with open(out, "w", encoding="utf-8", newline="\n") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
        f.write("\n")
    for e in entries_report:
        n_notes = None
        for c in e["checks"]:
            if c["id"].endswith(".note_by_note_vs_readings"):
                n_notes = c["detail"].split(" notes ")[0]
        print("[%s] %s (%s notes, %d checks)"
              % (e["result"], e["id"], n_notes, len(e["checks"])))
    print("VERIFY:", report["result"])
    print("WROTE", os.path.relpath(out, ROOT).replace("\\", "/"))
    return 0 if a.ok else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:  # noqa: BLE001
        print("VERIFY: FAIL (exception) -- %r" % (exc,))
        sys.exit(1)
