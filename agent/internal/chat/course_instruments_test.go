package chat

// 613-D COURSE-INSTRUMENT-DEFAULTS-1：课程默认音色（Juicy SF + GeneralUser GS）测试。
//
// 零栈：TempDir 随包资源根占位件 + 假内核发送缝 + httptest；不连内核、不启栈。
// 覆盖卡「测试」五节：
//  1. 默认钢琴命令序（装配→按随包路径挂插件→get/set 状态→程序列表→bank/preset→播放）
//     与回执诊断字段；
//  2. 节奏例四条 ref → bank 128 / preset 16（Power 原声鼓组，2026-12-05 用户裁定），
//     其余 MIDI 材料 → 0/2；
//  3. 缺音源：插件/音色库缺失 = 422 + 两处候选 + 零内核命令（不播放、不回落 Surge）；
//  4. 返回桌（答题轨返听）同默认钢琴；
//  5. 未声明 soundfont 的旧路径行为不变（由 613-C TestNoSoundFontInstrumentUnchanged 覆盖，
//     本文件不重复）。
//
// 另覆盖：dev 资源根覆盖 env VIT_DAW_RESOURCES_ROOT（仅显式设置）；跨 ref 补丁缓存命中。

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/pluginstate"
)

// writeCourseTestResources 造课程默认乐器的两件随包资源（611 布局占位件；假内核不解析
// 内容，只走存在性/路径解析）：
//
//	<root>/vst3/juicysfplugin.vst3
//	<root>/soundfonts/GeneralUser-GS.sf2
func writeCourseTestResources(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"vst3/juicysfplugin.vst3":       "VST3 placeholder for 613-D course instrument test",
		"soundfonts/GeneralUser-GS.sf2": "SF2 placeholder for 613-D course instrument test",
	}
	for rel, content := range files {
		absolute := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(absolute, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

// courseInstrumentTestServer 建课程材料试听单端点测试服务（资源根/内核假面可注入）。
func courseInstrumentTestServer(t *testing.T, resolver *fakeCourseAuditionResolver, resourcesRoot string) (*httptest.Server, *chatAuditionKernel) {
	t.Helper()
	kernel := &chatAuditionKernel{
		stateAttr:    soundFontReferenceStateAttr(t),
		programNames: []string{"Grand Piano", "Bright Grand Piano"},
	}
	server := &Server{
		lessonKernelSendOverride: kernel.send,
		courseAuditionResolver:   resolver,
		soundFontResourcesRoot:   resourcesRoot,
	}
	stub := httptest.NewServer(http.HandlerFunc(server.handleCourseAuditionPlay))
	t.Cleanup(stub.Close)
	return stub, kernel
}

// courseInstrumentResolver 是课程 MIDI 材料 resolver（材料文件在 <root>/assets/midi/ 下）。
func courseInstrumentResolver(paths map[string]string) *fakeCourseAuditionResolver {
	sources := make(map[string]lessonbank.CourseAuditionSource, len(paths))
	for ref, filePath := range paths {
		sources[ref] = lessonbank.CourseAuditionSource{Ref: ref, Kind: lessonbank.CourseAuditionSourceMIDI, FilePath: filePath}
	}
	return &fakeCourseAuditionResolver{sources: sources}
}

// paramApplyByID 在 set_plugin_param 调用里找指定参数 id（缺=失败）。
func paramApplyByID(t *testing.T, kernel *chatAuditionKernel, paramID string) map[string]any {
	t.Helper()
	for _, call := range kernel.paramApplyCalls() {
		if id, _ := call["param_id"].(string); id == paramID {
			return call
		}
	}
	t.Fatalf("没有下发参数 %s（参数记录=%v）", paramID, kernel.paramApplyCalls())
	return nil
}

// TestCourseDefaultInstrumentTable 钉住课程默认乐器表与节奏例前缀覆盖（口径 1/4/6/5 登记；
// 4 按 lead 2026-12-04 裁定=ref 前缀 `rhythm-`，含 v1 别名与后续新增）。
func TestCourseDefaultInstrumentTable(t *testing.T) {
	instrument := courseDefaultInstrument
	if instrument.PluginRel != "vst3/juicysfplugin.vst3" {
		t.Fatalf("默认乐器 plugin=%q（期望随包 vst3/juicysfplugin.vst3）", instrument.PluginRel)
	}
	if instrument.SoundFontRel != "soundfonts/GeneralUser-GS.sf2" {
		t.Fatalf("默认乐器 soundfont=%q（期望 soundfonts/GeneralUser-GS.sf2）", instrument.SoundFontRel)
	}
	if instrument.Bank != 0 || instrument.Preset != 2 {
		t.Fatalf("默认钢琴应为 0/2 Electric Grand Piano，got %d/%d", instrument.Bank, instrument.Preset)
	}
	// 节奏例：v2 现役四条 + v1 别名 + 后续新增（前缀覆盖，不依赖精确清单）；
	// 2026-12-05 用户裁定「原声鼓」→ GeneralUser GS bank 128 / preset 16（Power）。
	for _, ref := range []string{
		"rhythm-even", "rhythm-long-short-v2", "rhythm-short-long-v2", "rhythm-syncopation-v2",
		"rhythm-long-short", "rhythm-short-long", "rhythm-syncopation", "rhythm-future-new-material",
	} {
		if got := courseInstrumentForRef(ref); got.Bank != courseRhythmBank || got.Preset != courseRhythmPreset {
			t.Fatalf("节奏例 ref=%q 应映射 %d/%d Power 原声鼓组，got %d/%d", ref,
				courseRhythmBank, courseRhythmPreset, got.Bank, got.Preset)
		}
	}
	// 非节奏例：保持默认钢琴；含边界“sanshilipu-first-two-phrases-rhythm”（不以 rhythm- 开头）。
	for _, ref := range []string{"doremi", "sanshilipu-first-two-phrases", "sanshilipu-first-two-phrases-rhythm", "pitch-large-leap", ""} {
		if got := courseInstrumentForRef(ref); got.Bank != courseInstrumentBank || got.Preset != courseDefaultPreset {
			t.Fatalf("非节奏例 ref=%q 应保持默认钢琴 %d/%d，got %d/%d", ref,
				courseInstrumentBank, courseDefaultPreset, got.Bank, got.Preset)
		}
	}
	// ref 口径与 courseAuditionKey 一致：大小写/空白不敏感。
	if got := courseInstrumentForRef("  RHYTHM-EVEN "); got.Bank != courseRhythmBank || got.Preset != courseRhythmPreset {
		t.Fatalf("节奏例 ref 应大小写/空白不敏感，got bank=%d preset=%d", got.Bank, got.Preset)
	}
	// 鼓组登记（Power 128/16 由 rhythm-* 消费；808/909 128/25 只登记不消费——用户裁定不换电子鼓）。
	wantDrums := map[string][2]int{"Power": {128, 16}, "808/909": {128, 25}}
	if len(courseDrumKitRegistry) != len(wantDrums) {
		t.Fatalf("鼓组登记条数=%d（期望 %d）", len(courseDrumKitRegistry), len(wantDrums))
	}
	for _, kit := range courseDrumKitRegistry {
		want, ok := wantDrums[kit.Name]
		if !ok || kit.Bank != want[0] || kit.Preset != want[1] {
			t.Fatalf("鼓组登记 %q = %d/%d（期望 %v）", kit.Name, kit.Bank, kit.Preset, want)
		}
	}
	// 打拍子目标登记（口径 5：只登记；内核 click 不可达见 CLICK-RECON.md）。
	if courseClickPreset.Name != "Wood Block" || courseClickPreset.Bank != 0 || courseClickPreset.Preset != 115 {
		t.Fatalf("打拍子目标音色登记错: %+v", courseClickPreset)
	}
}

// TestCourseAuditionDefaultPianoWiring 默认钢琴完整命令序 + 诊断面 + 状态补丁路径。
func TestCourseAuditionDefaultPianoWiring(t *testing.T) {
	resourcesRoot := writeCourseTestResources(t)
	resolver := courseInstrumentResolver(map[string]string{
		"doremi": filepath.Join(resourcesRoot, "assets", "midi", "doremi.mid"),
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{
		"session_id": "course-instrument-s1", "ref": "doremi",
	})
	if status != http.StatusOK {
		t.Fatalf("默认钢琴试听应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["soundfont_loaded"] != true || session["program_name_sample"] != "Grand Piano" {
		t.Fatalf("音色库装载诊断面错: %v", session)
	}
	if session["instrument_bank"] != float64(0) || session["instrument_preset"] != float64(2) {
		t.Fatalf("默认钢琴音色号错: %v", session)
	}
	if session["soundfont_cache_hit"] != false {
		t.Fatalf("首次装载 soundfont_cache_hit 应为 false: %v", session)
	}
	if got, _ := session["soundfont_path"].(string); !strings.HasSuffix(filepath.ToSlash(got), "soundfonts/GeneralUser-GS.sf2") {
		t.Fatalf("soundfont_path=%q（期望随包音色库）", got)
	}
	if session["params_verified"] != float64(2) {
		t.Fatalf("params_verified=%v（期望 2：bank+preset）", session["params_verified"])
	}
	// 命令序：装配 → 按随包路径挂插件 → get/set 状态 → 程序列表 → bank/preset → 播放。
	commands := kernel.names()
	wantOrder := []string{
		"add_track", "rename_track", "import_midi_to_track", "rack_add_node",
		"get_plugin_state", "set_plugin_state", "plugin_list_programs",
		"set_plugin_param", "set_plugin_param", "seek", "play",
	}
	position := 0
	for _, want := range wantOrder {
		found := false
		for ; position < len(commands); position++ {
			if commands[position] == want {
				found = true
				position++
				break
			}
		}
		if !found {
			t.Fatalf("命令序缺（或乱序）%q: %v", want, commands)
		}
	}
	mount := kernel.trackMount()
	if pluginPath, _ := mount["plugin_path"].(string); !strings.HasSuffix(filepath.ToSlash(pluginPath), "vst3/juicysfplugin.vst3") {
		t.Fatalf("rack_add_node plugin_path=%q（期望随包 vst3/juicysfplugin.vst3）", pluginPath)
	}
	if mount["plugin_identifier"] != nil {
		t.Fatalf("随包插件应按 plugin_path 装载，不应下 plugin_identifier: %v", mount)
	}
	// 状态补丁真把解析后的音色库绝对路径写进 JUCE 状态块。
	stateSets := kernel.stateSetAttr()
	if len(stateSets) != 1 {
		t.Fatalf("set_plugin_state 次数=%d（期望 1）", len(stateSets))
	}
	patchedPath, err := pluginstate.SoundFontPath(stateSets[0])
	if err != nil {
		t.Fatalf("set_plugin_state 状态块无法解码: %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(patchedPath), "soundfonts/GeneralUser-GS.sf2") {
		t.Fatalf("状态块 soundFont/path=%q（期望随包音色库）", patchedPath)
	}
	// bank 0 / preset 2 按显示值整数下发（与 613-B 真栈烟测同口径）。
	if got, _ := paramApplyByID(t, kernel, juiceSFBankParamID)["value_text"].(string); got != "0" {
		t.Fatalf("bank 参数 value_text=%q（期望 \"0\"）", got)
	}
	if got, _ := paramApplyByID(t, kernel, juiceSFProgramParamID)["value_text"].(string); got != "2" {
		t.Fatalf("preset 参数 value_text=%q（期望 \"2\"）", got)
	}
}

// TestCourseRhythmRefsUseAcousticDrums 节奏例 ref（v2 现役四条）→ bank 128 / preset 16
// （Power 原声鼓组，用户 2026-12-05 裁定）；其余 MIDI → 0/2（前缀扩表的 v1 别名/边界
// 守卫见 TestCourseRhythmRefPrefixGuard）。
func TestCourseRhythmRefsUseAcousticDrums(t *testing.T) {
	for _, ref := range []string{"rhythm-even", "rhythm-long-short-v2", "rhythm-short-long-v2", "rhythm-syncopation-v2"} {
		t.Run(ref, func(t *testing.T) {
			resourcesRoot := writeCourseTestResources(t)
			resolver := courseInstrumentResolver(map[string]string{
				ref: filepath.Join(resourcesRoot, "assets", "midi", ref+".mid"),
			})
			stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
			status, receipt := courseAuditionPost(t, stub, "/", map[string]any{
				"session_id": "course-rhythm-" + ref, "ref": ref,
			})
			if status != http.StatusOK {
				t.Fatalf("节奏例 %q 试听应 200，got %d %v", ref, status, receipt)
			}
			session := courseAuditionSessionOf(t, receipt)
			if session["instrument_bank"] != float64(courseRhythmBank) || session["instrument_preset"] != float64(courseRhythmPreset) {
				t.Fatalf("节奏例 %q 应为 %d/%d Power 原声鼓组，got %v/%v", ref,
					courseRhythmBank, courseRhythmPreset,
					session["instrument_bank"], session["instrument_preset"])
			}
			if got, _ := paramApplyByID(t, kernel, juiceSFBankParamID)["value_text"].(string); got != "128" {
				t.Fatalf("节奏例 %q bank 参数 value_text=%q（期望 \"128\"）", ref, got)
			}
			if got, _ := paramApplyByID(t, kernel, juiceSFProgramParamID)["value_text"].(string); got != "16" {
				t.Fatalf("节奏例 %q preset 参数 value_text=%q（期望 \"16\"）", ref, got)
			}
			if session["soundfont_loaded"] != true {
				t.Fatalf("节奏例 %q 音色库应真载入: %v", ref, session)
			}
		})
	}
	// 非节奏例 MIDI 材料保持默认钢琴 0/2。
	resourcesRoot := writeCourseTestResources(t)
	resolver := courseInstrumentResolver(map[string]string{
		"doremi": filepath.Join(resourcesRoot, "assets", "midi", "doremi.mid"),
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-melody", "ref": "doremi"})
	if status != http.StatusOK {
		t.Fatalf("非节奏例 MIDI 试听应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["instrument_bank"] != float64(courseInstrumentBank) || session["instrument_preset"] != float64(courseDefaultPreset) {
		t.Fatalf("非节奏例 ref 应保持默认钢琴 0/2，got %v/%v", session["instrument_bank"], session["instrument_preset"])
	}
	if got, _ := paramApplyByID(t, kernel, juiceSFBankParamID)["value_text"].(string); got != "0" {
		t.Fatalf("非节奏例 bank 参数 value_text=%q（期望 \"0\"）", got)
	}
	if got, _ := paramApplyByID(t, kernel, juiceSFProgramParamID)["value_text"].(string); got != "2" {
		t.Fatalf("非节奏例 preset 参数 value_text=%q（期望 \"2\"）", got)
	}
}

// TestCourseRhythmRefPrefixGuard 是 lead 2026-12-04 扩表裁定 + 2026-12-05 原声鼓裁定的
// 守卫测试：节奏类材料按 ref 前缀 `rhythm-` 映射 bank 128 / preset 16（Power 原声鼓组）——
// v1 别名（`rhythm-short-long`/`rhythm-syncopation`）与后续新增都必须覆盖；边界
// `sanshilipu-first-two-phrases-rhythm`（实践三参照节奏）暂不扩、保持默认钢琴（待 lead 另裁）。
func TestCourseRhythmRefPrefixGuard(t *testing.T) {
	// 表级守卫：v1 别名 → 128/16 Power 原声鼓组。
	for _, ref := range []string{"rhythm-short-long", "rhythm-syncopation"} {
		if got := courseInstrumentForRef(ref); got.Bank != courseRhythmBank || got.Preset != courseRhythmPreset {
			t.Fatalf("v1 别名 %q 应映射 %d/%d Power 原声鼓组，got %d/%d", ref,
				courseRhythmBank, courseRhythmPreset, got.Bank, got.Preset)
		}
	}
	// 端点级守卫：v1 别名经课程材料试听真下发 bank 128 / preset 16。
	resourcesRoot := writeCourseTestResources(t)
	resolver := courseInstrumentResolver(map[string]string{
		"rhythm-short-long": filepath.Join(resourcesRoot, "assets", "midi", "rhythm-short-long.mid"),
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-guard-v1", "ref": "rhythm-short-long"})
	if status != http.StatusOK {
		t.Fatalf("v1 别名 rhythm-short-long 试听应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["instrument_bank"] != float64(courseRhythmBank) || session["instrument_preset"] != float64(courseRhythmPreset) {
		t.Fatalf("v1 别名应为 %d/%d Power 原声鼓组，got %v/%v", courseRhythmBank, courseRhythmPreset,
			session["instrument_bank"], session["instrument_preset"])
	}
	if got, _ := paramApplyByID(t, kernel, juiceSFBankParamID)["value_text"].(string); got != "128" {
		t.Fatalf("v1 别名 bank 参数 value_text=%q（期望 \"128\"）", got)
	}
	if got, _ := paramApplyByID(t, kernel, juiceSFProgramParamID)["value_text"].(string); got != "16" {
		t.Fatalf("v1 别名 preset 参数 value_text=%q（期望 \"16\"）", got)
	}
	// 边界：实践三参照节奏（ref 前缀非 `rhythm-`）暂不扩，保持默认钢琴。
	if got := courseInstrumentForRef("sanshilipu-first-two-phrases-rhythm"); got.Bank != courseInstrumentBank || got.Preset != courseDefaultPreset {
		t.Fatalf("实践三参照节奏暂不扩（应保持默认钢琴 0/%d），got bank=%d preset=%d",
			courseDefaultPreset, got.Bank, got.Preset)
	}
}

// TestCourseAuditionMissingSoundFontFailsHonest 音色库缺失 → 422 + 两处候选 + 零内核命令。
func TestCourseAuditionMissingSoundFontFailsHonest(t *testing.T) {
	resourcesRoot := filepath.Join(t.TempDir(), "resources")
	pluginPath := filepath.Join(resourcesRoot, "vst3", "juicysfplugin.vst3")
	if err := os.MkdirAll(filepath.Dir(pluginPath), 0o755); err != nil {
		t.Fatalf("mkdir plugin: %v", err)
	}
	if err := os.WriteFile(pluginPath, []byte("vst3 placeholder"), 0o644); err != nil {
		t.Fatalf("write plugin: %v", err)
	}
	// 材料文件路径给出课例包根（D:/design），供失败消息的候选1。
	resolver := courseInstrumentResolver(map[string]string{
		"doremi": "D:/design/assets/midi/doremi.mid",
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-missing-sf", "ref": "doremi"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("音色库缺失应 422，got %d %v", status, receipt)
	}
	if receipt["status"] != "error" || receipt["code"] != soundFontErrNotFound {
		t.Fatalf("失败码=%v（期望 %q）: %v", receipt["code"], soundFontErrNotFound, receipt)
	}
	message, _ := receipt["message"].(string)
	lessonCandidate := filepath.ToSlash(filepath.Join("D:/design", "soundfonts", "GeneralUser-GS.sf2"))
	resourcesCandidate := filepath.ToSlash(filepath.Join(resourcesRoot, "soundfonts", "GeneralUser-GS.sf2"))
	if !strings.Contains(message, lessonCandidate) {
		t.Fatalf("失败消息须列课例包根候选 %q: %s", lessonCandidate, message)
	}
	if !strings.Contains(message, resourcesCandidate) {
		t.Fatalf("失败消息须列随包资源根候选 %q: %s", resourcesCandidate, message)
	}
	if names := kernel.names(); len(names) != 0 {
		t.Fatalf("缺音色库应在任何内核命令之前失败（不静默播放），实际命令: %v", names)
	}
}

// TestCourseAuditionMissingPluginFailsHonest 插件缺失 → 422 course_instrument_not_found +
// 两处候选 + 零内核命令。
func TestCourseAuditionMissingPluginFailsHonest(t *testing.T) {
	resourcesRoot := filepath.Join(t.TempDir(), "resources")
	soundFontPath := filepath.Join(resourcesRoot, "soundfonts", "GeneralUser-GS.sf2")
	if err := os.MkdirAll(filepath.Dir(soundFontPath), 0o755); err != nil {
		t.Fatalf("mkdir soundfont: %v", err)
	}
	if err := os.WriteFile(soundFontPath, []byte("sf2 placeholder"), 0o644); err != nil {
		t.Fatalf("write soundfont: %v", err)
	}
	resolver := courseInstrumentResolver(map[string]string{
		"doremi": "D:/design/assets/midi/doremi.mid",
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-missing-vst3", "ref": "doremi"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("插件缺失应 422，got %d %v", status, receipt)
	}
	if receipt["code"] != courseInstrumentErrNotFound {
		t.Fatalf("失败码=%v（期望 %q）: %v", receipt["code"], courseInstrumentErrNotFound, receipt)
	}
	message, _ := receipt["message"].(string)
	if !strings.Contains(message, filepath.ToSlash(filepath.Join("D:/design", "vst3", "juicysfplugin.vst3"))) ||
		!strings.Contains(message, filepath.ToSlash(filepath.Join(resourcesRoot, "vst3", "juicysfplugin.vst3"))) {
		t.Fatalf("失败消息须列两处插件候选: %s", message)
	}
	if names := kernel.names(); len(names) != 0 {
		t.Fatalf("缺插件应在任何内核命令之前失败，实际命令: %v", names)
	}
}

// TestCourseAuditionSoundFontNotLoadedFailsHonest 状态已写但程序列表仍 Preset N → 503，
// 不下发 bank/preset、不播放（不静默回退）。
func TestCourseAuditionSoundFontNotLoadedFailsHonest(t *testing.T) {
	shortenSoundFontProgramPoll(t)
	resourcesRoot := writeCourseTestResources(t)
	resolver := courseInstrumentResolver(map[string]string{
		"doremi": filepath.Join(resourcesRoot, "assets", "midi", "doremi.mid"),
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	kernel.factoryPrograms = true
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-preset-n", "ref": "doremi"})
	if status != http.StatusServiceUnavailable {
		t.Fatalf("音色库未载入应 503，got %d %v", status, receipt)
	}
	if receipt["code"] != soundFontErrLoadFailed {
		t.Fatalf("失败码=%v（期望 %q）", receipt["code"], soundFontErrLoadFailed)
	}
	if got := kernel.count("set_plugin_param"); got != 0 {
		t.Fatalf("音色库未载入不得下发 bank/preset（set_plugin_param=%d）", got)
	}
	if got := kernel.count("play"); got != 0 {
		t.Fatalf("音色库未载入不得播放（play=%d）", got)
	}
}

// TestCourseAuditionDevResourcesRootEnv dev 覆盖 env VIT_DAW_RESOURCES_ROOT 仅显式设置时生效。
func TestCourseAuditionDevResourcesRootEnv(t *testing.T) {
	devRoot := writeCourseTestResources(t)
	t.Setenv("VIT_DAW_RESOURCES_ROOT", devRoot)
	kernel := &chatAuditionKernel{
		stateAttr:    soundFontReferenceStateAttr(t),
		programNames: []string{"Grand Piano"},
	}
	server := &Server{
		lessonKernelSendOverride: kernel.send,
		courseAuditionResolver: courseInstrumentResolver(map[string]string{
			"doremi": "D:/design/assets/midi/doremi.mid",
		}),
		// 字段为空：显式 env 覆盖随包资源根（产品路径 <exe>/resources 被替换）。
	}
	stub := httptest.NewServer(http.HandlerFunc(server.handleCourseAuditionPlay))
	t.Cleanup(stub.Close)
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-env-root", "ref": "doremi"})
	if status != http.StatusOK {
		t.Fatalf("dev 资源根覆盖下试听应 200，got %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	soundFontPath, _ := session["soundfont_path"].(string)
	if !strings.HasPrefix(filepath.ToSlash(soundFontPath), filepath.ToSlash(devRoot)+"/") {
		t.Fatalf("soundfont_path=%q（期望位于 dev 资源根 %q 下）", soundFontPath, devRoot)
	}
	mount := kernel.trackMount()
	pluginPath, _ := mount["plugin_path"].(string)
	if !strings.HasPrefix(filepath.ToSlash(pluginPath), filepath.ToSlash(devRoot)+"/") {
		t.Fatalf("plugin_path=%q（期望位于 dev 资源根 %q 下）", pluginPath, devRoot)
	}
}

// TestCourseInstrumentCacheAcrossRefs 同一乐器/音色库跨 ref 命中补丁缓存（只 set 不重复 get）。
func TestCourseInstrumentCacheAcrossRefs(t *testing.T) {
	resourcesRoot := writeCourseTestResources(t)
	resolver := courseInstrumentResolver(map[string]string{
		"doremi":      filepath.Join(resourcesRoot, "assets", "midi", "doremi.mid"),
		"rhythm-even": filepath.Join(resourcesRoot, "assets", "midi", "rhythm-even.mid"),
	})
	stub, kernel := courseInstrumentTestServer(t, resolver, resourcesRoot)
	if status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-cache-1", "ref": "doremi"}); status != http.StatusOK {
		t.Fatalf("首次试听失败: %d %v", status, receipt)
	}
	status, receipt := courseAuditionPost(t, stub, "/", map[string]any{"session_id": "course-cache-2", "ref": "rhythm-even"})
	if status != http.StatusOK {
		t.Fatalf("第二次试听失败: %d %v", status, receipt)
	}
	session := courseAuditionSessionOf(t, receipt)
	if session["soundfont_cache_hit"] != true {
		t.Fatalf("跨 ref 同乐器应命中补丁缓存: %v", session["soundfont_cache_hit"])
	}
	if got := kernel.stateGetCount(); got != 1 {
		t.Fatalf("缓存命中后 get_plugin_state 次数=%d（期望 1）", got)
	}
	if got := kernel.count("set_plugin_state"); got != 2 {
		t.Fatalf("每个插件实例仍须 set_plugin_state（次数=%d，期望 2）", got)
	}
	// 缓存命中但音色号仍按当前 ref 下发（节奏例 → bank 128 / preset 16 Power 原声鼓组）。
	lastBank, lastPreset := "", ""
	for _, call := range kernel.paramApplyCalls() {
		id, _ := call["param_id"].(string)
		if id == juiceSFBankParamID {
			lastBank, _ = call["value_text"].(string)
		} else if id == juiceSFProgramParamID {
			lastPreset, _ = call["value_text"].(string)
		}
	}
	if lastBank != "128" || lastPreset != "16" {
		t.Fatalf("缓存命中后 bank/preset 参数 value_text=%q/%q（期望 \"128\"/\"16\"）", lastBank, lastPreset)
	}
}

// TestCourseAnswerTrackUsesDefaultPiano 返回桌（答题轨返听）同默认钢琴 + 诊断面。
func TestCourseAnswerTrackUsesDefaultPiano(t *testing.T) {
	stub, kernel, projectPath, uuid := chatAuditionTestServer(t, chatAuditionRows())
	status, receipt := chatAuditionPost(t, stub, "/agent/legame/audition/answer",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || receipt["ok"] != true {
		t.Fatalf("answer 应 200/ok，got %d %v", status, receipt)
	}
	if receipt["instrument_bank"] != float64(0) || receipt["instrument_preset"] != float64(2) {
		t.Fatalf("答题轨返听应为默认钢琴 0/2，got %v/%v", receipt["instrument_bank"], receipt["instrument_preset"])
	}
	if receipt["soundfont_loaded"] != true || receipt["program_name_sample"] != "Grand Piano" {
		t.Fatalf("答题轨返听音色库诊断面错: %v", receipt)
	}
	mount := kernel.trackMount()
	if pluginPath, _ := mount["plugin_path"].(string); !strings.HasSuffix(filepath.ToSlash(pluginPath), "vst3/juicysfplugin.vst3") {
		t.Fatalf("答题轨挂乐器 plugin_path=%q（期望随包 v3）", pluginPath)
	}
	if got := kernel.count("set_plugin_param"); got != 2 {
		t.Fatalf("答题轨返听应下发 bank/preset 2 个参数，got %d", got)
	}
	// status 端点保留同一诊断面（前端刷新可读）。
	status, statusReceipt := chatAuditionPost(t, stub, "/agent/legame/audition/status",
		chatAuditionIdentity(projectPath, uuid, "p1"))
	if status != http.StatusOK || statusReceipt["soundfont_loaded"] != true || statusReceipt["instrument_preset"] != float64(2) {
		t.Fatalf("answer status 诊断面丢失: %d %v", status, statusReceipt)
	}
}
