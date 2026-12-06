#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1 leg driver: keyboard-class preset apply + offline
render device (zero-LLM ZMQ/HTTP client; NEVER boots or stops the stack —
the lifecycle owner is scripts/run_presetlib473_keys_apply_render_smoke.ps1,
a sibling of run_stackleg_preset_tempo_smoke.ps1 / card 472).

Card contract (Phase 2 real-stack window; Phase 1 delivers DryRun only):
  Leg W = Waves CODEX keyboard-class presets (catalog:
          coord/runs/PRESET-LIB-KEYS-1/catalog/codex_keyboard_shortlist.json):
          open the lesson-project fixture clone (drum craft untouched, melody
          segment refilled — 459 build_sample_project method) -> delete the
          melody/theme Surge instances -> instantiate CODEX (466 chain shapes)
          -> apply the preset's XML RealWorld vector through the parameter
          face via the MAPPING TABLE (scripts/presetlib473_build_mapping_table
          .py artifact; mapped subset only, withheld disclosed per the 467
          aliases_withheld pattern) -> per-param readback |delta| <= 1e-3
          (459 typed discipline) -> offline render -> level verdict.
  Leg S = Surge XT keyboard-class .fxp (catalog: surge_keyboard_shortlist.json)
          via the 459/467 channel: melody/theme tracks already carry Surge
          instances in the fixture -> capture live surface -> vitsrcpreset
          transcript + plan (--manifest, card 467) -> typed writes + readback
          verify -> same-segment render.
  Material (459 methodology): same melody segment for every candidate
  (MELODY_NOTES v2 22 notes, verbatim from the 459 device = 464 v2 baseline),
  drum-track craft untouched — the only variable is the melody timbre.
  Products: one WAV per candidate under <artifacts>/LISTENING/.

Honest boundary (mapping three-state conclusion, see
coord/runs/PRESET-LIB-KEYS-1/mapping/): identity order is falsified for both
vendors and continuous parameters have no offline real-world range oracle, so
Leg W applies the evidence-pinned discrete subset only — Leg W verifies the
apply+render CHANNEL, not preset timbre fidelity. --probe-ranges performs the
live normalized-0/1 value_text round-trip that produces the range oracle for
the Phase 2 mapping extension (one pass over the CODEX parameter face, range
data is plugin-global not per-preset).

Per-candidate classification (mutually exclusive, 466 contract):
  observation      chain ran; render_verdict = NON-SILENT | SILENT (both valid)
  command_defect   mount/apply/clip/render defect for this candidate (matrix
                   CONTINUES; final exit 4)
  environment      transport/fixture/vitsrcpreset failure (final exit 2)

Exit codes: 0 chain complete; 2 environment; 4 command defect.
Run gate: VIT_PRESETLIB473_CONFIRM=1 (absent => exit 2, no side effects).
Recents hygiene (RECENTS-HYGIENE-1): the ps1 snapshots
%APPDATA%\\Vit-DAW\\global_project_config.json before kernel start and
force-restores + hash-proves at teardown (472 pattern); this driver performs
save_as_project-free renders (open_project only) and therefore adds no
recents writes of its own.
"""
from __future__ import annotations

import argparse
import json
import math
import os
import re
import shutil
import struct
import subprocess
import sys
import time
import wave
import xml.etree.ElementTree as ET
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

try:
    import zmq
except ImportError:
    print("pip install pyzmq", file=sys.stderr)
    sys.exit(2)

# ---------------------------------------------------------------------------
# constants

CLIP_LENGTH_BEATS = 16.0
RENDER_WAIT_SEC = 240.0
NON_SILENCE_THRESHOLD = 500      # max |sample| out of int16 full scale (309/466 contract)
NON_SILENCE_RMS_THRESHOLD = 20.0
READBACK_TOLERANCE = 1e-3        # 459 typed-write discipline

EXIT_CHAIN_COMPLETE = 0
EXIT_ENV = 2
EXIT_CMD_DEFECT = 4

MELODY_TRACK_NAMES = ("我的旋律", "我的八小节主题")
DRUM_TRACK_MARKER = "辅助律动"
THEME_CLIP_NAME = "eight-bar-theme"

# Melody segment (same for every candidate): sanshilipu first-8 reference
# melody, verbatim from coord/runs/SRC-TIMBRE-V3-PRESET-1/
# preset_capture_device.py (464 v2 baseline, 22 notes @80bpm 2/4;
# (pitch, start_beat, len_beats) — beat units per the 459 NOTE b/l contract).
MELODY_NOTES: List[Tuple[int, float, float]] = [
    (72, 0.0, 0.5), (74, 0.5, 1.0), (74, 1.5, 0.5), (79, 2.0, 0.5),
    (72, 2.5, 1.0), (69, 3.5, 0.5), (67, 4.0, 0.75), (69, 4.75, 0.25),
    (67, 5.0, 0.5), (62, 5.5, 0.5), (67, 6.0, 2.0),
    (72, 8.0, 0.5), (74, 8.5, 1.0), (74, 9.5, 0.5), (79, 10.0, 0.5),
    (72, 10.5, 1.0), (69, 11.5, 0.5), (67, 12.0, 0.75), (69, 12.75, 0.25),
    (67, 13.0, 0.5), (62, 13.5, 0.5), (67, 14.0, 2.0),
]  # v2 (SEED-MIDI-FIX-1): onsets follow the checked rhythm baseline; bar4 half note restored

CODEX_NEEDLE = "codex"

# ---------------------------------------------------------------------------
# ZMQ helpers (verbatim shapes from the 466 device)


def zmq_command(url: str, payload: Dict[str, Any], timeout_ms: int = 60000) -> Dict[str, Any]:
    context = zmq.Context.instance()
    sock = context.socket(zmq.REQ)
    sock.setsockopt(zmq.LINGER, 0)
    sock.setsockopt(zmq.RCVTIMEO, timeout_ms)
    sock.setsockopt(zmq.SNDTIMEO, timeout_ms)
    try:
        sock.connect(url)
        sock.send_json(payload)
        return json.loads(sock.recv_string())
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
            last_error = RuntimeError(f"ping replied {reply.get('status')!r}")
        except Exception as exc:  # noqa: BLE001 - diagnostic retry only
            last_error = exc
        time.sleep(0.5)
    raise RuntimeError(f"kernel did not answer ping on {url}: {last_error}")


def rows_of(value: Any) -> List[Dict[str, Any]]:
    if isinstance(value, list):
        return [row for row in value if isinstance(row, dict)]
    return []


def wav_max_abs(path: Path) -> Dict[str, Any]:
    with wave.open(str(path), "rb") as handle:
        channels = handle.getnchannels()
        width = handle.getsampwidth()
        frames = handle.getnframes()
        raw = handle.readframes(frames)
    if width != 2:
        return {"error": f"unexpected sample width {width}", "channels": channels, "frames": frames}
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
# fixture builder (459 build_sample_project method: XML edit before open)


def build_fixture(base: Path, out: Path) -> Dict[str, Any]:
    """Clone the lesson project; replace the eight-bar-theme clip notes with
    the shared MELODY_NOTES v2 segment. The drum-track Surge keeps its
    percussion craft state (untouched). Plugin swaps happen via ZMQ after
    open_project (the fixture XML carries no candidate plugin)."""
    text = base.read_text(encoding="utf-8")
    declared = text.replace("<EDIT ", '<EDIT xmlns:base64="urn:vit-daw:base64-attr" ', 1)
    ET.register_namespace("base64", "urn:vit-daw:base64-attr")
    tree = ET.ElementTree(ET.fromstring(declared))
    root = tree.getroot()
    melody_track_names: List[str] = []
    drum_track_found = False
    for track in root.iter("TRACK"):
        name = track.get("name", "")
        if name in MELODY_TRACK_NAMES:
            melody_track_names.append(name)
        if DRUM_TRACK_MARKER in name:
            drum_track_found = True
    theme_notes = 0
    for clip in root.iter("MIDICLIP"):
        if clip.get("name") == THEME_CLIP_NAME:
            seq = clip.find("SEQUENCE")
            if seq is None:
                seq = ET.SubElement(clip, "SEQUENCE", {"ver": "1", "channelNumber": "1"})
            for note in list(seq.findall("NOTE")):
                seq.remove(note)
            for i, (pitch, start, length) in enumerate(MELODY_NOTES):
                ET.SubElement(seq, "NOTE", {
                    "p": str(pitch), "b": f"{start:.4f}", "l": f"{length:.4f}",
                    "v": "90", "c": "0", "vit_note_id": f"note_473_{i:02d}",
                })
            theme_notes = len(MELODY_NOTES)
    body = ET.tostring(root, encoding="unicode")
    out.write_text('<?xml version="1.0" encoding="UTF-8"?>\n\n' + body + "\n",
                   encoding="utf-8", newline="\n")
    return {"melody_track_names_found": melody_track_names,
            "drum_track_found": drum_track_found,
            "theme_clip_refilled_notes": theme_notes}


def track_map_from_state(state_reply: Dict[str, Any]) -> Dict[str, Dict[str, Any]]:
    """track name -> {track_id, plugins:[{plugin_id, name}]} (466 row shapes)."""
    result: Dict[str, Dict[str, Any]] = {}
    for track in rows_of(state_reply.get("tracks")):
        # 装置修复（lead 真栈首跑发现）：get_project_state 轨行键=track_name（472 的
        # check_visibility 按 track_id 匹配故未踩到）；name 键不存在→全部塌成空串。
        name = str(track.get("track_name") or track.get("name") or "")
        track_id = str(track.get("track_id") or track.get("id") or "")
        plugins = []
        for row in rows_of(track.get("plugins")):
            plugins.append({
                "plugin_id": str(row.get("plugin_id") or row.get("id") or row.get("item_id") or ""),
                "name": str(row.get("name", "")),
            })
        result[name] = {"track_id": track_id, "plugins": plugins}
    return result


# ---------------------------------------------------------------------------
# parameter face helpers


def capture_param_surface(url: str, track_id: str, plugin_id: str) -> Dict[str, Any]:
    reply = zmq_command(url, {"cmd": "get_plugin_parameters", "track_id": track_id,
                              "plugin_id": plugin_id, "command_timeout_ms": 60000})
    if str(reply.get("status", "")) != "ok":
        return {"ok": False, "error": json.dumps(reply, ensure_ascii=False)[:500], "rows": []}
    return {"ok": True, "rows": rows_of(reply.get("parameters"))}


def write_param_normalized(url: str, track_id: str, plugin_id: str,
                           param_id: str, normalized: float,
                           surface_rows: List[Dict[str, Any]]) -> Dict[str, Any]:
    """set_plugin_param via the normalized face + readback |delta| <= 1e-3
    against the live surface row (459 typed discipline)."""
    reply = zmq_command(url, {"cmd": "set_plugin_param", "track_id": track_id,
                              "plugin_id": plugin_id, "param_id": param_id,
                              "normalized_value": normalized,
                              "command_timeout_ms": 60000})
    result: Dict[str, Any] = {"param_id": param_id, "requested": normalized,
                              "status": str(reply.get("status", ""))}
    if str(reply.get("status", "")) != "ok":
        result["verified"] = False
        result["error"] = json.dumps(reply, ensure_ascii=False)[:300]
        return result
    echo_norm = reply.get("new_normalised_value", reply.get("actual_normalized_value"))
    if echo_norm is not None:
        result["echo_normalized"] = echo_norm
        result["verified"] = abs(float(echo_norm) - normalized) <= READBACK_TOLERANCE
        return result
    # fall back to a fresh surface read for the row
    surface = capture_param_surface(url, track_id, plugin_id)
    for row in surface.get("rows", []):
        if str(row.get("param_id")) == str(param_id):
            row_norm = row.get("normalized_value", row.get("value"))
            if row_norm is not None:
                result["readback_normalized"] = row_norm
                result["verified"] = abs(float(row_norm) - normalized) <= READBACK_TOLERANCE
            break
    result.setdefault("verified", False)
    return result


def normalize_entry_value(entry: Dict[str, Any], token: str) -> Optional[float]:
    """Map one XML RealWorld token onto the parameter face's normalized 0..1.

    v2 domain entries (presetlib473.codex_param_mapping.v2, from the live
    value_text range oracle): normalized = (rw - parsed_min)/(parsed_max -
    parsed_min) — the linear inverse of the domain interpolation.
    v1 discrete-only entries: normalized = rw/(num_steps - 1).
    Returns None when the entry carries neither face (withheld upstream)."""
    rw = float(token)
    domain = entry.get("domain") or {}
    parsed_min = domain.get("parsed_min")
    parsed_max = domain.get("parsed_max")
    if parsed_min is not None and parsed_max is not None and float(parsed_max) > float(parsed_min):
        return (rw - float(parsed_min)) / (float(parsed_max) - float(parsed_min))
    steps = entry.get("num_steps") or 0
    if steps >= 2:
        return rw / (steps - 1)
    return None


def load_mapping_entries(mapping: Dict[str, Any]) -> List[Dict[str, Any]]:
    """Mapping-table entry loader — v1 AND v2 shapes (run_20261122_211116
    defect fix: the v2 writer splits pinned entries by provenance into
    "v1_entries_preserved" + "new_pinned_entries" and has NO top-level
    "entries" key, so the v1-shape loader consumed zero of the 27 pinned
    entries and Leg W rendered fresh states).

    v1 (presetlib473.codex_param_mapping.v1): top-level "entries".
    v2 (presetlib473.codex_param_mapping.v2): union of "v1_entries_preserved"
    + "new_pinned_entries" (same entry contract: census_param_id /
    xml_position / domain-or-num_steps); dedupe by census_param_id with v1
    provenance kept first (the v2 writer already guarantees disjoint sets —
    the dedupe is a shape guard, not a semantic filter)."""
    if "entries" in mapping:
        return list(mapping["entries"])
    union: List[Dict[str, Any]] = []
    seen: set = set()
    for source in ("v1_entries_preserved", "new_pinned_entries"):
        for entry in mapping.get(source, []):
            pid = str(entry.get("census_param_id"))
            if pid in seen:
                continue
            seen.add(pid)
            union.append(entry)
    return union


# ---------------------------------------------------------------------------
# candidate vector extraction (vendor XML read-only)


def extract_preset_vector(xml_path: Path, preset_name: str) -> Optional[List[str]]:
    root = ET.parse(xml_path).getroot()  # read-only
    for preset in root.findall("Preset"):
        if preset.get("Name", "") == preset_name:
            params = preset.find("PresetData/Parameters[@Type='RealWorld']")
            return (params.text or "").split() if params is not None else []
    return None


# ---------------------------------------------------------------------------
# Leg W: CODEX keyboard-class via mapping table


def leg_w(args: argparse.Namespace, artifacts: Path, summary: Dict[str, Any],
          save_summary) -> List[Dict[str, Any]]:
    shortlist = json.loads(Path(args.catalog_dir, "codex_keyboard_shortlist.json")
                           .read_text(encoding="utf-8"))
    mapping = json.loads(Path(args.mapping_table).read_text(encoding="utf-8"))
    entries = load_mapping_entries(mapping)
    candidates = shortlist.get("presets", [])[: args.limit]
    xml_path = Path(args.codex_xml)

    results: List[Dict[str, Any]] = []
    # dynamic instrument resolution (459 lesson: name matching is the stable
    # contract; identifiers drift with WaveShell versions)
    listing = zmq_command(args.kernel_zmq, {"cmd": "plugin_list_available",
                                            "limit": 2000, "command_timeout_ms": 120000})
    if str(listing.get("status", "")) != "ok":
        return [{"candidate": "PRECHECK", "class": "environment",
                 "fail_phase": "precheck",
                 "fail_reason": f"plugin_list_available failed: {json.dumps(listing)[:300]}"}]
    instrument_rows = [row for row in rows_of(listing.get("plugins"))
                       if bool(row.get("is_instrument"))]
    selected = [row for row in instrument_rows
                if CODEX_NEEDLE in str(row.get("name", "")).lower()]
    # run_20261122_211116 defect guard: zero entries means a loader/consumer
    # shape mismatch — refusing to render fresh states silently.
    if not entries:
        return [{"candidate": "PRECHECK", "class": "command_defect",
                 "fail_phase": "precheck",
                 "fail_reason": "mapping table yielded zero entries "
                                "(loader/consumer shape mismatch?) - refusing "
                                "fresh-state renders"}]
    summary["leg_w"] = {"instrument_inventory_count": len(instrument_rows),
                        "codex_matches": [{"name": str(r.get("name")),
                                           "identifier": str(r.get("identifier"))}
                                          for r in selected[:5]],
                        "mapping_entries": len(entries),
                        "candidate_count": len(candidates)}
    save_summary()
    if not selected:
        return [{"candidate": "PRECHECK", "class": "environment",
                 "fail_phase": "precheck",
                 "fail_reason": "needle 'codex' not in instrument inventory (WaveShell scan precondition)"}]
    identifier = str(selected[0].get("identifier") or "")

    base_fixture = Path(args.lesson_project)
    for candidate in candidates:
        slug = re.sub(r"[^a-z0-9]+", "_", candidate["name"].strip().lower()).strip("_")[:48]
        tag = f"legw_{slug}"
        result: Dict[str, Any] = {"leg": "W", "candidate": candidate["name"],
                                  "class": None, "fail_phase": None, "fail_reason": None}
        results.append(result)

        def env_fail(phase: str, reason: str) -> Dict[str, Any]:
            result.update({"class": "environment", "fail_phase": phase, "fail_reason": reason})
            return result

        def defect_fail(phase: str, reason: str) -> Dict[str, Any]:
            result.update({"class": "command_defect", "fail_phase": phase, "fail_reason": reason})
            return result

        # ---- fixture (XML edit: melody refill; vendor files untouched) ----
        fixture_path = artifacts / f"fixture_{tag}.xml"
        fixture_info = build_fixture(base_fixture, fixture_path)
        result["fixture"] = {"path": str(fixture_path), **fixture_info}
        if fixture_info["theme_clip_refilled_notes"] != len(MELODY_NOTES):
            return defect_fail("fixture", "theme clip refill note count mismatch")
        save_summary()

        try:
            reply = zmq_command(args.kernel_zmq, {"cmd": "open_project",
                                                  "file_path": str(fixture_path.resolve()),
                                                  "command_timeout_ms": 120000})
            if str(reply.get("status", "")) != "ok":
                return defect_fail("fixture", f"open_project failed: {json.dumps(reply)[:300]}")
            state = zmq_command(args.kernel_zmq, {"cmd": "get_project_state",
                                                  "command_timeout_ms": 60000})
            tracks = track_map_from_state(state)
            result["tracks_seen"] = sorted(tracks)
            melody_ids = [tracks[n]["track_id"] for n in MELODY_TRACK_NAMES
                          if n in tracks and tracks[n]["track_id"]]
            if len(melody_ids) != len(MELODY_TRACK_NAMES):
                return defect_fail("fixture", f"melody/theme tracks not found: {result['tracks_seen']}")

            # delete existing Surge instances on the melody/theme tracks
            for name in MELODY_TRACK_NAMES:
                for plugin in tracks[name]["plugins"]:
                    pid = plugin["plugin_id"]
                    if not pid:
                        continue
                    # 装置修复（run_20261122_211001 mount 相证）：只删被替换的源乐器
                    # Surge；内建件（Volume & Pan/Level Meter）不可删也不该删。
                    if "surge" not in str(plugin.get("name", "")).lower():
                        continue
                    del_reply = zmq_command(args.kernel_zmq, {"cmd": "delete_plugin",
                                                              "plugin_id": pid,
                                                              # 装置修复：内核契约要求 track_id（run_20261122_210705 mount 相证）
                                                              "track_id": tracks[name]["track_id"],
                                                              # 装置修复：内核契约还要求 plugin_item_id（run_20261122_210827 mount 相证；
                                                              # 470 回执同值双键先例）
                                                              "plugin_item_id": pid,
                                                              "command_timeout_ms": 60000})
                    if str(del_reply.get("status", "")) != "ok":
                        return defect_fail("mount", f"delete_plugin {pid} failed: "
                                                   f"{json.dumps(del_reply)[:200]}")
            # instantiate CODEX on both melody voices
            plugin_ids: List[str] = []
            for track_id in melody_ids:
                inst = zmq_command(args.kernel_zmq, {"cmd": "instantiate_plugin",
                                                     "track_id": track_id,
                                                     "plugin_identifier": identifier,
                                                     "command_timeout_ms": 120000})
                if str(inst.get("status", "")) != "ok":
                    return defect_fail("mount", f"instantiate_plugin failed: "
                                               f"{json.dumps(inst)[:300]}")
                plugin_ids.append(str(inst.get("plugin_id") or inst.get("node_id") or ""))
            time.sleep(2.0)  # async external-plugin load window (309 contract)
            result["mount"] = {"identifier": identifier, "plugin_ids": plugin_ids}
            save_summary()

            # ---- apply mapping subset (withheld disclosed; never silent) ----
            vector = extract_preset_vector(xml_path, candidate["name"])
            if vector is None:
                return defect_fail("apply", "preset vector missing in vendor XML")
            apply_report: Dict[str, Any] = {"applied": [], "withheld": [],
                                            "verify_failures": []}
            melody_track = melody_ids[0]
            melody_plugin = plugin_ids[0]
            surface = capture_param_surface(args.kernel_zmq, melody_track, melody_plugin)
            if not surface.get("ok"):
                return defect_fail("apply", f"param surface capture failed: {surface.get('error')}")
            surface_rows = surface["rows"]
            result["param_surface_rows"] = len(surface_rows)
            for entry in entries:
                pos = entry["xml_position"]
                token = vector[pos] if pos < len(vector) else "*"
                if token == "*":
                    apply_report["withheld"].append(
                        {"param_id": entry["census_param_id"],
                         "reason": "preset leaves slot unchanged (*)"})
                    continue
                normalized = normalize_entry_value(entry, token)
                if normalized is None:
                    apply_report["withheld"].append(
                        {"param_id": entry["census_param_id"],
                         "reason": "entry lacks usable normalization domain"})
                    continue
                # run_20261122_211116 dry-run finding: a pinned slot may hold
                # tokens that are invalid for the pinned parameter in OTHER
                # presets (e.g. v1 anchor LFO4 Sync Rate, 17 steps, seeing
                # 100/70.1 at its slot) — writing such a value would be
                # clamped into garbage by the kernel. Withhold per entry
                # (fail-honest), never silently count as applied.
                if not (-1e-9 <= normalized <= 1.0 + 1e-9):
                    apply_report["withheld"].append(
                        {"param_id": entry["census_param_id"],
                         "reason": "token_out_of_param_domain",
                         "token": token, "normalized": normalized,
                         "num_steps": entry.get("num_steps")})
                    continue
                write = write_param_normalized(args.kernel_zmq, melody_track,
                                               melody_plugin, entry["census_param_id"],
                                               normalized, surface_rows)
                (apply_report["applied" if write.get("verified") else "verify_failures"]
                 .append(write))
            # mirror the same writes onto the theme-track instance
            if len(plugin_ids) > 1 and plugin_ids[1]:
                for entry in entries:
                    pos = entry["xml_position"]
                    token = vector[pos] if pos < len(vector) else "*"
                    if token == "*":
                        continue
                    normalized = normalize_entry_value(entry, token)
                    if normalized is None or not (-1e-9 <= normalized <= 1.0 + 1e-9):
                        continue
                    write_param_normalized(args.kernel_zmq, melody_ids[1],
                                           plugin_ids[1], entry["census_param_id"],
                                           normalized, surface_rows)
            withheld_count = (mapping.get("stats", mapping.get("withheld_summary", {}))
                              .get("total_numbered",
                                   mapping.get("withheld_summary", {})
                                   .get("census_numbered_total", 0)) - len(entries))
            apply_report["withheld_unmapped_count"] = withheld_count
            apply_report["withheld_note"] = (
                "mapping table covers the evidence-pinned subset only (v1 offline "
                "anchors + v2 value_text-domain pins); the rest is withheld with "
                "reasons in the table (state-2 mapping, never silent)")
            result["apply"] = apply_report
            save_summary()
            if apply_report["verify_failures"]:
                return defect_fail("apply", f"{len(apply_report['verify_failures'])} "
                                           f"param writes failed readback verify")
        except Exception as exc:  # noqa: BLE001
            return env_fail("chain", f"exception: {exc}")

        # ---- render + verdict ----
        render_path = artifacts / "LISTENING" / f"{tag}.wav"
        render_path.parent.mkdir(parents=True, exist_ok=True)
        try:
            reply = zmq_command(args.kernel_zmq, {"cmd": "start_render",
                                                  "file_path": str(render_path.resolve()),
                                                  "bit_depth": 16,
                                                  "command_timeout_ms": 60000})
            if str(reply.get("status", "")) != "ok":
                return env_fail("render", f"start_render failed: {json.dumps(reply)[:300]}")
            deadline = time.time() + RENDER_WAIT_SEC
            while time.time() < deadline:
                time.sleep(2.0)
                if render_path.exists() and render_path.stat().st_size > 44:
                    time.sleep(2.0)
                    break
            if not render_path.exists() or render_path.stat().st_size <= 44:
                return defect_fail("render", f"render product missing after {RENDER_WAIT_SEC}s")
            peak = wav_max_abs(render_path)
            if "error" in peak:
                return env_fail("render", f"wav decode error: {peak.get('error')}")
            silent = (peak.get("peak_abs", 0) <= NON_SILENCE_THRESHOLD
                      or peak.get("rms_abs", 0.0) <= NON_SILENCE_RMS_THRESHOLD)
            result["render"] = {"wav": str(render_path), **peak}
            result["render_verdict"] = "SILENT" if silent else "NON-SILENT"
            result["class"] = "observation"
            print(f"[presetlib473] leg W {candidate['name']!r}: {result['render_verdict']} "
                  f"peak={peak.get('peak_dbfs')} dBFS applied={len(apply_report['applied'])} "
                  f"withheld={withheld_count}", flush=True)
        except Exception as exc:  # noqa: BLE001
            return env_fail("render", f"render exception: {exc}")
        save_summary()
    return results


# ---------------------------------------------------------------------------
# Leg S: Surge keyboard-class .fxp via the 459/467 channel


def leg_s(args: argparse.Namespace, artifacts: Path, summary: Dict[str, Any],
          save_summary) -> List[Dict[str, Any]]:
    shortlist = json.loads(Path(args.catalog_dir, "surge_keyboard_shortlist.json")
                           .read_text(encoding="utf-8"))
    candidates = [p for p in shortlist.get("presets", []) if p.get("header_ok", True)]
    candidates = candidates[: args.limit]
    results: List[Dict[str, Any]] = []
    if not Path(args.vitsrcpreset_exe).is_file():
        return [{"candidate": "PRECHECK", "class": "environment",
                 "fail_phase": "precheck",
                 "fail_reason": f"vitsrcpreset CLI missing: {args.vitsrcpreset_exe}"}]

    base_fixture = Path(args.lesson_project)
    surface_rows_cache: Optional[List[Dict[str, Any]]] = None

    for candidate in candidates:
        fxp_path = Path(args.surge_root) / "patches_factory" / \
            Path(candidate["relative_path"].replace("/", os.sep))
        slug = re.sub(r"[^a-z0-9]+", "_", candidate["name"].strip().lower()).strip("_")[:48]
        tag = f"legs_{slug}"
        result: Dict[str, Any] = {"leg": "S", "candidate": candidate["name"],
                                  "fxp": str(fxp_path),
                                  "class": None, "fail_phase": None, "fail_reason": None}
        results.append(result)

        def env_fail(phase: str, reason: str) -> Dict[str, Any]:
            result.update({"class": "environment", "fail_phase": phase, "fail_reason": reason})
            return result

        def defect_fail(phase: str, reason: str) -> Dict[str, Any]:
            result.update({"class": "command_defect", "fail_phase": phase, "fail_reason": reason})
            return result

        if not fxp_path.is_file():
            return env_fail("precheck", f"fxp missing: {fxp_path}")

        fixture_path = artifacts / f"fixture_{tag}.xml"
        fixture_info = build_fixture(base_fixture, fixture_path)
        result["fixture"] = {"path": str(fixture_path), **fixture_info}
        save_summary()

        try:
            reply = zmq_command(args.kernel_zmq, {"cmd": "open_project",
                                                  "file_path": str(fixture_path.resolve()),
                                                  "command_timeout_ms": 120000})
            if str(reply.get("status", "")) != "ok":
                return defect_fail("fixture", f"open_project failed: {json.dumps(reply)[:300]}")
            state = zmq_command(args.kernel_zmq, {"cmd": "get_project_state",
                                                  "command_timeout_ms": 60000})
            tracks = track_map_from_state(state)
            # fixture tracks already carry Surge instances — no mount needed
            targets: List[Tuple[str, str]] = []
            for name in MELODY_TRACK_NAMES:
                for plugin in tracks.get(name, {}).get("plugins", []):
                    if plugin["plugin_id"]:
                        targets.append((tracks[name]["track_id"], plugin["plugin_id"]))
                        break
            if not targets:
                return defect_fail("fixture", "no Surge instance found on melody/theme tracks")
            result["targets"] = [{"track_id": t, "plugin_id": p} for t, p in targets]

            # ---- live surface (once per run; plugin-global) ----
            if surface_rows_cache is None:
                surface = capture_param_surface(args.kernel_zmq, targets[0][0], targets[0][1])
                if not surface.get("ok"):
                    return defect_fail("surface", f"capture failed: {surface.get('error')}")
                surface_rows_cache = surface["rows"]
                # 装置修复：vitsrcpreset plan --surface 期望裸 []SurfaceRow 数组，
                # 不是 {rows:[...]} 包装（run_20261122_210705 chain 相 unmarshal 证）
                (artifacts / "surge_surface_rows.json").write_text(
                    json.dumps(surface_rows_cache, ensure_ascii=False, indent=1),
                    encoding="utf-8")
            result["param_surface_rows"] = len(surface_rows_cache)

            # ---- 459/467 channel: transcript + plan (--manifest <path>) ----
            transcript = run_vitsrcpreset(args.vitsrcpreset_exe,
                                          ["transcript", str(fxp_path)])
            (artifacts / f"transcript_{tag}.json").write_text(
                json.dumps(transcript, ensure_ascii=False, indent=1), encoding="utf-8")
            plan_args = ["plan", "--transcript",
                         str(artifacts / f"transcript_{tag}.json"),
                         "--surface", str(artifacts / "surge_surface_rows.json")]
            if args.adapter_manifest:
                plan_args += ["--manifest", args.adapter_manifest]
            plan = run_vitsrcpreset(args.vitsrcpreset_exe, plan_args)
            (artifacts / f"plan_{tag}.json").write_text(
                json.dumps(plan, ensure_ascii=False, indent=1), encoding="utf-8")
            plans = plan.get("plans") or []
            if not plans:
                return defect_fail("plan", f"vitsrcpreset produced no plan: {json.dumps(plan)[:300]}")
            p0 = plans[0]
            if p0.get("wavetable_risk"):
                result["class"] = "observation"
                result["render_verdict"] = "SKIPPED_WAVETABLE_RISK"
                result["render"] = {"skipped": True}
                print(f"[presetlib473] leg S {candidate['name']!r}: skipped (wavetable risk)", flush=True)
                save_summary()
                continue
            write_plan = p0.get("write_plan") or []
            if not write_plan:
                result["class"] = "observation"
                result["render_verdict"] = "SKIPPED_BRIDGE_EMPTY"
                result["render"] = {"skipped": True}
                print(f"[presetlib473] leg S {candidate['name']!r}: skipped (empty bridge plan)", flush=True)
                save_summary()
                continue
            result["plan_writes"] = len(write_plan)
            save_summary()

            # ---- typed writes + readback verify on the melody instance ----
            verify_failures: List[Dict[str, Any]] = []
            applied = 0
            for write in write_plan:
                param_id = str(write.get("param_id"))
                normalized = write.get("normalized_value")
                value = write.get("value")
                if normalized is None:
                    # typed domain value: surface carries min/max per row
                    row = next((r for r in surface_rows_cache
                                if str(r.get("param_id")) == param_id), None)
                    if row is None or row.get("max") in (None, 0):
                        verify_failures.append({"param_id": param_id,
                                                "error": "no normalized face"})
                        continue
                    normalized = float(value - row["min"]) / float(row["max"] - row["min"])
                write_result = write_param_normalized(args.kernel_zmq, targets[0][0],
                                                      targets[0][1], param_id,
                                                      float(normalized), surface_rows_cache)
                if write_result.get("verified"):
                    applied += 1
                else:
                    verify_failures.append(write_result)
            # mirror onto the theme instance
            if len(targets) > 1:
                for write in write_plan:
                    param_id = str(write.get("param_id"))
                    normalized = write.get("normalized_value")
                    value = write.get("value")
                    if normalized is None:
                        row = next((r for r in surface_rows_cache
                                    if str(r.get("param_id")) == param_id), None)
                        if row is None or row.get("max") in (None, 0):
                            continue
                        normalized = float(value - row["min"]) / float(row["max"] - row["min"])
                    write_param_normalized(args.kernel_zmq, targets[1][0], targets[1][1],
                                           param_id, float(normalized), surface_rows_cache)
            result["apply"] = {"applied": applied, "verify_failures": len(verify_failures)}
            save_summary()
            if verify_failures:
                return defect_fail("apply", f"{len(verify_failures)} writes failed readback verify")
        except Exception as exc:  # noqa: BLE001
            return env_fail("chain", f"exception: {exc}")

        # ---- render + verdict (shared with leg W shape) ----
        render_path = artifacts / "LISTENING" / f"{tag}.wav"
        render_path.parent.mkdir(parents=True, exist_ok=True)
        try:
            reply = zmq_command(args.kernel_zmq, {"cmd": "start_render",
                                                  "file_path": str(render_path.resolve()),
                                                  "bit_depth": 16,
                                                  "command_timeout_ms": 60000})
            if str(reply.get("status", "")) != "ok":
                return env_fail("render", f"start_render failed: {json.dumps(reply)[:300]}")
            deadline = time.time() + RENDER_WAIT_SEC
            while time.time() < deadline:
                time.sleep(2.0)
                if render_path.exists() and render_path.stat().st_size > 44:
                    time.sleep(2.0)
                    break
            if not render_path.exists() or render_path.stat().st_size <= 44:
                return defect_fail("render", f"render product missing after {RENDER_WAIT_SEC}s")
            peak = wav_max_abs(render_path)
            if "error" in peak:
                return env_fail("render", f"wav decode error: {peak.get('error')}")
            silent = (peak.get("peak_abs", 0) <= NON_SILENCE_THRESHOLD
                      or peak.get("rms_abs", 0.0) <= NON_SILENCE_RMS_THRESHOLD)
            result["render"] = {"wav": str(render_path), **peak}
            result["render_verdict"] = "SILENT" if silent else "NON-SILENT"
            result["class"] = "observation"
            print(f"[presetlib473] leg S {candidate['name']!r}: {result['render_verdict']} "
                  f"peak={peak.get('peak_dbfs')} dBFS applied={applied}", flush=True)
        except Exception as exc:  # noqa: BLE001
            return env_fail("render", f"render exception: {exc}")
        save_summary()
    return results


def run_vitsrcpreset(cli: str, args_list: List[str]) -> Dict[str, Any]:
    out = subprocess.run([cli, *args_list], capture_output=True, text=True, timeout=600)
    if out.returncode != 0:
        raise RuntimeError(f"vitsrcpreset {' '.join(args_list)} exit {out.returncode}: "
                           f"{out.stderr.strip()[:400]}")
    return json.loads(out.stdout)


# ---------------------------------------------------------------------------
# --probe-ranges: live value_text round-trip range oracle (Leg W pre-phase)


def probe_ranges(args: argparse.Namespace, artifacts: Path,
                 summary: Dict[str, Any]) -> int:
    """For each numbered param on a fresh CODEX instance: write normalized 0
    then 1, record new_value_text from the handler echo — the plugin's own
    display strings give the real-world range endpoints (Phase 2 mapping
    extension oracle). One pass; range data is plugin-global."""
    listing = zmq_command(args.kernel_zmq, {"cmd": "plugin_list_available",
                                            "limit": 2000, "command_timeout_ms": 120000})
    if str(listing.get("status", "")) != "ok":
        print(f"[presetlib473] probe-ranges: plugin_list_available failed", flush=True)
        return EXIT_ENV
    instruments = [row for row in rows_of(listing.get("plugins"))
                   if bool(row.get("is_instrument"))]
    selected = [row for row in instruments if CODEX_NEEDLE in str(row.get("name", "")).lower()]
    if not selected:
        print("[presetlib473] probe-ranges: 'codex' not in inventory", flush=True)
        return EXIT_ENV
    reply = zmq_command(args.kernel_zmq, {"cmd": "add_track", "command_timeout_ms": 60000})
    if str(reply.get("status", "")) != "ok":
        print("[presetlib473] probe-ranges: add_track failed", flush=True)
        return EXIT_ENV
    track_id = str(reply.get("track_id") or "")
    inst = zmq_command(args.kernel_zmq, {"cmd": "instantiate_plugin",
                                         "track_id": track_id,
                                         "plugin_identifier": str(selected[0].get("identifier") or ""),
                                         "command_timeout_ms": 120000})
    if str(inst.get("status", "")) != "ok":
        print("[presetlib473] probe-ranges: instantiate failed", flush=True)
        return EXIT_ENV
    plugin_id = str(inst.get("plugin_id") or inst.get("node_id") or "")
    time.sleep(2.0)
    surface = capture_param_surface(args.kernel_zmq, track_id, plugin_id)
    if not surface.get("ok"):
        print("[presetlib473] probe-ranges: surface capture failed", flush=True)
        return EXIT_ENV
    ranges: List[Dict[str, Any]] = []
    for row in surface["rows"]:
        param_id = str(row.get("param_id"))
        entry: Dict[str, Any] = {"param_id": param_id, "name": row.get("name")}
        for endpoint, value in (("min", 0.0), ("max", 1.0)):
            reply = zmq_command(args.kernel_zmq, {"cmd": "set_plugin_param",
                                                  "track_id": track_id,
                                                  "plugin_id": plugin_id,
                                                  "param_id": param_id,
                                                  "normalized_value": value,
                                                  "command_timeout_ms": 60000})
            entry[f"text_at_{endpoint}"] = str(reply.get("new_value_text", ""))
        ranges.append(entry)
    out_path = artifacts / "codex_value_text_ranges.json"
    out_path.write_text(json.dumps({"schema": "presetlib473.value_text_ranges.v1",
                                    "rows": ranges}, ensure_ascii=False, indent=1),
                        encoding="utf-8")
    summary["probe_ranges"] = {"row_count": len(ranges), "artifact": str(out_path)}
    print(f"[presetlib473] probe-ranges: {len(ranges)} rows -> {out_path}", flush=True)
    return EXIT_CHAIN_COMPLETE


# ---------------------------------------------------------------------------
# main


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 keys apply+render leg driver (zero-LLM; never boots/stops stack)")
    parser.add_argument("--leg", default="all", choices=["W", "S", "all"])
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555")
    parser.add_argument("--artifacts-dir", required=True)
    parser.add_argument("--repo-root", default=str(Path(__file__).resolve().parents[1]))
    parser.add_argument("--lesson-project", default="")
    parser.add_argument("--catalog-dir", default="")
    parser.add_argument("--mapping-table", default="")
    parser.add_argument("--codex-xml", default=(r"C:\Program Files (x86)\Waves\Plug-Ins V17"
                                                r"\CODEX.bundle\Contents\Resources\Presets\1000.xml"))
    parser.add_argument("--surge-root", default=r"C:\ProgramData\Surge XT")
    parser.add_argument("--vitsrcpreset-exe", default="")
    parser.add_argument("--adapter-manifest", default="",
                        help="optional surge-xt.manifest.json for the 467 manifest-driven leg")
    parser.add_argument("--limit", type=int, default=3,
                        help="candidates per leg (lead's Phase 2 budget knob)")
    parser.add_argument("--mode", default="render", choices=["render", "probe-ranges"])
    args = parser.parse_args()

    if os.environ.get("VIT_PRESETLIB473_CONFIRM") != "1":
        print("REFUSED: VIT_PRESETLIB473_CONFIRM != 1 (run gate). No side effects.", flush=True)
        return EXIT_ENV

    repo_root = Path(args.repo_root)
    if not args.lesson_project:
        args.lesson_project = str(repo_root / "coord/runs/SRC-PRESET-AGENT-1"
                                  / "timbre_demo_20261121/lesson_project.xml")
    if not args.catalog_dir:
        args.catalog_dir = str(repo_root / "coord/runs/PRESET-LIB-KEYS-1/catalog")
    if not args.mapping_table:
        args.mapping_table = str(repo_root / "coord/runs/PRESET-LIB-KEYS-1/mapping"
                                 / "codex_param_mapping.v1.json")
    if not args.vitsrcpreset_exe:
        args.vitsrcpreset_exe = str(Path(args.artifacts_dir).resolve().parent.parent
                                    / "bin" / "vitsrcpreset.exe")
    if args.adapter_manifest and args.adapter_manifest.strip():
        pass  # passed through to the plan invocation below

    artifacts = Path(args.artifacts_dir).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    stamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    summary: Dict[str, Any] = {
        "card": "PRESET-LIB-KEYS-1 (473) keys apply+render",
        "stamp": stamp,
        "artifacts_dir": str(artifacts),
        "leg": args.leg,
        "mode": args.mode,
        "limit": args.limit,
        "melody_notes_count": len(MELODY_NOTES),
        "phases": {},
        "results": [],
    }

    def save_summary() -> None:
        (artifacts / "keys_apply_render_summary.json").write_text(
            json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")

    if args.mode == "probe-ranges":
        wait_kernel_zmq(args.kernel_zmq, 30.0)
        code = probe_ranges(args, artifacts, summary)
        save_summary()
        return code

    # ---- render mode ----
    try:
        wait_kernel_zmq(args.kernel_zmq, 30.0)
    except Exception as exc:  # noqa: BLE001
        summary["exit_code"] = EXIT_ENV
        summary["exit_class"] = "environment"
        summary["fail_reason"] = f"kernel ZMQ not reachable: {exc}"
        save_summary()
        return EXIT_ENV

    results: List[Dict[str, Any]] = []

    def _as_result_list(x: Any) -> List[Dict[str, Any]]:
        # 装置修复（lead 首跑发现）：leg_w/leg_s 的早退路径 return 单个 result dict
        # （env_fail/defect_fail 返回值），extend(dict) 会迭代出字符串键。归一化。
        if isinstance(x, dict):
            return [x]
        return list(x or [])

    if args.leg in ("W", "all"):
        results.extend(_as_result_list(leg_w(args, artifacts, summary, save_summary)))
    if args.leg in ("S", "all"):
        results.extend(_as_result_list(leg_s(args, artifacts, summary, save_summary)))
    summary["results"] = results

    env_failures = sum(1 for r in results if r.get("class") == "environment")
    defect_failures = sum(1 for r in results if r.get("class") == "command_defect")
    if env_failures:
        summary["exit_code"] = EXIT_ENV
        summary["exit_class"] = "environment"
    elif defect_failures:
        summary["exit_code"] = EXIT_CMD_DEFECT
        summary["exit_class"] = "command_defect"
    else:
        summary["exit_code"] = EXIT_CHAIN_COMPLETE
        summary["exit_class"] = "chain_complete"
    save_summary()
    verdicts = {f"{r.get('leg')}:{r.get('candidate', 'PRECHECK')}":
                r.get("render_verdict", r.get("class")) for r in results}
    print(f"[presetlib473] CHAIN COMPLETE exit={summary['exit_code']} "
          f"verdicts={json.dumps(verdicts, ensure_ascii=False)}", flush=True)
    return int(summary["exit_code"])


if __name__ == "__main__":
    sys.exit(main())
