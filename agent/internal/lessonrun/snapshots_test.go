package lessonrun

// 快照库测试（契约 §2.2 A9）：seq 单调不复用、不覆盖、只增不删、原子往返、
// 丢失如实披露。

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestSnapStore(t *testing.T) (*SnapshotStore, string) {
	t.Helper()
	root := resolveTestRoot(t, filepath.Join(t.TempDir(), "proj.vit"), "uuid-snap")
	return NewSnapshotStore(root, "uuid-snap"), root
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// seq 单调、id 永不复用；N 次保存 N 行；先写不可被后写覆盖。
func TestSnapshotSeqMonotonicAppendOnly(t *testing.T) {
	store, root := newTestSnapStore(t)
	at := time.Now().UTC().Format(time.RFC3339)
	var firstRow SnapIndexRow
	var firstPayload []byte
	for i := 1; i <= 3; i++ {
		row, err := store.Save("p1", PhaseRhythm, "答题一", []SnapNote{{Start: 0, Duration: 2, Pitch: 60 + i}}, at)
		if err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
		if row.Seq != i || row.SnapshotID != fmt.Sprintf("snap_%06d", i) {
			t.Fatalf("seq monotonic violated: %+v", row)
		}
		if i == 1 {
			firstRow = row
			firstPayload = mustReadFile(t, filepath.Join(root, LessonDirName, SnapshotsDirName, SnapItemsDirName, row.SnapshotID+".json"))
		}
	}
	// 第 4 份（不同步骤）继续单调；第 1 份 payload 字节不变（不覆盖）。
	if _, err := store.Save("p2", PhasePitch, "答题二", []SnapNote{{Start: 0, Duration: 1, Pitch: 72}}, at); err != nil {
		t.Fatal(err)
	}
	if string(mustReadFile(t, filepath.Join(root, LessonDirName, SnapshotsDirName, SnapItemsDirName, firstRow.SnapshotID+".json"))) != string(firstPayload) {
		t.Fatalf("A9: first snapshot was overwritten")
	}
	items, err := store.List("")
	if err != nil || len(items) != 4 {
		t.Fatalf("list: %v %d", err, len(items))
	}
	byStep, err := store.List("p1")
	if err != nil || len(byStep) != 3 {
		t.Fatalf("list by step: %v %d", err, len(byStep))
	}
	// 载荷往返 + 哈希一致。
	row, item, err := store.Load(firstRow.SnapshotID)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(item.Notes) != 1 || item.Notes[0].Pitch != 61 || row.ContentSHA256 == "" {
		t.Fatalf("round-trip: row=%+v item=%+v", row, item)
	}
	// 零音提交=无效提交（fail-closed）。
	if _, err := store.Save("p1", PhaseRhythm, "答题一", nil, at); err == nil {
		t.Fatalf("empty notes snapshot must reject")
	}
	// 只增不删：第 1 份永在。
	if _, _, err := store.Load("snap_000001"); err != nil {
		t.Fatalf("append-only violated: %v", err)
	}
}

// 丢失如实披露（不静默跳过、不自动清理）；索引 schema fail-closed。
func TestSnapshotMissingDisclosed(t *testing.T) {
	store, root := newTestSnapStore(t)
	at := time.Now().UTC().Format(time.RFC3339)
	row, err := store.Save("p1", PhaseRhythm, "答题一", []SnapNote{{Start: 0, Duration: 2, Pitch: 60}}, at)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, LessonDirName, SnapshotsDirName, SnapItemsDirName, row.SnapshotID+".json")); err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Load(row.SnapshotID)
	if !errors.Is(err, ErrSnapshotMissing) {
		t.Fatalf("missing item must be disclosed: %v", err)
	}
	_, _, err = store.Load("snap_999999")
	var e *Error
	if !errors.As(err, &e) || e.Code != ErrCodeSnapshotMissing {
		t.Fatalf("unknown id: %v", err)
	}
	idxPath := filepath.Join(root, LessonDirName, SnapshotsDirName, SnapIndexFileName)
	bad := []byte(strings.Replace(string(mustReadFile(t, idxPath)), SnapshotSchemaVersion, "vit.lesson_snapshots.v9", 1))
	if err := os.WriteFile(idxPath, bad, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = store.List("")
	if !errors.Is(err, &Error{Code: ErrCodeSchemaUnsupported}) && (!errors.As(err, &e) || e.Code != ErrCodeSchemaUnsupported) {
		t.Fatalf("snapshot index schema must fail-closed: %v", err)
	}
}

// 惰性：读不建目录（A13）。
func TestSnapshotStoreLazy(t *testing.T) {
	store, root := newTestSnapStore(t)
	if items, err := store.List(""); err != nil || len(items) != 0 {
		t.Fatalf("empty store list: %v %+v", err, items)
	}
	if _, err := os.Stat(filepath.Join(root, LessonDirName, SnapshotsDirName)); !os.IsNotExist(err) {
		t.Fatalf("read must not materialize snapshots dir (err=%v)", err)
	}
}
