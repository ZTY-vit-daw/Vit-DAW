#!/usr/bin/env python3
"""613-B KERNEL-PLUGIN-STATE-1 zero-LLM kernel smoke: get_plugin_state /
set_plugin_state round trip on a live external instrument plugin.

The driver NEVER starts or stops the kernel: scripts/run_plugin_state_smoke.ps1
owns the stack berth (442 lease gate, port precheck, recents/workspace
snapshot+restore). This script only talks to the kernel ZMQ REQ face.

Wire format knowledge (ported from the lead 613 reference renders,
coord/runs/613-INSTRUMENT-PLUGIN-SELECTION-1/lead-renders/, verified against
kernel-written projects on 2026-12-03):
  - engine plugin node `state` property = juce::MemoryBlock::toBase64Encoding()
    ("<size>." + one char per 6 bits LSB-first, alphabet ".A-Za-z0-9+"; NOT
    RFC 4648, fromBase64Encoding returns false without the '.');
  - decoded chunk = JUCE copyXmlToBinary wrapper (magic + LE32 len + utf8 XML)
    around <VST3PluginState><IComponent>...</IComponent></VST3PluginState>;
  - IComponent text = toBase64Encoding of the JUCE VST2-compat wrapper
    ("VstW" header 16 | fxBank block 160 | processor chunk), the processor
    chunk again being magic + LE32 + plugin XML (+ JUCEPrivateData trailer);
  - fxBank has TWO length fields that must follow a patched chunk:
    byteSize (offset 20, big endian) and content.data.size (4 bytes right
    before the chunk, big endian) - the latter clamps the restored state.

Exit codes: 0 all assertions pass; 1 assertion failure; 2 kernel unreachable /
environment; 3 usage. --selftest runs the codec round-trip checks against a
kernel-written state attribute without connecting anywhere (zero-stack).
"""

from __future__ import annotations

import argparse
import array
import json
import math
import re
import struct
import sys
import time
import uuid
import wave
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

# Module-level guarded import: the ZMQ helpers below (make_socket /
# wait_for_kernel / vsp_hello) reference the GLOBAL name zmq. A run()-local
# import left them raising NameError, which the retry loop swallowed into a
# misleading "kernel did not answer" timeout (613-B hotfix, run_20261203_214418).
try:
    import zmq
except ImportError:  # --selftest stays import-clean without pyzmq; smoke mode exits 2
    zmq = None

CARD_ID = "613-B-KERNEL-PLUGIN-STATE-1"
CLIENT_ID = "smoke.plugin_state"
LOAD_WAIT_S = 3.0
SF_LOAD_WAIT_S = 2.5
RENDER_SETTLE_BYTES = 44
RENDER_POLL_S = 0.7
RENDER_TIMEOUT_S = 240.0
LONG_WAIT_MS = 120_000
# juicysfplugin 3.1.0 automatable bank/preset parameter ids discovered in the
# 613 lead run (REPORT section 1); only used as fallback when name discovery
# on the live parameter table fails.
FALLBACK_BANK_PARAM = "3016252"
FALLBACK_PRESET_PARAM = "1167385311"

# ---------------------------------------------------------------------------
# JUCE MemoryBlock base64 codec (ported verbatim from ref.craft_project.py)

JUCE_B64 = ".ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+"
VST2_HEADER_BYTES = 16
FXBANK_BLOCK_BYTES = 160
CHUNK_OFFSET = VST2_HEADER_BYTES + FXBANK_BLOCK_BYTES  # 176: processor chunk starts here
CHUNK_LEN_OFFSET = CHUNK_OFFSET + 4  # uint32 LE xml length right after the 4-byte magic
XML_OFFSET = CHUNK_OFFSET + 8  # xml text
BYTESIZE_FIELD_OFFSET = 20  # inside the fxBank block, after "CcnK"


def juce_b64_encode(data: bytes) -> str:
    """juce::MemoryBlock::toBase64Encoding(): decimal size, '.', then 6-bit groups LSB-first."""
    out = [str(len(data)), "."]
    num_chars = (len(data) * 8 + 5) // 6
    for i in range(num_chars):
        start = i * 6
        value = 0
        bits_so_far = 0
        byte = start >> 3
        offset = start & 7
        remaining = 6
        while remaining > 0 and byte < len(data):
            take = min(remaining, 8 - offset)
            mask = (0xFF >> (8 - take)) << offset
            value |= ((data[byte] & mask) >> offset) << bits_so_far
            bits_so_far += take
            remaining -= take
            byte += 1
            offset = 0
        out.append(JUCE_B64[value])
    return "".join(out)


def juce_b64_decode(text: str) -> bytes:
    size_s, _, body = text.partition(".")
    size = int(size_s)
    out = bytearray(size)
    for i, ch in enumerate(body):
        value = JUCE_B64.index(ch)
        start = i * 6
        bits_so_far = 0
        byte = start >> 3
        offset = start & 7
        remaining = 6
        while remaining > 0 and byte < size:
            take = min(remaining, 8 - offset)
            out[byte] |= ((value >> bits_so_far) & ((1 << take) - 1)) << offset
            bits_so_far += take
            remaining -= take
            byte += 1
            offset = 0
    return bytes(out)


def xml_escape(value: str) -> str:
    return value.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace('"', "&quot;")


# ---------------------------------------------------------------------------
# state layering / patching (ported from ref.craft_project.py; the patch here
# changes ONLY soundFont/path - the 613-B smoke must not touch bank/preset)


def state_layers(state_attr: str) -> dict:
    """Split a plugin `state` property value (JUCE b64) into its envelope layers."""
    outer = juce_b64_decode(state_attr)
    outer_len = struct.unpack("<I", outer[4:8])[0]
    host_xml = outer[8 : 8 + outer_len]
    outer_tail = outer[8 + outer_len :]
    comp = re.search(rb"<IComponent>([^<]*)</IComponent>", host_xml)
    if comp is None:
        raise ValueError("host state XML has no IComponent text")
    payload = juce_b64_decode(comp.group(1).decode("ascii"))
    inner_len = struct.unpack("<I", payload[CHUNK_LEN_OFFSET : CHUNK_LEN_OFFSET + 4])[0]
    return {
        "state_attr": state_attr,
        "outer_magic": outer[:4],
        "outer_tail": outer_tail,
        "host_xml": host_xml,
        "host_component_span": comp.span(1),
        "payload": payload,
        "inner_xml": payload[XML_OFFSET : XML_OFFSET + inner_len],
    }


def repack_state_attr(state_attr: str) -> str:
    """Rebuild the untouched state attribute byte-for-byte (self-check)."""
    layers = state_layers(state_attr)
    payload = layers["payload"]
    comp = layers["host_component_span"]
    new_host_xml = layers["host_xml"][: comp[0]] + juce_b64_encode(payload).encode("ascii") + layers["host_xml"][comp[1] :]
    outer = layers["outer_magic"] + struct.pack("<I", len(new_host_xml)) + new_host_xml + layers["outer_tail"]
    return juce_b64_encode(outer)


def _set_attr_once(source: str, name: str, value: str) -> str:
    pattern = re.compile(r'(?<![A-Za-z])' + re.escape(name) + r'="[^"]*"')
    if not pattern.search(source):
        raise ValueError(f"plugin state XML has no attribute {name}")
    # lambda replacement: a Windows path contains backslashes, which re.sub would read as escapes
    return pattern.sub(lambda _m: f'{name}="{value}"', source, count=1)


def patch_soundfont_path(state_attr: str, sf2_path: str) -> str:
    """Return a new engine `state` value with ONLY soundFont/path replaced.

    Both fxBank length fields (byteSize + content.data.size) are resynchronised
    to the patched chunk; every other envelope byte is preserved (ref method).
    """
    layers = state_layers(state_attr)
    payload = layers["payload"]
    if payload[:4] != b"VstW" or payload[16:20] != b"CcnK":
        raise ValueError("unexpected controller state layout (not a JUCE VST2-compat wrapper)")

    new_xml = _set_attr_once(layers["inner_xml"].decode("utf-8"), "path", xml_escape(sf2_path)).encode("utf-8")
    trailer = payload[XML_OFFSET + len(layers["inner_xml"]) :]
    chunk = payload[CHUNK_OFFSET:CHUNK_LEN_OFFSET] + struct.pack("<I", len(new_xml)) + new_xml + trailer
    head = bytearray(payload[:CHUNK_OFFSET])
    head[BYTESIZE_FIELD_OFFSET : BYTESIZE_FIELD_OFFSET + 4] = struct.pack(">I", CHUNK_OFFSET - BYTESIZE_FIELD_OFFSET - 4 + len(chunk))
    head[CHUNK_OFFSET - 4 : CHUNK_OFFSET] = struct.pack(">I", len(chunk))
    new_payload = bytes(head) + chunk

    comp = layers["host_component_span"]
    new_host_xml = layers["host_xml"][: comp[0]] + juce_b64_encode(new_payload).encode("ascii") + layers["host_xml"][comp[1] :]
    outer = layers["outer_magic"] + struct.pack("<I", len(new_host_xml)) + new_host_xml + layers["outer_tail"]
    return juce_b64_encode(outer)


def corrupt_outer_magic(state_attr: str) -> str:
    """Break the outer wrapper magic (bytes 0..4) leaving everything else intact.

    The kernel must still report ok (it does not validate plugin-internal
    formats); a well-behaved plugin refuses the block and keeps its state.
    """
    layers = state_layers(state_attr)
    outer = bytearray(juce_b64_decode(state_attr))
    outer[0:4] = b"XXXX"
    # rebuild through the layers so the host XML / component payload stay untouched
    comp = layers["host_component_span"]
    payload = layers["payload"]
    new_host_xml = layers["host_xml"][: comp[0]] + juce_b64_encode(payload).encode("ascii") + layers["host_xml"][comp[1] :]
    rebuilt = layers["outer_magic"] + struct.pack("<I", len(new_host_xml)) + new_host_xml + layers["outer_tail"]
    # only now swap the magic of the fully rebuilt outer block
    rebuilt = bytearray(rebuilt)
    rebuilt[0:4] = b"XXXX"
    return juce_b64_encode(bytes(rebuilt))


# ---------------------------------------------------------------------------
# SMF (format 0 writer, ported from ref.instrument_probe.py) + wav stats

def encode_vlq(value: int) -> bytes:
    out = [value & 0x7F]
    value >>= 7
    while value:
        out.append(0x80 | (value & 0x7F))
        value >>= 7
    return bytes(reversed(out))


def write_smf0(path: Path, ppq: int, events: list[tuple], *, tempo_bpm: float) -> int:
    kept = [e for e in events if e[0] == "ch"]
    kept.append(("meta", 0, 0x51, struct.pack(">I", int(round(60_000_000 / tempo_bpm)))[1:]))
    kept.sort(key=lambda e: (e[1], 1 if e[0] == "ch" and (e[2] & 0xF0) == 0x90 else 0))
    end_tick = max([e[1] for e in kept], default=0) + ppq
    body = bytearray()
    prev = 0

    def put(tick: int, raw: bytes) -> None:
        nonlocal prev
        body.extend(encode_vlq(tick - prev))
        body.extend(raw)
        prev = tick

    for event in kept:
        if event[0] == "meta":
            _, tick, meta_type, payload = event
            put(tick, bytes([0xFF, meta_type]) + encode_vlq(len(payload)) + payload)
        else:
            _, tick, status, d1, d2 = event
            put(tick, bytes([status, d1 & 0x7F, d2 & 0x7F]))
    put(end_tick, b"\xFF\x2F\x00")
    Path(path).write_bytes(b"MThd" + struct.pack(">IHHH", 6, 0, 1, ppq) + b"MTrk" + struct.pack(">I", len(body)) + bytes(body))
    return end_tick


def c_major_scale_events(ppq: int = 480) -> list[tuple]:
    """Do-re-mi-fa-sol-la-ti-do, quarter notes, channel 1 (self-generated, no lesson assets)."""
    pitches = [60, 62, 64, 65, 67, 69, 71, 72]
    events: list[tuple] = []
    for index, pitch in enumerate(pitches):
        on = index * ppq
        events.append(("ch", on, 0x90, pitch, 100))
        events.append(("ch", on + ppq - 20, 0x80, pitch, 0))
    return events


def wav_stats(path: Path) -> dict[str, Any]:
    with wave.open(str(path), "rb") as handle:
        channels, width, rate, frames = handle.getnchannels(), handle.getsampwidth(), handle.getframerate(), handle.getnframes()
        data = handle.readframes(frames)
    samples = array.array("h")
    samples.frombytes(data)
    if not samples:
        return {"duration_seconds": 0.0, "peak": 0.0, "rms": 0.0}
    peak = max(abs(s) for s in samples) / 32768.0
    rms = math.sqrt(sum(float(s) * s for s in samples) / len(samples)) / 32768.0
    return {
        "channels": channels,
        "sample_rate": rate,
        "duration_seconds": round(frames / rate, 3),
        "peak": round(peak, 4),
        "rms": round(rms, 5),
        "peak_dbfs": round(20 * math.log10(peak), 2) if peak > 0 else None,
        "rms_dbfs": round(20 * math.log10(rms), 2) if rms > 0 else None,
    }


# ---------------------------------------------------------------------------
# kernel ZMQ REQ face (ported from ref.instrument_probe.py; zmq imported lazily
# so --selftest stays import-clean without pyzmq)


def utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def new_id(prefix: str) -> str:
    return f"{prefix}_{uuid.uuid4().hex}"


def make_socket(ctx, url: str, timeout_ms: int):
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


def send_command(sock, payload: dict[str, Any]) -> dict[str, Any]:
    cmd = payload.get("cmd") or payload.get("type")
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


def vsp_envelope(session_id: str, payload: dict[str, Any], timeout_ms: int) -> dict[str, Any]:
    return {
        "vsp_version": "1.0",
        "schema": "vsp.command.request.v1",
        "message_id": new_id("msg"),
        "session_id": session_id,
        "client_id": CLIENT_ID,
        "role": "test",
        "channel": "command",
        "type": "command.request",
        "created_at": utc_now(),
        "trace_id": new_id("trace"),
        "request_id": new_id("req"),
        "transaction_id": new_id("tx"),
        "command_timeout_ms": timeout_ms,
        "payload": payload,
    }


def vsp_hello(sock, timeout_ms: int) -> str:
    reply = send_command(
        sock,
        {
            "vsp_version": "1.0",
            "schema": "vsp.session.hello.v1",
            "message_id": new_id("msg"),
            "session_id": "session_pending",
            "client_id": CLIENT_ID,
            "role": "test",
            "channel": "session",
            "type": "session.hello",
            "created_at": utc_now(),
            "trace_id": new_id("trace"),
            "payload": {
                "client_name": "plugin state smoke",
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


def wait_for_kernel(ctx, url: str, timeout_ms: int):
    deadline = time.time() + (timeout_ms / 1000.0)
    probe_ms = min(timeout_ms, 10_000)  # probe caps at 10 s; short callers (selftest) stay short
    last_error: Exception | None = None
    while time.time() < deadline:
        try:
            sock = make_socket(ctx, url, probe_ms)
            vsp_hello(sock, probe_ms)
            sock.close(linger=0)
            return make_socket(ctx, url, timeout_ms)
        except Exception as exc:  # noqa: BLE001 - retry until deadline
            last_error = exc
            time.sleep(0.5)
    raise RuntimeError(f"kernel did not answer on {url} before timeout: {last_error}")


def send_vsp_command(sock, session_id: str, command: str, args: dict[str, Any], timeout_ms: int) -> dict[str, Any]:
    reply = send_command(
        sock,
        vsp_envelope(session_id, {"command": "legacy.command", "legacy": {"cmd": command, "args": args}}, timeout_ms),
    )
    if reply.get("type") not in {"command.response", "command.error"}:
        raise RuntimeError(f"VSP {command} returned unexpected reply: {json.dumps(reply, ensure_ascii=False)[:1500]}")
    payload = reply.get("payload")
    if not isinstance(payload, dict):
        raise RuntimeError(f"VSP {command} payload missing: {json.dumps(reply, ensure_ascii=False)[:1500]}")
    if payload.get("legacy_command") != command:
        raise RuntimeError(f"VSP {command} mapped to unexpected command: {payload}")
    legacy_reply = payload.get("legacy_reply")
    if not isinstance(legacy_reply, dict):
        raise RuntimeError(f"VSP {command} legacy_reply missing: {json.dumps(reply, ensure_ascii=False)[:1500]}")
    return legacy_reply


def require(condition: bool, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def require_ok(label: str, reply: dict[str, Any]) -> dict[str, Any]:
    status = str(reply.get("status", "")).strip().lower()
    require(status in {"ok", "success", "completed"}, f"{label} failed: {json.dumps(reply, ensure_ascii=False)[:1500]}")
    return reply


def require_error(label: str, reply: dict[str, Any]) -> dict[str, Any]:
    status = str(reply.get("status", "")).strip().lower()
    require(status == "error", f"{label} expected status error, got: {json.dumps(reply, ensure_ascii=False)[:800]}")
    message = str(reply.get("message", ""))
    require(message.strip() != "", f"{label} error reply carries no message")
    return reply


def rows_of(value: Any) -> list[dict[str, Any]]:
    if isinstance(value, list):
        return [row for row in value if isinstance(row, dict)]
    return []


# ---------------------------------------------------------------------------
# smoke session


class Smoke:
    def __init__(self, sock, session_id: str, run_dir: Path, timeout_ms: int) -> None:
        self.sock = sock
        self.session_id = session_id
        self.run_dir = run_dir
        self.timeout_ms = timeout_ms
        self.log_path = run_dir / "commands.jsonl"
        self.checks: list[dict[str, Any]] = []

    def cmd(self, name: str, args: dict[str, Any], *, timeout_ms: int | None = None, ok: bool = True) -> dict[str, Any]:
        wait = timeout_ms or self.timeout_ms
        merged = dict(args)
        merged["command_timeout_ms"] = wait
        reply = send_vsp_command(self.sock, self.session_id, name, merged, wait + 5000)
        row = {
            "t": utc_now(),
            "cmd": name,
            "args": {k: v for k, v in merged.items() if k != "command_timeout_ms"},
            "status": reply.get("status"),
            "message": reply.get("message"),
        }
        if name == "set_plugin_state":
            row["args"]["state_base64"] = f"<{len(str(args.get('state_base64', '')))} chars omitted>"
        with self.log_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(row, ensure_ascii=False) + "\n")
        if ok:
            require_ok(name, reply)
        return reply

    def check(self, label: str, condition: bool, detail: str = "") -> None:
        self.checks.append({"label": label, "pass": bool(condition), "detail": detail[:500]})
        print(f"[{'PASS' if condition else 'FAIL'}] {label}" + (f" - {detail[:300]}" if not condition else ""), flush=True)
        require(condition, f"assertion failed: {label}" + (f" ({detail[:500]})" if detail else ""))

    def first_program_name(self, plugin_id: str, tag: str) -> str:
        reply = self.cmd("plugin_list_programs", {"plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS, ok=False)
        (self.run_dir / f"programs_{tag}.json").write_text(json.dumps(reply, ensure_ascii=False, indent=1), encoding="utf-8")
        names: list[str] = []
        for key in ("programs", "program_names", "names"):
            value = reply.get(key)
            if isinstance(value, list):
                names = [row.get("name") if isinstance(row, dict) else row for row in value]
                break
        require_ok("plugin_list_programs", reply)
        return str(names[0]) if names else ""


def run(args) -> int:
    if zmq is None:
        print("pip install pyzmq", file=sys.stderr)
        return 2

    run_dir = Path(args.run_dir)
    run_dir.mkdir(parents=True, exist_ok=True)
    sf2_abs = str(Path(args.sf2).resolve())
    plugin_abs = str(Path(args.plugin).resolve())
    midi_path = run_dir / "c_major_scale.mid"
    wav_path = run_dir / "render.wav"
    persist_path = run_dir / "persist_roundtrip.vit"
    summary: dict[str, Any] = {
        "schema_version": "plugin_state_smoke.v1",
        "card": CARD_ID,
        "started": utc_now(),
        "plugin_path": plugin_abs,
        "sf2_path": sf2_abs,
        "checks": [],
    }

    try:
        sock = wait_for_kernel(zmq.Context.instance(), args.url, args.timeout_ms)
    except Exception as exc:  # noqa: BLE001
        print(f"ENV FAILURE: kernel unreachable: {exc}", file=sys.stderr)
        summary["fatal"] = f"kernel unreachable: {exc}"
        summary["finished"] = utc_now()
        (run_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
        return 2

    session_id = vsp_hello(sock, args.timeout_ms)
    smoke = Smoke(sock, session_id, run_dir, args.timeout_ms)
    code = 0
    try:
        # -- assertion 1: project skeleton + plugin instance by path
        smoke.cmd("new_project", {})
        track_id = str(smoke.cmd("add_track", {}).get("track_id") or "")
        require(track_id != "", "add_track returned no track_id")
        smoke.cmd("rename_track", {"track_id": track_id, "name": "smoke613b"})
        write_smf0(midi_path, 480, c_major_scale_events(), tempo_bpm=110.0)
        smoke.cmd("import_midi_to_track", {"track_id": track_id, "file_path": str(midi_path.resolve()), "start_time_beats": 0.0}, timeout_ms=LONG_WAIT_MS)
        inst = smoke.cmd("instantiate_plugin", {"track_id": track_id, "plugin_path": plugin_abs}, timeout_ms=LONG_WAIT_MS)
        plugin_id = str(inst.get("plugin_id") or inst.get("plugin_item_id") or "")
        require(plugin_id != "", "instantiate_plugin returned no plugin_id")
        smoke.check("1. project + plugin instance", True, f"track={track_id} plugin={plugin_id}")
        time.sleep(LOAD_WAIT_S)

        # -- assertion 2: negative control - factory program names, no soundfont
        first = smoke.first_program_name(plugin_id, "before")
        smoke.check("2. programs before = Preset N (no soundfont)", re.fullmatch(r"Preset \d+", first) is not None, f"first={first!r}")

        # -- assertion 3: get_plugin_state returns a decodable state block
        got = smoke.cmd("get_plugin_state", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
        state_before = str(got.get("state_base64") or "")
        require(state_before != "", "get_plugin_state returned an empty state_base64")
        require(str(got.get("state_encoding")) == "juce-memoryblock-base64", f"unexpected state_encoding: {got.get('state_encoding')}")
        layers = state_layers(state_before)
        inner_text = layers["inner_xml"].decode("utf-8", errors="replace")
        (run_dir / "state_before.txt").write_text(state_before, encoding="utf-8")
        smoke.check(
            "3. get_plugin_state non-empty + decodes to plugin XML with empty soundFont path",
            b'<soundFont path=""' in layers["inner_xml"],
            f"size_bytes={got.get('size_bytes')} inner_xml_has_soundFont={b'soundFont' in layers['inner_xml']}",
        )

        # -- assertion 4: patch ONLY soundFont/path, apply via set_plugin_state
        patched = patch_soundfont_path(state_before, sf2_abs)
        (run_dir / "state_patched.txt").write_text(patched, encoding="utf-8")
        set_reply = smoke.cmd("set_plugin_state", {"track_id": track_id, "plugin_id": plugin_id, "state_base64": patched}, timeout_ms=LONG_WAIT_MS)
        bytes_applied = set_reply.get("bytes_applied")
        readback_size = set_reply.get("readback_size_bytes")
        decoded_patched = juce_b64_decode(patched)
        smoke.check(
            "4. set_plugin_state ok with bytes_applied/readback",
            bytes_applied == len(decoded_patched) and readback_size is not None,
            f"bytes_applied={bytes_applied} (patched decode={len(decoded_patched)}) readback_size_bytes={readback_size}",
        )
        time.sleep(SF_LOAD_WAIT_S)

        # -- assertion 5: readback carries the path; programs become real names
        got2 = smoke.cmd("get_plugin_state", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS)
        state_after = str(got2.get("state_base64") or "")
        (run_dir / "state_after_set.txt").write_text(state_after, encoding="utf-8")
        inner_after = state_layers(state_after)["inner_xml"].decode("utf-8", errors="replace")
        path_seen = sf2_abs in inner_after or xml_escape(sf2_abs) in inner_after
        first_after = smoke.first_program_name(plugin_id, "after")
        smoke.check(
            "5. readback contains sf2 path + first program is Grand Piano",
            path_seen and first_after == "Grand Piano",
            f"path_seen={path_seen} first={first_after!r}",
        )

        # -- assertion 6: bank/preset 0 via parameters + audible render
        params = rows_of(smoke.cmd("get_plugin_parameters", {"track_id": track_id, "plugin_id": plugin_id}, timeout_ms=LONG_WAIT_MS).get("parameters"))
        (run_dir / "plugin_parameters.json").write_text(json.dumps(params, ensure_ascii=False, indent=1), encoding="utf-8")

        def find_param(pattern: str) -> str:
            regex = re.compile(pattern, re.IGNORECASE)
            for row in params:
                if regex.search(str(row.get("name", ""))):
                    return str(row.get("param_id") or row.get("id") or "")
            return ""

        bank_param = find_param(r"^bank\b|bank\s*(select|number|id)?\s*$") or FALLBACK_BANK_PARAM
        preset_param = find_param(r"program|preset") or FALLBACK_PRESET_PARAM

        def set_param(param_id: str, *, value_text: str, normalized: float) -> None:
            reply = smoke.cmd("set_plugin_param", {"track_id": track_id, "plugin_id": plugin_id, "param_id": param_id, "confirmed": True, "value_text": value_text}, ok=False)
            status = str(reply.get("status", "")).strip().lower()
            if status not in {"ok", "success", "completed"}:
                smoke.cmd("set_plugin_param", {"track_id": track_id, "plugin_id": plugin_id, "param_id": param_id, "confirmed": True, "normalized_value": normalized})

        set_param(bank_param, value_text="0", normalized=0.0 / 128.0)
        set_param(preset_param, value_text="0", normalized=0.0 / 127.0)
        time.sleep(0.5)
        if wav_path.exists():
            wav_path.unlink()
        smoke.cmd("start_render", {"file_path": str(wav_path), "bit_depth": 16}, timeout_ms=LONG_WAIT_MS)
        deadline = time.time() + RENDER_TIMEOUT_S
        last_size = -1
        stable = False
        while time.time() < deadline:
            time.sleep(RENDER_POLL_S)
            size = wav_path.stat().st_size if wav_path.exists() else 0
            if size > RENDER_SETTLE_BYTES and size == last_size:
                stable = True
                break
            last_size = size
        require(stable, f"render did not settle: {wav_path.name}")
        stats = wav_stats(wav_path)
        summary["render_stats"] = stats
        peak_dbfs = stats.get("peak_dbfs")
        smoke.check(
            "6. bank/preset 0 render peak > -60 dBFS",
            peak_dbfs is not None and peak_dbfs > -60.0,
            f"peak_dbfs={peak_dbfs} stats={stats}",
        )

        # -- assertion 7: persistence round trip through the kernel's own save
        smoke.cmd("save_as_project", {"file_path": str(persist_path)}, timeout_ms=LONG_WAIT_MS)
        smoke.cmd("new_project", {})
        smoke.cmd("open_project", {"file_path": str(persist_path)}, timeout_ms=LONG_WAIT_MS)
        time.sleep(LOAD_WAIT_S)
        listed = rows_of(smoke.cmd("list_tracks", {}).get("tracks"))
        target = next((t for t in listed if str(t.get("name", "")) == "smoke613b"), None)
        require(target is not None, f"track smoke613b not found after reopen: {json.dumps(listed, ensure_ascii=False)[:600]}")
        reopened_track = str(target.get("track_id") or target.get("id") or "")
        plugins = rows_of(target.get("plugins"))
        ext = next((q for q in plugins if "juicy" in json.dumps(q, ensure_ascii=False).lower()), None)
        if ext is None:
            ext = next((q for q in plugins if str(q.get("type", "")).lower() in ("vst", "external", "vst3", "externalplugin")), None)
        require(ext is not None, f"external plugin not found on reopened track: {json.dumps(plugins, ensure_ascii=False)[:600]}")
        reopened_plugin = str(ext.get("plugin_id") or ext.get("plugin_item_id") or ext.get("id") or "")
        first_reopened = smoke.first_program_name(reopened_plugin, "reopened")
        smoke.check(
            "7. save/new/open round trip keeps Grand Piano",
            first_reopened == "Grand Piano",
            f"reopened plugin={reopened_plugin} first={first_reopened!r}",
        )

        # -- assertion 8: no-op branch - corrupted outer magic must not half-apply
        pre = str(smoke.cmd("get_plugin_state", {"track_id": reopened_track, "plugin_id": reopened_plugin}, timeout_ms=LONG_WAIT_MS).get("state_base64") or "")
        corrupted = corrupt_outer_magic(pre)
        (run_dir / "state_corrupted.txt").write_text(corrupted, encoding="utf-8")
        noop = smoke.cmd("set_plugin_state", {"track_id": reopened_track, "plugin_id": reopened_plugin, "state_base64": corrupted}, timeout_ms=LONG_WAIT_MS)
        require_ok("set_plugin_state(corrupted)", noop)
        post = str(smoke.cmd("get_plugin_state", {"track_id": reopened_track, "plugin_id": reopened_plugin}, timeout_ms=LONG_WAIT_MS).get("state_base64") or "")
        (run_dir / "state_after_noop.txt").write_text(post, encoding="utf-8")
        smoke.check(
            "8. corrupted block: kernel ok, state unchanged char-for-char",
            post == pre,
            f"reply_status={noop.get('status')} bytes_applied={noop.get('bytes_applied')} readback_size={noop.get('readback_size_bytes')} identical={post == pre}",
        )

        # -- assertion 9: rejection branches
        r_empty = smoke.cmd("set_plugin_state", {"track_id": reopened_track, "plugin_id": reopened_plugin, "state_base64": ""}, timeout_ms=LONG_WAIT_MS, ok=False)
        require_error("empty state_base64", r_empty)
        r_b64 = smoke.cmd("set_plugin_state", {"track_id": reopened_track, "plugin_id": reopened_plugin, "state_base64": "SGVsbG8="}, timeout_ms=LONG_WAIT_MS, ok=False)  # RFC 4648, no '.'
        require_error("rfc4648 state_base64", r_b64)
        r_unknown = smoke.cmd("set_plugin_state", {"track_id": reopened_track, "plugin_id": "999999", "state_base64": pre}, timeout_ms=LONG_WAIT_MS, ok=False)
        require_error("unknown plugin_id", r_unknown)
        smoke.check("9. rejection branches (empty / non-JUCE-base64 / unknown plugin)", True)

        # -- assertion 10 (hygiene proofs) belongs to the ps1 wrapper (finally block)
        smoke.check("10. (hygiene handled by run_plugin_state_smoke.ps1 teardown)", True)
    except Exception as exc:  # noqa: BLE001
        smoke.checks.append({"label": "fatal", "pass": False, "detail": str(exc)[:1500]})
        summary["fatal"] = str(exc)[:1500]
        code = 1
        print(f"FAIL {exc}", flush=True)
    finally:
        summary["finished"] = utc_now()
        summary["checks"] = smoke.checks
        summary["passed"] = sum(1 for c in smoke.checks if c["pass"])
        summary["failed"] = sum(1 for c in smoke.checks if not c["pass"])
        (run_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
        sock.close(linger=0)
        print(f"RESULT passed={summary['passed']} failed={summary['failed']}", flush=True)
    return code


# ---------------------------------------------------------------------------
# zero-stack selftest: codec round trip against a kernel-written state attr


def extract_state_attr(text: str) -> str:
    match = re.search(r'\bstate="([^"]*)"', text)
    if match is None:
        raise ValueError("reference file has no plugin state attribute")
    return match.group(1)


def selftest(args) -> int:
    reference = Path(args.reference_state)
    if not reference.is_file():
        print(f"usage: --reference-state not found: {reference}", file=sys.stderr)
        return 3
    state_attr = extract_state_attr(reference.read_text(encoding="utf-8"))
    failures: list[str] = []

    def check(label: str, condition: bool, detail: str = "") -> None:
        print(f"[{'PASS' if condition else 'FAIL'}] selftest: {label}" + (f" - {detail}" if not condition else ""), flush=True)
        if not condition:
            failures.append(label)

    # codec round trip on the real attribute (encode(decode(x)) == x)
    check("juce_b64 round trip on state attr", juce_b64_encode(juce_b64_decode(state_attr)) == state_attr)
    # full envelope repack must reproduce the kernel-written attribute char-for-char
    check("state attr repack identical", repack_state_attr(state_attr) == state_attr)
    layers = state_layers(state_attr)
    payload = layers["payload"]
    check("wrapper layout VstW/CcnK", payload[:4] == b"VstW" and payload[16:20] == b"CcnK")
    check("IComponent round trip", juce_b64_encode(payload) == layers["host_xml"][layers["host_component_span"][0] : layers["host_component_span"][1]].decode("ascii"))
    # soundfont patch: only the path attribute changes; structure stays decodable
    demo_path = "D:/demo/path with space/GeneralUser-GS.sf2"
    patched = patch_soundfont_path(state_attr, demo_path)
    patched_inner = state_layers(patched)["inner_xml"].decode("utf-8", errors="replace")
    original_inner = layers["inner_xml"].decode("utf-8", errors="replace")
    check("patch decodes back", True)
    check("patched inner xml carries escaped path", xml_escape(demo_path) in patched_inner, patched_inner[:300])
    strip_path = lambda s: re.sub(r'path="[^"]*"', 'path=""', s)  # noqa: E731
    check("patch touches only soundFont/path", strip_path(patched_inner) == strip_path(original_inner), f"stripped diff: {strip_path(patched_inner)[:200]!r} vs {strip_path(original_inner)[:200]!r}")
    # corrupt outer magic: decodable, magic flipped, rest of the outer block intact
    corrupted = corrupt_outer_magic(state_attr)
    corrupted_bytes = juce_b64_decode(corrupted)
    original_bytes = juce_b64_decode(state_attr)
    check(
        "corrupt_outer_magic flips only bytes 0..4",
        corrupted_bytes[0:4] == b"XXXX" and corrupted_bytes[4:] == original_bytes[4:],
    )
    # 613-B hotfix regression guard (run_20261203_214418): every zmq helper must
    # resolve the global module-level name. Against a certainly-unreachable
    # endpoint the probe must surface as a timeout-style RuntimeError carrying
    # the underlying error - never a bare NameError ("name 'zmq' is not defined").
    if zmq is None:
        print("[SKIP] selftest: pyzmq not installed; wait_for_kernel unreachable probe not exercised (install pyzmq to cover it)", flush=True)
    else:
        try:
            wait_for_kernel(zmq.Context.instance(), "tcp://127.0.0.1:1", 400)
            check("wait_for_kernel unreachable endpoint", False, "no exception raised")
        except NameError as exc:
            check("wait_for_kernel unreachable endpoint", False, f"NameError leaked: {exc}")
        except RuntimeError as exc:
            check("wait_for_kernel unreachable endpoint", "NameError" not in str(exc), f"RuntimeError payload mentions NameError: {exc}")
        except Exception as exc:  # noqa: BLE001 - anything else is a regression too
            check("wait_for_kernel unreachable endpoint", False, f"{type(exc).__name__}: {exc}")
    print(f"SELFTEST {'PASS' if not failures else 'FAIL'} failures={len(failures)}", flush=True)
    return 0 if not failures else 1


def main() -> int:
    parser = argparse.ArgumentParser(description=f"{CARD_ID}: get/set_plugin_state kernel smoke (zero LLM)")
    parser.add_argument("--url", default="tcp://127.0.0.1:5555")
    parser.add_argument("--run-dir", default="", help="artifact directory for this run (required in smoke mode)")
    parser.add_argument("--plugin", default="", help="path to the instrument .vst3 (required in smoke mode)")
    parser.add_argument("--sf2", default="", help="path to the soundfont (required in smoke mode)")
    parser.add_argument("--timeout-ms", type=int, default=60_000)
    parser.add_argument("--selftest", action="store_true", help="zero-stack codec self-check against --reference-state (no kernel)")
    parser.add_argument(
        "--reference-state",
        default=str(Path(__file__).resolve().parents[1] / "coord" / "runs" / "613-INSTRUMENT-PLUGIN-SELECTION-1" / "lead-renders" / "probe_full.crafted.doremi.xml"),
        help="kernel-written project XML whose plugin state attribute the selftest must repack identically",
    )
    args = parser.parse_args()

    if args.selftest:
        return selftest(args)

    missing = [name for name in ("run_dir", "plugin", "sf2") if not getattr(args, name)]
    if missing:
        print(f"usage: smoke mode requires --run-dir/--plugin/--sf2 (missing: {', '.join(missing)})", file=sys.stderr)
        return 3
    return run(args)


if __name__ == "__main__":
    sys.exit(main())
