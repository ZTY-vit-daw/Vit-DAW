package chat

// FIX-S19-YUE2-SINGLE-1：S19 单版 YuE2 生成端点形状断言（status/prepare/cancel）。
// 测试卫生：写入全在 t.TempDir()；零进程（生成缝 fake，不调用 genapi/真实 YuE2）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/projectstore"
)

// chatVersionsCourse：s18（成曲源）→ s19（versions）。
func chatVersionsCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s18_reference", Kind: lessonrun.KindPractice3Reference, Title: "实践三",
			AnswerTrack: "答题三", MeterNum: 2, MeterDen: 4,
			JudgeWindow: [2]float64{0, 16}, BeatsPerBar: 2},
		{StepID: "s19_versions", Kind: lessonrun.KindFinalVersions, Title: "成曲生成（YuE2 单版）"},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// chatFakeVersions 是单版生成缝 fake（假 wav 落 seq 目录；blocked 用于取消测试）。
type chatFakeVersions struct {
	mu       sync.Mutex
	fail     bool
	calls    int
	blocked  chan struct{}
	released chan struct{}
}

func (f *chatFakeVersions) Identity() lessonrun.VersionTimbre {
	return lessonrun.VersionTimbre{Kind: lessonrun.VersionsTimbreYueKind, PresetID: lessonrun.VersionsYueProviderID, PresetName: "YuE2 fake"}
}

func (f *chatFakeVersions) GenerateSong(ctx context.Context, req lessonrun.SongRenderRequest) (lessonrun.RenderedVersion, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	if f.blocked != nil {
		select {
		case <-f.released:
		case <-ctx.Done():
			return lessonrun.RenderedVersion{}, ctx.Err()
		}
	}
	if f.fail {
		return lessonrun.RenderedVersion{}, &lessonrun.Error{Code: lessonrun.ErrCodeYueGenerationFailed, Message: "fake YuE2 generation failed (chat)"}
	}
	path := filepath.Join(req.OutputDir, "yue_generated.wav")
	data := make([]byte, 128)
	sum := sha256.Sum256(data)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return lessonrun.RenderedVersion{}, err
	}
	return lessonrun.RenderedVersion{NonSilent: true, DurationSeconds: 12, SHA256: hex.EncodeToString(sum[:]), AudioFilePath: path}, nil
}

func chatVersionsTestServer(t *testing.T, notes *lessonFakeNotes, renderer lessonrun.SongRenderer) (*httptest.Server, string, string, *lessonrun.Engine) {
	t.Helper()
	engine := lessonrun.NewEngine(lessonrun.Options{
		Course:      chatVersionsCourse(),
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &lessonFakePresets{},
		Notes:       notes,
		TempoReader: &chatFakeTempo{bpm: 80, ok: true},
		Versions:    renderer,
	})
	server := &Server{lessonRun: engine}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/versions/status":
			server.handleLessonVersionsStatus(w, r)
		case "/agent/lesson/versions/prepare":
			server.handleLessonVersionsPrepare(w, r)
		case "/agent/lesson/versions/cancel":
			server.handleLessonVersionsCancel(w, r)
		case "/agent/lesson/start":
			server.handleLessonStart(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	return stub, filepath.Join(t.TempDir(), "proj.vit"), "uuid-versions-chat", engine
}

type chatFakeTempo struct {
	bpm float64
	ok  bool
}

func (f *chatFakeTempo) ProjectTempoBPM(t lessonrun.PresetTarget) (float64, bool) { return f.bpm, f.ok }

// seedChatVersionsSession 直植 s19 versions 相位（同 lessonrun 测试法）。
func seedChatVersionsSession(t *testing.T, projectPath, projectUUID string) {
	t.Helper()
	roots, err := projectstore.Resolve(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	st, err := lessonrun.NewSession(chatVersionsCourse(), projectUUID, "", "2026-11-26T00:00:00Z")
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	for i := range st.Steps {
		switch st.Steps[i].StepID {
		case "s18_reference":
			st.Steps[i].State = lessonrun.StepDone
			st.Steps[i].Result = lessonrun.ResultPassed
		case "s19_versions":
			st.Steps[i].State = lessonrun.StepActive
			st.Steps[i].Phase = lessonrun.PhaseVersions
		}
	}
	if err := lessonrun.SaveSession(roots.Agent, st); err != nil {
		t.Fatalf("save session: %v", err)
	}
}

func chatVersionsStatus(t *testing.T, stub *httptest.Server, path, uuid string) (int, map[string]any) {
	t.Helper()
	return lessonDo(t, stub, http.MethodGet, fmt.Sprintf("/agent/lesson/versions/status?project_path=%s&project_uuid=%s", path, uuid), nil)
}

func TestLessonVersionsEndpoints(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{
		"答题三": {
			{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 64},
			{Start: 4, Duration: 2, Pitch: 62}, {Start: 6, Duration: 2, Pitch: 67},
		},
	}}
	renderer := &chatFakeVersions{}
	stub, path, uuid, _ := chatVersionsTestServer(t, notes, renderer)

	// status：无资产工程=exists=false（A13 空视图；零建文件）。
	code, payload := chatVersionsStatus(t, stub, path, uuid)
	if code != 200 || payload["exists"] == true {
		t.Fatalf("empty status: code=%d payload=%v", code, payload)
	}

	// 未 seed 会话 prepare → no_session。
	code, payload = lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 409 {
		t.Fatalf("prepare no session: code=%d payload=%v", code, payload)
	}
	lessonAssertErrCode(t, payload, "no_session")

	// seed s19 versions → prepare 200 单版 ready。
	seedChatVersionsSession(t, path, uuid)
	code, payload = lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 200 || payload["ok"] != true {
		t.Fatalf("prepare: code=%d payload=%v", code, payload)
	}
	if payload["reused"] == true || payload["seq"] != float64(1) {
		t.Fatalf("prepare receipt wrong: %v", payload)
	}
	version, _ := payload["version"].(map[string]any)
	if version == nil || version["state"] != lessonrun.VersionStateReady || version["audio_file_path"] == "" {
		t.Fatalf("single version missing: %v", payload)
	}
	if _, legacy := payload["versions"]; legacy {
		t.Fatalf("S19 单版不得返回 A/B versions 字段: %v", payload)
	}
	if renderer.calls != 1 {
		t.Fatalf("generator calls = %d, want 1", renderer.calls)
	}

	// status：ready=true；单版 version 字段；无 versions。
	code, payload = chatVersionsStatus(t, stub, path, uuid)
	if code != 200 || payload["ready"] != true || payload["exists"] != true {
		t.Fatalf("status after prepare: code=%d payload=%v", code, payload)
	}
	statusVersion, _ := payload["version"].(map[string]any)
	if statusVersion == nil || statusVersion["state"] != lessonrun.VersionStateReady {
		t.Fatalf("status single version wrong: %v", payload)
	}
	if _, legacy := payload["versions"]; legacy {
		t.Fatalf("status 不得返回 A/B versions 字段: %v", payload)
	}

	// 同指纹二次 prepare → reused=true 零生成。
	code, payload = lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 200 || payload["reused"] != true {
		t.Fatalf("reuse prepare: code=%d payload=%v", code, payload)
	}
	if renderer.calls != 1 {
		t.Fatalf("reuse must not regenerate: calls=%d", renderer.calls)
	}

	// GET-only 守卫：prepare 拒 GET；status 拒 POST；cancel 拒 GET。
	if code, _ := lessonDo(t, stub, http.MethodGet, "/agent/lesson/versions/prepare?project_path=x&project_uuid=y", nil); code != 405 {
		t.Fatalf("prepare GET = %d, want 405", code)
	}
	if code, _ := lessonDo(t, stub, http.MethodPost, "/agent/lesson/versions/status", map[string]any{}); code != 405 {
		t.Fatalf("status POST = %d, want 405", code)
	}
	if code, _ := lessonDo(t, stub, http.MethodGet, "/agent/lesson/versions/cancel", nil); code != 405 {
		t.Fatalf("cancel GET = %d, want 405", code)
	}
}

func TestLessonVersionsPrepareFailureHonest(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{
		"答题三": {{Start: 0, Duration: 2, Pitch: 60}},
	}}
	renderer := &chatFakeVersions{fail: true}
	stub, path, uuid, _ := chatVersionsTestServer(t, notes, renderer)
	seedChatVersionsSession(t, path, uuid)

	// YuE2 生成失败 → 500 yue_generation_failed（失败码透传不换码）。
	code, payload := lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 500 {
		t.Fatalf("failure code = %d, want 500", code)
	}
	if lessonAssertErrCode(t, payload, "yue_generation_failed"); payload["ok"] != false {
		t.Fatalf("payload: %v", payload)
	}
	// status：ready=false + last_error 如实（不假装可听）。
	code, payload = chatVersionsStatus(t, stub, path, uuid)
	if code != 200 || payload["ready"] != false || payload["last_error"] == nil {
		t.Fatalf("failure status: code=%d payload=%v", code, payload)
	}
}

// TestLessonVersionsGuardReadable 相位不对（未进 s19 versions 相）→ 409 可操作文案。
func TestLessonVersionsGuardReadable(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{
		"答题三": {{Start: 0, Duration: 2, Pitch: 60}},
	}}
	renderer := &chatFakeVersions{}
	stub, path, uuid, _ := chatVersionsTestServer(t, notes, renderer)
	if code, receipt := lessonPost(t, stub, "/agent/lesson/start", map[string]any{"project_path": path, "project_uuid": uuid, "conversation_id": "c"}); code != 200 {
		t.Fatalf("start: %d %v", code, receipt)
	}
	// 当前步是 s18：未进 s19 → not_active_step 可操作文案。
	code, payload := lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 409 {
		t.Fatalf("guard code = %d, want 409（payload=%v）", code, payload)
	}
	lessonAssertErrCode(t, payload, "not_active_step")
	errEnvelope, _ := payload["error"].(map[string]any)
	message, _ := errEnvelope["message"].(string)
	if !strings.Contains(message, "s19") || !strings.Contains(message, "继续") {
		t.Fatalf("相位错误消息应可操作（进入 s19 并点继续），got %q", message)
	}
	if renderer.calls != 0 {
		t.Fatalf("guard reject must not call generator: %d", renderer.calls)
	}
}

func TestLessonVersionsSourceEmpty(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}} // 答题轨空
	renderer := &chatFakeVersions{}
	stub, path, uuid, _ := chatVersionsTestServer(t, notes, renderer)
	seedChatVersionsSession(t, path, uuid)

	code, payload := lessonPost(t, stub, "/agent/lesson/versions/prepare", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 409 {
		t.Fatalf("empty source code = %d, want 409（可操作冲突态）", code)
	}
	if lessonAssertErrCode(t, payload, "versions_source_empty"); payload["ok"] != false {
		t.Fatalf("payload: %v", payload)
	}
	errEnvelope, _ := payload["error"].(map[string]any)
	message, _ := errEnvelope["message"].(string)
	if !strings.Contains(message, "先完成 s18 写作") || !strings.Contains(message, "答题三") {
		t.Fatalf("源空消息应可操作（答题三/先完成 s18 写作），got %q", message)
	}
	if renderer.calls != 0 {
		t.Fatalf("generator must not be called: %d", renderer.calls)
	}
}

// TestLessonVersionsCancel 取消在飞生成：cancel 端点 → 在飞 prepare 以
// versions_cancelled 失败（409）；幂等第二次 cancelled=false。
func TestLessonVersionsCancel(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{
		"答题三": {{Start: 0, Duration: 2, Pitch: 60}},
	}}
	renderer := &chatFakeVersions{blocked: make(chan struct{})}
	stub, path, uuid, _ := chatVersionsTestServer(t, notes, renderer)
	seedChatVersionsSession(t, path, uuid)

	type cancelResult struct {
		code    int
		payload map[string]any
	}
	done := make(chan cancelResult, 1)
	go func() {
		body, _ := json.Marshal(map[string]any{"project_path": path, "project_uuid": uuid})
		resp, err := http.Post(stub.URL+"/agent/lesson/versions/prepare", "application/json", strings.NewReader(string(body)))
		if err != nil {
			done <- cancelResult{code: -1}
			return
		}
		defer resp.Body.Close()
		var decoded map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&decoded)
		done <- cancelResult{code: resp.StatusCode, payload: decoded}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		renderer.mu.Lock()
		calls := renderer.calls
		renderer.mu.Unlock()
		if calls == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	code, payload := lessonPost(t, stub, "/agent/lesson/versions/cancel", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 200 || payload["cancelled"] != true {
		t.Fatalf("cancel: code=%d payload=%v", code, payload)
	}
	result := <-done
	if result.code != 409 {
		t.Fatalf("cancelled prepare code = %d, want 409（payload=%v）", result.code, result.payload)
	}
	if lessonAssertErrCode(t, result.payload, "versions_cancelled"); result.payload["ok"] != false {
		t.Fatalf("cancelled payload: %v", result.payload)
	}
	// 幂等：没有在飞生成时 cancelled=false。
	code, payload = lessonPost(t, stub, "/agent/lesson/versions/cancel", map[string]any{"project_path": path, "project_uuid": uuid})
	if code != 200 || payload["cancelled"] != false {
		t.Fatalf("idempotent cancel: code=%d payload=%v", code, payload)
	}
}
