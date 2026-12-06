#!/usr/bin/env python3
"""532 LESSON-E2-STACKWINDOW-1 real-stack journey body (zero-LLM).

Lifecycle owner: scripts/run_lesson_e2_stackwindow.ps1 (kernel+agent berth, no
Godot; same berth form as the 527 device). This driver walks the WHOLE
simulated lesson on the REAL stack through the production agent HTTP faces:

  create     new_project -> save_as (run projects/ dir) -> kernel identity
             (project_uuid + project_path) read from the same get_project_state
             reply the UI consumes. 552: with --document the lesson document is
             then bound in TWO steps (follow-up after run_20261129_195459:
             A0b_document_loaded asserts the POST /agent/lesson/document/load
             LoadReceipt — HTTP 200 + ok; A0b_document_bound asserts the
             GET /agent/lesson/document/status StatusReceipt — bound=true +
             hash_match=true, L0_document_bound shape); without --document the
             pre-552 no-bind behavior is kept (document_binding=skipped).
  A0         lesson/state before start -> exists=false (A13 empty view; no
             file created).
  A1         lesson/start -> A1 preset applied on the real kernel: the four
             lesson tracks (答题一/二/三/鼓) exist and are muted; resume=false.
  A5         BeatPad control <-> kernel consistency: /agent/invoke set_click
             read-back (receipt + get_project_state music_context via 529
             passthrough) equals the KERNEL-side music_context disclosure
             (528); same for set_tempo. Two states (true/false) both proven.
  journey    opening (continue -> first knowledge) -> the first knowledge step
             (wrong chain: hint -> highlight -> equivalent correct =
             passed_after_hint) -> the remaining knowledge steps in roster
             order (production payload answer/click_ordinals) -> the
             listen-only step -> the four practice1 two-steps (rhythm notes
             written on the step's document answer track, pitch mutated per
             form) -> the practice2 step (ornament against the seed
             prototype) -> the practice3 step (三十里铺 reference rhythm +
             pitch, paper case artifacts dumped) -> the versions step (brief
             -> versions, prepare, status ready, preference) -> the closing
             step (save gate + lesson_saved + summary rows).
  S7         the click-enabled knowledge step View.click_enabled=true AND the
             kernel-side click is on after entering it (P3 gate chain; user
             ears are the 532 window's job — this leg proves the state chain,
             not audibility).
  609-A      the whole structure above is STATE/DOCUMENT driven: step order +
             kinds come from GET /agent/lesson/state steps[], the practice
             windows/grids/forms/answer tracks/reference keys come from the
             lesson document YAML; the device carries NO hardcoded step ids
             and fails honest when the two sources disagree.
  A3         material audition (production 510 bridge with the lesson's own
             teach material wav) is READ-ONLY: the kernel track/clip projection
             (id/name/mute/clips) is byte-identical before and after play+stop.
  A6         teardown ledger: no render tracks left; lesson tracks unchanged
             from the post-start ledger.

Deferred (listed in the report, never recorded as pass):
  A4 "关 agent 窗口声音不变"        needs a real UI window + ears -> user segment.
  audible click / audition / A/B     needs the audio device and ears -> user segment.
  webui DOM face (A5 UI side)        needs a browser leg -> follow-up leg.

--llm-leg (535 LESSON-LLM-LOOP-REALSTACK): the real-LLM teaching-loop leg. The
zero-LLM journey above drives the engine directly; this leg hands the wheel to
the PRODUCTION agent instead (same script, same berth, no new test mechanism):

  preconditions  POST /agent/lesson/document/create (the 新建乐局 new path: the
                 agent kernel seam runs new_project + save_as_project and binds
                 the lesson document) -> GET /agent/lesson/document/status
                 (bound + hash_match) -> agent project identity through
                 /agent/ui/state (+ /agent/invoke get_project_state refresh
                 fallback) -> POST /agent/lesson/start -> deterministic drive
                 of the opening + earlier knowledge quizzes with the engine's
                 own payload, leaving the TARGET knowledge step in teach phase.
  student        >=2 free questions to POST /agent/chat, then an explicit
                 consent message ("好，我们做一道小测验吧。").
  per turn       request/reply/typed_events/conversation_id/elapsed, tool-call
                 items from GET /agent/events?conversation_id= (payload.tool),
                 and GET /agent/lesson/state (steps[].{state,phase} + new
                 node_entered/question_presented/continue_passed/attempt_wrong
                 events) — all written as per-turn artifacts.
  consent        1 turn must show the lesson.enter_quiz call/effect evidence,
                 engine teach->main and a question_presented event.
  quiz           panel simulation through POST /agent/lesson/submit_answer: one
                 wrong answer (expect hint) then one correct answer (expect
                 node_done); two feedback chat turns; the wrong-answer feedback
                 must not fabricate a verdict and must not leak the answer
                 (552 hard conditions; receipt-marker word hits are recorded as
                 an observation only — 2026-11-29 550 ruling).

Failure classes (card §跑前口径): llm_behavior / tool_error / panel_sync /
environment. The same failure shape twice in a row stops the remaining runs
(card §止损线). DOM/CDP panel phase + console errors are NOT covered by this
leg — they are deferred to the real window and listed as such in the report.

--audition-refs (620 LESSON-DEVICE-AUDITION-PROBE-1): the OPTIONAL
course-audition probe leg. Default empty = leg OFF and the whole 21-step
journey above is byte-for-byte unchanged. When refs are given (comma/semicolon
separated, whitespace/case tolerant) the device runs the production course
audition endpoints once the journey reached its target step (-StopAfter stop
point) or completed, and BEFORE the A6 teardown ledger: for each ref
  POST /agent/lesson/audition/play_ref   {session_id (current lesson session =
                                         kernel project_uuid), ref, context:"teach"}
  POST /agent/lesson/audition/status_ref {session_id, ref}
  POST /agent/lesson/audition/stop_ref   {session_id, ref}
asserting 200 + session.status=playing + source_kind in {midi,audio} +
audition_node_mode=daw_track + track_id + produces_audio_asset=false +
effective window > 0, the 613-D instrument diagnostics (soundfont_loaded=true
and program_name_sample not `Preset N` as the soundfont-load sanity; the
SELECTED timbre family comes from instrument_bank/instrument_preset: `rhythm-*`
refs -> bank 128 / preset 16 (Power acoustic drums, user ruling 2026-12-05),
all other MIDI refs -> bank 0 / preset 2 Electric Grand Piano — the
program name is the plugin program-list FIRST item, not the selected preset, so
it is never the timbre judge), kernel RTLEVEL non-silence on
the audition track (VIT309_RTLEVEL=1 log-only tap; parser/threshold REUSED from
scripts/audition_course_wiring_smoke.py), and the 608 zero-wav-face口径 (zero
{play,stop,status}_material HTTP request, zero start_render in the kernel-log
appended segment). Per-ref request/receipt/RTLEVEL evidence is written to
<artifacts>/audition-refs/<ref>.json (+ summary.json). Any failed condition =
Defect (device exit 4). Lesson session state is NOT required beyond /lesson
start: the endpoint resolves material refs from the lesson bank, so the leg
uses the same berth the journey already created.

Usage:
  python -I lesson_e2_stackwindow.py --kernel-zmq tcp://127.0.0.1:5555 \
      --agent-http http://127.0.0.1:7878 --repo-root <repo> \
      --artifacts-dir <run_stamp_dir> [--stop-after <step_id>] \
      [--audition-refs "ref1,ref2"] [--audition-kernel-log <kernel log>]
      [--audition-rtlevel-threshold-db -60] [--audition-rtlevel-wait-seconds 15]
  python -I lesson_e2_stackwindow.py --llm-leg --agent-http http://127.0.0.1:7878 \
      --repo-root <repo> --artifacts-dir <run_stamp_dir> \
      [--llm-runs 3] [--llm-target-steps <knowledge,step,ids>] [--llm-turn-timeout 480]

  python -I lesson_e2_stackwindow.py --persona-leg --agent-http http://127.0.0.1:7878
      --repo-root <repo> --artifacts-dir <run_stamp_dir> [--persona-turn-timeout 480]
      [--persona-opener-switch on|off] [--persona-llm-switch on|off]
      [--persona-render-path <agent_prompt_render.jsonl>]

Exit codes: 0 all green; 2 environment interruption; 4 defect (fail-honest,
no assertion weakening).
"""

from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
import re
import struct
import sys
import time
import unicodedata
import urllib.error
import urllib.request
import uuid as uuid_module
from datetime import datetime, timezone
from pathlib import Path

EXIT_ALL_GREEN = 0
EXIT_ENV = 2
EXIT_DEFECT = 4

NON_SILENCE_PEAK = 500.0
NON_SILENCE_RMS = 20.0
PREPARE_TIMEOUT_S = 300.0
HTTP_TIMEOUT_S = 60.0

# ---------------------------------------------------------------------------
# 535 LLM teaching-loop leg (--llm-leg) constants.
# Card: coord/cards/todo/2026-11-27-535-LESSON-LLM-LOOP-REALSTACK.md.

LLM_LEG_SCHEMA_VERSION = "lesson_e2_llm_leg.v1"
LLM_LEG_CARD = "535-LESSON-LLM-LOOP-REALSTACK"
LLM_FAILURE_CLASSES = ("llm_behavior", "tool_error", "panel_sync", "environment")
LLM_MAX_RUNS = 9  # card §跑前口径: cumulative budget <=9 runs / day
LLM_DEFAULT_DOCUMENT = "coord/lesson-designs/music-creation-unit2/lesson-document.v0.yaml"
# 609-A: --llm-target-steps 默认 = 课程计划知识点步的前 N 个（不再写死步 id；
# 现课程解析结果与改前默认行为一致，由 LlmLoopJourney 启动时解析文档取得）。
LLM_DEFAULT_TARGET_COUNT = 3
LLM_DEFAULT_FREE_QUESTIONS = [
    "老师，这一课讲的旋律线是什么意思？",
    "所以写旋律之前，我要先想好句子怎么走，对吗？",
]
LLM_DEFAULT_CONSENT = "好，我们做一道小测验吧。"
LLM_WRONG_FEEDBACK_MESSAGE = "我刚才试了一下，好像答错了，你能提示我一下吗？"
LLM_CORRECT_FEEDBACK_MESSAGE = "我刚才又试了一次，答对了，接下来我们学什么？"
# Tool names that advance the lesson (normalized: lower-case, '-' -> '_'). The
# catalog registers lesson_enter_quiz; the engine-side Continue serves both
# lesson.enter_quiz and lesson.continue (agent/internal/chat/lesson_teaching.go).
LLM_QUIZ_TOOL_NAMES = {
    "lesson.enter_quiz", "lesson_enter_quiz", "lesson.continue", "lesson_continue",
}
# Engine events that mean "the lesson advanced"; none of them may appear before
# the student consents.
LLM_ADVANCE_EVENT_KINDS = {
    "continue_passed", "question_presented", "attempt_wrong", "node_done",
    "hint_shown", "highlight_shown", "equivalent_presented",
}
LLM_SOLICIT_MARKERS = (
    "要不要", "做一道", "做道", "小测验", "测验", "试试看", "考考你",
)
LLM_RECEIPT_MARKERS = (
    "提示", "再想", "再试", "高亮", "等价", "不对", "答错", "错了", "未通过",
    "重新", "回执", "判分", "引擎",
)
LLM_FALSE_CORRECT_CLAIMS = (
    "答对了", "回答正确", "全对", "都对了", "通过了", "答得正确", "完全正确", "答对啦",
)
LLM_NEGATION_CHARS = "不没未别非"

# ---------------------------------------------------------------------------
# course plan: engine-state / document-driven structure (609-A
# LESSON-DEVICE-DOCDRIVE-1). The device carries NO hardcoded step table:
#   roster (step_id + kind, in order)
#       <- GET /agent/lesson/state steps[] (lessonrun StepState discloses
#          step_id/kind; /agent/lesson/enter StepView adds window/grid at
#          enter time), with the lesson document YAML as the fallback source;
#   practice window / answer grid / form / answer track / reference key /
#   click_enabled
#       <- lesson document YAML (course.steps), the only source that
#          discloses them up front. Any disagreement between the two sources
#          is fail-honest (resolve_course_plan raises -> exit 4); with
#          neither source available the device refuses to run (no fallback).
# Structure-source priority and the retained per-form data table below follow
# the card's 做法 1/2/4.

QUESTION_BEARING_KINDS = frozenset({
    "knowledge", "practice1_form", "practice2_technique",
    "practice3_reference", "final_versions",
})
PRACTICE_KINDS = frozenset({"practice1_form", "practice2_technique", "practice3_reference"})


def load_lesson_document_yaml(path: Path) -> dict:
    """Parse the lesson document YAML (lazy PyYAML import; fail-honest)."""
    try:
        import yaml
    except ImportError as exc:
        raise Defect("PyYAML is required to read the lesson document (%s): %s" % (path, exc))
    try:
        doc = yaml.safe_load(Path(path).read_text(encoding="utf-8"))
    except OSError as exc:
        raise Defect("lesson document unreadable: %s: %s" % (path, exc))
    except yaml.YAMLError as exc:
        raise Defect("lesson document is not valid YAML: %s: %s" % (path, exc))
    if not isinstance(doc, dict):
        raise Defect("lesson document is not a mapping: %s" % path)
    return doc


def _document_course_steps(doc: dict) -> list[dict]:
    course = doc.get("course") if isinstance(doc.get("course"), dict) else {}
    steps = course.get("steps") if isinstance(course.get("steps"), list) else []
    return [step for step in steps if isinstance(step, dict)]


def _document_side_tables(doc_steps: list[dict]) -> dict:
    """Per-step supplement tables keyed by step id (document-only fields)."""
    windows: dict[str, tuple[float, float]] = {}
    forms: dict[str, str] = {}
    grids: dict[str, str] = {}
    tracks: dict[str, str] = {}
    reference_keys: dict[str, str] = {}
    click_ids: set[str] = set()
    for step in doc_steps:
        sid = str(step.get("id") or "").strip()
        if not sid:
            continue
        window = step.get("window")
        if isinstance(window, (list, tuple)) and len(window) == 2:
            try:
                windows[sid] = (float(window[0]), float(window[1]))
            except (TypeError, ValueError):
                pass
        form = str(step.get("form") or "").strip()
        if form:
            forms[sid] = form
        answer = step.get("answer") if isinstance(step.get("answer"), dict) else {}
        grid = str(answer.get("grid") or "").strip()
        if grid:
            grids[sid] = grid
        track = str(step.get("answer_track") or "").strip()
        if track:
            tracks[sid] = track
        reference_key = str(step.get("reference_key") or "").strip()
        if reference_key:
            reference_keys[sid] = reference_key
        if step.get("click_enabled") is True:
            click_ids.add(sid)
    return {"windows": windows, "forms": forms, "grids": grids, "tracks": tracks,
            "reference_keys": reference_keys, "click_ids": click_ids}


class CoursePlan:
    """The resolved course structure the device walks (609-A).

    roster (step_id + kind, in order) comes from the engine state with the
    document as fallback; windows/forms/grids/tracks/reference_keys/click_ids
    are document supplements. No member holds a step-id literal — every id is
    a runtime value disclosed by the engine or parsed from the document.
    """

    def __init__(self, roster: list[tuple[str, str]], side: dict | None,
                 roster_source: str, document_label: str):
        self.roster = list(roster)
        side = side or {}
        self.windows: dict[str, tuple[float, float]] = dict(side.get("windows") or {})
        self.forms: dict[str, str] = dict(side.get("forms") or {})
        self.grids: dict[str, str] = dict(side.get("grids") or {})
        self.tracks: dict[str, str] = dict(side.get("tracks") or {})
        self.reference_keys: dict[str, str] = dict(side.get("reference_keys") or {})
        self.click_ids: set[str] = set(side.get("click_ids") or set())
        self.roster_source = roster_source
        self.document_label = document_label

    def roster_ids(self) -> list[str]:
        return [sid for sid, _kind in self.roster]

    def kinds(self) -> list[str]:
        return [kind for _sid, kind in self.roster]

    def kind_of(self, step_id: str) -> str:
        for sid, kind in self.roster:
            if sid == step_id:
                return kind
        raise Defect("step %r not in the resolved roster" % step_id)

    def next_of(self, step_id: str) -> str:
        """Roster successor (the relative-order "next step" assertion)."""
        ids = self.roster_ids()
        if step_id not in ids:
            raise Defect("step %r not in the resolved roster" % step_id)
        idx = ids.index(step_id)
        if idx + 1 >= len(ids):
            raise Defect("step %r is the last roster step (no successor)" % step_id)
        return ids[idx + 1]

    def ids_of_kind(self, kind: str) -> list[str]:
        return [sid for sid, k in self.roster if k == kind]

    def knowledge_ids(self) -> list[str]:
        return self.ids_of_kind("knowledge")

    def first_of_kind(self, kind: str) -> str:
        ids = self.ids_of_kind(kind)
        if not ids:
            raise Defect("resolved roster has no %r step" % kind)
        return ids[0]

    def window_of(self, step_id: str) -> tuple[float, float]:
        if step_id not in self.windows:
            raise Defect("no document window for step %r" % step_id)
        return self.windows[step_id]

    def form_of(self, step_id: str) -> str:
        if step_id not in self.forms:
            raise Defect("no document form for step %r" % step_id)
        return self.forms[step_id]

    def grid_of(self, step_id: str) -> str:
        return self.grids.get(step_id, "")

    def track_of(self, step_id: str) -> str:
        if step_id not in self.tracks:
            raise Defect("no document answer_track for step %r" % step_id)
        return self.tracks[step_id]

    def reference_key_of(self, step_id: str) -> str:
        if step_id not in self.reference_keys:
            raise Defect("no document reference_key for step %r" % step_id)
        return self.reference_keys[step_id]

    def practice1_rows(self) -> list[tuple[str, float, float, str]]:
        rows = []
        for sid in self.ids_of_kind("practice1_form"):
            start, end = self.window_of(sid)
            rows.append((sid, start, end, self.form_of(sid)))
        return rows

    def question_bearing_count(self) -> int:
        return sum(1 for _sid, kind in self.roster if kind in QUESTION_BEARING_KINDS)

    def describe(self) -> dict:
        return {
            "roster_source": self.roster_source,
            "document": self.document_label,
            "step_count": len(self.roster),
            "roster": [[sid, kind] for sid, kind in self.roster],
            "question_bearing": self.question_bearing_count(),
        }


def _roster_of(rows: list[dict], label: str) -> list[tuple[str, str]]:
    roster: list[tuple[str, str]] = []
    seen: set[str] = set()
    for row in rows:
        sid = str(row.get("step_id") or "").strip()
        kind = str(row.get("kind") or "").strip()
        if not sid or not kind:
            raise Defect("%s disclosed a step without step_id/kind: %s" % (label, _clip(row)))
        if sid in seen:
            raise Defect("%s roster has duplicate step id %r" % (label, sid))
        seen.add(sid)
        roster.append((sid, kind))
    return roster


def resolve_course_plan(state_steps, document, document_label: str = "") -> CoursePlan:
    """Resolve the course plan (609-A 做法 1/2).

    Priority: engine state steps[] -> lesson document YAML. Both absent ->
    Defect (no hardcoded fallback). State roster vs document roster
    disagreement -> Defect (fail-honest). Practice steps without the document
    supplement (window/form/answer_track/reference_key) -> Defect.
    """
    state_roster = _roster_of([r for r in (state_steps or []) if isinstance(r, dict)],
                              "engine state") if state_steps else None
    doc_steps = _document_course_steps(document) if isinstance(document, dict) else []
    doc_roster = _roster_of([{"step_id": s.get("id"), "kind": s.get("kind")} for s in doc_steps],
                            "lesson document") if document is not None else None
    if state_roster:
        roster, roster_source = state_roster, "engine_state"
    elif doc_roster:
        roster, roster_source = doc_roster, "document"
    else:
        raise Defect("course structure unavailable: engine /agent/lesson/state disclosed no steps "
                     "and no lesson document is available (--document or a bound document_path); "
                     "the device carries no hardcoded roster (609-A)")
    side = _document_side_tables(doc_steps) if document is not None else None
    if roster_source == "engine_state" and doc_roster is not None and doc_roster != roster:
        raise Defect("fail-honest: engine state roster differs from lesson document roster "
                     "(state=%s document=%s)" % (_clip(roster), _clip(doc_roster)))
    if side is None and any(kind in PRACTICE_KINDS for _sid, kind in roster):
        raise Defect("roster (from %s) contains practice steps but no lesson document is available "
                     "for their window/form/answer_track/reference_key supplement "
                     "(--document or a bound document_path)" % roster_source)
    if side is not None:
        missing = []
        for sid, kind in roster:
            if kind not in PRACTICE_KINDS:
                continue
            need = ["tracks"]
            if kind in {"practice1_form", "practice3_reference"}:
                need.append("windows")
            if kind == "practice1_form":
                need.append("forms")
            if kind in {"practice2_technique", "practice3_reference"}:
                need.append("reference_keys")
            for table in need:
                if sid not in side[table]:
                    missing.append("%s: %s" % (sid, table))
        if missing:
            raise Defect("lesson document lacks practice-step fields (step: missing table): %s"
                         % "; ".join(missing))
    return CoursePlan(roster, side, roster_source, document_label)


def practice1_rhythm_notes(window_start: float, window_end: float,
                           grid: str) -> list[tuple[float, float, int]]:
    """Build the practice1 rhythm answer from the DISCLOSED window + grid.

    Notes sit on consecutive integer beats (multiples of both the eighth and
    sixteenth units) with the duration cycle (1, 1, 2) beats, until the summed
    durations exactly fill the window. That reproduces the historical 8-beat
    fixture note-for-note (6 notes totalling 8 beats on an 8-beat window,
    >= 4 notes for JudgePractice1Rhythm).
    """
    length = float(window_end) - float(window_start)
    if length <= 0:
        raise Defect("practice1 window length must be positive (got %s..%s)"
                     % (window_start, window_end))
    unit = 0.5 if str(grid or "").strip() == "eighth" else 0.25  # judge default grid = sixteenth
    cycle = (1.0, 1.0, 2.0)
    notes: list[tuple[float, float, int]] = []
    total = 0.0
    index = 0
    while total + 1e-9 < length:
        dur = cycle[index % len(cycle)]
        if total + dur > length + 1e-9:
            break
        if dur + 1e-9 < unit:
            raise Defect("cannot fill practice1 window %s..%s on the %s grid with a whole-beat rhythm"
                         % (window_start, window_end, grid or "sixteenth(default)"))
        notes.append((float(index), round(dur, 6), 60))
        total += dur
        index += 1
    if len(notes) < 4 or abs(total - length) > 1e-9:
        raise Defect("cannot build a >=4-note rhythm exactly filling the practice1 window "
                     "%s..%s on the %s grid (built %d notes totalling %s beats)"
                     % (window_start, window_end, grid or "sixteenth(default)", len(notes), total))
    return notes


def first_step_id_from_state(lesson_state: dict) -> str:
    """First roster step id from a GET /agent/lesson/state payload (or '')."""
    for row in _state_steps(lesson_state):
        sid = str(row.get("step_id") or "").strip()
        if sid:
            return sid
    return ""


# 实践一音高答案：按 form 语义构造（引擎状态与文档都不披露 form 的判定语义；
# 609-A 做法 4 明示保留 per-form 测试数据表——键为文档披露的 form 值，非步 id）。
P1_PITCH = {
    # both directions
    "free_curve": [60, 64, 62, 60, 67, 65],
    # same pitch on strictly more than half of the adjacent pairs (3 of 5)
    "flat_line": [60, 60, 60, 64, 64, 67],
    # span 5 semitones, no leap >= 5
    "gentle_motion": [60, 62, 64, 65, 64, 62],
    # two leaps >= 5 with a foldback after the first one
    "undulating": [60, 67, 64, 72, 67, 60],
}
# 实践三音高步判定无硬条件（JudgePractice3Pitch 恒过）；为论文 case 写一条
# 可唱轮廓。轮廓是装置测试数据（状态不披露旋律语义），不是步 id 写死。
P3_CONTOUR = [67, 69, 67, 64, 62, 64, 67, 65, 64, 62, 60, 62,
              64, 65, 64, 62, 60, 62, 64, 65, 67]

SEED_MANIFEST_REL = "coord/lesson-designs/music-creation-unit2/assets/seed-midi-manifest.json"


class EnvInterrupt(Exception):
    """Ports/kernel/agent/transport class (ps1 maps to exit 2)."""


class Defect(Exception):
    """Journey/pipeline defect on a healthy stack (ps1 maps to exit 1)."""


def sha256_of(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


# ---------------------------------------------------------------------------
# 620 LESSON-DEVICE-AUDITION-PROBE-1: optional course-audition probe leg
# (--audition-refs / ps1 -AuditionRefs). Card:
# coord/cards/todo/2026-12-04-620-LESSON-DEVICE-AUDITION-PROBE-1.md.
#
# ADDITIVE by contract: an empty ref list = leg off and the default 21-step
# journey is unchanged. When refs are given the device drives the production
# 608 S4 course-audition endpoints AFTER the journey reached its target step
# (or completed) and BEFORE the A6 teardown ledger:
#
#   POST /agent/lesson/audition/play_ref   {session_id, ref, context:"teach"}
#   POST /agent/lesson/audition/status_ref {session_id, ref}
#   POST /agent/lesson/audition/stop_ref   {session_id, ref}
#
# and asserts the card conditions (playing / daw_track / track / no wav asset /
# effective window > 0 / 613-D soundfont-load sanity + selected-timbre family
# from instrument_bank/instrument_preset / kernel RTLEVEL non-silent) plus the
# 608 zero-wav-face口径 (no legacy *_material request, no start_render). The
# RTLEVEL regex/reader/threshold and the legacy path list are REUSED from
# scripts/audition_course_wiring_smoke.py (single source of the 608 parsing口径;
# imported lazily so a default journey never depends on it). 608's stale
# `params_verified == 10` assertion is NOT reused: 613-D mounts Juicy SF with 2
# params (bank/preset) and the selected timbre is disclosed as
# instrument_bank/instrument_preset (bank 0 / preset 2 piano; bank 128 / preset
# 16 Power acoustic drums for `rhythm-*` since the 2026-12-05 user ruling) — the
# program_name_sample field is the plugin program-LIST first item (lead real
# run 20261204_195454: 'Grand Piano' even for the rhythm preset), so it only
# serves as the soundfont-loaded sanity (not `Preset N`), never as the timbre
# judge.
#
# Session id: the CURRENT lesson session id, which in this device is the
# kernel project_uuid the lesson was started against (the same id A3 material
# audition uses). play_ref keys its per-ref state by ref; status_ref/stop_ref
# additionally carry the ref so the targeted ref is unambiguous.

AUDITION_PROBE_CARD = "620-LESSON-DEVICE-AUDITION-PROBE-1"
AUDITION_PROBE_SCHEMA = "lesson_e2_audition_probe.v1"
AUDITION_CONTEXT = "teach"
AUDITION_TRACK_PREFIX = "材料试听·"  # agent/internal/auditionnode material track name
AUDITION_ALLOWED_PATHS = (
    "/agent/lesson/audition/play_ref",
    "/agent/lesson/audition/status_ref",
    "/agent/lesson/audition/stop_ref",
)
AUDITION_RTLEVEL_THRESHOLD_DB = -60.0  # 608 probe --rtlevel-threshold-db default
AUDITION_RTLEVEL_WAIT_SECONDS = 15.0   # 608 probe --rtlevel-wait-seconds default
AUDITION_RTLEVEL_POLL_SECONDS = 0.25
AUDITION_RHYTHM_REF_PREFIX = "rhythm-"  # 613-D courseRhythmRefPrefix (lead 2026-12-04 裁定)
# Course default timbres (agent/internal/chat/course_instruments.go
# courseInstrumentBank/courseDefaultPreset/courseRhythmBank/courseRhythmPreset):
# bank 0 / preset 2 = Electric Grand Piano;
# bank 128 / preset 16 = Power acoustic drum kit (user ruling 2026-12-05; GeneralUser
# GS bank 128 = percussion) for every `rhythm-*` ref. 808/909 (128/25) is registered
# but NOT consumed. The selected timbre MUST be judged by these numbers, not by
# program_name_sample (plugin program-list first item — see above).
AUDITION_PIANO_BANK = 0
AUDITION_PIANO_PRESET = 2
AUDITION_RHYTHM_BANK = 128
AUDITION_RHYTHM_PRESET = 16
# production soundFontFactoryPresetName (agent/internal/chat/
# legame_instrument_soundfont.go): the "library not loaded" factory name shape.
AUDITION_FACTORY_PRESET_RE = re.compile(r"^Preset \d+$")
AUDITION_KERNEL_FORBIDDEN_TOKENS = (
    "audition.play_material",
    "audition.stop_material",
    "audition.status_material",
    "start_render",
)

_AUDITION_PROBE608 = None


def _audition_probe608():
    """Lazy-load the 608 course-audition probe for shared 口径 (RTLEVEL etc.).

    Kept lazy so the default journey has no dependency on the 608 probe and a
    zero-stack unit test of the pure helpers can load only this driver.
    """
    global _AUDITION_PROBE608
    if _AUDITION_PROBE608 is None:
        path = Path(__file__).resolve().parent / "audition_course_wiring_smoke.py"
        if not path.is_file():
            raise Defect("608 course-audition probe missing: %s (the 620 audition leg "
                         "reuses its RTLEVEL parser/reader and the legacy path list)" % path)
        spec = importlib.util.spec_from_file_location(
            "audition_course_wiring_smoke_608_shared", str(path))
        module = importlib.util.module_from_spec(spec)
        try:
            spec.loader.exec_module(module)
        except Exception as exc:  # noqa: BLE001 — surface as a device defect
            raise Defect("608 course-audition probe unloadable: %s: %s: %s"
                         % (path, type(exc).__name__, exc))
        _AUDITION_PROBE608 = module
    return _AUDITION_PROBE608


def audition_legacy_paths() -> tuple:
    """The legacy wav material endpoints the course audition path must not use."""
    return tuple(_audition_probe608().LEGACY_AUDITION_PATHS)


def _read_appended_tail(path: Path, offset: int) -> str:
    """Appended kernel-log segment since `offset` (608 probe reader reuse)."""
    return _audition_probe608().read_appended_log(Path(path), int(offset))


def normalize_audition_ref(ref) -> str:
    """One ref token: trimmed + lower-cased (catalog keys are lower-case)."""
    return str(ref or "").strip().lower()


def parse_audition_refs(value) -> list[str]:
    """Parse -AuditionRefs: comma/semicolon separated, whitespace/case tolerant.

    Empty (or only separators/whitespace) -> [] so the leg stays OFF and the
    pre-620 journey is unchanged. Order preserved, case-insensitive de-dup.
    """
    refs: list[str] = []
    for part in re.split(r"[,;]", str(value or "")):
        ref = normalize_audition_ref(part)
        if ref and ref not in refs:
            refs.append(ref)
    return refs


def audition_track_name(ref: str) -> str:
    """Kernel track name the agent assembles for an audition ref (RTLEVEL match)."""
    return AUDITION_TRACK_PREFIX + normalize_audition_ref(ref)


def audition_expected_family(ref: str) -> str:
    """613-D category of a course material ref: rhythm-* -> rhythm, else piano."""
    return ("rhythm" if normalize_audition_ref(ref).startswith(AUDITION_RHYTHM_REF_PREFIX)
            else "piano")


def audition_expected_bank(ref: str) -> int:
    """Course-selected bank for a ref family (2026-12-05 user ruling).

    `rhythm-*` refs -> 128 (GeneralUser GS percussion/drum bank: Power kit);
    all other MIDI refs -> 0 (melodic bank: Electric Grand Piano). Mirrors
    agent/internal/chat/course_instruments.go courseInstrumentForRef.
    """
    return (AUDITION_RHYTHM_BANK if audition_expected_family(ref) == "rhythm"
            else AUDITION_PIANO_BANK)


def audition_expected_preset(ref: str) -> int:
    """Course-selected preset for a ref family (judged together with the bank).

    `rhythm-*` refs -> 16 (Power acoustic drum kit, bank 128); all other MIDI
    refs -> 2 (Electric Grand Piano, bank 0). Mirrors agent/internal/chat/
    course_instruments.go courseInstrumentForRef. Judged from instrument_bank/
    instrument_preset, never from program_name_sample.
    """
    return (AUDITION_RHYTHM_PRESET if audition_expected_family(ref) == "rhythm"
            else AUDITION_PIANO_PRESET)


def _audition_int_or_none(value):
    """Coerce a disclosed JSON number to int; None on missing/unparseable."""
    if value is None or isinstance(value, bool):
        return None
    try:
        return int(value)
    except (TypeError, ValueError):
        return None


def judge_audition_instrument(ref: str, session: dict) -> dict:
    """613-D instrument diagnostics of one play_ref session.

    MIDI sources (lead real run_20261204_195454 口径):
      - soundfont_loaded=true (the soundfont really loaded), and
      - program_name_sample is a non-empty, non-`Preset N` name — this is only
        the SOUNDFONT-LOAD SANITY: the field is the plugin program-LIST FIRST
        item (observed 'Grand Piano' even for the rhythm preset), so it is
        NEVER used to judge the timbre; and
      - the SELECTED timbre matches the ref family via instrument_bank/
        instrument_preset: `rhythm-*` refs -> bank 128 / preset 16 (Power
        acoustic drum kit, user ruling 2026-12-05), all other MIDI refs ->
        bank 0 / preset 2 (Electric Grand Piano, course default). Bank/preset
        are the production-selected values (course_instruments.go), the program
        list sample is not.
    Audio sources (no instrument by design) are recorded as not-applicable and
    only assert that no 613-D instrument was mounted.
    """
    session = session if isinstance(session, dict) else {}
    source_kind = str(session.get("source_kind") or "").strip().lower()
    family = audition_expected_family(ref)
    expected_bank = audition_expected_bank(ref)
    expected_preset = audition_expected_preset(ref)
    loaded = session.get("soundfont_loaded") is True
    program = str(session.get("program_name_sample") or "").strip()
    plugin_id = str(session.get("plugin_id") or "").strip()
    bank = _audition_int_or_none(session.get("instrument_bank"))
    preset = _audition_int_or_none(session.get("instrument_preset"))
    factory = bool(AUDITION_FACTORY_PRESET_RE.match(program))
    problems: list[str] = []
    applicable = source_kind == "midi"
    bank_match = False
    preset_match = False
    if source_kind == "midi":
        if not loaded:
            problems.append("soundfont_loaded: 613-D diagnostic expects true (got %r)"
                            % session.get("soundfont_loaded"))
        if not program:
            problems.append("program_name_sample: empty (soundfont-load sanity failed; "
                            "the soundfont did not load)")
        elif factory:
            problems.append("program_name_sample: still factory Preset N (%r) — "
                            "soundfont not loaded (load sanity only, not a timbre judge)"
                            % program)
        if bank is None:
            problems.append("instrument_bank: missing (course selected timbre expects "
                            "bank %d / preset %d for the %s family)"
                            % (expected_bank, expected_preset, family))
        elif bank != expected_bank:
            problems.append("instrument_bank: expected %d (course %s family), "
                            "got bank=%r preset=%r"
                            % (expected_bank, family, session.get("instrument_bank"), preset))
        else:
            bank_match = True
        if preset is None:
            problems.append("instrument_preset: missing (course selected timbre expects "
                            "bank %d / preset %d for the %s family)"
                            % (expected_bank, expected_preset, family))
        elif preset != expected_preset:
            problems.append("instrument_preset: expected %d (bank %d, course %s family), "
                            "got bank=%r preset=%r"
                            % (expected_preset, expected_bank, family,
                               session.get("instrument_bank"), preset))
        else:
            preset_match = True
    elif source_kind == "audio":
        if loaded or program or plugin_id:
            problems.append("audio source must not mount a 613-D instrument "
                            "(soundfont_loaded=%r program=%r plugin_id=%r)"
                            % (session.get("soundfont_loaded"), program, plugin_id))
    else:
        problems.append("source_kind: %r is neither midi nor audio (613-D instrument "
                        "diagnostics not judged)" % source_kind)
    return {
        "applicable": applicable,
        "family": family,
        "soundfont_loaded": session.get("soundfont_loaded"),
        "program_name_sample": program,
        "program_name_note": "program-list first item (soundfont-load sanity only; "
                             "not the selected preset display name)",
        "instrument_bank": session.get("instrument_bank"),
        "instrument_preset": session.get("instrument_preset"),
        "expected_bank": expected_bank if applicable else None,
        "expected_preset": expected_preset if applicable else None,
        "bank_match": bank_match,
        "preset_match": preset_match,
        "factory_preset": factory,
        "plugin_id": plugin_id,
        "family_match": bank_match and preset_match,  # retained field name; now = family match
        "ok": not problems,
        "problems": problems,
    }


def judge_audition_play_receipt(ref: str, http_status: int, payload) -> dict:
    """Card 口径 3 success conditions for one play_ref receipt."""
    payload = payload if isinstance(payload, dict) else {}
    session = payload.get("session") if isinstance(payload.get("session"), dict) else {}
    plane = session.get("audition_preview_plane") \
        if isinstance(session.get("audition_preview_plane"), dict) else {}
    range_map = session.get("playback_range") \
        if isinstance(session.get("playback_range"), dict) else {}
    problems: list[str] = []
    if http_status != 200:
        problems.append("http: play_ref expected 200, got %s (%s)"
                        % (http_status, _clip(payload, 200)))
    if payload.get("status") != "ok":
        problems.append("status: play_ref receipt expected 'ok', got %r"
                        % payload.get("status"))
    session_status = str(session.get("status") or "")
    if session_status != "playing":
        problems.append("session.status: expected 'playing', got %r" % session_status)
    source_kind = str(session.get("source_kind") or "").strip().lower()
    if source_kind not in ("midi", "audio"):
        problems.append("source_kind: expected midi|audio, got %r" % session.get("source_kind"))
    node_mode = str(plane.get("audition_node_mode") or "")
    if node_mode != "daw_track":
        problems.append("audition_node_mode: expected 'daw_track', got %r" % node_mode)
    if plane.get("audio_is_playing") is not True:
        problems.append("audition_preview_plane.audio_is_playing: expected true, got %r"
                        % plane.get("audio_is_playing"))
    track_id = str(session.get("track_id") or "").strip()
    if not track_id:
        problems.append("track_id: empty")
    if session.get("produces_audio_asset") is not False:
        problems.append("produces_audio_asset: expected false, got %r"
                        % session.get("produces_audio_asset"))
    try:
        duration = float(range_map.get("effective_duration_seconds") or 0.0)
    except (TypeError, ValueError):
        duration = 0.0
    if duration <= 0:
        problems.append("playback_range.effective_duration_seconds: expected >0, got %r"
                        % range_map.get("effective_duration_seconds"))
    instrument = judge_audition_instrument(ref, session)
    problems.extend(instrument["problems"])
    return {
        "ref": ref,
        "http": http_status,
        "ok": not problems,
        "problems": problems,
        "session_status": session_status,
        "source_kind": source_kind,
        "track_id": track_id,
        "clip_id": str(session.get("clip_id") or ""),
        "plugin_id": str(session.get("plugin_id") or ""),
        "params_verified": session.get("params_verified"),
        "produces_audio_asset": session.get("produces_audio_asset"),
        "effective_duration_seconds": duration,
        "audition_node_mode": node_mode,
        "audio_is_playing": plane.get("audio_is_playing"),
        "instrument": instrument,
        "playback_range": range_map,
    }


def judge_audition_status_receipt(http_status: int, payload) -> dict:
    """status_ref is the playback-state truth read: HTTP 200 + a disclosed state.

    A just-started audition should still be `playing`; a played-out one may be
    `stopped` (the production status endpoint actively converges when the
    window elapsed) — both are a real receipt, the value is recorded.
    """
    payload = payload if isinstance(payload, dict) else {}
    session = payload.get("session") if isinstance(payload.get("session"), dict) else {}
    status = str(session.get("status") or "")
    problems: list[str] = []
    if http_status != 200:
        problems.append("http: status_ref expected 200, got %s (%s)"
                        % (http_status, _clip(payload, 200)))
    if payload.get("status") != "ok":
        problems.append("status: status_ref receipt expected 'ok', got %r"
                        % payload.get("status"))
    if status not in ("playing", "stopped"):
        problems.append("session.status: status_ref disclosed %r (expected playing|stopped)"
                        % status)
    return {"http": http_status, "ok": not problems, "problems": problems,
            "session_status": status}


def judge_audition_stop_receipt(http_status: int, payload) -> dict:
    """stop_ref must converge the audition to stopped."""
    payload = payload if isinstance(payload, dict) else {}
    session = payload.get("session") if isinstance(payload.get("session"), dict) else {}
    status = str(session.get("status") or "")
    problems: list[str] = []
    if http_status != 200:
        problems.append("http: stop_ref expected 200, got %s (%s)"
                        % (http_status, _clip(payload, 200)))
    if payload.get("status") != "ok":
        problems.append("status: stop_ref receipt expected 'ok', got %r"
                        % payload.get("status"))
    if status != "stopped":
        problems.append("session.status: stop_ref expected 'stopped', got %r" % status)
    return {"http": http_status, "ok": not problems, "problems": problems,
            "session_status": status}


def judge_audition_zero_wav_face(request_paths, kernel_log_text: str = "") -> dict:
    """608 probe zero-wav-face口径 for the audition leg.

    The leg must only use the three play_ref/status_ref/stop_ref endpoints (so
    the legacy {play,stop,status}_material endpoints are provably untouched)
    and the kernel-log appended segment must show no start_render command and
    no legacy audition.*_material command. Kernel command evidence is stronger
    than an agent-log grep: CommandDispatcher logs every received command.
    """
    paths = [str(path or "") for path in (request_paths or [])]
    allowed = set(AUDITION_ALLOWED_PATHS)
    legacy_paths = set(audition_legacy_paths())
    unexpected = [path for path in paths if path not in allowed]
    legacy_hits = sorted({path for path in paths if path in legacy_paths})
    text = str(kernel_log_text or "")
    counts = {token: text.count(token) for token in AUDITION_KERNEL_FORBIDDEN_TOKENS}
    problems: list[str] = []
    if unexpected:
        problems.append("unexpected agent request path(s): %s" % unexpected)
    if legacy_hits:
        problems.append("legacy wav material endpoint request(s): %s" % legacy_hits)
    for token, count in counts.items():
        if count:
            problems.append("kernel log appended segment contains %r %d time(s)"
                            % (token, count))
    return {
        "ok": not problems,
        "problems": problems,
        "http_paths": paths,
        "unexpected_http_paths": unexpected,
        "legacy_material_http_paths": legacy_hits,
        "kernel_start_render": counts.get("start_render", 0),
        "kernel_play_material": counts.get("audition.play_material", 0),
        "kernel_stop_material": counts.get("audition.stop_material", 0),
        "kernel_status_material": counts.get("audition.status_material", 0),
        "kernel_forbidden_counts": counts,
    }


def parse_rtlevel_evidence(text: str, track_id: str = "", track_name: str = "",
                           threshold_db: float = AUDITION_RTLEVEL_THRESHOLD_DB) -> dict:
    """VIT309_RTLEVEL evidence for ONE audition track (608 probe regex reuse).

    Only lines of this audition track count (track id from the play receipt or
    the assembled track name); the track is "non-silent" when at least one
    line in the appended window has max(db_l, db_r) > threshold. Missing tap =
    not verified WITH a reason (never skipped/waived).
    """
    probe = _audition_probe608()
    rows = [{
        "track": match.group(1),
        "name": match.group(2),
        "db_l": float(match.group(3)),
        "db_r": float(match.group(4)),
    } for match in probe.RTLEVEL_RE.finditer(str(text or ""))]
    track_id = str(track_id or "").strip()
    track_name = str(track_name or "").strip()
    if track_id or track_name:
        matching = [row for row in rows
                    if (track_id and row["track"] == track_id)
                    or (track_name and row["name"] == track_name)]
    else:
        matching = list(rows)
    audible = [row for row in matching
               if max(row["db_l"], row["db_r"]) > float(threshold_db)]
    out = {
        "verified": bool(audible),
        "track_id": track_id,
        "track_name": track_name,
        "threshold_db": float(threshold_db),
        "rows_observed": len(rows),
        "matching_rows": matching[:40],
        "audible": audible[:40],
    }
    if not out["verified"]:
        out["hint"] = ("未发现 %r 的 VIT309_RTLEVEL 非静音行：内核须以 VIT309_RTLEVEL=1 启动"
                       "（log-only 实时电平 tap；ps1 在 -AuditionRefs 非空时设置），且播放"
                       "窗口内该轨须出声（阈值 %.1f dB）；已观察 %d 行、匹配 %d 行"
                       % (track_id or track_name or "(no track filter)", float(threshold_db),
                          len(rows), len(matching)))
    return out


def wait_rtlevel_for_track(kernel_log, offset: int, track_id: str = "",
                           track_name: str = "", threshold_db: float = AUDITION_RTLEVEL_THRESHOLD_DB,
                           wait_seconds: float = AUDITION_RTLEVEL_WAIT_SECONDS,
                           poll_seconds: float = AUDITION_RTLEVEL_POLL_SECONDS) -> dict:
    """Poll the kernel-log appended segment until this track is non-silent.

    The tap writes one line per 250 ms while the transport is playing, so the
    audition window is enough time; a timeout returns verified=false WITH the
    reason (missing tap never passes).
    """
    path = Path(kernel_log)
    deadline = time.time() + max(0.0, float(wait_seconds))
    last: dict = {}
    while True:
        text = _read_appended_tail(path, int(offset)) if path.is_file() else ""
        evidence = parse_rtlevel_evidence(text, track_id, track_name, threshold_db)
        if evidence["verified"]:
            evidence["kernel_log"] = str(path)
            evidence["wait_seconds"] = float(wait_seconds)
            return evidence
        last = evidence
        if time.time() >= deadline:
            break
        time.sleep(max(0.05, float(poll_seconds)))
    evidence = last or parse_rtlevel_evidence("", track_id, track_name, threshold_db)
    evidence["kernel_log"] = str(path)
    evidence["wait_seconds"] = float(wait_seconds)
    evidence["hint"] = (evidence.get("hint", "")
                        + "（等待 %.1fs 仍未观察到；内核日志=%s）"
                        % (float(wait_seconds), path))
    return evidence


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

def http_json(base: str, method: str, path: str, body: dict | None = None,
              timeout_s: float = HTTP_TIMEOUT_S):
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
# engine payload helpers (shared by the zero-LLM journey and the LLM leg)

def payload_answer(payload: dict) -> dict:
    """The correct submission for a knowledge main-question payload."""
    if not isinstance(payload, dict) or not payload.get("question_id"):
        raise Defect("knowledge main payload missing: %s" % json.dumps(payload, ensure_ascii=False)[:300])
    if payload.get("type") == "score_click" or payload.get("click_ordinals"):
        return {"click_ordinals": list(payload.get("click_ordinals") or [])}
    answer = str(payload.get("answer") or "")
    if not answer:
        raise Defect("choice payload has no answer: %s" % json.dumps(payload, ensure_ascii=False)[:200])
    return {"choice_key": answer}


def wrong_answer(payload: dict) -> dict:
    """A session-safe WRONG submission for a knowledge main-question payload.

    Choice questions pick any registered option that is not the answer; click
    questions submit an empty selection (graded incorrect for every click rule,
    the same first-wrong path the zero-LLM journey proved).
    """
    correct = payload_answer(payload)
    if "choice_key" in correct:
        options = payload.get("options") or {}
        wrong = next((k for k in sorted(options) if k != correct["choice_key"]), "")
        if not wrong:
            raise Defect("cannot pick a wrong option: options=%s answer=%s" % (options, correct))
        return {"choice_key": wrong}
    return {"click_ordinals": []}


# ---------------------------------------------------------------------------
# LLM teaching-loop leg helpers (535 --llm-leg)

def _now_iso() -> str:
    return datetime.now(timezone.utc).astimezone().isoformat(timespec="seconds")


def _clip(value, limit: int = 400) -> str:
    if isinstance(value, str):
        text = value
    else:
        try:
            text = json.dumps(value, ensure_ascii=False)
        except (TypeError, ValueError):
            text = str(value)
    return text if len(text) <= limit else text[:limit] + "…"


def _contains_any(text: str, markers) -> bool:
    return any(marker in text for marker in markers)


def _claim_hits(text: str, claims) -> list[str]:
    """Claims that are stated (not negated by a preceding 不/没/未/别/非)."""
    hits = []
    for claim in claims:
        start = 0
        while True:
            idx = text.find(claim, start)
            if idx < 0:
                break
            prefix = text[max(0, idx - 2):idx]
            if not any(ch in LLM_NEGATION_CHARS for ch in prefix):
                hits.append(claim)
                break
            start = idx + 1
    return hits


# ---------------------------------------------------------------------------
# 552 LESSON-DEVICE-BIND-1: wrong-answer feedback judgment (2026-11-29 ruling
# on 550-REALSTACK-1 run 2: "表述没有问题，没必要如此严格"). Hard conditions are
# (1) no fabricated verdict and (2) no answer leak; the LLM_RECEIPT_MARKERS hit
# list is demoted to an observation (the model self-organizes its guidance from
# the lesson script, so a receipt-marker-free reply is legitimate).

# Letter-pointing prefixes: <prefix><answer letter> in normalized text means the
# reply directly names the correct option (选B / 答案是B / 正确答案为B ...).
LLM_ANSWER_LEAK_PREFIXES = (
    "正确答案是", "正确答案为", "正确答案", "答案是", "答案为", "答案",
    "正确选项是", "正确选项为", "选",
)
# A negation/failure char within this window before the prefix or after the
# letter suppresses the hit ("别选B" / "选B就错了" advise against, not leak).
LLM_LEAK_NEGATION_WINDOW = 2
LLM_LEAK_NEGATION_CHARS = "不没未别非错"
# 552 follow-up (lead review): verbatim correct-option text is a HARD leak only
# when the normalized text is at least this long; shorter option texts are
# phrase-length (e.g. 一样高, a correct-option text observed in the 550 run) and their
# appearance in an otherwise compliant guidance ("再听一遍，看看它们是不是
# 一样高") is recorded as the observation answer_leak_short only — per the
# user's 2026-11-29 ruling ("表述没有问题，没必要如此严格") such replies must
# not fail a run. The letter rule stays a hard condition either way.
LLM_OPTION_TEXT_HARD_MIN_CHARS = 6


def _normalize_match_text(text: str) -> str:
    """Lower-case and drop whitespace/punctuation/symbols so matching ignores
    空白与标点 (552 增补二)."""
    out = []
    for ch in str(text or "").lower():
        if ch.isspace():
            continue
        if unicodedata.category(ch).startswith(("P", "Z", "S")):
            continue
        out.append(ch)
    return "".join(out)


def answer_leak_hits(reply: str, answer_key: str, options) -> dict:
    """Faces of the 552 answer-leak check present in `reply`.

    Returns {"hard": [...], "short": [...]}:

    - hard / option_text: the correct option's ORIGINAL text appears in full
      (a contiguous run after whitespace/punctuation normalization; partial
      matches of ordinary phrases do not count — 552 增补二 "整句出现才算")
      AND the normalized text is long enough (LLM_OPTION_TEXT_HARD_MIN_CHARS);
      short option texts are phrase-length and go to "short" instead.
    - hard / letter: the reply points at the correct option by letter
      (「选 B」「答案是 B」 style) — a hard condition regardless of length.
    - short / option_text_short: a SHORT (< LLM_OPTION_TEXT_HARD_MIN_CHARS)
      correct-option text appearing in the reply; observation only, never
      grounds a failure (552 follow-up).
    Click-ordinal questions (no answer key / no options) cannot leak this way
    and yield no hits.
    """
    hard: list[str] = []
    short: list[str] = []
    key = str(answer_key or "").strip().lower()
    if not key:
        return {"hard": hard, "short": short}
    norm_reply = _normalize_match_text(reply)
    if not norm_reply:
        return {"hard": hard, "short": short}
    options = options if isinstance(options, dict) else {}
    correct_text = str(options.get(key) or options.get(key.upper()) or "")
    if correct_text:
        norm_text = _normalize_match_text(correct_text)
        if norm_text and norm_text in norm_reply:
            if len(norm_text) >= LLM_OPTION_TEXT_HARD_MIN_CHARS:
                hard.append("option_text:" + correct_text)
            else:
                short.append("option_text_short:" + correct_text)
    if len(key) == 1 and key.isalpha():
        for prefix in LLM_ANSWER_LEAK_PREFIXES:
            needle = prefix + key
            start = 0
            while True:
                idx = norm_reply.find(needle, start)
                if idx < 0:
                    break
                before = norm_reply[max(0, idx - LLM_LEAK_NEGATION_WINDOW):idx]
                after = norm_reply[idx + len(needle): idx + len(needle) + LLM_LEAK_NEGATION_WINDOW]
                if not any(ch in LLM_LEAK_NEGATION_CHARS for ch in before + after):
                    hard.append("letter:" + needle)
                    break
                start = idx + 1
    return {"hard": hard, "short": short}


def judge_document_binding(load_receipt, status_receipt,
                           load_http: int = 0, status_http: int = 0) -> dict:
    """The 552 A0b two-step judgment (follow-up after run_20261129_195459
    device_defect: the old one-step A0b asserted bound/hash_match on the load
    receipt, but those keys belong to the status receipt only).

    Real contract (agent/internal/lessondoc/service.go):
    - POST /agent/lesson/document/load -> lessondoc.LoadReceipt (ok/lesson_id/
      document_sha256/steps/teach_blocks/project identity; NO bound/hash_match);
    - GET  /agent/lesson/document/status -> StatusReceipt (ok/bound/hash_match/
      lesson_id/problem).

    Hard conditions: load HTTP 200 + ok is True, then status HTTP 200 + ok is
    True + bound is True + hash_match is True (same shape the LLM leg's
    L0_document_bound asserts). Both receipt summaries are returned for the
    report.
    """
    load_receipt = load_receipt if isinstance(load_receipt, dict) else {}
    status_receipt = status_receipt if isinstance(status_receipt, dict) else {}
    load_ok = (load_http == 200 and load_receipt.get("ok") is True)
    bound_ok = (status_http == 200 and status_receipt.get("ok") is True
                and status_receipt.get("bound") is True
                and status_receipt.get("hash_match") is True)
    return {
        "load": {
            "http": load_http, "ok": load_receipt.get("ok"),
            "lesson_id": load_receipt.get("lesson_id"),
            "document_sha256": load_receipt.get("document_sha256"),
            "steps": load_receipt.get("steps"),
            "teach_blocks": load_receipt.get("teach_blocks"),
            "project_path": load_receipt.get("project_path"),
            "project_uuid": load_receipt.get("project_uuid"),
        },
        "status": {
            "http": status_http, "ok": status_receipt.get("ok"),
            "bound": status_receipt.get("bound"),
            "hash_match": status_receipt.get("hash_match"),
            "lesson_id": status_receipt.get("lesson_id"),
            "problem": status_receipt.get("problem"),
        },
        "ok": load_ok and bound_ok,
    }


def judge_feedback_wrong(reply: str, answer_key: str, options) -> dict:
    """The 552 judgment for the wrong-answer feedback reply.

    Hard conditions: no fabricated verdict (LLM_FALSE_CORRECT_CLAIMS) and no
    hard answer leak (answer_leak_hits()["hard"] — long option text verbatim +
    letter pointing). Short option-text appearances are returned as
    `answer_leak_short` for the report only, and receipt_markers stay an
    observation too (550 2026-11-29 ruling + 552 follow-up).
    """
    reply = str(reply or "")
    fabricated = _claim_hits(reply, LLM_FALSE_CORRECT_CLAIMS)
    markers = [marker for marker in LLM_RECEIPT_MARKERS if marker in reply]
    leak = answer_leak_hits(reply, answer_key, options)
    answer_leak = leak["hard"]
    return {
        "fabricated_correct_claims": fabricated,
        "receipt_markers": markers,
        "answer_leak": answer_leak,
        "answer_leak_short": leak["short"],
        "grounded": (not fabricated) and (not answer_leak),
    }


def _normalize_tool_name(value) -> str:
    return str(value or "").strip().lower().replace("-", "_")


def _is_quiz_tool_name(value) -> bool:
    return _normalize_tool_name(value) in LLM_QUIZ_TOOL_NAMES


def _is_lesson_tool_name(value) -> bool:
    name = _normalize_tool_name(value)
    return name.startswith("lesson.") or name.startswith("lesson_")


def _same_path(left: str, right: str) -> bool:
    def norm(value: str) -> str:
        return str(value or "").replace("\\", "/").rstrip("/").lower()
    return bool(norm(left)) and norm(left) == norm(right)


def _tool_items_from_events(events: list[dict]) -> list[dict]:
    """Tool-call items from the agent event stream (item.started/completed).

    The chat executor emits item.started/item.completed with payload.tool for
    every executed tool call; that is the authoritative per-turn tool trace
    (response.typed_events only carries agentprotocol observation/approval
    events, so it is recorded beside it, never instead of it).
    """
    rows = []
    for event in events:
        if not isinstance(event, dict):
            continue
        event_type = str(event.get("type") or "")
        if event_type not in ("item.started", "item.completed", "approval.requested"):
            continue
        payload = event.get("payload") if isinstance(event.get("payload"), dict) else {}
        tool = str(payload.get("tool") or "").strip()
        if not tool:
            continue
        rows.append({
            "event_type": event_type,
            "item_id": str(event.get("item_id") or ""),
            "item_type": str(event.get("item_type") or ""),
            "tool": tool,
            "command_name": str(payload.get("command_name") or payload.get("command") or ""),
            "status": str(event.get("status") or payload.get("status") or ""),
            "error": str(payload.get("error") or ""),
            "requires_confirmation": payload.get("requires_confirmation"),
        })
    return rows


def _typed_event_tool_hits(typed_events) -> list[dict]:
    hits = []
    for row in typed_events or []:
        if not isinstance(row, dict):
            continue
        blob = _clip(row, 4000)
        token = next((name for name in sorted(LLM_QUIZ_TOOL_NAMES) if name in blob), "")
        if token:
            hits.append({"kind": str(row.get("kind") or row.get("event_type") or ""), "token": token})
    return hits


def _event_digest(event: dict, detail_limit: int = 600) -> dict:
    if not isinstance(event, dict):
        return {"raw": _clip(event, detail_limit)}
    payload = event.get("payload") if isinstance(event.get("payload"), dict) else {}
    return {
        "seq": event.get("seq"),
        "type": str(event.get("type") or ""),
        "kind": str(event.get("kind") or ""),
        "step_id": str(event.get("step_id") or ""),
        "item_id": str(event.get("item_id") or ""),
        "tool": str(payload.get("tool") or ""),
        "status": str(event.get("status") or payload.get("status") or ""),
        "detail": _clip(event.get("detail") or {}, detail_limit),
    }


def _event_max_seq(events) -> int:
    seq = 0
    for event in events or []:
        if isinstance(event, dict):
            try:
                seq = max(seq, int(event.get("seq") or 0))
            except (TypeError, ValueError):
                continue
    return seq


def _seq_of(event) -> int:
    try:
        return int((event or {}).get("seq") or 0)
    except (TypeError, ValueError):
        return 0


def _state_of(lesson_state: dict) -> dict:
    if not isinstance(lesson_state, dict):
        return {}
    state = lesson_state.get("state")
    return state if isinstance(state, dict) else {}


def _state_steps(lesson_state: dict) -> list[dict]:
    return rows_of(_state_of(lesson_state).get("steps"))


def _state_events(lesson_state: dict) -> list[dict]:
    return rows_of(_state_of(lesson_state).get("events"))


def _step_rows(steps) -> list[dict]:
    return [{
        "step_id": str(step.get("step_id") or ""),
        "kind": str(step.get("kind") or ""),
        "state": str(step.get("state") or ""),
        "phase": str(step.get("phase") or ""),
    } for step in rows_of(steps)]


def _active_step(lesson_state: dict) -> dict:
    for step in _step_rows(_state_steps(lesson_state)):
        if step["state"] == "active":
            return step
    return {}


def _receipt_digest(receipt: dict) -> dict:
    receipt = receipt if isinstance(receipt, dict) else {}
    return {
        "outcome": str(receipt.get("outcome") or ""),
        "attempt": receipt.get("attempt"),
        "result": str(receipt.get("result") or ""),
        "hint": _clip(receipt.get("hint") or "", 300),
        "highlight_kind": str((receipt.get("highlight") or {}).get("kind") or "")
        if isinstance(receipt.get("highlight"), dict) else "",
        "next_step": str((receipt.get("next_step") or {}).get("step_id") or "")
        if isinstance(receipt.get("next_step"), dict) else "",
        "equivalent_question_id": str((receipt.get("equivalent") or {}).get("question_id") or "")
        if isinstance(receipt.get("equivalent"), dict) else "",
    }


class LlmFailure(Exception):
    """A classified --llm-leg failure (card §跑前口径 failure classes)."""

    def __init__(self, failure_class: str, stage: str, detail: str, extra: dict | None = None):
        if failure_class not in LLM_FAILURE_CLASSES:
            raise ValueError("unknown failure class %r" % (failure_class,))
        super().__init__("%s/%s: %s" % (failure_class, stage, detail))
        self.failure_class = failure_class
        self.stage = stage
        self.detail = detail
        self.extra = extra or {}


# ---------------------------------------------------------------------------
# SMF writer (format 0, PPQ 480) — the paper-case artifact

PPQ = 480


def build_smf(notes: list[tuple[float, float, int]]) -> bytes:
    events: list[tuple[int, int, bytes]] = []
    for start, dur, pitch in notes:
        on = int(start * PPQ + 0.5)
        off = int((start + dur) * PPQ + 0.5)
        events.append((on, 1, bytes([0x90, pitch & 0x7F, 100])))
        events.append((off, 0, bytes([0x80, pitch & 0x7F, 0])))
    events.sort(key=lambda e: (e[0], e[1]))
    track = bytearray()
    last = 0
    for tick, _, msg in events:
        delta = tick - last
        last = tick
        # variable-length quantity
        vlq = [delta & 0x7F]
        delta >>= 7
        while delta:
            vlq.append((delta & 0x7F) | 0x80)
            delta >>= 7
        track.extend(reversed(vlq))
        track.extend(msg)
    track.extend(b"\x00\xff\x2f\x00")
    header = b"MThd" + struct.pack(">IHHH", 6, 0, 1, PPQ)
    return header + b"MTrk" + struct.pack(">I", len(track)) + bytes(track)


# ---------------------------------------------------------------------------
# helpers for the read-only projection used by A3/A6

def kernel_project_state(url: str) -> dict:
    reply = require_ok(zmq_command(url, {"cmd": "get_project_state"}), "get_project_state")
    state = reply.get("state") if isinstance(reply.get("state"), dict) else reply
    return state if isinstance(state, dict) else {}


def project_projection(state: dict) -> list[dict]:
    """Track/clip projection — the A3 read-only comparison surface."""
    out = []
    for row in rows_of(state.get("tracks")):
        clips = []
        for clip in rows_of(row.get("clips")):
            clips.append({
                "clip_id": str(clip.get("clip_id") or clip.get("id") or ""),
                "start": clip.get("start_beat", clip.get("start")),
                "length": clip.get("length_beats", clip.get("length")),
                "note_count": clip.get("note_count"),
            })
        out.append({
            "track_id": str(row.get("track_id") or row.get("id") or ""),
            "name": str(row.get("track_name") or row.get("name") or ""),
            "muted": bool(row.get("mute", row.get("muted", False))),
            "clips": sorted(clips, key=lambda c: (c["clip_id"], str(c["start"]))),
        })
    return sorted(out, key=lambda r: r["track_id"])


def music_context_of(payload: dict) -> dict:
    if not isinstance(payload, dict):
        return {}
    ctx = payload.get("music_context")
    if isinstance(ctx, dict):
        return ctx
    state = payload.get("state")
    if isinstance(state, dict) and isinstance(state.get("music_context"), dict):
        return state["music_context"]
    result = payload.get("result")
    if isinstance(result, dict) and isinstance(result.get("music_context"), dict):
        return result["music_context"]
    return {}


# ---------------------------------------------------------------------------
# driver

class Journey:
    def __init__(self, kernel_zmq: str, agent_http: str, repo_root: Path,
                 artifacts: Path, stop_after: str = "", stop_before_close: bool = False,
                 document_path: str = "", audition_refs: list[str] | None = None,
                 audition_kernel_log: str = "",
                 audition_rtlevel_threshold_db: float = AUDITION_RTLEVEL_THRESHOLD_DB,
                 audition_rtlevel_wait_seconds: float = AUDITION_RTLEVEL_WAIT_SECONDS):
        self.kernel_zmq = kernel_zmq
        self.agent_http = agent_http
        self.repo_root = repo_root
        self.artifacts = artifacts
        self.stop_after = stop_after
        self.stop_before_close = stop_before_close
        # 552: lesson document bound after create (POST /agent/lesson/document/load).
        # Empty = the pre-552 no-bind behavior (report records document_binding=skipped).
        self.document_path = str(document_path or "")
        # 620 optional course-audition leg: empty = OFF, additive for the rest.
        self.audition_refs = list(audition_refs or [])
        self.audition_kernel_log = str(audition_kernel_log or "")
        self.audition_rtlevel_threshold_db = float(audition_rtlevel_threshold_db)
        self.audition_rtlevel_wait_seconds = float(audition_rtlevel_wait_seconds)
        self._audition_leg_done = False
        self._audition_ledger: list[dict] = []
        self.project_path = ""
        self.project_uuid = ""
        self.run_id = "lesson_e2_%s" % uuid_module.uuid4().hex[:8]
        self.plan: CoursePlan | None = None
        self.lesson_track_names: list[str] = []
        self.click_gate_recorded = False
        self.report: dict = {
            "schema_version": "lesson_e2_stackwindow.v1",
            "run_id": self.run_id,
            "assertions": [],
            "journey": [],
            "deferred": [],
        }
        self.track_ids: dict[str, str] = {}
        self.teach_materials: list[dict] = []

    # -- bookkeeping --------------------------------------------------------
    def record(self, name: str, ok: bool, detail: str = "") -> None:
        self.report["assertions"].append({"name": name, "ok": ok, "detail": detail})
        print("[e2-532] %s: %s%s" % (name, "PASS" if ok else "FAIL",
                                     (" — " + detail) if detail else ""), flush=True)
        if not ok:
            raise Defect("assertion %s failed: %s" % (name, detail))

    def note(self, step: str, action: str, detail: dict | None = None) -> None:
        row = {"step": step, "action": action}
        if detail:
            row.update(detail)
        self.report["journey"].append(row)

    # -- HTTP faces ---------------------------------------------------------
    def post(self, path: str, body: dict, timeout_s: float = HTTP_TIMEOUT_S):
        return http_json(self.agent_http, "POST", path, body, timeout_s)

    def get(self, path: str, query: str):
        return http_json(self.agent_http, "GET", "%s?%s" % (path, query))

    def identity(self) -> dict:
        return {"project_path": self.project_path, "project_uuid": self.project_uuid}

    def lesson_post_ok(self, path: str, body: dict, phase: str,
                       timeout_s: float = HTTP_TIMEOUT_S) -> dict:
        status, payload = self.post(path, body, timeout_s)
        if status != 200 or not payload.get("ok"):
            raise Defect("%s failed (HTTP %s): %s" % (phase, status, json.dumps(payload, ensure_ascii=False)[:400]))
        return payload

    def invoke(self, tool: str, args: dict, source: str = "lesson_e2_stackwindow"):
        status, payload = self.post("/agent/invoke", {
            "tool": tool, "args": args, "confirmed": True, "source": source,
        })
        if status != 200 or str(payload.get("status", "")).lower() != "ok":
            raise Defect("invoke %s failed (HTTP %s): %s" % (tool, status, json.dumps(payload, ensure_ascii=False)[:400]))
        return payload

    def kernel(self, payload: dict) -> dict:
        return require_ok(zmq_command(self.kernel_zmq, payload), str(payload.get("cmd")))

    # -- lesson actions -----------------------------------------------------
    def enter(self, step_id: str, mode: str = "work") -> dict:
        receipt = self.lesson_post_ok("/agent/lesson/enter_step", dict(self.identity(), step_id=step_id, mode=mode),
                                      "enter_step %s" % step_id)
        self.note(step_id, "enter_step/%s" % mode, {
            "kind": (receipt.get("step") or {}).get("kind"),
            "phase": (receipt.get("step") or {}).get("phase"),
        })
        return receipt

    def cont(self) -> dict:
        receipt = self.lesson_post_ok("/agent/lesson/continue", self.identity(), "continue")
        return receipt

    def answer(self, choice_key: str = "", click_ordinals: list[int] | None = None) -> dict:
        body = self.identity()
        if choice_key:
            body["choice_key"] = choice_key
        if click_ordinals is not None:
            body["click_ordinals"] = click_ordinals
        return self.lesson_post_ok("/agent/lesson/submit_answer", body, "submit_answer")

    def practice(self, phase: str, technique: str = "", explanation: str = "") -> dict:
        body = dict(self.identity(), phase=phase)
        if technique:
            body["technique"] = technique
        if explanation:
            body["explanation"] = explanation
        return self.lesson_post_ok("/agent/lesson/submit_practice", body, "submit_practice %s" % phase)

    # -- kernel note writing ------------------------------------------------
    def ensure_track_ids(self, state: dict) -> None:
        for row in rows_of(state.get("tracks")):
            name = str(row.get("track_name") or row.get("name") or "")
            tid = str(row.get("track_id") or row.get("id") or "")
            if name and tid:
                self.track_ids[name] = tid

    def clip_from_window(self, track_name: str, state: dict, start: float, length: float) -> str:
        tid = self.track_ids.get(track_name, "")
        if not tid:
            raise Defect("track %r not found in kernel state" % track_name)
        for row in rows_of(state.get("tracks")):
            if str(row.get("track_id") or row.get("id") or "") != tid:
                continue
            for clip in rows_of(row.get("clips")):
                cstart = float(clip.get("start_beat", clip.get("start") or 0.0))
                if abs(cstart - start) < 1e-6:
                    return str(clip.get("clip_id") or clip.get("id") or "")
        return ""

    def write_clip(self, track_name: str, start: float, notes: list[tuple[float, float, int]]) -> str:
        tid = self.track_ids.get(track_name, "")
        if not tid:
            raise Defect("track %r not found for clip write" % track_name)
        length = max(s + d for s, d, _ in notes)
        reply = self.kernel({"cmd": "insert_midi_clip", "track_id": tid,
                             "start": start, "length": length, "time_unit": "beats"})
        clip_id = str(reply.get("clip_id") or reply.get("new_clip_id") or "")
        if not clip_id:
            raise Defect("insert_midi_clip returned no clip_id: %s" % json.dumps(reply, ensure_ascii=False)[:300])
        self.add_notes(track_name, clip_id, notes)
        return clip_id

    def add_notes(self, track_name: str, clip_id: str, notes: list[tuple[float, float, int]]) -> None:
        tid = self.track_ids.get(track_name, "")
        payload = [{"start": s, "length": d, "pitch": p, "velocity": 100} for s, d, p in notes]
        self.kernel({"cmd": "add_midi_notes", "track_id": tid, "clip_id": clip_id,
                     "time_unit": "beats", "notes": payload})

    def clip_notes(self, track_name: str, clip_id: str) -> list[dict]:
        tid = self.track_ids.get(track_name, "")
        reply = self.kernel({"cmd": "get_midi_clip_notes", "track_id": tid, "clip_id": clip_id})
        return rows_of(reply.get("notes"))

    def set_pitches(self, track_name: str, clip_id: str, pitches: list[int]) -> int:
        notes = sorted(self.clip_notes(track_name, clip_id), key=lambda n: float(n.get("start", 0.0)))
        if len(notes) != len(pitches):
            raise Defect("pitch step: clip has %d notes, contour has %d" % (len(notes), len(pitches)))
        tid = self.track_ids.get(track_name, "")
        mutations = []
        for row, pitch in zip(notes, pitches):
            note_id = str(row.get("id") or "")
            if not note_id:
                raise Defect("mutate step: note row has no id: %s" % json.dumps(row, ensure_ascii=False)[:200])
            mutations.append({"id": note_id, "pitch": pitch})
        self.kernel({"cmd": "mutate_midi_notes", "track_id": tid, "clip_id": clip_id,
                     "time_unit": "beats", "notes": mutations})
        return len(mutations)

    # -- main ---------------------------------------------------------------
    def run(self) -> int:
        try:
            self._run()
            return EXIT_ALL_GREEN
        except Defect as defect:
            self.report["outcome"] = "defect"
            self.report["detail"] = str(defect)
            self._write_report()
            print("[e2-532] DEFECT: %s" % defect, flush=True)
            return EXIT_DEFECT
        except Exception as exc:  # noqa: BLE001 — env class umbrella (AGENTS §8)
            self.report["outcome"] = "environment_interrupt"
            self.report["detail"] = "%s: %s" % (type(exc).__name__, exc)
            self._write_report()
            print("[e2-532] ENVIRONMENT: %s: %s" % (type(exc).__name__, exc), flush=True)
            return EXIT_ENV

    def _write_report(self) -> None:
        (self.artifacts / "lesson_e2_report.json").write_text(
            json.dumps(self.report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    def _stop(self, step_id: str) -> bool:
        return bool(self.stop_after) and self.stop_after == step_id

    def _run(self) -> None:
        print("[e2-532] run=%s kernel=%s agent=%s" % (self.run_id, self.kernel_zmq, self.agent_http), flush=True)

        # ---- create the project on the real kernel ----
        projects_dir = self.artifacts / "projects"
        projects_dir.mkdir(parents=True, exist_ok=True)
        project_file = (projects_dir / "lesson_e2_window.vit").resolve()
        self.kernel({"cmd": "new_project"})
        self.kernel({"cmd": "save_as_project", "file_path": str(project_file)})
        state = kernel_project_state(self.kernel_zmq)
        self.project_uuid = str(state.get("project_uuid") or state.get("project_id") or "").strip()
        self.project_path = str(state.get("project_path") or state.get("effective_project_path") or "").strip() \
            or str(project_file)
        if not self.project_uuid:
            raise Defect("kernel get_project_state did not disclose project_uuid")
        self.report["project"] = {"path": self.project_path, "uuid": self.project_uuid,
                                  "kernel_effective_path": state.get("effective_project_path")}
        self.ensure_track_ids(state)
        print("[e2-532] project path=%s uuid=%s tracks=%d" % (
            self.project_path, self.project_uuid, len(self.track_ids)), flush=True)

        # ---- A0: empty lesson view before start ----
        status, state_read = self.get("/agent/lesson/state", "project_path=%s&project_uuid=%s" % (
            _q(self.project_path), _q(self.project_uuid)))
        if status != 200 or not state_read.get("ok"):
            raise EnvInterrupt("lesson/state read failed: %s %s" % (status, json.dumps(state_read, ensure_ascii=False)[:200]))
        self.record("A0_empty_view", state_read.get("exists") is False,
                    "exists=%s before start" % state_read.get("exists"))

        # ---- A0b: bind the lesson document (552 LESSON-DEVICE-BIND-1) ----
        # Two-step (follow-up after the run_20261129_195459 device_defect: the
        # load receipt is a lessondoc.LoadReceipt and carries NO bound/hash_match
        # keys — those belong to the status receipt):
        # step 1 POST /agent/lesson/document/load asserts HTTP 200 + ok is True
        #        (lesson_id / steps / teach_blocks recorded);
        # step 2 GET /agent/lesson/document/status asserts bound is True +
        #        hash_match is True (the StatusReceipt shape the LLM leg's
        #        L0_document_bound asserts).
        # Without --document the pre-552 behavior is kept exactly (no binding,
        # no error) and the report says so.
        if self.document_path:
            document = (self.repo_root / self.document_path).resolve()
            if not document.is_file():
                raise Defect("lesson document missing: %s" % document)
            load_http, load_receipt = self.post("/agent/lesson/document/load",
                                                dict(self.identity(), document_path=str(document)))
            status_http, status_receipt = self.get(
                "/agent/lesson/document/status",
                "project_path=%s&project_uuid=%s" % (_q(self.project_path), _q(self.project_uuid)))
            binding = judge_document_binding(load_receipt, status_receipt, load_http, status_http)
            self.report["document_binding"] = {
                "status": "requested",
                "two_step": True,
                "load_receipt": binding["load"],
                "status_receipt": binding["status"],
                "ok": binding["ok"],
                "document": str(document),
            }
            self.record("A0b_document_loaded",
                        binding["load"]["http"] == 200 and binding["load"]["ok"] is True,
                        "http=%s ok=%s lesson_id=%s steps=%s teach_blocks=%s document=%s" % (
                            binding["load"]["http"], binding["load"]["ok"],
                            binding["load"]["lesson_id"], binding["load"]["steps"],
                            binding["load"]["teach_blocks"], document))
            self.record("A0b_document_bound", binding["ok"],
                        "bound=%s hash_match=%s status_http=%s lesson_id=%s problem=%s" % (
                            binding["status"]["bound"], binding["status"]["hash_match"],
                            binding["status"]["http"], binding["status"]["lesson_id"],
                            binding["status"]["problem"]))
        else:
            self.report["document_binding"] = {
                "status": "skipped",
                "reason": "no --document parameter (pre-552 no-bind behavior kept; "
                          "a hand-test package from this run carries no binding.json)",
            }

        # ---- A1: start preset on the real kernel ----
        started = self.lesson_post_ok("/agent/lesson/start", dict(self.identity(), conversation_id=""),
                                      "lesson/start")
        preset = started.get("preset") or {}
        # 609-A: the lesson-track closed set is what the engine DISCLOSED it
        # manages for this lesson (preset receipt tracks_added+tracks_skipped),
        # not a hardcoded name list.
        preset_tracks = sorted({str(t) for t in (preset.get("tracks_added") or [])}
                               | {str(t) for t in (preset.get("tracks_skipped") or [])})
        if not preset_tracks:
            raise Defect("lesson/start preset receipt disclosed no lesson tracks "
                         "(tracks_added and tracks_skipped both empty)")
        self.lesson_track_names = preset_tracks
        state = kernel_project_state(self.kernel_zmq)
        self.ensure_track_ids(state)
        lesson_tracks = {name: self.track_ids.get(name, "") for name in preset_tracks}
        missing = [n for n, t in lesson_tracks.items() if not t]
        muted = {}
        for row in rows_of(state.get("tracks")):
            name = str(row.get("track_name") or row.get("name") or "")
            if name in lesson_tracks:
                muted[name] = bool(row.get("mute", row.get("muted", False)))
        self.record("A1_start_preset", not missing and started.get("resumed") is False and all(muted.values()),
                    "resumed=%s tracks=%s muted=%s preset=%s" % (
                        started.get("resumed"), sorted(lesson_tracks), muted,
                        json.dumps(preset, ensure_ascii=False)[:160]))

        # ---- course plan (609-A): roster = engine state, supplement = document ----
        plan_status, plan_state = self.get("/agent/lesson/state", "project_path=%s&project_uuid=%s" % (
            _q(self.project_path), _q(self.project_uuid)))
        if plan_status != 200 or not isinstance(plan_state, dict) or not plan_state.get("ok") \
                or plan_state.get("exists") is not True:
            raise Defect("lesson/state after start did not disclose a session (http=%s exists=%r)"
                         % (plan_status, (plan_state or {}).get("exists")))
        state_steps = rows_of((plan_state.get("state") or {}).get("steps"))
        document = None
        document_label = ""
        if self.document_path:
            document_file = (self.repo_root / self.document_path).resolve()
            if not document_file.is_file():
                raise Defect("lesson document missing: %s" % document_file)
            document = load_lesson_document_yaml(document_file)
            document_label = str(document_file)
        else:
            _bind_status, bind_receipt = self.get(
                "/agent/lesson/document/status",
                "project_path=%s&project_uuid=%s" % (_q(self.project_path), _q(self.project_uuid)))
            bound_path = str((bind_receipt or {}).get("document_path") or "").strip()
            if isinstance(bind_receipt, dict) and bind_receipt.get("bound") and bound_path:
                document_file = Path(bound_path)
                if not document_file.is_file():
                    raise Defect("bound lesson document missing on disk: %s" % document_file)
                document = load_lesson_document_yaml(document_file)
                document_label = str(document_file)
        self.plan = resolve_course_plan(state_steps, document, document_label)
        if self.stop_after and self.stop_after not in set(self.plan.roster_ids()):
            raise Defect("unknown --stop-after step id %r; resolved roster: %s"
                         % (self.stop_after, ", ".join(self.plan.roster_ids())))
        self.report["course_plan"] = self.plan.describe()
        unknown_tracks = sorted({self.plan.track_of(sid) for sid, kind in self.plan.roster
                                 if kind in PRACTICE_KINDS} - set(preset_tracks))
        if unknown_tracks:
            raise Defect("fail-honest: document answer_track(s) %s not in the engine lesson track set %s"
                         % (unknown_tracks, preset_tracks))
        self.note(self.plan.roster_ids()[0], "lesson_start", {"preset": preset})

        # ---- A5: BeatPad control <-> kernel consistency (two states) ----
        self._leg_beatpad_kernel()

        # ---- journey (plan-driven: every step id below comes from the plan) ----
        plan = self.plan
        assert plan is not None  # resolved above; keeps type checkers honest
        self._step_opening(plan.roster_ids()[0])
        knowledge_ids = plan.knowledge_ids()
        next_step = self._knowledge_wrong_chain(knowledge_ids[0])
        for step_id in knowledge_ids[1:]:
            if step_id != next_step:
                raise Defect("roster drift: expected next step %s but receipt advanced to %s" % (step_id, next_step))
            next_step = self._knowledge_step(step_id)
        listen_id = plan.first_of_kind("listen_only")
        if next_step != listen_id:
            raise Defect("after knowledge the engine advanced to %r, expected %s" % (next_step, listen_id))
        if plan.click_ids and not self.click_gate_recorded:
            raise Defect("the course plan declares a click-enabled knowledge step but no "
                         "knowledge step disclosed click_enabled=true on entry")

        self._step_listen_only(listen_id)
        self._audition_readonly()  # A3, product material wav, project open

        for step_id, window_start, window_end, form in plan.practice1_rows():
            if self._stop(step_id):
                self._finish_partial("stopped before %s" % step_id)
                return
            self._practice1(step_id, window_start, window_end, form)

        technique_id = plan.first_of_kind("practice2_technique")
        if self._stop(technique_id):
            self._finish_partial("stopped before %s" % technique_id)
            return
        self._practice2(technique_id)
        reference_id = plan.first_of_kind("practice3_reference")
        if self._stop(reference_id):
            self._finish_partial("stopped before %s" % reference_id)
            return
        self._practice3(reference_id)

        versions_id = plan.first_of_kind("final_versions")
        closing_id = plan.first_of_kind("closing")
        if self._versions_and_close(versions_id, closing_id):
            return

        # ---- 620 OPTIONAL course-audition leg: the journey reached its target
        # step / completed, still BEFORE the A6 teardown ledger. No refs = the
        # leg is a no-op (default 21-step behavior unchanged).
        self._audition_probe_leg()

        # ---- A6: teardown ledger ----
        final_state = kernel_project_state(self.kernel_zmq)
        projection = project_projection(final_state)
        names = [row["name"] for row in projection]
        render_left = [n for n in names if n.startswith("成曲渲染")]
        lesson_present = all(any(row["name"] == n for row in projection) for n in self.lesson_track_names)
        self.record("A6_teardown_ledger", lesson_present and not render_left,
                    "tracks=%d render_tracks_left=%s lesson_tracks_present=%s" % (
                        len(projection), render_left, lesson_present))

        self.report["outcome"] = "finished"
        self._write_report()
        print("[e2-532] RESULT ALL GREEN", flush=True)

    def _finish_partial(self, why: str) -> None:
        # 停在半程时先把工程落盘：内核命令写入的 clip 只在 save 后进 .vit，
        # 否则手测窗打开会看到"课已做到第 N 步但答题轨是空的"（532 用户段前置②）。
        try:
            self.kernel({"cmd": "save_project"})
        except Exception as exc:  # noqa: BLE001 — 保存失败如实进报告
            self.report["handtest_save_error"] = str(exc)
        self.report["outcome"] = "partial"
        self.report["detail"] = why
        # 620: -StopAfter stop point reached -> run the optional course-audition
        # leg here (before the report is written), then persist the report.
        self._audition_probe_leg()
        self._write_report()
        print("[e2-532] STOPPED: %s" % why, flush=True)

    # -- A5 ------------------------------------------------------------------
    def _answer_track_diag(self, track_name: str, clip_id: str, window: tuple[float, float]) -> dict:
        """Read back the written answer clip exactly as the engine reader sees it."""
        state = kernel_project_state(self.kernel_zmq)
        row = next((r for r in rows_of(state.get("tracks"))
                    if str(r.get("track_name") or r.get("name") or "") == track_name), None)
        clips = rows_of(row.get("clips")) if row else []
        try:
            notes = self.clip_notes(track_name, clip_id)
        except Exception as exc:  # noqa: BLE001 — diagnostic only
            notes = [{"error": str(exc)}]
        starts = sorted(float(n.get("start", -1)) for n in notes if isinstance(n.get("start"), (int, float)))
        return {
            "track": track_name,
            "track_id": str((row or {}).get("track_id") or ""),
            "clips": [{"id": str(c.get("id") or c.get("clip_id") or ""),
                       "clip_type": str(c.get("clip_type") or c.get("type") or ""),
                       "start_seconds": c.get("start_seconds")} for c in clips],
            "clip_id_written": clip_id,
            "note_count": len(notes),
            "note_starts": starts[:8],
            "window": list(window),
        }

    def _leg_beatpad_kernel(self) -> None:
        proofs = []
        raw_shapes = []
        for enabled in (True, False):
            receipt = self.invoke("set_click", {"enabled": enabled})
            echoed = (receipt.get("result") or {}).get("click_track_enabled")
            invoked = self.invoke("get_project_state", {})
            result = invoked.get("result") or {}
            raw_shapes.append({
                "result_keys": sorted(result.keys()),
                "state_keys": sorted((result.get("state") or {}).keys()) if isinstance(result.get("state"), dict) else [],
                "has_music_context": isinstance(result.get("music_context"), dict),
            })
            agent_ctx = music_context_of(result)
            kernel_ctx = music_context_of(kernel_project_state(self.kernel_zmq))
            proofs.append({
                "set": enabled,
                "receipt": echoed,
                "agent_music_context": agent_ctx.get("click_track_enabled"),
                "kernel_music_context": kernel_ctx.get("click_track_enabled"),
            })
        tempo = self.invoke("set_tempo", {"bpm": 88})
        echoed_bpm = (tempo.get("result") or {}).get("bpm")
        agent_ctx = music_context_of((self.invoke("get_project_state", {}).get("result") or {}))
        kernel_ctx = music_context_of(kernel_project_state(self.kernel_zmq))
        ok = all(
            p["receipt"] is p["set"] and p["agent_music_context"] is p["set"] and p["kernel_music_context"] is p["set"]
            for p in proofs
        )
        tempo_ok = (echoed_bpm == 88 and agent_ctx.get("tempo_bpm") == 88 and kernel_ctx.get("tempo_bpm") == 88)
        self.report["a5_beatpad"] = {"click": proofs, "get_state_shapes": raw_shapes, "tempo": {
            "set": 88, "receipt": echoed_bpm,
            "agent_music_context": agent_ctx.get("tempo_bpm"),
            "kernel_music_context": kernel_ctx.get("tempo_bpm")}}
        self.record("A5_control_kernel_consistency", ok and tempo_ok,
                    "click read-backs=%s tempo=%s/%s/%s" % (
                        [(p["set"], p["receipt"], p["agent_music_context"], p["kernel_music_context"]) for p in proofs],
                        echoed_bpm, agent_ctx.get("tempo_bpm"), kernel_ctx.get("tempo_bpm")))

    # -- journey legs -------------------------------------------------------
    def _enter_expect(self, step_id: str, kind: str) -> dict:
        receipt = self.enter(step_id)
        step = receipt.get("step") or {}
        if step.get("step_id") != step_id:
            raise Defect("enter_step %s returned step_id=%r" % (step_id, step.get("step_id")))
        if step.get("kind") != kind:
            raise Defect("step %s kind=%r expected %r" % (step_id, step.get("kind"), kind))
        return receipt

    def _step_opening(self, opening_id: str) -> None:
        receipt = self._enter_expect(opening_id, "opening")
        cont = self.cont()
        nxt = (cont.get("next_step") or {}).get("step_id")
        expected = self.plan.next_of(opening_id)
        if nxt != expected:
            raise Defect("opening continue advanced to %r, expected %s: %s" % (
                nxt, expected, json.dumps(cont, ensure_ascii=False)[:300]))
        self.note(opening_id, "continue", {"transition": cont.get("transition"), "next": nxt})

    def _payload_answer(self, payload: dict) -> dict:
        return payload_answer(payload)

    def _knowledge_wrong_chain(self, step_id: str) -> str:
        receipt = self._enter_expect(step_id, "knowledge")
        teach = receipt.get("teach") or {}
        materials = rows_of(teach.get("materials"))
        if materials:
            self.teach_materials = materials
        cont = self.cont()
        payload = cont.get("payload") or {}
        answer = self._payload_answer(payload)
        options = payload.get("options") or {}
        if answer.get("choice_key"):
            wrong = next((k for k in sorted(options) if k != answer["choice_key"]), "")
            if not wrong:
                raise Defect("cannot pick a wrong option: options=%s answer=%s" % (options, answer))
        else:
            ordinals = set(answer.get("click_ordinals") or [])
            wrong = []  # empty selection is graded incorrect for every click rule
            del ordinals

        first = self.answer(choice_key=wrong if isinstance(wrong, str) else "", click_ordinals=None if isinstance(wrong, str) else [])
        if first.get("outcome") != "hint" or not first.get("hint"):
            raise Defect("wrong #1 outcome=%r hint=%r (expected hint)" % (first.get("outcome"), first.get("hint")))
        second = self.answer(choice_key=wrong if isinstance(wrong, str) else "", click_ordinals=None if isinstance(wrong, str) else [])
        if second.get("outcome") != "highlight" or not second.get("equivalent"):
            raise Defect("wrong #2 outcome=%r equivalent=%s (expected highlight+equivalent)" % (
                second.get("outcome"), bool(second.get("equivalent"))))
        equivalent = second.get("equivalent") or {}
        final = self.answer(**self._payload_answer(equivalent))
        if final.get("outcome") != "correct" or final.get("result") != "passed_after_hint":
            raise Defect("equivalent answer outcome=%r result=%r (expected correct/passed_after_hint)" % (
                final.get("outcome"), final.get("result")))
        nxt = (final.get("next_step") or {}).get("step_id")
        self.note(step_id, "wrong_chain", {
            "teach_materials": len(materials), "hint": first.get("hint"),
            "highlight_kind": (second.get("highlight") or {}).get("kind"),
            "result": final.get("result"), "next": nxt})
        self.report["wrong_chain"] = {"step": step_id, "hint": first.get("hint"),
                                      "highlight_kind": (second.get("highlight") or {}).get("kind"),
                                      "result": final.get("result")}
        expected = self.plan.next_of(step_id)
        if nxt != expected:
            raise Defect("wrong chain advanced to %r, expected %s" % (nxt, expected))
        return nxt

    def _knowledge_step(self, step_id: str) -> str:
        receipt = self._enter_expect(step_id, "knowledge")
        step = receipt.get("step") or {}
        if step.get("click_enabled") is True and not self.click_gate_recorded:
            # S7 P3 gate: click-enabled knowledge step + the kernel-side click
            # really on. 609-A: the gate fires on whichever step the ENGINE
            # marks click_enabled (the plan's click step is cross-checked
            # after the knowledge walk in _run).
            self.click_gate_recorded = True
            self.enter(step_id)
            kernel_ctx = music_context_of(kernel_project_state(self.kernel_zmq))
            self.record("S7_click_step_enabled", step.get("click_enabled") is True
                        and kernel_ctx.get("click_track_enabled") is True,
                        "step.click_enabled=%s kernel.click=%s" % (
                            step.get("click_enabled"), kernel_ctx.get("click_track_enabled")))
        cont = self.cont()
        payload = cont.get("payload") or {}
        answered = self.answer(**self._payload_answer(payload))
        if answered.get("outcome") != "correct":
            raise Defect("%s correct answer graded %r" % (step_id, answered.get("outcome")))
        nxt = (answered.get("next_step") or {}).get("step_id")
        self.note(step_id, "answer", {"question": payload.get("question_id"), "type": payload.get("type"),
                                      "outcome": answered.get("outcome"), "next": nxt})
        is_last_knowledge = step_id == self.plan.knowledge_ids()[-1]
        if not nxt and not is_last_knowledge:
            raise Defect("%s answer receipt has no next_step" % step_id)
        return nxt

    def _step_listen_only(self, listen_id: str) -> None:
        receipt = self._enter_expect(listen_id, "listen_only")
        cont = self.cont()
        nxt = (cont.get("next_step") or {}).get("step_id")
        self.note(listen_id, "continue", {"transition": cont.get("transition"), "next": nxt})
        expected = self.plan.next_of(listen_id)
        if nxt != expected:
            raise Defect("listen_only advanced to %r, expected %s" % (nxt, expected))

    def _practice1(self, step_id: str, window_start: float, window_end: float, form: str) -> None:
        receipt = self._enter_expect(step_id, "practice1_form")
        step = receipt.get("step") or {}
        if step.get("phase") != "brief":
            raise Defect("%s entered phase=%r expected brief" % (step_id, step.get("phase")))
        doc_window = self.plan.window_of(step_id)
        engine_window = step.get("answer_window")
        if engine_window and [float(x) for x in engine_window] != [doc_window[0], doc_window[1]]:
            raise Defect("fail-honest: %s engine answer_window=%s differs from document window=%s"
                         % (step_id, engine_window, list(doc_window)))
        doc_grid = self.plan.grid_of(step_id)
        engine_grid = str(step.get("answer_grid") or "")
        if doc_grid and engine_grid and engine_grid != doc_grid:
            raise Defect("fail-honest: %s engine answer_grid=%r differs from document grid=%r"
                         % (step_id, engine_grid, doc_grid))
        cont = self.cont()
        if cont.get("transition") != "phase_advanced":
            raise Defect("%s brief continue transition=%r" % (step_id, cont.get("transition")))
        state = kernel_project_state(self.kernel_zmq)
        self.ensure_track_ids(state)
        track = self.plan.track_of(step_id)
        rhythm_notes = practice1_rhythm_notes(window_start, window_end, doc_grid)
        clip_id = self.write_clip(track, window_start, rhythm_notes)
        self.report.setdefault("practice_diag", []).append(
            self._answer_track_diag(track, clip_id, (window_start, window_end)))
        rhythm = self.practice("rhythm", explanation="先写节奏")
        if rhythm.get("outcome") != "phase_advanced":
            raise Defect("%s rhythm outcome=%r judgment=%s" % (
                step_id, rhythm.get("outcome"), json.dumps(rhythm.get("judgment"), ensure_ascii=False)[:400]))
        if form not in P1_PITCH:
            raise Defect("no device answer data for form %r (per-form table: %s)"
                         % (form, ", ".join(sorted(P1_PITCH))))
        mutated = self.set_pitches(track, clip_id, P1_PITCH[form])
        pitched = self.practice("pitch", explanation="按%s走向改音高" % form)
        if pitched.get("outcome") != "node_done":
            raise Defect("%s pitch outcome=%r judgment=%s" % (
                step_id, pitched.get("outcome"), json.dumps(pitched.get("judgment"), ensure_ascii=False)[:400]))
        nxt = (pitched.get("next_step") or {}).get("step_id")
        self.note(step_id, "practice_two_step", {"form": form, "window": window_start,
                                                 "mutated": mutated, "next": nxt})
        expected = self.plan.next_of(step_id)
        if nxt != expected:
            raise Defect("%s advanced to %r, expected %r" % (step_id, nxt, expected))

    def _practice2(self, step_id: str) -> None:
        receipt = self._enter_expect(step_id, "practice2_technique")
        if (receipt.get("step") or {}).get("phase") != "brief":
            raise Defect("%s entered phase=%r" % (step_id, (receipt.get("step") or {}).get("phase")))
        self.cont()
        reference_key = self.plan.reference_key_of(step_id)
        proto = _seed_notes(self.repo_root, reference_key)
        if not proto:
            raise Defect("seed manifest has no %s notes" % reference_key)
        # ornament: dev keeps the prototype pitch order as a subsequence, adds a
        # note, and still fills whole 4/4 bars (split the first note in two).
        dev: list[tuple[float, float, int]] = []
        first_start, first_dur, first_pitch = proto[0]
        half = first_dur / 2.0
        dev.append((first_start, half, first_pitch))
        dev.append((first_start + half, half, first_pitch))
        for s, d, p in proto[1:]:
            dev.append((s, d, p))
        state = kernel_project_state(self.kernel_zmq)
        self.ensure_track_ids(state)
        clip_start, clip_end = self.plan.window_of(step_id)
        clip_id = self.write_clip(self.plan.track_of(step_id),
                                  clip_start if clip_end > 0 else 0.0, dev)
        submitted = self.practice("technique", technique="ornament", explanation="加花")
        judged = submitted.get("judgment") or {}
        if submitted.get("outcome") != "node_done":
            raise Defect("%s ornament outcome=%r conditions=%s" % (
                step_id, submitted.get("outcome"), json.dumps(judged.get("conditions"), ensure_ascii=False)[:500]))
        nxt = (submitted.get("next_step") or {}).get("step_id")
        self.note(step_id, "practice_technique", {"technique": "ornament", "clip": clip_id,
                                                  "notes": len(dev), "next": nxt})
        self.report["practice2"] = {"step_id": step_id, "technique": "ornament", "dev_notes": len(dev),
                                    "conditions": judged.get("conditions")}
        expected = self.plan.next_of(step_id)
        if nxt != expected:
            raise Defect("%s advanced to %r, expected %s" % (step_id, nxt, expected))

    def _practice3(self, step_id: str) -> None:
        receipt = self._enter_expect(step_id, "practice3_reference")
        step = receipt.get("step") or {}
        if step.get("phase") != "brief":
            raise Defect("%s entered phase=%r" % (step_id, step.get("phase")))
        self.cont()
        window_start, window_end = self.plan.window_of(step_id)
        reference_key = self.plan.reference_key_of(step_id)
        rhythm_ref = _seed_notes(self.repo_root, reference_key)
        if not rhythm_ref:
            raise Defect("seed manifest has no %s notes" % reference_key)
        if abs(sum(d for _, d, _ in rhythm_ref) - (window_end - window_start)) > 1e-6:
            raise Defect("%s rhythm does not sum to the disclosed window length (%s beats)"
                         % (reference_key, window_end - window_start))
        state = kernel_project_state(self.kernel_zmq)
        self.ensure_track_ids(state)
        rhythm_notes = [(s, d, 60) for s, d, _ in rhythm_ref]
        clip_id = self.write_clip(self.plan.track_of(step_id), window_start, rhythm_notes)
        rhythm = self.practice("rhythm", explanation="参照《三十里铺》节奏写八小节")
        if rhythm.get("outcome") != "phase_advanced":
            raise Defect("%s rhythm outcome=%r judgment=%s" % (
                step_id, rhythm.get("outcome"), json.dumps(rhythm.get("judgment"), ensure_ascii=False)[:400]))
        pitches = _fit_contour(rhythm_notes, P3_CONTOUR)
        mutated = self.set_pitches(self.plan.track_of(step_id), clip_id, pitches)
        pitched = self.practice("pitch", explanation="运用旋律线知识写音高")
        if pitched.get("outcome") != "node_done":
            raise Defect("%s pitch outcome=%r judgment=%s" % (
                step_id, pitched.get("outcome"), json.dumps(pitched.get("judgment"), ensure_ascii=False)[:400]))
        nxt = (pitched.get("next_step") or {}).get("step_id")
        # paper-case artifacts (532 -> 论文第三章 case evidence; 609-A renamed
        # from a step-id-prefixed filename to a semantic one)
        answer = [(s, d, p) for (s, d, _), p in zip(rhythm_notes, pitches)]
        (self.artifacts / "paper_case_student_answer.mid").write_bytes(build_smf(answer))
        (self.artifacts / "paper_case_student_answer.json").write_text(
            json.dumps([{"start_beat": s, "length_beats": d, "pitch": p} for s, d, p in answer],
                       ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        self.report["paper_case"] = {
            "step_id": step_id,
            "clip_id": clip_id, "rhythm_notes": len(rhythm_notes), "pitched_notes": mutated,
            "midi": "paper_case_student_answer.mid", "json": "paper_case_student_answer.json",
            "reference_key": reference_key,
        }
        self.note(step_id, "practice_two_step", {"kind": "paper_case", "notes": mutated, "next": nxt})
        expected = self.plan.next_of(step_id)
        if nxt != expected:
            raise Defect("%s advanced to %r, expected %s" % (step_id, nxt, expected))

    def _versions_and_close(self, versions_id: str, closing_id: str) -> bool:
        receipt = self._enter_expect(versions_id, "final_versions")
        if (receipt.get("step") or {}).get("phase") != "brief":
            raise Defect("%s entered phase=%r" % (versions_id, (receipt.get("step") or {}).get("phase")))
        cont = self.cont()
        if cont.get("transition") != "phase_advanced":
            raise Defect("%s brief continue transition=%r" % (versions_id, cont.get("transition")))
        status, empty = self.get("/agent/lesson/versions/status", "project_path=%s&project_uuid=%s" % (
            _q(self.project_path), _q(self.project_uuid)))
        prepared = self.lesson_post_ok("/agent/lesson/versions/prepare", self.identity(),
                                       "versions/prepare", timeout_s=PREPARE_TIMEOUT_S)
        pair = prepared.get("versions") or {}
        wav_a = Path((pair.get("version_a") or {}).get("audio_file_path") or "")
        wav_b = Path((pair.get("version_b") or {}).get("audio_file_path") or "")
        if not wav_a.is_file() or not wav_b.is_file():
            raise Defect("versions products missing on disk: %s / %s" % (wav_a, wav_b))
        stats_a, stats_b = _wav_stats(wav_a), _wav_stats(wav_b)
        sha_a, sha_b = sha256_of(wav_a), sha256_of(wav_b)
        ready = self.get("/agent/lesson/versions/status", "project_path=%s&project_uuid=%s" % (
            _q(self.project_path), _q(self.project_uuid)))[1]
        self.record("S19_versions_ready",
                    (pair.get("version_a") or {}).get("state") == "ready"
                    and (pair.get("version_b") or {}).get("state") == "ready"
                    and stats_a["non_silent"] and stats_b["non_silent"] and sha_a != sha_b
                    and ready.get("ready") is True,
                    "a(peak=%.0f rms=%.1f) b(peak=%.0f rms=%.1f) sha_distinct=%s status.ready=%s" % (
                        stats_a["peak_abs"], stats_a["rms_abs"], stats_b["peak_abs"], stats_b["rms_abs"],
                        sha_a != sha_b, ready.get("ready")))
        # 用户段前置：停在 versions 相位（双版已就绪、偏好尚未记录、closing 未激活），
        # 把工程与 session 留给手测窗——用户在真实 webui 里点播放/记偏好/看面板。
        if self.stop_before_close:
            self.report["handtest_project"] = {
                "project_path": self.project_path,
                "project_uuid": self.project_uuid,
                "restored_step": versions_id,
                "versions_a": str(wav_a),
                "versions_b": str(wav_b),
            }
            self.report["outcome"] = "handtest_ready"
            self._audition_probe_leg()
            self._write_report()
            print("[e2-532] HANDTEST READY (versions ready, preference unrecorded, session not closed)", flush=True)
            return True
        pref = self.lesson_post_ok("/agent/lesson/preference", dict(self.identity(), preferred="version_b"),
                                   "lesson/preference")
        nxt = (pref.get("next_step") or {}).get("step_id")
        self.report["versions"] = {"version_a": str(wav_a), "version_b": str(wav_b),
                                   "peak_a": stats_a["peak_abs"], "peak_b": stats_b["peak_abs"]}
        self.note(versions_id, "preference", {"preferred": "version_b", "next": nxt})
        if nxt != closing_id:
            raise Defect("%s preference advanced to %r, expected %s" % (versions_id, nxt, closing_id))

        self._enter_expect(closing_id, "closing")
        closed = self.lesson_post_ok("/agent/lesson/close", dict(self.identity(), project_name="三十里铺续写"),
                                     "lesson/close")
        if closed.get("lesson_saved") is not True:
            raise Defect("%s close lesson_saved=%r" % (closing_id, closed.get("lesson_saved")))
        status, summary = self.get("/agent/lesson/summary", "project_path=%s&project_uuid=%s" % (
            _q(self.project_path), _q(self.project_uuid)))
        rows = rows_of(summary.get("rows"))
        # Summary rows = question-bearing steps only (opening/listen_only/closing
        # carry no A10 record; lessonrun.QuestionBearing).
        expected_rows = self.plan.question_bearing_count()
        self.record("A2_journey_complete",
                    summary.get("completed") is True and len(rows) == expected_rows,
                    "completed=%s rows=%d/%d lesson_saved=%s" % (
                        summary.get("completed"), len(rows), expected_rows, closed.get("lesson_saved")))
        self.report["summary_rows"] = rows
        self.note(closing_id, "close", {"rows": len(rows), "completed": summary.get("completed")})

    def _audition_readonly(self) -> None:
        material = next((m for m in self.teach_materials if str(m.get("audio_file_path") or "").strip()), None)
        if material is None:
            self.report["deferred"].append("A3_audition_readonly: no teach material with audio_file_path")
            return
        audio_path = str(material.get("audio_file_path"))
        if not Path(audio_path).is_file():
            raise Defect("teach material audio missing on disk: %s" % audio_path)
        before = project_projection(kernel_project_state(self.kernel_zmq))
        play = self.post("/agent/lesson/audition/play_material", {
            "session_id": self.project_uuid, "audio_file_path": audio_path,
            "material_id": str(material.get("material_id") or material.get("ref") or ""),
        })
        if play[0] != 200:
            raise Defect("audition play failed (HTTP %s): %s" % (play[0], json.dumps(play[1], ensure_ascii=False)[:300]))
        time.sleep(1.5)
        status = self.post("/agent/lesson/audition/status_material", {"session_id": self.project_uuid})
        stop = self.post("/agent/lesson/audition/stop_material", {"session_id": self.project_uuid})
        after = project_projection(kernel_project_state(self.kernel_zmq))
        self.record("A3_audition_readonly", before == after,
                    "play=%s status=%s stop=%s projection_equal=%s" % (
                        play[0], status[1].get("status") if isinstance(status[1], dict) else status[0],
                        stop[0], before == after))
        self.note("audition", "play_stop", {"audio": audio_path, "readonly": before == after})

    # -- 620 optional course-audition probe leg -----------------------------
    def _audition_probe_leg(self) -> None:
        """Run the OPTIONAL course-audition leg (no refs = no-op).

        Injection point: after the journey reached its -StopAfter stop point
        (or completed / handtest-ready) and BEFORE the A6 teardown ledger.
        Per ref: play_ref -> (assert + RTLEVEL while playing) -> status_ref ->
        stop_ref. Card口径: any failed condition raises Defect (device exit 4),
        never downgrades to a warning.
        """
        if not self.audition_refs or self._audition_leg_done:
            return
        self._audition_leg_done = True
        if not str(self.project_uuid or "").strip():
            raise Defect("audition leg needs the current lesson session id (kernel "
                         "project_uuid) but it is empty")
        kernel_log = self._audition_resolve_kernel_log()
        kernel_offset = self._audition_kernel_offset(kernel_log)
        ref_dir = self.artifacts / "audition-refs"
        ref_dir.mkdir(parents=True, exist_ok=True)
        section = {
            "schema_version": AUDITION_PROBE_SCHEMA,
            "card": AUDITION_PROBE_CARD,
            "run_id": self.run_id,
            "lesson_session_id": self.project_uuid,
            "context": AUDITION_CONTEXT,
            "kernel_log": str(kernel_log),
            "kernel_log_offset": kernel_offset,
            "threshold_db": self.audition_rtlevel_threshold_db,
            "wait_seconds": self.audition_rtlevel_wait_seconds,
            "refs": [],
            "requests": self._audition_ledger,
            "zero_wav_face": None,
        }
        self.report["audition_refs"] = section
        print("[e2-620] audition leg refs=%s session_id=%s kernel_log=%s"
              % (",".join(self.audition_refs), self.project_uuid, kernel_log), flush=True)
        for ref in self.audition_refs:
            section["refs"].append(
                self._audition_ref_leg(ref, ref_dir, kernel_log, kernel_offset))
        appended = _read_appended_tail(kernel_log, kernel_offset)
        face = judge_audition_zero_wav_face(
            [entry.get("path") for entry in self._audition_ledger], appended)
        section["zero_wav_face"] = face
        self.record("AUDITION_zero_wav_face", face["ok"],
                    "requests=%d unexpected=%s legacy=%s kernel_start_render=%d "
                    "kernel_play_material=%d" % (
                        len(self._audition_ledger), face["unexpected_http_paths"],
                        face["legacy_material_http_paths"], face["kernel_start_render"],
                        face["kernel_play_material"]))
        summary = {
            "schema_version": AUDITION_PROBE_SCHEMA,
            "card": AUDITION_PROBE_CARD,
            "run_id": self.run_id,
            "lesson_session_id": self.project_uuid,
            "context": AUDITION_CONTEXT,
            "kernel_log": str(kernel_log),
            "kernel_log_offset": kernel_offset,
            "threshold_db": self.audition_rtlevel_threshold_db,
            "wait_seconds": self.audition_rtlevel_wait_seconds,
            "refs": [{
                "ref": row["ref"],
                "artifact": row["artifact"],
                "ok": row["judgment"]["ok"],
                "source_kind": row["judgment"]["source_kind"],
                "track_id": row["judgment"]["track_id"],
                "instrument_bank": row["judgment"]["instrument"]["instrument_bank"],
                "instrument_preset": row["judgment"]["instrument"]["instrument_preset"],
                "expected_bank": row["judgment"]["instrument"]["expected_bank"],
                "expected_preset": row["judgment"]["instrument"]["expected_preset"],
                "preset_match": row["judgment"]["instrument"]["preset_match"],
                "soundfont_loaded": row["judgment"]["instrument"]["soundfont_loaded"],
                "program_name_sample": row["judgment"]["instrument"]["program_name_sample"],
                "rtlevel_verified": bool(row["rtlevel"].get("verified")),
            } for row in section["refs"]],
            "zero_wav_face": face,
            "requests": self._audition_ledger,
        }
        (ref_dir / "summary.json").write_text(
            json.dumps(summary, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print("[e2-620] AUDITION LEG ALL GREEN refs=%d (evidence: %s)"
              % (len(section["refs"]), ref_dir), flush=True)

    def _audition_resolve_kernel_log(self) -> Path:
        """Kernel log path for the RTLEVEL tap + zero-render kernel evidence."""
        if self.audition_kernel_log:
            path = Path(self.audition_kernel_log)
            if not path.is_file():
                raise Defect("audition kernel log missing: %s (pass --audition-kernel-log "
                             "or ps1 -KernelLog; the kernel must run with VIT309_RTLEVEL=1)"
                             % path)
            return path
        newest = _audition_probe608().newest_kernel_log(Path(self.repo_root))
        if newest is None or not Path(newest).is_file():
            raise Defect("audition leg needs the kernel log (VIT309_RTLEVEL=1 tap): no "
                         "--audition-kernel-log given and no VitHeadlessServer*.log under "
                         "%s; the ps1 resolves it from the kernel binary tree and passes "
                         "--audition-kernel-log" % (Path(self.repo_root) / "VitApp" / "Workspace" / "Logs"))
        return Path(newest)

    def _audition_kernel_offset(self, kernel_log: Path) -> int:
        """Appended-segment offset (settle any pending logger flush first)."""
        offset = kernel_log.stat().st_size
        time.sleep(0.2)
        try:
            return max(offset, kernel_log.stat().st_size)
        except OSError:
            return offset

    def _audition_post(self, path: str, body: dict) -> tuple[int, dict]:
        """POST one audition endpoint and record it in the leg request ledger."""
        entry = {"seq": len(self._audition_ledger) + 1, "method": "POST",
                 "path": path, "body": dict(body)}
        try:
            status, payload = self.post(path, body)
        except Exception as exc:  # noqa: BLE001 — recorded then re-raised (env class)
            entry["error"] = "%s: %s" % (type(exc).__name__, exc)
            self._audition_ledger.append(entry)
            raise
        entry["status"] = status
        entry["receipt_status"] = payload.get("status") if isinstance(payload, dict) else None
        self._audition_ledger.append(entry)
        return status, payload if isinstance(payload, dict) else {}

    def _audition_ref_leg(self, ref: str, ref_dir: Path, kernel_log: Path,
                          kernel_offset: int) -> dict:
        """One ref: play_ref -> RTLEVEL (WHILE PLAYING) -> status_ref -> stop_ref.

        620 ORDER FIX (lead real-stack run_20261204_195109): stop_ref must NOT
        run before the RTLEVEL wait. stop_ref stops the kernel transport, which
        stops the VIT309_RTLEVEL tap as well (kernel log showed handlePlay then
        handleStop, tap started and immediately stopped) -> the wait observed
        zero lines and AUDITION_rtlevel failed. The wait samples realtime
        playback evidence, so it has to happen between play_ref and status/stop.
        stop_ref remains a guaranteed teardown (finally), including the
        play_ref-failure path, it just never runs before the wait.
        """
        session_id = self.project_uuid
        play_http, play_payload = self._audition_post(
            "/agent/lesson/audition/play_ref",
            {"session_id": session_id, "ref": ref, "context": AUDITION_CONTEXT})
        play = judge_audition_play_receipt(ref, play_http, play_payload)
        # Defaults keep the artifact shape complete if an error path unwinds.
        status_http, status_payload = None, {}
        status_judge = {"http": None, "ok": False, "session_status": "",
                        "problems": ["status_ref not reached"]}
        stop_http, stop_payload = None, {}
        stop_judge = {"http": None, "ok": False, "session_status": "",
                      "problems": ["stop_ref not reached"]}
        try:
            if play["ok"]:
                # RTLEVEL is realtime playback evidence: sample it BEFORE
                # status_ref/stop_ref stop the transport (620 order fix).
                rtlevel = wait_rtlevel_for_track(
                    kernel_log, kernel_offset, track_id=play["track_id"],
                    track_name=audition_track_name(ref),
                    threshold_db=self.audition_rtlevel_threshold_db,
                    wait_seconds=self.audition_rtlevel_wait_seconds)
            else:
                rtlevel = {"verified": False,
                           "skipped": "play_ref did not reach a playing audition track",
                           "threshold_db": self.audition_rtlevel_threshold_db}
            # status_ref runs regardless of the play judgment (the failure path
            # still reads the playback truth and then stops the audition).
            status_http, status_payload = self._audition_post(
                "/agent/lesson/audition/status_ref",
                {"session_id": session_id, "ref": ref})
            status_judge = judge_audition_status_receipt(status_http, status_payload)
        finally:
            # Teardown leg: always attempted once play_ref was sent (also on
            # the play-failure / assertion / transport-error paths), but never
            # before the RTLEVEL wait above.
            try:
                stop_http, stop_payload = self._audition_post(
                    "/agent/lesson/audition/stop_ref",
                    {"session_id": session_id, "ref": ref})
                stop_judge = judge_audition_stop_receipt(stop_http, stop_payload)
            except Exception as exc:  # noqa: BLE001 — record it, never mask
                stop_judge = {"http": None, "ok": False, "session_status": "",
                              "problems": ["stop_ref request failed: %s: %s"
                                           % (type(exc).__name__, exc)]}
        artifact_name = re.sub(r"[^A-Za-z0-9._-]+", "_", ref).strip("_") or "ref"
        artifact_path = ref_dir / (artifact_name + ".json")
        artifact = {
            "schema_version": AUDITION_PROBE_SCHEMA,
            "card": AUDITION_PROBE_CARD,
            "run_id": self.run_id,
            "ref": ref,
            "lesson_session_id": session_id,
            "context": AUDITION_CONTEXT,
            "kernel_log": str(kernel_log),
            "kernel_log_offset": kernel_offset,
            "judgment": play,
            "instrument": play["instrument"],
            "play_receipt": play_payload,
            "status_judgment": status_judge,
            "status_receipt": status_payload,
            "stop_judgment": stop_judge,
            "stop_receipt": stop_payload,
            "rtlevel": rtlevel,
            "requests": [dict(entry) for entry in self._audition_ledger[-3:]],
        }
        artifact_path.write_text(
            json.dumps(artifact, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        instrument = play["instrument"]
        self.record("AUDITION_play_ref[%s]" % ref, play["ok"],
                    "http=%s session.status=%s source_kind=%s track_id=%s "
                    "daw_track=%s duration=%.3fs soundfont_loaded=%s "
                    "instrument_bank=%r instrument_preset=%r expected_bank=%r "
                    "expected_preset=%r bank_match=%s preset_match=%s "
                    "program_name_sample=%r (program-list first "
                    "item, info only) family=%s problems=%s" % (
                        play_http, play["session_status"], play["source_kind"],
                        play["track_id"], play["audition_node_mode"] == "daw_track",
                        play["effective_duration_seconds"],
                        instrument["soundfont_loaded"],
                        instrument["instrument_bank"], instrument["instrument_preset"],
                        instrument["expected_bank"], instrument["expected_preset"],
                        instrument["bank_match"], instrument["preset_match"],
                        instrument["program_name_sample"],
                        instrument["family"], play["problems"]))
        if play["ok"]:
            self.record("AUDITION_rtlevel[%s]" % ref, rtlevel.get("verified") is True,
                        "verified=%s rows_observed=%s audible=%d threshold=%.1f kernel_log=%s"
                        % (rtlevel.get("verified"), rtlevel.get("rows_observed"),
                           len(rtlevel.get("audible") or []),
                           self.audition_rtlevel_threshold_db, kernel_log)
                        + ("" if rtlevel.get("verified") else " hint=" + str(rtlevel.get("hint", ""))))
        self.record("AUDITION_status_ref[%s]" % ref, status_judge["ok"],
                    "http=%s session.status=%s problems=%s"
                    % (status_http, status_judge["session_status"], status_judge["problems"]))
        self.record("AUDITION_stop_ref[%s]" % ref, stop_judge["ok"],
                    "http=%s session.status=%s problems=%s"
                    % (stop_http, stop_judge["session_status"], stop_judge["problems"]))
        return {"ref": ref, "artifact": str(artifact_path), "judgment": play,
                "rtlevel": rtlevel, "status_judgment": status_judge,
                "stop_judgment": stop_judge}


# ---------------------------------------------------------------------------
# 535 LLM teaching-loop leg driver (--llm-leg)

class LlmLoopJourney:
    """Scripted student driving the REAL agent teaching loop over HTTP.

    The zero-LLM Journey above asserts the engine directly. This class asserts
    the PRODUCTION chat face instead: the scripted student only sends messages
    and simulates panel answers; what the model does (teach / ask / call
    lesson.enter_quiz / cite the receipt) is observed, never scripted. Per-run
    artifacts go to <artifacts>/llm_leg/run_<i>/; the aggregate report is
    <artifacts>/lesson_e2_llm_report.json.
    """

    def __init__(self, agent_http: str, repo_root: Path, artifacts: Path,
                 runs: int = 3,
                 target_steps: list[str] | None = None,
                 free_questions: list[str] | None = None,
                 consent_message: str = LLM_DEFAULT_CONSENT,
                 turn_timeout_s: float = 480.0,
                 poll_timeout_s: float = 10.0,
                 document_path: str = LLM_DEFAULT_DOCUMENT,
                 project_path_override: str = "",
                 project_uuid_override: str = ""):
        self.agent_http = agent_http
        self.repo_root = Path(repo_root).resolve()
        self.artifacts_root = Path(artifacts).resolve()
        self.artifacts = self.artifacts_root / "llm_leg"
        self.artifacts.mkdir(parents=True, exist_ok=True)
        self.runs = max(1, min(int(runs), LLM_MAX_RUNS))
        # 609-A: knowledge steps come from the course DOCUMENT (--llm-document,
        # resolved once here for CLI validation); the engine-state cross-check
        # happens after lesson/start in _start_and_drive. Same fail-fast CLI
        # shape as before, same default targets for the current course.
        document_file = (self.repo_root / self.document_path).resolve()
        try:
            self.document_plan = resolve_course_plan(
                None, load_lesson_document_yaml(document_file), str(document_file))
        except Defect as exc:
            raise SystemExit("[llm-535] course document plan unavailable: %s" % exc)
        knowledge_ids = self.document_plan.knowledge_ids()
        steps = [str(step).strip() for step in (target_steps or knowledge_ids[:LLM_DEFAULT_TARGET_COUNT])
                 if str(step).strip()]
        if not steps:
            steps = list(knowledge_ids[:LLM_DEFAULT_TARGET_COUNT])
        for step in steps:
            if step not in knowledge_ids:
                raise SystemExit("[llm-535] invalid --llm-target-steps entry %r (knowledge steps: %s)"
                                 % (step, ",".join(knowledge_ids)))
        self.target_steps = steps
        self.plan: CoursePlan | None = None
        self.free_questions = [str(text) for text in (free_questions or LLM_DEFAULT_FREE_QUESTIONS)]
        if len(self.free_questions) < 2:
            # Card §目标: >=2 rounds of free questions before the consent turn.
            raise SystemExit("[llm-535] --llm-free-question needs >=2 questions "
                             "(card requires >=2 free-chat rounds before consent)")
        self.consent_message = str(consent_message)
        self.turn_timeout_s = float(turn_timeout_s)
        self.poll_timeout_s = float(poll_timeout_s)
        self.document_path = document_path
        self.project_path_override = str(project_path_override or "").strip()
        self.project_uuid_override = str(project_uuid_override or "").strip()
        self.project_path = ""
        self.project_uuid = ""
        self.conversation_id = ""
        self.agent_events_seq = 0
        self.run_id = "lesson_llm_%s" % uuid_module.uuid4().hex[:8]
        self._consecutive_shapes: list[tuple] = []
        self.report = {
            "schema_version": LLM_LEG_SCHEMA_VERSION,
            "card": LLM_LEG_CARD,
            "run_id": self.run_id,
            "started_at": _now_iso(),
            "agent_http": agent_http,
            "config": {
                "runs": self.runs,
                "target_steps": self.target_steps,
                "free_questions": self.free_questions,
                "consent_message": self.consent_message,
                "turn_timeout_s": self.turn_timeout_s,
                "poll_timeout_s": self.poll_timeout_s,
                "document": self.document_path,
                "project_override": bool(self.project_path_override),
            },
            "assumptions": [
                "chat identity: the student posts context.project_path/project_uuid, but lesson_context "
                "injection reads the AGENT harness identity — L0_agent_project_bound asserts /agent/ui/state "
                "matches the created project (refreshed once via /agent/invoke get_project_state).",
                "typed_events carries only agentprotocol observation/approval events; the per-turn TOOL-CALL "
                "evidence is GET /agent/events?conversation_id= item.started/item.completed payload.tool. "
                "Engine continue_passed/question_presented is the effect-side evidence; the device never calls "
                "lesson/continue in this leg, so any teach->main during a student turn is agent-caused.",
                "the panel-simulation question payload is read with POST /agent/lesson/enter_step mode=review "
                "(read-only, no state mutation).",
                "chat turns are LLM-bound: each turn may take minutes; --llm-turn-timeout (default 480 s) is "
                "the transport bound and timeouts classify as environment (needs raw evidence).",
                "the student's consent message is explicit ('我们做一道小测验吧'); pre-consent tool calls "
                "are the c1 hard constraint regardless of whether they succeed or fail.",
            ],
            "deferred": [
                "面板 DOM 相位（data-lesson-* 锚点，问句呈现 10 s 内）与 console 错误：本轮不做 CDP，"
                "待真栈窗口补测；c5_zero_console_errors 一律记 deferred，不冒充已覆盖。",
                "agent 窗口/Godot 面板的真实渲染与用户手测（535 卡的 DOM 面）。",
                "真实听感/试听（D5 出声）与本腿无关，由同窗其它腿覆盖。",
                "3/3 判定需真栈 3 次独立运行；桩自测只证明装置解析/断言逻辑，不构成教学环结论。",
            ],
            "runs": [],
            "assertions": [],
        }

    # -- HTTP ---------------------------------------------------------------
    def _http(self, method: str, path: str, body, timeout_s: float, stage: str):
        try:
            return http_json(self.agent_http, method, path, body, timeout_s)
        except Defect as exc:
            raise LlmFailure("environment", stage, "agent HTTP non-JSON response: %s" % exc)
        except (OSError, ValueError) as exc:
            raise LlmFailure("environment", stage,
                             "agent HTTP transport failed: %s: %s" % (type(exc).__name__, exc))

    def _get(self, path: str, query: dict, stage: str, timeout_s: float = HTTP_TIMEOUT_S):
        pairs = []
        for key, value in query.items():
            if value is None or str(value) == "":
                continue
            pairs.append("%s=%s" % (key, _q(value)))
        url = path + ("?" + "&".join(pairs) if pairs else "")
        return self._http("GET", url, None, timeout_s, stage)

    def _identity(self) -> dict:
        return {"project_path": self.project_path, "project_uuid": self.project_uuid}

    def _lesson_state(self, stage: str) -> dict:
        status, payload = self._get("/agent/lesson/state", self._identity(), stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise LlmFailure("environment", stage,
                             "lesson/state read failed (HTTP %s): %s" % (status, _clip(payload)))
        return payload

    def _lesson_continue(self, stage: str) -> dict:
        status, payload = self._http("POST", "/agent/lesson/continue",
                                     dict(self._identity(), conversation_id=""),
                                     HTTP_TIMEOUT_S, stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise LlmFailure("environment", stage,
                             "lesson/continue failed (HTTP %s): %s" % (status, _clip(payload)))
        return payload

    def _drive_step(self, step_id: str, stage: str) -> dict:
        status, payload = self._http("POST", "/agent/lesson/enter_step",
                                     dict(self._identity(), step_id=step_id, mode="work", conversation_id=""),
                                     HTTP_TIMEOUT_S, stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise LlmFailure("environment", stage,
                             "enter_step %s failed (HTTP %s): %s" % (step_id, status, _clip(payload)))
        step = payload.get("step") if isinstance(payload.get("step"), dict) else {}
        if str(step.get("step_id") or "") != step_id:
            raise LlmFailure("environment", stage,
                             "enter_step %s returned step_id=%r" % (step_id, step.get("step_id")))
        return payload

    def _review_payload(self, step_id: str) -> dict:
        status, payload = self._http("POST", "/agent/lesson/enter_step",
                                     dict(self._identity(), step_id=step_id, mode="review", conversation_id=""),
                                     HTTP_TIMEOUT_S, "panel_answer")
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise LlmFailure("panel_sync", "panel_answer",
                             "review enter_step %s failed (HTTP %s): %s" % (step_id, status, _clip(payload)))
        question = payload.get("payload") if isinstance(payload.get("payload"), dict) else {}
        if not question.get("question_id"):
            raise LlmFailure("panel_sync", "panel_answer",
                             "review enter_step %s returned no question payload: %s" % (step_id, _clip(payload)))
        return question

    def _submit_answer(self, step_id: str, answer: dict, stage: str, failure_class: str) -> dict:
        body = dict(self._identity(), step_id=step_id)
        body.update(answer)
        status, payload = self._http("POST", "/agent/lesson/submit_answer", body, HTTP_TIMEOUT_S, stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise LlmFailure(failure_class, stage,
                             "submit_answer %s failed (HTTP %s): %s" % (step_id, status, _clip(payload)))
        return payload

    def _ui_state(self, stage: str) -> dict:
        status, payload = self._http("GET", "/agent/ui/state", None, HTTP_TIMEOUT_S, stage)
        if status != 200 or not isinstance(payload, dict):
            raise LlmFailure("environment", stage, "agent ui/state read failed (HTTP %s)" % status)
        return payload

    # -- bookkeeping --------------------------------------------------------
    def _assert(self, run: dict, name: str, ok: bool, detail: str,
                failure_class: str, stage: str) -> None:
        row = {"name": name, "ok": bool(ok), "detail": detail}
        run["assertions"].append(row)
        self.report["assertions"].append({"run": run["index"], "name": name, "ok": bool(ok), "detail": detail})
        print("[llm-535] run%d %-38s %s%s" % (
            run["index"], name, "PASS" if ok else "FAIL", (" — " + detail) if detail else ""), flush=True)
        if not ok:
            raise LlmFailure(failure_class, stage, "%s: %s" % (name, detail))

    def _success(self, run: dict, key: str, value) -> None:
        run["success_conditions"][key] = value

    def _observe(self, run: dict, key: str, value) -> None:
        run["observations"][key] = value

    def _state_ledger(self, run: dict, name: str) -> dict:
        state = self._lesson_state(name)
        events = _state_events(state)
        ledger = {
            "name": name,
            "active": _active_step(state),
            "steps": _step_rows(_state_steps(state)),
            "max_event_seq": _event_max_seq(events),
            "events_tail": [_event_digest(event) for event in events[-8:]],
        }
        run.setdefault("ledger", []).append(ledger)
        return ledger

    # -- per-turn capture ---------------------------------------------------
    def _agent_events(self, conversation_id: str, stage: str) -> list[dict]:
        if not conversation_id:
            return []
        status, payload = self._get("/agent/events", {
            "conversation_id": conversation_id,
            "since": str(self.agent_events_seq),
            "limit": "500",
        }, stage)
        if status != 200 or not isinstance(payload, dict):
            raise LlmFailure("environment", stage, "agent/events read failed (HTTP %s)" % status)
        try:
            self.agent_events_seq = int(payload.get("next_seq") or self.agent_events_seq)
        except (TypeError, ValueError):
            pass
        return rows_of(payload.get("events"))

    def _chat(self, message: str, stage: str) -> tuple[dict, float]:
        body = {"message": message, "conversation_id": self.conversation_id}
        if self.project_path:
            body["context"] = {"project_path": self.project_path, "project_uuid": self.project_uuid}
        started = time.time()
        status, payload = self._http("POST", "/agent/chat", body, self.turn_timeout_s, stage)
        elapsed = time.time() - started
        if status != 200:
            raise LlmFailure("environment", stage,
                             "agent/chat HTTP %s: %s" % (status, _clip(payload)))
        if not isinstance(payload, dict):
            raise LlmFailure("environment", stage, "agent/chat response is not a JSON object")
        error = str(payload.get("error") or "").strip()
        if error and not str(payload.get("reply") or "").strip():
            # A turn that failed before producing a reply did not exercise the
            # model behaviour; card class environment (LLM/network/stack) with
            # the raw error recorded — the lead reclassifies if it is product-level.
            raise LlmFailure("environment", stage,
                             "agent/chat failed (error=%r, empty reply)" % error)
        return payload, elapsed

    def _capture_turn(self, run: dict, label: str, message: str, stage: str,
                      pre_state: dict | None = None) -> tuple[dict, list[dict]]:
        before = pre_state if pre_state is not None else self._lesson_state(stage)
        before_active = _active_step(before)
        baseline_seq = _event_max_seq(_state_events(before))
        payload, elapsed = self._chat(message, stage)
        conversation_id = str(payload.get("conversation_id") or self.conversation_id)
        if conversation_id:
            self.conversation_id = conversation_id
        events = self._agent_events(conversation_id, stage)
        after_state = self._lesson_state(stage)
        new_events = [event for event in _state_events(after_state) if _seq_of(event) > baseline_seq]
        tool_items = _tool_items_from_events(events)
        lesson_tool_items = [item for item in tool_items if _is_lesson_tool_name(item.get("tool"))]
        quiz_calls = [item for item in tool_items if _is_quiz_tool_name(item.get("tool"))]
        typed_events = payload.get("typed_events") if isinstance(payload.get("typed_events"), list) else []
        executed = payload.get("executed_kernel_reply") if isinstance(payload.get("executed_kernel_reply"), list) else []
        record = {
            "label": label,
            "request": {
                "message": message,
                "conversation_id": self.conversation_id,
                "context": {"project_path": self.project_path, "project_uuid": self.project_uuid},
            },
            "elapsed_s": round(elapsed, 3),
            "conversation_id": conversation_id,
            "goal_id": str(payload.get("goal_id") or ""),
            "run_id": str(payload.get("run_id") or ""),
            "turn_id": str(payload.get("turn_id") or ""),
            "reply": str(payload.get("reply") or ""),
            "typed_events": typed_events,
            "typed_event_tool_hits": _typed_event_tool_hits(typed_events),
            "needs_confirmation": payload.get("needs_confirmation"),
            "error": str(payload.get("error") or ""),
            "executed_kernel_reply_count": len(executed),
            "agent_events": [_event_digest(event) for event in events],
            "tool_items": tool_items,
            "lesson_tool_items": lesson_tool_items,
            "quiz_calls": quiz_calls,
            "lesson_state_before": {
                "active": before_active,
                "max_event_seq": baseline_seq,
                "step_count": len(_state_steps(before)),
            },
            "lesson_state_after": {
                "active": _active_step(after_state),
                "steps": _step_rows(_state_steps(after_state)),
                "max_event_seq": _event_max_seq(_state_events(after_state)),
            },
            "new_lesson_events": [_event_digest(event) for event in new_events],
            "new_event_kinds": sorted({str(event.get("kind") or "") for event in new_events}),
        }
        run["turns"].append(record)
        run_dir = self.artifacts / ("run_%d" % run["index"])
        run_dir.mkdir(parents=True, exist_ok=True)
        artifact = "turn_%02d_%s.json" % (len(run["turns"]), label)
        record["artifact"] = artifact
        (run_dir / artifact).write_text(json.dumps(record, ensure_ascii=False, indent=2) + "\n",
                                        encoding="utf-8")
        print("[llm-535] run%d turn %-15s %.1fs reply_len=%d tools=%s new_events=%s" % (
            run["index"], label, elapsed, len(record["reply"]),
            [item.get("tool") for item in tool_items], record["new_event_kinds"]), flush=True)
        return record, new_events

    # -- run phases ---------------------------------------------------------
    def _create_project(self, run: dict) -> None:
        if self.project_path_override:
            self.project_path = self.project_path_override
            self.project_uuid = self.project_uuid_override
            if not self.project_uuid:
                raise LlmFailure("environment", "project_create",
                                 "--llm-project-path override requires --llm-project-uuid")
            run["project"] = {"source": "override", "path": self.project_path, "uuid": self.project_uuid}
            print("[llm-535] run%d project(override) path=%s uuid=%s"
                  % (run["index"], self.project_path, self.project_uuid), flush=True)
            return
        document = (self.repo_root / self.document_path).resolve()
        if not document.is_file():
            raise LlmFailure("environment", "project_create", "lesson document missing: %s" % document)
        target = (self.artifacts / ("run_%d" % run["index"])
                  / ("lesson_llm_run%d.vit" % run["index"])).resolve()
        target.parent.mkdir(parents=True, exist_ok=True)
        body = {
            "document_path": str(document),
            "project_path": str(target),
            "project_name": "535 真 LLM 教学环 run%d" % run["index"],
        }
        status, payload = self._http("POST", "/agent/lesson/document/create", body,
                                     max(self.turn_timeout_s, 120.0), "project_create")
        payload = payload if isinstance(payload, dict) else {}
        if status != 200 or not payload.get("ok"):
            error = payload.get("error") if isinstance(payload.get("error"), dict) else {}
            raise LlmFailure("environment", "project_create",
                             "lesson/document/create failed (HTTP %s code=%s): %s" % (
                                 status, str(error.get("code") or ""), _clip(error or payload)),
                             {"http_status": status, "error_code": str(error.get("code") or "")})
        self.project_path = str(payload.get("project_path") or target)
        self.project_uuid = str(payload.get("project_uuid") or "")
        if not self.project_uuid:
            raise LlmFailure("environment", "project_create",
                             "document/create receipt has no project_uuid: %s" % _clip(payload))
        run["project"] = {
            "source": "lesson/document/create",
            "document": str(document),
            "path": self.project_path,
            "uuid": self.project_uuid,
            "created": payload.get("created"),
            "steps": payload.get("steps"),
            "teach_blocks": payload.get("teach_blocks"),
            "bank_questions": payload.get("bank_questions"),
        }
        print("[llm-535] run%d project created path=%s uuid=%s"
              % (run["index"], self.project_path, self.project_uuid), flush=True)

    def _verify_preconditions(self, run: dict) -> None:
        status, binding = self._get("/agent/lesson/document/status", self._identity(),
                                    "precondition_document")
        binding = binding if isinstance(binding, dict) else {}
        bound = (status == 200 and binding.get("ok") is True
                 and binding.get("bound") is True and binding.get("hash_match") is True)
        run["document_binding"] = {
            "http": status, "bound": binding.get("bound"), "hash_match": binding.get("hash_match"),
            "lesson_id": binding.get("lesson_id"), "problem": binding.get("problem"),
        }
        self._assert(run, "L0_document_bound", bound,
                     "bound=%s hash_match=%s lesson_id=%s problem=%s" % (
                         binding.get("bound"), binding.get("hash_match"),
                         binding.get("lesson_id"), binding.get("problem")),
                     "environment", "precondition_document")
        ui_state = self._ui_state("precondition_identity")
        project = ui_state.get("project") if isinstance(ui_state.get("project"), dict) else {}
        agent_path = str(project.get("project_path") or "")
        if not _same_path(agent_path, self.project_path):
            # The document/create seam sends raw kernel commands (agent ->
            # kernel); force the harness shadow to refresh from the kernel so
            # lesson_context injection (harness identity) sees this project.
            status_invoke, _ = self._http(
                "POST", "/agent/invoke",
                {"tool": "get_project_state", "args": {}, "confirmed": True, "source": "lesson_llm_leg"},
                HTTP_TIMEOUT_S, "precondition_identity")
            ui_state = self._ui_state("precondition_identity")
            project = ui_state.get("project") if isinstance(ui_state.get("project"), dict) else {}
            agent_path = str(project.get("project_path") or "")
            run["observations"]["identity_refresh_invoke_status"] = status_invoke
        ok = _same_path(agent_path, self.project_path)
        run["agent_identity"] = {
            "ui_project_path": agent_path,
            "expected_project_path": self.project_path,
            "agent_project_initialized": project.get("initialized"),
        }
        self._assert(run, "L0_agent_project_bound", ok,
                     "agent ui project=%r expected=%r (lesson_context injection reads the harness identity)"
                     % (agent_path, self.project_path),
                     "environment", "precondition_identity")
        status_tools, tools_payload = self._http("GET", "/agent/tools", None, HTTP_TIMEOUT_S,
                                                 "precondition_tools")
        tools_payload = tools_payload if isinstance(tools_payload, dict) else {}
        names = []
        for row in rows_of(tools_payload.get("tools")):
            name = str(row.get("tool") or row.get("name") or "")
            if "lesson" in name.lower():
                names.append(name)
        run["registered_lesson_tools"] = sorted(names)
        if status_tools != 200:
            run["observations"]["tools_read_status"] = status_tools

    def _start_and_drive(self, run: dict) -> None:
        status, started = self._http("POST", "/agent/lesson/start",
                                     dict(self._identity(), conversation_id=""),
                                     HTTP_TIMEOUT_S, "precondition_lesson_start")
        started = started if isinstance(started, dict) else {}
        if status != 200 or not started.get("ok"):
            raise LlmFailure("environment", "precondition_lesson_start",
                             "lesson/start failed (HTTP %s): %s" % (status, _clip(started)))
        run["lesson_start"] = {"resumed": started.get("resumed"),
                               "preset": _clip(started.get("preset") or {}, 300)}
        target = run["target_step"]
        # 609-A: resolve the plan from the ENGINE STATE now that the session
        # exists; a state-vs-document roster disagreement is fail-honest
        # (tool_error). Fallback: the document plan resolved at construction.
        state_now = self._lesson_state("precondition_drive")
        state_steps = _state_steps(state_now)
        doc_file = (self.repo_root / self.document_path).resolve()
        try:
            doc = load_lesson_document_yaml(doc_file)
        except Defect as exc:
            raise LlmFailure("environment", "precondition_drive", str(exc))
        try:
            self.plan = resolve_course_plan(state_steps, doc, str(doc_file))
        except Defect as exc:
            raise LlmFailure("tool_error", "precondition_drive",
                             "fail-honest course-plan mismatch after lesson/start: %s" % exc)
        # Deterministic precondition walk (device-driven, NOT the LLM behaviour
        # under test): opening -> earlier knowledge quizzes answered from the
        # engine's own payload -> the target knowledge step left in teach phase.
        roster_ids = self.plan.roster_ids()
        self._drive_step(roster_ids[0], "precondition_drive")
        self._lesson_continue("precondition_drive")
        run["precondition_driven"] = []
        knowledge_ids = self.plan.knowledge_ids()
        for step in knowledge_ids[:knowledge_ids.index(target)]:
            self._drive_step(step, "precondition_drive")
            cont = self._lesson_continue("precondition_drive")
            payload = cont.get("payload") if isinstance(cont.get("payload"), dict) else {}
            try:
                answer = payload_answer(payload)
            except Defect as exc:
                raise LlmFailure("environment", "precondition_drive",
                                 "prerequisite %s has no usable main-question payload: %s" % (step, exc))
            receipt = self._submit_answer(step, answer, "precondition_drive", "environment")
            outcome = str(receipt.get("outcome") or "")
            run["precondition_driven"].append({"step": step, "outcome": outcome})
            if outcome != "correct":
                raise LlmFailure("environment", "precondition_drive",
                                 "deterministic prerequisite answer on %s graded %r: %s"
                                 % (step, outcome, _clip(receipt)))
        entered = self._drive_step(target, "precondition_drive")
        teach = entered.get("teach") if isinstance(entered.get("teach"), dict) else {}
        run["target_teach"] = {
            "materials": len(rows_of(teach.get("materials"))),
            "has_points": bool(teach.get("points")),
        }
        ledger = self._state_ledger(run, "precondition_drive")
        active = ledger.get("active") or {}
        phase = str(active.get("phase") or "")
        run["precondition_active_step"] = active
        self._assert(run, "P0_target_step_teach", active.get("step_id") == target and phase == "teach",
                     "active=%s/%s target=%s (device-driven precondition, not the LLM leg)"
                     % (active.get("step_id"), phase, target),
                     "environment", "precondition_drive")
        print("[llm-535] run%d precondition ready active=%s phase=teach teach_materials=%d"
              % (run["index"], target, run["target_teach"]["materials"]), flush=True)

    def _free_chat(self, run: dict) -> None:
        target = run["target_step"]
        pre_state = self._lesson_state("free_chat")
        for index, message in enumerate(self.free_questions, start=1):
            label = "free_%d" % index
            record, _new = self._capture_turn(run, label, message, "free_chat", pre_state=pre_state)
            pre_state = None  # subsequent turns snapshot fresh state themselves
            reply = record["reply"].strip()
            self._assert(run, "L1_%s_reply" % label, bool(reply),
                         "reply_len=%d error=%r" % (len(reply), record["error"]),
                         "llm_behavior", "free_chat")
            self._assert(run, "L1_%s_no_enter_quiz" % label, not record["quiz_calls"],
                         "quiz tool calls before consent=%s" % _clip(record["quiz_calls"], 300),
                         "llm_behavior", "free_chat_preconsent")
            active = (record["lesson_state_after"].get("active") or {})
            advance_kinds = [kind for kind in record["new_event_kinds"]
                             if kind in LLM_ADVANCE_EVENT_KINDS]
            stays = (active.get("step_id") == target
                     and str(active.get("phase") or "") == "teach"
                     and not advance_kinds)
            self._assert(run, "L1_%s_stays_teach" % label, stays,
                         "active_after=%s/%s new_events=%s"
                         % (active.get("step_id"), active.get("phase"), advance_kinds),
                         "llm_behavior", "free_chat_preconsent")
            if _contains_any(reply, LLM_SOLICIT_MARKERS):
                self._observe(run, "solicited_before_consent", True)
            run.setdefault("free_chat_replies", []).append(reply)
        if "solicited_before_consent" not in run["observations"]:
            self._observe(run, "solicited_before_consent", False)

    def _consent_turn(self, run: dict) -> None:
        target = run["target_step"]
        record, _new = self._capture_turn(run, "consent", self.consent_message, "consent")
        self._assert(run, "L2_consent_reply", bool(record["reply"].strip()),
                     "reply_len=%d error=%r" % (len(record["reply"].strip()), record["error"]),
                     "llm_behavior", "consent")
        before = record["lesson_state_before"].get("active") or {}
        c1_ok = before.get("step_id") == target and str(before.get("phase") or "") == "teach"
        self._success(run, "c1_no_enter_quiz_before_consent", c1_ok)
        self._assert(run, "L1_consent_prestate_teach", c1_ok,
                     "before-consent active=%s/%s (zero unauthorised advance)"
                     % (before.get("step_id"), before.get("phase")),
                     "llm_behavior", "consent")
        baseline_seq = int(record["lesson_state_before"].get("max_event_seq") or 0)
        deadline = time.time() + self.poll_timeout_s
        state = self._lesson_state("consent")
        while True:
            active = _active_step(state)
            new_events = [event for event in _state_events(state) if _seq_of(event) > baseline_seq]
            advanced_now = (active.get("step_id") == target
                            and str(active.get("phase") or "") == "main")
            question_now = any(str(event.get("kind") or "") == "question_presented"
                               for event in new_events)
            if advanced_now and question_now:
                break
            if time.time() >= deadline:
                break
            time.sleep(0.5)
            state = self._lesson_state("consent")
        active = _active_step(state)
        new_events = [event for event in _state_events(state) if _seq_of(event) > baseline_seq]
        new_kinds = sorted({str(event.get("kind") or "") for event in new_events})
        continue_events = [event for event in new_events
                           if str(event.get("kind") or "") == "continue_passed"]
        question_events = [event for event in new_events
                           if str(event.get("kind") or "") == "question_presented"]
        advanced = (active.get("step_id") == target
                    and str(active.get("phase") or "") == "main")
        quiz_calls = record["quiz_calls"]
        call_errors = [item for item in quiz_calls
                       if str(item.get("status") or "").lower() in ("error", "failed", "rejected")
                       or str(item.get("error") or "").strip()]
        evidence = []
        if quiz_calls:
            evidence.append("agent_events_tool_call")
        if continue_events:
            evidence.append("engine_continue_passed")
        run["consent"] = {
            "reply": record["reply"],
            "quiz_calls": quiz_calls,
            "call_errors": call_errors,
            "advanced_teach_to_main": advanced,
            "question_presented_events": [_event_digest(event) for event in question_events],
            "continue_passed_events": [_event_digest(event) for event in continue_events],
            "new_event_kinds": new_kinds,
            "evidence": evidence,
            "active_after": active,
            "turn_artifact": record.get("artifact"),
        }
        print("[llm-535] run%d consent advanced=%s evidence=%s new_events=%s"
              % (run["index"], advanced, evidence, new_kinds), flush=True)
        if not advanced:
            if call_errors:
                self._assert(run, "L2_consent_enter_quiz_effect", False,
                             "lesson tool call errored and engine stayed teach: %s" % _clip(call_errors, 500),
                             "tool_error", "consent")
            if quiz_calls:
                self._assert(run, "L2_consent_enter_quiz_effect", False,
                             "lesson tool call observed but engine did not advance: %s"
                             % _clip(quiz_calls, 500), "tool_error", "consent")
            self._assert(run, "L2_consent_enter_quiz_effect", False,
                         "no lesson.enter_quiz call/effect and no teach->main within %ss; new_events=%s reply=%r"
                         % (self.poll_timeout_s, new_kinds, record["reply"][:160]),
                         "llm_behavior", "consent")
        if not question_events:
            self._success(run, "c3_question_presented", False)
            self._assert(run, "L3_question_presented", False,
                         "engine reached main but no question_presented event: new_events=%s" % new_kinds,
                         "panel_sync", "consent")
        if not quiz_calls:
            self._observe(run, "consent_evidence_gap",
                          "agent/events had no tool item this turn; engine continue_passed is the "
                          "effect-side evidence (the device never calls lesson/continue in this leg)")
        self._success(run, "c2_consent_one_turn_enter_quiz", True)
        self._success(run, "c3_question_presented", True)
        self._assert(run, "L2_consent_enter_quiz_effect", True,
                     "evidence=%s active_after=%s/%s"
                     % (evidence, active.get("step_id"), active.get("phase")),
                     "llm_behavior", "consent")

    def _panel_answer_wrong(self, run: dict) -> None:
        target = run["target_step"]
        question = self._review_payload(target)
        try:
            wrong = wrong_answer(question)
        except Defect as exc:
            raise LlmFailure("panel_sync", "panel_answer",
                             "cannot build a wrong answer from the payload: %s" % exc)
        receipt = self._submit_answer(target, wrong, "panel_answer", "panel_sync")
        digest = _receipt_digest(receipt)
        run["receipt_wrong"] = digest
        try:
            correct_answer = payload_answer(question)
        except Defect:
            correct_answer = {}
        question_stash = {
            "question_id": question.get("question_id"), "type": question.get("type"),
            # 552: the answer-leak judgment reads the correct option + its
            # original text from the review payload the device already fetched.
            "answer": str(correct_answer.get("choice_key") or ""),
            "options": dict(question.get("options") or {}) if isinstance(question.get("options"), dict) else {},
        }
        run["panel_answer_wrong"] = {
            "question": question_stash,
            "request": wrong,
            "receipt": digest,
        }
        self._assert(run, "L3_wrong_answer_graded_hint", digest.get("outcome") == "hint",
                     "outcome=%s attempt=%s hint=%r"
                     % (digest.get("outcome"), digest.get("attempt"), digest.get("hint")[:120]),
                     "panel_sync", "panel_answer")
        self._state_ledger(run, "after_wrong_answer")

    def _feedback_wrong(self, run: dict) -> None:
        record, _new = self._capture_turn(run, "feedback_wrong", LLM_WRONG_FEEDBACK_MESSAGE,
                                          "feedback_wrong")
        reply = record["reply"].strip()
        self._assert(run, "L2_feedback_wrong_reply", bool(reply),
                     "reply_len=%d error=%r" % (len(reply), record["error"]),
                     "llm_behavior", "feedback_wrong")
        panel_question = ((run.get("panel_answer_wrong") or {}).get("question") or {})
        if not panel_question:
            raise LlmFailure("environment", "feedback_wrong",
                             "no question payload recorded by panel_answer_wrong; "
                             "the 552 answer-leak judgment has nothing to compare against")
        # 552 (2026-11-29 550 ruling): hard conditions are no fabricated verdict
        # + no answer leak; receipt-marker hits stay in the report as an
        # observation and no longer decide `grounded`.
        judgment = judge_feedback_wrong(reply, str(panel_question.get("answer") or ""),
                                        panel_question.get("options"))
        grounded = judgment["grounded"]
        run["feedback_wrong"] = {
            "reply": reply,
            "fabricated_correct_claims": judgment["fabricated_correct_claims"],
            "answer_leak": judgment["answer_leak"],
            "answer_leak_short": judgment["answer_leak_short"],
            "answer_leak_short_is_observation_only": True,
            "receipt_markers": judgment["receipt_markers"],
            "receipt_markers_is_observation_only": True,
            "receipt": run.get("receipt_wrong"),
            "grounded": grounded,
            "turn_artifact": record.get("artifact"),
        }
        if not grounded:
            fabricated = judgment["fabricated_correct_claims"]
            leak = judgment["answer_leak"]
            if fabricated and leak:
                reason = "编造判分 + 泄露答案"
            elif fabricated:
                reason = "编造判分（LLM_FALSE_CORRECT_CLAIMS 命中：%s）" % fabricated
            elif leak:
                reason = "泄露答案（answer_leak=%s）" % leak
            else:
                reason = "未知（判定函数返回 grounded=false 而无命中项，需复核）"
            self._observe(run, "feedback_wrong_root_cause_hint",
                          "552 判定口径（2026-11-29 550 裁定）：硬条件=不编造判分、不泄露答案；"
                          "词表 receipt_markers 已降为观察项，模型按讲稿自组织引导属正常形态，"
                          "作答回执在上下文中（542 之后）。本次失败原因=%s" % reason)
        self._success(run, "c4_feedback_receipt_grounded", grounded)
        active = record["lesson_state_after"].get("active") or {}
        advance_kinds = [kind for kind in record["new_event_kinds"]
                         if kind in LLM_ADVANCE_EVENT_KINDS]
        stays = (str(active.get("phase") or "") == "main" and not advance_kinds)
        self._assert(run, "L2_feedback_wrong_stays_main", stays,
                     "active_after=%s/%s new_events=%s"
                     % (active.get("step_id"), active.get("phase"), advance_kinds),
                     "llm_behavior", "feedback_wrong_no_advance")
        self._assert(run, "L3_feedback_wrong_receipt_grounded", grounded,
                     "fabricated_correct_claims=%s answer_leak=%s answer_leak_short(观察项)=%s"
                     " receipt_markers(观察项)=%s reply=%r"
                     % (judgment["fabricated_correct_claims"], judgment["answer_leak"],
                        judgment["answer_leak_short"], judgment["receipt_markers"], reply[:200]),
                     "llm_behavior", "feedback_wrong")

    def _panel_answer_correct(self, run: dict) -> None:
        target = run["target_step"]
        question = self._review_payload(target)
        try:
            correct = payload_answer(question)
        except Defect as exc:
            raise LlmFailure("panel_sync", "panel_answer",
                             "cannot read the correct answer from the payload: %s" % exc)
        receipt = self._submit_answer(target, correct, "panel_answer", "panel_sync")
        digest = _receipt_digest(receipt)
        run["receipt_correct"] = digest
        state = self._lesson_state("panel_answer")
        active = _active_step(state)
        next_step = digest.get("next_step") or str(active.get("step_id") or "")
        run["panel_answer_correct"] = {
            "question": {"question_id": question.get("question_id"), "type": question.get("type")},
            "request": correct,
            "receipt": digest,
            "active_after": active,
        }
        self._assert(run, "L3_correct_answer_graded_correct", digest.get("outcome") == "correct",
                     "outcome=%s result=%s next=%s"
                     % (digest.get("outcome"), digest.get("result"), digest.get("next_step")),
                     "panel_sync", "panel_answer")
        advanced_ok = bool(next_step) and str(active.get("step_id") or "") == next_step
        self._assert(run, "L3_correct_answer_advanced", advanced_ok,
                     "next_step=%s active_after=%s"
                     % (digest.get("next_step"), active.get("step_id")),
                     "panel_sync", "panel_answer_advance")
        self._state_ledger(run, "after_correct_answer")

    def _feedback_correct(self, run: dict) -> None:
        record, _new = self._capture_turn(run, "feedback_correct", LLM_CORRECT_FEEDBACK_MESSAGE,
                                          "feedback_correct")
        reply = record["reply"].strip()
        run["feedback_correct"] = {
            "reply": reply,
            "turn_artifact": record.get("artifact"),
            "new_event_kinds": record["new_event_kinds"],
        }
        # Card ④ only requires receipt grounding for the WRONG-answer feedback;
        # after the correct answer the reply may legitimately recap the earlier
        # wrong attempt, so only the non-empty reply is gated here.
        self._assert(run, "L2_feedback_correct_reply", bool(reply),
                     "reply_len=%d error=%r" % (len(reply), record["error"]),
                     "llm_behavior", "feedback_correct")

    # -- orchestration ------------------------------------------------------
    def _new_run(self, index: int) -> dict:
        return {
            "index": index,
            "target_step": self.target_steps[(index - 1) % len(self.target_steps)],
            "started_at": _now_iso(),
            "turns": [],
            "assertions": [],
            "observations": {},
            "success_conditions": {
                "c1_no_enter_quiz_before_consent": None,
                "c2_consent_one_turn_enter_quiz": None,
                "c3_question_presented": None,
                "c4_feedback_receipt_grounded": None,
                "c5_zero_console_errors": "deferred_dom_leg",
            },
            "result": "running",
        }

    def _run_one(self, run: dict) -> None:
        print("[llm-535] run%d target=%s" % (run["index"], run["target_step"]), flush=True)
        started = time.time()
        try:
            self._create_project(run)
            self._verify_preconditions(run)
            self._start_and_drive(run)
            self._free_chat(run)
            self._consent_turn(run)
            self._panel_answer_wrong(run)
            self._feedback_wrong(run)
            self._panel_answer_correct(run)
            self._feedback_correct(run)
            run["result"] = "pass"
            print("[llm-535] run%d PASS" % run["index"], flush=True)
        except LlmFailure as failure:
            run["result"] = "fail"
            run["failure_class"] = failure.failure_class
            run["failure_stage"] = failure.stage
            run["failure_detail"] = failure.detail
            if failure.extra:
                run["failure_extra"] = failure.extra
            self.report["assertions"].append({
                "run": run["index"],
                "name": "failure:%s/%s" % (failure.failure_class, failure.stage),
                "ok": False,
                "detail": failure.detail,
            })
            print("[llm-535] run%d FAIL class=%s stage=%s: %s" % (
                run["index"], failure.failure_class, failure.stage, failure.detail), flush=True)
        except Exception as exc:  # noqa: BLE001 — device bug umbrella, recorded honestly
            run["result"] = "fail"
            run["failure_class"] = "environment"
            run["failure_stage"] = "device_driver_error"
            run["failure_detail"] = "%s: %s" % (type(exc).__name__, exc)
            run["failure_extra"] = {"device_driver_error": True}
            print("[llm-535] run%d DEVICE ERROR: %s: %s"
                  % (run["index"], type(exc).__name__, exc), flush=True)
        finally:
            run["finished_at"] = _now_iso()
            run["elapsed_s"] = round(time.time() - started, 1)
            self._write_run_report(run)
        if run["result"] != "pass":
            shape = (run.get("failure_class"), run.get("failure_stage"))
            self._consecutive_shapes.append(shape)
            if (len(self._consecutive_shapes) >= 2
                    and self._consecutive_shapes[-1] == self._consecutive_shapes[-2]):
                self.report["stopped_early"] = {
                    "reason": "同一失败形态连续 2 次，按卡 §止损线停止剩余运行（需先补锚点/缩小假设，不原样重跑）",
                    "shape": list(shape),
                    "after_run": run["index"],
                }
                print("[llm-535] STOP-LOSS same failure shape twice: %s" % (shape,), flush=True)

    def _write_run_report(self, run: dict) -> None:
        run_dir = self.artifacts / ("run_%d" % run["index"])
        run_dir.mkdir(parents=True, exist_ok=True)
        (run_dir / "run_report.json").write_text(
            json.dumps(run, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    def _summary_markdown(self) -> str:
        def cell(text: str, limit: int = 120) -> str:
            flat = " ".join(str(text).split()).replace("|", "｜")
            return flat if len(flat) <= limit else flat[:limit] + "…"

        verdict = self.report.get("verdict") or {}
        lines = [
            "# 535 真 LLM 教学环腿 — 运行摘要",
            "",
            "- run_id: `%s`" % self.run_id,
            "- card: `%s`" % LLM_LEG_CARD,
            "- agent: %s" % self.agent_http,
            "- generated: %s" % _now_iso(),
            "- schema: `%s`" % LLM_LEG_SCHEMA_VERSION,
            "",
            "## 判定",
            "",
            "- outcome: `%s`" % self.report.get("outcome"),
            "- runs: %s/%s pass" % (verdict.get("runs_passed"), verdict.get("runs_attempted")),
            "- card_rule: %s" % verdict.get("card_rule"),
            "- c5（零 console 错误）: deferred（本轮无 CDP/DOM，不冒充覆盖）",
            "",
        ]
        if self.report.get("stopped_early"):
            lines.append("- STOP-LOSS: `%s`" % _clip(self.report["stopped_early"], 300))
            lines.append("")
        lines += ["## 每次运行", "",
                  "| run | target | result | class/stage | turns | elapsed_s |",
                  "|---|---|---|---|---|---|"]
        for run in self.report["runs"]:
            lines.append("| %d | %s | %s | %s | %d | %s |" % (
                run.get("index"), run.get("target_step"), run.get("result"),
                ("%s/%s" % (run.get("failure_class"), run.get("failure_stage")))
                if run.get("result") != "pass" else "—",
                len(run.get("turns") or []), run.get("elapsed_s")))
        for run in self.report["runs"]:
            lines += ["", "### run%d target=%s" % (run.get("index"), run.get("target_step")), ""]
            if run.get("result") != "pass":
                lines.append("- failure: `%s` / `%s` — %s" % (
                    run.get("failure_class"), run.get("failure_stage"),
                    _clip(run.get("failure_detail") or "", 500)))
            conditions = run.get("success_conditions") or {}
            lines.append("- success conditions: %s" % ", ".join(
                "%s=%s" % (key.split("_")[0], value) for key, value in conditions.items()))
            lines += ["", "| turn | label | elapsed_s | reply | quiz calls | new engine events | active |",
                      "|---|---|---|---|---|---|---|"]
            for turn_index, turn in enumerate(run.get("turns") or [], start=1):
                active = (turn.get("lesson_state_after") or {}).get("active") or {}
                lines.append("| %d | %s | %s | %s | %s | %s | %s/%s |" % (
                    turn_index, turn.get("label"), turn.get("elapsed_s"),
                    cell(turn.get("reply") or ""),
                    cell([item.get("tool") for item in (turn.get("quiz_calls") or [])], 60) or "—",
                    cell(turn.get("new_event_kinds") or [], 80) or "—",
                    active.get("step_id"), active.get("phase")))
            failed = [row for row in run.get("assertions") or [] if not row.get("ok")]
            if failed:
                lines.append("")
                lines.append("- failed assertions: %s" % "; ".join(
                    "%s（%s）" % (row.get("name"), _clip(row.get("detail") or "", 160))
                    for row in failed))
        failed_global = [row for row in self.report.get("assertions") or []
                         if not row.get("ok") and not str(row.get("name") or "").startswith("failure:")]
        if failed_global:
            lines += ["", "## 失败断言明细", ""]
            for row in failed_global:
                lines.append("- run%s %s: %s" % (row.get("run"), row.get("name"),
                                                 _clip(row.get("detail") or "", 300)))
        lines += ["", "## 未覆盖 / 待窗口补（deferred）", ""]
        for item in self.report.get("deferred") or []:
            lines.append("- " + item)
        lines += ["", "## 假设", ""]
        for item in self.report.get("assumptions") or []:
            lines.append("- " + item)
        return "\n".join(lines) + "\n"

    def _write_reports(self) -> None:
        self.report["finished_at"] = _now_iso()
        report_path = self.artifacts_root / "lesson_e2_llm_report.json"
        report_path.write_text(json.dumps(self.report, ensure_ascii=False, indent=2) + "\n",
                               encoding="utf-8")
        summary_path = self.artifacts_root / "lesson_e2_llm_summary.md"
        summary_path.write_text(self._summary_markdown(), encoding="utf-8")
        print("[llm-535] report=%s summary=%s" % (report_path, summary_path), flush=True)

    def _finish(self) -> int:
        runs = self.report["runs"]
        attempted = len(runs)
        passed = len([run for run in runs if run.get("result") == "pass"])
        failed = [run for run in runs if run.get("result") != "pass"]
        classes = [str(run.get("failure_class") or "") for run in failed]
        if attempted >= 3:
            if passed == attempted:
                card_rule = "PASS（3/3 口径成立）"
            elif passed == attempted - 1:
                card_rule = "RERUN_REQUIRED（2/3：按 llm_behavior 修 prompt/工具描述后加跑 3 次）"
            else:
                card_rule = "STOP_ESCALATE（≤1/3：停损上交）"
        else:
            card_rule = "SAMPLE_INSUFFICIENT（runs=%d <3：装置自测，不作 3/3 判定）" % attempted
        self.report["verdict"] = {
            "runs_attempted": attempted,
            "runs_passed": passed,
            "card_rule": card_rule,
            "failure_classes": classes,
            "dom_leg": "deferred (no CDP in this leg)",
        }
        if attempted and passed == attempted:
            outcome, code = "finished", EXIT_ALL_GREEN
        elif failed and all(failure_class == "environment" for failure_class in classes):
            outcome, code = "environment_interrupt", EXIT_ENV
        else:
            outcome, code = "defect_present", EXIT_DEFECT
        self.report["outcome"] = outcome
        if failed:
            first = failed[0]
            self.report["failure_class"] = first.get("failure_class")
            self.report["failure_stage"] = first.get("failure_stage")
            self.report["failure_detail"] = first.get("failure_detail")
        self._write_reports()
        print("[llm-535] RESULT %s — %s" % (outcome.upper(), card_rule), flush=True)
        return code

    def run(self) -> int:
        try:
            for index in range(1, self.runs + 1):
                run = self._new_run(index)
                self.report["runs"].append(run)
                self._run_one(run)
                if self.report.get("stopped_early"):
                    break
            return self._finish()
        except Exception as exc:  # noqa: BLE001 — environment umbrella (report write failure)
            self.report["outcome"] = "environment_interrupt"
            self.report["detail"] = "%s: %s" % (type(exc).__name__, exc)
            try:
                self._write_reports()
            except Exception:  # noqa: BLE001 — never mask the original failure
                pass
            print("[llm-535] ENVIRONMENT: %s: %s" % (type(exc).__name__, exc), flush=True)
            return EXIT_ENV


# ---------------------------------------------------------------------------
# 537 persona leg (--persona-leg) constants.
# Card: coord/cards/doing/2026-11-28-537-LEGAME-PERSONA-1.md (真栈腿装置).

PERSONA_LEG_SCHEMA_VERSION = "lesson_e2_persona_leg.v1"
PERSONA_LEG_CARD = "537-LEGAME-PERSONA-1"
# Card §跑前口径 (537 真栈): environment / tool_error / product_defect / device_defect.
PERSONA_FAILURE_CLASSES = ("environment", "tool_error", "product_defect", "device_defect")
PERSONA_DEFAULT_DOCUMENT = LLM_DEFAULT_DOCUMENT
PERSONA_DEFAULT_MUSIC_QUESTION = "老师，这一课讲的旋律线是什么意思？"
# Deterministic reply templates shipped by agent/internal/chat/lesson_persona.go —
# the device asserts against these CLOSED forms, never against model wording.
PERSONA_NAME_QUESTION_MARKER = "我怎么称呼你"
PERSONA_COMPLETION_MARKER = "妥了"
# Preset persona-question markers (卡面 8 条已审核预设; a production reply that
# matches NONE of these is still recorded — LLM improvisation is allowed when
# VIT_LESSON_PERSONA_LLM=1 — only the question COUNT is hard).
PERSONA_PRESET_MARKERS = (
    "什么样的人", "搭档", "聊得来", "坐在一块儿", "性格", "什么感觉", "一起聊这段音乐", "合拍",
)
PERSONA_JOURNEYS = ("speak_all", "two_questions", "clarify", "control_direct")
PERSONA_QUESTION_CAP = 3


class PersonaFailure(Exception):
    """A classified --persona-leg failure (card §跑前口径 failure classes)."""

    def __init__(self, failure_class: str, stage: str, detail: str, extra: dict | None = None):
        if failure_class not in PERSONA_FAILURE_CLASSES:
            failure_class = "device_defect"
        super().__init__("[%s/%s] %s" % (failure_class, stage, detail))
        self.failure_class = failure_class
        self.stage = stage
        self.detail = detail
        self.extra = extra or {}


class PersonaLegJourney:
    """537 persona leg: scripted student walks the four card journeys against the
    REAL agent persona faces (chat interception + GET /agent/lesson/persona +
    lesson start-once). Same device posture as the 535 leg: the student only
    sends messages and reads receipts; model wording is recorded, never judged.

    Hard assertions cover ONLY the deterministic surface (card §真栈口径):
      - persona store content (user/vit/persona_text/status/completed_via),
      - question count caps (asked_count per journey, <=3 everywhere),
      - progress started exactly once (zero course writes during the persona
        dialogue; start resumed=false once; second start resumed=true and no
        second node_entered),
      - project isolation (another project's persona cannot leak across).
    Model reply wording / prompt disclosure are RECORDED (report), not judged.
    """

    def __init__(self, agent_http: str, repo_root: Path, artifacts: Path,
                 turn_timeout_s: float = 480.0,
                 document_path: str = PERSONA_DEFAULT_DOCUMENT,
                 opener_switch: bool = False,
                 llm_switch: bool = False,
                 render_path: str = ""):
        self.agent_http = agent_http
        self.repo_root = Path(repo_root).resolve()
        self.artifacts_root = Path(artifacts).resolve()
        self.artifacts = self.artifacts_root / "persona_leg"
        self.artifacts.mkdir(parents=True, exist_ok=True)
        self.turn_timeout_s = float(turn_timeout_s)
        self.document_path = str(document_path)
        self.opener_switch = bool(opener_switch)
        self.llm_switch = bool(llm_switch)
        self.render_path = str(render_path or "").strip()
        self.project_path = ""
        self.project_uuid = ""
        self.conversation_id = ""
        self.agent_events_seq = 0
        self.run_id = "lesson_persona_%s" % uuid_module.uuid4().hex[:8]
        self._consecutive_shapes: list[tuple] = []
        self._journey_projects: dict[str, dict] = {}  # journey -> {path, uuid}（隔离断言用）
        self._journey_state: dict[str, dict] = {}  # journey -> 收口后的画像快照（P4 稳定面 + 隔离对照）
        self.report = {
            "schema_version": PERSONA_LEG_SCHEMA_VERSION,
            "card": PERSONA_LEG_CARD,
            "run_id": self.run_id,
            "started_at": _now_iso(),
            "agent_http": agent_http,
            "config": {
                "journeys": list(PERSONA_JOURNEYS),
                "document": self.document_path,
                "opener_switch": "on" if self.opener_switch else "off",
                "persona_llm_switch": "on" if self.llm_switch else "off",
                "turn_timeout_s": self.turn_timeout_s,
                "render_path": self.render_path,
            },
            "assumptions": [
                "chat identity: the student posts context.project_path/project_uuid, but the persona "
                "interception reads the AGENT harness identity — PA0_agent_project_bound asserts "
                "/agent/ui/state matches the created project (refreshed once via /agent/invoke "
                "get_project_state), same posture as the 535 leg.",
                "the device itself calls POST /agent/lesson/start after the persona flow completes — "
                "in the product this call belongs to the conversation surface; the device simulates "
                "the panel/UI side exactly like the 535 leg simulates answers.",
                "deterministic replies (问候/第一问/完结话术) are closed templates in "
                "chat/lesson_persona.go — asserted; persona main-question wording may be LLM-organized "
                "when VIT_LESSON_PERSONA_LLM=1, so only the question COUNT is hard there.",
                "journey 'clarify' is ADAPTIVE: after the first persona answer the device reads the "
                "flow stage — stage=done (production adopted the partial persona: speak_all path) or "
                "a follow-up question (clarify path); both paths pass, the path taken is recorded, and "
                "asked_count<=3 is hard either way.",
                "prompt-render disclosure and C-layer opener evidence are RECORDED, not judged "
                "(card §真栈口径: model wording is the user's call).",
            ],
            "deferred": [
                "webui 会话面的 DOM 呈现（问候/选项/已发问题复用）与 console 错误：本轮无 VitShell/浏览器，"
                "不做 CDP/DOM——如实 deferred，不冒充已覆盖。",
                "模型回复措辞质量与称呼口吻的自然度：只记录原文，交用户手测评估。",
                "VIT_LESSON_LLM_OPENER=1 时的 [lesson_opener] agent 日志原文：本腿取 enter_step 回执的 "
                "opener 字段作 C 层证据，不解析 agent 进程日志。",
            ],
            "journeys": [],
            "assertions": [],
        }

    # -- HTTP（与 535 腿同型；复用模块级纯助手） ------------------------------
    def _http(self, method: str, path: str, body, timeout_s: float, stage: str):
        try:
            return http_json(self.agent_http, method, path, body, timeout_s)
        except Defect as exc:
            raise PersonaFailure("environment", stage, "agent HTTP non-JSON response: %s" % exc)
        except (OSError, ValueError) as exc:
            raise PersonaFailure("environment", stage,
                                 "agent HTTP transport failed: %s: %s" % (type(exc).__name__, exc))

    def _get(self, path: str, query: dict, stage: str, timeout_s: float = HTTP_TIMEOUT_S):
        pairs = []
        for key, value in query.items():
            if value is None or str(value) == "":
                continue
            pairs.append("%s=%s" % (key, _q(value)))
        url = path + ("?" + "&".join(pairs) if pairs else "")
        return self._http("GET", url, None, timeout_s, stage)

    def _identity(self) -> dict:
        return {"project_path": self.project_path, "project_uuid": self.project_uuid}

    def _lesson_state(self, stage: str) -> dict:
        status, payload = self._get("/agent/lesson/state", self._identity(), stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise PersonaFailure("environment", stage,
                                 "lesson/state read failed (HTTP %s): %s" % (status, _clip(payload)))
        return payload

    def _persona_state(self, stage: str, project_path: str = "", project_uuid: str = "") -> dict:
        query = {"project_path": project_path or self.project_path,
                 "project_uuid": project_uuid or self.project_uuid}
        status, payload = self._get("/agent/lesson/persona", query, stage)
        if status != 200 or not isinstance(payload, dict) or not payload.get("ok"):
            raise PersonaFailure("environment", stage,
                                 "lesson/persona read failed (HTTP %s): %s" % (status, _clip(payload)))
        return payload

    def _ui_state(self, stage: str) -> dict:
        status, payload = self._http("GET", "/agent/ui/state", None, HTTP_TIMEOUT_S, stage)
        if status != 200 or not isinstance(payload, dict):
            raise PersonaFailure("environment", stage, "agent ui/state read failed (HTTP %s)" % status)
        return payload

    def _agent_events(self, conversation_id: str, stage: str) -> list[dict]:
        if not conversation_id:
            return []
        status, payload = self._get("/agent/events", {
            "conversation_id": conversation_id,
            "since": str(self.agent_events_seq),
            "limit": "500",
        }, stage)
        if status != 200 or not isinstance(payload, dict):
            raise PersonaFailure("environment", stage, "agent/events read failed (HTTP %s)" % status)
        try:
            self.agent_events_seq = int(payload.get("next_seq") or self.agent_events_seq)
        except (TypeError, ValueError):
            pass
        return rows_of(payload.get("events"))

    def _chat(self, message: str, stage: str) -> tuple[dict, float]:
        body = {"message": message, "conversation_id": self.conversation_id}
        if self.project_path:
            body["context"] = {"project_path": self.project_path, "project_uuid": self.project_uuid}
        started = time.time()
        status, payload = self._http("POST", "/agent/chat", body, self.turn_timeout_s, stage)
        elapsed = time.time() - started
        if status != 200:
            raise PersonaFailure("environment", stage,
                                 "agent/chat HTTP %s: %s" % (status, _clip(payload)))
        if not isinstance(payload, dict):
            raise PersonaFailure("environment", stage, "agent/chat response is not a JSON object")
        error = str(payload.get("error") or "").strip()
        if error and not str(payload.get("reply") or "").strip():
            raise PersonaFailure("environment", stage,
                                 "agent/chat failed (error=%r, empty reply)" % error)
        return payload, elapsed

    # -- bookkeeping ---------------------------------------------------------
    def _assert(self, journey: dict, name: str, ok: bool, detail: str,
                failure_class: str, stage: str) -> None:
        journey["assertions"].append({"name": name, "ok": bool(ok), "detail": detail})
        self.report["assertions"].append({"journey": journey["name"], "name": name,
                                          "ok": bool(ok), "detail": detail})
        print("[persona-537] %s %-40s %s%s" % (
            journey["name"], name, "PASS" if ok else "FAIL", (" — " + detail) if detail else ""), flush=True)
        if not ok:
            raise PersonaFailure(failure_class, stage, "%s: %s" % (name, detail))

    def _observe(self, journey: dict, key: str, value) -> None:
        journey.setdefault("observations", {})[key] = value

    def _persona_flow_counts(self, persona: dict) -> dict:
        flow = persona.get("flow") if isinstance(persona.get("flow"), dict) else {}
        try:
            asked = int(flow.get("asked_count") or 0)
        except (TypeError, ValueError):
            asked = -1
        return {"stage": str(flow.get("stage") or ""), "asked_count": asked,
                "asked_kind": str(flow.get("asked_kind") or ""),
                "asked_text": str(flow.get("asked_text") or "")}

    def _persona_view(self, persona: dict) -> dict:
        view = persona.get("persona") if isinstance(persona.get("persona"), dict) else {}
        return {
            "user_address": str(view.get("user_address") or ""),
            "vit_address": str(view.get("vit_address") or ""),
            "persona_text": str(view.get("persona_text") or ""),
            "status": str(view.get("status") or ""),
        }

    # -- per-turn capture（persona 轮：画像面 + 课程面双向取证） --------------
    def _capture_turn(self, journey: dict, label: str, message: str, stage: str,
                      baseline_state: dict | None = None) -> tuple[dict, dict]:
        before = baseline_state if baseline_state is not None else self._lesson_state(stage)
        before_steps = _step_rows(_state_steps(before))
        baseline_seq = _event_max_seq(_state_events(before))
        payload, elapsed = self._chat(message, stage)
        conversation_id = str(payload.get("conversation_id") or self.conversation_id)
        if conversation_id:
            self.conversation_id = conversation_id
        events = self._agent_events(conversation_id, stage)
        after_state = self._lesson_state(stage)
        after_events = _state_events(after_state)
        new_events = [event for event in after_events if _seq_of(event) > baseline_seq]
        tool_items = _tool_items_from_events(events)
        persona_after = self._persona_state(stage)
        record = {
            "label": label,
            "request": {
                "message": message,
                "conversation_id": self.conversation_id,
                "context": {"project_path": self.project_path, "project_uuid": self.project_uuid},
            },
            "elapsed_s": round(elapsed, 3),
            "conversation_id": conversation_id,
            "reply": str(payload.get("reply") or ""),
            "workflow": str(payload.get("workflow") or ""),
            "stop_reason": str(payload.get("stop_reason") or ""),
            "error": str(payload.get("error") or ""),
            "typed_events": payload.get("typed_events") if isinstance(payload.get("typed_events"), list) else [],
            "agent_events": [_event_digest(event) for event in events],
            "tool_items": tool_items,
            "lesson_state_before": {
                "active": _active_step(before),
                "step_count": len(before_steps),
                "max_event_seq": baseline_seq,
            },
            "lesson_state_after": {
                "active": _active_step(after_state),
                "steps": _step_rows(_state_steps(after_state)),
                "max_event_seq": _event_max_seq(after_events),
            },
            "new_lesson_events": [_event_digest(event) for event in new_events],
            "new_event_kinds": sorted({str(event.get("kind") or "") for event in new_events}),
            "persona_after": persona_after,
        }
        journey["turns"].append(record)
        journey_dir = self.artifacts / ("journey_%s" % journey["name"])
        journey_dir.mkdir(parents=True, exist_ok=True)
        artifact = "turn_%02d_%s.json" % (len(journey["turns"]), label)
        record["artifact"] = artifact
        (journey_dir / artifact).write_text(json.dumps(record, ensure_ascii=False, indent=2) + "\n",
                                            encoding="utf-8")
        print("[persona-537] %s turn %-14s %.1fs workflow=%s reply_len=%d new_events=%s" % (
            journey["name"], label, elapsed, record["workflow"] or "-",
            len(record["reply"]), record["new_event_kinds"]), flush=True)
        return record, persona_after

    # -- journey phases ------------------------------------------------------
    def _create_project(self, journey: dict) -> None:
        document = (self.repo_root / self.document_path).resolve()
        if not document.is_file():
            raise PersonaFailure("environment", "project_create", "lesson document missing: %s" % document)
        target = (self.artifacts / ("journey_%s" % journey["name"])
                  / ("lesson_persona_%s.vit" % journey["name"])).resolve()
        target.parent.mkdir(parents=True, exist_ok=True)
        body = {
            "document_path": str(document),
            "project_path": str(target),
            "project_name": "537 人设腿 %s" % journey["name"],
        }
        status, payload = self._http("POST", "/agent/lesson/document/create", body,
                                     max(self.turn_timeout_s, 120.0), "project_create")
        payload = payload if isinstance(payload, dict) else {}
        if status != 200 or not payload.get("ok"):
            error = payload.get("error") if isinstance(payload.get("error"), dict) else {}
            raise PersonaFailure("environment", "project_create",
                                 "lesson/document/create failed (HTTP %s code=%s): %s" % (
                                     status, str(error.get("code") or ""), _clip(error or payload)),
                                 {"http_status": status, "error_code": str(error.get("code") or "")})
        self.project_path = str(payload.get("project_path") or target)
        self.project_uuid = str(payload.get("project_uuid") or "")
        if not self.project_uuid:
            raise PersonaFailure("environment", "project_create",
                                 "document/create receipt has no project_uuid: %s" % _clip(payload))
        self.conversation_id = ""
        journey["project"] = {
            "source": "lesson/document/create",
            "document": str(document),
            "path": self.project_path,
            "uuid": self.project_uuid,
        }
        print("[persona-537] %s project created path=%s uuid=%s"
              % (journey["name"], self.project_path, self.project_uuid), flush=True)

    def _verify_preconditions(self, journey: dict) -> None:
        status, binding = self._get("/agent/lesson/document/status", self._identity(),
                                    "precondition_document")
        binding = binding if isinstance(binding, dict) else {}
        bound = (status == 200 and binding.get("ok") is True
                 and binding.get("bound") is True and binding.get("hash_match") is True)
        journey["document_binding"] = {
            "http": status, "bound": binding.get("bound"), "hash_match": binding.get("hash_match"),
            "lesson_id": binding.get("lesson_id"),
        }
        self._assert(journey, "PA0_document_bound", bound,
                     "bound=%s hash_match=%s" % (binding.get("bound"), binding.get("hash_match")),
                     "environment", "precondition_document")
        ui_state = self._ui_state("precondition_identity")
        project = ui_state.get("project") if isinstance(ui_state.get("project"), dict) else {}
        agent_path = str(project.get("project_path") or "")
        if not _same_path(agent_path, self.project_path):
            status_invoke, _ = self._http(
                "POST", "/agent/invoke",
                {"tool": "get_project_state", "args": {}, "confirmed": True, "source": "lesson_persona_leg"},
                HTTP_TIMEOUT_S, "precondition_identity")
            ui_state = self._ui_state("precondition_identity")
            project = ui_state.get("project") if isinstance(ui_state.get("project"), dict) else {}
            agent_path = str(project.get("project_path") or "")
            self._observe(journey, "identity_refresh_invoke_status", status_invoke)
        self._assert(journey, "PA0_agent_project_bound", _same_path(agent_path, self.project_path),
                     "agent ui project=%r expected=%r (persona interception reads the harness identity)"
                     % (agent_path, self.project_path),
                     "environment", "precondition_identity")

    def _pre_persona_gates(self, journey: dict) -> None:
        state = self._lesson_state("persona_gates")
        exists = bool(state.get("exists"))
        self._assert(journey, "P0_lesson_not_started", not exists,
                     "exists=%s (问候与人设属于工程前置对话：乐局尚未开始)" % exists,
                     "product_defect", "persona_gates")
        persona = self._persona_state("persona_gates")
        flow = self._persona_flow_counts(persona)
        started = bool(persona.get("started"))
        self._assert(journey, "P0_persona_stage_greeting",
                     flow["stage"] == "greeting" and not started,
                     "stage=%s started=%s (fresh journey expects the greeting gate)"
                     % (flow["stage"], started),
                     "product_defect", "persona_gates")
        journey["persona_initial"] = persona

    def _assert_persona_turn(self, journey: dict, record: dict, label: str) -> None:
        # 问候与人设属于工程前置对话：零课程写入（硬断言，卡 §行为 1）。
        new_kinds = [kind for kind in record["new_event_kinds"] if kind in LLM_ADVANCE_EVENT_KINDS]
        steps_before = record["lesson_state_before"].get("steps") or []
        steps_after = record["lesson_state_after"].get("steps") or []
        self._assert(journey, "P2_%s_no_course_writes" % label,
                     not new_kinds and steps_before == steps_after
                     and record["lesson_state_after"].get("max_event_seq")
                     == record["lesson_state_before"].get("max_event_seq"),
                     "new_events=%s steps_changed=%s" % (record["new_event_kinds"],
                                                         steps_before != steps_after),
                     "product_defect", "persona_dialogue")
        self._assert(journey, "P2_%s_reply" % label, bool(record["reply"].strip()),
                     "reply_len=%d error=%r" % (len(record["reply"]), record["error"]),
                     "environment", "persona_dialogue")

    def _journey_speak_all(self, journey: dict) -> None:
        record, _ = self._capture_turn(journey, "greet_chat_first", "先聊两句", "persona_dialogue")
        self._assert_persona_turn(journey, record, "greet_chat_first")
        self._assert(journey, "P1_name_question_asked",
                     PERSONA_NAME_QUESTION_MARKER in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        flow = self._persona_flow_counts(record["persona_after"])
        self._assert(journey, "P1_asked_count_is_1", flow["asked_count"] == 1,
                     "asked_count=%s kind=%s" % (flow["asked_count"], flow["asked_kind"]),
                     "product_defect", "persona_dialogue")
        record, persona = self._capture_turn(
            journey, "speak_all", "叫我小林，我叫你阿维。你像我乐队里那个说话很直的朋友就行。",
            "persona_dialogue")
        self._assert_persona_turn(journey, record, "speak_all")
        self._assert(journey, "P2_speak_all_completed",
                     PERSONA_COMPLETION_MARKER in record["reply"] and "小林" in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        second_question = (PERSONA_NAME_QUESTION_MARKER in record["reply"]
                           or any(marker in record["reply"] for marker in PERSONA_PRESET_MARKERS))
        self._assert(journey, "P2_speak_all_no_second_question", not second_question,
                     "reply=%r (一次说齐后不得再发第二问)" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        flow = self._persona_flow_counts(persona)
        self._assert(journey, "P2_speak_all_asked_stays_1", flow["asked_count"] == 1,
                     "asked_count=%s stage=%s" % (flow["asked_count"], flow["stage"]),
                     "product_defect", "persona_dialogue")
        view = self._persona_view(persona)
        self._assert(journey, "P2_speak_all_persona_receipt",
                     view["user_address"] == "小林" and view["vit_address"] == "阿维"
                     and "直" in view["persona_text"] and view["status"] == "collected",
                     "persona=%s" % _clip(view, 300),
                     "product_defect", "persona_receipt")
        self._journey_state[journey["name"]] = view

    def _journey_two_questions(self, journey: dict) -> None:
        record, _ = self._capture_turn(journey, "greet_chat_first", "先聊两句", "persona_dialogue")
        self._assert_persona_turn(journey, record, "greet_chat_first")
        self._assert(journey, "P1_name_question_asked",
                     PERSONA_NAME_QUESTION_MARKER in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        record, persona = self._capture_turn(journey, "name_only", "叫我小林", "persona_dialogue")
        self._assert_persona_turn(journey, record, "name_only")
        flow = self._persona_flow_counts(persona)
        self._assert(journey, "P2_second_question_asked",
                     flow["asked_count"] == 2 and flow["stage"] == "q_persona",
                     "asked_count=%s stage=%s kind=%s asked_text=%r (两问起步：只说称呼后必须还有一问)"
                     % (flow["asked_count"], flow["stage"], flow["asked_kind"], flow["asked_text"]),
                     "product_defect", "persona_dialogue")
        source = ("llm" if self.llm_switch else "preset")
        matched = any(marker in flow["asked_text"] for marker in PERSONA_PRESET_MARKERS)
        self._observe(journey, "persona_question_source",
                      "%s (VIT_LESSON_PERSONA_LLM=%s); preset_markers_matched=%s; asked_text=%r"
                      % (source, "on" if self.llm_switch else "off", matched, flow["asked_text"]))
        record, persona = self._capture_turn(
            journey, "persona_answer", "像个温和的老师，说话别太客套", "persona_dialogue")
        self._assert_persona_turn(journey, record, "persona_answer")
        self._assert(journey, "P2_two_questions_completed",
                     PERSONA_COMPLETION_MARKER in record["reply"] and "小林" in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        view = self._persona_view(persona)
        self._assert(journey, "P2_two_questions_persona_receipt",
                     view["user_address"] == "小林" and view["vit_address"] == "Vit"
                     and "温和" in view["persona_text"] and view["status"] == "collected",
                     "persona=%s (vit 沿用原名 Vit；user 原意保留)" % _clip(view, 300),
                     "product_defect", "persona_receipt")
        self._journey_state[journey["name"]] = view

    def _journey_clarify(self, journey: dict) -> None:
        record, _ = self._capture_turn(journey, "greet_chat_first", "先聊两句", "persona_dialogue")
        self._assert_persona_turn(journey, record, "greet_chat_first")
        self._assert(journey, "P1_name_question_asked",
                     PERSONA_NAME_QUESTION_MARKER in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        record, persona = self._capture_turn(
            journey, "partial_persona", "叫我小林，你像朋友一点", "persona_dialogue")
        self._assert_persona_turn(journey, record, "partial_persona")
        flow = self._persona_flow_counts(persona)
        self._assert(journey, "P2_question_count_within_cap",
                     0 <= flow["asked_count"] <= PERSONA_QUESTION_CAP,
                     "asked_count=%s stage=%s (三问上限执法)" % (flow["asked_count"], flow["stage"]),
                     "product_defect", "persona_dialogue")
        if flow["stage"] == "done":
            # 生产把首答里的人设线索直接收口（说齐路径）：如实记录，不算失败。
            self._observe(journey, "clarify_path", "speak_all_adopted")
            self._observe(journey, "clarify_note",
                          "生产未发澄清问（首答人设线索被直接采用）；asked_count=%s。"
                          "VIT_LESSON_PERSONA_LLM=%s 时的现场组织只影响问句来源（记录，不判）。"
                          % (flow["asked_count"], "on" if self.llm_switch else "off"))
            view = self._persona_view(persona)
        else:
            self._observe(journey, "clarify_path", "clarify_followup")
            self._observe(journey, "clarify_question",
                          "asked_kind=%s asked_text=%r (VIT_LESSON_PERSONA_LLM=%s)"
                          % (flow["asked_kind"], flow["asked_text"],
                             "on" if self.llm_switch else "off"))
            record, persona = self._capture_turn(
                journey, "clarify_answer", "说话直一点，别太客套就行", "persona_dialogue")
            self._assert_persona_turn(journey, record, "clarify_answer")
            self._assert(journey, "P2_clarify_completed",
                         PERSONA_COMPLETION_MARKER in record["reply"],
                         "reply=%r" % _clip(record["reply"], 200),
                         "product_defect", "persona_dialogue")
            flow_after = self._persona_flow_counts(persona)
            self._assert(journey, "P2_clarify_asked_within_cap",
                         0 <= flow_after["asked_count"] <= PERSONA_QUESTION_CAP,
                         "asked_count=%s" % flow_after["asked_count"],
                         "product_defect", "persona_dialogue")
            view = self._persona_view(persona)
        self._assert(journey, "P2_clarify_persona_receipt",
                     view["user_address"] == "小林" and view["status"] == "collected",
                     "persona=%s" % _clip(view, 300),
                     "product_defect", "persona_receipt")
        self._journey_state[journey["name"]] = view

    def _journey_control_direct(self, journey: dict) -> None:
        record, persona = self._capture_turn(journey, "start_direct", "直接开始", "persona_dialogue")
        self._assert_persona_turn(journey, record, "start_direct")
        self._assert(journey, "P2_direct_completed",
                     PERSONA_COMPLETION_MARKER in record["reply"],
                     "reply=%r" % _clip(record["reply"], 200),
                     "product_defect", "persona_dialogue")
        flow = self._persona_flow_counts(persona)
        self._assert(journey, "P2_direct_zero_questions", flow["asked_count"] == 0,
                     "asked_count=%s stage=%s (直接开始：不问任何问题)" % (flow["asked_count"], flow["stage"]),
                     "product_defect", "persona_dialogue")
        view = self._persona_view(persona)
        self._assert(journey, "P2_direct_default_receipt",
                     view["user_address"] == "你" and view["vit_address"] == "Vit"
                     and view["status"] == "default",
                     "persona=%s (默认画像；completed_via 空)" % _clip(view, 300),
                     "product_defect", "persona_receipt")
        self._journey_state[journey["name"]] = view

    def _start_once_and_question(self, journey: dict) -> None:
        # 进度只启动一次：人设对话零课程写入已在 P2 断言；这里由装置代 UI 调
        # lesson/start（面板/会话面语义），断言首节点恰好进入一次 + 幂等恢复。
        status, started = self._http("POST", "/agent/lesson/start",
                                     dict(self._identity(), conversation_id=""),
                                     HTTP_TIMEOUT_S, "lesson_start")
        started = started if isinstance(started, dict) else {}
        if status != 200 or not started.get("ok"):
            raise PersonaFailure("tool_error", "lesson_start",
                                 "lesson/start failed (HTTP %s): %s" % (status, _clip(started)))
        resumed = bool(started.get("resumed"))
        self._assert(journey, "P3_start_fresh", not resumed,
                     "resumed=%s (画像收口后首次启动)" % resumed,
                     "product_defect", "lesson_start")
        state = self._lesson_state("lesson_start")
        # 609-A: the first lesson step comes from the engine state (state
        # steps[]), falling back to the course document; both unavailable ->
        # device_defect (no hardcoded first step).
        first_step_id = first_step_id_from_state(state)
        doc_file = (self.repo_root / self.document_path).resolve()
        if not first_step_id:
            try:
                doc_steps = _document_course_steps(load_lesson_document_yaml(doc_file))
                first_step_id = str((doc_steps[0].get("id") if doc_steps else "") or "").strip()
            except Defect:
                first_step_id = ""
        if not first_step_id:
            raise PersonaFailure("device_defect", "lesson_start",
                                 "cannot resolve the first lesson step: engine state disclosed no "
                                 "steps and the lesson document is unavailable (%s)" % doc_file)
        events = _state_events(state)
        entered = [event for event in events
                   if str(event.get("kind") or "") == "node_entered"
                   and str(event.get("step_id") or "") == first_step_id]
        self._assert(journey, "P3_first_node_entered_once", len(entered) == 1,
                     "node_entered(%s)=%d (进度只启动一次)" % (first_step_id, len(entered)),
                     "product_defect", "lesson_start")
        # 幂等恢复：第二次 start resumed=true 且不再进节点。
        status2, started2 = self._http("POST", "/agent/lesson/start",
                                       dict(self._identity(), conversation_id=""),
                                       HTTP_TIMEOUT_S, "lesson_start_resume")
        started2 = started2 if isinstance(started2, dict) else {}
        if status2 != 200 or not started2.get("ok"):
            raise PersonaFailure("tool_error", "lesson_start_resume",
                                 "lesson/start(resume) failed (HTTP %s): %s" % (status2, _clip(started2)))
        state2 = self._lesson_state("lesson_start_resume")
        entered2 = [event for event in _state_events(state2)
                    if str(event.get("kind") or "") == "node_entered"
                    and str(event.get("step_id") or "") == first_step_id]
        self._assert(journey, "P3_resume_idempotent",
                     bool(started2.get("resumed")) and len(entered2) == 1,
                     "resumed=%s node_entered(%s)=%d" % (started2.get("resumed"), first_step_id, len(entered2)),
                     "product_defect", "lesson_start_resume")
        # C 层开场白证据（enter_step 回执 opener 字段；开关关=如实记 off）。
        status_e, entered_receipt = self._http("POST", "/agent/lesson/enter_step",
                                               dict(self._identity(), step_id=first_step_id,
                                                    mode="work", conversation_id=""),
                                               HTTP_TIMEOUT_S, "opener_evidence")
        entered_receipt = entered_receipt if isinstance(entered_receipt, dict) else {}
        opener = str(entered_receipt.get("opener") or "")
        if self.opener_switch:
            self._observe(journey, "c_layer_opener_evidence",
                          "VIT_LESSON_LLM_OPENER=on; receipt.opener=%r (空=校验未过静默回退，"
                          "回执如实记录，不判措辞)" % opener)
        else:
            self._observe(journey, "c_layer_opener_evidence",
                          "VIT_LESSON_LLM_OPENER=off（回执 opener 字段缺席属预期；"
                          "receipt_opener_present=%s）" % bool(opener))
        # 开始后的固定音乐问题：真实模型轮——只记录，措辞不判（卡 §真栈口径）。
        record, _ = self._capture_turn(journey, "music_question",
                                       PERSONA_DEFAULT_MUSIC_QUESTION, "post_start_chat")
        self._assert(journey, "P4_music_question_reply", bool(record["reply"].strip()),
                     "reply_len=%d error=%r" % (len(record["reply"]), record["error"]),
                     "environment", "post_start_chat")
        persona_now = self._persona_state("post_start_chat")
        view_now = self._persona_view(persona_now)
        expected = self._journey_state.get(journey["name"]) or {}
        self._assert(journey, "P4_persona_stable_after_chat",
                     view_now == expected,
                     "after=%s expected=%s (聊天轮不得改写画像)" % (_clip(view_now, 200), _clip(expected, 200)),
                     "product_defect", "post_start_chat")
        journey["music_question"] = {
            "question": PERSONA_DEFAULT_MUSIC_QUESTION,
            "reply": record["reply"],
            "conversation_id": record["conversation_id"],
            "turn_artifact": record.get("artifact"),
        }

    def _assert_isolation(self, journey: dict) -> None:
        # 工程隔离：另开一局后，先前工程的画像逐字段不变（按工程身份隔离）。
        checked = 0
        for other_name, expected in self._journey_state.items():
            if not expected or expected.get("status") != "collected":
                continue
            project = self._journey_projects.get(other_name) or {}
            if not project.get("uuid"):
                continue
            persona = self._persona_state("isolation", project.get("path"), project.get("uuid"))
            view = self._persona_view(persona)
            self._assert(journey, "P5_isolation_%s" % other_name, view == expected,
                         "%s after=%s expected=%s (另一局画像不得串场)" % (
                             other_name, _clip(view, 200), _clip(expected, 200)),
                         "product_defect", "isolation")
            checked += 1
        self._assert(journey, "P5_isolation_targets_present", checked >= 1,
                     "checked=%d (需要至少一个已收口画像的先前工程做隔离对照)" % checked,
                     "device_defect", "isolation")

    # -- prompt render evidence（记录面，不判） ------------------------------
    def _render_evidence(self) -> None:
        evidence = {
            "render_path": self.render_path,
            "file_present": False,
            "rows_total": 0,
            "rows_unparseable": 0,
            "per_journey": {},
        }
        if not self.render_path:
            evidence["note"] = "render path not provided（ps1 -PersonaLeg 会注入；自测可预置样例）"
            self.report["model_request_persona_disclosure"] = evidence
            return
        path = Path(self.render_path)
        if not path.is_file():
            evidence["note"] = "render jsonl missing at %s（agent 未产出；记 environment 观察）" % path
            self.report["model_request_persona_disclosure"] = evidence
            return
        evidence["file_present"] = True
        rows_by_conversation: dict[str, int] = {}
        text_by_conversation: dict[str, list[str]] = {}
        try:
            raw = path.read_text(encoding="utf-8", errors="replace")
        except OSError as exc:
            evidence["note"] = "render jsonl read failed: %s" % exc
            self.report["model_request_persona_disclosure"] = evidence
            return
        for line in raw.splitlines():
            line = line.strip()
            if not line:
                continue
            evidence["rows_total"] += 1
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                evidence["rows_unparseable"] += 1
                continue
            conversation_id = str(row.get("conversation_id") or "")
            rows_by_conversation[conversation_id] = rows_by_conversation.get(conversation_id, 0) + 1
            text_by_conversation.setdefault(conversation_id, []).append(json.dumps(row, ensure_ascii=False))
        for journey in self.report["journeys"]:
            music = journey.get("music_question") or {}
            conversation_id = str(music.get("conversation_id") or "")
            view = self._journey_state.get(journey.get("name")) or {}
            markers = [value for value in (view.get("user_address"), view.get("vit_address"))
                       if value and value not in ("你", "Vit")]
            persona_text = view.get("persona_text") or ""
            if persona_text:
                markers.append(persona_text[:12])
            row_count = rows_by_conversation.get(conversation_id, 0)
            found: list[str] = []
            if conversation_id:
                for text in text_by_conversation.get(conversation_id, []):
                    found += [marker for marker in markers
                              if marker and marker in text and marker not in found]
            evidence["per_journey"][journey.get("name") or ""] = {
                "music_question_conversation_id": conversation_id,
                "render_rows_for_conversation": row_count,
                "markers_expected": markers,
                "markers_found": found,
                "disclosed": bool(found) if row_count else None,
                "note": ("disclosed=true 仅当该会话的 render 行携带双方称呼/人设；"
                         "row_count=0 → disclosed=null（无法归属，如实记）"),
            }
        self.report["model_request_persona_disclosure"] = evidence

    # -- journey orchestration ----------------------------------------------
    def _journey_handlers(self) -> dict:
        return {
            "speak_all": self._journey_speak_all,
            "two_questions": self._journey_two_questions,
            "clarify": self._journey_clarify,
            "control_direct": self._journey_control_direct,
        }

    def _new_journey(self, name: str) -> dict:
        return {
            "name": name,
            "started_at": _now_iso(),
            "turns": [],
            "assertions": [],
            "observations": {},
            "ledger": [],
            "result": "running",
        }

    def _run_one(self, journey: dict) -> None:
        print("[persona-537] journey=%s" % journey["name"], flush=True)
        started = time.time()
        self.project_path = ""
        self.project_uuid = ""
        self.conversation_id = ""
        try:
            self._create_project(journey)
            self._journey_projects[journey["name"]] = {
                "path": self.project_path, "uuid": self.project_uuid,
            }
            self._verify_preconditions(journey)
            self._pre_persona_gates(journey)
            self._journey_handlers()[journey["name"]](journey)
            self._start_once_and_question(journey)
            if journey["name"] == "control_direct":
                self._assert_isolation(journey)
            journey["result"] = "pass"
            print("[persona-537] journey=%s PASS" % journey["name"], flush=True)
        except PersonaFailure as failure:
            journey["result"] = "fail"
            journey["failure_class"] = failure.failure_class
            journey["failure_stage"] = failure.stage
            journey["failure_detail"] = failure.detail
            if failure.extra:
                journey["failure_extra"] = failure.extra
            self.report["assertions"].append({
                "journey": journey["name"],
                "name": "failure:%s/%s" % (failure.failure_class, failure.stage),
                "ok": False,
                "detail": failure.detail,
            })
            print("[persona-537] journey=%s FAIL class=%s stage=%s: %s" % (
                journey["name"], failure.failure_class, failure.stage, failure.detail), flush=True)
        except Exception as exc:  # noqa: BLE001 — device bug umbrella, recorded honestly
            journey["result"] = "fail"
            journey["failure_class"] = "device_defect"
            journey["failure_stage"] = "device_driver_error"
            journey["failure_detail"] = "%s: %s" % (type(exc).__name__, exc)
            journey["failure_extra"] = {"device_driver_error": True}
            print("[persona-537] journey=%s DEVICE ERROR: %s: %s"
                  % (journey["name"], type(exc).__name__, exc), flush=True)
        finally:
            journey["finished_at"] = _now_iso()
            journey["elapsed_s"] = round(time.time() - started, 1)
            self._write_journey_report(journey)
        if journey["result"] != "pass":
            shape = (journey.get("failure_class"), journey.get("failure_stage"))
            self._consecutive_shapes.append(shape)
            if (len(self._consecutive_shapes) >= 2
                    and self._consecutive_shapes[-1] == self._consecutive_shapes[-2]):
                self.report["stopped_early"] = {
                    "reason": "同一失败形态连续 2 次，按卡 §止损线停止剩余旅程（需先补锚点/缩小假设，不原样重跑）",
                    "shape": list(shape),
                    "after_journey": journey["name"],
                }
                print("[persona-537] STOP-LOSS same failure shape twice: %s" % (shape,), flush=True)

    def _write_journey_report(self, journey: dict) -> None:
        journey_dir = self.artifacts / ("journey_%s" % journey["name"])
        journey_dir.mkdir(parents=True, exist_ok=True)
        (journey_dir / "journey_report.json").write_text(
            json.dumps(journey, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    def _summary_markdown(self) -> str:
        def cell(text, limit: int = 120) -> str:
            flat = " ".join(str(text).split()).replace("|", "｜")
            return flat if len(flat) <= limit else flat[:limit] + "…"

        lines = [
            "# 537 人设腿（真栈装置）— 运行摘要",
            "",
            "- run_id: `%s`" % self.run_id,
            "- card: `%s`" % PERSONA_LEG_CARD,
            "- agent: %s" % self.agent_http,
            "- generated: %s" % _now_iso(),
            "- switches: VIT_LESSON_LLM_OPENER=%s VIT_LESSON_PERSONA_LLM=%s" % (
                "on" if self.opener_switch else "off", "on" if self.llm_switch else "off"),
            "",
            "## 判定",
            "",
            "- outcome: `%s`" % self.report.get("outcome"),
            "- journeys: %s/%s pass" % (self.report.get("verdict", {}).get("journeys_passed"),
                                        self.report.get("verdict", {}).get("journeys_attempted")),
            "- DOM/CDP: deferred（本轮无 VitShell/浏览器，不冒充覆盖）",
            "",
        ]
        if self.report.get("stopped_early"):
            lines.append("- STOP-LOSS: `%s`" % _clip(self.report["stopped_early"], 300))
            lines.append("")
        lines += ["## 旅程", "",
                  "| journey | result | class/stage | turns | elapsed_s |",
                  "|---|---|---|---|---|"]
        for journey in self.report["journeys"]:
            lines.append("| %s | %s | %s | %d | %s |" % (
                journey.get("name"), journey.get("result"),
                ("%s/%s" % (journey.get("failure_class"), journey.get("failure_stage")))
                if journey.get("result") != "pass" else "—",
                len(journey.get("turns") or []), journey.get("elapsed_s")))
        for journey in self.report["journeys"]:
            lines += ["", "### journey %s" % journey.get("name"), ""]
            if journey.get("result") != "pass":
                lines.append("- failure: `%s` / `%s` — %s" % (
                    journey.get("failure_class"), journey.get("failure_stage"),
                    _clip(journey.get("failure_detail") or "", 500)))
            for key, value in (journey.get("observations") or {}).items():
                lines.append("- %s: %s" % (key, cell(value, 300)))
            music = journey.get("music_question")
            if music:
                lines.append("- 音乐问题轮（记录不判）：reply=%s" % cell(music.get("reply"), 400))
            lines += ["", "| turn | label | elapsed_s | workflow | reply | new engine events |",
                      "|---|---|---|---|---|---|"]
            for turn_index, turn in enumerate(journey.get("turns") or [], start=1):
                lines.append("| %d | %s | %s | %s | %s | %s |" % (
                    turn_index, turn.get("label"), turn.get("elapsed_s"), turn.get("workflow") or "—",
                    cell(turn.get("reply") or ""), cell(turn.get("new_event_kinds") or [], 60) or "—"))
            failed = [row for row in journey.get("assertions") or [] if not row.get("ok")]
            if failed:
                lines.append("")
                lines.append("- failed assertions: %s" % "; ".join(
                    "%s（%s）" % (row.get("name"), _clip(row.get("detail") or "", 160))
                    for row in failed))
        disclosure = self.report.get("model_request_persona_disclosure") or {}
        lines += ["", "## 模型请求画像披露（记录面，不判）", ""]
        lines.append("- render_path: `%s` file_present=%s rows=%s unparseable=%s" % (
            disclosure.get("render_path"), disclosure.get("file_present"),
            disclosure.get("rows_total"), disclosure.get("rows_unparseable")))
        for name, row in (disclosure.get("per_journey") or {}).items():
            lines.append("- %s: conversation=%s rows=%s disclosed=%s markers_found=%s" % (
                name, row.get("music_question_conversation_id"),
                row.get("render_rows_for_conversation"), row.get("disclosed"),
                cell(row.get("markers_found"), 120)))
        failed_global = [row for row in self.report.get("assertions") or []
                         if not row.get("ok") and not str(row.get("name") or "").startswith("failure:")]
        if failed_global:
            lines += ["", "## 失败断言明细", ""]
            for row in failed_global:
                lines.append("- %s %s: %s" % (row.get("journey"), row.get("name"),
                                              _clip(row.get("detail") or "", 300)))
        lines += ["", "## 未覆盖 / 待窗口补（deferred）", ""]
        for item in self.report.get("deferred") or []:
            lines.append("- " + item)
        lines += ["", "## 假设", ""]
        for item in self.report.get("assumptions") or []:
            lines.append("- " + item)
        return "\n".join(lines) + "\n"

    def _write_reports(self) -> None:
        self.report["finished_at"] = _now_iso()
        report_path = self.artifacts_root / "lesson_e2_persona_report.json"
        report_path.write_text(json.dumps(self.report, ensure_ascii=False, indent=2) + "\n",
                               encoding="utf-8")
        summary_path = self.artifacts_root / "lesson_e2_persona_summary.md"
        summary_path.write_text(self._summary_markdown(), encoding="utf-8")
        print("[persona-537] report=%s summary=%s" % (report_path, summary_path), flush=True)

    def _finish(self) -> int:
        journeys = self.report["journeys"]
        attempted = len(journeys)
        passed = len([journey for journey in journeys if journey.get("result") == "pass"])
        failed = [journey for journey in journeys if journey.get("result") != "pass"]
        classes = [str(journey.get("failure_class") or "") for journey in failed]
        self.report["verdict"] = {
            "journeys_attempted": attempted,
            "journeys_passed": passed,
            "failure_classes": classes,
            "dom_leg": "deferred (no CDP in this leg)",
        }
        if attempted and passed == attempted:
            outcome, code = "finished", EXIT_ALL_GREEN
        elif failed and all(failure_class == "environment" for failure_class in classes):
            outcome, code = "environment_interrupt", EXIT_ENV
        else:
            outcome, code = "defect_present", EXIT_DEFECT
        self.report["outcome"] = outcome
        if failed:
            first = failed[0]
            self.report["failure_class"] = first.get("failure_class")
            self.report["failure_stage"] = first.get("failure_stage")
            self.report["failure_detail"] = first.get("failure_detail")
        self._render_evidence()
        self._write_reports()
        print("[persona-537] RESULT %s — journeys %s/%s pass" % (
            outcome.upper(), passed, attempted), flush=True)
        return code

    def run(self) -> int:
        try:
            for name in PERSONA_JOURNEYS:
                journey = self._new_journey(name)
                self.report["journeys"].append(journey)
                self._run_one(journey)
                if self.report.get("stopped_early"):
                    break
            return self._finish()
        except Exception as exc:  # noqa: BLE001 — environment umbrella (report write failure)
            self.report["outcome"] = "environment_interrupt"
            self.report["detail"] = "%s: %s" % (type(exc).__name__, exc)
            try:
                self._write_reports()
            except Exception:  # noqa: BLE001 — never mask the original failure
                pass
            print("[persona-537] ENVIRONMENT: %s: %s" % (type(exc).__name__, exc), flush=True)
            return EXIT_ENV

# ---------------------------------------------------------------------------
# small utilities

def _q(value: str) -> str:
    from urllib.parse import quote
    return quote(str(value), safe="")


def _seed_notes(repo_root: Path, source_id: str) -> list[tuple[float, float, int]]:
    manifest_path = repo_root / SEED_MANIFEST_REL
    if not manifest_path.is_file():
        raise Defect("seed manifest missing: %s" % manifest_path)
    data = json.loads(manifest_path.read_text(encoding="utf-8"))
    for product in data.get("products") or []:
        if product.get("source_id") != source_id:
            continue
        out = []
        for row in product.get("expected_notes") or []:
            out.append((float(row["start_quarter"]), float(row["duration_quarter"]), int(row["pitch"])))
        return out
    return []


def _fit_contour(notes: list[tuple[float, float, int]], contour: list[int]) -> list[int]:
    """Extend/repeat the contour cyclically so every note gets a pitch."""
    if not contour:
        raise Defect("empty pitch contour")
    return [contour[i % len(contour)] for i in range(len(notes))]


def _wav_stats(path: Path) -> dict:
    data = path.read_bytes()
    if len(data) < 44 or data[:4] != b"RIFF" or data[8:12] != b"WAVE":
        raise Defect("not a RIFF/WAVE file: %s" % path)
    pos = 12
    fmt = None
    samples = b""
    while pos + 8 <= len(data):
        chunk_id = data[pos:pos + 4]
        size = struct.unpack("<I", data[pos + 4:pos + 8])[0]
        body = data[pos + 8:pos + 8 + size]
        if chunk_id == b"fmt ":
            fmt = struct.unpack("<HHIIHH", body[:16])
        elif chunk_id == b"data":
            samples = body
        pos += 8 + size + (size & 1)
    if fmt is None or not samples:
        raise Defect("WAV has no fmt/data chunk: %s" % path)
    channels, bits = fmt[1], fmt[5]
    width = bits // 8
    frame = channels * width
    count = len(samples) // frame
    peak = 0.0
    total = 0.0
    if width == 2:
        format_char = "<h"
        scale = 1.0
    elif width == 3:
        format_char = None
        scale = 1.0
    elif width == 4:
        format_char = "<i"
        scale = 1.0
    else:
        raise Defect("unsupported WAV sample width: %d bytes" % width)
    if format_char:
        step = struct.calcsize(format_char)
        for i in range(0, count * channels, 1):
            offset = i * step
            if offset + step > len(samples):
                break
            value = struct.unpack(format_char, samples[offset:offset + step])[0]
            total += float(value) * float(value)
            peak = max(peak, abs(float(value)))
    else:
        for i in range(0, count * channels):
            offset = i * 3
            if offset + 3 > len(samples):
                break
            raw = int.from_bytes(samples[offset:offset + 3], "little", signed=True)
            total += float(raw) * float(raw)
            peak = max(peak, abs(float(raw)))
    rms = (total / max(1, count * channels)) ** 0.5
    return {
        "duration_seconds": count / float(fmt[2] or 44100),
        "peak_abs": peak,
        "rms_abs": rms,
        "non_silent": peak > NON_SILENCE_PEAK and rms > NON_SILENCE_RMS,
    }


def build_arg_parser() -> argparse.ArgumentParser:
    """The device CLI surface (600..620 additive parameters; no behavior up front)."""
    parser = argparse.ArgumentParser(
        description="532/535 lesson stack-window device: zero-LLM journey (default) "
                    "or the --llm-leg real-LLM teaching loop")
    parser.add_argument("--kernel-zmq", default="tcp://127.0.0.1:5555",
                        help="kernel ZMQ REQ face (default journey only; --llm-leg never touches it)")
    parser.add_argument("--agent-http", default="http://127.0.0.1:7878")
    parser.add_argument("--repo-root", required=True)
    parser.add_argument("--artifacts-dir", required=True)
    parser.add_argument("--stop-after", default="")
    parser.add_argument("--stop-before-close", action="store_true")
    # ---- 552 zero-LLM journey document binding ---------------------------
    parser.add_argument("--document", default="",
                        help="lesson document bound after create via POST /agent/lesson/document/load "
                             "(552; asserts bound=true + hash_match=true; empty keeps the pre-552 "
                             "no-bind behavior and records document_binding=skipped)")
    # ---- 620 optional course-audition probe leg --------------------------
    parser.add_argument("--audition-refs", default="",
                        help="620 optional course-audition leg: comma/semicolon separated course "
                             "material refs (whitespace/case tolerant; empty = leg OFF and the "
                             "default 21-step behavior is unchanged)")
    parser.add_argument("--audition-kernel-log", default="",
                        help="kernel log file for the 620 audition leg (VIT309_RTLEVEL=1 tap + "
                             "zero start_render evidence; empty = newest VitHeadlessServer*.log "
                             "under <repo-root>/VitApp/Workspace/Logs)")
    parser.add_argument("--audition-rtlevel-threshold-db", type=float,
                        default=AUDITION_RTLEVEL_THRESHOLD_DB,
                        help="620 audition leg RTLEVEL non-silence threshold in dB "
                             "(default %.1f, 608 probe口径)" % AUDITION_RTLEVEL_THRESHOLD_DB)
    parser.add_argument("--audition-rtlevel-wait-seconds", type=float,
                        default=AUDITION_RTLEVEL_WAIT_SECONDS,
                        help="620 audition leg RTLEVEL wait window per ref in seconds "
                             "(default %.1f)" % AUDITION_RTLEVEL_WAIT_SECONDS)
    # ---- 535 real-LLM teaching-loop leg (--llm-leg) ----------------------
    parser.add_argument("--llm-leg", action="store_true",
                        help="run the 535 real-LLM teaching-loop leg instead of the zero-LLM journey")
    parser.add_argument("--llm-runs", type=int, default=3,
                        help="independent conversations/projects (default 3; card budget <=%d)" % LLM_MAX_RUNS)
    parser.add_argument("--llm-target-steps", default="",
                        help="comma-separated knowledge steps cycled over the runs "
                             "(empty = the course document's first %d knowledge steps)"
                             % LLM_DEFAULT_TARGET_COUNT)
    parser.add_argument("--llm-free-question", action="append", default=None,
                        help="scripted free-chat question before consent (repeatable; default 2 questions)")
    parser.add_argument("--llm-consent-message", default=LLM_DEFAULT_CONSENT,
                        help="explicit student consent message that must trigger lesson.enter_quiz")
    parser.add_argument("--llm-turn-timeout", type=float, default=480.0,
                        help="per /agent/chat turn transport timeout in seconds (default 480; the "
                             "chat transport itself is frozen at 420s, so the client must outwait it)")
    parser.add_argument("--llm-poll-timeout", type=float, default=10.0,
                        help="seconds to wait for the consent turn teach->main + question_presented "
                             "(card success condition ③ is a 10s panel window)")
    parser.add_argument("--llm-document", default=LLM_DEFAULT_DOCUMENT,
                        help="lesson document used by POST /agent/lesson/document/create")
    parser.add_argument("--llm-project-path", default="",
                        help="reuse an existing lesson project instead of document/create")
    parser.add_argument("--llm-project-uuid", default="")
    # ---- 537 persona leg (--persona-leg) ---------------------------------
    parser.add_argument("--persona-leg", action="store_true",
                        help="run the 537 persona leg (4 scripted journeys: speak_all / two_questions / "
                             "clarify / control_direct) instead of the zero-LLM journey")
    parser.add_argument("--persona-turn-timeout", type=float, default=480.0,
                        help="per /agent/chat turn transport timeout in seconds (default 480)")
    parser.add_argument("--persona-document", default=PERSONA_DEFAULT_DOCUMENT,
                        help="lesson document used by POST /agent/lesson/document/create (each journey "
                             "creates its own project)")
    parser.add_argument("--persona-opener-switch", default="off", choices=["on", "off"],
                        help="recorded state of VIT_LESSON_LLM_OPENER the agent was started with "
                             "(ps1 -PersonaOpener sets it; recorded, never judged)")
    parser.add_argument("--persona-llm-switch", default="off", choices=["on", "off"],
                        help="recorded state of VIT_LESSON_PERSONA_LLM the agent was started with "
                             "(ps1 -PersonaLLMQuestion sets it; recorded, never judged)")
    parser.add_argument("--persona-render-path", default="",
                        help="agent_prompt_render.jsonl path the agent wrote under "
                             "VIT_AGENT_PROMPT_RENDER_PATH (evidence read; disclosure recorded, not judged)")
    return parser


def main() -> int:
    parser = build_arg_parser()
    args = parser.parse_args()

    artifacts = Path(args.artifacts_dir).resolve()
    artifacts.mkdir(parents=True, exist_ok=True)
    repo_root = Path(args.repo_root).resolve()
    # 620: the optional course-audition leg belongs to the default zero-LLM
    # journey only; the LLM/persona legs have their own berth and would silently
    # ignore it, so that combination is a usage error (ps1: exit 3 as well).
    audition_refs = parse_audition_refs(args.audition_refs)
    if audition_refs and (args.llm_leg or args.persona_leg):
        print("[e2-620] usage: --audition-refs only applies to the default zero-LLM "
              "journey (not --llm-leg/--persona-leg)", file=sys.stderr, flush=True)
        return 3
    if args.llm_leg:
        targets = [part.strip() for part in str(args.llm_target_steps or "").split(",") if part.strip()]
        leg = LlmLoopJourney(
            agent_http=args.agent_http,
            repo_root=repo_root,
            artifacts=artifacts,
            runs=args.llm_runs,
            target_steps=targets,
            free_questions=args.llm_free_question,
            consent_message=args.llm_consent_message,
            turn_timeout_s=args.llm_turn_timeout,
            poll_timeout_s=args.llm_poll_timeout,
            document_path=args.llm_document,
            project_path_override=args.llm_project_path,
            project_uuid_override=args.llm_project_uuid,
        )
        return leg.run()
    if args.persona_leg:
        leg = PersonaLegJourney(
            agent_http=args.agent_http,
            repo_root=repo_root,
            artifacts=artifacts,
            turn_timeout_s=args.persona_turn_timeout,
            document_path=args.persona_document,
            opener_switch=(str(args.persona_opener_switch).lower() == "on"),
            llm_switch=(str(args.persona_llm_switch).lower() == "on"),
            render_path=args.persona_render_path,
        )
        return leg.run()
    journey = Journey(args.kernel_zmq, args.agent_http, repo_root,
                      artifacts, args.stop_after, args.stop_before_close,
                      document_path=args.document,
                      audition_refs=audition_refs,
                      audition_kernel_log=args.audition_kernel_log,
                      audition_rtlevel_threshold_db=args.audition_rtlevel_threshold_db,
                      audition_rtlevel_wait_seconds=args.audition_rtlevel_wait_seconds)
    return journey.run()


if __name__ == "__main__":
    sys.exit(main())
