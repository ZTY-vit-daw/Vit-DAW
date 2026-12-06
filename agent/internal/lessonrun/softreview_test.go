package lessonrun

// 517 LESSON-SOFTREVIEW-1 测试（零栈 + 假 LLM，契约 §4.4）：
//   - 假 LLM 两态（不过/通过）走引擎全流程：记录落 soft_reviews、评议原文另
//     存可取、摘要不含原文、「继续」仍可用（A7 四红线）；
//   - 畸形 JSON → fail-honest（Pass=nil+原因）不崩；
//   - 输入组装断言：请求体只含文本事实（无音频字段）；
//   - A14 分账：真实 llm.Client 缝（httptest 假端点）产生独立 Source 用量行。
//
// 测试卫生：会话/原文/遥测全写 t.TempDir()（遥测经 VIT_AGENT_LLM_TELEMETRY_PATH
// 显式指到临时目录）；零真实 LLM 调用。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/config"
	"vit-daw-agent/internal/llm"
)

// ---- fakes ----

// fakeRawReviewer 是 RawSoftReviewer 假实现（两态/原文/错误可编程）。
type fakeRawReviewer struct {
	verdict SoftReviewVerdict
	raw     string
	err     error
	gotReq  SoftReviewRequest
	calls   int
}

func (f *fakeRawReviewer) ReviewWithRaw(req SoftReviewRequest) (SoftReviewVerdict, string, error) {
	f.calls++
	f.gotReq = req
	if f.err != nil {
		return SoftReviewVerdict{}, "", f.err
	}
	return f.verdict, f.raw, nil
}

// capturingCompleter 是 llm.RequestCompleter 假实现（捕获请求做输入组装断言）。
type capturingCompleter struct {
	gotCfg config.EngineConfig
	gotReq llm.Request
	calls  int
	resp   llm.Response
	err    error
}

func (c *capturingCompleter) CompleteRequest(ctx context.Context, cfg config.EngineConfig, req llm.Request) (llm.Response, error) {
	c.calls++
	c.gotCfg = cfg
	c.gotReq = req
	if c.err != nil {
		return llm.Response{}, c.err
	}
	return c.resp, nil
}

// ---- helpers ----

func softBool(b bool) *bool { return &b }

// reachPendingSoftReview 驱动引擎到「实践音高步过 → 软条件 pending + node_done」
// （复用 engine_test 的假内核装置与合法片段），返回 review_id。
func reachPendingSoftReview(t *testing.T, f *engineFixture) string {
	t.Helper()
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	ans, err := f.engine.SubmitAnswer(f.path, f.uuid, "", "B", nil)
	if err != nil || ans.Outcome != "correct" {
		t.Fatalf("setup objective: %v %+v", err, ans)
	}
	if _, err := f.engine.EnterStep(f.path, f.uuid, "p1", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatalf("brief→rhythm: %v", err)
	}
	f.notes.byTrack["答题一"] = validRhythm
	if _, err := f.engine.SubmitPractice(f.path, f.uuid, PhaseRhythm, "", ""); err != nil {
		t.Fatalf("rhythm submit: %v", err)
	}
	f.notes.byTrack["答题一"] = validFreeCurve
	pr, err := f.engine.SubmitPractice(f.path, f.uuid, PhasePitch, "", "第一句想往上走")
	if err != nil || pr.Outcome != "node_done" || pr.SoftReviewID == "" {
		t.Fatalf("pending review setup: %v %+v", err, pr)
	}
	return pr.SoftReviewID
}

func sessionStateOf(t *testing.T, f *engineFixture) *SessionState {
	t.Helper()
	rc, err := f.engine.State(f.path, f.uuid)
	if err != nil || !rc.Exists || rc.State == nil {
		t.Fatalf("state read: %v %+v", err, rc)
	}
	return rc.State
}

// ---- 1. 解析器两态/fail-honest（纯函数） ----

func TestParseSoftReviewTextStates(t *testing.T) {
	pass := parseSoftReviewText(`{"pass": true, "comment": "方向感成立", "reasons": ["有升有降"]}`)
	if pass.Pass == nil || !*pass.Pass || pass.Comment != "方向感成立" || len(pass.Reasons) != 1 {
		t.Fatalf("pass=true state: %+v", pass)
	}
	fail := parseSoftReviewText(`{"pass": false, "comment": "方向感未成立", "reasons": []}`)
	if fail.Pass == nil || *fail.Pass || fail.Comment != "方向感未成立" {
		t.Fatalf("pass=false state: %+v", fail)
	}
	nilVerdict := parseSoftReviewText(`{"pass": null, "comment": "事实不足", "reasons": ["缺参照"]}`)
	// 显式 null=无法判定，实现如实前置原因（fail-honest 披露），原理由保留在后。
	if nilVerdict.Pass != nil || len(nilVerdict.Reasons) != 2 || !strings.Contains(nilVerdict.Reasons[0], "无法判定") || nilVerdict.Reasons[1] != "缺参照" {
		t.Fatalf("pass=null state: %+v", nilVerdict)
	}
	fenced := parseSoftReviewText("```json\n{\"pass\": true, \"comment\": \"ok\"}\n```")
	if fenced.Pass == nil || !*fenced.Pass {
		t.Fatalf("fenced json: %+v", fenced)
	}
	malformed := parseSoftReviewText("这不是 JSON")
	if malformed.Pass != nil || len(malformed.Reasons) != 1 || !strings.Contains(malformed.Reasons[0], "无法判定") {
		t.Fatalf("malformed must fail honest: %+v", malformed)
	}
	noPass := parseSoftReviewText(`{"comment": "只有评语"}`)
	if noPass.Pass != nil || !strings.Contains(noPass.Reasons[0], "无法判定") {
		t.Fatalf("missing pass must be indeterminable: %+v", noPass)
	}
}

// ---- 2. 输入组装断言（无音频字段，A7 红线） ----

func TestSoftReviewInputAssemblyNoAudio(t *testing.T) {
	capture := &capturingCompleter{resp: llm.Response{Text: `{"pass": true, "comment": "ok"}`}}
	r := NewLLMSoftReviewer(SoftReviewOptions{
		Completer:      capture,
		Config:         config.EngineConfig{BaseURL: "http://example.invalid/v1", APIKey: "k", DefaultModel: "m"},
		ConversationID: "conv-assemble",
	})
	req := SoftReviewRequest{
		StepID:             "p1",
		Facts:              []string{"拍数=8（合计）=通过", "形态=undulating=通过"},
		ConditionText:      "旋律走向自然",
		StudentExplanation: "第一句想往上走",
	}
	v, raw, err := r.ReviewWithRaw(req)
	if err != nil || v.Pass == nil || !*v.Pass || raw != capture.resp.Text {
		t.Fatalf("review: %v %+v raw=%q", err, v, raw)
	}
	if capture.calls != 1 {
		t.Fatalf("completer calls = %d", capture.calls)
	}
	// 消息形状：system + user 两条；user 内容=请求 JSON。
	if len(capture.gotReq.Messages) != 2 || capture.gotReq.Messages[0].Role != "system" || capture.gotReq.Messages[1].Role != "user" {
		t.Fatalf("messages shape: %+v", capture.gotReq.Messages)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(capture.gotReq.Messages[1].Content), &payload); err != nil {
		t.Fatalf("user payload json: %v", err)
	}
	// 字段闭集：只含文本事实四键（契约 §4.4），多一键都算输入污染。
	got := make(map[string]bool)
	for k := range payload {
		got[k] = true
	}
	want := map[string]bool{"step_id": true, "facts": true, "condition_text": true, "student_explanation": true}
	for k := range want {
		if !got[k] {
			t.Fatalf("missing input key %q: %v", k, payload)
		}
	}
	for k := range got {
		if !want[k] {
			t.Fatalf("unexpected input key %q (音频或越界字段禁入): %v", k, payload)
		}
	}
	// 全请求面无音频词位（red line 扫描：audio/notes/clip/波形载体词）。
	for _, m := range capture.gotReq.Messages {
		for _, banned := range []string{"audio", "notes", "clip", "wav", "pcm"} {
			if strings.Contains(strings.ToLower(m.Content), banned) {
				t.Fatalf("banned audio-ish token %q in message role=%s", banned, m.Role)
			}
		}
	}
	// A14 分账：独立 Source 标签 + conversation 维度。
	if capture.gotReq.Metadata.Source != SoftReviewSource {
		t.Fatalf("telemetry source = %q", capture.gotReq.Metadata.Source)
	}
	if capture.gotReq.Metadata.ConversationID != "conv-assemble" {
		t.Fatalf("conversation id = %q", capture.gotReq.Metadata.ConversationID)
	}
	if !capture.gotReq.PreferJSON {
		t.Fatal("PreferJSON must be set for verdict parsing")
	}
}

// ---- 3. A14 用量行（真实 llm.Client 缝 + httptest 假端点） ----

func TestSoftReviewUsageLineRecorded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"pass\": false, \"comment\": \"方向感未成立\"}"}}],"usage":{"prompt_tokens":12,"completion_tokens":5}}`))
	}))
	defer server.Close()

	telemetry := filepath.Join(t.TempDir(), "telemetry.jsonl")
	t.Setenv("VIT_AGENT_LLM_TELEMETRY_PATH", telemetry)

	r := NewLLMSoftReviewer(SoftReviewOptions{
		Completer:      &llm.Client{HTTPClient: server.Client()},
		Config:         config.EngineConfig{BaseURL: server.URL + "/v1", APIKey: "test", DefaultModel: "test-model"},
		ConversationID: "conv-a14",
	})
	v, _, err := r.ReviewWithRaw(SoftReviewRequest{StepID: "p1", Facts: []string{"f=1"}})
	if err != nil || v.Pass == nil || *v.Pass {
		t.Fatalf("review: %v %+v", err, v)
	}
	data, err := os.ReadFile(telemetry)
	if err != nil {
		t.Fatalf("telemetry read: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("telemetry lines = %d (评议轮应恰好一行用量)", len(lines))
	}
	var rec struct {
		Source         string `json:"source"`
		ConversationID string `json:"conversation_id"`
		Model          string `json:"model"`
		Usage          struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("telemetry decode: %v", err)
	}
	if rec.Source != SoftReviewSource || rec.ConversationID != "conv-a14" || rec.Model != "test-model" {
		t.Fatalf("A14 分账字段: %+v", rec)
	}
	if rec.Usage.InputTokens != 12 || rec.Usage.OutputTokens != 5 || rec.Error != "" {
		t.Fatalf("usage line: %+v", rec)
	}
}

// ---- 4. 假 LLM 两态·「不过」：记录落 soft_reviews + 摘要不含原文 + 继续仍可用 ----

func TestSoftReviewNotPassRecordedAndContinueAvailable(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	reviewID := reachPendingSoftReview(t, f)

	// 回填前后 Steps 面不变（评议只记录红线）。
	before := sessionStateOf(t, f)
	stepsBefore := fmtSteps(before)

	raw := "RAW-VERDICT-ORIGINAL-TEXT-SHOULD-NOT-LEAK"
	reviewer := &fakeRawReviewer{verdict: SoftReviewVerdict{
		Pass: softBool(false), Comment: "方向感还不稳", Reasons: []string{"后半段平直"},
	}, raw: raw}
	v, err := ReviewAndRecord(f.engine, reviewer, f.path, f.uuid, reviewID)
	if err != nil || v.Pass == nil || *v.Pass {
		t.Fatalf("review round: %v %+v", err, v)
	}
	if reviewer.calls != 1 || reviewer.gotReq.StudentExplanation != "第一句想往上走" || len(reviewer.gotReq.Facts) == 0 {
		t.Fatalf("request assembly from pending row: %+v", reviewer.gotReq)
	}

	after := sessionStateOf(t, f)
	if fmtSteps(after) != stepsBefore {
		t.Fatalf("verdict must not touch steps: before=%s after=%s", stepsBefore, fmtSteps(after))
	}
	if len(after.SoftReviews) != 1 {
		t.Fatalf("soft reviews = %d", len(after.SoftReviews))
	}
	row := after.SoftReviews[0]
	if row.Status != SoftReviewReviewed || row.Pass == nil || *row.Pass || row.Verdict != "方向感还不稳" || len(row.Reasons) != 1 {
		t.Fatalf("backfilled row: %+v", row)
	}
	if row.StudentChoice != "" {
		t.Fatalf("choice must stay empty until student decides: %+v", row)
	}
	foundRef := false
	for _, rec := range after.Records {
		for _, ref := range rec.SoftReviews {
			if ref.ReviewID == reviewID && ref.Status == SoftReviewReviewed {
				foundRef = true
			}
		}
	}
	if !foundRef {
		t.Fatal("record ref not backfilled to reviewed")
	}
	// 原文按 review_id 另存可取；会话摘要（session.json 全文）不含原文文字。
	doc, err := f.engine.SoftReviewRaw(f.path, f.uuid, reviewID)
	if err != nil || doc.RawText != raw || doc.StepID != "p1" {
		t.Fatalf("raw doc: %v %+v", err, doc)
	}
	sessionBytes, err := os.ReadFile(SessionPath(mustAgentRoot(t, f.path, f.uuid)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sessionBytes), raw) {
		t.Fatal("raw verdict text leaked into session summary (摘要不含原文红线)")
	}
	// E13 恢复读：Pass 布尔持久化往返（旧记录缺省 nil 语义不受影响）。
	reloaded := sessionStateOf(t, f)
	if reloaded.SoftReviews[0].Pass == nil || *reloaded.SoftReviews[0].Pass {
		t.Fatalf("pass roundtrip: %+v", reloaded.SoftReviews[0])
	}
	// 「继续」永远可用：reviewed 评议仍收学生选择（A7），不驱动迁移。
	cont, err := f.engine.Continue(f.path, f.uuid, reviewID, "keep_opinion")
	if err != nil || cont.Transition != "soft_review_recorded" || cont.StudentChoice != "keep_opinion" {
		t.Fatalf("continue after verdict: %v %+v", err, cont)
	}
	afterChoice := sessionStateOf(t, f)
	if afterChoice.SoftReviews[0].StudentChoice != "keep_opinion" || afterChoice.SoftReviews[0].Status != SoftReviewReviewed {
		t.Fatalf("choice on reviewed row: %+v", afterChoice.SoftReviews[0])
	}
	if fmtSteps(afterChoice) != stepsBefore {
		t.Fatalf("choice must not touch steps: %s", fmtSteps(afterChoice))
	}
	// 重复评议拒收（不覆盖既有评议）。
	if _, err := ReviewAndRecord(f.engine, reviewer, f.path, f.uuid, reviewID); err == nil {
		t.Fatal("second review round must be rejected")
	}
}

// ---- 5. 假 LLM 畸形回执：fail-honest（Pass=nil+原因）不崩、可继续 ----

func TestSoftReviewMalformedJSONFailHonest(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	reviewID := reachPendingSoftReview(t, f)

	reviewer := &fakeRawReviewer{verdict: parseSoftReviewText("模型抽风输出不是 JSON"), raw: "模型抽风输出不是 JSON"}
	v, err := ReviewAndRecord(f.engine, reviewer, f.path, f.uuid, reviewID)
	if err != nil {
		t.Fatalf("fail-honest must not error: %v", err)
	}
	if v.Pass != nil || len(v.Reasons) == 0 || !strings.Contains(v.Reasons[0], "无法判定") {
		t.Fatalf("indeterminable verdict: %+v", v)
	}
	st := sessionStateOf(t, f)
	row := st.SoftReviews[0]
	if row.Status != SoftReviewReviewed || row.Pass != nil || len(row.Reasons) == 0 {
		t.Fatalf("fail-honest row: %+v", row)
	}
	// 原文（畸形文本）同样另存可取。
	doc, err := f.engine.SoftReviewRaw(f.path, f.uuid, reviewID)
	if err != nil || doc.RawText != "模型抽风输出不是 JSON" {
		t.Fatalf("malformed raw doc: %v %+v", err, doc)
	}
	// 「继续」仍可用。
	if _, err := f.engine.Continue(f.path, f.uuid, reviewID, "proceed"); err != nil {
		t.Fatalf("continue after fail-honest: %v", err)
	}
}

// ---- 6. LLM 传输失败：如实上抛，不落半份记录 ----

func TestSoftReviewTransportErrorHonest(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	reviewID := reachPendingSoftReview(t, f)

	reviewer := &fakeRawReviewer{err: &Error{Code: ErrCodeSeamNotConfigured, Message: "llm down"}}
	if _, err := ReviewAndRecord(f.engine, reviewer, f.path, f.uuid, reviewID); err == nil {
		t.Fatal("transport error must surface")
	}
	st := sessionStateOf(t, f)
	if st.SoftReviews[0].Status != SoftReviewPending {
		t.Fatalf("record must stay pending on llm failure: %+v", st.SoftReviews[0])
	}
	if _, err := f.engine.SoftReviewRaw(f.path, f.uuid, reviewID); err == nil {
		t.Fatal("no raw doc should exist on llm failure")
	}
}

// ---- 7. LLMSoftReviewer 直连假 completer 的畸形回执（不经过引擎） ----

func TestLLMSoftReviewerMalformedFailHonest(t *testing.T) {
	capture := &capturingCompleter{resp: llm.Response{Text: "<html>bad</html>"}}
	r := NewLLMSoftReviewer(SoftReviewOptions{Completer: capture})
	v, raw, err := r.ReviewWithRaw(SoftReviewRequest{StepID: "p1"})
	if err != nil || v.Pass != nil || len(v.Reasons) == 0 || raw != "<html>bad</html>" {
		t.Fatalf("fail-honest via completer: %v %+v raw=%q", err, v, raw)
	}
	// 未注入 completer = seam_not_configured 结构化错误。
	empty := NewLLMSoftReviewer(SoftReviewOptions{})
	if _, _, err := empty.ReviewWithRaw(SoftReviewRequest{}); err == nil {
		t.Fatal("missing completer must error")
	}
}

// fmtSteps 投影 Steps 面（比较用，顺序敏感）。
func fmtSteps(st *SessionState) string {
	parts := make([]string, 0, len(st.Steps))
	for _, s := range st.Steps {
		parts = append(parts, s.StepID+":"+s.State+":"+s.Phase+":"+s.Result)
	}
	return strings.Join(parts, "|")
}
