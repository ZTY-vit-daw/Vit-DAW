package chat

// 524 LESSON-INJECT-ASSEMBLY-1 装配断言：server 装配段把 517 SoftReviewer 与
// 522 TempoReader 注入 lessonrun 引擎（沿 516 chat 侧装配测试先例）。内核缝
// 在→TempoReader 生效（行为级：读缝可达——真 lessonpreset 实现经装配产出
// 打到内核发送缝并读回 bpm）/缝断→不注入；llm 配→reviewer 非 nil（经真实
// New() 装配线核对 Source 缺省、ConversationID 空）/未配→nil。
// 测试卫生：零进程、零 LLM 调用、零落盘（config 只读；会话零触碰）。

import (
	"context"
	"reflect"
	"testing"

	"vit-daw-agent/internal/lessonrun"
	"vit-daw-agent/internal/shadow"
)

// lessonInjectFakeKernel 是装配测试的最小内核传输桩：记录命令；get_project_state
// 带 music_context.tempo_bpm（522 读缝的真实回包形态），其余一律 ok。
type lessonInjectFakeKernel struct {
	commands []string
}

func (f *lessonInjectFakeKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	f.commands = append(f.commands, name)
	if name == "get_project_state" {
		return map[string]any{"status": "ok", "state": map[string]any{
			"music_context": map[string]any{"tempo_bpm": 96.0},
		}}, nil
	}
	return map[string]any{"status": "ok"}, nil
}

func (f *lessonInjectFakeKernel) count(cmd string) int {
	n := 0
	for _, c := range f.commands {
		if c == cmd {
			n++
		}
	}
	return n
}

// TestLessonAssemblyInjectsRealTempoReaderWhenKernelSeamWired（524 目标 1，
// TempoReader 缝在腿）：内核发送缝在→装配产出真 lessonpreset 速度读缝——
// 行为级「读缝可达」：装配产出的 reader 真实打到内核发送缝并读回运行时 bpm；
// 引擎侧按生产 :666 同型表达式注入后，Engine.tempo 持有真实现（非 fake）。
func TestLessonAssemblyInjectsRealTempoReaderWhenKernelSeamWired(t *testing.T) {
	fake := &lessonInjectFakeKernel{}
	server := &Server{lessonKernelSendOverride: fake.send}

	reader := server.lessonTempoReader()
	if reader == nil {
		t.Fatal("server assembly produced nil TempoReader despite a wired kernel send seam")
	}

	// 行为腿（读缝可达）：真 kernelTempoReader 经发送缝取回运行时速度。
	bpm, ok := reader.ProjectTempoBPM(lessonrun.PresetTarget{ProjectPath: "p.vit", ProjectUUID: "uuid-inject"})
	if !ok || bpm != 96 {
		t.Fatalf("assembled TempoReader read: bpm=%v ok=%v, want 96/true", bpm, ok)
	}
	if got := fake.count("get_project_state"); got != 1 {
		t.Fatalf("tempo read should issue exactly one get_project_state, got %d", got)
	}

	// 引擎侧：与生产装配行同型表达式注入后，Engine.tempo 非 nil 且是
	// lessonpreset 真实现（Engine.tempo 为未导出字段且本卡文件域不含
	// lessonrun、不能加访问器——只读反射核对类型，不写入、不绕语义）。
	engine := newLessonRunEngineFromEnv(nil, server.lessonPresetRunner(), server.lessonTempoReader())
	if engine == nil {
		t.Fatal("newLessonRunEngineFromEnv returned nil engine")
	}
	field := reflect.ValueOf(engine).Elem().FieldByName("tempo")
	if !field.IsValid() {
		t.Fatal("lessonrun.Engine has no tempo field (522 seam removed?)")
	}
	if field.IsNil() {
		t.Fatal("engine tempo seam is nil: assembly did not inject the real TempoReader")
	}
	got := field.Elem().Type()
	if got.PkgPath() != "" || got.Name() != "" {
		t.Fatalf("engine tempo seam is named type %s, want unnamed pointer to unexported pointee", got)
	}
	pointee := got.Elem()
	if pointee.PkgPath() != "vit-daw-agent/internal/lessonpreset" || pointee.Name() != "kernelTempoReader" {
		t.Fatalf("engine holds %s, want pointer to the real lessonpreset kernelTempoReader", got)
	}
}

// TestLessonAssemblyNilKernelKeepsTempoReaderUninjected（TempoReader 缝断腿）：
// 内核发送缝未接=不注入速度读缝，引擎保持 loop 拒配 fail-closed 的既有披露。
func TestLessonAssemblyNilKernelKeepsTempoReaderUninjected(t *testing.T) {
	server := &Server{}
	if reader := server.lessonTempoReader(); reader != nil {
		t.Fatalf("nil kernel must keep the tempo seam uninjected, got %T", reader)
	}
	engine := newLessonRunEngineFromEnv(nil, nil)
	field := reflect.ValueOf(engine).Elem().FieldByName("tempo")
	if !field.IsValid() || !field.IsNil() {
		t.Fatal("uninjected assembly must keep engine tempo nil (honest fail-closed loop disclosure)")
	}
}

// TestLessonAssemblyInjectsSoftReviewerWhenLLMConfigured（524 目标 1，
// SoftReviewer 配置在腿）：llm 缝与引擎配置可得→经真实 New() 装配线，引擎
// reviewer 非 nil 且是 lessonrun.LLMSoftReviewer；Source 用缺省、ConversationID
// 留空（引擎级单例口径）。env 三件套保证无盘机器上配置完整（与
// automation_clarify_handoff_test.go 同先例；有盘机器读盘即完整）。
func TestLessonAssemblyInjectsSoftReviewerWhenLLMConfigured(t *testing.T) {
	t.Setenv("VIT_AGENT_LLM_BASE_URL", "http://127.0.0.1:9/v1")
	t.Setenv("VIT_AGENT_LLM_API_KEY", "test-key")
	t.Setenv("VIT_AGENT_LLM_MODEL", "test-model")

	server := New(nil, shadow.New(nil), nil)
	if server == nil || server.lessonRun == nil {
		t.Fatal("New returned nil server/engine")
	}
	field := reflect.ValueOf(server.lessonRun).Elem().FieldByName("reviewer")
	if !field.IsValid() {
		t.Fatal("lessonrun.Engine has no reviewer field (517 seam removed?)")
	}
	if field.IsNil() {
		t.Fatal("assembly did not inject the soft reviewer despite a configured llm seam")
	}
	if got := field.Elem().Type(); got != reflect.TypeFor[*lessonrun.LLMSoftReviewer]() {
		t.Fatalf("engine reviewer is %s, want *lessonrun.LLMSoftReviewer", got)
	}
	reviewerValue := field.Elem().Elem() // 接口→指针→结构体（未导出字段只读）
	if source := reviewerValue.FieldByName("source").String(); source != lessonrun.SoftReviewSource {
		t.Fatalf("reviewer source %q, want default %q", source, lessonrun.SoftReviewSource)
	}
	if id := reviewerValue.FieldByName("conversationID").String(); id != "" {
		t.Fatalf("reviewer conversationID %q, want empty (engine-level singleton)", id)
	}
}

// TestLessonAssemblyNilLLMKeepsSoftReviewerUninjected（SoftReviewer 未配腿）：
// llm 缝未接=不注入评议实现，引擎 reviewer 保持 nil=seam_not_configured
// 诚实披露（与 PresetRunner 同型）。
func TestLessonAssemblyNilLLMKeepsSoftReviewerUninjected(t *testing.T) {
	server := &Server{}
	if reviewer := server.lessonSoftReviewer(); reviewer != nil {
		t.Fatalf("nil llm must keep the soft reviewer uninjected, got %T", reviewer)
	}
	engine := newLessonRunEngineFromEnv(nil, nil)
	field := reflect.ValueOf(engine).Elem().FieldByName("reviewer")
	if !field.IsValid() || !field.IsNil() {
		t.Fatal("uninjected assembly must keep engine reviewer nil (honest not-configured disclosure)")
	}
}
