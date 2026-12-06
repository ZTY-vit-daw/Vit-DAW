package lessonrun

// 快照库（契约 §2.2，A9）：.vit_agent/<projectUUID>/lesson/snapshots/
// {index.json, items/snap_NNNNNN.json}。seq 由项目级 next_seq 单调递增，
// 永不复用、永不覆盖、永不删除（引擎不提供删除 API）；item=提交时点答题轨
// 工作片段拷贝（notes 形态=lessonjudge.Note 的拍/MIDI 值）；index+item 均
// 原子写；item 丢失=读路径如实报缺失（不静默跳过、不自动清理）。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// 布局常量（契约 §2.2）。
const (
	SnapshotsDirName  = "snapshots"
	SnapIndexFileName = "index.json"
	SnapItemsDirName  = "items"
)

// SnapNote 是快照的一个音（拍为单位、MIDI 音高；判定器直接消费的形态）。
type SnapNote struct {
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
	Pitch    int     `json:"pitch"`
}

// SnapIndexRow 是快照索引行（回指 item；content_sha256 供记录回指核对）。
type SnapIndexRow struct {
	SnapshotID    string `json:"snapshot_id"`
	Seq           int    `json:"seq"`
	StepID        string `json:"step_id"`
	Phase         string `json:"phase,omitempty"`
	At            string `json:"at,omitempty"`
	SourceTrack   string `json:"source_track,omitempty"`
	NoteCount     int    `json:"note_count"`
	ContentSHA256 string `json:"content_sha256"`
	RelativePath  string `json:"relative_path"`
}

// SnapIndex 是快照索引文档。
type SnapIndex struct {
	SchemaVersion string         `json:"schema_version"`
	ProjectUUID   string         `json:"project_uuid"`
	NextSeq       int            `json:"next_seq"`
	Items         []SnapIndexRow `json:"items"`
}

// SnapMeta 是快照 item 元数据。
type SnapMeta struct {
	StepID      string `json:"step_id"`
	Phase       string `json:"phase,omitempty"`
	At          string `json:"at,omitempty"`
	SourceTrack string `json:"source_track,omitempty"`
}

// SnapItem 是快照 item 文档（工作片段拷贝本体）。
type SnapItem struct {
	SchemaVersion string     `json:"schema_version"`
	SnapshotID    string     `json:"snapshot_id"`
	Notes         []SnapNote `json:"notes"`
	Meta          SnapMeta   `json:"meta"`
}

// SnapshotStore 是一个工程的快照库句柄（零 IO 构造；目录首次写入才建——
// A13 惰性）。
type SnapshotStore struct {
	root        string // <agentRoot>/lesson/snapshots
	projectUUID string
}

// SnapshotRoot 返回快照库目录（agentRoot = .vit_agent/<projectUUID>）。
func SnapshotRoot(agentRoot string) string {
	return filepath.Join(agentRoot, LessonDirName, SnapshotsDirName)
}

// NewSnapshotStore 构造句柄。
func NewSnapshotStore(agentRoot, projectUUID string) *SnapshotStore {
	return &SnapshotStore{root: SnapshotRoot(agentRoot), projectUUID: projectUUID}
}

func (s *SnapshotStore) indexPath() string { return filepath.Join(s.root, SnapIndexFileName) }
func (s *SnapshotStore) itemRel(id string) string {
	return SnapItemsDirName + "/" + id + ".json"
}
func (s *SnapshotStore) itemPath(id string) string {
	return filepath.Join(s.root, SnapItemsDirName, id+".json")
}

// loadIndex 读索引；缺失=空库（不建目录，scoredrafts §3.7 缺省语义）。
func (s *SnapshotStore) loadIndex() (*SnapIndex, error) {
	empty := &SnapIndex{SchemaVersion: SnapshotSchemaVersion, ProjectUUID: s.projectUUID, NextSeq: 1, Items: []SnapIndexRow{}}
	data, err := os.ReadFile(s.indexPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return nil, fmt.Errorf("lessonrun: snapshot index read: %w", err)
	}
	var idx SnapIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("lessonrun: snapshot index unmarshal: %w", err)
	}
	if idx.SchemaVersion != SnapshotSchemaVersion {
		return nil, &Error{Code: ErrCodeSchemaUnsupported, Message: fmt.Sprintf("snapshot index schema_version %q != %q", idx.SchemaVersion, SnapshotSchemaVersion)}
	}
	if idx.ProjectUUID != s.projectUUID {
		return nil, fmt.Errorf("%w: snapshot index %q != store %q", ErrProjectMismatch, idx.ProjectUUID, s.projectUUID)
	}
	if idx.Items == nil {
		idx.Items = []SnapIndexRow{}
	}
	if idx.NextSeq < 1 {
		// 损坏索引不静默回退 seq（防覆盖），fail-closed。
		return nil, errf(ErrCodeInvalidInput, "snapshot index next_seq=%d invalid (防 seq 复用，fail-closed)", idx.NextSeq)
	}
	return &idx, nil
}

// Save 写入一份快照（item 先落、索引后进；seq 单调、id 永不复用）。
// 返回索引行供记录行回指。notes 允许空吗？——不允许：快照语义是「提交时点
// 工作片段拷贝」，零音提交=无效提交（fail-closed）。
func (s *SnapshotStore) Save(stepID, phase, sourceTrack string, notes []SnapNote, at string) (SnapIndexRow, error) {
	if len(notes) == 0 {
		return SnapIndexRow{}, errf(ErrCodeInvalidInput, "empty notes is not a valid snapshot (提交片段为空，fail-closed)")
	}
	if err := os.MkdirAll(filepath.Join(s.root, SnapItemsDirName), 0o755); err != nil {
		return SnapIndexRow{}, fmt.Errorf("lessonrun: snapshot ensure: %w", err)
	}
	idx, err := s.loadIndex()
	if err != nil {
		return SnapIndexRow{}, err
	}
	for _, row := range idx.Items {
		if row.StepID == stepID && row.Seq == idx.NextSeq {
			// 不可能（seq 全局单调），防御性拒绝以防实现回归造成覆盖。
			return SnapIndexRow{}, errf(ErrCodeInvalidInput, "snapshot seq %d collision on %s (fail-closed)", idx.NextSeq, stepID)
		}
	}
	snapshotID := fmt.Sprintf("snap_%06d", idx.NextSeq)
	row := SnapIndexRow{
		SnapshotID:   snapshotID,
		Seq:          idx.NextSeq,
		StepID:       stepID,
		Phase:        phase,
		At:           at,
		SourceTrack:  sourceTrack,
		NoteCount:    len(notes),
		RelativePath: SnapItemsDirName + "/" + snapshotID + ".json",
	}
	item := SnapItem{
		SchemaVersion: SnapshotSchemaVersion,
		SnapshotID:    row.SnapshotID,
		Notes:         append([]SnapNote(nil), notes...),
		Meta:          SnapMeta{StepID: stepID, Phase: phase, At: at, SourceTrack: sourceTrack},
	}
	payload, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return SnapIndexRow{}, fmt.Errorf("lessonrun: snapshot item marshal: %w", err)
	}
	payload = append(payload, '\n')
	sum := sha256.Sum256(payload)
	row.ContentSHA256 = hex.EncodeToString(sum[:])
	if err := writeFileAtomic(s.itemPath(row.SnapshotID), payload, 0o600); err != nil {
		return SnapIndexRow{}, fmt.Errorf("lessonrun: snapshot item write: %w", err)
	}
	idx.Items = append(idx.Items, row)
	idx.NextSeq++
	idx.SchemaVersion = SnapshotSchemaVersion
	idx.ProjectUUID = s.projectUUID
	indexData, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return SnapIndexRow{}, fmt.Errorf("lessonrun: snapshot index marshal: %w", err)
	}
	if err := writeFileAtomic(s.indexPath(), append(indexData, '\n'), 0o600); err != nil {
		return SnapIndexRow{}, fmt.Errorf("lessonrun: snapshot index write: %w", err)
	}
	return row, nil
}

// List 列快照（stepID 为空=全部；按 seq 升序稳定输出）。
func (s *SnapshotStore) List(stepID string) ([]SnapIndexRow, error) {
	idx, err := s.loadIndex()
	if err != nil {
		return nil, err
	}
	out := make([]SnapIndexRow, 0, len(idx.Items))
	for _, row := range idx.Items {
		if stepID != "" && row.StepID != stepID {
			continue
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}

// ErrSnapshotMissing 是 item 文件缺失（A9 如实披露，不静默）。
var ErrSnapshotMissing = errors.New("lessonrun: snapshot item missing")

// Load 读一份快照（索引行+item；item 丢失 → ErrSnapshotMissing）。
func (s *SnapshotStore) Load(snapshotID string) (SnapIndexRow, SnapItem, error) {
	idx, err := s.loadIndex()
	if err != nil {
		return SnapIndexRow{}, SnapItem{}, err
	}
	row, ok := func() (SnapIndexRow, bool) {
		for _, r := range idx.Items {
			if r.SnapshotID == snapshotID {
				return r, true
			}
		}
		return SnapIndexRow{}, false
	}()
	if !ok {
		return SnapIndexRow{}, SnapItem{}, errf(ErrCodeSnapshotMissing, "snapshot %q not in index", snapshotID)
	}
	data, err := os.ReadFile(s.itemPath(snapshotID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return row, SnapItem{}, fmt.Errorf("%w: %s", ErrSnapshotMissing, snapshotID)
		}
		return row, SnapItem{}, fmt.Errorf("lessonrun: snapshot item read: %w", err)
	}
	var item SnapItem
	if err := json.Unmarshal(data, &item); err != nil {
		return row, SnapItem{}, fmt.Errorf("lessonrun: snapshot item unmarshal: %w", err)
	}
	return row, item, nil
}
