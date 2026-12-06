package lessonrun

// 530 LESSON-TEACH-MATERIAL-1：E2 teach 相位瘦身载荷（TeachPayload）机制测试。
// 红线断言（P5）：teach 相位回执只带 materials 切片——题目/选项/答案/点选
// 集合零到达客户端（JSON 序列化负例断言）；teach→main 仍由 E7 附整只主用题
// 载荷（相位语义不变）。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// teachJSONNegativeKeys 是答案面键闭集：teach 相位回执 JSON 不得出现任何一个。
var teachJSONNegativeKeys = []string{
	`"question_id"`, `"prompt"`, `"options"`, `"answer"`,
	`"click_ordinals"`, `"hint"`, `"highlight_ordinals"`, `"phrase_only"`,
}

func TestEnterStepTeachAttachesSlimPayload(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil { // opening → s1 teach
		t.Fatal(err)
	}
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	if err != nil {
		t.Fatalf("enter teach: %v", err)
	}
	if rc.Teach == nil || len(rc.Teach.Materials) == 0 {
		t.Fatalf("teach 相位应附瘦身材料载荷，got %+v", rc)
	}
	if rc.Teach.Materials[0].Ref != "pitch-repeat-v2" {
		t.Fatalf("teach materials 应为主用题材料切片，got %+v", rc.Teach.Materials)
	}
	if rc.Payload != nil {
		t.Fatalf("teach 相位不得附整只题目载荷（P5），got %+v", rc.Payload)
	}
	// 负例断言：序列化后的回执不含任何答案面键。
	raw, err := json.Marshal(rc)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range teachJSONNegativeKeys {
		if strings.Contains(string(raw), key) {
			t.Fatalf("teach 相位回执泄漏答案面键 %s：%s", key, raw)
		}
	}
}

// E2 幂等重放：teach 相位重进（如恢复/重放预置）同样附瘦身载荷。
func TestEnterStepTeachReplayAttachesSlimPayload(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
		if rc.Teach == nil || len(rc.Teach.Materials) == 0 || rc.Payload != nil {
			t.Fatalf("teach 重放 %d 应附瘦身载荷，got %+v", i, rc)
		}
	}
}

// 相位推进后：main 相 E2 附整只主用题载荷（既有语义），teach 载荷退场。
func TestEnterStepMainPhaseTeachNil(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	// → s1 teach
	_, _ = f.engine.Continue(f.path, f.uuid, "", "")
	if _, err := f.engine.Continue(f.path, f.uuid, "", ""); err != nil { // teach → main
		t.Fatal(err)
	}
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "work")
	if err != nil {
		t.Fatal(err)
	}
	if rc.Payload == nil || rc.Payload.QuestionID != "k-main" {
		t.Fatalf("main 相应附主用题载荷，got %+v", rc.Payload)
	}
	if rc.Teach != nil {
		t.Fatalf("main 相不得附 teach 载荷，got %+v", rc.Teach)
	}
}

// review 只读：teach 相位只读回看同样呈现材料卡（瘦身载荷无答案面，无害）。
func TestEnterStepReviewTeachAttachesSlimPayload(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if _, err := f.engine.Start(f.path, f.uuid, "c"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.engine.Continue(f.path, f.uuid, "", "") // → s1 teach
	rc, err := f.engine.EnterStep(f.path, f.uuid, "s1", "review")
	if err != nil {
		t.Fatal(err)
	}
	if rc.Teach == nil || len(rc.Teach.Materials) == 0 {
		t.Fatalf("review teach 相位应附瘦身材料载荷，got %+v", rc)
	}
	raw, err := json.Marshal(rc.Teach)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range teachJSONNegativeKeys {
		if strings.Contains(string(raw), key) {
			t.Fatalf("teach 瘦身载荷泄漏答案面键 %s：%s", key, raw)
		}
	}
}

// 主用题未绑定 / bank 未就绪：teachPayloadFor 直接 nil（防御路径单测——
// 流程级不可达：未绑定 knowledge 步在 Start 即被 validateKnowledgeBindings
// fail-closed 拒绝，课不可启动）。
func TestTeachPayloadNilWhenQuestionUnboundOrBankNotReady(t *testing.T) {
	f := newEngineFixture(t, engineCourse())
	if got := f.engine.teachPayloadFor(StepConfig{StepID: "x", Kind: KindKnowledge}); got != nil {
		t.Fatalf("未绑定主用题 → teach 载荷应 nil，got %+v", got)
	}
	bankless := NewEngine(Options{Course: engineCourse(), Presets: &fakePresets{}, Notes: &fakeNotes{byTrack: map[string][]SnapNote{}}, Saver: &fakeSaver{}})
	if got := bankless.teachPayloadFor(StepConfig{StepID: "x", Kind: KindKnowledge, MainQuestionID: "k-main"}); got != nil {
		t.Fatalf("bank 未就绪 → teach 载荷应 nil（材料卡缺席，不阻断），got %+v", got)
	}
}

// 全链：env manifest → LoadedBank.WavAudio → 主用题载荷 → teach materials 切片，
// audio_file_path 直达 teach 相位（可听腿数据源）。
func TestEnterStepTeachCarriesAudioFilePath(t *testing.T) {
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "pitch-repeat-v2.wav")
	if err := os.WriteFile(wavPath, []byte("RIFF"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := map[string]any{
		"materials": map[string]any{
			"pitch-repeat-v2": map[string]any{"file": "pitch-repeat-v2.wav", "sha256": "aa", "duration_seconds": 12.25},
		},
	}
	rawManifest, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "material-wav-manifest.json")
	if err := os.WriteFile(manifestPath, rawManifest, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIT_LESSON_MATERIAL_WAV_MANIFEST", manifestPath)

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
	if got := rc.Teach.Materials[0].AudioFilePath; got != wavPath {
		t.Fatalf("teach 材料 audio_file_path 应解析为 manifest 绝对路径，got %q want %q", got, wavPath)
	}
}
