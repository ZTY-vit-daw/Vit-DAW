package compositionplans

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testProjectUUID = "proj-uuid-494"
	testDraftID     = "draft_a1b2c3d4e5f60718"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	agentRoot := filepath.Join(t.TempDir(), ".vit_agent", testProjectUUID)
	return New(RootForAgentStore(agentRoot), testProjectUUID)
}

func hashHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// validSpec mirrors the contract §2.3 example shape: 3 rules + 3 hooks +
// sketch_ref, all bindings symmetric.
func validSpec() SaveSpec {
	return SaveSpec{
		BriefSeed: "为展演线写一首 8–16 小节的短曲，2–3 轨，民谣气质，用户可盲听。",
		Goal: Axis{
			Decision:  "8 小节主题 + 一次变化重复，共 16 小节；主旋律 + 和声伴奏两轨；成功标准=盲听者能哼出主题。",
			Rationale: "展演场景需要 1 分钟内可感的完整陈述；两轨把风险压在可核对面上。",
		},
		Palette: PaletteAxis{
			Decision:     "五声音阶骨架（C 宫），动机 = 级进三音组 + 长音收束；伴奏用分解和弦。",
			Rationale:    "五声骨架降低声部进行的出错面；动机够短，才能验证变换族 hooks。",
			MaterialRefs: []MaterialRef{{DraftAssetID: testDraftID, Note: "主题草稿 sketch_v1"}},
		},
		FormHypothesis: Axis{
			Decision:  "A(1–8) A'(9–16)：A' 是 A 的移调重复（+0 或 +7 待定），第 8 小节留半终止。",
			Rationale: "先押最可核对的曲式假设——重复/移调重复是今天就能核对的结构。",
		},
		Rules: []Rule{
			{RuleID: "rule_1", Text: "主旋律全程限制在 C4–A5。", Rationale: "可演奏性与音色安全区。", Check: RuleCheckHook, HookIDs: []string{"hook_1"}},
			{RuleID: "rule_2", Text: "第 9–16 小节保持第 1–8 小节的节奏轮廓。", Rationale: "A' 重复假设的节奏腿。", Check: RuleCheckHook, HookIDs: []string{"hook_2"}},
			{RuleID: "rule_3", Text: "终止感靠最后两小节的落音时值，不加轨。", Rationale: "展演规模不加尾奏轨。", Check: RuleCheckManualEar},
		},
		OpenQuestions: []OpenQuestion{
			{QuestionID: "q_1", Text: "A' 是原调重复还是 +7 移调？听完 sketch 再定。"},
			{QuestionID: "q_2", Text: "伴奏轨用钢琴还是拨弦音色？（听后定）"},
		},
		Assumptions: []Assumption{{Text: "默认单速度；若需变速，bar 类 hooks 全部降级 unverifiable。"}},
		FirstMove:   FirstMove{Text: "先写 8 小节主旋律草稿，落 sketch 后跑 hook_1–2 自检。", SketchRef: testDraftID},
		Hooks: []Hook{
			{
				HookID: "hook_1", Kind: HookKindPropertyWindow, Claim: "主题音域 C4–A5",
				Target:    HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID, RangeBeats: &[2]float64{0, 32}},
				Property:  "pitch_range",
				Params:    map[string]any{"min_pitch": 60.0, "max_pitch": 81.0},
				BindsRule: "rule_1",
			},
			{
				HookID: "hook_2", Kind: HookKindIntervalCompare, Claim: "第 9–16 小节与第 1–8 小节节奏轮廓逐位一致",
				Target:    HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID, RangeBeats: &[2]float64{32, 64}},
				Reference: &HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID, RangeBeats: &[2]float64{0, 32}},
				Judge:     "rhythm_match",
				BindsRule: "rule_2",
			},
			{
				HookID: "hook_3", Kind: HookKindStructureShape, Claim: "成曲=两轨、主题 clip 覆盖 16 小节（64 拍）",
				Target: HookTarget{Scope: ScopeTrack, TrackRef: "旋律"},
				Params: map[string]any{"expect_tracks": 2.0, "expect_length_beats": 64.0},
			},
		},
		SketchRefs: []SketchRef{{
			DraftAssetID: testDraftID,
			Note:         "8 小节主题",
			Promoted:     []PromotedClip{{TrackRef: "旋律", StartBeats: 0, RecordedAtRevision: 1}},
		}},
		AppendDecisions: []DecisionEntry{{
			Kind:    DecisionPlanEdit,
			Summary: "初版计划落稿",
			Why:     "先建立可核对的假设面。",
		}},
	}
}

func saveValidPlan(t *testing.T, store *Store) SaveOutcome {
	t.Helper()
	outcome, err := store.Save(validSpec())
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	return outcome
}

func planPath(store *Store) string {
	return filepath.Join(store.Root, PlanFileName)
}

func revisionPath(store *Store, revision int) string {
	return filepath.Join(store.Root, RevisionsDirName, fmt.Sprintf("rev_%d.json", revision))
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return data
}

// rewriteTopLevelKey re-serializes plan.json with one top-level key replaced
// (test-side tampering helper for R4/R8-style future-version simulation).
func rewriteTopLevelKey(t *testing.T, data []byte, key string, value any) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parsing plan.json: %v", err)
	}
	doc[key] = value
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("re-serializing plan.json: %v", err)
	}
	return out
}

// R1: creating a plan writes plan.json and the immutable revision snapshot
// with a legal plan id and a revisions_index sha256 equal to the measured
// snapshot bytes (contract §8 R1).
func TestSaveCreatesPlanAndSnapshotR1(t *testing.T) {
	store := newTestStore(t)
	outcome := saveValidPlan(t, store)

	if !outcome.Revised {
		t.Fatalf("first save must write revision 1")
	}
	plan := outcome.Plan
	if !planIDPattern.MatchString(plan.PlanID) {
		t.Fatalf("plan id %q does not match the stable id format", plan.PlanID)
	}
	if plan.Revision != 1 || plan.ProjectUUID != testProjectUUID {
		t.Fatalf("identity fields wrong: revision=%d uuid=%q", plan.Revision, plan.ProjectUUID)
	}
	if plan.Limitations.BarAddressing != BarAddressingLimitation {
		t.Fatalf("store must author the fixed bar-addressing disclosure, got %q", plan.Limitations.BarAddressing)
	}
	if len(plan.Rules) != 3 || len(plan.Hooks) != 3 || len(plan.SketchRefs) != 1 {
		t.Fatalf("content counts wrong: rules=%d hooks=%d sketch_refs=%d", len(plan.Rules), len(plan.Hooks), len(plan.SketchRefs))
	}
	if plan.FirstMove.SketchRef != testDraftID || plan.SketchRefs[0].DraftAssetID != testDraftID {
		t.Fatalf("sketch links lost: %+v / %+v", plan.FirstMove, plan.SketchRefs[0])
	}
	if len(plan.Decisions) != 1 || plan.Decisions[0].Revision != 1 || plan.Decisions[0].At.IsZero() {
		t.Fatalf("appended decision not completed: %+v", plan.Decisions)
	}

	snapshotData := readBytes(t, revisionPath(store, 1))
	if len(plan.RevisionsIndex) != 1 {
		t.Fatalf("revisions_index must carry exactly the revision 1 row: %+v", plan.RevisionsIndex)
	}
	entry := plan.RevisionsIndex[0]
	if entry.File != "revisions/rev_1.json" {
		t.Fatalf("index file %q deviates from canonical layout", entry.File)
	}
	if entry.SHA256 != hashHex(snapshotData) {
		t.Fatalf("revisions_index sha256 %q != measured %q", entry.SHA256, hashHex(snapshotData))
	}

	var snapshotDoc, planDoc map[string]any
	if err := json.Unmarshal(snapshotData, &snapshotDoc); err != nil {
		t.Fatalf("snapshot is not valid JSON: %v", err)
	}
	if err := json.Unmarshal(readBytes(t, planPath(store)), &planDoc); err != nil {
		t.Fatalf("plan.json is not valid JSON: %v", err)
	}
	if _, has := snapshotDoc["revisions_index"]; has {
		t.Fatalf("snapshot must omit revisions_index (self-hash impossibility)")
	}
	if _, has := planDoc["revisions_index"]; !has {
		t.Fatalf("plan.json must carry revisions_index")
	}
	if snapshotDoc["plan_id"] != planDoc["plan_id"] || snapshotDoc["revision"] != planDoc["revision"] {
		t.Fatalf("snapshot identity diverges from plan.json")
	}
}

// R2: reopen roundtrips faithfully; a plan-less project gets the honest
// empty default and no file is created (contract §8 R2).
func TestReopenRoundTripAndEmptyDefaultR2(t *testing.T) {
	store := newTestStore(t)
	saved := saveValidPlan(t, store)

	reopened, err := store.Load()
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if !reopened.Present() || reopened.PlanID != saved.Plan.PlanID || reopened.Revision != 1 {
		t.Fatalf("roundtrip identity lost: %+v", reopened)
	}
	savedBytes, err := json.Marshal(normalizeContent(contentOf(saved.Plan)))
	if err != nil {
		t.Fatalf("marshal saved content: %v", err)
	}
	reopenedBytes, err := json.Marshal(normalizeContent(contentOf(reopened)))
	if err != nil {
		t.Fatalf("marshal reopened content: %v", err)
	}
	if !bytes.Equal(savedBytes, reopenedBytes) {
		t.Fatalf("content projection changed across reopen")
	}
	if len(reopened.Decisions) != 1 || reopened.Decisions[0].Kind != DecisionPlanEdit {
		t.Fatalf("decision log lost across reopen: %+v", reopened.Decisions)
	}

	emptyRoot := filepath.Join(t.TempDir(), ".vit_agent", "proj-uuid-empty")
	emptyStore := New(RootForAgentStore(emptyRoot), "proj-uuid-empty")
	plan, err := emptyStore.Load()
	if err != nil {
		t.Fatalf("loading a plan-less project: %v", err)
	}
	if plan.Present() {
		t.Fatalf("missing plan.json must load as the empty default")
	}
	if _, err := os.Stat(RootForAgentStore(emptyRoot)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("load must not create the store directory, stat err=%v", err)
	}
	report, err := emptyStore.Verify()
	if err != nil {
		t.Fatalf("verifying a plan-less project: %v", err)
	}
	if len(report.Revisions) != 0 || len(report.PlanDivergences) != 0 || report.Usage.PlanBytes != 0 {
		t.Fatalf("empty project verify must be clean: %+v", report)
	}
	if _, err := os.Stat(RootForAgentStore(emptyRoot)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("verify must not create the store directory, stat err=%v", err)
	}
}

// R3: substantive edits bump the revision and write the snapshot first; a
// substantive hook change without a revision note is rejected before any
// byte is written (contract §3.4/§7.1, supervisor ruling on card 494 R2);
// timestamp/decision-only saves never bump; the hook upper bound is
// rejected without touching the store (contract §8 R3).
func TestRevisionBumpSnapshotImmutableAndBoundsR3(t *testing.T) {
	t.Run("substantive edit bumps and snapshots", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		rev1Before := readBytes(t, revisionPath(store, 1))

		spec := validSpec()
		spec.AppendDecisions = nil // edits carry only new decisions
		spec.Rules[0].Text = "主旋律全程限制在 C4–A5，例外必须记入 decisions。"
		spec.Hooks = append(spec.Hooks, Hook{
			HookID: "hook_4", Kind: HookKindPropertyWindow, Claim: "伴奏密度每小节 ≤8 音",
			Target:   HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID},
			Property: "notes_per_bar",
			Params:   map[string]any{"max": 8.0},
		})
		spec.RevisionNote = "加 hook_4 与例外条款"
		outcome, err := store.Save(spec)
		if err != nil {
			t.Fatalf("revised save: %v", err)
		}
		if !outcome.Revised || outcome.Plan.Revision != 2 {
			t.Fatalf("substantive edit must bump to revision 2: revised=%v revision=%d", outcome.Revised, outcome.Plan.Revision)
		}
		if !outcome.HooksChanged {
			t.Fatalf("hook change must be mirrored in the outcome: %+v", outcome)
		}
		if !bytes.Equal(rev1Before, readBytes(t, revisionPath(store, 1))) {
			t.Fatalf("rev_1 snapshot bytes changed across a revision 2 save")
		}
		if len(outcome.Plan.RevisionsIndex) != 2 || outcome.Plan.RevisionsIndex[1].Revision != 2 {
			t.Fatalf("revisions_index not appended: %+v", outcome.Plan.RevisionsIndex)
		}
		if outcome.Plan.RevisionsIndex[1].SHA256 != hashHex(readBytes(t, revisionPath(store, 2))) {
			t.Fatalf("revision 2 index sha256 does not match measured bytes")
		}
		last := outcome.Plan.Decisions[len(outcome.Plan.Decisions)-1]
		if last.Kind != DecisionPlanEdit || last.Summary != spec.RevisionNote || last.Revision != 2 {
			t.Fatalf("revision note must land as a plan_edit decision: %+v", last)
		}
		reopened, err := store.Load()
		if err != nil || reopened.Revision != 2 || len(reopened.Decisions) != 2 {
			t.Fatalf("reopen after revision: err=%v revision=%d decisions=%d", err, reopened.Revision, len(reopened.Decisions))
		}
	})

	t.Run("hooks changed without revision note is rejected", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		planBefore := readBytes(t, planPath(store))
		rev1Before := readBytes(t, revisionPath(store, 1))
		spec := validSpec()
		spec.AppendDecisions = nil
		spec.Hooks = append(spec.Hooks, Hook{
			HookID: "hook_4", Kind: HookKindPropertyWindow, Claim: "伴奏密度每小节 ≤8 音",
			Target:   HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID},
			Property: "notes_per_bar",
			Params:   map[string]any{"max": 8.0},
		})
		if _, err := store.Save(spec); !errors.Is(err, ErrRevisionNoteRequired) {
			t.Fatalf("hook change without revision note must be rejected with ErrRevisionNoteRequired, got %v", err)
		}
		if !bytes.Equal(planBefore, readBytes(t, planPath(store))) {
			t.Fatalf("rejected save must not touch plan.json")
		}
		if !bytes.Equal(rev1Before, readBytes(t, revisionPath(store, 1))) {
			t.Fatalf("rejected save must not touch the snapshots")
		}
		reopened, err := store.Load()
		if err != nil || reopened.Revision != 1 || len(reopened.Hooks) != 3 || len(reopened.Decisions) != 1 {
			t.Fatalf("rejected save must leave the plan untouched: err=%v revision=%d", err, reopened.Revision)
		}
	})

	t.Run("decision-only append does not bump", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		spec := validSpec()
		spec.AppendDecisions = []DecisionEntry{{Kind: DecisionAuditionFeedback, Summary: "用户：第二句太满。"}}
		outcome, err := store.Save(spec)
		if err != nil {
			t.Fatalf("decision-only save: %v", err)
		}
		if outcome.Revised || outcome.Plan.Revision != 1 {
			t.Fatalf("decision-only append must not bump the revision")
		}
		if len(outcome.Plan.Decisions) != 2 {
			t.Fatalf("decision append lost: %d entries", len(outcome.Plan.Decisions))
		}
		last := outcome.Plan.Decisions[1]
		if last.Kind != DecisionAuditionFeedback || last.Revision != 1 || last.At.IsZero() {
			t.Fatalf("appended decision not completed: %+v", last)
		}
		if _, err := os.Stat(revisionPath(store, 2)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("decision-only append must not write a snapshot: %v", err)
		}
	})

	t.Run("decision with foreign revision is rejected", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		spec := validSpec()
		spec.AppendDecisions = []DecisionEntry{{Kind: DecisionPlanEdit, Summary: "x", Revision: 5}}
		if _, err := store.Save(spec); !errors.Is(err, ErrInvalidSpec) {
			t.Fatalf("foreign decision revision must be rejected, got %v", err)
		}
	})

	t.Run("hooks above the bound are rejected", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		spec := validSpec()
		for i := 4; i <= 6; i++ {
			spec.Hooks = append(spec.Hooks, Hook{
				HookID: fmt.Sprintf("hook_%d", i), Kind: HookKindStructureShape, Claim: "占位断言",
				Target: HookTarget{Scope: ScopeTrack, TrackRef: "旋律"},
			})
		}
		if _, err := store.Save(spec); !errors.Is(err, ErrInvalidSpec) {
			t.Fatalf("six hooks must be rejected, got %v", err)
		}
		reopened, err := store.Load()
		if err != nil || reopened.Revision != 1 || len(reopened.Hooks) != 3 {
			t.Fatalf("rejected save must leave the store untouched: err=%v", err)
		}
	})

	t.Run("timestamp-only save does not bump", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		spec := validSpec()
		spec.AppendDecisions = nil
		outcome, err := store.Save(spec)
		if err != nil {
			t.Fatalf("identical re-save: %v", err)
		}
		if outcome.Revised || outcome.Plan.Revision != 1 || outcome.HooksChanged {
			t.Fatalf("identical content must not bump: %+v", outcome)
		}
		entries, err := os.ReadDir(filepath.Join(store.Root, RevisionsDirName))
		if err != nil {
			t.Fatalf("reading revisions dir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "rev_1.json" {
			t.Fatalf("identical re-save must not add snapshots, dir: %v", entries)
		}
		reopened, err := store.Load()
		if err != nil || reopened.Revision != 1 || len(reopened.RevisionsIndex) != 1 {
			t.Fatalf("index must stay at one row: err=%v", err)
		}
	})
}

// R4: unknown schema_version fails closed on read and write and the
// original file bytes stay untouched (contract §8 R4).
func TestUnknownSchemaVersionFailClosedR4(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	tampered := rewriteTopLevelKey(t, readBytes(t, planPath(store)), "schema_version", "vit_composition_plan.v9")
	if err := os.WriteFile(planPath(store), tampered, 0o600); err != nil {
		t.Fatalf("writing tampered plan.json: %v", err)
	}

	if _, err := store.Load(); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("read must refuse unknown schema, got %v", err)
	}
	if _, err := store.Verify(); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("verify must refuse unknown schema, got %v", err)
	}
	if _, err := store.Save(validSpec()); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("write must refuse unknown schema, got %v", err)
	}
	if _, err := store.LoadSnapshot(1); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("snapshot load must refuse unknown plan schema, got %v", err)
	}
	if after := readBytes(t, planPath(store)); !bytes.Equal(tampered, after) {
		t.Fatalf("failed read/write attempts modified plan.json")
	}
}

// R5: corrupted JSON fails honestly; missing and tampered snapshots are
// disclosed via the tri-state; nothing is silently rebuilt (contract §8 R5).
func TestCorruptionAndMissingSnapshotR5(t *testing.T) {
	t.Run("corrupted plan.json fails loudly", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		if err := os.WriteFile(planPath(store), []byte("}{ not json"), 0o600); err != nil {
			t.Fatalf("writing corrupt plan.json: %v", err)
		}
		if _, err := store.Load(); !errors.Is(err, ErrCorruptPlan) {
			t.Fatalf("corrupt JSON must fail with ErrCorruptPlan, got %v", err)
		}
		if _, err := store.Save(validSpec()); err == nil {
			t.Fatalf("save must refuse to silently rebuild a corrupt plan")
		}
	})

	t.Run("missing snapshot disclosed as missing", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		planBefore := readBytes(t, planPath(store))
		if err := os.Remove(revisionPath(store, 1)); err != nil {
			t.Fatalf("removing snapshot: %v", err)
		}
		report, err := store.Verify()
		if err != nil {
			t.Fatalf("verify with missing snapshot: %v", err)
		}
		if len(report.Revisions) != 1 || report.Revisions[0].State != StateMissing {
			t.Fatalf("missing snapshot must be disclosed as missing: %+v", report.Revisions)
		}
		if len(report.Revisions[0].Divergences) == 0 {
			t.Fatalf("missing snapshot must carry a divergence disclosure")
		}
		if len(report.Plan.RevisionsIndex) != 1 {
			t.Fatalf("index row must be retained, not deleted: %+v", report.Plan.RevisionsIndex)
		}
		if !bytes.Equal(planBefore, readBytes(t, planPath(store))) {
			t.Fatalf("verify must not rewrite plan.json (no silent rebuild)")
		}
		if _, err := os.Stat(revisionPath(store, 1)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("verify must not recreate the snapshot: %v", err)
		}
	})

	t.Run("tampered snapshot disclosed as integrity_mismatch", func(t *testing.T) {
		store := newTestStore(t)
		saveValidPlan(t, store)
		if err := os.WriteFile(revisionPath(store, 1), []byte("{\"schema_version\":\"vit_composition_plan.v0\"}"), 0o600); err != nil {
			t.Fatalf("tampering snapshot: %v", err)
		}
		report, err := store.Verify()
		if err != nil {
			t.Fatalf("verify with tampered snapshot: %v", err)
		}
		if len(report.Revisions) != 1 || report.Revisions[0].State != StateMismatch {
			t.Fatalf("tampered snapshot must be disclosed as integrity_mismatch: %+v", report.Revisions)
		}
	})
}

// R7: moving the whole store directory keeps every relative reference
// intact and all snapshots present (contract §8 R7).
func TestRelocationKeepsReferencesR7(t *testing.T) {
	base := t.TempDir()
	agentRoot := filepath.Join(base, ".vit_agent", testProjectUUID)
	store := New(RootForAgentStore(agentRoot), testProjectUUID)
	saved := saveValidPlan(t, store)
	spec := validSpec()
	spec.AppendDecisions = nil
	spec.Goal.Decision = "改为 24 小节：主题 16 + 再现 8。"
	spec.RevisionNote = "第二版"
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("second save: %v", err)
	}

	movedBase := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(base, movedBase); err != nil {
		t.Fatalf("relocating store: %v", err)
	}
	movedStore := New(RootForAgentStore(filepath.Join(movedBase, ".vit_agent", testProjectUUID)), testProjectUUID)
	reopened, err := movedStore.Load()
	if err != nil {
		t.Fatalf("reopen after relocation: %v", err)
	}
	if reopened.PlanID != saved.Plan.PlanID || reopened.Revision != 2 {
		t.Fatalf("identity lost across relocation: %+v", reopened)
	}
	report, err := movedStore.Verify()
	if err != nil {
		t.Fatalf("verify after relocation: %v", err)
	}
	if len(report.Revisions) != 2 {
		t.Fatalf("revisions_index rows lost: %d", len(report.Revisions))
	}
	for _, item := range report.Revisions {
		if item.State != StatePresent {
			t.Fatalf("snapshot %d state %q after relocation (want present): %v", item.Revision, item.State, item.Divergences)
		}
	}
	if len(report.PlanDivergences) != 0 {
		t.Fatalf("relocation must leave no divergences: %v", report.PlanDivergences)
	}
}

// Fork-carry prerequisites (contract P3): every file under
// composition_plans is .json and carries the top-level project_uuid key.
func TestAllStoreFilesAreJSONWithProjectUUID(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	spec := validSpec()
	spec.AppendDecisions = nil
	spec.Goal.Decision = "改为 24 小节：主题 16 + 再现 8。"
	spec.RevisionNote = "第二版"
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("second save: %v", err)
	}
	err := filepath.WalkDir(store.Root, func(path string, item fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if item.IsDir() {
			return nil
		}
		if !strings.HasSuffix(item.Name(), ".json") {
			t.Errorf("non-json file in plan store: %s", path)
			return nil
		}
		var doc map[string]any
		if err := json.Unmarshal(readBytes(t, path), &doc); err != nil {
			t.Errorf("file %s is not valid JSON: %v", path, err)
			return nil
		}
		if uuid, _ := doc["project_uuid"].(string); uuid != testProjectUUID {
			t.Errorf("file %s carries project_uuid %v, want %q", path, doc["project_uuid"], testProjectUUID)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking plan store: %v", err)
	}
}

// Identity self-check: a project_uuid mismatch with the active store
// identity fails closed on read and write (card 494, contract §2.2).
func TestProjectIdentityMismatchFailClosed(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	other := New(store.Root, "proj-uuid-other")
	if _, err := other.Load(); !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("read must refuse a foreign identity, got %v", err)
	}
	if _, err := other.Verify(); !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("verify must refuse a foreign identity, got %v", err)
	}
	if _, err := other.Save(validSpec()); !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("write must refuse a foreign identity, got %v", err)
	}
	if _, err := store.Load(); err != nil {
		t.Fatalf("failed foreign attempts must not damage the store: %v", err)
	}
}

// Unknown decision kinds are rejected on write (card 494 item 4) without
// creating anything.
func TestSaveRejectsUnknownDecisionKind(t *testing.T) {
	store := newTestStore(t)
	spec := validSpec()
	spec.AppendDecisions = append(spec.AppendDecisions, DecisionEntry{Kind: "future_kind", Summary: "未来条目"})
	if _, err := store.Save(spec); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("unknown decision kind must be rejected on write, got %v", err)
	}
	if _, err := os.Stat(store.Root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rejected save must not create the store tree: %v", err)
	}
}

// Storage half of R8: a future-version hook kind is preserved, disclosed
// and flagged; saves through this version keep the flag and refuse nothing
// (execution refusal belongs to the check leg).
func TestUnknownHookKindPreservedAndDisclosed(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	futureHook := map[string]any{
		"hook_id": "hook_9", "kind": "melody_shape", "claim": "未来版本的断言",
		"target": map[string]any{"scope": "draft", "draft_asset_id": testDraftID},
	}
	tampered := rewriteTopLevelKey(t, readBytes(t, planPath(store)), "hooks", append(hooksOf(t, readBytes(t, planPath(store))), futureHook))
	if err := os.WriteFile(planPath(store), tampered, 0o600); err != nil {
		t.Fatalf("writing future-version plan.json: %v", err)
	}

	plan, err := store.Load()
	if err != nil {
		t.Fatalf("future-version content must not reject the read: %v", err)
	}
	if !plan.UnknownFields {
		t.Fatalf("unknown hook kind must flag unknown_fields")
	}
	found := false
	for _, hook := range plan.Hooks {
		if hook.HookID == "hook_9" {
			found = true
			if !HookCheckBlocked(hook) {
				t.Fatalf("unknown-kind hook must be refused upstream")
			}
		}
	}
	if !found {
		t.Fatalf("future-version hook lost on read")
	}
	report, err := store.Verify()
	if err != nil {
		t.Fatalf("verify with future-version hook: %v", err)
	}
	mentioned := false
	for _, divergence := range report.PlanDivergences {
		if strings.Contains(divergence, "hooks[3].kind") {
			mentioned = true
		}
	}
	if !mentioned {
		t.Fatalf("verify must disclose the unknown hook kind, got %v", report.PlanDivergences)
	}

	// A save carrying the unknown-kind hook stays accepted and keeps the
	// disclosure flag alive (scoredrafts §3.8 mechanic); the prose change
	// makes it substantive so the snapshot carries the future-version hook.
	spec := validSpec()
	spec.AppendDecisions = nil
	spec.Goal.Decision = "改为 24 小节：主题 16 + 再现 8。"
	spec.Hooks = append(spec.Hooks, Hook{
		HookID: "hook_9", Kind: "melody_shape", Claim: "未来版本的断言",
		Target: HookTarget{Scope: ScopeDraft, DraftAssetID: testDraftID},
	})
	outcome, err := store.Save(spec)
	if err != nil {
		t.Fatalf("save carrying unknown-kind hook: %v", err)
	}
	if !outcome.Revised || !outcome.Plan.UnknownFields {
		t.Fatalf("unknown-kind hooks must bump (hooks changed) and keep unknown_fields: %+v", outcome)
	}
}

// Unified unknown-enum policy (contract §2.2 unknown_fields row, supervisor
// ruling on card 494 R2): unknown rule check tiers and hook target scopes
// are accepted on write AND read, kept verbatim, flagged unknown_fields and
// listed by Verify — never rejected at storage level; execution refusal
// belongs to the check leg.
func TestUnknownEnumValuesKeptAndDisclosed(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	spec := validSpec()
	spec.AppendDecisions = nil
	spec.Rules[2].Check = "future_tier"          // unknown rule check tier
	spec.Hooks[2].Target.Scope = "midi_realtime" // unknown target scope
	spec.RevisionNote = "登记未来版本枚举（check/scope）"
	outcome, err := store.Save(spec)
	if err != nil {
		t.Fatalf("save with unknown enum values must be accepted: %v", err)
	}
	if !outcome.Plan.UnknownFields {
		t.Fatalf("unknown enum values must flag unknown_fields")
	}
	if !outcome.Revised || outcome.Plan.Revision != 2 {
		t.Fatalf("enum changes are substantive content and must bump: %+v", outcome)
	}

	// Read path: no error, values kept verbatim, flag carried.
	reopened, err := store.Load()
	if err != nil {
		t.Fatalf("reading a plan with unknown enum values must not fail: %v", err)
	}
	if !reopened.UnknownFields {
		t.Fatalf("unknown_fields flag lost on reopen")
	}
	if reopened.Rules[2].Check != "future_tier" || reopened.Hooks[2].Target.Scope != "midi_realtime" {
		t.Fatalf("unknown enum values not kept verbatim: %q / %q", reopened.Rules[2].Check, reopened.Hooks[2].Target.Scope)
	}

	// Verify reports which entries carry them.
	report, err := store.Verify()
	if err != nil {
		t.Fatalf("verify with unknown enum values: %v", err)
	}
	joined := strings.Join(report.PlanDivergences, "\n")
	if !strings.Contains(joined, "rules[2].check") || !strings.Contains(joined, "hooks[2].target.scope") {
		t.Fatalf("verify must list the unknown enum entries, got %v", report.PlanDivergences)
	}
}

// Soft limit: a plan.json past 32 KB is disclosed, never rejected
// (contract §2.2 soft bound, ruling T6).
func TestSoftLimitDisclosure(t *testing.T) {
	store := newTestStore(t)
	spec := validSpec()
	for i := 0; i < 150; i++ {
		spec.AppendDecisions = append(spec.AppendDecisions, DecisionEntry{
			Kind:    DecisionAuditionFeedback,
			Summary: fmt.Sprintf("盲听反馈 %d：主题记忆点成立，伴奏密度偏高，落音时值再放半拍。%s", i, strings.Repeat("细节记录。", 10)),
		})
	}
	outcome, err := store.Save(spec)
	if err != nil {
		t.Fatalf("over-soft-limit save must be accepted: %v", err)
	}
	if !outcome.Usage.BytesOver || !outcome.Usage.HasOverLimit() {
		t.Fatalf("soft limit must be disclosed, got %+v", outcome.Usage)
	}
	report, err := store.Verify()
	if err != nil {
		t.Fatalf("verify over-soft-limit store: %v", err)
	}
	if !report.Usage.BytesOver || report.Usage.PlanBytes != outcome.Usage.PlanBytes {
		t.Fatalf("verify usage divergence: %+v vs %+v", report.Usage, outcome.Usage)
	}
}

// Rollback source (contract §3.4): snapshots load with verified integrity;
// missing or tampered snapshots are refused instead of served.
func TestLoadSnapshotVerification(t *testing.T) {
	store := newTestStore(t)
	saveValidPlan(t, store)
	spec := validSpec()
	spec.Goal.Decision = "改为 24 小节：主题 16 + 再现 8。"
	spec.RevisionNote = "扩到 24 小节"
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("second save: %v", err)
	}

	snap1, err := store.LoadSnapshot(1)
	if err != nil {
		t.Fatalf("loading snapshot 1: %v", err)
	}
	if snap1.Revision != 1 || snap1.Goal.Decision != validSpec().Goal.Decision {
		t.Fatalf("snapshot 1 content mismatch: revision=%d goal=%q", snap1.Revision, snap1.Goal.Decision)
	}
	snap2, err := store.LoadSnapshot(2)
	if err != nil {
		t.Fatalf("loading snapshot 2: %v", err)
	}
	if snap2.Revision != 2 || snap2.Goal.Decision == snap1.Goal.Decision {
		t.Fatalf("snapshot 2 content mismatch: %+v", snap2)
	}
	if _, err := store.LoadSnapshot(3); !errors.Is(err, ErrRevisionNotFound) {
		t.Fatalf("unknown snapshot revision must be ErrRevisionNotFound, got %v", err)
	}
	if err := os.WriteFile(revisionPath(store, 2), []byte("{\"schema_version\":\"vit_composition_plan.v0\",\"plan_id\":\"plan_0000000000000000\",\"revision\":2}"), 0o600); err != nil {
		t.Fatalf("tampering snapshot 2: %v", err)
	}
	if _, err := store.LoadSnapshot(2); !errors.Is(err, ErrCorruptPlan) {
		t.Fatalf("tampered snapshot must be refused, got %v", err)
	}
}

// hooksOf extracts the hooks array from raw plan.json bytes (test helper).
func hooksOf(t *testing.T, data []byte) []any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parsing plan.json: %v", err)
	}
	hooks, ok := doc["hooks"].([]any)
	if !ok {
		t.Fatalf("plan.json carries no hooks array")
	}
	return hooks
}
