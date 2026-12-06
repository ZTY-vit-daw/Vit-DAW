package projectpackage

// 605 LEGAME-COMPILE-AUDITION-1（S2）项目包侧测试：
// 导入 S1 示例设计源 → 编译产物（卡+侧车）进包；侧车随 legame/{cards} 迁移；
// 重开/revise 时侧车参与缓存校验（侧车缺失/手改 → fail-closed 重编译）。
// 端测边界：零栈文件装配；无真栈面。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// legameAuditionSourceDir 构造可编译的 S1 示例设计源目录（示例内容 + 最小编译必需段）。
// example 取 legamedesign/testdata/format-v1 下的文件名。
func legameAuditionSourceDir(t *testing.T, example, regionTrack, nodeAnchors string) string {
	t.Helper()
	sourceDir := t.TempDir()
	formatRoot := filepath.Join("..", "legamedesign", "testdata", "format-v1")
	// 复制示例资产/夹具树（设计源稍后覆盖为变异版）。
	err := filepath.WalkDir(formatRoot, func(p string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(formatRoot, p)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(sourceDir, rel)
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
	rawDesign, err := os.ReadFile(filepath.Join(formatRoot, example))
	if err != nil {
		t.Fatalf("读示例设计源: %v", err)
	}
	src := strings.ReplaceAll(string(rawDesign), "\r\n", "\n")
	src = strings.Replace(src, "\nflow:\n", "\n  regions:\n    - {id: r1, track: "+regionTrack+", locator: {clip_alias: clip-1, bars: 1}, purpose: 试听窗口}\nflow:\n", 1)
	for _, anchor := range strings.Split(nodeAnchors, "|") {
		src = strings.Replace(src, anchor, "      complete_when: [c-intent]\n"+anchor, 1)
	}
	src += `objectives:
  - {id: g1, kind: learning, description: 完成试听并回应, evidence_checks: [c-intent]}
checks:
  - {id: c-intent, purpose: task_progress, method: user_judgment, target: r1, criterion: 完成试听并回应, evidence: 用户回应, on_unavailable: request_review}
capability_requests:
  - {id: compose-ui, request: 交互卡与试听控制, required: true}
`
	if err := os.WriteFile(filepath.Join(sourceDir, LegameDesignFile), []byte(src), 0o644); err != nil {
		t.Fatalf("写设计源: %v", err)
	}
	// 占位 MIDI → 可解析 SMF（T-13 notes 非空）；catalog 准入 MIDI。
	if err := os.WriteFile(filepath.Join(sourceDir, "assets", "midi", "motif.mid"), legameTestSMF(t, [][3]int{{60, 0, 480}, {62, 480, 480}}), 0o644); err != nil {
		t.Fatalf("写 MIDI: %v", err)
	}
	catalog := `schema_version: vit.lesson_material_catalog.v0
items:
  - id: motif
    file: assets/midi/motif.mid
    status: generated_symbolic_checked
    sound_check: not_performed
`
	if err := os.WriteFile(filepath.Join(sourceDir, "assets", "catalog.yaml"), []byte(catalog), 0o644); err != nil {
		t.Fatalf("写 catalog: %v", err)
	}
	return sourceDir
}

// legameAuditionImport 导入示例设计源（R5 覆盖参数；判定面/闭包表用 first-course 登记，
// 与包内重开/revise 的重编译路径一致——工程包元数据不持久化自定义表，S2 边界）。
func legameAuditionImport(t *testing.T, projectPath, projectUUID, sourceDir string) *LegameImportResult {
	t.Helper()
	result, report, err := ImportLegameDesign(LegameImportOptions{
		ProjectPath: projectPath,
		ProjectUUID: projectUUID,
		SourceDir:   sourceDir,
		Overrides:   legameTestOverrides(),
	})
	if err != nil {
		t.Fatalf("ImportLegameDesign: %v", err)
	}
	if report.HasErrors() {
		t.Fatalf("导入不应有 E: %s", report.String())
	}
	return result
}

// findAuditionPlan 在包内 cards 目录找唯一侧车文件（返回绝对路径）。
func findAuditionPlan(t *testing.T, packageDir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(legameCardsPath(packageDir), "*", "*.audition.plan.json"))
	if err != nil {
		t.Fatalf("glob 侧车: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("编译侧车须随 cards 进包（got %d 个: %v）", len(matches), matches)
	}
	return matches[0]
}

func readPlanFile(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读侧车: %v", err)
	}
	var plan map[string]any
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatalf("侧车非合法 JSON: %v", err)
	}
	return plan
}

func TestLegameImportCarriesAuditionPlan(t *testing.T) {
	sourceDir := legameAuditionSourceDir(t, "design-midi-audition.yaml", "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
	projectPath, uuid := legameTestProject(t, "audition-midi")
	result := legameAuditionImport(t, projectPath, uuid, sourceDir)
	if result.CardID == "" {
		t.Fatalf("导入结果=%+v", result)
	}
	packageDir, _, err := Discover(projectPath, uuid)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	planPath := findAuditionPlan(t, packageDir)
	plan := readPlanFile(t, planPath)
	if plan["schema_version"] != "vit.legame_audition_plan.v0" || plan["produces_audio_asset"] != false {
		t.Fatalf("侧车 schema/produces=%v/%v", plan["schema_version"], plan["produces_audio_asset"])
	}
	nodes, _ := plan["nodes"].([]any)
	if len(nodes) != 1 {
		t.Fatalf("侧车 nodes=%v", plan["nodes"])
	}
	// 装配装载：卡可装载且缓存命中（侧车参与缓存校验后仍命中）
	loaded, loadReport, err := LoadLegameCard(projectPath, uuid)
	if err != nil {
		t.Fatalf("LoadLegameCard: %v", err)
	}
	if loadReport != nil && loadReport.HasErrors() {
		t.Fatalf("Load 不应有 E: %s", loadReport.String())
	}
	if loaded == nil || loaded.Card == nil || !loaded.Cached {
		t.Fatalf("装配装载/缓存命中失败: %+v", loaded)
	}
}

func TestLegameImportCarriesAudioAuditionPlan(t *testing.T) {
	sourceDir := legameAuditionSourceDir(t, "design-audio-audition.yaml", "audio-track", "      lead: human\n      uses_materials: [reference-audio]\n")
	projectPath, uuid := legameTestProject(t, "audition-audio")
	result := legameAuditionImport(t, projectPath, uuid, sourceDir)
	packageDir, _, err := Discover(projectPath, uuid)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	plan := readPlanFile(t, findAuditionPlan(t, packageDir))
	assets, _ := plan["assets"].([]any)
	if len(assets) != 1 {
		t.Fatalf("audio 侧车 assets=%v", plan["assets"])
	}
	asset, _ := assets[0].(map[string]any)
	if asset["kind"] != "audio_clip" {
		t.Fatalf("audio 侧车资产 kind=%v", asset["kind"])
	}
	// 包内卡没有 audio 资产（卡 v0 不动）；侧车 audio_clip 文件随包可解析
	loaded, _, err := LoadLegameCard(projectPath, uuid)
	if err != nil || loaded == nil || loaded.Card == nil {
		t.Fatalf("audio 装配装载失败: %v", err)
	}
	if len(loaded.Card.Assets) != 0 {
		t.Fatalf("卡 v0 assets 不得含 audio: %+v", loaded.Card.Assets)
	}
	rel, _ := asset["file"].(string)
	if rel == "" {
		t.Fatalf("audio_clip.file 为空")
	}
	cardDir := filepath.Dir(filepath.Join(packageDir, result.CardRel))
	if _, err := os.Stat(filepath.Join(cardDir, filepath.FromSlash(rel))); err != nil {
		t.Fatalf("audio_clip 文件须随包落在 cards 目录: %v", err)
	}
}

func TestLegameAuditionPlanTamperRecompiles(t *testing.T) {
	sourceDir := legameAuditionSourceDir(t, "design-midi-audition.yaml", "reference-track", "      lead: human\n      uses_materials: [motif-midi]\n")
	projectPath, uuid := legameTestProject(t, "audition-tamper")
	legameAuditionImport(t, projectPath, uuid, sourceDir)
	packageDir, _, err := Discover(projectPath, uuid)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	planPath := findAuditionPlan(t, packageDir)
	raw, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("读侧车: %v", err)
	}
	if err := os.WriteFile(planPath, append(raw, []byte(" ")...), 0o644); err != nil {
		t.Fatalf("手改侧车: %v", err)
	}
	loaded, _, err := LoadLegameCard(projectPath, uuid)
	if err != nil {
		t.Fatalf("手改侧车后重开须 fail-closed 重编译修复: %v", err)
	}
	if loaded == nil || loaded.Card == nil || loaded.Cached {
		t.Fatalf("手改侧车应触发重编译（cached 应为 false）: %+v", loaded)
	}
	repaired, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("重读侧车: %v", err)
	}
	if strings.HasSuffix(string(repaired), " }") || len(repaired) == len(raw)+1 {
		t.Fatalf("重编译须重写侧车（手改被覆盖）")
	}
}
