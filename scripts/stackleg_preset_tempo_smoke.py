#!/usr/bin/env python3
"""472 STACKLEG-PRESET-TEMPO-1 leg assertion body (zero-LLM; never boots or
stops the stack).

The lifecycle owner is scripts/run_stackleg_preset_tempo_smoke.ps1 (lease gate,
ports, recents snapshot/restore, 351 isolation, stack start/teardown, report).
This file is the deterministic assertion body the ps1 launches, mirroring the
454 pattern (run_yue_transfer_smoke.ps1 + yue_transfer_smoke.py): pattern
functions are COPIED from the 466/468 devices (copy over premature
abstraction; those device files are not modified).

Leg A -- 470 preset channel matrix (kernel ZMQ REQ, tcp://127.0.0.1:5555):
  for each selector (twin3 / one / codex / element / flow_motion / ovox,
  needles resolved dynamically against plugin_list_available is_instrument
  rows -- 459 lesson: identifiers drift, name matching is the contract):
    new_project (busy-retry) -> save_as_project fixture (run dir) -> add_track
    -> instantiate_plugin -> get_project_state visibility -> plugin_list_programs
    -> honest unit_info_status / wrapper_program_count / source / programs dump
    -> if program_count > 0: pick a keyboard-class program (word-boundary
       keys/piano/clav/organ/rhodes/wurli/ep, picked name recorded) ->
       plugin_set_program (applied/method/readback recorded verbatim)
       -> insert_midi_clip(16 beats) + add_midi_notes(466 arpeggio) +
       get_midi_clip_notes count readback -> start_render(bit_depth 16) ->
       poll wav -> meter -> render_verdict SILENT | NON-SILENT.
  Three honest observation states per plugin (none of them is a failure):
    program_channel_rendered   list present, keyboard program picked+applied,
                               offline render metered (SILENT | NON-SILENT)
    no_program_list            program_count == 0 / source none (470 态②
                               expectation for FabFilter/Waves wrappers)
    no_unit_info               unit_info_status in {no_interface,
                               no_platform_data} (IUnitInfo query failed)
  Additional recorded-only outcomes (verbatim, matrix continues):
    program_apply_failed       plugin_set_program replied an error for a
                               well-formed request -- 470 unknown territory,
                               recorded honestly, no render issued
    keyboard_program_absent    list present but no keyboard-class name --
                               no set_program, no render (preset question
                               stays open for this plugin)
  Fail classes: command_defect (mount/clip/render chain defect; matrix
  continues), environment (transport/precheck; matrix aborts).

Leg B -- 457 set_tempo application (agent HTTP /agent/invoke, zero-LLM):
  [real mode] POST /agent/authority {authority_mode:"full_project_access"}
  -> POST /agent/invoke {tool:"set_tempo", args:{bpm}, confirmed:true,
     source:"ask_vit_webui_beatpad"} -> beatPadApi semantics: status ok +
     result.bpm echo within 0.01 BPM (READBACK_TOLERANCE_BPM).
  -> independent readback, PASS if EITHER route confirms within 0.01:
       route get_project_state : /agent/invoke get_project_state ->
               result.music_context.tempo_bpm (kernel truth; same extraction
               as agent/internal/edu/command.go musicContextSnapshot)
       route ui_state          : GET /agent/ui/state -> bpm/tempo key family
               (uiTransportState keys: transport.bpm / transport.tempo /
               bpm / tempo / tempo_bpm / music_context.tempo_bpm)
     requires_confirmation / risk_level are recorded as-is (RiskUndoable ->
     free-confirmation expected; authority/governance behavior never edited).
  [mock mode --agent-base + --mock] the e2e mockAgentServer (471) only scripts
  the set_tempo echo face: authority POST and both readback routes are
  recorded as skipped_mock (honest), the echo assertion runs unchanged.

Env gate: VIT_STACKLEG_CONFIRM=1 (absent => exit 5 refusal, zero side
effects) -- defense in depth on top of the ps1; direct invocation without the
gate never touches HTTP/ZMQ.

Exit codes (contract, fixed before execution):
  0 = both legs completed with valid observations / PASS
  1 = functional FAIL (Leg B application or readback outside contract while
      the stack answered -- the real 457 open question)
  2 = environment (stack/transport/precheck/busy-beyond-budget)
  4 = device_defect (Leg A mount/clip/render chain defect on at least one
      plugin; matrix continues)
  5 = usage / gate refusal
Stop-loss (AGENTS.md section 8): same-shape failure twice across runs at the
same deterministic breakpoint -> stop, keep artifacts, escalate; no rerun, no
assertion weakening.
"""
from __future__ import annotations

import argparse
import json
import math
import os
import re
import struct
import sys
import time
import urllib.error
import urllib.request
import wave
from pathlib import Path
from typing import Any, Dict, List, Optional

try:
    import zmq
except ImportError:
    zmq = None  # Leg B is HTTP-only and still runs; Leg A refuses honestly.

EXIT_OK, EXIT_FUNC_FAIL, EXIT_ENV, EXIT_DEFECT, EXIT_USAGE = 0, 1, 2, 4, 5

# 466 r2 render contract (14/14 PASS): int16 thresholds + same arpeggio.
CLIP_LENGTH_BEATS = 16.0
RENDER_WAIT_SEC = 240.0
NON_SILENCE_PEAK = 500          # max |sample| out of int16 full scale (309)
NON_SILENCE_RMS = 20.0
ARPEGGIO = [72, 76, 79, 84, 79, 76] + [72, 76, 79, 84, 79, 76] + [72, 74, 76, 79]
READBACK_TOLERANCE_BPM = 0.01   # beatPadApi READBACK_TOLERANCE_BPM
BUSY_RETRY_ATTEMPTS = 8
BUSY_RETRY_DELAY_SEC = 3.0

# Selector needles matched against plugin_list_available instrument names
# (lowercase substring; uniqueness verified against the 466 r2 census
# 2026-11-22: each needle hits exactly one of the 17 instruments).
LEG_A_SELECTORS: List[Dict[str, str]] = [
    {"selector": "twin3", "needle": "twin 3",
     "reference_identifier": "VST3-Twin 3-dbb58485-790dfca9"},
    {"selector": "one", "needle": "one",
     "reference_identifier": "VST3-One-cfe5d24e-ec3eed50"},
    {"selector": "codex", "needle": "codex",
     "reference_identifier": "VST3-CODEX Stereo-695648d-76899406"},
    {"selector": "element", "needle": "element",
     "reference_identifier": "VST3-Element Stereo-695648d-2b9a3d49"},
    {"selector": "flow_motion", "needle": "flow motion",
     "reference_identifier": "VST3-Flow Motion Stereo-695648d-85502029"},
    {"selector": "ovox", "needle": "ovox",
     "reference_identifier": "VST3-OVox Instrument Stereo-695648d-a1f7be54"},
]

# 472 v3 (run_20261122_192319 lesson, §8 hypothesis-narrowing): env override for
# the matrix ORDER (comma list of selectors; default order unchanged) plus a
# longer programs-phase socket timeout to discriminate "slow" (plugin COM call
# returns eventually) from "dead" (message-thread self-deadlock, never returns).
LEG_A_ORDER_ENV = "VIT_STACKLEG_LEG_A_ORDER"
PROGRAMS_SOCKET_TIMEOUT_MS = 300000


def effective_leg_a_selectors() -> List[Dict[str, str]]:
    order = os.environ.get(LEG_A_ORDER_ENV, "").strip()
    if not order:
        return LEG_A_SELECTORS
    by_name = {spec["selector"]: spec for spec in LEG_A_SELECTORS}
    ordered: List[Dict[str, str]] = []
    for name in [part.strip() for part in order.split(",") if part.strip()]:
        if name in by_name:
            spec = by_name.pop(name)
            ordered.append(spec)
        else:
            print(f"[stackleg] order override: unknown selector {name!r} ignored",
                  flush=True)
    ordered.extend(by_name.values())  # unlisted selectors keep default tail order
    return ordered

# Keyboard-class program picker (card: 挑键盘类程序). Word-boundary regex so
# "step"/"deep" never match; standalone "ep" counts (electric-piano shorthand).
KEYBOARD_PROGRAM_RE = re.compile(
    r"(^|[^a-z])(keys?|piano|clav(inet)?|organ|rhodes|wurli|e\.?p)([^a-z]|$)",
    re.IGNORECASE)

PARAM_ROW_KEYS = ("param_id", "name", "value", "normalized_value",
                  "min", "max", "is_discrete", "num_steps")


def require_gate() -> None:
    if os.environ.get("VIT_STACKLEG_CONFIRM") != "1":
        print("REFUSED: VIT_STACKLEG_CONFIRM != 1 (run gate). No side effects.",
              flush=True)
        sys.exit(EXIT_USAGE)


# ----------------------------- ZMQ (Leg A) -----------------------------------

def zmq_command(url: str, payload: Dict[str, Any],
                timeout_ms: int = 60000) -> Dict[str, Any]:
    """Single REQ/REP round trip; tolerant payload.legacy_reply unwrap (468
    device pattern; 466 shape passes through unchanged)."""
    if zmq is None:
        raise RuntimeError("pyzmq unavailable — Leg A cannot run (pip install pyzmq)")
    ctx = zmq.Context.instance()
    sock = ctx.socket(zmq.REQ)
    sock.setsockopt(zmq.LINGER, 0)
    sock.setsockopt(zmq.RCVTIMEO, timeout_ms)
    sock.setsockopt(zmq.SNDTIMEO, timeout_ms)
    try:
        sock.connect(url)
        sock.send_string(json.dumps(payload, ensure_ascii=False))
        raw = sock.recv()
        text = raw.decode("utf-8", errors="replace") if isinstance(raw, bytes) else raw
        reply = json.loads(text)
        if isinstance(reply, dict) and isinstance(reply.get("payload"), dict):
            inner = reply["payload"].get("legacy_reply")
            if isinstance(inner, dict):
                return inner
        return reply if isinstance(reply, dict) else {}
    finally:
        sock.close(0)


def is_busy_reply(reply: Dict[str, Any]) -> bool:
    blob = json.dumps(reply, ensure_ascii=False).lower()
    return "busy rendering" in blob or "engine is busy" in blob


def zmq_command_busy_retry(url: str, payload: Dict[str, Any],
                           timeout_ms: int = 60000) -> Dict[str, Any]:
    """466 r2 fix generalized: legs raced the previous leg's render
    finalization ("Engine is busy rendering") — retry with backoff."""
    reply: Dict[str, Any] = {}
    for attempt in range(BUSY_RETRY_ATTEMPTS):
        reply = zmq_command(url, payload, timeout_ms)
        if str(reply.get("status", "")).lower() in {"ok", "success"}:
            return reply
        if not is_busy_reply(reply):
            return reply
        time.sleep(BUSY_RETRY_DELAY_SEC)
    return reply


def kernel_alive_probe(url: str, timeout_ms: int = 30000) -> bool:
    """Wedge guard after a per-plugin ZMQ timeout (472 device v2, lead hot-fix;
    lesson run_20261122_191813): a cheap liveness probe — if even this gets no
    reply the kernel/transport is wedged and a leg-wide environment abort is
    justified; if it answers, only the one plugin's COM call stalled and the
    matrix continues with that plugin recorded as an honest no-reply timeout."""
    try:
        zmq_command(url, {"cmd": "get_project_state", "command_timeout_ms": timeout_ms},
                    timeout_ms=timeout_ms)
        return True
    except Exception:  # noqa: BLE001
        return False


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
        return {"error": f"unexpected sample width {width}",
                "channels": channels, "frames": frames}
    count = len(raw) // 2
    samples = struct.unpack("<%dh" % count, raw[: count * 2])
    peak = max(abs(sample) for sample in samples) if samples else 0
    dbfs = round(20 * math.log10(peak / 32768.0), 2) if peak > 0 else -120.0
    square_sum = sum(float(s) * float(s) for s in samples)
    rms = math.sqrt(square_sum / count) if count else 0.0
    rms_dbfs = round(20 * math.log10(rms / 32768.0), 2) if rms > 0 else -120.0
    return {"channels": channels, "frames": frames, "peak_abs": peak,
            "peak_dbfs": dbfs, "rms_abs": round(rms, 2), "rms_dbfs": rms_dbfs}


def check_visibility(state_reply: Dict[str, Any], track_id: str,
                     plugin_id: str, plugin_name: str) -> Dict[str, Any]:
    evidence: Dict[str, Any] = {"track_id": track_id, "want_plugin_id": plugin_id,
                                "top_level_plugin_names": [], "matched_by": None,
                                "ok": False}
    for track in rows_of(state_reply.get("tracks")):
        if str(track.get("track_id") or track.get("id") or "") != track_id:
            continue
        plugin_rows = rows_of(track.get("plugins"))
        evidence["top_level_plugin_names"] = [str(r.get("name", "")) for r in plugin_rows]
        for row in plugin_rows:
            row_id = str(row.get("plugin_id") or row.get("id") or row.get("item_id") or "")
            if row_id and row_id == plugin_id:
                evidence["matched_by"] = "id"
                break
        if evidence["matched_by"] is None:
            for row in plugin_rows:
                if plugin_name and str(row.get("name", "")) == plugin_name:
                    evidence["matched_by"] = "name"
                    break
        break
    evidence["ok"] = evidence["matched_by"] is not None
    return evidence


def run_leg_a_plugin(url: str, spec: Dict[str, str], instrument_rows: List[Dict[str, Any]],
                     artifacts_dir: Path, save_summary) -> Dict[str, Any]:
    """One instrument through the 470 program channel. Never raises."""
    selector = spec["selector"]
    needle = spec["needle"]
    result: Dict[str, Any] = {"selector": selector, "needle": needle,
                              "reference_identifier": spec.get("reference_identifier", ""),
                              "class": None, "fail_phase": None, "fail_reason": None}
    phases: Dict[str, Any] = {}
    result["phases"] = phases

    def env_fail(phase: str, reason: str) -> Dict[str, Any]:
        result["class"] = "environment"
        result["fail_phase"] = phase
        result["fail_reason"] = reason[:400]
        return result

    def defect_fail(phase: str, reason: str) -> Dict[str, Any]:
        result["class"] = "command_defect"
        result["fail_phase"] = phase
        result["fail_reason"] = reason[:400]
        return result

    # ---- precheck: dynamic needle resolution over the live inventory ----
    selected = [r for r in instrument_rows if needle in str(r.get("name", "")).lower()]
    phases["precheck"] = {"matched": [{"name": str(r.get("name", "")),
                                       "identifier": str(r.get("identifier", ""))}
                                      for r in selected[:5]]}
    save_summary()
    if not selected:
        return env_fail("precheck",
                        f"needle {needle!r} not in instrument inventory "
                        f"(instruments={len(instrument_rows)}) — scan precondition hand-over")
    chosen = selected[0]
    plugin_identifier = str(chosen.get("identifier") or "")

    # ---- fixture + mount (301/309/466 contract) ----
    fixture_path = artifacts_dir / f"stackleg_fixture_{selector}.vit"
    try:
        reply = zmq_command_busy_retry(url, {"cmd": "new_project",
                                             "command_timeout_ms": 60000})
        if str(reply.get("status", "")) not in {"ok", "success"}:
            if is_busy_reply(reply):
                return env_fail("fixture",
                                f"new_project busy beyond retry budget "
                                f"({BUSY_RETRY_ATTEMPTS}x{BUSY_RETRY_DELAY_SEC}s)")
            return defect_fail("fixture", f"new_project failed: {json.dumps(reply)[:400]}")
        reply = zmq_command_busy_retry(url, {"cmd": "save_as_project",
                                             "file_path": str(fixture_path.resolve()),
                                             "command_timeout_ms": 60000})
        if str(reply.get("status", "")) not in {"ok", "success"}:
            return defect_fail("fixture", f"save_as_project failed: {json.dumps(reply)[:400]}")
        reply = zmq_command_busy_retry(url, {"cmd": "add_track", "command_timeout_ms": 60000})
        if str(reply.get("status", "")) != "ok":
            return defect_fail("fixture", f"add_track failed: {json.dumps(reply)[:400]}")
        track_id = str(reply.get("track_id") or "")
        if not track_id:
            return defect_fail("fixture",
                               f"add_track returned no track_id: {json.dumps(reply)[:400]}")
    except Exception as exc:  # noqa: BLE001
        return env_fail("fixture", f"setup exception: {exc}")
    phases["fixture"] = {"track_id": track_id, "fixture": str(fixture_path)}
    save_summary()

    try:
        reply = zmq_command_busy_retry(url, {"cmd": "instantiate_plugin",
                                             "track_id": track_id,
                                             "plugin_identifier": plugin_identifier,
                                             "command_timeout_ms": 120000})
    except Exception as exc:  # noqa: BLE001
        return env_fail("instantiate", f"mount command exception: {exc}")
    plugin_id = str(reply.get("plugin_id") or reply.get("node_id") or "")
    plugin_name = str(reply.get("plugin_name") or "")
    phases["instantiate"] = {"status": reply.get("status"), "plugin_name": plugin_name,
                             "plugin_id": plugin_id, "plugin_identifier": plugin_identifier}
    save_summary()
    if str(reply.get("status", "")) != "ok":
        return defect_fail("instantiate", f"mount status={reply.get('status')!r}")
    if not plugin_id:
        return defect_fail("instantiate", "mount ok but no plugin_id echoed")

    time.sleep(2.0)  # async external-plugin load window (309 contract)
    try:
        state = zmq_command_busy_retry(url, {"cmd": "get_project_state",
                                             "command_timeout_ms": 60000})
        visibility = check_visibility(state, track_id, plugin_id, plugin_name)
        phases["instantiate"]["visibility"] = visibility
        save_summary()
        if not visibility["ok"]:
            return defect_fail("instantiate", f"mounted plugin not visible: {json.dumps(visibility)[:400]}")
    except Exception as exc:  # noqa: BLE001
        return env_fail("instantiate", f"visibility check exception: {exc}")

    # ---- 470 program channel: plugin_list_programs (honest three-state) ----
    try:
        reply = zmq_command_busy_retry(url, {"cmd": "plugin_list_programs",
                                             "plugin_id": plugin_id,
                                             "command_timeout_ms": 120000},
                                       timeout_ms=PROGRAMS_SOCKET_TIMEOUT_MS)
    except Exception as exc:  # noqa: BLE001
        # 472 v2: per-plugin no-reply timeout = that plugin's honest observation
        # (kernel COM call stall, e.g. Twin3 IUnitInfo >120s), NOT a leg-wide
        # environment abort — abort only if the wedge probe also goes silent.
        if not kernel_alive_probe(url):
            return env_fail("programs",
                            f"plugin_list_programs exception + kernel wedged: {exc}")
        result["class"] = "observation"
        result["program_channel"] = "no_reply_timeout"
        result["program_list_error"] = f"plugin_list_programs exception: {exc}"
        phases["programs"] = {"status": "no_reply_timeout"}
        save_summary()
        return result
    if str(reply.get("status", "")) != "ok":
        if is_busy_reply(reply):
            return env_fail("programs",
                            "plugin_list_programs busy beyond retry budget")
        # Structured kernel error for a well-formed request = honest 470
        # observation (fail-honest contract), verbatim; matrix continues.
        result["class"] = "observation"
        result["program_channel"] = "list_command_failed"
        result["program_list_error"] = json.dumps(reply, ensure_ascii=False)[:600]
        phases["programs"] = {"status": reply.get("status")}
        save_summary()
        return result
    programs = rows_of(reply.get("programs"))
    lists = rows_of(reply.get("program_lists"))
    phases["programs"] = {
        "unit_info_available": reply.get("unit_info_available"),
        "unit_info_status": reply.get("unit_info_status"),
        "wrapper_program_count": reply.get("wrapper_program_count"),
        "source": reply.get("source"),
        "program_count": reply.get("program_count"),
        "program_lists": lists,
        "programs": programs,
    }
    save_summary()

    unit_status = str(reply.get("unit_info_status") or "")
    if unit_status in {"no_interface", "no_platform_data"}:
        result["class"] = "observation"
        result["program_channel"] = "no_unit_info"
        result["unit_info_status"] = unit_status
        return result
    if not programs:
        result["class"] = "observation"
        result["program_channel"] = "no_program_list"
        result["unit_info_status"] = unit_status
        result["source"] = reply.get("source")
        result["wrapper_program_count"] = reply.get("wrapper_program_count")
        return result

    # ---- keyboard-class pick ----
    keyboard_hits = [p for p in programs
                     if KEYBOARD_PROGRAM_RE.search(str(p.get("name", "")))]
    phases["keyboard_pick"] = {"hits": keyboard_hits[:10],
                               "picked": keyboard_hits[0] if keyboard_hits else None}
    save_summary()
    if not keyboard_hits:
        result["class"] = "observation"
        result["program_channel"] = "keyboard_program_absent"
        result["program_count"] = reply.get("program_count")
        return result
    picked = keyboard_hits[0]
    picked_index = picked.get("index")
    if not isinstance(picked_index, int):
        return defect_fail("set_program",
                           f"keyboard program index not an integer: {picked}")

    try:
        set_payload: Dict[str, Any] = {"cmd": "plugin_set_program",
                                       "plugin_id": plugin_id,
                                       "program_index": picked_index,
                                       "command_timeout_ms": 120000}
        list_id = picked.get("program_list_id")
        if isinstance(list_id, int):
            set_payload["program_list_id"] = list_id
        reply = zmq_command_busy_retry(url, set_payload)
    except Exception as exc:  # noqa: BLE001
        return env_fail("set_program", f"plugin_set_program exception: {exc}")
    apply_outcome = {k: reply.get(k) for k in
                     ("status", "applied", "method", "error",
                      "wrapper_readback_program", "wrapper_readback_confirmed",
                      "data_readback_available", "data_readback_matched",
                      "program_index", "requested_program_list_id")}
    phases["set_program"] = apply_outcome
    save_summary()
    if str(reply.get("status", "")) != "ok":
        # 470 unknown territory: well-formed request, structured honest error.
        result["class"] = "observation"
        result["program_channel"] = "program_apply_failed"
        result["set_program_error"] = json.dumps(reply, ensure_ascii=False)[:600]
        return result
    if not bool(reply.get("applied")):
        result["class"] = "observation"
        result["program_channel"] = "program_apply_failed"
        result["set_program_error"] = json.dumps(reply, ensure_ascii=False)[:600]
        return result

    # ---- clip (16-beat arpeggio, 466 shape) ----
    try:
        reply = zmq_command_busy_retry(url, {"cmd": "insert_midi_clip",
                                             "track_id": track_id,
                                             "time_unit": "beats", "start": 0.0,
                                             "length": CLIP_LENGTH_BEATS,
                                             "command_timeout_ms": 60000})
        if str(reply.get("status", "")) != "ok":
            return defect_fail("clip", f"insert_midi_clip failed: {json.dumps(reply)[:400]}")
        clip_id = str(reply.get("clip_id") or reply.get("new_clip_id") or "")
        if not clip_id:
            return defect_fail("clip",
                               f"insert_midi_clip returned no clip_id: {json.dumps(reply)[:400]}")
        notes = [{"pitch": p, "start": float(i), "length": 1.0, "velocity": 90}
                 for i, p in enumerate(ARPEGGIO)]
        reply = zmq_command_busy_retry(url, {"cmd": "add_midi_notes",
                                             "track_id": track_id, "clip_id": clip_id,
                                             "time_unit": "beats", "notes": notes,
                                             "command_timeout_ms": 60000})
        if str(reply.get("status", "")) != "ok":
            return defect_fail("clip", f"add_midi_notes failed: {json.dumps(reply)[:400]}")
        notes_reply = zmq_command_busy_retry(url, {"cmd": "get_midi_clip_notes",
                                                   "clip_id": clip_id,
                                                   "command_timeout_ms": 60000})
        readback = rows_of(notes_reply.get("notes"))
        phases["clip"] = {"clip_id": clip_id, "note_count": len(ARPEGGIO),
                          "readback_count": len(readback)}
        save_summary()
        if len(readback) != len(ARPEGGIO):
            return defect_fail("clip",
                               f"readback note count {len(readback)} != {len(ARPEGGIO)}")
    except Exception as exc:  # noqa: BLE001
        return env_fail("clip", f"clip exception: {exc}")

    # ---- render + metering (silent is an observation, 309/466 contract) ----
    render_path = artifacts_dir / f"stackleg_render_{selector}.wav"
    try:
        if render_path.exists():
            render_path.unlink()
        reply = zmq_command_busy_retry(url, {"cmd": "start_render",
                                             "file_path": str(render_path.resolve()),
                                             "bit_depth": 16,
                                             "command_timeout_ms": 60000})
        if str(reply.get("status", "")) != "ok":
            return env_fail("render",
                            f"start_render failed: {json.dumps(reply, ensure_ascii=False)[:600]}")
        job_id = str(reply.get("job_id") or "")
        phases["render_start"] = {"job_id": job_id,
                                  "realtime_fallback": reply.get("realtime_fallback")}
        save_summary()
        deadline = time.time() + RENDER_WAIT_SEC
        while time.time() < deadline:
            time.sleep(2.0)
            if render_path.exists() and render_path.stat().st_size > 44:
                time.sleep(2.0)  # settle wait so the file is fully flushed
                break
        if not render_path.exists() or render_path.stat().st_size <= 44:
            return defect_fail("render",
                               f"render product missing after {RENDER_WAIT_SEC}s wait (job_id={job_id})")
        peak = wav_max_abs(render_path)
        render_silent = (peak.get("peak_abs", 0) <= NON_SILENCE_PEAK
                         or peak.get("rms_abs", 0.0) <= NON_SILENCE_RMS)
        phases["render"] = {"wav": str(render_path),
                            "bytes": render_path.stat().st_size,
                            "render_silent": render_silent, **peak}
        save_summary()
        if "error" in peak:
            return env_fail("render", f"wav decode error: {peak.get('error')}")
    except Exception as exc:  # noqa: BLE001
        return env_fail("render", f"render exception: {exc}")

    result["class"] = "observation"
    result["program_channel"] = "program_channel_rendered"
    result["render_verdict"] = "SILENT" if render_silent else "NON-SILENT"
    print(f"[stackleg-A] {selector}: {plugin_name!r} program={picked.get('name')!r} "
          f"render => {result['render_verdict']} peak_abs={peak.get('peak_abs')} "
          f"({peak.get('peak_dbfs')} dBFS)", flush=True)
    return result


def leg_a(args: argparse.Namespace, summary: Dict[str, Any], save_summary) -> Dict[str, Any]:
    url = args.kernel_zmq
    artifacts_dir = Path(args.artifacts_dir)
    leg: Dict[str, Any] = {"leg": "A", "kernel_zmq": url, "results": []}

    # wait for the kernel (ps1 already waited on the port; ping proves ZMQ)
    deadline = time.time() + 60.0
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        try:
            if str(zmq_command(url, {"cmd": "ping"}, 5000).get("status", "")).lower() in {"ok", "success"}:
                break
        except Exception as exc:  # noqa: BLE001
            last_error = exc
        time.sleep(2.0)
    else:
        leg["exit_class"] = "environment"
        leg["fail_reason"] = f"kernel did not answer ping on {url}: {last_error}"
        return leg

    # inventory census (read-only; feeds the precheck evidence trail)
    try:
        listing = zmq_command_busy_retry(url, {"cmd": "plugin_list_available",
                                               "limit": 2000,
                                               "command_timeout_ms": 120000})
        if str(listing.get("status", "")) != "ok":
            leg["exit_class"] = "environment"
            leg["fail_reason"] = f"plugin_list_available failed: {json.dumps(listing)[:600]}"
            return leg
        plugin_rows = rows_of(listing.get("plugins"))
        instrument_rows = [r for r in plugin_rows if bool(r.get("is_instrument"))]
        census = {"plugin_count": len(plugin_rows),
                  "instrument_count": len(instrument_rows),
                  "instruments": [{"name": str(r.get("name", "")),
                                   "identifier": str(r.get("identifier", ""))}
                                  for r in instrument_rows]}
        (artifacts_dir / "stackleg_instrument_census.json").write_text(
            json.dumps(census, ensure_ascii=False, indent=1), encoding="utf-8")
        leg["plugin_count"] = len(plugin_rows)
        leg["instrument_count"] = len(instrument_rows)
    except Exception as exc:  # noqa: BLE001
        leg["exit_class"] = "environment"
        leg["fail_reason"] = f"stack/transport failure: {exc}"
        return leg
    save_summary()

    env_failures = 0
    defect_failures = 0
    for spec in effective_leg_a_selectors():
        result = run_leg_a_plugin(url, spec, instrument_rows, artifacts_dir, save_summary)
        leg["results"].append(result)
        save_summary()
        print(f"[stackleg-A] {spec['selector']} -> {result['class']} "
              f"{result.get('program_channel', result.get('fail_phase', ''))} "
              f"{result.get('render_verdict', '')}", flush=True)
        if result["class"] == "environment":
            env_failures += 1
            break  # transport stack broken; remaining legs would be noise
        if result["class"] == "command_defect":
            defect_failures += 1  # matrix continues (466 contract)

    if env_failures:
        leg["exit_class"] = "environment"
    elif defect_failures:
        leg["exit_class"] = "command_defect"
    else:
        leg["exit_class"] = "chain_complete"
    return leg


# ----------------------------- HTTP (Leg B) ----------------------------------

def http_json(method: str, url: str, body: Optional[Dict[str, Any]] = None,
              timeout_s: int = 90) -> Dict[str, Any]:
    """One HTTP round trip; returns {status_code, json|raw, error?} — never
    raises for HTTP-level failures (they are recorded classifications)."""
    data = None
    headers = {}
    if body is not None:
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json"
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout_s) as response:
            raw = response.read().decode("utf-8", errors="replace")
            status_code = response.getcode()
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode("utf-8", errors="replace")
        status_code = exc.code
    except Exception as exc:  # noqa: BLE001
        return {"transport_error": str(exc)[:300]}
    parsed: Any = None
    try:
        parsed = json.loads(raw)
    except Exception:  # noqa: BLE001
        return {"status_code": status_code, "raw": raw[:600]}
    return {"status_code": status_code, "json": parsed}


def invoke_tool(base: str, tool: str, args: Dict[str, Any], confirmed: bool,
                source: str, record: List[Dict[str, Any]]) -> Dict[str, Any]:
    """One /agent/invoke round trip with a one-shot confirmation retry.
    Returns the final parsed response; every raw phase is recorded verbatim
    (authority/governance path behavior is never edited away)."""
    payload = {"tool": tool, "args": args, "confirmed": confirmed, "source": source}
    response = http_json("POST", base.rstrip("/") + "/agent/invoke", payload)
    record.append({"phase": "invoke", "tool": tool, "request": payload,
                   "response": response})
    parsed = response.get("json")
    if not isinstance(parsed, dict):
        return {}
    if str(parsed.get("status", "")) != "ok" and parsed.get("requires_confirmation"):
        retry_payload = dict(payload, confirmed=True)
        response = http_json("POST", base.rstrip("/") + "/agent/invoke", retry_payload)
        record.append({"phase": "invoke_confirm_retry", "tool": tool,
                       "request": retry_payload, "response": response})
        parsed = response.get("json")
        if not isinstance(parsed, dict):
            return {}
    return parsed


def find_tempo_value(node: Any, depth: int = 0) -> Optional[float]:
    """First finite number under the bpm/tempo key family (ui/state keys:
    bpm, tempo, tempo_bpm — uiTransportState server.go:2304)."""
    if depth > 4:
        return None
    if isinstance(node, dict):
        for key in ("bpm", "tempo", "tempo_bpm"):
            value = node.get(key)
            if isinstance(value, (int, float)) and not isinstance(value, bool):
                return float(value)
        for value in node.values():
            found = find_tempo_value(value, depth + 1)
            if found is not None:
                return found
    elif isinstance(node, list):
        for value in node:
            found = find_tempo_value(value, depth + 1)
            if found is not None:
                return found
    return None


def leg_b(args: argparse.Namespace, summary: Dict[str, Any], save_summary) -> Dict[str, Any]:
    base = args.agent_base
    sent_bpm = float(args.tempo_bpm)
    leg: Dict[str, Any] = {"leg": "B", "agent_base": base, "mock_mode": bool(args.mock),
                           "sent_bpm": sent_bpm, "tolerance": READBACK_TOLERANCE_BPM,
                           "http_trace": [], "checks": []}

    # health probe (agent HTTP face up)
    health = http_json("GET", base.rstrip("/") + "/health")
    leg["health"] = health
    if health.get("transport_error"):
        leg["exit_class"] = "environment"
        leg["fail_reason"] = f"agent HTTP unreachable: {health['transport_error']}"
        return leg
    if health.get("status_code") != 200:
        leg["exit_class"] = "environment"
        leg["fail_reason"] = f"agent /health status {health.get('status_code')}"
        return leg

    # authority switch (real mode only; mock does not script it)
    if args.mock:
        leg["authority"] = {"route": "skipped_mock"}
    else:
        authority = http_json("POST", base.rstrip("/") + "/agent/authority",
                              {"authority_mode": "full_project_access"})
        leg["authority"] = authority
        parsed = authority.get("json")
        if not isinstance(parsed, dict) or parsed.get("authority_mode") != "full_project_access":
            leg["exit_class"] = "environment"
            leg["fail_reason"] = f"authority switch refused: {json.dumps(authority)[:400]}"
            return leg
    save_summary()

    # 1) apply: set_tempo through the 457/471 true-send seam (RiskUndoable —
    #    free confirmation expected; requires_confirmation recorded as-is)
    apply_reply = invoke_tool(base, "set_tempo", {"bpm": sent_bpm}, True,
                              "ask_vit_webui_beatpad", leg["http_trace"])
    leg["apply_reply_governance"] = {k: apply_reply.get(k) for k in
                                     ("risk_level", "requires_confirmation",
                                      "command_name", "tool") if k in apply_reply}
    if str(apply_reply.get("status", "")) != "ok":
        leg["checks"].append("apply.status_not_ok")
        leg["exit_class"] = "functional_fail"
        leg["fail_reason"] = f"set_tempo status={apply_reply.get('status')!r} error={apply_reply.get('error')!r}"
        return leg
    result = apply_reply.get("result")
    result = result if isinstance(result, dict) else {}
    echoed = result.get("bpm")
    if not isinstance(echoed, (int, float)) or isinstance(echoed, bool):
        leg["checks"].append("apply.echo_missing")
        leg["exit_class"] = "functional_fail"
        leg["fail_reason"] = "set_tempo 回执未回显 bpm——回读不可用，不面显成功 (beatPadApi semantics)"
        return leg
    echo_delta = abs(float(echoed) - sent_bpm)
    leg["echo_delta"] = echo_delta
    if echo_delta > READBACK_TOLERANCE_BPM:
        leg["checks"].append("apply.echo_out_of_tolerance")
        leg["exit_class"] = "functional_fail"
        leg["fail_reason"] = f"回读不一致（发送 {sent_bpm}，回执 {echoed}）——不面显成功"
        return leg
    leg["checks"].append("apply.echo_within_tolerance")
    save_summary()

    # 2) independent readback: PASS if EITHER route confirms within 0.01
    readbacks: List[Dict[str, Any]] = []
    readback_ok = False
    if args.mock:
        # The e2e mock (471) scripts only the set_tempo echo face; kernel-truth
        # readback routes are recorded skipped_mock (honest boundary).
        readbacks.append({"route": "get_project_state", "result": "skipped_mock"})
        readbacks.append({"route": "ui_state", "result": "skipped_mock"})
        leg["readback_verdict"] = "skipped_mock"
    else:
        # route 1: kernel truth via get_project_state music_context.tempo_bpm
        state_reply = invoke_tool(base, "get_project_state", {}, True,
                                  "ask_vit_webui_beatpad", leg["http_trace"])
        state_result = state_reply.get("result")
        state_result = state_result if isinstance(state_result, dict) else {}
        music_context = state_result.get("music_context")
        music_context = music_context if isinstance(music_context, dict) else {}
        route1_value = music_context.get("tempo_bpm")
        route1_ok = (isinstance(route1_value, (int, float))
                     and not isinstance(route1_value, bool)
                     and abs(float(route1_value) - sent_bpm) <= READBACK_TOLERANCE_BPM)
        readbacks.append({"route": "get_project_state",
                          "value": route1_value if isinstance(route1_value, (int, float)) else None,
                          "ok": route1_ok,
                          "music_context_present": isinstance(state_result.get("music_context"), dict)})
        if route1_ok:
            readback_ok = True

        # route 2: ui/state bpm/tempo key family (uiTransportState)
        ui_state = http_json("GET", base.rstrip("/") + "/agent/ui/state")
        ui_parsed = ui_state.get("json")
        route2_value = find_tempo_value(ui_parsed) if isinstance(ui_parsed, dict) else None
        route2_ok = (route2_value is not None
                     and abs(route2_value - sent_bpm) <= READBACK_TOLERANCE_BPM)
        readbacks.append({"route": "ui_state", "value": route2_value, "ok": route2_ok,
                          "status_code": ui_state.get("status_code")})
        if route2_ok:
            readback_ok = True
        leg["readback_verdict"] = "confirmed" if readback_ok else "unconfirmed"
    leg["readbacks"] = readbacks
    save_summary()

    if not args.mock and not readback_ok:
        leg["checks"].append("readback.unconfirmed_both_routes")
        leg["exit_class"] = "functional_fail"
        leg["fail_reason"] = ("independent readback unconfirmed on both routes "
                              "(get_project_state music_context + ui/state key family)")
        return leg

    leg["checks"].append("leg_b_pass" if not args.mock else "leg_b_mock_echo_pass")
    leg["exit_class"] = "pass" if not args.mock else "mock_echo_pass"
    print(f"[stackleg-B] set_tempo {sent_bpm} -> echo delta {echo_delta} "
          f"readback={leg.get('readback_verdict')} => {leg['exit_class']}", flush=True)
    return leg


def main() -> int:
    parser = argparse.ArgumentParser(
        description="472 STACKLEG-PRESET-TEMPO-1 leg body (zero-LLM; never boots/stops the stack)")
    parser.add_argument("--leg", default="all", choices=["A", "B", "all"])
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555")
    parser.add_argument("--agent-base", default="http://127.0.0.1:7878")
    parser.add_argument("--artifacts-dir", required=True)
    parser.add_argument("--tempo-bpm", type=float, default=96.5)
    parser.add_argument("--mock", action="store_true",
                        help="Leg B mock mode: skip authority + kernel-truth readback "
                             "(e2e mockAgentServer scripts only the set_tempo echo face)")
    args = parser.parse_args()
    require_gate()
    if args.leg in ("A", "all") and zmq is None:
        print("[stackleg] pyzmq unavailable — Leg A cannot run", file=sys.stderr)
        return EXIT_ENV

    artifacts_dir = Path(args.artifacts_dir).resolve()
    artifacts_dir.mkdir(parents=True, exist_ok=True)
    summary: Dict[str, Any] = {
        "device": "stackleg_preset_tempo_smoke.py",
        "card": "STACKLEG-PRESET-TEMPO-1 (472)",
        "started": time.strftime("%Y-%m-%dT%H:%M:%S"),
        "leg": args.leg,
        "legs": {},
    }

    def save_summary() -> None:
        (artifacts_dir / "stackleg_driver_summary.json").write_text(
            json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")

    save_summary()
    exit_code = EXIT_OK

    if args.leg in ("A", "all"):
        leg_a_result = leg_a(args, summary, save_summary)
        summary["legs"]["A"] = leg_a_result
        save_summary()
        if leg_a_result.get("exit_class") == "environment":
            exit_code = EXIT_ENV
        elif leg_a_result.get("exit_class") == "command_defect":
            exit_code = EXIT_DEFECT

    if args.leg in ("B", "all"):
        leg_b_result = leg_b(args, summary, save_summary)
        summary["legs"]["B"] = leg_b_result
        save_summary()
        if leg_b_result.get("exit_class") == "environment":
            exit_code = EXIT_ENV  # environment outranks a functional failure
        elif leg_b_result.get("exit_class") == "functional_fail" and exit_code == EXIT_OK:
            exit_code = EXIT_FUNC_FAIL

    summary["finished"] = time.strftime("%Y-%m-%dT%H:%M:%S")
    summary["exit_code"] = exit_code
    summary["exit_class"] = {EXIT_OK: "chain_complete", EXIT_FUNC_FAIL: "functional_fail",
                             EXIT_ENV: "environment", EXIT_DEFECT: "device_defect",
                             EXIT_USAGE: "usage"}[exit_code]
    save_summary()
    print(f"[stackleg] exit={exit_code} {summary['exit_class']}", flush=True)
    return int(exit_code)


if __name__ == "__main__":
    sys.exit(main())
