package chat

// 516 LESSON-WIRING-1 装配断言与缺省解析测试：server 装配段给 lessonrun 引擎
// 注入的是 lessonpreset 真实现（经薄适配层），非 nil、非 fake；三个内容 env
// 未设时缺省路径存在性门控解析。测试卫生：写入全在 t.TempDir()；零进程、
// 零 LLM；coord 产物只读不写（AGENTS §5/§10）。

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"vit-daw-agent/internal/lessonpreset"
	"vit-daw-agent/internal/lessonrun"
)

// lessonWiringFakeKernel 是装配测试的最小内核传输桩（记录命令；A1 链全部 ok）。
// 与 lessonpreset 包的 fakeKernel 无关（跨包，本包内无同名冲突）。
type lessonWiringFakeKernel struct {
	commands []string
	nextID   int
}

func (f *lessonWiringFakeKernel) send(_ context.Context, cmd map[string]any) (map[string]any, error) {
	name, _ := cmd["cmd"].(string)
	f.commands = append(f.commands, name)
	switch name {
	case "get_project_state":
		return map[string]any{"status": "ok", "tracks": []any{}}, nil
	case "add_track":
		f.nextID++
		return map[string]any{"status": "ok", "track_id": fmt.Sprintf("wt%d", f.nextID)}, nil
	default:
		return map[string]any{"status": "ok"}, nil
	}
}

func (f *lessonWiringFakeKernel) count(cmd string) int {
	n := 0
	for _, c := range f.commands {
		if c == cmd {
			n++
		}
	}
	return n
}

// TestLessonWiringServerAssemblyInjectsRealPresetRunner 装配断言（卡 516 目标 3）：
// server 装配路径产出的引擎持有非 nil PresetRunner，且动态类型是
// lessonpreset.RunPresetRunner（真实现适配器，非 fake）；行为腿经装配产出的
// 适配器执行 A1 命令链（真 lessonpreset 脚本逻辑在跑，非 fake 回执）。
func TestLessonWiringServerAssemblyInjectsRealPresetRunner(t *testing.T) {
	fake := &lessonWiringFakeKernel{}
	server := &Server{lessonKernelSendOverride: fake.send}

	runner := server.lessonPresetRunner()
	if runner == nil {
		t.Fatal("server assembly produced nil PresetRunner despite a wired kernel send seam")
	}
	adapter, ok := runner.(*lessonpreset.RunPresetRunner)
	if !ok {
		t.Fatalf("server PresetRunner is not the real lessonpreset adapter: %T", runner)
	}

	engine := newLessonRunEngineFromEnv(nil, server.lessonPresetRunner())
	if engine == nil {
		t.Fatal("newLessonRunEngineFromEnv returned nil engine")
	}
	// Engine.presets 是 lessonrun 包未导出字段（511 契约 §4.3 缝宿主，本卡文件
	// 域不含 lessonrun、不能加访问器）：装配断言用只读反射核对类型，不写入、
	// 不绕语义。
	field := reflect.ValueOf(engine).Elem().FieldByName("presets")
	if !field.IsValid() {
		t.Fatal("lessonrun.Engine has no presets field (511 §4.3 seam removed?)")
	}
	if field.IsNil() {
		t.Fatal("engine presets seam is nil: assembly did not inject the real PresetRunner")
	}
	if got := field.Elem().Type(); got != reflect.TypeFor[*lessonpreset.RunPresetRunner]() {
		t.Fatalf("engine holds %s, want the real *lessonpreset.RunPresetRunner", got)
	}

	// 行为腿：装配产出的适配器执行 A1 全链（get_project_state + 4×
	// add_track/rename_track/set_mute）。
	receipt, err := adapter.PresetAnswerArea(lessonrun.PresetTarget{ProjectPath: "p.vit", ProjectUUID: "uuid-wiring"})
	if err != nil {
		t.Fatalf("A1 through server-assembled adapter: %v", err)
	}
	if len(receipt.TracksAdded) != len(lessonpreset.AnswerTrackNames) || !receipt.AllMuted || !receipt.ExistingContentUntouched {
		t.Fatalf("A1 receipt through server assembly: %+v", receipt)
	}
	for _, cmd := range []string{"get_project_state", "add_track", "rename_track", "set_mute"} {
		want := 1
		if cmd != "get_project_state" {
			want = len(lessonpreset.AnswerTrackNames)
		}
		if got := fake.count(cmd); got != want {
			t.Fatalf("command %s count %d, want %d", cmd, got, want)
		}
	}
}

// TestLessonWiringNilKernelKeepsSeamUninjected：内核发送缝未接=不注入
// PresetRunner，引擎保持 preset_failed not-configured 的既有诚实披露。
func TestLessonWiringNilKernelKeepsSeamUninjected(t *testing.T) {
	server := &Server{}
	if runner := server.lessonPresetRunner(); runner != nil {
		t.Fatalf("nil kernel must keep the preset seam uninjected, got %T", runner)
	}
	engine := newLessonRunEngineFromEnv(nil, nil)
	field := reflect.ValueOf(engine).Elem().FieldByName("presets")
	if !field.IsValid() || !field.IsNil() {
		t.Fatal("uninjected assembly must keep engine presets nil (honest not-configured disclosure)")
	}
}

// TestLessonWiringDefaultPathResolution：env 未设时缺省路径=存在性门控（文件
// 在才注入）；cwd 向上回溯命中仓库锚；env 显式值原样优先。假仓库全在
// t.TempDir()，不触碰真实 coord 产物。
func TestLessonWiringDefaultPathResolution(t *testing.T) {
	repo := t.TempDir()
	bankRel := filepath.FromSlash(lessonDefaultBankRel)
	readingsRel := filepath.FromSlash(lessonDefaultReadingsRel)
	manifestRel := filepath.FromSlash(lessonDefaultManifestRel)
	write := func(rel string) {
		t.Helper()
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("placeholder"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(bankRel)     // D-4 产物形态（519 目标）
	write(manifestRel) // D-3 产物形态；readings 故意缺席

	// cwd 落在仓库子目录深处（模拟 agent 从 agent/bin 拉起）：向上回溯命中。
	deep := filepath.Join(repo, "agent", "bin")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(deep)

	if got := defaultLessonAssetPath(lessonDefaultBankRel); got != filepath.Join(repo, bankRel) {
		t.Fatalf("bank default resolution: got %q, want %q", got, filepath.Join(repo, bankRel))
	}
	if got := defaultLessonAssetPath(lessonDefaultManifestRel); got != filepath.Join(repo, manifestRel) {
		t.Fatalf("seed manifest default resolution: got %q, want %q", got, filepath.Join(repo, manifestRel))
	}
	if got := defaultLessonAssetPath(lessonDefaultReadingsRel); got != "" {
		t.Fatalf("missing corpus must resolve empty (not-ready disclosure preserved), got %q", got)
	}
	if got := defaultLessonCorpusPaths(); got != nil {
		t.Fatalf("default corpus must be nil when readings 卷 absent, got %v", got)
	}

	// env 显式值永远原样优先（相对值不改写）。
	if got := resolveLessonPathEnv("custom-bank.yaml", lessonDefaultBankRel); got != "custom-bank.yaml" {
		t.Fatalf("env override must win verbatim, got %q", got)
	}
	if got := resolveLessonPathEnv("  ", lessonDefaultBankRel); got != filepath.Join(repo, bankRel) {
		t.Fatalf("blank env must fall through to gated default, got %q", got)
	}

	write(readingsRel)
	got := defaultLessonCorpusPaths()
	if len(got) != 1 || got[0] != filepath.Join(repo, readingsRel) {
		t.Fatalf("default corpus after 483 卷 lands: got %v, want [%s]", got, filepath.Join(repo, readingsRel))
	}

	// 519 内容卷引用了 505 v2 与烈士墓前两卷材料（532 E-2 窗首跑实证：只读
	// 483 卷 → bank 三验 27 项拒绝）。三卷齐=三卷按序全注入。
	v2Rel := filepath.FromSlash(lessonDefaultCorpusV2Rel)
	lieshiRel := filepath.FromSlash(lessonDefaultCorpusLieShiRel)
	write(v2Rel)
	write(lieshiRel)
	want := []string{
		filepath.Join(repo, readingsRel),
		filepath.Join(repo, v2Rel),
		filepath.Join(repo, lieshiRel),
	}
	got = defaultLessonCorpusPaths()
	if len(got) != len(want) {
		t.Fatalf("default corpus volumes: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("default corpus volume order: got %v, want %v", got, want)
		}
	}
}

// TestLessonProjectSaverWrapsKernelSave（532 E-2 窗）：E9 保存门的生产薄适配
// 必须真的发 save_project、内核 error 状态必须上抛（引擎映射 save_failed），
// 未接 send 必须报错而不是假装成功。
func TestLessonProjectSaverWrapsKernelSave(t *testing.T) {
	var calls []string
	saver := lessonProjectSaver{send: func(_ context.Context, cmd map[string]any) (map[string]any, error) {
		calls = append(calls, fmt.Sprint(cmd["cmd"]))
		return map[string]any{"status": "ok"}, nil
	}}
	if err := saver.SaveProject(lessonrun.PresetTarget{}); err != nil {
		t.Fatalf("ok status must save cleanly: %v", err)
	}
	if len(calls) != 1 || calls[0] != "save_project" {
		t.Fatalf("saver must issue exactly one save_project, got %v", calls)
	}
	failing := lessonProjectSaver{send: func(_ context.Context, _ map[string]any) (map[string]any, error) {
		return map[string]any{"status": "error", "message": "disk full"}, nil
	}}
	if err := failing.SaveProject(lessonrun.PresetTarget{}); err == nil {
		t.Fatal("kernel error status must surface as a save error")
	}
	if err := (lessonProjectSaver{}).SaveProject(lessonrun.PresetTarget{}); err == nil {
		t.Fatal("unwired saver must fail honestly, not pretend success")
	}
}
