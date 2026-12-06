#!/usr/bin/env python3
"""Composition-plan real-stack smoke + LLM tax device (PLAN-REALSTACK-TAX-1, card 501).

Assertion body for the dev_agent_smoke.ps1 -CompositionPlanSmoke switch.
Everything on the real stack goes through the AGENT's HTTP tool face
(POST /agent/invoke, src_template_smoke.py form) — NOT kernel ZMQ direct —
except two fixture operations the agent tool face cannot express today
(kernel new_project/save_project to create the run-dir project file, and
remove_clips for the stale-clip manipulation; both recorded as fixture ops).

Legs
----

A leg (default, zero-LLM deterministic, per card 501 target 2):
  A1 fixture   kernel new_project -> save_project to the run-dir .vit ->
               agent open_project (session + V2 agent store activation).
  A2 track     agent add_track -> capture track_id / track_name.
  A3 draft     agent save_score_draft (16 beats, two identical 8-beat halves)
               -> capture asset_id.
  A4 promote   agent promote_score_draft onto the track -> capture clip_id.
  A5 plan      agent save_composition_plan (rules 3-5 tiered, hooks 4) with
               TWO hook addressings of the same claim: hook_draft_repeat
               (draft scope) and hook_clip_repeat (clip scope) -> revision 1.
  A6 check     agent check_composition_plan -> all four hooks held AND
               hook_clip_repeat verdict == hook_draft_repeat verdict (R11).
  A7 stale     kernel remove_clips([clip_id]) -> re-promote the SAME draft to
               the same position (new clip id) -> check_composition_plan
               (hook_ids=[hook_clip_repeat]) -> verdict MUST be unverifiable
               with a non-empty reason (check-time re-parse cannot resolve the
               dead id) and MUST NOT be broken (T5 = a).
  A8 gate      agent set_time_signature_table (3 entries ->
               time_sig_setting_count=3) -> check hook_bars1_range (a
               range_bars-addressed clip hook) -> unverifiable with the
               multi-segment meter reason; NOT held/broken. Single-table
               restored afterwards. Boundary note: today's kernel command face
               cannot create a multi-TEMPO project (set_tempo rewrites tempo 0
               only), so the tempo_setting_count>1 gate branch is NOT
               exercisable by this device; the meter branch
               (time_sig_setting_count>1) exercises the same gate family and
               is what the card's "多段" gate assertion runs against.
  A9 reopen    agent save_project -> agent new_project (leave the project) ->
               agent open_project back -> load_composition_plan present with
               the same plan_id and every revision row state == "present"
               (snapshot tri-state).
  A10 refusenl agent save_composition_plan with substantively changed hooks
               and NO revision_note -> refused; plan.json file bytes
               unchanged (hash before/after).

Exit codes (fixed before execution, single run, no rerun):
  0 pass            A1-A10 all green + artifacts written
  2 environment     stack/transport failure (agent HTTP or kernel unreachable)
  4 face_defect     assertion failure (forensics hand-over; no domain verbs)

B leg (--b-leg, REAL LLM rounds, tax): per card 501 target 3-4 and contract
COMPOSITION-PLAN-CONTRACT-1 §10. Drives real conversation turns through
POST /agent/chat and produces composition_plan_tax.json
({run_id, head, attribution, plan_revisions_touched, steps[], totals}).

§8 running conventions (AGENTS §8 — declared BEFORE execution, not edited
afterwards):
  rounds          3 (one chat window per round, fresh project + conversation
                  id each round; no reruns inside the run).
  success         at least 2 of 3 rounds satisfy ALL of: plan saved (load
                  present) AND revised at least once (revision >= 2) AND a
                  check_composition_plan call observed in the round's agent
                  log delta AND at least one draft promoted onto a track
                  (>= 1 clip in kernel state).
  failure classes no_candidate (reply settled, no plan saved) /
                  capability_blocked (structured blocked face or authority
                  stop) / assertion_failure (round settled but post-round
                  verification failed) / crash (transport exception during
                  the round) / environment_interrupt (stack unreachable
                  before the round) — recorded per round, never merged.
  stop-loss       two CONSECUTIVE rounds failing at the same (phase, class)
                  breakpoint on the same code version -> stop the run there,
                  record stop_loss_hit, do not spend the remaining round.
  attribution     per-round token accounting is per TURN BOUNDARY (telemetry
                  rows carry no per-tool-call split): totals attach each LLM
                  call's usage to the round that owns its conversation_id and
                  the artifact pins attribution: "per-turn-approx" — no
                  fake per-call allocation.
  notes bytes     get_midi_clip_notes reply bytes are counted SEPARATELY from
                  LLM tokens. Agent-internal per-call reply sizes are not
                  exposed on the log face, so the device measures a
                  device-side readback of the round's promoted clip via the
                  same agent tool face and labels it clip_readback_proxy.
  tool byte gap   per-tool-call args_bytes/reply_bytes stay null for
                  LLM-driven calls (harness.invoke log lines carry names and
                  status only); tool NAMES + counts come from the round's
                  agent-log delta.

Real-stack discipline is owned by the caller (dev_agent_smoke.ps1 +
supervisor): PC-RUNTIME-STACK lease, recents/user-config isolation, fresh run
artifact dir, binary rebuild proof. This script only talks to --agent-http /
--kernel-zmq and reads the telemetry paths it is handed.

Zero-stack device self-checks (card 501 device leg): python -m py_compile,
--help, and --self-check (offline validation of the fixture geometry: draft
halves identical, hook windows inside the container, expected table entries
whole-beat, tax schema keys) — no kernel, no agent, no LLM.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
import sys
import time
import urllib.error
import urllib.request
import uuid
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

try:
    import zmq
except ImportError:  # pragma: no cover - only stack modes need zmq
    zmq = None  # type: ignore[assignment]

EXIT_PASS = 0
EXIT_ENV = 2
EXIT_DEFECT = 4

CHAT_TIMEOUT_SEC = 600.0
INVOKE_TIMEOUT_SEC = 120.0
FOLLOWUP_MAX = 8  # legB3: each confirmation needs approve + a continue turn

ATTRIBUTION = "per-turn-approx"
SOURCE = "composition_plan_smoke"

TRACK_NAME_EXPECT_PREFIX = "Track"

DRAFT_HALF_A = [
    {"pitch": 60, "start_beats": 0.0, "length_beats": 1.0},
    {"pitch": 64, "start_beats": 1.0, "length_beats": 1.0},
    {"pitch": 67, "start_beats": 2.0, "length_beats": 2.0},
    {"pitch": 64, "start_beats": 4.0, "length_beats": 1.0},
    {"pitch": 62, "start_beats": 5.0, "length_beats": 1.0},
    {"pitch": 60, "start_beats": 6.0, "length_beats": 2.0},
]
DRAFT_HALF_B = [
    {"pitch": n["pitch"], "start_beats": n["start_beats"] + 8.0, "length_beats": n["length_beats"]}
    for n in DRAFT_HALF_A
]
DRAFT_NOTES = DRAFT_HALF_A + DRAFT_HALF_B
CONTAINER_BEATS = 16.0

# Three-entry table for the A8 gate leg: bars 1-2 = 2/4 (beats 0..2),
# bars 3-4 = 3/4 (beats 2..5), bar 5.. = 2/4 (beat 5..). All entry starts
# land on whole beats (denominators divide 4) so the 485 whole-beat gate
# accepts it and time_sig_setting_count becomes 3.
GATE_TABLE = [
    {"start_bar": 1, "numerator": 2, "denominator": 4},
    {"start_bar": 3, "numerator": 3, "denominator": 4},
    {"start_bar": 5, "numerator": 2, "denominator": 4},
]
SINGLE_TABLE = [{"start_bar": 1, "numerator": 4, "denominator": 4}]

TAX_SCHEMA_KEYS = {"run_id", "head", "attribution", "plan_revisions_touched", "steps", "totals"}


def utcnow() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def rows_of(value: Any) -> List[Dict[str, Any]]:
    if isinstance(value, list):
        return [row for row in value if isinstance(row, dict)]
    return []


def post_json(base_url: str, path: str, payload: Dict[str, Any], timeout: float) -> Dict[str, Any]:
    request = urllib.request.Request(
        base_url.rstrip("/") + path,
        data=json.dumps(payload, ensure_ascii=False).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        try:
            parsed = json.loads(body)
            if isinstance(parsed, dict):
                return parsed
        except json.JSONDecodeError:
            pass
        raise RuntimeError(f"{path} returned HTTP {exc.code}: {body[:800]}") from exc


def http_json(method: str, url: str, timeout: float = 30.0) -> Dict[str, Any]:
    request = urllib.request.Request(url, method=method)
    with urllib.request.urlopen(request, timeout=timeout) as resp:
        return json.loads(resp.read().decode("utf-8"))


def agent_invoke(base_url: str, tool: str, args: Dict[str, Any], confirmed: bool = True,
                 timeout: float = INVOKE_TIMEOUT_SEC) -> Dict[str, Any]:
    """One /agent/invoke call (src_template_smoke.py form) with the one-shot
    requires_confirmation retry the precedent uses. Returns the full response;
    tool payload lives under response["result"]."""
    body = {"tool": tool, "command": dict(args), "source": SOURCE, "confirmed": confirmed}
    response = post_json(base_url, "/agent/invoke", body, timeout)
    if bool(response.get("requires_confirmation")) and not confirmed:
        body["confirmed"] = True
        response = post_json(base_url, "/agent/invoke", body, timeout)
    return response


def result_of(response: Dict[str, Any]) -> Dict[str, Any]:
    result = response.get("result")
    return result if isinstance(result, dict) else {}


def invoke_ok(base_url: str, tool: str, args: Dict[str, Any], label: str) -> Dict[str, Any]:
    response = agent_invoke(base_url, tool, args)
    status = str(response.get("status", "")).lower()
    if status != "ok":
        inner = result_of(response)
        inner_status = str(inner.get("status", "")).lower()
        if inner_status in {"ok", "success", "completed"}:
            return response
        raise RuntimeError(
            f"{label} ({tool}) failed: http_status={status} inner={inner_status} "
            f"error={str(response.get('error') or '')[:300]} inner_error={str(inner.get('error') or inner.get('message') or '')[:300]}"
        )
    return response


def zmq_command(url: str, payload: Dict[str, Any], timeout_ms: int = 60000) -> Dict[str, Any]:
    if zmq is None:
        raise RuntimeError("pyzmq not installed (pip install pyzmq)")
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


def zmq_ok(label: str, reply: Dict[str, Any]) -> Dict[str, Any]:
    status = str(reply.get("status", "")).lower()
    if status not in {"ok", "success", "completed"}:
        raise RuntimeError(f"{label} failed: {json.dumps(reply, ensure_ascii=False)[:400]}")
    return reply


def wait_agent_http(base_url: str, timeout_s: float) -> None:
    deadline = time.time() + timeout_s
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        try:
            health = http_json("GET", base_url.rstrip("/") + "/health", timeout=2.0)
            if str(health.get("status", "")).lower() in {"ok", "ready"}:
                return
            last_error = RuntimeError(f"health replied {health.get('status')!r}")
        except Exception as exc:  # noqa: BLE001 - smoke retry diagnostic.
            last_error = exc
        time.sleep(0.5)
    raise RuntimeError(f"agent HTTP did not become ready at {base_url}: {last_error}")


def wait_kernel_zmq(url: str, timeout_s: float) -> None:
    deadline = time.time() + timeout_s
    last_error: Optional[Exception] = None
    while time.time() < deadline:
        try:
            reply = zmq_command(url, {"cmd": "ping"}, timeout_ms=5000)
            if str(reply.get("status", "")).lower() in {"ok", "success"}:
                return
            last_error = RuntimeError(f"ping replied {reply.get('status')!r}")
        except Exception as exc:  # noqa: BLE001 - smoke retry diagnostic.
            last_error = exc
        time.sleep(0.5)
    raise RuntimeError(f"kernel did not answer ping on {url}: {last_error}")


def require(condition: bool, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def git_head() -> str:
    try:
        out = subprocess.run(
            ["git", "rev-parse", "HEAD"], capture_output=True, text=True, timeout=10
        )
        if out.returncode == 0:
            return out.stdout.strip()
    except Exception:  # noqa: BLE001 - head is best-effort tax metadata
        pass
    return "unknown"


# ---- B-leg evidence readers (telemetry / prompt render / agent log) --------


def read_jsonl(path: Optional[Path]) -> List[Dict[str, Any]]:
    if path is None or not path.exists():
        return []
    rows: List[Dict[str, Any]] = []
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
        line = line.strip()
        if not line:
            continue
        try:
            row = json.loads(line)
        except json.JSONDecodeError:
            continue
        if isinstance(row, dict):
            rows.append(row)
    return rows


def telemetry_for_conversation(telemetry_path: Optional[Path], conversation: str) -> Dict[str, Any]:
    """Per-conversation LLM call count + token sums (automation_llm_route
    precedent: conversation ids are unique per round, so a full-file scan
    filtered by id stays exact even when async rows land after the reply)."""
    rows = read_jsonl(telemetry_path)
    calls = 0
    input_tokens = 0
    output_tokens = 0
    for row in rows:
        if str(row.get("conversation_id") or "") != conversation:
            continue
        calls += 1
        usage = row.get("usage") or {}
        if isinstance(usage, dict):
            input_tokens += int(usage.get("input_tokens") or 0)
            output_tokens += int(usage.get("output_tokens") or 0)
    return {"llm_calls": calls, "llm_turns": calls, "input_tokens": input_tokens, "output_tokens": output_tokens}


def turns_for_conversation(prompt_render_path: Optional[Path], conversation: str) -> Dict[str, Any]:
    turns: List[int] = []
    for row in read_jsonl(prompt_render_path):
        if str(row.get("conversation_id") or "") != conversation:
            continue
        try:
            turns.append(int(row.get("turn")))
        except (TypeError, ValueError):
            continue
    return {"turn_records": len(turns), "max_turn": max(turns) if turns else 0}


HARNESS_INVOKE_RE = re.compile(r"harness\.invoke total_ms=\d+ tool=([A-Za-z0-9_.\-]+)")


def read_log_delta(path: Optional[Path], offset: int) -> Tuple[int, str]:
    if path is None or not path.exists():
        return offset, ""
    with path.open("r", encoding="utf-8", errors="replace") as handle:
        handle.seek(offset)
        text = handle.read()
    return path.stat().st_size, text


def tool_counts_from_log(log_text: str) -> List[Dict[str, Any]]:
    counts: Dict[str, int] = {}
    for match in HARNESS_INVOKE_RE.finditer(log_text):
        name = match.group(1)
        counts[name] = counts.get(name, 0) + 1
    return [{"tool": name, "count": count, "args_bytes": None, "reply_bytes": None} for name, count in counts.items()]


def tool_seen(log_text: str, tool: str) -> bool:
    return any(match.group(1) == tool for match in HARNESS_INVOKE_RE.finditer(log_text))


def has_confirm_card(resp: Dict[str, Any]) -> bool:
    interactions = resp.get("interaction_requests")
    if isinstance(interactions, list):
        for row in interactions:
            if isinstance(row, dict):
                kind = str(row.get("kind") or "").lower()
                status = str(row.get("status") or "").lower()
                if "confirm" in kind and status in ("waiting_for_user", "waiting_user", "pending_user", ""):
                    return True
    stop = str(resp.get("stop_reason") or "")
    if stop in ("needs_confirmation", "automation_choreo_awaiting_confirmation"):
        return True
    goal = str(resp.get("goal_status") or "")
    return goal in ("waiting_confirmation", "waiting_confirm")


def pending_interaction_ids(base_url: str) -> List[str]:
    """Waiting confirmation interactions on the live agent, via /agent/ui/state.

    legB2 forensics: the model's chat tool batch (save_score_draft + promote
    + ...) surfaces as a kind=confirmation interaction (ui_source=interaction,
    status=waiting_user) that is ONLY cleared by POST /agent/interaction/respond
    {interaction_id, decision:"approve"} — a free-text "继续，确认执行" chat
    message does NOT approve it; it opens a NEW goal instead. This helper
    models the user clicking the primary "确认执行" button.
    """
    try:
        state = post_json(base_url, "/agent/ui/state", {}, 30)
    except Exception:
        return []
    blob = json.dumps(state, ensure_ascii=False)
    ids: List[str] = []
    for row in rows_of(state.get("interaction_requests")):
        rid = str(row.get("id") or row.get("interaction_id") or "")
        status = str(row.get("status") or "").lower()
        kind = str(row.get("kind") or "").lower()
        if rid and "confirm" in kind and status in ("waiting_for_user", "waiting_user", "pending_user"):
            ids.append(rid)
    if not ids:
        import re as _re

        for match in _re.finditer(
            r'"id":\s*"(interaction_[0-9a-f]+)"[^}]*?"status":\s*"(?:waiting_user|waiting_for_user)"', blob
        ):
            ids.append(match.group(1))
        ids = list(dict.fromkeys(ids))
    return ids


def approve_pending_interactions(base_url: str) -> List[Dict[str, Any]]:
    """Approve every waiting confirmation interaction; returns audit rows."""
    out: List[Dict[str, Any]] = []
    for rid in pending_interaction_ids(base_url):
        try:
            resp = post_json(base_url, "/agent/interaction/respond", {"interaction_id": rid, "decision": "approve"}, 60)
            out.append({
                "interaction_id": rid,
                "device_action": "approve",
                "status": str(resp.get("status") or ""),
                "decision_executed": bool(((resp.get("workflow_data") or {}).get("decision_executed"))),
                "stop_reason": str(resp.get("stop_reason") or ""),
            })
        except Exception as exc:  # noqa: BLE001
            out.append({"interaction_id": rid, "device_action": "approve", "error": str(exc)[:200]})
    return out


def is_capability_blocked(resp: Dict[str, Any]) -> bool:
    stop = str(resp.get("stop_reason") or "").lower()
    if "blocked" in stop or stop == "capability_denied":
        return True
    blob = json.dumps(resp, ensure_ascii=False)
    return "capability_blocked" in blob


# ---- plan content builders --------------------------------------------------


def build_plan_hooks(asset_id: str, clip_id: str, track_ref: str) -> List[Dict[str, Any]]:
    return [
        {
            "hook_id": "hook_draft_repeat",
            "kind": "interval_compare",
            "claim": "第 9-16 拍与第 1-8 拍的音符序列严格一致（草稿寻址）",
            "target": {"scope": "draft", "draft_asset_id": asset_id, "range_beats": [8, 16]},
            "reference": {"scope": "draft", "draft_asset_id": asset_id, "range_beats": [0, 8]},
            "judge": "note_sequence_match",
            "params": {"accept_transposed": False},
            "binds_rule": "rule_1",
        },
        {
            "hook_id": "hook_clip_repeat",
            "kind": "interval_compare",
            "claim": "上轨片段第 9-16 拍与第 1-8 拍的音符序列严格一致（片段寻址，与草稿同一主张）",
            "target": {"scope": "clip", "clip_id": clip_id, "range_beats": [8, 16]},
            "reference": {"scope": "clip", "clip_id": clip_id, "range_beats": [0, 8]},
            "judge": "note_sequence_match",
            "params": {"accept_transposed": False},
            "binds_rule": "rule_1",
        },
        {
            "hook_id": "hook_bars1_range",
            "kind": "property_window",
            "claim": "第 1 小节音域落在 MIDI 60-67 内（按小节寻址）",
            "target": {"scope": "clip", "clip_id": clip_id, "range_bars": [1, 1]},
            "property": "pitch_range",
            "params": {"max_range_semitones": 7},
            "binds_rule": "rule_2",
        },
        {
            "hook_id": "hook_shape_clip",
            "kind": "structure_shape",
            "claim": f"轨道 {track_ref} 上有已装载的主题片段",
            "target": {"scope": "track", "track_ref": track_ref},
            "property": "track_has_clip",
            "binds_rule": "rule_3",
        },
    ]


def build_plan_args(asset_id: str, clip_id: str, track_ref: str, extra_hook: bool = False) -> Dict[str, Any]:
    hooks = build_plan_hooks(asset_id, clip_id, track_ref)
    if extra_hook:
        hooks = hooks + [
            {
                "hook_id": "hook_extra_gate",
                "kind": "property_window",
                "claim": "全曲音符数不超过 24（反例腿用：无 revision_note 的 hooks 实质变化必须被拒）",
                "target": {"scope": "draft", "draft_asset_id": asset_id, "range_beats": [0, 16]},
                "property": "note_count_max",
                "params": {"max_notes": 24},
            }
        ]
    return {
        "brief_seed": "为烟测写一首 16 拍（4 小节 4/4）的单轨小品：主题两小节、严格重复两小节。",
        "goal": {
            "decision": "16 拍单轨主题，第 9-16 拍严格重复第 1-8 拍，可被工具核对。",
            "rationale": "重复结构是最小可核对曲式假设，适合装置断言。",
        },
        "palette": {
            "decision": "C 宫五声骨架（60/62/64/67），每拍至多一个新音，尾音长音收束。",
            "rationale": "音域收窄降低核对噪声；材料全部落在草稿载荷内。",
        },
        "form_hypothesis": {
            "decision": "A(1-8 拍) A'(9-16 拍) 原位重复；无过渡、无再现段。",
            "rationale": "先押最可核对的重复假设。",
        },
        "rules": [
            {
                "rule_id": "rule_1",
                "text": "第 9-16 拍与第 1-8 拍音符序列严格一致。",
                "rationale": "重复假设的可核对腿。",
                "check": "hook",
                "hook_ids": ["hook_draft_repeat", "hook_clip_repeat"],
            },
            {
                "rule_id": "rule_2",
                "text": "第 1 小节音域在 MIDI 60-67 内。",
                "rationale": "音域安全区可按小节核对。",
                "check": "hook",
                "hook_ids": ["hook_bars1_range"],
            },
            {
                "rule_id": "rule_3",
                "text": "主题片段必须真实装载在轨道上。",
                "rationale": "上轨事实由结构核对覆盖。",
                "check": "hook",
                "hook_ids": ["hook_shape_clip"],
            },
        ],
        "open_questions": [
            {"question_id": "q_1", "text": "重复段是否保留原移调（本版 accept_transposed=false）？"}
        ],
        "assumptions": [
            {"text": "恒定 tempo 96 BPM 与单一拍号；多段 meter 出现时 bar 类 hook 降级 unverifiable。"}
        ],
        "first_move": {
            "text": "草稿已就位并上轨；先跑 check 自检，再按核对结果修订计划。",
            "sketch_ref": asset_id,
        },
        "hooks": hooks,
        "sketch_refs": [
            {
                "draft_asset_id": asset_id,
                "note": "16 拍主题草稿（两段 8 拍严格重复）",
                # recorded_at_revision is mandatory (store.go:729 >= 1): the
                # first save creates revision 1 and records the promotion done
                # just before it (A4) in that revision.
                "promoted": [{"track_ref": track_ref, "clip_id": clip_id, "start_beats": 0, "recorded_at_revision": 1}],
            }
        ],
    }


# ---- runner -----------------------------------------------------------------


class Runner:
    def __init__(self, card: str, leg: str, summary_path: Path) -> None:
        self.card = card
        self.leg = leg
        self.summary_path = summary_path
        self.summary: Dict[str, Any] = {
            "card": card,
            "leg": leg,
            "started_utc": utcnow(),
            "assertions": {},
        }

    def save(self) -> None:
        self.summary_path.parent.mkdir(parents=True, exist_ok=True)
        self.summary_path.write_text(json.dumps(self.summary, ensure_ascii=False, indent=2), encoding="utf-8")

    def record(self, assertion: str, ok: bool, detail: Dict[str, Any]) -> bool:
        self.summary["assertions"][assertion] = {"ok": ok, **detail}
        self.save()
        print(f"[{self.leg}] {assertion}: {'PASS' if ok else 'FAIL'} {json.dumps(detail, ensure_ascii=False)[:300]}", flush=True)
        return ok

    def fail(self, exit_code: int, phase: str, reason: str) -> int:
        self.summary["exit_code"] = exit_code
        self.summary["exit_class"] = {0: "pass", 2: "environment", 4: "face_defect"}[exit_code]
        self.summary["fail_phase"] = phase
        self.summary["fail_reason"] = reason
        self.summary["ended_utc"] = utcnow()
        self.save()
        print(f"[{self.leg}] FAIL exit={exit_code} phase={phase}: {reason}", flush=True)
        return exit_code


# ---- A leg ------------------------------------------------------------------


def run_a_leg(args: argparse.Namespace) -> int:
    runner = Runner("PLAN-REALSTACK-TAX-1", "composition-plan-A (zero-LLM)", Path(args.output))
    try:
        wait_kernel_zmq(args.kernel_zmq, timeout_s=30.0)
        wait_agent_http(args.agent_http, timeout_s=60.0)
    except Exception as exc:  # noqa: BLE001 - environment class
        return runner.fail(EXIT_ENV, "A0_stack_ready", str(exc))

    project_path = Path(args.project_path).resolve()
    project_dir = project_path.parent

    # A1 — fixture: fresh project file in the run dir, then agent open (the
    # journey1-verified seam that also binds the V2 agent store).
    try:
        zmq_ok("A1 new_project", zmq_command(args.kernel_zmq, {"cmd": "new_project"}))
        zmq_ok("A1 save_project", zmq_command(args.kernel_zmq, {"cmd": "save_project", "file_path": str(project_path)}))
        require(project_path.is_file(), f"A1 project file missing after save: {project_path}")
        open_resp = invoke_ok(args.agent_http, "open_project", {"cmd": "open_project", "file_path": str(project_path)}, "A1 open_project")
        runner.record("A1_project_open", True, {"project_file": str(project_path), "tool_status": str(open_resp.get("status"))})
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A1_project_open", str(exc))

    # A2 — track.
    try:
        resp = invoke_ok(args.agent_http, "add_track", {"cmd": "add_track"}, "A2 add_track")
        track = result_of(resp)
        track_id = str(track.get("track_id") or "")
        track_name = str(track.get("track_name") or "")
        require(track_id, f"A2 add_track reply missing track_id: {json.dumps(track)[:300]}")
        runner.record("A2_add_track", True, {"track_id": track_id, "track_name": track_name})
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A2_add_track", str(exc))

    # A3 — draft (16 beats, two identical halves).
    try:
        resp = invoke_ok(
            args.agent_http,
            "save_score_draft",
            {
                "cmd": "save_score_draft",
                "display_name": "作曲计划烟测草稿",
                "time_signature": "4/4",
                "tempo_bpm": 96,
                "container_length_beats": CONTAINER_BEATS,
                "notes": DRAFT_NOTES,
                "source_note": "PLAN-REALSTACK-TAX-1 A-leg fixture",
            },
            "A3 save_score_draft",
        )
        draft = result_of(resp)
        # save_score_draft reply nests the record under "draft"
        # (score_draft_bridge.go: {status, draft:{asset_id,...}, usage}).
        if isinstance(draft.get("draft"), dict):
            draft = draft["draft"]
        asset_id = str(draft.get("asset_id") or "")
        require(asset_id.startswith("draft_"), f"A3 reply missing asset_id: {json.dumps(draft)[:300]}")
        runner.record("A3_save_draft", True, {"asset_id": asset_id, "note_count": len(DRAFT_NOTES)})
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A3_save_draft", str(exc))

    # A4 — explicit promotion onto the track.
    try:
        resp = invoke_ok(
            args.agent_http,
            "promote_score_draft",
            {"cmd": "promote_score_draft", "asset_id": asset_id, "target_track_id": track_id, "start_beats": 0},
            "A4 promote_score_draft",
        )
        promoted = result_of(resp)
        clip_id = str(promoted.get("new_clip_id") or promoted.get("clip_id") or "")
        require(clip_id, f"A4 reply missing clip id: {json.dumps(promoted)[:400]}")
        runner.record("A4_promote_draft", True, {"clip_id": clip_id})
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A4_promote_draft", str(exc))

    # A5 — the plan with both hook addressings (draft + clip) of one claim.
    try:
        resp = invoke_ok(
            args.agent_http,
            "save_composition_plan",
            {"cmd": "save_composition_plan", **build_plan_args(asset_id, clip_id, track_name)},
            "A5 save_composition_plan",
        )
        saved = result_of(resp)
        plan_id = str(saved.get("plan_id") or "")
        revision = int(saved.get("revision") or 0)
        require(plan_id.startswith("plan_"), f"A5 reply missing plan_id: {json.dumps(saved)[:300]}")
        require(revision == 1, f"A5 first save revision must be 1, got {revision}")
        runner.record("A5_save_plan", True, {"plan_id": plan_id, "revision": revision, "hooks": 4})
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A5_save_plan", str(exc))

    # A6 — full check: all held + R11 consistency (clip verdict == draft verdict).
    try:
        resp = invoke_ok(args.agent_http, "check_composition_plan", {"cmd": "check_composition_plan"}, "A6 check_composition_plan")
        check = result_of(resp)
        hooks = {str(row.get("hook_id")): row for row in rows_of(check.get("hooks"))}
        verdicts = {name: str(row.get("verdict")) for name, row in hooks.items()}
        summary_counts = check.get("summary") or {}
        all_held = len(verdicts) == 4 and all(v == "held" for v in verdicts.values())
        r11_consistent = verdicts.get("hook_clip_repeat") == verdicts.get("hook_draft_repeat") == "held"
        ok = runner.record(
            "A6_check_all_held",
            all_held,
            {"verdicts": verdicts, "summary": summary_counts, "gate": check.get("single_tempo_gate")},
        )
        runner.record("A6_r11_clip_equals_draft", r11_consistent, {"verdicts": verdicts})
        if not (ok and r11_consistent):
            return runner.fail(EXIT_DEFECT, "A6_check", json.dumps(verdicts, ensure_ascii=False))
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A6_check", str(exc))

    # A8 — multi-segment meter gate: bar-addressed clip hook goes unverifiable.
    try:
        resp = invoke_ok(
            args.agent_http,
            "set_time_signature_table",
            {"cmd": "set_time_signature_table", "entries": GATE_TABLE},
            "A8 set_time_signature_table",
        )
        table_reply = result_of(resp)
        require(int(table_reply.get("time_sig_setting_count") or 0) == 3, f"A8 table set count mismatch: {json.dumps(table_reply)[:300]}")
        resp = invoke_ok(
            args.agent_http,
            "check_composition_plan",
            {"cmd": "check_composition_plan", "hook_ids": ["hook_bars1_range"]},
            "A8 gated check",
        )
        gated = result_of(resp)
        gated_rows = rows_of(gated.get("hooks"))
        require(len(gated_rows) == 1, f"A8 hook_ids filter returned {len(gated_rows)} rows")
        verdict = str(gated_rows[0].get("verdict"))
        reason = str(gated_rows[0].get("reason") or "")
        gated_ok = verdict == "unverifiable" and ("time_sig_setting_count" in reason or "多段拍号" in reason)
        ok = runner.record(
            "A8_bar_hook_unverifiable_on_multi_meter",
            gated_ok,
            {"verdict": verdict, "reason": reason[:200], "gate": gated.get("single_tempo_gate")},
        )
        # restore the single-meter table so the reopen leg stays clean
        invoke_ok(
            args.agent_http,
            "set_time_signature_table",
            {"cmd": "set_time_signature_table", "entries": SINGLE_TABLE},
            "A8 restore table",
        )
        if not ok:
            return runner.fail(EXIT_DEFECT, "A8_gate", f"verdict={verdict} reason={reason[:200]}")
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A8_gate", str(exc))

    # A7 — stale clip: delete + re-promote same position -> unverifiable, never broken.
    try:
        zmq_ok("A7 remove_clips", zmq_command(args.kernel_zmq, {"cmd": "remove_clips", "clip_ids": [clip_id]}))
        resp = invoke_ok(
            args.agent_http,
            "promote_score_draft",
            {"cmd": "promote_score_draft", "asset_id": asset_id, "target_track_id": track_id, "start_beats": 0},
            "A7 re-promote",
        )
        repromoted = result_of(resp)
        clip_id2 = str(repromoted.get("new_clip_id") or repromoted.get("clip_id") or "")
        require(clip_id2 and clip_id2 != clip_id, f"A7 re-promote did not mint a fresh clip id: {json.dumps(repromoted)[:300]}")
        resp = invoke_ok(
            args.agent_http,
            "check_composition_plan",
            {"cmd": "check_composition_plan", "hook_ids": ["hook_clip_repeat"]},
            "A7 stale check",
        )
        stale_check = result_of(resp)
        stale_rows = rows_of(stale_check.get("hooks"))
        require(len(stale_rows) == 1, f"A7 hook_ids filter returned {len(stale_rows)} rows")
        verdict = str(stale_rows[0].get("verdict"))
        reason = str(stale_rows[0].get("reason") or "")
        summary_counts = stale_check.get("summary") or {}
        ok = runner.record(
            "A7_stale_unverifiable_not_broken",
            verdict == "unverifiable" and bool(reason) and int(summary_counts.get("broken", 0)) == 0,
            {"verdict": verdict, "reason": reason[:200], "summary": summary_counts, "fresh_clip_id": clip_id2},
        )
        if not ok:
            return runner.fail(EXIT_DEFECT, "A7_stale", f"verdict={verdict} reason={reason[:200]}")
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A7_stale", str(exc))

    # A9 — persistence: save -> leave -> reopen -> plan readable, snapshots present.
    try:
        invoke_ok(args.agent_http, "save_project", {"cmd": "save_project"}, "A9 save_project")
        invoke_ok(args.agent_http, "new_project", {"cmd": "new_project"}, "A9 leave project")
        invoke_ok(args.agent_http, "open_project", {"cmd": "open_project", "file_path": str(project_path)}, "A9 reopen")
        resp = invoke_ok(args.agent_http, "load_composition_plan", {"cmd": "load_composition_plan"}, "A9 load_composition_plan")
        loaded = result_of(resp)
        present = bool(loaded.get("present"))
        plan = loaded.get("plan") or {}
        revisions = rows_of(loaded.get("revisions"))
        states = [str(row.get("state")) for row in revisions]
        same_plan = str(plan.get("plan_id") or "") == plan_id
        all_present = bool(revisions) and all(state == "present" for state in states)
        ok = runner.record(
            "A9_reopen_plan_present_snapshots",
            present and same_plan and all_present,
            {"present": present, "plan_id": str(plan.get("plan_id") or ""), "expected_plan_id": plan_id, "revision_states": states},
        )
        if not ok:
            return runner.fail(EXIT_DEFECT, "A9_reopen", json.dumps({"present": present, "states": states}, ensure_ascii=False))
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A9_reopen", str(exc))

    # A10 — refusal: substantive hook change without revision_note -> refused,
    # plan.json bytes unchanged.
    try:
        plan_files = list(project_dir.glob(".vit_agent/*/composition_plans/plan.json"))
        require(len(plan_files) == 1, f"A10 expected exactly one plan.json under {project_dir}, found {len(plan_files)}")
        before_hash = sha256_file(plan_files[0])
        before_bytes = plan_files[0].stat().st_size
        response = agent_invoke(
            args.agent_http,
            "save_composition_plan",
            {"cmd": "save_composition_plan", **build_plan_args(asset_id, clip_id2, track_name, extra_hook=True)},
        )
        blob = json.dumps(response, ensure_ascii=False)
        refused = "revision_note" in blob and (
            str(response.get("status", "")).lower() == "error" or str(result_of(response).get("status", "")).lower() == "error"
        )
        after_hash = sha256_file(plan_files[0])
        after_bytes = plan_files[0].stat().st_size
        unchanged = (after_hash == before_hash) and (after_bytes == before_bytes)
        ok = runner.record(
            "A10_revision_note_refusal_bytes_unchanged",
            refused and unchanged,
            {"refused": refused, "before_sha256": before_hash[:16], "after_sha256": after_hash[:16], "bytes": [before_bytes, after_bytes]},
        )
        if not ok:
            return runner.fail(EXIT_DEFECT, "A10_refusal", f"refused={refused} unchanged={unchanged}")
    except Exception as exc:  # noqa: BLE001
        return runner.fail(EXIT_DEFECT, "A10_refusal", str(exc))

    runner.summary["finished_utc"] = utcnow()
    runner.summary["exit_code"] = EXIT_PASS
    runner.summary["exit_class"] = "pass"
    runner.save()
    print(f"[composition-plan-A] VERDICT PASS (summary: {runner.summary_path})", flush=True)
    return EXIT_PASS


# ---- B leg ------------------------------------------------------------------


def b_round_success(check_call_seen: bool, plan_present: bool, revision: int, clip_count: int) -> bool:
    return plan_present and revision >= 2 and check_call_seen and clip_count >= 1


def run_b_leg(args: argparse.Namespace) -> int:
    runner = Runner("PLAN-REALSTACK-TAX-1", f"composition-plan-B (real LLM x{args.rounds})", Path(args.output))
    telemetry_path = Path(args.telemetry_path) if args.telemetry_path else None
    prompt_render_path = Path(args.prompt_render_path) if args.prompt_render_path else None
    message_loop_path = Path(args.message_loop_debug_path) if args.message_loop_debug_path else None
    agent_log_path = Path(args.agent_log) if args.agent_log else None

    try:
        wait_kernel_zmq(args.kernel_zmq, timeout_s=30.0)
        wait_agent_http(args.agent_http, timeout_s=60.0)
    except Exception as exc:  # noqa: BLE001 - environment class
        return runner.fail(EXIT_ENV, "B0_stack_ready", str(exc))

    run_id = args.run_id or f"compplan_b_{datetime.now(timezone.utc).strftime('%Y%m%d_%H%M%S')}_{uuid.uuid4().hex[:8]}"
    tax_path = Path(args.tax_output) if args.tax_output else (Path(args.output).parent / "composition_plan_tax.json")
    steps: List[Dict[str, Any]] = []
    totals = {
        "llm_turns": 0,
        "input_tokens": 0,
        "output_tokens": 0,
        "chat_rounds": 0,
        "rounds_passed": 0,
        "rounds_failed": 0,
        "get_midi_clip_notes_reply_bytes": 0,
        "tool_calls_total": 0,
    }
    plan_revisions_touched = 0
    stop_loss_hit: Optional[str] = None
    consecutive_same_failure: Optional[Tuple[str, str]] = None
    consecutive_same_count = 0
    log_offset = agent_log_path.stat().st_size if agent_log_path and agent_log_path.exists() else 0

    task_message = (
        "请为当前工程完成一次作曲计划落地，全程用工具面完成（不要用文字叙述计划内容来代替调用工具——每一步都必须真的调用工具）："
        "1) 存一份谱面草稿（save_score_draft，16 拍、两段 8 拍严格重复）并显式提升到轨道上（promote_score_draft）；"
        "2) 用 save_composition_plan 写一份完整计划，hooks 至少两条（一条 draft 寻址、一条 clip 寻址）；"
        "3) 调用 check_composition_plan 核对你的 hooks；"
        "4) 根据核对结果至少修订一次计划：再 save_composition_plan 一次并带上 revision_note。"
        "若工具调用需要用户确认，会弹出确认卡；用户会点击批准，你收到批准后继续执行剩余步骤。"
        "完成后简要汇报 plan_id、最终修订号与核对结论。"
    )

    final_class = "assertion_failure"
    try:
        for round_index in range(1, args.rounds + 1):
            phase = f"round_{round_index}"
            round_row: Dict[str, Any] = {
                "step": phase,
                "intent": "comp_plan_write_revise_check",
                "conversation_id": f"{run_id}_r{round_index}",
                "tool_calls": [],
                "llm_turns": 0,
                "input_tokens": 0,
                "output_tokens": 0,
                "clip_readback_proxy": None,
                "outcome": "",
                "classification": "",
                "note": "",
            }
            conversation = str(round_row["conversation_id"])
            project_path = Path(args.project_path).resolve()
            round_project = project_path.parent / f"{project_path.stem}_r{round_index}{project_path.suffix}"
            classification = "assertion_failure"
            failure_phase = ""
            try:
                # per-round fresh project (fixture ops, recorded as such)
                zmq_ok(f"{phase} new_project", zmq_command(args.kernel_zmq, {"cmd": "new_project"}))
                zmq_ok(f"{phase} save_project", zmq_command(args.kernel_zmq, {"cmd": "save_project", "file_path": str(round_project)}))
                invoke_ok(args.agent_http, "open_project", {"cmd": "open_project", "file_path": str(round_project)}, f"{phase} open_project")
                invoke_ok(args.agent_http, "add_track", {"cmd": "add_track"}, f"{phase} add_track")

                log_offset, _ = read_log_delta(agent_log_path, log_offset)  # window start
                log_offset = agent_log_path.stat().st_size if agent_log_path and agent_log_path.exists() else log_offset

                reply: Dict[str, Any] = {}
                followups = 0
                device_approvals: List[Dict[str, Any]] = []
                while True:
                    reply = post_json(args.agent_http, "/agent/chat", {
                        "conversation_id": conversation,
                        "message": task_message if followups == 0 else "继续，请完成剩余步骤并汇报。",
                    }, CHAT_TIMEOUT_SEC)
                    totals["chat_rounds"] += 1
                    # legB3 forensics: pending confirmations do not always
                    # surface in the chat reply (stop_reason can be empty) —
                    # sweep the agent for waiting confirmation interactions
                    # after every turn (no-op when none), then continue.
                    if followups < FOLLOWUP_MAX:
                        swept = approve_pending_interactions(args.agent_http)
                        if swept:
                            device_approvals.extend(swept)
                        if swept or has_confirm_card(reply):
                            followups += 1
                            continue
                    break
                round_row["device_approvals"] = device_approvals

                if is_capability_blocked(reply):
                    classification = "capability_blocked"
                    failure_phase = "chat"
                _, log_delta = read_log_delta(agent_log_path, log_offset)
                log_offset = agent_log_path.stat().st_size if agent_log_path and agent_log_path.exists() else log_offset
                round_row["tool_calls"] = tool_counts_from_log(log_delta)
                totals["tool_calls_total"] += sum(row["count"] for row in round_row["tool_calls"])
                check_call_seen = tool_seen(log_delta, "check_composition_plan")

                loaded = result_of(invoke_ok(args.agent_http, "load_composition_plan", {"cmd": "load_composition_plan"}, f"{phase} load"))
                plan_present = bool(loaded.get("present"))
                plan = loaded.get("plan") or {}
                revision = int(plan.get("revision") or 0)
                if plan_present:
                    plan_revisions_touched += revision

                state = zmq_ok(f"{phase} get_project_state", zmq_command(args.kernel_zmq, {"cmd": "get_project_state"}))
                clip_count = 0
                clip_id_seen = ""
                for track in rows_of(state.get("tracks")):
                    clips = rows_of(track.get("clips"))
                    clip_count += len(clips)
                    if clips and not clip_id_seen:
                        clip_id_seen = str(clips[0].get("clip_id") or clips[0].get("id") or "")

                if clip_id_seen:
                    notes_resp = agent_invoke(args.agent_http, "get_midi_clip_notes", {"cmd": "get_midi_clip_notes", "clip_id": clip_id_seen})
                    proxy_bytes = len(json.dumps(notes_resp, ensure_ascii=False).encode("utf-8"))
                    totals["get_midi_clip_notes_reply_bytes"] += proxy_bytes
                    round_row["clip_readback_proxy"] = {
                        "clip_id": clip_id_seen,
                        "reply_bytes": proxy_bytes,
                        "note": "device-side readback of the round's promoted clip via the same agent tool face (agent-internal per-call reply sizes are not exposed on the log face)",
                    }

                usage = telemetry_for_conversation(telemetry_path, conversation)
                turns = turns_for_conversation(prompt_render_path, conversation)
                round_row["llm_turns"] = int(usage["llm_turns"])
                round_row["input_tokens"] = int(usage["input_tokens"])
                round_row["output_tokens"] = int(usage["output_tokens"])
                round_row["prompt_render_turn_records"] = turns["turn_records"]
                round_row["prompt_render_max_turn"] = turns["max_turn"]
                totals["llm_turns"] += int(usage["llm_turns"])
                totals["input_tokens"] += int(usage["input_tokens"])
                totals["output_tokens"] += int(usage["output_tokens"])

                passed = b_round_success(check_call_seen, plan_present, revision, clip_count)
                if not plan_present and classification == "assertion_failure":
                    classification = "no_candidate"
                    failure_phase = "post_round_load"
                elif not passed and classification == "assertion_failure":
                    failure_phase = "post_round_verification"
                round_row["plan_present"] = plan_present
                round_row["plan_revision"] = revision
                round_row["clip_count"] = clip_count
                round_row["check_call_seen"] = check_call_seen
                if passed:
                    classification = ""
                    round_row["outcome"] = "pass"
                    totals["rounds_passed"] += 1
                    consecutive_same_failure = None
                    consecutive_same_count = 0
                else:
                    round_row["outcome"] = "fail"
                    totals["rounds_failed"] += 1
                    breakpoint = (failure_phase, classification)
                    if consecutive_same_failure == breakpoint:
                        consecutive_same_count += 1
                    else:
                        consecutive_same_failure = breakpoint
                        consecutive_same_count = 1
                    if consecutive_same_count >= 2:
                        stop_loss_hit = (
                            f"same deterministic breakpoint {breakpoint[0]}/{breakpoint[1]} failed twice consecutively "
                            "(AGENTS §8 stop-loss); remaining rounds not spent"
                        )
                runner.record(f"{phase}_result", passed, {
                    "classification": classification or "pass",
                    "plan_revision": revision,
                    "clip_count": clip_count,
                    "check_call_seen": check_call_seen,
                    "llm_turns": round_row["llm_turns"],
                    "stop_reason": str(reply.get("stop_reason") or ""),
                })
            except Exception as exc:  # noqa: BLE001 - per-round classification
                classification = "crash"
                failure_phase = failure_phase or "round_body"
                runner.record(f"{phase}_exception", False, {"classification": classification, "error": str(exc)[:300]})
                totals["rounds_failed"] += 1
                breakpoint = (failure_phase, classification)
                if consecutive_same_failure == breakpoint:
                    consecutive_same_count += 1
                else:
                    consecutive_same_failure = breakpoint
                    consecutive_same_count = 1
                if consecutive_same_count >= 2:
                    stop_loss_hit = f"same deterministic breakpoint {breakpoint[0]}/{breakpoint[1]} failed twice consecutively (stop-loss)"
            finally:
                round_row["classification"] = classification
                if failure_phase:
                    round_row["note"] = f"failure_phase={failure_phase}"
                steps.append(round_row)
                runner.save()
                if stop_loss_hit:
                    break
    except Exception as exc:  # noqa: BLE001 - environment break out of the loop
        return runner.fail(EXIT_ENV, "B_loop", str(exc))

    final_class = "pass" if totals["rounds_passed"] >= 2 else "fail"
    tax: Dict[str, Any] = {
        "run_id": run_id,
        "head": args.head or git_head(),
        "attribution": ATTRIBUTION,
        "rounds_declared": args.rounds,
        "rounds_run": len(steps),
        "success_condition": ">=2/3 rounds: plan saved AND revision>=2 AND check_composition_plan called AND >=1 clip promoted",
        "stop_loss_hit": stop_loss_hit,
        "plan_revisions_touched": plan_revisions_touched,
        "steps": steps,
        "totals": totals,
        "artifact_paths": {
            "telemetry": str(telemetry_path) if telemetry_path else None,
            "prompt_render": str(prompt_render_path) if prompt_render_path else None,
            "message_loop_debug": str(message_loop_path) if message_loop_path else None,
            "agent_log": str(agent_log_path) if agent_log_path else None,
        },
        "tool_byte_note": "per-call args_bytes/reply_bytes are null for LLM-driven calls (harness.invoke log lines carry tool names/status only); byte evidence for the notes readback is the separately counted clip_readback_proxy",
        "started_utc": runner.summary.get("started_utc"),
        "ended_utc": utcnow(),
    }
    missing = TAX_SCHEMA_KEYS - set(tax.keys())
    if missing:
        return runner.fail(EXIT_DEFECT, "B_tax_schema", f"tax artifact missing keys: {sorted(missing)}")
    tax_path.parent.mkdir(parents=True, exist_ok=True)
    tax_path.write_text(json.dumps(tax, ensure_ascii=False, indent=2), encoding="utf-8")

    runner.summary["finished_utc"] = utcnow()
    runner.summary["tax_path"] = str(tax_path)
    runner.summary["totals"] = totals
    runner.summary["rounds"] = [
        {"step": row["step"], "classification": row["classification"] or "pass"} for row in steps
    ]
    if final_class == "pass":
        runner.summary["exit_code"] = EXIT_PASS
        runner.summary["exit_class"] = "pass"
        runner.save()
        print(f"[composition-plan-B] VERDICT PASS (tax: {tax_path})", flush=True)
        return EXIT_PASS
    return runner.fail(EXIT_DEFECT, "B_success_condition", f"rounds_passed={totals['rounds_passed']}/{len(steps)} (need >=2); stop_loss_hit={stop_loss_hit}")


# ---- zero-stack self-check --------------------------------------------------


def run_self_check() -> int:
    problems: List[str] = []
    half_a_keys = [(n["pitch"], n["start_beats"], n["length_beats"]) for n in DRAFT_HALF_A]
    half_b_keys = [(n["pitch"], n["start_beats"] - 8.0, n["length_beats"]) for n in DRAFT_HALF_B]
    if half_a_keys != half_b_keys:
        problems.append(f" draft halves differ: {half_a_keys} vs {half_b_keys}")
    for note in DRAFT_NOTES:
        if not (0 <= note["start_beats"] and note["start_beats"] + note["length_beats"] <= CONTAINER_BEATS):
            problems.append(f" note outside container: {note}")
    beats = 0.0
    for entry_row in GATE_TABLE:
        beats += entry_row["numerator"] * 4.0 / entry_row["denominator"]
        if entry_row["numerator"] < 1 or entry_row["numerator"] > 64 or entry_row["denominator"] < 1 or entry_row["denominator"] > 64:
            problems.append(f" gate table value out of 1..64: {entry_row}")
        if beats != int(beats):
            problems.append(f" gate table entry start lands on fractional beat {beats}: {entry_row}")
    if GATE_TABLE[0]["start_bar"] != 1 or GATE_TABLE[0]["numerator"] != 2:
        problems.append(" gate table first entry must be bar 1 in 2/4")
    if len(build_plan_hooks("draft_selfcheck", "clip_selfcheck", "Track 1")) != 4:
        problems.append(" hook builder must produce 4 hooks")
    args = build_plan_args("draft_selfcheck", "clip_selfcheck", "Track 1", extra_hook=True)
    if len(args["hooks"]) != 5 or any(h["hook_id"] == "hook_extra_gate" for h in args["hooks"]) is False:
        problems.append(" extra_hook builder failed")
    if TAX_SCHEMA_KEYS != {"run_id", "head", "attribution", "plan_revisions_touched", "steps", "totals"}:
        problems.append(" tax schema keys drifted")
    if problems:
        print("SELF-CHECK FAIL" + "".join(problems), file=sys.stderr)
        return 1
    print("SELF-CHECK PASS: draft halves identical; fixtures inside container; gate table whole-beat; plan/hook builders and tax schema intact")
    return 0


def main() -> None:
    parser = argparse.ArgumentParser(description="PLAN-REALSTACK-TAX-1 composition plan real-stack smoke (A leg + B leg tax)")
    parser.add_argument("--agent-http", default="http://127.0.0.1:7878", help="agent HTTP base URL (tool + chat faces)")
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555", help="kernel ZMQ REQ endpoint (fixture ops only)")
    parser.add_argument("--project-path", default="", help="run-dir .vit path for the A leg / per-round B leg projects")
    parser.add_argument("--output", default="", help="summary JSON artifact path (required for A/B legs)")
    parser.add_argument("--b-leg", action="store_true", help="run the B leg (REAL LLM rounds; needs the live stack + LLM window)")
    parser.add_argument("--rounds", type=int, default=3, help="B leg chat rounds (§8 convention: 3)")
    parser.add_argument("--telemetry-path", default="", help="agent_llm_telemetry.jsonl for this run (ps1 env block)")
    parser.add_argument("--prompt-render-path", default="", help="agent_prompt_render.jsonl for this run")
    parser.add_argument("--message-loop-debug-path", default="", help="agent_message_loop_debug.jsonl for this run")
    parser.add_argument("--agent-log", default="", help="agent log file for harness.invoke tool-call deltas")
    parser.add_argument("--tax-output", default="", help="composition_plan_tax.json path (default: alongside --output)")
    parser.add_argument("--run-id", default="", help="tax run id (default: timestamped)")
    parser.add_argument("--head", default="", help="git HEAD recorded into the tax (default: git rev-parse)")
    parser.add_argument("--self-check", action="store_true", help="zero-stack offline fixture validation (no kernel/agent/LLM)")
    args = parser.parse_args()

    if args.self_check:
        sys.exit(run_self_check())
    require(args.output, "--output is required for the A/B legs (summary JSON artifact path)")
    if args.b_leg:
        require(args.project_path, "--b-leg requires --project-path (run-dir base .vit path)")
        sys.exit(run_b_leg(args))
    require(args.project_path, "A leg requires --project-path (run-dir .vit path)")
    sys.exit(run_a_leg(args))


if __name__ == "__main__":
    main()
