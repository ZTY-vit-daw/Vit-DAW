package legameassembly

// 609-D LESSON-COMPILE-BRIDGE-1（v3 重启）黄金门：结构等价——当前 main 重采的
// 旧路径装配（课程文档 + DefaultCourse + 题库派生绑定 + 缺省资产锚）对新路径
// （v3 设计源 + Assemble 桥）逐字段 diff。
//
// 口径（卡面 2026-12-04 恢复裁定）：
//   - 差异 = 空集，或仅限下方显式登记表（每条：字段 / 旧值 / 新值 / 为何等价）；
//   - 登记表之外任何差异 = 红，并打印差异路径与两侧值；
//   - 比较仍以「测试时旧路径 vs 新路径」为准，不拿旧 sha 硬编码；
//   - 设计源或课程文档不存在则 Skip（夹具缺席，不伪装通过）。
//
// `10 纪律：本测试只读 coord/ 课例包；零写盘、零 LLM、零栈。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"vit-daw-agent/internal/legamedesign"
	"vit-daw-agent/internal/lessonbank"
	"vit-daw-agent/internal/lessonrun"
)

// unit2FixturePaths 是 unit2 课例包 fixture 的绝对路径集合。
type unit2FixturePaths struct {
	Root       string
	PackageDir string
	Document   string
	Design     string
	Bank       string
	Corpus     []string
	Seed       string
	VersionB   string
}

func unit2Fixtures(t *testing.T) unit2FixturePaths {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	root, err := filepath.Abs(filepath.Join(wd, "..", "..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	pkg := filepath.Join(root, "coord", "lesson-designs", "music-creation-unit2")
	return unit2FixturePaths{
		Root:       root,
		PackageDir: pkg,
		Document:   filepath.Join(pkg, "lesson-document.v0.yaml"),
		Design:     filepath.Join(pkg, "design.v2.yaml"),
		Bank:       filepath.Join(pkg, "lessonbank", "bank.yaml"),
		Corpus: []string{
			filepath.Join(root, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
			filepath.Join(pkg, "lessonbank", "unit2-core-materials.readings.yaml"),
			filepath.Join(pkg, "lessonbank", "unit2-lieshimuqian.readings.yaml"),
		},
		Seed:     filepath.Join(pkg, "assets", "seed-midi-manifest.json"),
		VersionB: "C:/ProgramData/Surge XT/patches_factory/Keys/EP 1.fxp",
	}
}

// legacyInputs 返回旧路径（课程文档）装配输入。
func (p unit2FixturePaths) legacyInputs() Inputs {
	return Inputs{
		PackageRoot:      p.PackageDir,
		DocumentPath:     p.Document,
		BankPath:         p.Bank,
		CorpusPaths:      p.Corpus,
		SeedManifestPath: p.Seed,
		VersionBPreset:   p.VersionB,
	}
}

// designInputs 返回 v3 设计源装配输入（题库/读数卷由设计源 bank.sources[] 派生，
// 输入仅带 seed/preset 两个设计源未表达的资源锚）。
func (p unit2FixturePaths) designInputs() Inputs {
	return Inputs{
		PackageRoot:      p.PackageDir,
		DesignPath:       p.Design,
		SeedManifestPath: p.Seed,
		VersionBPreset:   p.VersionB,
	}
}

// parseUnit2Design 读取并解析 unit2 v3 设计源（Parse 已含 Validate 门）。
func parseUnit2Design(t *testing.T, p unit2FixturePaths) *legamedesign.Design {
	t.Helper()
	data, err := os.ReadFile(p.Design)
	if err != nil {
		t.Fatalf("读取设计源失败: %v", err)
	}
	design, report := legamedesign.Parse(data)
	if design == nil || report.HasErrors() {
		t.Fatalf("unit2 设计源须 Parse 0 E:\n%s", report.String())
	}
	return design
}

// deriveLegacyBindings 复刻 lessonrun.Engine.ensureBank 的题库派生绑定（旧路径
// 运行时有效绑定）。
func deriveLegacyBindings(t *testing.T, in Inputs) map[string][2]string {
	t.Helper()
	corpus, err := lessonbank.LoadCorpus(in.CorpusPaths...)
	if err != nil {
		t.Fatalf("读数语料加载失败: %v", err)
	}
	loaded, err := lessonbank.LoadBankFile(in.BankPath, corpus)
	if err != nil {
		t.Fatalf("题库加载失败: %v", err)
	}
	bindings, err := lessonbank.DeriveStepBindings(loaded.Bank)
	if err != nil {
		t.Fatalf("题目绑定派生失败: %v", err)
	}
	return bindings
}

// repoRelative 把 fixture 绝对路径归一为仓库相对 POSIX 路径（登记表可读化）。
func repoRelative(root, path string) string {
	if path == "" {
		return ""
	}
	if rel, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

// comparableAnchors 是黄金门比较用锚结构（相对路径化；字段名稳定）。
type comparableAnchors struct {
	Source         string   `json:"source"`
	SourcePath     string   `json:"source_path"`
	Bank           string   `json:"bank"`
	Corpus         []string `json:"corpus"`
	SeedManifest   string   `json:"seed_manifest"`
	VersionBPreset string   `json:"version_b_preset"`
}

func comparableAnchorsFrom(root string, a Anchors) comparableAnchors {
	out := comparableAnchors{
		Source:         a.Source,
		SourcePath:     repoRelative(root, a.SourcePath),
		Bank:           repoRelative(root, a.Bank),
		SeedManifest:   repoRelative(root, a.SeedManifest),
		VersionBPreset: a.VersionBPreset,
	}
	for _, p := range a.Corpus {
		out.Corpus = append(out.Corpus, repoRelative(root, p))
	}
	return out
}

// comparableAssembly 是黄金门的规范化结构（lessonrun 装配输入面 + 锚）。
type comparableAssembly struct {
	LessonID       string                            `json:"lesson_id"`
	Steps          []lessonrun.StepConfig            `json:"steps"`
	Bindings       map[string][2]string              `json:"bindings"`
	TeachBodies    map[string]lessonrun.TeachBody    `json:"teach_bodies"`
	ExerciseBodies map[string]lessonrun.ExerciseSpec `json:"exercise_bodies"`
	AnswerBodies   map[string]lessonrun.AnswerSpec   `json:"answer_bodies"`
	Anchors        comparableAnchors                 `json:"anchors"`
}

// equivalentDiff 是显式登记的结构差异（每条必须写清字段/旧值/新值/为何等价）。
type equivalentDiff struct {
	Field  string
	Legacy string
	Bridge string
	Why    string
}

// fileSHA256 返回文件 sha256（等价性亲证：主读数卷原件与包内副本逐字节相同）。
func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取文件失败 %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// flattenJSON 把任意值拍平成 路径→规范 JSON 值（数组下标用 [i]；map 键排序无关）。
func flattenJSON(prefix string, v any, out map[string]string) {
	switch typed := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for k := range typed {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := k
			if prefix != "" {
				p = prefix + "." + k
			}
			flattenJSON(p, typed[k], out)
		}
	case []any:
		for i, val := range typed {
			flattenJSON(fmt.Sprintf("%s[%d]", prefix, i), val, out)
		}
	default:
		raw, _ := json.Marshal(v)
		out[prefix] = string(raw)
	}
}

func jsonFlatten(t *testing.T, v any) map[string]string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("JSON 序列化失败: %v", err)
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("JSON 反序列化失败: %v", err)
	}
	out := map[string]string{}
	flattenJSON("", generic, out)
	return out
}

// TestBridgeMatchesLegacyAssembly_Unit2 是 609-D 黄金门（v3 重启版）。
func TestBridgeMatchesLegacyAssembly_Unit2(t *testing.T) {
	p := unit2Fixtures(t)
	for _, required := range []string{p.Document, p.Design} {
		if _, err := os.Stat(required); os.IsNotExist(err) {
			t.Skipf("夹具缺席（%s），黄金门跳过", required)
		}
	}

	// ---- 旧路径（测试时现场重采）：装配桥课程骨架 documentCourse() + 课程文档 + 题库派生绑定 ----
	legacy, err := AssembleFromDocument(p.legacyInputs())
	if err != nil {
		t.Fatalf("旧路径装配失败: %v", err)
	}
	legacyBindings := deriveLegacyBindings(t, p.legacyInputs())
	legacyComparable := comparableAssembly{
		LessonID:       legacy.LessonID,
		Steps:          documentCourse().WithQuestionBindings(legacyBindings).Steps,
		Bindings:       legacyBindings,
		TeachBodies:    legacy.TeachBodies,
		ExerciseBodies: legacy.ExerciseBodies,
		AnswerBodies:   legacy.AnswerBodies,
		Anchors:        comparableAnchorsFrom(p.Root, legacy.Anchors),
	}

	// ---- 新路径：v3 设计源 → Assemble 桥 ----
	design := parseUnit2Design(t, p)
	bridge, err := Assemble(design, p.designInputs())
	if err != nil {
		t.Fatalf("设计源装配失败: %v", err)
	}
	bridgeBindings := bridge.Bindings
	if len(bridgeBindings) == 0 {
		t.Fatalf("设计源装配未产出题目绑定")
	}
	bridgeComparable := comparableAssembly{
		LessonID:       bridge.LessonID,
		Steps:          bridge.EffectiveCourse().Steps,
		Bindings:       bridgeBindings,
		TeachBodies:    bridge.TeachBodies,
		ExerciseBodies: bridge.ExerciseBodies,
		AnswerBodies:   bridge.AnswerBodies,
		Anchors:        comparableAnchorsFrom(p.Root, bridge.Anchors),
	}

	// ---- 显式登记表（每条：字段/旧值/新值/为何等价）----
	var registered []equivalentDiff
	addRegistered := func(field, legacyValue, bridgeValue, why string) {
		registered = append(registered, equivalentDiff{
			Field: field, Legacy: legacyValue, Bridge: bridgeValue, Why: why,
		})
	}

	// 1/2. 来源身份：document → design（同一课例包的两种事实源形态）。
	if legacyComparable.Anchors.Source != SourceDocument || bridgeComparable.Anchors.Source != SourceDesign {
		t.Fatalf("来源锚异常: legacy=%q bridge=%q", legacyComparable.Anchors.Source, bridgeComparable.Anchors.Source)
	}
	addRegistered("anchors.source", legacyComparable.Anchors.Source, bridgeComparable.Anchors.Source,
		"来源切换：旧路径=课程文档，新路径=v3 设计源；两者是同一课例包的两种事实源形态（本卡只切换装配输入，不切入口）")
	if legacyComparable.Anchors.SourcePath == bridgeComparable.Anchors.SourcePath {
		t.Fatalf("登记表 stale：anchors.source_path 两侧相同（%q）", bridgeComparable.Anchors.SourcePath)
	}
	addRegistered("anchors.source_path", legacyComparable.Anchors.SourcePath, bridgeComparable.Anchors.SourcePath,
		"来源文件路径：课程文档 vs 设计源 YAML（同目录同课例包；内容由本测试逐字段对拍证明等价）")

	// 3. 主读数卷路径：旧路径用 coord/runs/LESSON-READINGS-1 原件；设计源 bank.sources[]
	// 指向包内副本（TestUnit2MainReadings 守护逐字节相同）。等价性由 sha256 亲证。
	legacyMain, bridgeMain := legacyComparable.Anchors.Corpus[0], bridgeComparable.Anchors.Corpus[0]
	if legacyMain == bridgeMain {
		t.Fatalf("登记表 stale：anchors.corpus[0] 两侧相同（%q）", bridgeMain)
	}
	if shaOld, shaNew := fileSHA256(t, legacy.Anchors.Corpus[0]), fileSHA256(t, bridge.Anchors.Corpus[0]); shaOld != shaNew {
		t.Fatalf("主读数卷原件/副本 sha256 不同（%s vs %s），登记理由不成立", shaOld, shaNew)
	} else {
		t.Logf("主读数卷原件/副本 sha256 相同: %s", shaOld)
	}
	addRegistered("anchors.corpus[0]", legacyMain, bridgeMain,
		"主读数卷路径：原件（coord/runs/LESSON-READINGS-1/readings.yaml）vs 设计源包内副本（lessonbank/unit2-main.readings.yaml）；sha256 逐字节相同（609-C 守护 TestUnit2MainReadings），题库三验结果因此逐项一致")

	// 4. s18「先听原旋律」试听：课程文档不声明（引擎写死），设计源按 609-C 显式登记。
	legacyS18 := legacyComparable.TeachBodies["s18_reference"].Audition
	if len(legacyS18) != 0 {
		t.Fatalf("旧路径 s18 teach.audition 期望 0 条（课程文档未声明），got %d", len(legacyS18))
	}
	bridgeS18 := bridgeComparable.TeachBodies["s18_reference"].Audition
	if len(bridgeS18) != 1 || bridgeS18[0].Ref != "reference-sanshilipu-melody-v2" || bridgeS18[0].Bars != [2]int{0, 0} {
		t.Fatalf("新路径 s18 teach.audition 期望 [reference-sanshilipu-melody-v2 bars=[0,0]]，got %+v", bridgeS18)
	}
	addRegistered("teach_bodies.s18_reference.audition", "[]",
		`[{"ref":"reference-sanshilipu-melody-v2","bars":[0,0]}]`,
		"593 引擎写死 ref 显式化：旧路径 s18 运行时由 lessonrun/engine.go practice3ReferenceMelodyRef 硬编码播放「先听原旋律」（课程文档 teach.audition 为空），设计源按 609-C 覆盖表把该试听显式登记为 auditions[]（bars 缺省=整曲→[0,0]）；两份事实源对该运行时试听等价，609-C/618 均登记为已知 +1 差异")

	// 5. s18 作答约束：课程文档无 answer 块（引擎缺省十六分网格），设计源显式声明 grid=sixteenth。
	if _, ok := legacyComparable.AnswerBodies["s18_reference"]; ok {
		t.Fatalf("旧路径 s18 answer_bodies 期望缺省（课程文档无 answer 块），got %+v", legacyComparable.AnswerBodies["s18_reference"])
	}
	bridgeS18Answer, ok := bridgeComparable.AnswerBodies["s18_reference"]
	if !ok || bridgeS18Answer.Grid != "sixteenth" {
		t.Fatalf("新路径 s18 answer_bodies 期望 {grid:\"sixteenth\"}，got %+v ok=%v", bridgeS18Answer, ok)
	}
	addRegistered("answer_bodies.s18_reference.grid", "<absent>", "sixteenth",
		"设计源显式化运行期缺省：lessonrun AnswerSpec 口径「AnswerGrid 空=缺省十六分网格」（course.go:30-38；判分/编辑器同口径），课程文档 s18 无 answer 块=按缺省十六分执行；设计源显式写 sixteenth 后运行时有效网格不变（面板显示同值显式化）")

	// ---- 归一化登记差异后，其余必须逐字段相同 ----
	legacyNorm, bridgeNorm := comparableAssembly{}, comparableAssembly{}
	legacyNorm, bridgeNorm = legacyComparable, bridgeComparable
	legacyNorm.Anchors.Source = "<registered>"
	bridgeNorm.Anchors.Source = "<registered>"
	legacyNorm.Anchors.SourcePath = "<registered>"
	bridgeNorm.Anchors.SourcePath = "<registered>"
	legacyNorm.Anchors.Corpus = append([]string(nil), legacyComparable.Anchors.Corpus...)
	bridgeNorm.Anchors.Corpus = append([]string(nil), bridgeComparable.Anchors.Corpus...)
	legacyNorm.Anchors.Corpus[0] = "<registered>"
	bridgeNorm.Anchors.Corpus[0] = "<registered>"
	legacyNorm.TeachBodies = cloneTeachBodies(legacyComparable.TeachBodies)
	bridgeNorm.TeachBodies = cloneTeachBodies(bridgeComparable.TeachBodies)
	if body, ok := legacyNorm.TeachBodies["s18_reference"]; ok {
		body.Audition = nil
		legacyNorm.TeachBodies["s18_reference"] = body
	}
	if body, ok := bridgeNorm.TeachBodies["s18_reference"]; ok {
		body.Audition = nil
		bridgeNorm.TeachBodies["s18_reference"] = body
	}
	legacyNorm.AnswerBodies = cloneAnswerBodies(legacyComparable.AnswerBodies)
	bridgeNorm.AnswerBodies = cloneAnswerBodies(bridgeComparable.AnswerBodies)
	delete(bridgeNorm.AnswerBodies, "s18_reference")
	delete(legacyNorm.AnswerBodies, "s18_reference")

	legacyFlat, bridgeFlat := jsonFlatten(t, legacyNorm), jsonFlatten(t, bridgeNorm)
	paths := make([]string, 0, len(legacyFlat)+len(bridgeFlat))
	seen := map[string]bool{}
	for k := range legacyFlat {
		if !seen[k] {
			seen[k] = true
			paths = append(paths, k)
		}
	}
	for k := range bridgeFlat {
		if !seen[k] {
			seen[k] = true
			paths = append(paths, k)
		}
	}
	sort.Strings(paths)
	var diffs []string
	for _, path := range paths {
		if legacyFlat[path] != bridgeFlat[path] {
			diffs = append(diffs, fmt.Sprintf("%s: legacy=%s bridge=%s", path, legacyFlat[path], bridgeFlat[path]))
		}
	}
	if len(diffs) > 0 {
		t.Fatalf("黄金门出现登记表之外的差异（%d 条）——不得改登记表凑绿，停并交 lead:\n  %s",
			len(diffs), joinLines(diffs))
	}
	t.Logf("黄金门 PASS：差异 = 空集（登记表 %d 条显式等价差异，逐条见下）；其余字段全等", len(registered))
	for i, d := range registered {
		t.Logf("%d. %-38s legacy=%s bridge=%s\n   为何等价：%s", i+1, d.Field, d.Legacy, d.Bridge, d.Why)
	}
}

// joinLines 错误消息多行拼接。
func joinLines(lines []string) string {
	out := ""
	for i, line := range lines {
		if i > 0 {
			out += "\n  "
		}
		out += line
	}
	return out
}

func cloneTeachBodies(in map[string]lessonrun.TeachBody) map[string]lessonrun.TeachBody {
	out := make(map[string]lessonrun.TeachBody, len(in))
	for k, v := range in {
		v.Points = append([]string(nil), v.Points...)
		v.Audition = append([]lessonrun.TeachAudition(nil), v.Audition...)
		v.Images = append([]lessonrun.TeachImage(nil), v.Images...)
		v.CommonMistakes = append([]string(nil), v.CommonMistakes...)
		out[k] = v
	}
	return out
}

func cloneAnswerBodies(in map[string]lessonrun.AnswerSpec) map[string]lessonrun.AnswerSpec {
	out := make(map[string]lessonrun.AnswerSpec, len(in))
	for k, v := range in {
		v.Durations = append([]string(nil), v.Durations...)
		out[k] = v
	}
	return out
}
