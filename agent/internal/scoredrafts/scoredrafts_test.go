package scoredrafts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"vit-daw-agent/internal/projectstore"
)

const testProjectUUID = "proj-uuid-449"

func newTestStore(t *testing.T) *Store {
	t.Helper()
	agentRoot := filepath.Join(t.TempDir(), ".vit_agent", testProjectUUID)
	return New(RootForAgentStore(agentRoot), testProjectUUID)
}

func testSpec(noteCount int, containerBeats float64) DraftSpec {
	return DraftSpec{
		DisplayName:          "theme draft",
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: containerBeats,
		NoteCount:            noteCount,
		SourceNote:           "score workbench",
	}
}

func hashHex(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

type smfNote struct {
	pitch       byte
	velocity    byte
	startTick   uint32
	lengthTicks uint32
}

// vlq encodes an SMF variable-length quantity.
func vlq(value uint32) []byte {
	out := []byte{byte(value & 0x7F)}
	value >>= 7
	for value > 0 {
		out = append([]byte{byte(value&0x7F) | 0x80}, out...)
		value >>= 7
	}
	return out
}

// buildSMF assembles a minimal single-track SMF (format 0, division 480)
// with tempo / time-signature meta events and the given notes. Zero notes
// yields a legal rest-only payload (contract §3.5).
func buildSMF(t *testing.T, tempoMicros int, sigNumerator byte, sigDenPow byte, notes []smfNote) []byte {
	t.Helper()
	type event struct {
		tick  uint32
		order int
		bytes []byte
	}
	events := []event{
		{0, 0, []byte{0xFF, 0x51, 0x03, byte((tempoMicros >> 16) & 0xFF), byte((tempoMicros >> 8) & 0xFF), byte(tempoMicros & 0xFF)}},
		{0, 0, []byte{0xFF, 0x58, 0x04, sigNumerator, sigDenPow, 0x18, 0x08}},
	}
	for _, note := range notes {
		events = append(events,
			event{note.startTick, 1, []byte{0x90, note.pitch, note.velocity}},
			event{note.startTick + note.lengthTicks, 2, []byte{0x80, note.pitch, 0x00}},
		)
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].tick != events[j].tick {
			return events[i].tick < events[j].tick
		}
		return events[i].order < events[j].order
	})
	track := make([]byte, 0, 64)
	previous := uint32(0)
	for _, item := range events {
		track = append(track, vlq(item.tick-previous)...)
		track = append(track, item.bytes...)
		previous = item.tick
	}
	track = append(track, 0x00, 0xFF, 0x2F, 0x00)
	header := []byte{
		'M', 'T', 'h', 'd',
		0x00, 0x00, 0x00, 0x06,
		0x00, 0x00, // format 0
		0x00, 0x01, // one track
		0x01, 0xE0, // division 480 ticks per quarter note
	}
	payload := append(header, 'M', 'T', 'r', 'k')
	length := uint32(len(track))
	payload = append(payload,
		byte(length>>24), byte((length>>16)&0xFF), byte((length>>8)&0xFF), byte(length&0xFF))
	payload = append(payload, track...)
	return payload
}

// R1: creating a draft writes the payload and index with the full contract
// field set (assetID format, time signature, tempo, explicit container
// length, measured content hash).
func TestSaveCreatesPayloadAndIndexR1(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{
		{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480},
		{pitch: 0x40, velocity: 0x64, startTick: 480, lengthTicks: 480},
		{pitch: 0x43, velocity: 0x64, startTick: 960, lengthTicks: 480},
	})
	record, usage, err := store.SaveDraft(payload, testSpec(3, 8))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	if usage.HasOverLimit() {
		t.Fatalf("fresh store must not disclose over-limit: %+v", usage)
	}
	if !draftIDPattern.MatchString(record.AssetID) {
		t.Fatalf("asset id %q does not match stable id format", record.AssetID)
	}
	if record.RelativePath != "items/"+record.AssetID+".mid" {
		t.Fatalf("relative path %q deviates from canonical layout", record.RelativePath)
	}
	if record.ContentSHA256 != hashHex(payload) {
		t.Fatalf("content_sha256 %q != measured %q", record.ContentSHA256, hashHex(payload))
	}
	if record.ContainerLengthBeats != 8 {
		t.Fatalf("container_length_beats = %v, want explicit 8", record.ContainerLengthBeats)
	}
	if record.TimeSignature != (TimeSignature{Numerator: 4, Denominator: 4}) || record.TempoBPM != 120 || record.NoteCount != 3 {
		t.Fatalf("manifest snapshot fields wrong: %+v", record)
	}
	payloadStat, err := os.Stat(filepath.Join(store.Root, "items", record.AssetID+".mid"))
	if err != nil {
		t.Fatalf("payload file missing: %v", err)
	}
	if payloadStat.Size() != int64(len(payload)) {
		t.Fatalf("payload size %d != %d", payloadStat.Size(), len(payload))
	}
	indexData, err := os.ReadFile(filepath.Join(store.Root, IndexFileName))
	if err != nil {
		t.Fatalf("index.json missing: %v", err)
	}
	if !bytes.Contains(indexData, []byte(`"project_uuid"`)) {
		t.Fatalf("index.json must carry the rebind-rewrite key project_uuid")
	}
	var index DraftIndex
	if err := json.Unmarshal(indexData, &index); err != nil {
		t.Fatalf("index.json not valid JSON: %v", err)
	}
	if index.SchemaVersion != IndexSchemaVersion || len(index.Drafts) != 1 {
		t.Fatalf("index schema/rows wrong: %+v", index)
	}
}

// R2: reopening with a fresh store handle preserves identity and geometry,
// and every entry verifies present.
func TestReopenPreservesIdentityAndGeometryR2(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{
		{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 960},
	})
	saved, _, err := store.SaveDraft(payload, testSpec(1, 6))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	reopened := newTestStore(t)
	// Point the fresh handle at the same root as the original store.
	reopened.Root = store.Root
	index, err := reopened.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex: %v", err)
	}
	if len(index.Drafts) != 1 || index.Drafts[0].AssetID != saved.AssetID {
		t.Fatalf("identity lost on reopen: %+v", index.Drafts)
	}
	entry := index.Drafts[0]
	if entry.ContainerLengthBeats != 6 || entry.TimeSignature != (TimeSignature{Numerator: 4, Denominator: 4}) || entry.TempoBPM != 120 {
		t.Fatalf("geometry lost on reopen: %+v", entry)
	}
	results, usage, err := reopened.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(results) != 1 || results[0].State != StatePresent {
		t.Fatalf("verify state wrong: %+v", results)
	}
	if len(results[0].Divergences) != 0 || results[0].SMFParseError != "" {
		t.Fatalf("clean draft disclosed divergences: %+v", results[0])
	}
	if usage.DraftCount != 1 {
		t.Fatalf("usage count = %d, want 1", usage.DraftCount)
	}
}

// R3: editing keeps the immutable asset id, updates the hash, and stores the
// explicit container length verbatim — never max(lastNoteEnd, 4).
func TestEditKeepsAssetIDAndExplicitContainerR3(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{
		{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480},
		{pitch: 0x40, velocity: 0x64, startTick: 480, lengthTicks: 480},
	})
	saved, _, err := store.SaveDraft(payload, testSpec(2, 8))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	// Edited payload: notes reach beat 12 (5760 ticks), but the explicit
	// container length 12 must be stored as given — and a second save with a
	// container below the note end must not be clamped either.
	edited := buildSMF(t, 500000, 4, 2, []smfNote{
		{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480},
		{pitch: 0x40, velocity: 0x64, startTick: 480, lengthTicks: 480},
		{pitch: 0x45, velocity: 0x64, startTick: 960, lengthTicks: 4800},
	})
	updated, _, err := store.SaveDraft(edited, DraftSpec{
		AssetID:              saved.AssetID,
		DisplayName:          "theme draft",
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: 12,
		NoteCount:            3,
	})
	if err != nil {
		t.Fatalf("SaveDraft edit: %v", err)
	}
	if updated.AssetID != saved.AssetID {
		t.Fatalf("asset id changed on edit: %q -> %q", saved.AssetID, updated.AssetID)
	}
	if updated.ContentSHA256 != hashHex(edited) || updated.ContentSHA256 == saved.ContentSHA256 {
		t.Fatalf("content hash not refreshed on edit")
	}
	if updated.ContainerLengthBeats != 12 {
		t.Fatalf("container length rewritten to %v, want verbatim 12", updated.ContainerLengthBeats)
	}
	// Sub-note-end container is stored verbatim (no max(noteEnd, 4)).
	short, _, err := store.SaveDraft(edited, DraftSpec{
		AssetID:              saved.AssetID,
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: 0.5,
		NoteCount:            3,
	})
	if err != nil {
		t.Fatalf("SaveDraft short container: %v", err)
	}
	if short.ContainerLengthBeats != 0.5 {
		t.Fatalf("sub-note-end container rewritten to %v, want verbatim 0.5", short.ContainerLengthBeats)
	}
	reopened := New(store.Root, testProjectUUID)
	results, _, err := reopened.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(results) != 1 || results[0].State != StatePresent || results[0].ContentSHA256 != hashHex(edited) {
		t.Fatalf("reopen after edit wrong: %+v", results)
	}
	if results[0].ContainerLengthBeats != 0.5 {
		t.Fatalf("reopen container = %v, want verbatim 0.5", results[0].ContainerLengthBeats)
	}
}

// R4: a zero-note draft with positive container length is a legal rest draft
// that round-trips and parses as a valid SMF with zero note-ons.
func TestRestDraftRoundTripR4(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, nil)
	record, _, err := store.SaveDraft(payload, testSpec(0, 4))
	if err != nil {
		t.Fatalf("SaveDraft rest: %v", err)
	}
	if record.NoteCount != 0 || record.ContainerLengthBeats != 4 {
		t.Fatalf("rest draft manifest wrong: %+v", record)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("verify result count = %d", len(results))
	}
	rest := results[0]
	if rest.State != StatePresent {
		t.Fatalf("rest draft state = %s, want present", rest.State)
	}
	if rest.SMFParseError != "" {
		t.Fatalf("rest payload failed SMF parse: %s", rest.SMFParseError)
	}
	for _, divergence := range rest.Divergences {
		if strings.Contains(divergence, "note count") {
			t.Fatalf("zero-note payload disclosed note divergence: %s", divergence)
		}
	}
}

// R8: opening a project without score_drafts presents an empty library,
// creates no files, and raises no migration errors.
func TestOldProjectEmptyLibraryNoFilesR8(t *testing.T) {
	store := newTestStore(t)
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex on old project: %v", err)
	}
	if index.SchemaVersion != IndexSchemaVersion || len(index.Drafts) != 0 {
		t.Fatalf("empty library wrong: %+v", index)
	}
	results, usage, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify on old project: %v", err)
	}
	if len(results) != 0 || usage.DraftCount != 0 {
		t.Fatalf("empty library verify wrong: results=%d usage=%+v", len(results), usage)
	}
	if _, err := os.Stat(store.Root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("score_drafts directory must not be created on read-only open (stat err=%v)", err)
	}
	payload := buildSMF(t, 500000, 4, 2, nil)
	if _, _, err := store.SaveDraft(payload, testSpec(0, 4)); err != nil {
		t.Fatalf("first write after lazy ensure: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.Root, ItemsDirName)); err != nil {
		t.Fatalf("items directory must exist after first write: %v", err)
	}
}

// R9: a manually deleted payload is disclosed as missing; the other entries
// stay present and the index row is not silently removed.
func TestMissingPayloadDisclosedR9(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	first, _, err := store.SaveDraft(payload, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft first: %v", err)
	}
	if _, _, err := store.SaveDraft(buildSMF(t, 500000, 4, 2, nil), testSpec(0, 4)); err != nil {
		t.Fatalf("SaveDraft second: %v", err)
	}
	if err := os.Remove(filepath.Join(store.Root, "items", first.AssetID+".mid")); err != nil {
		t.Fatalf("remove payload: %v", err)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	states := map[string]IntegrityState{}
	for _, result := range results {
		states[result.AssetID] = result.State
		if result.AssetID == first.AssetID {
			found := false
			for _, divergence := range result.Divergences {
				if strings.Contains(divergence, "missing") {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing payload not disclosed: %+v", result.Divergences)
			}
		}
	}
	if states[first.AssetID] != StateMissing {
		t.Fatalf("deleted draft state = %s, want missing", states[first.AssetID])
	}
	for _, result := range results {
		if result.AssetID != first.AssetID && result.State != StatePresent {
			t.Fatalf("survivor draft state = %s, want present", result.State)
		}
	}
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex after missing: %v", err)
	}
	if len(index.Drafts) != 2 {
		t.Fatalf("index rows silently removed: %d rows, want 2", len(index.Drafts))
	}
}

// R10: a tampered payload byte stream is disclosed as integrity_mismatch;
// the index hash is never silently replaced.
func TestTamperedPayloadIntegrityMismatchR10(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	saved, _, err := store.SaveDraft(payload, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	payloadPath := filepath.Join(store.Root, "items", saved.AssetID+".mid")
	tampered := append([]byte{}, payload...)
	tampered[len(tampered)-1] ^= 0xFF
	if err := os.WriteFile(payloadPath, tampered, 0o600); err != nil {
		t.Fatalf("tamper payload: %v", err)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(results) != 1 || results[0].State != StateMismatch {
		t.Fatalf("tampered draft state wrong: %+v", results)
	}
	disclosed := false
	for _, divergence := range results[0].Divergences {
		if strings.Contains(divergence, "hash mismatch") {
			disclosed = true
		}
	}
	if !disclosed {
		t.Fatalf("integrity mismatch not disclosed: %+v", results[0].Divergences)
	}
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex: %v", err)
	}
	if index.Drafts[0].ContentSHA256 != saved.ContentSHA256 {
		t.Fatalf("index hash silently replaced: %q", index.Drafts[0].ContentSHA256)
	}
}

// R11: an unknown index schema_version fails closed on read and write; the
// original file bytes remain untouched after the refused write.
func TestUnsupportedSchemaFailClosedR11(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	if _, _, err := store.SaveDraft(payload, testSpec(1, 4)); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	indexPath := filepath.Join(store.Root, IndexFileName)
	original, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	mutated := bytes.Replace(original, []byte(IndexSchemaVersion), []byte("vit_score_drafts.v9"), 1)
	if bytes.Equal(mutated, original) {
		t.Fatalf("schema replacement did not change bytes")
	}
	if err := os.WriteFile(indexPath, mutated, 0o600); err != nil {
		t.Fatalf("write mutated index: %v", err)
	}
	if _, err := store.LoadIndex(); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("read must fail closed, got %v", err)
	}
	if _, _, err := store.SaveDraft(payload, testSpec(1, 4)); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("write must refuse, got %v", err)
	}
	afterWrite, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read index after refused write: %v", err)
	}
	if !bytes.Equal(mutated, afterWrite) {
		t.Fatalf("refused write must leave original bytes untouched")
	}
}

// R12: an entry carrying unknown future-version fields is kept, disclosed,
// flagged as promotion-blocked, and remains loadable.
func TestUnknownEntryFieldsKeptAndPromotionBlockedR12(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	saved, _, err := store.SaveDraft(payload, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	indexPath := filepath.Join(store.Root, IndexFileName)
	data, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("unmarshal index: %v", err)
	}
	drafts, _ := document["drafts"].([]any)
	if len(drafts) != 1 {
		t.Fatalf("unexpected drafts array: %v", document["drafts"])
	}
	entry, _ := drafts[0].(map[string]any)
	entry["draft_state"] = "archived" // simulated future-version enum
	mutated, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		t.Fatalf("marshal mutated index: %v", err)
	}
	if err := os.WriteFile(indexPath, mutated, 0o600); err != nil {
		t.Fatalf("write mutated index: %v", err)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("unknown entry fields must not reject the read: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("entry must be kept, got %d results", len(results))
	}
	if !results[0].UnknownFields || !results[0].PromotionBlocked() {
		t.Fatalf("unknown-fields entry not flagged: %+v", results[0].DraftRecord)
	}
	disclosed := false
	for _, divergence := range results[0].Divergences {
		if strings.Contains(divergence, "newer schema version") {
			disclosed = true
		}
	}
	if !disclosed {
		t.Fatalf("unknown fields not disclosed: %+v", results[0].Divergences)
	}
	loaded, _, err := store.LoadPayload(saved.AssetID)
	if err != nil {
		t.Fatalf("LoadPayload on unknown-fields entry: %v", err)
	}
	if !bytes.Equal(loaded, payload) {
		t.Fatalf("payload of unknown-fields entry altered")
	}
}

// R16: sequential saves keep the unique key invariant — an edited draft does
// not duplicate its row, reopen stays fully present, distinct drafts append.
func TestSequentialSavesIdempotentUniqueKeyR16(t *testing.T) {
	store := newTestStore(t)
	payloadA := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	payloadB := buildSMF(t, 400000, 4, 2, []smfNote{{pitch: 0x40, velocity: 0x64, startTick: 0, lengthTicks: 960}})
	saved, _, err := store.SaveDraft(payloadA, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft A: %v", err)
	}
	if _, _, err := store.SaveDraft(payloadB, DraftSpec{
		AssetID:              saved.AssetID,
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: 4,
		NoteCount:            1,
	}); err != nil {
		t.Fatalf("SaveDraft A edit: %v", err)
	}
	if _, _, err := store.SaveDraft(payloadA, testSpec(1, 8)); err != nil {
		t.Fatalf("SaveDraft B: %v", err)
	}
	index, err := store.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex: %v", err)
	}
	if len(index.Drafts) != 2 {
		t.Fatalf("index rows = %d, want 2 (no duplicates)", len(index.Drafts))
	}
	seen := map[string]bool{}
	for _, record := range index.Drafts {
		if seen[record.AssetID] {
			t.Fatalf("duplicate asset id %q in index", record.AssetID)
		}
		seen[record.AssetID] = true
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	for _, result := range results {
		if result.State != StatePresent {
			t.Fatalf("reopen after sequential saves state = %s", result.State)
		}
	}
	// The edited entry must carry the second payload's hash.
	if results[0].AssetID == saved.AssetID && results[1].AssetID == saved.AssetID {
		t.Fatalf("unexpected draft arrangement")
	}
	for _, result := range results {
		if result.AssetID == saved.AssetID && result.ContentSHA256 != hashHex(payloadB) {
			t.Fatalf("edited entry kept stale hash: %q", result.ContentSHA256)
		}
	}
}

// Ruling T7: over-limit usage is disclosed with concrete values; writes are
// never rejected.
func TestSoftLimitDisclosureNotRejection(t *testing.T) {
	store := newTestStore(t)
	index := DraftIndex{SchemaVersion: IndexSchemaVersion, ProjectUUID: testProjectUUID}
	for i := 0; i < SoftMaxDraftCount+1; i++ {
		id := fmt.Sprintf("%s%016x", DraftIDPrefix, i)
		index.Drafts = append(index.Drafts, DraftRecord{
			AssetID:              id,
			RelativePath:         payloadRelativePath(id),
			ContentSHA256:        strings.Repeat("ab", 32),
			SizeBytes:            100 * 1024,
			TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
			TempoBPM:             120,
			ContainerLengthBeats: 4,
		})
	}
	if err := store.writeIndex(index); err != nil {
		t.Fatalf("seed over-limit index: %v", err)
	}
	usage, err := store.Usage()
	if err != nil {
		t.Fatalf("Usage: %v", err)
	}
	if !usage.CountOver || !usage.BytesOver {
		t.Fatalf("over-limit not disclosed: %+v", usage)
	}
	if usage.DraftCount != SoftMaxDraftCount+1 || usage.Detail == "" {
		t.Fatalf("usage disclosure incomplete: %+v", usage)
	}
	payload := buildSMF(t, 500000, 4, 2, nil)
	record, overLimitUsage, err := store.SaveDraft(payload, testSpec(0, 4))
	if err != nil {
		t.Fatalf("SaveDraft must not be rejected by soft limit: %v", err)
	}
	if !overLimitUsage.HasOverLimit() {
		t.Fatalf("post-write usage must disclose over-limit: %+v", overLimitUsage)
	}
	if !draftIDPattern.MatchString(record.AssetID) {
		t.Fatalf("write under over-limit produced invalid id %q", record.AssetID)
	}
}

// Negative cases for the escape guard: every hostile reference must be
// rejected, and a tampered index with an escape relative_path must never be
// followed outside the store root.
func TestPathEscapeNegativeCases(t *testing.T) {
	store := newTestStore(t)
	hostile := []string{
		"items/../index.json",
		"../outside.mid",
		"..\\outside.mid",
		"C:/temp/evil.mid",
		"\\evil.mid",
		"items/sub/../../evil.mid",
		"items//evil.mid",
		"./evil.mid",
		"items/draft_0123456789abcdef.mid:ads",
		"items/",
		"",
	}
	for _, candidate := range hostile {
		if _, err := store.resolveInRoot(candidate); err == nil {
			t.Fatalf("escape guard accepted %q", candidate)
		}
	}
	if _, err := store.resolveInRoot(payloadRelativePath("draft_0123456789abcdef")); err != nil {
		t.Fatalf("canonical layout must resolve: %v", err)
	}
	for _, badID := range []string{"", "art_0123456789abcdef", "draft_0123456789ABCDE", "draft_ZZ", "draft_0123456789abcdefg"} {
		if _, _, err := store.LoadPayload(badID); !errors.Is(err, ErrInvalidDraftID) {
			t.Fatalf("LoadPayload(%q) must fail with ErrInvalidDraftID, got %v", badID, err)
		}
	}
	// Tampered index referencing outside the root: verify refuses to follow
	// the escape and classifies the entry without reading foreign paths.
	if err := store.Ensure(); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	tampered := DraftIndex{
		SchemaVersion: IndexSchemaVersion,
		ProjectUUID:   testProjectUUID,
		Drafts: []DraftRecord{{
			AssetID:              "draft_0000000000000042",
			RelativePath:         "../../../escape_target.mid",
			ContentSHA256:        hashHex([]byte("anything")),
			TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
			TempoBPM:             120,
			ContainerLengthBeats: 4,
		}},
	}
	if err := store.writeIndex(tampered); err != nil {
		t.Fatalf("write tampered index: %v", err)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify must not fail hard on tampered path: %v", err)
	}
	if len(results) != 1 || results[0].State != StateMissing {
		t.Fatalf("escape entry classification wrong: %+v", results)
	}
	if len(results[0].Divergences) == 0 {
		t.Fatalf("escape entry must disclose divergence")
	}
}

// Contract §3.3: the index project_uuid self-check fails closed when the
// active store identity disagrees (no guessing).
func TestProjectIdentityMismatchFailClosed(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, nil)
	if _, _, err := store.SaveDraft(payload, testSpec(0, 4)); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	other := New(store.Root, "proj-uuid-other")
	if _, err := other.LoadIndex(); !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("identity mismatch must fail closed, got %v", err)
	}
}

// Contract §3.4: SMF meta disagreement with the authoritative manifest is
// disclosed, never silently resolved; a broken payload is fail-honest.
func TestSMFMetaDivergenceDisclosure(t *testing.T) {
	store := newTestStore(t)
	// Manifest says 4/4 @ 120 bpm with 1 note, payload encodes 3/4 @ ~60 bpm
	// with no notes at all.
	payload := buildSMF(t, 1000000, 3, 2, nil)
	spec := DraftSpec{
		DisplayName:          "divergent",
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: 4,
		NoteCount:            1,
	}
	if _, _, err := store.SaveDraft(payload, spec); err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	results, _, err := store.Verify()
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	divergences := strings.Join(results[0].Divergences, "; ")
	for _, expected := range []string{"time signature divergence", "tempo divergence", "note count divergence"} {
		if !strings.Contains(divergences, expected) {
			t.Fatalf("missing disclosure %q in: %s", expected, divergences)
		}
	}
	// Non-SMF bytes with a matching hash: state stays present (hash is the
	// integrity authority), parse failure is disclosed fail-honest.
	broken := []byte("this is not a MIDI file at all")
	brokenSpec := testSpec(0, 4)
	brokenSpec.DisplayName = "broken"
	if _, _, err := store.SaveDraft(broken, brokenSpec); err != nil {
		t.Fatalf("SaveDraft broken: %v", err)
	}
	results, _, err = store.Verify()
	if err != nil {
		t.Fatalf("Verify after broken: %v", err)
	}
	foundBroken := false
	for _, result := range results {
		if result.ContentSHA256 == hashHex(broken) {
			foundBroken = true
			if result.State != StatePresent {
				t.Fatalf("hash-valid broken payload must stay present, got %s", result.State)
			}
			if result.SMFParseError == "" {
				t.Fatalf("broken payload must disclose parse failure")
			}
		}
	}
	if !foundBroken {
		t.Fatalf("broken payload entry missing from results")
	}
}

// Contract §3.2/§3.6 premise check: projectstore.ForkAgentStore carries the
// score_drafts tree, rebinds index project_uuid to the target UUID, keeps
// asset ids and payload bytes, and records the origin UUID. This test only
// exercises existing projectstore machinery; if it ever fails, the contract
// premise is broken and the card stops.
func TestForkAgentStoreCarriesScoreDrafts(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	sourceUUID, targetUUID := "proj-src-449", "proj-dst-449"
	// The V2 agent store root lives beside the project FILE (projectstore
	// Resolve uses filepath.Dir of the project path), so pass a project file
	// inside the isolated temp dir.
	sourceProject := filepath.Join(sourceDir, "song.vit")
	targetProject := filepath.Join(targetDir, "song.vit")
	if _, _, err := projectstore.Ensure(sourceProject, sourceUUID); err != nil {
		t.Fatalf("Ensure source: %v", err)
	}
	sourceRoots, err := projectstore.Resolve(sourceProject, sourceUUID)
	if err != nil {
		t.Fatalf("Resolve source: %v", err)
	}
	if !strings.HasPrefix(sourceRoots.Agent, sourceDir) {
		t.Fatalf("agent store escaped the isolated temp dir: %s", sourceRoots.Agent)
	}
	source := New(RootForAgentStore(sourceRoots.Agent), sourceUUID)
	payloadA := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	payloadB := buildSMF(t, 400000, 4, 2, nil)
	draftA, _, err := source.SaveDraft(payloadA, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft A: %v", err)
	}
	draftB, _, err := source.SaveDraft(payloadB, testSpec(0, 8))
	if err != nil {
		t.Fatalf("SaveDraft B: %v", err)
	}
	targetAgent, err := projectstore.ForkAgentStore(sourceProject, sourceUUID, targetProject, targetUUID)
	if err != nil {
		t.Fatalf("ForkAgentStore: %v", err)
	}
	if !strings.HasPrefix(targetAgent, targetDir) {
		t.Fatalf("forked store escaped the isolated temp dir: %s", targetAgent)
	}
	target := New(RootForAgentStore(targetAgent), targetUUID)
	index, err := target.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex on forked store: %v", err)
	}
	if index.ProjectUUID != targetUUID {
		t.Fatalf("forked index project_uuid = %q, want rebinding to %q", index.ProjectUUID, targetUUID)
	}
	if len(index.Drafts) != 2 {
		t.Fatalf("forked drafts = %d, want 2", len(index.Drafts))
	}
	ids := map[string]string{}
	for _, record := range index.Drafts {
		ids[record.AssetID] = record.RelativePath
	}
	if _, ok := ids[draftA.AssetID]; !ok {
		t.Fatalf("forked index lost asset id %q", draftA.AssetID)
	}
	if _, ok := ids[draftB.AssetID]; !ok {
		t.Fatalf("forked index lost asset id %q", draftB.AssetID)
	}
	carried, _, err := target.LoadPayload(draftA.AssetID)
	if err != nil {
		t.Fatalf("LoadPayload on forked store: %v", err)
	}
	if !bytes.Equal(carried, payloadA) {
		t.Fatalf("forked payload bytes differ from source")
	}
	targetRoots, err := projectstore.Resolve(targetProject, targetUUID)
	if err != nil {
		t.Fatalf("Resolve target: %v", err)
	}
	manifest, err := projectstore.Load(targetRoots)
	if err != nil {
		t.Fatalf("Load manifest: %v", err)
	}
	if manifest.OriginProjectUUID != sourceUUID {
		t.Fatalf("OriginProjectUUID = %q, want source %q", manifest.OriginProjectUUID, sourceUUID)
	}
	results, _, err := target.Verify()
	if err != nil {
		t.Fatalf("Verify on forked store: %v", err)
	}
	for _, result := range results {
		if result.State != StatePresent {
			t.Fatalf("forked draft state = %s, want present", result.State)
		}
	}
}

// Contract §3.6 premise check: relocating the whole project directory keeps
// relative references intact after rebindRelocatedStore, and no absolute
// path leaks into the index.
func TestRelocatedStoreRelativeReferencesHold(t *testing.T) {
	sourceDir := t.TempDir()
	projectFile := filepath.Join(sourceDir, "song.vit")
	if _, _, err := projectstore.Ensure(projectFile, testProjectUUID); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	roots, err := projectstore.Resolve(projectFile, testProjectUUID)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !strings.HasPrefix(roots.Agent, sourceDir) {
		t.Fatalf("agent store escaped the isolated temp dir: %s", roots.Agent)
	}
	store := New(RootForAgentStore(roots.Agent), testProjectUUID)
	payload := buildSMF(t, 500000, 4, 2, []smfNote{{pitch: 0x3C, velocity: 0x64, startTick: 0, lengthTicks: 480}})
	saved, _, err := store.SaveDraft(payload, testSpec(1, 4))
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	movedDir := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(sourceDir, movedDir); err != nil {
		t.Fatalf("rename project dir: %v", err)
	}
	relocatedRoots, _, err := projectstore.Ensure(filepath.Join(movedDir, "song.vit"), testProjectUUID)
	if err != nil {
		t.Fatalf("Ensure after relocation: %v", err)
	}
	if !strings.HasPrefix(relocatedRoots.Agent, movedDir) {
		t.Fatalf("relocated store escaped the moved dir: %s", relocatedRoots.Agent)
	}
	relocated := New(RootForAgentStore(relocatedRoots.Agent), testProjectUUID)
	index, err := relocated.LoadIndex()
	if err != nil {
		t.Fatalf("LoadIndex after relocation: %v", err)
	}
	if len(index.Drafts) != 1 || index.Drafts[0].AssetID != saved.AssetID {
		t.Fatalf("relocated index wrong: %+v", index.Drafts)
	}
	if index.Drafts[0].RelativePath != "items/"+saved.AssetID+".mid" {
		t.Fatalf("relative reference broken after relocation: %q", index.Drafts[0].RelativePath)
	}
	results, _, err := relocated.Verify()
	if err != nil {
		t.Fatalf("Verify after relocation: %v", err)
	}
	if len(results) != 1 || results[0].State != StatePresent {
		t.Fatalf("relocated draft state wrong: %+v", results)
	}
	raw, err := os.ReadFile(filepath.Join(relocated.Root, IndexFileName))
	if err != nil {
		t.Fatalf("read relocated index: %v", err)
	}
	lower := strings.ToLower(string(raw))
	if strings.Contains(lower, strings.ToLower(sourceDir)) || strings.Contains(lower, strings.ToLower(movedDir)) {
		t.Fatalf("index leaks absolute paths after relocation")
	}
}

// Spec validation guardrails (v1 constraints, contract §3.4).
func TestValidateSpecConstraints(t *testing.T) {
	store := newTestStore(t)
	payload := buildSMF(t, 500000, 4, 2, nil)
	cases := []struct {
		name string
		spec DraftSpec
	}{
		{"denominator not 4", DraftSpec{TimeSignature: TimeSignature{Numerator: 4, Denominator: 8}, TempoBPM: 120, ContainerLengthBeats: 4}},
		{"zero numerator", DraftSpec{TimeSignature: TimeSignature{Numerator: 0, Denominator: 4}, TempoBPM: 120, ContainerLengthBeats: 4}},
		{"zero tempo", DraftSpec{TimeSignature: TimeSignature{Numerator: 4, Denominator: 4}, TempoBPM: 0, ContainerLengthBeats: 4}},
		{"negative container", DraftSpec{TimeSignature: TimeSignature{Numerator: 4, Denominator: 4}, TempoBPM: 120, ContainerLengthBeats: -1}},
		{"negative note count", DraftSpec{TimeSignature: TimeSignature{Numerator: 4, Denominator: 4}, TempoBPM: 120, ContainerLengthBeats: 4, NoteCount: -1}},
	}
	for _, testCase := range cases {
		if _, _, err := store.SaveDraft(payload, testCase.spec); !errors.Is(err, ErrInvalidSpec) {
			t.Fatalf("%s: expected ErrInvalidSpec, got %v", testCase.name, err)
		}
	}
	if _, _, err := store.SaveDraft(nil, testSpec(0, 4)); err == nil {
		t.Fatalf("empty payload must be rejected")
	}
	if _, _, err := store.SaveDraft(payload, DraftSpec{AssetID: "draft_bogus", TimeSignature: TimeSignature{Numerator: 4, Denominator: 4}, TempoBPM: 120, ContainerLengthBeats: 4}); !errors.Is(err, ErrInvalidDraftID) {
		t.Fatalf("bogus asset id must fail, got %v", err)
	}
	if _, _, err := store.SaveDraft(payload, DraftSpec{
		AssetID:              "draft_ffffffffffffffff",
		TimeSignature:        TimeSignature{Numerator: 4, Denominator: 4},
		TempoBPM:             120,
		ContainerLengthBeats: 4,
	}); !errors.Is(err, ErrDraftNotFound) {
		t.Fatalf("unknown asset id must fail with ErrDraftNotFound, got %v", err)
	}
}

// DeleteDraft removes exactly its row and payload; reopen stays consistent.
func TestDeleteDraftRemovesRowAndPayload(t *testing.T) {
	store := newTestStore(t)
	payloadA := buildSMF(t, 500000, 4, 2, nil)
	payloadB := buildSMF(t, 400000, 4, 2, nil)
	first, _, err := store.SaveDraft(payloadA, testSpec(0, 4))
	if err != nil {
		t.Fatalf("SaveDraft A: %v", err)
	}
	second, _, err := store.SaveDraft(payloadB, testSpec(0, 8))
	if err != nil {
		t.Fatalf("SaveDraft B: %v", err)
	}
	if _, err := store.DeleteDraft(first.AssetID); err != nil {
		t.Fatalf("DeleteDraft: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.Root, "items", first.AssetID+".mid")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("payload must be removed (stat err=%v)", err)
	}
	if _, _, err := store.LoadPayload(first.AssetID); !errors.Is(err, ErrDraftNotFound) {
		t.Fatalf("deleted draft must not load, got %v", err)
	}
	if _, _, err := store.LoadPayload(second.AssetID); err != nil {
		t.Fatalf("survivor must load: %v", err)
	}
	if _, err := store.DeleteDraft(first.AssetID); !errors.Is(err, ErrDraftNotFound) {
		t.Fatalf("double delete must report not found, got %v", err)
	}
}
