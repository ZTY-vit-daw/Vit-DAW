#!/usr/bin/env python3
"""613-C INSTRUMENT-WIRING-1 real-stack driver: design-source instrument soundfont ->
Juicy SF actually sounding, through the agent HTTP face.

The driver NEVER starts/stops the stack: scripts/run_plugin_state_wiring_smoke.ps1 owns
the berth (442 lease gate, port precheck, recents/workspace snapshot+restore, kernel +
agent start/stop). This script talks to:
  - kernel ZMQ REQ face: preflight project (plugin identifier + bank/preset param ids),
    independent post assertions (plugin_list_programs / get_plugin_state /
    get_plugin_parameters);
  - agent HTTP face: POST /agent/legame/audition/material (the product path under test)
    and .../material/stop;
  - kernel log file: VIT309_RTLEVEL realtime level tap (env VIT309_RTLEVEL=1) as the
    audibility evidence.

Flow under test (card "运行时接线"):
  design/plan instrument with `soundfont` -> agent mounts instrument -> get_plugin_state
  -> PatchSoundFontPath -> set_plugin_state -> plugin_list_programs first item is a real
  timbre name (not "Preset N") -> set_plugin_param bank/program -> transport play.
  Negative control: missing soundfont file must fail the instrument load (no playback),
  with the two candidate roots named in the error.

Reuses the 613-B driver (scripts/plugin_state_smoke.py) for the JUCE MemoryBlock codec,
SMF writer and kernel VSP envelope helpers (same repo, single source of wire knowledge).

Exit codes: 0 all assertions pass; 1 assertion failure; 2 kernel/agent unreachable or
environment; 3 usage. --selftest runs zero-stack codec/plan/RTLEVEL-parser checks
(no kernel, no agent, no network); the ps1 wrapper's self-check mode uses it.

Wire format knowledge (ported/verified in 613 REPORT section 3, 613-B driver):
  engine plugin `state` = juce::MemoryBlock::toBase64Encoding(); decoded chunk =
  copyXmlToBinary wrapper around <VST3PluginState><IComponent>base64(VstW|CcnK|chunk)
  </IComponent></VST3PluginState>; Juicy SF plugin XML root <MYPLUGINSETTINGS> with
  <soundFont path="..."/>; fxBank has TWO length fields (byteSize + content.data.size).
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import struct
import sys
import time
import urllib.error
import urllib.request
import uuid
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

# Reuse the 613-B zero-LLM driver module (same scripts dir): codec/SMF/kernel helpers.
try:
    import plugin_state_smoke as ref
except ImportError:  # selftest reports it; smoke mode is an environment failure
    ref = None

try:
    import zmq
except ImportError:  # --selftest stays import-clean without pyzmq; smoke mode exits 2
    zmq = None

CARD_ID = "613-C-INSTRUMENT-WIRING-1"
CLIENT_ID = "smoke.instrument_wiring"
AGENT_MATERIAL_PATH = "/agent/legame/audition/material"
AGENT_STOP_PATH = "/agent/legame/audition/material/stop"
LONG_WAIT_MS = 120_000
HTTP_TIMEOUT_S = 240.0
RTLEVEL_DEFAULT_THRESHOLD_DB = -60.0
RTLEVEL_DEFAULT_WAIT_S = 20.0
# Juicy SF 3.1.0 bank/preset automatable parameter ids (613 REPORT section 1; only used
# as fallback when live name discovery on the kernel parameter table fails).
FALLBACK_BANK_PARAM = "3016252"
FALLBACK_PRESET_PARAM = "1167385311"
BANK_VALUE = 0
# 用户 2026-12-03 耳听裁定默认钢琴：bank 0 / program 2 = Electric Grand Piano
# (the smoke sets it to prove set_plugin_param bank/program is wired after load).
PRESET_VALUE = 2

RTLEVEL_RE = re.compile(r"VIT309_RTLEVEL track=(\S+) name=\"([^\"]*)\" db_l=(-?\d+(?:\.\d+)?) db_r=(-?\d+(?:\.\d+)?)")

# ---------------------------------------------------------------------------
# little helpers


def utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def new_id(prefix: str) -> str:
    return f"{prefix}_{uuid.uuid4().hex}"


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def require(condition: bool, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def factory_preset_name(name: str) -> bool:
    """True when a plugin program name is the factory-preset placeholder "Preset N"."""
    return re.fullmatch(r"Preset \d+", name or "") is not None


def first_row(rows: Any) -> dict[str, Any] | None:
    if isinstance(rows, list):
        for row in rows:
            if isinstance(row, dict):
                return row
    return None


# ---------------------------------------------------------------------------
# artifacts recorder


class RunArtifacts:
    """Writes request/response/kernel-command artifacts under --run-dir (never source tree)."""

    def __init__(self, run_dir: Path) -> None:
        self.run_dir = run_dir
        self.requests_dir = run_dir / "requests"
        self.responses_dir = run_dir / "responses"
        self.requests_dir.mkdir(parents=True, exist_ok=True)
        self.responses_dir.mkdir(parents=True, exist_ok=True)
        self.commands_path = run_dir / "kernel_commands.jsonl"
        self.checks: list[dict[str, Any]] = []
        self.seq = 0

    def record_http(self, label: str, status: int, body: Any) -> None:
        self.seq += 1
        (self.responses_dir / f"{self.seq:03d}_{label}.json").write_text(
            json.dumps({"status": status, "body": body}, ensure_ascii=False, indent=1), encoding="utf-8"
        )

    def record_kernel(self, command: str, args: dict[str, Any], reply: dict[str, Any]) -> None:
        row = {"t": utc_now(), "cmd": command, "args": args, "status": reply.get("status"), "message": reply.get("message")}
        with self.commands_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(row, ensure_ascii=False) + "\n")

    def check(self, label: str, condition: bool, detail: str = "") -> None:
        self.checks.append({"label": label, "pass": bool(condition), "detail": str(detail)[:600]})
        print(f"[{'PASS' if condition else 'FAIL'}] {label}" + (f" - {detail[:300]}" if not condition else ""), flush=True)
        require(condition, f"assertion failed: {label}" + (f" ({detail[:600]})" if detail else ""))


# ---------------------------------------------------------------------------
# agent HTTP face


def agent_http(base_url: str, method: str, path: str, artifacts: RunArtifacts, label: str, body: dict[str, Any] | None = None) -> tuple[int, Any]:
    url = base_url.rstrip("/") + path
    data = None
    headers = {"Accept": "application/json"}
    if body is not None:
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json; charset=utf-8"
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=HTTP_TIMEOUT_S) as response:
            status = response.status
            raw = response.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        status = exc.code
        raw = exc.read().decode("utf-8", errors="replace")
    except urllib.error.URLError as exc:
        raise RuntimeError(f"agent unreachable at {url}: {exc}") from exc
    try:
        payload = json.loads(raw) if raw.strip() else {}
    except json.JSONDecodeError:
        payload = {"raw": raw[:2000]}
    artifacts.record_http(label, status, payload)
    return status, payload


def agent_health(base_url: str, artifacts: RunArtifacts) -> None:
    status, payload = agent_http(base_url, "GET", "/health", artifacts, "health")
    require(status == 200, f"agent /health status={status}: {payload}")


# ---------------------------------------------------------------------------
# kernel ZMQ REQ face (VSP envelope; helpers from the 613-B driver module)


class Kernel:
    def __init__(self, artifacts: RunArtifacts, url: str, timeout_ms: int) -> None:
        self.artifacts = artifacts
        self.url = url
        self.timeout_ms = timeout_ms
        self.socket = None
        self.session_id = ""

    def connect(self) -> None:
        require(zmq is not None, "pyzmq is not installed (pip install pyzmq)")
        ctx = zmq.Context.instance()
        self.socket = ref.wait_for_kernel(ctx, self.url, self.timeout_ms)
        self.session_id = ref.vsp_hello(self.socket, self.timeout_ms)

    def close(self) -> None:
        if self.socket is not None:
            self.socket.close(linger=0)
            self.socket = None

    def cmd(self, command: str, args: dict[str, Any] | None = None, *, timeout_ms: int | None = None, ok: bool = True) -> dict[str, Any]:
        wait = timeout_ms or self.timeout_ms
        merged = dict(args or {})
        merged["command_timeout_ms"] = wait
        reply = ref.send_vsp_command(self.socket, self.session_id, command, merged, wait + 5000)
        self.artifacts.record_kernel(command, {k: v for k, v in merged.items() if k != "command_timeout_ms"}, reply)
        if ok:
            status = str(reply.get("status", "")).strip().lower()
            require(status in {"ok", "success", "completed"}, f"{command} failed: {json.dumps(reply, ensure_ascii=False)[:1200]}")
        return reply


# ---------------------------------------------------------------------------
# plan building (temp isolated lesson package under --run-dir; never repo samples)


def build_positive_plan(
    lesson_dir: Path,
    *,
    card_id: str,
    plugin_identifier: str,
    bank_param: str,
    preset_param: str,
    soundfont_rel: str,
    midi_rel: str,
    midi_sha256: str,
    node_ids: list[str],
) -> dict[str, Any]:
    """Sidecar vit.legame_audition_plan.v0 with one soundfont instrument (temp package)."""
    node_rows = [
        {
            "node_id": node_id,
            "audition": {
                "source_kind": "material_midi",
                "material": "m-scale",
                "instrument": "inst-juicy",
                "transport": {"loop": True, "start_seconds": 0.0, "end_seconds": 0.0, "stop": "user"},
            },
        }
        for node_id in node_ids
    ]
    return {
        "schema_version": "vit.legame_audition_plan.v0",
        "card_id": card_id,
        "produces_audio_asset": False,
        "instruments": [
            {
                "id": "inst-juicy",
                "plugin": plugin_identifier,
                "display_name": "钢琴（Juicy SF + 音色库）",
                "soundfont": soundfont_rel,
                "params": {bank_param: float(BANK_VALUE), preset_param: float(PRESET_VALUE)},
            }
        ],
        "fx_chains": [],
        "tracks": [
            {
                "id": "t-scale",
                "name": "smoke613c-scale",
                "role": "reference",
                "source_kind": "material_midi",
                "material": "m-scale",
                "instrument": "inst-juicy",
            }
        ],
        "nodes": node_rows,
        "assets": [{"material_id": "m-scale", "kind": "midi_reference", "file": midi_rel, "sha256": midi_sha256}],
        "runtime_operations": [],
    }


def write_plan(path: Path, plan: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(plan, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")


def stage_lesson_package(
    lesson_dir: Path,
    *,
    plugin_identifier: str,
    source_soundfont: Path,
    bank_param: str,
    preset_param: str,
    card_id: str,
    node_ids: list[str],
    include_soundfont: bool,
) -> dict[str, Any]:
    """Stage an isolated lesson package (plan + MIDI + soundfont) under the run dir.

    Layout (explicit sidecar mode): lesson/<card>.audition.plan.json resolves the
    soundfont relative to the plan directory (= 课例包根 for this berth).
    """
    lesson_dir.mkdir(parents=True, exist_ok=True)
    midi_rel = "assets/c-major-scale.mid"
    midi_path = lesson_dir / midi_rel
    midi_path.parent.mkdir(parents=True, exist_ok=True)
    end_tick = ref.write_smf0(midi_path, 480, ref.c_major_scale_events(), tempo_bpm=110.0)
    soundfont_rel = "soundfonts/GeneralUser-GS.sf2"
    soundfont_path = lesson_dir / soundfont_rel
    if include_soundfont:
        soundfont_path.parent.mkdir(parents=True, exist_ok=True)
        soundfont_path.write_bytes(source_soundfont.read_bytes())
    plan = build_positive_plan(
        lesson_dir,
        card_id=card_id,
        plugin_identifier=plugin_identifier,
        bank_param=bank_param,
        preset_param=preset_param,
        soundfont_rel=soundfont_rel,
        midi_rel=midi_rel,
        midi_sha256=sha256_file(midi_path),
        node_ids=node_ids,
    )
    plan_path = lesson_dir / f"{card_id}.audition.plan.json"
    write_plan(plan_path, plan)
    return {
        "lesson_dir": lesson_dir,
        "plan_path": plan_path,
        "soundfont_rel": soundfont_rel,
        "soundfont_path": soundfont_path,
        "midi_rel": midi_rel,
        "midi_end_tick": end_tick,
        "plan": plan,
    }


# ---------------------------------------------------------------------------
# kernel preflight: plugin identifier + bank/preset param ids (fresh throwaway project)


def preflight_plugin_parameters(kernel: Kernel, plugin_path: str, artifacts: RunArtifacts) -> dict[str, Any]:
    kernel.cmd("new_project", {})
    track_reply = kernel.cmd("add_track", {})
    track_id = str(track_reply.get("track_id") or "")
    require(track_id != "", "preflight add_track returned no track_id")
    instance = kernel.cmd("instantiate_plugin", {"track_id": track_id, "plugin_path": plugin_path}, timeout_ms=LONG_WAIT_MS)
    plugin_id = str(instance.get("plugin_id") or instance.get("plugin_item_id") or "")
    require(plugin_id != "", "preflight instantiate_plugin returned no plugin_id")
    identifier = str(instance.get("plugin_identifier") or "").strip()
    require(identifier != "", "preflight instantiate_plugin returned no plugin_identifier")
    params_reply = kernel.cmd("get_plugin_parameters", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
    rows = params_reply.get("parameters")
    rows = [row for row in rows if isinstance(row, dict)] if isinstance(rows, list) else []
    (artifacts.run_dir / "preflight_parameters.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf-8")

    def find_param(pattern: str) -> str:
        regex = re.compile(pattern, re.IGNORECASE)
        for row in rows:
            if regex.search(str(row.get("name", ""))):
                return str(row.get("param_id") or row.get("id") or "")
        return ""

    bank_param = find_param(r"bank") or FALLBACK_BANK_PARAM
    preset_param = find_param(r"patch|preset") or FALLBACK_PRESET_PARAM
    kernel.cmd("new_project", {})
    return {
        "track_id": track_id,
        "plugin_id": plugin_id,
        "plugin_identifier": identifier,
        "bank_param": bank_param,
        "preset_param": preset_param,
        "row_count": len(rows),
    }


# ---------------------------------------------------------------------------
# kernel post assertions


def kernel_program_first_name(kernel: Kernel, plugin_id: str, artifacts: RunArtifacts, tag: str) -> str:
    reply = kernel.cmd("plugin_list_programs", {"plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
    (artifacts.run_dir / f"programs_{tag}.json").write_text(json.dumps(reply, ensure_ascii=False, indent=1), encoding="utf-8")
    programs = reply.get("programs")
    names = []
    if isinstance(programs, list):
        names = [str(row.get("name")) for row in programs if isinstance(row, dict)]
    if not names:
        for key in ("program_names", "names"):
            rows = reply.get(key)
            if isinstance(rows, list):
                names = [str(row) for row in rows]
                break
    return names[0] if names else ""


def kernel_state_inner_xml(kernel: Kernel, track_id: str, plugin_id: str, artifacts: RunArtifacts) -> tuple[str, str]:
    reply = kernel.cmd("get_plugin_state", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
    state_base64 = str(reply.get("state_base64") or "")
    require(state_base64 != "", "get_plugin_state returned empty state_base64")
    (artifacts.run_dir / "state_after_wiring.txt").write_text(state_base64, encoding="utf-8")
    layers = ref.state_layers(state_base64)
    return state_base64, layers["inner_xml"].decode("utf-8", errors="replace")


def kernel_param_value_texts(kernel: Kernel, track_id: str, plugin_id: str, artifacts: RunArtifacts) -> dict[str, dict[str, Any]]:
    reply = kernel.cmd("get_plugin_parameters", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
    rows = reply.get("parameters")
    rows = [row for row in rows if isinstance(row, dict)] if isinstance(rows, list) else []
    (artifacts.run_dir / "parameters_after_wiring.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf-8")
    return {str(row.get("param_id") or row.get("id") or ""): row for row in rows}


# ---------------------------------------------------------------------------
# RTLEVEL tap (kernel log; env VIT309_RTLEVEL=1; missing = environment failure)


def read_kernel_log_from_offset(kernel_log: Path, offset: int) -> str:
    """Read a kernel log from a BYTE offset, decoded as UTF-8.

    Offsets passed by the caller are byte counts (Path.stat().st_size). The kernel log
    contains multibyte Chinese: slicing a str by a byte offset silently misaligns, and the
    previous "offset > len(text) falls back to the whole file" branch re-counted lines
    written before the offset (real-stack run_20261204_183939 failed check 15 that way:
    271582 bytes vs 271546 characters). Therefore: read bytes, slice bytes, decode; an
    offset at/past the current EOF yields "" (never the whole file). If the log was
    rotated/truncated (offset > current size) the caller may record a warning.
    """
    try:
        data = kernel_log.read_bytes()
    except OSError:
        return ""
    if offset <= 0:
        return data.decode("utf-8", errors="replace")
    if offset >= len(data):
        return ""
    return data[offset:].decode("utf-8", errors="replace")


def wait_rtlevel(
    kernel_log: Path,
    offset: int,
    track_id: str,
    threshold_db: float,
    deadline_seconds: float,
) -> dict[str, Any]:
    deadline = time.time() + deadline_seconds
    while time.time() < deadline:
        appended = read_kernel_log_from_offset(kernel_log, offset)
        for match in RTLEVEL_RE.finditer(appended):
            matched_track, name, db_l, db_r = match.group(1), match.group(2), float(match.group(3)), float(match.group(4))
            if track_id and matched_track != track_id:
                continue
            if max(db_l, db_r) > threshold_db:
                return {
                    "verified": True,
                    "track": matched_track,
                    "name": name,
                    "db_l": db_l,
                    "db_r": db_r,
                    "threshold_db": threshold_db,
                }
        time.sleep(0.25)
    return {
        "verified": False,
        "hint": "no VIT309_RTLEVEL non-silent line for the audition track (kernel must run with VIT309_RTLEVEL=1; log-only tap)",
        "threshold_db": threshold_db,
    }


def count_rtlevel_lines(kernel_log: Path, offset: int) -> int:
    """Count RTLEVEL lines after a BYTE offset (offset past EOF = 0, no whole-file fallback)."""
    return len(RTLEVEL_RE.findall(read_kernel_log_from_offset(kernel_log, offset)))


# ---------------------------------------------------------------------------
# smoke session


def first_row_name(rows: list[dict[str, Any]]) -> str:
    row = first_row(rows)
    if row is None:
        return ""
    return str(row.get("name") or "")


def run(args) -> int:
    if ref is None or zmq is None:
        print("environment: pyzmq / scripts/plugin_state_smoke.py unavailable", file=sys.stderr)
        return 2
    run_dir = Path(args.run_dir)
    run_dir.mkdir(parents=True, exist_ok=True)
    artifacts = RunArtifacts(run_dir)
    plugin_path = Path(args.plugin).resolve()
    source_soundfont = Path(args.soundfont).resolve()
    kernel_log = Path(args.kernel_log).resolve() if args.kernel_log else None
    agent_base_url = args.agent_base_url.rstrip("/")
    summary: dict[str, Any] = {
        "schema_version": "plugin_state_wiring_smoke.v1",
        "card": CARD_ID,
        "started": utc_now(),
        "agent_base_url": agent_base_url,
        "kernel_url": args.kernel_url,
        "plugin": str(plugin_path),
        "plugin_sha256": sha256_file(plugin_path),
        "soundfont": str(source_soundfont),
        "soundfont_sha256": sha256_file(source_soundfont),
        "kernel_log": str(kernel_log) if kernel_log else "",
        "checks": [],
    }
    kernel = Kernel(artifacts, args.kernel_url, args.timeout_ms)
    try:
        # -- env preconditions (exit 2 by classification: setup runs before assertions)
        require(kernel_log is not None and kernel_log.exists(), f"kernel log not found ({kernel_log}); run requires VIT309_RTLEVEL=1 tap")
        summary["kernel_log_offset_start"] = kernel_log.stat().st_size
        kernel.connect()
        agent_health(agent_base_url, artifacts)
        artifacts.check("0. env: kernel ZMQ + agent HTTP reachable; kernel log present", True)

        # -- preflight (throwaway project): plugin identifier + bank/preset param ids
        preflight = preflight_plugin_parameters(kernel, str(plugin_path), artifacts)
        summary["preflight"] = preflight
        artifacts.check(
            "1. preflight: plugin instantiates + bank/preset params discovered",
            preflight["plugin_identifier"] != "" and preflight["bank_param"] != "" and preflight["preset_param"] != "",
            json.dumps(preflight, ensure_ascii=False),
        )

        # -- stage isolated lesson packages under the run dir (never repo samples)
        positive = stage_lesson_package(
            run_dir / "lesson",
            plugin_identifier=preflight["plugin_identifier"],
            source_soundfont=source_soundfont,
            bank_param=preflight["bank_param"],
            preset_param=preflight["preset_param"],
            card_id="smoke-613c-soundfont",
            node_ids=["n-sf", "n-sf-cache"],
            include_soundfont=True,
        )
        summary["lesson"] = {
            "plan_path": str(positive["plan_path"]),
            "soundfont_rel": positive["soundfont_rel"],
            "soundfont_path": str(positive["soundfont_path"]),
            "midi_rel": positive["midi_rel"],
        }

        # -- phase 1: positive leg through the agent HTTP face
        # RTLEVEL log offsets are byte offsets (Path.stat().st_size); the RTLEVEL readers
        # slice bytes, never str indices (device regression 613-C check 15).
        play_offset = kernel_log.stat().st_size
        status, receipt = agent_http(
            agent_base_url,
            "POST",
            AGENT_MATERIAL_PATH,
            artifacts,
            "material_n_sf",
            {"plan_path": str(positive["plan_path"]), "node_id": "n-sf"},
        )
        summary["positive_receipt"] = receipt
        artifacts.check("2. agent material audition returns 200/ok", status == 200 and receipt.get("ok") is True, json.dumps(receipt, ensure_ascii=False)[:800])
        artifacts.check("3. receipt soundfont_loaded=true", receipt.get("soundfont_loaded") is True, json.dumps(receipt, ensure_ascii=False)[:800])
        sample_name = str(receipt.get("program_name_sample") or "")
        artifacts.check(
            "4. receipt program_name_sample is a real timbre name (not Preset N)",
            sample_name != "" and not factory_preset_name(sample_name),
            f"program_name_sample={sample_name!r}",
        )
        expected_soundfont_path = str(positive["soundfont_path"].resolve())
        artifacts.check(
            "5. receipt soundfont_path resolves to lesson-package root candidate",
            str(receipt.get("soundfont_path") or "") == expected_soundfont_path,
            f"receipt={receipt.get('soundfont_path')!r} expected={expected_soundfont_path!r}",
        )
        track_id = str(receipt.get("track_id") or "")
        plugin_id = str(receipt.get("instrument_plugin_id") or "")
        require(track_id != "" and plugin_id != "", "receipt missing track_id/instrument_plugin_id")
        commands = receipt.get("commands") or []
        artifacts.check(
            "6. receipt commands show the wired state-patch flow",
            all(item in commands for item in ("get_plugin_state", "set_plugin_state", "plugin_list_programs", "set_plugin_param", "play")),
            str(commands),
        )

        # -- kernel-side independent assertions (not trusting the agent receipt alone)
        first_name = kernel_program_first_name(kernel, plugin_id, artifacts, "positive")
        artifacts.check(
            "7. kernel plugin_list_programs first item is a real timbre name",
            first_name != "" and not factory_preset_name(first_name),
            f"first={first_name!r}",
        )
        _, inner_xml = kernel_state_inner_xml(kernel, track_id, plugin_id, artifacts)
        path_seen = expected_soundfont_path in inner_xml or ref.xml_escape(expected_soundfont_path) in inner_xml
        artifacts.check("8. kernel plugin state readback carries the soundfont path", path_seen, f"inner_xml_has_soundFont={'soundFont' in inner_xml}")
        param_rows = kernel_param_value_texts(kernel, track_id, plugin_id, artifacts)
        bank_text = str((param_rows.get(preflight["bank_param"]) or {}).get("value_text") or "")
        preset_text = str((param_rows.get(preflight["preset_param"]) or {}).get("value_text") or "")
        artifacts.check(
            "9. set_plugin_param applied bank/program after load (kernel readback)",
            bank_text == str(BANK_VALUE) and preset_text == str(PRESET_VALUE),
            f"bank_value_text={bank_text!r} program_value_text={preset_text!r} (expect {BANK_VALUE}/{PRESET_VALUE})",
        )

        # -- audibility: RTLEVEL non-silent on the audition track (loop keeps it playing)
        rtlevel = wait_rtlevel(kernel_log, play_offset, track_id, args.rtlevel_threshold_db, args.rtlevel_wait_seconds)
        summary["rtlevel"] = rtlevel
        artifacts.check(
            "10. RTLEVEL non-silent on the audition track (kernel log tap)",
            bool(rtlevel.get("verified")),
            json.dumps(rtlevel, ensure_ascii=False)[:600],
        )

        # -- phase 2: patch cache (different node -> new plugin instance; get/patch cached)
        status2, receipt2 = agent_http(
            agent_base_url,
            "POST",
            AGENT_MATERIAL_PATH,
            artifacts,
            "material_n_sf_cache",
            {"plan_path": str(positive["plan_path"]), "node_id": "n-sf-cache"},
        )
        summary["cache_receipt"] = receipt2
        commands2 = receipt2.get("commands") or []
        artifacts.check(
            "11. second instance hits the state-patch cache (set only, no get/patch)",
            status2 == 200
            and receipt2.get("ok") is True
            and receipt2.get("soundfont_loaded") is True
            and receipt2.get("soundfont_cache_hit") is True
            and "get_plugin_state" not in commands2,
            json.dumps(receipt2, ensure_ascii=False)[:800],
        )
        stop_status, stop_receipt = agent_http(agent_base_url, "POST", AGENT_STOP_PATH, artifacts, "material_stop_1", {"plan_path": str(positive["plan_path"]), "node_id": "n-sf"})
        artifacts.check("12. stop endpoint ok", stop_status == 200 and stop_receipt.get("ok") is True, json.dumps(stop_receipt, ensure_ascii=False)[:400])

        # -- phase 3: negative control - missing soundfont must fail the instrument load
        negative = stage_lesson_package(
            run_dir / "lesson-missing",
            plugin_identifier=preflight["plugin_identifier"],
            source_soundfont=source_soundfont,
            bank_param=preflight["bank_param"],
            preset_param=preflight["preset_param"],
            card_id="smoke-613c-missing-soundfont",
            node_ids=["n-missing"],
            include_soundfont=False,
        )
        time.sleep(1.0)  # let the transport settle stopped before the silence window
        # Byte offset (stat().st_size); count_rtlevel_lines slices bytes and returns 0 at/past EOF.
        silence_offset = kernel_log.stat().st_size
        neg_status, neg_receipt = agent_http(
            agent_base_url,
            "POST",
            AGENT_MATERIAL_PATH,
            artifacts,
            "material_missing_soundfont",
            {"plan_path": str(negative["plan_path"]), "node_id": "n-missing"},
        )
        summary["negative_receipt"] = neg_receipt
        error_object = neg_receipt.get("error") if isinstance(neg_receipt.get("error"), dict) else {}
        neg_code = str(error_object.get("code") or "")
        neg_message = str(error_object.get("message") or "")
        artifacts.check(
            "13. missing soundfont fails the load (non-200, soundfont_not_found)",
            neg_status >= 400 and neg_receipt.get("ok") is False and neg_code == "soundfont_not_found",
            f"status={neg_status} body={json.dumps(neg_receipt, ensure_ascii=False)[:600]}",
        )
        expected_lesson_candidate = str((negative["lesson_dir"] / negative["soundfont_rel"]).resolve())
        artifacts.check(
            "14. failure names both candidate roots (lesson package + packaged resources)",
            expected_lesson_candidate.replace("\\", "/") in neg_message.replace("\\", "/") and "resources" in neg_message,
            neg_message[:600],
        )
        time.sleep(0.75)
        current_log_bytes = kernel_log.stat().st_size if kernel_log.exists() else 0
        if silence_offset > current_log_bytes:
            summary["kernel_log_warning"] = (
                f"negative-window byte offset {silence_offset} > current log size {current_log_bytes} "
                "(log rotated/truncated); RTLEVEL count treated as 0, no whole-file fallback"
            )
            print(f"[WARN] {summary['kernel_log_warning']}", flush=True)
        silence_lines = count_rtlevel_lines(kernel_log, silence_offset)
        summary["negative_rtlevel_lines"] = silence_lines
        artifacts.check(
            "15. negative control produced no playback (zero new RTLEVEL lines)",
            silence_lines == 0,
            f"lines={silence_lines} offset={silence_offset} log_bytes={current_log_bytes}",
        )

        # -- hygiene: final stop (idempotent)
        agent_http(agent_base_url, "POST", AGENT_STOP_PATH, artifacts, "material_stop_2", {"plan_path": str(positive["plan_path"]), "node_id": "n-sf"})
        artifacts.check("16. final stop issued (no transport left playing)", True)
    except RuntimeError as exc:
        summary["fatal"] = str(exc)[:1500]
        print(f"FAIL {exc}", flush=True)
        code = 2 if _is_environment_failure(str(exc)) else 1
        _finish_summary(summary, artifacts, code)
        return code
    finally:
        kernel.close()
    _finish_summary(summary, artifacts, 0)
    return 0


def _is_environment_failure(message: str) -> bool:
    keywords = ("unreachable", "not installed", "not found", "kernel did not answer", "health", "environment")
    lower = message.lower()
    return any(keyword in lower for keyword in keywords)


def _finish_summary(summary: dict[str, Any], artifacts: RunArtifacts, code: int) -> None:
    summary["finished"] = utc_now()
    summary["checks"] = artifacts.checks
    summary["passed"] = sum(1 for check in artifacts.checks if check["pass"])
    summary["failed"] = sum(1 for check in artifacts.checks if not check["pass"])
    summary["exit_code"] = code
    (artifacts.run_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(f"RESULT passed={summary['passed']} failed={summary['failed']} exit={code}", flush=True)


# ---------------------------------------------------------------------------
# zero-stack selftest (no kernel, no agent, no network)


def selftest(args) -> int:
    failures: list[str] = []

    def check(label: str, condition: bool, detail: str = "") -> None:
        print(f"[{'PASS' if condition else 'FAIL'}] selftest: {label}" + (f" - {detail}" if not condition else ""), flush=True)
        if not condition:
            failures.append(label)

    check("613-B driver module importable (codec/SMF/kernel helpers)", ref is not None)
    if ref is not None:
        reference = Path(args.reference_state)
        if not reference.is_file():
            print(f"usage: --reference-state not found: {reference}", file=sys.stderr)
            return 3
        text = reference.read_text(encoding="utf-8")
        state_attr = ref.extract_state_attr(text)
        check("state attr decoded->re-encoded identical", ref.juce_b64_encode(ref.juce_b64_decode(state_attr)) == state_attr)
        check("state attr repack identical", ref.repack_state_attr(state_attr) == state_attr)
        layers = ref.state_layers(state_attr)
        payload = layers["payload"]
        check("wrapper layout VstW/CcnK", payload[:4] == b"VstW" and payload[16:20] == b"CcnK")
        check("plugin XML root MYPLUGINSETTINGS", b"<MYPLUGINSETTINGS>" in layers["inner_xml"])
        check("plugin XML carries soundFont path", b"<soundFont path=" in layers["inner_xml"])

    # factory preset classifier (negative-control / load-verification口径)
    check("classifier: 'Preset 0' is factory", factory_preset_name("Preset 0"))
    check("classifier: 'Preset 127' is factory", factory_preset_name("Preset 127"))
    check("classifier: 'Grand Piano' is real", not factory_preset_name("Grand Piano"))
    check("classifier: 'preset 3' (lowercase) is not the factory form", not factory_preset_name("preset 3"))
    check("classifier: 'Preset' without number is not factory", not factory_preset_name("Preset"))
    check("classifier: empty is not factory", not factory_preset_name(""))

    # plan builder + isolated lesson staging (zero kernel)
    tmp = Path(args.selftest_dir or (Path(args.run_dir or Path.cwd()) / "selftest"))
    tmp.mkdir(parents=True, exist_ok=True)
    staging = stage_lesson_package(
        tmp / "lesson",
        plugin_identifier="VST3-juicysfplugin-8ae6639a-a9d34973",
        source_soundfont=Path(args.reference_state),
        bank_param=FALLBACK_BANK_PARAM,
        preset_param=FALLBACK_PRESET_PARAM,
        card_id="selftest-613c",
        node_ids=["n-sf"],
        include_soundfont=False,
    )
    plan = staging["plan"]
    check(
        "plan: soundfont is package-relative (no absolute path)",
        plan["instruments"][0]["soundfont"] == "soundfonts/GeneralUser-GS.sf2"
        and not Path(plan["instruments"][0]["soundfont"]).is_absolute(),
    )
    check("plan: bank/preset params carried as kernel param ids", set(plan["instruments"][0]["params"].keys()) == {FALLBACK_BANK_PARAM, FALLBACK_PRESET_PARAM})
    check("plan: produces_audio_asset is false", plan["produces_audio_asset"] is False)
    check("plan: asset sha256 recorded (64 hex)", re.fullmatch(r"[0-9a-f]{64}", plan["assets"][0]["sha256"]) is not None)
    check("plan: JSON serializes/round-trips", json.loads(json.dumps(plan))["card_id"] == "selftest-613c")
    check("staged MIDI is a parseable SMF header", staging["midi_end_tick"] > 0 and (staging["lesson_dir"] / staging["midi_rel"]).read_bytes()[:4] == b"MThd")

    # RTLEVEL parser口径（kernel log line shape）
    sample = 'VIT309_RTLEVEL track=2001 name="smoke613c-scale" db_l=-12.5 db_r=-13.0'
    match = RTLEVEL_RE.search(sample)
    check(
        "RTLEVEL parser: track/db parsed",
        match is not None and match.group(1) == "2001" and float(match.group(3)) == -12.5,
    )
    check("RTLEVEL parser: non-silent threshold decision", match is not None and max(float(match.group(3)), float(match.group(4))) > RTLEVEL_DEFAULT_THRESHOLD_DB)
    check(
        "RTLEVEL parser: silent line rejected by threshold",
        RTLEVEL_RE.search("VIT309_RTLEVEL track=1 name=\"x\" db_l=-90.0 db_r=-91.0") is not None
        and max(-90.0, -91.0) <= RTLEVEL_DEFAULT_THRESHOLD_DB,
    )

    # 装置回归（613-C 真栈首跑 run_20261204_183939 check 15）：RTLEVEL 偏移是字节数
    # （Path.stat().st_size），日志含多字节中文时不能按字符切，更不得在 offset > 字符数
    # 时回退整文件（旧实现在 EOF 处把正例那条 RTLEVEL 行重算进负对照窗口）。
    rtlevel_dir = tmp / "rtlevel-byte-offset"
    rtlevel_dir.mkdir(parents=True, exist_ok=True)
    rtlevel_log = rtlevel_dir / "kernel.log"
    prefix = "内核日志·哆来咪·音色库接线（多字节中文前缀）" * 40
    before_line = 'VIT309_RTLEVEL track=1007 name="正例" db_l=-12.5 db_r=-13.0\n'
    rtlevel_log.write_text(prefix + before_line, encoding="utf-8")
    byte_offset = rtlevel_log.stat().st_size
    check(
        "device regression: fixture byte offset > character count (multibyte)",
        byte_offset > len(prefix + before_line),
        f"bytes={byte_offset} chars={len(prefix + before_line)}",
    )
    check(
        "device regression: byte offset at EOF counts 0 (no whole-file fallback; old bug counted the pre-offset line)",
        count_rtlevel_lines(rtlevel_log, byte_offset) == 0,
    )
    check(
        "device regression: wait_rtlevel ignores the pre-offset RTLEVEL line",
        not wait_rtlevel(rtlevel_log, byte_offset, "1007", RTLEVEL_DEFAULT_THRESHOLD_DB, 0.15).get("verified"),
    )
    after_line = 'VIT309_RTLEVEL track=1008 name="负对照窗口后的新行" db_l=-30.0 db_r=-31.0\n'
    rtlevel_log.write_bytes(rtlevel_log.read_bytes() + after_line.encode("utf-8"))
    check("device regression: only the post-offset RTLEVEL line counted", count_rtlevel_lines(rtlevel_log, byte_offset) == 1)
    matched = wait_rtlevel(rtlevel_log, byte_offset, "1008", RTLEVEL_DEFAULT_THRESHOLD_DB, 1.0)
    check(
        "device regression: wait_rtlevel finds the post-offset line via byte slice",
        bool(matched.get("verified")) and matched.get("track") == "1008",
        json.dumps(matched, ensure_ascii=False),
    )
    check(
        "device regression: offset past EOF returns 0 (rotated/truncated log, no fallback)",
        count_rtlevel_lines(rtlevel_log, rtlevel_log.stat().st_size + 64) == 0,
    )

    print(f"SELFTEST {'PASS' if not failures else 'FAIL'} failures={len(failures)}", flush=True)
    return 0 if not failures else 1


def main() -> int:
    parser = argparse.ArgumentParser(description=f"{CARD_ID}: design-source soundfont -> agent wiring real-stack smoke (zero LLM)")
    parser.add_argument("--agent-base-url", default="http://127.0.0.1:7878")
    parser.add_argument("--kernel-url", default="tcp://127.0.0.1:5555")
    parser.add_argument("--run-dir", default="")
    parser.add_argument("--plugin", default="", help="path to juicysfplugin.vst3")
    parser.add_argument("--soundfont", default="", help="path to the .sf2 to stage into the temp lesson package")
    parser.add_argument("--kernel-log", default="", help="kernel log file (VIT309_RTLEVEL=1 tap)")
    parser.add_argument("--timeout-ms", type=int, default=60_000)
    parser.add_argument("--rtlevel-threshold-db", type=float, default=RTLEVEL_DEFAULT_THRESHOLD_DB)
    parser.add_argument("--rtlevel-wait-seconds", type=float, default=RTLEVEL_DEFAULT_WAIT_S)
    parser.add_argument("--selftest", action="store_true", help="zero-stack codec/plan/RTLEVEL self-check (no kernel)")
    parser.add_argument("--selftest-dir", default="", help="artifact dir for the --selftest run (default: <run-dir>/selftest)")
    parser.add_argument(
        "--reference-state",
        default=str(Path(__file__).resolve().parents[1] / "coord" / "runs" / "613-INSTRUMENT-PLUGIN-SELECTION-1" / "lead-renders" / "probe_full.crafted.doremi.xml"),
        help="kernel-written project XML whose plugin state attribute the selftest decodes/repacks",
    )
    args = parser.parse_args()

    if args.selftest:
        return selftest(args)

    missing = [name for name in ("run_dir", "plugin", "soundfont") if not getattr(args, name)]
    if missing:
        print(f"usage: smoke mode requires --run-dir/--plugin/--soundfont (missing: {', '.join(missing)})", file=sys.stderr)
        return 3
    for label, raw in (("plugin", args.plugin), ("soundfont", args.soundfont)):
        if not Path(raw).is_file():
            print(f"usage: --{label} not found: {raw}", file=sys.stderr)
            return 3
    return run(args)


if __name__ == "__main__":
    sys.exit(main())
