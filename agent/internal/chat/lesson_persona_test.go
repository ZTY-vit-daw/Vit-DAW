package chat

// 537 LEGAME-PERSONA-1 单测：工程级画像存储（旧状态缺省语义 + 往返 + 跨工程
// 隔离）、前置对话流程机（一次说齐 / 跳过 / 三问上限 / 已发文本复用 / 封闭选
// 词）、有界注入、C 层开场白画像并入（缓存键随画像变化）与「实际模型请求携带
// 双方称呼和人设」断言。
//
// 测试卫生：工程夹具/画像/binding 全在 t.TempDir()；LLM 用 httptest 桩（不出
// 网、不读本机配置）；身份用 lessonPersonaIdentity 缝注入；课程引擎用既有 fake
// 预置/答题轨缝；问候与人设对话零课程写入（不触 lessonRun 写面）。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vit-daw-agent/internal/lessonrun"
)

// personaReceipt 消费面（flow 字段断言用 map[string]any 解码）。

// lessonPersonaTestServer 造带课程引擎 + 身份缝的服务器（不启真栈）。
func lessonPersonaTestServer(t *testing.T) (*Server, string, string) {
	t.Helper()
	server := &Server{lessonRun: lessonrun.NewEngine(lessonrun.Options{
		Course:      lessonOpenerKnowledgeCourse(),
		BankPath:    filepath.Join(lessonPkgDir(t), "..", "lessonrun", "testdata", "unit2-engine-bank.yaml"),
		CorpusPaths: []string{filepath.Join(lessonPkgDir(t), "..", "lessonbank", "testdata", "unit2-core-materials.readings.yaml")},
		Presets:     &lessonFakePresets{},
		Notes:       &lessonFakeNotes{byTrack: map[string][]lessonrun.SnapNote{}},
		Saver:       &lessonFakeSaver{},
	})}
	projectPath := filepath.Join(t.TempDir(), "lesson-persona-project.vit")
	projectUUID := "uuid-lesson-persona-chat"
	previous := lessonPersonaIdentity
	lessonPersonaIdentity = func(*Server, context.Context) (string, string) {
		return projectPath, projectUUID
	}
	t.Cleanup(func() { lessonPersonaIdentity = previous })
	return server, projectPath, projectUUID
}

// lessonPersonaChatTurn 发一轮拦截面对话；wantHandled=false 时断言未拦截。
func lessonPersonaChatTurn(t *testing.T, server *Server, text string, wantHandled bool) ChatResponse {
	t.Helper()
	resp, handled := server.handleLessonPersonaChat(context.Background(), "conv-persona-1", "", text, nil)
	if handled != wantHandled {
		t.Fatalf("turn %q handled = %v, want %v (reply=%q)", text, handled, wantHandled, resp.Reply)
	}
	return resp
}

// lessonPersonaFlowAt 读盘上当前 flow（拦截写穿后的权威状态）。
func lessonPersonaFlowAt(t *testing.T, projectPath, projectUUID string) lessonPersonaFlow {
	t.Helper()
	return loadLessonPersona(projectPath, projectUUID).Flow
}

// ---- 存储：旧状态缺省语义 / 往返 / 损坏容错 / 跨工程隔离 ----

func TestLessonPersonaStoreDefaultsAndRoundTrip(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "roundtrip.vit")
	projectUUID := "uuid-persona-store"

	// 旧工程（无 persona.json）= 缺省画像（「你」/Vit/空人设），合法态零迁移。
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.Status != lessonPersonaStatusDefault || persona.UserAddress != "" || persona.VitAddress != "" || persona.PersonaText != "" {
		t.Fatalf("旧工程缺省画像不成立: %+v", persona)
	}
	if got := lessonPersonaUserDisplay(persona); got != "你" {
		t.Fatalf("user display = %q, want 你", got)
	}
	if got := lessonPersonaVitDisplay(persona); got != "Vit" {
		t.Fatalf("vit display = %q, want Vit", got)
	}

	// 往返：保存 → 重新读取字段一致（含 flow 推进状态）。
	persona.UserAddress = "小林"
	persona.VitAddress = "阿维"
	persona.PersonaText = "像乐队里说话很直的朋友"
	persona.Status = lessonPersonaStatusCollected
	persona.Flow = lessonPersonaFlow{Stage: lessonPersonaStageQPersona, AskedText: "这局，你想跟什么样的人聊音乐？", AskedKind: lessonPersonaAskedPersona, AskedCount: 2}
	if err := saveLessonPersona(projectPath, projectUUID, persona); err != nil {
		t.Fatalf("save persona: %v", err)
	}
	reloaded := loadLessonPersona(projectPath, projectUUID)
	if reloaded.UserAddress != "小林" || reloaded.VitAddress != "阿维" || reloaded.PersonaText != "像乐队里说话很直的朋友" || reloaded.Status != lessonPersonaStatusCollected {
		t.Fatalf("往返字段不一致: %+v", reloaded)
	}
	if reloaded.Flow.Stage != lessonPersonaStageQPersona || reloaded.Flow.AskedText != "这局，你想跟什么样的人聊音乐？" || reloaded.Flow.AskedCount != 2 {
		t.Fatalf("往返 flow 不一致: %+v", reloaded.Flow)
	}
	if reloaded.SchemaVersion != lessonPersonaSchemaVersion {
		t.Fatalf("schema version 丢失: %q", reloaded.SchemaVersion)
	}

	// 旧记录字段缺失（只写部分字段）→ 其余字段按缺省语义（未知字段不致死）。
	partial := filepath.Join(t.TempDir(), "partial.vit")
	if err := os.WriteFile(mustLessonPersonaPath(t, partial, "uuid-partial"), []byte(`{"status":"collected","user_address":"小陈"}`), 0o600); err != nil {
		t.Fatalf("写部分字段画像: %v", err)
	}
	parsed := loadLessonPersona(partial, "uuid-partial")
	if parsed.UserAddress != "小陈" || parsed.VitAddress != "" || parsed.PersonaText != "" || parsed.Status != lessonPersonaStatusCollected {
		t.Fatalf("部分字段旧记录缺省语义不成立: %+v", parsed)
	}
}

// 损坏画像文件 fail-soft：按缺省画像继续（不 500、不阻断乐局对话）。
func TestLessonPersonaCorruptFileFallsBackToDefaults(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "corrupt.vit")
	projectUUID := "uuid-persona-corrupt"
	if err := os.WriteFile(mustLessonPersonaPath(t, projectPath, projectUUID), []byte("{not-json"), 0o600); err != nil {
		t.Fatalf("写损坏画像: %v", err)
	}
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.Status != lessonPersonaStatusDefault || lessonPersonaUserDisplay(persona) != "你" {
		t.Fatalf("损坏文件应回缺省画像: %+v", persona)
	}
}

func mustLessonPersonaPath(t *testing.T, projectPath, projectUUID string) string {
	t.Helper()
	path, err := lessonPersonaPath(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("resolve persona path: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir persona dir: %v", err)
	}
	return path
}

// 另一工程隔离：同目录两工程各自画像/流程互不串。
func TestLessonPersonaProjectIsolation(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	otherUUID := projectUUID + "-other"
	lessonOpenerWriteFixture(t, projectPath, otherUUID)

	lessonPersonaChatTurn(t, server, "先聊两句", true)
	// A 工程已进入 q_name；B 工程仍是 greeting（且互不可见对方的 asked_text）。
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageQName || flow.AskedCount != 1 {
		t.Fatalf("A 工程 flow = %+v, want q_name/1", flow)
	}
	if flow := effectiveLessonPersonaFlow(loadLessonPersona(projectPath, otherUUID), false); flow.Stage != lessonPersonaStageGreeting {
		t.Fatalf("B 工程 flow = %+v, want greeting", flow)
	}
	// B 工程直接开始不影响 A 的问题期（A 仍需作答）。
	lessonPersonaChatTurnAs(t, server, projectPath, otherUUID, "直接开始", true)
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageQName {
		t.Fatalf("B 工程收口不应影响 A 问题期: %+v", flow)
	}
	if persona := loadLessonPersona(projectPath, otherUUID); persona.Status != lessonPersonaStatusDefault || persona.Flow.Stage != lessonPersonaStageDone {
		t.Fatalf("B 工程直接开始 = 默认画像收口: %+v", persona)
	}
}

// lessonPersonaChatTurnAs 把身份缝切到指定工程发一轮（测试辅助）。
func lessonPersonaChatTurnAs(t *testing.T, server *Server, projectPath, projectUUID, text string, wantHandled bool) ChatResponse {
	t.Helper()
	previous := lessonPersonaIdentity
	lessonPersonaIdentity = func(*Server, context.Context) (string, string) {
		return projectPath, projectUUID
	}
	t.Cleanup(func() { lessonPersonaIdentity = previous })
	return lessonPersonaChatTurn(t, server, text, wantHandled)
}

// ---- flow 推导：旧工程/已开始乐局（进度恢复优先） ----

func TestLessonPersonaEffectiveFlowDefaults(t *testing.T) {
	persona := lessonPersona{SchemaVersion: lessonPersonaSchemaVersion, Status: lessonPersonaStatusDefault}
	if flow := effectiveLessonPersonaFlow(persona, false); flow.Stage != lessonPersonaStageGreeting {
		t.Fatalf("未开始乐局 flow = %q, want greeting", flow.Stage)
	}
	// 已有进度的乐局按原进度恢复：session 在场 → flow 恒为 done（不问候）。
	if flow := effectiveLessonPersonaFlow(persona, true); flow.Stage != lessonPersonaStageDone {
		t.Fatalf("已开始乐局 flow = %q, want done", flow.Stage)
	}
	// 持久化阶段优先于 greeting（刷新/重连复用同一阶段）。
	persona.Flow = lessonPersonaFlow{Stage: lessonPersonaStageQName, AskedText: "先自我介绍一下", AskedCount: 1}
	if flow := effectiveLessonPersonaFlow(persona, false); flow.Stage != lessonPersonaStageQName || flow.AskedText != "先自我介绍一下" {
		t.Fatalf("持久化阶段未复用: %+v", flow)
	}
}

// session 在场（真实引擎已 Start）→ 拦截面 done → 一切放行（进度恢复优先）。
func TestLessonPersonaStartedLessonBypassesGreeting(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	if _, err := server.lessonRun.Start(projectPath, projectUUID, ""); err != nil {
		t.Fatalf("start lesson: %v", err)
	}
	lessonPersonaChatTurn(t, server, "先聊两句", false)
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != "" {
		t.Fatalf("已开始乐局不得写 flow: %+v", flow)
	}
}

// ---- 拦截面：封闭选词 / 一次说齐 / 跳过 / 三问上限 / 已发文本复用 ----

// 非乐局工程（无 binding）：问候选词不拦截（普通工程零行为差异）。
func TestLessonPersonaNonLessonProjectNotIntercepted(t *testing.T) {
	server, _, _ := lessonPersonaTestServer(t) // 不写 binding
	lessonPersonaChatTurn(t, server, "先聊两句", false)
	lessonPersonaChatTurn(t, server, "直接开始", false)
}

// 问候期只吃封闭选词；其余文本放行（不偷普通会话轮）。
func TestLessonPersonaGreetingOnlyClosedWordForms(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonPersonaChatTurn(t, server, "这个工程是干什么用的？", false)
	resp := lessonPersonaChatTurn(t, server, "直接开始", true)
	if resp.StopReason != "lesson_persona_greeting_choice" {
		t.Fatalf("直接开始 stop=%q", resp.StopReason)
	}
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageDone || flow.AskedCount != 0 {
		t.Fatalf("直接开始应零问题收口: %+v", flow)
	}
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.Status != lessonPersonaStatusDefault || lessonPersonaUserDisplay(persona) != "你" || lessonPersonaVitDisplay(persona) != "Vit" {
		t.Fatalf("直接开始=默认画像: %+v", persona)
	}
}

// 一次说齐：首答含双方称呼+人设 → 直接收口，不问第二问，称呼不颠倒。
func TestLessonPersonaSpeakAllAtOnce(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)

	resp := lessonPersonaChatTurn(t, server, "先聊两句", true)
	if !strings.Contains(resp.Reply, "我叫Vit") || !strings.Contains(resp.Reply, "我怎么称呼你") {
		t.Fatalf("第一问缺称呼交换: %q", resp.Reply)
	}
	flow := lessonPersonaFlowAt(t, projectPath, projectUUID)
	if flow.Stage != lessonPersonaStageQName || flow.AskedCount != 1 || flow.AskedText != resp.Reply {
		t.Fatalf("第一问 flow = %+v (reply=%q)", flow, resp.Reply)
	}

	// 刷新/重连复用已发文本：盘上 asked_text 与已发文本一致（GET 面同源）。
	if flow.AskedText != lessonPersonaNameQuestion(loadLessonPersona(projectPath, projectUUID)) {
		t.Fatalf("asked_text 与问句模板不一致: %q", flow.AskedText)
	}

	done := lessonPersonaChatTurn(t, server, "叫我小林，我叫你阿维。你像我乐队里那个说话很直的朋友就行。", true)
	if done.StopReason != "lesson_persona_completed" {
		t.Fatalf("一次说齐 stop=%q", done.StopReason)
	}
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.UserAddress != "小林" || persona.VitAddress != "阿维" {
		t.Fatalf("称呼抽取颠倒/丢失: %+v", persona)
	}
	if persona.Status != lessonPersonaStatusCollected || !strings.Contains(persona.PersonaText, "说话很直的朋友") {
		t.Fatalf("人设未保留原意: %+v", persona)
	}
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageDone {
		t.Fatalf("说齐后 flow 应 done: %+v", flow)
	}
	// 完结后普通轮放行（不再拦截）。
	lessonPersonaChatTurn(t, server, "现在进度到哪了？", false)
}

// 两问起步：首答只有称呼 → 预设第二问；跳过 = 用已收集的部分信息 + 默认值收口
// （R1：status=collected + completed_via=skip，下游照常消费；不再钉死 default）。
func TestLessonPersonaTwoQuestionsThenSkip(t *testing.T) {
	previousPick := lessonPersonaPickPreset
	lessonPersonaPickPreset = func() string { return lessonPersonaPresetQuestions[0] }
	t.Cleanup(func() { lessonPersonaPickPreset = previousPick })

	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonPersonaChatTurn(t, server, "先聊两句", true)
	resp := lessonPersonaChatTurn(t, server, "叫我小林", true)
	if resp.Reply != lessonPersonaPresetQuestions[0] {
		t.Fatalf("第二问应为预设随机抽取: %q", resp.Reply)
	}
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageQPersona || flow.AskedCount != 2 {
		t.Fatalf("第二问 flow = %+v", flow)
	}
	done := lessonPersonaChatTurn(t, server, "跳过", true)
	if !strings.Contains(done.Reply, "小林") {
		t.Fatalf("跳过完结回话应带上已收集称呼: %q", done.Reply)
	}
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.UserAddress != "小林" || persona.VitAddress != "" || persona.PersonaText != "" {
		t.Fatalf("跳过=已收集称呼+其余缺省: %+v", persona)
	}
	if persona.Status != lessonPersonaStatusCollected || persona.CompletedVia != lessonPersonaCompletedViaSkip {
		t.Fatalf("跳过收口应 collected+skip（下游注入/开场白照常消费）: %+v", persona)
	}
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageDone {
		t.Fatalf("跳过后 flow 应 done: %+v", flow)
	}
}

// R1 端到端：先聊两句 → 只说称呼 → 跳过 → 开始后的工程聊天注入与 C 层开场白
// 都仍叫「小林」；Vit 沿用原名（不凭空造名）。
func TestLessonPersonaSkipKeepsGatheredInfoDownstream(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonPersonaChatTurn(t, server, "先聊两句", true)
	lessonPersonaChatTurn(t, server, "叫我小林就行", true)
	lessonPersonaChatTurn(t, server, "跳过吧", true)

	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.UserAddress != "小林" || persona.Status != lessonPersonaStatusCollected || persona.CompletedVia != lessonPersonaCompletedViaSkip {
		t.Fatalf("跳过应保留已收集称呼并收口: %+v", persona)
	}
	// 工程聊天注入：仍叫小林；Vit 沿用原名（缺省段不凭空注入）。
	requestContext := map[string]any{}
	server.injectLessonPersonaContext(context.Background(), requestContext)
	injected, ok := requestContext[lessonPersonaContextKey].(map[string]any)
	if !ok {
		t.Fatalf("跳过收口的画像应注入工程聊天: %+v", requestContext)
	}
	if injected["user_address"] != "小林" || injected["vit_address"] != "Vit" {
		t.Fatalf("注入称呼不一致: %+v", injected)
	}
	if text, _ := injected["persona_text"].(string); text != "" {
		t.Fatalf("跳过时未收集人设不得编造: %q", text)
	}
	// C 层开场白：system prompt 按称呼叫小林；不出现未给出的 Vit 别名。
	merged := lessonPersonaOpenerSystemPrompt("BASE", persona)
	if !strings.Contains(merged, "小林") {
		t.Fatalf("开场白画像段缺已收集称呼: %q", merged)
	}
	if strings.Contains(merged, "阿维") {
		t.Fatalf("开场白不得出现未收集的 Vit 别名: %q", merged)
	}
}

// R3：问候/跳过封闭词形比对前的归一化——带句末标点的选词仍能拦到；非封闭词形
// 原样放行（不偷普通会话轮）。
func TestLessonPersonaGreetingWordFormNormalization(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	// 带标点的直接开始 → 收口（此前精确匹配拦不到，问候门停住）。
	resp := lessonPersonaChatTurn(t, server, "直接开始吧。", true)
	if resp.StopReason != "lesson_persona_greeting_choice" {
		t.Fatalf("带标点「直接开始吧。」应拦到: stop=%q", resp.StopReason)
	}
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageDone {
		t.Fatalf("带标点直接开始应收口: %+v", flow)
	}

	// 重开一局（同工程新会话流：手写 greeting 重置）——带标点的先聊两句 → Q1。
	persona := loadLessonPersona(projectPath, projectUUID)
	persona.Flow = lessonPersonaFlow{Stage: lessonPersonaStageGreeting}
	if err := saveLessonPersona(projectPath, projectUUID, persona); err != nil {
		t.Fatalf("重置 flow: %v", err)
	}
	asked := lessonPersonaChatTurn(t, server, "先聊两句？", true)
	if !strings.Contains(asked.Reply, "我怎么称呼你") {
		t.Fatalf("带标点「先聊两句？」应问出第一问: %q", asked.Reply)
	}
	// 带标点的跳过 → 收口；非封闭词形（含标点但不在闭集）原样放行。
	skip := lessonPersonaChatTurn(t, server, "跳过！", true)
	if skip.StopReason != "lesson_persona_completed" {
		t.Fatalf("带标点「跳过！」应收口: stop=%q", skip.StopReason)
	}
	persona = loadLessonPersona(projectPath, projectUUID)
	persona.Flow = lessonPersonaFlow{Stage: lessonPersonaStageGreeting}
	if err := saveLessonPersona(projectPath, projectUUID, persona); err != nil {
		t.Fatalf("重置 flow: %v", err)
	}
	lessonPersonaChatTurn(t, server, "随便说说嘛。", false) // 非封闭词形 → 放行
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageGreeting {
		t.Fatalf("非封闭词形不得推进 flow: %+v", flow)
	}
}

// 三问上限：Q2 答案含糊触发澄清问（第三问）；封顶后下一答必完结，不出现第四问。
func TestLessonPersonaThreeQuestionCap(t *testing.T) {
	previousPick := lessonPersonaPickPreset
	lessonPersonaPickPreset = func() string { return lessonPersonaPresetQuestions[1] }
	t.Cleanup(func() { lessonPersonaPickPreset = previousPick })

	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	lessonPersonaChatTurn(t, server, "先聊两句", true) // Q1（count=1）
	lessonPersonaChatTurn(t, server, "嗯", true)       // 无称呼无人设 → Q2（count=2）
	resp := lessonPersonaChatTurn(t, server, "直", true)
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageQClarify || flow.AskedCount != 3 || flow.AskedKind != lessonPersonaAskedClarify {
		t.Fatalf("含糊答案应触发第三问（澄清）: %+v", flow)
	}
	if !strings.Contains(resp.Reply, "直") {
		t.Fatalf("澄清问应引用用户原话片段: %q", resp.Reply)
	}
	done := lessonPersonaChatTurn(t, server, "轻松点，别太客套", true)
	persona := loadLessonPersona(projectPath, projectUUID)
	if flow := lessonPersonaFlowAt(t, projectPath, projectUUID); flow.Stage != lessonPersonaStageDone || flow.AskedCount != 3 {
		t.Fatalf("第三问后必须收口且不再计数增长: %+v", flow)
	}
	if !strings.Contains(persona.PersonaText, "轻松点") || persona.Status != lessonPersonaStatusCollected {
		t.Fatalf("澄清补语未并入人设: %+v", persona)
	}
	_ = done
	// 封顶执法（防御面）：asked_count=3 时即使仍在问题态也不得再问。
	capped := lessonPersona{SchemaVersion: lessonPersonaSchemaVersion, Status: lessonPersonaStatusDefault,
		Flow: lessonPersonaFlow{Stage: lessonPersonaStageQName, AskedCount: lessonPersonaQuestionMax}}
	advance := server.lessonPersonaProcessAnswer(capped, capped.Flow, "随便", false)
	if advance.Flow.Stage != lessonPersonaStageDone || advance.Asked {
		t.Fatalf("封顶后不得再发问: %+v", advance)
	}
}

// ---- GET /agent/lesson/persona：回执形状（会话面问候门数据源） ----

func TestLessonPersonaReceiptEndpoint(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/agent/lesson/persona":
			server.handleLessonPersona(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)

	fetch := func() map[string]any {
		t.Helper()
		code, payload := lessonGet(t, stub, "/agent/lesson/persona?project_path="+strings.ReplaceAll(projectPath, "\\", "%5C")+"&project_uuid="+projectUUID)
		if code != http.StatusOK || payload["ok"] != true {
			t.Fatalf("persona receipt code=%d payload=%+v", code, payload)
		}
		return payload
	}
	// 旧工程（无画像文件）：stage=greeting、缺省称呼、started=false。
	payload := fetch()
	flow, _ := payload["flow"].(map[string]any)
	if flow["stage"] != lessonPersonaStageGreeting || flow["asked_count"] != float64(0) {
		t.Fatalf("旧工程 flow 回执: %+v", flow)
	}
	personaMap, _ := payload["persona"].(map[string]any)
	if personaMap["user_address"] != "你" || personaMap["vit_address"] != "Vit" || personaMap["is_default"] != true {
		t.Fatalf("旧工程 persona 回执: %+v", personaMap)
	}

	// 推进到问题期：asked_text 复用已发文本（刷新/重连恢复依据）。
	lessonPersonaChatTurn(t, server, "先聊两句", true)
	payload = fetch()
	flow = payload["flow"].(map[string]any)
	if flow["stage"] != lessonPersonaStageQName || flow["asked_text"] == "" {
		t.Fatalf("问题期 flow 回执: %+v", flow)
	}
	askedText, _ := flow["asked_text"].(string)
	if askedText != lessonPersonaFlowAt(t, projectPath, projectUUID).AskedText {
		t.Fatalf("回执 asked_text 与盘上不一致: %q", askedText)
	}

	// 乐局已开始：started=true 且 stage=done（进度恢复优先）。
	if _, err := server.lessonRun.Start(projectPath, projectUUID, ""); err != nil {
		t.Fatalf("start lesson: %v", err)
	}
	payload = fetch()
	if payload["started"] != true {
		t.Fatalf("started 应为 true: %+v", payload)
	}
	flow = payload["flow"].(map[string]any)
	if flow["stage"] != lessonPersonaStageDone {
		t.Fatalf("已开始乐局 stage 应 done: %+v", flow)
	}
}

// ---- 有界注入（工程聊天上下文 additive 键） ----

func TestLessonPersonaContextInjection(t *testing.T) {
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	requestContext := map[string]any{}

	// 缺省画像：不注入（缺省=现有行为，注入缺省值只会稀释上下文）。
	server.injectLessonPersonaContext(context.Background(), requestContext)
	if _, exists := requestContext[lessonPersonaContextKey]; exists {
		t.Fatalf("缺省画像不得注入: %+v", requestContext)
	}

	// 已收集画像：注入有界字段（双方称呼 + 人设 + 边界说明）。
	persona := loadLessonPersona(projectPath, projectUUID)
	persona.UserAddress = "小林"
	persona.VitAddress = "阿维"
	persona.PersonaText = "像乐队里说话很直的朋友"
	persona.Status = lessonPersonaStatusCollected
	if err := saveLessonPersona(projectPath, projectUUID, persona); err != nil {
		t.Fatalf("save persona: %v", err)
	}
	server.injectLessonPersonaContext(context.Background(), requestContext)
	injected, ok := requestContext[lessonPersonaContextKey].(map[string]any)
	if !ok {
		t.Fatalf("画像未注入: %+v", requestContext)
	}
	if injected["user_address"] != "小林" || injected["vit_address"] != "阿维" {
		t.Fatalf("注入称呼不一致: %+v", injected)
	}
	if !strings.Contains(injected["persona_text"].(string), "说话很直") {
		t.Fatalf("注入人设缺原意: %+v", injected)
	}
	note, _ := injected["render_note"].(string)
	if !strings.Contains(note, "只影响称呼") {
		t.Fatalf("注入缺边界说明: %+v", injected)
	}
	// 已存在不覆盖（additive 语义）。
	requestContext[lessonPersonaContextKey] = "kept"
	server.injectLessonPersonaContext(context.Background(), requestContext)
	if requestContext[lessonPersonaContextKey] != "kept" {
		t.Fatal("既有键不得覆盖")
	}
}

// ---- LLM 现场组织问句：成功采用 / 失败回退预设 / 请求携带用户原话 ----

func TestLessonPersonaLLMQuestionWithPresetFallback(t *testing.T) {
	t.Setenv(lessonPersonaLLMEnvVar, "1")
	previousPick := lessonPersonaPickPreset
	lessonPersonaPickPreset = func() string { return lessonPersonaPresetQuestions[2] }
	t.Cleanup(func() { lessonPersonaPickPreset = previousPick })
	previousTimeout := lessonPersonaLLMTimeout
	lessonPersonaLLMTimeout = 300 * time.Millisecond
	t.Cleanup(func() { lessonPersonaLLMTimeout = previousTimeout })

	server, _, _ := lessonPersonaTestServer(t)

	// 1) 关闭开关（缺省）：不调 LLM，直接预设。
	t.Setenv(lessonPersonaLLMEnvVar, "")
	advance := server.lessonPersonaAskPersonaQuestion(lessonPersona{Flow: lessonPersonaFlow{AskedCount: 1}}, "叫我小林")
	if advance.Reply != lessonPersonaPresetQuestions[2] {
		t.Fatalf("关闭时应回退预设: %q", advance.Reply)
	}

	// 2) 开启 + 合法输出：采用现场问句。
	t.Setenv(lessonPersonaLLMEnvVar, "1")
	good := &lessonOpenerLLMStub{reply: "那写旋律的时候你想跟我怎么搭？"}
	lessonOpenerUseLLM(t, server, good)
	advance = server.lessonPersonaAskPersonaQuestion(lessonPersona{Flow: lessonPersonaFlow{AskedCount: 1}}, "叫我小林")
	if advance.Reply != good.reply {
		t.Fatalf("应采用现场问句: %q", advance.Reply)
	}
	body := good.requestAt(0)
	userText := lessonPersonaStubUserText(t, body)
	if !strings.Contains(userText, "叫我小林") {
		t.Fatalf("现场问句请求未携带用户原话: %s", userText)
	}

	// 3) 开启 + 输出非法形状（两句）→ 回退预设。
	bad := &lessonOpenerLLMStub{reply: "那你想让我是什么样的人呢？比如朋友还是老师？"}
	lessonOpenerUseLLM(t, server, bad)
	advance = server.lessonPersonaAskPersonaQuestion(lessonPersona{Flow: lessonPersonaFlow{AskedCount: 1}}, "叫我小林")
	if advance.Reply != lessonPersonaPresetQuestions[2] {
		t.Fatalf("非法形状应回退预设: %q", advance.Reply)
	}

	// 4) 开启 + 超时 → 回退预设（总预算内返回）。
	slow := &lessonOpenerLLMStub{reply: "那写旋律的时候你想跟我怎么搭？", sleep: 700 * time.Millisecond}
	lessonOpenerUseLLM(t, server, slow)
	started := time.Now()
	advance = server.lessonPersonaAskPersonaQuestion(lessonPersona{Flow: lessonPersonaFlow{AskedCount: 1}}, "叫我小林")
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("超时回退耗时过长: %v", elapsed)
	}
	if advance.Reply != lessonPersonaPresetQuestions[2] {
		t.Fatalf("超时应回退预设: %q", advance.Reply)
	}
}

func lessonPersonaStubUserText(t *testing.T, body map[string]any) string {
	t.Helper()
	messages, _ := body["messages"].([]any)
	if len(messages) < 2 {
		t.Fatalf("现场问句请求缺 messages: %+v", body)
	}
	user, _ := messages[1].(map[string]any)
	text, _ := user["content"].(string)
	return text
}

func TestValidateLessonPersonaQuestion(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		valid bool
	}{
		{name: "合法单句", raw: "那写旋律的时候你想跟我怎么搭？", valid: true},
		{name: "空", raw: "  ", valid: false},
		{name: "过短", raw: "为啥？", valid: false},
		{name: "两句", raw: "你想跟我怎么搭？说说看。", valid: false},
		{name: "列表", raw: "- 你想跟我怎么搭？", valid: false},
		{name: "引号包裹", raw: "「你想跟我怎么搭？」", valid: false},
		{name: "超长", raw: strings.Repeat("搭", lessonPersonaLLMMaxRunes+1) + "？", valid: false},
	}
	for _, testCase := range cases {
		if got := validateLessonPersonaQuestion(testCase.raw); (got != "") != testCase.valid {
			t.Fatalf("%s: valid=%v got=%q", testCase.name, testCase.valid, got)
		}
	}
}

// ---- C 层开场白：画像并入 system prompt + 缓存键随画像变化 + 模型请求断言 ----

const lessonPersonaOpenerReply = "小林同学，先听开头四个音，比较它们的音高有没有变化。"

// 实际模型请求携带双方称呼和人设；画像变化 → 新缓存键（重新调用）；画像不变 →
// 缓存命中（不重复调用）。
func TestLessonOpenerCarriesPersonaAndCacheKeyFollows(t *testing.T) {
	resetLessonOpenerCache()
	t.Setenv(lessonOpenerEnvVar, "1")
	server, projectPath, projectUUID := lessonPersonaTestServer(t)
	lessonOpenerWriteFixture(t, projectPath, projectUUID)
	if _, err := server.lessonRun.Start(projectPath, projectUUID, ""); err != nil {
		t.Fatalf("start lesson: %v", err)
	}
	if _, err := server.lessonRun.Continue(projectPath, projectUUID, "", ""); err != nil {
		t.Fatalf("continue opening: %v", err)
	}

	writePersona := func(user, vit, text string) {
		t.Helper()
		persona := loadLessonPersona(projectPath, projectUUID)
		persona.UserAddress, persona.VitAddress, persona.PersonaText = user, vit, text
		persona.Status = lessonPersonaStatusCollected
		if err := saveLessonPersona(projectPath, projectUUID, persona); err != nil {
			t.Fatalf("save persona: %v", err)
		}
	}

	// 无画像（旧工程缺省）：正常生成，请求不含画像段。
	llmStub := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	lessonOpenerUseLLM(t, server, llmStub)
	if got := server.lessonOpenerFor(context.Background(), projectPath, projectUUID, "s1"); got != lessonOpenerGoodReply {
		t.Fatalf("缺省画像 opener = %q", got)
	}
	if strings.Contains(lessonPersonaStubSystemText(t, llmStub.requestAt(0)), "工程级画像") {
		t.Fatalf("缺省画像不得改写 system prompt: %s", lessonPersonaStubSystemText(t, llmStub.requestAt(0)))
	}

	// 画像 A（小林/阿维/直朋友）：请求 system 携带双方称呼与人设。
	writePersona("小林", "阿维", "像乐队里说话很直的朋友")
	llmStubA := &lessonOpenerLLMStub{reply: lessonPersonaOpenerReply}
	lessonOpenerUseLLM(t, server, llmStubA)
	if got := server.lessonOpenerFor(context.Background(), projectPath, projectUUID, "s1"); got != lessonPersonaOpenerReply {
		t.Fatalf("画像 A opener = %q", got)
	}
	systemA := lessonPersonaStubSystemText(t, llmStubA.requestAt(0))
	for _, required := range []string{"小林", "阿维", "说话很直的朋友", "工程级画像"} {
		if !strings.Contains(systemA, required) {
			t.Fatalf("开场白请求 system 缺 %q: %s", required, systemA)
		}
	}
	// 画像不变 → 缓存命中（不重复调用）。
	if got := server.lessonOpenerFor(context.Background(), projectPath, projectUUID, "s1"); got != lessonPersonaOpenerReply {
		t.Fatalf("画像 A 缓存命中 opener = %q", got)
	}
	if llmStubA.callCount() != 1 {
		t.Fatalf("画像不变应命中缓存（调用 1 次），got %d", llmStubA.callCount())
	}

	// 画像 B（换称呼）→ 新缓存键 → 重新调用。
	writePersona("小陈", "阿维", "像个温和的老师，说话别太客套")
	llmStubB := &lessonOpenerLLMStub{reply: lessonOpenerGoodReply}
	lessonOpenerUseLLM(t, server, llmStubB)
	if got := server.lessonOpenerFor(context.Background(), projectPath, projectUUID, "s1"); got != lessonOpenerGoodReply {
		t.Fatalf("画像 B opener = %q", got)
	}
	systemB := lessonPersonaStubSystemText(t, llmStubB.requestAt(0))
	if !strings.Contains(systemB, "小陈") || !strings.Contains(systemB, "温和的老师") {
		t.Fatalf("画像 B 请求未携带新画像: %s", systemB)
	}
	if strings.Contains(systemB, "说话很直的朋友") {
		t.Fatalf("画像 B 不得残留画像 A: %s", systemB)
	}
}

func lessonPersonaStubSystemText(t *testing.T, body map[string]any) string {
	t.Helper()
	messages, _ := body["messages"].([]any)
	if len(messages) < 2 {
		t.Fatalf("请求缺 messages: %+v", body)
	}
	system, _ := messages[0].(map[string]any)
	text, _ := system["content"].(string)
	return text
}

// 画像指纹：内容变化 → 指纹变化（缓存键换键依据）。
func TestLessonPersonaDigestChangesWithContent(t *testing.T) {
	base := lessonPersona{UserAddress: "小林", VitAddress: "阿维", PersonaText: "直"}
	changed := base
	changed.PersonaText = "温和"
	if lessonPersonaDigest(base) == lessonPersonaDigest(changed) {
		t.Fatal("画像变化后指纹不得相同")
	}
	if lessonPersonaDigest(base) != lessonPersonaDigest(base) {
		t.Fatal("同画像指纹应稳定")
	}
}

// 开场白画像后缀：缺省段不并入；全空返回原样。
func TestLessonPersonaOpenerSystemPrompt(t *testing.T) {
	base := "BASE"
	if got := lessonPersonaOpenerSystemPrompt(base, lessonPersona{}); got != base {
		t.Fatalf("空画像应原样返回: %q", got)
	}
	merged := lessonPersonaOpenerSystemPrompt(base, lessonPersona{UserAddress: "小林", PersonaText: "直"})
	if !strings.HasPrefix(merged, base) || !strings.Contains(merged, "小林") || !strings.Contains(merged, "直") {
		t.Fatalf("画像后缀缺失: %q", merged)
	}
	// R4：越界字段（手改 persona.json）注入前重申截断——称呼 ≤16、人设 ≤160。
	oversized := lessonPersona{
		UserAddress: strings.Repeat("林", lessonPersonaAddressMax+4),
		VitAddress:  strings.Repeat("维", lessonPersonaAddressMax+4),
		PersonaText: strings.Repeat("直", lessonPersonaTextMax+40),
	}
	bounded := lessonPersonaOpenerSystemPrompt(base, oversized)
	if runes := strings.Count(bounded, "林"); runes > lessonPersonaAddressMax {
		t.Fatalf("称呼未按上限截断: %d 字", runes)
	}
	if runes := strings.Count(bounded, "维"); runes > lessonPersonaAddressMax {
		t.Fatalf("Vit 别名未按上限截断: %d 字", runes)
	}
	if runes := strings.Count(bounded, "直"); runes > lessonPersonaTextMax {
		t.Fatalf("人设未按上限截断: %d 字", runes)
	}
}

// lessonGet 发 GET 并解析 JSON 回执（persona 端点测试用）。
func lessonGet(t *testing.T, stub *httptest.Server, path string) (int, map[string]any) {
	t.Helper()
	response, err := stub.Client().Get(stub.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer response.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("GET %s decode: %v", path, err)
	}
	return response.StatusCode, payload
}
