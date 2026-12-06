"""YUE-SCORE-TRANSFER-LEGC-SMOKE-1 driver (card 454; 440 leg C assertion face).

Real-stack leg C of YUE-INSTRUMENTAL-SCORE-TRANSFER-1 (card 440): ONE
instrumental generation through the two-stage score-transfer route
(pass1 generation -> Go Vocal->Ins score transfer -> pass2 fixed-abc
re-render) on the real VitApp stack, asserting the two-stage RECEIPT faces.
The driver pattern is the 372 wire smoke (scripts/yue_wire_smoke.py, copied
not modified); the assertion face is the card-454 W0-W6 list below, carried
by legs T0-T6 (failure classes legT0..legT6 per the card's legT naming).

Legs (deterministic /agent/invoke + kernel ZMQ faces, zero LLM by
construction — no chat goal is ever created; the agent log is archived for
the stayed-zero audit):

  T0 (card W0) registration + engine-down precondition
     gen.providers lists yue-local; 8087 refuses connections so the
     supervisor bring-up in T2 is real (same C7 precondition as 372).
  T1 (card W1) student fixture (kernel ZMQ truth)
     new_project -> save_as(run dir) -> add_track -> insert_midi_clip ->
     add_midi_notes (16 melody notes, 4/4) -> get_midi_clip_notes readback.
  T2 (card W2) ONE instrumental generation, non-blocking
     gen.jobs.start with instrumental=True (ONE request = the two-stage
     route, two engine jobs internally; 1 generation per card budget),
     returns immediately (non-blocking RTT), reaches done; the agent's
     engine supervisor brought the engine up mid-run (C7 bring-up face).
  T3 (card W3) two-stage receipt
     the job record carries two_stage: mode=score_transfer_two_stage,
     final_version_source=pass2, two DISTINCT pass job ids, the vocal/ins
     conservation table CLOSED (exact structural identities below), and the
     pass1 artifacts left on disk (abc/replay evidence).
  T4 (card W4) transferred score
     the pass2 request abc (echoed in the final job's replay sidecar, the
     372-established engine echo face) IS the transferred score: zero
     sounding Vocal notes, Ins note count == receipt output_ins_notes.
  T5 (card W5) deliverable
     final WAV (pass2) is a valid RIFF artifact in the run face; render
     duration within the 381-C8 ratio window [0.6, 1.5] of the requested
     duration. The LISTENING/ user-ear copy is made by the ps1 driver.
  T6 (card W6) S6 disclosure face
     the job's conditioning_actions + two_stage receipt actions contain the
     pinned disclosure markers: "two-stage", "double generation cost",
     "structural" (grep face only — 440 leg B unit tests own the wording).

Conservation identities (computed from the receipt JSON alone; exact per
genapi.YueInstrumentalizeTransfer, yue_transfer.go — no gold-sample
overfit):
  unaltered_ins_notes + len(affected_ins_notes) == original_ins_notes
  output_ins_notes == vocal_notes_before + unaltered_ins_notes
                      + sum(len(retained_segments) over affected_ins_notes)
  vocal_notes_after == 0

Probabilistic-run protocol (AGENTS.md §8 + card 454, declared before
execution):
  runs        : 1 full-chain attempt (budget 2 attempts total). Real
                generations are never retried in-run; one rebuild
                re-attempt only for a classified environment interruption
                (port busy / kernel or agent start failure), never a blind
                rerun of a functional failure.
  generation  : exactly 1 instrumental request (two engine jobs internally:
                pass1 + pass2, one job each — double cost disclosed, T6).
  LLM budget  : ZERO — every leg drives the deterministic /agent/invoke
                tool face; no chat goal is ever created.
  success     : exit 0 — all legs pass.
  fail classes: legT0_registration, legT1_fixture, legT2_start,
                legT2_blocking, legT2_status, legT2_engine_bringup,
                legT3_two_stage_missing, legT3_two_stage_receipt,
                legT3_conservation, legT3_pass1_artifacts,
                legT4_transferred_score, legT5_wav, legT5_short_output,
                legT6_disclosure, timeout,
                env_failure (ports busy, engine unreachable after
                supervisor bring-up, kernel/agent start failure),
                vram_over_budget (engine peak ceiling exceeded),
                PROBABILITY CLASS pass1_invalid_generated_abc (372 §8
                same family): pass1's generated abc deviates from the
                native dialect so the Go transfer fails classified
                invalid generated abc — recorded as-is, never rerun.
  stop-loss   : same-shape failure twice across runs -> stop, keep
                artifacts, escalate. No assertion weakening.

Exit codes: 0 = PASS; 1 = assertion failure (face_defect); 2 = environment
interrupt. Failure class recorded in transfer_report.json.

--self-test (fake-engine dry-run, card 454 item 4; genapi fake-engine test
pattern): spins an in-process FAKE agent HTTP face + FAKE kernel ZMQ face
serving synthetic two-stage receipts and replay/WAV fixtures, then runs the
real assertion body end to end against them:
  positive                  done + closed conservation + correct transferred
                            score + disclosure -> driver exit 0
  missing_two_stage         job record without the two_stage field
                            -> legT3_two_stage_missing, exit 1
  conservation_broken       receipt whose output_ins_notes violates the
                            closure identity -> legT3_conservation, exit 1
  transferred_score_defect  pass2 replay echo abc still carries a sounding
                            Vocal note -> legT4_transferred_score, exit 1
The self-test exits 0 iff every scenario lands on its expected exit code
AND failure class; per-scenario reports/artifacts stay under --self-test-dir
for forensics. Dry-run mode touches no real process, port (beyond loopback
ephemeral ports), engine or kernel.
"""

import argparse
import json
import os
import re
import socket
import struct
import sys
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import zmq  # pyzmq — same dependency as yue_wire_smoke.py

PROMPT_LEGC = "欢快的钢琴独奏，突出学生旋律"
# 440 腿C run2 诊断参数化（2026-11-21 用户裁定）：--prompt-style 覆盖，
# 用于验证「同管线+引擎友好（英文乐器描述性）style=听感纯器乐」假设；
# 缺省保持 run1 词形不变（对照口径）。

# 16-note melody, one note per beat, 4 bars of 4/4 (C major, Ode-shaped).
FIXTURE_PITCHES = [60, 64, 67, 72, 71, 67, 64, 67, 69, 65, 62, 65, 64, 60, 62, 64]
CLIP_LENGTH_BEATS = 16.0
UNITS_PER_QUARTER = 8  # L:1/32

# Requested duration for the instrumental job (start body pins
# "duration_seconds": 60; kept in one place for the T5 ratio window).
REQUESTED_DURATION_S = 60

# 381-C8 口径 (YUE-VOCAL-FORENSICS-1), carried over verbatim from the 372
# wire smoke: the engine clamps the frame budget to the requested duration,
# so renders cannot legitimately run long; [0.6, 1.5] accepts the observed
# early-semantic-end behavior (0.849) and catches SEVERE short outputs.
C8_DURATION_RATIO_WINDOW = (0.6, 1.5)

# T6 disclosure markers (card W6; pinned by the 440 leg B S6 wording and its
# yue_prepare_test.go regression face).
S6_MARKERS = ("two-stage", "double generation cost", "structural")


def http_json(method, url, body=None, timeout=60):
    data = None
    headers = {}
    if body is not None:
        data = json.dumps(body).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            return json.loads(resp.read().decode("utf-8", "replace")), ""
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode("utf-8", "replace")
        try:
            return json.loads(raw), raw
        except ValueError:
            return None, raw
    except Exception as exc:  # noqa: BLE001 — transport failure is a legit outcome
        return None, "transport: %s" % exc


def invoke_tool(agent_base, tool, args, timeout=120):
    payload = {"tool": tool, "args": args}
    return http_json("POST", agent_base.rstrip("/") + "/agent/invoke", payload, timeout=timeout)


def engine_health(engine_base, timeout=4):
    url = engine_base.rstrip("/") + "/health"
    try:
        with urllib.request.urlopen(url, timeout=timeout) as resp:
            return resp.status == 200
    except Exception:  # noqa: BLE001 — any failure means not-up for the probe
        return False


def wav_duration_seconds(path):
    with open(path, "rb") as fh:
        head = fh.read(64)
    if len(head) < 44 or head[0:4] != b"RIFF" or head[8:12] != b"WAVE":
        return -1.0
    # Trust the canonical 44-byte header when data follows fmt16 (engine
    # emits standard PCM) — same face as the 372 wire smoke.
    byte_rate = struct.unpack("<I", head[28:32])[0]
    if byte_rate <= 0:
        return -1.0
    fh = open(path, "rb")
    try:
        fh.seek(0, os.SEEK_END)
        total = fh.tell()
    finally:
        fh.close()
    return max(0.0, (total - 44) / float(byte_rate))


def wav_duration_in_request_window(duration_s, requested_s):
    """True when a render length is within the accepted ratio window of the
    requested duration (381-C8 口径; invalid inputs fail closed)."""
    if requested_s <= 0 or duration_s < 0:
        return False
    ratio = duration_s / float(requested_s)
    lo, hi = C8_DURATION_RATIO_WINDOW
    return lo <= ratio <= hi


# ---------------------------------------------------------------------------
# ABC melody parsing (independent re-implementation of the dialect semantics
# for the score cross-check: per-voice bar cursors, Z multi-bar rests with
# closing bar line, ties merged, chord annotations skipped). Copied from the
# 372 wire smoke (validated against real engine output there) — shared shape,
# not a shared import, per the card's copy-over-abstraction rule.
# ---------------------------------------------------------------------------

NOTE_RE = re.compile(r"^([_^]=?|=)?([a-gA-G])('+|,*)(\d*)(-?)")


def parse_abc_voice(abc_text, voice):
    """Return [(pitch, start_beats, length_beats)] for one voice (ties
    merged). Bar cursor is per voice; Z<n>| advances n bars and its closing
    | advances nothing."""
    notes = []
    current = None
    units_per_bar = 32
    num, den = 4, 4
    state = None  # (bar_idx, bar_unit, last_tie_idx)

    def fresh_state():
        return [0, 0, None]  # bar index, unit cursor, tie note index

    for raw in abc_text.splitlines():
        line = raw.strip()
        if not line or line.startswith("%"):
            continue
        if line.startswith("V:"):
            current = line[2:].split()[0] if line[2:].split() else ""
            if current == voice and state is None:
                state = fresh_state()
            continue
        if len(line) > 1 and line[1] == ":":
            if line[0] == "M":
                parts = line[2:].split("/")
                if len(parts) == 2:
                    try:
                        num, den = int(parts[0]), int(parts[1])
                        units_per_bar = num * 32 // den
                    except ValueError:
                        pass
            continue
        if current != voice or state is None:
            continue
        i = 0
        z_tail = False
        while i < len(line):
            c = line[i]
            if c == '"':
                j = line.find('"', i + 1)
                if j < 0:
                    return None
                i = j + 1
                z_tail = False
            elif c == "|":
                if not z_tail:
                    state[0] += 1
                    state[1] = 0
                z_tail = False
                i += 1
            elif c == "Z":
                i += 1
                m = re.match(r"^\d+", line[i:])
                n = 1
                if m:
                    n = int(m.group(0))
                    i += len(m.group(0))
                state[0] += n
                state[1] = 0
                z_tail = True
            elif c == "z":
                i += 1
                m = re.match(r"^\d+", line[i:])
                n = 1
                if m:
                    n = int(m.group(0))
                    i += len(m.group(0))
                state[1] += n
                z_tail = False
            elif c in " \t":
                i += 1
            else:
                m = NOTE_RE.match(line[i:])
                if not m:
                    return None
                acc_ch, letter, octs, digits, tie = m.groups()
                i += len(m.group(0))
                base = {"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}[letter.upper()]
                midi = base + 60
                if letter.islower():
                    pass
                else:
                    midi -= 12
                if acc_ch:
                    if acc_ch.startswith("^"):
                        midi += 1
                    elif acc_ch.startswith("_"):
                        midi -= 1
                midi += 12 * (octs.count("'") - octs.count(","))
                units = int(digits) if digits else 1
                start = (state[0] * units_per_bar + state[1]) / UNITS_PER_QUARTER
                length = units / UNITS_PER_QUARTER
                tie_flag = tie == "-"
                if state[2] is not None and notes[state[2]][0] == midi:
                    notes[state[2]] = (notes[state[2]][0], notes[state[2]][1], notes[state[2]][2] + length)
                    if not tie_flag:
                        state[2] = None
                else:
                    notes.append((midi, start, length))
                    if tie_flag:
                        state[2] = len(notes) - 1
                    else:
                        state[2] = None
                state[1] += units
                z_tail = False
    return notes


def voice_lines_rest_only(abc_text, voice):
    """(has_voice_lines, all_rest_only, offender) — voice content lines all
    rest-only? Mirrors the GEN-YUE-DIALECT-1 ins_lines_rest_only semantics
    (directives skipped, chords stripped)."""
    current = None
    checked = 0
    for raw in abc_text.splitlines():
        line = raw.strip()
        if line.startswith("V:"):
            current = line
            continue
        if current is None or voice not in current:
            continue
        if re.match(r"^[A-Za-z]:", line):
            continue
        stripped = re.sub(r'"[^"]*"', "", line)
        stripped = stripped.split("%", 1)[0]
        if not stripped.strip():
            continue
        checked += 1
        if re.search(r"[a-gA-G]", stripped.replace("z", "").replace("Z", "")):
            return checked, False, raw
    return checked, True, None


# ---------------------------------------------------------------------------
# Two-stage receipt assertion core (card W3/W4; pure functions so the
# --self-test dry-run can drive them through the full main() flow).
# ---------------------------------------------------------------------------

def _as_int(value):
    if isinstance(value, bool):
        return None
    if isinstance(value, int):
        return value
    if isinstance(value, float) and float(value).is_integer():
        return int(value)
    return None


def two_stage_identity_violations(ts):
    """Card W3 receipt identity face: mode, final_version_source, two
    DISTINCT pass job ids. Returns violation strings (empty = identity
    holds)."""
    violations = []
    if not isinstance(ts, dict):
        return ["two_stage is not an object"]
    mode = str(ts.get("mode") or "")
    if mode != "score_transfer_two_stage":
        violations.append("mode=%r != score_transfer_two_stage" % mode)
    source = str(ts.get("final_version_source") or "")
    if source != "pass2":
        violations.append("final_version_source=%r != pass2" % source)
    pass1 = str(ts.get("pass1_task_id") or "")
    pass2 = str(ts.get("pass2_task_id") or "")
    if not pass1 or not pass2:
        violations.append("pass job ids missing (pass1=%r pass2=%r)" % (pass1, pass2))
    elif pass1 == pass2:
        violations.append("pass1/pass2 job ids identical (%s) — not two jobs" % pass1)
    return violations


def conservation_violations(ts):
    """Card W3 conservation table closure: the exact structural identities of
    YueInstrumentalizeTransfer (receipt JSON alone, no score parsing)."""
    violations = []
    transfer = (ts or {}).get("transfer")
    if not isinstance(transfer, dict):
        return ["two_stage.transfer (vocal/ins conservation table) missing"]
    vocal_before = _as_int(transfer.get("vocal_notes_before"))
    vocal_after = _as_int(transfer.get("vocal_notes_after"))
    original_ins = _as_int(transfer.get("original_ins_notes"))
    unaltered = _as_int(transfer.get("unaltered_ins_notes"))
    output_ins = _as_int(transfer.get("output_ins_notes"))
    affected = transfer.get("affected_ins_notes")
    if vocal_before is None or vocal_after is None or original_ins is None \
            or unaltered is None or output_ins is None or not isinstance(affected, list):
        return ["conservation table fields missing or non-integer "
                "(before=%r after=%r original=%r unaltered=%r output=%r affected=%r)"
                % (transfer.get("vocal_notes_before"), transfer.get("vocal_notes_after"),
                   transfer.get("original_ins_notes"), transfer.get("unaltered_ins_notes"),
                   transfer.get("output_ins_notes"), type(affected).__name__)]
    if vocal_after != 0:
        violations.append("vocal_notes_after=%d != 0 — the transferred score still sings" % vocal_after)
    if unaltered + len(affected) != original_ins:
        violations.append(
            "unaltered(%d) + affected(%d) != original_ins(%d) — ins accounting not closed"
            % (unaltered, len(affected), original_ins))
    segments = 0
    for row in affected:
        if not isinstance(row, dict):
            violations.append("affected_ins_notes entry is not an object")
            segments = -1
            break
        segs = row.get("retained_segments")
        if not isinstance(segs, list):
            violations.append("affected_ins_notes entry %r has no retained_segments list" % (row.get("ins_note"),))
            segments = -1
            break
        segments += len(segs)
    if segments >= 0 and output_ins != vocal_before + unaltered + segments:
        violations.append(
            "output_ins(%d) != vocal_before(%d) + unaltered(%d) + segments(%d) — conservation not closed"
            % (output_ins, vocal_before, unaltered, segments))
    return violations


def check_transferred_score(abc_text, receipt):
    """Card W4: the pass2 dispatched abc IS the transferred score — zero
    sounding Vocal notes, Ins note count == receipt output_ins_notes.
    Returns (violations, observation_dict)."""
    observation = {}
    violations = []
    output_ins = _as_int((receipt or {}).get("output_ins_notes"))
    ins_notes = parse_abc_voice(abc_text, "Ins") if abc_text else None
    v_checked, v_rest, v_offender = voice_lines_rest_only(abc_text or "", "Vocal")
    observation["pass2_vocal_lines_checked"] = v_checked
    observation["pass2_vocal_rest_only"] = v_rest
    observation["pass2_vocal_offender"] = v_offender
    observation["pass2_ins_note_count"] = len(ins_notes) if ins_notes is not None else None
    if ins_notes is None:
        violations.append("pass2 abc Ins voice parse failed (abc head: %r)" % abc_text[:120])
    elif output_ins is not None and len(ins_notes) != output_ins:
        violations.append(
            "pass2 Ins note count %d != receipt output_ins_notes %d" % (len(ins_notes), output_ins))
    if not v_rest:
        violations.append("pass2 Vocal voice has sounding notes: %s" % v_offender)
    return violations, observation


# ---------------------------------------------------------------------------
# Kernel ZMQ face (fixture truth) — copied from the 372 wire smoke.
# ---------------------------------------------------------------------------

class KernelZmq:
    def __init__(self, endpoint):
        self.ctx = zmq.Context.instance()
        self.sock = self.ctx.socket(zmq.REQ)
        self.sock.setsockopt(zmq.RCVTIMEO, 60000)
        self.sock.connect(endpoint)

    def command(self, cmd):
        self.sock.send_json(cmd)
        return self.sock.recv_json()

    def close(self):
        self.sock.close(0)


def build_fixture(kernel, run_root):
    reply = kernel.command({"cmd": "new_project", "command_timeout_ms": 60000})
    if str(reply.get("status", "")).lower() not in {"ok", "success"}:
        raise RuntimeError("new_project failed: %s" % reply)
    project_path = os.path.join(run_root, "student_score_project.vit")
    reply = kernel.command({"cmd": "save_as_project", "file_path": project_path, "command_timeout_ms": 60000})
    if str(reply.get("status", "")).lower() not in {"ok", "success"}:
        raise RuntimeError("save_as_project failed: %s" % reply)
    reply = kernel.command({"cmd": "add_track", "command_timeout_ms": 60000})
    if str(reply.get("status", "")) not in {"ok", "success"}:
        raise RuntimeError("add_track failed: %s" % reply)
    track_id = str(reply.get("track_id") or "")
    reply = kernel.command({
        "cmd": "insert_midi_clip", "track_id": track_id,
        "time_unit": "beats", "start": 0.0, "length": CLIP_LENGTH_BEATS,
        "command_timeout_ms": 60000,
    })
    if str(reply.get("status", "")) != "ok":
        raise RuntimeError("insert_midi_clip failed: %s" % reply)
    clip_id = str(reply.get("clip_id") or reply.get("new_clip_id") or "")
    if not clip_id:
        raise RuntimeError("insert_midi_clip returned no clip_id: %s" % reply)
    rows = [
        {"pitch": p, "start": float(i), "length": 1.0, "velocity": 90}
        for i, p in enumerate(FIXTURE_PITCHES)
    ]
    reply = kernel.command({
        "cmd": "add_midi_notes", "track_id": track_id, "clip_id": clip_id,
        "time_unit": "beats", "notes": rows, "command_timeout_ms": 60000,
    })
    if str(reply.get("status", "")) != "ok":
        raise RuntimeError("add_midi_notes failed: %s" % reply)
    notes_reply = kernel.command({"cmd": "get_midi_clip_notes", "clip_id": clip_id, "command_timeout_ms": 60000})
    if str(notes_reply.get("status", "")) != "ok":
        raise RuntimeError("get_midi_clip_notes failed: %s" % notes_reply)
    back = notes_reply.get("notes")
    if not isinstance(back, list) or len(back) != len(rows):
        raise RuntimeError("readback note count mismatch: %s" % len(back if isinstance(back, list) else "none"))
    return {"track_id": track_id, "clip_id": clip_id, "project_path": project_path, "note_count": len(rows)}


# ---------------------------------------------------------------------------
# Job polling (copied from the 372 wire smoke; engine bring-up tracked for
# the T2 C7 face; poll interval parameterized for the dry-run self-test).
# ---------------------------------------------------------------------------

def poll_job(agent_base, job_id, budget, run_root, tag, engine_base, report, poll_interval, assume_engine_down):
    """Poll gen.jobs.status until done/failed. Returns (status_map,
    engine_up_seen). Engine health is probed mid-run only on the real stack
    (dry-run passes assume_engine_down and never probes)."""
    deadline = time.time() + budget
    last = None
    engine_up_seen = False
    status = None
    trail = []
    while time.time() < deadline:
        status, _ = invoke_tool(agent_base, "gen.jobs.status", {"job_id": job_id}, timeout=60)
        body = (status or {}).get("result") or status or {}
        state = str(body.get("state") or "")
        trail.append({"t": round(time.time(), 1), "state": state, "phase": body.get("phase")})
        last = body
        if state in {"done", "failed"}:
            break
        if not assume_engine_down and not engine_up_seen and engine_health(engine_base):
            engine_up_seen = True
        time.sleep(poll_interval)
    with open(os.path.join(run_root, "job_%s_trail.json" % tag), "w", encoding="utf-8") as fh:
        json.dump(trail, fh, ensure_ascii=False, indent=1)
    report.setdefault("jobs", {})[tag] = {
        "job_id": job_id,
        "final_state": (last or {}).get("state"),
        "task_id": (last or {}).get("task_id"),
        "phase_seen": sorted({str(t.get("phase")) for t in trail if t.get("phase")}),
        "engine_up_seen_midrun": engine_up_seen,
        "status": last,
    }
    return last, engine_up_seen


def artifacts_from_status(status):
    arts = (status or {}).get("artifacts") or []
    wav_path = None
    replay_path = None
    for art in arts:
        if art.get("kind") == "audio" and art.get("format") == "wav":
            wav_path = art.get("local_path")
        if art.get("kind") == "replay":
            replay_path = art.get("local_path")
    return wav_path, replay_path


def load_json_file(path):
    with open(path, "r", encoding="utf-8") as fh:
        return json.load(fh)


# ---------------------------------------------------------------------------
# Main flow (real stack; also driven by --self-test against the fake faces)
# ---------------------------------------------------------------------------

def main(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--agent-base", required=True)
    parser.add_argument("--engine-base", required=True)
    parser.add_argument("--kernel-zmq", required=True)
    parser.add_argument("--run-root", required=True)
    parser.add_argument("--download-dir", required=True)
    parser.add_argument("--jobs-dir", required=True)
    parser.add_argument("--job-budget", type=int, default=420)
    parser.add_argument("--prompt-style", default=PROMPT_LEGC,
                        help="override the generation prompt/style wording (legC run2 diagnostic)")
    parser.add_argument("--poll-interval", type=float, default=4.0,
                        help="gen.jobs.status poll interval seconds (dry-run uses a fast value)")
    parser.add_argument("--assume-engine-down", action="store_true",
                        help="dry-run only: skip the engine down/up health faces (no engine exists)")
    args = parser.parse_args(argv)

    report = {
        "schema_version": "yue_transfer_smoke.v1",
        "card": "YUE-SCORE-TRANSFER-LEGC-SMOKE-1",
        "requested_duration_s": REQUESTED_DURATION_S,
        "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }

    def save_report():
        with open(os.path.join(args.run_root, "transfer_report.json"), "w", encoding="utf-8") as fh:
            json.dump(report, fh, ensure_ascii=False, indent=1)

    def fail_save(cls, leg, message):
        """Set the failure classification, persist it to the report on disk
        (the artifact of record for the legT* classes), print, exit 1."""
        report["failure_class"] = cls
        report["failed_leg"] = leg
        report["error"] = message
        save_report()
        print("FAIL[%s/%s]: %s" % (leg, cls, message))
        return 1

    def env_fail_save(cls, leg, message):
        report["failure_class"] = cls
        report["failed_leg"] = leg
        report["error"] = message
        save_report()
        print("ENV-FAIL[%s/%s]: %s" % (leg, cls, message))
        return 2

    os.makedirs(args.run_root, exist_ok=True)
    os.makedirs(args.download_dir, exist_ok=True)

    # --- T0 registration + engine down (card W0) ---------------------------
    resp, raw = invoke_tool(args.agent_base, "gen.providers", {}, timeout=60)
    provs = ((resp or {}).get("result") or resp or {}).get("providers") or []
    yue = next((p for p in provs if p.get("dialect") == "yue_local"), None)
    report["t0"] = {"providers_head": (raw or "")[:300], "yue_listed": bool(yue)}
    if not yue:
        return fail_save("legT0_registration", "T0", "yue_local provider not listed")
    if args.assume_engine_down:
        report["t0"]["engine_down_precondition"] = "skipped_dry_run"
    elif engine_health(args.engine_base):
        report["t0"]["engine_down_precondition"] = False
        return env_fail_save("legT0_registration", "T0", "engine 8087 is already up — supervisor bring-up precondition broken; stop the engine and rerun")
    else:
        report["t0"]["engine_down_precondition"] = True

    # --- T1 kernel fixture (card W1) ----------------------------------------
    kernel = KernelZmq(args.kernel_zmq)
    try:
        fixture = build_fixture(kernel, args.run_root)
    except Exception as exc:  # noqa: BLE001 — fixture failures are env-class
        return env_fail_save("legT1_fixture", "T1", str(exc))
    finally:
        kernel.close()
    report["t1_fixture"] = fixture
    print("T1 fixture ok: clip=%s notes=%d" % (fixture["clip_id"], fixture["note_count"]))

    # --- T2 ONE instrumental generation, non-blocking (card W2) -------------
    start_args = {
        "provider_id": "yue-local",
        "prompt": args.prompt_style,
        "instrumental": True,
        "clip_id": fixture["clip_id"],
        "duration_seconds": REQUESTED_DURATION_S,
        "version_label": "legc",
    }
    t0 = time.time()
    resp, raw = invoke_tool(args.agent_base, "gen.jobs.start", start_args, timeout=60)
    start_rtt = round(time.time() - t0, 2)
    body = (resp or {}).get("result") or resp or {}
    job_id = str(body.get("job_id") or "")
    report["t2_start"] = {"rtt_seconds": start_rtt, "job_id": job_id,
                          "instrumental": True, "raw_head": (raw or "")[:300]}
    if not job_id:
        return fail_save("legT2_start", "T2", "gen.jobs.start returned no job_id: %s" % (raw or "")[:200])
    if start_rtt > 15:
        return fail_save("legT2_blocking", "T2", "gen.jobs.start blocked %ss (non-blocking contract broken)" % start_rtt)

    status, engine_up_seen = poll_job(
        args.agent_base, job_id, args.job_budget, args.run_root, "legc",
        args.engine_base, report, args.poll_interval, args.assume_engine_down)
    if (status or {}).get("state") != "done":
        state = (status or {}).get("state")
        error = (status or {}).get("error") or ""
        error_class = str((status or {}).get("error_class") or "")
        # Probability class (card 454 / 440 遗留②): pass1's generated abc
        # deviating from the native dialect makes the two-stage route fail
        # classified invalid generated abc (response_parse_error family).
        # Recorded as-is, never rerun (372 §8 probabilistic family).
        if state == "failed" and ("invalid generated abc" in error or error_class == "response_parse_error"):
            report["failure_class"] = "pass1_invalid_generated_abc"
            report["failed_leg"] = "T2"
            report["error"] = "two-stage pass1 generated abc invalid (probabilistic class, recorded not rerun): %s" % error
            report["probabilistic_class"] = True
            save_report()
            print("PROB-FAIL[T2/pass1_invalid_generated_abc]: %s" % error)
            return 1
        return fail_save("legT2_status", "T2", "job final state=%s error_class=%s error=%s" % (state, error_class, error[:300]))

    # C7 bring-up face (real stack only): the engine is up now because the
    # agent supervisor brought it mid-run; supervisor logs recorded.
    if args.assume_engine_down:
        report["t2_engine"] = {"bringup_face": "skipped_dry_run"}
    else:
        engine_up_final = engine_health(args.engine_base)
        report["t2_engine"] = {
            "up_midrun": engine_up_seen,
            "up_final": engine_up_final,
            "supervisor_logs_expected_under_run_root": True,
        }
        if not engine_up_final:
            return fail_save("legT2_engine_bringup", "T2", "engine not reachable after job done — supervisor bring-up failed")

    # --- T3 two-stage receipt (card W3) --------------------------------------
    ts = (status or {}).get("two_stage")
    report["t3"] = {}
    if ts is None:
        return fail_save("legT3_two_stage_missing", "T3",
                    "job record carries no two_stage field — instrumental yue_local job did not run the two-stage route")
    report["t3"]["receipt_head"] = {k: ts.get(k) for k in
                                    ("mode", "final_version_source", "pass1_task_id", "pass2_task_id",
                                     "generated_abc_chars", "transferred_abc_chars")}
    identity = two_stage_identity_violations(ts)
    if identity:
        return fail_save("legT3_two_stage_receipt", "T3", "two_stage identity violations: %s" % "; ".join(identity))

    conservation = conservation_violations(ts)
    report["t3"]["conservation_violations"] = conservation
    if conservation:
        return fail_save("legT3_conservation", "T3", "two_stage conservation table not closed: %s" % "; ".join(conservation))
    transfer = ts.get("transfer") or {}
    report["t3"]["conservation_table"] = {
        k: transfer.get(k) for k in
        ("vocal_notes_before", "vocal_notes_after", "original_ins_notes",
         "unaltered_ins_notes", "output_ins_notes")
    }

    # pass1 artifacts left on disk (abc/replay evidence, card W3).
    pass1_arts = ts.get("pass1_artifacts_on_disk") or []
    report["t3"]["pass1_artifacts_on_disk"] = pass1_arts
    pass1_replay = next((a for a in pass1_arts
                         if isinstance(a, dict) and a.get("kind") == "replay" and a.get("local_path")), None)
    if pass1_replay is None:
        return fail_save("legT3_pass1_artifacts", "T3", "two_stage receipt lists no pass1 replay artifact (pass1 evidence missing)")
    pass1_replay_path = str(pass1_replay.get("local_path"))
    if not os.path.isfile(pass1_replay_path):
        return fail_save("legT3_pass1_artifacts", "T3", "pass1 replay artifact not on disk: %s" % pass1_replay_path)
    try:
        pass1_doc = load_json_file(pass1_replay_path)
    except Exception as exc:  # noqa: BLE001
        return fail_save("legT3_pass1_artifacts", "T3", "pass1 replay JSON unreadable: %s" % exc)
    generated_abc = str(pass1_doc.get("abc") or "")
    if not generated_abc.strip():
        return fail_save("legT3_pass1_artifacts", "T3", "pass1 replay abc empty — no generated score evidence")
    generated_chars = _as_int(ts.get("generated_abc_chars"))
    report["t3"]["pass1_replay_path"] = pass1_replay_path
    report["t3"]["pass1_replay_abc_chars"] = len(generated_abc)
    report["t3"]["receipt_generated_abc_chars"] = generated_chars
    if generated_chars is not None and generated_chars != len(generated_abc):
        return fail_save("legT3_pass1_artifacts", "T3",
                    "receipt generated_abc_chars=%s != pass1 replay abc length %d" % (generated_chars, len(generated_abc)))
    # Observation (recorded, not asserted): python parse of the generated
    # score vs the receipt counts — the authoritative conservation closure is
    # the receipt identity above; this documents parser agreement.
    gen_vocal = parse_abc_voice(generated_abc, "Vocal")
    gen_ins = parse_abc_voice(generated_abc, "Ins")
    report["t3"]["pass1_parse_observation"] = {
        "vocal_notes": len(gen_vocal) if gen_vocal is not None else None,
        "ins_notes": len(gen_ins) if gen_ins is not None else None,
        "receipt_vocal_before": transfer.get("vocal_notes_before"),
        "receipt_original_ins": transfer.get("original_ins_notes"),
    }

    # Archive face: the job archive JSON also carries the two_stage receipt.
    archive_path = os.path.join(args.jobs_dir, job_id + ".json")
    if not os.path.isfile(archive_path):
        return fail_save("legT3_two_stage_missing", "T3", "job archive JSON missing: %s" % archive_path)
    try:
        archived = load_json_file(archive_path)
    except Exception as exc:  # noqa: BLE001
        return fail_save("legT3_two_stage_missing", "T3", "job archive JSON unreadable: %s" % exc)
    if not isinstance(archived.get("two_stage"), dict):
        return fail_save("legT3_two_stage_missing", "T3", "job archive JSON carries no two_stage receipt")
    report["t3"]["archive_two_stage_present"] = True

    # --- T4 transferred score (card W4) --------------------------------------
    wav_final, replay_final = artifacts_from_status(status)
    if not replay_final or not os.path.isfile(replay_final):
        return fail_save("legT4_transferred_score", "T4", "final (pass2) replay artifact missing: %s" % replay_final)
    try:
        replay_doc = load_json_file(replay_final)
    except Exception as exc:  # noqa: BLE001
        return fail_save("legT4_transferred_score", "T4", "pass2 replay JSON unreadable: %s" % exc)
    pass2_abc = str(replay_doc.get("abc") or "")
    report["t4"] = {"pass2_replay_path": replay_final, "pass2_abc_chars": len(pass2_abc),
                    "receipt_transferred_abc_chars": _as_int(ts.get("transferred_abc_chars"))}
    t4_violations, t4_observation = check_transferred_score(pass2_abc, transfer)
    report["t4"].update(t4_observation)
    if t4_violations:
        return fail_save("legT4_transferred_score", "T4", "; ".join(t4_violations))

    # --- T5 deliverable (card W5) --------------------------------------------
    report["t5"] = {"wav_final": wav_final}
    if not wav_final or not os.path.isfile(wav_final):
        return fail_save("legT5_wav", "T5", "final WAV missing: %s" % wav_final)
    dur = wav_duration_seconds(wav_final)
    report["t5"]["duration_s"] = dur
    report["t5"]["duration_ratio_window"] = list(C8_DURATION_RATIO_WINDOW)
    if dur < 0:
        return fail_save("legT5_wav", "T5", "final WAV is not a valid RIFF/WAVE file: %s" % wav_final)
    if not wav_duration_in_request_window(dur, REQUESTED_DURATION_S):
        save_report()
        return fail(
            report, "legT5_short_output", "T5",
            "final WAV %.3fs vs requested %ss — ratio outside window [%.2f, %.2f] (severe engine short output or artifact corruption)"
            % (dur, REQUESTED_DURATION_S, C8_DURATION_RATIO_WINDOW[0], C8_DURATION_RATIO_WINDOW[1]))

    # --- T6 disclosure face (card W6) -----------------------------------------
    conditioning = [str(a) for a in ((status or {}).get("conditioning_actions") or [])]
    receipt_actions = [str(a) for a in (ts.get("actions") or [])]
    joined = " ; ".join(conditioning + receipt_actions)
    missing_markers = [m for m in S6_MARKERS if m not in joined]
    report["t6"] = {
        "markers": list(S6_MARKERS),
        "missing_markers": missing_markers,
        "conditioning_head": [a[:160] for a in conditioning[:6]],
        "receipt_actions_head": [a[:160] for a in receipt_actions[:6]],
    }
    if missing_markers:
        return fail_save("legT6_disclosure", "T6",
                    "S6 disclosure markers missing from conditioning_actions/receipt actions: %s" % missing_markers)

    # Zero-LLM audit: archive agent log LLM-ish lines (no chat face was used).
    agent_log = os.path.join(args.run_root, "agent_last.log")
    if os.path.isfile(agent_log):
        hits = []
        with open(agent_log, "r", encoding="utf-8", errors="replace") as fh:
            for line in fh:
                if re.search(r"llm|telemetry|chat_goal|model=", line, re.I):
                    hits.append(line.strip()[:200])
        report["zero_llm_audit"] = {"suspect_lines": len(hits), "sample": hits[:10]}
    report["finished_utc"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    report["verdict"] = "PASS"
    save_report()
    print("YUE_TRANSFER_DRIVER PASS")
    return 0


# ---------------------------------------------------------------------------
# --self-test: fake-engine dry-run (card 454 item 4; genapi fake-engine
# pattern). No real process, engine, kernel or repo state is touched.
# ---------------------------------------------------------------------------

# Synthetic native-dialect scores (3/4, L:1/32 — same dialect shape as the
# 214808 gold pair). Generated: 6 Vocal notes (bars 0-1) + 6 Ins notes
# (bars 2-3), no overlap -> transfer closes exactly: vocal 6 -> 0,
# ins 6 -> 12.
SYNTH_HEADER = (
    "X:1\nT:\nM:3/4\nL:1/32\nQ:1/4=90\n"
    'V: Vocal clef=treble name="Vocal Melody" snm="Vocal"\n'
    'V: Ins clef=treble name="Ins Melody" snm="Inst."\n'
    "K:D\n"
)
SYNTH_GENERATED_ABC = SYNTH_HEADER + (
    "% intro\n"
    "V: Vocal\n"
    "c8d8e8|f8g8a8|z24|z24|\n"
    "V: Ins\n"
    "Z2|D8E8F8|G8A8B8|\n"
)
SYNTH_TRANSFERRED_ABC = SYNTH_HEADER + (
    "% intro\n"
    "V: Vocal\n"
    "z24|z24|z24|z24|\n"
    "V: Ins\n"
    "c8d8e8|f8g8a8|D8E8F8|G8A8B8|\n"
)
SYNTH_RECEIPT = {
    "vocal_notes_before": 6,
    "vocal_notes_after": 0,
    "original_ins_notes": 6,
    "unaltered_ins_notes": 6,
    "output_ins_notes": 12,
    "vocal_pitch_onset_duration_preserved": True,
    "meter_and_tempo_preserved": True,
    "chords": "preserved",
    "overlap_policy": "vocal",
    "affected_ins_notes": [],
    "nominal_seconds": 12.0,
    "bpm": 90,
    "bars": 4,
}
SYNTH_CONDITIONING_ACTIONS = [
    'style: normalized to the official instrumental recipe ("Instrumental, " prefix, no vocals/no singing/no choir/no spoken words conditions; instrumental = two-stage score-transfer route with double generation cost — pass1 may still sing, its vocal melody is the transfer source, and the pass2 suppression is structural)',
    "instrumental route: two-stage score transfer (pass1 generation -> Go Vocal->Ins score transfer -> pass2 fixed-abc re-render on the same engine; double generation cost; pass1 may still sing — its vocal melody is the transfer source; pass2 vocal suppression is structural; user listening remains the acceptance gate)",
]
SYNTH_TWO_STAGE_ACTIONS = [
    "two-stage pass1: job eng-pass1 generated %d-char abc (replay echo; vocals possible — this melody is the transfer source)" % len(SYNTH_GENERATED_ABC),
    "two-stage transfer: vocal notes 6 -> 0, ins 6 -> 12 on the transferred score (chords/meter/tempo preserved; suppression in pass2 is structural)",
    "two-stage pass2: job eng-pass2 re-rendered the transferred score; final WAV/version from pass2 (double generation cost: 2 engine jobs)",
]


def synth_wav_bytes(seconds, byte_rate=16000):
    """A minimal canonical-44-byte-header RIFF/WAVE whose (total-44)/byte_rate
    duration is exactly `seconds` (payload is silence; only the header face
    is asserted)."""
    data_size = int(seconds * byte_rate)
    riff_size = 36 + data_size
    header = b"RIFF" + struct.pack("<I", riff_size) + b"WAVE"
    header += b"fmt " + struct.pack("<IHHIIHH", 16, 1, 1, 8000, byte_rate, 2, 16)
    header += b"data" + struct.pack("<I", data_size)
    return header + b"\x00" * data_size


class FakeAgentHandler:
    """Fake /agent/invoke face configured per scenario (genapi fake-engine
    pattern: deterministic replies, a status queue per job)."""

    def __init__(self, config):
        self.config = config  # scenario dict, mutated between scenarios

    def as_handler(self):
        config = self.config

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, fmt, *args):  # noqa: A003 — silence request noise
                pass

            def _send(self, code, payload):
                raw = json.dumps(payload).encode("utf-8")
                self.send_response(code)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)

            def do_GET(self):
                if self.path.rstrip("/").endswith("/health"):
                    self._send(200, {"status": "ok"})
                else:
                    self._send(404, {"error": "not found"})

            def do_POST(self):
                length = int(self.headers.get("Content-Length") or 0)
                body = json.loads(self.rfile.read(length).decode("utf-8", "replace") or "{}")
                if self.path.rstrip("/").endswith("/agent/authority"):
                    self._send(200, {"authority_mode": "full_project_access"})
                    return
                if not self.path.rstrip("/").endswith("/agent/invoke"):
                    self._send(404, {"error": "not found"})
                    return
                tool = str(body.get("tool") or "")
                if tool == "gen.providers":
                    self._send(200, {"status": "ok", "providers": [
                        {"id": "yue-local", "dialect": "yue_local", "base_url": "http://127.0.0.1:8087"}]})
                    return
                if tool == "gen.jobs.start":
                    if config.get("start_fails"):
                        self._send(200, {"status": "error", "error": "fake start failure"})
                        return
                    job_id = "genjob-legc-fake"
                    config["status_queue"] = ["preparing", "running"]
                    self._send(200, {"status": "ok", "job_id": job_id, "state": "starting",
                                     "provider_id": "yue-local", "dialect": "yue_local"})
                    return
                if tool == "gen.jobs.status":
                    queue = config.get("status_queue") or []
                    if queue:
                        state = queue.pop(0)
                        self._send(200, {"status": "ok", "job_id": "genjob-legc-fake",
                                         "state": state, "phase": state if state != "done" else "complete"})
                        return
                    self._send(200, config.get("done_body") or {"status": "ok", "state": "done"})
                    return
                if tool == "gen.jobs.list":
                    self._send(200, {"status": "ok", "jobs": [
                        {"job_id": "genjob-legc-fake", "state": "done", "provider_id": "yue-local"}]})
                    return
                self._send(200, {"status": "error", "error": "fake face: unknown tool %s" % tool})

        return Handler


class FakeKernelZmq:
    """Fake kernel REP face for the T1 fixture commands (reply shapes mirror
    the real kernel faces consumed by build_fixture)."""

    def __init__(self, endpoint):
        self.ctx = zmq.Context.instance()
        self.sock = self.ctx.socket(zmq.REP)
        self.sock.bind(endpoint)
        self.poller = zmq.Poller()
        self.poller.register(self.sock, zmq.POLLIN)
        self.running = True
        self.thread = threading.Thread(target=self._loop, daemon=True)
        self.thread.start()

    def _loop(self):
        while self.running:
            try:
                events = dict(self.poller.poll(timeout=200))
            except zmq.ZMQError:
                break
            if self.sock not in events:
                continue
            try:
                cmd = self.sock.recv_json()
                self.sock.send_json(self._reply(cmd))
            except zmq.ZMQError:
                break

    def _reply(self, cmd):
        name = str(cmd.get("cmd") or "")
        if name == "new_project" or name == "save_as_project":
            return {"status": "ok"}
        if name == "add_track":
            return {"status": "ok", "track_id": "fake-track-1"}
        if name == "insert_midi_clip":
            return {"status": "ok", "clip_id": "fake-clip-1"}
        if name == "add_midi_notes":
            return {"status": "ok"}
        if name == "get_midi_clip_notes":
            return {"status": "ok", "notes": [
                {"pitch": p, "start": float(i), "length": 1.0, "velocity": 90}
                for i, p in enumerate(FIXTURE_PITCHES)]}
        return {"status": "error", "error": "fake kernel: unknown cmd %s" % name}

    def stop(self):
        self.running = False
        try:
            self.thread.join(timeout=2)
        except RuntimeError:
            pass
        self.sock.close(0)


def build_scenario_world(scenario, scenario_dir):
    """Create the fixture files + fake faces for one scenario. Returns the
    config dict handed to the fake agent handler."""
    os.makedirs(scenario_dir, exist_ok=True)
    download_dir = os.path.join(scenario_dir, "downloads")
    jobs_dir = os.path.join(scenario_dir, "genapi_jobs")
    os.makedirs(download_dir, exist_ok=True)
    os.makedirs(jobs_dir, exist_ok=True)

    pass1_replay_path = os.path.join(download_dir, "pass1_replay.json")
    pass1_wav_path = os.path.join(download_dir, "pass1.wav")
    pass2_replay_path = os.path.join(download_dir, "pass2_replay.json")
    final_wav_path = os.path.join(download_dir, "final.wav")

    pass2_abc = SYNTH_TRANSFERRED_ABC
    if scenario == "transferred_score_defect":
        # The pass2 echo still carries the generated (singing) score — the
        # dispatch was NOT the transferred score.
        pass2_abc = SYNTH_GENERATED_ABC
    with open(pass1_replay_path, "w", encoding="utf-8") as fh:
        json.dump({"abc": SYNTH_GENERATED_ABC, "style": "Instrumental, no vocals"}, fh, ensure_ascii=False)
    with open(pass2_replay_path, "w", encoding="utf-8") as fh:
        json.dump({"abc": pass2_abc, "style": "Instrumental, no vocals"}, fh, ensure_ascii=False)
    with open(pass1_wav_path, "wb") as fh:
        fh.write(synth_wav_bytes(1.0))
    with open(final_wav_path, "wb") as fh:
        fh.write(synth_wav_bytes(48.0))  # ratio 0.8 of the requested 60s — in window

    receipt = {
        "mode": "score_transfer_two_stage",
        "final_version_source": "pass2",
        "pass1_task_id": "eng-pass1",
        "pass2_task_id": "eng-pass2",
        "generated_abc_chars": len(SYNTH_GENERATED_ABC),
        "transferred_abc_chars": len(SYNTH_TRANSFERRED_ABC),
        "transfer": json.loads(json.dumps(SYNTH_RECEIPT)),
        "actions": list(SYNTH_TWO_STAGE_ACTIONS),
        "pass1_artifacts_on_disk": [
            {"kind": "audio", "format": "wav", "local_path": pass1_wav_path, "bytes": os.path.getsize(pass1_wav_path)},
            {"kind": "replay", "local_path": pass1_replay_path, "bytes": os.path.getsize(pass1_replay_path)},
        ],
    }
    if scenario == "conservation_broken":
        # Output violates the closure identity: 12 != 6 + 6 + segments(0).
        receipt["transfer"]["output_ins_notes"] = 999

    done_body = {
        "status": "ok",
        "job_id": "genjob-legc-fake",
        "state": "done",
        "task_id": "eng-pass2",
        "conditioning_actions": list(SYNTH_CONDITIONING_ACTIONS),
        "two_stage": receipt,
        "artifacts": [
            {"kind": "audio", "format": "wav", "local_path": final_wav_path, "bytes": os.path.getsize(final_wav_path)},
            {"kind": "replay", "local_path": pass2_replay_path, "bytes": os.path.getsize(pass2_replay_path)},
        ],
    }
    if scenario == "missing_two_stage":
        done_body.pop("two_stage")

    # The job archive face: build_fixture's job id is deterministic
    # ("genjob-legc-fake"), so the archive JSON lands in the fake jobs dir.
    with open(os.path.join(jobs_dir, "genjob-legc-fake.json"), "w", encoding="utf-8") as fh:
        json.dump(done_body, fh, ensure_ascii=False)

    return {"done_body": done_body, "jobs_dir": jobs_dir}


def free_tcp_port():
    sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    sock.bind(("127.0.0.1", 0))
    port = sock.getsockname()[1]
    sock.close()
    return port


def run_scenario(scenario, self_test_dir):
    scenario_dir = os.path.join(self_test_dir, scenario)
    config = build_scenario_world(scenario, scenario_dir)
    agent_port = free_tcp_port()
    kernel_port = free_tcp_port()
    server = ThreadingHTTPServer(("127.0.0.1", agent_port), FakeAgentHandler(config).as_handler())
    server_thread = threading.Thread(target=server.serve_forever, daemon=True)
    server_thread.start()
    kernel = FakeKernelZmq("tcp://127.0.0.1:%d" % kernel_port)
    try:
        argv = [
            "--agent-base", "http://127.0.0.1:%d" % agent_port,
            "--engine-base", "http://127.0.0.1:1",  # nothing listens there; unused under --assume-engine-down
            "--kernel-zmq", "tcp://127.0.0.1:%d" % kernel_port,
            "--run-root", os.path.join(scenario_dir, "run"),
            "--download-dir", os.path.join(scenario_dir, "downloads"),
            "--jobs-dir", config["jobs_dir"],
            "--job-budget", "60",
            "--poll-interval", "0.2",
            "--assume-engine-down",
        ]
        code = main(argv)
        report_path = os.path.join(scenario_dir, "run", "transfer_report.json")
        report = load_json_file(report_path) if os.path.isfile(report_path) else {}
        return code, report
    finally:
        server.shutdown()
        server.server_close()
        kernel.stop()


SELF_TEST_EXPECTATIONS = {
    "positive": {"exit": 0, "class": None},
    "missing_two_stage": {"exit": 1, "class": "legT3_two_stage_missing"},
    "conservation_broken": {"exit": 1, "class": "legT3_conservation"},
    "transferred_score_defect": {"exit": 1, "class": "legT4_transferred_score"},
}


def run_self_test(self_test_dir):
    """Fake-engine dry-run: every scenario must land on its expected exit
    code AND failure class; the positive scenario additionally asserts the
    W3/W4 observation values (done + conservation closed + W4 counts)."""
    os.makedirs(self_test_dir, exist_ok=True)
    results = []
    ok = True
    for scenario, expectation in SELF_TEST_EXPECTATIONS.items():
        started = time.time()
        code, report = run_scenario(scenario, self_test_dir)
        failure_class = report.get("failure_class")
        verdict = report.get("verdict")
        matched = code == expectation["exit"] and failure_class == expectation["class"]
        extra = {}
        if scenario == "positive" and code == 0:
            t3 = report.get("t3") or {}
            t4 = report.get("t4") or {}
            extra = {
                "conservation_closed": not (t3.get("conservation_violations") or []),
                "output_ins_notes": (t3.get("conservation_table") or {}).get("output_ins_notes"),
                "pass2_ins_note_count": t4.get("pass2_ins_note_count"),
                "pass2_vocal_rest_only": t4.get("pass2_vocal_rest_only"),
                "disclosure_missing": (report.get("t6") or {}).get("missing_markers"),
            }
            if extra["output_ins_notes"] != 12 or extra["pass2_ins_note_count"] != 12 \
                    or extra["pass2_vocal_rest_only"] is not True or extra["disclosure_missing"]:
                matched = False
        results.append({
            "scenario": scenario,
            "exit": code,
            "expected_exit": expectation["exit"],
            "failure_class": failure_class,
            "expected_class": expectation["class"],
            "verdict": verdict,
            "extra": extra,
            "seconds": round(time.time() - started, 2),
            "matched": matched,
        })
        print("%s: %s (exit=%s class=%s)" % ("ok" if matched else "MISMATCH", scenario, code, failure_class))
        ok = ok and matched
    summary = {
        "schema_version": "yue_transfer_selftest.v1",
        "self_test_dir": self_test_dir,
        "scenarios": results,
        "verdict": "PASS" if ok else "FAIL",
        "finished_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }
    with open(os.path.join(self_test_dir, "selftest_report.json"), "w", encoding="utf-8") as fh:
        json.dump(summary, fh, ensure_ascii=False, indent=1)
    print("YUE_TRANSFER_SELFTEST %s" % summary["verdict"])
    return 0 if ok else 1


def self_test_main(argv):
    parser = argparse.ArgumentParser()
    parser.add_argument("--self-test-dir", required=True,
                        help="directory for per-scenario artifacts (dry-run evidence)")
    args = parser.parse_args(argv)
    return run_self_test(args.self_test_dir)


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "--self-test":
        sys.exit(self_test_main(sys.argv[2:]))
    sys.exit(main(sys.argv[1:]))
