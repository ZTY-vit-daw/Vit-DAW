#!/usr/bin/env python3
"""620 LESSON-DEVICE-AUDITION-PROBE-1 zero-stack self-test.

Validates the OPTIONAL course-audition leg added to
scripts/lesson_e2_stackwindow.py (--audition-refs):

  - -AuditionRefs parsing: comma/semicolon separated, whitespace/case
    tolerant, order preserving, case-insensitive de-dup, empty = leg off;
  - the card's play_ref receipt judgment (200 / playing / source_kind /
    daw_track plane / track_id / produces_audio_asset=false / effective
    window > 0 / 613-D soundfont diagnostics: soundfont_loaded + program name
    not `Preset N` + piano-vs-rhythm family match);
  - status_ref / stop_ref judgments;
  - the zero legacy wav-face judgment (no {play,stop,status}_material HTTP
    request; no start_render / legacy audition command in the kernel-log
    appended segment);
  - RTLEVEL evidence parsing (608 probe regex/threshold reuse): only the
    audition track's own non-silent line counts, missing tap fails with a
    reason instead of passing;
  - the leg end-to-end against a fake agent HTTP face + a fake kernel log:
    per-ref artifacts land under <artifacts>/audition-refs/<ref>.json and a
    failing ref raises Defect (device exit != 0);
  - default behavior is additive: no refs -> leg is a no-op, no new report
    key; --llm-leg/--persona-leg + --audition-refs is a usage error (exit 3).

Zero stack: no kernel/agent/HTTP/ZMQ is touched (the leg runs against a
monkeypatched http_json); runtime files stay in a temp directory (AGENTS:
tests never write into the source tree). Run:

    python scripts/tests/test_lesson_e2_stackwindow_audition.py
"""
from __future__ import annotations

import importlib.util
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
REPO_ROOT = SCRIPTS.parent
DRIVER = SCRIPTS / "lesson_e2_stackwindow.py"
PROBE608 = SCRIPTS / "audition_course_wiring_smoke.py"


def load_driver():
    spec = importlib.util.spec_from_file_location(
        "lesson_e2_stackwindow_audition_under_test", DRIVER)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def load_probe608():
    spec = importlib.util.spec_from_file_location(
        "audition_course_wiring_smoke_under_test", PROBE608)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def set_dotted(payload: dict, dotted: str, value) -> None:
    """Nested override helper for negative fixtures ("session.status", ...)."""
    parts = dotted.split(".")
    cursor = payload
    for part in parts[:-1]:
        nxt = cursor.get(part)
        if not isinstance(nxt, dict):
            nxt = {}
            cursor[part] = nxt
        cursor = nxt
    cursor[parts[-1]] = value


def del_dotted(payload: dict, dotted: str) -> None:
    parts = dotted.split(".")
    cursor = payload
    for part in parts[:-1]:
        cursor = cursor.get(part)
        if not isinstance(cursor, dict):
            return
    cursor.pop(parts[-1], None)


def play_payload(ref: str = "pitch-repeat-v2") -> dict:
    """A realistic course-audition play_ref receipt (agent/internal/chat/
    lesson_audition_course.go courseAuditionSessionPayload shape).

    Lead run_20261204_195454 fact: `program_name_sample` is the plugin
    program-LIST FIRST item (always e.g. "Grand Piano"), NOT the currently
    selected preset display name — even for the rhythm ref the real receipt was
    `program_name_sample='Grand Piano'` + `instrument_bank=0/instrument_preset=12`
    before the 2026-12-05 acoustic-drum ruling; after it the rhythm family is
    bank 128 / preset 16 (Power). The selected timbre is disclosed by
    instrument_bank/instrument_preset only.
    """
    rhythm = ref.lower().startswith("rhythm-")
    track_id = "1063" if rhythm else "1055"
    bank = 128 if rhythm else 0
    preset = 16 if rhythm else 2
    return {
        "status": "ok",
        "command": "audition.play_ref",
        "message": "material audition updated",
        "session": {
            "status": "playing",
            "ref": ref,
            "context": "teach",
            "source_kind": "midi",
            "file_path": "assets/midi/%s.mid" % ref,
            "audio_is_playing": True,
            "track_id": track_id,
            "clip_id": "1066",
            "plugin_id": "1070",
            "params_verified": 2,
            "instrument_bank": bank,
            "instrument_preset": preset,
            "soundfont_loaded": True,
            "soundfont_path": "resources/soundfonts/GeneralUser-GS.sf2",
            "program_name_sample": "Grand Piano",
            "soundfont_cache_hit": False,
            "produces_audio_asset": False,
            "commands": ["add_track", "rename_track", "import_midi_to_track",
                         "rack_add_node", "play"],
            "position_seconds": 0.0,
            "audition_preview_plane": {
                "audio_is_playing": True,
                "source_kind": "midi",
                "audition_node_mode": "daw_track",
            },
            "playback_range": {
                "requested_start_seconds": 0.0,
                "requested_duration_seconds": 0.0,
                "effective_start_seconds": 0.0,
                "effective_duration_seconds": 6.136363636363636,
                "clipped": False,
                "file_duration_seconds": 6.136363636363636,
            },
        },
    }


class AuditionRefsParsingTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def test_empty_values_mean_leg_off(self):
        for raw in ("", "   ", ",", " , ; , ", None):
            self.assertEqual(self.mod.parse_audition_refs(raw), [])

    def test_comma_separated_with_whitespace(self):
        self.assertEqual(
            self.mod.parse_audition_refs(" pitch-repeat-v2 ,rhythm-even "),
            ["pitch-repeat-v2", "rhythm-even"])

    def test_semicolon_and_case_are_tolerated(self):
        self.assertEqual(
            self.mod.parse_audition_refs("Pitch-Repeat-V2; RHYTHM-EVEN"),
            ["pitch-repeat-v2", "rhythm-even"])

    def test_order_preserved_and_case_insensitive_dedup(self):
        self.assertEqual(
            self.mod.parse_audition_refs("b,A,a , b"),
            ["b", "a"])

    def test_track_name_matches_production_prefix(self):
        self.assertEqual(self.mod.audition_track_name("pitch-repeat-v2"),
                         "材料试听·pitch-repeat-v2")

    def test_expected_family_prefix_rule(self):
        self.assertEqual(self.mod.audition_expected_family("rhythm-even"), "rhythm")
        self.assertEqual(self.mod.audition_expected_family("Rhythm-Long-Short-V2"), "rhythm")
        self.assertEqual(self.mod.audition_expected_family("pitch-repeat-v2"), "piano")
        # 613-D boundary: the practise-3 reference is NOT a rhythm-* ref.
        self.assertEqual(
            self.mod.audition_expected_family("sanshilipu-first-two-phrases-rhythm"),
            "piano")

    def test_expected_preset_family_rule(self):
        self.assertEqual(self.mod.audition_expected_preset("rhythm-even"), 16)
        self.assertEqual(self.mod.audition_expected_preset("Rhythm-Even"), 16)
        self.assertEqual(self.mod.audition_expected_preset("pitch-repeat-v2"), 2)
        self.assertEqual(
            self.mod.audition_expected_preset("sanshilipu-first-two-phrases-rhythm"), 2)
        self.assertEqual(self.mod.AUDITION_PIANO_PRESET, 2)
        self.assertEqual(self.mod.AUDITION_RHYTHM_PRESET, 16)

    def test_expected_bank_family_rule(self):
        """2026-12-05 user ruling: `rhythm-*` -> GeneralUser GS bank 128 (Power kit)."""
        self.assertEqual(self.mod.audition_expected_bank("rhythm-even"), 128)
        self.assertEqual(self.mod.audition_expected_bank("Rhythm-Long-Short-V2"), 128)
        self.assertEqual(self.mod.audition_expected_bank("pitch-repeat-v2"), 0)
        self.assertEqual(
            self.mod.audition_expected_bank("sanshilipu-first-two-phrases-rhythm"), 0)
        self.assertEqual(self.mod.AUDITION_PIANO_BANK, 0)
        self.assertEqual(self.mod.AUDITION_RHYTHM_BANK, 128)

    def test_context_and_card_constants(self):
        self.assertEqual(self.mod.AUDITION_CONTEXT, "teach")
        self.assertEqual(self.mod.AUDITION_PROBE_CARD,
                         "620-LESSON-DEVICE-AUDITION-PROBE-1")
        self.assertEqual(self.mod.AUDITION_TRACK_PREFIX, "材料试听·")

    def test_rtlevel_threshold_matches_608_probe_default(self):
        self.assertEqual(self.mod.AUDITION_RTLEVEL_THRESHOLD_DB, -60.0)

    def test_legacy_path_list_is_reused_from_608_probe(self):
        probe = load_probe608()
        self.assertEqual(tuple(self.mod.audition_legacy_paths()),
                         tuple(probe.LEGACY_AUDITION_PATHS))


class JudgePlayReceiptTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def judge(self, payload, ref="pitch-repeat-v2", http=200):
        return self.mod.judge_audition_play_receipt(ref, http, payload)

    def test_positive_midi_piano(self):
        out = self.judge(play_payload("pitch-repeat-v2"))
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["problems"], [])
        self.assertEqual(out["track_id"], "1055")
        self.assertEqual(out["instrument"]["program_name_sample"], "Grand Piano")
        self.assertEqual(out["instrument"]["instrument_bank"], 0)
        self.assertEqual(out["instrument"]["instrument_preset"], 2)
        self.assertEqual(out["instrument"]["expected_bank"], 0)
        self.assertEqual(out["instrument"]["expected_preset"], 2)
        self.assertTrue(out["instrument"]["preset_match"])

    def test_positive_midi_rhythm_power_drums(self):
        out = self.judge(play_payload("rhythm-even"), ref="rhythm-even")
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["instrument"]["instrument_bank"], 128)
        self.assertEqual(out["instrument"]["instrument_preset"], 16)
        self.assertEqual(out["instrument"]["expected_bank"], 128)
        self.assertEqual(out["instrument"]["expected_preset"], 16)
        self.assertTrue(out["instrument"]["bank_match"])
        self.assertTrue(out["instrument"]["preset_match"])

    def test_rhythm_power_drums_pass_with_program_list_first_item(self):
        """Lead run_20261204_195454 regression (re-ruled 2026-12-05): the real
        rhythm-even receipt is bank=128 / preset=16 / soundfont_loaded=true AND
        program_name_sample='Grand Piano' (plugin program-LIST first item, not
        the selected preset display name) — it must PASS; the program name is
        not a timbre judge."""
        payload = play_payload("rhythm-even")
        set_dotted(payload, "session.program_name_sample", "Grand Piano")
        set_dotted(payload, "session.instrument_bank", 128)
        set_dotted(payload, "session.instrument_preset", 16)
        out = self.judge(payload, ref="rhythm-even")
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["instrument"]["instrument_bank"], 128)
        self.assertEqual(out["instrument"]["instrument_preset"], 16)
        self.assertFalse(out["instrument"]["factory_preset"])

    def test_http_404_fails(self):
        out = self.judge({"status": "error", "code": "course_audition_source_missing"}, http=404)
        self.assertFalse(out["ok"])
        self.assertIn("http", " ".join(out["problems"]))

    def test_not_playing_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.status", "stopped")
        self.assertFalse(self.judge(payload)["ok"])

    def test_source_kind_out_of_set_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.source_kind", "wav")
        self.assertFalse(self.judge(payload)["ok"])

    def test_preview_plane_mode_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.audition_preview_plane.audition_node_mode", "preview")
        self.assertFalse(self.judge(payload)["ok"])

    def test_missing_track_id_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.track_id", "")
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("track_id", " ".join(out["problems"]))

    def test_produces_audio_asset_true_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.produces_audio_asset", True)
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("produces_audio_asset", " ".join(out["problems"]))

    def test_zero_effective_window_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.playback_range.effective_duration_seconds", 0.0)
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("duration", " ".join(out["problems"]))

    def test_soundfont_not_loaded_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.soundfont_loaded", False)
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("soundfont_loaded", " ".join(out["problems"]))

    def test_factory_preset_program_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.program_name_sample", "Preset 12")
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertRegex(" ".join(out["problems"]), r"Preset N|factory")

    def test_rhythm_ref_requires_rhythm_bank_and_preset(self):
        payload = play_payload("pitch-repeat-v2")  # 0/2 under a rhythm ref
        out = self.judge(payload, ref="rhythm-even")
        self.assertFalse(out["ok"])
        problems = " ".join(out["problems"])
        self.assertIn("instrument_bank", problems)
        self.assertIn("instrument_preset", problems)
        self.assertIn("128", problems)
        self.assertIn("16", problems)

    def test_rhythm_ref_bank_zero_fails(self):
        """Old 613-D 0/12 Marimba receipt must now FAIL the rhythm assertion."""
        payload = play_payload("rhythm-even")
        set_dotted(payload, "session.instrument_bank", 0)
        set_dotted(payload, "session.instrument_preset", 12)
        out = self.judge(payload, ref="rhythm-even")
        self.assertFalse(out["ok"])
        self.assertIn("instrument_bank", " ".join(out["problems"]))
        self.assertFalse(out["instrument"]["bank_match"])

    def test_piano_ref_rejects_rhythm_timbre(self):
        payload = play_payload("rhythm-even")  # 128/16 under a piano ref
        out = self.judge(payload, ref="pitch-repeat-v2")
        self.assertFalse(out["ok"])
        problems = " ".join(out["problems"])
        self.assertIn("instrument_bank", problems)
        self.assertIn("instrument_preset", problems)

    def test_missing_instrument_preset_fails(self):
        payload = play_payload()
        del_dotted(payload, "session.instrument_preset")
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("instrument_preset", " ".join(out["problems"]))

    def test_missing_instrument_bank_fails(self):
        payload = play_payload()
        del_dotted(payload, "session.instrument_bank")
        out = self.judge(payload)
        self.assertFalse(out["ok"])
        self.assertIn("instrument_bank", " ".join(out["problems"]))

    def test_audio_source_has_no_613d_diagnostics(self):
        payload = play_payload()
        set_dotted(payload, "session.source_kind", "audio")
        for key in ("soundfont_loaded",):
            set_dotted(payload, "session." + key, False)
        set_dotted(payload, "session.program_name_sample", "")
        set_dotted(payload, "session.plugin_id", "")
        set_dotted(payload, "session.audition_preview_plane.source_kind", "audio")
        out = self.judge(payload)
        self.assertTrue(out["ok"], out["problems"])
        self.assertFalse(out["instrument"]["applicable"])

    def test_audio_source_with_instrument_fails(self):
        payload = play_payload()
        set_dotted(payload, "session.source_kind", "audio")
        out = self.judge(payload)
        self.assertFalse(out["ok"])


class JudgeStatusStopTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def test_status_ref_receipt_ok(self):
        out = self.mod.judge_audition_status_receipt(
            200, {"status": "ok", "session": {"status": "playing"}})
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["session_status"], "playing")

    def test_status_ref_accepts_played_out_stopped(self):
        out = self.mod.judge_audition_status_receipt(
            200, {"status": "ok", "session": {"status": "stopped"}})
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["session_status"], "stopped")

    def test_status_ref_http_failure(self):
        out = self.mod.judge_audition_status_receipt(
            409, {"status": "error", "code": "session_not_found"})
        self.assertFalse(out["ok"])

    def test_stop_ref_requires_stopped(self):
        ok = self.mod.judge_audition_stop_receipt(
            200, {"status": "ok", "session": {"status": "stopped"}})
        self.assertTrue(ok["ok"], ok["problems"])
        bad = self.mod.judge_audition_stop_receipt(
            200, {"status": "ok", "session": {"status": "playing"}})
        self.assertFalse(bad["ok"])

    def test_stop_ref_http_failure(self):
        out = self.mod.judge_audition_stop_receipt(
            500, {"status": "error"})
        self.assertFalse(out["ok"])


class ZeroWavFaceTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()
        cls.allowed = ["/agent/lesson/audition/play_ref",
                       "/agent/lesson/audition/play_ref",
                       "/agent/lesson/audition/status_ref",
                       "/agent/lesson/audition/stop_ref"]

    def judge(self, paths=None, text=""):
        return self.mod.judge_audition_zero_wav_face(paths or self.allowed, text)

    def test_clean_ledger_and_kernel_log(self):
        text = ('Command received: {"cmd":"add_track"}\n'
                'VIT309_RTLEVEL track=1055 name="材料试听·pitch-repeat-v2" '
                'db_l=-19.22 db_r=-19.30\n'
                'Command received: {"cmd":"play"}\n')
        out = self.judge(text=text)
        self.assertTrue(out["ok"], out["problems"])
        self.assertEqual(out["kernel_start_render"], 0)
        self.assertEqual(out["kernel_play_material"], 0)

    def test_legacy_material_http_path_fails(self):
        paths = list(self.allowed) + ["/agent/lesson/audition/play_material"]
        out = self.judge(paths=paths)
        self.assertFalse(out["ok"])
        self.assertIn("play_material", " ".join(out["problems"]))

    def test_unexpected_http_path_fails(self):
        paths = list(self.allowed) + ["/agent/lesson/versions/prepare"]
        out = self.judge(paths=paths)
        self.assertFalse(out["ok"])
        self.assertTrue(out["unexpected_http_paths"])

    def test_kernel_start_render_fails(self):
        out = self.judge(text='Command received: {"cmd":"start_render"}\n')
        self.assertFalse(out["ok"])
        self.assertEqual(out["kernel_start_render"], 1)
        self.assertIn("start_render", " ".join(out["problems"]))

    def test_kernel_legacy_audition_command_fails(self):
        out = self.judge(text='Command received: {"cmd":"audition.play_material"}\n')
        self.assertFalse(out["ok"])
        self.assertIn("play_material", " ".join(out["problems"]))


class RtlevelParseTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    SAMPLE = (
        'VIT309_RTLEVEL track=1007 name="答题一" db_l=-100.00 db_r=-100.00\n'
        'VIT309_RTLEVEL track=1055 name="材料试听·pitch-repeat-v2" '
        'db_l=-19.22 db_r=-19.30\n'
    )

    def test_matching_track_non_silent_is_verified(self):
        out = self.mod.parse_rtlevel_evidence(
            self.SAMPLE, track_id="1055",
            track_name="材料试听·pitch-repeat-v2")
        self.assertTrue(out["verified"], out)
        self.assertEqual(len(out["audible"]), 1)
        self.assertAlmostEqual(out["audible"][0]["db_l"], -19.22)
        self.assertEqual(out["threshold_db"], -60.0)

    def test_other_track_non_silent_does_not_count(self):
        out = self.mod.parse_rtlevel_evidence(
            self.SAMPLE, track_id="9999", track_name="材料试听·not-there")
        self.assertFalse(out["verified"])
        self.assertEqual(out["audible"], [])
        self.assertIn("VIT309_RTLEVEL", out["hint"])

    def test_silent_track_does_not_count(self):
        text = ('VIT309_RTLEVEL track=1055 name="材料试听·x"\n'
                .replace("\n", " db_l=-100.00 db_r=-100.00\n"))
        out = self.mod.parse_rtlevel_evidence(text, track_id="1055")
        self.assertFalse(out["verified"])

    def test_missing_tap_text_fails_with_reason(self):
        out = self.mod.parse_rtlevel_evidence("", track_id="1055")
        self.assertFalse(out["verified"])
        self.assertIn("VIT309_RTLEVEL=1", out["hint"])

    def test_timeout_wait_fails_with_reason(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / "kernel.log"
            log.write_text("no tap here\n", encoding="utf-8")
            out = self.mod.wait_rtlevel_for_track(
                log, offset=0, track_id="1055",
                track_name="材料试听·pitch-repeat-v2",
                threshold_db=-60.0, wait_seconds=0.3)
            self.assertFalse(out["verified"])
            self.assertIn("VIT309_RTLEVEL", out["hint"])

    def test_wait_finds_line_appended_after_offset(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / "kernel.log"
            log.write_text("older line\n", encoding="utf-8")
            offset = log.stat().st_size
            with log.open("a", encoding="utf-8") as handle:
                handle.write('VIT309_RTLEVEL track=1063 name="材料试听·rhythm-even" '
                             'db_l=-18.8 db_r=-18.8\n')
            out = self.mod.wait_rtlevel_for_track(
                log, offset=offset, track_id="1063",
                track_name="材料试听·rhythm-even",
                threshold_db=-60.0, wait_seconds=2.0)
            self.assertTrue(out["verified"], out)


class CliSurfaceTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def test_parser_has_audition_refs(self):
        parser = self.mod.build_arg_parser()
        args = parser.parse_args([
            "--repo-root", "R", "--artifacts-dir", "A",
            "--audition-refs", " Pitch-Repeat-V2 , rhythm-even ",
            "--audition-kernel-log", "K",
        ])
        self.assertEqual(args.audition_refs, " Pitch-Repeat-V2 , rhythm-even ")
        self.assertEqual(
            self.mod.parse_audition_refs(args.audition_refs),
            ["pitch-repeat-v2", "rhythm-even"])
        self.assertEqual(args.audition_kernel_log, "K")

    def test_parser_defaults_keep_the_leg_off(self):
        parser = self.mod.build_arg_parser()
        args = parser.parse_args(["--repo-root", "R", "--artifacts-dir", "A"])
        self.assertEqual(args.audition_refs, "")
        self.assertEqual(args.audition_kernel_log, "")
        self.assertEqual(args.audition_rtlevel_threshold_db, -60.0)

    def test_llm_leg_with_audition_refs_is_usage_error(self):
        with tempfile.TemporaryDirectory() as tmp:
            proc = subprocess.run(
                [sys.executable, "-I", str(DRIVER),
                 "--repo-root", tmp, "--artifacts-dir", tmp,
                 "--llm-leg", "--audition-refs", "pitch-repeat-v2"],
                capture_output=True, text=True, timeout=120)
        self.assertEqual(proc.returncode, 3, proc.stderr + proc.stdout)
        self.assertIn("audition", (proc.stderr + proc.stdout).lower())


class AuditionLegIntegrationTest(unittest.TestCase):
    """The whole optional leg against a fake agent HTTP face + fake kernel log."""

    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def make_journey(self, refs, kernel_log: Path, wait_s: float = 2.0,
                     silent: bool = False, write_start_render: bool = False,
                     events: list | None = None):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        artifacts = Path(tmp.name)
        journey = self.mod.Journey(
            "tcp://127.0.0.1:5555", "http://127.0.0.1:7878",
            REPO_ROOT, artifacts, audition_refs=refs,
            audition_kernel_log=str(kernel_log),
            audition_rtlevel_wait_seconds=wait_s)
        journey.project_uuid = "proj-620-fixture"
        calls = []

        def fake_http(base, method, path, body=None, timeout_s=60.0):
            calls.append({"path": path, "body": dict(body or {})})
            if events is not None:
                events.append({"play_ref": "play", "status_ref": "status",
                               "stop_ref": "stop"}.get(path.rsplit("/", 1)[-1], path))
            if path.endswith("/audition/play_ref"):
                ref = body["ref"]
                with kernel_log.open("a", encoding="utf-8") as handle:
                    if write_start_render:
                        handle.write('Command received: {"cmd":"start_render"}\n')
                    payload = play_payload(ref)
                    db = "-100.00" if silent else "-19.22"
                    handle.write('VIT309_RTLEVEL track=%s name="%s" db_l=%s db_r=%s\n'
                                 % (payload["session"]["track_id"],
                                    self.mod.audition_track_name(ref), db, db))
                return 200, payload
            if path.endswith("/audition/status_ref"):
                return 200, {"status": "ok", "command": "audition.status_ref",
                             "session": {"status": "playing"}}
            if path.endswith("/audition/stop_ref"):
                return 200, {"status": "ok", "command": "audition.stop_ref",
                             "session": {"status": "stopped"}}
            raise AssertionError("unexpected agent path %r" % path)

        original = self.mod.http_json
        self.mod.http_json = fake_http
        self.addCleanup(setattr, self.mod, "http_json", original)
        return journey, artifacts, calls

    def kernel_log(self) -> Path:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        log = Path(tmp.name) / "VitHeadlessServer_fixture.log"
        log.write_text("Command received: older\n", encoding="utf-8")
        return log

    def test_request_order_is_play_wait_status_stop(self):
        """620 order fix (lead run_20261204_195109): the RTLEVEL wait must run
        while the transport is still playing — status/stop come AFTER it."""
        log = self.kernel_log()
        events: list[str] = []
        journey, _artifacts, _calls = self.make_journey(
            ["pitch-repeat-v2"], log, events=events)
        real_wait = self.mod.wait_rtlevel_for_track

        def spy_wait(*args, **kwargs):
            events.append("wait")
            return real_wait(*args, **kwargs)

        self.mod.wait_rtlevel_for_track = spy_wait
        self.addCleanup(setattr, self.mod, "wait_rtlevel_for_track", real_wait)
        journey._audition_probe_leg()
        self.assertEqual(events, ["play", "wait", "status", "stop"], events)
        self.assertGreater(events.index("wait"), events.index("play"))
        self.assertGreater(events.index("status"), events.index("wait"))
        self.assertGreater(events.index("stop"), events.index("wait"))
        self.assertLess(events.index("stop"), len(events))  # stop stays last

    def test_play_failure_still_sends_status_and_stop(self):
        """Error path: a failed play_ref gets no RTLEVEL wait, but the audition
        is still torn down with status_ref + stop_ref."""
        log = self.kernel_log()
        events: list[str] = []
        journey, _artifacts, calls = self.make_journey(
            ["pitch-repeat-v2"], log, events=events)

        def failing_http(base, method, path, body=None, timeout_s=60.0):
            calls.append({"path": path, "body": dict(body or {})})
            if path.endswith("/audition/play_ref"):
                events.append("play")
                return 404, {"status": "error",
                             "code": "course_audition_source_missing"}
            if path.endswith("/audition/status_ref"):
                events.append("status")
                return 200, {"status": "ok", "session": {"status": "stopped"}}
            if path.endswith("/audition/stop_ref"):
                events.append("stop")
                return 200, {"status": "ok", "session": {"status": "stopped"}}
            raise AssertionError("unexpected agent path %r" % path)

        real_wait = self.mod.wait_rtlevel_for_track

        def spy_wait(*args, **kwargs):
            events.append("wait")
            return real_wait(*args, **kwargs)

        self.mod.http_json = failing_http
        self.mod.wait_rtlevel_for_track = spy_wait
        self.addCleanup(setattr, self.mod, "wait_rtlevel_for_track", real_wait)
        with self.assertRaises(self.mod.Defect):
            journey._audition_probe_leg()
        self.assertNotIn("wait", events, events)
        self.assertIn("status", events, events)
        self.assertIn("stop", events, events)
        self.assertLess(events.index("status"), events.index("stop"))

    def test_leg_runs_all_refs_and_writes_artifacts(self):
        log = self.kernel_log()
        journey, artifacts, calls = self.make_journey(
            ["pitch-repeat-v2", "rhythm-even"], log)
        journey._audition_probe_leg()
        section = journey.report["audition_refs"]
        self.assertEqual([row["ref"] for row in section["refs"]],
                         ["pitch-repeat-v2", "rhythm-even"])
        self.assertTrue(section["zero_wav_face"]["ok"])
        self.assertEqual(len(section["refs"]), 2)
        allowed = set(self.mod.AUDITION_ALLOWED_PATHS)
        self.assertTrue(all(call["path"] in allowed for call in calls), calls)
        # per-ref artifacts + summary land in the run directory
        ref_dir = artifacts / "audition-refs"
        for ref in ("pitch-repeat-v2", "rhythm-even"):
            artifact = json.loads((ref_dir / (ref + ".json")).read_text(encoding="utf-8"))
            self.assertEqual(artifact["ref"], ref)
            self.assertTrue(artifact["rtlevel"]["verified"])
            self.assertTrue(artifact["judgment"]["ok"], artifact["judgment"]["problems"])
            self.assertEqual(artifact["requests"][0]["body"]["context"], "teach")
            self.assertEqual(artifact["requests"][0]["body"]["session_id"],
                             "proj-620-fixture")
        self.assertTrue((ref_dir / "summary.json").is_file())
        names = [row["name"] for row in journey.report["assertions"]]
        self.assertTrue(any("AUDITION_play_ref" in name for name in names), names)
        self.assertTrue(any("AUDITION_rtlevel" in name for name in names), names)
        self.assertTrue(any("AUDITION_zero_wav_face" in name for name in names), names)

    def test_factory_preset_program_raises_defect(self):
        log = self.kernel_log()
        journey, _artifacts, _calls = self.make_journey(["pitch-repeat-v2"], log)

        def fake_http(base, method, path, body=None, timeout_s=60.0):
            payload = play_payload("pitch-repeat-v2")
            set_dotted(payload, "session.program_name_sample", "Preset 2")
            with log.open("a", encoding="utf-8") as handle:
                handle.write('VIT309_RTLEVEL track=1055 name="材料试听·pitch-repeat-v2" '
                             'db_l=-19.2 db_r=-19.2\n')
            return 200, payload

        original = self.mod.http_json
        self.mod.http_json = fake_http
        self.addCleanup(setattr, self.mod, "http_json", original)
        with self.assertRaises(self.mod.Defect) as ctx:
            journey._audition_probe_leg()
        self.assertIn("Preset", str(ctx.exception))

    def test_silent_rtlevel_raises_defect(self):
        log = self.kernel_log()
        journey, _artifacts, _calls = self.make_journey(
            ["pitch-repeat-v2"], log, wait_s=0.3, silent=True)
        with self.assertRaises(self.mod.Defect) as ctx:
            journey._audition_probe_leg()
        self.assertIn("VIT309_RTLEVEL", str(ctx.exception))

    def test_start_render_in_kernel_log_raises_defect(self):
        log = self.kernel_log()
        journey, _artifacts, _calls = self.make_journey(
            ["pitch-repeat-v2"], log, write_start_render=True)
        with self.assertRaises(self.mod.Defect) as ctx:
            journey._audition_probe_leg()
        self.assertIn("start_render", str(ctx.exception))

    def test_missing_kernel_log_raises_defect(self):
        journey, _artifacts, _calls = self.make_journey(
            ["pitch-repeat-v2"], Path(tempfile.gettempdir()) / "no-such-620-kernel.log")
        with self.assertRaises(self.mod.Defect) as ctx:
            journey._audition_probe_leg()
        self.assertIn("kernel log", str(ctx.exception).lower())

    def test_empty_refs_is_a_noop(self):
        log = self.kernel_log()
        journey, artifacts, calls = self.make_journey([], log)
        journey._audition_probe_leg()
        self.assertEqual(calls, [])
        self.assertNotIn("audition_refs", journey.report)
        self.assertFalse((artifacts / "audition-refs").exists())


class DefaultAdditiveTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def test_journey_default_refs_empty(self):
        with tempfile.TemporaryDirectory() as tmp:
            journey = self.mod.Journey(
                "tcp://127.0.0.1:5555", "http://127.0.0.1:7878",
                REPO_ROOT, Path(tmp))
        self.assertEqual(journey.audition_refs, [])
        self.assertNotIn("audition_refs", journey.report)

    def test_parse_audition_refs_is_the_only_source_of_the_leg(self):
        # An empty/whitespace -AuditionRefs value must never enable the leg.
        self.assertEqual(self.mod.parse_audition_refs(" \t , ; "), [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
