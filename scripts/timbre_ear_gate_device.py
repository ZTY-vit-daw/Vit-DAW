#!/usr/bin/env python3
"""477 TIMBRE-EAR-GATE-DEVICE-1: ear-availability-gate render device
(zero-LLM ZMQ client; NEVER boots or stops the stack — the lifecycle owner
is scripts/run_timbre_ear_gate_smoke.ps1, a sibling of
run_presetlib473_keys_apply_render_smoke.ps1 / card 473).

REUSE CONTRACT: this device imports scripts/presetlib473_keys_apply_render.py
(473) instead of reimplementing it — fixture builder (build_fixture), track
map (track_map_from_state), param surface (capture_param_surface), the
single-param typed write + readback verify entry (write_param_normalized,
|delta| <= 1e-3), the vitsrcpreset runner (run_vitsrcpreset), the wav level
meter (wav_max_abs), the melody segment (MELODY_NOTES) and the level
thresholds (NON_SILENCE_*). Function/line inventory:
coord/runs/TIMBRE-EAR-GATE-DEVICE-1/RECON.md.

Modes (card 477 contract):
  --mode library : batch preset render — same stimulus, one WAV per catalog
                   preset -> <artifacts>/ear_gate/library/<preset_slug>.wav
  --mode sweep   : fixed base preset, single-parameter sweep — per value:
                   open base preset -> plan writes -> ONE extra typed write
                   (the sweep value) -> readback verify -> render ->
                   <artifacts>/ear_gate/sweeps/<param>/<value>/render.wav
  Manifest: <artifacts>/ear_gate/manifest.json, schema
            timbre_ear_gate_manifest.v0 (items[]: id/kind/preset/param/value/
            stimulus/wav/render_verdict/class; additive fields render_scope/
            use_master_plugins/removed_fx per the solo contract below).
            render_verdict extends the card's NON-SILENT|SILENT with the
            473-honest skip states SKIPPED_WAVETABLE_RISK /
            SKIPPED_BRIDGE_EMPTY (473 leg_s lines 659-673 pattern; recorded
            in RECON #6).

Solo render contract (2026-11-23 supervisor follow-up, RECON #10): the ear
gate measures TIMBRE, so every render must be the target track SOLO, passing
no bus effects. (1) The 473-built fixture XML is post-processed to keep ONLY
the track carrying the refilled stimulus clip (THEME_CLIP_NAME); the drum
track and every other track are removed BEFORE open_project (evidence:
whole-mix renders measured the drum track — three presets gave ~3047-3050 Hz
spectral centroid, pitch undetectable). (2) start_render carries
use_master_plugins=false. (3) Non-built-in FX on the target track (anything
besides the Volume&Pan / Level Meter built-ins and the instrument under
test) are deleted at runtime and recorded in manifest removed_fx; removal
failure stops the run. (4) A pre-render project-state assertion requires
exactly one sounding track — failure classifies command_defect and no
render starts. Items carry render_scope="solo_target" + use_master_plugins.

Stimulus:
  melody  = 473/459 MELODY_NOTES v2 22-note segment, verbatim reuse;
            build_fixture refills the eight-bar-theme clip with it (direct
            call, zero behavior change).
  sustain = single sustained stimulus note E4 (MIDI 64), 4 beats (= 3 s at
            the segment reference tempo 80 bpm), velocity 90 (the 473
            refill's fixed velocity) — SUSTAIN_NOTES below. The 473 note
            list is NOT parameterized (module constant MELODY_NOTES,
            lines 96-103, consumed inside build_fixture's body, lines
            195/200), so per the 2026-11-23 supervisor ruling (RECON #9)
            this device swaps the module attribute p473.MELODY_NOTES to
            SUSTAIN_NOTES around the build_fixture call and restores it in
            finally. 473 files are NEVER modified.

Sweep parameter resolution (manifest-driven, RECON #5), priority:
  1. alias token in surge-xt.manifest.json surface_map.aliases
     (e.g. a_env1_attack -> hash param id; the 467 manifest-driven channel)
  2. raw numeric param id (passthrough)
  3. canonical token declared by a surface_map.control_types pattern
     (e.g. a_filter1_cutoff) — resolved at runtime by live surface-row name
     match; honest command_defect when the face does not expose the token.
  Oscillator detune / unison width is NOT in the manifest (neither alias nor
  control_types); the manifest-anchored substitute is a_drift. See RECON #5.

Per-item classification (473 contract, mutually exclusive):
  observation      chain ran; render_verdict NON-SILENT | SILENT (or SKIPPED_*)
  command_defect   mount/apply/clip/render defect for this item (matrix
                   CONTINUES; final exit 4)
  environment      transport/fixture/vitsrcpreset failure (matrix ABORTS;
                   final exit 2)

Exit codes: 0 matrix complete / self-check pass; 2 environment; 3 usage;
4 command defect.
Run gate: VIT_TIMBRE_EAR_GATE_CONFIRM=1 (absent => exit 2, no side effects).
Zero-stack self-test: --self-check-stimulus builds both fixtures from a COPY
of the lesson project XML and asserts the refill contents (no kernel, no
ZMQ, no build).
Recents hygiene: this driver performs open_project-only renders (no
save_as_project), adding no recents writes of its own; the ps1 owner
snapshots and force-restores %APPDATA%\\Vit-DAW\\global_project_config.json.
"""
from __future__ import annotations

import argparse
import json
import math
import os
import re
import shutil
import sys
import tempfile
import time
import xml.etree.ElementTree as ET
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

_SCRIPTS_DIR = Path(__file__).resolve().parent
if str(_SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(_SCRIPTS_DIR))

import presetlib473_keys_apply_render as p473  # noqa: E402  (473 reuse)

# ---------------------------------------------------------------------------
# constants

SCHEMA = "timbre_ear_gate_manifest.v0"
CARD_ID = "TIMBRE-EAR-GATE-DEVICE-1"

EXIT_CHAIN_COMPLETE = 0
EXIT_ENV = 2
EXIT_USAGE = 3
EXIT_CMD_DEFECT = 4

RUN_GATE_ENV = "VIT_TIMBRE_EAR_GATE_CONFIRM"

# 仅实验刺激；经模块属性覆盖实现，不改 473 文件（主管裁定 2026-11-23，RECON #9）。
# Single sustained stimulus note: E4 (MIDI 64), 4 beats = exactly 3 s at the
# segment reference tempo 80 bpm; velocity 90 = the 473 refill's fixed
# velocity (build_fixture hardcodes v="90"). Same row shape as MELODY_NOTES:
# (pitch, start_beat, len_beats) per the 459 NOTE b/l contract. Applied by
# swapping the module attribute p473.MELODY_NOTES around the build_fixture
# call (restored in finally); the 473 files are never modified.
SUSTAIN_NOTES: List[Tuple[int, float, float]] = [(64, 0.0, 4.0)]

# Solo render contract (RECON #10). Target track = the one carrying the
# refilled stimulus clip (473 THEME_CLIP_NAME "eight-bar-theme"; in the
# lesson project that is 我的八小节主题, the only track with that clip).
# Plugin keep-policy on the target track at runtime: the instrument under
# test (needle "surge", the 473 leg_s identification) plus the kernel
# built-ins — 473 lines 424-426 name them "Volume & Pan" / "Level Meter"
# (内建件不可删也不该删); every other plugin is removed and recorded in
# manifest removed_fx.
INSTRUMENT_NEEDLE = "surge"
BUILTIN_PLUGIN_NEEDLES = ("volume", "level meter")


# ---------------------------------------------------------------------------
# small helpers


def slugify(name: str) -> str:
    """473 slug discipline (leg_s line 586 shape)."""
    return re.sub(r"[^a-z0-9]+", "_", name.strip().lower()).strip("_")[:48]


def fs_token(token: str) -> str:
    """Filesystem-safe directory token for sweep param/value dir names."""
    cleaned = re.sub(r'[^A-Za-z0-9_.-]+', "_", token).strip(". ")
    return cleaned or "value"


def pattern_matches(pattern: str, token: str) -> bool:
    """Manifest control_types patterns carry Go-style inline (?i); Python
    3.11+ rejects '(?i)' anywhere but the pattern start, so hoist it."""
    flags = 0
    if "(?i)" in pattern:
        pattern = pattern.replace("(?i)", "")
        flags = re.IGNORECASE
    try:
        return re.match(pattern, token, flags) is not None
    except re.error:
        return False


def load_adapter_manifest(path: str) -> Tuple[Dict[str, str], List[Dict[str, Any]]]:
    """Read-only manifest alias table + control_types (RECON #5)."""
    aliases: Dict[str, str] = {}
    control_types: List[Dict[str, Any]] = []
    p = Path(path)
    if p.is_file():
        data = json.loads(p.read_text(encoding="utf-8"))
        sm = data.get("surface_map") or {}
        aliases = {str(k): str(v) for k, v in (sm.get("aliases") or {}).items()}
        control_types = [row for row in (sm.get("control_types") or [])
                         if isinstance(row, dict)]
    return aliases, control_types


def resolve_param_token(token: str, aliases: Dict[str, str],
                        control_types: List[Dict[str, Any]]) -> Optional[Dict[str, Any]]:
    """Resolution priority: alias table -> raw numeric id -> control_types
    declared token (runtime name match). None = unresolvable."""
    token = token.strip()
    if token in aliases:
        return {"token": token, "param_id": aliases[token], "source": "alias",
                "control_type": None, "runtime_name_match": False}
    if re.fullmatch(r"\d+", token):
        return {"token": token, "param_id": token, "source": "raw_param_id",
                "control_type": None, "runtime_name_match": False}
    for entry in control_types:
        pattern = str(entry.get("pattern", ""))
        if pattern and pattern_matches(pattern, token):
            return {"token": token, "param_id": None, "source": "control_types",
                    "control_type": str(entry.get("ct", "")),
                    "runtime_name_match": True}
    return None


def param_id_by_surface_name(token: str,
                             surface_rows: List[Dict[str, Any]]) -> Optional[str]:
    """control_types-sourced tokens carry no alias hash; try the live face."""
    for row in surface_rows:
        if str(row.get("name", "")) == token:
            pid = row.get("param_id")
            if pid is not None:
                return str(pid)
    return None


def new_item(item_id: str, kind: str, preset: Optional[str] = None,
             param: Optional[str] = None, value: Optional[float] = None) -> Dict[str, Any]:
    return {"id": item_id, "kind": kind, "preset": preset, "param": param,
            "value": value, "stimulus": "melody", "wav": None,
            "render_verdict": None, "class": None,
            "fail_phase": None, "fail_reason": None,
            # solo render contract (RECON #10): every item renders the
            # target track solo with bus FX off; removed_fx is populated at
            # runtime when the enforcement step deletes non-built-in FX.
            "render_scope": "solo_target", "use_master_plugins": False,
            "removed_fx": []}


def precheck_item(kind: str, cls: str, phase: str, reason: str) -> Dict[str, Any]:
    item = new_item("precheck", kind)
    item["class"] = cls
    item["fail_phase"] = phase
    item["fail_reason"] = reason
    return item


def finish_item(item: Dict[str, Any], cls: str, phase: Optional[str],
                reason: Optional[str]) -> None:
    item["class"] = cls
    if phase:
        item["fail_phase"] = phase
    if reason:
        item["fail_reason"] = reason


def expected_refill_notes(stimulus: str) -> int:
    """Refill count the fixture must carry: the verbatim 473 melody segment
    for melody, the single sustain note for sustain."""
    return len(p473.MELODY_NOTES) if stimulus == "melody" else len(SUSTAIN_NOTES)


def build_fixture_with_stimulus(base: Path, out: Path, stimulus: str) -> Dict[str, Any]:
    """473 build_fixture reads the module global MELODY_NOTES inside its body
    (lines 195/200), so the note list is parameterized here at the module
    attribute level — 473 files are never modified (supervisor ruling
    2026-11-23, RECON #9).

    melody : direct call, zero behavior change.
    sustain: swap p473.MELODY_NOTES -> SUSTAIN_NOTES around the call and
             restore in finally (single-threaded CLI device; no other code
             observes the transient state)."""
    if stimulus == "melody":
        return p473.build_fixture(base, out)
    original = p473.MELODY_NOTES
    p473.MELODY_NOTES = list(SUSTAIN_NOTES)
    try:
        return p473.build_fixture(base, out)
    finally:
        p473.MELODY_NOTES = original


def read_theme_notes(fixture_path: Path) -> List[Dict[str, str]]:
    """NOTE attribs of the refilled theme clip (473 THEME_CLIP_NAME) in a
    built fixture, in document order."""
    root = ET.parse(str(fixture_path)).getroot()
    for clip in root.iter("MIDICLIP"):
        if clip.get("name") == p473.THEME_CLIP_NAME:
            seq = clip.find("SEQUENCE")
            if seq is None:
                return []
            return [dict(note.attrib) for note in seq.findall("NOTE")]
    return []


def solo_target_fixture(fixture_path: Path) -> Dict[str, Any]:
    """Solo render contract step 1 (RECON #10): post-process a 473-built
    fixture XML so ONLY the track carrying the refilled stimulus clip
    (p473.THEME_CLIP_NAME) remains; every other TRACK (drum track, the other
    melody/theme track with its own clip, reference tracks) is removed from
    the XML BEFORE open_project — the render then cannot contain them.
    Pure file rewrite, zero stack. Returns ok/kept/removed info; ok=False on
    a fixture with no stimulus-clip track."""
    tree = ET.parse(str(fixture_path))
    root = tree.getroot()
    parent_map = {child: parent for parent in root.iter() for child in parent}
    target = None
    kept_name = ""
    kept_id = ""
    for track in root.findall(".//TRACK"):
        has_stimulus_clip = any(clip.get("name") == p473.THEME_CLIP_NAME
                                for clip in track.findall(".//MIDICLIP"))
        if has_stimulus_clip and target is None:
            # first track in document order carrying the stimulus clip
            target = track
            kept_name = str(track.get("name", ""))
            kept_id = str(track.get("id", ""))
    if target is None:
        return {"ok": False,
                "error": (f"no track carries the stimulus clip "
                          f"{p473.THEME_CLIP_NAME!r}; solo target undefined")}
    removed: List[str] = []
    for track in root.findall(".//TRACK"):
        if track is target:
            continue
        parent = parent_map.get(track)
        if parent is not None:
            parent.remove(track)
        removed.append(str(track.get("name", "")))
    body = ET.tostring(root, encoding="unicode")
    fixture_path.write_text(
        '<?xml version="1.0" encoding="UTF-8"?>\n\n' + body + "\n",
        encoding="utf-8", newline="\n")
    # self-verify: the written file parses and holds exactly one TRACK
    check_root = ET.parse(str(fixture_path)).getroot()
    remaining = check_root.findall(".//TRACK")
    ok = len(remaining) == 1 and remaining[0].get("name", "") == kept_name
    return {"ok": ok, "kept_track_name": kept_name, "kept_track_id": kept_id,
            "removed_track_names": removed,
            "removed_track_count": len(removed),
            "remaining_track_count": len(remaining)}


def plugin_keep_class(name: str) -> str:
    """Solo keep-policy classification for a runtime plugin name (RECON #10):
    'instrument' (under test), 'builtin' (kernel built-ins per 473 lines
    424-426), or 'fx' (remove + record)."""
    lowered = name.lower()
    if INSTRUMENT_NEEDLE in lowered:
        return "instrument"
    if any(needle in lowered for needle in BUILTIN_PLUGIN_NEEDLES):
        return "builtin"
    return "fx"


def enforce_target_solo(url: str, tracks: Dict[str, Dict[str, Any]],
                        kept_track_name: str) -> Tuple[List[Dict[str, Any]], Optional[str]]:
    """Solo render contract step 3 (RECON #10): on the target track remove
    every plugin that is neither the instrument under test nor a kernel
    built-in (Volume&Pan / Level Meter, 473 lines 424-426 naming), recording
    what was removed. 473 delete_plugin contract: track_id + plugin_item_id
    (run_20261122_210827 evidence). Removal failure = stop-and-report
    (command_defect, matrix aborts). Returns (removed_fx, fail_reason)."""
    if len(tracks) != 1:
        return [], (f"expected exactly 1 sounding track after the solo "
                    f"fixture, project state reports {len(tracks)}: "
                    f"{sorted(tracks)}")
    if kept_track_name not in tracks:
        return [], (f"target track {kept_track_name!r} missing from project "
                    f"state after solo fixture: {sorted(tracks)}")
    track_info = tracks[kept_track_name]
    removed_fx: List[Dict[str, Any]] = []
    for plugin in track_info.get("plugins", []):
        pid = str(plugin.get("plugin_id") or "")
        name = str(plugin.get("name", ""))
        if not pid:
            continue
        keep_class = plugin_keep_class(name)
        if keep_class != "fx":
            continue
        del_reply = p473.zmq_command(url, {"cmd": "delete_plugin",
                                           "plugin_id": pid,
                                           "track_id": track_info["track_id"],
                                           "plugin_item_id": pid,
                                           "command_timeout_ms": 60000})
        if str(del_reply.get("status", "")) != "ok":
            return removed_fx, (f"failed to remove non-built-in fx {name!r} "
                                f"(plugin_id={pid}) on the target track: "
                                f"{json.dumps(del_reply, ensure_ascii=False)[:300]} "
                                f"— removal failure is stop-and-report")
        removed_fx.append({"plugin_id": pid, "name": name})
    return removed_fx, None


def assert_solo_state(url: str, kept_track_name: str) -> Optional[str]:
    """Solo render contract step 4 (RECON #10): pre-render project-state
    assertion — exactly one sounding track, it is the stimulus-clip track,
    and its plugin set is clean (exactly one instrument-under-test, zero
    non-built-in fx). None = pass; a string = command_defect reason and the
    render must NOT start."""
    state = p473.zmq_command(url, {"cmd": "get_project_state",
                                   "command_timeout_ms": 60000})
    tracks = p473.track_map_from_state(state)
    if len(tracks) != 1:
        return (f"pre-render solo assertion failed: {len(tracks)} tracks in "
                f"project state (expected exactly 1): {sorted(tracks)}")
    if kept_track_name not in tracks:
        return (f"pre-render solo assertion failed: target track "
                f"{kept_track_name!r} missing, state has {sorted(tracks)}")
    plugins = tracks[kept_track_name].get("plugins", [])
    instruments = [p for p in plugins
                   if plugin_keep_class(str(p.get("name", ""))) == "instrument"]
    leftover_fx = [p for p in plugins
                   if plugin_keep_class(str(p.get("name", ""))) == "fx"]
    if len(instruments) != 1:
        return (f"pre-render solo assertion failed: expected exactly 1 "
                f"instrument under test on {kept_track_name!r}, found "
                f"{len(instruments)}: {[p.get('name') for p in plugins]}")
    if leftover_fx:
        return (f"pre-render solo assertion failed: non-built-in fx still "
                f"present on {kept_track_name!r}: "
                f"{[p.get('name') for p in leftover_fx]}")
    return None


def self_check_stimulus(args: argparse.Namespace) -> int:
    """Zero-stack proof (card 477 supervisor ruling RECON #9 + solo follow-up
    RECON #10): no kernel, no agent, no ZMQ, no build — build_fixture and the
    solo post-process are pure file rewrites. Builds BOTH fixtures from a
    COPY of the lesson project XML (the original is never touched, AGENTS 10)
    and asserts:
      melody : exactly 22 NOTEs, item-by-item identical to the 473 constant
               (p/b/l exact strings, v=90)
      sustain: exactly 1 NOTE, p=64, l=4.0 beats (3 s @80bpm), v=90
      module : p473.MELODY_NOTES restored after the override
      solo   : after solo_target_fixture both fixtures hold exactly ONE track
               (the stimulus-clip track, a 473 melody/theme track), the drum
               track is among the removed, stimulus notes preserved — both
               stimuli."""
    repo_root = Path(args.repo_root)
    lesson = (Path(args.lesson_project) if args.lesson_project.strip()
              else repo_root / "coord/runs/SRC-PRESET-AGENT-1"
              / "timbre_demo_20261121/lesson_project.xml")
    if not lesson.is_file():
        print(f"SELF-CHECK environment failure: lesson project missing: {lesson}",
              flush=True)
        return EXIT_ENV
    if args.artifacts_dir.strip():
        out_dir = Path(args.artifacts_dir).resolve() / "ear_gate" / "selfcheck"
    else:
        out_dir = Path(tempfile.mkdtemp(prefix="eargate_selfcheck_"))
    out_dir.mkdir(parents=True, exist_ok=True)
    work_copy = out_dir / "lesson_project.copy.xml"
    shutil.copy2(lesson, work_copy)
    print(f"[timbre_ear_gate] self-check (zero stack): lesson copy={work_copy}", flush=True)

    checks: List[Tuple[str, bool, str]] = []

    def check(name: str, ok: bool, detail: str = "") -> None:
        checks.append((name, ok, detail))

    melody_snapshot = list(p473.MELODY_NOTES)

    # ---- melody fixture (direct 473 path, no override) ----
    melody_fixture = out_dir / "fixture_melody.xml"
    info_m = build_fixture_with_stimulus(work_copy, melody_fixture, "melody")
    notes_m = read_theme_notes(melody_fixture)
    check("melody refill report == 22",
          info_m.get("theme_clip_refilled_notes") == len(melody_snapshot),
          f"report={info_m.get('theme_clip_refilled_notes')}")
    check("melody fixture has exactly 22 NOTEs", len(notes_m) == len(melody_snapshot),
          f"notes={len(notes_m)}")
    melody_items_ok = (len(notes_m) == len(melody_snapshot) and all(
        int(note["p"]) == pitch and note["b"] == f"{start:.4f}"
        and note["l"] == f"{length:.4f}" and note["v"] == "90"
        for note, (pitch, start, length) in zip(notes_m, melody_snapshot)))
    check("melody notes match the 473 constant item-by-item (p/b/l, v=90)",
          melody_items_ok)

    # ---- sustain fixture (module-attribute override, restored in finally) ----
    sustain_fixture = out_dir / "fixture_sustain.xml"
    info_s = build_fixture_with_stimulus(work_copy, sustain_fixture, "sustain")
    notes_s = read_theme_notes(sustain_fixture)
    check("sustain refill report == 1",
          info_s.get("theme_clip_refilled_notes") == len(SUSTAIN_NOTES),
          f"report={info_s.get('theme_clip_refilled_notes')}")
    check("sustain fixture has exactly 1 NOTE", len(notes_s) == 1,
          f"notes={len(notes_s)}")
    if notes_s:
        note = notes_s[0]
        check("sustain NOTE p=64 (E4)", note.get("p") == "64",
              f"p={note.get('p')}")
        check("sustain NOTE l=4.0 beats (=3 s @80bpm)",
              note.get("l") == f"{SUSTAIN_NOTES[0][2]:.4f}",
              f"l={note.get('l')}")
        check("sustain NOTE v=90 (fixed velocity)", note.get("v") == "90",
              f"v={note.get('v')}")
    check("p473.MELODY_NOTES restored after the override",
          p473.MELODY_NOTES == melody_snapshot)

    # ---- solo render contract step 1, zero-stack proof (RECON #10) ----
    # post-process both fixtures and assert: only the stimulus-clip track
    # remains (drum track etc. removed), stimulus notes preserved.
    def track_count(fixture: Path) -> int:
        return len(ET.parse(str(fixture)).getroot().findall(".//TRACK"))

    for label, src_fixture, expected_notes in (
            ("melody", melody_fixture, len(melody_snapshot)),
            ("sustain", sustain_fixture, len(SUSTAIN_NOTES))):
        pre_tracks = track_count(src_fixture)
        solo_fixture = out_dir / f"fixture_{label}_solo.xml"
        shutil.copy2(src_fixture, solo_fixture)
        solo = solo_target_fixture(solo_fixture)
        check(f"{label} solo post-process ok", bool(solo.get("ok")),
              json.dumps(solo, ensure_ascii=False)[:200])
        if not solo.get("ok"):
            continue
        post_root = ET.parse(str(solo_fixture)).getroot()
        post_tracks = post_root.findall(".//TRACK")
        kept = solo.get("kept_track_name", "")
        check(f"{label} solo: exactly 1 TRACK remains (was {pre_tracks})",
              len(post_tracks) == 1 and solo.get("remaining_track_count") == 1,
              f"remaining={len(post_tracks)}")
        check(f"{label} solo: kept track is a 473 melody/theme track",
              kept in p473.MELODY_TRACK_NAMES, f"kept={kept!r}")
        check(f"{label} solo: stimulus notes preserved after solo "
              f"({expected_notes} NOTEs)", len(read_theme_notes(solo_fixture)) == expected_notes,
              f"notes={len(read_theme_notes(solo_fixture))}")
        removed_names = solo.get("removed_track_names", [])
        check(f"{label} solo: all other tracks removed "
              f"(removed={len(removed_names)})", len(removed_names) == pre_tracks - 1,
              f"removed={removed_names}")
        check(f"{label} solo: drum track among the removed",
              any(p473.DRUM_TRACK_MARKER in name for name in removed_names),
              f"removed={removed_names}")

    failed = 0
    for name, ok, detail in checks:
        if ok:
            print(f"  ok: {name}", flush=True)
        else:
            failed += 1
            print(f"  FAIL: {name}" + (f" ({detail})" if detail else ""), flush=True)
    print(f"[timbre_ear_gate] self-check artifacts: {out_dir}", flush=True)
    if failed:
        print(f"[timbre_ear_gate] SELF-CHECK FAILED ({failed} checks)", flush=True)
        return EXIT_CMD_DEFECT
    print(f"[timbre_ear_gate] SELF-CHECK PASSED ({len(checks)} checks; stack NOT started)",
          flush=True)
    return EXIT_CHAIN_COMPLETE


# ---------------------------------------------------------------------------
# 473-channel composite helpers (all bodies reuse imported p473 functions)


def open_fixture_and_targets(url: str,
                             fixture_path: Path) -> Tuple[Optional[List[Tuple[str, str]]], Optional[Dict[str, Dict[str, Any]]], Optional[str]]:
    """473 leg_s 610-627 shape: open_project -> get_project_state -> first
    Surge instance per melody/theme track. Returns (targets, tracks,
    fail_reason); tracks is the full name->info map (the solo enforcement
    needs it, RECON #10)."""
    reply = p473.zmq_command(url, {"cmd": "open_project",
                                   "file_path": str(fixture_path.resolve()),
                                   "command_timeout_ms": 120000})
    if str(reply.get("status", "")) != "ok":
        return None, None, f"open_project failed: {json.dumps(reply, ensure_ascii=False)[:300]}"
    state = p473.zmq_command(url, {"cmd": "get_project_state",
                                   "command_timeout_ms": 60000})
    tracks = p473.track_map_from_state(state)
    targets: List[Tuple[str, str]] = []
    for name in p473.MELODY_TRACK_NAMES:
        for plugin in tracks.get(name, {}).get("plugins", []):
            if plugin["plugin_id"]:
                targets.append((tracks[name]["track_id"], plugin["plugin_id"]))
                break
    if not targets:
        return None, tracks, "no Surge instance found on melody/theme tracks"
    return targets, tracks, None


def ensure_surface(url: str, targets: List[Tuple[str, str]], gate_dir: Path,
                   cache: Dict[str, Any]) -> Tuple[Optional[List[Dict[str, Any]]], Optional[str]]:
    """473 leg_s 630-640 shape: capture the live surface once per run
    (plugin-global) and persist the BARE rows array (473 device fix at
    lines 636-639: plan --surface expects [], not {rows:[...]})."""
    if cache.get("rows") is not None:
        return cache["rows"], None
    surface = p473.capture_param_surface(url, targets[0][0], targets[0][1])
    if not surface.get("ok"):
        return None, f"param surface capture failed: {surface.get('error')}"
    rows = surface["rows"]
    cache["rows"] = rows
    cache["json_path"] = gate_dir / "surface" / "surge_surface_rows.json"
    cache["json_path"].parent.mkdir(parents=True, exist_ok=True)
    cache["json_path"].write_text(
        json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf-8")
    return rows, None


def build_plan(vitsrcpreset_exe: str, fxp_path: Path, plan_dir: Path,
               artifact_stem: str, surface_json: Path,
               adapter_manifest: str) -> Tuple[Optional[Dict[str, Any]], Optional[str]]:
    """473 leg_s 643-657 shape: vitsrcpreset transcript + plan
    (--manifest optional). Returns (plan_json, fail_reason)."""
    try:
        transcript = p473.run_vitsrcpreset(vitsrcpreset_exe,
                                           ["transcript", str(fxp_path)])
        t_path = plan_dir / f"transcript_{artifact_stem}.json"
        t_path.write_text(json.dumps(transcript, ensure_ascii=False, indent=1),
                          encoding="utf-8")
        plan_args = ["plan", "--transcript", str(t_path),
                     "--surface", str(surface_json)]
        if adapter_manifest:
            plan_args += ["--manifest", adapter_manifest]
        plan = p473.run_vitsrcpreset(vitsrcpreset_exe, plan_args)
        (plan_dir / f"plan_{artifact_stem}.json").write_text(
            json.dumps(plan, ensure_ascii=False, indent=1), encoding="utf-8")
        return plan, None
    except Exception as exc:  # noqa: BLE001 - 473 catches chain exceptions as environment
        return None, f"vitsrcpreset transcript/plan failed: {exc}"


def apply_plan_writes(url: str, targets: List[Tuple[str, str]],
                      write_plan: List[Dict[str, Any]],
                      surface_rows: List[Dict[str, Any]]) -> Tuple[List[Dict[str, Any]], int, int]:
    """473 leg_s 677-713 shape: typed writes on the melody instance with
    readback verify (normalized face conversion from row min/max when the
    plan carries domain values), best-effort mirror on the theme instance.
    Returns (verify_failures, applied, mirrored)."""
    verify_failures: List[Dict[str, Any]] = []
    applied = 0
    mirrored = 0

    def normalized_for(write: Dict[str, Any]) -> Optional[float]:
        normalized = write.get("normalized_value")
        if normalized is None:
            param_id = str(write.get("param_id"))
            row = next((r for r in surface_rows
                        if str(r.get("param_id")) == param_id), None)
            if row is None or row.get("max") in (None, 0):
                return None
            value = write.get("value")
            return float(value - row["min"]) / float(row["max"] - row["min"])
        return float(normalized)

    for write in write_plan:
        param_id = str(write.get("param_id"))
        normalized = normalized_for(write)
        if normalized is None:
            verify_failures.append({"param_id": param_id,
                                    "error": "no normalized face"})
            continue
        result = p473.write_param_normalized(url, targets[0][0], targets[0][1],
                                             param_id, normalized, surface_rows)
        if result.get("verified"):
            applied += 1
        else:
            verify_failures.append(result)
    if len(targets) > 1:
        for write in write_plan:
            normalized = normalized_for(write)
            if normalized is None:
                continue
            result = p473.write_param_normalized(url, targets[1][0], targets[1][1],
                                                 str(write.get("param_id")),
                                                 normalized, surface_rows)
            if result.get("verified"):
                mirrored += 1
    return verify_failures, applied, mirrored


def render_and_verdict(url: str, render_path: Path) -> Tuple[Optional[Dict[str, Any]], Optional[Tuple[str, str]]]:
    """473 leg_s 722-750 shape (the only unfactored 473 block; mirrored here
    with imported p473.zmq_command / p473.wav_max_abs / thresholds because the
    473 files must not be modified), plus the solo contract's
    use_master_plugins=false (RECON #10: bus FX off). Returns
    (render_info, fail) where fail is (class, reason) with class in
    {environment, command_defect}."""
    render_path.parent.mkdir(parents=True, exist_ok=True)
    try:
        reply = p473.zmq_command(url, {"cmd": "start_render",
                                       "file_path": str(render_path.resolve()),
                                       "bit_depth": 16,
                                       "use_master_plugins": False,
                                       "command_timeout_ms": 60000})
        if str(reply.get("status", "")) != "ok":
            return None, ("environment",
                          f"start_render failed: {json.dumps(reply, ensure_ascii=False)[:300]}")
        deadline = time.time() + p473.RENDER_WAIT_SEC
        while time.time() < deadline:
            time.sleep(2.0)
            if render_path.exists() and render_path.stat().st_size > 44:
                time.sleep(2.0)
                break
        if not render_path.exists() or render_path.stat().st_size <= 44:
            return None, ("command_defect",
                          f"render product missing after {p473.RENDER_WAIT_SEC}s")
        peak = p473.wav_max_abs(render_path)
        if "error" in peak:
            return None, ("environment", f"wav decode error: {peak.get('error')}")
        silent = (peak.get("peak_abs", 0) <= p473.NON_SILENCE_THRESHOLD
                  or peak.get("rms_abs", 0.0) <= p473.NON_SILENCE_RMS_THRESHOLD)
        info = {"wav": str(render_path), **peak, "use_master_plugins": False,
                "render_scope": "solo_target",
                "render_verdict": "SILENT" if silent else "NON-SILENT"}
        return info, None
    except Exception as exc:  # noqa: BLE001
        return None, ("environment", f"render exception: {exc}")


# ---------------------------------------------------------------------------
# mode: library (batch preset render, one WAV per preset)


def mode_library(args: argparse.Namespace, gate_dir: Path, items: List[Dict[str, Any]],
                 save_manifest) -> Tuple[str, int]:
    catalog_path = Path(args.catalog)
    if not catalog_path.is_file():
        items.append(precheck_item("library", "environment", "precheck",
                                   f"catalog missing: {catalog_path}"))
        save_manifest()
        return "environment", EXIT_ENV
    catalog = json.loads(catalog_path.read_text(encoding="utf-8"))
    candidates = [p for p in catalog.get("presets", []) if p.get("header_ok", True)]
    candidates = candidates[: args.limit]
    if not candidates:
        items.append(precheck_item("library", "command_defect", "precheck",
                                   "catalog yielded zero header_ok presets"))
        save_manifest()
        return "command_defect", EXIT_CMD_DEFECT
    if not Path(args.vitsrcpreset_exe).is_file():
        items.append(precheck_item("library", "environment", "precheck",
                                   f"vitsrcpreset CLI missing: {args.vitsrcpreset_exe}"))
        save_manifest()
        return "environment", EXIT_ENV

    base_fixture = Path(args.lesson_project)
    surface_cache: Dict[str, Any] = {"rows": None, "json_path": gate_dir / "surface" / "surge_surface_rows.json"}
    plan_dir = gate_dir / "plan"
    fixtures_dir = gate_dir / "fixtures"
    had_env = False
    had_defect = False

    for candidate in candidates:
        slug = slugify(candidate["name"])
        fxp_path = Path(args.surge_root) / "patches_factory" / \
            Path(candidate["relative_path"].replace("/", os.sep))
        item = new_item(f"library_{slug}", "library", preset=candidate["name"])
        items.append(item)
        save_manifest()

        if not fxp_path.is_file():
            # 473 leg_s 601-602: missing factory fxp is an environment precondition
            finish_item(item, "environment", "precheck", f"fxp missing: {fxp_path}")
            had_env = True
            save_manifest()
            break

        fixture_path = fixtures_dir / f"fixture_library_{slug}.xml"
        fixture_info = build_fixture_with_stimulus(base_fixture, fixture_path, args.stimulus)
        item["fixture"] = {"path": str(fixture_path), **fixture_info}
        if fixture_info["theme_clip_refilled_notes"] != expected_refill_notes(args.stimulus):
            finish_item(item, "command_defect", "fixture",
                        "theme clip refill note count mismatch")
            had_defect = True
            save_manifest()
            continue
        # solo render contract step 1 (RECON #10): strip every track that does
        # not carry the refilled stimulus clip, before open_project
        solo_info = solo_target_fixture(fixture_path)
        if not solo_info.get("ok"):
            finish_item(item, "command_defect", "solo_fixture",
                        f"solo post-process failed: {solo_info.get('error')}")
            had_defect = True
            save_manifest()
            continue
        item["fixture"]["solo"] = solo_info
        save_manifest()

        applied = 0
        try:
            targets, tracks, fail = open_fixture_and_targets(args.kernel_zmq, fixture_path)
            if fail:
                finish_item(item, "command_defect", "fixture", fail)
                had_defect = True
                save_manifest()
                continue
            item["targets"] = [{"track_id": t, "plugin_id": p} for t, p in targets]
            # solo render contract step 3 (RECON #10): remove non-built-in fx
            # on the target track; failure is structural (same fixture every
            # item) -> stop-and-report
            removed_fx, fail = enforce_target_solo(args.kernel_zmq, tracks,
                                                   solo_info["kept_track_name"])
            if fail:
                finish_item(item, "command_defect", "solo_enforce", fail)
                had_defect = True
                save_manifest()
                break
            item["removed_fx"] = removed_fx
            save_manifest()
            surface_rows, fail = ensure_surface(args.kernel_zmq, targets, gate_dir, surface_cache)
            if fail:
                finish_item(item, "command_defect", "surface", fail)
                had_defect = True
                save_manifest()
                continue
            item["param_surface_rows"] = len(surface_rows)
            plan, fail = build_plan(args.vitsrcpreset_exe, fxp_path, plan_dir,
                                    f"library_{slug}", surface_cache["json_path"],
                                    args.adapter_manifest)
            if fail:
                # 473 leg_s 718-719: transport/CLI failures are environment
                finish_item(item, "environment", "plan", fail)
                had_env = True
                save_manifest()
                break
            plans = plan.get("plans") or []
            if not plans:
                finish_item(item, "command_defect", "plan",
                            f"vitsrcpreset produced no plan: {json.dumps(plan, ensure_ascii=False)[:300]}")
                had_defect = True
                save_manifest()
                continue
            p0 = plans[0]
            if p0.get("wavetable_risk"):
                # 473 leg_s 659-665: honest skip state
                item["render"] = {"skipped": True}
                item["render_verdict"] = "SKIPPED_WAVETABLE_RISK"
                finish_item(item, "observation", None, None)
                print(f"[timbre_ear_gate] library {candidate['name']!r}: skipped (wavetable risk)", flush=True)
                save_manifest()
                continue
            write_plan = p0.get("write_plan") or []
            if not write_plan:
                item["render"] = {"skipped": True}
                item["render_verdict"] = "SKIPPED_BRIDGE_EMPTY"
                finish_item(item, "observation", None, None)
                print(f"[timbre_ear_gate] library {candidate['name']!r}: skipped (empty bridge plan)", flush=True)
                save_manifest()
                continue
            item["plan_writes"] = len(write_plan)
            verify_failures, applied, mirrored = apply_plan_writes(
                args.kernel_zmq, targets, write_plan, surface_rows)
            item["apply"] = {"applied": applied, "verify_failures": len(verify_failures),
                             "mirrored": mirrored}
            save_manifest()
            if verify_failures:
                finish_item(item, "command_defect", "apply",
                            f"{len(verify_failures)} writes failed readback verify")
                had_defect = True
                save_manifest()
                continue
            # solo render contract step 4 (RECON #10): pre-render assertion —
            # exactly one sounding track with a clean plugin set; failure
            # classifies command_defect and NO render starts
            fail = assert_solo_state(args.kernel_zmq, solo_info["kept_track_name"])
            if fail:
                finish_item(item, "command_defect", "solo_assert", fail)
                had_defect = True
                save_manifest()
                break
        except Exception as exc:  # noqa: BLE001 - 473 chain-exception shape
            finish_item(item, "environment", "chain", f"exception: {exc}")
            had_env = True
            save_manifest()
            break

        render_path = gate_dir / "library" / f"{slug}.wav"
        info, fail = render_and_verdict(args.kernel_zmq, render_path)
        if fail:
            cls, reason = fail
            finish_item(item, cls, "render", reason)
            if cls == "environment":
                had_env = True
                save_manifest()
                break
            had_defect = True
            save_manifest()
            continue
        item["render"] = info
        item["wav"] = info["wav"]
        item["render_verdict"] = info["render_verdict"]
        finish_item(item, "observation", None, None)
        print(f"[timbre_ear_gate] library {candidate['name']!r}: "
              f"{info['render_verdict']} peak={info.get('peak_dbfs')} dBFS "
              f"applied={applied}", flush=True)
        save_manifest()

    if had_env:
        return "environment", EXIT_ENV
    if had_defect:
        return "command_defect", EXIT_CMD_DEFECT
    return "chain_complete", EXIT_CHAIN_COMPLETE


# ---------------------------------------------------------------------------
# mode: sweep (fixed base preset, single-parameter sweep)


def mode_sweep(args: argparse.Namespace, resolved: Dict[str, Any],
               gate_dir: Path, items: List[Dict[str, Any]],
               save_manifest) -> Tuple[str, int]:
    fxp_path = Path(args.base_preset)
    if not fxp_path.is_file():
        items.append(precheck_item("sweep", "environment", "precheck",
                                   f"base preset missing: {fxp_path}"))
        save_manifest()
        return "environment", EXIT_ENV
    if not Path(args.vitsrcpreset_exe).is_file():
        items.append(precheck_item("sweep", "environment", "precheck",
                                   f"vitsrcpreset CLI missing: {args.vitsrcpreset_exe}"))
        save_manifest()
        return "environment", EXIT_ENV
    base_fixture = Path(args.lesson_project)
    if not base_fixture.is_file():
        items.append(precheck_item("sweep", "environment", "precheck",
                                   f"lesson project fixture missing: {base_fixture}"))
        save_manifest()
        return "environment", EXIT_ENV

    value_pairs = [(t.strip(), float(t.strip()))
                   for t in args.values.split(",") if t.strip()]
    param_dir_token = fs_token(args.param)

    # shared fixture (identical content for every value; open_project per
    # value resets the live plugin state)
    fixtures_dir = gate_dir / "fixtures"
    fixture_path = fixtures_dir / "fixture_sweep.xml"
    try:
        fixture_info = build_fixture_with_stimulus(base_fixture, fixture_path, args.stimulus)
    except Exception as exc:  # noqa: BLE001
        items.append(precheck_item("sweep", "command_defect", "fixture",
                                   f"fixture build failed: {exc}"))
        save_manifest()
        return "command_defect", EXIT_CMD_DEFECT
    if fixture_info["theme_clip_refilled_notes"] != expected_refill_notes(args.stimulus):
        items.append(precheck_item("sweep", "command_defect", "fixture",
                                   "theme clip refill note count mismatch"))
        save_manifest()
        return "command_defect", EXIT_CMD_DEFECT
    # solo render contract step 1 (RECON #10): strip every track that does
    # not carry the refilled stimulus clip, before any open_project
    solo_info = solo_target_fixture(fixture_path)
    if not solo_info.get("ok"):
        items.append(precheck_item("sweep", "command_defect", "solo_fixture",
                                   f"solo post-process failed: {solo_info.get('error')}"))
        save_manifest()
        return "command_defect", EXIT_CMD_DEFECT

    surface_cache: Dict[str, Any] = {"rows": None, "json_path": gate_dir / "surface" / "surge_surface_rows.json"}
    plan_dir = gate_dir / "plan"
    # plan is deterministic from transcript+surface — build once, reuse across
    # values (open_project per value re-applies it onto a fresh live state)
    plan_state: Dict[str, Any] = {"built": False, "write_plan": None,
                                  "skip_verdict": None, "plan_writes": 0}
    had_env = False
    had_defect = False

    for value_token, value in value_pairs:
        item = new_item(f"sweep_{param_dir_token}_{fs_token(value_token)}", "sweep",
                        preset=fxp_path.stem, param=args.param, value=value)
        item["fixture"] = {"path": str(fixture_path), "solo": solo_info}
        items.append(item)
        save_manifest()

        try:
            targets, tracks, fail = open_fixture_and_targets(args.kernel_zmq, fixture_path)
            if fail:
                finish_item(item, "command_defect", "fixture", fail)
                had_defect = True
                save_manifest()
                continue
            item["targets"] = [{"track_id": t, "plugin_id": p} for t, p in targets]
            # solo render contract step 3 (RECON #10): remove non-built-in fx
            # on the target track after each fresh open; failure is structural
            # -> stop-and-report
            removed_fx, fail = enforce_target_solo(args.kernel_zmq, tracks,
                                                   solo_info["kept_track_name"])
            if fail:
                finish_item(item, "command_defect", "solo_enforce", fail)
                had_defect = True
                save_manifest()
                break
            item["removed_fx"] = removed_fx
            save_manifest()
            surface_rows, fail = ensure_surface(args.kernel_zmq, targets, gate_dir, surface_cache)
            if fail:
                finish_item(item, "command_defect", "surface", fail)
                had_defect = True
                save_manifest()
                continue
            item["param_surface_rows"] = len(surface_rows)

            if not plan_state["built"]:
                plan, fail = build_plan(args.vitsrcpreset_exe, fxp_path, plan_dir,
                                        "sweep", surface_cache["json_path"],
                                        args.adapter_manifest)
                if fail:
                    finish_item(item, "environment", "plan", fail)
                    had_env = True
                    save_manifest()
                    break
                plans = plan.get("plans") or []
                if not plans:
                    items.append(precheck_item(
                        "sweep", "command_defect", "plan",
                        f"vitsrcpreset produced no plan: {json.dumps(plan, ensure_ascii=False)[:300]}"))
                    save_manifest()
                    return "command_defect", EXIT_CMD_DEFECT
                p0 = plans[0]
                if p0.get("wavetable_risk"):
                    plan_state["skip_verdict"] = "SKIPPED_WAVETABLE_RISK"
                elif not (p0.get("write_plan") or []):
                    plan_state["skip_verdict"] = "SKIPPED_BRIDGE_EMPTY"
                else:
                    plan_state["write_plan"] = p0.get("write_plan") or []
                    plan_state["plan_writes"] = len(plan_state["write_plan"])
                plan_state["built"] = True

            if plan_state["skip_verdict"]:
                item["render"] = {"skipped": True}
                item["render_verdict"] = plan_state["skip_verdict"]
                finish_item(item, "observation", None, None)
                print(f"[timbre_ear_gate] sweep {args.param}={value_token}: "
                      f"skipped ({plan_state['skip_verdict']})", flush=True)
                save_manifest()
                continue

            item["plan_writes"] = plan_state["plan_writes"]
            verify_failures, applied, mirrored = apply_plan_writes(
                args.kernel_zmq, targets, plan_state["write_plan"], surface_rows)
            item["apply"] = {"applied": applied, "verify_failures": len(verify_failures),
                             "mirrored": mirrored}
            if verify_failures:
                finish_item(item, "command_defect", "apply",
                            f"{len(verify_failures)} base-preset writes failed readback verify")
                had_defect = True
                save_manifest()
                continue

            # ---- the single-parameter override (473 write_param_normalized) ----
            param_id = resolved["param_id"]
            if param_id is None:
                param_id = param_id_by_surface_name(resolved["token"], surface_rows)
                if param_id is None:
                    finish_item(item, "command_defect", "override",
                                f"param token {resolved['token']!r} not found on the "
                                f"live surface by name (control_types-sourced token)")
                    had_defect = True
                    save_manifest()
                    continue
                item["override_param_id"] = param_id
            override = p473.write_param_normalized(args.kernel_zmq, targets[0][0],
                                                   targets[0][1], param_id,
                                                   value, surface_rows)
            item["override"] = override
            if not override.get("verified"):
                finish_item(item, "command_defect", "override",
                            "sweep value failed readback verify "
                            f"(|delta| <= {p473.READBACK_TOLERANCE})")
                had_defect = True
                save_manifest()
                continue
            if len(targets) > 1:
                # best-effort mirror onto the theme instance (473 701-713 shape)
                p473.write_param_normalized(args.kernel_zmq, targets[1][0],
                                            targets[1][1], param_id, value,
                                            surface_rows)
            # solo render contract step 4 (RECON #10): pre-render assertion —
            # exactly one sounding track with a clean plugin set; failure
            # classifies command_defect and NO render starts
            fail = assert_solo_state(args.kernel_zmq, solo_info["kept_track_name"])
            if fail:
                finish_item(item, "command_defect", "solo_assert", fail)
                had_defect = True
                save_manifest()
                break
        except Exception as exc:  # noqa: BLE001
            finish_item(item, "environment", "chain", f"exception: {exc}")
            had_env = True
            save_manifest()
            break

        render_path = gate_dir / "sweeps" / param_dir_token / fs_token(value_token) / "render.wav"
        info, fail = render_and_verdict(args.kernel_zmq, render_path)
        if fail:
            cls, reason = fail
            finish_item(item, cls, "render", reason)
            if cls == "environment":
                had_env = True
                save_manifest()
                break
            had_defect = True
            save_manifest()
            continue
        item["render"] = info
        item["wav"] = info["wav"]
        item["render_verdict"] = info["render_verdict"]
        finish_item(item, "observation", None, None)
        print(f"[timbre_ear_gate] sweep {args.param}={value_token}: "
              f"{info['render_verdict']} peak={info.get('peak_dbfs')} dBFS", flush=True)
        save_manifest()

    if had_env:
        return "environment", EXIT_ENV
    if had_defect:
        return "command_defect", EXIT_CMD_DEFECT
    return "chain_complete", EXIT_CHAIN_COMPLETE


# ---------------------------------------------------------------------------
# main


def main() -> int:
    parser = argparse.ArgumentParser(
        description="477 ear-gate render device (zero-LLM; never boots/stops stack)",
        epilog=("stimulus: 'melody' = verbatim 473 reuse (direct call); "
                "'sustain' = single E4 note (MIDI 64, 4 beats = 3 s @80bpm, "
                "velocity 90) via a module-attribute override of "
                "p473.MELODY_NOTES around build_fixture, restored in finally "
                "(473 files never modified; supervisor ruling 2026-11-23, "
                "RECON #9). "
                "Render scope: every render is the stimulus-clip track SOLO "
                "(other tracks removed from the fixture XML pre-open), "
                "start_render use_master_plugins=false, non-built-in fx on "
                "the target track removed (manifest removed_fx), pre-render "
                "one-sounding-track assertion (RECON #10). "
                "Exit codes: 0 complete/self-check pass; 2 environment/"
                "run-gate; 3 usage; 4 command defect. "
                "Run gate: VIT_TIMBRE_EAR_GATE_CONFIRM=1."))
    parser.add_argument("--mode", default="library", choices=["library", "sweep"])
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555")
    parser.add_argument("--artifacts-dir", default="",
                        help="matrix runs: artifacts root (required for library/sweep; "
                             "self-check defaults to a fresh temp dir)")
    parser.add_argument("--self-check-stimulus", action="store_true",
                        help="zero-stack self-test: build melody+sustain fixtures from a "
                             "copy of the lesson project XML and assert the refill contents "
                             "(no kernel, no ZMQ, no build; exit 0 on pass)")
    parser.add_argument("--repo-root", default=str(Path(__file__).resolve().parents[1]))
    parser.add_argument("--lesson-project", default="")
    parser.add_argument("--catalog", default="",
                        help="library mode: shortlist json (default: 473 surge_keyboard_shortlist.json)")
    parser.add_argument("--limit", type=int, default=3,
                        help="library mode: candidate budget")
    parser.add_argument("--base-preset", default="",
                        help="sweep mode: base .fxp path")
    parser.add_argument("--param", default="",
                        help="sweep mode: alias token | raw numeric param id | "
                             "control_types token (see RECON #5)")
    parser.add_argument("--values", default="",
                        help="sweep mode: comma-separated normalized 0..1 values")
    parser.add_argument("--stimulus", default="melody", choices=["melody", "sustain"])
    parser.add_argument("--surge-root", default=r"C:\ProgramData\Surge XT")
    parser.add_argument("--vitsrcpreset-exe", default="")
    parser.add_argument("--adapter-manifest", default="",
                        help="surge-xt.manifest.json for alias resolution + plan (default: repo manifest)")
    args = parser.parse_args()  # --help exits 0 here, before any other step

    # ---- zero-stack self-test (no run gate, no stack, no sustain refusal) ----
    if args.self_check_stimulus:
        return self_check_stimulus(args)

    # ---- run gate (473 lines 849-851 shape; absent => exit 2, no side effects) ----
    if os.environ.get(RUN_GATE_ENV) != "1":
        print(f"REFUSED: {RUN_GATE_ENV} != 1 (run gate). No side effects.", flush=True)
        return EXIT_ENV

    # ---- usage validation (exit 3; still no side effects) ----
    if not args.artifacts_dir.strip():
        print("usage: --artifacts-dir is required for library/sweep matrix runs",
              flush=True)
        return EXIT_USAGE
    if args.stimulus not in ("melody", "sustain"):
        print("usage: --stimulus must be melody|sustain", flush=True)
        return EXIT_USAGE
    value_pairs: List[Tuple[str, float]] = []
    if args.mode == "sweep":
        if not args.base_preset.strip():
            print("usage: --mode sweep requires --base-preset", flush=True)
            return EXIT_USAGE
        if not args.param.strip():
            print("usage: --mode sweep requires --param", flush=True)
            return EXIT_USAGE
        if not args.values.strip():
            print("usage: --mode sweep requires --values (comma-separated 0..1)", flush=True)
            return EXIT_USAGE
        for token in args.values.split(","):
            token = token.strip()
            if not token:
                continue
            try:
                v = float(token)
            except ValueError:
                print(f"usage: --values token {token!r} is not a number", flush=True)
                return EXIT_USAGE
            if not (math.isfinite(v) and 0.0 <= v <= 1.0):
                print(f"usage: --values token {token!r} outside normalized range [0,1]", flush=True)
                return EXIT_USAGE
            value_pairs.append((token, v))
        if not value_pairs:
            print("usage: --values yielded zero usable tokens", flush=True)
            return EXIT_USAGE

    # ---- defaults (473 main 853-866 shape) ----
    repo_root = Path(args.repo_root)
    if not args.lesson_project:
        args.lesson_project = str(repo_root / "coord/runs/SRC-PRESET-AGENT-1"
                                  / "timbre_demo_20261121/lesson_project.xml")
    if not args.catalog:
        args.catalog = str(repo_root / "coord/runs/PRESET-LIB-KEYS-1/catalog"
                           / "surge_keyboard_shortlist.json")
    if not args.vitsrcpreset_exe:
        args.vitsrcpreset_exe = str(Path(args.artifacts_dir).resolve().parent.parent
                                    / "bin" / "vitsrcpreset.exe")
    if not args.adapter_manifest:
        args.adapter_manifest = str(repo_root / "agent/internal/instruments/adapters"
                                    / "surge-xt.manifest.json")

    # ---- sweep param static resolution (manifest-driven; exit 3 when dead) ----
    aliases, control_types = load_adapter_manifest(args.adapter_manifest)
    resolved: Optional[Dict[str, Any]] = None
    if args.mode == "sweep":
        resolved = resolve_param_token(args.param, aliases, control_types)
        if resolved is None:
            print(f"usage: --param {args.param!r} is not resolvable "
                  f"(manifest alias token, raw numeric id, or control_types "
                  f"token; manifest={args.adapter_manifest} "
                  f"exists={Path(args.adapter_manifest).is_file()})", flush=True)
            return EXIT_USAGE
        print(f"[timbre_ear_gate] param resolution: {json.dumps(resolved, ensure_ascii=False)}",
              flush=True)

    # ---- artifacts (first side effect; gated above) ----
    artifacts = Path(args.artifacts_dir).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    gate_dir = artifacts / "ear_gate"
    gate_dir.mkdir(parents=True, exist_ok=True)
    stamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    manifest: Dict[str, Any] = {
        "schema": SCHEMA,
        "card": CARD_ID,
        "stamp": stamp,
        "mode": args.mode,
        "stimulus": args.stimulus,
        "artifacts_dir": str(gate_dir),
        "lesson_project": args.lesson_project,
        "catalog": args.catalog if args.mode == "library" else None,
        "limit": args.limit if args.mode == "library" else None,
        "base_preset": args.base_preset if args.mode == "sweep" else None,
        "param": args.param if args.mode == "sweep" else None,
        "param_resolution": resolved,
        "values": [v for _, v in value_pairs] if args.mode == "sweep" else None,
        "melody_notes_count": len(p473.MELODY_NOTES),
        "items": [],
    }

    def save_manifest() -> None:
        (gate_dir / "manifest.json").write_text(
            json.dumps(manifest, ensure_ascii=False, indent=1), encoding="utf-8")

    save_manifest()
    if args.mode == "library":
        exit_class, code = mode_library(args, gate_dir, manifest["items"], save_manifest)
    else:
        exit_class, code = mode_sweep(args, resolved, gate_dir, manifest["items"],
                                      save_manifest)
    manifest["exit_code"] = code
    manifest["exit_class"] = exit_class
    save_manifest()
    print(f"[timbre_ear_gate] CHAIN COMPLETE exit={code} class={exit_class} "
          f"items={len(manifest['items'])}", flush=True)
    return code


if __name__ == "__main__":
    sys.exit(main())
