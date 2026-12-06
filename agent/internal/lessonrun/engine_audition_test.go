package lessonrun

// 592 LESSON-AUDITION-BARS-1：材料试听区间的引擎透传测试。
//
// 全链：env VIT_LESSON_MATERIAL_CATALOG → lessonbank.LoadedBank.MaterialTempoBPM
// → BuildPayload 把材料小节窗（SegmentWindow 拍窗）按 demo_bpm 折成秒 →
// 题目载荷 / teach 瘦身载荷的材料项 start_seconds/duration_seconds。
//
// 测试卫生：临时目录 t.TempDir()，仓库在卷材料只读。

import (
	"os"
	"path/filepath"
	"testing"
)

// 引擎测试主用材料 pitch-repeat-v2 bars [1,4]=2+3+2+2=9 拍、96bpm →
// start=0s、duration=9*60/96=5.625s；teach 相位材料片段与题目载荷同源，
// 必须同样带区间（讲稿试听也按题面小节，不整条）。
func TestEnterStepTeachCarriesAuditionWindow(t *testing.T) {
	dir := t.TempDir()
	catalog := `
schema_version: vit.lesson_material_catalog.v0
items:
  - id: pitch-repeat-v2
    demo_tempo_bpm: 96
    file: assets/midi/ignored.mid
`
	catalogPath := filepath.Join(dir, "catalog.yaml")
	if err := os.WriteFile(catalogPath, []byte(catalog), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIT_LESSON_MATERIAL_CATALOG", catalogPath)

	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	if err != nil {
		t.Fatal(err)
	}
	if rc.Teach == nil || len(rc.Teach.Materials) == 0 {
		t.Fatalf("teach 载荷应附材料，got %+v", rc.Teach)
	}
	material := rc.Teach.Materials[0]
	if material.Ref != "pitch-repeat-v2" {
		t.Fatalf("teach 材料 ref = %q", material.Ref)
	}
	if material.StartSeconds == nil || *material.StartSeconds != 0 {
		t.Fatalf("teach 材料 start_seconds 应为 0（字段在场），got %+v", material)
	}
	if material.DurationSeconds == nil || *material.DurationSeconds < 5.625-1e-9 || *material.DurationSeconds > 5.625+1e-9 {
		t.Fatalf("teach 材料 duration_seconds 应为 5.625（9 拍 @96bpm），got %+v", material)
	}
}

// 目录缺失/不可解析：引擎维持无速度表 → 材料项两字段缺席（fail-honest，
// 前端回退整条播放），不阻断课程流程。
func TestEnterStepTeachAuditionWindowAbsentWithoutCatalog(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent-catalog.yaml")
	t.Setenv("VIT_LESSON_MATERIAL_CATALOG", missing)

	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	if err != nil {
		t.Fatal(err)
	}
	if rc.Teach == nil || len(rc.Teach.Materials) == 0 {
		t.Fatalf("teach 载荷应附材料（目录缺失不影响材料面），got %+v", rc.Teach)
	}
	for _, material := range rc.Teach.Materials {
		if material.StartSeconds != nil || material.DurationSeconds != nil {
			t.Fatalf("无速度表时材料项不得带区间，got %+v", material)
		}
	}
}
