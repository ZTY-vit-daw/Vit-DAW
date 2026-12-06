package harness

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/history"
	"vit-daw-agent/internal/logx"
	"vit-daw-agent/internal/projectstore"
)

// LESSON-OPEN-PARENT-1: the external project-open notification must not fail as
// a whole when the parent project's workspace is unknown on this machine (the
// kernel can report a parent_project_uuid for an unsaved source draft). Only the
// best-effort parent-fork recovery is skipped and disclosed; the opened project
// is still bound, gets a working session, and is activated.

func TestExternalProjectOpenedRecoversKnownParentHistory(t *testing.T) {
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	root := t.TempDir()
	sourcePath := filepath.Join(root, "parent.vit")
	targetPath := filepath.Join(root, "child.vit")
	if err := os.WriteFile(sourcePath, []byte("parent"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(targetPath, []byte("child"), 0o644); err != nil {
		t.Fatal(err)
	}
	const sourceUUID = "vitproj_open_known_parent"
	const targetUUID = "vitproj_open_known_child"
	history.BindProjectIdentity(sourcePath, sourceUUID)
	if _, err := history.EnsureWorkingSession(sourcePath, sourceUUID); err != nil {
		t.Fatal(err)
	}
	checkpoint, err := history.Checkpoint(map[string]any{
		"project_path": sourcePath, "message": "parent baseline", "source": "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := history.AppendConversationNode(map[string]any{
		"project_path": sourcePath, "kind": "vit", "commit_id": checkpoint["commit_id"], "text": "parent history",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := history.CommitWorkingSession(sourcePath, sourceUUID); err != nil {
		t.Fatal(err)
	}

	h := New(nil, nil, nil)
	result, err := h.applyExternalProjectOpened(context.Background(), map[string]any{
		"project_path": targetPath, "project_uuid": targetUUID, "parent_project_uuid": sourceUUID,
	})
	if err != nil {
		t.Fatalf("known parent history must recover: %v", err)
	}
	if _, disclosed := result["parent_history_recovery"]; disclosed {
		t.Fatalf("recovered parent must not disclose a skip: %+v", result)
	}
	if got := firstString(result, "status"); got != "ok" {
		t.Fatalf("status=%q result=%+v", got, result)
	}
	graph := testMap(t, result["conversation_graph"])
	nodes := mapRowsFromAny(graph["nodes"])
	if len(nodes) != 1 || firstString(nodes[0], "text") != "parent history" {
		t.Fatalf("child did not inherit parent conversation: %+v", result)
	}
}

func TestExternalProjectOpenedSkipsUnknownParentPath(t *testing.T) {
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	root := t.TempDir()
	projectPath := filepath.Join(root, "song.vit")
	if err := os.WriteFile(projectPath, []byte("project"), 0o644); err != nil {
		t.Fatal(err)
	}
	const projectUUID = "vitproj_open_unknown_parent_child"
	const parentUUID = "vitproj_open_unknown_unsaved_parent"
	logPath := filepath.Join(t.TempDir(), "agent_last.log")
	h := New(nil, nil, logx.New(false, logPath, 200))

	result, err := h.applyExternalProjectOpened(context.Background(), map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "parent_project_uuid": parentUUID,
	})
	if err != nil {
		t.Fatalf("unknown parent path must not fail the open: %v", err)
	}
	if got := firstString(result, "status"); got != "ok" {
		t.Fatalf("status=%q result=%+v", got, result)
	}
	if got := firstString(result, "parent_history_recovery"); got != "skipped_parent_path_unknown" {
		t.Fatalf("parent_history_recovery=%q result=%+v", got, result)
	}
	if got := firstString(result, "project_path"); !samePath(got, projectPath) {
		t.Fatalf("project_path=%q want=%q", got, projectPath)
	}
	// Existing additive fields and the post-skip binding/session/activation
	// steps must still run: the skip only drops the parent-fork recovery.
	if result["project_package_restore"] == nil {
		t.Fatalf("project_package_restore missing after skip: %+v", result)
	}
	sessionRoot := filepath.Join(root, history.DirName, ".sessions", projectUUID)
	if info, statErr := os.Stat(sessionRoot); statErr != nil || !info.IsDir() {
		t.Fatalf("working session was not opened after skip: %v", statErr)
	}
	manifestPath := filepath.Join(root, projectstore.AgentDirName, projectUUID, projectstore.ManifestFile)
	if _, statErr := os.Stat(manifestPath); statErr != nil {
		t.Fatalf("project store was not activated after skip: %v", statErr)
	}
	logData, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatalf("agent log not written: %v", readErr)
	}
	logText := string(logData)
	if !strings.Contains(logText, "[WARN]") || !strings.Contains(logText, parentUUID) {
		t.Fatalf("missing WARN line with parent uuid: %s", logText)
	}
}

func TestExternalProjectOpenedKeepsFailingOnOtherParentRecoveryErrors(t *testing.T) {
	projectstore.Deactivate()
	t.Cleanup(projectstore.Deactivate)
	root := t.TempDir()
	targetDir := filepath.Join(root, "target")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	targetPath := filepath.Join(targetDir, "song.vit")
	if err := os.WriteFile(targetPath, []byte("target"), 0o644); err != nil {
		t.Fatal(err)
	}
	sourceDir := filepath.Join(root, "parent")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(sourceDir, "song.vit")
	if err := os.WriteFile(sourcePath, []byte("parent"), 0o644); err != nil {
		t.Fatal(err)
	}
	const projectUUID = "vitproj_open_other_error_child"
	const parentUUID = "vitproj_open_other_error_parent"

	// Make the parent path resolvable (reference workspace above the target)...
	referenceDir := filepath.Join(root, history.DirName, parentUUID)
	if err := os.MkdirAll(referenceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	reference, err := json.Marshal(map[string]any{"project_path": sourcePath, "project_uuid": parentUUID})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(referenceDir, "workspace.json"), reference, 0o600); err != nil {
		t.Fatal(err)
	}
	// ...then make the parent's canonical workspace migration fail with an error
	// that is NOT the unknown-parent-path class: legacy markers exist but the
	// parent workspace directory is occupied by a regular file.
	parentHistoryRoot := filepath.Join(sourceDir, history.DirName)
	if err := os.MkdirAll(filepath.Join(parentHistoryRoot, "commits"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parentHistoryRoot, parentUUID), []byte("not-a-directory"), 0o600); err != nil {
		t.Fatal(err)
	}

	h := New(nil, nil, nil)
	result, err := h.applyExternalProjectOpened(context.Background(), map[string]any{
		"project_path": targetPath, "project_uuid": projectUUID, "parent_project_uuid": parentUUID,
	})
	if err == nil {
		t.Fatalf("other parent recovery errors must stay fatal: result=%+v", result)
	}
	if result != nil {
		t.Fatalf("fail-closed open must not return a result: %+v", result)
	}
	if isUnknownParentProjectPathError(err) {
		t.Fatalf("construction produced the skip class instead of another error: %v", err)
	}
}
