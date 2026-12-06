package projectpackage

// 607 S3b：S2 侧车加载/校验测试（工程包自动定位 + 显式路径 + fail-honest 负例）。
// 测试卫生：全部 temp 工程包（t.TempDir），只读 S1 示例夹具。

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vit-daw-agent/internal/legamedesign"
)

// auditionPlanSourceDir 建可编译的 S1 MIDI 材料示例设计源目录（示例 + 最小编译必需段）。
func auditionPlanSourceDir(t *testing.T) string {
	t.Helper()
	sourceDir := t.TempDir()
	formatRoot := filepath.Join("..", "legamedesign", "testdata", "format-v1")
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
	designPath := filepath.Join(formatRoot, "design-midi-audition.yaml")
	raw, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatalf("读示例设计源: %v", err)
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")
	src = strings.Replace(src, "\nflow:\n", "\n  regions:\n    - {id: r1, track: reference-track, locator: {clip_alias: clip-1, bars: 1}, purpose: 试听窗口}\nflow:\n", 1)
	src = strings.Replace(src, "      lead: human\n      uses_materials: [motif-midi]\n", "      complete_when: [c-intent]\n      lead: human\n      uses_materials: [motif-midi]\n", 1)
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
	// 占位 MIDI → 可解析 SMF（T-13 notes 非空）+ catalog。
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

// auditionPlanTestPackage 导入一个带侧车（MIDI 材料/乐器/FX/audition）的乐局工程包。
func auditionPlanTestPackage(t *testing.T) (projectPath, projectUUID, packageDir, cardID string, result *LegameImportResult) {
	t.Helper()
	projectPath, projectUUID = legameTestProject(t, "audition-plan")
	result, report, err := ImportLegameDesign(LegameImportOptions{
		ProjectPath: projectPath,
		ProjectUUID: projectUUID,
		SourceDir:   auditionPlanSourceDir(t),
		Overrides:   legameTestOverrides(),
	})
	if err != nil {
		t.Fatalf("ImportLegameDesign: %v", err)
	}
	if report.HasErrors() {
		t.Fatalf("导入不应有 E: %s", report.String())
	}
	packageDir, _, err = Discover(projectPath, projectUUID)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	return projectPath, projectUUID, packageDir, result.CardID, result
}

// TestLoadLegameAuditionPlanPackage 工程包自动定位：schema/card id/资产 sha/结构均在位。
func TestLoadLegameAuditionPlanPackage(t *testing.T) {
	projectPath, projectUUID, _, cardID, _ := auditionPlanTestPackage(t)
	loaded, err := LoadLegameAuditionPlan(projectPath, projectUUID, "", "")
	if err != nil {
		t.Fatalf("LoadLegameAuditionPlan(package): %v", err)
	}
	if loaded.FromExplicitPath {
		t.Fatalf("工程包模式不应标记 explicit")
	}
	if loaded.Plan == nil || loaded.Plan.SchemaVersion != legamedesign.AuditionPlanSchemaVersion {
		t.Fatalf("侧车 schema=%+v", loaded.Plan)
	}
	if loaded.CardID != cardID || loaded.Plan.CardID != cardID {
		t.Fatalf("card id 不一致: result=%q plan=%q want=%q", loaded.CardID, loaded.Plan.CardID, cardID)
	}
	if loaded.Plan.ProducesAudioAsset {
		t.Fatalf("produces_audio_asset 须恒 false")
	}
	if len(loaded.Plan.Instruments) != 1 || len(loaded.Plan.FXChains) != 2 || len(loaded.Plan.Nodes) != 1 {
		t.Fatalf("侧车结构不符: instr=%d fx=%d nodes=%d", len(loaded.Plan.Instruments), len(loaded.Plan.FXChains), len(loaded.Plan.Nodes))
	}
	if len(loaded.Assets) != 1 || loaded.Assets[0].Kind != "midi_reference" || loaded.Assets[0].MaterialID != "motif-midi" {
		t.Fatalf("侧车资产解析不符: %+v", loaded.Assets)
	}
	if _, statErr := os.Stat(loaded.Assets[0].AbsPath); statErr != nil {
		t.Fatalf("资产绝对路径不可读: %v", statErr)
	}
	if len(loaded.PlanSHA256) != 64 || loaded.ManifestPath == "" {
		t.Fatalf("侧车 sha/manifest 记录缺失: sha=%q manifest=%q", loaded.PlanSHA256, loaded.ManifestPath)
	}
	// 指定 card_id 与自动定位等价。
	same, err := LoadLegameAuditionPlan(projectPath, projectUUID, cardID, "")
	if err != nil || same.PlanSHA256 != loaded.PlanSHA256 {
		t.Fatalf("显式 card_id 加载不一致: %v", err)
	}
}

// TestLoadLegameAuditionPlanExplicitPath 显式 plan 路径模式（仍校验 schema/card_id/资产 sha）。
func TestLoadLegameAuditionPlanExplicitPath(t *testing.T) {
	projectPath, projectUUID, _, _, _ := auditionPlanTestPackage(t)
	pkg, err := LoadLegameAuditionPlan(projectPath, projectUUID, "", "")
	if err != nil {
		t.Fatalf("package load: %v", err)
	}
	explicit, err := LoadLegameAuditionPlan("", "", "", pkg.PlanPath)
	if err != nil {
		t.Fatalf("显式路径加载: %v", err)
	}
	if !explicit.FromExplicitPath || explicit.CardID != pkg.CardID || len(explicit.Assets) != 1 {
		t.Fatalf("显式路径结果错: %+v", explicit)
	}
}

// TestLoadLegameAuditionPlanFailHonest 缺失/非法/资产不符 fail-honest（可 errors.Is 判别）。
func TestLoadLegameAuditionPlanFailHonest(t *testing.T) {
	projectPath, projectUUID, packageDir, cardID, _ := auditionPlanTestPackage(t)
	pkg, err := LoadLegameAuditionPlan(projectPath, projectUUID, "", "")
	if err != nil {
		t.Fatalf("package load: %v", err)
	}
	_ = cardID

	t.Run("wrong-card-id-missing", func(t *testing.T) {
		_, err := LoadLegameAuditionPlan(projectPath, projectUUID, "no-such-card", "")
		if !errors.Is(err, ErrAuditionPlanMissing) {
			t.Fatalf("错 card id 须 ErrAuditionPlanMissing，got %v", err)
		}
	})
	t.Run("tampered-plan-invalid", func(t *testing.T) {
		planPath := pkg.PlanPath
		original, readErr := os.ReadFile(planPath)
		if readErr != nil {
			t.Fatalf("read plan: %v", readErr)
		}
		if writeErr := os.WriteFile(planPath, append(original, []byte(" ")...), 0o644); writeErr != nil {
			t.Fatalf("tamper plan: %v", writeErr)
		}
		t.Cleanup(func() { _ = os.WriteFile(planPath, original, 0o644) })
		if _, err := LoadLegameAuditionPlan(projectPath, projectUUID, "", ""); err == nil {
			t.Fatalf("手改侧车须报错（fail-closed）")
		}
	})
	t.Run("disabled-or-missing-package", func(t *testing.T) {
		_, err := LoadLegameAuditionPlan(filepath.Join(t.TempDir(), "plain.vit"), "uuid-plain", "", "")
		if !errors.Is(err, ErrAuditionPlanMissing) {
			t.Fatalf("非乐局工程须 ErrAuditionPlanMissing，got %v", err)
		}
	})
	t.Run("bad-schema-invalid", func(t *testing.T) {
		dir := t.TempDir()
		planPath := filepath.Join(dir, "bad.audition.plan.json")
		bad := `{"schema_version":"vit.legame_audition_plan.v9","card_id":"x","produces_audio_asset":false,"instruments":[],"fx_chains":[],"tracks":[],"nodes":[],"assets":[],"runtime_operations":[]}`
		if err := os.WriteFile(planPath, []byte(bad), 0o644); err != nil {
			t.Fatalf("write bad plan: %v", err)
		}
		_, err := LoadLegameAuditionPlan("", "", "", planPath)
		if !errors.Is(err, ErrAuditionPlanInvalid) {
			t.Fatalf("未知 schema 须 ErrAuditionPlanInvalid，got %v", err)
		}
	})
	t.Run("produces-audio-asset-true-invalid", func(t *testing.T) {
		dir := t.TempDir()
		planPath := filepath.Join(dir, "bad2.audition.plan.json")
		bad := `{"schema_version":"vit.legame_audition_plan.v0","card_id":"x","produces_audio_asset":true,"instruments":[],"fx_chains":[],"tracks":[],"nodes":[],"assets":[],"runtime_operations":[]}`
		if err := os.WriteFile(planPath, []byte(bad), 0o644); err != nil {
			t.Fatalf("write bad plan: %v", err)
		}
		_, err := LoadLegameAuditionPlan("", "", "", planPath)
		if !errors.Is(err, ErrAuditionPlanInvalid) {
			t.Fatalf("produces_audio_asset=true 须 ErrAuditionPlanInvalid，got %v", err)
		}
	})
	t.Run("asset-sha-mismatch", func(t *testing.T) {
		// 复制卡目录到 temp（plan + assets），改资产文件 → 显式路径模式报资产不符。
		cardDir := filepath.Dir(pkg.PlanPath)
		tempDir := t.TempDir()
		err := filepath.WalkDir(cardDir, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			rel, relErr := filepath.Rel(cardDir, path)
			if relErr != nil {
				return relErr
			}
			target := filepath.Join(tempDir, rel)
			if entry.IsDir() {
				return os.MkdirAll(target, 0o755)
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			return os.WriteFile(target, data, 0o644)
		})
		if err != nil {
			t.Fatalf("copy card dir: %v", err)
		}
		assetRel := pkg.Assets[0].RelPath
		assetPath := filepath.Join(tempDir, filepath.FromSlash(assetRel))
		if err := os.WriteFile(assetPath, []byte("tampered"), 0o644); err != nil {
			t.Fatalf("tamper asset: %v", err)
		}
		tempPlanPath := filepath.Join(tempDir, filepath.Base(pkg.PlanPath))
		_, err = LoadLegameAuditionPlan("", "", "", tempPlanPath)
		if !errors.Is(err, ErrAuditionPlanAssetMismatch) {
			t.Fatalf("资产 sha 不符须 ErrAuditionPlanAssetMismatch，got %v", err)
		}
	})
	t.Run("plan-missing-file", func(t *testing.T) {
		_ = packageDir
		planPath := filepath.Join(t.TempDir(), "nope.audition.plan.json")
		_, err := LoadLegameAuditionPlan("", "", "", planPath)
		if !errors.Is(err, ErrAuditionPlanMissing) {
			t.Fatalf("缺侧车须 ErrAuditionPlanMissing，got %v", err)
		}
	})
}
