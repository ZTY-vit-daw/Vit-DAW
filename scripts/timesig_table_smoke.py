#!/usr/bin/env python3
"""Smoke-test the kernel time-signature TABLE command face (METER-TIMESIG-TABLE-STACK-1, card 504).

Device leg for card 504 (M-5). Shape mirrors scripts/timesig_smoke.py verbatim
(kernel ZMQ REQ face direct — VSP hello then legacy command envelopes; no
agent HTTP, no LLM, no chat). The production face under test is card 485's
set_time_signature_table (merged 512b3609; ctest 18/18) — this device checks
the same contract on a REAL kernel process.

Legs (against the live kernel, per card 504 assertion list):

TT1. set_time_signature_table {entries: [{start_bar:1, 2/4}, {start_bar:2,
     3/4}, {start_bar:3, 2/4}]} -> ok reply; get_project_state
     music_context.time_signatures reads back all three rows entry-by-entry
     (start_bar 1/2/3, numerator/denominator pairs 2/4, 3/4, 2/4) with
     on_bar_line true on every row (command-set points land on whole beats).
TT2. Idempotency: set the SAME table a second time -> readback unchanged
     (deep equality with the TT1 readback).
TT3. Fail-closed counter-examples on the live face; after EVERY rejection the
     table readback must be byte-identical to the TT1 baseline (zero writes).
     Each case pins the verbatim kernel rejection reason (485 validator):
       first_bar_not_1        -> "first entry start_bar must be 1"
       bars_not_increasing    -> "start_bar values must be strictly increasing"
       zero_numerator         -> "time signature values must be integers in 1..64"
       denominator_65         -> "time signature values must be integers in 1..64"
       non_integer_numerator  -> "requires an integer numerator field"
       fractional_beat_start  -> E8 precedent (485 R2): {1: 7/8, 2: 4/4} puts
                                 entry 2 at beat 3.5; rejection names the
                                 entry and the beat ("starts at beat").
TT4. Persistence round-trip: save_project to a run-dir .vit file ->
     open_project the same file -> music_context.time_signatures identical to
     the TT1 baseline, row by row (start_bar / numerator / denominator /
     on_bar_line).
TT5. Legacy default: new_project without any table field discloses a
     single-element 4/4 table (start_bar 1, on_bar_line true) — the
     zero-change behaviour old projects (no table fields) rely on.

Exit 0 iff every assertion holds. Deterministic leg: no LLM, no chat.

Zero-stack device self-checks (card 504 leg 1): python -m py_compile and
--help only; the kernel is contacted only in the supervisor's real-stack leg
(-TimesigTableSmoke). Real-stack discipline (PC-RUNTIME-STACK lease, recents
snapshot/restore per AGENTS §10, run artifacts per AGENTS §9) is owned by the
caller in dev_agent_smoke.ps1; this script only talks to --url.
"""

from __future__ import annotations

import argparse
import json
import sys
import time
import uuid
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

try:
    import zmq
except ImportError:
    print("pip install pyzmq", file=sys.stderr)
    sys.exit(1)


def make_socket(ctx: zmq.Context, url: str, timeout_ms: int) -> zmq.Socket:
    sock = ctx.socket(zmq.REQ)
    sock.setsockopt(zmq.LINGER, 0)
    sock.setsockopt(zmq.RCVTIMEO, timeout_ms)
    sock.setsockopt(zmq.SNDTIMEO, timeout_ms)
    if hasattr(zmq, "REQ_RELAXED"):
        sock.setsockopt(zmq.REQ_RELAXED, 1)
    if hasattr(zmq, "REQ_CORRELATE"):
        sock.setsockopt(zmq.REQ_CORRELATE, 1)
    sock.connect(url)
    return sock


def send_command(sock: zmq.Socket, payload: dict[str, Any]) -> dict[str, Any]:
    cmd = payload.get("cmd")
    sock.send_string(json.dumps(payload, ensure_ascii=False))
    raw = sock.recv()
    if isinstance(raw, bytes):
        raw = raw.decode("utf-8", errors="replace")
    try:
        reply = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise RuntimeError(f"invalid JSON reply for {cmd}: {raw[:1000]!r}") from exc
    if not isinstance(reply, dict):
        raise RuntimeError(f"non-object reply for {cmd}: {reply!r}")
    return reply


def utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def new_id(prefix: str) -> str:
    return f"{prefix}_{uuid.uuid4().hex}"


def vsp_envelope(
    session_id: str,
    payload: dict[str, Any],
    timeout_ms: int,
    *,
    channel: str = "command",
    message_type: str = "command.request",
    schema: str = "vsp.command.request.v1",
) -> dict[str, Any]:
    return {
        "vsp_version": "1.0",
        "schema": schema,
        "message_id": new_id("msg"),
        "session_id": session_id,
        "client_id": "smoke.timesig_table",
        "role": "test",
        "channel": channel,
        "type": message_type,
        "created_at": utc_now(),
        "trace_id": new_id("trace"),
        "request_id": new_id("req"),
        "transaction_id": new_id("tx"),
        "command_timeout_ms": timeout_ms,
        "payload": payload,
    }


def vsp_hello(sock: zmq.Socket, timeout_ms: int) -> str:
    reply = send_command(
        sock,
        {
            "vsp_version": "1.0",
            "schema": "vsp.session.hello.v1",
            "message_id": new_id("msg"),
            "session_id": "session_pending",
            "client_id": "smoke.timesig_table",
            "role": "test",
            "channel": "session",
            "type": "session.hello",
            "created_at": utc_now(),
            "trace_id": new_id("trace"),
            "payload": {
                "client_name": "Time signature table smoke",
                "client_version": "0.1.0",
                "protocol_min": "1.0",
                "protocol_max": "1.0",
                "wants": ["command.request", "project.read"],
                "transport_bindings": ["legacy.zmq_reqrep"],
            },
            "command_timeout_ms": timeout_ms,
        },
    )
    if reply.get("type") != "session.hello_ack":
        raise RuntimeError(f"VSP hello failed: {reply}")
    session_id = str(reply.get("session_id") or "").strip()
    if not session_id:
        raise RuntimeError(f"VSP hello did not return session_id: {reply}")
    return session_id


def wait_for_kernel(ctx: zmq.Context, url: str, timeout_ms: int) -> zmq.Socket:
    deadline = time.time() + (timeout_ms / 1000.0)
    last_error: Exception | None = None
    while time.time() < deadline:
        try:
            sock = make_socket(ctx, url, timeout_ms=10_000)
            vsp_hello(sock, timeout_ms=10_000)
            sock.close(linger=0)
            return make_socket(ctx, url, timeout_ms)
        except Exception as exc:  # noqa: BLE001 - retry until deadline
            last_error = exc
            time.sleep(0.5)
    raise RuntimeError(f"kernel did not answer on {url} before timeout: {last_error}")


def send_vsp_command(sock: zmq.Socket, session_id: str, command: str, args: dict[str, Any], timeout_ms: int) -> dict[str, Any]:
    # Project-lifecycle and meter commands ride the legacy.command envelope
    # (same path as scripts/timesig_smoke.py — the kernel's canonical VSP map
    # covers automation./clip./marker. families). Inner legacy replies come
    # back as command.response (ok) or command.error (kernel-level rejection),
    # both carrying payload.legacy_reply; the caller asserts on that inner
    # reply.
    reply = send_command(
        sock,
        vsp_envelope(
            session_id,
            {"command": "legacy.command", "legacy": {"cmd": command, "args": args}},
            timeout_ms,
        ),
    )
    if reply.get("type") not in {"command.response", "command.error"}:
        raise RuntimeError(f"VSP {command} returned unexpected reply: {reply}")
    payload = reply.get("payload")
    if not isinstance(payload, dict):
        raise RuntimeError(f"VSP {command} payload missing: {reply}")
    if payload.get("legacy_command") != command:
        raise RuntimeError(f"VSP {command} mapped to unexpected legacy command: {payload}")
    legacy_reply = payload.get("legacy_reply")
    if not isinstance(legacy_reply, dict):
        raise RuntimeError(f"VSP {command} legacy_reply missing: {payload}")
    return legacy_reply


def require(condition: bool, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def require_ok(label: str, reply: dict[str, Any]) -> dict[str, Any]:
    status = str(reply.get("status", "")).strip().lower()
    require(status in {"ok", "success", "completed"}, f"{label} failed: {json.dumps(reply, ensure_ascii=False)}")
    return reply


def require_error(label: str, reply: dict[str, Any], message_pattern: str) -> dict[str, Any]:
    status = str(reply.get("status", "")).strip().lower()
    require(status == "error", f"{label} must be rejected fail-closed, got: {json.dumps(reply, ensure_ascii=False)}")
    message = str(reply.get("message") or "")
    require(message_pattern in message, f"{label} rejection reason mismatch: expected [{message_pattern}] got [{message}]")
    return reply


def music_context(sock: zmq.Socket, session_id: str, timeout_ms: int) -> dict[str, Any]:
    reply = require_ok("get_project_state", send_vsp_command(sock, session_id, "get_project_state", {}, timeout_ms))
    ctx = reply.get("music_context")
    require(isinstance(ctx, dict), f"music_context missing from get_project_state reply: {json.dumps(reply)[:2000]}")
    return ctx


def timesig_rows(ctx: dict[str, Any]) -> list[dict[str, Any]]:
    rows = ctx.get("time_signatures")
    require(isinstance(rows, list) and rows, f"music_context.time_signatures missing or empty: {json.dumps(ctx)[:2000]}")
    out: list[dict[str, Any]] = []
    for i, row in enumerate(rows):
        require(isinstance(row, dict), f"time_signatures[{i}] is not an object: {row!r}")
        out.append(
            {
                "start_bar": row.get("start_bar"),
                "numerator": row.get("numerator"),
                "denominator": row.get("denominator"),
                "on_bar_line": row.get("on_bar_line"),
            }
        )
    return out


def assert_table(label: str, ctx: dict[str, Any], expected: list[dict[str, int]]) -> list[dict[str, Any]]:
    rows = timesig_rows(ctx)
    require(
        len(rows) == len(expected),
        f"{label}: table size mismatch: expected {len(expected)} rows got {len(rows)} ({json.dumps(rows, ensure_ascii=False)})",
    )
    for i, (row, want) in enumerate(zip(rows, expected)):
        for key in ("start_bar", "numerator", "denominator"):
            require(
                row[key] == want[key],
                f"{label}: row {i} field {key} mismatch: expected {want[key]} got {row[key]!r} ({json.dumps(rows, ensure_ascii=False)})",
            )
        require(
            row["on_bar_line"] is True,
            f"{label}: row {i} on_bar_line must be true (command-set points land on whole beats), got {row['on_bar_line']!r}",
        )
    return rows


def entry(start_bar: int, numerator: int, denominator: int) -> dict[str, int]:
    return {"start_bar": start_bar, "numerator": numerator, "denominator": denominator}


def set_table(sock: zmq.Socket, session_id: str, entries: list[dict[str, int]], timeout_ms: int) -> dict[str, Any]:
    return send_vsp_command(sock, session_id, "set_time_signature_table", {"entries": entries}, timeout_ms)


def main() -> None:
    parser = argparse.ArgumentParser(description="METER-TIMESIG-TABLE-STACK-1 kernel time-signature table smoke")
    parser.add_argument("--url", default="tcp://127.0.0.1:5555", help="kernel ZMQ REQ endpoint")
    parser.add_argument("--output", required=True, help="summary JSON artifact path")
    parser.add_argument("--project-file", default="", help="run-dir .vit path for the save/reopen round trip")
    parser.add_argument("--timeout-ms", type=int, default=30_000)
    args = parser.parse_args()

    ctx = zmq.Context.instance()
    sock = wait_for_kernel(ctx, args.url, args.timeout_ms)
    session_id = vsp_hello(sock, args.timeout_ms)

    summary: dict[str, Any] = {
        "card": "METER-TIMESIG-TABLE-STACK-1",
        "leg": "timesig_table_smoke",
        "url": args.url,
        "started_at": utc_now(),
        "legs": {},
    }

    baseline_entries = [entry(1, 2, 4), entry(2, 3, 4), entry(3, 2, 4)]
    baseline_expected = [
        {"start_bar": 1, "numerator": 2, "denominator": 4},
        {"start_bar": 2, "numerator": 3, "denominator": 4},
        {"start_bar": 3, "numerator": 2, "denominator": 4},
    ]

    # TT1 — three-segment table set, entry-by-entry readback (on_bar_line all true).
    require_ok("new_project", send_vsp_command(sock, session_id, "new_project", {}, args.timeout_ms))
    reply = require_ok("set_time_signature_table", set_table(sock, session_id, baseline_entries, args.timeout_ms))
    require(int(reply.get("time_sig_setting_count", -1)) == 3, f"TT1 reply time_sig_setting_count mismatch: {json.dumps(reply)[:1000]}")
    t1_rows = assert_table("TT1 music_context", music_context(sock, session_id, args.timeout_ms), baseline_expected)
    summary["legs"]["TT1_set_table"] = {"rows": t1_rows}
    print("[TT1] set_time_signature_table {1:2/4, 2:3/4, 3:2/4} ok — readback entry-by-entry, on_bar_line all true")

    # TT2 — idempotency: same table twice, readback unchanged.
    require_ok("set_time_signature_table (repeat)", set_table(sock, session_id, baseline_entries, args.timeout_ms))
    t2_rows = assert_table("TT2 music_context", music_context(sock, session_id, args.timeout_ms), baseline_expected)
    require(t2_rows == t1_rows, f"TT2 idempotency broken: readback changed after re-set ({json.dumps(t2_rows, ensure_ascii=False)})")
    summary["legs"]["TT2_idempotent"] = {"rows": t2_rows}
    print("[TT2] same table set twice — readback unchanged (idempotent)")

    # TT3 — fail-closed counter-examples; the table must stay at the TT1
    # baseline after every rejection (each case pins the verbatim 485 reason).
    counter_examples = {
        "first_bar_not_1": ([entry(2, 3, 4), entry(4, 2, 4)], "first entry start_bar must be 1"),
        "bars_not_increasing": ([entry(1, 2, 4), entry(1, 3, 4)], "start_bar values must be strictly increasing"),
        "zero_numerator": ([entry(1, 0, 4)], "time signature values must be integers in 1..64"),
        "denominator_65": ([entry(1, 2, 65)], "time signature values must be integers in 1..64"),
        "non_integer_numerator": ([{"start_bar": 1, "numerator": "3", "denominator": 4}], "requires an integer numerator field"),
        # E8 precedent (485 R2): a 7/8 first bar puts entry 2 at beat 3.5.
        "fractional_beat_start": ([entry(1, 7, 8), entry(2, 4, 4)], "starts at beat"),
    }
    t3_rows: dict[str, Any] = {}
    for name, (entries, reason_pattern) in counter_examples.items():
        reply = set_table(sock, session_id, entries, args.timeout_ms)
        require_error(f"TT3 {name}", reply, reason_pattern)
        untouched = assert_table(f"TT3 {name} untouched", music_context(sock, session_id, args.timeout_ms), baseline_expected)
        require(untouched == t1_rows, f"TT3 {name} mutated the table despite rejection ({json.dumps(untouched, ensure_ascii=False)})")
        t3_rows[name] = {"rejected": True, "message": str(reply.get("message") or "")}
        print(f"[TT3] {name} rejected fail-closed — table unchanged")
    summary["legs"]["TT3_fail_closed"] = t3_rows

    # TT4 — persistence round trip through real kernel save/open.
    require(args.project_file, "TT4 requires --project-file (run-dir .vit path)")
    project_path = str(Path(args.project_file).resolve())
    require_ok("save_project", send_vsp_command(sock, session_id, "save_project", {"file_path": project_path}, args.timeout_ms))
    require(Path(project_path).is_file(), f"TT4 saved project file missing: {project_path}")
    require_ok("open_project", send_vsp_command(sock, session_id, "open_project", {"file_path": project_path}, args.timeout_ms))
    t4_rows = assert_table("TT4 after reopen", music_context(sock, session_id, args.timeout_ms), baseline_expected)
    require(t4_rows == t1_rows, f"TT4 round trip mismatch: {json.dumps(t4_rows, ensure_ascii=False)}")
    summary["legs"]["TT4_save_reopen"] = {"project_file": project_path, "rows": t4_rows}
    print("[TT4] save -> reopen ok — table row-by-row identical (persistence round trip)")

    # TT5 — legacy default: new_project without any table field discloses a
    # single-element 4/4 table (old-project zero-change behaviour).
    require_ok("new_project default", send_vsp_command(sock, session_id, "new_project", {}, args.timeout_ms))
    t5_rows = assert_table("TT5 music_context", music_context(sock, session_id, args.timeout_ms), [{"start_bar": 1, "numerator": 4, "denominator": 4}])
    summary["legs"]["TT5_default_4_4"] = {"rows": t5_rows}
    print("[TT5] new_project without table field — single-element 4/4 disclosure (zero change)")

    summary["finished_at"] = utc_now()
    summary["result"] = "PASS"

    output_path = Path(args.output)
    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"VERDICT PASS (summary: {output_path})")


if __name__ == "__main__":
    main()
