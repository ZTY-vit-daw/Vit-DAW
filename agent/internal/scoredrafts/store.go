package scoredrafts

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Sentinel errors exposed for caller-side failure classification.
var (
	// ErrUnsupportedSchema: index.json schema_version is not
	// vit_score_drafts.v1 — reads refuse to render, writes refuse to
	// overwrite (contract §3.8 fail-closed).
	ErrUnsupportedSchema = errors.New("scoredrafts: unsupported index schema_version")
	// ErrProjectMismatch: index project_uuid disagrees with the active store
	// identity — fail closed instead of guessing (contract §3.3).
	ErrProjectMismatch = errors.New("scoredrafts: index project identity mismatch")
	// ErrDraftNotFound: referenced asset id has no index row.
	ErrDraftNotFound = errors.New("scoredrafts: draft not found")
	// ErrPathEscape: a path reference resolves outside the store root.
	ErrPathEscape = errors.New("scoredrafts: draft path escapes store root")
	// ErrInvalidDraftID: asset id does not match the stable id format.
	ErrInvalidDraftID = errors.New("scoredrafts: invalid draft asset id")
	// ErrInvalidSpec: draft spec or payload violates v1 constraints.
	ErrInvalidSpec = errors.New("scoredrafts: invalid draft spec")
)

// draftIDPattern enforces the stable id format from contract §3.1:
// `draft_` + 16 lowercase hex chars, generated once, immutable afterwards.
var draftIDPattern = regexp.MustCompile(`^draft_[0-9a-f]{16}$`)

// Store addresses one project's score draft library inside the V2 agent
// store: `<project>/.vit_agent/<projectUUID>/score_drafts/` (ruling T1).
// Use RootForAgentStore plus New from the projectstore Roots.Agent value.
// Every storage path this package ever touches is derived internally from
// draft ids; callers never supply file paths.
type Store struct {
	Root        string
	ProjectUUID string
}

// RootForAgentStore maps a V2 agent store root (.vit_agent/<uuid>) onto its
// score_drafts subdirectory (contract §3.3).
func RootForAgentStore(agentStoreRoot string) string {
	return filepath.Join(agentStoreRoot, StoreDirName)
}

// New builds a store handle. It performs no filesystem work; missing
// directories stay lazy until the first write (contract §3.7).
func New(root, projectUUID string) *Store {
	return &Store{
		Root:        filepath.Clean(strings.TrimSpace(root)),
		ProjectUUID: strings.TrimSpace(projectUUID),
	}
}

// Ensure creates the store directory tree. Called only on the write path so
// opening an old project never materializes score_drafts files (§3.7).
func (s *Store) Ensure() error {
	return os.MkdirAll(filepath.Join(s.Root, ItemsDirName), 0o755)
}

// resolveInRoot joins a slash-separated store-root relative reference onto
// the store root and guarantees the result stays inside the root. This is
// the escape guard for every path leaving the index (contract §3.3: no
// absolute path fields, no traversal).
func (s *Store) resolveInRoot(relative string) (string, error) {
	relative = strings.TrimSpace(relative)
	if relative == "" {
		return "", fmt.Errorf("%w: empty relative path", ErrPathEscape)
	}
	if filepath.IsAbs(relative) || strings.HasPrefix(relative, "\\") || strings.Contains(relative, ":") {
		return "", fmt.Errorf("%w: absolute path %q", ErrPathEscape, relative)
	}
	slash := strings.ReplaceAll(relative, "\\", "/")
	for _, part := range strings.Split(slash, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("%w: bad segment in %q", ErrPathEscape, relative)
		}
	}
	joined := filepath.Join(s.Root, filepath.FromSlash(slash))
	cleanRel, err := filepath.Rel(s.Root, joined)
	if err != nil || filepath.IsAbs(cleanRel) || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q resolves outside store root", ErrPathEscape, relative)
	}
	return joined, nil
}

// payloadRelativePath is the one and only layout rule for payloads
// (contract §3.3: items/<assetID>.mid, slash separated).
func payloadRelativePath(assetID string) string {
	return ItemsDirName + "/" + assetID + ".mid"
}

func (s *Store) payloadPaths(assetID string) (absolute string, relative string, err error) {
	if !draftIDPattern.MatchString(assetID) {
		return "", "", fmt.Errorf("%w: %q", ErrInvalidDraftID, assetID)
	}
	relative = payloadRelativePath(assetID)
	absolute, err = s.resolveInRoot(relative)
	if err != nil {
		return "", "", err
	}
	return absolute, relative, nil
}

// LoadIndex reads index.json without creating anything. A missing index is
// an empty library (§3.7): no directory is created, no migration attempted,
// no error raised. An unsupported schema_version fails closed (§3.8).
func (s *Store) LoadIndex() (DraftIndex, error) {
	empty := DraftIndex{
		SchemaVersion: IndexSchemaVersion,
		ProjectUUID:   s.ProjectUUID,
		Drafts:        []DraftRecord{},
	}
	data, err := os.ReadFile(filepath.Join(s.Root, IndexFileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return DraftIndex{}, err
	}
	var parsed DraftIndex
	if err := json.Unmarshal(data, &parsed); err != nil {
		return DraftIndex{}, fmt.Errorf("scoredrafts: index.json is not valid JSON: %w", err)
	}
	if parsed.SchemaVersion != IndexSchemaVersion {
		return DraftIndex{}, fmt.Errorf("%w: got %q want %q", ErrUnsupportedSchema, parsed.SchemaVersion, IndexSchemaVersion)
	}
	if s.ProjectUUID != "" && strings.TrimSpace(parsed.ProjectUUID) != s.ProjectUUID {
		return DraftIndex{}, fmt.Errorf("%w: index %q != store %q", ErrProjectMismatch, parsed.ProjectUUID, s.ProjectUUID)
	}
	if parsed.Drafts == nil {
		parsed.Drafts = []DraftRecord{}
	}
	return parsed, nil
}

// SaveDraft writes a draft payload and updates the index atomically (§3.6).
// An empty spec.AssetID creates a new draft with a fresh immutable id; a
// non-empty id edits the existing entry in place, keeping its identity
// (§3.1/§3.2). The container length is stored verbatim — no
// max(lastNoteEnd, 4) derivation exists anywhere in this package (§3.4).
// Over-limit usage is disclosed, never rejected (ruling T7).
func (s *Store) SaveDraft(payload []byte, spec DraftSpec) (DraftRecord, SoftLimitUsage, error) {
	if err := validateSpec(spec); err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	if len(payload) == 0 {
		return DraftRecord{}, SoftLimitUsage{}, fmt.Errorf("%w: empty payload is not a valid SMF", ErrInvalidSpec)
	}
	if err := s.Ensure(); err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	index, err := s.LoadIndex()
	if err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	now := time.Now().UTC()
	record := DraftRecord{
		DisplayName:          spec.DisplayName,
		TimeSignature:        spec.TimeSignature,
		TempoBPM:             spec.TempoBPM,
		ContainerLengthBeats: spec.ContainerLengthBeats,
		NoteCount:            spec.NoteCount,
		SourceNote:           spec.SourceNote,
		UpdatedAt:            now,
	}
	position := -1
	if spec.AssetID != "" {
		if !draftIDPattern.MatchString(spec.AssetID) {
			return DraftRecord{}, SoftLimitUsage{}, fmt.Errorf("%w: %q", ErrInvalidDraftID, spec.AssetID)
		}
		for i := range index.Drafts {
			if index.Drafts[i].AssetID == spec.AssetID {
				position = i
				break
			}
		}
		if position < 0 {
			return DraftRecord{}, SoftLimitUsage{}, fmt.Errorf("%w: %q", ErrDraftNotFound, spec.AssetID)
		}
		// Identity survives edits (§3.1): id and creation time persist, the
		// unknown-fields flag persists so future-version entries stay
		// disclosed and promotion-refused upstream (§3.8). The integrity
		// marker clears because the payload is replaced and re-hashed.
		record.AssetID = spec.AssetID
		record.CreatedAt = index.Drafts[position].CreatedAt
		record.ArtifactID = index.Drafts[position].ArtifactID
		record.UnknownFields = index.Drafts[position].UnknownFields
	} else {
		id, err := newDraftID(&index)
		if err != nil {
			return DraftRecord{}, SoftLimitUsage{}, err
		}
		record.AssetID = id
		record.CreatedAt = now
	}
	absolutePath, relativePath, err := s.payloadPaths(record.AssetID)
	if err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	if err := writeFileAtomic(absolutePath, payload, 0o600); err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	sum := sha256.Sum256(payload)
	record.ContentSHA256 = hex.EncodeToString(sum[:])
	record.RelativePath = relativePath
	record.SizeBytes = int64(len(payload))
	if position >= 0 {
		index.Drafts[position] = record
	} else {
		index.Drafts = append(index.Drafts, record)
	}
	index.UpdatedAt = now
	if err := s.writeIndex(index); err != nil {
		return DraftRecord{}, SoftLimitUsage{}, err
	}
	return record, s.UsageFromIndex(index), nil
}

// LoadPayload returns the raw .mid bytes plus the manifest record for one
// draft id. A lost payload surfaces as os.ErrNotExist so callers classify
// missing states honestly (§3.6).
func (s *Store) LoadPayload(assetID string) ([]byte, DraftRecord, error) {
	if !draftIDPattern.MatchString(assetID) {
		return nil, DraftRecord{}, fmt.Errorf("%w: %q", ErrInvalidDraftID, assetID)
	}
	index, err := s.LoadIndex()
	if err != nil {
		return nil, DraftRecord{}, err
	}
	for _, record := range index.Drafts {
		if record.AssetID != assetID {
			continue
		}
		absolutePath, _, err := s.payloadPaths(assetID)
		if err != nil {
			return nil, record, err
		}
		data, err := os.ReadFile(absolutePath)
		if err != nil {
			return nil, record, err
		}
		return data, record, nil
	}
	return nil, DraftRecord{}, fmt.Errorf("%w: %q", ErrDraftNotFound, assetID)
}

// DeleteDraft removes one index row and its payload file. This is an
// explicit caller action; the reopen verification path never removes rows
// on its own (§3.6: missing payloads are disclosed, not deleted).
func (s *Store) DeleteDraft(assetID string) (DraftIndex, error) {
	if !draftIDPattern.MatchString(assetID) {
		return DraftIndex{}, fmt.Errorf("%w: %q", ErrInvalidDraftID, assetID)
	}
	index, err := s.LoadIndex()
	if err != nil {
		return DraftIndex{}, err
	}
	kept := index.Drafts[:0:0]
	found := false
	for _, record := range index.Drafts {
		if record.AssetID == assetID {
			found = true
			continue
		}
		kept = append(kept, record)
	}
	if !found {
		return DraftIndex{}, fmt.Errorf("%w: %q", ErrDraftNotFound, assetID)
	}
	index.Drafts = kept
	index.UpdatedAt = time.Now().UTC()
	absolutePath, _, err := s.payloadPaths(assetID)
	if err != nil {
		return DraftIndex{}, err
	}
	if err := os.Remove(absolutePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return DraftIndex{}, err
	}
	if err := s.writeIndex(index); err != nil {
		return DraftIndex{}, err
	}
	return index, nil
}

// writeIndex atomically persists index.json. Before the rename it refuses
// to overwrite a file carrying an unsupported schema version so a
// future-version index can never be downgraded silently (§3.8 fail-closed).
func (s *Store) writeIndex(index DraftIndex) error {
	index.SchemaVersion = IndexSchemaVersion
	if index.Drafts == nil {
		index.Drafts = []DraftRecord{}
	}
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	target := filepath.Join(s.Root, IndexFileName)
	if existing, readErr := os.ReadFile(target); readErr == nil {
		var probe struct {
			SchemaVersion string `json:"schema_version"`
		}
		if json.Unmarshal(existing, &probe) == nil && probe.SchemaVersion != "" && probe.SchemaVersion != IndexSchemaVersion {
			return fmt.Errorf("%w: refusing to overwrite index with schema %q", ErrUnsupportedSchema, probe.SchemaVersion)
		}
	}
	return writeFileAtomic(target, data, 0o600)
}

// UsageFromIndex discloses count/byte usage against the ruling T7 soft
// thresholds. Over-limit is a disclosure flag; nothing here rejects writes.
func (s *Store) UsageFromIndex(index DraftIndex) SoftLimitUsage {
	usage := SoftLimitUsage{DraftCount: len(index.Drafts)}
	for _, record := range index.Drafts {
		if record.SizeBytes > 0 {
			usage.TotalBytes += record.SizeBytes
		}
	}
	usage.CountOver = usage.DraftCount > SoftMaxDraftCount
	usage.BytesOver = usage.TotalBytes > SoftMaxTotalBytes
	if usage.HasOverLimit() {
		usage.Detail = fmt.Sprintf(
			"score draft soft limit exceeded (disclosure only, writes not rejected): %d/%d drafts, %d/%d bytes",
			usage.DraftCount, SoftMaxDraftCount, usage.TotalBytes, SoftMaxTotalBytes,
		)
	}
	return usage
}

// Usage is the convenience wrapper loading the index for a usage probe.
func (s *Store) Usage() (SoftLimitUsage, error) {
	index, err := s.LoadIndex()
	if err != nil {
		return SoftLimitUsage{}, err
	}
	return s.UsageFromIndex(index), nil
}

// newDraftID generates a fresh stable id (§3.1: crypto/rand, 16 lowercase
// hex chars) and checks the unique-key invariant against the current index
// (R16: assetID is the unique key; no duplicate rows).
func newDraftID(index *DraftIndex) (string, error) {
	for attempt := 0; attempt < 64; attempt++ {
		buffer := make([]byte, DraftIDHexLength/2)
		if _, err := rand.Read(buffer); err != nil {
			return "", fmt.Errorf("scoredrafts: generating draft id: %w", err)
		}
		candidate := DraftIDPrefix + hex.EncodeToString(buffer)
		if !indexContainsID(index, candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("scoredrafts: exhausted draft id generation")
}

func indexContainsID(index *DraftIndex, assetID string) bool {
	for i := range index.Drafts {
		if index.Drafts[i].AssetID == assetID {
			return true
		}
	}
	return false
}

// validateSpec enforces the v1 contract constraints (§3.4): denominator 4
// aligned with the score workbench, single positive tempo snapshot,
// non-negative explicit container length, non-negative note count.
func validateSpec(spec DraftSpec) error {
	if spec.TimeSignature.Numerator < 1 {
		return fmt.Errorf("%w: time signature numerator must be >= 1", ErrInvalidSpec)
	}
	if spec.TimeSignature.Denominator != 4 {
		return fmt.Errorf("%w: v1 time signature denominator must be 4, got %d", ErrInvalidSpec, spec.TimeSignature.Denominator)
	}
	if spec.TempoBPM <= 0 {
		return fmt.Errorf("%w: tempo_bpm snapshot must be > 0", ErrInvalidSpec)
	}
	if spec.ContainerLengthBeats < 0 {
		return fmt.Errorf("%w: container_length_beats must be >= 0", ErrInvalidSpec)
	}
	if spec.NoteCount < 0 {
		return fmt.Errorf("%w: note_count must be >= 0", ErrInvalidSpec)
	}
	if spec.AssetID != "" && !draftIDPattern.MatchString(spec.AssetID) {
		return fmt.Errorf("%w: asset id %q", ErrInvalidDraftID, spec.AssetID)
	}
	return nil
}

// writeFileAtomic mirrors the projectstore temp-file+rename pattern
// (contract §3.6 anchors projectstore.store.go writeFileAtomic): same
// directory temp file, write, close, rename over the target.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tempFile, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	temp := tempFile.Name()
	defer os.Remove(temp)
	if err := tempFile.Chmod(mode); err != nil {
		_ = tempFile.Close()
		return err
	}
	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
