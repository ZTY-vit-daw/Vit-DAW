#!/usr/bin/env python3
"""513 LESSON-RENDER-MATERIALS-1 leg driver, extended by 589 LESSON-RHYTHM-AUDIO-1:
listening-render rig for the 21 checked lesson materials (513's 19 + 589's two
rhythm-audition additions: rhythm-even and the practice-3 reference rhythm).
Zero-LLM kernel ZMQ client; NEVER boots or stops the stack — the lifecycle
owner is scripts/run_lesson_render_materials.ps1, the 472
run_stackleg_preset_tempo_smoke.ps1 sibling pattern).

Per material (card target 1 order: new_project -> import_midi_to_track ->
meter/pickup audit -> neutral melody timbre -> start_render):
  1. new_project + save_as_project into the run's projects/ dir (run-dir
     project per the card).
  2. set_time_signature_table + set_tempo mirroring the material's OWN SMF
     reading (FF58 meter events / FF51 tempo), cross-checked against the
     482/488 build manifests and catalog.yaml BEFORE anything is written.
  3. add_track + import_midi_to_track(file_path, start_time_beats=0).
  4. Audit get_project_state music_context (meter table sequence + tempo_bpm)
     against the material reading; audit get_midi_clip_notes count/first-note
     against the SMF (import fidelity) and the catalog pickup_beats (弱起:
     pickup==0 -> first note at beat 0; pickup>0 -> first note strictly inside
     the pickup bar). The kernel bar grid has no pickup-bar representation
     (manifest w01_seam field_map note), so bar numbering after a pickup bar
     differs from the textbook numbering by construction — the METER VALUES
     are what music_context must match. Any material-side inconsistency =
     material_defect: the item is marked 待修 in LISTENING-SHEET.md and
     skipped (card stop condition), the remaining materials still render.
  5. Mount Surge XT (identifier VST3-Surge XT-1e1bcfb-190e4fbd; dynamic
     needle fallback) and write the 10 soft-keys params of the melody-drum-v1
     template's Surge lineage state (384 legD capture, readback-verified
     1e-3) — uniform neutral melody timbre for all 21; the listening judges
     pitch/rhythm, not timbre (card). Rhythm-only files carry a placeholder
     pitch C4 (MIDI 60, 589 LESSON-RHYTHM-AUDIO-1) and render through the
     same timbre.
  6. start_render -> LISTENING/<id>.wav (16-bit) -> peak/RMS verdict with the
     309/466 thresholds + sha256.
Products (under --card-dir = coord/runs/LESSON-RENDER-MATERIALS-1/):
  LISTENING/<id>.wav, LISTENING-SHEET.md (听核留白列「可用／要改／备注」),
  HASH-MANIFEST.json (MIDI + wav sha256), plus per-run artifacts under
  --artifacts-dir (lesson_render_report.json, projects/<id>.vit).

Failure classes (AGENTS §8, declared before execution):
  material_defect        SMF parse failure / meter or tempo or pickup or note
                         count inconsistent with the manifests+catalog
                         reading -> item 待修, skipped, matrix CONTINUES.
  render_pipeline_defect stack healthy but mount/param/import-fidelity/
                         context-verify/render/silent-wav failed for this
                         item -> item skipped, matrix continues; the SAME
                         failure class hitting the SAME deterministic phase
                         twice in one run -> stop-loss: abort the remaining
                         materials, keep artifacts, exit 4 (AGENTS §8 两败止损).
  environment            ZMQ transport failure / kernel unreachable /
                         project-lifecycle (new_project/save_as/add_track)
                         failure -> abort run, exit 2.
Exit codes: 0 all 21 rendered NON-SILENT with all audits green; 2 environment;
4 defects present (report distinguishes material_defect vs
render_pipeline_defect vs stop_loss_triggered).

Runs: 1 full attempt per invocation (budget: at most 1 rebuild re-attempt for
a classified environment interruption only; never rerun functional or defect
outcomes to pass). LLM budget: ZERO (kernel ZMQ only; no chat, no /agent/invoke).

Modes:
  --self-check : read-only material audit (SMF vs manifests vs catalog),
                 prints the 21-row table, NO kernel, NO ZMQ, NO writes,
                 NO confirm gate. Exit 0 = material chain consistent.
  default      : real render; requires VIT_LESSON_RENDER_CONFIRM=1.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import struct
import sys
import time
import wave
from fractions import Fraction
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

# ---------------------------------------------------------------------------
# constants

SURGE_IDENTIFIER = "VST3-Surge XT-1e1bcfb-190e4fbd"
SURGE_NEEDLE = "surge xt"
RENDER_WAIT_SEC = 240.0
NON_SILENCE_THRESHOLD = 500      # max |sample| out of int16 full scale (309/466 contract)
NON_SILENCE_RMS_THRESHOLD = 20.0
READBACK_TOLERANCE = 1e-3        # 459/384 typed-write discipline
TEMPO_TOLERANCE_BPM = 0.5        # catalog demo_tempo_bpm is an int; MIDI FF51 is authoritative
CONTEXT_TEMPO_TOLERANCE_BPM = 0.05

EXIT_ALL_GREEN = 0
EXIT_ENV = 2
EXIT_DEFECT = 4

# 384 legD soft-keys craft state (melody_voice of templates/melody-drum-v1;
# verbatim from coord/runs/SRC-PRESET-AGENT-1/legD_stack_20261116_2230/
# capture_craft_states.py SOFT_KEYS_PARAMS).
SOFT_KEYS_PARAMS: List[Tuple[str, str, float]] = [
    ("371918428", "A Osc 2 Volume", 0.0),
    ("371918429", "A Osc 3 Volume", 0.0),
    ("1788975242", "A Ring Modulation 1x2 Volume", 0.0),
    ("1788975274", "A Ring Modulation 2x3 Volume", 0.0),
    ("954746817", "A Noise Volume", 0.0),
    ("1945359057", "A Filter 1 Cutoff", 0.38),
    ("8095466", "A Filter 1 Resonance", 0.12),
    ("874858726", "A Amp EG Sustain", 0.55),
    ("1669861066", "A Amp EG Release", 0.35),
    ("1298982072", "A Volume", 0.75),
]

# The 21 materials: 482 LESSON-MATERIAL-FIX-1 five + 488 LESSON-REBUILD-1
# fourteen + 589 LESSON-RHYTHM-AUDIO-1 two (rhythm-even + practice-3 reference
# rhythm; both originally missing renderable wavs for the Audition Preview).
MATERIAL_SOURCES: Dict[str, str] = {
    # 482 five
    "pitch-repeat-v2": "482",
    "pitch-step-up-v2": "482",
    "contour-flat-v2": "482",
    "rhythm-long-short-v2": "482",
    "pitch-repeat-lieshimuqian": "482",
    # 488 fourteen
    "pitch-step-down-v2": "488",
    "pitch-small-leap-v2": "488",
    "pitch-large-leap-v2": "488",
    "rhythm-short-long-v2": "488",
    "rhythm-syncopation-v2": "488",
    "contour-free-v2": "488",
    "contour-smooth-v2": "488",
    "contour-wave-v2": "488",
    "analysis-huainian-v2": "488",
    "analysis-xiaocao-v2": "488",
    "develop-ornament-v2": "488",
    "develop-rhythm-v2": "488",
    "develop-augment-meter-v2": "488",
    "develop-shift-rhythm-v2": "488",
    # 589 two (audition-plane wav gap; catalog text carries the audit fields)
    "rhythm-even": "589",
    "sanshilipu-first-two-phrases-rhythm": "589",
    # 593 one (practice3 first listen item: 三十里铺 original melody excerpt)
    "reference-sanshilipu-melody-v2": "593",
}

# 589 LESSON-RHYTHM-AUDIO-1: the rhythm-only examples carry one placeholder
# pitch C4 (MIDI note 60) so the staff notation sits on the staff; the render
# only has to sound the rhythm. The audit below fails any note whose pitch is
# not the placeholder — a regression guard on the 589 normalization.
PLACEHOLDER_C4_PITCH = 60
PLACEHOLDER_PITCH_MATERIALS: Dict[str, int] = {
    "rhythm-even": PLACEHOLDER_C4_PITCH,
    "rhythm-long-short-v2": PLACEHOLDER_C4_PITCH,
    "rhythm-short-long-v2": PLACEHOLDER_C4_PITCH,
    "rhythm-syncopation-v2": PLACEHOLDER_C4_PITCH,
    "sanshilipu-first-two-phrases-rhythm": PLACEHOLDER_C4_PITCH,
}


def repo_default() -> Path:
    return Path(__file__).resolve().parents[1]


def lesson_dir(repo: Path) -> Path:
    return repo / "coord" / "lesson-designs" / "music-creation-unit2"


# ---------------------------------------------------------------------------
# SMF parser (self-contained; running status supported; the 488 verifier
# precedent of "自带 SMF 解析" — shares nothing with the generators)


def _read_varlen(data: bytes, pos: int) -> Tuple[int, int]:
    value = 0
    while True:
        if pos >= len(data):
            raise ValueError("variable-length quantity runs past end of chunk")
        b = data[pos]
        pos += 1
        value = (value << 7) | (b & 0x7F)
        if not (b & 0x80):
            return value, pos


def parse_smf(path: Path) -> Dict[str, Any]:
    data = path.read_bytes()
    if len(data) < 14 or data[0:4] != b"MThd":
        raise ValueError("not a Standard MIDI File (missing MThd)")
    fmt = struct.unpack(">H", data[8:10])[0]
    ntrks = struct.unpack(">H", data[10:12])[0]
    division = struct.unpack(">H", data[12:14])[0]
    if division & 0x8000:
        raise ValueError("SMPTE division unsupported (only PPQ)")
    ppq = division
    if ppq <= 0:
        raise ValueError("non-positive PPQ")
    timesigs: List[Dict[str, Any]] = []
    tempos: List[Dict[str, Any]] = []
    notes: List[Dict[str, Any]] = []
    pos = 14
    tracks_seen = 0
    while pos + 8 <= len(data):
        chunk_id = data[pos:pos + 4]
        length = struct.unpack(">I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + length]
        pos += 8 + length
        if chunk_id != b"MTrk":
            continue
        tracks_seen += 1
        tick = 0
        idx = 0
        running_status: Optional[int] = None
        pending: Dict[Tuple[int, int], List[Tuple[int, int]]] = {}
        while idx < len(body):
            delta, idx = _read_varlen(body, idx)
            tick += delta
            if idx >= len(body):
                break
            b = body[idx]
            status: Optional[int] = None
            if b < 0x80:
                status = running_status
            else:
                status = b
                idx += 1
                if status < 0x80:
                    raise ValueError("invalid status byte 0x%02x" % status)
            if status is None:
                raise ValueError("event without status (no running status)")
            if status == 0xFF:
                if idx >= len(body):
                    break
                meta_type = body[idx]
                idx += 1
                meta_len, idx = _read_varlen(body, idx)
                meta = body[idx:idx + meta_len]
                idx += meta_len
                running_status = None
                if meta_type == 0x58 and len(meta) >= 2:
                    timesigs.append({"tick": tick, "numerator": meta[0],
                                     "denominator": 2 ** meta[1]})
                elif meta_type == 0x51 and len(meta) >= 3:
                    us = (meta[0] << 16) | (meta[1] << 8) | meta[2]
                    if us > 0:
                        tempos.append({"tick": tick, "us_per_quarter": us})
                elif meta_type == 0x2F:
                    break
            elif status in (0xF0, 0xF7):
                if idx >= len(body):
                    break
                sysex_len, idx = _read_varlen(body, idx)
                idx += sysex_len
                running_status = None
            else:
                kind = status & 0xF0
                channel = status & 0x0F
                if kind in (0x80, 0x90, 0xA0, 0xB0, 0xE0):
                    if idx + 2 > len(body):
                        break
                    d1 = body[idx]
                    d2 = body[idx + 1]
                    idx += 2
                    running_status = status
                    if kind == 0x90 and d2 > 0:
                        pending.setdefault((channel, d1), []).append((tick, d2))
                    elif kind == 0x80 or (kind == 0x90 and d2 == 0):
                        queue = pending.get((channel, d1))
                        if queue:
                            start_tick, velocity = queue.pop(0)
                            if tick > start_tick:
                                notes.append({"pitch": d1, "velocity": velocity,
                                              "channel": channel,
                                              "start_tick": start_tick,
                                              "end_tick": tick})
                elif kind in (0xC0, 0xD0):
                    if idx + 1 > len(body):
                        break
                    idx += 1
                    running_status = status
                else:
                    raise ValueError("unsupported status 0x%02x" % status)
    timesigs.sort(key=lambda row: row["tick"])
    tempos.sort(key=lambda row: row["tick"])
    notes.sort(key=lambda row: (row["start_tick"], row["pitch"]))
    return {"format": fmt, "declared_tracks": ntrks, "tracks_seen": tracks_seen,
            "ppq": ppq, "timesigs": timesigs, "tempos": tempos, "notes": notes}


def sha256_of(path: Path) -> str:
    digest = hashlib.sha256()
    with open(path, "rb") as handle:
        for block in iter(lambda: handle.read(65536), b""):
            digest.update(block)
    return digest.hexdigest()


def wav_stats(path: Path) -> Dict[str, Any]:
    with wave.open(str(path), "rb") as handle:
        channels = handle.getnchannels()
        width = handle.getsampwidth()
        frames = handle.getnframes()
        raw = handle.readframes(frames)
    if width != 2:
        return {"error": "unexpected sample width %d" % width,
                "channels": channels, "frames": frames}
    count = len(raw) // 2
    samples = struct.unpack("<%dh" % count, raw[: count * 2])
    peak = max(abs(sample) for sample in samples) if samples else 0
    dbfs = round(20 * math.log10(peak / 32768.0), 2) if peak > 0 else -120.0
    square_sum = sum(float(sample) * float(sample) for sample in samples)
    rms = math.sqrt(square_sum / count) if count else 0.0
    rms_dbfs = round(20 * math.log10(rms / 32768.0), 2) if rms > 0 else -120.0
    return {"channels": channels, "frames": frames, "peak_abs": peak,
            "peak_dbfs": dbfs, "rms_abs": round(rms, 2), "rms_dbfs": rms_dbfs}


# ---------------------------------------------------------------------------
# expectation sources: catalog.yaml + 482/488 build manifests


def load_catalog(repo: Path) -> Dict[str, Dict[str, Any]]:
    try:
        import yaml  # PyYAML — same dependency as the 488 catalog update
    except ImportError:
        raise RuntimeError("PyYAML not available (pip install pyyaml)")
    catalog_path = lesson_dir(repo) / "assets" / "catalog.yaml"
    data = yaml.safe_load(catalog_path.read_text(encoding="utf-8"))
    rows: Dict[str, Dict[str, Any]] = {}
    for item in data.get("items", []):
        if isinstance(item, dict) and item.get("id"):
            rows[str(item["id"])] = item
    return rows


def load_manifests(repo: Path) -> Dict[str, Dict[str, Any]]:
    """manifest row keyed by output MIDI filename (basename)."""
    out: Dict[str, Dict[str, Any]] = {}
    for rel in ("coord/runs/LESSON-REBUILD-1/build_manifest.json",
                "coord/runs/LESSON-MATERIAL-FIX-1/build_manifest_482_r3.json"):
        path = repo / rel
        if not path.is_file():
            continue
        data = json.loads(path.read_text(encoding="utf-8"))
        for job in data.get("jobs", []):
            name = Path(str(job.get("out", ""))).name
            if name:
                out[name] = {"manifest": Path(rel).name, **job}
    return out


def parse_fraction_like(value: Any) -> Optional[float]:
    if value is None:
        return None
    if isinstance(value, (int, float)):
        return float(value)
    text = str(value).strip()
    try:
        return float(Fraction(text))
    except (ValueError, ZeroDivisionError):
        return None


def derive_expected(name: str, row: Dict[str, Any],
                    manifest: Optional[Dict[str, Any]]) -> Dict[str, Any]:
    """Structured expectation for one material. Precedence: manifest (482/488
    structured meters/pickup/tempo/notes) > catalog fields. For the one
    manifest-less material (lieshimuqian) the catalog text carries a plain
    N/D meter and demo_tempo_bpm."""
    problems: List[str] = []
    meters: List[Tuple[int, int]] = []
    if manifest:
        for token in manifest.get("meters", []):
            text = str(token).split("@")[0]
            num_text, _, den_text = text.partition("/")
            try:
                meters.append((int(num_text), int(den_text)))
            except ValueError:
                problems.append("manifest meter token unparsable: %s" % token)
        pickup = parse_fraction_like(manifest.get("pickup_beats"))
        tempo = manifest.get("tempo_bpm")
        note_count = manifest.get("n_midi_notes", manifest.get("notes"))
        eot_tick = manifest.get("eot_tick")
    else:
        pickup = parse_fraction_like(row.get("pickup_beats"))
        tempo = row.get("demo_tempo_bpm")
        note_count = None
        eot_tick = None
        text = str(row.get("time_signature", "")).strip()
        if "混合" in text or "、" in text:
            problems.append("composite catalog meter without a manifest: %r" % text)
        else:
            num_text, _, den_text = text.partition("/")
            try:
                meters = [(int(num_text), int(den_text))]
            except ValueError:
                problems.append("catalog meter unparsable: %r" % text)
    if pickup is None:
        pickup = 0.0
    bar1_length = (meters[0][0] * 4.0 / meters[0][1]) if meters else None
    return {"meters": meters, "pickup_beats": pickup,
            "bar1_length_beats": bar1_length,
            "tempo_bpm": float(tempo) if tempo is not None else None,
            "note_count": note_count, "eot_tick": eot_tick,
            "problems": problems, "source": "manifest" if manifest else "catalog_text"}


def midi_table_to_kernel(timesigs: List[Dict[str, Any]], ppq: int,
                         pickup_beats: float) -> Tuple[Optional[List[Dict[str, Any]]], Optional[str]]:
    """Map the SMF FF58 tick table onto the kernel set_time_signature_table
    start_bar form. Bar 1 is modeled as a FULL bar of the tick-0 meter (the
    kernel bar grid has no pickup-bar representation). A pickup bar combined
    with a later meter change cannot land on the full-bar grid -> rejected
    with a reason (never silently coerced)."""
    if not timesigs:
        return None, "SMF carries no FF58 time-signature event"
    if timesigs[0]["tick"] != 0:
        return None, "first FF58 event not at tick 0 (tick %d)" % timesigs[0]["tick"]
    if pickup_beats > 0 and len(timesigs) > 1:
        return None, ("pickup bar combined with a meter change cannot be "
                      "represented on the kernel full-bar grid")
    entries = [{"start_bar": 1, "numerator": int(timesigs[0]["numerator"]),
                "denominator": int(timesigs[0]["denominator"])}]
    tick_cursor = 0
    bar_length = timesigs[0]["numerator"] * 4.0 / timesigs[0]["denominator"]
    bar = 1
    for event in timesigs[1:]:
        beats = (event["tick"] - tick_cursor) / float(ppq)
        bars = beats / bar_length
        if abs(bars - round(bars)) > 1e-6:
            return None, ("meter change at tick %d is %.4f bars into the "
                          "previous meter — off the bar grid" % (event["tick"], bars))
        bar += int(round(bars))
        entries.append({"start_bar": bar, "numerator": int(event["numerator"]),
                        "denominator": int(event["denominator"])})
        tick_cursor = event["tick"]
        bar_length = event["numerator"] * 4.0 / event["denominator"]
    return entries, None


def audit_material(name: str, row: Dict[str, Any], midi_path: Path,
                   manifest: Optional[Dict[str, Any]]) -> Dict[str, Any]:
    """Read-only material-chain audit: SMF vs manifest vs catalog. Returns a
    result row without any kernel interaction."""
    result: Dict[str, Any] = {
        "id": name,
        "title": str(row.get("title", "")),
        "printed_page": row.get("printed_page"),
        "catalog_time_signature": str(row.get("time_signature", "")),
        "catalog_pickup_beats": parse_fraction_like(row.get("pickup_beats")),
        "catalog_demo_tempo_bpm": row.get("demo_tempo_bpm"),
        "midi_path": str(midi_path),
        "midi_sha256": sha256_of(midi_path),
        "midi_bytes": midi_path.stat().st_size,
        "source_card": MATERIAL_SOURCES.get(name, "?"),
        "defects": [],
    }
    try:
        smf = parse_smf(midi_path)
    except Exception as exc:  # noqa: BLE001 — a corrupt material is a legit outcome
        result["defects"].append("smf_parse: %s" % exc)
        return result
    result["midi_ppq"] = smf["ppq"]
    result["midi_meters"] = ["%d/%d@%d" % (t["numerator"], t["denominator"], t["tick"])
                             for t in smf["timesigs"]]
    result["midi_tempo_bpm"] = (round(60_000_000.0 / smf["tempos"][0]["us_per_quarter"], 2)
                                if smf["tempos"] else None)
    result["midi_note_count"] = len(smf["notes"])
    result["midi_first_note_beat"] = (smf["notes"][0]["start_tick"] / float(smf["ppq"])
                                      if smf["notes"] else None)
    result["midi_last_note_end_beat"] = (max(n["end_tick"] for n in smf["notes"]) / float(smf["ppq"])
                                         if smf["notes"] else None)

    expected = derive_expected(name, row, manifest)
    result["expectation_source"] = expected["source"]
    result["defects"].extend(expected["problems"])
    result["expected_meters"] = ["%d/%d" % m for m in expected["meters"]]
    result["expected_tempo_bpm"] = expected["tempo_bpm"]
    result["expected_pickup_beats"] = expected["pickup_beats"]

    # meter sequence: SMF FF58 values must equal the manifest/catalog meters
    smf_meters = [(t["numerator"], t["denominator"]) for t in smf["timesigs"]]
    if expected["meters"] and smf_meters != expected["meters"]:
        result["defects"].append(
            "meter mismatch: midi=%s expected=%s" % (
                ["%d/%d" % m for m in smf_meters], ["%d/%d" % m for m in expected["meters"]]))
    if not smf["timesigs"]:
        result["defects"].append("no FF58 time-signature event in SMF")

    # tempo: MIDI FF51 (authoritative demo speed) vs catalog/manifest int
    if result["midi_tempo_bpm"] is None:
        result["defects"].append("no FF51 tempo event in SMF")
    elif expected["tempo_bpm"] is not None and \
            abs(result["midi_tempo_bpm"] - expected["tempo_bpm"]) > TEMPO_TOLERANCE_BPM:
        result["defects"].append("tempo mismatch: midi=%.2f expected=%.2f"
                                 % (result["midi_tempo_bpm"], expected["tempo_bpm"]))

    # 弱起 pickup rule. SMF carries no rests, so "first sounding note" is the
    # observable. Readings conventions (readings.yaml header): a rest BEFORE
    # the first note is written with a negative onset; the 488 builder shifts
    # the reading origin so the pickup bar starts at tick 0. Therefore:
    #   pickup>0  -> the pickup bar may begin with a rest: first note must sit
    #                strictly inside the pickup bar (beat < pickup_beats).
    #   pickup==0 -> bar 1 is a FULL bar that may BEGIN with a rest
    #                (e.g. analysis-huainian, readings.yaml bar 1 pickup:false
    #                with a negative-onset rest): first note must sit inside
    #                bar 1's full length. A first note at or beyond the whole
    #                first bar = empty first bar (the 482 defect class).
    pickup = expected["pickup_beats"]
    bar1_length = expected["bar1_length_beats"]
    result["bar1_length_beats"] = bar1_length
    if not smf["notes"]:
        result["defects"].append("SMF carries no notes")
    else:
        first_beat = result["midi_first_note_beat"]
        if pickup > 0:
            if first_beat >= pickup - 1e-9:
                result["defects"].append(
                    "pickup=%g but first note starts at beat %g (outside the pickup bar)"
                    % (pickup, first_beat))
        elif bar1_length is not None and first_beat >= bar1_length - 1e-9:
            result["defects"].append(
                "first note starts at beat %g, at or beyond the full first bar "
                "(%g beats) — empty first bar" % (first_beat, bar1_length))

    # note count vs manifest (where the manifest carries one)
    if expected["note_count"] is not None and len(smf["notes"]) != int(expected["note_count"]):
        result["defects"].append("note count mismatch: midi=%d manifest=%s"
                                 % (len(smf["notes"]), expected["note_count"]))

    # 589 placeholder-pitch audit: every sounding note of a rhythm-only material
    # must carry the same placeholder C4 (MIDI 60). A GM37/other pitch is a
    # material_defect (the staff would draw off-staff again).
    expected_pitch = PLACEHOLDER_PITCH_MATERIALS.get(name)
    if expected_pitch is not None:
        pitches = sorted({int(n["pitch"]) for n in smf["notes"]})
        result["expected_placeholder_pitch"] = expected_pitch
        result["midi_pitches"] = pitches
        if pitches != [expected_pitch]:
            result["defects"].append(
                "placeholder pitch mismatch: midi pitches=%s expected=[%d] "
                "(rhythm-only C4 placeholder)" % (pitches, expected_pitch))

    # kernel meter-table mapping (full-bar grid) — used both as the set
    # payload in real mode and as an alignment audit here
    entries, problem = midi_table_to_kernel(smf["timesigs"], smf["ppq"], pickup)
    result["kernel_table"] = entries
    if problem:
        result["defects"].append("kernel meter table: %s" % problem)
    return result


def resolve_materials(repo: Path) -> Tuple[List[Tuple[str, Dict[str, Any], Path,
                                                    Optional[Dict[str, Any]]]], List[str]]:
    catalog = load_catalog(repo)
    manifests = load_manifests(repo)
    resolved: List[Tuple[str, Dict[str, Any], Path, Optional[Dict[str, Any]]]] = []
    notes: List[str] = []
    for name in MATERIAL_SOURCES:
        row = catalog.get(name)
        if row is None:
            notes.append("%s: missing from catalog.yaml" % name)
            continue
        midi_name = Path(str(row.get("file", ""))).name
        midi_path = lesson_dir(repo) / "assets" / "midi" / midi_name
        if not midi_path.is_file():
            notes.append("%s: MIDI missing on disk: %s" % (name, midi_path))
            continue
        resolved.append((name, row, midi_path, manifests.get(midi_name)))
    # listening order: textbook page, then id (stable and page-adjacent)
    resolved.sort(key=lambda entry: (entry[1].get("printed_page") or 0, entry[0]))
    catalog_only = sorted(set(catalog) - set(MATERIAL_SOURCES))
    if catalog_only:
        notes.append("catalog entries outside this render's 21-scope (not rendered): %s"
                     % ", ".join(catalog_only))
    return resolved, notes


# ---------------------------------------------------------------------------
# kernel ZMQ helpers (473 device shapes)


def zmq_command(url: str, payload: Dict[str, Any], timeout_ms: int = 60000) -> Dict[str, Any]:
    import zmq  # pyzmq — lazy import so --help/--self-check need no native deps
    context = zmq.Context.instance()
    sock = context.socket(zmq.REQ)
    sock.setsockopt(zmq.LINGER, 0)
    sock.setsockopt(zmq.RCVTIMEO, timeout_ms)
    sock.setsockopt(zmq.SNDTIMEO, timeout_ms)
    try:
        sock.connect(url)
        sock.send_json(payload)
        return json.loads(sock.recv_string())
    except Exception as exc:  # noqa: BLE001 — transport layer is reclassified
        raise TransportFailure("%s %s: %s" % (url, payload.get("cmd"), exc)) from exc
    finally:
        sock.close(0)


def wait_kernel_zmq(url: str, timeout_s: float) -> None:
    deadline = time.time() + timeout_s
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        try:
            reply = zmq_command(url, {"cmd": "ping"}, timeout_ms=5000)
            if str(reply.get("status", "")).lower() in {"ok", "success"}:
                return
            last_error = RuntimeError("ping replied %r" % reply.get("status"))
        except Exception as exc:  # noqa: BLE001 — diagnostic retry only
            last_error = exc
        time.sleep(0.5)
    raise RuntimeError("kernel did not answer ping on %s: %s" % (url, last_error))


def rows_of(value: Any) -> List[Dict[str, Any]]:
    if isinstance(value, list):
        return [row for row in value if isinstance(row, dict)]
    return []


def note_row_field(row: Dict[str, Any], names: List[str]) -> Optional[float]:
    for key in names:
        if row.get(key) is not None:
            try:
                return float(row[key])
            except (TypeError, ValueError):
                continue
    return None


# ---------------------------------------------------------------------------
# real-mode per-material pipeline


class TransportFailure(Exception):
    """ZMQ transport layer failure (timeout, disconnect, undecodable reply)
    — environment class, aborts the run (AGENTS §8 环境中断)."""


class LifecycleFailure(Exception):
    """Project lifecycle command (new_project/save_as_project/add_track)
    rejected while the stack answers — stack not usable for this run's
    purpose; environment class, aborts the run."""


def require_ok(reply: Dict[str, Any], phase: str, context: str,
               failure: Optional[Exception] = None) -> None:
    status = str(reply.get("status", "")).lower()
    if status not in {"ok", "success"}:
        raise (failure if failure is not None else RuntimeError)(
            "%s failed for %s: %s"
            % (phase, context, json.dumps(reply, ensure_ascii=False)[:300]))


def resolve_surge_instrument(url: str, track_id: str) -> Tuple[str, str]:
    """Direct template identifier first; dynamic needle fallback (473 lesson:
    name matching is the stable contract). render-run-1 live fix: the kernel
    instantiates plugins PER TRACK — instantiate_plugin without track_id is
    rejected ("requires non-empty track_id"), so the target track must exist
    and be passed in (both the direct attempt and the needle fallback)."""
    inst = zmq_command(url, {"cmd": "instantiate_plugin", "plugin_identifier": SURGE_IDENTIFIER,
                             "track_id": track_id, "command_timeout_ms": 120000})
    if str(inst.get("status", "")).lower() in {"ok", "success"}:
        plugin_id = str(inst.get("plugin_id") or inst.get("node_id") or "")
        if plugin_id:
            return plugin_id, "direct_identifier"
    listing = zmq_command(url, {"cmd": "plugin_list_available", "limit": 2000,
                                "command_timeout_ms": 120000})
    require_ok(listing, "plugin_list_available", "surge resolution")
    selected = [row for row in rows_of(listing.get("plugins"))
                if bool(row.get("is_instrument"))
                and SURGE_NEEDLE in str(row.get("name", "")).lower()]
    if not selected:
        raise RuntimeError("needle 'surge xt' not in the live instrument inventory")
    identifier = str(selected[0].get("identifier") or "")
    inst = zmq_command(url, {"cmd": "instantiate_plugin", "plugin_identifier": identifier,
                             "track_id": track_id, "command_timeout_ms": 120000})
    require_ok(inst, "instantiate_plugin", identifier)
    plugin_id = str(inst.get("plugin_id") or inst.get("node_id") or "")
    if not plugin_id:
        raise RuntimeError("instantiate_plugin returned no plugin_id for %s" % identifier)
    return plugin_id, "needle:%s" % identifier


def render_one(name: str, audit: Dict[str, Any], url: str, artifacts: Path,
               card_dir: Path) -> Dict[str, Any]:
    """One material through the full kernel pipeline. Raises:
    RuntimeError -> render_pipeline_defect for this item; EnvironmentError_
    -> abort the whole run."""
    row: Dict[str, Any] = {"id": name, "title": audit["title"],
                           "printed_page": audit["printed_page"],
                           "outcome": None, "render": None, "phases": {}}
    projects_dir = artifacts / "projects"
    projects_dir.mkdir(parents=True, exist_ok=True)
    project_path = (projects_dir / ("%s.vit" % name)).resolve()

    reply = zmq_command(url, {"cmd": "new_project", "command_timeout_ms": 60000})
    require_ok(reply, "new_project", name, LifecycleFailure(
        "new_project failed for %s: %s" % (name, json.dumps(reply, ensure_ascii=False)[:300])))
    save = zmq_command(url, {"cmd": "save_as_project", "file_path": str(project_path),
                             "command_timeout_ms": 60000})
    require_ok(save, "save_as_project", name, LifecycleFailure(
        "save_as_project failed for %s: %s" % (name, json.dumps(reply, ensure_ascii=False)[:300])))
    row["phases"]["project"] = str(project_path)

    entries = audit["kernel_table"]
    table_reply = zmq_command(url, {"cmd": "set_time_signature_table", "entries": entries,
                                    "command_timeout_ms": 60000})
    require_ok(table_reply, "set_time_signature_table", name)
    tempo = audit["midi_tempo_bpm"]
    tempo_reply = zmq_command(url, {"cmd": "set_tempo", "bpm": tempo,
                                    "command_timeout_ms": 60000})
    require_ok(tempo_reply, "set_tempo", name)
    row["phases"]["meter_tempo"] = {"entries": entries, "bpm": tempo}

    track_reply = zmq_command(url, {"cmd": "add_track", "name": "材料听核",
                                    "command_timeout_ms": 60000})
    require_ok(track_reply, "add_track", name, LifecycleFailure(
        "add_track failed for %s: %s" % (name, json.dumps(reply, ensure_ascii=False)[:300])))
    track_id = str(track_reply.get("track_id") or "")
    if not track_id:
        raise RuntimeError("add_track returned no track_id for %s" % name)

    import_reply = zmq_command(url, {"cmd": "import_midi_to_track", "track_id": track_id,
                                     "file_path": str(Path(audit["midi_path"]).resolve()),
                                     "start_time_beats": 0.0,
                                     "command_timeout_ms": 120000})
    require_ok(import_reply, "import_midi_to_track", name)
    clip_id = str(import_reply.get("clip_id") or import_reply.get("new_clip_id") or "")
    if not clip_id:
        raise RuntimeError("import_midi_to_track returned no clip_id for %s" % name)
    row["phases"]["import"] = {"clip_id": clip_id, "track_id": track_id,
                               "declared_note_count": import_reply.get("note_count")}

    # ---- audit 1: music_context meter/tempo vs the material reading ----
    state = zmq_command(url, {"cmd": "get_project_state", "command_timeout_ms": 60000})
    require_ok(state, "get_project_state", name)
    context = state.get("music_context") or {}
    got_table = [(int(r.get("start_bar")), int(r.get("numerator")), int(r.get("denominator")))
                 for r in rows_of(context.get("time_signatures"))]
    want_table = [(int(e["start_bar"]), int(e["numerator"]), int(e["denominator"]))
                  for e in entries]
    context_bpm = context.get("tempo_bpm")
    row["phases"]["music_context"] = {
        "time_signatures": got_table, "tempo_bpm": context_bpm,
        "time_sig_setting_count": context.get("time_sig_setting_count")}
    if got_table != want_table:
        raise RuntimeError("music_context meter table %s != material table %s for %s"
                           % (got_table, want_table, name))
    if not isinstance(context_bpm, (int, float)) or \
            abs(float(context_bpm) - float(tempo)) > CONTEXT_TEMPO_TOLERANCE_BPM:
        raise RuntimeError("music_context tempo %r != material tempo %s for %s"
                           % (context_bpm, tempo, name))

    # ---- audit 2: import fidelity + 弱起 against the SMF ----
    notes_reply = zmq_command(url, {"cmd": "get_midi_clip_notes", "clip_id": clip_id,
                                    "track_id": track_id, "command_timeout_ms": 60000})
    require_ok(notes_reply, "get_midi_clip_notes", name)
    kernel_notes = rows_of(notes_reply.get("notes"))
    row["phases"]["import_readback"] = {"note_count": len(kernel_notes)}
    if len(kernel_notes) != int(audit["midi_note_count"]):
        raise RuntimeError("import fidelity: kernel clip has %d notes, SMF has %d for %s"
                           % (len(kernel_notes), audit["midi_note_count"], name))
    first_kernel = None
    if kernel_notes:
        first_sorted = sorted(
            kernel_notes,
            key=lambda r: (note_row_field(r, ["start", "start_beat", "start_beats", "b"]) or 0.0,
                           note_row_field(r, ["pitch", "p"]) or 0))
        first = first_sorted[0]
        start_val = note_row_field(first, ["start", "start_beat", "start_beats", "b"])
        row["phases"]["import_readback"]["first_note_fields_seen"] = sorted(first.keys())
        if start_val is not None:
            first_kernel = start_val
            want_first = audit["midi_first_note_beat"]
            if want_first is not None and abs(start_val - want_first) > READBACK_TOLERANCE:
                raise RuntimeError("import fidelity: first note beat %.6f != SMF %.6f for %s"
                                   % (start_val, want_first, name))
            pickup = audit["expected_pickup_beats"]
            bar1_length = audit.get("bar1_length_beats")
            if pickup > 0 and start_val >= pickup - 1e-9:
                raise RuntimeError("弱起: pickup=%g but kernel first note at beat %g for %s"
                                   % (pickup, start_val, name))
            if pickup <= 0 and bar1_length is not None and start_val >= bar1_length - 1e-9:
                raise RuntimeError("弱起: kernel first note at beat %g is at or beyond the "
                                   "full first bar (%g beats) for %s"
                                   % (start_val, bar1_length, name))
    else:
        raise RuntimeError("import fidelity: kernel clip notes empty for %s" % name)
    row["phases"]["pickup_check"] = {
        "expected_pickup_beats": audit["expected_pickup_beats"],
        "kernel_first_note_beat": first_kernel}

    # ---- neutral melody timbre: Surge XT + template soft-keys state ----
    plugin_id, mount_mode = resolve_surge_instrument(url, track_id)
    time.sleep(2.0)  # async external-plugin load window (309/473 contract)
    param_rows = []
    for param_id, param_name, value in SOFT_KEYS_PARAMS:
        write = zmq_command(url, {"cmd": "set_plugin_param", "track_id": track_id,
                                  "plugin_id": plugin_id, "param_id": param_id,
                                  "value": value, "confirmed": True,
                                  "command_timeout_ms": 60000})
        actual = write.get("actual_normalized_value", write.get("new_normalised_value"))
        ok = str(write.get("status", "")).lower() == "ok" and \
            actual is not None and abs(float(actual) - value) <= READBACK_TOLERANCE
        param_rows.append({"param_id": param_id, "name": param_name,
                           "requested": value, "actual": actual, "ok": ok})
        if not ok:
            raise RuntimeError("soft-keys param %s (%s) write/verify failed for %s: %s"
                               % (param_id, param_name, name,
                                  json.dumps(write, ensure_ascii=False)[:200]))
    row["phases"]["timbre"] = {"plugin_id": plugin_id, "mount_mode": mount_mode,
                               "soft_keys_verified": len(param_rows)}

    # ---- render ----
    listening_dir = card_dir / "LISTENING"
    listening_dir.mkdir(parents=True, exist_ok=True)
    wav_path = (listening_dir / ("%s.wav" % name)).resolve()
    render_reply = zmq_command(url, {"cmd": "start_render", "file_path": str(wav_path),
                                     "bit_depth": 16, "command_timeout_ms": 60000})
    require_ok(render_reply, "start_render", name)
    deadline = time.time() + RENDER_WAIT_SEC
    while time.time() < deadline:
        time.sleep(2.0)
        if wav_path.exists() and wav_path.stat().st_size > 44:
            time.sleep(2.0)
            break
    if not wav_path.exists() or wav_path.stat().st_size <= 44:
        raise RuntimeError("render product missing after %gs for %s" % (RENDER_WAIT_SEC, name))
    stats = wav_stats(wav_path)
    if "error" in stats:
        raise RuntimeError("wav decode error for %s: %s" % (name, stats["error"]))
    silent = (stats.get("peak_abs", 0) <= NON_SILENCE_THRESHOLD
              or stats.get("rms_abs", 0.0) <= NON_SILENCE_RMS_THRESHOLD)
    row["render"] = {"wav": str(wav_path), "sha256": sha256_of(wav_path),
                     "bytes": wav_path.stat().st_size, **stats}
    row["render_verdict"] = "SILENT" if silent else "NON-SILENT"
    row["outcome"] = "rendered"
    print("[lessonrender513] %s: %s peak=%s dBFS rms=%s dBFS"
          % (name, row["render_verdict"], stats.get("peak_dbfs"), stats.get("rms_dbfs")),
          flush=True)
    return row


# ---------------------------------------------------------------------------
# products: LISTENING-SHEET.md + HASH-MANIFEST.json


def meter_pickup_text(audit: Dict[str, Any]) -> str:
    pickup = audit.get("expected_pickup_beats", 0.0)
    pickup_text = ("弱起 %g 拍" % pickup) if pickup and pickup > 0 else "弱起 0"
    return "%s；%s" % (audit.get("catalog_time_signature", "?"), pickup_text)


def write_sheet(card_dir: Path, audits: List[Dict[str, Any]],
                results: Dict[str, Dict[str, Any]]) -> None:
    lines = [
        "# 513 LESSON-RENDER-MATERIALS-1 — 21 条材料听核单（513 的 19 + 589 两条节奏试听）",
        "",
        "- 速度列 = MIDI 自带演示速度（FF51 实测值；核对 catalog `demo_tempo_bpm`）。",
        "- 「核对」= 装置机检结论（SMF↔manifest↔catalog 拍号/弱起/速度/音数 + 内核 music_context 与导入保真）。",
        "- 「可用／要改／备注」列留白，听核人填写；要改的条目写明现象（音高/节奏/装饰音/速度）。",
        "- 节奏例五条（rhythm-*-v2 ×3、rhythm-even、sanshilipu-first-two-phrases-rhythm；教材 P21/P30）是纯节奏例：音高为同音占位 C4（MIDI 60），统一走中性旋律音色，听核只判节奏。",
        "- 生成时间：%s（装置 scripts/lesson_render_materials.py）" % datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
        "",
        "| # | 材料名 | 标题 | 教材页 | 拍号/弱起 | 速度(MIDI) | wav | 核对 | 可用／要改／备注 |",
        "|---|---|---|---|---|---|---|---|---|",
    ]
    for index, audit in enumerate(sorted(audits, key=lambda a: ((a.get("printed_page") or 0), a["id"])), 1):
        name = audit["id"]
        result = results.get(name, {})
        wav_name = ("%s.wav" % name) if result.get("render") else "（未渲）"
        if audit["defects"]:
            check = "待修：" + "；".join(audit["defects"][:2])
        elif result.get("outcome") == "rendered":
            check = "OK (%s)" % result.get("render_verdict")
        else:
            check = "OK（未渲：%s）" % result.get("skip_reason", "pipeline")
        tempo = audit.get("midi_tempo_bpm")
        tempo_text = ("%g" % tempo) if tempo is not None else "?"
        blank = result.get("blank_note", "")
        lines.append("| %d | %s | %s | %s | %s | %s | %s | %s | %s |" % (
            index, name, audit.get("title", ""), audit.get("printed_page", "?"),
            meter_pickup_text(audit), tempo_text, wav_name, check, blank))
    lines.append("")
    (card_dir / "LISTENING-SHEET.md").write_text("\n".join(lines), encoding="utf-8")


def write_hash_manifest(card_dir: Path, audits: List[Dict[str, Any]],
                        results: Dict[str, Dict[str, Any]]) -> None:
    rows = []
    for audit in audits:
        name = audit["id"]
        result = results.get(name, {})
        row: Dict[str, Any] = {
            "id": name,
            "midi": {"path": audit["midi_path"], "sha256": audit["midi_sha256"],
                     "bytes": audit["midi_bytes"]},
        }
        if result.get("render"):
            row["wav"] = {"path": result["render"]["wav"],
                          "sha256": result["render"]["sha256"],
                          "bytes": result["render"]["bytes"]}
        rows.append(row)
    payload = {
        "schema": "vit.lesson_render_materials_513.hashes.v1",
        "generated_at": datetime.now().strftime("%Y-%m-%dT%H:%M:%S"),
        "items": rows,
    }
    (card_dir / "HASH-MANIFEST.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=1), encoding="utf-8")


# ---------------------------------------------------------------------------
# modes


def self_check(repo: Path) -> int:
    resolved, notes = resolve_materials(repo)
    print("[lessonrender513] self-check (read-only; no kernel, no writes)")
    for note in notes:
        print("  note: %s" % note)
    defect_count = 0
    ok_count = 0
    for name, row, midi_path, manifest in resolved:
        audit = audit_material(name, row, midi_path, manifest)
        if audit["defects"]:
            defect_count += 1
            verdict = "DEFECT"
        else:
            ok_count += 1
            verdict = "OK"
        print("  [%s] %s p%s src=%s midi_meters=%s tempo=%s pickup=%s notes=%d "
              "first_beat=%s table=%s -> %s%s" % (
                  name, audit["title"], audit.get("printed_page"), audit["source_card"],
                  ",".join(audit["midi_meters"]), audit["midi_tempo_bpm"],
                  audit["expected_pickup_beats"], audit["midi_note_count"],
                  audit["midi_first_note_beat"],
                  json.dumps(audit["kernel_table"], ensure_ascii=False)
                  if audit["kernel_table"] else "n/a",
                  verdict,
                  (" :: " + "; ".join(audit["defects"])) if audit["defects"] else ""))
    resolved_names = {entry[0] for entry in resolved}
    for missing in sorted(set(MATERIAL_SOURCES) - resolved_names):
        print("  [%s] UNRESOLVED" % missing)
        defect_count += 1
    print("[lessonrender513] self-check: %d/%d materials OK, %d defective"
          % (ok_count, len(MATERIAL_SOURCES), defect_count))
    return EXIT_ALL_GREEN if defect_count == 0 and len(resolved) == len(MATERIAL_SOURCES) else EXIT_DEFECT


def real_run(args: argparse.Namespace) -> int:
    repo = Path(args.repo_root).resolve()
    if os.environ.get("VIT_LESSON_RENDER_CONFIRM") != "1":
        print("REFUSED: VIT_LESSON_RENDER_CONFIRM != 1 (run gate). No side effects.", flush=True)
        return EXIT_ENV
    artifacts = Path(args.artifacts_dir).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    card_dir = Path(args.card_dir).resolve() if args.card_dir else artifacts
    card_dir.mkdir(parents=True, exist_ok=True)

    resolved, notes = resolve_materials(repo)
    audits: List[Dict[str, Any]] = []
    results: Dict[str, Dict[str, Any]] = {}
    selected = set(args.materials.split(",")) if args.materials else None

    summary: Dict[str, Any] = {
        "card": "LESSON-RENDER-MATERIALS-1 (513) listening render",
        "stamp": datetime.now().strftime("%Y%m%d_%H%M%S"),
        "kernel_zmq": args.kernel_zmq,
        "artifacts_dir": str(artifacts),
        "card_dir": str(card_dir),
        "materials_scope": sorted(MATERIAL_SOURCES),
        "notes": notes,
        "items": [],
        "stop_loss": None,
        "exit_code": None,
        "exit_class": None,
    }

    def save_summary() -> None:
        (artifacts / "lesson_render_report.json").write_text(
            json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")

    # ---- material-chain audit first (per card stop condition: defect items
    # are reported and skipped, the rest still render) ----
    for name, row, midi_path, manifest in resolved:
        if selected is not None and name not in selected:
            continue
        audit = audit_material(name, row, midi_path, manifest)
        audits.append(audit)
        if audit["defects"]:
            results[name] = {"outcome": "skipped_material_defect",
                             "skip_reason": "; ".join(audit["defects"])}
            summary["items"].append({"id": name, "class": "material_defect",
                                     "defects": audit["defects"]})
            print("[lessonrender513] %s: MATERIAL DEFECT (skipped) :: %s"
                  % (name, "; ".join(audit["defects"])), flush=True)
        else:
            results[name] = {"outcome": "pending"}
        save_summary()

    # ---- stop-loss bookkeeping (AGENTS §8: same class twice at the same
    # deterministic phase -> abort remaining, keep artifacts) ----
    pipeline_fail_strikes: Dict[Tuple[str, str], int] = {}
    stop_loss: Optional[Dict[str, Any]] = None

    try:
        wait_kernel_zmq(args.kernel_zmq, 30.0)
    except Exception as exc:  # noqa: BLE001
        summary["exit_code"] = EXIT_ENV
        summary["exit_class"] = "environment"
        summary["fail_reason"] = "kernel ZMQ not reachable: %s" % exc
        save_summary()
        return EXIT_ENV

    for audit in audits:
        name = audit["id"]
        if results[name]["outcome"] != "pending":
            continue
        try:
            row = render_one(name, audit, args.kernel_zmq, artifacts, card_dir)
        except (TransportFailure, LifecycleFailure) as exc:
            summary["exit_code"] = EXIT_ENV
            summary["exit_class"] = "environment"
            summary["fail_reason"] = str(exc)
            save_summary()
            return EXIT_ENV
        except RuntimeError as exc:
            message = str(exc)
            phase = "pipeline"
            for candidate in ("set_time_signature_table", "set_tempo",
                              "import_midi_to_track", "plugin_list_available",
                              "instantiate_plugin", "set_plugin_param", "start_render"):
                if candidate in message:
                    phase = candidate
                    break
            if "music_context" in message:
                phase = "context_verify"
            elif "import fidelity" in message or "弱起" in message:
                phase = "import_fidelity"
            row = {"id": name, "outcome": "skipped_pipeline_defect",
                   "skip_reason": message, "phase": phase,
                   "class": "render_pipeline_defect"}
            results[name] = row  # render-run-1 live fix: the defect row must
            # land in results or the summary class stays "pending" -> tally
            # undercounts pipeline defects and a zero-render run can read
            # all_green (masked failure; caught during the lead render run).
            print("[lessonrender513] %s: PIPELINE DEFECT (%s) :: %s"
                  % (name, phase, message), flush=True)
        else:
            if row.get("render_verdict") == "SILENT":
                # silent wav = render-pipeline defect for this item (card:
                # 静音按装置失败分类记录); matrix continues, strikes counted
                row["class"] = "render_pipeline_defect"
                row["phase"] = "render"
                row["skip_reason"] = "SILENT render (peak/rms below threshold)"
            else:
                row["class"] = "rendered"
            results[name] = row
        if results[name].get("class") == "render_pipeline_defect":
            strike_key = (results[name].get("phase") or "pipeline",
                          (results[name].get("skip_reason") or "")[:80])
            pipeline_fail_strikes[strike_key] = pipeline_fail_strikes.get(strike_key, 0) + 1
            if pipeline_fail_strikes[strike_key] >= 2:
                stop_loss = {
                    "triggered": True,
                    "phase": strike_key[0],
                    "reason": "same-shape pipeline failure twice at phase %s -> "
                              "abort remaining materials (AGENTS §8 两败止损)" % strike_key[0],
                    "strikes": dict(("%s|%s" % k, v) for k, v in pipeline_fail_strikes.items()),
                }
        summary["items"].append({
            "id": name,
            "class": results[name].get("class"),
            "outcome": results[name].get("outcome"),
            "phase": results[name].get("phase"),
            "skip_reason": results[name].get("skip_reason"),
            "render_verdict": results[name].get("render_verdict"),
            "phases": results[name].get("phases"),
            "render": results[name].get("render"),
        })
        save_summary()
        if stop_loss is not None:
            summary["stop_loss"] = stop_loss
            break

    material_defects = [i for i in summary["items"] if i.get("class") == "material_defect"]
    pipeline_defects = [i for i in summary["items"] if i.get("class") == "render_pipeline_defect"]
    rendered = [r for r in results.values() if r.get("outcome") == "rendered"
                and r.get("class") == "rendered"]
    non_silent = [r for r in rendered if r.get("render_verdict") == "NON-SILENT"]

    write_sheet(card_dir, audits, results)
    write_hash_manifest(card_dir, audits, results)

    if stop_loss is not None or pipeline_defects or material_defects:
        summary["exit_code"] = EXIT_DEFECT
        summary["exit_class"] = ("stop_loss" if stop_loss is not None else "defect_present")
    else:
        summary["exit_code"] = EXIT_ALL_GREEN
        summary["exit_class"] = "all_green"
    summary["tally"] = {"rendered": len(rendered), "non_silent": len(non_silent),
                        "silent": len(pipeline_defects),
                        "material_defects": len(material_defects),
                        "pipeline_defects": len(pipeline_defects),
                        "stop_loss": stop_loss is not None}
    save_summary()
    print("[lessonrender513] DONE exit=%s class=%s tally=%s"
          % (summary["exit_code"], summary["exit_class"],
             json.dumps(summary["tally"])), flush=True)
    return int(summary["exit_code"])


def main() -> int:
    parser = argparse.ArgumentParser(
        description="513 lesson materials listening-render driver (zero-LLM; "
                    "never boots/stops the stack)")
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555")
    parser.add_argument("--repo-root", default=str(repo_default()))
    parser.add_argument("--artifacts-dir", default="",
                        help="per-run dir (lesson_render_report.json, projects/); "
                             "required for real mode")
    parser.add_argument("--card-dir", default="",
                        help="card product dir (LISTENING/, LISTENING-SHEET.md, "
                             "HASH-MANIFEST.json); default = artifacts-dir")
    parser.add_argument("--materials", default="",
                        help="comma-separated material id subset (debug knob)")
    parser.add_argument("--self-check", action="store_true",
                        help="read-only material audit (SMF vs manifests vs catalog); "
                             "no kernel, no writes, no confirm gate")
    args = parser.parse_args()

    if args.self_check:
        return self_check(Path(args.repo_root).resolve())
    if not args.artifacts_dir:
        print("--artifacts-dir is required for real mode (or use --self-check)")
        return EXIT_ENV
    return real_run(args)


if __name__ == "__main__":
    sys.exit(main())

