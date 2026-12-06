package compositionplans

// 497 COMPOSITION-PLAN-FORK-IMMUTABLE-1: fork / relocation contract tests for
// composition plan revision snapshots (supervisor ruling 2026-11-24 §四,
// evidence in coord/runs/COMPOSITION-PLAN-FORK-PROBE-1).
//
// Semantics under test: plan.json is rebound to the child store's project
// identity, while revision snapshots under composition_plans/revisions/ are
// immutable hash-indexed payloads that must survive fork and relocation
// byte-for-byte. The project_uuid inside a snapshot records the project
// identity at write time and deliberately does NOT follow the forked or
// relocated store's identity.

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"vit-daw-agent/internal/projectstore"
)

// buildParentProject creates a source project whose plan store holds two
// revisions (contract §2.3 shape via validSpec), both verified present
// before any fork or relocation happens.
func buildParentProject(t *testing.T, base, name, uuid string) (string, *Store) {
	t.Helper()
	projectPath := filepath.Join(base, name, "song.vit")
	roots, _, err := projectstore.Ensure(projectPath, uuid)
	if err != nil {
		t.Fatalf("ensure %s: %v", name, err)
	}
	store := New(RootForAgentStore(roots.Agent), uuid)
	spec := validSpec()
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("save revision 1: %v", err)
	}
	spec.Assumptions = append(spec.Assumptions, Assumption{Text: "second revision"})
	if _, err := store.Save(spec); err != nil {
		t.Fatalf("save revision 2: %v", err)
	}
	assertAllSnapshotsPresent(t, store, 2)
	return projectPath, store
}

// assertAllSnapshotsPresent asserts the plan-level and snapshot-level verdict
// of Verify: every revision present, no plan-level divergences.
func assertAllSnapshotsPresent(t *testing.T, store *Store, wantRevisions int) {
	t.Helper()
	report, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(report.Revisions) != wantRevisions {
		t.Fatalf("Verify reported %d revisions, want %d: %+v", len(report.Revisions), wantRevisions, report.Revisions)
	}
	for _, revision := range report.Revisions {
		if revision.State != StatePresent {
			t.Fatalf("snapshot %d state = %s, want present (divergences: %v)", revision.Revision, revision.State, revision.Divergences)
		}
	}
	if len(report.PlanDivergences) != 0 {
		t.Fatalf("plan-level divergences: %v", report.PlanDivergences)
	}
}

// copyTestTree copies a project folder (the .vit file and its neighbouring
// stores) to target, mirroring a plain directory move of a whole project.
func copyTestTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o600)
	})
}

// TestForkAgentStoreCarriesSnapshotsVerbatim: after a real fork the child
// plan.json carries the child identity, while both revision snapshots stay
// present, loadable and byte-equal to the parent's (their project_uuid keeps
// the write-time parent identity). The parent store stays intact.
func TestForkAgentStoreCarriesSnapshotsVerbatim(t *testing.T) {
	base := t.TempDir()
	srcUUID := "vitproj_planparent"
	dstUUID := "vitproj_planchild"

	srcProj, parent := buildParentProject(t, base, "src", srcUUID)

	parentSnaps := map[int]Plan{}
	for revision := 1; revision <= 2; revision++ {
		snapshot, err := parent.LoadSnapshot(revision)
		if err != nil {
			t.Fatalf("parent LoadSnapshot(%d): %v", revision, err)
		}
		if snapshot.ProjectUUID != srcUUID {
			t.Fatalf("parent snapshot %d project_uuid = %q, want the writing project %q", revision, snapshot.ProjectUUID, srcUUID)
		}
		parentSnaps[revision] = snapshot
	}
	parentPlan, err := parent.Load()
	if err != nil {
		t.Fatalf("parent Load: %v", err)
	}

	dstProj := filepath.Join(base, "dst", "song.vit")
	childAgent, err := projectstore.ForkAgentStore(srcProj, srcUUID, dstProj, dstUUID)
	if err != nil {
		t.Fatalf("ForkAgentStore: %v", err)
	}
	child := New(RootForAgentStore(childAgent), dstUUID)

	childPlan, err := child.Load()
	if err != nil {
		t.Fatalf("child Load: %v", err)
	}
	if childPlan.ProjectUUID != dstUUID {
		t.Fatalf("child plan project_uuid = %q, want child identity %q", childPlan.ProjectUUID, dstUUID)
	}
	if childPlan.PlanID != parentPlan.PlanID {
		t.Fatalf("child plan_id = %q, want the parent's stable id %q", childPlan.PlanID, parentPlan.PlanID)
	}
	if childPlan.Revision != parentPlan.Revision {
		t.Fatalf("child revision = %d, want the parent's %d", childPlan.Revision, parentPlan.Revision)
	}

	assertAllSnapshotsPresent(t, child, 2)

	for revision := 1; revision <= 2; revision++ {
		snapshot, err := child.LoadSnapshot(revision)
		if err != nil {
			t.Fatalf("child LoadSnapshot(%d): %v", revision, err)
		}
		if snapshot.ProjectUUID != srcUUID {
			t.Fatalf("child snapshot %d project_uuid = %q, want the write-time project %q (snapshots keep write-time identity)", revision, snapshot.ProjectUUID, srcUUID)
		}
		if !reflect.DeepEqual(snapshot, parentSnaps[revision]) {
			t.Fatalf("child snapshot %d differs from the parent snapshot of the same revision", revision)
		}
	}

	assertAllSnapshotsPresent(t, parent, 2)
}

// TestForkChildEvolvesWithoutTouchingParentHistory: the child can advance to
// revision 3 while the parent stays at revision 2 with all snapshots present.
func TestForkChildEvolvesWithoutTouchingParentHistory(t *testing.T) {
	base := t.TempDir()
	srcUUID := "vitproj_lineage"
	dstUUID := "vitproj_branch"

	srcProj, parent := buildParentProject(t, base, "src", srcUUID)
	dstProj := filepath.Join(base, "dst", "song.vit")
	childAgent, err := projectstore.ForkAgentStore(srcProj, srcUUID, dstProj, dstUUID)
	if err != nil {
		t.Fatalf("ForkAgentStore: %v", err)
	}
	child := New(RootForAgentStore(childAgent), dstUUID)

	spec := validSpec()
	spec.Assumptions = append(spec.Assumptions, Assumption{Text: "child-only evolution"})
	if _, err := child.Save(spec); err != nil {
		t.Fatalf("child save revision 3: %v", err)
	}

	parentPlan, err := parent.Load()
	if err != nil {
		t.Fatalf("parent Load after child evolution: %v", err)
	}
	if parentPlan.Revision != 2 {
		t.Fatalf("parent revision = %d after the child advanced, want 2", parentPlan.Revision)
	}
	assertAllSnapshotsPresent(t, parent, 2)
	assertAllSnapshotsPresent(t, child, 3)
}

// TestRelocatedProjectKeepsSnapshotsVerifiable: copying the whole project
// folder (.vit file plus the neighbouring stores) to a new path and
// re-ensuring it with the same UUID goes through rebindRelocatedStore →
// RebindProjectTree → rebindTree; the snapshots must stay verifiable.
func TestRelocatedProjectKeepsSnapshotsVerifiable(t *testing.T) {
	base := t.TempDir()
	uuid := "vitproj_moved"
	srcProj, _ := buildParentProject(t, base, "src", uuid)

	movedDir := filepath.Join(base, "moved")
	if err := os.MkdirAll(movedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyTestTree(filepath.Dir(srcProj), movedDir); err != nil {
		t.Fatalf("copy project folder: %v", err)
	}

	movedProj := filepath.Join(movedDir, "song.vit")
	roots, _, err := projectstore.Ensure(movedProj, uuid)
	if err != nil {
		t.Fatalf("ensure relocated project: %v", err)
	}
	relocated := New(RootForAgentStore(roots.Agent), uuid)
	assertAllSnapshotsPresent(t, relocated, 2)
}
