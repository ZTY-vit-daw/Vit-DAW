package lessonrun

// 608 S4：课程材料试听 ref→真实源解析缝测试（引擎层透传 lessonbank 解析；
// MIDI 优先/音频兜底/缺源 fail-honest/空 ref 校验；零内核、零渲染）。

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"vit-daw-agent/internal/lessonbank"
)

// loadedCourseAuditionEngine 直接注入已加载 bank（不经 ensureBank 的题库三验）。
func loadedCourseAuditionEngine(t *testing.T) (*Engine, string) {
	t.Helper()
	root := t.TempDir()
	assetsDir := filepath.Join(root, "assets")
	midiDir := filepath.Join(assetsDir, "midi")
	if err := os.MkdirAll(midiDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for _, name := range []string{"direct-ref.mid", "mapped.mid"} {
		if err := os.WriteFile(filepath.Join(midiDir, name), []byte("MThd-"+name), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	catalogPath := filepath.Join(assetsDir, "catalog.yaml")
	if err := os.WriteFile(catalogPath, []byte("schema_version: vit.lesson_material_catalog.v0\nitems: []\n"), 0o644); err != nil {
		t.Fatalf("write catalog: %v", err)
	}
	engine := &Engine{
		loaded: &lessonbank.LoadedBank{
			MaterialMidi: map[string]string{"mapped-ref": filepath.Join(midiDir, "mapped.mid")},
			WavAudio:     map[string]string{"audio-ref": filepath.Join(root, "audio", "render.wav")},
		},
		materialCatalogPath: catalogPath,
	}
	return engine, midiDir
}

// TestEngineResolveCourseAuditionSourceMIDIPriority MIDI 优先于音频。
func TestEngineResolveCourseAuditionSourceMIDIPriority(t *testing.T) {
	engine, _ := loadedCourseAuditionEngine(t)
	engine.loaded.WavAudio["mapped-ref"] = filepath.Join(t.TempDir(), "wav-fallback.wav")
	source, err := engine.ResolveCourseAuditionSource("mapped-ref")
	if err != nil {
		t.Fatalf("解析 mapped-ref: %v", err)
	}
	if source.Kind != lessonbank.CourseAuditionSourceMIDI || !filepath.IsAbs(source.FilePath) {
		t.Fatalf("MIDI 源应优先且为绝对路径: %+v", source)
	}
}

// TestEngineResolveCourseAuditionSourceAudioFallback 无 MIDI → 音频源。
func TestEngineResolveCourseAuditionSourceAudioFallback(t *testing.T) {
	engine, _ := loadedCourseAuditionEngine(t)
	source, err := engine.ResolveCourseAuditionSource("audio-ref")
	if err != nil {
		t.Fatalf("解析 audio-ref: %v", err)
	}
	if source.Kind != lessonbank.CourseAuditionSourceAudio {
		t.Fatalf("无 MIDI 应回退音频: %+v", source)
	}
}

// TestEngineResolveCourseAuditionSourceDirectNaming assets/midi/<ref>.mid 直接命名回退。
func TestEngineResolveCourseAuditionSourceDirectNaming(t *testing.T) {
	engine, _ := loadedCourseAuditionEngine(t)
	source, err := engine.ResolveCourseAuditionSource("direct-ref")
	if err != nil {
		t.Fatalf("解析 direct-ref: %v", err)
	}
	if source.Kind != lessonbank.CourseAuditionSourceMIDI || filepath.Base(source.FilePath) != "direct-ref.mid" {
		t.Fatalf("直接命名回退错: %+v", source)
	}
}

// TestEngineResolveCourseAuditionSourceFailHonest 缺源/空 ref 如实报错。
func TestEngineResolveCourseAuditionSourceFailHonest(t *testing.T) {
	engine, _ := loadedCourseAuditionEngine(t)
	_, err := engine.ResolveCourseAuditionSource("no-such-ref")
	var lessonErr *Error
	if !errors.As(err, &lessonErr) || lessonErr.Code != ErrCodeCourseAuditionSourceMissing {
		t.Fatalf("缺源须 course_audition_source_missing，got %v", err)
	}
	if _, err := engine.ResolveCourseAuditionSource("  "); err == nil {
		t.Fatalf("空 ref 须报错")
	}
}
