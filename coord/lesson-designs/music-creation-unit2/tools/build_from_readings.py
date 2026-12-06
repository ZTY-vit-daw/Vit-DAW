# -*- coding: utf-8 -*-
"""488 LESSON-REBUILD-1: build the 14 example MIDIs from the accepted 483
page readings (coord/runs/LESSON-READINGS-1/readings.yaml, read-only).

Zero-stack card: no VitApp/Godot/agent, no LLM, no build step.  The script
reads the readings, the catalog and the 14 source fixtures (all read-only)
and writes exactly 14 NEW *_v2.mid files into assets/midi/ plus a build
manifest into coord/runs/LESSON-REBUILD-1/.  It never modifies an existing
MIDI, script or catalog.

Rules (card 488 goal 1):
  pitch    = key_note_midi + semitone(degree 1..7 -> 0,2,4,5,7,9,11)
             + 12*octave + accidental(sharp +1 / flat -1);
             X-scores (key_note_midi null) -> GM percussion, channel 10
             (0-based 9), note 37.
  time     onset/dur in quarter-note beats, carried as exact Fractions;
             MIDI tick 0 = the FIRST bar start (pickup bar included);
             readings origin = the first NOTE, so a rest before the first
             note (negative onset) shifts everything by |min onset| beats
             so the pickup bar begins at tick 0 (supervisor ruling);
             tick = beats * 480, asserted exact (no silent rounding).
  grace    dur == 0 notes are NOT encoded (counted in the manifest).
  ties     same-pitch tie pairs merge into one sounding note (durs add);
             differing tie-end pitches are a readings contradiction ->
             BuildError (card stop condition).
  meter    FF58 at tick 0 (first bar), then at every later bar start whose
             meter differs from the previous bar's.
  tempo /  along the ORIGINAL entry's fixture.  The 14 catalog entries
  channel  carry no demo_tempo_bpm/instrument_hint fields, so the source
  velocity file's FF51 tempo, note channel and note-on velocity are the
             "原条目" values; velocity falls back to 80 only if the source
             has no uniform note-on velocity (reported in the manifest).
  pickup   the pickup bar is written at its full reading beats from 0;
             when the first bar carries pickup: true, tick 0 additionally
             gets one marker meta 0x06 whose text is exactly
             `VIT_PICKUP_BEATS=<n>` — n = that bar's beats, shortest exact
             decimal (491 MATERIAL-PICKUP-GO-1 supervisor convention).
             Entries without a pickup write no such marker.
  output   deterministic: same readings -> byte-identical files (no
             timestamps, no dict-order iteration; every emitted list is
             explicitly sorted or follows the YAML list order).

Independent audit lives in tools/verify_from_readings.py (zero shared code
with this file).
"""

from __future__ import annotations

import hashlib
import json
import os
import struct
import sys
from fractions import Fraction

import yaml

PPQ = 480
SEMIS = {1: 0, 2: 2, 3: 4, 4: 5, 5: 7, 6: 9, 7: 11}
ACCIDENTAL_SEMI = {"sharp": 1, "flat": -1}
GM_RHYTHM_CHANNEL = 9   # GM channel 10, 0-based
GM_RHYTHM_PITCH = 37
VEL_FALLBACK = 80

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
BASE = os.path.join(ROOT, "coord", "lesson-designs", "music-creation-unit2")
MIDI_DIR = os.path.join(BASE, "assets", "midi")
CATALOG = os.path.join(BASE, "assets", "catalog.yaml")
READINGS = os.path.join(ROOT, "coord", "runs", "LESSON-READINGS-1", "readings.yaml")
RUNS = os.path.join(ROOT, "coord", "runs", "LESSON-REBUILD-1")


class BuildError(Exception):
    pass


def F(value):
    """Exact beat value: int / float / "p/q" / decimal string -> Fraction."""
    if isinstance(value, Fraction):
        return value
    if isinstance(value, int):
        return Fraction(value)
    if isinstance(value, str):
        return Fraction(value)
    if isinstance(value, float):
        return Fraction(value)  # readings floats are exact dyadics (0.5/0.25/0.75)
    raise BuildError("non-numeric beat value %r" % (value,))


def beats_ticks(beats: Fraction, what: str) -> int:
    t = beats * PPQ
    if t.denominator != 1:
        raise BuildError("non-integer tick for %s: %s beats" % (what, beats))
    return int(t)


def parse_meter(text: str) -> tuple:
    parts = str(text).split("/")
    if len(parts) != 2:
        raise BuildError("bad meter %r" % text)
    num, den = int(parts[0]), int(parts[1])
    log2 = {1: 0, 2: 1, 4: 2, 8: 3, 16: 4, 32: 5, 64: 6}
    if den not in log2:
        raise BuildError("unsupported meter denominator %r" % text)
    return num, den, log2[den]


def read_source_meta(path: str) -> dict:
    """Tempo / channel / uniform on-velocity / eot of a source fixture."""
    data = open(path, "rb").read()
    if data[:4] != b"MThd" or len(data) < 14:
        raise BuildError("bad SMF header: %s" % path)
    fmt, ntrk, div = struct.unpack(">HHH", data[8:14])
    pos = 14
    tempo_us = None
    channel = None
    on_vels = set()
    eot = None
    for _ in range(ntrk):
        tlen = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + tlen]
        pos += 8 + tlen
        i = 0
        tick = 0
        run = None
        while i < len(body):
            delta = 0
            while True:
                b = body[i]
                i += 1
                delta = (delta << 7) | (b & 0x7F)
                if not b & 0x80:
                    break
            tick += delta
            st = body[i]
            if st & 0x80:
                run = st
                i += 1
            else:
                st = run
            if st == 0xFF:
                mt, ln = body[i], body[i + 1]
                payload = body[i + 2:i + 2 + ln]
                i += 2 + ln
                if mt == 0x51:
                    tempo_us = int.from_bytes(payload, "big")
                elif mt == 0x2F:
                    eot = tick
            elif st & 0xF0 in (0x90, 0x80):
                _note, vel = body[i], body[i + 1]
                i += 2
                if channel is None:
                    channel = st & 0x0F
                if st & 0xF0 == 0x90 and vel > 0:
                    on_vels.add(vel)
            elif st & 0xF0 in (0xA0, 0xB0, 0xD0, 0xE0):
                i += 2
            elif st & 0xF0 == 0xC0:
                i += 1
            elif st in (0xF0, 0xF7):
                i += 1 + body[i]
            else:
                raise BuildError("unhandled status 0x%02x in %s" % (st, path))
    if tempo_us is None or channel is None or eot is None:
        raise BuildError("missing tempo/channel/EOT in %s" % path)
    uniform = len(on_vels) == 1
    velocity = next(iter(on_vels)) if uniform else VEL_FALLBACK
    return dict(fmt=fmt, ppq=div, tempo_us=tempo_us, channel=channel,
                velocity=velocity, velocity_uniform=uniform, eot=eot)


def entry_notes(entry: dict) -> list:
    out = []
    idx = 0
    for bar in entry["bars"]:
        for n in bar.get("notes") or []:
            out.append(dict(idx=idx, bar=bar["index"], onset=F(n["onset"]),
                            dur=F(n["dur"]), degree=n["degree"],
                            octave=n["octave"], accidental=n.get("accidental")))
            idx += 1
    return out


def note_pitch(entry: dict, n: dict) -> int:
    if entry.get("key_note_midi") is None:
        return GM_RHYTHM_PITCH
    if n["degree"] not in SEMIS:
        raise BuildError("%s: degree %r out of 1..7" % (entry["id"], n["degree"]))
    semi = SEMIS[n["degree"]] + 12 * int(n["octave"])
    if n["accidental"] is not None:
        if n["accidental"] not in ACCIDENTAL_SEMI:
            raise BuildError("%s: unknown accidental %r" % (entry["id"], n["accidental"]))
        semi += ACCIDENTAL_SEMI[n["accidental"]]
    return int(entry["key_note_midi"]) + semi


def check_bars(entry: dict, notes: list) -> None:
    """Readings self-consistency: every bar's notes+rests sum to its beats;
    grace notes have dur 0; every note/rest onset lies inside its own bar
    window (bar 0 starts at the minimal onset).  Violations are card stop
    conditions (readings contradictions)."""
    grace = set(entry.get("grace_notes") or [])
    by_bar = {}
    for n in notes:
        by_bar.setdefault(n["bar"], []).append(n)
        if n["idx"] in grace and n["dur"] != 0:
            raise BuildError("%s: grace note %d has dur %s" % (entry["id"], n["idx"], n["dur"]))
    for bar in entry["bars"]:
        bidx = bar["index"]
        total = sum((n["dur"] for n in by_bar.get(bidx, [])), Fraction(0))
        total += sum((F(r["dur"]) for r in bar.get("rests") or []), Fraction(0))
        if total != F(bar["beats"]):
            raise BuildError("%s: bar %s notes+rests=%s != beats=%s"
                             % (entry["id"], bidx, total, bar["beats"]))
    onsets = [n["onset"] for n in notes]
    onsets += [F(r["onset"]) for bar in entry["bars"] for r in bar.get("rests") or []]
    base = min(onsets)
    cum = Fraction(0)
    for bar in entry["bars"]:
        lo = base + cum
        hi = lo + F(bar["beats"])
        for n in by_bar.get(bar["index"], []):
            if not (lo <= n["onset"] < hi):
                raise BuildError("%s: note %d onset %s outside bar %s window [%s,%s)"
                                 % (entry["id"], n["idx"], n["onset"], bar["index"], lo, hi))
        for r in bar.get("rests") or []:
            ro = F(r["onset"])
            if not (lo <= ro < hi):
                raise BuildError("%s: rest onset %s outside bar %s window [%s,%s)"
                                 % (entry["id"], ro, bar["index"], lo, hi))
        cum += F(bar["beats"])


def leading_shift(entry: dict, notes: list) -> Fraction:
    """Readings origin = first note; MIDI tick 0 = first bar start."""
    onsets = [n["onset"] for n in notes]
    onsets += [F(r["onset"]) for bar in entry["bars"] for r in bar.get("rests") or []]
    m = min(onsets)
    return -m if m < 0 else Fraction(0)


def merge_ties(entry: dict, notes: list) -> list:
    """Merge tie-connected same-pitch groups into single sounding notes."""
    grace = set(entry.get("grace_notes") or [])
    parent = {n["idx"]: n["idx"] for n in notes}

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    for a, b in entry.get("ties") or []:
        if a not in parent or b not in parent:
            raise BuildError("%s: tie endpoint %s out of range" % (entry["id"], (a, b)))
        if a in grace or b in grace:
            raise BuildError("%s: tie touches grace note" % entry["id"])
        ra, rb = find(a), find(b)
        if ra != rb:
            parent[max(ra, rb)] = min(ra, rb)
    groups = {}
    for n in notes:
        groups.setdefault(find(n["idx"]), []).append(n)
    merged = []
    for root in sorted(groups):
        grp = sorted(groups[root], key=lambda n: (n["onset"], n["idx"]))
        pitches = {note_pitch(entry, n) for n in grp}
        if len(pitches) != 1:
            raise BuildError("%s: tie group %s has differing pitches %r (readings contradiction)"
                             % (entry["id"], [n["idx"] for n in grp], sorted(pitches)))
        cur = grp[0]["onset"]
        total = Fraction(0)
        for n in grp:
            if n["onset"] != cur:
                raise BuildError("%s: tie group not contiguous at note %d" % (entry["id"], n["idx"]))
            total += n["dur"]
            cur += n["dur"]
        merged.append(dict(onset=grp[0]["onset"], dur=total, pitch=pitches.pop(),
                           members=[n["idx"] for n in grp]))
    # dur==0 grace notes are not encoded into the MIDI (card goal 1)
    merged = [m for m in merged if not grace.intersection(m["members"])]
    merged.sort(key=lambda m: (m["onset"], m["pitch"]))
    return merged


def format_pickup_beats(value: Fraction) -> str:
    """Shortest exact decimal text for the pickup marker value (card 491:
    四分音符=1 拍，可有小数，按最短精确写法，例如 0.5).  Fail-closed on
    negative values or values with no finite decimal form."""
    if value < 0:
        raise BuildError("pickup beats %s is negative" % value)
    if value.denominator == 1:
        return str(value.numerator)
    d = value.denominator
    twos = 0
    while d % 2 == 0:
        d //= 2
        twos += 1
    fives = 0
    while d % 5 == 0:
        d //= 5
        fives += 1
    if d != 1:
        raise BuildError("pickup beats %s has no finite decimal form" % value)
    # value = scaled / 10**k with minimal k (max of the 2- and 5-exponents)
    k = max(twos, fives)
    scaled = value.numerator * (2 ** (k - twos)) * (5 ** (k - fives))
    digits = str(scaled).rjust(k + 1, "0")
    return (digits[:-k] + "." + digits[-k:]).rstrip("0").rstrip(".")


def meter_events(entry: dict) -> list:
    """(tick, (num, den)) list; tick 0 always carries the first bar meter;
    later bar starts only when the meter changes vs the previous bar."""
    events = []
    prev = None
    start = Fraction(0)
    for k, bar in enumerate(entry["bars"]):
        num, den, _exp = parse_meter(bar["meter"])
        tick = beats_ticks(start, "bar %s start" % bar["index"])
        if k == 0 or (num, den) != prev:
            events.append((tick, (num, den)))
        prev = (num, den)
        start += F(bar["beats"])
    return events


def vlq(n: int) -> bytes:
    out = bytearray([n & 0x7F])
    n >>= 7
    while n:
        out.insert(0, 0x80 | (n & 0x7F))
        n >>= 7
    return bytes(out)


def write_smf(path, notes_ticks, meters, tempo_us, ppq, name, eot_tick,
              channel, velocity, pickup_text=None) -> int:
    """Format-0 writer; meta events precede notes at the same tick.
    pickup_text (VIT_PICKUP_BEATS=...) is written as a marker meta 0x06 at
    tick 0 when given (card 491); None writes no marker."""
    flat = []
    for t, m in meters:
        flat.append((t, 0, ("m58", m)))
    flat.append((0, 0, ("m51", tempo_us)))
    if pickup_text is not None:
        flat.append((0, 0, ("m06", pickup_text)))
    for tick, pitch, end in notes_ticks:
        flat.append((tick, 1, ("on", pitch)))
        flat.append((end, 0, ("off", pitch)))
    flat.sort(key=lambda e: (e[0], e[1]))
    body = bytearray()
    body += vlq(0) + b"\xff\x03" + vlq(len(name.encode("utf-8"))) + name.encode("utf-8")
    cur = 0
    for tick, _prio, payload in flat:
        if payload[0] == "m58":
            num, den, exp = payload[1]
            body += vlq(tick - cur) + bytes([0xFF, 0x58, 0x04, num, exp, 24, 8])
        elif payload[0] == "m51":
            body += vlq(tick - cur) + bytes([0xFF, 0x51, 0x03]) + struct.pack(">I", payload[1])[1:]
        elif payload[0] == "m06":
            text = payload[1].encode("utf-8")
            body += vlq(tick - cur) + b"\xff\x06" + vlq(len(text)) + text
        elif payload[0] == "on":
            body += vlq(tick - cur) + bytes([0x90 | channel, payload[1], velocity])
        else:
            body += vlq(tick - cur) + bytes([0x80 | channel, payload[1], 0])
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


def build_entry(entry: dict, item: dict) -> dict:
    eid = entry["id"]
    src_rel = item["file"]
    if not src_rel.startswith("assets/midi/") or not src_rel.endswith(".mid"):
        raise BuildError("%s: unexpected catalog file %r" % (eid, src_rel))
    if src_rel.endswith("_v2.mid"):
        raise BuildError("%s: catalog file already points at a v2 asset" % eid)
    out_rel = src_rel[:-4] + "_v2.mid"
    # catalog `file:` paths are relative to music-creation-unit2/ (same
    # convention as tools/lint_lesson_catalog_midi.py)
    src_path = os.path.join(BASE, src_rel)
    out_path = os.path.join(BASE, out_rel)
    meta = read_source_meta(src_path)

    expected_channel = GM_RHYTHM_CHANNEL if entry.get("key_note_midi") is None else 0
    if meta["channel"] != expected_channel:
        raise BuildError("%s: source channel %d != expected %d"
                         % (eid, meta["channel"], expected_channel))

    notes = entry_notes(entry)
    grace = set(entry.get("grace_notes") or [])
    check_bars(entry, notes)
    shift = leading_shift(entry, notes)
    merged = merge_ties(entry, notes)
    if len(merged) != len(notes) - len(grace) - len(entry.get("ties") or []):
        raise BuildError("%s: merge accounting mismatch" % eid)

    notes_ticks = []
    for m in merged:
        start = beats_ticks(m["onset"] + shift, "%s note onset" % eid)
        dur = beats_ticks(m["dur"], "%s note dur" % eid)
        notes_ticks.append((start, m["pitch"], start + dur))
    notes_ticks.sort()
    # no same-tick same-pitch sounding notes
    seen = {}
    for s, p, _e in notes_ticks:
        seen[(s, p)] = seen.get((s, p), 0) + 1
    dup = sorted(t for t, c in seen.items() if c > 1)
    if dup:
        raise BuildError("%s: same-tick same-pitch notes at %r" % (eid, dup))

    meters = []
    for tick, (num, den) in meter_events(entry):
        meters.append((tick, (num, den, {1: 0, 2: 1, 4: 2, 8: 3, 16: 4, 32: 5, 64: 6}[den])))
    total_beats = sum((F(b["beats"]) for b in entry["bars"]), Fraction(0))
    eot = beats_ticks(total_beats, "%s EOT" % eid)

    seen_meters = []
    for b in entry["bars"]:
        if b["meter"] not in seen_meters:
            seen_meters.append(b["meter"])
    bpm = round(60_000_000 / meta["tempo_us"])
    name = "488 LESSON-REBUILD-1 %s v2 (readings remake, %s, %d BPM)" % (
        eid, "+".join(seen_meters), bpm)
    pickup = F(entry["bars"][0]["beats"]) if entry["bars"][0].get("pickup") else Fraction(0)
    pickup_text = ("VIT_PICKUP_BEATS=" + format_pickup_beats(pickup)) if pickup else None
    size = write_smf(out_path, notes_ticks, meters, meta["tempo_us"], PPQ,
                     name, eot, meta["channel"], meta["velocity"],
                     pickup_text=pickup_text)
    return dict(
        id=eid,
        out=os.path.relpath(out_path, ROOT).replace("\\", "/"),
        src=os.path.relpath(src_path, ROOT).replace("\\", "/"),
        out_sha256=sha256(out_path), bytes=size,
        n_readings_notes=len(notes), n_midi_notes=len(notes_ticks),
        n_grace_skipped=len(grace), n_tie_merges=len(entry.get("ties") or []),
        pickup_beats=str(pickup), shift_beats=str(shift),
        total_beats=str(total_beats), eot_tick=eot,
        meters=["%d/%d@%d" % (num, den, tick) for tick, (num, den) in meter_events(entry)],
        tempo_bpm=bpm, channel=meta["channel"], velocity=meta["velocity"],
        velocity_fallback=not meta["velocity_uniform"],
    )


def main() -> int:
    catalog_doc = yaml.safe_load(open(CATALOG, encoding="utf-8"))
    by_id = {}
    for item in catalog_doc["items"]:
        if item["id"] in by_id:
            raise BuildError("duplicate catalog id %s" % item["id"])
        by_id[item["id"]] = item
    readings_doc = yaml.safe_load(open(READINGS, encoding="utf-8"))
    manifest = dict(
        schema="vit.lesson_rebuild_488.build.v0",
        readings="coord/runs/LESSON-READINGS-1/readings.yaml",
        ppq=PPQ, jobs=[],
    )
    for entry in readings_doc["entries"]:
        eid = entry["id"]
        item = by_id.get(eid)
        if item is None:
            raise BuildError("no catalog entry for readings id %s" % eid)
        r = build_entry(entry, item)
        manifest["jobs"].append(r)
        print("BUILT[%s] %s (%d bytes, %d notes; ties merged %d, grace skipped %d)"
              % (eid, r["out"], r["bytes"], r["n_midi_notes"],
                 r["n_tie_merges"], r["n_grace_skipped"]))
    os.makedirs(RUNS, exist_ok=True)
    out = os.path.join(RUNS, "build_manifest.json")
    with open(out, "w", encoding="utf-8", newline="\n") as f:
        json.dump(manifest, f, ensure_ascii=False, indent=2)
        f.write("\n")
    print("MANIFEST %s" % os.path.relpath(out, ROOT).replace("\\", "/"))
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except BuildError as exc:
        print("BUILD FAIL: %s" % exc)
        sys.exit(1)
