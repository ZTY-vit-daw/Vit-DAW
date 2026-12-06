package lessonbank

// 592 LESSON-AUDITION-BARS-1：材料载荷试听区间单测。
//
// 目标：题目/讲稿载荷的材料项带 start_seconds/duration_seconds——由读数
// SegmentWindow（0 基闭区间，与 material_score 同源）折出的拍窗按材料目录
// 登记的 demo_tempo_bpm 换算（seconds = beats * 60 / bpm）；缺 bpm / 缺拍窗 /
// 负起点一律两字段缺席（fail-honest，前端回退整条播放），不用假速度兜。
//
// 测试卫生：只读仓库在卷语料与 catalog（登记数据，只读）；临时目录一律
// t.TempDir()。

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// materialCatalogRepoPath 是仓库在卷材料目录（demo_tempo_bpm 权威登记面）。
func materialCatalogRepoPath(t *testing.T) string {
	t.Helper()
	return repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "assets", "catalog.yaml")
}

func materialByRef(t *testing.T, payload *QuestionPayload, ref string) PayloadMaterial {
	t.Helper()
	for _, material := range payload.Materials {
		if material.Ref == ref {
			return material
		}
	}
	t.Fatalf("载荷里没有材料 %q：%+v", ref, payload.Materials)
	return PayloadMaterial{}
}

// s4 甲验收算例：rhythm-even bars[3,3]（4/4 第 3 小节=拍窗 [8,12)）、80bpm
// → start=8*60/80=6.0s、duration=4*60/80=3.0s；乙 rhythm-long-short-v2 同窗同速。
func TestBuildPayloadAuditionWindowS4(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	tempos, err := LoadMaterialTempos(materialCatalogRepoPath(t))
	if err != nil {
		t.Fatalf("加载材料目录 demo bpm: %v", err)
	}
	loaded.MaterialTempoBPM = tempos
	payload, err := BuildPayload(loaded, "s4-main-uniform-pair")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	for _, want := range []struct {
		ref      string
		startSec float64
		durSec   float64
	}{
		{ref: "rhythm-even", startSec: 6.0, durSec: 3.0},
		{ref: "rhythm-long-short-v2", startSec: 6.0, durSec: 3.0},
	} {
		material := materialByRef(t, payload, want.ref)
		if material.StartSeconds == nil || material.DurationSeconds == nil {
			t.Fatalf("%s 应带试听区间（bars [3,3]、4/4、80bpm），got %+v", want.ref, material)
		}
		if math.Abs(*material.StartSeconds-want.startSec) > 1e-9 {
			t.Fatalf("%s start_seconds = %v，手算 %v", want.ref, *material.StartSeconds, want.startSec)
		}
		if math.Abs(*material.DurationSeconds-want.durSec) > 1e-9 {
			t.Fatalf("%s duration_seconds = %v，手算 %v", want.ref, *material.DurationSeconds, want.durSec)
		}
		// 既有载荷字段不弱化：bars 语义（0 基闭区间）与片段音数原样。
		if material.Bars != [2]int{3, 3} {
			t.Fatalf("%s bars 语义被改动：%v", want.ref, material.Bars)
		}
		if material.SegmentNoteCount <= 0 {
			t.Fatalf("%s segment_note_count 缺失：%+v", want.ref, material)
		}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"start_seconds":6`, `"duration_seconds":3`, `"bars":[3,3]`, `"segment_note_count":`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("载荷 JSON 缺 %s：%s", want, raw)
		}
	}
}

// start_seconds=0（第 1 小节自读数原点起）是合法值：指针非 nil，JSON 必须出现
// `"start_seconds":0`（这是选 *float64 而不是 float64 omitempty 的理由）。
func TestBuildPayloadAuditionWindowZeroStartKept(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	loaded.MaterialTempoBPM = map[string]float64{"pitch-repeat-v2": 96}
	payload, err := BuildPayload(loaded, "s1-main-uniform-listen")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	material := materialByRef(t, payload, "pitch-repeat-v2")
	if material.StartSeconds == nil || *material.StartSeconds != 0 {
		t.Fatalf("第 1 小节起点应为 0 秒且字段在场，got %+v", material)
	}
	// bars [1,4]=2+3+2+2=9 拍，96bpm → 9*60/96=5.625s。
	if material.DurationSeconds == nil || math.Abs(*material.DurationSeconds-5.625) > 1e-9 {
		t.Fatalf("duration_seconds = %v，手算 5.625", material.DurationSeconds)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"start_seconds":0`) {
		t.Fatalf("0 秒起点被 omitempty 吞掉（应保留指针语义）：%s", raw)
	}
}

// 无 bpm（装配侧未注入材料目录 / 材料无登记）→ 两字段缺席，不用假速度兜。
func TestBuildPayloadAuditionWindowAbsentWithoutTempo(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	loaded.MaterialTempoBPM = nil
	payload, err := BuildPayload(loaded, "s4-main-uniform-pair")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	for _, material := range payload.Materials {
		if material.StartSeconds != nil || material.DurationSeconds != nil {
			t.Fatalf("无 bpm 时不得出试听区间，got %+v", material)
		}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"start_seconds", "duration_seconds"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("无 bpm 时载荷不得出现 %s（omitempty 缺席）：%s", forbidden, raw)
		}
	}
}

// 单独给一条材料速度（表里其他 ref 缺）→ 只有该材料出区间（按材料粒度缺席）。
func TestBuildPayloadAuditionWindowPerMaterialTempo(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	loaded.MaterialTempoBPM = map[string]float64{"rhythm-even": 80}
	payload, err := BuildPayload(loaded, "s4-main-uniform-pair")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	jia := materialByRef(t, payload, "rhythm-even")
	yi := materialByRef(t, payload, "rhythm-long-short-v2")
	if jia.StartSeconds == nil || yi.StartSeconds != nil {
		t.Fatalf("速度表按材料粒度生效：甲应有区间、乙应缺席，got 甲=%+v 乙=%+v", jia, yi)
	}
}

// 负起点（弱起窗起点在读数原点之前，如 pitch-large-leap bars[0,4] 的
// windowStart=-0.5 拍）：文件时间轴无法表达负秒 → 缺席（fail-honest；这两题
// 窗=整条摘引，前端回退整条播放听感区域等价）。
func TestBuildPayloadAuditionWindowNegativeStartOmitted(t *testing.T) {
	loaded := sampleBank(t, unit2Corpus(t))
	loaded.MaterialTempoBPM = map[string]float64{"pitch-large-leap": 72}
	payload, err := BuildPayload(loaded, "s3-main-large-leap-listen")
	if err != nil {
		t.Fatalf("BuildPayload: %v", err)
	}
	material := materialByRef(t, payload, "pitch-large-leap")
	if material.StartSeconds != nil || material.DurationSeconds != nil {
		t.Fatalf("负起点窗不得出区间（不猜裁剪、不冒充按窗播放），got %+v", material)
	}
}

// 材料目录读取：直接 demo_tempo_bpm + superseded_by 链（v1 无 bpm → 现役 v2
// 条目登记值；wav 资产腿同链别名到现役渲染件）+ 无 bpm/环链缺席 + schema 门。
func TestLoadMaterialTempos(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.yaml")
	doc := `
schema_version: vit.lesson_material_catalog.v0
items:
  - id: direct-80
    demo_tempo_bpm: 80
    file: assets/midi/x.mid
  - id: alias-v1
    file: assets/midi/y.mid
    superseded_by: alias-v2
  - id: alias-v2
    demo_tempo_bpm: 96
    supersedes: alias-v1
  - id: chain-a
    superseded_by: alias-v1
  - id: no-tempo
    file: assets/midi/z.mid
  - id: cycle-a
    superseded_by: cycle-b
  - id: cycle-b
    superseded_by: cycle-a
`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	tempos, err := LoadMaterialTempos(path)
	if err != nil {
		t.Fatalf("LoadMaterialTempos: %v", err)
	}
	wants := map[string]float64{"direct-80": 80, "alias-v1": 96, "alias-v2": 96, "chain-a": 96}
	for ref, want := range wants {
		if got, ok := tempos[ref]; !ok || got != want {
			t.Fatalf("%s demo bpm = %v（在表 %v），want %v", ref, got, ok, want)
		}
	}
	for _, ref := range []string{"no-tempo", "cycle-a", "cycle-b"} {
		if _, ok := tempos[ref]; ok {
			t.Fatalf("%s 无登记 bpm，应缺席，got %v", ref, tempos[ref])
		}
	}
}

func TestLoadMaterialTemposSchemaGate(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("schema_version: vit.something_else.v9\nitems:\n  - id: a\n    demo_tempo_bpm: 80\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMaterialTempos(bad); err == nil {
		t.Fatal("schema_version 不符应拒绝（fail-closed）")
	}
	miss := filepath.Join(dir, "missing.yaml")
	if _, err := LoadMaterialTempos(miss); err == nil {
		t.Fatal("目录文件缺失应报错（装配侧降级为无速度表）")
	}
}

func TestResolveMaterialCatalogPathEnvPriority(t *testing.T) {
	t.Setenv(MaterialCatalogEnv, "D:/explicit/catalog.yaml")
	if got := ResolveMaterialCatalogPath(); got != "D:/explicit/catalog.yaml" {
		t.Fatalf("env 显式值应原样优先（516/530 纪律），got %q", got)
	}
	t.Setenv(MaterialCatalogEnv, "   ")
	got := ResolveMaterialCatalogPath()
	if got != "" {
		if !strings.HasSuffix(filepath.ToSlash(got), materialCatalogDefaultRel) {
			t.Fatalf("缺省锚应指向 %s，got %q", materialCatalogDefaultRel, got)
		}
		if info, err := os.Stat(got); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("缺省锚存在性门控失效（返回了不存在的文件）：%q", got)
		}
	}
}
