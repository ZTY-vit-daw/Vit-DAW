package lessonbank

// 530 LESSON-TEACH-MATERIAL-1：材料音频 manifest 缝与 PayloadMaterial
// .audio_file_path 单测。仓库 manifest 本体（coord/lesson-designs/
// music-creation-unit2/assets/wav/material-wav-manifest.json）在资产腿已与
// 513 渲染报告逐枚交叉核对；本文件只测缝行为（映射两态/别名/缺文件降级/
// env 门控/BuildPayload 挂载），运行状态一律 t.TempDir（仓库测试纪律）。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWavManifestTwoStatesAndAlias(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.wav"), []byte("RIFF"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "material-wav-manifest.json")
	doc := map[string]any{
		"materials": map[string]any{
			"ref-live":    map[string]any{"file": "a.wav", "sha256": "aa", "duration_seconds": 1.5},
			"ref-alias":   map[string]any{"file": "a.wav", "alias_of": "ref-live"},
			"ref-missing": map[string]any{"file": "ghost.wav"},
			"ref-empty":   map[string]any{"file": "   "},
		},
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	table, err := LoadWavManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadWavManifest: %v", err)
	}
	if table["ref-live"] != filepath.Join(dir, "a.wav") {
		t.Fatalf("在盘键应解析为绝对路径，got %q", table["ref-live"])
	}
	if table["ref-alias"] != filepath.Join(dir, "a.wav") {
		t.Fatalf("别名键应与目标同路径，got %q", table["ref-alias"])
	}
	if _, ok := table["ref-missing"]; ok {
		t.Fatalf("键在文件不在 → 映射应丢弃（fail-honest：面板试听不可用），got %v", table)
	}
	if _, ok := table["ref-empty"]; ok {
		t.Fatalf("空 file 键应丢弃，got %v", table)
	}
}

func TestLoadWavManifestUnparseableOrAbsent(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWavManifest(broken); err == nil {
		t.Fatal("不可解析 manifest 应报错（装配侧降级为无映射）")
	}
	if _, err := LoadWavManifest(filepath.Join(dir, "absent.json")); err == nil {
		t.Fatal("manifest 缺失应报错")
	}
}

func TestResolveWavManifestPathEnvPriority(t *testing.T) {
	t.Setenv(WavManifestEnv, "D:/explicit/material-wav-manifest.json")
	if got := ResolveWavManifestPath(); got != "D:/explicit/material-wav-manifest.json" {
		t.Fatalf("env 显式值应原样优先（516 纪律），got %q", got)
	}
	t.Setenv(WavManifestEnv, "   ")
	got := ResolveWavManifestPath()
	// env 空 → 缺省锚定：命中=仓库资产在卷（存在性门控保证文件在盘）；未命中=""。
	if got != "" {
		if !strings.HasSuffix(filepath.ToSlash(got), wavManifestDefaultRel) {
			t.Fatalf("缺省锚应指向 %s，got %q", wavManifestDefaultRel, got)
		}
		if info, err := os.Stat(got); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("缺省锚存在性门控失效（返回了不存在的文件）：%q", got)
		}
	}
}

// BuildPayload 挂载两态：映射内 ref 带 audio_file_path；无映射 ref（rhythm-even
// 无渲染 wav）字段缺席（JSON omitempty）——同一载荷内两态并存可断言。
func TestBuildPayloadAttachesAudioFilePathTwoStates(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	loaded.WavAudio = map[string]string{
		"pitch-repeat-v2":      "D:/wav/pitch-repeat-v2.wav",
		"rhythm-long-short-v2": "D:/wav/rhythm-long-short-v2.wav",
	}
	payload, err := BuildPayload(loaded, "s4-main-uniform-pair")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	byRef := map[string]PayloadMaterial{}
	for _, material := range payload.Materials {
		byRef[material.Ref] = material
	}
	if byRef["rhythm-long-short-v2"].AudioFilePath != "D:/wav/rhythm-long-short-v2.wav" {
		t.Fatalf("映射内 ref 应带 audio_file_path，got %+v", byRef["rhythm-long-short-v2"])
	}
	if byRef["rhythm-even"].AudioFilePath != "" {
		t.Fatalf("无映射 ref（rhythm-even）应字段缺席，got %+v", byRef["rhythm-even"])
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"audio_file_path":""`) {
		t.Fatal("空映射不得以空串形态出现在 JSON（omitempty 纪律）")
	}
}

// WavAudio nil（装配侧未注入 manifest）→ 零行为变化：audio_file_path 全缺席。
func TestBuildPayloadWithoutWavAudioOmitsField(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	payload, err := BuildPayload(loaded, "s1-main-uniform-listen")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	for _, material := range payload.Materials {
		if material.AudioFilePath != "" {
			t.Fatalf("未注入 manifest 时 audio_file_path 应缺席，got %+v", material)
		}
	}
}
