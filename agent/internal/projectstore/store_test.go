package projectstore

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestEnsureCreatesProjectScopedManifestAndRoots(t *testing.T) {
	root := t.TempDir()
	projectPath := filepath.Join(root, "song.vit")
	roots, manifest, err := Ensure(projectPath, "vitproj_song")
	if err != nil {
		t.Fatal(err)
	}
	if roots.Agent != filepath.Join(root, AgentDirName, "vitproj_song") || roots.History != filepath.Join(root, HistoryDirName, "vitproj_song") || roots.Derived != filepath.Join(root, DerivedDirName, "vitproj_song") {
		t.Fatalf("roots = %+v", roots)
	}
	if manifest.SchemaVersion != ManifestSchemaVersion || manifest.ProjectUUID != "vitproj_song" || manifest.Budgets.ObservationMaxBytes != 2*1024*1024 {
		t.Fatalf("manifest = %+v", manifest)
	}
	loaded, err := Load(roots)
	if err != nil || loaded.ProjectUUID != manifest.ProjectUUID {
		t.Fatalf("loaded=%+v err=%v", loaded, err)
	}
}

func TestActivatePublishesOnlyValidProjectIdentity(t *testing.T) {
	Deactivate()
	t.Cleanup(Deactivate)
	projectPath := filepath.Join(t.TempDir(), "song.vit")
	roots, _, err := Activate(projectPath, "vitproj_active")
	if err != nil {
		t.Fatal(err)
	}
	current, ok := Current()
	if !ok || current != roots {
		t.Fatalf("current=%+v ok=%v want=%+v", current, ok, roots)
	}
	if _, _, err := Activate("", ""); err == nil {
		t.Fatal("invalid activation succeeded")
	}
	current, ok = Current()
	if !ok || current != roots {
		t.Fatal("failed activation replaced the valid active identity")
	}
}

func TestEnsureRebindsCopiedProjectStorePathWithoutMutatingSource(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "source", "song.vit")
	targetPath := filepath.Join(root, "target", "song.vit")
	sourceRoots, _, err := Ensure(sourcePath, "vitproj_copied")
	if err != nil {
		t.Fatal(err)
	}
	observationDir := filepath.Join(sourceRoots.Agent, "observations")
	if err := os.MkdirAll(observationDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sourceObservation := filepath.Join(observationDir, "obs.json")
	sourceObservationData, err := json.Marshal(map[string]any{
		"project_uuid": "vitproj_copied",
		"project_path": sourcePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourceObservation, sourceObservationData, 0o600); err != nil {
		t.Fatal(err)
	}
	targetRoots, err := Resolve(targetPath, "vitproj_copied")
	if err != nil {
		t.Fatal(err)
	}
	if err := copyDir(sourceRoots.Agent, targetRoots.Agent); err != nil {
		t.Fatal(err)
	}

	ensuredRoots, manifest, err := Ensure(targetPath, "vitproj_copied")
	if err != nil {
		t.Fatal(err)
	}
	if ensuredRoots != targetRoots || !samePath(manifest.ProjectPath, targetPath) {
		t.Fatalf("rebound roots/manifest = %+v %+v", ensuredRoots, manifest)
	}
	targetData, err := os.ReadFile(filepath.Join(targetRoots.Agent, "observations", "obs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var targetObservation map[string]any
	if err := json.Unmarshal(targetData, &targetObservation); err != nil {
		t.Fatal(err)
	}
	if !samePath(targetObservation["project_path"].(string), targetPath) {
		t.Fatalf("target observation was not rebound: %+v", targetObservation)
	}
	sourceData, err := os.ReadFile(sourceObservation)
	if err != nil {
		t.Fatal(err)
	}
	var sourceValue map[string]any
	if err := json.Unmarshal(sourceData, &sourceValue); err != nil {
		t.Fatal(err)
	}
	if !samePath(sourceValue["project_path"].(string), sourcePath) {
		t.Fatalf("source observation changed: %+v", sourceValue)
	}
}

func TestForkAgentStoreCopiesAndRebindsWithoutMutatingSource(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "source", "song.vit")
	targetPath := filepath.Join(root, "target", "copy.vit")
	sourceRoots, manifest, err := Ensure(sourcePath, "vitproj_source")
	if err != nil {
		t.Fatal(err)
	}
	manifest.OriginProjectUUID = "vitproj_origin"
	if err := Write(sourceRoots, manifest); err != nil {
		t.Fatal(err)
	}
	observationDir := filepath.Join(sourceRoots.Agent, "observations")
	if err := os.MkdirAll(observationDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sourceJSON := filepath.Join(observationDir, "obs_1.json")
	sourceData := []byte(`{"schema_version":"mix_observation.v2","project_uuid":"vitproj_source","project_path":"` + strings.ReplaceAll(sourceRoots.ProjectPath, `\`, `\\`) + `"}`)
	if err := os.WriteFile(sourceJSON, sourceData, 0o600); err != nil {
		t.Fatal(err)
	}
	journalDir := filepath.Join(sourceRoots.Agent, "journal")
	if err := os.MkdirAll(journalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(journalDir, "000001.jsonl"), append(sourceData, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	targetDir, err := ForkAgentStore(sourcePath, "vitproj_source", targetPath, "vitproj_target")
	if err != nil {
		t.Fatal(err)
	}
	targetRoots, err := Resolve(targetPath, "vitproj_target")
	if err != nil {
		t.Fatal(err)
	}
	if targetDir != targetRoots.Agent {
		t.Fatalf("targetDir=%q want=%q", targetDir, targetRoots.Agent)
	}
	targetManifest, err := Load(targetRoots)
	if err != nil {
		t.Fatal(err)
	}
	if targetManifest.ProjectUUID != "vitproj_target" || targetManifest.OriginProjectUUID != "vitproj_origin" || !samePath(targetManifest.ProjectPath, targetPath) {
		t.Fatalf("target manifest = %+v", targetManifest)
	}
	targetData, err := os.ReadFile(filepath.Join(targetRoots.Agent, "observations", "obs_1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var targetValue map[string]any
	if err := json.Unmarshal(targetData, &targetValue); err != nil {
		t.Fatal(err)
	}
	if targetValue["project_uuid"] != "vitproj_target" || !samePath(targetValue["project_path"].(string), targetPath) {
		t.Fatalf("target observation = %#v", targetValue)
	}
	unchanged, err := os.ReadFile(sourceJSON)
	if err != nil {
		t.Fatal(err)
	}
	if string(unchanged) != string(sourceData) {
		t.Fatalf("source changed: %s", unchanged)
	}
}

func TestLoadRejectsIdentityMismatch(t *testing.T) {
	roots, _, err := Ensure(filepath.Join(t.TempDir(), "song.vit"), "vitproj_expected")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(roots.Agent, ManifestFile)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	value["project_uuid"] = "vitproj_wrong"
	data, _ = json.Marshal(value)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(roots); err == nil {
		t.Fatal("identity mismatch was accepted")
	}
}

func TestEnsureRepairsTrailingManifestDocumentWithoutDiscardingStore(t *testing.T) {
	roots, manifest, err := Ensure(filepath.Join(t.TempDir(), "song.vit"), "vitproj_repair")
	if err != nil {
		t.Fatal(err)
	}
	manifest.GateAudit = append(manifest.GateAudit, GateAuditEntry{Action: "preserve"})
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roots.Agent, ManifestFile), append(data, '\n', '}'), 0o600); err != nil {
		t.Fatal(err)
	}
	repairedRoots, repaired, err := Ensure(roots.ProjectPath, roots.ProjectUUID)
	if err != nil {
		t.Fatalf("Ensure did not repair trailing document: %v", err)
	}
	if repairedRoots != roots || len(repaired.GateAudit) != 1 || repaired.GateAudit[0].Action != "preserve" {
		t.Fatalf("repaired manifest = %+v", repaired)
	}
	if _, err := Load(roots); err != nil {
		t.Fatalf("repaired manifest is not strict JSON: %v", err)
	}
	backups, err := filepath.Glob(filepath.Join(roots.Agent, ManifestFile+".corrupt-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups=%v err=%v", backups, err)
	}
}

func TestConcurrentManifestWritesRemainStrictJSON(t *testing.T) {
	roots, manifest, err := Ensure(filepath.Join(t.TempDir(), "song.vit"), "vitproj_concurrent")
	if err != nil {
		t.Fatal(err)
	}
	const writers = 64
	var wait sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			copy := manifest
			copy.GateAudit = []GateAuditEntry{{Action: "writer", Detail: string(rune('a' + index%26))}}
			errs <- Write(roots, copy)
		}(i)
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(roots); err != nil {
		t.Fatalf("concurrent writes produced an invalid manifest: %v", err)
	}
	leftovers, err := filepath.Glob(filepath.Join(roots.Agent, "."+ManifestFile+".tmp-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary manifest files=%v err=%v", leftovers, err)
	}
}

// writePlanFixtureFiles writes the 497 fixture set into an agent store root:
// composition_plans/plan.json and composition_plans/revisions/rev_1.json
// carrying the source project identity, plus one plain observation .json.
// The plan files deliberately use non-alphabetical key order and 4-space
// indentation so that any parse-and-re-encode pass shows up in a byte
// comparison. Returns the bytes as [plan, revision, plain] snapshots.
func writePlanFixtureFiles(t *testing.T, agentRoot, sourceUUID, sourceProjectPath string) [][]byte {
	t.Helper()
	planJSON := `{
    "revision": 2,
    "plan_id": "plan_deadbeef",
    "schema_version": "vit_composition_plan.v0",
    "project_uuid": "` + sourceUUID + `"
}
`
	revisionJSON := `{
    "revision": 1,
    "plan_id": "plan_deadbeef",
    "schema_version": "vit_composition_plan.v0",
    "project_uuid": "` + sourceUUID + `"
}
`
	plainJSON := `{"note":"plain file","project_uuid":"` + sourceUUID + `","project_path":"` + strings.ReplaceAll(sourceProjectPath, `\`, `\\`) + `"}`
	paths := []string{
		filepath.Join(agentRoot, "composition_plans", "plan.json"),
		filepath.Join(agentRoot, "composition_plans", "revisions", "rev_1.json"),
		filepath.Join(agentRoot, "observations", "plain.json"),
	}
	payloads := []string{planJSON, revisionJSON, plainJSON}
	for index, path := range paths {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(payloads[index]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	snapshots := make([][]byte, len(paths))
	for index, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		snapshots[index] = data
	}
	return snapshots
}

// assertReboundPlanTree asserts the 497 rebind contract for one rewritten
// store root: plan.json and the plain .json carry the target identity, while
// revisions/rev_1.json stays byte-for-byte identical to the before snapshot
// (immutable, sha256-indexed snapshot payloads are never re-encoded).
func assertReboundPlanTree(t *testing.T, root, targetPath string, wantUUID string, before [][]byte) {
	t.Helper()
	revisionData, err := os.ReadFile(filepath.Join(root, "composition_plans", "revisions", "rev_1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(revisionData, before[1]) {
		t.Fatalf("revision snapshot was rewritten:\nbefore:\n%s\nafter:\n%s", before[1], revisionData)
	}
	var planValue map[string]any
	planData, err := os.ReadFile(filepath.Join(root, "composition_plans", "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(planData, &planValue); err != nil {
		t.Fatal(err)
	}
	if planValue["project_uuid"] != wantUUID {
		t.Fatalf("plan.json project_uuid = %v, want target identity %s", planValue["project_uuid"], wantUUID)
	}
	var plainValue map[string]any
	plainData, err := os.ReadFile(filepath.Join(root, "observations", "plain.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(plainData, &plainValue); err != nil {
		t.Fatal(err)
	}
	if plainValue["project_uuid"] != wantUUID || !samePath(plainValue["project_path"].(string), targetPath) {
		t.Fatalf("plain observation = %#v, want target identity %s at %s", plainValue, wantUUID, targetPath)
	}
}

// TestRebindSkipsCompositionPlanRevisionSnapshots covers both rebindTree
// entry paths exercised in production (497 COMPOSITION-PLAN-FORK-IMMUTABLE-1):
// ForkAgentStore (project fork via a staging copy) and RebindProjectTree
// (directory relocation and folder export). Revision snapshots must survive
// byte-identical, the source store must stay untouched by the fork, and every
// other .json must still be rebound to the target identity.
func TestRebindSkipsCompositionPlanRevisionSnapshots(t *testing.T) {
	const sourceUUID = "vitproj_plans_src"
	const forkUUID = "vitproj_plans_fork"
	const reboundUUID = "vitproj_plans_rebound"
	root := t.TempDir()
	sourcePath := filepath.Join(root, "source", "song.vit")
	sourceRoots, _, err := Ensure(sourcePath, sourceUUID)
	if err != nil {
		t.Fatal(err)
	}
	before := writePlanFixtureFiles(t, sourceRoots.Agent, sourceUUID, sourceRoots.ProjectPath)

	targetPath := filepath.Join(root, "target", "copy.vit")
	childAgent, err := ForkAgentStore(sourcePath, sourceUUID, targetPath, forkUUID)
	if err != nil {
		t.Fatal(err)
	}
	assertReboundPlanTree(t, childAgent, targetPath, forkUUID, before)
	for index, path := range []string{
		filepath.Join(sourceRoots.Agent, "composition_plans", "plan.json"),
		filepath.Join(sourceRoots.Agent, "composition_plans", "revisions", "rev_1.json"),
		filepath.Join(sourceRoots.Agent, "observations", "plain.json"),
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, before[index]) {
			t.Fatalf("source file %s changed during the fork:\nbefore:\n%s\nafter:\n%s", path, before[index], data)
		}
	}

	rebindRoot := filepath.Join(root, "rebind_tree", sourceUUID)
	rebindBefore := writePlanFixtureFiles(t, rebindRoot, sourceUUID, sourceRoots.ProjectPath)
	reboundPath := filepath.Join(root, "rebound", "song.vit")
	if err := RebindProjectTree(rebindRoot, sourcePath, sourceUUID, reboundPath, reboundUUID); err != nil {
		t.Fatal(err)
	}
	assertReboundPlanTree(t, rebindRoot, reboundPath, reboundUUID, rebindBefore)
}
