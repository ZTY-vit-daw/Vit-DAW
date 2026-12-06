package lessonrun

// 527 LESSON-FINALVERSION-1 第二步：versions 面单测（契约 §1/§3/§4/§5）。
// 零栈红线：fake 渲染缝/假 wav 字节全在 t.TempDir()；零进程、零 LLM。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeVersions 是单版生成缝 fake（FIX-S19-YUE2-SINGLE-1）：GenerateSong 往
// OutputDir 写一份「wav」假体（>44 字节即可过在场/哈希面——引擎不解析 wav，
// 解析归渲染器）。
type fakeVersions struct {
	mu          sync.Mutex
	calls       int
	fail        bool          // true=生成失败（yue_generation_failed）
	blocked     chan struct{} // 非 nil=GenerateSong 阻塞直到 release/ctx 取消
	released    chan struct{}
	cancelAware bool
	notesAtCall int
}

func (f *fakeVersions) Identity() VersionTimbre {
	return VersionTimbre{Kind: VersionsTimbreYueKind, PresetID: VersionsYueProviderID, PresetName: "YuE2 fake"}
}

func writeFakeWav(dir, name string) (RenderedVersion, error) {
	path := filepath.Join(dir, name)
	data := make([]byte, 128)
	for i := range data {
		data[i] = byte(i)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return RenderedVersion{}, err
	}
	sum := sha256.Sum256(data)
	return RenderedVersion{NonSilent: true, DurationSeconds: 8, SHA256: hex.EncodeToString(sum[:]), AudioFilePath: path, PeakAbs: 1000, RMSAbs: 50}, nil
}

func (f *fakeVersions) GenerateSong(ctx context.Context, req SongRenderRequest) (RenderedVersion, error) {
	f.mu.Lock()
	f.calls++
	f.notesAtCall = len(req.Notes)
	f.mu.Unlock()
	if f.blocked != nil {
		select {
		case <-f.released:
		case <-ctx.Done():
			return RenderedVersion{}, ctx.Err()
		}
	}
	if f.fail {
		return RenderedVersion{}, &Error{Code: ErrCodeYueGenerationFailed, Message: "fake YuE2 generation failed"}
	}
	return writeFakeWav(req.OutputDir, "yue_generated.wav")
}

// versionsCourse：opening → s18（成曲源步，答题三 2/4 八小节）→ s19 → closing。
func versionsCourse() *CourseConfig {
	return &CourseConfig{LessonID: LessonIDUnit2, Steps: []StepConfig{
		{StepID: "s0_opening", Kind: KindOpening, Title: "开场"},
		{StepID: "s18_reference", Kind: KindPractice3Reference, Title: "实践三",
			AnswerTrack: "答题三", MeterNum: 2, MeterDen: 4, JudgeWindow: [2]float64{0, 16}, BeatsPerBar: 2},
		{StepID: "s19_versions", Kind: KindFinalVersions, Title: "成曲两版"},
		{StepID: "s20_closing", Kind: KindClosing, Title: "收局"},
	}}
}

// seedVersionsSession 直植 s19 active+versions 的会话状态（与真栈腿 fixture
// 注入同法——契约 §10；绕开驱动 s18 硬条件的无关复杂度）。
func seedVersionsSession(t *testing.T, path, uuid string) {
	t.Helper()
	root, err := agentRoot(path, uuid)
	if err != nil {
		t.Fatalf("agentRoot: %v", err)
	}
	st, err := NewSession(versionsCourse(), uuid, "", "2026-11-26T00:00:00Z")
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	for i := range st.Steps {
		switch st.Steps[i].StepID {
		case "s0_opening", "s18_reference":
			st.Steps[i].State = StepDone
			st.Steps[i].Result = ResultPassed
		case "s19_versions":
			st.Steps[i].State = StepActive
			st.Steps[i].Phase = PhaseVersions
		}
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
}

func newVersionsFixture(t *testing.T, notes []SnapNote) (*Engine, *fakeVersions, string, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "proj.vit")
	uuid := "versions-uuid-1"
	eng := NewEngine(Options{
		Course:      versionsCourse(),
		BankPath:    filepath.Join(pkgDir(t), "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(pkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &fakePresets{},
		TempoReader: &fakeTempo{bpm: 80, ok: true},
	})
	fv := &fakeVersions{released: make(chan struct{})}
	eng.SetNotesReader(&stubNotes{notes: notes})
	eng.SetVersionsRenderer(fv)
	return eng, fv, root, uuid
}

type stubNotes struct {
	notes []SnapNote
	err   error
}

func (s *stubNotes) AnswerTrackNotes(t PresetTarget, track string, window [2]float64) ([]SnapNote, error) {
	if s.err != nil {
		return nil, s.err
	}
	return append([]SnapNote(nil), s.notes...), nil
}

// toVersionsPhase：直植 s19 versions 相位会话（不经真实硬条件驱动）。
func toVersionsPhase(t *testing.T, eng *Engine, path, uuid string) {
	t.Helper()
	seedVersionsSession(t, path, uuid)
}

var versionsNotes = []SnapNote{
	{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 64},
	{Start: 4, Duration: 2, Pitch: 62}, {Start: 6, Duration: 2, Pitch: 67},
}

func TestVersionsPrepareRequiresVersionsPhase(t *testing.T) {
	eng, _, path, uuid := newVersionsFixture(t, versionsNotes)
	if _, err := eng.Start(path, uuid, ""); err != nil {
		t.Fatalf("start: %v", err)
	}
	// brief 相位（未点继续）→ not_active_step fail-closed（可操作文案）。
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("prepare in brief phase must fail")
	} else if lessonErr, ok := err.(*Error); !ok || lessonErr.Code != ErrCodeNotActiveStep {
		t.Fatalf("code = %v, want not_active_step", err)
	} else if !strings.Contains(lessonErr.Message, "s19") || !strings.Contains(lessonErr.Message, "继续") {
		t.Fatalf("相位错误消息应可操作（进入 s19/点继续），got %q", lessonErr.Message)
	}
	// 无会话工程 → no_session。
	if _, err := eng.VersionsPrepare(context.Background(), t.TempDir(), "other-uuid"); err == nil {
		t.Fatal("prepare without session must fail")
	} else if code := err.(*Error).Code; code != ErrCodeNoSession {
		t.Fatalf("code = %s, want no_session", code)
	}
	// 全步 done=lesson_complete：可操作文案（redo s19）。
	root := mustAgentRoot(t, path, uuid)
	st, _, err := LoadSession(root, uuid, versionsCourse())
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	for i := range st.Steps {
		st.Steps[i].State = StepDone
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("completed lesson prepare must fail")
	} else if lessonErr, ok := err.(*Error); !ok || lessonErr.Code != ErrCodeLessonComplete {
		t.Fatalf("code = %v, want lesson_complete", err)
	} else if !strings.Contains(lessonErr.Message, "重做") {
		t.Fatalf("lesson_complete 消息应指引 redo，got %q", lessonErr.Message)
	}
}

func TestVersionsPrepareHappyPathAndReuse(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	toVersionsPhase(t, eng, path, uuid)

	receipt, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if receipt.Reused {
		t.Fatal("first prepare must not be reused")
	}
	if receipt.Seq != 1 {
		t.Fatalf("seq = %d, want 1", receipt.Seq)
	}
	if receipt.Version == nil || receipt.Version.State != VersionStateReady {
		t.Fatalf("version not ready: %+v", receipt.Version)
	}
	if receipt.Source.NoteCount != len(versionsNotes) || receipt.Source.TempoBPM != 80 {
		t.Fatalf("source facts wrong: %+v", receipt.Source)
	}
	if fv.calls != 1 {
		t.Fatalf("renderer calls = %d, want 1", fv.calls)
	}

	// 同指纹二次 prepare → 复用零渲染（契约 §1.3；渲染器零 mutation）。
	again, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare again: %v", err)
	}
	if !again.Reused || again.Seq != 1 || fv.calls != 1 {
		t.Fatalf("reuse broken: reused=%v seq=%d calls=%d", again.Reused, again.Seq, fv.calls)
	}

	// status：ready=true、exists=true、source_fresh=true。
	status, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if !status.Exists || !status.Ready || !status.SourceFresh || status.Seq != 1 {
		t.Fatalf("status wrong: %+v", status)
	}

	// 无资产工程 → exists=false（A13 空视图零建文件）。
	other := t.TempDir()
	if _, err := eng.Start(other, "other-uuid", ""); err != nil {
		t.Fatalf("start other: %v", err)
	}
	st, err := eng.VersionsStatus(other, "other-uuid")
	if err != nil {
		t.Fatalf("status other: %v", err)
	}
	if st.Exists || st.Ready {
		t.Fatalf("empty project status must be exists=false ready=false: %+v", st)
	}
}

func TestVersionsPrepareSourceGuards(t *testing.T) {
	// 空窗口 → versions_source_empty。
	eng, fv, path, uuid := newVersionsFixture(t, nil)
	toVersionsPhase(t, eng, path, uuid)
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("empty notes must fail")
	} else if lessonErr, ok := err.(*Error); !ok || lessonErr.Code != ErrCodeVersionsSourceEmpty {
		t.Fatalf("code = %v, want versions_source_empty", err)
	} else if !strings.Contains(lessonErr.Message, "先完成 s18 写作") {
		t.Fatalf("源空消息应可操作（先完成 s18 写作），got %q", lessonErr.Message)
	}
	if fv.calls != 0 {
		t.Fatalf("renderer must not be called on empty source, got %d", fv.calls)
	}

	// 速度不可得 → versions_render_failed（拍→秒依据必须真实）。
	eng2, _, path2, uuid2 := newVersionsFixture(t, versionsNotes)
	eng2.tempo = &fakeTempo{ok: false}
	toVersionsPhase(t, eng2, path2, uuid2)
	if _, err := eng2.VersionsPrepare(context.Background(), path2, uuid2); err == nil {
		t.Fatal("tempo unavailable must fail")
	} else if code := err.(*Error).Code; code != ErrCodeVersionsRenderFailed {
		t.Fatalf("code = %s, want versions_render_failed", code)
	}

	// 缝未注入 → seam_not_configured。
	eng3 := NewEngine(Options{Course: versionsCourse(), TempoReader: &fakeTempo{bpm: 80, ok: true}})
	toVersionsPhase(t, eng3, t.TempDir(), "u3")
	if _, err := eng3.VersionsPrepare(context.Background(), t.TempDir(), "u3x"); err == nil {
		t.Fatal("unconfigured seams must fail")
	} else if code := err.(*Error).Code; code != ErrCodeSeamNotConfigured && code != ErrCodeNoSession {
		t.Fatalf("code = %s, want seam_not_configured|no_session", code)
	}
}

func TestVersionsPrepareFailureHonesty(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	fv.fail = true
	toVersionsPhase(t, eng, path, uuid)

	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("generation failure must surface")
	} else if code := err.(*Error).Code; code != ErrCodeYueGenerationFailed {
		t.Fatalf("code = %s, want yue_generation_failed", code)
	}
	// failed 行留档：status 披露 last_error + 单版 failed；ready=false。
	status, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after failure: %v", err)
	}
	if status.Exists == false || status.Ready || status.LastError == nil {
		t.Fatalf("status must disclose failure: %+v", status)
	}
	if status.Version == nil || status.Version.State != VersionStateFailed {
		t.Fatalf("version state = %+v, want failed", status.Version)
	}
	// 修复后再 prepare：新 seq 重新生成（失败行不复用）。
	fv.fail = false
	receipt, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare after fix: %v", err)
	}
	if receipt.Reused || receipt.Seq != 2 {
		t.Fatalf("after failure must regenerate to new seq: reused=%v seq=%d", receipt.Reused, receipt.Seq)
	}
	if fv.calls != 2 {
		t.Fatalf("generator calls = %d, want 2", fv.calls)
	}
}

func TestVersionsPrepareFingerprintChangeReRenders(t *testing.T) {
	stub := &stubNotes{notes: versionsNotes}
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	eng.notes = stub
	toVersionsPhase(t, eng, path, uuid)
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err != nil {
		t.Fatalf("prepare 1: %v", err)
	}
	// 答题轨变了（redo 改音）→ 指纹变 → 新 seq 重渲。
	stub.notes = append([]SnapNote(nil), versionsNotes...)
	stub.notes[0].Pitch = 61
	receipt, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare 2: %v", err)
	}
	if receipt.Reused || receipt.Seq != 2 {
		t.Fatalf("changed notes must re-render: reused=%v seq=%d", receipt.Reused, receipt.Seq)
	}
	if fv.calls != 2 {
		t.Fatalf("renderer calls = %d, want 2", fv.calls)
	}
}

func TestVersionsPrepareSingleFlight(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	fv.blocked = make(chan struct{})
	toVersionsPhase(t, eng, path, uuid)

	done := make(chan error, 1)
	go func() {
		_, err := eng.VersionsPrepare(context.Background(), path, uuid)
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		fv.mu.Lock()
		calls := fv.calls
		fv.mu.Unlock()
		if calls == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	// 渲染进行中第二次调用 → invalid_input（单飞守卫）。
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("concurrent prepare must be rejected")
	} else if code := err.(*Error).Code; code != ErrCodeInvalidInput {
		t.Fatalf("code = %s, want invalid_input", code)
	}
	close(fv.released)
	if err := <-done; err != nil {
		t.Fatalf("blocked prepare: %v", err)
	}
}

func TestVersionsIndexAppendOnlyAndFailClosed(t *testing.T) {
	store := NewVersionsStore(t.TempDir(), "u1")
	if _, ok, err := store.Latest(); err != nil || ok {
		t.Fatalf("empty store: ok=%v err=%v", ok, err)
	}
	seq, dir, err := store.AllocSeq()
	if err != nil || seq != 1 || dir == "" {
		t.Fatalf("alloc: seq=%d dir=%s err=%v", seq, dir, err)
	}
	_ = dir
	row := VersionsIndexRow{Seq: seq, Fingerprint: "f1", At: "2026-11-26T00:00:00Z"}
	if err := store.AppendRow(row); err != nil {
		t.Fatalf("append: %v", err)
	}
	// seq 复用拒绝（防覆盖）。
	if err := store.AppendRow(VersionsIndexRow{Seq: 1}); err == nil {
		t.Fatal("seq reuse must fail-closed")
	}
	if _, _, err := store.AllocSeq(); err != nil {
		t.Fatalf("alloc 2: %v", err)
	}
	if err := store.AppendRow(VersionsIndexRow{Seq: 2, Fingerprint: "f2"}); err != nil {
		t.Fatalf("append 2: %v", err)
	}
	latest, ok, err := store.Latest()
	if err != nil || !ok || latest.Seq != 2 {
		t.Fatalf("latest: %v %v %+v", ok, err, latest)
	}
	// uuid 不符 = project_mismatch（A13）。root 已是 versions 根（不再叠路径）。
	mismatch := &VersionsStore{root: store.root, projectUUID: "other-uuid"}
	if _, _, err := mismatch.Latest(); !errors.Is(err, ErrProjectMismatch) {
		t.Fatalf("uuid mismatch err = %v, want ErrProjectMismatch", err)
	}
	// 索引损坏版本 fail-closed。
	bad := NewVersionsStore(t.TempDir(), "u2")
	if err := os.MkdirAll(bad.root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad.indexPath(), []byte(`{"schema_version":"other","project_uuid":"u2","next_seq":1,"items":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := bad.Latest(); err == nil || err.(*Error).Code != ErrCodeSchemaUnsupported {
		t.Fatalf("bad schema err = %v, want schema_unsupported", err)
	}
}

// 真栈腿 run3 断点回归锚点（run_20261126_111054 A5）：不占 seq 的失败
// （versions_source_empty）也必须落「最近一次生成失败」游标——status 跨请求
// 可见（exists=false 也要带 last_error）；成功 prepare 清游标（ready 态不报
// 旧账）；渲染类失败走行级 last_error + 游标同步。
func TestVersionsFailureCursorLifecycle(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	stub := eng.notes.(*stubNotes)
	toVersionsPhase(t, eng, path, uuid)

	// 空源失败 → 422 → status（exists=false）带游标 last_error。
	stub.notes = nil
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("empty source must fail")
	} else if code := err.(*Error).Code; code != ErrCodeVersionsSourceEmpty {
		t.Fatalf("code = %s, want versions_source_empty", code)
	}
	st, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after source_empty: %v", err)
	}
	if st.Exists || st.Ready {
		t.Fatalf("empty-source status must be exists=false ready=false: %+v", st)
	}
	if st.LastError == nil || st.LastError.Code != ErrCodeVersionsSourceEmpty {
		t.Fatalf("failure cursor missing on empty view: %+v", st.LastError)
	}

	// 修复源 → 成功 → 游标清空（ready 态不报旧账）。
	stub.notes = append([]SnapNote(nil), versionsNotes...)
	receipt, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare after fix: %v", err)
	}
	if receipt.Reused || receipt.Seq != 1 {
		t.Fatalf("fresh prepare wrong: reused=%v seq=%d", receipt.Reused, receipt.Seq)
	}
	st, err = eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after success: %v", err)
	}
	if !st.Ready || st.LastError != nil {
		t.Fatalf("success must clear cursor: ready=%v lastError=%+v", st.Ready, st.LastError)
	}

	// 生成类失败：行级 last_error + 游标同步（同码同文）。改指纹避开复用路径。
	fv.fail = true
	stub.notes = append([]SnapNote(nil), versionsNotes...)
	stub.notes[0].Pitch = 61
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("generation failure must surface")
	}
	st, err = eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after render failure: %v", err)
	}
	if st.Ready || st.LastError == nil || st.LastError.Code != ErrCodeYueGenerationFailed {
		t.Fatalf("render-failure disclosure wrong: ready=%v lastError=%+v", st.Ready, st.LastError)
	}
	if st.LastError.At == "" {
		t.Fatalf("row-level last_error should carry row timestamp: %+v", st.LastError)
	}

	// 调用类错误不入游标：非 s19 相位重试被拒后，游标保持生成失败原值。
	stub.notes = nil // 无所谓——守卫先拒
	eng.mu.Lock()
	for i := range eng.cfg.Steps {
		if eng.cfg.Steps[i].StepID == "s19_versions" {
			eng.cfg.Steps[i] = StepConfig{StepID: "s19_versions", Kind: KindClosing}
		}
	}
	eng.mu.Unlock()
	if _, err := eng.VersionsPrepare(context.Background(), path, uuid); err == nil {
		t.Fatal("guard must reject non-versions step")
	}
	st, err = eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after guard reject: %v", err)
	}
	if st.LastError == nil || st.LastError.Code != ErrCodeYueGenerationFailed {
		t.Fatalf("caller-error must not overwrite cursor: %+v", st.LastError)
	}
}

// TestVersionsStatusLegacyPairRowCompatible 旧工程 index.json（527 A/B 两版行）仍可
// 读取：status 不 fail-closed、不把旧 A/B 冒充成 YuE2 单版（Version 缺席=未生成），
// 再次 prepare 走新 seq 重新生成（FIX-S19-YUE2-SINGLE-1 持久化兼容）。
func TestVersionsStatusLegacyPairRowCompatible(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	toVersionsPhase(t, eng, path, uuid)
	root := mustAgentRoot(t, path, uuid)
	store := NewVersionsStore(root, uuid)
	if err := os.MkdirAll(store.root, 0o755); err != nil {
		t.Fatalf("mkdir versions: %v", err)
	}
	legacy := `{
  "schema_version": "vit.lesson_versions.v0",
  "project_uuid": "versions-uuid-1",
  "next_seq": 2,
  "items": [{
    "seq": 1, "fingerprint": "old-ab", "at": "2026-11-26T00:00:00Z",
    "source": {"track": "答题三", "note_count": 4, "tempo_bpm": 80, "fingerprint": "old-ab"},
    "versions": {
      "version_a": {"state": "ready", "non_silent": true, "audio_file_path": "C:/old/a.wav", "sha256": "aa"},
      "version_b": {"state": "ready", "non_silent": true, "audio_file_path": "C:/old/b.wav", "sha256": "bb"}
    }
  }]
}`
	if err := os.WriteFile(store.indexPath(), []byte(legacy), 0o600); err != nil {
		t.Fatalf("write legacy index: %v", err)
	}
	status, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("legacy index status must not fail-closed: %v", err)
	}
	if !status.Exists || status.Ready || status.Version != nil {
		t.Fatalf("legacy A/B row must not masquerade as YuE2 single version: %+v", status)
	}
	// 旧行指纹不匹配新生成路由 → prepare 新 seq 重新生成（不读旧 A/B）。
	receipt, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare over legacy index: %v", err)
	}
	if receipt.Reused || receipt.Seq != 2 || receipt.Version == nil || receipt.Version.State != VersionStateReady {
		t.Fatalf("legacy index prepare: reused=%v seq=%d version=%+v", receipt.Reused, receipt.Seq, receipt.Version)
	}
	if fv.calls != 1 {
		t.Fatalf("generator calls = %d, want 1", fv.calls)
	}
}
// TestVersionsAfterS19RedoRegenerates FIX-LESSON-REVIEW-ENTRY-1：s19 redo 后
// 再次 continue+prepare 可重新生成；源未变=复用同一 seq（source_fresh 语义不变），
// 答题三变了=新 seq 追加，旧版不自动替换/不删除。
func TestVersionsAfterS19RedoRegenerates(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	toVersionsPhase(t, eng, path, uuid)
	first, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("first prepare: %v", err)
	}
	if first.Reused || first.Seq != 1 || fv.calls != 1 {
		t.Fatalf("first prepare: reused=%v seq=%d calls=%d", first.Reused, first.Seq, fv.calls)
	}
	root := mustAgentRoot(t, path, uuid)
	// 完成整课（无 active）→ redo s19 → brief，再 continue 回 versions 相。
	st, _, err := LoadSession(root, uuid, versionsCourse())
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	for i := range st.Steps {
		st.Steps[i].State = StepDone
		st.Steps[i].Result = ResultPassed
	}
	if err := SaveSession(root, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
	redoReceipt, err := eng.EnterStep(path, uuid, "s19_versions", "redo")
	if err != nil {
		t.Fatalf("s19 redo: %v", err)
	}
	if redoReceipt.Mode != "redo" || redoReceipt.Step.Phase != PhaseBrief {
		t.Fatalf("s19 redo receipt: mode=%s phase=%s", redoReceipt.Mode, redoReceipt.Step.Phase)
	}
	cont, err := eng.Continue(path, uuid, "", "")
	if err != nil || cont.Transition != "phase_advanced" {
		t.Fatalf("continue to versions phase: %v %+v", err, cont)
	}
	// 源未变：再次 prepare 复用 seq1（不重复生成）。
	reused, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare after redo: %v", err)
	}
	if !reused.Reused || reused.Seq != 1 || fv.calls != 1 {
		t.Fatalf("redo 后源未变应复用 seq1：reused=%v seq=%d calls=%d", reused.Reused, reused.Seq, fv.calls)
	}
	// 答题三变化：新 seq2 追加；旧版（seq1 wav）保留、不自动替换。
	stub, _ := eng.notes.(*stubNotes)
	stub.notes[0].Pitch = 61
	changed, err := eng.VersionsPrepare(context.Background(), path, uuid)
	if err != nil {
		t.Fatalf("prepare after answer change: %v", err)
	}
	if changed.Reused || changed.Seq != 2 || fv.calls != 2 {
		t.Fatalf("答题三变化应新 seq2：reused=%v seq=%d calls=%d", changed.Reused, changed.Seq, fv.calls)
	}
	store := NewVersionsStore(root, uuid)
	idx, err := store.loadIndex()
	if err != nil {
		t.Fatalf("load versions index: %v", err)
	}
	if len(idx.Items) != 2 {
		t.Fatalf("index 应 append 2 行（旧版保留），got %d", len(idx.Items))
	}
	if _, statErr := os.Stat(idx.Items[0].Version.AudioFilePath); statErr != nil {
		t.Fatalf("旧版 wav 不应被删除/替换: %v", statErr)
	}
	status, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Seq != 2 || !status.Ready || !status.SourceFresh || status.Version == nil {
		t.Fatalf("status after regenerate: %+v", status)
	}
	if !strings.Contains(status.Version.AudioFilePath, "seq_000002") {
		t.Fatalf("最新版本应指向 seq_000002，got %s", status.Version.AudioFilePath)
	}
}

// TestVersionsPrepareCancel 取消在飞生成（FIX-S19-YUE2-SINGLE-1）：
// versions/cancel → 在飞 prepare 以 versions_cancelled 失败并落游标；无在飞=false。
func TestVersionsPrepareCancel(t *testing.T) {
	eng, fv, path, uuid := newVersionsFixture(t, versionsNotes)
	fv.blocked = make(chan struct{})
	toVersionsPhase(t, eng, path, uuid)

	done := make(chan error, 1)
	go func() {
		_, err := eng.VersionsPrepare(context.Background(), path, uuid)
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		fv.mu.Lock()
		calls := fv.calls
		fv.mu.Unlock()
		if calls == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancelled, err := eng.VersionsCancel(path, uuid)
	if err != nil || !cancelled {
		t.Fatalf("cancel in-flight generation: cancelled=%v err=%v", cancelled, err)
	}
	if err := <-done; err == nil {
		t.Fatal("cancelled prepare must fail honestly")
	} else if code := err.(*Error).Code; code != ErrCodeVersionsCancelled {
		t.Fatalf("code = %s, want versions_cancelled", code)
	}
	// 失败游标跨 status 可见；再次 cancel=false（幂等/无在飞）。
	status, err := eng.VersionsStatus(path, uuid)
	if err != nil {
		t.Fatalf("status after cancel: %v", err)
	}
	if status.LastError == nil || status.LastError.Code != ErrCodeVersionsCancelled {
		t.Fatalf("cancel cursor missing: %+v", status.LastError)
	}
	if again, _ := eng.VersionsCancel(path, uuid); again {
		t.Fatalf("idempotent cancel: no in-flight generation must return false")
	}
}
