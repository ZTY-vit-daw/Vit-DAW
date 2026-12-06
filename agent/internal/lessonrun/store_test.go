package lessonrun

// 持久化与恢复测试（契约 §1.4/§5 A12/A13）：往返、fail-closed、RestoreReport、
// 隔离、惰性。测试卫生：全部写入 t.TempDir()。

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/projectstore"
)

func resolveTestRoot(t *testing.T, projectPath, projectUUID string) string {
	t.Helper()
	roots, err := projectstore.Resolve(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	return roots.Agent
}

func testProject(t *testing.T) (projectPath, projectUUID, agentRoot string) {
	t.Helper()
	projectPath = filepath.Join(t.TempDir(), "proj.vit")
	projectUUID = "uuid-1111-2222"
	return projectPath, projectUUID, resolveTestRoot(t, projectPath, projectUUID)
}

// mustJSON 序列化（往返等价比较用）。
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return data
}

// deepEqualSession 用 JSON 往返等价比较（避免手写反射）。
func deepEqualSession(t *testing.T, a, b *SessionState) {
	t.Helper()
	if string(mustJSON(t, a)) != string(mustJSON(t, b)) {
		t.Fatalf("session round-trip mismatch:\nA=%s\nB=%s", mustJSON(t, a), mustJSON(t, b))
	}
}

// 往返：保存→读回逐字段一致（A12 基础）。
func TestSessionRoundTrip(t *testing.T) {
	_, _, root := testProject(t)
	st := mustNew(t, testCourse())
	_, _ = ContinuePassed(st, testCourse(), "t1")
	_, _ = SubmitObjective(st, testCourse(), ObjectiveInput{Correct: true, QuestionID: "k-main", EquivalentQuestionID: "k-eq"}, "t2")
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, report, err := LoadSession(root, "uuid-1111-2222", testCourse())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if report.DroppedUnknownSteps != 0 || report.KeptUnknownEvents != 0 {
		t.Fatalf("clean restore should have zero report: %+v", report)
	}
	loaded.SchemaVersion = st.SchemaVersion // 载入时已置位，等价基线对齐
	deepEqualSession(t, st, loaded)
}

// restore fail-closed：schema/绑定/未知 step+state+事件/不一致状态。
func TestRestoreFailClosed(t *testing.T) {
	cfg := testCourse()
	_, projectUUID, root := testProject(t)
	st := mustNew(t, cfg)
	_, _ = ContinuePassed(st, cfg, "t1")
	st.Steps = append(st.Steps, StepState{StepID: "ghost", Kind: KindKnowledge, State: StepActive})
	st.Steps[len(st.Steps)-2].State = "weird-state"
	st.Events = append(st.Events, LessonEvent{Seq: 99, Kind: "future_event_kind", At: "t"})
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, report, err := LoadSession(root, projectUUID, cfg)
	if err != nil {
		t.Fatalf("load with unknowns should drop-count not fail: %v", err)
	}
	if report.DroppedUnknownSteps != 1 || report.DroppedUnknownStates != 1 || report.KeptUnknownEvents != 1 {
		t.Fatalf("report counters: %+v", report)
	}
	for _, s := range loaded.Steps {
		if s.StepID == "ghost" || s.State == "weird-state" {
			t.Fatalf("unknown rows must be dropped: %+v", loaded.Steps)
		}
	}
	// 未知事件保留原文（审计完整），不驱动迁移。
	if len(loaded.Events) != len(st.Events) {
		t.Fatalf("unknown events must be kept: %d vs %d", len(loaded.Events), len(st.Events))
	}
	// 工程绑定不符 → ErrProjectMismatch（A13 隔离键；在污染文件前测）。
	_, _, err = LoadSession(root, "uuid-OTHER", cfg)
	if !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("project mismatch must fail-closed: %v", err)
	}
	// lesson 绑定不符 → fail-closed。
	other := *cfg
	other.LessonID = "other-course"
	_, _, err = LoadSession(root, projectUUID, &other)
	if !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("lesson binding mismatch must fail-closed: %v", err)
	}
	// schema 版本不符 → 拒绝（覆盖文件后测）。
	bad := mustJSON(t, st)
	bad = []byte(strings.Replace(string(bad), StateSchemaVersion, "vit.lessonrun_state.v9", 1))
	if err := os.WriteFile(SessionPath(root), bad, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = LoadSession(root, projectUUID, cfg)
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeSchemaUnsupported {
		t.Fatalf("schema mismatch must fail-closed: %v", err)
	}
	// 不一致状态（无 active 未全 done）→ fail-closed。
	st2 := mustNew(t, cfg)
	for i := range st2.Steps {
		st2.Steps[i].State = StepDone // 全 done → 合法
	}
	st2.Steps[len(st2.Steps)-1].State = StepPending // 弄出一个无 active 未全 done
	if err := SaveSession(root, st2); err != nil {
		t.Fatal(err)
	}
	_, _, err = LoadSession(root, projectUUID, cfg)
	expectErrCode(t, err, ErrCodeInvalidInput)
}

// A13 隔离：两工程互不串；没上过课的工程=空读且零文件落盘。
func TestProjectIsolationAndLaziness(t *testing.T) {
	cfg := testCourse()
	base := t.TempDir()
	mkRoot := func(uuid string) string {
		p := filepath.Join(base, uuid, "proj.vit")
		return resolveTestRoot(t, p, uuid)
	}
	rootA, rootB := mkRoot("uuid-A"), mkRoot("uuid-B")
	stA := mustNew(t, cfg)
	_, _ = ContinuePassed(stA, cfg, "t1")
	if err := SaveSession(rootA, stA); err != nil {
		t.Fatal(err)
	}
	// B 读 A 的状态： ErrNoSessionOnDisk，且不给 B 建任何文件。
	if _, _, err := LoadSession(rootB, "uuid-B", cfg); !errors.Is(err, ErrNoSessionOnDisk) {
		t.Fatalf("project B should have no session: %v", err)
	}
	if _, err := os.Stat(filepath.Join(rootB, LessonDirName)); !os.IsNotExist(err) {
		t.Fatalf("A13 laziness: project B must not materialize lesson dir (err=%v)", err)
	}
	// A 的会话带 A 的绑定：B 身份读 A 文件=project_mismatch。
	_, _, err := LoadSession(rootA, "uuid-B", cfg)
	if !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("cross-project read must fail-closed: %v", err)
	}
	// 快照库同理隔离。
	snapA := NewSnapshotStore(rootA, "uuid-A")
	if _, err := snapA.Save("p1", PhaseRhythm, "答题一", []SnapNote{{Start: 0, Duration: 2, Pitch: 60}}, time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	snapB := NewSnapshotStore(rootB, "uuid-B")
	if items, err := snapB.List(""); err != nil || len(items) != 0 {
		t.Fatalf("B snapshots must be empty: %v %+v", err, items)
	}
	if _, _, err := snapB.Load("snap_000001"); err == nil {
		t.Fatalf("B loading A's snapshot id must not resolve")
	}
}
