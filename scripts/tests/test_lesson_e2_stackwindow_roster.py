#!/usr/bin/env python3
"""609-A LESSON-DEVICE-DOCDRIVE-1 zero-stack self-test.

Validates the state/document-driven course plan of
scripts/lesson_e2_stackwindow.py:

  - the REAL repo lesson document (read-only) resolves to the current 21-step
    roster with the documented kind layout, windows, forms, grids, answer
    tracks and reference keys;
  - an engine-state fixture built FROM the document resolves with
    roster_source=engine_state and matches the document roster;
  - a state/document roster disagreement raises Defect (fail-honest);
  - neither source available raises Defect (no hardcoded fallback);
  - state-only roster with practice steps and no document raises Defect;
  - a document missing practice-step fields raises Defect;
  - next_of walks the roster in order (relative-order assertions);
  - practice1_rhythm_notes(window, grid) reproduces the historical 8-beat
    fixture exactly and respects the declared grid;
  - the LLM-leg default targets are the first three knowledge steps.

Zero stack: no kernel/agent/HTTP/ZMQ is touched. Runtime files stay in a
temp directory (AGENTS: tests never write into the source tree). Run:

    python scripts/tests/test_lesson_e2_stackwindow_roster.py
"""
from __future__ import annotations

import copy
import importlib.util
import tempfile
import unittest
from pathlib import Path

DRIVER = Path(__file__).resolve().parents[1] / "lesson_e2_stackwindow.py"
REPO_ROOT = Path(__file__).resolve().parents[2]
DOCUMENT = REPO_ROOT / "coord" / "lesson-designs" / "music-creation-unit2" / "lesson-document.v0.yaml"


def load_driver():
    spec = importlib.util.spec_from_file_location("lesson_e2_stackwindow_under_test", DRIVER)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


# Historical practice1 rhythm fixture (609-A pre-change device): the generator
# must reproduce it exactly for an 8-beat window on the eighth grid.
HISTORICAL_P1_RHYTHM = [(0.0, 1.0), (1.0, 1.0), (2.0, 2.0), (3.0, 1.0),
                        (4.0, 1.0), (5.0, 2.0)]


class CoursePlanDocumentTest(unittest.TestCase):
    """Resolution against the real (read-only) repo document."""

    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()
        cls.doc = cls.mod.load_lesson_document_yaml(DOCUMENT)
        cls.plan = cls.mod.resolve_course_plan(None, cls.doc, str(DOCUMENT))

    def test_current_course_resolves_to_21_steps(self):
        self.assertEqual(len(self.plan.roster_ids()), 21)
        self.assertEqual(self.plan.roster_source, "document")

    def test_kind_layout(self):
        kinds = self.plan.kinds()
        self.assertEqual(kinds[0], "opening")
        self.assertEqual(kinds.count("knowledge"), 11)
        self.assertEqual(kinds.count("listen_only"), 1)
        self.assertEqual(kinds.count("practice1_form"), 4)
        self.assertEqual(kinds.count("practice2_technique"), 1)
        self.assertEqual(kinds.count("practice3_reference"), 1)
        self.assertEqual(kinds.count("final_versions"), 1)
        self.assertEqual(kinds.count("closing"), 1)
        self.assertEqual(kinds[-1], "closing")
        # listen-only sits right after opening + all knowledge steps
        self.assertEqual(kinds.index("listen_only"), 12)

    def test_first_knowledge_is_roster_successor_of_opening(self):
        opening_id = self.plan.roster_ids()[0]
        self.assertEqual(self.plan.knowledge_ids()[0], self.plan.next_of(opening_id))

    def test_next_of_walks_roster_in_order(self):
        ids = self.plan.roster_ids()
        for current, following in zip(ids, ids[1:]):
            self.assertEqual(self.plan.next_of(current), following)

    def test_practice1_windows_forms_grids_tracks(self):
        rows = self.plan.practice1_rows()
        self.assertEqual([(row[1], row[2]) for row in rows],
                         [(0.0, 8.0), (8.0, 16.0), (16.0, 24.0), (24.0, 32.0)])
        self.assertEqual([row[3] for row in rows],
                         ["free_curve", "flat_line", "gentle_motion", "undulating"])
        tracks = {self.plan.track_of(row[0]) for row in rows}
        self.assertEqual(tracks, {"答题一"})
        self.assertTrue(all(self.plan.grid_of(row[0]) == "eighth" for row in rows))

    def test_practice_tracks_reference_keys_and_window(self):
        technique = self.plan.first_of_kind("practice2_technique")
        reference = self.plan.first_of_kind("practice3_reference")
        self.assertEqual(self.plan.track_of(technique), "答题二")
        self.assertEqual(self.plan.reference_key_of(technique), "exercise2-prototype")
        self.assertEqual(self.plan.track_of(reference), "答题三")
        self.assertEqual(self.plan.reference_key_of(reference),
                         "sanshilipu-first-two-phrases-rhythm")
        self.assertEqual(self.plan.window_of(reference), (0.0, 16.0))

    def test_document_declares_one_click_enabled_knowledge_step(self):
        click_knowledge = [sid for sid in self.plan.click_ids
                           if self.plan.kind_of(sid) == "knowledge"]
        self.assertEqual(len(click_knowledge), 1)

    def test_question_bearing_count(self):
        self.assertEqual(self.plan.question_bearing_count(), 18)

    def test_state_fixture_from_document_matches(self):
        state_steps = [{"step_id": sid, "kind": kind} for sid, kind in self.plan.roster]
        plan2 = self.mod.resolve_course_plan(state_steps, self.doc, str(DOCUMENT))
        self.assertEqual(plan2.roster_source, "engine_state")
        self.assertEqual(plan2.roster_ids(), self.plan.roster_ids())
        self.assertEqual(plan2.practice1_rows(), self.plan.practice1_rows())

    def test_describe_reports_roster_and_source(self):
        described = self.plan.describe()
        self.assertEqual(described["step_count"], 21)
        self.assertEqual(described["question_bearing"], 18)
        self.assertEqual(described["roster_source"], "document")


class CoursePlanFailureTest(unittest.TestCase):
    """Fail-honest branches (609-A 做法 1: no fallback to a hardcoded table)."""

    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def _doc_and_state(self):
        doc = self.mod.load_lesson_document_yaml(DOCUMENT)
        plan = self.mod.resolve_course_plan(None, doc, str(DOCUMENT))
        state = [{"step_id": sid, "kind": kind} for sid, kind in plan.roster]
        return doc, state

    def test_state_document_mismatch_raises(self):
        doc, state = self._doc_and_state()
        poisoned = copy.deepcopy(doc)
        poisoned["course"]["steps"][1]["kind"] = "listen_only"  # a knowledge step
        with self.assertRaises(self.mod.Defect) as ctx:
            self.mod.resolve_course_plan(state, poisoned, "fixture")
        self.assertIn("fail-honest", str(ctx.exception))

    def test_neither_source_raises(self):
        with self.assertRaises(self.mod.Defect) as ctx:
            self.mod.resolve_course_plan(None, None)
        self.assertIn("course structure unavailable", str(ctx.exception))
        with self.assertRaises(self.mod.Defect):
            self.mod.resolve_course_plan([], None)

    def test_state_only_with_practice_steps_raises(self):
        _doc, state = self._doc_and_state()
        with self.assertRaises(self.mod.Defect) as ctx:
            self.mod.resolve_course_plan(state, None)
        self.assertIn("practice steps", str(ctx.exception))

    def test_document_without_practice_fields_raises(self):
        doc, state = self._doc_and_state()
        stripped = copy.deepcopy(doc)
        for step in stripped["course"]["steps"]:
            step.pop("window", None)
            step.pop("form", None)
            step.pop("answer_track", None)
            step.pop("reference_key", None)
        with self.assertRaises(self.mod.Defect) as ctx:
            self.mod.resolve_course_plan(state, stripped, "fixture")
        self.assertIn("lacks practice-step fields", str(ctx.exception))

    def test_duplicate_step_ids_raise(self):
        fixture = {"course": {"steps": [
            {"id": "fixture-open", "kind": "opening"},
            {"id": "fixture-open", "kind": "closing"},
        ]}}
        with self.assertRaises(self.mod.Defect):
            self.mod.resolve_course_plan(None, fixture, "fixture")

    def test_minimal_document_without_practice_steps_resolves(self):
        fixture = {"course": {"steps": [
            {"id": "fixture-open", "kind": "opening"},
            {"id": "fixture-quiz", "kind": "knowledge"},
            {"id": "fixture-end", "kind": "closing"},
        ]}}
        plan = self.mod.resolve_course_plan(None, fixture, "fixture")
        self.assertEqual(plan.roster_ids(), ["fixture-open", "fixture-quiz", "fixture-end"])

    def test_yaml_roundtrip_via_temp_document(self):
        """A minimal document file on disk parses into the same plan."""
        fixture_text = (
            "schema_version: vit.lesson_document.v0\n"
            "course:\n"
            "  steps:\n"
            "    - id: fixture-open\n"
            "      kind: opening\n"
            "    - id: fixture-quiz\n"
            "      kind: knowledge\n"
            "    - id: fixture-end\n"
            "      kind: closing\n"
        )
        with tempfile.TemporaryDirectory() as tmp:
            doc_path = Path(tmp) / "fixture-document.yaml"
            doc_path.write_text(fixture_text, encoding="utf-8")
            doc = self.mod.load_lesson_document_yaml(doc_path)
            plan = self.mod.resolve_course_plan(None, doc, str(doc_path))
            self.assertEqual(plan.kinds(), ["opening", "knowledge", "closing"])


class AnswerGeneratorTest(unittest.TestCase):
    """practice1 rhythm generation from the disclosed window + grid."""

    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()

    def test_reproduces_historical_8beat_fixture(self):
        notes = self.mod.practice1_rhythm_notes(0.0, 8.0, "eighth")
        self.assertEqual(notes, [(start, dur, 60) for start, dur in HISTORICAL_P1_RHYTHM])

    def test_window_relative_starts(self):
        # starts are window-relative (the caller offsets by window_start on
        # write), so a shifted window yields the identical shape
        notes = self.mod.practice1_rhythm_notes(16.0, 24.0, "eighth")
        self.assertEqual([(start, dur) for start, dur, _ in notes],
                         [(start, dur) for start, dur in HISTORICAL_P1_RHYTHM])

    def test_grid_offsets_are_multiples_of_the_unit(self):
        for grid, unit in (("eighth", 0.5), ("sixteenth", 0.25), ("", 0.25)):
            for start, dur, _pitch in self.mod.practice1_rhythm_notes(0.0, 8.0, grid):
                self.assertAlmostEqual(start % unit, 0.0, places=6, msg=grid)
                self.assertAlmostEqual(dur % unit, 0.0, places=6, msg=grid)

    def test_all_pitches_are_neutral_c4(self):
        for _start, _dur, pitch in self.mod.practice1_rhythm_notes(0.0, 8.0, "eighth"):
            self.assertEqual(pitch, 60)

    def test_invalid_window_raises(self):
        with self.assertRaises(self.mod.Defect):
            self.mod.practice1_rhythm_notes(8.0, 8.0, "eighth")


class LlmDefaultTargetsTest(unittest.TestCase):
    """--llm-target-steps default = first three knowledge steps (语义不变)."""

    @classmethod
    def setUpClass(cls):
        cls.mod = load_driver()
        cls.doc = cls.mod.load_lesson_document_yaml(DOCUMENT)
        cls.plan = cls.mod.resolve_course_plan(None, cls.doc, str(DOCUMENT))

    def test_default_count_constant(self):
        self.assertEqual(self.mod.LLM_DEFAULT_TARGET_COUNT, 3)

    def test_default_targets_are_first_three_knowledge_steps(self):
        knowledge = self.plan.knowledge_ids()
        self.assertEqual(len(knowledge[:self.mod.LLM_DEFAULT_TARGET_COUNT]), 3)
        for sid in knowledge[:self.mod.LLM_DEFAULT_TARGET_COUNT]:
            self.assertEqual(self.plan.kind_of(sid), "knowledge")


if __name__ == "__main__":
    unittest.main(verbosity=2)
