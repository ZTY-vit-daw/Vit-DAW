package chat

// 511 LESSONRUN-1 端点形状断言（契约 §3：每端点至少一条形状断言）。
// 测试卫生：写入全在 t.TempDir()；零进程、零 LLM；题库/语料只读在卷数据。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"vit-daw-agent/internal/legameassembly"
	"vit-daw-agent/internal/lessonrun"
)

// ---- 测试用 fake（裁定 D6：fake PresetRunner 注入跑端点测试）----

type lessonFakePresets struct {
	answerAreaCalls int
}

func (f *lessonFakePresets) PresetAnswerArea(t lessonrun.PresetTarget) (lessonrun.PresetReceipt, error) {
	f.answerAreaCalls++
	return lessonrun.PresetReceipt{
		TracksAdded: []string{"答题一", "答题二", "答题三", "鼓"}, AllMuted: true,
		ExistingContentUntouched: true, ClickEnabled: true,
	}, nil
}

func (f *lessonFakePresets) EnterStepPreset(t lessonrun.PresetTarget, cfg lessonrun.StepConfig) (lessonrun.PresetReceipt, error) {
	return lessonrun.PresetReceipt{
		UnmutedTrack: cfg.AnswerTrack, MeterApplied: cfg.MeterNum > 0,
		Meter:        fmt.Sprintf("%d/%d", cfg.MeterNum, cfg.MeterDen),
		ClickEnabled: cfg.ClickEnabled, ExistingContentUntouched: true,
	}, nil
}

type lessonFakeNotes struct {
	byTrack map[string][]lessonrun.SnapNote
}

func (f *lessonFakeNotes) AnswerTrackNotes(t lessonrun.PresetTarget, track string, window [2]float64) ([]lessonrun.SnapNote, error) {
	return append([]lessonrun.SnapNote(nil), f.byTrack[track]...), nil
}

type lessonFakeSaver struct{}

func (f *lessonFakeSaver) SaveProject(t lessonrun.PresetTarget) error { return nil }

var (
	lessonValidRhythm = []lessonrun.SnapNote{
		{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 60},
		{Start: 4, Duration: 2, Pitch: 60}, {Start: 6, Duration: 2, Pitch: 60},
	}
	lessonValidFreeCurve = []lessonrun.SnapNote{
		{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 64},
		{Start: 4, Duration: 2, Pitch: 62}, {Start: 6, Duration: 2, Pitch: 67},
	}
)

func lessonPkgDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(file)
}

// lessonCourse 知识点流程测试课：opening → knowledge(k-main/k-eq) → closing。
func lessonCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s0_opening", Kind: lessonrun.KindOpening, Title: "开场讲解"},
		{StepID: "s1", Kind: lessonrun.KindKnowledge, Title: "知识点1", KnowledgePoint: "s1",
			MainQuestionID: "k-main", EquivalentQuestionID: "k-eq"},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// lessonPracticeCourse 实践+偏好测试课：practice1 → versions。
func lessonPracticeCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "p1", Kind: lessonrun.KindPractice1Form, Title: "实践一", Form: "free_curve",
			AnswerTrack: "答题一", MeterNum: 4, MeterDen: 4, ClickEnabled: true,
			JudgeWindow: [2]float64{0, 8}, BeatsPerBar: 4},
		{StepID: "s19_versions", Kind: lessonrun.KindFinalVersions, Title: "成曲两版"},
	}}
}

func lessonTestServer(t *testing.T, course *lessonrun.CourseConfig, notes *lessonFakeNotes) (stub *httptest.Server, projectPath, projectUUID string) {
	t.Helper()
	engine := lessonrun.NewEngine(lessonrun.Options{
		Course:      course,
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &lessonFakePresets{},
		Notes:       notes,
		Saver:       &lessonFakeSaver{},
	})
	server := &Server{lessonRun: engine}
	stub = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/start":
			server.handleLessonStart(w, r)
		case "/agent/lesson/enter_step":
			server.handleLessonEnterStep(w, r)
		case "/agent/lesson/submit_answer":
			server.handleLessonSubmitAnswer(w, r)
		case "/agent/lesson/submit_practice":
			server.handleLessonSubmitPractice(w, r)
		case "/agent/lesson/hint":
			server.handleLessonHint(w, r)
		case "/agent/lesson/equivalent":
			server.handleLessonEquivalent(w, r)
		case "/agent/lesson/continue":
			server.handleLessonContinue(w, r)
		case "/agent/lesson/preference":
			server.handleLessonPreference(w, r)
		case "/agent/lesson/close":
			server.handleLessonClose(w, r)
		case "/agent/lesson/snapshots":
			server.handleLessonSnapshots(w, r)
		case "/agent/lesson/snapshot":
			server.handleLessonSnapshot(w, r)
		case "/agent/lesson/summary":
			server.handleLessonSummary(w, r)
		case "/agent/lesson/state":
			server.handleLessonState(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	projectPath = filepath.Join(t.TempDir(), "proj.vit")
	projectUUID = "uuid-lesson-chat"
	return stub, projectPath, projectUUID
}

func lessonPost(t *testing.T, stub *httptest.Server, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	return lessonDo(t, stub, http.MethodPost, path, body)
}

func lessonDo(t *testing.T, stub *httptest.Server, method, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = strings.NewReader(string(data))
	} else {
		reader = strings.NewReader("")
	}
	req, err := http.NewRequest(method, stub.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return resp.StatusCode, payload
}

func lessonAssertOK(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	if payload["ok"] != true {
		t.Fatalf("expected ok=true, got: %+v", payload)
	}
	return payload
}

func lessonAssertErrCode(t *testing.T, payload map[string]any, code string) {
	t.Helper()
	if payload["ok"] != false {
		t.Fatalf("expected ok=false, got: %+v", payload)
	}
	errBody, _ := payload["error"].(map[string]any)
	if errBody == nil || errBody["code"] != code {
		t.Fatalf("expected error code %s, got: %+v", code, payload)
	}
}

// E1（启动预置/幂等恢复）+ E13（恢复读）+ E2（work 守卫/review）+ E7（讲解跳过）
// + E3/E5/E6（Q4/Q5 面）+ E9（收局）+ E12（摘要）——知识点课全链形状断言。
func TestLessonEndpointsKnowledgeFlowShapes(t *testing.T) {
	stub, projectPath, projectUUID := lessonTestServer(t, lessonCourse(), &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}})
	base := func() map[string]any {
		return map[string]any{"project_path": projectPath, "project_uuid": projectUUID}
	}
	// E1 start。
	code, rc := lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "conversation_id": "conv-1",
	})
	if code != http.StatusOK {
		t.Fatalf("start status=%d: %+v", code, rc)
	}
	lessonAssertOK(t, rc)
	session := rc["session"].(map[string]any)
	if session["current_step_id"] != "s0_opening" || len(session["steps"].([]any)) != 3 {
		t.Fatalf("E1 session shape: %+v", session)
	}
	preset := rc["preset"].(map[string]any)
	if tracks, _ := preset["tracks_added"].([]any); len(tracks) != 4 || preset["all_muted"] != true {
		t.Fatalf("E1 A1 preset shape: %+v", preset)
	}
	if rc["resumed"] != false {
		t.Fatalf("E1 resumed flag: %+v", rc)
	}
	// E1 幂等：二次 start → resumed=true。
	code, rc = lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "conversation_id": "conv-2",
	})
	lessonAssertOK(t, rc)
	if rc["resumed"] != true {
		t.Fatalf("E1 idempotent resume: %+v", rc)
	}
	// E2 review：任意步只读，无 preset。
	code, rc = lessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "step_id": "s20_closing", "mode": "review"})
	lessonAssertOK(t, rc)
	if rc["mode"] != "review" || rc["preset"] != nil {
		t.Fatalf("E2 review shape: %+v", rc)
	}
	// E2 work 非当前步 → blocked_by_gate（409）。
	code, rc = lessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "step_id": "s1", "mode": "work"})
	lessonAssertErrCode(t, rc, "blocked_by_gate")
	// E13 恢复读：schema + exists。
	code, rc = lessonDo(t, stub, http.MethodGet, "/agent/lesson/state?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID, nil)
	lessonAssertOK(t, rc)
	if rc["exists"] != true {
		t.Fatalf("E13 exists: %+v", rc)
	}
	state := rc["state"].(map[string]any)
	if state["schema_version"] != "vit.lessonrun_state.v0" {
		t.Fatalf("E13 schema shape: %+v", state)
	}
	// E7 continue：opening → node_done → s1 teach。
	code, rc = lessonPost(t, stub, "/agent/lesson/continue", base())
	lessonAssertOK(t, rc)
	if rc["transition"] != "node_done" {
		t.Fatalf("E7 opening transition: %+v", rc)
	}
	// E7 continue：teach → main，附主用题载荷。
	code, rc = lessonPost(t, stub, "/agent/lesson/continue", base())
	lessonAssertOK(t, rc)
	if rc["transition"] != "phase_advanced" {
		t.Fatalf("E7 teach transition: %+v", rc)
	}
	payload := rc["payload"].(map[string]any)
	if payload["question_id"] != "k-main" || payload["phrase_only"] != true {
		t.Fatalf("E7 payload shape: %+v", payload)
	}
	// E3 一错 → hint（Q4）。
	code, rc = lessonPost(t, stub, "/agent/lesson/submit_answer", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "choice_key": "A"})
	lessonAssertOK(t, rc)
	if rc["outcome"] != "hint" || rc["attempt"] != float64(1) || rc["hint"] == "" {
		t.Fatalf("E3 hint shape: %+v", rc)
	}
	// E5 提示复显。
	code, rc = lessonPost(t, stub, "/agent/lesson/hint", base())
	lessonAssertOK(t, rc)
	if rc["available"] != true || rc["hint"] == "" {
		t.Fatalf("E5 shape: %+v", rc)
	}
	// E6 等价题：main 相未激活。
	code, rc = lessonPost(t, stub, "/agent/lesson/equivalent", base())
	lessonAssertOK(t, rc)
	if rc["active"] != false {
		t.Fatalf("E6 inactive shape: %+v", rc)
	}
	// E3 二错 → highlight（D1 整窗 fallback）+ 等价题载荷。
	code, rc = lessonPost(t, stub, "/agent/lesson/submit_answer", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "choice_key": "C"})
	lessonAssertOK(t, rc)
	if rc["outcome"] != "highlight" {
		t.Fatalf("E3 highlight shape: %+v", rc)
	}
	highlight := rc["highlight"].(map[string]any)
	if highlight["kind"] != "window" {
		t.Fatalf("E3 highlight fallback shape: %+v", highlight)
	}
	if rc["equivalent"].(map[string]any)["question_id"] != "k-eq" {
		t.Fatalf("E3 equivalent payload: %+v", rc)
	}
	// E3 等价题答对 → passed_after_hint + next_step（收局）。
	// 等价题是点选题：先 E6 取复算集合（8 处），再全对提交（§5-2）。
	code, rc = lessonPost(t, stub, "/agent/lesson/equivalent", base())
	eqPayload := rc["payload"].(map[string]any)
	ordinals := eqPayload["click_ordinals"].([]any)
	if len(ordinals) != 8 {
		t.Fatalf("computed click set: %+v", ordinals)
	}
	code, rc = lessonPost(t, stub, "/agent/lesson/submit_answer", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "click_ordinals": ordinals})
	lessonAssertOK(t, rc)
	if rc["outcome"] != "correct" || rc["result"] != "passed_after_hint" {
		t.Fatalf("E3 equivalent correct shape: %+v", rc)
	}
	nextStep := rc["next_step"].(map[string]any)
	if nextStep["step_id"] != "s20_closing" {
		t.Fatalf("E3 next_step shape: %+v", nextStep)
	}
	// E9 close（保存门+摘要）。
	code, rc = lessonPost(t, stub, "/agent/lesson/close", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "project_name": "我的旋律"})
	lessonAssertOK(t, rc)
	if rc["lesson_saved"] != true {
		t.Fatalf("E9 shape: %+v", rc)
	}
	summary := rc["summary"].(map[string]any)
	if summary["completed"] != true || summary["llm_free"] != true {
		t.Fatalf("E9 summary shape: %+v", summary)
	}
	// E12 摘要只读端点。
	_, rc = lessonDo(t, stub, http.MethodGet, "/agent/lesson/summary?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID, nil)
	lessonAssertOK(t, rc)
	if rc["llm_free"] != true || len(rc["rows"].([]any)) != 1 {
		t.Fatalf("E12 shape: %+v", rc)
	}
}

// E2 work（A2 预置回执）+ E4（两步作答/硬条件白话/A9 快照）+ E10/E11（回看）
// + E8（偏好）——实践课全链形状断言。
func TestLessonEndpointsPracticeFlowShapes(t *testing.T) {
	notes := &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}}
	stub, projectPath, projectUUID := lessonTestServer(t, lessonPracticeCourse(), notes)
	base := map[string]any{"project_path": projectPath, "project_uuid": projectUUID}
	// E1：p1 active brief。
	_, rc := lessonPost(t, stub, "/agent/lesson/start", base)
	lessonAssertOK(t, rc)
	// E2 work：A2 预置回执（unmuted=答题一、4/4）。
	_, rc = lessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "step_id": "p1", "mode": "work"})
	lessonAssertOK(t, rc)
	pr := rc["preset"].(map[string]any)
	if pr["unmuted_track"] != "答题一" || pr["meter"] != "4/4" || pr["meter_applied"] != true {
		t.Fatalf("E2 A2 preset shape: %+v", pr)
	}
	// E7：brief→rhythm。
	_, rc = lessonPost(t, stub, "/agent/lesson/continue", base)
	if rc["transition"] != "phase_advanced" {
		t.Fatalf("brief→rhythm: %+v", rc)
	}
	// E4 节奏步不过：硬条件逐条白话 + 快照已存（A9：未过也存）。
	notes.byTrack["答题一"] = []lessonrun.SnapNote{{Start: 0, Duration: 2, Pitch: 60}, {Start: 2, Duration: 2, Pitch: 60}, {Start: 4, Duration: 2, Pitch: 60}}
	_, rc = lessonPost(t, stub, "/agent/lesson/submit_practice", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "phase": "rhythm"})
	lessonAssertOK(t, rc)
	if rc["outcome"] != "retry" {
		t.Fatalf("E4 retry shape: %+v", rc)
	}
	judgment := rc["judgment"].(map[string]any)
	conditions := judgment["conditions"].([]any)
	if len(conditions) < 3 {
		t.Fatalf("E4 conditions shape: %+v", conditions)
	}
	first := conditions[0].(map[string]any)
	if first["id"] != "p1_rhythm.total_beats_8" || first["phrase"] == "" {
		t.Fatalf("E4 condition phrase shape: %+v", first)
	}
	snapshot := rc["snapshot"].(map[string]any)
	if snapshot["seq"] != float64(1) || snapshot["step_id"] != "p1" {
		t.Fatalf("E4 snapshot shape: %+v", snapshot)
	}
	// 相位错提交（pitch 未解锁）→ 400 invalid_input（被拒提交不落快照）。
	_, rc = lessonPost(t, stub, "/agent/lesson/submit_practice", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "phase": "pitch"})
	lessonAssertErrCode(t, rc, "invalid_input")
	// E4 节奏过 → 音高过 → node_done + 软条件 pending。
	notes.byTrack["答题一"] = lessonValidRhythm
	_, rc = lessonPost(t, stub, "/agent/lesson/submit_practice", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "phase": "rhythm"})
	if rc["outcome"] != "phase_advanced" {
		t.Fatalf("E4 rhythm pass: %+v", rc)
	}
	notes.byTrack["答题一"] = lessonValidFreeCurve
	_, rc = lessonPost(t, stub, "/agent/lesson/submit_practice", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "phase": "pitch", "explanation": "第一句想往上走"})
	lessonAssertOK(t, rc)
	if rc["outcome"] != "node_done" || rc["soft_review_id"] == "" {
		t.Fatalf("E4 pitch pass shape: %+v", rc)
	}
	// E7 软条件学生选择（A7）。
	reviewID, _ := rc["soft_review_id"].(string)
	_, rc = lessonPost(t, stub, "/agent/lesson/continue", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "review_id": reviewID, "student_choice": "keep_opinion"})
	lessonAssertOK(t, rc)
	if rc["transition"] != "soft_review_recorded" {
		t.Fatalf("E7 soft choice shape: %+v", rc)
	}
	// E8 偏好（s19 已 active brief）。
	_, rc = lessonPost(t, stub, "/agent/lesson/continue", base) // brief→versions
	if rc["transition"] != "phase_advanced" {
		t.Fatalf("versions continue: %+v", rc)
	}
	// E8 S19 单版「听过」确认（FIX-S19-YUE2-SINGLE-1：无 A/B 偏好）。
	_, rc = lessonPost(t, stub, "/agent/lesson/preference", map[string]any{"project_path": projectPath, "project_uuid": projectUUID, "preferred": "listened"})
	lessonAssertOK(t, rc)
	record := rc["record"].(map[string]any)
	if record["preference"] != "listened" || record["result"] != "passed" {
		t.Fatalf("E8 shape: %+v", rc)
	}
	// E10 快照列表（3 份：1 未过 + 2 过）+ E11 单份回看。
	_, rc = lessonDo(t, stub, http.MethodGet, "/agent/lesson/snapshots?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID+"&step_id=p1", nil)
	lessonAssertOK(t, rc)
	items := rc["items"].([]any)
	if len(items) != 3 {
		t.Fatalf("E10 shape: %d items", len(items))
	}
	firstItem := items[0].(map[string]any)
	_, rc = lessonDo(t, stub, http.MethodGet, "/agent/lesson/snapshot?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID+"&snapshot_id="+fmt.Sprint(firstItem["snapshot_id"]), nil)
	lessonAssertOK(t, rc)
	item := rc["item"].(map[string]any)
	if len(item["notes"].([]any)) != 3 {
		t.Fatalf("E11 shape: %+v", item)
	}
	// E12 completed（course 无 closing，s19 done 即全 done）。
	_, rc = lessonDo(t, stub, http.MethodGet, "/agent/lesson/summary?project_path="+strings.ReplaceAll(projectPath, "\\", "/")+"&project_uuid="+projectUUID, nil)
	lessonAssertOK(t, rc)
	if rc["completed"] != true || rc["exists"] != true {
		t.Fatalf("E12 completed shape: %+v", rc)
	}
}

// 引擎未配置（Server 字面量缺 lessonRun）→ 503 seam_not_configured。
func TestLessonEndpointsEngineMissing(t *testing.T) {
	server := &Server{}
	stub := httptest.NewServer(http.HandlerFunc(server.handleLessonStart))
	defer stub.Close()
	resp, err := http.Post(stub.URL, "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("engine missing status=%d", resp.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	lessonAssertErrCode(t, payload, "seam_not_configured")
}

// D-4 未就绪（New 的 env 注入路径无 bank）→ start 诚实披露 bank_not_ready。
// 621 S6：课程配置来自装配桥（fixture 课），不再依赖 lessonrun 缺省课程回落。
func TestLessonEndpointsBankNotReady(t *testing.T) {
	server := &Server{lessonRun: lessonrun.NewEngine(lessonrun.Options{Course: lessonUnit2CourseFromBridge(t)})}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.handleLessonStart(w, r)
	}))
	defer stub.Close()
	resp, err := http.Post(stub.URL, "application/json", strings.NewReader(`{"project_path":"x","project_uuid":"u"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	lessonAssertErrCode(t, payload, "bank_not_ready")
}

// ============================================================================
// 609-D 负对照修复：design 来源装配失败/空课程 → start 显式失败（不回落 DefaultCourse）
// ============================================================================

// lessonStartStub 用给定 server 构造只路由 /agent/lesson/start 的 httptest stub。
func lessonStartStub(t *testing.T, server *Server) *httptest.Server {
	t.Helper()
	stub := httptest.NewServer(http.HandlerFunc(server.handleLessonStart))
	t.Cleanup(stub.Close)
	return stub
}

// lessonAssemblyServerForTest 按当前 env（装配来源/设计源路径）走生产同口构造 server：
// 装配段（lessonAssembly）+ newLessonRunEngine（fake presets 让 start 可跑通）。
func lessonAssemblyServerForTest(t *testing.T, presets lessonrun.PresetRunner) *Server {
	t.Helper()
	server := &Server{}
	inputs := lessonAssemblyInputs()
	assembly := server.lessonAssembly(inputs)
	server.lessonRun = newLessonRunEngine(inputs, nil, presets, nil, assembly)
	return server
}

// repoDesignPath 返回 unit2 v3 设计源的绝对路径（零栈测试只读在卷数据）。
func repoDesignPath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(lessonPkgDir(t), "..", "..", "..", "coord", "lesson-designs", "music-creation-unit2", "design.v2.yaml")
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("design path abs: %v", err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Skipf("unit2 设计源不在卷（%v），装配来源测试跳过", err)
	}
	return abs
}

// TestLessonStartDesignAssemblyFailureExplicit（负对照修复）：design 来源 + 设计源不存在
// → start 必须显式失败 503 + error.code=course_unavailable，消息带设计源路径与原因；
// 不得 200、不得回落旧缺省课程/课程文档。
func TestLessonStartDesignAssemblyFailureExplicit(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "does-not-exist-design.yaml")
	t.Setenv("VIT_LESSON_ASSEMBLY_SOURCE", "design")
	t.Setenv("VIT_LESSON_DESIGN_PATH", badPath)
	server := lessonAssemblyServerForTest(t, &lessonFakePresets{})
	if server.lessonAssemblySrc != legameassembly.SourceDesign {
		t.Fatalf("装配来源须 design，got %q", server.lessonAssemblySrc)
	}
	if server.lessonAssemblyReason == "" {
		t.Fatalf("design 装配失败须记录原因（供 start 显式失败与日志披露）")
	}
	stub := lessonStartStub(t, server)
	status, payload := lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": filepath.Join(t.TempDir(), "proj.vit"),
		"project_uuid": "uuid-negctl-design",
	})
	if status == http.StatusOK {
		t.Fatalf("design 装配失败时 start 不得 200（禁止回落旧缺省课程），payload=%v", payload)
	}
	if status != http.StatusServiceUnavailable {
		t.Fatalf("design 装配失败时 start 须 503，got %d payload=%v", status, payload)
	}
	lessonAssertErrCode(t, payload, lessonCourseUnavailableCode)
	errObj, _ := payload["error"].(map[string]any)
	message := fmt.Sprint(errObj["message"])
	if !strings.Contains(message, badPath) {
		t.Fatalf("course_unavailable 消息须带设计源路径 %q，got %q", badPath, message)
	}
	if !strings.Contains(message, "read failed") {
		t.Fatalf("course_unavailable 消息须带失败摘要（read failed），got %q", message)
	}
}

// TestLessonStartDesignAssemblySuccess：design 来源 + 正常 unit2 设计源 → start 成功，
// 课程/内容来自设计源装配（21 步）。
func TestLessonStartDesignAssemblySuccess(t *testing.T) {
	designPath := repoDesignPath(t)
	t.Setenv("VIT_LESSON_ASSEMBLY_SOURCE", "design")
	t.Setenv("VIT_LESSON_DESIGN_PATH", designPath)
	server := lessonAssemblyServerForTest(t, &lessonFakePresets{})
	if server.lessonAssemblySrc != legameassembly.SourceDesign || server.lessonAssemblyReason != "" {
		t.Fatalf("design 正常装配须无失败原因，got source=%q reason=%q", server.lessonAssemblySrc, server.lessonAssemblyReason)
	}
	stub := lessonStartStub(t, server)
	status, payload := lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": filepath.Join(t.TempDir(), "proj.vit"),
		"project_uuid": "uuid-design-ok",
	})
	if status != http.StatusOK {
		t.Fatalf("design 正常装配 start 须 200，got %d payload=%v", status, payload)
	}
	session, _ := payload["session"].(map[string]any)
	steps, _ := session["steps"].([]any)
	if len(steps) != 21 {
		t.Fatalf("design 来源课程须 21 步（设计源课程配置），got %d", len(steps))
	}
	if first, _ := steps[0].(map[string]any); first["step_id"] != "s0_opening" {
		t.Fatalf("design 来源首步须 s0_opening，got %v", steps[0])
	}
}

// TestLessonStartDocumentSourceUnchanged：document 来源（缺省）行为零变化——start 成功，
// 且不触发 course_unavailable 前置失败。
func TestLessonStartDocumentSourceUnchanged(t *testing.T) {
	t.Setenv("VIT_LESSON_ASSEMBLY_SOURCE", "document")
	server := lessonAssemblyServerForTest(t, &lessonFakePresets{})
	if server.lessonAssemblySrc != legameassembly.SourceDocument || server.lessonAssemblyReason != "" {
		t.Fatalf("document 来源须无失败原因，got source=%q reason=%q", server.lessonAssemblySrc, server.lessonAssemblyReason)
	}
	if server.lessonCourseUnavailable() {
		t.Fatalf("document 来源不得触发 course_unavailable")
	}
	stub := lessonStartStub(t, server)
	status, payload := lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": filepath.Join(t.TempDir(), "proj.vit"),
		"project_uuid": "uuid-doc-ok",
	})
	if status != http.StatusOK {
		t.Fatalf("document 来源 start 须 200（行为零变化），got %d payload=%v", status, payload)
	}
}

// TestLessonStartDocumentAssemblyFailureExplicit（621 S6）：document 来源 + 课程文档
// 不存在 → start 必须显式失败 503 + error.code=course_unavailable，消息带文档路径与
// 原因；不得 200、不得回落旧缺省课程。
func TestLessonStartDocumentAssemblyFailureExplicit(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "does-not-exist-document.yaml")
	t.Setenv("VIT_LESSON_ASSEMBLY_SOURCE", "document")
	t.Setenv("VIT_LESSON_DOCUMENT_PATH", badPath)
	server := lessonAssemblyServerForTest(t, &lessonFakePresets{})
	if server.lessonAssemblySrc != legameassembly.SourceDocument {
		t.Fatalf("装配来源须 document，got %q", server.lessonAssemblySrc)
	}
	if server.lessonAssemblyReason == "" || !server.lessonCourseUnavailable() {
		t.Fatalf("document 装配失败须记录原因并判 course_unavailable（reason=%q）", server.lessonAssemblyReason)
	}
	stub := lessonStartStub(t, server)
	status, payload := lessonPost(t, stub, "/agent/lesson/start", map[string]any{
		"project_path": filepath.Join(t.TempDir(), "proj.vit"),
		"project_uuid": "uuid-negctl-document",
	})
	if status != http.StatusServiceUnavailable {
		t.Fatalf("document 装配失败时 start 须 503 course_unavailable（不得 200），got %d payload=%v", status, payload)
	}
	lessonAssertErrCode(t, payload, lessonCourseUnavailableCode)
	errObj, _ := payload["error"].(map[string]any)
	message := fmt.Sprint(errObj["message"])
	if !strings.Contains(message, badPath) {
		t.Fatalf("course_unavailable 消息须带课程文档路径 %q，got %q", badPath, message)
	}
}

// TestEmptyAssemblyDoesNotFallbackToDefaultCourse：直接单测 newLessonRunEngine——
// 空装配（Course nil）时不得产生「能跑旧缺省课程」的引擎：Start 必须失败
// （若回落旧缺省课程，一个 21 步会话会被成功建出）。
func TestEmptyAssemblyDoesNotFallbackToDefaultCourse(t *testing.T) {
	inputs := lessonAssemblyInputs()
	engine := newLessonRunEngine(inputs, nil, &lessonFakePresets{}, nil,
		&legameassembly.Assembly{Source: legameassembly.SourceDesign, LessonID: "design-unavailable"})
	if engine == nil {
		t.Fatalf("newLessonRunEngine 返回 nil 引擎")
	}
	receipt, err := engine.Start(filepath.Join(t.TempDir(), "proj.vit"), "uuid-empty-assembly", "")
	if err == nil || receipt != nil {
		t.Fatalf("空装配不得回落旧缺省课程并可开课：receipt=%+v", receipt)
	}
	if !strings.Contains(err.Error(), "course config") {
		t.Fatalf("期望空课程 validate 错误（非旧缺省课程），got %v", err)
	}
}
