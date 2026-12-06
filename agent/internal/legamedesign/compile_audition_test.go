package legamedesign

// 605 LEGAME-COMPILE-AUDITION-1（架构 S2：只编译，不接 runtime）测试。
//
// 口径：现有卡 v0 不动；新增侧车 vit.legame_audition_plan.v0（cards/<id>.audition.plan.json）：
// instruments/fx_chains/tracks/nodes.audition(source_kind 四值)/assets(audio_clip 在侧车不进卡)/
// runtime_operations；produces_audio_asset 恒 false；秒域按 tempo 换算；answer_track 只编译
// step 绑定、End=0 开窗留运行期定尾。侧车进缓存键/清单，侧车变/被手改→fail-closed 重编译。
//
// 端测边界：零栈单测；无真栈面（S3 才接 auditionnode/HTTP/UI/真栈）。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- S1 示例 → 可编译工程包（示例内容 + 最小编译必需段） ----

// setupS2ExamplePackage 把 testdata/format-v1 示例树复制进 t.TempDir，写入示例设计源
// （经 mutate），并把占位 MIDI 换成可解析 SMF、补 catalog 使 MIDI 材料可准入。
func setupS2ExamplePackage(t *testing.T, example string, mutateFunc func(string) string) *testPackage {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join("testdata", "format-v1")
	err := filepath.WalkDir(src, func(p string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, p)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(root, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, readErr := os.ReadFile(p)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("复制 S1 示例树: %v", err)
	}
	designSrc := strings.ReplaceAll(string(readFormatFixture(t, example)), "\r\n", "\n")
	if strings.ContainsRune(designSrc, '\r') {
		t.Fatalf("设计源含孤立 CR")
	}
	if mutateFunc != nil {
		designSrc = mutateFunc(designSrc)
	}
	designPath := filepath.Join(root, "design.v1.yaml")
	if err := os.WriteFile(designPath, []byte(designSrc), 0o644); err != nil {
		t.Fatalf("写设计源: %v", err)
	}
	// 占位 MIDI（空 SMF）换成可解析音符表（T-13 要求 notes 非空）。
	writeTestPackageFile(t, root, "assets/midi/motif.mid", string(buildTestMIDI(t, [][3]int{{60, 0, 480}, {62, 480, 480}})))
	// catalog：MIDI 材料准入口径（audio 材料不要求 catalog，604 未查清音频核验口径）。
	writeTestPackageFile(t, root, "assets/catalog.yaml", `schema_version: vit.lesson_material_catalog.v0
items:
  - id: motif
    file: assets/midi/motif.mid
    status: generated_symbolic_checked
    sound_check: not_performed
`)
	return &testPackage{root: root, designPath: designPath}
}

// s2Overrides 是 R5 显式覆盖参数（S1 示例缺 budget，部分缺 tempo）。
func s2Overrides() CompileOverrides {
	return CompileOverrides{TempoBPM: floatPtr(80), MaxTurns: intPtr(60), MaxLLMCalls: intPtr(120)}
}

// s2Judgements 给测试用 check c1 登记事件叶（编译 T-14/T-16 需要映射表；不从文本推断）。
func s2Judgements() JudgementRegistry {
	return JudgementRegistry{UserJudgment: map[string]string{"c1": "user_confirmed"}}
}

// s2Input 构造编译输入（侧车输出目录在包内独立子目录）。
func (p *testPackage) s2Input(t *testing.T) CompileInput {
	t.Helper()
	return CompileInput{
		DesignPath:   p.designPath,
		PackageRoot:  p.root,
		OutputDir:    filepath.Join(p.root, "out-cards"),
		Overrides:    s2Overrides(),
		Judgements:   s2Judgements(),
		Capabilities: FirstCourseCapabilityBridge(),
	}
}

// constS2Prereqs 是"最小编译必需段"（S1 示例是格式最小骨架，编译到卡 v0 仍需要
// nodes.done_when/regions/write_boundary 非空——卡 v0 本体不动，S5 才放宽）。
func addS2Prereqs(t *testing.T, src, regionTrack, nodeAnchors string) string {
	t.Helper()
	// workspace.regions 插在 workspace 末尾（flow 是下一个顶层键）。
	src = mutate(t, src, "\nflow:\n", "\n  regions:\n    - {id: r1, track: "+regionTrack+", locator: {clip_alias: clip-1, bars: 1}, purpose: 试听窗口}\nflow:\n")
	// 节点完成条件（T-16：节点无可编译完成条件→E-FLOW；卡 v0 节点必须有 done_when）。
	for _, anchor := range strings.Split(nodeAnchors, "|") {
		src = mutate(t, src, anchor, "      complete_when: [c1]\n"+anchor)
	}
	src += `objectives:
  - {id: g1, kind: learning, description: 完成试听并回应, evidence_checks: [c1]}
checks:
  - {id: c1, purpose: task_progress, method: user_judgment, target: r1, criterion: 完成试听并回应, evidence: 用户回应, on_unavailable: request_review}
capability_requests:
  - {id: compose-ui, request: 交互卡与音频/AUDITION 控制, required: true}
`
	return src
}

// readPlanJSON 读取侧车 JSON（map 形态：本测试在实现前即运行，不依赖新增 Go 符号）。
func readPlanJSON(t *testing.T, outDir, cardID string) map[string]any {
	t.Helper()
	path := filepath.Join(outDir, cardID+".audition.plan.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("侧车 %s 缺失/不可读（S2 须落 cards/<id>.audition.plan.json）: %v", filepath.Base(path), err)
	}
	var plan map[string]any
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatalf("侧车非合法 JSON: %v", err)
	}
	return plan
}

func asMap(t *testing.T, v any, label string) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("%s 不是 JSON 对象: %T", label, v)
	}
	return m
}

func asList(t *testing.T, v any, label string) []any {
	t.Helper()
	l, ok := v.([]any)
	if !ok {
		t.Fatalf("%s 不是 JSON 数组: %T", label, v)
	}
	return l
}

// ============================================================================
// 红→绿 1：MIDI 材料示例 → 卡 + 侧车（乐器/FX/试听/秒域/runtime_operations）
// ============================================================================

func TestS2AuditionPlanMidiExample(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-midi-audition.yaml", func(src string) string {
		src = addS2Prereqs(t, src, "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
		// 小节窗口 [1,2]：2/4、80BPM → 2 小节 = 4 拍 = 3.0 秒。
		src = mutate(t, src, "        chain: chain-clean\n        transport: {loop: true, stop: user}", "        chain: chain-clean\n        bars: [1, 2]\n        transport: {loop: true, stop: user}")
		return src
	})
	input := p.s2Input(t)
	res, _ := compileOK(t, input)
	if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
		t.Fatalf("WriteCompiled: %v", err)
	}

	plan := readPlanJSON(t, input.OutputDir, res.Design.ID)
	if got := plan["schema_version"]; got != "vit.legame_audition_plan.v0" {
		t.Fatalf("侧车 schema_version=%v", got)
	}
	if got := plan["produces_audio_asset"]; got != false {
		t.Fatalf("侧车 produces_audio_asset 须恒 false（got %v）", got)
	}
	// instruments / fx_chains 原样（preset sha 由编译期物化）
	instruments := asList(t, plan["instruments"], "instruments")
	if len(instruments) != 1 {
		t.Fatalf("instruments=%v", instruments)
	}
	inst := asMap(t, instruments[0], "instruments[0]")
	if inst["id"] != "keys-soft" || inst["plugin"] == "" || inst["preset_file"] != "assets/presets/soft-keys.fxp" {
		t.Fatalf("instruments[0]=%v", inst)
	}
	if sha, _ := inst["preset_sha256"].(string); len(sha) != 64 {
		t.Fatalf("instrument preset_sha256 须编译期物化为 64 hex（got %v）", inst["preset_sha256"])
	}
	chains := asList(t, plan["fx_chains"], "fx_chains")
	if len(chains) != 2 {
		t.Fatalf("fx_chains=%v", chains)
	}
	hall := asMap(t, chains[1], "fx_chains[1]")
	slots := asList(t, hall["slots"], "fx_chains[1].slots")
	if len(slots) != 1 || asMap(t, slots[0], "slot")["plugin"] == "" {
		t.Fatalf("fx_chains[1].slots=%v", slots)
	}
	// tracks：MIDI instrumental 轨 + 乐器/FX 引用
	tracks := asList(t, plan["tracks"], "tracks")
	if len(tracks) != 1 {
		t.Fatalf("tracks=%v", tracks)
	}
	tr := asMap(t, tracks[0], "tracks[0]")
	if tr["id"] != "reference-track" || tr["instrument"] != "keys-soft" || tr["fx_chain"] != "chain-clean" || tr["source_kind"] != "material_midi" {
		t.Fatalf("tracks[0]=%v", tr)
	}
	// nodes[].audition：source_kind/引用/窗口秒域
	nodes := asList(t, plan["nodes"], "nodes")
	if len(nodes) != 1 {
		t.Fatalf("nodes=%v", nodes)
	}
	node := asMap(t, nodes[0], "nodes[0]")
	if node["node_id"] != "n1-listen" {
		t.Fatalf("nodes[0].node_id=%v", node["node_id"])
	}
	aud := asMap(t, node["audition"], "nodes[0].audition")
	if aud["source_kind"] != "material_midi" || aud["material"] != "motif-midi" {
		t.Fatalf("audition=%v", aud)
	}
	transport := asMap(t, aud["transport"], "audition.transport")
	if transport["loop"] != true || transport["stop"] != "user" {
		t.Fatalf("transport=%v", transport)
	}
	if transport["start_seconds"] != float64(0) || transport["end_seconds"] != float64(3) {
		t.Fatalf("bars[1,2] 按 2/4+80BPM 换秒应为 [0,3]（got %v/%v）", transport["start_seconds"], transport["end_seconds"])
	}
	switchable := asList(t, aud["switchable"], "audition.switchable")
	if len(switchable) != 1 || asMap(t, switchable[0], "switchable[0]")["kind"] != "fx_load" {
		t.Fatalf("switchable=%v", switchable)
	}
	// assets：MIDI 引用卡资产（midi_reference），不重复造 audio
	assets := asList(t, plan["assets"], "assets")
	if len(assets) != 1 {
		t.Fatalf("assets=%v", assets)
	}
	asset := asMap(t, assets[0], "assets[0]")
	if asset["kind"] != "midi_reference" || asset["material_id"] != "motif-midi" || len(asset["sha256"].(string)) != 64 {
		t.Fatalf("assets[0]=%v", asset)
	}
	// runtime_operations 进侧车
	ops := asList(t, plan["runtime_operations"], "runtime_operations")
	if len(ops) != 1 {
		t.Fatalf("runtime_operations=%v", ops)
	}
	op := asMap(t, ops[0], "runtime_operations[0]")
	if op["kind"] != "assemble_track" || len(asList(t, op["commands"], "commands")) != 5 {
		t.Fatalf("runtime_operations[0]=%v", op)
	}
	// 卡本体：MIDI 资产仍在卡（T-13 不变）
	card, err := res.LevelCard()
	if err != nil {
		t.Fatalf("LevelCard: %v", err)
	}
	if len(card.Assets) != 1 || card.Assets[0].Kind != "midi_reference" {
		t.Fatalf("卡 assets=%v", card.Assets)
	}
	// 清单记录侧车文件与哈希（JSON map 读取：实现前即运行）
	manifestPath := filepath.Join(input.OutputDir, res.Design.ID+".compile.manifest.json")
	rawManifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("读 manifest: %v", err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(rawManifest, &manifest); err != nil {
		t.Fatalf("manifest 非合法 JSON: %v", err)
	}
	planFile, _ := manifest["audition_plan_file"].(string)
	planSHA, _ := manifest["audition_plan_sha256"].(string)
	if planFile != res.Design.ID+".audition.plan.json" || len(planSHA) != 64 {
		t.Fatalf("manifest 侧车记录缺失/错误: file=%q sha=%q", planFile, planSHA)
	}
	onDisk, err := os.ReadFile(filepath.Join(input.OutputDir, planFile))
	if err != nil {
		t.Fatalf("读侧车: %v", err)
	}
	if planSHA != sha256Hex(onDisk) {
		t.Fatalf("manifest.audition_plan_sha256 与侧车文件不符")
	}
}

// ============================================================================
// 红→绿 2：音频材料（原曲）示例 → audio_clip 侧车资产，不进卡 assets
// ============================================================================

func TestS2AuditionPlanAudioExample(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-audio-audition.yaml", func(src string) string {
		return addS2Prereqs(t, src, "audio-track", "      lead: human\n      uses_materials: [reference-audio]\n")
	})
	input := p.s2Input(t)
	res, _ := compileOK(t, input)
	if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
		t.Fatalf("WriteCompiled: %v", err)
	}
	plan := readPlanJSON(t, input.OutputDir, res.Design.ID)

	// 卡 v0：audio 不产卡资产（不新造卡资产 kind）
	card, err := res.LevelCard()
	if err != nil {
		t.Fatalf("LevelCard: %v", err)
	}
	if len(card.Assets) != 0 {
		t.Fatalf("audio 材料不得进卡 assets（v0 卡本体不动）: %+v", card.Assets)
	}
	// 侧车 assets：audio_clip（file+sha256+material_id），文件随卡目录
	assets := asList(t, plan["assets"], "assets")
	if len(assets) != 1 {
		t.Fatalf("侧车 assets=%v", assets)
	}
	asset := asMap(t, assets[0], "assets[0]")
	if asset["kind"] != "audio_clip" || asset["material_id"] != "reference-audio" ||
		asset["file"] != "assets/audio/reference.wav" || len(asset["sha256"].(string)) != 64 {
		t.Fatalf("audio_clip asset=%v", asset)
	}
	if _, err := os.Stat(filepath.Join(input.OutputDir, filepath.FromSlash(asset["file"].(string)))); err != nil {
		t.Fatalf("侧车 audio_clip 文件须随编译产物落卡目录: %v", err)
	}
	// tracks.source_kind=material_audio；卡 preload 保持 v0 语义（不承载 audio）
	tracks := asList(t, plan["tracks"], "tracks")
	tr := asMap(t, tracks[0], "tracks[0]")
	if tr["source_kind"] != "material_audio" || tr["material"] != "reference-audio" {
		t.Fatalf("audio track=%v", tr)
	}
	slot := card.RuntimeSlots["audio-track"]
	if slot.Preload != nil {
		t.Fatalf("audio initial_material 不得写卡 preload（audio_clip 在侧车）: %+v", slot)
	}
	// nodes.audition：material_audio，无 instrument，transport 开窗（0/0=全 clip，运行期定）
	nodes := asList(t, plan["nodes"], "nodes")
	aud := asMap(t, asMap(t, nodes[0], "nodes[0]")["audition"], "audition")
	if aud["source_kind"] != "material_audio" || aud["material"] != "reference-audio" || aud["instrument"] != nil {
		t.Fatalf("audio audition=%v", aud)
	}
	trn := asMap(t, aud["transport"], "transport")
	if trn["loop"] != false || trn["start_seconds"] != float64(0) || trn["end_seconds"] != float64(0) {
		t.Fatalf("audio transport 开窗应为 [0,0]（运行期按 clip 长度; got %v）", trn)
	}
	// 无 SMF 解析也不产 notes：卡 notes 为空
	if len(card.Notes) != 0 {
		t.Fatalf("audio 不产 notes 表: %v", card.Notes)
	}
}

// ============================================================================
// 红→绿 3：answer_track 返听示例 → 只编译 step 绑定，不产资产，End=0 开窗
// ============================================================================

func TestS2AuditionPlanAnswerTrackExample(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-answer-track.yaml", func(src string) string {
		// 两个节点分别插完成条件（answer 节点字段布局不同，用各自锚点）。
		src = addS2Prereqs(t, src, "answer-track", "      lead: human\n      answer:")
		src = mutate(t, src, "      lead: human\n      audition:", "      lead: human\n      complete_when: [c1]\n      audition:")
		return src
	})
	input := p.s2Input(t)
	res, _ := compileOK(t, input)
	if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
		t.Fatalf("WriteCompiled: %v", err)
	}
	plan := readPlanJSON(t, input.OutputDir, res.Design.ID)

	// answer_track 源不产资产：材料 symbolic_reference 非可播放 → 侧车 assets 为空
	if assets := asList(t, plan["assets"], "assets"); len(assets) != 0 {
		t.Fatalf("answer_track 返听不产资产，侧车 assets=%v", assets)
	}
	nodes := asList(t, plan["nodes"], "nodes")
	if len(nodes) != 1 {
		t.Fatalf("只有返听节点带 audition，nodes=%v", nodes)
	}
	node := asMap(t, nodes[0], "nodes[0]")
	if node["node_id"] != "n2-listen-back" {
		t.Fatalf("返听节点 id=%v", node["node_id"])
	}
	aud := asMap(t, node["audition"], "audition")
	if aud["source_kind"] != "answer_track" || aud["step"] != "n1-write" {
		t.Fatalf("answer_track audition=%v（须只编译 step 绑定）", aud)
	}
	if aud["instrument"] != "keys-soft" || aud["chain"] != "chain-hall" {
		t.Fatalf("answer_track instrument/chain=%v", aud)
	}
	trn := asMap(t, aud["transport"], "transport")
	if trn["loop"] != true || trn["end_seconds"] != float64(0) {
		t.Fatalf("answer_window End=0 开窗须留运行期定尾（got %v）", trn)
	}
	switchable := asList(t, aud["switchable"], "switchable")
	if len(switchable) != 1 || len(asList(t, asMap(t, switchable[0], "sw")["options"], "options")) != 2 {
		t.Fatalf("answer_track switchable=%v", switchable)
	}
	// 卡 v0：answer 节点仍须有 done_when（卡本体不动）；返听不写 wav 资产
	card, err := res.LevelCard()
	if err != nil {
		t.Fatalf("LevelCard: %v", err)
	}
	if len(card.Assets) != 0 || len(card.Notes) != 0 {
		t.Fatalf("answer_track 返听不得产卡资产/notes: assets=%v notes=%v", card.Assets, card.Notes)
	}
	// 侧车顶层 produces_audio_asset 恒 false
	if plan["produces_audio_asset"] != false {
		t.Fatalf("produces_audio_asset=%v（须恒 false）", plan["produces_audio_asset"])
	}
}

// ============================================================================
// 红→绿 4：侧车进缓存键/清单；手改/缺失侧车 → fail-closed；侧车变→重编译
// ============================================================================

func TestS2AuditionPlanCacheAndVerify(t *testing.T) {
	setup := func(t *testing.T) (*testPackage, CompileInput, *CompileResult) {
		t.Helper()
		p := setupS2ExamplePackage(t, "design-midi-audition.yaml", func(src string) string {
			return addS2Prereqs(t, src, "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
		})
		input := p.s2Input(t)
		res := mustCompile(t, input)
		if _, _, err := WriteCompiled(res, input.OutputDir); err != nil {
			t.Fatalf("WriteCompiled: %v", err)
		}
		return p, input, res
	}
	cardPath := func(input CompileInput, res *CompileResult) string {
		cp, _ := CompiledPaths(input.OutputDir, res.Design.ID)
		return cp
	}

	t.Run("valid-hit-includes-plan", func(t *testing.T) {
		_, input, res := setup(t)
		cp := cardPath(input, res)
		if _, err := VerifyCompiled(cp, cp[:len(cp)-len(".compiled.level.yaml")]+".compile.manifest.json", input); err != nil {
			t.Fatalf("含侧车的有效缓存应命中: %v", err)
		}
		planPath := filepath.Join(input.OutputDir, res.Design.ID+".audition.plan.json")
		if _, err := os.Stat(planPath); err != nil {
			t.Fatalf("侧车须落盘: %v", err)
		}
	})

	t.Run("plan-tampered-rejected", func(t *testing.T) {
		_, input, res := setup(t)
		cp, mp := CompiledPaths(input.OutputDir, res.Design.ID)
		planPath := filepath.Join(input.OutputDir, res.Design.ID+".audition.plan.json")
		raw, err := os.ReadFile(planPath)
		if err != nil {
			t.Fatalf("读侧车: %v", err)
		}
		if err := os.WriteFile(planPath, append(raw, []byte(" ")...), 0o644); err != nil {
			t.Fatalf("手改侧车: %v", err)
		}
		if _, err := VerifyCompiled(cp, mp, input); err == nil {
			t.Fatalf("手改侧车须被 manifest 拒绝（fail-closed）")
		}
	})

	t.Run("plan-missing-rejected-and-refresh-restores", func(t *testing.T) {
		_, input, res := setup(t)
		cp, mp := CompiledPaths(input.OutputDir, res.Design.ID)
		planPath := filepath.Join(input.OutputDir, res.Design.ID+".audition.plan.json")
		if err := os.Remove(planPath); err != nil {
			t.Fatalf("删侧车: %v", err)
		}
		if _, err := VerifyCompiled(cp, mp, input); err == nil {
			t.Fatalf("侧车缺失须判缓存不可用（fail-closed）")
		}
		refreshed, rep, cached := RefreshCompiled(input)
		if cached || rep.HasErrors() || refreshed == nil {
			t.Fatalf("侧车缺失后 RefreshCompiled 须重编译成功（cached=%v）", cached)
		}
		if _, err := os.Stat(planPath); err != nil {
			t.Fatalf("重编译须恢复侧车: %v", err)
		}
	})

	t.Run("design-change-recompiles-plan", func(t *testing.T) {
		p, input, _ := setup(t)
		// 设计源改 bars 窗口 → 卡/侧车均须失效重编译，侧车秒域更新。
		src := strings.ReplaceAll(string(readFormatFixture(t, "design-midi-audition.yaml")), "\r\n", "\n")
		src = addS2Prereqs(t, src, "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
		src = mutate(t, src, "        chain: chain-clean\n        transport: {loop: true, stop: user}", "        chain: chain-clean\n        bars: [1, 1]\n        transport: {loop: true, stop: user}")
		if err := os.WriteFile(p.designPath, []byte(src), 0o644); err != nil {
			t.Fatalf("改设计源: %v", err)
		}
		res, rep, cached := RefreshCompiled(input)
		if cached || rep.HasErrors() || res == nil {
			t.Fatalf("侧车窗口变化须重编译（cached=%v err=%v）", cached, rep.Err())
		}
		plan := readPlanJSON(t, input.OutputDir, res.Design.ID)
		nodes := asList(t, plan["nodes"], "nodes")
		aud := asMap(t, asMap(t, nodes[0], "nodes[0]")["audition"], "audition")
		trn := asMap(t, aud["transport"], "transport")
		// bars[1,1]：1 小节 = 2 拍 = 1.5 秒
		if trn["end_seconds"] != float64(1.5) {
			t.Fatalf("设计源改窗后侧车秒域须重编译（end=%v，want 1.5）", trn["end_seconds"])
		}
	})
}

// ============================================================================
// 红→绿 5：白页示例边界：卡 v0 仍需 nodes/done_when 等，编译 fail-closed；
// 侧车 plan-only 入口仍可为格式示例产出快照（见 TestS2BuildAuditionPlanExamples）
// ============================================================================

func TestS2WhitePageCompileFailClosed(t *testing.T) {
	p := setupS2ExamplePackage(t, "design-blank.yaml", nil)
	input := p.s2Input(t)
	rep := compileReport(t, input)
	// 卡 v0 本体不动：白页（0 节点/无 objectives/regions/checks）不能编译成卡。
	if !rep.HasErrors() {
		t.Fatalf("白页示例在卡 v0 下须编译 fail-closed")
	}
	planPath := filepath.Join(input.OutputDir, "blank-whiteboard.audition.plan.json")
	if _, err := os.Stat(planPath); err == nil {
		t.Fatalf("编译失败不得落侧车（fail-closed）")
	}
}

// ============================================================================
// 黄金侧车快照：S1 四示例（MIDI/音频/answer_track/白页）plan-only 构建字节快照
// ============================================================================

// TestS2BuildAuditionPlanExamplesSnapshot 用 BuildAuditionPlan（plan-only 入口，不要求
// 卡 v0 运行必需段）对 S1 四示例产出侧车，与 testdata/format-v1/expected-plans/ 黄金
// 快照逐字节对比；同输入两次构建字节一致（确定性）。示例内容不改，包内夹具按编译
// 准入准备（MIDI 换可解析 SMF + catalog；audio 用 wav 夹具）。
func TestS2BuildAuditionPlanExamplesSnapshot(t *testing.T) {
	cases := []struct {
		example string
		golden  string
	}{
		{"design-midi-audition.yaml", "audition-minimal.audition.plan.json"},
		{"design-audio-audition.yaml", "audition-audio.audition.plan.json"},
		{"design-answer-track.yaml", "audition-answer-track.audition.plan.json"},
		{"design-blank.yaml", "blank-whiteboard.audition.plan.json"},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			p := setupS2ExamplePackage(t, c.example, nil)
			input := p.s2Input(t)
			plan, raw, rep := BuildAuditionPlan(input)
			if rep.HasErrors() {
				t.Fatalf("plan-only 构建 E:\n%s", rep.String())
			}
			if plan == nil || plan.SchemaVersion != AuditionPlanSchemaVersion {
				t.Fatalf("侧车 schema=%+v", plan)
			}
			if plan.ProducesAudioAsset {
				t.Fatalf("produces_audio_asset 须恒 false")
			}
			if plan.CardID == "" {
				t.Fatalf("侧车 card_id 为空")
			}
			_, raw2, _ := BuildAuditionPlan(input)
			if !bytes.Equal(raw, raw2) {
				t.Fatalf("侧车构建不确定（两次字节不同）")
			}
			wantPath := filepath.Join("testdata", "format-v1", "expected-plans", c.golden)
			want, err := os.ReadFile(wantPath)
			if err != nil {
				t.Fatalf("读黄金快照: %v", err)
			}
			// core.autocrlf=true：干净检出黄金文件为 CRLF；比较前归一为 LF。
			wantLF := bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
			if !bytes.Equal(raw, wantLF) {
				t.Fatalf("侧车黄金快照不一致（%s）:\n--- want ---\n%s\n--- got ---\n%s", wantPath, wantLF, raw)
			}
		})
	}
}

// ============================================================================
// 黄金守卫：旧 design.v1 编译卡/资产逐字节不变（S2 只新增侧车）
// ============================================================================

func TestS2DesignV1CardGoldenUnchanged(t *testing.T) {
	// 基线（S2 改动前 main 编译产物）：
	//   sha256(card yaml)=f4ee46ab0b13b272c852a09a244026c6da31afa91eeb5af767feba6ed39a74e0
	//   len=12712；admitted assets=2（sha 见下）；W 清单=23。
	const wantCardSHA = "f4ee46ab0b13b272c852a09a244026c6da31afa91eeb5af767feba6ed39a74e0"
	p := setupTestPackage(t)
	input := p.input(t)
	res := mustCompile(t, input)
	sum := sha256.Sum256(res.CardYAML)
	if got := hex.EncodeToString(sum[:]); got != wantCardSHA {
		t.Fatalf("旧 design.v1 编译卡字节变化（S2 只应新增侧车，卡/资产不变）: got %s len=%d", got, len(res.CardYAML))
	}
	if len(res.Manifest.Receipt.AdmittedAssets) != 2 {
		t.Fatalf("旧 design.v1 准入资产=%d（应仍 2）", len(res.Manifest.Receipt.AdmittedAssets))
	}
	wantAssets := map[string]string{
		"prototype-midi":         "3f7974e0dbf55c8268b88235a6ea7dbddb7a13b6c33e8b505099daca8b5588e1",
		"theme-reference-rhythm": "be6145a684ec228c706115c7980e3f18e51f7d5bfe0f05998cfa55ce743cde44",
	}
	for _, a := range res.Manifest.Receipt.AdmittedAssets {
		if want, ok := wantAssets[a.MaterialID]; !ok || a.SHA256 != want {
			t.Fatalf("旧 design.v1 资产变化: %+v", a)
		}
	}
	if len(res.Manifest.Warnings) != 23 {
		t.Fatalf("旧 design.v1 W 清单=%d（应仍 23）", len(res.Manifest.Warnings))
	}
}
