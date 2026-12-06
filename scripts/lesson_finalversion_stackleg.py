#!/usr/bin/env python3
"""LESSON-FINALVERSION-1 (527) real-stack assertion body (zero-LLM).

Lifecycle owner: scripts/run_lesson_finalversion_stackleg.ps1 (kernel+agent
berth, no Godot — D5 ruling). This driver asserts the frozen contract
coord/runs/LESSON-FINALVERSION-1/CONTRACT.md §10 (A1–A6) over the REAL stack:

  fixture A  new_project -> save_as -> 2/4 meter table + tempo 90 -> the four
             lesson tracks (add+rename+mute, all muted) -> 答题三 imports a
             16-beat fixture SMF (8 bars x 2/4) -> readback -> save.
  session    session.json seeded directly into the project's .vit_agent store
             (s19 active+versions; device fixture injection — disclosed in the
             report; roster drift is caught via restore_report drop counts).
  A1         both wavs exist, sha256 differ, NON-SILENT (peak>500/RMS>20,
             513 thresholds), duration ≈ 16 beats @ tempo ±10% (fixture
             project: edit length == melody span).
  A2         versions/status ready=true, both assets ready, fingerprint stable
             across two GETs, audio_file_path matches files on disk.
  A3         second prepare reused=true with ZERO kernel mutation (track count
             and mute ledger identical before/after, read via kernel face).
  A4         E8 preference -> record persisted (E13 state read-back), receipt
             ok; E8 carries zero judgment routing (ComparePair 红线②).
  A5         failure-injection leg (fixture B, empty answer track):
             versions_source_empty honest (HTTP 422), status last_error +
             ready=false; preference still records server-side (engine has no
             audibility gate — T10 呈现侧职责边界, asserted AS DESIGNED, not
             treated as UI behaviour).
  A6         teardown proof: after both fixtures the kernel track ledger is
             back to the fixture shape (4 lesson tracks, all muted, render
             tracks gone); recents/ports proofs live in the ps1 teardown.

Usage:
  python -I lesson_finalversion_stackleg.py --kernel-zmq tcp://127.0.0.1:5555 \
      --agent-http http://127.0.0.1:7878 --repo-root <repo> \
      --artifacts-dir <run_stamp_dir> [--skip-failure-leg]

Exit codes: 0 all green; 2 environment interruption; 4 defect (fail-honest,
no assertion weakening).
"""

from __future__ import annotations

import argparse
import json
import math
import struct
import sys
import time
import urllib.error
import urllib.request
import uuid as uuid_module
from pathlib import Path

EXIT_ALL_GREEN = 0
EXIT_ENV = 2
EXIT_DEFECT = 4

READBACK_TOLERANCE = 1e-3
NON_SILENCE_PEAK = 500.0
NON_SILENCE_RMS = 20.0
PREPARE_TIMEOUT_S = 300.0
TEMPERO_BPM = 90.0
SOURCE_BEATS = 16  # s18: 2/4 x 8 bars

UUID_A = "lesson-finalver-stackleg"
UUID_B = "lesson-finalver-empty"

# DefaultCourse roster (agent/internal/lessonrun/course.go; drift is caught by
# the restore_report drop-count assertion after seeding).
ROSTER = [
    ("s0_opening", "opening"), ("s1", "knowledge"), ("s2", "knowledge"), ("s3", "knowledge"),
    ("s4", "knowledge"), ("s5", "knowledge"), ("s6", "knowledge"), ("s7", "knowledge"),
    ("s8", "knowledge"), ("s9", "knowledge"), ("s10", "knowledge"), ("s11", "knowledge"),
    ("s12_listen", "listen_only"),
    ("s13_form_free_curve", "practice1_form"), ("s14_form_flat_line", "practice1_form"),
    ("s15_form_gentle_motion", "practice1_form"), ("s16_form_undulating", "practice1_form"),
    ("s17_technique", "practice2_technique"), ("s18_reference", "practice3_reference"),
    ("s19_versions", "final_versions"), ("s20_closing", "closing"),
]


class EnvInterrupt(Exception):
    """Ports/kernel/agent/transport/recents class (ps1 maps to exit 2)."""


class Defect(Exception):
    """Pipeline/candidate defect on a healthy stack (ps1 maps to exit 1)."""


def sha256_of(path: Path) -> str:
    import hashlib

    return hashlib.sha256(path.read_bytes()).hexdigest()


# ---------------------------------------------------------------------------
# kernel ZMQ face

def zmq_command(url: str, payload: dict, timeout_ms: int = 60000) -> dict:
    import zmq

    ctx = getattr(zmq_command, "_ctx", None)
    if ctx is None:
        ctx = zmq.Context.instance()
        zmq_command._ctx = ctx
    sock = ctx.socket(zmq.REQ)
    sock.setsockopt(zmq.RCVTIMEO, timeout_ms)
    sock.setsockopt(zmq.SNDTIMEO, timeout_ms)
    sock.setsockopt(zmq.LINGER, 0)
    try:
        sock.connect(url)
        sock.send_json(dict(payload, command_timeout_ms=timeout_ms))
        return sock.recv_json()
    finally:
        sock.close()


def require_ok(reply: dict, phase: str) -> dict:
    if str(reply.get("status", "")).lower() not in {"ok", "success"}:
        raise EnvInterrupt("%s failed: %s" % (phase, json.dumps(reply, ensure_ascii=False)[:300]))
    return reply


def rows_of(value) -> list[dict]:
    rows = value if isinstance(value, list) else []
    return [r for r in rows if isinstance(r, dict)]


# ---------------------------------------------------------------------------
# HTTP face (agent)

def http_json(base: str, method: str, path: str, body: dict | None = None, timeout_s: float = PREPARE_TIMEOUT_S):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(
        base.rstrip("/") + path, data=data, method=method,
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout_s) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        payload = exc.read().decode()
        try:
            return exc.code, json.loads(payload)
        except json.JSONDecodeError:
            raise Defect("%s %s non-JSON error body: %s" % (method, path, payload[:200]))


# ---------------------------------------------------------------------------
# fixture SMF (format 0, PPQ 480, pure note events — mirrors lessonrender.buildSMF)

PPQ = 480
VELOCITY = 100


def build_smf(notes: list[tuple[float, float, int]]) -> bytes:
    events: list[tuple[int, int, bytes]] = []
    for start, dur, pitch in notes:
        on = int(start * PPQ + 0.5)
        off = int((start + dur) * PPQ + 0.5)
        events.append((off, 0, bytes([0x80, pitch, 0x40])))
        events.append((on, 1, bytes([0x90, pitch, VELOCITY])))
    events.sort(key=lambda e: (e[0], e[1]))

    def varint(v: int) -> bytes:
        out = bytearray()
        first = True
        chunk = 0
        # big-endian 7-bit groups with continuation bits
        groups = []
        groups.append(v & 0x7F)
        v >>= 7
        while v:
            groups.append(v & 0x7F)
            v >>= 7
        groups.reverse()
        out = bytearray()
        for i, g in enumerate(groups):
            out.append(g | (0x80 if i < len(groups) - 1 else 0))
        del chunk, first
        return bytes(out)

    track = bytearray()
    last = 0
    for tick, _order, payload in events:
        track += varint(tick - last)
        track += payload
        last = tick
    track += b"\x00\xff\x2f\x00"
    header = b"MThd" + struct.pack(">IHHH", 6, 0, 1, PPQ)
    return header + b"MTrk" + struct.pack(">I", len(track)) + bytes(track)


def fixture_notes() -> list[tuple[float, float, int]]:
    """8 bars of 2/4: quarter notes on every beat (16 notes, contour C-D-E-F)."""
    pitches = [60, 62, 64, 65, 64, 62, 60, 67, 69, 67, 65, 64, 62, 60, 62, 60]
    return [(float(i), 0.95, pitches[i % len(pitches)]) for i in range(SOURCE_BEATS)]


# ---------------------------------------------------------------------------
# session fixture

def seed_session(projects_dir: Path, project_name: str, project_uuid: str) -> Path:
    session_path = projects_dir / ".vit_agent" / project_uuid / "lesson" / "session.json"
    session_path.parent.mkdir(parents=True, exist_ok=True)
    steps = []
    for step_id, kind in ROSTER:
        step = {"step_id": step_id, "kind": kind, "state": "done", "attempt": 0, "result": "passed"}
        if step_id == "s19_versions":
            step = {"step_id": step_id, "kind": kind, "state": "active", "attempt": 0, "result": "", "phase": "versions"}
        if step_id == "s20_closing":
            step = {"step_id": step_id, "kind": kind, "state": "pending", "attempt": 0, "result": ""}
        steps.append(step)
    doc = {
        "schema_version": "vit.lessonrun_state.v0",
        "lesson_id": "music-creation-unit2",
        "project_uuid": project_uuid,
        "conversation_id": "",
        "steps": steps,
        "records": [
            {"step_id": "s19_versions", "kind": "final_versions", "title": "成曲两版比较（听、比、选偏好）",
             "cycle_attempt": 0, "submission_count": 0, "redo_count": 0}
        ],
        "events": [],
    }
    session_path.write_text(json.dumps(doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return session_path


# ---------------------------------------------------------------------------
# wav stats (16-bit PCM; 513 thresholds)

def wav_stats(path: Path) -> dict:
    data = path.read_bytes()
    if len(data) < 44 or data[0:4] != b"RIFF" or data[8:12] != b"WAVE":
        raise Defect("wav: not a RIFF/WAVE file: %s" % path)
    pos = 12
    fmt = None
    data_off = -1
    data_len = 0
    while pos + 8 <= len(data):
        cid = data[pos:pos + 4]
        size = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        if cid == b"fmt ":
            fmt = struct.unpack("<HHIIHH", data[pos + 8:pos + 24])
        elif cid == b"data":
            data_off, data_len = pos + 8, min(size, len(data) - pos - 8)
        pos += 8 + size + (size % 2)
    if not fmt or data_off < 0:
        raise Defect("wav: missing fmt/data: %s" % path)
    audio_format, channels, rate, _byte_rate, _align, bits = fmt
    if audio_format != 1 or bits != 16:
        raise Defect("wav: unsupported format %d bits %d: %s" % (audio_format, bits, path))
    frame = channels * 2
    count = data_len // frame
    peak = 0
    sq = 0.0
    for i in range(count):
        base = data_off + i * frame
        for c in range(channels):
            sample = struct.unpack_from("<h", data, base + c * 2)[0]
            a = abs(sample)
            if a > peak:
                peak = a
            sq += float(sample) * float(sample)
    rms = math.sqrt(sq / max(1, count * channels))
    return {
        "peak_abs": peak,
        "rms_abs": rms,
        "duration_seconds": count / float(rate),
        "non_silent": peak > NON_SILENCE_PEAK and rms > NON_SILENCE_RMS,
    }


# ---------------------------------------------------------------------------
# fixture build (kernel face)

def build_fixture(url: str, artifacts: Path, project_name: str, project_uuid: str, with_melody: bool) -> dict:
    projects_dir = artifacts / "projects"
    projects_dir.mkdir(parents=True, exist_ok=True)
    project_path = (projects_dir / ("%s.vit" % project_name)).resolve()
    require_ok(zmq_command(url, {"cmd": "new_project"}), "new_project")
    require_ok(zmq_command(url, {"cmd": "save_as_project", "file_path": str(project_path)}), "save_as_project")
    require_ok(zmq_command(url, {"cmd": "set_time_signature_table", "entries": [
        {"start_bar": 1, "numerator": 2, "denominator": 4}
    ]}), "set_time_signature_table")
    require_ok(zmq_command(url, {"cmd": "set_tempo", "bpm": TEMPERO_BPM}), "set_tempo")
    track_ids = {}
    for name in ("答题一", "答题二", "答题三", "鼓"):
        reply = require_ok(zmq_command(url, {"cmd": "add_track"}), "add_track")
        track_id = str(reply.get("track_id") or "")
        if not track_id:
            raise Defect("add_track returned no track_id")
        require_ok(zmq_command(url, {"cmd": "rename_track", "track_id": track_id, "name": name}), "rename_track")
        require_ok(zmq_command(url, {"cmd": "set_mute", "track_id": track_id, "mute": True}), "set_mute")
        track_ids[name] = track_id
    result = {"project_path": str(project_path), "tracks": track_ids, "track_count": len(track_ids),
              "mutes": {n: True for n in track_ids}}
    if with_melody:
        smf = build_smf(fixture_notes())
        smf_path = artifacts / ("fixture_src_%s.mid" % project_uuid)
        smf_path.write_bytes(smf)
        reply = require_ok(zmq_command(url, {
            "cmd": "import_midi_to_track", "track_id": track_ids["答题三"],
            "file_path": str(smf_path), "start_time_beats": 0.0,
        }), "import_midi_to_track")
        clip_id = str(reply.get("clip_id") or reply.get("new_clip_id") or "")
        if not clip_id:
            raise Defect("import returned no clip_id")
        notes = require_ok(zmq_command(url, {
            "cmd": "get_midi_clip_notes", "track_id": track_ids["答题三"], "clip_id": clip_id,
        }), "get_midi_clip_notes")
        got = rows_of(notes.get("notes"))
        if len(got) != SOURCE_BEATS:
            raise Defect("fixture import fidelity: %d notes != %d" % (len(got), SOURCE_BEATS))
        result["clip_id"] = clip_id
        result["note_count"] = len(got)
    require_ok(zmq_command(url, {"cmd": "save_project"}), "save_project")
    return result


def kernel_track_ledger(url: str) -> list[dict]:
    reply = require_ok(zmq_command(url, {"cmd": "get_project_state"}), "get_project_state")
    state = reply.get("state") if isinstance(reply.get("state"), dict) else reply
    out = []
    for row in rows_of(state.get("tracks")):
        out.append({
            "id": str(row.get("track_id") or row.get("id") or ""),
            "name": str(row.get("track_name") or row.get("name") or ""),
            "muted": bool(row.get("mute", row.get("muted", False))),
        })
    return out


# ---------------------------------------------------------------------------
# assertions

def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555")
    parser.add_argument("--agent-http", default="http://127.0.0.1:7878")
    parser.add_argument("--repo-root", required=True)
    parser.add_argument("--artifacts-dir", required=True)
    parser.add_argument("--skip-failure-leg", action="store_true")
    args = parser.parse_args()

    artifacts = Path(args.artifacts_dir).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    run_id = "lesson_finalver_%s" % uuid_module.uuid4().hex[:8]
    print("[finalver527] run=%s kernel=%s agent=%s" % (run_id, args.kernel_zmq, args.agent_http), flush=True)

    report: dict = {"schema_version": "lesson_finalversion_stackleg.v1", "run_id": run_id, "assertions": []}

    def record(name: str, ok: bool, detail: str = "") -> None:
        report["assertions"].append({"name": name, "ok": ok, "detail": detail})
        print("[finalver527] %s: %s%s" % (name, "PASS" if ok else "FAIL", (" — " + detail) if detail else ""), flush=True)
        if not ok:
            raise Defect("assertion %s failed: %s" % (name, detail))

    try:
        # ---- fixture A + session seed ----
        fixture = build_fixture(args.kernel_zmq, artifacts, "lesson_finalver", UUID_A, with_melody=True)
        session_path = seed_session(artifacts / "projects", "lesson_finalver", UUID_A)
        ledger_before = kernel_track_ledger(args.kernel_zmq)
        report["fixture_a"] = {k: v for k, v in fixture.items() if k != "tracks"}
        report["ledger_before"] = ledger_before
        print("[finalver527] fixture A ready: %s (%d tracks)" % (fixture["project_path"], len(ledger_before)), flush=True)

        # ---- restore sanity: session roster must be accepted by the engine ----
        status, state = http_json(args.agent_http, "GET",
                                  "/agent/lesson/state?project_path=%s&project_uuid=%s" % (fixture["project_path"], UUID_A))
        if status != 200 or not state.get("ok"):
            raise EnvInterrupt("lesson/state read failed: %s %s" % (status, state))
        rr = state.get("restore_report") or {}
        if (rr.get("dropped_unknown_steps") or 0) + (rr.get("dropped_unknown_states") or 0) > 0:
            raise Defect("roster drift: engine dropped seeded steps %s" % json.dumps(rr))
        record("A0_session_restore", True, "dropped=0 kept_events=%s" % rr.get("kept_unknown_events"))

        # ---- A13 空视图 ----
        status, empty = http_json(args.agent_http, "GET",
                                  "/agent/lesson/versions/status?project_path=%s&project_uuid=%s" % (fixture["project_path"], UUID_A))
        if status != 200 or empty.get("exists") is not False or empty.get("ready") is not False:
            record("A13_empty_view", False, json.dumps(empty, ensure_ascii=False)[:200])
        record("A13_empty_view", True, "exists=false before any prepare")

        # ---- prepare（A1 渲染 + 双版判定）----
        body = {"project_path": fixture["project_path"], "project_uuid": UUID_A}
        status, prepared = http_json(args.agent_http, "POST", "/agent/lesson/versions/prepare", body)
        if status != 200 or not prepared.get("ok") or prepared.get("reused") is True:
            raise Defect("prepare failed: %s %s" % (status, json.dumps(prepared, ensure_ascii=False)[:400]))
        pair = prepared.get("versions") or {}
        wav_a, wav_b = Path(pair["version_a"]["audio_file_path"]), Path(pair["version_b"]["audio_file_path"])
        if not wav_a.is_file() or not wav_b.is_file():
            raise Defect("render products missing on disk: %s / %s" % (wav_a, wav_b))
        sha_a, sha_b = sha256_of(wav_a), sha256_of(wav_b)
        stats_a, stats_b = wav_stats(wav_a), wav_stats(wav_b)
        ok_a1 = (
            pair["version_a"]["state"] == "ready" and pair["version_b"]["state"] == "ready"
            and sha_a != sha_b
            and stats_a["non_silent"] and stats_b["non_silent"]
        )
        expected = SOURCE_BEATS * 60.0 / TEMPERO_BPM
        dur_ok = abs(stats_a["duration_seconds"] - expected) <= expected * 0.10
        record("A1_dual_render", ok_a1 and dur_ok,
               "a(peak=%.0f rms=%.1f dur=%.2fs) b(peak=%.0f rms=%.1f dur=%.2fs) expected≈%.2fs sha_distinct=%s"
               % (stats_a["peak_abs"], stats_a["rms_abs"], stats_a["duration_seconds"],
                  stats_b["peak_abs"], stats_b["rms_abs"], stats_b["duration_seconds"], expected, sha_a != sha_b))
        report["wav_a"], report["wav_b"] = str(wav_a), str(wav_b)

        # ---- A2 status 就绪面 + 指纹稳定 ----
        s1 = http_json(args.agent_http, "GET",
                       "/agent/lesson/versions/status?project_path=%s&project_uuid=%s" % (fixture["project_path"], UUID_A))[1]
        s2 = http_json(args.agent_http, "GET",
                       "/agent/lesson/versions/status?project_path=%s&project_uuid=%s" % (fixture["project_path"], UUID_A))[1]
        ok_a2 = (
            s1.get("ready") is True and s2.get("ready") is True
            and s1.get("fingerprint") == s2.get("fingerprint") == prepared.get("fingerprint")
            and (s1.get("versions") or {}).get("version_a", {}).get("state") == "ready"
            and s1.get("source_fresh") is True
            and Path(s1["versions"]["version_a"]["audio_file_path"]).is_file()
        )
        record("A2_status_ready_stable", ok_a2, "fp=%s ready=%s" % (s1.get("fingerprint"), s1.get("ready")))

        # ---- A3 幂等复用 + mute 账亲证 ----
        status, reuse = http_json(args.agent_http, "POST", "/agent/lesson/versions/prepare", body)
        ledger_after_reuse = kernel_track_ledger(args.kernel_zmq)
        ok_a3 = (
            status == 200 and reuse.get("reused") is True
            and len(ledger_after_reuse) == len(ledger_before)
            and [t["muted"] for t in ledger_after_reuse] == [t["muted"] for t in ledger_before]
        )
        record("A3_reuse_zero_mutation", ok_a3,
               "reused=%s tracks %d->%d" % (reuse.get("reused"), len(ledger_before), len(ledger_after_reuse)))

        # ---- A4 偏好落记录（E8）----
        status, pref = http_json(args.agent_http, "POST", "/agent/lesson/preference",
                                 dict(body, preferred="version_a"))
        ok_e8 = status == 200 and pref.get("ok") is True
        _, state = http_json(args.agent_http, "GET",
                             "/agent/lesson/state?project_path=%s&project_uuid=%s" % (fixture["project_path"], UUID_A))
        pref_recorded = None
        for row in (state.get("state") or {}).get("records") or []:
            if row.get("step_id") == "s19_versions":
                pref_recorded = row.get("preference")
        record("A4_preference_record", ok_e8 and pref_recorded == "version_a",
               "receipt_ok=%s state.preference=%s (E8 零 judgment 路由面)" % (ok_e8, pref_recorded))

        # ---- A5 失败注入腿（fixture B：空答题轨）----
        if not args.skip_failure_leg:
            fixture_b = build_fixture(args.kernel_zmq, artifacts, "lesson_finalver_empty", UUID_B, with_melody=False)
            seed_session(artifacts / "projects", "lesson_finalver_empty", UUID_B)
            # A6 对账基线（run4 装置断言修正：原「len==4 全 muted」漏了模板轨——
            # 每个新建工程自带 Arranger/Chord/Marker/Tempo/Master 五条模板轨且
            # 缺省不静音；正确语义=终态逐轨等于 fixture B 写前账）。
            ledger_b_before = kernel_track_ledger(args.kernel_zmq)
            body_b = {"project_path": fixture_b["project_path"], "project_uuid": UUID_B}
            status, failure = http_json(args.agent_http, "POST", "/agent/lesson/versions/prepare", body_b)
            if status != 422:
                raise Defect("empty-source prepare must be 422, got %s: %s" % (status, json.dumps(failure, ensure_ascii=False)[:300]))
            code = ((failure.get("error") or {}).get("code")) or ""
            status_s, st_b = http_json(args.agent_http, "GET",
                                       "/agent/lesson/versions/status?project_path=%s&project_uuid=%s" % (fixture_b["project_path"], UUID_B))
            # E8 服务端无可听性门（T10 呈现侧职责——按设计断言，非 UI 行为）。
            status_p, pref_b = http_json(args.agent_http, "POST", "/agent/lesson/preference",
                                         dict(body_b, preferred="version_b"))
            ok_a5 = code == "versions_source_empty" and status_s == 200 and st_b.get("ready") is False \
                and (st_b.get("last_error") or {}).get("code") == "versions_source_empty" \
                and status_p == 200 and pref_b.get("ok") is True
            record("A5_failure_honest", ok_a5,
                   "prepare=%d(%s) status.ready=%s last_error=%s preference_ok=%s"
                   % (status, code, st_b.get("ready"), (st_b.get("last_error") or {}).get("code"), pref_b.get("ok")))
            report["fixture_b"] = {"project_path": fixture_b["project_path"]}
        else:
            record("A5_failure_honest", True, "skipped by --skip-failure-leg")

        # ---- A6 teardown 账（fixture B 视角的轨面还原；run4 修正=对写前账逐轨比对）----
        ledger_final = kernel_track_ledger(args.kernel_zmq)
        names = sorted(t["name"] for t in ledger_final)
        render_tracks_gone = all(not n.startswith("成曲渲染") for n in names)
        baseline = ledger_b_before if not args.skip_failure_leg else ledger_before
        same_as_before = (
            len(ledger_final) == len(baseline)
            and sorted((t["name"], t["muted"]) for t in ledger_final)
            == sorted((t["name"], t["muted"]) for t in baseline)
        )
        lesson_muted = all(t["muted"] for t in ledger_final if t["name"] in ("答题一", "答题二", "答题三", "鼓"))
        ok_a6 = render_tracks_gone and same_as_before and lesson_muted
        record("A6_teardown_ledger", ok_a6,
               "tracks=%s render_tracks_gone=%s same_as_before=%s lesson_muted=%s"
               % (names, render_tracks_gone, same_as_before, lesson_muted))

        report["outcome"] = "finished"
        (artifacts / "lesson_finalversion_report.json").write_text(
            json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print("[finalver527] RESULT ALL GREEN", flush=True)
        return EXIT_ALL_GREEN
    except Defect as defect:
        report["outcome"] = "defect"
        report["detail"] = str(defect)
        (artifacts / "lesson_finalversion_report.json").write_text(
            json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print("[finalver527] DEFECT: %s" % defect, flush=True)
        return EXIT_DEFECT
    except Exception as exc:  # noqa: BLE001 — env class umbrella (AGENTS §8)
        report["outcome"] = "environment_interrupt"
        report["detail"] = "%s: %s" % (type(exc).__name__, exc)
        (artifacts / "lesson_finalversion_report.json").write_text(
            json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print("[finalver527] ENVIRONMENT: %s: %s" % (type(exc).__name__, exc), flush=True)
        return EXIT_ENV


if __name__ == "__main__":
    sys.exit(main())
