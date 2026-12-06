package lessonbank

// 608 LEGAME-AUDITION-COURSE-WIRING-1（S4）：课程材料试听 ref → 真实源解析。
//
// 课程材料试听不再走 wav 捷径（510 audition.play_material）：服务端按 ref 解析
// 真实源，交给 S3b auditionnode 装 DAW 轨出 MIDI 或音频：
//
//	1. 优先 MIDI：材料目录（assets/catalog.yaml）items[].file 指向
//	   assets/midi/<name>.mid（或既有 ref→MIDI 映射）；v1 ref 沿 superseded_by
//	   链取现役条目（与 catalog 速度读取同一条链，缺陷 v1 不回流）；
//	2. 无 MIDI → 音频 audio_clip：材料 wav manifest 的 ref 映射
//	   （LoadedBank.WavAudio，530 同源；alias 键同样有效）；
//	3. 两者都无 → 不返回源（fail-honest：端点 404，前端直显「试听不可用」）。
//
// 本文件是只读解析缝：不写临时侧车、不改材料目录/manifest、不渲染 wav；
// 窗口（bars/秒）由调用方（payload start_seconds/duration_seconds）原样携带，
// 本缝只负责「这个 ref 的真实文件是哪个」。

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// 课程材料试听源 kind（端点回执/日志口径）。
const (
	CourseAuditionSourceMIDI  = "midi"
	CourseAuditionSourceAudio = "audio"
)

// CourseAuditionSource 是 ref 解析后的真实材料源（FilePath 为盘上可读绝对路径）。
type CourseAuditionSource struct {
	Ref      string
	Kind     string // "midi" | "audio"
	FilePath string
}

// LoadMaterialMIDI 解析材料目录 → ref→MIDI 绝对路径表（608 S4）。
//
// 路径来源：条目自身 file（assets/midi/…，相对目录文件所在 assets/ 根）；
// 自身 file 为空则沿 superseded_by 链取现役条目 file（v1→v2；防环与速度表
// 同款）。以下条目不进表（fail-honest，不猜、不造文件）：
//   - 无 file / 链断 / 成环；
//   - 文件不在盘（planned_transcription 等未生成条目）。
//
// 目录 schema 非法直接报错（调用侧降级为无 MIDI 表并由端点 404 披露）。
func LoadMaterialMIDI(path string) (map[string]string, error) {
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
	// 材料目录在 assets/catalog.yaml，items[].file 是「设计源根相对」路径
	// （assets/midi/…，与 catalog 条目/种子 manifest 同源）；解析根=assets 的父目录。
	baseDir := filepath.Dir(filepath.Dir(path))
	midi := make(map[string]string)
	for id := range byID {
		file, ok := materialMIDIFileOf(id, byID)
		if !ok {
			continue
		}
		candidate := file
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(baseDir, filepath.FromSlash(file))
		}
		if info, statErr := os.Stat(candidate); statErr != nil || !info.Mode().IsRegular() {
			continue // 键在、文件不在盘：不映射（端点 fail-honest）
		}
		midi[id] = candidate
	}
	return midi, nil
}

// materialMIDIFileOf 沿 superseded_by 链取现役条目的 file（防环；有后继即跟链，
// 不回流缺陷 v1 文件——与材料目录速度/音频 alias 同一条现役链语义）。
func materialMIDIFileOf(id string, byID map[string]MaterialCatalogItem) (string, bool) {
	seen := map[string]bool{}
	cur := id
	for depth := 0; depth < materialTempoChainLimit; depth++ {
		if seen[cur] {
			return "", false
		}
		seen[cur] = true
		item, ok := byID[cur]
		if !ok {
			return "", false
		}
		next := strings.TrimSpace(item.SupersededBy)
		if next != "" {
			cur = next
			continue
		}
		file := strings.TrimSpace(item.File)
		if file == "" {
			return "", false
		}
		return file, true
	}
	return "", false
}

// ResolveCourseAuditionSource 解析课程材料 ref → 真实试听源（MIDI 优先，音频兜底）。
//
// midiSources 来自 LoadMaterialMIDI；audioSources 来自 LoadWavManifest（ref/alias 键
// → wav 绝对路径）。midiDir 非空时额外接受 assets/midi/<ref>.mid 直接命名回退
// （卡面「优先 assets/midi/<ref>.mid」；目录映射覆盖不到时的确定性回退）。
// 找不到=ok=false（调用方映射 404，不猜、不构造空源）。
func ResolveCourseAuditionSource(ref string, midiSources, audioSources map[string]string, midiDir string) (CourseAuditionSource, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return CourseAuditionSource{}, false
	}
	if midiSources != nil {
		if path, ok := midiSources[ref]; ok && strings.TrimSpace(path) != "" {
			return CourseAuditionSource{Ref: ref, Kind: CourseAuditionSourceMIDI, FilePath: path}, true
		}
	}
	if strings.TrimSpace(midiDir) != "" {
		candidate := filepath.Join(midiDir, ref+".mid")
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return CourseAuditionSource{Ref: ref, Kind: CourseAuditionSourceMIDI, FilePath: candidate}, true
		}
	}
	if audioSources != nil {
		if path, ok := audioSources[ref]; ok && strings.TrimSpace(path) != "" {
			return CourseAuditionSource{Ref: ref, Kind: CourseAuditionSourceAudio, FilePath: path}, true
		}
	}
	return CourseAuditionSource{}, false
}

// MaterialMIDIDir 返回材料目录邻近的 MIDI 目录（catalog 所在 assets/ 下 midi/；
// catalog 路径为空返回 ""）。
func MaterialMIDIDir(catalogPath string) string {
	if strings.TrimSpace(catalogPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(catalogPath), "midi")
}
