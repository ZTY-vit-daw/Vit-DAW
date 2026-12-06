package chat

// LESSON-LLM-OPENER-1 单测：开关关/开、超时/报错静默回退、禁用词/超长丢弃、
// 缓存命中不重复调用、非 work/非法步种不生成。
//
// 测试卫生：工程夹具与乐局文档/绑定全在 t.TempDir()；LLM 用 httptest 桩
// （不读本机 ~/.vit/config.json、不出网、不启真栈）；每次用例前清进程内缓存。

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/llm"
)

// lessonOpenerTestDocument 是最小可解析乐局文档（只覆盖开场白需要的材料面）。
const lessonOpenerTestDocument = `schema_version: vit.lesson_document.v0
id: lesson-opener-test
revision: 1
title: 旋律写作模拟课
lesson_id: unit2
brief:
  audience: 高二学生
materials: {}
bank:
  file: bank.yaml
course:
  steps:
    - id: s0_opening
      kind: opening
      title: 开场讲解
      teach:
        points:
          - 先听开头四个音
        text: 欢迎来到旋律写作模拟课。
    - id: s1
      kind: knowledge
      title: 知识点 1：同音反复
      teach:
        points:
          - 先听开头四个音，比较音高
          - 再看谱例第 1–2 小节
        text: 同音反复：同一个音连续出现，音高保持不变。
        score:
          ref: material-score-s1
          bars: [1, 2]
        audition:
          - ref: material-audio-s1
            bars: [1, 2]
            listen_for: 音高有没有变化
    - id: s20_closing
      kind: closing
      title: 收局
`

// lessonOpenerLLMStub 是 LLM 桩：记录请求体，按配置返回正常文本/HTTP 错误/慢响应。
type lessonOpenerLLMStub struct {
	mu       sync.Mutex
	requests []map[string]any
	reply    string
	status   int
	sleep    time.Duration
}

func (f *lessonOpenerLLMStub) server(t *testing.T) *httptest.Server {
	t.Helper()
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.requests = append(f.requests, body)
		reply, status, sleep := f.reply, f.status, f.sleep
		f.mu.Unlock()
		if sleep > 0 {
			time.Sleep(sleep)
		}
		if status != 0 {
			http.Error(w, "stub model error", status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": reply}}},
		})
	}))
	t.Cleanup(stub.Close)
	return stub
}

func (f *lessonOpenerLLMStub) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *lessonOpenerLLMStub) requestAt(index int) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	if index < 0 || index >= len(f.requests) {
		return nil
	}
	return f.requests[index]
}

// lessonOpenerTestServer 造一个只挂 enter_step 的 httptest server（复用 511 的
// fake 预置/答题轨缝），并返回可直接注入 LLM 桩的 *Server。
func lessonOpenerTestServer(t *testing.T, course *lessonrun.CourseConfig) (*httptest.Server, *Server, string, string) {
	t.Helper()
	server := &Server{lessonRun: lessonrun.NewEngine(lessonrun.Options{
		Course:      course,
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &lessonFakePresets{},
		Notes:       &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}},
		Saver:       &lessonFakeSaver{},
	})}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/enter_step":
			server.handleLessonEnterStep(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)
	projectPath := filepath.Join(t.TempDir(), "lesson-opener-project.vit")
	return stub, server, projectPath, "uuid-lesson-opener-chat"
}

// lessonOpenerUseLLM 把 server 接到 LLM 桩 + 桩引擎配置（不读本机配置）。
func lessonOpenerUseLLM(t *testing.T, server *Server, llmStub *lessonOpenerLLMStub) {
	t.Helper()
	httpStub := llmStub.server(t)
	server.llm = &llm.Client{HTTPClient: httpStub.Client()}
	cfg := config.EngineConfig{BaseURL: httpStub.URL + "/v1", APIKey: "test-key", DefaultModel: "test-model"}
	previous := lessonOpenerResolveEngine
	lessonOpenerResolveEngine = func(*Server) (config.EngineConfig, bool) { return cfg, true }
	t.Cleanup(func() { lessonOpenerResolveEngine = previous })
}

// lessonOpenerWriteFixture 写好乐局文档与工程绑定（agentRoot 在 t.TempDir() 内）。
func lessonOpenerWriteFixture(t *testing.T, projectPath, projectUUID string) string {
	t.Helper()
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "lesson-document.v0.yaml")
	if err := os.WriteFile(docPath, []byte(lessonOpenerTestDocument), 0o644); err != nil {
		t.Fatalf("写乐局文档夹具: %v", err)
	}
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读乐局文档夹具: %v", err)
	}
	root, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("解析 agent 存储根: %v", err)
	}
	if err := lessondoc.SaveBinding(root, lessondoc.Binding{
		LessonID:       "unit2",
		DocumentSHA256: lessondoc.DocumentSHA256(data),
		SchemaVersion:  lessondoc.SchemaVersionV0,
		Source:         lessondoc.BindingSourceLoaded,
		BoundAt:        time.Now().UTC().Format(time.RFC3339),
		DocumentPath:   docPath,
	}); err != nil {
		t.Fatalf("写工程绑定: %v", err)
	}
	return docPath
}

// lessonOpenerAdvanceToKnowledge 启动课程并推进到 s1（knowledge teach 相）。
func lessonOpenerAdvanceToKnowledge(t *testing.T, server *Server, projectPath, projectUUID string) {
	t.Helper()
	if _, err := server.lessonRun.Start(projectPath, projectUUID, ""); err != nil {
		t.Fatalf("start lesson: %v", err)
	}
	if _, err := server.lessonRun.Continue(projectPath, projectUUID, "", ""); err != nil {
		t.Fatalf("continue opening: %v", err)
	}
}

// lessonOpenerKnowledgeCourse 是单测课程（opening → knowledge → closing）。
func lessonOpenerKnowledgeCourse() *lessonrun.CourseConfig {
	return &lessonrun.CourseConfig{LessonID: lessonrun.LessonIDUnit2, Steps: []lessonrun.StepConfig{
		{StepID: "s0_opening", Kind: lessonrun.KindOpening, Title: "开场讲解"},
		{StepID: "s1", Kind: lessonrun.KindKnowledge, Title: "知识点 1：同音反复", KnowledgePoint: "s1"},
		{StepID: "s20_closing", Kind: lessonrun.KindClosing, Title: "收局"},
	}}
}

// lessonOpenerEnterStepWork 发一次 enter_step（work/review）并断言 200。
func lessonOpenerEnterStep(t *testing.T, stub *httptest.Server, projectPath, projectUUID, stepID, mode string) map[string]any {
	t.Helper()
	code, receipt := lessonPost(t, stub, "/agent/lesson/enter_step", map[string]any{
		"project_path": projectPath, "project_uuid": projectUUID, "step_id": stepID, "mode": mode,
	})
	if code != http.StatusOK {
		t.Fatalf("enter_step %s %s code=%d receipt=%+v", stepID, mode, code, receipt)
	}
	if receipt["ok"] != true {
		t.Fatalf("enter_step %s %s not ok: %+v", stepID, mode, receipt)
	}
	return receipt
}

const lessonOpenerGoodReply = "先听开头四个音，比较它们的音高有没有变化。"

// 开关关闭（默认）：不调 LLM、回执无 opener 键，enter_step 逐字成功。
func TestLessonOpenerDisabledByDefault(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "")
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
	lessonOpenerUseLLM(t, server, llmStub)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

	receipt := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	if _, has := receipt["opener"]; has {
		t.Fatalf("开关关闭时不得注入 opener: %+v", receipt)
	}
	if llmStub.callCount() != 0 {
		t.Fatalf("开关关闭时不得调用 LLM，got %d", llmStub.callCount())
	}
}

// 开关打开：opener 进入回执；请求体=教师人设 system + 只含已核对材料的 user，
// max_tokens=220，且材料里不给内部 ref ID。
func TestLessonOpenerEnabledAddsOpener(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
	lessonOpenerUseLLM(t, server, llmStub)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

	receipt := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	if receipt["opener"] != lessonOpenerGoodReply {
		t.Fatalf("opener = %v, want %q (%+v)", receipt["opener"], lessonOpenerGoodReply, receipt)
	}
	// 回执原有字段（step/teach 等）不被破坏：仍是完整 EnterReceipt 形状。
	if receipt["mode"] != "work" || receipt["step"] == nil {
		t.Fatalf("enter_step 既有回执字段丢失: %+v", receipt)
	}
	if llmStub.callCount() != 1 {
		t.Fatalf("应恰好调用一次 LLM，got %d", llmStub.callCount())
	}
	body := llmStub.requestAt(0)
	if body == nil {
		t.Fatal("LLM 桩未记录请求体")
	}
	if tokens, _ := body["max_tokens"].(float64); int(tokens) != lessonOpenerMaxTokens {
		t.Fatalf("max_tokens = %v, want %d", body["max_tokens"], lessonOpenerMaxTokens)
	}
	messages, _ := body["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("messages 应为 system+user 两条: %+v", messages)
	}
	system, _ := messages[0].(map[string]any)
	user, _ := messages[1].(map[string]any)
	systemText, _ := system["content"].(string)
	userText, _ := user["content"].(string)
	if system["role"] != "system" || !strings.Contains(systemText, "你是 Vit") || !strings.Contains(systemText, "只输出你对学生说的开场话本身") {
		t.Fatalf("system prompt 未按教师人设首版下发: %q", systemText)
	}
	for _, required := range []string{"旋律写作模拟课", "高二学生", "知识点 1：同音反复", "先听开头四个音，比较音高", "同音反复：同一个音连续出现"} {
		if !strings.Contains(userText, required) {
			t.Fatalf("备课材料缺 %q: %s", required, userText)
		}
	}
	for _, forbidden := range []string{"material-score-s1", "material-audio-s1", "k-main", "question_id"} {
		if strings.Contains(userText, forbidden) {
			t.Fatalf("备课材料泄露内部标识 %q: %s", forbidden, userText)
		}
	}
}

// 超时：静默回退（无 opener），enter_step 仍成功且在预算内返回。
func TestLessonOpenerTimeoutFallsBack(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	previousTimeout := lessonOpenerTimeout
	lessonOpenerTimeout = 120 * time.Millisecond
	t.Cleanup(func() { lessonOpenerTimeout = previousTimeout })

	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply, sleep: 700 * time.Millisecond}
	stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
	lessonOpenerUseLLM(t, server, llmStub)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

	started := time.Now()
	receipt := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("超时回退耗时过长: %v", elapsed)
	}
	if _, has := receipt["opener"]; has {
		t.Fatalf("LLM 超时不得注入 opener: %+v", receipt)
	}
	if receipt["mode"] != "work" || receipt["step"] == nil {
		t.Fatalf("超时不得影响 enter_step 成功回执: %+v", receipt)
	}
}

// LLM 报错：静默回退（无 opener），enter_step 仍成功。
func TestLessonOpenerLLMErrorFallsBack(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply, status: http.StatusInternalServerError}
	stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
	lessonOpenerUseLLM(t, server, llmStub)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

	receipt := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	if _, has := receipt["opener"]; has {
		t.Fatalf("LLM 报错不得注入 opener: %+v", receipt)
	}
	if receipt["mode"] != "work" || receipt["step"] == nil {
		t.Fatalf("LLM 报错不得影响 enter_step 成功回执: %+v", receipt)
	}
}

// 禁用词输出：整条丢弃（不缓存、不注入）。
func TestLessonOpenerRejectsForbiddenWords(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	forbiddenReplies := []string{
		"先听开头四个音，我们按讲稿来。",
		"先看材料里说的谱例，再比较音高。",
		"这一步的答案是 A.，先听开头四个音。",
	}
	for _, reply := range forbiddenReplies {
		llmStub := &lessonOpenerLLMStub{reply: reply}
		stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
		lessonOpenerUseLLM(t, server, llmStub)
		lessonOpenerWriteFixture(t, projectPath, projectUUID)
		lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

		receipt := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
		if _, has := receipt["opener"]; has {
			t.Fatalf("禁用词输出 %q 不得注入 opener: %+v", reply, receipt)
		}
		if cached, ok := lessonOpenerCached(lessonOpenerCacheKey(projectUUID, "s1", "any")); ok || cached != "" {
			t.Fatalf("不合格输出不得进入缓存: %q", cached)
		}
	}
}

// validateLessonOpener：形状/超长/换行/内部串/元话语逐项丢弃。
func TestValidateLessonOpener(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		want  string
		valid bool
	}{
		{name: "合法短句", raw: "  " + lessonOpenerGoodReply + "\n", want: lessonOpenerGoodReply, valid: true},
		{name: "空", raw: "   ", valid: false},
		{name: "过短", raw: "先听四个音", valid: false},
		{name: "过长", raw: strings.Repeat("音", lessonOpenerMaxRunes+1), valid: false},
		{name: "换行过多", raw: "先听开头四个音\n比较他们的音高\n再看谱例\n最后说结论", valid: false},
		{name: "Markdown 标题", raw: "# 先听开头四个音，比较音高变化。", valid: false},
		{name: "Markdown 列表", raw: "- 先听开头四个音，比较音高变化。", valid: false},
		{name: "内部串 step_", raw: "先听 step_1 的开头四个音，比较音高。", valid: false},
		{name: "内部串 asset", raw: "先听 asset 音频的开头四个音，比较音高。", valid: false},
		{name: "内部串题号", raw: "先看题号，再听开头四个音并比较音高。", valid: false},
		{name: "元话语讲稿", raw: "先听开头四个音，讲稿里说它们一样。", valid: false},
		{name: "元话语材料", raw: "先听开头四个音，材料里说它们一样。", valid: false},
	}
	for _, testCase := range cases {
		text, ok := validateLessonOpener(testCase.raw)
		if ok != testCase.valid {
			t.Fatalf("%s: valid = %v, want %v (text=%q)", testCase.name, ok, testCase.valid, text)
		}
		if ok && text != testCase.want {
			t.Fatalf("%s: text = %q, want %q", testCase.name, text, testCase.want)
		}
	}
}

// 缓存命中不重复调用：同一工程/步/文档 hash 的第二次进入不调 LLM。
func TestLessonOpenerCacheHitSkipsSecondCall(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	stub, server, projectPath, projectUUID := lessonOpenerTestServer(t, lessonOpenerKnowledgeCourse())
	lessonOpenerUseLLM(t, server, llmStub)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonOpenerAdvanceToKnowledge(t, server, projectPath, projectUUID)

	first := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	second := lessonOpenerEnterStep(t, stub, projectPath, projectUUID, "s1", "work")
	if first["opener"] != lessonOpenerGoodReply || second["opener"] != lessonOpenerGoodReply {
		t.Fatalf("两次回执 opener 不一致: %v / %v", first["opener"], second["opener"])
	}
	if llmStub.callCount() != 1 {
		t.Fatalf("缓存命中不得重复调用 LLM，got %d", llmStub.callCount())
	}
	// 换工程 uuid（缓存键不同）→ 重新调用（新键不共享旧结果）。
	lessonOpenerWriteFixture(t, projectPath, projectUUID+"-other")
	if got := server.lessonOpenerFor(context.Background(), projectPath, projectUUID+"-other", "s1"); got != lessonOpenerGoodReply {
		t.Fatalf("新缓存键应重新生成，got %q", got)
	}
	if llmStub.callCount() != 2 {
		t.Fatalf("新缓存键应再次调用 LLM，got %d", llmStub.callCount())
	}
}

// 缓存键形状：project_uuid|step_id|document_sha256。
func TestLessonOpenerCacheKeyShape(t *testing.T) {
	if got := lessonOpenerCacheKey("uuid-1", "s1", "sha256"); got != "uuid-1|s1|sha256" {
		t.Fatalf("cache key = %q", got)
	}
}

// 非 work / 非 opening|knowledge：直接返回原回执，不调 LLM。
func TestLessonOpenerSkipsIneligibleReceipts(t *testing.T) {
	resetLessonOpenerCache()
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	server := &Server{llm: &llm.Client{}}
	lessonOpenerUseLLM(t, server, llmStub)
	projectPath := filepath.Join(t.TempDir(), "ineligible.vit")
	projectUUID := "uuid-ineligible"

	receipts := []*lessonrun.EnterReceipt{
		{Envelope: lessonrun.Envelope{OK: true}, Mode: "review", Step: lessonrun.StepView{StepID: "s1", Kind: lessonrun.KindKnowledge}},
		{Envelope: lessonrun.Envelope{OK: true}, Mode: "redo", Step: lessonrun.StepView{StepID: "s1", Kind: lessonrun.KindKnowledge}},
		{Envelope: lessonrun.Envelope{OK: true}, Mode: "work", Step: lessonrun.StepView{StepID: "s20_closing", Kind: lessonrun.KindClosing}},
	}
	request := lessonEnterStepRequest{lessonProjectRequest: lessonProjectRequest{ProjectPath: projectPath, ProjectUUID: projectUUID}}
	for _, receipt := range receipts {
		// 先打开开关，证明「不生成」来自 mode/kind 门槛而不是开关。
		t.Setenv(lessonOpenerEnvVar, "1")
		got := server.lessonEnterStepReceipt(context.Background(), request, receipt)
		if gotReceipt, ok := got.(*lessonrun.EnterReceipt); !ok || gotReceipt != receipt {
			t.Fatalf("%s/%s 应原样返回回执（未生成 opener），got %#v", receipt.Mode, receipt.Step.Kind, got)
		}
	}
	if llmStub.callCount() != 0 {
		t.Fatalf("不合格门槛不得调用 LLM，got %d", llmStub.callCount())
	}
}
