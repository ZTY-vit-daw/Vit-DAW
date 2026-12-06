package lessonbank

// 592 LESSON-AUDITION-BARS-1：材料目录（catalog.yaml）demo 速度读取面。
//
// 读数语料（vit.lesson_readings.v0）只有拍号/音符，没有速度；材料试听区间要
// 折成秒必须取材料目录登记的 demo_tempo_bpm（assets/catalog.yaml
// items[].demo_tempo_bpm）。本文件是只读解析缝：给定目录文件路径返回
// ref→bpm 表，供 BuildPayload 把 bars 拍窗换算成 start_seconds/duration_seconds。
//
// superseded_by 链：bank.yaml 部分材料引用的是 v1 名（如 pitch-large-leap），v1
// 条目没有 demo_tempo_bpm，现役 v2 条目登记了速度；wav 资产腿同一条链把 v1
// ref 别名到现役 v2 渲染件（material-wav-manifest.json alias_of），实际播放的
// 音频就是该登记速度的渲染件——沿链取速度是登记事实，不是猜测。链上找不到/
// 成环/无 bpm → 该 ref 不进入速度表（fail-honest：载荷两字段缺席，前端回退
// 整条播放）。
//
// 目录是 additive 面：缺失/不可解析/版本不符都只让速度表为空（装配侧降级），
// 不阻断题库加载、材料谱面呈现与课程流程。

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// MaterialCatalogEnv 是材料目录路径 env（516/530 同款纪律：显式值原样
	// 优先，不做猜测式改写）。
	MaterialCatalogEnv = "VIT_LESSON_MATERIAL_CATALOG"
	// materialCatalogDefaultRel 是缺省锚（仓库根相对；与 530 wav manifest 同型）。
	materialCatalogDefaultRel = "coord/lesson-designs/music-creation-unit2/assets/catalog.yaml"
	// materialCatalogSchemaVersion 是本缝认知的材料目录 schema 版本。
	materialCatalogSchemaVersion = "vit.lesson_material_catalog.v0"
	// materialTempoChainLimit 是 superseded_by 链防环上限（正常链长 1）。
	materialTempoChainLimit = 8
)

// MaterialCatalogItem 是材料目录中本缝消费的条目字段（其余字段不进读取域）。
type MaterialCatalogItem struct {
	ID           string  `yaml:"id"`
	File         string  `yaml:"file"`   // 608 S4：材料资产包内相对路径（MIDI：assets/midi/*.mid）
	Status       string  `yaml:"status"` // 608 S4：材料状态（generated_symbolic_checked/planned_transcription/…）
	DemoTempoBPM float64 `yaml:"demo_tempo_bpm"`
	SupersededBy string  `yaml:"superseded_by"`
}

// MaterialCatalog 是材料目录的最小读取面。
type MaterialCatalog struct {
	SchemaVersion string                `yaml:"schema_version"`
	Items         []MaterialCatalogItem `yaml:"items"`
}

// LoadMaterialTempos 解析材料目录 → ref→demo bpm 表。
//
// bpm 取值顺序：条目自身 demo_tempo_bpm；缺席则沿 superseded_by 链取现役条目
// 的登记值（v1 名 → v2 现役件，见文件头）。无 bpm/链断/成环的 ref 不进表。
func LoadMaterialTempos(path string) (map[string]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("material catalog read: %w", err)
	}
	var catalog MaterialCatalog
	if err := yaml.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("material catalog unmarshal: %w", err)
	}
	if catalog.SchemaVersion != materialCatalogSchemaVersion {
		return nil, fmt.Errorf("material catalog schema_version %q != %q（拒绝未知版本）", catalog.SchemaVersion, materialCatalogSchemaVersion)
	}
	byID := make(map[string]MaterialCatalogItem, len(catalog.Items))
	for i, item := range catalog.Items {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			return nil, fmt.Errorf("material catalog items[%d].id 为空", i)
		}
		if _, dup := byID[id]; dup {
			return nil, fmt.Errorf("material catalog id 重复: %s", id)
		}
		byID[id] = item
	}
	tempos := make(map[string]float64, len(byID))
	for id := range byID {
		if bpm, ok := materialTempoOf(id, byID); ok {
			tempos[id] = bpm
		}
	}
	return tempos, nil
}

// materialTempoOf 解析单条材料的 demo bpm（自身 → superseded_by 链；防环）。
func materialTempoOf(id string, byID map[string]MaterialCatalogItem) (float64, bool) {
	seen := map[string]bool{}
	cur := id
	for depth := 0; depth < materialTempoChainLimit; depth++ {
		if seen[cur] {
			return 0, false // 成环：拒绝，不猜
		}
		seen[cur] = true
		item, ok := byID[cur]
		if !ok {
			return 0, false
		}
		if validMaterialTempo(item.DemoTempoBPM) {
			return item.DemoTempoBPM, true
		}
		next := strings.TrimSpace(item.SupersededBy)
		if next == "" {
			return 0, false
		}
		cur = next
	}
	return 0, false
}

// validMaterialTempo 判断登记速度是否可消费（>0 的有限数）。
func validMaterialTempo(bpm float64) bool {
	return bpm > 0 && !math.IsNaN(bpm) && !math.IsInf(bpm, 0)
}

// ResolveMaterialCatalogPath 解析材料目录路径：env 显式值原样优先（存在与否
// 由 LoadMaterialTempos 报错披露）；未设/空 → 仓库相对缺省锚定（从 cwd 与可
// 执行目录向上回溯，首个存在的常规文件胜出）；全部不存在 → ""（调用侧维持
// 无速度表语义，载荷两字段缺席，零行为变化——516/530 存在性门控同款）。
func ResolveMaterialCatalogPath() string {
	if v := strings.TrimSpace(os.Getenv(MaterialCatalogEnv)); v != "" {
		return v
	}
	return defaultMaterialCatalogPath()
}

func defaultMaterialCatalogPath() string {
	var anchors []string
	if wd, err := os.Getwd(); err == nil && wd != "" {
		anchors = append(anchors, wd)
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		anchors = append(anchors, filepath.Dir(exe))
	}
	for _, anchor := range anchors {
		for dir := anchor; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, materialCatalogDefaultRel)
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				return candidate
			}
			if parent := filepath.Dir(dir); parent == dir {
				break
			}
		}
	}
	return ""
}
