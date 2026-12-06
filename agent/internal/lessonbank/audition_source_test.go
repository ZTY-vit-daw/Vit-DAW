package lessonbank

// 608 S4：课程材料试听 ref→真实源解析测试（MIDI 优先 / v1→v2 链 / 音频兜底 /
// assets/midi/<ref>.mid 直接命名回退 / 缺源 fail-honest）。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// auditionSourceFixture 造 temp 材料目录（assets/catalog.yaml + assets/midi/*.mid）。
func auditionSourceFixture(t *testing.T) (catalogPath, midiDir string) {
	t.Helper()
	root := t.TempDir()
	midiDir = filepath.Join(root, "assets", "midi")
	if err := os.MkdirAll(midiDir, 0o755); err != nil {
		t.Fatalf("mkdir midi: %v", err)
	}
	for name, data := range map[string]string{
		"micro.mid":      "MThd-micro",
		"new.mid":        "MThd-new-v2",
		"direct-ref.mid": "MThd-direct-ref",
		"orphan.mid":     "MThd-orphan",
	} {
		if err := os.WriteFile(filepath.Join(midiDir, name), []byte(data), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	catalog := `schema_version: vit.lesson_material_catalog.v0
items:
  - {id: micro-midi, file: assets/midi/micro.mid, demo_tempo_bpm: 80, status: generated_symbolic_checked}
  - {id: old-midi, file: assets/midi/gone.mid, superseded_by: new-midi, demo_tempo_bpm: 80}
  - {id: new-midi, file: assets/midi/new.mid, demo_tempo_bpm: 96, status: generated_symbolic_checked}
  - {id: missing-file, file: assets/midi/nope.mid, demo_tempo_bpm: 72}
  - {id: no-source, demo_tempo_bpm: 60}
  - {id: direct-ref, demo_tempo_bpm: 60}
`
	catalogPath = filepath.Join(root, "assets", "catalog.yaml")
	if err := os.WriteFile(catalogPath, []byte(catalog), 0o644); err != nil {
		t.Fatalf("write catalog: %v", err)
	}
	return catalogPath, midiDir
}

// TestLoadMaterialMIDI MIDI 表：自身 file / v1→v2 链 / 缺文件不映射。
func TestLoadMaterialMIDI(t *testing.T) {
	catalogPath, midiDir := auditionSourceFixture(t)
	midi, err := LoadMaterialMIDI(catalogPath)
	if err != nil {
		t.Fatalf("LoadMaterialMIDI: %v", err)
	}
	if got := midi["micro-midi"]; got != filepath.Join(midiDir, "micro.mid") {
		t.Fatalf("micro-midi 映射=%q", got)
	}
	// v1 ref（自身 file 不在盘）沿 superseded_by 取现役 v2 条目文件。
	if got := midi["old-midi"]; got != filepath.Join(midiDir, "new.mid") {
		t.Fatalf("old-midi 应沿 superseded_by 映射到 new.mid，got %q", got)
	}
	if got := midi["new-midi"]; got != filepath.Join(midiDir, "new.mid") {
		t.Fatalf("new-midi 映射=%q", got)
	}
	if _, ok := midi["missing-file"]; ok {
		t.Fatalf("文件不在盘的材料不得进 MIDI 表（fail-honest）")
	}
	if _, ok := midi["no-source"]; ok {
		t.Fatalf("无 file 的材料不得进 MIDI 表")
	}
	if _, ok := midi["direct-ref"]; ok {
		t.Fatalf("目录无 file 的材料不进表（直接命名回退由 Resolve 负责）")
	}
}

// TestLoadMaterialMIDISchemaFailsHonest 未知 schema 直接报错（调用侧降级为无表）。
func TestLoadMaterialMIDISchemaFailsHonest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.yaml")
	if err := os.WriteFile(path, []byte("schema_version: vit.lesson_material_catalog.v9\nitems: []\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := LoadMaterialMIDI(path); err == nil {
		t.Fatalf("未知 schema 须报错")
	}
}

// TestResolveCourseAuditionSourcePriority MIDI 优先 → 直接命名回退 → 音频兜底 → 无源。
func TestResolveCourseAuditionSourcePriority(t *testing.T) {
	catalogPath, midiDir := auditionSourceFixture(t)
	midi, err := LoadMaterialMIDI(catalogPath)
	if err != nil {
		t.Fatalf("LoadMaterialMIDI: %v", err)
	}
	audio := map[string]string{
		"micro-midi": "/audio/micro.wav",
		"audio-only": "/audio/only.wav",
		"old-midi":   "/audio/old.wav",
	}
	midiDir = MaterialMIDIDir(catalogPath)
	if midiDir == "" {
		t.Fatalf("MaterialMIDIDir 为空")
	}

	source, ok := ResolveCourseAuditionSource("micro-midi", midi, audio, midiDir)
	if !ok || source.Kind != CourseAuditionSourceMIDI || source.FilePath != midi["micro-midi"] {
		t.Fatalf("MIDI 应优先于音频: %+v ok=%v", source, ok)
	}
	source, ok = ResolveCourseAuditionSource("old-midi", midi, audio, midiDir)
	if !ok || source.Kind != CourseAuditionSourceMIDI || !strings.HasSuffix(source.FilePath, "new.mid") {
		t.Fatalf("v1 ref 应走现役 MIDI: %+v ok=%v", source, ok)
	}
	source, ok = ResolveCourseAuditionSource("direct-ref", midi, audio, midiDir)
	if !ok || source.Kind != CourseAuditionSourceMIDI || !strings.HasSuffix(source.FilePath, "direct-ref.mid") {
		t.Fatalf("assets/midi/<ref>.mid 直接命名回退未生效: %+v ok=%v", source, ok)
	}
	source, ok = ResolveCourseAuditionSource("audio-only", midi, audio, midiDir)
	if !ok || source.Kind != CourseAuditionSourceAudio || source.FilePath != "/audio/only.wav" {
		t.Fatalf("无 MIDI 应用音频: %+v ok=%v", source, ok)
	}
	if _, ok := ResolveCourseAuditionSource("no-seed", midi, audio, midiDir); ok {
		t.Fatalf("无 MIDI/音频源须 ok=false（fail-honest）")
	}
	if _, ok := ResolveCourseAuditionSource("  ", midi, audio, midiDir); ok {
		t.Fatalf("空 ref 须 ok=false")
	}
}

// TestResolveCourseAuditionSourceNilMaps nil 映射不 panic、不猜源。
func TestResolveCourseAuditionSourceNilMaps(t *testing.T) {
	if _, ok := ResolveCourseAuditionSource("anything", nil, nil, ""); ok {
		t.Fatalf("nil 映射不得解析出源")
	}
	if got := MaterialMIDIDir(""); got != "" {
		t.Fatalf("空 catalog 路径 midi 目录应为空，got %q", got)
	}
	if got := MaterialMIDIDir(filepath.Join("a", "b", "catalog.yaml")); got != filepath.Join("a", "b", "midi") {
		t.Fatalf("midi 目录=%q", got)
	}
}
